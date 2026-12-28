package server

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	irishttptest "github.com/kataras/iris/v12/httptest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yiiewang/workbench/internal/agent"
	"github.com/yiiewang/workbench/internal/capability"
	"github.com/yiiewang/workbench/internal/config"
)

func TestLLMOpenStreamProvider(t *testing.T) {
	var gotHeader http.Header
	var gotBody map[string]any
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHeader = r.Header.Clone()
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		if gotBody["fail"] == true {
			w.WriteHeader(http.StatusBadGateway)
			_, _ = io.WriteString(w, `  upstream boom  `)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: ok\n\n")
	}))
	defer upstream.Close()
	srv, _, _, _ := newExecutionShadowTestServer(t, nil)
	gw := config.ChatGateway{ID: "g1", BaseURL: upstream.URL, APIKey: "k", Model: "m1"}
	llmCap := srv.capabilities().LLM()
	require.NotNil(t, llmCap)

	payload := map[string]any{"model": "m1", "messages": []any{}, "stream": true}
	resp, err := llmCap.OpenStream(context.Background(), capability.StreamRequest{
		Gateway: capability.LLMGateway{BaseURL: gw.BaseURL, APIKey: gw.APIKey, Model: gw.Model},
		Payload: payload,
		Headers: map[string]string{"X-QA-Id": "qa-1", "X-Session-Id": "s-1", "Authorization": "evil"},
	})
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	require.NotNil(t, resp.Body)
	data, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	assert.Equal(t, "data: ok\n\n", string(data))
	assert.Equal(t, "Bearer k", gotHeader.Get("Authorization"))
	assert.Equal(t, "text/event-stream", gotHeader.Get("Accept"))
	assert.Equal(t, "qa-1", gotHeader.Get("X-QA-Id"))
	assert.Equal(t, "s-1", gotHeader.Get("X-Session-Id"))
	assert.NotEmpty(t, gotHeader.Get("X-Model-Request-Id"))
	assert.Equal(t, "m1", gotBody["model"])
	_, hasFail := gotBody["fail"]
	assert.False(t, hasFail)
	assert.Equal(t, "m1", payload["model"])

	// non-200
	resp, err = llmCap.OpenStream(context.Background(), capability.StreamRequest{
		Gateway: capability.LLMGateway{BaseURL: gw.BaseURL, APIKey: gw.APIKey, Model: gw.Model},
		Payload: map[string]any{"fail": true},
	})
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadGateway, resp.StatusCode)
	assert.Equal(t, "502 Bad Gateway", resp.StatusText)
	assert.Equal(t, "upstream boom", resp.Snippet)
	assert.Equal(t, "upstream", resp.ErrKind)
	assert.Nil(t, resp.Body)

	// build error: invalid JSON payload
	_, err = llmCap.OpenStream(context.Background(), capability.StreamRequest{
		Gateway: capability.LLMGateway{BaseURL: gw.BaseURL},
		Payload: map[string]any{"bad": func() {}},
	})
	var se *capability.StreamError
	require.ErrorAs(t, err, &se)
	assert.Equal(t, "build", se.Kind)

	// upstream transport error
	closed := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	closed.Close()
	_, err = llmCap.OpenStream(context.Background(), capability.StreamRequest{
		Gateway: capability.LLMGateway{BaseURL: closed.URL},
		Payload: map[string]any{},
	})
	require.ErrorAs(t, err, &se)
	assert.Equal(t, "upstream", se.Kind)
}

type recordingSink struct {
	events       []string
	doneErr      error
	openErr      error
	raw          []string
	deltas       []string
	usagePayload any
}

func (r *recordingSink) Open() error {
	r.events = append(r.events, "open")
	return r.openErr
}
func (r *recordingSink) WriteRaw(line string) bool {
	r.raw = append(r.raw, line)
	return true
}
func (r *recordingSink) Event(name string, data any) error {
	r.events = append(r.events, name)
	if name == "usage" {
		r.usagePayload = data
	}
	return nil
}
func (r *recordingSink) SSE(name string, data any) error {
	r.events = append(r.events, "sse:"+name)
	return nil
}
func (r *recordingSink) Delta(text string) error {
	r.deltas = append(r.deltas, text)
	return nil
}
func (r *recordingSink) Done() error {
	r.events = append(r.events, "done")
	return r.doneErr
}

func sseStreamBody(text string, usage bool) string {
	body := fmt.Sprintf("data: %s\n\n", `{"id":"1","object":"chat.completion.chunk","choices":[{"index":0,"delta":{"content":"`+text+`"},"finish_reason":null}]}`)
	if usage {
		body += "data: " + `{"id":"1","object":"chat.completion.chunk","choices":[],"usage":{"prompt_tokens":3,"completion_tokens":2,"total_tokens":5}}` + "\n\n"
	}
	return body + "data: [DONE]\n\n"
}

func TestServerStreamingRuntimeSuccessAndToolRound(t *testing.T) {
	var sink *recordingSink
	var roundCalls int
	finishCalls := 0
	req := agent.ChatRequest{
		Kind: "chat", MaxRounds: 2, ToolsOn: true,
		PayloadForRound: func(round, toolCallsUsed int, forceAnswer bool) (map[string]any, any) {
			return map[string]any{"model": "m1", "messages": []any{}, "round": round}, aiContextBreakdown{System: 1}
		},
		Stream: func(context.Context, map[string]any) (agent.ChatStream, error) {
			roundCalls++
			return agent.ChatStream{
				StatusCode: 200,
				Body:       io.NopCloser(strings.NewReader(sseStreamBody("answer", roundCalls == 1))),
			}, nil
		},
		ToolRound: func(context.Context, agent.ChatSink, agent.ChatRoundInput) (agent.ChatRoundOutput, error) {
			return agent.ChatRoundOutput{Failures: 1}, nil
		},
		Finish: func(context.Context) { finishCalls++ },
	}
	sink = &recordingSink{}
	res, err := (&serverStreamingRuntime{s: &Server{}}).Run(context.Background(), req, sink)
	require.NoError(t, err)
	// Round 1 has no tool_calls from stub, so it terminates in one round; usage present.
	assert.Equal(t, "done", res.RunStatus)
	assert.Equal(t, "answer", res.FinalContent)
	assert.Equal(t, int64(5), res.Usage.TotalTokens)
	assert.Equal(t, 1, roundCalls)
	assert.Equal(t, 1, finishCalls)
	assert.Contains(t, sink.events, "open")
	assert.Contains(t, sink.events, "usage")
	assert.Contains(t, sink.events, "sse:trace")
	assert.Equal(t, "done", sink.events[len(sink.events)-1])
	assert.Equal(t, aiUsage{PromptTokens: 3, CompletionTokens: 2, TotalTokens: 5}, sink.usagePayload)
	require.Len(t, res.Trace, 1)
	step, ok := res.Trace[0].(aiTraceStep)
	require.True(t, ok)
	assert.Equal(t, "m1", step.Model)
	assert.Equal(t, int64(3), step.PromptTokens)
	require.NotNil(t, step.Context)
	assert.Equal(t, int64(1), step.Context.System)
}

func TestServerStreamingRuntimeErrors(t *testing.T) {
	base := func(streamFn func(context.Context, map[string]any) (agent.ChatStream, error)) agent.ChatRequest {
		return agent.ChatRequest{
			MaxRounds: 1,
			PayloadForRound: func(int, int, bool) (map[string]any, any) {
				return map[string]any{"model": "m1"}, nil
			},
			Stream: streamFn,
		}
	}
	// build error
	r, err := (&serverStreamingRuntime{s: &Server{}}).Run(context.Background(), base(func(context.Context, map[string]any) (agent.ChatStream, error) {
		return agent.ChatStream{ErrKind: "build", ErrMsg: "请求组装失败", RawErr: assert.AnError}, assert.AnError
	}), &recordingSink{})
	require.Error(t, err)
	assert.Equal(t, "build", r.ErrStage)
	assert.Equal(t, "failed", r.RunStatus)
	assert.False(t, r.Opened)

	// non-200
	r, err = (&serverStreamingRuntime{s: &Server{}}).Run(context.Background(), base(func(context.Context, map[string]any) (agent.ChatStream, error) {
		return agent.ChatStream{StatusCode: 502, StatusText: "502 Bad Gateway", Snippet: "boom", ErrKind: "upstream"}, nil
	}), &recordingSink{})
	require.NoError(t, err)
	assert.Equal(t, "failed", r.RunStatus)
	assert.Equal(t, "upstream", r.ErrStage)
	assert.Equal(t, 502, r.StatusCode)
	assert.Equal(t, "上游返回 502 Bad Gateway", r.ErrMsg)
	assert.Equal(t, "upstream 502 Bad Gateway: boom", r.DetailMsg)

	// opened connection error uses ErrMsg (not DetailMsg)
	r, err = (&serverStreamingRuntime{s: &Server{}}).Run(context.Background(), base(func(context.Context, map[string]any) (agent.ChatStream, error) {
		return agent.ChatStream{StatusCode: 200, Body: io.NopCloser(strings.NewReader("data: {\"choices\":[{\"delta\":{\"content\":\"partial\"}}]}\n\n"))}, nil
	}), &recordingSink{openErr: assert.AnError})
	require.Error(t, err)
	assert.Equal(t, "build", r.ErrStage)
	assert.False(t, r.Opened)

	// Done error keeps runStatus failed
	sink := &recordingSink{doneErr: assert.AnError}
	r, err = (&serverStreamingRuntime{s: &Server{}}).Run(context.Background(), base(func(context.Context, map[string]any) (agent.ChatStream, error) {
		return agent.ChatStream{StatusCode: 200, Body: io.NopCloser(strings.NewReader(sseStreamBody("answer", false)))}, nil
	}), sink)
	require.NoError(t, err)
	assert.Equal(t, "failed", r.RunStatus)
	assert.Empty(t, r.ErrMsg)
}

func TestServerStreamingRuntimeToolRound(t *testing.T) {
	toolRoundCalls := 0
	req := agent.ChatRequest{
		MaxRounds: 1, ToolsOn: true,
		PayloadForRound: func(int, int, bool) (map[string]any, any) {
			return map[string]any{"model": "m1"}, nil
		},
		Stream: func(context.Context, map[string]any) (agent.ChatStream, error) {
			body := `data: {"choices":[{"delta":{"tool_calls":[{"index":0,"id":"c1","type":"function","function":{"name":"list_tasks","arguments":"{}"}}]}}]}` + "\n\n" +
				`data: {"choices":[{"delta":{},"finish_reason":"tool_calls"}]}` + "\n\n"
			return agent.ChatStream{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body + "data: [DONE]\n\n"))}, nil
		},
		ToolRound: func(_ context.Context, _ agent.ChatSink, in agent.ChatRoundInput) (agent.ChatRoundOutput, error) {
			toolRoundCalls++
			require.Len(t, in.ToolCalls, 1)
			assert.Equal(t, "list_tasks", in.ToolCalls[0].Name)
			return agent.ChatRoundOutput{Failures: 1}, nil
		},
	}
	res, err := (&serverStreamingRuntime{s: &Server{}}).Run(context.Background(), req, &recordingSink{})
	require.NoError(t, err)
	assert.Equal(t, 1, toolRoundCalls)
	assert.Equal(t, "done", res.RunStatus)
	require.NotEmpty(t, res.Trace)
	step, ok := res.Trace[0].(aiTraceStep)
	require.True(t, ok)
	assert.Equal(t, 1, step.ToolFailures)
}

func TestServerStreamingRuntimeFailureTracePreserved(t *testing.T) {
	// non-200 after one completed trace step would not happen in one round; simulate !alive after a successful first step
	// then a failing second round via Stream callback.
	calls := 0
	req := agent.ChatRequest{
		MaxRounds: 2, ToolsOn: true,
		PayloadForRound: func(int, int, bool) (map[string]any, any) {
			return map[string]any{"model": "m1"}, nil
		},
		Stream: func(context.Context, map[string]any) (agent.ChatStream, error) {
			calls++
			if calls == 1 {
				body := `data: {"choices":[{"delta":{"tool_calls":[{"index":0,"id":"c1","type":"function","function":{"name":"list_tasks","arguments":"{}"}}]}}]}` + "\n\n" +
					`data: {"choices":[{"delta":{},"finish_reason":"tool_calls","usage":{"prompt_tokens":3,"completion_tokens":2,"total_tokens":5}}]}` + "\n\n"
				return agent.ChatStream{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body + "data: [DONE]\n\n"))}, nil
			}
			return agent.ChatStream{StatusCode: 502, StatusText: "502 Bad Gateway", Snippet: "boom", ErrKind: "upstream"}, nil
		},
		ToolRound: func(context.Context, agent.ChatSink, agent.ChatRoundInput) (agent.ChatRoundOutput, error) {
			return agent.ChatRoundOutput{}, nil
		},
	}
	res, err := (&serverStreamingRuntime{s: &Server{}}).Run(context.Background(), req, &recordingSink{})
	require.NoError(t, err)
	assert.Equal(t, "failed", res.RunStatus)
	assert.Equal(t, 2, calls)
	require.Len(t, res.Trace, 1, "completed trace steps must be returned even on failed run")
	_, ok := res.Trace[0].(aiTraceStep)
	require.True(t, ok)
}

type buildErrLLM struct{}

func (buildErrLLM) Name() string { return "fake" }
func (buildErrLLM) Round(context.Context, capability.LLMRequest, func(capability.Delta)) (capability.LLMResponse, error) {
	return capability.LLMResponse{}, assert.AnError
}
func (buildErrLLM) OpenStream(context.Context, capability.StreamRequest) (capability.StreamResponse, error) {
	return capability.StreamResponse{}, &capability.StreamError{Kind: "build", Err: assert.AnError}
}

func TestHandleAIChatBuildErrorUsesServerError(t *testing.T) {
	srv, d, secret, _ := newExecutionShadowTestServer(t, func(cfg *config.Config) {
		cfg.AI.Chat.Gateways = []config.ChatGateway{{ID: "g1", BaseURL: "http://127.0.0.1:1", APIKey: "k", Model: "m1"}}
		cfg.AI.Chat.Default = "g1"
	})
	_, userID := createTestOrgUser(t, d)
	reg := capability.NewRegistry()
	require.NoError(t, reg.Register(capability.NameLLM, "fake", buildErrLLM{}))
	srv.caps = reg

	e := irishttptest.New(t, srv.App())
	e.POST("/api/ai/chat").WithHeader("Authorization", authHeader(GenerateToken(userID, secret, 30))).
		WithJSON(map[string]any{"messages": []map[string]any{{"role": "user", "content": "hi"}}}).
		Expect().Status(http.StatusInternalServerError)
}
