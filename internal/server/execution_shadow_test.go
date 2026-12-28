package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	irishttptest "github.com/kataras/iris/v12/httptest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yiiewang/workbench/internal/config"
	"github.com/yiiewang/workbench/internal/db"
	"github.com/yiiewang/workbench/internal/events"
	"github.com/yiiewang/workbench/internal/pipeline"
)

func newExecutionShadowTestServer(t *testing.T, mutate func(*config.Config)) (*Server, *db.DB, []byte, string) {
	t.Helper()
	dbDir, err := os.MkdirTemp("", "wbshadow")
	require.NoError(t, err)
	dbPath := filepath.Join(dbDir, "test.db")
	d, err := db.Open(dbPath)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = d.Close()
		_ = os.RemoveAll(dbDir)
	})
	cfg := config.DefaultConfig()
	cfg.Server.StaticDir = t.TempDir()
	cfg.Schedule.Enabled = false
	off := false
	cfg.AI.Chat.MemoryExtract = &off
	if mutate != nil {
		mutate(cfg)
	}
	secret := []byte("test-secret-key")
	srv, err := New(d, cfg, secret, filepath.Join(t.TempDir(), "access.log"))
	require.NoError(t, err)
	return srv, d, secret, dbPath
}

type shadowExecRow struct {
	ID                string
	Kind              string
	Source            string
	Trigger           string
	Status            string
	RunID             string
	ParentExecutionID string
	SessionID         string
}

func listShadowExecutions(t *testing.T, dbPath string) []shadowExecRow {
	t.Helper()
	sqlDB, err := sql.Open("sqlite3", dbPath)
	require.NoError(t, err)
	defer sqlDB.Close()
	rows, err := sqlDB.Query(`SELECT id, kind, source, trigger, status, run_id, parent_execution_id, session_id FROM executions ORDER BY started_at ASC, id ASC`)
	require.NoError(t, err)
	defer rows.Close()
	var out []shadowExecRow
	for rows.Next() {
		var r shadowExecRow
		require.NoError(t, rows.Scan(&r.ID, &r.Kind, &r.Source, &r.Trigger, &r.Status, &r.RunID, &r.ParentExecutionID, &r.SessionID))
		out = append(out, r)
	}
	require.NoError(t, rows.Err())
	return out
}

func eventKinds(list []events.Event) []string {
	out := make([]string, 0, len(list))
	for _, e := range list {
		out = append(out, e.Kind)
	}
	return out
}

func nonSystemMessages(payload map[string]any) []map[string]any {
	raw, _ := payload["messages"].([]any)
	out := make([]map[string]any, 0, len(raw))
	for _, item := range raw {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if role, _ := m["role"].(string); role == "system" {
			continue
		}
		out = append(out, m)
	}
	return out
}

// assertDerivedMatchesPayload 逐项断言 DeriveMessages 输出与上游 payload 非 system 消息一致。
func assertDerivedMatchesPayload(t *testing.T, payloadMsg map[string]any, got events.Message) {
	t.Helper()
	assert.Equal(t, payloadMsg["role"], got.Role)
	if content, ok := payloadMsg["content"].(string); ok {
		assert.Equal(t, content, got.Content)
	} else {
		assert.Empty(t, got.Content)
	}
	if id, ok := payloadMsg["tool_call_id"].(string); ok {
		assert.Equal(t, id, got.ToolCallID)
	}
	rawCalls, _ := payloadMsg["tool_calls"].([]any)
	if len(rawCalls) == 0 {
		assert.Empty(t, got.ToolCalls)
		return
	}
	require.Len(t, got.ToolCalls, len(rawCalls))
	for i, rc := range rawCalls {
		call, ok := rc.(map[string]any)
		require.True(t, ok)
		fn, _ := call["function"].(map[string]any)
		assert.Equal(t, call["id"], got.ToolCalls[i].ID)
		assert.Equal(t, fn["name"], got.ToolCalls[i].Name)
		assert.Equal(t, fn["arguments"], got.ToolCalls[i].Arguments)
	}
}

func TestExecutionShadowChatWithTool(t *testing.T) {
	var payloads []map[string]any
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p map[string]any
		_ = json.NewDecoder(r.Body).Decode(&p)
		payloads = append(payloads, p)
		w.Header().Set("Content-Type", "text/event-stream")
		if len(payloads) == 1 {
			writeChatReplySSE(w, chatReply("", agentCall("call_1", "list_tasks", `{}`)))
			return
		}
		writeChatReplySSE(w, chatReply("final answer"))
	}))
	defer upstream.Close()

	srv, d, secret, dbPath := newExecutionShadowTestServer(t, func(cfg *config.Config) {
		cfg.AI.Chat.Gateways = []config.ChatGateway{{ID: "g1", BaseURL: upstream.URL, APIKey: "k", Model: "m1"}}
		cfg.AI.Chat.Default = "g1"
		cfg.AI.Chat.Tools = true
	})
	e := irishttptest.New(t, srv.App())
	orgID, userID := createTestOrgUser(t, d)
	auth := authHeader(GenerateToken(userID, secret, 30))

	resp := e.POST("/api/ai/chat").WithHeader("Authorization", auth).
		WithJSON(map[string]any{"messages": []map[string]any{{"role": "user", "content": "我有哪些任务"}}}).
		Expect().Status(http.StatusOK).Raw()
	body := readTestBody(t, resp)
	assert.Contains(t, body, "event: tool_call")
	assert.Contains(t, body, "final answer")

	execs := listShadowExecutions(t, dbPath)
	require.Len(t, execs, 1)
	exec := execs[0]
	assert.Equal(t, events.ExecutionKindAgent, exec.Kind)
	assert.Equal(t, events.SourceChat, exec.Source)
	assert.Equal(t, "chat", exec.Trigger)
	assert.Equal(t, events.StatusDone, exec.Status)
	assert.Equal(t, orgID, int64(orgID))
	_ = orgID

	list, err := d.ListEvents(context.Background(), exec.ID, 0, 0)
	require.NoError(t, err)
	kinds := eventKinds(list)
	require.GreaterOrEqual(t, len(kinds), 7)
	assert.Equal(t, events.KindExecutionStarted, kinds[0])
	assert.Equal(t, events.KindUserMessage, kinds[1])
	assert.Equal(t, events.KindAssistantMessage, kinds[2])
	assert.Equal(t, events.KindToolCall, kinds[3])
	assert.Equal(t, events.KindToolResult, kinds[4])
	assert.Equal(t, events.KindAssistantMessage, kinds[5])
	assert.Equal(t, events.KindExecutionDone, kinds[len(kinds)-1])

	// 两段断言：工具轮后的 DeriveMessages == 第 2 次上游请求非 system messages
	svc := events.NewService(d, true)
	// 截取到 tool.result 为止（跳过最终 assistant.message 与 execution.finished）
	upToTool := make([]events.Event, 0, len(list))
	assistantCount := 0
	for _, evt := range list {
		if evt.Kind == events.KindAssistantMessage {
			assistantCount++
			if assistantCount > 1 {
				break
			}
		}
		if evt.Kind == events.KindExecutionDone {
			break
		}
		upToTool = append(upToTool, evt)
	}
	derivedTool, err := events.DeriveMessages(upToTool)
	require.NoError(t, err)
	require.Len(t, payloads, 2)
	round2Msgs := nonSystemMessages(payloads[1])
	require.Len(t, derivedTool, len(round2Msgs))
	for i := range round2Msgs {
		assertDerivedMatchesPayload(t, round2Msgs[i], derivedTool[i])
	}
	// 全部事件 DeriveMessages == 该序列 + 最终 assistant
	allMsgs, err := svc.Messages(context.Background(), exec.ID)
	require.NoError(t, err)
	require.Len(t, allMsgs, len(round2Msgs)+1)
	assert.Equal(t, "assistant", allMsgs[len(allMsgs)-1].Role)
	assert.Equal(t, "final answer", allMsgs[len(allMsgs)-1].Content)
}

func TestExecutionShadowChatPetAndFailure(t *testing.T) {
	t.Run("pet source", func(t *testing.T) {
		upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			writeChatReplySSE(w, chatReply("pet reply"))
		}))
		defer upstream.Close()
		srv, d, secret, dbPath := newExecutionShadowTestServer(t, func(cfg *config.Config) {
			cfg.AI.Chat.Gateways = []config.ChatGateway{{ID: "g1", BaseURL: upstream.URL, APIKey: "k", Model: "m1"}}
			cfg.AI.Chat.Default = "g1"
		})
		e := irishttptest.New(t, srv.App())
		_, userID := createTestOrgUser(t, d)
		auth := authHeader(GenerateToken(userID, secret, 30))
		resp := e.POST("/api/ai/chat").WithHeader("Authorization", auth).
			WithJSON(map[string]any{"messages": []map[string]any{{"role": "user", "content": "hi"}}, "pet": true}).
			Expect().Status(http.StatusOK).Raw()
		_ = readTestBody(t, resp)
		execs := listShadowExecutions(t, dbPath)
		require.Len(t, execs, 1)
		assert.Equal(t, events.SourcePet, execs[0].Source)
		assert.Equal(t, "pet_chat", execs[0].Trigger)
		list, err := d.ListEvents(context.Background(), execs[0].ID, 0, 0)
		require.NoError(t, err)
		msgs, err := events.DeriveMessages(list)
		require.NoError(t, err)
		require.Len(t, msgs, 2)
		assert.Equal(t, "hi", msgs[0].Content)
		assert.Equal(t, "pet reply", msgs[1].Content)
	})

	t.Run("failure writes attempt and failed", func(t *testing.T) {
		upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte("upstream boom"))
		}))
		defer upstream.Close()
		srv, d, secret, dbPath := newExecutionShadowTestServer(t, func(cfg *config.Config) {
			cfg.AI.Chat.Gateways = []config.ChatGateway{{ID: "g1", BaseURL: upstream.URL, APIKey: "k", Model: "m1"}}
			cfg.AI.Chat.Default = "g1"
		})
		e := irishttptest.New(t, srv.App())
		_, userID := createTestOrgUser(t, d)
		auth := authHeader(GenerateToken(userID, secret, 30))
		resp := e.POST("/api/ai/chat").WithHeader("Authorization", auth).
			WithJSON(map[string]any{"messages": []map[string]any{{"role": "user", "content": "hi"}}}).
			Expect().Raw()
		_ = readTestBody(t, resp)
		execs := listShadowExecutions(t, dbPath)
		require.Len(t, execs, 1)
		assert.Equal(t, events.StatusFailed, execs[0].Status)
		list, err := d.ListEvents(context.Background(), execs[0].ID, 0, 0)
		require.NoError(t, err)
		kinds := eventKinds(list)
		assert.Contains(t, kinds, events.KindAssistantAttempt)
		assert.Equal(t, events.KindExecutionDone, kinds[len(kinds)-1])
	})
}

func TestExecutionShadowChatMalformedToolCall(t *testing.T) {
	var payloads []map[string]any
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p map[string]any
		_ = json.NewDecoder(r.Body).Decode(&p)
		payloads = append(payloads, p)
		w.Header().Set("Content-Type", "text/event-stream")
		if len(payloads) == 1 {
			writeChatReplySSE(w, chatReply("", agentCall("c1", "list_tasks", `{bad`)))
			return
		}
		writeChatReplySSE(w, chatReply("done"))
	}))
	defer upstream.Close()
	srv, d, secret, dbPath := newExecutionShadowTestServer(t, func(cfg *config.Config) {
		cfg.AI.Chat.Gateways = []config.ChatGateway{{ID: "g1", BaseURL: upstream.URL, APIKey: "k", Model: "m1"}}
		cfg.AI.Chat.Default = "g1"
		cfg.AI.Chat.Tools = true
	})
	e := irishttptest.New(t, srv.App())
	_, userID := createTestOrgUser(t, d)
	auth := authHeader(GenerateToken(userID, secret, 30))
	_ = e.POST("/api/ai/chat").WithHeader("Authorization", auth).
		WithJSON(map[string]any{"messages": []map[string]any{{"role": "user", "content": "hi"}}}).
		Expect().Status(http.StatusOK).Raw()
	execs := listShadowExecutions(t, dbPath)
	require.Len(t, execs, 1)
	list, err := d.ListEvents(context.Background(), execs[0].ID, 0, 0)
	require.NoError(t, err)
	var assistantToolCalls string
	var toolCallArgs string
	for _, evt := range list {
		switch evt.Kind {
		case events.KindAssistantMessage:
			if strings.Contains(string(evt.Payload), "toolCalls") {
				assistantToolCalls = string(evt.Payload)
			}
		case events.KindToolCall:
			toolCallArgs = string(evt.Payload)
		}
	}
	assert.Contains(t, assistantToolCalls, `"arguments":"{}"`, "assistant.message toolCalls must keep call with sanitized arguments")
	assert.Contains(t, toolCallArgs, `"arguments":"{bad"`, "tool.call must record raw executed arguments")
	require.Len(t, payloads, 2)
	round2Msgs := nonSystemMessages(payloads[1])
	msgs, err := events.DeriveMessages(list)
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(msgs), len(round2Msgs))
	for i := range round2Msgs {
		assertDerivedMatchesPayload(t, round2Msgs[i], msgs[i])
	}
}

func TestExecutionShadowPipelineSteps(t *testing.T) {
	srv, d, _, dbPath := newExecutionShadowTestServer(t, nil)
	ctx := context.Background()
	orgID, userID := createTestOrgUser(t, d)
	runID := "run-pipe-1"
	def := pipeline.Definition{Steps: []pipeline.Step{
		{ID: "s1", Uses: "tool/list_tasks", With: map[string]any{}},
		{ID: "s2", Uses: "tool/list_tasks", If: "false", With: map[string]any{}},
		{ID: "s3", Uses: "tool/no_such_tool", With: map[string]any{}},
		{ID: "s4", Uses: "tool/list_tasks", With: map[string]any{}},
	}}
	_, runErr := srv.runPipeline(withExecutionSource(ctx, events.SourceAPI, "api"), orgID, userID, runID, def)
	require.Error(t, runErr)

	execs := listShadowExecutions(t, dbPath)
	require.Len(t, execs, 1)
	assert.Equal(t, events.ExecutionKindWorkflow, execs[0].Kind)
	assert.Equal(t, events.SourceAPI, execs[0].Source)
	assert.Equal(t, "api", execs[0].Trigger)
	assert.Equal(t, events.StatusFailed, execs[0].Status)
	assert.Equal(t, runID, execs[0].RunID)

	list, err := d.ListEvents(ctx, execs[0].ID, 0, 0)
	require.NoError(t, err)
	var started, finished, skipped int
	for _, evt := range list {
		switch evt.Kind {
		case events.KindStepStarted:
			started++
		case events.KindStepFinished:
			finished++
		case events.KindStepSkipped:
			skipped++
		}
	}
	// s1 ok; s2 if=false skip; s3 failed; s4 upstream failed skip
	assert.Equal(t, 2, started)
	assert.Equal(t, 2, finished)
	assert.Equal(t, 2, skipped)
	assert.Equal(t, events.KindExecutionDone, list[len(list)-1].Kind)

	// pipeline_runs 旧行为不变
	pr, ok, err := d.GetPipelineRun(ctx, orgID, userID, runID)
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, "failed", pr.Status)
}

func TestExecutionShadowPipelineRetryAndEarlyFailure(t *testing.T) {
	srv, d, _, dbPath := newExecutionShadowTestServer(t, nil)
	ctx := context.Background()
	orgID, userID := createTestOrgUser(t, d)

	// 重试：failed 步骤 retry=1 → 2 次 started + 1 次 finished
	def := pipeline.Definition{Steps: []pipeline.Step{{ID: "s1", Uses: "tool/no_such_tool", Retry: 1, With: map[string]any{}}}}
	_, err := srv.runPipeline(withExecutionSource(ctx, events.SourceJob, "job"), orgID, userID, "run-retry", def)
	require.Error(t, err)
	execs := listShadowExecutions(t, dbPath)
	require.Len(t, execs, 1)
	assert.Equal(t, events.SourceJob, execs[0].Source)
	list, err := d.ListEvents(ctx, execs[0].ID, 0, 0)
	require.NoError(t, err)
	started, finished := 0, 0
	for _, evt := range list {
		if evt.Kind == events.KindStepStarted {
			started++
		}
		if evt.Kind == events.KindStepFinished {
			finished++
		}
	}
	assert.Equal(t, 2, started)
	assert.Equal(t, 1, finished)

	// CreatePipelineRun 失败（重复 runID）：execution 仍以 failed 收尾，不留 running
	simple := pipeline.Definition{Steps: []pipeline.Step{{ID: "s1", Uses: "tool/list_tasks", With: map[string]any{}}}}
	_, err = srv.runPipeline(ctx, orgID, userID, "run-retry", simple)
	require.Error(t, err)
	all := listShadowExecutions(t, dbPath)
	require.Len(t, all, 2)
	var second shadowExecRow
	for _, e := range all {
		if e.RunID == "run-retry" && e.ID != execs[0].ID {
			second = e
		}
	}
	require.NotEmpty(t, second.ID)
	assert.Equal(t, events.StatusFailed, second.Status)
}

func TestExecutionShadowParentAndSourceContext(t *testing.T) {
	srv, d, _, dbPath := newExecutionShadowTestServer(t, nil)
	ctx := context.Background()
	orgID, userID := createTestOrgUser(t, d)

	outer := srv.startExecution(ctx, events.Execution{OrgID: orgID, UserID: userID, Kind: events.ExecutionKindAgent, Source: events.SourceChat, Trigger: "chat"})
	require.NotNil(t, outer)
	require.NoError(t, outer.Emit(ctx, events.KindUserMessage, "user", map[string]any{"content": "hi"}, false))

	nestedCtx := withExecutionSource(withExecutionRecorder(ctx, outer), events.SourceTool, "tool")
	src, trig := executionSourceFromContext(nestedCtx)
	assert.Equal(t, events.SourceTool, src)
	assert.Equal(t, "tool", trig)
	assert.Equal(t, outer.ExecutionID(), executionIDFromContext(nestedCtx))

	def := pipeline.Definition{Steps: []pipeline.Step{{ID: "s1", Uses: "tool/list_tasks", With: map[string]any{}}}}
	_, err := srv.runPipeline(nestedCtx, orgID, userID, "run-nested", def)
	require.NoError(t, err)

	execs := listShadowExecutions(t, dbPath)
	require.Len(t, execs, 2)
	var child shadowExecRow
	for _, e := range execs {
		if e.RunID == "run-nested" {
			child = e
		}
	}
	require.NotEmpty(t, child.ID)
	assert.Equal(t, outer.ExecutionID(), child.ParentExecutionID)
	assert.Equal(t, events.SourceTool, child.Source)
}

func TestExecutionShadowDisabledAndNilSafe(t *testing.T) {
	off := false
	srvOff, d, _, dbPath := newExecutionShadowTestServer(t, func(cfg *config.Config) {
		cfg.ExecutionLog.Enabled = &off
	})
	assert.Nil(t, srvOff.execEvents)
	ctx := context.Background()
	orgID, userID := createTestOrgUser(t, d)
	def := pipeline.Definition{Steps: []pipeline.Step{{ID: "s1", Uses: "tool/list_tasks", With: map[string]any{}}}}
	_, err := srvOff.runPipeline(ctx, orgID, userID, "run-off", def)
	require.NoError(t, err)
	assert.Empty(t, listShadowExecutions(t, dbPath))

	// 默认开启装配非 nil
	srvOn, _, _, _ := newExecutionShadowTestServer(t, nil)
	require.NotNil(t, srvOn.execEvents)

	// &Server{} struct literal：execEvents nil → startExecution 返回 nil，finishExecution(nil) 安全
	bare := &Server{}
	assert.Nil(t, bare.startExecution(ctx, events.Execution{OrgID: 1, UserID: 1, Kind: events.ExecutionKindAgent, Source: events.SourceChat}))
	assert.NotPanics(t, func() { finishExecution(nil, events.StatusDone, nil, "") })
}

func TestExecutionShadowCreateAIRunFailureNoExecution(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeChatReplySSE(w, chatReply("unused"))
	}))
	defer upstream.Close()
	srv, d, secret, dbPath := newExecutionShadowTestServer(t, func(cfg *config.Config) {
		cfg.AI.Chat.Gateways = []config.ChatGateway{{ID: "g1", BaseURL: upstream.URL, APIKey: "k", Model: "m1"}}
		cfg.AI.Chat.Default = "g1"
	})
	// 用触发器让 ai_runs 插入失败，模拟 CreateAIRun 失败早退
	sqlDB, err := sql.Open("sqlite3", dbPath)
	require.NoError(t, err)
	_, err = sqlDB.Exec(`CREATE TRIGGER block_ai_runs BEFORE INSERT ON ai_runs BEGIN SELECT RAISE(ABORT, 'blocked'); END;`)
	require.NoError(t, err)
	require.NoError(t, sqlDB.Close())

	e := irishttptest.New(t, srv.App())
	_, userID := createTestOrgUser(t, d)
	auth := authHeader(GenerateToken(userID, secret, 30))
	_ = e.POST("/api/ai/chat").WithHeader("Authorization", auth).
		WithJSON(map[string]any{"messages": []map[string]any{{"role": "user", "content": "hi"}}}).
		Expect().Raw()
	assert.Empty(t, listShadowExecutions(t, dbPath), "CreateAIRun failure must not create execution")
}

func TestExecutionShadowRefineBranch(t *testing.T) {
	var calls int
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "text/event-stream")
		if calls == 1 {
			writeChatReplySSE(w, chatReply("draft-1"))
			return
		}
		writeChatReplySSE(w, chatReply("final-refined"))
	}))
	defer upstream.Close()
	srv, d, secret, dbPath := newExecutionShadowTestServer(t, func(cfg *config.Config) {
		cfg.AI.Chat.Gateways = []config.ChatGateway{{ID: "g1", BaseURL: upstream.URL, APIKey: "k", Model: "m1"}}
		cfg.AI.Chat.Default = "g1"
		cfg.AI.Chat.Tools = false
	})
	e := irishttptest.New(t, srv.App())
	_, userID := createTestOrgUser(t, d)
	auth := authHeader(GenerateToken(userID, secret, 30))
	resp := e.POST("/api/ai/chat").WithHeader("Authorization", auth).
		WithJSON(map[string]any{
			"messages":  []map[string]any{{"role": "user", "content": "think"}},
			"reasoning": true,
			"maxRounds": 2,
		}).Expect().Status(http.StatusOK).Raw()
	_ = readTestBody(t, resp)
	execs := listShadowExecutions(t, dbPath)
	require.Len(t, execs, 1)
	assert.Equal(t, events.StatusDone, execs[0].Status)
	list, err := d.ListEvents(context.Background(), execs[0].ID, 0, 0)
	require.NoError(t, err)
	msgs, err := events.DeriveMessages(list)
	require.NoError(t, err)
	require.Len(t, msgs, 2)
	assert.Equal(t, "think", msgs[0].Content)
	assert.Equal(t, "final-refined", msgs[1].Content)
	// 草稿不应写入 assistant.message
	for _, evt := range list {
		assert.NotContains(t, string(evt.Payload), "draft-1")
	}
}

func TestExecutionShadowRunPipelineToolSourceAndParent(t *testing.T) {
	srv, d, _, dbPath := newExecutionShadowTestServer(t, nil)
	ctx := context.Background()
	orgID, userID := createTestOrgUser(t, d)
	outer := srv.startExecution(ctx, events.Execution{OrgID: orgID, UserID: userID, Kind: events.ExecutionKindAgent, Source: events.SourceChat, Trigger: "chat"})
	require.NotNil(t, outer)
	req := httptest.NewRequest(http.MethodPost, "/", nil).WithContext(withExecutionRecorder(ctx, outer))
	ictx := srv.app.ContextPool.Acquire(httptest.NewRecorder(), req)
	defer srv.app.ContextPool.Release(ictx)
	ictx.Values().Set("orgID", orgID)
	ictx.Values().Set("userID", userID)
	res := execRunPipeline(srv, ictx, map[string]any{
		"name":  "p",
		"steps": []any{map[string]any{"id": "s1", "uses": "tool/list_tasks", "with": map[string]any{}}},
	})
	m, ok := res.(map[string]any)
	require.True(t, ok, "res=%#v", res)
	assert.Empty(t, m["error"])

	execs := listShadowExecutions(t, dbPath)
	require.Len(t, execs, 2)
	var child shadowExecRow
	for _, e := range execs {
		if e.ID != outer.ExecutionID() {
			child = e
		}
	}
	require.NotEmpty(t, child.ID)
	assert.Equal(t, events.SourceTool, child.Source)
	assert.Equal(t, "tool", child.Trigger)
	assert.Equal(t, outer.ExecutionID(), child.ParentExecutionID)
}

func TestExecutionShadowJobAndCronSource(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeChatReplySSE(w, chatReply("job output"))
	}))
	defer upstream.Close()
	srv, d, _, dbPath := newExecutionShadowTestServer(t, func(cfg *config.Config) {
		cfg.AI.Chat.Gateways = []config.ChatGateway{{ID: "g1", BaseURL: upstream.URL, APIKey: "k", Model: "m1"}}
		cfg.AI.Chat.Default = "g1"
	})
	ctx := context.Background()
	orgID, userID := createTestOrgUser(t, d)
	jobID, err := d.CreateAIJobWithSpec(ctx, orgID, userID, db.AIJobSpec{
		Name:       "shadow-job",
		CronExpr:   "0 3 * * *",
		Enabled:    true,
		TargetType: "pipeline",
		TargetJSON: `{"type":"pipeline","definition":{"steps":[{"id":"s1","uses":"tool/list_tasks","with":{}}]}}`,
	})
	require.NoError(t, err)

	// manual（run_job 工具路径）→ source=job, trigger=job
	require.NoError(t, srv.RunJobNow(withExecutionSource(ctx, events.SourceJob, "job"), orgID, userID, jobID))
	execs := listShadowExecutions(t, dbPath)
	require.Len(t, execs, 1)
	assert.Equal(t, events.SourceJob, execs[0].Source)
	assert.Equal(t, "job", execs[0].Trigger)
	assert.Equal(t, events.StatusDone, execs[0].Status)

	// cron 触发 → source=job, trigger=cron
	job, err := d.GetAIJobAny(ctx, jobID)
	require.NoError(t, err)
	require.NotNil(t, job)
	_, err = srv.execAIJob(ctx, *job, "cron")
	require.NoError(t, err)
	execs = listShadowExecutions(t, dbPath)
	require.Len(t, execs, 2)
	for _, e := range execs {
		if e.Trigger == "cron" {
			assert.Equal(t, events.SourceJob, e.Source)
		}
	}
	foundCron := false
	for _, e := range execs {
		if e.Source == events.SourceJob && e.Trigger == "cron" {
			foundCron = true
		}
	}
	assert.True(t, foundCron, "cron execution not found: %+v", execs)
}

// failingStore 用于验证影子写故障不影响主流程。
type failingStore struct{}

func (failingStore) CreateExecution(context.Context, events.Execution) error {
	return os.ErrClosed
}
func (failingStore) GetExecution(context.Context, string) (events.Execution, error) {
	return events.Execution{}, os.ErrClosed
}
func (failingStore) AppendEvent(context.Context, events.Event) (events.Event, error) {
	return events.Event{}, os.ErrClosed
}
func (failingStore) FinishExecution(context.Context, string, string, string, string) error {
	return os.ErrClosed
}
func (failingStore) ListEvents(context.Context, string, int64, int) ([]events.Event, error) {
	return nil, os.ErrClosed
}

func TestExecutionShadowStoreFailureDoesNotBreakPipeline(t *testing.T) {
	srv, d, _, dbPath := newExecutionShadowTestServer(t, nil)
	ctx := context.Background()
	orgID, userID := createTestOrgUser(t, d)
	srv.execEvents = events.NewService(failingStore{}, true)

	def := pipeline.Definition{Steps: []pipeline.Step{{ID: "s1", Uses: "tool/list_tasks", With: map[string]any{}}}}
	results, err := srv.runPipeline(ctx, orgID, userID, "run-store-fail", def)
	require.NoError(t, err, "shadow store failure must not fail pipeline")
	require.Len(t, results, 1)
	assert.Equal(t, "ok", results[0].Status)
	assert.Empty(t, listShadowExecutions(t, dbPath))
	pr, ok, err := d.GetPipelineRun(ctx, orgID, userID, "run-store-fail")
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, "done", pr.Status)
}
