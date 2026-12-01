package server

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/yiiewang/workbench/internal/db"
)

// 全平台审计中间件：写请求留痕、读请求不留痕、字段归类与脱敏 IP。
func TestHTTPSAuditMiddleware(t *testing.T) {
	e, d, secret, _ := setupTestServer(t)
	tok := createUser(t, d, secret, "acme", "dave", "pw123456")

	// 写请求：修改通知邮箱（category=user）
	e.POST("/api/profile/email").WithJSON(map[string]any{"email": "dave@x.dev"}).
		WithHeader("Authorization", authHeader(tok)).Expect().Status(200)
	// 读请求：任务列表，不应产生审计
	e.GET("/api/tasks").WithHeader("Authorization", authHeader(tok)).Expect().Status(200)

	body := e.GET("/api/audit").WithHeader("Authorization", authHeader(tok)).
		Expect().Status(200).Body().Raw()
	var wrapper struct {
		Data struct {
			Logs []struct {
				Category string `json:"category"`
				Action   string `json:"action"`
				Trigger  string `json:"trigger"`
				Status   string `json:"status"`
				IP       string `json:"ip"`
				UserName string `json:"userName"`
				Detail   string `json:"detail"`
			} `json:"logs"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(body), &wrapper); err != nil {
		t.Fatalf("decode: %v (%s)", err, body)
	}
	var hit bool
	for _, l := range wrapper.Data.Logs {
		if strings.Contains(l.Action, "/api/tasks") {
			t.Fatalf("GET /api/tasks should not be audited: %+v", l)
		}
		if !strings.Contains(l.Action, "/api/profile/email") {
			continue
		}
		hit = true
		if l.Category != "user" || l.Trigger != "http" {
			t.Fatalf("category/trigger mismatch: %+v", l)
		}
		if l.UserName != "dave" {
			t.Fatalf("userName = %q, want dave（列表应带出用户名而不是只有 id）", l.UserName)
		}
		if !strings.HasPrefix(l.Action, "http.post ") {
			t.Fatalf("action should be http.post …, got %q", l.Action)
		}
		var detail map[string]any
		if err := json.Unmarshal([]byte(l.Detail), &detail); err != nil {
			t.Fatalf("detail not JSON: %v", l.Detail)
		}
		fields, _ := detail["fields"].([]any)
		if len(fields) != 1 || fields[0] != "email" {
			t.Fatalf("detail fields = %v, want [email]（只记字段名不记值）", fields)
		}
		if strings.Contains(l.Detail, "dave@x.dev") {
			t.Fatalf("detail leaked body value: %s", l.Detail)
		}
	}
	if !hit {
		t.Fatalf("no audit row for POST /api/profile/email: %s", body)
	}
}

// 审计保留：按 ts 清理窗口之前的记录，窗口内保留。
func TestPurgeAuditLogs(t *testing.T) {
	_, d, _, _ := setupTestServer(t)
	ctx := context.Background()
	if err := d.InsertAuditLog(ctx, db.AuditLog{
		TS: "2020-01-01 00:00:00", Action: "old", Category: "system",
	}); err != nil {
		t.Fatal(err)
	}
	if err := d.InsertAuditLog(ctx, db.AuditLog{
		TS: "2026-01-01 00:00:00", Action: "new", Category: "system",
	}); err != nil {
		t.Fatal(err)
	}
	n, err := d.PurgeAuditLogs(ctx, "2023-01-01 00:00:00")
	if err != nil {
		t.Fatalf("purge: %v", err)
	}
	if n != 1 {
		t.Fatalf("purged %d rows, want 1", n)
	}
	left, err := d.ListAuditLogs(ctx, 0, 0, true, "", "", "", 50)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(left) != 1 || left[0].Action != "new" {
		t.Fatalf("left rows = %+v, want 仅 new", left)
	}
}
