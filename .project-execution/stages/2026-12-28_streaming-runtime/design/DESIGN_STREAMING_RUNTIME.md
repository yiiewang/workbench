# 流式 Runtime 与 LLM 流式能力（P1-S5-2）详细设计 V5

## 首屏摘要（面向人）

- **一句话结论**：把 chat 主 SSE 与自省路径的上游请求接入 `capability.LLM.OpenStream`，新增 `agent.StreamingRuntime`/`ChatSink` 承接 `handleAIChat` 循环；后续切片做 `ai_sessions` 双轨校验与 `web` Provider/消费者。SSE 协议、断连恢复、审批、心跳、落库与记忆抽取行为等价。
- **当前状态**：详细设计 V5（`DEL-175` V5），第 4 轮 `DEL-179` FAIL（B-02/B-03 正文未落）→ V5 已落实规范性正文；**待第 5 轮复审或用户确认；未改源码**。
- **需要你做什么**：无需操作（阶段内自主推进设计审查；各切片实施另行授权）。
- **切片划分**：
  - **S5-2A**：`capability.LLM` 增 `OpenStream`，`openai_compat` Provider 承接 `newAIUpstreamRequest`/`aiClient.Do`/状态错误处理；`handleAIChat` 与 `streamAIChatRefine` 改经 Provider（保留 `forwardAIStream` 与全部 SSE 输出）；
  - **S5-2B**：`internal/agent` 增 `StreamingRuntime`/`ChatSink`，`serverStreamingRuntime` 承接主循环；`handleAIChat` 变薄适配；
  - **S5-2C**：`ai_sessions.messages` 与 `events.Service.Messages` 双轨校验（不切读路径）+ `web` Provider/消费者（后续单独授权）。
- **关键约束**：不新增迁移/路由/前端/依赖，E2E schema 保持 33；不破坏 S5-1 `agent.Runtime`/`ToolPipeline`/`Approver` 契约与既有行为。

> 文档类型：`DESIGN`
> Deliverable ID：`DEL-175`（V5）
> 变更记录：V1（2026-12-28）初版；V2（2026-12-28，按 `DEL-176` 修订）：`ToolRound` 替代单次 `ToolInvoke` 并明确轮封装归属；定义 `Stream` 错误分流、`ErrKind`/`UpstreamFail`/`DetailMsg` 与 `Finish` 内容口径；`ChatSink.Event`/`SSE` 分工 + `Usage` JSON tag；自省明确仅 S5-2A 迁 OpenStream、S5-2B 不迁 Runtime；`OpenStream` 明确 `StatusText`/snippet/headers 契约；将 `ai_sessions` 双轨与 `web` Provider 拆出为后续独立阶段 `2026-12-28_web-session-verification`（P1-S5-3）。V3（2026-12-28，按 `DEL-177` 修订）：`capability.StreamError` 区分 build/upstream 错误、`Headers` 白名单；`ChatSink.Event`=sseWriteEvent+run.addEvent（无 flush）、usage 条件与 Done 错误路径精确定义；`Finish` 改无参由 server 适配层读 `run.content.String()`，`Usage` 复用 `internal/agent/runtime.go` 并补 JSON tag（移除重复定义）。V4（2026-12-28，按 `DEL-178` 修订）：开流后连接错误 SSE error 用 `ErrMsg`（非 200 仍用 `DetailMsg`）；`ChatRunResult` 增 `StatusCode`/`RawErr`；明确 `Trace []any` 回填 `[]aiTraceStep`、`run.finalContent`/`runStatus`/`runErrMsg` 回填；`WriteRaw` 与 `forwardAIStream` 的 `err==nil` 语义一致（`sseStreamWriter` 吞错后存活），`Open()` 错误按 `build` 失败处理。
> Stage：`2026-12-28_streaming-runtime` / Task ID：`TASK-001`
> 日期：2026-12-28
> 状态声明：**设计待审查；未改代码。**

---

## 1. 目标与非目标

### 1.1 目标（S5-2 全量切片）

1. **S5-2A**：`capability.LLM` 增 `OpenStream(ctx, StreamRequest) (StreamResponse, error)`；默认 `openai_compat` Provider 实现 OpenAI 兼容流式建连（header/endpoint/状态非 200 读 1024 字节 snippet）；`handleAIChat` 主循环和 `streamAIChatRefine` 不再直接 `aiClient.Do`。
2. **S5-2B**：`internal/agent` 增 `StreamingRuntime`/`ChatSink`/`ChatRunRequest`/`ChatRunResult`；server 实现 `serverStreamingRuntime`，承接 `handleAIChat` 的 SSE 镜像、心跳、轨迹/usage/trace、工具轮（复用 S5-1 interactive 管线）、审批（复用 `aiApprovalAdapter`）、`[DONE]`、记忆抽取触发；`handleAIChat` 只做请求校验、run/execution 初始化、defer 收尾与 sink/executor 适配。
3. 每切片独立测试与独立验收；不新增迁移/路由/前端/依赖。
4. **已拆出**：`ai_sessions` 双轨校验与 `web` Provider/消费者移出 S5-2，另立阶段 `2026-12-28_web-session-verification`（P1-S5-3）单独设计与授权（B-06/B-07）。

### 1.2 非目标

- 不切 `ai_sessions` 读路径、不改 `ai_runs`/`pipeline_runs` 表结构或前端协议；
- 不改变 `aiRunTimeout`/`aiStreamTimeout`/每轮独立超时/审批 5 分钟超时/心跳/断连恢复与轮询；
- 不改 `NeedApproval`/`allowWrite`/`grant`/`Profile` 与工具注册表；
- 不做运行恢复/幂等（S6）、工作流版本化（S7）、插件（S9）；
- 不改 `internal/pipeline`、`internal/events`、`internal/workspace`、`internal/db`、`go.mod`、旧表结构、E2E 摘要常量（schema 33）。

## 2. 现状证据

| 现状 | 证据 | S5-2 处理 |
|---|---|---|
| `buildAIChatPayload` 已构造完整 payload（model/stream/stream_options/thinking/max_tokens/reasoning_effort）；`newAIUpstreamRequest` 设置 `Content-Type`/`Authorization`/`Accept`/`X-Model-Request-Id` 与 `X-QA-Id`/`X-Session-Id`；`aiClient.Do` 两处直接调用 | `aichat.go:429-480,509-530,194,639` | S5-2A 由 `LLM.OpenStream` 承接；payload 由 `StreamRequest.Payload` 原样传入，不二次改写 |
| 主循环每轮建 `upCtx`（`aiStreamTimeout`，`roundCancel`）、`json.Marshal` 失败文案 `"请求组装失败"`、网络失败 `aiUpstreamFailMsg`、非 200 读 1024 字节拼 `"upstream %s: %s"`、`runErrMsg = "上游返回 "+resp.Status`、HTTP 502 vs SSE error 事件按 `wroteHeader` 分流；`forwardAIStream` 镜像原始 SSE 行并解析 `aiRoundResult`，`!alive` 直接 return | `aichat.go:122-260`、`ai.go:1368-1383` | S5-2A Provider 返回状态码/body/snippet/建连 err；循环保持全部分流与文案；S5-2B 由 `serverStreamingRuntime` 实现并透出 `Opened` |
| 自省 `streamAIChatRefine`：草稿轮 `discardStreamWriter` + `refine_delta`，最终轮镜像正文；`refine` 事件、空草稿错误 `"empty draft in refine round %d"`、usage/trace/`[DONE]`、`run.finalContent`、记忆抽取 | `aichat.go:613-730` | S5-2A 改经 `LLM.OpenStream`；S5-2B 可复用 `ChatSink` 或保留 server 辅助（按切片验收） |
| `handleAIChat` 外层：请求校验、`runCtx` 解耦、`aiRunState`、`CreateAIRun`、`startExecution`/`user.message`、审计、defer `trace`/`flush`/`Finalize`、心跳 `w.stopHeartbeat`、记忆抽取、`runStatus` | `aichat.go:37-125` | S5-2B 保留外层与 defer 在 `handleAIChat`，循环体迁到 Runtime，通过 `ChatSink` 回调写 SSE/事件 |
| 工具轮 `runAIChatToolRound` → `runToolWithApproval`（S5-1 interactive 管线 + `aiApprovalAdapter`） | `aichat.go:551-600`、`tool_pipeline.go`、`approval_adapter.go` | S5-2B 由适配器提供 `ToolExecutor` 回调，继续走 S5-1 管线，不复制审批逻辑 |


## 3. 契约设计

### 3.1 S5-2A：`capability.LLM.OpenStream`（`internal/capability/capability.go`）

```go
type StreamRequest struct {
    Gateway  LLMGateway
    Payload  map[string]any    // 已构造完整的 OpenAI 兼容请求体，Provider 原样 json.Marshal
    Headers  map[string]string // 追踪头：X-QA-Id/X-Session-Id 等（不含鉴权）
}

type StreamResponse struct {
    StatusCode int
    StatusText string        // 必须等于 net/http resp.Status（如 "502 Bad Gateway"）
    Body       io.ReadCloser // 仅 StatusCode==200 时非 nil；由调用方关闭
    Snippet    string        // 非 200 时读取的前 1024 字节（已 TrimSpace）
    ErrKind    string        // 非 200 时固定 "upstream"；200 时为空
}

// StreamError 区分请求构造错误（"build"）与上游建连/传输错误（"upstream"）。
type StreamError struct {
    Kind string
    Err  error
}
func (e *StreamError) Error() string { return e.Err.Error() }
func (e *StreamError) Unwrap() error { return e.Err }

type LLM interface {
    Name() string
    Round(ctx context.Context, req LLMRequest, onDelta func(Delta)) (LLMResponse, error)
    OpenStream(ctx context.Context, req StreamRequest) (StreamResponse, error)
}
```

- **默认 `openai_compat` Provider**：
  1. `json.Marshal(req.Payload)` 或 `http.NewRequestWithContext(...)` 失败 → 返回 `&StreamError{Kind:"build", Err:err}`；
  2. headers：`Content-Type: application/json`、`Authorization: Bearer <APIKey>`、`Accept: text/event-stream`、`X-Model-Request-Id: uuid.NewString()`；**仅白名单拷贝 `req.Headers` 中的 `X-QA-Id`/`X-Session-Id`**（非空才设，禁止覆盖鉴权/Accept/Request-Id 等头）；
  3. `aiClient.Do` 失败 → 返回 `&StreamError{Kind:"upstream", Err:err}`；
  4. 非 200 → 读 `io.LimitReader(resp.Body, 1024)`、`strings.TrimSpace` 后关闭 body，返回 `StreamResponse{StatusCode: resp.StatusCode, StatusText: resp.Status, Snippet, ErrKind: "upstream"}`（无 `error`）；
  5. 200 → 返回 `StreamResponse{StatusCode: 200, Body: resp.Body}`（调用方关闭）。
- **server 适配器错误转换**：`Stream` 返回 `*capability.StreamError` 时：`Kind=="build"` → `ErrKind="build", ErrMsg="请求组装失败", DetailMsg=err.Error()`；`Kind=="upstream"` → `ErrKind="upstream", ErrMsg=aiUpstreamFailMsg(runCtx, err), DetailMsg=err.Error()`；非 200 → `ErrKind="upstream", ErrMsg="上游返回 "+StatusText, DetailMsg=fmt.Sprintf("upstream %s: %s", StatusText, Snippet), StatusCode`（int，供 `slog.Error("ai upstream error","status",StatusCode,"model",gw.Model)` 保持既有 int 字段）。`UpstreamFail = (ErrKind=="upstream")`（含非 200）。
- **自省非 200 转换**：`streamAIChatRefine` 保留在 server（S5-2B 不迁自省到 Runtime），按 `fmt.Errorf("upstream %s: %s", resp.StatusText, resp.Snippet)` 转换，与现 `resp.Status`/snippet 文案逐字一致。
- **payload 不修改**：与 `Round` 不同，`OpenStream` 不做 `_thinking`/model/stream 改写（调用方已通过 `buildAIChatPayload` 构造）；调用方 map 不被修改；fake LLM 实现须同时实现 `OpenStream`（S4 已有单测 fake 需同步补方法）。
- **S5-2A 迁移**：
  - `handleAIChat` 与 `streamAIChatRefine` 保留 `json.Marshal` 与 `runErrMsg` 文案；把 `newAIUpstreamRequest`+`aiClient.Do`+非 200 snippet 读取替换为 `s.capabilities().LLM().OpenStream(ctx, capability.StreamRequest{...})`；
  - `OpenStream` 返回 error（建连失败）与 `StatusCode != 200` 的分流/文案逐字保持（`aiUpstreamFailMsg`、`"上游返回 "+resp.Status`、`"upstream %s: %s"`、HTTP 502 vs SSE error）；
  - `forwardAIStream`、心跳、wroteHeader、`run.content`/`maybeFlush`、trace/usage、自省 `refine_delta` 等零变化；`newAIUpstreamRequest` 可保留为 Provider 内部构造 helper（或迁到 `capability_providers.go` 等价实现）。

### 3.2 S5-2B：`agent.StreamingRuntime` / `ChatSink`（`internal/agent/streaming.go`）

```go
type ChatRoundInput struct {
    Content      string
    FinishReason string
    ToolCalls    []ToolCall
    Round, MaxRounds int
}

type ChatRoundOutput struct {
    Failures int // 返回 error 的工具调用数
}

type ChatRequest struct {
    Kind       string // "chat" | "pet_chat"
    MaxRounds  int
    ToolsOn    bool
    // PayloadForRound 由 server 提供，按 (round, toolCallsUsed, forceAnswer) 返回完整 payload 与上下文构成
    PayloadForRound func(round, toolCallsUsed int, forceAnswer bool) (map[string]any, any)
    // Stream 由 server 提供，调用 capability.LLM.OpenStream；错误语义见下
    Stream func(ctx context.Context, payload map[string]any) (ChatStream, error)
    // ToolRound 由 server 提供，执行完整工具轮（等价 runAIChatToolRound）：
    // assistant 消息/SSE/执行事件/failures/工具消息追加/轮次上限提示均由 server 侧完成。
    ToolRound func(ctx context.Context, sink ChatSink, in ChatRoundInput) (ChatRoundOutput, error)
    // Finish 仅在 RunStatus=="done" 且 Done 成功后调用一次；server 适配层在此读取 run.content.String() 触发记忆抽取。
    Finish func(ctx context.Context)
    Logf   func(format string, args ...any)
}

type ChatStream struct {
    StatusCode int
    StatusText string
    Snippet    string
    Body       io.ReadCloser // 200 时非 nil；调用方关闭
    // ErrKind: "" | "build" | "upstream"；error 非 nil 时由 server 适配器按现有语义计算
    ErrKind string
    ErrMsg  string // 对应 aiUpstreamFailMsg(runCtx, err) 或组装错误文案
}

type ChatSink interface {
    Open() error                        // 首次 200 后调用：openAIChatStream + wroteHeader=true；默认实现恒 nil
    WriteRaw(line string) bool          // 镜像原始 SSE 行（io.WriteString+w.Flush），返回 err==nil（与 forwardAIStream 镜像 tap 一致）
    Event(name string, data any) error  // sseWriteEvent(w,name,data) + run.addEvent(name,data)（与现 usage 语义一致，不触发额外 flush）
    SSE(name string, data any) error    // 仅调用 sseWriteEvent（trace 由外层 defer run.addEvent("trace", trace) 补记）
    Delta(text string) error            // run.content.WriteString + maybeFlush
    Done() error                        // data: [DONE]\n\n + Flush
}

type ChatRunResult struct {
    Opened       bool
    RunStatus    string // "done" | "failed"
    ErrKind      string // "" | "build" | "upstream"
    ErrMsg       string // runErrMsg（"上游返回 <status>" 或 aiUpstreamFailMsg）
    DetailMsg    string // 非 200 的 502/SSE error 文案（"upstream <status>: <snippet>"）
    UpstreamFail bool
    StatusCode   int    // 非 200 时透传 int，供 slog.Error("ai upstream error","status",StatusCode,...)
    RawErr       error  // 原始 build/upstream error，供 serverError / slog.Error 使用
    FinalContent string // 最终轮 res.Content（execution shadow 用；与 run.content.String() 语义不同）
    Trace        []any  // 元素为 serverStreamingRuntime 构造的 aiTraceStep 值
    Usage        Usage
}

type StreamingRuntime interface {
    Run(ctx context.Context, req ChatRequest, sink ChatSink) (ChatRunResult, error)
}
```

- **错误分流（逐项保持现 `handleAIChat`）**：
  - `PayloadForRound` 返回后 `json.Marshal` 失败 → `RunStatus="failed", ErrKind="build", ErrMsg="请求组装失败", DetailMsg=err.Error()`；`handleAIChat` 调 `serverError(ctx, "marshal ai payload failed", err)`；
  - `Stream` 返回 `*capability.StreamError`（转换见 §3.1）：`build` → `ErrMsg="请求组装失败", RawErr=err`，`handleAIChat` 调 `serverError(ctx, "build ai upstream request failed", result.RawErr)`；`upstream` → `ErrMsg=aiUpstreamFailMsg(runCtx, err), RawErr=err`，**`!Opened` 时** `slog.Error("ai upstream request failed", "err", result.RawErr, "model", gw.Model)` + `writeFailMsg(ctx, 502, CodeInternalError, result.ErrMsg)`，**`Opened` 时** `s.emitRunEvent(w, run, "error", map{"msg": result.ErrMsg})`（连接错误用 `ErrMsg`，与现 `aichat.go:195-201` 一致）；
  - `Stream` 返回 `StatusCode != 200`（`ErrKind="upstream"`）→ `ErrMsg="上游返回 "+StatusText`，`DetailMsg=fmt.Sprintf("upstream %s: %s", StatusText, Snippet)`，`StatusCode=resp.StatusCode`（int），`slog.Error("ai upstream error", "status", result.StatusCode, "model", gw.Model)`；`!Opened` 时 `writeFailMsg(ctx, 502, CodeInternalError, result.DetailMsg)`，`Opened` 时 `s.emitRunEvent(w, run, "error", map{"msg": result.DetailMsg})`（非 200 仍用 `DetailMsg`，与现 `aichat.go:205-213` 一致）；
  - 所有失败分支 `RunStatus="failed"` 且 `runErrMsg=ErrMsg`（外层 defer 据此 `run.flush` 与 execution recorder 收尾）；`UpstreamFail = (ErrKind=="upstream")`；`RawErr` 在 JSON 序列化时忽略，仅用于 HTTP 错误与日志。
- **结果回填（由 `handleAIChat` 在 `Run` 返回后、defer 执行前完成）**：`runStatus = result.RunStatus`；`runErrMsg = result.ErrMsg`；`run.finalContent = result.FinalContent`；`trace` 从 `result.Trace` 按类型断言回填：`for _, v := range result.Trace { if step, ok := v.(aiTraceStep); ok { trace = append(trace, step) } }`（defer 中 `run.addEvent("trace", trace)` 与 SSE `trace` 事件同源）；`result.Usage` 仅用于断言一致性，不作为新 SSE 发送源；`sink.Open()` 返回错误按未开流的 `build` 失败处理（`RunStatus="failed", ErrKind="build"`）。
- **断连语义**：`ChatSink.WriteRaw` 返回 `err==nil`；`sseStreamWriter.Write` 在写出失败后静默吞错并返回 `(len(p), nil)`，因此 `WriteRaw` 返回 true，`forwardAIStream` 镜像 tap 不会置 `!alive`，后台循环继续跑完；仅当自定义 writer 使 `io.WriteString` 返回非 nil error 时 `WriteRaw=false` → `forwardAIStream` 返回 `!alive` → Runtime 立即返回（外层 defer 收尾）。
- **事件与轨迹顺序**：`Open` → 每轮 `forwardAIStream`（镜像回调调用 `sink.WriteRaw`，`onDelta` 调 `sink.Delta`）→ 工具轮 `ToolRound`（assistant 消息与 SSE/执行事件已在 `runAIChatToolRound` 中发出，Runtime 仅累加 `toolCallsUsed += len(in.ToolCalls)` 与 `step.ToolFailures`）→ 最终轮 **`if usageSum.TotalTokens > 0 { sink.Event("usage", aiUsage) }`**（保持现条件与字段顺序）→ `sink.SSE("trace", trace)` → `sink.Done()`：
  - `Done` 返回错误 → 保持现实现：立即返回 `Opened=true, RunStatus="failed", ErrMsg=""`（defer 填默认 `"对话未完成（上游错误或运行中断）"`），不设置 done、不调用 `Finish`；
  - `Done` 成功 → `RunStatus="done", FinalContent=res.Content, Trace=trace`，调用 `Finish(ctx)`（server 适配层读 `run.content.String()` 触发记忆抽取；`FinalContent` 供 execution shadow 最终 `assistant.message`）；
  - 外层 defer 仍执行 `run.addEvent("trace", trace)`、`run.flush`、`execution recorder` 收尾；`agent.Usage`（`internal/agent/runtime.go`）补 snake_case JSON tag，usage 下发与现 `aiUsage` 一致；`!alive` 时立即返回 `Opened=true, RunStatus="failed"`（外层 defer 收尾）。
- **工具轮归属（B-01）**：Runtime 不做单次工具调用；`ToolRound` 入参仅含 `Content/FinishReason/ToolCalls/Round/MaxRounds`，server 适配器转为 `aiRoundResult{Content, ToolCalls, TTFTMs: step.TTFTMs, DurationMs: step.DurationMs}` 并调用既有 `s.runAIChatToolRound(ctx, w, run, prep.msgs, res, round, maxRounds)`；assistant 消息、tool_call/tool_result SSE 与执行事件、failures、工具消息追加、轮次上限 system 提示全由该函数完成，零复制；`ChatRoundOutput.Failures` 回传 `step.ToolFailures`。
- **范围（B-04）**：S5-2B 仅迁移 `handleAIChat` 主循环；`streamAIChatRefine`（自省）保留在 server，仅 S5-2A 将其上游请求改走 `LLM.OpenStream`；`handleAIChat` 的自省分支/外层/defer 保留，不声称全部 chat 逻辑都在 Runtime。
- **`internal/agent` 零内部依赖**：DTO 仅用标准库与 `agent` 自身类型；`io.ReadCloser` 属于标准库；默认实现 `serverStreamingRuntime` 在 server 包。


## 4. 文件边界

- **S5-2A**：`internal/capability/capability.go`（LLM 增 `OpenStream`）、`internal/server/capability_providers.go`（实现 `OpenStream`）、`internal/server/aichat.go`（主循环/自省改经 Provider）、对应 `*_test.go`（含 S4 fake LLM 补方法）；
- **S5-2B**：`internal/agent/streaming.go` + `streaming_test.go`、`internal/agent/runtime.go`（`Usage` 补 JSON tag，不重复定义）、`internal/server/streaming_runtime.go` + `streaming_runtime_test.go`、`internal/server/aichat.go`（主循环变薄适配）、`internal/server/tool_pipeline.go`（如需在生产暴露 `runToolWithApprovalWithApprover` 等价入口，仅移动不改语义）；
- **已拆出**：S5-3（`ai_sessions` 双轨、`web` Provider）在 `2026-12-28_web-session-verification` 单独设计；
- **不改**：`internal/db/**`、`internal/events/**`、`internal/workspace/**`、`internal/pipeline/**`、`internal/config/**`、`go.mod`、前端、路由、旧表、E2E 摘要（schema 33）；`CHANGELOG.md` 按切片补条目。

## 5. 测试设计（按切片）

| ID | 切片 | 场景与断言 |
|---|---|---|
| T1 | S5-2A | `LLM.OpenStream` 默认 Provider：200 返回 body、headers（`X-Model-Request-Id`/`X-QA-Id`/`X-Session-Id`，空头不设）、payload 不被改写；非 200 返回 `StatusText=resp.Status` 与 TrimSpace 1024 字节 snippet；`handleAIChat` 主循环与 `streamAIChatRefine` 全量既有 SSE/审批/自省/错误（含非 200 `"upstream %s: %s"`）/断连测试通过；fake LLM 注入 `OpenStream` 验证不访问真实上游；S4 fake LLM 补 `OpenStream` 方法 |
| T2 | S5-2B | `ChatSink` 回调顺序与 `Open`/`WriteRaw`/`Event`（usage 条件+addEvent 无额外 flush）/`SSE`/`Delta`/`Done`（错误路径不设 done）语义；`serverStreamingRuntime` 单轮/工具轮（`ToolRound` 复用 `runAIChatToolRound`）/审批/错误分流（`build`/`upstream`/非 200、HTTP 502 vs SSE error、runErrMsg 与 DetailMsg）/断连 `!alive`/心跳启停/trace/usage JSON tag/记忆抽取 `Finish` 内容；fake `Stream`/`ToolRound`/`Finish` 注入、`agent.Usage` JSON tag；既有 chat E2E 全量通过 |
| T3 | 全切片 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/agent ./internal/capability ./internal/server ./internal/config/... ./internal/events/... ./internal/workspace ./internal/db/... ./internal/pipeline/... ./cmd/workbench -count=1`、`-race`、build、vet、临时二进制启动烟测（schema=33） |

## 6. 风险与回滚

| 风险 | 影响 | 缓解 |
|---|---|---|
| chat SSE 帧顺序/心跳/断连恢复回归 | 前端展示与轮询恢复失败 | 逐行迁移；`ChatSink` 原封不动调用既有 writer/emit；全量 chat/E2E 测试 |
| `OpenStream` 修改 payload 或 headers | 上游请求差异 | 契约规定不改写 payload；补齐 headers 对比测试 |
| 审批等待与 per-round 超时交互变化 | 长时间审批后轮次误超时 | 保留每轮独立 `upCtx`/`roundCancel`，`aiToolRunCtx` 解耦请求 ctx |
| 分切片过大 | 验收边界模糊 | S5-2A/B 独立测试与授权，未授权切片不实施 |

**回滚**：按切片撤销调用点/新增契约与测试；S5-2A 恢复 `newAIUpstreamRequest`+`aiClient.Do`，S5-2B 恢复 `handleAIChat` 原循环；无 DB/数据兼容负担。

## 7. 待确认

无（设计审查先进行；S5-2A/B 实施按切片单独授权）。
