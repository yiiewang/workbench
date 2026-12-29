# Workspace Profile 与渐进式固化（P2-2）详细设计 V5

## 首屏摘要（面向人）

- **一句话结论**：新增 `workspace_profiles`（迁移 `000036`）与 `internal/profile`、`internal/pattern`；Profile 收敛模型/工具/MCP/权限偏好，切换只影响新执行并写 `domain_events`；模式识别仅用同 org/user 经注册表校验的只读工具序列，生成声明式工作流草案，经校验/模拟/用户显式确认后由用户另行通过 P2-1 发布。
- **当前状态**：详细设计 V5（`DEL-225` V5），第 1~4 轮 `DEL-226`~`DEL-229` FAIL → V5 已关闭 B-06 与残留；**待第 5 轮复审；未改源码**。
- **关键要点**：不自动生成任意代码、不自动发布；不新增 HTTP/前端；E2E schema 36（Entries 72、UpFiles 36）；Profile 切换在新 chat 未指定网关时生效，job 授权仍以任务级 `AllowWrite` 为权威。
- **未决问题 / 风险**：模式识别误报由阈值、脱敏与用户确认门禁控制；Profile 对工具/MCP 的运行时强制收敛留待后续切片。

> 文档类型：`DESIGN`
> Deliverable ID：`DEL-225`（V5）
> 变更记录：V1（2026-12-29）初版；V2（2026-12-29，按 `DEL-226` 修订）：StepSignal 映射真实 `tool.call`/`step.started`/`step.finished`，仅接受 `tool/<name>` 且经工具注册表存在性+严格正则+长度白名单校验；BuildDraft 省略 `needs`（nil 顺序依赖）并定义归一化与 Definition DTO；P2-2 仅固化只读工具模式（写/未知/黑名单工具在信号阶段剔除，不创建草案/无孤儿 draft）；补齐 N 项类型/签名/DB 列表/handler 接入时机/测试。V3（2026-12-29，按 `DEL-227` B-05 修订）：workflow 步骤信号只取 `step.started`（忽略 `step.finished`/`step.skipped`），保证每步一信号、避免重复步骤/Key 失真；补齐 DTO 与签名、Activate 边界与 handler 插入点。V4（2026-12-29，按 `DEL-228` B-06 修订）：`PatternConfirmResult`/`PatternSuggestion` 移出零依赖 `internal/pattern`，在 server 适配层使用 P2-1 真实 `workflow.Workflow`/`Version`/`Simulation`；`internal/pattern` 契约补齐 `Service` 完整签名、`ErrPatternNotFound`/`ErrNoPattern` 与 `ExcludedWriteSteps` 承载；清理 §1.1 旧签名与 §5.1 Kind 注释。V5（2026-12-29，按 `DEL-229` B-06 残留修订）：server 适配层显式定义 `PatternSuggestion`/`PatternConfirmResult`（真实 `workflow.Workflow`/`Version`/`Simulation`）、`Signature` 增 `ExcludedWriteSteps` 字段、§1.1 签名与 §5.1 一致、补齐 `ListExecutionEvents` 返回签名与 handler 提前取 owner 的等价插入点，移除重复 `Service` 包装。
> Stage：`2026-12-29_workspace-profile-patterns` / Task ID：`TASK-001`
> 日期：2026-12-29
> 状态声明：**设计待审查；未改代码。**

---

## 1. 目标与非目标

### 1.1 目标

1. 迁移 `000036_workspace_profiles.up/down.sql` + E2E schema 摘要重算至 36（Entries 72、UpFiles 36）。
2. `internal/profile`（零内部依赖）：`Profile` DTO、`Store` 与 `Service`（`Create`/`Update`/`Activate`/`Get`/`List`/`Active`），单 org/user 至多一个 `active=1`，切换写 `domain_events`（`profile.created`/`profile.updated`/`profile.activated`）。
3. `internal/pattern`（零内部依赖）：纯函数 `ExtractSignature(execID string, orgID, userID int64, occurredAt string, signals []StepSignal, excludedWrite int) (Signature, error)`、`Cluster(sigs []Signature, minCount int, maxAgeDays int, now time.Time) []Pattern`、`BuildDraft(p Pattern, name string) (Definition, error)`；仅处理工具名/步骤类型/结构特征，不保留正文、路径、邮件地址、URL 或参数值。
4. `internal/server` 适配：
   - `Server.profiles *profile.Service`；`newWithDeps` 装配；`handleAIChat` 在 `req.Gateway == ""` 且存在 active profile 时用其 `DefaultGateway`（需通过 `s.cfg.AI.Chat.Gateway(id)` 校验可用，否则回退默认网关并 warn，不改变显式指定网关行为）；
   - `Server.patterns` 只读诊断入口 `SuggestPatterns(ctx, orgID, userID) ([]PatternSuggestion, error)`：读取该 org/user 已完成 `execution_events`（`db.ListExecutionEvents`），聚类后给出候选；**仅返回建议，不自动调用 P2-1 CreateDraft/Publish**；
   - `ConfirmPattern(ctx, orgID, userID, key, name string) (server.PatternConfirmResult, error)`（含 P2-1 `workflow.Workflow`/`Version`/`Simulation`，绝不 Publish）：用户显式确认后调用 P2-1 `CreateDraft`→`Validate`→`Simulate`，返回 draft 与模拟结果，发布仍需用户显式调用 P2-1 `Publish`（或明确确认动作内显式调用 Publish；本切片选择**确认即创建 draft+校验+模拟，发布仍由用户单独确认**，避免误发布）。
5. 测试与 `CHANGELOG.md`、10.1 模板测试报告、skill §8 执行报告。

### 1.2 非目标

- 不新增 HTTP 路由/前端页面/插件/`go.mod` 依赖；
- 不自动发布工作流、不生成任意 Go 代码；
- 不以 Profile 静默覆盖任务级 `AllowWrite`、工具审批或 MCP 配置（Profile 的 `AllowedTools`/`MCPServers` 仅作为声明与后续消费配置，P2-2 不接入 `toolCatalog`/`expandToolAliases`）；
- 不改 `internal/pipeline`、`internal/workflow`、`internal/agent`、`internal/capability` 的既有接口与行为。

## 2. 现状证据

| 现状 | 证据 | P2-2 处理 |
|---|---|---|
| `ai_chat` 请求可选 `gateway`，空串走 `ChatConfig.Gateway("")→DefaultGateway()` | `internal/config/config.go:366-376`、`internal/server/aichat.go:63-68` | active profile 且 `req.Gateway==""` 时用 `profile.DefaultGateway` 经 `Gateway(id)` 校验后作为候选；无 profile 行为零变化 |
| `executions` + `execution_events` append-only，`tool.call` 事件含 `id/name/arguments` | `internal/events/events.go:25-40`、`internal/server/aichat.go:511-525`、`internal/db/execution_events.go` | 新增只读 `db.ListExecutionEvents` 按 org/user/execution 过滤，供 `internal/pattern` 提取结构信号 |
| P2-1 `workflow.Service` 提供 `CreateDraft`/`Validate`/`Simulate`/`Publish` 与不可变版本 | `BASELINE-WORKFLOW-VERSIONING-V1`、`internal/workflow/service.go` | 用户确认后生成声明式 `Definition` 草案并走 `CreateDraft`→`Validate`→`Simulate`，不自动 `Publish` |
| `domain_events` 已存在，append-only，按 `workflow_id`/`type` 索引 | `000035_domain_events` | 追加 `profile.*` 事件（SubjectType=`workspace_profile`），同事务写入 |

## 3. 数据模型（`000036_workspace_profiles`）

```sql
CREATE TABLE workspace_profiles (
    id              TEXT PRIMARY KEY,
    org_id          INTEGER NOT NULL,
    user_id         INTEGER NOT NULL,
    name            TEXT NOT NULL,
    description     TEXT NOT NULL DEFAULT '',
    default_gateway TEXT NOT NULL DEFAULT '',
    tool_names_json TEXT NOT NULL DEFAULT '[]',
    mcp_servers_json TEXT NOT NULL DEFAULT '[]',
    allow_write_json TEXT NOT NULL DEFAULT '[]',
    active          INTEGER NOT NULL DEFAULT 0,
    created_by      INTEGER NOT NULL DEFAULT 0,
    created_at      TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at      TEXT NOT NULL DEFAULT (datetime('now')),
    UNIQUE (org_id, user_id, name)
);
CREATE UNIQUE INDEX idx_workspace_profiles_active ON workspace_profiles(org_id, user_id) WHERE active = 1;
CREATE INDEX idx_workspace_profiles_owner ON workspace_profiles(org_id, user_id, updated_at DESC);
```

- `down`：`DROP TABLE workspace_profiles;`；无 `BEGIN/COMMIT`/`IF NOT EXISTS`。
- `active` 唯一性由 SQLite 部分唯一索引保证（同事务先清旧 active 再置新 active）；`tool_names_json`/`mcp_servers_json`/`allow_write_json` 为字符串 JSON 数组，解析失败返回 `ErrInvalidProfile`。
- E2E schema：version 36、Entries 72、UpFiles 36，常量与清单/基线测试同提交重算。

## 4. `internal/profile` 契约

```go
package profile

var (
    ErrDisabled   = errors.New("profile: disabled")
    ErrNotFound   = errors.New("profile: not found")
    ErrInvalidProfile = errors.New("profile: invalid profile")
    ErrNameExists = errors.New("profile: name already exists")
)

type Profile struct {
    ID, Name, Description, DefaultGateway string
    OrgID, UserID, CreatedBy int64
    ToolNames, MCPServers, AllowWrite []string
    Active bool
    CreatedAt, UpdatedAt string
}

type Store interface {
    Create(ctx context.Context, p Profile, evt DomainEvent) (Profile, error)
    Update(ctx context.Context, orgID, userID int64, id string, p Profile, evt DomainEvent) (Profile, error)
    Activate(ctx context.Context, orgID, userID int64, id string, evt DomainEvent) (Profile, error)
    Get(ctx context.Context, orgID, userID int64, id string) (Profile, error)
    Active(ctx context.Context, orgID, userID int64) (Profile, error)
    List(ctx context.Context, orgID, userID int64, limit int) ([]Profile, error)
}

type Service struct { store Store; enabled bool }
func NewService(store Store, enabled bool) *Service
func (s *Service) Enabled() bool
func (s *Service) Create / Update / Activate / Get / Active / List ...
```

- **`profile.DomainEvent` DTO（零内部依赖）**：`{ID, OrgID, UserID, WorkflowID, ExecutionID, Type, SubjectType, SubjectID, PayloadJSON, Actor, CausationID, OccurredAt}`；与 `domain_events` 表列一一对应；`Activate` 先校验目标存在且属于该 org/user（否则 `ErrNotFound`），同事务清旧 active 再置新 active，唯一部分索引兜底；`profile.*` 事件与状态变更**同事务**写 `domain_events`：`profile.created`、`profile.updated`、`profile.activated`（`subject_type="workspace_profile"`，`subject_id=profile.ID`，`payload_json` 含 `name`/`defaultGateway`/`active`，`actor="user"`）。
- `Update` 仅改描述/网关/清单，不直接切 active；`Activate` 事务内 `UPDATE ... SET active=0 WHERE org_id=? AND user_id=?` 再置目标 `active=1`，唯一部分索引兜底；无 active 时 `Active` 返回 `ErrNotFound`。

## 5. `internal/pattern` 与渐进式固化

### 5.1 信号提取与脱敏（纯函数 + server 注册表门禁）

```go
package pattern

type StepSignal struct {
    Kind string // 仅 "tool.call" | "step.started"（step.finished/step.skipped 与 assistant.message 忽略）
    Name string // 归一化后的 "tool/<name>"；仅只读工具
}

type Signature struct {
    ExecutionID string
    OrgID, UserID int64
    OccurredAt string
    Steps []string // 规范化只读 "tool/<name>" 序列，不含参数/正文/路径/URL
    ExcludedWriteSteps int // 被剔除的写/未知/黑名单步骤计数（由 ExtractSignature 入参 excludedWrite 写入）
}

type Pattern struct {
    Key          string   // "<orgID>|<userID>|sha256(JSON(Steps))" 复合键（含租户隔离）
    Steps        []string
    Count        int      // 不同 execution 数（同 execution 去重）
    LastSeenAt   string
    ExecutionIDs []string
    ExcludedWriteSteps int // 被剔除的写/未知/黑名单步骤计数（不含名称；由 ExtractSignature 入参 excludedWrite 写入）
}

var (
    ErrPatternNotFound = errors.New("pattern: not found")
    ErrNoPattern       = errors.New("pattern: no eligible read-only steps")
)

type Definition struct {
    Name       string   `json:"name,omitempty"`
    AllowWrite []string `json:"allowWrite,omitempty"`
    Steps      []Step   `json:"steps"`
}
type Step struct {
    ID   string         `json:"id"`
    Uses string         `json:"uses"`
    With map[string]any `json:"with,omitempty"`
}

func ExtractSignature(execID string, orgID, userID int64, occurredAt string, signals []StepSignal, excludedWrite int) (Signature, error)
func Cluster(sigs []Signature, minCount int, maxAgeDays int, now time.Time) []Pattern
func BuildDraft(p Pattern, name string) (Definition, error)
```

- **真实事件映射（B-01/B-05）**：`server/pattern_adapter.go` 读取 `db.ListExecutionEvents` 返回的 `[]events.Event`，按 `Kind` 严格过滤：
  - `events.KindToolCall`（`tool.call`）：`payload["name"]` 裸工具名（如 `list_tasks`）→ 归一为 `tool/<name>`（chat 工具轮）；
  - `events.KindStepStarted`（`step.started`）：`payload["uses"]`（如 `tool/list_tasks`）→ 仅接受 `tool/<name>`（workflow 步骤）；**`step.finished`/`step.skipped` 忽略**——真实 pipeline 每步先发 `step.started` 再发 `step.finished`（`execution_shadow.go:150-205`、`pipeline.go:382-387`），只取 started 保证一步一信号，避免 Signature.Steps 重复与 Key/草案失真；
  - `api/...`、`llm` 与其它 kind（含 `assistant.message`、`tool.result`、`approval.*`）**直接跳过，不解析、不记录 payload**（N-10）。
- **脱敏不变量（B-04）**：两步门禁，任一不过即剔除该信号（不计入 Signature）：
  1. 名称严格正则 `^[a-z][a-z0-9_-]{0,63}$`（ASCII 小写字母/数字/`_`/`-`，长度 ≤64；禁止 `/`、`.`、`:`、空白、URL、路径、邮箱），`tool.call` 裸名与 `step.*` 去 `tool/` 前缀后的名字均适用；
  2. **工具注册表存在性校验**：`tool := s.aiToolByName(name)` 必须存在；`tool.Access != toolAccessInference`；`!tool.NeedApproval`（只看只读工具）；`!scheduledJobBlacklist["tool/"+name]`。写工具、未知/模型幻造工具、黑名单工具不计入 Signature，其计数累加至 `ExcludedWriteSteps`（仅数量，不泄露名称）。
- **聚类**：按 `(orgID,userID,Key)` 分组，同一 `ExecutionID` 去重，`Count` 为不同 execution 数；`minCount` 默认 3、`maxAgeDays` 默认 30（仅同 org/user 样本，不跨租户）；`Key = sha256(JSON(Steps))` 稳定序列化；按 `LastSeenAt` 降序输出；`Pattern.Steps` 仅含已通过门禁的只读 `"tool/<name>"`。
- **草案生成（B-02）**：`BuildDraft` 生成 `Steps` 为 `{"id":"s<i>","uses":"tool/<name>"}`（**省略 `needs` 字段，反序列化为 nil，按 `pipeline.go:22,225-237` 表示依赖前一步的顺序执行**；绝不写 `needs: []`）；`AllowWrite` 留空（草案仅含只读工具，无需写授权），`Name` 必填；输出为声明式 `pattern.Definition`（与 `pipeline.Definition` 同构），绝不生成任意代码。

### 5.2 server 适配与用户确认门禁

- **server 适配层 DTO（使用 P2-1 真实类型；零依赖 `internal/pattern` 不引用它们）**：
  ```go
  type PatternSuggestion struct { Key, LastSeenAt string; Steps, ExecutionIDs []string; Count, ExcludedWriteSteps int }
  type PatternConfirmResult struct {
      Workflow workflow.Workflow
      Version  workflow.Version
      Simulate workflow.Simulation
  }
  ```
- `db.ListRecentDoneExecutions(ctx, orgID, userID, limit int) ([]ExecInfo, error)`（`ExecInfo{ID, Status, StartedAt, FinishedAt}`）：按 `org_id,user_id,status='done'` 倒序取最近 100 条；`db.ListExecutionEvents(ctx, orgID, userID, executionID) ([]events.Event, error)`：JOIN `executions` 校验 owner+done，按 `seq` 升序返回（`db` 可 import `internal/events`，不反向依赖）。
- `s.profiles == nil` / `s.workflows == nil` / `s.patterns == nil`（仅用于标记是否启用诊断服务）时统一返回 `workflow.ErrDisabled`，不静默忽略；`internal/pattern` 无 `Service` 类型，仅提供纯函数与 `ErrPatternNotFound`/`ErrNoPattern`。
- `Server.SuggestPatterns(ctx, orgID, userID) ([]PatternSuggestion, error)`：组合上述只读查询 → 事件映射（§5.1 门禁）→ `ExtractSignature` → `Cluster` → 返回 `[]PatternSuggestion{Key, Steps, Count, LastSeenAt, ExecutionIDs, ExcludedWriteSteps}`；**纯只读，不写任何表/事件**。
- `Server.ConfirmPattern(ctx, orgID, userID, key, name string) (PatternConfirmResult, error)`：
  1. 重新 `SuggestPatterns` 按 `Key` 查找（不信任调用方传入 Steps，防绕过脱敏；找不到返回 `pattern.ErrPatternNotFound`）；若 `len(Steps)==0` 返回 `pattern.ErrNoPattern`；
  2. `BuildDraft` 生成声明式 Definition；先做纯 `pipeline.Definition.Validate()` 与工具注册表二次校验（**校验在 `CreateDraft` 之前**，失败不创建草案，杜绝孤儿 draft，N-09）；
  3. 调用 `s.workflows.CreateDraft` → `Validate` → `Simulate`；返回 `PatternConfirmResult{Workflow, Version, Simulate}`；**绝不调用 `Publish`**，用户确认模拟后再经 P2-1 `Publish`。
- `s.profiles == nil`/`s.workflows == nil`/`s.patterns == nil` 时返回对应 `ErrDisabled`，不静默忽略；`Server.patterns *pattern.Service`（N-08）。
- `handleAIChat` 最小接入：将 `orgID, userID := currentOrgID(ctx), currentUserID(ctx)` 从现 `aichat.go:75` **提前到网关解析（`:63`）之前**（原 `:75` 改为复用，避免重复声明且保持无效网关不创建 `ai_runs` 的语义），在 `gw, ok := s.cfg.AI.Chat.Gateway(req.Gateway)` 之前执行：若 `req.Gateway == ""` 且 `s.profiles != nil && s.profiles.Enabled()`，调用 `s.profiles.Active(ctx.Request().Context(), orgID, userID)`；无 active 或 DB 错误仅 `slog.Warn`（不阻断对话）并保留空串；仅当 `p.DefaultGateway != ""` 且 `s.cfg.AI.Chat.Gateway(p.DefaultGateway)` 可用时设置 `req.Gateway = p.DefaultGateway`；显式 `req.Gateway != ""` 时零改动。

## 6. E2E Schema 与文件边界

- 同提交更新 `e2e_schema_digest.go`（Entries 72、UpFiles 36，重算 Bytes/SHA/Manifest/Confusable）、`e2e_bootstrap.go`（FinalVersion 36、名称清单、注释）、`migration_baseline_test.go`（`workspace_profiles` 与关键列）。
- 新增：`internal/db/migrations/000036_workspace_profiles.{up,down}.sql`、`internal/db/workspace_profiles.go` + `_test.go`、`internal/db/execution_events_read.go` + `_test.go`、`internal/profile/{profile.go,service.go,service_test.go}`、`internal/pattern/{pattern.go,pattern_test.go}`、`internal/server/{profile_adapter.go,pattern_adapter.go}` 与同名测试。
- 修改：`internal/server/{aichat.go,app.go,server.go}`、`internal/db/{e2e_schema_digest.go,e2e_bootstrap.go,migration_baseline_test.go}`、`CHANGELOG.md`、治理文档。
- 不改：`internal/pipeline/**`、`internal/workflow/**`、`internal/agent/**`、`internal/capability/**`、`internal/events/**`、`go.mod`、前端、HTTP 路由。

## 7. 测试设计

| ID | 场景与断言 |
|---|---|
| T1 | 迁移 000036 + E2E schema 36（Entries 72、UpFiles 36、FinalVersion 36）与基线/E2E 必跑 |
| T2 | Profile Store/Service：创建/更新/激活（唯一 active）、同事务 `domain_events`、owner 隔离、非法 JSON/重名/无 active 错误 |
| T3 | `internal/pattern`：URL/绝对路径/邮箱/超长/非法名拒绝、注册表与只读过滤、真实 `tool.call` 与 `step.started` 信号（给 `step.started`+`step.finished` 夹具断言每步仅一信号）、聚类去重与阈值/窗口、BuildDraft 省略 `needs`（nil 顺序）且 `pipeline.Definition.Validate()` 与 `Layers()` 逐层单步 |
| T4 | `SuggestPatterns`/`ConfirmPattern`：真实 SQLite `tool.call`+`step.started`/`step.finished` 事件（一步一信号）→ 建议 → 按 Key 确认创建 draft+校验+模拟；写/未知/黑名单工具被剔除且不创建草案；伪造 key 返回 `ErrPatternNotFound`；不自动 Publish；disabled 错误 |
| T5 | Profile 最小接入：active profile 的 `DefaultGateway` 在 `req.Gateway==""` 且网关可用时生效；显式网关/无 profile/不可用网关/DB 错误回退零回归 |
| T6 | 全量相关 `go test -tags sqlite_fts5`、`-race`、build、vet、启动烟测（schema 36）+ 10.1 模板测试报告 + §8 执行报告 |

## 8. 风险与回滚

| 风险 | 影响 | 缓解 |
|---|---|---|
| 模式识别误报 | 多余草案 | 阈值≥3、同 org/user、30 天窗口、脱敏、用户显式确认、不自动发布 |
| Profile 影响既有 chat 行为 | 网关选择回归 | 仅在 `req.Gateway==""` + active profile + 网关可用时生效，其余保持原逻辑 |
| 迁移改变摘要 | E2E 失败 | §6 同提交重算并全量验证 |
| 权限过宽 | 误授权写工具 | 草案 `AllowWrite` 留空；Profile 清单不静默参与授权 |

**回滚**：撤销新增文件与 `aichat.go` 接入分支、迁移 `000036.down.sql`，恢复 E2E 摘要至 35；无历史数据兼容负担。

## 9. 待确认

无（设计审查先进行，实施另授权）。
