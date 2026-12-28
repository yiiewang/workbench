package db

import (
	"context"
	"io/fs"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yiiewang/workbench/internal/events"
)

func TestExecutionEventsMigrationAndDown(t *testing.T) {
	d := newTestDB(t)
	for _, table := range []string{"executions", "execution_events"} {
		ok, err := hasTable(d.conn, table)
		require.NoError(t, err)
		assert.True(t, ok, "table %s missing", table)
	}
	for _, idx := range []string{"idx_executions_owner", "idx_executions_status", "idx_executions_run", "idx_executions_parent", "idx_execution_events_kind"} {
		var n int
		require.NoError(t, d.conn.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='index' AND name=?`, idx).Scan(&n))
		assert.Equal(t, 1, n, "index %s missing", idx)
	}

	// down 迁移：独立临时库验证删表
	d2 := newTestDB(t)
	down, err := fs.ReadFile(migrationsFS, "migrations/000032_execution_events.down.sql")
	require.NoError(t, err)
	_, err = d2.conn.Exec(string(down))
	require.NoError(t, err)
	for _, table := range []string{"executions", "execution_events"} {
		ok, err := hasTable(d2.conn, table)
		require.NoError(t, err)
		assert.False(t, ok, "table %s should be dropped", table)
	}
}

func TestExecutionStoreCRUD(t *testing.T) {
	d := newTestDB(t)
	ctx := context.Background()

	// Create 默认值（空 Status/EventFormat/InputJSON）
	require.NoError(t, d.CreateExecution(ctx, events.Execution{ID: "exec-1", OrgID: 1, UserID: 2, Kind: events.ExecutionKindAgent, Source: events.SourceChat}))
	exec, err := d.GetExecution(ctx, "exec-1")
	require.NoError(t, err)
	assert.Equal(t, "running", exec.Status)
	assert.Equal(t, 1, exec.EventFormat)
	assert.Equal(t, "{}", string(exec.InputJSON))
	assert.NotEmpty(t, exec.StartedAt)

	// 未知 execution
	_, err = d.GetExecution(ctx, "missing")
	assert.ErrorIs(t, err, events.ErrExecutionNotFound)
	_, err = d.AppendEvent(ctx, events.Event{ExecutionID: "missing", Kind: events.KindUserMessage, Payload: []byte(`{}`)})
	assert.ErrorIs(t, err, events.ErrExecutionNotFound)

	// seq 自增与 ListEvents
	for i := 0; i < 3; i++ {
		evt, err := d.AppendEvent(ctx, events.Event{ExecutionID: "exec-1", Kind: events.KindUserMessage, Actor: "user", Payload: []byte(`{"content":"x"}`)})
		require.NoError(t, err)
		assert.Equal(t, int64(i+1), evt.Seq)
		assert.NotEmpty(t, evt.TS)
	}
	list, err := d.ListEvents(ctx, "exec-1", 0, 0)
	require.NoError(t, err)
	require.Len(t, list, 3)
	assert.Equal(t, int64(1), list[0].Seq)
	assert.Equal(t, int64(3), list[2].Seq)
	page, err := d.ListEvents(ctx, "exec-1", 1, 1)
	require.NoError(t, err)
	require.Len(t, page, 1)
	assert.Equal(t, int64(2), page[0].Seq)

	// payload 非法 JSON 拒绝
	_, err = d.AppendEvent(ctx, events.Event{ExecutionID: "exec-1", Kind: events.KindUserMessage, Payload: []byte("{bad")})
	assert.ErrorIs(t, err, events.ErrInvalidPayload)

	// Finish：running→done，重复同状态幂等，不同终态报错
	require.NoError(t, d.FinishExecution(ctx, "exec-1", events.StatusDone, `{"content":"ok"}`, ""))
	got, err := d.GetExecution(ctx, "exec-1")
	require.NoError(t, err)
	assert.Equal(t, events.StatusDone, got.Status)
	assert.NotEmpty(t, got.FinishedAt)
	require.NoError(t, d.FinishExecution(ctx, "exec-1", events.StatusDone, `{}`, ""))
	err = d.FinishExecution(ctx, "exec-1", events.StatusFailed, `{}`, "x")
	assert.ErrorIs(t, err, events.ErrExecutionTerminal)
	err = d.FinishExecution(ctx, "exec-1", "running", `{}`, "")
	assert.ErrorIs(t, err, events.ErrInvalidPayload)
	err = d.FinishExecution(ctx, "missing", events.StatusDone, `{}`, "")
	assert.ErrorIs(t, err, events.ErrExecutionNotFound)

	// 删除 execution 级联删除事件
	_, err = d.conn.Exec(`DELETE FROM executions WHERE id = ?`, "exec-1")
	require.NoError(t, err)
	list, err = d.ListEvents(ctx, "exec-1", 0, 0)
	require.NoError(t, err)
	assert.Empty(t, list)
}

func TestExecutionStoreValidation(t *testing.T) {
	d := newTestDB(t)
	ctx := context.Background()
	err := d.CreateExecution(ctx, events.Execution{ID: "", OrgID: 1, UserID: 2, Kind: "agent", Source: "chat"})
	assert.ErrorIs(t, err, events.ErrInvalidPayload)
	err = d.CreateExecution(ctx, events.Execution{ID: "e", OrgID: 1, UserID: 2, Kind: "agent", Source: "chat", InputJSON: []byte("{bad")})
	assert.ErrorIs(t, err, events.ErrInvalidPayload)
	err = d.CreateExecution(ctx, events.Execution{ID: "e", OrgID: 1, UserID: 2, Kind: "agent", Source: "chat", OutputJSON: []byte("{bad")})
	assert.ErrorIs(t, err, events.ErrInvalidPayload)
}
