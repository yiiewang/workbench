package db

// 任务状态（job_state）：只放**调度控制**，不放内容。
//
// 内容（观察到什么、决定过什么）一律进 memories——全系统只有一套记忆。
// 这里留下的都是「写错会让任务停不下来或每轮重跑」的字段：
// status（是否继续触发）、iteration / last_run_at（轮次）、meta（事件游标、打扰预算）。

import (
	"context"
	"database/sql"
)

// 状态取值：非 active 时 cron 到点整轮跳过
const (
	JobStateActive = "active"
	JobStatePaused = "paused"
	JobStateDone   = "done"
)

// JobState 一个任务的调度状态
type JobState struct {
	JobID     int64  `json:"jobId"`
	Iteration int    `json:"iteration"`
	Status    string `json:"status"`
	// Meta 系统字段（JSON）：{"cursor":"...","quota":{"date":"..","count":N}}
	// 只由系统读写，模型不可写。
	Meta      string `json:"meta,omitempty"`
	LastRunAt string `json:"lastRunAt"`
	UpdatedAt string `json:"updatedAt"`
}

const jobStateColumns = `job_id, iteration, status, COALESCE(meta,'{}'), COALESCE(last_run_at,''), COALESCE(updated_at,'')`

// GetJobState 按 job 取；不存在返回 (nil, nil)
func (d *DB) GetJobState(ctx context.Context, jobID int64) (*JobState, error) {
	row := d.conn.QueryRowContext(ctx,
		`SELECT `+jobStateColumns+` FROM job_state WHERE job_id = ?`, jobID)
	var s JobState
	err := row.Scan(&s.JobID, &s.Iteration, &s.Status, &s.Meta, &s.LastRunAt, &s.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// EnsureJobState 初始化状态行（已存在则不动）
func (d *DB) EnsureJobState(ctx context.Context, jobID int64, status string) error {
	if status == "" {
		status = JobStateActive
	}
	_, err := d.conn.ExecContext(ctx,
		`INSERT INTO job_state (job_id, status) VALUES (?, ?)
		 ON CONFLICT(job_id) DO NOTHING`, jobID, status)
	return err
}

// ListJobStates 批量取状态（列表页用）
func (d *DB) ListJobStates(ctx context.Context, jobIDs []int64) (map[int64]JobState, error) {
	out := make(map[int64]JobState, len(jobIDs))
	if len(jobIDs) == 0 {
		return out, nil
	}
	placeholders := make([]byte, 0, len(jobIDs)*2)
	args := make([]any, 0, len(jobIDs))
	for i, id := range jobIDs {
		if i > 0 {
			placeholders = append(placeholders, ',')
		}
		placeholders = append(placeholders, '?')
		args = append(args, id)
	}
	rows, err := d.conn.QueryContext(ctx,
		`SELECT `+jobStateColumns+` FROM job_state WHERE job_id IN (`+string(placeholders)+`)`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var s JobState
		if err := rows.Scan(&s.JobID, &s.Iteration, &s.Status, &s.Meta, &s.LastRunAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		out[s.JobID] = s
	}
	return out, rows.Err()
}

// UpdateJobStateStatus 改调度状态（active / paused / done）；返回 false 表示状态行不存在。
func (d *DB) UpdateJobStateStatus(ctx context.Context, jobID int64, status string) (bool, error) {
	res, err := d.conn.ExecContext(ctx,
		`UPDATE job_state SET status = ?, updated_at = datetime('now') WHERE job_id = ?`, status, jobID)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// BumpJobStateIteration 轮次自增并记执行时刻（执行前调用：失败也算用掉一轮）
func (d *DB) BumpJobStateIteration(ctx context.Context, jobID int64, runAt string) error {
	_, err := d.conn.ExecContext(ctx,
		`UPDATE job_state SET iteration = iteration + 1, last_run_at = ?, updated_at = datetime('now')
		 WHERE job_id = ?`, runAt, jobID)
	return err
}

// UpdateJobStateMeta 覆写 meta（系统专用：事件游标与打扰预算）
func (d *DB) UpdateJobStateMeta(ctx context.Context, jobID int64, meta string) error {
	_, err := d.conn.ExecContext(ctx,
		`UPDATE job_state SET meta = ?, updated_at = datetime('now') WHERE job_id = ?`, meta, jobID)
	return err
}

// DeleteJobState 删任务时清理状态行
func (d *DB) DeleteJobState(ctx context.Context, jobID int64) error {
	_, err := d.conn.ExecContext(ctx, `DELETE FROM job_state WHERE job_id = ?`, jobID)
	return err
}
