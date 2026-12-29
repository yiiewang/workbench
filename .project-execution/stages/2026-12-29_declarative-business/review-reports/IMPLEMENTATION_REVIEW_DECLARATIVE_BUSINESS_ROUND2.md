# 声明式业务对象引擎（P3-1）独立实施审查报告（第 2 轮，I-01/I-02 整改复审）

## 首屏摘要（面向人）

- **一句话结论**：**PASS**。第 1 轮两项 BLOCKING 均已关闭：**I-01** `dbBusinessStore.InsertRecord`（`internal/db/business_objects.go:342-398`）在事务内校验当前 `published_version_id`/`status`/checksum 后调用 `business.ParseRecordData` + `ValidateRecord`（`:372-378`）；`UpdateRecord`（`:400-459`）在事务内加载当前 `def.PublishedVersionID` 对应版本、复验 checksum、反序列化后 `ParseRecordData`+`ValidateRecord`（`:420-440`）；`ApplyTransition`（`:461-523`）补 `verifyBusinessChecksum`（`:485-487`）并保留 `ParseRecordData`/`ValidateRecord`/`ResolveTransition`；测试新增直接 Store bypass 断言（`internal/db/business_objects_test.go:88-93`：未知字段 `script` 插入、越界 `999999` 更新均 `ErrInvalidRecord`）。**I-02** `ParseRecordData`（`internal/business/definition.go:100-122`）新增 `len(raw)>MaxJSONBytes` → `ErrInputTooLarge`（`:101-103`），尾随数据显式返回 `ErrInvalidRecord`（`:114-117`）；测试补超长与尾随断言（`definition_test.go:49-52`）。复跑全量相关包测试（15 项）、`-race` 核心用例、`build`、`vet` 均 **PASS**；整改未引入新阻断。第 1 轮 N-01~N-07 非阻断项多数保持（事件 payload 缺键、Store 部分读路径 checksum、Manifest/测试报告 ID、测试缺口、接口细节等），建议后续小修，不阻断本次验收。
- **当前状态**：`DEL-264` 第 2 轮独立实施审查完成（静态只读 + 只读复跑；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；无阻断项，建议进入用户验收与 commit/push 授权流程（授权仍由用户/治理流程决定）。
- **用户需要做什么**：可按治理流程进行 P3-1 验收与 commit/push 授权；可选择在后续小修处理 N-01~N-07（非阻断）。
- **关键要点**：
  1. **I-01 关闭**：`InsertRecord` 事务内 `def.PublishedVersionID == versionID && def.Status=="published"`、`v.Status=="published"`、`verifyBusinessChecksum`、`ParseRecordData`、`ValidateRecord`；`UpdateRecord` 事务内 `getVersionTx(cur.DefinitionID, def.PublishedVersionID)` + `verifyBusinessChecksum` + `ParseRecordData`/`ValidateRecord`，仅更新 `data_json` 且 SQL 条件含 `version/state`；`ApplyTransition` 事务内 checksum 复验 + `ValidateRecord`/`ResolveTransition`；直接 Store bypass 测试通过。
  2. **I-02 关闭**：`ParseRecordData` 限长返回 `ErrInputTooLarge`，尾随数据返回 `ErrInvalidRecord`；`definition_test.go:49-52` 断言超长/尾随；`ParseDefinition` 原严格解码不变。
  3. **回归验证**：命令 1 全部相关包 PASS（business 0.007s、plugin 0.006s、profile 0.005s、pattern 0.006s、workflow 0.005s、db 6.837s、server 32.233s、agent 0.006s、capability 0.005s、sessionverify 0.005s、config 0.009s、events 0.006s、workspace 0.008s、pipeline 1.217s、cmd 0.273s）；命令 2 `-race` PASS（business 1.026s、db 1.292s、server 1.339s）；命令 3 build/vet PASS（`BUILD_VET_OK`）；烟测未复跑。
  4. **非阻断残余**：N-01 `Service.SaveDraft`/`Publish` 事件 payload 缺 `version`/`previousVersionId`（`service.go:120-121,194-195` vs 设计 `§4.2:269,271`）；N-02 Store `GetVersion` 只验 sha256、`ListVersions`/`MarkValidated`/`Publish` 读路径仍无 checksum 复验（`business_objects.go:157-267`），`UpdateRecord` checksum 检查重复两遍（`:424-429`，仅冗余）；N-03 `MANIFEST.md:6` 首屏状态仍写 V2 待第 2 轮、测试报告 ID `TEST-DEL-P3-1` vs `DEL-262`；N-04 测试仍缺 v2 发布与 UpdateRecord 并发竞态、checksum 篡改读取、事件 payload 字段断言、`ParseRecordData` 重复 JSON 键；N-05 `CreateRecord` 空 `entityKey`/`CreateDraft` `name` 与 definition.Name 一致性/`mapBusinessErr` 统一映射等；N-06 报告细节；N-07 装配范围保持。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-264` |
| Stage | `2026-12-29_declarative-business` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-29 |
| 文档类型 | `IMPLEMENTATION_REVIEW`（第 2 轮，I-01/I-02 整改复审） |
| 审查对象 | I-01/I-02 整改后的工作树实现（基线 `d4860d3`，未提交） |
| 前序审查 | `DEL-263` 第 1 轮实施审查（FAIL：I-01、I-02） |
| 设计基线 | `DEL-255` V4（`DEL-259` CONDITIONAL PASS，0 阻断） |
| 授权决策 | `DEL-260` / `DEC-20261229-017` |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer（非 Maintainer/Designer/Implementer），未参与 P3-1 设计与实施/整改；仅依据只读源码/文档、`git status` 与只读复跑命令审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户验收、批准或提交授权。 |
| 本轮结论 | **PASS**（0 项 BLOCKING；I-01、I-02 已关闭；N-01~N-07 为 NON-BLOCKING 残余） |

---

## 审查对象/命令记录

- **整改文件**：`internal/db/business_objects.go`（`InsertRecord`/`UpdateRecord`/`ApplyTransition` 事务内严格 ParseRecordData/ValidateRecord/checksum/当前 published 版本）、`internal/db/business_objects_test.go`（直接 Store bypass 断言 `:88-93`）、`internal/business/definition.go`（`ParseRecordData` 限长与尾随哨兵 `:100-122`）、`internal/business/definition_test.go`（超长/尾随断言 `:49-52`）；`IMPLEMENTATION_REPORT_DECLARATIVE_BUSINESS.md` 新增“实施审查 I-01/I-02 整改”；`TEST_REPORT_DECLARATIVE_BUSINESS.md` 新增“实施审查 I-01/I-02 整改后复测”与新增断言。
- **Manifest**：`MANIFEST.md` `Manifest Version：V7`；登记 `DEL-263` VERIFIED、`DEL-264` NOT_CREATED；首屏 `:6` 仍写“V2 待第 2 轮复审”（N-03）。
- **只读命令与结果**：
  1. `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/business ./internal/plugin ./internal/profile ./internal/pattern ./internal/workflow ./internal/db ./internal/server ./internal/agent ./internal/capability ./internal/sessionverify ./internal/config/... ./internal/events/... ./internal/workspace ./internal/pipeline/... ./cmd/workbench -count=1` → **PASS**（business 0.007s、plugin 0.006s、profile 0.005s、pattern 0.006s、workflow 0.005s、db 6.837s、server 32.233s、agent 0.006s、capability 0.005s、sessionverify 0.005s、config 0.009s、events 0.006s、workspace 0.008s、pipeline 1.217s、cmd 0.273s）。
  2. `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/business ./internal/db ./internal/server -run 'TestParseDefinitionRejectsUnknownAndInvalid|TestValidateRecordResolveAndSimulate|TestServiceWithFakeStoreAndDisabled|TestBusinessStoreSQLiteLifecycle|TestBusinessAdapterWiring|TestMigrationSchemaDigest|TestMigrationsBaselineSchema' -count=1` → **PASS**（business 1.026s、db 1.292s、server 1.339s）。
  3. `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...`、`CGO_ENABLED=1 go vet -tags sqlite_fts5 ./...` → **PASS**（`BUILD_VET_OK`）。
  4. `git status --short --untracked-files=all`（非 `.project-execution` 变更仍为既有实现文件，整改未新增其它源码文件）；未复跑临时二进制烟测（沿用报告记录）。

---

## I-01/I-02 关闭核对

| 要求 | 实现/测试证据 | 结论 |
|---|---|---|
| `InsertRecord` 事务内当前 published 版本 + checksum + 严格 ParseRecordData/ValidateRecord | `business_objects.go:342-398`：`:352-354` `def.PublishedVersionID == versionID && def.Status=="published"`；`:355-364` `getVersionTx` + `v.Status=="published"` + `verifyBusinessChecksum`；`:365-368` 反序列化 Definition；`:369-371` 初始态校验；`:372-378` `business.ParseRecordData` + `business.ValidateRecord` | 通过 |
| `UpdateRecord` 事务内加载当前 `published_version_id` 版本 + checksum + 严格解析/校验 | `business_objects.go:400-459`：`:413-426,430-440` 按 `cur.DefinitionID` 与 `def.PublishedVersionID` 加载/校验 checksum/反序列化 `ParseRecordData`+`ValidateRecord`；`:441-449` 仅更新 `data_json` 且 `WHERE version=? AND state=?`；`:447-449` 0 行返回 `ErrVersionConflict`。`:424-429` 重复 checksum 检查两遍（冗余，非阻断） | 通过 |
| `ApplyTransition` 事务内 checksum 复验 + 转换守卫/数据校验 | `business_objects.go:461-523`：`:478-487` 当前 published 版本与 `verifyBusinessChecksum`；`:492-501` `ParseRecordData`/`ValidateRecord`/`ResolveTransition`；`:503-509` 条件更新 `state/data/version+1`；失败路径不写事件 | 通过 |
| 直接 Store bypass 回归断言 | `internal/db/business_objects_test.go:88-93`：`store.InsertRecord(... {"amount":10,"script":"evil"})` → `ErrInvalidRecord`；`store.UpdateRecord(... {"amount":999999...})` → `ErrInvalidRecord`（v2 max 2000） | 通过 |
| `ParseRecordData` 限长 `ErrInputTooLarge` | `internal/business/definition.go:100-103` `if len(raw) > MaxJSONBytes { return nil, ErrInputTooLarge }`；`definition_test.go:49-50` `ParseRecordData(make([]byte, MaxJSONBytes+1))` 断言 `ErrInputTooLarge` | 通过 |
| `ParseRecordData` 尾随数据 `ErrInvalidRecord` | `definition.go:114-117` 尾随 `dec.Decode(&extra)` 非 EOF 返回 `fmt.Errorf("%w: trailing data", ErrInvalidRecord)`；`definition_test.go:51-52` 断言 `ErrInvalidRecord` | 通过 |
| 未引入新阻断 | 全量测试（15 项包/路径）、`-race` 核心用例、`go build`/`go vet` 复跑 PASS；改动范围仅上述文件；无新 HTTP/前端/依赖/`internal/core`/`internal/pipeline` 变更 | 通过 |

- **I-01/I-02 结论**：**均已关闭**。

---

## 新发现问题（均 NON-BLOCKING）

### N-01（延续第 1 轮，事件 payload 缺键）

- **证据**：设计 V4 `§4.2:269` SaveDraft payload `{version,checksum}`、`§4.2:271` Publish payload `{version,checksum,previousVersionId}`；实现 `internal/business/service.go:120-121` SaveDraft 仅 `{"checksum":...}`，`:194-195` Publish 仅 `{"version":...,"checksum":...}`，Store `business_objects.go:115-155`/`:187-225` 未补写 payload；测试只断言事件 type（`business_objects_test.go:99-118`）。
- **建议**：SaveDraft 在 Store 分配 `version` 后补 payload；Publish 在事务内取旧 `published_version_id` 填入 `previousVersionId`；T4 补 payload 键断言。

### N-02（延续第 1 轮，Store 读路径 checksum / 冗余）

- **证据**：`business_objects.go:157-267` `MarkValidated`/`Publish`/`ListVersions` 读版本未复验 checksum（`getVersionTx` 无校验）；`GetVersion` 仅 sha256 不校验 canonical；`service.currentVersion` 仅 sha256；`UpdateRecord` `:424-429` 重复调用 `verifyBusinessChecksum` 两次（冗余但无害）。
- **建议**：统一 Store 读路径 checksum/canonical 校验并去重冗余检查；补读取篡改/发布篡改测试。

### N-03（延续第 1 轮，治理/报告元数据）

- **证据**：`MANIFEST.md:6` 首屏状态仍写“已修订 V2（`DEL-255` V2）…待第 2 轮复审”，与 `Manifest Version：V7`/`DEL-255` V4 不一致；`TEST_REPORT_DECLARATIVE_BUSINESS.md:5` Deliverable ID `TEST-DEL-P3-1` 与 MANIFEST `DEL-262` 不一致。
- **建议**：Maintainer 更新首屏文案与测试报告 ID；不阻断。

### N-04（延续第 1 轮，测试缺口）

- **证据**：`business_objects_test.go` 已补直接 Store Insert/Update bypass，但未模拟“Service.UpdateRecord 按 v1 校验后并发 Publish(v2)”竞态、未测 `ApplyTransition` 直接 Store 篡改 checksum、未断言 SaveDraft/Publish payload 字段、未测 `MarkValidated` 对 published/superseded 拒绝、owner 隔离 records/events、`ParseRecordData` 重复 JSON 键（TD-003 自认未测）；`TestServiceWithFakeStoreAndDisabled` 未测 UpdateRecord/Store 错误注入；T5 未测 Store 失败回滚。
- **建议**：后续补齐；不阻断本次验收。

### N-05（延续第 1 轮，接口/语义细节）

- **证据**：`Service.CreateRecord`（`service.go:217-237`）未校验空 `entityKey`/长度；`Service.CreateDraft`（`:64-98`）外部 `name` 与 `definition.Name` 可不一致；`mapBusinessErr`（`business_objects.go:41-49`）将任意 UNIQUE 冲突映射 `ErrVersionConflict`（含 entity_key/name）；`InsertRecord` `initialState` 不匹配返回 `ErrInvalidTransition`（`:369-371`）；设计 V4 N-01 参数语义（`Service.UpdateRecord` 先读后写 `expectedState`）仍保留。
- **建议**：补 entityKey/name 校验与错误哨兵区分；非阻断。

### N-06（延续第 1 轮，文档细节）

- **证据**：测试报告 T2 仍笼统称“超大输入拒绝”，未列 `ParseRecordData` 超长/尾随为新断言（补充章节已说明整改后复测但主矩阵未同步）；`IMPLEMENTATION_REPORT` 摘要未列具体文件；`ParseRecordData` 对重复 JSON 键采用标准库 last-wins（TD-003 已声明）。
- **建议**：同步主矩阵/报告描述；非阻断。

### N-07（延续第 1 轮，装配/范围）

- **证据**：`internal/server/business_adapter.go:8-13`/`app.go:101` `Server.business` 装配、`&Server{}` nil-safe、`business.Service` nil 返回 `ErrDisabled` 均与设计一致；无新 HTTP/前端/依赖/`internal/core`/`internal/pipeline` 变更；测试报告 10.1 模板结构/TD-001~TD-003 完整。
- **建议**：保持；无新增问题。

---

## 结论与验收建议

- **整体结论**：**PASS**（**0 项 BLOCKING**；I-01、I-02 均已关闭；无新阻断；N-01~N-07 为 NON-BLOCKING 残余）。
  - I-01：`InsertRecord`/`UpdateRecord`/`ApplyTransition` 事务内按当前 `published_version_id` 严格 `ParseRecordData`+`ValidateRecord` 且校验 checksum；直接 Store bypass 测试 `business_objects_test.go:88-93` 通过；并发发布竞态由 Store 事务内当前发布版本校验消除。
  - I-02：`ParseRecordData`（`definition.go:100-122`）限长 `ErrInputTooLarge`、尾随 `ErrInvalidRecord`；`definition_test.go:49-52` 断言通过。
  - 复跑全量相关包测试（15 项）、`-race` 核心用例、`go build`、`go vet` 全部 PASS。
- **是否可验收**：**建议通过独立实施审查，可进入用户验收与 commit/push 授权流程**（验收/提交/部署授权仍由用户与治理流程决定，本报告不代表用户验收或授权）。N-01~N-07 建议在后续小修或 P3-2 前处理，不阻断本次验收。
- **声明**：本次仅静态审查与只读命令（`git status`/读文件、`go test`/`go build`/`go vet` 复跑；未修改任何既有文件，仅创建本报告文件 `IMPLEMENTATION_REVIEW_DECLARATIVE_BUSINESS_ROUND2.md`（`DEL-264`））。Manifest 中 `DEL-264` 的登记与状态由 Maintainer 按治理流程更新。
