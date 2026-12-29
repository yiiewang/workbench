# 运行期插件机制（P2-3）实施报告

## 首屏摘要（面向人）

- **一句话结论**：按 `DEL-241` V2 完成迁移 000037、`internal/plugin` 契约/服务、SQLite Store、server 装配与逆序清理；无任意代码加载、无新 HTTP/前端/依赖。
- **当前状态**：实施与测试完成，待独立实施审查；未 commit/push/deploy。
- **关键要点**：
  1. `plugins` 表（全局 `(0,0)` 作用域、seq 顺序、checksum、`plugin.*` 事件同事务）；
  2. `internal/plugin`：封闭权限白名单、双向精确相等、canonical JSON/sha256、状态机与错误哨兵；
  3. `internal/db/plugins.go`：`dbPluginStore` 包装避免通用 `Get/List` 冲突；
  4. `internal/server/plugin_adapter.go`：`LoadEnabledPlugins`/故障隔离/`NeedApproval` 由真实 MCP 推导/重名拒绝/逆序卸载与 `app.OnClose`；
  5. E2E schema 37 与 `CHANGELOG.md` 已更新。

## 实施审查 I-01 整改

- `LoadEnabledPlugins` 改为按每个 `ToolSpec.MCPServer` 独立发现工具并缓存 `byServer`，`NeedApproval`/`Access`/`Exec` 均按目标 MCP server 的真实工具推导；新增 `TestPluginMultiMCPServers` 覆盖两 server 同名工具但只读标注相反的场景。
- 复测：全量相关 `go test -tags sqlite_fts5`、`-race`、build、vet 全部 PASS。
