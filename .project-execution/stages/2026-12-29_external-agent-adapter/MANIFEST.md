# P3-3 外部 Agent Runtime Adapter（仅登记）

## 首屏摘要（面向人）

- **一句话结论**：P3 第三切片，依赖 P1 Agent Runtime 与 P2 治理能力；当前仅登记，详细设计未启动、未改源码。
- **当前状态**：`PLANNED`。
- **关键要点**：DSH/SDK/Webhook/CLI 外部 Runtime 经 `AgentAdapter` 注册，统一受权限/审批/审计/`execution_events` 管控，不允许绕过 Runtime 直写业务状态。
- **需要你做什么**：按阶段顺序决定启动时机。

> 文档类型：`STAGE_MANIFEST`
> Stage：`2026-12-29_external-agent-adapter`
> Manifest Version：V1
