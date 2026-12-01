package db

import (
	"testing"
	"time"
)

// 多重提醒（迁移 000009）：字段往返 + 自定义提醒命中时刻计算。
func TestTasks_RemindersRoundTrip(t *testing.T) {
	t.Parallel()
	d := newTestDB(t)
	orgID, err := d.EnsureOrg(ctx(), "org-rem")
	if err != nil {
		t.Fatal(err)
	}
	userID, err := d.UpsertUser(ctx(), orgID, "bob", "h", RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := d.AddTask(ctx(), orgID, userID, TaskItem{
		ID: "r1", Title: "rem", Status: "todo", Scheduled: "2026-12-01", Due: "2026-12-01",
		Reminders: []int{0, 15, 1440},
	}); err != nil {
		t.Fatal(err)
	}
	got, ok, err := d.GetTaskByID(ctx(), orgID, userID, "r1")
	if err != nil || !ok {
		t.Fatalf("get: ok=%v err=%v", ok, err)
	}
	if len(got.Reminders) != 3 || got.Reminders[0] != 0 || got.Reminders[1] != 15 || got.Reminders[2] != 1440 {
		t.Fatalf("reminders = %v", got.Reminders)
	}

	// 清空 → nil（omitempty 不下发）
	got.Reminders = nil
	if _, err := d.UpdateTask(ctx(), orgID, userID, got); err != nil {
		t.Fatal(err)
	}
	again, _, err := d.GetTaskByID(ctx(), orgID, userID, "r1")
	if err != nil {
		t.Fatal(err)
	}
	if again.Reminders != nil {
		t.Fatalf("cleared reminders = %v, want nil", again.Reminders)
	}
}

// 自定义提醒：base = scheduled + scheduled_time（无时刻按 09:00），命中判断精确到分钟。
func TestScanCustomReminders(t *testing.T) {
	t.Parallel()
	d := newTestDB(t)
	orgID, err := d.EnsureOrg(ctx(), "org-rem2")
	if err != nil {
		t.Fatal(err)
	}
	userID, err := d.UpsertUser(ctx(), orgID, "carol", "h", RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}

	loc := time.Local
	day := "2026-12-02"
	// 带时刻：10:00 开始，提醒 准时 + 提前 15 分钟
	if _, err := d.AddTask(ctx(), orgID, userID, TaskItem{
		ID: "t-timed", Title: "timed", Status: "todo",
		Scheduled: day, Due: day, ScheduledTime: "10:00",
		Reminders: []int{0, 15},
	}); err != nil {
		t.Fatal(err)
	}
	// 全天（无时刻）：按 09:00 基准，只设准时
	if _, err := d.AddTask(ctx(), orgID, userID, TaskItem{
		ID: "t-allday", Title: "allday", Status: "todo",
		Scheduled: day, Due: day,
		Reminders: []int{0},
	}); err != nil {
		t.Fatal(err)
	}
	// 已完成任务不提醒
	if _, err := d.AddTask(ctx(), orgID, userID, TaskItem{
		ID: "t-done", Title: "done", Status: "done",
		Scheduled: day, Due: day, ScheduledTime: "10:00",
		Reminders: []int{0},
	}); err != nil {
		t.Fatal(err)
	}

	at := func(hhmm string) []CustomReminderRow {
		t.Helper()
		now, err := time.ParseInLocation("2006-01-02 15:04", day+" "+hhmm, loc)
		if err != nil {
			t.Fatal(err)
		}
		rows, err := d.ScanCustomReminders(ctx(), now)
		if err != nil {
			t.Fatal(err)
		}
		return rows
	}

	// 09:45 → timed 任务的「提前 15 分钟」命中
	rows := at("09:45")
	if len(rows) != 1 || string(rows[0].Task.ID) != "t-timed" || rows[0].Offset != 15 {
		t.Fatalf("09:45 rows = %+v", rows)
	}
	// 09:00 → 全天任务准点命中
	rows = at("09:00")
	if len(rows) != 1 || string(rows[0].Task.ID) != "t-allday" || rows[0].Offset != 0 {
		t.Fatalf("09:00 rows = %+v", rows)
	}
	// 10:00 → timed 准点命中（已完成/未命中不出现）
	rows = at("10:00")
	if len(rows) != 1 || string(rows[0].Task.ID) != "t-timed" || rows[0].Offset != 0 {
		t.Fatalf("10:00 rows = %+v", rows)
	}
	// 09:44 → 无命中
	if rows = at("09:44"); len(rows) != 0 {
		t.Fatalf("09:44 rows = %+v, want empty", rows)
	}
}
