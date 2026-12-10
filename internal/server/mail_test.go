package server

// /api/mail：列表只看自己的、详情带正文、他人 404、来源过滤、CSV 导出。

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/yiiewang/workbench/internal/db"
)

func TestHandler_MailLogs(t *testing.T) {
	e, d, secret, _ := setupTestServer(t)
	tok := createUser(t, d, secret, "org1", "alice", "p")
	createUser(t, d, secret, "org1", "bob", "p")

	ctx := context.Background()
	orgID, aliceID, _, _, _, err := d.FindUserByName(ctx, "org1", "alice")
	if err != nil {
		t.Fatal(err)
	}
	_, bobID, _, _, _, err := d.FindUserByName(ctx, "org1", "bob")
	if err != nil {
		t.Fatal(err)
	}

	id1, err := d.InsertMailLog(ctx, db.MailLog{
		OrgID: orgID, UserID: aliceID, Source: "task.reminder", To: "alice@ex.com",
		CC: []string{"bob@ex.com"}, Subject: "任务提醒：写周报", Body: "完整正文",
		Status: "sent", SentAt: "2026-12-09 09:00:00",
		RelatedType: "task", RelatedID: "t1", RelatedLabel: "写周报",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.InsertMailLog(ctx, db.MailLog{
		OrgID: orgID, UserID: aliceID, Source: "job.run", To: "alice@ex.com",
		Subject: "每日观察", Body: "任务结果", Status: "failed", Error: "smtp down",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := d.InsertMailLog(ctx, db.MailLog{
		OrgID: orgID, UserID: bobID, Source: "tool.send_email", To: "bob@ex.com",
		Subject: "别人的信", Body: "x", Status: "sent",
	}); err != nil {
		t.Fatal(err)
	}

	// 列表：只回自己的两封，不带正文全文
	raw := e.GET("/api/mail").WithHeader("Authorization", authHeader(tok)).
		Expect().Status(http.StatusOK).Body().Raw()
	var wrapper struct {
		Data struct {
			Mails []struct {
				ID          int64  `json:"id"`
				Source      string `json:"source"`
				Subject     string `json:"subject"`
				Body        string `json:"body"`
				BodyPreview string `json:"bodyPreview"`
			} `json:"mails"`
			Total int `json:"total"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(raw), &wrapper); err != nil {
		t.Fatal(err)
	}
	if wrapper.Data.Total != 2 || len(wrapper.Data.Mails) != 2 {
		t.Fatalf("list = %d / total %d, want 2", len(wrapper.Data.Mails), wrapper.Data.Total)
	}
	for _, m := range wrapper.Data.Mails {
		if m.Body != "" || m.BodyPreview == "" {
			t.Fatalf("list should not carry body: %+v", m)
		}
	}

	// 来源过滤
	raw = e.GET("/api/mail").WithURL("?source=job.run").WithHeader("Authorization", authHeader(tok)).
		Expect().Status(http.StatusOK).Body().Raw()
	if err := json.Unmarshal([]byte(raw), &wrapper); err != nil {
		t.Fatal(err)
	}
	if wrapper.Data.Total != 1 || wrapper.Data.Mails[0].Source != "job.run" {
		t.Fatalf("source filter = %+v", wrapper.Data.Mails)
	}

	// 详情：正文全文 + 抄送
	raw = e.GET("/api/mail/" + strconv.FormatInt(id1, 10)).WithHeader("Authorization", authHeader(tok)).
		Expect().Status(http.StatusOK).Body().Raw()
	var detail struct {
		Data struct {
			Mail struct {
				Body string   `json:"body"`
				CC   []string `json:"cc"`
			} `json:"mail"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(raw), &detail); err != nil {
		t.Fatal(err)
	}
	if detail.Data.Mail.Body != "完整正文" || len(detail.Data.Mail.CC) != 1 {
		t.Fatalf("detail = %+v", detail.Data.Mail)
	}

	// 别人的记录不可见（404）
	if _, err := d.InsertMailLog(ctx, db.MailLog{OrgID: orgID, UserID: bobID, Source: "task.due", To: "bob@ex.com", Subject: "b", Status: "sent"}); err != nil {
		t.Fatal(err)
	}
	list, _, _ := d.ListMailLogs(ctx, orgID, bobID, false, db.MailLogFilter{Source: "task.due"}, 10, 0)
	if len(list) != 1 {
		t.Fatal("setup: bob should have one task.due row")
	}
	e.GET("/api/mail/" + strconv.FormatInt(list[0].ID, 10)).WithHeader("Authorization", authHeader(tok)).
		Expect().Status(http.StatusNotFound)

	// 导出：CSV 头 + BOM
	resp := e.GET("/api/mail/export").WithHeader("Authorization", authHeader(tok)).
		Expect().Status(http.StatusOK)
	if ct := resp.Header("Content-Type").Raw(); !strings.Contains(ct, "text/csv") {
		t.Fatalf("content-type = %q", ct)
	}
	body := resp.Body().Raw()
	if !strings.Contains(body, "任务提醒：写周报") || !strings.Contains(body, "source") {
		t.Fatalf("csv body = %q", body[:min(len(body), 200)])
	}
}
