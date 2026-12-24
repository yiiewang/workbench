# STAGE10-1 Decision Record：基线冻结、整改方案起草与版本发布授权

> 文档类型：`DECISION_RECORD`
> 日期：2026-12-24
> Stage ID：`stage10-1`
> Task ID：`TASK-007`
> Deliverable ID：`DEL-028`（V1）

## DECISION RECORD：DEC-20261224-002（基线冻结授权）

- Decision ID：`DEC-20261224-002`
- Project / Stage：Workbench / `stage10-1`（基线冻结）
- Task ID：`TASK-007`
- Decision Type：基线冻结授权（L2-DOC）
- Question：是否授权创建基线记录（BASELINE）并冻结当前已验收版本？（选项：授权基线冻结 / 暂不授权基线）
- Available Options：
  1. 授权基线冻结：创建 `.project-execution/project-management/BASELINE.md` 与阶段 `baseline/` 产物，将当前已验收的 `DEL-001`～`DEL-027` 纳入基线并标记 `BASELINED`、更新 Manifest；不包含 Commit/Push/部署。
  2. 暂不授权基线：保持 `ACCEPTED` 状态，不创建基线记录/不冻结。
- Selected Option：授权基线冻结
- User Decision：用户选择“授权基线冻结”。
- Runtime Mode：`FLEXIBLE`
- Authorization Level(s) / Operations：`L2-DOC`（基线记录与 Manifest 状态/引用更新）
- Authorization Scope：基于已完成的用户验收（`DEC-20261224-001`，`DEL-026`/`DEL-027`），创建 `DEL-029` 阶段基线记录与 `DEL-030` 项目级 `BASELINE.md`，基线标识 `BASELINE-STAGE10-1-V1`，冻结 `DEL-001`～`DEL-027` 当前权威版本并在 Manifest 更新为 `BASELINED`；不覆盖/改写历史版本或已冻结内容。
- Explicitly Excluded Actions：修改业务代码/测试/配置/依赖/遗留文档/既有治理产物正文；Git Commit、Git Push、部署；已接受已知项的整改实施
- Valid Conditions / Revocation：基线冻结仅对当前已验收版本与哈希有效；后续任何代码/测试/文档变更须创建新版本、重新审查/验收并形成新基线记录，不自动沿用
- Decision Timestamp：2026-12-24（平台提供日期，具体时刻 `UNKNOWN`）
- Related Deliverables：DEL-026 V1、DEL-027 V1、DEL-028 V1、DEL-029 V1、DEL-030 V1、`.project-execution/project-management/DELIVERABLE_MANIFEST.md`
- Decision Status：`AUTHORIZATION_GRANTED`

## DECISION RECORD：DEC-20261224-003（整改方案与范围草案起草授权）

- Decision ID：`DEC-20261224-003`
- Project / Stage：Workbench / `stage10-1`（已接受已知项整改方案起草）
- Task ID：`TASK-007`
- Decision Type：方案评估文档写入授权（L2-DOC，不含实施）
- Question：“已接受已知项的整改”希望如何处理？（选项：暂不整改 / 先起草整改方案 / 自定义整改范围）
- Available Options：
  1. 暂不整改：不修改任何已接受已知偏差/发现项。
  2. 先起草整改方案：仅允许新增治理文档形成整改方案与范围草案（不改业务代码/测试/配置/既有产物原文），待用户确认具体项、文件范围、设计批准与授权层级后再实施。
  3. 自定义整改范围：用户指定要整改的具体项、文件与操作范围。
- Selected Option：先起草整改方案
- User Decision：用户选择“先起草整改方案”。
- Runtime Mode：`FLEXIBLE`
- Authorization Level(s) / Operations：`L1`（只读调查）、`L2-DOC`（仅新增 `DEL-031` 分析/方案草案与 Manifest 登记更新）
- Authorization Scope：起草 `DEL-031`（`STAGE10-1_ANALYSIS_REMEDIATION_PLAN_V1.md`，`DRAFT FOR USER DECISION`），覆盖 `DEL-010` §6 设计已披露偏差 11 项、`DEL-020` LOW-3/INFO-2、`DEL-025` LOW-1 及 INFO-1～INFO-5；给出建议处置、涉及文件/操作类别与层级、风险与设计批准需求、分批建议与排除项。
- Explicitly Excluded Actions：修改业务代码/测试/配置/依赖/遗留文档/既有治理产物原文；修改 `DEL-010` V3 或创建新版本设计；实施整改、运行测试/构建（仅方案起草阶段无需执行）；用户验收、基线冻结（另见 DEC-20261224-002）、Commit/Push/部署
- Valid Conditions / Revocation：仅草案评估；任何整改实施均须用户另行确认具体范围、设计批准（如适用）与任务授权
- Decision Timestamp：2026-12-24（平台提供日期，具体时刻 `UNKNOWN`）
- Related Deliverables：DEL-010 V3、DEL-013 V1、DEL-020 V1、DEL-025 V1、DEL-027 V1、DEL-028 V1、DEL-031 V1、`.project-execution/project-management/DELIVERABLE_MANIFEST.md`
- Decision Status：`AUTHORIZATION_GRANTED`

## DECISION RECORD：DEC-20261224-004（Git Commit 授权）

- Decision ID：`DEC-20261224-004`
- Project / Stage：Workbench / `stage10-1`（Git Commit）
- Task ID：`TASK-007`
- Decision Type：Git Commit 授权（L3）
- Question：是否授权 Git Commit？（选项：授权Commit全部改动 / 仅Commit指定范围 / 暂不授权Commit）
- Available Options：
  1. 授权Commit全部改动：含已修改跟踪文件、未跟踪实现/测试、4 份遗留阶段报告、`.project-execution/` 治理产物；提交信息英文；不包含 Push 或部署。
  2. 仅Commit指定范围：需用户指定路径范围。
  3. 暂不授权Commit。
- Selected Option：授权Commit全部改动
- User Decision：用户选择“授权Commit全部改动”。
- Runtime Mode：`FLEXIBLE`
- Authorization Level(s) / Operations：`L3`（Git Commit）
- Authorization Scope：将当前工作树全部改动纳入一次 Commit（含已修改跟踪文件、未跟踪实现/测试资产、`frontend/src/pet2d/docs/` 4 份遗留阶段报告、`.project-execution/` 全部治理产物）；提交信息使用英文；不推送。
- Explicitly Excluded Actions：Git Push、部署、修改提交范围外内容、amend 既有提交、跳过 hooks（`--no-verify`）、force/reset 等历史改写
- Valid Conditions / Revocation：仅限当前工作树内容；执行前若发现敏感文件（`.env`、密钥）则暂停并请示；Commit 完成后仍需按 `DEC-20261224-005` 单独执行 Push
- Decision Timestamp：2026-12-24（平台提供日期，具体时刻 `UNKNOWN`）
- Related Deliverables：当前工作树全部改动、`DEL-028` V1、`.project-execution/` 治理产物
- Decision Status：`AUTHORIZATION_GRANTED`

## DECISION RECORD：DEC-20261224-005（Git Push 授权）

- Decision ID：`DEC-20261224-005`
- Project / Stage：Workbench / `stage10-1`（Git Push）
- Task ID：`TASK-007`
- Decision Type：Git Push 授权（L3）
- Question：Git Push 与部署如何处理？（用户选择“授权Push和部署”，部署需补充目标）
- Available Options：仅授权Git Push / 均暂不授权 / 仅授权部署 / 授权Push和部署
- Selected Option：授权Push和部署
- User Decision：用户选择“授权Push和部署”。
- Runtime Mode：`FLEXIBLE`
- Authorization Level(s) / Operations：`L3`（Git Push）
- Authorization Scope：在已授权 Commit 成功后执行 `git push -u origin main`（当前分支 `main` 推送至 `origin/main`）。
- Explicitly Excluded Actions：force push、推送其他分支/标签、部署（另见 DEC-20261224-006）、修改远程历史
- Valid Conditions / Revocation：以本轮 Commit 成功为前提；推送失败时停止并报告，不切换策略/不改写历史
- Decision Timestamp：2026-12-24（平台提供日期，具体时刻 `UNKNOWN`）
- Related Deliverables：当前工作树 Commit、`origin/main`、`DEL-028` V1
- Decision Status：`AUTHORIZATION_GRANTED`

## DECISION RECORD：DEC-20261224-006（部署授权，待补充目标）

- Decision ID：`DEC-20261224-006`
- Project / Stage：Workbench / `stage10-1`（部署）
- Task ID：`TASK-007`
- Decision Type：部署授权（L3）
- Question：Git Push 与部署如何处理？（选项：仅授权Git Push / 均暂不授权 / 仅授权部署 / 授权Push和部署；部署需补充目标环境/主机/方式/命令）
- Available Options：仅授权Git Push / 均暂不授权 / 仅授权部署 / 授权Push和部署
- Selected Option：授权Push和部署
- User Decision：用户选择“授权Push和部署”；已知条件：部署需补充目标环境/主机/方式/命令。
- Runtime Mode：`FLEXIBLE`
- Authorization Level(s) / Operations：`L3`（部署，待目标参数确认后执行）
- Authorization Scope：用户选择授权部署；但目标环境、主机、方式/命令尚未提供（`UNKNOWN`），在用户补充并确认前不执行任何部署操作；不执行猜测性命令、不读取或输出部署凭据。
- Explicitly Excluded Actions：在目标环境/主机/方式/命令未明确前执行部署；修改仓库配置/凭据；扩大部署范围；未授权的远程命令/服务重启
- Valid Conditions / Revocation：须用户补充目标环境/主机/方式/命令（必要时含凭据引用方式）并经确认后，方可按该具体命令执行；未补充前保持待执行状态
- Decision Timestamp：2026-12-24（平台提供日期，具体时刻 `UNKNOWN`）
- Related Deliverables：`DEL-028` V1、待补充的部署目标说明
- Decision Status：`AUTHORIZATION_GRANTED`（条件：目标参数 `UNKNOWN`，未执行）

## 补充说明

- 本轮授权分别记录：基线冻结（L2-DOC）、整改方案起草（L2-DOC，仅草案）、Commit（L3）、Push（L3）、部署（L3，条件待补充）；互不自动覆盖。
- 基线冻结与整改方案起草不构成整改实施授权；任何整改实施仍需另行确认范围/设计批准/授权层级。
