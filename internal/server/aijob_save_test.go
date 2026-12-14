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
	id, _, err := srv.saveAIJob(ctx, orgID, userID, body, 0, nil)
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
	updatedID, _, err := srv.saveAIJob(ctx, orgID, userID, &aiJobBody{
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
			_, _, err := srv.saveAIJob(ctx, orgID, userID, tc.body, tc.jobID, nil)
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
	_, _, err = srv.saveAIJob(ctx, orgID, userID, body, 0, func(db.AIJobWithOwner) error {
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
	id, _, err := srv.saveAIJob(ctx, orgID, aliceID, &aiJobBody{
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
	// 贴近真实场景：中文长 prompt 让单条完整定义超过工具结果上限（16 KB）
	longPrompt := strings.Repeat("分析今日行情并给出结论。", 600) // ~21 KB
	target := fmt.Sprintf(`{"type":"pipeline","definition":{"steps":[
		{"id":"run","uses":"llm","with":{"prompt":%q}},
		{"id":"send","uses":"tool/notify_user","with":{"subject":"收盘总结"}}]}}`, longPrompt)
	if len(target) <= aiToolMaxResult {
		t.Fatalf("test fixture must exceed the tool result limit, got %d", len(target))
	}
	id, _, err := srv.saveAIJob(ctx, orgID, aliceID, &aiJobBody{
		Name: "收盘总结", CronExpr: "10 15 * * 1-5", Target: json.RawMessage(target),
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
	if len(jobs) != 1 || jobs[0]["name"] != "收盘总结" {
		t.Fatalf("summary list = %+v", m)
	}
	if _, has := jobs[0]["target"]; has {
		t.Fatal("summary must not include the full target definition")
	}

	// 单条只给步骤骨架：能看出两步、各自 with 字段多大，但不含 prompt 原文
	detail := list(aliceID, map[string]any{"jobId": float64(id)})
	job, ok := detail["job"].(map[string]any)
	if !ok {
		t.Fatalf("single job detail = %+v", detail)
	}
	for _, banned := range []string{"target", "prompt"} {
		if _, has := job[banned]; has {
			t.Fatalf("skeleton must not carry %q: %+v", banned, job)
		}
	}
	steps, _ := job["steps"].([]map[string]any)
	if len(steps) != 2 || steps[0]["id"] != "run" || steps[1]["id"] != "send" {
		t.Fatalf("steps skeleton = %+v", steps)
	}
	with, _ := steps[0]["withBytes"].(map[string]int)
	if with["prompt"] != len(longPrompt) {
		t.Fatalf("withBytes.prompt = %v, want %d", with["prompt"], len(longPrompt))
	}
	if size := len(mustJSON(detail)); size > aiToolMaxResult {
		t.Fatalf("skeleton is %d bytes, still over the cap %d", size, aiToolMaxResult)
	}

	// 单步自身超限时也要结构化降级：骨架 + 字段字节数 + 下一步提示，不裸截断
	one := list(aliceID, map[string]any{"jobId": float64(id), "stepId": "run"})
	if one["truncated"] != true {
		t.Fatalf("oversized step should degrade: %+v", one)
	}
	step, _ := one["step"].(map[string]any)
	if _, has := step["with"]; has {
		t.Fatal("oversized step must fall back to skeleton")
	}
	if with, _ := step["withBytes"].(map[string]int); with["prompt"] != len(longPrompt) {
		t.Fatalf("withBytes.prompt = %v, want %d", with["prompt"], len(longPrompt))
	}
	if size := len(mustJSON(one)); size > aiToolMaxResult {
		t.Fatalf("degraded step is %d bytes, over the cap %d", size, aiToolMaxResult)
	}

	// 常规长度（~2.4 KB prompt）的单步能完整取到 prompt 原文
	shortPrompt := strings.Repeat("把结论写成三点。", 100)
	id2, _, err := srv.saveAIJob(ctx, orgID, aliceID, &aiJobBody{
		Name: "开盘快报", CronExpr: "30 9 * * 1-5",
		Target: json.RawMessage(fmt.Sprintf(`{"type":"pipeline","definition":{"steps":[
			{"id":"run","uses":"llm","with":{"prompt":%q}},
			{"id":"send","uses":"tool/notify_user","with":{"subject":"开盘快报"}}]}}`, shortPrompt)),
	}, 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	two := list(aliceID, map[string]any{"jobId": float64(id2), "stepId": "run"})
	gotStep, _ := two["step"].(map[string]any)
	gotWith, _ := gotStep["with"].(map[string]any)
	if gotWith["prompt"] != shortPrompt {
		t.Fatalf("step prompt mismatch: got %d bytes", len(fmt.Sprint(gotWith["prompt"])))
	}
	if size := len(mustJSON(two)); size > aiToolMaxResult {
		t.Fatalf("single step is %d bytes, over the cap %d", size, aiToolMaxResult)
	}
	if got := list(aliceID, map[string]any{"jobId": float64(id), "stepId": "nope"}); got["error"] == nil {
		t.Fatalf("unknown stepId should fail, got %+v", got)
	}

	// 别人的私有任务只能看到错误，不区分「不存在」与「无权限」
	if got := list(bobID, map[string]any{"jobId": float64(id)}); got["error"] == nil {
		t.Fatalf("cross-user read should fail, got %+v", got)
	}
}

// update_job 局部改 prompt：只动指定 llm 步，其余步骤与调度配置原样保留。
// 这条路径存在的意义是「不必先读出整段 Definition 再覆盖」——读出那步会被 4 KB 上限截断。
func TestExecUpdateAIJobStepPrompt(t *testing.T) {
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
	id, _, err := srv.saveAIJob(ctx, orgID, uid, &aiJobBody{
		Name: "开盘快报", CronExpr: "30 9 * * 1-5",
		Target: json.RawMessage(`{"type":"pipeline","definition":{"steps":[
			{"id":"run","uses":"llm","with":{"prompt":"旧提示词","tools":["search_files"]}},
			{"id":"send","uses":"tool/notify_user","with":{"subject":"开盘快报","body":"{{ steps.run.output }}"}}]}}`),
	}, 0, nil)
	if err != nil {
		t.Fatal(err)
	}

	call := func(args map[string]any) map[string]any {
		out := srv.withToolContext(ctx, orgID, uid, func(ictx iris.Context) any {
			return execUpdateAIJob(srv, ictx, args)
		})
		m, ok := out.(map[string]any)
		if !ok {
			t.Fatalf("unexpected tool result: %+v", out)
		}
		return m
	}
	reload := func() (db.AIJob, aiJobTarget) {
		cur, err := d.GetAIJob(ctx, orgID, uid, id)
		if err != nil || cur == nil {
			t.Fatalf("reload job: %v", err)
		}
		var tgt aiJobTarget
		if err := json.Unmarshal(cur.Target, &tgt); err != nil {
			t.Fatalf("parse target: %v", err)
		}
		return *cur, tgt
	}

	if got := call(map[string]any{"jobId": float64(id), "stepId": "run", "prompt": "新提示词"}); got["ok"] != true {
		t.Fatalf("update by stepId failed: %+v", got)
	}
	cur, tgt := reload()
	if len(tgt.Definition.Steps) != 2 {
		t.Fatalf("steps = %d, want 2", len(tgt.Definition.Steps))
	}
	if p, _ := tgt.Definition.Steps[0].With["prompt"].(string); p != "新提示词" {
		t.Fatalf("run prompt = %q", p)
	}
	if tools, _ := tgt.Definition.Steps[0].With["tools"].([]any); len(tools) != 1 {
		t.Fatalf("run 步的其它 with 字段不能丢: %+v", tgt.Definition.Steps[0].With)
	}
	send := tgt.Definition.Steps[1]
	if send.ID != "send" || send.With["subject"] != "开盘快报" || send.With["body"] != "{{ steps.run.output }}" {
		t.Fatalf("send 步必须原样保留: %+v", send)
	}
	if cur.Name != "开盘快报" || cur.CronExpr != "30 9 * * 1-5" || !cur.Enabled {
		t.Fatalf("调度配置被改动了: %+v", cur)
	}
	if cur.Prompt != "新提示词" {
		t.Fatalf("历史镜像列应同步为第一个 llm 步: %q", cur.Prompt)
	}

	// 非 llm 步没有 prompt 语义，应明确报错而不是静默写入
	if got := call(map[string]any{"jobId": float64(id), "stepId": "send", "prompt": "x"}); got["error"] == nil {
		t.Fatalf("non-llm step should be rejected: %+v", got)
	}
	// 不传 stepId 仍保持旧语义：改第一个 llm 步
	if got := call(map[string]any{"jobId": float64(id), "prompt": "再改一次"}); got["ok"] != true {
		t.Fatalf("update without stepId failed: %+v", got)
	}
	if _, tgt := reload(); tgt.Definition.Steps[0].With["prompt"] != "再改一次" {
		t.Fatalf("default step not updated: %+v", tgt.Definition.Steps[0].With)
	}
}
