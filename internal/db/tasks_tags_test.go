package db

import (
	"strconv"
	"testing"
)

// 标签字段（迁移 000008）：写入/读出/清空往返 + 列表 JSON 接口下发。
// 无标签必须归一为 nil（omitempty 不下发，保证空标签与旧版序列化一致）。
func TestTasks_TagsRoundTrip(t *testing.T) {
	t.Parallel()
	d := newTestDB(t)
	orgID, err := d.EnsureOrg(ctx(), "org-tags")
	if err != nil {
		t.Fatal(err)
	}
	userID, err := d.UpsertUser(ctx(), orgID, "alice", "h", RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := d.AddTask(ctx(), orgID, userID, TaskItem{ID: "t1", Title: "no tag", Status: "todo", SortOrder: 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := d.AddTask(ctx(), orgID, userID, TaskItem{
		ID: "t2", Title: "tagged", Status: "todo", SortOrder: 2,
		Tags: []string{"pipeline", "移动端"},
	}); err != nil {
		t.Fatal(err)
	}

	list, err := d.GetTasks(ctx(), orgID, userID)
	if err != nil {
		t.Fatal(err)
	}
	byID := make(map[string]TaskItem, len(list))
	for _, it := range list {
		byID[string(it.ID)] = it
	}
	if got := byID["t1"].Tags; got != nil {
		t.Fatalf("t1 tags = %v, want nil", got)
	}
	if got := byID["t2"].Tags; len(got) != 2 || got[0] != "pipeline" || got[1] != "移动端" {
		t.Fatalf("t2 tags = %v", got)
	}

	// 更新为单个标签
	if _, err := d.UpdateTask(ctx(), orgID, userID, TaskItem{
		ID: "t2", Title: "tagged", Status: "todo", SortOrder: 2, Tags: []string{"内容"},
	}); err != nil {
		t.Fatal(err)
	}
	one, ok, err := d.GetTaskByID(ctx(), orgID, userID, "t2")
	if err != nil || !ok {
		t.Fatalf("get task: ok=%v err=%v", ok, err)
	}
	if len(one.Tags) != 1 || one.Tags[0] != "内容" {
		t.Fatalf("after update tags = %v", one.Tags)
	}

	// 清空标签 → nil
	if _, err := d.UpdateTask(ctx(), orgID, userID, TaskItem{
		ID: "t2", Title: "tagged", Status: "todo", SortOrder: 2, Tags: nil,
	}); err != nil {
		t.Fatal(err)
	}
	one, _, err = d.GetTaskByID(ctx(), orgID, userID, "t2")
	if err != nil {
		t.Fatal(err)
	}
	if one.Tags != nil {
		t.Fatalf("cleared tags = %v, want nil", one.Tags)
	}

	// 列表 JSON 接口（GET /api/tasks 数据源）同样带标签
	if _, err := d.UpdateTask(ctx(), orgID, userID, TaskItem{
		ID: "t2", Title: "tagged", Status: "todo", SortOrder: 2, Tags: []string{"pipeline"},
	}); err != nil {
		t.Fatal(err)
	}
	payload, err := d.GetTasksJSONByOwner(ctx(), orgID, userID)
	if err != nil {
		t.Fatal(err)
	}
	orgs := payload["orgs"].(map[string]map[string]interface{})
	userData := orgs[strconv.FormatInt(orgID, 10)][strconv.FormatInt(userID, 10)].(map[string]interface{})
	tasks := userData["tasks"].([]TaskItem)
	found := false
	for _, it := range tasks {
		if string(it.ID) == "t2" {
			found = true
			if len(it.Tags) != 1 || it.Tags[0] != "pipeline" {
				t.Fatalf("json payload tags = %v", it.Tags)
			}
		}
	}
	if !found {
		t.Fatal("t2 missing from GetTasksJSONByOwner payload")
	}
}
