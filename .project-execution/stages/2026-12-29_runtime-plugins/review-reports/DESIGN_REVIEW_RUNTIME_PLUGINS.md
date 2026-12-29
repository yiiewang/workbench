# 运行期插件机制（P2-3）详细设计 V1 独立设计审查报告

## 首屏摘要（面向人）

- **一句话结论**：**FAIL**。方向（声明式 manifest 贡献 MCP 工具、不加载任意 Go 代码、精确权限清单、故障隔离、逆序清理）与现状源码基本对得上：E2E 计数正确（当前 36 up/36 down=72；新增 `000037` 一对 → **74/37/37**，迁移约定无 BEGIN/COMMIT/IF NOT EXISTS、down `DROP TABLE`）；`mcpToolExec`/`mcpToolNeedsApproval`/`capability.MCPTool.Annotations`/`aiTool` 字段与 `toolCatalog()` 调用链可复用；不改 `internal/core` 可经 `OnClose` 注册 closer。但存在 **3 项 BLOCKING**：**B-01（owner 作用域与全局工具目录冲突/跨租户泄露）** 设计把 owner 隔离的已启用插件加载进全局 `Server.pluginTools []aiTool`，而 `toolCatalog()`/`allTools()`/`aiToolByName()`/`toolsForProfile("chat")`/`mcpToolExec` 均无 owner 上下文，owner A 加载的插件工具会对所有 owner 的 chat/执行可见并可调用；且设计自身矛盾——`§1.1:31` 说 `LoadEnabledPlugins(ctx)` 在 `newWithDeps` 装配后调用，`§5:159` 又说启动期不加载、仅显式 `(orgID,userID)` 加载，而 `§5:148-149` 的函数签名 `LoadEnabledPlugins(ctx)` 又没有 owner 参数；**B-02（审批绕过）** `§5:151` 以 `NeedApproval: !spec.ReadOnlyHint` 构造插件工具，信任 manifest 声明的 `ReadOnlyHint`，与 `§5:150` 的“按 `cfg.ReadOnly || t.Annotations.ReadOnlyHint` 判定”及现有 `mcpToolNeedsApproval(cfg.ReadOnly, ann)`（`aitools_mcp.go:33-35,84`）矛盾——manifest 对写 MCP 工具声明 `readOnlyHint: true` 即可让 `NeedApproval=false`，`authorizeTool` 对 `!NeedApproval` 直接放行（`tool_registry.go:332-334`），绕过审批与 `allowWrite`；**B-03（权限清单不可判定）** `§4:137-141` 的 `ValidateManifest` 只拒绝精确 `"*"`/空串，高危能力以“`admin.*`/`db.*`/`fs.write`/`tasks.write` 等”和“`mcp.call` 及其它已声明的只读能力前缀”开放性列举，未给出封闭 allowlist/正则，`"mcp.*"`/`"fs.*"`/`"email.send"`/`"jobs.write"`/`"notify.write"`/`"sandbox"`/`"pipeline"` 等均无法确定性判定，T2“越权/高危拒绝”不可验收。另有 N-01~N-08 非阻断（canonical/checksum 校验落点不清、`Service.ListByStatus`/`Store` 签名缺失、`DomainEvent` 空定义、`App.Close` closer 注册点/签名不清、`pluginTools` 并发未加锁、Disable/Unload 内存先改与 DB 失败一致性、重复工具名/旧缓存/提权/checksum 篡改等测试缺口）。当前不可进入实施授权。
- **当前状态**：`DEL-242` 独立设计审查完成（仅静态只读；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；`DEL-241` V1 待修订 V2。
- **用户需要做什么**：要求 Designer 修订 V2 关闭 B-01~B-03，并明确 N-01~N-08：确定插件工具的 owner 作用域与工具目录设计（owner 上下文过滤/每 owner 独立目录，或明确限定单 owner 并拒绝多租户混用）、明确 `LoadEnabledPlugins(ctx, orgID, userID)` 签名与启动/显式加载口径、移除 `§1.1:31` 矛盾；`NeedApproval`/`Access` 只按真实 MCP `cfg.ReadOnly`+服务端 `Annotations.ReadOnlyHint` 计算并拒绝/忽略 manifest 的 `ReadOnlyHint` 提权；给出封闭的 capability allowlist/正则与 `MCPServers`/`Tools` 精确规则；补测试后再提交第 2 轮设计复审。
- **关键要点**：
  1. **E2E/迁移核对通过**：当前 `e2e_schema_digest.go:16-21` 为 Entries 72、UpFiles 36（36 up + 36 down），新增 `000037_plugins.{up,down}.sql` → **Entries 74、UpFiles 37、FinalVersion 37**（`e2e_bootstrap.go:29` 现 36），设计 `§1.1:26`、`§3:78`、`§6:163`、T1 `§7:172` 均正确；DDL 无 BEGIN/COMMIT/IF NOT EXISTS、down `DROP TABLE plugins;` 合规。
  2. **B-01 证据链**：设计 `§3:71` `UNIQUE(org_id,user_id,name)`（插件按 owner 隔离）；`§5:148-149` `LoadEnabledPlugins(ctx)` 却调用 `ListByStatus(ctx, orgID, userID, "enabled")`（签名无 owner，变量来源未定义）；`§5:159` 明说“只在显式给定 `(orgID,userID)` 的 `LoadEnabledPlugins` 调用时加载，启动期不加载任何用户插件”，与 `§1.1:31` “`newWithDeps` 装配后调用”直接矛盾；`§5:147` `Server.pluginTools []aiTool` 为全 Server 共享切片，`toolCatalog()`（`internal/server/tool_registry.go:186-205`）无 owner 参数、`allTools()`/`aiToolByName()`（`internal/server/aitools_mcp.go:38-48`）无 owner，`toolsForProfile("chat")`（`tool_registry.go:227-233,249-283`）允许 read/write/execute 全部来源；`mcpToolExec`（`aitools_mcp.go:94-105`）也不校验 owner。`aiTool`（`internal/server/aitools.go:52-68`）无 plugin ID/owner 字段；`§5:151` 工具名 `plugin_<spec.Name>`、`§5:155` “从 `s.pluginTools` 末尾向前移除属于该插件的所有工具”无法在无 owner/pluginID 映射、且跨 owner 同名 `spec.Name` 冲突（`toolCatalog().ByName` 先到先得，`tool_registry.go:200-202`）时正确实现。
  3. **B-02 证据链**：`§5:150` “路由只读条件按 `cfg.ReadOnly || t.Annotations.ReadOnlyHint`”；`§5:151` 构造 `aiTool{..., NeedApproval: !spec.ReadOnlyHint（写工具恒真，即使用户声明 readonly 亦受 MCP 只读判定约束）, Access: read/write, ...}`；`spec.ReadOnlyHint` 来自插件 manifest（`§4:106`），并非 MCP 服务端 `capability.MCPTool.Annotations.ReadOnlyHint`（`internal/capability/capability.go:152-167`）或 `MCPServerConfig.ReadOnly`（`config.go:289-296`）；现有 `mcpToolNeedsApproval(readOnly bool, ann mcpclient.ToolAnnotations) bool { return !readOnly && !ann.ReadOnlyHint }`（`aitools_mcp.go:33-35`）在 `initMCPTools` 用 `mcpToolNeedsApproval(cfg.ReadOnly, ...)`（`:84`）。若插件把真实写工具声明为 `readOnlyHint:true`，`NeedApproval=false`，`authorizeTool` 在 `!tool.NeedApproval` 时直接 `toolAuthAllow`（`tool_registry.go:332-334`），不经过 `allowWrite`/审批；`Access` 也可能被标成 read。
  4. **B-03 证据链**：`§4:139` 仅禁止 `"*"`/空串（精确字符串）与子集关系；`§4:140` 高危能力以 `admin.*`/`db.*`/`fs.write`/`tasks.write` “等”及“`mcp.call` 及其它已声明的只读能力前缀”描述，无封闭枚举/正则/前缀定义；`ToolSpec.Capabilities ⊆ Permissions.Capabilities` 只保证自洽不代表能力安全；`Permissions.Tools` 注释 `§4:97` 说“须与 Manifest.Tools 一致”，校验 `§4:139` 只做 `ToolSpec.Name ∈ Permissions.Tools`（子集）。示例：`Permissions.Capabilities:["mcp.*"]`（或 `["mcp.call","email.send"]`、`["jobs.write"]`、`["fs.*"]`）与对应 `ToolSpec.Capabilities` 无法按设计明确拒绝；`ToolSpec.Name`/`Permissions.Tools` 中的 `plugin_*` 与全局工具名冲突也未定义。T2“通配/高危/越权拒绝”无确定判定标准。
  5. **对 T1~T6 的评估**：T1 计数可执行；T2 高危能力名称无限定不可验证；T3 缺重复注册（同 owner 重名由 UNIQUE 已有、跨插件/跨 owner 同 `spec.Name`、同 manifest 重复 ToolSpec.Name）与 checksum 篡改拒绝断言；T4 缺“卸载后旧 `aiTool`/`allTools` 快照缓存仍可执行”与多 owner 并发加载/卸载断言，且 `App.Close` 清理未说明如何注册 closer（`newWithDeps` 无 `core.App`，`NewFromApp` 的 `app.Provide` 在 `internal/server/app.go:126,147`，`core.App.OnClose`/`cleanup` 见 `internal/core/app.go:166,326-364`）；T5 缺 B-02 的 manifest `ReadOnlyHint` 提权与 B-01 跨租户调用断言；T6 命令清单合理。
  6. **N 项摘要**：canonical JSON/checksum 校验落点（Service/Store/Load 谁校验、`ErrChecksumMismatch` 触发、`InputSchema` map 数字精度）、`Service.ListByStatus`/`Store` 接口签名与 `DomainEvent` 字段未定义、`App.Close` 注册点与 `func(context.Context) error` 包装、`pluginTools` 并发读写无锁/竞态、`DisablePlugin`/`UnloadPlugin` 先改内存后 DB 失败一致性、`plugin.*` 事件清单遗漏 `plugin.failed`（§1.1:28 vs §4:143）、`permissions_json` 与 manifest 一致性、`Manifest.Tools` 重复名/空 `InputSchema` 等，见下 N-01~N-08。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-242` |
| Stage | `2026-12-29_runtime-plugins` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-29 |
| 文档类型 | `DESIGN_REVIEW` |
| 审查对象 | `DEL-241` 运行期插件机制（P2-3）详细设计 V1 |
| 前序决策 | `DEL-240` / `DEC-20261229-012` |
| 上游基线 | `BASELINE-PROFILE-PATTERN-V1`（P2-2，E2E schema 36；当前 `e2e_schema_digest.go:16-21` 72/36、`e2e_bootstrap.go:29` 36） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer（非 Maintainer/Designer），未参与 P2-3 设计或实施；仅依据只读设计/治理文档、现状源码与只读命令独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或实施授权。 |
| 本轮结论 | **FAIL**（3 项 BLOCKING：B-01~B-03；N-01~N-08 为 NON-BLOCKING） |

---

## 审查对象版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-29_runtime-plugins/MANIFEST.md` | V2（登记 `DEL-240` ACCEPTED、`DEL-241` V1 SUBMITTED；`DEL-242` 未登记） |
| 详细设计（受审） | `.../design/DESIGN_RUNTIME_PLUGINS.md` | `DEL-241` V1（192 行） |
| 启动决策 | `.../decisions/DECISION_RECORD_PLUGINS_DESIGN_SCOPE.md` | `DEL-240` / `DEC-20261229-012` |
| 重点核对源码 | `internal/server/{tool_registry.go:19-69,94-156,179-205,226-283,325-348,382-408,aitools.go:52-68,aitools_mcp.go:24-106,app.go:65-149,server.go:34-75}`、`internal/core/app.go:40-47,82-98,166-170,290-379`、`internal/config/config.go:283-296`、`internal/capability/capability.go:152-167`、`internal/mcpclient/client.go:28-40,89-90`、`internal/db/{e2e_schema_digest.go:16-21,e2e_bootstrap.go:29}`、迁移计数 36 up/36 down 与 `internal/db/migrations/000032_execution_events.up.sql` | 只读 |

---

## 方法与限制

1. **静态只读核对**：逐节对照设计 `§1~§9`（DDL/迁移、`internal/plugin` 契约、`ValidateManifest`、`LoadEnabledPlugins`、`UnloadPlugin`/`UnloadAllPlugins`、权限与安全边界、T1~T6），核对源码 `aiTool`/`toolCatalog`/`allTools`/`aiToolByName`/`toolsForProfile`/`mcpToolExec`/`mcpToolNeedsApproval`/`capability.MCPTool`/`core.App` 关闭机制、`config.MCPServerConfig`、E2E schema 常量与迁移计数。
2. **只读命令**：`git status --short --untracked-files=all`、`git rev-parse --short HEAD`（`f241ceb`）、`grep`/`sed`/`ls`（`internal/db/migrations/*.up.sql` 36、`*.down.sql` 36；`e2e_schema_digest.go:16-17` 72/36；`e2e_bootstrap.go:29` 36）；未运行测试/构建（设计尚未实施），未修改任何文件。
3. **限制**：结论针对 V1 文本的可实现性、权限/租户安全与验收可验证性，不验证尚未编写的实现行为。

---

## 发现清单

### B-01（BLOCKING，权限安全/多租户隔离/可实现性）：owner 作用域插件装入全局 `pluginTools`，跨租户可见可执行；加载时序自相矛盾

- **证据**：
  - 设计 `§3:71` `UNIQUE (org_id, user_id, name)`（插件表按 owner 隔离）；`§5:159` “`LoadEnabledPlugins` 按 `(orgID,userID)` 加载…P2-3 只在显式给定 `(orgID,userID)` 的 `LoadEnabledPlugins` 调用时加载，启动期不加载任何用户插件（避免多租户混淆与启动期 owner 缺失）”。
  - 但 `§5:148` 函数签名 `LoadEnabledPlugins(ctx)` 无 `orgID,userID`，`§5:149` 却直接 `s.plugins.ListByStatus(ctx, orgID, userID, "enabled")`（参数来源未定义）；`§1.1:31` 又写“`LoadEnabledPlugins(ctx)`：`newWithDeps` 装配后调用”，与 `§5:159` 的“启动期不加载任何用户插件”直接矛盾。
  - `§5:147` `Server.pluginTools []aiTool` 为整个 `Server` 共享切片；源码 `toolCatalog()`（`internal/server/tool_registry.go:186-205`）无 owner 参数、`allTools()`/`aiToolByName()`（`internal/server/aitools_mcp.go:38-48`）无 owner、`toolsForProfile("chat")` 允许 read/write/execute 且不限制 `Source`（`tool_registry.go:227-233,249-283`），`mcpToolExec(serverName, tool)`（`aitools_mcp.go:94-105`）无 owner 校验；`aiTool`（`aitools.go:52-68`）无 plugin ID/owner 字段。
  - `§5:151` 生成工具名 `plugin_<spec.Name>`；`§5:155` “从 `s.pluginTools` 末尾向前移除属于该插件的所有工具”在无 pluginID/owner 映射（仅 `Desc:"[plugin: ...]"`）、且不同 owner 可注册同名插件（表唯一约束仅到 org/user）或同一 owner 多插件声明同名 `spec.Name` 时无法区分；`toolCatalog().ByName` 对重名先到先得（`tool_registry.go:200-202`）。
- **影响**：owner A 显式加载插件后，其 `plugin_*` 工具进入全局目录，owner B（含其它 org/user）的 chat/定时任务/工作流均可看到并通过 `aiToolByName` 调用（`toolsForProfile("chat")` 全放行；`NeedApproval=false` 只读工具直接 `allowAuthAllow`，写工具在 B 的 AllowWrite 列表含该名时也可授权），造成跨租户能力暴露与使用 A 的 MCP 配置/权限执行；`UnloadPlugin` 无法按插件准确移除或可能误删同名工具；`LoadEnabledPlugins` 在 `newWithDeps` 无 owner 调用无法实现，启动与显式加载口径冲突，验收不可验证。
- **建议**：将插件工具目录改为 owner 作用域：`toolCatalog(orgID,userID)` 或在 `toolCatalog`/`toolsForProfile`/`aiToolByName`/`allTools` 接收 owner/grant 上下文并按 `plugin` owner 过滤（`aiTool` 增 `OwnerOrgID/OwnerUserID/PluginID` 或独立 `pluginToolCatalog` 按 owner 索引），或明确 P2-3 只支持单 owner 部署并拒绝多 owner 混用（写入设计限制与测试）；明确 `LoadEnabledPlugins(ctx, orgID, userID)` 签名与唯一加载时机（启动期不加载、显式调用），删除 `§1.1:31` 与 `§5:159` 矛盾；`LoadEnabledPlugins`/`UnloadPlugin` 按 `(org,user,pluginID)` 维护工具映射，拒绝全局重名工具（跨插件/跨 owner 的 `plugin_<name>` 冲突返回明确错误），并在 `toolCatalog` 重建/卸载后处理调用中缓存（见 N-06）。

### B-02（BLOCKING，权限安全/审批绕过）：`NeedApproval` 取 manifest 的 `spec.ReadOnlyHint`，与真实 MCP 只读判定矛盾

- **证据**：
  - 设计 `§4:106` `ToolSpec.ReadOnlyHint bool` 来自插件 manifest；`§5:150` 写“只读条件按 `cfg.ReadOnly || t.Annotations.ReadOnlyHint`”；`§5:151` 却写 `NeedApproval: !spec.ReadOnlyHint（写工具恒真，即使用户声明 readonly 亦受 MCP 只读判定约束）, ..., Access: read/write`。
  - 源码现有判定 `mcpToolNeedsApproval(readOnly bool, ann mcpclient.ToolAnnotations) bool { return !readOnly && !ann.ReadOnlyHint }`（`internal/server/aitools_mcp.go:33-35`），`initMCPTools` 使用 `mcpToolNeedsApproval(cfg.ReadOnly, ... t.Annotations.ReadOnlyHint)`（`:84`）；`capability.MCPTool.Annotations.ReadOnlyHint` 与 `config.MCPServerConfig.ReadOnly`（`internal/capability/capability.go:152-167`、`config.go:289-296`）才是服务端可信的只读来源。
  - `authorizeTool` 对 `!tool.NeedApproval` 直接返回 `toolAuthAllow`（`tool_registry.go:332-334`），不检查 `allowWrite`/审批；`checkToolAllowWrite` 只在 `NeedApproval` 为真时拒绝空 AllowWrite（`tool_registry.go:325-348`）。
- **影响**：插件 manifest 可对实际有副作用的 MCP 工具声明 `readOnlyHint: true`（或 `false` 时 `Access` 不一致），构造出的 `aiTool.NeedApproval=false`，模型/任务/工作流无需用户审批且不受 `allowWrite` 约束即可执行写工具，直接击穿 P2-3 “写工具恒真审批、AllowWrite 不被扩展”的安全承诺与 T5 断言。
- **建议**：`LoadEnabledPlugins` 从 `mcpCap.ListTools(spec.MCPServer)` 取对应 `MCPTool` 的真实 `Annotations.ReadOnlyHint`（并读取 `MCPServerConfig.ReadOnly`），使用 `mcpToolNeedsApproval(cfg.ReadOnly, actualAnnotations)` 计算 `NeedApproval`，完全不要用 manifest 的 `ReadOnlyHint` 决定审批；若允许 manifest 声明 `ReadOnlyHint` 仅作为元数据，则需校验 `spec.ReadOnlyHint == actualReadOnly`，不一致时 `MarkFailed`/拒绝加载；`Access` 按真实 `NeedApproval` 映射（写→`toolAccessWrite`，只读→`toolAccessRead`）；T4/T5 增加“manifest 伪称 readOnlyHint 但真实工具 annotation=false / server ReadOnly=false”的审批拒绝测试。

### B-03（BLOCKING，权限清单精确性/验收不可验证）：`ValidateManifest` 的 capability 规则开放、通配检查不完整

- **证据**：
  - 设计 `§4:139` 仅要求 `Permissions.MCPServers`/`Capabilities`/`Tools` “不得包含 `"*"` 或空串”（精确值），`ToolSpec.MCPServer ∈ Permissions.MCPServers`、`ToolSpec.Capabilities ⊆ Permissions.Capabilities`、`ToolSpec.Name ∈ Permissions.Tools`；未定义反斜杠字符串含 `*` 的通配、大小写、长度、重复项、分隔符规则。
  - `§4:140` 仅以“`admin.*`/`db.*`/`fs.write`/`tasks.write` 等高危能力”与“`Capabilities` 仅允许 `mcp.call` 及其它已声明的只读能力前缀”开放性描述；未给出允许能力全集/正则/前缀清单，也未说明“其它已声明的只读能力前缀”由谁声明/校验；现有 `tool_profile` 与工具元数据能力包含 `files.read`/`tasks.read`/`events.read`/`jobs.read`/`memory.read`/`activity.read`/`web.search`/`files.write`/`tasks.write`/`notify.write`/`email.send`/`jobs.write`/`sandbox`/`pipeline`/`job`/`agent.state`/`mcp` 等（`tool_registry.go:64-92`），其中 `email.send`/`notify.write`/`jobs.write`/`pipeline`/`sandbox` 不在“等”的显式拒绝名单内，`"mcp.*"`/`"fs.*"` 也不能仅用精确 `"*"` 拒绝。
  - `§4:97` `Permission.Tools` 注释“须与 Manifest.Tools 一致”与 `§4:139` 子集校验不一致（`Permissions.Tools` 可多出未贡献工具）。
- **影响**：不可确定性地说清哪些 manifest 合法/哪些需拒绝；恶意/错误 manifest 可通过“自洽但未列明”的能力声明，T2 “通配/高危/越权拒绝”无封闭断言；与 B-02 组合时构成权限提权面；验收无法验证。
- **建议**：在设计中给出**封闭**规则：`Capabilities` 定义精确 allowed 字符串集合或正则（例如仅允许 `mcp.call` 与明确列出的只读能力白名单，拒绝任何含 `*`/空白/空串/非白名单/不安全前缀如 `email.`/`notify.`/`jobs.`/`sandbox`/`pipeline`/`agent.` 的能力）；`MCPServers`/`Tools`/`ToolSpec.Name` 明确正则、长度、去重与 `Permissions.Tools` 与 `Manifest.Tools` 集合相等（或明确允许超集理由）；`ToolSpec.MCPServer` 必须属于 `Permissions.MCPServers` 且属已配置 MCP 服务（校验阶段或加载阶段明确）；`ToolSpec.Capabilities` 空/重复处理；`ValidateManifest` 仅处理 manifest 内在规则、MCP 存在性在 `LoadEnabledPlugins` 明确分层；T2 逐条列出可执行拒绝用例（含 `mcp.*`、`fs.*`、`email.send`、`notify.write`、`jobs.write`、`pipeline`、大小写、超长、重复、缺失字段）。

---

### N-01（NON-BLOCKING，canonical JSON/checksum 判定细节）

- **证据**：`§4:141` 定义 `canonical JSON = json.Marshal(Manifest)`、`checksum = sha256` 小写 hex、Store 校验一致性“同 P2-1/P2-2 模式”；但未说明 canonicalize 由 Service 还是 Store 执行、是否同时校验 `manifest_json == canonical`、读取/Load 时是否重算校验、何种情况返回 `ErrChecksumMismatch`；`Manifest.ToolSpec.InputSchema map[string]any` 经 JSON 反序列化数字为 `float64`（与 P2-1/P2-2 同类问题），`json.Marshal` 对 map 排序确定但数字/空值形态需固定；`permissions_json` 与 `manifest.Permissions` 的派生一致性未定义。
- **建议**：明确 Service 写入前 canonical 化、Store 校验 `checksum == sha256(manifest_json)` 且 `manifest_json == canonical`，`LoadEnabledPlugins`/`Get` 读取路径复算并返回 `ErrChecksumMismatch`；规定 `permissions_json` 由 `json.Marshal(manifest.Permissions)` 派生/校验；T2/T3 加篡改 `manifest_json`/`checksum`/非 canonical JSON 用例。

### N-02（NON-BLOCKING，接口/类型定义缺失）

- **证据**：`§4:125-134` `Store` 接口 `Get / List / ListByStatus(ctx, orgID, userID, status string) ([]Plugin, error)` 不是完整可编译签名（`Get`/`List` 参数/返回值省略）；`Service` 方法列表未包含 `ListByStatus`（`§5:149` 调 `s.plugins.ListByStatus`，而 Service 是 `*plugin.Service`）；`DomainEvent struct { /* 与 domain_events 同构，零内部依赖 */ }` 未列字段；`LoadEnabledPlugins` 无 owner 参数（随 B-01 统一）；`§4:142` 状态机未写明 `Enable`/`Disable` 的具体 Store 事务及事件 type（`§1.1:28` 事件列表 `plugin.registered/enabled/disabled/unloaded` 漏 `plugin.failed`，与 `§4:143` 含 `plugin.failed` 不一致）。
- **建议**：补全 `Store`/`Service`/`DomainEvent` 完整签名与字段、`ListByStatus` Service 方法、`plugin.failed` 事件清单与状态转换表。

### N-03（NON-BLOCKING，`App.Close` 逆序清理注册点/签名）

- **证据**：设计 `§1.1:32`/`§5:156` 说在 `App.Close` 逆序清理钩子调用 `UnloadAllPlugins()`，“在 server 装配时注册 closer，不改 core”；源码 `core.App` 提供 `OnClose(fn func(context.Context) error)`（`internal/core/app.go:46,166`），`cleanup` 先逆序关已 Init 模块再逆序执行 closers（`:326-364`）；`newWithDeps`（`internal/server/app.go:65-103`）不持有 `core.App`，`NewFromApp` 才在 `app.go:106-149` 获取 `app` 并 `app.Provide(ServiceServer, srv)`（`:126,147`），设计未说明在 `NewFromApp` 何处调用 `app.OnClose`、`UnloadAllPlugins` 如何包装 `context.Context` 签名，以及 `New`/直接 `newWithDeps` 测试路径是否注册。
- **建议**：明确在 `NewFromApp`（legacy 与 `AssembleOnly` 两分支）`app.Provide` 后 `app.OnClose(func(context.Context) error { srv.UnloadAllPlugins(); return nil })` 并保存注销句柄（如需）；`UnloadAllPlugins` 返回 `error`/接受 `ctx`；补 `App.Close` 后 `s.pluginTools` 为空测试。

### N-04（NON-BLOCKING，并发/数据竞争）：`pluginTools` 读写无锁

- **证据**：`toolCatalog()`（`tool_registry.go:186-205`）读取 `s.mcpTools`/新 `s.pluginTools` 无锁；设计 `UnloadPlugin`/`DisablePlugin` 运行期从 `s.pluginTools` 删除（`§5:155-157`），`App.Close` 清理；`Server` 现有字段无插件专用 mutex；并发 chat `toolCatalog()` 与运行时加载/卸载可能数据竞争/切片迭代不一致；T4 未列并发测试。
- **建议**：定义读写锁/不可变快照（copy-on-write）保护 `pluginTools`，或明确 P2-3 加载只在单线程启动/管理路径且不提供并发卸载；补 `-race` 测试。

### N-05（NON-BLOCKING，内存/DB 一致性）：`DisablePlugin`/`UnloadPlugin` 先改内存再写 DB

- **证据**：设计 `§5:155` `UnloadPlugin` 先从 `s.pluginTools` 移除再 `s.plugins.Unload` 写 `plugin.unloaded`；`§5:157` `DisablePlugin` 先移除内存工具再 `s.plugins.Disable`；若 DB 写失败，内存已卸载而 DB 仍 `enabled`/存在，后续 `LoadEnabledPlugins` 会重新加载或状态不一致；`§4:142` “Unload 禁止在有已加载绑定时直接删除（server 先逆序卸载再调用 Store.Unload）”同样存在该顺序问题。
- **建议**：明确失败补偿（先 DB 事务成功再切内存，或失败回滚内存/记录错误重试），并补 Store 失败注入测试。

### N-06（NON-BLOCKING，旧缓存/卸载后执行语义）：卸载后已持有的 `aiTool`/模型工具快照

- **证据**：`toolCatalog()` 每次重建返回 `Ordered`/`ByName` 值拷贝（`tool_registry.go:186-205`），`toolsForProfile`/`toolsByNames`/chat 工具循环会持有一份 `aiTool` 快照；设计 `UnloadPlugin` 仅从 `s.pluginTools` 移除（`§5:155`），未定义正在进行的对话/工作流循环持有旧 `aiTool` 时是否能继续调用插件 MCP 工具，也未要求 `mcpToolExec` 校验插件/owner 当前仍启用；T4 未覆盖“卸载后旧缓存引用仍可执行”的失败路径（审查要求点）。
- **建议**：明确卸载对在途调用的语义（推荐 `mcpToolExec` 或插件执行 wrapper 校验插件仍 enabled/owner 匹配，否则返回错误/拒绝），补 T4 旧快照调用断言。

### N-07（NON-BLOCKING，测试覆盖/目的超出断言）

- **证据**：设计 `§7:172-177`：T2 高危能力清单未在 `§4:140` 封闭但 T2 声称拒绝；T3 仅“注册/启用/禁用/失败/卸载、seq、owner、重名、checksum、事件矩阵”，未列重复 `spec.Name`/重复 `ToolSpec.Name`/跨 owner 同名工具/checksum 篡改/损坏 `permissions_json`；T4 未列故障插件 `MarkFailed` 事件/DB 状态断言、重复加载同一 owner、跨 owner 加载、App.Close closer 注册路径、旧快照引用；T5 未列 B-02 manifest `ReadOnlyHint` 伪称/真实 MCP annotation 为 false 用例、`authorizeTool` 对 `NeedApproval` 工具未授权拒绝的完整链路、插件工具同名内置/MCP 工具碰撞；T6 未列 `-race` 并发加载卸载。
- **建议**：按 B-01~B-03 和 N-04~N-06 补上述可执行失败路径断言，避免测试目的超出可验证设计；T1 计数（74/37/37）正确、可执行。

### N-08（NON-BLOCKING，验证/错误路径细节）

- **证据**：`§5:150` 要求 `MCPServer` 在 `s.cfg.AI.MCP.Servers` 且 `mcpCap.ListTools` 存在 `MCPTool`；未说明 `s.cfg`/`s.capabilities().MCP()` 为 nil、MCP server 不可达、`ListTools` 失败时是否 `MarkFailed` 并继续、`MarkFailed` 自身失败如何记录；`§4:138` `Tools` 非空但未限制工具数量/`InputSchema` 大小、`ToolSpec.Name` 重复；`§4:110-115` `Manifest` canonical 未列 `Description` 最大长度；`§5:158` 称插件工具走 `checkToolAllowWrite`/`authorizeTool`/`scheduledJobBlacklist`，但 `plugin_*` 不在 `scheduledJobBlacklist`（`aijob_target.go:57-63`），需说明“底层 MCP 调用仍受约束”是否足够以及 `AllowWrite`/`AllowTools` 对插件名的精确匹配语义。
- **建议**：补齐 nil/不可达/失败路径、manifest 字段上限与重复校验、`scheduledJobBlacklist`/allowWrite 对插件工具名的约束说明与测试；不阻断。

---

## 结论与是否可进入实施

- **整体结论**：**FAIL**。3 项 BLOCKING：
  1. **B-01**：owner 作用域加载与全局 `Server.pluginTools` / 无 owner 的 `toolCatalog()`/`allTools()`/`aiToolByName()`/`toolsForProfile("chat")`/`mcpToolExec` 冲突，导致跨租户插件工具可见可执行；`LoadEnabledPlugins(ctx)` 无 owner 参数，`§1.1:31` 启动调用与 `§5:159` 启动不加载矛盾，`UnloadPlugin` 无 pluginID/owner 映射无法准确逆序清理。
  2. **B-02**：`NeedApproval` 使用 manifest `spec.ReadOnlyHint`（`§5:151`）而非真实 MCP `cfg.ReadOnly`/`MCPTool.Annotations.ReadOnlyHint`（`aitools_mcp.go:33-35,84`），manifest 可伪称 readonly 绕过审批与 `allowWrite`。
  3. **B-03**：`ValidateManifest` 权限清单不封闭：仅拒绝精确 `"*"` 与空串，高危/允许能力以开放式“等/其它只读能力前缀”描述，`mcp.*`/`fs.*`/`email.send`/`jobs.write`/`notify.write`/`sandbox`/`pipeline` 等不可确定判定，T2 不可验收。
  另 N-01~N-08 为 NON-BLOCKING（canonical/checksum 落点、接口/类型定义缺失、App.Close 注册点、pluginTools 并发、Disable/Unload 一致性、旧缓存执行、测试覆盖与错误路径细节）。
- **是否可进入实施**：**否（当前不可进入实施授权）**。需 Designer 修订 V2 关闭 B-01~B-03、明确 N-01~N-08，再提交第 2 轮独立设计审查；**本审查结论不代表用户批准、验收或实施/提交授权**。
- **声明**：本次仅静态审查与只读命令（`git status`/`git rev-parse`/`grep`/`sed`/`ls`；设计未实施，无测试/构建可运行），未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件 `DESIGN_REVIEW_RUNTIME_PLUGINS.md`（`DEL-242`）。Manifest 中 `DEL-242` 的登记与版本号由 Maintainer 后续按治理流程更新。
