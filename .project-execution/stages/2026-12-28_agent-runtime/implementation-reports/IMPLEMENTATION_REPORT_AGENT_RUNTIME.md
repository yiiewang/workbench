# Agent Runtime 与工具执行管线（P1-S5-1）实施报告

## 首屏摘要（面向人）

- **一句话结论**：按 `DEL-161` V4 完成 `internal/agent` 契约、server 双模式工具管线与审批适配器、非流式 `serverAgentRuntime` 迁移；chat 工具轮、agent 工具循环、pipeline/job 工具步统一经管线，pipeline llm/桌宠/邮件建议经 Runtime；行为等价。
- **当前状态**：实施与测试完成，待独立实施审查；未 commit/push。
- **关键要点**：
  1. `internal/agent`：ToolPipeline（stage 显式携带 outcome）、Approver、Runtime 契约，零内部依赖；
  2. `internal/server/tool_pipeline.go`：interactive（lookup→guard→approval→execute→post）/static（lookup→guard→filepath→execute）双模式管线，per-call `toolRunState` 经 `ToolRequest.Meta` 跨 stage；保留既有错误文案、授权顺序、jobAllowWrite 与复合工具 grant；
  3. `internal/server/approval_adapter.go`：`aiApprovalAdapter` 为审批事件唯一发射点，会话放行无 request、create 后发 request、runCtx=aiToolRunCtx、ctx Done 事件映射 declined、timer 清理；
  4. `internal/server/agent_runtime.go`：`serverAgentRuntime.Run` 承接原 `aiChatAgentWith` 循环，错误路径保留 partial reasoning，`aiChatAgentWith` 变薄委托；`Server.agentRT` nil-safe；
  5. `CHANGELOG.md` 已补；无新迁移/路由/前端/依赖。
- **未决问题 / 风险**：S5-2（chat 主 SSE/LLM 主 SSE/`ai_sessions` 双轨/web）未迁移；既有 `captureNotify` 测试 helper 的 `-race` 竞态仍存在（非本次引入）。

## 实施审查 I-01/I-02 整改

- **I-01**：`aiChatAgentWith` 构造 `agent.RunRequest` 补 `System: opt.System`、`Prompt: opt.Prompt`；`TestAgentRuntimeDelegationAndKind` 增加断言防止回归。
- **I-02**：删除 `tool_pipeline_test.go` 中未使用变量 `run`（清理后残留导致测试包编译失败）。
- 复测：全量相关 `go test -tags sqlite_fts5`、`-race`、build、vet 全部 PASS。
