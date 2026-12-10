package server

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/yiiewang/workbench/internal/db"
)

// 订阅解析：只认白名单，写错的名字被丢掉
func TestJobSubscribe(t *testing.T) {
	if got := jobSubscribe(nil); got != nil {
		t.Fatalf("nil = %v", got)
	}
	raw := json.RawMessage(`{"subscribe":["job.failed","task.overdue","wat",""]}`)
	got := jobSubscribe(raw)
	if len(got) != 2 || got[0] != eventJobFailed || got[1] != eventTaskOverdue {
		t.Fatalf("subscribe = %v", got)
	}
}

// 游标编解码：保留其它 meta 键之外只覆盖 cursor
func TestEventCursor(t *testing.T) {
	cur := cursorFromMeta(`{"cursor":{"job.failed":"12","task.overdue":"2026-12-08"}}`)
	if cur[eventJobFailed] != "12" || cur[eventTaskOverdue] != "2026-12-08" {
		t.Fatalf("cursor = %v", cur)
	}
	cur[eventJobFailed] = "13"
	back := cursorFromMeta(cur.encode())
	if back[eventJobFailed] != "13" {
		t.Fatalf("roundtrip = %v", back)
	}
	if len(cursorFromMeta("not json")) != 0 {
		t.Fatal("broken meta must yield empty cursor")
	}
}

// 事件：任务失败命中一次，推进游标后不再命中；逾期按天去重
func TestDispatchJobEventsCheck(t *testing.T) {
	srv, d := newAIJobSaveTestServer(t)
	ctx := context.Background()
	orgID, err := d.EnsureOrg(ctx, "acme")
	if err != nil {
		t.Fatal(err)
	}
	userID, err := d.UpsertUser(ctx, orgID, "alice", "hash", db.RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}

	observerID, err := d.CreateAIJobWithSpec(ctx, orgID, userID, db.AIJobSpec{
		Name: "运维观察", TargetType: "pipeline",
		TargetJSON:  `{"type":"pipeline","definition":{"steps":[]}}`,
		ContextJSON: `{"subscribe":["job.failed","task.overdue"]}`,
	})
	if err != nil {
		t.Fatal(err)
	}
	otherID, err := d.CreateAIJobWithSpec(ctx, orgID, userID, db.AIJobSpec{
		Name: "会失败的活", TargetType: "pipeline",
		TargetJSON: `{"type":"pipeline","definition":{"steps":[]}}`,
	})
	if err != nil {
		t.Fatal(err)
	}
	observer, err := d.GetAIJobAny(ctx, observerID)
	if err != nil || observer == nil {
		t.Fatalf("observer: %v %v", observer, err)
	}

	// 没有失败前不命中
	if hit, _, _ := srv.checkEvent(ctx, *observer, eventJobFailed); hit {
		t.Fatal("no failed run yet")
	}

	runID, err := d.InsertAIJobRun(ctx, otherID, db.AIJobRun{Status: "error: boom"})
	if err != nil {
		t.Fatal(err)
	}
	hit, token, detail := srv.checkEvent(ctx, *observer, eventJobFailed)
	if !hit || token == "" || detail == "" {
		t.Fatalf("expected hit, got %v %q %q", hit, token, detail)
	}
	if token != itoa(runID) {
		t.Fatalf("token = %q, want %d", token, runID)
	}

	// 推进游标后不再命中同一事件
	srv.advanceCursor(ctx, *observer, eventJobFailed, token)
	if hit, _, _ := srv.checkEvent(ctx, *observer, eventJobFailed); hit {
		t.Fatal("cursor must suppress the same event")
	}

	// 逾期：有任务则命中，当天写游标后不再命中
	if _, err := d.AddTask(ctx, orgID, userID, db.TaskItem{
		ID: "t-overdue", Title: "早就该做的事", Status: "todo", Due: "2020-01-01",
	}); err != nil {
		t.Fatal(err)
	}
	hit, token, _ = srv.checkEvent(ctx, *observer, eventTaskOverdue)
	if !hit || token != time.Now().Format("2006-01-02") {
		t.Fatalf("overdue hit=%v token=%q", hit, token)
	}
	srv.advanceCursor(ctx, *observer, eventTaskOverdue, token)
	if hit, _, _ := srv.checkEvent(ctx, *observer, eventTaskOverdue); hit {
		t.Fatal("overdue must fire at most once per day")
	}
}

func itoa(v int64) string {
	if v == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
	}
	return string(b[i:])
}
