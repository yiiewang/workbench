package server

import (
	"context"
	"testing"

	"github.com/yiiewang/workbench/internal/db"
)

// 回复语义：首次写 replied_at、返回预填、幂等不覆盖首次时间、越权不可读
func TestInboxReply(t *testing.T) {
	_, d := newAIJobSaveTestServer(t)
	ctx := context.Background()
	orgID, err := d.EnsureOrg(ctx, "acme")
	if err != nil {
		t.Fatal(err)
	}
	userID, err := d.UpsertUser(ctx, orgID, "alice", "hash", db.RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}
	id, err := d.InsertInboxMessage(ctx, db.InboxMessage{
		OrgID: orgID, UserID: userID, Source: "observation",
		Subject: "定重码问了三次", Body: "正文", Link: "/chat",
	})
	if err != nil {
		t.Fatal(err)
	}

	msg, found, err := d.MarkInboxReplied(ctx, userID, id)
	if err != nil || !found {
		t.Fatalf("reply: %v %v", found, err)
	}
	if msg.Subject != "定重码问了三次" || msg.Link != "/chat" {
		t.Fatalf("msg = %+v", msg)
	}
	prefill := inboxReplyPrefill(msg.CreatedAt, msg.Subject)
	if prefill == "" || len(prefill) < 10 {
		t.Fatalf("prefill = %q", prefill)
	}

	// 幂等：再次调用仍是 found，且 replied_at 不被覆盖（这里只看不报错）
	if _, found, err := d.MarkInboxReplied(ctx, userID, id); !found || err != nil {
		t.Fatalf("second reply: %v %v", found, err)
	}

	// 越权：别人点不到
	other, _ := d.UpsertUser(ctx, orgID, "bob", "hash", db.RoleIDUser)
	if _, found, _ := d.MarkInboxReplied(ctx, other, id); found {
		t.Fatal("other user must not read the message")
	}
}
