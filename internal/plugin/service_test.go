package plugin

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type memStore struct {
	items  map[string]Plugin
	events []DomainEvent
}

func newMemStore() *memStore { return &memStore{items: map[string]Plugin{}} }

func (m *memStore) Register(_ context.Context, p Plugin, evt DomainEvent) (Plugin, error) {
	m.items[p.ID] = p
	m.events = append(m.events, evt)
	return p, nil
}
func (m *memStore) SetStatus(_ context.Context, _, _ int64, id, status, lastError string, evt DomainEvent) (Plugin, error) {
	p := m.items[id]
	p.Status, p.LastError = status, lastError
	m.items[id] = p
	m.events = append(m.events, evt)
	return p, nil
}
func (m *memStore) Get(_ context.Context, _, _ int64, id string) (Plugin, error) {
	p, ok := m.items[id]
	if !ok {
		return Plugin{}, ErrNotFound
	}
	return p, nil
}
func (m *memStore) List(context.Context, int64, int64, int) ([]Plugin, error) { return nil, nil }
func (m *memStore) ListByStatus(_ context.Context, _, _ int64, status string) ([]Plugin, error) {
	out := []Plugin{}
	for _, p := range m.items {
		if p.Status == status {
			out = append(out, p)
		}
	}
	return out, nil
}
func (m *memStore) Unload(_ context.Context, _, _ int64, id string, evt DomainEvent) error {
	delete(m.items, id)
	m.events = append(m.events, evt)
	return nil
}

func TestPluginServiceLifecycle(t *testing.T) {
	store := newMemStore()
	svc := NewService(store, true)
	ctx := context.Background()
	p, err := svc.Register(ctx, validManifest())
	require.NoError(t, err)
	assert.Equal(t, "disabled", p.Status)
	assert.NoError(t, VerifyChecksum(p))

	p, err = svc.Enable(ctx, p.ID)
	require.NoError(t, err)
	assert.Equal(t, "enabled", p.Status)
	enabled, err := svc.ListByStatus(ctx, "enabled")
	require.NoError(t, err)
	require.Len(t, enabled, 1)

	_, err = svc.MarkFailed(ctx, p.ID, "mcp down")
	require.NoError(t, err)
	_, err = svc.Disable(ctx, p.ID)
	require.NoError(t, err)
	require.NoError(t, svc.Unload(ctx, p.ID))
	_, err = svc.Get(ctx, p.ID)
	assert.ErrorIs(t, err, ErrNotFound)

	types := map[string]bool{}
	for _, e := range store.events {
		types[e.Type] = true
	}
	for _, typ := range []string{"plugin.registered", "plugin.enabled", "plugin.failed", "plugin.disabled", "plugin.unloaded"} {
		assert.True(t, types[typ], "missing %s", typ)
	}

	var nilSvc *Service
	_, err = nilSvc.List(ctx, 10)
	assert.ErrorIs(t, err, ErrDisabled)
}
