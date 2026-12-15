package server

// 编排装配单测：合成 iris.Context 的身份注入、三类执行器的授权边界、
// 站内 API 自请求、工具注册与参数校验。

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/kataras/iris/v12"
	"github.com/yiiewang/workbench/internal/db"
	"github.com/yiiewang/workbench/internal/pipeline"
)

func TestWithToolContext(t *testing.T) {
	app := iris.New()
	if err := app.Build(); err != nil {
		t.Fatal(err)
	}
	s := &Server{app: app}
	got := s.withToolContext(context.Background(), 7, 42, func(ictx iris.Context) any {
		return map[string]any{
			"org":  currentOrgID(ictx),
			"user": currentUserID(ictx),
			"err":  ictx.Request().Context().Err(),
		}
	})
	m, ok := got.(map[string]any)
	if !ok || m["org"] != int64(7) || m["user"] != int64(42) || m["err"] != nil {
		t.Fatalf("synthetic context mismatch: %+v", got)
	}
}

func TestRunPipelineToolRegistered(t *testing.T) {
	s := &Server{}
	tool := s.aiToolByName("run_pipeline")
	if tool == nil || !tool.NeedApproval {
		t.Fatal("run_pipeline must be registered and require one approval for the whole flow")
	}
}

func TestExecPipelineToolRequiresAllowWrite(t *testing.T) {
	s := &Server{app: iris.New()}
	_, err := s.execPipelineTool(context.Background(), "reindex_files", nil,
		pipeline.Definition{}, pipeline.NewRunContext(1, 2))
	if err == nil || !strings.Contains(err.Error(), "allowWrite") {
		t.Fatalf("write tool should require allowWrite, got %v", err)
	}
	if _, err := s.execPipelineTool(context.Background(), "no_such_tool", nil,
		pipeline.Definition{}, pipeline.NewRunContext(1, 2)); err == nil {
		t.Fatal("unknown tool should fail")
	}
}

// with.path 插值后的形态校验：`..` / `://` / 空白字符与 api 步骤同规则，
// 在进入工具（碰文件系统）之前就拒绝。
func TestPipelineFilePathGuard(t *testing.T) {
	s := &Server{app: iris.New()}
	rctx := pipeline.NewRunContext(1, 2)
	def := pipeline.Definition{AllowWrite: []string{"write_file"}}
	for _, tc := range []struct{ tool, path string }{
		{"write_file", "/notes/../secret.md"},
		{"write_file", "http://evil.example/x.md"},
		{"write_file", "/notes/a b.md"},
		{"read_file", "/notes/../../etc/passwd"},
	} {
		_, err := s.execPipelineTool(context.Background(), tc.tool,
			map[string]any{"path": tc.path, "content": "x"}, def, rctx)
		if err == nil || !strings.Contains(err.Error(), "invalid file path") {
			t.Errorf("%s %q: err=%v", tc.tool, tc.path, err)
		}
	}
}

// with.path 的 per-run 命名空间 + 沙箱（端到端）：插值后的路径落在当前用户根下的
// /notes/<场景>/<date>/<runId>.md，两次运行互不覆盖；`..` / `://` / 空白字符在执行前
// 拒绝，不会落盘。
func TestPipelineFileNamespaceAndSandbox(t *testing.T) {
	srv, d := newAIJobSaveTestServer(t)
	if err := srv.App().Build(); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	orgID, err := d.EnsureOrg(ctx, "acme")
	if err != nil {
		t.Fatal(err)
	}
	userID, err := d.UpsertUser(ctx, orgID, "alice", "hash", db.RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}

	run := func(runID string, day int, path string) (pipeline.StepResult, error) {
		def := pipeline.Definition{
			AllowWrite: []string{"write_file"},
			Steps: []pipeline.Step{{ID: "persist", Uses: "tool/write_file",
				With: map[string]any{"path": path, "content": "run=" + runID}}},
		}
		rctx := pipeline.NewRunContext(orgID, userID)
		rctx.RunID = runID
		rctx.StartedAt = time.Date(2026, 12, day, 14, 0, 0, 0, time.Local)
		runner := pipeline.NewRunner(func(c context.Context, _, _, name string, args map[string]any, rc *pipeline.RunContext) (any, error) {
			return srv.execPipelineTool(c, name, args, def, rc)
		}, nil)
		results, err := runner.Run(ctx, def, rctx)
		if len(results) == 0 {
			return pipeline.StepResult{}, err
		}
		return results[0], err
	}

	const tpl = "/notes/force/{{ run.date }}/{{ run.id }}.md"
	root := filepath.Join(srv.serDirAbs, "acme", "alice")
	for _, c := range []struct {
		id   string
		day  int
		want string
	}{
		{"run-a", 16, "notes/force/2026-12-16/run-a.md"},
		{"run-b", 18, "notes/force/2026-12-18/run-b.md"},
	} {
		res, err := run(c.id, c.day, tpl)
		if err != nil {
			t.Fatalf("%s: %v", c.id, err)
		}
		if res.Status != "ok" {
			t.Fatalf("%s: %+v", c.id, res)
		}
		body, err := os.ReadFile(filepath.Join(root, c.want))
		if err != nil || string(body) != "run="+c.id {
			t.Fatalf("%s: file=%q err=%v", c.id, body, err)
		}
	}

	// 沙箱规则与 api/<rel> 一致：执行前拒绝，不会写到 /notes 之外
	for _, bad := range []string{"/notes/../escape.md", "http://evil.example/x.md", "/notes/a b.md"} {
		res, err := run("run-bad", 16, bad)
		if err == nil || !strings.Contains(err.Error(), "invalid file path") {
			t.Fatalf("%q: err=%v", bad, err)
		}
		if res.Status != "failed" {
			t.Fatalf("%q: %+v", bad, res)
		}
	}
	if _, err := os.Stat(filepath.Join(srv.serDirAbs, "acme", "escape.md")); err == nil {
		t.Fatal("sandbox escape must not create files outside the user root")
	}
}

func TestExecPipelineAPIPathGuard(t *testing.T) {
	s := &Server{app: iris.New()}
	_, err := s.execPipelineAPI(context.Background(), "../secret", nil,
		pipeline.Definition{}, pipeline.NewRunContext(1, 2))
	if err == nil || !strings.Contains(err.Error(), "invalid api path") {
		t.Fatalf("path escape should be rejected, got %v", err)
	}
	_, err = s.execPipelineAPI(context.Background(), "tasks", map[string]any{"method": "POST"},
		pipeline.Definition{}, pipeline.NewRunContext(1, 2))
	if err == nil || !strings.Contains(err.Error(), "allowWrite") {
		t.Fatalf("non-GET api step should require allowWrite, got %v", err)
	}
}

func TestExecPipelineAPISignedToken(t *testing.T) {
	secret := []byte("pipeline-test-secret")
	app := iris.New()
	app.Get("/api/ping", AuthMiddleware(secret, func(_ context.Context, userID, orgID int64) (int64, string, string, string, bool, error) {
		return orgID, "org", "user", "member", false, nil
	}), func(ctx iris.Context) {
		writeOK(ctx, map[string]any{"pong": currentUserID(ctx), "org": currentOrgID(ctx)})
	})
	if err := app.Build(); err != nil {
		t.Fatal(err)
	}
	s := &Server{app: app, tokenSecret: secret}
	out, err := s.execPipelineAPI(context.Background(), "ping", nil,
		pipeline.Definition{}, pipeline.NewRunContext(3, 42))
	if err != nil {
		t.Fatalf("api step failed: %v", err)
	}
	m, ok := out.(map[string]any)
	if !ok || m["pong"] != float64(42) || m["org"] != float64(3) {
		t.Fatalf("identity not propagated: %+v", out)
	}
}

func TestExecRunPipelineValidatesDefinition(t *testing.T) {
	// 校验失败发生在任何 DB/app 访问之前，可直接传空 Server 与 nil ctx
	got := execRunPipeline(&Server{}, nil, map[string]any{"name": "空流程", "steps": []any{}})
	m, ok := got.(map[string]any)
	if !ok {
		t.Fatalf("unexpected result: %+v", got)
	}
	if e, _ := m["error"].(string); !strings.Contains(e, "steps is required") {
		t.Fatalf("want validation error, got %+v", got)
	}
}

func TestExecPipelineAPIQuery(t *testing.T) {
	secret := []byte("pipeline-test-secret")
	app := iris.New()
	app.Get("/api/echo", AuthMiddleware(secret, func(_ context.Context, userID, orgID int64) (int64, string, string, string, bool, error) {
		return orgID, "org", "user", "member", false, nil
	}), func(ctx iris.Context) {
		writeOK(ctx, map[string]any{"date": ctx.URLParam("date"), "kind": ctx.URLParam("kind")})
	})
	if err := app.Build(); err != nil {
		t.Fatal(err)
	}
	s := &Server{app: app, tokenSecret: secret}
	out, err := s.execPipelineAPI(context.Background(), "echo", map[string]any{
		"method": "GET",
		"query":  map[string]any{"date": "2026-11-25", "kind": "daily"},
	}, pipeline.Definition{}, pipeline.NewRunContext(3, 42))
	if err != nil {
		t.Fatalf("api step failed: %v", err)
	}
	m, ok := out.(map[string]any)
	if !ok || m["date"] != "2026-11-25" || m["kind"] != "daily" {
		t.Fatalf("query not propagated: %+v", out)
	}
}

func TestAIJobIDFromArgs(t *testing.T) {
	cases := []struct {
		in   any
		want int64
	}{
		{float64(9), 9},
		{int64(9), 9},
		{int(9), 9},
		{"9", 9},
		{"bad", 0},
		{nil, 0},
	}
	for _, c := range cases {
		if got := aiJobIDFromArgs(c.in); got != c.want {
			t.Fatalf("aiJobIDFromArgs(%v) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestArgInt(t *testing.T) {
	args := map[string]any{"a": float64(7), "b": 3, "c": int64(5), "d": "x"}
	if got := argInt(args, "a"); got != 7 {
		t.Fatalf("float64 arg = %d, want 7", got)
	}
	if got := argInt(args, "b"); got != 3 {
		t.Fatalf("int arg = %d, want 3", got)
	}
	if got := argInt(args, "c"); got != 5 {
		t.Fatalf("int64 arg = %d, want 5", got)
	}
	if got := argInt(args, "missing"); got != 0 {
		t.Fatalf("missing arg = %d, want 0", got)
	}
}

// returnStep 在执行前就校验：写错步骤 id 不该先跑完整条流程再报错。
func TestExecRunPipelineRejectsUnknownReturnStep(t *testing.T) {
	got := execRunPipeline(&Server{}, nil, map[string]any{
		"name":       "取数",
		"returnStep": "nope",
		"steps":      []any{map[string]any{"id": "a", "uses": "llm", "with": map[string]any{"prompt": "p"}}},
	})
	m, ok := got.(map[string]any)
	if !ok {
		t.Fatalf("unexpected result: %+v", got)
	}
	if e, _ := m["error"].(string); !strings.Contains(e, "returnStep") {
		t.Fatalf("want returnStep error, got %+v", got)
	}
}

func TestDefinitionHasStep(t *testing.T) {
	def := pipeline.Definition{Steps: []pipeline.Step{{ID: "fetch"}, {ID: "write"}}}
	if !definitionHasStep(def, "write") {
		t.Fatal("existing step not found")
	}
	if definitionHasStep(def, "missing") {
		t.Fatal("unknown step reported as existing")
	}
}

// 默认回传最后一个「成功且有产出」的步骤：末尾可能是被跳过的条件步骤。
func TestPickPipelineStep(t *testing.T) {
	results := []pipeline.StepResult{
		{ID: "fetch", Status: "ok", Output: "raw"},
		{ID: "write", Status: "ok", Output: "报告"},
		{ID: "notify", Status: "skipped"},
	}
	if got := pickPipelineStep(results, ""); got == nil || got.ID != "write" {
		t.Fatalf("default pick = %+v, want write", got)
	}
	if got := pickPipelineStep(results, "fetch"); got == nil || got.Output != "raw" {
		t.Fatalf("explicit pick = %+v, want fetch/raw", got)
	}
	if got := pickPipelineStep(results, "missing"); got != nil {
		t.Fatalf("unknown step should pick nothing, got %+v", got)
	}
}

func TestClipPipelineOutput(t *testing.T) {
	short := "短报告"
	if got, size, clipped := clipPipelineOutput(short); got != short || size != len(short) || clipped {
		t.Fatalf("short text = (%v, %d, %v), want unchanged", got, size, clipped)
	}
	// 中文 3 字节/字，按预算必然超限；截断点必须落在 rune 边界上
	long := strings.Repeat("中", pipelineOutputBudget)
	got, size, clipped := clipPipelineOutput(long)
	if !clipped || size != len(long) {
		t.Fatalf("long text = (size %d, clipped %v), want size %d clipped", size, clipped, len(long))
	}
	s, ok := got.(string)
	if !ok || len(s) > pipelineOutputBudget || !strings.HasPrefix(long, s) {
		t.Fatalf("clipped text invalid: len=%d", len(s))
	}
	if !utf8.ValidString(s) {
		t.Fatal("clipped text must stay valid UTF-8")
	}
	// 小对象原样返回，保留结构给模型直接引用字段
	obj := map[string]any{"count": 2}
	if got, _, clipped := clipPipelineOutput(obj); clipped {
		t.Fatalf("small object should not be clipped: %v", got)
	}
}

func TestNormalizeMaxRounds(t *testing.T) {
	cases := map[int]int{-1: aiMaxToolRounds, 0: aiMaxToolRounds, 3: 3, 999: aiMaxToolRoundsLimit}
	for in, want := range cases {
		if got := normalizeMaxRounds(in); got != want {
			t.Fatalf("normalizeMaxRounds(%d) = %d, want %d", in, got, want)
		}
	}
}

func TestNormalizeRefineRounds(t *testing.T) {
	cases := map[int]int{0: aiReasoningRounds, 1: aiReasoningRounds, 2: 2, 999: aiReasoningRoundsLimit}
	for in, want := range cases {
		if got := normalizeRefineRounds(in); got != want {
			t.Fatalf("normalizeRefineRounds(%d) = %d, want %d", in, got, want)
		}
	}
}

// run_pipeline 端到端：步骤产出必须回传调用方。此前只回 status/error，
// 「取数 → 处理 → 拿回结果」只能靠再套一层 pipeline，而外层同样拿不到输出。
func TestExecRunPipelineReturnsStepOutput(t *testing.T) {
	srv, d := newAIJobSaveTestServer(t)
	if err := srv.App().Build(); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	orgID, err := d.EnsureOrg(ctx, "acme")
	if err != nil {
		t.Fatal(err)
	}
	userID, err := d.UpsertUser(ctx, orgID, "alice", "hash", db.RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}

	run := func(args map[string]any) map[string]any {
		out := srv.withToolContext(ctx, orgID, userID, func(ictx iris.Context) any {
			return execRunPipeline(srv, ictx, args)
		})
		m, ok := out.(map[string]any)
		if !ok {
			t.Fatalf("unexpected tool result: %+v", out)
		}
		return m
	}
	steps := []any{
		map[string]any{"id": "fetch", "uses": "api/jobs"},
		map[string]any{"id": "again", "uses": "api/jobs"},
	}

	m := run(map[string]any{"name": "取数", "steps": steps})
	if m["status"] != "done" {
		t.Fatalf("status = %v, want done (%+v)", m["status"], m)
	}
	if m["outputStep"] != "again" {
		t.Fatalf("default outputStep = %v, want the last successful step", m["outputStep"])
	}
	if m["output"] == nil {
		t.Fatalf("step output missing: %+v", m)
	}

	// returnStep 取中间步骤，同样要拿到产出
	m = run(map[string]any{"name": "取数", "steps": steps, "returnStep": "fetch"})
	if m["outputStep"] != "fetch" || m["output"] == nil {
		t.Fatalf("explicit returnStep not honored: %+v", m)
	}
}
