# 决策记录：P1-S5（Agent Runtime 与工具执行管线）详细设计启动

## 首屏摘要（面向人）

- **一句话结论**：用户“启动 P1-S5”，据此在 `2026-12-28_agent-runtime` 编写 P1-S5 详细设计（`L2-DOC`），不改源码/配置/迁移。
- **当前状态**：已记录（`DEC-20261228-005`）；详细设计 `DEL-161` 待独立设计审查。
- **需要你做什么**：无需操作；阶段内按既有灵活模式自主推进设计与评审，提交/推送前汇报。
- **关键要点**：依赖已冻结基线 `BASELINE-CAPABILITY-SEAMS-V1`（P1-S4）；S5 拆为两个可验收切片：S5-1（统一工具执行管线 + AgentRuntime 接口 + 非流式入口迁移）与 S5-2（chat 流式主循环迁移 + LLM 主 SSE 走 capability + `ai_sessions` 双轨校验）；不新增迁移/路由/前端/依赖。
- **未决问题 / 风险**：chat SSE 强耦合输出/审批/持久化，迁移风险最高，拆为 S5-2 独立验收；web 能力消费者仍延后。

> 文档类型：`DECISION_RECORD`
> Deliverable ID：`DEL-160`
> Stage：`2026-12-28_agent-runtime` / Task ID：`TASK-001`
> Decision ID：`DEC-20261228-005`
> 日期：2026-12-28
