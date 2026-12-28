# 流式 Runtime 与 LLM 流式能力（P1-S5-2）详细设计 V5 独立设计复审报告（第 5 轮）

## 首屏摘要（面向人）

- **一句话结论**：**CONDITIONAL PASS（0 项 BLOCKING）**。V5 已将第 4 轮要求的内容真正写入**规范性正文**：`§3.2:169` 开流后连接错误 SSE error 改用 `result.ErrMsg`，`:170` 非 200 仍用 `DetailMsg` 且 `slog` 使用 `result.StatusCode`（int）；`:169-171` 明确 `RawErr`/`StatusCode` 及失败分支 `RunStatus`/`runErrMsg`；`:172` 明确 `handleAIChat` 回填 `runStatus`/`runErrMsg`/`run.finalContent`/`trace`（含 `Trace []any` 类型断言转 `[]aiTraceStep`）；`:141,173` 明确 `WriteRaw` 的 `err==nil` 与断连继续运行语义；`:172` 将 `Open()` 错误按 `build` 失败处理。**B-02、B-03 已关闭**；B-01/B-04/B-05/B-06/B-07/B-08 保持关闭。仍有 N-01~N-04 非阻断项（V1~V3 文档残留、`ToolRound` 细节、Headers/fake 说明、`Open()` 非默认错误细节），建议清理后进入 S5-2A/B 实施授权。
- **当前状态**：`DEL-180` 第 5 轮独立设计复审完成（仅静态只读核对；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；`DEL-175` V5 可进入实施授权流程（按切片）。
- **用户需要做什么**：确认是否接受 CONDITIONAL PASS 并按 S5-2A/S5-2B 分别授予实施与测试权限；建议在实施前/实施中同步清理 N-01~N-04 文档细节。**本审查结论不代表用户批准、验收或提交授权。**
- **关键要点**：
  1. **B-02 关闭**：`§3.2:169` 明确 `build` → `ErrMsg="请求组装失败", RawErr=err`、`serverError(...,result.RawErr)`；`upstream` → `ErrMsg=aiUpstreamFailMsg, RawErr=err`，`!Opened` `slog.Error(...,"err",result.RawErr)`+`writeFailMsg(...,result.ErrMsg)`，`Opened` `emitRunEvent(..., {"msg": result.ErrMsg})`，与现 `aichat.go:195-201` 一致；`:170` 非 200 → `ErrMsg=上游返回 StatusText`、`DetailMsg=upstream StatusText:Snippet`、`StatusCode=resp.StatusCode`、`slog.Error(...,"status",result.StatusCode,...)`、`!Opened writeFailMsg(...,DetailMsg)`/`Opened emitRunEvent(...,DetailMsg)`，与 `aichat.go:209-220` 一致；`:171` 失败分支 `RunStatus="failed"`/`runErrMsg=ErrMsg`/`UpstreamFail`；`:172` 明确 `runStatus=result.RunStatus`、`runErrMsg=result.ErrMsg`、`run.finalContent=result.FinalContent`、`trace` 从 `result.Trace` 按 `aiTraceStep` 类型断言回填。
  2. **B-03 关闭**：`ChatSink.Event`（`:142`）仍为 `sseWriteEvent`+`run.addEvent`（不额外 flush）；`:143` `SSE` 仅 `sseWriteEvent`；`:174` `if usageSum.TotalTokens > 0 { sink.Event("usage", aiUsage) }` 条件/顺序与现 `aichat.go:273-276` 一致；`:175` `Done` 错误保持 `RunStatus="failed"`/`ErrMsg=""`、不 `Finish`；`:176` `Done` 成功设 `RunStatus="done"`/`FinalContent`/`Trace` 并 `Finish(ctx)`（`:124-125` 无参，由 server 读 `run.content.String()`）；`:141,173` `WriteRaw` 返回 `err==nil`，说明 `sseStreamWriter.Write` 吞错返回 `(len(p),nil)`，`!alive` 仅自定义 writer 出错时触发，保持断连后台继续运行（`sse.go:41-52`、`ai.go:1368-1388`、`aichat.go:133-136,228-239`）；`:172` `trace` 回填按类型断言 `v.(aiTraceStep)`，与 defer `run.addEvent("trace", trace)` 同源（`:177`）。
  3. **B-01/B-04/B-05/B-06/B-07/B-08 保持关闭**：`ToolRound`（`:102-123,178`）、自省范围（`:179`）、`StreamError`/Headers/`StatusText`/snippet/自省非 200（`:56-97`）、S5-2C 拆出（`:30,185` 及新阶段 MANIFEST）、`Usage` 复用 `runtime.go` 并补 tag（`§4:186`、`:177`）均保持；仅 N-01~N-04 文档/实现细节残留（V5 `§1.1:28`、`§2:46`、`§1.1:11` 及 Manifest/STAGES 仍有旧文，建议清理）。
  4. **非阻断**：N-01 `ToolRound` 的 `TTFTMs`/`DurationMs`、`prep.msgs` 回写、`iris.Context` 捕获未明说；N-02 V1~V3 文档残留（含 S5-2C 旧文）；N-03 `Headers` 调用方填充、`Gateway.Thinking`/fake LLM 说明；N-04 `Open()` 非默认错误只写 `RunStatus=failed, ErrKind=build`，未写 `ErrMsg`/`RawErr`/`DetailMsg`/HTTP 路径（默认实现恒 nil）。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-180` |
| Stage | `2026-12-28_streaming-runtime` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-28 |
| 文档类型 | `DESIGN_REVIEW`（第 5 轮） |
| 审查对象 | `DEL-175` 流式 Runtime 与 LLM 流式能力（P1-S5-2）详细设计 V5 |
| 前序审查 | `DEL-176`（第 1 轮 FAIL）、`DEL-177`（第 2 轮 FAIL）、`DEL-178`（第 3 轮 FAIL）、`DEL-179`（第 4 轮 FAIL：B-02/B-03 正文未落） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer，未参与 P1-S5-2 设计或实施；仅依据只读设计/治理文档、现状源码与只读命令独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或实施授权。 |
| 本轮结论 | **CONDITIONAL PASS（0 项 BLOCKING）**；B-02/B-03 已关闭，B-01/B-04/B-05/B-06/B-07/B-08 保持关闭；N-01~N-04 为 NON-BLOCKING |

---

## 审查对象版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest（受审） | `/data/workspace/workbench/.project-execution/stages/2026-12-28_streaming-runtime/MANIFEST.md` | V5 内容（`DEL-175` V5 SUBMITTED；`DEL-176`~`DEL-179` VERIFIED；`DEL-180` NOT_CREATED）；`:17` 仍 `Manifest Version：V1`，`:5,10-11` 仍有 S5-2C 旧文（N-02） |
| 详细设计（受审） | `/data/workspace/workbench/.project-execution/stages/2026-12-28_streaming-runtime/design/DESIGN_STREAMING_RUNTIME.md` | `DEL-175` V5（211 行） |
| 前序审查 | `.../review-reports/DESIGN_REVIEW_STREAMING_RUNTIME.md`、`..._ROUND2.md`、`..._ROUND3.md`、`..._ROUND4.md` | `DEL-176`~`DEL-179` |
| 启动决策 | `.../decisions/DECISION_RECORD_STREAMING_RUNTIME_DESIGN_SCOPE.md` | `DEL-174` / `DEC-20261228-009` |
| 拆出新阶段 | `.project-execution/stages/2026-12-28_web-session-verification/MANIFEST.md` | V1 / PLANNED |
| 项目索引 | `.project-execution/project-management/STAGES.md` | `:18` 仍含旧 `ai_sessions 双轨/web`；`:28` 新阶段行在规则段之后（N-02） |
| 源码基线 | git `HEAD` = `85935cb`；工作区仅既有治理改动/未跟踪阶段文档 | 只读 |
| 重点核对源码 | `internal/server/{aichat.go,ai.go,sse.go,capability_providers.go,tool_pipeline.go}`、`internal/capability/capability.go`、`internal/agent/runtime.go` | 只读 |

---

## 方法与限制

1. **只读静态对照**：逐行复核 V5 的 `§3.2:167-177`、`§3.1:53-97` 与第 4 轮 `B-02/B-03` 清单及现源码（`handleAIChat`/`forwardAIStream`/`run.emit`/`sseStreamWriter`/`runAIChatToolRound`/`agent.Usage`/`StreamError`）。
2. **只读命令**：`git status --short --untracked-files=all`、`git rev-parse --short HEAD`、`ls`、`sed`、`grep`；未运行测试/构建（设计未实施，无实现可验证），未修改任何文件。
3. **限制**：设计尚未实施；结论针对 V5 设计文本的可实现性、行为/协议等价与验收可验证性，不验证未来运行行为。

---

## B-02 / B-03 关闭核对

### B-02 — 错误分流 / `ErrMsg` vs `DetailMsg` / `RawErr`/`StatusCode` / `slog`/`serverError` / 结果回填：**已关闭**

| 检查点 | 结论 | 证据/说明 |
|---|---|---|
| `Opened` 连接错误 SSE error 用 `ErrMsg` | **已满足** | `§3.2:169` 对 `StreamError{Kind:"upstream"}` 规定 `ErrMsg=aiUpstreamFailMsg(runCtx,err), RawErr=err`；`Opened` 时 `emitRunEvent(w,run,"error",map{"msg": result.ErrMsg})`，明确“连接错误用 `ErrMsg`，与现 `aichat.go:195-201` 一致”；与现 `runErrMsg=aiUpstreamFailMsg` 发送一致（`aichat.go:196,200`）。变更记录 `:16` 与正文现已一致。 |
| 非 200 用 `DetailMsg`、`StatusCode`/`slog` int | **已满足** | `§3.2:170`：非 200 `ErrKind="upstream"`、`ErrMsg="上游返回 "+StatusText`、`DetailMsg=fmt.Sprintf("upstream %s: %s",StatusText,Snippet)`、`StatusCode=resp.StatusCode`；`slog.Error("ai upstream error","status",result.StatusCode,"model",gw.Model)`（int），与现 `aichat.go:209-220`（`status` 为 `resp.StatusCode`、msg 为 `DetailMsg`）一致；`ChatRunResult` `:155` 已有 `StatusCode int`。 |
| `RawErr` 在 `serverError`/`slog.Error` 中的使用 | **已满足** | `ChatRunResult` `:156` 增 `RawErr error`；`§3.2:169` build 分支显式 `RawErr=err`、`handleAIChat` 调 `serverError(..., result.RawErr)`；upstream 分支 `RawErr=err`、`!Opened` `slog.Error(...,"err",result.RawErr,...)`；`:171` 说明 `RawErr` 仅用于 HTTP 错误与日志、JSON 序列化忽略。 |
| `serverError`/`slog.Error` 与 `runStatus`/`runErrMsg`/defer 映射 | **已满足** | `§3.2:171` 所有失败分支 `RunStatus="failed"` 且 `runErrMsg=ErrMsg`；`§3.2:172` 明确 `handleAIChat` 在 `Run` 返回后、defer 前回填 `runStatus=result.RunStatus`、`runErrMsg=result.ErrMsg`、`run.finalContent=result.FinalContent`、`trace` 从 `result.Trace` 回填；`§3.2:175-177` 保持 `Done` 错误/成功与 `!alive` 的外层 defer 收尾语义，与现 `aichat.go:107-129,195-220,278-290` 对齐。 |
| 请求组装/build 错误文案 | **已满足** | `§3.2:168` `json.Marshal` 失败 → `RunStatus="failed", ErrKind="build", ErrMsg="请求组装失败", DetailMsg=err.Error()`，`handleAIChat` `serverError(..., "marshal ai payload failed", err)`；`:169` `StreamError build` → `ErrMsg="请求组装失败", RawErr=err`、`serverError(..., "build ai upstream request failed", result.RawErr)`；与现 `aichat.go:178-191` 对应。 |
| `UpstreamFail` | **已满足** | `§3.2:171` `UpstreamFail=(ErrKind=="upstream")`（含非 200），与 `:170` 非 200 `ErrKind="upstream"` 一致。 |

**B-02 结论：关闭。**

### B-03 — `Trace` 回填 / `WriteRaw`/`!alive` / `Open()` 错误 / usage/`Done`/`Finish`：**已关闭**

| 检查点 | 结论 | 证据/说明 |
|---|---|---|
| `ChatRunResult.Trace []any` → `[]aiTraceStep` 回填 | **已满足** | `§3.2:158` 明确元素为 `serverStreamingRuntime` 构造的 `aiTraceStep` 值；`§3.2:172` 明确在 `handleAIChat` `Run` 返回后、defer 前 `for _, v := range result.Trace { if step, ok := v.(aiTraceStep); ok { trace = append(trace, step) } }`，并说明与 defer `run.addEvent("trace", trace)` 同源；`§3.2:177` 外层 defer 仍执行 trace/`run.flush`/execution recorder 收尾，与现 `aichat.go:107-115,270-281` 一致。 |
| `run.finalContent`/`runStatus`/`runErrMsg` 回填 | **已满足** | `§3.2:172` 明确 `runStatus=result.RunStatus`、`runErrMsg=result.ErrMsg`、`run.finalContent=result.FinalContent`；`:176` `Done` 成功 `RunStatus="done", FinalContent=res.Content, Trace=trace`；`:171` 失败 `RunStatus="failed"`/`runErrMsg=ErrMsg`；与 `aichat.go:107-129,270-290` 对齐。 |
| `WriteRaw` 与 `forwardAIStream`/`sseStreamWriter` 吞错语义 | **已满足** | `§3.2:141` `WriteRaw` 返回 `err==nil`；`§3.2:173` 专门说明 `sseStreamWriter.Write` 吞错返回 `(len(p),nil)` → `WriteRaw=true` → `forwardAIStream` 不置 `!alive`、后台继续运行；仅自定义 writer 使 `io.WriteString` 返回非 nil error 时 `WriteRaw=false`/`!alive` 立即返回（外层 defer 收尾）。与 `internal/server/sse.go:41-52`、`internal/server/ai.go:1368-1388`、`internal/server/aichat.go:133-136,228-239` 一致。 |
| `Open()` 错误路径 | **已基本满足（N-04 细节）** | `§3.2:140` 默认实现恒 nil；`§3.2:172` 明确 `sink.Open()` 返回错误按未开流 `build` 失败处理（`RunStatus="failed", ErrKind="build"`）。尚未逐项写出该错误下的 `ErrMsg`/`DetailMsg`/`RawErr` 与 `serverError` 调用，但默认实现不会返回 error，属 N-04 非阻断细节。 |
| usage 条件/顺序与 `Done` 错误路径 | **已满足** | `§3.2:142` `Event`=`sseWriteEvent`+`run.addEvent`（不额外 flush）；`:143` `SSE` 仅 `sseWriteEvent`；`:174` `if usageSum.TotalTokens > 0 { sink.Event("usage", aiUsage) }`（保持 `aichat.go:273-276` 条件）；`:175` `Done` error → `Opened=true, RunStatus="failed", ErrMsg=""`、不设 done/不调用 `Finish`，defer 填默认 `"对话未完成（上游错误或运行中断）"`，与现 `aichat.go:278-280,107-129` 一致；`:176` `Done` 成功 `Finish(ctx)`（`:124-125` 无参，server 读取 `run.content.String()`）。 |
| `Usage`/`B-08` | **已满足** | `ChatRunResult.Usage Usage`（`:159`）复用既有 `internal/agent/runtime.go:20-25`；`:177` 声明补 snake_case JSON tag；`§4:186` 文件边界包含 `internal/agent/runtime.go`（不重复定义）；T2 `§5:195` 断言 `agent.Usage` JSON tag。 |

**B-03 结论：关闭（`Open()` 非默认错误细节保留为 N-04）。**

### B-01/B-04/B-05/B-06/B-07/B-08 保持关闭复核

| 项 | 状态 | 说明 |
|---|---|---|
| B-01 | **保持关闭** | `§3.2:102-123,178` 轮级 `ToolRound` 责任归属仍清晰（`runAIChatToolRound` 负责 assistant/SSE/执行事件/failures/消息/上限提示，`ChatRoundOutput.Failures` 回传）；N-01 仍有 `ChatRoundInput` 无 `TTFTMs`/`DurationMs` 而 `:178` 仍引用 `step.TTFTMs`/`DurationMs`、`prep.msgs` 回写与 `ToolRound` 的 `iris.Context` 捕获未写明（非阻断）。 |
| B-04 | **保持关闭（N-02 文档残留）** | `§3.2:179` 仍明确自省保留 server、仅 S5-2A 改经 `OpenStream`；`§2:46` 仍写“S5-2B 可复用 ChatSink 或保留 server 辅助”、`§1.1:28` 仍称 `handleAIChat` 只做请求校验/初始化/defer/sink/executor（未提自省分支），与 `:179` 不一致。 |
| B-05 | **保持关闭** | `§3.1:56-97` 的 `StreamError`（build/upstream）、Headers 白名单、`StatusText=resp.Status`、1024 字节 TrimSpace snippet、自省非 200 转换仍保持；N-03 的 `Headers` 调用方填充/`Gateway.Thinking`/fake 文件说明未完全列出。 |
| B-06/B-07 | **保持关闭（N-02 文档残留）** | `§1.1:30` 已拆出到 `2026-12-28_web-session-verification`，`§3`/`§5` 无双轨/`web` 设计；新阶段 `MANIFEST.md` 与 `STAGES.md:28` 已登记；V5 `§1.1:11`、本阶段 `MANIFEST.md:5,10-11`、`STAGES.md:18` 仍有 S5-2C 旧文。 |
| B-08 | **保持关闭** | `§3.2` 不再重复定义 `Usage`；`:159` `Usage Usage` 复用 `runtime.go`；`:177` 补 tag；`§4:186` 文件边界含 `runtime.go`。 |

---

## 新发现问题（如有）

未发现新的 BLOCKING；以下均维持 NON-BLOCKING（N-01~N-04 已合理记录）：

### N-01（NON-BLOCKING，S5-2B）`ToolRound` 的实现细节仍可澄清

- **证据**：V5 `§3.2:102-107` `ChatRoundInput` 仅 `Content/FinishReason/ToolCalls/Round/MaxRounds`；`:178` 仍写 adapter 转 `aiRoundResult{Content, ToolCalls, TTFTMs: step.TTFTMs, DurationMs: step.DurationMs}`（`step` 属 Runtime 局部，现 `runAIChatToolRound` 实际不使用 TTFT/Duration）；`:178` 调 `s.runAIChatToolRound(ctx, w, run, prep.msgs, res, round, maxRounds)` 未写 `prep.msgs, failures = ...` 回写（现调用点 `aichat.go:263` 有回写）；`ToolRound` 参数 `ctx context.Context` 与 `runAIChatToolRound` 首参 `iris.Context`（`aichat.go:551`）需明确 adapter 捕获原 `iris.Context`。
- **建议**：删除无用字段或补入 input；写明 `prep.msgs, failures = s.runAIChatToolRound(irisCtx,...)` 和 adapter 捕获 `iris.Context`。

### N-02（NON-BLOCKING，文档/治理）V1~V3 旧文与 Manifest/STAGES 元数据残留

- **证据**：V5 `§1.1:11` 仍列 `S5-2C`；`§1.1:28` 仍称 `handleAIChat` 只做校验/初始化/defer/sink/executor；`§2:46` 仍写“S5-2B 可复用 ChatSink 或保留 server 辅助（按切片验收）”；本阶段 `MANIFEST.md:5,10-11` 仍列 S5-2C/“三个切片独立验收”，`:17` 仍 `Manifest Version：V1`；`STAGES.md:18` 仍含旧 `ai_sessions 双轨/web`，`:28` 新阶段行在规则段之后。
- **建议**：统一清理为 S5-2A/B（S5-2C 在 `2026-12-28_web-session-verification`），并更新 Manifest 版本/交付物与 STAGES 表行。

### N-03（NON-BLOCKING，S5-2A/测试）Headers 调用方填充、`Gateway.Thinking` 与 fake 清单细节

- **证据**：V5 `§3.1:95-97` 仍用 `StreamRequest{...}` 省略，未明确 `handleAIChat`/`streamAIChatRefine` 写 `Headers` 中 `X-QA-Id`/`X-Session-Id` 的代码点与空值规则；`:93` 未说明 `buildAIChatPayload` 实际只按全局 `s.cfg.AI.Chat.Thinking` 写 thinking（`aichat.go:471-473`），`Round` 会消费 `_thinking`/`Gateway.Thinking`（`capability_providers.go:171-191`）；全仓库仅 `internal/server/capability_providers_test.go:285-298` 的 `fakeLLMProvider` 需补 `OpenStream`，设计未列文件及 fake 返回 `StreamResponse` 约定。
- **建议**：在 `§3.1` 补充 `Headers` 映射、OpenStream 不应用 Gateway.Thinking 的说明；在 T1 明确 fake 文件/行为。

### N-04（NON-BLOCKING，S5-2B）`Open()` 非默认错误路径的字段细节

- **证据**：V5 `§3.2:140` 默认实现恒 nil；`:172` 仅写 `sink.Open()` 错误按未开流 `build` 失败处理（`RunStatus="failed", ErrKind="build"`），未写 `ErrMsg`/`DetailMsg`/`RawErr`（是否复用 `StreamError`/`serverError("build...")`）及是否调用 `Finish`；因默认实现不会返回 error，当前不构成生产阻断。
- **建议**：若保持默认恒 nil，可在注释说明接口错误仅作未来自定义实现；否则补全该分支的错误字段/日志/收尾映射与 T2 夹具。

---

## 结论与是否可进入实施

- **整体结论**：**CONDITIONAL PASS（0 项 BLOCKING）**。
  - **B-02 已关闭**：`§3.2:169-172` 的 `ErrMsg`/`DetailMsg`、`RawErr`/`StatusCode`、`slog`/`serverError`、`runStatus`/`runErrMsg`/`run.finalContent` 回填已与现 `handleAIChat` 及源码逐项对齐。
  - **B-03 已关闭**：`Trace` 类型断言回填、`WriteRaw`/`!alive` 语义、`Open()` 错误按 `build` 失败、usage 条件/顺序、`Done` 错误、`Finish(ctx)` 与 `Usage` tag 均已在正文明确；`Open()` 非默认错误细节为 N-04。
  - **B-01/B-04/B-05/B-06/B-07/B-08 保持关闭**；N-01~N-04 为合理记录的非阻断项。
- **是否可进入实施**：**可进入实施授权流程（按 S5-2A、S5-2B 分别授权、分别验收）**。建议在实施前/实施中清理 N-01~N-04（尤其 N-02 文档旧文与 N-01 `ToolRound` 细节），并将本次审查与 N 项写入实施/验收记录；**本审查结论不代表用户批准、验收或提交/发布授权**。
- **声明**：本次仅静态审查与只读命令（`git status`/`git rev-parse`/`ls`/`sed`/`grep`；未运行测试/构建，设计未实施），未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件 `DESIGN_REVIEW_STREAMING_RUNTIME_ROUND5.md`（`DEL-180`）。`MANIFEST.md` 中 `DEL-180` 的登记与版本号由 Maintainer 后续按治理流程更新。
