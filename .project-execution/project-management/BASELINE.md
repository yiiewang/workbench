# BASELINE（项目级基线索引）

> 文档类型：`BASELINE`（项目级固定文档）
> 日期：2026-12-24
> Deliverable ID：`DEL-030`（V1）

## 当前正式基线

| 项 | 值 |
|---|---|
| Baseline ID | `BASELINE-STAGE10-1-V1` |
| Project / Stage | Workbench / `stage10-1` |
| 冻结时间 | 2026-12-24（平台提供日期，具体时刻 `UNKNOWN`） |
| 基线状态 | `FROZEN` |
| 阶段基线记录 | `.project-execution/stages/2026-12-23_pet-e2e-governance/baseline/STAGE10-1_BASELINE_DELIVERABLES_V1.md`（`DEL-029` V1） |
| 交付物清单 | `.project-execution/stages/2026-12-23_pet-e2e-governance/MANIFEST.md` |
| 阶段验收 Decision Record | `DEC-20261224-001`（`DEL-026`，验收通过/接受已知项） |
| 验收记录 | `DEL-027`（`.project-execution/stages/2026-12-23_pet-e2e-governance/acceptance/STAGE10-1_ACCEPTANCE_DELIVERABLES_V1.md`） |
| L2-DOC 授权依据 | `DEC-20261224-002`（`DEL-028`，授权基线冻结） |

## 纳入产物概览

- 当前基线纳入 `stage10-1` 的 23 项当前权威版本：`DEL-001`、`DEL-002`、`DEL-005`、`DEL-006`、`DEL-009`～`DEL-027`（版本与路径清单见 `DEL-029`；各产物哈希锚点见 Manifest）。
- 归档历史版本（不参与当前基线指针）：`DEL-003` V1、`DEL-004` V1、`DEL-007` V2、`DEL-008` V2。
- 已接受已知项（验收记录 `DEL-027`）：`DEL-010` V3 §6 设计已披露偏差 11 项、`DEL-020` LOW-3/INFO-2、`DEL-025` LOW-1 + 5 INFO；整改方案草案见 `DEL-031`（未实施、未授权）。

## 基线变更规则

1. 历史基线记录不得覆盖；新增基线以新 Baseline ID 追加（如 `BASELINE-STAGE10-1-V2`）并记录替代关系。
2. 已冻结产物不得原地改写或删除；变更须创建新版本、保留版本替代关系，重新审查/验收后形成新基线。
3. 基线冻结不构成 Git Commit、Git Push 或部署授权；后续发布操作按独立授权执行。
4. 阶段目录名称迁移（保留 Stage ID `stage10-1` 与 Baseline ID 不变）记录于 `.project-execution/stages/2026-12-24_pet-ui-redesign/decisions/STAGE11-1_DECISION_RECORD_ARCHIVE_RENAME_V1.md`（`DEC-20261224-010` / `DEL-039`）；基线快照的版本与哈希以迁移后文件为准。
