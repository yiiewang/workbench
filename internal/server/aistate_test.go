package server

import (
	"context"
	"strings"
	"testing"

	"github.com/kataras/iris/v12"
	"github.com/yiiewang/workbench/internal/db"
	"github.com/yiiewang/workbench/internal/pipeline"
)

// 状态前缀只描述调度：第几轮、什么状态；不再带内容（内容归 memories）
func TestStatePreamble(t *testing.T) {
	if got := statePreamble(nil); got != "" {
		t.Fatalf("nil state must yield empty preamble, got %q", got)
	}
	st := &db.JobState{Iteration: 3, Status: db.JobStateActive, LastRunAt: "2026-12-07 16:30:00"}
	got := statePreamble(st)
	for _, want := range []string{"第 4 轮", "上次 2026-12-07 16:30:00", "状态 active"} {
		if !strings.Contains(got, want) {
			t.Fatalf("preamble missing %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "进展正文") || strings.Contains(got, "update_state") {
		t.Fatalf("preamble must not carry content instructions:\n%s", got)
	}

	// done：明确提示不要再推进
	done := statePreamble(&db.JobState{Status: db.JobStateDone})
	if !strings.Contains(done, "目标已标记完成") {
		t.Fatalf("done preamble = %q", done)
	}
}

// 工具作用域：对话（JobID=0）看不到，任务里才有
func TestScheduledAgentToolsScoped(t *testing.T) {
	srv, _ := newAIJobSaveTestServer(t)

	chatTools := srv.scheduledAgentTools([]string{"query_activity"}, pipeline.NewRunContext(1, 2))
	for _, tl := range chatTools {
		if tl.Name == "update_state" {
			t.Fatal("update_state must not be offered in chat")
		}
	}

	rctx := pipeline.NewRunContext(1, 2)
	rctx.JobID = 42
	jobTools := srv.scheduledAgentTools([]string{"query_activity"}, rctx)
	found := false
	for _, tl := range jobTools {
		if tl.Name == "update_state" {
			found = true
		}
	}
	if !found {
		t.Fatal("update_state must be offered inside a job")
	}
}

// update_state 只改 status；无任务作用域时报错
func TestExecUpdateState(t *testing.T) {
	srv, d := newAIJobSaveTestServer(t)
	ctx := context.Background()
	orgID, err := d.EnsureOrg(ctx, "acme")
	if err != nil {
		t.Fatal(err)
	}
	userID, err := d.UpsertUser(ctx, orgID, "alice", "hash", db.RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}
	jobID, err := d.CreateAIJobWithSpec(ctx, orgID, userID, db.AIJobSpec{
		Name: "持续推进", TargetType: "pipeline",
		TargetJSON: `{"type":"pipeline","definition":{"steps":[]}}`,
	})
	if err != nil {
		t.Fatal(err)
	}

	// 没有任务作用域：直接报错
	srv.withToolContext(ctx, orgID, userID, func(ictx iris.Context) any {
		res, _ := execUpdateState(srv, ictx, map[string]any{"status": db.JobStatePaused}).(map[string]any)
		if msg, _ := res["error"].(string); !strings.Contains(msg, "只能在定时任务内使用") {
			t.Fatalf("error = %q", msg)
		}
		return nil
	})

	// 任务作用域：写入后可读回
	srv.withToolContext(ctx, orgID, userID, func(ictx iris.Context) any {
		ictx.Values().Set("jobID", jobID)
		res := execUpdateState(srv, ictx, map[string]any{"status": db.JobStatePaused})
		m, _ := res.(map[string]any)
		if ok, _ := m["ok"].(bool); !ok {
			t.Fatalf("update failed: %+v", m)
		}
		st, err := d.GetJobState(ctx, jobID)
		if err != nil || st == nil {
			t.Fatalf("state: %v %v", st, err)
		}
		if st.Status != db.JobStatePaused {
			t.Fatalf("status = %q", st.Status)
		}

		// 非法 status 被拒
		bad, _ := execUpdateState(srv, ictx, map[string]any{"status": "weird"}).(map[string]any)
		if msg, _ := bad["error"].(string); !strings.Contains(msg, "status") {
			t.Fatalf("bad status error = %q", msg)
		}

		// 不给 status：拒绝
		empty, _ := execUpdateState(srv, ictx, map[string]any{}).(map[string]any)
		if msg, _ := empty["error"].(string); !strings.Contains(msg, "status") {
			t.Fatalf("empty args error = %q", msg)
		}
		return nil
	})
}
