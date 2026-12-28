# 流式 Runtime 与 LLM 流式能力（P1-S5-2）详细设计 V3 独立设计复审报告（第 3 轮）

## 首屏摘要（面向人）

- **一句话结论**：**FAIL**。V3 已实质关闭 `B-05`（`capability.StreamError` 区分 `build`/`upstream`、Headers 白名单、`StatusText=resp.Status`/1024 字节 TrimSpace snippet、自省非 200 转换）、`B-08`（移除重复 `Usage`，复用 `internal/agent/runtime.go` 并补 snake_case tag、文件边界含 `runtime.go`），并修复了 `B-03` 的 `ChatSink.Event`/usage 条件/`Done` 错误/`Finish` 无参/`Usage` tag 等大部分问题；但仍有 **2 项 BLOCKING 残留**：**B-02** 的 `Opened` 连接错误 SSE error 文案用 `DetailMsg` 而现实现用 `ErrMsg`、`ChatRunResult` 未携带 `StatusCode` 却要求 `handleAIChat` 记 `slog` 的 int `status`、`Run` 返回值/原始 error 供 `serverError`/`slog` 使用的契约仍未定义；**B-03** 的 `handleAIChat` 如何从 `ChatRunResult.Trace`/`FinalContent`/`RunStatus`/`ErrMsg` 回填 `trace`/`run.finalContent`/`runStatus`/`runErrMsg`（尤其 `Trace []any` vs `[]aiTraceStep`）以及 `ChatSink.WriteRaw` 的「返回是否存活」与 `!alive` 语义仍不明确，可能丢失 `ai_runs.events` 的 trace 或在断连时提前终止后台运行。另有 N-01~N-04（非阻断）。当前不可进入实施授权。
- **当前状态**：`DEL-178` 第 3 轮独立设计复审完成（仅静态只读核对；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；`DEL-175` V3 待修订。
- **用户需要做什么**：要求 Designer 修订 V4 关闭 `B-02`/`B-03` 残留并清理 N 项后再复审；在关闭前不授权任何切片实施。
- **关键要点**：
  1. **B-02 残留（BLOCKING）**：V3 `§3.2:91,167` 定义 `stream error`（`Kind="upstream"`）`ErrMsg=aiUpstreamFailMsg`、`DetailMsg=err.Error()`，且 `Opened` 时发 `error` 事件 `msg=DetailMsg`；但现主循环 `aiClient.Do` 已开流时发的是 `runErrMsg=aiUpstreamFailMsg`（`aichat.go:195-201`），不是 `err.Error()`；`§3.2:168` 要求 `slog.Error("ai upstream error","status",StatusCode,...)`（`StatusCode` int），但 `ChatRunResult`（`:148-158`）没有 `StatusCode` 字段，只有 `ChatStream.StatusCode`（`:130`），`handleAIChat`/Runtime 谁记 `slog` 未定义；`§3.2:167` 让 `handleAIChat` 用 `err` 调 `serverError`/`slog`，但 `Run` 返回的 `error` 在 marshal/build/upstream/non-200/opened 各路径是什么、原始 cause 如何传递未定义（`ChatRunResult` 只有字符串字段）。
  2. **B-03 残留（BLOCKING）**：V3 修复了 `ChatSink.Event`= `sseWriteEvent`+`run.addEvent` 不 flush（`:142`）、`usageSum.TotalTokens > 0` 条件（`:170`）、`Done` 失败不设 done/不 `Finish`（`:171`）、`Finish(ctx)` 无参由 server 读 `run.content.String()`（`:125,172`）、`Usage` tag；但 `§3.2:172-173` 只写 Runtime 返回 `Trace=trace`、外层 defer 仍 `run.addEvent("trace", trace)`，未写明 `handleAIChat` 如何把 `ChatRunResult.Trace []any` 转回 `run.addEvent` 所需 `[]aiTraceStep` 并赋给局部 `trace`，也未写明 `run.finalContent = result.FinalContent`、`runStatus = result.RunStatus`、`runErrMsg = result.ErrMsg` 的回填；若漏回填会丢失 trace/execution assistant content 或状态。另 `§3.2:141` 仍写 `WriteRaw`「返回是否存活」，而现 `forwardAIStream` 的 tap 是 `err==nil`（`ai.go:1368-1388`），且 `sseStreamWriter.Write` 在断连后仍返回 `len(p),nil` 只置 `alive=false`（`sse.go:41-52`），当前语义是断连后继续跑完落库（`aichat.go:133-136,228-239`）；若 V3 的 adapter 按 `sseStreamWriter.alive` 实现 `WriteRaw`，`!alive`（`:173`）会提前终止后台运行。`ChatSink.Open() error` 的错误处理仍未定义。
  3. **B-05 已关闭**：`StreamError{Kind,Err}`（`§3.1:70-76`）区分 `build`/`upstream`，`OpenStream` 对 marshal/NewRequest 失败返回 build、`aiClient.Do` 失败返回 upstream、非 200 返回 `StatusText=resp.Status`+1024 字节 TrimSpace snippet+`ErrKind="upstream"`（`:86-91`）；Headers 白名单仅非空 `X-QA-Id`/`X-Session-Id`（`:87`）；自省非 200 转 `"upstream %s: %s"`（`:92`）。N-05 仅剩 `StreamRequest.Headers` 调用方填充位置/`Gateway.Thinking` 说明等细节。
  4. **B-08 已关闭**：V3 `§3.2:101-163` 不再定义 `type Usage`，`ChatRunResult.Usage Usage` 复用 `internal/agent/runtime.go:20-25`（`:173` 明确补 snake_case tag），文件边界 `§4:182` 已包含 `internal/agent/runtime.go`；T2 断言 `agent.Usage` JSON tag。
  5. **B-01/B-04/B-06/B-07 保持关闭**：`B-01` `ToolRound` 责任仍清晰，但 N-01 仍有 `ChatRoundInput` 缺 `TTFTMs`/`DurationMs` 而 `§3.2:174` 引用 `step.TTFTMs`/`DurationMs`、`prep.msgs` 回写和 `iris.Context` 捕获未写明；`B-04` 核心范围仍由 `§3.2:175` 明确，但 `§1.1:28`/`§2:46` 仍旧文（N-02）；`B-06/B-07` 已拆出，但 `§1.1:11`、`MANIFEST.md:5,10-11`、`STAGES.md:18` 仍有 S5-2C 旧文（N-03）。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-178` |
| Stage | `2026-12-28_streaming-runtime` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-28 |
| 文档类型 | `DESIGN_REVIEW`（第 3 轮） |
| 审查对象 | `DEL-175` 流式 Runtime 与 LLM 流式能力（P1-S5-2）详细设计 V3 |
| 前序审查 | `DEL-176` 第 1 轮（FAIL：B-01~B-07）；`DEL-177` 第 2 轮（FAIL：B-02/B-03/B-05 残留 + B-08） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer，未参与 P1-S5-2 设计或实施；仅依据只读设计/治理文档、现状源码与只读命令独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或实施授权。 |
| 本轮结论 | **FAIL**（2 项 BLOCKING 残留：B-02、B-03；B-05、B-08 已关闭；B-01/B-04/B-06/B-07 保持关闭；N-01~N-04 NON-BLOCKING） |

---

## 审查对象版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest（受审） | `/data/workspace/workbench/.project-execution/stages/2026-12-28_streaming-runtime/MANIFEST.md` | V3 内容（`DEL-175` V3 SUBMITTED；`DEL-176`/`DEL-177` VERIFIED；`DEL-178` NOT_CREATED）；`:17` 仍 `Manifest Version：V1`，`:5,10-11` 仍 S5-2C 旧文（N-03） |
| 详细设计（受审） | `/data/workspace/workbench/.project-execution/stages/2026-12-28_streaming-runtime/design/DESIGN_STREAMING_RUNTIME.md` | `DEL-175` V3（207 行） |
| 第 1/2 轮审查 | `.../review-reports/DESIGN_REVIEW_STREAMING_RUNTIME.md`、`.../DESIGN_REVIEW_STREAMING_RUNTIME_ROUND2.md` | `DEL-176` / `DEL-177` |
| 启动决策 | `.../decisions/DECISION_RECORD_STREAMING_RUNTIME_DESIGN_SCOPE.md` | `DEL-174` / `DEC-20261228-009` |
| 拆出新阶段 | `.project-execution/stages/2026-12-28_web-session-verification/MANIFEST.md` | V1 / PLANNED |
| 项目索引 | `.project-execution/project-management/STAGES.md` | `:18` 仍含旧 `ai_sessions 双轨/web`；`:28` 新阶段行在规则段之后（N-03） |
| 源码基线 | git `HEAD` = `85935cb`；工作区仅既有治理改动/未跟踪阶段文档 | 只读 |
| 重点核对源码 | `internal/capability/capability.go`、`internal/server/{capability_providers.go,aichat.go,ai.go,sse.go,tool_pipeline.go,approval_adapter.go}`、`internal/agent/{runtime.go,tool.go,approval.go}`、相关测试 | 只读 |

---

## 方法与限制

1. **只读静态对照**：逐项核对 V3 对第 2 轮 `B-02/B-03/B-05/B-08` 的整改，并对照 `handleAIChat`/`streamAIChatRefine`/`runAIChatToolRound`/`forwardAIStream`/`run.emit`/`sseWriteEvent`/`sseStreamWriter`/`aiUsage`/`agent.Usage`/`aiClient` 现源码；同时检查全文 V1/V2 残留与新问题。
2. **只读命令**：`git status --short --untracked-files=all`、`git rev-parse --short HEAD`、`ls`、`sed`、`grep`；未运行测试/构建（设计未实施，无实现可验证），未修改任何文件。
3. **限制**：设计尚未实施；结论针对 V3 文本的可实现性、行为/协议等价与验收可验证性，不验证未来运行行为。

---

## B-02/B-03/B-05/B-08 关闭核对

### B-02 — 错误分流 / `ErrKind` / `UpstreamFail` / `ErrMsg` / `DetailMsg` / `StatusCode` / `slog` / `serverError` / `runStatus`/defer：**未完全关闭（BLOCKING 残留）**

| 检查点 | 结论 | 证据/说明 |
|---|---|---|
| `StreamError` 区分 `build`/`upstream` | **已满足** | `§3.1:70-76` 定义 `capability.StreamError`；`:86` marshal/NewRequest 失败 → `Kind:"build"`；`:88` `aiClient.Do` 失败 → `Kind:"upstream"`；`:91` 映射 `ErrKind`/`ErrMsg`（build=`"请求组装失败"`，upstream=`aiUpstreamFailMsg`）。 |
| 非 200 `ErrKind`/`UpstreamFail`/`ErrMsg`/`DetailMsg` | **已满足** | `§3.1:89` 返回 `StreamResponse{StatusCode, StatusText: resp.Status, Snippet, ErrKind:"upstream"}`；`:91` `ErrMsg="上游返回 "+StatusText`、`DetailMsg="upstream %s: %s"`、`UpstreamFail=(ErrKind=="upstream")`；`:168` 与 `aichat.go:209-220` 文案一致。 |
| `slog` 的 `status` 字段为 int | **未完全满足（StatusCode 不可得）** | `§3.2:168` 要求 `slog.Error("ai upstream error","status",StatusCode,"model",gw.Model)`（int），与现 `aichat.go:214` 的 `resp.StatusCode` 字段类型一致；但 `ChatRunResult`（`:148-158`）**没有 `StatusCode` 字段**，仅 `ChatStream`（`:130`）有 `StatusCode`；`§3.2:168` 归在“逐项保持现 `handleAIChat`”错误分流下，若 `slog` 在 `handleAIChat` 外层执行则取不到 `StatusCode`（若由 Runtime 内部记日志亦未明确归属）。 |
| `Opened` 连接错误 SSE error 文案 | **未满足（与现实现不一致）** | `§3.2:91` 对 `upstream` 定义 `ErrMsg=aiUpstreamFailMsg(runCtx,err)`、`DetailMsg=err.Error()`；`:167` 规定 `Opened` 时发 `emitRunEvent(w,run,"error",map{"msg":DetailMsg})`。现主循环 `aiClient.Do` 失败且已开流时发的是 `{"msg": runErrMsg}`（`runErrMsg=aiUpstreamFailMsg(runCtx,err)`，`aichat.go:195-201`），不是原始 `err.Error()`；V3 未说明主循环此分支应改用 `ErrMsg`，会导致已开流连接错误的 SSE 文案变化。 |
| `Run` 错误返回值 / 原始 `err` 供 `serverError`/`slog` | **未定义（可实现性缺口）** | `§3.2:167` 让 `handleAIChat` 调 `serverError(ctx,"build ai upstream request failed", err)`、`slog.Error("ai upstream request failed","err",err,"model",gw.Model)`；但 `StreamingRuntime.Run` 返回 `(ChatRunResult,error)`（`:160-162`），`ChatRunResult`（`:148-158`）只有 `ErrMsg`/`DetailMsg` 字符串、无原始 `error`；V3 未说明 marshal/build/upstream/non-200/已开流各分支 `Run` 返回的 `error` 是什么、如何传 `*StreamError` 原始 cause 给 `serverError`/`slog`。 |
| `runStatus`/defer 收尾 | **部分满足** | `§3.2:169` 规定所有失败分支 `RunStatus="failed"` 且 `runErrMsg=ErrMsg`；`:171` `Done` 错误 `Opened=true, RunStatus="failed", ErrMsg=""`（defer 填默认）；`:172` 成功 `RunStatus="done"`；`:173` 外层 defer 保留。但 `handleAIChat` 如何把 `result.RunStatus`/`result.ErrMsg`/`result.FinalContent` 回填外层局部变量未明确（见 B-03）。 |
| `StreamResponse.ErrKind`/`StatusCode` 字段语义 | **已满足（但结果侧缺 StatusCode）** | `§3.1:62-68` 明确非 200 `ErrKind="upstream"`、200 为空；`§3.2:168` 的 `StatusCode` 在结果侧缺失见上。 |

**B-02 结论：未完全关闭（BLOCKING 残留：`Opened` 连接错误文案、`StatusCode`/`slog` 归属、`Run` raw error 返回）。**

### B-03 — `ChatSink.Event`/SSE/usage/`Done`/`Finish`/`Usage`/trace 回填：**部分关闭（BLOCKING 残留：trace/运行结果回填与 `WriteRaw`/`!alive`）**

| 检查点 | 结论 | 证据/说明 |
|---|---|---|
| `ChatSink.Event` 不重复 addEvent、不额外 flush | **已满足** | `§3.2:142`：`Event` = `sseWriteEvent(w,name,data)` + `run.addEvent(name,data)`（不触发额外 flush），与现 usage 代码顺序一致（`aichat.go:273-276`）；`:143` `SSE` 仅 `sseWriteEvent`，trace 由 defer 补记。 |
| `usageSum.TotalTokens > 0` 条件 | **已满足** | `§3.2:170` 明确 `if usageSum.TotalTokens > 0 { sink.Event("usage", aiUsage) }`，保持现 `aichat.go:273-276` 条件。 |
| `Done` 错误路径 | **已满足** | `§3.2:171` `Done` error → `Opened=true, RunStatus="failed", ErrMsg=""`、不设 done、不调用 `Finish`（defer 填默认 `"对话未完成..."`），与现 `aichat.go:278-280`/defer 一致。 |
| `Finish` 无参 / 内容口径 / `Usage` tag | **已满足** | `§3.2:124-125` `Finish func(ctx context.Context)`；`:172` `Finish(ctx)` 由 server 适配层读取 `run.content.String()`；`:155` `FinalContent=res.Content` 独立语义；`:173`/`§4:182` `internal/agent/runtime.go` 的 `Usage` 补 snake_case tag。 |
| trace 顺序与回填 | **未完全满足（BLOCKING 残留）** | `§3.2:170` 最终 `sink.SSE("trace", trace)` + 外层 defer `run.addEvent("trace", trace)`（`:173`）；但 `ChatRunResult.Trace []any`（`:156`）与现 `trace []aiTraceStep`（`aichat.go:297-311`）类型不同；V3 未说明 `handleAIChat` 在 `Run` 返回后如何将 `result.Trace` 转换/赋值给外层 `trace`，也未明确 `run.finalContent = result.FinalContent`、`runStatus = result.RunStatus`、`runErrMsg = result.ErrMsg` 的赋值（`:169,172-173` 只规定 result 字段和 defer 保留）。若未回填，`ai_runs.events` 缺失 trace、execution recorder 的 `assistant.message` content/终态错误。 |
| `WriteRaw`/`!alive` 语义 | **未明确定义（风险）** | `§3.2:141` 仍写 `WriteRaw(line) bool // 镜像原始 SSE 行（io.WriteString+w.Flush），返回是否存活`；`:173` `!alive` 立即返回 `Opened=true, RunStatus="failed"`。现 `forwardAIStream` 的 tap 仅在 `io.WriteString` 返回非 nil error 时返回 false（`ai.go:1368-1388`），而 `sseStreamWriter.Write` 即使底层断连也返回 `len(p),nil`、只置 `alive=false`（`sse.go:41-52`），故当前行为是断连后循环继续跑完并落库（`aichat.go:133-136,228-239`），`!alive` 不对 `sseStreamWriter` 触发。若 adapter 把 `WriteRaw` 实现为读取 `sseStreamWriter.alive`，会在断连时触发 `!alive` 提前结束运行，违反“断连后继续运行与轮询恢复”；需明确 `WriteRaw` 返回 `err==nil`（而非 writer alive），并明确 `Open() error` 的错误路径。 |
| `Usage` JSON tag / `B-08` | **已满足** | `§3.2` 无重复 `type Usage`，`ChatRunResult.Usage Usage` 复用 `internal/agent/runtime.go:20-25`；`:173` 声明补 snake_case tag；`§4:182` 文件边界包含 `internal/agent/runtime.go`；`B-08` 关闭。 |

**B-03 结论：部分关闭（`Event`/usage 条件/`Done`/`Finish`/`Usage` 已修；trace/结果回填与 `WriteRaw`/`!alive` 仍为 BLOCKING 残留）。**

### B-05 — `OpenStream` `StreamError`/headers/`StatusText`/snippet/自省非 200：**已关闭**

| 检查点 | 结论 | 证据/说明 |
|---|---|---|
| `build`/`upstream` 错误分类 | **已满足** | `§3.1:70-76` `StreamError{Kind,Err}` + `Unwrap`；`:86` marshal/NewRequest → `Kind:"build"`；`:88` `aiClient.Do` → `Kind:"upstream"`；`:91` 映射 `ErrKind`/`ErrMsg`/`DetailMsg`，与第 2 轮 B-02/B-05 分类缺口对应。 |
| Headers 白名单 | **已满足** | `§3.1:87` 仅白名单拷贝非空 `X-QA-Id`/`X-Session-Id`，不得覆盖 `Authorization`/`Accept`/`X-Model-Request-Id` 等基础头。 |
| `StatusText`/snippet/自省非 200 | **已满足** | `§3.1:64` `StatusText` 必须等于 `net/http resp.Status`；`:89` 非 200 用 `io.LimitReader(resp.Body,1024)` + `strings.TrimSpace` + close；`:92` 自省返回 `fmt.Errorf("upstream %s: %s", resp.StatusText, resp.Snippet)` 与现 `aichat.go:646` 一致。 |
| 细节 | **N-04** | `§3.1:95` 仅以 `StreamRequest{...}` 省略；实际 `handleAIChat`/`streamAIChatRefine` 将 `req.QAId`/`req.SessionId` 填入 `Headers` 的字段映射、`Gateway.Thinking` 在 `OpenStream` 不生效的文档化（V3 `:93` 未明说）和 S4 fake LLM 文件/行为（仅 `internal/server/capability_providers_test.go:285-298` 的 `fakeLLMProvider` 需补 `OpenStream`）仍建议明确；不阻断。 |

**B-05 结论：关闭。**

### B-08 — `internal/agent/streaming.go` 重复定义 `Usage`：**已关闭**

- V3 `§3.2:101-163` 不再出现在 `streaming.go` 定义 `type Usage`；`:157` `ChatRunResult.Usage Usage` 复用既有 `internal/agent/runtime.go:20-25`；`:173` 明确给 `agent.Usage` 补 snake_case JSON tag；`§4:182` S5-2B 文件边界已加入 `internal/agent/runtime.go`（标注“Usage 补 JSON tag，不重复定义”）。T2 `§5:191` 增加 `agent.Usage` JSON tag 断言。重复类型/文件边界问题关闭。

### B-01/B-04/B-06/B-07 保持关闭复核

- **B-01**：V3 `§3.2:102-123,174` 保持轮级 `ToolRound`（server 适配器转 `aiRoundResult` 调 `runAIChatToolRound`，`ChatRoundOutput.Failures`），责任归属仍清晰；N-01 仍有 `ChatRoundInput` 缺 `TTFTMs`/`DurationMs` 而 `:174` 引用 `step.TTFTMs`/`DurationMs`、`prep.msgs` 回写及 `ToolRound(ctx context.Context)` 捕获 `iris.Context` 的细节未明确（非阻断，但建议 V4 清理）。
- **B-04**：V3 `§3.2:175` 仍明确自省保留 server、仅 S5-2A 迁 OpenStream；`§2:46` 仍写“可复用 ChatSink 或保留 server 辅助”、`§1.1:28` 仍称 `handleAIChat` 只做请求校验/初始化/defer/sink/executor（未提自省分支），属 N-02 文档残留。
- **B-06/B-07**：V3 `§1.1:30`、`§3`/`§5` 不再包含双轨校验/`web` Provider 设计；新阶段 `2026-12-28_web-session-verification/MANIFEST.md` 已创建（PLANNED），`STAGES.md:28` 已登记；V3 `§1.1:11`、`MANIFEST.md:5,10-11`、`STAGES.md:18` 仍有 S5-2C 旧文，属 N-03 文档/治理残留，核心设计关闭。

---

## 新发现问题（如有）

### N-01（NON-BLOCKING，S5-2B）`ToolRound` 实现细节仍不完整

- **证据**：V3 `§3.2:102-107` `ChatRoundInput` 仅 `Content/FinishReason/ToolCalls/Round/MaxRounds`；`:174` 仍要求 adapter 转 `aiRoundResult{Content, ToolCalls, TTFTMs: step.TTFTMs, DurationMs: step.DurationMs}`，但 `step` 属 Runtime 局部、`ChatRoundInput` 无对应字段（现 `runAIChatToolRound` 实际不使用 TTFT/Duration）；`:174` 调 `s.runAIChatToolRound(ctx, w, run, prep.msgs, res, round, maxRounds)` 未写 `prep.msgs, failures = ...` 回写（现调用点 `aichat.go:263` 有回写）；`ToolRound` 的 `ctx context.Context` 与 `runAIChatToolRound` 首参 `iris.Context`（`aichat.go:551`）需明确 adapter 捕获 `iris.Context`。
- **建议**：删除无用 TTFT/Duration 字段或补入 input；写明 `prep.msgs, failures = s.runAIChatToolRound(irisCtx,...)`；在 `ChatRequest` 注释说明 adapter 捕获 `iris.Context`/`w`/`run`/`prep`。

### N-02（NON-BLOCKING，文档）`B-04` 与 `B-03` 的 V1/V2 残留表述

- **证据**：V3 `§1.1:28` 仍称 `handleAIChat` 只做请求校验/初始化/defer/sink/executor（遗漏自省分支保留）；`§2:46` 仍写“S5-2B 可复用 ChatSink 或保留 server 辅助（按切片验收）”，与 `§3.2:175` 相反；`:16` 变更记录称 S5-2C 拆出，但 `§1.1:11` 仍列 `S5-2C`。
- **建议**：统一 `§1.1`/`§2`/Manifest/STAGES 为 S5-2A/B（自省 S5-2A 迁 OpenStream、S5-2B 保留 server；S5-2C 移到 S5-3）。

### N-03（NON-BLOCKING，治理/文档）Manifest/STAGES 的 S5-2C 旧文、版本与表格位置

- **证据**：本阶段 `MANIFEST.md:5` 称“后续切片做 ai_sessions 双轨校验与 web”、`:10` 列 S5-2C、`:11` 称“三个切片独立验收”，与 `:6,35` 的“B-06/B-07 已拆出/ S5-2C 拆出”冲突；`:17` 仍 `Manifest Version：V1`；`STAGES.md:18` 本阶段行仍描述 `+ ai_sessions 双轨/web`，新阶段行 `:28` 追加在“规则”段之后、不在原索引表内；`DEL-178` 行仍 `NOT_CREATED`（本报告创建后由 Maintainer 登记）。
- **建议**：Maintainer 更新 Manifest 版本号/摘要与交付物状态，整理 STAGES 表行，移除本阶段 S5-2C 旧文。

### N-04（NON-BLOCKING，S5-2A/测试）`OpenStream` 的 Headers 调用方填充、`Gateway.Thinking` 与 fake 清单

- **证据**：V3 `§3.1:95` 仅写 `StreamRequest{...}` 省略，未明确 `handleAIChat`/`streamAIChatRefine` 将 `req.QAId`/`SessionId` 映射到 `Headers` 的具体字段/非空条件；`:93` 未说明 `buildAIChatPayload` 实际仅按全局 `s.cfg.AI.Chat.Thinking` 生成 `chat_template_kwargs`（`aichat.go:471-473`），而 `Round` 会消费 `_thinking`/`Gateway.Thinking`（`capability_providers.go:171-191`），应明确 OpenStream 不应用网关 Thinking 是保留现状的决定；全仓库仅 `internal/server/capability_providers_test.go:285-298` 的 `fakeLLMProvider` 需要补 `OpenStream`，设计 `§3.1:93` 未列文件/fake 返回行为。
- **建议**：在 `§3.1` 补充 `Headers` 填充示例与 `Gateway.Thinking` 说明，在 T1 增加对应断言并列出 fake 文件/行为。

---

## 结论与是否可进入实施

- **整体结论**：**FAIL**。
  - **B-02 残留（BLOCKING）**：`Opened` 连接错误的 SSE error 文案设计为 `DetailMsg=err.Error()`，与现 `runErrMsg=aiUpstreamFailMsg`（`aichat.go:195-201`）不一致；`slog.Error("ai upstream error","status",StatusCode,...)` 所需的 `StatusCode` 未出现在 `ChatRunResult`（`:148-158`）且 slog 归属不清；`Run` 返回值/原始 `error` 供 `serverError`/`slog` 使用的契约未定义。
  - **B-03 残留（BLOCKING）**：`ChatRunResult.Trace []any` → `handleAIChat` 局部 `trace []aiTraceStep` /外层 defer `run.addEvent("trace", trace)` 的回填，以及 `run.finalContent`/`runStatus`/`runErrMsg` 从 result 的赋值未写明；`ChatSink.WriteRaw` 的“返回是否存活”与现 `forwardAIStream` 的 `err==nil`/`sseStreamWriter` 吞写失败语义冲突，可能使断连触发 `!alive` 提前停止后台运行；`ChatSink.Open()` 错误路径未定义。
  - **B-05、B-08 已关闭**；B-01/B-04/B-06/B-07 保持关闭（N-01~N-04 为非阻断清理项）。
- **是否可进入实施**：**否（当前不可进入任何切片实施授权）**。需 Designer 修订 V4 处理 B-02/B-03 残留并清理 N-01~N-04，再提交第 4 轮独立设计复审；S5-2A/B 分别授权、分别验收。**本审查结论不代表用户批准、验收或实施/提交授权**。
- **声明**：本次仅静态审查与只读命令（`git status`/`git rev-parse`/`ls`/`sed`/`grep`；未运行测试/构建，设计未实施），未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件 `DESIGN_REVIEW_STREAMING_RUNTIME_ROUND3.md`（`DEL-178`）。`MANIFEST.md` 中 `DEL-178` 的登记与版本号由 Maintainer 后续按治理流程更新。
