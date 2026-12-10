package server

// 邮件记录查询：/api/mail 列表、/api/mail/{id} 详情、/api/mail/export CSV。
// 数据由 notify.EmailNotifier 在投递前写入（mail_logs），隔离规则同审计：
// 组织管理员看全组织，普通成员只看自己的。

import (
	"encoding/csv"
	"strconv"
	"strings"
	"time"

	"github.com/kataras/iris/v12"
	"github.com/yiiewang/workbench/internal/db"
)

// mailFilterFromQuery 列表/导出的筛选条件（source/status/q/from/to）
func mailFilterFromQuery(ctx iris.Context) db.MailLogFilter {
	return db.MailLogFilter{
		Source: ctx.URLParam("source"),
		Status: ctx.URLParam("status"),
		Query:  ctx.URLParam("q"),
		From:   ctx.URLParam("from"),
		To:     ctx.URLParam("to"),
	}
}

// handleMailList GET /api/mail?source=&status=&q=&from=&to=&limit=&offset=
func (s *Server) handleMailList(ctx iris.Context) {
	limit := queryLimit(ctx)
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	offset, _ := strconv.Atoi(ctx.URLParam("offset"))
	if offset < 0 {
		offset = 0
	}
	mails, total, err := s.db.ListMailLogs(ctx.Request().Context(),
		currentOrgID(ctx), currentUserID(ctx), isOrgManager(ctx), mailFilterFromQuery(ctx), limit, offset)
	if err != nil {
		serverError(ctx, "list mail logs failed", err)
		return
	}
	writeOK(ctx, map[string]any{
		"mails": mails, "total": total, "returned": len(mails), "offset": offset,
		"hasMore": offset+len(mails) < total,
	})
}

// handleMailGet GET /api/mail/{id}：详情带正文全文与抄送地址
func (s *Server) handleMailGet(ctx iris.Context) {
	id, ok := pathID(ctx)
	if !ok {
		return
	}
	m, found, err := s.db.GetMailLog(ctx.Request().Context(),
		currentOrgID(ctx), currentUserID(ctx), isOrgManager(ctx), id)
	if err != nil {
		serverError(ctx, "get mail log failed", err)
		return
	}
	if !found {
		writeFail(ctx, iris.StatusNotFound, CodeNotFound)
		return
	}
	writeOK(ctx, map[string]any{"mail": m})
}

// handleMailExport GET /api/mail/export：筛选同列表，默认最多 5000 行
func (s *Server) handleMailExport(ctx iris.Context) {
	limit := queryLimit(ctx)
	if limit <= 0 || limit > 5000 {
		limit = 5000
	}
	mails, _, err := s.db.ListMailLogs(ctx.Request().Context(),
		currentOrgID(ctx), currentUserID(ctx), isOrgManager(ctx), mailFilterFromQuery(ctx), limit, 0)
	if err != nil {
		serverError(ctx, "export mail logs failed", err)
		return
	}
	var b strings.Builder
	b.WriteString("\uFEFF") // Excel 打开 UTF-8 CSV 需要 BOM
	w := csv.NewWriter(&b)
	_ = w.Write([]string{"ts", "source", "user_name", "to", "cc", "subject", "status", "error", "sent_at", "related_type", "related_id", "related_label", "body_preview"})
	for _, m := range mails {
		_ = w.Write([]string{
			m.TS, m.Source, m.UserName, m.To, strings.Join(m.CC, ";"), m.Subject,
			m.Status, m.Error, m.SentAt, m.RelatedType, m.RelatedID, m.RelatedLabel, m.BodyPreview,
		})
	}
	w.Flush()
	filename := "mail-" + time.Now().Format("20060102-1504") + ".csv"
	ctx.Header("Content-Type", "text/csv; charset=utf-8")
	ctx.Header("Content-Disposition", `attachment; filename="`+filename+`"`)
	_, _ = ctx.WriteString(b.String())
}
