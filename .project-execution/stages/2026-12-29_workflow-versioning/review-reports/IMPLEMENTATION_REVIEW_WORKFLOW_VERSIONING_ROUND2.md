# 工作流版本化底座（P2-1）独立实施审查报告（第 2 轮，I-01 整改复审）

## 首屏摘要（面向人）

- **一句话结论**：**PASS**。第 1 轮实施审查唯一阻断项 **I-01 已关闭**：`Service.Simulate` 现为 `workflow.simulated` 事件设置 `evt.WorkflowID = id`（`internal/workflow/service.go:188-190`）；`DB.RecordSimulation` 强制 `WorkflowID` 非空并在事务内校验 `workflow_definitions` 的 `org_id/user_id` 归属（`internal/db/workflow_versioning.go:183-205`，空值或归属不匹配返回 `ErrNotFound`）；真实 SQLite 测试已调用 `Simulate` 并断言 `workflow.simulated` 经 `ListDomainEvents(wf.ID)` 可见、事件 `WorkflowID == wf.ID`、跨 owner `RecordSimulation` 返回 `ErrNotFound`（`internal/db/workflow_versioning_test.go:32-35,77-87`）；`memStore.RecordSimulation` 同步强制非空 `WorkflowID` 与存在性（`internal/workflow/service_test.go:79-91`）。我复跑全量相关包测试、`-race` 核心用例、`build`、`vet` 均 **PASS**；整改未引入新阻断，改动范围仍限于 P2-1 既有文件（18 项工作树变更，无新增 HTTP/前端/依赖/`internal/pipeline`）。第 1 轮 N-01~N-10 非阻断项未在本次整改范围、保持非阻断；另有 2 条新的轻微测试建议（R-01/R-02）。
- **当前状态**：`DEL-219` 第 2 轮独立实施审查完成（静态只读 + 只读复跑；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；无阻断项，建议进入用户验收与后续 commit/push 授权流程（授权本身由用户决定）。
- **用户需要做什么**：可按治理流程进行 P2-1 验收与 commit/push 授权；可选择在后续小修中处理 N-01~N-10 及 R-01/R-02（非阻断，不影响本次验收）。
- **关键要点**：
  1. **I-01 已关闭**（证据见上及各节）；真实 SQLite 测试中事件类型循环现包含 `workflow.simulated`（`workflow_versioning_test.go:85`），且所有事件断言 `WorkflowID == wf.ID`（`:83`），与修复后实现一致。
  2. **未引入新阻断**：`RecordSimulation` 现在对所有调用强制非空 `WorkflowID` 与归属校验；`Service.Simulate` 在 `resolveVersion`（已校验 owner 与版本归属）后设置 `WorkflowID=id`；`service_test.go:206-209` 的 `Simulate` 在 fake Store 下仍通过；其余包测试/构建/vet 全 PASS。
  3. **范围未扩大**：`git status --short` 中非 `.project-execution` 变更仍为第 1 轮审查的 18 项（7 个修改 + 11 个新增文件），本次整改仅改 `internal/workflow/service.go`、`service_test.go`、`internal/db/workflow_versioning.go`、`workflow_versioning_test.go` 及报告补充章节。
  4. **残留非阻断**：第 1 轮 N-01~N-10（Store canonical 校验、事件 payload 字段、`ValidatedAt="now"`、测试断言缺口、测试报告 ID `TEST-DEL-P2-1` vs `DEL-217` 等）保持原状，非阻断；新增 R-01（fake `memStore` 未校验 `OrgID/UserID` 匹配）等仅建议。
- **命令摘录**：① 全量相关包 `go test` PASS（11 包）；② 核心用例 `-race` PASS（workflow 1.025s、db 1.260s、server 2.303s）；③ `go build`/`go vet` PASS（`BUILD_VET_OK`）。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-219` |
| Stage | `2026-12-29_workflow-versioning` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-29 |
| 文档类型 | `IMPLEMENTATION_REVIEW`（第 2 轮，I-01 整改复审） |
| 审查对象 | I-01 整改后的工作树实现（基线 `3a7f75a`，未提交） |
| 前序审查 | `DEL-218` 第 1 轮实施审查（FAIL：仅 I-01） |
| 设计基线 | `DEL-211` V3（`DEL-214` CONDITIONAL PASS，0 阻断） |
| 授权决策 | `DEL-215` / `DEC-20261229-005` |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer（非 Maintainer/Designer/Implementer），未参与 P2-1 设计与实施/整改；仅依据只读源码/文档、`git status` 与只读复跑命令审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户验收、批准或提交授权。 |
| 本轮结论 | **PASS**（0 项 BLOCKING；I-01 已关闭；R-01/R-02 与 N-01~N-10 为 NON-BLOCKING） |

---

## 审查对象/命令记录

- **整改文件**：`internal/workflow/service.go`（`Simulate` 补 `evt.WorkflowID = id`）、`internal/workflow/service_test.go`（`memStore.RecordSimulation` 守卫）、`internal/db/workflow_versioning.go`（`RecordSimulation` 强制归属校验）、`internal/db/workflow_versioning_test.go`（SQLite `Simulate` 事件与跨 owner 断言）；`IMPLEMENTATION_REPORT_WORKFLOW_VERSIONING.md` 新增“实施审查 I-01 整改”章节；`TEST_REPORT_WORKFLOW_VERSIONING.md` 新增“实施审查 I-01 整改后复测”章节。
- **Manifest**：`MANIFEST.md` 登记 `DEL-215`~`DEL-217`、`DEL-218` VERIFIED、`DEL-219` NOT_CREATED（文件头部仍 `Manifest Version：V1`，交付物已 V6 迭代）。
- **只读命令与结果**：
  1. `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/workflow ./internal/db ./internal/server ./internal/agent ./internal/capability ./internal/sessionverify ./internal/config/... ./internal/events/... ./internal/workspace ./internal/pipeline/... ./cmd/workbench -count=1` → **PASS**（workflow 0.006s、db 6.115s、server 30.955s、agent 0.005s、capability 0.006s、sessionverify 0.006s、config 0.010s、events 0.006s、workspace 0.008s、pipeline 1.215s、cmd 0.234s）。
  2. `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/workflow ./internal/db ./internal/server -run 'TestServiceLifecycle|TestServiceDisabledAndValidationErrors|TestWorkflowStoreSQLiteLifecycle|TestWorkflowVersionJobCompat|TestMigrationSchemaDigest|TestMigrationsBaselineSchema' -count=1` → **PASS**（workflow 1.025s、db 1.260s、server 2.303s）。
  3. `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...`、`CGO_ENABLED=1 go vet -tags sqlite_fts5 ./...` → **PASS**（`BUILD_VET_OK`）。
  4. `git status --short --untracked-files=all`（过滤 `.project-execution` 后仍为既有 18 项实现变更，无新增文件）；未复跑测试报告中的临时二进制烟测（非本轮必跑，保留原报告记录）。

---

## I-01 关闭核对

| 要求 | 实现/测试证据 | 结论 |
|---|---|---|
| `Service.Simulate` 设置 `evt.WorkflowID = id` | `internal/workflow/service.go:167-195`，`evt.WorkflowID = id` 位于 `:190`；事件仍为 `workflow.simulated` / `workflow_version` / `v.ID` / payload counts（`:188-189`）；`resolveVersion` 先校验 owner/版本归属（`:171-174,241-257`） | 通过 |
| `DB.RecordSimulation` 强制非空 `WorkflowID` 与 owner/存在性校验 | `internal/db/workflow_versioning.go:183-205`：`:189-191` `if evt.WorkflowID == "" { return workflow.ErrNotFound }`；`:192-199` `SELECT COUNT(*) FROM workflow_definitions WHERE id=? AND org_id=? AND user_id=?`，`count==0` 返回 `ErrNotFound`；事务内插入并提交，错误路径由 `defer tx.Rollback()` 回滚 | 通过 |
| 真实 SQLite 测试调用 `Simulate` 并断言按 `workflow_id` 查询可见 | `internal/db/workflow_versioning_test.go:32-35` `svc.Simulate(ctx, 1, 2, wf.ID, v1.ID)` 并断言无错误；`:78-87` `ListDomainEvents(ctx, 1, 2, wf.ID, "", 50)` 遍历断言 `e.WorkflowID == wf.ID`（`:83`）且类型包含 `workflow.simulated`（`:85`） | 通过 |
| 跨 owner 拒绝 | `internal/db/workflow_versioning_test.go:35` `d.RecordSimulation(ctx, DomainEvent{OrgID: 1, UserID: 999, WorkflowID: wf.ID, Type: "workflow.simulated"})` 断言 `ErrNotFound` | 通过 |
| `memStore` 同步 | `internal/workflow/service_test.go:79-91` `RecordSimulation` 对 `WorkflowID == ""` 返回 `ErrNotFound`，对 `m.wf[evt.WorkflowID].ID == ""` 返回 `ErrNotFound`，再记录事件；`TestServiceLifecycle:206-209` `Simulate` 与 `:252-259` 事件矩阵在 fake 下通过 | 通过（owner 字段校验见 R-01） |
| 报告补充章节 | `IMPLEMENTATION_REPORT_WORKFLOW_VERSIONING.md` 新增“实施审查 I-01 整改”；`TEST_REPORT_WORKFLOW_VERSIONING.md` 末尾新增整改后复测表与新增断言说明 | 通过 |

- **I-01 结论**：**已关闭**。无残留，未引入回归。

---

## 新发现问题（均 NON-BLOCKING）

### R-01（NON-BLOCKING，fake 测试一致性）：`memStore.RecordSimulation` 未校验 `OrgID/UserID` 归属

- **证据**：`internal/workflow/service_test.go:79-91` 仅检查 `evt.WorkflowID` 非空与 `m.wf[evt.WorkflowID].ID != ""`，未比对 `m.wf[evt.WorkflowID].OrgID/UserID == evt.OrgID/evt.UserID`；真实 SQLite `RecordSimulation` 已校验（`workflow_versioning.go:192-198`），且 `Service.Simulate` 前置 `resolveVersion` 已做 owner 校验，故不影响生产路径。
- **建议**（可选）：在 fake 中补 `wf.OrgID != evt.OrgID || wf.UserID != evt.UserID` 返回 `ErrNotFound`，保持契约一致。

### R-02（NON-BLOCKING，测试断言补强）：`RecordSimulation` 空 `WorkflowID` 拒绝未被显式断言

- **证据**：`workflow_versioning_test.go:35` 只断言跨 owner 拒绝；空 `WorkflowID` 分支（`workflow_versioning.go:189-191`）没有直接调用断言（仅由代码审阅确认）。
- **建议**（可选）：补 `d.RecordSimulation(ctx, DomainEvent{OrgID:1, UserID:2, Type:"workflow.simulated"})` 断言 `ErrNotFound`。

### N-01~N-10（第 1 轮非阻断项，保持原状，本次整改范围外）

- 第 1 轮 `DEL-218` 已列出的 10 项 NON-BLOCKING 未在本次 I-01 整改中处理：Store 未按设计 §4.2:202 校验 `definitionJSON == canonical`（`workflow_versioning.go:20-25,56,93`，Service 层已兜底）；`draft_saved`/`published` 事件 payload 缺 `version`/`previousVersionId`（`service.go:130-131,217-218`）；`MarkValidated` 返回 `ValidatedAt="now"`（`workflow_versioning.go:179`）；Store `Publish`/`MarkValidated` 未复验 checksum；`Publish` 对已发布/已取代版本返回 `ErrInvalidTransition`；`service_test.go:278-284` “checksum mismatch” 实际断言 `ErrVersionNotFound`；T4 缺“版本不存在/篡改 checksum”job 路径；无 `internal/workflow/store.go`（设计清单）；`ErrDisabled` 文案 `workflow: disabled`；测试报告元数据 Deliverable ID 仍为 `TEST-DEL-P2-1`（MANIFEST 为 `DEL-217`）；`Rollback` 的 `fromVersionId` 在事务外读取。均不影响 I-01 关闭与本次验收，可在后续迭代处理。

---

## 结论与验收建议

- **整体结论**：**PASS**（**0 项 BLOCKING**；I-01 已关闭；无新阻断；R-01/R-02 与 N-01~N-10 为 NON-BLOCKING/可选改进）。
  - 整改精准且最小化：`service.go:190` 补 `evt.WorkflowID = id`；`workflow_versioning.go:189-199` 强制 `WorkflowID` 非空与 owner 存在性；真实 SQLite 测试实际调用 `Simulate` 并从 `ListDomainEvents(wf.ID)` 断言 `workflow.simulated` 可见且 `WorkflowID == wf.ID`（`workflow_versioning_test.go:32-35,77-87`），跨 owner 返回 `ErrNotFound`；`memStore` 同步守卫（`service_test.go:79-91`）；实施/测试报告已补整改与复测章节。
  - 我复跑的全量相关包测试、`-race` 核心用例、`build`、`vet` 全部 PASS，测试证据真实有效。
- **是否可验收**：**建议通过独立实施审查，可进入用户验收与 commit/push 授权流程**（验收/提交/部署授权仍由用户与治理流程决定，本报告不代表用户验收或授权）。R-01/R-02 与 N-01~N-10 建议在后续小修或 P2-2 前处理，不阻断本次验收。
- **声明**：本次仅静态审查与只读命令（`git status`、读文件、`go test`/`go build`/`go vet` 复跑；未修改任何既有文件，仅创建本报告文件 `IMPLEMENTATION_REVIEW_WORKFLOW_VERSIONING_ROUND2.md`（`DEL-219`））。Manifest 中 `DEL-219` 的登记与状态由 Maintainer 按治理流程更新。
