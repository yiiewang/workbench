# P2-1 工作流版本化底座阶段清单

## 首屏摘要（面向人）

- **一句话结论**：新增 `workflow_definitions` / `workflow_versions` / `domain_events` 三张表与 `internal/workflow` 服务，打通 draft→validate→simulate→publish→rollback 生命周期；`jobs.target_json` 兼容旧内联定义并支持引用已发布版本。
- **当前状态**：`DESIGNING`；第 1 轮独立设计审查 `DEL-212` FAIL（B-01~B-05）→ V2 → 第 2 轮 `DEL-213` FAIL（B-01 残留、B-03 残留、B-05）→ V3 → 第 3 轮 `DEL-214` **CONDITIONAL PASS（0 阻断）**，N-12~N-16 已勘误；待用户授权实施与测试；未改源码。
- **关键要点**：迁移 `000034`/`000035` + E2E schema 摘要重算至 35；发布版本不可变，回滚只切 `current_version_id` 并追加 `domain_events`；P2-1 不新增 HTTP/前端；行为等价。
- **需要你做什么**：如需部署（schema 33→35）或启动 P2-2/P2-3 请告知。

> 文档类型：`STAGE_MANIFEST`
> Stage：`2026-12-29_workflow-versioning`
> 日期：2026-12-29
> Manifest Version：V1

## 交付物清单

| Deliverable ID | Stage | Task ID | Artifact Type | Artifact Name | Relative Path | Owner Role | Version | Status |
|---|---|---|---|---|---|---|---|---|
| DEL-210 | 2026-12-29_workflow-versioning | TASK-001 | DECISION_RECORD | P2-1 详细设计启动决策记录 | `.project-execution/stages/2026-12-29_workflow-versioning/decisions/DECISION_RECORD_WORKFLOW_VERSIONING_DESIGN_SCOPE.md` | Maintainer | V1 | ACCEPTED |
| DEL-211 | 2026-12-29_workflow-versioning | TASK-001 | DESIGN | P2-1 工作流版本化底座详细设计（按 DEL-212/DEL-213 修订） | `.project-execution/stages/2026-12-29_workflow-versioning/design/DESIGN_WORKFLOW_VERSIONING.md` | Designer（Maintainer 兼任） | V3 | SUBMITTED |
| DEL-212 | 2026-12-29_workflow-versioning | TASK-001 | DESIGN_REVIEW | P2-1 详细设计独立审查报告（第 1 轮，FAIL：B-01~B-05） | `.project-execution/stages/2026-12-29_workflow-versioning/review-reports/DESIGN_REVIEW_WORKFLOW_VERSIONING.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-213 | 2026-12-29_workflow-versioning | TASK-001 | DESIGN_REVIEW | P2-1 详细设计独立审查报告（第 2 轮，V2 复审 FAIL：B-01/B-03 残留 + B-05） | `.project-execution/stages/2026-12-29_workflow-versioning/review-reports/DESIGN_REVIEW_WORKFLOW_VERSIONING_ROUND2.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-214 | 2026-12-29_workflow-versioning | TASK-001 | DESIGN_REVIEW | P2-1 详细设计独立审查报告（第 3 轮，V3 复审 CONDITIONAL PASS：0 阻断） | `.project-execution/stages/2026-12-29_workflow-versioning/review-reports/DESIGN_REVIEW_WORKFLOW_VERSIONING_ROUND3.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-215 | 2026-12-29_workflow-versioning | TASK-001 | DECISION_RECORD | P2-1 实施与测试授权决策记录 | `.project-execution/stages/2026-12-29_workflow-versioning/decisions/DECISION_RECORD_WORKFLOW_VERSIONING_IMPL_AUTH.md` | Maintainer | V1 | ACCEPTED |
| DEL-216 | 2026-12-29_workflow-versioning | TASK-001 | IMPLEMENTATION_REPORT | P2-1 实施报告 | `.project-execution/stages/2026-12-29_workflow-versioning/implementation-reports/IMPLEMENTATION_REPORT_WORKFLOW_VERSIONING.md` | Implementer（Maintainer 兼任） | V1 | SUBMITTED |
| DEL-217 | 2026-12-29_workflow-versioning | TASK-001 | TEST_REPORT | P2-1 测试报告（10.1 模板） | `.project-execution/stages/2026-12-29_workflow-versioning/test-reports/TEST_REPORT_WORKFLOW_VERSIONING.md` | Maintainer（验证执行） | V1 | SUBMITTED |
| DEL-218 | 2026-12-29_workflow-versioning | TASK-001 | IMPLEMENTATION_REVIEW | P2-1 独立实施审查报告（第 1 轮，FAIL：I-01） | `.project-execution/stages/2026-12-29_workflow-versioning/review-reports/IMPLEMENTATION_REVIEW_WORKFLOW_VERSIONING.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-219 | 2026-12-29_workflow-versioning | TASK-001 | IMPLEMENTATION_REVIEW | P2-1 独立实施审查报告（第 2 轮，I-01 整改复审 PASS：0 阻断） | `.project-execution/stages/2026-12-29_workflow-versioning/review-reports/IMPLEMENTATION_REVIEW_WORKFLOW_VERSIONING_ROUND2.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-220 | 2026-12-29_workflow-versioning | TASK-001 | DECISION_RECORD | P2-1 用户验收通过决策记录 | `.project-execution/stages/2026-12-29_workflow-versioning/decisions/DECISION_RECORD_WORKFLOW_VERSIONING_ACCEPTANCE.md` | Maintainer | V1 | ACCEPTED |
| DEL-221 | 2026-12-29_workflow-versioning | TASK-001 | ACCEPTANCE | P2-1 验收记录 | `.project-execution/stages/2026-12-29_workflow-versioning/acceptance/ACCEPTANCE_WORKFLOW_VERSIONING.md` | Maintainer（记录）/ User（验收） | V1 | ACCEPTED |
| DEL-222 | 2026-12-29_workflow-versioning | TASK-001 | DECISION_RECORD | P2-1 基线冻结与 commit/push 授权决策记录 | `.project-execution/stages/2026-12-29_workflow-versioning/decisions/DECISION_RECORD_WORKFLOW_VERSIONING_BASELINE_COMMIT.md` | Maintainer | V1 | ACCEPTED |
| DEL-223 | 2026-12-29_workflow-versioning | TASK-001 | BASELINE | P2-1 基线记录（BASELINE-WORKFLOW-VERSIONING-V1） | `.project-execution/stages/2026-12-29_workflow-versioning/baseline/BASELINE_WORKFLOW_VERSIONING_V1.md` | Maintainer | V1 | ACCEPTED |
