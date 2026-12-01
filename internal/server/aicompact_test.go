package server

// 长会话压缩接口回归基线：只摘要"装不下且未摘要"的部分，水位推进到实际并入的
// 最后一条消息，重复调用不再产生模型调用。

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yiiewang/workbench/internal/config"
)

func TestHandleAISessionCompact(t *testing.T) {
	var prompts []string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p struct {
			Messages []map[string]any `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&p)
		var joined []string
		for _, m := range p.Messages {
			joined = append(joined, fmt.Sprint(m["role"], ":", m["content"]))
		}
		prompts = append(prompts, strings.Join(joined, "\n"))
		writeChatReplySSE(w, chatReply("压缩摘要正文"))
	}))
	defer upstream.Close()

	e, d, secret, _ := setupTestServerWith(t, func(cfg *config.Config) {
		cfg.AI.Chat.Gateways = []config.ChatGateway{{ID: "g1", BaseURL: upstream.URL, APIKey: "k", Model: "m1"}}
	})
	orgID, userID := createTestOrgUser(t, d)
	auth := authHeader(GenerateToken(userID, secret, 30))
	ctx := context.Background()

	// 三轮对话，compress 时保留最近 1 轮，前两轮应被摘要
	sessID, err := d.CreateAISession(ctx, orgID, userID, "长会话", `[
		{"clientMsgId":"u1","role":"user","content":"需求一：只改 master"},
		{"clientMsgId":"a1","role":"assistant","content":"明白"},
		{"clientMsgId":"u2","role":"user","content":"需求二：不要动 site/"},
		{"clientMsgId":"a2","role":"assistant","content":"好"},
		{"clientMsgId":"u3","role":"user","content":"现在开始实现"},
		{"clientMsgId":"a3","role":"assistant","content":"好的"}]`)
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	resp := e.POST(fmt.Sprintf("/api/ai/sessions/%d/compact", sessID)).WithHeader("Authorization", auth).
		WithJSON(map[string]any{"keepRounds": 1}).Expect().Status(http.StatusOK).Raw()
	body := readTestBody(t, resp)
	for _, want := range []string{`"compacted":true`, "压缩摘要正文", `"upto":"a2"`, `"rounds":4`} {
		if !strings.Contains(body, want) {
			t.Fatalf("compact response missing %q:\n%s", want, body)
		}
	}

	if len(prompts) != 1 {
		t.Fatalf("upstream called %d times, want 1", len(prompts))
	}
	if !strings.Contains(prompts[0], "只改 master") || !strings.Contains(prompts[0], "不要动 site/") {
		t.Fatalf("compact prompt must carry old messages:\n%s", prompts[0])
	}
	if !strings.Contains(prompts[0], "压缩摘要") {
		t.Fatalf("compact prompt must use the compact instructions:\n%s", prompts[0])
	}
	// 保留区间的消息不应进入摘要输入
	if strings.Contains(prompts[0], "现在开始实现") {
		t.Fatalf("kept round leaked into compact prompt:\n%s", prompts[0])
	}

	sess, exists, err := d.GetAISession(ctx, orgID, userID, sessID)
	if err != nil || !exists {
		t.Fatalf("get session: exists=%v err=%v", exists, err)
	}
	if sess.Summary != "压缩摘要正文" || sess.SummaryUpto != "a2" {
		t.Fatalf("summary not persisted: %q / %q", sess.Summary, sess.SummaryUpto)
	}

	// 没有新的可压缩内容：不再调用模型，原样返回已有摘要
	resp = e.POST(fmt.Sprintf("/api/ai/sessions/%d/compact", sessID)).WithHeader("Authorization", auth).
		WithJSON(map[string]any{"keepRounds": 1}).Expect().Status(http.StatusOK).Raw()
	body = readTestBody(t, resp)
	if !strings.Contains(body, `"compacted":false`) || !strings.Contains(body, "压缩摘要正文") {
		t.Fatalf("second compact must be a no-op with existing summary:\n%s", body)
	}
	if len(prompts) != 1 {
		t.Fatalf("second compact must not call upstream, got %d calls", len(prompts))
	}
}

// 推理模型把配额耗在思考上、正文为空时：错误信息带 finish/思考字数，
// 便于区分"配额不足"与"上游没回内容"；同时确认压缩请求不受全局 thinking 影响，
// 且内部覆盖键不会转发给上游。
func TestHandleAISessionCompactEmptySummary(t *testing.T) {
	var got map[string]any
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&got)
		writeChatReplySSE(w, map[string]any{
			"choices": []any{map[string]any{
				"message":       map[string]any{"role": "assistant", "reasoning_content": "思考了很久"},
				"finish_reason": "length",
			}},
		})
	}))
	defer upstream.Close()

	e, d, secret, _ := setupTestServerWith(t, func(cfg *config.Config) {
		cfg.AI.Chat.Thinking = true
		cfg.AI.Chat.Gateways = []config.ChatGateway{{ID: "g1", BaseURL: upstream.URL, APIKey: "k", Model: "m1"}}
	})
	orgID, userID := createTestOrgUser(t, d)
	auth := authHeader(GenerateToken(userID, secret, 30))
	sessID, err := d.CreateAISession(context.Background(), orgID, userID, "t", `[
		{"clientMsgId":"u1","role":"user","content":"需求一：只改 master"},
		{"clientMsgId":"a1","role":"assistant","content":"明白"},
		{"clientMsgId":"u2","role":"user","content":"现在开始实现"},
		{"clientMsgId":"a2","role":"assistant","content":"好的"}]`)
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	body := readTestBody(t, e.POST(fmt.Sprintf("/api/ai/sessions/%d/compact", sessID)).
		WithHeader("Authorization", auth).WithJSON(map[string]any{"keepRounds": 1}).
		Expect().Status(http.StatusBadGateway).Raw())
	if !strings.Contains(body, "finish=length") || !strings.Contains(body, "reasoning=") {
		t.Fatalf("empty summary error must expose finish/reasoning: %s", body)
	}
	if _, ok := got["_thinking"]; ok {
		t.Fatalf("internal override key leaked upstream: %v", got)
	}
	if _, ok := got["chat_template_kwargs"]; ok {
		t.Fatalf("compact must disable thinking even when globally enabled: %v", got)
	}
	if n, _ := got["max_tokens"].(float64); int(n) != aiCompactMaxTokens {
		t.Fatalf("max_tokens = %v, want %d", got["max_tokens"], aiCompactMaxTokens)
	}
}

// 未知网关直接拒绝，避免把摘要发到未配置的端点
func TestHandleAISessionCompactUnknownGateway(t *testing.T) {
	e, d, secret, _ := setupTestServerWith(t, func(cfg *config.Config) {
		cfg.AI.Chat.Gateways = []config.ChatGateway{{ID: "g1", BaseURL: "http://127.0.0.1:1", APIKey: "k", Model: "m1"}}
	})
	orgID, userID := createTestOrgUser(t, d)
	auth := authHeader(GenerateToken(userID, secret, 30))
	sessID, err := d.CreateAISession(context.Background(), orgID, userID, "t", `[{"clientMsgId":"u1","role":"user","content":"hi"}]`)
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	e.POST(fmt.Sprintf("/api/ai/sessions/%d/compact", sessID)).WithHeader("Authorization", auth).
		WithJSON(map[string]any{"gateway": "nope"}).Expect().Status(http.StatusBadRequest)
}
