# 声明式业务对象引擎（P3-1）独立实施审查报告

## 首屏摘要（面向人）

- **一句话结论**：**FAIL**。主体实现与设计 V4 对齐良好：迁移 000038 四表（`business_definitions` 双指针 `current_version_id`/`published_version_id`、`business_versions`、`business_records`、`business_events`）、E2E 摘要（Entries 76、UpFiles 38、FinalVersion 38、Bytes 38881、SHA/Manifest/Confusable）、`ParseDefinition` 严格解码与封闭字段/规则/转换校验、`ValidateRecord`/`ResolveTransition`/`Simulate`（含 BFS/GuardBlocked）、`dbBusinessStore` 包装与 `Business*` 映射、双指针/草稿窗口 `SaveDraft`/Publish、发布不可变、`UpdateRecord` 仅数据、Store 原子 `ApplyTransition`、`Server.business` 装配与 nil-safe 等均已核对；我复跑的全量相关包测试（15 项包/路径）、`-race` 核心用例、`build`、`vet` 均 **PASS**。但存在 **2 项 BLOCKING**：**I-01** `dbBusinessStore.InsertRecord`/`UpdateRecord` 未在事务内调用 `business.ValidateRecord`/严格解析，且 `UpdateRecord` 未加载并校验当前 `published_version_id` 版本（`internal/db/business_objects.go:342-428`），与设计 `§4.2:276-277` “Store 校验 entity_key/ValidateRecord / UpdateRecord 校验新数据”不符；Service 只在校验后另起 Store 调用（`internal/business/service.go:217-260`），直接调用 Store 可写入未知字段/越界值/非法 JSON，且存在“Service 按 v1 校验 → 并发 Publish v2 → Store 未校验 v2 即写入”的竞态；**I-02** `ParseRecordData`（`internal/business/definition.go:100-118`）缺少 `MaxJSONBytes`/`ErrInputTooLarge` 限长检查（设计 V4 `§4.1:250` 要求“同样限长”，而 `ParseDefinition` 在 `strictDecode:120-130` 有检查），且尾随数据经 `ensureEOF` 返回 `ErrInvalidDefinition` 而非记录侧 `ErrInvalidRecord`；测试报告 T2 只测 `ParseDefinition` 超大输入、T3 未测 `ParseRecordData` 限长/尾随。另有 N-01~N-07 非阻断（SaveDraft/Publish 事件 payload 缺 `version`/`previousVersionId`、Store 读取 checksum/canonical 复验不完整、Manifest 首屏状态/ID 与测试报告 ID 不一致、测试缺口等）。当前不建议验收/提交授权，需修复 I-01/I-02 并补回归测试后复审。
- **当前状态**：`DEL-263` 独立实施审查完成（静态只读 + 只读复跑；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；当前 **FAIL**，待修复 I-01/I-02 与补回归测试后第 2 轮复审。
- **用户需要做什么**：要求 Implementer 修复 I-01（Store `InsertRecord`/`UpdateRecord` 在事务内加载 `published_version_id` 当前发布版本、校验 checksum、严格 `ParseRecordData` + `ValidateRecord`，失败返回 `ErrInvalidRecord`/`ErrChecksumMismatch` 且不写事件；`ApplyTransition` 事务内补 checksum 复验；补直接 Store 非法数据/版本竞态测试）、I-02（`ParseRecordData` 增加 `len(raw)>MaxJSONBytes` → `ErrInputTooLarge`，尾随/非对象根返回 `ErrInvalidRecord`，补超长/尾随/未知字段测试），并处理 N-01~N-06；更新实施/测试报告后提交第 2 轮复审。
- **关键要点**：
  1. **I-01 证据**：`internal/db/business_objects.go:342-388` `InsertRecord` 仅加载 def/version、比对 `def.PublishedVersionID == versionID && def.Status=="published"`、`v.Status=="published"`、`verifyBusinessChecksum`、反序列化 `Definition` 后比对 `initialState == d.Lifecycle.Initial`，**未调用 `business.ParseRecordData`/`ValidateRecord`**；`:390-428` `UpdateRecord` 仅检查 `cur.Version/cur.State`、`def.PublishedVersionID != "" && def.Status=="published"`，**未加载 `published_version_id` 版本、未 verifyChecksum、未 ParseRecordData/ValidateRecord**，直接写 `data_json`；`Service.CreateRecord`/`UpdateRecord`（`internal/business/service.go:217-260`）虽在 Store 调用前校验，但 `UpdateRecord` 的 `publishedDefinition` 查询与 Store 更新不在同一事务，存在发布 v2 后仍按 v1 校验写入的竞态；`ApplyTransition` Store（`:430-487`）调用了 ValidateRecord 但 `getVersionTx` 未 `verifyBusinessChecksum`。测试 `internal/db/business_objects_test.go` 均经 Service，未直接调 Store 非法数据/篡改版本。
  2. **I-02 证据**：`internal/business/definition.go:100-118` `ParseRecordData` 只做 TrimSpace/首字符 `{`/Decode/ensureEOF/`nil` 检查，无 `len(raw) > MaxJSONBytes`、不返回 `ErrInputTooLarge`；`strictDecode`（`:120-130`）对 `ParseDefinition` 有长度检查；`ensureEOF`（`:132-138`）固定 `ErrInvalidDefinition`，被 `ParseRecordData` 复用时尾随数据错误哨兵不符记录语义；`definition_test.go:28-29` 仅测 `ParseDefinition` 超长，未测 `ParseRecordData`。
  3. **已通过项**：迁移 000038 无 BEGIN/COMMIT/IF NOT EXISTS、down 顺序 events→records→versions→definitions；`e2e_schema_digest.go` 76/38/38881/`73d27c…` 与 `e2e_bootstrap.go` FinalVersion 38/名称清单一致（digest/基线测试 PASS）；`ParseDefinition` 严格 decoder（DisallowUnknownFields/尾随/`null`/64KB）、`ValidateDefinition` 封闭字段/规则/状态/Guard 类型与 Rule↔Field 检查；`ValidateRecord`/`ResolveTransition` 规范化比较、`Simulate` BFS/GuardBlocked；`dbBusinessStore` 包装（`NewBusinessStore`、`Business*` 方法）、双指针（`SaveDraft` 仅切 `current_version_id` 不改 `published_version_id`/`status`，`Publish` 双指针+旧 superseded）、发布不可变、`UpdateRecord` 仅数据式 SQL/版本冲突、`ApplyTransition` 原子事务；`Server.business` 装配（`app.go:101`）与 `&Server{}` nil-safe（`business_adapter_test.go`）；无新 HTTP/前端/依赖/`internal/core`/`internal/pipeline` 改动，`internal/business` 仅标准库。
  4. **测试复跑**：命令 1 相关包 PASS（business 0.005s、plugin 0.005s、profile 0.005s、pattern 0.006s、workflow 0.005s、db 6.542s、server 32.165s、agent 0.006s、capability 0.005s、sessionverify 0.005s、config 0.010s、events 0.006s、workspace 0.008s、pipeline 1.215s、cmd 0.234s）；命令 2 `-race` PASS（business 1.024s、db 1.290s、server 1.336s）；命令 3 build/vet PASS（`BUILD_VET_OK`）；烟测未复跑。
  5. **N 摘要**：`Service.SaveDraft`/`Publish` 事件 payload 分别缺 `version`/`previousVersionId`（设计事件矩阵 `§4.2:269,271`）；Store `GetVersion` 只验 sha256、`ListVersions`/`MarkValidated`/`Publish`/`ApplyTransition` 读路径未复验 checksum；`Manifest.md:6` 状态仍写 V2 待第 2 轮，测试报告 ID `TEST-DEL-P3-1` vs MANIFEST `DEL-262`；测试缺口（直接 Store 非法数据、ParseRecordData 超长/尾随、v2 竞态、checksum 篡改、事件 payload、owner 隔离 records/events、fake Store 错误路径）；`UpdateRecord` Service 先读后写竞态；`CreateRecord` 空 entityKey/`CreateDraft` name vs Definition.Name 等细节。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-263` |
| Stage | `2026-12-29_declarative-business` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-29 |
| 文档类型 | `IMPLEMENTATION_REVIEW` |
| 审查对象 | `DEL-261` 实施结果（工作树未提交变更，基线 `d4860d3`）对照 `DEL-255` V4 |
| 前序审查 | `DEL-256`~`DEL-259`（设计 4 轮，末轮 CONDITIONAL PASS 0 阻断） |
| 授权决策 | `DEL-260` / `DEC-20261229-017`（用户授权 P3-1 实施与测试；不含 commit/push/deploy） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer（非 Maintainer/Designer/Implementer），未参与 P3-1 设计与实施；仅依据只读源码/文档、`git status` 与只读复跑命令审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户验收、批准或提交授权。 |
| 本轮结论 | **FAIL**（2 项 BLOCKING：I-01、I-02；N-01~N-07 为 NON-BLOCKING） |

---

## 审查对象/证据

| 类别 | 路径 | 状态 |
|---|---|---|
| Manifest | `.project-execution/stages/2026-12-29_declarative-business/MANIFEST.md` | `Manifest Version：V6`；登记 `DEL-255` V4、`DEL-256`~`DEL-259` VERIFIED、`DEL-260`~`DEL-262` SUBMITTED、`DEL-263` NOT_CREATED；首屏状态 `:6` 仍写 V2/待第 2 轮（N-03） |
| 设计 V4 | `.../design/DESIGN_DECLARATIVE_BUSINESS.md` | `DEL-255` V4 |
| 实施授权 | `.../decisions/DECISION_RECORD_BUSINESS_IMPL_AUTH.md` | `DEL-260` / `DEC-20261229-017` |
| 实施报告 | `.../implementation-reports/IMPLEMENTATION_REPORT_DECLARATIVE_BUSINESS.md` | `DEL-261`（11 行摘要） |
| 测试报告 | `.../test-reports/TEST_REPORT_DECLARATIVE_BUSINESS.md` | `DEL-262`（10.1 模板；元数据写 `TEST-DEL-P3-1`） |
| 新增源码 | `internal/db/migrations/000038_business_objects.{up,down}.sql`、`internal/db/{business_objects.go,business_objects_test.go}`、`internal/business/{definition.go,store.go,service.go,definition_test.go,service_test.go}`、`internal/server/{business_adapter.go,business_adapter_test.go}` | 未跟踪，逐文件只读核对 |
| 修改源码 | `internal/db/{e2e_schema_digest.go,e2e_bootstrap.go,migration_baseline_test.go}`、`internal/server/{app.go,server.go}`、`CHANGELOG.md`、治理文档 | `git diff` 核对；基线 `HEAD`=`d4860d3` |
| 只读命令 | 命令 1/2/3（见测试证据）；`git status --short --untracked-files=all`、`git diff --stat`、`grep`/`sed` | 未修改任何文件 |

---

## 设计与实现对照

| 设计 V4 要求 | 实现位置 | 结论 |
|---|---|---|
| 迁移 000038 四表、双指针 `current_version_id`/`published_version_id`、FK/UNIQUE/索引、down 顺序、迁移约定 | `internal/db/migrations/000038_business_objects.{up,down}.sql` | 一致 |
| E2E Entries 76、UpFiles 38、FinalVersion 38、Bytes 38881 等 | `e2e_schema_digest.go:16-21,73`、`e2e_bootstrap.go:29-30,68-71`、`migration_baseline_test.go` | 一致，digest/基线测试 PASS |
| `ParseDefinition` 严格解码（DisallowUnknownFields/尾随/64KB/`null`）、封闭枚举/Rule↔Field/Guard 类型、canonical checksum | `internal/business/definition.go:87-285` | 一致；`ParseRecordData` 限长缺失见 I-02 |
| `ValidateRecord`/`ResolveTransition`/`Simulate`（规范化深比较、BFS/GuardBlocked、无副作用） | `definition.go:287-478` | 一致 |
| Store/Service 完整签名、DTO、`expectedVersion int64`、`dbBusinessStore` 包装/`Business*` 映射、编译断言 | `internal/business/store.go:1-49`、`service.go:12-332`、`internal/db/business_objects.go:21-23,81-155,489` | 签名/包装一致 |
| 双指针、SaveDraft 草稿窗口不改 published/status、Publish 双指针/旧 superseded、发布不可变 | `internal/db/business_objects.go:81-267`、`internal/business/service.go:64-215` | 主体一致；Store UpdateRecord/InsertRecord 数据校验见 I-01 |
| `InsertRecord` 强制初始/唯一、`UpdateRecord` 仅数据/版本冲突、`ApplyTransition` Store 原子事务/守卫/事件 | `business_objects.go:342-487`、`service.go:217-289` | 基本一致；Insert/Update 缺 ValidateRecord/当前发布版本加载（I-01）；ApplyTransition 缺 checksum 复验（N-02） |
| 事件矩阵（domain_events/business_events 同事务） | `service.go:95-96,120-121,162-163,194-195,236,259,286-287`、`business_objects.go:104-105,147-148,176-177,215-216,376-377,419-420,478-479` | 类型/事务一致；SaveDraft/Publish payload 缺键见 N-01 |
| `Server.business` 装配、nil-safe、无新 HTTP/前端/依赖、无代码执行 | `internal/server/business_adapter.go:8-13`、`app.go:101`、`server.go:61-62`、`business_adapter_test.go` | 一致；测试报告覆盖装配/`&Server{}` |

---

## 测试证据/命令记录

1. `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/business ./internal/plugin ./internal/profile ./internal/pattern ./internal/workflow ./internal/db ./internal/server ./internal/agent ./internal/capability ./internal/sessionverify ./internal/config/... ./internal/events/... ./internal/workspace ./internal/pipeline/... ./cmd/workbench -count=1`
   - **PASS**：business 0.005s、plugin 0.005s、profile 0.005s、pattern 0.006s、workflow 0.005s、db 6.542s、server 32.165s、agent 0.006s、capability 0.005s、sessionverify 0.005s、config 0.010s、events 0.006s、workspace 0.008s、pipeline 1.215s、cmd 0.234s。
2. `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/business ./internal/db ./internal/server -run 'TestParseDefinitionRejectsUnknownAndInvalid|TestValidateRecordResolveAndSimulate|TestServiceWithFakeStoreAndDisabled|TestBusinessStoreSQLiteLifecycle|TestBusinessAdapterWiring|TestMigrationSchemaDigest|TestMigrationsBaselineSchema' -count=1`
   - **PASS**：business 1.024s、db 1.290s、server 1.336s。
3. `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...`、`CGO_ENABLED=1 go vet -tags sqlite_fts5 ./...`
   - **PASS**（`BUILD_VET_OK`）。
4. 未复跑临时二进制启动烟测（报告记录 port 18091、schema=38、四张 `business_*` 表存在）；未执行 HTTP/UI 与线上部署（不在 P3-1 范围）。
5. T1~T6 兑现评估：T1 PASS（digest/基线复跑）；T2 PASS（`ParseDefinition` 未知/尾随/`null`/超长、Rule↔Field、Guard 类型；未测 `ParseRecordData` 超长/尾随 → I-02；未测 canonical 固定向量/非 canonical 拒绝）；T3 PASS（ValidateRecord/Resolve/Simulate BFS/GuardBlocked；未测 `ParseRecordData` 限长、未知 record JSON 直接 Store）；T4 PASS（真实 SQLite 全链路含 SaveDraft 草稿窗口/Publish v2/不可变/乐观并发/owner/事件类型；均经 Service，未测直接 Store 非法数据或 v2 竞态 → I-01；未断言事件 payload 键/checksum 篡改读取）；T5 PASS（fake Store/禁用/nil-safe/装配；未测 Store 失败注入）；T6 PASS（命令 1~3 复跑；烟测以报告为准）。

---

## 范围核对

- 新增/修改文件与设计 §6 一致：迁移 000038、`internal/db/business_objects.go` + 测试、`internal/business` 5 文件、`internal/server/business_adapter.go` + 测试；修改 `internal/server/{app.go,server.go}`、E2E 摘要/基线测试、`CHANGELOG.md`、治理文档。
- 无 `go.mod`、无 HTTP 路由、无前端、无 `internal/pipeline/**`/`internal/workflow/**`/`internal/agent/**`/`internal/capability/**`/`internal/core/**`/`internal/events/**` 变更；`internal/business` 仅标准库 imports（`definition.go:3-18`、`service.go:3-10`、`store.go:1-3`）。
- `CHANGELOG.md` 已补 P3-1 条目；测试报告 10.1 模板七节/矩阵/TD-001~TD-003 齐全；元数据 Deliverable ID `TEST-DEL-P3-1` 与 MANIFEST `DEL-262` 不一致（N-03）。

---

## 发现清单

### I-01（BLOCKING，正确性/权限安全）：`InsertRecord`/`UpdateRecord` Store 事务内未做记录数据校验与当前发布版本加载，可直接写入非法数据或并发发布 v2 后写入旧版本数据

- **证据**：`internal/db/business_objects.go:342-388` `InsertRecord` 检查 `def.PublishedVersionID == versionID && def.Status=="published"`、`v.Status=="published"`、`verifyBusinessChecksum`，反序列化 `Definition` 仅比对 `initialState == d.Lifecycle.Initial`，**未调用 `business.ParseRecordData`/`ValidateRecord`**（未拒绝未知字段/类型/范围/必填/枚举/长度等非法 `dataJSON`）；`internal/db/business_objects.go:390-428` `UpdateRecord` 仅检查 `cur.Version/cur.State` 与 `def.PublishedVersionID != "" && def.Status=="published"`，**未加载 `def.PublishedVersionID` 对应版本、未校验 checksum、未 ParseRecordData/ValidateRecord**，直接 `UPDATE data_json`；`ApplyTransition`（`:430-487`）虽调用 `ParseRecordData`/`ValidateRecord`/`ResolveTransition`，但 `getVersionTx` 未 `verifyBusinessChecksum`（`:450-457`）；`Service.CreateRecord`/`UpdateRecord`（`internal/business/service.go:217-260`）在 Store 调用前分别查询 `publishedDefinition` 校验，但 `UpdateRecord` 的查询与 Store 更新不在同一事务：Service 按当前 published 版本 v1 校验 `rawDataJSON` 后，若并发 Publish(v2) 将 `published_version_id` 切到 v2，Store.UpdateRecord 仅检查 status 即写入 v1 合法但 v2 非法的数据，违反 `§3:119`“记录始终解析 published_version_id 当前发布版本”与 `§4.2:277` “UpdateRecord 校验新数据”；设计 `§4.2:276-277` 明确 Store 校验 `ValidateRecord`/新数据，实现遗漏。测试 `internal/db/business_objects_test.go` 全部经 Service 调用，未直接向 Store 传非法 JSON/未知字段/越界值，未模拟发布 v2 与 UpdateRecord 竞态。
- **影响**：直接使用公开 `business.Store` 可绕过字段白名单/类型/范围/必填/枚举/长度校验写入任意 `data_json`（含未知/`script`/`expr` 字段）并生成 `record.updated`/`record.created` 事件；并发发布 v2 时可把仅符合 v1 的记录写入，后续按 v2 校验/状态机读取失败或数据不一致；与设计“所有记录写入经封闭校验、始终当前发布版本”的承诺不符，验收/T4/T5 安全边界不完整。
- **建议**：在 `InsertRecord`/`UpdateRecord` 事务内按 `def.PublishedVersionID` 读取当前发布版本（`getVersionTx` + `verifyBusinessChecksum`）、严格 `ParseRecordData(dataJSON)` + `ValidateRecord(d,data)`（检验非空 `entityKey`/初始态/唯一键），失败返回 `ErrInvalidRecord`/`ErrInvalidTransition`/`ErrChecksumMismatch` 且不写 `business_events`；`UpdateRecord` 以事务内读取的 `published_version_id` 为准（可加 `expectedPublishedVersionID` 条件或直接以事务内当前版本校验）；`ApplyTransition` 补 `verifyBusinessChecksum`；补直接 Store 非法数据/未知字段/越界/篡改 checksum 与发布 v2 竞态测试。

### I-02（BLOCKING，输入边界/验收）：`ParseRecordData` 缺少 `MaxJSONBytes`/`ErrInputTooLarge` 限长，尾随数据哨兵不符

- **证据**：`internal/business/definition.go:100-118` `ParseRecordData` 只做 `bytes.TrimSpace`/首字节 `{`/`json.Decoder.Decode`/`ensureEOF`/`data==nil` 检查，**无 `len(raw) > MaxJSONBytes` 判断**，不会返回 `ErrInputTooLarge`；`strictDecode`（`:120-130`）仅用于 `ParseDefinition` 并检查 `len(raw)>MaxJSONBytes`；`ensureEOF`（`:132-138`）固定返回 `ErrInvalidDefinition`，`ParseRecordData` 复用时尾随数据错误类型不符合记录侧 `ErrInvalidRecord`；设计 V4 `§4.1:250` 明确 `ParseRecordData` “同样限长”，`§4.1:259` `Simulate`/服务记录入口依赖它；`definition_test.go:28-29` 仅对 `ParseDefinition` 测超长，T3 未测 `ParseRecordData` 超长/尾随；测试报告 T2/Section 3 声称“超大输入拒绝”但未覆盖 `ParseRecordData`。
- **影响**：记录数据（`CreateRecord`/`UpdateRecord`/`ApplyTransition` 及 `Simulate` sample）可接收远超 64KB 的 JSON，绕过设计输入上限/可能造成内存与解析压力；尾随数据返回错误哨兵混用；单元/验收测试不能证明设计声明的“同样限长”。
- **建议**：`ParseRecordData` 开头检查 `len(raw) > MaxJSONBytes` → `ErrInputTooLarge`（或统一 `strictDecode` 可配置错误哨兵），`ensureEOF` 按调用侧返回 `ErrInvalidRecord`；补 `ParseRecordData` 超长、尾随、非对象根、`null`、未知字段经 `ValidateRecord` 拒绝测试（Service/Store 路径同样覆盖）。

### N-01（NON-BLOCKING，事件 payload 缺键）

- **证据**：设计事件矩阵 `§4.2:269` SaveDraft payload `{version,checksum}`、`§4.2:271` Publish payload `{version,checksum,previousVersionId}`；实现 `internal/business/service.go:120-121` SaveDraft 仅 `{"checksum":...}`（缺 `version`），`:194-195` Publish 仅 `{"version":...,"checksum":...}`（缺 `previousVersionId`）；`db/business_objects.go` `InsertVersion`/`Publish` 未补写 payload；测试 `business_objects_test.go:92-110` 仅断言事件 type 未断言 payload 键。
- **建议**：Service/Store 补齐 payload（SaveDraft 在 InsertVersion 分配 `ver.Version` 后构造/更新 payload；Publish 在 Store 事务内取旧 `published_version_id` 填 `previousVersionId`），T4 按矩阵断言 payload 字段。

### N-02（NON-BLOCKING，Store 读取 checksum/canonical 复验不完整）

- **证据**：`db/business_objects.go:237-267` `GetVersion` 只 `verifyBusinessChecksum`（sha256），`ListVersions` 不校验；`:157-185` `MarkValidated`/`:187-225` `Publish` 读取版本不校验 checksum（`getVersionTx` 无校验）；`:430-487` `ApplyTransition` 使用 `v.DefinitionJSON` 前不校验 checksum；`Service.currentVersion`（`service.go:125-148`）校验 sha256 但不校验 `ver.DefinitionJSON` 与 `json.Marshal(d)` 的 canonical 一致性；设计 `§4.1:251` 要求 Store 写入与读取均校验一致性。
- **建议**：Store 读路径（`GetVersion`/`ListVersions`/`MarkValidated`/`Publish`/`ApplyTransition`/`InsertRecord`）统一 checksum + canonical 复验，失败返回 `ErrChecksumMismatch`；Service 读取用 `ParseDefinition`/canonical 比对；补篡改 `definition_json`/checksum 的读取与发布/转换拒绝测试。

### N-03（NON-BLOCKING，治理/报告元数据残留）

- **证据**：`MANIFEST.md:6` 首屏状态仍写“已修订 V2（`DEL-255` V2）…待第 2 轮复审”与 `:13` V6/`DEL-255` V4 不一致；`TEST_REPORT_DECLARATIVE_BUSINESS.md:5` Deliverable ID `TEST-DEL-P3-1`，MANIFEST 登记 `DEL-262`。
- **建议**：Maintainer 更新首屏状态文案与测试报告 ID；不阻断。

### N-04（NON-BLOCKING，测试覆盖缺口）

- **证据**：`db/business_objects_test.go` 均经 Service，未直接调用 Store 传非法 `dataJSON`/未知字段/越界/空 `entityKey`/篡改 `business_versions`、未测 UpdateRecord 与并发 Publish v2 竞态（I-01）；`definition_test.go` 未测 `ParseRecordData` 超长/尾随/重复 JSON 键（TD-003 自认重复键未测）；`business_objects_test.go` 未断言 SaveDraft/Publish 事件 payload、未测 `published_version_id=''` 首次发布前记录拒绝、未测 `MarkValidated` 对 published/superseded 拒绝（`business_objects.go:167-170` 有实现但测试未覆盖）、未测 owner 隔离 records/events、checksum 读取篡改；`TestServiceWithFakeStoreAndDisabled` 只覆盖 CreateDraft/Validate/Publish/CreateRecord/ApplyTransition 最小路径，未测 UpdateRecord/错误注入；T5 未测 Store 写失败回滚；`TD-001`~`TD-003` 已声明部分。
- **建议**：按 I-01/I-02 与 N-01/N-02 补断言；不阻断但影响验收证据完整性。

### N-05（NON-BLOCKING，接口/语义细节）

- **证据**：`Service.UpdateRecord`（`service.go:240-260`）在独立 `GetRecord` 后以 `cur.State` 作为 `expectedState` 调 Store.UpdateRecord，与并发状态变更存在先读后写竞态（Store 条件 `state=?` 会拒绝并返回 `ErrVersionConflict`，但 Service 校验用旧版本定义问题见 I-01）；`Service.CreateRecord`（`:217-237`）未校验 `entityKey` 非空/长度；`Service.CreateDraft`（`:64-98`）`name` 参数与 `definition.Name` 可不一致；`dbBusinessStore.InsertRecord`（`:366-367`）对 `initialState` 不匹配返回 `ErrInvalidTransition` 而非 `ErrInvalidRecord`/`ErrInvalidDefinition`；`mapBusinessErr` 将所有 UNIQUE 冲突映射 `ErrVersionConflict`（含 `entity_key`/定义名冲突）；`business.Store` 方法参数 `initialState`/`expectedState` 仍依赖 Service 传值，设计 V4 N-01 未清理。
- **建议**：明确 Service/Store 参数契约与错误哨兵、空 entityKey/name 校验与并发语义；不阻断。

### N-06（NON-BLOCKING，范围/文档）

- **证据**：`CHANGELOG.md` 已补 P3-1 条目（diff 一致）；测试报告 10.1 模板七节/矩阵/TD 齐全；`TEST_REPORT` 行 T2 声称“超大输入拒绝”未区分 `ParseDefinition`/`ParseRecordData`；`implementation report` 11 行摘要未列出 `ParseRecordData` 限长/Store 校验细节；无新 HTTP/前端/依赖/`internal/core`/`internal/pipeline` 变更（`git diff --stat` 仅 7 个修改 + 11 个新增源码/测试/迁移文件）。
- **建议**：同步报告与实现细节；不阻断。

### N-07（NON-BLOCKING，`business_adapter`/nil-safe 与后续切片）

- **证据**：`internal/server/business_adapter.go:8-13` `newBusinessService` 在 `s==nil || s.db==nil` 返回 nil；`app.go:101` 装配 `srv.business`；`&Server{}` `business` nil，`business.Service` 方法经 `requireEnabled`（`service.go:20-26`）返回 `ErrDisabled`；`business_adapter_test.go` 覆盖装配/空 Server/nil Service；P3-1 无 HTTP 路由，P3-2 Builder 尚未接入；`business_adapter.go` 无额外适配方法（仅构造），符合当前非目标。
- **建议**：保持；后续 P3-2 接入时再评估 Server 方法/nil-safe 入口；不阻断。

---

## 结论与验收建议

- **整体结论**：**FAIL**（2 项 BLOCKING：I-01、I-02；7 项 NON-BLOCKING：N-01~N-07）。
  1. **I-01**：`dbBusinessStore.InsertRecord`/`UpdateRecord` 事务内缺少 `ParseRecordData`/`ValidateRecord` 与当前 `published_version_id` 版本加载/校验（`business_objects.go:342-428`），直接 Store 写入非法数据或 Service 校验与并发 Publish(v2) 竞态均可能写入不符合当前发布定义的数据/未知字段；与设计 `§4.2:276-277` 及 `§3:119` 不符；`ApplyTransition` 也未在事务内复验 checksum（`:450-457`）。
  2. **I-02**：`ParseRecordData`（`definition.go:100-118`）缺少 `MaxJSONBytes`/`ErrInputTooLarge` 限长检查，尾随数据经 `ensureEOF` 返回 `ErrInvalidDefinition` 而非记录侧错误；设计 `§4.1:250` 要求“同样限长”，T2/T3 未覆盖 `ParseRecordData` 超长/尾随。
  其余 N-01~N-07 为事件 payload 缺键、Store 读取 checksum/canonical 复验、Manifest/报告元数据、测试缺口、接口语义与文档细节，非阻断。
- **验收建议**：**暂不建议验收通过，不建议 commit/push 授权**。需 Implementer 修复 I-01（Store 事务内当前发布版本加载/checksum/严格 ParseRecordData+ValidateRecord，UpdateRecord/InsertRecord/ApplyTransition 覆盖，补直接 Store 与并发 Publish v2 测试）、I-02（ParseRecordData 长度/尾随错误哨兵与测试），并处理 N-01/N-02/N-04 等；更新实施/测试报告后提交第 2 轮独立实施复审。
- **声明**：本次仅静态审查与只读命令（`git status`/`git diff`/读文件、`go test`/`go build`/`go vet` 复跑；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件 `IMPLEMENTATION_REVIEW_DECLARATIVE_BUSINESS.md`（`DEL-263`））。审查结论不代表用户验收、批准或提交/部署授权；Manifest 中 `DEL-263` 的登记与状态由 Maintainer 更新。
