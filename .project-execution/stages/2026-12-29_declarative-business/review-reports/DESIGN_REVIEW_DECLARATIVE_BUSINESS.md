# 声明式业务对象引擎（P3-1）详细设计 V1 独立设计审查报告

## 首屏摘要（面向人）

- **一句话结论**：**FAIL**。方向（声明式字段/规则/状态机 + 版本化定义 + 纯函数校验 + 无任意代码/表达式）合理，E2E 计数正确（当前 P2-3 基线 `e2e_schema_digest.go:16-21` 74/37、`e2e_bootstrap.go:29` 37，37 up + 37 down；新增 `000038` 一对 → **76/38/38**，DDL 无 BEGIN/COMMIT/IF NOT EXISTS、down 顺序可接受）；`Field`/`Rule`/`Transition`/`Lifecycle`/`Definition` 的 JSON tag 与封闭类型/枚举大体给出。但存在 **6 项 BLOCKING**：**B-01（数据模型/版本身份与记录绑定不闭合）** `business_definitions` 每行是一个版本但没有逻辑 definition ID/`current_version_id`，`business_records.definition_id` 外键指向版本行 `id`，`§首屏:10`/`§4.2:204` 要求记录按“当前发布版本”读写，而 `Publish` 会把旧版本置 `superseded` 后仅允许 `status=='published'` 版本，导致已有记录随版本发布无法更新/唯一性归属不明；`MarkValidated` 的 `defID,versionID` 与 `Publish` 的 `name,versionID` 身份参数也不一致；**B-02（Store/Service 接口与类型不完整）** 多处 `...` 占位（`GetDefinition / ListDefinitions / GetVersion`、`GetRecord / ListRecords ...`、`Service` 全部方法）、`RecordDefinition` 类型未定义、`DomainEvent`/`RecordEvent` 空占位、`UpdateRecord` 的 `expectedVersion` 被声明为 `string` 而 `Record.Version`/DDL 为 `int64`/`INTEGER`、`ApplyTransition` 不在 Store 接口、`Simulate` 无返回签名；**B-03（未知字段拒绝不可执行）** `ValidateDefinition(d Definition)` 接收已解码结构体，普通 `json.Unmarshal` 会静默忽略 `script`/`expr` 等未知字段，`§4.1:194` 只说 `DisallowUnknownFields` “于服务入口”，但 Service 签名/原始 JSON 解码入口未定义，T2“未知字段拒绝”无法通过该纯函数验收；**B-04（记录状态机绕过）** `Store.UpdateRecord` 接收任意 `state`、`InsertRecord` 接收任意 `r.State`，`ApplyTransition` 不在 Store/无 `expectedVersion` 签名，直接调用 Store 或走 `UpdateRecord` 可绕过 `ResolveTransition`/守卫，状态机与乐观并发不闭合；**B-05（db 方法名冲突未处理）** `*db.DB` 已存在 `CreateDraft`/`Publish`/`GetVersion`（`internal/db/workflow_versioning.go:55,207,330`，workflow 签名），business Store 同名方法与 Go 方法集冲突；`§5:210` 提到 `db.NewBusinessStore(s.db)` 但设计未定义 `dbBusinessStore` 包装（参照 P2-3 `dbPluginStore`）；**B-06（纯函数契约/验收不可判定）** `Simulate(d Definition, sample map[string]any)`（`§4.1:199`）无返回类型/结果 DTO，BFS 可达性是否考虑 Guard 未定义；`Field.Name` 正则（`^[a-z][a-z0-9_]{0,63}$`）与 `§4.1:191` 的 `^[a-z][a-z0-9_-]{0,63}$（或字段 …）` 及 `Transition.Action`/`Rule.ID` 注释不一致；`Rule.Kind` 与字段元数据“一致”无精确映射（`Rule` 无阈值字段）、`GuardValue any` 的“JSON 规范比较”未定义（数字 `int`/`float64`、map/slice/null/缺失），T2/T3 断言不可确定。另有 N-01~N-07 非阻断（事件矩阵/append-only、owner/发布状态 Store 校验位置、Publish 单 published 并发/事务、测试缺口等）。当前不可进入实施授权。
- **当前状态**：`DEL-256` 独立设计审查完成（仅静态只读；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；`DEL-255` V1 待修订 V2。
- **用户需要做什么**：要求 Designer 修订 V2 关闭 B-01~B-06，并明确 N-01~N-07：先确定“逻辑定义/版本/记录”关系模型（父表+版本表或定义表 current_version_id，记录绑定规则/发布后记录迁移或固定版本语义），补全 Store/Service/DTO/事件类型完整签名与 `expectedVersion` 类型，定义原始 JSON 严格解码入口（`DisallowUnknownFields`），将 `ApplyTransition`/state 更新收口到事务内并禁止 `UpdateRecord` 改状态，明确 `dbBusinessStore` 包装解决现有 `*DB` 方法名冲突，并固定 `Simulate` 返回、正则、Rule 映射与 GuardValue 比较规则；再提交第 2 轮设计复审。
- **关键要点**：
  1. **事实核对通过**：`e2e_schema_digest.go:16-21` 当前 74/37、`e2e_bootstrap.go:29` FinalVersion 37，迁移文件 37 up/37 down；新增 `000038_business_objects` → Entries 76、UpFiles 38、FinalVersion 38，设计 `§1.1:26`、`§3:103`、`§6:216`、T1 `§7:224` 均正确；DDL down 先删 `business_events`/`business_records` 再 `business_definitions`（records FK 指向 definitions，先子后父）合规。
  2. **B-01 证据**：DDL `§3:50-65` `business_definitions` 主键 `id`、`version`、`status` 每版本一行，无逻辑定义父 ID/`current_version_id`；`§3:68-82` `business_records.definition_id` FK 指向 `business_definitions(id)`、唯一 `(org,user,definition_id,entity_key)`；`§首屏:10`“记录读写校验 owner 与当前发布版本”、`§4.2:204`“仅允许 definition.Status == published 的版本”；`§4.2:203` Publish 旧 published→superseded；Store `§4:174` `MarkValidated(..., defID, versionID, ...)` 与 `§4:175` `Publish(..., name, versionID, ...)` 身份参数不一致；`RecordDefinition` 未定义（`§4:173-175` 仅作返回类型出现）。发布 v2 后 v1 记录如何读写、`entity_key` 是否跨版本唯一、record 绑定哪一版本均无定义。
  3. **B-02 证据**：`§4:176` `GetDefinition / ListDefinitions / GetVersion(ctx, orgID, userID, versionID) (RecordDefinition, error)` 混合占位；`§4:179` `GetRecord / ListRecords ...`；`§4:185` Service 方法全部 `...`；`§4:169-170` `DomainEvent`/`RecordEvent` 空占位；`§4:178` `UpdateRecord(ctx, orgID, userID int64, id, expectedVersion, state, dataJSON string, evt RecordEvent)` 将 `expectedVersion` 声明为 `string`，与 `§4:165` `Record.Version int64`、`§3:76` `version INTEGER` 冲突；`ApplyTransition` 仅见于 Service 名（`§4:185`），Store 接口无对应方法。
  4. **B-03 证据**：`§4.1:190` `ValidateDefinition(d Definition) error` 入参为已解码结构；`§4.1:194` 只写“JSON 反序列化使用未知字段拒绝模式 `DisallowUnknownFields` 于服务入口”，但 `§4:185` Service 无签名/原始 `[]byte` 入口，`§4:173` Store `CreateDraft` 只接收 `Definition` 与 `canonicalJSON/checksum`；`json.Unmarshal` 默认忽略未知字段，纯函数无法拒绝 `script`/`expr`/`code`；T2 “未知字段拒绝”（`§7:225`）无调用面。`ValidateRecord(d Definition, data map[string]any)` 的 map 来源/严格解码亦未定义。
  5. **B-04 证据**：`§4:178` `UpdateRecord(..., state, dataJSON string, ...)` 显式接收任意 `state`；`§4:177` `InsertRecord(ctx, r Record, ...)` 接收任意 `r.State`；`§4.2:204` 要求 `ResolveTransition`/`ApplyTransition` 与 `expectedVersion` 乐观并发、仅 published 版本；Store 无 `ApplyTransition`、`InsertRecord` 无定义/owner/published 校验入参；直接调用 Store 或 Service `UpdateRecord` 改 `state` 可绕过 `ResolveTransition`（GuardField/GuardValue）及状态迁移表；`expectedVersion` 在 `ApplyTransition` Service 签名缺失。
  6. **B-05 证据**：`internal/db/workflow_versioning.go:55` `func (d *DB) CreateDraft(...)`、`:207` `func (d *DB) Publish(...)`、`:330` `func (d *DB) GetVersion(...)` 已占用同名方法（workflow 签名）；business `Store`（`§4:172-181`）使用同名 `CreateDraft`/`Publish`/`GetVersion`，Go 无法在 `*DB` 上定义重载；`§5:210` 仅写 `db.NewBusinessStore(s.db)`，`§6:217` 文件清单/`§4` 未定义 `dbBusinessStore` 包装/构造器（P2-3 实施用 `dbPluginStore` 解决同类问题）。
  7. **B-06 证据**：`§4.1:199` `Simulate(d Definition, sample map[string]any)` 无返回类型/结果 DTO，状态可达性（BFS）是否以 Guard 过滤未说明；`§4:122` `Field.Name` 注释 `^[a-z][a-z0-9_]{0,63}$`、`§4:139` `Transition.Action` `^[a-z][a-z0-9_]{0,63}$`、`§4:132` `Rule.ID` `^[a-z][a-z0-9_-]{0,63}$`、`§4:152` `Definition.Name` `^[a-z][a-z0-9_-]{0,63}$`，而 `§4.1:191` 写“`Name` 与 `Field.Name`/`Rule.ID`/`Transition.Action` 严格正则 `^[a-z][a-z0-9_-]{0,63}$`（或字段 `^[a-z][a-z0-9_]{0,63}$`）”，同一标识符规则多处冲突；`§4:133` Rule 注释称“均由 Field 元数据推导，存储供审计”，`§4.1:193` “规则与字段元数据一致”无精确映射（`required`/`range`/`enum`/`max_length` 分别要求哪些 Field 字段？Rule 无阈值字段；重复 Rule.ID 是否拒绝？）；`GuardValue any`（`§4:142`）与 `§4.1:198` “JSON 规范比较”未定义数值/对象/数组/null/缺失语义。
  8. **N 摘要**：定义/记录事件矩阵未列出（`business.definition_created/draft_saved/validated/published/superseded` 与 `record.transitioned` 的 Store/Service 写入点）、`business_events` 仅应用层 append-only 未声明、Store 层 owner/published/checksum 校验义务与 `UpdateRecord` 事务没有逐方法说明、`Publish` 并发唯一 published 不变量/`ErrVersionImmutable` 无可触发 API、T1~T6 缺关键失败路径（详见 N-01~N-07）。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-256` |
| Stage | `2026-12-29_declarative-business` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-29 |
| 文档类型 | `DESIGN_REVIEW` |
| 审查对象 | `DEL-255` 声明式业务对象引擎（P3-1）详细设计 V1 |
| 前序决策 | `DEL-254` / `DEC-20261229-016` |
| 上游基线 | `BASELINE-RUNTIME-PLUGINS-V1`（P2-3，E2E schema 37；当前 `e2e_schema_digest.go:16-21` 74/37、`e2e_bootstrap.go:29` 37；37 up/37 down） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer（非 Maintainer/Designer），未参与 P3-1 设计或实施；仅依据只读设计/治理文档与现状源码独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或实施授权。 |
| 本轮结论 | **FAIL**（6 项 BLOCKING：B-01~B-06；N-01~N-07 为 NON-BLOCKING） |

---

## 审查对象版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-29_declarative-business/MANIFEST.md` | V1（登记 `DEL-254` ACCEPTED、`DEL-255` V1 SUBMITTED；`DEL-256` 未登记） |
| 详细设计（受审） | `.../design/DESIGN_DECLARATIVE_BUSINESS.md` | `DEL-255` V1（244 行） |
| 启动决策 | `.../decisions/DECISION_RECORD_BUSINESS_DESIGN_SCOPE.md` | `DEL-254` / `DEC-20261229-016` |
| 重点核对源码 | `internal/db/{e2e_schema_digest.go:16-21,e2e_bootstrap.go:29,workflow_versioning.go:55,207,330}`、`internal/workflow/{workflow.go,service.go}`、`internal/server/{app.go,server.go}`、`internal/pipeline/pipeline.go:37-43,78,225-270`、`internal/db/migrations` 计数（37 up/37 down） | 只读 |

---

## 方法与限制

1. **静态只读核对**：逐节对照设计 `§1~§9`（DDL/迁移、DTO tag/封闭枚举、纯函数契约、Store/Service 接口、状态机/事件、Server 装配、T1~T6），核对现状源码的 E2E schema 常量/迁移计数、`*db.DB` 现有方法集、`workflow`/`pipeline` 既有机理。
2. **只读命令**：`sed -n '14,22p' internal/db/e2e_schema_digest.go`、`grep E2EMigrationsFinalVersion internal/db/e2e_bootstrap.go`、`ls internal/db/migrations/*.up.sql|wc -l`（37）、`*.down.sql`（37）、`grep 'func (d *DB) ...' internal/db --include=*.go`（确认 `CreateDraft`/`Publish`/`GetVersion` 冲突）、`git rev-parse --short HEAD`（`d4860d3`）；未运行测试/构建（设计尚未实施），未修改任何文件。
3. **限制**：结论针对 V1 文本的可实现性、数据模型自洽性、纯函数/接口契约与验收可验证性，不验证尚未编写的实现行为。

---

## 发现清单

### B-01（BLOCKING，数据模型/版本身份与记录绑定）：缺少逻辑定义身份/当前版本，记录外键绑定版本行与“当前发布版本”语义冲突

- **证据**：`§3:50-65` `business_definitions` 仅有 `id`（主键）、`version`、`status`（每版本一行）、无逻辑 `definition_id`/`current_version_id`/父表；`§3:68-82` `business_records.definition_id` `FOREIGN KEY ... REFERENCES business_definitions(id)` 指向某一版本行，`UNIQUE(org_id,user_id,definition_id,entity_key)`；`§首屏:10` “记录读写校验 owner 与当前发布版本”；`§4.2:204` “`CreateRecord`/`UpdateRecord`/`ApplyTransition` 仅允许 `definition.Status == "published"` 的版本”；`§4.2:203` `Publish` 将旧 `published` 置 `superseded`；`§4:174` `MarkValidated(..., defID, versionID, ...)` 与 `§4:175` `Publish(..., name, versionID, ...)` 参数身份不一致；`RecordDefinition` 未定义（`§4:173-175` 仅作返回类型）。
- **影响**：发布 v2 后 v1 行变 `superseded`，既有记录 `definition_id` 仍指 v1（或需迁移但未定义），按“仅 published 版本”记录更新/转换会全部失败；若新记录指 v2，则同一 `entity_key` 在 v1/v2 可重复、唯一性失去意义；无法确定记录应绑定“逻辑定义”还是“某个版本”，也未定义记录跨版本迁移/只读规则，T4 版本发布+记录生命周期不可验收。
- **建议**：明确逻辑模型（推荐：父表 `business_definitions` 带 `current_version_id`/status，版本表另存 `version/definition_json/checksum/status`；或单表保留 `definition_id` 逻辑 ID + `version`），`business_records` 增 `definition_id`（逻辑）与可选 `definition_version_id` 并明确记录读取/更新解析当前发布版本还是固定版本；统一 `MarkValidated`/`Publish`/`GetVersion` 身份参数；定义 `Publish` 旧版本 superseded 对既有记录的行为与 `entity_key` 唯一作用域；补 T4 发布 v2 后 v1 记录读写/新记录唯一性断言。

### B-02（BLOCKING，接口/类型不完整与类型错误）：Store/Service 多处 `...` 占位、`RecordDefinition`/事件类型缺失、`expectedVersion` 类型冲突

- **证据**：`§4:176` `GetDefinition / ListDefinitions / GetVersion(ctx, orgID, userID, versionID) (RecordDefinition, error)` 非合法完整接口定义；`§4:179` `GetRecord / ListRecords ...`；`§4:185` `Service` 所有方法 `CreateDraft / Validate / Simulate / Publish / CreateRecord / UpdateRecord / ApplyTransition / GetRecord / ListRecords ...` 无签名/返回；`§4:169-170` `DomainEvent`/`RecordEvent` 空注释占位；`RecordDefinition` 未定义（`§4:173-175` 出现）；`§4:178` `UpdateRecord(ctx context.Context, orgID, userID int64, id, expectedVersion, state, dataJSON string, evt RecordEvent) (Record, error)` 中 `expectedVersion` 为 `string`，与 `§4:165` `Record.Version int64`、`§3:76` `version INTEGER DEFAULT 1` 不一致；Store 无 `ApplyTransition` 方法；`§4.1:199` `Simulate` 无返回类型（另见 B-06）。
- **影响**：接口无法编译/实现；调用方（P3-2 Builder、server 适配、测试 T4/T5）无确定的 Service/Store API；乐观并发 `expectedVersion` 类型无法与 `Record.Version`/SQL INTEGER 对应；`GetDefinition/ListDefinitions/GetRecord/ListRecords` 及事件结构无法编码或断言。
- **建议**：在 `§4` 给出完整可编译的 Go 接口与 DTO（`RecordDefinition`、`DomainEvent`、`RecordEvent` 字段、每个 Service 方法参数/返回/错误）；`expectedVersion` 统一为 `int64`（或明确 string 转换规则与 SQL 映射）；补 `GetDefinition/ListDefinitions/GetRecord/ListRecords` 完整签名/limit/排序/owner 参数；删除所有 `...` 占位并让 T4/T5 引用确定方法名。

### B-03（BLOCKING，安全边界/未知字段拒绝不可执行）：`ValidateDefinition(Definition)` 为纯结构体校验，`DisallowUnknownFields` 无输入解码入口

- **证据**：`§4.1:190` `ValidateDefinition(d Definition) error` 只接收已解码结构体；`§4.1:194` 仅写“JSON 反序列化使用未知字段拒绝模式 `DisallowUnknownFields` 于服务入口”，但 `§4:185` Service 无签名/无原始 JSON 参数，`§4:173` `Store.CreateDraft` 只收 `def Definition, canonicalJSON, checksum string`；`json.Unmarshal` 默认丢弃未知字段，`ValidateDefinition` 无法发现 `script`/`expr`/`code` 等隐藏字段；`ValidateRecord(d Definition, data map[string]any)`（`§4.1:195`）的 `data` 来源/严格解码同样未定义；T2 `§7:225` “未知字段拒绝”无可调用入口。
- **影响**：“拒绝未知字段/防注入隐藏代码字段”的安全声明无法执行与验证；若 P3-2/调用方按普通 `json.Unmarshal` 进 Service，隐藏字段会被静默忽略，测试无法证明拒绝；也影响 canonical 校验基准（先 strict decode 还是 struct marshal）。
- **建议**：明确唯一 JSON 入口，如 `ParseDefinition(raw []byte) (Definition, error)`/`DecodeDefinition`（`json.NewDecoder(bytes.NewReader(raw)); dec.DisallowUnknownFields(); dec.Decode(&d)`，检查尾随数据，规定数字/空值/长度限制）并在 Service `CreateDraft`/`Validate`/`Simulate` 使用；记录数据同样经严格 decoder/map 校验；T2/T3 用原始 JSON（含 `script`/`expr`/`code` 未知字段、尾随数据、重复键/超大输入）断言拒绝；删除/明确“纯 ValidateDefinition 可拒绝未知字段”的不实表述。

### B-04（BLOCKING，状态机/乐观并发绕过）：`UpdateRecord` 接收任意 `state`，`ApplyTransition` 不在 Store，直接 Store 可绕过转换表/守卫

- **证据**：`§4:178` `UpdateRecord(..., id, expectedVersion, state, dataJSON string, evt RecordEvent)` 接受任意 `state`；`§4:177` `InsertRecord(ctx, r Record, evt RecordEvent)` 接受调用方自带 `r.State`；`§4:172-181` Store 接口无 `ApplyTransition`；`§4:185` `ApplyTransition` 仅作为 Service 名且无签名；`§4.2:204` 要求 `CreateRecord`/`UpdateRecord`/`ApplyTransition` 仅允许 `definition.Status=="published"` 版本、`ResolveTransition` 守卫/转换、`expectedVersion` 乐观并发；`§4.1:197-198` `ResolveTransition` 是纯函数但未规定由 Store 事务内强制执行。
- **影响**：直接调用 Store `UpdateRecord` 或 Service `UpdateRecord` 可将记录 `state` 改成状态机未定义/未经 Guard 的目标，绕过 `ResolveTransition` 与转换表；`InsertRecord` 可写任意初始状态；`ApplyTransition` 无 `expectedVersion`/Store 原子方法，并发与 `record.transitioned` 的 `from_state/to_state` 无法保证；T4/T5 状态机与乐观并发断言不闭合。
- **建议**：将 `UpdateRecord` 限定为只更新 `data_json`（保持 `state` 不变，SQL `WHERE ... AND state=?` 或禁止 state 字段变更）；新增 Store 原子 `ApplyTransition(ctx, orgID,userID,id,expectedVersion,action,dataJSON string,evt RecordEvent)`，在事务内读取当前记录/定义 published+owner、调用/复刻 `ResolveTransition`、按 `expectedVersion` 条件更新并写 `record.transitioned` 事件；`InsertRecord` 强制 `State == Lifecycle.Initial`、校验 definition owner/published/checksum；Service 暴露对应 `ApplyTransition(expectedVersion)` 签名并补“直接改 state 拒绝/守卫失败/版本冲突不写事件”测试。

### B-05（BLOCKING，兼容/可实现性）：`*db.DB` 已占用 `CreateDraft`/`Publish`/`GetVersion`，设计未定义 `dbBusinessStore` 包装

- **证据**：现状 `internal/db/workflow_versioning.go:55` `func (d *DB) CreateDraft(...)`、`:207` `func (d *DB) Publish(...)`、`:330` `func (d *DB) GetVersion(...)`（P2-1 workflow Store 实现）；business `Store` 接口 `§4:172-181` 使用同名 `CreateDraft`/`Publish`/`GetVersion`（签名不同）；Go 不允许 `*DB` 定义同名重载；设计 `§5:210` 提到 `db.NewBusinessStore(s.db)`，但 `§4`/`§6:217` 未定义 `businessStore`/`dbBusinessStore` 包装类型或构造器，`§1.1:28` 仅说 `internal/db/business_objects.go` SQLite Store（P2-3 已用 `dbPluginStore` 包装避免同类冲突）。
- **影响**：若按 `internal/db/business_objects.go` 在 `*DB` 上直接实现 business Store 方法，会与 P2-1 方法名冲突无法编译；若仅靠 `db.NewBusinessStore` 名字隐含包装而未在设计中给出类型/方法映射，实现与测试（T4/T5）无法确定调用面，与 P2-3 既有模式不一致。
- **建议**：在设计中明确 `type dbBusinessStore struct { d *DB }`（或 `NewBusinessStore(d *DB) business.Store`）及底层方法命名（`BusinessCreateDraft`/`BusinessPublish`/`BusinessGetVersion` 等）与接口映射，参照 P2-3 `dbPluginStore`；将包装类型/方法列入 `§4`/`§6` 文件边界并加 `var _ business.Store = (*dbBusinessStore)(nil)` 编译断言/README 说明。

### B-06（BLOCKING，纯函数契约/验收不可判定）：`Simulate` 无返回、标识符正则冲突、`Rule` 映射与 `GuardValue` 比较未定义

- **证据**：
  - `§4.1:199` `Simulate(d Definition, sample map[string]any)` 无返回类型/结果 DTO；只说“返回 ValidateDefinition + ValidateRecord 的静态结果与状态可达性（BFS 从 Initial 可达状态）”，未定义结果结构（errors/warnings/reachable states）、BFS 是否考虑 Guard（GuardField/GuardValue 阻止的转换是否算不可达）、`sample` 缺失/非法时的返回；T3 `§7:226` “状态可达性、无副作用”无断言对象。
  - `§4:122` `Field.Name` 注释 `^[a-z][a-z0-9_]{0,63}$`、`§4:139` `Transition.Action` `^[a-z][a-z0-9_]{0,63}$`、`§4:132` `Rule.ID` `^[a-z][a-z0-9_-]{0,63}$`、`§4:152` `Definition.Name` `^[a-z][a-z0-9_-]{0,63}$`；`§4.1:191` 称“`Name` 与 `Field.Name`/`Rule.ID`/`Transition.Action` 严格正则 `^[a-z][a-z0-9_-]{0,63}$`（或字段 `^[a-z][a-z0-9_]{0,63}$`）”，对 `Field.Name`/`Transition.Action` 是否允许 `-`、`Definition.Name`/`Rule.ID` 是否允许 `_` 存在直接冲突；T2 非法名用例无法确定合法集合。
  - `§4:131-135` `Rule{ID,Kind,Field}` 注释“`required | range | enum | max_length`（均由 Field 元数据推导，存储供审计）”；`§4.1:193` 仅说“规则与字段元数据一致（不引入额外表达式）”，未定义精确映射（如 `Kind=required` 是否要求 `Field.Required=true`、`range` 是否要求 Min/Max 非空、`Rule` 重复 ID/重复 `(Field,Kind)` 是否拒绝、`Rule.Field` 类型与 Kind 匹配）；`ValidateRecord` “按 Fields 检查…与规则”依赖该映射。
  - `§4:142` `GuardValue any` 与 `§4.1:198` “`data[GuardField]` 与 `GuardValue` 严格相等（JSON 规范比较）”未定义 JSON 数字（`int`/`float64`/`1` vs `1.0`）、对象/数组深比较、null/缺失键、类型不匹配（字符串数字 vs 数字）的语义；`ValidateDefinition` 未要求 `GuardValue` 与 `GuardField` 字段类型一致；T3 守卫测试无确定预期。
- **影响**：`Simulate` 结果无法实现/断言；定义校验的合法标识符、Rule 一致性与运行时守卫比较存在多种解释，同一 manifest/record 可能被不同实现接受/拒绝；T2/T3 目的超出可执行断言，P3-2 AI Builder 产物无法稳定校验。
- **建议**：给出 `Simulate` 完整签名与 `SimulationResult` 字段（`valid bool`/`definition_errors`/`record_errors`/`reachable_states`/`unreachable_states`/`guard_blocked_transitions` 等）并明确 BFS 是否按 Guard 过滤；为各标识符给出**唯一**正则（建议 `Definition.Name`/`Field.Name`/`Rule.ID`/`Transition.Action` 均 `^[a-z][a-z0-9_-]{0,63}$` 或统一无连字符，删除“或字段”表述）；定义 `Rule` 与 `Field` 的精确一致性表及重复校验；定义 `GuardValue` 的规范化 JSON 深比较/类型校验规则（建议反序列化后按 JSON 值类型规范比较并在 `ValidateDefinition` 校验 GuardField 类型兼容），补对应 T2/T3 夹具。

---

### N-01（NON-BLOCKING，事件矩阵/append-only）

- **证据**：`§2:45` 只提 `business.definition_published` 等，`§4.2:203-205` 提及 validated/published 与 `record.created`/`record.updated`/`record.transitioned`，但未给出完整事件矩阵（操作→domain_events/business_events 的 type/subject/payload/from_state/to_state/actor/causation；CreateDraft 定义事件类型、Superseded 事件；记录事件在 `InsertRecord`/`UpdateRecord` 的写入点）；`business_events` 仅说“append-only”（`§1.1:28`/`§4.2:205`），未说明是否应用层约定/无 trigger，DDL `§3:84-99` 无 DB 约束；`DomainEvent`/`RecordEvent` 字段未定义（B-02）。
- **建议**：补事件矩阵与 append-only 约定说明（应用层或 trigger）；与 `business_definitions` 版本模型一致定义 subject_id（逻辑定义/版本/记录）与因果链；T4 按矩阵断言事件。

### N-02（NON-BLOCKING，Store 层 owner/published/校验义务）

- **证据**：`§4:172-181` Store 方法签名（`InsertRecord(ctx,r,evt)`、`GetRecord/ListRecords ...` 缺定义）未明确每条方法必须按 `(orgID,userID)` 过滤；`§4.2:204` 要求记录只允许 published 定义、`entity_key` 唯一；`§4.2:206` 要求 Store 写入与读取均校验 checksum，但未列 `GetDefinition/ListDefinitions/GetVersion/GetRecord/ListRecords` 的校验点与错误哨兵（`ErrChecksumMismatch`/`ErrNotFound`/`ErrVersionImmutable`）；`business_records` FK 仅保证 definition 行存在不保证 owner/published。
- **建议**：逐方法列 owner/状态/checksum 校验与事务边界；Store 在事务内验证定义属于 owner 且 status 符合操作，记录读取/更新校验 `definition_id` 归属；补跨 owner/非 published/篡改 checksum 测试。

### N-03（NON-BLOCKING，Publish 并发/唯一 published 不变量与不可变强制）

- **证据**：`§3:50-65` 无部分唯一索引保证 `(org_id,user_id,name)` 至多一个 `status='published'`；`§4.2:203` 只说 Publish 将旧 published→superseded、写事件，未明确同事务/冲突串行化；`§4.2:203` 称“已发布/被取代版本尝试改动返回 `ErrVersionImmutable`”，但 Store/Service 无更新 `definition_json` 的 API（无触发面/测试）；`§4:175` `Publish(..., name, versionID, ...)` 用 name+versionID 而非逻辑 ID。
- **建议**：在 SQLite 事务内按 `(org,user,name)` 串行化/加唯一约束（如部分唯一索引 `WHERE status='published'`）并明确旧 published→superseded 与事件同事务；提供/说明不可变尝试入口或验证 Store 拒绝；补并发 Publish 测试。

### N-04（NON-BLOCKING，定义/记录 DTO 与版本字段细节）

- **证据**：`§4:158-167` `Record` 字段无 JSON tag（内部 DTO 可接受，但若用于测试/外部序列化需明确）；`business_definitions` 无 `created_at/updated_at` 与 `created_by` 的返回 DTO 字段（`RecordDefinition` 未定义）；`§3:50-65` 无 `validated_at`/`current_version_id`；`§3:76` `version DEFAULT 1` 与 `CreateDraft` 如何分配 `MAX+1` 未写；`§4.2:206` canonical JSON `json.Marshal(Definition)` 对 `GuardValue any`/`Min/Max *float64` 的确定性与 `UseNumber` 未说明（与 P2-1/P2-2 同类）。
- **建议**：补 `RecordDefinition`（含状态/时间/版本/checksum）字段与 `version` 分配规则；明确 canonical JSON 数字/`GuardValue` 解码与校验（可复用 `UseNumber`/规范化 map）；非阻断但配合 B-01/B-02 一并明确。

### N-05（NON-BLOCKING，范围/装配）

- **证据**：`§5:210` “`Server.business *business.Service`：`newWithDeps` 中由 `business.NewService(db.NewBusinessStore(s.db), s.db != nil)` 装配；`&Server{}` nil-safe（返回 `ErrDisabled`）”；但 `§4`/`§6` 未定义 Server 侧包装方法/字段（仅 `business_adapter.go` 文件名），`newWithDeps` 装配是否创建 `srv.business`、`&Server{}` 方法如何返回 `ErrDisabled`（需要 Server 方法或调用方判 nil）未明确；P3-1 非目标无 HTTP，可能只需 `srv.business` 字段供后续；无路由/依赖范围声明与 `§1.2` 一致（不改 `internal/pipeline`/`workflow` 等）。
- **建议**：明确 `Server.business` 字段初始化与 nil 入口（如 `businessService()` 辅助返回 `ErrDisabled`）、`business_adapter.go` 内容与 `db.NewBusinessStore` 包装位置；确认不触碰既有模块。

### N-06（NON-BLOCKING，测试 T1~T6 执行性与失败路径缺口）

- **证据**：T1 `§7:224` 计数 38/76/38 正确可执行；T2 `§7:225` “canonical checksum” 未固定向量/非 canonical 拒绝，未知字段 T2 依赖 B-03 未定义解码入口，正则/Rule/GuardValue 断言依赖 B-06；T3 `§7:226` `Simulate` 结果未定义、未列 `GuardValue` 数字/对象/null 用例、未列记录 data 未知字段（JSON decoder）路径；T4 `§7:227` 未列发布 v2 后 v1 记录读写、`UpdateRecord` 改 state 绕过、`ApplyTransition` 守卫/版本冲突事务原子性、直接 Store 跨 owner/published 拒绝、定义 checksum 篡改读取、Publish 并发唯一 published；T5 `§7:228` 仅 fake Store/禁用服务，未列 `dbBusinessStore` 包装/方法名冲突与 `NewBusinessStore(nil)`；T6 `§7:229` 命令清单合理。
- **建议**：按 B-01~B-06 与 N-01~N-05 补可执行断言与夹具，确保测试目的不超出已定义契约。

### N-07（NON-BLOCKING，语义/文档细节）

- **证据**：`§4.1:191` `Field.Name` “或字段 `^[a-z][a-z0-9_]{0,63}$`”与 `§4:122`/`§4:139`/`§4:132` 注释多处不一致（并入 B-06）；`§4.1:192` 未明确 `MaxLength`/`Min`/`Max`/`Enum` 在非对应类型上的拒绝规则（只说“仅用于”）；`§4.1:194` `Lifecycle.States` 是否去重/是否必须可达；`§4.1:195` `ValidateRecord` 未定义 `number` 是仅 `float64`/`int` 接受范围、`datetime` 时区/RFC3339 变体、`maxLength` 对 unicode 字符还是字节；`§4.1:197` `ResolveTransition` 当 `GuardField` 存在但 `GuardValue` 缺失/null/类型不匹配、`data` 缺字段的行为未定；`§4.2:204` `ApplyTransition` Service 签名缺失。
- **建议**：统一并明确类型/边界/错误哨兵/测试用例；与 B-06 一并修订。

---

## 结论与是否可进入实施

- **整体结论**：**FAIL**（6 项 BLOCKING：B-01~B-06；7 项 NON-BLOCKING：N-01~N-07）。
  1. **B-01**：`business_definitions` 每版本一行但无逻辑定义 ID/`current_version_id`，`business_records.definition_id` 外键指向版本行，发布新版本旧版 `superseded` 后记录读写/唯一性/当前发布版本语义冲突；`MarkValidated`/`Publish` 身份参数不一致，`RecordDefinition` 未定义。
  2. **B-02**：Store/Service 多处 `...` 占位、`RecordDefinition`/`DomainEvent`/`RecordEvent` 缺失、`UpdateRecord` `expectedVersion` 为 string 而 `Record.Version`/DDL 为 int、`ApplyTransition` 不在 Store；接口不可编译/实现。
  3. **B-03**：`ValidateDefinition(Definition)` 纯结构体校验无法执行 `DisallowUnknownFields`；无原始 JSON 严格解码入口，未知字段会被 `json.Unmarshal` 静默忽略，安全声明与 T2 不可验收。
  4. **B-04**：`UpdateRecord`/`InsertRecord` 接收任意 `state`、Store 无 `ApplyTransition`/`expectedVersion`，可直接绕过 `ResolveTransition`/守卫/初始状态/转换表。
  5. **B-05**：`*db.DB` 已占用 `CreateDraft`/`Publish`/`GetVersion`（`workflow_versioning.go:55,207,330`），设计未定义 `dbBusinessStore` 包装（参照 P2-3 `dbPluginStore`），直接实现将编译冲突。
  6. **B-06**：`Simulate` 无返回类型/结果 DTO、BFS Guard 语义未定；标识符正则多处冲突；`Rule` 与 `Field` 精确映射及 `GuardValue` `any` JSON 比较规则未定义，T2/T3 不可判定。
- **是否可进入实施**：**否（当前不可进入实施授权）**。需 Designer 修订 V2 关闭 B-01~B-06、明确 N-01~N-07，再提交第 2 轮独立设计审查；**本审查结论不代表用户批准、验收或实施/提交授权**。
- **声明**：本次仅静态审查与只读命令（`sed`/`grep`/`ls`/`git rev-parse`；设计未实施，无测试/构建可运行），未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件 `DESIGN_REVIEW_DECLARATIVE_BUSINESS.md`（`DEL-256`）。Manifest 中 `DEL-256` 的登记与版本号由 Maintainer 后续按治理流程更新。
