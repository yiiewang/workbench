# 流式 Runtime 与 LLM 流式能力（P1-S5-2A/B）实施报告

## 首屏摘要（面向人）

- **一句话结论**：按 `DEL-175` V5 完成 `capability.LLM.OpenStream` 与 `agent.StreamingRuntime`/`serverStreamingRuntime` 迁移；chat 主循环与自省上游请求改经 LLM Provider，行为等价。
- **当前状态**：实施与测试完成，待独立实施审查；未 commit/push。
- **关键要点**：
  1. `internal/capability`：`StreamRequest`/`StreamResponse`/`StreamError`（build/upstream）+ `LLM.OpenStream`；`openai_compat` Provider 实现白名单头、非 200 snippet 与状态码；
  2. `internal/agent`：新增 `streaming.go` 契约（`StreamingRuntime`/`ChatSink`/`ChatRequest`/`ChatRunResult`），`runtime.go` 的 `Usage` 补 JSON tag；
  3. `internal/server/streaming_runtime.go`：`serverStreamingRuntime` 与 `chatSinkAdapter`，保留每轮超时、SSE 镜像/心跳、usage/trace、错误分流（build/marshal/upstream/非 200、502 vs SSE error）、断连恢复与记忆抽取；`handleAIChat` 主循环委托 Runtime，工具轮复用 `runAIChatToolRound`；自省保留 server 但改经 `OpenStream`；删除失效 `newAIUpstreamRequest`；
  4. `Server.agentStreamRT` nil-safe；`CHANGELOG.md` 已补；S5-3（`ai_sessions` 双轨 + `web`）拆出。

## 实施审查 I-01/I-02 整改

- **I-01**：`handleAIChat` Stream 闭包保留 `*capability.StreamError.Kind`（build→`ErrMsg="请求组装失败"` + `ErrStage="build"`，走 500 `serverError`；upstream→`aiUpstreamFailMsg` + 502/SSE error）。
- **I-02**：`serverStreamingRuntime.Run` 在所有返回前调用 `fillTrace()` 回填已收集 `trace`，失败运行（Stream/非 200/!alive/ToolRound/Done 错误）也保留已完成轮次轨迹。
- 复测：全量相关 `go test -tags sqlite_fts5`、`-race`、build、vet 全部 PASS。
