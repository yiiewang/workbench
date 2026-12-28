package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/kataras/iris/v12"
	"github.com/yiiewang/workbench/internal/config"
	"github.com/yiiewang/workbench/internal/core"
	"github.com/yiiewang/workbench/internal/db"
	"github.com/yiiewang/workbench/internal/server"
)

type serveFunc func(app *iris.Application, addr string) error

// verifyE2EConfigUnchanged 是 E2E 监听前配置复验的注入点，生产固定指向 config 实现，测试可替换。
var verifyE2EConfigUnchanged = config.VerifyExplicitE2EFileUnchanged

type serverHolder struct {
	srv *server.Server
}

// serverModule 把 Server 的装配/恢复纳入 core.App 生命周期。
type serverModule struct {
	holder   *serverHolder
	cfg      *config.Config
	e2e      bool
	dbPath   string
	e2eState string
	e2eSHA   string
}

func (m *serverModule) Name() string { return "server" }

func (m *serverModule) Provides() []string { return []string{server.ServiceServer} }

func (m *serverModule) Requires() []string {
	return []string{
		server.ServiceConfig,
		server.ServiceDB,
		server.ServiceTokenSecret,
		server.ServiceLogFile,
	}
}

func (m *serverModule) Close(context.Context) error { return nil }

func (m *serverModule) Init(_ context.Context, app *core.App) error {
	opt := server.FromAppOptions{AssembleOnly: m.e2e}
	if m.e2e {
		opt.InitState = m.e2eState
		opt.AfterInit = func(srv *server.Server) error {
			srv.ConfigureE2EReadyProbe(m.cfg.Server.E2E.InstanceNonce, m.cfg.Server.E2E.RunID, "backend")
			canonicalDBPath, perr := filepath.Abs(m.dbPath)
			if perr != nil {
				return fmt.Errorf("resolve e2e db path: %w", perr)
			}
			if canonicalDBPath, perr = filepath.EvalSymlinks(canonicalDBPath); perr != nil {
				return fmt.Errorf("canonicalize e2e db path: %w", perr)
			}
			dbSum := sha256.Sum256([]byte(m.cfg.Server.E2E.InstanceNonce + "\n" + canonicalDBPath))
			listenAddress := listenAddr(m.cfg.Server.Host, m.cfg.Server.Port)
			srv.ConfigureE2EIdentityContext(m.e2eSHA, hex.EncodeToString(dbSum[:]), listenAddress)
			if err := srv.ConfigureE2EInitGuard(db.E2EInitGuardProtocolVersion, true, m.e2eState, true); err != nil {
				return fmt.Errorf("configure e2e init guard: %w", err)
			}
			return nil
		}
	}
	srv, err := server.NewFromApp(app, opt)
	if err != nil {
		return err
	}
	m.holder.srv = srv
	return nil
}

// runWith 承载全部启动逻辑；返回 error 时 main 中的 slog.Error+os.Exit 才执行，
// 此时 runWith 内的 defer（app.Close / database.Close）已正常释放，避免 exitAfterDefer。
func runWith(configPath string, serve serveFunc) error {
	// 先用默认级别初始化结构化日志，配置加载后按 cfg.Logging.Level 调整
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	// 加载配置
	cfg, rawCfg, err := config.LoadWithRaw(configPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	coreApp := core.NewApp()
	if err := coreApp.AddValidator("server-e2e-config", func() error {
		if err := cfg.Server.E2E.Validate(cfg.Server.Host); err != nil {
			return fmt.Errorf("invalid e2e config: %w", err)
		}
		return nil
	}); err != nil {
		return err
	}
	if err := coreApp.Validate(); err != nil {
		return err
	}

	var e2eConfigSHA256 string
	if cfg.Server.E2E.Enabled {
		// E2E guard 路径：同一份原始字节完成校验与 SHA-256，禁止回退/另读。
		if err := config.ValidateExplicitE2EFile(configPath, rawCfg); err != nil {
			return fmt.Errorf("invalid e2e config file: %w", err)
		}
		sum := sha256.Sum256(rawCfg)
		e2eConfigSHA256 = hex.EncodeToString(sum[:])
	}

	// 按配置级别重建 logger
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: parseLogLevel(cfg.Logging.Level)})))

	// 解析路径
	staticDir := config.ResolvePath(cfg.Server.StaticDir)
	dbPath := config.ResolvePath(cfg.DB.Path)
	logDir := config.ResolvePath(cfg.Logging.Dir)

	// 确保目录存在；E2E guard 路径的 data 目录由 Harness 独占创建，不代为创建
	dirs := []string{staticDir, logDir}
	if !cfg.Server.E2E.Enabled {
		dirs = append(dirs, filepath.Dir(dbPath))
	}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("create directory %s: %w", dir, err)
		}
	}

	// 初始化数据库
	var database *db.DB
	var e2eInit db.E2EInitInfo
	if cfg.Server.E2E.Enabled {
		absDBPath, aerr := filepath.Abs(dbPath)
		if aerr != nil {
			return fmt.Errorf("resolve e2e db path: %w", aerr)
		}
		database, e2eInit, err = db.OpenE2EVerified(db.E2EOpenOptions{
			DBPath:         absDBPath,
			ExpectedDBDev:  cfg.Server.E2E.ExpectedDBDev,
			ExpectedDBIno:  cfg.Server.E2E.ExpectedDBIno,
			ExpectedDirDev: cfg.Server.E2E.ExpectedDBDirDev,
			ExpectedDirIno: cfg.Server.E2E.ExpectedDBDirIno,
		})
		if err != nil {
			return fmt.Errorf("open e2e database: %w", err)
		}
	} else {
		database, err = db.Open(dbPath)
		if err != nil {
			return fmt.Errorf("open database: %w", err)
		}
	}
	defer database.Close()

	// 加载 token 秘钥（存入 db，自动迁移旧 .token_secret 文件）
	tokenSecret, err := database.LoadOrCreateSecret(context.Background(), "token", filepath.Join(staticDir, ".token_secret"))
	if err != nil {
		return fmt.Errorf("load token secret: %w", err)
	}

	// 首次初始化安全告警：系统尚无任何用户且未配置引导码时，第一个 set-password
	// 的访问者将成为超管（抢占窗口）。提示用 ADMIN_SETUP_TOKEN 关闭该窗口。
	if cfg.Auth.AdminSetupToken == "" {
		if hasUsers, err := database.HasAnyUser(context.Background()); err == nil && !hasUsers {
			slog.Warn("ADMIN_SETUP_TOKEN not set: first caller of /api/set-password becomes super admin. " +
				"Set ADMIN_SETUP_TOKEN env (e.g. `openssl rand -hex 16`) before first launch to close this window.")
		}
	}

	logFile := filepath.Join(logDir, "preview.log")

	if err := coreApp.Provide(server.ServiceConfig, cfg); err != nil {
		return err
	}
	if err := coreApp.Provide(server.ServiceDB, database); err != nil {
		return err
	}
	if err := coreApp.Provide(server.ServiceTokenSecret, tokenSecret); err != nil {
		return err
	}
	if err := coreApp.Provide(server.ServiceLogFile, logFile); err != nil {
		return err
	}

	holder := &serverHolder{}
	mod := &serverModule{
		holder:   holder,
		cfg:      cfg,
		e2e:      cfg.Server.E2E.Enabled,
		dbPath:   dbPath,
		e2eState: e2eInit.State,
		e2eSHA:   e2eConfigSHA256,
	}
	if err := coreApp.Register(mod); err != nil {
		return err
	}
	if err := coreApp.Start(context.Background()); err != nil {
		return err
	}
	defer func() {
		if err := coreApp.Close(context.Background()); err != nil {
			slog.Error("close core app", "err", err)
		}
	}()

	srv := holder.srv
	irisApp := srv.App()
	if cfg.Server.E2E.Enabled {
		srv.SetE2EShutdown(func() {
			sctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			_ = irisApp.Shutdown(sctx)
		})
		if err := verifyE2EConfigUnchanged(configPath, e2eConfigSHA256); err != nil {
			return fmt.Errorf("e2e config replaced before listen: %w", err)
		}
	}

	slog.Info("server started",
		"url", serverLogURL(cfg.Server.Host, cfg.Server.Port),
		"host", cfg.Server.Host,
		"port", cfg.Server.Port,
		"static_dir", staticDir,
		"db", dbPath,
		"log_file", logFile,
	)

	addr := listenAddr(cfg.Server.Host, cfg.Server.Port)
	if err := serve(irisApp, addr); err != nil {
		return fmt.Errorf("server run: %w", err)
	}
	return nil
}
