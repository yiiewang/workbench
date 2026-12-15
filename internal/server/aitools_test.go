package server

// AI Agent 流式转发/工具调用解析的单元测试：
// 覆盖 tool_calls 分片累积（id/name 首片携带、arguments 逐片拼接）、
// 多工具按 index 排序、data: [DONE] 抑制、普通内容增量透传。

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kataras/iris/v12"
	"github.com/yiiewang/workbench/internal/db"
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
	ch := hub.create("call_1", 42, scope, "write_file")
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
	ch2 := hub.create("call_2", 42, scope, "write_file")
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
	ch3 := hub.create("call_3", 42, scope, "write_file")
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

// 超限降级：数组字段只回前 N 条 + total/returned，模型据此收窄查询，
// 而不是拿到一句 "too large" 后原样重试。
func TestDegradeToolResultTruncatesLargestSlice(t *testing.T) {
	items := make([]map[string]any, 0, 60)
	for i := 0; i < 60; i++ {
		items = append(items, map[string]any{"id": i, "prompt": strings.Repeat("x", 400)})
	}
	full := map[string]any{"jobs": items, "note": "n"}
	total := len(mustJSON(full))
	if total <= aiToolMaxResult {
		t.Fatalf("test data must exceed limit, got %d", total)
	}
	out, ok := degradeToolResult(full, total).(map[string]any)
	if !ok {
		t.Fatal("degraded result must stay an object")
	}
	if out["truncated"] != true || out["total"] != 60 {
		t.Fatalf("missing truncation markers: %+v", out)
	}
	returned, _ := out["returned"].(int)
	kept, _ := out["jobs"].([]map[string]any)
	if returned <= 0 || returned >= 60 || len(kept) != returned {
		t.Fatalf("returned=%d kept=%d, want 0<n<60 and kept==returned", returned, len(kept))
	}
	if out["note"] != "n" {
		t.Fatal("other fields must survive degradation")
	}
	if size := len(mustJSON(out)); size > aiToolMaxResult {
		t.Fatalf("degraded result still %d bytes, cap %d", size, aiToolMaxResult)
	}
}

// 正文在单个字符串字段（MCP 的 {"result": ...} 形状）：截前缀保留原字段，
// 不再返回 error，模型可以直接用这部分结果继续回答。
func TestDegradeToolResultClipsLongString(t *testing.T) {
	full := map[string]any{"result": strings.Repeat("z", aiToolMaxResult*2)}
	total := len(mustJSON(full))
	out, ok := degradeToolResult(full, total).(map[string]any)
	if !ok {
		t.Fatal("degraded result must stay an object")
	}
	if _, hasErr := out["error"]; hasErr {
		t.Fatalf("string result must not degrade to an error: %+v", out)
	}
	if out["truncated"] != true || out["bytes"] != total {
		t.Fatalf("missing truncation markers: %+v", out)
	}
	s, _ := out["result"].(string)
	if s == "" || len(s) >= total {
		t.Fatalf("kept string length = %d, want 0<n<%d", len(s), total)
	}
	if got := len(mustJSON(out)); got > aiToolMaxResult {
		t.Fatalf("degraded result still %d bytes, cap %d", got, aiToolMaxResult)
	}
}

// 没有可切片的数组、也没有顶层长字符串（深层嵌套）时退回「错误 + 前缀」，
// 但要说明还剩多少字节。
func TestDegradeToolResultFallsBackToPrefix(t *testing.T) {
	full := map[string]any{"payload": map[string]any{"content": strings.Repeat("y", aiToolMaxResult*2)}}
	total := len(mustJSON(full))
	out, ok := degradeToolResult(full, total).(map[string]any)
	if !ok {
		t.Fatal("fallback must stay an object")
	}
	if out["error"] == nil {
		t.Fatalf("want error marker, got %+v", out)
	}
	prefix, _ := out["truncated"].(string)
	if prefix == "" || len(prefix) > aiToolMaxResult {
		t.Fatalf("prefix length = %d", len(prefix))
	}
	if remain, _ := out["remain"].(int); remain <= 0 {
		t.Fatalf("remain = %v, want positive", out["remain"])
	}
}

func TestLargestSliceField(t *testing.T) {
	small := []string{"a"}
	big := make([]string, 50)
	for i := range big {
		big[i] = strings.Repeat("z", 20)
	}
	key, _, count := largestSliceField(map[string]any{"small": small, "big": big, "n": 1})
	if key != "big" || count != 50 {
		t.Fatalf("largestSliceField = (%q, %d), want big/50", key, count)
	}
	if key, _, count := largestSliceField(map[string]any{"n": 1}); count != 0 || key != "" {
		t.Fatalf("no slice should return empty, got (%q, %d)", key, count)
	}
}

// write_file 父目录缺失时逐级创建：AI 想写 /memory/x.md 但根下没有 memory 目录，
// 不应报 "parent directory not found"，而是建好目录再落盘。
func TestExecWriteFileCreatesParentDirs(t *testing.T) {
	srv, d := newAIJobSaveTestServer(t)
	ctx := context.Background()
	orgID, err := d.EnsureOrg(ctx, "acme")
	if err != nil {
		t.Fatal(err)
	}
	uid, err := d.UpsertUser(ctx, orgID, "alice", "hash", db.RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}
	out := srv.withToolContext(ctx, orgID, uid, func(ictx iris.Context) any {
		return execWriteFile(srv, ictx, map[string]any{
			"path":    "/memory/黄金投资核心逻辑笔记.md",
			"content": "核心逻辑",
		})
	})
	m, ok := out.(map[string]any)
	if !ok || m["ok"] != true {
		t.Fatalf("write_file failed: %+v", out)
	}
	if m["path"] != "/memory/黄金投资核心逻辑笔记.md" {
		t.Fatalf("path = %v", m["path"])
	}
	fsPath := filepath.Join(srv.serDirAbs, "acme", "alice", "memory", "黄金投资核心逻辑笔记.md")
	data, err := os.ReadFile(fsPath)
	if err != nil {
		t.Fatalf("file not written: %v", err)
	}
	if string(data) != "核心逻辑" {
		t.Fatalf("content = %q", data)
	}
	// 越界路径（../ 穿越或绝对路径逃逸）仍应被拒
	bad := srv.withToolContext(ctx, orgID, uid, func(ictx iris.Context) any {
		return execWriteFile(srv, ictx, map[string]any{"path": "/../../etc/x.md", "content": "x"})
	})
	if bm, _ := bad.(map[string]any); bm["error"] == nil {
		t.Fatalf("path traversal must be rejected, got %+v", bad)
	}
}

// read_file 分段：按 offset/limit 只读窗口，首尾相接可还原全文；
// 窗口尾部切断多字节字符时退到 rune 边界，且不漏字节。
func TestReadFileWindow(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.txt")
	body := strings.Repeat("0123456789", 10) // 100 字节
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	size := int64(len(body))

	var got strings.Builder
	offset := int64(0)
	for page := 0; page < 10; page++ {
		content, end := readFileWindow(f, size, offset, 30)
		if end <= offset {
			t.Fatalf("page %d made no progress, end=%d", page, end)
		}
		got.WriteString(content)
		offset = end
		if offset >= size {
			break
		}
	}
	if got.String() != body {
		t.Fatalf("concatenated pages = %q, want %q", got.String(), body)
	}
	// 末尾窗口不足一页：end 落在文件尾，调用方据此判定 hasMore=false
	if _, end := readFileWindow(f, size, 90, 30); end != size {
		t.Fatalf("tail end = %d, want %d", end, size)
	}
}

func TestReadFileWindowRuneBoundary(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cn.txt")
	body := "中文中文" // 每字 3 字节，共 12 字节
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	size := int64(len(body))

	// 窗口 4 字节：第 2 个汉字只读到 1 字节，必须整体退回，内容只剩第一个字
	content, end := readFileWindow(f, size, 0, 4)
	if content != "中" || end != 3 {
		t.Fatalf("content = %q end = %d, want 中/3", content, end)
	}
	// 从 nextOffset 续读不能出现乱码或缺字
	rest, end := readFileWindow(f, size, end, 9)
	if rest != "文中文" || end != size {
		t.Fatalf("rest = %q end = %d, want 文中文/%d", rest, end, size)
	}
}
