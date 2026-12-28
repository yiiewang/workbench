# P1-S5 Agent Runtime 与工具执行管线阶段清单

## 首屏摘要（面向人）

- **一句话结论**：抽取 `internal/agent` 契约（Runtime/ToolPipeline/Approver/EventSink）与统一工具执行管线（pre/guard/approval/execute/post），将 chat 工具轮、agent 循环、pipeline/job 工具步统一到一条管线，并新增非流式 AgentRuntime 实现迁移 pipeline llm / pet / mail_advice；chat 流式主循环迁移与 LLM 主 SSE 接入拆为 S5-2 切片。
- **当前状态**：设计 V4 经 3 轮审查 `DEL-164` CONDITIONAL PASS（0 阻断）；用户授权 S5-1 实施与测试（`DEL-165`）；第 1 轮实施审查 `DEL-168` FAIL（I-01/I-02）→ 整改 → 第 2 轮 `DEL-169` CONDITIONAL PASS（0 阻断）；用户验收通过（`DEL-170`/`DEL-171`）；已按 `DEC-20261228-008` 冻结 `BASELINE-AGENT-RUNTIME-V1` 并 commit/push（`DEL-172`/`DEL-173`）；未部署。
- **关键要点**：
  1. `internal/agent` 零内部依赖：定义 `ToolCall/ToolRequest/ToolOutcome/ToolPipeline`、`Runtime/RunRequest/RunResult`、`EventSink`、`Approver/ApprovalDecision`；
  2. server 侧 `tool_pipeline.go` 实现统一管线，按调用模式（interactive chat / static job-pipeline）保留现有错误文案、授权判定、审批、panic 兜底、参数校验、审计、结果截断与执行事件；
  3. `agent_runtime.go` 实现非流式 `agent.Runtime`，`aiChatAgentWith` 变薄委托；`execPipelineLLM`/`pet_reactor`/`mail_advice` 行为不变；
  4. S5-2 切片（chat SSE/LLM 主 SSE/`ai_sessions` 校验）在本设计中给出接口与路线，实施另行授权；
  5. 无 DB 迁移/路由/前端/依赖变更，E2E schema 保持 33。
- **需要你做什么**：如需部署或启动 S5-2 请告知。
- **未决问题 / 风险**：chat 工具轮与静态路径在错误文案/审批/事件上的差异必须在管线中显式参数化；审批抽象不得改变 `aiApprovals` 的一次性/归属/会话放行语义。

> 文档类型：`STAGE_MANIFEST`
> Stage：`2026-12-28_agent-runtime`
> 日期：2026-12-28
> Manifest Version：V1

## 交付物清单

| Deliverable ID | Stage | Task ID | Artifact Type | Artifact Name | Relative Path | Owner Role | Version | Status |
|---|---|---|---|---|---|---|---|---|
| DEL-160 | 2026-12-28_agent-runtime | TASK-001 | DECISION_RECORD | P1-S5 详细设计启动决策记录 | `.project-execution/stages/2026-12-28_agent-runtime/decisions/DECISION_RECORD_AGENT_RUNTIME_DESIGN_SCOPE.md` | Maintainer | V1 | ACCEPTED |
| DEL-161 | 2026-12-28_agent-runtime | TASK-001 | DESIGN | P1-S5 Agent Runtime 与工具执行管线详细设计（按 DEL-162~DEL-164 修订） | `.project-execution/stages/2026-12-28_agent-runtime/design/DESIGN_AGENT_RUNTIME.md` | Designer（Maintainer 兼任） | V4 | SUBMITTED |
| DEL-162 | 2026-12-28_agent-runtime | TASK-001 | DESIGN_REVIEW | P1-S5 详细设计独立审查报告（第 1 轮，FAIL：B-01~B-04） | `.project-execution/stages/2026-12-28_agent-runtime/review-reports/DESIGN_REVIEW_AGENT_RUNTIME.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-163 | 2026-12-28_agent-runtime | TASK-001 | DESIGN_REVIEW | P1-S5 详细设计独立审查报告（第 2 轮，V2 复审 FAIL：B-02/B-03/B-04 残留旧文） | `.project-execution/stages/2026-12-28_agent-runtime/review-reports/DESIGN_REVIEW_AGENT_RUNTIME_ROUND2.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-164 | 2026-12-28_agent-runtime | TASK-001 | DESIGN_REVIEW | P1-S5 详细设计独立审查报告（第 3 轮，V3 复审 CONDITIONAL PASS：0 阻断） | `.project-execution/stages/2026-12-28_agent-runtime/review-reports/DESIGN_REVIEW_AGENT_RUNTIME_ROUND3.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-165 | 2026-12-28_agent-runtime | TASK-001 | DECISION_RECORD | P1-S5-1 实施与测试授权（灵活模式）决策记录 | `.project-execution/stages/2026-12-28_agent-runtime/decisions/DECISION_RECORD_AGENT_RUNTIME_IMPL_AUTH.md` | Maintainer | V1 | ACCEPTED |
| DEL-166 | 2026-12-28_agent-runtime | TASK-001 | IMPLEMENTATION_REPORT | P1-S5-1 实施报告 | `.project-execution/stages/2026-12-28_agent-runtime/implementation-reports/IMPLEMENTATION_REPORT_AGENT_RUNTIME.md` | Implementer（Maintainer 兼任） | V1 | SUBMITTED |
| DEL-167 | 2026-12-28_agent-runtime | TASK-001 | TEST_REPORT | P1-S5-1 测试报告 | `.project-execution/stages/2026-12-28_agent-runtime/test-reports/TEST_REPORT_AGENT_RUNTIME.md` | Maintainer（验证执行） | V1 | SUBMITTED |
| DEL-168 | 2026-12-28_agent-runtime | TASK-001 | IMPLEMENTATION_REVIEW | P1-S5-1 独立实施审查报告（第 1 轮，FAIL：I-01/I-02） | `.project-execution/stages/2026-12-28_agent-runtime/review-reports/IMPLEMENTATION_REVIEW_AGENT_RUNTIME.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-169 | 2026-12-28_agent-runtime | TASK-001 | IMPLEMENTATION_REVIEW | P1-S5-1 独立实施审查报告（第 2 轮，I-01/I-02 整改复审 CONDITIONAL PASS：0 阻断） | `.project-execution/stages/2026-12-28_agent-runtime/review-reports/IMPLEMENTATION_REVIEW_AGENT_RUNTIME_ROUND2.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-170 | 2026-12-28_agent-runtime | TASK-001 | DECISION_RECORD | P1-S5-1 用户验收通过决策记录 | `.project-execution/stages/2026-12-28_agent-runtime/decisions/DECISION_RECORD_AGENT_RUNTIME_ACCEPTANCE.md` | Maintainer | V1 | ACCEPTED |
| DEL-171 | 2026-12-28_agent-runtime | TASK-001 | ACCEPTANCE | P1-S5-1 验收记录 | `.project-execution/stages/2026-12-28_agent-runtime/acceptance/ACCEPTANCE_AGENT_RUNTIME.md` | Maintainer（记录）/ User（验收） | V1 | ACCEPTED |
| DEL-172 | 2026-12-28_agent-runtime | TASK-001 | DECISION_RECORD | P1-S5-1 基线冻结与 commit/push 授权决策记录 | `.project-execution/stages/2026-12-28_agent-runtime/decisions/DECISION_RECORD_AGENT_RUNTIME_BASELINE_COMMIT.md` | Maintainer | V1 | ACCEPTED |
| DEL-173 | 2026-12-28_agent-runtime | TASK-001 | BASELINE | P1-S5-1 基线记录（BASELINE-AGENT-RUNTIME-V1） | `.project-execution/stages/2026-12-28_agent-runtime/baseline/BASELINE_AGENT_RUNTIME_V1.md` | Maintainer | V1 | ACCEPTED |

## 阶段门禁

| Gate | 状态 | 证据/说明 |
|---|---|---|
| 详细设计 | 已提交，待独立设计审查 | `DEL-161` |
| 设计审查 | 第 1/2 轮 FAIL（`DEL-162`/`DEL-163`）→ V3 → 第 3 轮 `DEL-164` CONDITIONAL PASS（0 阻断；N 项勘误 V4） | `DEL-161`~`DEL-164` |
| 设计审查 | 第 3 轮 `DEL-164` CONDITIONAL PASS（0 阻断）；用户授权 S5-1 实施/测试（`DEL-165`） | `DEL-161`~`DEL-165` |
| 实施 / 测试 | 已完成 | `DEL-167`、`DEL-168` |
| 实施审查 | 第 1 轮 FAIL（`DEL-168` I-01/I-02）→ 整改 → 第 2 轮 `DEL-169` CONDITIONAL PASS（0 阻断；N-01 产物已清理） | `DEL-168`、`DEL-169` |
| 用户验收 | 已完成：验收通过 | `DEL-170`（`DEC-20261228-007`）、`DEL-171` |
| 基线/发布 | 基线 `BASELINE-AGENT-RUNTIME-V1` 已冻结；已授权 commit/push；未部署 | `DEL-172`（`DEC-20261228-008`）、`DEL-173` |
| 用户验收 / 基线 | 未开始 | — |
