package server

// 定时任务的非流式 Agent 循环：模型只能看到 job 白名单里的工具，
// 白名单同时是该步的静态预授权（定时执行无界面审批）。

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/yiiewang/workbench/internal/config"
	"github.com/yiiewang/workbench/internal/pipeline"
)

// aiChatCompletion 非流式调用上游 /chat/completions，返回回复消息与 finish_reason。
func (s *Server) aiChatCompletion(ctx context.Context, payload map[string]any) (aiMessage, string, error) {
	gw, ok := s.cfg.AI.Chat.DefaultGateway()
	if !ok {
		return aiMessage{}, "", fmt.Errorf("AI not configured (ai.chat.gateways)")
	}
	return s.aiChatCompletionWith(ctx, gw, payload)
}

// aiChatCompletionWith 按指定网关调用：会话压缩等"跟随用户当前选择的模型"
// 的场景直接传解析后的网关，其余调用方仍用 aiChatCompletion 走默认网关。
func (s *Server) aiChatCompletionWith(ctx context.Context, gw config.ChatGateway, payload map[string]any) (aiMessage, string, error) {
	return s.aiChatCompletionStream(ctx, gw, payload, nil)
}

// aiChatCompletionStream 非 UI 的模型调用（定时任务 / 编排 llm 步 / 会话摘要 /
// 邮件排版共用）：上游统一走流式请求，边读边把增量回调给调用方；
// onDelta 为 nil 时退化为"读完再返回"。
//
// 之前这条路径是整包非流式请求：一步 llm 跑几分钟期间调用方看不到任何进展，
// 也无法记录首字耗时与思考字数。流式化后调用方可以按块记日志（见 execPipelineLLM）。
func (s *Server) aiChatCompletionStream(ctx context.Context, gw config.ChatGateway, payload map[string]any, onDelta func(kind, text string)) (aiMessage, string, error) {
	msg, finish, _, err := s.aiChatRound(ctx, gw, payload, onDelta)
	return msg, finish, err
}

// aiChatRound 一次上游请求 + 流式汇总；额外返回本轮 usage（Agent 多轮累加记账用）。
func (s *Server) aiChatRound(ctx context.Context, gw config.ChatGateway, payload map[string]any, onDelta func(kind, text string)) (aiMessage, string, *aiUsage, error) {
	thinking := s.cfg.AI.Chat.Thinking
	if gw.Thinking != nil {
		thinking = *gw.Thinking
	}
	// 内部覆盖键：会话压缩这类纯整理任务显式关掉 thinking。
	// 消费后必须删除，不能把非 OpenAI 字段转发给上游。
	if v, ok := payload["_thinking"]; ok {
		if b, ok := v.(bool); ok {
			thinking = b
		}
		delete(payload, "_thinking")
	}
	if thinking {
		payload["chat_template_kwargs"] = map[string]any{"thinking": true}
	}
	payload["model"] = gw.Model
	payload["stream"] = true
	payload["stream_options"] = map[string]any{"include_usage": true}
	body, err := json.Marshal(payload)
	if err != nil {
		return aiMessage{}, "", nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, normalizeAIEndpoint(gw.BaseURL), bytes.NewReader(body))
	if err != nil {
		return aiMessage{}, "", nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+gw.APIKey)
	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("X-Model-Request-Id", uuid.NewString())
	resp, err := aiClient.Do(req)
	if err != nil {
		return aiMessage{}, "", nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
		return aiMessage{}, "", nil, fmt.Errorf("upstream %s: %s", resp.Status, truncateStr(string(raw), 200))
	}
	res, _ := streamAIReader(bufio.NewReader(resp.Body), nil, onDelta)
	if res.FinishReason == "" && res.Content == "" && len(res.ToolCalls) == 0 {
		return aiMessage{}, "", nil, fmt.Errorf("unexpected upstream response")
	}
	return aiMessage{Role: "assistant", Content: res.Content, ReasoningContent: res.Reasoning, ToolCalls: res.ToolCalls}, res.FinishReason, res.Usage, nil
}

// 上游网关偶发把工具调用以 <tool_calls:xxxx>…</tool_calls:xxxx> 的文本形式
// 回传给模型，模型会把它当答复正文，最终原样进入邮件。
var (
	toolMarkerBlockRE = regexp.MustCompile(`(?s)<tool_calls?(:[0-9a-zA-Z]+)?>.*?</tool_calls?(:[0-9a-zA-Z]+)?>`)
	toolMarkerTagRE   = regexp.MustCompile(`</?tool_calls?(:[0-9a-zA-Z]+)?>`)
	toolMarkerTailRE  = regexp.MustCompile(`(?s)<tool_calls?(:[0-9a-zA-Z]+)?>.*$`)
)

// stripToolMarkers 清理误当正文输出的工具调用标记：
// 先删完整块，再删未闭合的残留尾巴，最后清掉嵌套块留下的孤立标签。
func stripToolMarkers(text string) string {
	if !strings.Contains(text, "<tool_call") {
		return text
	}
	text = toolMarkerBlockRE.ReplaceAllString(text, "")
	text = toolMarkerTailRE.ReplaceAllString(text, "")
	text = toolMarkerTagRE.ReplaceAllString(text, "")
	return strings.TrimSpace(text)
}

// aiChatAgent 按白名单驱动工具循环，最多 maxRounds 轮（默认 aiMaxToolRounds）；
// 最后一轮不带 tools，强制模型用已有结果给出文本回答。
// 返回值带完整 reasoning：定时任务没有流式通道，思考过程只能随响应一次落库。
// 每轮的首字/耗时/工具调用都写进步骤日志（stepID），慢任务能看出卡在哪一轮。
// 空正文视为失败——否则 runPipeline 记 ok，邮件只剩步骤列表（实测 job 9）。
// defaultAgentSystem 定时任务 llm 步的默认 system 提示词
const defaultAgentSystem = "你是 Workbench 的定时任务助手。可以调用已授权的工具完成任务，工具结果会回传给你。\n" +
	"思考与执行协议：\n" +
	"1. 每轮只推进一个步骤；已确认的事实与已得到的结果不要重复复述，已排除的方案不再重提。\n" +
	"2. 信息足够时直接给出最终回答；不要为确认细节反复检索同一问题，检索无命中即停止并说明未取得。\n" +
	"3. 只写有依据的事实，不要编造未取得的信息。\n" +
	"4. 正文即交付物：不要输出工具调用标记、检索过程或「我将要…」之类的说明。"

// agentOptions 工具循环参数：pipeline 的 llm 步与邮件建议共用同一套循环，
// 差别只在 system 提示词、工具白名单、轮次预算与是否思考。
type agentOptions struct {
	StepID     string
	Prompt     string
	System     string // 空 = defaultAgentSystem
	ToolNames  []string
	AllowWrite []string
	MaxRounds  int
	Thinking   *bool      // nil = 跟随 ai.chat.thinking / 网关配置
	Grant      *toolGrant // 12-0b：当前 agent 的有效授权快照；nil = 由 AllowWrite+ToolNames 生成兼容 grant
}

func (s *Server) aiChatAgent(stepID string, ctx context.Context, prompt string, names []string, def pipeline.Definition, rctx *pipeline.RunContext, maxRounds int) (string, string, error) {
	return s.aiChatAgentWith(agentOptions{
		StepID:     stepID,
		Prompt:     prompt,
		ToolNames:  names,
		AllowWrite: def.AllowWrite,
		MaxRounds:  maxRounds,
	}, ctx, rctx)
}

// aiChatAgentWith 按 opt 驱动工具循环；rctx 可为空实现（不落步骤日志）。
func (s *Server) aiChatAgentWith(opt agentOptions, ctx context.Context, rctx *pipeline.RunContext) (string, string, error) {
	stepID := opt.StepID
	tools := s.scheduledAgentTools(opt.ToolNames, rctx)
	if len(tools) == 0 {
		return "", "", fmt.Errorf("no usable tools in whitelist")
	}
	gw, ok := s.cfg.AI.Chat.DefaultGateway()
	if !ok {
		return "", "", fmt.Errorf("AI not configured (ai.chat.gateways)")
	}
	maxRounds := normalizeMaxRounds(opt.MaxRounds)
	stepDef := pipeline.Definition{AllowWrite: mergeAllowWrite(opt.AllowWrite, opt.ToolNames)}
	var effectiveGrant toolGrant
	if opt.Grant != nil {
		effectiveGrant = cloneToolGrant(*opt.Grant)
	} else {
		// 兼容独立调用（如 mail_advice/aiChatAgent 旧签名）：保持旧 mergeAllowWrite 行为。
		allowTools, allowEntries := s.splitAllowWrite(mergeAllowWrite(opt.AllowWrite, opt.ToolNames))
		effectiveGrant = toolGrant{
			Profile:      "agent",
			AllowTools:   allowTools,
			AllowEntries: allowEntries,
			Stack:        []string{"agent:" + stepID},
			Depth:        0,
		}
	}
	runCtx := withToolGrant(ctx, effectiveGrant)
	system := opt.System
	if strings.TrimSpace(system) == "" {
		system = defaultAgentSystem
	}
	msgs := []aiMessage{
		{Role: "system", Content: system},
		{Role: "user", Content: opt.Prompt},
	}
	if rctx != nil {
		rctx.Logf(stepID, "工具轮次上限 %d，模型 %s", maxRounds, gw.Model)
	}
	// logf 允许 rctx 为空：邮件建议这类非 pipeline 调用不落步骤日志
	logf := func(format string, args ...any) {
		if rctx != nil {
			rctx.Logf(stepID, format, args...)
		}
	}
	toolCallsUsed := 0
	var reasoning strings.Builder
	var usage aiUsage
	for round := 0; ; round++ {
		forceAnswer := round >= maxRounds
		// 工具轮之间显式告知剩余轮次：该路径没有对话侧的 UI 提示，
		// 模型容易在有限轮次里反复换 query 拼数据。
		payloadMsgs := msgs
		if !forceAnswer && round > 0 {
			payloadMsgs = append(append([]aiMessage{}, msgs...), aiMessage{Role: "system", Content: fmt.Sprintf(
				"工具轮次预算：剩余 %d 轮（已调用 %d 次工具）。信息足够时直接给出最终回答。",
				maxRounds-round, toolCallsUsed)})
		}
		payload := map[string]any{
			"messages": payloadMsgs,
		}
		if opt.Thinking != nil {
			payload["_thinking"] = *opt.Thinking
		}
		if !forceAnswer {
			payload["tools"] = aiToolsPayload(tools)
			payload["tool_choice"] = "auto"
		}
		if forceAnswer {
			logf("第 %d 轮：轮次已用尽，强制输出回答（不带工具）", round+1)
		} else {
			logf("第 %d 轮：请求模型（消息 %d 条，工具 %d 个）", round+1, len(payloadMsgs), len(tools))
		}
		start := time.Now()
		var firstAt time.Duration
		contentChars, reasoningChars := 0, 0
		msg, finish, roundUsage, err := s.aiChatRound(runCtx, gw, payload, func(kind, text string) {
			if firstAt == 0 {
				firstAt = time.Since(start)
			}
			if kind == "content" {
				contentChars += len([]rune(text))
			} else {
				reasoningChars += len([]rune(text))
			}
		})
		if err != nil {
			logf("第 %d 轮失败（%s）：%v", round+1, formatLogDuration(time.Since(start)), err)
			return "", reasoning.String(), err
		}
		if roundUsage != nil {
			usage.PromptTokens += roundUsage.PromptTokens
			usage.CompletionTokens += roundUsage.CompletionTokens
			usage.TotalTokens += roundUsage.TotalTokens
		}
		logf("第 %d 轮：首字 %s，耗时 %s，finish=%s，正文 %d 字，思考 %d 字",
			round+1, formatFirstByte(firstAt), formatLogDuration(time.Since(start)), finish, contentChars, reasoningChars)
		reasoning.WriteString(msg.ReasoningContent)
		if forceAnswer || finish != "tool_calls" || len(msg.ToolCalls) == 0 {
			text := stripToolMarkers(msg.Content)
			if strings.TrimSpace(text) == "" {
				logf("第 %d 轮未返回正文，任务失败", round+1)
				if r := strings.TrimSpace(reasoning.String()); r != "" {
					return "", reasoning.String(), fmt.Errorf("empty model response (reasoning %d chars)", len([]rune(r)))
				}
				return "", reasoning.String(), fmt.Errorf("empty model response")
			}
			logf("最终回答 %d 字，累计 tokens %d（in %d / out %d）",
				len([]rune(text)), usage.TotalTokens, usage.PromptTokens, usage.CompletionTokens)
			return text, reasoning.String(), nil
		}
		msgs = append(msgs, aiMessage{Role: "assistant", Content: msg.Content, ToolCalls: sanitizeToolCalls(msg.ToolCalls)})
		for _, call := range msg.ToolCalls {
			toolCallsUsed++
			logf("工具调用 %s(%s)", call.Function.Name, truncateStr(call.Function.Arguments, 200))
			toolStart := time.Now()
			result := s.execAgentTool(runCtx, call, opt.ToolNames, stepDef, rctx)
			resultJSON, _ := json.Marshal(result)
			logf("工具返回 %s：%d 字节（%s）", call.Function.Name, len(resultJSON), formatLogDuration(time.Since(toolStart)))
			msgs = append(msgs, aiMessage{Role: "tool", ToolCallID: call.ID,
				Content: summarizeToolResult(call.Function.Name, resultJSON) + string(resultJSON)})
		}
	}
}

// scheduledAgentTools 按白名单顺序取工具定义；模型看不到清单以外的能力。
func (s *Server) scheduledAgentTools(names []string, rctx *pipeline.RunContext) []aiTool {
	out := s.toolsByNames(names)
	// 任务作用域才有「本任务」，对话里没有：工具本身不进对话的工具表
	if rctx != nil && rctx.JobID > 0 {
		out = append(out, normalizeTool(updateStateTool()))
	}
	return out
}

// execAgentTool 执行模型发起的一次工具调用；失败以 {"error":...} 回灌模型，
// 不中断整次任务，与对话侧工具异常的处理方式一致。
func (s *Server) execAgentTool(ctx context.Context, call aiToolCall, names []string, def pipeline.Definition, rctx *pipeline.RunContext) any {
	name := call.Function.Name
	if !containsString(names, name) {
		return map[string]any{"error": "tool not allowed: " + name}
	}
	var args map[string]any
	if err := json.Unmarshal([]byte(call.Function.Arguments), &args); err != nil {
		return map[string]any{"error": "invalid tool arguments: " + err.Error()}
	}
	res, err := s.execPipelineTool(ctx, name, args, def, rctx)
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	return res
}
