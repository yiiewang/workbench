package db

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yiiewang/workbench/internal/business"
)

const testBusinessDefV1 = `{"name":"expense_claim","fields":[{"name":"amount","type":"number","required":true,"min":0,"max":1000},{"name":"approved","type":"boolean"}],"lifecycle":{"initial":"draft","states":["draft","submitted","paid"],"transitions":[{"from":"draft","action":"submit","to":"submitted"},{"from":"submitted","action":"pay","to":"paid","guardField":"approved","guardValue":true}]}}`

func TestBusinessStoreSQLiteLifecycle(t *testing.T) {
	d := newTestDB(t)
	ctx := context.Background()
	svc := business.NewService(NewBusinessStore(d), true)
	orgID, userID := int64(1), int64(2)

	def, v1, err := svc.CreateDraft(ctx, orgID, userID, testBusinessDefV1, "expense_claim", "desc")
	require.NoError(t, err)
	assert.Equal(t, v1.ID, def.CurrentVersionID)
	assert.Empty(t, def.PublishedVersionID)

	_, err = svc.Validate(ctx, orgID, userID, def.ID, v1.ID)
	require.NoError(t, err)
	def, _, err = svc.Publish(ctx, orgID, userID, def.ID, v1.ID)
	require.NoError(t, err)
	assert.Equal(t, v1.ID, def.PublishedVersionID)

	// published version immutable
	_, err = svc.Validate(ctx, orgID, userID, def.ID, v1.ID)
	require.NoError(t, err) // read-only on published

	rec, err := svc.CreateRecord(ctx, orgID, userID, def.ID, "claim-1", `{"amount":100,"approved":true}`)
	require.NoError(t, err)
	assert.Equal(t, "draft", rec.State)
	assert.Equal(t, int64(1), rec.Version)
	_, err = svc.CreateRecord(ctx, orgID, userID, def.ID, "claim-1", `{"amount":100}`)
	assert.ErrorIs(t, err, business.ErrVersionConflict)

	// data-only update keeps state; optimistic concurrency
	rec, err = svc.UpdateRecord(ctx, orgID, userID, rec.ID, 1, `{"amount":120,"approved":true}`)
	require.NoError(t, err)
	assert.Equal(t, "draft", rec.State)
	assert.Equal(t, int64(2), rec.Version)
	_, err = svc.UpdateRecord(ctx, orgID, userID, rec.ID, 1, `{"amount":130,"approved":true}`)
	assert.ErrorIs(t, err, business.ErrVersionConflict)

	// submit then guard blocks pay without approved=true, no event written
	rec, err = svc.ApplyTransition(ctx, orgID, userID, rec.ID, 2, "submit", `{"amount":120,"approved":true}`)
	require.NoError(t, err)
	assert.Equal(t, "submitted", rec.State)
	_, err = svc.ApplyTransition(ctx, orgID, userID, rec.ID, 3, "pay", `{"amount":120,"approved":false}`)
	assert.ErrorIs(t, err, business.ErrInvalidTransition)
	rec, err = svc.ApplyTransition(ctx, orgID, userID, rec.ID, 3, "pay", `{"amount":120,"approved":true}`)
	require.NoError(t, err)
	assert.Equal(t, "paid", rec.State)

	// SaveDraft v2 creates draft window without changing published_version_id
	defV2 := `{"name":"expense_claim","fields":[{"name":"amount","type":"number","required":true,"min":0,"max":2000},{"name":"approved","type":"boolean"}],"lifecycle":{"initial":"draft","states":["draft","submitted","paid"],"transitions":[{"from":"draft","action":"submit","to":"submitted"},{"from":"submitted","action":"pay","to":"paid","guardField":"approved","guardValue":true}]}}`
	v2, err := svc.SaveDraft(ctx, orgID, userID, def.ID, defV2)
	require.NoError(t, err)
	assert.Equal(t, int64(2), v2.Version)
	curDef, err := svc.GetDefinition(ctx, orgID, userID, def.ID)
	require.NoError(t, err)
	assert.Equal(t, v2.ID, curDef.CurrentVersionID)
	assert.Equal(t, v1.ID, curDef.PublishedVersionID, "draft window must keep published pointer")
	// records still work during draft window using published v1
	_, err = svc.CreateRecord(ctx, orgID, userID, def.ID, "claim-2", `{"amount":3000,"approved":true}`)
	assert.ErrorIs(t, err, business.ErrInvalidRecord, "v1 max is 1000")
	_, err = svc.CreateRecord(ctx, orgID, userID, def.ID, "claim-3", `{"amount":500,"approved":true}`)
	require.NoError(t, err)

	_, err = svc.Validate(ctx, orgID, userID, def.ID, v2.ID)
	require.NoError(t, err)
	_, v2, err = svc.Publish(ctx, orgID, userID, def.ID, v2.ID)
	require.NoError(t, err)
	assert.Equal(t, "published", v2.Status)
	old, err := svc.GetVersion(ctx, orgID, userID, v1.ID)
	require.NoError(t, err)
	assert.Equal(t, "superseded", old.Status)
	// v2 max 2000 now applies
	_, err = svc.CreateRecord(ctx, orgID, userID, def.ID, "claim-4", `{"amount":1500,"approved":true}`)
	require.NoError(t, err)

	// direct Store bypass must still validate against published definition (I-01 regression)
	store := NewBusinessStore(d)
	_, err = store.InsertRecord(ctx, orgID, userID, def.ID, v2.ID, "claim-bypass", "draft", `{"amount":10,"script":"evil"}`, business.RecordEvent{RecordID: "bypass-1"})
	assert.ErrorIs(t, err, business.ErrInvalidRecord)
	_, err = store.UpdateRecord(ctx, orgID, userID, rec.ID, 4, `{"amount":999999,"approved":true}`, "paid", business.RecordEvent{})
	assert.ErrorIs(t, err, business.ErrInvalidRecord)

	// owner isolation
	_, err = svc.GetDefinition(ctx, orgID, 999, def.ID)
	assert.ErrorIs(t, err, business.ErrNotFound)

	// event matrices
	domainEvts, err := d.ListDomainEvents(ctx, orgID, userID, "", "", 50)
	require.NoError(t, err)
	dTypes := map[string]bool{}
	for _, e := range domainEvts {
		dTypes[e.Type] = true
	}
	for _, typ := range []string{"business.definition_created", "business.draft_saved", "business.definition_validated", "business.definition_published"} {
		assert.True(t, dTypes[typ], "missing %s", typ)
	}
	recEvts, err := svc.ListRecordEvents(ctx, orgID, userID, rec.ID, 50)
	require.NoError(t, err)
	rTypes := map[string]bool{}
	for _, e := range recEvts {
		rTypes[e.Type] = true
	}
	for _, typ := range []string{"record.created", "record.updated", "record.transitioned"} {
		assert.True(t, rTypes[typ], "missing %s", typ)
	}
}
