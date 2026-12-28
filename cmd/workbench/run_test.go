package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/kataras/iris/v12"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeRunTestConfig(t *testing.T, content string, mode os.FileMode) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte(content), mode))
	require.NoError(t, os.Chmod(path, mode))
	return path
}

func runTestConfigYAML(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	return fmt.Sprintf(`server:
  host: 127.0.0.1
  port: 18080
  static_dir: %q
database:
  path: %q
logging:
  dir: %q
schedule:
  enabled: false
auth:
  admin_setup_token: "setup-token"
`, filepath.Join(root, "static"), filepath.Join(root, "data", "test.db"), filepath.Join(root, "logs"))
}

func TestRunWithNonE2EStartup(t *testing.T) {
	root := t.TempDir()
	cfgYAML := fmt.Sprintf(`server:
  host: 127.0.0.1
  port: 18080
  static_dir: %q
database:
  path: %q
logging:
  dir: %q
schedule:
  enabled: false
auth:
  admin_setup_token: "setup-token"
`, filepath.Join(root, "static"), filepath.Join(root, "data", "test.db"), filepath.Join(root, "logs"))
	configPath := writeRunTestConfig(t, cfgYAML, 0o600)

	var gotApp *iris.Application
	var gotAddr string
	serveCalls := 0
	err := runWith(configPath, func(app *iris.Application, addr string) error {
		serveCalls++
		gotApp = app
		gotAddr = addr
		return nil
	})
	require.NoError(t, err)
	assert.Equal(t, 1, serveCalls)
	assert.NotNil(t, gotApp)
	assert.Equal(t, "127.0.0.1:18080", gotAddr)
	_, statErr := os.Stat(filepath.Join(root, "data", "test.db"))
	require.NoError(t, statErr, "db file should be created")
}

func TestRunWithInvalidE2EConfigFailsBeforeDBAndServe(t *testing.T) {
	root := t.TempDir()
	dbPath := filepath.Join(root, "data", "test.db")
	cfgYAML := fmt.Sprintf(`server:
  host: 0.0.0.0
  port: 18080
  static_dir: %q
  e2e:
    enabled: true
database:
  path: %q
logging:
  dir: %q
schedule:
  enabled: false
`, filepath.Join(root, "static"), dbPath, filepath.Join(root, "logs"))
	configPath := writeRunTestConfig(t, cfgYAML, 0o600)

	serveCalls := 0
	err := runWith(configPath, func(*iris.Application, string) error {
		serveCalls++
		return nil
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid e2e config")
	assert.Equal(t, 0, serveCalls)
	_, statErr := os.Stat(dbPath)
	assert.True(t, os.IsNotExist(statErr), "db must not be created before config validation passes")
}

func TestRunWithServeErrorWrapped(t *testing.T) {
	configPath := writeRunTestConfig(t, runTestConfigYAML(t), 0o600)
	boom := errors.New("listen failed")
	err := runWith(configPath, func(*iris.Application, string) error { return boom })
	require.Error(t, err)
	assert.ErrorIs(t, err, boom)
	assert.True(t, strings.HasPrefix(err.Error(), "server run: "), "got %q", err.Error())
}

func TestRunWithLoadConfigErrorWrapped(t *testing.T) {
	configPath := writeRunTestConfig(t, "server: [unclosed\n", 0o600)
	serveCalls := 0
	err := runWith(configPath, func(*iris.Application, string) error {
		serveCalls++
		return nil
	})
	require.Error(t, err)
	assert.True(t, strings.HasPrefix(err.Error(), "load config: "), "got %q", err.Error())
	assert.Equal(t, 0, serveCalls)
}

func TestRunWithE2EVerifyBeforeListen(t *testing.T) {
	root := t.TempDir()
	dataDir := filepath.Join(root, "data")
	require.NoError(t, os.Mkdir(dataDir, 0o700))
	dbPath := filepath.Join(dataDir, "test.db")
	f, err := os.OpenFile(dbPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	require.NoError(t, err)
	require.NoError(t, f.Close())
	require.NoError(t, os.Chmod(dbPath, 0o600))
	dbInfo, err := os.Stat(dbPath)
	require.NoError(t, err)
	dirInfo, err := os.Stat(dataDir)
	require.NoError(t, err)
	dst := dbInfo.Sys().(*syscall.Stat_t)
	dirSt := dirInfo.Sys().(*syscall.Stat_t)

	cfgYAML := fmt.Sprintf(`server:
  host: 127.0.0.1
  port: 18080
  static_dir: %q
  e2e:
    enabled: true
    run_id: "run-1"
    instance_nonce: "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
    init_guard: true
    expected_db_dev: %d
    expected_db_ino: %d
    expected_db_dir_dev: %d
    expected_db_dir_ino: %d
database:
  path: %q
logging:
  dir: %q
schedule:
  enabled: false
auth:
  admin_setup_token: "setup-token"
`, filepath.Join(root, "static"), int64(dst.Dev), int64(dst.Ino), int64(dirSt.Dev), int64(dirSt.Ino), dbPath, filepath.Join(root, "logs"))
	configPath := writeRunTestConfig(t, cfgYAML, 0o600)

	orig := verifyE2EConfigUnchanged
	t.Cleanup(func() { verifyE2EConfigUnchanged = orig })
	var verifyPath, verifySHA string
	verifyCalls := 0
	verifyE2EConfigUnchanged = func(path, sha string) error {
		verifyCalls++
		verifyPath, verifySHA = path, sha
		return errors.New("config replaced")
	}

	serveCalls := 0
	err = runWith(configPath, func(*iris.Application, string) error {
		serveCalls++
		return nil
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "e2e config replaced before listen")
	assert.Equal(t, 1, verifyCalls)
	assert.Equal(t, configPath, verifyPath)
	assert.Len(t, verifySHA, 64)
	assert.Equal(t, 0, serveCalls, "serve must not start when pre-listen verification fails")
}
