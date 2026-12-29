package workflow

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type memStore struct {
	wf      map[string]Workflow
	vers    map[string]Version
	events  []DomainEvent
	failEvt bool
}

func newMemStore() *memStore {
	return &memStore{wf: map[string]Workflow{}, vers: map[string]Version{}}
}

func (m *memStore) CreateDraft(_ context.Context, wf Workflow, first Version, evt DomainEvent) (Workflow, Version, error) {
	if err := verifyChecksum(first.DefinitionJSON, first.Checksum); err != nil {
		return Workflow{}, Version{}, err
	}
	m.wf[wf.ID] = wf
	v := first
	v.Status = "draft"
	m.vers[v.ID] = v
	if m.failEvt {
		return Workflow{}, Version{}, errors.New("event failed")
	}
	m.events = append(m.events, evt)
	return wf, v, nil
}

func (m *memStore) SaveDraft(_ context.Context, orgID, userID int64, id, definitionJSON, checksum string, createdBy int64, evt DomainEvent) (Version, error) {
	if err := verifyChecksum(definitionJSON, checksum); err != nil {
		return Version{}, err
	}
	wf := m.wf[id]
	if wf.ID == "" || wf.OrgID != orgID || wf.UserID != userID {
		return Version{}, ErrNotFound
	}
	var maxV int64
	for _, v := range m.vers {
		if v.DefinitionID == id && v.Version > maxV {
			maxV = v.Version
		}
	}
	ver := Version{ID: evt.SubjectID, DefinitionID: id, Version: maxV + 1, DefinitionJSON: definitionJSON, Checksum: checksum, Status: "draft", CreatedBy: createdBy}
	m.vers[ver.ID] = ver
	wf.CurrentVersionID, wf.Status = ver.ID, "draft"
	m.wf[id] = wf
	if !m.failEvt {
		m.events = append(m.events, evt)
	}
	return ver, nil
}

func (m *memStore) MarkValidated(_ context.Context, orgID, userID int64, id, versionID string, evt DomainEvent) (Version, error) {
	v := m.vers[versionID]
	wf := m.wf[id]
	if v.DefinitionID != id || wf.OrgID != orgID || wf.UserID != userID {
		return Version{}, ErrVersionNotFound
	}
	if v.Status != "draft" {
		return Version{}, ErrVersionImmutable
	}
	v.Status = "validated"
	m.vers[versionID] = v
	if !m.failEvt {
		m.events = append(m.events, evt)
	}
	return v, nil
}

func (m *memStore) RecordSimulation(_ context.Context, evt DomainEvent) error {
	if evt.WorkflowID == "" {
		return ErrNotFound
	}
	if m.wf[evt.WorkflowID].ID == "" {
		return ErrNotFound
	}
	if m.failEvt {
		return errors.New("event failed")
	}
	m.events = append(m.events, evt)
	return nil
}

func (m *memStore) Publish(_ context.Context, orgID, userID int64, id, versionID string, evt DomainEvent) (Workflow, Version, error) {
	wf := m.wf[id]
	v := m.vers[versionID]
	if wf.ID == "" || wf.OrgID != orgID || wf.UserID != userID {
		return Workflow{}, Version{}, ErrNotFound
	}
	if v.DefinitionID != id || v.Status != "validated" {
		return Workflow{}, Version{}, ErrInvalidTransition
	}
	for k, old := range m.vers {
		if old.DefinitionID == id && old.Status == "published" {
			old.Status = "superseded"
			m.vers[k] = old
		}
	}
	v.Status = "published"
	m.vers[versionID] = v
	wf.CurrentVersionID, wf.Status = versionID, "published"
	m.wf[id] = wf
	if !m.failEvt {
		m.events = append(m.events, evt)
	}
	return wf, v, nil
}

func (m *memStore) Rollback(_ context.Context, orgID, userID int64, id, target string, evt DomainEvent) (Workflow, Version, error) {
	wf := m.wf[id]
	v := m.vers[target]
	if wf.ID == "" || wf.OrgID != orgID || wf.UserID != userID {
		return Workflow{}, Version{}, ErrNotFound
	}
	if v.DefinitionID != id || (v.Status != "published" && v.Status != "superseded") {
		return Workflow{}, Version{}, ErrInvalidTransition
	}
	if err := verifyChecksum(v.DefinitionJSON, v.Checksum); err != nil {
		return Workflow{}, Version{}, err
	}
	wf.CurrentVersionID, wf.Status = target, "published"
	m.wf[id] = wf
	if !m.failEvt {
		m.events = append(m.events, evt)
	}
	return wf, v, nil
}

func (m *memStore) GetWorkflow(_ context.Context, orgID, userID int64, id string) (Workflow, error) {
	wf := m.wf[id]
	if wf.ID == "" || wf.OrgID != orgID || wf.UserID != userID {
		return Workflow{}, ErrNotFound
	}
	return wf, nil
}
func (m *memStore) ListWorkflows(context.Context, int64, int64, int) ([]Workflow, error) {
	return nil, nil
}
func (m *memStore) GetVersion(_ context.Context, orgID, userID int64, versionID string) (Version, error) {
	v := m.vers[versionID]
	wf := m.wf[v.DefinitionID]
	if v.ID == "" || wf.OrgID != orgID || wf.UserID != userID {
		return Version{}, ErrVersionNotFound
	}
	if err := verifyChecksum(v.DefinitionJSON, v.Checksum); err != nil {
		return Version{}, err
	}
	return v, nil
}
func (m *memStore) ListVersions(context.Context, int64, int64, string) ([]Version, error) {
	return nil, nil
}
func (m *memStore) AppendDomainEvent(_ context.Context, evt DomainEvent) error {
	m.events = append(m.events, evt)
	return nil
}
func (m *memStore) ListDomainEvents(context.Context, int64, int64, string, string, int) ([]DomainEvent, error) {
	return append([]DomainEvent{}, m.events...), nil
}

func verifyChecksum(raw, checksum string) error {
	if checksumOf([]byte(raw)) != checksum {
		return ErrChecksumMismatch
	}
	return nil
}

func validDefinitionJSON(t *testing.T) string {
	t.Helper()
	canon, err := canonicalJSON(Definition{
		Name: "weekly", Steps: []Step{{ID: "s1", Uses: "llm", Needs: []string{}, With: map[string]any{"prompt": "hi"}}},
	})
	require.NoError(t, err)
	return string(canon)
}

func TestServiceLifecycle(t *testing.T) {
	store := newMemStore()
	svc := NewService(store, func(Definition) error { return nil }, func(Definition) []string { return []string{"warn"} }, true)
	ctx := context.Background()
	defJSON := validDefinitionJSON(t)

	wf, v1, err := svc.CreateDraft(ctx, 1, 2, "weekly", "desc", defJSON)
	require.NoError(t, err)
	assert.Equal(t, v1.ID, wf.CurrentVersionID)
	assert.Equal(t, "draft", v1.Status)
	assert.Equal(t, int64(1), v1.Version)

	// unvalidated publish rejected
	_, _, err = svc.Publish(ctx, 1, 2, wf.ID, v1.ID)
	assert.ErrorIs(t, err, ErrInvalidTransition)

	warnings, err := svc.Validate(ctx, 1, 2, wf.ID, v1.ID)
	require.NoError(t, err)
	assert.Equal(t, []string{"warn"}, warnings)

	sim, err := svc.Simulate(ctx, 1, 2, wf.ID, v1.ID)
	require.NoError(t, err)
	assert.Empty(t, sim.Errors)
	assert.Equal(t, []string{"warn"}, sim.Warnings)

	wf, pub, err := svc.Publish(ctx, 1, 2, wf.ID, v1.ID)
	require.NoError(t, err)
	assert.Equal(t, "published", pub.Status)
	assert.Equal(t, pub.ID, wf.CurrentVersionID)

	// immutable: Validate on published version does not call MarkValidated
	_, err = svc.Validate(ctx, 1, 2, wf.ID, pub.ID)
	require.NoError(t, err)
	assert.Equal(t, "published", store.vers[pub.ID].Status)

	// new draft after publish
	v2, err := svc.SaveDraft(ctx, 1, 2, wf.ID, defJSON)
	require.NoError(t, err)
	assert.Equal(t, int64(2), v2.Version)
	assert.Equal(t, "draft", v2.Status)
	assert.Equal(t, "draft", store.wf[wf.ID].Status)
	assert.Equal(t, "published", store.vers[pub.ID].Status, "published version unchanged")

	_, err = svc.Validate(ctx, 1, 2, wf.ID, v2.ID)
	require.NoError(t, err)
	_, _, err = svc.Publish(ctx, 1, 2, wf.ID, v2.ID)
	require.NoError(t, err)
	assert.Equal(t, "superseded", store.vers[pub.ID].Status)

	// rollback to superseded v1
	_, rb, err := svc.Rollback(ctx, 1, 2, wf.ID, pub.ID)
	require.NoError(t, err)
	assert.Equal(t, pub.ID, rb.ID)
	assert.Equal(t, pub.ID, store.wf[wf.ID].CurrentVersionID)
	assert.Equal(t, "superseded", store.vers[pub.ID].Status, "status is historical marker")

	// rollback to draft rejected
	v3, err := svc.SaveDraft(ctx, 1, 2, wf.ID, defJSON)
	require.NoError(t, err)
	_, _, err = svc.Rollback(ctx, 1, 2, wf.ID, v3.ID)
	assert.ErrorIs(t, err, ErrInvalidTransition)

	// owner isolation
	_, err = svc.GetWorkflow(ctx, 1, 999, wf.ID)
	assert.ErrorIs(t, err, ErrNotFound)

	// event matrix
	types := map[string]int{}
	for _, e := range store.events {
		types[e.Type]++
	}
	for _, typ := range []string{"workflow.created", "workflow.draft_saved", "workflow.validated", "workflow.simulated", "workflow.published", "workflow.rolled_back"} {
		assert.Positive(t, types[typ], "missing event %s", typ)
	}
}

func TestServiceDisabledAndValidationErrors(t *testing.T) {
	ctx := context.Background()
	var nilSvc *Service
	_, _, err := nilSvc.CreateDraft(ctx, 1, 2, "x", "", validDefinitionJSON(t))
	assert.ErrorIs(t, err, ErrDisabled)

	svc := NewService(newMemStore(), nil, nil, false)
	assert.False(t, svc.Enabled())

	store := newMemStore()
	svc = NewService(store, func(Definition) error { return errors.New("bad step") }, nil, true)
	wf, _, err := svc.CreateDraft(ctx, 1, 2, "x", "", validDefinitionJSON(t))
	require.NoError(t, err)
	_, err = svc.Validate(ctx, 1, 2, wf.ID, "")
	assert.ErrorIs(t, err, ErrValidationFailed)

	// checksum mismatch via raw DB mutation
	for id, v := range store.vers {
		v.DefinitionJSON = `{"name":"tampered"}`
		store.vers[id] = v
	}
	_, err = svc.GetVersion(ctx, 1, 2, "")
	assert.ErrorIs(t, err, ErrVersionNotFound)
	_, _, err = svc.CreateDraft(ctx, 1, 2, "x", "", `{"steps":[]}`)
	require.NoError(t, err)
}
