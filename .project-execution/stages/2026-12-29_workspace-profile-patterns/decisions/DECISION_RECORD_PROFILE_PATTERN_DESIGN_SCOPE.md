# 决策记录：P2-2 Workspace Profile 与渐进式固化详细设计启动

## 首屏摘要（面向人）

- **一句话结论**：用户确认「启动 P2-2 详细设计」，据此在 `2026-12-29_workspace-profile-patterns` 编写详细设计（`L2-DOC`），不改源码/配置/迁移。
- **当前状态**：已记录（`DEC-20261229-008`）；详细设计 `DEL-224` 待独立设计审查。
- **关键要点**：依赖 `BASELINE-WORKFLOW-VERSIONING-V1`（P2-1）；迁移 `000036_workspace_profiles` + `internal/profile` + `internal/pattern`；模式识别仅用同 org/user 脱敏执行序列，产出声明式工作流草案并由用户确认后经 P2-1 发布；E2E schema 36。
- **未决问题 / 风险**：不生成任意代码、不自动发布；HTTP/UI 入口延后切片。

> 文档类型：`DECISION_RECORD`
> Deliverable ID：`DEL-224`
> Stage：`2026-12-29_workspace-profile-patterns` / Task ID：`TASK-001`
> Decision ID：`DEC-20261229-008`
> 日期：2026-12-29
