package server

import (
	"context"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yiiewang/workbench/internal/config"
	"github.com/yiiewang/workbench/internal/db"
	"github.com/yiiewang/workbench/internal/schedule"
)

// notify_user 走 sendEmail：写站内信 + notify.inbox，邮件审计由 sendEmail 统一记 notify.email
// （detail 带 source=notify_user，收件人为本人邮箱），事件携带 To 供订阅者使用。
func TestNotifyUserSendsViaSendEmail(t *testing.T) {
	d, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	cfg := config.DefaultConfig()
	cfg.Server.StaticDir = t.TempDir()
	srv, err := New(d, cfg, []byte("test-secret-key"), filepath.Join(t.TempDir(), "access.log"))
	if err != nil {
		t.Fatalf("new server: %v", err)
	}

	tok := createUser(t, d, []byte("test-secret-key"), "acme", "alice", "pw123456")
	orgID, uid, _, _, _, err := d.FindUserByName(context.Background(), "acme", "alice")
	if err != nil || tok == "" {
		t.Fatalf("find user: %v", err)
	}
	if err := d.UpdateUserEmailByID(context.Background(), uid, "alice@x.dev"); err != nil {
		t.Fatalf("set email: %v", err)
	}

	events := make(chan schedule.UserNotifyEvent, 1)
	srv.bus.Subscribe(schedule.TopicUserNotify, func(_ context.Context, evt schedule.Event) {
		if ev, ok := evt.Payload.(schedule.UserNotifyEvent); ok {
			events <- ev
		}
	})

	rec := httptest.NewRecorder()
	ctx := srv.app.ContextPool.Acquire(rec, httptest.NewRequest("POST", "/", nil))
	defer srv.app.ContextPool.Release(ctx)
	ctx.Values().Set("userID", uid)
	ctx.Values().Set("orgID", orgID)

	res := execNotifyUser(srv, ctx, map[string]any{"subject": "提醒", "body": "买牛奶"})
	raw, _ := res.(map[string]any)
	if raw["ok"] != true || raw["channels"] != "inbox,email" || raw["to"] != "alice@x.dev" {
		t.Fatalf("unexpected result: %#v", res)
	}

	select {
	case ev := <-events:
		if ev.To != "alice@x.dev" || ev.Subject != "提醒" || ev.UserID != uid {
			t.Fatalf("event mismatch: %#v", ev)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("user.notify event not published")
	}

	logs, err := d.ListAuditLogs(context.Background(), orgID, uid, false, "", "", "", 20)
	if err != nil {
		t.Fatalf("list audit: %v", err)
	}
	var inbox, email *db.AuditLog
	for i := range logs {
		switch logs[i].Action {
		case "notify.inbox":
			inbox = &logs[i]
		case "notify.email":
			email = &logs[i]
		}
	}
	if inbox == nil || inbox.Channels != "inbox" {
		t.Fatalf("notify.inbox audit missing: %#v", logs)
	}
	if email == nil {
		t.Fatalf("notify.email audit missing: %#v", logs)
	}
	for _, want := range []string{`"source":"notify_user"`, `"to":"alice@x.dev"`} {
		if !strings.Contains(email.Detail, want) {
			t.Fatalf("notify.email detail missing %s: %s", want, email.Detail)
		}
	}
}

// 用户未配置邮箱且未指定收件人：notify_user 只写站内信，不产生 notify.email。
func TestNotifyUserWithoutEmailSkipsMail(t *testing.T) {
	d, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	cfg := config.DefaultConfig()
	cfg.Server.StaticDir = t.TempDir()
	srv, err := New(d, cfg, []byte("test-secret-key"), filepath.Join(t.TempDir(), "access.log"))
	if err != nil {
		t.Fatalf("new server: %v", err)
	}

	createUser(t, d, []byte("test-secret-key"), "acme", "bob", "pw123456")
	orgID, uid, _, _, _, err := d.FindUserByName(context.Background(), "acme", "bob")
	if err != nil {
		t.Fatalf("find user: %v", err)
	}

	rec := httptest.NewRecorder()
	ctx := srv.app.ContextPool.Acquire(rec, httptest.NewRequest("POST", "/", nil))
	defer srv.app.ContextPool.Release(ctx)
	ctx.Values().Set("userID", uid)
	ctx.Values().Set("orgID", orgID)

	res, _ := execNotifyUser(srv, ctx, map[string]any{"subject": "提醒", "body": "买牛奶"}).(map[string]any)
	if res["ok"] != true || res["channels"] != "inbox" {
		t.Fatalf("unexpected result: %#v", res)
	}

	logs, err := d.ListAuditLogs(context.Background(), orgID, uid, false, "", "", "", 20)
	if err != nil {
		t.Fatalf("list audit: %v", err)
	}
	for _, l := range logs {
		if l.Action == "notify.email" {
			t.Fatalf("notify.email should be skipped without email: %#v", l)
		}
	}
}
