# 流式 Runtime 与 LLM 流式能力（P1-S5-2A/B）独立实施复审报告（第 2 轮）

## 首屏摘要（面向人）

- **一句话结论**：**CONDITIONAL PASS（0 项 BLOCKING）**。I-01/I-02 的规范性整改已落地并静态复核关闭：`aichat.go:177-199` 的 `Stream` 闭包现在保留 `*capability.StreamError.Kind`（build→`ErrKind:"build"` + `ErrMsg:"请求组装失败"`，upstream→`aiUpstreamFailMsg`），`handleAIChat:224-238` 的 `case "build"` 可正常走 `serverError(500)`，upstream 仍走 502/SSE error；`streaming_runtime.go:40-45` 新增 `fillTrace()`，并在所有返回路径（Stream error `:69`、非 200 `:78`、Open error `:84`、`!alive` `:97`、ToolRound error `:127`、Done error `:143`、成功 `:153`）调用，失败运行已完成轮次的 trace 会回传并被 `handleAIChat:219-223` 回填到外层 defer。本轮按指定命令复跑：全量测试、`-race` 子集、`go build`、`go vet` 全部 PASS。仍保留 N-01~N-05 非阻断项（尤其 **N-04 缺少针对 I-01/I-02 的回归测试**，`TestServerStreamingRuntimeErrors` 的“opened connection error”注释/断言仍与实际 `Open` 错误不符）；未发现整改引入的新阻断。
- **当前状态**：`DEL-185` 第 2 轮独立实施复审完成（静态审查 + 只读复跑；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；当前可进入用户验收/提交授权流程，但建议先补回归测试与清理 N 项；未 commit/push。
- **用户需要做什么**：确认是否接受 CONDITIONAL PASS；在 commit/验收前建议要求 Implementer 补 I-01/I-02 回归测试（真实 `handleAIChat` build 错误、已开流连接错误、工具轮后失败 trace），并处理 N-01~N-03/N-05；**本审查结论不代表用户验收或提交授权**。
- **关键要点**：
  1. **I-01 关闭**：`aichat.go:185-193`：
     ```go
     kind, msg := "upstream", aiUpstreamFailMsg(runCtx, err)
     if errors.As(err, &se) {
         kind = se.Kind
         if kind == "build" { msg = "请求组装失败" }
     }
     return agent.ChatStream{ErrKind: kind, ErrMsg: msg, RawErr: err}, err
     ```
     `openai_compat.OpenStream` 的 build（`capability_providers.go:239-246`）→ `ErrKind:"build"`/`ErrMsg:"请求组装失败"`；`streaming_runtime.go:54-69` 置 `ErrKind/ErrStage="build"`、`UpstreamFail=false`、`RawErr`；`aichat.go:225-230` `switch res.ErrStage` 命中 `case "build"` → `serverError(ctx, "build ai upstream request failed", res.RawErr)`（500）；upstream 仍 `aiUpstreamFailMsg`/`RawErr`，`!Opened` `writeFailMsg(502, ErrMsg)`/`Opened` SSE `ErrMsg`（`aichat.go:230-236`），与旧 `handleAIChat` 的 build/upstream 行为对齐。非 200 仍 `DetailMsg`/`StatusCode`/502/SSE（`aichat.go:240-246`）。
  2. **I-02 关闭**：`streaming_runtime.go:40-45` `fillTrace` 复制局部 `trace` 至 `result.Trace`；所有 7 个返回路径均调用（`:69,78,84,97,127,143,153`），包括工具轮后下一轮 Stream/non-200/`!alive`/Done 错误；`handleAIChat:219-223` 将 `res.Trace` 中 `aiTraceStep` 回填局部 `trace`，外层 defer `aichat.go:109-111` 可写出已完成轮次轨迹（与旧注释 `:107`“失败的运行也保留已跑过的轮次”一致）。
  3. **测试结果**：命令 1 全量 PASS（server 30.037s）、命令 2 `-race` PASS（server 8.069s）、命令 3 build/vet PASS；与 `TEST_REPORT_STREAMING_RUNTIME.md:32-34` 相符。临时二进制烟测本轮未复跑（报告 `:20` 记录保留）。
  4. **非阻断**：N-01 `ErrStage` 扩展/`marshal` 死分支/`ToolRound` error 未设 `ErrStage`；N-02 `DurationMs` 起点后移；N-03 `Kind` 恒 `"chat"`、`prep.upstreamURL` 死字段、`StreamError.Error()` nil 保护；N-04 无 I-01/I-02 回归测试/旧测试注释不实；N-05 Manifest/STAGES 文档残留。以上均不改变本轮 I-01/I-02 关闭结论。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-185` |
| Stage | `2026-12-28_streaming-runtime` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-28 |
| 文档类型 | `IMPLEMENTATION_REVIEW`（第 2 轮） |
| 审查对象 | P1-S5-2A/B 实施结果 I-01/I-02 整改（`DEL-182`/`DEL-183` 补充章节；设计 V5 `DEL-175` V5 / `DEL-180`） |
| 前序审查 | `DEL-184` 第 1 轮实施审查（FAIL：I-01 build 错误分流、I-02 失败运行 trace 丢失） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer，未参与 P1-S5-2 设计或实施；仅依据只读设计/治理文档、现状源码、差异与只读命令独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户验收、批准或提交/发布授权。 |
| 本轮结论 | **CONDITIONAL PASS（0 项 BLOCKING）**；I-01/I-02 已关闭；N-01~N-05 为 NON-BLOCKING |

---

## 审查对象/命令记录

### 审查对象/证据

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| 设计（基准） | `/data/workspace/workbench/.project-execution/stages/2026-12-28_streaming-runtime/design/DESIGN_STREAMING_RUNTIME.md` | `DEL-175` V5 |
| 第 1 轮实施审查 | `.../review-reports/IMPLEMENTATION_REVIEW_STREAMING_RUNTIME.md` | `DEL-184`（FAIL：I-01/I-02） |
| Manifest | `.../MANIFEST.md` | V8 内容（`DEL-184` VERIFIED、`DEL-185` NOT_CREATED；`:17` 仍 `Manifest Version：V1`，`:5,10-11` 仍 S5-2C 旧文，N-05） |
| 实施报告（含整改章节） | `.../implementation-reports/IMPLEMENTATION_REPORT_STREAMING_RUNTIME.md` | `DEL-182`；`:13-17` 记录 I-01/I-02 整改及复测 |
| 测试报告（含整改复测章节） | `.../test-reports/TEST_REPORT_STREAMING_RUNTIME.md` | `DEL-183`；`:28-34` 仅复测命令结果，未新增 I-01/I-02 回归测试章节 |
| 整改源码 | `internal/server/aichat.go`、`internal/server/streaming_runtime.go` | 只读核对 + 复跑 |
| 其他实现/测试 | `internal/capability/capability.go`、`internal/server/capability_providers.go`、`internal/server/capability_providers_test.go`、`internal/server/server.go`、`internal/agent/{runtime.go,streaming.go}`、`internal/server/streaming_runtime_test.go` | 只读核对 |
| 源码基线 | git `HEAD` = `85935cb`；工作区修改范围与第 1 轮一致（无新增未声明文件） | 只读 |

### 命令记录（实际运行）

| # | 命令 | 实际结果 |
|---|---|---|
| 1 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/agent ./internal/capability ./internal/server ./internal/config/... ./internal/events/... ./internal/workspace ./internal/db/... ./internal/pipeline/... ./cmd/workbench -count=1` | **PASS（exit 0）**：agent 0.005s、capability 0.004s、server 30.037s、config 0.015s、events 0.007s、workspace 0.008s、db 5.960s、pipeline 1.214s、cmd 0.223s |
| 2 | `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/agent ./internal/capability ./internal/server -run 'TestLLMOpenStreamProvider\|TestServerStreamingRuntime\|TestToolPipeline\|TestApprovalAdapter\|TestAgentRuntime\|TestWorkspaceArtifact' -count=1` | **PASS（exit 0）**：agent 1.023s、capability 1.019s（`[no tests to run]`，仅编译通过）、server 8.069s |
| 3 | `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...` | **PASS（BUILD_EXIT=0）** |
| 4 | `CGO_ENABLED=1 go vet -tags sqlite_fts5 ./...` | **PASS（VET_EXIT=0）** |
| 5 | 临时二进制启动烟测 | **本轮未复跑**；`TEST_REPORT_STREAMING_RUNTIME.md:20` 的记录保留，本轮无独立烟测证据；`TEST_REPORT` 的整改复测耗时（server 31.128s / race 7.974s）与本轮结果同量级。 |

---

## I-01 关闭核对

**I-01：`handleAIChat` 的 `Stream` 闭包 build 错误错误标记为 upstream、`ErrMsg` 错误，导致 500/serverError 被走成 502/SSE error —— 已关闭。**

| 检查点 | 结论 | 证据 |
|---|---|---|
| `*capability.StreamError` build/upstream 分流 | **已满足** | `internal/server/aichat.go:184-193`：`errors.As(err,&se)` 后将 `kind=se.Kind`，`kind=="build"` 时 `msg="请求组装失败"`，返回 `agent.ChatStream{ErrKind:kind, ErrMsg:msg, RawErr:err}, err`；`capability_providers.go:239-246` 的 marshal/NewRequest 错误返回 `StreamError{Kind:"build"}`，`:256-258` `aiClient.Do` 错误返回 `Kind:"upstream"`；`streaming_runtime.go:54-69` 按 `stream.ErrKind` 置 `ErrKind/ErrStage`、`ErrMsg`、`RawErr`、`UpstreamFail`。 |
| build 走 `serverError(500)` 而非 502/SSE | **已满足** | `aichat.go:224-230` `if err != nil { switch res.ErrStage { case "build": serverError(ctx, "build ai upstream request failed", res.RawErr) ... } }`；`serverError`（`response.go:42-46`）写 HTTP 500 + `CodeInternalError` 并 `slog.Error`；与旧 `handleAIChat` 的 `newAIUpstreamRequest` 失败行为（`serverError("build ai upstream request failed", err)`、`runErrMsg="请求组装失败"`）一致。`runErrMsg` 在 `aichat.go:217` 设为 `res.ErrMsg="请求组装失败"`，外层 defer 落库/日志一致。 |
| upstream 走 502/SSE error 与 `ErrMsg`/`RawErr` | **已满足** | `aichat.go:230-236` default 分支：`!wroteHeader` `slog.Error("ai upstream request failed","err",res.RawErr,"model",gw.Model)` + `writeFailMsg(ctx, 502, CodeInternalError, res.ErrMsg)`；已开流 `emitRunEvent(w,run,"error",{"msg":res.ErrMsg})`；`res.ErrMsg=aiUpstreamFailMsg(runCtx,err)`（`aichat.go:186`），与旧 `aiClient.Do` 失败语义一致。 |
| 非 200 仍用 `DetailMsg`/`StatusCode`/502/SSE | **已满足** | `streaming_runtime.go:72-79` 置 `ErrKind/ErrStage="upstream"`、`UpstreamFail=true`、`StatusCode`、`ErrMsg="上游返回 "+StatusText`、`DetailMsg="upstream %s: %s"`；`aichat.go:240-246` 记 `slog.Error("ai upstream error","status",res.StatusCode,...)`，`!wroteHeader` `writeFailMsg(502,...,res.DetailMsg)`、已开流 SSE `DetailMsg`；与旧 `aichat.go:209-220` 一致。 |
| `StatusCode`/`RawErr` 字段 | **已满足** | `internal/agent/streaming.go:60-73` `ChatRunResult` 有 `StatusCode`/`RawErr json:"-"`；`streaming_runtime.go:58-66`、`:75` 等赋值；`aichat.go:230,241` 使用 `result.RawErr`/`result.StatusCode`。 |
| 测试覆盖 | **代码正确，回归测试缺口（N-04）** | `streaming_runtime_test.go:195-202` 仍直接构造 `agent.ChatStream{ErrKind:"build"}` 调用 `serverStreamingRuntime.Run`，未走真实 `aichat.go:177-199` 闭包；无 `handleAIChat` build 错误 HTTP 500/信封测试；无已开流连接错误测试（`:215-221` 注释称 opened connection error，实际为 `recordingSink{openErr}`）；建议补测试但不推翻本轮静态关闭结论。 |

**I-01 结论：关闭（代码与旧 `handleAIChat`/外部错误行为对齐；回归测试缺口列 N-04）。**

---

## I-02 关闭核对

**I-02：`serverStreamingRuntime.Run` 只在 `Done` 成功后填充 `result.Trace`，失败/断连/Done 错误丢失已完成轮次 trace —— 已关闭。**

| 检查点 | 结论 | 证据 |
|---|---|---|
| `fillTrace()` 覆盖所有返回路径 | **已满足** | `internal/server/streaming_runtime.go:40-45` 定义 `fillTrace`（复制 `trace` 到 `result.Trace`）；全部返回点均调用：`Stream` error `:69`、非 200 `:78`、`sink.Open` error `:84`、`!alive` `:97`、`ToolRound` error `:127`、`Done` error `:143`、成功 `:153`（函数内所有 `return` 均覆盖，无遗漏）。 |
| 失败运行已完成轮次 trace 保留 | **已满足** | 工具轮成功后在 `:131` `trace = append(trace, step)`；下一轮 `Stream` error/非 200/`!alive` → `fillTrace()` 包含已追加轮次；`Done` error 前 final step 已在 `:137` 追加，`:143` `fillTrace()` 保留；`handleAIChat:219-223` 从 `res.Trace` 回填 `trace`，外层 defer `aichat.go:109-111` `if len(trace)>0 { run.addEvent("trace", trace) }` 与原语义“失败的运行也保留已跑过的轮次”（`aichat.go:107`）一致。 |
| 成功路径 trace 顺序/类型 | **已满足** | 成功 `:141` `sink.SSE("trace", trace)`、`:142-145` Done、`:153` `fillTrace()`；`result.Trace` 元素为 `aiTraceStep` 值，`handleAIChat:220` `v.(aiTraceStep)` 断言匹配；defer 同源写 `run.addEvent("trace", trace)` 与旧 `aichat.go:277`/defer 一致。 |
| 测试覆盖 | **代码正确，回归测试缺口（N-04）** | `streaming_runtime_test.go:233-260` 的 ToolRound 测试只测成功且 `require.NotEmpty(res.Trace)`，无“工具轮后下一轮失败保留 trace”、无 Done error trace 断言；`TestServerStreamingRuntimeErrors` 的 Done error 未断言 `Trace`；建议补测试但不推翻本轮静态关闭结论。 |

**I-02 结论：关闭（所有返回路径已回填 trace；回归测试缺口列 N-04）。**

---

## 第 1 轮 N 项复核与新发现问题

未发现整改引入的新 BLOCKING（权限/兼容/正确性均无新增阻断）。以下均为 NON-BLOCKING：

### N-01（NON-BLOCKING）`ErrStage`/`marshal`/`ToolRound` error 扩展仍不完整（第 1 轮继承）

- **证据**：`internal/agent/streaming.go:64` 的 `ErrStage` 仍不在设计 V5 `§3.2:148-160` 字段定义内；`aichat.go:173-175` `PayloadForRound` 不做 `json.Marshal`，实际 marshal 在 Provider（`capability_providers.go:239-241`）返回 `StreamError{Kind:"build"}`，故 `aichat.go:226-227` 的 `case "marshal"` 仍无生产者；`streaming_runtime.go:125-128` `ToolRound` error 仍只设 `ErrKind="build"`/`ErrMsg` 未设 `ErrStage`，`handleAIChat` 会走 `default`。当前 ToolRound 适配器（`aichat.go:200-205`）恒返回 nil、payload 均由 server 构造可序列化，故未触发；保留非阻断，建议补设计/实现并清理死分支。

### N-02（NON-BLOCKING）trace `DurationMs` 起点仍偏后（第 1 轮继承）

- **证据**：`streaming_runtime.go:90` `reqStart := time.Now()` 仍在 `req.Stream`（`:52`，含 `openChatStream`/`aiClient.Do`）返回之后，`DurationMs`（`:106`）不含建连/排队；旧实现 `reqStart` 在 `aiClient.Do` 前（`aichat.go:254` 注释仍为“发出请求 → 流结束（含建连与排队）”）。`streamAIChatRefine` `start`（`aichat.go:582`）仍在 `openChatStream` 前，包含 marshal/NewRequest；仅观测指标差异。

### N-03（NON-BLOCKING）`Kind`、`prep.upstreamURL`、`StreamError.Error()` 细节（第 1 轮继承）

- **证据**：`aichat.go:170` `Kind:"chat"` 对 `req.Pet` 仍固定为 `"chat"`（`streaming.go:24` 定义 `"chat" | "pet_chat"`；Runtime 当前未使用 Kind）；`aichat.go:304,319` `prep.upstreamURL` 在删除 `newAIUpstreamRequest` 后仍仅初始化未使用；`capability.go:75` `StreamError.Error()` 对 nil `Err` 无保护。均不影响当前运行路径。

### N-04（NON-BLOCKING，测试证据）I-01/I-02 无新增回归测试，旧测试注释/覆盖不实

- **证据**：`streaming_runtime_test.go` 仍为 260 行（与第 1 轮同），无新测试；`TestServerStreamingRuntimeErrors` `:195-202` 的 build 用例直接构造 `ChatStream{ErrKind:"build"}`，未走 `aichat.go:177-199` 闭包；`:215-221` 注释称“opened connection error uses ErrMsg”，实际传 `recordingSink{openErr}`，测的是 `ChatSink.Open` 错误；无 `handleAIChat` build/marshal 集成 HTTP 500/502 断言、无工具轮后失败 trace 断言、无 `ToolRound` error 断言；`TEST_REPORT_STREAMING_RUNTIME.md:28-34` 仅补复测命令表，未新增测试项说明。本轮静态代码关闭 I-01/I-02，但建议 commit 前补这些回归测试。

### N-05（NON-BLOCKING，文档/治理）Manifest/STAGES 残留

- **证据**：`MANIFEST.md:5,10-11` 仍写“后续切片做 ai_sessions 双轨/web”“S5-2C…”“三个切片独立验收”，与 `:6` 的“B-06/B-07 已拆出到 S5-3”和 `:35` 的“S5-2A/B（S5-2C 拆出）”不一致；`:17` 仍 `Manifest Version：V1`；`STAGES.md:18` 本阶段行仍含 `ai_sessions 双轨/web`，新阶段行 `STAGES.md:28` 在规则段之后。建议治理清理（不阻断 I-01/I-02 技术关闭）。

---

## 结论与验收建议

- **整体结论**：**CONDITIONAL PASS（0 项 BLOCKING）**。
  - **I-01 已关闭**：`aichat.go:184-193` 保留 `StreamError.Kind`（build→`Kind:"build"`/`ErrMsg:"请求组装失败"`，upstream→`aiUpstreamFailMsg`）；`aichat.go:224-236` 的 `ErrStage` 分流使 build 走 `serverError(500)`/`"请求组装失败"`，upstream 保持 502/SSE error，非 200 保持 `DetailMsg`/`StatusCode`；`RawErr`/`StatusCode` 已由结果携带并使用。
  - **I-02 已关闭**：`streaming_runtime.go:40-45` `fillTrace()` 在全部 7 个返回路径调用（`:69,78,84,97,127,143,153`），失败运行已完成轮次的 trace 可经 `res.Trace` 回填并由 `handleAIChat` defer 写入 `ai_runs.events`。
  - **命令验证**：本轮全量测试、`-race` 子集、`go build`、`go vet` 均 PASS（见命令记录）；临时烟测本轮未复跑。
  - **N-01~N-05** 保持 NON-BLOCKING；其中 N-04 的 I-01/I-02 回归测试缺口建议在 commit 前补齐，N-05 文档残留建议清理。
- **验收建议**：**可进入用户验收/提交授权流程（条件：建议先补 N-04 回归测试并清理 N 项）**；若用户/治理要求测试先行的严格门禁，可先补 I-01/I-02 集成测试（真实 `handleAIChat` build 500、已开流连接错误 SSE、工具轮后失败保留 trace）再验收。**本审查结论不代表用户验收、批准或提交/发布授权**。
- **声明**：本次仅静态审查与只读复跑（命令结果见上；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件 `IMPLEMENTATION_REVIEW_STREAMING_RUNTIME_ROUND2.md`，`DEL-185`）。
