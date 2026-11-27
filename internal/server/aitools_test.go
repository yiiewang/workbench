package server

// AI Agent 流式转发/工具调用解析的单元测试：
// 覆盖 tool_calls 分片累积（id/name 首片携带、arguments 逐片拼接）、
// 多工具按 index 排序、data: [DONE] 抑制、普通内容增量透传。

import (
	"bufio"
	"bytes"
	"io"
	"strings"
	"testing"
)

// flushBuffer 实现流式输出接口，记录写入内容（模拟 iris ResponseWriter）
type flushBuffer struct{ bytes.Buffer }

func (b *flushBuffer) Flush() {}

// feedStream 把若干 SSE data 行喂给 forwardAIStream（逐行以 \n 结尾，模拟上游）
func feedStream(t *testing.T, lines []string) (aiRoundResult, string) {
	t.Helper()
	src := strings.Join(lines, "\n") + "\n"
	reader := bufio.NewReader(strings.NewReader(src))
	var out flushBuffer
	res, alive := forwardAIStream(&out, reader, nil)
	if !alive {
		t.Fatal("forwardAIStream reported client disconnected")
	}
	return res, out.String()
}

func TestForwardAIStream_PlainContent(t *testing.T) {
	res, out := feedStream(t, []string{
		`data: {"choices":[{"delta":{"content":"你好"}}]}`,
		`data: {"choices":[{"delta":{"content":"，世界"}}]}`,
		`data: {"choices":[{"delta":{},"finish_reason":"stop"}]}`,
		`data: [DONE]`,
	})
	if res.Content != "你好，世界" {
		t.Fatalf("content = %q, want 你好，世界", res.Content)
	}
	if res.FinishReason != "stop" {
		t.Fatalf("finish_reason = %q, want stop", res.FinishReason)
	}
	if len(res.ToolCalls) != 0 {
		t.Fatalf("unexpected tool calls: %+v", res.ToolCalls)
	}
	// 透传内容保留、[DONE] 被抑制（由调用方最终轮统一补发）
	if !strings.Contains(out, `"content":"你好"`) {
		t.Fatalf("forwarded output missing content delta: %q", out)
	}
	if strings.Contains(out, "[DONE]") {
		t.Fatalf("forwarded output must not contain [DONE]: %q", out)
	}
}

func TestForwardAIStream_ToolCallFragments(t *testing.T) {
	res, _ := feedStream(t, []string{
		// 第一个工具调用：id/name 在首片，arguments 分三片到达
		`data: {"choices":[{"delta":{"tool_calls":[{"index":0,"id":"call_a","type":"function","function":{"name":"list_dir","arguments":""}}]}}]}`,
		`data: {"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":"{\"pa"}}]}}]}`,
		`data: {"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":"th\":\"/\"}"}}]}}]}`,
		// 第二个工具调用与第一个交错到达
		`data: {"choices":[{"delta":{"tool_calls":[{"index":1,"id":"call_b","type":"function","function":{"name":"read_file","arguments":"{\"path\":\"/a.md\"}"}}]}}]}`,
		`data: {"choices":[{"delta":{},"finish_reason":"tool_calls"}]}`,
		`data: [DONE]`,
	})

	if res.FinishReason != "tool_calls" {
		t.Fatalf("finish_reason = %q, want tool_calls", res.FinishReason)
	}
	if len(res.ToolCalls) != 2 {
		t.Fatalf("tool calls = %d, want 2: %+v", len(res.ToolCalls), res.ToolCalls)
	}
	a, b := res.ToolCalls[0], res.ToolCalls[1]
	if a.ID != "call_a" || a.Function.Name != "list_dir" || a.Function.Arguments != `{"path":"/"}` {
		t.Fatalf("tool call[0] mismatch: %+v", a)
	}
	if a.Type != "function" {
		t.Fatalf("tool call[0].type = %q, want function", a.Type)
	}
	if b.ID != "call_b" || b.Function.Name != "read_file" || b.Function.Arguments != `{"path":"/a.md"}` {
		t.Fatalf("tool call[1] mismatch: %+v", b)
	}
}

func TestForwardAIStream_ClientDisconnect(t *testing.T) {
	// 写入立即失败 → alive=false，立即停止
	reader := bufio.NewReader(strings.NewReader("data: {\"choices\":[{\"delta\":{\"content\":\"x\"}}]}\n"))
	_, alive := forwardAIStream(errWriter{}, reader, nil)
	if alive {
		t.Fatal("expected alive=false on write error")
	}
}

// errWriter 模拟客户端已断开：所有写入均失败
type errWriter struct{}

func (errWriter) Write(p []byte) (int, error) { return 0, io.ErrClosedPipe }
func (errWriter) Flush()                      {}

// 审批协调器：跨请求决定传递、用户归属校验、一次性语义
func TestApprovalHub(t *testing.T) {
	var hub aiApprovalHub
	scope := aiApprovalScope(42, "s1")

	// 正常路径：create → resolve → 等待方收到决定
	ch := hub.create("call_1", 42, scope, "write_file", true)
	if _, ok := hub.resolve("call_1", 42, aiApprovalApprove); !ok {
		t.Fatal("resolve should succeed for owner")
	}
	if d := <-ch; d != aiApprovalApprove {
		t.Fatalf("expected approve decision, got %v", d)
	}
	// 一次性：同 id 二次 resolve 失败
	if _, ok := hub.resolve("call_1", 42, aiApprovalApprove); ok {
		t.Fatal("resolve should fail for consumed id")
	}

	// 归属校验：他人 resolve 失败，且不消费条目（本人仍可决定）
	ch2 := hub.create("call_2", 42, scope, "write_file", true)
	if _, ok := hub.resolve("call_2", 7, aiApprovalApprove); ok {
		t.Fatal("resolve should fail for non-owner")
	}
	if _, ok := hub.resolve("call_2", 42, aiApprovalDecline); !ok {
		t.Fatal("owner resolve should succeed after foreign attempt")
	}
	if d := <-ch2; d != aiApprovalDecline {
		t.Fatalf("expected decline decision, got %v", d)
	}

	// remove 作废后 resolve 失败；等待方不会收到任何值（channel 无数据）
	ch3 := hub.create("call_3", 42, scope, "write_file", true)
	hub.remove("call_3")
	if _, ok := hub.resolve("call_3", 42, aiApprovalApprove); ok {
		t.Fatal("resolve should fail after remove")
	}
	select {
	case v := <-ch3:
		t.Fatalf("channel should be empty after remove, got %v", v)
	default:
	}
}

func TestValidateAIMessages_ToolRoles(t *testing.T) {
	cases := []struct {
		name    string
		msgs    []aiMessage
		wantErr bool
	}{
		{"tool message ok", []aiMessage{
			{Role: "user", Content: "hi"},
			{Role: "assistant", ToolCalls: []aiToolCall{{ID: "c1", Type: "function", Function: aiToolCallFunction{Name: "list_dir", Arguments: "{}"}}}},
			{Role: "tool", ToolCallID: "c1", Content: `{"entries":[]}`},
		}, false},
		{"assistant tool_calls allows empty content", []aiMessage{
			{Role: "user", Content: "hi"},
			{Role: "assistant", ToolCalls: []aiToolCall{{ID: "c1", Type: "function", Function: aiToolCallFunction{Name: "list_dir", Arguments: "{}"}}}},
		}, false},
		{"assistant empty content without tool_calls rejected", []aiMessage{
			{Role: "user", Content: "hi"},
			{Role: "assistant", Content: "  "},
		}, true},
		{"tool message missing tool_call_id rejected", []aiMessage{
			{Role: "user", Content: "hi"},
			{Role: "tool", Content: "result"},
		}, true},
		{"tool_call missing name rejected", []aiMessage{
			{Role: "user", Content: "hi"},
			{Role: "assistant", ToolCalls: []aiToolCall{{ID: "c1", Type: "function"}}},
		}, true},
	}
	for _, c := range cases {
		err := validateAIMessages(c.msgs)
		if (err != "") != c.wantErr {
			t.Errorf("%s: err = %q, wantErr = %v", c.name, err, c.wantErr)
		}
	}
}

// 索引重建工具：触发必须走审批，进度查询只读，两者都要进 tools payload
func TestReindexToolsRegistered(t *testing.T) {
	s := &Server{}
	trigger := s.aiToolByName("reindex_files")
	if trigger == nil || !trigger.NeedApproval {
		t.Fatal("reindex_files must be registered and require approval")
	}
	status := s.aiToolByName("reindex_status")
	if status == nil || status.NeedApproval {
		t.Fatal("reindex_status must be read-only without approval")
	}
	seenFiles, seenStatus := false, false
	for _, p := range aiToolsPayload(aiTools) {
		if fn, ok := p["function"].(map[string]any); ok {
			switch fn["name"] {
			case "reindex_files":
				seenFiles = true
			case "reindex_status":
				seenStatus = true
			}
		}
	}
	if !seenFiles || !seenStatus {
		t.Fatal("reindex tools missing from tools payload")
	}
}

// 删除类工具必须逐次确认，不参与「本会话内允许该工具」的放行
func TestAIToolAlwaysConfirm(t *testing.T) {
	s := &Server{}
	if tool := s.aiToolByName("delete_job"); tool == nil || !tool.NeedApproval || !tool.AlwaysConfirm {
		t.Fatal("delete_job must always confirm")
	}
	if tool := s.aiToolByName("write_file"); tool == nil || !tool.NeedApproval || tool.AlwaysConfirm {
		t.Fatal("write_file should be approved once per session")
	}
}

// RAG 未启用时两个工具返回明确说明（且不触碰请求上下文）
func TestReindexToolsWhenRAGDisabled(t *testing.T) {
	s := &Server{}
	if got, ok := execReindexFiles(s, nil, nil).(map[string]any); !ok || got["error"] == nil {
		t.Fatalf("reindex_files: want explicit error when RAG disabled, got %+v", got)
	}
	if got, ok := execReindexStatus(s, nil, nil).(map[string]any); !ok || got["error"] == nil {
		t.Fatalf("reindex_status: want explicit error when RAG disabled, got %+v", got)
	}
}

func TestSanitizeToolCalls(t *testing.T) {
	calls := []aiToolCall{
		{ID: "a", Function: aiToolCallFunction{Name: "x", Arguments: `{"a":1}`}},
		{ID: "b", Function: aiToolCallFunction{Name: "y", Arguments: `{"a":`}},
	}
	out := sanitizeToolCalls(calls)
	if out[0].Function.Arguments != `{"a":1}` || out[1].Function.Arguments != "{}" {
		t.Fatalf("sanitize = %+v", out)
	}
	if calls[1].Function.Arguments != `{"a":` {
		t.Fatal("original call should not be mutated")
	}
}

func TestSummarizeToolArgsSteps(t *testing.T) {
	raw := `{"name":"x","steps":[{"id":"gen","uses":"llm"},{"id":"send","uses":"tool/notify_user"}]}`
	if got := summarizeToolArgs(raw); !strings.Contains(got, "steps=2[gen,send]") {
		t.Fatalf("summarizeToolArgs = %q", got)
	}
}
