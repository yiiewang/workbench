# 流式 Runtime 与 LLM 流式能力（P1-S5-2A/B）测试报告

## 首屏摘要（面向人）

- **一句话结论**：全量相关测试、`-race`、build、vet 与临时二进制启动烟测均通过；新增 `OpenStream` Provider 与 StreamingRuntime 测试；E2E schema 保持 33。
- **当前状态**：测试完成；未 commit/push。

> 文档类型：`TEST_REPORT`
> Deliverable ID：`DEL-183`
> Stage：`2026-12-28_streaming-runtime` / Task ID：`TASK-001`
> 日期：2026-12-28

## 执行记录

| # | 命令 | 结果 |
|---|---|---|
| 1 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/agent ./internal/capability ./internal/server ./internal/config/... ./internal/events/... ./internal/workspace ./internal/db/... ./internal/pipeline/... ./cmd/workbench -count=1` | PASS：agent 0.005s、capability 0.004s、server 30.337s、config 0.011s、events 0.007s、workspace 0.008s、db 6.420s、pipeline 1.215s、cmd 0.238s |
| 2 | `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/agent ./internal/capability ./internal/server -run 'TestLLMOpenStreamProvider|TestServerStreamingRuntime|TestToolPipeline|TestApprovalAdapter|TestAgentRuntime|TestWorkspaceArtifact' -count=1` | PASS：agent 1.020s、server 8.002s |
| 3 | `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...` / `go vet -tags sqlite_fts5 ./...` | PASS |
| 4 | 临时二进制启动烟测（port 18086，临时 DB） | `/` 200；`/api/userinfo` 401；schema_migrations 最新 version=33；随后停止并清理 |

## 覆盖说明

- `TestLLMOpenStreamProvider`：200 headers 白名单/payload 不改写、非 200 StatusText/Snippet、build/upstream `StreamError`。
- `TestServerStreamingRuntime*`：usage 条件与 JSON、trace 回填、ToolRound 复用、build/upstream/非 200 错误分流、Open/Done 错误路径。
- 既有 chat/审批/自省/E2E 全量回归通过；S5-3 未实施。

## 实施审查 I-01/I-02 整改后复测

| 命令 | 结果 |
|---|---|
| `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/agent ./internal/capability ./internal/server ./internal/config/... ./internal/events/... ./internal/workspace ./internal/db/... ./internal/pipeline/... ./cmd/workbench -count=1` | PASS：agent 0.004s、capability 0.004s、server 31.128s、config 0.010s、events 0.006s、workspace 0.009s、db 6.380s、pipeline 1.215s、cmd 0.229s |
| `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/agent ./internal/capability ./internal/server -run 'TestLLMOpenStreamProvider|TestServerStreamingRuntime|TestToolPipeline|TestApprovalAdapter|TestAgentRuntime|TestWorkspaceArtifact' -count=1` | PASS：agent 1.019s、server 7.974s |
| `go build` / `go vet` | PASS |

## 实施审查整改后复测与回归测试

| 命令 | 结果 |
|---|---|
| `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/agent ./internal/capability ./internal/server ./internal/config/... ./internal/events/... ./internal/workspace ./internal/db/... ./internal/pipeline/... ./cmd/workbench -count=1` | PASS：agent 0.005s、capability 0.005s、server 34.859s、config 0.017s、events 0.006s、workspace 0.011s、db 6.152s、pipeline 1.216s、cmd 0.235s |
| `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/agent ./internal/capability ./internal/server -run 'TestLLMOpenStreamProvider|TestServerStreamingRuntime|TestHandleAIChatBuildErrorUsesServerError|TestToolPipeline|TestApprovalAdapter|TestAgentRuntime|TestWorkspaceArtifact' -count=1` | PASS：agent 1.024s、server 9.837s |
| `go build` / `go vet` | PASS |

- 新增 I-01/I-02 回归断言：`TestHandleAIChatBuildErrorUsesServerError`（build 错误走 500 `serverError`）、`TestServerStreamingRuntimeFailureTracePreserved`（失败运行保留已完成轮次 trace）。
