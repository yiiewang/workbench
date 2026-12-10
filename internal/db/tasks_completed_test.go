package db

import (
	"context"
	"testing"
)

// 完成时间按状态跃迁维护：进入 done 记一次，重复保存不刷新，迁出清空
func TestTaskCompletedAt(t *testing.T) {
	d := newTestDB(t)
	ctx := context.Background()
	orgID, err := d.EnsureOrg(ctx, "acme")
	if err != nil {
		t.Fatal(err)
	}
	userID, err := d.UpsertUser(ctx, orgID, "alice", "hash", RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}

	// 未完成 → 空
	if _, err := d.AddTask(ctx, orgID, userID, TaskItem{ID: "t1", Title: "写周报", Status: "todo", Scheduled: "2026-12-08"}); err != nil {
		t.Fatal(err)
	}
	got, _, err := d.GetTaskByID(ctx, orgID, userID, "t1")
	if err != nil || got.CompletedAt != "" {
		t.Fatalf("todo task must have empty completed_at: %+v %v", got.CompletedAt, err)
	}

	// 标记完成 → 写入
	got.Status = "done"
	if _, err := d.UpdateTask(ctx, orgID, userID, got); err != nil {
		t.Fatal(err)
	}
	done, _, _ := d.GetTaskByID(ctx, orgID, userID, "t1")
	if done.CompletedAt == "" {
		t.Fatal("completing a task must stamp completed_at")
	}
	first := done.CompletedAt

	// 已完成任务再改标题：完成时间不能被刷新
	done.Title = "写周报（改标题）"
	if _, err := d.UpdateTask(ctx, orgID, userID, done); err != nil {
		t.Fatal(err)
	}
	again, _, _ := d.GetTaskByID(ctx, orgID, userID, "t1")
	if again.CompletedAt != first {
		t.Fatalf("completed_at must be stable: %q -> %q", first, again.CompletedAt)
	}

	// 迁出 done → 清空
	again.Status = "doing"
	if _, err := d.UpdateTask(ctx, orgID, userID, again); err != nil {
		t.Fatal(err)
	}
	reopened, _, _ := d.GetTaskByID(ctx, orgID, userID, "t1")
	if reopened.CompletedAt != "" {
		t.Fatalf("reopening must clear completed_at, got %q", reopened.CompletedAt)
	}

	// 建任务时直接完成 → 也要有时间
	if _, err := d.AddTask(ctx, orgID, userID, TaskItem{ID: "t2", Title: "一次性小事", Status: "done"}); err != nil {
		t.Fatal(err)
	}
	inst, _, _ := d.GetTaskByID(ctx, orgID, userID, "t2")
	if inst.CompletedAt == "" {
		t.Fatal("task created as done must carry completed_at")
	}
}
