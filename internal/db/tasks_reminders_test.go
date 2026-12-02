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

// 精确到点提醒（start/due）与自定义提醒互斥：配了 reminders 的任务只走自定义路径，
// 避免「准时」与 start 在同一分钟各发一封。
func TestScanTimeReminders_ExcludesCustomReminderTasks(t *testing.T) {
	t.Parallel()
	d := newTestDB(t)
	orgID, err := d.EnsureOrg(ctx(), "org-rem3")
	if err != nil {
		t.Fatal(err)
	}
	userID, err := d.UpsertUser(ctx(), orgID, "dave", "h", RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}
	day := "2026-12-03"
	tasks := []TaskItem{
		{ID: "plain-start", Title: "plain", Status: "todo", Scheduled: day, Due: day, ScheduledTime: "10:00"},
		{ID: "custom-start", Title: "custom", Status: "todo", Scheduled: day, Due: day, ScheduledTime: "10:00", Reminders: []int{0}},
		{ID: "plain-due", Title: "due", Status: "todo", Due: day, DueTime: "18:00"},
		{ID: "custom-due", Title: "due custom", Status: "todo", Due: day, DueTime: "18:00", Reminders: []int{15}},
	}
	for _, it := range tasks {
		if _, err := d.AddTask(ctx(), orgID, userID, it); err != nil {
			t.Fatal(err)
		}
	}

	ids := func(hhmm string) []string {
		t.Helper()
		rows, err := d.ScanTimeReminders(ctx(), day, hhmm)
		if err != nil {
			t.Fatal(err)
		}
		out := make([]string, 0, len(rows))
		for _, r := range rows {
			out = append(out, string(r.Task.ID))
		}
		return out
	}
	if got := ids("10:00"); len(got) != 1 || got[0] != "plain-start" {
		t.Fatalf("10:00 = %v, want [plain-start]（配了 reminders 的任务不应再发 start）", got)
	}
	if got := ids("18:00"); len(got) != 1 || got[0] != "plain-due" {
		t.Fatalf("18:00 = %v, want [plain-due]", got)
	}
}

// 自定义提醒基准回退：没有计划日期时用截止日期/时刻；
// 连日期都没有的任务不产生提醒。
func TestScanCustomReminders_BaseFallsBackToDue(t *testing.T) {
	t.Parallel()
	d := newTestDB(t)
	orgID, err := d.EnsureOrg(ctx(), "org-rem4")
	if err != nil {
		t.Fatal(err)
	}
	userID, err := d.UpsertUser(ctx(), orgID, "erin", "h", RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}
	day := "2026-12-04"
	// 只有截止日期 18:00，提醒提前 15 分钟 → 基准 18:00，17:45 命中
	if _, err := d.AddTask(ctx(), orgID, userID, TaskItem{
		ID: "due-only", Title: "due only", Status: "todo", Due: day, DueTime: "18:00", Reminders: []int{15},
	}); err != nil {
		t.Fatal(err)
	}
	// 没有任何日期：reminders 无处落地，不应命中
	if _, err := d.AddTask(ctx(), orgID, userID, TaskItem{
		ID: "no-date", Title: "no date", Status: "todo", Reminders: []int{0},
	}); err != nil {
		t.Fatal(err)
	}

	at := func(hhmm string) []CustomReminderRow {
		t.Helper()
		now, err := time.ParseInLocation("2006-01-02 15:04", day+" "+hhmm, time.Local)
		if err != nil {
			t.Fatal(err)
		}
		rows, err := d.ScanCustomReminders(ctx(), now)
		if err != nil {
			t.Fatal(err)
		}
		return rows
	}
	rows := at("17:45")
	if len(rows) != 1 || string(rows[0].Task.ID) != "due-only" || rows[0].Offset != 15 {
		t.Fatalf("17:45 rows = %+v, want due-only offset 15", rows)
	}
	if rows = at("09:00"); len(rows) != 0 {
		t.Fatalf("09:00 rows = %+v, want empty（无日期任务不应命中）", rows)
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
