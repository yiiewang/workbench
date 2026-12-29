# ai_sessions 双轨校验与 web Provider（P1-S5-3A/B）实施报告

## 首屏摘要（面向人）

- **一句话结论**：按 `DEL-191` V3 完成 `internal/sessionverify` 纯函数与 `Server.VerifyRun` 只读诊断、`capabilities.web: mcp` 与 `webMCPProvider`；行为等价、无新迁移/路由/前端/依赖。
- **当前状态**：实施与测试完成，待独立实施审查；未 commit/push。
- **关键要点**：
  1. `internal/sessionverify`：扁平 JSON 解析、规范化（先过滤 tool 再折叠 assistant、`normalizeArgs`）、逐项 Diff；
  2. `internal/server/session_verify.go`：`VerifyRun` 按 `exec.RunID` 关联 `ai_runs.db_session_id`，校验 owner/run/status，显式 `sessionRows` 窗口，仅 `slog.Warn`，不接路由；
  3. `internal/server/web_provider.go` + wiring/config：`capabilities.web`（`""`/`"mcp"`），只读 MCP 候选发现（`ListTools` 失败跳过、大小写敏感）、`Search`/`Fetch`；`web_search` 别名不变；
  4. `CHANGELOG.md` 已补；`ErrWebUnavailable` 哨兵。

## 实施审查 I-01 整改

- `ParseSessionMessagesJSON` 对空串/空白/`null`/非数组顶层输入返回明确 error（与 V3 契约一致）；`NormalizeSessionRows` 丢弃空 assistant 行（与派生侧对齐）；`formatToolCalls` 改用 JSON 编码避免分隔符碰撞；`VerifyRun` 顺序与设计对齐（run→db_session_id→status）；设计文件边界修正 `ErrWebUnavailable` 位于 `registry.go`。
- 复测：全量相关 `go test -tags sqlite_fts5`、`-race`、build、vet 全部 PASS。
