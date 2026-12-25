# STAGE12-0 Decision Record：V2 基线更新与 12-0b 提交授权

## 首屏摘要（面向人）

- **一句话结论**：用户授权将 `stage12-0` 基线更新为覆盖完整 12-0a + 12-0b 的 `BASELINE-STAGE12-0-V2`（替代 / 追加于 `BASELINE-STAGE12-0A-V1`），并授权提交 12-0b 相关变更；**不包含** Push、部署或 `stage12-1` 实施。
- **当前状态**：已记录；将创建基线记录 `DEL-075`、更新 Manifest/BASELINE/STAGES 并提交 12-0b 范围文件。
- **需要你做什么**：如需 Push/部署请另行单独授权。
- **关键要点**：
  1. V2 基线覆盖 `DEL-052`~`DEL-073` 当前权威版本 + 12-0a/12-0b 代码、测试、基线夹具与 CHANGELOG 快照；
  2. `BASELINE-STAGE12-0A-V1` 保留为历史基线，由 V2 替代/覆盖；
  3. Commit 仅包含 12-0b 相关源码/测试/CHANGELOG 与 `.project-execution` 治理文档；既有前端改动与 `stage12-1` 文档不纳入。
- **未决问题 / 风险**：8 项 IR12-0B 非阻断观察已接受为已知项；Push/部署未授权。

> 文档类型：`DECISION_RECORD`
> Deliverable ID：`DEL-074`
> Stage ID：`stage12-0` / Task ID：`TASK-001`、`TASK-002`
> Decision ID：`DEC-20261224-022`
> 日期：2026-12-24

## 决策来源

- 用户指令：“授权更新基线&commit”。
- 前置事实：12-0a 已基线 `BASELINE-STAGE12-0A-V1`（commit `0d12f06`）；12-0b 实施审查 PASS（`DEL-071`）且用户验收通过（`DEL-072` / `DEC-20261224-021`）。

## 决策内容

| 项 | 内容 |
|---|---|
| 授权操作 | `L2-DOC` 新增/更新基线记录与索引；`L3` Git Commit（12-0b 范围文件，英文 commit message） |
| 新 Baseline ID | `BASELINE-STAGE12-0-V2`（覆盖完整 `stage12-0`；保留并替代 `BASELINE-STAGE12-0A-V1` 为历史） |
| 提交范围 | `internal/server/` 12-0b 相关源码/测试、`CHANGELOG.md`、`.project-execution/stages/2026-12-24_tools-normalization/`、`.project-execution/project-management/{STAGES,BASELINE}.md` |
| 明确不包含 | Git Push、部署、`stage12-1` 实施、既有未提交前端改动与 `stage12-1` 文档提交、验收撤回 |
| 提交约束 | Commit message 英文；不 amend、不绕过 hooks；不提交范围外文件 |

## 授权状态

- 基线更新与 Commit：**已授权**（本次执行）。
- Push / 部署：**未授权**。
