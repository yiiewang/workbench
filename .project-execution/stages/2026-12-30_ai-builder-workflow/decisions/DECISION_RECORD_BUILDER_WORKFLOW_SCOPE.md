# 决策记录：P3-2c AI Builder 工作流草案详细设计启动

## 首屏摘要（面向人）

- **一句话结论**：用户「启动 P3-2c」，据此编写 P3-2c 详细设计（`L2-DOC`）；沿用 `DEC-20261230-001` 预记录的约束：AI 生成工作流仅允许只读工具与 `llm` 步骤、`allowWrite` 强制为空、拒绝写工具与 `api/*`。
- **当前状态**：已记录（`DEC-20261230-005`）；设计 `DEL-294` 待独立设计审查。
- **关键要点**：依赖 `BASELINE-AI-BUILDER-HTTP-V1`（提交 `24ad005`）；不改源码。

> 文档类型：`DECISION_RECORD`
> Deliverable ID：`DEL-293`
> Stage：`2026-12-30_ai-builder-workflow` / Task ID：`TASK-001`
> Decision ID：`DEC-20261230-005`
> 日期：2026-12-30

| 项 | 值 |
|---|---|
| 用户原文 | 「启动 P3-2c」 |
| 约束来源 | `DEC-20261230-001`（用户选「只读工具 + llm 步骤（推荐）」） |
| 运行模式 | `STRICT` |
| 本次授权 | `L2-DOC`：本阶段目录、`STAGES.md` |
| 不授权 | 源码/测试/执行命令、Commit/Push/部署 |
