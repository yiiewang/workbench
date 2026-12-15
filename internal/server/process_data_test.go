package server

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// 过程数据保留：数量 + 时间双阈值，只动 pipelines / _pipeline 的运行目录；
// jobs 等任务级状态不动，符号链接目录不跟随。
func TestPurgeProcessData(t *testing.T) {
	base := t.TempDir()
	user := filepath.Join(base, "acme", "alice")
	mk := func(rel string, age time.Duration) string {
		dir := filepath.Join(user, filepath.FromSlash(rel))
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "steps.json"), []byte("{}"), 0644); err != nil {
			t.Fatal(err)
		}
		mod := time.Now().Add(-age)
		if err := os.Chtimes(dir, mod, mod); err != nil {
			t.Fatal(err)
		}
		return dir
	}

	fresh1 := mk("workbench/pipelines/run-a", time.Hour)
	fresh2 := mk("workbench/pipelines/run-b", 2*time.Hour)
	expired := mk("workbench/pipelines/run-c", 40*24*time.Hour)
	detailNew := mk("runs/_pipeline/run-d", time.Hour)
	detailOld := mk("runs/_pipeline/run-e", 40*24*time.Hour)
	jobs := mk("workbench/jobs/12", 90*24*time.Hour) // 任务级状态：不按运行次数裁

	external := t.TempDir()
	link := filepath.Join(user, "workbench", "pipelines", "link-run")
	if err := os.Symlink(external, link); err != nil {
		t.Fatal(err)
	}

	srv := &Server{serDirAbs: base}
	if n := srv.purgeProcessData(2, 30); n != 2 {
		t.Fatalf("deleted = %d, want 2（pipelines 超龄 1 + _pipeline 超龄 1）", n)
	}
	for _, p := range []string{fresh1, fresh2, detailNew, jobs} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("%s should be kept: %v", p, err)
		}
	}
	for _, p := range []string{expired, detailOld} {
		if _, err := os.Stat(p); err == nil {
			t.Fatalf("%s should be purged", p)
		}
	}
	if _, err := os.Stat(external); err != nil {
		t.Fatalf("symlink target must not be touched: %v", err)
	}
	if _, err := os.Lstat(link); err != nil {
		t.Fatalf("symlink entry must be kept: %v", err)
	}
}

// 数量阈值：不超龄但超过 keepRuns 时，删最旧的
func TestPurgeProcessDataKeepNewest(t *testing.T) {
	base := t.TempDir()
	user := filepath.Join(base, "acme", "alice")
	var dirs []string
	for i, age := range []time.Duration{3 * time.Hour, 2 * time.Hour, time.Hour} {
		dir := filepath.Join(user, "workbench", "pipelines", "run-"+string(rune('a'+i)))
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		mod := time.Now().Add(-age)
		if err := os.Chtimes(dir, mod, mod); err != nil {
			t.Fatal(err)
		}
		dirs = append(dirs, dir)
	}
	srv := &Server{serDirAbs: base}
	if n := srv.purgeProcessData(2, 30); n != 1 {
		t.Fatalf("deleted = %d, want 1", n)
	}
	if _, err := os.Stat(dirs[0]); err == nil {
		t.Fatal("oldest run dir should be purged")
	}
	for _, p := range dirs[1:] {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("%s should be kept: %v", p, err)
		}
	}
}
