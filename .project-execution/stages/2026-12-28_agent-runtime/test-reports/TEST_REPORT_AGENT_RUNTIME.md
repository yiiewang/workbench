# Agent Runtime 与工具执行管线（P1-S5-1）测试报告

## 首屏摘要（面向人）

- **一句话结论**：S5-1 相关全量测试、新增管线/审批/Runtime 用例、`-race`、`go build`、`go vet` 与启动烟测均通过；无新迁移（schema=33）。
- **当前状态**：测试完成；未 commit/push。
- **关键要点**：覆盖管线顺序/短路/错误/并发、静态未授权+非法路径优先级、interactive fake Approver、审批适配器全分支（会话放行/decline/allowSession/timeout/ctx Done）、Runtime 委托/Kind/partial reasoning/executor 注入与 forceAnswer；既有审批/取消/agent/pipeline/pet/mail 测试零回归。

> 文档类型：`TEST_REPORT`
> Deliverable ID：`DEL-167`
> Stage：`2026-12-28_agent-runtime` / Task ID：`TASK-001`
> 日期：2026-12-28

## 执行记录

| # | 命令 | 结果 |
|---|---|---|
| 1 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/agent ./internal/server ./internal/capability ./internal/config/... ./internal/events/... ./internal/workspace ./internal/db/... ./internal/pipeline/... ./cmd/workbench -count=1` | PASS：agent 0.005s、server 30.040s、capability 0.009s、config 0.013s、events 0.009s、workspace 0.013s、db 6.116s、pipeline 1.216s、cmd 0.231s |
| 2 | `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/agent ./internal/server -run 'TestToolPipeline|TestApprovalAdapter|TestAgentRuntime|TestServerAgentRuntime|TestRunToolWithApproval|TestAIWriteToolApproval|TestWorkspaceArtifact' -count=1` | PASS：agent 1.020s、server 10.220s |
| 3 | `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...` / `go vet -tags sqlite_fts5 ./...` | PASS |
| 4 | 临时二进制启动烟测（port 18085，临时 DB） | `/` 200；`/api/userinfo` 401；schema_migrations 最新 version=33；随后停止并清理 |

## 实施审查 I-01/I-02 整改后复测

| 命令 | 结果 |
|---|---|
| `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/agent ./internal/server ./internal/capability ./internal/config/... ./internal/events/... ./internal/workspace ./internal/db/... ./internal/pipeline/... ./cmd/workbench -count=1` | PASS：agent 0.005s、server 30.201s、capability 0.007s、config 0.013s、events 0.007s、workspace 0.015s、db 6.028s、pipeline 1.217s、cmd 0.221s |
| `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/agent ./internal/server -run 'TestToolPipeline|TestApprovalAdapter|TestAgentRuntime|TestServerAgentRuntime|TestRunToolWithApproval|TestAIWriteToolApproval|TestWorkspaceArtifact' -count=1` | PASS：agent 1.021s、server 10.179s |
| `go build` / `go vet` | PASS |

- 新增断言：`TestAgentRuntimeDelegationAndKind` 验证 `System`/`Prompt` 透传。
