# P3-2b AI Builder HTTP 入口阶段清单

## 首屏摘要（面向人）

- **一句话结论**：把 P3-2 `BuildBusinessDraft` 与 P3-1 `Publish` 暴露为两个鉴权 HTTP 接口（生成草案 / 显式发布），带用户级限流、显式超时与固定错误映射。
- **当前状态**：`BASELINED`（`BASELINE-AI-BUILDER-HTTP-V1`）；设计 V1.2 经 3 轮审查 `DEL-284` PASS 并获批准；实施审查 `DEL-288` PASS（0 阻断）；用户验收通过（`DEC-20261230-003`）；commit/push 未授权。
- **关键要点**：无迁移、无前端、无依赖；不改 `internal/builder`/`internal/business`；同提交更新 `TestBuilderWiringAndNoRoutes`。
- **需要你做什么**：分别授权 commit、push（无迁移，部署可选）。

> 文档类型：`STAGE_MANIFEST`
> Stage：`2026-12-30_ai-builder-http`
> 日期：2026-12-30
> Manifest Version：V7

## 交付物清单

| Deliverable ID | Stage | Task ID | Artifact Type | Artifact Name | Relative Path | Owner Role | Version | Status |
|---|---|---|---|---|---|---|---|---|
| DEL-280 | 2026-12-30_ai-builder-http | TASK-001 | DECISION_RECORD | P3-2 后续三切片登记与 P3-2b 设计启动决策记录 | `.project-execution/stages/2026-12-30_ai-builder-http/decisions/DECISION_RECORD_BUILDER_HTTP_SCOPE.md` | Maintainer | V1 | ACCEPTED |
| DEL-281 | 2026-12-30_ai-builder-http | TASK-001 | DESIGN | P3-2b AI Builder HTTP 入口详细设计（按 DEL-282/DEL-283 修订） | `.project-execution/stages/2026-12-30_ai-builder-http/design/DESIGN_AI_BUILDER_HTTP.md` | Designer（Maintainer 兼任） | V1.2 | ACCEPTED |
| DEL-282 | 2026-12-30_ai-builder-http | TASK-001 | DESIGN_REVIEW | P3-2b 详细设计独立审查报告（第 1 轮，FAIL：B-01/B-02） | `.project-execution/stages/2026-12-30_ai-builder-http/review-reports/DESIGN_REVIEW_AI_BUILDER_HTTP.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-284 | 2026-12-30_ai-builder-http | TASK-001 | DESIGN_REVIEW | P3-2b 详细设计独立审查报告（第 3 轮，PASS：0 阻断，N-01~N-12） | `.project-execution/stages/2026-12-30_ai-builder-http/review-reports/DESIGN_REVIEW_AI_BUILDER_HTTP_ROUND3.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-283 | 2026-12-30_ai-builder-http | TASK-001 | DESIGN_REVIEW | P3-2b 详细设计独立审查报告（第 2 轮，FAIL：B-01 错误码撞码） | `.project-execution/stages/2026-12-30_ai-builder-http/review-reports/DESIGN_REVIEW_AI_BUILDER_HTTP_ROUND2.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-285 | 2026-12-30_ai-builder-http | TASK-001 | DECISION_RECORD | P3-2b 设计批准与实施/测试授权决策记录 | `.project-execution/stages/2026-12-30_ai-builder-http/decisions/DECISION_RECORD_BUILDER_HTTP_IMPL_AUTH.md` | Maintainer | V1 | ACCEPTED |
| DEL-286 | 2026-12-30_ai-builder-http | TASK-001 | IMPLEMENTATION_REPORT | P3-2b 实施报告 | `.project-execution/stages/2026-12-30_ai-builder-http/implementation-reports/IMPLEMENTATION_REPORT_AI_BUILDER_HTTP.md` | Implementer（Maintainer 兼任） | V1 | SUBMITTED |
| DEL-287 | 2026-12-30_ai-builder-http | TASK-001 | TEST_REPORT | P3-2b 测试报告（10.1 模板） | `.project-execution/stages/2026-12-30_ai-builder-http/test-reports/TEST_REPORT_AI_BUILDER_HTTP.md` | Maintainer（验证执行） | V1 | SUBMITTED |
| DEL-288 | 2026-12-30_ai-builder-http | TASK-001 | IMPLEMENTATION_REVIEW | P3-2b 独立实施审查报告（第 1 轮，PASS：0 阻断，N-01~N-07） | `.project-execution/stages/2026-12-30_ai-builder-http/review-reports/IMPLEMENTATION_REVIEW_AI_BUILDER_HTTP.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-289 | 2026-12-30_ai-builder-http | TASK-001 | DECISION_RECORD | P3-2b 用户验收与基线冻结决策记录 | `.project-execution/stages/2026-12-30_ai-builder-http/decisions/DECISION_RECORD_BUILDER_HTTP_ACCEPTANCE.md` | Maintainer | V1 | ACCEPTED |
| DEL-290 | 2026-12-30_ai-builder-http | TASK-001 | ACCEPTANCE | P3-2b 验收记录 | `.project-execution/stages/2026-12-30_ai-builder-http/acceptance/ACCEPTANCE_AI_BUILDER_HTTP.md` | Maintainer（记录）/ User（验收） | V1 | ACCEPTED |
| DEL-291 | 2026-12-30_ai-builder-http | TASK-001 | BASELINE | P3-2b 基线记录（BASELINE-AI-BUILDER-HTTP-V1） | `.project-execution/stages/2026-12-30_ai-builder-http/baseline/BASELINE_AI_BUILDER_HTTP_V1.md` | Maintainer | V1 | ACCEPTED |

执行报告：`.project-execution/reports/2026-12-30_p3-2b-ai-builder-http.md`。
