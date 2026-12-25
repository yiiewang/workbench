# STAGE12-1 Decision Record：桌宠收件箱反应阶段范围与设计阶段授权

## 首屏摘要（面向人）

- **一句话结论**：用户通过 `/project-execution` 启动本阶段，并在 Intake 后指示“继续”，授权创建本阶段治理产物与设计文档（L2-DOC）；本记录**不包含**任何实施、测试执行、Commit、Push 或部署授权。
- **当前状态**：已记录；阶段处于 `DESIGNING`（设计文档待独立审查）。
- **需要你做什么**：审阅设计文档并决定是否批准设计；批准后仍需单独授权实施。
- **关键要点**：
  1. 目标：桌宠业务输入统一收敛到记录体系（收件箱 / 审计 / 邮件记录），第一阶段只接 `inbox_messages`，由后端常驻反应器复用现有 Agent 工具环给出建议，前端沿用现有桌宠气泡呈现；
  2. 模式 `STRICT`、流程档位 `Full`（未收到覆盖选择，按 Skill 默认与风险判定执行）；
  3. 工作区既有未提交桌宠聊天改动保留、不修改、不纳入本阶段；
  4. 此前对话中写入的 4 个后端草稿文件已全部撤回，仓库无本阶段代码改动。
- **未决问题 / 风险**：设计是否批准、是否授权实施均待用户决定。

> 文档类型：`DECISION_RECORD`
> Deliverable ID：`DEL-047`
> Stage ID：`stage12-1` / Task ID：`TASK-001`
> Decision ID：`DEC-20261224-013`
> 日期：2026-12-24

## 决策来源

- 用户在对话中调用 `/project-execution`，并提交需求：桌宠业务输入应统一来自收件箱 / 审计 / 邮件记录体系，不应散落在各功能事件中；事件后处理尽可能复用现有模块与工具（LLM 思考、联网检索、工具联想），本质是 aichat / pet / pipeline 共用同一工具集合的不同表现形态。
- Maintainer 完成 Intake，推荐 `Full / STRICT`、新建阶段目录 `.project-execution/stages/2026-12-24_pet-inbox-reaction/`，并说明下一步需授权创建阶段目录与设计文档。
- 用户回复“继续”，据此记录为设计阶段（L2-DOC）授权。

## 决策内容

| 项 | 内容 |
|---|---|
| 阶段 | `stage12-1` 桌宠收件箱反应（Pet Inbox Reaction）第一阶段 |
| 目录 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/` |
| 运行模式 | `STRICT` |
| 流程档位 | `Full`（跨后端/前端、后台并发 worker、LLM 与工具调用、外部成本） |
| 本次授权操作类别 | `L2-DOC`：创建本阶段目录、`MANIFEST.md`、Decision Record、Discovery、Design、Test Plan，并更新 `project-management/STAGES.md` 索引 |
| 明确不包含 | 任何源码/测试/配置/CHANGELOG 修改（实施）、测试执行、Git Commit/Push、部署、基线冻结、验收结论 |
| 既有未提交改动 | 保留现状，不修改、不评审、不纳入本阶段；本阶段产物不得引用其为已完成交付 |

## 实施授权状态

- **设计批准**：待定（尚未提交设计审查与用户批准）。
- **实施授权**：未授予；需在设计审查后由用户明确批准设计并单独授权实施。
- **L3 操作**：均未授权（Commit/Push/部署/删除或改变测试意图/数据迁移等）。
