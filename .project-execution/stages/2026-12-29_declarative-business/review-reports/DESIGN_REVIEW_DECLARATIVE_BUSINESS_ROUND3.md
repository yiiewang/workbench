# 声明式业务对象引擎（P3-1）详细设计 V3 独立设计审查报告（第 3 轮）

## 首屏摘要（面向人）

- **一句话结论**：**FAIL**。第 2 轮唯一阻断 **B-07 的指定修订项已补充**：新增 Store `InsertVersion`（`§4:210`）与 Service `SaveDraft`（`§4:229`），`§4.2:262` 明确 `CreateDraft`/`SaveDraft`（`MAX+1`、`current_version_id`、父状态）/`Validate`/`Publish`（目标 `validated`、旧 `published→superseded`、父 `current_version_id`/`status='published'`、校验与事件同事务）；事件矩阵 `§4.2:263-273` 补全 `business.definition_created/draft_saved/definition_validated/definition_published` 与 `record.*`；T4 `§7:309` 增加 CreateDraft→Validate→Publish→SaveDraft(v2)→Validate→Publish(v2) 链路。`ParseRecordData` 未知字段语义、Service getter 完整签名也已修正（`§4:236-242`、`§4.1:249`），B-01~B-06 保持关闭。**但 V3 引入 1 项新 BLOCKING（B-08）**：`SaveDraft` 把 `business_definitions.current_version_id` 指向**新 draft 版本**并使父定义 `status='draft'`（`§4.2:262`），而 `§3:118` 规定记录读写/更新/转换**始终解析 `current_version_id` 对应的已发布版本**，且 `§4.2:262` 括注“记录仍按当前发布版本解析”、`§4.2:274-277` 记录仅允许当前发布版本——新版本尚未 `Publish` 的期间内 `current_version_id` 指向 draft v2、旧 published v1 仍在但不再被 `current_version_id` 指向，按 `§3:118` 解析不出已发布版本（记录操作会被拒或错误解析），与括注/记录需继续按旧 published v1 工作的要求直接矛盾；需分离“当前工作/草稿版本指针”与“当前发布版本指针”（或记录解析以 `business_versions.status='published'`/`current_version_id` 仅指向 published 且另设 `draft_version_id`），并明确 SaveDraft 期间的记录读写行为与测试。另有 N-01~N-09 非阻断残余（`Service.UpdateRecord` 缺 `expectedState`、`Service.CreateRecord` 缺 `initialState`、Store 仍带 `initialState`、`Simulate` 措辞、Rule↔Field 双向语义、`GuardValue` 数组/对象类型、Publish 并发唯一 published、`business_events` append-only、Server nil-safe、Manifest 实际仍为 V1 等）。当前不可进入实施授权。
- **当前状态**：`DEL-258` 第 3 轮独立设计审查完成（仅静态只读；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；`DEL-255` V3 待修订 V4。
- **用户需要做什么**：要求 Designer 修订 V4 关闭 **B-08**（明确 `current_version_id` 语义与草稿/发布双指针或“按已发布版本解析”的规则；修正 `§3:118`/`§4.2:262,274-277` 矛盾；补 SaveDraft 期间记录操作与 Publish v2 后旧记录的断言），并处理 N-01~N-09；再提交第 4 轮设计复审。
- **关键要点**：
  1. **B-08 证据**：`§4.2:262` `SaveDraft` “插入 `version=MAX+1` 的 `draft` 版本、将 `current_version_id` 指向新版本、父定义 status 置 `draft`……（已发布的旧版本定义/checksum 不变，job/记录仍按当前发布版本解析）”；`§3:118` “记录读写/更新/转换**始终解析 `business_definitions.current_version_id` 对应的已发布版本**”；`§4.2:274-277` 记录只允许当前发布版本；`§3:57-58` 父表仅 `current_version_id`/`status`（draft|published）无独立 published 指针/草稿指针。SaveDraft 后未 Publish 前：`current_version_id=v2(draft)`、v1 仍 published；按 §3:118 查 `current_version_id` 得非 published 版本，记录操作无合法“当前发布版本”，与 §4.2:262 括注“记录仍按当前发布版本解析”冲突。Publish 后 v2 才恢复一致，但草稿编辑窗口被阻断/语义不定。
  2. **B-07 指定项核对通过**：`InsertVersion`（`§4:210`）、`SaveDraft`（`§4:229`）、`§4.2:262` 的 `current_version_id`/`status`/旧 `superseded`/`published_at`/事件同事务说明、事件矩阵 `§4.2:263-273`、T4 `§7:309`；版本 2 创建入口已存在（不再无 API），但上述指针矛盾归 B-08。
  3. **B-01~B-06 保持关闭**：父表+版本表+记录逻辑 ID/`entity_key` 作用域（`§3:51-118`）；Store/Service 完整签名（唯一 `...` 已清除，getter `§4:236-242` 完整，`expectedVersion int64`）；`ParseDefinition`/`ParseRecordData` 严格入口（`§4.1:248-249`；ParseRecordData 已不再声称 map 的 DisallowUnknownFields，明确由 `ValidateRecord` 拒绝未知字段）；数据/转换隔离（`§4.2:274-277`）；`dbBusinessStore` 包装（`§5:282-291`；`BusinessInsertVersion` 未列入底层方法清单，见 N-02）；`SimulationResult`/统一正则/Rule↔Field/GuardValue（`§4:140,199-206,244-257`）。E2E 76/38/38 仍正确（当前基线 74/37/37）。
  4. **N 项残余**：N-01 Service/Store 参数衔接（`Service.UpdateRecord` 无 `expectedState` vs Store `§4:218` 必填；`Service.CreateRecord` 无 `initialState` vs Store `§4:217` 仍带 `initialState`）；N-03 `Simulate` 仍写“`ParseDefinition` 校验作为 DefinitionErrors”但参数是 `Definition`、Rule↔Field 的“↔”双向语义、`GuardValue` 数组/对象与字段类型范围；N-04 无部分唯一索引保证每定义单个 published、`current_version_id` 无 FK/Store 归属校验、`ErrVersionImmutable` 触发 API 未明；N-05 `business_events` append-only 仅约定、`§4.2:278` SubjectType=`business_definition` 与矩阵 `business_version`（`§4.2:268-270`）不一致；N-06 测试缺 SaveDraft 窗口/版本冲突/篡改读取/直接 Store 绕过关卡；N-07 Server nil-safe/装配细节；N-08 DTO/canonical 细节；N-09 Manifest 实际仍为 V1 且状态文字停留在 V2 待第 2 轮复审（`MANIFEST.md:6,13`），与 V3 交付物行（`DEL-255` V3）不一致。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-258` |
| Stage | `2026-12-29_declarative-business` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-29 |
| 文档类型 | `DESIGN_REVIEW`（第 3 轮复审） |
| 审查对象 | `DEL-255` 声明式业务对象引擎（P3-1）详细设计 V3 |
| 前序审查 | `DEL-256`（第 1 轮 FAIL：B-01~B-06）、`DEL-257`（第 2 轮 FAIL：仅 B-07） |
| 前序决策 | `DEL-254` / `DEC-20261229-016` |
| 上游基线 | `BASELINE-RUNTIME-PLUGINS-V1`（P2-3，E2E schema 37；当前 `e2e_schema_digest.go:16-21` 74/37、`e2e_bootstrap.go:29` 37；37 up/37 down；新增 000038 后 76/38/38 正确） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer（非 Maintainer/Designer），未参与 P3-1 设计或实施；仅依据只读设计/治理文档与现状源码独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或实施授权。 |
| 本轮结论 | **FAIL**（1 项新 BLOCKING：B-08；B-07 指定修订项已补；B-01~B-06 保持关闭；N-01~N-09 为 NON-BLOCKING） |

---

## 审查对象版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-29_declarative-business/MANIFEST.md` | 交付物行含 `DEL-255` V3 SUBMITTED、`DEL-256`/`DEL-257` VERIFIED、`DEL-258` NOT_CREATED；但头部 `Manifest Version：V1`、首屏状态仍写“V2 待第 2 轮复审”（`:6,13`）——N-09 |
| 详细设计（受审） | `.../design/DESIGN_DECLARATIVE_BUSINESS.md` | `DEL-255` V3（326 行） |
| 第 1/2 轮审查报告 | `.../review-reports/DESIGN_REVIEW_DECLARATIVE_BUSINESS.md`、`..._ROUND2.md` | `DEL-256`、`DEL-257` |
| 启动决策 | `.../decisions/DECISION_RECORD_BUSINESS_DESIGN_SCOPE.md` | `DEL-254` / `DEC-20261229-016` |
| 重点核对源码 | `internal/db/{workflow_versioning.go:55,207,330,e2e_schema_digest.go:16-21,e2e_bootstrap.go:29}`、`internal/server/app.go`、`internal/workflow/{workflow.go,service.go}`、`internal/pipeline/pipeline.go:37-43,225-270`、迁移计数 37 up/37 down | 只读 |

---

## 方法与限制

1. **静态只读核对**：逐条核对 `DEL-257` B-07 与 V3 新增 `InsertVersion`/`SaveDraft`/`Publish`/事件矩阵/T4 修订；复核 B-01~B-06 及 N-01~N-09；扫描 `SaveDraft` 与 `current_version_id`/记录解析、Service/Store 参数、ParseRecordData、Simulate/Rule、Manifest 的残留矛盾。
2. **只读命令**：`grep -n '\.\.\.' design/DESIGN_DECLARATIVE_BUSINESS.md`（无输出，`...` 占位已清除）；`grep -n 'Manifest Version|当前状态' MANIFEST.md`（显示 V1/旧状态）；`sed`/`grep` 核对 `e2e_schema_digest.go:16-21`（74/37）、`e2e_bootstrap.go:29`（37）、迁移计数与 `internal/db/workflow_versioning.go` 方法名；`git rev-parse --short HEAD`（`d4860d3`）。未运行测试/构建（设计尚未实施），未修改任何文件。
3. **限制**：结论针对 V3 文本的自洽性、可实现性与验收可验证性，不验证尚未编写的实现行为。

---

## B-07 关闭核对

| 核对项 | V3 证据 | 结论 |
|---|---|---|
| 版本演进入口 `SaveDraft`/`InsertVersion` | `§4:210` Store `InsertVersion(ctx, orgID,userID, defID string, ver BusinessVersion, evt DomainEvent) (BusinessVersion,error)`；`§4:229` Service `SaveDraft(ctx, orgID,userID, defID, rawDefinitionJSON string) (BusinessVersion,error)`；`§4.2:262` 在父定义 `draft|published` 时单事务插入 `version=MAX+1` `draft` 版本 | 通过 |
| Publish 事务内 `current_version_id`/`status`/旧版 `superseded` | `§4.2:262` 要求目标版本 `validated` 且属于 `defID`，单事务重校验、旧 `published→superseded`、目标→`published`/`published_at`、`business_definitions.current_version_id=versionID`/`status='published'`、写 `business.definition_published` | 通过（但 SaveDraft 的 current_version 切换见 B-08） |
| 发布 v2 后旧记录按 v2 校验与 entity_key 作用域 | `§3:118`、`§4.2:274-277`、T4 `§7:309`（旧记录按 v2 校验、不符 `ErrInvalidRecord`、不自动迁移、entity_key `(org,user,definition_id)`） | 通过（语义前提受 B-08 影响） |
| 事件矩阵 | `§4.2:263-273` 包含 CreateDraft/SaveDraft/Validate/Publish 的 `domain_events` 与 InsertRecord/UpdateRecord/ApplyTransition 的 `business_events`；`§4.2:262` 写明同事务 | 通过（`§4.2:278` SubjectType 文字与矩阵 `business_version` 不一致，N-05） |
| T4 v2 链路可执行 | `§7:309` `CreateDraft→Validate→Publish→SaveDraft(v2)→Validate→Publish(v2)`、current_version/旧 superseded/旧记录 v2/entity_key/不可变/记录更新转换/冲突/owner/事件 | 基本通过；SaveDraft 草稿窗口记录解析矛盾需按 B-08 修订 |
| 是否引入新矛盾 | **`SaveDraft` 将 `current_version_id` 指向 draft v2、父 status=draft，但 `§3:118` 记录始终按 `current_version_id` 对应“已发布版本”解析、`§4.2:262` 括注记录仍按当前发布版本解析；期间无 current_version_id 指向的 published 版本** | **B-08（BLOCKING）** |

- **B-07 结论**：**指定修订项已补齐/关闭**（版本创建入口、Publish 事务与事件矩阵、T4 链路已写入）；**但 V3 新增 B-08 阻断**（见下），版本/记录解析仍需修订。

---

## 复核 B-01~B-06 与 N-01~N-09

| 项 | V3 状态 | 证据/残余 |
|---|---|---|
| B-01 | 保持关闭 | `§3:51-118` 父表/版本表/记录逻辑 ID/`entity_key` 作用域/当前发布版本语义；B-08 修复后需同步 §3:118 与 §4.2:262 |
| B-02 | 保持关闭 | `§4:208-242` Store 14 方法/Service 全部方法完整签名，`grep ...` 无输出；`expectedVersion int64`（`:218-219,234-235`）；DTO `§4:175-206`。`Service.SaveDraft`/`InsertVersion` 新增完整；N-01 参数衔接仍余 |
| B-03 | 保持关闭 | `§4.1:248-249` `ParseDefinition` 严格解码（`DisallowUnknownFields`/限长/尾随）；`ParseRecordData` 不再声称 map 的 `DisallowUnknownFields`，明确 `ValidateRecord` 按 Fields 拒绝未知字段、禁止 `null`/数组根/尾随、`UseNumber`；T2/T3 `§7:307-308` |
| B-04 | 保持关闭 | `§4.2:274-277` `InsertRecord` 强制初始、`UpdateRecord` 仅数据（SQL 含 version/state）、`ApplyTransition` Store 原子事务/守卫/事件，失败不写事件 |
| B-05 | 保持关闭 | `§5:282-291` `dbBusinessStore`/`NewBusinessStore`/`Business*` 命名/编译断言；但底层方法列表漏 `BusinessInsertVersion`（N-02） |
| B-06 | 保持关闭 | `§4:140,199-206,244-257` `SimulationResult`、统一正则、Rule↔Field 表、GuardValue 深比较；`Simulate` 措辞/Rule 双向/GuardValue 数组见 N-03 |
| N-01（V2） | 未处理 | `§4:234` `Service.UpdateRecord` 仍无 `expectedState`，Store `§4:218` 必填 `expectedState`；`Service.CreateRecord` `:233` 无 `initialState`，Store `§4:217` 仍带 `initialState`（`§4.2:275` 又称 Store 强制初始）；Service 如何取得/传递状态/竞态未写 |
| N-02（V2） | 部分处理 | `ParseRecordData` 的 map 未知字段语义已在 `§4.1:249` 修正（`ValidateRecord` 白名单拒绝）、禁止 `null`/数组根；`UseNumber` 的 `json.Number` 与 `§4.1:256-257` number/Guard `float64` 归一转换点仍未明确；`dbBusinessStore` 底层方法清单缺 `BusinessInsertVersion`（`§5:286-289`） |
| N-03（V2） | 未处理 | `§4.1:258` 仍写“`ParseDefinition` 校验作为 `DefinitionErrors`”但参数为已解析 `Definition`；`Rule↔Field` 的“↔”是否要求反向必须（Field.Required/Min/Max/Enum/MaxLength 必有 Rule）未明；`§4.1:255` GuardValue 兼容仅 string/number/boolean/enum，`:257` 又提数组/对象；`Enum` 值合法性未写 |
| N-04（V2） | 未处理 | `business_versions` 无部分唯一索引保证每 `definition_id` 至多一个 `published`；`current_version_id` 无 FK/Store 归属校验；`ErrVersionImmutable` 无具体触发 API；`definition_version_id` 更新语义未定 |
| N-05（V2） | 部分处理 | 事件矩阵 `§4.2:263-273` 已补；`§4.2:278` 称定义生命周期 SubjectType=`business_definition`，矩阵 SaveDraft/Validate/Publish 为 `business_version`（`:268-270`）不一致；`business_events` append-only 仍仅约定（无 trigger/限制） |
| N-06（V2） | 未处理 | T4 `§7:309` 已补 v2 链路但未覆盖 SaveDraft 草稿窗口（B-08）、多版本同时草稿、并发 Publish 唯一 published、Service/Store stale `expectedState`、checksum 篡改读取、`NewBusinessStore(nil)`；T2 canonical checksum 仍无固定向量/非 canonical 拒绝描述 |
| N-07（V2） | 未处理 | `§5:292` 仅一句 `Server.business`/`newWithDeps`/nil-safe；`Server.business` nil 时调用方如何得 `ErrDisabled`、`db.NewBusinessStore(nil)` 包装行为、`business_adapter.go` 内容未定义 |
| N-08（V2） | 未处理 | `BusinessDefinition`/`BusinessVersion`/`Record` 等无 JSON tag；`Record.DefinitionVersionID` 更新规则、`Definition` canonical 对 `GuardValue`/`Min/Max` 数字策略未明 |
| N-09（V2） | 未处理 | `MANIFEST.md:6` 仍写 V2 待第 2 轮复审、`:13` `Manifest Version：V1`，与交付物行 `DEL-255` V3 不一致 |

---

## 新发现问题

### B-08（BLOCKING，版本指针/记录解析矛盾）：`SaveDraft` 把 `current_version_id` 指向 draft v2，但记录始终按 `current_version_id` 的“已发布版本”解析

- **证据**：`§4.2:262`：`SaveDraft` “插入 `version=MAX+1` 的 `draft` 版本、将 `current_version_id` 指向新版本、父定义 status 置 `draft`、写 `business.draft_saved` 事件（已发布的旧版本定义/checksum 不变，job/记录仍按当前发布版本解析）”；`§3:118`：“记录读写/更新/转换**始终解析 `business_definitions.current_version_id` 对应的已发布版本**（不固定到创建时的 `definition_version_id`，后者仅审计）”；`§4.2:274-277`：记录写入仅允许当前发布版本；`§3:57-58` 父表只有 `current_version_id` 和 `status`（draft|published），没有独立草稿/发布双指针。
- **影响**：v1 已发布后调用 `SaveDraft` 创建 v2（draft）到 Publish v2 之前，`current_version_id` 指向 draft v2，同时 v1 仍是 `published`；按 `§3:118` 用 `current_version_id` 查找“已发布版本”得到 draft（非 published），记录 `CreateRecord`/`UpdateRecord`/`ApplyTransition`/读取无法解析当前发布版本（会被拒或错误版本）；这与 `§4.2:262` 括注“记录仍按当前发布版本解析”直接矛盾，且 `§4.2:274-277` 未定义草稿窗口内记录仍按 v1 工作还是全部阻断；仅 Publish v2 后指针才重新指向 published。
- **建议**：分离版本指针语义——推荐父表增 `published_version_id`（记录始终解析该指针）与 `current_version_id`/`draft_version_id`（编辑工作版本），`SaveDraft` 只切草稿指针、不改 `published_version_id`，`Publish` 才更新 `published_version_id=versionID` 并置旧 published→superseded；或若保留单 `current_version_id`，明确其始终指向 published 版本、`SaveDraft` 不修改它，另设 `draft_version_id`/按 `status='published'` 解析记录，并把 `§3:118`/`§4.2:262,274-277` 改为一致；补 T4：Publish(v1)→SaveDraft(v2)→（Publish v2 前）记录创建/更新/转换按 v1 published 正常工作、草稿 v2 不被记录使用→Publish(v2)→旧记录按 v2 校验；记录 `definition_version_id` 审计更新规则一并明确。

### N-10（NON-BLOCKING，V3 变更记录/残留细节）

- **证据**：`§doc:16` 称 V3 “补齐 Service getter 完整签名与事件矩阵”，实际 `§4:236-242` 已补、`§4.2:263-273` 事件矩阵已补，但 `§4.2:278` 的 `SubjectType=business_definition` 与矩阵 `business_version` 不一致；`§4.1:258` `Simulate` 仍写 `ParseDefinition` 校验但签名为 `Definition`；`§5:286-289` 底层方法清单漏 `BusinessInsertVersion`（新增 Store 方法）；`MANIFEST.md:6,13` 版本/状态未同步。
- **建议**：V4 统一上述细节；不阻断。

---

## 结论与是否可进入实施

- **整体结论**：**FAIL**（1 项新 BLOCKING：B-08；B-07 指定修订项已补；B-01~B-06 保持关闭；N-01~N-10 为 NON-BLOCKING）。
  1. **B-08**：`SaveDraft` 将 `current_version_id` 指向新 draft 版本并把父状态置 `draft`，但 `§3:118` 规定记录始终解析 `current_version_id` 对应的已发布版本，且 `§4.2:262` 称记录仍按当前发布版本解析；v1 published 后创建 draft v2 至 Publish v2 前无 `current_version_id` 指向的 published 版本，记录读写/转换语义矛盾，需分离 published/草稿指针并明确草稿窗口行为。
  2. **B-07 指定项**：`InsertVersion`/`SaveDraft` 入口、`Publish` 事务内 `current_version_id`/`status`/旧 `superseded`、事件矩阵与 T4 v2 链路已补齐（但受 B-08 影响需连带修正）。
  3. **N 项**：N-01~N-09 部分/未处理（详见上表），新增 N-10；均为 NON-BLOCKING。
- **是否可进入实施**：**否（当前不可进入实施授权）**。需 Designer 修订 V4 关闭 B-08、明确 N-01~N-10 后提交第 4 轮独立设计审查；**本审查结论不代表用户批准、验收或实施/提交授权**。
- **声明**：本次仅静态审查与只读命令（`Read`/`grep`/`sed`/`git rev-parse`；设计未实施，无测试/构建可运行），未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件 `DESIGN_REVIEW_DECLARATIVE_BUSINESS_ROUND3.md`（`DEL-258`）。Manifest 中 `DEL-258` 的登记与版本号由 Maintainer 后续按治理流程更新。
