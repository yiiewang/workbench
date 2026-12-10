package server

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/yiiewang/workbench/internal/db"
)

func newCCTestFixture(t *testing.T) (*Server, *db.DB, int64, int64, int64) {
	t.Helper()
	srv, d := newAIJobSaveTestServer(t)
	ctx := context.Background()
	orgID, err := d.EnsureOrg(ctx, "acme")
	if err != nil {
		t.Fatal(err)
	}
	ownerID, err := d.UpsertUser(ctx, orgID, "alice", "hash", db.RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}
	otherID, err := d.UpsertUser(ctx, orgID, "bob", "hash", db.RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}
	return srv, d, orgID, ownerID, otherID
}

func notifyWithCC(ids ...int64) json.RawMessage {
	raw, _ := json.Marshal(map[string]any{"email": true, "cc": ids})
	return raw
}

// 保存校验：同组织通过、跨组织/超量/本人被拒
func TestValidateJobCC(t *testing.T) {
	srv, d, orgID, ownerID, otherID := newCCTestFixture(t)
	ctx := context.Background()

	if err := srv.validateJobCC(ctx, orgID, ownerID, notifyWithCC(otherID)); err != nil {
		t.Fatalf("same-org cc must pass: %v", err)
	}

	// 本人被 normalize 剔除，不算错误
	if err := srv.validateJobCC(ctx, orgID, ownerID, notifyWithCC(ownerID)); err != nil {
		t.Fatalf("self cc should be ignored: %v", err)
	}

	// 跨组织
	otherOrg, _ := d.EnsureOrg(ctx, "other")
	stranger, _ := d.UpsertUser(ctx, otherOrg, "eve", "hash", db.RoleIDUser)
	if err := srv.validateJobCC(ctx, orgID, ownerID, notifyWithCC(stranger)); err == nil {
		t.Fatal("cross-org cc must be rejected")
	}

	// 超量
	many := make([]int64, 0, jobCCMax+1)
	for i := 0; i < jobCCMax+1; i++ {
		many = append(many, int64(1000+i))
	}
	if err := srv.validateJobCC(ctx, orgID, ownerID, notifyWithCC(many...)); err == nil {
		t.Fatal("too many cc must be rejected")
	}
}

// 解析：按 id 取同组织用户，没邮箱的跳过；邮箱实时读 users 表
func TestJobCCResolution(t *testing.T) {
	srv, d, orgID, ownerID, otherID := newCCTestFixture(t)
	ctx := context.Background()

	if err := d.UpdateUserEmailByID(ctx, otherID, "bob@example.com"); err != nil {
		t.Fatal(err)
	}
	jobID, err := d.CreateAIJobWithSpec(ctx, orgID, ownerID, db.AIJobSpec{
		Name: "带抄送的任务", TargetType: "pipeline",
		TargetJSON: `{"type":"pipeline","definition":{"steps":[]}}`,
		NotifyJSON: string(notifyWithCC(otherID)),
	})
	if err != nil {
		t.Fatal(err)
	}
	job, err := d.GetAIJobAny(ctx, jobID)
	if err != nil || job == nil {
		t.Fatalf("get job: %v", err)
	}

	targets, skipped := srv.jobCCUsers(ctx, *job)
	if len(targets) != 1 || targets[0].ID != otherID || len(skipped) != 0 {
		t.Fatalf("targets=%+v skipped=%v", targets, skipped)
	}
	if emails := srv.jobCCEmails(ctx, *job); len(emails) != 1 || emails[0] != "bob@example.com" {
		t.Fatalf("emails = %v", emails)
	}

	// 清掉邮箱后：解析为空、被跳过
	if err := d.UpdateUserEmailByID(ctx, otherID, ""); err != nil {
		t.Fatal(err)
	}
	targets, skipped = srv.jobCCUsers(ctx, *job)
	if len(targets) != 0 || len(skipped) != 1 {
		t.Fatalf("no-email case: targets=%+v skipped=%v", targets, skipped)
	}
}

// 抄送标题带前缀，便于和本人那封区分
func TestCCInboxSubject(t *testing.T) {
	if got := ccInboxSubject("每日观察"); got != "抄送 · 每日观察" {
		t.Fatalf("subject = %q", got)
	}
}
