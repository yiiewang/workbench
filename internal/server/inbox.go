package server

// 站内信与审计查询（docs/08 P1）。
// 站内信按用户读写；审计只读、按组织隔离（非组织管理员只能看自己的记录）。

import (
	"context"
	"encoding/csv"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/kataras/iris/v12"
	"github.com/yiiewang/workbench/internal/db"
)

// handleInboxList GET /api/inbox?limit=&before=&f=
// before 为上一页最后一条的 id（倒序翻页令牌），缺省取最新一页。
// f 为筛选口径：缺省/空 = 未归档的全部；unread / failed / archived 单档。
func (s *Server) handleInboxList(ctx iris.Context) {
	uid := currentUserID(ctx)
	before, _ := ctx.URLParamInt64("before")
	filter := ctx.URLParam("f")
	switch filter {
	case db.InboxFilterUnread, db.InboxFilterFailed, db.InboxFilterArchived:
	default:
		filter = db.InboxFilterAll
	}
	msgs, err := s.db.ListInboxMessages(ctx.Request().Context(), uid, queryLimit(ctx), before, filter)
	if err != nil {
		serverError(ctx, "list inbox failed", err)
		return
	}
	stats, err := s.db.CountInboxStats(ctx.Request().Context(), uid)
	if err != nil {
		serverError(ctx, "count inbox failed", err)
		return
	}
	writeOK(ctx, map[string]any{"messages": msgs, "unread": stats.Unread, "counts": stats})
}

// handleInboxArchive POST /api/inbox/{id}/archive
// 语义：这条我处理完了，从默认列表收起（幂等，同时补已读）。
func (s *Server) handleInboxArchive(ctx iris.Context) {
	id, ok := pathID(ctx)
	if !ok {
		return
	}
	if err := s.db.ArchiveInboxMessage(ctx.Request().Context(), currentUserID(ctx), id); err != nil {
		serverError(ctx, "archive inbox failed", err)
		return
	}
	writeOK(ctx, map[string]any{"ok": true})
}

// handleInboxUnarchive POST /api/inbox/{id}/unarchive
// 反悔入口：归档过的消息放回收件箱，已读状态保持。
func (s *Server) handleInboxUnarchive(ctx iris.Context) {
	id, ok := pathID(ctx)
	if !ok {
		return
	}
	if err := s.db.UnarchiveInboxMessage(ctx.Request().Context(), currentUserID(ctx), id); err != nil {
		serverError(ctx, "unarchive inbox failed", err)
		return
	}
	writeOK(ctx, map[string]any{"ok": true})
}

// handleInboxRerun POST /api/inbox/{id}/rerun
// 就地重跑：消息里只存了 job_runs.id（source_id），先反查 job，再按「手动执行」跑一次。
// 新执行照常写自己的站内信与审计，旧消息保持原样——历史是记录，不是状态。
func (s *Server) handleInboxRerun(ctx iris.Context) {
	id, ok := pathID(ctx)
	if !ok {
		return
	}
	c := ctx.Request().Context()
	msg, found, err := s.db.GetInboxMessage(c, currentUserID(ctx), id)
	if err != nil {
		serverError(ctx, "get inbox failed", err)
		return
	}
	if !found {
		writeFailMsg(ctx, iris.StatusNotFound, CodeNotFound, "站内信不存在")
		return
	}
	if msg.Source != "job_run" || strings.TrimSpace(msg.SourceID) == "" {
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidParam, "这条消息没有可重跑的任务")
		return
	}
	runRowID, err := strconv.ParseInt(strings.TrimSpace(msg.SourceID), 10, 64)
	if err != nil || runRowID <= 0 {
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidParam, "执行记录 id 非法")
		return
	}
	jobID, hit, err := s.db.GetAIJobRunJobID(c, runRowID)
	if err != nil {
		serverError(ctx, "find job of run failed", err)
		return
	}
	if !hit {
		writeFailMsg(ctx, iris.StatusNotFound, CodeNotFound, "执行记录已不存在")
		return
	}
	orgID, userID := currentOrgID(ctx), currentUserID(ctx)
	// 与 POST /api/jobs/{id}/run 同一条路径：后台跑，RunJobNow 自带归属校验
	go func() {
		if err := s.RunJobNow(context.Background(), orgID, userID, jobID); err != nil {
			slog.Warn("rerun from inbox failed", "job", jobID, "err", err)
		}
	}()
	writeOK(ctx, map[string]any{"ok": true, "jobId": jobID})
}

// handleInboxRead POST /api/inbox/{id}/read
func (s *Server) handleInboxRead(ctx iris.Context) {
	id, ok := pathID(ctx)
	if !ok {
		return
	}
	if err := s.db.MarkInboxRead(ctx.Request().Context(), currentUserID(ctx), id); err != nil {
		serverError(ctx, "mark inbox read failed", err)
		return
	}
	writeOK(ctx, map[string]any{"ok": true})
}

// handleInboxReply POST /api/inbox/{id}/reply
// 语义：人从这条消息进了对话。写 replied_at（首次），返回预填文本。
func (s *Server) handleInboxReply(ctx iris.Context) {
	id, ok := pathID(ctx)
	if !ok {
		return
	}
	msg, found, err := s.db.MarkInboxReplied(ctx.Request().Context(), currentUserID(ctx), id)
	if err != nil {
		serverError(ctx, "mark inbox replied failed", err)
		return
	}
	if !found {
		writeFailMsg(ctx, iris.StatusNotFound, 404, "站内信不存在")
		return
	}
	writeOK(ctx, map[string]any{
		"id":      msg.ID,
		"subject": msg.Subject,
		"link":    msg.Link,
		"prefill": inboxReplyPrefill(msg.CreatedAt, msg.Subject),
	})
}

// inboxReplyPrefill 预填的第一行：让模型知道这句回复在接哪条消息。
func inboxReplyPrefill(createdAt, subject string) string {
	when := strings.TrimSpace(createdAt)
	if len(when) >= 16 {
		when = when[5:16] // 12-07 16:30
	}
	if when == "" {
		return "关于你上一条消息（" + subject + "）："
	}
	return "关于你 " + when + " 的那条消息（" + subject + "）："
}

// handleInboxReadAll POST /api/inbox/read-all
func (s *Server) handleInboxReadAll(ctx iris.Context) {
	if err := s.db.MarkAllInboxRead(ctx.Request().Context(), currentUserID(ctx)); err != nil {
		serverError(ctx, "mark all inbox read failed", err)
		return
	}
	writeOK(ctx, map[string]any{"ok": true})
}

// handleAuditList GET /api/audit?category=&target=&id=&limit=
// category 为分类（auth/user/file/task/share/ai/job/system），target 为 target_type，
// id 为 target_id；组织管理员可查全组织。
func (s *Server) handleAuditList(ctx iris.Context) {
	logs, err := s.db.ListAuditLogs(ctx.Request().Context(),
		currentOrgID(ctx), currentUserID(ctx), isOrgManager(ctx),
		ctx.URLParam("category"), ctx.URLParam("target"), ctx.URLParam("id"), queryLimit(ctx))
	if err != nil {
		serverError(ctx, "list audit logs failed", err)
		return
	}
	writeOK(ctx, map[string]any{"logs": logs})
}

// handleAuditExport GET /api/audit/export?category=&target=&id=&limit=
// CSV 导出：过滤与隔离规则同 /api/audit，默认最多 5000 行。
func (s *Server) handleAuditExport(ctx iris.Context) {
	limit := queryLimit(ctx)
	if limit <= 0 || limit > 5000 {
		limit = 5000
	}
	logs, err := s.db.ListAuditLogs(ctx.Request().Context(),
		currentOrgID(ctx), currentUserID(ctx), isOrgManager(ctx),
		ctx.URLParam("category"), ctx.URLParam("target"), ctx.URLParam("id"), limit)
	if err != nil {
		serverError(ctx, "export audit logs failed", err)
		return
	}
	var b strings.Builder
	b.WriteString("\uFEFF") // Excel 打开 UTF-8 CSV 需要 BOM
	w := csv.NewWriter(&b)
	_ = w.Write([]string{"ts", "org_id", "user_id", "user_name", "category", "action", "target_type", "target_id", "target_label", "trigger", "status", "duration_ms", "channels", "ip", "detail"})
	for _, l := range logs {
		_ = w.Write([]string{
			l.TS, strconv.FormatInt(l.OrgID, 10), strconv.FormatInt(l.UserID, 10), l.UserName,
			l.Category, l.Action, l.TargetType, l.TargetID, l.TargetLabel, l.Trigger, l.Status,
			strconv.FormatInt(l.DurationMs, 10), l.Channels, l.IP, l.Detail,
		})
	}
	w.Flush()
	filename := "audit-" + time.Now().Format("20060102-1504") + ".csv"
	ctx.Header("Content-Type", "text/csv; charset=utf-8")
	ctx.Header("Content-Disposition", `attachment; filename="`+filename+`"`)
	_, _ = ctx.WriteString(b.String())
}
