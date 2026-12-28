# 流式 Runtime 与 LLM 流式能力（P1-S5-2A/B）独立实施审查报告

## 首屏摘要（面向人）

- **一句话结论**：**FAIL**。实现主体结构按设计 V5 落地，且本轮复跑的全量测试、`-race` 子集、`go build`、`go vet` 均通过；但发现 **2 项 BLOCKING 实现缺陷**：**I-01** `handleAIChat` 的 `Stream` 闭包（`aichat.go:177-190`）把所有 `openChatStream` 错误统一返回 `ErrKind:"upstream"`，且对 `StreamError{Kind:"build"}` 设置 `ErrMsg=err.Error()` 而非 `"请求组装失败"`，导致真实 build 错误的错误分流（`serverError("build ai upstream request failed")`/HTTP 500）被错误走成 upstream 502/SSE error；**I-02** `serverStreamingRuntime.Run` 只在 `sink.Done()` 成功后才填充 `result.Trace`（`streaming_runtime.go:134-138`），而 `Stream`/非 200/`!alive`/`ToolRound`/`Done` 错误早退均不返回已有 `trace`，`handleAIChat` 从 `res.Trace` 回填本地 `trace`（`aichat.go:216-220`）后外层 defer 丢失已完成轮次的 trace（原实现明确“失败的运行也保留已跑过的轮次”，`aichat.go:107`）。另有 N-01~N-05（`marshal`/`ErrStage` 死分支、`DurationMs` 计时偏差、`Kind`/`ToolRound` 细节、测试覆盖缺口、文档残留）。
- **当前状态**：`DEL-184` 独立实施审查完成（静态审查 + 只读复跑；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；当前不可验收、不可进入用户验收/提交授权。
- **用户需要做什么**：要求 Implementer 修复 `I-01`/`I-02`（并处理 N-01~N-04）后重跑指定命令、更新测试报告，重新提交实施复审；验收前不应 commit/push。
- **关键要点**：
  1. **I-01（BLOCKING，错误分流/HTTP 状态/兼容）**：`openAICompatLLMProvider.OpenStream` 对 marshal/请求构造失败返回 `StreamError{Kind:"build"}`（`capability_providers.go:239-246`），但 `aichat.go:184-190` 在 `err != nil` 时无论 `se.Kind` 如何都返回 `agent.ChatStream{ErrKind:"upstream", ErrMsg: msg, RawErr: err}`；且 build 分支把 `msg` 设为 `err.Error()`，不是设计 V5 `§3.2:169` 规定的 `"请求组装失败"`。`serverStreamingRuntime.Run` 因此置 `ErrStage/ErrKind="upstream"`、`UpstreamFail=true`（`streaming_runtime.go:48-63`）；`handleAIChat` 的 `case "build"`（`aichat.go:225-226`）不可达，真实 build 错误会走 `default`（`aichat.go:227-233`），调用 `writeFailMsg(502,...)`+`slog.Error("ai upstream request failed")`，而非 `serverError(ctx,"build ai upstream request failed",...)`（HTTP 500）和 `runErrMsg="请求组装失败"`；`TestServerStreamingRuntimeErrors` 只用直接构造的 `ChatStream{ErrKind:"build"}`（`streaming_runtime_test.go:195-202`）绕过了真实闭包。
  2. **I-02（BLOCKING，trace 丢失/兼容）**：`serverStreamingRuntime.Run` 的 `trace` 是本地切片；仅成功路径在 `sink.Done()` 后填充 `result.Trace`（`streaming_runtime.go:134-138`）。在 `Stream` error（`:47-63`）、非 200（`:65-71`）、`!alive`（`:87-88`）、`ToolRound` error（`:115-117`）、`Done` error（`:131-132`）早退时 `result.Trace` 为空；`handleAIChat` 只从 `res.Trace` 追加（`aichat.go:216-220`），外层 defer `run.addEvent("trace", trace)`（`aichat.go:109-111`）丢失已完成轮次的 trace（例如工具轮后下一轮上游失败、单轮 `[DONE]` 写失败），违反现实现注释“失败的运行也保留已跑过的轮次”（`aichat.go:107`）及设计 V5 的回填要求。
  3. **N-01（NON-BLOCKING，错误阶段/死分支）**：`ChatRunResult.ErrStage` 扩展（`streaming.go:64`）未出现在设计 V5 `§3.2:148-160`，且实现只在 `Stream` error/`sink.Open` error 时设置 `ErrStage`（`streaming_runtime.go:52,66,75`）；`PayloadForRound`（`aichat.go:173-175`）不执行 `json.Marshal`，JSON 序列化失败实际发生在 Provider（`capability_providers.go:239-241`）并返回 `Kind:"build"`，因此 `handleAIChat` 的 `case "marshal"`（`aichat.go:223-224`）是死分支；`ToolRound` error（`streaming_runtime.go:115-117`）设置 `ErrKind="build"` 但未设 `ErrStage`，`handleAIChat` 会落到 `default`。扩展方向可理解，但当前未闭合，需补设计/实现或清理死分支。
  4. **N-02（NON-BLOCKING，trace 可观测性）**：`streaming_runtime.go:81` 的 `reqStart := time.Now()` 放在 `req.Stream`（`openChatStream`/`aiClient.Do`）返回之后，原先 `reqStart` 在 `aiClient.Do` 之前（`aichat.go:254` 注释 `DurationMs` 含建连与排队）；新 trace 的 `DurationMs` 不含建连/排队时间。`streamAIChatRefine` 的 `start`（`aichat.go:582`）也在 `openChatStream` 之前，包含 marshaling/NewRequest；与旧实现的计时边界不一致（仅观测指标差异）。
  5. **N-03（NON-BLOCKING，契约/细节）**：`handleAIChat` 的 `ChatRequest.Kind` 恒为 `"chat"`（`aichat.go:170`），即使 `req.Pet` 也不为 `"pet_chat"`（`streaming.go:24`；Runtime 当前未使用 Kind，暂无行为影响）；`prep.upstreamURL`（`aichat.go:304,319`）在删除 `newAIUpstreamRequest` 后成为未使用字段；`newAIUpstreamRequest` 已无残留引用；`StreamError.Error()` 对 nil `Err` 无保护（`capability.go:75`）。
  6. **N-04（NON-BLOCKING，测试证据）**：指定命令本轮均 PASS（见命令记录）；但 `TestServerStreamingRuntimeErrors` 注释称“opened connection error uses ErrMsg”实际测的是 `recordingSink{openErr}`（`streaming_runtime_test.go:215-221`，Open 错误而非流连接错误），未覆盖真实 `handleAIChat` build/marshal 错误、已开流连接错误、`ToolRound` error 与“工具轮后失败保留 trace”；`TestServerStreamingRuntimeSuccessAndToolRound` 名为 tool round 但 stub 无 `tool_calls`（`:145-166`，实际单轮）；`TEST_REPORT_STREAMING_RUNTIME.md:25` 对 Open/Done/错误分流覆盖的描述超出实际断言。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-184` |
| Stage | `2026-12-28_streaming-runtime` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-28 |
| 文档类型 | `IMPLEMENTATION_REVIEW` |
| 审查对象 | P1-S5-2A/B 实施结果（`DEL-182` 实施报告、`DEL-183` 测试报告，设计 V5 `DEL-175` V5 / `DEL-180` CONDITIONAL PASS） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer，未参与 P1-S5-2 设计或实施；仅依据只读设计/治理文档、现状源码、差异与只读命令独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户验收、批准或提交/发布授权。 |
| 本轮结论 | **FAIL**（2 项 BLOCKING：I-01、I-02；N-01~N-04 为 NON-BLOCKING） |

---

## 审查对象/证据

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| 设计（基准） | `/data/workspace/workbench/.project-execution/stages/2026-12-28_streaming-runtime/design/DESIGN_STREAMING_RUNTIME.md` | `DEL-175` V5（`DEL-180` CONDITIONAL PASS） |
| Manifest | `.../MANIFEST.md` | V7 内容（`DEL-175` V5、`DEL-176`~`DEL-180` VERIFIED、`DEL-181`~`DEL-183`、`DEL-184` NOT_CREATED） |
| 授权 | `.../decisions/DECISION_RECORD_STREAMING_RUNTIME_IMPL_AUTH.md` | `DEL-181` / `DEC-20261228-010`（S5-2A/B） |
| 实施报告 | `.../implementation-reports/IMPLEMENTATION_REPORT_STREAMING_RUNTIME.md` | `DEL-182` |
| 测试报告 | `.../test-reports/TEST_REPORT_STREAMING_RUNTIME.md` | `DEL-183` |
| 新增源码 | `internal/agent/streaming.go`、`internal/server/streaming_runtime.go`、`internal/server/streaming_runtime_test.go` | 只读 |
| 修改源码/测试 | `internal/capability/capability.go`、`internal/server/capability_providers.go`、`internal/server/capability_providers_test.go`、`internal/server/aichat.go`、`internal/server/server.go`、`internal/agent/runtime.go`、`CHANGELOG.md`、`.project-execution/project-management/STAGES.md` | 只读 |
| 源码基线 | git `HEAD` = `85935cb`；未 commit/push；工作区变更范围见下 | 只读 |

---

## 设计与实现对照

### 1. `capability.LLM.OpenStream` 与 `openai_compat` Provider

| 设计要求（V5） | 实现核对 | 结论 |
|---|---|---|
| `StreamRequest`/`StreamResponse`/`StreamError` 与 `LLM.OpenStream` | `internal/capability/capability.go:129-151` 定义 `StreamRequest{Gateway,Payload,Headers}`、`StreamResponse{StatusCode,StatusText,Body,Snippet,ErrKind}`、`StreamError{Kind,Err}`、`LLM.OpenStream`；`StreamError.Unwrap` 存在；`OpenStream` 加入接口后 `fakeLLMProvider` 已补方法（`capability_providers_test.go:285-294`） | 通过（`StreamError.Error()` nil guard 为 N-03 级） |
| `OpenStream` payload 不改写、`normalizeAIEndpoint`、`X-Model-Request-Id` | `capability_providers.go:238-269`：`json.Marshal(req.Payload)` 不修改 map；`http.NewRequestWithContext(... normalizeAIEndpoint(req.Gateway.BaseURL) ...)`；基础头含 `Content-Type`/`Authorization`/`Accept`/`X-Model-Request-Id: uuid.NewString()`；`X-QA-Id`/`X-Session-Id` 仅白名单且非空才设（`:251-255`）；200 返回 `Body`，非 200 读取 `io.LimitReader(resp.Body,1024)` + `TrimSpace` + close 并返回 `StatusText=resp.Status`/`ErrKind="upstream"`（`:260-268`）；`StreamError{Kind:"build"}` 用于 marshal/NewRequest 失败（`:239-246`），`Kind:"upstream"` 用于 `aiClient.Do` 失败（`:256-258`） | 通过 |
| `openChatStream` 调用方映射 | `aichat.go:461-478` 构造 `Headers`（仅非空 QA/Session）并传 `Gateway`/`Payload`；Provider 负责 endpoint/headers；payload 由调用方构造；`streamAIChatRefine` 经 `openChatStream` 并保持非 200 `"upstream %s: %s"`（`aichat.go:582-590`）；`newAIUpstreamRequest` 已删除且无残留引用 | 通过（`prep.upstreamURL` 死字段见 N-03） |

### 2. `internal/agent/streaming.go` 与 `Usage`/`ErrStage`

| 检查项 | 实现核对 | 结论 |
|---|---|---|
| 零内部依赖 | `streaming.go:1-6` 仅 import `context`/`io`；DTO 只用 `agent` 自身类型/标准库；默认实现 `serverStreamingRuntime` 在 server 包 | 通过 |
| `ChatRequest`/`ChatSink`/`ChatRunResult`/`StreamingRuntime` | `streaming.go:8-78` 与设计 V5 `§3.2:101-163` 对齐：`ToolRound`、`Finish(ctx)`、`ChatSink.Event/SSE/Delta/Done`、`Usage` 复用 `runtime.go`；`ChatRunResult` 含 `Trace []any`、`Usage`、`FinalContent`、`RawErr`（json:"-"）、`StatusCode`、`ErrKind`/`ErrMsg`/`DetailMsg`/`UpstreamFail`；新增 `ErrStage` 与 `ChatStream.RawErr`（设计 V5 未列，见 N-01） | 基本通过（N-01） |
| `Usage` JSON tag | `internal/agent/runtime.go:21-25` 给 `PromptTokens/CompletionTokens/TotalTokens` 加 `json:"prompt_tokens"/...`；`streaming.go:72` `Usage` 复用现有类型；文件边界含 `runtime.go` | 通过 |
| `ChatRunResult.ErrStage` 扩展 | 增加了 `ErrStage`（`streaming.go:64`）但设计 V5 无该字段；`serverStreamingRuntime.Run` 仅对 `Stream` error/`sink.Open` 设置 `ErrStage`（`streaming_runtime.go:52,66,75`），`ToolRound` error 未设置（`:115-117`）；`marshal` 阶段从未产生（见 N-01） | 方向合理但未闭合（N-01） |

### 3. `serverStreamingRuntime.Run` / `chatSinkAdapter` 与 `handleAIChat`

| 检查项 | 实现核对 | 结论 |
|---|---|---|
| per-round `upCtx`/`roundCancel` | `handleAIChat` `Stream` 闭包（`aichat.go:177-195`）在每轮先取消上一 `roundCancel`、`context.WithTimeout(c, aiStreamTimeout)` 创建 `upCtx`，外层 defer 取消最终 `roundCancel`（`aichat.go:160-166`）；`c` 是 Runtime 传入的 `runCtx`；与旧循环语义一致 | 通过 |
| `PayloadForRound`/`forwardAIStream` 镜像/`WriteRaw`/`!alive` | `aichat.go:173-176` 调 `buildAIChatPayload` 返回 payload/ctxParts；`streaming_runtime.go:82-88` `forwardAIStream(sinkStreamWriter{sink}, reader, sink.Delta)`；`sinkStreamWriter.Write` 调 `WriteRaw` 失败返回 `io.ErrClosedPipe`（`:16-27`）；`chatSinkAdapter.WriteRaw` 用 `io.WriteString(a.w,line)` 并返回 `err==nil`（`streaming_runtime.go:188-194`），与 `sseStreamWriter` 吞错一致；`!alive` 直接返回，保持断连后后台继续（`sse.go:41-52`、`ai.go:1368-1388`） | 通过 |
| `Open`/`Event`/`SSE`/`Delta`/`Done` | `chatSinkAdapter.Open` 调 `openAIChatStream` 并设 `*wroteHeader=true`（`streaming_runtime.go:182-186`）；`Event` `sseWriteEvent`+`run.addEvent`（`:196-200`，不额外 flush）；`SSE` 仅 `sseWriteEvent`（`:202-205`）；`Delta` `run.content.WriteString`+`maybeFlush`（`:207-211`）；`Done` 写 `data: [DONE]\n\n`+`Flush`（`:213-219`）；与设计 V5 `§3.2:139-145,174-177` 一致 | 通过 |
| `ToolRound` 复用 `runAIChatToolRound` | `aichat.go:197-202` 将 `agent.ToolCall` 转 `aiToolCall`，调 `runAIChatToolRound(ctx,w,run,prep.msgs,toolRes,in.Round,in.MaxRounds)` 并回写 `prep.msgs, failures`；`streaming_runtime.go:110-122` 调 `req.ToolRound`、`step.ToolFailures=out.Failures`、`trace` 追加、`toolCallsUsed += len(res.ToolCalls)`；与设计 V5 `§3.2:176` 及旧调用点一致 | 通过 |
| usage 条件/顺序/JSON | `streaming_runtime.go:127-130` `if usageSum.TotalTokens > 0 { sink.Event("usage", usageSum) }` 后 `sink.SSE("trace", trace)`；`chatSinkAdapter.Event` 用 `sseWriteEvent`+`run.addEvent`；`Usage` JSON tag 已补；与旧 `aichat.go:273-277` 条件/顺序一致 | 通过 |
| `Done` 错误路径 | `streaming_runtime.go:131-133` `Done` error 直接返回 `result`（`RunStatus` 初始 `failed`、`ErrMsg` 空、`Opened` 已设置）；`handleAIChat` 置 `runStatus=failed`/`runErrMsg=""`，defer 填默认错误、不调用 `Finish`；与旧 `[DONE]` 写失败提前返回一致 | 通过（Trace 丢失见 I-02） |
| `Finish` 与内容口径 | `ChatRequest.Finish func(context.Context)`（`streaming.go:33-34`）；`streaming_runtime.go:134-145` Done 成功后设 `RunStatus="done"`、`FinalContent`、`Trace`、`Usage` 并调 `req.Finish(ctx)`；`handleAIChat` `Finish` 闭包读 `run.content.String()`（`aichat.go:203-210`），`run.finalContent=res.FinalContent`（`:215`）；符合设计 V5 `§3.2:172-174` | 通过 |
| 结果回填 `runStatus`/`runErrMsg`/`run.finalContent`/`trace` | `handleAIChat:212-220` 设置 `runStatus=res.RunStatus`、`runErrMsg=res.ErrMsg`、`run.finalContent=res.FinalContent`，并把 `res.Trace` 中 `aiTraceStep` 追加到 `trace`；外层 defer（`:109-115`）`run.addEvent("trace", trace)`/`run.flush`/execution recorder；成功路径等价（失败路径 Trace 丢失见 I-02） | 部分通过（I-02） |
| 错误分流（marshal/build/upstream/非 200、502 vs SSE、ErrMsg/DetailMsg、StatusCode/RawErr） | **存在 I-01/N-01 缺陷**：`handleAIChat` 的 `Stream` 闭包对 `StreamError{Kind:"build"}` 仍返回 `ErrKind:"upstream"` 且 `ErrMsg=err.Error()`（`aichat.go:184-190`），导致 build 错误走入 `default` 分支（`:227-233`）而非 `case "build"` 的 `serverError`（`:225-226`），HTTP 500 vs 502、日志和 `runErrMsg` 均错误；`PayloadForRound` 不执行 JSON marshal、`case "marshal"`（`:223-224`）无生产者（见 N-01）；其余非 200/upstream 的 `ErrMsg`/`DetailMsg`/`StatusCode`/`RawErr` 与 `handleAIChat` 分支基本对齐旧实现（`aichat.go:221-244` 对照原 `aichat.go:178-220`） | **不通过（I-01）** |
| `handleAIChat` 外层/defer 回填等价 | 外层 `runStatus/runErrMsg/finalContent` 在 `Run` 返回后赋值；`Run` 成功时 trace 回填；但失败路径 Runtime 不返回 `result.Trace`（仅 `:135-138` 成功后赋值），`handleAIChat` `trace` 为空，defer 丢失已完成轮次 trace（I-02）；`finalContent`/execution recorder 与旧实现成功/失败语义基本一致 | **不通过（I-02）** |
| `Server.agentStreamRT` nil-safe | `server.go:51-52` 新增字段；`streaming_runtime.go:165-170` `agentStreamingRuntime()` 为 nil 时返回临时 `serverStreamingRuntime`；`&Server{}` 安全构造 | 通过 |

### 4. 范围核对

- `git status --short --untracked-files=all`：已跟踪修改为 `CHANGELOG.md`、`internal/agent/runtime.go`、`internal/capability/capability.go`、`internal/server/{aichat.go,capability_providers.go,capability_providers_test.go,server.go}`、`.project-execution/project-management/STAGES.md`；新增为 `internal/agent/streaming.go`、`internal/server/streaming_runtime.go`、`internal/server/streaming_runtime_test.go` 及声明中的治理文档；无其他源码/测试/配置变更。
- 无新迁移/路由/前端/`go.mod`/旧表变更；`internal/capability` 仅 `capability.go` 增 OpenStream/Stream*，无 DB/events/workspace/pipeline/config 修改；S5-3（`ai_sessions` 双轨、`web` Provider）未实施（无相关文件/代码变更）；E2E schema 保持 33（无迁移文件）；`newAIUpstreamRequest` 无残留引用（`grep` 仅 `prep.upstreamURL` 字段仍存在但未被使用，见 N-03）；`CHANGELOG.md` 已补。

---

## 测试证据/命令记录

| # | 命令 | 实际结果 |
|---|---|---|
| 1 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/agent ./internal/capability ./internal/server ./internal/config/... ./internal/events/... ./internal/workspace ./internal/db/... ./internal/pipeline/... ./cmd/workbench -count=1` | **PASS（exit 0）**：agent 0.004s、capability 0.004s、server 29.909s、config 0.013s、events 0.006s、workspace 0.016s、db 6.160s、pipeline 1.215s、cmd 0.222s（时间单位按输出：agent 0.004s） |
| 2 | `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/agent ./internal/capability ./internal/server -run 'TestLLMOpenStreamProvider\|TestServerStreamingRuntime\|TestToolPipeline\|TestApprovalAdapter\|TestAgentRuntime\|TestWorkspaceArtifact' -count=1` | **PASS（exit 0）**：agent 1.021s、capability 1.020s（`[no tests to run]`，该包匹配不到 -run 用例但编译通过）、server 8.017s |
| 3 | `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...` | **PASS（BUILD_EXIT=0）** |
| 4 | `CGO_ENABLED=1 go vet -tags sqlite_fts5 ./...` | **PASS（VET_EXIT=0）** |
| 5 | 临时二进制启动烟测 | **本轮未复跑**；`TEST_REPORT_STREAMING_RUNTIME.md:20` 声称 `/` 200、`/api/userinfo` 401、schema=33，本轮无独立烟测证据；`TEST_REPORT` 命令 1/2 的耗时与本轮基本一致。 |

**测试报告与实际对照**：命令 1~4 实际 PASS，与 `TEST_REPORT_STREAMING_RUNTIME.md:17-19` 一致；但**测试通过不代表实现等价**：新增测试未覆盖 I-01 的真实 `handleAIChat` build/marshal 分支（`TestServerStreamingRuntimeErrors` 用直接构造的 `ChatStream{ErrKind:"build"}`，`streaming_runtime_test.go:195-202`）、未覆盖已开流连接错误（该测试实际用 `recordingSink{openErr}`，`:215-221` 注释与断言不符）、未覆盖工具轮后失败保留 trace（I-02），也未覆盖 `ToolRound` error/`Kind:"pet_chat"`；见 N-04。

**T1~T3 兑现检查**：
- T1：`TestLLMOpenStreamProvider` 覆盖 200 headers/白名单/payload 不变、非 200 StatusText/Snippet/ErrKind、build（invalid JSON）/upstream（closed server）及 fake 补方法；通过；缺 `Headers` 空值/其他头覆盖、refine 非 200 独立断言等小项。
- T2：`TestServerStreamingRuntimeSuccessAndToolRound` 覆盖单轮/usage/trace/Finish，但虽名为 ToolRound 实际 stub 无 `tool_calls`（`:145-166`），真正工具轮由 `TestServerStreamingRuntimeToolRound` 覆盖；`TestServerStreamingRuntimeErrors` 覆盖 Runtime 直接接收 build/non-200/Open 错误/Done 错误，但不覆盖 I-01 的 `handleAIChat` 闭包 build 路径、已开流连接错误、marshal/`ToolRound` error、失败多轮 trace；覆盖有效性不足（N-04）。
- T3：全量命令实际 PASS；S5-3 未实施；`-race`/build/vet PASS；烟测未复跑。

---

## 发现清单

### I-01（BLOCKING，错误分流/兼容）：`handleAIChat` 的 `Stream` 闭包对 build 错误错误标记为 `upstream` 且设置错误 `ErrMsg`，导致 HTTP 500/serverError 路径被走成 502/SSE error

- **证据**：
  - `internal/server/capability_providers.go:239-246`：`json.Marshal`/`http.NewRequestWithContext` 失败返回 `&capability.StreamError{Kind:"build", Err:err}`；`:256-258` `aiClient.Do` 失败返回 `Kind:"upstream"`。
  - `internal/server/aichat.go:184-190`：
    ```go
    if err != nil {
        var se *capability.StreamError
        msg := aiUpstreamFailMsg(runCtx, err)
        if errors.As(err, &se) && se.Kind == "build" {
            msg = err.Error()
        }
        return agent.ChatStream{ErrKind: "upstream", ErrMsg: msg, RawErr: err}, err
    }
    ```
    build 分支仍硬编码 `ErrKind:"upstream"`，且 `ErrMsg` 为 `err.Error()`，不是设计 V5 `§3.2:169` 要求的 `"请求组装失败"`。
  - `internal/server/streaming_runtime.go:48-63` 据 `stream.ErrKind` 设置 `ErrStage/ErrKind`、`UpstreamFail`；`internal/server/aichat.go:221-234` `switch res.ErrStage` 的 `case "build"`（`:225-226`）仅当 `ErrStage=="build"` 才调用 `serverError(ctx,"build ai upstream request failed", res.RawErr)`；当前真实 build 错误 `ErrStage=="upstream"`，落入 `default`（`:227-233`）执行 `slog.Error("ai upstream request failed")` + `writeFailMsg(ctx, 502, CodeInternalError, res.ErrMsg)`，而旧实现 `newAIUpstreamRequest` 失败是 `runErrMsg="请求组装失败"` + `serverError(..., "build ai upstream request failed", err)`（HTTP 500）。
  - `streaming_runtime_test.go:195-202` 的 build 测试直接构造 `agent.ChatStream{ErrKind:"build", ErrMsg:"请求组装失败"}` 返回给 `serverStreamingRuntime.Run`，绕过了 `aichat.go:177-190` 的真实闭包；现有 `aichat_test` 无 build/marshal 错误用例，故测试未暴露。
- **影响**：真实请求构造/序列化错误会向客户端返回错误的 HTTP 状态/信封（502 而非 500）、错误日志文案（`ai upstream request failed` vs `build ai upstream request failed`）以及错误的 `ai_runs.err_msg`（原始 err 文本而非 `"请求组装失败"`）；属于明确兼容/错误处理回归。
- **建议**：`Stream` 闭包应按 `se.Kind` 返回 `ErrKind`（build→`"build"`，upstream→`"upstream"`），build 时 `ErrMsg:"请求组装失败"`；若需区分 `marshal` 见 N-01；增加真实 `handleAIChat` 集成测试（build/marshal/upstream/非 200）断言 HTTP 状态/信封/`ai_runs.err_msg`/日志/SSE error。

### I-02（BLOCKING，trace 丢失）：`serverStreamingRuntime.Run` 仅在 `Done` 成功后设置 `result.Trace`，失败/断连/`Done` 错误早退丢失已完成轮次 trace

- **证据**：
  - `internal/server/streaming_runtime.go:39` 本地 `trace := make([]aiTraceStep,0)`；`result.Trace` 只在 `sink.Done()` 成功后的 `:135-138` 赋值；所有早退分支 `:47-63`（Stream error）、`:65-71`（非 200）、`:87-88`（`!alive`）、`:115-117`（`ToolRound` error）、`:131-132`（`Done` error）都未写 `result.Trace`。
  - `internal/server/aichat.go:216-220` 只从 `res.Trace` 追加 `trace`；外层 defer `aichat.go:109-111` 仅在 `len(trace)>0` 时 `run.addEvent("trace", trace)`；当前注释 `aichat.go:107` 明确“失败的运行也保留已跑过的轮次”。
  - 旧 `handleAIChat` 每轮 `trace = append(trace, step)` 后即使后续轮次失败，defer 仍可写入已跑轮次；新实现不返回 `result.Trace` 会丢失。`TestServerStreamingRuntimeErrors` 仅无多轮/无 trace 场景，未覆盖。
- **影响**：当首轮/前几轮成功（尤其工具轮）后下一轮发生上游/非 200/断连/`Done` 错误时，`ai_runs.events` 丢失 `trace`（以及 SSE 已发送的 trace 与落库不一致）；破坏轨迹/轮询恢复/可观测性兼容。
- **建议**：在每个返回路径返回已收集的 `trace`（或把填充 `result.Trace` 提前到 `trace` 更新后/`Done` 前），并确保 `handleAIChat` 回填/ defer 使用；加测试：工具轮成功后下一轮上游失败/非 200/`Done` 错误时 `result.Trace` 和 `ai_runs.events` 保留已跑 trace。

### N-01（NON-BLOCKING，错误阶段/扩展一致性）：`ErrStage` 扩展未闭合，`marshal` 分支为死代码，`ToolRound` error 未设 `ErrStage`

- **证据**：`internal/agent/streaming.go:64` 增 `ErrStage`，但设计 V5 `§3.2:148-160` 没有 `ErrStage`；`internal/server/aichat.go:173-175` `PayloadForRound` 不执行 `json.Marshal`，实际序列化在 `capability_providers.go:239-241`（返回 `StreamError{Kind:"build"}`），因此 `aichat.go:223-224` `case "marshal"` 永不触发；`streaming_runtime.go:115-117` `ToolRound` error 设 `ErrKind="build"`/`ErrMsg="请求组装失败"` 但未设 `ErrStage`，`handleAIChat` 会走 `default`；`streaming_runtime.go:48-52` `Stream` error 的 `ErrStage=kind` 仅能产生 `build`/`upstream`。
- **影响**：`ErrStage` 作为实现扩展方向合理（需要区分错误来源），但当前设计文档未定义、`marshal` 无法到达、`ToolRound` 错误路由不正确；当前 payload 均由 server 构造、正常可 JSON 序列化，故生产触发概率低，列为非阻断，但应与设计/测试对齐。
- **建议**：在 V5 勘误/设计补充 `ErrStage` 语义，或在 Runtime 中先 `json.Marshal` 校验 payload 并设置 `ErrStage="marshal"`；`ToolRound` error 设置 `ErrStage="build"`（或对应阶段）；补相应测试。

### N-02（NON-BLOCKING，trace 计时）：`DurationMs` 起点后移，不再包含建连/排队时间

- **证据**：`internal/server/streaming_runtime.go:81` `reqStart := time.Now()` 位于 `req.Stream(ctx,payload)`（`aichat.go:183` `openChatStream`/`aiClient.Do`）**返回之后**；`aichat.go:254` `DurationMs` 注释仍为“发出请求 → 流结束（含建连与排队）”。旧实现 `reqStart` 在 `aiClient.Do` 之前（`git diff` 删除的 `aichat.go` 旧循环）。`streamAIChatRefine` `start := time.Now()` 位于 `openChatStream` 之前（`aichat.go:582`），包含 marshal/NewRequest，与旧实现（`start` 在 `newAIUpstreamRequest` 后）也不同。
- **影响**：trace 的 `duration_ms` 观测值偏移（chat 主循环少算建连/排队，自省多算 marshal/NewRequest）；不影响 SSE 文本/正确性，但影响轨迹质量与行为等价。
- **建议**：主循环将 `reqStart` 提前到 `req.Stream` 调用前（或由 adapter 暴露请求开始时间），自省将 `start` 放在请求构造完成后；加 trace 计时断言/回归说明。

### N-03（NON-BLOCKING，契约/清理）：`Kind`、`prep.upstreamURL`、`StreamError.Error()` 细节

- **证据**：`internal/server/aichat.go:170` 恒设 `Kind:"chat"`，即使 `req.Pet` 也应可为 `"pet_chat"`（`internal/agent/streaming.go:24`；当前 Runtime 未使用 Kind，暂无行为影响）；`aichat.go:304,319` `prep.upstreamURL` 在删除 `newAIUpstreamRequest` 后仅赋值未使用；`capability.go:75` `StreamError.Error()` 直接 `e.Err.Error()` 无 nil 保护（仅异常构造风险）。
- **建议**：`Kind` 按 `req.Pet` 设置或明确仅固定 `"chat"`；删除 `prep.upstreamURL`；增加 nil guard（可选）。

### N-04（NON-BLOCKING，测试证据）：新增测试存在命名/断言与真实路径不符及关键故障分支缺口

- **证据**：`streaming_runtime_test.go:215-221` 注释“opened connection error uses ErrMsg (not DetailMsg)”但实际 `recordingSink{openErr: assert.AnError}` 测的是 `ChatSink.Open` 错误（`aichat.go:182-186` 默认恒 nil，非 `Stream` 已开流连接错误），未覆盖 `aichat.go:190/227-233`；`TestServerStreamingRuntimeSuccessAndToolRound` 名称含 ToolRound 但其 `Stream` stub 无 `tool_calls`（`:145-166`，实际单轮）；无真实 `handleAIChat` build/marshal 错误、无 `ToolRound` error、无失败多轮 trace 断言；`TEST_REPORT_STREAMING_RUNTIME.md:24-25` 的覆盖声明超出实际断言。
- **建议**：修复 I-01/I-02 后增补 `handleAIChat` 集成测试（build/marshal/upstream/非 200、已开流错误、工具轮后失败 trace、`Done` 错误、`Open` 错误），修正测试注释/命名与 `TEST_REPORT` 覆盖说明。

---

## 结论与验收建议

- **整体结论**：**FAIL**。
  - **I-01（BLOCKING）**：`aichat.go:177-190` 的 `Stream` 闭包把 build 错误标为 `ErrKind:"upstream"` 且 `ErrMsg=err.Error()`，导致真实 build/marshal 错误走 502/writeFailMsg 而非 500/serverError/`runErrMsg="请求组装失败"`，与设计 V5 及原实现不等价；测试绕过真实闭包。
  - **I-02（BLOCKING）**：`streaming_runtime.go:134-138` 仅成功路径回填 `result.Trace`，所有早退路径丢失已完成的 `trace`，`handleAIChat` 外层 defer 无法保留失败运行轨迹，违反 `aichat.go:107` 既有语义与设计 V5 回填要求。
  - N-01~N-04 为 NON-BLOCKING 改进项（`ErrStage`/marshal 死分支、`DurationMs`、`Kind`/清理、测试覆盖）。
- **验收建议**：**暂不验收、不可 commit/push**。要求 Implementer 修复 `I-01`/`I-02`、补齐相应集成测试并重跑本轮全部指定命令（全量、`-race`、build、vet、烟测），更新 `IMPLEMENTATION_REPORT`/`TEST_REPORT` 后提交第 2 轮独立实施复审；建议同时处理 N-01~N-04。**本审查结论不代表用户验收、批准或提交/发布授权。**
- **声明**：本次仅静态审查与只读复跑（命令结果见上；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件 `IMPLEMENTATION_REVIEW_STREAMING_RUNTIME.md`）。
