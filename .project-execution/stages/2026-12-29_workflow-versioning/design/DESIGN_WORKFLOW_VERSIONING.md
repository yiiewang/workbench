# 工作流版本化底座（P2-1）详细设计 V3

## 首屏摘要（面向人）

- **一句话结论**：新增 `workflow_definitions` / `workflow_versions` / `domain_events`（迁移 `000034`/`000035`）与 `internal/workflow` 服务，支持 draft→validate→simulate→publish→rollback；已发布版本定义不可变，回滚只切 `current_version_id` 并追加业务事件；`jobs.target_json` 兼容旧内联定义并可选引用已发布版本。
- **当前状态**：详细设计 V3（`DEL-211` V3），第 1 轮 `DEL-212` FAIL → V2 → 第 2 轮 `DEL-213` FAIL（B-01 残留、B-03 残留、B-05）→ V3 已关闭；**待第 3 轮复审；未改源码**。
- **关键要点**：
  1. 只新增 3 张表 + `internal/workflow` + `internal/db/workflow_versioning.go` + server 适配与 job 解析分支；不改旧表、不新增 HTTP/前端/依赖；
  2. `Simulate` 为静态校验/告警（复用 `validateAIJobDefinition`、`definitionWarnings`），不执行工具/LLM、不写 `jobs`/`execution_events`；
  3. `domain_events` 为 append-only 业务事实，P2-1 仅记录工作流生命周期事件，供 P2-2 模式识别消费；
  4. E2E schema 摘要同步重算至 version 35（Entries 70、UpFiles 35）。
- **未决问题 / 风险**：HTTP/UI 与 P2-2 Profile/模式识别、P2-3 插件不在本切片；迁移改变 schema 摘要必须同提交更新。

> 文档类型：`DESIGN`
> Deliverable ID：`DEL-211`（V3）
> 变更记录：V1（2026-12-29）初版；V2（2026-12-29，按 `DEL-212` 修订）：E2E Entries 改为 70；显式修改 `aiJobTarget.validate`/`buildAIJobDefinition` 守卫与冲突规则；固定 definition/version 状态机与 `current_version_id` 不变量；Store 改为原子版本+事件方法并补完整生命周期事件矩阵；DTO 与 `pipeline.Definition` 同 JSON tag、canonical JSON/checksum 校验闭环；补 N 项签名/依赖/测试说明。V3（2026-12-29，按 `DEL-213` 修订）：统一首屏 Entries=70；为 Validate/MarkValidated 增加 `draft→validated` 源状态限制和显式状态迁移表（`ErrVersionImmutable`/`ErrInvalidTransition` 触发点）；`Step.Needs` tag 改为 `json:"needs"`（无 omitempty，保护显式 `[]` 并行语义）。
> Stage：`2026-12-29_workflow-versioning` / Task ID：`TASK-001`
> 日期：2026-12-29
> 状态声明：**设计待审查；未改代码。**

---

## 1. 目标与非目标

### 1.1 目标

1. 新增迁移 `000034_workflow_versioning.up/down.sql`（`workflow_definitions`、`workflow_versions`）与 `000035_domain_events.up/down.sql`（`domain_events`）。
2. 新增 `internal/workflow`（零内部依赖）：`Definition`/`Workflow`/`Version`/`DomainEvent` DTO、`Store` 接口、`Service`（`CreateDraft`/`SaveDraft`/`Validate`/`Simulate`/`Publish`/`Rollback`/`Get`/`List`/`GetVersion`）与错误哨兵。
3. `internal/db/workflow_versioning.go`：`*db.DB` 实现 `workflow.Store`（事务内版本号分配、checksum、不可变约束、生命周期 `domain_events` 写入）。
4. `internal/server` 适配：`Server.workflows *workflow.Service` 由 `newWithDeps` 装配（nil-safe）；`aiJobTarget` 增可选 `workflowVersionId`，`buildAIJobDefinition` 在非空时从已发布版本解析 Definition；旧内联 `jobs.target_json` 行为不变。
5. E2E schema 摘要常量/清单/迁移基线测试同步更新至 35；测试与 `CHANGELOG.md`。

### 1.2 非目标

- 不新增 HTTP API/路由/前端页面（Service 层 + `jobs` 兼容解析先落地，UI/API 后续切片）；
- 不实现模式识别、Profile、插件（P2-2/P2-3）；不实现 AI Builder 自然语言生成（P3）；
- 不改写历史 `jobs.target_json`，不改 `ai_runs`/`pipeline_runs`/`execution_events` 表结构；
- `Simulate` 不做真实工具/LLM/API 执行，不写 `execution_events`；
- 不改 `internal/pipeline` 执行引擎语义；不改 `go.mod`。

## 2. 现状证据

| 现状 | 证据 | P2-1 处理 |
|---|---|---|
| `pipeline.Definition{Name, AllowWrite, Steps}` 内联在 `jobs.target_json`；`aiJobTarget` 仅 `type:"pipeline"` + `definition` + `params` | `internal/pipeline/pipeline.go:37-43`、`internal/server/aijob_target.go:29-80`、`pipeline_http.go:4` | `aiJobTarget` 增可选 `workflowVersionId`；空值走原内联路径 |
| `buildAIJobDefinition` 解析 target、展开 params、注入 `output` 规则并强制 `def.AllowWrite = job.AllowWrite` | `aijob_target.go:127-156` | 版本引用分支解析出不可变 Definition 后仍沿用相同后处理与 job 级静态授权 |
| 校验/告警：`validateAIJobDefinition`（阻断）、`definitionWarnings`（保存期提示）、`pipeline.Definition.Validate` | `aijob_target.go:127-133`、`aijob_lint.go:29-40`、`internal/pipeline` | `Validate`/`Simulate` 复用既有纯函数，不复制规则 |
| 迁移 33 个（`000001`~`000033`），E2E schema 摘要硬编码校验；`E2EMigrationsFinalVersion=33` | `internal/db/e2e_schema_digest.go`、`e2e_bootstrap.go`、`migration_baseline_test.go` | §7 同提交重算至 35 |
| `Server` 依赖经 `newWithDeps` 装配，测试存在 `&Server{}` 字面量 | `internal/server/app.go`、`server.go` | 新增 `Server.workflows *workflow.Service`，nil-safe |

## 3. 数据模型

### 3.1 `000034_workflow_versioning.up.sql`

```sql
CREATE TABLE workflow_definitions (
    id                 TEXT PRIMARY KEY,            -- UUID
    org_id             INTEGER NOT NULL,
    user_id            INTEGER NOT NULL,
    name               TEXT NOT NULL,
    description        TEXT NOT NULL DEFAULT '',
    current_version_id TEXT NOT NULL DEFAULT '',
    status             TEXT NOT NULL DEFAULT 'draft', -- draft | published
    created_by         INTEGER NOT NULL DEFAULT 0,
    created_at         TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at         TEXT NOT NULL DEFAULT (datetime('now')),
    UNIQUE (org_id, user_id, name)
);
CREATE INDEX idx_workflow_defs_owner ON workflow_definitions(org_id, user_id, updated_at DESC);

CREATE TABLE workflow_versions (
    id             TEXT PRIMARY KEY,               -- UUID
    definition_id  TEXT NOT NULL,
    version        INTEGER NOT NULL,
    definition_json TEXT NOT NULL,                 -- pipeline.Definition 的规范 JSON
    checksum       TEXT NOT NULL,                  -- sha256(definition_json) 小写 hex
    status         TEXT NOT NULL DEFAULT 'draft', -- draft | validated | published | superseded
    validated_at   TEXT NOT NULL DEFAULT '',
    created_by     INTEGER NOT NULL DEFAULT 0,
    created_at     TEXT NOT NULL DEFAULT (datetime('now')),
    published_at   TEXT NOT NULL DEFAULT '',
    UNIQUE (definition_id, version),
    FOREIGN KEY (definition_id) REFERENCES workflow_definitions(id) ON DELETE CASCADE
);
CREATE INDEX idx_workflow_versions_def ON workflow_versions(definition_id, version DESC);
```

- `down`：`DROP TABLE workflow_versions; DROP TABLE workflow_definitions;`；不写 `BEGIN/COMMIT`/`IF NOT EXISTS`。

### 3.2 `000035_domain_events.up.sql`

```sql
CREATE TABLE domain_events (
    id            TEXT PRIMARY KEY,               -- UUID
    org_id        INTEGER NOT NULL,
    user_id       INTEGER NOT NULL,
    workflow_id   TEXT NOT NULL DEFAULT '',
    execution_id  TEXT NOT NULL DEFAULT '',
    type          TEXT NOT NULL,                  -- 'workflow.created'|'workflow.draft_saved'|'workflow.validated'|'workflow.simulated'|'workflow.published'|'workflow.rolled_back'
    subject_type  TEXT NOT NULL,                  -- 'workflow_definition' | 'workflow_version'
    subject_id    TEXT NOT NULL,
    payload_json  TEXT NOT NULL DEFAULT '{}',
    actor         TEXT NOT NULL DEFAULT '',       -- 'user' | 'system'
    causation_id  TEXT NOT NULL DEFAULT '',
    occurred_at   TEXT NOT NULL DEFAULT (datetime('now'))
);
CREATE INDEX idx_domain_events_owner_type ON domain_events(org_id, user_id, type, occurred_at DESC);
CREATE INDEX idx_domain_events_workflow ON domain_events(workflow_id, occurred_at DESC);
CREATE INDEX idx_domain_events_subject ON domain_events(subject_type, subject_id);
```

- `down`：`DROP TABLE domain_events;`；append-only（无 UPDATE/DELETE 路径，P2-2 只读消费）。
- 与 `execution_events` 分域：执行事实写 `execution_events`，业务/工作流生命周期事实写 `domain_events`。

## 4. `internal/workflow` 设计

### 4.1 类型与错误

```go
package workflow

var (
    ErrDisabled           = errors.New("workflow: disabled")
    ErrNotFound           = errors.New("workflow: not found")
    ErrVersionNotFound    = errors.New("workflow: version not found")
    ErrVersionImmutable   = errors.New("workflow: published version is immutable")
    ErrInvalidTransition  = errors.New("workflow: invalid status transition")
    ErrValidationFailed   = errors.New("workflow: definition validation failed")
    ErrChecksumMismatch   = errors.New("workflow: checksum mismatch")
    ErrUnauthorizedOwner  = errors.New("workflow: owner mismatch")
)

// 与 pipeline.Definition/Step 严格同构（相同 json tag 与 omitempty）。
type Definition struct {
    Name       string   `json:"name,omitempty"`
    AllowWrite []string `json:"allowWrite,omitempty"`
    Steps      []Step   `json:"steps"`
}
type Step struct {
    ID    string         `json:"id"`
    Uses  string         `json:"uses"`
    Needs []string       `json:"needs"`
    When  string         `json:"when,omitempty"`
    If    string         `json:"if,omitempty"`
    Retry int            `json:"retry,omitempty"`
    With  map[string]any `json:"with,omitempty"`
}

type Workflow struct {
    ID, Name, Description, CurrentVersionID, Status string
    OrgID, UserID, CreatedBy int64
    CreatedAt, UpdatedAt string
}
type Version struct {
    ID, DefinitionID, DefinitionJSON, Checksum, Status, ValidatedAt, PublishedAt string
    Version, CreatedBy int64
    CreatedAt string
}
type DomainEvent struct {
    ID string; OrgID, UserID int64
    WorkflowID, ExecutionID, Type, SubjectType, SubjectID, PayloadJSON, Actor, CausationID, OccurredAt string
}
```

- `internal/workflow` 不 import `pipeline`/`db`/`server`/`iris`；DTO JSON 字段与 `pipeline.Definition` 严格同构（`name`/`allowWrite`/`steps`/`id`/`uses`/`needs`/`when`/`if`/`retry`/`with`），server 适配层在两者间转换。

### 4.2 Store 与 Service（原子事务 + 状态机）

```go
type Store interface {
    CreateDraft(ctx context.Context, wf Workflow, first Version, evt DomainEvent) (Workflow, Version, error)
    SaveDraft(ctx context.Context, orgID, userID int64, id, definitionJSON, checksum string, createdBy int64, evt DomainEvent) (Version, error)
    MarkValidated(ctx context.Context, orgID, userID int64, id, versionID string, evt DomainEvent) (Version, error)
    RecordSimulation(ctx context.Context, evt DomainEvent) error
    Publish(ctx context.Context, orgID, userID int64, id, versionID string, evt DomainEvent) (Workflow, Version, error)
    Rollback(ctx context.Context, orgID, userID int64, id, targetVersionID string, evt DomainEvent) (Workflow, Version, error)
    GetWorkflow(ctx context.Context, orgID, userID int64, id string) (Workflow, error)
    ListWorkflows(ctx context.Context, orgID, userID int64, limit int) ([]Workflow, error)
    GetVersion(ctx context.Context, orgID, userID int64, versionID string) (Version, error)
    ListVersions(ctx context.Context, orgID, userID int64, definitionID string) ([]Version, error)
    AppendDomainEvent(ctx context.Context, evt DomainEvent) error
    ListDomainEvents(ctx context.Context, orgID, userID int64, workflowID, typ string, limit int) ([]DomainEvent, error)
}

type ValidateFunc func(def Definition) error // server 注入 pipeline.Definition.Validate + 业务规则
type WarnFunc func(def Definition) []string  // server 注入 definitionWarnings

type Service struct { store Store; validate ValidateFunc; warn WarnFunc; enabled bool }
func NewService(store Store, validate ValidateFunc, warn WarnFunc, enabled bool) *Service
func (s *Service) Enabled() bool
func (s *Service) CreateDraft(ctx context.Context, orgID, userID int64, name, description, definitionJSON string) (Workflow, Version, error)
func (s *Service) SaveDraft(ctx context.Context, orgID, userID int64, id, definitionJSON string) (Version, error)
func (s *Service) Validate(ctx context.Context, orgID, userID int64, id, versionID string) ([]string, error) // warnings, error（阻断错误包装 ErrValidationFailed）
func (s *Service) Simulate(ctx context.Context, orgID, userID int64, id, versionID string) (Simulation, error)
func (s *Service) Publish(ctx context.Context, orgID, userID int64, id, versionID string) (Workflow, Version, error)
func (s *Service) Rollback(ctx context.Context, orgID, userID int64, id, targetVersionID string) (Workflow, Version, error)
func (s *Service) GetWorkflow / ListWorkflows / GetVersion / ListVersions / ListDomainEvents ...
type Simulation struct { Errors []string; Warnings []string; Checksum string; DefinitionJSON string }
```

- **canonical JSON 与 checksum（B-05）**：`canonicalJSON(def Definition) []byte = json.Marshal(def)`（使用 §4.1 与 `pipeline.Definition` 完全一致的 tag/omitempty；Go `encoding/json` 对 map key 排序，输出确定）；`checksum = hex(sha256(canonicalJSON))` 小写 64 hex。
  - Service 写入时先反序列化输入 `definitionJSON` 为 `Definition`、再 canonical 序列化，将 canonical 字节与 checksum 一并交给 Store；**Store 校验 `checksum == sha256(definitionJSON)` 且 `definitionJSON == canonical`**，否则返回 `ErrChecksumMismatch`。
  - **读取不变量**：`GetVersion`/`Validate`/`Simulate`/`Publish`/`buildAIJobDefinition` 每次重新计算 `sha256(version.DefinitionJSON)` 与 `version.Checksum` 比对，不一致一律返回 `ErrChecksumMismatch`，不回退、不覆盖。
- **状态机与不变量（B-03）**：
  - `workflow_definitions.status ∈ {draft, published}`（P2-1 无 archived）；`workflow_versions.status ∈ {draft, validated, published, superseded}`。
  - **显式迁移表（Store/Service 强校验，非法迁移返回 `ErrInvalidTransition`；对已 `published`/`superseded` 版本的任何状态或定义改动返回 `ErrVersionImmutable`）**：

| 对象 | from → to | 触发操作 | 约束 |
|---|---|---|---|
| definition | `∅` → `draft` | CreateDraft | 同事务创建首版本 v1(draft) |
| definition | `draft` → `published` | Publish | 目标版本须已 `validated` |
| definition | `published` → `draft` | SaveDraft | 同事务新增 draft 版本并切 `current_version_id`；不改动已发布版本 |
| version | `∅` → `draft` | CreateDraft / SaveDraft | `version = MAX+1` |
| version | `draft` → `validated` | Validate→MarkValidated | **仅允许源状态为 `draft`**；写 `validated_at` + `workflow.validated`；已验证/已发布/被取代版本再次 Validate 为只读校验，不调用 MarkValidated |
| version | `validated` → `published` | Publish | 同事务旧 published→`superseded` |
| version | `published` → `superseded` | Publish（新版本发布） | 仅状态标记变化，`definition_json`/`checksum` 永不变 |
| definition.current_version_id | 旧版本 → 新版本 | SaveDraft / Publish / Rollback | 目标须为同 `definition_id` 已存在版本；Rollback 目标须 `published` 或 `superseded` |
  - `current_version_id` 始终指向**同一 `definition_id` 下已存在**的版本（无 DB 外键，Store 在每次事务内校验归属与存在性）；它是“当前工作版本”，jobs 通过显式已发布 `version_id` 引用，因此草稿切换不影响已创建 job。
  - `CreateDraft`：单事务创建 definition(status=draft) + version(version=1,status=draft) + `workflow.created` 事件。
  - `SaveDraft`：definition 为 `draft` 或 `published` 均可；单事务 `version = MAX+1` 插入新 `draft` 版本、把 `current_version_id` 指向它、definition.status 置 `draft`、写 `workflow.draft_saved` 事件（已发布旧版本定义/checksum 不变，job 引用不受影响）。
  - `Validate`：读取版本（默认 `current_version_id`）→ checksum 校验 → `ValidateFunc` 阻断错误包装 `ErrValidationFailed`；仅当 `version.Status == "draft"` 时调用 `MarkValidated`（Store 单事务条件 `WHERE status='draft'` 置 `validated`/`validated_at` 并写 `workflow.validated`；若版本为 `validated`/`published`/`superseded` 则只读校验，不写状态或事件）；返回 `WarnFunc` 的 warnings。对已发布版本尝试 `MarkValidated`/`SaveDraft` 直接返回 `ErrVersionImmutable`。
  - `Simulate`：读取版本→checksum 校验→`ValidateFunc`+`WarnFunc` → 返回 `Simulation{Errors, Warnings, ...}`（不执行工具/LLM，不写 `jobs`/`execution_events`）；单事务写 `workflow.simulated` 事件（payload 含 errors/warnings 计数，不修改版本状态）。
  - `Publish`：要求 `version.status == 'validated'`（未验证拒绝），Service 重新 `ValidateFunc`；单事务将目标版本 `status='published'`、`published_at=now`，同定义旧 `published` 版本置 `superseded`，definition.status='published'、`current_version_id=target`，写 `workflow.published` 事件。
  - `Rollback`：目标必须为同一 `definition_id` 且 `status ∈ {published, superseded}`（历史已发布），单事务只切 `current_version_id=target`、definition.status='published' 并写 `workflow.rolled_back` 事件；不新增/修改版本定义；`Version.Status` 为历史标记，回滚不改写它。
- **生命周期事件矩阵（B-04，全部与状态变更同事务）**：

| 操作 | `type` | `subject_type` / `subject_id` | `payload_json` 关键字段 | `actor` / `causation_id` |
|---|---|---|---|---|
| CreateDraft | `workflow.created` | `workflow_definition` / def.ID | `{version, name}` | `user` / 空 |
| SaveDraft | `workflow.draft_saved` | `workflow_version` / version.ID | `{version, checksum}` | `user` / 空 |
| Validate（成功） | `workflow.validated` | `workflow_version` / version.ID | `{checksum, warnings}` | `user` / 空 |
| Simulate | `workflow.simulated` | `workflow_version` / version.ID | `{errors, warnings}` | `user` / 空 |
| Publish | `workflow.published` | `workflow_version` / version.ID | `{version, checksum, previousVersionId}` | `user` / 空 |
| Rollback | `workflow.rolled_back` | `workflow_version` / targetVersionID | `{fromVersionId, toVersionId}` | `user` / 空 |

  - `domain_events` append-only 为**应用层约定**（Store 接口不暴露 UPDATE/DELETE，与 `execution_events` 一致；不加 SQLite trigger，down 直接 DROP）。
- **owner 与禁用**：所有 Store 读写按 `org_id,user_id` 过滤，跨 owner 返回 `ErrNotFound`（Service 显式区分 `ErrUnauthorizedOwner` 时由调用方传入 owner 校验）；`store==nil || !enabled` → `ErrDisabled`。

## 5. Server 装配与 `jobs.target_json` 兼容

- `newWithDeps`：构造 `workflow.NewService(deps.DB, validateFn, warnFn, deps.DB != nil)`；`validateFn` 把 `workflow.Definition` 转 `pipeline.Definition` 后调用既有 `validateAIJobDefinition`/`pipeline.Definition.Validate`；`warnFn` 调用 `definitionWarnings`；`Server.workflows *workflow.Service`。
- `aiJobTarget` 增字段 `WorkflowVersionID string `json:"workflowVersionId,omitempty"``，并**显式修改既有守卫（B-02）**：
  - `aiJobTarget.validate()` 的 `pipeline` 分支：`t.Definition != nil || t.WorkflowVersionID != ""` 才通过；两者同时存在 → 返回明确错误 `workflowVersionId cannot be combined with inline definition`（拒绝冲突，不静默覆盖）；两者均空 → 保持既有 `pipeline target requires definition` 文案；
  - `buildAIJobDefinition` 守卫改为 `t.Type != aiJobTypePipeline || (t.Definition == nil && t.WorkflowVersionID == "")`；保留其余错误文案；
- `buildAIJobDefinition`（`aijob_target.go:137-156`）：
  1. 先按现逻辑 `parseAIJobTarget(job.AIJob)`（含新守卫）；
  2. 若 `t.WorkflowVersionID != ""`：`s.workflows == nil` → 返回 `workflow: service disabled`（**不回退**）；否则 `s.workflows.GetVersion(ctx, oid, uid, id)` 读取，要求版本 `status ∈ {published, superseded}`（曾发布）且 checksum 校验通过（否则 `ErrChecksumMismatch`），反序列化 `definition_json` 为 `pipeline.Definition`；
  3. 否则走原有内联 `t.Definition` 路径（空 definition 的历史兼容由上游处理，零变化）；
  4. 两条路径汇合后执行原有 `def.Name` 兜底、`expandJobParams`、`injectOutputRule` 与 **`def.AllowWrite = job.AllowWrite`**（job 级静态授权保持权威）；版本 `AllowWrite` 仅用于 Save/Validate/Simulate 的结构与告警校验。
- `Server.workflows *workflow.Service`（指针，nil-safe；与 `execEvents`/`workspaces` 风格一致），由 `newWithDeps` 装配：`workflow.NewService(deps.DB, validateFn, warnFn, deps.DB != nil)`；`validateFn` 转 `pipeline.Definition` 后调用既有 `validateAIJobDefinition`，`warnFn` 调用 `definitionWarnings`；**依赖方向 `internal/db` 可 import `internal/workflow` 实现 Store，`internal/workflow` 零内部依赖，不反向依赖 db/server/pipeline**。
- 不提供新建/修改带 `workflowVersionId` 的 job 的 HTTP/AI 工具路径（P2-1 仅 Service + 执行期读取兼容；后续切片接 UI/API）。
- **不改 `internal/pipeline`**：`pipeline.NewRunner` 与 `StepResult` 零改动。

## 6. E2E Schema 摘要与范围（同提交）

迁移 `000034`/`000035` 后必须同提交更新：
1. `internal/db/e2e_schema_digest.go`：`canonicalMigrationSchemaFiles` 追加两个 up.sql（保持字典序）；`ExpectedMigrationSchemaEntries` 66→**70**；`ExpectedMigrationSchemaUpFiles` 33→**35**；重算 `ExpectedMigrationSchemaBytes`、`ExpectedMigrationSchemaSHA256`、`ExpectedMigrationManifestSHA256`、`ConfusableSchemaHexTextSHA256` 与注释；
2. `internal/db/e2e_bootstrap.go`：`e2eExpectedMigrationNames` 追加两项；`E2EMigrationsFinalVersion` 33→**35**；`E2EExpectedSchemaSHA256` 更新；顶部注释“31 个 up 迁移”同步改为 35；
3. `internal/db/migration_baseline_test.go`：表清单增加 `workflow_definitions`、`workflow_versions`、`domain_events` 与关键列；
4. 复跑 `TestMigrationSchemaDigest_*`、`TestOpenE2EFreshBootstrap*`、`TestMigrationsBaselineSchema`、`internal/server` 的 `TestE2E*`。

## 7. 文件边界与测试设计

- 新增：`internal/db/migrations/000034_workflow_versioning.{up,down}.sql`、`000035_domain_events.{up,down}.sql`、`internal/workflow/{workflow.go,store.go,service.go}` 与同名测试、`internal/db/workflow_versioning.go` + `_test.go`、`internal/server/workflow_adapter.go` + `_test.go`；
- 修改：`internal/server/{aijob_target.go,app.go,server.go}`、`internal/db/{e2e_schema_digest.go,e2e_bootstrap.go,migration_baseline_test.go,e2e_schema_digest_test.go}`、`CHANGELOG.md`、治理文档；
- 不改：`internal/pipeline/**`、`internal/events/**`、`internal/workspace/**`、`internal/capability/**`、`internal/agent/**`、`go.mod`、前端、HTTP 路由。

| ID | 场景与断言 |
|---|---|
| T1 | 迁移/表/索引/down；schema 摘要常量断言 Entries=70、UpFiles=35、FinalVersion=35 与 E2E 必跑通过 |
| T2 | Store 语义：草稿版本递增、canonical/checksum 校验与篡改拒绝、发布不可变、事务失败回滚（版本与 `domain_events` 原子性、`current_version_id` 同步）、回滚到已发布/被取代版本、owner 隔离、`domain_events` 事件矩阵与 append-only |
| T3 | Service 生命周期：CreateDraft→Validate（未验证拒绝发布）→Simulate（errors/warnings）→Publish→发布后 SaveDraft 新草稿→Rollback 全链路；回滚到 draft/跨 definition 拒绝；跨 owner/未找到/禁用错误 |
| T4 | `jobs.target_json` 兼容：旧内联定义行为零变化；仅 `workflowVersionId` 解析已发布版本并沿用 job 级 `AllowWrite`；versionId+inline 冲突拒绝；引用草稿/不存在/篡改 checksum/`s.workflows==nil` 拒绝；`&Server{}` nil-safe |
| T5 | fake `workflow.Store` / `ValidateFunc` / `WarnFunc` 注入验证可替换性；`enabled=false`/store nil 返回 `ErrDisabled` |
| T6 | 全量相关 `go test -tags sqlite_fts5`、`-race`、build、vet、临时二进制启动烟测（schema=35） |

## 8. 风险与回滚

| 风险 | 影响 | 缓解 |
|---|---|---|
| 新迁移改变 E2E schema 摘要 | 启动/E2E 受阻 | §6 同提交重算并 E2E 必跑 |
| 版本不可变被绕过 | 历史 job 语义漂移 | Store 无更新已发布版本接口；checksum 校验；事务约束 |
| `workflowVersionId` 破坏旧 job | 定时任务回归 | 空字段完全走旧路径；T4 全量 job 测试 |
| `domain_events` 过早设计 | 后续 P2-2 字段不匹配 | 保持通用字段（type/subject/payload/actor/causation），P2-2 只读消费 |

**回滚**：撤销新增文件与 `aijob_target.go` 分支、Store 注册；迁移 `000035.down.sql`/`000034.down.sql` 删除三表；恢复 E2E 摘要至 33；无历史数据兼容负担（无 job 引用时可安全回滚）。

## 9. 待确认

无（设计审查先进行，实施另授权）。
