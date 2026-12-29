# 决策记录：P1-S5-3（ai_sessions 双轨校验与 web Provider）详细设计启动

## 首屏摘要（面向人）

- **一句话结论**：用户“启动 P1-S5-3”，据此在 `2026-12-28_web-session-verification` 编写详细设计（`L2-DOC`），不改源码/配置/迁移。
- **当前状态**：已记录（`DEC-20261228-013`）；详细设计 `DEL-190` 待独立设计审查。
- **关键要点**：依赖已冻结基线 `BASELINE-STREAMING-RUNTIME-V1`；拆为 S5-3A（`ai_sessions` 双轨只读校验）与 S5-3B（`web/mcp` Provider 与 `capabilities.web` 配置）；不新增迁移/路由/前端/依赖，不切 `ai_sessions` 读路径，不改 `web_search` 别名语义。
- **未决问题 / 风险**：前端写入会话消息与 execution 事件的时间窗口/内容形态需精确定义；`web/mcp` Provider 的工具发现依赖现有 MCP 工具命名启发式。

> 文档类型：`DECISION_RECORD`
> Deliverable ID：`DEL-190`
> Stage：`2026-12-28_web-session-verification` / Task ID：`TASK-001`
> Decision ID：`DEC-20261228-013`
> 日期：2026-12-28
