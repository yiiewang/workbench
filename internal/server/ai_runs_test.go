package server

// 后台对话运行：镜像 writer 断连降级与事件快照的单测。

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kataras/iris/v12"
)

func TestAIRunWriter_DisconnectKeepsLoopAlive(t *testing.T) {
	w := &sseStreamWriter{w: errWriter{}, alive: true}

	first := "data: hi\n\n"
	if n, err := io.WriteString(w, first); err != nil || n != len(first) {
		t.Fatalf("first write = (%d, %v), want success so the loop continues", n, err)
	}
	if w.alive {
		t.Fatal("write failure must mark the stream dead")
	}
	later := "data: later\n\n"
	if n, err := io.WriteString(w, later); err != nil || n != len(later) {
		t.Fatalf("post-disconnect write = (%d, %v), want swallowed success", n, err)
	}
	w.Flush()
}

func TestAIRunWriter_Normal(t *testing.T) {
	var buf bytes.Buffer
	w := &sseStreamWriter{w: &buf, alive: true}
	if _, err := io.WriteString(w, "hello"); err != nil || buf.String() != "hello" {
		t.Fatalf("normal write failed: buf=%q err=%v", buf.String(), err)
	}
	if !w.alive {
		t.Fatal("normal write must keep the stream alive")
	}
}

// 心跳注释帧：正常连接写 ": ping"，写失败后置 dead 并停止后续写入
func TestSSEStreamWriter_Ping(t *testing.T) {
	var buf bytes.Buffer
	w := &sseStreamWriter{w: &buf, alive: true}
	w.ping()
	if buf.String() != ": ping\n\n" {
		t.Fatalf("ping frame = %q, want comment frame", buf.String())
	}

	dead := &sseStreamWriter{w: errWriter{}, alive: true}
	dead.ping()
	if dead.alive {
		t.Fatal("ping failure must mark the stream dead")
	}
}

func TestAIRunState_Events(t *testing.T) {
	r := &aiRunState{}
	r.addEvent("tool_call", map[string]any{"name": "reindex_files"})
	r.content.WriteString("完成")
	b, err := json.Marshal(r.events)
	if err != nil {
		t.Fatal(err)
	}
	var got []map[string]any
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0]["event"] != "tool_call" || r.content.String() != "完成" {
		t.Fatalf("unexpected snapshot: events=%s content=%q", b, r.content.String())
	}
}

// 请求连接断开不再等于放弃审批：等待只受 run 上下文约束，
// 客户端可以断连后从轮询恢复的页面（另一条连接）提交决定。
func TestRunToolWithApproval_RequestCancelKeepsWaiting(t *testing.T) {
	s := &Server{}
	app := iris.New()
	done := make(chan any, 1)
	app.Post("/t", func(ctx iris.Context) {
		// 后台 run 的上下文与请求连接解耦（真实链路由 handleAIChat 注入）
		ctx.Values().Set(aiRunCtxKey, context.Background())
		done <- s.runToolWithApproval(ctx, &flushBuffer{}, aiToolCall{
			ID:       "call-1",
			Function: aiToolCallFunction{Name: "write_file", Arguments: `{"path":"/a.md","content":"x"}`},
		})
	})
	if err := app.Build(); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPost, "/t", nil)
	reqCtx, cancel := context.WithCancel(req.Context())
	go app.ServeHTTP(httptest.NewRecorder(), req.WithContext(reqCtx))
	cancel() // 模拟客户端断开：请求上下文立刻取消

	// 等审批登记完成再提交决定（未登记时 resolve 返回 false，重试）
	var resolved bool
	for i := 0; i < 400 && !resolved; i++ {
		if _, ok := s.aiApprovals.resolve("call-1", 0, aiApprovalDecline); ok {
			resolved = true
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !resolved {
		t.Fatal("approval was never registered")
	}
	select {
	case got := <-done:
		res, _ := got.(map[string]any)
		if res["error"] != "user declined this operation" {
			t.Fatalf("request cancel must not abort approval, got %+v", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("approval wait did not finish")
	}
}

// 正文增量按 rune 切分：中文/emoji 不因字节长度错位，游标越界可重复请求
func TestSplitRunResult(t *testing.T) {
	cases := []struct {
		result    string
		offset    int
		wantDelta string
		wantNext  int
	}{
		{"你好🌍", 0, "你好🌍", 3},
		{"你好🌍", 2, "🌍", 3},
		{"你好🌍", 3, "", 3},
		{"你好🌍", 99, "", 3},
		{"你好🌍", -1, "你好🌍", 3},
		{"", 0, "", 0},
	}
	for _, c := range cases {
		delta, next := splitRunResult(c.result, c.offset)
		if delta != c.wantDelta || next != c.wantNext {
			t.Fatalf("splitRunResult(%q, %d) = (%q, %d), want (%q, %d)",
				c.result, c.offset, delta, next, c.wantDelta, c.wantNext)
		}
	}
}

// 事件游标按条数切分：只返回新事件；越界钳到尾部，非法 JSON 原样返回
func TestSplitRunEvents(t *testing.T) {
	raw := json.RawMessage(`[{"event":"a"},{"event":"b"},{"event":"c"}]`)
	cases := []struct{ from, wantLen, wantNext int }{
		{0, 3, 3},
		{2, 1, 3},
		{3, 0, 3},
		{9, 0, 3},
		{-1, 3, 3},
	}
	for _, c := range cases {
		got, next := splitRunEvents(raw, c.from)
		var events []json.RawMessage
		if err := json.Unmarshal(got, &events); err != nil {
			t.Fatalf("from=%d unmarshal: %v", c.from, err)
		}
		if len(events) != c.wantLen || next != c.wantNext {
			t.Fatalf("from=%d → len=%d next=%d, want %d/%d", c.from, len(events), next, c.wantLen, c.wantNext)
		}
	}
	bad := json.RawMessage(`not-json`)
	if got, next := splitRunEvents(bad, 2); string(got) != string(bad) || next != 2 {
		t.Fatalf("invalid json must pass through: got=%s next=%d", got, next)
	}
}

// 待确认计数：approval_request 入、approval_resolved 出；坏 JSON 按 0
func TestPendingApprovalCount(t *testing.T) {
	events := json.RawMessage(`[
		{"event":"tool_call","data":{"id":"c1"}},
		{"event":"approval_request","data":{"id":"c1"}},
		{"event":"approval_resolved","data":{"id":"c1"}},
		{"event":"approval_request","data":{"id":"c2"}}
	]`)
	if got := pendingApprovalCount(events); got != 1 {
		t.Fatalf("pending = %d, want 1", got)
	}
	if got := pendingApprovalCount(json.RawMessage(`not-json`)); got != 0 {
		t.Fatalf("invalid json pending = %d, want 0", got)
	}
	if got := pendingApprovalCount(nil); got != 0 {
		t.Fatalf("empty pending = %d, want 0", got)
	}
}

// 每个上游正文分片都回调一次，拼接结果与整轮累积一致
func TestForwardAIStream_DeltaCallback(t *testing.T) {
	src := strings.Join([]string{
		`data: {"choices":[{"delta":{"content":"你好"}}]}`,
		`data: {"choices":[{"delta":{"content":"，世界"}}]}`,
		`data: {"choices":[{"delta":{},"finish_reason":"stop"}]}`,
		`data: [DONE]`,
	}, "\n") + "\n"
	reader := bufio.NewReader(strings.NewReader(src))
	var got strings.Builder
	res, alive := forwardAIStream(&flushBuffer{}, reader, func(d string) { got.WriteString(d) })
	if !alive {
		t.Fatal("reported disconnected")
	}
	if res.Content != "你好，世界" || got.String() != "你好，世界" {
		t.Fatalf("content=%q delta=%q, want both 你好，世界", res.Content, got.String())
	}
}
