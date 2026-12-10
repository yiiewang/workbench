package server

import (
	"context"
	"net/http"
	"testing"

	"github.com/kataras/iris/v12"
	"github.com/yiiewang/workbench/internal/db"
)

// 任务抄送：保存时归一化（去重/剔除本人）+ 同组织校验 + 缺省字段保留
func TestHandler_TaskCC(t *testing.T) {
	e, d, secret, _ := setupTestServer(t)
	tok := createUser(t, d, secret, "org1", "alice", "p") // alice id=1
	ctx := context.Background()
	orgID, _ := d.EnsureOrg(ctx, "org1")
	bobID, err := d.CreateUser(ctx, orgID, "bob", "", "bob@example.com", "h", db.RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}
	org2, _ := d.EnsureOrg(ctx, "org2")
	daveID, err := d.CreateUser(ctx, org2, "dave", "", "dave@example.com", "h", db.RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}

	// 创建：cc 含重复与本人 id，应归一化为 [bob]
	e.POST("/api/tasks/t1").WithHeader("Authorization", authHeader(tok)).
		WithJSON(map[string]any{
			"task": map[string]any{
				"id": "t1", "title": "x", "status": "todo", "sortOrder": 1,
				"cc": []int64{2, 2, 1},
			},
			"baseRevision": 1,
		}).Expect().Status(http.StatusOK)
	task, exists, err := d.GetTaskByID(ctx, orgID, 1, "t1")
	if err != nil || !exists {
		t.Fatalf("get task: %v %v", exists, err)
	}
	if len(task.CC) != 1 || task.CC[0] != bobID {
		t.Fatalf("cc after create = %v (want [%d])", task.CC, bobID)
	}

	// 跨组织成员 → 400
	e.PATCH("/api/tasks/t1").WithHeader("Authorization", authHeader(tok)).
		WithJSON(map[string]any{
			"task":         map[string]any{"id": "t1", "title": "x", "status": "todo", "sortOrder": 1, "cc": []int64{daveID}},
			"baseRevision": 2,
		}).Expect().Status(http.StatusBadRequest)

	// PATCH 不带 cc（快捷改状态）→ 保留既有抄送
	e.PATCH("/api/tasks/t1").WithHeader("Authorization", authHeader(tok)).
		WithJSON(map[string]any{
			"task":         map[string]any{"id": "t1", "title": "x", "status": "progress", "sortOrder": 1},
			"baseRevision": 2,
		}).Expect().Status(http.StatusOK)
	task, _, err = d.GetTaskByID(ctx, orgID, 1, "t1")
	if err != nil {
		t.Fatal(err)
	}
	if len(task.CC) != 1 || task.CC[0] != bobID {
		t.Fatalf("cc after quick patch = %v", task.CC)
	}
}

// list_tasks 必须能看见抄送：否则模型只能凭界面描述猜 cc 当前值，
// "清空 / 改抄送"这类操作等于盲改（实测对话里就出现过这种回答）。
func TestExecListTasksExposesCC(t *testing.T) {
	srv, d := newAIJobSaveTestServer(t)
	ctx := context.Background()
	orgID, _ := d.EnsureOrg(ctx, "acme")
	userID, _ := d.UpsertUser(ctx, orgID, "alice", "hash", db.RoleIDUser)
	bobID, err := d.CreateUser(ctx, orgID, "bob", "", "bob@example.com", "h", db.RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := d.AddTask(ctx, orgID, userID, db.TaskItem{
		ID: "t1", Title: "宇树解禁", Status: "todo", Priority: "medium", CC: []int64{bobID},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := d.AddTask(ctx, orgID, userID, db.TaskItem{
		ID: "t2", Title: "无抄送任务", Status: "todo", Priority: "medium",
	}); err != nil {
		t.Fatal(err)
	}

	srv.withToolContext(ctx, orgID, userID, func(ictx iris.Context) any {
		res, _ := execListTasks(srv, ictx, map[string]any{"query": "解禁"}).(map[string]any)
		list, _ := res["tasks"].([]map[string]any)
		if len(list) != 1 {
			t.Fatalf("tasks = %+v", res)
		}
		cc, ok := list[0]["cc"].([]int64)
		if !ok || len(cc) != 1 || cc[0] != bobID {
			t.Fatalf("cc = %#v, want [%d]", list[0]["cc"], bobID)
		}

		// 没有抄送的任务不出现 cc 字段（空数组白占工具结果长度）
		res, _ = execListTasks(srv, ictx, map[string]any{"query": "无抄送"}).(map[string]any)
		list, _ = res["tasks"].([]map[string]any)
		if len(list) != 1 {
			t.Fatalf("tasks = %+v", res)
		}
		if _, has := list[0]["cc"]; has {
			t.Fatalf("empty cc must be omitted: %+v", list[0])
		}
		return nil
	})
}

// 抄送数量上限：超过 10 人保存前就拒绝（11 人走上限分支，不查 db）
func TestValidateTaskCCMax(t *testing.T) {
	s, _ := newAIJobSaveTestServer(t)
	ids := make([]int64, 0, 11)
	for i := int64(1); i <= 11; i++ {
		ids = append(ids, i)
	}
	if err := s.validateTaskCC(context.Background(), 1, 99, ids); err == nil {
		t.Fatal("11 cc ids must be rejected")
	}
}
