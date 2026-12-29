# 运行期插件机制（P2-3）详细设计 V2

## 首屏摘要（面向人）

- **一句话结论**：新增 `plugins` 表（迁移 `000037`）与 `internal/plugin` 契约/服务；插件以**声明式 manifest** 向全局工具目录贡献 MCP 工具，权限清单封闭精确、故障插件不阻塞启动、关闭/卸载按逆序清理；不加载任意 Go 代码、不绕过工具管线/审批/授权。
- **当前状态**：详细设计 V2（`DEL-241` V2），按第 1 轮独立设计审查 `DEL-242`（FAIL：B-01~B-03 + N-01~N-08）修订；**待第 2 轮独立复审；未改源码**。
- **关键要点**：
  1. 仅支持 `tool` 贡献（MCP-backed `aiTool`），Provider/订阅/步骤贡献延后；
  2. 权限清单显式枚举 `mcpServers`/`capabilities`/`tools`，拒绝 `*` 通配与隐藏提权；写工具 `NeedApproval` 恒真，`AllowWrite` 不被插件扩展；
  3. 启动加载全局启用插件并按注册顺序追加到 `s.pluginTools`，`toolCatalog()` 纳入；`App.Close` 与 `Disable`/`Unload` 逆序清理；
  4. E2E schema 37（Entries 74、UpFiles 37）；无新 HTTP/前端/依赖。
- **未决问题 / 风险**：仅全局插件作用域（用户级插件待工具目录支持 owner 后）；无热重载/交易安装；可用性依赖已配置 MCP server。

> 文档类型：`DESIGN`
> Deliverable ID：`DEL-241`（V2）
> 变更记录：V1（2026-12-29）初版；V2（2026-12-29，按 `DEL-242` 修订）：插件作用域收敛为**全局 `(org_id=0,user_id=0)`**（与全局 `toolCatalog` 一致，消除跨租户泄漏，启动期加载）；`NeedApproval` 改为由 MCP server `ReadOnly` 与真实 MCP 工具 `Annotations.ReadOnlyHint` 经 `mcpToolNeedsApproval` 推导，manifest 不可伪造；权限清单封闭为精确能力白名单 `{"mcp.call"}` 与 `Permissions.Tools`/`MCPServers` 双向精确相等，并拒绝与内置工具重名。
> Stage：`2026-12-29_runtime-plugins` / Task ID：`TASK-001`
> 日期：2026-12-29
> 状态声明：**设计待审查；未改代码。**

---

## 1. 目标与非目标

### 1.1 目标

1. 迁移 `000037_plugins.up/down.sql` + E2E schema 摘要重算至 37（Entries 74、UpFiles 37）。
2. `internal/plugin`（零内部依赖）：`Plugin`/`Manifest`/`Permission` DTO、`Store` 接口、`Service`（`Register`/`Enable`/`Disable`/`Unload`/`Get`/`List`）、`ValidateManifest` 纯函数与错误哨兵。
3. `internal/db/plugins.go`：SQLite Store，owner 隔离、checksum（canonical manifest JSON）、状态 `disabled|enabled|failed`、按注册序号 `seq` 排序、与 `domain_events`（`plugin.registered`/`enabled`/`disabled`/`unloaded`）同事务。
4. `internal/server/plugin_adapter.go`：
   - `Server.pluginTools []aiTool` + `Server.pluginBindings []pluginBinding{ID, Name, Tools []aiTool}` + `Server.plugins *plugin.Service`；`toolCatalog()` 在 `s.mcpTools` 之后追加 `s.pluginTools`（`toolSourcePlugin`）；
   - `LoadEnabledPlugins(ctx)`：`newWithDeps` 装配后调用（无 owner 参数，仅加载全局 `(0,0)`）；按 `seq` 加载 enabled 插件，校验 manifest、MCP server 存在性与工具名不冲突，构造 `aiTool{Name:"plugin_"+spec.Name, Exec: mcpToolExec(server, tool), NeedApproval: mcpToolNeedsApproval(cfg.ReadOnly, mcpTool.Annotations), ...}`；失败插件标记 `failed` 并 `slog.Warn`，不阻塞启动；
   - `UnloadPlugin(id)`/`UnloadAllPlugins()`：逆序清理 `s.pluginTools` 中对应项；`newWithDeps` 通过 `app.OnClose(func(context.Context) error { s.UnloadAllPlugins(); return nil })` 注册逆序清理钩子（不改 `internal/core`）；`s.pluginTools`/`s.pluginBindings` 由 `Server.pluginMu sync.Mutex` 串行化；
   - 已注册插件工具与内置工具**完全共用** `toolCatalog` → `aiToolByName` → S5-1 工具管线 → `NeedApproval`/`AllowWrite`/审批与审计。
5. 测试与 `CHANGELOG.md`、10.1 模板测试报告、§8 执行报告。

### 1.2 非目标

- 不加载任意 Go 代码/动态库/外部二进制；不新增 HTTP/前端/依赖；
- 不实现 Provider 贡献、订阅/事件贡献、步骤模板贡献、热重载与远程市场；
- 不改 `internal/pipeline`、`internal/workflow`、`internal/profile`、`internal/pattern`、`internal/agent`、`internal/capability`、`internal/core` 的既有接口；
- 不改审批/授权/审计语义：插件工具不能绕过 `NeedApproval`、`AllowWrite`、`scheduledJobBlacklist` 与 `domain_events`。

## 2. 现状证据

| 现状 | 证据 | P2-3 处理 |
|---|---|---|
| `toolCatalog()` 每次按 `aiTools` + `pipelineTool()` + `runJobTool()` + `codeTool()` + `s.mcpTools` 重建 | `internal/server/tool_registry.go:179-205` | 追加 `s.pluginTools`；`normalizeTool` 统一处理 `Source`/`Kind`/`Access`/`Capabilities` |
| MCP 工具执行器 `mcpToolExec(server, tool)` 与审批判定 `mcpToolNeedsApproval` 已存在 | `internal/server/tool_registry.go:79-105` | 插件工具直接复用，不新增执行路径 |
| `aiTool` 含 `Source toolSource`（`builtin`/`mcp`）与 `NeedApproval`/`Access`/`Capabilities` | `internal/server/aitools.go:52-68`、`tool_registry.go:35-41` | 新增 `toolSourcePlugin = "plugin"`（仅分类标记，不参与审批推导） |
| `core.App` 有 `closers` 逆序清理 | `internal/core/app.go:82-94,291` | 在 server 装配时注册 `UnloadAllPlugins` closer，不改 core |
| `domain_events` append-only + `workflow`/`profile` 生命周期事件 | `000035_domain_events` | 追加 `plugin.*` 事件（SubjectType=`plugin`） |

## 3. 数据模型（`000037_plugins`）

```sql
CREATE TABLE plugins (
    id             TEXT PRIMARY KEY,
    org_id         INTEGER NOT NULL DEFAULT 0, -- P2-3 仅全局作用域 (0,0)
    user_id        INTEGER NOT NULL DEFAULT 0,
    name           TEXT NOT NULL,
    kind           TEXT NOT NULL DEFAULT 'tool', -- P2-3 仅 'tool'
    manifest_json  TEXT NOT NULL,
    checksum       TEXT NOT NULL,
    permissions_json TEXT NOT NULL DEFAULT '{}',
    status         TEXT NOT NULL DEFAULT 'disabled', -- disabled | enabled | failed
    seq            INTEGER NOT NULL DEFAULT 0,
    last_error     TEXT NOT NULL DEFAULT '',
    created_by     INTEGER NOT NULL DEFAULT 0,
    created_at     TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at     TEXT NOT NULL DEFAULT (datetime('now')),
    UNIQUE (org_id, user_id, name)
);
CREATE INDEX idx_plugins_owner ON plugins(org_id, user_id, seq, id);
```

- `down`：`DROP TABLE plugins;`；无 `BEGIN/COMMIT`/`IF NOT EXISTS`。
- `seq` 由全局作用域 `(0,0)` 内 `MAX(seq)+1` 分配，决定加载顺序与逆序卸载顺序；Store 保留 `(org_id,user_id)` 参数但 adapter 恒传 `(0,0)`，用户级插件留待工具目录支持 owner 后再开放。
- E2E schema：version 37、Entries 74、UpFiles 37，常量/清单/基线测试同提交重算。

## 4. `internal/plugin` 契约

```go
package plugin

var (
    ErrDisabled      = errors.New("plugin: disabled")
    ErrNotFound      = errors.New("plugin: not found")
    ErrInvalidManifest = errors.New("plugin: invalid manifest")
    ErrPermissionDenied = errors.New("plugin: permission denied")
    ErrNameExists    = errors.New("plugin: name already exists")
    ErrChecksumMismatch = errors.New("plugin: checksum mismatch")
)

type Permission struct {
    MCPServers   []string `json:"mcpServers,omitempty"`   // 精确 MCP server 名
    Capabilities []string `json:"capabilities,omitempty"` // 精确能力声明，如 "mcp.call"
    Tools        []string `json:"tools,omitempty"`        // 声明贡献的工具名（须与 Manifest.Tools 一致）
}

type ToolSpec struct {
    Name           string         `json:"name"`           // 小写工具名，^[a-z][a-z0-9_-]{0,63}$
    MCPServer      string         `json:"mcpServer"`      // 必须出现在 Permission.MCPServers
    MCPTool        string         `json:"mcpTool"`        // 对应 MCP 工具名
    Description    string         `json:"description"`
    InputSchema    map[string]any `json:"inputSchema"`
    ReadOnlyHint   bool           `json:"readOnlyHint"`
    Capabilities   []string       `json:"capabilities,omitempty"` // 须为 Permission.Capabilities 子集
}

type Manifest struct {
    Name        string       `json:"name"`
    Kind        string       `json:"kind"` // 仅 "tool"
    Permissions Permission  `json:"permissions"`
    Tools       []ToolSpec   `json:"tools"`
}

type Plugin struct {
    ID, Name, Kind, ManifestJSON, Checksum, PermissionsJSON, Status, LastError string
    OrgID, UserID, Seq, CreatedBy int64
    CreatedAt, UpdatedAt string
}

type DomainEvent struct {
    ID, Type, SubjectType, SubjectID, PayloadJSON, Actor, CausationID, OccurredAt string
    OrgID, UserID int64
    WorkflowID, ExecutionID string
}

type Store interface {
    Register(ctx context.Context, p Plugin, evt DomainEvent) (Plugin, error)
    SetStatus(ctx context.Context, orgID, userID int64, id, status, lastError string, evt DomainEvent) (Plugin, error)
    Get(ctx context.Context, orgID, userID int64, id string) (Plugin, error)
    List(ctx context.Context, orgID, userID int64, limit int) ([]Plugin, error)
    ListByStatus(ctx context.Context, orgID, userID int64, status string) ([]Plugin, error)
    Unload(ctx context.Context, orgID, userID int64, id string, evt DomainEvent) error
}

type Service struct { store Store; enabled bool }
func NewService(store Store, enabled bool) *Service
func (s *Service) Enabled() bool
func (s *Service) Register(ctx context.Context, m Manifest) (Plugin, error)
func (s *Service) Enable(ctx context.Context, id string) (Plugin, error)
func (s *Service) Disable(ctx context.Context, id string) (Plugin, error)
func (s *Service) MarkFailed(ctx context.Context, id, reason string) (Plugin, error)
func (s *Service) Unload(ctx context.Context, id string) error
func (s *Service) Get(ctx context.Context, id string) (Plugin, error)
func (s *Service) List(ctx context.Context, limit int) ([]Plugin, error)
func (s *Service) ListByStatus(ctx context.Context, status string) ([]Plugin, error)
// Service 内部恒以 (0,0) 全局作用域调用 Store；校验 checksum == sha256(manifest_json) 并写 plugin.* 事件。
```

- **ValidateManifest（纯函数， Register/Enable 均调用）**：
  1. `Name` 与 `Kind=="tool"` 合法；`Tools` 非空且每项 `Name/MCPServer/MCPTool` 非空、`^[a-z][a-z0-9_-]{0,63}$`、长度 ≤64；
  2. **封闭权限白名单**：`Permissions.Capabilities` 与每条 `ToolSpec.Capabilities` 均为精确集合且 ⊆ 唯一允许值 `{"mcp.call"}`；不接受 `*`、前缀、空串或任何其它能力（确定性可验收，T2 断言）；
  3. **双向精确相等**：`Permissions.MCPServers` == `ToolSpec.MCPServer` 集合（去重后相等），`Permissions.Tools` == `ToolSpec.Name` 集合（去重后相等）；不相等即 `ErrPermissionDenied`；
  4. **写工具审批不可伪造**：`NeedApproval` 由 server 侧 `mcpToolNeedsApproval(cfg.ReadOnly, realMCPTool.Annotations.ReadOnlyHint)` 推导，忽略 manifest 的 `ReadOnlyHint` 声明；高危及写工具由既有审批/`AllowWrite` 控制，**绝不进入 `allowWrite`**（`job.AllowWrite` 保持权威）；插件工具名不得与内置/MCP 工具重名（碰撞标记 `failed`）；
  4. canonical JSON = `json.Marshal(Manifest)`，checksum = `sha256` 小写 hex；Store 校验一致性（同 P2-1/P2-2 模式）。
- **状态机**：`disabled` → `enabled` / `failed`；`failed` → `disabled` / `enabled`（重新校验后）；`enabled` → `disabled` / `failed`；`Unload` 从 Store 删除并禁止在有已加载绑定时直接删除（server 先逆序卸载再调用 Store.Unload）。
- **生命周期事件**（与状态同事务）：`plugin.registered`、`plugin.enabled`、`plugin.disabled`、`plugin.failed`、`plugin.unloaded`，`subject_type="plugin"`，`subject_id=plugin.ID`。

## 5. Server 装配与可逆清理

- `toolSourcePlugin = "plugin"`；`Server.pluginTools []aiTool` + `Server.plugins *plugin.Service`。
- `LoadEnabledPlugins(ctx)`（装配期调用一次，无 owner 参数）：
  1. `plugins, err := s.plugins.ListByStatus(ctx, 0, 0, "enabled")`（按 `seq` 升序）；`s.plugins == nil` 返回 `ErrDisabled`；
  2. 对每个插件：`ValidateManifest` → `checksum` → `MCPServer` 必须在 `s.cfg.AI.MCP.Servers` 且 `mcpCap.ListTools` 中存在 `MCPTool`；`plugin_` 名称不得与 `s.toolCatalog().ByName` 已有工具冲突；
  3. 构造 `aiTool{Name:"plugin_"+spec.Name, Desc:"[plugin: "+p.Name+"] "+spec.Description, Params: spec.InputSchema, Exec: mcpToolExec(spec.MCPServer, spec.MCPTool), NeedApproval: mcpToolNeedsApproval(cfg.ReadOnly, mcpTool.Annotations), Kind: toolKindPrimitive, Access: read/write, Capabilities: spec.Capabilities, Source: toolSourcePlugin}`；
  4. 任一失败 → `s.plugins.MarkFailed(0, 0, ..., err.Error(), ...)` + `slog.Warn` 继续下一个（**故障插件不阻塞启动/其它插件**）；
  5. 成功项按 `seq` 追加到 `s.pluginTools` 并记入 `s.pluginBindings`（插件 ID → 工具切片）；`toolCatalog()` 立即反映；注册顺序 = `pluginTools` 顺序。
- **逆序清理**：
  - `UnloadPlugin(ctx, orgID, userID, id)`：从 `s.pluginTools` 末尾向前移除属于该插件的所有工具（逆序），再调用 `s.plugins.Unload` 写 `plugin.unloaded`；
  - `UnloadAllPlugins()`：`App.Close` 逆序清理钩子中从末尾向前清空 `s.pluginTools`（不修改 DB，仅释放内存绑定）；
  - `DisablePlugin`：先逆序移除内存工具，再 `s.plugins.Disable` 写状态与事件。
- **安全边界**：插件工具走 `toolCatalog()` → `aiToolByName` → `checkToolAllowWrite`/`authorizeTool`/`NeedApproval`/`scheduledJobBlacklist`（工具名 `plugin_*` 不在黑名单，但其底层 MCP 调用仍受 `mcpToolExec` 与审批约束）；**无插件代码执行、无 DB 连接注入、无 AllowWrite 扩展**。
- **作用域不变量**：P2-3 插件为全局 `(org_id=0,user_id=0)` 声明式 MCP 工具，与现有全局 MCP server 配置同级；`toolCatalog()` 无 owner 上下文，因此不引入用户级插件，避免跨租户可见性缺陷。用户级插件需先扩展工具目录 owner 维度，留待后续阶段。

## 6. E2E Schema 与文件边界

- 同提交更新 `e2e_schema_digest.go`（Entries 74、UpFiles 37，重算 Bytes/SHA/Manifest/Confusable）、`e2e_bootstrap.go`（FinalVersion 37、名称清单、注释）、`migration_baseline_test.go`（`plugins` 表与关键列）。
- 新增：`internal/db/migrations/000037_plugins.{up,down}.sql`、`internal/db/plugins.go`、`plugins_test.go`、`internal/plugin/{manifest.go,plugin.go,service.go,service_test.go}`、`internal/server/plugin_adapter.go`、`plugin_adapter_test.go`。
- 修改：`internal/server/{tool_registry.go,aitools.go,app.go,server.go}`、`internal/db/{e2e_schema_digest.go,e2e_bootstrap.go,migration_baseline_test.go}`、`CHANGELOG.md`、治理文档。
- 不改：`internal/pipeline/**`、`internal/workflow/**`、`internal/profile/**`、`internal/pattern/**`、`internal/agent/**`、`internal/capability/**`、`internal/core/**`、`go.mod`、前端、HTTP 路由。

## 7. 测试设计

| ID | 场景与断言 |
|---|---|
| T1 | 迁移 000037 + E2E schema 37（Entries 74、UpFiles 37、FinalVersion 37）与基线/E2E 必跑 |
| T2 | `ValidateManifest` 纯函数：合法清单、能力白名单外/`*`/空串拒绝、`Permissions.MCPServers`/`Tools` 与 `ToolSpec` 双向精确相等、非法名/空字段、canonical checksum |
| T3 | Store/Service SQLite（仅 `(0,0)` 全局作用域）：注册/启用/禁用/失败/卸载、seq 顺序、重名、checksum、事件矩阵与同事务 |
| T4 | `LoadEnabledPlugins` 与 `toolCatalog`：成功插件工具出现且 `Source=plugin`、manifest 伪称 readonly 但真实 MCP 工具非只读时 `NeedApproval=true`、故障插件标记 failed 不阻塞、重名拒绝、逆序卸载清理、禁用清除、`App.Close` 清理 |
| T5 | 安全边界：插件工具经 `aiToolByName` + `checkToolAllowWrite` 拒绝未授权写工具、`AllowWrite` 不被插件扩展、`mcpToolExec` 走既有 MCP 调用；无新路由/依赖 |
| T6 | 全量相关 `go test -tags sqlite_fts5`、`-race`、build、vet、烟测（schema 37）+ 10.1 模板测试报告 + §8 执行报告 |

## 8. 风险与回滚

| 风险 | 影响 | 缓解 |
|---|---|---|
| 插件权限过宽 | 越权写/高危能力 | 精确清单 + 拒绝 `*`/高危能力 + 写工具恒审批 + job AllowWrite 权威 |
| 故障插件阻塞启动 | 服务不可用 | 单插件错误隔离 + MarkFailed + warn + 继续 |
| 逆序清理遗漏 | 内存工具滞留 | `UnloadPlugin`/`UnloadAllPlugins` 逆序移除 + `App.Close` 钩子 + 测试 |
| 迁移改变摘要 | E2E 失败 | §6 同提交重算并全量验证 |

**回滚**：撤销新增文件与 `tool_registry.go`/`aitools.go`/`app.go`/`server.go` 分支、迁移 `000037.down.sql`，恢复 E2E 摘要至 36；无历史数据兼容负担。

## 9. 待确认

无（设计审查先进行，实施另授权）。
