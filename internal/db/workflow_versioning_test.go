package db

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yiiewang/workbench/internal/workflow"
)

func TestWorkflowStoreSQLiteLifecycle(t *testing.T) {
	d := newTestDB(t)
	ctx := context.Background()
	svc := workflow.NewService(d, nil, nil, true)
	defJSON := `{"name":"weekly","steps":[{"id":"s1","uses":"llm","needs":[],"with":{"prompt":"hi"}}]}`

	wf, v1, err := svc.CreateDraft(ctx, 1, 2, "weekly", "desc", defJSON)
	require.NoError(t, err)
	assert.Equal(t, v1.ID, wf.CurrentVersionID)

	// canonical check: non-canonical input is normalized by Service
	_, _, err = svc.CreateDraft(ctx, 1, 3, "weekly", "", `{"steps":[{"uses":"llm","id":"s1","needs":[]}]}`)
	require.NoError(t, err)

	// checksum tamper rejected by Store
	_, _, err = d.CreateDraft(ctx, workflow.Workflow{ID: "bad", OrgID: 1, UserID: 2, Name: "bad", CurrentVersionID: "vbad"},
		workflow.Version{ID: "vbad", DefinitionID: "bad", Version: 1, DefinitionJSON: defJSON, Checksum: "deadbeef"}, workflow.DomainEvent{})
	assert.ErrorIs(t, err, workflow.ErrChecksumMismatch)

	sim, err := svc.Simulate(ctx, 1, 2, wf.ID, v1.ID)
	require.NoError(t, err)
	assert.Empty(t, sim.Errors)
	assert.ErrorIs(t, d.RecordSimulation(ctx, workflow.DomainEvent{OrgID: 1, UserID: 999, WorkflowID: wf.ID, Type: "workflow.simulated"}), workflow.ErrNotFound)
	_, err = svc.Validate(ctx, 1, 2, wf.ID, v1.ID)
	require.NoError(t, err)
	_, pub, err := svc.Publish(ctx, 1, 2, wf.ID, v1.ID)
	require.NoError(t, err)
	assert.Equal(t, "published", pub.Status)

	// published version immutable: MarkValidated must reject
	_, err = d.MarkValidated(ctx, 1, 2, wf.ID, pub.ID, workflow.DomainEvent{})
	assert.ErrorIs(t, err, workflow.ErrVersionImmutable)

	// SaveDraft after publish creates new draft version, keeps published immutable
	v2, err := svc.SaveDraft(ctx, 1, 2, wf.ID, defJSON)
	require.NoError(t, err)
	assert.Equal(t, int64(2), v2.Version)
	old, err := d.GetVersion(ctx, 1, 2, pub.ID)
	require.NoError(t, err)
	assert.Equal(t, pub.DefinitionJSON, old.DefinitionJSON)
	assert.Equal(t, "published", old.Status)

	_, err = svc.Validate(ctx, 1, 2, wf.ID, v2.ID)
	require.NoError(t, err)
	_, _, err = svc.Publish(ctx, 1, 2, wf.ID, v2.ID)
	require.NoError(t, err)
	older, err := d.GetVersion(ctx, 1, 2, pub.ID)
	require.NoError(t, err)
	assert.Equal(t, "superseded", older.Status)

	_, rb, err := svc.Rollback(ctx, 1, 2, wf.ID, pub.ID)
	require.NoError(t, err)
	assert.Equal(t, pub.ID, rb.ID)
	gotWF, err := d.GetWorkflow(ctx, 1, 2, wf.ID)
	require.NoError(t, err)
	assert.Equal(t, pub.ID, gotWF.CurrentVersionID)
	assert.Equal(t, "published", gotWF.Status)

	// owner isolation
	_, err = d.GetWorkflow(ctx, 1, 999, wf.ID)
	assert.ErrorIs(t, err, workflow.ErrNotFound)
	_, err = d.GetVersion(ctx, 1, 999, pub.ID)
	assert.ErrorIs(t, err, workflow.ErrVersionNotFound)

	// domain_events lifecycle
	events, err := d.ListDomainEvents(ctx, 1, 2, wf.ID, "", 50)
	require.NoError(t, err)
	types := map[string]int{}
	for _, e := range events {
		types[e.Type]++
		assert.Equal(t, wf.ID, e.WorkflowID)
	}
	for _, typ := range []string{"workflow.created", "workflow.draft_saved", "workflow.validated", "workflow.simulated", "workflow.published", "workflow.rolled_back"} {
		assert.Positive(t, types[typ], "missing %s", typ)
	}

	// GetVersion checksum tamper detection
	_, err = d.conn.Exec(`UPDATE workflow_versions SET definition_json = ? WHERE id = ?`, `{"name":"tampered"}`, pub.ID)
	require.NoError(t, err)
	_, err = d.GetVersion(ctx, 1, 2, pub.ID)
	assert.ErrorIs(t, err, workflow.ErrChecksumMismatch)
}
