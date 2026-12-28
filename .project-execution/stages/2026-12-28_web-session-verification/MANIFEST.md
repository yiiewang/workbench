# P1-S5-3 ai_sessions 双轨校验与 web Provider 阶段清单

## 首屏摘要（面向人）

- **一句话结论**：从 P1-S5-2 拆出的后续阶段，单独设计 `ai_sessions.messages` 与 `events.Service.Messages` 双轨校验及 `web` Provider/消费者；当前仅登记，未设计、未改源码。
- **当前状态**：`PLANNED`。
- **关键要点**：双轨校验需先核对 `run_id → ai_runs.db_session_id` 的实际关联与消息形状；`web/mcp` Provider 需处理 `capability.MCP` 当前无 `web.search` 能力发现的问题，并保证 `web_search` 别名工具名/审批不变。
- **需要你做什么**：启动本阶段详细设计时告知。

> 文档类型：`STAGE_MANIFEST`
> Stage：`2026-12-28_web-session-verification`
> Manifest Version：V1
