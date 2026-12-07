package server

// 重复任务的 HTTP 写入回归：POST 携带 repeat → 落库 → 列表/详情下发；
// PATCH 显式传 null → 清空规则（证明「设了重复却被重置为不重复」不是服务端丢字段）。

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/yiiewang/workbench/internal/db"
)

func TestHandler_TaskRepeatCreatePatchAndClear(t *testing.T) {
	e, d, secret, _ := setupTestServer(t)
	tok := createUser(t, d, secret, "org1", "alice", "p")

	base := map[string]any{
		"id":            "r1",
		"title":         "非农一周提醒",
		"status":        "todo",
		"priority":      "high",
		"scheduled":     "2026-12-25",
		"due":           "2026-12-25",
		"scheduledTime": "20:00",
		"dueTime":       "21:00",
	}

	// 1. 创建带 repeat（monthly byDay + 提前 7 天）
	create := map[string]any{}
	for k, v := range base {
		create[k] = v
	}
	create["repeat"] = map[string]any{
		"freq":     "monthly",
		"interval": 1,
		"leadDays": 7,
		"byDay":    []any{map[string]any{"weekday": 5, "ordinal": 1}},
	}
	e.POST("/api/tasks/r1").WithHeader("Authorization", authHeader(tok)).
		WithJSON(map[string]any{"task": create, "baseRevision": 1}).
		Expect().Status(http.StatusOK)

	saved, exists, err := d.GetTaskByID(t.Context(), 1, 1, "r1")
	if err != nil || !exists {
		t.Fatalf("get task: exists=%v err=%v", exists, err)
	}
	if saved.Repeat == nil || saved.Repeat.Freq != "monthly" || saved.Repeat.LeadDays != 7 ||
		len(saved.Repeat.ByDay) != 1 || saved.Repeat.ByDay[0].Weekday != 5 {
		t.Fatalf("repeat after create = %+v", saved.Repeat)
	}

	// 2. 列表下发 repeat（前端据此显示「自定义」与 ↻）
	listTask := e.GET("/api/tasks").WithHeader("Authorization", authHeader(tok)).
		Expect().Status(http.StatusOK).JSON().Object().
		Value("data").Object().Value("orgs").Object().
		Value("1").Object().Value("1").Object().Value("tasks").Array().First().Object()
	repeatObj := listTask.Value("repeat").Object()
	repeatObj.Value("freq").String().IsEqual("monthly")
	repeatObj.Value("leadDays").Number().IsEqual(7)

	// 2b. 详情下发 repeat（编辑弹窗按 id 拉详情后回填「自定义」）
	detailRepeat := e.GET("/api/tasks/r1").WithHeader("Authorization", authHeader(tok)).
		Expect().Status(http.StatusOK).JSON().Object().
		Value("data").Object().Value("task").Object().Value("repeat").Object()
	detailRepeat.Value("freq").String().IsEqual("monthly")
	detailRepeat.Value("byDay").Array().First().Object().Value("ordinal").Number().IsEqual(1)

	// 3. PATCH 改规则 → 新规则生效
	patch := map[string]any{}
	for k, v := range base {
		patch[k] = v
	}
	patch["repeat"] = map[string]any{"freq": "weekly", "interval": 2}
	e.PATCH("/api/tasks/r1").WithHeader("Authorization", authHeader(tok)).
		WithJSON(map[string]any{"task": patch, "baseRevision": 2}).
		Expect().Status(http.StatusOK)

	saved, _, _ = d.GetTaskByID(t.Context(), 1, 1, "r1")
	if saved.Repeat == nil || saved.Repeat.Freq != "weekly" || saved.Repeat.Interval != 2 || saved.Repeat.LeadDays != 0 {
		t.Fatalf("repeat after patch = %+v", saved.Repeat)
	}

	// 4. PATCH 显式 null → 清空（用户在弹窗里选「不重复」）
	patch["repeat"] = nil
	e.PATCH("/api/tasks/r1").WithHeader("Authorization", authHeader(tok)).
		WithJSON(map[string]any{"task": patch, "baseRevision": 3}).
		Expect().Status(http.StatusOK)

	saved, _, _ = d.GetTaskByID(t.Context(), 1, 1, "r1")
	if saved.Repeat != nil {
		t.Fatalf("repeat after null patch = %+v, want nil", saved.Repeat)
	}
	var _ = db.TaskItem{}
}

// 删除范围：DELETE ?scope=after 删本条及以后、非法 scope 400、不存在 404。
func TestHandler_TaskDeleteScoped(t *testing.T) {
	e, d, secret, _ := setupTestServer(t)
	tok := createUser(t, d, secret, "org2", "bob", "p")

	orgID, err := d.EnsureOrg(context.Background(), "org2")
	if err != nil {
		t.Fatal(err)
	}
	userID, err := d.UpsertUser(context.Background(), orgID, "bob", "h", db.RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}
	rule := &db.RepeatRule{Freq: "daily"}
	rows := []db.TaskItem{
		{ID: "d1", Title: "系列首条", Status: "todo", Scheduled: "2026-12-01", Due: "2026-12-01", Repeat: rule},
		{ID: "d2", Title: "实例二", Status: "todo", Scheduled: "2026-12-02", Due: "2026-12-02", ParentTaskID: "d1", Repeat: rule},
		{ID: "d3", Title: "实例三", Status: "todo", Scheduled: "2026-12-03", Due: "2026-12-03", ParentTaskID: "d1", Repeat: rule},
	}
	for _, row := range rows {
		if _, err := d.AddTask(context.Background(), orgID, userID, row); err != nil {
			t.Fatal(err)
		}
	}

	rev := e.GET("/api/tasks").WithHeader("Authorization", authHeader(tok)).
		Expect().Status(http.StatusOK).JSON().Object().
		Value("data").Object().Value("orgs").Object().Value(fmt.Sprint(orgID)).Object().Value(fmt.Sprint(userID)).Object().
		Value("revision").Number().Raw()

	// 非法 scope
	e.DELETE("/api/tasks/d2").WithHeader("Authorization", authHeader(tok)).
		WithQuery("baseRevision", rev).WithQuery("scope", "all").
		Expect().Status(http.StatusBadRequest)

	// 不存在
	e.DELETE("/api/tasks/nope").WithHeader("Authorization", authHeader(tok)).
		WithQuery("baseRevision", rev).WithQuery("scope", "one").
		Expect().Status(http.StatusNotFound)

	// after：删 d2、d3
	res := e.DELETE("/api/tasks/d2").WithHeader("Authorization", authHeader(tok)).
		WithQuery("baseRevision", rev).WithQuery("scope", "after").
		Expect().Status(http.StatusOK).JSON().Object()
	res.Value("data").Object().Value("deleted").Number().IsEqual(2)
	rev2 := res.Value("data").Object().Value("revision").Number().Raw()

	// 只剩首条
	tasks := e.GET("/api/tasks").WithHeader("Authorization", authHeader(tok)).
		Expect().Status(http.StatusOK).JSON().Object().
		Value("data").Object().Value("orgs").Object().Value(fmt.Sprint(orgID)).Object().Value(fmt.Sprint(userID)).Object().
		Value("tasks").Array()
	tasks.Length().IsEqual(1)
	tasks.First().Object().Value("id").String().IsEqual("d1")
	_ = rev2
}
