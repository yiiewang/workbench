package db

// 站内信 + 审计日志：定时任务结果默认落到这里（邮件改为显式动作），设计见 docs/08。
// 两张表都按 org/user 隔离；审计只追加，站内信按用户裁剪。

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

// 保留策略（docs/10 §5.3 方案 C）：
//   - 未归档：每用户只留最近 inboxKeepPerUser 条，新消息挤掉最旧的
//   - 归档：代表「处理完了、以后还要回看」，不随新消息裁；只有归档量超过
//     inboxKeepArchived 这条兜底线时才裁最旧的归档件
// 因此单用户总量上限约 2200 条（200 未归档 + 2000 归档），不会无限增长。
const (
	inboxKeepPerUser  = 200
	inboxKeepArchived = 2000
)

// auditDetailMax 审计 detail 字段上限（与 job_runs 输出同级别的截断保护）
const auditDetailMax = 4096

// auditTargetLabelMax 目标名快照上限：会话标题常是整句，超长截断（列表更宽的是动作列）
const auditTargetLabelMax = 80

// inboxBodyMax 站内信正文上限（与工具结果 32KB 同量级，防单条撑爆页面/库）
const inboxBodyMax = 32 * 1024

// InboxMessage 站内信（source=job_run 时 source_id 为 job_runs.id）
type InboxMessage struct {
	ID        int64  `json:"id"`
	OrgID     int64  `json:"-"`
	UserID    int64  `json:"-"`
	Source    string `json:"source,omitempty"`
	SourceID  string `json:"sourceId,omitempty"`
	Subject   string `json:"subject"`
	Body      string `json:"body"`
	Link      string `json:"link,omitempty"`
	// Status 执行结果：ok / failed / skipped；空串 = 未知（历史行）
	Status string `json:"status,omitempty"`
	// Summary 一句话结论，列表与提示条只读它，不读正文
	Summary string `json:"summary,omitempty"`
	// EntityType / EntityID 证据指向（P3 只写 pipeline_run + pipeline_runs.id）
	EntityType string `json:"entityType,omitempty"`
	EntityID   string `json:"entityId,omitempty"`
	// Anchor 落地锚点（失败步骤 id），与 link 的 ?node= 一致
	Anchor    string `json:"anchor,omitempty"`
	ReadAt    string `json:"readAt,omitempty"`
	// ArchivedAt 显式「处理完毕」的时刻；与 ReadAt 正交（读了可以不归档，归档不回填已读）
	ArchivedAt string `json:"archivedAt,omitempty"`
	CreatedAt  string `json:"createdAt,omitempty"`
}

// InsertInboxMessage 写一条站内信，并把该用户的历史裁剪到最近 inboxKeepPerUser 条。
// 裁剪失败不影响写入结果。
func (d *DB) InsertInboxMessage(ctx context.Context, m InboxMessage) (int64, error) {
	if m.Source == "" {
		m.Source = "system"
	}
	if m.Subject == "" {
		m.Subject = "(无主题)"
	}
	if len(m.Body) > inboxBodyMax {
		m.Body = m.Body[:inboxBodyMax] + "\n…（截断）"
	}
	res, err := d.conn.ExecContext(ctx,
		`INSERT INTO inbox_messages
		     (org_id, user_id, source, source_id, subject, body, link,
		      status, summary, entity_type, entity_id, anchor)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		m.OrgID, m.UserID, m.Source, m.SourceID, m.Subject, m.Body, m.Link,
		m.Status, m.Summary, m.EntityType, m.EntityID, m.Anchor)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	// 未归档只留最近 inboxKeepPerUser 条（按 id 倒序）
	_, _ = d.conn.ExecContext(ctx,
		`DELETE FROM inbox_messages
		 WHERE user_id = ? AND archived_at = '' AND id NOT IN (
		     SELECT id FROM inbox_messages
		     WHERE user_id = ? AND archived_at = '' ORDER BY id DESC LIMIT ?
		 )`,
		m.UserID, m.UserID, inboxKeepPerUser)
	// 归档件不被未归档的新消息挤掉；只有归档量超过兜底上限才裁最旧的
	_, _ = d.conn.ExecContext(ctx,
		`DELETE FROM inbox_messages
		 WHERE user_id = ? AND archived_at <> '' AND id NOT IN (
		     SELECT id FROM inbox_messages
		     WHERE user_id = ? AND archived_at <> '' ORDER BY id DESC LIMIT ?
		 )`,
		m.UserID, m.UserID, inboxKeepArchived)
	return id, nil
}

// AuditLog 审计记录（只追加，不提供更新/删除接口）
type AuditLog struct {
	ID     int64  `json:"id"`
	TS     string `json:"ts,omitempty"`
	OrgID  int64  `json:"orgId,omitempty"`
	UserID int64  `json:"userId,omitempty"`
	// UserName 列表查询时 JOIN users 带出（前端表格展示用，user_id=0 时为空）
	UserName   string `json:"userName,omitempty"`
	Category   string `json:"category,omitempty"`
	Action     string `json:"action"`
	TargetType string `json:"targetType,omitempty"`
	TargetID   string `json:"targetId,omitempty"`
	// TargetLabel 目标当时的可读名快照（job 名 / 任务标题 / 会话标题 / 用户名），写入时定值；
	// 000013 之前的记录为空，展示层退回 target_type + target_id
	TargetLabel string `json:"targetLabel,omitempty"`
	Trigger     string `json:"trigger,omitempty"`
	Status      string `json:"status,omitempty"`
	DurationMs  int64  `json:"durationMs,omitempty"`
	Channels    string `json:"channels,omitempty"`
	IP          string `json:"ip,omitempty"`
	Detail      string `json:"detail,omitempty"`
}

// InsertAuditLog 追加一条审计记录；detail 超长截断。
func (d *DB) InsertAuditLog(ctx context.Context, a AuditLog) error {
	if a.TS == "" {
		a.TS = time.Now().Format("2006-01-02 15:04:05")
	}
	if len(a.Detail) > auditDetailMax {
		a.Detail = a.Detail[:auditDetailMax] + "…（截断）"
	}
	_, err := d.conn.ExecContext(ctx,
		`INSERT INTO audit_logs (ts, org_id, user_id, category, action, target_type, target_id, target_label, trigger, status, duration_ms, channels, ip, detail)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		a.TS, a.OrgID, a.UserID, a.Category, a.Action, a.TargetType, a.TargetID, a.TargetLabel,
		a.Trigger, a.Status, a.DurationMs, a.Channels, a.IP, a.Detail)
	return err
}

// AuditTargetLabel 取目标当前的可读名字，供写审计时快照进 target_label：
// job→jobs.name、task→tasks.title、ai（会话）→ai_sessions.title、user→users.name、
// pipeline_run→pipeline_runs.name。目标不存在、id 非数字或该类型没有名字时返回空串，
// 展示层据此退回 id（tool 这类目标的 id 本身就是名字，不查库）。
func (d *DB) AuditTargetLabel(ctx context.Context, targetType, targetID string) string {
	if targetID == "" {
		return ""
	}
	var q string
	switch targetType {
	case "job":
		q = `SELECT name FROM jobs WHERE id = ?`
	case "task":
		q = `SELECT title FROM tasks WHERE id = ?`
	case "ai":
		q = `SELECT title FROM ai_sessions WHERE id = ?`
	case "user":
		q = `SELECT name FROM users WHERE id = ?`
	case "pipeline_run":
		q = `SELECT name FROM pipeline_runs WHERE id = ?`
	default:
		return ""
	}
	var label string
	if err := d.conn.QueryRowContext(ctx, q, targetID).Scan(&label); err != nil {
		return ""
	}
	return truncateAuditLabel(label)
}

// truncateAuditLabel 去掉首尾空白并按字截断（会话标题可能整句）
func truncateAuditLabel(s string) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) <= auditTargetLabelMax {
		return s
	}
	return string([]rune(s)[:auditTargetLabelMax]) + "…"
}

// PurgeAuditLogs 清理 before（含）之前的审计记录，返回删除行数（保留策略）。
func (d *DB) PurgeAuditLogs(ctx context.Context, before string) (int64, error) {
	if before == "" {
		return 0, nil
	}
	res, err := d.conn.ExecContext(ctx, `DELETE FROM audit_logs WHERE ts < ?`, before)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// InboxFilter 收件箱列表筛选口径。
const (
	InboxFilterAll      = ""         // 默认：未归档的全部（已读未读都在）
	InboxFilterUnread   = "unread"   // 只看未读
	InboxFilterFailed   = "failed"   // 只看失败（按 status，不靠标题前缀猜）
	InboxFilterArchived = "archived" // 只看已归档
)

// ListInboxMessages 按用户倒序分页；beforeID>0 表示只取 id 更小的（翻页令牌）。
// filter 见 InboxFilter*：默认排除已归档，归档件单独用 InboxFilterArchived 取。
func (d *DB) ListInboxMessages(ctx context.Context, userID int64, limit int, beforeID int64, filter string) ([]InboxMessage, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	q := `SELECT id, org_id, user_id, source, source_id, subject, body, link,
	             status, summary, entity_type, entity_id, anchor,
	             read_at, archived_at, created_at
	      FROM inbox_messages WHERE user_id = ?`
	args := []any{userID}
	switch filter {
	case InboxFilterArchived:
		q += ` AND archived_at <> ''`
	case InboxFilterUnread:
		q += ` AND read_at = '' AND archived_at = ''`
	case InboxFilterFailed:
		q += ` AND status = 'failed' AND archived_at = ''`
	default:
		q += ` AND archived_at = ''`
	}
	if beforeID > 0 {
		q += ` AND id < ?`
		args = append(args, beforeID)
	}
	q += ` ORDER BY id DESC LIMIT ?`
	args = append(args, limit)
	rows, err := d.conn.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]InboxMessage, 0)
	for rows.Next() {
		var m InboxMessage
		if err := rows.Scan(&m.ID, &m.OrgID, &m.UserID, &m.Source, &m.SourceID,
			&m.Subject, &m.Body, &m.Link,
			&m.Status, &m.Summary, &m.EntityType, &m.EntityID, &m.Anchor,
			&m.ReadAt, &m.ArchivedAt, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// MarkInboxReplied 记录「用户从这条消息进了对话」的时刻；重复点击保留首次时间。
// 返回该条消息（用于前端预填引用），不存在或不属于该用户时 ok=false。
func (d *DB) MarkInboxReplied(ctx context.Context, userID, id int64) (InboxMessage, bool, error) {
	if _, err := d.conn.ExecContext(ctx,
		`UPDATE inbox_messages
		 SET replied_at = CASE WHEN replied_at = '' THEN datetime('now','localtime') ELSE replied_at END,
		     read_at    = CASE WHEN read_at    = '' THEN datetime('now','localtime') ELSE read_at    END
		 WHERE id = ? AND user_id = ?`, id, userID); err != nil {
		return InboxMessage{}, false, err
	}
	var m InboxMessage
	err := d.conn.QueryRowContext(ctx,
		`SELECT id, org_id, user_id, source, source_id, subject, body, link, read_at, archived_at, created_at
		 FROM inbox_messages WHERE id = ? AND user_id = ?`, id, userID).
		Scan(&m.ID, &m.OrgID, &m.UserID, &m.Source, &m.SourceID,
			&m.Subject, &m.Body, &m.Link, &m.ReadAt, &m.ArchivedAt, &m.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return InboxMessage{}, false, nil
		}
		return InboxMessage{}, false, err
	}
	return m, true, nil
}

// CountUnreadInbox 未读数（顶栏铃铛 badge）：已归档的不计入，归档即视为处理过
func (d *DB) CountUnreadInbox(ctx context.Context, userID int64) (int, error) {
	var n int
	err := d.conn.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM inbox_messages
		 WHERE user_id = ? AND read_at = '' AND archived_at = ''`, userID).Scan(&n)
	return n, err
}

// InboxStats 收件箱计数：各档条数，供侧栏筛选显示
type InboxStats struct {
	Unread   int `json:"unread"`
	Failed   int `json:"failed"`
	Archived int `json:"archived"`
	Total    int `json:"total"`
}

// CountInboxStats 一次扫描算出各档计数，避免前端为每个筛选各发一次请求
func (d *DB) CountInboxStats(ctx context.Context, userID int64) (InboxStats, error) {
	var st InboxStats
	err := d.conn.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(CASE WHEN read_at = '' AND archived_at = '' THEN 1 ELSE 0 END), 0),
		        COALESCE(SUM(CASE WHEN status = 'failed' AND archived_at = '' THEN 1 ELSE 0 END), 0),
		        COALESCE(SUM(CASE WHEN archived_at <> '' THEN 1 ELSE 0 END), 0),
		        COUNT(*)
		 FROM inbox_messages WHERE user_id = ?`, userID).
		Scan(&st.Unread, &st.Failed, &st.Archived, &st.Total)
	return st, err
}

// GetInboxMessage 取一条（只能取自己的）：归档 / 重跑等单条动作先校验归属。
func (d *DB) GetInboxMessage(ctx context.Context, userID, id int64) (InboxMessage, bool, error) {
	var m InboxMessage
	err := d.conn.QueryRowContext(ctx,
		`SELECT id, org_id, user_id, source, source_id, subject, body, link,
		        status, summary, entity_type, entity_id, anchor,
		        read_at, archived_at, created_at
		 FROM inbox_messages WHERE id = ? AND user_id = ?`, id, userID).
		Scan(&m.ID, &m.OrgID, &m.UserID, &m.Source, &m.SourceID,
			&m.Subject, &m.Body, &m.Link,
			&m.Status, &m.Summary, &m.EntityType, &m.EntityID, &m.Anchor,
			&m.ReadAt, &m.ArchivedAt, &m.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return InboxMessage{}, false, nil
		}
		return InboxMessage{}, false, err
	}
	return m, true, nil
}

// ArchiveInboxMessage 归档（幂等）：显式「处理完毕」。归档同时补已读，
// 否则归档一条未读消息后徽标还挂着数字，与实际列表对不上。
func (d *DB) ArchiveInboxMessage(ctx context.Context, userID, id int64) error {
	_, err := d.conn.ExecContext(ctx,
		`UPDATE inbox_messages
		 SET archived_at = CASE WHEN archived_at = '' THEN datetime('now','localtime') ELSE archived_at END,
		     read_at     = CASE WHEN read_at     = '' THEN datetime('now','localtime') ELSE read_at     END
		 WHERE id = ? AND user_id = ?`, id, userID)
	return err
}

// UnarchiveInboxMessage 取消归档：回到收件箱（已读状态保持）
func (d *DB) UnarchiveInboxMessage(ctx context.Context, userID, id int64) error {
	_, err := d.conn.ExecContext(ctx,
		`UPDATE inbox_messages SET archived_at = '' WHERE id = ? AND user_id = ?`, id, userID)
	return err
}

// MarkInboxRead 标记已读（幂等；只能标记自己的信）
func (d *DB) MarkInboxRead(ctx context.Context, userID, id int64) error {
	_, err := d.conn.ExecContext(ctx,
		`UPDATE inbox_messages SET read_at = datetime('now', 'localtime')
		 WHERE id = ? AND user_id = ? AND read_at = ''`, id, userID)
	return err
}

// MarkAllInboxRead 全部标记已读
func (d *DB) MarkAllInboxRead(ctx context.Context, userID int64) error {
	_, err := d.conn.ExecContext(ctx,
		`UPDATE inbox_messages SET read_at = datetime('now', 'localtime')
		 WHERE user_id = ? AND read_at = ''`, userID)
	return err
}

// ListAuditLogs 审计查询：按组织隔离；非组织管理员只能看自己的记录。
// category / targetType / targetID 为空表示不过滤。limit 上限 5000，供 CSV 导出一次取全。
func (d *DB) ListAuditLogs(ctx context.Context, orgID, userID int64, includeOrg bool, category, targetType, targetID string, limit int) ([]AuditLog, error) {
	if limit <= 0 || limit > 5000 {
		limit = 50
	}
	where := ` WHERE a.org_id = ?`
	args := []any{orgID}
	if !includeOrg {
		where += ` AND a.user_id = ?`
		args = append(args, userID)
	}
	if category != "" {
		where += ` AND a.category = ?`
		args = append(args, category)
	}
	if targetType != "" {
		where += ` AND a.target_type = ?`
		args = append(args, targetType)
	}
	if targetID != "" {
		where += ` AND a.target_id = ?`
		args = append(args, targetID)
	}
	args = append(args, limit)
	rows, err := d.conn.QueryContext(ctx,
		`SELECT a.id, a.ts, a.org_id, a.user_id, COALESCE(u.name,''), a.category, a.action,
		        a.target_type, a.target_id, a.target_label, a.trigger, a.status, a.duration_ms, a.channels, a.ip, a.detail
		 FROM audit_logs a LEFT JOIN users u ON u.id = a.user_id`+where+` ORDER BY a.id DESC LIMIT ?`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]AuditLog, 0)
	for rows.Next() {
		var a AuditLog
		if err := rows.Scan(&a.ID, &a.TS, &a.OrgID, &a.UserID, &a.UserName, &a.Category, &a.Action,
			&a.TargetType, &a.TargetID, &a.TargetLabel, &a.Trigger, &a.Status, &a.DurationMs, &a.Channels,
			&a.IP, &a.Detail); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
