package server

// send_email 抄送：入参解析、归一、逐地址预授权、事件载荷。

import (
	"context"
	"strings"
	"testing"

	"github.com/kataras/iris/v12"
	"github.com/yiiewang/workbench/internal/db"
	"github.com/yiiewang/workbench/internal/schedule"
)

// emailTestUser 建一个带邮箱的用户，返回 orgID/userID
func emailTestUser(t *testing.T, d *db.DB) (int64, int64) {
	t.Helper()
	orgID, err := d.EnsureOrg(context.Background(), "org")
	if err != nil {
		t.Fatal(err)
	}
	uid, err := d.UpsertUserWithEmail(context.Background(), orgID, "alice", "alice@wb.test", "hash", db.RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}
	return orgID, uid
}

// captureNotify 订阅 user.notify，返回已发布事件的快照函数
func captureNotify(srv *Server) func() []schedule.UserNotifyEvent {
	var events []schedule.UserNotifyEvent
	srv.bus.Subscribe(schedule.TopicUserNotify, func(_ context.Context, evt schedule.Event) {
		if e, ok := evt.Payload.(schedule.UserNotifyEvent); ok {
			events = append(events, e)
		}
	})
	return func() []schedule.UserNotifyEvent { return events }
}

func TestSendEmailCC(t *testing.T) {
	srv, d := newAIJobSaveTestServer(t)
	orgID, uid := emailTestUser(t, d)
	events := captureNotify(srv)

	// 字符串写法（库里已有的编排定义就是这种）：逗号分隔 + 本人 + 重复 + 空白
	allowWrite := []string{"send_email", "email:bob@x.test", "email:carol@x.test"}
	out := srv.withToolContext(context.Background(), orgID, uid, func(ictx iris.Context) any {
		ictx.Values().Set("jobAllowWrite", allowWrite)
		return execSendEmail(srv, ictx, map[string]any{
			"subject": "A股收盘总结",
			"body":    "正文",
			"cc":      " bob@x.test, carol@x.test ,alice@wb.test,BOB@x.test",
		})
	})
	m, ok := out.(map[string]any)
	if !ok || m["error"] != nil {
		t.Fatalf("send_email(cc) = %+v", out)
	}
	cc, _ := m["cc"].([]string)
	if len(cc) != 2 || cc[0] != "bob@x.test" || cc[1] != "carol@x.test" {
		t.Fatalf("cc = %v, want [bob carol]（本人剔除、重复去重、保序）", cc)
	}

	evs := events()
	if len(evs) != 1 {
		t.Fatalf("events = %d, want 1", len(evs))
	}
	if evs[0].To != "alice@wb.test" {
		t.Fatalf("to = %q", evs[0].To)
	}
	if strings.Join(evs[0].CC, ",") != "bob@x.test,carol@x.test" {
		t.Fatalf("event cc = %v", evs[0].CC)
	}
	if evs[0].Source != "tool.send_email" {
		t.Fatalf("source = %q", evs[0].Source)
	}
}

// 数组写法同样可用（模型按 schema 给的就是数组）
func TestSendEmailCCArray(t *testing.T) {
	srv, d := newAIJobSaveTestServer(t)
	orgID, uid := emailTestUser(t, d)
	events := captureNotify(srv)

	out := srv.withToolContext(context.Background(), orgID, uid, func(ictx iris.Context) any {
		ictx.Values().Set("jobAllowWrite", []string{"send_email", "email:bob@x.test"})
		return execSendEmail(srv, ictx, map[string]any{
			"subject": "s", "body": "b",
			"cc": []any{"bob@x.test"},
		})
	})
	if m, ok := out.(map[string]any); !ok || m["error"] != nil {
		t.Fatalf("send_email(array cc) = %+v", out)
	}
	evs := events()
	if len(evs) != 1 || len(evs[0].CC) != 1 || evs[0].CC[0] != "bob@x.test" {
		t.Fatalf("event cc = %+v", evs)
	}
}

// 任一 cc 未授权：整封拒绝，且不发布事件（避免"部分发出"被当成成功）
func TestSendEmailCCUnauthorizedRejectsWholeMail(t *testing.T) {
	srv, d := newAIJobSaveTestServer(t)
	orgID, uid := emailTestUser(t, d)
	events := captureNotify(srv)

	out := srv.withToolContext(context.Background(), orgID, uid, func(ictx iris.Context) any {
		ictx.Values().Set("jobAllowWrite", []string{"send_email", "email:bob@x.test"})
		return execSendEmail(srv, ictx, map[string]any{
			"subject": "s", "body": "b",
			"cc": []any{"bob@x.test", "evil@x.test"},
		})
	})
	m, ok := out.(map[string]any)
	if !ok || m["error"] == nil {
		t.Fatalf("unauthorized cc should fail whole mail: %+v", out)
	}
	if msg, _ := m["error"].(string); !strings.Contains(msg, "evil@x.test") {
		t.Fatalf("error should name the address: %v", m["error"])
	}
	if evs := events(); len(evs) != 0 {
		t.Fatalf("no event expected on rejection, got %+v", evs)
	}
}

// 抄送上限 10：超了直接拒绝
func TestSendEmailCCLimit(t *testing.T) {
	srv, d := newAIJobSaveTestServer(t)
	orgID, uid := emailTestUser(t, d)

	cc := make([]string, 0, sendEmailMaxCC+1)
	allow := []string{"send_email"}
	for i := 0; i <= sendEmailMaxCC; i++ {
		addr := "u" + string(rune('a'+i)) + "@x.test"
		cc = append(cc, addr)
		allow = append(allow, "email:"+addr)
	}
	out := srv.withToolContext(context.Background(), orgID, uid, func(ictx iris.Context) any {
		ictx.Values().Set("jobAllowWrite", allow)
		return execSendEmail(srv, ictx, map[string]any{"subject": "s", "body": "b", "cc": cc})
	})
	m, ok := out.(map[string]any)
	if !ok || m["error"] == nil || !strings.Contains(m["error"].(string), "too many cc") {
		t.Fatalf("cc over limit should fail: %+v", out)
	}
}

// 入参解析：数组 / 字符串（半角、全角、分号、换行）/ nil
func TestEmailCCArgs(t *testing.T) {
	cases := []struct {
		in   any
		want int
	}{
		{nil, 0},
		{"a@x,b@x", 2},
		{"a@x；b@x", 2},
		{"a@x，b@x;c@x\nd@x", 4},
		{[]any{"a@x", "b@x"}, 2},
		{[]string{"a@x"}, 1},
		{123, 0},
	}
	for _, c := range cases {
		if got := emailCCArgs(c.in); len(got) != c.want {
			t.Fatalf("emailCCArgs(%#v) = %v, want %d items", c.in, got, c.want)
		}
	}
}
