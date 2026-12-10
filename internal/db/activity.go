package db

// 「最近动静」的只读查询：给 agent 的感知工具用。
// 只返回摘要字段与时间，不搬正文——它的作用是让 agent 知道"发生过什么"，
// 需要细节时再用 read_file / list_tasks 去看具体对象。

import "context"

// ActivityTask 任务动静摘要
type ActivityTask struct {
	ID             string
	Title          string
	Status         string
	Due            string
	Scheduled      string
	PostponedCount int
	UpdatedAt      string
}

// RecentTasks 按 updated_at >= since 倒序取任务摘要
func (d *DB) RecentTasks(ctx context.Context, orgID, userID int64, since string, limit int) ([]ActivityTask, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := d.conn.QueryContext(ctx,
		`SELECT id, title, status, COALESCE(due,''), COALESCE(scheduled,''),
		        COALESCE(postponed_count,0), COALESCE(updated_at,'')
		 FROM tasks
		 WHERE org_id = ? AND user_id = ? AND updated_at >= ?
		 ORDER BY updated_at DESC
		 LIMIT ?`, orgID, userID, since, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]ActivityTask, 0, limit)
	for rows.Next() {
		var t ActivityTask
		if err := rows.Scan(&t.ID, &t.Title, &t.Status, &t.Due, &t.Scheduled, &t.PostponedCount, &t.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// ActivityFailedRun 失败执行摘要（事件触发用）
type ActivityFailedRun struct {
	ID    int64
	JobID int64
	RanAt string
	Err   string
}

// RecentFailedRuns 取 id > since 的失败执行（按 id 升序，便于游标前进）
func (d *DB) RecentFailedRuns(ctx context.Context, orgID, userID int64, since int64, limit int) ([]ActivityFailedRun, error) {
	if limit <= 0 || limit > 200 {
		limit = 20
	}
	rows, err := d.conn.QueryContext(ctx,
		`SELECT r.id, r.job_id, COALESCE(r.ran_at,''), COALESCE(r.err_msg,'')
		 FROM job_runs r
		 JOIN jobs j ON j.id = r.job_id
		 WHERE j.org_id = ? AND COALESCE(j.user_id,0) = ? AND r.status LIKE 'error%' AND r.id > ?
		 ORDER BY r.id ASC LIMIT ?`, orgID, userID, since, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]ActivityFailedRun, 0, limit)
	for rows.Next() {
		var r ActivityFailedRun
		if err := rows.Scan(&r.ID, &r.JobID, &r.RanAt, &r.Err); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// CountOverdueTasks 统计截止日早于 today 且未完成的任务数
func (d *DB) CountOverdueTasks(ctx context.Context, orgID, userID int64, today string) (int, error) {
	var n int
	err := d.conn.QueryRowContext(ctx,
		`SELECT count(*) FROM tasks
		 WHERE org_id = ? AND user_id = ?
		   AND status NOT IN ('done','cancelled')
		   AND due <> '' AND due < ?`, orgID, userID, today).Scan(&n)
	return n, err
}

// ActivityMessage 提问动静摘要
type ActivityMessage struct {
	SessionTitle string
	Content      string
	UpdatedAt    string
}

// RecentUserMessagesOf 取某个用户在 since 之后提出的问题（只看 role=user）
func (d *DB) RecentUserMessagesOf(ctx context.Context, orgID, userID int64, since string, limit int) ([]ActivityMessage, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := d.conn.QueryContext(ctx,
		`SELECT COALESCE(s.title,''), m.content, COALESCE(m.updated_at,'')
		 FROM ai_session_messages m
		 LEFT JOIN ai_sessions s ON s.id = m.session_id
		 WHERE m.org_id = ? AND m.user_id = ? AND m.role = 'user'
		   AND m.updated_at >= ? AND length(trim(m.content)) > 0
		 ORDER BY m.updated_at DESC, m.id DESC
		 LIMIT ?`, orgID, userID, since, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]ActivityMessage, 0, limit)
	for rows.Next() {
		var m ActivityMessage
		if err := rows.Scan(&m.SessionTitle, &m.Content, &m.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// ActivityAudit 一条审计动静（只取摘要列，detail 由调用方按需截断）
type ActivityAudit struct {
	TS          string
	Action      string
	Category    string
	TargetType  string
	TargetLabel string
	Status      string
	Detail      string
}

// RecentAuditOf 取某用户 since 之后的审计记录（写请求 / 工具调用 / 任务执行）
func (d *DB) RecentAuditOf(ctx context.Context, orgID, userID int64, since string, limit int) ([]ActivityAudit, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := d.conn.QueryContext(ctx,
		`SELECT COALESCE(ts,''), action, COALESCE(category,''), COALESCE(target_type,''),
		        COALESCE(target_label,''), COALESCE(status,''), COALESCE(detail,'')
		 FROM audit_logs
		 WHERE org_id = ? AND user_id = ? AND ts >= ?
		 ORDER BY id DESC
		 LIMIT ?`, orgID, userID, since, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]ActivityAudit, 0, limit)
	for rows.Next() {
		var a ActivityAudit
		if err := rows.Scan(&a.TS, &a.Action, &a.Category, &a.TargetType,
			&a.TargetLabel, &a.Status, &a.Detail); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// RecentInboxOf 取某用户最近的站内信（含是否已读）
func (d *DB) RecentInboxOf(ctx context.Context, userID int64, since string, limit int) ([]InboxMessage, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := d.conn.QueryContext(ctx,
		`SELECT id, org_id, user_id, source, source_id, subject, body, link, read_at, created_at
		 FROM inbox_messages
		 WHERE user_id = ? AND created_at >= ?
		 ORDER BY id DESC
		 LIMIT ?`, userID, since, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]InboxMessage, 0, limit)
	for rows.Next() {
		var m InboxMessage
		if err := rows.Scan(&m.ID, &m.OrgID, &m.UserID, &m.Source, &m.SourceID,
			&m.Subject, &m.Body, &m.Link, &m.ReadAt, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
