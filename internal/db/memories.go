package db

// 长期记忆（memories）：管家与对话共用的一套。
//
// 只存「结论性事实」，不存过程：一条一句话，能被检索、能被注入、能被人工删改。
// 去重靠 content_hash（同一个人重复记同一件事只留一条，刷新 kind/tags/时间）。
// 检索用 LIKE 而不是 FTS：中文两字查询在 trigram 下命中不了，而这表规模是
// 「几十到几千条」，全表扫完全够用。

import (
	"context"
	"crypto/sha1"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

// Memory 一条长期记忆
type Memory struct {
	ID        int64    `json:"id"`
	Kind      string   `json:"kind"`
	Content   string   `json:"content"`
	Tags      []string `json:"tags,omitempty"`
	Source    string   `json:"source,omitempty"`
	SourceRef string   `json:"sourceRef,omitempty"`
	Pinned    bool     `json:"pinned"`
	Hits      int      `json:"hits,omitempty"`
	CreatedAt string   `json:"createdAt,omitempty"`
	UpdatedAt string   `json:"updatedAt,omitempty"`
}

const memoryMaxContent = 2000

// memoryHash 去重指纹：只看规范化后的正文（同一句话不该存两遍）
func memoryHash(content string) string {
	sum := sha1.Sum([]byte(strings.Join(strings.Fields(content), " ")))
	return hex.EncodeToString(sum[:])
}

func normalizeMemoryKind(kind string) string {
	switch k := strings.ToLower(strings.TrimSpace(kind)); k {
	case "preference", "decision", "todo", "fact":
		return k
	default:
		return "fact"
	}
}

// AddMemory 写一条记忆；同一句话已存在时刷新 kind/tags/source，返回原 id。
func (d *DB) AddMemory(ctx context.Context, orgID, userID int64, m Memory) (int64, error) {
	content := strings.TrimSpace(m.Content)
	if content == "" {
		return 0, sql.ErrNoRows
	}
	if r := []rune(content); len(r) > memoryMaxContent {
		content = string(r[:memoryMaxContent])
	}
	hash := memoryHash(content)
	tags := encodeTaskTags(m.Tags)

	pinned := 0
	if m.Pinned {
		pinned = 1
	}
	res, err := d.conn.ExecContext(ctx,
		`INSERT INTO memories (org_id, user_id, kind, content, tags, source, source_ref, pinned, content_hash)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(org_id, user_id, content_hash) DO UPDATE SET
		   kind = excluded.kind,
		   tags = excluded.tags,
		   source = excluded.source,
		   source_ref = excluded.source_ref,
		   pinned = CASE WHEN memories.pinned = 1 OR excluded.pinned = 1 THEN 1 ELSE 0 END,
		   updated_at = datetime('now')`,
		orgID, userID, normalizeMemoryKind(m.Kind), content, tags,
		strings.TrimSpace(m.Source), strings.TrimSpace(m.SourceRef), pinned, hash)
	if err != nil {
		return 0, err
	}
	if id, lerr := res.LastInsertId(); lerr == nil && id > 0 {
		return id, nil
	}
	var id int64
	err = d.conn.QueryRowContext(ctx,
		`SELECT id FROM memories WHERE org_id = ? AND user_id = ? AND content_hash = ?`,
		orgID, userID, hash).Scan(&id)
	return id, err
}

// AddMemoryIfAbsent 仅在内容不存在时新建记忆：冲突时不修改既有行（source/tags/kind/pinned 保持），
// 返回已有 id 与 inserted=false。用于桌宠整理器/自动抽取的来源隔离写入。
func (d *DB) AddMemoryIfAbsent(ctx context.Context, orgID, userID int64, m Memory) (int64, bool, error) {
	content := strings.TrimSpace(m.Content)
	if content == "" {
		return 0, false, sql.ErrNoRows
	}
	if r := []rune(content); len(r) > memoryMaxContent {
		content = string(r[:memoryMaxContent])
	}
	hash := memoryHash(content)
	pinned := 0
	if m.Pinned {
		pinned = 1
	}
	res, err := d.conn.ExecContext(ctx,
		`INSERT INTO memories (org_id, user_id, kind, content, tags, source, source_ref, pinned, content_hash)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(org_id, user_id, content_hash) DO NOTHING`,
		orgID, userID, normalizeMemoryKind(m.Kind), content, encodeTaskTags(m.Tags),
		strings.TrimSpace(m.Source), strings.TrimSpace(m.SourceRef), pinned, hash)
	if err != nil {
		return 0, false, err
	}
	if n, _ := res.RowsAffected(); n > 0 {
		if id, lerr := res.LastInsertId(); lerr == nil && id > 0 {
			return id, true, nil
		}
	}
	var id int64
	if err := d.conn.QueryRowContext(ctx,
		`SELECT id FROM memories WHERE org_id = ? AND user_id = ? AND content_hash = ?`,
		orgID, userID, hash).Scan(&id); err != nil {
		return 0, false, err
	}
	return id, false, nil
}

// MemoryPatch 记忆局部更新：nil 字段表示保持原值
type MemoryPatch struct {
	Content *string
	Kind    *string
	Tags    *[]string
	Pinned  *bool
}

// ErrMemoryDuplicate 改后的正文与另一条记忆完全相同；ID 是那条记忆的 id
type ErrMemoryDuplicate struct{ ID int64 }

func (e ErrMemoryDuplicate) Error() string {
	return fmt.Sprintf("another memory already has the same content (id=%d)", e.ID)
}

// UpdateMemory 局部更新一条记忆；不存在时返回 sql.ErrNoRows。
// 改正文会重算 content_hash：撞上另一条的同一句话时报 ErrMemoryDuplicate，
// 由调用方决定是合并（forget 掉一条）还是改写措辞——不在这里静默删数据。
func (d *DB) UpdateMemory(ctx context.Context, orgID, userID, id int64, patch MemoryPatch) (Memory, error) {
	sets := make([]string, 0, 5)
	args := make([]any, 0, 8)
	if patch.Content != nil {
		content := strings.TrimSpace(*patch.Content)
		if content == "" {
			return Memory{}, sql.ErrNoRows
		}
		if r := []rune(content); len(r) > memoryMaxContent {
			content = string(r[:memoryMaxContent])
		}
		hash := memoryHash(content)
		var other int64
		err := d.conn.QueryRowContext(ctx,
			`SELECT id FROM memories WHERE org_id = ? AND user_id = ? AND content_hash = ? AND id <> ?`,
			orgID, userID, hash, id).Scan(&other)
		switch {
		case err == nil:
			return Memory{}, ErrMemoryDuplicate{ID: other}
		case !errors.Is(err, sql.ErrNoRows):
			return Memory{}, err
		}
		sets = append(sets, "content = ?", "content_hash = ?")
		args = append(args, content, hash)
	}
	if patch.Kind != nil {
		sets = append(sets, "kind = ?")
		args = append(args, normalizeMemoryKind(*patch.Kind))
	}
	if patch.Tags != nil {
		sets = append(sets, "tags = ?")
		args = append(args, encodeTaskTags(*patch.Tags))
	}
	if patch.Pinned != nil {
		pinned := 0
		if *patch.Pinned {
			pinned = 1
		}
		sets = append(sets, "pinned = ?")
		args = append(args, pinned)
	}
	if len(sets) == 0 {
		return d.GetMemory(ctx, orgID, userID, id)
	}
	sets = append(sets, "updated_at = datetime('now')")
	args = append(args, id, orgID, userID)
	res, err := d.conn.ExecContext(ctx,
		`UPDATE memories SET `+strings.Join(sets, ", ")+` WHERE id = ? AND org_id = ? AND user_id = ?`, args...)
	if err != nil {
		return Memory{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return Memory{}, sql.ErrNoRows
	}
	return d.GetMemory(ctx, orgID, userID, id)
}

// GetMemory 按 id 取一条（只能取自己的）
func (d *DB) GetMemory(ctx context.Context, orgID, userID, id int64) (Memory, error) {
	row := d.conn.QueryRowContext(ctx,
		`SELECT id, kind, content, tags, source, source_ref, pinned, hits, created_at, updated_at
		 FROM memories WHERE id = ? AND org_id = ? AND user_id = ?`, id, orgID, userID)
	return scanMemoryRow(row)
}

// SearchMemories 检索记忆：pinned 恒在结果里（不参与关键词裁剪）且排最前，其余按更新时间倒序；
// query 为空等价于「最近记忆」。
func (d *DB) SearchMemories(ctx context.Context, orgID, userID int64, query string, limit int) ([]Memory, error) {
	if limit <= 0 || limit > 50 {
		limit = 8
	}
	q := strings.TrimSpace(query)
	base := `SELECT id, kind, content, tags, source, source_ref, pinned, hits, created_at, updated_at
		 FROM memories WHERE org_id = ? AND user_id = ?`

	var (
		rows *sql.Rows
		err  error
	)
	if q == "" {
		rows, err = d.conn.QueryContext(ctx,
			base+` ORDER BY pinned DESC, updated_at DESC LIMIT ?`, orgID, userID, limit)
	} else {
		// pinned 不参与关键词裁剪：它是「每轮都要带上」的那几条，不能因为 query 不沾边就漏
		like := "%" + escapeLike(q) + "%"
		rows, err = d.conn.QueryContext(ctx,
			base+` AND (pinned = 1 OR content LIKE ? ESCAPE '\' OR tags LIKE ? ESCAPE '\')
			 ORDER BY pinned DESC, updated_at DESC LIMIT ?`, orgID, userID, like, like, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Memory, 0, limit)
	for rows.Next() {
		m, serr := scanMemoryRow(rows)
		if serr != nil {
			return nil, serr
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// ListMemories 分页列出（管理/预览用）
func (d *DB) ListMemories(ctx context.Context, orgID, userID int64, limit, offset int) ([]Memory, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	rows, err := d.conn.QueryContext(ctx,
		`SELECT id, kind, content, tags, source, source_ref, pinned, hits, created_at, updated_at
		 FROM memories WHERE org_id = ? AND user_id = ?
		 ORDER BY pinned DESC, updated_at DESC LIMIT ? OFFSET ?`, orgID, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Memory, 0, limit)
	for rows.Next() {
		m, serr := scanMemoryRow(rows)
		if serr != nil {
			return nil, serr
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// rowScanner 让 *sql.Row 与 *sql.Rows 共用同一段 Scan 逻辑
type rowScanner interface {
	Scan(dest ...any) error
}

func scanMemoryRow(rows rowScanner) (Memory, error) {
	var m Memory
	var tags string
	var pinned int
	if err := rows.Scan(&m.ID, &m.Kind, &m.Content, &tags, &m.Source, &m.SourceRef,
		&pinned, &m.Hits, &m.CreatedAt, &m.UpdatedAt); err != nil {
		return m, err
	}
	m.Tags = decodeTaskTags(tags)
	m.Pinned = pinned == 1
	return m, nil
}

// DeleteMemory 按 id 删一条；返回是否真的删掉（不属于该用户时 false）
func (d *DB) DeleteMemory(ctx context.Context, orgID, userID, id int64) (bool, error) {
	res, err := d.conn.ExecContext(ctx,
		`DELETE FROM memories WHERE id = ? AND org_id = ? AND user_id = ?`, id, orgID, userID)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// TouchMemories 召回计数（以后做衰减用，不影响正确性）
func (d *DB) TouchMemories(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	args := make([]any, 0, len(ids))
	for _, id := range ids {
		args = append(args, id)
	}
	_, err := d.conn.ExecContext(ctx,
		`UPDATE memories SET hits = hits + 1 WHERE id IN (`+placeholders+`)`, args...)
	return err
}

// CountMemories 总数（管理页与配额判断用）
func (d *DB) CountMemories(ctx context.Context, orgID, userID int64) (int, error) {
	var n int
	err := d.conn.QueryRowContext(ctx,
		`SELECT count(*) FROM memories WHERE org_id = ? AND user_id = ?`, orgID, userID).Scan(&n)
	return n, err
}

// escapeLike 转义 LIKE 通配符，避免用户输入里的 % 与 _ 变成通配
func escapeLike(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, "%", `\%`)
	s = strings.ReplaceAll(s, "_", `\_`)
	return s
}
