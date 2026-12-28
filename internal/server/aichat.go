package server

// AI 对话流式代理：多轮工具循环与 SSE 输出（prepare / payload / upstream / tool round 分段）。

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kataras/iris/v12"
	"github.com/yiiewang/workbench/internal/config"
	"github.com/yiiewang/workbench/internal/events"
	"github.com/yiiewang/workbench/internal/rag"
)

// aiUpstreamFailMsg 上游失败的用户可见原因：写入 run.err_msg，轮询恢复时
// 展示在消息末尾。只给阶段判断，上游 body 细节留在 error 事件与日志里。
func aiUpstreamFailMsg(runCtx context.Context, err error) string {
	if runCtx.Err() != nil {
		return "对话运行超时"
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "上游响应超时"
	}
	return "上游请求失败"
}

func (s *Server) handleAIChat(ctx iris.Context) {
	if !s.cfg.AI.Enabled() {
		writeFail(ctx, http.StatusServiceUnavailable, CodeAINotConfigured)
		return
	}

	var req aiChatRequest
	if err := readJSON(ctx, &req); err != nil {
		writeFail(ctx, iris.StatusBadRequest, CodeInvalidJSON)
		return
	}
	if err := validateAIMessages(req.Messages); err != "" {
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidParam, err)
		return
	}
	// 历史容错：前端重放的 assistant 消息可能带被截断的工具调用参数（max_tokens 截断），
	// 上游校验 arguments 是合法 JSON，不修就整轮 400。降级成 {} 后序列仍自洽。
	if n := sanitizeHistoryToolCalls(req.Messages); n > 0 {
		slog.Warn("ai history tool_call arguments sanitized", "count", n, "dbSession", req.DBSessionID)
	}
	gw, ok := s.cfg.AI.Chat.Gateway(req.Gateway)
	if !ok {
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidParam, "unknown or unavailable gateway: "+req.Gateway)
		return
	}
	// QAId/SessionId 会写入上游 header：限长 + 禁控制字符，防 header 注入
	if !validTraceID(req.QAId) || !validTraceID(req.SessionId) {
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidParam, "qaId/sessionId must be plain identifiers (max 64 chars)")
		return
	}

	// 后台运行上下文与请求连接解耦：客户端断开后循环继续跑完，
	// 工具执行器经 aiRunCtxKey 取用同一个 context（见 aitools.go）。
	runCtx, runCancel := context.WithTimeout(context.Background(), aiRunTimeout)
	defer runCancel()
	ctx.Values().Set(aiRunCtxKey, runCtx)

	orgID, userID := currentOrgID(ctx), currentUserID(ctx)
	run := &aiRunState{id: uuid.NewString(), orgID: orgID, userID: userID, sessionID: req.SessionId, events: []any{}}
	ctx.Values().Set(aiRunStateKey, run)
	if req.Pet {
		ctx.Values().Set(irisKeyToolGrant, s.petGrant())
	}
	if err := s.db.CreateAIRun(runCtx, orgID, userID, run.id, req.QAId, req.SessionId, req.DBSessionID); err != nil {
		serverError(ctx, "create ai run failed", err)
		return
	}
	source, trigger := events.SourceChat, "chat"
	if req.Pet {
		source, trigger = events.SourcePet, "pet_chat"
	}
	runCtx = withExecutionSource(runCtx, source, trigger)
	ctx.Values().Set(aiRunCtxKey, runCtx)
	execInput, _ := json.Marshal(map[string]any{"messages": len(req.Messages), "gateway": gw.ID})
	run.execRecorder = s.startExecution(runCtx, events.Execution{
		OrgID: orgID, UserID: userID, Kind: events.ExecutionKindAgent, Source: source, Trigger: trigger,
		SessionID: req.SessionId, RunID: run.id, InputJSON: execInput,
	})
	if run.execRecorder != nil {
		runCtx = withExecutionRecorder(runCtx, run.execRecorder)
		ctx.Values().Set(aiRunCtxKey, runCtx)
		uCtx, uCancel := context.WithTimeout(context.Background(), 3*time.Second)
		_ = run.execRecorder.Emit(uCtx, events.KindUserMessage, "user", map[string]any{"content": lastUserContent(req.Messages)}, false)
		uCancel()
	}
	// 审计：对话请求（网关 / 消息条数 / run id），内容不落库
	s.auditAIChat(ctx, run.id, req.Gateway, len(req.Messages))
	// 任一路径退出都落库最终状态；正常结束时在 [DONE] 前改为 done。
	runStatus, runErrMsg := "failed", ""
	// trace 每轮上游调用的轨迹：收尾时并入 events（失败的运行也保留已跑过的轮次）
	var trace []aiTraceStep
	defer func() {
		if len(trace) > 0 {
			run.addEvent("trace", trace)
		}
		if runStatus == "failed" && runErrMsg == "" {
			runErrMsg = "对话未完成（上游错误或运行中断）"
		}
		run.flush(s, runStatus, runErrMsg)
		if rec := run.execRecorder; rec != nil {
			bgCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			if runStatus == "done" {
				if run.finalContent != "" {
					_ = rec.Emit(bgCtx, events.KindAssistantMessage, "assistant", map[string]any{"content": run.finalContent}, false)
				}
				_ = rec.Finish(bgCtx, events.StatusDone, map[string]any{"content": run.finalContent}, "")
			} else {
				_ = rec.Emit(bgCtx, events.KindAssistantAttempt, "assistant", map[string]any{"error": runErrMsg}, false)
				_ = rec.Finish(bgCtx, events.StatusFailed, map[string]any{}, runErrMsg)
			}
			cancel()
		}
	}()

	prep := s.prepareAIChat(ctx, runCtx, &req, gw)

	// SSE 仅为镜像输出：断连后 writer 静默吞掉写入，循环继续跑完并落库。
	// 心跳在首次建流（响应头已发出）后启动，退出前必须停止。
	w := newSSEStreamWriter(ctx.ResponseWriter())
	defer w.stopHeartbeat()
	wroteHeader := false
	usageSum := aiUsage{} // Agent 多轮 token 消耗累加
	toolCallsUsed := 0    // 已执行的工具调用数（用于每轮预算提示）
	// 轮次上限：请求体可指定（复杂研究任务），与编排 llm 步共用同一个归一化
	maxRounds := normalizeMaxRounds(req.MaxRounds)

	// 自省模式（"深度思考"，仅无工具时）：初稿与修订稿走过程块，最终稿才作为正文
	if req.Reasoning && !prep.toolsOn {
		upCtx, cancel := context.WithTimeout(runCtx, aiStreamTimeout)
		defer cancel()
		opened, aerr := s.streamAIChatRefine(ctx, w, run, &prep, &req, gw, upCtx, &trace)
		if aerr != nil {
			runErrMsg = aiUpstreamFailMsg(runCtx, aerr)
			if opened {
				s.emitRunEvent(w, run, "error", map[string]string{"msg": aerr.Error()})
				return
			}
			slog.Error("ai upstream request failed", "err", aerr, "model", gw.Model)
			writeFailMsg(ctx, iris.StatusBadGateway, CodeInternalError, runErrMsg)
			return
		}
		runStatus = "done"
		return
	}

	// 每轮上游请求各配一份流式预算：审批等待可能长达数分钟（aiApprovalTimeout），
	// 若整次运行共用一个 10 分钟窗口，两次未确认的审批就会把后续轮次直接判死。
	var roundCancel context.CancelFunc
	defer func() {
		if roundCancel != nil {
			roundCancel()
		}
	}()

	for round := 0; ; round++ {
		if roundCancel != nil {
			roundCancel()
		}
		upCtx, cancel := context.WithTimeout(runCtx, aiStreamTimeout)
		roundCancel = cancel

		payload, forceAnswer, ctxParts := s.buildAIChatPayload(prep, &req, gw, round, toolCallsUsed, maxRounds)
		body, err := json.Marshal(payload)
		if err != nil {
			runErrMsg = "请求组装失败"
			serverError(ctx, "marshal ai payload failed", err)
			return
		}

		upReq, err := newAIUpstreamRequest(upCtx, prep.upstreamURL, gw.APIKey, &req, body)
		if err != nil {
			runErrMsg = "请求组装失败"
			serverError(ctx, "build ai upstream request failed", err)
			return
		}

		reqStart := time.Now()
		resp, err := aiClient.Do(upReq)
		if err != nil {
			runErrMsg = aiUpstreamFailMsg(runCtx, err)
			// 流已开（Agent 前几轮已推给前端）时只能走 SSE 错误事件，
			// HTTP 状态码已发出无法再改
			if wroteHeader {
				s.emitRunEvent(w, run, "error", map[string]string{"msg": runErrMsg})
				return
			}
			slog.Error("ai upstream request failed", "err", err, "model", gw.Model)
			writeFailMsg(ctx, iris.StatusBadGateway, CodeInternalError, runErrMsg)
			return
		}

		// 上游非 200：读有限字节拼进错误消息；未开流时按标准信封返回
		if resp.StatusCode != http.StatusOK {
			snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
			resp.Body.Close()
			msg := fmt.Sprintf("upstream %s: %s", resp.Status, strings.TrimSpace(string(snippet)))
			runErrMsg = "上游返回 " + resp.Status
			slog.Error("ai upstream error", "status", resp.StatusCode, "model", gw.Model)
			if wroteHeader {
				s.emitRunEvent(w, run, "error", map[string]string{"msg": msg})
				return
			}
			writeFailMsg(ctx, iris.StatusBadGateway, CodeInternalError, msg)
			return
		}

		if !wroteHeader {
			openAIChatStream(ctx, s, w, run, &prep)
			wroteHeader = true
		}

		// 转发 + 解析本轮流式响应（writer 断连后仍继续解析，只是不再输出）。
		// 每个正文分片即时并入后台 run 并节流落库，供刷新后按游标持续续读；
		// 原先只在整轮结束后 WriteString(res.Content)，断连期间库里看不到增量。
		reader := bufio.NewReaderSize(resp.Body, 16*1024)
		res, alive := forwardAIStream(w, reader, func(delta string) {
			run.content.WriteString(delta)
			run.maybeFlush(s)
		})
		resp.Body.Close()
		if !alive {
			return // 非镜像 writer 的断连兜底
		}
		// 本轮的轨迹快照：duration 含建连与排队，ttft 从开始读流算起
		step := aiTraceStep{
			Round:        round,
			Model:        gw.Model,
			TTFTMs:       res.TTFTMs,
			DurationMs:   time.Since(reqStart).Milliseconds(),
			FinishReason: res.FinishReason,
			Tools:        aiTraceToolNames(res.ToolCalls),
			Context:      &ctxParts,
		}
		if res.Usage != nil {
			step.PromptTokens = res.Usage.PromptTokens
			step.CompletionTokens = res.Usage.CompletionTokens
			step.TotalTokens = res.Usage.TotalTokens
		}
		// 聚合本轮 token 消耗（Agent 多轮累加）
		usageSum.PromptTokens += step.PromptTokens
		usageSum.CompletionTokens += step.CompletionTokens
		usageSum.TotalTokens += step.TotalTokens

		// 工具轮：模型请求调工具 → SSE 通知前端 → 后端执行 → 结果回传 → 下一轮
		if prep.toolsOn && !forceAnswer && res.FinishReason == "tool_calls" && len(res.ToolCalls) > 0 {
			var failures int
			prep.msgs, failures = s.runAIChatToolRound(ctx, w, run, prep.msgs, res, round, maxRounds)
			step.ToolFailures = failures
			trace = append(trace, step)
			toolCallsUsed += len(res.ToolCalls)
			continue
		}

		// 最终轮（stop / 无工具请求 / 达到轮数上限）：usage / trace 事件 + 统一结束标记
		run.finalContent = res.Content
		trace = append(trace, step)
		if usageSum.TotalTokens > 0 {
			sseWriteEvent(w, "usage", usageSum)
			run.addEvent("usage", usageSum)
		}
		sseWriteEvent(w, "trace", trace)
		if _, werr := io.WriteString(w, "data: [DONE]\n\n"); werr != nil {
			return
		}
		w.Flush()
		runStatus = "done"
		// 记忆自动整理：pet 模式跳过 auto 抽取，只走桌宠整理器（source=pet）
		if req.Pet {
			s.asyncOrganizePetMemory(runCtx, orgID, userID, "pet-chat", lastUserContent(req.Messages), run.content.String())
		} else {
			s.asyncExtractMemories(runCtx, orgID, userID, gw, req.SessionId,
				lastUserContent(req.Messages), run.content.String())
		}
		return
	}
}

// aiTraceStep 一轮上游调用的耗时与消耗快照（会话轨迹的最小单元）。
// 每轮结束追加一条，最终随 SSE trace 事件下发并写入 ai_runs.events（event: trace），
// 刷新后由前端回放；工具参数与结果不在轨迹里，见对应的 tool_call / tool_result 事件。
type aiTraceStep struct {
	Round            int      `json:"round"`
	Model            string   `json:"model"`
	TTFTMs           int64    `json:"ttft_ms"`     // 开始读流 → 首个增量分片
	DurationMs       int64    `json:"duration_ms"` // 发出请求 → 流结束（含建连与排队）
	PromptTokens     int64    `json:"prompt_tokens"`
	CompletionTokens int64    `json:"completion_tokens"`
	TotalTokens      int64    `json:"total_tokens"`
	FinishReason     string   `json:"finish_reason,omitempty"`
	Tools            []string `json:"tools,omitempty"`         // 本轮请求的工具名
	ToolFailures     int      `json:"tool_failures,omitempty"` // 返回 error 的调用数
	// Context 本轮请求的上下文构成（估算）：系统提示词 / 注入的检索片段 /
	// 工具定义 / 历史与当前问题，用于判断上下文被谁占用
	Context *aiContextBreakdown `json:"context,omitempty"`
}

// aiContextBreakdown 一轮请求的上下文构成（估算 token）。
// 网关只返回 prompt_tokens 总量、不返回分项，故四项为按字符估算，之和可在
// 同一量级上对照 prompt_tokens，但不保证逐 token 相等。
type aiContextBreakdown struct {
	System  int64 `json:"system"`
	RAG     int64 `json:"rag"`
	Tools   int64 `json:"tools"`
	History int64 `json:"history"`
}

// aiEstimateTokens 按字符估算 token：ASCII 约 4 字符 / token，非 ASCII
// （中日韩等）约 1 字符 / token。只用于上下文构成的可观测量级，不追求精确。
func aiEstimateTokens(s string) int64 {
	var ascii, wide int64
	for _, r := range s {
		if r < 0x80 {
			ascii++
		} else {
			wide++
		}
	}
	return (ascii+3)/4 + wide
}

// aiTraceToolNames 提取本轮工具调用的名字（无调用时返回 nil，JSON 里省略字段）
func aiTraceToolNames(calls []aiToolCall) []string {
	if len(calls) == 0 {
		return nil
	}
	names := make([]string, len(calls))
	for i, c := range calls {
		names[i] = c.Function.Name
	}
	return names
}

// aiChatPrep 一次对话的上游恒定部分：端点、工具开关、消息体与 RAG 上下文。
type aiChatPrep struct {
	upstreamURL string
	toolsOn     bool
	petMode     bool
	msgs        []aiMessage
	ragHits     []rag.Hit // SSE 首帧推送用；推送后置 nil
	// ragPromptHits 后续轮的摘要数据（ragHits 置 nil 后仍要保留）
	ragPromptHits []rag.Hit
	ragMsg        *aiMessage
}

// prepareAIChat 组装上游请求的恒定部分：端点归一化、工具开关解析、
// Agent 系统提示注入、RAG 前置检索（失败/超时静默降级）。
func (s *Server) prepareAIChat(ctx iris.Context, runCtx context.Context, req *aiChatRequest, gw config.ChatGateway) aiChatPrep {
	// base_url 兼容两种写法：网关根（…/v1，自动追加 /chat/completions）
	// 或完整端点（…/v1/chat/completions，原样使用），避免配置歧义导致 404。
	prep := aiChatPrep{upstreamURL: normalizeAIEndpoint(gw.BaseURL)}
	prep.toolsOn = s.cfg.AI.Chat.Tools
	if gw.Tools != nil {
		prep.toolsOn = *gw.Tools
	}
	prep.msgs = req.Messages
	if req.Pet {
		prep.petMode = true
		prep.toolsOn = true
	}
	// Agent 模式注入系统提示：平台角色 + 当前时间（模型无时间感知，
	// 此前任务日期全靠猜）+ 写操作前置说明要求（先解释计划再请求确认）
	if prep.toolsOn {
		prep.msgs = append([]aiMessage{{Role: "system", Content: aiSystemPrompt(time.Now())}}, prep.msgs...)
	}
	// 长期记忆：pinned + 与这句话相关的若干条（与任务执行共用同一张表）
	if mem := s.memoryPreamble(runCtx, currentOrgID(ctx), currentUserID(ctx), ragQueryFrom(req.Messages)); mem != "" {
		prep.msgs = append(prep.msgs, aiMessage{Role: "system", Content: mem})
	}
	if req.Pet {
		if wm := s.petWorkingMemoryPrompt(currentOrgID(ctx), currentUserID(ctx)); wm != "" {
			prep.msgs = append(prep.msgs, aiMessage{Role: "system", Content: wm})
		}
	}
	// RAG 前置检索：用最新一条 user 消息在其个人文件中做语义检索。
	// 完整片段只在首轮注入；后续轮换成摘要（编号与行号不变），因为每轮请求
	// 都是无状态的完整 messages，直接移除会让模型丢失已注入的内容。
	if s.rag == nil {
		return prep
	}
	q := ragQueryFrom(req.Messages)
	if q == "" {
		return prep
	}
	hits, err := s.rag.Search(runCtx, currentOrgID(ctx), currentUserID(ctx), q, ragSearchTopK)
	switch {
	case err != nil:
		slog.Warn("rag: search failed, fallback to no context", "err", err)
	case len(hits) > 0:
		// 可观测性：哪些回答参考了哪些文件 + 实际距离
		// （distance 观测值是 max_distance 阈值调参的唯一依据）
		files := make([]string, len(hits))
		for i, h := range hits {
			files[i] = fmt.Sprintf("%s(%.3f)", h.Path, h.Distance)
		}
		slog.Info("rag: context injected", "user", currentUserID(ctx),
			"query", truncateStr(q, 100), "hits", len(hits), "files", files)
		prep.ragHits = hits
		prep.ragPromptHits = hits
		msg := aiMessage{Role: "system", Content: rag.ContextPrompt(hits)}
		prep.ragMsg = &msg
	}
	return prep
}

// buildAIChatPayload 组装本轮上游请求体，返回 payload、是否已进入强制回答轮，
// 以及本轮上下文构成（估算 token）。每轮按需组装 messages，不改动 prep.msgs 本身：
//  1. 检索片段首轮给全文、后续轮给摘要，避免整段原文随每轮重发；
//  2. 工具轮显式告知剩余轮次，避免预算隐到最后一轮才收敛
//     （实测 6 轮 thinking 逐轮膨胀到 29070 字）。
//
// 工具轮次用尽后不再携带 tools：模型只能文本回答，否则上限轮模型仍可能请求调工具
// 被掐断，表现为"只有工具卡片没有回答"。
func (s *Server) buildAIChatPayload(prep aiChatPrep, req *aiChatRequest, gw config.ChatGateway, round, toolCallsUsed, maxRounds int) (map[string]any, bool, aiContextBreakdown) {
	forceAnswer := round >= maxRounds

	// 上下文构成：系统提示词单列；检索片段与工具定义在下面按实际注入量累加；
	// 其余消息（历史问题、工具调用参数与结果）计入 history
	var bd aiContextBreakdown
	for _, m := range prep.msgs {
		if m.Role == "system" {
			bd.System += aiEstimateTokens(m.Content)
			continue
		}
		bd.History += aiMessageTokens(m)
	}

	payloadMsgs := make([]aiMessage, len(prep.msgs), len(prep.msgs)+2)
	copy(payloadMsgs, prep.msgs)
	if prep.ragMsg != nil {
		if round == 0 {
			payloadMsgs = append(payloadMsgs, *prep.ragMsg)
			bd.RAG += aiEstimateTokens(prep.ragMsg.Content)
		} else {
			brief := ragBriefPrompt(prep.ragPromptHits)
			payloadMsgs = append(payloadMsgs, aiMessage{Role: "system", Content: brief})
			bd.RAG += aiEstimateTokens(brief)
		}
	}
	if prep.toolsOn && !forceAnswer && round > 0 {
		hint := fmt.Sprintf(
			"工具轮次预算：剩余 %d 轮（已调用 %d 次工具）。信息足够时直接给出最终回答。",
			maxRounds-round, toolCallsUsed)
		payloadMsgs = append(payloadMsgs, aiMessage{Role: "system", Content: hint})
		bd.System += aiEstimateTokens(hint)
	}

	payload := map[string]any{
		"model":    gw.Model,
		"messages": payloadMsgs,
		"stream":   true,
		// 流式响应末尾带 usage 分片（token 消耗统计）；网关不支持时
		// 分片缺失，前端不显示消耗（无害降级）
		"stream_options": map[string]any{"include_usage": true},
	}
	if s.cfg.AI.Chat.Thinking {
		payload["chat_template_kwargs"] = map[string]any{"thinking": true}
	}
	if req.MaxTokens > 0 {
		payload["max_tokens"] = req.MaxTokens
	}
	switch req.ReasoningEffort {
	case "low", "medium", "high", "max":
		payload["reasoning_effort"] = req.ReasoningEffort
	}
	if prep.toolsOn && !forceAnswer {
		var catalog []aiTool
		if prep.petMode {
			catalog = s.petTools()
		} else {
			catalog = s.allTools()
		}
		tools := aiToolsPayload(catalog)
		payload["tools"] = tools
		payload["tool_choice"] = "auto"
		// 工具定义按实际下发的 JSON 估算（每轮固定开销，通常是最容易被忽略的一块）
		if b, err := json.Marshal(tools); err == nil {
			bd.Tools = aiEstimateTokens(string(b))
		}
	}
	return payload, forceAnswer, bd
}

// aiMessageTokens 单条消息的估算 token：正文 + 工具调用的名字与参数
func aiMessageTokens(m aiMessage) int64 {
	n := aiEstimateTokens(m.Content)
	for _, tc := range m.ToolCalls {
		n += aiEstimateTokens(tc.Function.Name) + aiEstimateTokens(tc.Function.Arguments)
	}
	return n
}

// newAIUpstreamRequest 构造上游请求：鉴权头 + SSE Accept + 链路排障 header。
func newAIUpstreamRequest(ctx context.Context, endpoint, apiKey string, req *aiChatRequest, body []byte) (*http.Request, error) {
	upReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	upReq.Header.Set("Content-Type", "application/json")
	upReq.Header.Set("Authorization", "Bearer "+apiKey)
	upReq.Header.Set("Accept", "text/event-stream")
	// 链路排障三件套：每次模型调用新生成 Request-Id；QA/Session 由前端传入后透传
	upReq.Header.Set("X-Model-Request-Id", uuid.NewString())
	if req.QAId != "" {
		upReq.Header.Set("X-QA-Id", req.QAId)
	}
	if req.SessionId != "" {
		upReq.Header.Set("X-Session-Id", req.SessionId)
	}
	return upReq, nil
}

// openAIChatStream 首次建流时写 SSE 响应头，并推送 run_id 与 RAG 命中：
// runId 供断连/刷新后轮询 /api/ai/runs/{id} 恢复；RAG 引用卡片数据一次性下发
// （编号/路径/起始行/原文，前端挂在当前回答气泡上）。
func openAIChatStream(ctx iris.Context, s *Server, w aiStreamWriter, run *aiRunState, prep *aiChatPrep) {
	ctx.ContentType("text/event-stream; charset=utf-8")
	ctx.Header("Cache-Control", "no-cache")
	ctx.Header("X-Accel-Buffering", "no")
	ctx.StatusCode(iris.StatusOK)
	// 头部已发出，可以安全写注释帧：审批等待/长工具执行期间靠它保活
	if hb, ok := w.(*sseStreamWriter); ok {
		hb.startHeartbeat()
	}
	s.emitRunEvent(w, run, "run_id", map[string]string{"id": run.id})
	if prep.ragHits != nil {
		data := map[string]any{"hits": prep.ragHits}
		s.emitRunEvent(w, run, "rag_hits", data)
		prep.ragHits = nil
	}
}

// runAIChatToolRound 执行一轮工具调用：SSE 通知前端 → 执行（写类工具走审批）→
// 结果回传下一轮 messages。每个工具轮落一次快照，断连期间也能看到完成到哪一步。
// 返回值 failures 为返回 error 的调用数（供会话轨迹统计工具失败）。
func (s *Server) runAIChatToolRound(ctx iris.Context, w aiStreamWriter, run *aiRunState, msgs []aiMessage, res aiRoundResult, round, maxRounds int) ([]aiMessage, int) {
	calls := sanitizeToolCalls(res.ToolCalls)
	msgs = append(msgs, aiMessage{Role: "assistant", Content: res.Content, ToolCalls: calls})
	if run != nil && run.execRecorder != nil {
		evtCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		_ = run.execRecorder.Emit(evtCtx, events.KindAssistantMessage, "assistant", map[string]any{
			"content":   res.Content,
			"toolCalls": eventToolCalls(calls),
		}, false)
		cancel()
	}
	failures := 0
	for _, call := range res.ToolCalls {
		s.emitRunEvent(w, run, "tool_call", call)
		if run != nil && run.execRecorder != nil {
			callCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			_ = run.execRecorder.Emit(callCtx, events.KindToolCall, "assistant", map[string]any{
				"id":        call.ID,
				"name":      call.Function.Name,
				"arguments": call.Function.Arguments,
			}, false)
			cancel()
		}
		result := s.runToolWithApproval(ctx, w, call)
		// 工具失败的统一约定：返回带 error 字段的对象（见 execAITool）
		if m, ok := result.(map[string]any); ok && m["error"] != nil {
			failures++
		}
		data := map[string]any{
			"id":     call.ID,
			"name":   call.Function.Name,
			"result": result,
		}
		s.emitRunEvent(w, run, "tool_result", data)
		if run != nil && run.execRecorder != nil {
			resCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			_ = run.execRecorder.Emit(resCtx, events.KindToolResult, "tool", data, false)
			cancel()
		}
		resultJSON, _ := json.Marshal(result)
		msgs = append(msgs, aiMessage{Role: "tool", ToolCallID: call.ID, Content: string(resultJSON)})
	}
	run.flush(s, "running", "")
	// 下一轮即上限轮：提醒模型收尾，避免轮次耗尽仍无文本输出
	if round+1 >= maxRounds {
		msgs = append(msgs, aiMessage{Role: "system", Content: "工具调用轮次已达上限。请停止调用工具，基于以上已获得的工具结果直接回答用户问题；信息不足的部分明确说明，不要编造。"})
	}
	return msgs, failures
}

// refineInstruction 自省模式每轮修订的指令：要完整替换稿，不是修改说明。
// 只给差异会让调用方拿到半篇，下游还得自己拼。
const refineInstruction = "请审阅上一条草稿的遗漏、错误与表述问题，然后直接输出改进后的完整版本：" +
	"不要复述修改说明，不要只写差异段落，输出即最终交付物。"

// streamAIChatRefine 会话侧自省（"深度思考"，仅无工具时启用）：第 1 轮出初稿，
// 之后每轮以「原对话 + 上一稿 + 修订指令」请求上游，共 total 轮。
//
// 前几稿不经正文增量，而是经 refine_delta 下发、由前端放进过程块；最后一稿才写
// run.content。这样正文缓冲始终只有最终稿，断连按游标恢复时不会出现多稿拼接，
// 会话快照的体积也只按一稿增长。
// 返回 opened 表示 SSE 头已发出（之后出错只能走 error 事件，不能再改状态码）。
func (s *Server) streamAIChatRefine(ctx iris.Context, w aiStreamWriter, run *aiRunState, prep *aiChatPrep,
	req *aiChatRequest, gw config.ChatGateway, upCtx context.Context, trace *[]aiTraceStep) (bool, error) {
	total := normalizeRefineRounds(req.MaxRounds)
	opened := false
	usageSum := aiUsage{}
	current := ""
	for round := 1; round <= total; round++ {
		final := round == total
		payload, _, ctxParts := s.buildAIChatPayload(*prep, req, gw, round-1, 0, total)
		msgs, _ := payload["messages"].([]aiMessage)
		if round > 1 {
			msgs = append(append([]aiMessage{}, msgs...),
				aiMessage{Role: "assistant", Content: current},
				aiMessage{Role: "user", Content: refineInstruction})
		}
		payload["messages"] = msgs

		body, err := json.Marshal(payload)
		if err != nil {
			return opened, err
		}
		upReq, err := newAIUpstreamRequest(upCtx, prep.upstreamURL, gw.APIKey, req, body)
		if err != nil {
			return opened, err
		}
		start := time.Now()
		resp, err := aiClient.Do(upReq)
		if err != nil {
			return opened, err
		}
		if resp.StatusCode != http.StatusOK {
			snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
			resp.Body.Close()
			return opened, fmt.Errorf("upstream %s: %s", resp.Status, strings.TrimSpace(string(snippet)))
		}
		if !opened {
			openAIChatStream(ctx, s, w, run, prep)
			opened = true
		}
		stage := map[string]any{"round": round, "total": total, "phase": "revise"}
		if round == 1 {
			stage["phase"] = "draft"
		}
		sseWriteEvent(w, "refine", stage)
		run.addEvent("refine", stage)

		// 草稿轮把上游原始分片吞掉，只转发自定义的 refine_delta；最终轮照常镜像
		out := w
		if !final {
			out = discardStreamWriter{}
		}
		reader := bufio.NewReaderSize(resp.Body, 16*1024)
		res, alive := forwardAIStream(out, reader, func(delta string) {
			if final {
				run.content.WriteString(delta)
				run.maybeFlush(s)
				return
			}
			sseWriteEvent(w, "refine_delta", map[string]string{"text": delta})
		})
		resp.Body.Close()
		if !alive {
			return opened, nil
		}

		step := aiTraceStep{
			Round:        round - 1,
			Model:        gw.Model,
			TTFTMs:       res.TTFTMs,
			DurationMs:   time.Since(start).Milliseconds(),
			FinishReason: res.FinishReason,
			Context:      &ctxParts,
		}
		if res.Usage != nil {
			step.PromptTokens = res.Usage.PromptTokens
			step.CompletionTokens = res.Usage.CompletionTokens
			step.TotalTokens = res.Usage.TotalTokens
			usageSum.PromptTokens += res.Usage.PromptTokens
			usageSum.CompletionTokens += res.Usage.CompletionTokens
			usageSum.TotalTokens += res.Usage.TotalTokens
		}
		*trace = append(*trace, step)

		if strings.TrimSpace(res.Content) == "" {
			return opened, fmt.Errorf("empty draft in refine round %d", round)
		}
		current = res.Content
	}

	if usageSum.TotalTokens > 0 {
		sseWriteEvent(w, "usage", usageSum)
		run.addEvent("usage", usageSum)
	}
	sseWriteEvent(w, "trace", *trace)
	if _, err := io.WriteString(w, "data: [DONE]\n\n"); err != nil {
		return opened, err
	}
	w.Flush()
	run.finalContent = current
	// 记忆自动整理：正文只含最终稿（草稿走 refine_delta），与正常路径同一套抽取
	if req.Pet {
		s.asyncOrganizePetMemory(upCtx, run.orgID, run.userID, "pet-chat", lastUserContent(req.Messages), run.content.String())
	} else {
		s.asyncExtractMemories(upCtx, run.orgID, run.userID, gw, req.SessionId,
			lastUserContent(req.Messages), run.content.String())
	}
	return opened, nil
}
