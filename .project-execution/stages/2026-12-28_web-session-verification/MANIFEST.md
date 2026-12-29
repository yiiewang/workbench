# P1-S5-3 ai_sessions 双轨校验与 web Provider 阶段清单

## 首屏摘要（面向人）

- **一句话结论**：从 P1-S5-2 拆出的后续阶段，设计 `ai_sessions.messages` 与 `events.Service.Messages` 只读双轨校验及 `web/mcp` Provider；S5-3A/B 切片独立验收；未改源码。
- **当前状态**：`DESIGNING`；第 1 轮独立设计审查 `DEL-192` FAIL（B-01~B-03）→ V2 → 第 2 轮 `DEL-193` FAIL（仅 B-04 扁平 JSON 契约）→ V3 → 第 3 轮 `DEL-194` **CONDITIONAL PASS（0 阻断）**；用户授权 S5-3A+B 实施与测试（`DEL-195`），第 1 轮实施审查 `DEL-198` FAIL（仅 I-01）→ 整改 → 第 2 轮实施复审 `DEL-199` **CONDITIONAL PASS（0 阻断）**；用户验收通过（`DEL-200`/`DEL-201`）；已按 `DEC-20261229-002` 冻结 `BASELINE-WEB-SESSION-V1` 并 commit/push（`DEL-202`/`DEL-203`）；未部署。
- **关键要点**：双轨校验需先核对 `run_id → ai_runs.db_session_id` 的实际关联与消息形状；`web/mcp` Provider 需处理 `capability.MCP` 当前无 `web.search` 能力发现的问题，并保证 `web_search` 别名工具名/审批不变。
- **需要你做什么**：如需部署或后续阶段请告知。

> 文档类型：`STAGE_MANIFEST`
> Stage：`2026-12-28_web-session-verification`
> Manifest Version：V2

## 交付物清单

| Deliverable ID | Stage | Task ID | Artifact Type | Artifact Name | Relative Path | Owner Role | Version | Status |
|---|---|---|---|---|---|---|---|---|
| DEL-190 | 2026-12-28_web-session-verification | TASK-001 | DECISION_RECORD | P1-S5-3 详细设计启动决策记录 | `.project-execution/stages/2026-12-28_web-session-verification/decisions/DECISION_RECORD_WEB_SESSION_DESIGN_SCOPE.md` | Maintainer | V1 | ACCEPTED |
| DEL-191 | 2026-12-28_web-session-verification | TASK-001 | DESIGN | P1-S5-3 ai_sessions 双轨校验与 web Provider 详细设计（按 DEL-192/DEL-193 修订） | `.project-execution/stages/2026-12-28_web-session-verification/design/DESIGN_WEB_SESSION_VERIFICATION.md` | Designer（Maintainer 兼任） | V3 | SUBMITTED |
| DEL-192 | 2026-12-28_web-session-verification | TASK-001 | DESIGN_REVIEW | P1-S5-3 详细设计独立审查报告（第 1 轮，FAIL：B-01~B-03） | `.project-execution/stages/2026-12-28_web-session-verification/review-reports/DESIGN_REVIEW_WEB_SESSION_VERIFICATION.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-193 | 2026-12-28_web-session-verification | TASK-001 | DESIGN_REVIEW | P1-S5-3 详细设计独立审查报告（第 2 轮，V2 复审 FAIL：仅 B-04） | `.project-execution/stages/2026-12-28_web-session-verification/review-reports/DESIGN_REVIEW_WEB_SESSION_VERIFICATION_ROUND2.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-194 | 2026-12-28_web-session-verification | TASK-001 | DESIGN_REVIEW | P1-S5-3 详细设计独立审查报告（第 3 轮，V3 复审 CONDITIONAL PASS：0 阻断） | `.project-execution/stages/2026-12-28_web-session-verification/review-reports/DESIGN_REVIEW_WEB_SESSION_VERIFICATION_ROUND3.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-195 | 2026-12-28_web-session-verification | TASK-001 | DECISION_RECORD | P1-S5-3A/B 实施与测试授权决策记录 | `.project-execution/stages/2026-12-28_web-session-verification/decisions/DECISION_RECORD_WEB_SESSION_IMPL_AUTH.md` | Maintainer | V1 | ACCEPTED |
| DEL-196 | 2026-12-28_web-session-verification | TASK-001 | IMPLEMENTATION_REPORT | P1-S5-3A/B 实施报告 | `.project-execution/stages/2026-12-28_web-session-verification/implementation-reports/IMPLEMENTATION_REPORT_WEB_SESSION.md` | Implementer（Maintainer 兼任） | V1 | SUBMITTED |
| DEL-197 | 2026-12-28_web-session-verification | TASK-001 | TEST_REPORT | P1-S5-3A/B 测试报告 | `.project-execution/stages/2026-12-28_web-session-verification/test-reports/TEST_REPORT_WEB_SESSION.md` | Maintainer（验证执行） | V1 | SUBMITTED |
| DEL-198 | 2026-12-28_web-session-verification | TASK-001 | IMPLEMENTATION_REVIEW | P1-S5-3A/B 独立实施审查报告（第 1 轮，FAIL：I-01） | `.project-execution/stages/2026-12-28_web-session-verification/review-reports/IMPLEMENTATION_REVIEW_WEB_SESSION.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-199 | 2026-12-28_web-session-verification | TASK-001 | IMPLEMENTATION_REVIEW | P1-S5-3A/B 独立实施审查报告（第 2 轮，I-01 整改复审 CONDITIONAL PASS：0 阻断） | `.project-execution/stages/2026-12-28_web-session-verification/review-reports/IMPLEMENTATION_REVIEW_WEB_SESSION_ROUND2.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-200 | 2026-12-28_web-session-verification | TASK-001 | DECISION_RECORD | P1-S5-3A/B 用户验收通过决策记录 | `.project-execution/stages/2026-12-28_web-session-verification/decisions/DECISION_RECORD_WEB_SESSION_ACCEPTANCE.md` | Maintainer | V1 | ACCEPTED |
| DEL-201 | 2026-12-28_web-session-verification | TASK-001 | ACCEPTANCE | P1-S5-3A/B 验收记录 | `.project-execution/stages/2026-12-28_web-session-verification/acceptance/ACCEPTANCE_WEB_SESSION.md` | Maintainer（记录）/ User（验收） | V1 | ACCEPTED |
| DEL-202 | 2026-12-28_web-session-verification | TASK-001 | DECISION_RECORD | P1-S5-3A/B 基线冻结与 commit/push 授权决策记录 | `.project-execution/stages/2026-12-28_web-session-verification/decisions/DECISION_RECORD_WEB_SESSION_BASELINE_COMMIT.md` | Maintainer | V1 | ACCEPTED |
| DEL-203 | 2026-12-28_web-session-verification | TASK-001 | BASELINE | P1-S5-3A/B 基线记录（BASELINE-WEB-SESSION-V1） | `.project-execution/stages/2026-12-28_web-session-verification/baseline/BASELINE_WEB_SESSION_V1.md` | Maintainer | V1 | ACCEPTED |
