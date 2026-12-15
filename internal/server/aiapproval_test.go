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
	return chatToolFlowWithSession(t, baseURL, tok, sessionID, 0, onApproval)
}

// chatToolFlowWithSession 同 chatToolFlow，但把 run 挂到指定数据库会话上。
func chatToolFlowWithSession(t *testing.T, baseURL, tok, sessionID string, dbSessionID int64, onApproval func(id string)) ([]string, map[string][]string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	payload, _ := json.Marshal(map[string]any{
		"messages":    []map[string]any{{"role": "user", "content": "请把 hi 写入 hello.txt"}},
		"qaId":        "qa1",
		"sessionId":   sessionID,
		"dbSessionId": dbSessionID,
	})
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/api/ai/chat", strings.NewReader(string(payload)))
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

// getAuthorizedJSON 带 token 发 GET 并解出信封里的 data（运行列表/详情查询用）
func getAuthorizedJSON(t *testing.T, url, tok string, out any) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, url, nil)
	req.Header.Set("Authorization", authHeader(tok))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("get %s: %v", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		t.Fatalf("get %s status = %d, body: %s", url, resp.StatusCode, b)
	}
	var envelope struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		t.Fatalf("decode %s: %v", url, err)
	}
	if err := json.Unmarshal(envelope.Data, out); err != nil {
		t.Fatalf("decode %s data: %v", url, err)
	}
}

// postAuthorizedJSON 带 token 发 POST 并解出信封里的 data
func postAuthorizedJSON(t *testing.T, url, tok, payload string, out any) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost, url, strings.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", authHeader(tok))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("post %s: %v", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		t.Fatalf("post %s status = %d, body: %s", url, resp.StatusCode, b)
	}
	var envelope struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		t.Fatalf("decode %s: %v", url, err)
	}
	if err := json.Unmarshal(envelope.Data, out); err != nil {
		t.Fatalf("decode %s data: %v", url, err)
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

	// ---- 断言：审批事件已进 run 快照（断连后轮询恢复的唯一数据源）----
	var list struct {
		Runs []struct {
			ID string `json:"id"`
		} `json:"runs"`
	}
	getAuthorizedJSON(t, baseURL+"/api/ai/runs?limit=5", tok, &list)
	if len(list.Runs) != 1 {
		t.Fatalf("runs = %d, want 1", len(list.Runs))
	}
	runID := list.Runs[0].ID
	var detail struct {
		Events []struct {
			Event string `json:"event"`
		} `json:"events"`
		EventsOffset int `json:"eventsOffset"`
	}
	getAuthorizedJSON(t, baseURL+"/api/ai/runs/"+runID+"?offset=0&events=0", tok, &detail)
	counts := map[string]int{}
	for _, e := range detail.Events {
		counts[e.Event]++
	}
	if counts["approval_request"] != 1 || counts["approval_resolved"] != 1 {
		t.Fatalf("run snapshot must persist approval events, got %v", counts)
	}
	// ---- 断言：事件游标只返回新事件（轮询不重复传历史）----
	var tail struct {
		Events       []json.RawMessage `json:"events"`
		EventsOffset int               `json:"eventsOffset"`
	}
	getAuthorizedJSON(t, fmt.Sprintf("%s/api/ai/runs/%s?offset=0&events=%d", baseURL, runID, detail.EventsOffset), tok, &tail)
	if len(tail.Events) != 0 || tail.EventsOffset != detail.EventsOffset {
		t.Fatalf("events cursor must advance: tail=%d offset=%d want %d",
			len(tail.Events), tail.EventsOffset, detail.EventsOffset)
	}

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

// 断连恢复的核心不变式：审批请求在等待确认期间就必须能从 run 快照读到，
// 否则手机端 SSE 断流后重新轮询只能看到「执行中」，用户无处点确认。
func TestAIApprovalPendingPersistedWhileWaiting(t *testing.T) {
	upstream, _ := mockAIUpstream(t)
	baseURL, _, tok := aiApprovalTestServer(t, upstream.URL+"/v1")

	var gotStatus string
	var gotApprovalEvents int
	chatToolFlow(t, baseURL, tok, "s-pending", func(id string) {
		var list struct {
			Runs []struct {
				ID string `json:"id"`
			} `json:"runs"`
		}
		getAuthorizedJSON(t, baseURL+"/api/ai/runs?limit=5", tok, &list)
		if len(list.Runs) != 1 {
			t.Fatalf("runs = %d, want 1", len(list.Runs))
		}
		var detail struct {
			Status string `json:"status"`
			Events []struct {
				Event string `json:"event"`
			} `json:"events"`
		}
		getAuthorizedJSON(t, baseURL+"/api/ai/runs/"+list.Runs[0].ID+"?offset=0&events=0", tok, &detail)
		gotStatus = detail.Status
		for _, e := range detail.Events {
			if e.Event == "approval_request" {
				gotApprovalEvents++
			}
		}
		// 观察完再批准，让对话正常收尾
		postAIToolApproval(t, baseURL, tok, id, true, false)
	})

	if gotStatus != "running" {
		t.Fatalf("run status while waiting approval = %q, want running", gotStatus)
	}
	if gotApprovalEvents != 1 {
		t.Fatalf("approval_request events in snapshot = %d, want 1", gotApprovalEvents)
	}
}

// 会话列表徽标：运行中的对话按 dbSessionId 挂回会话，等待确认时带
// runningRunId + pendingApprovals；运行结束后从列表里消失。
func TestAISessionListPendingApprovalBadge(t *testing.T) {
	upstream, _ := mockAIUpstream(t)
	baseURL, _, tok := aiApprovalTestServer(t, upstream.URL+"/v1")

	var created struct {
		ID int64 `json:"id"`
	}
	postAuthorizedJSON(t, baseURL+"/api/ai/sessions", tok,
		`{"title":"badge","messages":[{"clientMsgId":"m1","role":"user","content":"hi"}]}`, &created)
	if created.ID == 0 {
		t.Fatal("session not created")
	}

	type sessionBadge struct {
		ID               int64  `json:"id"`
		RunningRunID     string `json:"runningRunId"`
		PendingApprovals int    `json:"pendingApprovals"`
	}
	var during sessionBadge
	chatToolFlowWithSession(t, baseURL, tok, "s-badge", created.ID, func(id string) {
		var list struct {
			Sessions []sessionBadge `json:"sessions"`
		}
		getAuthorizedJSON(t, baseURL+"/api/ai/sessions", tok, &list)
		for _, s := range list.Sessions {
			if s.ID == created.ID {
				during = s
			}
		}
		postAIToolApproval(t, baseURL, tok, id, true, false)
	})
	if during.RunningRunID == "" || during.PendingApprovals != 1 {
		t.Fatalf("session badge while waiting = %+v, want running run + 1 pending", during)
	}

	// 运行结束后：不再算 running，徽标清零
	var after struct {
		Sessions []sessionBadge `json:"sessions"`
	}
	getAuthorizedJSON(t, baseURL+"/api/ai/sessions", tok, &after)
	for _, s := range after.Sessions {
		if s.ID == created.ID && (s.RunningRunID != "" || s.PendingApprovals != 0) {
			t.Fatalf("finished run must clear badge: %+v", s)
		}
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
