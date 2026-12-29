# 决策记录：P3-1 声明式业务对象引擎详细设计启动

## 首屏摘要（面向人）

- **一句话结论**：用户选择「P3-1 声明式业务对象（推荐）」，据此登记 P3 三切片并编写 P3-1 详细设计（`L2-DOC`），不改源码/配置/迁移。
- **当前状态**：已记录（`DEC-20261229-016`）；详细设计 `DEL-254` 待独立设计审查。
- **关键要点**：依赖 `BASELINE-RUNTIME-PLUGINS-V1`（E2E schema 37）；迁移 `000038_business_objects`；`internal/business` 声明式 Entity 字段/规则/生命周期状态机、版本化定义与 draft→validate→simulate→publish；不接受任意代码/表达式；E2E schema 38。
- **未决问题 / 风险**：无 HTTP/UI、无自然语言生成（P3-2）、无外部 Runtime Adapter（P3-3）。

> 文档类型：`DECISION_RECORD`
> Deliverable ID：`DEL-254`
> Stage：`2026-12-29_declarative-business` / Task ID：`TASK-001`
> Decision ID：`DEC-20261229-016`
> 日期：2026-12-29
