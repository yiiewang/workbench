# AI Builder（P3-2）详细设计 V1.1

## 首屏摘要（面向人）

- **一句话结论**：新增 `internal/builder`（仅依赖标准库与 `internal/business`，无新增第三方依赖）与 server 适配 `BuildBusinessDraft`：用户自然语言需求 → LLM 只输出 P3-1 `business.Definition` JSON → 经 `business.ParseDefinition` 严格解码（失败时带错误反馈有限修复）→ P3-1 `CreateDraft`/`SaveDraft` → `Validate` → `Simulate`；返回草案与模拟结果，**发布仍由用户单独调用 P3-1 `Publish`**。
- **当前状态**：详细设计 V1.1（`DEL-270` V1.1）；第 1 轮独立设计审查 `DEL-271` CONDITIONAL PASS（0 阻断）→ V1.1 已落实 N-01~N-06（及与 N-05 同处的 N-09 措辞）；**待用户设计批准；未改源码**。
- **关键要点**：
  1. 生成物只能是封闭词汇的声明式 JSON，复用 P3-1 唯一严格入口，不新增任何解析/执行通道；
  2. 无新表/迁移（E2E schema 保持 38）、无 HTTP/UI、无 `go.mod` 依赖；
  3. LLM 经 `capability.LLM`（`aiChatCompletionWith`）调用，可在测试中替换为 fake；
  4. 审计：草案落库后经既有 `db.AppendDomainEvent` 在 `domain_events` 追加 `business.builder_drafted`（与草案非同事务，失败仅 warn，见 §5.3）。
- **未决问题 / 风险**：工作流草案与反馈指标（范围 B）不在本切片；LLM 输出质量不确定，由修复轮次上限与严格校验兜底；N-07/N-08 留实施期落实（见 §9）。

> 文档类型：`DESIGN`
> Deliverable ID：`DEL-270`（V1.1）
> 变更记录：V1（2026-12-29）初版，依据 `DEC-20261229-020`（范围 A）。V1.1（2026-12-29，按 `DEL-271` 修订）：N-01 统一 Server 装配为仅 `builderEnabled bool`、按请求构造 Builder；N-02 改「零依赖」表述；N-03 `Name` 在调用 LLM 前校验；N-04 定义 ctx 取消与固定错误文案的衔接；N-05 定义 `BusinessDraftResult` 字段来源与各失败路径返回；N-06 审计 `attempts` 为整数次数、写入时机与事件矩阵例外；N-09 `Simulate` 以 `Valid` 为准。
> Stage：`2026-12-29_ai-builder` / Task ID：`TASK-001`
> 日期：2026-12-29
> 状态声明：**设计待用户批准；未改代码。**

---

## 1. 目标与非目标

### 1.1 目标

1. `internal/builder`（仅依赖标准库与 `internal/business`）：Prompt 构造、LLM 回复 JSON 提取、修复循环编排、结果 DTO 与错误哨兵；LLM 调用通过窄接口 `Generator` 注入。
2. `internal/server/builder_adapter.go`：`Server` 仅新增 `builderEnabled bool`（`newWithDeps` 装配，nil-safe）；`*builder.Builder` 在每次调用时按请求网关构造、不缓存；`Generator` 实现委托 `s.aiChatCompletionWith`（即 `capability.LLM.Round`）；`Server.BuildBusinessDraft(...)` 串联 P3-1 `business.Service`。
3. 测试、`CHANGELOG.md`、10.1 模板测试报告、§8 执行报告。

### 1.2 非目标

- 不生成工作流（`internal/workflow`）草案、不做执行反馈指标回流（范围 B，后续切片）；
- 不新增表/迁移/HTTP 路由/前端/`go.mod` 依赖；
- 不自动 `Validate` 以外的状态推进：**绝不调用 `Publish`**、不创建记录；
- 不执行任何 LLM 生成的代码/表达式/模板；不给 LLM 开放工具调用（payload 不带 `tools`）；
- 不改 `internal/business`、`internal/workflow`、`internal/pipeline`、`internal/profile`、`internal/pattern`、`internal/plugin`、`internal/agent`、`internal/capability`、`internal/core` 的既有接口与行为。

## 2. 现状证据

| 现状 | 证据 | P3-2 处理 |
|---|---|---|
| P3-1 唯一严格入口 `ParseDefinition`（限长 64KiB、`DisallowUnknownFields`、尾随拒绝、`ValidateDefinition`） | `internal/business/definition.go:87-97` | Builder 只把 LLM 文本交给它，不自建解析 |
| `business.Service.CreateDraft/SaveDraft/Validate/Simulate/GetDefinition` | `internal/business/service.go:64,100,150,169,291` | 依序调用，不调用 `Publish` |
| `business.Simulate` 对非法 sample 返回 `Valid=false` 且 `err==nil` | `internal/business/definition.go:429-481`、`service.go:169-178` | 调用方以 `SimulationResult.Valid` 为准（§5.2） |
| `Server.business` 已装配 | `internal/server/app.go:104`、`business_adapter.go:8-13` | Builder 适配复用 `s.business` |
| 非 UI LLM 调用统一入口 `aiChatCompletionWith(ctx, gw, payload)` → `capability.LLM.Round` | `internal/server/aijob_agent.go:30-85` | `Generator` 实现委托它；网关经 `s.cfg.AI.Chat.Gateway(id)` 解析 |
| 结构化 JSON 输出先例：桌宠 think 用 system+user、`temperature`、`_thinking:false`、`reasoning_effort:"none"` | `internal/server/aipet.go:211-222` | 同样关闭思考、低温度、限 `max_tokens` |
| `domain_events` append-only，`business.*` 事件已存在；`AppendDomainEvent` 独立事务 | P3-1 设计 §4.2、`internal/db/workflow_versioning.go:367-378` | 新增 `business.builder_drafted` 审计事件 |

## 3. 数据模型

无新表、无迁移；E2E schema 保持 38（Entries 76、UpFiles 38）。审计事件写既有 `domain_events`（§5.3）。

## 4. `internal/builder` 契约

```go
package builder

var (
    ErrDisabled     = errors.New("builder: disabled")
    ErrInvalidInput = errors.New("builder: invalid input")      // 空/超长需求；server 层另用于名称缺失、网关不可用
    ErrGenerate     = errors.New("builder: generation failed")  // LLM 调用错误（不含上游原文）
    ErrNoValidDraft = errors.New("builder: no valid draft")     // 修复轮次耗尽仍未通过 ParseDefinition
)

const (
    MaxPromptRunes = 4000 // 用户需求文本上限（rune）
    MaxAttempts    = 3    // 1 次生成 + 至多 2 次修复
    MaxReplyBytes  = business.MaxJSONBytes
)

// Generator 是唯一外部依赖：给定 system/user 消息返回模型文本。实现不得开放工具调用。
type Generator interface {
    Generate(ctx context.Context, system, user string) (string, error)
}

type Request struct {
    Requirement string // 自然语言需求
}

type Attempt struct {
    N     int
    Error string // ParseDefinition 错误摘要（≤512 字节）；成功为空。仅返回调用方，不落库
}

type Result struct {
    Definition business.Definition
    RawJSON    string    // 通过严格解码的 JSON（提取后原文，供 CreateDraft 再走一遍入口）
    Attempts   []Attempt
}

type Builder struct { gen Generator; enabled bool }
func New(gen Generator, enabled bool) *Builder         // enabled && gen != nil
func (b *Builder) Enabled() bool                        // nil-safe
func (b *Builder) Build(ctx context.Context, req Request) (Result, error)

// 纯函数（便于单测）
func SystemPrompt() string
func UserPrompt(requirement string) string
func RepairPrompt(requirement, previousReply, parseErr string) string
func ExtractJSON(reply string) (string, error) // 去 ```json 围栏与首尾空白；要求结果以 '{' 开头、'}' 结尾；超 MaxReplyBytes 返回 business.ErrInputTooLarge
```

### 4.1 `Build` 流程

1. `requireEnabled`；`Requirement` 去首尾空白后非空且 `utf8.RuneCountInString ≤ MaxPromptRunes`，否则 `ErrInvalidInput`。
2. 循环 `n=1..MaxAttempts`：
   - `n==1` 用 `UserPrompt`，否则用 `RepairPrompt(requirement, lastReply截断至 8KiB, lastErr)`；
   - `gen.Generate` 返回错误时（N-04）：**先检查 `ctx.Err()`，非 nil 则原样返回 `ctx.Err()`**（`context.Canceled`/`DeadlineExceeded`，调用方可 `errors.Is`）；否则返回 `fmt.Errorf("%w", ErrGenerate)`（不包装 Generator 原始错误，避免泄露上游片段）；两种情况均不重试、立即返回已累计的 `Result{Attempts}`；
   - `ExtractJSON` → `business.ParseDefinition`：成功 → 返回 `Result`；失败 → 记录 `Attempt{N, err摘要}` 继续。
3. 耗尽 → 返回 `Result{Attempts}` + `ErrNoValidDraft`。
- `Build` 纯编排、无持久化副作用；不记录需求原文到日志（仅长度与尝试次数）。

### 4.2 Prompt 约束（封闭词汇写入 system prompt）

- 只输出一个 JSON 对象，无 Markdown/解释；键仅限 `name/fields/rules/lifecycle`；
- 枚举明列：`Field.type ∈ {string,number,boolean,datetime,enum}`；`Rule.kind ∈ {required,range,enum,max_length}` 及 Rule↔Field 一致性规则；标识符正则 `^[a-z][a-z0-9_-]{0,63}$`；`lifecycle.initial ∈ states`、转换 `(from,action,to,guardField?,guardValue?)`；
- 明确禁止 `script/expr/code/template` 等任何其他键；附一个最小合法示例（与 `definition_test.go` 的 `validDefJSON` 同构）。
- **安全定位**：Prompt 只提升成功率，**不承担安全职责**；安全边界完全由 `ParseDefinition` 保证。用户需求视为不可信文本，以「需求：」分隔块嵌入 user 消息，不拼入 system。

## 5. Server 适配

### 5.1 装配

```go
// internal/server/builder_adapter.go
type llmGenerator struct { s *Server; gw config.ChatGateway }
func (g llmGenerator) Generate(ctx context.Context, system, user string) (string, error)
// payload: messages=[system,user], max_tokens=4096, temperature=0.2, _thinking=false, reasoning_effort="none"；不含 tools
// 调用 g.s.aiChatCompletionWith(ctx, g.gw, payload)，返回 msg.Content；错误只返回固定文案 errors.New("llm generate failed")（不透传上游片段）

func newBuilderEnabled(s *Server) bool // s != nil && s.business.Enabled() && s.cfg != nil
```

- `Server` 新增字段 `builderEnabled bool`（`newWithDeps` 中 `srv.builderEnabled = newBuilderEnabled(srv)`，位于 `srv.business` 装配之后）。**不新增 `*builder.Builder` 字段**：网关随请求变化，`BuildBusinessDraft` 每次以 `builder.New(llmGenerator{s, gw}, true)` 构造（构造零成本、无状态）。`&Server{}` 字面量 `builderEnabled=false` → `builder.ErrDisabled`。

### 5.2 入口

```go
type BusinessDraftRequest struct {
    Requirement  string
    Name         string // 新建时必填（trim 后非空，与 P3-1 CreateDraft 一致）；DefinitionID 非空时忽略
    Description  string // 新建时使用；DefinitionID 非空时忽略
    DefinitionID string // 可选：非空则对既有定义 SaveDraft 新版本
    Gateway      string // 可选：空走默认网关
    SampleJSON   string // 可选：传给 Simulate
}
type BusinessDraftResult struct {
    Definition business.BusinessDefinition // 落草案后的最新父定义元数据（见步骤 4）
    Version    business.BusinessVersion    // 最近一次成功操作返回的版本：Validate 成功为 validated，否则为 draft
    Simulation business.SimulationResult   // 仅 Simulate 成功时有值；以 Valid 字段判断是否通过
    Attempts   []builder.Attempt           // 任何路径都回填 Build 已累计的尝试
}
func (s *Server) BuildBusinessDraft(ctx context.Context, orgID, userID int64, req BusinessDraftRequest) (BusinessDraftResult, error)
```

流程（**步骤 1~2 的所有校验都在调用 LLM 之前完成**）：
1. `!s.builderEnabled` → `builder.ErrDisabled`；`s.cfg.AI.Chat.Gateway(req.Gateway)` 不可用 → `builder.ErrInvalidInput`；`DefinitionID == ""` 且 `strings.TrimSpace(req.Name) == ""` → `builder.ErrInvalidInput`（N-03）；
2. `DefinitionID != ""` 时先 `s.business.GetDefinition`（owner 隔离，不存在/跨 owner → `business.ErrNotFound`，**不调用 LLM**）；
3. `builder.New(llmGenerator{s,gw}, true).Build` → `Result`；
4. 落草案：
   - 新建：`def, ver, err := s.business.CreateDraft(ctx, orgID, userID, res.RawJSON, req.Name, req.Description)`，`Definition=def`；
   - 既有：`ver, err := s.business.SaveDraft(ctx, orgID, userID, req.DefinitionID, res.RawJSON)`，随后重新 `s.business.GetDefinition` 取最新元数据（`CurrentVersionID` 已指向新版本，`PublishedVersionID` 不变）作为 `Definition`（N-05）；
5. 追加审计事件（§5.3）；
6. `s.business.Validate(defID, ver.ID)`：成功则 `Version` 替换为返回的 validated 版本；
7. `s.business.Simulate(defID, ver.ID, req.SampleJSON)`：`err == nil` 即填 `Simulation`；**sample 非法不是错误**，而是 `Simulation.Valid=false` + `RecordErrors`，调用方以 `Valid` 为准（N-09）；返回结果。**不调用 `Publish`**。

失败路径返回约定（N-05）：

| 失败点 | 已落库 | 返回 |
|---|---|---|
| 步骤 1/2 | 无 | 零值 `BusinessDraftResult` + 对应错误；LLM 未调用 |
| 步骤 3 `Build` | 无 | `Attempts` 回填 + `ErrGenerate`/`ErrNoValidDraft`/`ctx.Err()` |
| 步骤 4 CreateDraft/SaveDraft | 无（P3-1 单事务） | `Attempts` + 错误 |
| 步骤 4 SaveDraft 后重取 `GetDefinition` 失败 | 草案已落库 | `Version`(draft) + `Attempts` + 错误，`Definition` 零值 |
| 步骤 6 Validate | 草案(draft) | `Definition` + `Version`(draft) + `Attempts` + 错误 |
| 步骤 7 Simulate 返回 error | 草案(validated) | `Definition` + `Version`(validated) + `Attempts` + 错误，`Simulation` 零值 |

- 步骤 4 之后失败不做补偿删除（P3-1 无删除接口，且草稿/validated 版本不影响记录解析——记录只认 `published_version_id`）；用户可重试 Validate/Simulate 或继续 SaveDraft 覆盖。

### 5.3 审计事件

- `domain_events` 追加 `business.builder_drafted`，SubjectType=`business_version`，SubjectID=versionID，Actor=`builder`，payload `{"definitionId":string,"attempts":int,"requirementRunes":int,"gateway":string}`；`attempts` 为 **`len(Result.Attempts)` 整数次数**（N-06），**不写 `Attempt.Error` 摘要**（可能回显模型输出或用户需求），亦不含需求原文与模型输出。
- 写入时机：**步骤 4 落草案成功后、Validate 之前**立即写入，确保即使后续 Validate/Simulate 失败草案也带来源标注；步骤 4 之前任何失败均不写。
- 写入路径：P3-1 `business.Store` 无独立 append 接口，且不得修改 `internal/business` 接口（§1.2）。因此在 server 层复用既有 `s.db.AppendDomainEvent(ctx, workflow.DomainEvent{...})`（`internal/db/workflow_versioning.go:367`，独立事务、`orID` 补 ID），`WorkflowID`/`ExecutionID` 置空；不新增 DB 方法。`s.db == nil` 时跳过。
- **与 P3-1 事件矩阵的关系（例外声明）**：P3-1 要求「状态变更与事件同事务」，该不变量仍由 `business.definition_created`/`business.draft_saved` 在 P3-1 Store 事务内满足；`builder_drafted` **不对应任何状态变更**，仅为来源标注，故作为同事务规则的显式例外，写失败只 `slog.Warn`（不含原文），不影响返回结果。

## 6. 文件边界

- 新增：`internal/builder/builder.go`、`internal/builder/prompt.go`、`internal/builder/builder_test.go`、`internal/builder/prompt_test.go`、`internal/server/builder_adapter.go`、`internal/server/builder_adapter_test.go`。
- 修改：`internal/server/app.go`（一行装配）、`internal/server/server.go`（新增 `builderEnabled bool` 字段）、`CHANGELOG.md`、本阶段治理文档。
- 不改：迁移/E2E 摘要、`internal/business` 及 §1.2 所列包、`go.mod`、前端。

## 7. 测试设计

断言统一使用 testify `require`/`assert`。

| ID | 场景与断言 |
|---|---|
| T1 | `ExtractJSON`：围栏/无围栏/前后空白提取；非对象、空串、超 `MaxReplyBytes` 拒绝 |
| T2 | Prompt 纯函数：system 含全部封闭枚举与禁止键说明；user 以分隔块嵌入需求；Repair 含截断后的上次回复与错误 |
| T3 | `Build`（fake Generator）：首轮成功；首轮非法（含 `script` 键/未知类型）→ 第 2 轮成功且 `Attempts` 记录错误；三轮皆败 → `ErrNoValidDraft` 且 `Attempts` 长度 3；Generator 错误 → `ErrGenerate`、只调用 1 次、错误文本不含 fake 原始错误；ctx 取消 → `errors.Is(err, context.Canceled)`；空/超长需求 `ErrInvalidInput` 且不调用 Generator；禁用/nil `ErrDisabled` |
| T4 | 安全回归：fake 返回含 `expr`/`code`/尾随数据/超大 JSON 的回复均不能产出 `Result`（证明安全边界在 `ParseDefinition`） |
| T5 | `BuildBusinessDraft`（真实 SQLite `business.Service` + fake LLM）：新建→`Version` validated + 模拟结果，`PublishedVersionID` 为空；新建且 `Name` 为空 → `ErrInvalidInput` 且 LLM 未调用；`DefinitionID` 路径 SaveDraft 生成新版本、返回 `Definition.CurrentVersionID==Version.ID` 且 `PublishedVersionID` 不变；跨 owner `DefinitionID` → `ErrNotFound` 且 LLM 未调用；非法 `SampleJSON` → `err==nil` 且 `Simulation.Valid=false`；`business.definition_published` 事件增量为 0；`builder_drafted` payload `attempts` 为整数且不含需求原文/`Attempt.Error` |
| T6 | 装配：`&Server{}` → `ErrDisabled`；`business` 禁用时 `builderEnabled=false`；无新路由（细节见 §9 N-07） |
| T7 | 相关包 `go test -tags sqlite_fts5`、`-race`（builder/server）、`go build`、`go vet`；E2E schema 仍 38 |

## 8. 风险与回滚

| 风险 | 影响 | 缓解 |
|---|---|---|
| Prompt 注入诱导输出脚本/额外键 | 任意代码执行 | 生成物只经 `ParseDefinition`（封闭枚举 + `DisallowUnknownFields`）；无执行通道；无工具调用 |
| LLM 反复输出非法 JSON | 体验差、计费 | `MaxAttempts=3`、Generator 错误不重试、`max_tokens` 上限 |
| 误发布 | 业务记录按错误定义校验 | 不调用 `Publish`；测试 T5 断言无发布事件 |
| 需求/输出含敏感信息落库 | 隐私 | 审计 payload 只存整数次数/长度/网关；日志不记原文 |
| 上游错误片段泄露 | 凭据泄露 | `Generate` 错误统一固定文案（同 `aipet.go` 做法）；`Build` 不包装原始错误 |

**回滚**：删除新增文件，撤销 `app.go`/`server.go` 两处改动；无迁移、无数据兼容负担（已产生的草案为普通 P3-1 draft 版本）。

## 9. 实施期落实项（来自 `DEL-271`，非阻断）

- **N-07**：T5 用 `newCapsTestRegistry` + `fakeLLMProvider`（`internal/server/capability_providers_test.go:48,286,304`）构造新 Registry 后整体替换 `srv.caps`（不对已注册 Registry 重复 `Register`，避免 `ErrDuplicateProvider`），并在测试 `cfg` 中配置一个可用网关；`PublishedVersionID` 夹具先经 P3-1 `Publish` 建立，再断言 Builder 调用前后 `business.definition_published` 计数增量为 0。T6 路由断言用 `srv.App()` 后 `GetRoutesReadOnly()`，断言不存在含 `builder` 的路径（不建全量快照基线）。
- **N-08**：`llmGenerator` 遇 `finish=="length"` 返回固定错误（参照 `aipet.go:236`）；`DefinitionID` 路径是否把既有 `DefinitionJSON` 注入 Prompt 作为上下文，实施时默认**不注入**（保持本切片最小），如需注入另行变更设计。
