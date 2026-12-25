package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	irishttptest "github.com/kataras/iris/v12/httptest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yiiewang/workbench/internal/config"
	"github.com/yiiewang/workbench/internal/db"
)

func petPayloadToolNames(t *testing.T, payload map[string]any) []string {
	t.Helper()
	raw, err := json.Marshal(payload["tools"])
	require.NoError(t, err)
	var items []struct {
		Function struct {
			Name string `json:"name"`
		} `json:"function"`
	}
	require.NoError(t, json.Unmarshal(raw, &items))
	out := make([]string, 0, len(items))
	for _, it := range items {
		out = append(out, it.Function.Name)
	}
	return out
}

func TestPetAttentionValidation(t *testing.T) {
	valid := &petAttentionRequest{
		Focus:         petFocusSnapshot{Module: "file", ObjectType: "file", ObjectID: "docs/a.md", Mode: "edit", DwellMs: 42000},
		Recent:        []petFocusSnapshot{{Module: "todo", ObjectType: "task", ObjectID: "12", Mode: "view", DwellMs: 5000}},
		ActivityState: "active",
	}
	assert.Empty(t, validatePetAttentionPayload(valid))

	cases := []*petAttentionRequest{
		{Focus: petFocusSnapshot{Module: "bad", ObjectType: "file", ObjectID: "a", Mode: "view"}, ActivityState: "active"},
		{Focus: petFocusSnapshot{Module: "file", ObjectType: "file", ObjectID: "a\nb", Mode: "view"}, ActivityState: "active"},
		{Focus: petFocusSnapshot{Module: "file", ObjectType: "none", ObjectID: "x", Mode: "view"}, ActivityState: "active"},
		{Focus: petFocusSnapshot{Module: "file", ObjectType: "file", ObjectID: "a", Mode: "view", DwellMs: petAttentionMaxDwellMs + 1}, ActivityState: "active"},
		{Focus: valid.Focus, Recent: make([]petFocusSnapshot, petAttentionMaxRecent+1), ActivityState: "active"},
		{Focus: valid.Focus, ActivityState: "sleeping"},
	}
	for i, c := range cases {
		assert.NotEmpty(t, validatePetAttentionPayload(c), "case %d", i)
	}
}

func TestPetWorkingMemoryTTLAndPrompt(t *testing.T) {
	srv, _ := newAIJobSaveTestServer(t)
	now := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)
	srv.petNowFunc = func() time.Time { return now }
	st := srv.petSubsystemState()
	require.NotNil(t, st)

	req := &petAttentionRequest{
		Focus:         petFocusSnapshot{Module: "file", ObjectType: "file", ObjectID: "docs/a.md", Mode: "edit", DwellMs: 42000},
		ActivityState: "active",
	}
	st.updateWorking(1, 2, req, now)
	prompt := srv.petWorkingMemoryPrompt(1, 2)
	assert.Contains(t, prompt, "docs/a.md")
	assert.Contains(t, prompt, "42s")
	// 跨组织/用户隔离
	assert.Empty(t, srv.petWorkingMemoryPrompt(9, 2))
	assert.Empty(t, srv.petWorkingMemoryPrompt(1, 3))

	// 不同用户同 object 不串
	st.updateWorking(1, 3, req, now)
	assert.Contains(t, srv.petWorkingMemoryPrompt(1, 3), "docs/a.md")

	// TTL 过期
	now = now.Add(31 * time.Minute)
	assert.Empty(t, srv.petWorkingMemoryPrompt(1, 2))
}

func TestPetAttentionRateLimit(t *testing.T) {
	srv, _ := newAIJobSaveTestServer(t)
	now := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)
	srv.petNowFunc = func() time.Time { return now }
	st := srv.petSubsystemState()
	for i := 0; i < petAttentionRatePerMinute; i++ {
		assert.True(t, st.allowAttention(now, 7), "request %d should pass", i)
	}
	assert.False(t, st.allowAttention(now, 7))
	now = now.Add(61 * time.Second)
	assert.True(t, st.allowAttention(now, 7))
}

func TestPetAttentionHTTP(t *testing.T) {
	srv, d := newAIJobSaveTestServer(t)
	e := irishttptest.New(t, srv.App())
	ctx := context.Background()
	orgID, err := d.EnsureOrg(ctx, "acme")
	require.NoError(t, err)
	userID, err := d.UpsertUser(ctx, orgID, "alice", "hash", db.RoleIDUser)
	require.NoError(t, err)
	auth := authHeader(GenerateToken(userID, []byte("test-secret-key"), 30))

	payload := `{"focus":{"module":"file","objectType":"file","objectId":"docs/a.md","mode":"edit","dwellMs":1000},"recent":[],"activityState":"active","idleMs":0}`
	e.POST("/api/pet/attention").WithHeader("Authorization", auth).WithText(payload).Expect().Status(http.StatusOK)
	// 未登录 401；未知字段 400
	e.POST("/api/pet/attention").WithText(payload).Expect().Status(http.StatusUnauthorized)
	bad := `{"focus":{"module":"file","objectType":"file","objectId":"a","mode":"view"},"activityState":"active","idleMs":0,"extra":1}`
	e.POST("/api/pet/attention").WithHeader("Authorization", auth).WithText(bad).Expect().Status(http.StatusBadRequest)
	// 反应拉取接口：空数组
	raw := readTestBody(t, e.GET("/api/pet/reactions").WithHeader("Authorization", auth).Expect().Status(http.StatusOK).Raw())
	assert.Contains(t, raw, `"reactions":[]`)
	// 工作记忆已写入
	assert.Contains(t, srv.petWorkingMemoryPrompt(orgID, userID), "docs/a.md")
	// 关闭 attention 配置：200 忽略，且不写入工作记忆（换用不同对象指针验证）
	off := false
	srv.cfg.AI.PetAttention.Enabled = &off
	ignoredPayload := `{"focus":{"module":"file","objectType":"file","objectId":"docs/ignored.md","mode":"edit","dwellMs":1000},"recent":[],"activityState":"active","idleMs":0}`
	ignoredRaw := readTestBody(t, e.POST("/api/pet/attention").WithHeader("Authorization", auth).WithText(ignoredPayload).Expect().Status(http.StatusOK).Raw())
	assert.Contains(t, ignoredRaw, `"ignored":true`)
	wmPrompt := srv.petWorkingMemoryPrompt(orgID, userID)
	assert.Contains(t, wmPrompt, "docs/a.md")
	assert.NotContains(t, wmPrompt, "docs/ignored.md")
}

func TestPetChatModePayloadAndPetMindStub(t *testing.T) {
	srv, _ := newAIJobSaveTestServer(t)
	srv.mcpTools = append(srv.mcpTools, aiTool{Name: "mcp_exa_web_search", Desc: "search"})
	// 预置工作记忆：pet 模式聊天应注入该工作记忆摘要
	srv.petSubsystemState().updateWorking(1, 2, &petAttentionRequest{
		Focus:         petFocusSnapshot{Module: "file", ObjectType: "file", ObjectID: "docs/wm.md", Mode: "edit", DwellMs: 42000},
		ActivityState: "active",
	}, srv.petNow())
	// 1) pet 模式工具表严格等于 petTools()，且注入工作记忆
	req := &aiChatRequest{Messages: []aiMessage{{Role: "user", Content: "hi"}}, Pet: true}
	ictx := srv.app.ContextPool.Acquire(newCaptureWriter(), httptest.NewRequest(http.MethodPost, "/", nil))
	defer srv.app.ContextPool.Release(ictx)
	ictx.Values().Set("orgID", int64(1))
	ictx.Values().Set("userID", int64(2))
	gw := config.ChatGateway{ID: "g", BaseURL: "http://example.invalid/v1", Model: "m"}
	prep := srv.prepareAIChat(ictx, context.Background(), req, gw)
	assert.True(t, prep.petMode)
	assert.True(t, prep.toolsOn)
	payload, _, _ := srv.buildAIChatPayload(prep, req, gw, 0, 0, 5)
	assert.Equal(t, toolNamesOf(srv.petTools()), petPayloadToolNames(t, payload))
	joined := ""
	for _, m := range prep.msgs {
		joined += m.Content + "\n"
	}
	assert.Contains(t, joined, "docs/wm.md")
	assert.Contains(t, joined, "42s")

	// 2) PetMind 用 stub 网关完整跑通 aiChatAgentWith + petGrant：
	//    第 1 轮模型幻觉调用写工具被拒绝，第 2 轮输出 suggest JSON
	var mu sync.Mutex
	var roundPayloads []map[string]any
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		mu.Lock()
		roundPayloads = append(roundPayloads, body)
		round := len(roundPayloads)
		mu.Unlock()
		if round == 1 {
			writeChatReplySSE(w, chatReply("", agentCall("c1", "write_file", `{"path":"docs/wm.md","content":"x"}`)))
			return
		}
		writeChatReplySSE(w, chatReply(`{"decision":"suggest","text":"hi"}`))
	}))
	defer upstream.Close()
	srv.cfg.AI.Chat.Default = "stub"
	srv.cfg.AI.Chat.Gateways = []config.ChatGateway{{ID: "stub", BaseURL: upstream.URL, APIKey: "k", Model: "m"}}
	text, decision := srv.runPetMind(1, 2, "test prompt")
	assert.Equal(t, "suggest", decision)
	assert.True(t, strings.Contains(text, "hi"))

	mu.Lock()
	defer mu.Unlock()
	require.GreaterOrEqual(t, len(roundPayloads), 2)
	assert.Equal(t, toolNamesOf(srv.petTools()), petPayloadToolNames(t, roundPayloads[0]))
	assert.NotContains(t, petPayloadToolNames(t, roundPayloads[0]), "write_file")
	// 第 2 轮请求中包含工具被拒绝的返回，说明写工具未执行
	toolResults := ""
	for _, m := range payloadMessages(roundPayloads[1]) {
		if content, ok := m["content"].(string); ok {
			toolResults += content + "\n"
		}
	}
	assert.Contains(t, toolResults, "tool not allowed: write_file")
}
