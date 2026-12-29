package server

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yiiewang/workbench/internal/db"
	"github.com/yiiewang/workbench/internal/pipeline"
	"github.com/yiiewang/workbench/internal/workflow"
)

func TestWorkflowVersionJobCompat(t *testing.T) {
	srv, d, _, _ := newExecutionShadowTestServer(t, nil)
	require.NotNil(t, srv.workflows)
	ctx := context.Background()
	orgID, userID := createTestOrgUser(t, d)

	defJSON := `{"name":"weekly","allowWrite":["list_tasks"],"steps":[{"id":"s1","uses":"tool/list_tasks","needs":[]}]}`
	wf, v1, err := srv.workflows.CreateDraft(ctx, orgID, userID, "weekly", "", defJSON)
	require.NoError(t, err)
	_, err = srv.workflows.Validate(ctx, orgID, userID, wf.ID, v1.ID)
	require.NoError(t, err)
	_, _, err = srv.workflows.Publish(ctx, orgID, userID, wf.ID, v1.ID)
	require.NoError(t, err)

	job := db.AIJobWithOwner{OrgID: orgID, UserID: userID, AIJob: db.AIJob{
		Name:       "weekly",
		Target:     json.RawMessage(`{"type":"pipeline","workflowVersionId":"` + v1.ID + `"}`),
		AllowWrite: []string{"list_tasks"},
	}}
	def, err := srv.buildAIJobDefinition(ctx, job, false)
	require.NoError(t, err)
	assert.Equal(t, "weekly", def.Name)
	require.Len(t, def.Steps, 1)
	assert.Equal(t, "tool/list_tasks", def.Steps[0].Uses)
	assert.Equal(t, []string{"list_tasks"}, def.AllowWrite, "job-level AllowWrite remains authoritative")

	// legacy inline path unchanged
	jobInline := db.AIJobWithOwner{OrgID: orgID, UserID: userID, AIJob: db.AIJob{
		Name:       "inline",
		Target:     json.RawMessage(`{"type":"pipeline","definition":{"steps":[{"id":"s1","uses":"tool/list_tasks"}]}}`),
		AllowWrite: []string{"list_tasks"},
	}}
	def, err = srv.buildAIJobDefinition(ctx, jobInline, false)
	require.NoError(t, err)
	require.Len(t, def.Steps, 1)
	assert.Equal(t, "tool/list_tasks", def.Steps[0].Uses)

	// conflict / missing definition / draft / missing workflows service
	_, err = parseAIJobTarget(db.AIJob{Target: json.RawMessage(`{"type":"pipeline","definition":{"steps":[]},"workflowVersionId":"x"}`)})
	require.ErrorContains(t, err, "cannot be combined")
	_, err = parseAIJobTarget(db.AIJob{Target: json.RawMessage(`{"type":"pipeline"}`)})
	require.ErrorContains(t, err, "pipeline target requires definition")
	_, draft, err := srv.workflows.CreateDraft(ctx, orgID, userID, "draft-wf", "", defJSON)
	require.NoError(t, err)
	_, err = srv.buildAIJobDefinition(ctx, db.AIJobWithOwner{OrgID: orgID, UserID: userID, AIJob: db.AIJob{
		Name:   "bad",
		Target: json.RawMessage(`{"type":"pipeline","workflowVersionId":"` + draft.ID + `"}`),
	}}, false)
	assert.ErrorIs(t, err, workflow.ErrInvalidTransition)

	srv.workflows = nil
	_, err = srv.buildAIJobDefinition(ctx, db.AIJobWithOwner{OrgID: orgID, UserID: userID, AIJob: db.AIJob{
		Name:   "bad",
		Target: json.RawMessage(`{"type":"pipeline","workflowVersionId":"` + v1.ID + `"}`),
	}}, false)
	assert.ErrorIs(t, err, workflow.ErrDisabled)

	// DTO conversion roundtrip
	pdef := pipeline.Definition{Name: "x", Steps: []pipeline.Step{{ID: "a", Uses: "llm", Needs: []string{}}}}
	assert.Equal(t, pdef, workflowToPipeline(pipelineToWorkflow(pdef)))
}
