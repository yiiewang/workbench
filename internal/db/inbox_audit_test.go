package db

import (
	"strings"
	"testing"
)

// 站内信写入与按用户裁剪：只保留最近 inboxKeepPerUser 条，且不影响其他用户。
func TestInboxInsertAndTrim(t *testing.T) {
	d := newTestDB(t)
	d.conn.SetMaxOpenConns(1)
	if _, err := d.conn.Exec(`PRAGMA foreign_keys = OFF`); err != nil {
		t.Fatal(err)
	}
	ctx := ctx()

	// 另一个用户先写一条，裁剪不应波及
	if _, err := d.InsertInboxMessage(ctx, InboxMessage{UserID: 8, Subject: "other"}); err != nil {
		t.Fatalf("insert other: %v", err)
	}
	var lastID int64
	for i := 0; i < inboxKeepPerUser+3; i++ {
		id, err := d.InsertInboxMessage(ctx, InboxMessage{UserID: 7, Subject: "s", Body: "b"})
		if err != nil {
			t.Fatalf("insert %d: %v", i, err)
		}
		lastID = id
	}

	var n int
	if err := d.conn.QueryRow(`SELECT COUNT(*) FROM inbox_messages WHERE user_id = 7`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != inboxKeepPerUser {
		t.Fatalf("kept %d rows, want %d", n, inboxKeepPerUser)
	}
	var minID int64
	if err := d.conn.QueryRow(`SELECT MIN(id) FROM inbox_messages WHERE user_id = 7`).Scan(&minID); err != nil {
		t.Fatal(err)
	}
	if want := lastID - int64(inboxKeepPerUser) + 1; minID != want {
		t.Fatalf("min kept id = %d, want %d（应保留最近 %d 条）", minID, want, inboxKeepPerUser)
	}
	if err := d.conn.QueryRow(`SELECT COUNT(*) FROM inbox_messages WHERE user_id = 8`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("other user rows = %d, want 1（裁剪不能跨用户）", n)
	}
}

// 审计追加：字段落库、超长 detail 截断。
func TestInsertAuditLog(t *testing.T) {
	d := newTestDB(t)
	d.conn.SetMaxOpenConns(1)
	ctx := ctx()

	if err := d.InsertAuditLog(ctx, AuditLog{
		OrgID: 1, UserID: 2, Action: "job.run.finish", TargetType: "job", TargetID: "9",
		Trigger: "cron", Status: "ok", DurationMs: 1234, Channels: "inbox",
		Detail: strings.Repeat("x", auditDetailMax+100),
	}); err != nil {
		t.Fatalf("insert audit: %v", err)
	}
	var action, trigger, channels, detail string
	if err := d.conn.QueryRow(
		`SELECT action, trigger, channels, detail FROM audit_logs WHERE target_id = '9'`).
		Scan(&action, &trigger, &channels, &detail); err != nil {
		t.Fatal(err)
	}
	if action != "job.run.finish" || trigger != "cron" || channels != "inbox" {
		t.Fatalf("audit fields mismatch: %q %q %q", action, trigger, channels)
	}
	if len(detail) > auditDetailMax+len("…（截断）") || !strings.HasSuffix(detail, "…（截断）") {
		t.Fatalf("detail not truncated correctly: len=%d", len(detail))
	}
}
