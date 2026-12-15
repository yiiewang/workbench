package notify

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/yiiewang/workbench/internal/db"
)

// task_email 功能开关：关闭或成员关系 disabled 时不允许发任务邮件。
func TestTaskEmailAllowed(t *testing.T) {
	d, err := db.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })

	ctx := context.Background()
	org, _ := d.EnsureOrg(ctx, "org1")
	alice, err := d.CreateUser(ctx, org, "alice", "", "alice@example.com", "h", db.RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}
	n := &EmailNotifier{db: d}

	if !n.taskEmailAllowed(ctx, alice, org) {
		t.Fatal("default task_email should be allowed")
	}
	if err := d.UpsertUserOrgFeature(ctx, alice, org, db.FeatureTaskEmail, false); err != nil {
		t.Fatal(err)
	}
	if n.taskEmailAllowed(ctx, alice, org) {
		t.Fatal("disabled task_email should skip")
	}
	if err := d.UpsertUserOrgFeature(ctx, alice, org, db.FeatureTaskEmail, true); err != nil {
		t.Fatal(err)
	}
	if err := d.UpdateUserOrgStatus(ctx, alice, org, db.StatusDisabled); err != nil {
		t.Fatal(err)
	}
	if n.taskEmailAllowed(ctx, alice, org) {
		t.Fatal("disabled member should skip")
	}
}
