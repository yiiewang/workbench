# P3-1 声明式业务对象引擎测试报告（10.1 模板）

## 文档元数据

- Deliverable ID：`TEST-DEL-P3-1`（登记于 `2026-12-29_declarative-business/MANIFEST.md`）
- 阶段标识（目录名）：`2026-12-29_declarative-business`
- Task ID：`TASK-001`
- Version：V1
- Status：`SUBMITTED`
- Owner Role：Maintainer（验证执行）
- 关联测试计划：`DESIGN_DECLARATIVE_BUSINESS.md` §7（T1~T6）
- 被执行实现版本 / 分支：`main`（工作树实现，尚未 commit；基于 `d4860d3`）
- 测试环境与工具链：Linux，`CGO_ENABLED=1 go test -tags sqlite_fts5`，testify，`-race`
- Created At / Updated At：`2026-12-29`（具体时刻 `UNAVAILABLE`）

## 1. 测试对象与执行证据

- 测试范围：`internal/business`、迁移 000038 与 E2E 摘要、`internal/db/business_objects.go`、`internal/server/business_adapter.go`。
- 实际执行命令与结果：
  1. `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/business ./internal/plugin ./internal/profile ./internal/pattern ./internal/workflow ./internal/db ./internal/server ./internal/agent ./internal/capability ./internal/sessionverify ./internal/config/... ./internal/events/... ./internal/workspace ./internal/pipeline/... ./cmd/workbench -count=1` — PASS（business 0.007s、plugin 0.005s、profile 0.006s、pattern 0.005s、workflow 0.005s、db 8.279s、server 35.819s、agent 0.009s、capability 0.010s、sessionverify 0.006s、config 0.013s、events 0.007s、workspace 0.014s、pipeline 1.217s、cmd 0.407s）。
  2. `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/business ./internal/db ./internal/server -run 'TestParseDefinitionRejectsUnknownAndInvalid|TestValidateRecordResolveAndSimulate|TestServiceWithFakeStoreAndDisabled|TestBusinessStoreSQLiteLifecycle|TestBusinessAdapterWiring|TestMigrationSchemaDigest|TestMigrationsBaselineSchema' -count=1` — PASS（business 1.030s、db 1.308s、server 1.332s）。
  3. `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...`、`go vet -tags sqlite_fts5 ./...` — PASS。
  4. 临时二进制启动烟测（port 18091，临时 DB）— `/` 200、`/api/userinfo` 401、schema=38、四张 `business_*` 表存在。
- 未执行项：HTTP/UI 入口（P3-1 不提供）、线上 `:8001` 部署（未授权）。

## 2. 执行摘要

- 测试目标总数：6（T1~T6）
- `PASS`：6
- `FAIL`：0
- `UNKNOWN`：0
- `NOT COVERED`：2（HTTP/UI 入口、线上部署；均不在 P3-1 范围）
- 结论摘要：迁移/E2E 摘要、严格解码与封闭词汇、记录校验/守卫/模拟、版本演进与事件矩阵、并发与可替换性均有真实断言与执行证据。

## 3. 测试矩阵与测试意图一致性

| 测试目标 | 测试用例 / 函数 | 追溯关系 | 测试目的摘要 | 实际断言与证据 | 状态 | 实际证明范围 | 未证明范围 |
|---|---|---|---|---|---|---|---|
| T1 迁移/E2E | `internal/db/e2e_schema_digest_test.go`、`migration_baseline_test.go`、`TestOpenE2EFreshBootstrap*` | §6 → 76/38/38 | schema 摘要与四表/列 | 全量 `internal/db` PASS；烟测 version=38 且 `business_*` 四表存在 | PASS | 本地 SQLite 迁移/E2E 摘要 | 线上生产库升级演练 |
| T2 定义校验 | `internal/business/definition_test.go`（`TestParseDefinitionRejectsUnknownAndInvalid`） | §4.1 → 封闭词汇/严格解码 | 未知字段/超大/非法规则守卫拒绝 | `script`/`expr`/尾随/`null`/超大输入拒绝；Rule↔Field 与 GuardValue 类型不匹配拒绝 | PASS | 纯函数与严格 decoder | 动态生成 DSL 校验（P3-2） |
| T3 记录/转换/模拟 | `TestValidateRecordResolveAndSimulate` | §4.1 → 记录校验/守卫/SimulationResult | 类型/必填/枚举/范围、守卫相等、BFS | 未知字段/超范围/类型错误拒绝、guard 满足/不满足、可达状态、GuardBlocked 计数、无副作用 | PASS | 纯函数 | 复杂表达式守卫（设计禁止） |
| T4 Store/Service | `internal/db/business_objects_test.go`（`TestBusinessStoreSQLiteLifecycle`） | §4.2 → 双指针版本/记录/并发/事件 | 全链路与草稿窗口 | CreateDraft→Validate→Publish→SaveDraft(v2 草稿窗口发布指针不变)→Publish(v2)；发布不可变、乐观并发、守卫失败不写事件、owner 隔离、事件矩阵 | PASS | 真实 SQLite 事务 | 多连接并发写竞争压力 |
| T5 可替换性 | `internal/business/service_test.go`、`internal/server/business_adapter_test.go` | §5 → fake Store/nil-safe | 契约可替换 | `memStore` 驱动生命周期；`Server.business` 装配与 `&Server{}` nil-safe、`ErrDisabled` | PASS | 进程内契约注入 | 外部插件实现 |
| T6 回归/构建 | 命令 #1~#4 | §7 → 全量/构建/烟测 | 零回归与 schema=38 | 全部 PASS | PASS | 服务启动与相关包回归 | 线上部署 |

## 4. 测试目的注释与证据一致性检查

- 新增测试目的说明、辅助函数职责、特殊类型证明边界：`PASS`（testify 断言，无注释超出断言的 `BLOCKING` 缺陷）。
- 测试缺陷（非阻断）：
  - `TD-001`：`TestBusinessStoreSQLiteLifecycle` 未注入 `domain_events`/`business_events` 写入失败以断言事务回滚（LOW）。
  - `TD-002`：未做多 goroutine 版本发布与记录并发转换压力断言（LOW）。
  - `TD-003`：`TestParseDefinitionRejectsUnknownAndInvalid` 未覆盖重复 JSON 键与 UTF-8 超长字符串边界（LOW）。

## 5. 测试资产变更

- 新增测试：`internal/business/{definition,service}_test.go`、`internal/db/business_objects_test.go`、`internal/server/business_adapter_test.go`；更新 `internal/db/migration_baseline_test.go` 增四表与关键列断言；既有 E2E digest 测试仅因常量更新而通过，未改断言语义。
- 删除/合并既有测试：无；改变既有测试意图：无（L3 不适用）。
- 断言标准变化：无；Mock/持久化边界：真实 SQLite 覆盖 Store/Service 全链路，`memStore` 仅用于 Service 编排。
- 确认：未因注释缺失删测试、未改语义、未降断言、未用 Mock 替代关键真实持久化边界。

## 6. 特殊测试与证明边界

- 并发：`-race` PASS（核心用例）；未做并发写压力。
- 故障注入：未知字段、超大输入、非法规则/守卫、版本冲突、守卫失败、owner 不匹配。
- 崩溃恢复 / Fuzz / Benchmark：`NOT COVERED`。
- 明确未证明内容：HTTP/UI 入口、线上部署、并发发布竞争。

## 7. 失败、未执行与未覆盖分析

- 实施期修复：`Simulate` BFS 初始态检查误用 `states[initial]`（应为键存在性）已修复；`businessVerSelect` 与 JOIN 查询重复 `FROM`/`id` 歧义已修复；fake Store `InsertRecord` 签名对齐。
- 未执行：HTTP/UI 与线上部署（不在 P3-1 范围/未授权）。

## 实施审查 I-01/I-02 整改后复测

| 命令 | 结果 |
|---|---|
| `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/business ./internal/plugin ./internal/profile ./internal/pattern ./internal/workflow ./internal/db ./internal/server ./internal/agent ./internal/capability ./internal/sessionverify ./internal/config/... ./internal/events/... ./internal/workspace ./internal/pipeline/... ./cmd/workbench -count=1` | PASS：business 0.007s、db 6.942s、server 32.258s 等 |
| `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/business ./internal/db ./internal/server -run 'TestParseDefinitionRejectsUnknownAndInvalid|TestValidateRecordResolveAndSimulate|TestServiceWithFakeStoreAndDisabled|TestBusinessStoreSQLiteLifecycle|TestBusinessAdapterWiring|TestMigrationSchemaDigest|TestMigrationsBaselineSchema' -count=1` | PASS：business 1.026s、db 1.302s、server 1.323s |
| `go build` / `go vet` | PASS |

- 新增断言：直接 Store 写未知字段/越界数据被拒绝；`ParseRecordData` 超长与尾随数据拒绝。
