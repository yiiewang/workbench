package notify

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/yiiewang/workbench/internal/db"
)

// 任务抄送邮箱解析：同组织 + 有邮箱才取；本人/重复/跨组织一律跳过
func TestTaskCCEmails(t *testing.T) {
	dir, err := os.MkdirTemp("", "notifycc")
	if err != nil {
		t.Fatal(err)
	}
	d, err := db.Open(filepath.Join(dir, "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })

	ctx := context.Background()
	org1, _ := d.EnsureOrg(ctx, "org1")
	org2, _ := d.EnsureOrg(ctx, "org2")
	owner, err := d.CreateUser(ctx, org1, "alice", "", "alice@example.com", "h", db.RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}
	bob, err := d.CreateUser(ctx, org1, "bob", "", "bob@example.com", "h", db.RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}
	dave, err := d.CreateUser(ctx, org2, "dave", "", "dave@example.com", "h", db.RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}

	n := &EmailNotifier{db: d}

	// 空 cc → nil
	if got := n.taskCCEmails(ctx, db.TaskItem{CC: nil}, org1, owner); got != nil {
		t.Fatalf("empty cc = %v", got)
	}

	// 本人 + 重复 + 跨组织混合：只剩 bob 的邮箱
	got := n.taskCCEmails(ctx, db.TaskItem{CC: []int64{bob, owner, bob, dave}}, org1, owner)
	if len(got) != 1 || got[0] != "bob@example.com" {
		t.Fatalf("cc emails = %v", got)
	}

	// 邮箱联系人（禁用账户）也可被抄送：解析出邮箱
	contact, err := d.CreateEmailContact(ctx, org1, "cc@external.dev", "")
	if err != nil {
		t.Fatal(err)
	}
	got = n.taskCCEmails(ctx, db.TaskItem{CC: []int64{contact.ID}}, org1, owner)
	if len(got) != 1 || got[0] != "cc@external.dev" {
		t.Fatalf("disabled contact cc emails = %v", got)
	}
}
