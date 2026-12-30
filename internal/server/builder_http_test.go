package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/iris-contrib/httpexpect/v2"
	irishttptest "github.com/kataras/iris/v12/httptest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yiiewang/workbench/internal/capability"
	"github.com/yiiewang/workbench/internal/config"
	"github.com/yiiewang/workbench/internal/db"
)

type builderHTTPEnv struct {
	srv    *Server
	d      *db.DB
	secret []byte
	e      *httpexpect.Expect
}

func newBuilderHTTPEnv(t *testing.T, llm capability.LLM) *builderHTTPEnv {
	t.Helper()
	srv, d, secret, _ := newExecutionShadowTestServer(t, func(cfg *config.Config) {
		cfg.AI.Chat.Gateways = []config.ChatGateway{{ID: "g1", BaseURL: "http://127.0.0.1:1", APIKey: "k", Model: "m1"}}
		cfg.AI.Chat.Default = "g1"
	})
	srv.caps = newCapsTestRegistry(t, func(reg *capability.Registry) error {
		return reg.Register(capability.NameLLM, "test", llm)
	})
	return &builderHTTPEnv{srv: srv, d: d, secret: secret, e: irishttptest.New(t, srv.App())}
}

func (env *builderHTTPEnv) user(t *testing.T, org, name string) (token string, orgID, userID int64) {
	t.Helper()
	token = createUser(t, env.d, env.secret, org, name, "pw123456")
	me := env.e.GET("/api/me").WithHeader("Authorization", authHeader(token)).
		Expect().Status(http.StatusOK).JSON().Object().Value("data").Object()
	return token, int64(me.Value("orgId").Number().Raw()), int64(me.Value("userId").Number().Raw())
}

func (env *builderHTTPEnv) draft(token string, body map[string]any) *httpexpect.Response {
	return env.e.POST("/api/builder/business/drafts").
		WithHeader("Authorization", authHeader(token)).WithJSON(body).Expect()
}

func (env *builderHTTPEnv) publish(token, defID string, body map[string]any) *httpexpect.Response {
	return env.e.POST("/api/builder/business/"+defID+"/publish").
		WithHeader("Authorization", authHeader(token)).WithJSON(body).Expect()
}

func decodeEnvelope(t *testing.T, raw string) (int, map[string]any) {
	t.Helper()
	var env struct {
		Code int            `json:"code"`
		Data map[string]any `json:"data"`
	}
	require.NoError(t, json.Unmarshal([]byte(raw), &env), raw)
	return env.Code, env.Data
}

// blockingLLM 阻塞到 ctx 结束再返回 ctx.Err()，用于超时与取消用例。
type blockingLLM struct {
	started chan struct{}
	calls   atomic.Int32
}

func (b *blockingLLM) Name() string { return "blocking" }
func (b *blockingLLM) OpenStream(context.Context, capability.StreamRequest) (capability.StreamResponse, error) {
	return capability.StreamResponse{}, context.Canceled
}
func (b *blockingLLM) Round(ctx context.Context, _ capability.LLMRequest, _ func(capability.Delta)) (capability.LLMResponse, error) {
	if b.calls.Add(1) == 1 && b.started != nil {
		close(b.started)
	}
	<-ctx.Done()
	return capability.LLMResponse{}, ctx.Err()
}

func TestBuilderHTTPDraftThenPublish(t *testing.T) {
	llm := &scriptedLLM{replies: []capability.LLMResponse{stopReply(builderTestDef)}}
	env := newBuilderHTTPEnv(t, llm)
	tok, orgID, userID := env.user(t, "acme", "alice")

	raw := env.draft(tok, map[string]any{"requirement": "请假单", "name": "leave", "sampleJson": `{"days":3}`}).
		Status(http.StatusOK).Body().Raw()
	code, data := decodeEnvelope(t, raw)
	assert.Equal(t, CodeOK, code)
	def := data["definition"].(map[string]any)
	ver := data["version"].(map[string]any)
	assert.Equal(t, "validated", ver["status"])
	assert.Equal(t, "", def["publishedVersionId"])
	assert.Equal(t, ver["id"], def["currentVersionId"])
	assert.Equal(t, true, data["simulation"].(map[string]any)["valid"])
	assert.Equal(t, []any{map[string]any{"n": float64(1)}}, data["attempts"])
	assert.Equal(t, 1, llm.calls)
	assert.Equal(t, 0, countDomainEvents(t, env.srv, orgID, userID, "business.definition_published"))

	defID, verID := def["id"].(string), ver["id"].(string)
	env.publish(tok, defID, map[string]any{"versionId": "  "}).Status(http.StatusBadRequest)
	raw = env.publish(tok, defID, map[string]any{"versionId": " " + verID + " "}).Status(http.StatusOK).Body().Raw()
	_, data = decodeEnvelope(t, raw)
	assert.Equal(t, verID, data["definition"].(map[string]any)["publishedVersionId"])
	assert.Equal(t, "published", data["version"].(map[string]any)["status"])
	assert.Equal(t, 1, countDomainEvents(t, env.srv, orgID, userID, "business.definition_published"))

	ctx := context.Background()
	v2, err := env.srv.business.SaveDraft(ctx, orgID, userID, defID, builderTestDef)
	require.NoError(t, err)
	raw = env.publish(tok, defID, map[string]any{"versionId": v2.ID}).Status(http.StatusConflict).Body().Raw()
	code, _ = decodeEnvelope(t, raw)
	assert.Equal(t, CodeBuilderConflict, code)

	raw = env.draft(tok, map[string]any{"requirement": "请假单", "name": "leave"}).Status(http.StatusConflict).Body().Raw()
	code, _ = decodeEnvelope(t, raw)
	assert.Equal(t, CodeBuilderConflict, code)
}

func TestBuilderHTTPAuthAndOwnerIsolation(t *testing.T) {
	llm := &scriptedLLM{replies: []capability.LLMResponse{stopReply(builderTestDef)}}
	env := newBuilderHTTPEnv(t, llm)
	tokA, orgA, userA := env.user(t, "acme", "alice")
	tokB, _, _ := env.user(t, "beta", "bob")

	env.e.POST("/api/builder/business/drafts").WithJSON(map[string]any{"requirement": "x", "name": "n"}).
		Expect().Status(http.StatusUnauthorized)
	env.e.POST("/api/builder/business/x/publish").WithJSON(map[string]any{"versionId": "v"}).
		Expect().Status(http.StatusUnauthorized)

	defA, verA, err := env.srv.business.CreateDraft(context.Background(), orgA, userA, builderTestDef, "leave", "")
	require.NoError(t, err)
	_, err = env.srv.business.Validate(context.Background(), orgA, userA, defA.ID, verA.ID)
	require.NoError(t, err)

	env.draft(tokB, map[string]any{"requirement": "x", "definitionId": defA.ID}).Status(http.StatusNotFound)
	env.publish(tokB, defA.ID, map[string]any{"versionId": verA.ID}).Status(http.StatusNotFound)
	assert.Equal(t, 0, llm.calls)

	got, err := env.srv.business.GetDefinition(context.Background(), orgA, userA, defA.ID)
	require.NoError(t, err)
	assert.Empty(t, got.PublishedVersionID)
	env.publish(tokA, defA.ID, map[string]any{"versionId": verA.ID}).Status(http.StatusOK)
}

func TestBuilderHTTPRequestValidation(t *testing.T) {
	llm := &scriptedLLM{replies: []capability.LLMResponse{stopReply(builderTestDef)}}
	env := newBuilderHTTPEnv(t, llm)
	tok, _, _ := env.user(t, "acme", "alice")

	for _, body := range []map[string]any{
		{"requirement": "", "name": "n"},
		{"requirement": "x"},
		{"requirement": "x", "name": "n", "gateway": "missing"},
	} {
		raw := env.draft(tok, body).Status(http.StatusBadRequest).Body().Raw()
		code, _ := decodeEnvelope(t, raw)
		assert.Equal(t, CodeInvalidParam, code, "body=%v", body)
	}
	assert.Equal(t, 0, llm.calls)

	raw := env.e.POST("/api/builder/business/drafts").WithHeader("Authorization", authHeader(tok)).
		WithHeader("Content-Type", "application/json").WithBytes([]byte("{not json")).
		Expect().Status(http.StatusBadRequest).Body().Raw()
	code, _ := decodeEnvelope(t, raw)
	assert.Equal(t, CodeInvalidJSON, code)

	huge := map[string]any{"requirement": strings.Repeat("a", builderMaxBodyBytes), "name": "n"}
	env.draft(tok, huge).Status(http.StatusRequestEntityTooLarge)
	env.publish(tok, "d1", map[string]any{"versionId": strings.Repeat("v", builderMaxBodyBytes)}).
		Status(http.StatusRequestEntityTooLarge)
}

func TestBuilderHTTPModelFailuresAndAIConfig(t *testing.T) {
	bad := &scriptedLLM{replies: []capability.LLMResponse{stopReply(`{"name":"x","script":"evil","lifecycle":{"initial":"a","states":["a"]}}`)}}
	env := newBuilderHTTPEnv(t, bad)
	tok, _, _ := env.user(t, "acme", "alice")
	raw := env.draft(tok, map[string]any{"requirement": "x", "name": "n"}).Status(http.StatusUnprocessableEntity).Body().Raw()
	code, data := decodeEnvelope(t, raw)
	assert.Equal(t, CodeBuilderInvalid, code)
	assert.Len(t, data["attempts"], 3)

	upstream := &scriptedLLM{err: errors.New("upstream 401: sk-secret-token")}
	env = newBuilderHTTPEnv(t, upstream)
	tok, _, _ = env.user(t, "acme", "alice")
	raw = env.draft(tok, map[string]any{"requirement": "x", "name": "n"}).Status(http.StatusBadGateway).Body().Raw()
	code, _ = decodeEnvelope(t, raw)
	assert.Equal(t, CodeBuilderUpstreamError, code)
	assert.NotContains(t, raw, "sk-secret-token")

	ok := &scriptedLLM{replies: []capability.LLMResponse{stopReply(builderTestDef)}}
	env = newBuilderHTTPEnv(t, ok)
	tok, _, _ = env.user(t, "acme", "alice")
	gateways := env.srv.cfg.AI.Chat.Gateways
	env.srv.cfg.AI.Chat.Gateways = nil
	for i := 0; i < builderRateLimitMax+1; i++ {
		raw = env.draft(tok, map[string]any{"requirement": "x", "name": "n"}).Status(http.StatusServiceUnavailable).Body().Raw()
		code, _ = decodeEnvelope(t, raw)
		assert.Equal(t, CodeAINotConfigured, code)
	}
	env.srv.cfg.AI.Chat.Gateways = gateways
	for i := 0; i < builderRateLimitMax; i++ {
		env.draft(tok, map[string]any{"requirement": "x"}).Status(http.StatusBadRequest)
	}
	assert.Equal(t, 0, ok.calls)
}

func TestBuilderHTTPRateLimit(t *testing.T) {
	env := newBuilderHTTPEnv(t, &scriptedLLM{replies: []capability.LLMResponse{stopReply(builderTestDef)}})
	tokA, _, _ := env.user(t, "acme", "alice")
	tokB, _, _ := env.user(t, "beta", "bob")
	for i := 0; i < builderRateLimitMax; i++ {
		env.draft(tokA, map[string]any{"requirement": "x"}).Status(http.StatusBadRequest)
	}
	raw := env.draft(tokA, map[string]any{"requirement": "x"}).Status(http.StatusTooManyRequests).Body().Raw()
	code, _ := decodeEnvelope(t, raw)
	assert.Equal(t, CodeTooManyRequests, code)
	assert.Contains(t, raw, "too many builder requests")
	env.draft(tokB, map[string]any{"requirement": "x"}).Status(http.StatusBadRequest)

	var l builderRateLimiter
	now := time.Now()
	for i := 0; i < builderRateLimitMax; i++ {
		require.True(t, l.allow(7, now))
	}
	assert.False(t, l.allow(7, now))
	assert.True(t, l.allow(7, now.Add(builderRateLimitWindow)))
}

func TestBuilderHTTPAuditRecordsKeysOnly(t *testing.T) {
	env := newBuilderHTTPEnv(t, &scriptedLLM{replies: []capability.LLMResponse{stopReply(builderTestDef)}})
	tok, _, _ := env.user(t, "acme", "alice")
	secretReq := "机密需求-sentinel-7781"
	env.draft(tok, map[string]any{"requirement": secretReq, "name": "leave"}).Status(http.StatusOK)

	raw := env.e.GET("/api/audit").WithHeader("Authorization", authHeader(tok)).Expect().Status(http.StatusOK).Body().Raw()
	assert.NotContains(t, raw, "sentinel-7781")
	var wrapper struct {
		Data struct {
			Logs []struct {
				Action string `json:"action"`
				Detail string `json:"detail"`
			} `json:"logs"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal([]byte(raw), &wrapper))
	var hit bool
	for _, l := range wrapper.Data.Logs {
		if !strings.Contains(l.Action, "/api/builder/business/drafts") {
			continue
		}
		hit = true
		var detail map[string]any
		require.NoError(t, json.Unmarshal([]byte(l.Detail), &detail))
		assert.ElementsMatch(t, []any{"requirement", "name"}, detail["fields"])
	}
	assert.True(t, hit, "audit row for builder draft missing")
}

func TestBuilderHTTPTimeout(t *testing.T) {
	prev := builderUpstreamTimeout
	builderUpstreamTimeout = 50 * time.Millisecond
	defer func() { builderUpstreamTimeout = prev }()

	env := newBuilderHTTPEnv(t, &blockingLLM{})
	tok, _, _ := env.user(t, "acme", "alice")
	raw := env.draft(tok, map[string]any{"requirement": "x", "name": "n"}).Status(http.StatusGatewayTimeout).Body().Raw()
	code, _ := decodeEnvelope(t, raw)
	assert.Equal(t, CodeAIUpstreamTimeout, code)
}

func TestBuilderHTTPClientCanceled(t *testing.T) {
	llm := &blockingLLM{started: make(chan struct{})}
	srv, d, secret, _ := newExecutionShadowTestServer(t, func(cfg *config.Config) {
		cfg.AI.Chat.Gateways = []config.ChatGateway{{ID: "g1", BaseURL: "http://127.0.0.1:1", APIKey: "k", Model: "m1"}}
		cfg.AI.Chat.Default = "g1"
	})
	srv.caps = newCapsTestRegistry(t, func(reg *capability.Registry) error {
		return reg.Register(capability.NameLLM, "blocking", llm)
	})
	tok := createUser(t, d, secret, "acme", "alice", "pw123456")
	app := srv.App()
	require.NoError(t, app.Build())

	req := httptest.NewRequest(http.MethodPost, "/api/builder/business/drafts",
		strings.NewReader(`{"requirement":"x","name":"n"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", authHeader(tok))
	reqCtx, cancel := context.WithCancel(req.Context())
	rec := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		app.ServeHTTP(rec, req.WithContext(reqCtx))
		close(done)
	}()

	select {
	case <-llm.started:
	case <-time.After(5 * time.Second):
		t.Fatal("handler never reached the LLM")
	}
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("handler did not return after cancel")
	}
	assert.Equal(t, statusClientClosedRequest, rec.Code)
	code, _ := decodeEnvelope(t, rec.Body.String())
	assert.Equal(t, CodeBuilderClientClosed, code)
}
