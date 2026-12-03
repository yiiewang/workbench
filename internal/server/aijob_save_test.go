package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/httptest"
	"github.com/yiiewang/workbench/internal/config"
	"github.com/yiiewang/workbench/internal/db"
)

// newAIJobSaveTestServer 构建只用于 saveAIJob 单测的 Server（临时 DB + 临时静态目录）。
// DB 目录手动创建，避免异步访问日志 goroutine 占用 WAL 导致 t.TempDir 清理失败。
func newAIJobSaveTestServer(t *testing.T) (*Server, *db.DB) {
	t.Helper()
	dbDir, err := os.MkdirTemp("", "wbsave")
	if err != nil {
		t.Fatal(err)
	}
	d, err := db.Open(filepath.Join(dbDir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = d.Close()
		time.Sleep(10 * time.Millisecond)
		_ = os.RemoveAll(dbDir)
	})
	cfg := config.DefaultConfig()
	cfg.Server.StaticDir = t.TempDir()
	srv, err := New(d, cfg, []byte("test-secret-key"), filepath.Join(t.TempDir(), "access.log"))
	if err != nil {
		t.Fatalf("new server: %v", err)
	}
	return srv, d
}

func TestSaveAIJobCreateThenUpdate(t *testing.T) {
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

	body := &aiJobBody{
		Name:     "日报",
		CronExpr: "0 9 * * *",
		Target:   json.RawMessage(`{"type":"pipeline","definition":{"steps":[{"id":"s1","uses":"llm","with":{"prompt":"写日报"}}]}}`),
	}
	id, err := srv.saveAIJob(ctx, orgID, userID, body, 0, nil)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if id <= 0 {
		t.Fatalf("create returned id %d", id)
	}

	job, err := d.GetAIJob(ctx, orgID, userID, id)
	if err != nil || job == nil {
		t.Fatalf("get created job: %v, nil=%v", err, job == nil)
	}
	if job.Name != "日报" {
		t.Fatalf("job name = %q", job.Name)
	}
	triggers, err := d.ListCronTriggers(ctx, orgID, userID, "job", id, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(triggers) != 1 || triggers[0].CronExpr != "0 9 * * *" {
		t.Fatalf("triggers after create = %+v", triggers)
	}

	// 更新：同一任务不应新增第二条 trigger
	updatedID, err := srv.saveAIJob(ctx, orgID, userID, &aiJobBody{
		Name:     "周报",
		CronExpr: "0 10 * * 1",
		Target:   json.RawMessage(`{"type":"pipeline","definition":{"steps":[{"id":"s1","uses":"llm","with":{"prompt":"写周报"}}]}}`),
	}, id, nil)
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updatedID != id {
		t.Fatalf("update returned id %d, want %d", updatedID, id)
	}
	job, err = d.GetAIJob(ctx, orgID, userID, id)
	if err != nil || job == nil {
		t.Fatalf("get updated job: %v", err)
	}
	if job.Name != "周报" {
		t.Fatalf("job name after update = %q", job.Name)
	}
	triggers, err = d.ListCronTriggers(ctx, orgID, userID, "job", id, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(triggers) != 1 || triggers[0].CronExpr != "0 10 * * 1" {
		t.Fatalf("triggers after update = %+v", triggers)
	}
}

func TestSaveAIJobErrors(t *testing.T) {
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
	validTarget := json.RawMessage(`{"type":"pipeline","definition":{"steps":[{"id":"s1","uses":"llm","with":{"prompt":"x"}}]}}`)

	tests := []struct {
		name  string
		body  *aiJobBody
		jobID int64
		want  int // 期望的 HTTP 状态语义
	}{
		{"missing name", &aiJobBody{CronExpr: "0 9 * * *"}, 0, 400},
		{"invalid cron", &aiJobBody{Name: "x", CronExpr: "bad"}, 0, 400},
		{"missing target and prompt", &aiJobBody{Name: "x", CronExpr: "0 9 * * *"}, 0, 400},
		{"update unknown job", &aiJobBody{Name: "x", CronExpr: "0 9 * * *", Target: validTarget}, 9999, 404},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := srv.saveAIJob(ctx, orgID, userID, tc.body, tc.jobID, nil)
			var se *aiJobSaveError
			if !errors.As(err, &se) {
				t.Fatalf("want *aiJobSaveError, got %v", err)
			}
			if se.status != tc.want {
				t.Fatalf("status = %d, want %d (msg=%q)", se.status, tc.want, se.msg)
			}
		})
	}
}

func TestSaveAIJobPreflightRejects(t *testing.T) {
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

	body := &aiJobBody{
		Name:     "日报",
		CronExpr: "0 9 * * *",
		Target:   json.RawMessage(`{"type":"pipeline","definition":{"steps":[{"id":"s1","uses":"llm","with":{"prompt":"x"}}]}}`),
	}
	_, err = srv.saveAIJob(ctx, orgID, userID, body, 0, func(db.AIJobWithOwner) error {
		return errors.New("target not runnable")
	})
	var se *aiJobSaveError
	if !errors.As(err, &se) || se.status != 400 {
		t.Fatalf("want 400 aiJobSaveError, got %v", err)
	}
	// 预检失败不应落库
	jobs, err := d.ListAIJobs(ctx, orgID, userID)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 0 {
		t.Fatalf("preflight failure should not persist job, got %d", len(jobs))
	}
}

// GET /api/jobs/{id}：列表只给摘要，完整 Definition 单独查这一条；
// 归属规则同 /jobs/{id}/runs（全局任务同 org 可读，私有任务仅归属人）。
func TestHandleAIJobGetOwnership(t *testing.T) {
	srv, d := newAIJobSaveTestServer(t)
	e := httptest.New(t, srv.App())
	secret := []byte("test-secret-key")
	ctx := context.Background()

	orgID, err := d.EnsureOrg(ctx, "acme")
	if err != nil {
		t.Fatal(err)
	}
	aliceID, err := d.UpsertUser(ctx, orgID, "alice", "hash", db.RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}
	bobID, err := d.UpsertUser(ctx, orgID, "bob", "hash", db.RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}
	id, err := srv.saveAIJob(ctx, orgID, aliceID, &aiJobBody{
		Name:     "日报",
		CronExpr: "0 9 * * *",
		Target:   json.RawMessage(`{"type":"pipeline","definition":{"steps":[{"id":"s1","uses":"llm","with":{"prompt":"写日报"}}]}}`),
	}, 0, nil)
	if err != nil {
		t.Fatal(err)
	}

	alice := authHeader(GenerateToken(aliceID, secret, 30))
	raw := readTestBody(t, e.GET(fmt.Sprintf("/api/jobs/%d", id)).
		WithHeader("Authorization", alice).Expect().Status(http.StatusOK).Raw())
	if !strings.Contains(raw, "写日报") || !strings.Contains(raw, "s1") {
		t.Fatalf("detail should carry full definition, got %s", raw)
	}

	bob := authHeader(GenerateToken(bobID, secret, 30))
	e.GET(fmt.Sprintf("/api/jobs/%d", id)).
		WithHeader("Authorization", bob).Expect().Status(http.StatusNotFound)
	e.GET("/api/jobs/999999").
		WithHeader("Authorization", alice).Expect().Status(http.StatusNotFound)
}

// list_jobs：默认摘要（不含 target 全文），jobId 才返回完整定义。
func TestExecListAIJobsSummaryAndSingle(t *testing.T) {
	srv, d := newAIJobSaveTestServer(t)
	ctx := context.Background()
	orgID, err := d.EnsureOrg(ctx, "acme")
	if err != nil {
		t.Fatal(err)
	}
	aliceID, err := d.UpsertUser(ctx, orgID, "alice", "hash", db.RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}
	bobID, err := d.UpsertUser(ctx, orgID, "bob", "hash", db.RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}
	id, err := srv.saveAIJob(ctx, orgID, aliceID, &aiJobBody{
		Name:     "开盘快报",
		CronExpr: "0 9 * * *",
		Target:   json.RawMessage(`{"type":"pipeline","definition":{"steps":[{"id":"s1","uses":"llm","with":{"prompt":"写快报"}}]}}`),
	}, 0, nil)
	if err != nil {
		t.Fatal(err)
	}

	list := func(userID int64, args map[string]any) map[string]any {
		out := srv.withToolContext(ctx, orgID, userID, func(ictx iris.Context) any {
			return execListAIJobs(srv, ictx, args)
		})
		m, ok := out.(map[string]any)
		if !ok {
			t.Fatalf("unexpected tool result: %+v", out)
		}
		return m
	}

	m := list(aliceID, map[string]any{})
	jobs, _ := m["jobs"].([]map[string]any)
	if len(jobs) != 1 || jobs[0]["name"] != "开盘快报" {
		t.Fatalf("summary list = %+v", m)
	}
	if _, has := jobs[0]["target"]; has {
		t.Fatal("summary must not include the full target definition")
	}

	detail := list(aliceID, map[string]any{"jobId": float64(id)})
	job, ok := detail["job"].(map[string]any)
	if !ok || job["target"] == nil || !strings.Contains(string(mustJSON(job["target"])), "写快报") {
		t.Fatalf("single job detail = %+v", detail)
	}

	// 别人的私有任务只能看到错误，不区分「不存在」与「无权限」
	if got := list(bobID, map[string]any{"jobId": float64(id)}); got["error"] == nil {
		t.Fatalf("cross-user read should fail, got %+v", got)
	}
}
