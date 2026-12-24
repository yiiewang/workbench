# STAGE10-1 Decision Record：追溯设计 V2 修订与独立复审授权

> 文档类型：`DECISION_RECORD`
> 日期：2026-12-23
> Stage ID：`stage10-1`
> Task ID：`TASK-001`
> Deliverable ID：`DEL-009`（V1）
> 说明：用户输入“授权”存在范围歧义；Maintainer 通过原生结构化提问（AskUserQuestion）澄清后取得以下授权，未将模糊表述扩大解释。

## DECISION RECORD：DEC-20261223-005

- Decision ID：`DEC-20261223-005`
- Project / Stage：Workbench / `stage10-1`（追溯设计 V2 修订与复审）
- Task ID：`TASK-001`
- Decision Type：实施授权（追溯设计 V2 文档修订、Manifest 更新与独立复审范围）
- Question：你本次“授权”具体指哪项？（当前待决事项：授权修订追溯设计 V2 以闭合审查发现并复审，或决定现有未提交实现保留/整改/回退。）
- Available Options：
  1. 修订设计V2并复审：授权新建 DEL-003 追溯设计 V2（修正审查发现 F-01～F-13、更新 Manifest、保留 V1 并记录 Supersedes/Superseded By），并授权独立 Reviewer 复审并写入新审查报告 V2；不改业务代码/测试/配置/遗留文档，不 Commit/Push/部署。
  2. 仅修订设计V2：仅授权新建追溯设计 V2 并更新 Manifest，不启动独立复审。
  3. 仅处置现有实现：仅决定现有未提交实现的处置（保留 / 整改 / 回退）；选择后仍需明确具体处置与范围。
  4. 暂不授权：暂不授权上述任何操作，保持当前状态。
- Selected Option：修订设计V2并复审
- User Decision：用户选择“修订设计V2并复审”。
- Authorization Scope：
  - 新建追溯设计 V2：`.project-execution/stages/2026-12-23_pet-e2e-governance/design/STAGE10-1_DESIGN_PET_E2E_HARNESS_V2.md`（保留 V1，并在 Manifest 中登记 `Supersedes` / `Superseded By`）；
  - 更新 `.project-execution/project-management/DELIVERABLE_MANIFEST.md` 登记新产物、版本关系与状态；
  - 新建本次授权决策记录 `.project-execution/stages/2026-12-23_pet-e2e-governance/decisions/STAGE10-1_DECISION_RECORD_DESIGN_V2_AND_REREVIEW_V1.md`；
  - 启动独立 Reviewer 复审 `DEL-007` V2，并仅新建复审报告 `.project-execution/stages/2026-12-23_pet-e2e-governance/review-reports/STAGE10-1_DESIGN_REVIEW_PET_E2E_HARNESS_V2.md`。
- Explicitly Excluded Actions：修改业务代码/测试资产/配置/依赖、修改或迁移遗留 `docs/` 与 `frontend/src/pet2d/docs/`、修改 `DEL-001`/`DEL-002`/`DEL-003`/`DEL-004`/`DEL-005`/`DEL-006` 既有已提交内容（仅允许在 Manifest 中更新状态与版本关系引用）、删除/回滚/重置现有未提交实现、对现有实现作出保留/整改/回退决定、Git Commit、Git Push、部署
- Decision Timestamp：2026-12-23（平台提供日期，具体时刻 `UNKNOWN`）
- Related Deliverables：DEL-003 V1（被替代）、DEL-004 V1（被替代）、DEL-007 V2、DEL-008 V2、DEL-009 V1、`.project-execution/project-management/DELIVERABLE_MANIFEST.md`
- Decision Status：`AUTHORIZATION_GRANTED`

## 补充说明

- 本授权仅覆盖追溯治理文档的修订与独立复审，不授权修改任何业务代码、测试、配置或遗留文档，也不授权对现有未提交实现作出处置或验收。
- 事后设计复审结论不替代用户对现有实现保留/整改/回退的决定；后续整改或回退仍需另行明确范围与授权。
