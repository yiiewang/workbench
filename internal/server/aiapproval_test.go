package server

// AI 写工具审批链路（Human-in-the-loop）的端到端测试：
// mock 上游模型发起 write_file 工具调用 → SSE 推 tool_call / approval_request
// → 测试侧代表用户提交审批 → approval_resolved(outcome=approved) → 工具真实
// 执行 → tool_result 携带结果 → 上游第二轮给出最终回答。
// 覆盖完整事件序列与文件落盘，验证前后端契约（前端依赖的事件顺序与字段）。
// 另覆盖「本会话内允许该工具」：同一会话第二次写操作不再弹审批。

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yiiewang/workbench/internal/config"
	"github.com/yiiewang/workbench/internal/db"
)

// mockAIUpstream 模拟 OpenAI 兼容 /chat/completions 流式上游：
// 每次对话的第一轮返回 write_file 工具调用，第二轮返回固定文本收尾。
// 按调用序号的奇偶判定，因此同一个 mock 可以连续服务多次对话。
func mockAIUpstream(t *testing.T) (*httptest.Server, *int32) {
	t.Helper()
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fl, _ := w.(http.Flusher)
		writeSSE := func(v any) {
			b, _ := json.Marshal(v)
			fmt.Fprintf(w, "data: %s\n\n", b)
			if fl != nil {
				fl.Flush()
			}
		}
		if (atomic.AddInt32(&calls, 1)-1)%2 == 0 {
			// 工具轮：模型请求调用 write_file（参数分两片到达，模拟真实分片）
			writeSSE(map[string]any{"choices": []any{map[string]any{
				"delta": map[string]any{"tool_calls": []any{map[string]any{
					"index": 0, "id": "call_w1", "type": "function",
					"function": map[string]any{"name": "write_file", "arguments": "{\"path\":\"/hello.txt\","},
				}}},
			}}})
			writeSSE(map[string]any{"choices": []any{map[string]any{
				"delta": map[string]any{"tool_calls": []any{map[string]any{
					"index":    0,
					"function": map[string]any{"arguments": `"content":"hi"}`},
				}}},
			}}})
			writeSSE(map[string]any{"choices": []any{map[string]any{
				"delta": map[string]any{}, "finish_reason": "tool_calls",
			}}})
		} else {
			// 收尾轮：工具结果已回传，模型给出最终回答
			writeSSE(map[string]any{"choices": []any{map[string]any{
				"delta": map[string]any{"content": "已写入完成"},
			}}})
			writeSSE(map[string]any{"choices": []any{map[string]any{
				"delta": map[string]any{}, "finish_reason": "stop",
			}}})
		}
		fmt.Fprint(w, "data: [DONE]\n\n")
		if fl != nil {
			fl.Flush()
		}
	}))
	t.Cleanup(srv.Close)
	return srv, &calls
}

// aiApprovalTestServer 组装一个指向 mock 上游、开启工具的真实监听测试服务：
// SSE 流式读取与并发审批提交都需要真实监听地址，故不走 setupTestServerWith。
func aiApprovalTestServer(t *testing.T, upstreamURL string) (baseURL, staticDir, tok string) {
	t.Helper()
	dbDir, err := os.MkdirTemp("", "wbdb")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.RemoveAll(dbDir)
	})
	d, err := db.Open(filepath.Join(dbDir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })

	staticDir = t.TempDir()
	cfg := config.DefaultConfig()
	cfg.Server.StaticDir = staticDir
	// 关掉对话结束后的记忆抽取：下面的上游调用计数按"只有对话本身"断言
	memoryExtractOff := false
	cfg.AI.Chat = config.ChatConfig{
		Gateways: []config.ChatGateway{{
			ID: "test", BaseURL: upstreamURL,
			APIKey: "test-key", Model: "mock-model",
		}},
		Tools:         true,
		MemoryExtract: &memoryExtractOff,
	}
	secret := []byte("test-secret-key")
	srv, err := New(d, cfg, secret, filepath.Join(t.TempDir(), "access.log"))
	if err != nil {
		t.Fatalf("new server: %v", err)
	}
	// iris Application 需先 Build 才能作为 http.Handler 直接服务
	app := srv.App()
	if err := app.Build(); err != nil {
		t.Fatalf("iris build failed: %v", err)
	}
	ts := httptest.NewServer(app)
	t.Cleanup(ts.Close)
	return ts.URL, staticDir, createUser(t, d, secret, "org1", "alice", "pass123")
}

// chatToolFlow 发起一次对话并读完 SSE 流，返回事件名序列与按事件归并的 data 行。
// onApproval 在收到 approval_request 时被调用（参数为 tool_call ID），可为 nil。
func chatToolFlow(t *testing.T, baseURL, tok, sessionID string, onApproval func(id string)) ([]string, map[string][]string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	body := `{"messages":[{"role":"user","content":"请把 hi 写入 hello.txt"}],"qaId":"qa1","sessionId":"` + sessionID + `"}`
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/api/ai/chat", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", authHeader(tok))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("chat request failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		t.Fatalf("chat status = %d, body: %s", resp.StatusCode, b)
	}

	var events []string // 按序记录事件名（data 行归并到其 event）
	dataByEvent := map[string][]string{}
	reader := bufio.NewReader(resp.Body)
	for {
		line, err := reader.ReadString('\n')
		if line != "" {
			line = strings.TrimRight(line, "\r\n")
			if strings.HasPrefix(line, "event: ") {
				events = append(events, strings.TrimPrefix(line, "event: "))
			} else if strings.HasPrefix(line, "data: ") {
				payload := strings.TrimPrefix(line, "data: ")
				if len(events) > 0 {
					ev := events[len(events)-1]
					dataByEvent[ev] = append(dataByEvent[ev], payload)
					if ev == "approval_request" && onApproval != nil {
						var ar struct {
							ID string `json:"id"`
						}
						if json.Unmarshal([]byte(payload), &ar) == nil {
							onApproval(ar.ID)
						}
					}
				}
			}
		}
		if err != nil {
			break // EOF：流结束
		}
	}
	return events, dataByEvent
}

// postAIToolApproval 代表用户提交审批决定（另一条 HTTP 连接）。
func postAIToolApproval(t *testing.T, baseURL, tok, id string, approved, allowSession bool) {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"id": id, "approved": approved, "allowSession": allowSession})
	req, _ := http.NewRequest(http.MethodPost, baseURL+"/api/ai/approval", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", authHeader(tok))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("approval post failed: %v", err)
	}
	defer resp.Body.Close()
	if b, _ := io.ReadAll(io.LimitReader(resp.Body, 512)); resp.StatusCode != http.StatusOK {
		t.Fatalf("approval post status = %d, body: %s", resp.StatusCode, b)
	}
}

// anyContains 事件数据行中是否有一条包含子串
func anyContains(list []string, sub string) bool {
	for _, s := range list {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

func TestAIWriteToolApprovalFlow(t *testing.T) {
	upstream, upstreamCalls := mockAIUpstream(t)
	baseURL, staticDir, tok := aiApprovalTestServer(t, upstream.URL+"/v1")

	// 读到审批请求立即代表用户批准
	events, dataByEvent := chatToolFlow(t, baseURL, tok, "s1", func(id string) {
		if id != "call_w1" {
			t.Errorf("unexpected approval id %q", id)
		}
		postAIToolApproval(t, baseURL, tok, id, true, false)
	})

	// ---- 断言：事件序列 ----
	wantSeq := []string{"tool_call", "approval_request", "approval_resolved", "tool_result"}
	pos := 0
	for _, ev := range events {
		if pos < len(wantSeq) && ev == wantSeq[pos] {
			pos++
		}
	}
	if pos != len(wantSeq) {
		t.Fatalf("missing events in SSE stream, matched %d/%d; events: %v; data: %v",
			pos, len(wantSeq), events, dataByEvent)
	}

	// ---- 断言：approval_resolved 为 approved 且未记住会话放行 ----
	if !anyContains(dataByEvent["approval_resolved"], `"outcome":"approved"`) {
		t.Fatalf("approval_resolved not approved: %v", dataByEvent["approval_resolved"])
	}
	if anyContains(dataByEvent["approval_resolved"], `"remembered":true`) {
		t.Fatalf("single approval must not remember session allow: %v", dataByEvent["approval_resolved"])
	}

	// ---- 断言：tool_result 携带成功结果 ----
	if !anyContains(dataByEvent["tool_result"], `"ok":true`) {
		t.Fatalf("tool_result not ok: %v", dataByEvent["tool_result"])
	}

	// ---- 断言：文件真实落盘（内容 hi）----
	assertHelloWritten(t, staticDir)

	// ---- 断言：上游经历两轮（工具轮 + 收尾轮）----
	if n := atomic.LoadInt32(upstreamCalls); n != 2 {
		t.Fatalf("upstream calls = %d, want 2", n)
	}
}

// 会话级放行：第一次批准并勾选「本会话内允许该工具」，同一会话的第二次
// 写操作不再发 approval_request，工具直接执行。
func TestAIWriteToolApprovalSessionAllow(t *testing.T) {
	upstream, upstreamCalls := mockAIUpstream(t)
	baseURL, staticDir, tok := aiApprovalTestServer(t, upstream.URL+"/v1")

	_, first := chatToolFlow(t, baseURL, tok, "s-allow", func(id string) {
		postAIToolApproval(t, baseURL, tok, id, true, true)
	})
	if !anyContains(first["approval_resolved"], `"remembered":true`) {
		t.Fatalf("approval_resolved missing remembered flag: %v", first["approval_resolved"])
	}
	if !anyContains(first["tool_result"], `"ok":true`) {
		t.Fatalf("first tool_result not ok: %v", first["tool_result"])
	}

	second, data := chatToolFlow(t, baseURL, tok, "s-allow", nil)
	for _, ev := range second {
		if ev == "approval_request" {
			t.Fatalf("second run in allowed session must not ask for approval; events: %v", second)
		}
	}
	if !anyContains(data["approval_resolved"], `"remembered":true`) {
		t.Fatalf("auto-allowed run should report remembered: %v", data["approval_resolved"])
	}
	if !anyContains(data["tool_result"], `"ok":true`) {
		t.Fatalf("second tool_result not ok: %v", data["tool_result"])
	}
	assertHelloWritten(t, staticDir)
	if n := atomic.LoadInt32(upstreamCalls); n != 4 {
		t.Fatalf("upstream calls = %d, want 4", n)
	}
}

func assertHelloWritten(t *testing.T, staticDir string) {
	t.Helper()
	var found string
	_ = filepath.Walk(staticDir, func(p string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() && info.Name() == "hello.txt" {
			found = p
		}
		return nil
	})
	if found == "" {
		t.Fatalf("hello.txt not written under %s", staticDir)
	}
	if b, _ := os.ReadFile(found); string(b) != "hi" {
		t.Fatalf("hello.txt content = %q, want hi", b)
	}
}

// 协调器层面的会话放行规则：归属校验、按工具/会话隔离、过期失效、
// 删除类工具同样可放行、无会话 ID 降级为本次批准。
func TestAIApprovalHubSessionAllow(t *testing.T) {
	var h aiApprovalHub
	scope := aiApprovalScope(7, "s1")

	ch := h.create("c1", 7, scope, "write_file")
	if remembered, ok := h.resolve("c1", 7, aiApprovalAllowSession); !ok || !remembered {
		t.Fatalf("resolve = remembered %v, ok %v; want true/true", remembered, ok)
	}
	if d := <-ch; d != aiApprovalAllowSession {
		t.Fatalf("waiter got decision %v, want allow-session", d)
	}
	if !h.allowed(scope, "write_file") {
		t.Fatal("write_file should be allowed in the session")
	}
	if h.allowed(scope, "delete_job") {
		t.Fatal("allow entry must be per tool")
	}
	if h.allowed(aiApprovalScope(7, "s2"), "write_file") || h.allowed(aiApprovalScope(8, "s1"), "write_file") {
		t.Fatal("allow entry must be per user and session")
	}

	// 归属不符：不消费条目，本人仍可提交
	h.create("c2", 7, scope, "delete_job")
	if _, ok := h.resolve("c2", 8, aiApprovalApprove); ok {
		t.Fatal("other user must not resolve the approval")
	}

	// 删除类工具同样可以本会话内放行
	if remembered, ok := h.resolve("c2", 7, aiApprovalAllowSession); !ok || !remembered {
		t.Fatalf("delete_job resolve = remembered %v, ok %v; want true/true", remembered, ok)
	}
	if !h.allowed(scope, "delete_job") {
		t.Fatal("delete_job should be allowed in the session")
	}

	// 无会话 ID：无法绑定会话，不放行
	h.create("c3", 7, "", "write_file")
	if remembered, _ := h.resolve("c3", 7, aiApprovalAllowSession); remembered {
		t.Fatal("approval without session id must not be remembered")
	}

	// 过期：放行条目超时后不再生效
	h.mu.Lock()
	h.allow[scope].lastUsed = time.Now().Add(-2 * aiApprovalAllowTTL)
	h.mu.Unlock()
	if h.allowed(scope, "write_file") {
		t.Fatal("expired allow entry must not apply")
	}
}
