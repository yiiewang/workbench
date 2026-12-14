package config

import (
	"os"
	"path/filepath"
	"testing"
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
