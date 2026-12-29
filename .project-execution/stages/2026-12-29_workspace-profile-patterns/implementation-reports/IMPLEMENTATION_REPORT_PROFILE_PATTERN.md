# Workspace Profile 与渐进式固化（P2-2）实施报告

## 首屏摘要（面向人）

- **一句话结论**：按 `DEL-225` V5 完成迁移 000036、`internal/profile`、`internal/pattern`、SQLite Store/只读事件读取、server 适配与 chat 网关最小接入；无新 HTTP/前端/依赖。
- **当前状态**：实施与测试完成，待独立实施审查；未 commit/push/deploy。
- **关键要点**：
  1. `workspace_profiles` 表 + 部分唯一索引 `active=1`；`internal/profile` 服务与 `domain_events` 同事务事件；
  2. `internal/pattern` 纯函数（脱敏正则/聚类/声明式草案，省略 `needs`）；
  3. `internal/db/workspace_profiles.go` 与 `execution_events_read.go`（owner+done 过滤）；
  4. `internal/server/{profile_adapter,pattern_adapter}.go`：`SuggestPatterns` 只读、`ConfirmPattern` 用户确认后只建 draft+校验+模拟、绝不 Publish；active Profile 仅在 chat `req.Gateway==""` 且网关可用时生效；
  5. E2E schema 36 与 `CHANGELOG.md` 已更新。

## 实施审查 I-01/I-02 整改

- `parseOccurredAt` 兼容 RFC3339 与 SQLite `datetime('now')` 文本，使 30 天窗口过滤在真实路径生效；`Cluster` 分组键改为 `(orgID,userID,Key)`，避免不同租户同 Steps 被静默丢弃；补混合租户与 SQLite 超期窗口断言。
- 复测：全量相关 `go test -tags sqlite_fts5`、`-race`、build、vet 全部 PASS。
