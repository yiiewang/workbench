# ai_sessions 双轨校验与 web Provider（P1-S5-3A/B）测试报告

## 首屏摘要（面向人）

- **一句话结论**：全量相关测试、`-race`、build、vet 与临时二进制启动烟测均通过；无新迁移（schema=33）。
- **当前状态**：测试完成；未 commit/push。

> 文档类型：`TEST_REPORT`
> Deliverable ID：`DEL-197`
> Stage：`2026-12-28_web-session-verification` / Task ID：`TASK-001`
> 日期：2026-12-29

## 执行记录

| # | 命令 | 结果 |
|---|---|---|
| 1 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/sessionverify ./internal/agent ./internal/capability ./internal/server ./internal/config/... ./internal/events/... ./internal/workspace ./internal/db/... ./internal/pipeline/... ./cmd/workbench -count=1` | PASS：sessionverify 0.005s、agent 0.005s、capability 0.005s、server 30.371s、config 0.013s、events 0.006s、workspace 0.012s、db 5.966s、pipeline 1.215s、cmd 0.217s |
| 2 | `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/sessionverify ./internal/capability ./internal/server -run 'TestParseNormalizeAndCompare|TestVerifyRun|TestWebMCPProviderAndConfig|TestToolPipeline|TestApprovalAdapter|TestServerStreamingRuntime|TestWorkspaceArtifact' -count=1` | PASS：sessionverify 1.022s、server 10.114s |
| 3 | `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...` / `go vet -tags sqlite_fts5 ./...` | PASS |
| 4 | 临时二进制启动烟测（port 18087，`capabilities.web: mcp`） | `/` 200；`/api/userinfo` 401；schema_migrations 最新 version=33；随后停止并清理 |

## 实施审查 I-01 整改后复测

| 命令 | 结果 |
|---|---|
| `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/sessionverify ./internal/agent ./internal/capability ./internal/server ./internal/config/... ./internal/events/... ./internal/workspace ./internal/db/... ./internal/pipeline/... ./cmd/workbench -count=1` | PASS：sessionverify 0.005s、server 30.593s、config 0.012s 等 |
| `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/sessionverify ./internal/capability ./internal/server -run 'TestParseNormalizeAndCompare|TestVerifyRun|TestWebMCPProviderAndConfig|TestToolPipeline|TestApprovalAdapter|TestServerStreamingRuntime|TestWorkspaceArtifact' -count=1` | PASS：sessionverify 1.020s、server 10.040s |
| `go build` / `go vet` | PASS |

- 新增断言：空串/空白/`null`/`{}` 顶层 JSON 报错；空 assistant 行两侧丢弃；`VerifyRun` 守卫顺序。
