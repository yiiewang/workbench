// workbench 个人开发平台入口
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/kataras/iris/v12"
	"github.com/yiiewang/workbench/internal/config"
	"github.com/yiiewang/workbench/internal/db"
	"github.com/yiiewang/workbench/internal/server"
)

func main() {
	if err := run(); err != nil {
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}
}

// parseLogLevel 将配置字符串转为 slog.Level，默认 info。
func parseLogLevel(s string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// listenAddr 按 host:port 规则拼接监听地址（IPv6 字面量加方括号）。
func listenAddr(host string, port int) string {
	return net.JoinHostPort(host, strconv.Itoa(port))
}

// run 承载全部启动逻辑；返回 error 时 main 中的 slog.Error+os.Exit 才执行，
// 此时 run 内的 defer（如 database.Close）已正常释放，避免 exitAfterDefer。
func run() error {
	// 先用默认级别初始化结构化日志，配置加载后按 cfg.Logging.Level 调整
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	configPath := flag.String("config", "config.yaml", "path to config YAML file")
	flag.Parse()

	// 加载配置
	cfg, rawCfg, err := config.LoadWithRaw(*configPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	if err := cfg.Server.E2E.Validate(cfg.Server.Host); err != nil {
		return fmt.Errorf("invalid e2e config: %w", err)
	}
	var e2eConfigSHA256 string
	if cfg.Server.E2E.Enabled {
		// E2E guard 路径：同一份原始字节完成校验与 SHA-256，禁止回退/另读。
		if err := config.ValidateExplicitE2EFile(*configPath, rawCfg); err != nil {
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

	// 初始化 HTTP Server；E2E guard 路径先只装配，再按校验后的初始化状态恢复
	var srv *server.Server
	if cfg.Server.E2E.Enabled {
		srv, err = server.NewAssembleOnly(database, cfg, tokenSecret, logFile)
		if err != nil {
			return fmt.Errorf("assemble server: %w", err)
		}
		if err := srv.RunStartupRecovery(context.Background(), e2eInit.State); err != nil {
			return fmt.Errorf("e2e startup recovery: %w", err)
		}
	} else {
		srv, err = server.New(database, cfg, tokenSecret, logFile)
		if err != nil {
			return fmt.Errorf("create server: %w", err)
		}
	}
	if cfg.Server.E2E.Enabled {
		srv.ConfigureE2EReadyProbe(cfg.Server.E2E.InstanceNonce, cfg.Server.E2E.RunID, "backend")
		canonicalDBPath, perr := filepath.Abs(dbPath)
		if perr != nil {
			return fmt.Errorf("resolve e2e db path: %w", perr)
		}
		if canonicalDBPath, perr = filepath.EvalSymlinks(canonicalDBPath); perr != nil {
			return fmt.Errorf("canonicalize e2e db path: %w", perr)
		}
		dbSum := sha256.Sum256([]byte(cfg.Server.E2E.InstanceNonce + "\n" + canonicalDBPath))
		listenAddress := listenAddr(cfg.Server.Host, cfg.Server.Port)
		srv.ConfigureE2EIdentityContext(e2eConfigSHA256, hex.EncodeToString(dbSum[:]), listenAddress)
		if err := srv.ConfigureE2EInitGuard(db.E2EInitGuardProtocolVersion, true, e2eInit.State, true); err != nil {
			return fmt.Errorf("configure e2e init guard: %w", err)
		}
	}

	app := srv.App()
	if cfg.Server.E2E.Enabled {
		srv.SetE2EShutdown(func() {
			sctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			_ = app.Shutdown(sctx)
		})
	}

	if cfg.Server.E2E.Enabled {
		if err := config.VerifyExplicitE2EFileUnchanged(*configPath, e2eConfigSHA256); err != nil {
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
	if err := app.Run(iris.Addr(addr), iris.WithoutServerError(iris.ErrServerClosed)); err != nil {
		return fmt.Errorf("server run: %w", err)
	}
	return nil
}

// serverLogURL 生成启动日志中的可读 URL：空 host 回退 localhost，其余按 host:port 规则拼接。
func serverLogURL(host string, port int) string {
	if host == "" {
		host = "localhost"
	}
	return "http://" + listenAddr(host, port)
}
