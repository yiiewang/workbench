# 决策记录：事件与执行日志底座（P0-S2）详细设计启动

## 首屏摘要（面向人）

- **一句话结论**：用户指示“启动 P0-S2（事件与执行日志底座）详细设计”，据此在 `2026-12-25_execution-event-log` 编写详细设计（`L2-DOC`），不修改源码/配置/迁移。
- **当前状态**：已记录（`DEC-20261225-007`）；详细设计已提交，待独立设计审查与用户批准；实施未授权。
- **需要你做什么**：审阅详细设计并决定是否安排独立设计审查/批准实施。
- **关键要点**：依赖 S1 `BASELINE-CORE-FOUNDATION-V1`；S2 范围仅 `executions`/`execution_events`（迁移 `000032`）+ `internal/events` + 影子双写；含 E2E schema 摘要同步重算要求。
- **未决问题 / 风险**：迁移会改变 E2E schema 摘要，实施时必须同提交重算常量；事件保留策略不在 S2。

> 文档类型：`DECISION_RECORD`
> Deliverable ID：`DEL-119`
> Stage：`2026-12-25_execution-event-log` / Task ID：`TASK-001`
> Decision ID：`DEC-20261225-007`
> 日期：2026-12-25
