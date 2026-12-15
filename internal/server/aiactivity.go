package server

// query_activity：agent 唯一的感知原语。
//
// 设计约束（见 docs/09-agent-capability-design.md）：
//   · 一个聚合只读工具，scope 枚举 six，不拆成六个工具（模型在近似工具间选错率高）
//   · 只回摘要行，不回正文；整体截断到 8KB，需要细节时让模型再用 read_file 去看
//   · 只查当前用户自己的数据，不跨用户、不跨 org
//   · 永不写库，因此不需要 allowWrite（定时任务里把它加进 tools 白名单即可）

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/kataras/iris/v12"
	"github.com/yiiewang/workbench/internal/procdata"
)

const (
	activityDefaultLimit = 20
	activityMaxLimit     = 50
	activityMaxBytes     = 8 * 1024
	// activityMaxScan 文件遍历上限：只为取"最近改动"，扫太多没意义
	activityMaxScan = 20000
)

// activityScopes 可选 scope（排序稳定，作为 schema 枚举）
var activityScopes = []string{"audit", "chats", "files", "inbox", "jobs", "tasks"}

// activityIgnoreDirs 依赖/构建目录整棵跳过（与 RAG 索引同口径）
var activityIgnoreDirs = map[string]bool{
	"node_modules": true, "__pycache__": true, "vendor": true, "target": true,
	"build": true, "dist": true, "preview": true,
}

// activityTool query_activity 定义：只读、无需审批
func activityTool() aiTool {
	return aiTool{
		Name: "query_activity",
		Desc: "查看你最近的动静，用于「没人指定任务时自己判断该做什么」。scope 选一类：" +
			"files（文件改动，按修改时间倒序；/workbench 过程数据载荷不计入，只留 memory.md）、tasks（任务状态变化）、jobs（定时任务与最近执行）、" +
			"chats（你最近提的问题）、inbox（最近站内信与是否已读）、audit（最近的写操作 / 工具调用 / 任务执行记录）。" +
			"只返回摘要（一行一条），要细节再用 read_file / list_tasks 去看",
		Params: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"scope": map[string]any{
					"type":        "string",
					"enum":        activityScopes,
					"description": "要看哪一类动静",
				},
				"since": map[string]any{
					"type":        "string",
					"description": "时间窗，如 24h / 3d / 7d，默认 7d，最长 30d",
				},
				"limit": map[string]any{
					"type":        "integer",
					"description": "最多返回几条，默认 20，上限 50",
				},
			},
			"required": []string{"scope"},
		},
		Exec: execQueryActivity,
	}
}

// execQueryActivity 按 scope 分派；未知 scope 直接报错（枚举外的输入不静默兜底）
func execQueryActivity(s *Server, ctx iris.Context, args map[string]any) any {
	if s.db == nil {
		return map[string]any{"error": "db unavailable"}
	}
	scope, _ := args["scope"].(string)
	scope = strings.TrimSpace(scope)
	if !containsString(activityScopes, scope) {
		return map[string]any{"error": "不支持的 scope " + strconv.Quote(scope) + "（可选 files/tasks/jobs/chats/inbox）"}
	}
	since, ok := parseActivitySince(argStringOf(args, "since"))
	if !ok {
		return map[string]any{"error": "since 格式不对（用 24h / 3d / 7d，最长 30d）"}
	}
	limit := argInt(args, "limit")
	if limit <= 0 {
		limit = activityDefaultLimit
	}
	if limit > activityMaxLimit {
		limit = activityMaxLimit
	}
	sinceText := since.Format("2006-01-02 15:04:05")

	rctx := toolRunContext(ctx)
	orgID, userID := currentOrgID(ctx), currentUserID(ctx)

	var (
		items []string
		err   error
	)
	switch scope {
	case "files":
		root := s.userRoot(ctx)
		if root == "" {
			return map[string]any{"error": "无法定位用户文件根目录"}
		}
		items, err = recentFiles(root, since, limit)
	case "tasks":
		items, err = s.activityTasks(rctx, orgID, userID, sinceText, limit)
	case "jobs":
		items, err = s.activityJobs(rctx, orgID, userID, sinceText, limit)
	case "chats":
		items, err = s.activityChats(rctx, orgID, userID, sinceText, limit)
	case "inbox":
		items, err = s.activityInbox(rctx, userID, sinceText, limit)
	case "audit":
		items, err = s.activityAudit(rctx, orgID, userID, sinceText, limit)
	}
	if err != nil {
		return map[string]any{"error": err.Error()}
	}

	items, truncated := clipActivityItems(items, activityMaxBytes)
	return map[string]any{
		"scope":     scope,
		"since":     sinceText,
		"count":     len(items),
		"truncated": truncated,
		"items":     items,
	}
}

// parseActivitySince 解析 24h / 3d / 7d；上限 30 天，避免一次翻太久
func parseActivitySince(raw string) (time.Time, bool) {
	raw = strings.TrimSpace(strings.ToLower(raw))
	if raw == "" {
		return time.Now().AddDate(0, 0, -7), true
	}
	if len(raw) < 2 {
		return time.Time{}, false
	}
	n, err := strconv.Atoi(raw[:len(raw)-1])
	if err != nil || n <= 0 {
		return time.Time{}, false
	}
	switch raw[len(raw)-1] {
	case 'h':
		if n > 24*30 {
			n = 24 * 30
		}
		return time.Now().Add(-time.Duration(n) * time.Hour), true
	case 'd':
		if n > 30 {
			n = 30
		}
		return time.Now().AddDate(0, 0, -n), true
	}
	return time.Time{}, false
}

// argStringOf 读字符串参数（空值返回空串，不 panic）
func argStringOf(args map[string]any, key string) string {
	v, _ := args[key].(string)
	return v
}

// recentFiles 遍历用户根目录，按 mtime 倒序取最近改动。
// 不跟随符号链接（WalkDir 默认），隐藏目录与依赖/构建目录整棵跳过。
func recentFiles(root string, since time.Time, limit int) ([]string, error) {
	type entry struct {
		rel  string
		mod  time.Time
		size int64
	}
	out := make([]entry, 0, limit*4)
	scanned := 0

	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // 单个目录读失败不中断
		}
		if d.IsDir() {
			name := d.Name()
			if p != root && (strings.HasPrefix(name, ".") || activityIgnoreDirs[name]) {
				return fs.SkipDir
			}
			return nil
		}
		scanned++
		if scanned > activityMaxScan {
			return fs.SkipAll
		}
		if strings.HasPrefix(d.Name(), ".") || !d.Type().IsRegular() {
			return nil
		}
		info, ierr := d.Info()
		if ierr != nil || info.ModTime().Before(since) {
			return nil
		}
		rel, rerr := filepath.Rel(root, p)
		if rerr != nil {
			return nil
		}
		relPath := "/" + filepath.ToSlash(rel)
		// 过程数据载荷（/workbench/... 与 /runs/_pipeline/...）不算"我的文件改动"，
		// 只保留 memory.md——与 RAG 索引同一套口径
		if !procdata.IndexableRel(relPath) {
			return nil
		}
		out = append(out, entry{rel: relPath, mod: info.ModTime(), size: info.Size()})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("遍历文件失败：%w", err)
	}

	sort.Slice(out, func(i, j int) bool { return out[i].mod.After(out[j].mod) })
	if len(out) > limit {
		out = out[:limit]
	}
	items := make([]string, 0, len(out))
	for _, e := range out {
		items = append(items, fmt.Sprintf("%s · %s · %s", e.rel, e.mod.Format("01-02 15:04"), humanSize(e.size)))
	}
	return items, nil
}

// humanSize 1.2KB / 940B
func humanSize(n int64) string {
	if n < 1024 {
		return fmt.Sprintf("%dB", n)
	}
	if n < 1024*1024 {
		return fmt.Sprintf("%.1fKB", float64(n)/1024)
	}
	return fmt.Sprintf("%.1fMB", float64(n)/(1024*1024))
}

// activityTasks 任务状态变化
func (s *Server) activityTasks(ctx context.Context, orgID, userID int64, since string, limit int) ([]string, error) {
	tasks, err := s.db.RecentTasks(ctx, orgID, userID, since, limit)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(tasks))
	for _, t := range tasks {
		var b strings.Builder
		fmt.Fprintf(&b, "[%s] %s", t.Status, t.Title)
		if t.Due != "" {
			fmt.Fprintf(&b, " · 截止 %s", t.Due)
		}
		if t.PostponedCount > 0 {
			fmt.Fprintf(&b, " · 延期 %d 次", t.PostponedCount)
		}
		fmt.Fprintf(&b, " · 更新 %s", shortTime(t.UpdatedAt))
		out = append(out, b.String())
	}
	return out, nil
}

// activityJobs 定时任务与最近一次执行（失败优先展示原因由 last_status 自带）
func (s *Server) activityJobs(ctx context.Context, orgID, userID int64, since string, limit int) ([]string, error) {
	jobs, err := s.db.ListAIJobs(ctx, orgID, userID)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(jobs))
	for _, j := range jobs {
		if j.LastRunAt != "" && j.LastRunAt < since && !j.Enabled {
			continue
		}
		var b strings.Builder
		b.WriteString(j.Name)
		if j.CronExpr != "" {
			fmt.Fprintf(&b, " · cron %s", j.CronExpr)
		} else {
			b.WriteString(" · 无定时")
		}
		if j.LastRunAt != "" {
			fmt.Fprintf(&b, " · 上次 %s %s", shortTime(j.LastRunAt), statusWord(j.LastStatus))
		} else {
			b.WriteString(" · 未执行过")
		}
		out = append(out, b.String())
		if len(out) >= limit {
			break
		}
	}
	return out, nil
}

// activityChats 最近提的问题
// activityChats 最近的提问：会话正文在文件里，所以先按 updated_at 收窄会话，再读文件里的 user 消息。
func (s *Server) activityChats(ctx context.Context, orgID, userID int64, since string, limit int) ([]string, error) {
	msgs, err := s.db.RecentUserMessagesOf(ctx, orgID, userID, since, limit)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(msgs))
	for _, m := range msgs {
		content := oneLineMax(m.Content, 80)
		if m.SessionTitle != "" {
			out = append(out, fmt.Sprintf("[%s] %s · %s", oneLineMax(m.SessionTitle, 20), content, shortTime(m.UpdatedAt)))
		} else {
			out = append(out, fmt.Sprintf("%s · %s", content, shortTime(m.UpdatedAt)))
		}
	}
	return out, nil
}

// activityInbox 最近站内信与是否已读（未读往往意味着"人还没看到"）
func (s *Server) activityInbox(ctx context.Context, userID int64, since string, limit int) ([]string, error) {
	msgs, err := s.db.RecentInboxOf(ctx, userID, since, limit)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(msgs))
	for _, m := range msgs {
		state := "已读"
		if m.ReadAt == "" {
			state = "未读"
		}
		out = append(out, fmt.Sprintf("%s · %s · %s", shortTime(m.CreatedAt), oneLineMax(m.Subject, 40), state))
	}
	return out, nil
}

// activityAudit 最近的写操作 / 工具调用 / 任务执行。
// 只给 action + 目标 + 状态 + detail 的键名摘要：审计落的是字段名，不含原文。
func (s *Server) activityAudit(ctx context.Context, orgID, userID int64, since string, limit int) ([]string, error) {
	rows, err := s.db.RecentAuditOf(ctx, orgID, userID, since, limit)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(rows))
	for _, a := range rows {
		var b strings.Builder
		fmt.Fprintf(&b, "%s · %s", shortTime(a.TS), a.Action)
		if a.TargetLabel != "" {
			fmt.Fprintf(&b, " · %s", oneLineMax(a.TargetLabel, 30))
		}
		if a.Status != "" {
			fmt.Fprintf(&b, " · %s", oneLineMax(a.Status, 24))
		}
		if summ := auditDetailSummary(a.Detail); summ != "" {
			fmt.Fprintf(&b, " · %s", summ)
		}
		out = append(out, b.String())
	}
	return out, nil
}

// auditDetailSummary 从 detail JSON 里挑出最有信息量的一两个键（字段名 + 大小 / 错误）
func auditDetailSummary(detail string) string {
	if strings.TrimSpace(detail) == "" {
		return ""
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(detail), &m); err != nil {
		return ""
	}
	parts := make([]string, 0, 2)
	if errMsg, _ := m["error"].(string); errMsg != "" {
		parts = append(parts, "error: "+oneLineMax(errMsg, 60))
	}
	if args, ok := m["args"].([]any); ok && len(args) > 0 {
		names := make([]string, 0, len(args))
		for _, a := range args {
			if s, _ := a.(string); s != "" {
				names = append(names, s)
			}
		}
		if len(names) > 0 {
			parts = append(parts, "args: "+strings.Join(names, ","))
		}
	}
	if p, _ := m["path"].(string); p != "" {
		parts = append(parts, "path: "+oneLineMax(p, 50))
	}
	return strings.Join(parts, " / ")
}

// clipActivityItems 按字节预算截断（一行一条，超了就少给几条并标记）
func clipActivityItems(items []string, budget int) ([]string, bool) {
	used := 0
	for i, it := range items {
		used += len(it) + 8
		if used > budget {
			return items[:i], true
		}
	}
	return items, false
}

// statusWord 把 job_runs.status 压成短词
func statusWord(status string) string {
	switch {
	case status == "":
		return "—"
	case status == "ok":
		return "ok"
	case strings.HasPrefix(status, "error"):
		return "失败"
	case status == "running":
		return "运行中"
	}
	return status
}

// shortTime 2026-12-07 16:30:00 → 12-07 16:30
func shortTime(s string) string {
	if len(s) >= 16 {
		return s[5:16]
	}
	return s
}

// oneLineMax 压成一行并截断（保留 rune 边界）
func oneLineMax(s string, max int) string {
	s = strings.Join(strings.Fields(strings.ReplaceAll(s, "\n", " ")), " ")
	r := []rune(s)
	if len(r) > max {
		return string(r[:max]) + "…"
	}
	return s
}
