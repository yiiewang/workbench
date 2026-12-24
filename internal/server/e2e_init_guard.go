package server

import (
	"context"
	"crypto/subtle"
	"log/slog"
	"strings"

	"github.com/kataras/iris/v12"
)

const e2eInitGuardStateBroken = "BROKEN"

func (s *Server) e2eGuardSnapshot() (enabled bool, state string, broken bool) {
	s.e2eInitGuardMu.Lock()
	defer s.e2eInitGuardMu.Unlock()
	return s.e2eInitGuardEnabled, s.e2eInitGuardState, s.e2eInitBroken
}

func (s *Server) hasE2EInitGuard() bool {
	enabled, _, _ := s.e2eGuardSnapshot()
	return enabled
}

func (s *Server) e2eGuardBroken() bool {
	_, _, broken := s.e2eGuardSnapshot()
	return broken
}

func (s *Server) setE2EGuardState(state string) {
	s.e2eInitGuardMu.Lock()
	s.e2eInitGuardState = state
	if state == e2eInitGuardStateBroken {
		s.e2eInitBroken = true
	}
	s.e2eInitGuardMu.Unlock()
}

func (s *Server) latchE2EGuardBroken() {
	s.e2eInitGuardMu.Lock()
	wasBroken := s.e2eInitBroken
	s.e2eInitGuardState = e2eInitGuardStateBroken
	s.e2eInitBroken = true
	shutdown := s.e2eShutdown
	s.e2eInitGuardMu.Unlock()
	slog.Error("e2e init guard latched BROKEN")
	if !wasBroken && shutdown != nil {
		go shutdown()
	}
}

// SetE2EShutdown 注册 BROKEN 终态时关闭监听的回调（生产由 main 传入 iris Shutdown）。
func (s *Server) SetE2EShutdown(fn func()) {
	s.e2eInitGuardMu.Lock()
	s.e2eShutdown = fn
	s.e2eInitGuardMu.Unlock()
}

// e2eInitGuardAllowsOpenRequest 判断初始化完成前（OPEN/INITIALIZING）允许的请求：
// 静态资源 GET/HEAD/OPTIONS、只读 E2E 探针、/api/userinfo 与唯一初始化入口 POST /api/set-password；
// 其余路由在进入审计/业务 handler 前拒绝，避免提前写入业务表。
func e2eInitGuardAllowsOpenRequest(method, path string) bool {
	if method == "OPTIONS" {
		return true
	}
	if method == "GET" || method == "HEAD" {
		if !strings.HasPrefix(path, "/api/") {
			return true
		}
		return strings.HasPrefix(path, "/api/__e2e/") || path == "/api/userinfo"
	}
	return method == "POST" && path == "/api/set-password"
}

// e2eGuardMiddleware 在 BROKEN 终态下拒绝一切 HTTP 请求（不提供正常 API/identity）；
// 在 OPEN/INITIALIZING 阶段仅放行只读探针/静态资源/初始化入口，其余请求在写业务表前拒绝。
func (s *Server) e2eGuardMiddleware() iris.Handler {
	return func(ctx iris.Context) {
		enabled, state, broken := s.e2eGuardSnapshot()
		if broken || state == e2eInitGuardStateBroken {
			ctx.StatusCode(iris.StatusServiceUnavailable)
			_, _ = ctx.WriteString("e2e init guard broken")
			ctx.StopExecution()
			return
		}
		if enabled && state != e2eInitGuardStateClosed && !e2eInitGuardAllowsOpenRequest(ctx.Method(), ctx.Path()) {
			writeFailMsg(ctx, iris.StatusForbidden, CodeForbidden, "initialization guard rejects non-init request in state "+state)
			ctx.StopExecution()
			return
		}
		ctx.Next()
	}
}

// handleSetPasswordE2E 是 init guard 启用时的唯一开放初始化入口：
// 仅 OPEN 且无任何用户/组织/业务数据时允许一次首管理员创建（Step A + Step B）。
func (s *Server) handleSetPasswordE2E(ctx iris.Context, rctx context.Context, email, name, orgIDStr, newPassword, setupToken string) {
	enabled, state, broken := s.e2eGuardSnapshot()
	if !enabled {
		writeFailMsg(ctx, iris.StatusConflict, CodeForbidden, "initialization guard is not active")
		return
	}
	if broken || state == e2eInitGuardStateBroken {
		writeFailMsg(ctx, iris.StatusServiceUnavailable, CodeForbidden, "initialization guard is broken")
		return
	}
	if state != "OPEN" {
		writeFailMsg(ctx, iris.StatusForbidden, CodeForbidden, "initialization is not allowed in state "+state)
		return
	}
	if want := s.cfg.Auth.AdminSetupToken; want != "" {
		if subtle.ConstantTimeCompare([]byte(setupToken), []byte(want)) != 1 {
			slog.Warn("first init rejected: invalid setup token", "email", email, "ip", ctx.RemoteAddr())
			writeFailMsg(ctx, iris.StatusForbidden, CodeInvalidParam, "Invalid setup token")
			return
		}
	}
	orgName := strings.TrimSpace(orgIDStr)
	if orgName == "" {
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidParam, "orgId is required for first setup")
		return
	}
	name = strings.TrimSpace(name)
	if name == "" {
		name = strings.SplitN(email, "@", 2)[0]
	}
	newHash, err := HashPassword(newPassword)
	if err != nil {
		serverError(ctx, "hash password failed", err)
		return
	}
	dev := s.cfg.Server.E2E.ExpectedDBDev
	ino := s.cfg.Server.E2E.ExpectedDBIno
	if err := s.db.E2EInitStepA(rctx, dev, ino); err != nil {
		s.latchE2EGuardBroken()
		writeFailMsg(ctx, iris.StatusConflict, CodeForbidden, "initialization rejected")
		return
	}
	s.setE2EGuardState("INITIALIZING")
	orgID, userID, err := s.db.E2EInitStepB(rctx, dev, ino, orgName, name, email, newHash)
	if err != nil {
		s.latchE2EGuardBroken()
		writeFailMsg(ctx, iris.StatusConflict, CodeForbidden, "initialization failed")
		return
	}
	s.setE2EGuardState("CLOSED")
	s.respondLogin(ctx, rctx, orgID, userID)
}

// e2ePostMutationGuard 在可能影响初始管理员/组织/成员关系的写操作后复验 CLOSED 不变量。
func (s *Server) e2ePostMutationGuard(ctx iris.Context, rctx context.Context) bool {
	if !s.E2EValidateClosedInit(rctx) {
		writeFailMsg(ctx, iris.StatusServiceUnavailable, CodeForbidden, "closed invariant violated")
		return false
	}
	return true
}

// E2EValidateClosedInit 运行期 CLOSED 不变量复验（供管理操作后调用）；
// 失败时 latch BROKEN（当前进程 fail closed）。
func (s *Server) E2EValidateClosedInit(ctx context.Context) bool {
	enabled, state, broken := s.e2eGuardSnapshot()
	if !enabled || broken || state != "CLOSED" {
		return true
	}
	if err := s.db.ValidateClosedInit(ctx); err != nil {
		slog.Error("closed_invariant_violated", "err", err)
		s.latchE2EGuardBroken()
		return false
	}
	return true
}
