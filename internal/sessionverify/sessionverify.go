// Package sessionverify 提供 ai_sessions 消息与 execution_events 派生消息的只读对比。
// 本包只依赖标准库，不访问 DB/时钟；调用方负责提供显式窗口与 owner 校验。
package sessionverify

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

type ToolCall struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// RawSessionMessage 对应 GetAISession.Messages 扁平化后的单行
// （readSessionMessages 将 extras 展开到顶层，不再有嵌套 extras 键）。
type RawSessionMessage struct {
	ClientMsgID string
	Role        string
	Content     string
	Fields      map[string]json.RawMessage
}

// Message 规范化后的消息。
type Message struct {
	Role      string
	Content   string
	ToolCalls []ToolCall
}

// DerivedEvent 由 events.Message 映射而来，契约不依赖 events 包。
type DerivedEvent struct {
	Role       string
	Content    string
	ToolCallID string
	ToolCalls  []ToolCall
}

type DiffItem struct {
	Index  int
	Field  string // "count" | "role" | "content" | "toolCalls"
	Expect string
	Got    string
}

type Diff struct {
	Items []DiffItem
}

func (d Diff) OK() bool { return len(d.Items) == 0 }

// ParseSessionMessagesJSON 按原顺序解析 GetAISession.Messages 扁平 JSON 数组；
// 顶层非数组/非法 JSON 返回 error；行级字段解析容错。
func ParseSessionMessagesJSON(raw json.RawMessage) ([]RawSessionMessage, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '[' {
		return nil, fmt.Errorf("parse session messages: expected JSON array")
	}
	var items []map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &items); err != nil {
		return nil, fmt.Errorf("parse session messages: %w", err)
	}
	out := make([]RawSessionMessage, 0, len(items))
	for _, item := range items {
		var row RawSessionMessage
		if v, ok := item["clientMsgId"]; ok {
			_ = json.Unmarshal(v, &row.ClientMsgID)
		}
		if v, ok := item["role"]; ok {
			_ = json.Unmarshal(v, &row.Role)
		}
		if v, ok := item["content"]; ok {
			_ = json.Unmarshal(v, &row.Content)
		}
		fields := make(map[string]json.RawMessage, len(item))
		for k, v := range item {
			if k == "clientMsgId" || k == "role" || k == "content" {
				continue
			}
			fields[k] = v
		}
		row.Fields = fields
		out = append(out, row)
	}
	return out, nil
}

// NormalizeSessionRows 解析 Fields["toolCalls"]（亦兼容嵌套 extras.toolCalls），
// 仅保留 user/assistant，按输入顺序输出；行级 toolCalls 非法 JSON 忽略。
func NormalizeSessionRows(rows []RawSessionMessage) []Message {
	out := make([]Message, 0, len(rows))
	for _, row := range rows {
		if row.Role != "user" && row.Role != "assistant" {
			continue
		}
		var rawCalls json.RawMessage
		if v, ok := row.Fields["toolCalls"]; ok {
			rawCalls = v
		} else if v, ok := row.Fields["extras"]; ok {
			var extras map[string]json.RawMessage
			if json.Unmarshal(v, &extras) == nil {
				rawCalls = extras["toolCalls"]
			}
		}
		calls := parseToolCalls(rawCalls)
		if row.Role == "assistant" && row.Content == "" && len(calls) == 0 {
			continue // 与 NormalizeDerived 一致：丢弃空 assistant 行
		}
		out = append(out, Message{Role: row.Role, Content: row.Content, ToolCalls: calls})
	}
	return out
}

// NormalizeDerived 先丢弃 role=tool 行，再折叠连续 assistant：
// toolCalls 按 ID 首次出现顺序去重拼接，Content 取最后非空正文；空 assistant 丢弃。
func NormalizeDerived(evts []DerivedEvent) []Message {
	// 先过滤 tool 行，避免 tool 位于 assistant 之间导致无法折叠。
	filtered := make([]DerivedEvent, 0, len(evts))
	for _, e := range evts {
		if e.Role == "tool" {
			continue
		}
		filtered = append(filtered, e)
	}
	out := make([]Message, 0, len(filtered))
	for _, e := range filtered {
		if e.Role == "user" {
			out = append(out, Message{Role: "user", Content: e.Content})
			continue
		}
		if e.Role != "assistant" {
			continue
		}
		calls := normalizeToolCalls(e.ToolCalls)
		if len(out) > 0 && out[len(out)-1].Role == "assistant" {
			prev := &out[len(out)-1]
			if e.Content != "" {
				prev.Content = e.Content
			}
			prev.ToolCalls = mergeToolCalls(prev.ToolCalls, calls)
			continue
		}
		if e.Content == "" && len(calls) == 0 {
			continue
		}
		out = append(out, Message{Role: "assistant", Content: e.Content, ToolCalls: calls})
	}
	return out
}

// CompareSessionRun 比较已规范化的两个序列；纯函数。
func CompareSessionRun(session, derived []Message) Diff {
	var diff Diff
	if len(session) != len(derived) {
		diff.Items = append(diff.Items, DiffItem{
			Index: 0, Field: "count", Expect: fmt.Sprint(len(derived)), Got: fmt.Sprint(len(session)),
		})
	}
	n := len(session)
	if len(derived) < n {
		n = len(derived)
	}
	for i := 0; i < n; i++ {
		s, d := session[i], derived[i]
		if s.Role != d.Role {
			diff.Items = append(diff.Items, DiffItem{Index: i, Field: "role", Expect: d.Role, Got: s.Role})
		}
		if s.Content != d.Content {
			diff.Items = append(diff.Items, DiffItem{Index: i, Field: "content", Expect: d.Content, Got: s.Content})
		}
		ec, gc := formatToolCalls(d.ToolCalls), formatToolCalls(s.ToolCalls)
		if ec != gc {
			diff.Items = append(diff.Items, DiffItem{Index: i, Field: "toolCalls", Expect: ec, Got: gc})
		}
	}
	return diff
}

func parseToolCalls(raw json.RawMessage) []ToolCall {
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}
	var items []map[string]json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil
	}
	out := make([]ToolCall, 0, len(items))
	for _, item := range items {
		var c ToolCall
		if v, ok := item["id"]; ok {
			_ = json.Unmarshal(v, &c.ID)
		}
		if v, ok := item["name"]; ok {
			_ = json.Unmarshal(v, &c.Name)
		}
		if v, ok := item["arguments"]; ok {
			_ = json.Unmarshal(v, &c.Arguments)
		}
		c.Arguments = normalizeArgs(c.Arguments)
		out = append(out, c)
	}
	return out
}

func normalizeToolCalls(calls []ToolCall) []ToolCall {
	if len(calls) == 0 {
		return nil
	}
	out := make([]ToolCall, 0, len(calls))
	for _, c := range calls {
		c.Arguments = normalizeArgs(c.Arguments)
		out = append(out, c)
	}
	return out
}

func mergeToolCalls(a, b []ToolCall) []ToolCall {
	out := append([]ToolCall{}, a...)
	seen := make(map[string]bool, len(a))
	for _, c := range a {
		seen[c.ID] = true
	}
	for _, c := range b {
		if seen[c.ID] {
			continue
		}
		seen[c.ID] = true
		out = append(out, c)
	}
	return out
}

// normalizeArgs 将非法/截断的 JSON arguments 归一为 "{}"，
// 以对齐事件侧 sanitizeToolCalls 与前端原始 arguments 的差异。
func normalizeArgs(s string) string {
	trimmed := strings.TrimSpace(s)
	if !json.Valid([]byte(trimmed)) {
		return "{}"
	}
	if trimmed == "" {
		return "{}"
	}
	var buf bytes.Buffer
	if err := json.Compact(&buf, []byte(trimmed)); err != nil {
		return "{}"
	}
	return buf.String()
}

func formatToolCalls(calls []ToolCall) string {
	if len(calls) == 0 {
		return ""
	}
	b, err := json.Marshal(calls)
	if err != nil {
		return ""
	}
	return string(b)
}
