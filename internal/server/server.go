// Package server HTTP 鉴权、任务接口与 Server 装配
package server

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/kataras/iris/v12"
	"github.com/yiiewang/workbench/internal/agent"
	"github.com/yiiewang/workbench/internal/business"
	"github.com/yiiewang/workbench/internal/capability"
	"github.com/yiiewang/workbench/internal/config"
	"github.com/yiiewang/workbench/internal/core"
	"github.com/yiiewang/workbench/internal/db"
	"github.com/yiiewang/workbench/internal/events"
	"github.com/yiiewang/workbench/internal/notify"
	"github.com/yiiewang/workbench/internal/plugin"
	"github.com/yiiewang/workbench/internal/profile"
	"github.com/yiiewang/workbench/internal/rag"
	"github.com/yiiewang/workbench/internal/schedule"
	"github.com/yiiewang/workbench/internal/workflow"
	"github.com/yiiewang/workbench/internal/workspace"
)

// Server HTTP 服务
type Server struct {
	db          *db.DB
	cfg         *config.Config
	serDirAbs   string
	adminRoot   string // 管理员全局目录（serDirAbs/_admin），/index 路由用
	tokenSecret []byte
	logFile     string
	app         *iris.Application
	// coreApp 仅在通过 NewFromApp 构造时非 nil；legacy New/NewAssembleOnly 构造时为 nil（使用前需判空）。
	coreApp *core.App
	// execEvents 执行日志影子写入服务；execution_log.enabled=false 或 &Server{} 测试字面量构造时为 nil（no-op）。
	execEvents *events.Service
	// workspaces Workspace/Artifact 元数据影子索引；workspace_artifacts.enabled=false 或 &Server{} 字面量时为 nil（no-op）。
	workspaces *workspace.Service
	// workflows 版本化工作流服务（P2-1）；newWithDeps 装配，&Server{} 字面量时为 nil。
	workflows *workflow.Service
	// profiles Workspace Profile 服务（P2-2）；newWithDeps 装配，nil 时禁用。
	profiles *profile.Service
	// patternsEnabled 渐进式固化诊断开关（P2-2）；newWithDeps 装配后为 true。
	patternsEnabled bool
	// plugins 运行期插件服务与已加载全局工具绑定（P2-3）。
	plugins        *plugin.Service
	pluginMu       sync.Mutex
	pluginTools    []aiTool
	pluginBindings []pluginBinding
	// business 声明式业务对象服务（P3-1）；newWithDeps 装配，nil-safe。
	business *business.Service
	// builderEnabled AI Builder 开关（P3-2）；依赖 business 与 cfg，&Server{} 字面量时为 false。
	builderEnabled bool
	// caps 能力注册表（P1-S4）；newWithDeps 按配置装配，&Server{} 字面量时由 capabilities() 懒构建。
	caps *capability.Registry
	// agentRT 非流式 AgentRuntime（P1-S5）；nil 时由 agentRuntime() 懒构建默认实现。
	agentRT agent.Runtime
	// agentStreamRT 流式 AgentRuntime（P1-S5-2）；nil 时由 agentStreamingRuntime() 懒构建。
	agentStreamRT agent.StreamingRuntime
	// aiApprovals AI 写工具审批协调器（Agent 模式，跨请求状态：
	// SSE 对话流 create/等待，POST /api/ai/approval resolve）
	aiApprovals aiApprovalHub
	// scheduler 定时调度器（schedule.enabled 时启动，进程退出随之消亡；
	// job 均为短扫描，中断无害，无需优雅停止）
	scheduler *schedule.Scheduler
	// bus 事件总线（AI 工具 list_events/notify_user 消费；订阅者在 New 中注册）
	bus *schedule.EventBus
	// rag 文件语义检索服务（ai.embedding 配置启用时非 nil；nil = RAG 关闭，
	// 各写钩子与对话前置检索据此静默跳过）
	rag *rag.Service
	// mcpTools 启动时从 ai.mcp.servers 拉取的外部工具表（与内置 aiTools 同构）
	mcpTools []aiTool
	// codeSandbox run_code 沙箱可用性（启动探测一次；不可用则工具不注册）
	codeSandbox codeSandboxState
	// pipelineLive 编排运行态（内存）：运行中进度只在这里，终态才归档到
	// pipeline_runs（见 pipeline_live.go）
	pipelineLive pipelineLiveHub
	// petThinkLimiter 桌宠行为 AI 用户级内存限流（仅 /api/pet/think；不依赖 SQLite）
	petThinkLimiter petThinkRateLimiter
	// builderLimiter AI Builder 生成接口用户级内存限流（business/drafts 与 workflows/drafts 共享同一用户额度）
	builderLimiter builderRateLimiter
	// petSubsystem 桌宠感知/记忆/建议反应子系统（惰性初始化；见 pet_reactor.go）
	petMu      sync.Mutex
	petSubsys  *petSubsystem
	petNowFunc func() time.Time // 测试可注入时钟；nil = time.Now
	// e2eProbe 只在显式 E2E nonce 配置后启用；不参与普通生产启动。
	e2eProbe e2eProbeConfig
	// e2e init guard 运行时状态（仅在 E2E 配置启用后写入）。
	e2eInitGuardMu      sync.Mutex
	e2eInitGuardEnabled bool
	e2eInitGuardState   string
	e2eInitBroken       bool
	e2eShutdown         func()
}

// New 创建 Server 实例（legacy 路径：装配 + 完整启动回放与后台服务）
func New(database *db.DB, cfg *config.Config, tokenSecret []byte, logFile string) (*Server, error) {
	srv, err := NewAssembleOnly(database, cfg, tokenSecret, logFile)
	if err != nil {
		return nil, err
	}
	if err := srv.RunStartupRecovery(context.Background(), "legacy"); err != nil {
		return nil, err
	}
	return srv, nil
}

// NewAssembleOnly 只创建 Server 结构/静态目录与 iris app，不写 DB、不启动后台任务，
// 供 E2E guard 路径在状态校验（S5）之后按状态调用 RunStartupRecovery。
func NewAssembleOnly(database *db.DB, cfg *config.Config, tokenSecret []byte, logFile string) (*Server, error) {
	return newWithDeps(appDeps{DB: database, Cfg: cfg, TokenSecret: tokenSecret, LogFile: logFile})
}

// RunStartupRecovery 按初始化状态执行启动恢复与后台装配：
//   - "OPEN"：只做不写业务的装配（不迁移/不清数据/markInterruptedRuns/RAG DDL/不启动调度）
//   - "CLOSED"：执行 markInterruptedRuns 与数据清理，再装配
//   - "legacy"（guard 未启用的旧路径）：保持原 New 行为（db.Open 已完成 markInterruptedRuns）
func (s *Server) RunStartupRecovery(ctx context.Context, initState string) error {
	database := s.db
	cfg := s.cfg
	openGuard := initState == db.E2EInitStateOpen
	if !openGuard {
		if initState == db.E2EInitStateClosed {
			if err := database.MarkInterruptedRuns(); err != nil {
				return fmt.Errorf("recover running states: %w", err)
			}
		}
		// 阶段 2：存量 ai/tool/interface 任务统一转 pipeline（幂等，失败不影响启动）
		s.normalizeLegacyTargets(context.Background())

		// 审计保留：启动清理一次（调度器关闭时也有兜底），调度开启后每天 04:30 再清
		s.purgeAuditLogs(auditRetentionDays)
		// 过程数据保留：/workbench/pipelines 与 /runs/_pipeline 的运行目录按
		// 数量 + 时间双阈值清一次（每天 04:40 再清，见调度注册处）
		s.purgeProcessData(cfg.Server.ProcessData.Keep(), cfg.Server.ProcessData.MaxAge())
	}

	// MCP 外部工具：启动时拉取各服务 tools/list（配置错误 fail fast，服务不可达跳过）
	if err := s.initMCPTools(); err != nil {
		return err
	}

	// run_code 沙箱：配置开启时探测 docker 与镜像，不可用只 warn（工具不注册）
	s.initCodeSandbox()

	// 定时调度 + 事件总线：订阅者（EmailNotifier 等）注册到总线，
	// schedule.enabled 时启动 cron 引擎（表达式配置错误 fail fast）
	bus := schedule.NewEventBus()
	s.bus = bus
	if err := notify.SubscribeEmailNotifier(cfg.Notify.Email, cfg.SiteURL, database, bus,
		s.formatNotifyBody, s.generateMailAdvice, cfg.Notify.Email.AIAdvice.Timeout()); err != nil {
		return err
	}
	if cfg.Schedule.Enabled && !openGuard {
		loc, lerr := time.LoadLocation(cfg.Schedule.Timezone)
		if lerr != nil {
			slog.Warn("schedule timezone invalid, fallback to UTC", "tz", cfg.Schedule.Timezone)
			loc = time.UTC
		}
		sched := schedule.NewScheduler(bus, loc)
		job, jerr := schedule.NewTodoDueScanJob(database, loc, cfg.Schedule.TodoDueCron)
		if jerr != nil {
			return fmt.Errorf("init schedule jobs: %w", jerr)
		}
		sched.AddJob(job)
		// 精确时间提醒：每分钟扫描 scheduled_time/due_time 命中当前时刻的任务
		timeJob, terr := schedule.NewTodoTimeReminderJob(database, loc)
		if terr != nil {
			return fmt.Errorf("init time reminder job: %w", terr)
		}
		sched.AddJob(timeJob)
		// 通用定时触发：schedule 只按 target_type 分发，装配层注册执行入口
		triggersJob, tjerr := schedule.NewTriggersJob(database, map[string]schedule.TriggerHandler{
			"job": s.triggerJob,
		}, loc)
		if tjerr != nil {
			return fmt.Errorf("init cron triggers job: %w", tjerr)
		}
		sched.AddJob(triggersJob)
		// 事件触发：每分钟看一次「有谁订阅的事件发生了」，命中就走与 cron 相同的执行路径。
		// 不加表、不加配置：订阅写 job.context_json.subscribe，游标写 job_state.meta。
		if evSpec, everr := schedule.ParseCron("* * * * *"); everr == nil {
			sched.AddJob(&schedule.Job{
				Name: "job_events",
				Spec: evSpec,
				Run: func(jctx context.Context, _ time.Time, _ *schedule.EventBus) {
					s.dispatchJobEvents(jctx)
				},
			})
		} else {
			slog.Warn("init event dispatcher failed", "err", everr)
		}
		// 审计保留：每天 04:30 清理 auditRetentionDays 天前的记录
		if arJob, aerr := schedule.NewAuditRetentionJob(database, auditRetentionDays); aerr == nil {
			sched.AddJob(arJob)
		} else {
			slog.Warn("init audit retention job failed", "err", aerr)
		}
		// 过程数据保留：每天 04:40 清运行目录（数量 + 时间双阈值，见 process_data.go）
		if pdSpec, perr := schedule.ParseCron(processDataRetentionCron); perr == nil {
			sched.AddJob(&schedule.Job{
				Name: "process_data_retention",
				Spec: pdSpec,
				Run: func(_ context.Context, _ time.Time, _ *schedule.EventBus) {
					s.purgeProcessData(cfg.Server.ProcessData.Keep(), cfg.Server.ProcessData.MaxAge())
				},
			})
		} else {
			slog.Warn("init process data retention job failed", "err", perr)
		}
		sched.Start(context.Background())
		s.scheduler = sched
		slog.Info("scheduler started", "timezone", loc.String(), "jobs", sched.Jobs(),
			"todoDueCron", cfg.Schedule.TodoDueCron)
	}

	// RAG 语义检索：ai.embedding 配置齐全且非 OPEN 守卫态才启用（避免 OPEN 态 DDL/回填写入）。
	if cfg.AI.Embedding.Enabled() && !openGuard {
		if err := database.EnsureVecIndex(cfg.AI.Embedding.Dim); err != nil {
			slog.Error("rag: ensure vec index failed, RAG disabled", "err", err, "dim", cfg.AI.Embedding.Dim)
		} else if err := database.EnsureFTS(); err != nil {
			// FTS 失败不致命（检索降级纯向量），但要有醒目日志
			slog.Error("rag: ensure fts table failed, hybrid search degraded", "err", err)
			s.rag = rag.NewService(database, cfg.AI.Embedding)
		} else {
			s.rag = rag.NewService(database, cfg.AI.Embedding)
			slog.Info("rag enabled", "model", cfg.AI.Embedding.Model, "dim", cfg.AI.Embedding.Dim)
		}
	}

	return nil
}

func (s *Server) expiryDays() int {
	if d := s.cfg.Auth.TokenExpiryDays; d > 0 {
		return d
	}
	return 30
}

// ============================================================
// GET /api/org-members
// ============================================================

func (s *Server) handleOrgMembers(ctx iris.Context) {
	rctx := ctx.Request().Context()
	// 强制使用当前登录用户的 orgId，忽略前端传入的 orgId 参数（防止越权查询其他组织）
	orgID := currentOrgID(ctx)
	if orgID == 0 {
		writeFail(ctx, iris.StatusForbidden, CodeForbidden)
		return
	}
	members, err := s.db.GetOrgMembers(rctx, orgID)
	if err != nil {
		serverError(ctx, "get org members failed", err, "org", orgID)
		return
	}
	if members == nil {
		members = []db.Member{}
	}
	writeOK(ctx, membersData{Members: members})
}

// ============================================================
// GET /api/me（需要 AuthMiddleware）
// ============================================================

func (s *Server) handleMe(ctx iris.Context) {
	userID := currentUserID(ctx)
	orgID := currentOrgID(ctx)
	// 展示名：昵称优先，空则回退登录名（登录名仍是唯一键与目录层路径来源）
	name, nick := currentUserName(ctx), ""
	if u, err := s.db.GetUserByID(ctx.Request().Context(), userID); err == nil && u != nil {
		if n := strings.TrimSpace(u.Nickname); n != "" {
			nick = n
			name = n
		}
	}
	writeOK(ctx, meData{
		UserID:   userID,
		OrgID:    orgID,
		UserName: name,
		Nickname: nick,
		OrgName:  currentOrgName(ctx),
		Role:     currentRole(ctx),
		Exp:      time.Now().Unix() + int64(s.expiryDays())*secondsPerDay,
	})
}

// ============================================================
// POST /api/login
// ============================================================

func (s *Server) handleLogin(ctx iris.Context) {
	rctx := ctx.Request().Context()
	var req struct {
		// Account 邮箱 / 手机号 / 用户名，三者都是唯一键
		Account  string `json:"account"`
		Password string `json:"password"`
	}
	if err := readJSON(ctx, &req); err != nil {
		writeFail(ctx, iris.StatusBadRequest, CodeInvalidJSON)
		return
	}
	req.Account = strings.TrimSpace(req.Account)
	if req.Account == "" || req.Password == "" {
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidParam, "account and password are required")
		return
	}

	// 登录限流：检查 IP 失败次数
	ip := clientIP(ctx)
	if s.loginFailureCount(rctx, ip) >= loginMaxFailures {
		writeFail(ctx, iris.StatusTooManyRequests, CodeTooManyRequests)
		return
	}

	// 三种唯一键任一即可登录：邮箱 / 手机号 / 用户名
	orgID, _, userID, pwdHash, _, exists, err := s.db.FindUserByIdentity(rctx, req.Account)
	if err != nil {
		serverError(ctx, "find user failed", err, "account", req.Account)
		return
	}
	if !exists || pwdHash == "" {
		s.recordLoginFailure(rctx, ip)
		writeFailMsg(ctx, iris.StatusForbidden, CodePasswordNotSet, "Password not set. Please set password first.")
		return
	}
	if !VerifyPassword(pwdHash, req.Password) {
		s.recordLoginFailure(rctx, ip)
		writeFail(ctx, iris.StatusUnauthorized, CodeInvalidPassword)
		return
	}

	s.clearLoginFailures(rctx, ip)

	// 组织上下文：优先登录指定的 org（FindUserByName 校验过的），否则回退用户默认组织
	resolvedOrgID, resOrgName, _, orgRole, platformAdmin, err := s.db.ResolveUserOrgIdentity(rctx, userID, orgID)
	if err != nil || resolvedOrgID == 0 {
		resolvedOrgID, resOrgName, _, orgRole, platformAdmin, err = s.db.ResolveUserOrgIdentity(rctx, userID, 0)
		if err != nil || resolvedOrgID == 0 {
			serverError(ctx, "resolve user org failed", err)
			return
		}
	}

	displayName := req.Account
	if u, uerr := s.db.GetUserByID(rctx, userID); uerr == nil && u != nil {
		displayName = displayNameOf(u)
	}
	token := GenerateToken(userID, s.tokenSecret, s.expiryDays())
	writeOK(ctx, loginData{Token: token, User: userBrief{
		UserID:   userID,
		OrgID:    resolvedOrgID,
		UserName: displayName,
		OrgName:  resOrgName,
		Role:     externalRole(orgRole, platformAdmin),
	}})
}

// ============================================================
// POST /api/set-password
// ============================================================

func (s *Server) handleSetPassword(ctx iris.Context) {
	rctx := ctx.Request().Context()
	var req struct {
		// Email 用户唯一键：登录、改密、首次初始化都认它
		Email       string `json:"email"`
		Name        string `json:"name"`
		OrgID       string `json:"orgId"`
		OldPassword string `json:"oldPassword"`
		NewPassword string `json:"newPassword"`
		// SetupToken 首次初始化引导码：仅当系统无任何用户时校验
		SetupToken string `json:"setupToken"`
	}
	if err := readJSON(ctx, &req); err != nil {
		writeFail(ctx, iris.StatusBadRequest, CodeInvalidJSON)
		return
	}
	email, eerr := db.CheckEmail(req.Email)
	if eerr != nil {
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidParam, "valid email is required")
		return
	}
	if req.NewPassword == "" {
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidParam, "newPassword is required")
		return
	}
	if s.hasE2EInitGuard() {
		s.handleSetPasswordE2E(ctx, rctx, email, req.Name, req.OrgID, req.NewPassword, req.SetupToken)
		return
	}

	// 已存在的账号：改密 / 首次激活
	if orgID, _, userID, pwdHash, _, exists, err := s.db.FindUserByEmail(rctx, email); err != nil {
		serverError(ctx, "find user failed", err, "email", email)
		return
	} else if exists {
		switch {
		case pwdHash != "":
			if req.OldPassword == "" {
				writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidParam, "oldPassword is required to change password")
				return
			}
			if !VerifyPassword(pwdHash, req.OldPassword) {
				writeFail(ctx, iris.StatusUnauthorized, CodeInvalidOldPassword)
				return
			}
		default:
			// 密码为空：首次激活，直接设置
		}
		newHash, err := HashPassword(req.NewPassword)
		if err != nil {
			serverError(ctx, "hash password failed", err)
			return
		}
		if err := s.db.SetUserPassword(rctx, orgID, userID, newHash); err != nil {
			serverError(ctx, "set password failed", err, "email", email)
			return
		}
		s.respondLogin(ctx, rctx, orgID, userID)
		return
	}

	// 不存在：仅当系统无任何用户时允许创建首个管理员
	hasUsers, err := s.db.HasAnyUser(rctx)
	if err != nil {
		serverError(ctx, "check has any user failed", err)
		return
	}
	if hasUsers {
		writeFailMsg(ctx, iris.StatusForbidden, CodeUserNotFound, "User does not exist. Contact admin to create account.")
		return
	}
	if want := s.cfg.Auth.AdminSetupToken; want != "" {
		if subtle.ConstantTimeCompare([]byte(req.SetupToken), []byte(want)) != 1 {
			slog.Warn("first init rejected: invalid setup token", "email", email, "ip", ctx.RemoteAddr())
			writeFailMsg(ctx, iris.StatusForbidden, CodeInvalidParam, "Invalid setup token")
			return
		}
	}
	orgName := strings.TrimSpace(req.OrgID)
	if orgName == "" {
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidParam, "orgId is required for first setup")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = strings.SplitN(email, "@", 2)[0]
	}
	orgID, err := s.db.EnsureOrg(rctx, orgName)
	if err != nil {
		serverError(ctx, "ensure org failed", err, "org", orgName)
		return
	}
	newHash, err := HashPassword(req.NewPassword)
	if err != nil {
		serverError(ctx, "hash password failed", err)
		return
	}
	userID, err := s.db.UpsertUserWithEmail(rctx, orgID, name, email, newHash, db.RoleIDAdmin)
	if err != nil {
		serverError(ctx, "create first user failed", err, "email", email)
		return
	}
	s.respondLogin(ctx, rctx, orgID, userID)
}

// respondLogin 设置密码成功后直接下发登录态（与 /login 相同的返回体）
func (s *Server) respondLogin(ctx iris.Context, rctx context.Context, orgID, userID int64) {
	resolvedOrgID, resOrgName, userName, orgRole, platformAdmin, err := s.db.ResolveUserOrgIdentity(rctx, userID, orgID)
	if err != nil || resolvedOrgID == 0 {
		resolvedOrgID, resOrgName, userName, orgRole, platformAdmin, err = s.db.ResolveUserOrgIdentity(rctx, userID, 0)
		if err != nil || resolvedOrgID == 0 {
			serverError(ctx, "resolve user org failed", err)
			return
		}
	}
	token := GenerateToken(userID, s.tokenSecret, s.expiryDays())
	writeOK(ctx, loginData{Token: token, User: userBrief{
		UserID:   userID,
		OrgID:    resolvedOrgID,
		UserName: userName,
		OrgName:  resOrgName,
		Role:     externalRole(orgRole, platformAdmin),
	}})
}

// ============================================================
// /api/tasks
// ============================================================

func (s *Server) getTasksJSON(ctx iris.Context) {
	userID := currentUserID(ctx)
	orgID := currentOrgID(ctx)
	data, err := s.db.GetTasksJSONByOwner(ctx.Request().Context(), orgID, userID)
	if err != nil {
		serverError(ctx, "get tasks json failed", err)
		return
	}
	ctx.Header("Cache-Control", "no-cache")
	writeOK(ctx, data)
}

// ============================================================
// GET /api/tasks/user/{id} — 查看同组织成员的任务（只读）
// ============================================================

// getMemberTasks 返回指定成员的任务数据（TodoView"查看成员日程"功能）。
// GET /api/tasks 只返回当前登录用户自己的任务（RBAC 收紧后），查看他人日程
// 需专用端点：先校验目标成员与当前用户同 org 且关系 active（防跨 org 拉取），
// 再复用 GetTasksJSONByOwner 按目标成员过滤，返回结构与 GET /api/tasks 一致。
func (s *Server) getMemberTasks(ctx iris.Context) {
	memberID, ok := pathID(ctx)
	if !ok {
		return
	}
	orgID := currentOrgID(ctx)
	if orgID == 0 {
		writeFail(ctx, iris.StatusForbidden, CodeForbidden)
		return
	}
	// 校验成员归属：目标用户必须与当前登录用户同 org 且关系 active
	_, _, _, _, exists, err := s.db.GetUserOrgIdentity(ctx.Request().Context(), memberID, orgID)
	if err != nil {
		serverError(ctx, "check member org failed", err, "member", memberID)
		return
	}
	if !exists {
		writeFail(ctx, iris.StatusForbidden, CodeForbidden)
		return
	}

	data, err := s.db.GetTasksJSONByOwner(ctx.Request().Context(), orgID, memberID)
	if err != nil {
		serverError(ctx, "get member tasks failed", err, "member", memberID)
		return
	}
	ctx.Header("Cache-Control", "no-cache")
	writeOK(ctx, data)
}

// ============================================================
// GET /api/tasks/by-file?path=... — 反查关联了指定文件的任务
// ============================================================

// getTasksByFile 返回当前用户任务中 files 字段包含指定路径的任务。
// todo ↔ file 联动：任务可挂文件（TaskItem.Files），文件浏览侧据此展示
// "哪些任务引用了当前文件"。路径比较前统一为 / 开头的规范化形式。
func (s *Server) getTasksByFile(ctx iris.Context) {
	relPath := strings.TrimSpace(ctx.URLParam("path"))
	if relPath == "" {
		writeFail(ctx, iris.StatusBadRequest, CodeInvalidParam)
		return
	}
	relPath = "/" + strings.TrimPrefix(filepath.Clean(relPath), "/")

	userID := currentUserID(ctx)
	orgID := currentOrgID(ctx)
	tasks, err := s.db.GetTasks(ctx.Request().Context(), orgID, userID)
	if err != nil {
		serverError(ctx, "get tasks failed", err)
		return
	}

	matched := make([]db.TaskItem, 0, 4)
	for _, t := range tasks {
		for _, f := range t.Files {
			norm := "/" + strings.TrimPrefix(filepath.Clean(f), "/")
			if norm == relPath {
				matched = append(matched, t)
				break
			}
		}
	}
	writeOK(ctx, map[string]any{"tasks": matched})
}

// getOpenTasks 返回当前用户未完成任务（status != done），按截止日升序。
// AI 面板任务抽屉等场景用：任务持久化在 DB，面板刷新后重新拉取即可，不丢。
func (s *Server) getOpenTasks(ctx iris.Context) {
	userID := currentUserID(ctx)
	orgID := currentOrgID(ctx)
	tasks, err := s.db.GetTasks(ctx.Request().Context(), orgID, userID)
	if err != nil {
		serverError(ctx, "get tasks failed", err)
		return
	}
	open := make([]db.TaskItem, 0, 8)
	for _, t := range tasks {
		if t.Status != "done" {
			open = append(open, t)
		}
	}
	// 截止日升序，空日期排最后
	sort.SliceStable(open, func(i, j int) bool {
		di, dj := open[i].Due, open[j].Due
		if di == "" {
			return false
		}
		if dj == "" {
			return true
		}
		return di < dj
	})
	writeOK(ctx, map[string]any{"tasks": open})
}

// ============================================================
// 增量任务接口：PATCH/POST/DELETE /api/tasks/{id}
// 乐观锁：请求携带 baseRevision（客户端上次同步到的服务端版本号），
// 与服务端当前 revision 不一致 → 409 + 服务端任务副本（前端做字段级合并）。
// baseRevision 缺省 = 跳过校验（旧客户端兼容写，last-writer-wins）。
// ============================================================

// writeTaskConflict 写入 409 冲突响应：携带服务端当前任务副本与 revision
func (s *Server) writeTaskConflict(ctx iris.Context, orgID, userID int64, taskID string, revision int64) {
	data := map[string]any{"revision": revision}
	if tasks, err := s.db.GetTasks(ctx.Request().Context(), orgID, userID); err == nil {
		for _, t := range tasks {
			if string(t.ID) == taskID {
				data["task"] = t
				break
			}
		}
	}
	writeFailData(ctx, iris.StatusConflict, CodeTaskConflict, data)
}

// patchTask 更新单条任务（PATCH /api/tasks/{id}）
// 请求体：{ "task": {...}, "baseRevision": 12 }
//
// content 字段缺省语义（列表瘦身配套）：列表响应不再携带 content 全文，
// 看板拖拽/勾选完成/移动端快捷操作等路径的 task 对象没有 content 字段
// （序列化时省略）。UpdateTask 是全字段覆盖写——请求体 task 中 content
// 字段缺失时必须回填服务端现值，否则这些快捷修改会把正文清空。
// 显式传 content（含空串 = 用户主动清空正文）按传入值更新。
func (s *Server) patchTask(ctx iris.Context) {
	rctx := ctx.Request().Context()
	userID := currentUserID(ctx)
	orgID := currentOrgID(ctx)
	taskID := ctx.Params().Get("id")
	if taskID == "" {
		writeFail(ctx, iris.StatusBadRequest, CodeInvalidJSON)
		return
	}

	body, err := io.ReadAll(ctx.Request().Body)
	if err != nil {
		writeFail(ctx, iris.StatusBadRequest, CodeInvalidJSON)
		return
	}
	// 探测 task.content 字段是否存在（缺失 = 保留服务端现值）
	var probe struct {
		Task map[string]json.RawMessage `json:"task"`
	}
	if err := json.Unmarshal(body, &probe); err != nil {
		writeFail(ctx, iris.StatusBadRequest, CodeInvalidJSON)
		return
	}
	var req struct {
		Task         db.TaskItem `json:"task"`
		BaseRevision *int64      `json:"baseRevision"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		writeFail(ctx, iris.StatusBadRequest, CodeInvalidJSON)
		return
	}
	req.Task.ID = db.FlexString(taskID)

	if req.BaseRevision == nil {
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidParam, "baseRevision is required")
		return
	}
	if cur, err := s.db.GetRevision(rctx, userID); err == nil && *req.BaseRevision != cur {
		s.writeTaskConflict(ctx, orgID, userID, taskID, cur)
		return
	}

	// 缺失字段回填服务端现值（任务不存在时保持空值，UpdateTask 自然失败）：
	//   - content：列表瘦身（不传全文）后快捷修改路径无此字段
	//   - scheduledTime/dueTime：omitempty 序列化，空值省略——快捷修改同样会缺失
	//   - tags：omitempty 序列化，未打标签的任务该字段整体省略
	// 显式传值（含空串/空数组 = 用户主动清空）按传入值更新。
	hasContent := probe.Task["content"] != nil
	hasSTime := probe.Task["scheduledTime"] != nil
	hasDTime := probe.Task["dueTime"] != nil
	hasTags := probe.Task["tags"] != nil
	hasReminders := probe.Task["reminders"] != nil
	hasCC := probe.Task["cc"] != nil
	hasRepeat := probe.Task["repeat"] != nil
	hasParent := probe.Task["parentTaskId"] != nil
	if !hasContent || !hasSTime || !hasDTime || !hasTags || !hasReminders || !hasCC || !hasRepeat || !hasParent {
		if cur, exists, err := s.db.GetTaskByID(rctx, orgID, userID, taskID); err == nil && exists {
			if !hasContent {
				req.Task.Content = cur.Content
			}
			if !hasSTime {
				req.Task.ScheduledTime = cur.ScheduledTime
			}
			if !hasDTime {
				req.Task.DueTime = cur.DueTime
			}
			if !hasTags {
				req.Task.Tags = cur.Tags
			}
			if !hasReminders {
				req.Task.Reminders = cur.Reminders
			}
			if !hasCC {
				req.Task.CC = cur.CC
			}
			if !hasRepeat {
				req.Task.Repeat = cur.Repeat
			}
			if !hasParent {
				req.Task.ParentTaskID = cur.ParentTaskID
			}
		}
	}

	// 抄送归一化（去重/剔除本人）后校验（上限/同组织），非法直接 400
	req.Task.CC = normalizeCCIDs(req.Task.CC, userID)
	if err := s.validateTaskCC(rctx, orgID, userID, req.Task.CC); err != nil {
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidParam, err.Error())
		return
	}

	rev, err := s.db.UpdateTask(rctx, orgID, userID, req.Task)
	if err != nil {
		serverError(ctx, "update task failed", err, "task", taskID)
		return
	}
	slog.Info("task patched", "user", userID, "task", taskID, "status", req.Task.Status)
	writeOK(ctx, map[string]any{"status": "ok", "revision": rev})
}

// getTaskDetail 任务详情（GET /api/tasks/{id}）：
// 列表响应瘦身后 content 不随列表下发，编辑/查看详情场景按 id 拉取完整任务。
func (s *Server) getTaskDetail(ctx iris.Context) {
	taskID := strings.TrimSpace(ctx.Params().Get("id"))
	if taskID == "" {
		writeFail(ctx, iris.StatusBadRequest, CodeInvalidParam)
		return
	}
	task, exists, err := s.db.GetTaskByID(ctx.Request().Context(), currentOrgID(ctx), currentUserID(ctx), taskID)
	if err != nil {
		serverError(ctx, "get task failed", err, "task", taskID)
		return
	}
	if !exists {
		writeFail(ctx, iris.StatusNotFound, CodeNotFound)
		return
	}
	rev, err := s.db.GetRevision(ctx.Request().Context(), currentUserID(ctx))
	if err != nil {
		serverError(ctx, "get revision failed", err)
		return
	}
	writeOK(ctx, map[string]any{"task": task, "revision": rev})
}

// postTask 新增单条任务（POST /api/tasks/{id}）
func (s *Server) postTask(ctx iris.Context) {
	rctx := ctx.Request().Context()
	userID := currentUserID(ctx)
	orgID := currentOrgID(ctx)
	taskID := ctx.Params().Get("id")
	if taskID == "" {
		writeFail(ctx, iris.StatusBadRequest, CodeInvalidJSON)
		return
	}

	var req struct {
		Task         db.TaskItem `json:"task"`
		BaseRevision *int64      `json:"baseRevision"`
	}
	if err := readJSON(ctx, &req); err != nil {
		writeFail(ctx, iris.StatusBadRequest, CodeInvalidJSON)
		return
	}
	req.Task.ID = db.FlexString(taskID)

	if req.BaseRevision == nil {
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidParam, "baseRevision is required")
		return
	}
	if cur, err := s.db.GetRevision(rctx, userID); err == nil && *req.BaseRevision != cur {
		s.writeTaskConflict(ctx, orgID, userID, taskID, cur)
		return
	}

	// 抄送归一化（去重/剔除本人）后校验（上限/同组织），非法直接 400
	req.Task.CC = normalizeCCIDs(req.Task.CC, userID)
	if err := s.validateTaskCC(rctx, orgID, userID, req.Task.CC); err != nil {
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidParam, err.Error())
		return
	}

	rev, err := s.db.AddTask(rctx, orgID, userID, req.Task)
	if err != nil {
		serverError(ctx, "add task failed", err, "task", taskID)
		return
	}
	slog.Info("task added", "user", userID, "task", taskID)
	writeOK(ctx, map[string]any{"status": "ok", "revision": rev})
}

// deleteTask 删除单条任务（DELETE /api/tasks/{id}?baseRevision=12）
func (s *Server) deleteTask(ctx iris.Context) {
	rctx := ctx.Request().Context()
	userID := currentUserID(ctx)
	orgID := currentOrgID(ctx)
	taskID := ctx.Params().Get("id")
	if taskID == "" {
		writeFail(ctx, iris.StatusBadRequest, CodeInvalidJSON)
		return
	}

	// DELETE 无请求体，baseRevision 走 query（必填）
	base, baseErr := ctx.URLParamInt64("baseRevision")
	if baseErr != nil {
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidParam, "baseRevision is required")
		return
	}
	if cur, err := s.db.GetRevision(rctx, userID); err == nil && base != cur {
		s.writeTaskConflict(ctx, orgID, userID, taskID, cur)
		return
	}

	// scope：one（默认，只删本条）/ after（本条及以后）/ series（整个系列）
	scope := ctx.URLParamDefault("scope", "one")
	deleted, promoted, rev, err := s.db.DeleteTaskScoped(rctx, orgID, userID, taskID, scope)
	if errors.Is(err, db.ErrTaskNotFound) {
		writeFail(ctx, iris.StatusNotFound, CodeNotFound)
		return
	}
	if errors.Is(err, db.ErrInvalidDeleteScope) {
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidParam, "scope must be one|after|series")
		return
	}
	if err != nil {
		serverError(ctx, "delete task failed", err, "task", taskID)
		return
	}
	slog.Info("task deleted", "user", userID, "task", taskID, "scope", scope, "deleted", deleted)
	writeOK(ctx, map[string]any{
		"status":         "ok",
		"revision":       rev,
		"deleted":        deleted,
		"promotedRootId": promoted,
	})
}

// skipTask 跳过本次重复任务（POST /api/tasks/{id}/skip?baseRevision=12）：
// 生成下一条实例后删除当前实例，返回 {revision, nextTaskId}。
// nextTaskId 为空表示规则已到 until/count 终点，本条直接结束。
func (s *Server) skipTask(ctx iris.Context) {
	rctx := ctx.Request().Context()
	userID := currentUserID(ctx)
	orgID := currentOrgID(ctx)
	taskID := strings.TrimSpace(ctx.Params().Get("id"))
	if taskID == "" {
		writeFail(ctx, iris.StatusBadRequest, CodeInvalidJSON)
		return
	}

	base, baseErr := ctx.URLParamInt64("baseRevision")
	if baseErr != nil {
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidParam, "baseRevision is required")
		return
	}
	if cur, err := s.db.GetRevision(rctx, userID); err == nil && base != cur {
		s.writeTaskConflict(ctx, orgID, userID, taskID, cur)
		return
	}

	nextID, rev, err := s.db.SkipTask(rctx, orgID, userID, taskID)
	if err != nil {
		if errors.Is(err, db.ErrTaskNotFound) {
			writeFail(ctx, iris.StatusNotFound, CodeNotFound)
			return
		}
		if errors.Is(err, db.ErrNotRepeatable) {
			writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidParam, "task is not repeating")
			return
		}
		serverError(ctx, "skip task failed", err, "task", taskID)
		return
	}
	slog.Info("task skipped", "user", userID, "task", taskID, "next", nextID)
	writeOK(ctx, map[string]any{"status": "ok", "revision": rev, "nextTaskId": nextID})
}

// getTaskRevision 轻量版本号端点（GET /api/tasks/revision）：
// 多设备轮询对账用，只返回当前 revision，不拉任务数据。
func (s *Server) getTaskRevision(ctx iris.Context) {
	rev, err := s.db.GetRevision(ctx.Request().Context(), currentUserID(ctx))
	if err != nil {
		serverError(ctx, "get revision failed", err)
		return
	}
	writeOK(ctx, map[string]any{"revision": rev})
}

// ============================================================
// GET /api/tree
// ============================================================

type treeItem struct {
	Name  string `json:"name"`
	IsDir bool   `json:"isDir"`
	Size  int64  `json:"size,omitempty"`
	// IsDir 之外的链接标记：条目为符号链接时为 true（前端据此加角标；
	// 浏览/预览仍跟随链接展示真实内容，fsops 的移动/重命名/删除只作用于链接本身）
	IsLink bool `json:"isLink,omitempty"`
}

func (s *Server) handleTree(ctx iris.Context) {
	relPath := ctx.URLParam("path")
	if relPath == "" {
		relPath = "/"
	}

	// 安全检查：路径解析限定在当前用户根目录内
	fsPath, cleanPath, ok := s.resolveUserPathSafe(ctx, relPath)
	if !ok {
		writeFail(ctx, iris.StatusBadRequest, CodeInvalidPath)
		return
	}
	info, err := os.Stat(fsPath)
	if err != nil || !info.IsDir() {
		writeFail(ctx, iris.StatusNotFound, CodeNotFound)
		return
	}

	dirs, files, err := s.listTreeItems(fsPath)
	if err != nil {
		writeFail(ctx, iris.StatusForbidden, CodeForbidden)
		return
	}

	writeOK(ctx, treeData{Path: cleanPath, Dirs: dirs, Files: files})
}

func writeJSON(ctx iris.Context, status int, data any) {
	ctx.StatusCode(status)
	_ = ctx.JSON(data)
}

func readJSON(ctx iris.Context, v any) error {
	data, err := io.ReadAll(ctx.Request().Body)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}
