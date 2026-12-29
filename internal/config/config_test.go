package config

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.Server.Port != 8080 {
		t.Fatalf("port = %d, want 8080", cfg.Server.Port)
	}
	if cfg.Auth.TokenExpiryDays != 30 {
		t.Fatalf("expiry = %d, want 30", cfg.Auth.TokenExpiryDays)
	}
	if cfg.Logging.Level != "info" {
		t.Fatalf("level = %q, want info", cfg.Logging.Level)
	}
	if len(cfg.Server.Hidden) == 0 {
		t.Fatal("default Hidden should be non-empty")
	}
}

// 邮件 AI 建议缺省全开；显式 false 才关闭（指针穿过零值合并）
func TestEmailAdviceDefaults(t *testing.T) {
	a := DefaultConfig().Notify.Email.AIAdvice
	if !a.IsEnabled() || !a.UseWebSearch() || !a.UseThinking() {
		t.Fatalf("advice should default to enabled: %+v", a)
	}
	if got := a.Rounds(3); got != 3 {
		t.Fatalf("default rounds = %d, want fallback 3", got)
	}
	if got := a.Timeout().Seconds(); got != 90 {
		t.Fatalf("default timeout = %v, want 90s", a.Timeout())
	}
	off := false
	a.Enabled = &off
	if a.IsEnabled() {
		t.Fatal("explicit false must disable advice")
	}
}

// YAML 里的 ai_advice 覆盖默认值；未写的字段保持缺省
func TestLoad_EmailAdviceMerge(t *testing.T) {
	path := filepath.Join(t.TempDir(), "advice.yaml")
	content := `
notify:
  email:
    ai_advice:
      enabled: false
      max_rounds: 5
`
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	a := cfg.Notify.Email.AIAdvice
	if a.IsEnabled() {
		t.Fatal("enabled: false not applied")
	}
	if a.MaxRounds != 5 {
		t.Fatalf("max_rounds = %d, want 5", a.MaxRounds)
	}
	// 未配置的字段保留缺省开
	if !a.UseThinking() || !a.UseWebSearch() {
		t.Fatal("unset flags should keep default true")
	}
	if got := a.Timeout().Seconds(); got != 90 {
		t.Fatalf("unset timeout = %v, want 90s", a.Timeout())
	}
}

func TestLoad_MissingFile(t *testing.T) {
	cfg, err := Load(filepath.Join(t.TempDir(), "nope.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Server.Port != 8080 {
		t.Fatalf("missing file port = %d, want default 8080", cfg.Server.Port)
	}
}

func TestLoad_YAMLMerge(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "c.yaml")
	content := `
server:
  port: 9090
  static_dir: /var/www
database:
  path: /data/x.db
auth:
  token_expiry_days: 7
logging:
  level: debug
`
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Server.Port != 9090 {
		t.Fatalf("port = %d, want 9090", cfg.Server.Port)
	}
	if cfg.DB.Path != "/data/x.db" {
		t.Fatalf("db path = %q", cfg.DB.Path)
	}
	if cfg.Auth.TokenExpiryDays != 7 {
		t.Fatalf("expiry = %d, want 7", cfg.Auth.TokenExpiryDays)
	}
	if cfg.Logging.Level != "debug" {
		t.Fatalf("level = %q, want debug", cfg.Logging.Level)
	}
	// 未设置字段保留默认（Hidden 不被覆盖）
	if len(cfg.Server.Hidden) == 0 {
		t.Fatal("Hidden should keep default when unset in YAML")
	}
}

func TestLoad_InvalidYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.yaml")
	// 未闭合的 flow 序列，yaml.v3 应报错
	_ = os.WriteFile(path, []byte("server:\n  port: [1, 2\n"), 0600)
	if _, err := Load(path); err == nil {
		t.Fatal("invalid yaml should error")
	}
}

func TestResolvePath(t *testing.T) {
	home, _ := os.UserHomeDir()
	if got := ResolvePath("~/foo/bar"); got != filepath.Join(home, "foo", "bar") {
		t.Fatalf("ResolvePath ~/ = %q", got)
	}
	if got := ResolvePath("/abs/path"); got != "/abs/path" {
		t.Fatalf("ResolvePath /abs = %q, want /abs/path", got)
	}
	// 相对路径透传
	if got := ResolvePath("rel/path"); got != "rel/path" {
		t.Fatalf("ResolvePath rel = %q", got)
	}
}

// 配置文件里的 ${VAR} 在 Load 阶段展开：凭据只声明引用，代码不内置环境变量名。
func TestLoadExpandsEnvRefs(t *testing.T) {
	t.Setenv("WB_TEST_KEY", "sk-test-123")
	path := filepath.Join(t.TempDir(), "config.yaml")
	raw := `ai:
  chat:
    gateways:
      - id: a
        base_url: http://example.test/v1
        model: chat$model
        api_key: "${WB_TEST_KEY}"
  embedding:
    api_key: "${WB_TEST_MISSING}"
`
	if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.AI.Chat.Gateways[0].APIKey; got != "sk-test-123" {
		t.Fatalf("gateway key = %q, want expanded value", got)
	}
	if got := cfg.AI.Embedding.APIKey; got != "" {
		t.Fatalf("missing env should expand to empty, got %q", got)
	}
	// 裸 $ 不参与展开，避免误伤模型名、正则或密码
	if got := cfg.AI.Chat.Gateways[0].Model; got != "chat$model" {
		t.Fatalf("bare $ should stay literal, got %q", got)
	}
}

// ${VAR:-默认值}：未设置时用默认值，让仓库里的 config.yaml 直接可跑；设置了则以环境变量为准。
func TestLoadEnvRefDefault(t *testing.T) {
	if err := os.Unsetenv("WB_TEST_ABSENT"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Unsetenv("WB_TEST_ABSENT") })
	path := filepath.Join(t.TempDir(), "config.yaml")
	raw := `site_url: "${WB_TEST_ABSENT:-https://fallback.test}"
server:
  port: ${WB_TEST_PORT:-9000}
`
	if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SiteURL != "https://fallback.test" {
		t.Fatalf("site_url = %q, want default value", cfg.SiteURL)
	}
	if cfg.Server.Port != 9000 {
		t.Fatalf("port = %d, want default 9000", cfg.Server.Port)
	}

	t.Setenv("WB_TEST_ABSENT", "https://env.test")
	cfg, err = Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SiteURL != "https://env.test" {
		t.Fatalf("env should win over default, got %q", cfg.SiteURL)
	}
}

// 所有配置项都支持 ${...}：数字/布尔字段用不带引号的占位符，默认值里还能嵌套引用。
func TestLoadEnvRefAnyField(t *testing.T) {
	t.Setenv("WB_TEST_PORT", "9123")
	t.Setenv("WB_TEST_ON", "true")
	t.Setenv("WB_TEST_BASE", "https://b.test")
	path := filepath.Join(t.TempDir(), "config.yaml")
	raw := `site_url: "${WB_TEST_MISSING:-${WB_TEST_BASE}}"
server:
  port: ${WB_TEST_PORT}
  allow_symlink: ${WB_TEST_ON}
schedule:
  enabled: ${WB_TEST_OFF:-${WB_TEST_ALSO_OFF:-false}}
`
	if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SiteURL != "https://b.test" {
		t.Fatalf("nested default = %q, want inner var value", cfg.SiteURL)
	}
	if cfg.Server.Port != 9123 {
		t.Fatalf("port = %d, want 9123", cfg.Server.Port)
	}
	if !cfg.Server.AllowSymlink {
		t.Fatal("bool placeholder should parse as true")
	}
	if cfg.Schedule.Enabled {
		t.Fatal("nested default for bool should parse as false")
	}
}

func TestE2EConfigValidate(t *testing.T) {
	nonce := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	valid := E2EConfig{
		Enabled:          true,
		RunID:            "run-1",
		InstanceNonce:    nonce,
		InitGuard:        true,
		ExpectedDBDev:    1,
		ExpectedDBIno:    2,
		ExpectedDBDirDev: 3,
		ExpectedDBDirIno: 4,
	}
	if err := valid.Validate("127.0.0.1"); err != nil {
		t.Fatalf("valid e2e config rejected: %v", err)
	}
	if err := valid.Validate("::1"); err != nil {
		t.Fatalf("valid e2e config rejected on ::1: %v", err)
	}
	disabled := valid
	disabled.Enabled = false
	if err := disabled.Validate(""); err != nil {
		t.Fatalf("disabled e2e config should validate with any host: %v", err)
	}
	if err := valid.Validate("0.0.0.0"); err == nil {
		t.Fatal("non-loopback host should be rejected")
	}
	cases := map[string]func(*E2EConfig){
		"empty run id":    func(c *E2EConfig) { c.RunID = "" },
		"short nonce":     func(c *E2EConfig) { c.InstanceNonce = "abcd" },
		"non-hex nonce":   func(c *E2EConfig) { c.InstanceNonce = "zz" + nonce[2:] },
		"init guard off":  func(c *E2EConfig) { c.InitGuard = false },
		"missing dev":     func(c *E2EConfig) { c.ExpectedDBDev = 0 },
		"missing dir ino": func(c *E2EConfig) { c.ExpectedDBDirIno = 0 },
	}
	for name, mutate := range cases {
		c := valid
		mutate(&c)
		if err := c.Validate("127.0.0.1"); err == nil {
			t.Fatalf("%s: expected validation error", name)
		}
	}
}

func TestLoad_E2EMerge(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	raw := `server:
  host: "127.0.0.1"
  e2e:
    enabled: true
    run_id: "run-1"
    instance_nonce: "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
    init_guard: true
    expected_db_dev: 10
    expected_db_ino: 20
    expected_db_dir_dev: 30
    expected_db_dir_ino: 40
`
	if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Server.Host != "127.0.0.1" || !cfg.Server.E2E.Enabled || cfg.Server.E2E.RunID != "run-1" ||
		cfg.Server.E2E.ExpectedDBIno != 20 || cfg.Server.E2E.ExpectedDBDirIno != 40 {
		t.Fatalf("e2e config not merged: %+v", cfg.Server)
	}
	if err := cfg.Server.E2E.Validate(cfg.Server.Host); err != nil {
		t.Fatalf("loaded e2e config invalid: %v", err)
	}
}

func TestLoadWithRawAndExplicitE2EFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	raw := "server:\n  host: \"127.0.0.1\"\n"
	if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, gotRaw, err := LoadWithRaw(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(gotRaw) != raw || cfg.Server.Host != "127.0.0.1" {
		t.Fatalf("raw/config mismatch: raw=%q host=%q", gotRaw, cfg.Server.Host)
	}
	if err := ValidateExplicitE2EFile(path, gotRaw); err != nil {
		t.Fatalf("valid explicit file rejected: %v", err)
	}
	if err := ValidateExplicitE2EFile(path, nil); err == nil {
		t.Fatal("missing raw bytes should be rejected")
	}
	if err := ValidateExplicitE2EFile("relative/config.yaml", gotRaw); err == nil {
		t.Fatal("relative path should be rejected")
	}
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := ValidateExplicitE2EFile(path, gotRaw); err == nil {
		t.Fatal("0644 config should be rejected")
	}
	link := filepath.Join(dir, "link.yaml")
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ValidateExplicitE2EFile(link, gotRaw); err == nil {
		t.Fatal("symlink config should be rejected")
	}
}

func TestVerifyExplicitE2EFileUnchanged(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("server:\n  host: \"127.0.0.1\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, raw, err := LoadWithRaw(path)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(raw)
	digest := hex.EncodeToString(sum[:])
	if err := VerifyExplicitE2EFileUnchanged(path, digest); err != nil {
		t.Fatalf("unchanged config rejected: %v", err)
	}
	if err := os.WriteFile(path, []byte("server:\n  host: \"::1\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := VerifyExplicitE2EFileUnchanged(path, digest); err == nil {
		t.Fatal("changed config should be rejected")
	}
}

func TestExecutionLogConfigDefaultAndOverride(t *testing.T) {
	cfg := DefaultConfig()
	assert.True(t, cfg.ExecutionLog.IsEnabled(), "execution log enabled by default")

	off := false
	dst := DefaultConfig()
	mergeConfig(dst, &Config{ExecutionLog: ExecutionLogConfig{Enabled: &off}})
	assert.False(t, dst.ExecutionLog.IsEnabled())

	on := true
	dst2 := DefaultConfig()
	mergeConfig(dst2, &Config{ExecutionLog: ExecutionLogConfig{Enabled: &on}})
	assert.True(t, dst2.ExecutionLog.IsEnabled())

	// 未显式配置（零值）合并保留默认
	dst3 := DefaultConfig()
	mergeConfig(dst3, &Config{})
	assert.True(t, dst3.ExecutionLog.IsEnabled())
}

func TestWorkspaceArtifactsConfigDefaultAndOverride(t *testing.T) {
	cfg := DefaultConfig()
	assert.True(t, cfg.WorkspaceArtifacts.IsEnabled(), "workspace artifacts enabled by default")

	off := false
	dst := DefaultConfig()
	mergeConfig(dst, &Config{WorkspaceArtifacts: WorkspaceArtifactsConfig{Enabled: &off}})
	assert.False(t, dst.WorkspaceArtifacts.IsEnabled())

	dst2 := DefaultConfig()
	mergeConfig(dst2, &Config{})
	assert.True(t, dst2.WorkspaceArtifacts.IsEnabled())
}

func TestCapabilitiesConfigDefaultAndOverride(t *testing.T) {
	cfg := DefaultConfig()
	resolved := cfg.Capabilities.Resolved()
	assert.Equal(t, "local", resolved.FS)
	assert.Equal(t, "openai_compat", resolved.LLM)
	assert.Equal(t, "http", resolved.MCP)
	assert.Equal(t, "default", resolved.Notify)
	assert.Equal(t, "workspace", resolved.Store)

	dst := DefaultConfig()
	mergeConfig(dst, &Config{Capabilities: CapabilitiesConfig{FS: "custom-fs", Notify: "custom-notify"}})
	resolved = dst.Capabilities.Resolved()
	assert.Equal(t, "custom-fs", resolved.FS)
	assert.Equal(t, "custom-notify", resolved.Notify)
	assert.Equal(t, "openai_compat", resolved.LLM, "empty fields keep defaults")

	dst2 := DefaultConfig()
	mergeConfig(dst2, &Config{})
	assert.Equal(t, "local", dst2.Capabilities.Resolved().FS)
}

func TestCapabilitiesConfigWebOverride(t *testing.T) {
	cfg := DefaultConfig()
	assert.Empty(t, cfg.Capabilities.Resolved().Web, "web provider off by default")

	dst := DefaultConfig()
	mergeConfig(dst, &Config{Capabilities: CapabilitiesConfig{Web: "mcp"}})
	assert.Equal(t, "mcp", dst.Capabilities.Resolved().Web)
	assert.Equal(t, "local", dst.Capabilities.Resolved().FS)

	dst2 := DefaultConfig()
	mergeConfig(dst2, &Config{})
	assert.Empty(t, dst2.Capabilities.Resolved().Web)
}
