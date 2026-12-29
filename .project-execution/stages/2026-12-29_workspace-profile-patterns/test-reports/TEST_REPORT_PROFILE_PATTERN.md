# P2-2 Workspace Profile 与渐进式固化测试报告（10.1 模板）

## 文档元数据

- Deliverable ID：`TEST-DEL-P2-2`（登记于 `2026-12-29_workspace-profile-patterns/MANIFEST.md`）
- 阶段标识（目录名）：`2026-12-29_workspace-profile-patterns`
- Task ID：`TASK-001`
- Version：V1
- Status：`SUBMITTED`
- Owner Role：Maintainer（验证执行）
- 关联测试计划：`DESIGN_PROFILE_PATTERN.md` §7（T1~T6）
- 被执行实现版本 / 分支：`main`（工作树实现，尚未 commit；基于 `9b6c718`）
- 测试环境与工具链：Linux，`CGO_ENABLED=1 go test -tags sqlite_fts5`，testify，`-race`
- Created At / Updated At：`2026-12-29`（具体时刻 `UNAVAILABLE`）

## 1. 测试对象与执行证据

- 测试范围：`internal/profile`、`internal/pattern`、迁移 000036 与 E2E 摘要、`internal/db/workspace_profiles.go`/`execution_events_read.go`、`internal/server/{profile_adapter,pattern_adapter}.go` 与 `aichat.go` 接入。
- 实际执行命令与结果：
  1. `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/profile ./internal/pattern ./internal/workflow ./internal/db ./internal/server ./internal/agent ./internal/capability ./internal/sessionverify ./internal/config/... ./internal/events/... ./internal/workspace ./internal/pipeline/... ./cmd/workbench -count=1` — PASS（profile 0.005s、pattern 0.005s、workflow 0.005s、db 6.737s、server 31.567s、agent 0.013s、capability 0.009s、sessionverify 0.007s、config 0.015s、events 0.016s、workspace 0.026s、pipeline 1.221s、cmd 0.316s）。
  2. `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/profile ./internal/pattern ./internal/db ./internal/server -run 'TestProfileServiceLifecycle|TestNormalizeToolNamePrivacy|TestExtractClusterAndBuildDraft|TestWorkspaceProfilesStoreSQLite|TestReadExecutionEventsOwnerFilter|TestActiveProfileDefaultGateway|TestSuggestAndConfirmPattern|TestMigrationSchemaDigest|TestMigrationsBaselineSchema' -count=1` — PASS（profile 1.019s、pattern 1.024s、db 1.353s、server 3.474s）。
  3. `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...`、`go vet -tags sqlite_fts5 ./...` — PASS。
  4. 临时二进制启动烟测（port 18089，临时 DB）— `/` 200、`/api/userinfo` 401、schema=36、`workspace_profiles` 表存在。
- 未执行项：HTTP/UI 生命周期入口（P2-2 不提供）、线上 `:8001` 部署（未授权）。

## 2. 执行摘要

- 测试目标总数：6（T1~T6）
- `PASS`：6
- `FAIL`：0
- `UNKNOWN`：0
- `NOT COVERED`：2（HTTP/UI 入口、线上部署；均不在 P2-2 范围）
- 结论摘要：迁移/E2E 摘要、Profile 唯一 active 与事件、脱敏/聚类/草案、Confirm 门禁与 chat 网关最小接入均有真实断言与执行证据。

## 3. 测试矩阵与测试意图一致性

| 测试目标 | 测试用例 / 函数 | 追溯关系 | 测试目的摘要 | 实际断言与证据 | 状态 | 实际证明范围 | 未证明范围 |
|---|---|---|---|---|---|---|---|
| T1 迁移/E2E | `internal/db/e2e_schema_digest_test.go`、`migration_baseline_test.go`、`TestOpenE2EFreshBootstrap*` | §6 → 72/36/36 | schema 摘要与新表/列 | 全量 `internal/db` PASS；烟测 version=36 且 `workspace_profiles` 存在 | PASS | 本地 SQLite 迁移/E2E 摘要 | 线上生产库升级演练 |
| T2 Profile Store/Service | `internal/profile/service_test.go`、`internal/db/workspace_profiles_test.go` | §4 → 唯一 active/事务事件/owner | 创建/更新/激活与事件 | 唯一 active 切换、重名错误、owner 拒绝、非法名、updated 保留 active、`profile.created/updated/activated` 事件 | PASS | 内存 fake 与真实 SQLite | 多连接并发激活竞争 |
| T3 模式脱敏/聚类/草案 | `internal/pattern/pattern_test.go` | §5.1 → 严格正则/顺序 needs | URL/路径/邮箱拒绝、顺序草案 | 9 类非法名拒绝、`tool.call`/`step.started` 归一、聚类去重/阈值/窗口、草案 `pipeline.Definition.Validate()` 与 `Layers()` 逐层单步 | PASS | 纯函数 | 动态 MCP 工具注册表分类（由 T4 验证） |
| T4 Suggest/Confirm 门禁 | `internal/server/pattern_adapter_test.go`（`TestSuggestAndConfirmPattern`） | §5.2 → 只读建议/确认建 draft/绝不 Publish | 真实事件→建议→确认 | 真实 `execution_events`（chat `tool.call`+workflow `step.started`/`step.finished`）；写工具剔除、URL 不泄露、一步一信号、伪造 key 返回 `ErrPatternNotFound`、Confirm 只建 draft 且模拟通过、disabled 错误 | PASS | 本地 SQLite + 工具注册表 | HTTP 确认入口 |
| T5 Profile 最小接入 | `internal/server/profile_adapter_test.go`（`TestActiveProfileDefaultGateway`） | §5.2/chat → 仅空网关生效 | active Profile 网关生效与显式网关零回归 | HTTP chat 断言 `req.Gateway==""` 使用 `m2`、显式 `g1` 使用 `m1` | PASS | HTTP chat 路由与 stub 上游 | 网关不可用 warn 分支（代码审阅） |
| T6 回归/构建 | 命令 #1~#4 | §7 → 全量/构建/烟测 | 零回归与 schema=36 | 全部 PASS | PASS | 服务启动与相关包回归 | 线上部署 |

## 4. 测试目的注释与证据一致性检查

- 新增测试目的说明、辅助函数职责、特殊类型证明边界：`PASS`（testify 断言，无注释超出断言的 `BLOCKING` 缺陷）。
- 测试缺陷（非阻断）：
  - `TD-001`：`TestActiveProfileDefaultGateway` 未单独断言 active Profile 网关不可用时的 `slog.Warn` 回退分支（LOW）。
  - `TD-002`：`TestWorkspaceProfilesStoreSQLite` 未做多 goroutine 并发激活竞争断言（LOW，唯一部分索引兜底由 DDL 审阅支持）。
  - `TD-003`：`TestSuggestAndConfirmPattern` 未覆盖 `ConfirmPattern` 后用户显式 `Publish` 的完整链路（P2-1 已有独立测试，LOW）。

## 5. 测试资产变更

- 新增测试：`internal/profile/service_test.go`、`internal/pattern/pattern_test.go`、`internal/db/workspace_profiles_test.go`、`internal/server/{profile_adapter,pattern_adapter}_test.go`；更新 `internal/db/migration_baseline_test.go` 增 `workspace_profiles` 表与列断言；既有 E2E digest 测试仅因常量更新而通过，未改断言语义。
- 删除/合并既有测试：无；改变既有测试意图：无（L3 不适用）。
- 断言标准变化：无；Mock/持久化边界：真实 SQLite 覆盖 Profile Store、事件读取与 Suggest/Confirm，`memStore` 仅用于 Service 编排。
- 确认：未因注释缺失删测试、未改语义、未降断言、未用 Mock 替代关键真实持久化边界。

## 6. 特殊测试与证明边界

- 并发：`-race` PASS（核心用例）；未做并发激活竞争压力。
- 故障注入：非法/URL/路径/邮箱工具名、写工具/未知工具剔除、伪造 key、owner 不匹配、disabled 服务。
- 崩溃恢复 / Fuzz / Benchmark：`NOT COVERED`。
- 明确未证明内容：HTTP/UI 入口、线上部署、多连接并发激活。

## 7. 失败、未执行与未覆盖分析

- 实施期修复：`internal/pattern.NormalizeUses` 统一接受裸名与 `tool/<name>`（修复 `ExtractSignature` 对已归一 StepSignal.Name 重复加前缀导致的失败）；测试夹具修正为真实 chat/workflow 两条路径（避免同一执行混发 `tool.call` 与 `step.started` 造成重复信号）。
- 未执行：HTTP/UI 与线上部署（不在 P2-2 范围/未授权）。

## 实施审查 I-01/I-02 整改后复测

| 命令 | 结果 |
|---|---|
| `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/profile ./internal/pattern ./internal/workflow ./internal/db ./internal/server ./internal/agent ./internal/capability ./internal/sessionverify ./internal/config/... ./internal/events/... ./internal/workspace ./internal/pipeline/... ./cmd/workbench -count=1` | PASS：profile 0.005s、pattern 0.005s、db 6.373s、server 31.202s 等 |
| `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/profile ./internal/pattern ./internal/db ./internal/server -run 'TestProfileServiceLifecycle|TestNormalizeToolNamePrivacy|TestExtractClusterAndBuildDraft|TestWorkspaceProfilesStoreSQLite|TestReadExecutionEventsOwnerFilter|TestActiveProfileDefaultGateway|TestSuggestAndConfirmPattern|TestMigrationSchemaDigest|TestMigrationsBaselineSchema' -count=1` | PASS：profile 1.018s、pattern 1.026s、db 1.347s、server 3.482s |
| `go build` / `go vet` | PASS |

- 新增断言：混合租户同序列分别聚类；SQLite `YYYY-MM-DD HH:MM:SS` 超期执行被窗口过滤。
