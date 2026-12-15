package rag

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"

	"github.com/yiiewang/workbench/internal/db"
)

func openTestDB(t *testing.T) *db.DB {
	t.Helper()
	d, err := db.Open(filepath.Join(t.TempDir(), "rag.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	return d
}

// 孤儿判定只看磁盘文件是否真的不存在：存在的文件（含嵌套目录）一律保留。
func TestOrphanPaths(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "sub"), 0755); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"keep.md", filepath.Join("sub", "nested.md")} {
		if err := os.WriteFile(filepath.Join(root, p), []byte("x"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	got := orphanPaths(root, []string{
		"/keep.md", "/sub/nested.md", "/deleted.md", "/sub/gone.md",
	})
	want := []string{"/deleted.md", "/sub/gone.md"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("orphanPaths = %v, want %v", got, want)
	}
}

// 清理只作用于当前 owner，且 error 状态行同样按文件存在性判定。
func TestPruneOrphans(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "keep.md"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	d := openTestDB(t)

	const org, user int64 = 1, 10
	for _, p := range []string{"/keep.md", "/gone-a.md", "/gone-b.md"} {
		if err := d.SetFileIndexError(ctx, org, user, p, "h", "embedding failed"); err != nil {
			t.Fatal(err)
		}
	}
	if err := d.SetFileIndexError(ctx, 2, 20, "/other-gone.md", "h", "err"); err != nil {
		t.Fatal(err)
	}

	s := &Service{db: d}
	n, err := s.pruneOrphans(ctx, org, user, root)
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("pruned = %d, want 2", n)
	}

	got, err := d.ListIndexedPaths(ctx, org, user)
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(got)
	if !reflect.DeepEqual(got, []string{"/keep.md"}) {
		t.Fatalf("remaining paths = %v, want [/keep.md]", got)
	}

	other, err := d.ListIndexedPaths(ctx, 2, 20)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(other, []string{"/other-gone.md"}) {
		t.Fatalf("other owner paths = %v, want [/other-gone.md]", other)
	}
}

// 空目录（无待索引文件）下直接验证 ReindexTree 会执行清理并写入计数与进度快照。
func TestReindexTreePrunesOrphans(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	d := openTestDB(t)

	const org, user int64 = 1, 10
	for _, p := range []string{"/gone-a.md", "/gone-b.md"} {
		if err := d.SetFileIndexError(ctx, org, user, p, "h", "err"); err != nil {
			t.Fatal(err)
		}
	}

	s := &Service{db: d}
	stats, err := s.ReindexTree(ctx, org, user, root, false)
	if err != nil {
		t.Fatal(err)
	}
	if stats.Pruned != 2 {
		t.Fatalf("stats.Pruned = %d, want 2", stats.Pruned)
	}

	remaining, err := d.ListIndexedPaths(ctx, org, user)
	if err != nil {
		t.Fatal(err)
	}
	if len(remaining) != 0 {
		t.Fatalf("orphan indexes remained: %v", remaining)
	}

	p := s.ProgressOf(org, user)
	if p == nil {
		t.Fatal("progress snapshot missing")
	}
	if p.Running {
		t.Fatal("progress should be finished")
	}
	if p.Pruned != 2 {
		t.Fatalf("progress.Pruned = %d, want 2", p.Pruned)
	}
}

// MarkReindexStarted 预写 running 快照：startReindex 返回后立即查 ProgressOf
// 必须拿到 running=true（否则紧随其后的 reindex_status 误报「尚未触发过」，
// 流水线 reindex → status 背靠背步骤命中该窗口）。
func TestMarkReindexStarted(t *testing.T) {
	s := &Service{}
	s.MarkReindexStarted(1, 10)
	p := s.ProgressOf(1, 10)
	if p == nil {
		t.Fatal("ProgressOf returned nil right after MarkReindexStarted")
	}
	if !p.Running || p.Owner != "1:10" || p.Total != 0 || p.StartedAt == "" {
		t.Fatalf("unexpected initial snapshot: %+v", p)
	}
	if q := s.ProgressOf(2, 20); q != nil {
		t.Fatalf("progress leaked to other owner: %+v", q)
	}
}

func TestRRFFusePerFileCap(t *testing.T) {
	vec := []db.ChunkHit{
		{ID: 1, Path: "/a.md", StartLine: 10, Distance: 0.75},
		{ID: 2, Path: "/a.md", StartLine: 20, Distance: 0.76},
		{ID: 3, Path: "/a.md", StartLine: 30, Distance: 0.77},
		{ID: 4, Path: "/b.md", StartLine: 5, Distance: 0.80},
	}
	out := rrfFuse(vec, nil, 5)
	perFile := map[string]int{}
	for _, h := range out {
		perFile[h.Path]++
	}
	if perFile["/a.md"] > maxHitsPerFile {
		t.Fatalf("/a.md hits = %d, want <= %d", perFile["/a.md"], maxHitsPerFile)
	}
	if perFile["/b.md"] != 1 {
		t.Fatalf("/b.md hits = %d, want 1", perFile["/b.md"])
	}
	if len(out) != 3 {
		t.Fatalf("out = %d, want 3", len(out))
	}
}

// 索引分级：过程数据载荷（/workbench/... 与 /runs/_pipeline/...）不进索引，
// 全量重建连收集都不收（否则步骤 JSON / 日志会在检索里挤掉真正要看的成品）。
func TestReindexTreeSkipsPayloadSubtree(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	payload := filepath.Join(root, "workbench", "pipelines", "run-1")
	if err := os.MkdirAll(payload, 0755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"steps.json", "collect.log"} {
		if err := os.WriteFile(filepath.Join(payload, name), []byte(`{"x":1}`), 0644); err != nil {
			t.Fatal(err)
		}
	}
	runs := filepath.Join(root, "runs", "_pipeline", "run-2")
	if err := os.MkdirAll(runs, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(runs, "steps.json"), []byte(`{}`), 0644); err != nil {
		t.Fatal(err)
	}
	// 系统元数据（.agent 会话镜像）仍按点开头规则隐藏，不因载荷分级而放开
	meta := filepath.Join(root, ".agent", "sessions")
	if err := os.MkdirAll(meta, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(meta, "qa-1.md"), []byte("镜像"), 0644); err != nil {
		t.Fatal(err)
	}

	d := openTestDB(t)
	s := &Service{db: d}
	// 升级前已经进过索引的载荷文件：文件还在磁盘上，不能被 orphan 规则漏掉
	if err := d.SetFileIndexError(ctx, 1, 10, "/workbench/pipelines/run-1/steps.json", "h", "old"); err != nil {
		t.Fatal(err)
	}
	stats, err := s.ReindexTree(ctx, 1, 10, root, false)
	if err != nil {
		t.Fatal(err)
	}
	if stats.Indexed != 0 || stats.Failed != 0 {
		t.Fatalf("payload files must not be indexed: %+v", stats)
	}
	if stats.Pruned != 1 {
		t.Fatalf("legacy payload index should be pruned: %+v", stats)
	}
	if p := s.ProgressOf(1, 10); p == nil || p.Total != 0 {
		t.Fatalf("payload files must not be collected: %+v", p)
	}
	if left, err := d.ListIndexedPaths(ctx, 1, 10); err != nil || len(left) != 0 {
		t.Fatalf("payload index should be gone: %v %v", left, err)
	}
}

// 写入钩子同样跳过载荷：连文件是否存在都不用看（判定在 stat 之前），历史索引顺手清掉
func TestIndexFileSkipsPayload(t *testing.T) {
	d := openTestDB(t)
	s := &Service{db: d}
	const org, user int64 = 1, 10
	if err := d.SetFileIndexError(context.Background(), org, user,
		"/workbench/pipelines/run-1/steps.json", "h", "old"); err != nil {
		t.Fatal(err)
	}
	if err := s.IndexFile(context.Background(), org, user,
		"/does-not-exist", "/workbench/pipelines/run-1/steps.json"); err != nil {
		t.Fatalf("payload path should be ignored without stat: %v", err)
	}
	paths, err := d.ListIndexedPaths(context.Background(), org, user)
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 0 {
		t.Fatalf("payload index should be deleted, got %v", paths)
	}
}
