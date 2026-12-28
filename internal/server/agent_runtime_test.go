package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yiiewang/workbench/internal/agent"
	"github.com/yiiewang/workbench/internal/config"
	"github.com/yiiewang/workbench/internal/pipeline"
)

type fakeRuntime struct {
	req    agent.RunRequest
	result agent.RunResult
	err    error
}

func (f *fakeRuntime) Run(_ context.Context, req agent.RunRequest, executor agent.ToolExecutor, _ agent.EventSink) (agent.RunResult, error) {
	f.req = req
	_ = executor
	return f.result, f.err
}

func TestAgentRuntimeDelegationAndKind(t *testing.T) {
	srv, _, _, _ := newExecutionShadowTestServer(t, func(cfg *config.Config) {
		cfg.AI.Chat.Gateways = []config.ChatGateway{{ID: "g1", BaseURL: "http://127.0.0.1:1", APIKey: "k", Model: "m1"}}
		cfg.AI.Chat.Default = "g1"
	})
	fr := &fakeRuntime{result: agent.RunResult{Content: "ok", Reasoning: "think"}}
	srv.agentRT = fr
	on := true
	rctx := pipeline.NewRunContext(1, 2)
	content, reasoning, err := srv.aiChatAgentWith(agentOptions{
		StepID: "pet_mind", System: "custom system", Prompt: "p", ToolNames: []string{"list_tasks", "read_file"},
		MaxRounds: 3, Thinking: &on,
	}, context.Background(), rctx)
	require.NoError(t, err)
	assert.Equal(t, "ok", content)
	assert.Equal(t, "think", reasoning)
	assert.Equal(t, "pet_reactor", fr.req.Kind)
	assert.Equal(t, "pet_mind", fr.req.StepID)
	assert.Equal(t, "custom system", fr.req.System)
	assert.Equal(t, "p", fr.req.Prompt)
	assert.Equal(t, int64(1), fr.req.OrgID)
	assert.Equal(t, int64(2), fr.req.UserID)
	assert.Equal(t, 3, fr.req.MaxRounds)
	assert.NotNil(t, fr.req.Thinking)
	assert.True(t, *fr.req.Thinking)
	require.Len(t, fr.req.Tools, 2)
	assert.Equal(t, "list_tasks", fr.req.Tools[0].Name)
	assert.NotNil(t, fr.req.Logf)
	extras, ok := fr.req.Options[agentRunExtrasKey].(agentRunExtras)
	require.True(t, ok)
	require.Len(t, extras.tools, 2)

	// error path preserves partial reasoning and empty content
	fr.result = agent.RunResult{Reasoning: "partial"}
	fr.err = assert.AnError
	content, reasoning, err = srv.aiChatAgentWith(agentOptions{StepID: "mail_advice", Prompt: "p", ToolNames: []string{"list_tasks"}}, context.Background(), rctx)
	assert.ErrorIs(t, err, assert.AnError)
	assert.Empty(t, content)
	assert.Equal(t, "partial", reasoning)
	assert.Equal(t, "mail_advice", fr.req.Kind)
	assert.Equal(t, "pipeline_llm", kindFromStepID("step-1"))
}

type capturingExecutor struct {
	calls []agent.ToolCall
}

func (c *capturingExecutor) ExecuteTool(_ context.Context, call agent.ToolCall, _ *agent.RunRequest) any {
	c.calls = append(c.calls, call)
	return map[string]any{"ok": true}
}

func TestServerAgentRuntimeWithExecutorInjection(t *testing.T) {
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
		writeChatReplySSE(w, chatReply("最终答案"))
	}))
	defer upstream.Close()
	srv, _, _, _ := newExecutionShadowTestServer(t, func(cfg *config.Config) {
		cfg.AI.Chat.Gateways = []config.ChatGateway{{ID: "g1", BaseURL: upstream.URL, APIKey: "k", Model: "m1"}}
		cfg.AI.Chat.Default = "g1"
	})
	extras := agentRunExtras{tools: srv.scheduledAgentTools([]string{"list_tasks"}, nil)}
	require.Len(t, extras.tools, 1)
	req := agent.RunRequest{
		Kind: "pipeline_llm", StepID: "s1", Prompt: "hi", MaxRounds: 1,
		Tools: toolDescriptors(extras.tools), Logf: func(string, ...any) {},
		Options: map[string]any{agentRunExtrasKey: extras},
	}
	exec := &capturingExecutor{}
	res, err := (&serverAgentRuntime{s: srv}).Run(context.Background(), req, exec, nil)
	require.NoError(t, err)
	assert.Equal(t, "最终答案", res.Content)
	assert.Equal(t, 1, res.ToolCallsUsed)
	assert.Equal(t, 2, res.Rounds)
	require.Len(t, exec.calls, 1)
	assert.Equal(t, "list_tasks", exec.calls[0].Name)
	require.Len(t, payloads, 2)
	assert.Equal(t, "auto", payloads[0]["tool_choice"])
	_, hasTools := payloads[1]["tools"]
	assert.False(t, hasTools, "final round must not send tools")
}
