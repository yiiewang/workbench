package server

// 编排执行装配：把 internal/pipeline 引擎接到平台已有能力上。
//   tool/<name> → 复用 AI 工具注册表（合成 iris.Context，工具层零改动）
//   api/<path>  → 站内 /api/* 自请求（自签 token 带当前用户身份）
//   llm         → 一次生成（上游按流读取、后台汇总）；带 with.tools 时走 Agent 工具循环
// 运行中进度与步骤日志留在内存（pipeline_live.go），终态才写 pipeline_runs；
// 查询接口形态照 ai_runs。

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kataras/iris/v12"
	"github.com/yiiewang/workbench/internal/db"
	"github.com/yiiewang/workbench/internal/pipeline"
)

// captureWriter 内部调用用的最小 ResponseWriter（不走网络）
type captureWriter struct {
	header http.Header
	body   bytes.Buffer
	status int
}

func newCaptureWriter() *captureWriter {
	return &captureWriter{header: make(http.Header), status: http.StatusOK}
}

func (w *captureWriter) Header() http.Header         { return w.header }
func (w *captureWriter) Write(p []byte) (int, error) { return w.body.Write(p) }
func (w *captureWriter) WriteHeader(code int)        { w.status = code }
func (w *captureWriter) Flush()                      {}

// withToolContext 从 app 的 ContextPool 造一个不与真实请求绑定的 ctx，预置身份
// Values；Request().Context() 直接用后台 run ctx，天然衔接 aiToolRunCtx。
func (s *Server) withToolContext(ctx context.Context, orgID, userID int64, fn func(iris.Context) any) any {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://pipeline.internal/", nil)
	if err != nil {
		return map[string]any{"error": "build tool context failed: " + err.Error()}
	}
	ictx := s.app.ContextPool.Acquire(newCaptureWriter(), req)
	defer s.app.ContextPool.Release(ictx)
	ictx.Values().Set("userID", userID)
	ictx.Values().Set("orgID", orgID)
	// 真实请求的 userName/orgName 由 auth 中间件写入，工具层依赖它们拼
	// 用户目录（userRoot）；定时任务没有中间件，这里按 id 反查补齐，
	// 否则 userRoot 返回空串（表现为 reindex_files 扫空目录"成功"结束）
	if s.db != nil {
		if orgName, userName, err := s.db.GetUserNames(ctx, orgID, userID); err == nil {
			ictx.Values().Set("userName", userName)
			ictx.Values().Set("orgName", orgName)
		}
	}
	return fn(ictx)
}

func containsString(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

// execPipelineTool 执行一次 AI 工具：写类工具必须在 allowWrite 中显式授权
func (s *Server) execPipelineTool(ctx context.Context, name string, args map[string]any, def pipeline.Definition, rctx *pipeline.RunContext) (any, error) {
	tool := s.aiToolByName(name)
	if tool == nil {
		return nil, fmt.Errorf("unknown tool %q", name)
	}
	if tool.NeedApproval && !containsString(def.AllowWrite, name) {
		return nil, fmt.Errorf("write tool %q must be listed in allowWrite", name)
	}
	argsJSON, _ := json.Marshal(args)
	call := aiToolCall{
		ID:       "pipe-" + uuid.NewString(),
		Type:     "function",
		Function: aiToolCallFunction{Name: name, Arguments: string(argsJSON)},
	}
	result := s.withToolContext(ctx, rctx.OrgID, rctx.UserID, func(ictx iris.Context) any {
		// 参数级预授权：把本次流程的 allowWrite 带进工具上下文，
		// send_email 用它校验「发往本人以外地址」是否有 email:<地址> 授权。
		ictx.Values().Set("jobAllowWrite", def.AllowWrite)
		return s.execAITool(ictx, call)
	})
	if m, ok := result.(map[string]any); ok {
		if e, ok := m["error"].(string); ok && e != "" {
			return nil, fmt.Errorf("%s", e)
		}
	}
	return result, nil
}

func (s *Server) execPipelineLLM(stepID string, ctx context.Context, args map[string]any, def pipeline.Definition, rctx *pipeline.RunContext) (any, error) {
	prompt, _ := args["prompt"].(string)
	if strings.TrimSpace(prompt) == "" {
		return nil, fmt.Errorf("llm step requires prompt")
	}
	// 由 ai 类型归一化来的 llm 步：执行时重新渲染任务数据与 RAG，避免把当天数据写死。
	if r, ok := args["render"].(map[string]any); ok {
		name, _ := r["name"].(string)
		contextJSON, _ := r["context"].(string)
		rendered, rerr := s.renderTaskContext(ctx, rctx.OrgID, rctx.UserID, name, json.RawMessage(contextJSON), prompt, false)
		if rerr != nil {
			return nil, rerr
		}
		prompt = rendered
	}
	names, err := stepToolNames(args)
	if err != nil {
		return nil, err
	}
	rctx.Logf(stepID, "prompt %d 字%s", len([]rune(prompt)), formatToolNames(names))
	if len(names) == 0 {
		start := time.Now()
		var firstAt time.Duration
		generated, next := 0, 2000
		content, err := s.aiChatOnce(ctx, prompt, func(kind, text string) {
			if firstAt == 0 {
				firstAt = time.Since(start)
				rctx.Logf(stepID, "上游首字 %s", formatLogDuration(firstAt))
			}
			if kind != "content" {
				return
			}
			// 逐块记日志太吵：每累计 2000 字记一条，看得到推进即可
			generated += len([]rune(text))
			if generated >= next {
				rctx.Logf(stepID, "已生成 %d 字", generated)
				next = generated + 2000
			}
		})
		if err != nil {
			return nil, err
		}
		rctx.Logf(stepID, "生成 %d 字", len([]rune(content)))
		return content, nil
	}
	content, reasoning, err := s.aiChatAgent(stepID, ctx, prompt, names, def, rctx)
	rctx.SetReasoning(stepID, reasoning)
	return content, err
}

// formatLogDuration 日志里的时长：820ms / 2.4s / 2m28s / 1h05m
func formatLogDuration(d time.Duration) string {
	ms := d.Milliseconds()
	switch {
	case ms < 1000:
		return strconv.FormatInt(ms, 10) + "ms"
	case ms < 10_000:
		return strconv.FormatFloat(float64(ms)/1000, 'f', 1, 64) + "s"
	case ms < 60_000:
		return strconv.FormatInt(ms/1000, 10) + "s"
	case ms < 3_600_000:
		return fmt.Sprintf("%dm%02ds", ms/60_000, ms%60_000/1000)
	default:
		return fmt.Sprintf("%dh%02dm", ms/3_600_000, ms%3_600_000/60_000)
	}
}

// formatFirstByte 首字延迟：一轮没有任何增量时记"无增量"（0 不是真实耗时）
func formatFirstByte(d time.Duration) string {
	if d <= 0 {
		return "无增量"
	}
	return formatLogDuration(d)
}

// formatToolNames 日志里的工具清单（空清单不输出）
func formatToolNames(names []string) string {
	if len(names) == 0 {
		return "，无工具"
	}
	return "，工具 [" + strings.Join(names, ",") + "]"
}

// execPipelineAPI 调用站内 /api/*：自签 token 携带当前用户身份，
// 非 GET 方法需在 allowWrite 里按 "api/<path>" 显式授权。
func (s *Server) execPipelineAPI(ctx context.Context, name string, args map[string]any, def pipeline.Definition, rctx *pipeline.RunContext) (any, error) {
	path, method, err := resolveAPIRequest(name, args, def)
	if err != nil {
		return nil, err
	}
	target := path
	if q, ok := args["query"].(map[string]any); ok && len(q) > 0 {
		values := url.Values{}
		for k, v := range q {
			values.Set(k, fmt.Sprint(v))
		}
		target += "?" + values.Encode()
	}
	var body io.Reader
	if args["body"] != nil {
		b, err := json.Marshal(args["body"])
		if err != nil {
			return nil, err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, "http://pipeline.internal"+target, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+GenerateToken(rctx.UserID, s.tokenSecret, 1))
	req.Header.Set("X-Org-Id", strconv.FormatInt(rctx.OrgID, 10))
	req.Header.Set("Accept-Encoding", "identity")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	w := newCaptureWriter()
	s.app.ServeHTTP(w, req)

	var env Response
	if err := json.Unmarshal(w.body.Bytes(), &env); err != nil {
		return nil, fmt.Errorf("api %s returned non-JSON (status %d)", path, w.status)
	}
	if w.status < 200 || w.status >= 300 || env.Code != CodeOK {
		return nil, fmt.Errorf("api %s: status %d code %d msg %s", path, w.status, env.Code, env.Msg)
	}
	return env.Data, nil
}

// runPipeline 编排执行核心：与 HTTP 上下文解耦，AI 工具 / HTTP 直调 /
// 定时任务触发共用。运行中进度进内存 hub，终态落一次库，返回步骤结果与最终错误。
func (s *Server) runPipeline(ctx context.Context, orgID, userID int64, runID string, def pipeline.Definition) ([]pipeline.StepResult, error) {
	defJSON, _ := json.Marshal(def)
	if err := s.db.CreatePipelineRun(ctx, orgID, userID, runID, def.Name, string(defJSON)); err != nil {
		return nil, fmt.Errorf("create pipeline run: %w", err)
	}
	save := func(status, errMsg string, results []pipeline.StepResult) {
		stepsJSON, _ := json.Marshal(results)
		if err := s.db.SavePipelineRun(context.Background(), orgID, userID, db.PipelineRun{
			ID: runID, Status: status, Steps: stepsJSON, Error: errMsg,
		}); err != nil {
			slog.Warn("pipeline run flush failed", "run", runID, "err", err)
		}
	}

	rctx := pipeline.NewRunContext(orgID, userID)
	// 步骤日志：执行器写 RunContext，运行中直推 SSE（pipelineLive.log），
	// 终态随 attachLogs 归档进 StepResult.Log
	rctx.SetLogHook(func(stepID, text string) { s.pipelineLive.log(runID, stepID, text) })
	exec := func(stepCtx context.Context, stepID, kind, name string, stepArgs map[string]any, rctx *pipeline.RunContext) (any, error) {
		start := time.Now()
		rctx.Logf(stepID, "开始 %s：%s", kind, name)
		var (
			out any
			err error
		)
		switch kind {
		case "tool":
			out, err = s.execPipelineTool(stepCtx, name, stepArgs, def, rctx)
		case "llm":
			out, err = s.execPipelineLLM(stepID, stepCtx, stepArgs, def, rctx)
		case "api":
			out, err = s.execPipelineAPI(stepCtx, name, stepArgs, def, rctx)
		default:
			err = fmt.Errorf("unknown step kind %q", kind)
		}
		if err != nil {
			rctx.Logf(stepID, "失败（%s）：%v", formatLogDuration(time.Since(start)), err)
		} else {
			rctx.Logf(stepID, "完成（%s）", formatLogDuration(time.Since(start)))
		}
		return out, err
	}
	// 运行中的进度只进内存 hub（订阅方由 SSE 直推），库里只写终态：
	// 状态迁移次数是「步骤数 × 尝试次数」，逐次落库会重复序列化已完成的
	// 大输出，且让 pipeline_runs 变成消息总线（见 pipeline_live.go）。
	s.pipelineLive.start(runID)
	runner := pipeline.NewRunner(exec, func(results []pipeline.StepResult) {
		s.pipelineLive.update(runID, results)
	})
	results, runErr := runner.Run(ctx, def, rctx)
	status, errMsg := "done", ""
	if runErr != nil {
		status, errMsg = "failed", runErr.Error()
	}
	// 先把内存里累积的步骤日志并进结果，再归档终态、摘内存态：
	// 读取方任一时刻看到的都是「内存里 running」或「库里终态（含日志）」
	s.pipelineLive.attachLogs(runID, results)
	save(status, errMsg, results)
	s.pipelineLive.finish(runID, status, results)
	return results, runErr
}

// aiJobIDFromArgs 解析 run_pipeline 的可选 jobId（JSON number/string 都可能）。
func aiJobIDFromArgs(v any) int64 {
	switch n := v.(type) {
	case float64:
		return int64(n)
	case int64:
		return n
	case int:
		return int64(n)
	case json.Number:
		i, _ := n.Int64()
		return i
	case string:
		i, _ := strconv.ParseInt(n, 10, 64)
		return i
	}
	return 0
}

// execRunPipeline AI 工具入口：整条流程一次审批，按序执行（运行态在内存、
// 终态归档，步骤日志随结果落库）。结果只回传步骤摘要，完整输出与日志由
// GET /api/pipeline/runs/{id} 查询。
func execRunPipeline(s *Server, ctx iris.Context, args map[string]any) any {
	raw, err := json.Marshal(args)
	if err != nil {
		return map[string]any{"error": "invalid pipeline arguments"}
	}
	var def pipeline.Definition
	if err := json.Unmarshal(raw, &def); err != nil {
		return map[string]any{"error": "invalid pipeline definition: " + err.Error()}
	}
	if err := def.Validate(); err != nil {
		return map[string]any{"error": "invalid pipeline definition: " + err.Error()}
	}

	orgID, userID := currentOrgID(ctx), currentUserID(ctx)
	// 可选关联任务：只补一条 job_runs 历史，不读取/覆盖任务本身的 Definition
	var linkedJob *db.AIJob
	if jobID := aiJobIDFromArgs(args["jobId"]); jobID > 0 {
		job, err := s.db.GetAIJob(ctx.Request().Context(), orgID, userID, jobID)
		if err != nil {
			return map[string]any{"error": "load job failed: " + err.Error()}
		}
		if job == nil {
			return map[string]any{"error": fmt.Sprintf("job %d not found or not owned by current user", jobID)}
		}
		linkedJob = job
	}

	start := time.Now()
	runID := uuid.NewString()
	results, runErr := s.runPipeline(aiToolRunCtx(ctx), orgID, userID, runID, def)
	status, errMsg := "done", ""
	if runErr != nil {
		status, errMsg = "failed", runErr.Error()
	}
	if linkedJob != nil {
		stepsSummary := summarizeAIJobResults(results, runErr)
		dbStatus := "ok"
		if runErr != nil {
			dbStatus = "error: " + runErr.Error()
		}
		// 用独立 ctx：runCtx 可能已因超时/断连取消；不重复发通知（对话里已有回复）
		_ = s.db.MarkAIJobRunDetail(context.Background(), linkedJob.ID, db.AIJobRun{
			Status: dbStatus, Output: "[AI 对话触发] " + stepsSummary,
			TargetType: linkedJob.TargetType, PipelineRunID: runID,
			StepsSummary: stepsSummary, ErrMsg: errMsg,
			DurationMs: time.Since(start).Milliseconds(),
			FinishedAt: time.Now().Format("2006-01-02 15:04:05"),
		})
	}

	brief := make([]map[string]any, 0, len(results))
	for _, r := range results {
		brief = append(brief, map[string]any{
			"id": r.ID, "uses": r.Uses, "status": r.Status,
			"error": r.Error, "durationMs": r.DurationMs,
		})
	}
	out := map[string]any{
		"runId":  runID,
		"name":   def.Name,
		"status": status,
		"error":  errMsg,
		"steps":  brief,
		"note":   "完整步骤输出可用 GET /api/pipeline/runs/{id} 查询；断连后状态仍会落库",
	}
	if linkedJob != nil {
		out["jobId"] = linkedJob.ID
		out["jobRunRecorded"] = true
	}
	return out
}

// ============================================================
// 编排运行状态查询（客户端断开后仍可查到每步结果）
// ============================================================

func (s *Server) handlePipelineRunsList(ctx iris.Context) {
	limit := queryLimit(ctx)
	runs, err := s.db.ListPipelineRuns(ctx.Request().Context(), currentOrgID(ctx), currentUserID(ctx), limit)
	if err != nil {
		serverError(ctx, "list pipeline runs failed", err)
		return
	}
	writeOK(ctx, map[string]any{"runs": runs})
}

func (s *Server) handlePipelineRunGet(ctx iris.Context) {
	runID := ctx.Params().Get("id")
	run, ok, err := s.db.GetPipelineRun(ctx.Request().Context(), currentOrgID(ctx), currentUserID(ctx), runID)
	if err != nil {
		serverError(ctx, "get pipeline run failed", err)
		return
	}
	if !ok {
		writeFail(ctx, iris.StatusNotFound, CodeNotFound)
		return
	}
	// 运行中的步骤结果只在内存里（终态才归档），查详情时覆盖上去，
	// 让「立即执行」后的轮询与刷新也能看到当前进度与已产生的日志
	if snap, live := s.pipelineLive.snapshotWithLogs(runID); live {
		run.Status = snap.Status
		run.Steps = pipelineStepsJSON(snap.Steps)
	}
	writeOK(ctx, run)
}
