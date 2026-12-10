package server

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 共用写入：自动建多级目录、路径归一、覆盖标记、大小上限、非法名拒绝
func TestFsWriteUnder(t *testing.T) {
	srv, _ := newAIJobSaveTestServer(t)
	root := t.TempDir()

	res, err := srv.fsWriteUnder(root, "runs/job-1/run-abc/output.md", "hello", 0)
	if err != nil {
		t.Fatal(err)
	}
	if res.Path != "/runs/job-1/run-abc/output.md" || res.Bytes != 5 || res.Overwritten {
		t.Fatalf("result = %+v", res)
	}
	body, err := os.ReadFile(filepath.Join(root, "runs/job-1/run-abc/output.md"))
	if err != nil || string(body) != "hello" {
		t.Fatalf("file = %q err=%v", body, err)
	}

	// 再写一次：overwritten=true
	res, err = srv.fsWriteUnder(root, "/runs/job-1/run-abc/output.md", "again", 0)
	if err != nil || !res.Overwritten {
		t.Fatalf("second write = %+v err=%v", res, err)
	}

	// 超出上限
	if _, err := srv.fsWriteUnder(root, "/a.md", strings.Repeat("x", 10), 5); err == nil {
		t.Fatal("size limit must apply")
	}

	// 非法名与穿越
	if _, err := srv.fsWriteUnder(root, "/a/../b.md", "x", 0); err == nil {
		t.Fatal("traversal must be rejected")
	}
	// 名字本身非法（. / .. / 含路径分隔符）
	if _, err := srv.fsWriteUnder(root, "/..", "x", 0); err == nil {
		t.Fatal("invalid name must be rejected")
	}
}
