package profile

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type memStore struct {
	items  map[string]Profile
	events []DomainEvent
}

func newMemStore() *memStore { return &memStore{items: map[string]Profile{}} }

func (m *memStore) Create(_ context.Context, p Profile, evt DomainEvent) (Profile, error) {
	if _, ok := m.items[p.ID]; ok {
		return Profile{}, ErrNameExists
	}
	m.items[p.ID] = p
	m.events = append(m.events, evt)
	return p, nil
}
func (m *memStore) Update(_ context.Context, orgID, userID int64, id string, p Profile, evt DomainEvent) (Profile, error) {
	cur, ok := m.items[id]
	if !ok || cur.OrgID != orgID || cur.UserID != userID {
		return Profile{}, ErrNotFound
	}
	p.ID, p.OrgID, p.UserID, p.Active = id, orgID, userID, cur.Active
	m.items[id] = p
	m.events = append(m.events, evt)
	return p, nil
}
func (m *memStore) Activate(_ context.Context, orgID, userID int64, id string, evt DomainEvent) (Profile, error) {
	cur, ok := m.items[id]
	if !ok || cur.OrgID != orgID || cur.UserID != userID {
		return Profile{}, ErrNotFound
	}
	for k, v := range m.items {
		if v.OrgID == orgID && v.UserID == userID {
			v.Active = k == id
			m.items[k] = v
		}
	}
	m.events = append(m.events, evt)
	return m.items[id], nil
}
func (m *memStore) Get(_ context.Context, orgID, userID int64, id string) (Profile, error) {
	p, ok := m.items[id]
	if !ok || p.OrgID != orgID || p.UserID != userID {
		return Profile{}, ErrNotFound
	}
	return p, nil
}
func (m *memStore) Active(_ context.Context, orgID, userID int64) (Profile, error) {
	for _, p := range m.items {
		if p.OrgID == orgID && p.UserID == userID && p.Active {
			return p, nil
		}
	}
	return Profile{}, ErrNotFound
}
func (m *memStore) List(context.Context, int64, int64, int) ([]Profile, error) { return nil, nil }

func TestProfileServiceLifecycle(t *testing.T) {
	store := newMemStore()
	svc := NewService(store, true)
	ctx := context.Background()
	p, err := svc.Create(ctx, Profile{ID: "p1", OrgID: 1, UserID: 2, Name: "dev", DefaultGateway: "g1"})
	require.NoError(t, err)
	assert.Equal(t, "dev", p.Name)
	_, err = svc.Create(ctx, Profile{ID: "p2", OrgID: 1, UserID: 2, Name: "biz"})
	require.NoError(t, err)
	active, err := svc.Activate(ctx, 1, 2, "p1")
	require.NoError(t, err)
	assert.True(t, active.Active)
	assert.False(t, store.items["p2"].Active)
	_, err = svc.Activate(ctx, 1, 999, "p1")
	assert.ErrorIs(t, err, ErrNotFound)
	_, err = svc.Create(ctx, Profile{ID: "p3", OrgID: 1, UserID: 2})
	assert.True(t, errors.Is(err, ErrInvalidProfile))
	types := map[string]bool{}
	for _, e := range store.events {
		types[e.Type] = true
	}
	assert.True(t, types["profile.created"])
	assert.True(t, types["profile.activated"])

	var nilSvc *Service
	_, err = nilSvc.Active(ctx, 1, 2)
	assert.ErrorIs(t, err, ErrDisabled)
}
