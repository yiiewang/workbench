package server

// 站内信与审计查询（docs/08 P1）。
// 站内信按用户读写；审计只读、按组织隔离（非组织管理员只能看自己的记录）。

import (
	"encoding/csv"
	"strconv"
	"strings"
	"time"

	"github.com/kataras/iris/v12"
)

// handleInboxList GET /api/inbox?limit=&before=
// before 为上一页最后一条的 id（倒序翻页令牌），缺省取最新一页。
func (s *Server) handleInboxList(ctx iris.Context) {
	uid := currentUserID(ctx)
	before, _ := ctx.URLParamInt64("before")
	msgs, err := s.db.ListInboxMessages(ctx.Request().Context(), uid, queryLimit(ctx), before)
	if err != nil {
		serverError(ctx, "list inbox failed", err)
		return
	}
	unread, err := s.db.CountUnreadInbox(ctx.Request().Context(), uid)
	if err != nil {
		serverError(ctx, "count unread inbox failed", err)
		return
	}
	writeOK(ctx, map[string]any{"messages": msgs, "unread": unread})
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
