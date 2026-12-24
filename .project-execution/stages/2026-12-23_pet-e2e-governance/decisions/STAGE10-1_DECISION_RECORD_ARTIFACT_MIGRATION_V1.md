# STAGE10-1 Decision Record：治理产物迁移至标准目录

> 文档类型：`DECISION_RECORD`
> 日期：2026-12-23
> Stage ID：`stage10-1`
> Task ID：`TASK-003`
> Deliverable ID：`DEL-018`（V1）

## DECISION RECORD：DEC-20261223-010

- Decision ID：`DEC-20261223-010`
- Project / Stage：Workbench / `stage10-1`（治理产物目录迁移）
- Task ID：`TASK-003`
- Decision Type：治理产物迁移授权（L3）
- Question：是否按以下方案将治理产物迁移到 `.project-execution/`？（背景：本会话新建的 Deliverable Manifest 与 17 项产物位于 `docs/project-management/` 与 `docs/stages/`，不符合 `references/output-directory-structure.md` 定义的标准根目录 `.project-execution/`；选项：迁移并更新引用（推荐）/ 仅迁移并更新 Manifest / 仅盘点不迁移）
- Available Options：
  1. 迁移并更新引用（推荐）：移动 Manifest 至 `.project-execution/project-management/DELIVERABLE_MANIFEST.md`，17 项产物至 `.project-execution/stages/2026-12-23_pet-e2e-governance/` 对应子目录；同步更新文档内全部旧路径引用、Manifest 的 Relative Path 与 SHA-256 锚点，并新建迁移决策记录（登记入 Manifest）。不改业务代码/测试/遗留 docs，不 Commit/Push/部署。
  2. 仅迁移并更新 Manifest：移动文件并更新 Manifest 路径与哈希锚点，但不修改文档正文中的旧路径引用。
  3. 仅盘点不迁移：暂不移动任何文件，只生成迁移盘点清单与方案供后续任务使用。
- Selected Option：迁移并更新引用（推荐）
- User Decision：用户选择“迁移并更新引用（推荐）”。
- Authorization Scope：
  - 移动本会话新建的 18 个治理文件（Manifest 1 个 + `DEL-001`～`DEL-017` 共 17 项产物）至 `.project-execution/` 标准根目录，并移除原空目录；
  - 同步替换文档内指向旧位置的路径引用（`docs/project-management/` → `.project-execution/project-management/`、`docs/stages/` → `.project-execution/stages/`），仅修改路径引用，不改变其他语义内容；
  - 更新 Manifest 的 `Relative Path`、SHA-256 锚点、阶段计数与本迁移决策记录登记；
  - 新建本决策记录 `DEL-018` 并登记入 Manifest。
- Explicitly Excluded Actions：修改业务代码/测试/配置/`go.mod`/`go.sum`、修改或迁移遗留 `docs/` 与 `frontend/src/pet2d/docs/` 文档、修改既有治理产物中路径以外的语义内容、新增独立审查、用户验收、基线冻结、Git Commit、Git Push、部署
- Decision Timestamp：2026-12-23（平台提供日期，具体时刻 `UNKNOWN`）
- Related Deliverables：DEL-001～DEL-018、`.project-execution/project-management/DELIVERABLE_MANIFEST.md`
- Decision Status：`AUTHORIZATION_GRANTED`

## 迁移盘点清单

| 原路径 | 目标路径 | 产物类型 |
|---|---|---|
| `docs/project-management/DELIVERABLE_MANIFEST.md` | `.project-execution/project-management/DELIVERABLE_MANIFEST.md` | Manifest |
| `docs/stages/stage10/stage10-1/discovery/STAGE10-1_DISCOVERY_PET_E2E_HARNESS_V1.md` | `.project-execution/stages/2026-12-23_pet-e2e-governance/discovery/STAGE10-1_DISCOVERY_PET_E2E_HARNESS_V1.md` | `DISCOVERY` |
| `docs/stages/stage10/stage10-1/decisions/STAGE10-1_DECISION_RECORD_RETROSPECTIVE_SCOPE_V1.md` | `.project-execution/stages/2026-12-23_pet-e2e-governance/decisions/STAGE10-1_DECISION_RECORD_RETROSPECTIVE_SCOPE_V1.md` | `DECISION_RECORD` |
| `docs/stages/stage10/stage10-1/design/STAGE10-1_DESIGN_PET_E2E_HARNESS_V1.md` | `.project-execution/stages/2026-12-23_pet-e2e-governance/design/STAGE10-1_DESIGN_PET_E2E_HARNESS_V1.md` | `DESIGN` |
| `docs/stages/stage10/stage10-1/review-reports/STAGE10-1_DESIGN_REVIEW_PET_E2E_HARNESS_V1.md` | `.project-execution/stages/2026-12-23_pet-e2e-governance/review-reports/STAGE10-1_DESIGN_REVIEW_PET_E2E_HARNESS_V1.md` | `DESIGN_REVIEW` |
| `docs/stages/stage10/stage10-1/test-reports/STAGE10-1_TEST_REPORT_PET_E2E_HARNESS_V1.md` | `.project-execution/stages/2026-12-23_pet-e2e-governance/test-reports/STAGE10-1_TEST_REPORT_PET_E2E_HARNESS_V1.md` | `TEST_REPORT` |
| `docs/stages/stage10/stage10-1/decisions/STAGE10-1_DECISION_RECORD_REVIEW_AND_VERIFICATION_V1.md` | `.project-execution/stages/2026-12-23_pet-e2e-governance/decisions/STAGE10-1_DECISION_RECORD_REVIEW_AND_VERIFICATION_V1.md` | `DECISION_RECORD` |
| `docs/stages/stage10/stage10-1/design/STAGE10-1_DESIGN_PET_E2E_HARNESS_V2.md` | `.project-execution/stages/2026-12-23_pet-e2e-governance/design/STAGE10-1_DESIGN_PET_E2E_HARNESS_V2.md` | `DESIGN` |
| `docs/stages/stage10/stage10-1/review-reports/STAGE10-1_DESIGN_REVIEW_PET_E2E_HARNESS_V2.md` | `.project-execution/stages/2026-12-23_pet-e2e-governance/review-reports/STAGE10-1_DESIGN_REVIEW_PET_E2E_HARNESS_V2.md` | `DESIGN_REVIEW` |
| `docs/stages/stage10/stage10-1/decisions/STAGE10-1_DECISION_RECORD_DESIGN_V2_AND_REREVIEW_V1.md` | `.project-execution/stages/2026-12-23_pet-e2e-governance/decisions/STAGE10-1_DECISION_RECORD_DESIGN_V2_AND_REREVIEW_V1.md` | `DECISION_RECORD` |
| `docs/stages/stage10/stage10-1/design/STAGE10-1_DESIGN_PET_E2E_HARNESS_V3.md` | `.project-execution/stages/2026-12-23_pet-e2e-governance/design/STAGE10-1_DESIGN_PET_E2E_HARNESS_V3.md` | `DESIGN` |
| `docs/stages/stage10/stage10-1/review-reports/STAGE10-1_DESIGN_REVIEW_PET_E2E_HARNESS_V3.md` | `.project-execution/stages/2026-12-23_pet-e2e-governance/review-reports/STAGE10-1_DESIGN_REVIEW_PET_E2E_HARNESS_V3.md` | `DESIGN_REVIEW` |
| `docs/stages/stage10/stage10-1/decisions/STAGE10-1_DECISION_RECORD_DESIGN_V3_AND_DISPOSITION_V1.md` | `.project-execution/stages/2026-12-23_pet-e2e-governance/decisions/STAGE10-1_DECISION_RECORD_DESIGN_V3_AND_DISPOSITION_V1.md` | `DECISION_RECORD` |
| `docs/stages/stage10/stage10-1/review-reports/STAGE10-1_IMPLEMENTATION_REVIEW_PET_E2E_HARNESS_V1.md` | `.project-execution/stages/2026-12-23_pet-e2e-governance/review-reports/STAGE10-1_IMPLEMENTATION_REVIEW_PET_E2E_HARNESS_V1.md` | `IMPLEMENTATION_REVIEW` |
| `docs/stages/stage10/stage10-1/decisions/STAGE10-1_DECISION_RECORD_IMPLEMENTATION_REVIEW_V1.md` | `.project-execution/stages/2026-12-23_pet-e2e-governance/decisions/STAGE10-1_DECISION_RECORD_IMPLEMENTATION_REVIEW_V1.md` | `DECISION_RECORD` |
| `docs/stages/stage10/stage10-1/decisions/STAGE10-1_DECISION_RECORD_REMEDIATION_F01_V1.md` | `.project-execution/stages/2026-12-23_pet-e2e-governance/decisions/STAGE10-1_DECISION_RECORD_REMEDIATION_F01_V1.md` | `DECISION_RECORD` |
| `docs/stages/stage10/stage10-1/implementation-reports/STAGE10-1_IMPLEMENTATION_REPORT_F01_LISTEN_V1.md` | `.project-execution/stages/2026-12-23_pet-e2e-governance/implementation-reports/STAGE10-1_IMPLEMENTATION_REPORT_F01_LISTEN_V1.md` | `IMPLEMENTATION_REPORT` |
| `docs/stages/stage10/stage10-1/test-reports/STAGE10-1_TEST_REPORT_F01_LISTEN_V1.md` | `.project-execution/stages/2026-12-23_pet-e2e-governance/test-reports/STAGE10-1_TEST_REPORT_F01_LISTEN_V1.md` | `TEST_REPORT` |

## 补充说明

- 本次迁移对象全部为本会话新建且未跟踪的治理产物；遗留 `docs/`（指南与设计文档）与 `frontend/src/pet2d/docs/` 未迁移、未修改。
- 迁移同步更新了 16 份文档内的旧路径引用（共 184 处）以及 Manifest 的 `Relative Path` 与 SHA-256 锚点；路径引用更新属于迁移同步引用，不改变文档其他语义内容。已 `VERIFIED`、`ACCEPTED`、`ARCHIVED` 产物因路径引用更新产生新的 SHA-256，Manifest 完整性证据已同步更新。
- 本迁移由 Maintainer 在用户直接授权下执行，未另行进行独立审查；如需事后独立审查需另行授权。
- 迁移不授予对现有未提交业务实现的整改、用户验收、基线冻结、Commit、Push 或部署权限。
