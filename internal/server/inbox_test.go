package server

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/yiiewang/workbench/internal/db"
)

// 站内信接口：列表带未读数、全部已读后未读归零（docs/08 P1）。
func TestInboxAPIListAndReadAll(t *testing.T) {
	e, d, secret, _ := setupTestServer(t)
	tok := createUser(t, d, secret, "acme", "alice", "pw123456")
	ctx := context.Background()
	orgID, uid, _, _, _, err := d.FindUserByName(ctx, "acme", "alice")
	if err != nil {
		t.Fatalf("find user: %v", err)
	}
	for _, sub := range []string{"每日工作总结", "失败 · A股收盘总结"} {
		if _, err := d.InsertInboxMessage(ctx, db.InboxMessage{
			OrgID: orgID, UserID: uid, Source: "job_run", Subject: sub, Body: "正文", Link: "/jobs?id=9",
		}); err != nil {
			t.Fatalf("insert inbox: %v", err)
		}
	}

	type inboxResp struct {
		Messages []struct {
			ID      int64  `json:"id"`
			Subject string `json:"subject"`
			ReadAt  string `json:"readAt"`
		} `json:"messages"`
		Unread int `json:"unread"`
	}
	listInbox := func() inboxResp {
		body := e.GET("/api/inbox").WithHeader("Authorization", authHeader(tok)).
			Expect().Status(200).Body().Raw()
		var wrapper struct {
			Data inboxResp `json:"data"`
		}
		if err := json.Unmarshal([]byte(body), &wrapper); err != nil {
			t.Fatalf("decode: %v (%s)", err, body)
		}
		return wrapper.Data
	}

	got := listInbox()
	if got.Unread != 2 || len(got.Messages) != 2 {
		t.Fatalf("unread=%d messages=%d, want 2/2", got.Unread, len(got.Messages))
	}
	if got.Messages[0].Subject != "失败 · A股收盘总结" {
		t.Fatalf("newest first expected, got %q", got.Messages[0].Subject)
	}

	e.POST("/api/inbox/read-all").WithHeader("Authorization", authHeader(tok)).
		Expect().Status(200)

	got = listInbox()
	if got.Unread != 0 {
		t.Fatalf("unread after read-all = %d, want 0", got.Unread)
	}
	for _, m := range got.Messages {
		if m.ReadAt == "" {
			t.Fatalf("message %d still unread", m.ID)
		}
	}
}

// 审计导出：CSV 内容与过滤规则（docs/08 P2）。
func TestAuditAPIExportCSV(t *testing.T) {
	e, d, secret, _ := setupTestServer(t)
	tok := createUser(t, d, secret, "acme", "carol", "pw123456")
	ctx := context.Background()
	orgID, uid, _, _, _, err := d.FindUserByName(ctx, "acme", "carol")
	if err != nil {
		t.Fatalf("find user: %v", err)
	}
	if err := d.InsertAuditLog(ctx, db.AuditLog{
		OrgID: orgID, UserID: uid, Action: "job.run.finish", TargetType: "job", TargetID: "42",
		Trigger: "cron", Status: "ok", DurationMs: 1200, Channels: "inbox", Detail: `{"attempts":1}`,
	}); err != nil {
		t.Fatalf("insert audit: %v", err)
	}
	resp := e.GET("/api/audit/export").WithURL("?target=job&id=42").
		WithHeader("Authorization", authHeader(tok)).Expect().Status(200)
	if ct := resp.Header("Content-Type").Raw(); !strings.Contains(ct, "text/csv") {
		t.Fatalf("content-type = %q, want text/csv", ct)
	}
	if cd := resp.Header("Content-Disposition").Raw(); !strings.Contains(cd, "attachment") {
		t.Fatalf("content-disposition = %q, want attachment", cd)
	}
	body := resp.Body().Raw()
	for _, want := range []string{"job.run.finish", "42", "inbox", "attempts"} {
		if !strings.Contains(body, want) {
			t.Fatalf("csv missing %q: %s", want, body)
		}
	}
}

// 收件人参数级预授权：本人地址放行；他人地址必须 email:<地址> 精确授权。
func TestEmailRecipientAllowed(t *testing.T) {
	cases := []struct {
		name       string
		to         string
		own        string
		allowWrite []string
		wantErr    bool
	}{
		{"缺省发本人", "", "me@x.dev", nil, false},
		{"本人地址", "me@x.dev", "me@x.dev", nil, false},
		{"本人地址大小写", "ME@X.DEV", "me@x.dev", nil, false},
		{"他人未授权", "boss@x.dev", "me@x.dev", []string{"send_email"}, true},
		{"他人已授权", "boss@x.dev", "me@x.dev", []string{"send_email", "email:boss@x.dev"}, false},
		{"他人已授权大小写", "Boss@X.dev", "me@x.dev", []string{"email:boss@x.dev"}, false},
		{"非法地址", "boss", "me@x.dev", []string{"email:boss"}, true},
	}
	for _, c := range cases {
		err := emailRecipientAllowed(c.to, c.own, c.allowWrite)
		if (err != nil) != c.wantErr {
			t.Fatalf("%s: err=%v, wantErr=%v", c.name, err, c.wantErr)
		}
	}
}

// 审计查询：本人能看到自己任务的执行记录，且能按 target 过滤。
func TestAuditAPIFilterByTarget(t *testing.T) {
	e, d, secret, _ := setupTestServer(t)
	tok := createUser(t, d, secret, "acme", "bob", "pw123456")
	ctx := context.Background()
	orgID, uid, _, _, _, err := d.FindUserByName(ctx, "acme", "bob")
	if err != nil {
		t.Fatalf("find user: %v", err)
	}
	for _, action := range []string{"job.run.start", "job.run.finish"} {
		if err := d.InsertAuditLog(ctx, db.AuditLog{
			OrgID: orgID, UserID: uid, Action: action, TargetType: "job", TargetID: "9",
			Trigger: "manual", Status: "ok", Channels: "inbox",
		}); err != nil {
			t.Fatalf("insert audit: %v", err)
		}
	}
	if err := d.InsertAuditLog(ctx, db.AuditLog{
		OrgID: orgID, UserID: uid, Action: "notify.email", TargetType: "user", TargetID: "1",
	}); err != nil {
		t.Fatalf("insert audit: %v", err)
	}

	body := e.GET("/api/audit").WithURL("?target=job&id=9").
		WithHeader("Authorization", authHeader(tok)).Expect().Status(200).Body().Raw()
	var wrapper struct {
		Data struct {
			Logs []struct {
				Action     string `json:"action"`
				TargetType string `json:"targetType"`
				TargetID   string `json:"targetId"`
			} `json:"logs"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(body), &wrapper); err != nil {
		t.Fatalf("decode: %v (%s)", err, body)
	}
	if len(wrapper.Data.Logs) != 2 {
		t.Fatalf("logs = %d, want 2（只应返回 target=job&id=9 的两条）", len(wrapper.Data.Logs))
	}
	for _, l := range wrapper.Data.Logs {
		if l.TargetType != "job" || l.TargetID != "9" {
			t.Fatalf("unexpected row: %+v", l)
		}
	}
}
