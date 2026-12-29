# 运行期插件机制（P2-3）详细设计 V2 独立设计审查报告（第 2 轮）

## 首屏摘要（面向人）

- **一句话结论**：**CONDITIONAL PASS**。第 1 轮 3 项 BLOCKING 在 V2 的实质问题已关闭：**B-01** 插件作用域收敛为全局 `(org_id=0,user_id=0)`，`LoadEnabledPlugins(ctx)` 不再带 owner、在 `newWithDeps` 装配后加载，明确“不引入用户级插件、避免跨租户可见性缺陷”（`§1.1:31-32`、`§3:59-60,78`、`§5:150-161`），并新增 `pluginBindings` 逆序清理（`§1.1:31`、`§5:155-158`）；**B-02** `NeedApproval` 改为由真实 `mcpToolNeedsApproval(cfg.ReadOnly, mcpTool.Annotations.ReadOnlyHint)` 推导并忽略 manifest `ReadOnlyHint`（`§1.1:32`、`§4:142`、`§5:153`）；**B-03** 权限清单封闭为精确白名单 `{"mcp.call"}`、`Permissions.MCPServers`/`Tools` 与 `ToolSpec` 双向精确相等、内置/MCP 工具名冲突在加载前检查（`§4:140-142`、`§5:152`、T2/T4 `§7:175,177`）。**无新增 BLOCKING**；仍有 N-01~N-09 非阻断残余：`mcpToolNeedsApproval` 调用参数签名与实际源码不符（实际第二参为 `mcpclient.ToolAnnotations`，设计传 `bool`，`§1.1:32`/`§5:153` vs `aitools_mcp.go:33-35,84`）；`Service`/`Store` 接口仍缺 `ListByStatus`/完整签名、`DomainEvent` 空定义、`plugin.failed` 事件未列入 `§1.1:29`；canonical/checksum 校验落点与 `InputSchema` 数字精度未定；`App.Close` 的 `app.OnClose` 注册点与函数签名未写明（`newWithDeps` 无 `core.App`）；`pluginTools`/`pluginBindings` 并发无锁；Disable/Unload 内存先改与 DB 失败一致性、卸载后旧 `aiTool` 快照与 `pluginBindings` 残留；`MCPServer`/`MCPTool` 是否适用工具名正则不清（可能误拒合法 MCP 名称）；重复 ToolSpec.Name/重复加载/错误 nil 路径/测试缺口等。建议在实施中落实这些修正，无需再开设计审查轮次。
- **当前状态**：`DEL-243` 第 2 轮独立设计审查完成（仅静态只读；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；`DEL-241` V2 可进入实施授权流程（授权仍由用户/治理流程决定）。
- **用户需要做什么**：可按治理流程对 `DEL-241` V2 进行实施授权；要求 Designer/Implementer 在实施中修正 N-01~N-09（尤其 `mcpToolNeedsApproval` 实际参数类型、`Service/Store` 接口签名、`App.Close` closer 注册、canonical/checksum 与 concurrency）。
- **关键要点**：
  1. **B-01 关闭**：V2 明确全局作用域（`§3:59-60` 默认 `org_id/user_id=0`；`§3:78` adapter 恒传 `(0,0)`；`§5:161` 作用域不变量）；`LoadEnabledPlugins(ctx)` 无 owner 参数、`ListByStatus(ctx,0,0,"enabled")`（`§5:150-151`）；`newWithDeps` 装配后调用（`§1.1:32`）与旧 §5:159 矛盾已消除；`pluginBindings []pluginBinding{ID, Name, Tools []aiTool}`（`§1.1:31`）用于按插件清理，`UnloadPlugin`/`UnloadAllPlugins`/`DisablePlugin` 逆序清理（`§5:156-159`）。全局插件对所有用户可见是显式范围决策（用户级插件延后），不再存在“owner A 私有插件泄露给 owner B”。
  2. **B-02 关闭（语义）**：`§1.1:32`、`§5:153` 将 `NeedApproval` 改为 `mcpToolNeedsApproval(cfg.ReadOnly, mcpTool.Annotations.ReadOnlyHint)`；`§4:142` 明确忽略 manifest `ReadOnlyHint`；真实 MCP 只读来源为 `capability.MCPTool.Annotations.ReadOnlyHint`（`internal/capability/capability.go:152-161`）与 `config.MCPServerConfig.ReadOnly`（`config.go:289-296`），对应现有 `mcpToolNeedsApproval(readOnly bool, ann mcpclient.ToolAnnotations)`（`aitools_mcp.go:33-35,84`）。**注意 N-01**：现有函数第二参是 `mcpclient.ToolAnnotations` 结构体，而设计传 `mcpTool.Annotations.ReadOnlyHint`（bool），实施时须包装 `mcpclient.ToolAnnotations{ReadOnlyHint: ...}` 或调整辅助函数；不影响已关闭的安全语义。
  3. **B-03 关闭**：`§4:140` `Permissions.Capabilities` 与每条 `ToolSpec.Capabilities` 精确 ⊆ `{"mcp.call"}`，拒绝 `*`/前缀/空串/其它能力；`§4:141` `Permissions.MCPServers` 与 `ToolSpec.MCPServer` 集合、`Permissions.Tools` 与 `ToolSpec.Name` 集合双向相等（去重后）；`§4:142` 插件工具名不得与内置/MCP 工具重名，`§5:152` 在构造前用 `s.toolCatalog().ByName` 检查冲突；T2/T4 已列对应断言。
  4. **N 残余**：见 N-01~N-09；重点为 `mcpToolNeedsApproval` 参数签名、`Service.ListByStatus`/`Store` 接口不完整、`App.Close` 的 `OnClose` 注册点（`internal/server/app.go:65-149` 中 `newWithDeps` 无 `core.App`，`NewFromApp` 才 `app.Provide`；`core/app.go:46,166,326-364`）、`pluginTools`/`pluginBindings` 并发锁、内存先改后 DB 失败、旧缓存/旧 bindings 清理、MCP 名称正则与重复 ToolSpec 名、测试缺口。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-243` |
| Stage | `2026-12-29_runtime-plugins` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-29 |
| 文档类型 | `DESIGN_REVIEW`（第 2 轮复审） |
| 审查对象 | `DEL-241` 运行期插件机制（P2-3）详细设计 V2 |
| 前序审查 | `DEL-242`（第 1 轮 FAIL：B-01~B-03 + N-01~N-08） |
| 前序决策 | `DEL-240` / `DEC-20261229-012` |
| 上游基线 | `BASELINE-PROFILE-PATTERN-V1`（P2-2，E2E schema 36；当前 `e2e_schema_digest.go:16-21` 72/36、`e2e_bootstrap.go:29` 36；新增 000037 后 74/37/37 正确） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer（非 Maintainer/Designer），未参与 P2-3 设计或实施；仅依据只读设计/治理文档与现状源码独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或实施授权。 |
| 本轮结论 | **CONDITIONAL PASS**（0 项 BLOCKING；B-01~B-03 已关闭；N-01~N-09 为 NON-BLOCKING 实施期修正项） |

---

## 审查对象版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-29_runtime-plugins/MANIFEST.md` | V3（登记 `DEL-240` ACCEPTED、`DEL-241` V2 SUBMITTED、`DEL-242` VERIFIED、`DEL-243` NOT_CREATED；文件头仍 `Manifest Version：V2`） |
| 详细设计（受审） | `.../design/DESIGN_RUNTIME_PLUGINS.md` | `DEL-241` V2（194 行） |
| 第 1 轮审查报告 | `.../review-reports/DESIGN_REVIEW_RUNTIME_PLUGINS.md` | `DEL-242` V1 |
| 启动决策 | `.../decisions/DECISION_RECORD_PLUGINS_DESIGN_SCOPE.md` | `DEL-240` / `DEC-20261229-012` |
| 重点核对源码 | `internal/server/{tool_registry.go:19-69,94-156,179-205,226-283,325-348,aitools.go:52-68,aitools_mcp.go:24-106,app.go:65-149}`、`internal/core/app.go:40-47,166-170,290-379`、`internal/config/config.go:283-296`、`internal/capability/capability.go:152-167`、`internal/mcpclient/client.go:28-40`、`internal/db/{e2e_schema_digest.go:16-21,e2e_bootstrap.go:29}` | 只读 |

---

## 方法与限制

1. **静态只读核对**：逐条比对 `DEL-242` 的 B-01~B-03 与 V2 修订文本（全局作用域、`NeedApproval` 推导、能力白名单/双向相等/重名检查），复核 N-01~N-08，并核对 `mcpToolNeedsApproval` 签名、`capability.MCPTool.Annotations`、`toolCatalog`/`toolsForProfile`/`aiToolByName` 无 owner、`core.App.OnClose` 与 `newWithDeps`/`NewFromApp` 装配路径。
2. **只读命令**：本轮仅使用只读文件读取与 `grep`/`sed` 语义核对（未运行测试/构建：设计尚未实施、无实现可验证；未修改任何文件）。
3. **限制**：结论针对 V2 文本可实现性、权限/作用域语义与验收可验证性，不验证未来运行行为。

---

## B-01~B-03 关闭核对

### B-01：全局 `(0,0)` 作用域、`LoadEnabledPlugins()` 无 owner 并在 `newWithDeps` 加载、`pluginBindings` 逆序清理、无跨租户私有工具泄漏 —— **关闭**

- **证据**：`§3:59-60` `org_id/user_id DEFAULT 0`（P2-3 仅全局作用域）；`§3:78` “Store 保留 `(org_id,user_id)` 参数但 adapter 恒传 `(0,0)`，用户级插件留待工具目录支持 owner 后再开放”；`§5:150-151` `LoadEnabledPlugins(ctx)` 无 owner、`ListByStatus(ctx, 0, 0, "enabled")`；`§1.1:32` `newWithDeps` 装配后调用；`§1.1:31` 新增 `Server.pluginBindings []pluginBinding{ID, Name, Tools []aiTool}`；`§5:155` 记录绑定、`§5:157-159` `UnloadPlugin`/`UnloadAllPlugins`/`DisablePlugin` 逆序清理；`§5:161` 作用域不变量明确“不引入用户级插件，避免跨租户可见性缺陷”。对照源码 `toolCatalog()`/`allTools()`/`aiToolByName()`/`toolsForProfile("chat")` 无 owner（`tool_registry.go:186-205,249-283`、`aitools_mcp.go:38-48`），全局插件与该全局目录一致，不再存在“某 owner 私有插件装入全局目录泄露给其它 owner”的问题。
- **结论**：**关闭**（全局插件对所有用户可用是显式范围决策，用户级插件明确延后；见 N-09 的 T3 owner 语义说明）。

### B-02：`NeedApproval` 由 `mcpToolNeedsApproval(cfg.ReadOnly, realMCPTool.Annotations.ReadOnlyHint)` 推导，忽略 manifest `ReadOnlyHint` —— **关闭（含 N-01 签名修正）**

- **证据**：V2 `§1.1:32` 与 `§5:153` 构造 `aiTool` 使用 `NeedApproval: mcpToolNeedsApproval(cfg.ReadOnly, mcpTool.Annotations.ReadOnlyHint)`；`§4:142` 明确“高危及写工具由既有审批/AllowWrite 控制…忽略 manifest 的 ReadOnlyHint 声明”；对照源码 `capability.MCPTool.Annotations.ReadOnlyHint`（`internal/capability/capability.go:152-161`）、`config.MCPServerConfig.ReadOnly`（`config.go:289-296`）、`mcpToolNeedsApproval(readOnly bool, ann mcpclient.ToolAnnotations)`（`aitools_mcp.go:33-35`）及 `initMCPTools` 的实际调用（`:84`）。manifest 不再能通过 `spec.ReadOnlyHint=true` 绕过真实只读判定。
- **结论**：**关闭**（`mcpToolNeedsApproval` 第二参实为 `mcpclient.ToolAnnotations` 结构体，设计传 `mcpTool.Annotations.ReadOnlyHint` bool 的签名差异见 N-01；安全语义已正确）。

### B-03：封闭能力白名单 `{"mcp.call"}`、`Permissions.MCPServers`/`Tools` 与 `ToolSpec` 双向精确相等、内置/MCP 重名拒绝、T2 可执行 —— **关闭**

- **证据**：V2 `§4:140` “封闭权限白名单：`Permissions.Capabilities` 与每条 `ToolSpec.Capabilities` 均为精确集合且 ⊆ 唯一允许值 `{"mcp.call"}`；不接受 `*`、前缀、空串或任何其它能力（确定性可验收，T2 断言）”；`§4:141` `Permissions.MCPServers == ToolSpec.MCPServer 集合（去重后相等）`、`Permissions.Tools == ToolSpec.Name 集合（去重后相等）`，不相等 `ErrPermissionDenied`；`§4:142` 插件工具名不得与内置/MCP 工具重名（`§5:152` 加载前查 `s.toolCatalog().ByName`）；T2 `§7:175`、T4 `§7:177` 已列对应断言。
- **结论**：**关闭**。残余细节（`MCPServer`/`MCPTool` 是否适用工具名正则、Manifest 内重复 `ToolSpec.Name` 未拒绝、`Manifest.Name`/`InputSchema` 限长）见 N-07。

---

## 新发现问题（均 NON-BLOCKING）

### N-01（`mcpToolNeedsApproval` 调用签名与 `Access` 推导）

- **证据**：设计 `§1.1:32`、`§5:153` 写 `mcpToolNeedsApproval(cfg.ReadOnly, mcpTool.Annotations.ReadOnlyHint)`，传入 bool；源码函数签名为 `func mcpToolNeedsApproval(readOnly bool, ann mcpclient.ToolAnnotations) bool`（`internal/server/aitools_mcp.go:33-35`），实际调用 `mcpToolNeedsApproval(cfg.ReadOnly, mcpclient.ToolAnnotations{ReadOnlyHint: t.Annotations.ReadOnlyHint})`（`:84`）；`capability.MCPTool.Annotations` 为 `capability.MCPAnnotations{ReadOnlyHint bool}`（`capability.go:152-161`）。另 `§5:153` `Access: read/write` 未给出从真实 `NeedApproval`/只读结果到 `toolAccessRead`/`toolAccessWrite` 的推导，`normalizeTool` 在 `Access` 为空时才由 `NeedApproval` 推导（`tool_registry.go:130-136`）；若显式填错会使 `pet`/`mail_advice` profile 过滤（按 Access/来源）不一致。
- **建议**：改为显式包装 `mcpToolNeedsApproval(cfg.ReadOnly, mcpclient.ToolAnnotations{ReadOnlyHint: actual.Annotations.ReadOnlyHint})` 或新增 helper；`Access` 由 `NeedApproval` 推导（写→`toolAccessWrite`，只读→`toolAccessRead`），或省略让 `normalizeTool` 推导；T4 断言真实 MCP annotation=false/`cfg.ReadOnly=false` 时 `NeedApproval=true` 且 `Access=write`。

### N-02（canonical JSON/checksum 校验落点）

- **证据**：`§4:143` 仅写“canonical JSON = `json.Marshal(Manifest)`，checksum = `sha256` 小写 hex；Store 校验一致性（同 P2-1/P2-2 模式）”，未说明 Service/Store 谁做 canonical 化、是否要求 `manifest_json == canonical`、读取/加载路径何时复算及 `ErrChecksumMismatch` 触发条件；`Manifest.ToolSpec.InputSchema map[string]any` 反序列化数字为 `float64`（json.Marshal 确定性受数字形态影响）；`permissions_json` 是否强制由 `manifest.Permissions` 派生校验未定义。
- **建议**：明确 Service 写入前 canonical、Store 校验 `checksum == sha256(manifest_json)` 且 `manifest_json == canonical`，`LoadEnabledPlugins`/`Get` 复算并返回 `ErrChecksumMismatch`；规定 `InputSchema` 数字/空值处理及 `permissions_json` 派生；T2/T3 加篡改 `manifest_json`/`checksum`/非 canonical JSON 用例。

### N-03（接口/类型定义不完整、事件清单不一致）

- **证据**：`§4:126-135` `Store` 中 `Get / List / ListByStatus(ctx, orgID, userID, status string) ([]Plugin, error)` 非完整签名；`Service` 方法仅列 `Register / Enable / Disable / MarkFailed / Unload / Get / List ...`，未列 `ListByStatus`，而 `§5:151` 调用 `s.plugins.ListByStatus`；`§4:124` `DomainEvent struct { /* 与 domain_events 同构 */ }` 无字段定义；`§1.1:29` 事件列表 `plugin.registered/enabled/disabled/unloaded` 漏 `plugin.failed`，`§4:145` 含 `plugin.failed`；`§3:59-60` Store 仍接受任意 `(org_id,user_id)` 但 adapter 仅 `(0,0)`，需定义非全局 owner 拒绝/忽略。
- **建议**：补全 `Store`/`Service`/`DomainEvent` 完整签名与字段、`Service.ListByStatus`、`plugin.failed` 事件、全局 `(0,0)` 强制校验（或明确只读保留参数用于审计）；T3 按最终事件清单断言。

### N-04（`App.Close` closer 注册点与包装签名）

- **证据**：`§1.1:33`/`§5:158` 写“在 `App.Close` 逆序清理钩子中调用 `UnloadAllPlugins`（复用 `core.App` 现有 closer 机制，不改 `internal/core`）”；源码 `core.App` 提供 `OnClose(fn func(context.Context) error)`（`internal/core/app.go:46,166`），`cleanup` 逆序执行 closers（`:354-364`）；`newWithDeps`（`internal/server/app.go:65-103`）不持有 `core.App`，只有 `NewFromApp`（`:106-149`）持有 `app` 并在 `:126,147` `app.Provide(ServiceServer, srv)`；设计未指定在 `NewFromApp` 两个分支何处 `app.OnClose` 注册、`UnloadAllPlugins()` 无 `context.Context`/error 返回如何适配，以及 `newWithDeps` 直接构造测试路径是否清理。
- **建议**：明确 `NewFromApp`（legacy 与 `AssembleOnly`）在 `app.Provide` 后注册 `app.OnClose(func(context.Context) error { srv.UnloadAllPlugins(); return nil })` 并保存注销函数；`UnloadAllPlugins` 接受 ctx/返回 error；T4 通过真实 `core.App.Close` 断言 `pluginTools`/`pluginBindings` 清空。

### N-05（并发/数据竞争）

- **证据**：`§5:149-159` `pluginTools`/`pluginBindings` 在加载/卸载/禁用时写入，`toolCatalog()` 在每次请求/工具查找时读取无锁（源码 `tool_registry.go:186-205` 现无锁）；`UnloadPlugin`/`DisablePlugin`/`App.Close` 与并发 chat/工作流工具调用可能产生数据竞争/切片迭代不一致；T4/T6 未列并发加载卸载 `-race` 用例。
- **建议**：为插件目录加 `sync.RWMutex` 或不可变快照（copy-on-write），在 `toolCatalog`/加载/卸载统一加锁；补 `-race` 并发测试。

### N-06（失败一致性与旧缓存/旧绑定残留）

- **证据**：`§5:157` `UnloadPlugin` 先移除 `s.pluginTools` 再 `s.plugins.Unload` 写 DB/事件；`§5:159` `DisablePlugin` 先移除内存工具再写 DB；若 DB 失败，内存已卸载而 DB 仍为 enabled；`§5:158` `UnloadAllPlugins` 只说清空 `s.pluginTools`，未说清空 `s.pluginBindings`；运行中持有的 `aiTool` 快照（`toolsForProfile`/`toolsByNames` 值拷贝）或插件 bindings 旧引用在卸载后是否还能调用 `mcpToolExec`，设计未定义（T4 未测“旧缓存引用”）；`mcpToolExec`（`aitools_mcp.go:94-105`）不校验插件当前状态。
- **建议**：确定 DB 与内存操作顺序及失败补偿/回滚；`UnloadAllPlugins`/`UnloadPlugin` 同步清理 bindings；明确在途调用与旧 `aiTool` 快照语义（推荐执行 wrapper 校验插件仍 enabled，否则拒绝）；补 T4 旧缓存/DB 失败注入断言。

### N-07（MCP 名称兼容/重复 ToolSpec/输入边界）

- **证据**：`§4:139` 写“每项 `Name/MCPServer/MCPTool` 非空、`^[a-z][a-z0-9_-]{0,63}$`、长度 ≤64”可能把工具名正则同时套到 `MCPServer`（`config.MCPServerConfig.Name` 无此限制，`config.go:289-296`）与 `MCPTool`（外部 MCP 工具名可能含大写/点等，现有 `mcpToolName` 仅替换非法字符，`aitools_mcp.go:25-28`），导致合法 MCP 服务/工具无法声明；`§4:139-141` 未拒绝 `Manifest.Tools` 内重复的 `ToolSpec.Name`（集合相等会掩盖重复）；`Manifest.Name` 规则、`Description`/`InputSchema` 长度未定义。
- **建议**：明确仅 `ToolSpec.Name` 使用 `^[a-z][a-z0-9_-]{0,63}$`，`MCPServer` 按配置名精确匹配、`MCPTool` 按 `ListTools` 名精确匹配（并限制长度/控制字符）；拒绝重复 `ToolSpec.Name`；补上限与测试。

### N-08（错误/nil/重复加载路径与测试覆盖）

- **证据**：`§5:151` `s.plugins == nil` 返回 `ErrDisabled`，但 `newWithDeps` 未明确 `srv.plugins` 的构造/装配（应由 `internal/server/plugin_adapter.go` 创建）；`§5:150-154` 未定义 `s.cfg`/`s.capabilities().MCP()` 为 nil、`ListTools` 网络失败、`MarkFailed` 自身失败的处理；`LoadEnabledPlugins` 重复调用（同进程/重试）是否幂等/去重未定义（`s.toolCatalog().ByName` 碰撞检查可能把已加载插件判为重名并 `MarkFailed`）；T3/T4/T5 未列 `plugin.failed` 事件、重复 `ToolSpec.Name`、同插件重复加载、旧缓存调用、`App.Close` 真实注册、manifest 伪称 readonly 且真实 MCP annotation=false、`AllowWrite` 对插件名精确匹配等失败断言；T6 未列并发加载/卸载 `-race`。
- **建议**：补 nil/不可达/失败/重复加载语义与测试；按 B-01~B-03 与 N-01~N-07 补充 T2/T3/T4/T5 断言，确保测试目的不超出实现能力。

### N-09（全局作用域与 T3 “owner 隔离”语义）

- **证据**：V2 明确 P2-3 仅全局 `(0,0)`（`§3:78`、`§5:161`），但 `§7:176` T3 仍写“owner 隔离”；Store 仍以 `(org_id,user_id)` 过滤且接受任意 owner 参数（`§3:72`、`§4:128-130`），adapter 只传 `(0,0)`；用户级插件明确延后。
- **建议**：在 T3 区分“Store 层按 org/user 过滤的单元测试”与“P2-3 adapter 仅加载全局 (0,0) 的集成断言”，避免验收误以为已支持用户级插件；若 Store 只允许全局，补对非 `(0,0)` 写入的拒绝/约束说明；非阻断。

---

## 结论与是否可进入实施

- **整体结论**：**CONDITIONAL PASS**。
  - **BLOCKING：0 项**。B-01（全局 `(0,0)` 作用域、`LoadEnabledPlugins` 无 owner 并在 `newWithDeps` 加载、`pluginBindings` 逆序清理、无跨租户私有工具泄漏）、B-02（`NeedApproval` 由真实 MCP `cfg.ReadOnly` + `Annotations.ReadOnlyHint` 推导、忽略 manifest `ReadOnlyHint`）、B-03（能力白名单 `{"mcp.call"}`、双向精确相等、重名拒绝、T2 可执行）均已关闭；无新增 BLOCKING。
  - **NON-BLOCKING**：N-01~N-09（`mcpToolNeedsApproval` 参数签名/`Access` 推导、canonical/checksum 落点、接口/事件缺失、`App.Close` 注册点、并发锁、内存/DB 失败一致性与旧缓存、MCP 名称正则与重复 ToolSpec、错误/nil/重复加载与测试、T3 owner 语义）。
- **是否可进入实施**：**可进入实施授权流程**（设计层面无阻断；条件为实施中落实 N-01~N-09，尤其 N-01 签名修正、N-03 接口补全、N-04 `App.Close` 注册、N-05 并发保护、N-06 失败一致性与旧缓存；无需再开设计审查轮次）。是否批准实施仍由用户/治理流程决定，**本审查结论不代表用户批准、验收或实施/提交授权**。
- **声明**：本次仅静态审查（只读文件 `Read`/`grep`/`sed` 语义核对；设计尚未实施、无测试/构建可运行），未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件 `DESIGN_REVIEW_RUNTIME_PLUGINS_ROUND2.md`（`DEL-243`）。Manifest 中 `DEL-243` 的登记与版本号由 Maintainer 后续按治理流程更新。
