# 事件与执行日志底座（P0-S2）实施报告

## 首屏摘要（面向人）

- **一句话结论**：按 `DEL-120` V6 完成迁移 `000032`、`internal/events`、`*db.DB` 的 `events.Store` 实现、配置 `execution_log.enabled`、Chat/Pipeline/Job 影子双写与 E2E schema 摘要重算；旧读取路径/SSE/审批无行为变化。
- **当前状态**：实施与测试完成，待独立实施审查与用户验收；未 commit/push/deploy。
- **关键要点**：
  1. 新增 `internal/db/migrations/000032_execution_events.{up,down}.sql` 与 `internal/db/execution_events.go`（事务内 `MAX(seq)+1`、默认值归一、终态幂等/冲突拒绝）；
  2. 新增 `internal/events/{events.go,derive.go}`（Service/Recorder/Store/deriveMessages、`google/uuid` 自动 ID、degraded 降级、Finish 仍关闭状态）；
  3. Server：`Server.execEvents` 由 `newWithDeps` 按 `execution_log.enabled` 构造（nil-safe）；Chat 在 `CreateAIRun` 成功后创建 execution 并影子写事件（`user.message`/工具轮 `assistant.message(toolCalls)`+`tool.call`+`tool.result`/审批/最终 `assistant.message`/失败 `assistant.attempt`），统一 defer 收尾；`runPipeline` 顶部 defer + `onStep` 差分 + `reconcile`，source/trigger 经 ctx 传递（chat/pet/api/tool/job/cron）；
  4. E2E schema 摘要常量更新：Entries 62→64、UpFiles 31→32、Bytes 28687→30465、SHA=`749368de...c8828b`、Manifest=`b77a736d...b5218eb1f`、Confusable=`00c4b45f...99dc439`；`E2EMigrationsFinalVersion=32`、`e2eExpectedMigrationNames` 追加 000032、`migration_baseline_test.go` 加两表与关键列。
- **未决问题 / 风险**：同步影子写对单连接 SQLite 有写放大（按设计接受，可配置关闭）；事件保留/归档未实现（S2 非目标）。

> 文档类型：`IMPLEMENTATION_REPORT`
> Deliverable ID：`DEL-127`
> Stage：`2026-12-25_execution-event-log` / Task ID：`TASK-001`
> 日期：2026-12-25

## 修改文件

| 文件 | 类型 | 说明 |
|---|---|---|
| `internal/db/migrations/000032_execution_events.up.sql` / `.down.sql` | 新增 | `executions` + `execution_events` + 索引 |
| `internal/db/execution_events.go` | 新增 | `*db.DB` 实现 `events.Store` |
| `internal/db/execution_events_test.go` | 新增 | T1/T2 |
| `internal/events/events.go`、`derive.go` | 新增 | 类型/常量/Store/Service/Recorder/DeriveMessages |
| `internal/events/events_test.go` | 新增 | T3/T4（derive 测试在同文件） |
| `internal/server/execution_shadow.go` | 新增 | helpers、`executionStepTracker`、`finishExecution`、payload 转换 |
| `internal/server/execution_shadow_test.go` | 新增 | T5~T7 |
| `internal/server/{aichat.go,ai.go,pipeline.go,pipeline_http.go,aitools.go,aijob_exec.go,server.go,app.go}` | 修改 | 影子接线、source/ctx 包装、Server 字段与装配 |
| `internal/config/config.go`、`config_test.go`、`config.yaml` | 修改 | `ExecutionLogConfig` + 测试 + 配置项 |
| `internal/db/e2e_schema_digest.go`、`e2e_bootstrap.go`、`migration_baseline_test.go`、`e2e_schema_digest_test.go` | 修改 | §7 摘要常量/清单/注释/表断言 |
| `CHANGELOG.md` | 修改 | `[Unreleased]` 条目 |

## 与设计的注意点

- 未修改 `internal/pipeline`；步骤事件通过 `Runner.onStep` 快照差分 + `Run` 返回结果 `reconcile` 生成，保证 skipped/重试/失败步骤均有事件。
- Chat `assistant.message.toolCalls` 使用 `sanitizeToolCalls`（与 `msgs` 一致）；`tool.call` 记录原始 `res.ToolCalls` 参数；执行/SSE/failures 循环保持原样。
- `Recorder.Finish` 即使 degraded 仍尝试关闭 execution 状态；`Finish` 成功后 `Emit` 返回 `ErrRecorderFinished`。
- 测试文件按生产文件同名：`events_test.go` 包含 derive 测试（设计 §6 曾列 `derive_test.go`，实际按“a.go→a_test.go”纪律并入 `events_test.go` 以避免额外命名；derive.go 的测试均在 `events_test.go` 中以 `TestDeriveMessages*` 组织）。

## 实施审查 I-01 整改

- 加强 T5 断言：新增 `assertDerivedMatchesPayload`，对每个消息逐项比较 `role`/`content`/`tool_call_id`/`tool_calls`（id/name/arguments），覆盖正常工具轮与畸形 call 两个用例；不再只比较角色与长度。
- 补充测试：`TestExecutionShadowCreateAIRunFailureNoExecution`（触发器让 `ai_runs` 插入失败，断言不产生 execution）、`TestExecutionShadowRefineBranch`（自省模式只写最终稿、不写草稿）、`TestExecutionShadowRunPipelineToolSourceAndParent`（真实 `execRunPipeline` 路径 source=tool/parent 正确）、`TestExecutionShadowJobAndCronSource`（`RunJobNow`→source=job/trigger=job；`execAIJob` cron→source=job/trigger=cron）、`TestExecutionShadowStoreFailureDoesNotBreakPipeline`（注入 failing Store，管线/`pipeline_runs` 仍成功且无 execution）。
- 复测：`internal/events/internal/db/internal/server` 全量 PASS；`-race TestExecutionShadow` PASS。
