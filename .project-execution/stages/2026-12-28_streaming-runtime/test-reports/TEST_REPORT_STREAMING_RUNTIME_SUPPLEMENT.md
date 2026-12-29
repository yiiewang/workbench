# P1-S5-2A/B 流式 Runtime 测试报告增补（10.1 模板）

## 文档元数据

- Deliverable ID：`DEL-207`
- 阶段标识：`2026-12-28_streaming-runtime`（增补登记于 `2026-12-29_test-report-supplement`）
- Task ID：`TASK-001`
- Version：V1（增补）
- Status：`SUBMITTED`
- Owner Role：Maintainer（验证执行）
- 关联测试计划 / 原报告：`DESIGN_STREAMING_RUNTIME.md` §5（T1~T3）；原 `test-reports/TEST_REPORT_STREAMING_RUNTIME.md`（`DEL-183`，基线 `BASELINE-STREAMING-RUNTIME-V1`）
- 被执行实现版本：`d1cbe01`（含 I-01/I-02 整改与回归测试）
- 测试环境与工具链：Linux，`CGO_ENABLED=1 go test -tags sqlite_fts5`，testify，`-race`
- 说明：不重跑、不改冻结报告；证据取自原报告实际执行命令。

## 1. 测试对象与执行证据

- 测试范围：`capability.LLM.OpenStream`、`agent.StreamingRuntime`/`ChatSink`、`serverStreamingRuntime`、`chatSinkAdapter`、`handleAIChat` 主循环委托与自省路径。
- 实际执行命令与结果：
  1. `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/agent ./internal/capability ./internal/server ./internal/config/... ./internal/events/... ./internal/workspace ./internal/db/... ./internal/pipeline/... ./cmd/workbench -count=1` — PASS（agent 0.005s、capability 0.005s、server 34.859s、config 0.017s、events 0.006s、workspace 0.011s、db 6.152s、pipeline 1.216s、cmd 0.235s）。
  2. `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/agent ./internal/capability ./internal/server -run 'TestLLMOpenStreamProvider|TestServerStreamingRuntime|TestHandleAIChatBuildErrorUsesServerError|TestToolPipeline|TestApprovalAdapter|TestAgentRuntime|TestWorkspaceArtifact' -count=1` — PASS（agent 1.024s、server 9.837s）。
  3. `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...`、`go vet -tags sqlite_fts5 ./...` — PASS。
  4. 临时二进制启动烟测（port 18086）— `/` 200、`/api/userinfo` 401、schema=33。
- 未执行项：真实模型网关、真实浏览器 SSE/断连可视化。

## 2. 执行摘要

- 测试目标总数：3（T1~T3）
- `PASS`：3
- `FAIL`：0
- `UNKNOWN`：0
- `NOT COVERED`：0（范围内）
- 结论摘要：OpenStream 契约/错误分流、StreamingRuntime 事件与轨迹、chat 主循环回归均有真实断言与执行证据。

## 3. 测试矩阵与测试意图一致性

| 测试目标 | 测试用例 / 函数 | 追溯关系 | 测试目的摘要 | 实际断言与证据 | 状态 | 实际证明范围 | 未证明范围 |
|---|---|---|---|---|---|---|---|
| T1 S5-2A OpenStream | `internal/server/streaming_runtime_test.go`（`TestLLMOpenStreamProvider`）+ 既有 chat/自省测试 | §5 T1 → headers/payload 不改写/非 200/错误类型 | Provider 与 chat/自省全量回归 | header 白名单、`X-Model-Request-Id`、payload 未变、`StatusText`/`Snippet`、`StreamError.Kind`（build/upstream）断言 | PASS | HTTP stub 与本地 Provider | 真实上游网关行为 |
| T2 S5-2B StreamingRuntime | `TestServerStreamingRuntimeSuccessAndToolRound`、`TestServerStreamingRuntimeToolRound`、`TestServerStreamingRuntimeErrors`、`TestServerStreamingRuntimeFailureTracePreserved` | §5 T2 → sink 顺序/ToolRound/错误分流/Done/trace | fake Stream/ToolRound/Finish/Sink 注入与失败 trace 保留 | usage 条件与 JSON、trace 类型断言、ToolRound/Failures、build/upstream/非 200 错误分流、Open/Done 错误、失败运行 `res.Trace` 非空 | PASS | 内存 sink 与 stub SSE 流 | 真实心跳/浏览器断连 |
| T3 全切片回归 | 命令 #1~#4、`TestHandleAIChatBuildErrorUsesServerError` | §5 T3 → 全量/构建/烟测 | 零回归与 build 错误走 500 | 全量 PASS；fake LLM `StreamError{build}` 经 HTTP 断言 500 | PASS | 服务启动、路由与相关包 | 前端 E2E/线上部署 |

## 4. 测试目的注释与证据一致性检查

- 新增测试目的说明、辅助函数职责、特殊类型边界：`PASS`。
- 测试缺陷（非阻断，`DEL-184`/`DEL-185` N-01~N-05）：未逐帧断言全部真实 SSE 心跳与浏览器断连恢复；未覆盖 `sink.Open()` 自定义非零错误的全分支。结论：无“注释声称超出断言”的 `BLOCKING` 缺陷，未证明范围见 §3。

## 5. 测试资产变更

- 新增测试：`internal/server/streaming_runtime_test.go`；扩展 `internal/server/capability_providers_test.go` 的 `fakeLLMProvider` 补 `OpenStream` 方法（按设计 §5 T1 要求，未降低原断言）。
- 删除/合并既有测试：无；改变既有测试意图：无（L3 不适用）。
- 断言标准变化：无；Mock/持久化边界：真实 SQLite 与 stub SSE 保留，fake Provider 仅验证替换性。
- 确认：未因注释缺失删测试、未改语义、未降断言、未用 Mock 替代关键真实持久化边界。

## 6. 特殊测试与证明边界

- 并发：`-race` PASS（含 streaming 与 S5-1/S3 相关用例）。
- 故障注入：非 200、build/upstream `StreamError`、Open/Done 错误、ToolRound 错误、失败运行部分 trace。
- 崩溃恢复 / Fuzz / Benchmark：`NOT COVERED`。
- 明确未证明内容：真实模型流式中断、浏览器心跳与断连恢复可视化、线上部署。

## 7. 失败、未执行与未覆盖分析

- 首轮实施审查 `DEL-184` FAIL：I-01 build 错误被误标 upstream 走 502；I-02 失败运行 trace 丢失。整改后补 `TestHandleAIChatBuildErrorUsesServerError`、`TestServerStreamingRuntimeFailureTracePreserved`，第 2 轮 `DEL-185` CONDITIONAL PASS（0 阻断）。
- 既有 `captureNotify` `-race` 竞态仍属历史问题，未修改既有测试。
