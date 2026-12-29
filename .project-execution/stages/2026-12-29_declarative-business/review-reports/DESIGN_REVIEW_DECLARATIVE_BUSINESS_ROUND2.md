# 声明式业务对象引擎（P3-1）详细设计 V2 独立设计审查报告（第 2 轮）

## 首屏摘要（面向人）

- **一句话结论**：**FAIL**。V2 已实质关闭第 1 轮 **B-01~B-06** 的大部分：拆分为逻辑父表 `business_definitions` + 版本表 `business_versions`，记录绑逻辑 `definition_id` 并始终解析 `current_version_id` 当前发布版本（`§3:51-118`、`§4:216-220`、`§4.2:255-258`）；Store/Service 补全了签名、`BusinessDefinition`/`BusinessVersion`/`DomainEvent`/`RecordEvent` DTO、`expectedVersion int64`（`§4:175-234`）；新增 `ParseDefinition`/`ParseRecordData` 严格解码入口（`§4.1:239-242`）；`UpdateRecord` 仅改数据、Store 原子 `ApplyTransition`、`InsertRecord` 强制初始态（`§4.2:255-258`）；`dbBusinessStore` 包装与 `Business*` 方法映射 + 编译断言（`§5:263-272`）；`SimulationResult`、统一标识符正则、Rule↔Field 精确表和 `GuardValue` 规范化比较（`§4:140,199-206,244-250`）。E2E 计数 76/38/38 仍正确（当前基线 74/37/37）。**但存在 1 项新 BLOCKING（B-07）**：**没有创建后续定义版本（v2）的 Store/Service API**——Store 只有 `CreateDraft`/`MarkValidated`/`Publish` 等（`§4:208-222`），Service 只有 `CreateDraft`/`Validate`/`Simulate`/`Publish`/记录方法（`§4:227-234`），没有 `SaveDraft`/`CreateVersion`；`Publish` 也未明确把父表 `business_definitions.current_version_id` 置为目标版本、`status='published'` 及旧 published→superseded 同事务；而 `§3:118` 要求“发布 v2 将旧 published→superseded 后既有记录按 v2 校验”及 T4 `§7:290` “发布 v2 后旧记录…”——场景无法执行/验收。另有 N-01~N-09 非阻断（Service `UpdateRecord` 缺 `expectedState`/`InsertRecord` 缺 `initialState` 的 Store 参数衔接、`ParseRecordData` 对 map 的 `DisallowUnknownFields` 无效及 `null` 根、`Simulate`/`Rule↔Field` 双向语义、Publish 并发唯一 published、事件矩阵/append-only、测试缺口、Manifest 未更新等）。当前不可进入实施授权。
- **当前状态**：`DEL-257` 第 2 轮独立设计审查完成（仅静态只读；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；`DEL-255` V2 待修订 V3。
- **用户需要做什么**：要求 Designer 修订 V3 关闭 **B-07**（补 `CreateVersion`/`SaveDraft` 或明确 `CreateDraft` 对已存在逻辑定义的版本追加语义；明确 `Publish` 事务内 `business_definitions.current_version_id=versionID`、`status='published'`、旧 published→superseded 及父表草稿状态；补 v2 创建/发布/旧记录校验测试），并明确 N-01~N-09；再提交第 3 轮设计复审。
- **关键要点**：
  1. **B-07 证据**：`§4:208-222` Store 无 `CreateVersion`/`SaveDraft`/`InsertVersion`；`§4:227-234` Service 仅有 `CreateDraft`（参数 `rawDefinitionJSON,name,description`，无 defID/version）、`Validate`、`Simulate`、`Publish`、记录方法；`§3:62` 父表 `UNIQUE(org_id,user_id,name)`；`§4.2:254` 只写状态 `draft→validated→published` 与旧 published→superseded，未写父表 `current_version_id`/`status` 更新；`§3:118` 和 T4 `§7:290` 却要求发布 v2 后旧记录按 v2 校验。现有 `CreateDraft` 无“在既有逻辑定义下追加 v2”的语义，`business_versions` 只能由 Store 内部插入但无接口入口。
  2. **B-01 关闭核对**：父表/版本表/记录逻辑 ID/`definition_version_id` 审计/`entity_key` 唯一作用域 `(org,user,definition_id)`/始终解析 `current_version_id` 当前发布版本/发布后旧记录按新版本校验（不符返回 `ErrInvalidRecord`、不自动迁移）均已在 `§3:51-118` 与 `§4.2:255-258` 明确，**按 V2 模型语义关闭**；缺版本创建/current_version 更新归入 B-07。
  3. **B-02 关闭核对**：Store 13 个方法完整签名（`§4:209-221`），Service 8 个主方法完整签名（`§4:227-233`），getter 列表 `§4:234` 明确列出 7 个同签名方法（唯一 `...` 处，符合审查要求允许的显式省略）；`expectedVersion int64`（`§4:217,218,232,233`）与 `Record.Version int64` 一致；`BusinessDefinition`/`BusinessVersion`/`Record`/`DomainEvent`/`RecordEvent`/`SimulationResult` DTO 完整（`§4:175-206`）。**关闭**（Service/Store 参数衔接细节见 N-01）。
  4. **B-03 关闭核对**：`§4.1:239-242` 定义 `ParseDefinition(raw []byte)`（`MaxJSONBytes=64KB`、`DisallowUnknownFields`、无尾随数据、随后 `ValidateDefinition`）与 `ParseRecordData(raw []byte)`（限长、`UseNumber`、禁止非对象根与尾随）；T2 `§7:288` 列 `script`/`expr`/`code`/尾随字段/超大输入拒绝。**关闭**（`ParseRecordData` 的 map 上 `DisallowUnknownFields` 实际不生效、`null` 根与 `json.Number` 归一化见 N-02）。
  5. **B-04 关闭核对**：`§4.2:255-258` `InsertRecord` Store 强制 `initialState=currentDefinition.Lifecycle.Initial` 并校验 `entity_key`/`ValidateRecord`，`UpdateRecord` 只改 `data_json` 且 SQL 条件含 `version`/`state`、`ApplyTransition` 为 Store 原子事务（读记录+当前发布版本→`ResolveTransition`/`ValidateRecord`→条件更新 `state/data/version+1`→`record.transitioned`，守卫失败/版本冲突不写事件）。**关闭**（`Service.UpdateRecord` 缺 `expectedState`、`Store.InsertRecord` 仍带 `initialState` 参数，见 N-01）。
  6. **B-05 关闭核对**：`§5:263-272` 明确 `dbBusinessStore struct{d *DB}`、`NewBusinessStore`、底层 `Business*` 方法命名（`BusinessCreateDraft`…`BusinessListRecordEvents`）与 `var _ business.Store = (*dbBusinessStore)(nil)`；解决 `*DB` 已有 `CreateDraft`/`Publish`/`GetVersion`（源码 `internal/db/workflow_versioning.go:55,207,330`）的方法名冲突。**关闭**。
  7. **B-06 关闭核对**：`SimulationResult`（`§4:199-206`）；`Simulate` 签名与 BFS 规则（`§4.1:250`，结构边忽略 Guard、`GuardBlockedTransitions` 计数、sample 可选、`Valid` 公式）；统一正则 `^[a-z][a-z0-9_-]{0,63}$`（`§4:140,244`）；Rule↔Field 精确表与重复校验（`§4.1:246`）；`GuardValue` float64/canonical JSON 深比较（`§4.1:247,249`）。**关闭**（`Simulate` 的 `DefinitionErrors` 来源措辞、Rule 双向语义等见 N-03）。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-257` |
| Stage | `2026-12-29_declarative-business` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-29 |
| 文档类型 | `DESIGN_REVIEW`（第 2 轮复审） |
| 审查对象 | `DEL-255` 声明式业务对象引擎（P3-1）详细设计 V2 |
| 前序审查 | `DEL-256`（第 1 轮 FAIL：B-01~B-06 + N-01~N-07） |
| 前序决策 | `DEL-254` / `DEC-20261229-016` |
| 上游基线 | `BASELINE-RUNTIME-PLUGINS-V1`（P2-3，E2E schema 37；当前 `e2e_schema_digest.go:16-21` 74/37、`e2e_bootstrap.go:29` 37；37 up/37 down；新增 000038 后 76/38/38 正确） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer（非 Maintainer/Designer），未参与 P3-1 设计或实施；仅依据只读设计/治理文档与现状源码独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或实施授权。 |
| 本轮结论 | **FAIL**（1 项新 BLOCKING：B-07；B-01~B-06 已关闭/实质关闭；N-01~N-09 为 NON-BLOCKING） |

---

## 审查对象版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-29_declarative-business/MANIFEST.md` | 实际内容仍为 V1（`DEL-254` ACCEPTED、`DEL-255` V1 SUBMITTED；无 `DEL-256`/`DEL-257` 行，头部 `Manifest Version：V1`）——与设计 V2 及任务描述“MANIFEST V2”不一致（N-09） |
| 详细设计（受审） | `.../design/DESIGN_DECLARATIVE_BUSINESS.md` | `DEL-255` V2（307 行） |
| 第 1 轮审查报告 | `.../review-reports/DESIGN_REVIEW_DECLARATIVE_BUSINESS.md` | `DEL-256` V1 |
| 启动决策 | `.../decisions/DECISION_RECORD_BUSINESS_DESIGN_SCOPE.md` | `DEL-254` / `DEC-20261229-016` |
| 重点核对源码 | `internal/db/{workflow_versioning.go:55,207,330,e2e_schema_digest.go:16-21,e2e_bootstrap.go:29}`、`internal/server/app.go`、`internal/workflow/{workflow.go,service.go}`、`internal/pipeline/pipeline.go:37-43,225-270`、迁移文件计数 37 up/37 down | 只读 |

---

## 方法与限制

1. **静态只读核对**：逐条比对 `DEL-256` B-01~B-06 与 V2 文本对应处；复核 N-01~N-07；扫描 V2 新增/残留矛盾（版本创建入口、`current_version_id` 更新、Service/Store 参数衔接、ParseRecordData 严格性、Manifest）。
2. **只读命令**：`grep -n '\.\.\.' design/DESIGN_DECLARATIVE_BUSINESS.md`（仅 `§4:234` getter 列表一处）；`sed`/`grep` 核对 `e2e_schema_digest.go:16-21`（74/37）、`e2e_bootstrap.go:29`（37）、迁移计数与 `internal/db/workflow_versioning.go` 的 `CreateDraft/Publish/GetVersion` 方法名冲突点；`git rev-parse --short HEAD`（`d4860d3`）。未运行测试/构建（设计尚未实施），未修改任何文件。
3. **限制**：结论针对 V2 文本的自洽性、可实现性与验收可验证性，不验证尚未编写的实现行为。

---

## B-01~B-06 关闭核对

| 项 | V2 关闭情况 | 证据/残余 |
|---|---|---|
| B-01 逻辑父表+版本表、记录绑逻辑 ID、当前发布版本、v2 旧记录行为、entity_key 唯一 | **模型语义关闭** | `§3:51-118` 父表 `business_definitions(id,current_version_id,status)` + `business_versions(definition_id,version,...)`；`business_records.definition_id` 逻辑 ID、`definition_version_id` 审计；`entity_key` 作用域 `(org,user,definition_id)`；`§3:118` 记录读写始终解析 `current_version_id` 当前发布版本，发布 v2 旧记录保留并按 v2 校验（不符 `ErrInvalidRecord`，不自动迁移）。**但版本创建与 current_version 更新缺失→B-07** |
| B-02 完整可编译 Store/Service、DTO、`expectedVersion int64`、无 `...` 占位 | **关闭** | `§4:208-222` Store 13 方法完整；`§4:227-234` Service 8 主方法完整，`:234` 显式列出 7 个同签名 getter（唯一 `...`，符合允许的显式省略）；`§4:217,218,232,233` `expectedVersion int64`；DTO `BusinessDefinition/BusinessVersion/Record/DomainEvent/RecordEvent/SimulationResult` `§4:175-206`。参数衔接 N-01 |
| B-03 `ParseDefinition`/`ParseRecordData` 严格解码（未知字段、限长、尾随） | **关闭** | `§4.1:239-242` `ParseDefinition(raw []byte)`（`DisallowUnknownFields`、`MaxJSONBytes=64KB`、尾随检查、随后 `ValidateDefinition`）；`ParseRecordData` 限长/`UseNumber`/非对象根/尾随；T2 `§7:288` 列 `script`/`expr`/`code`/尾随/超大拒绝。`ParseRecordData` 对 map 的 `DisallowUnknownFields` 无效/`null` 根见 N-02 |
| B-04 `UpdateRecord` 仅数据、Store 原子 `ApplyTransition`、`InsertRecord` 强制初始态 | **关闭** | `§4.2:255-258`：`InsertRecord` Store 强制 `initialState=Lifecycle.Initial`、唯一键+`ValidateRecord`、`record.created`；`UpdateRecord` 只改 `data_json`、SQL 条件 `version/state`、`ErrVersionConflict`、`record.updated`；`ApplyTransition` Store 事务内读记录+当前发布版本→`ResolveTransition`/`ValidateRecord`→条件更新 `state/data/version+1`→`record.transitioned`，失败/冲突不写事件。Service 参数衔接见 N-01 |
| B-05 `dbBusinessStore` 包装与 `Business*` 映射、编译断言 | **关闭** | `§5:263-272` `type dbBusinessStore struct{d *DB}`、`NewBusinessStore(d *DB) business.Store`、底层 `BusinessCreateDraft`…`BusinessListRecordEvents` 命名、`var _ business.Store = (*dbBusinessStore)(nil)`；规避 `*DB` 已有 `CreateDraft`/`Publish`/`GetVersion`（`internal/db/workflow_versioning.go:55,207,330`） |
| B-06 `SimulationResult`、统一正则、Rule↔Field 映射、GuardValue 深比较 | **关闭** | `§4:140,244` 统一 `^[a-z][a-z0-9_-]{0,63}$`；`§4:199-206,250` `SimulationResult`/`Simulate(d Definition, sampleJSON string)`（结构 BFS 忽略 Guard、`GuardBlockedTransitions`、`Valid`）；`§4.1:246` Rule↔Field 表（`required/range/enum/max_length` 与 `Required/Min&Max/Enum/MaxLength` 对应、重复 `Rule.ID`/`(Field,Kind)` 拒绝）；`§4.1:247,249` `GuardValue` 类型兼容与 float64/canonical JSON 深比较。措辞/双向语义见 N-03 |

---

## 新发现问题（含 N-01~N-09）

### B-07（BLOCKING，版本化闭环缺失）：没有创建后续定义版本（v2）的接口，`Publish` 未定义父表 `current_version_id`/`status` 更新

- **证据**：`§4:208-222` Store 方法仅 `CreateDraft`/`MarkValidated`/`Publish`/`GetDefinition`/`ListDefinitions`/`GetVersion`/`ListVersions`/记录方法；`§4:227-234` Service 仅 `CreateDraft`/`Validate`/`Simulate`/`Publish`/记录方法；无 `CreateVersion`/`SaveDraft`/`AddVersion`/`InsertVersion`；`§3:62` 父表 `UNIQUE(org_id,user_id,name)`，`§4:209` `Store.CreateDraft` 接收 `BusinessDefinition`+`BusinessVersion` 并返回新建结果；`§4.2:254` 只描述版本状态 `draft→validated→published`、旧 `published→superseded`，未明确 `Publish` 在事务内更新 `business_definitions.current_version_id = versionID`、`business_definitions.status='published'`（`§3:57-58`）；而 `§3:118` 与 T4 `§7:290` 要求“发布 v2 后旧记录按 v2 校验 / v2 发布”。
- **影响**：除 v1 外无法创建 v2 版本（`CreateDraft` 对同名父表会撞 `UNIQUE(org,user,name)` 或语义不明），`current_version_id` 无写入路径则记录始终无法解析“当前发布版本”；发布 v2 后旧记录按新版本校验、entity_key 唯一性等 T4 场景无法执行/验收；版本化定义的核心目的（多版本演进）无法实现。
- **建议**：新增 Store `CreateVersion(ctx, orgID,userID, defID string, ver BusinessVersion, evt DomainEvent) (BusinessDefinition, BusinessVersion, error)`（`version=MAX+1`、`status='draft'`、更新父表 `updated_at`）与 Service `SaveDraft`/`CreateVersion(ctx,orgID,userID,defID, rawDefinitionJSON)`（`ParseDefinition` 后写入；定义必须属于 owner）；明确 `Publish` 同事务：目标版本 `published`、旧 `published`→`superseded`、父表 `current_version_id=versionID`/`status='published'`，并写 `business.definition_published` 事件；定义 `CreateDraft` 仅创建新逻辑定义+version 1；补 T4 v2 创建/发布/旧记录校验与 entity_key 唯一性断言。

### N-01（NON-BLOCKING，Service/Store 参数衔接）

- **证据**：Store `UpdateRecord`（`§4:217`）必填 `expectedState string`，但 Service `UpdateRecord`（`§4:232`）只有 `rawDataJSON`，未说明如何取得/传递 `expectedState`（需先 `GetRecord`，并定义并发变化时返回 `ErrVersionConflict` 还是其它）；Store `InsertRecord`（`§4:216`）仍接受 `initialState string`，但 `§4.2:256` 称 Store 强制 `initialState=Lifecycle.Initial`（“不接受调用方任意 state”），而 Service `CreateRecord`（`§4:231`）无 `initialState` 参数；两处参数语义/冗余需统一。
- **建议**：明确 Store `InsertRecord` 去掉 `initialState`（或校验必须等于 `Lifecycle.Initial` 并说明 Service 传值来源）；Store `UpdateRecord` 或在 Store 事务内读取当前 state（推荐，避免 Service 先查后写竞态），或 Service 增 `expectedState`/从 `GetRecord` 获取并定义冲突错误；补直接调 Store/Service 过 stale state 测试。

### N-02（NON-BLOCKING，`ParseRecordData` 严格性细节）

- **证据**：`§4.1:241` 称 `ParseRecordData` “同样限长、`DisallowUnknownFields` 解码为 `map[string]any` 并使用 `json.Decoder.UseNumber()`”；Go `Decoder.DisallowUnknownFields` 仅作用于 struct，对 `map[string]any` 无实际效果（未知字段只能由后续 `ValidateRecord` 按 Definition 拒绝）；根为 `null` 时 Decode 到 map 可得到 nil map 而无错误，与“禁止非对象根”需显式判断；`UseNumber` 产生 `json.Number`，而 `§4.1:248-249` 类型/Guard 比较说 number 按 `float64` 归一，需明确转换点。
- **建议**：`ParseRecordData` 显式检查 `raw` 解出为 JSON object（拒绝 `null`/数组/标量/空）、明确未知字段由 `ValidateRecord` 拒绝（或改为先解为 `json.RawMessage` 再按字段 map 解码）；明确 `json.Number`→`float64` 的位置与精度策略；补 `null` 根/未知字段/非对象根/`UseNumber` 测试。

### N-03（NON-BLOCKING，`Simulate`/Rule 双向语义细节）

- **证据**：`§4.1:250` `Simulate(d Definition, sampleJSON string)` 写“`ParseDefinition` 校验作为 `DefinitionErrors`”，但参数是已解析 `Definition`（应调用 `ValidateDefinition(d)` 收集错误，或改签名接收 raw）；`§4.1:246` Rule↔Field 用“↔”表述（`required ↔ Field.Required==true` 等），未明确是**双向强制**（Field 为 `Required=true`/`Min!=nil&&Max!=nil`/`Enum>0`/`MaxLength>0` 时是否必须存在对应 Rule）还是仅校验已声明的 Rule；`GuardValue` 兼容性（§4.1:247 仅 string/number/boolean/enum，§4.1:249 又提数组/对象比较）与 Field 类型（无数组/对象字段）需统一；`Enum` 值合法性/重复/空串校验未写。
- **建议**：明确 `Simulate` 的 `Definition` 校验来源与错误返回语义；写明 Rule 是双向必需还是可选审计规则及对应 T2 断言；统一 GuardValue 支持的类型与字段类型对应；补 Enum 值校验。

### N-04（NON-BLOCKING，Publish 并发/唯一 published/不可变入口）

- **证据**：`§3:51-80` `business_definitions`/`business_versions` 无部分唯一索引保证同一 `definition_id` 至多一个 `status='published'`；`§4.2:254` 只说旧 published→superseded，未明确同事务/并发串行化（SQLite 写事务可串行，但需说明）；`§3:57` `current_version_id` 无 FK，需 Store 校验同 `definition_id` 存在；`§4.2:254` 称尝试改动已发布版本返回 `ErrVersionImmutable`，但 Store/Service 无修改 `definition_json` 的 API（需说明触发点/或内置检查）；`business_records.definition_version_id` 仅创建时审计，更新/转换后是否刷新未说明。
- **建议**：明确 Publish 事务锁/唯一约束（如部分唯一索引 `WHERE status='published'` 或事务内检查）、`current_version_id` 归属校验、`ErrVersionImmutable` 入口与测试；明确 `definition_version_id` 是否随当前版本更新。

### N-05（NON-BLOCKING，事件矩阵/append-only）

- **证据**：`§4.2:254-259` 提到 `business.definition_validated/published` 与 `record.created/updated/transitioned`，但未给完整事件矩阵（`CreateDraft`/`Publish` 旧 superseded 事件、`record.transitioned` 的 `from_state/to_state/payload/actor/causation`、`DomainEvent`/`RecordEvent` 各字段取值）；`business_events` 仅称“append-only”（`§1.1:28`、`§4.2:259`），未说明是应用层约定还是 DB trigger/约束（DDL `§3:99-114` 无 trigger）。
- **建议**：补事件矩阵（type/subject/payload/actor/causation/事务位置）与 `business_events` append-only 约定；T4/T5 按矩阵断言。

### N-06（NON-BLOCKING，测试 T1~T6 缺口）

- **证据**：T1 `§7:287` 76/38/38 正确可执行；T2 `§7:288` canonical checksum 未固定向量/非 canonical 拒绝、Rule↔Field 双向与正则边界需按 N-03 明确；T3 `§7:289` 未列 `ParseRecordData` 的 `null` 根/`DisallowUnknownFields` map 现实、`json.Number`、`Simulate` 无 sample 分支；T4 `§7:290` 未列 v2 创建 API（B-07）/父表 `current_version_id` 更新/旧 published→superseded 事件、直接 Store `UpdateRecord` 传错 `expectedState`/state 绕过、`ApplyTransition` 守卫/版本冲突事务与事件原子性、owner 跨租户、checksum 篡改读取、`dbBusinessStore` 包装；T5 `§7:291` 仅 fake/compile 断言，未列 `NewBusinessStore(nil)`/Server nil-safe；T6 命令清单合理。
- **建议**：按 B-07 与 N-01~N-05 补可执行断言；避免测试目的超出定义契约。

### N-07（NON-BLOCKING，Server 装配/nil-safe 细节）

- **证据**：`§5:273` “`newWithDeps` 中 `business.NewService(db.NewBusinessStore(s.db), s.db != nil)`；`&Server{}` 字面量 nil-safe（返回 `ErrDisabled`）”；但 `§4`/`§6` 未定义 `Server.business` 字段初始化、`newWithDeps` 在 `s.db == nil` 时 `db.NewBusinessStore(nil)` 包装与 `s.db != nil` 求值顺序，以及 `&Server{}` 下调用方如何得到 `ErrDisabled`（Service 方法 nil receiver/Server 辅助方法未写）；`business_adapter.go` 内容未给出；P3-1 无 HTTP 与 `§1.2:34-38` 非目标一致，无路由/依赖变更声明。
- **建议**：明确 `Server.business` 字段装配、`businessService()` 或 Service 方法 nil-safe 行为、`NewBusinessStore(nil)`/`&Server{}` 测试；保持范围声明。

### N-08（NON-BLOCKING，DTO/模型细节）

- **证据**：`§4:175-198` `BusinessDefinition`/`BusinessVersion`/`Record`/`DomainEvent`/`RecordEvent` 无 JSON tag（内部 DTO 可接受，若被测试/未来 P3-2 序列化需明确）；`§4:185-189` `Record` 未含 `DefinitionVersionID` 更新规则；`§4:168-172` `Definition` 的 `Fields`/`Rules` 带 `omitempty`，`Lifecycle` 无 omitempty；`§4.1:242` canonical `json.Marshal(Definition)` 对 `GuardValue any`（`ParseDefinition` 未 `UseNumber`，数字为 `float64`）与 `Min/Max *float64` 的确定性/校验需与 P2-1/P2-2 同类问题对齐；`§3:51-80` 无 `validated_at`/`current_version_id` FK（见 N-04）。
- **建议**：补 DTO tag/字段说明、canonical 数字策略与 `Record.DefinitionVersionID` 更新语义；非阻断。

### N-09（NON-BLOCKING，治理/Manifest 不一致）

- **证据**：`MANIFEST.md` 实际内容仍为 `Manifest Version：V1`，登记 `DEL-255` Version `V1` Status `SUBMITTED`，无 `DEL-256`（第 1 轮设计审查 `DEL-256` 未登记）/`DEL-257` 行；设计受审文件已是 V2（`§doc:14-16`）；任务描述称 MANIFEST V2，实际文件未更新。
- **建议**：Maintainer 更新 Manifest 版本/交付物行（`DEL-255` V2、`DEL-256` VERIFIED、`DEL-257` NOT_CREATED）；非阻断但影响治理追溯。

---

## 结论与是否可进入实施

- **整体结论**：**FAIL**（1 项新 BLOCKING：B-07；B-01~B-06 已按 V2 文本关闭/实质关闭；N-01~N-09 为 NON-BLOCKING）。
  1. **B-07**：版本化模型缺“创建后续版本（v2）”的 Store/Service API（无 `CreateVersion`/`SaveDraft`/`InsertVersion`，`CreateDraft` 仅接收 `name/description` 且父表 `UNIQUE(org,user,name)`），`Publish` 未明确事务内更新父表 `current_version_id`/`status` 与旧 published→superseded；`§3:118`/T4 的“发布 v2 后旧记录按 v2 校验”不可执行/验收。
  2. **已关闭**：B-01 模型/记录绑定语义（父表+版本表+记录逻辑 ID+current_version_id 解析+entity_key 作用域+v2 旧记录行为）、B-02 完整签名/`expectedVersion int64`/DTO、B-03 严格解码入口、B-04 数据/转换隔离与 Store 原子 `ApplyTransition`、B-05 `dbBusinessStore` 包装/编译断言、B-06 `SimulationResult`/统一正则/Rule↔Field/GuardValue 比较。
  3. **N 项**：N-01 Service/Store 参数衔接（UpdateRecord expectedState/InsertRecord initialState）、N-02 ParseRecordData map 的 DisallowUnknownFields/null/json.Number、N-03 Simulate/Rule 双向/GuardValue 类型、N-04 Publish 并发/current_version FK/ErrVersionImmutable、N-05 事件矩阵/append-only、N-06 测试缺口、N-07 Server nil-safe、N-08 DTO/canonical 细节、N-09 Manifest 未更新。
- **是否可进入实施**：**否（当前不可进入实施授权）**。需 Designer 修订 V3 关闭 B-07 并处理 N-01~N-09，再提交第 3 轮独立设计审查；**本审查结论不代表用户批准、验收或实施/提交授权**。
- **声明**：本次仅静态审查与只读命令（`Read`/`grep`/`sed`/`git rev-parse`；设计未实施，无测试/构建可运行），未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件 `DESIGN_REVIEW_DECLARATIVE_BUSINESS_ROUND2.md`（`DEL-257`）。Manifest 中 `DEL-257` 的登记与版本号由 Maintainer 后续按治理流程更新。
