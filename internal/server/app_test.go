package server

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yiiewang/workbench/internal/config"
	"github.com/yiiewang/workbench/internal/core"
	"github.com/yiiewang/workbench/internal/db"
)

func newCoreTestApp(t *testing.T, cfg *config.Config) (*core.App, *db.DB) {
	t.Helper()
	dbDir, err := os.MkdirTemp("", "wbcore")
	require.NoError(t, err)
	d, err := db.Open(filepath.Join(dbDir, "test.db"))
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = d.Close()
		_ = os.RemoveAll(dbDir)
	})
	if cfg == nil {
		cfg = config.DefaultConfig()
	}
	if cfg.Server.StaticDir == "" {
		cfg.Server.StaticDir = t.TempDir()
	}
	cfg.Schedule.Enabled = false
	app := core.NewApp()
	require.NoError(t, app.Provide(ServiceDB, d))
	require.NoError(t, app.Provide(ServiceConfig, cfg))
	require.NoError(t, app.Provide(ServiceTokenSecret, []byte("test-secret-key")))
	require.NoError(t, app.Provide(ServiceLogFile, filepath.Join(t.TempDir(), "preview.log")))
	return app, d
}

func TestNewFromAppMissingServices(t *testing.T) {
	app := core.NewApp()
	_, err := NewFromApp(app, FromAppOptions{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), `missing core service "db"`)

	cfg := config.DefaultConfig()
	app2, _ := newCoreTestApp(t, cfg)
	srv, err := NewFromApp(app2, FromAppOptions{})
	require.NoError(t, err)
	require.NotNil(t, srv)
	assert.Same(t, app2, srv.coreApp)
	v, ok := app2.Get(ServiceServer)
	require.True(t, ok)
	assert.Same(t, srv, v)
	assert.True(t, srv.coreApp != nil)

	// 重复注册 "server" 固定返回 ErrDuplicateService
	app3, _ := newCoreTestApp(t, config.DefaultConfig())
	require.NoError(t, app3.Provide(ServiceServer, "taken"))
	_, err = NewFromApp(app3, FromAppOptions{})
	require.Error(t, err)
	assert.ErrorIs(t, err, core.ErrDuplicateService)
}

func TestNewFromAppAfterInitFailureAndInvalidInitState(t *testing.T) {
	app, _ := newCoreTestApp(t, config.DefaultConfig())
	boom := errors.New("after init failed")
	_, err := NewFromApp(app, FromAppOptions{
		AfterInit: func(*Server) error { return boom },
	})
	require.Error(t, err)
	assert.ErrorIs(t, err, boom)
	assert.False(t, app.Has(ServiceServer), "server service must not be registered when AfterInit fails")

	app2, _ := newCoreTestApp(t, config.DefaultConfig())
	_, err = NewFromApp(app2, FromAppOptions{AssembleOnly: true, InitState: "BOGUS"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid e2e init state")
	assert.False(t, app2.Has(ServiceServer))
}

func TestNewFromAppLegacyErrorPrefix(t *testing.T) {
	cfg := config.DefaultConfig()
	blocker := filepath.Join(t.TempDir(), "blocker")
	require.NoError(t, os.WriteFile(blocker, []byte("x"), 0o600))
	cfg.Server.StaticDir = filepath.Join(blocker, "static")
	app, _ := newCoreTestApp(t, cfg)
	_, err := NewFromApp(app, FromAppOptions{})
	require.Error(t, err)
	assert.True(t, strings.HasPrefix(err.Error(), "create server: "), "got %q", err.Error())
}

func TestNewFromAppE2EAssembleOnlyOpen(t *testing.T) {
	root := t.TempDir()
	dataDir := filepath.Join(root, "data")
	require.NoError(t, os.Mkdir(dataDir, 0o700))
	dbPath := filepath.Join(dataDir, "test.db")
	f, err := os.OpenFile(dbPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	require.NoError(t, err)
	require.NoError(t, f.Close())
	dbInfo, err := os.Stat(dbPath)
	require.NoError(t, err)
	dirInfo, err := os.Stat(dataDir)
	require.NoError(t, err)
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
	require.NoError(t, err)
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
	cfg.Schedule.Enabled = false
	app := core.NewApp()
	require.NoError(t, app.Provide(ServiceDB, d))
	require.NoError(t, app.Provide(ServiceConfig, cfg))
	require.NoError(t, app.Provide(ServiceTokenSecret, []byte("test-secret")))
	require.NoError(t, app.Provide(ServiceLogFile, filepath.Join(t.TempDir(), "preview.log")))

	afterInitCalls := 0
	srv, err := NewFromApp(app, FromAppOptions{
		AssembleOnly: true,
		InitState:    db.E2EInitStateOpen,
		AfterInit: func(s *Server) error {
			afterInitCalls++
			return nil
		},
	})
	require.NoError(t, err)
	assert.Equal(t, 1, afterInitCalls)
	assert.Nil(t, srv.scheduler, "OPEN state must not start scheduler")
	assert.NotNil(t, srv.bus)
	hasUsers, err := d.HasAnyUser(context.Background())
	require.NoError(t, err)
	assert.False(t, hasUsers, "OPEN state must not write business data")
	assert.True(t, app.Has(ServiceServer))
}
