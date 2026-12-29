# P2-3 运行期插件机制（仅登记）

## 首屏摘要（面向人）

- **一句话结论**：P2 第三切片，依赖 P1 Capability Registry 与权限模型；当前仅登记，详细设计未启动、未改源码。
- **当前状态**：`DESIGNING`；第 1 轮独立设计审查 `DEL-242` FAIL（B-01~B-03）→ V2 → 第 2 轮 `DEL-243` **CONDITIONAL PASS（0 阻断）**；用户授权实施与测试（`DEL-244`），实施审查第 1/2 轮 `DEL-247`/`DEL-248` FAIL（I-01 代码与回归证据）→ 第 3 轮 `DEL-249` **PASS（0 阻断）**；用户验收通过（`DEL-250`/`DEL-251`）；已按 `DEC-20261229-015` 冻结 `BASELINE-RUNTIME-PLUGINS-V1` 并 commit/push（`DEL-252`/`DEL-253`）；本阶段未部署。
- **关键要点**：`plugins` 表 + 权限清单 + 工具/Provider/订阅/步骤贡献 + 故障插件不阻塞启动 + 逆序卸载清理；插件不得直接持有 DB 连接或绕过 Capability/Runtime 权限审批。
- **需要你做什么**：如需部署（schema→37）或进入 P3 请告知。

> 文档类型：`STAGE_MANIFEST`
> Stage：`2026-12-29_runtime-plugins`
> Manifest Version：V2

## 交付物清单

| Deliverable ID | Stage | Task ID | Artifact Type | Artifact Name | Relative Path | Owner Role | Version | Status |
|---|---|---|---|---|---|---|---|---|
| DEL-240 | 2026-12-29_runtime-plugins | TASK-001 | DECISION_RECORD | P2-3 详细设计启动决策记录 | `.project-execution/stages/2026-12-29_runtime-plugins/decisions/DECISION_RECORD_PLUGINS_DESIGN_SCOPE.md` | Maintainer | V1 | ACCEPTED |
| DEL-241 | 2026-12-29_runtime-plugins | TASK-001 | DESIGN | P2-3 运行期插件机制详细设计（按 DEL-242 修订） | `.project-execution/stages/2026-12-29_runtime-plugins/design/DESIGN_RUNTIME_PLUGINS.md` | Designer（Maintainer 兼任） | V2 | SUBMITTED |
| DEL-242 | 2026-12-29_runtime-plugins | TASK-001 | DESIGN_REVIEW | P2-3 详细设计独立审查报告（第 1 轮，FAIL：B-01~B-03） | `.project-execution/stages/2026-12-29_runtime-plugins/review-reports/DESIGN_REVIEW_RUNTIME_PLUGINS.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-243 | 2026-12-29_runtime-plugins | TASK-001 | DESIGN_REVIEW | P2-3 详细设计独立审查报告（第 2 轮，V2 复审 CONDITIONAL PASS：0 阻断） | `.project-execution/stages/2026-12-29_runtime-plugins/review-reports/DESIGN_REVIEW_RUNTIME_PLUGINS_ROUND2.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-244 | 2026-12-29_runtime-plugins | TASK-001 | DECISION_RECORD | P2-3 实施与测试授权决策记录 | `.project-execution/stages/2026-12-29_runtime-plugins/decisions/DECISION_RECORD_PLUGINS_IMPL_AUTH.md` | Maintainer | V1 | ACCEPTED |
| DEL-245 | 2026-12-29_runtime-plugins | TASK-001 | IMPLEMENTATION_REPORT | P2-3 实施报告 | `.project-execution/stages/2026-12-29_runtime-plugins/implementation-reports/IMPLEMENTATION_REPORT_RUNTIME_PLUGINS.md` | Implementer（Maintainer 兼任） | V1 | SUBMITTED |
| DEL-246 | 2026-12-29_runtime-plugins | TASK-001 | TEST_REPORT | P2-3 测试报告（10.1 模板） | `.project-execution/stages/2026-12-29_runtime-plugins/test-reports/TEST_REPORT_RUNTIME_PLUGINS.md` | Maintainer（验证执行） | V1 | SUBMITTED |
| DEL-247 | 2026-12-29_runtime-plugins | TASK-001 | IMPLEMENTATION_REVIEW | P2-3 独立实施审查报告（第 1 轮，FAIL：I-01） | `.project-execution/stages/2026-12-29_runtime-plugins/review-reports/IMPLEMENTATION_REVIEW_RUNTIME_PLUGINS.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-248 | 2026-12-29_runtime-plugins | TASK-001 | IMPLEMENTATION_REVIEW | P2-3 独立实施审查报告（第 2 轮，FAIL：I-01 回归证据不足） | `.project-execution/stages/2026-12-29_runtime-plugins/review-reports/IMPLEMENTATION_REVIEW_RUNTIME_PLUGINS_ROUND2.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-249 | 2026-12-29_runtime-plugins | TASK-001 | IMPLEMENTATION_REVIEW | P2-3 独立实施审查报告（第 3 轮，I-01 回归证据复审 PASS：0 阻断） | `.project-execution/stages/2026-12-29_runtime-plugins/review-reports/IMPLEMENTATION_REVIEW_RUNTIME_PLUGINS_ROUND3.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-250 | 2026-12-29_runtime-plugins | TASK-001 | DECISION_RECORD | P2-3 用户验收通过决策记录 | `.project-execution/stages/2026-12-29_runtime-plugins/decisions/DECISION_RECORD_PLUGINS_ACCEPTANCE.md` | Maintainer | V1 | ACCEPTED |
| DEL-251 | 2026-12-29_runtime-plugins | TASK-001 | ACCEPTANCE | P2-3 验收记录 | `.project-execution/stages/2026-12-29_runtime-plugins/acceptance/ACCEPTANCE_RUNTIME_PLUGINS.md` | Maintainer（记录）/ User（验收） | V1 | ACCEPTED |
| DEL-252 | 2026-12-29_runtime-plugins | TASK-001 | DECISION_RECORD | P2-3 基线冻结与 commit/push 授权决策记录 | `.project-execution/stages/2026-12-29_runtime-plugins/decisions/DECISION_RECORD_PLUGINS_BASELINE_COMMIT.md` | Maintainer | V1 | ACCEPTED |
| DEL-253 | 2026-12-29_runtime-plugins | TASK-001 | BASELINE | P2-3 基线记录（BASELINE-RUNTIME-PLUGINS-V1） | `.project-execution/stages/2026-12-29_runtime-plugins/baseline/BASELINE_RUNTIME_PLUGINS_V1.md` | Maintainer | V1 | ACCEPTED |
