package db

import (
	"strconv"
	"testing"
)

// 重复规则（迁移 000011）：写入/读出往返；非法频率被丢弃（不落库、不下发）。
func TestTasks_RepeatRoundTrip(t *testing.T) {
	t.Parallel()
	d := newTestDB(t)
	orgID, err := d.EnsureOrg(ctx(), "org-rep")
	if err != nil {
		t.Fatal(err)
	}
	userID, err := d.UpsertUser(ctx(), orgID, "dave", "h", RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := d.AddTask(ctx(), orgID, userID, TaskItem{
		ID: "p1", Title: "weekly", Status: "todo", Scheduled: "2026-12-01", Due: "2026-12-01",
		Repeat: &RepeatRule{Freq: "weekly", Interval: 2, Until: "2027-03-01"},
	}); err != nil {
		t.Fatal(err)
	}
	got, ok, err := d.GetTaskByID(ctx(), orgID, userID, "p1")
	if err != nil || !ok {
		t.Fatalf("get: ok=%v err=%v", ok, err)
	}
	if got.Repeat == nil || got.Repeat.Freq != "weekly" || got.Repeat.Interval != 2 || got.Repeat.Until != "2027-03-01" {
		t.Fatalf("repeat = %+v", got.Repeat)
	}

	// interval 缺省归一为 1
	if _, err := d.AddTask(ctx(), orgID, userID, TaskItem{
		ID: "p2", Title: "daily", Status: "todo", Scheduled: "2026-12-01", Due: "2026-12-01",
		Repeat: &RepeatRule{Freq: "daily"},
	}); err != nil {
		t.Fatal(err)
	}
	p2, _, err := d.GetTaskByID(ctx(), orgID, userID, "p2")
	if err != nil {
		t.Fatal(err)
	}
	if p2.Repeat == nil || p2.Repeat.Interval != 1 {
		t.Fatalf("default interval = %+v", p2.Repeat)
	}

	// 非法频率：不落库（解码为 nil）
	if _, err := d.UpdateTask(ctx(), orgID, userID, TaskItem{
		ID: "p1", Title: "weekly", Status: "todo", Scheduled: "2026-12-01", Due: "2026-12-01",
		Repeat: &RepeatRule{Freq: "hourly"},
	}); err != nil {
		t.Fatal(err)
	}
	p1, _, err := d.GetTaskByID(ctx(), orgID, userID, "p1")
	if err != nil {
		t.Fatal(err)
	}
	if p1.Repeat != nil {
		t.Fatalf("invalid freq persisted: %+v", p1.Repeat)
	}

	// 列表 JSON 接口带规则
	if _, err := d.UpdateTask(ctx(), orgID, userID, TaskItem{
		ID: "p2", Title: "daily", Status: "todo", Scheduled: "2026-12-01", Due: "2026-12-01",
		Repeat: &RepeatRule{Freq: "weekdays"},
	}); err != nil {
		t.Fatal(err)
	}
	payload, err := d.GetTasksJSONByOwner(ctx(), orgID, userID)
	if err != nil {
		t.Fatal(err)
	}
	orgs := payload["orgs"].(map[string]map[string]interface{})
	userData := orgs[strconvInt(orgID)][strconvInt(userID)].(map[string]interface{})
	found := false
	for _, it := range userData["tasks"].([]TaskItem) {
		if string(it.ID) == "p2" {
			found = true
			if it.Repeat == nil || it.Repeat.Freq != "weekdays" {
				t.Fatalf("json repeat = %+v", it.Repeat)
			}
		}
	}
	if !found {
		t.Fatal("p2 missing from payload")
	}
}

func strconvInt(v int64) string {
	return strconv.FormatInt(v, 10)
}
