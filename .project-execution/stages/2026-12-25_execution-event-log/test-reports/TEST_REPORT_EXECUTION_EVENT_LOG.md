# 事件与执行日志底座（P0-S2）测试报告

## 首屏摘要（面向人）

- **一句话结论**：S2 相关全量测试、`-race`、构建、`go vet` 与临时二进制启动烟测均通过；E2E 既有测试在 `./internal/db` / `./internal/server` 全量中无条件执行通过。
- **当前状态**：测试完成；未 commit/push/deploy。
- **关键要点**：覆盖迁移/表/索引与 down、Store seq/分页/终态幂等、Recorder 禁用/降级/并发/Finish、DeriveMessages、Chat 工具轮与畸形 call 光源/影子一致、Pet source、失败 attempt、Pipeline skipped/failed/retry/早退/嵌套 parent、开关关闭零写入与 nil-safe、E2E schema 摘要。
- **未决问题 / 风险**：未执行真实浏览器/前端展示（S2 不涉及前端）；事件归档未实现。

> 文档类型：`TEST_REPORT`
> Deliverable ID：`DEL-128`
> Stage：`2026-12-25_execution-event-log` / Task ID：`TASK-001`
> 日期：2026-12-25

## 执行记录

| # | 命令 | 结果 |
|---|---|---|
| 1 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/events ./internal/db ./internal/server/ ./internal/config/... ./internal/pipeline/... ./cmd/workbench -count=1` | PASS：events 0.006s、db 5.431s、server 27.179s、config 0.009s、pipeline 1.216s、cmd/workbench 0.231s |
| 2 | `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/events ./internal/db ./internal/server -run 'TestRecorder|TestExecution|TestShadow|TestDerive|TestService|TestMessages|TestStartExecution' -count=1` | PASS：events 1.023s、db 1.357s、server 10.285s |
| 3 | `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...` | PASS |
| 4 | `CGO_ENABLED=1 go vet -tags sqlite_fts5 ./...` | PASS |
| 5 | 临时二进制启动烟测（`/tmp/workbench-s2 -config /tmp/wbs2/config.yaml`，port 18082） | `/` 200；`/api/userinfo` 401；DB 表 `executions`/`execution_events` 存在；`schema_migrations` 最新 version=32；随后停止并清理 |

## 覆盖说明

- T1：`TestExecutionEventsMigrationAndDown`（表/索引/down）。
- T2：`TestExecutionStoreCRUD`/`TestExecutionStoreValidation`（默认值、seq、分页、终态幂等/冲突、级联、校验）。
- T3/T4：`internal/events/events_test.go`（`TestDeriveMessages*`、`TestServiceDisabledAndNormalize`、`TestStartExecutionStartedAppendFailure`、`TestRecorderDegradedAndFinish`、`TestRecorderValidationAndConcurrentEmit`、`TestMessagesFormatCheck`、`TestNewServiceNilStore`）。
- T5~T7：`internal/server/execution_shadow_test.go`（chat 工具轮两段 Derive 断言、pet source、失败 attempt、畸形 tool call、pipeline ok/if skip/failed/上游 skip、retry 多次 started、CreatePipelineRun 失败早退、嵌套 parent/source、enabled=false 零写入、nil-safe）。
- T8：E2E schema 摘要与 `TestE2E*` 在 #1 全量中通过（未跳过）。
- T9/T10：见 #2~#5。
- 未覆盖：真实模型/真实浏览器端到端；事件归档与清理。

## 实施审查 I-01 整改后复测

| 命令 | 结果 |
|---|---|
| `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/events ./internal/db ./internal/server/ -count=1` | PASS：events 0.005s、db 5.315s、server 28.154s |
| `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/server -run 'TestExecutionShadow' -count=1` | PASS：server 15.755s |

- 覆盖补充：T5 逐项断言（role/content/toolCalls/toolCallID）+ 畸形 call；CreateAIRun 失败无 execution；自省分支；execRunPipeline source/parent；RunJobNow 与 execAIJob cron source；failing Store 故障隔离。
