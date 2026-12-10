package db

import "testing"

// 重复规则推算：基础频率 + RFC 5545 BYDAY 序数 + 锚点偏移（非农场景）
func TestNextRepeatDate(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		base string
		rule *RepeatRule
		want string
		ok   bool
	}{
		{"daily", "2026-12-04", &RepeatRule{Freq: "daily"}, "2026-12-05", true},
		{"daily interval 3", "2026-12-04", &RepeatRule{Freq: "daily", Interval: 3}, "2026-12-07", true},
		{"weekdays 跨周末", "2026-12-04", &RepeatRule{Freq: "weekdays"}, "2026-12-07", true},
		{"weekly", "2026-12-04", &RepeatRule{Freq: "weekly"}, "2026-12-11", true},
		{"monthly", "2026-12-04", &RepeatRule{Freq: "monthly"}, "2027-01-04", true},
		{"monthly 31 号夹到月末", "2026-01-31", &RepeatRule{Freq: "monthly"}, "2026-02-28", true},
		{"yearly", "2026-12-04", &RepeatRule{Freq: "yearly"}, "2027-12-04", true},
		{
			// 每月第一个周五：2026-12-04 → 2027-01-01
			"monthly first friday", "2026-12-04",
			&RepeatRule{Freq: "monthly", ByDay: []RepeatByDay{{Weekday: 5, Ordinal: 1}}},
			"2027-01-01", true,
		},
		{
			// 非农：提醒日 = 每月第一个周五 - 7 天。2026-12-04 的实例在 2026-11-27，
			// 下一条应落在 2026-12-25（2027-01-01 - 7）。
			"monthly first friday minus 7", "2026-11-27",
			&RepeatRule{Freq: "monthly", ByDay: []RepeatByDay{{Weekday: 5, Ordinal: 1}}},
			"2026-12-25", true,
		},
		{
			// 每月最后一个周五：2026-12-25 → 2027-01-29
			"monthly last friday", "2026-12-25",
			&RepeatRule{Freq: "monthly", ByDay: []RepeatByDay{{Weekday: 5, Ordinal: -1}}},
			"2027-01-29", true,
		},
	}
	for _, tc := range cases {
		got, ok := nextRepeatDate(tc.base, tc.rule)
		if ok != tc.ok || got != tc.want {
			t.Fatalf("%s: got %q ok=%v, want %q ok=%v", tc.name, got, ok, tc.want, tc.ok)
		}
	}
}

// 完成重复任务 → 自动生成下一条实例（parent_task_id 指向系列首条，scheduled/due 同步推进）；
// 完成实例继续生成下一条；count 用尽后不再生成。
func TestTasks_RepeatInstanceOnComplete(t *testing.T) {
	t.Parallel()
	d := newTestDB(t)
	orgID, err := d.EnsureOrg(ctx(), "org-rep-inst")
	if err != nil {
		t.Fatal(err)
	}
	userID, err := d.UpsertUser(ctx(), orgID, "dave", "h", RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := d.AddTask(ctx(), orgID, userID, TaskItem{
		ID: "t1", Title: "非农一周提醒", Status: "todo",
		Scheduled: "2026-11-27", Due: "2026-11-27", ScheduledTime: "20:00",
		Repeat: &RepeatRule{Freq: "monthly", Count: 3, ByDay: []RepeatByDay{{Weekday: 5, Ordinal: 1}}},
	}); err != nil {
		t.Fatal(err)
	}

	// 完成首条 → 生成第 2 条（2026-12-25）
	first, _, err := d.GetTaskByID(ctx(), orgID, userID, "t1")
	if err != nil {
		t.Fatal(err)
	}
	first.Status = "done"
	first.Progress = 100
	if _, err := d.UpdateTask(ctx(), orgID, userID, first); err != nil {
		t.Fatal(err)
	}
	tasks, err := d.GetTasks(ctx(), orgID, userID)
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 2 {
		t.Fatalf("tasks = %d, want 2", len(tasks))
	}
	var second *TaskItem
	for i := range tasks {
		if string(tasks[i].ID) != "t1" {
			second = &tasks[i]
		}
	}
	if second == nil || second.Scheduled != "2026-12-25" || second.Due != "2026-12-25" {
		t.Fatalf("second instance = %+v", second)
	}
	if second.ParentTaskID != "t1" || second.ScheduledTime != "20:00" || second.Status != "todo" {
		t.Fatalf("second meta = %+v", second)
	}

	// 完成第 2 条 → 生成第 3 条（2027-02-05 的锚点 - 7 = 2027-01-29）
	second.Status = "done"
	if _, err := d.UpdateTask(ctx(), orgID, userID, *second); err != nil {
		t.Fatal(err)
	}
	tasks, _ = d.GetTasks(ctx(), orgID, userID)
	if len(tasks) != 3 {
		t.Fatalf("tasks = %d, want 3", len(tasks))
	}
	var third *TaskItem
	for i := range tasks {
		if string(tasks[i].ID) != "t1" && string(tasks[i].ID) != string(second.ID) {
			third = &tasks[i]
		}
	}
	if third == nil || third.Scheduled != "2027-01-29" || third.ParentTaskID != "t1" {
		t.Fatalf("third instance = %+v", third)
	}

	// count=3 已用尽：完成第 3 条不再生成
	third.Status = "done"
	if _, err := d.UpdateTask(ctx(), orgID, userID, *third); err != nil {
		t.Fatal(err)
	}
	tasks, _ = d.GetTasks(ctx(), orgID, userID)
	if len(tasks) != 3 {
		t.Fatalf("tasks after count exhausted = %d, want 3", len(tasks))
	}
}

// until 之后不再生成
func TestTasks_RepeatUntilStops(t *testing.T) {
	t.Parallel()
	d := newTestDB(t)
	orgID, _ := d.EnsureOrg(ctx(), "org-rep-until")
	userID, _ := d.UpsertUser(ctx(), orgID, "dave", "h", RoleIDUser)

	if _, err := d.AddTask(ctx(), orgID, userID, TaskItem{
		ID: "u1", Title: "weekly", Status: "todo",
		Scheduled: "2026-12-04", Due: "2026-12-04",
		Repeat: &RepeatRule{Freq: "weekly", Until: "2026-12-10"},
	}); err != nil {
		t.Fatal(err)
	}
	task, _, _ := d.GetTaskByID(ctx(), orgID, userID, "u1")
	task.Status = "done"
	if _, err := d.UpdateTask(ctx(), orgID, userID, task); err != nil {
		t.Fatal(err)
	}
	tasks, _ := d.GetTasks(ctx(), orgID, userID)
	if len(tasks) != 1 {
		t.Fatalf("tasks = %d, want 1（until 之后不生成）", len(tasks))
	}
}

// 提前量：leadDays 落库并在生成下一条时保持（scheduled 整体平移，锚点不变）
func TestTasks_RepeatLeadDays(t *testing.T) {
	t.Parallel()
	d := newTestDB(t)
	orgID, _ := d.EnsureOrg(ctx(), "org-rep-lead")
	userID, _ := d.UpsertUser(ctx(), orgID, "dave", "h", RoleIDUser)

	if _, err := d.AddTask(ctx(), orgID, userID, TaskItem{
		ID: "l1", Title: "非农一周提醒", Status: "todo",
		Scheduled: "2026-11-27", Due: "2026-11-27", ScheduledTime: "20:00",
		Repeat: &RepeatRule{Freq: "monthly", LeadDays: 7, ByDay: []RepeatByDay{{Weekday: 5, Ordinal: 1}}},
	}); err != nil {
		t.Fatal(err)
	}
	task, _, _ := d.GetTaskByID(ctx(), orgID, userID, "l1")
	if task.Repeat == nil || task.Repeat.LeadDays != 7 {
		t.Fatalf("leadDays roundtrip = %+v", task.Repeat)
	}

	// 完成 → 下一条仍是「第一个周五 − 7 天」
	task.Status = "done"
	if _, err := d.UpdateTask(ctx(), orgID, userID, task); err != nil {
		t.Fatal(err)
	}
	tasks, _ := d.GetTasks(ctx(), orgID, userID)
	if len(tasks) != 2 {
		t.Fatalf("tasks = %d, want 2", len(tasks))
	}
	for _, it := range tasks {
		if string(it.ID) == "l1" {
			continue
		}
		if it.Scheduled != "2026-12-25" {
			t.Fatalf("next scheduled = %q, want 2026-12-25", it.Scheduled)
		}
		if it.Repeat == nil || it.Repeat.LeadDays != 7 {
			t.Fatalf("next leadDays = %+v", it.Repeat)
		}
	}
}

// 跳过本次：生成下一条并删除当前实例
func TestTasks_SkipTaskGeneratesNext(t *testing.T) {
	t.Parallel()
	d := newTestDB(t)
	orgID, _ := d.EnsureOrg(ctx(), "org-rep-skip")
	userID, _ := d.UpsertUser(ctx(), orgID, "dave", "h", RoleIDUser)

	if _, err := d.AddTask(ctx(), orgID, userID, TaskItem{
		ID: "s1", Title: "daily", Status: "todo",
		Scheduled: "2026-12-04", Due: "2026-12-04",
		Repeat: &RepeatRule{Freq: "daily"},
	}); err != nil {
		t.Fatal(err)
	}
	nextID, rev, err := d.SkipTask(ctx(), orgID, userID, "s1")
	if err != nil || nextID == "" || rev == 0 {
		t.Fatalf("skip: next=%q rev=%d err=%v", nextID, rev, err)
	}
	tasks, _ := d.GetTasks(ctx(), orgID, userID)
	if len(tasks) != 1 || string(tasks[0].ID) != nextID {
		t.Fatalf("tasks after skip = %+v", tasks)
	}
	if tasks[0].Scheduled != "2026-12-05" || tasks[0].ParentTaskID != "s1" {
		t.Fatalf("next instance = %+v", tasks[0])
	}

	if _, _, err := d.SkipTask(ctx(), orgID, userID, "s1"); err != ErrTaskNotFound {
		t.Fatalf("skip missing task err = %v, want ErrTaskNotFound", err)
	}

	// 一次性任务不能跳过（不删除）
	if _, err := d.AddTask(ctx(), orgID, userID, TaskItem{
		ID: "s2", Title: "once", Status: "todo", Scheduled: "2026-12-04", Due: "2026-12-04",
	}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := d.SkipTask(ctx(), orgID, userID, "s2"); err != ErrNotRepeatable {
		t.Fatalf("skip non-repeat err = %v, want ErrNotRepeatable", err)
	}
	if _, exists, _ := d.GetTaskByID(ctx(), orgID, userID, "s2"); !exists {
		t.Fatal("non-repeat task must not be deleted")
	}
}

// 按范围删除：one（含首条被删时提升新首条）/ after / series，以及非法 scope 与不存在的任务。
func TestDeleteTaskScoped(t *testing.T) {
	t.Parallel()

	setup := func(t *testing.T) (*DB, int64, int64) {
		t.Helper()
		d := newTestDB(t)
		orgID, err := d.EnsureOrg(ctx(), "org-rep-del")
		if err != nil {
			t.Fatal(err)
		}
		userID, err := d.UpsertUser(ctx(), orgID, "erin", "h", RoleIDUser)
		if err != nil {
			t.Fatal(err)
		}
		rule := &RepeatRule{Freq: "daily"}
		rows := []TaskItem{
			{ID: "r1", Title: "t", Status: "todo", Scheduled: "2026-12-01", Due: "2026-12-01", Repeat: rule},
			{ID: "r2", Title: "t", Status: "todo", Scheduled: "2026-12-02", Due: "2026-12-02", ParentTaskID: "r1", Repeat: rule},
			{ID: "r3", Title: "t", Status: "todo", Scheduled: "2026-12-03", Due: "2026-12-03", ParentTaskID: "r1", Repeat: rule},
		}
		for _, row := range rows {
			if _, err := d.AddTask(ctx(), orgID, userID, row); err != nil {
				t.Fatal(err)
			}
		}
		return d, orgID, userID
	}

	exists := func(t *testing.T, d *DB, orgID, userID int64, id string) bool {
		t.Helper()
		_, ok, err := d.GetTaskByID(ctx(), orgID, userID, id)
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}

	t.Run("one 删中间条不动系列", func(t *testing.T) {
		d, orgID, userID := setup(t)
		deleted, promoted, rev, err := d.DeleteTaskScoped(ctx(), orgID, userID, "r2", "one")
		if err != nil {
			t.Fatal(err)
		}
		if deleted != 1 || promoted != "" || rev == 0 {
			t.Fatalf("deleted=%d promoted=%q rev=%d", deleted, promoted, rev)
		}
		if !exists(t, d, orgID, userID, "r1") || exists(t, d, orgID, userID, "r2") || !exists(t, d, orgID, userID, "r3") {
			t.Fatal("删中间条应只影响 r2")
		}
		r3, _, _ := d.GetTaskByID(ctx(), orgID, userID, "r3")
		if r3.ParentTaskID != "r1" {
			t.Fatalf("r3.parent = %q, want r1", r3.ParentTaskID)
		}
	})

	t.Run("one 删首条提升最早实例", func(t *testing.T) {
		d, orgID, userID := setup(t)
		deleted, promoted, _, err := d.DeleteTaskScoped(ctx(), orgID, userID, "r1", "one")
		if err != nil {
			t.Fatal(err)
		}
		if deleted != 1 || promoted != "r2" {
			t.Fatalf("deleted=%d promoted=%q, want 1/r2", deleted, promoted)
		}
		root, ok, err := d.GetTaskByID(ctx(), orgID, userID, "r2")
		if err != nil || !ok {
			t.Fatalf("r2 应保留: ok=%v err=%v", ok, err)
		}
		if root.ParentTaskID != "" {
			t.Fatalf("r2.parent = %q, want 空（新首条）", root.ParentTaskID)
		}
		if root.Repeat == nil || root.Repeat.Freq != "daily" {
			t.Fatalf("新首条应保留重复规则: %+v", root.Repeat)
		}
		child, _, _ := d.GetTaskByID(ctx(), orgID, userID, "r3")
		if child.ParentTaskID != "r2" {
			t.Fatalf("r3.parent = %q, want r2", child.ParentTaskID)
		}
	})

	t.Run("after 删本条及以后", func(t *testing.T) {
		d, orgID, userID := setup(t)
		deleted, promoted, _, err := d.DeleteTaskScoped(ctx(), orgID, userID, "r2", "after")
		if err != nil {
			t.Fatal(err)
		}
		if deleted != 2 || promoted != "" {
			t.Fatalf("deleted=%d promoted=%q, want 2/空", deleted, promoted)
		}
		if !exists(t, d, orgID, userID, "r1") || exists(t, d, orgID, userID, "r2") || exists(t, d, orgID, userID, "r3") {
			t.Fatal("after 应保留 r1、删除 r2/r3")
		}
	})

	t.Run("after 落在首条等于整个系列", func(t *testing.T) {
		d, orgID, userID := setup(t)
		deleted, _, _, err := d.DeleteTaskScoped(ctx(), orgID, userID, "r1", "after")
		if err != nil {
			t.Fatal(err)
		}
		if deleted != 3 {
			t.Fatalf("deleted=%d, want 3", deleted)
		}
	})

	t.Run("series 删整个系列", func(t *testing.T) {
		d, orgID, userID := setup(t)
		deleted, _, _, err := d.DeleteTaskScoped(ctx(), orgID, userID, "r3", "series")
		if err != nil {
			t.Fatal(err)
		}
		if deleted != 3 {
			t.Fatalf("deleted=%d, want 3", deleted)
		}
		for _, id := range []string{"r1", "r2", "r3"} {
			if exists(t, d, orgID, userID, id) {
				t.Fatalf("%s 应被删除", id)
			}
		}
	})

	t.Run("非法 scope 与不存在的任务", func(t *testing.T) {
		d, orgID, userID := setup(t)
		if _, _, _, err := d.DeleteTaskScoped(ctx(), orgID, userID, "r1", "all"); err != ErrInvalidDeleteScope {
			t.Fatalf("非法 scope err = %v, want ErrInvalidDeleteScope", err)
		}
		if _, _, _, err := d.DeleteTaskScoped(ctx(), orgID, userID, "nope", "one"); err != ErrTaskNotFound {
			t.Fatalf("不存在 err = %v, want ErrTaskNotFound", err)
		}
	})
}

// 跨天任务 + repeat = 「跨度内重复提醒」：任务本身覆盖这几天，完成时不再生成下一条实例
func TestTasks_RepeatSpanTaskNoInstance(t *testing.T) {
	t.Parallel()
	d := newTestDB(t)
	orgID, _ := d.EnsureOrg(ctx(), "org-rep-span")
	userID, _ := d.UpsertUser(ctx(), orgID, "dave", "h", RoleIDUser)

	if _, err := d.AddTask(ctx(), orgID, userID, TaskItem{
		ID: "sp1", Title: "UT 低分项排查", Status: "todo",
		Scheduled: "2026-12-07", Due: "2026-12-11", ScheduledTime: "10:00",
		Repeat: &RepeatRule{Freq: "daily"},
	}); err != nil {
		t.Fatal(err)
	}
	task, _, _ := d.GetTaskByID(ctx(), orgID, userID, "sp1")
	task.Status = "done"
	if _, err := d.UpdateTask(ctx(), orgID, userID, task); err != nil {
		t.Fatal(err)
	}
	if tasks, _ := d.GetTasks(ctx(), orgID, userID); len(tasks) != 1 {
		t.Fatalf("tasks = %d, want 1（跨天重复任务不生成实例）", len(tasks))
	}

	// 跳过本次：跨天任务没有下一条，等价于删除当前条
	if _, err := d.AddTask(ctx(), orgID, userID, TaskItem{
		ID: "sp2", Title: "UT 低分项排查", Status: "todo",
		Scheduled: "2026-12-07", Due: "2026-12-11", ScheduledTime: "10:00",
		Repeat: &RepeatRule{Freq: "daily"},
	}); err != nil {
		t.Fatal(err)
	}
	nextID, _, err := d.SkipTask(ctx(), orgID, userID, "sp2")
	if err != nil || nextID != "" {
		t.Fatalf("skip span task: next=%q err=%v, want 空", nextID, err)
	}
}

// 跨度内重复提醒的节拍：每天 / 工作日 / 每周 / 每月（短月夹月末）/ 每年
func TestRepeatHitsDate(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		base string
		rule *RepeatRule
		date string
		want bool
	}{
		{"daily 第 3 天", "2026-12-07", &RepeatRule{Freq: "daily"}, "2026-12-09", true},
		{"daily 隔天第 2 天不命中", "2026-12-07", &RepeatRule{Freq: "daily", Interval: 2}, "2026-12-08", false},
		{"daily 隔天第 3 天命中", "2026-12-07", &RepeatRule{Freq: "daily", Interval: 2}, "2026-12-09", true},
		{"weekdays 跳过周六", "2026-12-07", &RepeatRule{Freq: "weekdays"}, "2026-12-12", false},
		{"weekdays 周一命中", "2026-12-07", &RepeatRule{Freq: "weekdays"}, "2026-12-11", true},
		{"weekly 同星期命中", "2026-12-07", &RepeatRule{Freq: "weekly"}, "2026-12-14", true},
		{"weekly 跨天内其它天不命中", "2026-12-07", &RepeatRule{Freq: "weekly"}, "2026-12-09", false},
		{"monthly 31 号夹到 2 月末", "2026-01-31", &RepeatRule{Freq: "monthly"}, "2026-02-28", true},
		{"yearly 同日命中", "2026-12-07", &RepeatRule{Freq: "yearly"}, "2027-12-07", true},
		{"早于基准日不命中", "2026-12-07", &RepeatRule{Freq: "daily"}, "2026-12-06", false},
	}
	for _, c := range cases {
		if got := repeatHitsDate(c.base, c.rule, c.date); got != c.want {
			t.Fatalf("%s: repeatHitsDate(%s) = %v, want %v", c.name, c.date, got, c.want)
		}
	}
}

// 跨度内重复提醒扫描：持续期内每天命中 10:00，到期后不再命中；单日任务与已完成任务不参与
func TestScanSpanRepeatReminders(t *testing.T) {
	t.Parallel()
	d := newTestDB(t)
	orgID, _ := d.EnsureOrg(ctx(), "org-rep-span-scan")
	userID, _ := d.UpsertUser(ctx(), orgID, "dave", "h", RoleIDUser)

	rows := []TaskItem{
		{ID: "a1", Title: "5 天", Status: "todo", Scheduled: "2026-12-07", Due: "2026-12-11",
			ScheduledTime: "10:00", Repeat: &RepeatRule{Freq: "daily"}},
		{ID: "a2", Title: "单日重复", Status: "todo", Scheduled: "2026-12-09", Due: "2026-12-09",
			ScheduledTime: "10:00", Repeat: &RepeatRule{Freq: "daily"}},
		{ID: "a3", Title: "已完成", Status: "done", Scheduled: "2026-12-07", Due: "2026-12-11",
			ScheduledTime: "10:00", Repeat: &RepeatRule{Freq: "daily"}},
	}
	for _, row := range rows {
		if _, err := d.AddTask(ctx(), orgID, userID, row); err != nil {
			t.Fatal(err)
		}
	}

	hits := func(today, hhmm string) []string {
		t.Helper()
		got, err := d.ScanSpanRepeatReminders(ctx(), today, hhmm)
		if err != nil {
			t.Fatal(err)
		}
		out := make([]string, 0, len(got))
		for _, r := range got {
			if r.Kind != "repeat" {
				t.Fatalf("kind = %q, want repeat", r.Kind)
			}
			out = append(out, string(r.Task.ID))
		}
		return out
	}

	if got := hits("2026-12-09", "10:00"); len(got) != 1 || got[0] != "a1" {
		t.Fatalf("跨度内第 3 天命中 = %v, want [a1]", got)
	}
	if got := hits("2026-12-09", "10:01"); len(got) != 0 {
		t.Fatalf("非提醒时刻命中 = %v, want 空", got)
	}
	if got := hits("2026-12-12", "10:00"); len(got) != 0 {
		t.Fatalf("到期后命中 = %v, want 空", got)
	}
}
