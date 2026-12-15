package server

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yiiewang/workbench/internal/db"
)

// since 解析：默认 7 天、支持 h/d、封顶 30 天、非法输入报错
func TestParseActivitySince(t *testing.T) {
	now := time.Now()
	got, ok := parseActivitySince("")
	if !ok || now.Sub(got) < 6*24*time.Hour || now.Sub(got) > 8*24*time.Hour {
		t.Fatalf("default since = %v ok=%v", got, ok)
	}
	if g, ok := parseActivitySince("24h"); !ok || now.Sub(g) < 23*time.Hour || now.Sub(g) > 25*time.Hour {
		t.Fatalf("24h = %v ok=%v", g, ok)
	}
	if g, ok := parseActivitySince("3d"); !ok || now.Sub(g) < 71*time.Hour || now.Sub(g) > 73*time.Hour {
		t.Fatalf("3d = %v ok=%v", g, ok)
	}
	// 封顶 30 天：365d 与 30d 等价
	g30, _ := parseActivitySince("30d")
	g365, _ := parseActivitySince("365d")
	if d := g30.Sub(g365); d < -time.Minute || d > time.Minute {
		t.Fatalf("cap failed: 30d=%v 365d=%v", g30, g365)
	}
	for _, bad := range []string{"x", "7", "d", "-3d", "0d"} {
		if _, ok := parseActivitySince(bad); ok {
			t.Fatalf("%q should be rejected", bad)
		}
	}
}

// scope 枚举外的输入必须报错，不静默兜底
func TestExecQueryActivityRejectsUnknownScope(t *testing.T) {
	srv, _ := newAIJobSaveTestServer(t)
	res, _ := execQueryActivity(srv, nil, map[string]any{"scope": "everything"}).(map[string]any)
	if msg, _ := res["error"].(string); !strings.Contains(msg, "不支持的 scope") {
		t.Fatalf("error = %q", msg)
	}
}

// 字节预算截断
func TestClipActivityItems(t *testing.T) {
	items := []string{strings.Repeat("a", 100), strings.Repeat("b", 100), strings.Repeat("c", 100)}
	kept, truncated := clipActivityItems(items, 150)
	if !truncated || len(kept) != 1 {
		t.Fatalf("kept=%d truncated=%v", len(kept), truncated)
	}
	if kept, truncated := clipActivityItems(items, 10*1024); truncated || len(kept) != 3 {
		t.Fatalf("under budget must keep all: %d %v", len(kept), truncated)
	}
}

// 文件遍历：跳过隐藏目录/依赖目录，按 mtime 倒序，只取窗口内
func TestRecentFiles(t *testing.T) {
	root := t.TempDir()
	mustWrite := func(rel string, mod time.Time) {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, mod, mod); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now()
	mustWrite("a.md", now.Add(-1*time.Hour))
	mustWrite("dir/b.py", now.Add(-2*time.Hour))
	mustWrite("node_modules/pkg/x.js", now.Add(-30*time.Minute))
	mustWrite(".git/config", now.Add(-10*time.Minute))
	mustWrite("old.md", now.Add(-40*24*time.Hour))

	items, err := recentFiles(root, now.Add(-7*24*time.Hour), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("items = %d, want 2: %v", len(items), items)
	}
	if !strings.HasPrefix(items[0], "/a.md") {
		t.Fatalf("newest first expected, got %v", items)
	}
	if !strings.Contains(items[1], "/dir/b.py") {
		t.Fatalf("second = %v", items[1])
	}
	for _, it := range items {
		if strings.Contains(it, "node_modules") || strings.Contains(it, ".git") {
			t.Fatalf("ignored dir leaked: %s", it)
		}
	}
}

// 审计摘要：只挑 error / args / path，不搬全文
func TestAuditDetailSummary(t *testing.T) {
	cases := map[string]string{
		`{"args":["code","interpreter"],"bytes":554}`: "args: code,interpreter",
		`{"error":"step \"x\" failed"}`:               "error: step \"x\" failed",
		`{"path":"/a/b.md"}`:                          "path: /a/b.md",
		`{}`:                                          "",
		`not json`:                                    "",
	}
	for in, want := range cases {
		if got := auditDetailSummary(in); got != want {
			t.Fatalf("auditDetailSummary(%s) = %q, want %q", in, got, want)
		}
	}
}

// 审计动静：按 ts 过滤，行内含 action 与目标
func TestActivityAudit(t *testing.T) {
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
	if err := d.InsertAuditLog(ctx, db.AuditLog{
		OrgID: orgID, UserID: userID, Action: "tool.write_file", Category: "ai",
		TargetType: "tool", Status: "ok", Detail: `{"path":"/code/r1.py","args":["content","path"]}`,
	}); err != nil {
		t.Fatal(err)
	}

	since := time.Now().AddDate(0, 0, -1).Format("2006-01-02 15:04:05")
	items, err := srv.activityAudit(ctx, orgID, userID, since, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("items = %d, want 1: %v", len(items), items)
	}
	for _, want := range []string{"tool.write_file", "path: /code/r1.py", "args: content,path"} {
		if !strings.Contains(items[0], want) {
			t.Fatalf("line missing %q: %s", want, items[0])
		}
	}

	// 未来窗口应为空
	future := time.Now().Add(time.Minute).Format("2006-01-02 15:04:05")
	if items, err := srv.activityAudit(ctx, orgID, userID, future, 10); err != nil || len(items) != 0 {
		t.Fatalf("future window must be empty: %v %v", items, err)
	}
}

// 任务动静：按 updated_at 过滤，摘要带状态/截止/延期
func TestActivityTasks(t *testing.T) {
	srv, d := newAIJobSaveTestServer(t)
	ctx := context.Background()
	orgID, err := d.EnsureOrg(ctx, "acme")
	if err != nil {
		t.Fatal(err)
	}
	userID, err := d.UpsertUser(ctx, orgID, "alice", "hash", 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.AddTask(ctx, orgID, userID, db.TaskItem{
		ID: "t1", Title: "修 chainmaker bug", Status: "doing", Due: "2026-12-08", PostponedCount: 3,
	}); err != nil {
		t.Fatal(err)
	}

	since := time.Now().AddDate(0, 0, -1).Format("2006-01-02 15:04:05")
	items, err := srv.activityTasks(ctx, orgID, userID, since, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("items = %d, want 1: %v", len(items), items)
	}
	line := items[0]
	for _, want := range []string{"[doing]", "修 chainmaker bug", "截止 2026-12-08", "延期 3 次"} {
		if !strings.Contains(line, want) {
			t.Fatalf("line missing %q: %s", want, line)
		}
	}

	// 时间窗过滤：since 取未来时刻 → 一条都不该有
	future := time.Now().Add(time.Minute).Format("2006-01-02 15:04:05")
	if items, err := srv.activityTasks(ctx, orgID, userID, future, 10); err != nil || len(items) != 0 {
		t.Fatalf("future since should return nothing: %v %v", items, err)
	}
}

// 过程数据载荷不进「最近文件改动」：只留 memory.md，隐藏目录（.agent）照旧跳过
func TestRecentFilesSkipsPayload(t *testing.T) {
	root := t.TempDir()
	write := func(rel, body string) {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("notes/a.md", "成品")
	write("workbench/pipelines/run-1/steps.json", "{}")
	write("workbench/pipelines/run-1/memory.md", "结论")
	write("runs/_pipeline/run-2/steps.json", "{}")
	write(".agent/session.md", "镜像")

	items, err := recentFiles(root, time.Now().Add(-time.Hour), 20)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(items, "\n")
	for _, want := range []string{"/notes/a.md", "/workbench/pipelines/run-1/memory.md"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("missing %q in %v", want, items)
		}
	}
	for _, bad := range []string{"steps.json", ".agent"} {
		if strings.Contains(joined, bad) {
			t.Fatalf("payload/hidden %q should be skipped: %v", bad, items)
		}
	}
}
