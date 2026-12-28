package events

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// ToolCall 模型消息中的工具调用（Arguments 保持 JSON 字符串）。
type ToolCall struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// Message 从执行事件重建的模型消息。
type Message struct {
	Role       string
	Content    string
	ToolCallID string
	ToolCalls  []ToolCall
}

// DeriveMessages 按 seq 顺序把模型可见事件折叠为消息；纯函数，不访问 DB/时钟/随机数。
func DeriveMessages(events []Event) ([]Message, error) {
	out := make([]Message, 0)
	var lastSeq int64
	for i, evt := range events {
		if i > 0 && evt.Seq <= lastSeq {
			return nil, fmt.Errorf("%w: seq %d after %d", ErrEventOrder, evt.Seq, lastSeq)
		}
		lastSeq = evt.Seq
		switch evt.Kind {
		case KindUserMessage:
			var p struct {
				Content string `json:"content"`
			}
			if err := json.Unmarshal(evt.Payload, &p); err != nil {
				return nil, fmt.Errorf("%w: user.message: %v", ErrInvalidPayload, err)
			}
			out = append(out, Message{Role: "user", Content: p.Content})
		case KindAssistantMessage:
			var p struct {
				Content   string     `json:"content"`
				ToolCalls []ToolCall `json:"toolCalls"`
			}
			if err := json.Unmarshal(evt.Payload, &p); err != nil {
				return nil, fmt.Errorf("%w: assistant.message: %v", ErrInvalidPayload, err)
			}
			out = append(out, Message{Role: "assistant", Content: p.Content, ToolCalls: p.ToolCalls})
		case KindToolResult:
			var p struct {
				ID     string          `json:"id"`
				Name   string          `json:"name"`
				Result json.RawMessage `json:"result"`
			}
			if err := json.Unmarshal(evt.Payload, &p); err != nil {
				return nil, fmt.Errorf("%w: tool.result: %v", ErrInvalidPayload, err)
			}
			content, err := canonicalJSON(p.Result)
			if err != nil {
				return nil, err
			}
			out = append(out, Message{Role: "tool", ToolCallID: p.ID, Content: content})
		case KindExecutionStarted, KindExecutionDone, KindAssistantAttempt,
			KindToolCall, KindApprovalRequest, KindApprovalResolved,
			KindStepStarted, KindStepFinished, KindStepSkipped:
			// 非模型可见事件，忽略
		default:
			if evt.Ignorable {
				continue
			}
			return nil, fmt.Errorf("%w: %q", ErrUnknownEventKind, evt.Kind)
		}
	}
	return out, nil
}

// canonicalJSON 返回与 json.Marshal(v) 等价的紧凑 JSON 文本；nil/空按 null 处理。
func canonicalJSON(raw json.RawMessage) (string, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return "null", nil
	}
	var buf bytes.Buffer
	if err := json.Compact(&buf, raw); err != nil {
		return "", fmt.Errorf("%w: canonical JSON: %v", ErrInvalidPayload, err)
	}
	return buf.String(), nil
}
