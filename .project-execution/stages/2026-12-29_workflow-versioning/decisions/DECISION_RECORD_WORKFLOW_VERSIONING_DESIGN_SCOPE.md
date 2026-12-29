# 决策记录：P2-1 工作流版本化底座详细设计启动

## 首屏摘要（面向人）

- **一句话结论**：用户选择「P2-1 工作流版本化（推荐）」，据此登记 P2 三切片并编写 P2-1 详细设计（`L2-DOC`），不改源码/配置/迁移。
- **当前状态**：已记录（`DEC-20261229-004`）；详细设计 `DEL-211` 待独立设计审查。
- **关键要点**：依赖已部署的 P1 基线；P2-1 含迁移 `000034_workflow_definitions`（`workflow_definitions`/`workflow_versions`）与 `000035_domain_events`（append-only 业务事实，先记录工作流生命周期）；`internal/workflow` 契约 + store 实现 + 服务层 draft→validate→simulate→publish→rollback；`jobs.target_json` 只读兼容旧内联定义，支持可选 `workflowVersionId` 引用已发布版本；E2E schema 摘要同步至 35。
- **未决问题 / 风险**：P2-2（Profile/模式识别）与 P2-3（插件）未实施；HTTP/UI 接口延后切片。

> 文档类型：`DECISION_RECORD`
> Deliverable ID：`DEL-210`
> Stage：`2026-12-29_workflow-versioning` / Task ID：`TASK-001`
> Decision ID：`DEC-20261229-004`
> 日期：2026-12-29
