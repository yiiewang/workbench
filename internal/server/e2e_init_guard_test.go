package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/kataras/iris/v12"
	"github.com/yiiewang/workbench/internal/config"
	"github.com/yiiewang/workbench/internal/db"
)

func newE2EInitGuardTestServer(t *testing.T, state string) (*Server, db.E2EOpenOptions) {
	t.Helper()
	root := t.TempDir()
	dataDir := filepath.Join(root, "data")
	if err := os.Mkdir(dataDir, 0o700); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(dataDir, "test.db")
	f, err := os.OpenFile(dbPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
	dbInfo, err := os.Stat(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	dirInfo, err := os.Stat(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	dst := dbInfo.Sys().(*syscall.Stat_t)
	dirSt := dirInfo.Sys().(*syscall.Stat_t)
	opts := db.E2EOpenOptions{
		DBPath:         dbPath,
		ExpectedDBDev:  int64(dst.Dev),
		ExpectedDBIno:  int64(dst.Ino),
		ExpectedDirDev: int64(dirSt.Dev),
		ExpectedDirIno: int64(dirSt.Ino),
	}
	d, _, err := db.OpenE2EFresh(opts)
	if err != nil {
		t.Fatalf("open fresh: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })

	cfg := config.DefaultConfig()
	cfg.Server.StaticDir = t.TempDir()
	cfg.Server.E2E = config.E2EConfig{
		Enabled:          true,
		RunID:            "run-1",
		InstanceNonce:    "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
		InitGuard:        true,
		ExpectedDBDev:    opts.ExpectedDBDev,
		ExpectedDBIno:    opts.ExpectedDBIno,
		ExpectedDBDirDev: opts.ExpectedDirDev,
		ExpectedDBDirIno: opts.ExpectedDirIno,
	}
	cfg.Auth.AdminSetupToken = "setup-token"
	s := &Server{
		db:          d,
		cfg:         cfg,
		serDirAbs:   cfg.Server.StaticDir,
		adminRoot:   filepath.Join(cfg.Server.StaticDir, "_admin"),
		tokenSecret: []byte("test-secret"),
		logFile:     filepath.Join(t.TempDir(), "preview.log"),
		app:         iris.New(),
	}
	s.ConfigureE2EReadyProbe(cfg.Server.E2E.InstanceNonce, cfg.Server.E2E.RunID, "backend")
	s.ConfigureE2EIdentityContext(
		"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
		"127.0.0.1:18080",
	)
	if err := s.ConfigureE2EInitGuard(1, true, state, true); err != nil {
		t.Fatalf("configure guard: %v", err)
	}
	return s, opts
}

func TestE2EInitGuardSetPasswordFlow(t *testing.T) {
	s, _ := newE2EInitGuardTestServer(t, db.E2EInitStateOpen)
	app := s.App()
	if err := app.Build(); err != nil {
		t.Fatalf("build app: %v", err)
	}

	// 错误引导码：拒绝且不得写入 audit_logs（OPEN 初始化前无业务写）
	badBody := `{"email":"admin@example.com","name":"Admin","orgId":"Acme","newPassword":"pass1234","setupToken":"wrong"}`
	req := httptest.NewRequest(http.MethodPost, "/api/set-password", strings.NewReader(badBody))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("wrong setup token status = %d, want 403", rec.Code)
	}
	// 携带正确参数完成首次初始化
	body := `{"email":"admin@example.com","name":"Admin","orgId":"Acme","newPassword":"pass1234","setupToken":"setup-token"}`
	req = httptest.NewRequest(http.MethodPost, "/api/set-password", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	app.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("set-password status = %d body=%s", rec.Code, rec.Body.String())
	}
	if err := s.db.ValidateClosedInit(req.Context()); err != nil {
		t.Fatalf("ValidateClosedInit after init: %v", err)
	}
	_, state, broken := s.e2eGuardSnapshot()
	if state != db.E2EInitStateClosed || broken {
		t.Fatalf("guard state = %s broken=%v, want CLOSED", state, broken)
	}

	// CLOSED 后再次调用 set-password 被门禁拒绝
	req = httptest.NewRequest(http.MethodPost, "/api/set-password", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	app.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("set-password after CLOSED status = %d, want 403", rec.Code)
	}
}

// TestE2EInitGuardOpenRejectsNonInitWritesBeforeAudit 验证 OPEN 阶段非初始化写请求在审计/限流写入前被拒绝：
// POST /api/login 返回 403 且不写入 audit_logs/rate_limits；只读探针与 /api/userinfo 仍可用，随后合法 set-password 能完成初始化；
// 防止 OPEN 窗口提前写业务表导致 Step A 空表检查失败并 latch BROKEN 的回归（DEL-013 F-02）。
func TestE2EInitGuardOpenRejectsNonInitWritesBeforeAudit(t *testing.T) {
	s, _ := newE2EInitGuardTestServer(t, db.E2EInitStateOpen)
	app := s.App()
	if err := app.Build(); err != nil {
		t.Fatalf("build app: %v", err)
	}
	ctx := t.Context()

	req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(`{"account":"nobody@example.com","password":"wrong-password"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("OPEN POST /api/login status = %d, want 403 (body=%s)", rec.Code, rec.Body.String())
	}
	logs, err := s.db.ListAuditLogs(ctx, 0, 0, true, "", "", "", 50)
	if err != nil {
		t.Fatalf("list audit logs: %v", err)
	}
	if len(logs) != 0 {
		t.Fatalf("OPEN rejected request wrote audit_logs: %+v", logs)
	}
	count, err := s.db.RateLimitCheck(ctx, "login:192.0.2.1", time.Minute)
	if err != nil {
		t.Fatalf("rate limit check: %v", err)
	}
	if count != 0 {
		t.Fatalf("OPEN rejected request wrote rate_limits count=%d, want 0", count)
	}

	probeReq := httptest.NewRequest(http.MethodGet, "/api/__e2e/identity", nil)
	probeReq.Header.Set(E2EReadyNonceHeader, s.e2eProbe.Nonce)
	probeRec := httptest.NewRecorder()
	app.ServeHTTP(probeRec, probeReq)
	if probeRec.Code != http.StatusOK {
		t.Fatalf("OPEN identity probe status = %d, want 200", probeRec.Code)
	}
	userinfoReq := httptest.NewRequest(http.MethodGet, "/api/userinfo", nil)
	userinfoRec := httptest.NewRecorder()
	app.ServeHTTP(userinfoRec, userinfoReq)
	if userinfoRec.Code != http.StatusUnauthorized {
		t.Fatalf("OPEN GET /api/userinfo status = %d, want 401", userinfoRec.Code)
	}

	body := `{"email":"admin@example.com","name":"Admin","orgId":"Acme","newPassword":"pass1234","setupToken":"setup-token"}`
	setupReq := httptest.NewRequest(http.MethodPost, "/api/set-password", strings.NewReader(body))
	setupReq.Header.Set("Content-Type", "application/json")
	setupRec := httptest.NewRecorder()
	app.ServeHTTP(setupRec, setupReq)
	if setupRec.Code != http.StatusOK {
		t.Fatalf("set-password after rejected login status = %d body=%s", setupRec.Code, setupRec.Body.String())
	}
	_, state, broken := s.e2eGuardSnapshot()
	if state != db.E2EInitStateClosed || broken {
		t.Fatalf("guard state = %s broken=%v, want CLOSED", state, broken)
	}
}

// TestE2EInitGuardInitializingRejectsNonInitWrites 验证 INITIALIZING 阶段同样在业务 handler/审计前拒绝非初始化写请求
// 且不写 audit_logs，防止并发请求破坏初始化事务（DEL-013 F-02）。
func TestE2EInitGuardInitializingRejectsNonInitWrites(t *testing.T) {
	s, _ := newE2EInitGuardTestServer(t, db.E2EInitStateInitializing)
	app := s.App()
	if err := app.Build(); err != nil {
		t.Fatalf("build app: %v", err)
	}
	ctx := t.Context()

	req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(`{"account":"nobody@example.com","password":"wrong-password"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("INITIALIZING POST /api/login status = %d, want 403 (body=%s)", rec.Code, rec.Body.String())
	}
	logs, err := s.db.ListAuditLogs(ctx, 0, 0, true, "", "", "", 50)
	if err != nil {
		t.Fatalf("list audit logs: %v", err)
	}
	if len(logs) != 0 {
		t.Fatalf("INITIALIZING rejected request wrote audit_logs: %+v", logs)
	}
}

func TestE2EInitGuardBrokenBlocksRequests(t *testing.T) {
	s, _ := newE2EInitGuardTestServer(t, db.E2EInitStateClosed)
	app := s.App()
	if err := app.Build(); err != nil {
		t.Fatalf("build app: %v", err)
	}
	s.latchE2EGuardBroken()
	req := httptest.NewRequest(http.MethodGet, "/api/__e2e/identity", nil)
	req.Header.Set(E2EReadyNonceHeader, s.e2eProbe.Nonce)
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("broken identity status = %d, want 503", rec.Code)
	}
}

func TestE2EValidateClosedInitDetectsViolation(t *testing.T) {
	s, _ := newE2EInitGuardTestServer(t, db.E2EInitStateOpen)
	ctx := t.Context()
	if err := s.db.E2EInitStepA(ctx, s.cfg.Server.E2E.ExpectedDBDev, s.cfg.Server.E2E.ExpectedDBIno); err != nil {
		t.Fatalf("StepA: %v", err)
	}
	if _, _, err := s.db.E2EInitStepB(ctx, s.cfg.Server.E2E.ExpectedDBDev, s.cfg.Server.E2E.ExpectedDBIno, "Acme", "Admin", "admin@example.com", "hash"); err != nil {
		t.Fatalf("StepB: %v", err)
	}
	s.setE2EGuardState(db.E2EInitStateClosed)
	if !s.E2EValidateClosedInit(ctx) {
		t.Fatal("valid CLOSED state should pass validation")
	}
	// 破坏初始管理员角色后应检测到不变量违反并 latch BROKEN
	if err := s.db.UpdateUserRoleByID(ctx, 1, 0, db.RoleIDUser); err != nil {
		t.Fatalf("degrade admin: %v", err)
	}
	if s.E2EValidateClosedInit(ctx) {
		t.Fatal("violated CLOSED state should fail validation")
	}
	_, state, broken := s.e2eGuardSnapshot()
	if state != e2eInitGuardStateBroken || !broken {
		t.Fatalf("guard = %s broken=%v, want BROKEN", state, broken)
	}
}

func TestE2EInitGuardBrokenInvokesShutdownOnce(t *testing.T) {
	s, _ := newE2EInitGuardTestServer(t, db.E2EInitStateClosed)
	called := make(chan struct{}, 2)
	s.SetE2EShutdown(func() { called <- struct{}{} })
	s.latchE2EGuardBroken()
	s.latchE2EGuardBroken()
	select {
	case <-called:
	case <-time.After(time.Second):
		t.Fatal("shutdown callback not invoked")
	}
	select {
	case <-called:
		t.Fatal("shutdown callback invoked more than once")
	case <-time.After(50 * time.Millisecond):
	}
}
