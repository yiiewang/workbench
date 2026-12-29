# 声明式业务对象引擎（P3-1）详细设计 V4

## 首屏摘要（面向人）

- **一句话结论**：新增 `business_definitions` / `business_versions` / `business_records` / `business_events`（迁移 `000038`）与 `internal/business`，支持声明式 Entity 字段/规则/生命周期状态机、版本化定义与 draft→validate→simulate→publish；不接受任意代码或表达式，所有变更可追溯。
- **当前状态**：详细设计 V4（`DEL-255` V4），第 1~3 轮 `DEL-256`~`DEL-258` FAIL → V4 已关闭 B-08 并补 N 项；**待第 4 轮复审；未改源码**。
- **关键要点**：
  1. 字段类型与规则是**封闭枚举**（string/number/boolean/datetime/enum + required/range/enum/maxLength/state_guard），无脚本求值；
  2. 生命周期用显式转换表 `(from, action, to, guardField?, guardValue?)`，无任意条件代码；
  3. 定义版本化（canonical JSON + sha256 checksum），发布后不可变；记录绑定逻辑定义 ID，读写始终解析当前发布版本；
  4. E2E schema 38（Entries 76、UpFiles 38）；无 HTTP/UI、无自然语言生成（P3-2）、无外部 Runtime Adapter（P3-3）。
- **未决问题 / 风险**：AI Builder 生成的声明式草案将在 P3-2 接入；本切片仅提供可校验/可模拟的执行底座。

> 文档类型：`DESIGN`
> Deliverable ID：`DEL-255`（V4）
> 变更记录：V1（2026-12-29）初版；V2（2026-12-29，按 `DEL-256` 修订）：拆为逻辑定义父表 `business_definitions` + 版本表 `business_versions`，记录绑逻辑 ID 并始终解析当前发布版本；补齐完整可编译 Store/Service 接口与 DTO、`expectedVersion int64`、Store 原子 `ApplyTransition`；定义 `ParseDefinition`/`ParseRecordData` 严格解码入口；`dbBusinessStore` 包装避免 `*DB` 方法冲突；补齐 `SimulationResult`、统一标识符正则、Rule↔Field 精确映射与 GuardValue 规范化深比较。V3（2026-12-29，按 `DEL-257` B-07 修订）：新增 `SaveDraft`/`InsertVersion` 版本演进入口与 `Publish` 事务内 `current_version_id`/`status`/旧版 `superseded` 更新；修正 `ParseRecordData` 未知字段语义（map 由 `ValidateRecord` 按 Fields 拒绝）；补齐 Service getter 完整签名与事件矩阵。V4（2026-12-29，按 `DEL-258` B-08 修订）：父表增独立 `published_version_id`，记录读写/更新/转换始终解析 `published_version_id`，`current_version_id` 仅跟踪工作草稿；`SaveDraft` 不改 `published_version_id`/`status`，消除草稿窗口的记录解析歧义。
> Stage：`2026-12-29_declarative-business` / Task ID：`TASK-001`
> 日期：2026-12-29
> 状态声明：**设计待审查；未改代码。**

---

## 1. 目标与非目标

### 1.1 目标

1. 迁移 `000038_business_objects.up/down.sql` + E2E 摘要重算至 38（Entries 76、UpFiles 38）。
2. `internal/business`（零内部依赖）：`Definition`/`Field`/`Rule`/`Lifecycle`/`Transition`/`Record` DTO、`Store` 接口、`Service`（`CreateDraft`/`Validate`/`Simulate`/`Publish`/`CreateRecord`/`UpdateRecord`/`ApplyTransition`/`GetRecord`/`ListRecords`）、纯函数 `ValidateDefinition`/`ValidateRecord`/`ResolveTransition` 与错误哨兵。
3. `internal/db/business_objects.go`：SQLite Store，owner 隔离、canonical JSON/checksum、版本递增、发布不可变、记录乐观并发与 `business_events` append-only，定义生命周期事件与 `domain_events` 同事务。
4. `internal/server/business_adapter.go`：`Server.business *business.Service` 由 `newWithDeps` 装配（nil-safe）；P3-1 不新增 HTTP 路由。
5. 测试与 `CHANGELOG.md`、10.1 模板测试报告、§8 执行报告。

### 1.2 非目标

- 不新增 HTTP 路由/前端/依赖；
- 不实现自然语言→DSL 生成（P3-2）、外部 Agent Runtime Adapter（P3-3）；
- 不执行任意 Go 代码/脚本/表达式/模板引擎求值；不支持自定义函数或 Webhook 副作用；
- 不改 `internal/pipeline`、`internal/workflow`、`internal/profile`、`internal/pattern`、`internal/plugin`、`internal/agent`、`internal/capability` 的既有接口。

## 2. 现状证据

| 现状 | 证据 | P3-1 处理 |
|---|---|---|
| P2-1 `workflow_definitions`/`workflow_versions` + `domain_events` 与 P2-2/P2-3 治理模式已落地 | `BASELINE-WORKFLOW-VERSIONING-V1`、`BASELINE-PROFILE-PATTERN-V1`、`BASELINE-RUNTIME-PLUGINS-V1` | 复用「canonical JSON + checksum + 版本不可变 + 同事务事件」模式，不修改 P2 表 |
| `pipeline.Definition` 为声明式步骤数据，`Validate`/`Layers` 已成熟 | `internal/pipeline/pipeline.go:37-43,78,225-270` | 业务定义同样纯数据、封闭枚举，校验/模拟均为纯函数 |
| `domain_events` append-only，按 `type`/`workflow_id` 索引 | `000035_domain_events` | 追加 `business.definition_published` 等定义事件；记录级事件写 `business_events` |

## 3. 数据模型（`000038_business_objects`）

```sql
CREATE TABLE business_definitions (
    id                 TEXT PRIMARY KEY,            -- 逻辑定义 ID
    org_id             INTEGER NOT NULL,
    user_id            INTEGER NOT NULL,
    name               TEXT NOT NULL,
    description        TEXT NOT NULL DEFAULT '',
    current_version_id   TEXT NOT NULL DEFAULT '', -- 工作版本（可为 draft 或 published）
    published_version_id TEXT NOT NULL DEFAULT '', -- 当前已发布版本（记录解析唯一依据）
    status               TEXT NOT NULL DEFAULT 'draft', -- draft | published（有 published_version_id 后恒为 published）
    created_by         INTEGER NOT NULL DEFAULT 0,
    created_at         TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at         TEXT NOT NULL DEFAULT (datetime('now')),
    UNIQUE (org_id, user_id, name)
);
CREATE INDEX idx_business_defs_owner ON business_definitions(org_id, user_id, updated_at DESC);

CREATE TABLE business_versions (
    id              TEXT PRIMARY KEY,
    definition_id   TEXT NOT NULL,
    version         INTEGER NOT NULL,
    definition_json TEXT NOT NULL,
    checksum        TEXT NOT NULL,
    status          TEXT NOT NULL DEFAULT 'draft', -- draft | validated | published | superseded
    created_by      INTEGER NOT NULL DEFAULT 0,
    created_at      TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at      TEXT NOT NULL DEFAULT (datetime('now')),
    published_at    TEXT NOT NULL DEFAULT '',
    UNIQUE (definition_id, version),
    FOREIGN KEY (definition_id) REFERENCES business_definitions(id) ON DELETE CASCADE
);
CREATE INDEX idx_business_versions_def ON business_versions(definition_id, version DESC);

CREATE TABLE business_records (
    id                    TEXT PRIMARY KEY,
    org_id                INTEGER NOT NULL,
    user_id               INTEGER NOT NULL,
    definition_id         TEXT NOT NULL,            -- 逻辑定义 ID
    definition_version_id TEXT NOT NULL DEFAULT '', -- 创建时所用版本（审计）
    entity_key            TEXT NOT NULL,
    state                 TEXT NOT NULL,
    data_json             TEXT NOT NULL,
    version               INTEGER NOT NULL DEFAULT 1,
    created_at            TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at            TEXT NOT NULL DEFAULT (datetime('now')),
    UNIQUE (org_id, user_id, definition_id, entity_key),
    FOREIGN KEY (definition_id) REFERENCES business_definitions(id) ON DELETE CASCADE
);
CREATE INDEX idx_business_records_owner ON business_records(org_id, user_id, definition_id, updated_at DESC);

CREATE TABLE business_events (
    id            TEXT PRIMARY KEY,
    org_id        INTEGER NOT NULL,
    user_id       INTEGER NOT NULL,
    definition_id TEXT NOT NULL,
    record_id     TEXT NOT NULL DEFAULT '',
    type          TEXT NOT NULL, -- 'record.created' | 'record.updated' | 'record.transitioned'
    from_state    TEXT NOT NULL DEFAULT '',
    to_state      TEXT NOT NULL DEFAULT '',
    payload_json  TEXT NOT NULL DEFAULT '{}',
    actor         TEXT NOT NULL DEFAULT '',
    causation_id  TEXT NOT NULL DEFAULT '',
    occurred_at   TEXT NOT NULL DEFAULT (datetime('now'))
);
CREATE INDEX idx_business_events_owner ON business_events(org_id, user_id, definition_id, occurred_at DESC);
CREATE INDEX idx_business_events_record ON business_events(record_id, occurred_at DESC);
```

- `down`：`DROP TABLE business_events; DROP TABLE business_records; DROP TABLE business_versions; DROP TABLE business_definitions;`；无 `BEGIN/COMMIT`/`IF NOT EXISTS`。
- **版本与记录绑定（B-08）**：`business_records.definition_id` 绑定逻辑定义，`entity_key` 唯一作用域为 `(org_id,user_id,definition_id)`；记录读写/更新/转换**始终解析 `business_definitions.published_version_id`**（必须非空且该版本 `status='published'`；不固定到创建时的 `definition_version_id`，后者仅审计）；`current_version_id` 仅跟踪最新工作版本（草稿或已发布），**不用于记录解析**。发布 v2 将旧 published→`superseded` 后，既有记录保留，后续操作按 `published_version_id=v2` 校验（若旧数据不符 v2，返回 `ErrInvalidRecord`，P3-1 不做自动数据迁移）。
- E2E schema：version 38、Entries 76、UpFiles 38，摘要常量/清单/基线测试同提交重算。

## 4. `internal/business` 完整契约

```go
package business

var (
    ErrDisabled          = errors.New("business: disabled")
    ErrNotFound          = errors.New("business: not found")
    ErrInvalidDefinition = errors.New("business: invalid definition")
    ErrInvalidRecord     = errors.New("business: invalid record")
    ErrChecksumMismatch  = errors.New("business: checksum mismatch")
    ErrVersionConflict   = errors.New("business: version conflict")
    ErrInvalidTransition = errors.New("business: invalid transition")
    ErrVersionImmutable  = errors.New("business: published version is immutable")
    ErrInputTooLarge     = errors.New("business: input too large")
)

const MaxJSONBytes = 64 * 1024

// 所有标识符统一正则 ^[a-z][a-z0-9_-]{0,63}$（长度 ≤64，无大写/空白/斜杠/点）。

type Field struct {
    Name      string   `json:"name,omitempty"`
    Type      string   `json:"type,omitempty"`      // string | number | boolean | datetime | enum
    Required  bool     `json:"required,omitempty"`
    Enum      []string `json:"enum,omitempty"`
    MaxLength int      `json:"maxLength,omitempty"`
    Min       *float64 `json:"min,omitempty"`
    Max       *float64 `json:"max,omitempty"`
}
type Rule struct {
    ID    string `json:"id,omitempty"`    // ^[a-z][a-z0-9_-]{0,63}$
    Kind  string `json:"kind,omitempty"`  // required | range | enum | max_length
    Field string `json:"field,omitempty"`
}
type Transition struct {
    From       string `json:"from,omitempty"`
    Action     string `json:"action,omitempty"`
    To         string `json:"to,omitempty"`
    GuardField string `json:"guardField,omitempty"`
    GuardValue any    `json:"guardValue,omitempty"`
}
type Lifecycle struct {
    Initial     string       `json:"initial,omitempty"`
    States      []string     `json:"states,omitempty"`
    Transitions []Transition `json:"transitions,omitempty"`
}
type Definition struct {
    Name      string    `json:"name,omitempty"`
    Fields    []Field   `json:"fields,omitempty"`
    Rules     []Rule    `json:"rules,omitempty"`
    Lifecycle Lifecycle `json:"lifecycle"`
}

type BusinessDefinition struct {
    ID, Name, Description, CurrentVersionID, PublishedVersionID, Status string
    OrgID, UserID, CreatedBy int64
    CreatedAt, UpdatedAt string
}
type BusinessVersion struct {
    ID, DefinitionID, DefinitionJSON, Checksum, Status, PublishedAt string
    Version, CreatedBy int64
    CreatedAt, UpdatedAt string
}
type Record struct {
    ID, DefinitionID, DefinitionVersionID, EntityKey, State, DataJSON string
    OrgID, UserID, Version int64
    CreatedAt, UpdatedAt string
}
type DomainEvent struct {
    ID, Type, SubjectType, SubjectID, PayloadJSON, Actor, CausationID, OccurredAt string
    OrgID, UserID int64
    WorkflowID, ExecutionID string
}
type RecordEvent struct {
    ID, DefinitionID, RecordID, Type, FromState, ToState, PayloadJSON, Actor, CausationID, OccurredAt string
    OrgID, UserID int64
}
type SimulationResult struct {
    Valid                    bool
    DefinitionErrors         []string
    RecordErrors             []string
    ReachableStates          []string
    UnreachableStates        []string
    GuardBlockedTransitions  int
}

type Store interface {
    CreateDraft(ctx context.Context, orgID, userID int64, def BusinessDefinition, ver BusinessVersion, evt DomainEvent) (BusinessDefinition, BusinessVersion, error)
    InsertVersion(ctx context.Context, orgID, userID int64, defID string, ver BusinessVersion, evt DomainEvent) (BusinessVersion, error)
    MarkValidated(ctx context.Context, orgID, userID int64, defID, versionID string, evt DomainEvent) (BusinessVersion, error)
    Publish(ctx context.Context, orgID, userID int64, defID, versionID string, evt DomainEvent) (BusinessDefinition, BusinessVersion, error)
    GetDefinition(ctx context.Context, orgID, userID int64, defID string) (BusinessDefinition, error)
    ListDefinitions(ctx context.Context, orgID, userID int64, limit int) ([]BusinessDefinition, error)
    GetVersion(ctx context.Context, orgID, userID int64, versionID string) (BusinessVersion, error)
    ListVersions(ctx context.Context, orgID, userID int64, defID string) ([]BusinessVersion, error)
    InsertRecord(ctx context.Context, orgID, userID int64, defID, versionID, entityKey, initialState, dataJSON string, evt RecordEvent) (Record, error)
    UpdateRecord(ctx context.Context, orgID, userID int64, id string, expectedVersion int64, dataJSON, expectedState string, evt RecordEvent) (Record, error)
    ApplyTransition(ctx context.Context, orgID, userID int64, id string, expectedVersion int64, action, dataJSON string, evt RecordEvent) (Record, error)
    GetRecord(ctx context.Context, orgID, userID int64, id string) (Record, error)
    ListRecords(ctx context.Context, orgID, userID int64, defID string, limit int) ([]Record, error)
    ListRecordEvents(ctx context.Context, orgID, userID int64, recordID string, limit int) ([]RecordEvent, error)
}

type Service struct { store Store; enabled bool }
func NewService(store Store, enabled bool) *Service
func (s *Service) Enabled() bool
func (s *Service) CreateDraft(ctx context.Context, orgID, userID int64, rawDefinitionJSON, name, description string) (BusinessDefinition, BusinessVersion, error)
func (s *Service) SaveDraft(ctx context.Context, orgID, userID int64, defID, rawDefinitionJSON string) (BusinessVersion, error)
func (s *Service) Validate(ctx context.Context, orgID, userID int64, defID, versionID string) (BusinessVersion, error)
func (s *Service) Simulate(ctx context.Context, orgID, userID int64, defID, versionID, sampleJSON string) (SimulationResult, error)
func (s *Service) Publish(ctx context.Context, orgID, userID int64, defID, versionID string) (BusinessDefinition, BusinessVersion, error)
func (s *Service) CreateRecord(ctx context.Context, orgID, userID int64, defID, entityKey, rawDataJSON string) (Record, error)
func (s *Service) UpdateRecord(ctx context.Context, orgID, userID int64, id string, expectedVersion int64, rawDataJSON string) (Record, error)
func (s *Service) ApplyTransition(ctx context.Context, orgID, userID int64, id string, expectedVersion int64, action, rawDataJSON string) (Record, error)
func (s *Service) GetDefinition(ctx context.Context, orgID, userID int64, defID string) (BusinessDefinition, error)
func (s *Service) ListDefinitions(ctx context.Context, orgID, userID int64, limit int) ([]BusinessDefinition, error)
func (s *Service) GetVersion(ctx context.Context, orgID, userID int64, versionID string) (BusinessVersion, error)
func (s *Service) ListVersions(ctx context.Context, orgID, userID int64, defID string) ([]BusinessVersion, error)
func (s *Service) GetRecord(ctx context.Context, orgID, userID int64, id string) (Record, error)
func (s *Service) ListRecords(ctx context.Context, orgID, userID int64, defID string, limit int) ([]Record, error)
func (s *Service) ListRecordEvents(ctx context.Context, orgID, userID int64, recordID string, limit int) ([]RecordEvent, error)
```

### 4.1 严格解码与纯函数校验（封闭词汇表，无代码执行）

- **唯一 JSON 入口（B-03）**：
  - `ParseDefinition(raw []byte) (Definition, error)`：`len(raw) > MaxJSONBytes` 返回 `ErrInputTooLarge`；`json.NewDecoder(bytes.NewReader(raw))` + `DisallowUnknownFields()` + `Decode(&d)`；检查无尾随数据；随后调用 `ValidateDefinition(d)`。拒绝 `script`/`expr`/`code` 等任何未知字段；
  - `ParseRecordData(raw []byte) (map[string]any, error)`：同样限长，解码为 `map[string]any` 并使用 `json.Decoder.UseNumber()`；禁止 `null`/数组等非对象根与尾随数据；因 `DisallowUnknownFields` 对 map 无效，**未知字段由 `ValidateRecord` 按 `Fields` 精确白名单拒绝**（含 `script`/`expr`/`code`）；
  - canonical JSON = `json.Marshal(Definition)`（DTO tag 确定性），`checksum = sha256` 小写 hex；Service 写入时传入 canonical+checksum，Store 校验一致性；读取时重算校验，不一致返回 `ErrChecksumMismatch`。
- `ValidateDefinition(d Definition) error`：
  - `Definition.Name`、`Field.Name`、`Rule.ID`、`Transition.Action` 与所有 `Lifecycle.States` 统一 `^[a-z][a-z0-9_-]{0,63}$`，无重复名；
  - `Field.Type ∈ {string,number,boolean,datetime,enum}`；`enum` 需非空 `Enum` 且无重复；`maxLength` 仅 string 且 >0；`min`/`max` 仅 number 且 `min<=max`；
  - **Rule↔Field 精确一致性表（B-06）**：`required` ↔ `Field.Required==true`；`range` ↔ `Min!=nil && Max!=nil` 且 Field.Type==number；`enum` ↔ `len(Enum)>0` 且 Field.Type==enum；`max_length` ↔ `MaxLength>0` 且 Field.Type==string；拒绝重复 `Rule.ID` 与重复 `(Field,Kind)`；
  - `Lifecycle.Initial ∈ States`，`States` 非空无重复；每条 `Transition.From/To ∈ States`、同 `(From,Action)` 唯一；`GuardField` 若非空必须存在于 `Fields`，且 `GuardValue` 与字段类型兼容（string/number/boolean/enum 对应）；不接受任何代码/表达式字段。
- `ValidateRecord(d Definition, data map[string]any) error`：拒绝未知字段；按 `Fields` 校验类型（number 接受 JSON 数字，datetime 接受 RFC3339）、`required`、枚举、长度、min/max 与规则；不执行表达式。
- `ResolveTransition(d Definition, currentState, action string, data map[string]any) (nextState string, err error)`：查 `(From=currentState, Action=action)`；若存在 `GuardField`，要求 `data[GuardField]` 存在并与 `GuardValue` 规范化深比较相等（B-06：JSON 数字按 `float64` 归一，字符串/布尔/数组/对象按 canonical `json.Marshal` 深比较，缺失键或类型不匹配返回 `ErrInvalidTransition`）；否则 `ErrInvalidTransition`。
- `Simulate(d Definition, sampleJSON string) (SimulationResult, error)`：`ParseDefinition` 校验作为 `DefinitionErrors`；若 `sampleJSON != ""` 则 `ParseRecordData` + `ValidateRecord` 作为 `RecordErrors`；可达性 BFS **仅按结构转换边**（忽略 Guard）从 `Initial` 遍历，输出 `ReachableStates`/`UnreachableStates`；若提供 sample，统计 `GuardBlockedTransitions`（存在 GuardField 且 sample 中该字段与 GuardValue 不相等的边数）；`Valid = len(DefinitionErrors)==0 && len(RecordErrors)==0`；纯函数无副作用。

### 4.2 状态机、并发与事件（B-04）

- **版本演进闭环（B-07）**：`CreateDraft` 创建父定义(status=draft) + v1(draft) + `current_version_id=v1`；`SaveDraft` 在父定义 `draft|published` 状态下单事务插入 `version=MAX+1` 的 `draft` 版本、仅将 `current_version_id` 指向新版本、**不改 `published_version_id` 与 `status`**、写 `business.draft_saved` 事件（草稿窗口内记录仍按 `published_version_id` 解析，无歧义）；`Validate` 将 `draft` 版本置 `validated` 并写 `business.definition_validated`；`Publish` 要求目标版本 `validated` 且属于 `defID`，单事务重校验、将同定义旧 `published`→`superseded`、目标→`published`/`published_at`、更新 `business_definitions.published_version_id=versionID`、`current_version_id=versionID`、`status='published'`、写 `business.definition_published` 事件；已发布/被取代版本的 `definition_json`/`checksum` 不可变，尝试改动返回 `ErrVersionImmutable`。
- **事件矩阵（同事务写入）**：

| 操作 | 表 | type | subject/record | payload |
|---|---|---|---|---|
| CreateDraft | `domain_events` | `business.definition_created` | `business_definition`/defID | `{version:1,name}` |
| SaveDraft | `domain_events` | `business.draft_saved` | `business_version`/versionID | `{version,checksum}` |
| Validate | `domain_events` | `business.definition_validated` | `business_version`/versionID | `{checksum}` |
| Publish | `domain_events` | `business.definition_published` | `business_version`/versionID | `{version,checksum,previousVersionId}` |
| InsertRecord | `business_events` | `record.created` | recordID | `{}` + `to_state` |
| UpdateRecord | `business_events` | `record.updated` | recordID | `{}` + `from_state/to_state` |
| ApplyTransition | `business_events` | `record.transitioned` | recordID | `{action}` + `from_state/to_state` |
- 记录写入**仅允许当前发布版本**：
  - `InsertRecord`：Store 强制 `initialState = currentDefinition.Lifecycle.Initial`（不接受调用方任意 state），校验 `entity_key` 唯一与 `ValidateRecord`，写 `record.created` 事件；
  - `UpdateRecord`：**只更新 `data_json`，state 不变**，SQL 条件 `WHERE id=? AND org_id=? AND user_id=? AND version=? AND state=?`，`expectedVersion` 不匹配返回 `ErrVersionConflict`，校验新数据并写 `record.updated` 事件；**Store 不接受任意目标 state**；
  - `ApplyTransition`：Store 原子事务读取记录与当前发布版本，调用 `ResolveTransition` 校验 `(from,action,guard)` 与 `ValidateRecord`，按 `WHERE id=? AND version=? AND state=?` 条件更新 `state`/`data_json`/`version+1`，写 `record.transitioned`（含 `from_state`/`to_state`）事件；守卫失败或版本冲突不写事件。
- 事件边界：定义生命周期写 `domain_events`（SubjectType=`business_definition` 或 `business_version`，见事件矩阵），记录级写 `business_events`，与状态变更同事务；不重复写。

## 5. Server 装配与 `dbBusinessStore`（B-05）

- `*db.DB` 已占用 `CreateDraft`/`Publish`/`GetVersion`（P2-1 workflow Store），因此在 `internal/db/business_objects.go` 定义包装类型：
  ```go
  type dbBusinessStore struct { d *DB }
  func NewBusinessStore(d *DB) business.Store { return &dbBusinessStore{d: d} }
  // 底层 DB 方法命名 BusinessCreateDraft / BusinessInsertVersion / BusinessMarkValidated / BusinessPublish /
  // BusinessGetDefinition / BusinessListDefinitions / BusinessGetVersion / BusinessListVersions /
  // BusinessInsertRecord / BusinessUpdateRecord / BusinessApplyTransition /
  // BusinessGetRecord / BusinessListRecords / BusinessListRecordEvents
  var _ business.Store = (*dbBusinessStore)(nil)
  ```
- `Server.business *business.Service`：`newWithDeps` 中 `business.NewService(db.NewBusinessStore(s.db), s.db != nil)`；`&Server{}` 字面量 nil-safe（返回 `ErrDisabled`）。
- P3-1 不新增 HTTP 路由/前端，也不接入 chat/job/pipeline 调用路径；Service 层与 SQLite 真实边界由测试验证，供 P3-2 Builder 产出草案后调用。
- 不改 `internal/pipeline`、`internal/workflow`、`internal/profile`、`internal/pattern`、`internal/plugin`、`internal/agent`、`internal/capability`、`internal/core`、`go.mod`。

## 6. E2E Schema 与文件边界

- 同提交更新 `e2e_schema_digest.go`（Entries 76、UpFiles 38，重算 Bytes/SHA/Manifest/Confusable）、`e2e_bootstrap.go`（FinalVersion 38、名称清单、注释）、`migration_baseline_test.go`（三表与关键列）。
- 新增：`internal/db/migrations/000038_business_objects.{up,down}.sql`、`internal/db/business_objects.go`、`business_objects_test.go`、`internal/business/{definition.go,store.go,service.go}` 与同名测试、`internal/server/business_adapter.go`、`business_adapter_test.go`。
- 修改：`internal/server/{app.go,server.go}`、`internal/db/{e2e_schema_digest.go,e2e_bootstrap.go,migration_baseline_test.go}`、`CHANGELOG.md`、治理文档。

## 7. 测试设计

| ID | 场景与断言 |
|---|---|
| T1 | 迁移 000038 + E2E schema 38（Entries 76、UpFiles 38、FinalVersion 38）与基线/E2E 必跑 |
| T2 | `ParseDefinition`/`ValidateDefinition`：合法定义、封闭字段/规则/动作词汇、`script`/`expr`/`code`/尾随字段与超大输入拒绝、非法初始/转换/守卫、重复名、Rule↔Field 一致性、canonical checksum |
| T3 | `ParseRecordData`/`ValidateRecord`/`ResolveTransition`/`Simulate`：类型/必填/枚举/范围/长度、未知字段、GuardValue 规范化深比较（1 vs 1.0/类型不匹配/缺失键）、非法动作、`SimulationResult` 可达性与 GuardBlocked 计数、无副作用 |
| T4 | Store/Service SQLite：CreateDraft→Validate→Publish→SaveDraft(v2) 草稿窗口（断言 `published_version_id` 不变且记录仍可读）→Validate→Publish(v2)（`published_version_id`/`current_version_id` 均切 v2、旧版 `superseded`）；旧记录按 v2 校验与 entity_key 唯一作用域、发布不可变、记录创建/仅数据更新/原子转换、跳过守卫与版本冲突不写事件、owner 隔离、事件矩阵与同事务 |
| T5 | 可替换性：fake Store/禁用服务 nil-safe、`dbBusinessStore` 编译断言，真实 SQLite 保留；无新路由/依赖 |
| T6 | 全量相关 `go test -tags sqlite_fts5`、`-race`、build、vet、烟测（schema 38）+ 10.1 模板测试报告 + §8 执行报告 |

## 8. 风险与回滚

| 风险 | 影响 | 缓解 |
|---|---|---|
| 伪装声明式定义注入脚本 | 任意代码执行 | 封闭枚举 + `DisallowUnknownFields` + 无表达式求值 |
| 迁移改变摘要 | E2E 失败 | §6 同提交重算并全量验证 |
| 并发记录覆盖 | 业务状态丢失 | `expectedVersion` 乐观并发 + 事务 |
| 过宽状态流转 | 业务不变量破坏 | 显式转换表 + 守卫相等比较 |

**回滚**：撤销新增文件与 `Server.business` 装配、迁移 `000038.down.sql`，恢复 E2E 摘要至 37；无历史数据兼容负担。

## 9. 待确认

无（设计审查先进行，实施另授权）。
