// Package config 统一配置加载，支持 YAML 格式
package config

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Config 应用总配置
// SiteURL 为站点对外根地址（如 https://wb.example.com），供邮件跳转等无 HTTP 请求上下文的场景使用。
type Config struct {
	SiteURL            string                   `yaml:"site_url"`
	Server             ServerConfig             `yaml:"server"`
	DB                 DBConfig                 `yaml:"database"`
	Auth               AuthConfig               `yaml:"auth"`
	Routes             map[string]string        `yaml:"routes"`
	Logging            LogConfig                `yaml:"logging"`
	AI                 AIConfig                 `yaml:"ai"`
	Schedule           ScheduleConfig           `yaml:"schedule"`
	Notify             NotifyConfig             `yaml:"notify"`
	ExecutionLog       ExecutionLogConfig       `yaml:"execution_log"`
	WorkspaceArtifacts WorkspaceArtifactsConfig `yaml:"workspace_artifacts"`
	Capabilities       CapabilitiesConfig       `yaml:"capabilities"`
}

// CapabilitiesConfig 能力 Provider 装配（P1-S4）；空值表示使用内置默认名。
type CapabilitiesConfig struct {
	FS     string `yaml:"fs"`
	LLM    string `yaml:"llm"`
	MCP    string `yaml:"mcp"`
	Notify string `yaml:"notify"`
	Store  string `yaml:"store"`
	Web    string `yaml:"web"` // 缺省空（不注册）；当前仅 "mcp"
}

// ResolvedCapabilities 返回归一化后的 Provider 名（空值回落到内置默认）。
func (c CapabilitiesConfig) Resolved() CapabilitiesConfig {
	out := c
	if out.FS == "" {
		out.FS = "local"
	}
	if out.LLM == "" {
		out.LLM = "openai_compat"
	}
	if out.MCP == "" {
		out.MCP = "http"
	}
	if out.Notify == "" {
		out.Notify = "default"
	}
	if out.Store == "" {
		out.Store = "workspace"
	}
	return out
}

// ExecutionLogConfig 执行日志影子写入开关（S2：executions/execution_events）。
type ExecutionLogConfig struct {
	Enabled *bool `yaml:"enabled"` // 缺省 true；false 时零写入
}

// IsEnabled 是否开启执行日志影子写入（缺省开）。
func (c ExecutionLogConfig) IsEnabled() bool { return c.Enabled == nil || *c.Enabled }

// WorkspaceArtifactsConfig Workspace/Artifact 元数据影子索引开关（S3）。
type WorkspaceArtifactsConfig struct {
	Enabled *bool `yaml:"enabled"` // 缺省 true；false 时零写入/零元数据操作
}

// IsEnabled 是否开启 Workspace/Artifact 元数据影子索引（缺省开）。
func (c WorkspaceArtifactsConfig) IsEnabled() bool { return c.Enabled == nil || *c.Enabled }

// ScheduleConfig 定时调度配置（schedule 包：cron 引擎 + 事件总线）
type ScheduleConfig struct {
	// Enabled 开启定时任务（关闭 = 调度器不启动，不影响其他功能）
	Enabled bool `yaml:"enabled"`
	// Timezone cron 表达式求值时区（IANA 名，如 Asia/Shanghai；缺省 UTC）
	Timezone string `yaml:"timezone"`
	// TodoDueCron 到期扫描 cron 表达式（5 段），缺省 "*/5 * * * *"
	TodoDueCron string `yaml:"todo_due_cron"`
}

// NotifyConfig 通知渠道配置（订阅 schedule 事件总线）
type NotifyConfig struct {
	Email EmailNotifyConfig `yaml:"email"`
}

// EmailNotifyConfig 邮箱通知配置。
// 账号与授权码不落仓库：config.yaml 里用 ${EMAIL_USER} / ${EMAIL_PASS} 引用环境变量。
type EmailNotifyConfig struct {
	Enabled  bool   `yaml:"enabled"`
	Host     string `yaml:"host"`      // SMTP 服务器，如 smtp.qq.com
	Port     int    `yaml:"port"`      // 587（STARTTLS；465 出站常被云厂商干预）
	User     string `yaml:"user"`      // SMTP 认证用户名（仅登录鉴权用，QQ 邮箱为完整地址）
	Password string `yaml:"password"`  // SMTP 授权码（缺省回落到环境变量 EMAIL_PASS）
	From     string `yaml:"from"`      // 系统发件邮箱（收件人看到的发件地址）
	FromName string `yaml:"from_name"` // 发件人显示名，缺省 "Workbench"
	// AIAdvice 每封邮件附「AI 建议」：根据邮件内容给行动建议与风险提示
	AIAdvice EmailAdviceConfig `yaml:"ai_advice"`
}

// EmailAdviceConfig 邮件 AI 建议配置。缺省全开：每封邮件多一次（含工具轮次）模型调用，
// 显式写 false 才关闭。指针字段用于穿过 mergeConfig 的零值合并。
type EmailAdviceConfig struct {
	Enabled        *bool `yaml:"enabled"`         // 缺省 true
	WebSearch      *bool `yaml:"web_search"`      // 缺省 true；需 MCP 检索工具，未配置自动缺席
	Thinking       *bool `yaml:"thinking"`        // 缺省 true
	MaxRounds      int   `yaml:"max_rounds"`      // 工具轮次预算，缺省 3
	TimeoutSeconds int   `yaml:"timeout_seconds"` // 强制建议生成的硬超时，缺省 90
}

// IsEnabled 是否生成建议（缺省开）
func (c EmailAdviceConfig) IsEnabled() bool { return c.Enabled == nil || *c.Enabled }

// UseWebSearch 是否允许联网检索（缺省开）
func (c EmailAdviceConfig) UseWebSearch() bool { return c.WebSearch == nil || *c.WebSearch }

// UseThinking 是否允许模型思考（缺省开）
func (c EmailAdviceConfig) UseThinking() bool { return c.Thinking == nil || *c.Thinking }

// Rounds 工具轮次预算：未配置时用调用方给的缺省值
func (c EmailAdviceConfig) Rounds(fallback int) int {
	if c.MaxRounds <= 0 {
		return fallback
	}
	return c.MaxRounds
}

// Timeout 建议生成的硬超时：建议不值得拖住邮件投递
func (c EmailAdviceConfig) Timeout() time.Duration {
	if c.TimeoutSeconds <= 0 {
		return 90 * time.Second
	}
	return time.Duration(c.TimeoutSeconds) * time.Second
}

// ServerConfig HTTP 服务配置
type ServerConfig struct {
	Host         string            `yaml:"host"` // 监听地址；空 = 所有网卡（兼容旧行为）
	Port         int               `yaml:"port"`
	StaticDir    string            `yaml:"static_dir"`
	Hidden       []string          `yaml:"hidden"`
	AllowSymlink bool              `yaml:"allow_symlink"`
	ProcessData  ProcessDataConfig `yaml:"process_data"`
	E2E          E2EConfig         `yaml:"e2e"` // 测试专用只读身份/初始化守卫配置，生产默认关闭
}

// E2EConfig 测试专用只读探针与初始化守卫配置。启用时必须绑定 loopback，
// 且所有身份/守卫字段必须显式提供，禁止回退默认值。
type E2EConfig struct {
	Enabled          bool   `yaml:"enabled"`
	RunID            string `yaml:"run_id"`
	InstanceNonce    string `yaml:"instance_nonce"`
	InitGuard        bool   `yaml:"init_guard"`
	ExpectedDBDev    int64  `yaml:"expected_db_dev"`
	ExpectedDBIno    int64  `yaml:"expected_db_ino"`
	ExpectedDBDirDev int64  `yaml:"expected_db_dir_dev"`
	ExpectedDBDirIno int64  `yaml:"expected_db_dir_ino"`
}

// Validate 校验 E2E 配置；enabled=false 时无约束。启用时 host 必须是 loopback。
func (c E2EConfig) Validate(host string) error {
	if !c.Enabled {
		return nil
	}
	if host != "127.0.0.1" && host != "::1" {
		return fmt.Errorf("e2e enabled requires loopback server.host, got %q", host)
	}
	if c.RunID == "" {
		return fmt.Errorf("e2e.run_id is required")
	}
	if len(c.InstanceNonce) != 64 {
		return fmt.Errorf("e2e.instance_nonce must be 64 hex chars")
	}
	if _, err := hex.DecodeString(c.InstanceNonce); err != nil {
		return fmt.Errorf("e2e.instance_nonce must be hex: %w", err)
	}
	if !c.InitGuard {
		return fmt.Errorf("e2e.init_guard must be true")
	}
	if c.ExpectedDBDev <= 0 || c.ExpectedDBIno <= 0 || c.ExpectedDBDirDev <= 0 || c.ExpectedDBDirIno <= 0 {
		return fmt.Errorf("e2e expected_db_dev/ino and expected_db_dir_dev/ino are required")
	}
	return nil
}

// ProcessDataConfig 过程数据保留策略：载荷子树里「每次运行一个目录」的
// /workbench/pipelines/<runId> 与 /runs/_pipeline/<runId> 按数量 + 时间双阈值清理。
// 启动清一次 + 每天 04:40 一次；jobs/sessions/skills 是任务级状态，不按运行次数裁。
type ProcessDataConfig struct {
	KeepRuns   int `yaml:"keep_runs"`    // 每个用户每个根保留最近 N 次运行目录；<=0 用默认 50
	MaxAgeDays int `yaml:"max_age_days"` // 超过 N 天的运行目录直接清；<=0 用默认 30
}

// processDataKeepDefault / processDataMaxAgeDefault 保留策略缺省值
const (
	processDataKeepDefault   = 50
	processDataMaxAgeDefault = 30
)

// Keep 保留的运行目录数
func (c ProcessDataConfig) Keep() int {
	if c.KeepRuns <= 0 {
		return processDataKeepDefault
	}
	return c.KeepRuns
}

// MaxAge 运行目录最大保留天数
func (c ProcessDataConfig) MaxAge() int {
	if c.MaxAgeDays <= 0 {
		return processDataMaxAgeDefault
	}
	return c.MaxAgeDays
}

// DBConfig 数据库配置
type DBConfig struct {
	Path string `yaml:"path"`
}

// AuthConfig 鉴权配置
type AuthConfig struct {
	TokenExpiryDays int `yaml:"token_expiry_days"`
	// AdminSetupToken 首次初始化引导码：系统无任何用户时，首个 set-password 请求
	// 必须携带匹配的 setupToken 才能成为超管，消除"部署到注册之间"的抢占窗口。
	// 留空 = 保持旧行为（先到先得，启动日志会告警）。建议经 ADMIN_SETUP_TOKEN 环境变量注入。
	AdminSetupToken string `yaml:"admin_setup_token"`
}

// LogConfig 日志配置
type LogConfig struct {
	Dir   string `yaml:"dir"`
	Level string `yaml:"level"` // debug | info | warn | error，默认 info
}

// AIConfig AI 配置：对话与向量模型两个独立子段——两者常指向不同服务
// （如聊天走 OpenAI 兼容网关、向量走自部署 Qwen3-Embedding）。
type AIConfig struct {
	Chat         ChatConfig         `yaml:"chat"`
	Embedding    EmbeddingConfig    `yaml:"embedding"`
	MCP          MCPConfig          `yaml:"mcp"`
	Code         CodeConfig         `yaml:"code"`
	PetReaction  PetReactionConfig  `yaml:"pet_reaction"`
	PetAttention PetAttentionConfig `yaml:"pet_attention"`
}

// CodeConfig run_code 工具配置：模型提交的脚本在 docker 容器里执行
// （无网络、只读根文件系统、只挂载用户根目录）。
// 关闭（默认）时该工具不注册——模型看不到这个能力，不是运行时报错。
type CodeConfig struct {
	// Enabled 开启沙箱执行。Env: AI_CODE_ENABLED=true
	Enabled bool `yaml:"enabled"`
	// Image 沙箱镜像（python3 + node 合一，见 scripts/sandbox/Dockerfile）
	Image string `yaml:"image"`
	// Network 允许容器联网；默认 false（--network none）
	Network bool `yaml:"network"`
	// TimeoutSeconds 单次执行超时，缺省 60；执行侧硬上限 600
	TimeoutSeconds int `yaml:"timeout_seconds"`
	// MemoryMB 内存上限（含 swap），缺省 512
	MemoryMB int `yaml:"memory_mb"`
	// CPUs CPU 核数上限，缺省 1
	CPUs float64 `yaml:"cpus"`
	// MaxOutputBytes stdout+stderr 合计上限，缺省 8KB；执行侧硬上限 12KB
	// （与 read_file 同理：工具结果总上限 16KB，留出 JSON 包装余量）
	MaxOutputBytes int `yaml:"max_output_bytes"`
}

// Ready 配置层面是否可用（开关 + 镜像名）；docker 与镜像的可用性由启动探测决定
func (c CodeConfig) Ready() bool {
	return c.Enabled && c.Image != ""
}

// MCPConfig 外部 MCP 服务（仅 HTTP 型无状态服务）。启动时拉取 tools/list
// 转成与内置工具同构的静态表，调用时每次独立 POST，不维护会话生命周期。
type MCPConfig struct {
	Servers []MCPServerConfig `yaml:"servers"`
}

// MCPServerConfig 单个 MCP 服务；工具以 mcp_<name>_<tool> 暴露给模型。
// Headers 的值支持 ${ENV_VAR} 展开（Load 阶段统一展开），凭据不落仓库。
type MCPServerConfig struct {
	Name    string            `yaml:"name"`
	URL     string            `yaml:"url"`
	Headers map[string]string `yaml:"headers"`
	// ReadOnly 该服务的工具全部无副作用（搜索/抓取等）：设为 true 后免逐次
	// 审批；服务端 tools/list 自带 readOnlyHint 的工具同样免审批。
	ReadOnly bool `yaml:"read_only"`
}

// ChatGateway 单个模型网关（OpenAI 兼容 /chat/completions 协议）
type ChatGateway struct {
	ID      string `yaml:"id"`
	Name    string `yaml:"name"`
	BaseURL string `yaml:"base_url"`
	APIKey  string `yaml:"api_key"` // 后端持有，不下发前端
	Model   string `yaml:"model"`
	// Tools/Thinking 可选覆盖全局设置
	Tools    *bool `yaml:"tools,omitempty"`
	Thinking *bool `yaml:"thinking,omitempty"`
}

// Enabled 该网关是否可用（key + base_url 均已配置）
func (g ChatGateway) Enabled() bool {
	return g.APIKey != "" && g.BaseURL != ""
}

// ChatConfig 聊天模型配置：多网关 + 默认网关
type ChatConfig struct {
	// Default 默认网关 id；空则取第一个可用网关
	Default  string        `yaml:"default"`
	Gateways []ChatGateway `yaml:"gateways"`
	// Tools 开启 AI 工具调用（Agent 模式）。Env: AI_TOOLS=true 开启
	Tools bool `yaml:"tools"`
	// Thinking 开启模型思考模式（chat_template_kwargs.thinking=true）。
	// 上游不支持时会被忽略。Env: AI_THINKING=true
	Thinking bool `yaml:"thinking"`
	// MemoryExtract 每轮对话结束后后台跑一次记忆抽取（自动写入/改写/删除记忆）。
	// nil = 开启；显式 false 关闭（每轮多一次模型调用，按预算取舍）。Env: AI_MEMORY_EXTRACT=false
	MemoryExtract *bool `yaml:"memory_extract,omitempty"`
}

// MemoryExtractEnabled 记忆自动抽取是否开启（未配置视为开启）
func (c ChatConfig) MemoryExtractEnabled() bool {
	return c.MemoryExtract == nil || *c.MemoryExtract
}

// Enabled 任一网关可用即视为开启
func (c ChatConfig) Enabled() bool {
	for _, g := range c.Gateways {
		if g.Enabled() {
			return true
		}
	}
	return false
}

// DefaultGateway 返回默认网关：Default 指定且可用优先，否则第一个可用。
func (c ChatConfig) DefaultGateway() (ChatGateway, bool) {
	if c.Default != "" {
		for _, g := range c.Gateways {
			if g.ID == c.Default && g.Enabled() {
				return g, true
			}
		}
	}
	for _, g := range c.Gateways {
		if g.Enabled() {
			return g, true
		}
	}
	if len(c.Gateways) > 0 {
		return c.Gateways[0], false
	}
	return ChatGateway{}, false
}

// Gateway 按 id 取网关；空 id 返回默认网关。
func (c ChatConfig) Gateway(id string) (ChatGateway, bool) {
	if id == "" {
		return c.DefaultGateway()
	}
	for _, g := range c.Gateways {
		if g.ID == id && g.Enabled() {
			return g, true
		}
	}
	return ChatGateway{}, false
}

// Enabled AI 对话功能是否可用（委托 Chat 子段）
func (a AIConfig) Enabled() bool {
	return a.Chat.Enabled()
}

// EmbeddingConfig 向量模型配置（OpenAI 兼容 /embeddings 协议）。
// base_url + model 均配置才启用 RAG；api_key 对本地部署（vLLM/Ollama）可留空。
type EmbeddingConfig struct {
	BaseURL string `yaml:"base_url"` // 如 http://localhost:8001/v1
	APIKey  string `yaml:"api_key"`  // 后端持有，不下发前端；本地部署可空
	Model   string `yaml:"model"`    // 如 Qwen3-Embedding-8B
	// Dim 向量维度：建 vec0 虚拟表时固定，改动后需全量重建索引。
	// Qwen3-Embedding 系列原生 4096 维、支持 Matryoshka 降维，默认 1024
	// （精度损失很小，存储与 KNN 扫描量降为 1/4）。Env: AI_EMBEDDING_DIM
	Dim int `yaml:"dim"`
	// MaxDistance 相关度阈值（vec0 L2 距离，向量已归一化）：命中距离超过它
	// 视为无关直接丢弃——KNN 没有"不相关"概念，问天气也会返回距离最近的
	// 5 个垃圾片段。归一化下 L2=0 同向、1 正交（无关）、2 反向；但中文
	// embedding 空间各向异性，无关文本实测距离普遍 <1.0，故默认收紧到 0.9
	// （≈余弦相似度 0.6）。依据 "rag: context injected" 日志的 distance
	// 观测实际分布后微调。Env: AI_EMBEDDING_MAX_DISTANCE
	MaxDistance float64 `yaml:"max_distance"`
	// JudgeModel LLM 相关性预判模型（可选，flash 级小模型如 deepseek-flash）：
	// 距离阈值过滤后仍有命中时，把问题+候选片段一次调用批量判相关性，
	// 拦住阈值拦不住的语义无关命中。复用本网关的 /chat/completions；
	// 留空 = 关闭（只用距离阈值）。判断失败/超时降级保留阈值结果。
	// Env: AI_EMBEDDING_JUDGE_MODEL
	JudgeModel string `yaml:"judge_model"`
	// DigestModel 文件级摘要生成模型（可选，flash 级小模型）：索引时为每个
	// 文件生成语义摘要卡（是什么/核心内容/关键点，~100 字），作为特殊块
	// （chunk_index=-1）与原文块一起向量化——宏观问题命中摘要卡（token 极省、
	// 无噪音），细节问题继续走原文块。文件内容变化时才重新生成（幂等）；
	// 生成失败降级只索引原文块。复用本网关。Env: AI_EMBEDDING_DIGEST_MODEL
	DigestModel string `yaml:"digest_model"`
}

// Enabled 向量功能（RAG）是否可用
func (e EmbeddingConfig) Enabled() bool {
	return e.BaseURL != "" && e.Model != ""
}

// DefaultConfig 返回默认配置
func DefaultConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Port:      8080,
			StaticDir: "./static",
			Hidden:    []string{".*", "*.zip", "*.tar", "*.gz", "*.tgz", "*.rar", "*.7z", "*.bz2", "*.xz"},
		},
		DB: DBConfig{
			Path: "./data/workbench.db",
		},
		Auth: AuthConfig{
			TokenExpiryDays: 30,
		},
		Routes: map[string]string{
			"/todo":      "/todo.html",
			"/index":     "__listdir__",
			"/todo.html": "Todo Board",
		},
		Logging: LogConfig{
			Dir:   "~/.local/state/workbench",
			Level: "info",
		},
		AI: AIConfig{
			Chat: ChatConfig{
				Gateways: []ChatGateway{{
					ID: "default", Name: "Default",
					BaseURL: "https://api.openai.com/v1",
					Model:   "gpt-4o-mini",
				}},
			},
			Embedding: EmbeddingConfig{
				Dim:         1024,
				MaxDistance: 0.9,
			},
			Code: CodeConfig{
				Image:          "cloaks/workbench-sandbox:latest",
				TimeoutSeconds: 60,
				MemoryMB:       512,
				CPUs:           1,
				MaxOutputBytes: 8 * 1024,
			},
			PetReaction: PetReactionConfig{
				MaxRounds:      2,
				TimeoutSeconds: 30,
			},
			PetAttention: PetAttentionConfig{
				EvaluateIntervalSeconds: 180,
				MinDwellSeconds:         30,
				WorkingTTLMinutes:       30,
				MaxRecentCount:          20,
				OrganizeIntervalSeconds: 600,
				MaxEvalsPerHourCap:      20,
			},
		},
		Schedule: ScheduleConfig{
			Timezone:    "Asia/Shanghai",
			TodoDueCron: "*/5 * * * *",
		},
		Notify: NotifyConfig{
			Email: EmailNotifyConfig{
				Host: "smtp.qq.com",
				Port: 587,
			},
		},
	}
}

// Load 从 YAML 文件加载配置，未设置的字段使用默认值
func Load(path string) (*Config, error) {
	cfg, _, err := LoadWithRaw(path)
	return cfg, err
}

// LoadWithRaw 与 Load 相同，但返回实际读取到的原始字节（文件不存在时为 nil），
// 供 guard 路径在同一份字节上校验并计算 configSha256。
func LoadWithRaw(path string) (*Config, []byte, error) {
	cfg := DefaultConfig()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil, nil
		}
		return nil, nil, err
	}

	fileCfg := &Config{}
	// 先把配置文本里的 ${VAR} 换成环境变量值（与 compose / Claude settings 同款写法），
	// 再解析 YAML：这样凭据只需要在 config.yaml 里声明引用，代码不内置任何环境变量名。
	if err := yaml.Unmarshal(expandEnvRefs(data), fileCfg); err != nil {
		return nil, nil, err
	}

	mergeConfig(cfg, fileCfg)
	return cfg, data, nil
}

// VerifyExplicitE2EFileUnchanged 在监听前确认配置文件未被替换：
// 重新读取并比对 SHA-256 与首次解析时的摘要一致。
func VerifyExplicitE2EFileUnchanged(path, expectedSHA256 string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return fmt.Errorf("stat e2e config: %w", err)
	}
	if !info.Mode().IsRegular() || info.Mode().Perm() != 0o600 {
		return fmt.Errorf("e2e config changed mode/type before listen")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read e2e config: %w", err)
	}
	sum := sha256.Sum256(raw)
	if hex.EncodeToString(sum[:]) != expectedSHA256 {
		return fmt.Errorf("e2e config content changed before listen")
	}
	return nil
}

// ValidateExplicitE2EFile 校验 E2E guard 路径的配置文件来源：必须显式存在、
// 规范绝对路径、非符号链接常规文件、权限 0600。必须与 LoadWithRaw 读到的同一份字节配合使用。
func ValidateExplicitE2EFile(path string, raw []byte) error {
	if raw == nil {
		return fmt.Errorf("e2e config file must exist explicitly")
	}
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return fmt.Errorf("e2e config path must be clean absolute path, got %q", path)
	}
	info, err := os.Lstat(path)
	if err != nil {
		return fmt.Errorf("stat e2e config: %w", err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("e2e config must be a regular file (no symlink)")
	}
	if info.Mode().Perm() != 0o600 {
		return fmt.Errorf("e2e config mode must be 0600, got %04o", info.Mode().Perm())
	}
	return nil
}

// mergeConfig 将 src 中的非零值合并到 dst
func mergeConfig(dst, src *Config) {
	if src.SiteURL != "" {
		dst.SiteURL = src.SiteURL
	}
	if src.Server.Host != "" {
		dst.Server.Host = src.Server.Host
	}
	if src.Server.Port != 0 {
		dst.Server.Port = src.Server.Port
	}
	if src.Server.StaticDir != "" {
		dst.Server.StaticDir = src.Server.StaticDir
	}
	if src.Server.Hidden != nil {
		dst.Server.Hidden = src.Server.Hidden
	}
	if src.Server.AllowSymlink {
		dst.Server.AllowSymlink = true
	}
	if src.Server.E2E != (E2EConfig{}) {
		dst.Server.E2E = src.Server.E2E
	}
	if src.DB.Path != "" {
		dst.DB.Path = src.DB.Path
	}
	if src.Auth.TokenExpiryDays != 0 {
		dst.Auth.TokenExpiryDays = src.Auth.TokenExpiryDays
	}
	if src.Auth.AdminSetupToken != "" {
		dst.Auth.AdminSetupToken = src.Auth.AdminSetupToken
	}
	if src.Logging.Dir != "" {
		dst.Logging.Dir = src.Logging.Dir
	}
	if src.Logging.Level != "" {
		dst.Logging.Level = src.Logging.Level
	}
	if src.AI.Chat.Gateways != nil {
		dst.AI.Chat.Gateways = src.AI.Chat.Gateways
	}
	if src.AI.Chat.Default != "" {
		dst.AI.Chat.Default = src.AI.Chat.Default
	}
	if src.AI.Chat.Tools {
		dst.AI.Chat.Tools = true
	}
	if src.AI.Chat.Thinking {
		dst.AI.Chat.Thinking = true
	}
	if src.AI.Chat.MemoryExtract != nil {
		dst.AI.Chat.MemoryExtract = src.AI.Chat.MemoryExtract
	}
	if src.AI.MCP.Servers != nil {
		dst.AI.MCP.Servers = src.AI.MCP.Servers
	}
	if src.AI.PetReaction.Enabled != nil {
		dst.AI.PetReaction.Enabled = src.AI.PetReaction.Enabled
	}
	if src.AI.PetReaction.WebSearch != nil {
		dst.AI.PetReaction.WebSearch = src.AI.PetReaction.WebSearch
	}
	if src.AI.PetReaction.Thinking != nil {
		dst.AI.PetReaction.Thinking = src.AI.PetReaction.Thinking
	}
	if src.AI.PetReaction.MaxRounds != 0 {
		dst.AI.PetReaction.MaxRounds = src.AI.PetReaction.MaxRounds
	}
	if src.AI.PetReaction.TimeoutSeconds != 0 {
		dst.AI.PetReaction.TimeoutSeconds = src.AI.PetReaction.TimeoutSeconds
	}
	if src.AI.PetAttention.Enabled != nil {
		dst.AI.PetAttention.Enabled = src.AI.PetAttention.Enabled
	}
	if src.AI.PetAttention.EvaluateIntervalSeconds != 0 {
		dst.AI.PetAttention.EvaluateIntervalSeconds = src.AI.PetAttention.EvaluateIntervalSeconds
	}
	if src.AI.PetAttention.MinDwellSeconds != 0 {
		dst.AI.PetAttention.MinDwellSeconds = src.AI.PetAttention.MinDwellSeconds
	}
	if src.AI.PetAttention.WorkingTTLMinutes != 0 {
		dst.AI.PetAttention.WorkingTTLMinutes = src.AI.PetAttention.WorkingTTLMinutes
	}
	if src.AI.PetAttention.MaxRecentCount != 0 {
		dst.AI.PetAttention.MaxRecentCount = src.AI.PetAttention.MaxRecentCount
	}
	if src.AI.PetAttention.OrganizeIntervalSeconds != 0 {
		dst.AI.PetAttention.OrganizeIntervalSeconds = src.AI.PetAttention.OrganizeIntervalSeconds
	}
	if src.AI.PetAttention.MaxEvalsPerHourCap != 0 {
		dst.AI.PetAttention.MaxEvalsPerHourCap = src.AI.PetAttention.MaxEvalsPerHourCap
	}
	if src.AI.Embedding.BaseURL != "" {
		dst.AI.Embedding.BaseURL = src.AI.Embedding.BaseURL
	}
	if src.AI.Embedding.APIKey != "" {
		dst.AI.Embedding.APIKey = src.AI.Embedding.APIKey
	}
	if src.AI.Embedding.Model != "" {
		dst.AI.Embedding.Model = src.AI.Embedding.Model
	}
	if src.AI.Embedding.Dim != 0 {
		dst.AI.Embedding.Dim = src.AI.Embedding.Dim
	}
	if src.AI.Embedding.MaxDistance != 0 {
		dst.AI.Embedding.MaxDistance = src.AI.Embedding.MaxDistance
	}
	if src.AI.Embedding.JudgeModel != "" {
		dst.AI.Embedding.JudgeModel = src.AI.Embedding.JudgeModel
	}
	if src.AI.Embedding.DigestModel != "" {
		dst.AI.Embedding.DigestModel = src.AI.Embedding.DigestModel
	}
	if src.AI.Code.Enabled {
		dst.AI.Code.Enabled = true
	}
	if src.AI.Code.Image != "" {
		dst.AI.Code.Image = src.AI.Code.Image
	}
	if src.AI.Code.Network {
		dst.AI.Code.Network = true
	}
	if src.AI.Code.TimeoutSeconds != 0 {
		dst.AI.Code.TimeoutSeconds = src.AI.Code.TimeoutSeconds
	}
	if src.AI.Code.MemoryMB != 0 {
		dst.AI.Code.MemoryMB = src.AI.Code.MemoryMB
	}
	if src.AI.Code.CPUs != 0 {
		dst.AI.Code.CPUs = src.AI.Code.CPUs
	}
	if src.AI.Code.MaxOutputBytes != 0 {
		dst.AI.Code.MaxOutputBytes = src.AI.Code.MaxOutputBytes
	}
	if src.Schedule.Enabled {
		dst.Schedule.Enabled = true
	}
	if src.Schedule.Timezone != "" {
		dst.Schedule.Timezone = src.Schedule.Timezone
	}
	if src.Schedule.TodoDueCron != "" {
		dst.Schedule.TodoDueCron = src.Schedule.TodoDueCron
	}
	if src.Notify.Email.Host != "" {
		dst.Notify.Email.Host = src.Notify.Email.Host
	}
	if src.Notify.Email.Port != 0 {
		dst.Notify.Email.Port = src.Notify.Email.Port
	}
	if src.Notify.Email.User != "" {
		dst.Notify.Email.User = src.Notify.Email.User
	}
	if src.Notify.Email.Password != "" {
		dst.Notify.Email.Password = src.Notify.Email.Password
	}
	if src.Notify.Email.From != "" {
		dst.Notify.Email.From = src.Notify.Email.From
	}
	if src.Notify.Email.FromName != "" {
		dst.Notify.Email.FromName = src.Notify.Email.FromName
	}
	if src.Notify.Email.Enabled {
		dst.Notify.Email.Enabled = true
	}
	// 建议开关全是指针：nil = 没配（保留缺省开），非 nil = 用户显式指定
	if advice := src.Notify.Email.AIAdvice; advice.Enabled != nil || advice.WebSearch != nil ||
		advice.Thinking != nil || advice.MaxRounds != 0 || advice.TimeoutSeconds != 0 {
		if advice.Enabled != nil {
			dst.Notify.Email.AIAdvice.Enabled = advice.Enabled
		}
		if advice.WebSearch != nil {
			dst.Notify.Email.AIAdvice.WebSearch = advice.WebSearch
		}
		if advice.Thinking != nil {
			dst.Notify.Email.AIAdvice.Thinking = advice.Thinking
		}
		if advice.MaxRounds != 0 {
			dst.Notify.Email.AIAdvice.MaxRounds = advice.MaxRounds
		}
		if advice.TimeoutSeconds != 0 {
			dst.Notify.Email.AIAdvice.TimeoutSeconds = advice.TimeoutSeconds
		}
	}
	if src.Routes != nil {
		dst.Routes = src.Routes
	}
	if src.ExecutionLog.Enabled != nil {
		dst.ExecutionLog.Enabled = src.ExecutionLog.Enabled
	}
	if src.WorkspaceArtifacts.Enabled != nil {
		dst.WorkspaceArtifacts.Enabled = src.WorkspaceArtifacts.Enabled
	}
	if src.Capabilities.FS != "" {
		dst.Capabilities.FS = src.Capabilities.FS
	}
	if src.Capabilities.LLM != "" {
		dst.Capabilities.LLM = src.Capabilities.LLM
	}
	if src.Capabilities.MCP != "" {
		dst.Capabilities.MCP = src.Capabilities.MCP
	}
	if src.Capabilities.Notify != "" {
		dst.Capabilities.Notify = src.Capabilities.Notify
	}
	if src.Capabilities.Store != "" {
		dst.Capabilities.Store = src.Capabilities.Store
	}
	if src.Capabilities.Web != "" {
		dst.Capabilities.Web = src.Capabilities.Web
	}
}

// 配置文本里的 ${VAR} / ${VAR:-默认值} 引用（docker compose 同款写法）。
// 展开发生在 YAML 解析之前，因此**所有配置项**（字符串、数字、布尔、路径、数组元素）
// 都支持；非字符串字段的占位符不要加引号（port: ${PORT:-8001} 会解析成整数）。
//
//	${VAR}               未设置时展开为空串
//	${VAR:-默认值}        未设置（或为空）时用默认值，默认值里还可以再写 ${...}
//
// 只识别 ${...}，裸 $ 与 $VAR 原样保留，避免误伤密码、正则或价格里的美元符号。
const maxEnvRefDepth = 8

func expandEnvRefs(data []byte) []byte {
	return expandEnvRefsDepth(data, 0)
}

func expandEnvRefsDepth(data []byte, depth int) []byte {
	if depth >= maxEnvRefDepth {
		return data
	}
	var out []byte
	for i := 0; i < len(data); {
		if data[i] == '$' && i+1 < len(data) && data[i+1] == '{' {
			if next, name, def, ok := parseEnvRef(data, i); ok {
				val := os.Getenv(name)
				if val == "" && def != nil {
					val = string(expandEnvRefsDepth(def, depth+1))
				}
				out = append(out, val...)
				i = next
				continue
			}
		}
		out = append(out, data[i])
		i++
	}
	return out
}

// parseEnvRef 从 s[start]（`$`）开始解析一个 ${...}，返回结束位置（`}` 之后）、
// 变量名与默认值（无默认值时为 nil）。语法不合法时 ok=false，原样保留。
func parseEnvRef(s []byte, start int) (next int, name string, def []byte, ok bool) {
	i := start + 2
	nameStart := i
	for i < len(s) && (s[i] == '_' || s[i] >= 'a' && s[i] <= 'z' || s[i] >= 'A' && s[i] <= 'Z' || i > nameStart && s[i] >= '0' && s[i] <= '9') {
		i++
	}
	if i == nameStart {
		return 0, "", nil, false
	}
	name = string(s[nameStart:i])
	if i+1 < len(s) && s[i] == ':' && s[i+1] == '-' {
		// 默认值：允许嵌套 ${...}，按大括号配对找到结尾
		depth := 1
		j := i + 2
		defStart := j
		for j < len(s) {
			if s[j] == '$' && j+1 < len(s) && s[j+1] == '{' {
				depth++
				j += 2
				continue
			}
			if s[j] == '}' {
				depth--
				if depth == 0 {
					return j + 1, name, s[defStart:j], true
				}
			}
			j++
		}
		return 0, "", nil, false
	}
	if i < len(s) && s[i] == '}' {
		return i + 1, name, nil, true
	}
	return 0, "", nil, false
}

// ResolvePath 展开路径中的 ~ 为 HOME 目录
func ResolvePath(p string) string {
	if strings.HasPrefix(p, "~/") {
		home, _ := os.UserHomeDir()
		p = filepath.Join(home, p[2:])
	}
	return p
}
