package server

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yiiewang/workbench/internal/builder"
	"github.com/yiiewang/workbench/internal/capability"
	"github.com/yiiewang/workbench/internal/workflow"
)

const builderTestWorkflow = `{"name":"digest","steps":[{"id":"tasks","uses":"tool/list_tasks"},{"id":"sum","uses":"llm","with":{"prompt":"summarize {{ steps.tasks.output }}","tools":["read_file"]}}]}`

func mustWorkflow(t *testing.T, raw string) workflow.Definition {
	t.Helper()
	var d workflow.Definition
	require.NoError(t, json.Unmarshal([]byte(raw), &d), raw)
	return d
}

func TestReadOnlyToolSet(t *testing.T) {
	srv, _, _ := newBuilderTestServer(t, &scriptedLLM{replies: []capability.LLMResponse{stopReply("{}")}})
	srv.mcpTools = append(srv.mcpTools,
		aiTool{Name: "mcp_s_search", Desc: "search", NeedApproval: false},
		aiTool{Name: "mcp_s_mutate", Desc: "mutate", NeedApproval: true},
	)
	set := srv.readOnlyToolSet()
	for _, name := range []string{"list_tasks", "read_file", "list_dir", "search_files", "recall", "mcp_s_search"} {
		assert.Contains(t, set, name)
	}
	for _, name := range []string{"write_file", "send_email", "create_task", "notify_user", "run_pipeline",
		"run_job", "run_code", "mcp_s_mutate", "files", "web_search", "sandbox"} {
		assert.NotContains(t, set, name)
	}
}

func TestCheckReadOnlyWorkflow(t *testing.T) {
	srv, _, _ := newBuilderTestServer(t, &scriptedLLM{replies: []capability.LLMResponse{stopReply("{}")}})
	srv.mcpTools = append(srv.mcpTools, aiTool{Name: "mcp_s_mutate", Desc: "mutate", NeedApproval: true})
	set := srv.readOnlyToolSet()

	require.NoError(t, checkReadOnlyWorkflow(mustWorkflow(t, builderTestWorkflow), set))
	require.NoError(t, checkReadOnlyWorkflow(mustWorkflow(t,
		`{"name":"x","steps":[{"id":"a","uses":"llm","with":{"prompt":"p"}}]}`), set))

	cases := map[string]string{
		"allowWrite":          `{"name":"x","allowWrite":["list_tasks"],"steps":[{"id":"a","uses":"tool/list_tasks"}]}`,
		"write tool":          `{"name":"x","steps":[{"id":"a","uses":"tool/write_file"}]}`,
		"email":               `{"name":"x","steps":[{"id":"a","uses":"tool/send_email"}]}`,
		"approval mcp":        `{"name":"x","steps":[{"id":"a","uses":"tool/mcp_s_mutate"}]}`,
		"run_code":            `{"name":"x","steps":[{"id":"a","uses":"tool/run_code"}]}`,
		"run_pipeline":        `{"name":"x","steps":[{"id":"a","uses":"tool/run_pipeline"}]}`,
		"run_job":             `{"name":"x","steps":[{"id":"a","uses":"tool/run_job"}]}`,
		"unknown tool":        `{"name":"x","steps":[{"id":"a","uses":"tool/nope"}]}`,
		"case variant":        `{"name":"x","steps":[{"id":"a","uses":"tool/List_Tasks"}]}`,
		"whitespace":          `{"name":"x","steps":[{"id":"a","uses":" tool/list_tasks"}]}`,
		"api":                 `{"name":"x","steps":[{"id":"a","uses":"api/tasks"}]}`,
		"condition":           `{"name":"x","steps":[{"id":"a","uses":"condition/eval","with":{"expr":"true"}}]}`,
		"transform":           `{"name":"x","steps":[{"id":"a","uses":"transform/map"}]}`,
		"llm with name":       `{"name":"x","steps":[{"id":"a","uses":"llm/x","with":{"prompt":"p"}}]}`,
		"empty uses":          `{"name":"x","steps":[{"id":"a","uses":""}]}`,
		"alias files":         `{"name":"x","steps":[{"id":"a","uses":"llm","with":{"prompt":"p","tools":["files"]}}]}`,
		"alias web_search":    `{"name":"x","steps":[{"id":"a","uses":"llm","with":{"prompt":"p","tools":["web_search"]}}]}`,
		"alias sandbox":       `{"name":"x","steps":[{"id":"a","uses":"llm","with":{"prompt":"p","tools":["sandbox"]}}]}`,
		"llm write tool":      `{"name":"x","steps":[{"id":"a","uses":"llm","with":{"prompt":"p","tools":["write_file"]}}]}`,
		"llm non-string tool": `{"name":"x","steps":[{"id":"a","uses":"llm","with":{"prompt":"p","tools":[1]}}]}`,
		"llm tools string":    `{"name":"x","steps":[{"id":"a","uses":"llm","with":{"prompt":"p","tools":"read_file"}}]}`,
		"llm render":          `{"name":"x","steps":[{"id":"a","uses":"llm","with":{"prompt":"p","render":{"name":"n"}}}]}`,
		"llm reasoning":       `{"name":"x","steps":[{"id":"a","uses":"llm","with":{"prompt":"p","reasoning":true}}]}`,
		"llm maxRounds":       `{"name":"x","steps":[{"id":"a","uses":"llm","with":{"prompt":"p","maxRounds":9}}]}`,
	}
	for name, raw := range cases {
		err := checkReadOnlyWorkflow(mustWorkflow(t, raw), set)
		assert.ErrorIs(t, err, ErrWorkflowNotReadOnly, name)
	}
}

func TestBuildWorkflowDraftCreatesValidatedDraft(t *testing.T) {
	llm := &scriptedLLM{replies: []capability.LLMResponse{stopReply("```json\n" + builderTestWorkflow + "\n```")}}
	srv, orgID, userID := newBuilderTestServer(t, llm)
	ctx := context.Background()

	res, err := srv.BuildWorkflowDraft(ctx, orgID, userID, WorkflowDraftRequest{Requirement: "每周汇总待办-sentinel", Name: "weekly"})
	require.NoError(t, err)
	assert.Equal(t, 1, llm.calls)
	assert.Equal(t, "weekly", res.Workflow.Name)
	assert.Equal(t, "validated", res.Version.Status)
	assert.NotEmpty(t, res.Version.ValidatedAt)
	assert.Empty(t, res.Simulation.Errors)
	assert.Equal(t, []builder.Attempt{{N: 1}}, res.Attempts)

	system := llm.reqs[0].Payload["messages"].([]aiMessage)[0].Content
	assert.Contains(t, system, "- list_tasks")
	assert.NotContains(t, system, "- write_file")
	_, hasTools := llm.reqs[0].Payload["tools"]
	assert.False(t, hasTools)

	assert.Equal(t, 0, countDomainEvents(t, srv, orgID, userID, "workflow.published"))
	evts, err := srv.db.ListDomainEvents(ctx, orgID, userID, "", "workflow.builder_drafted", 10)
	require.NoError(t, err)
	require.Len(t, evts, 1)
	assert.Equal(t, res.Workflow.ID, evts[0].WorkflowID)
	assert.Equal(t, res.Version.ID, evts[0].SubjectID)
	assert.NotContains(t, evts[0].PayloadJSON, "sentinel")
	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(evts[0].PayloadJSON), &payload))
	keys := make([]string, 0, len(payload))
	for k := range payload {
		keys = append(keys, k)
	}
	assert.ElementsMatch(t, []string{"workflowId", "attempts", "requirementRunes", "gateway"}, keys)
	assert.Equal(t, float64(1), payload["attempts"])
}

func TestBuildWorkflowDraftSaveDraftKeepsPublished(t *testing.T) {
	llm := &scriptedLLM{replies: []capability.LLMResponse{stopReply(builderTestWorkflow)}}
	srv, orgID, userID := newBuilderTestServer(t, llm)
	ctx := context.Background()

	wf, v1, err := srv.workflows.CreateDraft(ctx, orgID, userID, "weekly", "", builderTestWorkflow)
	require.NoError(t, err)
	_, err = srv.workflows.Validate(ctx, orgID, userID, wf.ID, v1.ID)
	require.NoError(t, err)
	_, _, err = srv.workflows.Publish(ctx, orgID, userID, wf.ID, v1.ID)
	require.NoError(t, err)

	res, err := srv.BuildWorkflowDraft(ctx, orgID, userID, WorkflowDraftRequest{Requirement: "加一步", WorkflowID: wf.ID})
	require.NoError(t, err)
	assert.Equal(t, res.Version.ID, res.Workflow.CurrentVersionID)
	vers, err := srv.workflows.ListVersions(ctx, orgID, userID, wf.ID)
	require.NoError(t, err)
	status := map[string]string{}
	for _, v := range vers {
		status[v.ID] = v.Status
	}
	assert.Equal(t, "published", status[v1.ID])
	assert.Equal(t, "validated", status[res.Version.ID])
	assert.Equal(t, 1, countDomainEvents(t, srv, orgID, userID, "workflow.published"))
}

func TestBuildWorkflowDraftRejections(t *testing.T) {
	ctx := context.Background()
	llm := &scriptedLLM{replies: []capability.LLMResponse{stopReply(builderTestWorkflow)}}
	srv, orgID, userID := newBuilderTestServer(t, llm)

	_, err := srv.BuildWorkflowDraft(ctx, orgID, userID, WorkflowDraftRequest{Requirement: "x"})
	assert.ErrorIs(t, err, builder.ErrInvalidInput)
	other, _, err := srv.workflows.CreateDraft(ctx, orgID+100, userID+100, "other", "", builderTestWorkflow)
	require.NoError(t, err)
	_, err = srv.BuildWorkflowDraft(ctx, orgID, userID, WorkflowDraftRequest{Requirement: "x", WorkflowID: other.ID})
	assert.ErrorIs(t, err, workflow.ErrNotFound)
	assert.Equal(t, 0, llm.calls)

	writer := &scriptedLLM{replies: []capability.LLMResponse{stopReply(
		`{"name":"x","steps":[{"id":"a","uses":"llm","with":{"prompt":"p","tools":["write_file"]}}]}`)}}
	srv, orgID, userID = newBuilderTestServer(t, writer)
	res, err := srv.BuildWorkflowDraft(ctx, orgID, userID, WorkflowDraftRequest{Requirement: "x", Name: "w"})
	assert.ErrorIs(t, err, builder.ErrNoValidDraft)
	assert.Len(t, res.Attempts, builder.MaxAttempts)
	assert.Contains(t, res.Attempts[0].Error, "write_file")
	wfs, err := srv.workflows.ListWorkflows(ctx, orgID, userID, 10)
	require.NoError(t, err)
	assert.Empty(t, wfs)
	assert.Equal(t, 0, countDomainEvents(t, srv, orgID, userID, "workflow.builder_drafted"))

	var empty Server
	_, err = empty.BuildWorkflowDraft(ctx, 1, 2, WorkflowDraftRequest{Requirement: "x", Name: "n"})
	assert.ErrorIs(t, err, builder.ErrDisabled)
}

func TestPublishBuilderWorkflow(t *testing.T) {
	llm := &scriptedLLM{replies: []capability.LLMResponse{stopReply(builderTestWorkflow)}}
	srv, orgID, userID := newBuilderTestServer(t, llm)
	ctx := context.Background()

	res, err := srv.BuildWorkflowDraft(ctx, orgID, userID, WorkflowDraftRequest{Requirement: "x", Name: "weekly"})
	require.NoError(t, err)
	wf, ver, err := srv.PublishBuilderWorkflow(ctx, orgID, userID, " "+res.Workflow.ID+" ", res.Version.ID)
	require.NoError(t, err)
	assert.Equal(t, "published", ver.Status)
	assert.Equal(t, ver.ID, wf.CurrentVersionID)

	writeDef := `{"name":"w","steps":[{"id":"a","uses":"llm","with":{"prompt":"p","tools":["write_file"]}}]}`
	w2, wv, err := srv.workflows.CreateDraft(ctx, orgID, userID, "writer", "", writeDef)
	require.NoError(t, err)
	_, err = srv.workflows.Validate(ctx, orgID, userID, w2.ID, wv.ID)
	require.NoError(t, err, "P2-1 validateAIJobDefinition admits llm with.tools write tools")
	_, _, err = srv.PublishBuilderWorkflow(ctx, orgID, userID, w2.ID, wv.ID)
	assert.ErrorIs(t, err, ErrWorkflowNotReadOnly)

	allowDef := `{"name":"a","allowWrite":["list_tasks"],"steps":[{"id":"s1","uses":"tool/list_tasks","needs":[]}]}`
	w3, av, err := srv.workflows.CreateDraft(ctx, orgID, userID, "allow", "", allowDef)
	require.NoError(t, err)
	_, err = srv.workflows.Validate(ctx, orgID, userID, w3.ID, av.ID)
	require.NoError(t, err)
	_, _, err = srv.PublishBuilderWorkflow(ctx, orgID, userID, w3.ID, av.ID)
	assert.ErrorIs(t, err, ErrWorkflowNotReadOnly)

	noPrompt := `{"name":"np","steps":[{"id":"a","uses":"llm"}]}`
	w4, nv, err := srv.workflows.CreateDraft(ctx, orgID, userID, "noprompt", "", noPrompt)
	require.NoError(t, err)
	_, err = srv.workflows.Validate(ctx, orgID, userID, w4.ID, nv.ID)
	require.NoError(t, err)
	_, _, err = srv.PublishBuilderWorkflow(ctx, orgID, userID, w4.ID, nv.ID)
	assert.ErrorIs(t, err, ErrWorkflowNotReadOnly)

	_, _, err = srv.PublishBuilderWorkflow(ctx, orgID, userID, w2.ID, res.Version.ID)
	assert.ErrorIs(t, err, workflow.ErrUnauthorizedOwner)
	_, _, err = srv.PublishBuilderWorkflow(ctx, orgID, userID, w2.ID, "  ")
	assert.ErrorIs(t, err, builder.ErrInvalidInput)

	assert.False(t, isWorkflowNameConflict(nil))
}
