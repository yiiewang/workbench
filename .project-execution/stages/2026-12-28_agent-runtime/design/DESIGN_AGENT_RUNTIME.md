# Agent Runtime 与工具执行管线（P1-S5）详细设计 V4

## 首屏摘要（面向人）

- **一句话结论**：新增 `internal/agent`（零内部依赖）定义 `ToolPipeline`、`Runtime`、`Approver`、`EventSink` 契约；server 侧把 chat 工具轮、agent 工具循环、pipeline/job 工具步统一到一条「pre → guard → approval → execute → post」工具执行管线，并把非流式 agent 循环迁移为统一的 `agent.Runtime` 实现；行为、错误文案、授权/审批/事件/日志全部等价。
- **当前状态**：详细设计 V4（`DEL-161` V4），第 3 轮独立复审 `DEL-164` **CONDITIONAL PASS（0 阻断）**，N-01~N-07 已勘误；**待用户批准 S5-1 实施与测试；未改源码**。
- **需要你做什么**：无需操作（按灵活模式自主推进设计与评审，提交/推送前汇报）。
- **关键要点**：
  1. 本阶段拆为两个可验收切片：**S5-1**（本次实施范围：契约 + 统一工具管线 + 非流式 Runtime 迁移 + 审批/事件适配）与 **S5-2**（chat 流式主循环迁移 + LLM 主 SSE 走 capability + `ai_sessions.messages` 双轨校验，后续单独授权/验收）；
  2. 工具管线**只改变编排入口，不重写工具实现**：复用 `execAITool` 核心、`authorizeTool`、`aiApprovalHub`、`withToolContext`、结果截断/审计，按调用模式参数化保留 chat / agent / pipeline 三条路径既有的错误文案与检查顺序；
  3. `internal/agent` 只依赖标准库：接口 DTO 不出现 `iris/db/config/server` 类型；默认 Runtime/管线实现放在 `internal/server`（同 S4 模式）；
  4. 不新增迁移/路由/前端/依赖；不改授权语义（`authorizeTool`/`NeedApproval`/`allowWrite`/`grant`）、SSE 协议、工具结果格式、`execution_events` 影子写、`capabilities.*` 配置；
  5. 测试 T1~T8 覆盖管线顺序/短路、审批适配（含会话放行/拒绝/取消/超时）、三条工具路径回归、Runtime 委托与非流式入口回归、fake 注入可替换性、全量/`-race`/构建/烟测。

> 文档类型：`DESIGN`
> Deliverable ID：`DEL-161`（V4）
> 变更记录：V1（2026-12-28）初版；V2（2026-12-28，按 `DEL-162` 关闭 B-01~B-04 并处理 N-01~N-06）：ToolStage 显式携带 `ToolOutcome` 并定义短路/空管线语义；审批适配器承载事件发射/session 放行/runCtx/outcome 映射与 timer 清理；static 管线改为按现有精确顺序（lookup→guard→filepath→execute），`execAgentTool` 外层预校验保留；Runtime 明确错误 partial reasoning、Logf 绑定 `rctx.Logf(stepID,...)`、grant/runCtx/stepDef 归属、Kind 映射、Tools extras 与错误返回语义；文件边界/验收范围收紧。V3（2026-12-28，按 `DEL-163` 及自查）：删除 §5.1/§5.2 残留的 V1 旧文冲突（observer 发审批事件、直接绑定 rctx.Logf 等）；补齐 `ApprovalOutcome.FromSessionAllow` 代码字段；定义 per-call `toolRunState`（工具/needApproval/grant/hasGrant）经 `ToolRequest.Meta` 跨 stage 传递；明确 `ToolPipeline.Run` 返回 error 在各接入点的处理；统一 adapter 规范为 create→request / allowed 只发 resolved / runCtx=aiToolRunCtx / timer/事件映射。V4（2026-12-28，按 `DEL-164` N-01~N-07 勘误）：同步 §1.1/§2/§10 旧 `pre`/observer 措辞；统一 adapter 字段命名 `onRequest/onResolved` 并含 `ctx/userID`；timer 统一 `defer timer.Stop()`；纠正 `rctx==nil` 生产调用方说明；删除 `agentRunExtras.toolPayload` 字段；统一 `Run` error 优先级；补 `run==nil` 审批事件说明。
> Stage：`2026-12-28_agent-runtime` / Task ID：`TASK-001`
> 日期：2026-12-28
> 状态声明：**设计审查通过（0 阻断）；实施未授权；未改代码。**

---

## 1. 目标与非目标

### 1.1 目标（S5-1）

1. 新增 `internal/agent`：
   - 工具执行契约：`ToolCall`、`ToolRequest`、`ToolOutcome`、`ToolStage`、`ToolPipeline`；
   - 审批契约：`ApprovalRequest`、`ApprovalDecision`、`ApprovalOutcome`、`Approver`；
   - Runtime 契约：`Runtime`、`RunRequest`、`RunResult`、`EventSink`、`ToolExecutor`；
   - 包仅依赖标准库（`context`/`errors`/`fmt`/`sync` 等）。
2. 新增 `internal/server/tool_pipeline.go`：把现有三条工具执行路径统一到一条管线：
   - `interactive`（chat `runAIChatToolRound` → `runToolWithApproval` → `execChatTool` → `execAITool`）；
   - `static`（agent loop `execAgentTool` → `execPipelineTool` → `execAITool`；pipeline `tool/<name>` 步同链路）；
   - 管线阶段：`pre`（参数解析/校验与文件步路径校验）、`guard`（Profile/工具白名单/授权判定）、`approval`（交互审批或静态预授权）、`execute`（复用 `execAITool` 核心）、`post`（审计/截断已在 execute 内，post 保留观测回调与失败计数）。
3. 新增 `internal/server/approval_adapter.go`：把 `aiApprovalHub` + `aiApprovalTimeout` + session 放行适配为 `agent.Approver`，保持一次性/归属校验/会话放行/超时/运行取消语义与文案完全不变。
4. 新增 `internal/server/agent_runtime.go`：实现 `agent.Runtime`，将现有 `aiChatAgentWith` 的循环体迁移其中；`aiChatAgentWith` 变薄委托（保持 `agentOptions` 与返回值签名），从而 `execPipelineLLM`（pipeline/job llm 步）、`pet_reactor`、`mail_advice` 等调用方统一经 Runtime 执行，行为与日志等价。
5. 新增测试与 `CHANGELOG.md` 条目；不改 DB/路由/前端/依赖/旧表，E2E schema 保持 33。

### 1.2 非目标（S5-1 不做，S5-2 及以后）

- **S5-2（本阶段后切片）**：`handleAIChat` 流式主循环迁到 `StreamingRuntime`；`streamAIChatRefine` 与主 SSE 上游请求改走 `capability.LLM`（需扩展 LLM 流式接口）；`ai_sessions.messages` 由 `execution_events` 重建的双轨校验；`web` capability Provider/消费者；
- 不做运行恢复/幂等（S6）、工作流版本化（S7）、插件（S9）；
- 不新增数据库表/迁移、HTTP API/路由、前端页面、`go.mod` 依赖；
- 不改 `internal/pipeline` 包语义、`internal/events` 影子写、`internal/workspace`、`internal/capability` 现有接口（LLM 主 SSE 扩展留 S5-2）；
- 不改工具表/工具 Schema/工具执行结果形状、审批事件字段、`ai_runs`/`pipeline_runs`/SSE 协议、通知/邮件/文件/检索行为；
- 不改 `authorizeTool`、`NeedApproval`、`allowWrite`、`grant` 交叉/栈/深度语义、`aiApprovals` 的归属与一次性语义；
- 不把 `agent.Runtime` 暴露为新 HTTP/插件接口（仅进程内契约）。

## 2. 现状证据（改造点）

| 现状 | 证据 | S5-1 处理 |
|---|---|---|
| chat 工具轮：`runAIChatToolRound` 发 SSE/执行事件，遍历原始 `res.ToolCalls` 调 `runToolWithApproval`；后者查工具、取/默认 grant、`authorizeTool`（allow/deny/need-approval）、会话放行短路、`aiApprovals.create` + `emitRunEvent approval_request` + `select`（决定/5min 超时/运行 ctx Done）→ `approval_resolved` → 执行或返回说明性错误；执行经 `execChatTool`（复合工具设根 grant）→ `execAITool` | `aichat.go:551-600`、`ai.go:1195-1305`、`aiapproval.go` | 管线 `interactive` 模式：pre/guard/approval/execute/post，各阶段复用现有函数；审批经 `agent.Approver`（默认适配 `aiApprovals`）；审批事件由审批适配器回调（`emitRunEvent`+`emitApprovalShadow`）发射，`tool_result` 等执行事件仍由外层发出，输出/错误文案逐项保持 |
| 静态工具路径：`execAgentTool` 先校验白名单（`"tool not allowed: "`）、预解析参数（`"invalid tool arguments: "`）再调 `execPipelineTool`；`execPipelineTool` 取/构造 grant、`authorizeTool != allow` 返回 reason/`"write tool %q must be listed in allowWrite"`、文件工具 `validateFileStepPath`、生成 `pipe-<uuid>` call、`withToolContext` 设置 `jobAllowWrite`/user/org/name 后调用 `execAITool`，结果含 `error` 转为 Go error | `aijob_agent.go:287-301`、`pipeline.go:108-149` | 管线 `static` 模式：pre（白名单/参数/文件路径校验按现有顺序与文案）、guard（authorizeTool）、approval no-op、execute（`execPipelineTool` 核心/reuse）、post（error 转 error 由调用方保持）；`execAITool` 仍承担参数二次校验/panic/审计/截断 |
| `execAITool`：查工具（`"unknown tool: "`）、panic 兜底、JSON 解析（`"invalid arguments JSON: "`）、`validateToolArgs`、日志（NeedApproval→Info）、`tool.Exec`、`auditToolCall`、`>aiToolMaxResult` 走 `degradeToolResult` | `aitools.go:650-690` | 作为管线的 execute 核心（不重写内部行为）；管线只在它外层做模式化 pre/guard/approval/observer |
| 非流式 agent 循环：`aiChatAgentWith(opt, ctx, rctx)` 构造/克隆 grant、`scheduledAgentTools`、默认网关、maxRounds、system/defaultAgentSystem、消息列表、轮次循环（工具预算 system 提示、`aiChatRound`、usage 累加、reasoning、`stripToolMarkers`、空正文失败、`sanitizeToolCalls`、`execAgentTool`、tool 消息 `summarizeToolResult+resultJSON`）、`logf` 输出中文步骤日志；调用方：`execPipelineLLM`（llm 步/agent）、`pet_reactor`、`mail_advice` | `aijob_agent.go:140-301`、`pipeline.go:205-221`、`pet_reactor.go:311`、`mail_advice.go:120` | 循环体迁入 `serverAgentRuntime.Run`；`aiChatAgentWith` 只构造 `agent.RunRequest`（含 tools 描述/执行器回调/日志回调/Thinking/MaxRounds/Grant 等 server 私有数据经适配器闭包传递）并委托；原调用方一行不改也自动走 Runtime |
| 审批协调器 `aiApprovalHub` 零值可用、`create/resolve/allowed/remove`、归属校验、会话放行表 TTL | `aiapproval.go` | 新增 `aiApprovalAdapter` 实现 `agent.Approver`；`aiApprovalHub` 本身不改语义；`handleAIApproval` HTTP 不变 |
| `capability` Registry 已在 S4 装配（`Server.caps`）；`Server` 构造仍无 `agent.Runtime` 字段 | `internal/capability/*`、`internal/server/capability_wiring.go` | `Server` 新增 `agentRT agent.Runtime`（nil-safe 懒构建默认实现，模式同 `capabilities()`）；不注册到 capability Registry（S5 不做 runtime capability） |

## 3. 架构原则

1. **契约与实现分离**：`internal/agent` 定义协议（零内部依赖）；默认实现与既有 helper 适配在 `internal/server`，不复制工具执行/授权/审批逻辑。
2. **行为等价优先**：三条入口的校验顺序、错误文案、审批语义、事件/日志、结果截断/审计、上下文（`withToolContext`/`jobAllowWrite`/`aiToolRunCtx`）逐项保持；迁移只改变调用组织方式。
3. **可替换 + 可观测**：管线阶段/Approver/ToolExecutor/Runtime 均通过接口/回调注入，测试可注入 fake；chat 的 SSE/执行事件通过 server 回调保留在管线外层的 observer，不进入 `internal/agent` DTO。
4. **S5-1 不碰高风险的 chat 流式外层**：`handleAIChat` 的 LLM 请求/SSE 转发/持久化/自省保持原实现，仅把工具执行切到统一管线；彻底迁移拆到 S5-2 单独验收。
5. **nil-safe**：`Server.agentRT == nil`（`&Server{}` 测试字面量）时 `s.agentRuntime()` 返回默认实现；`capabilities()` 等既有 nil-safe 语义不变。

## 4. `internal/agent` 契约设计

### 4.1 工具执行契约（`tool.go`）

```go
package agent

type ToolCall struct {
    ID        string
    Name      string
    Arguments string
}

type ToolRequest struct {
    Call ToolCall
    // Meta 由调用方/适配器携带不透明上下文（如 grant、step、jobAllowWrite 等），契约不解析其内容。
    Meta map[string]any
}

type ToolOutcome struct {
    Result any
    Err    error // 非 nil 表示调用方应按既有方式返回错误（如 pipeline 工具步 error 转 error）
}

type ToolStage interface {
    Name() string
    Handle(ctx context.Context, req *ToolRequest, outcome *ToolOutcome, next func(context.Context) error) error
}

type ToolPipeline struct {
    stages []ToolStage
}

func NewToolPipeline(stages ...ToolStage) *ToolPipeline
func (p *ToolPipeline) Run(ctx context.Context, req *ToolRequest, outcome *ToolOutcome) error
```

- `Run` 按注册顺序执行 stages；`outcome` 为本次调用的可写结果载体（`Run` 传入 nil 时内部创建并在结束后丢弃；调用方传指针可读取）。每个 stage 通过 `outcome` 写入业务结果/错误：
  - 正常继续：调用 `next(ctx)`；
  - **短路**：不调用 `next`、在 `outcome` 写入 `Result`/`Err` 后返回 `nil`（后续 stage 不执行，`Run` 返回 nil）；
  - **管线错误**：返回非 nil error（`Run` 立即停止并原样返回该 error；`outcome` 已写内容保留由调用方决定是否使用）。
- `next` 仅允许调用一次；空 `stages` 时 `Run` 直接返回 nil（`outcome` 保持原样）；`stages` 在 `NewToolPipeline` 时复制固定，不支持运行期增删；`ToolPipeline` 本身无可变状态，可并发 `Run`（stage 实例须无状态或每次调用新建，server 每次调用构造管线）。
- 阶段顺序由 server 按模式构造：interactive：`lookup/classify → guard → approval → execute → post`；static：`lookup → guard → filepath → execute`。不强制两模式共用同一 pre 阶段。
- 该包不 import iris/db/config/server；`Meta` 内容由 server 适配器解释；`ToolRequest.Meta` 为可选，不强制使用。

### 4.2 审批契约（`approval.go`）

```go
type ApprovalDecision int

const (
    DecisionDecline ApprovalDecision = iota
    DecisionApprove
    DecisionAllowSession
)

type ApprovalRequest struct {
    ID          string // tool call ID
    SessionKey  string // user|sessionID；空表示不可记住
    ToolName    string
    Arguments   string
    Rememberable bool
}

type ApprovalOutcome struct {
    Decision         ApprovalDecision
    Outcome          string // 内部值："approved" | "declined" | "timeout" | "run_ended"
    Remembered       bool
    FromSessionAllow bool   // 会话已放行短路时为 true
    Error            string // 拒绝/超时/运行结束时返回给主调用的说明性错误（与现有文案一致）
}

type Approver interface {
    RequestApproval(ctx context.Context, req ApprovalRequest) (ApprovalOutcome, error)
}
```

- `ApprovalOutcome` 增加 `FromSessionAllow bool`（仅内部用于事件映射；会话已放行时为 true）；`Error` 为审批结果说明字段（与 `ToolOutcome.Err` 不同）。
- **错误与文案映射（精确保持现 `runToolWithApproval`）**：
  - 拒绝（ch 返回 Decline）：`Decision=Decline, Outcome="declined", Remembered=false, Error="user declined this operation"`；
  - 超时：`Decision=Decline, Outcome="timeout", Error="user did not confirm within 5 minutes, operation cancelled"`，pending 已 `remove`；
  - 运行 ctx 取消：`Decision=Decline, Outcome="run_ended", Error="运行已结束，写操作已跳过"`，pending 已 `remove`；**对外事件 `approval_resolved.outcome` 固定映射为 `"declined"`**（与现状一致）；
  - 批准：`Decision=Approve/AllowSession`，`Remembered = (Decision==AllowSession && SessionKey!="")`，无 Error；会话已放行短路：`Decision=Approve, Outcome="approved", Remembered=true, FromSessionAllow=true`。
- `error` 仅表示协调器内部异常（当前实现无此类场景，保留扩展）；业务拒绝/超时/运行结束通过 `Decision=Decline` + `Error` 返回，approval 阶段将其写为 `outcome.Result = map[string]any{"error": outcome.Error}` 并短路（不执行工具）。
- **事件发射与 session 放行归属适配器**：`aiApprovalAdapter` 每次调用构造（绑定当前 `iris.Context`、`aiRunState`、`aiStreamWriter`），持有 `ctx iris.Context`/`userID int64`/`onRequest`/`onResolved` 回调（内部调用既有 `emitRunEvent` + `emitApprovalShadow`；`run==nil` 时 `emitRunEvent` 仅写 SSE、`emitApprovalShadow` no-op，与现实现一致）；`runToolWithApproval` 负责从 `run.sessionID` 计算 `scope := aiApprovalScope(userID, sessionID)` 并填入 `ApprovalRequest.SessionKey/Rememberable`；适配器按现顺序：
  1. `hub.allowed(scope, toolName)` 为真 → **不发 `approval_request`**，只回调 resolved `{id, outcome:"approved", remembered:true}`（+shadow）→ 返回 `FromSessionAllow=true`；
  2. 否则 `hub.create(id, userID, scope, toolName)` → 回调 `approval_request{id,name,arguments,rememberable}`（+shadow）→ `select` 等待 `ch` / `time.NewTimer(timeout)`（停止并 drain）/ `runCtx.Done()`（`runCtx` 由调用方传入 `aiToolRunCtx(irisCtx)`，**不是请求 Connect ctx**；请求断连不中断等待，保持 `TestRunToolWithApproval_RequestCancelKeepsWaiting`）→ 各分支执行 `hub.remove`（如需要）、`slog.Info("ai approval aborted", "tool", name, "reason", "run ended")`（仅 ctx Done 分支）→ 回调 `approval_resolved{id,outcome[,remembered]}`（+shadow）→ 返回 outcome。
  - `hub` 由 `*Server` 持有（注入 adapter），`aiApprovalHub` 与 `handleAIApproval` 不改。
  - 超时字段：adapter 构造参数 `timeout` 默认 `aiApprovalTimeout`（测试可注入更短值，生产不变）。

### 4.3 Runtime 契约（`runtime.go`）

```go
type Message struct {
    Role       string
    Content    string
    ToolCallID string
    ToolCalls  []ToolCall
}

type ToolDescriptor struct {
    Name   string
    Desc   string
    Params map[string]any
}

type RunRequest struct {
    Kind       string // "pipeline_llm" | "pet_reactor" | "mail_advice"（观测/日志分类）
    StepID     string
    OrgID      int64
    UserID     int64
    System     string
    Prompt     string
    ToolNames  []string
    Tools      []ToolDescriptor // 模型可见工具（顺序/描述/Schema 与现 payload 一致）
    MaxRounds  int
    Thinking   *bool
    // Logf 输出既有步骤日志（nil = 丢弃）；由 server 绑定 rctx.Logf。
    Logf func(format string, args ...any)
    // Options 携带 server 私有适配数据（grant、def.AllowWrite、jobID 等）；契约不解析。
    Options map[string]any
}

type RunResult struct {
    Content       string
    Reasoning     string
    Usage         Usage
    Rounds        int
    ToolCallsUsed int
}

type Usage struct {
    PromptTokens     int64
    CompletionTokens int64
    TotalTokens      int64
}

// EventSink 可选观测回调（S5-1 调用方传 nil；接口为 S5-2 预留；nil-safe）。
type EventSink interface {
    OnDelta(kind, text string)
    OnRound(round int, finish string, contentChars, reasoningChars int)
    OnToolCall(call ToolCall)
    OnToolResult(call ToolCall, resultBytes int, durationMs int64, errMsg string)
}

type ToolExecutor interface {
    ExecuteTool(ctx context.Context, call ToolCall, req *RunRequest) any
}

type Runtime interface {
    Run(ctx context.Context, req RunRequest, executor ToolExecutor, sink EventSink) (RunResult, error)
}
```

- **Run 错误语义（B-04）**：`Run` 在 `aiChatRound` 失败、空正文等错误路径**仍返回已累计的部分 `RunResult`**：`Reasoning`/`Usage`/`Rounds`/`ToolCallsUsed` 保留，`Content` 必须为空串；调用方按 `(result.Content, result.Reasoning, err)` 使用（`execPipelineLLM` 仍总能 `rctx.SetReasoning(stepID, reasoning)`）。成功时 `Content` 为 `stripToolMarkers` 后最终回答。
- **Logf 绑定**：`Logf` 签名 `func(format string, args ...any)`；`aiChatAgentWith` 绑定为 `func(format string, args ...any) { if rctx != nil { rctx.Logf(stepID, format, args...) } }`；Runtime 输出全部既有日志（初始 `"工具轮次上限 %d，模型 %s"`、每轮请求/首字/耗时/正文/思考字数、轮尽强制回答、工具调用/返回、最终回答、失败/空正文）通过 `req.Logf`，文案与顺序逐字保持；`rctx==nil`（签名允许的独立/测试调用）时 no-op；现有 mail_advice/pet_reactor 生产调用传非 nil `NewRunContext`。
- **grant/runCtx/工具列表归属（B-04）**：`aiChatAgentWith` 在调用 Runtime **之前**完成：`tools := s.scheduledAgentTools(opt.ToolNames, rctx)`（含 `rctx.JobID>0` 时的 `update_state`）、`effectiveGrant` 构造（`opt.Grant` 克隆或旧兼容 grant）、`stepDef := pipeline.Definition{AllowWrite: mergeAllowWrite(opt.AllowWrite, opt.ToolNames)}`、`runCtx := withToolGrant(ctx, effectiveGrant)`；`RunRequest.Tools` 传 `ToolDescriptor`（Name/Desc/Params，供观测/fake），并在 server 私有扩展键 `Options[agentRunExtrasKey]` 放 `agentRunExtras{tools []aiTool}`（Runtime 每轮用 `aiToolsPayload(tools)` 按现有格式构造 payload）；`Run(runCtx, req, executor, nil)` 使用同一 `runCtx`；`executor` 闭包捕获同一 `runCtx/opt/stepDef/rctx` 调用 `s.execAgentTool(runCtx, call, opt.ToolNames, stepDef, rctx)`。Runtime 本身不构造 grant、不访问 `rctx`/iris，只经 `req.Logf`/`executor` 交互。
- **Kind 映射**：`opt.StepID == "mail_advice"` → `"mail_advice"`；`opt.StepID == "pet_mind"`（`pet_reactor` 传入）→ `"pet_reactor"`；其余（pipeline/job llm 步任意 stepID）→ `"pipeline_llm"`。仅用于观测分类，不影响行为。
- `ToolExecutor.ExecuteTool` 返回 `any`（工具结果 map/值），与 static 管线 `ToolOutcome` 的业务结果一致；static 的 `outcome.Err` 在 `execPipelineTool` 内转 Go error 后，`execAgentTool` 再转为 `map{"error": err.Error()}`（保持现有包装位置）。
- `EventSink` 在 S5-1 调用方传 nil；若实现支持非 nil，回调顺序：每轮结束 `OnRound`、每次工具前后 `OnToolCall`/`OnToolResult`（`resultBytes`=json.Marshal(result) 后字节数，`errMsg`=结果 map 的 `error` 字符串），错误轮不调用 `OnRound`；S5-2 再扩展。
- `internal/agent` 中 `ToolPipeline` 提供默认无阶段实现；`Runtime` 只有接口（默认实现在 server，便于访问 LLM capability/session/logs）；预留 `StreamingRuntime` 供 S5-2，本阶段不实现。

## 5. Server 侧实现设计

### 5.1 工具执行管线（`tool_pipeline.go`）

- 新增 `toolPipelineSpec`（server 内部）：
  ```go
  type toolPipelineMode string
  const (
      toolModeInteractive toolPipelineMode = "interactive" // chat
      toolModeStatic      toolPipelineMode = "static"      // job/agent/pipeline step
  )
  // server 私有 per-call 状态（每次调用新建，经 ToolRequest.Meta[serverToolStateKey] 在 stage 间传递）
  type toolRunState struct {
      tool         *aiTool
      needApproval bool
      grant        toolGrant
      hasGrant     bool
      args         map[string]any // static 调用方已解析的参数（interactive 由 execAITool 自行解析）
  }
  ```
  - 每个 stage 从 `ToolRequest.Meta[serverToolStateKey]` 取同一 `*toolRunState` 读写 `tool/needApproval/grant/hasGrant/args`；该指针只存活于一次 `Run`，不跨请求/goroutine 共享；`ToolPipeline`/stage 实例无状态。
  - 接入点处理 `Run` 返回 error：interactive 若 `Run` 返回非 nil error（正常不会）则 `runToolWithApproval` 返回 `map{"error": err.Error()}`（先保底不 panic）；static `execPipelineTool` 若 `Run` 返回非 nil error 且 `outcome.Err==nil` 则返回该 error，否则返回 `(outcome.Result, outcome.Err)`。
- **阶段顺序按模式精确保留（B-03）**：
  - `interactive`（`runToolWithApproval` 内构造）：`lookup/classify → guard → approval → execute → post`
    1. `lookup`：`tool := s.aiToolByName(call.Function.Name)`；`tool == nil` 时**直接短路执行 `execAITool(ctx, call)`** 将结果写入 `outcome.Result`（保持现有未知工具走原路径返回 `map{"error":"unknown tool: ..."}`）；否则继续；
    2. `guard`：`grant, hasGrant := currentToolGrantFromIris(ctx)`，无则默认 `toolGrant{Profile:"chat", AllowApproval:true, Stack:[]string{"agent:chat"}, Depth:0}`；`authorizeTool`：Allow → 写 `toolRunState.needApproval=false` 继续；Deny → `outcome.Result = map{"error": reason}` 短路；NeedApproval → 标记继续；
    3. `approval`：仅 `needApproval` 时执行；构造 `ApprovalRequest{ID: call.ID, SessionKey: scope, Rememberable: scope != "", ToolName: ..., Arguments: ...}`（`scope` 来自 iris `aiRunState.sessionID` + `currentUserID`，由 `runToolWithApproval` 计算）；调用 `approver.RequestApproval(aiToolRunCtx(ctx), req)`（adapter 负责事件/会话放行/超时/取消）；`Decision == Decline` → `outcome.Result = map{"error": outcome.Error}` 短路；否则继续；
    4. `execute`：`execChatTool(ctx, call, *tool)`（复合工具根 grant 压栈/清理→`execAITool`），结果写 `outcome.Result`；
    5. `post`：no-op/保留观测（`tool_result` SSE/执行事件由 `runAIChatToolRound` 外层照旧发出）。
  - `static`（`execPipelineTool` 内构造）：`lookup → guard → filepath → execute`；`execAgentTool` 外层预校验（白名单 `"tool not allowed: "`、预解析 `"invalid tool arguments: "`）**保持不变且在 `execPipelineTool` 之前**，不重复进入管线：
    1. `lookup`：`tool := s.aiToolByName(name)`；nil → `outcome.Err = fmt.Errorf("unknown tool %q", name)` 短路；
    2. `guard`：`grant, hasGrant := toolGrantFromContext(ctx)`，无则 `splitAllowWrite(def.AllowWrite)` → `toolGrant{AllowTools, AllowEntries}`；`authorizeTool(*tool, grant)` 非 Allow → `outcome.Err = fmt.Errorf("%s", reasonOrDefault)`（默认 `"write tool %q must be listed in allowWrite"`）短路；
    3. `filepath`：仅 `pipelineFileTools[name]` 时 `validateFileStepPath(args)`，失败写 `outcome.Err` 短路（**在 guard 之后，保持未授权+非法 path 时先报授权错误**）；
    4. `execute`：生成 `pipe-<uuid>` call；`withToolContext(ctx, rctx.OrgID, rctx.UserID, ...)` 内按 `hasGrant ? grantAllowList(grant) : def.AllowWrite` 设置 `jobAllowWrite`，调用 `execAITool(ictx, call)`；若结果为 `map` 且 `error` 字符串非空 → `outcome.Err = fmt.Errorf("%s", e)`（保持 `execPipelineTool` 现返回 Go error 的语义），否则 `outcome.Result = result`；`execAITool` 内部顺序（查找/panic/JSON/validate/log/Exec/audit/截断）完全不变。
- 接入点：
  - `runToolWithApproval(ctx, w, call)` 保持签名，内部每次构造 interactive 管线（adapter 绑定当前 run/w/ctx 并负责事件发射；`runCtx := aiToolRunCtx(ctx)`）并返回 `outcome.Result`；原授权/审批/复合工具/错误文案逐分支保持；`runAIChatToolRound` 不改其外层 SSE/执行事件、失败计数与消息追加；
  - `execPipelineTool(ctx, name, args, def, rctx)` 保持签名与返回 `(any, error)`：构造 static 管线，返回 `(outcome.Result, outcome.Err)`；`execAgentTool` 保持外层预校验与 `map{"error": err.Error()}` 包装；
  - `execAITool`、`execChatTool`、`authorizeTool`、`aiApprovalHub` 保持为底层核心，不删除/不重写。
- **审批适配器**（`approval_adapter.go`，唯一事件发射点）：
  - `aiApprovalAdapter{s *Server; hub *aiApprovalHub; ctx iris.Context; userID int64; timeout time.Duration; run *aiRunState; onRequest func(map[string]any); onResolved func(map[string]any)}`，每次 `runToolWithApproval` 调用构造一次；`onRequest/onResolved` 内部调用既有 `emitRunEvent` + `emitApprovalShadow`（绑定当前 `w`/`run`/`ctx`）；`timeout` 生产取 `aiApprovalTimeout`，测试可覆盖；`RequestApproval(runCtx context.Context, req agent.ApprovalRequest)` 中 `runCtx` 必须为 `aiToolRunCtx(irisCtx)`（不是请求连接 ctx）：
    1. `req.SessionKey` 由调用方用 `aiApprovalScope(userID, run.sessionID)` 预先计算；`hub.allowed(SessionKey, req.ToolName)` 为真 → **不 create、不发 request**，仅 `emitRes({id, outcome:"approved", remembered:true})` → 返回 `{Decision:Approve, Outcome:"approved", Remembered:true, FromSessionAllow:true}`；
    2. `ch := hub.create(req.ID, userID, req.SessionKey, req.ToolName)` → **create 之后** `onRequest({id, name, arguments, rememberable})`；
    3. `timer := time.NewTimer(timeout); defer timer.Stop()`（停止后不 drain，缓冲 channel 不泄漏） + `select`：
       - `<-ch`：`decision==Decline` → 返回 `{Outcome:"declined", Error:"user declined this operation"}`；`Approve` → `Outcome:"approved"`；`AllowSession` → `Outcome:"approved", Remembered:(SessionKey!="")`；
       - `<-timer.C`：`hub.remove(req.ID)` → 返回 `{Decision:Decline, Outcome:"timeout", Error:"user did not confirm within 5 minutes, operation cancelled"}`；
       - `<-runCtx.Done()`：`hub.remove(req.ID)` + `slog.Info("ai approval aborted", "tool", req.ToolName, "reason", "run ended")` → 返回 `{Decision:Decline, Outcome:"run_ended", Error:"运行已结束，写操作已跳过"}`；
    4. 每个分支（除 allowed 短路只发 resolved 外）在返回前 `onResolved({id, outcome: <事件值>, remembered?: bool})`；**内部 `"run_ended"` 的事件值固定为 `"declined"`**，其余 `"approved"`/`"declined"`/`"timeout"` 原样；`remembered` 仅在 `AllowSession && SessionKey!=""` 或 allowed 短路时为 true；shadow 事件与 `emitRes` 成对同发；
  - `runToolWithApproval` 的 approval 阶段只调 adapter 并把 `Decision==Decline` 写为 `map{"error": outcome.Error}`；adapter 内事件顺序与现 `ai.go:1219-1279` 逐分支一致；
  - `handleAIApproval` HTTP 与 `aiApprovalHub` 代码不改。

### 5.2 非流式 Runtime 实现（`agent_runtime.go`）

- `serverAgentRuntime{s *Server}` 实现 `agent.Runtime`：
  - `Run(ctx, req, executor, sink)`：逐行迁移 `aiChatAgentWith` 的循环逻辑：
    - 工具列表：从 `req.Options[agentRunExtrasKey]` 取 `agentRunExtras.tools []aiTool`（由 `aiChatAgentWith` 用 `scheduledAgentTools` 生成，保持顺序、`update_state` 条件与 `aiToolsPayload` 格式）；为空返回 `"no usable tools in whitelist"`；
    - 默认网关 `s.cfg.AI.Chat.DefaultGateway()`，失败 `"AI not configured (ai.chat.gateways)"`；
    - `maxRounds := normalizeMaxRounds(req.MaxRounds)`；`system := req.System` 或 `defaultAgentSystem`；初始 messages `[system, user(prompt)]`；
    - 轮次循环：`forceAnswer := round >= maxRounds`；非末轮且 round>0 追加工具预算 system 提示（文案一致）；payload 的 `_thinking`/tools/tool_choice 构造一致；`s.aiChatRound(runCtx, gw, payload, onDelta)`（`runCtx` 即 `Run` 的 `ctx`，由 `aiChatAgentWith` 传入且已注入 grant；Runtime 不读取 `Options["toolCtx"]`）；usage 累加、reasoning 写入、失败/成功日志文案逐条一致；
    - 终止：`forceAnswer || finish != "tool_calls" || len(ToolCalls)==0` → `stripToolMarkers`、空正文判定（含 reasoning 前缀错误），返回 `RunResult{Content, Reasoning, Usage, Rounds, ToolCallsUsed}`；
    - 工具轮：`msgs` 追加 sanitized assistant 消息；遍历原始 `msg.ToolCalls` 调 `executor.ExecuteTool(runCtx, agent.ToolCall{...}, &req)`（server 的 executor 闭包调用 `s.execAgentTool`，保持白名单/预解析/static 管线/结果形状不变）；tool 消息 `summarizeToolResult + resultJSON`；统一经 `req.Logf` 输出与现 `logf` 相同的日志文案；`sink`（S5-1 为 nil）回调若提供按 §4.3 触发；
  - 不在 `internal/agent` 中调用 `capability.LLM` 或 `iris`；server 实现内部调用既有 `s.aiChatRound`（S4 已走 LLM Provider），因此 LLM 调用保持 capability seam。
- `Server.agentRuntime()`：`s.agentRT != nil` 返回；否则返回 `&serverAgentRuntime{s: s}`（临时实例无状态，不写回字段）。
- `aiChatAgentWith(opt, ctx, rctx)` 变薄适配（严格按 §4.3 归属，不再摇摆）：
  1. `tools := s.scheduledAgentTools(opt.ToolNames, rctx)`；构造 `effectiveGrant`（`opt.Grant` 克隆或旧兼容 grant）、`stepDef := pipeline.Definition{AllowWrite: mergeAllowWrite(opt.AllowWrite, opt.ToolNames)}`、`runCtx := withToolGrant(ctx, effectiveGrant)`；
  2. 构造 `agent.RunRequest{Kind: kindFromStepID(opt.StepID), StepID, OrgID/UserID 从 rctx（nil 时 0）, System: opt.System, Prompt: opt.Prompt, ToolNames: opt.ToolNames, Tools: descriptors(tools), MaxRounds: opt.MaxRounds, Thinking: opt.Thinking, Logf: func(format, args...){ if rctx != nil { rctx.Logf(opt.StepID, format, args...) } }, Options: map[string]any{agentRunExtrasKey: agentRunExtras{tools: tools}}}`；
  3. `executor := toolExecutorFunc(func(ctx context.Context, call agent.ToolCall, _ *agent.RunRequest) any { return s.execAgentTool(ctx, aiToolCall{ID: call.ID, Type: "function", Function: aiToolCallFunction{Name: call.Name, Arguments: call.Arguments}}, opt.ToolNames, stepDef, rctx) })`（捕获同一 `runCtx` 由 Runtime 传入的 ctx 即 runCtx）；
  4. `result, err := s.agentRuntime().Run(runCtx, req, executor, nil)`；返回 `result.Content, result.Reasoning, err`（错误路径 Content 为空、Reasoning/Usage 为部分累计）。`execPipelineLLM` 的 `rctx.SetReasoning` 保持调用方逻辑；`pet_reactor`/`mail_advice` 调用点不改。
- 调用方迁移清单：`execPipelineLLM`、`pet_reactor.go`、`mail_advice.go` **无需改调用代码**（继续调用 `aiChatAgentWith`，实际进入 Runtime）；设计验收将其视为经 Runtime；若需显式字段可加 `agentRT` 注入测试。

### 5.3 行为等价与安全不变量

- 授权：`authorizeTool` 判定表/profile/allowWrite/grant 嵌套交集/栈/深度全部原样；管线 guard 只调用不修改；static 的 `AllowApproval` 默认 false 保持“无界面审批”语义；interactive 的默认根 grant（`Profile:"chat", AllowApproval:true, Stack:["agent:chat"]`）保持。
- 审批：ID 复用 tool_call ID（一次对话唯一）、归属校验 userID、一次性 resolve、会话放行 TTL、拒绝/超时/运行结束文案与事件、复合工具根 grant 压栈/清理均保持。
- 工具执行：`execAITool` 的 panic 兜底、参数校验、审计、结果限长/降级、SSE/执行事件（chat）、`jobAllowWrite` 参数级预授权（email CC）保持；不新增/减少任何工具或字段。
- 上下文：`withToolContext` 的 userID/orgID/organization name/task scope/grant 注入、`aiToolRunCtx`、image/context pool 生命周期保持；管线闭包不跨请求复用。
- 非流式 Runtime：`aiChatAgentWith` 的日志文案/轮次/tool 消息/空响应错误/使用统计/reasoning 返回保持；`pet_reactor`/`mail_advice` 的 identity 置零与工具白名单保持；pipeline llm 步的 grant 与 `rctx.SetReasoning` 保持。

## 6. 文件边界

- 新增：
  - `internal/agent/{tool.go,approval.go,runtime.go}` 及同名测试（`tool_test.go`、`approval_test.go`、`runtime_test.go` 或合并按生产文件归属）；
  - `internal/server/{tool_pipeline.go,tool_pipeline_test.go,approval_adapter.go,approval_adapter_test.go,agent_runtime.go,agent_runtime_test.go}`；
- 修改（小）：
  - `internal/server/ai.go`（`runToolWithApproval` 委托 interactive 管线；`execChatTool`/`handleAIApproval` 行为不变）、`aijob_agent.go`（`aiChatAgentWith` 委托 Runtime；`execAgentTool` 外层预校验/包装保持）、`pipeline.go`（`execPipelineTool` 经 static 管线，签名/返回不变）、`server.go`（新增 `agentRT` 字段，默认 nil 懒构建）；
  - **零改文件（显式声明）**：`aichat.go`（仍调用 `runToolWithApproval`，不改外层逻辑）、`pet_reactor.go`/`mail_advice.go`（仍调用 `aiChatAgentWith`，经其进入 Runtime）、`app.go`（`agentRT` 懒构建无需 `newWithDeps` 装配）、`tool_registry.go`、`aiapproval.go`；
  - `CHANGELOG.md`；治理文档。
- 不改：`internal/capability/**`、`internal/events/**`、`internal/workspace/**`、`internal/pipeline/**`、`internal/db/**`、`internal/config/**`、`go.mod`、前端、路由、旧表、E2E 摘要（无迁移）。

## 7. 测试设计

| ID | 场景 | 断言（testify） | 位置 |
|---|---|---|---|
| T1 | 管线契约/顺序 | `internal/agent`：阶段按注册顺序执行；某阶段短路不调 next；错误透传；outcome 写入；并发 Run `-race`；空/单阶段行为 | `internal/agent/tool_test.go` |
| T2 | chat 工具管线回归 | 复用既有 chat/审批/SSE/执行事件测试全部通过（含 `TestAIWriteToolApprovalSessionAllow`、`TestRunToolWithApproval_RequestCancelKeepsWaiting`）；补充断言：读工具直接执行；写工具批准/拒绝/会话放行/超时（短 timeout 注入）/运行 ctx 取消的文案与事件：**会话已放行时无 `approval_request`** 仅 `approval_resolved{outcome:"approved",remembered:true}`；普通分支 `approval_request` 在 `hub.create` 之后、`approval_resolved` 之前；运行 ctx 取消事件 `outcome:"declined"`、错误 `"运行已结束，写操作已跳过"` 且 pending 被 remove；请求取消仍等待审批；timeout 文案与事件；shadow 事件与 `tool_result` 一致；deny（profile/allowedTools）不审批不执行；未知工具/非法 JSON/参数校验/panic 兜底/结果截断文案不变；复合工具根 grant 压栈清理 | `internal/server/tool_pipeline_test.go`（并跑既有 `aichat_test`/`ai_*`/`execution_shadow_test`） |
| T3 | 静态工具路径回归 | `execAgentTool`/`execPipelineTool`：白名单错误 `tool not allowed: x`；非法参数 `invalid tool arguments: ...`；未知工具 `unknown tool "x"`；写工具未授权 `write tool ... must be listed in allowWrite`；**未授权 + 非法文件 path 同时存在时先返回授权错误**（顺序）；单授权文件工具再报 path 校验错误；`jobAllowWrite`（hasGrant 与 def.AllowWrite 两分支）传入 send_email CC 授权；结果含 error 转 Go error；成功结果保持 | `internal/server/tool_pipeline_test.go`（并跑 `pipeline*`/`aijob_*` 既有测试） |
| T4 | 审批适配器 | 允许会话短路（不创建 pending、不发 request 事件、resolved remembered）；`create/resolve` approve/decline/allowSession remembered 语义；归属不符不改 pending；超时（短 timeout）返回文案/事件；ctx 取消（runCtx 非请求 ctx）返回 `运行已结束，写操作已跳过`、事件 `outcome:"declined"`、slog 记录、remove pending；timer 停止无泄漏（可测多次调用）；`rememberable = scope != ""`；无事件字段差异 | `internal/server/approval_adapter_test.go` |
| T5 | 非流式 Runtime 行为等价 | 既有 `aijob_agent_test`、`pipeline` llm/agent 测试、`pet_reactor_test`、`mail_advice_test` 全部通过；补充：fake Runtime 注入 `Server.agentRT` 断言 Run 请求字段（Kind/StepID/Tools/Logf/Options extras/Thinking/MaxRounds）且执行器回调被调用；空工具白名单/无网关/空响应错误文案；**错误路径 partial reasoning 保留且 Content 空**（`execPipelineLLM` 的 `SetReasoning` 有值）；日志完整文本（初始工具轮次上限、每轮、工具、最终、失败）；grant/runCtx 传播（executor 拿到带 grant 的 ctx）；`pet_reactor`/`mail_advice` 身份/白名单、`forceAnswer`、`update_state` 仅 JobID>0、`aiChatRound` 调用次数一致 | `internal/server/agent_runtime_test.go` |
| T6 | 可替换性 | fake `agent.Approver` 注入管线（不碰 `aiApprovalHub`）；fake `agent.ToolExecutor` 注入 Runtime（不执行真实工具）；fake `agent.Runtime` 注入 Server 被 `aiChatAgentWith` 使用 | `internal/agent/*_test.go`、`internal/server/*_test.go` |
| T7 | 范围/兼容 | `git diff --stat` 仅 §6 文件；无 `internal/capability`/`events`/`workspace`/`pipeline`/`db`/`config`/`go.mod` 变更；无新迁移（schema=33） | 实施/测试报告 |
| T8 | 回归/构建/烟测 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/agent ./internal/server ./internal/capability ./internal/config/... ./internal/events/... ./internal/workspace ./internal/db/... ./internal/pipeline/... ./cmd/workbench -count=1` PASS；`-race` 新增用例与既有 S4/S3 用例 PASS；`go build`/`go vet` PASS；临时二进制启动烟测 `/` 200、`/api/userinfo` 401、schema=33 | 实施/测试报告 |

## 8. 验收标准（S5-1）

1. 改动限定在 §6；无迁移/路由/前端/依赖/旧表；`CHANGELOG.md` 已补；
2. `internal/agent` 契约存在且零内部依赖；工具管线覆盖 interactive/static 两模式，chat/agent/pipeline 工具路径均经管线且既有行为/文案/事件零回归；
3. `aiChatAgentWith` 委托 `agent.Runtime`，pipeline llm/pet/mail_advice 经 Runtime 执行，日志/结果/失败文案一致；
4. 审批适配器保持 `aiApprovalHub` 全部语义（归属/一次性/会话放行/超时/取消）；
5. T1~T8 真实执行并通过（含既有全量、`-race`、构建、vet、烟测）；
6. 边界如实：S5-2（chat 流式主循环迁移、LLM 主 SSE 接入 capability、`ai_sessions` 双轨校验、web）不在本切片验收范围；独立实施审查无阻断后验收。

## 9. S5-2 预留路线（不在本次实施）

1. `internal/agent` 增加流式 Runtime/StreamingSink（delta/refine/tool/approval 事件、取消/断连恢复），`handleAIChat` 改为调用它；
2. `capability.LLM` 扩展原生流式请求能力，主对话与 `streamAIChatRefine` 改经 Provider；
3. 审批/事件进一步从 server observer 收敛到 Runtime Sink，同时保持 SSE 协议与 `ai_runs` 行为；
4. `ai_sessions.messages` 读取双轨：旧快照与 `events.Service.Messages` 对比校验（不改写读取路径），为后续切换提供证据。

## 10. 风险与回滚

| 风险 | 影响 | 缓解 |
|---|---|---|
| 三条入口错误文案/校验顺序被统一而回归 | 模型/前端可见文案变化 | 管线按模式参数化 pre/guard/execute，保留各自文案；T2/T3 逐项断言；不合并 chat/agent 解析逻辑 |
| 审批事件顺序/字段或语义变化 | 前端卡片/权限回归 | 适配器只搬运 `aiApprovalHub` 调用；审批事件由审批适配器的 `onRequest/onResolved` 保持字段；T2/T4 断言事件与归属/一次性/会话放行 |
| Runtime 迁移改变日志/门控/工具消息 | 定时/编排/桌宠/邮件行为回归 | 逐行迁移循环体；`aiChatAgentWith` 签名不变；既有测试 + fake Runtime 验证委托 |
| 管线闭包捕获 iris ctx 跨请求复用 | 上下文/goroutine 泄漏/串台 | 每次调用构造管线与闭包，不缓存带请求上下文的实例；测试并发/`-race` |
| `&Server{}` 测试字面量缺 `agentRT` | 测试 panic | `agentRuntime()` 懒构建无状态默认实现；所有构造入口 nil-safe |

**回滚**：撤销调用点改动与新增文件，恢复 `aiChatAgentWith`/`runToolWithApproval`/`execPipelineTool` 原实现；无 DB/数据兼容负担（无迁移）。

## 11. 待确认

无（灵活模式下按上述默认推进设计评审与实施；S5-2 另行授权）。
