package server

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/yiiewang/workbench/internal/agent"
)

// agentRunExtrasKey 是 RunRequest.Options 中 server 私有扩展的键。
const agentRunExtrasKey = "serverAgentRunExtras"

type agentRunExtras struct {
	tools []aiTool
}

// serverAgentRuntime 对应原 aiChatAgentWith 非流式循环；只依赖契约 DTO 与 server 既有 helper。
type serverAgentRuntime struct {
	s *Server
}

func (r *serverAgentRuntime) Run(ctx context.Context, req agent.RunRequest, executor agent.ToolExecutor, sink agent.EventSink) (agent.RunResult, error) {
	var result agent.RunResult
	extras, _ := req.Options[agentRunExtrasKey].(agentRunExtras)
	tools := extras.tools
	if len(tools) == 0 {
		return result, fmt.Errorf("no usable tools in whitelist")
	}
	gw, ok := r.s.cfg.AI.Chat.DefaultGateway()
	if !ok {
		return result, fmt.Errorf("AI not configured (ai.chat.gateways)")
	}
	maxRounds := normalizeMaxRounds(req.MaxRounds)
	system := req.System
	if strings.TrimSpace(system) == "" {
		system = defaultAgentSystem
	}
	msgs := []aiMessage{
		{Role: "system", Content: system},
		{Role: "user", Content: req.Prompt},
	}
	logf := req.Logf
	if logf == nil {
		logf = func(string, ...any) {}
	}
	logf("工具轮次上限 %d，模型 %s", maxRounds, gw.Model)

	toolCallsUsed := 0
	var reasoning strings.Builder
	var usage agent.Usage
	for round := 0; ; round++ {
		forceAnswer := round >= maxRounds
		payloadMsgs := msgs
		if !forceAnswer && round > 0 {
			payloadMsgs = append(append([]aiMessage{}, msgs...), aiMessage{Role: "system", Content: fmt.Sprintf(
				"工具轮次预算：剩余 %d 轮（已调用 %d 次工具）。信息足够时直接给出最终回答。",
				maxRounds-round, toolCallsUsed)})
		}
		payload := map[string]any{
			"messages": payloadMsgs,
		}
		if req.Thinking != nil {
			payload["_thinking"] = *req.Thinking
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
		var onDelta func(kind, text string)
		if sink != nil {
			onDelta = func(kind, text string) {
				if firstAt == 0 {
					firstAt = time.Since(start)
				}
				if kind == "content" {
					contentChars += len([]rune(text))
				} else {
					reasoningChars += len([]rune(text))
				}
				sink.OnDelta(kind, text)
			}
		} else {
			onDelta = func(kind, text string) {
				if firstAt == 0 {
					firstAt = time.Since(start)
				}
				if kind == "content" {
					contentChars += len([]rune(text))
				} else {
					reasoningChars += len([]rune(text))
				}
			}
		}
		msg, finish, roundUsage, err := r.s.aiChatRound(ctx, gw, payload, onDelta)
		result.Rounds = round + 1
		result.ToolCallsUsed = toolCallsUsed
		result.Reasoning = reasoning.String()
		result.Usage = usage
		if err != nil {
			logf("第 %d 轮失败（%s）：%v", round+1, formatLogDuration(time.Since(start)), err)
			return result, err
		}
		if roundUsage != nil {
			usage.PromptTokens += roundUsage.PromptTokens
			usage.CompletionTokens += roundUsage.CompletionTokens
			usage.TotalTokens += roundUsage.TotalTokens
			result.Usage = usage
		}
		logf("第 %d 轮：首字 %s，耗时 %s，finish=%s，正文 %d 字，思考 %d 字",
			round+1, formatFirstByte(firstAt), formatLogDuration(time.Since(start)), finish, contentChars, reasoningChars)
		if sink != nil {
			sink.OnRound(round+1, finish, contentChars, reasoningChars)
		}
		reasoning.WriteString(msg.ReasoningContent)
		result.Reasoning = reasoning.String()
		if forceAnswer || finish != "tool_calls" || len(msg.ToolCalls) == 0 {
			text := stripToolMarkers(msg.Content)
			if strings.TrimSpace(text) == "" {
				logf("第 %d 轮未返回正文，任务失败", round+1)
				if rs := strings.TrimSpace(reasoning.String()); rs != "" {
					return result, fmt.Errorf("empty model response (reasoning %d chars)", len([]rune(rs)))
				}
				return result, fmt.Errorf("empty model response")
			}
			logf("最终回答 %d 字，累计 tokens %d（in %d / out %d）",
				len([]rune(text)), usage.TotalTokens, usage.PromptTokens, usage.CompletionTokens)
			result.Content = text
			result.ToolCallsUsed = toolCallsUsed
			return result, nil
		}
		msgs = append(msgs, aiMessage{Role: "assistant", Content: msg.Content, ToolCalls: sanitizeToolCalls(msg.ToolCalls)})
		for _, call := range msg.ToolCalls {
			toolCallsUsed++
			logf("工具调用 %s(%s)", call.Function.Name, truncateStr(call.Function.Arguments, 200))
			toolStart := time.Now()
			ac := agent.ToolCall{ID: call.ID, Name: call.Function.Name, Arguments: call.Function.Arguments}
			if sink != nil {
				sink.OnToolCall(ac)
			}
			var toolResult any
			if executor != nil {
				toolResult = executor.ExecuteTool(ctx, ac, &req)
			}
			resultJSON, _ := json.Marshal(toolResult)
			errMsg := ""
			if m, ok := toolResult.(map[string]any); ok {
				if e, ok := m["error"].(string); ok {
					errMsg = e
				}
			}
			logf("工具返回 %s：%d 字节（%s）", call.Function.Name, len(resultJSON), formatLogDuration(time.Since(toolStart)))
			if sink != nil {
				sink.OnToolResult(ac, len(resultJSON), time.Since(toolStart).Milliseconds(), errMsg)
			}
			msgs = append(msgs, aiMessage{Role: "tool", ToolCallID: call.ID,
				Content: summarizeToolResult(call.Function.Name, resultJSON) + string(resultJSON)})
		}
		result.ToolCallsUsed = toolCallsUsed
	}
}

func kindFromStepID(stepID string) string {
	switch stepID {
	case "mail_advice":
		return "mail_advice"
	case "pet_mind":
		return "pet_reactor"
	default:
		return "pipeline_llm"
	}
}

func toolDescriptors(tools []aiTool) []agent.ToolDescriptor {
	out := make([]agent.ToolDescriptor, 0, len(tools))
	for _, t := range tools {
		out = append(out, agent.ToolDescriptor{Name: t.Name, Desc: t.Desc, Params: t.Params})
	}
	return out
}

func (s *Server) agentRuntime() agent.Runtime {
	if s != nil && s.agentRT != nil {
		return s.agentRT
	}
	return &serverAgentRuntime{s: s}
}
