# P2-1 工作流版本化底座测试报告（10.1 模板）

## 文档元数据

- Deliverable ID：`TEST-DEL-P2-1`（登记于 `2026-12-29_workflow-versioning/MANIFEST.md`）
- 阶段标识（目录名）：`2026-12-29_workflow-versioning`
- Task ID：`TASK-001`
- Version：V1
- Status：`SUBMITTED`
- Owner Role：Maintainer（验证执行）
- 关联测试计划：`DESIGN_WORKFLOW_VERSIONING.md` §7（T1~T6）
- 被执行实现版本 / 分支：`main`（工作树实现，尚未 commit；基于 `3a7f75a`）
- 测试环境与工具链：Linux，`CGO_ENABLED=1 go test -tags sqlite_fts5`，testify，`-race`
- Created At / Updated At：`2026-12-29`（具体时刻 `UNAVAILABLE`）

## 1. 测试对象与执行证据

- 测试范围：`internal/workflow`、`internal/db/workflow_versioning.go` + 迁移/E2E 摘要、`internal/server/workflow_adapter.go` 与 `aijob_target.go` 兼容分支。
- 实际执行命令与结果：
  1. `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/workflow ./internal/db ./internal/server ./internal/agent ./internal/capability ./internal/sessionverify ./internal/config/... ./internal/events/... ./internal/workspace ./internal/pipeline/... ./cmd/workbench -count=1` — PASS（workflow 0.005s、db 6.167s、server 31.021s、agent 0.009s、capability 0.007s、sessionverify 0.013s、config 0.020s、events 0.008s、workspace 0.021s、pipeline 1.217s、cmd 0.294s）。
  2. `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/workflow ./internal/db ./internal/server -run 'TestServiceLifecycle|TestServiceDisabledAndValidationErrors|TestWorkflowStoreSQLiteLifecycle|TestWorkflowVersionJobCompat|TestMigrationSchemaDigest|TestMigrationsBaselineSchema' -count=1` — PASS（workflow 1.022s、db 1.255s、server 2.302s）。
  3. `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...`、`go vet -tags sqlite_fts5 ./...` — PASS。
  4. 临时二进制启动烟测（port 18088，临时 DB）— `/` 200、`/api/userinfo` 401、`schema_migrations=35`、三表齐全。
- 未执行项：HTTP/UI 入口（P2-1 不提供）、线上 `:8001` 部署（未授权）。

## 2. 执行摘要

- 测试目标总数：6（T1~T6）
- `PASS`：6
- `FAIL`：0
- `UNKNOWN`：0
- `NOT COVERED`：2（HTTP/UI 生命周期入口、线上部署；均不在 P2-1 范围）
- 结论摘要：迁移/E2E 摘要、状态机与版本不可变、事务与事件矩阵、job 兼容与 fake Store 替换性均有真实断言与执行证据。

## 3. 测试矩阵与测试意图一致性

| 测试目标 | 测试用例 / 函数 | 追溯关系 | 测试目的摘要 | 实际断言与证据 | 状态 | 实际证明范围 | 未证明范围 |
|---|---|---|---|---|---|---|---|
| T1 迁移/E2E | `internal/db/e2e_schema_digest_test.go`、`migration_baseline_test.go`、`TestOpenE2EFreshBootstrap*` | §6/§7 → Entries 70、UpFiles 35、FinalVersion 35 | schema 摘要与新表/列齐全 | 全量 `internal/db` PASS；烟测 version=35 且三表存在 | PASS | 本地 SQLite 迁移/E2E 摘要 | 线上既有生产库升级演练 |
| T2 Store 语义 | `internal/db/workflow_versioning_test.go`（`TestWorkflowStoreSQLiteLifecycle`） | §4.2 → 原子版本+事件/不可变/回滚/隔离 | 真实 SQLite 生命周期 | checksum 拒绝、已发布 MarkValidated 拒绝、发布后 SaveDraft 不改旧版本、回滚切 current_version_id、owner 隔离、domain_events 事件矩阵、篡改 definition_json 拒绝 | PASS | 单库事务与 SQLite 约束 | 多连接并发写版本号竞争 |
| T3 Service 生命周期 | `internal/workflow/service_test.go`（`TestServiceLifecycle`、`TestServiceDisabledAndValidationErrors`） | §4.2 → CreateDraft→Validate→Simulate→Publish→Rollback | fake Store 注入与错误路径 | 未验证发布拒绝、warnings 返回、published 再次 Validate 只读不写、发布后新草稿、回滚到 superseded/draft 拒绝、事件矩阵、ErrDisabled/ErrValidationFailed | PASS | 服务编排与 fake 可替换性 | 真实 HTTP 调用 |
| T4 job 兼容 | `internal/server/workflow_adapter_test.go`（`TestWorkflowVersionJobCompat`） | §5 → `workflowVersionId` 与旧内联兼容 | 版本引用解析与授权权威 | 已发布版本解析、`job.AllowWrite` 权威、旧内联零回归、版本+inline 冲突拒绝、草稿/draft 拒绝、`s.workflows==nil` 返回 ErrDisabled、DTO 往返 | PASS | 本地 Service + DB 解析 | 通过 HTTP 创建带版本引用的 job |
| T5 可替换性 | `TestServiceLifecycle`、`TestWorkflowVersionJobCompat` | §3 → fake Store/校验/告警注入 | 契约可替换 | fake `memStore` 驱动完整生命周期；`newWorkflowService` 注入真实 `*db.DB` | PASS | 进程内契约注入 | 外部插件实现（P2-3） |
| T6 回归/构建 | 命令 #1~#4 | §7 → 全量零回归 | 相关包/`-race`/build/vet/烟测 | 全部 PASS，`-race` 覆盖核心用例 | PASS | 服务启动与相关包回归 | 线上部署 |

## 4. 测试目的注释与证据一致性检查

- 新增测试目的说明、辅助函数职责、特殊类型证明边界：`PASS`（testify 断言，无注释超出断言的 `BLOCKING` 缺陷）。
- 测试缺陷（非阻断）：
  - `TD-001`：`TestWorkflowStoreSQLiteLifecycle` 未注入事务中 `domain_events` 写入失败以断言版本回滚；Store 事务路径由 SQL 顺序与 `defer tx.Rollback()` 审阅支持，未由故障注入测试证明（LOW）。
  - `TD-002`：并发 `SaveDraft` 版本号分配未做多 goroutine 竞争断言（LOW）。
  - `TD-003`：`TestServiceLifecycle` 的 `memStore` 未对 `MarkValidated` 已发布版本返回 `ErrVersionImmutable`（fake 返回），真实 SQLite 的不可变断言由 `TestWorkflowStoreSQLiteLifecycle` 覆盖；两层分工明确（LOW）。

## 5. 测试资产变更

- 新增测试：`internal/workflow/service_test.go`、`internal/db/workflow_versioning_test.go`、`internal/server/workflow_adapter_test.go`；更新 `internal/db/migration_baseline_test.go` 增加三表与关键列断言；既有 E2E digest 测试仅因常量更新而通过，未改断言语义。
- 删除/合并既有测试：无；改变既有测试意图/语义：无（L3 不适用）。
- 断言标准变化：无；Mock/持久化边界：真实 SQLite 覆盖 Store 与 job 兼容，fake `memStore` 仅用于 Service 编排。
- 确认：未因注释缺失删测试、未改语义、未降断言、未用 Mock 替代关键真实持久化边界。

## 6. 特殊测试与证明边界

- 并发：`-race` PASS（核心用例）；未做并发版本分配压力。
- 故障注入：checksum 篡改、未验证发布、草稿回滚、`s.workflows==nil`、owner 不匹配。
- 崩溃恢复 / Fuzz / Benchmark：`NOT COVERED`。
- 明确未证明内容：HTTP/UI 生命周期入口、线上生产库升级与部署、多连接并发写。

## 7. 失败、未执行与未覆盖分析

- 实施期修复：`e2e_schema_digest.go` canonical 清单补齐两行后 digest 测试通过；测试夹具中 `AIJob` owner 字段与 `json.RawMessage` 类型修正；`Validate` 返回 2 值的调用签名修正。
- 未执行：HTTP/UI 与线上部署（不在 P2-1 范围/未授权）。

## 实施审查 I-01 整改后复测

| 命令 | 结果 |
|---|---|
| `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/workflow ./internal/db ./internal/server ./internal/agent ./internal/capability ./internal/sessionverify ./internal/config/... ./internal/events/... ./internal/workspace ./internal/pipeline/... ./cmd/workbench -count=1` | PASS：workflow 0.005s、db 6.107s、server 30.585s 等 |
| `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/workflow ./internal/db ./internal/server -run 'TestServiceLifecycle|TestServiceDisabledAndValidationErrors|TestWorkflowStoreSQLiteLifecycle|TestWorkflowVersionJobCompat|TestMigrationSchemaDigest|TestMigrationsBaselineSchema' -count=1` | PASS：workflow 1.022s、db 1.255s、server 2.296s |
| `go build` / `go vet` | PASS |

- 新增断言：SQLite `Simulate` 生成 `workflow.simulated` 且按 `workflow_id` 查询可见；跨 owner `RecordSimulation` 返回 `ErrNotFound`。
