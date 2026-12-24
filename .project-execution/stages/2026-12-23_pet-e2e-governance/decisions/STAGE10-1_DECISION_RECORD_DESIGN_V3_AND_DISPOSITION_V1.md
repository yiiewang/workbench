# STAGE10-1 Decision Record：追溯设计 V3 修订复审与现有实现处置策略

> 文档类型：`DECISION_RECORD`
> 日期：2026-12-23
> Stage ID：`stage10-1`
> Task ID：`TASK-001`
> Deliverable ID：`DEL-012`（V1）
> 说明：用户输入“授权”存在范围歧义；Maintainer 通过原生结构化提问（AskUserQuestion）澄清后取得以下授权与处置策略决定，未将模糊表述扩大解释。

## DECISION RECORD：DEC-20261223-006

- Decision ID：`DEC-20261223-006`
- Project / Stage：Workbench / `stage10-1`（追溯设计 V3 修订与独立复审）
- Task ID：`TASK-001`
- Decision Type：实施授权（追溯设计 V3 文档修订、Manifest 更新与独立复审范围）
- Question：你本次“授权”具体指哪项？（当前待决：是否授权创建追溯设计 V3 处理 N-02～N-05，或接受 V2 为基线。）
- Available Options：
  1. V3并复审：新建 DEL-007 追溯设计 V3（修正 N-02～N-05）、更新 Manifest（V2 归档），并启动独立 Reviewer 复审写入新审查报告 V3；不改业务代码/测试/配置/遗留文档，不 Commit/Push/部署。
  2. 仅创建V3：仅授权新建追溯设计 V3 并更新 Manifest，不启动独立复审。
  3. 接受V2基线：不创建 V3，将 V2 作为含已知 N-02～N-05 精度缺口的追溯基线并记录该决定；不构成实施授权或验收。
  4. 暂不授权：暂不创建 V3，保持当前状态。
- Selected Option：V3并复审
- User Decision：用户选择“V3并复审”。
- Authorization Scope：
  - 新建追溯设计 V3：`.project-execution/stages/2026-12-23_pet-e2e-governance/design/STAGE10-1_DESIGN_PET_E2E_HARNESS_V3.md`（保留 V1/V2，更新 Manifest 中 Supersedes/Superseded By 与归档状态）；
  - 更新 `.project-execution/project-management/DELIVERABLE_MANIFEST.md`（登记新产物、版本关系、状态、哈希锚点与阶段摘要）；
  - 新建本次决策记录 `.project-execution/stages/2026-12-23_pet-e2e-governance/decisions/STAGE10-1_DECISION_RECORD_DESIGN_V3_AND_DISPOSITION_V1.md`；
  - 启动独立 Reviewer 复审 `DEL-010` V3，并仅新建复审报告 `.project-execution/stages/2026-12-23_pet-e2e-governance/review-reports/STAGE10-1_DESIGN_REVIEW_PET_E2E_HARNESS_V3.md`。
- Explicitly Excluded Actions：修改业务代码/测试资产/配置/依赖、修改或迁移遗留 `docs/` 与 `frontend/src/pet2d/docs/`、修改历史已提交治理产物内容（仅允许 Manifest 状态/替代关系/哈希更新）、删除/回滚/重置现有未提交实现、Git Commit、Git Push、部署、启动独立实施审查或用户验收（均需另行授权/决定）
- Decision Timestamp：2026-12-23（平台提供日期，具体时刻 `UNKNOWN`）
- Related Deliverables：DEL-007 V2（被替代）、DEL-008 V2（被替代）、DEL-010 V3、DEL-011 V3、DEL-012 V1、`.project-execution/project-management/DELIVERABLE_MANIFEST.md`
- Decision Status：`AUTHORIZATION_GRANTED`

## DECISION RECORD：DEC-20261223-007

- Decision ID：`DEC-20261223-007`
- Project / Stage：Workbench / `stage10-1`（现有未提交实现处置策略）
- Task ID：`TASK-001`
- Decision Type：其他（现有未提交实现的处置策略选择；非实施/审查授权）
- Question：对现有未提交实现（Stage 10.1A-2 / 10.1B 改动）采取哪种处置策略？（仅记录处置策略，不自动授予代码修改、回退、Commit/Push 或部署权限。）
- Available Options：
  1. 保留并继续审查：保留现有未提交实现现状，后续进入独立实施审查（该审查及报告写入需另行授权）。
  2. 有条件保留先整改：保留实现并按列明问题整改；具体整改文件范围、代码修改与测试授权需另行明确；当前不授权修改代码。
  3. 回退现有实现：回退现有未提交改动至 HEAD；属破坏性操作，需另行明确回退范围与授权后执行；当前不执行。
  4. 暂不决定：暂不决定现有未提交实现的处置。
- Selected Option：保留并继续审查
- User Decision：用户选择“保留并继续审查”。
- Authorization Scope：无（仅处置策略选择；允许后续在用户另行授权后进入独立实施审查）
- Explicitly Excluded Actions：修改/删除/回滚现有未提交实现、修改业务代码/测试/配置/遗留文档、执行独立实施审查或写入审查报告（需另行授权）、用户验收、Git Commit、Git Push、部署
- Decision Timestamp：2026-12-23（平台提供日期，具体时刻 `UNKNOWN`）
- Related Deliverables：DEL-001 V1、DEL-005 V1、DEL-010 V3、`.project-execution/project-management/DELIVERABLE_MANIFEST.md`
- Decision Status：`DECISION_RECORDED`

## 补充说明

- DEC-006 仅为文档修订与设计复审授权；DEC-007 仅为处置策略选择；二者均不构成对现有未提交实现的设计批准、实施接受或用户验收。
- 独立实施审查、用户验收、基线冻结、Commit/Push/部署均尚未授权；整改或回退仍需另行明确范围与授权。
- 本次设计复审通过（含 PASS/CONDITIONAL PASS）不改变原实施行为未经事前授权的历史事实。
