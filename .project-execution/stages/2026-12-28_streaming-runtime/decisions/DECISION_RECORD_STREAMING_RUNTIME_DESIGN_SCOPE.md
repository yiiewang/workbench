# 决策记录：P1-S5-2（流式 Runtime 与 LLM 流式能力）详细设计启动

## 首屏摘要（面向人）

- **一句话结论**：用户“启动 P1-S5-2”，据此在 `2026-12-28_streaming-runtime` 编写详细设计（`L2-DOC`），不改源码/配置/迁移。
- **当前状态**：已记录（`DEC-20261228-009`）；详细设计 `DEL-175` 待独立设计审查。
- **关键要点**：依赖已冻结基线 `BASELINE-AGENT-RUNTIME-V1`（S5-1）；S5-2 拆为三个可独立验收切片：S5-2A（LLM capability 原生流式接口 + chat 主循环/自省上游请求迁移）、S5-2B（`agent.StreamingRuntime` + `handleAIChat` 委托）、S5-2C（`ai_sessions` 双轨校验 + `web` Provider/消费者）；不新增迁移/路由/前端/依赖。
- **未决问题 / 风险**：chat SSE 与断连/心跳/审批/持久化强耦合，S5-2B 风险最高；按切片独立验收。

> 文档类型：`DECISION_RECORD`
> Deliverable ID：`DEL-174`
> Stage：`2026-12-28_streaming-runtime` / Task ID：`TASK-001`
> Decision ID：`DEC-20261228-009`
> 日期：2026-12-28
