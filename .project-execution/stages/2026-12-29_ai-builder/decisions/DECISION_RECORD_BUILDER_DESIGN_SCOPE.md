# 决策记录：P3-2 AI Builder 详细设计启动（范围 A）

## 首屏摘要（面向人）

- **一句话结论**：用户「启动 P3-2」并选择「按推荐」（范围 A：仅自然语言→声明式业务定义草案），据此编写 P3-2 详细设计（`L2-DOC`），不改源码/测试/配置/迁移。
- **当前状态**：已记录（`DEC-20261229-020`）；详细设计 `DEL-270` 待独立设计审查。
- **关键要点**：依赖 `BASELINE-DECLARATIVE-BUSINESS-V1`（E2E schema 38）；新增零依赖 `internal/builder`，LLM 输出仅经 P3-1 `ParseDefinition` 严格解码；草案经 `CreateDraft`/`SaveDraft`→`Validate`→`Simulate`，**绝不自动发布**；无新表/迁移/HTTP/UI/依赖。
- **未决问题 / 风险**：工作流草案与反馈指标（范围 B）不在本切片；LLM 输出质量由有限修复轮次与严格校验兜底。

> 文档类型：`DECISION_RECORD`
> Deliverable ID：`DEL-269`
> Stage：`2026-12-29_ai-builder` / Task ID：`TASK-001`
> Decision ID：`DEC-20261229-020`
> 日期：2026-12-29

## 决策内容

| 项 | 值 |
|---|---|
| 用户原文 | 「启动 P3-2」→ 范围选项后「按推荐」 |
| 选定范围 | A：仅业务定义草案（最小闭环） |
| 运行模式 | `STRICT`（未声明 FLEXIBLE） |
| 授权层级 | `L2-DOC`：仅 `.project-execution/stages/2026-12-29_ai-builder/` 与 `.project-execution/project-management/STAGES.md` |
| 不授权 | `L2-PROD`/`L2-TEST`/`L2-TEST-EXEC`、迁移、Commit/Push/部署 |
| 后续门禁 | 独立设计审查 → 用户设计批准 → 单独实施授权 |
