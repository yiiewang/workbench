package server

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/kataras/iris/v12/httptest"
	"github.com/yiiewang/workbench/internal/config"
	"github.com/yiiewang/workbench/internal/db"
)

// setupTestServer 构建一个带临时 DB + 临时静态目录的 Server，返回 httptest.Expect。
func setupTestServer(t *testing.T) (*httptest.Expect, *db.DB, []byte, string) {
	t.Helper()
	return setupTestServerWith(t, nil)
}

// setupTestServerWith 同 setupTestServer，但允许在构建前修改配置（如注入 admin_setup_token）。
func setupTestServerWith(t *testing.T, mutate func(*config.Config)) (*httptest.Expect, *db.DB, []byte, string) {
	t.Helper()
	// DB 用独立手动临时目录，避免异步访问日志 goroutine 占用 WAL 文件
	// 导致 t.TempDir 自动清理失败。
	dbDir, err := os.MkdirTemp("", "wbdb")
	if err != nil {
		t.Fatal(err)
	}
	d, err := db.Open(filepath.Join(dbDir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() {
		_ = d.Close()
		// 等待异步访问日志 goroutine 短暂退出，再尽力清理（忽略残留 WAL 导致的错误）
		time.Sleep(10 * time.Millisecond)
		_ = os.RemoveAll(dbDir)
	})

	staticDir := t.TempDir()
	cfg := config.DefaultConfig()
	cfg.Server.StaticDir = staticDir
	// 对话结束后会异步跑记忆抽取，给上游多打一次请求；
	// HTTP 用例的调用计数都按"只有对话本身"断言，这里默认关掉，
	// 需要验证抽取链路的用例自己打开（见 aimemory_extract_test.go）。
	off := false
	cfg.AI.Chat.MemoryExtract = &off
	if mutate != nil {
		mutate(cfg)
	}
	secret := []byte("test-secret-key")

	srv, err := New(d, cfg, secret, filepath.Join(t.TempDir(), "access.log"))
	if err != nil {
		t.Fatalf("new server: %v", err)
	}
	// 限流已迁移至 DB（每测试独立 temp DB，无需跨测试重置）
	return httptest.New(t, srv.App()), d, secret, staticDir
}

// createUser 创建一个带 bcrypt 哈希的用户，返回可直接用的 token。
// orgName/userName 是目录层的业务名；内部换算成整数 id 生成 token。
func createUser(t *testing.T, d *db.DB, secret []byte, orgName, userName, password string) string {
	t.Helper()
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	orgID, err := d.EnsureOrg(context.Background(), orgName)
	if err != nil {
		t.Fatal(err)
	}
	userID, err := d.UpsertUserWithEmail(context.Background(), orgID, userName, userName+"@example.com", hash, db.RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}
	return GenerateToken(userID, secret, 30)
}

// createAdminUser 创建一个 admin 角色用户，返回可直接用的 token。
func createAdminUser(t *testing.T, d *db.DB, secret []byte, orgName, userName, password string) string {
	t.Helper()
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	orgID, err := d.EnsureOrg(context.Background(), orgName)
	if err != nil {
		t.Fatal(err)
	}
	userID, err := d.UpsertUser(context.Background(), orgID, userName, hash, db.RoleIDAdmin)
	if err != nil {
		t.Fatal(err)
	}
	return GenerateToken(userID, secret, 30)
}

// createOrgAdminUser 创建一个 org_admin 角色用户，返回可直接用的 token。
func createOrgAdminUser(t *testing.T, d *db.DB, secret []byte, orgName, userName, password string) string {
	t.Helper()
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	orgID, err := d.EnsureOrg(context.Background(), orgName)
	if err != nil {
		t.Fatal(err)
	}
	userID, err := d.UpsertUser(context.Background(), orgID, userName, hash, db.RoleIDOrgAdmin)
	if err != nil {
		t.Fatal(err)
	}
	return GenerateToken(userID, secret, 30)
}

func authHeader(token string) string { return "Bearer " + token }

// userTestRoot 返回测试中用户的文件根目录: staticDir/{orgId}/{userId}/
func userTestRoot(staticDir, orgID, userID string) string {
	return filepath.Join(staticDir, orgID, userID)
}

// ============================================================
// 登录 / 设置密码
// ============================================================

func TestHandler_Login(t *testing.T) {
	e, d, secret, _ := setupTestServer(t)
	tok := createUser(t, d, secret, "org1", "alice", "pass123")

	// 正确密码 → 200 + token
	obj := e.POST("/api/login").WithJSON(map[string]string{
		"account": "alice@example.com", "password": "pass123",
	}).Expect().Status(http.StatusOK).JSON().Object()
	obj.Value("code").Equal(0)
	obj.Value("data").Object().Value("token").String().NotEqual("")
	obj.Value("data").Object().Value("user").Object().Value("userId").Equal(1)

	// 错误密码 → 401
	e.POST("/api/login").WithJSON(map[string]string{
		"account": "alice@example.com", "password": "wrong",
	}).Expect().Status(http.StatusUnauthorized).
		JSON().Object().Value("code").Equal(CodeInvalidPassword)

	// 缺字段 → 400
	e.POST("/api/login").WithJSON(map[string]string{
		"account": "alice@example.com",
	}).Expect().Status(http.StatusBadRequest)

	// token 可用
	e.GET("/api/me").WithHeader("Authorization", authHeader(tok)).
		Expect().Status(http.StatusOK).JSON().Object().Value("code").Equal(0)
}

func TestHandler_LoginWithoutOrg(t *testing.T) {
	e, d, secret, _ := setupTestServer(t)
	_ = createUser(t, d, secret, "org1", "alice", "pass123")

	// 只凭邮箱登录，不需要组织
	obj := e.POST("/api/login").WithJSON(map[string]string{
		"account": "alice@example.com", "password": "pass123",
	}).Expect().Status(http.StatusOK).JSON().Object()
	obj.Value("code").Equal(0)
	obj.Value("data").Object().Value("user").Object().Value("orgName").Equal("org1")

	// 错误密码 → 401
	e.POST("/api/login").WithJSON(map[string]string{
		"account": "alice@example.com", "password": "wrong",
	}).Expect().Status(http.StatusUnauthorized)
}

func TestHandler_LoginUserWithoutPassword(t *testing.T) {
	e, d, _, _ := setupTestServer(t)
	orgID, _ := d.EnsureOrg(context.Background(), "org1")
	_, _ = d.UpsertUser(context.Background(), orgID, "bob", "", db.RoleIDUser)

	e.POST("/api/login").WithJSON(map[string]string{
		"account": "bob@seed.local", "password": "anything",
	}).Expect().Status(http.StatusForbidden).
		JSON().Object().Value("code").Equal(CodePasswordNotSet)
}

func TestHandler_SetPassword_FirstInit(t *testing.T) {
	e, _, _, _ := setupTestServer(t)

	// 系统无任何用户时允许首次设置，且首个用户自动成为 admin
	obj := e.POST("/api/set-password").WithJSON(map[string]string{
		"orgId": "org1", "name": "admin", "email": "admin@org1.test", "newPassword": "secret123",
	}).Expect().Status(http.StatusOK).JSON().Object()
	obj.Value("code").Equal(0)
	obj.Value("data").Object().Value("token").NotNull()
	obj.Value("data").Object().Value("user").Object().Value("role").Equal("admin")

	// 系统已有用户后禁止开放注册
	e.POST("/api/set-password").WithJSON(map[string]string{
		"orgId": "org1", "email": "stranger@org1.test", "newPassword": "secret123",
	}).Expect().Status(http.StatusForbidden).
		JSON().Object().Value("code").Equal(CodeUserNotFound)
}

func TestHandler_SetPassword_ActivateEmptyPassword(t *testing.T) {
	e, d, _, _ := setupTestServer(t)
	// 预置一个空密码用户（模拟迁移来的存量用户），此时系统已有用户
	orgID, _ := d.EnsureOrg(context.Background(), "org1")
	_, _ = d.UpsertUser(context.Background(), orgID, "bob", "", db.RoleIDUser)

	// 空密码用户自助激活：应放行（修复原 HasAnyUser 恒真死代码）
	obj := e.POST("/api/set-password").WithJSON(map[string]string{
		"email": "bob@seed.local", "newPassword": "newpass1",
	}).Expect().Status(http.StatusOK).JSON().Object()
	obj.Value("code").Equal(0)
	// 激活不改变角色（仍为普通 user）
	obj.Value("data").Object().Value("user").Object().Value("role").Equal("user")
}

func TestHandler_SetPassword_SetupToken(t *testing.T) {
	// 配置引导码后：无 token / 错 token 均被拒，携带正确 token 才能完成首次初始化
	e, _, _, _ := setupTestServerWith(t, func(cfg *config.Config) {
		cfg.Auth.AdminSetupToken = "bootstrap-secret-1"
	})

	// 缺失 setupToken → 403
	e.POST("/api/set-password").WithJSON(map[string]string{
		"orgId": "org1", "email": "attacker@org1.test", "newPassword": "evil123",
	}).Expect().Status(http.StatusForbidden)

	// 错误 setupToken → 403
	e.POST("/api/set-password").WithJSON(map[string]string{
		"orgId": "org1", "email": "attacker@org1.test", "newPassword": "evil123", "setupToken": "wrong",
	}).Expect().Status(http.StatusForbidden)

	// 正确 setupToken → 200，且首个用户成为 admin
	obj := e.POST("/api/set-password").WithJSON(map[string]string{
		"orgId": "org1", "name": "founder", "email": "founder@org1.test", "newPassword": "good123", "setupToken": "bootstrap-secret-1",
	}).Expect().Status(http.StatusOK).JSON().Object()
	obj.Value("code").Equal(0)
	obj.Value("data").Object().Value("user").Object().Value("role").Equal("admin")

	// 初始化完成后：即使再带正确 token，也不能注册新用户（表非空路径不再校验 token）
	e.POST("/api/set-password").WithJSON(map[string]string{
		"orgId": "org1", "email": "stranger2@org1.test", "newPassword": "evil123", "setupToken": "bootstrap-secret-1",
	}).Expect().Status(http.StatusForbidden)
}

// ============================================================
// /api/me 鉴权
// ============================================================

func TestHandler_Me(t *testing.T) {
	e, d, secret, _ := setupTestServer(t)
	tok := createUser(t, d, secret, "org1", "alice", "p")

	e.GET("/api/me").Expect().Status(http.StatusUnauthorized) // 无 token

	obj := e.GET("/api/me").WithHeader("Authorization", authHeader(tok)).
		Expect().Status(http.StatusOK).JSON().Object()
	obj.Value("code").Equal(0)
	obj.Value("data").Object().Value("userId").Equal(1)

	// 过期 token → 401
	expired := GenerateToken(1, secret, -1)
	e.GET("/api/me").WithHeader("Authorization", authHeader(expired)).
		Expect().Status(http.StatusUnauthorized)
}

func TestHandler_Me_InvalidToken(t *testing.T) {
	e, _, _, _ := setupTestServer(t)
	e.GET("/api/me").WithHeader("Authorization", "Bearer garbage").
		Expect().Status(http.StatusUnauthorized)
}

// ============================================================
// /api/tasks
// ============================================================

func TestHandler_TasksJSON(t *testing.T) {
	e, d, secret, _ := setupTestServer(t)
	tok := createUser(t, d, secret, "org1", "alice", "p")

	e.GET("/api/tasks").Expect().Status(http.StatusUnauthorized) // 无 token

	e.GET("/api/tasks").WithHeader("Authorization", authHeader(tok)).
		Expect().Status(http.StatusOK).JSON().Object().Value("code").Equal(0)

	// 全量 PUT 已废弃：404（路由不存在）
	e.PUT("/api/tasks").WithHeader("Authorization", authHeader(tok)).
		WithJSON(map[string]any{}).Expect().Status(http.StatusNotFound)

	// 增量 POST 造数据（baseRevision 必填）
	e.POST("/api/tasks/t1").WithHeader("Authorization", authHeader(tok)).
		WithJSON(map[string]any{
			"task":         map[string]any{"id": "t1", "title": "first", "status": "todo", "sortOrder": 1},
			"baseRevision": 1,
		}).Expect().Status(http.StatusOK).JSON().Object().Value("code").Equal(0)

	// baseRevision 缺失 → 400
	e.POST("/api/tasks/t2").WithHeader("Authorization", authHeader(tok)).
		WithJSON(map[string]any{"task": map[string]any{"id": "t2", "title": "x"}}).
		Expect().Status(http.StatusBadRequest)

	e.GET("/api/tasks").WithHeader("Authorization", authHeader(tok)).
		Expect().Status(http.StatusOK).
		JSON().Object().Value("data").Object().Value("orgs").NotNull()
}

// TestHandler_TaskOptimisticLock 增量接口乐观锁：
//   - baseRevision 与服务端一致 → 成功，revision 递增并返回
//   - baseRevision 落后（他端已写入）→ 409 + 服务端任务副本与当前 revision
//   - 不带 baseRevision（旧客户端）→ 跳过校验直接写入
func TestHandler_TaskOptimisticLock(t *testing.T) {
	e, d, secret, _ := setupTestServer(t)
	tok := createUser(t, d, secret, "org1", "alice", "p")

	// 新增任务（baseRevision=1 初始版本号），revision: 1 + 1 = 2
	task := map[string]any{"id": "t1", "title": "v1", "status": "todo", "sortOrder": 1}
	e.POST("/api/tasks/t1").WithHeader("Authorization", authHeader(tok)).
		WithJSON(map[string]any{"task": task, "baseRevision": 1}).
		Expect().Status(http.StatusOK).JSON().Object().Value("data").Object().Value("revision").Number().Equal(2)

	// baseRevision 正确 → 成功，revision 递增
	task2 := map[string]any{"id": "t1", "title": "v2", "status": "todo", "sortOrder": 1}
	rev2 := e.PATCH("/api/tasks/t1").WithHeader("Authorization", authHeader(tok)).
		WithJSON(map[string]any{"task": task2, "baseRevision": 2}).
		Expect().Status(http.StatusOK).JSON().Object().Value("data").Object().Value("revision").Number().Raw()
	if rev2 != 3 {
		t.Fatalf("revision after patch = %v, want 3", rev2)
	}

	// baseRevision 落后 → 409，data 带服务端任务副本（title=v2）与当前 revision
	conflict := e.PATCH("/api/tasks/t1").WithHeader("Authorization", authHeader(tok)).
		WithJSON(map[string]any{"task": map[string]any{"id": "t1", "title": "stale", "status": "todo"}, "baseRevision": 2}).
		Expect().Status(http.StatusConflict).JSON().Object()
	conflict.Value("code").Equal(CodeTaskConflict)
	conflict.Value("data").Object().Value("task").Object().Value("title").Equal("v2")
	conflict.Value("data").Object().Value("revision").Number().Equal(3)

	// 轻量版本号端点
	e.GET("/api/tasks/revision").WithHeader("Authorization", authHeader(tok)).
		Expect().Status(http.StatusOK).JSON().Object().Value("data").Object().Value("revision").Number().Equal(3)
}

// ============================================================
// /api/tree
// ============================================================

func TestHandler_Tree(t *testing.T) {
	e, d, secret, staticDir := setupTestServer(t)
	tok := createUser(t, d, secret, "org1", "alice", "p")

	// 文件必须创建在用户根目录 staticDir/{orgId}/{userId}/ 下
	userRoot := userTestRoot(staticDir, "org1", "alice")
	_ = os.MkdirAll(userRoot, 0755)
	_ = os.WriteFile(filepath.Join(userRoot, "a.txt"), []byte("hello"), 0644)
	_ = os.MkdirAll(filepath.Join(userRoot, "sub"), 0755)

	obj := e.GET("/api/tree").WithHeader("Authorization", authHeader(tok)).
		Expect().Status(http.StatusOK).JSON().Object()
	obj.Value("code").Equal(0)
	obj.Value("data").Object().Value("files").Array().NotEmpty()
	obj.Value("data").Object().Value("dirs").Array().NotEmpty()
}

// ============================================================
// 分享 CRUD
// ============================================================

func TestHandler_ShareCreateAccessDelete(t *testing.T) {
	e, d, secret, staticDir := setupTestServer(t)
	tok := createUser(t, d, secret, "org1", "alice", "p")
	userRoot := userTestRoot(staticDir, "org1", "alice")
	_ = os.MkdirAll(userRoot, 0755)
	_ = os.WriteFile(filepath.Join(userRoot, "doc.md"), []byte("# hi"), 0644)

	// 无 token → 401
	e.POST("/api/share").WithJSON(map[string]string{"resourcePath": "/doc.md"}).
		Expect().Status(http.StatusUnauthorized)

	// 创建分享
	shareToken := e.POST("/api/share").WithHeader("Authorization", authHeader(tok)).
		WithJSON(map[string]string{"resourcePath": "/doc.md"}).
		Expect().Status(http.StatusOK).JSON().Object().Value("data").Object().Value("token").String().Raw()

	// 公开访问
	e.GET("/api/share/" + shareToken).Expect().Status(http.StatusOK).
		JSON().Object().Value("data").Object().Value("fileName").Equal("doc.md")

	// 取 id 撤销
	id := e.GET("/api/share").WithHeader("Authorization", authHeader(tok)).
		Expect().Status(http.StatusOK).
		JSON().Object().Value("data").Object().Value("shares").Array().First().Object().Value("id").String().Raw()

	e.DELETE("/api/share/"+id).WithHeader("Authorization", authHeader(tok)).
		Expect().Status(http.StatusOK).JSON().Object().Value("code").Equal(0)

	// 撤销后访问 → 404
	e.GET("/api/share/" + shareToken).Expect().Status(http.StatusNotFound)
}

func TestHandler_ShareWithPassword(t *testing.T) {
	e, d, secret, staticDir := setupTestServer(t)
	tok := createUser(t, d, secret, "org1", "alice", "p")
	userRoot := userTestRoot(staticDir, "org1", "alice")
	_ = os.MkdirAll(userRoot, 0755)
	_ = os.WriteFile(filepath.Join(userRoot, "secret.md"), []byte("top"), 0644)

	shareToken := e.POST("/api/share").WithHeader("Authorization", authHeader(tok)).
		WithJSON(map[string]string{"resourcePath": "/secret.md", "password": "pw"}).
		Expect().Status(http.StatusOK).JSON().Object().Value("data").Object().Value("token").String().Raw()

	// 无密码 → 401 PasswordRequired
	e.GET("/api/share/" + shareToken).Expect().Status(http.StatusUnauthorized).
		JSON().Object().Value("code").Equal(CodePasswordRequired)

	// 错误密码 → 401
	e.POST("/api/share/" + shareToken).WithJSON(map[string]string{"password": "wrong"}).
		Expect().Status(http.StatusUnauthorized).JSON().Object().Value("code").Equal(CodeInvalidSharePwd)

	// 正确密码 → 200
	e.POST("/api/share/" + shareToken).WithJSON(map[string]string{"password": "pw"}).
		Expect().Status(http.StatusOK).JSON().Object().Value("code").Equal(0)
}

func TestHandler_ShareExpired(t *testing.T) {
	e, d, secret, staticDir := setupTestServer(t)
	tok := createUser(t, d, secret, "org1", "alice", "p")
	userRoot := userTestRoot(staticDir, "org1", "alice")
	_ = os.MkdirAll(userRoot, 0755)
	_ = os.WriteFile(filepath.Join(userRoot, "f.md"), []byte("x"), 0644)

	shareToken := e.POST("/api/share").WithHeader("Authorization", authHeader(tok)).
		WithJSON(map[string]string{"resourcePath": "/f.md", "expiresAt": "2000-01-01T00:00:00Z"}).
		Expect().Status(http.StatusOK).JSON().Object().Value("data").Object().Value("token").String().Raw()

	e.GET("/api/share/" + shareToken).Expect().Status(http.StatusGone).
		JSON().Object().Value("code").Equal(CodeShareExpired)
}

func TestHandler_ShareNotYetEffective(t *testing.T) {
	e, d, secret, staticDir := setupTestServer(t)
	tok := createUser(t, d, secret, "org1", "alice", "p")
	userRoot := userTestRoot(staticDir, "org1", "alice")
	_ = os.MkdirAll(userRoot, 0755)
	_ = os.WriteFile(filepath.Join(userRoot, "f.md"), []byte("x"), 0644)

	shareToken := e.POST("/api/share").WithHeader("Authorization", authHeader(tok)).
		WithJSON(map[string]string{"resourcePath": "/f.md", "effectiveAt": "2999-01-01T00:00:00Z"}).
		Expect().Status(http.StatusOK).JSON().Object().Value("data").Object().Value("token").String().Raw()

	e.GET("/api/share/" + shareToken).Expect().Status(http.StatusForbidden).
		JSON().Object().Value("code").Equal(CodeShareNotEffective)
}

// ============================================================
// /api/org-members, /api/map
// ============================================================

func TestHandler_OrgMembers(t *testing.T) {
	e, d, secret, _ := setupTestServer(t)
	tok := createUser(t, d, secret, "org1", "alice", "p")

	e.GET("/api/org-members").
		WithHeader("Authorization", authHeader(tok)).
		Expect().Status(http.StatusOK).
		JSON().Object().Value("data").Object().Value("members").Array().NotEmpty()
}

func TestHandler_Map(t *testing.T) {
	e, d, secret, _ := setupTestServer(t)
	tok := createUser(t, d, secret, "org1", "alice", "p")
	_ = d

	e.GET("/api/map").WithHeader("Authorization", authHeader(tok)).
		Expect().Status(http.StatusOK).JSON().Object().Value("code").Equal(0)
}

// ============================================================
// /api/admin 用户管理
// ============================================================

func TestHandler_AdminRequired(t *testing.T) {
	e, d, secret, _ := setupTestServer(t)
	userTok := createUser(t, d, secret, "org1", "alice", "p")

	// 普通用户访问 admin API → 403
	e.GET("/api/admin/users").WithHeader("Authorization", authHeader(userTok)).
		Expect().Status(http.StatusForbidden).
		JSON().Object().Value("code").Equal(CodeAdminRequired)

	// 未登录 → 401
	e.GET("/api/admin/users").Expect().Status(http.StatusUnauthorized)
}

func TestHandler_AdminListUsersAndRoles(t *testing.T) {
	e, d, secret, _ := setupTestServer(t)
	adminTok := createAdminUser(t, d, secret, "org1", "root", "p")
	_ = createUser(t, d, secret, "org2", "alice", "p")

	e.GET("/api/admin/users").WithHeader("Authorization", authHeader(adminTok)).
		Expect().Status(http.StatusOK).JSON().Object().
		Value("data").Object().Value("users").Array().Length().Equal(2)

	e.GET("/api/admin/roles").WithHeader("Authorization", authHeader(adminTok)).
		Expect().Status(http.StatusOK).JSON().Object().
		Value("data").Object().Value("roles").Array().Length().Equal(3)
}

func TestHandler_AdminCreateUser(t *testing.T) {
	e, d, secret, _ := setupTestServer(t)
	adminTok := createAdminUser(t, d, secret, "org1", "root", "p")

	obj := e.POST("/api/admin/users").WithHeader("Authorization", authHeader(adminTok)).
		WithJSON(map[string]any{
			"org": "org2", "name": "bob", "password": "pw123", "roleId": 2,
			"mobile": "13800138000", "email": "bob@org2.test",
		}).Expect().Status(http.StatusOK).JSON().Object()
	obj.Value("code").Equal(0)
	obj.Value("data").Object().Value("role").Equal("user")
	obj.Value("data").Object().Value("orgName").Equal("org2")

	// 同名冲突 → 400
	e.POST("/api/admin/users").WithHeader("Authorization", authHeader(adminTok)).
		WithJSON(map[string]any{
			"org": "org2", "name": "bob", "password": "pw123", "roleId": 2, "email": "bob2@org2.test",
		}).Expect().Status(http.StatusBadRequest).
		JSON().Object().Value("code").Equal(CodeUserNameExists)
}

func TestHandler_AdminUpdateUser(t *testing.T) {
	e, d, secret, _ := setupTestServer(t)
	adminTok := createAdminUser(t, d, secret, "org1", "root", "p")
	hash, _ := HashPassword("oldp")
	orgID, _ := d.EnsureOrg(context.Background(), "org2")
	userID, _ := d.UpsertUser(context.Background(), orgID, "bob", hash, db.RoleIDUser)

	obj := e.PATCH("/api/admin/users/"+strconv.FormatInt(userID, 10)).WithHeader("Authorization", authHeader(adminTok)).
		WithJSON(map[string]any{
			"name": "bobby", "mobile": "13900139000", "roleId": 1, "password": "newp",
		}).Expect().Status(http.StatusOK).JSON().Object()
	obj.Value("code").Equal(0)
	obj.Value("data").Object().Value("name").Equal("bobby")
	obj.Value("data").Object().Value("role").Equal("admin")

	// 新密码可登录（邮箱是唯一键，改名不影响登录）
	e.POST("/api/login").WithJSON(map[string]string{
		"account": "bob@seed.local", "password": "newp",
	}).Expect().Status(http.StatusOK)
}

func TestHandler_AdminDeleteUser(t *testing.T) {
	e, d, secret, _ := setupTestServer(t)
	adminTok := createAdminUser(t, d, secret, "org1", "root", "p") // id=1
	_ = createUser(t, d, secret, "org2", "alice", "p")             // id=2

	// 删除普通用户 alice
	e.DELETE("/api/admin/users/2").WithHeader("Authorization", authHeader(adminTok)).
		Expect().Status(http.StatusOK).JSON().Object().Value("code").Equal(0)

	// 禁止删除自己（root）
	e.DELETE("/api/admin/users/1").WithHeader("Authorization", authHeader(adminTok)).
		Expect().Status(http.StatusForbidden).
		JSON().Object().Value("code").Equal(CodeCannotDeleteSelf)
}

func TestHandler_AdminDeleteAnotherAdmin(t *testing.T) {
	e, d, secret, _ := setupTestServer(t)
	adminTok := createAdminUser(t, d, secret, "org1", "root", "p") // id=1
	_ = createAdminUser(t, d, secret, "org2", "admin2", "p")       // id=2

	// 有 2 个 admin，root 删除 admin2（非自己）→ 允许
	e.DELETE("/api/admin/users/2").WithHeader("Authorization", authHeader(adminTok)).
		Expect().Status(http.StatusOK).JSON().Object().Value("code").Equal(0)
}

// ============================================================
// org_admin 组织管理员：范围仅限本 org
// ============================================================

func TestHandler_OrgAdmin_ListScopedToOwnOrg(t *testing.T) {
	e, d, secret, _ := setupTestServer(t)
	orgAdminTok := createOrgAdminUser(t, d, secret, "org1", "boss", "p")
	_ = createUser(t, d, secret, "org1", "alice", "p")
	_ = createUser(t, d, secret, "org2", "bob", "p") // 跨 org

	// org_admin 只看到自己 org（2 个：boss + alice）
	e.GET("/api/admin/users").WithHeader("Authorization", authHeader(orgAdminTok)).
		Expect().Status(http.StatusOK).JSON().Object().
		Value("data").Object().Value("users").Array().Length().Equal(2)
}

func TestHandler_OrgAdmin_CannotManageOtherOrgUser(t *testing.T) {
	e, d, secret, _ := setupTestServer(t)
	orgAdminTok := createOrgAdminUser(t, d, secret, "org1", "boss", "p")
	// id=2（org2 普通用户）
	_ = createUser(t, d, secret, "org2", "bob", "p")

	// org_admin 改 org2 用户 → 403
	e.PATCH("/api/admin/users/2").WithHeader("Authorization", authHeader(orgAdminTok)).
		WithJSON(map[string]any{"name": "hacked"}).
		Expect().Status(http.StatusForbidden)

	// org_admin 删 org2 用户 → 403
	e.DELETE("/api/admin/users/2").WithHeader("Authorization", authHeader(orgAdminTok)).
		Expect().Status(http.StatusForbidden)
}

func TestHandler_OrgAdmin_CannotGrantAdminRole(t *testing.T) {
	e, d, secret, _ := setupTestServer(t)
	orgAdminTok := createOrgAdminUser(t, d, secret, "org1", "boss", "p")
	_ = createUser(t, d, secret, "org1", "alice", "p") // id=2

	// org_admin 尝试把 alice 提升为 admin → 403
	e.PATCH("/api/admin/users/2").WithHeader("Authorization", authHeader(orgAdminTok)).
		WithJSON(map[string]any{"roleId": db.RoleIDAdmin}).
		Expect().Status(http.StatusForbidden)

	// org_admin 把 alice 提升为 org_admin → 允许
	e.PATCH("/api/admin/users/2").WithHeader("Authorization", authHeader(orgAdminTok)).
		WithJSON(map[string]any{"roleId": db.RoleIDOrgAdmin}).
		Expect().Status(http.StatusOK)
}

// ============================================================
// 组织切换（X-Org-Id 请求头）
// ============================================================

func TestHandler_OrgSwitchViaHeader(t *testing.T) {
	e, d, secret, _ := setupTestServer(t)
	tok := createUser(t, d, secret, "org1", "alice", "p")

	// 再绑定 alice 到 org2（多组织）
	org2, _ := d.EnsureOrg(context.Background(), "org2")
	userID, _ := d.FindUserIDByName(context.Background(), "alice")
	if err := d.AddUserOrg(context.Background(), userID, org2, db.RoleMember); err != nil {
		t.Fatal(err)
	}

	// 不带 X-Org-Id → 默认组织 org1
	obj := e.GET("/api/me").WithHeader("Authorization", authHeader(tok)).
		Expect().Status(http.StatusOK).JSON().Object()
	obj.Value("data").Object().Value("orgName").Equal("org1")

	// 带 X-Org-Id: org2 → 切到 org2
	obj2 := e.GET("/api/me").WithHeader("Authorization", authHeader(tok)).
		WithHeader("X-Org-Id", strconv.FormatInt(org2, 10)).
		Expect().Status(http.StatusOK).JSON().Object()
	obj2.Value("data").Object().Value("orgName").Equal("org2")

	// 带 X-Org-Id: 不存在的组织 → 403
	e.GET("/api/me").WithHeader("Authorization", authHeader(tok)).
		WithHeader("X-Org-Id", "9999").
		Expect().Status(http.StatusForbidden)
}
