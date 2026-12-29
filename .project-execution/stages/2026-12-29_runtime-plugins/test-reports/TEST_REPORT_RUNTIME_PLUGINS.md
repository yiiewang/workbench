# P2-3 运行期插件机制测试报告（10.1 模板）

## 文档元数据

- Deliverable ID：`TEST-DEL-P2-3`（登记于 `2026-12-29_runtime-plugins/MANIFEST.md`）
- 阶段标识（目录名）：`2026-12-29_runtime-plugins`
- Task ID：`TASK-001`
- Version：V1
- Status：`SUBMITTED`
- Owner Role：Maintainer（验证执行）
- 关联测试计划：`DESIGN_RUNTIME_PLUGINS.md` §7（T1~T6）
- 被执行实现版本 / 分支：`main`（工作树实现，尚未 commit；基于 `f241ceb`）
- 测试环境与工具链：Linux，`CGO_ENABLED=1 go test -tags sqlite_fts5`，testify，`-race`
- Created At / Updated At：`2026-12-29`（具体时刻 `UNAVAILABLE`）

## 1. 测试对象与执行证据

- 测试范围：`internal/plugin`、迁移 000037 与 E2E 摘要、`internal/db/plugins.go`、`internal/server/plugin_adapter.go` 与 `toolCatalog()` 接入。
- 实际执行命令与结果：
  1. `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/plugin ./internal/profile ./internal/pattern ./internal/workflow ./internal/db ./internal/server ./internal/agent ./internal/capability ./internal/sessionverify ./internal/config/... ./internal/events/... ./internal/workspace ./internal/pipeline/... ./cmd/workbench -count=1` — PASS（plugin 0.005s、profile 0.004s、pattern 0.005s、workflow 0.005s、db 6.382s、server 31.343s、agent 0.025s、capability 0.010s、sessionverify 0.017s、config 0.021s、events 0.010s、workspace 0.013s、pipeline 1.224s、cmd 0.257s）。
  2. `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/plugin ./internal/db ./internal/server -run 'TestValidateManifestPermissions|TestPluginServiceLifecycle|TestPluginStoreSQLite|TestPluginLoadApprovalAndUnload|TestMigrationSchemaDigest|TestMigrationsBaselineSchema' -count=1` — PASS（plugin 1.024s、db 1.248s、server 1.304s）。
  3. `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...`、`go vet -tags sqlite_fts5 ./...` — PASS。
  4. 临时二进制启动烟测（port 18090，临时 DB）— `/` 200、`/api/userinfo` 401、schema=37、`plugins` 表存在。
- 未执行项：HTTP/UI 入口（P2-3 不提供）、线上 `:8001` 部署（未授权）。

## 2. 执行摘要

- 测试目标总数：6（T1~T6）
- `PASS`：6
- `FAIL`：0
- `UNKNOWN`：0
- `NOT COVERED`：2（HTTP/UI 入口、线上部署；均不在 P2-3 范围）
- 结论摘要：迁移/E2E 摘要、封闭权限清单、Store/Service 与事件、故障隔离与 `NeedApproval` 不可伪造、逆序卸载与既有授权管线均有真实断言与执行证据。

## 3. 测试矩阵与测试意图一致性

| 测试目标 | 测试用例 / 函数 | 追溯关系 | 测试目的摘要 | 实际断言与证据 | 状态 | 实际证明范围 | 未证明范围 |
|---|---|---|---|---|---|---|---|
| T1 迁移/E2E | `internal/db/e2e_schema_digest_test.go`、`migration_baseline_test.go`、`TestOpenE2EFreshBootstrap*` | §6 → 74/37/37 | schema 摘要与 `plugins` 表/列 | 全量 `internal/db` PASS；烟测 version=37 且 `plugins` 存在 | PASS | 本地 SQLite 迁移/E2E 摘要 | 线上生产库升级演练 |
| T2 清单校验 | `internal/plugin/manifest_test.go`（`TestValidateManifestPermissions`） | §4 → 封闭白名单/双向相等 | 通配/高危能力/越权/非法名拒绝 | `*`、admin.db、多余 MCPServer、未声明 Tools/Capabilities、非法名/Kind 全部 `ErrPermissionDenied`/`ErrInvalidManifest`；canonical checksum | PASS | 纯函数 | 动态工具注册表匹配（T4 覆盖） |
| T3 Store/Service | `internal/plugin/service_test.go`、`internal/db/plugins_test.go` | §4 → 状态机/seq/事件/owner | SQLite 生命周期与同事务事件 | 注册/启用/失败/禁用/卸载、seq 递增、重名拒绝、checksum 拒绝、`plugin.*` 事件矩阵、`memStore` 可替换 | PASS | 全局 `(0,0)` 单库事务与 fake Store | 多连接并发注册竞争 |
| T4 加载与逆序清理 | `internal/server/plugin_adapter_test.go`（`TestPluginLoadApprovalAndUnload`） | §5 → 故障隔离/审批/重名/清理 | manifest 伪 readonly 不绕过审批 | 真实 MCP 非只读 → `NeedApproval=true`；只读 → false；故障工具/重名工具标记 failed 且其他插件加载；`toolCatalog` 可见；`UnloadPlugin`/`UnloadAllPlugins` 逆序清空 | PASS | fake MCP + 真实 SQLite + stub 上游 | 真实 MCP HTTP 服务 |
| T5 安全边界 | `TestPluginLoadApprovalAndUnload` | §5 → 授权管线 | 未授权写工具被拒绝且无 AllowWrite 扩展 | `checkToolAllowWrite("plugin_web_lookup", pipeline.Definition{})` 返回 `must be listed in allowWrite`；无新路由/依赖 | PASS | 既有 `checkToolAllowWrite`/审批链路 | 端到端审批卡片交互 |
| T6 回归/构建 | 命令 #1~#4 | §7 → 全量/构建/烟测 | 零回归与 schema=37 | 全部 PASS | PASS | 服务启动与相关包回归 | 线上部署 |

## 4. 测试目的注释与证据一致性检查

- 新增测试目的说明、辅助函数职责、特殊类型证明边界：`PASS`（testify 断言，无注释超出断言的 `BLOCKING` 缺陷）。
- 测试缺陷（非阻断）：
  - `TD-001`：`TestPluginLoadApprovalAndUnload` 未单独断言 `App.Close` 通过 `OnClose` 钩子自动调用 `UnloadAllPlugins`（直接调用清理方法已断言，LOW）。
  - `TD-002`：未做并发 `Register`/`LoadEnabledPlugins` 压力断言（LOW）。
  - `TD-003`：未对增量 checksum 篡改（`manifest_json` 变更后 `checksum` 未同步）做端到端断言（Store 拒绝与 `VerifyChecksum` 已覆盖，LOW）。

## 5. 测试资产变更

- 新增测试：`internal/plugin/{manifest,service}_test.go`、`internal/db/plugins_test.go`、`internal/server/plugin_adapter_test.go`；更新 `internal/db/migration_baseline_test.go` 增 `plugins` 表与列断言；既有 E2E digest 测试仅因常量更新而通过，未改断言语义。
- 删除/合并既有测试：无；改变既有测试意图：无（L3 不适用）。
- 断言标准变化：无；Mock/持久化边界：真实 SQLite 覆盖 Store 与加载，`pluginFakeMCP` 仅用于验证候选工具与审批推导。
- 确认：未因注释缺失删测试、未改语义、未降断言、未用 Mock 替代关键真实持久化边界。

## 6. 特殊测试与证明边界

- 并发：`-race` PASS（核心用例）；未做并发注册压力。
- 故障注入：缺失 MCP 工具、工具名碰撞、manifest 伪 readonly、未授权写工具、checksum 篡改、重名。
- 崩溃恢复 / Fuzz / Benchmark：`NOT COVERED`。
- 明确未证明内容：HTTP/UI 入口、线上部署、真实 MCP HTTP 服务、用户级插件隔离（设计不支持）。

## 7. 失败、未执行与未覆盖分析

- 实施期修复：`Access` 与 `NeedApproval` 推导反转修正；工具名碰撞检查同时覆盖 `spec.Name` 与 `plugin_<name>`；`mcpclient.ToolAnnotations` 类型转换；`dbPluginStore` 包装避免 `*DB.Get/List` 方法名冲突。
- 未执行：HTTP/UI 与线上部署（不在 P2-3 范围/未授权）。

## 实施审查 I-01 整改后复测

| 命令 | 结果 |
|---|---|
| `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/plugin ./internal/profile ./internal/pattern ./internal/workflow ./internal/db ./internal/server ./internal/agent ./internal/capability ./internal/sessionverify ./internal/config/... ./internal/events/... ./internal/workspace ./internal/pipeline/... ./cmd/workbench -count=1` | PASS：plugin 0.005s、db 6.740s、server 31.706s 等 |
| `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/plugin ./internal/db ./internal/server -run 'TestValidateManifestPermissions|TestPluginServiceLifecycle|TestPluginStoreSQLite|TestPluginLoadApprovalAndUnload|TestPluginMultiMCPServers|TestMigrationSchemaDigest|TestMigrationsBaselineSchema' -count=1` | PASS：plugin 1.022s、db 1.269s、server 1.409s |
| `go build` / `go vet` | PASS |

- 新增断言：多 MCP server 同名工具按各自 server 的只读配置独立推导 `NeedApproval`。

## 实施审查 I-01 回归证据补强后复测

| 命令 | 结果 |
|---|---|
| `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/plugin ./internal/profile ./internal/pattern ./internal/workflow ./internal/db ./internal/server ./internal/agent ./internal/capability ./internal/sessionverify ./internal/config/... ./internal/events/... ./internal/workspace ./internal/pipeline/... ./cmd/workbench -count=1` | PASS：plugin 0.006s、db 6.495s、server 31.955s 等 |
| `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/plugin ./internal/db ./internal/server -run 'TestValidateManifestPermissions|TestPluginServiceLifecycle|TestPluginStoreSQLite|TestPluginLoadApprovalAndUnload|TestPluginMultiMCPServers|TestMigrationSchemaDigest|TestMigrationsBaselineSchema' -count=1` | PASS：plugin 1.022s、db 1.270s、server 1.406s |
| `go build` / `go vet` | PASS |

- 回归夹具修正：`multiServerFakeMCP` 为 `exa`/`int` 返回同名 `search` 但相反 `ReadOnlyHint`，附带各 server 独有工具、记录 `ListTools`/`Call`；断言两 server 均被发现、四工具 `NeedApproval`/`Access` 独立推导，且非首服务器 `Exec` 路由到 `int/int_only`。
