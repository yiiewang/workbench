package server

import (
	"context"
	"net/http"
	"testing"
)

// 登录支持邮箱 / 手机号 / 用户名三种唯一键
func TestHandler_LoginByIdentity(t *testing.T) {
	e, d, secret, _ := setupTestServer(t)
	_ = createUser(t, d, secret, "org1", "alice", "pass123") // 邮箱 alice@example.com

	ctx := context.Background()
	uid, err := d.FindUserIDByEmail(ctx, "alice@example.com")
	if err != nil || uid == 0 {
		t.Fatalf("find user: %d %v", uid, err)
	}
	if err := d.UpdateUserMobileByID(ctx, uid, "13800138000"); err != nil {
		t.Fatal(err)
	}

	for _, account := range []string{"alice@example.com", "13800138000", "alice", "ALICE"} {
		obj := e.POST("/api/login").WithJSON(map[string]string{
			"account": account, "password": "pass123",
		}).Expect().Status(http.StatusOK).JSON().Object()
		obj.Value("code").Equal(0)
		obj.Value("data").Object().Value("token").String().NotEqual("")
	}

	// 不存在的账号 → 403（Password not set / 用户不存在统一语义）
	e.POST("/api/login").WithJSON(map[string]string{
		"account": "nobody", "password": "pass123",
	}).Expect().Status(http.StatusForbidden)
}
