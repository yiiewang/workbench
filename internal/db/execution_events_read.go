package db

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/yiiewang/workbench/internal/events"
)

// ExecInfo 模式识别读取的最小执行元信息。
type ExecInfo struct {
	ID         string
	Status     string
	StartedAt  string
	FinishedAt string
}

func (d *DB) ListRecentDoneExecutions(ctx context.Context, orgID, userID int64, limit int) ([]ExecInfo, error) {
	if limit <= 0 || limit > 100 {
		limit = 100
	}
	rows, err := d.conn.QueryContext(ctx, `SELECT id, status, started_at, COALESCE(finished_at, '')
		FROM executions WHERE org_id = ? AND user_id = ? AND status = 'done'
		ORDER BY started_at DESC, id DESC LIMIT ?`, orgID, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ExecInfo{}
	for rows.Next() {
		var e ExecInfo
		if err := rows.Scan(&e.ID, &e.Status, &e.StartedAt, &e.FinishedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// ListExecutionEvents 按 owner + done 过滤后返回该执行的事件；跨 owner 返回空切片。
func (d *DB) ListExecutionEvents(ctx context.Context, orgID, userID int64, executionID string) ([]events.Event, error) {
	var status string
	err := d.conn.QueryRowContext(ctx, `SELECT status FROM executions WHERE id = ? AND org_id = ? AND user_id = ?`, executionID, orgID, userID).Scan(&status)
	if err == sql.ErrNoRows {
		return []events.Event{}, nil
	}
	if err != nil {
		return nil, err
	}
	if status != events.StatusDone {
		return []events.Event{}, nil
	}
	rows, err := d.conn.QueryContext(ctx, `SELECT execution_id, seq, ts, kind, actor, payload_json, ignorable
		FROM execution_events WHERE execution_id = ? ORDER BY seq ASC`, executionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []events.Event{}
	for rows.Next() {
		var e events.Event
		var payload string
		if err := rows.Scan(&e.ExecutionID, &e.Seq, &e.TS, &e.Kind, &e.Actor, &payload, &e.Ignorable); err != nil {
			return nil, err
		}
		e.Payload = json.RawMessage(payload)
		out = append(out, e)
	}
	return out, rows.Err()
}
