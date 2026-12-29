# 声明式业务对象引擎（P3-1）详细设计 V4 独立设计审查报告（第 4 轮）

## 首屏摘要（面向人）

- **一句话结论**：**CONDITIONAL PASS**。第 3 轮唯一阻断 **B-08 已关闭**：V4 在 `business_definitions` 增独立 `published_version_id`（`§3:58`），明确记录读写/更新/转换始终解析 `published_version_id`（必须非空且该版本 `status='published'`，`current_version_id` 仅跟踪工作版本、不用于记录解析，`§3:119`、`§4:177`）；`SaveDraft` 只切 `current_version_id`、**不改 `published_version_id` 与 `status`**（`§4.2:263`），草稿窗口内记录继续按旧 published 版本工作；`Publish` 单事务同时更新 `published_version_id=versionID`、`current_version_id=versionID`、`status='published'`，旧 published→`superseded`（`§4.2:263`）；T4 增加 SaveDraft(v2) 草稿窗口断言 `published_version_id` 不变且记录仍可读、Publish(v2) 双指针切换（`§7:310`）。B-01~B-07 保持关闭，E2E 76/38/38 仍正确（当前基线 74/37/37），无新增 BLOCKING。仍有 N-01~N-10 非阻断残余（Service/Store 参数衔接、`Simulate` 措辞、Rule↔Field 双向语义、GuardValue 数组/对象、Publish 并发唯一 published、`business_events` append-only、测试缺口、Server nil-safe、DTO/canonical、Manifest 首屏状态行仍写 V2 待第 2 轮、《dbBusinessStore》方法清单漏 `BusinessInsertVersion` 等），建议实施时落实或随 V5 清理，无需再开设计审查轮次。
- **当前状态**：`DEL-259` 第 4 轮独立设计审查完成（仅静态只读；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；`DEL-255` V4 可进入实施授权流程（授权仍由用户/治理流程决定）。
- **用户需要做什么**：可按治理流程对 `DEL-255` V4 进行实施授权；要求 Designer/Implementer 在实施中处理 N-01~N-10（尤其 Service `UpdateRecord`/`CreateRecord` 与 Store `expectedState`/`initialState` 参数衔接、Publish 并发唯一 published、`BusinessInsertVersion` 包装方法、Manifest 状态同步）。
- **关键要点**：
  1. **B-08 关闭证据**：`§3:57-59` `current_version_id`（工作版本可 draft/published）与 `published_version_id`（记录解析唯一依据）分离；`§3:119` 记录始终解析 `published_version_id`（必须非空且版本 `status='published'`），`current_version_id` 不用于记录解析；`§4:177` `BusinessDefinition` 增 `PublishedVersionID`；`§4.2:263` `SaveDraft` 仅切 `current_version_id`、不改 `published_version_id`/`status`，`Publish` 要求目标 `validated` 且属 `defID`，单事务旧 published→`superseded`、目标 `published`、更新 `published_version_id`/`current_version_id`/`status`；`§7:310` T4 覆盖 CreateDraft→Validate→Publish→SaveDraft(v2) 草稿窗口→Validate→Publish(v2) 与旧记录按 v2 校验。原 `§3:118`/`§4.2:262,274-277` 草稿窗口矛盾已消除。
  2. **B-01~B-07 保持关闭**：父表/版本表/记录逻辑 ID/`entity_key` 作用域与 v2 记录语义（`§3:51-119`）；Store/Service 完整签名、DTO、`expectedVersion int64`（`§4:176-243`，`...` 占位已清除，getter `§4:237-243` 完整）；`ParseDefinition`/`ParseRecordData`（`§4.1:249-250`）；数据/转换隔离与 Store 原子 `ApplyTransition`（`§4.2:275-278`）；`dbBusinessStore` 包装（`§5:283-291`，漏列 `BusinessInsertVersion` 见 N-02）；`SimulationResult`/统一正则/Rule↔Field/GuardValue（`§4:141,200-207,253-258`）；`InsertVersion`/`SaveDraft`/Publish 事务（`§4:211,230`、`§4.2:263`、事件矩阵 `§4.2:265-274`）。
  3. **非阻断残余（N-01~N-10）**：Service `UpdateRecord`（`:235`）无 `expectedState` 而 Store `UpdateRecord`（`:219`）必填，Service `CreateRecord`（`:234`）无 `initialState` 而 Store `InsertRecord`（`:218`）仍带 `initialState`（N-01）；`§5:287-290` 底层 DB 方法清单漏 `BusinessInsertVersion`（N-02）；`§4.1:259` `Simulate` 仍写 `ParseDefinition` 校验但参数是 `Definition`、Rule↔Field 双向语义/GuardValue 数组对象（N-03）；无部分唯一索引保证每定义单个 published、`published_version_id` 无 FK/Store 归属校验（N-04）；`§4.2:279` SubjectType=`business_definition` vs 矩阵 `business_version`、`business_events` append-only 仅约定（N-05）；T4 草稿窗口已补但缺多版本并发/篡改读取/直接 Store 绕过（N-06）；Server nil-safe（N-07）；DTO/canonical（N-08）；`MANIFEST.md:13` 已 `V4` 但 `:6` 首屏状态仍写“V2 待第 2 轮复审”（N-09）；测试报告等细节（N-10）。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-259` |
| Stage | `2026-12-29_declarative-business` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-29 |
| 文档类型 | `DESIGN_REVIEW`（第 4 轮复审） |
| 审查对象 | `DEL-255` 声明式业务对象引擎（P3-1）详细设计 V4 |
| 前序审查 | `DEL-256`（FAIL：B-01~B-06）、`DEL-257`（FAIL：B-07）、`DEL-258`（FAIL：B-08） |
| 前序决策 | `DEL-254` / `DEC-20261229-016` |
| 上游基线 | `BASELINE-RUNTIME-PLUGINS-V1`（P2-3，E2E schema 37；当前 `e2e_schema_digest.go:16-21` 74/37、`e2e_bootstrap.go:29` 37；37 up/37 down；新增 000038 后 76/38/38 正确） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer（非 Maintainer/Designer），未参与 P3-1 设计或实施；仅依据只读设计/治理文档与现状源码独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或实施授权。 |
| 本轮结论 | **CONDITIONAL PASS**（0 项 BLOCKING；B-08 已关闭；B-01~B-07 保持关闭；N-01~N-10 为 NON-BLOCKING 实施期修正项） |

---

## 审查对象版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-29_declarative-business/MANIFEST.md` | 交付物行 `DEL-255` V4 SUBMITTED、`DEL-256`~`DEL-258` VERIFIED、`DEL-259` NOT_CREATED；`Manifest Version：V4`（`:13`），但首屏状态 `:6` 仍写“V2 待第 2 轮复审”（N-09） |
| 详细设计（受审） | `.../design/DESIGN_DECLARATIVE_BUSINESS.md` | `DEL-255` V4（327 行） |
| 第 1~3 轮审查报告 | `.../review-reports/DESIGN_REVIEW_DECLARATIVE_BUSINESS.md`、`..._ROUND2.md`、`..._ROUND3.md` | `DEL-256`~`DEL-258` |
| 启动决策 | `.../decisions/DECISION_RECORD_BUSINESS_DESIGN_SCOPE.md` | `DEL-254` / `DEC-20261229-016` |
| 重点核对源码 | `internal/db/{workflow_versioning.go:55,207,330,e2e_schema_digest.go:16-21,e2e_bootstrap.go:29}`、`internal/server/app.go`、`internal/workflow/{workflow.go,service.go}`、`internal/pipeline/pipeline.go:37-43,225-270`、迁移文件计数 37 up/37 down | 只读 |

---

## 方法与限制

1. **静态只读核对**：逐条核对 `DEL-258` B-08 与 V4 的 `published_version_id`/`current_version_id`/`SaveDraft`/`Publish`/T4 修订；复核 B-01~B-07 与 N-01~N-10；扫描 V4 中 Manifest 版本/状态、事件矩阵、Service/Store 签名及残留矛盾。
2. **只读命令**：本轮仅使用只读 `Read` 核对 Manifest、设计 V4 与源码（未运行测试/构建：设计尚未实施、无实现可验证；未修改任何文件）。
3. **限制**：结论针对 V4 文本自洽性、可实现性与验收可验证性，不验证尚未编写的实现行为。

---

## B-08 关闭核对

| 核对项 | V4 证据 | 结论 |
|---|---|---|
| 父表独立 `published_version_id` | `§3:51-64` `business_definitions` 新增 `published_version_id TEXT NOT NULL DEFAULT ''`（记录解析唯一依据），`current_version_id` 注释为工作版本（可 draft/published）；`§4:176-180` `BusinessDefinition` 增 `PublishedVersionID` | 通过 |
| 记录解析唯一依据 | `§3:119` 记录读写/更新/转换始终解析 `published_version_id`（必须非空且该版本 `status='published'`；`definition_version_id` 仅创建时审计；`current_version_id` 不用于记录解析；发布 v2 后既有记录按 `published_version_id=v2` 校验，不符 `ErrInvalidRecord`，不自动迁移） | 通过 |
| `SaveDraft` 不改 `published_version_id`/`status` | `§4.2:263` 单事务插入 `version=MAX+1` draft 版本、仅切 `current_version_id` 指向新版本、**不改 `published_version_id` 与 `status`**、写 `business.draft_saved`；草稿窗口记录仍按 `published_version_id` 解析 | 通过 |
| `Publish` 更新双指针 | `§4.2:263` 目标须 `validated` 且属于 `defID`；单事务重校验、旧 `published`→`superseded`、目标→`published`/`published_at`、更新 `published_version_id=versionID`、`current_version_id=versionID`、`status='published'`、写 `business.definition_published` | 通过 |
| 草稿窗口测试断言 | T4 `§7:310` `CreateDraft→Validate→Publish→SaveDraft(v2)` 草稿窗口断言 `published_version_id` 不变且记录仍可读，`Validate/Publish(v2)` 后 `published_version_id`/`current_version_id` 均切 v2、旧版 `superseded`、旧记录按 v2 校验与 entity_key 唯一范围 | 通过 |
| 是否引入新阻断 | `§3:119`/`§4.2:263`/T4 与 `current_version_id` 工作版本语义一致；`published_version_id` 在首次 Publish 前为空时记录仅允许 published 版本（Store 按 `§3:119` 返回错误，实施需补测试，非阻断）；无新 BLOCKING | 通过 |

- **B-08 结论**：**已关闭**。

---

## 复核 B-01~B-07 与 N-01~N-10

| 项 | V4 状态 | 证据/残余 |
|---|---|---|
| B-01 | 保持关闭 | `§3:51-119` 父表/版本表/记录逻辑 ID/`entity_key` 作用域/记录解析 `published_version_id`；`§4.2:263` Publish v2 旧记录按 v2 校验 |
| B-02 | 保持关闭 | `§4:209-243` Store/Service 完整签名，无 `...` 占位（getter `:237-243` 全列）；`expectedVersion int64`（`:219-220,235-236`）；DTO `§4:176-207`；N-01 参数衔接仍余 |
| B-03 | 保持关闭 | `§4.1:249-250` `ParseDefinition` 严格解码（`DisallowUnknownFields`/64KB/尾随）；`ParseRecordData` 明确 map 未知字段由 `ValidateRecord` 按 Fields 拒绝、禁止 `null`/数组根/尾随、`UseNumber` |
| B-04 | 保持关闭 | `§4.2:275-278` `InsertRecord` 强制初始、`UpdateRecord` 仅数据（SQL version/state）、`ApplyTransition` Store 原子事务/守卫/事件，失败不写事件 |
| B-05 | 保持关闭 | `§5:283-291` `dbBusinessStore`/`NewBusinessStore`/`Business*` 命名/编译断言；底层 DB 方法清单漏 `BusinessInsertVersion`（N-02） |
| B-06 | 保持关闭 | `§4:141,200-207,253-258` `SimulationResult`、统一正则、Rule↔Field 表、GuardValue 深比较；`Simulate` 措辞/Rule 双向/GuardValue 数组见 N-03 |
| B-07 | 保持关闭 | `§4:211,230` `InsertVersion`/`SaveDraft`；`§4.2:263` 版本演进与 Publish 事务；事件矩阵 `§4.2:265-274`；T4 `§7:310` v2 链路；B-08 修复后闭环 |
| N-01 | 未处理 | `§4:235` Service `UpdateRecord` 无 `expectedState`，Store `§4:219` 必填；`§4:234` Service `CreateRecord` 无 `initialState`，Store `§4:218` 仍带 `initialState`（`§4.2:276` 又称 Store 强制初始态）；Service 取值/竞态语义未写明 |
| N-02 | 部分处理 | `ParseRecordData` 语义已修正（`§4.1:250`）；`§5:287-290` 底层 DB 方法清单未列 `BusinessInsertVersion`（Store 新增 `InsertVersion` 包装需要）；`UseNumber`→`float64` 归一转换点未明 |
| N-03 | 未处理 | `§4.1:259` 仍写“`ParseDefinition` 校验作为 `DefinitionErrors`”但参数为已解析 `Definition`；Rule↔Field `↔` 反向必需语义未明；`§4.1:256` GuardValue 兼容仅 string/number/boolean/enum 与 `:258` 提及数组/对象比较不一致；Enum 值校验未明 |
| N-04 | 未处理 | `business_versions` 无部分唯一索引保证每 `definition_id` 至多一个 `published`（`§3:67-81`）；`published_version_id`/`current_version_id` 无 FK/Store 归属校验；`ErrVersionImmutable` 无具体触发 API；`definition_version_id` 更新语义未定 |
| N-05 | 未处理 | `§4.2:279` 定义生命周期 `SubjectType=business_definition` 与矩阵 SaveDraft/Validate/Publish `business_version`（`:269-271`）不一致；`business_events` append-only 仅约定（无 trigger/限制） |
| N-06 | 部分处理 | T4 `§7:310` 已补 SaveDraft 草稿窗口/双指针断言；仍缺多版本并发 `SaveDraft`/Publish 唯一 published、`published_version_id=''` 首次发布前记录拒绝、Service/Store stale `expectedState`、checksum 篡改读取、`NewBusinessStore(nil)`、canonical 固定向量/非 canonical 拒绝 |
| N-07 | 未处理 | `§5:293` 仅一句 `Server.business`/`newWithDeps`/nil-safe；`&Server{}` 调用方如何得 `ErrDisabled`、`db.NewBusinessStore(nil)`、`business_adapter.go` 内容未定义 |
| N-08 | 未处理 | `BusinessDefinition`/`BusinessVersion`/`Record` 等无 JSON tag；`Record.DefinitionVersionID` 更新规则、`Definition` canonical 对 `GuardValue`/`Min/Max` 数字策略未明 |
| N-09 | 部分处理 | `MANIFEST.md:13` 已 `Manifest Version：V4`、交付物行 `DEL-255` V4；但 `:6` 首屏状态仍写“已修订 V2（`DEL-255` V2）…待第 2 轮复审”，未同步 V4/待第 4 轮复审（文案残留） |
| N-10 | 未处理 | `§4.2:269-271` 矩阵与 `§4.2:279` SubjectType 不一致；`§4.1:259` `Simulate` 措辞；`§5:287-290` 方法清单漏项（并入 N-02/N-03/N-05） |

---

## 新发现问题

- **无新增 BLOCKING**。V4 对 B-08 的指针拆分（`current_version_id` 工作版本 / `published_version_id` 记录解析唯一依据）与 `SaveDraft`/`Publish` 语义自洽，`§3:119`/`§4.2:263`/T4 `§7:310` 相互一致；E2E 76/38/38 仍正确（当前基线 74/37/37，新增 1 对迁移）。
- 既有 N-01~N-10 非阻断残余保持（见上表）；其中建议实施前/实施中优先处理 N-01（Service/Store `expectedState`/`initialState` 衔接）、N-04（Publish 并发/唯一 published/指针 FK）、N-02（`BusinessInsertVersion` 包装方法）、N-09（Manifest 首屏状态行文案更新）。

---

## 结论与是否可进入实施

- **整体结论**：**CONDITIONAL PASS**。
  - **BLOCKING：0 项**。B-08 已关闭：父表独立 `published_version_id`（`§3:58`）、记录始终解析 `published_version_id`（`§3:119`、`§4:177`）、`SaveDraft` 不改 `published_version_id`/`status`（`§4.2:263`）、`Publish` 单事务更新双指针与旧 `superseded`（`§4.2:263`）、T4 草稿窗口断言（`§7:310`）；B-01~B-07 保持关闭；E2E 76/38/38 正确。
  - **NON-BLOCKING**：N-01~N-10（Service/Store 参数衔接、`BusinessInsertVersion` 方法清单、`Simulate`/Rule/GuardValue 细节、Publish 并发与指针 FK、事件 SubjectType/append-only、测试缺口、Server nil-safe、DTO/canonical、Manifest 首屏状态行残留文案等）。
- **是否可进入实施**：**可进入实施授权流程**（设计层面无阻断；条件为实施中落实 N-01~N-10，尤其 Service/Store 参数衔接与 `BusinessInsertVersion` 包装、Publish 并发唯一 published/指针校验、Manifest 文案同步；无需再开设计审查轮次）。是否批准实施仍由用户/治理流程决定，**本审查结论不代表用户批准、验收或实施/提交授权**。
- **声明**：本次仅静态审查（只读 `Read`；设计尚未实施、无测试/构建可运行），未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件 `DESIGN_REVIEW_DECLARATIVE_BUSINESS_ROUND4.md`（`DEL-259`）。Manifest 中 `DEL-259` 的登记与版本号由 Maintainer 后续按治理流程更新。
