package server

// 编排运行进度：运行态在内存 hub（pipeline_live.go），SSE 直推，终态才归档。
// 这里锁住三件事：hub 的广播/摘除语义、SSE 推送链路、GET 详情对运行中步骤的覆盖。

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yiiewang/workbench/internal/config"
	"github.com/yiiewang/workbench/internal/db"
	"github.com/yiiewang/workbench/internal/pipeline"
)

// newPipelineTestServer 起一个真实监听的测试服务（SSE 必须是真连接），
// 返回服务实例、地址、令牌所属的 org/user。
func newPipelineTestServer(t *testing.T) (srv *Server, baseURL string, orgID, userID int64, tok string) {
	t.Helper()
	dbDir, err := os.MkdirTemp("", "wbdb")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dbDir) })
	d, err := db.Open(filepath.Join(dbDir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })

	cfg := config.DefaultConfig()
	cfg.Server.StaticDir = t.TempDir()
	secret := []byte("test-secret-key")
	srv, err = New(d, cfg, secret, filepath.Join(t.TempDir(), "access.log"))
	if err != nil {
		t.Fatalf("new server: %v", err)
	}
	app := srv.App()
	if err := app.Build(); err != nil {
		t.Fatalf("iris build failed: %v", err)
	}
	ts := httptest.NewServer(app)
	t.Cleanup(ts.Close)

	orgID, err = d.EnsureOrg(context.Background(), "org1")
	if err != nil {
		t.Fatal(err)
	}
	userID, err = d.UpsertUser(context.Background(), orgID, "alice", "x", db.RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}
	return srv, ts.URL, orgID, userID, GenerateToken(userID, secret, 30)
}

// readSSEEvent 读一条完整事件（跳过心跳注释行）
func readSSEEvent(t *testing.T, r *bufio.Reader) (name, data string) {
	t.Helper()
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			t.Fatalf("read sse: %v", err)
		}
		line = strings.TrimRight(line, "\r\n")
		switch {
		case strings.HasPrefix(line, "event: "):
			name = strings.TrimPrefix(line, "event: ")
		case strings.HasPrefix(line, "data: "):
			data = strings.TrimPrefix(line, "data: ")
		case line == "":
			if name != "" {
				return name, data
			}
		}
	}
}

// 运行中的 SSE 不再轮询库：订阅后状态迁移即推送，终态推 end 关闭。
func TestPipelineRunStreamLive(t *testing.T) {
	srv, baseURL, _, _, tok := newPipelineTestServer(t)
	const runID = "run-live"
	srv.pipelineLive.start(runID)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/api/pipeline/runs/"+runID+"/stream", nil)
	req.Header.Set("Authorization", authHeader(tok))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("stream request failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("stream status = %d", resp.StatusCode)
	}
	// 进度事件很小，被 gzip 层攒块就看不到实时推进：该前缀必须跳过压缩
	if enc := resp.Header.Get("Content-Encoding"); enc != "" {
		t.Fatalf("pipeline stream must not be compressed, got %q", enc)
	}
	reader := bufio.NewReader(resp.Body)

	// 订阅瞬间先推一份进度（此时还没有步骤结果）
	name, data := readSSEEvent(t, reader)
	if name != "progress" {
		t.Fatalf("first event = %q, want progress", name)
	}
	var first db.PipelineRun
	if err := json.Unmarshal([]byte(data), &first); err != nil {
		t.Fatalf("decode progress: %v", err)
	}
	if first.Status != "running" || string(first.Steps) != "[]" {
		t.Fatalf("first snapshot = %s (%s)", first.Status, first.Steps)
	}

	// 步骤日志：先推 log 事件，再推状态迁移快照（日志不会混进 progress 载荷）
	srv.pipelineLive.log(runID, "a", "[10:00:00] 开始 llm：x\n")
	if name, data = readSSEEvent(t, reader); name != "log" || !strings.Contains(data, `"step":"a"`) {
		t.Fatalf("log event = %q %s", name, data)
	}

	// 状态迁移 → 立刻推新快照（无需等待轮询间隔）
	srv.pipelineLive.update(runID, []pipeline.StepResult{{ID: "a", Uses: "llm", Status: "running", Attempt: 1, Attempts: 2}})
	name, data = readSSEEvent(t, reader)
	if name != "progress" {
		t.Fatalf("event = %q, want progress", name)
	}
	var mid db.PipelineRun
	if err := json.Unmarshal([]byte(data), &mid); err != nil {
		t.Fatalf("decode progress: %v", err)
	}
	var steps []pipeline.StepResult
	if err := json.Unmarshal(mid.Steps, &steps); err != nil || len(steps) != 1 || steps[0].Attempt != 1 || steps[0].Attempts != 2 {
		t.Fatalf("steps = %s (err %v)", mid.Steps, err)
	}

	// 中途再接入一条流：先推当前快照，再回放已产生的日志（reset=true，前端覆盖而非追加）
	req2, _ := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/api/pipeline/runs/"+runID+"/stream", nil)
	req2.Header.Set("Authorization", authHeader(tok))
	resp2, err := http.DefaultClient.Do(req2)
	if err != nil {
		t.Fatalf("second stream failed: %v", err)
	}
	defer resp2.Body.Close()
	reader2 := bufio.NewReader(resp2.Body)
	if name, _ := readSSEEvent(t, reader2); name != "progress" {
		t.Fatalf("second stream first event = %q, want progress", name)
	}
	if name, data := readSSEEvent(t, reader2); name != "log" || !strings.Contains(data, `"reset":true`) {
		t.Fatalf("second stream replay = %q %s", name, data)
	}

	// 终态：先归档（真实顺序）再摘内存态 → 推 progress(done) + end
	done := []pipeline.StepResult{{ID: "a", Uses: "llm", Status: "ok"}}
	srv.pipelineLive.finish(runID, "done", done)
	name, data = readSSEEvent(t, reader)
	if name != "progress" || !strings.Contains(data, `"status":"done"`) {
		t.Fatalf("terminal event = %q %s", name, data)
	}
	name, data = readSSEEvent(t, reader)
	if name != "end" || !strings.Contains(data, `"status":"done"`) {
		t.Fatalf("end event = %q %s", name, data)
	}
	if _, live := srv.pipelineLive.snapshot(runID); live {
		t.Fatal("live entry must be removed after finish")
	}
}

// 被 if 关掉的步骤：除 progress 快照外再推一次 skip 事件（带 skippedBy / reason）；
// 同一步骤在后续快照里不重复推，终态仍是 progress(done) + end。
func TestPipelineRunStreamSkipEvent(t *testing.T) {
	srv, baseURL, _, _, tok := newPipelineTestServer(t)
	const runID = "run-skip"
	steps := []pipeline.StepResult{{
		ID: "route", Uses: "llm", Status: "skipped",
		SkippedBy: "if", SkipReason: "{{ steps.gate.pass }} → false",
	}}
	srv.pipelineLive.start(runID)
	srv.pipelineLive.update(runID, steps)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/api/pipeline/runs/"+runID+"/stream", nil)
	req.Header.Set("Authorization", authHeader(tok))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("stream request failed: %v", err)
	}
	defer resp.Body.Close()
	reader := bufio.NewReader(resp.Body)

	// 订阅即推带 skippedBy 的快照，紧接着补一条 skip 事件
	if name, data := readSSEEvent(t, reader); name != "progress" || !strings.Contains(data, `"skippedBy":"if"`) {
		t.Fatalf("first event = %q %s", name, data)
	}
	name, data := readSSEEvent(t, reader)
	if name != "skip" || !strings.Contains(data, `"step":"route"`) ||
		!strings.Contains(data, `"skippedBy":"if"`) || !strings.Contains(data, `steps.gate.pass`) {
		t.Fatalf("skip event = %q %s", name, data)
	}

	// 同一批 skipped 步骤再次出现在快照里：只推 progress，skip 不重复
	srv.pipelineLive.update(runID, steps)
	if name, _ := readSSEEvent(t, reader); name != "progress" {
		t.Fatalf("event = %q, want progress (skip must be deduped)", name)
	}
	srv.pipelineLive.finish(runID, "done", steps)
	if name, _ := readSSEEvent(t, reader); name != "progress" {
		t.Fatalf("terminal event = %q, want progress", name)
	}
	if name, _ := readSSEEvent(t, reader); name != "end" {
		t.Fatalf("event = %q, want end", name)
	}
}

// 查详情：运行中覆盖内存里的步骤，结束后回落到库里的归档结果。
func TestPipelineRunGetOverlaysLive(t *testing.T) {
	srv, baseURL, orgID, userID, tok := newPipelineTestServer(t)
	const runID = "run-get"
	ctx := context.Background()
	if err := srv.db.CreatePipelineRun(ctx, orgID, userID, runID, "t", `{}`); err != nil {
		t.Fatal(err)
	}
	srv.pipelineLive.start(runID)
	srv.pipelineLive.update(runID, []pipeline.StepResult{{ID: "a", Uses: "llm", Status: "running", StartedAt: 123}})

	get := func() db.PipelineRun {
		t.Helper()
		req, _ := http.NewRequest(http.MethodGet, baseURL+"/api/pipeline/runs/"+runID, nil)
		req.Header.Set("Authorization", authHeader(tok))
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("get run failed: %v", err)
		}
		defer resp.Body.Close()
		var env struct {
			Data db.PipelineRun `json:"data"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&env); err != nil {
			t.Fatalf("decode run: %v", err)
		}
		return env.Data
	}

	live := get()
	if live.Status != "running" || !strings.Contains(string(live.Steps), `"status":"running"`) {
		t.Fatalf("live detail = %s %s", live.Status, live.Steps)
	}

	// 归档终态后摘掉内存态：详情回落到库里的结果
	archived := []pipeline.StepResult{{ID: "a", Uses: "llm", Status: "ok"}}
	if err := srv.db.SavePipelineRun(ctx, orgID, userID, db.PipelineRun{
		ID: runID, Status: "done", Steps: pipelineStepsJSON(archived),
	}); err != nil {
		t.Fatal(err)
	}
	srv.pipelineLive.finish(runID, "done", archived)
	final := get()
	if final.Status != "done" || !strings.Contains(string(final.Steps), `"status":"ok"`) {
		t.Fatalf("archived detail = %s %s", final.Status, final.Steps)
	}
}

// hub 语义：按 run 隔离、订阅落后时保留最新、finish 后摘除、cancel 可重复调用安全。
func TestPipelineLiveHub(t *testing.T) {
	var h pipelineLiveHub
	if _, ok := h.snapshot("missing"); ok {
		t.Fatal("unknown run must have no snapshot")
	}
	h.start("r1")
	snap, ch, cancel, ok := h.subscribe("r1")
	if !ok || snap.Status != "running" {
		t.Fatalf("subscribe = %v %v, want live running", ok, snap.Status)
	}

	a := []pipeline.StepResult{{ID: "a", Status: "running"}}
	b := []pipeline.StepResult{{ID: "a", Status: "running", Attempt: 2, Attempts: 2}}
	h.update("r1", a)
	if got := <-ch; len(got.Steps) != 1 || got.Steps[0].Attempt != 0 {
		t.Fatalf("first update = %+v", got.Steps)
	}
	// 订阅方落后：缓冲只有 1，应丢掉旧值保留最新
	h.update("r1", a)
	h.update("r1", b)
	if got := <-ch; got.Steps[0].Attempt != 2 {
		t.Fatalf("stale snapshot must be dropped, got attempt %d", got.Steps[0].Attempt)
	}

	// 别的 run 更新不影响本 run
	h.start("r2")
	h.update("r2", b)
	select {
	case got := <-ch:
		t.Fatalf("unexpected cross-run push: %+v", got)
	default:
	}

	h.finish("r1", "done", b)
	if got := <-ch; got.Status != "done" {
		t.Fatalf("terminal snapshot = %q", got.Status)
	}
	if _, _, _, ok := h.subscribe("r1"); ok {
		t.Fatal("finished run must not be subscribable")
	}
	cancel()
	cancel() // 重复 cancel 不应 panic
}

// 步骤日志：订阅即回放已产生的内容，后续按块推送；单步超过上限截断，
// 归档时写进 StepResult.Log。
func TestPipelineLiveLogs(t *testing.T) {
	var h pipelineLiveHub
	h.start("r1")
	h.log("r1", "a", "[10:00:00] 开始 llm：x\n")
	if _, _, _, ok := h.subscribeLogs("missing"); ok {
		t.Fatal("unknown run must have no log stream")
	}

	replay, ch, cancel, ok := h.subscribeLogs("r1")
	if !ok || replay["a"] != "[10:00:00] 开始 llm：x\n" {
		t.Fatalf("replay = %v ok=%v", replay, ok)
	}
	h.log("r1", "a", "line2\n")
	ev := <-ch
	if ev.Step != "a" || ev.Text != "line2\n" {
		t.Fatalf("log event = %+v", ev)
	}
	// 订阅之后新增的日志只走增量，不再出现在回放里
	if replay["a"] != "[10:00:00] 开始 llm：x\n" {
		t.Fatalf("replay must be a snapshot, got %q", replay["a"])
	}

	// 超出单步上限：截断 + 一行提示，之后不再增长
	h.log("r1", "b", strings.Repeat("呀", pipelineStepLogLimit)) // 3 字节/字，必然触顶
	capped := "b"
	h.log("r1", capped, "追加的内容应被丢弃")
	steps := []pipeline.StepResult{{ID: "a"}, {ID: "b"}}
	h.attachLogs("r1", steps)
	if steps[0].Log != "[10:00:00] 开始 llm：x\nline2\n" {
		t.Fatalf("step a log = %q", steps[0].Log)
	}
	if len(steps[1].Log) > pipelineStepLogLimit+len(pipelineStepLogTrimmed) {
		t.Fatalf("step b log not capped: %d bytes", len(steps[1].Log))
	}
	if !strings.Contains(steps[1].Log, "后续输出省略") || strings.Contains(steps[1].Log, "追加的内容") {
		t.Fatalf("step b log tail = %q", steps[1].Log[len(steps[1].Log)-60:])
	}

	h.finish("r1", "done", steps)
	cancel()
}

// 终态快照带归档字段：运行中的内存快照只有 status/steps，前端收到后不能
// 把 definition / name 冲掉；结束那一刻后端改推库里的完整终态行（含 definition
// 与 error），这样失败原因与流程图定义都能留住。
func TestPipelineRunStreamTerminalCarriesArchive(t *testing.T) {
	srv, baseURL, orgID, userID, tok := newPipelineTestServer(t)
	const runID = "run-term"
	ctx := context.Background()
	def := `{"name":"FORCE","steps":[{"id":"a","uses":"llm"},{"id":"b","uses":"tool/send_email"}]}`
	if err := srv.db.CreatePipelineRun(ctx, orgID, userID, runID, "FORCE 推送", def); err != nil {
		t.Fatal(err)
	}
	steps := []pipeline.StepResult{{ID: "a", Uses: "llm", Status: "ok"}}
	srv.pipelineLive.start(runID)
	srv.pipelineLive.update(runID, steps)

	reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(reqCtx, http.MethodGet, baseURL+"/api/pipeline/runs/"+runID+"/stream", nil)
	req.Header.Set("Authorization", authHeader(tok))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("stream request failed: %v", err)
	}
	defer resp.Body.Close()
	reader := bufio.NewReader(resp.Body)

	// 运行中快照只带 status/steps
	if name, data := readSSEEvent(t, reader); name != "progress" || strings.Contains(data, `"definition"`) {
		t.Fatalf("running progress = %q %s", name, data)
	}

	// 模拟 runPipeline：save() 先归档，finish() 再广播终态
	stepsJSON, _ := json.Marshal(steps)
	if err := srv.db.SavePipelineRun(ctx, orgID, userID, db.PipelineRun{
		ID: runID, Status: "failed", Steps: stepsJSON, Error: "boom",
	}); err != nil {
		t.Fatal(err)
	}
	srv.pipelineLive.finish(runID, "failed", steps)

	name, data := readSSEEvent(t, reader)
	if name != "progress" {
		t.Fatalf("terminal event = %q %s", name, data)
	}
	for _, want := range []string{`"name":"FORCE 推送"`, `"definition"`, `"status":"failed"`, `"error":"boom"`} {
		if !strings.Contains(data, want) {
			t.Errorf("terminal progress missing %q: %s", want, data)
		}
	}
	if name, data := readSSEEvent(t, reader); name != "end" || !strings.Contains(data, `"status":"failed"`) {
		t.Fatalf("end event = %q %s", name, data)
	}
}
