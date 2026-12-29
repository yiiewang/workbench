# P1-S5-1 Agent Runtime 与工具执行管线测试报告增补（10.1 模板）

## 文档元数据

- Deliverable ID：`DEL-206`
- 阶段标识：`2026-12-28_agent-runtime`（增补登记于 `2026-12-29_test-report-supplement`）
- Task ID：`TASK-001`
- Version：V1（增补）
- Status：`SUBMITTED`
- Owner Role：Maintainer（验证执行）
- 关联测试计划 / 原报告：`DESIGN_AGENT_RUNTIME.md` §7（T1~T8）；原 `test-reports/TEST_REPORT_AGENT_RUNTIME.md`（`DEL-197` 同阶段编号，基线 `BASELINE-AGENT-RUNTIME-V1`）
- 被执行实现版本：`85935cb`（`BASELINE-AGENT-RUNTIME-V1`，含 I-01/I-02 整改）
- 测试环境与工具链：Linux，`CGO_ENABLED=1 go test -tags sqlite_fts5`，testify，`-race`
- 说明：不重跑、不改冻结报告；证据取自原报告实际执行命令。

## 1. 测试对象与执行证据

- 测试范围：`internal/agent` ToolPipeline/Approver/Runtime 契约、`internal/server/{tool_pipeline,approval_adapter,agent_runtime}`、三条工具路径（interactive/static）与非流式 Runtime 委托。
- 实际执行命令与结果：
  1. `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/agent ./internal/server ./internal/capability ./internal/config/... ./internal/events/... ./internal/workspace ./internal/db/... ./internal/pipeline/... ./cmd/workbench -count=1` — PASS（agent 0.005s、server 30.201s、capability 0.007s、config 0.013s、events 0.007s、workspace 0.015s、db 6.028s、pipeline 1.217s、cmd 0.221s）。
  2. `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/agent ./internal/server -run 'TestToolPipeline|TestApprovalAdapter|TestAgentRuntime|TestServerAgentRuntime|TestRunToolWithApproval|TestAIWriteToolApproval|TestWorkspaceArtifact' -count=1` — PASS（agent 1.021s、server 12.321s）。
  3. `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...`、`go vet -tags sqlite_fts5 ./...` — PASS。
  4. 临时二进制启动烟测（port 18085）— `/` 200、`/api/userinfo` 401、schema=33。
- 未执行项：真实用户审批界面交互、真实外部模型/邮件网关。

## 2. 执行摘要

- 测试目标总数：8（T1~T8）
- `PASS`：8
- `FAIL`：0
- `UNKNOWN`：0
- `NOT COVERED`：0（目标范围内；外部模型仍为 stub）
- 结论摘要：管线顺序、审批适配全分支、Runtime 委托与 fake 替换均有真实断言与执行证据。

## 3. 测试矩阵与测试意图一致性

| 测试目标 | 测试用例 / 函数 | 追溯关系 | 测试目的摘要 | 实际断言与证据 | 状态 | 实际证明范围 | 未证明范围 |
|---|---|---|---|---|---|---|---|
| T1 管线契约 | `internal/agent/tool_test.go`（`TestToolPipelineOrderAndShortCircuit`、`TestToolPipelineConcurrentRun`） | §4.1 → outcome/短路/并发 | 阶段顺序、短路、错误传播、nil outcome、并发 | `assert.Equal(calls)`、`assert.ErrorIs`、`count.Load()==20`、`-race` PASS | PASS | 内存管线与 fake stage | 运行期动态增删阶段（设计禁止） |
| T2 chat 管线回归 | `internal/server/tool_pipeline_test.go`（`TestToolPipelineInteractiveFakeApprover`）+ 既有 `ai_runs_test.go`/`aiapproval_test.go` | §5.1 → interactive 顺序/审批 | fake Approver 拒绝/批准/错误、请求取消仍等待 | `fakeApprover.requests`、`map["error"]`、既有 `TestRunToolWithApproval_RequestCancelKeepsWaiting` PASS | PASS | 本地 SQLite/内存审批 hub 与 SSE writer | 真实前端审批卡片 |
| T3 静态工具路径 | `TestToolPipelineStaticOrderAndErrors` | §5.1 → static 顺序 | 未授权+非法路径先报授权、未知工具、成功写 | `require.ErrorContains` 按序断言、写盘结果断言 | PASS | 本地 SQLite/文件系统 | 远程工具执行 |
| T4 审批适配器 | `internal/server/approval_adapter_test.go`（`TestApprovalAdapterBranches`） | §5.1 → adapter 全分支 | allowed 短路、decline/allowSession/timeout/ctx Done、事件字段与 remove | `onResolved` 事件序列/字段、pending remove 断言、timeout 40ms 注入 | PASS | 内存 hub 与短超时 | 真实 5 分钟等待与多用户并发审批 |
| T5 非流式 Runtime | `internal/server/agent_runtime_test.go`（`TestAgentRuntimeDelegationAndKind`、`TestServerAgentRuntimeWithExecutorInjection`） | §5.2 → Kind/System/Prompt/partial reasoning/executor | fake Runtime 字段捕获、partial reasoning、executor 注入与 payload 轮次 | `fr.req.Kind/System/Prompt/Tools/Options`、`result.Reasoning`、`exec.calls`、`payloads` | PASS | stub 网关与 fake Runtime/Executor | 真实模型输出 |
| T6 可替换性 | `TestToolPipelineInteractiveFakeApprover`、`TestAgentRuntimeDelegationAndKind` | §3 → fake 注入 | fake Approver/Runtime/Executor 真实生效 | 调用计数与请求字段断言 | PASS | 进程内契约注入 | 外部插件实现（S9） |
| T7 范围/兼容 | `git diff --stat`、原命令 #3 | §6 → 无迁移/新路由/依赖 | 边界合规 | 无 DB/路由/前端/go.mod 变更；schema=33 | PASS | 当前工作树 diff | 线上部署 |
| T8 回归/构建 | 命令 #1~#4 | §7 → 全量回归 | 相关包/`-race`/build/vet/烟测 | 全部 PASS | PASS | 服务启动与相关包回归 | 浏览器 E2E/线上部署 |

## 4. 测试目的注释与证据一致性检查

- 新增测试目的说明：`PASS`；辅助函数职责：`PASS`；特殊类型证明边界：`PASS`。
- 测试缺陷（非阻断，来自 `DEL-168` N-01~N-05）：`T2` 未显式断言全部 SSE/shadow 事件字段组合；`T3` 未穷举所有 `toolGrant` 嵌套分支；`T5` 未逐字比对全部中文日志。结论：各测试目的与已列断言一致，未出现“注释声称超出断言”的 `BLOCKING` 缺陷；未证明范围见 §3。

## 5. 测试资产变更

- 新增测试：`internal/agent/tool_test.go`、`internal/server/{tool_pipeline,approval_adapter,agent_runtime}_test.go`；未删除/合并既有测试。
- 修改既有测试：无（审批/Runtime 既有测试零改动）。
- 删除/合并、改变意图：无（L3 不适用）；断言标准变化：无。
- Mock/持久化边界：真实 SQLite + 内存 `aiApprovalHub` 与 iris ContextPool 保留；fake 仅用于可替换性与 partial reasoning 断言。
- 确认：未因注释缺失删测试、未改语义、未降断言、未用 Mock 替代关键持久化边界。

## 6. 特殊测试与证明边界

- 并发：管线并发 `Run` + `-race` PASS。
- 故障注入：短 timeout（40ms）审批超时、ctx Done 运行结束、unknown tool、未授权写工具、非法参数。
- 崩溃恢复 / Fuzz / Benchmark：`NOT COVERED`（S5-1 不涉及）。
- 明确未证明内容：真实前端审批交互、真实模型与外部工具、线上部署。

## 7. 失败、未执行与未覆盖分析

- 首轮实施审查 `DEL-168` FAIL（I-01 `aiChatAgentWith` 缺 `Prompt`/`System`、I-02 测试未使用变量导致编译失败）已整改，`TestAgentRuntimeDelegationAndKind` 补 `System`/`Prompt` 断言；第 2 轮 `DEL-169` CONDITIONAL PASS（0 阻断）。
- 既有 `TestSendEmailCC*` 的 `captureNotify` `-race` 竞态属历史问题（非 S5-1 引入），未在本阶段修改。
