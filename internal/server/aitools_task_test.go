package server

// create_task 时间窗默认值：未给开始取当前时刻、未给截止取开始 + 1 小时（跨零点顺延）。

import (
	"context"
	"fmt"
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

	// 没设结束条件 → 明确提示「会一直生成」，避免模型把 due 当成系列结束
	open := srv.withToolContext(ctx, orgID, uid, func(ictx iris.Context) any {
		return execCreateTask(srv, ictx, map[string]any{
			"title":  "每工作日提醒",
			"due":    "2026-12-11",
			"repeat": map[string]any{"freq": "weekdays"},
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

	bad := srv.withToolContext(ctx, orgID, uid, func(ictx iris.Context) any {
		return execCreateTask(srv, ictx, map[string]any{
			"title":  "bad repeat",
			"repeat": map[string]any{"freq": "monthly", "byDay": []any{map[string]any{"weekday": float64(9)}}},
		})
	})
	if bm, ok := bad.(map[string]any); !ok || bm["error"] == nil {
		t.Fatalf("invalid weekday should fail: %+v", bad)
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
