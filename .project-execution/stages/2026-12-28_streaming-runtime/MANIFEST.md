# P1-S5-2 流式 Runtime 与 LLM 流式能力阶段清单

## 首屏摘要（面向人）

- **一句话结论**：把 chat 主 SSE 上游请求与自省路径接入 `capability.LLM` 原生流式接口，并抽出 `agent.StreamingRuntime` 承接 `handleAIChat` 循环；后续切片做 `ai_sessions` 双轨校验与 `web` 能力。
- **当前状态**：`DESIGNING`；第 1 轮独立设计审查 `DEL-176` FAIL（B-01~B-07）→ V2 → 第 2 轮 `DEL-177` FAIL（B-02/B-03/B-05 残留 + B-08）→ V3 → 第 3 轮 `DEL-178` FAIL（B-02/B-03 残留）→ V4 → 第 4 轮 `DEL-179` FAIL（B-02/B-03 正文未落）→ V5 → 第 5 轮 `DEL-180` **CONDITIONAL PASS（0 阻断）**；B-06/B-07 已拆出到 `2026-12-28_web-session-verification`（P1-S5-3）；用户授权 S5-2A+B 实施与测试（`DEL-181`），第 1 轮实施审查 `DEL-184` FAIL（I-01/I-02）→ 整改 → 第 2 轮实施复审 `DEL-185` **CONDITIONAL PASS（0 阻断）**，并补 I-01/I-02 回归测试；用户验收通过（`DEL-186`/`DEL-187`）；已按 `DEC-20261228-012` 冻结 `BASELINE-STREAMING-RUNTIME-V1` 并 commit/push（`DEL-188`/`DEL-189`）；未部署。
- **关键要点**：
  1. S5-2A：`capability.LLM` 增 `OpenStream`，`openai_compat` Provider 承接 `newAIUpstreamRequest`/`aiClient.Do`/状态错误处理；`handleAIChat` 与 `streamAIChatRefine` 改经 Provider；
  2. S5-2B：`internal/agent` 增 `StreamingRuntime`/`ChatSink`，`serverStreamingRuntime` 承接 chat 主循环（SSE 镜像、心跳、审批、工具管线、`ai_runs` 与 execution shadow、记忆抽取）；`handleAIChat` 变薄；
  3. S5-2C：`ai_sessions.messages` 与 `events.Service.Messages` 双轨对比校验（不切读路径）；`web` Provider 与 `web_search` 别名迁移；
  4. 三个切片独立验收，未授权的实施不做；无新迁移/路由/前端/依赖，E2E schema 保持 33。
- **需要你做什么**：无（阶段内自主推进设计审查，实施按切片授权）。

> 文档类型：`STAGE_MANIFEST`
> Stage：`2026-12-28_streaming-runtime`
> 日期：2026-12-28
> Manifest Version：V1

## 交付物清单

| Deliverable ID | Stage | Task ID | Artifact Type | Artifact Name | Relative Path | Owner Role | Version | Status |
|---|---|---|---|---|---|---|---|---|
| DEL-174 | 2026-12-28_streaming-runtime | TASK-001 | DECISION_RECORD | P1-S5-2 详细设计启动决策记录 | `.project-execution/stages/2026-12-28_streaming-runtime/decisions/DECISION_RECORD_STREAMING_RUNTIME_DESIGN_SCOPE.md` | Maintainer | V1 | ACCEPTED |
| DEL-175 | 2026-12-28_streaming-runtime | TASK-001 | DESIGN | P1-S5-2 流式 Runtime 与 LLM 流式能力详细设计（按 DEL-176~DEL-179 修订） | `.project-execution/stages/2026-12-28_streaming-runtime/design/DESIGN_STREAMING_RUNTIME.md` | Designer（Maintainer 兼任） | V5 | SUBMITTED |
| DEL-176 | 2026-12-28_streaming-runtime | TASK-001 | DESIGN_REVIEW | P1-S5-2 详细设计独立审查报告（第 1 轮，FAIL：B-01~B-07） | `.project-execution/stages/2026-12-28_streaming-runtime/review-reports/DESIGN_REVIEW_STREAMING_RUNTIME.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-177 | 2026-12-28_streaming-runtime | TASK-001 | DESIGN_REVIEW | P1-S5-2 详细设计独立审查报告（第 2 轮，V2 复审 FAIL：B-02/B-03/B-05 残留 + B-08） | `.project-execution/stages/2026-12-28_streaming-runtime/review-reports/DESIGN_REVIEW_STREAMING_RUNTIME_ROUND2.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-178 | 2026-12-28_streaming-runtime | TASK-001 | DESIGN_REVIEW | P1-S5-2 详细设计独立审查报告（第 3 轮，V3 复审 FAIL：B-02/B-03 残留） | `.project-execution/stages/2026-12-28_streaming-runtime/review-reports/DESIGN_REVIEW_STREAMING_RUNTIME_ROUND3.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-179 | 2026-12-28_streaming-runtime | TASK-001 | DESIGN_REVIEW | P1-S5-2 详细设计独立审查报告（第 4 轮，V4 复审 FAIL：B-02/B-03 正文未落） | `.project-execution/stages/2026-12-28_streaming-runtime/review-reports/DESIGN_REVIEW_STREAMING_RUNTIME_ROUND4.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-180 | 2026-12-28_streaming-runtime | TASK-001 | DESIGN_REVIEW | P1-S5-2 详细设计独立审查报告（第 5 轮，V5 复审 CONDITIONAL PASS：0 阻断） | `.project-execution/stages/2026-12-28_streaming-runtime/review-reports/DESIGN_REVIEW_STREAMING_RUNTIME_ROUND5.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-181 | 2026-12-28_streaming-runtime | TASK-001 | DECISION_RECORD | P1-S5-2A/B 实施与测试授权补录 | `.project-execution/stages/2026-12-28_streaming-runtime/decisions/DECISION_RECORD_STREAMING_RUNTIME_IMPL_AUTH.md` | Maintainer | V1 | ACCEPTED |
| DEL-182 | 2026-12-28_streaming-runtime | TASK-001 | IMPLEMENTATION_REPORT | P1-S5-2A/B 实施报告 | `.project-execution/stages/2026-12-28_streaming-runtime/implementation-reports/IMPLEMENTATION_REPORT_STREAMING_RUNTIME.md` | Implementer（Maintainer 兼任） | V1 | SUBMITTED |
| DEL-183 | 2026-12-28_streaming-runtime | TASK-001 | TEST_REPORT | P1-S5-2A/B 测试报告 | `.project-execution/stages/2026-12-28_streaming-runtime/test-reports/TEST_REPORT_STREAMING_RUNTIME.md` | Maintainer（验证执行） | V1 | SUBMITTED |
| DEL-184 | 2026-12-28_streaming-runtime | TASK-001 | IMPLEMENTATION_REVIEW | P1-S5-2A/B 独立实施审查报告（第 1 轮，FAIL：I-01/I-02） | `.project-execution/stages/2026-12-28_streaming-runtime/review-reports/IMPLEMENTATION_REVIEW_STREAMING_RUNTIME.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-185 | 2026-12-28_streaming-runtime | TASK-001 | IMPLEMENTATION_REVIEW | P1-S5-2A/B 独立实施审查报告（第 2 轮，I-01/I-02 整改复审 CONDITIONAL PASS：0 阻断） | `.project-execution/stages/2026-12-28_streaming-runtime/review-reports/IMPLEMENTATION_REVIEW_STREAMING_RUNTIME_ROUND2.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-186 | 2026-12-28_streaming-runtime | TASK-001 | DECISION_RECORD | P1-S5-2A/B 用户验收通过决策记录 | `.project-execution/stages/2026-12-28_streaming-runtime/decisions/DECISION_RECORD_STREAMING_RUNTIME_ACCEPTANCE.md` | Maintainer | V1 | ACCEPTED |
| DEL-187 | 2026-12-28_streaming-runtime | TASK-001 | ACCEPTANCE | P1-S5-2A/B 验收记录 | `.project-execution/stages/2026-12-28_streaming-runtime/acceptance/ACCEPTANCE_STREAMING_RUNTIME.md` | Maintainer（记录）/ User（验收） | V1 | ACCEPTED |
| DEL-188 | 2026-12-28_streaming-runtime | TASK-001 | DECISION_RECORD | P1-S5-2A/B 基线冻结与 commit/push 授权决策记录 | `.project-execution/stages/2026-12-28_streaming-runtime/decisions/DECISION_RECORD_STREAMING_RUNTIME_BASELINE_COMMIT.md` | Maintainer | V1 | ACCEPTED |
| DEL-189 | 2026-12-28_streaming-runtime | TASK-001 | BASELINE | P1-S5-2A/B 基线记录（BASELINE-STREAMING-RUNTIME-V1） | `.project-execution/stages/2026-12-28_streaming-runtime/baseline/BASELINE_STREAMING_RUNTIME_V1.md` | Maintainer | V1 | ACCEPTED |

## 阶段门禁

| Gate | 状态 | 证据/说明 |
|---|---|---|
| 详细设计 | 已提交，待独立设计审查 | `DEL-175` |
| 设计审查 | 第 1~4 轮 FAIL（`DEL-176`~`DEL-179`）→ V5 → 第 5 轮 `DEL-180` CONDITIONAL PASS（0 阻断；N-01~N-04 非阻断） | `DEL-175`~`DEL-180` |
| 实施授权 | 用户授权 S5-2A+B（`DEL-181`） | `DEL-181` |
| 实施 / 测试 | 已完成 | `DEL-182`、`DEL-183` |
| 实施审查 | 第 1 轮 FAIL（`DEL-184` I-01/I-02）→ 整改 → 第 2 轮 `DEL-185` CONDITIONAL PASS（0 阻断；N-01~N-05 非阻断） | `DEL-184`、`DEL-185` |
| 用户验收 | 已完成：验收通过（接受 N-01~N-05 非阻断） | `DEL-186`（`DEC-20261228-011`）、`DEL-187` |
| 基线/发布 | 基线 `BASELINE-STREAMING-RUNTIME-V1` 已冻结；已授权 commit/push；未部署 | `DEL-188`（`DEC-20261228-012`）、`DEL-189` |
