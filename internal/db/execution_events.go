package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/yiiewang/workbench/internal/events"
)

// execution_events.go：*DB 实现 events.Store（SQLite 事务）。
// execution 元数据在 executions，事件在 execution_events（append-only，(execution_id, seq) 唯一）。

var _ events.Store = (*DB)(nil)

const (
	execStatusRunning = "running"
)

func isTerminalExecutionStatus(status string) bool {
	switch status {
	case events.StatusDone, events.StatusFailed, events.StatusCancelled, events.StatusInterrupted:
		return true
	}
	return false
}

// CreateExecution 插入 execution 元数据；直接调用同样应用默认值（Status=running、EventFormat=1、InputJSON="{}"）。
func (d *DB) CreateExecution(ctx context.Context, exec events.Execution) error {
	if exec.ID == "" {
		return fmt.Errorf("%w: execution id is required", events.ErrInvalidPayload)
	}
	if exec.Status == "" {
		exec.Status = execStatusRunning
	}
	if exec.EventFormat <= 0 {
		exec.EventFormat = events.EventFormatV1
	}
	input := string(exec.InputJSON)
	if input == "" {
		input = "{}"
	}
	if !json.Valid([]byte(input)) {
		return fmt.Errorf("%w: input_json is not valid JSON", events.ErrInvalidPayload)
	}
	output := string(exec.OutputJSON)
	if output == "" {
		output = "{}"
	}
	if !json.Valid([]byte(output)) {
		return fmt.Errorf("%w: output_json is not valid JSON", events.ErrInvalidPayload)
	}
	_, err := d.conn.ExecContext(ctx,
		`INSERT INTO executions
		 (id, org_id, user_id, kind, source, status, parent_execution_id, session_id, run_id, trigger,
		  input_json, output_json, error, event_format)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		exec.ID, exec.OrgID, exec.UserID, exec.Kind, exec.Source, exec.Status,
		exec.ParentExecutionID, exec.SessionID, exec.RunID, exec.Trigger,
		input, output, exec.Error, exec.EventFormat)
	return err
}

// GetExecution 读取 execution；不存在返回 events.ErrExecutionNotFound。
func (d *DB) GetExecution(ctx context.Context, id string) (events.Execution, error) {
	var exec events.Execution
	var input, output string
	err := d.conn.QueryRowContext(ctx,
		`SELECT id, org_id, user_id, kind, source, status, parent_execution_id, session_id, run_id, trigger,
		        input_json, output_json, error, event_format, started_at, finished_at, updated_at
		 FROM executions WHERE id = ?`, id).
		Scan(&exec.ID, &exec.OrgID, &exec.UserID, &exec.Kind, &exec.Source, &exec.Status,
			&exec.ParentExecutionID, &exec.SessionID, &exec.RunID, &exec.Trigger,
			&input, &output, &exec.Error, &exec.EventFormat,
			&exec.StartedAt, &exec.FinishedAt, &exec.UpdatedAt)
	if err == sql.ErrNoRows {
		return events.Execution{}, events.ErrExecutionNotFound
	}
	if err != nil {
		return events.Execution{}, err
	}
	exec.InputJSON = []byte(input)
	exec.OutputJSON = []byte(output)
	return exec, nil
}

// AppendEvent 在事务内分配 seq 并追加事件；更新 executions.updated_at。
func (d *DB) AppendEvent(ctx context.Context, evt events.Event) (events.Event, error) {
	if evt.ExecutionID == "" || evt.Kind == "" {
		return events.Event{}, fmt.Errorf("%w: execution_id and kind are required", events.ErrInvalidPayload)
	}
	payload := evt.Payload
	if len(payload) == 0 {
		payload = json.RawMessage("{}")
	}
	if !json.Valid(payload) {
		return events.Event{}, fmt.Errorf("%w: event payload is not valid JSON", events.ErrInvalidPayload)
	}
	tx, err := d.conn.BeginTx(ctx, nil)
	if err != nil {
		return events.Event{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var exists int
	if err := tx.QueryRowContext(ctx, `SELECT 1 FROM executions WHERE id = ?`, evt.ExecutionID).Scan(&exists); err != nil {
		if err == sql.ErrNoRows {
			return events.Event{}, events.ErrExecutionNotFound
		}
		return events.Event{}, err
	}
	var nextSeq int64
	if err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(seq), 0) + 1 FROM execution_events WHERE execution_id = ?`, evt.ExecutionID).
		Scan(&nextSeq); err != nil {
		return events.Event{}, err
	}
	ignorable := 0
	if evt.Ignorable {
		ignorable = 1
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO execution_events (execution_id, seq, kind, actor, payload_json, ignorable)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		evt.ExecutionID, nextSeq, evt.Kind, evt.Actor, string(payload), ignorable); err != nil {
		return events.Event{}, err
	}
	var ts string
	if err := tx.QueryRowContext(ctx,
		`SELECT ts FROM execution_events WHERE execution_id = ? AND seq = ?`, evt.ExecutionID, nextSeq).
		Scan(&ts); err != nil {
		return events.Event{}, err
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE executions SET updated_at = datetime('now') WHERE id = ?`, evt.ExecutionID); err != nil {
		return events.Event{}, err
	}
	if err := tx.Commit(); err != nil {
		return events.Event{}, err
	}
	evt.Seq = nextSeq
	evt.TS = ts
	evt.Payload = append(json.RawMessage(nil), payload...)
	return evt, nil
}

// FinishExecution 将 running 执行置为终态；同终态重复调用幂等，不同终态返回 ErrExecutionTerminal。
func (d *DB) FinishExecution(ctx context.Context, id, status, outputJSON, errMsg string) error {
	if !isTerminalExecutionStatus(status) {
		return fmt.Errorf("%w: invalid terminal status %q", events.ErrInvalidPayload, status)
	}
	output := outputJSON
	if output == "" {
		output = "{}"
	}
	if !json.Valid([]byte(output)) {
		return fmt.Errorf("%w: output_json is not valid JSON", events.ErrInvalidPayload)
	}
	tx, err := d.conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var current string
	if err := tx.QueryRowContext(ctx, `SELECT status FROM executions WHERE id = ?`, id).Scan(&current); err != nil {
		if err == sql.ErrNoRows {
			return events.ErrExecutionNotFound
		}
		return err
	}
	if isTerminalExecutionStatus(current) {
		if current == status {
			return nil
		}
		return fmt.Errorf("%w: current %q, want %q", events.ErrExecutionTerminal, current, status)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE executions SET status = ?, output_json = ?, error = ?, finished_at = datetime('now'), updated_at = datetime('now')
		 WHERE id = ? AND status = ?`, status, output, errMsg, id, current); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

// ListEvents 按 seq 升序读取事件；afterSeq 为游标，limit<=0 表示不限制。
func (d *DB) ListEvents(ctx context.Context, executionID string, afterSeq int64, limit int) ([]events.Event, error) {
	query := `SELECT execution_id, seq, ts, kind, actor, payload_json, ignorable
	          FROM execution_events WHERE execution_id = ? AND seq > ? ORDER BY seq ASC`
	args := []any{executionID, afterSeq}
	if limit > 0 {
		query += ` LIMIT ?`
		args = append(args, limit)
	}
	rows, err := d.conn.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]events.Event, 0)
	for rows.Next() {
		var evt events.Event
		var payload string
		var ignorable int
		if err := rows.Scan(&evt.ExecutionID, &evt.Seq, &evt.TS, &evt.Kind, &evt.Actor, &payload, &ignorable); err != nil {
			return nil, err
		}
		evt.Payload = json.RawMessage(payload)
		evt.Ignorable = ignorable != 0
		out = append(out, evt)
	}
	return out, rows.Err()
}
