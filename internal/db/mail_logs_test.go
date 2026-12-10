package db

// 邮件记录：写入 → 列表（无正文、带预览）→ 详情（全文/抄送）→ 过滤与隔离 → 清理。

import (
	"context"
	"strings"
	"testing"
)

func TestMailLogsCRUD(t *testing.T) {
	d := newTestDB(t)
	d.conn.SetMaxOpenConns(1)
	ctx := context.Background()

	id, err := d.InsertMailLog(ctx, MailLog{
		OrgID: 1, UserID: 7, Source: "task.reminder", To: "a@ex.com",
		CC: []string{"b@ex.com", "c@ex.com"}, Subject: "任务提醒：写周报",
		Body: strings.Repeat("正文", 50), Status: "queued",
		RelatedType: "task", RelatedID: "t1", RelatedLabel: "写周报",
	})
	if err != nil {
		t.Fatal(err)
	}
	if id <= 0 {
		t.Fatalf("id = %d", id)
	}
	if err := d.UpdateMailLogStatus(ctx, id, "sent", "", "2026-12-09 10:00:00"); err != nil {
		t.Fatal(err)
	}

	// 列表：不带正文，预览非空
	list, total, err := d.ListMailLogs(ctx, 1, 7, false, MailLogFilter{}, 50, 0)
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(list) != 1 {
		t.Fatalf("list = %d / total %d", len(list), total)
	}
	if list[0].Body != "" || list[0].BodyPreview == "" {
		t.Fatalf("list should carry preview only: body=%q preview=%q", list[0].Body, list[0].BodyPreview)
	}
	if list[0].Status != "sent" || list[0].SentAt == "" {
		t.Fatalf("status not updated: %+v", list[0])
	}

	// 详情：正文全文 + 抄送地址
	m, ok, err := d.GetMailLog(ctx, 1, 7, false, id)
	if err != nil || !ok {
		t.Fatalf("get: ok=%v err=%v", ok, err)
	}
	if m.Body == "" || len(m.CC) != 2 || m.CC[0] != "b@ex.com" {
		t.Fatalf("detail = body %d bytes, cc %v", len(m.Body), m.CC)
	}

	// 过滤：source / status / 关键词（主题或收件人）
	if _, total, _ := d.ListMailLogs(ctx, 1, 7, false, MailLogFilter{Source: "job.run"}, 50, 0); total != 0 {
		t.Fatalf("source filter: total = %d", total)
	}
	if _, total, _ := d.ListMailLogs(ctx, 1, 7, false, MailLogFilter{Status: "sent"}, 50, 0); total != 1 {
		t.Fatalf("status filter: total = %d", total)
	}
	if _, total, _ := d.ListMailLogs(ctx, 1, 7, false, MailLogFilter{Query: "a@ex.com"}, 50, 0); total != 1 {
		t.Fatalf("query by to: total = %d", total)
	}
	if _, total, _ := d.ListMailLogs(ctx, 1, 7, false, MailLogFilter{Query: "不存在"}, 50, 0); total != 0 {
		t.Fatalf("query miss: total = %d", total)
	}

	// 隔离：他人不可见
	if _, total, _ := d.ListMailLogs(ctx, 1, 8, false, MailLogFilter{}, 50, 0); total != 0 {
		t.Fatalf("other user sees %d rows", total)
	}
	if _, ok, _ := d.GetMailLog(ctx, 1, 8, false, id); ok {
		t.Fatal("other user should not read the mail log")
	}
	// 组织管理员可看
	if _, total, _ := d.ListMailLogs(ctx, 1, 8, true, MailLogFilter{}, 50, 0); total != 1 {
		t.Fatalf("org manager total = %d", total)
	}
}

// 正文超长按 rune 边界截断（不切坏 UTF-8）。
func TestMailLogBodyTruncate(t *testing.T) {
	d := newTestDB(t)
	d.conn.SetMaxOpenConns(1)
	ctx := context.Background()

	body := strings.Repeat("中", MailLogBodyMax) // 3 字节/字，远超上限
	id, err := d.InsertMailLog(ctx, MailLog{
		OrgID: 1, UserID: 1, Source: "tool.send_email", To: "a@ex.com",
		Subject: "长正文", Body: body, Status: "sent",
	})
	if err != nil {
		t.Fatal(err)
	}
	m, ok, err := d.GetMailLog(ctx, 1, 1, false, id)
	if err != nil || !ok {
		t.Fatalf("get: ok=%v err=%v", ok, err)
	}
	if !strings.HasSuffix(m.Body, "…（截断）") {
		t.Fatalf("body not truncated, len=%d", len(m.Body))
	}
	if !strings.HasPrefix(m.Body, "中") {
		t.Fatal("body should keep the rune boundary")
	}
}

func TestPurgeMailLogs(t *testing.T) {
	d := newTestDB(t)
	d.conn.SetMaxOpenConns(1)
	ctx := context.Background()

	if _, err := d.InsertMailLog(ctx, MailLog{TS: "2020-01-01 00:00:00", OrgID: 1, UserID: 1, Source: "task.due", To: "a@ex.com", Subject: "old", Status: "sent"}); err != nil {
		t.Fatal(err)
	}
	if _, err := d.InsertMailLog(ctx, MailLog{TS: "2026-01-01 00:00:00", OrgID: 1, UserID: 1, Source: "task.due", To: "a@ex.com", Subject: "new", Status: "sent"}); err != nil {
		t.Fatal(err)
	}
	n, err := d.PurgeMailLogs(ctx, "2023-01-01 00:00:00")
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("purged %d, want 1", n)
	}
	if _, total, _ := d.ListMailLogs(ctx, 1, 1, false, MailLogFilter{}, 50, 0); total != 1 {
		t.Fatalf("left %d rows, want 1", total)
	}
}
