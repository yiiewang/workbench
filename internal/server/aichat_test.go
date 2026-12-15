package server

// handleAIChat 端到端回归基线：SSE 单轮直答与一轮工具调用。
// 覆盖上游 payload 组装、工具轮、usage/[DONE] 收尾与后台 run 落库。

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yiiewang/workbench/internal/config"
	"github.com/yiiewang/workbench/internal/db"
)

// sseLines 把多行 SSE 拼成一段响应体
func sseLines(lines ...string) string {
	return strings.Join(lines, "\n\n") + "\n\n"
}

// 系统提示词协议：检索前置、引用标注与 read_file 边界的回归基线。
func TestAISystemPromptProtocol(t *testing.T) {
	p := aiSystemPrompt(time.Date(2026, 11, 27, 18, 56, 0, 0, time.Local))
	for _, want := range []string{
		"当前时间：2026-11-27 18:56 周五",
		"必须先 search_files",
		"[n]",
		"read_file 只用于两种情况",
		"一次只安排一个写操作",
		"非必要不要把已完成任务拉进上下文",
		"创建任务直接传 status=done",
		"不要先建待办再 update_task",
	} {
		if !strings.Contains(p, want) {
			t.Fatalf("system prompt missing %q:\n%s", want, p)
		}
	}
}

// readTestBody 读取 httptest 抓到的原始响应体
func readTestBody(t *testing.T, resp *http.Response) string {
	t.Helper()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// createTestOrgUser 建一个组织 + 用户，返回整数 id
func createTestOrgUser(t *testing.T, d *db.DB) (orgID, userID int64) {
	t.Helper()
	ctx := context.Background()
	hash, err := HashPassword("p")
	if err != nil {
		t.Fatal(err)
	}
	orgID, err = d.EnsureOrg(ctx, "acme")
	if err != nil {
		t.Fatal(err)
	}
	userID, err = d.UpsertUser(ctx, orgID, "alice", hash, db.RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}
	return orgID, userID
}

func TestHandleAIChat_SingleRound(t *testing.T) {
	var payloads []map[string]any
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p map[string]any
		_ = json.NewDecoder(r.Body).Decode(&p)
		payloads = append(payloads, p)
		w.Header().Set("Content-Type", "text/event-stream")
		io.WriteString(w, sseLines(
			`data: {"choices":[{"delta":{"content":"你好"},"finish_reason":"stop"}]}`,
			`data: {"choices":[],"usage":{"prompt_tokens":3,"completion_tokens":2,"total_tokens":5}}`,
			`data: [DONE]`,
		))
	}))
	defer upstream.Close()

	e, d, secret, _ := setupTestServerWith(t, func(cfg *config.Config) {
		cfg.AI.Chat.Gateways = []config.ChatGateway{{ID: "g1", BaseURL: upstream.URL, APIKey: "k", Model: "m1"}}
	})
	orgID, userID := createTestOrgUser(t, d)
	auth := authHeader(GenerateToken(userID, secret, 30))

	resp := e.POST("/api/ai/chat").WithHeader("Authorization", auth).
		WithJSON(map[string]any{
			"messages": []map[string]any{{"role": "user", "content": "hi"}},
		}).Expect().Status(http.StatusOK).Raw()
	body := readTestBody(t, resp)

	for _, want := range []string{"event: run_id", "你好", "event: usage", "data: [DONE]"} {
		if !strings.Contains(body, want) {
			t.Fatalf("SSE body missing %q:\n%s", want, body)
		}
	}
	if len(payloads) != 1 {
		t.Fatalf("upstream called %d times, want 1", len(payloads))
	}
	p := payloads[0]
	if p["model"] != "m1" || p["stream"] != true {
		t.Fatalf("unexpected upstream payload: %+v", p)
	}
	if _, hasTools := p["tools"]; hasTools {
		t.Fatalf("tools must not be sent when disabled: %+v", p)
	}
	msgs, _ := p["messages"].([]any)
	if len(msgs) != 1 {
		t.Fatalf("messages = %+v, want the single user message (no system prompt)", msgs)
	}

	runs, err := d.ListAIRuns(context.Background(), orgID, userID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 1 || runs[0].Status != "done" || !strings.Contains(runs[0].Result, "你好") {
		t.Fatalf("run not persisted as done: %+v", runs)
	}
}

func TestHandleAIChat_ToolRound(t *testing.T) {
	var payloads []map[string]any
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p map[string]any
		_ = json.NewDecoder(r.Body).Decode(&p)
		payloads = append(payloads, p)
		w.Header().Set("Content-Type", "text/event-stream")
		if len(payloads) == 1 {
			io.WriteString(w, sseLines(
				`data: {"choices":[{"delta":{"tool_calls":[{"index":0,"id":"call_1","function":{"name":"list_tasks","arguments":"{}"}}]},"finish_reason":null}]}`,
				`data: {"choices":[{"delta":{},"finish_reason":"tool_calls"}]}`,
				`data: [DONE]`,
			))
			return
		}
		io.WriteString(w, sseLines(
			`data: {"choices":[{"delta":{"content":"没有任务"},"finish_reason":"stop"}]}`,
			`data: [DONE]`,
		))
	}))
	defer upstream.Close()

	e, d, secret, _ := setupTestServerWith(t, func(cfg *config.Config) {
		cfg.AI.Chat.Gateways = []config.ChatGateway{{ID: "g1", BaseURL: upstream.URL, APIKey: "k", Model: "m1"}}
		cfg.AI.Chat.Tools = true
	})
	orgID, userID := createTestOrgUser(t, d)
	auth := authHeader(GenerateToken(userID, secret, 30))

	resp := e.POST("/api/ai/chat").WithHeader("Authorization", auth).
		WithJSON(map[string]any{
			"messages": []map[string]any{{"role": "user", "content": "我有哪些任务"}},
		}).Expect().Status(http.StatusOK).Raw()
	body := readTestBody(t, resp)

	for _, want := range []string{"event: tool_call", `"name":"list_tasks"`, "event: tool_result", "没有任务", "event: trace", "data: [DONE]"} {
		if !strings.Contains(body, want) {
			t.Fatalf("SSE body missing %q:\n%s", want, body)
		}
	}
	if len(payloads) != 2 {
		t.Fatalf("upstream called %d times, want 2 (tool round + answer)", len(payloads))
	}
	first := payloads[0]
	if _, hasTools := first["tools"]; !hasTools {
		t.Fatalf("first payload must carry tools: %+v", first)
	}
	msgs, _ := first["messages"].([]any)
	if len(msgs) == 0 || msgs[0].(map[string]any)["role"] != "system" {
		t.Fatalf("Agent mode must inject system prompt first: %+v", msgs)
	}
	second, _ := payloads[1]["messages"].([]any)
	var sawAssistantCall, sawToolResult, sawBudget bool
	for _, m := range second {
		mm := m.(map[string]any)
		if mm["role"] == "assistant" && mm["tool_calls"] != nil {
			sawAssistantCall = true
		}
		if mm["role"] == "tool" && mm["tool_call_id"] == "call_1" {
			sawToolResult = true
		}
		if content, _ := mm["content"].(string); strings.Contains(content, "已调用 1 次工具") {
			sawBudget = true
		}
	}
	if !sawAssistantCall || !sawToolResult {
		t.Fatalf("second payload must carry assistant tool_calls + tool result: %+v", second)
	}
	if !sawBudget {
		t.Fatalf("second payload must carry tool budget hint with used count: %+v", second)
	}

	runs, err := d.ListAIRuns(context.Background(), orgID, userID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 1 || runs[0].Status != "done" || !strings.Contains(runs[0].Result, "没有任务") {
		t.Fatalf("run not persisted as done: %+v", runs)
	}

	// 会话轨迹：两轮（工具轮 + 回答轮）各一条，工具轮记录调用的工具名
	run, ok, err := d.GetAIRun(context.Background(), orgID, userID, runs[0].ID)
	if err != nil || !ok {
		t.Fatalf("get run: ok=%v err=%v", ok, err)
	}
	var events []struct {
		Event string          `json:"event"`
		Data  json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(run.Events, &events); err != nil {
		t.Fatalf("decode run events: %v", err)
	}
	var trace []aiTraceStep
	for _, ev := range events {
		if ev.Event == "trace" {
			if err := json.Unmarshal(ev.Data, &trace); err != nil {
				t.Fatalf("decode trace: %v", err)
			}
		}
	}
	if len(trace) != 2 {
		t.Fatalf("trace steps = %d, want 2: %+v", len(trace), trace)
	}
	if trace[0].Round != 0 || len(trace[0].Tools) != 1 || trace[0].Tools[0] != "list_tasks" || trace[0].ToolFailures != 0 {
		t.Fatalf("first trace step must record list_tasks without failure: %+v", trace[0])
	}
	if trace[1].Round != 1 || trace[1].FinishReason != "stop" || len(trace[1].Tools) != 0 {
		t.Fatalf("second trace step must be the final answer: %+v", trace[1])
	}
	// 上下文构成：首轮同时含系统提示词、历史问题与工具定义（未配置 RAG）
	if c := trace[0].Context; c == nil || c.System == 0 || c.History == 0 || c.Tools == 0 || c.RAG != 0 {
		t.Fatalf("first trace step context breakdown wrong: %+v", c)
	}
	if c := trace[1].Context; c == nil || c.System == 0 {
		t.Fatalf("second trace step must still carry context breakdown: %+v", c)
	}
}

// 上游 500：开流前失败走标准信封，run 快照记录具体原因而不是通用兜底
func TestHandleAIChat_UpstreamErrorReason(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		io.WriteString(w, `{"error":"boom"}`)
	}))
	defer upstream.Close()

	e, d, secret, _ := setupTestServerWith(t, func(cfg *config.Config) {
		cfg.AI.Chat.Gateways = []config.ChatGateway{{ID: "g1", BaseURL: upstream.URL, APIKey: "k", Model: "m1"}}
	})
	orgID, userID := createTestOrgUser(t, d)
	auth := authHeader(GenerateToken(userID, secret, 30))

	resp := e.POST("/api/ai/chat").WithHeader("Authorization", auth).
		WithJSON(map[string]any{
			"messages": []map[string]any{{"role": "user", "content": "hi"}},
		}).Expect().Status(http.StatusBadGateway).Raw()
	if body := readTestBody(t, resp); !strings.Contains(body, "upstream 500") {
		t.Fatalf("error envelope must carry upstream detail: %s", body)
	}

	runs, err := d.ListAIRuns(context.Background(), orgID, userID, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 1 || runs[0].Status != "failed" || !strings.Contains(runs[0].Error, "上游返回 500") {
		t.Fatalf("run must record the specific failure reason: %+v", runs)
	}
}

// 上下文构成估算口径：ASCII 约 4 字符 / token，中文约 1 字符 / token
func TestAIEstimateTokens(t *testing.T) {
	for _, c := range []struct {
		in   string
		want int64
	}{
		{"", 0},
		{"abcd", 1},
		{"abcde", 2},
		{"你好", 2},
		{"ab你好", 3}, // 2 个 ASCII → 1，2 个汉字 → 2
	} {
		if got := aiEstimateTokens(c.in); got != c.want {
			t.Fatalf("aiEstimateTokens(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

// 首字延迟把思考增量也算作首字：带 reasoning 的模型不等正文到达才计时。
func TestForwardAIStreamTTFTWithReasoning(t *testing.T) {
	pr, pw := io.Pipe()
	go func() {
		time.Sleep(20 * time.Millisecond)
		io.WriteString(pw, `data: {"choices":[{"delta":{"reasoning_content":"先想想"}}]}`+"\n\n")
		io.WriteString(pw, "data: [DONE]\n\n")
		pw.Close()
	}()
	res, alive := forwardAIStream(&flushBuffer{}, bufio.NewReader(pr), nil)
	if !alive {
		t.Fatal("stream must stay alive for a reasoning-only round")
	}
	if res.Content != "" {
		t.Fatalf("reasoning content must not leak into answer text: %q", res.Content)
	}
	if res.TTFTMs < 15 {
		t.Fatalf("TTFT must be measured from the reasoning delta, got %dms", res.TTFTMs)
	}
}

// 自省模式（无工具的"深度思考"）：初稿与修订只经 refine_delta 进过程块，
// 最终稿才写正文缓冲——否则断连恢复会把多稿拼在一起。
func TestHandleAIChat_Refine(t *testing.T) {
	stages := []string{"初稿内容", "修订内容", "最终稿"}
	var payloads []map[string]any
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p map[string]any
		_ = json.NewDecoder(r.Body).Decode(&p)
		idx := len(payloads)
		payloads = append(payloads, p)
		w.Header().Set("Content-Type", "text/event-stream")
		io.WriteString(w, sseLines(
			`data: {"choices":[{"delta":{"content":"`+stages[idx]+`"},"finish_reason":"stop"}]}`,
			`data: {"choices":[],"usage":{"prompt_tokens":3,"completion_tokens":2,"total_tokens":5}}`,
			`data: [DONE]`,
		))
	}))
	defer upstream.Close()

	e, d, secret, _ := setupTestServerWith(t, func(cfg *config.Config) {
		cfg.AI.Chat.Gateways = []config.ChatGateway{{ID: "g1", BaseURL: upstream.URL, APIKey: "k", Model: "m1"}}
	})
	orgID, userID := createTestOrgUser(t, d)
	auth := authHeader(GenerateToken(userID, secret, 30))

	resp := e.POST("/api/ai/chat").WithHeader("Authorization", auth).
		WithJSON(map[string]any{
			"messages":  []map[string]any{{"role": "user", "content": "写报告"}},
			"reasoning": true,
		}).Expect().Status(http.StatusOK).Raw()
	body := readTestBody(t, resp)

	if len(payloads) != aiReasoningRounds {
		t.Fatalf("upstream called %d times, want %d", len(payloads), aiReasoningRounds)
	}
	// 修订轮必须带上上一稿与修订指令，否则模型无从审阅
	msgs, _ := payloads[1]["messages"].([]any)
	if len(msgs) != 3 {
		t.Fatalf("second round messages = %d, want 3 (question + draft + instruction)", len(msgs))
	}
	if n := strings.Count(body, "event: refine\n"); n != aiReasoningRounds {
		t.Fatalf("refine events = %d, want %d:\n%s", n, aiReasoningRounds, body)
	}
	if n := strings.Count(body, "event: refine_delta"); n != aiReasoningRounds-1 {
		t.Fatalf("refine_delta events = %d, want %d", n, aiReasoningRounds-1)
	}
	if !strings.Contains(body, `"phase":"draft"`) || !strings.Contains(body, `"phase":"revise"`) {
		t.Fatalf("missing stage phases:\n%s", body)
	}
	if !strings.Contains(body, "data: [DONE]") {
		t.Fatal("stream must end with [DONE]")
	}

	// 正文缓冲只保留最终稿：断连恢复（按游标续读）不会再看到草稿
	runs, err := d.ListAIRuns(context.Background(), orgID, userID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 1 || runs[0].Status != "done" {
		t.Fatalf("run not persisted as done: %+v", runs)
	}
	if runs[0].Result != "最终稿" {
		t.Fatalf("run result = %q, want only the final draft", runs[0].Result)
	}
}

// 历史里被截断的工具调用参数：入站时降级成 {}，不再把上游整轮打成 400。
// 复现自真实会话：write_file 的 arguments 在 11694 字节处被 max_tokens 截断，
// 下次重放时上游报 "unexpected end of data: line 1 column 11695"。
func TestHandleAIChat_SanitizesTruncatedToolCallHistory(t *testing.T) {
	var payloads []map[string]any
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p map[string]any
		_ = json.NewDecoder(r.Body).Decode(&p)
		payloads = append(payloads, p)
		w.Header().Set("Content-Type", "text/event-stream")
		io.WriteString(w, sseLines(
			`data: {"choices":[{"delta":{"content":"好的"},"finish_reason":"stop"}]}`,
			`data: [DONE]`,
		))
	}))
	defer upstream.Close()

	e, d, secret, _ := setupTestServerWith(t, func(cfg *config.Config) {
		cfg.AI.Chat.Gateways = []config.ChatGateway{{ID: "g1", BaseURL: upstream.URL, APIKey: "k", Model: "m1"}}
	})
	_, userID := createTestOrgUser(t, d)
	auth := authHeader(GenerateToken(userID, secret, 30))

	truncated := `{"path": "/notes/x.md", "content": "# 报告` // 半截 JSON
	resp := e.POST("/api/ai/chat").WithHeader("Authorization", auth).
		WithJSON(map[string]any{
			"messages": []map[string]any{
				{"role": "user", "content": "继续"},
				{"role": "assistant", "content": "", "tool_calls": []map[string]any{{
					"id": "call_1", "type": "function",
					"function": map[string]any{"name": "write_file", "arguments": truncated},
				}}},
				{"role": "tool", "tool_call_id": "call_1", "content": `{"error":"invalid arguments JSON"}`},
			},
		}).Expect().Status(http.StatusOK).Raw()
	_ = readTestBody(t, resp)

	if len(payloads) != 1 {
		t.Fatalf("upstream called %d times, want 1", len(payloads))
	}
	msgs, _ := payloads[0]["messages"].([]any)
	for _, raw := range msgs {
		m, _ := raw.(map[string]any)
		if m["role"] != "assistant" {
			continue
		}
		tcs, _ := m["tool_calls"].([]any)
		if len(tcs) != 1 {
			t.Fatalf("tool_calls = %v", m["tool_calls"])
		}
		fn, _ := tcs[0].(map[string]any)["function"].(map[string]any)
		if fn["arguments"] != "{}" {
			t.Fatalf("arguments = %v, want {}（半截 JSON 必须降级）", fn["arguments"])
		}
		return
	}
	t.Fatal("assistant message missing in upstream payload")
}
