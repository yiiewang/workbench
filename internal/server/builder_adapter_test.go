package server

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yiiewang/workbench/internal/builder"
	"github.com/yiiewang/workbench/internal/business"
	"github.com/yiiewang/workbench/internal/capability"
	"github.com/yiiewang/workbench/internal/config"
)

const builderTestDef = `{"name":"leave_request","fields":[{"name":"days","type":"number","required":true,"min":1,"max":30},{"name":"approved","type":"boolean"}],"rules":[{"id":"days_range","kind":"range","field":"days"}],"lifecycle":{"initial":"draft","states":["draft","submitted","approved"],"transitions":[{"from":"draft","action":"submit","to":"submitted"},{"from":"submitted","action":"approve","to":"approved","guardField":"approved","guardValue":true}]}}`

type scriptedLLM struct {
	replies []capability.LLMResponse
	err     error
	calls   int
	reqs    []capability.LLMRequest
}

func (f *scriptedLLM) Name() string { return "scripted" }
func (f *scriptedLLM) OpenStream(context.Context, capability.StreamRequest) (capability.StreamResponse, error) {
	return capability.StreamResponse{}, errors.New("no stream")
}
func (f *scriptedLLM) Round(_ context.Context, req capability.LLMRequest, _ func(capability.Delta)) (capability.LLMResponse, error) {
	f.calls++
	f.reqs = append(f.reqs, req)
	if f.err != nil {
		return capability.LLMResponse{}, f.err
	}
	i := f.calls - 1
	if i >= len(f.replies) {
		i = len(f.replies) - 1
	}
	return f.replies[i], nil
}

func newBuilderTestServer(t *testing.T, llm *scriptedLLM) (*Server, int64, int64) {
	t.Helper()
	srv, d, _, _ := newExecutionShadowTestServer(t, func(cfg *config.Config) {
		cfg.AI.Chat.Gateways = []config.ChatGateway{{ID: "g1", BaseURL: "http://127.0.0.1:1", APIKey: "k", Model: "m1"}}
		cfg.AI.Chat.Default = "g1"
	})
	srv.caps = newCapsTestRegistry(t, func(reg *capability.Registry) error {
		return reg.Register(capability.NameLLM, "scripted", llm)
	})
	orgID, userID := createTestOrgUser(t, d)
	return srv, orgID, userID
}

func stopReply(content string) capability.LLMResponse {
	return capability.LLMResponse{Content: content, FinishReason: "stop"}
}

func countDomainEvents(t *testing.T, srv *Server, orgID, userID int64, typ string) int {
	t.Helper()
	evts, err := srv.db.ListDomainEvents(context.Background(), orgID, userID, "", typ, 200)
	require.NoError(t, err)
	return len(evts)
}

func TestBuildBusinessDraftCreatesValidatedDraft(t *testing.T) {
	llm := &scriptedLLM{replies: []capability.LLMResponse{stopReply("```json\n" + builderTestDef + "\n```")}}
	srv, orgID, userID := newBuilderTestServer(t, llm)
	ctx := context.Background()
	requirement := "请假单：天数 1~30，提交后审批"

	res, err := srv.BuildBusinessDraft(ctx, orgID, userID, BusinessDraftRequest{
		Requirement: requirement, Name: "leave", SampleJSON: `{"days":3,"approved":false}`,
	})
	require.NoError(t, err)
	assert.Equal(t, 1, llm.calls)
	assert.Equal(t, "validated", res.Version.Status)
	assert.Equal(t, res.Version.ID, res.Definition.CurrentVersionID)
	assert.Empty(t, res.Definition.PublishedVersionID)
	assert.True(t, res.Simulation.Valid)
	assert.Equal(t, 1, res.Simulation.GuardBlockedTransitions)
	assert.Equal(t, []builder.Attempt{{N: 1}}, res.Attempts)

	req := llm.reqs[0]
	_, hasTools := req.Payload["tools"]
	assert.False(t, hasTools)
	assert.Equal(t, false, req.Payload["_thinking"])

	assert.Equal(t, 0, countDomainEvents(t, srv, orgID, userID, "business.definition_published"))
	evts, err := srv.db.ListDomainEvents(ctx, orgID, userID, "", "business.builder_drafted", 10)
	require.NoError(t, err)
	require.Len(t, evts, 1)
	assert.Equal(t, res.Version.ID, evts[0].SubjectID)
	assert.Equal(t, "builder", evts[0].Actor)
	assert.NotContains(t, evts[0].PayloadJSON, "请假")
	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(evts[0].PayloadJSON), &payload))
	assert.Equal(t, res.Definition.ID, payload["definitionId"])
	assert.Equal(t, float64(1), payload["attempts"])
	assert.Equal(t, "g1", payload["gateway"])
}

func TestBuildBusinessDraftSaveDraftKeepsPublishedVersion(t *testing.T) {
	llm := &scriptedLLM{replies: []capability.LLMResponse{stopReply(builderTestDef)}}
	srv, orgID, userID := newBuilderTestServer(t, llm)
	ctx := context.Background()

	def, v1, err := srv.business.CreateDraft(ctx, orgID, userID, builderTestDef, "leave", "")
	require.NoError(t, err)
	_, err = srv.business.Validate(ctx, orgID, userID, def.ID, v1.ID)
	require.NoError(t, err)
	_, _, err = srv.business.Publish(ctx, orgID, userID, def.ID, v1.ID)
	require.NoError(t, err)
	published := countDomainEvents(t, srv, orgID, userID, "business.definition_published")
	require.Equal(t, 1, published)

	res, err := srv.BuildBusinessDraft(ctx, orgID, userID, BusinessDraftRequest{
		Requirement: "加一个审批步骤", DefinitionID: def.ID, SampleJSON: `{"days":"x"}`,
	})
	require.NoError(t, err)
	assert.NotEqual(t, v1.ID, res.Version.ID)
	assert.Equal(t, int64(2), res.Version.Version)
	assert.Equal(t, res.Version.ID, res.Definition.CurrentVersionID)
	assert.Equal(t, v1.ID, res.Definition.PublishedVersionID)
	assert.False(t, res.Simulation.Valid)
	assert.NotEmpty(t, res.Simulation.RecordErrors)
	assert.Equal(t, published, countDomainEvents(t, srv, orgID, userID, "business.definition_published"))
}

func TestBuildBusinessDraftRejectsBeforeCallingLLM(t *testing.T) {
	llm := &scriptedLLM{replies: []capability.LLMResponse{stopReply(builderTestDef)}}
	srv, orgID, userID := newBuilderTestServer(t, llm)
	ctx := context.Background()

	_, err := srv.BuildBusinessDraft(ctx, orgID, userID, BusinessDraftRequest{Requirement: "x", Name: "  "})
	assert.ErrorIs(t, err, builder.ErrInvalidInput)
	_, err = srv.BuildBusinessDraft(ctx, orgID, userID, BusinessDraftRequest{Requirement: "x", Name: "n", Gateway: "missing"})
	assert.ErrorIs(t, err, builder.ErrInvalidInput)

	other, _, err := srv.business.CreateDraft(ctx, orgID+100, userID+100, builderTestDef, "other", "")
	require.NoError(t, err)
	_, err = srv.BuildBusinessDraft(ctx, orgID, userID, BusinessDraftRequest{Requirement: "x", DefinitionID: other.ID})
	assert.ErrorIs(t, err, business.ErrNotFound)

	assert.Equal(t, 0, llm.calls)
}

func TestBuildBusinessDraftLLMFailures(t *testing.T) {
	ctx := context.Background()

	llm := &scriptedLLM{err: errors.New("upstream 401: sk-secret")}
	srv, orgID, userID := newBuilderTestServer(t, llm)
	_, err := srv.BuildBusinessDraft(ctx, orgID, userID, BusinessDraftRequest{Requirement: "x", Name: "n"})
	assert.ErrorIs(t, err, builder.ErrGenerate)
	assert.NotContains(t, err.Error(), "sk-secret")
	assert.Equal(t, 1, llm.calls)

	truncated := &scriptedLLM{replies: []capability.LLMResponse{{Content: builderTestDef, FinishReason: "length"}}}
	srv, orgID, userID = newBuilderTestServer(t, truncated)
	_, err = srv.BuildBusinessDraft(ctx, orgID, userID, BusinessDraftRequest{Requirement: "x", Name: "n"})
	assert.ErrorIs(t, err, builder.ErrGenerate)

	bad := &scriptedLLM{replies: []capability.LLMResponse{stopReply(`{"name":"x","script":"evil","lifecycle":{"initial":"a","states":["a"]}}`)}}
	srv, orgID, userID = newBuilderTestServer(t, bad)
	res, err := srv.BuildBusinessDraft(ctx, orgID, userID, BusinessDraftRequest{Requirement: "x", Name: "n"})
	assert.ErrorIs(t, err, builder.ErrNoValidDraft)
	assert.Len(t, res.Attempts, builder.MaxAttempts)
	defs, err := srv.business.ListDefinitions(ctx, orgID, userID, 10)
	require.NoError(t, err)
	assert.Empty(t, defs)
	assert.Equal(t, 0, countDomainEvents(t, srv, orgID, userID, "business.builder_drafted"))
}

func TestBuilderWiringAndNoRoutes(t *testing.T) {
	srv, _, _, _ := newExecutionShadowTestServer(t, nil)
	assert.True(t, srv.builderEnabled)
	var builderRoutes []string
	for _, r := range srv.App().GetRoutesReadOnly() {
		if strings.Contains(strings.ToLower(r.Path()), "builder") {
			builderRoutes = append(builderRoutes, r.Method()+" "+r.Path())
		}
	}
	assert.ElementsMatch(t, []string{
		"POST /api/builder/business/drafts",
		"POST /api/builder/business/{defId}/publish",
		"POST /api/builder/workflows/drafts",
		"POST /api/builder/workflows/{wfId}/publish",
	}, builderRoutes)

	var empty Server
	assert.False(t, newBuilderEnabled(&empty))
	_, err := empty.BuildBusinessDraft(context.Background(), 1, 2, BusinessDraftRequest{Requirement: "x", Name: "n"})
	assert.ErrorIs(t, err, builder.ErrDisabled)
	var nilSrv *Server
	_, err = nilSrv.BuildBusinessDraft(context.Background(), 1, 2, BusinessDraftRequest{})
	assert.ErrorIs(t, err, builder.ErrDisabled)
}
