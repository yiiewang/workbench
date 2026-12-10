package server

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/kataras/iris/v12"
	"github.com/yiiewang/workbench/internal/db"
	"github.com/yiiewang/workbench/internal/pipeline"
)

// 四个工具必须真在工具表里（历史上 query_activity 就栽在"没注册"上）
func TestMemoryToolsRegistered(t *testing.T) {
	srv, _ := newAIJobSaveTestServer(t)
	for _, name := range []string{"remember", "update_memory", "recall", "forget"} {
		if srv.aiToolByName(name) == nil {
			t.Fatalf("%s must be registered", name)
		}
	}
	def := pipeline.Definition{
		Name: "每日观察",
		Steps: []pipeline.Step{{
			ID: "observe", Uses: "llm",
			With: map[string]any{"tools": []any{"query_activity", "remember", "update_memory", "recall"}, "prompt": "x"},
		}},
	}
	if err := srv.validateAIJobDefinition(def); err != nil {
		t.Fatalf("definition with memory tools must pass validation: %v", err)
	}
}

// 三个人工工具串起来：写 → 查 → 删；对话与任务写的是同一张表
func TestRememberRecallForget(t *testing.T) {
	srv, d := newAIJobSaveTestServer(t)
	ctx := context.Background()
	orgID, _ := d.EnsureOrg(ctx, "acme")
	userID, _ := d.UpsertUser(ctx, orgID, "alice", "hash", db.RoleIDUser)

	srv.withToolContext(ctx, orgID, userID, func(ictx iris.Context) any {
		res, _ := execRemember(srv, ictx, map[string]any{
			"content": "用户偏好中文回复，不要 emoji",
			"kind":    "preference",
			"tags":    []any{"偏好"},
		}).(map[string]any)
		if ok, _ := res["ok"].(bool); !ok {
			t.Fatalf("remember failed: %+v", res)
		}
		return nil
	})

	n, _ := d.CountMemories(ctx, orgID, userID)
	if n != 1 {
		t.Fatalf("count = %d", n)
	}

	var memID int64
	srv.withToolContext(ctx, orgID, userID, func(ictx iris.Context) any {
		res, _ := execRecall(srv, ictx, map[string]any{"query": "中文"}).(map[string]any)
		list, _ := res["memories"].([]map[string]any)
		if len(list) != 1 || !strings.Contains(list[0]["content"].(string), "中文") {
			t.Fatalf("recall = %+v", res)
		}
		memID = list[0]["id"].(int64)
		return nil
	})

	// 任务作用域写入：source 记为 job
	srv.withToolContext(ctx, orgID, userID, func(ictx iris.Context) any {
		ictx.Values().Set("jobID", int64(7))
		execRemember(srv, ictx, map[string]any{"content": "观察任务发现索引重建连续失败两次"})
		return nil
	})
	if n, _ := d.CountMemories(ctx, orgID, userID); n != 2 {
		t.Fatalf("job write not shared: count = %d", n)
	}

	srv.withToolContext(ctx, orgID, userID, func(ictx iris.Context) any {
		res, _ := execForget(srv, ictx, map[string]any{"id": memID}).(map[string]any)
		if ok, _ := res["ok"].(bool); !ok {
			t.Fatalf("forget failed: %+v", res)
		}
		// 删不存在的：报 memory not found，而不是静默成功
		again, _ := execForget(srv, ictx, map[string]any{"id": memID}).(map[string]any)
		if msg, _ := again["error"].(string); msg != "memory not found" {
			t.Fatalf("second forget = %+v", again)
		}
		return nil
	})
}

// 改写：换措辞/补标签/升 pinned 走 update_memory；撞上另一条同一句话时报重复而不是静默合并
func TestUpdateMemory(t *testing.T) {
	srv, d := newAIJobSaveTestServer(t)
	ctx := context.Background()
	orgID, _ := d.EnsureOrg(ctx, "acme")
	userID, _ := d.UpsertUser(ctx, orgID, "alice", "hash", db.RoleIDUser)

	srv.withToolContext(ctx, orgID, userID, func(ictx iris.Context) any {
		res, _ := execRemember(srv, ictx, map[string]any{
			"content": "周报每周五发，用 Markdown",
			"kind":    "preference",
		}).(map[string]any)
		if ok, _ := res["ok"].(bool); !ok {
			t.Fatalf("remember failed: %+v", res)
		}
		return nil
	})
	items, _ := d.SearchMemories(ctx, orgID, userID, "周报", 8)
	if len(items) != 1 {
		t.Fatalf("seed memories = %+v", items)
	}
	id := items[0].ID

	// 部分更新：只传 content，其余字段不动
	srv.withToolContext(ctx, orgID, userID, func(ictx iris.Context) any {
		res, _ := execUpdateMemory(srv, ictx, map[string]any{
			"id":      id,
			"content": "周报每周四发，用 Markdown",
			"tags":    []any{"周报", "格式"},
		}).(map[string]any)
		if ok, _ := res["ok"].(bool); !ok {
			t.Fatalf("update failed: %+v", res)
		}
		return nil
	})
	m, err := d.GetMemory(ctx, orgID, userID, id)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(m.Content, "周四") || m.Kind != "preference" {
		t.Fatalf("updated = %+v", m)
	}
	if len(m.Tags) != 2 {
		t.Fatalf("tags = %+v", m.Tags)
	}
	if n, _ := d.CountMemories(ctx, orgID, userID); n != 1 {
		t.Fatalf("update must not create a new row: count = %d", n)
	}

	// pinned 单独改：进了每轮注入
	srv.withToolContext(ctx, orgID, userID, func(ictx iris.Context) any {
		execUpdateMemory(srv, ictx, map[string]any{"id": id, "pinned": true})
		return nil
	})
	if m, _ = d.GetMemory(ctx, orgID, userID, id); !m.Pinned {
		t.Fatal("pinned not applied")
	}
	if pre := srv.memoryPreamble(ctx, orgID, userID, "毫不相关的问句"); !strings.Contains(pre, "[重要] ") {
		t.Fatalf("pinned memory must be injected every turn: %q", pre)
	}

	// 写成另一条的同一句话：报重复并给出对方 id，且两行都还在
	other, _ := d.AddMemory(ctx, orgID, userID, db.Memory{Content: "部署走 Makefile"})
	var dupID int64
	srv.withToolContext(ctx, orgID, userID, func(ictx iris.Context) any {
		res, _ := execUpdateMemory(srv, ictx, map[string]any{"id": id, "content": "部署走 Makefile"}).(map[string]any)
		msg, _ := res["error"].(string)
		if !strings.Contains(msg, fmt.Sprintf("id=%d", other)) {
			t.Fatalf("duplicate update = %+v", res)
		}
		dupID = other
		return nil
	})
	if n, _ := d.CountMemories(ctx, orgID, userID); n != 2 {
		t.Fatalf("duplicate update must not merge silently: count = %d (other=%d)", n, dupID)
	}

	// 别人的记忆改不动；不存在的报 not found
	otherUser, _ := d.UpsertUser(ctx, orgID, "bob", "hash", db.RoleIDUser)
	srv.withToolContext(ctx, orgID, otherUser, func(ictx iris.Context) any {
		res, _ := execUpdateMemory(srv, ictx, map[string]any{"id": id, "content": "被改了"}).(map[string]any)
		if msg, _ := res["error"].(string); msg != "memory not found" {
			t.Fatalf("cross-user update = %+v", res)
		}
		return nil
	})
}

// 注入：对话与任务读到的是同一批记忆（一套 memory）
func TestMemoryPreambleSharedByChatAndJob(t *testing.T) {
	srv, d := newAIJobSaveTestServer(t)
	ctx := context.Background()
	orgID, _ := d.EnsureOrg(ctx, "acme")
	userID, _ := d.UpsertUser(ctx, orgID, "alice", "hash", db.RoleIDUser)

	jobID, err := d.CreateAIJobWithSpec(ctx, orgID, userID, db.AIJobSpec{
		Name: "每日观察", TargetType: "pipeline",
		TargetJSON: `{"type":"pipeline","definition":{"steps":[]}}`,
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := d.AddMemory(ctx, orgID, userID, db.Memory{
		Content: "用户在准备一周两次的周报", Kind: "fact",
	}); err != nil {
		t.Fatal(err)
	}

	// 对话侧：任意 query 都能带上（空 query 取最近）
	chat := srv.memoryPreamble(ctx, orgID, userID, "")
	if !strings.Contains(chat, "周报") {
		t.Fatalf("chat preamble = %q", chat)
	}

	// 任务侧：与对话同一张表
	job := srv.jobContextPreamble(ctx, jobID)
	if !strings.Contains(job, "周报") {
		t.Fatalf("job preamble = %q", job)
	}

	// 没有记忆时返回空串，不占 prompt
	otherUser, _ := d.UpsertUser(ctx, orgID, "bob", "hash", db.RoleIDUser)
	if got := srv.memoryPreamble(ctx, orgID, otherUser, ""); got != "" {
		t.Fatalf("empty memory should yield empty preamble, got %q", got)
	}
}
