package db

import "testing"

// 任务抄送往返：Add → Get 读回一致；Update 清空后为 nil（omitempty 不下发）
func TestTaskCCRoundTrip(t *testing.T) {
	d := newTestDB(t)
	ctx := ctx()
	orgID, _ := d.EnsureOrg(ctx, "acme")
	uid, err := d.CreateUser(ctx, orgID, "alice", "", "alice@example.com", "h", RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}

	task := TaskItem{
		ID: FlexString("t1"), Title: "带抄送", Status: "todo", Priority: "medium",
		Scheduled: "2026-12-09", Due: "2026-12-09", CC: []int64{2, 3},
	}
	if _, err := d.AddTask(ctx, orgID, uid, task); err != nil {
		t.Fatal(err)
	}
	got, exists, err := d.GetTaskByID(ctx, orgID, uid, "t1")
	if err != nil || !exists {
		t.Fatalf("get: %v %v", exists, err)
	}
	if len(got.CC) != 2 || got.CC[0] != 2 || got.CC[1] != 3 {
		t.Fatalf("cc = %v", got.CC)
	}

	// 清空抄送 → 读回 nil
	got.CC = nil
	if _, err := d.UpdateTask(ctx, orgID, uid, got); err != nil {
		t.Fatal(err)
	}
	got2, _, err := d.GetTaskByID(ctx, orgID, uid, "t1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got2.CC) != 0 {
		t.Fatalf("cc after clear = %v", got2.CC)
	}
}
