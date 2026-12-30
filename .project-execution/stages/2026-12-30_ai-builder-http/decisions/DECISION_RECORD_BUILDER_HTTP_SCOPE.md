# 决策记录：P3-2 后续三切片登记与 P3-2b HTTP 入口设计启动

## 首屏摘要（面向人）

- **一句话结论**：用户要求「给 AI Builder 加 HTTP 入口；做范围 B（工作流草案和反馈指标）」，并选择拆 3 个阶段、HTTP 开放「生成草案 + 发布」、工作流草案仅「只读工具 + llm」。据此登记 P3-2b/P3-2c/P3-2d，先编写 P3-2b 详细设计（`L2-DOC`）。
- **当前状态**：已记录（`DEC-20261230-001`）；P3-2b 设计 `DEL-281` 待独立设计审查；P3-2c/P3-2d 仅登记。
- **关键要点**：三切片按序推进，每个切片独立走设计→审查→批准→实施→验收；不改源码。

> 文档类型：`DECISION_RECORD`
> Deliverable ID：`DEL-280`
> Stage：`2026-12-30_ai-builder-http` / Task ID：`TASK-001`
> Decision ID：`DEC-20261230-001`
> 日期：2026-12-30

| 项 | 值 |
|---|---|
| 用户原文 | 「给 AI Builder 加 HTTP 入口；做范围 B（工作流草案和反馈指标）」；选项答复：拆 3 个阶段（推荐）/ 生成草案 + 发布（推荐）/ 只读工具 + llm 步骤（推荐） |
| 切片 | P3-2b HTTP 入口（`2026-12-30_ai-builder-http`）→ P3-2c 工作流草案（`2026-12-30_ai-builder-workflow`）→ P3-2d 反馈指标（`2026-12-30_ai-builder-feedback`） |
| P3-2c 约束（预记录） | AI 生成工作流仅允许只读工具与 `llm` 步骤，`allowWrite` 强制为空，拒绝写工具与 `api/*` |
| 运行模式 | `STRICT` |
| 本次授权 | `L2-DOC`：本阶段目录、两个登记阶段的 `MANIFEST.md`、`STAGES.md` |
| 不授权 | 源码/测试/执行命令、Commit/Push/部署 |
