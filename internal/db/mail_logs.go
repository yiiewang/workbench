package db

// 邮件记录：每次真实投递落一行（queued → sent/failed）。
// 与 audit_logs 分开：这里要存正文、收件人/抄送与投递结果；
// 审计只记「发生了发信」与字段名，不落原文（见 000027 迁移注释）。

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"time"
	"unicode/utf8"
)

// MailLogBodyMax 单封邮件正文存库上限（与工具侧 64KB 一致，超长按 rune 边界截断）
const MailLogBodyMax = 64 * 1024

// MailLogPreviewLen 列表里的正文预览长度（rune）
const MailLogPreviewLen = 200

// MailLog 一封邮件的记录。Source 取值：
// task.due（到期提醒）/ task.reminder（时刻提醒，含 custom/repeat）/ job.run（定时任务结果）/
// tool.send_email（AI 发信）/ tool.notify_user（AI 通知）。
type MailLog struct {
	ID       int64  `json:"id"`
	TS       string `json:"ts"`
	OrgID    int64  `json:"orgId"`
	UserID   int64  `json:"userId"`
	UserName string `json:"userName,omitempty"`
	Source   string `json:"source"`
	To       string `json:"to"`
	// CC 抄送地址（已解析成邮箱，不是 user id）
	CC      []string `json:"cc,omitempty"`
	Subject string   `json:"subject"`
	// Body 正文：列表查询置空，详情返回全文
	Body string `json:"body,omitempty"`
	// BodyPreview 列表用预览（200 rune）
	BodyPreview  string `json:"bodyPreview,omitempty"`
	Status       string `json:"status"`
	Error        string `json:"error,omitempty"`
	SentAt       string `json:"sentAt,omitempty"`
	RelatedType  string `json:"relatedType,omitempty"`
	RelatedID    string `json:"relatedId,omitempty"`
	RelatedLabel string `json:"relatedLabel,omitempty"`
}

// MailLogFilter 列表筛选；零值 = 不过滤。
type MailLogFilter struct {
	Source string
	Status string
	// Query 同时匹配主题与收件人（不区分大小写）
	Query string
	// From / To 时间范围：允许 "YYYY-MM-DD" 或完整时间
	From string
	To   string
}

// encodeMailCC 序列化抄送地址数组（空 = '[]'）。
func encodeMailCC(addrs []string) string {
	if len(addrs) == 0 {
		return "[]"
	}
	b, err := json.Marshal(addrs)
	if err != nil {
		return "[]"
	}
	return string(b)
}

// decodeMailCC 反序列化抄送地址；空/非法一律返回 nil。
func decodeMailCC(s string) []string {
	if s == "" || s == "[]" || s == "null" {
		return nil
	}
	var out []string
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return nil
	}
	return out
}

// truncateMailBody 按 rune 边界截断正文，避免切坏 UTF-8。
func truncateMailBody(s string) string {
	if len(s) <= MailLogBodyMax {
		return s
	}
	cut := MailLogBodyMax
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + "…（截断）"
}

// mailBodyPreview 列表预览：压平空白后取前 MailLogPreviewLen 个 rune。
func mailBodyPreview(body string) string {
	r := []rune(strings.TrimSpace(body))
	if len(r) <= MailLogPreviewLen {
		return string(r)
	}
	return string(r[:MailLogPreviewLen]) + "…"
}

// InsertMailLog 写一条邮件记录，返回 id（调用方据此回写投递结果）。
func (d *DB) InsertMailLog(ctx context.Context, m MailLog) (int64, error) {
	if m.TS == "" {
		m.TS = time.Now().Format("2006-01-02 15:04:05")
	}
	res, err := d.conn.ExecContext(ctx,
		`INSERT INTO mail_logs (ts, org_id, user_id, source, to_addr, cc_addrs, subject, body, status, error, sent_at, related_type, related_id, related_label)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		m.TS, m.OrgID, m.UserID, m.Source, m.To, encodeMailCC(m.CC), m.Subject,
		truncateMailBody(m.Body), m.Status, m.Error, m.SentAt,
		m.RelatedType, m.RelatedID, m.RelatedLabel)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// UpdateMailLogStatus 回写投递结果：status=sent 时带 sentAt，failed 时带 errMsg。
func (d *DB) UpdateMailLogStatus(ctx context.Context, id int64, status, errMsg, sentAt string) error {
	_, err := d.conn.ExecContext(ctx,
		`UPDATE mail_logs SET status = ?, error = ?, sent_at = ? WHERE id = ?`,
		status, errMsg, sentAt, id)
	return err
}

// mailLogWhere 列表与计数共用同一套过滤条件。
func mailLogWhere(orgID, userID int64, includeOrg bool, f MailLogFilter) (string, []any) {
	where := ` WHERE m.org_id = ?`
	args := []any{orgID}
	if !includeOrg {
		where += ` AND m.user_id = ?`
		args = append(args, userID)
	}
	if f.Source != "" {
		where += ` AND m.source = ?`
		args = append(args, f.Source)
	}
	if f.Status != "" {
		where += ` AND m.status = ?`
		args = append(args, f.Status)
	}
	if q := strings.TrimSpace(f.Query); q != "" {
		like := "%" + q + "%"
		where += ` AND (m.subject LIKE ? OR m.to_addr LIKE ?)`
		args = append(args, like, like)
	}
	if from := strings.TrimSpace(f.From); from != "" {
		where += ` AND m.ts >= ?`
		args = append(args, from)
	}
	if to := strings.TrimSpace(f.To); to != "" {
		// 只给日期时按当天 23:59:59 收边界，避免把当天记录排除
		if len(to) == len("2006-01-02") {
			to += " 23:59:59"
		}
		where += ` AND m.ts <= ?`
		args = append(args, to)
	}
	return where, args
}

// ListMailLogs 邮件记录列表：按组织隔离；非组织管理员只看自己的。
// 不返回正文全文，只给 BodyPreview；total 为过滤后的总条数。
func (d *DB) ListMailLogs(ctx context.Context, orgID, userID int64, includeOrg bool, f MailLogFilter, limit, offset int) ([]MailLog, int, error) {
	if limit <= 0 || limit > 5000 { // 5000 上限留给 CSV 导出，列表 API 自己压到 200
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	where, args := mailLogWhere(orgID, userID, includeOrg, f)

	var total int
	if err := d.conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM mail_logs m`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	q := `SELECT m.id, m.ts, m.org_id, m.user_id, COALESCE(u.name,''), m.source, m.to_addr, m.cc_addrs,
	             m.subject, m.body, m.status, m.error, m.sent_at, m.related_type, m.related_id, m.related_label
	      FROM mail_logs m LEFT JOIN users u ON u.id = m.user_id` + where + `
	      ORDER BY m.id DESC LIMIT ? OFFSET ?`
	rows, err := d.conn.QueryContext(ctx, q, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	out := make([]MailLog, 0, limit)
	for rows.Next() {
		var m MailLog
		var ccJSON string
		if err := rows.Scan(&m.ID, &m.TS, &m.OrgID, &m.UserID, &m.UserName, &m.Source, &m.To,
			&ccJSON, &m.Subject, &m.Body, &m.Status, &m.Error, &m.SentAt,
			&m.RelatedType, &m.RelatedID, &m.RelatedLabel); err != nil {
			return nil, 0, err
		}
		m.CC = decodeMailCC(ccJSON)
		m.BodyPreview = mailBodyPreview(m.Body)
		m.Body = ""
		out = append(out, m)
	}
	return out, total, rows.Err()
}

// GetMailLog 单封邮件详情（含正文全文）；隔离规则同列表。
func (d *DB) GetMailLog(ctx context.Context, orgID, userID int64, includeOrg bool, id int64) (MailLog, bool, error) {
	where, args := mailLogWhere(orgID, userID, includeOrg, MailLogFilter{})
	q := `SELECT m.id, m.ts, m.org_id, m.user_id, COALESCE(u.name,''), m.source, m.to_addr, m.cc_addrs,
	             m.subject, m.body, m.status, m.error, m.sent_at, m.related_type, m.related_id, m.related_label
	      FROM mail_logs m LEFT JOIN users u ON u.id = m.user_id` + where + ` AND m.id = ?`
	args = append(args, id)

	var m MailLog
	var ccJSON string
	err := d.conn.QueryRowContext(ctx, q, args...).Scan(&m.ID, &m.TS, &m.OrgID, &m.UserID, &m.UserName,
		&m.Source, &m.To, &ccJSON, &m.Subject, &m.Body, &m.Status, &m.Error, &m.SentAt,
		&m.RelatedType, &m.RelatedID, &m.RelatedLabel)
	if err == sql.ErrNoRows {
		return MailLog{}, false, nil
	}
	if err != nil {
		return MailLog{}, false, err
	}
	m.CC = decodeMailCC(ccJSON)
	return m, true, nil
}

// PurgeMailLogs 清理 before（含）之前的邮件记录，返回删除行数（与审计同窗口）。
func (d *DB) PurgeMailLogs(ctx context.Context, before string) (int64, error) {
	if before == "" {
		return 0, nil
	}
	res, err := d.conn.ExecContext(ctx, `DELETE FROM mail_logs WHERE ts < ?`, before)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
