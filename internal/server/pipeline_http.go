package server

// 编排 HTTP 入口：直接运行一份 Definition（定时任务的内联编排、前端立即执行共用）。
// 编排流程不落独立模板表，Definition 直接存在 jobs.target_json 里。

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kataras/iris/v12"
	"github.com/yiiewang/workbench/internal/db"
	"github.com/yiiewang/workbench/internal/events"
	"github.com/yiiewang/workbench/internal/pipeline"
)

// pipelineRunTimeout 后台异步执行一份编排的总超时
const pipelineRunTimeout = 15 * time.Minute

// pipelineStreamHeartbeat SSE 心跳间隔：慢步骤（llm 单步最长 5min）期间
// 无事件可推，定期发一条注释行防止代理/浏览器按空闲连接掐断
const pipelineStreamHeartbeat = 15 * time.Second

// pipelineLogFlushInterval 步骤日志合并写间隔：上游按 token 推增量，
// 逐块写 SSE 会把一秒钟拆成几十个事件；攒 200ms 批量下发。
const pipelineLogFlushInterval = 200 * time.Millisecond

// pipelineSkipEvent SSE `skip` 事件：某一步被 if / when / 上游失败关掉时推一次。
// 进度快照里同样带 skippedBy / skipReason，这里让订阅方不必自己做差集。
type pipelineSkipEvent struct {
	Step      string `json:"step"`
	Uses      string `json:"uses,omitempty"`
	SkippedBy string `json:"skippedBy"`
	Reason    string `json:"reason,omitempty"`
}

// emitSkipEvents 把新出现的 skipped 步骤推成 skip 事件（按步骤去重），
// 中途接入的订阅方也能从当前快照补齐「哪条路被关掉」。
func emitSkipEvents(w aiStreamWriter, steps []pipeline.StepResult, seen map[string]bool) {
	for _, s := range steps {
		if s.Status != "skipped" || s.SkippedBy == "" || seen[s.ID] {
			continue
		}
		seen[s.ID] = true
		sseWriteEvent(w, "skip", pipelineSkipEvent{Step: s.ID, Uses: s.Uses, SkippedBy: s.SkippedBy, Reason: s.SkipReason})
	}
}

func parsePipelineDefinition(raw string) (pipeline.Definition, error) {
	var def pipeline.Definition
	if err := json.Unmarshal([]byte(raw), &def); err != nil {
		return def, fmt.Errorf("definition JSON 非法：%w", err)
	}
	if err := def.Validate(); err != nil {
		return def, err
	}
	return def, nil
}

// handlePipelineRun POST /api/pipeline/run — 后台异步执行一份 Definition
func (s *Server) handlePipelineRun(ctx iris.Context) {
	var body struct {
		Definition json.RawMessage `json:"definition"`
	}
	if err := readJSON(ctx, &body); err != nil {
		writeFail(ctx, iris.StatusBadRequest, CodeInvalidJSON)
		return
	}
	def, err := parsePipelineDefinition(string(body.Definition))
	if err != nil {
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidParam, err.Error())
		return
	}
	orgID, userID := currentOrgID(ctx), currentUserID(ctx)
	runID := uuid.NewString()
	fp := definitionFingerprint(def)
	state := pipelineExecState{
		rootDef:     true,
		stack:       []string{"pipeline:" + fp},
		depth:       0,
		profile:     "pipeline",
		agentPrefix: "pipeline:" + fp,
	}
	go func() {
		runCtx, cancel := context.WithTimeout(context.Background(), pipelineRunTimeout)
		defer cancel()
		if _, err := s.runPipeline(withExecutionSource(withPipelineExecState(runCtx, state), events.SourceAPI, "api"), orgID, userID, runID, def); err != nil {
			slog.Warn("pipeline run failed", "run", runID, "err", err)
		}
	}()
	writeOK(ctx, map[string]any{
		"runId":   runID,
		"started": true,
		"note":    "用 GET /api/pipeline/runs/{id}/stream 实时订阅，或 GET /api/pipeline/runs/{id} 查询结果",
	})
}

// handlePipelineRunStream GET /api/pipeline/runs/{id}/stream — SSE 实时推送运行进度。
// 运行中的 run 直接订阅内存 hub（Runner 每次状态迁移即推送，不查库）；
// 没有内存态的 run（已结束 / 进程重启前遗留）读一次库推终态即关闭。
func (s *Server) handlePipelineRunStream(ctx iris.Context) {
	orgID, userID := currentOrgID(ctx), currentUserID(ctx)
	runID := ctx.Params().Get("id")

	// 先订阅：成功即拿到订阅瞬间的快照，不存在「取快照 → 订阅」之间漏掉更新
	snap, ch, cancel, live := s.pipelineLive.subscribe(runID)
	var archived db.PipelineRun
	if !live {
		run, ok, err := s.db.GetPipelineRun(ctx.Request().Context(), orgID, userID, runID)
		if err != nil {
			serverError(ctx, "get pipeline run failed", err)
			return
		}
		if !ok {
			writeFail(ctx, iris.StatusNotFound, CodeNotFound)
			return
		}
		archived = run
	}

	ctx.ContentType("text/event-stream; charset=utf-8")
	ctx.Header("Cache-Control", "no-cache")
	ctx.Header("X-Accel-Buffering", "no")
	ctx.StatusCode(iris.StatusOK)
	w := newSSEStreamWriter(ctx.ResponseWriter())
	if !live {
		sseWriteEvent(w, "progress", archived)
		var archivedSteps []pipeline.StepResult
		if err := json.Unmarshal(archived.Steps, &archivedSteps); err == nil {
			emitSkipEvents(w, archivedSteps, map[string]bool{})
		}
		if archived.Status != "running" {
			sseWriteEvent(w, "end", map[string]string{"status": archived.Status})
			return
		}
		// 库里 running 但内存里没有执行者：不会再有新快照，直接结束，
		// 不挂到连接寿命上限（启动回收会把这类遗留行标成 failed）
		sseWriteEvent(w, "error", map[string]string{"msg": "run 已不在执行中（进程重启或已完成）"})
		return
	}
	defer cancel()

	// 日志订阅：先补订阅瞬间已产生的日志（刷新页面/中途接入也能看到完整输出），
	// 再收增量；与进度同一把锁登记，补历史与增量不重不漏。
	replay, logCh, cancelLog, logsLive := s.pipelineLive.subscribeLogs(runID)
	if logsLive {
		defer cancelLog()
	}

	// 连接建立先推一份当前进度（叠加历史 run 时立即有状态可显示），
	// 再把快照里已关掉的步骤补成 skip 事件
	sseWriteEvent(w, "progress", pipelineRunSnapshot(runID, snap))
	skipped := make(map[string]bool)
	emitSkipEvents(w, snap.Steps, skipped)
	replayLog := func(stepID, text string) {
		if text != "" {
			sseWriteEvent(w, "log", pipelineLogEvent{Step: stepID, Text: text, Reset: true})
		}
	}
	seen := make(map[string]struct{}, len(replay))
	for _, step := range snap.Steps { // 按步骤定义顺序写，跨步骤不乱
		replayLog(step.ID, replay[step.ID])
		seen[step.ID] = struct{}{}
	}
	for stepID, text := range replay {
		if _, ok := seen[stepID]; !ok {
			replayLog(stepID, text)
		}
	}

	hb := time.NewTicker(pipelineStreamHeartbeat)
	defer hb.Stop()
	flushTicker := time.NewTicker(pipelineLogFlushInterval)
	defer flushTicker.Stop()
	var pending strings.Builder
	pendingStep := ""
	flush := func() {
		if pending.Len() == 0 {
			return
		}
		sseWriteEvent(w, "log", pipelineLogEvent{Step: pendingStep, Text: pending.String()})
		pending.Reset()
	}
	// 连接寿命上限 = 执行总超时 + 1min 余量（兜底：执行方异常消失时不留永久连接）
	limit := time.After(pipelineRunTimeout + time.Minute)
	for {
		select {
		case <-ctx.Request().Context().Done(): // 客户端断开
			return
		case <-limit:
			flush()
			sseWriteEvent(w, "error", map[string]string{"msg": "run 超时仍在 running，订阅结束"})
			return
		case <-hb.C:
			flush()
			fmt.Fprint(w, ": keep-alive\n\n")
			w.Flush()
		case <-flushTicker.C:
			flush()
		case ev := <-logCh:
			if ev.Step != pendingStep {
				flush()
				pendingStep = ev.Step
			}
			pending.WriteString(ev.Text)
			// 大块输出不必等节拍：攒满 16KB 立即写，避免前端看到明显停顿
			if pending.Len() >= 16<<10 {
				flush()
			}
		case next := <-ch:
			flush()
			if next.Status != "running" {
				// 终态补全归档字段：内存快照只有 status/steps，save() 先于 finish()
				// 落库，此刻读库即可拿到 name / definition / error / startedAt；
				// 前端拿到不完整的终态会把定义与名称冲掉
				var payload any = pipelineRunSnapshot(runID, next)
				if full, ok, err := s.db.GetPipelineRun(ctx.Request().Context(), orgID, userID, runID); err == nil && ok {
					payload = full
				}
				sseWriteEvent(w, "progress", payload)
				emitSkipEvents(w, next.Steps, skipped)
				sseWriteEvent(w, "end", map[string]string{"status": next.Status})
				return
			}
			sseWriteEvent(w, "progress", pipelineRunSnapshot(runID, next))
			emitSkipEvents(w, next.Steps, skipped)
		}
	}
}
