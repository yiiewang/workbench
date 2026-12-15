package server

// create_task 时间窗默认值：未给开始取当前时刻、未给截止取开始 + 1 小时（跨零点顺延）。

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kataras/iris/v12"
	"github.com/yiiewang/workbench/internal/db"
)

func TestResolveTaskWindow(t *testing.T) {
	now := time.Date(2026, 12, 1, 17, 35, 0, 0, time.Local)

	ok := []struct {
		name                         string
		sched, sTime, due, dTime     string
		wantS, wantST, wantD, wantDT string
	}{
		{"全部省略：现在 → +1 小时", "", "", "", "", "2026-12-01", "17:35", "2026-12-01", "18:35"},
		{"只给日期：截止同日且无精确时刻", "2026-12-03", "", "", "", "2026-12-03", "", "2026-12-03", ""},
		{"跨零点：23:30 → 次日 00:30", "2026-12-01", "23:30", "", "", "2026-12-01", "23:30", "2026-12-02", "00:30"},
		{"显式截止不被默认值覆盖", "2026-12-01", "09:00", "2026-12-05", "12:00", "2026-12-01", "09:00", "2026-12-05", "12:00"},
		{"只给开始时刻：截止 = 开始 + 1h", "2026-12-02", "10:00", "", "", "2026-12-02", "10:00", "2026-12-02", "11:00"},
		{"00:00 归一为空串（无精确提醒）", "2026-12-04", "00:00", "2026-12-04", "00:00", "2026-12-04", "", "2026-12-04", ""},
	}
	for _, c := range ok {
		gotS, gotST, gotD, gotDT, err := resolveTaskWindow(c.sched, c.sTime, c.due, c.dTime, now)
		if err != nil {
			t.Fatalf("%s: unexpected error %v", c.name, err)
		}
		if gotS != c.wantS || gotST != c.wantST || gotD != c.wantD || gotDT != c.wantDT {
			t.Fatalf("%s: got (%s,%q,%s,%q), want (%s,%q,%s,%q)",
				c.name, gotS, gotST, gotD, gotDT, c.wantS, c.wantST, c.wantD, c.wantDT)
		}
	}

	bad := []struct{ name, sched, sTime, due, dTime string }{
		{"日期格式非法", "2026/12/01", "", "", ""},
		{"时刻格式非法", "", "9点", "", ""},
		{"开始晚于截止", "2026-12-05", "", "2026-12-01", ""},
	}
	for _, c := range bad {
		if _, _, _, _, err := resolveTaskWindow(c.sched, c.sTime, c.due, c.dTime, now); err == nil {
			t.Fatalf("%s: expected error, got nil", c.name)
		}
	}
}

// create_task 的 repeat 参数：Calendar 命名（frequency/endDate）兼容，
// byDay 序数落库，非法 weekday 明确报错。
func TestExecCreateTaskWithRepeat(t *testing.T) {
	srv, d := newAIJobSaveTestServer(t)
	ctx := context.Background()
	orgID, err := d.EnsureOrg(ctx, "acme")
	if err != nil {
		t.Fatal(err)
	}
	uid, err := d.UpsertUser(ctx, orgID, "alice", "hash", db.RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}

	out := srv.withToolContext(ctx, orgID, uid, func(ictx iris.Context) any {
		return execCreateTask(srv, ictx, map[string]any{
			"title":         "非农一周提醒",
			"scheduled":     "2026-11-27",
			"scheduledTime": "20:00",
			"repeat": map[string]any{
				"frequency": "monthly",
				"endDate":   "2027-12-31",
				"leadDays":  float64(7),
				"byDay":     []any{map[string]any{"weekday": float64(5), "ordinal": float64(1)}},
			},
		})
	})
	m, ok := out.(map[string]any)
	if !ok || m["error"] != nil {
		t.Fatalf("create_task = %+v", out)
	}
	taskID, _ := m["taskId"].(string)
	task, exists, err := d.GetTaskByID(ctx, orgID, uid, taskID)
	if err != nil || !exists {
		t.Fatalf("get task: exists=%v err=%v", exists, err)
	}
	if task.Repeat == nil || task.Repeat.Freq != "monthly" || task.Repeat.Until != "2027-12-31" ||
		task.Repeat.LeadDays != 7 ||
		len(task.Repeat.ByDay) != 1 || task.Repeat.ByDay[0].Weekday != 5 || task.Repeat.ByDay[0].Ordinal != 1 {
		t.Fatalf("repeat = %+v", task.Repeat)
	}
	// 回显结束条件：设了 until 时明确「至 X」，且不该再提示补 until
	if got := m["repeatEnd"]; got != "至 2027-12-31" {
		t.Fatalf("repeatEnd = %v, want 至 2027-12-31", got)
	}
	if hint, ok := m["repeatHint"]; ok {
		t.Fatalf("设了 until 不应有 repeatHint: %v", hint)
	}

	// 没设结束条件（单日任务，due 与 scheduled 同日）→ 明确提示「会一直生成」，避免模型把 due 当成系列结束
	open := srv.withToolContext(ctx, orgID, uid, func(ictx iris.Context) any {
		return execCreateTask(srv, ictx, map[string]any{
			"title":     "每工作日提醒",
			"scheduled": "2026-12-07",
			"due":       "2026-12-07",
			"repeat":    map[string]any{"freq": "weekdays"},
		})
	})
	om, ok := open.(map[string]any)
	if !ok || om["error"] != nil {
		t.Fatalf("create_task(open repeat) = %+v", open)
	}
	if got := om["repeatEnd"]; got != "无限重复（不随任务的 due 结束）" {
		t.Fatalf("repeatEnd = %v", got)
	}
	if om["repeatHint"] == nil {
		t.Fatal("未设 until/count 时应回显 repeatHint")
	}

	// 跨天任务（due 晚于 scheduled）：repeat 只表示「持续期内重复提醒」，回显跨度终点、无 repeatHint
	span := srv.withToolContext(ctx, orgID, uid, func(ictx iris.Context) any {
		return execCreateTask(srv, ictx, map[string]any{
			"title":         "持续 5 天每天提醒",
			"scheduled":     "2026-12-07",
			"scheduledTime": "10:00",
			"due":           "2026-12-11",
			"repeat":        map[string]any{"freq": "daily"},
		})
	})
	sm, ok := span.(map[string]any)
	if !ok || sm["error"] != nil {
		t.Fatalf("create_task(span repeat) = %+v", span)
	}
	if got := sm["repeatEnd"]; got != "持续期内提醒（至 2026-12-11）" {
		t.Fatalf("repeatEnd = %v, want 持续期内提醒（至 2026-12-11）", got)
	}
	if hint, ok := sm["repeatHint"]; ok {
		t.Fatalf("跨天任务不应有 repeatHint: %v", hint)
	}
	if spanTask, exists, _ := d.GetTaskByID(ctx, orgID, uid, sm["taskId"].(string)); !exists ||
		spanTask.Due != "2026-12-11" || spanTask.Repeat == nil || spanTask.Repeat.Freq != "daily" {
		t.Fatalf("span task = %+v", spanTask)
	}

	bad := srv.withToolContext(ctx, orgID, uid, func(ictx iris.Context) any {
		return execCreateTask(srv, ictx, map[string]any{
			"title":  "bad repeat",
			"repeat": map[string]any{"freq": "monthly", "byDay": []any{map[string]any{"weekday": float64(9)}}},
		})
	})
	if bm, ok := bad.(map[string]any); !ok || bm["error"] == nil {
		t.Fatalf("invalid weekday should fail: %+v", bad)
	}

	// 多档提前量：leadDays 给数组 → 最小档决定 scheduled 与锚点的日差，
	// 全档换算成 reminders（一条任务即可同时提前 7/3/1 天，不必建多条循环任务）。
	multi := srv.withToolContext(ctx, orgID, uid, func(ictx iris.Context) any {
		return execCreateTask(srv, ictx, map[string]any{
			"title":         "CPI 三档提前",
			"scheduled":     "2027-01-09",
			"scheduledTime": "09:00",
			"due":           "2027-01-09",
			"repeat": map[string]any{
				"freq":     "monthly",
				"leadDays": []any{float64(7), float64(3), float64(1)},
			},
		})
	})
	mm, ok := multi.(map[string]any)
	if !ok || mm["error"] != nil {
		t.Fatalf("create_task(multi lead) = %+v", multi)
	}
	multiTask, exists, err := d.GetTaskByID(ctx, orgID, uid, mm["taskId"].(string))
	if err != nil || !exists {
		t.Fatalf("get task: exists=%v err=%v", exists, err)
	}
	if multiTask.Repeat == nil || multiTask.Repeat.LeadDays != 1 {
		t.Fatalf("repeat = %+v, want leadDays 1（最小档）", multiTask.Repeat)
	}
	if want := []int{0, 2 * 1440, 6 * 1440}; !reflect.DeepEqual(multiTask.Reminders, want) {
		t.Fatalf("reminders = %v, want %v", multiTask.Reminders, want)
	}
	if got := mm["repeatLead"]; got != "提前 7 天 / 提前 3 天 / 提前 1 天" {
		t.Fatalf("repeatLead = %v", got)
	}

	// 跨天重复任务：提前量无意义，不写 reminders，并回显 leadIgnored
	spanLead := srv.withToolContext(ctx, orgID, uid, func(ictx iris.Context) any {
		return execCreateTask(srv, ictx, map[string]any{
			"title":         "跨天 + 提前量",
			"scheduled":     "2027-01-09",
			"scheduledTime": "09:00",
			"due":           "2027-01-12",
			"repeat":        map[string]any{"freq": "daily", "leadDays": []any{float64(3)}},
		})
	})
	slm, ok := spanLead.(map[string]any)
	if !ok || slm["error"] != nil {
		t.Fatalf("create_task(span lead) = %+v", spanLead)
	}
	if slm["repeatNormalized"] == nil {
		t.Fatalf("跨天任务的 repeat 应回显 repeatNormalized: %+v", slm)
	}
	if st, _, _ := d.GetTaskByID(ctx, orgID, uid, slm["taskId"].(string)); len(st.Reminders) != 0 {
		t.Fatalf("跨天任务不应写 reminders: %v", st.Reminders)
	}

	// 把带着多档提醒的任务改成跨天：残留提醒要清掉（与前端 normalizeSpanRepeatTask 一致）
	toBeSpan := srv.withToolContext(ctx, orgID, uid, func(ictx iris.Context) any {
		return execCreateTask(srv, ictx, map[string]any{
			"title":         "多档改跨天",
			"scheduled":     "2027-01-09",
			"scheduledTime": "09:00",
			"due":           "2027-01-09",
			"repeat":        map[string]any{"freq": "monthly", "leadDays": []any{float64(3), float64(1)}},
		})
	})
	tsm, ok := toBeSpan.(map[string]any)
	if !ok || tsm["error"] != nil {
		t.Fatalf("create_task(toBeSpan) = %+v", toBeSpan)
	}
	spanID := tsm["taskId"].(string)
	toSpan := srv.withToolContext(ctx, orgID, uid, func(ictx iris.Context) any {
		return execUpdateTask(srv, ictx, map[string]any{"taskId": spanID, "due": "2027-01-12"})
	})
	if um, ok := toSpan.(map[string]any); !ok || um["error"] != nil {
		t.Fatalf("update_task(to span) = %+v", toSpan)
	}
	if ct, _, _ := d.GetTaskByID(ctx, orgID, uid, spanID); len(ct.Reminders) != 0 ||
		ct.Repeat == nil || ct.Repeat.LeadDays != 0 || len(ct.Repeat.ByDay) != 0 {
		t.Fatalf("改成跨天后应归一为纯频率: reminders %v repeat %+v", ct.Reminders, ct.Repeat)
	}

	// 0 档要显示成「准时」，不是「提前 0 天」
	if got := repeatLeadLabel(0, []int{0, 10080}); got != "提前 7 天 / 准时" {
		t.Fatalf("repeatLeadLabel(zero) = %s", got)
	}

	// update 只给单值 leadDays：旧的多档提醒要被清掉，回到到点提醒
	upd := srv.withToolContext(ctx, orgID, uid, func(ictx iris.Context) any {
		return execUpdateTask(srv, ictx, map[string]any{
			"taskId": mm["taskId"],
			"repeat": map[string]any{"freq": "monthly", "leadDays": float64(7)},
		})
	})
	if um, ok := upd.(map[string]any); !ok || um["error"] != nil {
		t.Fatalf("update_task(single lead) = %+v", upd)
	}
	updTask, _, _ := d.GetTaskByID(ctx, orgID, uid, mm["taskId"].(string))
	if updTask.Repeat == nil || updTask.Repeat.LeadDays != 7 || len(updTask.Reminders) != 0 {
		t.Fatalf("updated task = repeat %+v reminders %v", updTask.Repeat, updTask.Reminders)
	}

	// 非法档位（负数）明确报错，让模型纠正而不是静默丢弃
	badLead := srv.withToolContext(ctx, orgID, uid, func(ictx iris.Context) any {
		return execCreateTask(srv, ictx, map[string]any{
			"title":  "bad lead",
			"repeat": map[string]any{"freq": "monthly", "leadDays": []any{float64(-1)}},
		})
	})
	if bm, ok := badLead.(map[string]any); !ok || bm["error"] == nil {
		t.Fatalf("negative leadDays should fail: %+v", badLead)
	}

	// 提前量 ≥ 周期（每天 + 提前 7 天）与前端同一口径阻断，不静默建出重叠提醒
	overlap := srv.withToolContext(ctx, orgID, uid, func(ictx iris.Context) any {
		return execCreateTask(srv, ictx, map[string]any{
			"title":         "每天提前 7 天",
			"scheduled":     "2027-01-09",
			"scheduledTime": "09:00",
			"due":           "2027-01-09",
			"repeat":        map[string]any{"freq": "daily", "leadDays": []any{float64(7)}},
		})
	})
	if om, ok := overlap.(map[string]any); !ok || om["error"] == nil {
		t.Fatalf("提前量压过周期应报错: %+v", overlap)
	}
}

// delete_task：与 HTTP DELETE 同一套删除逻辑，默认删单条，系列可指定范围。
func TestExecDeleteTask(t *testing.T) {
	srv, d := newAIJobSaveTestServer(t)
	ctx := context.Background()
	orgID, err := d.EnsureOrg(ctx, "acme")
	if err != nil {
		t.Fatal(err)
	}
	uid, err := d.UpsertUser(ctx, orgID, "alice", "hash", db.RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}
	rule := &db.RepeatRule{Freq: "daily"}
	rows := []db.TaskItem{
		{ID: "s1", Title: "系列首条", Status: "todo", Scheduled: "2026-12-01", Due: "2026-12-01", Repeat: rule},
		{ID: "s2", Title: "系列实例", Status: "todo", Scheduled: "2026-12-02", Due: "2026-12-02", Repeat: rule, ParentTaskID: "s1"},
		{ID: "x1", Title: "独立任务", Status: "todo", Scheduled: "2026-12-03", Due: "2026-12-03"},
	}
	for _, r := range rows {
		if _, err := d.AddTask(ctx, orgID, uid, r); err != nil {
			t.Fatal(err)
		}
	}

	// 默认 one：只删这一条
	out := srv.withToolContext(ctx, orgID, uid, func(ictx iris.Context) any {
		return execDeleteTask(srv, ictx, map[string]any{"taskId": "x1"})
	})
	m, ok := out.(map[string]any)
	if !ok || m["error"] != nil || m["deleted"] != 1 {
		t.Fatalf("delete_task(one) = %+v", out)
	}
	if _, exists, _ := d.GetTaskByID(ctx, orgID, uid, "x1"); exists {
		t.Fatal("x1 应已删除")
	}
	if _, exists, _ := d.GetTaskByID(ctx, orgID, uid, "s1"); !exists {
		t.Fatal("删单条不应影响系列任务")
	}

	// 非法 scope 明确报错，不静默按 one 处理
	bad := srv.withToolContext(ctx, orgID, uid, func(ictx iris.Context) any {
		return execDeleteTask(srv, ictx, map[string]any{"taskId": "s1", "scope": "bogus"})
	})
	if bm, ok := bad.(map[string]any); !ok || bm["error"] == nil {
		t.Fatalf("invalid scope should fail: %+v", bad)
	}

	// series：首条 + 全部实例一起删
	all := srv.withToolContext(ctx, orgID, uid, func(ictx iris.Context) any {
		return execDeleteTask(srv, ictx, map[string]any{"taskId": "s1", "scope": "series"})
	})
	am, ok := all.(map[string]any)
	if !ok || am["error"] != nil || am["deleted"] != 2 {
		t.Fatalf("delete_task(series) = %+v", all)
	}
	for _, id := range []string{"s1", "s2"} {
		if _, exists, _ := d.GetTaskByID(ctx, orgID, uid, id); exists {
			t.Fatalf("%s 应已删除", id)
		}
	}

	// 不存在的任务：明确回 not found，让模型向用户解释
	missing := srv.withToolContext(ctx, orgID, uid, func(ictx iris.Context) any {
		return execDeleteTask(srv, ictx, map[string]any{"taskId": "nope"})
	})
	if mm, ok := missing.(map[string]any); !ok || mm["error"] == nil {
		t.Fatalf("missing task should fail: %+v", missing)
	}
}

// 任务抄送：create/update 的 cc 与 HTTP 同一套归一/校验；list_contacts 提供 id 来源。
func TestExecTaskCC(t *testing.T) {
	srv, d := newAIJobSaveTestServer(t)
	ctx := context.Background()
	orgID, err := d.EnsureOrg(ctx, "acme")
	if err != nil {
		t.Fatal(err)
	}
	uid, err := d.UpsertUser(ctx, orgID, "alice", "hash", db.RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}
	bobID, err := d.UpsertUser(ctx, orgID, "bob", "hash", db.RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}
	otherOrg, err := d.EnsureOrg(ctx, "other")
	if err != nil {
		t.Fatal(err)
	}
	daveID, err := d.UpsertUser(ctx, otherOrg, "dave", "hash", db.RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}

	// create：重复 id 与本人自动剔除，只留同组织的 bob
	out := srv.withToolContext(ctx, orgID, uid, func(ictx iris.Context) any {
		return execCreateTask(srv, ictx, map[string]any{
			"title": "带抄送", "scheduled": "2027-01-09", "due": "2027-01-09",
			"cc": []any{float64(bobID), float64(bobID), float64(uid)},
		})
	})
	m, ok := out.(map[string]any)
	if !ok || m["error"] != nil {
		t.Fatalf("create_task(cc) = %+v", out)
	}
	taskID := m["taskId"].(string)
	task, _, err := d.GetTaskByID(ctx, orgID, uid, taskID)
	if err != nil {
		t.Fatal(err)
	}
	if len(task.CC) != 1 || task.CC[0] != bobID {
		t.Fatalf("cc after create = %v, want [%d]", task.CC, bobID)
	}

	// 跨组织成员：明确报错，不静默丢弃
	bad := srv.withToolContext(ctx, orgID, uid, func(ictx iris.Context) any {
		return execCreateTask(srv, ictx, map[string]any{
			"title": "坏抄送", "scheduled": "2027-01-09", "due": "2027-01-09",
			"cc": []any{float64(daveID)},
		})
	})
	if bm, ok := bad.(map[string]any); !ok || bm["error"] == nil {
		t.Fatalf("cross-org cc should fail: %+v", bad)
	}

	// update 不带 cc：保留原值
	upd := srv.withToolContext(ctx, orgID, uid, func(ictx iris.Context) any {
		return execUpdateTask(srv, ictx, map[string]any{"taskId": taskID, "title": "改名"})
	})
	if um, ok := upd.(map[string]any); !ok || um["error"] != nil {
		t.Fatalf("update_task(no cc) = %+v", upd)
	}
	task, _, _ = d.GetTaskByID(ctx, orgID, uid, taskID)
	if len(task.CC) != 1 || task.CC[0] != bobID {
		t.Fatalf("cc should be kept on update without cc: %v", task.CC)
	}

	// update 传 []：清空抄送
	clr := srv.withToolContext(ctx, orgID, uid, func(ictx iris.Context) any {
		return execUpdateTask(srv, ictx, map[string]any{"taskId": taskID, "cc": []any{}})
	})
	if cm, ok := clr.(map[string]any); !ok || cm["error"] != nil {
		t.Fatalf("update_task(clear cc) = %+v", clr)
	}
	task, _, _ = d.GetTaskByID(ctx, orgID, uid, taskID)
	if len(task.CC) != 0 {
		t.Fatalf("cc should be cleared: %v", task.CC)
	}

	// list_contacts：按名字过滤并给出 id（cc 的查询入口）
	lc := srv.withToolContext(ctx, orgID, uid, func(ictx iris.Context) any {
		return execListContacts(srv, ictx, map[string]any{"query": "bob"})
	})
	lm, ok := lc.(map[string]any)
	if !ok || lm["error"] != nil {
		t.Fatalf("list_contacts = %+v", lc)
	}
	contacts, _ := lm["contacts"].([]map[string]any)
	if len(contacts) != 1 || contacts[0]["id"] != bobID {
		t.Fatalf("contacts = %+v, want only bob(%d)", contacts, bobID)
	}
}

// list_tasks 的过滤与翻页：全量一次返回会被工具结果上限截断，
// 因此 status/query/limit/offset 必须生效，并回 total/hasMore 让调用方知道还剩多少。
func TestExecListTasksFilterAndPage(t *testing.T) {
	srv, d := newAIJobSaveTestServer(t)
	ctx := context.Background()
	orgID, err := d.EnsureOrg(ctx, "acme")
	if err != nil {
		t.Fatal(err)
	}
	uid, err := d.UpsertUser(ctx, orgID, "alice", "hash", db.RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}

	add := func(id, title, status string) {
		if _, err := d.AddTask(ctx, orgID, uid, db.TaskItem{
			ID: db.FlexString(id), Title: title, Status: status, Priority: "medium",
			Scheduled: "2026-12-01", Due: "2026-12-05",
		}); err != nil {
			t.Fatal(err)
		}
	}
	add("t1", "写周报", "todo")
	add("t2", "【逾期跟进】sdk 汇报", "todo")
	add("t3", "评审", "progress")
	add("d1", "已完成 1", "done")
	add("d2", "【逾期跟进】已完成", "done")

	call := func(args map[string]any) map[string]any {
		out := srv.withToolContext(ctx, orgID, uid, func(ictx iris.Context) any {
			return execListTasks(srv, ictx, args)
		})
		m, ok := out.(map[string]any)
		if !ok {
			t.Fatalf("unexpected tool result: %+v", out)
		}
		return m
	}
	titles := func(m map[string]any) []string {
		items, _ := m["tasks"].([]map[string]any)
		out := make([]string, 0, len(items))
		for _, it := range items {
			out = append(out, fmt.Sprint(it["title"]))
		}
		return out
	}

	// 默认 open：3 条未完成，不含已完成
	m := call(map[string]any{})
	if m["total"] != 3 || m["returned"] != 3 || m["hasMore"] != false {
		t.Fatalf("default open = %+v", m)
	}
	for _, title := range titles(m) {
		if strings.HasPrefix(title, "已完成") {
			t.Fatalf("default must exclude done: %v", titles(m))
		}
	}

	if m := call(map[string]any{"status": "done"}); m["total"] != 2 {
		t.Fatalf("status=done total = %v, want 2", m["total"])
	}
	if m := call(map[string]any{"includeDone": true}); m["total"] != 5 {
		t.Fatalf("includeDone=true total = %v, want 5", m["total"])
	}

	// 标题过滤：找历史「【逾期跟进】」只回命中项，且默认不含已完成的那条
	if got := titles(call(map[string]any{"query": "【逾期跟进】"})); len(got) != 1 || got[0] != "【逾期跟进】sdk 汇报" {
		t.Fatalf("query result = %v", got)
	}
	if got := titles(call(map[string]any{"query": "【逾期跟进】", "status": "all"})); len(got) != 2 {
		t.Fatalf("query+all result = %v", got)
	}

	// 翻页：limit=2 先取两条，offset=2 取剩下的，hasMore 随之变化
	first := call(map[string]any{"limit": 2})
	if first["returned"] != 2 || first["hasMore"] != true || first["total"] != 3 {
		t.Fatalf("page 1 = %+v", first)
	}
	second := call(map[string]any{"limit": 2, "offset": 2})
	if second["returned"] != 1 || second["hasMore"] != false || second["offset"] != 2 {
		t.Fatalf("page 2 = %+v", second)
	}
	// 非法 status 明确报错，不静默当成默认值
	if got := call(map[string]any{"status": "bad"}); got["error"] == nil {
		t.Fatalf("invalid status should fail: %+v", got)
	}
}

// create_task 的 status：默认待办；done 一次落成并置进度 100（与 update_task 改 done 同语义），
// 非法取值直接报错，不静默降级成待办。
func TestExecCreateTaskStatus(t *testing.T) {
	srv, d := newAIJobSaveTestServer(t)
	ctx := context.Background()
	orgID, err := d.EnsureOrg(ctx, "acme")
	if err != nil {
		t.Fatal(err)
	}
	uid, err := d.UpsertUser(ctx, orgID, "alice", "hash", db.RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}

	create := func(args map[string]any) (map[string]any, *db.TaskItem) {
		if args == nil {
			args = map[string]any{}
		}
		args["title"] = "写周报"
		out := srv.withToolContext(ctx, orgID, uid, func(ictx iris.Context) any {
			return execCreateTask(srv, ictx, args)
		})
		m, ok := out.(map[string]any)
		if !ok {
			t.Fatalf("unexpected result: %+v", out)
		}
		if m["error"] != nil {
			return m, nil
		}
		taskID, _ := m["taskId"].(string)
		task, exists, err := d.GetTaskByID(ctx, orgID, uid, taskID)
		if err != nil || !exists {
			t.Fatalf("get task %s: exists=%v err=%v", taskID, exists, err)
		}
		return m, &task
	}

	// 已完成：一次调用落地，进度置 100，回显 status
	if m, task := create(map[string]any{"status": "done"}); task == nil ||
		task.Status != "done" || task.Progress != 100 || m["status"] != "done" {
		t.Fatalf("status=done: m=%+v task=%+v", m, task)
	}
	// 不传：仍是待办
	if _, task := create(nil); task == nil || task.Status != "todo" || task.Progress != 0 {
		t.Fatalf("default status: %+v", task)
	}
	// 进行中
	if _, task := create(map[string]any{"status": "progress"}); task == nil || task.Status != "progress" {
		t.Fatalf("status=progress: %+v", task)
	}
	// 非法取值显式报错
	if m, task := create(map[string]any{"status": "finished"}); task != nil ||
		!strings.Contains(fmt.Sprint(m["error"]), "todo|progress|done") {
		t.Fatalf("invalid status should fail: %+v", m)
	}
}
