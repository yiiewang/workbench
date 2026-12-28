# 流式 Runtime 与 LLM 流式能力（P1-S5-2）详细设计 V4 独立设计复审报告（第 4 轮）

## 首屏摘要（面向人）

- **一句话结论**：**FAIL**。V4 变更记录声称已关闭 `B-02`/`B-03`，且正文已补 `ChatRunResult.StatusCode`/`RawErr`、`Trace []any` 注释、`WriteRaw` 的 `err==nil` 语义与 `Open()` 默认恒 nil；但**规范性正文未同步完成**：`§3.2:169` 仍写开流后连接错误 SSE error 用 `DetailMsg`（与变更记录 `:16` 的“用 `ErrMsg`”及现 `aichat.go:195-201` 相反），`§3.2:168-169,171` 仍用未定义的 `err` 而非 `result.RawErr`；`§3.2:172-175` 仍未写明 `handleAIChat` 如何把 `ChatRunResult.Trace []any` 转回 `[]aiTraceStep`、`run.finalContent`/`runStatus`/`runErrMsg` 如何从 result 回填；`Open()` 错误按 `build` 的路径只出现在变更记录而未落到正文。**B-02、B-03 仍有 BLOCKING 残留**；B-05/B-08 已关闭，B-01/B-04/B-06/B-07 保持关闭（另有 N-01~N-04 非阻断）。当前不可进入实施授权。
- **当前状态**：`DEL-179` 第 4 轮独立设计复审完成（仅静态只读核对；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；`DEL-175` V4 待修订。
- **用户需要做什么**：要求 Designer 修订 V5（或勘误正文），使正文与变更记录一致并关闭 `B-02`/`B-03` 残留、清理 N 项，再复审；在此之前不授权实施。
- **关键要点**：
  1. **B-02 残留（BLOCKING）**：`§3.2:169` 仍规定 `Stream` 返回 `*StreamError{Kind:"upstream"}` 且 `Opened` 时发 `error` 事件 `{"msg": DetailMsg}`，而 `§3.1:91` 定义 `DetailMsg=err.Error()`；现 `aichat.go:195-201` 在 `aiClient.Do` 已开流时发的是 `runErrMsg=aiUpstreamFailMsg(runCtx,err)`。变更记录 `:16` 声称改为 `ErrMsg`，但正文未改，直接自相矛盾。`ChatRunResult` 虽新增 `StatusCode`（`:155`）与 `RawErr`（`:156`），但 `§3.2:168-169` 的 `handleAIChat` 仍写 `serverError(..., err)`/`slog.Error(..., "err", err, ...)`，未说明 `err` 来自 `Run` 返回 error 还是 `result.RawErr`；`§3.2:170` 的 `StatusCode` 也不能仅凭字段存在证明 `handleAIChat` 会回填使用；`§3.2:171` 只写 `RunStatus="failed"`/`runErrMsg=ErrMsg`，未写 `handleAIChat` 对 `runStatus`/`runErrMsg`/`run.finalContent` 的赋值。
  2. **B-03 残留（BLOCKING）**：`§3.2:141` 已明确 `WriteRaw` 返回 `err==nil`（与 `forwardAIStream`/`sseStreamWriter` 吞错后继续运行一致），`Event`/`usage` 条件/`Done` 错误/`Finish(ctx)` 仍保持 V3 修复；但 `§3.2:158` 仅以注释称 `Trace []any` 元素为 `aiTraceStep`，`:172-175` 只写 Runtime `Trace=trace` 与外层 defer `run.addEvent("trace", trace)`，**没有写出 `handleAIChat` 将 `result.Trace` 转换为 `[]aiTraceStep` 回填局部 `trace`，也没有写出 `run.finalContent=result.FinalContent`、`runStatus=result.RunStatus`、`runErrMsg=result.ErrMsg` 的赋值**；变更记录 `:16` 声称已明确，但正文无对应步骤。`Open()` 错误仅在 `:16` 声称按 `build` 处理，正文 `§3.2:140` 只写默认实现恒 nil，未给错误映射/测试路径。
  3. **B-05/B-08 已关闭；B-01/B-04/B-06/B-07 保持关闭**：`B-05` 的 `StreamError`/headers 白名单/`StatusText`/snippet/自省非 200 已在 `§3.1:56-97` 保持；`B-08` 的重复 `Usage` 仍在 V4 中移除（`§3.2` 无 `type Usage`，文件边界 `§4:184` 含 `runtime.go`）；`B-01` 的 `ToolRound` 责任归属仍明确（N-01 细节仍在），`B-04` 的核心范围仍明确（`§2:46`/`§1.1:28` 旧文 N-02 仍在），`B-06/B-07` 已拆出（V4 `§1.1:11`/Manifest/STAGES 旧文 N-03 仍在）。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-179` |
| Stage | `2026-12-28_streaming-runtime` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-28 |
| 文档类型 | `DESIGN_REVIEW`（第 4 轮） |
| 审查对象 | `DEL-175` 流式 Runtime 与 LLM 流式能力（P1-S5-2）详细设计 V4 |
| 前序审查 | `DEL-176`（第 1 轮 FAIL）、`DEL-177`（第 2 轮 FAIL）、`DEL-178`（第 3 轮 FAIL：B-02/B-03 残留） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer，未参与 P1-S5-2 设计或实施；仅依据只读设计/治理文档、现状源码与只读命令独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或实施授权。 |
| 本轮结论 | **FAIL**（2 项 BLOCKING 残留：B-02、B-03；B-05、B-08 已关闭；B-01/B-04/B-06/B-07 保持关闭；N-01~N-04 NON-BLOCKING） |

---

## 审查对象版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest（受审） | `/data/workspace/workbench/.project-execution/stages/2026-12-28_streaming-runtime/MANIFEST.md` | V4 内容（`DEL-175` V4 SUBMITTED；`DEL-176`~`DEL-178` VERIFIED；`DEL-179` NOT_CREATED）；`:17` 仍 `Manifest Version：V1`，`:5,10-11` 仍有 S5-2C 旧文（N-03） |
| 详细设计（受审） | `/data/workspace/workbench/.project-execution/stages/2026-12-28_streaming-runtime/design/DESIGN_STREAMING_RUNTIME.md` | `DEL-175` V4（209 行） |
| 前序审查 | `.../review-reports/DESIGN_REVIEW_STREAMING_RUNTIME.md`、`.../DESIGN_REVIEW_STREAMING_RUNTIME_ROUND2.md`、`.../DESIGN_REVIEW_STREAMING_RUNTIME_ROUND3.md` | `DEL-176` / `DEL-177` / `DEL-178` |
| 启动决策 | `.../decisions/DECISION_RECORD_STREAMING_RUNTIME_DESIGN_SCOPE.md` | `DEL-174` / `DEC-20261228-009` |
| 拆出新阶段 | `.project-execution/stages/2026-12-28_web-session-verification/MANIFEST.md` | V1 / PLANNED |
| 项目索引 | `.project-execution/project-management/STAGES.md` | `:18` 仍含旧 `ai_sessions 双轨/web`；`:28` 新阶段行在规则段后（N-03） |
| 源码基线 | git `HEAD` = `85935cb`；工作区仅既有治理改动/未跟踪阶段文档 | 只读 |
| 重点核对源码 | `internal/capability/capability.go`、`internal/server/{capability_providers.go,aichat.go,ai.go,sse.go,tool_pipeline.go,approval_adapter.go}`、`internal/agent/{runtime.go,tool.go,approval.go}` | 只读 |

---

## 方法与限制

1. **只读静态对照**：逐项复核 V4 对 `B-02/B-03` 的整改，并对照 V3、第 3 轮报告、现状源码（`handleAIChat`/`streamAIChatRefine`/`forwardAIStream`/`sseStreamWriter`/`run.emit`/`sseWriteEvent`/`runAIChatToolRound`/`capability` 等）；重点检查变更记录与正文是否一致、全文 V1~V3 残留。
2. **只读命令**：`git status --short --untracked-files=all`、`git rev-parse --short HEAD`、`ls`、`sed`、`grep`；未运行测试/构建（设计未实施，无实现可验证），未修改任何文件。
3. **限制**：设计尚未实施；结论针对 V4 文本的可实现性、行为/协议等价与验收可验证性，不验证未来运行行为。

---

## B-02 / B-03 关闭核对

### B-02 — 错误分流 / `Opened` 文案 / `StatusCode`/`RawErr` / `slog` / `serverError` / `runStatus`/defer：**未完全关闭（BLOCKING 残留）**

| 检查点 | 结论 | 证据/说明 |
|---|---|---|
| 开流后连接错误 SSE error 用 `ErrMsg`（非 200 用 `DetailMsg`） | **未满足（正文与变更记录冲突）** | 变更记录 `§0:16` 声称“开流后连接错误 SSE error 用 `ErrMsg`（非 200 仍用 `DetailMsg`）”；但规范性正文 `§3.2:169` 仍写 `Opened` 时 `s.emitRunEvent(w, run, "error", map{"msg": DetailMsg})`，而 `§3.1:91` 对 `upstream` 定义 `DetailMsg=err.Error()`。现 `aichat.go:195-201` 对 `aiClient.Do` 已开流失败发 `{"msg": runErrMsg}`（`aiUpstreamFailMsg`），所以按正文实现会改变 SSE error 文案；V4 未真正修正此点。 |
| 非 200 `DetailMsg`/`ErrMsg` | **已满足** | `§3.1:89-91`、`§3.2:170`：非 200 `ErrKind="upstream"`、`ErrMsg="上游返回 "+StatusText`、`DetailMsg="upstream %s: %s"`，与 `aichat.go:209-220` 一致。 |
| `ChatRunResult.StatusCode` | **字段已加，使用链未闭合** | `§3.2:155` 新增 `StatusCode int`，`§3.2:170` 用 `slog.Error(...,"status",StatusCode,...)`（保持 `aichat.go:214` 的 int 字段）；但 `§3.2:170` 仍属于 `handleAIChat` 复现流程，未明确写出 `handleAIChat` 从 `result.StatusCode` 取值（只是字段存在）；应补充 `result.StatusCode` 来源/唯一使用点。 |
| `ChatRunResult.RawErr` | **字段已加，流程未使用** | `§3.2:156` 新增 `RawErr error`（原始 build/upstream error 供 `serverError`/`slog`）；但 `§3.2:168-169` 仍写 `serverError(..., err)`、`slog.Error(..., "err", err, ...)`，未说明这里的 `err` 是 `Run` 返回的 error 还是 `result.RawErr`，也未写明 `handleAIChat` 如何取得 `RawErr`（`Run` 的 `(ChatRunResult,error)` 返回约定/`RawErr` 赋值未定义）。`RawErr` 目前成为未使用字段。 |
| `slog` status int | **基本满足** | `§3.2:170` 明确 `"status", StatusCode`（int），与现 `aichat.go:214` 的 `resp.StatusCode` 一致；依赖上项 `ChatRunResult.StatusCode` 的取值链。 |
| `serverError`/`slog.Error` 与 `runStatus`/`runErrMsg`/defer 映射 | **未完全满足** | `§3.2:171` 仅写所有失败分支 `RunStatus="failed"` 且 `runErrMsg=ErrMsg`（外层 defer 据此收尾），但未明确 `handleAIChat` 在收到 `(result, err)` 后如何执行 `runStatus = result.RunStatus`、`runErrMsg = result.ErrMsg`、`run.finalContent = result.FinalContent`（尤其成功/失败/`Done` error/`!alive`）；`serverError`/`slog` 的原始 `err` 来自 `result.RawErr` 还是 `Run` error 仍未定。 |
| `StreamError` 的 build/upstream 映射 | **已满足（B-02 的该子项）** | `§3.1:70-91` `StreamError.Kind` 区分 build/upstream；`§3.2:169-170` build→`ErrMsg="请求组装失败"`/`serverError("build ai upstream request failed",err)`、upstream→`aiUpstreamFailMsg`、非 200→`上游返回 StatusText`；`UpstreamFail=(ErrKind=="upstream")` 一致（对比现 `aichat.go:186-220`）。 |

**B-02 结论：未完全关闭（BLOCKING 残留：`Opened` connect error 正文仍 `DetailMsg`、`RawErr` 流程未定义、`handleAIChat` 的 `runStatus`/`runErrMsg`/`FinalContent` 回填未写明）。**

### B-03 — `Trace []any` 回填 / `run.finalContent`/`runStatus`/`runErrMsg` 回填 / `WriteRaw`/`!alive` / `Open()` 错误 / usage/`Done`：**未完全关闭（BLOCKING 残留）**

| 检查点 | 结论 | 证据/说明 |
|---|---|---|
| `Trace []any` → `[]aiTraceStep` 回填与顺序 | **未满足（正文未写出）** | `§3.2:158` 仅以注释称 `Trace []any` 元素为 `serverStreamingRuntime` 构造的 `aiTraceStep` 值；`§3.2:172-175` 只写 Runtime `Trace=trace`、`sink.SSE("trace", trace)`、外层 defer `run.addEvent("trace", trace)`；变更记录 `:16` 声称明确“`Trace []any` 回填 `[]aiTraceStep`”，但正文没有 `handleAIChat` 在 `Run` 返回后把 `result.Trace` 转换并赋给 `handleAIChat` 局部 `trace []aiTraceStep`（或改写 `run.addEvent` 入参）的步骤/类型规则；若直接遗漏会丢失 `ai_runs.events` 的 `trace` 或与旧类型不兼容。 |
| `run.finalContent`/`runStatus`/`runErrMsg` 回填 | **未满足（正文未写出）** | 变更记录 `:16` 声称已明确，但正文仅 `§3.2:171`（结果/失败收尾）与 `§3.2:172-175`（Runtime 返回 `RunStatus="done"`/`FinalContent=res.Content`、外层 defer）未写 `handleAIChat` 适配层把 `result.RunStatus`、`result.ErrMsg`、`result.FinalContent` 赋给局部 `runStatus`、`runErrMsg`、`run.finalContent` 的具体映射；外层 defer 的 `run.flush`/execution recorder（`aichat.go:107-129`）依赖这些局部变量。 |
| `WriteRaw` 与 `forwardAIStream`/`sseStreamWriter` 吞错语义 | **已满足** | `§3.2:141` 已改为“返回 `err==nil`（与 `forwardAIStream` 镜像 tap 一致）”；现 `forwardAIStream` 在 `io.WriteString(w,line)` 非 nil error 时返回 false（`ai.go:1368-1388`），`sseStreamWriter.Write` 吞写失败返回 `len(p),nil`（`sse.go:41-52`），因此按 `err==nil` 实现不会在断连时触发 `!alive`，保持断连后继续运行（`aichat.go:133-136,228-239`）。 |
| `Open()` 错误路径 | **未落到正文** | 变更记录 `:16` 声称“`Open()` 错误按 `build` 失败处理”；正文 `§3.2:140` 只写“默认实现恒 nil”，`§3.2:169-171` 未写 `Open()` 返回非 nil error 时 Runtime/`handleAIChat` 如何设置 `ErrKind`/`ErrMsg`/`DetailMsg`/`serverError` 或是否终止；若实现自定义 `ChatSink` 返回 error，行为未定义。 |
| `ChatSink.Event`/usage 条件/`Done` 错误/`Finish`/`Usage` | **已满足** | `§3.2:142` `Event`=`sseWriteEvent`+`run.addEvent` 不额外 flush（与 `aichat.go:273-276` 一致）；`:170` `usageSum.TotalTokens>0` 条件保留；`:173` `Done` 错误不设 done/不 `Finish`、`ErrMsg=""` defer 默认；`:124-125,174` `Finish(ctx)` 无参由 server 读 `run.content.String()`；`agent.Usage` JSON tag/文件边界 `§4:184` 含 `runtime.go`（B-08 保持关闭）。 |
| `Trace` 顺序（SSE vs defer） | **部分满足** | `§3.2:172` `sink.SSE("trace", trace)` 与 `§3.2:175` defer `run.addEvent("trace", trace)` 顺序本身保留现实现（`aichat.go:277,108-111`）；但因 `Trace` 回填/类型未写，实际可执行性仍不足（见上）。 |

**B-03 结论：未完全关闭（BLOCKING 残留：`Trace []any`→`[]aiTraceStep` 与 `run.finalContent`/`runStatus`/`runErrMsg` 回填只在变更记录中声称、正文无步骤；`Open()` 错误路径未定义）。**

### B-01/B-04/B-05/B-06/B-07/B-08 保持关闭复核

| 项 | 状态 | 说明 |
|---|---|---|
| B-01 | **保持关闭** | `§3.2:102-123,176` `ToolRound` 轮级归属仍清晰；N-01 仍存在：`ChatRoundInput` 无 `TTFTMs`/`DurationMs` 而 `:176` 仍引用 `step.TTFTMs`/`DurationMs`，`prep.msgs` 回写与 `ToolRound` 的 `iris.Context` 捕获未明说（非阻断）。 |
| B-04 | **保持关闭（文档残留 N-02）** | `§3.2:177` 自省保留 server/仅 S5-2A 迁 OpenStream 仍明确；`§2:46` 仍写“可复用 ChatSink 或保留 server 辅助”、`§1.1:28` 仍称 `handleAIChat` 只做请求校验/初始化/defer/sink/executor（未提自省），与 `:177` 不一致。 |
| B-05 | **保持关闭** | `§3.1:56-97` `StreamError`/headers 白名单/`StatusText=resp.Status`/1024 TrimSpace snippet/自省非 200 转换均保持；N-04 `Headers` 填充/`Gateway.Thinking`/fake 文件细节仍在。 |
| B-06/B-07 | **保持关闭（拆出）** | `§1.1:30` 拆出到 `2026-12-28_web-session-verification`，`§3`/`§5` 无双轨/`web` 设计；新阶段 `MANIFEST.md` 存在、`STAGES.md:28` 已登记；V4 `§1.1:11`、本阶段 `MANIFEST.md:5,10-11`、`STAGES.md:18` 旧文仍在（N-03）。 |
| B-08 | **保持关闭** | V4 `§3.2` 无重复 `type Usage`，`ChatRunResult.Usage Usage` 引用既有 `internal/agent/runtime.go:20-25`；`§3.2:175` 明确补 snake_case tag；`§4:184` 文件边界含 `runtime.go`。 |

---

## 新发现问题（如有）

### N-01（NON-BLOCKING，S5-2B）`ToolRound` 细节仍可澄清

- **证据**：V4 `§3.2:102-107,176` 与 V3 相同：`ChatRoundInput` 无 `TTFTMs`/`DurationMs`，但 `:176` 仍让 adapter 转 `aiRoundResult{Content, ToolCalls, TTFTMs: step.TTFTMs, DurationMs: step.DurationMs}`（`step` 是 Runtime 局部，`runAIChatToolRound` 实际不用）；`:176` 调 `s.runAIChatToolRound(ctx,w,run,prep.msgs,res,round,maxRounds)` 未写 `prep.msgs, failures = ...` 回写（现 `aichat.go:263` 有）；`ToolRound` 的 `context.Context` 与 `runAIChatToolRound` 的 `iris.Context`（`aichat.go:551`）需明确由 adapter 捕获 iris ctx。
- **建议**：清理无用字段；补 `prep.msgs` 回写和 `iris.Context` 捕获说明。

### N-02（NON-BLOCKING，文档）`B-04`/`B-06`/`B-07` 的 V1~V3 残留

- **证据**：V4 `§1.1:11` 仍列 `S5-2C`；`§1.1:28` 仍称 `handleAIChat` 只做校验/初始化/defer/sink/executor；`§2:46` 仍写“S5-2B 可复用 ChatSink 或保留 server 辅助（按切片验收）”；本阶段 `MANIFEST.md:5,10-11` 仍列 S5-2C/“三个切片独立验收”，`:17` 仍 `Manifest Version：V1`；`STAGES.md:18` 仍含旧 `ai_sessions 双轨/web`，`:28` 新阶段行在规则段之后。
- **建议**：统一清理为 S5-2A/B（S5-2C 在 `2026-12-28_web-session-verification`），并更新 Manifest/STAGES 表格与版本号。

### N-03（NON-BLOCKING，S5-2A/测试）Headers 调用方填充/`Gateway.Thinking`/fake 细节未列全

- **证据**：`§3.1:95-97` 仍用 `StreamRequest{...}` 省略，未明确 `handleAIChat`/`streamAIChatRefine` 填充 `X-QA-Id`/`X-Session-Id` 的代码点与空值规则；`§3.1:93` 未说明 `buildAIChatPayload` 实际只按全局 `s.cfg.AI.Chat.Thinking` 写 thinking（`aichat.go:471-473`），而 `Round` 消费 `_thinking`/`Gateway.Thinking`（`capability_providers.go:171-191`）；S4 fake 仅 `internal/server/capability_providers_test.go:285-298` 的 `fakeLLMProvider` 需补 `OpenStream`，设计未列文件/返回约定。
- **建议**：补充 `Headers` 填充、OpenStream 不应用 Gateway.Thinking 的说明和 fake 测试细节（T1）。

### N-04（NON-BLOCKING，S5-2B）`ChatSink.Open()` 的非默认错误行为可明确

- **证据**：V4 `§3.2:140` 写“默认实现恒 nil”，变更记录 `:16` 声称 `Open()` 错误按 build 处理，但正文未给出 `Open()` 返回 error 时的 `ErrKind`/`ErrMsg`/`DetailMsg`/`RunStatus`/是否调用 `serverError`/`Finish` 等行为；测试 T2 仅提 `Open` 语义，无错误夹具。建议明确（若默认实现确实恒 nil，也应说明其他实现返回 error 时的 fail 策略）。

---

## 结论与是否可进入实施

- **整体结论**：**FAIL**。
  - **B-02 残留（BLOCKING）**：`§3.2:169` 正文仍写 `Opened` 连接错误 SSE error 用 `DetailMsg`，与变更记录 `§0:16` 的“用 `ErrMsg`”及现 `aichat.go:195-201` 不符；`RawErr` 字段已加但 `§3.2:168-169` 仍用未定义的 `err` 调 `serverError`/`slog`；`handleAIChat` 对 `result.StatusCode`/`result.RawErr`/`result.RunStatus`/`result.FinalContent`/`result.ErrMsg` 的取值与回填路径未完整写明。
  - **B-03 残留（BLOCKING）**：`§3.2:172-175` 正文未写 `handleAIChat` 如何从 `ChatRunResult.Trace []any` 转换/回填 `trace []aiTraceStep`、`run.finalContent`/`runStatus`/`runErrMsg`，变更记录 `§0:16` 的声明未落到规范性正文；`Open()` 错误路径仅在变更记录提及，正文 `§3.2:140` 只写默认实现恒 nil。`WriteRaw` `err==nil`、`Event`/usage 条件/`Done`/`Finish`/`Usage` 已满足。
  - **B-05/B-08 保持关闭；B-01/B-04/B-06/B-07 保持关闭**；N-01~N-04 为非阻断清理项。
- **是否可进入实施**：**否（当前不可进入任何切片实施授权）**。需要 Designer 修订 V5 使正文与变更记录一致、明确 B-02/B-03 回填与 `Open()`/`RawErr`/`StatusCode` 流程并清理 N 项，再提交第 5 轮独立设计复审；S5-2A/B 分别授权、分别验收。**本审查结论不代表用户批准、验收或实施/提交授权**。
- **声明**：本次仅静态审查与只读命令（`git status`/`git rev-parse`/`ls`/`sed`/`grep`；未运行测试/构建，设计未实施），未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件 `DESIGN_REVIEW_STREAMING_RUNTIME_ROUND4.md`（`DEL-179`）。Manifest 中 `DEL-179` 的登记与版本号由 Maintainer 后续按治理流程更新。
