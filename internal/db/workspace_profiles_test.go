package db

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yiiewang/workbench/internal/events"
	"github.com/yiiewang/workbench/internal/profile"
)

func TestWorkspaceProfilesStoreSQLite(t *testing.T) {
	d := newTestDB(t)
	ctx := context.Background()
	svc := profile.NewService(d, true)

	p1, err := svc.Create(ctx, profile.Profile{ID: "p1", OrgID: 1, UserID: 2, Name: "dev", DefaultGateway: "g1", ToolNames: []string{"list_tasks"}})
	require.NoError(t, err)
	assert.Equal(t, "dev", p1.Name)
	_, err = svc.Create(ctx, profile.Profile{ID: "p1", OrgID: 1, UserID: 2, Name: "dev"})
	assert.ErrorIs(t, err, profile.ErrNameExists)

	_, err = svc.Create(ctx, profile.Profile{ID: "p2", OrgID: 1, UserID: 2, Name: "biz", AllowWrite: []string{"list_tasks"}})
	require.NoError(t, err)
	active, err := svc.Activate(ctx, 1, 2, "p1")
	require.NoError(t, err)
	assert.True(t, active.Active)
	got, err := svc.Active(ctx, 1, 2)
	require.NoError(t, err)
	assert.Equal(t, "p1", got.ID)
	_, err = svc.Activate(ctx, 1, 999, "p1")
	assert.ErrorIs(t, err, profile.ErrNotFound)

	_, err = svc.Update(ctx, 1, 2, "p1", profile.Profile{Name: "dev", DefaultGateway: "g2"})
	require.NoError(t, err)
	got, err = svc.Get(ctx, 1, 2, "p1")
	require.NoError(t, err)
	assert.Equal(t, "g2", got.DefaultGateway)
	assert.True(t, got.Active, "update must preserve active flag")

	evts, err := d.ListDomainEvents(ctx, 1, 2, "p1", "", 50)
	require.NoError(t, err)
	types := map[string]bool{}
	for _, e := range evts {
		types[e.Type] = true
	}
	assert.True(t, types["profile.created"])
	assert.True(t, types["profile.updated"])
	assert.True(t, types["profile.activated"])
}

func TestReadExecutionEventsOwnerFilter(t *testing.T) {
	d := newTestDB(t)
	ctx := context.Background()
	execs := []events.Execution{
		{ID: "e1", OrgID: 1, UserID: 2, Kind: events.ExecutionKindAgent, Source: events.SourceChat, Status: events.StatusDone},
		{ID: "e2", OrgID: 1, UserID: 999, Kind: events.ExecutionKindAgent, Source: events.SourceChat, Status: events.StatusDone},
	}
	for _, e := range execs {
		require.NoError(t, d.CreateExecution(ctx, e))
		_, err := d.AppendEvent(ctx, events.Event{ExecutionID: e.ID, Kind: events.KindToolCall, Payload: []byte(`{"name":"list_tasks"}`)})
		require.NoError(t, err)
		require.NoError(t, d.FinishExecution(ctx, e.ID, events.StatusDone, "", ""))
	}
	list, err := d.ListRecentDoneExecutions(ctx, 1, 2, 100)
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, "e1", list[0].ID)
	evts, err := d.ListExecutionEvents(ctx, 1, 2, "e1")
	require.NoError(t, err)
	require.Len(t, evts, 1)
	assert.Equal(t, events.KindToolCall, evts[0].Kind)
	cross, err := d.ListExecutionEvents(ctx, 1, 2, "e2")
	require.NoError(t, err)
	assert.Empty(t, cross, "cross-owner execution must be hidden")
}
