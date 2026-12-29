package business

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type memStore struct {
	defs map[string]BusinessDefinition
	vers map[string]BusinessVersion
	recs map[string]Record
}

func newMemStore() *memStore {
	return &memStore{defs: map[string]BusinessDefinition{}, vers: map[string]BusinessVersion{}, recs: map[string]Record{}}
}

func (m *memStore) CreateDraft(_ context.Context, _, _ int64, def BusinessDefinition, ver BusinessVersion, _ DomainEvent) (BusinessDefinition, BusinessVersion, error) {
	m.defs[def.ID], m.vers[ver.ID] = def, ver
	return def, ver, nil
}
func (m *memStore) InsertVersion(_ context.Context, _, _ int64, defID string, ver BusinessVersion, _ DomainEvent) (BusinessVersion, error) {
	m.vers[ver.ID] = ver
	def := m.defs[defID]
	def.CurrentVersionID = ver.ID
	m.defs[defID] = def
	return ver, nil
}
func (m *memStore) MarkValidated(_ context.Context, _, _ int64, _, versionID string, _ DomainEvent) (BusinessVersion, error) {
	v := m.vers[versionID]
	v.Status = "validated"
	m.vers[versionID] = v
	return v, nil
}
func (m *memStore) Publish(_ context.Context, _, _ int64, defID, versionID string, _ DomainEvent) (BusinessDefinition, BusinessVersion, error) {
	for id, v := range m.vers {
		if v.DefinitionID == defID && v.Status == "published" {
			v.Status = "superseded"
			m.vers[id] = v
		}
	}
	v := m.vers[versionID]
	v.Status = "published"
	m.vers[versionID] = v
	def := m.defs[defID]
	def.CurrentVersionID, def.PublishedVersionID, def.Status = versionID, versionID, "published"
	m.defs[defID] = def
	return def, v, nil
}
func (m *memStore) GetDefinition(_ context.Context, _, _ int64, id string) (BusinessDefinition, error) {
	return m.defs[id], nil
}
func (m *memStore) ListDefinitions(context.Context, int64, int64, int) ([]BusinessDefinition, error) {
	return nil, nil
}
func (m *memStore) GetVersion(_ context.Context, _, _ int64, id string) (BusinessVersion, error) {
	return m.vers[id], nil
}
func (m *memStore) ListVersions(context.Context, int64, int64, string) ([]BusinessVersion, error) {
	return nil, nil
}
func (m *memStore) InsertRecord(_ context.Context, _, _ int64, defID, _, _, state, data string, evt RecordEvent) (Record, error) {
	r := Record{ID: evt.RecordID, DefinitionID: defID, State: state, DataJSON: data, Version: 1}
	m.recs[r.ID] = r
	return r, nil
}
func (m *memStore) UpdateRecord(_ context.Context, _, _ int64, id string, expected int64, data, _ string, _ RecordEvent) (Record, error) {
	r := m.recs[id]
	r.DataJSON, r.Version = data, expected+1
	m.recs[id] = r
	return r, nil
}
func (m *memStore) ApplyTransition(_ context.Context, _, _ int64, id string, expected int64, _, data string, evt RecordEvent) (Record, error) {
	r := m.recs[id]
	r.State, r.DataJSON, r.Version = evt.ToState, data, expected+1
	m.recs[id] = r
	return r, nil
}
func (m *memStore) GetRecord(_ context.Context, _, _ int64, id string) (Record, error) {
	return m.recs[id], nil
}
func (m *memStore) ListRecords(context.Context, int64, int64, string, int) ([]Record, error) {
	return nil, nil
}
func (m *memStore) ListRecordEvents(context.Context, int64, int64, string, int) ([]RecordEvent, error) {
	return nil, nil
}

func TestServiceWithFakeStoreAndDisabled(t *testing.T) {
	ctx := context.Background()
	var nilSvc *Service
	_, _, err := nilSvc.CreateDraft(ctx, 1, 2, validDefJSON(), "expense", "")
	assert.ErrorIs(t, err, ErrDisabled)

	svc := NewService(newMemStore(), true)
	def, v1, err := svc.CreateDraft(ctx, 1, 2, validDefJSON(), "expense", "")
	require.NoError(t, err)
	_, err = svc.Validate(ctx, 1, 2, def.ID, v1.ID)
	require.NoError(t, err)
	_, _, err = svc.Publish(ctx, 1, 2, def.ID, v1.ID)
	require.NoError(t, err)
	rec, err := svc.CreateRecord(ctx, 1, 2, def.ID, "e1", `{"amount":10}`)
	require.NoError(t, err)
	assert.Equal(t, "draft", rec.State)
	rec, err = svc.ApplyTransition(ctx, 1, 2, rec.ID, 1, "submit", `{"amount":10}`)
	require.NoError(t, err)
	assert.Equal(t, "submitted", rec.State)
}
