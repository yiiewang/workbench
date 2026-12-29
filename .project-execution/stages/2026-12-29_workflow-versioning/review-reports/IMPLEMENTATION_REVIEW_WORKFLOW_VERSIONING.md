# 工作流版本化底座（P2-1）独立实施审查报告

## 首屏摘要（面向人）

- **一句话结论**：**FAIL**。主体实现与设计 V3 高度一致：迁移 000034/000035 与 E2E 摘要（Entries 70、UpFiles 35、FinalVersion 35、Bytes/SHA/Manifest/Confusable）正确、`internal/workflow` DTO/`needs` 无 omitempty/canonical JSON/状态机/不可变/错误哨兵齐全、SQLite Store 原子事务与 owner 过滤基本到位、server 守卫与 job 级 `AllowWrite` 权威实现正确、范围无新增 HTTP/前端/依赖/`internal/pipeline` 变更；我复跑的全量相关包测试、`-race` 核心用例、`build`、`vet` 均 PASS。但存在 **1 项 BLOCKING（I-01）**：`workflow.simulated` 事件写入 `domain_events` 时 `workflow_id` 为空且 `RecordSimulation` 跳过 owner/存在性校验——`internal/workflow/service.go:188-190` 用 `event()`（不设置 `WorkflowID`）构造事件，`internal/db/workflow_versioning.go:189-197` 仅在 `evt.WorkflowID != ""` 时才校验归属，导致模拟事件不会出现在按 `workflow_id` 查询的 `ListDomainEvents(..., workflowID, ...)` 中，违反事件矩阵/owner 过滤并影响 P2-2 消费；测试报告 T2/T3 声称事件矩阵已覆盖，但 SQLite 测试未调用 `Simulate`（`internal/db/workflow_versioning_test.go:73-83` 只断言 5 类事件），未能暴露该缺陷。另有 N-01~N-10 非阻断项（Store 侧未校验 `definitionJSON==canonical`、事件 payload 缺 `version`/`previousVersionId`、`MarkValidated` 返回 `ValidatedAt="now"`、若干测试断言无效/缺口、测试报告 Deliverable ID 不一致等）。
- **当前状态**：`DEL-218` 独立实施审查完成（静态只读 + 只读复跑测试/构建/vet；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；当前**不建议验收/提交授权**，待修复 I-01 并补回归测试后复审。
- **用户需要做什么**：要求 Implementer 修复 I-01（Service `Simulate` 事件携带 `WorkflowID` 和/或 Store `RecordSimulation` 强制校验版本/工作流归属），补真实 SQLite 的 `Simulate` 事件断言（`workflow_id == wf.ID`、可从 `ListDomainEvents(wf.ID)` 取回），并顺带处理 N-01~N-06；修复后提交第 2 轮实施复审。
- **关键要点**：
  1. **I-01（BLOCKING）**：`service.go:188-190` `evt := event(orgID, userID, "workflow.simulated", "workflow_version", v.ID, ...)`，`event()`（`service.go:74-83`）不设置 `WorkflowID`；`db.RecordSimulation`（`workflow_versioning.go:183-204`）仅当 `evt.WorkflowID != ""` 才校验 `workflow_definitions` 归属，随后按 `evt.WorkflowID`（空串）插入；其余生命周期事件在 DB 层均显式 `evt.WorkflowID = id`（`:78,136,172,244,288`）。结果：`workflow.simulated` 行 `workflow_id=''`，`ListDomainEvents(org,user,wf.ID,...)`（`:379-395`）查不到；`RecordSimulation` 对直调者无归属校验。测试 `workflow_versioning_test.go:74-83` 未调用 `Simulate`，`service_test.go:246-253` 只统计 type（fake Store 不校验 `WorkflowID`）。
  2. **已验证正确的部分**：迁移 SQL 与设计一致（无 BEGIN/COMMIT/IF NOT EXISTS、down 先子后父、FK `ON DELETE CASCADE`）；`e2e_schema_digest.go` 70/35/34195/`0b13f6…` 与 `e2e_bootstrap.go` FinalVersion 35 / names +2 / 注释 35 一致且 digest 测试 PASS；`workflow.go:22-37` DTO tag 与 `pipeline.go:23-41` 逐字段一致（`Needs` 为 `json:"needs"` 无 omitempty）；`service.go:38-72` canonical+sha256 与读取复验；`workflow_versioning.go:146-181,206-297` 状态守卫（仅 `draft→validated`、`published/superseded` `ErrVersionImmutable`、`Publish` 旧 published→superseded、`Rollback` 不改版本状态只切 `current_version_id`）；`aijob_target.go:110-120,142-178` 守卫/冲突文案/版本分支状态 `{published,superseded}`/`s.workflows==nil` 返回 `ErrDisabled`/`def.AllowWrite = job.AllowWrite`；`workflow_adapter.go` 转换保 nil/空 `Needs`、`newWithDeps` 装配。
  3. **测试复跑**：命令 1 全量相关包（11 包）PASS；命令 2 `-race` 核心用例（workflow/db/server 3 包）PASS；命令 3 `go build`/`go vet` PASS；临时二进制烟测（测试报告记录）本轮未复跑。
  4. **非阻断要点**：Store `verifyWorkflowChecksum` 只比 sha256、未按设计 §4.2:202 校验 `definitionJSON == canonical`（Service 写前 canonical + 读时 `parseCanonicalVersion` 已兜底）；`draft_saved` 事件缺 `version`、`published` 事件缺 `previousVersionId`（设计 §4.2:230,233）；`MarkValidated` 返回 `ValidatedAt="now"`（`:179`）；`service_test.go:272-281` “checksum mismatch” 段实际只断言 `ErrVersionNotFound`；测试报告 Deliverable ID 写 `TEST-DEL-P2-1` 与 MANIFEST `DEL-217` 不一致。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-218` |
| Stage | `2026-12-29_workflow-versioning` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-29 |
| 文档类型 | `IMPLEMENTATION_REVIEW` |
| 审查对象 | `DEL-216` 实施结果（工作树未提交变更，基线 `3a7f75a`）对照 `DEL-211` V3 |
| 前序审查 | `DEL-212`（FAIL）、`DEL-213`（FAIL）、`DEL-214`（CONDITIONAL PASS，0 阻断） |
| 授权决策 | `DEL-215` / `DEC-20261229-005`（用户授权 P2-1 实施与测试；不含 commit/push/deploy） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer（非 Maintainer/Designer/Implementer），未参与 P2-1 设计与实施；仅依据只读源码/文档、`git diff/status` 与只读复跑命令审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户验收、批准或提交授权。 |
| 本轮结论 | **FAIL**（1 项 BLOCKING：I-01；10 项 NON-BLOCKING：N-01~N-10） |

---

## 审查对象/证据

| 类别 | 路径 | 状态 |
|---|---|---|
| Manifest | `.project-execution/stages/2026-12-29_workflow-versioning/MANIFEST.md` | 登记 `DEL-215`~`DEL-217`、`DEL-218` NOT_CREATED（文件头部仍 `Manifest Version：V1`） |
| 设计 V3 | `.../design/DESIGN_WORKFLOW_VERSIONING.md` | `DEL-211` V3（290 行） |
| 设计审查第 3 轮 | `.../review-reports/DESIGN_REVIEW_WORKFLOW_VERSIONING_ROUND3.md` | `DEL-214` CONDITIONAL PASS（N-12~N-16 条件） |
| 实施授权 | `.../decisions/DECISION_RECORD_WORKFLOW_VERSIONING_IMPL_AUTH.md` | `DEL-215` / `DEC-20261229-005` |
| 实施报告 | `.../implementation-reports/IMPLEMENTATION_REPORT_WORKFLOW_VERSIONING.md` | `DEL-216`（12 行摘要） |
| 测试报告 | `.../test-reports/TEST_REPORT_WORKFLOW_VERSIONING.md` | `DEL-217`（10.1 模板；元数据误写 `TEST-DEL-P2-1`） |
| 新增源码 | `internal/db/migrations/000034_workflow_versioning.{up,down}.sql`、`000035_domain_events.{up,down}.sql`、`internal/workflow/{workflow.go,service.go,service_test.go}`、`internal/db/workflow_versioning.go`、`workflow_versioning_test.go`、`internal/server/workflow_adapter.go`、`workflow_adapter_test.go` | 未跟踪，逐文件只读核对 |
| 修改源码 | `internal/server/{aijob_target.go,app.go,server.go}`、`internal/db/{e2e_schema_digest.go,e2e_bootstrap.go,migration_baseline_test.go}`、`CHANGELOG.md`、`.project-execution/project-management/STAGES.md` | `git diff` 核对 |
| 基线 | git `HEAD` = `3a7f75a`；工作树无其它源码改动（`STAGES.md` 另含 P2-2/P2-3 PLANNED 登记，与 P2-1 无关） | 只读 |

---

## 设计与实现对照

| 设计 V3 要求 | 实现位置 | 结论 |
|---|---|---|
| 迁移 `000034`/`000035` DDL、无 BEGIN/COMMIT/IF NOT EXISTS、down 顺序、FK CASCADE | `migrations/000034_*.sql`、`000035_*.sql` | 一致 |
| E2E 摘要 `Entries 70`、`UpFiles 35`、`FinalVersion 35`、Bytes/SHA/Manifest/Confusable | `e2e_schema_digest.go:16-21,72-73`、`e2e_bootstrap.go:29-30,67-68,171`、`migration_baseline_test.go:20,39-40` | 一致；digest/基线测试复跑 PASS |
| `Step.Needs` 为 `json:"needs"`（无 omitempty），其余 tag 与 `pipeline` 同构 | `workflow.go:22-37` vs `pipeline.go:23-41` | 一致 |
| canonical JSON + checksum（`sha256` 小写 hex），读取路径复验 `ErrChecksumMismatch` | `service.go:38-72,144,175,207,229`；`workflow_versioning.go:20-25,56,93,340-342` | Service 路径完整；Store 侧未校验 `definitionJSON == canonical`（N-01） |
| 状态机 `draft→validated→published→superseded`、仅 `draft` 可 `MarkValidated`、已发布不可变、`ErrInvalidTransition`/`ErrVersionImmutable` | `service.go:157-163,204-206`；`workflow_versioning.go:162-171,229-243,278-280` | 一致（部分边界哨兵见 N-05） |
| 回滚只切 `current_version_id` 且不改版本状态 | `service.go:221-239`；`workflow_versioning.go:255-297` | 一致 |
| 原子版本+事件事务、owner 过滤、append-only | `workflow_versioning.go:55-90,92-144,146-181,206-297`；`service.go:85-133` | 状态事件同事务、owner 过滤到位；`RecordSimulation` 例外（I-01） |
| 六类生命周期事件矩阵（type/subject/payload/actor/causation） | `service.go:113-114,130-131,158-159,188-189,216-217,236-237`；`workflow_versioning.go:46-53,189-203` | 类型齐全；`simulated` 缺 `WorkflowID`（I-01）、payload 缺键（N-02） |
| `aiJobTarget` 守卫/冲突文案/版本分支 `{published,superseded}`/`s.workflows==nil` 不回退/`def.AllowWrite=job.AllowWrite` | `aijob_target.go:110-120,142-178`；`workflow_adapter.go:8-43`；`app.go:100`；`server.go:48-49` | 一致；错误文案差异见 N-08 |
| 旧内联零回归、无 HTTP/前端/依赖/`internal/pipeline` 改动 | `git diff --stat`；`workflow_adapter_test.go:42-51` | 一致 |

---

## 测试证据/命令记录

1. `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/workflow ./internal/db ./internal/server ./internal/agent ./internal/capability ./internal/sessionverify ./internal/config/... ./internal/events/... ./internal/workspace ./internal/pipeline/... ./cmd/workbench -count=1`
   - 结果：**PASS**。workflow 0.006s、db 6.092s、server 30.878s、agent 0.008s、capability 0.005s、sessionverify 0.005s、config 0.012s、events 0.008s、workspace 0.009s、pipeline 1.215s、cmd 0.228s。
2. `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/workflow ./internal/db ./internal/server -run 'TestServiceLifecycle|TestServiceDisabledAndValidationErrors|TestWorkflowStoreSQLiteLifecycle|TestWorkflowVersionJobCompat|TestMigrationSchemaDigest|TestMigrationsBaselineSchema' -count=1`
   - 结果：**PASS**。workflow 1.028s、db 1.264s、server 2.303s。
3. `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...`、`CGO_ENABLED=1 go vet -tags sqlite_fts5 ./...`
   - 结果：**PASS**（`BUILD_VET_OK`）。
4. 未复跑：测试报告记录的临时二进制启动烟测（port 18088、schema=35、三表齐全）；HTTP/UI 与线上部署未执行（不在 P2-1 范围）。
5. T1~T6 兑现评估：T1 PASS（digest/基线复跑）；T2 PASS 但 **SQLite 事件矩阵断言未覆盖 `Simulate`**（`workflow_versioning_test.go:73-83` 未调用 `Simulate`，类型列表缺 `workflow.simulated`），且 `test-reports` 的 T2 “domain_events 事件矩阵”声明因此偏宽；T3 PASS（fake `memStore` 仅验 type 不验 `WorkflowID`）；T4 PASS（`workflow_adapter_test.go` 覆盖版本解析/AllowWrite/冲突/草稿拒绝/nil 服务/DTO 往返；未测“版本不存在/checksum 篡改”job 路径）；T5 PASS；T6 PASS（命令 1~3 复跑；烟测以报告记录为准）。

---

## 范围核对

- **新增/修改范围**与设计 §7 一致：4 个迁移文件、`internal/workflow` 3 个文件（设计列 `workflow.go/store.go/service.go`，实际 `Store` 接口在 `workflow.go`，无 `store.go`，见 N-07）、`internal/db/workflow_versioning.go` + 测试、`internal/server/workflow_adapter.go` + 测试；修改 `aijob_target.go`/`app.go`/`server.go`/`e2e_schema_digest.go`/`e2e_bootstrap.go`/`migration_baseline_test.go`/`CHANGELOG.md`。
- 无 `go.mod`、无 HTTP 路由、无前端、无 `internal/pipeline/**`、无 `internal/events/**`/`internal/agent/**` 变更。
- `CHANGELOG.md` 已补 P2-1 条目（新增/变更/兼容/摘要/测试）。
- 测试报告（`DEL-217`）采用 10.1 模板七节结构，含测试矩阵/证明范围/资产变更/特殊边界/测试缺陷（`TD-001`~`TD-003`）/未覆盖声明；元数据 Deliverable ID 与 MANIFEST 不一致（N-09）。
- 工作区 `.project-execution/project-management/STAGES.md` 另有 P2-2/P2-3 `PLANNED` 登记行，非本阶段实现产物，未纳入本次验收范围。

---

## 发现清单

### I-01（BLOCKING，正确性/审计/owner 过滤）：`workflow.simulated` 事件 `workflow_id` 为空且 `RecordSimulation` 跳过 owner 校验

- **证据**：
  - `internal/workflow/service.go:74-83` `event()` 只设置 `OrgID/UserID/Type/SubjectType/SubjectID/PayloadJSON/Actor`，**不设置 `WorkflowID`**。
  - `internal/workflow/service.go:188-190` `Simulate` 用 `event(orgID, userID, "workflow.simulated", "workflow_version", v.ID, ...)`，事件 `WorkflowID == ""`。
  - `internal/db/workflow_versioning.go:183-204` `RecordSimulation` 仅在 `if evt.WorkflowID != ""` 时校验 `workflow_definitions` 的 owner 存在性；`evt.WorkflowID` 为空时跳过校验，随后 `insertDomainEvent` 按空 `workflow_id` 插入（`workflow_versioning.go:46-53`）。对比其它状态方法均显式 `evt.WorkflowID = id`（`:78,136,172,244,288`）。
  - `internal/db/workflow_versioning.go:379-395` `ListDomainEvents(..., workflowID, ...)` 按 `workflow_id = ?` 过滤，因此模拟事件无法按工作流查询（`idx_domain_events_workflow` 索引失效于该事件）。
  - 测试缺口：`internal/db/workflow_versioning_test.go:73-83` 的 SQLite 生命周期测试未调用 `Simulate`，类型列表（`:81`）不含 `workflow.simulated`；`internal/workflow/service_test.go:246-253` 仅在 fake `memStore` 上断言 type 存在，不校验 `WorkflowID`；`test-reports/TEST_REPORT_WORKFLOW_VERSIONING.md:40-41` 声称 T2/T3 已覆盖事件矩阵。
- **影响**：P2-1 六大生命周期事件之一持久化失去与工作流的关联，P2-2 模式识别/按工作流审计回溯会缺失模拟记录；`RecordSimulation` 作为 Store 公开方法可被直调绕过归属/存在性校验（违反设计 §4.2:237“所有 Store 读写按 org_id,user_id 过滤/校验”及事件矩阵闭环）。
- **建议**：`Service.Simulate` 设置 `evt.WorkflowID = id`（或让 `event()` 接受/透传 workflowID）；`db.RecordSimulation` 要求 `evt.WorkflowID != ""` 并校验归属（必要时经 `subject_id` 反查版本归属），空值/跨 owner 返回 `ErrNotFound`/`ErrUnauthorizedOwner`；在 `TestWorkflowStoreSQLiteLifecycle` 增加 `Simulate` 调用并断言 `workflow.simulated` 的 `WorkflowID == wf.ID` 且能被 `ListDomainEvents(wf.ID)` 取回；同步修正测试报告 T2 覆盖声明。

### N-01（NON-BLOCKING，实现与设计偏差）：Store 未校验 `definitionJSON == canonical`

- **证据**：设计 §4.2:202 要求“Store 校验 `checksum == sha256(definitionJSON)` 且 `definitionJSON == canonical`，否则返回 `ErrChecksumMismatch`”；实现 `verifyWorkflowChecksum`（`workflow_versioning.go:20-25`）仅比较 `sha256(definitionJSON) == checksum`，`CreateDraft`（`:56`）/`SaveDraft`（`:93`）未做 canonical 等价比较；`workflow_versioning_test.go:23-25` 只验证了“Service 归一化非 canonical 输入”。
- **影响**：通过 Service 路径（`service.go:47-57` 写前 canonical、`parseCanonicalVersion :59-72` 读时 canonical 比较）不变量成立；仅直接调用 Store 写入非 canonical 但自洽 checksum 的行时可绕过，之后 Service 读会报 `ErrChecksumMismatch`。
- **建议**：在 Store 增加 canonical 校验（可由 `workflow` 包导出 `Canonicalize` 复用）或至少补测试与设计注记说明 canonical 由 Service 层保证。

### N-02（NON-BLOCKING，事件 payload 与设计矩阵不完全一致）

- **证据**：设计 §4.2:230 `workflow.draft_saved` payload `{version, checksum}`，实现 `service.go:130-131` 只有 `{"checksum":...}`；设计 §4.2:233 `workflow.published` payload `{version, checksum, previousVersionId}`，实现 `service.go:216-217` 只有 `version/checksum`（SQLite 层也未补 `previousVersionId`）；`CreateDraft` 用 `%q` 构造 `{"name":...}`（`service.go:113-114`），对含 `\x..`/`\v`/`\a` 等字符的名称可能生成非标准 JSON 转义（Go `strconv.Quote` 不等同 JSON 转义）。
- **影响**：审计/回滚链路缺少“上一发布版本/草稿版本号”上下文；极端名称可能使 `payload_json` 非合法 JSON。
- **建议**：payload 用 `json.Marshal(map[string]any{...})` 生成并补齐 `version`/`previousVersionId`，测试断言关键字段。

### N-03（NON-BLOCKING，返回 DTO）：`MarkValidated` 返回 `ValidatedAt = "now"` 字面量

- **证据**：`internal/db/workflow_versioning.go:179` `v.Status, v.ValidatedAt = "validated", "now"`，而数据库写入的是 `datetime('now')`（`:168-170`）。
- **影响**：直接调用 Store `MarkValidated` 得到的 `Version.ValidatedAt` 不是真实时间；Service 当前忽略返回值，未扩散到外部。
- **建议**：返回前重读该行或先取 `now` 再写入同一值；测试断言非空且为时间格式。

### N-04（NON-BLOCKING，防御纵深）：Store `Publish`/`MarkValidated` 未复验 checksum，`Validate` 依赖 Service 前置校验

- **证据**：`workflow_versioning.go:146-181`（`MarkValidated`）、`:206-253`（`Publish`）未调用 `verifyWorkflowChecksum`/canonical 检查；GOOD 路径由 `service.go:140-147,200-210` 的 `resolveVersion→parseCanonicalVersion` 兜底；`Rollback`（`:281-283`）与 `GetVersion`（`:340-342`）已复验。
- **建议**：Store 状态变更方法统一复验，或在设计中明确“读校验由 Service 负责”的边界。

### N-05（NON-BLOCKING，错误哨兵边界）：对已 `published`/`superseded` 版本 `Publish` 返回 `ErrInvalidTransition` 而非 `ErrVersionImmutable`

- **证据**：`workflow_versioning.go:229-231` `v.Status != "validated"` 一律返回 `ErrInvalidTransition`；设计 §4.2:206/221 对已发布/被取代版本的状态改动强调 `ErrVersionImmutable`（`MarkValidated` 已按此区分 `:162-167`）。
- **建议**：`Publish` 对 `published`/`superseded` 返回 `ErrVersionImmutable`、其余返回 `ErrInvalidTransition` 并补测试。

### N-06（NON-BLOCKING，测试质量/覆盖缺口）

- **证据**：① `internal/workflow/service_test.go:272-281` 注释“checksum mismatch via raw DB mutation”随后仅断言 `svc.GetVersion(ctx,1,2,"")` 返回 `ErrVersionNotFound`，未断言 `ErrChecksumMismatch`（真实 checksum 拒绝由 `workflow_versioning_test.go:27-30,85-89` 覆盖）；② SQLite 测试未调用 `Simulate`（见 I-01）；③ 未断言 `needs: []` 经 SQLite `definition_json` 读回后仍为非 nil 空切片（`workflow_versioning_test.go:17` 输入含 `needs:[]` 但未做读回断言）；④ T4（`workflow_adapter_test.go`）未覆盖“版本不存在/篡改 checksum”job 路径（设计 T4 列了篡改 checksum）；⑤ 事务内 `domain_events` 写入失败回滚、并发版本号分配未做故障注入/竞争测试（测试报告 `TD-001`/`TD-002` 已如实声明，可接受）。
- **建议**：修正 ① 使断言与注释一致，补 ②③④；`TD-001`/`TD-002` 保持声明即可。

### N-07（NON-BLOCKING，文件布局）：设计列出的 `internal/workflow/store.go` 未创建

- **证据**：设计 §7:252 列 `internal/workflow/{workflow.go,store.go,service.go}`；实际 `Store` 接口定义在 `internal/workflow/workflow.go:86-100`，无 `store.go`。
- **影响**：无功能影响，仅与设计文件清单不一致。
- **建议**：接受现状并在设计/实施报告注明，或补 `store.go` 拆分。

### N-08（NON-BLOCKING，错误文案）：`s.workflows==nil` 返回 `workflow.ErrDisabled`（文案 `workflow: disabled`）

- **证据**：设计 §5:247 期望错误 `workflow: service disabled`；实现 `aijob_target.go:152-153` 返回 `workflow.ErrDisabled`（`workflow.go:11` 文案 `workflow: disabled`），测试按 `errors.Is` 断言（`workflow_adapter_test.go:71`）。
- **建议**：统一文案或在设计中以哨兵为准；非功能影响。

### N-09（NON-BLOCKING，测试报告/治理元数据）

- **证据**：`test-reports/TEST_REPORT_WORKFLOW_VERSIONING.md:5` Deliverable ID 写 `TEST-DEL-P2-1`，与 `MANIFEST.md:26` 的 `DEL-217` 不一致；T2/T3 行对事件矩阵覆盖描述未反映 SQLite 未调用 `Simulate`（见 I-01）；`MANIFEST.md:13` 头部仍 `Manifest Version：V1`；`DEL-218` 状态 NOT_CREATED 待 Maintainer 更新。
- **建议**：统一 ID/更新 Manifest；I-01 修复后同步更新测试报告证据与声明。

### N-10（NON-BLOCKING，并发语义）：`Rollback` 的 `fromVersionId` 在事务外读取

- **证据**：`internal/workflow/service.go:232-238` 先 `GetWorkflow` 取 `CurrentVersionID` 填入 `workflow.rolled_back` payload，再调用 `store.Rollback`；并发 `SaveDraft`/`Publish` 下 payload 的 `fromVersionId` 可能滞后于实际切换前值。
- **建议**：由 Store `Rollback` 在事务内读取原 `current_version_id` 生成 payload（或接受该审计近似并注明）。

---

## 结论与验收建议

- **整体结论**：**FAIL**（1 项 BLOCKING：**I-01**；10 项 NON-BLOCKING：N-01~N-10）。
  - 实现与设计 V3 的主干（迁移/E2E 摘要、DTO/canonical/状态机/不可变、SQLite 事务与 owner 过滤、server 守卫与 job 兼容、范围约束）均已正确落地；复跑的相关包测试、`-race`、`build`、`vet` 全部 PASS。
  - 但 `workflow.simulated` 事件 `workflow_id` 为空且 `RecordSimulation` 归属校验可被跳过（I-01），事件矩阵与 owner 过滤未完整兑现，且现有测试与测试报告的“事件矩阵 PASS”声明未覆盖该路径——属于具体正确性/审计缺陷与证据不足，需修复后复审。
- **是否可验收**：**暂不建议验收通过，不建议 commit/push 授权**。建议 Implementer 修复 I-01 并补真实 SQLite `Simulate` 断言，顺带处理 N-01~N-06（尤其 N-01 Store canonical 校验、N-02 payload 字段、N-06 无效断言），更新实现/测试报告后提交第 2 轮实施复审。
- **声明**：本次仅静态审查与只读命令（`git rev-parse`/`git status`/`git diff`/读文件、`go test`/`go build`/`go vet` 复跑；未修改任何文件，仅创建本报告文件 `IMPLEMENTATION_REVIEW_WORKFLOW_VERSIONING.md`（`DEL-218`））。审查结论不代表用户验收、批准或提交/部署授权；Manifest 中 `DEL-218` 的登记与状态由 Maintainer 按治理流程更新。
