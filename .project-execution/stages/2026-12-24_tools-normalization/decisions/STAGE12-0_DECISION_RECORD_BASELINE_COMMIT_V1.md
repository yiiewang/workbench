# STAGE12-0 Decision Record：12-0a 基线冻结与提交授权

## 首屏摘要（面向人）

- **一句话结论**：用户授权对已验收通过的 12-0a（tools 纯规范化）阶段产物执行**基线冻结**（`L2-DOC`）与 **Git Commit**（`L3`，仅提交本阶段相关变更）；**不包含** Git Push、部署或 12-0b 实施。
- **当前状态**：已记录；将创建基线记录 `DEL-065`（`BASELINE-STAGE12-0A-V1`）并提交本阶段变更。
- **需要你做什么**：如需 Push/部署请另行单独授权；当前无需操作。
- **关键要点**：
  1. 基线范围仅限 12-0a 已验收产物（`DEL-052`~`DEL-063`）与 12-0a 源码/测试/基线夹具/CHANGELOG；
  2. 12-0b（复合嵌套保护，设计 FAIL B-01）不纳入基线、不实施；
  3. 工作区既有未提交的前端桌宠改动与 `stage12-1` 文档不纳入本次提交；Commit 仅包含本阶段相关文件。
- **未决问题 / 风险**：12-0b 仍待修订/复审；Push/部署未授权。

> 文档类型：`DECISION_RECORD`
> Deliverable ID：`DEL-064`
> Stage ID：`stage12-0` / Task ID：`TASK-001`
> Decision ID：`DEC-20261224-019`
> 日期：2026-12-24

## 决策来源

- 用户指令：“授权基线冻结/提交”。
- 前置事实：`DEL-062` 用户验收通过 12-0a；`DEL-061` 实施审查 PASS；`DEL-058` 已授权 12-0a 实施/测试。

## 决策内容

| 项 | 内容 |
|---|---|
| 授权操作 | `L2-DOC` 基线冻结（创建 `DEL-065`、更新 Manifest/BASELINE/STAGES）；`L3` Git Commit（仅本阶段相关文件，英文 commit message） |
| 基线 ID | `BASELINE-STAGE12-0A-V1`（部分基线：仅 12-0a；12-0b 不在范围） |
| 提交范围 | `internal/server/` 12-0a 相关源码/测试/`testdata` 基线夹具、`CHANGELOG.md`、`.project-execution/stages/2026-12-24_tools-normalization/`、`.project-execution/project-management/{STAGES,BASELINE}.md` |
| 明确不包含 | Git Push、部署、12-0b 实施/基线、`stage12-1` 实施、既有未提交前端改动与 `stage12-1` 文档提交、验收撤回 |
| 提交约束 | Commit message 使用英文；不 amend、不绕过 hooks；不提交上述范围外文件 |

## 授权状态

- 12-0a 基线冻结与提交：**已授权**（本次执行）。
- Push / 部署：**未授权**。
- 12-0b：**未授权**（设计 FAIL，未实施）。
