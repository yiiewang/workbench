# 流式 Runtime 与 LLM 流式能力（P1-S5-2）详细设计 V1 独立设计审查报告

## 首屏摘要（面向人）

- **一句话结论**：**FAIL**。设计 V1 的 `internal/agent` `StreamingRuntime`/`ChatSink` DTO 本身零内部依赖、方向可理解，但 **S5-2B 的 `ToolInvoke` 与 `runAIChatToolRound` 归属直接矛盾，错误/结果契约（`Stream` error、`aiUpstreamFailMsg`、`UpstreamFail`、HTTP 502 vs SSE error、`runStatus`/`Finish`）及 `ChatSink.Event`/trace/usage 双写归属未定义**；**S5-2A 的 `OpenStream` 状态文案/请求构造错误与头映射缺口会使主循环/自省行为无法逐项保持**；**S5-2C 的双轨校验映射与现 schema 不符且明确写着「实施前先确认」，web/mcp Provider 与现有 capability/config/alias 接口不匹配且无文件边界/权限保障**。共 7 项 BLOCKING，当前不可进入任何切片的实施授权。
- **当前状态**：`DEL-176` 第 1 轮独立设计审查完成（仅静态只读核对；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；`DEL-175` V1 待修订。
- **用户需要做什么**：要求 Designer 修订为 V2 后再审查；在 V2 中先关闭 B-01~B-07（或明确把 S5-2C 拆出本设计/本阶段并同步 Manifest、验收与文件边界），再按切片分别申请实施授权。
- **关键要点**：
  1. **B-01（S5-2B）**：`ChatRequest.ToolInvoke(ctx, call) any` 是 per-call 回调（设计 `§3.2:94-95`），但 `§3.2:140` 又说「调用 `runAIChatToolRound` 等价封装」，而 `runAIChatToolRound` 是 per-round 函数（`aichat.go:551-599`），负责 assistant 消息追加、`assistant.message` 执行事件、整轮 `tool_call`/`tool_result` SSE 与 execution 事件、`failures` 计数、tool 消息追加、`run.flush` 和上限 system 提示；两者无法同时成立，必须定义谁负责消息/事件/失败计数/审批适配。
  2. **B-02（S5-2B）**：`ChatRequest.Stream` 返回 error 时，「`aiUpstreamFailMsg` 由 runtime 还是 adapter 计算」在 `§3.2:136` 自相矛盾（`ChatStream` 无 ErrMsg 字段，`aiUpstreamFailMsg` 是 server 函数且需要父 `runCtx`，不是返回给 Runtime 的 `ChatStream` 字段）；`§3.2:142` 把 `err` 说成 `UpstreamFail`（类型混淆）；`Run` 返回 `(ChatRunResult,error)` 的 `RunStatus`/`ErrMsg`/`serverError` vs HTTP 502/SSE error/`runStatus`/`Finish` 关系未定义。
  3. **B-03（S5-2B）**：`ChatSink.Event` 注释 `emitRunEvent + run.addEvent`（`§3.2:111`）与正文「`emitRunEvent` 内部已 `run.addEvent`」（`:132`）矛盾；`run.emit` 会立即 `addEvent`+`flush`+SSE（`ai.go:86-91`），而当前 usage/trace 是 `sseWriteEvent` 后 `addEvent`/defer 加 trace（`aichat.go:270-281,107-115`），按 `§3.2:141` 调用 `sink.Event("usage"/"trace")` 会造成事件顺序/快照重复或变化；`ChatRunResult.Usage` 使用无 JSON tag 的 `agent.Usage`（`internal/agent/runtime.go:20-25`），与 SSE 当前 `aiUsage` 的 snake_case 字段（`ai.go:1284-1288`）不一致，直接发出会改变前端 `usage` 协议；`Finish` 的 content（`FinalContent` vs `run.content.String()`）与 `runStatus`/Done error 路径未定义。
  4. **B-04（S5-2B）**：自省 `streamAIChatRefine` 是否纳入 S5-2B 未定：`§2:45` 说「可复用 ChatSink 或保留 server 辅助（按切片验收）」，`§3.2:87` 的 `Kind` 却含 `"refine"`，`§5:162` 写「自省（若纳入）」，而 `§3.2` 的 `ChatSink` 没有 `refine`/`refine_delta`/`discardStreamWriter` 能力；同时 `§1.1:27` 又说 `handleAIChat` 只保留校验/初始化/defer/适配，不能同时既保留 server 分支又把 `handleAIChat` 做薄。
  5. **B-05（S5-2A）**：`StreamResponse.StatusText` 未定义为 `resp.Status`（含 `"400 Bad Request"`）还是 `http.StatusText`，但设计声称保持 `"上游返回 "+resp.Status` / `"upstream %s: %s"`（`§3.1:80` vs `aichat.go:212-213,646`）；`OpenStream` 把 `http.NewRequestWithContext` 错误（当前主循环按 `"请求组装失败"`+`serverError`，`aichat.go:186-190`）与 `aiClient.Do` 错误（当前按 `aiUpstreamFailMsg`+502/SSE error，`aichat.go:194-205`）合并为同一 error 返回，无法分流；`Headers` 中 `X-QA-Id`/`X-Session-Id` 的填充、空值省略及可覆盖基础头未定义；`streamAIChatRefine` 的非 200 `/ 错误` 转换及 `opened` 语义未逐项规定（`aichat.go:634-647`）。
  6. **B-06（S5-2C）**：双轨校验把 `executions.session_id` 当作与 `ai_sessions` 的关联键，但 `executions.session_id` 是前端字符串 `req.SessionId`（`aichat.go:93`，schema `000032` 中 TEXT），`ai_sessions.id`/`ai_session_messages.session_id` 是 INTEGER（`000004_ai_sessions.up.sql:15-28`）；实际只有 `executions.run_id → ai_runs.id → ai_runs.db_session_id → ai_sessions.id` 路径（`ai_runs.go:14-36`、`aichat.go:80-94`），且 `events.Service.Messages` 含 assistant toolCalls/tool 消息（`events/derive.go:17-66`）而 `ai_session_messages` 是前端 UI 行（`client_msg_id`/`extras`/无 run 标记、可 truncate/regenerate），设计还明写「实施前先确认等价口径」+ 未定义的「按 run 窗口比对」；T3 不可执行。
  7. **B-07（S5-2C）**：`web/mcp` Provider 说「通过 `capability.MCP` 查找带 `web.search` 能力的只读 MCP 工具并 `Call`」，但 `capability.MCPTool` 没有 `Capabilities` 字段、`MCP` 接口没有枚举 server 方法（`capability.go:123-138`），`web.search` 能力实际在 server `normalizeTool` 中按名字补（`tool_registry.go:109-123`）；`CapabilitiesConfig`/`capability_wiring.go` 没有 `Web` 默认/解析/注册（`config.go:34-60`、`capability_wiring.go:10-74`），而设计又说 S5-2C 文件边界另定、`internal/config` 不改；`web_search` 别名当前走 `toolCatalog`（`aitool_alias.go:29-63`），改为 Provider 消费后如何保持具体工具名/审批策略未定义。
- **非阻断**：`OpenStream` 不改 payload 与 `Round` 的差异需显式写明（N-01）；S4 fake LLM 仅 `capability_providers_test.go:285-298` 需补 `OpenStream`，设计未列文件/返回语义（N-02）；`ChatSink.Open`/`Done` 错误与 `PayloadForRound`/`Trace` 的 `any` 类型细节（N-03）；T1~T4 断言缺口（N-04）。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-176` |
| Stage | `2026-12-28_streaming-runtime` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-28 |
| 文档类型 | `DESIGN_REVIEW` |
| 审查对象 | `DEL-175` 流式 Runtime 与 LLM 流式能力（P1-S5-2）详细设计 V1 |
| 前序决策 | `DEL-174` / `DEC-20261228-009`（详细设计启动） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer，未参与 P1-S5-2 设计或实施；仅依据只读设计/治理文档、现状源码与只读命令独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或实施授权。 |
| 本轮结论 | **FAIL**（7 项 BLOCKING：B-01~B-07；4 项 NON-BLOCKING：N-01~N-04） |

---

## 审查对象版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-28_streaming-runtime/MANIFEST.md` | V1（`DEL-175` V1 SUBMITTED；`DEL-176` 未登记） |
| 详细设计（受审） | `/data/workspace/workbench/.project-execution/stages/2026-12-28_streaming-runtime/design/DESIGN_STREAMING_RUNTIME.md` | `DEL-175` V1（179 行） |
| 启动决策 | `.../decisions/DECISION_RECORD_STREAMING_RUNTIME_DESIGN_SCOPE.md` | `DEL-174` / `DEC-20261228-009` |
| 上游基线 | `/data/workspace/workbench/.project-execution/stages/2026-12-28_agent-runtime/baseline/BASELINE_AGENT_RUNTIME_V1.md` | `BASELINE-AGENT-RUNTIME-V1`（S5-1，FROZEN；将 `ai_sessions` 双轨/web 延后到 S5-2） |
| 当前源码基线 | git `HEAD` = `85935cb`；工作区仅既有治理改动及本阶段未跟踪文档 | 只读 |
| 重点核对源码 | `internal/capability/{capability.go,registry.go,registry_test.go}`、`internal/server/{capability_providers.go,capability_wiring.go,aichat.go,ai.go,sse.go,tool_pipeline.go,approval_adapter.go,agent_runtime.go,aitool_alias.go,aitools_mcp.go,tool_registry.go}`、`internal/agent/*`、`internal/events/{events.go,derive.go}`、`internal/db/{ai_sessions.go,ai_runs.go,execution_events.go}`、迁移 `000004/000030/000032`、相关测试 | 只读 |

---

## 方法与限制

1. **只读静态对照**：逐项比对设计 `§1~§8` 与现实现（`handleAIChat`/`streamAIChatRefine`/`forwardAIStream`/`runAIChatToolRound`/`aiRunState.emit`/`openai_compat` Provider/`capability_wiring`/`aitool_alias`/`events.DeriveMessages`/DB schema）。
2. **只读命令**：`ls`、`git status --short --untracked-files=all`、`git rev-parse --short HEAD`、`sed`/`grep`；未运行测试/构建（设计未实施，无可验证实现），未修改任何文件。
3. **限制**：设计尚未实施，结论针对 V1 设计文本的正确性、可实现性、行为/权限/协议等价与验收可验证性；不验证未来运行结果。部分 S5-2C 细节设计已自行标注「后续单独授权/验收」；即使按切片延后，当前 V1 仍把 S5-2C 写入目标、T3 与 Manifest，故必须明确拆出或补齐设计，不能以模糊表述进入授权。

---

## 设计核对摘要（按切片）

### S5-2A 事实核对

- **已正确**：`StreamRequest` 包含 `Gateway/Payload/Headers`，`OpenStream` 使用 `normalizeAIEndpoint(req.Gateway.BaseURL)` 与 `aiClient.Do`，200 返回 `Body`，非 200 用 `io.LimitReader(resp.Body,1024)` + 关闭 + `Snippet` TrimSpace（`§3.1:55-76` 对照 `aichat.go:508-525,178-220,634-647`）；`X-Model-Request-Id` 每次新 UUID；payload 不改写与当前主循环/自省直接发送 `buildAIChatPayload` 的行为方向一致（当前两路径本来就不经过 `Round`，见 `aichat.go:178-186,621-634`）。
- **仍不充分/需修正**：`StatusText` 语义、请求构造 vs 连接错误分流、`X-QA-Id`/`X-Session-Id` 在 `Headers` 的填充与空值/覆盖规则、自省非 200 转 error 的逐字契约、主循环与自省 `runErrMsg` 差异未定义 → **B-05**。`buildAIChatPayload` 实际只按全局 `s.cfg.AI.Chat.Thinking` 写 `chat_template_kwargs`（`aichat.go:471-473`），无 `_thinking`，而 `Round` 会消费 `_thinking`/`Gateway.Thinking`（`capability_providers.go:171-191`）；`OpenStream` 不改写是保留当前流式路径行为，但设计必须显式写明 `Gateway.Thinking` 在 OpenStream 不生效、否则与 `Round` 语义混淆 → **N-01**。
- **fake LLM**：全仓库检索仅 `internal/server/capability_providers_test.go:285-298` 的 `fakeLLMProvider` 实现 `capability.LLM`（`registry_test.go` 只有 `wrongImpl`，没有 LLM fake）；设计 `§3.1:77` 的「S4 已有单测 fake 需同步补方法」方向正确，但未列文件、`OpenStream` 应返回的 `Status/Body` 语义及 fake 注入路径 → **N-02**。

### S5-2B 事实核对

- `ChatRequest/ChatSink/ChatStream/ChatRunResult/StreamingRuntime` 字段均只使用标准库与 `internal/agent` 同包 DTO，零 `server/iris/capability` 内部依赖，方向可成立（`§3.2:85-129`）。
- 但 `ToolInvoke` 与 `runAIChatToolRound` 冲突（**B-01**）；`Stream` error/`aiUpstreamFailMsg`/`UpstreamFail`/HTTP vs SSE/serverError/`Finish`/`runStatus` 未定义（**B-02**）；`ChatSink.Event`、`run.emit`、trace/usage JSON 与 defer 归属冲突（**B-03**）；自省 `refine` 是否纳入不明确、`handleAIChat` 变薄与保留自省分支矛盾（**B-04**）。
- 另：`ChatSink.WriteRaw`/`Delta` 对 `forwardAIStream` 的 `err==nil` 语义与当前 `sseStreamWriter` 吞写失败的设计（`sse.go:41-52`、`aichat.go:232-238`）基本可映射；`ChatSink.Open` 可包 `openAIChatStream`；`!alive` 当前只有 `forwardAIStream` 内部返回（`ai.go:1368-1389`），`WriteRaw` 需明确返回 `err==nil` 而非 `sseStreamWriter.alive`，否则会改变断连后继续运行语义（归入 **B-03/N-03**）。

### S5-2C 事实核对

- **双轨校验不可判定且键错误**（**B-06**）：现 schema `executions.session_id` = 前端 `req.SessionId` 字符串（`aichat.go:93`；`000032_execution_events.up.sql:11`），`ai_sessions.id`/`ai_session_messages.session_id` 为整数（`000004_ai_sessions.up.sql:3-28`）；`ai_runs` 才有 `db_session_id`（`000030_ai_runs_session.up.sql:3`，`ai_runs.go:19-36`）。`executions` 与 `ai_sessions` 不直接关联；需 `run_id` 连接 `ai_runs.id` 再取 `db_session_id`；`events.Service.Messages` 按 execution 重建 assistant/tool 消息（`events/derive.go:17-66`），而 `ai_session_messages` 是前端消息行（`client_msg_id/role/content/extras`，`ai_sessions.go:33-48`），无 execution/run 标记，前端可 `truncateAfter` regenerate（`ai_sessions.go:225-238`）且写入与执行完成存在时序差；设计的「按 run 窗口比对增量消息」没有定义时间/ID 窗口和归一化规则，T3 无法断言。
- **web/mcp 与别名不可按现状接口实现**（**B-07**）：见首屏第 7 点；`capability.Web` 已定义 `Search/Fetch`（`capability.go:191-216`）但无 server/tool 选择、无 MCP 能力发现；`CapabilitiesConfig` 仅 FS/LLM/MCP/Notify/Store（`config.go:34-60`），`capability_wiring.go:10-74` 无 Web 默认/解析/注册，S4 注释明确「web 无默认，S4 仅预留接口」；设计未给 S5-2C 文件边界与权限/别名映射验证方案。

### 范围/验收核对摘要

- 设计声明不改迁移/路由/前端/依赖/旧表、E2E schema=33，方向符合；但 S5-2C 既被写入 `§1.1:28`、T3 `§5:163`、Manifest「三个切片」，又在 `§3.3:148` 写「单独设计与验收」、`§4:154` 写「文件边界后续单独登记」，验收边界不清（**B-07/N-04**）。
- T1~T4 断言存在「目标超出断言」：T1 未覆盖 `StatusText` 精确值/请求构造错误 vs 连接错误/`X-QA-Id` 空值/非 200 body 关闭/refine 非 200；T2 对自省写「若纳入」，未覆盖 `usage` JSON 形状、`ai_runs.events` 快照/节流、`trace` defer、`Finish` content/context、`Done` 写错误、`runStatus` 映射；T3 依赖未定义的映射与 Provider 行为；T4 命令含省略号且未明确 fake 注入/烟测断言（**N-04**）。

---

## 发现清单

### B-01（BLOCKING，S5-2B）`ToolInvoke` per-call 契约与 `runAIChatToolRound` per-round 语义/事件/failures 归属矛盾

- **证据**：
  - 设计 `§3.2:94-95`：`ToolInvoke func(ctx context.Context, call ToolCall) any`；`§3.2:140`：「工具轮（...）：`ToolInvoke(ctx, call)` 经 S5-1 interactive 管线，统计 failures，`sink.Event("tool_call"/"tool_result")` 已由 `runAIChatToolRound` 外层或适配层保持（设计：**S5-2B 调用 `runAIChatToolRound` 等价封装**，不复制 SSE/执行事件逻辑）」；`§4:153` 只提把 `runToolWithApprovalWithApprover` 移为生产 helper。
  - 现 `runAIChatToolRound`（`internal/server/aichat.go:551-599`）是整轮函数：追加 sanitized assistant 消息（`:552-553`）、发 `assistant.message` execution 事件（`:554-561`）、遍历 `res.ToolCalls` 发 `tool_call` SSE/执行事件（`:564-573`）、调 `runToolWithApproval`（`:574`）、统计 `failures`（`:576-578`）、发 `tool_result` SSE/执行事件（`:584-589`）、追加 tool 消息（`:590-591`）、`run.flush("running")`（`:593`）、追加轮次上限 system 提示（`:595-597`）；返回 `(msgs, failures)`。
  - `ChatSink` 只有 `Event/WriteRaw/Delta/...`（`§3.2:108-114`），没有 execution recorder 事件接口；`ChatRequest` 没有 `res.ToolCalls`/`msgs`/`round/maxRounds` 的轮级回调。
- **影响**：按 `ToolInvoke` 逐 call 调 `runAIChatToolRound` 会产生重复 assistant 操作/错误 tool 消息或缺失事件；若适配器只调 `runToolWithApproval`（S5-1 interactive 管线），则会丢失 `assistant.message`/`tool.call`/`tool.result` 执行事件及 `failures`/`run.flush`/上限提示；Runtime 也无法从 `any` 结果可靠计数 failures；S5-2B 的 SSE/execution 事件/轨迹 `ToolFailures`/tool 消息行为等价不可实现、不可验收。
- **建议**：二选一并写清契约：(a) Runtime 调轮级 `ToolRound`（输入 calls、round/maxRounds、消息状态，返回新 msgs/failures，事件由适配器统一按现 `runAIChatToolRound` 顺序发）；或 (b) 保持 per-call `ToolInvoke`，明确自己执行 assistant 消息/执行事件/tool_call/tool_result/failures/上限提示/`run.flush` 的唯一归属，并定义 `ToolInvoke` 的 `ctx`（当前 `runToolWithApproval` 需 `iris.Context`）和失败表示；同步 T2 断言（事件顺序、execution events、failures、消息内容）。

### B-02（BLOCKING，S5-2B）`Stream` error、`aiUpstreamFailMsg`、`UpstreamFail`、HTTP 502/SSE error、`serverError` 与 `Finish`/`runStatus` 契约未定义且自相矛盾

- **证据**：
  - 设计 `§3.2:92-97` `Stream` 返回 `(ChatStream, error)`、`Finish`；`§3.2:101-106` `ChatStream` 仅 `StatusCode/StatusText/Snippet/Body`，**没有 error/ErrMsg 字段**；`§3.2:116-129` `ChatRunResult{Opened, RunStatus, ErrMsg, UpstreamFail, FinalContent, Trace, Usage}`，`Run` 返回 `(ChatRunResult, error)`。
  - `§3.2:135-142`：`Stream` error → `ErrMsg = aiUpstreamFailMsg(runCtx, err)`「由 server 适配器在回调中计算并塞入 `ChatStream` 或结果字段」；非 200 → `ErrMsg="上游返回 "+StatusText`、message `"upstream %s: %s"`；按 `Opened` 决定 HTTP 502/`sink.Event("error",...)`；随后 `:142` 写「若 `err` 为 `UpstreamFail` 且未开流... `serverError(ctx,"marshal ai payload failed"/"build ai upstream request failed", err)`」——把 `error` 写成 `UpstreamFail` 字段，且未说明 `Run` 的 `error` 返回值在各类失败下是什么。
  - 现实现分裂：`aiUpstreamFailMsg(runCtx, err)`（`aichat.go:27-35`）是 server 函数，依赖 **父 `runCtx`**（不是 per-round `upCtx`，否则 `upCtx.Err()!=nil` 会误判「对话运行超时」）；主循环 `json.Marshal`/`newAIUpstreamRequest` 错误走 `runErrMsg="请求组装失败"` + `serverError("marshal ai payload failed"/"build ai upstream request failed", err)`（`aichat.go:178-191`）；`aiClient.Do` 错误走 `aiUpstreamFailMsg`，已开流 `emitRunEvent("error", {"msg":runErrMsg})`，未开流 `slog.Error`+`writeFailMsg(502,CodeInternalError,runErrMsg)`（`:194-205`）；非 200 先用 `resp.Status` 生成 `msg`、写 `runErrMsg="上游返回 "+resp.Status`、记 `slog.Error("ai upstream error","status",resp.StatusCode,...)`，再按 `wroteHeader` 选 SSE error/502（`:209-220`）；自省分支的错误映射另有 `aerr`/`opened` 规则（`:147-157`、`:634-647`）。
- **影响**：`internal/agent` 无法调用 server `aiUpstreamFailMsg`；Runtime 不知道父 `runCtx` 与 `upCtx` 区别；`UpstreamFail`/`RunStatus`/`ErrMsg`/returned error 四者关系不明会让 HTTP 502 信封、SSE error、`run.err_msg`、`slog`、execution recorder 状态出现不一致；`serverError` 需要原始 `err`（而 `ChatRunResult` 无 cause/错误分类）；`Finish` 在失败/`Done` 错误/`runStatus` 赋值前后是否调用未定义。
- **建议**：定义明确的结果/错误分类（如 `StreamFailureKind` 或 typed error：请求构造/Dial/非 200/运行 ctx 超时/空草稿等），规定每个分支由谁计算 `aiUpstreamFailMsg`（adapter 捕获父 `runCtx` 并返回已计算 ErrMsg 或 Runtime 接收回调）、`Run` 何时返回 `error`、`RunStatus`/`ErrMsg`/`UpstreamFail` 与 handleAIChat `runStatus`/`runErrMsg`/defer/`Finish` 的精确映射，并列出主循环/自省/非 200/已开流/未开流的逐项测试矩阵。

### B-03（BLOCKING，S5-2B）`ChatSink.Event`/trace/usage/defer 归属与 `agent.Usage` JSON 形状冲突

- **证据**：
  - 设计 `§3.2:108-114` `ChatSink.Event(name,data) error // emitRunEvent + run.addEvent`，但 `§3.2:132` 又写「`Event` 调 `s.emitRunEvent(w, run, name, data)`（内部已 `run.addEvent`）」；`run.emit`（`internal/server/ai.go:86-91`）执行 `addEvent`→`lastFlush=now`→`flush("running")`→`sseWriteEvent`，而 `sseWriteEvent`（`sse.go:124-132`）不写 `run.events`/不落库。
  - 当前主循环最终：`sseWriteEvent(w,"usage",usageSum); run.addEvent("usage",usageSum)`（不立即 flush），`sseWriteEvent(w,"trace",trace)` 后仅由 defer `run.addEvent("trace",trace)` + `run.flush`（`aichat.go:270-281,107-115`）；设计 `§3.2:141` 却让最终轮 `sink.Event("usage"/"trace")`，若 `Event` 按 `emitRunEvent` 会改变顺序/立即 flush，若按注释再 `run.addEvent` 会重复事件；`handleAIChat` 保留 defer trace 与 `ChatRunResult.Trace` 的归属未定义。
  - **JSON 协议**：`ChatRunResult.Usage` 使用 `agent.Usage`（`internal/agent/runtime.go:20-25` 字段无 tag），现 SSE `usage` 使用 `aiUsage`（`internal/server/ai.go:1284-1288`）字段为 `prompt_tokens`/`completion_tokens`/`total_tokens`；若 Runtime/适配层直接把 `agent.Usage` 写入 `sseWriteEvent`/`run.addEvent`，前端/既有测试看到的 JSON 会变成 `PromptTokens` 等，破坏 `SSE 协议零变化`。
  - `Finish(ctx, content string)`（`§3.2:96-97,141`）未说明 `content` 是 `ChatRunResult.FinalContent` 还是 `run.content.String()`；当前主循环 `asyncExtractMemories` 用 `run.content.String()`（累计各轮 delta，`aichat.go:283-289`），且有工具轮中间 content 时两者可能不同；`Done()` 写 `[DONE]` 失败当前会提前 return（`aichat.go:278-280`、自省 `707-709`），设计未规定 `Done` error 时是否仍 `RunStatus="done"`/`Finish`/`runStatus` 映射；`run.finalContent` 由谁赋值亦未写。
- **影响**：`ai_runs.events` 快照会出现重复/顺序变化/额外 running flush，`trace`/`usage` SSE 字段名或顺序可能改变（前端兼容风险）；记忆抽取内容/时机可能变化；`[DONE]` 写失败时 run 终态与执行状态可能不一致。
- **建议**：统一定义 `ChatSink.Event` 单一行为（建议只调 `emitRunEvent`，删去注释中的 `+ run.addEvent`）或拆出 `EmitSSE`/`RecordEvent`；明确 usage/trace 在 `handleAIChat` 与 Runtime 的唯一写入点/顺序/是否 flush；明确 `agent.Usage` 的 SSE 序列化转换（或给 `agent.Usage` 加 snake_case tag 并确认不影响 S5-1）；明确 `Finish` 的 `content` 取值、`Done` 错误传播、`runStatus`/`finalContent` 映射，并加 T2 断言。

### B-04（BLOCKING，S5-2B）自省 `streamAIChatRefine` 是否纳入 S5-2B 未定义，`handleAIChat`「变薄」与保留自省分支矛盾

- **证据**：
  - 设计 `§1.1:27`：「`handleAIChat` 只做请求校验、run/execution 初始化、defer 收尾与 sink/executor 适配」；`§3.2:87` `ChatRequest.Kind` 注释含 `"refine"`；但 `§2:45` 写「S5-2B 可复用 `ChatSink` 或保留 server 辅助（按切片验收）」；`§3.2:133-143` 只描述主循环，`ChatSink` 无 `refine`/`refine_delta`/`discardStreamWriter` 能力；`§5:162` T2 写「自省（若纳入）」。
  - 现 `handleAIChat` 有独立 `req.Reasoning && !prep.toolsOn` 分支（`aichat.go:143-160`），调用 `streamAIChatRefine`（`aichat.go:613-720`）：草稿轮用 `discardStreamWriter` 吞原流、只发 `refine_delta`（`:659-672`），最终轮写 `run.content`，有 `refine` 事件、空草稿错误 `"empty draft in refine round %d"`（`:696-698`）、trace、usage、`[DONE]`、`run.finalContent=current`、用 `upCtx` 触发记忆抽取（`:702-718`），并依赖单一 `upCtx` timeout（`:145-147,634-639`）。
- **影响**：若自省留在 `handleAIChat`，则 `handleAIChat` 不是设计所说的薄适配，`serverStreamingRuntime` 只覆盖普通主循环，S5-2B 验收范围/文件边界不清；若自省迁入 Runtime，`ChatSink`/`ChatRequest` 没有草稿/`refine_delta`/discard 流/`upCtx` 契约，行为等价无法实现，T2「若纳入」无法客观验收。
- **建议**：明确二选一：将自省明确列为 S5-2B **非目标**并保留 `handleAIChat` 的 `req.Reasoning && !prep.toolsOn` 分支（相应修改 `§1.1:27`、`§3.2` 边界/T2 描述）；或将自省纳入并为 `ChatRequest`/`ChatSink` 增加草稿/refine 事件、discard 输出、upCtx/trace/usage/错误映射及 T2 断言。同步文件边界。

### B-05（BLOCKING，S5-2A）`OpenStream` 的 `StatusText`、请求构造/连接错误分流、trace headers 与自省非 200 契约不足以逐项保持

- **证据**：
  - 设计 `§3.1:62-76` 定义 `StreamResponse{StatusCode, StatusText, Snippet, Body}` 与 headers（基础头后「再拷贝 `req.Headers`」）；`§3.1:79-80` 声称保留 `json.Marshal`/`runErrMsg` 并由 `OpenStream` 承接 `newAIUpstreamRequest`+`aiClient.Do`+非 200 snippet，且「`OpenStream` 返回 error（建连失败）与 `StatusCode != 200` 的分流/文案逐字保持（`aiUpstreamFailMsg`、`"上游返回 "+resp.Status`、`"upstream %s: %s"`、HTTP 502 vs SSE error）」。
  - 现 `resp.Status` 是含状态码的完整字符串（如 `"500 Internal Server Error"`），`handleAIChat` 用它拼 `runErrMsg = "上游返回 " + resp.Status` 与 `fmt.Sprintf("upstream %s: %s", resp.Status, strings.TrimSpace(snippet))`（`aichat.go:212-213`），`streamAIChatRefine` 用 `fmt.Errorf("upstream %s: %s", resp.Status, ...)`（`:646`）；设计没有规定 `StatusText` 必须等于 `resp.Status`（若取 `http.StatusText`/`StatusCode` 会丢 `"500 "` 前缀，既有 `TestHandleAIChat_UpstreamErrorReason` 期望 `"上游返回 500"` 与 `"upstream 500"`）。`newAIUpstreamRequest` 仅非空时设 `X-QA-Id`/`X-Session-Id`（`aichat.go:518-524`），设计未规定 `Headers` 由谁填、空值是否省略、copy 覆盖基础头的顺序及是否允许覆盖 `Authorization`/`X-Model-Request-Id`。
  - 现 `json.Marshal`/`newAIUpstreamRequest` 失败走 `runErrMsg="请求组装失败"` + `serverError("marshal ai payload failed"/"build ai upstream request failed", err)`（`aichat.go:178-191`）；`aiClient.Do` 失败走 `aiUpstreamFailMsg` + HTTP 502/SSE error（`:194-205`）；`OpenStream` 把 `http.NewRequestWithContext` 与 `aiClient.Do` 都折成同一种 Go error（`§3.1:76`），`§3.2:136` 又统称 `Stream` error→`aiUpstreamFailMsg`/UpstreamFail，无法区分当前两种行为；自省分支 `streamAIChatRefine` 当前把非 200 直接返回 `fmt.Errorf("upstream ...")` 且由 `handleAIChat` 映射（`aichat.go:643-647,147-157`），设计未给出 `StreamResponse` 非 200 在自省路径的转换。
- **影响**：`run.err_msg`、HTTP 502 信封 detail、SSE error msg、`slog` 字段、自省错误文本可能变化；新增 T1 只有「非 200 返回 snippet/状态码」无法验证 `StatusText`/request-build 错误；header 透传/覆盖可能破坏上游鉴权/追踪契约。
- **建议**：在 `StreamResponse`/契约中明确 `StatusText = resp.Status`（保留完整状态行）及 `StatusCode` 语义；增加可区分请求构造失败、连接受限/超时、非 200 的结果或错误类型，并给出主循环/自省逐分支映射表；明确 `Headers` 的来源（`req.QAId`/`SessionId` 非空才写）、与基础头的覆盖顺序及禁止覆盖鉴权/请求 ID；在 T1/T8 增加这些断言与既有 `TestHandleAIChat_UpstreamErrorReason`/自省错误用例。

### B-06（BLOCKING，S5-2C）双轨校验的 `executions.session_id` 映射不准确且校验口径/时间窗口未定义，T3 不可验证

- **证据**：
  - 设计 `§3.3:147`：「针对带 `DBSessionID` 的 chat execution，`events.Service.Messages(ctx, execution.ID)` 与 `ai_session_messages` 读取结果... 映射关系：`executions.session_id` 与 `ai_sessions` 的关联需按现 `CreateAIRun`/`UpsertAISessionMessages` 实际键核对（实施前先确认等价口径，无法一一映射时退化为按 run 窗口比对增量消息）」。
  - 实际：`handleAIChat` 以 `SessionID: req.SessionId` 建 execution（`aichat.go:91-94`；`executions.session_id` 是 `TEXT`，`internal/db/migrations/000032_execution_events.up.sql:11`），`DBSessionID` 只写入 `ai_runs.db_session_id`（`aichat.go:80`、`ai_runs.go:19-36`、`000030_ai_runs_session.up.sql:3`）；`ai_sessions.id`/`ai_session_messages.session_id` 是 `INTEGER`（`000004_ai_sessions.up.sql:3-28`）。正确路径只能先由 `executions.run_id → ai_runs.id` 取 `db_session_id` 再关联 `ai_sessions.id`，且 `db_session_id=0` 时无映射。
  - 消息形状/语义不一致：`events.Service.Messages` 由 execution events 重建 `user/assistant(含 ToolCalls)/tool(含 ToolCallID，content=canonical JSON)`（`internal/events/derive.go:17-66`）；`ai_session_messages` 是前端 `clientMsgId/role/content/extras` 行（`ai_sessions.go:33-48`），通过 `handleAISessionMessagesUpsert` 写入（`ai.go:428-442`），无 run/execution 标识，支持 `truncateAfter` regenerate（`ai_sessions.go:225-238`），且前端写入与执行完成时序可能不一致；方案未定义比较范围（仅本次 run vs 整个 session）、归一化（toolCalls/tool 行/extras/顺序/空值）、异步写入等待/重试、events 禁用/无 DBSessionID 行为；所谓「按 run 窗口比对增量消息」没有窗口键/边界定义。
- **影响**：按 V1 实现会出现大量误报/漏报；`T3` 的「一致/差异告警」没有可执行断言与夹具；无法证明双轨校验正确性/兼容性。
- **建议**：明确关联 SQL/键（`executions.run_id → ai_runs.db_session_id → ai_sessions.id`）与无映射情况；定义对比的唯一范围/时间窗口（如按 run 的 execution events 与前端在该 run 后写入的消息版本/游标）、字段归一化及预期差异分类（用户编辑/regenerate/工具消息不落 UI 等）；给出确定性 fixture/测试步骤；若无法定义，应将 S5-2C 的双轨对比明确排除出本设计/验收，另立详细设计与授权。

### B-07（BLOCKING，S5-2C）`web/mcp` Provider 与 `web_search` 别名迁移缺少接口/配置/文件边界，无法保证工具名/审批/权限不变

- **证据**：
  - 设计 `§1.1:28` 要求 `web` Provider（映射 MCP 只读检索能力）与 `web_search` 能力别名消费；`§3.3:148` 说「通过 `capability.MCP` 查找带 `web.search` 能力的只读 MCP 工具并 `Call`；`expandToolAliases` 对 `web_search` 仍展开为具体 MCP 工具（工具名/审批策略不变）... 此切片风险涉及别名展开与权限，单独设计与验收」；`§4:154` 「S5-2C 后续单独登记具体文件边界」且 `§4:155` 不改 `internal/config/**`。
  - 现 `capability.MCPTool` 仅有 `Name/Description/InputSchema/Annotations(ReadOnlyHint)`，**无 `Capabilities`**；`MCP` 仅有 `ListTools(ctx, server)`/`Call`（`capability.go:123-138`），无枚举服务器/能力查询；`capability.Web` 只有 `Search(WebSearchRequest)/Fetch(WebFetchRequest)`（`:191-216`），未定义如何选择 server/tool、query/topK/URL 映射到哪个 MCP 工具、多个/零个候选的顺序与错误。
  - `web.search` 能力实际由 server `normalizeTool` 按 `mcp_` 前缀+名称含 `search` 补充（`tool_registry.go:109-123`），`web_search` 别名用 `toolCatalog()` + `aiTool.Capabilities` 展开（`aitool_alias.go:29-63`、`tool_registry.go:207-216`）；`capability_wiring.go:10-74` 注释明确 web 无默认、`defaultCapabilityProviders`/`resolveCapabilityNames`/`supportedProvider`/`buildCapabilityRegistry` 均未含 Web；`config.CapabilitiesConfig` 只有 FS/LLM/MCP/Notify/Store（`config.go:34-60`）；因此按设计在不改 config/wiring、未列 S5-2C 文件边界的情况下无法注册 `web/mcp` Provider；若 `expandToolAliases` 改用 Registry/Web，如何保持具体工具名（`mcp_<server>_<tool>`）、`NeedApproval`（`mcpToolNeedsApproval`）与 `allowWrite` 展开顺序没有设计。
- **影响**：S5-2C 的 `web` Provider 不可实现或需要隐式改接口/配置/装配；`web_search` 别名迁移可能改变模型可见工具集、工具名、审批提示/授权判断（权限回归）；当前 T3「别名与工具名/审批策略不变」无实现/测试路径。
- **建议**：先明确是否将 S5-2C 拆出本设计/本阶段（若是，更新 `§1`、T3、Manifest 验收范围，不能以「后续登记」保留在目标中）；若保留，需补：`capability.MCP`/`MCPTool` 暴露能力/服务器发现的方式或 Provider 如何由 server 注入目录、`Web` 请求到具体 MCP 工具的确定性映射、只读/权限过滤（包含 `AllowWrite`/`NeedApproval`/`web.search`）规则、`capabilities.web` 配置/wiring/默认（同步修正“不改 config”边界）、文件边界与 T3 夹具。

---

## 非阻断发现

### N-01（NON-BLOCKING，S5-2A）`OpenStream` 不改 payload 与 `Round` 的语义差异需显式文档化

- **证据**：现 `buildAIChatPayload`（`aichat.go:429-496`）写入 `model/messages/stream/stream_options/chat_template_kwargs`（仅基于全局 `s.cfg.AI.Chat.Thinking`，`:471-473`）、`max_tokens`、`reasoning_effort`，不写 `_thinking`，也不读取 `gw.Thinking`；`Round`（`capability_providers.go:171-191`）会克隆 payload、消费/删除 `_thinking`、用 `Gateway.Thinking` 覆盖并设置 `model/stream/stream_options/chat_template_kwargs`。当前主循环/自省本来就是直接发送 `buildAIChatPayload`（`aichat.go:178-186,621-634`），因此 `OpenStream` 不改写 payload 是保留现状、不是与 `Round` 行为冲突，但设计 `§3.1:43,77` 称 payload 已含「thinking」且 `StreamRequest` 带 `Gateway.Thinking`，未说明 `Gateway.Thinking`/`_thinking` 对 `OpenStream` 不生效。
- **影响**：实现者可能误把 `Round` 的 `_thinking`/Gateway 覆盖逻辑复制进 `OpenStream`（反而改变现有流式聊天行为），或误以为同网关的 `Round` 与 `OpenStream` thinking 行为应一致；验收口径不清。
- **建议**：在 `§3.1` 明确 `OpenStream` 是「payload 原样透传、绝不消费 `_thinking`/不应用 Gateway.Thinking」，并说明与 `Round` 的差异及为何保持现有行为；T1 增加带/不带 `_thinking`/Gateway.Thinking 的 payload 恒等断言。

### N-02（NON-BLOCKING，S5-2A/测试）S4 fake LLM 清单与 fake `OpenStream` 行为未列全

- **证据**：全仓库检索 `capability.LLM` 实现者，除生产 `openAICompatLLMProvider`（`capability_providers.go:165-235`）外仅测试 `internal/server/capability_providers_test.go:285-298` 的 `fakeLLMProvider` 需要新增 `OpenStream`（`internal/capability/registry_test.go` 仅有 `wrongImpl`，不实现 LLM）；设计 `§3.1:77` 仅笼统说「S4 已有单测 fake 需同步补方法」，未列文件与方法应返回的 Status/Body/error 语义，T1 只说 fake 注入 OpenStream。
- **影响**：不阻断设计方向，但实施时易漏改 fake 导致 `capability.LLM` 接口编译失败或 fake 只覆盖 happy path。
- **建议**：在文件边界/测试设计列出 `internal/server/capability_providers_test.go:285-298`，给出 `fakeLLMProvider.OpenStream` 的 `StreamResponse` 行为（如记录请求、返回 200/`io.NopCloser` SSE body）并确保不访问真实上游。

### N-03（NON-BLOCKING，S5-2B）`ChatSink.Open`/`Done` 错误、`PayloadForRound`/`Trace` 的 `any` 类型转换细节未明确

- **证据**：设计 `§3.2:108-114` `Open() error`/`Done() error`，但 `openAIChatStream` 无 error 返回（`aichat.go:531-546`），`Done` 写 `[DONE]` 失败当前提前 return（`aichat.go:278-280`）；`ChatRequest.PayloadForRound` 返回 `(map[string]any, any)`（`:91`），`ChatRunResult.Trace []any`（`:122`），与 server 的 `aiContextBreakdown`/`[]aiTraceStep`（`aichat.go:297-321,297`）之间的类型断言/转换和 `handleAIChat` 保留 defer trace 的衔接未写明。
- **影响**：细节可能导致 trace/context 丢失、`[DONE]` 错误处理不一致；不改变总体契约方向，但建议在实现前明确。
- **建议**：在 `ChatRequest`/`ChatRunResult` 注释中定义 `Trace`/context 的实际类型或转换规则；明确 `Open`/`Done` 返回错误的传播（是否终止、是否调用 `Finish`/写 runStatus）；`Done` 错误与当前提前 return 语义对齐并加测试。

### N-04（NON-BLOCKING，范围/测试）切片边界与 T1~T4 断言存在「目标超出断言」

- **证据**：`§1.1:27` 说 `handleAIChat` 只做校验/初始化/defer/适配，`§2:45` 又说自省可保留 server 辅助；`§3.3:148` 说 S5-2C「单独设计与验收」、`§4:154` 说 S5-2C 文件边界「后续单独登记」，但 `§1.1:28`、`§5:163` T3 仍将 S5-2C 作为设计目标；T1 未列 `StatusText` 精确值、请求构造/连接错误区分、header 空值/覆盖、自省非 200；T2 对自省写「若纳入」，未列 usage JSON 形状、`ai_runs.events` 快照/节流、trace defer、`Finish` content/context、`Done` 错误、`runStatus` 映射；T4 命令使用 `...` 省略包列表且未给 fake 注入/烟测具体断言。
- **影响**：即使实现者按设计完成，现有 T1~T4 也无法验证设计承诺的全部行为（尤其 S5-2B 等价不变量与 S5-2C 双轨/别名）；验收边界可能争议。
- **建议**：先确定 S5-2A/B/C 各自是否在本设计验收范围，把未纳入的 S5-2C 移出目标/T3/Manifest 或补齐设计；为 T1/T2 增补上述断言并列出完整命令/包列表；T3 待映射/Provider 契约确定后补可执行夹具。

---

## 结论与是否可进入实施

- **整体结论**：**FAIL**（7 项 BLOCKING，4 项 NON-BLOCKING）。当前 V1 不能进入任何切片的实施授权：
  - **S5-2A**：`OpenStream` 的 `StatusText`/请求构造 vs 连接错误/headers/自省非 200 契约（B-05）必须先补齐，否则主循环/自省错误文案与 HTTP/SSE 分流无法逐项验证；payload/Round 差异还需按 N-01 写明。
  - **S5-2B**：`ToolInvoke`/`runAIChatToolRound` 归属（B-01）、错误/结果与 `aiUpstreamFailMsg`/`UpstreamFail`/`Finish`/`runStatus`（B-02）、`ChatSink.Event`/trace/usage 与 `agent.Usage` JSON（B-03）、自省边界（B-04）均为核心契约缺口；`StreamingRuntime` 是 S5-2 最高风险切片，不能以当前契约直接实施。
  - **S5-2C**：双轨校验映射与口径未定义（B-06）、web/mcp Provider/配置/别名/权限不可按现状接口实现（B-07）；若按设计注记拆为后续单独设计，必须同步移出本阶段目标与 T3/Manifest 验收，否则补齐设计后再审。
- **是否可进入实施**：**否（当前不可进入实施授权）**。建议 Designer 修订为 V2：关闭 B-01~B-07，明确 S5-2C 是否拆出并同步 Manifest/验收；按切片重新提交第 2 轮独立设计审查，**S5-2A/B/C 分别授权、分别验收**。**本审查结论不代表用户批准、验收或实施/提交授权**。
- **声明**：本次仅静态审查与只读命令（`ls`/`git status`/`git rev-parse`/`sed`/`grep`；设计未实施，无测试/构建可运行），未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件 `DESIGN_REVIEW_STREAMING_RUNTIME.md`（`DEL-176`）。`MANIFEST.md` 中 `DEL-176` 尚未登记，由 Maintainer 后续按治理流程更新（本次未修改）。
