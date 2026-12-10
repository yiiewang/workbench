package server

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"testing"
)

// 昵称：自助修改 → userinfo / login 展示名回退；长度上限；清空恢复登录名
func TestNicknameSelfService(t *testing.T) {
	e, d, secret, _ := setupTestServer(t)
	tok := createUser(t, d, secret, "org1", "alice", "pass123")

	// 设置昵称
	e.POST("/api/profile/nickname").WithHeader("Authorization", authHeader(tok)).
		WithJSON(map[string]any{"nickname": "小艾"}).Expect().Status(http.StatusOK)

	// userinfo 返回昵称与登录名
	obj := e.GET("/api/userinfo").WithHeader("Authorization", authHeader(tok)).
		Expect().Status(http.StatusOK).JSON().Object()
	obj.Value("data").Object().Value("user").Object().
		Value("nickname").Equal("小艾")
	obj.Value("data").Object().Value("user").Object().
		Value("userName").Equal("alice")

	// 登录响应展示名用昵称
	obj = e.POST("/api/login").WithJSON(map[string]string{
		"account": "alice@example.com", "password": "pass123",
	}).Expect().Status(http.StatusOK).JSON().Object()
	obj.Value("data").Object().Value("user").Object().Value("userName").Equal("小艾")

	// 超长（25 个汉字）→ 400
	e.POST("/api/profile/nickname").WithHeader("Authorization", authHeader(tok)).
		WithJSON(map[string]any{"nickname": strings.Repeat("昵", 25)}).
		Expect().Status(http.StatusBadRequest)

	// 清空 → 展示回退登录名
	e.POST("/api/profile/nickname").WithHeader("Authorization", authHeader(tok)).
		WithJSON(map[string]any{"nickname": ""}).Expect().Status(http.StatusOK)
	e.GET("/api/userinfo").WithHeader("Authorization", authHeader(tok)).
		Expect().Status(http.StatusOK).JSON().Object().
		Value("data").Object().Value("user").Object().Value("nickname").Equal("")
}

// 管理端：创建带昵称 + 编辑改昵称，列表返回 nickname
func TestNicknameAdmin(t *testing.T) {
	e, d, secret, _ := setupTestServer(t)
	adminTok := createAdminUser(t, d, secret, "org1", "root", "p") // id=1
	ctx := context.Background()

	// 创建带昵称
	obj := e.POST("/api/admin/users").WithHeader("Authorization", authHeader(adminTok)).
		WithJSON(map[string]any{
			"org": "org1", "name": "bob", "nickname": "小波",
			"password": "p1", "roleId": 2, "email": "bob@example.com",
		}).Expect().Status(http.StatusOK).JSON().Object()
	uid := int64(obj.Value("data").Object().Value("id").Number().Raw())
	obj.Value("data").Object().Value("nickname").Equal("小波")

	// 列表返回 nickname
	list := e.GET("/api/admin/users").WithHeader("Authorization", authHeader(adminTok)).
		Expect().Status(http.StatusOK).JSON().Object().Value("data").Object().Value("users").Array()
	found := false
	for _, item := range list.Iter() {
		if int64(item.Object().Value("id").Number().Raw()) == uid {
			item.Object().Value("nickname").Equal("小波")
			found = true
		}
	}
	if !found {
		t.Fatal("created user not in list")
	}

	// 编辑改昵称；登录名 name 不受影响
	e.PATCH("/api/admin/users/"+strconv.FormatInt(uid, 10)).WithHeader("Authorization", authHeader(adminTok)).
		WithJSON(map[string]any{"nickname": "波波"}).Expect().Status(http.StatusOK)
	u, err := d.GetUserByID(ctx, uid)
	if err != nil || u == nil || u.Nickname != "波波" {
		t.Fatalf("nickname after update = %+v, %v", u, err)
	}
	if u.Name != "bob" {
		t.Fatalf("login name changed: %s", u.Name)
	}
}
