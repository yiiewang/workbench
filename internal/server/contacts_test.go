package server

import (
	"context"
	"net/http"
	"strconv"
	"testing"
)

// 邮箱联系人：录入 → 目录可选（禁用）→ 登录被拒 → 管理员启用后可登录
func TestEmailContactFlow(t *testing.T) {
	e, d, secret, _ := setupTestServer(t)
	tok := createUser(t, d, secret, "org1", "alice", "p") // id=1

	// 录入外部邮箱（大小写归一化）
	obj := e.POST("/api/users/contacts").WithHeader("Authorization", authHeader(tok)).
		WithJSON(map[string]any{"email": "Partner@External.dev", "nickname": "Tony~郭"}).
		Expect().Status(http.StatusOK).JSON().Object()
	contactID := int64(obj.Value("data").Object().Value("id").Number().Raw())
	obj.Value("data").Object().Value("disabled").Boolean().True()
	obj.Value("data").Object().Value("nickname").Equal("Tony~郭")

	// 幂等
	e.POST("/api/users/contacts").WithHeader("Authorization", authHeader(tok)).
		WithJSON(map[string]any{"email": "partner@external.dev"}).
		Expect().Status(http.StatusOK).JSON().Object().
		Value("data").Object().Value("id").Number().Equal(contactID)

	// 目录可见且标记禁用
	list := e.GET("/api/users/directory").WithHeader("Authorization", authHeader(tok)).
		Expect().Status(http.StatusOK).JSON().Object().Value("data").Object().Value("users").Array()
	found := false
	for _, item := range list.Iter() {
		if int64(item.Object().Value("id").Number().Raw()) == contactID {
			item.Object().Value("disabled").Boolean().True()
			item.Object().Value("nickname").Equal("Tony~郭")
			found = true
		}
	}
	if !found {
		t.Fatal("contact missing from directory")
	}

	// 启用前不能登录（无密码）
	e.POST("/api/login").WithJSON(map[string]string{
		"account": "partner@external.dev", "password": "whatever",
	}).Expect().Status(http.StatusForbidden)

	// 管理员列表能看到并带 disabled 标记
	adminTok := createAdminUser(t, d, secret, "org1", "root", "p2")
	users := e.GET("/api/admin/users").WithHeader("Authorization", authHeader(adminTok)).
		Expect().Status(http.StatusOK).JSON().Object().Value("data").Object().Value("users").Array()
	seen := false
	for _, item := range users.Iter() {
		if int64(item.Object().Value("id").Number().Raw()) == contactID {
			item.Object().Value("disabled").Boolean().True()
			seen = true
		}
	}
	if !seen {
		t.Fatal("contact missing from admin users")
	}

	// 激活必须设置密码
	e.POST("/api/admin/users/"+strconv.FormatInt(contactID, 10)+"/activate").
		WithHeader("Authorization", authHeader(adminTok)).
		WithJSON(map[string]any{"password": ""}).
		Expect().Status(http.StatusBadRequest)

	// 启用（改名 + 设密码）
	e.POST("/api/admin/users/"+strconv.FormatInt(contactID, 10)+"/activate").
		WithHeader("Authorization", authHeader(adminTok)).
		WithJSON(map[string]any{"password": "p123456", "name": "partner-user"}).
		Expect().Status(http.StatusOK)
	// disabled 字段 omitempty：启用后应从响应消失（db 侧再确认一次）
	if u, err := d.GetUserByID(context.Background(), contactID); err != nil || u == nil || u.Disabled {
		t.Fatalf("user still disabled after activate: %+v, %v", u, err)
	}

	// 启用后可以登录
	e.POST("/api/login").WithJSON(map[string]string{
		"account": "partner@external.dev", "password": "p123456",
	}).Expect().Status(http.StatusOK).JSON().Object().
		Value("data").Object().Value("user").Object().Value("userName").Equal("partner-user")
}

// 任务抄送校验：禁用账户可作为抄送对象（同组织关系校验不限状态）
func TestTaskCCAllowsDisabledContact(t *testing.T) {
	e, d, secret, _ := setupTestServer(t)
	tok := createUser(t, d, secret, "org1", "alice", "p")

	obj := e.POST("/api/users/contacts").WithHeader("Authorization", authHeader(tok)).
		WithJSON(map[string]any{"email": "cc@external.dev"}).
		Expect().Status(http.StatusOK).JSON().Object()
	contactID := int64(obj.Value("data").Object().Value("id").Number().Raw())

	e.POST("/api/tasks/t1").WithHeader("Authorization", authHeader(tok)).
		WithJSON(map[string]any{
			"task": map[string]any{
				"id": "t1", "title": "x", "status": "todo", "sortOrder": 1,
				"cc": []int64{contactID},
			},
			"baseRevision": 1,
		}).Expect().Status(http.StatusOK).JSON().Object().Value("code").Equal(0)
}
