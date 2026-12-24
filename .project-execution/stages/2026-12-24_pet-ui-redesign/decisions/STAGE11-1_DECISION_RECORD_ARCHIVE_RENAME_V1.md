# STAGE11-1 Decision Record：历史阶段目录命名迁移

## 首屏摘要（面向人）

- **一句话结论**：按新目录规范，将历史冻结阶段 `stage10-1` 的目录从 `.project-execution/stages/stage10/stage10-1/` 更名为 `.project-execution/stages/2026-12-23_pet-e2e-governance/`，Stage ID 与 Baseline ID 保持不变。
- **当前状态**：迁移已执行，路径引用、Manifest 哈希锚点、`STAGES.md` 与 `BASELINE.md` 已同步更新；未修改业务代码、测试或配置。
- **需要你做什么**：无需操作；如需提交治理文件再另行授权 Commit/Push。
- **关键要点**：
  1. 更名依据：目录名统一为 `YYYY-MM-DD_<topic-slug>`（`2026-12-23` 为阶段创建日期，主题为桌宠 E2E 治理）；
  2. `stage10-1` 的历史审查报告 `DEL-037`（Stage 11.1）与拆分决策 `DEL-038` 中的旧路径作为当时快照保留不改写；
  3. 阶段内文档仅做路径字符串替换，内容语义与版本不变；Manifest 中 32 项产物的路径/行数/字节/SHA-256 已重新核对一致；
  4. 基线 `BASELINE-STAGE10-1-V1` 仍有效，基线索引同步指向新目录。
- **未决问题 / 风险**：原始独立审查报告引用的旧路径属于历史证据，如需归档说明可后续追加指针；无其他阻塞。

## 决策元数据

- Decision ID：`DEC-20261224-010`
- 日期：2026-12-24（平台未提供具体时刻，按日期记录）
- Stage ID：`stage11-1` / Task ID：`TASK-003`
- 决策角色：User（授权）/ Maintainer（记录与执行）
- Decision Type：治理产物目录命名迁移（历史冻结阶段目录重命名 + 引用/哈希同步）
- 状态：`ACTIVE`（本迁移已完成）
- Deliverable ID：`DEL-039`（V1）

## 1. 背景与授权

用户询问 `.project-execution/stages/stage10/stage10-1/` 为何未按新规范命名；Maintainer 说明其为历史冻结阶段、改名需单独迁移任务授权；用户回复“授权”。

本迁移遵循 `references/output-directory-structure.md`、`references/artifact-lifecycle.md` 与 `references/artifact-naming.md` 中“迁移/重命名需作为独立授权任务，并同步更新 Manifest 与所有引用”的要求。

## 2. 迁移映射

| 项 | 迁移前 | 迁移后 |
|---|---|---|
| 阶段目录 | `.project-execution/stages/stage10/stage10-1/` | `.project-execution/stages/2026-12-23_pet-e2e-governance/` |
| Stage ID | `stage10-1` | `stage10-1`（不变） |
| Baseline ID | `BASELINE-STAGE10-1-V1` | `BASELINE-STAGE10-1-V1`（不变） |
| 本阶段 Manifest | `.project-execution/stages/stage10/stage10-1/MANIFEST.md` | `.project-execution/stages/2026-12-23_pet-e2e-governance/MANIFEST.md` |

## 3. 授权范围与执行内容（L2-DOC）

已执行：

- 移动阶段目录（含 31 个产物文档、Manifest 与目录结构）；删除空的父目录 `.project-execution/stages/stage10/`；
- 更新活跃治理文档中的路径引用：
  - `.project-execution/stages/2026-12-23_pet-e2e-governance/**` 内全部旧路径引用；
  - `.project-execution/project-management/BASELINE.md`、`STAGES.md`、`DELIVERABLE_MANIFEST.md` 指针；
- 重新计算并更新阶段 Manifest 中 32 项完整性证据（行数/字节/SHA-256）及基线记录（`DEL-029`）/项目基线索引（`DEL-030`）哈希锚点；
- 在 `STAGES.md` 去除“历史冻结路径，保留原名”说明并补充迁移记录索引。

明确保留不改写：

- `.project-execution/stages/2026-12-24_pet-ui-redesign/review-reports/STAGE11-1_DESIGN_REVIEW_PET_UI_REDESIGN_V1.md` 与 `decisions/STAGE11-1_DECISION_RECORD_MANIFEST_SPLIT_V1.md` 中出现的旧路径，系当时审查/决策快照，不修改以保持证据原始性；
- 业务代码、测试资产、配置、`CHANGELOG.md`、遗留 `docs/` 与 `frontend/src/pet2d/docs/`；
- 任何 Commit/Push/部署、验收或基线冻结状态。

## 4. 影响与验证

- `STAGES.md`、`BASELINE.md` 与阶段 Manifest 均指向新目录；阶段内文档旧路径引用已替换（除上述历史快照与历史源路径 `docs/stages/...` 外无残留）。
- 阶段 Manifest 32 项证据哈希复算一致；路径存在性校验通过。
- 新阶段 `stage11-1` 目录 `.project-execution/stages/2026-12-24_pet-ui-redesign/` 不受影响。

## 5. 证据

- 用户授权消息：“授权”（回应目录命名迁移说明）。
- 迁移后实际检查：目录存在、32 项 Manifest 证据哈希一致、`grep` 旧路径残留仅位于历史快照文档与 `docs/stages/...` 历史源路径。
- Manifest 登记：`.project-execution/stages/2026-12-24_pet-ui-redesign/MANIFEST.md`（`DEL-039`）。
