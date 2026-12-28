# 决策记录：P1-S4（Capability 首批 seam）设计通过复审与实施（灵活模式）

## 首屏摘要（面向人）

- **一句话结论**：用户授权“启动 + 灵活模式”；第 2 轮设计复审 `DEL-151` CONDITIONAL PASS（0 阻断），按 N-01~N-07 条件完成设计澄清后自主实施与测试，提交/推送前停下汇报。
- **当前状态**：已记录（`DEC-20261228-002`）；实施与测试完成，待独立实施审查与用户验收/提交授权。
- **关键要点**：范围按 `DEL-149` V2（fs/llm/mcp/notify/store + web 接口预留；主 SSE 与 web 消费者延后）；无新迁移/路由/前端/依赖；CHANGELOG 已更新。
- **未决问题 / 风险**：主 SSE/LLM 路径与 web 未迁移；既有 `TestSendEmailCC` 测试 helper `captureNotify` 存在既有数据竞争（非本次引入，未改既有测试）。

> 文档类型：`DECISION_RECORD`
> Deliverable ID：`DEL-152`
> Stage：`2026-12-28_capability-seams` / Task ID：`TASK-001`
> Decision ID：`DEC-20261228-002`
> 日期：2026-12-28
