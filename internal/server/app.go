package server

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/kataras/iris/v12"
	"github.com/yiiewang/workbench/internal/config"
	"github.com/yiiewang/workbench/internal/core"
	"github.com/yiiewang/workbench/internal/db"
	"github.com/yiiewang/workbench/internal/events"
	"github.com/yiiewang/workbench/internal/workspace"
)

const (
	ServiceConfig      = "config"
	ServiceDB          = "db"
	ServiceTokenSecret = "tokenSecret"
	ServiceLogFile     = "logFile"
	ServiceServer      = "server"
)

// FromAppOptions 控制 NewFromApp 的装配路径。
type FromAppOptions struct {
	// AssembleOnly=true 时只装配 + 按 InitState 恢复（E2E guard 路径）；
	// false 时走 legacy（装配 + legacy 恢复），InitState 被忽略。
	AssembleOnly bool
	InitState    string
	// AfterInit 在恢复成功之后、返回之前执行（E2E 额外配置挂点）；返回错误则 NewFromApp 失败且不注册 "server"。
	AfterInit func(*Server) error
}

type appDeps struct {
	DB          *db.DB
	Cfg         *config.Config
	TokenSecret []byte
	LogFile     string
}

func resolveAppDeps(app *core.App) (appDeps, error) {
	if app == nil {
		return appDeps{}, fmt.Errorf("core app is nil")
	}
	database, ok := core.GetAs[*db.DB](app, ServiceDB)
	if !ok || database == nil {
		return appDeps{}, fmt.Errorf("missing core service %q", ServiceDB)
	}
	cfg, ok := core.GetAs[*config.Config](app, ServiceConfig)
	if !ok || cfg == nil {
		return appDeps{}, fmt.Errorf("missing core service %q", ServiceConfig)
	}
	tokenSecret, ok := core.GetAs[[]byte](app, ServiceTokenSecret)
	if !ok || tokenSecret == nil {
		return appDeps{}, fmt.Errorf("missing core service %q", ServiceTokenSecret)
	}
	logFile, ok := core.GetAs[string](app, ServiceLogFile)
	if !ok {
		return appDeps{}, fmt.Errorf("missing core service %q", ServiceLogFile)
	}
	return appDeps{DB: database, Cfg: cfg, TokenSecret: tokenSecret, LogFile: logFile}, nil
}

// newWithDeps 是 New/NewAssembleOnly/NewFromApp 共用的装配实现，保持既有错误文案。
func newWithDeps(deps appDeps) (*Server, error) {
	absDir, err := filepath.Abs(config.ResolvePath(deps.Cfg.Server.StaticDir))
	if err != nil {
		return nil, fmt.Errorf("resolve static dir: %w", err)
	}
	if err := os.MkdirAll(absDir, 0755); err != nil {
		return nil, fmt.Errorf("create static dir %s: %w", absDir, err)
	}
	adminRoot := filepath.Join(absDir, "_admin")
	if err := os.MkdirAll(adminRoot, 0755); err != nil {
		return nil, fmt.Errorf("create admin dir: %w", err)
	}
	srv := &Server{
		db:          deps.DB,
		cfg:         deps.Cfg,
		serDirAbs:   absDir,
		adminRoot:   adminRoot,
		tokenSecret: deps.TokenSecret,
		logFile:     deps.LogFile,
		// cron 在启动阶段即 Start，定时任务可能早于 App() 装配路由触发；
		// 提前建好 app，让工具执行所需的 ContextPool 始终可用。
		app: iris.New(),
	}
	if deps.Cfg != nil && deps.DB != nil && deps.Cfg.ExecutionLog.IsEnabled() {
		srv.execEvents = events.NewService(deps.DB, true)
	}
	if deps.Cfg != nil && deps.DB != nil && deps.Cfg.WorkspaceArtifacts.IsEnabled() {
		srv.workspaces = workspace.NewService(deps.DB, deps.DB, true)
	}
	caps, err := buildCapabilityRegistry(srv)
	if err != nil {
		return nil, fmt.Errorf("init capabilities: %w", err)
	}
	srv.caps = caps
	srv.workflows = newWorkflowService(srv)
	srv.profiles = newProfileService(srv)
	srv.patternsEnabled = true
	srv.plugins = newPluginService(srv)
	srv.business = newBusinessService(srv)
	srv.builderEnabled = newBuilderEnabled(srv)
	_ = srv.LoadEnabledPlugins(context.Background())
	return srv, nil
}

// NewFromApp 从 core.App 读取依赖并装配 Server；保留既有阶段错误前缀与错误链。
func NewFromApp(app *core.App, opt FromAppOptions) (*Server, error) {
	deps, err := resolveAppDeps(app)
	if err != nil {
		return nil, err
	}
	if !opt.AssembleOnly {
		srv, err := newWithDeps(deps)
		if err != nil {
			return nil, fmt.Errorf("create server: %w", err)
		}
		if err := srv.RunStartupRecovery(context.Background(), "legacy"); err != nil {
			return nil, fmt.Errorf("create server: %w", err)
		}
		srv.coreApp = app
		srv.registerPluginCloser(app)
		if opt.AfterInit != nil {
			if err := opt.AfterInit(srv); err != nil {
				return nil, err
			}
		}
		if err := app.Provide(ServiceServer, srv); err != nil {
			return nil, err
		}
		return srv, nil
	}
	if opt.InitState != db.E2EInitStateOpen && opt.InitState != db.E2EInitStateClosed {
		return nil, fmt.Errorf("invalid e2e init state %q", opt.InitState)
	}
	srv, err := newWithDeps(deps)
	if err != nil {
		return nil, fmt.Errorf("assemble server: %w", err)
	}
	if err := srv.RunStartupRecovery(context.Background(), opt.InitState); err != nil {
		return nil, fmt.Errorf("e2e startup recovery: %w", err)
	}
	srv.coreApp = app
	srv.registerPluginCloser(app)
	if opt.AfterInit != nil {
		if err := opt.AfterInit(srv); err != nil {
			return nil, err
		}
	}
	if err := app.Provide(ServiceServer, srv); err != nil {
		return nil, err
	}
	return srv, nil
}
