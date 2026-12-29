# 运行期插件机制（P2-3）独立实施审查报告

## 首屏摘要（面向人）

- **一句话结论**：**FAIL**。主体实现与设计 V2 对齐良好：迁移 000037、E2E 摘要（Entries 74、UpFiles 37、FinalVersion 37、Bytes 35890）、`internal/plugin` 封闭白名单 `{"mcp.call"}` 与 `Permissions`/`ToolSpec` 双向精确相等、canonical/checksum（`VerifyChecksum`）、状态/事件、`internal/db/plugins.go` 全局 `(0,0)` 作用域与 `dbPluginStore` 包装、`toolCatalog` 纳入 `toolSourcePlugin`、单插件故障隔离、manifest 伪 `ReadOnlyHint` 不覆盖真实 MCP annotation、`pluginMu` 并发锁、`Unload*`/`app.OnClose` 注册等均已核对；我复跑的相关包测试（全部 14 项包/路径）、`-race` 核心用例、`build`、`vet` 均 **PASS**。但存在 **1 项 BLOCKING（I-01）**：`LoadEnabledPlugins` 只对 `m.Tools[0].MCPServer` 调用一次 `mcpCap.ListTools`，并把该服务器的 `byTool` 结果用于所有 `ToolSpec`（`internal/server/plugin_adapter.go:59-69,81-102`）——当插件同时贡献多个 MCP server 的工具（设计 V2 `§4:141` 允许 `Permissions.MCPServers` 为多服务器集合）时，非首服务器工具会因 `byTool` 找不到而被标记 failed（合法插件无法加载）；若不同服务器存在同名 `MCPTool`，还会用首服务器的 `realTool.Annotations.ReadOnlyHint` 推导错误服务器的 `NeedApproval`/`Access`（写工具被误判只读、绕过审批）。另有 N-01~N-08 非阻断（多服务器/重复加载/错误路径测试缺口、`VerifyChecksum` 读取路径未覆盖、`LoadEnabledPlugins` 返回错误被 `newWithDeps` 忽略、`known[spec.Name]` 过度碰撞检查、`UnloadPlugin` 无绑定不删库/内存先改后 DB 失败、`App.Close` 未用真实 closer 测试、测试报告 ID/部分测试断言空洞等）。当前不建议验收/提交授权。
- **当前状态**：`DEL-247` 独立实施审查完成（静态只读 + 只读复跑；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；当前 **FAIL**，待修复 I-01 并补回归测试后第 2 轮复审。
- **用户需要做什么**：要求 Implementer 修复 I-01（按 `spec.MCPServer` 分组/缓存每个服务器的 `ListTools` 结果，按对应服务器的 `cfg.ReadOnly` 与工具 `Annotations.ReadOnlyHint` 推导 `NeedApproval`/`Access`，并执行 `mcpToolExec(spec.MCPServer, spec.MCPTool)`；补多服务器混合读写插件夹具断言成功加载且权限正确），并顺带处理 N-01~N-06；更新测试报告后复审。
- **关键要点**：
  1. **I-01 证据**：`plugin_adapter.go:59` `cfg, ok := s.mcpServerConfig(m.Tools[0].MCPServer)`；`:64` 仅对 `cfg.Name` 调用 `mcpCap.ListTools(ctx, cfg.Name)`；`:69-72` `byTool` 仅含首服务器工具；`:75-106` 遍历所有 `spec` 时 `:76` 只取 `specCfg` 但 `:81` 仍 `byTool[spec.MCPTool]`；`:95` 用 `realTool.Annotations.ReadOnlyHint`（来自首服务器）与 `specCfg.ReadOnly`（来自目标服务器）混合；`:102` `mcpToolExec(specCfg.Name, realTool.Name)` 用首服务器的 `realTool.Name` 执行目标服务器。设计 V2 `§4:141` 规定 `Permissions.MCPServers == ToolSpec.MCPServer 集合`（可多服务器），`§5:152` 要求 `MCPServer` 在配置中且 `ListTools` 存在对应 `MCPTool`。测试 `internal/server/plugin_adapter_test.go:26-117` 仅单服务器 `exa`，未覆盖多服务器。
  2. **已验证通过的实现**：迁移 `000037_plugins.{up,down}.sql`（无 BEGIN/COMMIT/IF NOT EXISTS、down `DROP TABLE plugins`）；`e2e_schema_digest.go:16-21` 74/37/35890 与 `e2e_bootstrap.go:29` FinalVersion 37；`plugin.ValidateManifest` 白名单 `allowedCapabilities={"mcp.call"}`（`manifest.go:24-25`）、`normalizeSet` 拒绝 `*`/空/重复（`:58-70`）、双向集合相等（`:140-141`）、重复 `ToolSpec` 拒绝（`:119-122`）；`VerifyChecksum`（`service.go:115-130`）sha256+canonical 复验；`db/plugins.go:42-179` 全局 `(0,0)`、seq `MAX+1`、`dbPluginStore` 包装、状态/卸载事务写 `domain_events`；`plugin_adapter.go:39-120` 故障隔离 `markPluginFailed`、`NeedApproval` 由真实 MCP 计算、`Source=toolSourcePlugin`、`pluginMu` 保护 `pluginTools`/`pluginBindings`、`newWithDeps` 装配/加载、`NewFromApp` 两分支 `registerPluginCloser`；`tool_registry.go:186-205` 在锁内拷贝 `pluginTools` 并追加到 `toolCatalog().Ordered`/`ByName`；无新 HTTP/前端/依赖/`internal/core` 变更，`internal/plugin` 仅标准库。
  3. **测试复跑**：命令 1 全部相关包（14 项包/路径）PASS；命令 2 `-race` 核心用例（plugin/db/server）PASS；命令 3 `go build`/`go vet` PASS；临时二进制烟测（报告记录 schema=37）未复跑。T4/T5 未覆盖多服务器、重复加载、真实 `App.Close` 钩子、旧 `aiTool` 快照/并发加载卸载、真实 MCP HTTP（测试报告 TD-001~TD-003 已声明部分）。
  4. **非阻断要点**：`VerifyChecksum` 只在 Register/Load 调用，`Service.Get/List/ListByStatus`/DB Get 返回被篡改 `manifest_json` 不报错（需按设计 N-02 补读取复验）；`LoadEnabledPlugins` 同一进程重复调用会把已加载插件判撞名并 `MarkFailed`（`known` 已含 `pluginTools`）；`newWithDeps` 忽略 `LoadEnabledPlugins` 返回错误；`known[spec.Name]` 检查会拒绝最终工具名 `plugin_<spec.Name>` 本不冲突的插件（测试报告注明为有意扩展，需与设计/验收统一）；`UnloadPlugin` 无绑定时不删 DB、`DisablePlugin`/`UnloadPlugin` 内存先改后 DB 失败会不一致、`UnloadAllPlugins` 只清内存/不检查 `pluginBindings` 与 `pluginTools` 长度不变量；`TestPluginLoadApprovalAndUnload` 未走真实 `App.Close` closer（TD-001）；`manifest.ValidateManifest` 对 `MCPTool` 也施加 `^[a-z][a-z0-9_-]{0,63}$`（与设计 V2 N-07 遗留一致，可能拒绝含大写/点的外部 MCP 工具名）；测试报告元数据 `TEST-DEL-P2-3` 与 MANIFEST `DEL-246` 不一致、T2 canonical checksum 断言为 `ChecksumOf(raw)==ChecksumOf(raw)` 自反式（无夹具/篡改断言）。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-247` |
| Stage | `2026-12-29_runtime-plugins` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-29 |
| 文档类型 | `IMPLEMENTATION_REVIEW` |
| 审查对象 | `DEL-245` 实施结果（工作树未提交变更，基线 `f241ceb`）对照 `DEL-241` V2 |
| 前序审查 | `DEL-242`（第 1 轮设计 FAIL：B-01~B-03）、`DEL-243`（第 2 轮设计 CONDITIONAL PASS：0 阻断） |
| 授权决策 | `DEL-244` / `DEC-20261229-013`（用户授权 P2-3 实施与测试；不含 commit/push/deploy） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer（非 Maintainer/Designer/Implementer），未参与 P2-3 设计与实施；仅依据只读源码/文档、`git status` 与只读复跑命令审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户验收、批准或提交授权。 |
| 本轮结论 | **FAIL**（1 项 BLOCKING：I-01；N-01~N-08 为 NON-BLOCKING） |

---

## 审查对象/证据

| 类别 | 路径 | 状态 |
|---|---|---|
| Manifest | `.project-execution/stages/2026-12-29_runtime-plugins/MANIFEST.md` | V5（登记 `DEL-240`~`DEL-245`、`DEL-246` SUBMITTED、`DEL-247` NOT_CREATED） |
| 设计 V2 | `.../design/DESIGN_RUNTIME_PLUGINS.md` | `DEL-241` V2 |
| 实施授权 | `.../decisions/DECISION_RECORD_PLUGINS_IMPL_AUTH.md` | `DEL-244` / `DEC-20261229-013` |
| 实施报告 | `.../implementation-reports/IMPLEMENTATION_REPORT_RUNTIME_PLUGINS.md` | `DEL-245`（12 行摘要） |
| 测试报告 | `.../test-reports/TEST_REPORT_RUNTIME_PLUGINS.md` | `DEL-246`（10.1 模板；元数据写 `TEST-DEL-P2-3`） |
| 新增源码 | `internal/db/migrations/000037_plugins.{up,down}.sql`、`internal/db/{plugins.go,plugins_test.go}`、`internal/plugin/{manifest.go,plugin.go,service.go,manifest_test.go,service_test.go}`、`internal/server/{plugin_adapter.go,plugin_adapter_test.go}` | 未跟踪，逐文件只读核对 |
| 修改源码 | `internal/server/{tool_registry.go,app.go,server.go}`、`internal/db/{e2e_schema_digest.go,e2e_bootstrap.go,migration_baseline_test.go}`、`CHANGELOG.md`、治理文档 | `git diff` 核对；基线 `HEAD`=`f241ceb` |
| 只读命令 | 命令 1/2/3（见测试证据）；`git status --short --untracked-files=all`、`git diff --stat`、`grep`/`sed` | 未修改任何文件 |

---

## 设计与实现对照

| 设计 V2 要求 | 实现位置 | 结论 |
|---|---|---|
| 迁移 000037 `plugins` 表（全局 `(0,0)` 默认、`seq`、状态、checksum、唯一名）、down、迁移约定 | `internal/db/migrations/000037_plugins.{up,down}.sql`、`internal/db/plugins.go` | 一致 |
| E2E Entries 74、UpFiles 37、FinalVersion 37、Bytes 35890 等 | `e2e_schema_digest.go:16-21,72`、`e2e_bootstrap.go:29-30,67-69`、`migration_baseline_test.go` | 一致，digest/基线测试 PASS |
| `internal/plugin` 零依赖、封闭白名单 `{"mcp.call"}`、`Permissions.MCPServers`/`Tools` 双向相等、非法名/重复/空拒绝、canonical/checksum | `internal/plugin/manifest.go:22-144`、`service.go:28-138` | 一致；T2 canonical 断言空洞见 N-07 |
| 状态机 `disabled|enabled|failed`、`plugin.*` 事件同事务、owner `(0,0)`、`seq` | `internal/plugin/service.go:47-113`、`internal/db/plugins.go:42-153` | 基本一致；状态迁移校验/读取复验见 N-01/N-04 |
| `Server.pluginTools`/`pluginBindings`/`plugins` 装配、`LoadEnabledPlugins` 故障隔离、真实 MCP `NeedApproval`、重名拒绝、`toolSourcePlugin` | `internal/server/plugin_adapter.go:21-140`、`internal/server/{app.go:100-105,120-150,server.go:56-60,tool_registry.go:42,186-205}` | **多服务器加载 I-01 缺陷**；单服务器路径验证通过；`known[spec.Name]` 过度检查见 N-03 |
| `UnloadPlugin`/`DisablePlugin`/`UnloadAllPlugins` 逆序清理、`App.Close` `OnClose` closer | `internal/server/plugin_adapter.go:28-36,142-198`、`app.go:123,145` | 基本一致；失败一致性/无绑定卸载/真实 App.Close 测试见 N-05/N-06 |
| 安全边界：`NeedApproval`/`AllowWrite`/`checkToolAllowWrite`、无任意代码/DB 注入/新路由/依赖 | `plugin_adapter.go:95-106`、`tool_registry.go:325-348`、`manifest.go:24-25,140-142` | 单服务器通过；`MCPTool` 名称正则限制见 N-08；多服务器审批推导受 I-01 影响 |

---

## 测试证据/命令记录

1. `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/plugin ./internal/profile ./internal/pattern ./internal/workflow ./internal/db ./internal/server ./internal/agent ./internal/capability ./internal/sessionverify ./internal/config/... ./internal/events/... ./internal/workspace ./internal/pipeline/... ./cmd/workbench -count=1`
   - **PASS**：plugin 0.005s、profile 0.004s、pattern 0.005s、workflow 0.005s、db 6.697s、server 31.626s、agent 0.006s、capability 0.006s、sessionverify 0.006s、config 0.013s、events 0.008s、workspace 0.009s、pipeline 1.216s、cmd 0.262s。
2. `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/plugin ./internal/db ./internal/server -run 'TestValidateManifestPermissions|TestPluginServiceLifecycle|TestPluginStoreSQLite|TestPluginLoadApprovalAndUnload|TestMigrationSchemaDigest|TestMigrationsBaselineSchema' -count=1`
   - **PASS**：plugin 1.023s、db 1.254s、server 1.326s。
3. `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...`、`CGO_ENABLED=1 go vet -tags sqlite_fts5 ./...`
   - **PASS**（`BUILD_VET_OK`）。
4. 未复跑临时二进制启动烟测（报告记录 port 18090、schema=37、`plugins` 表存在）；未执行 HTTP/UI 与线上部署（不在 P2-3 范围）。
5. T1~T6 兑现评估：T1 PASS（digest/基线复跑）；T2 PASS 但 `manifest_test.go:57-59` `assert.Equal(t, ChecksumOf(raw), ChecksumOf(raw))` 是自反断言，未验证确定性/固定向量/非 canonical 拒绝（N-07）；T3 PASS（真实 SQLite + fake，事件/seq/重名/checksum；TD-003 已声明增量篡改端到端未测，Get/List 读取复验未测）；T4 PASS 仅单服务器（未测多服务器混合读写 → I-01、重复加载、旧 `aiTool` 快照、真实 App.Close 钩子）；T5 PASS 仅直接 `checkToolAllowWrite` 空 AllowWrite 拒绝，未测真实 MCP 调用链/AllowWrite 扩展/多服务器权限；T6 PASS（命令 1~3 复跑；烟测以报告记录为准）。

---

## 范围核对

- 新增/修改文件与设计 §6 一致：迁移 000037、`internal/plugin` 5 文件、`internal/db/{plugins.go,plugins_test.go}`、`internal/server/{plugin_adapter.go,plugin_adapter_test.go}`；修改 `internal/server/{tool_registry.go,app.go,server.go}`、E2E 摘要/基线测试、`CHANGELOG.md`、治理文档。
- 无 `go.mod`、无 HTTP 路由、无前端、无 `internal/pipeline/**`/`internal/workflow/**`/`internal/agent/**`/`internal/capability/**`/`internal/core/**`/`internal/events/**` 变更；`internal/plugin` imports 仅标准库（`manifest.go:3-11`、`service.go:3-10`）；`internal/db` 新增 `plugin` import 无反向依赖/环。
- `CHANGELOG.md` 已补 P2-3 条目；测试报告 10.1 模板七节/矩阵/TD-001~TD-003 齐全；元数据 Deliverable ID `TEST-DEL-P2-3` 与 MANIFEST `DEL-246` 不一致（N-07）。

---

## 发现清单

### I-01（BLOCKING，正确性/权限安全）：`LoadEnabledPlugins` 只加载首服务器 MCP 工具表，多服务器插件失败或使用错误 annotation 推导审批

- **证据**：`internal/server/plugin_adapter.go:59-64` `cfg, ok := s.mcpServerConfig(m.Tools[0].MCPServer)`，只对 `cfg.Name` 调用一次 `mcpCap.ListTools(ctx, cfg.Name)`；`:69-72` 用该服务器工具构建 `byTool`；`:75-106` 遍历 `m.Tools` 时 `:76` 获取目标 `specCfg`、`:81` 却用 `byTool[spec.MCPTool]`（仍来自首服务器）；`:95` `mcpToolNeedsApproval(specCfg.ReadOnly, mcpclient.ToolAnnotations{ReadOnlyHint: realTool.Annotations.ReadOnlyHint})` 混合目标服务器配置与首服务器工具注解；`:102` `mcpToolExec(specCfg.Name, realTool.Name)` 以目标服务器 + 首服务器工具名构造执行器。设计 V2 `§4:141` 允许 `Permissions.MCPServers == ToolSpec.MCPServer 集合` 为多服务器（`§4:101-108` 每个 `ToolSpec` 各自 `MCPServer`/`MCPTool`）；`§5:152` 要求按各工具服务器校验 `MCPTool`。测试 `internal/server/plugin_adapter_test.go:26-117` 仅配置单服务器 `exa`，未覆盖多服务器。
- **影响**：同一插件声明多个 MCP server 时，仅首服务器工具可匹配；其它服务器工具因 `byTool` 找不到被标记 `failed`（合法插件无法加载）。更严重的是不同服务器存在同名 `MCPTool` 时，`realTool` 注解来自首服务器，若首服务器只读工具为 `ReadOnlyHint=true`、目标服务器同名工具实际可写且 `specCfg.ReadOnly=false`，则会生成 `NeedApproval=false`/`Access=read`，绕过审批与 `checkToolAllowWrite`（与 B-02 修复的安全目标相悖）；`mcpToolExec` 还可能以错误工具名/服务器执行。
- **建议**：按 `spec.MCPServer` 分组缓存 `ListTools` 结果（`map[string]map[string]capability.MCPTool`，每个服务器只拉取一次、失败按插件/工具隔离），对每个 `spec` 使用 `serverTools[spec.MCPServer][spec.MCPTool]` 的 `realTool` 与对应 `specCfg.ReadOnly` 计算 `NeedApproval`/`Access`，执行器使用 `mcpToolExec(specCfg.Name, realTool.Name)`（或直接 `spec.MCPTool`，两者应一致）；补 T4 多服务器混合读写（特别同名工具不同注解）插件加载与权限断言。

### N-01（NON-BLOCKING，checksum/读取复验）：`VerifyChecksum` 仅在 Register 与 Load 调用

- **证据**：`internal/plugin/service.go:115-130` 定义 `VerifyChecksum`；`Service.Get/List/ListByStatus`（`:96-113`）与 `internal/db/plugins.go:102-133` 读取不调用；`LoadEnabledPlugins`（`plugin_adapter.go:50`）调用；DB `PluginRegister`（`plugins.go:43`）校验；测试 `plugins_test.go:35-37` 仅测 Register 篡改；TD-003 自认无增量 checksum 端到端测试。
- **建议**：`Service.Get/List/ListByStatus`（或 DB 读取函数）对返回行调用 `VerifyChecksum`/canonical 校验并返回 `ErrChecksumMismatch`；补 `manifest_json` 篡改、checksum 同步篡改但非 canonical/解析失败断言（`VerifyChecksum` 已覆盖 canonical 但测试未证明）。

### N-02（NON-BLOCKING，重复加载/幂等性）：`LoadEnabledPlugins` 无幂等/去重

- **证据**：`plugin_adapter.go:48` `known := s.toolCatalog().ByName` 已包含此前加载的 `s.pluginTools`；若同一进程再次对同一 enabled 插件调用 `LoadEnabledPlugins`，`:91-93` `known[name]` 命中并把插件 `MarkFailed`，但旧 `pluginTools`/`pluginBindings` 仍保留；`newWithDeps` 在启动时调用一次，测试手动再次调用（`plugin_adapter_test.go:82`）时表内只有新插件；未测重复调用。`newWithDeps` `:104` `_ = srv.LoadEnabledPlugins(...)` 忽略返回错误。
- **建议**：定义重复调用幂等（跳过已绑定 ID 或先清后载）与失败语义；`newWithDeps` 至少记录 `LoadEnabledPlugins` 错误（除 ErrDisabled）；补重复调用/两次 `newWithDeps` 测试。

### N-03（NON-BLOCKING，碰撞检查过宽）：`known[spec.Name]` 拒绝最终名本不冲突的插件

- **证据**：`plugin_adapter.go:86-93` 除检查最终名 `plugin_<spec.Name>`（`known[name]`）外还检查裸 `spec.Name`（`known[spec.Name]`）；例如内置 `list_tasks` 存在时，声明 `ToolSpec.Name:"list_tasks"` 的插件最终工具名 `plugin_list_tasks` 与内置不冲突却被判 `failed`；测试 `plugin_adapter_test.go:72-80,99-101` 将该行为作为预期（测试报告 §7 注明有意扩展“碰撞检查同时覆盖 spec.Name 与 plugin_<name>”）。
- **建议**：确认产品语义：若设计 V2 `§4:142` 仅要求插件工具最终名不冲突，应去掉裸名检查（或声明保留裸名冲突策略），避免误拒绝合法插件和 T4 断言与设计不一致；不阻断。

### N-04（NON-BLOCKING，状态机/事件/Store 细节）：状态迁移未校验、`PermissionsJSON`/Get 一致性、状态校验

- **证据**：`internal/plugin/service.go:69-83` `setStatus` 对任意 `status` 直接更新，未校验设计 `§4:144` 状态机（`disabled→enabled/failed`、`failed→disabled/enabled`、`enabled→disabled/failed`），且 `Enable` 未重新执行 `ValidateManifest`/checksum（设计要求 Enable 重新校验？）；`db.PluginSetStatus` 不校验 `status` 枚举；`PluginGet/List/ListByStatus` 不校验 checksum（N-01）；`PluginRegister` 不检查 `PermissionsJSON` 与 `Manifest.Permissions` 派生一致（`service.go:39-42` 生成，`plugins.go:59` 存储）；`Service.Unload` 直接删除 DB 行，不感知 server 是否仍绑定（`plugin_adapter.go:143-167` server 方法有绑定清理）。
- **建议**：在 Service/Store 校验状态迁移与合法值、Enable 前重验 manifest/checksum、读取复验、必要时校验 `PermissionsJSON`；补对应测试。

### N-05（NON-BLOCKING，失败一致性/空绑定卸载）：内存先改后 DB 失败

- **证据**：`internal/server/plugin_adapter.go:143-168` `UnloadPlugin` 先清 `pluginTools`/`pluginBindings` 再 `s.plugins.Unload`；`:171-188` `DisablePlugin` 同样先清内存再 `s.plugins.Disable`；若 DB 失败内存已卸载而 DB 仍 enabled/存在，重启后重新出现；`UnloadPlugin` 在 `removed==false` 时直接返回、不调用 `s.plugins.Unload`（DB 中未加载的插件无法经此删除）；`UnloadAllPlugins`（`:191-198`）只清内存不校验 `pluginTools` 与 `pluginBindings` 长度一致（依赖不变量）。
- **建议**：定义内存/DB 操作失败补偿或改为 DB-first + 成功后切内存；明确无绑定 `UnloadPlugin` 是否应删除 DB 行；为 `UnloadAllPlugins` 增加不变量校验/单测（多 binding/部分卸载后调用）并测试 DB 失败路径。

### N-06（NON-BLOCKING，App.Close/测试覆盖）

- **证据**：`internal/server/plugin_adapter.go:28-36` `registerPluginCloser` 在 `NewFromApp`（`app.go:123,145`）注册 `app.OnClose`，闭包调用 `UnloadAllPlugins()`；测试 `plugin_adapter_test.go:112-115` 直接调用 `UnloadAllPlugins`，未通过真实 `core.App.Close` 验证 closer 执行（测试报告 `TD-001` 已声明）；`newWithDeps` 直接构造路径无 core.App，无 closer 可测。T4 未测旧 `aiTool`/模型快照在卸载后的调用、并发 Load/Unload `-race`、`plugin.failed` 事件、重复 `ToolSpec`/多服务器；T5 仅测 `checkToolAllowWrite("plugin_web_lookup", pipeline.Definition{})` 一个调用，未测 `AllowWrite` 不可被插件扩展的端到端/多工具/MCP 调用。
- **建议**：用 `core.NewApp` + `NewFromApp` 测试真实 `App.Close` 调用 `UnloadAllPlugins`；补旧快照/并发/`plugin.failed`/多服务器/审批链路断言；非阻断但增强验收证据。

### N-07（NON-BLOCKING，测试质量/元数据）

- **证据**：`internal/plugin/manifest_test.go:57-59` `assert.Equal(t, ChecksumOf(raw), ChecksumOf(raw))` 自反，未断言确定性/固定向量/非 canonical 拒绝；`manifest_test.go` 未测 `MCPServers`/`Tools` 重复/空/`"*"` 字符串、`ToolSpec.Name` 重复、权限集合双向缺失反向；`plugin_adapter_test.go` 未测多服务器、`App.Close`、旧快照、重复加载；测试报告 `TEST_REPORT_RUNTIME_PLUGINS.md:5` Deliverable ID `TEST-DEL-P2-3` 与 MANIFEST `DEL-246` 不一致；TD-001~TD-003 已声明部分缺口。
- **建议**：修正报告 ID；补上述断言/夹具（含 `VerifyChecksum` 篡改/非 canonical 反例与 `ValidateManifest` 边界）。

### N-08（NON-BLOCKING，MCP 名称兼容性/错误路径）

- **证据**：`internal/plugin/manifest.go:116` 对 `t.MCPTool` 也要求 `nameRe`（`^[a-z][a-z0-9_-]{0,63}$`），但外部 MCP 工具名可含大写/点/其它合法字符（现有 `mcpToolName` 仅替换非法字符且不改大写，`aitools_mcp.go:22-28`；配置 `MCPServerConfig.Name` 也无该正则，`config.go:289-296`）；可能导致合法 MCP 插件被 `ValidateManifest` 拒绝；`LoadEnabledPlugins` 对 `mcpCap.ListTools` 失败/`MarkFailed` 失败/`s.plugins==nil` 等错误路径仅部分处理（`plugin_adapter.go:40-63,123-127`）；`newWithDeps` 忽略 `LoadEnabledPlugins` 返回错误。
- **建议**：明确仅对 `ToolSpec.Name` 使用工具名正则，`MCPServer`/`MCPTool` 按配置/`ListTools` 精确匹配（必要时另行长度/控制字符校验）；补 MCP 不可达/空服务/`MarkFailed` 失败路径测试；非阻断。

---

## 结论与验收建议

- **整体结论**：**FAIL**（1 项 BLOCKING：I-01；8 项 NON-BLOCKING：N-01~N-08）。
  1. **I-01**：`LoadEnabledPlugins` 仅取 `m.Tools[0].MCPServer` 的 `ListTools`/`byTool` 用于全部 `ToolSpec`，多 MCP server 插件会失败或把首服务器工具的 `Annotations.ReadOnlyHint` 与目标服务器 `specCfg.ReadOnly` 混用，可能生成错误 `NeedApproval`/`Access`（写工具被当作只读绕过审批）并调用错误服务器工具名；T4 仅单服务器未覆盖。
- **验收建议**：**暂不建议验收通过，不建议 commit/push 授权**。需 Implementer 修复 I-01（按 `spec.MCPServer` 分别 `ListTools`/缓存/校验并按对应服务器配置与工具 annotation 计算审批/访问级别，补多服务器混合读写同名工具测试），并处理 N-01（Get/List 读取校验）、N-02（重复加载/错误处理）、N-05（失败一致性）等可选项；更新实施/测试报告后提交第 2 轮独立实施复审。
- **声明**：本次仅静态审查与只读命令（`git status`/`git diff`/读文件、`go test`/`go build`/`go vet` 复跑；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件 `IMPLEMENTATION_REVIEW_RUNTIME_PLUGINS.md`（`DEL-247`））。审查结论不代表用户验收、批准或提交/部署授权；Manifest 中 `DEL-247` 登记由 Maintainer 更新。
