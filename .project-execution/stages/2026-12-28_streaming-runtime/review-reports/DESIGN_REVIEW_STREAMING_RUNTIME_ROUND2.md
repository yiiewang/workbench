# 流式 Runtime 与 LLM 流式能力（P1-S5-2）详细设计 V2 独立设计复审报告（第 2 轮）

## 首屏摘要（面向人）

- **一句话结论**：**FAIL**。V2 已实质关闭 `B-01`（工具轮责任改为 `ToolRound` 调 `runAIChatToolRound`）、`B-04` 核心范围（自省仅 S5-2A 走 `OpenStream`、S5-2B 保留 server）、`B-06/B-07`（已将 `ai_sessions` 双轨校验与 `web` 拆出并登记新阶段）；`B-03` 的 `ChatSink.Event` 重复 `addEvent` 与 `B-05` 的 `StatusText`/snippet 也已修正。但仍有 **4 项 BLOCKING 残留/新问题**：**`B-02` 的 `ErrKind`/`ErrMsg`/`DetailMsg`/`UpstreamFail` 错误分流仍自相矛盾且无法实现**（`OpenStream` 只返回通用 error 却要求区分 `build`/`upstream`；非 200 未置 `ErrKind`；`Opened` 连接错误事件文案与现实现不符；`build` 错误文案/`slog` 字段不符）；**`B-03` 仍有 `usage` 事件顺序/条件、`Finish` 的 `run.content.String()` 不可取得、trace/defer 回填未定义**，且 V2 新引入 **`B-08`：`internal/agent/streaming.go` 重复定义 `type Usage`，与既有 `internal/agent/runtime.go:20-25` 同包重名（编译失败），文件边界也未包含 `runtime.go`**；**`B-05` 的请求构造 vs 建连错误分类仍未解决**。另有 V2/Manifest/STAGES 的 S5-2C 旧文和 B-04 范围表述残留（NON-BLOCKING）。当前不可进入实施授权。
- **当前状态**：`DEL-177` 第 2 轮独立设计复审完成（仅静态只读核对；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；`DEL-175` V2 仍待修订。
- **用户需要做什么**：要求 Designer 修订 V3 关闭 `B-02/B-03/B-05/B-08` 及清理 N-01~N-05 文档残留后再复审；在此之前不授权任何切片实施。
- **关键要点**：
  1. **B-02 未完全关闭（BLOCKING）**：`§3.2:158` 对 `Stream` error 要求适配器计算 `ErrKind`（`build`/`upstream`），但 `§3.1:76` 的 `OpenStream` 把 `json.Marshal`/`http.NewRequestWithContext`/`aiClient.Do` 都折成一个普通 error，无法区分请求构造与建连错误；`§3.2:158` 让 `ErrKind=="build"` 时 `ErrMsg=aiUpstreamFailMsg(runCtx,err)`，而现主循环 `newAIUpstreamRequest` 失败是 `runErrMsg="请求组装失败"`（`aichat.go:186-190`）；`§3.2:159` 非 200 只置 `UpstreamFail=true` 未置 `ErrKind`，但 `§3.2:160` 又定义 `UpstreamFail=(ErrKind=="upstream")`；`§3.2:158` 规定 `Opened` 时 SSE error 用 `DetailMsg=err.Error()`，而现主循环 `aiClient.Do` 开流后事件用 `runErrMsg`（`aichat.go:195-201`）；`§3.2:159` 的 `slog.Error("ai upstream error","status",StatusText,...)` 与现 `resp.StatusCode`（`aichat.go:214`）字段类型不同。`Run` 返回的原始 error 与 `serverError`/`slog` 的 `err` 来源、`ChatRunResult.RunStatus`/`ErrMsg` 回填 `handleAIChat` 本地变量也未完全写明。
  2. **B-03 未完全关闭（BLOCKING）**：`ChatSink.Event` 不再重复 `addEvent`（`:133`）已修正，但 `§3.2:161` 用 `sink.Event("usage", aiUsage)` 会走 `run.emit` 的 `addEvent → lastFlush → flush("running") → SSE`（`ai.go:86-91`），而现实现是 `sseWriteEvent` 后 `run.addEvent` 且**不立即 flush**（`aichat.go:273-276`），且 V2 未保留 `usageSum.TotalTokens > 0` 条件；`Finish(ctx, run.content.String())`（`:115,161`）在 Runtime 侧无法读取 `run.content`（`ChatSink` 无 getter，`FinalContent` 又被明确注明与 `run.content.String()` 不同，`:146`）；`ChatRunResult.Trace []any` 与 `handleAIChat` defer 的 `trace []aiTraceStep` 回填/`run.finalContent`/`runStatus`/`runErrMsg` 映射未写明；`Done()` 写错误路径未定义。
  3. **B-05 残留（BLOCKING）**：`StatusText=resp.Status`（`:64`）、1024 字节 TrimSpace snippet（`:76`）、自省非 200 转 `"upstream %s: %s"`（`:77`）已明确；但 `OpenStream` 返回通用 error 时如何区分 `build`（`http.NewRequestWithContext`/marshal）与 `upstream`（`aiClient.Do`）仍未设计，导致 `handleAIChat` 无法按 `§3.2:158` 分流到 `serverError("build ai upstream request failed")` vs 502/SSE error；`req.Headers` 后拷贝仍可覆盖 `Authorization`/`X-Model-Request-Id` 等基础头（`:76`），`X-QA-Id`/`X-Session-Id` 的调用方填充位置只在文字中带过。
  4. **B-08（V2 新引入，BLOCKING）**：`§3.2:84` 标注 `internal/agent/streaming.go`，其 `:87-91` 重新定义 `type Usage struct`；但 `internal/agent/runtime.go:20-25` 已有 `type Usage struct`（S5-1），同包重复声明会编译失败；`§4:170` 的 S5-2B 文件边界也未列 `runtime.go`（若要在既有 `Usage` 上加 JSON tag 必须改该文件或另立类型并转换）。
  5. **已关闭/基本关闭**：`B-01` 已拆为 `ChatRoundInput`/`ChatRoundOutput` 与轮级 `ToolRound`（`:93-116,114,162`），但 N-01 仍有 `ChatRoundInput` 缺 `TTFTMs`/`DurationMs` 却在 `:162` 引用 `step.TTFTMs`/`DurationMs`、`prep.msgs` 回写与 `iris.Context` 捕获未明说；`B-04` 核心已明确（`:163`），但 `§1.1:28` 与 `§2:46` 仍保留 V1 相反表述（N-02）；`B-06/B-07` 已拆出并在新阶段 `2026-12-28_web-session-verification/MANIFEST.md` 与 `STAGES.md:28` 登记，但 V2 `§1.1:11`、`MANIFEST.md:5,10-11`、`STAGES.md:18` 仍有 S5-2C 旧文（N-03）。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-177` |
| Stage | `2026-12-28_streaming-runtime` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-28 |
| 文档类型 | `DESIGN_REVIEW`（第 2 轮） |
| 审查对象 | `DEL-175` 流式 Runtime 与 LLM 流式能力（P1-S5-2）详细设计 V2 |
| 前序审查 | `DEL-176` 第 1 轮设计审查（FAIL：B-01~B-07） |
| 关联新阶段 | `2026-12-28_web-session-verification`（P1-S5-3，PLANNED；`MANIFEST.md` 已创建） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer，未参与 P1-S5-2 设计或实施；仅依据只读设计/治理文档、现状源码与只读命令独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或实施授权。 |
| 本轮结论 | **FAIL**（4 项 BLOCKING：B-02 残留、B-03 残留、B-05 残留、B-08 新增；B-01/B-04/B-06/B-07 核心关闭，另有 N-01~N-05 NON-BLOCKING） |

---

## 审查对象版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest（受审） | `/data/workspace/workbench/.project-execution/stages/2026-12-28_streaming-runtime/MANIFEST.md` | V2 内容（`DEL-175` V2 SUBMITTED；`DEL-176` VERIFIED；`DEL-177` NOT_CREATED）；`:17` 仍写 `Manifest Version：V1`，`:5,10-11` 仍有 S5-2C 旧文（N-03） |
| 详细设计（受审） | `/data/workspace/workbench/.project-execution/stages/2026-12-28_streaming-runtime/design/DESIGN_STREAMING_RUNTIME.md` | `DEL-175` V2（195 行） |
| 第 1 轮审查 | `.../review-reports/DESIGN_REVIEW_STREAMING_RUNTIME.md` | `DEL-176` V1 |
| 启动决策 | `.../decisions/DECISION_RECORD_STREAMING_RUNTIME_DESIGN_SCOPE.md` | `DEL-174` / `DEC-20261228-009` |
| 拆出新阶段 | `/data/workspace/workbench/.project-execution/stages/2026-12-28_web-session-verification/MANIFEST.md` | V1 / PLANNED（仅登记） |
| 项目索引 | `/data/workspace/workbench/.project-execution/project-management/STAGES.md` | `:18` 本阶段行仍含旧 `ai_sessions 双轨/web`；`:28` 新阶段行追加在规则段之后（N-03） |
| 源码基线 | git `HEAD` = `85935cb`；工作区仅既有治理改动/未跟踪阶段文档 | 只读 |
| 重点核对源码 | `internal/capability/{capability.go,registry_test.go}`、`internal/server/{capability_providers.go,aichat.go,ai.go,sse.go,tool_pipeline.go,approval_adapter.go,capability_wiring.go,aitool_alias.go,tool_registry.go}`、`internal/agent/{runtime.go,tool.go,approval.go}`、相关测试 | 只读 |

---

## 方法与限制

1. **只读静态对照**：逐项比对 V2 `§1~§6` 与第 1 轮 B-01~B-07、现状源码（`handleAIChat`/`streamAIChatRefine`/`forwardAIStream`/`runAIChatToolRound`/`run.emit`/`sseWriteEvent`/`aiUsage`/`agent.Usage`/`sseStreamWriter`/`capability`/`aiClient`），并检查全文 V1 残留与新问题。
2. **只读命令**：`git status --short --untracked-files=all`、`git rev-parse --short HEAD`、`ls`、`sed`、`grep`；未运行测试/构建（设计未实施，无实现可验证），未修改任何文件。
3. **限制**：设计尚未实施；结论针对 V2 设计文本的可实现性、行为/协议等价与验收可验证性；不验证未来运行行为。V2 已把 S5-2C 设计移出本阶段，但仍需核对登记与残留文档。

---

## B-01~B-07 关闭核对

| 项 | V2 结论 | 证据与说明 |
|---|---|---|
| **B-01** ToolInvoke/行动作/事件/failures 归属 | **已关闭（核心）；N-01 细节待补** | V2 `§3.2:93-102` 定义 `ChatRoundInput/Output`，`:112-114` 改为 `ToolRound`，注释明确 assistant 消息/SSE/执行事件/failures/工具消息追加/上限提示均由 server 侧完成；`:161-162` 说明 Runtime 不做单次工具调用，server 适配器转 `aiRoundResult` 后调既有 `s.runAIChatToolRound(ctx,w,run,prep.msgs,res,round,maxRounds)`，与 `aichat.go:551-599` 的完整职责（`:552-561` assistant 事件、`:564-589` tool 事件/执行/failures、`:590-597` tool 消息/flush/上限提示）对齐。**残留 N-01**：`§3.2:162` 引用 `step.TTFTMs`/`DurationMs` 填入 `aiRoundResult`，但 `ChatRoundInput`（`:93-98`）无这两个字段且 adapter 拿不到 Runtime 局部 `step`（`runAIChatToolRound` 本身不使用这两个值）；`runAIChatToolRound` 返回 `(msgs, failures)`，设计只说“调用”未写明必须 `prep.msgs, failures = ...` 回写（现调用点 `aichat.go:263` 有回写）；`ToolRound(ctx context.Context...)` 内调 `runAIChatToolRound(ctx iris.Context...)` 需明确 adapter 捕获原 `iris.Context`（不能把 `context.Context` 当 `iris.Context` 传入）。这些补明确后不阻断。 |
| **B-02** 错误分流 / `aiUpstreamFailMsg` / `UpstreamFail` / HTTP 502 vs SSE / `serverError` / `Finish`/`runStatus` | **未完全关闭（BLOCKING 残留）** | V2 新增 `ChatStream.ErrKind/ErrMsg`、`ChatRunResult{ErrKind,ErrMsg,DetailMsg,UpstreamFail}`（`§3.2:120-149`）并列出错误分支（`:156-160`），但仍存在以下可实现性/一致性缺口：<br>1. `§3.2:158` 要求 `Stream` error 时 server 适配器区分 `ErrKind` 为 `build`（`newAIUpstreamRequest` 失败）或 `upstream`（`aiClient.Do` 失败），但 `§3.1:76` 的 `OpenStream` 自己执行 `json.Marshal`+`http.NewRequestWithContext`+`aiClient.Do`，只返回 `(StreamResponse{}, err)` 普通 error，没有 typed/sentinel 分类；适配器拿不到“构造 vs Do”信息（`capability_providers.go` 的 `Round` 也只返回普通 error）。这同时造成 `!Opened && ErrKind=="build"` 无法正确触发 `serverError`。<br>2. `§3.2:158` 写 `ErrKind=="build"` 时 `ErrMsg = aiUpstreamFailMsg(runCtx, err)`，但现主循环 `newAIUpstreamRequest` 失败设置 `runErrMsg = "请求组装失败"`（`aichat.go:186-190`），不是 `aiUpstreamFailMsg`（该函数对普通 error 返回“上游请求失败”，`aichat.go:27-35`）；`§3.2:143` 的 `ErrMsg` 注释也未包含“请求组装失败”。<br>3. `§3.2:159` 非 200 设置 `UpstreamFail=true` 但未设置 `ErrKind`；`§3.2:160` 又定义 `UpstreamFail = (ErrKind=="upstream")`，两者矛盾（需明确非 200 的 `ErrKind="upstream"` 或改公式）。<br>4. `§3.2:158` 规定 `Opened` 时统一发 `error` 事件 `{"msg": DetailMsg}` 且 `DetailMsg=err.Error()`；但主循环 `aiClient.Do` 在已开流时现发的是 `{"msg": runErrMsg}`（`aichat.go:195-201`，`runErrMsg` 是 `aiUpstreamFailMsg` 的结果而非原始 `err.Error()`）；自省分支已开流时发 `aerr.Error()`（`aichat.go:147-156`），三种来源的 `DetailMsg` 口径仍混淆。<br>5. `§3.2:159` 写 `slog.Error("ai upstream error", "status", StatusText, "model", gw.Model)`，现实现是 `"status", resp.StatusCode`（整数，`aichat.go:214`）；`StreamResponse` 同时有 `StatusCode` 与 `StatusText`，设计应使用 `StatusCode` 以保持结构化日志字段。<br>6. `ChatRunResult` 不带原始 `error`/cause，`§3.2:158` 却要求 `handleAIChat` 调 `serverError(ctx,"build ai upstream request failed", err)`、`slog.Error(...,"err",err,...)`；`Run` 返回的 `error` 在 marshal/build/upstream/non-200/opened 各分支是什么未定义，`RunStatus`/`ErrMsg` 如何回填 `handleAIChat` 的局部 `runStatus`/`runErrMsg`/`run.finalContent` 也未逐项写出（只写“外层 defer 保留”）。<br>7. `Finish`（`§3.2:115`）规定仅 `RunStatus=="done"` 调用一次，但 `Done()` 返回 error/`!alive`/`Run` 返回 error 时是否调用、`run.content.String()` 如何取得（见 B-03）、以及自省分支保留在 `handleAIChat` 时错误映射（自省 build 错误当前走 `aiUpstreamFailMsg`+写 `writeFailMsg`，不走上表 `serverError`）未定义。 |
| **B-03** `ChatSink.Event`/SSE/usage/trace/`agent.Usage` JSON/Finish 内容 | **未完全关闭（BLOCKING 残留）** | V2 已修正 `Event` 注释：`§3.2:133` 明确“仅调用 `s.emitRunEvent`（含 `run.addEvent + flush + SSE`），不重复 `addEvent`”；`:134` 新增 `SSE` 仅调 `sseWriteEvent`，trace 由 defer 补记；`:161` 用 server 侧 `aiUsage` 转发 JSON，方向正确。仍有：<br>1. **`Usage` 重复声明（B-08）**：见下方独立项。<br>2. **`usage` 事件顺序/条件/落库差异**：`:161` 最终轮调用 `sink.Event("usage", aiUsage)`，按 `:133` 会走 `run.emit` → `addEvent → lastFlush=now → flush("running") → sseWriteEvent`（`ai.go:86-91`）；而现实现是 `if usageSum.TotalTokens > 0 { sseWriteEvent("usage",usageSum); run.addEvent("usage",usageSum) }`（`aichat.go:273-276`），不立即 flush、SSE 先于 addEvent，并在 `TotalTokens==0` 时不发 usage。V2 未保留该条件/顺序/节流语义，可能改变 SSE/快照时序。<br>3. **`Finish` 内容不可取得**：`:115`/`:161` 规定 `Finish(ctx, run.content.String())`，但 `serverStreamingRuntime.Run` 只持有 `ChatRequest`/`ChatSink`，`ChatSink` 没有 `Content()` 方法，`ChatRunResult.FinalContent` 又在 `:146` 明确“与 `run.content.String()` 语义不同”；Runtime 无法按字面取得 `run.content.String()`（除非额外让 adapter 的 `Finish` 忽略参数并自己捕获 `run`，或让 Runtime 自行累计 `Delta`；V2 未定义）。<br>4. **trace/defer 回填未定义**：`ChatRunResult.Trace []any` 与现 `trace []aiTraceStep`（`aichat.go:297-311`）类型不同；`:161` 让 Runtime 发 `sink.SSE("trace", trace)`，`:163` 又说外层 defer 仍执行 `run.addEvent("trace", trace)`，但 `handleAIChat` 如何从 `ChatRunResult.Trace` 得到 `trace` 并赋给局部变量、`run.finalContent=result.FinalContent`/`runStatus=result.RunStatus`/`runErrMsg=result.ErrMsg` 如何赋值未写明；若漏回填，`ai_runs.events` 将缺少 trace 或 execution recorder 的 `finalContent`/状态错误。<br>5. `§3.2:136` `Done() error` 未定义 `[DONE]` 写失败时是否仍 `RunStatus="done"`/`Finish`（现实现写失败提前 return，`aichat.go:278-280,707-709`）；`§3.2:132` `WriteRaw` 写“返回是否存活”未明确是 `err==nil`（现 `forwardAIStream` 对 `sseStreamWriter` 吞写失败返回 true，断连后继续运行，见 N-04）。 |
| **B-04** 自省范围/`handleAIChat` 范围表述 | **核心关闭；文档残留 N-02** | V2 `§3.2:163` 明确：S5-2B 仅迁移 `handleAIChat` 主循环；`streamAIChatRefine` 保留 server，仅 S5-2A 改经 `OpenStream`；`handleAIChat` 自省分支/外层/defer 保留，不声称全部逻辑在 Runtime；`§3.2:105` `Kind` 仅 `"chat" \| "pet_chat"`（已移除 `"refine"`）；T1 覆盖自省、T2 不再写“若纳入”。但 `§1.1:28` 仍写“`handleAIChat` 只做请求校验...初始化、defer 收尾与 sink/executor 适配”（遗漏自省分支/`streamAIChatRefine` 保留），`§2:46` 仍写“S5-2B 可复用 ChatSink 或保留 server 辅助（按切片验收）”，与 `:163` 相反；需清理（不阻断核心设计）。 |
| **B-05** `OpenStream` `StatusText`/snippet/headers/build-vs-connect/自省非 200 | **部分关闭；BLOCKING 残留（错误分类）** | 已明确：`StatusText` 必须等于 `resp.Status`（`§3.1:64`）；非 200 `io.LimitReader(resp.Body,1024)` + `strings.TrimSpace` + close（`:76`）；`X-Model-Request-Id` 新 UUID，调用方只传非空 `X-QA-Id`/`X-Session-Id`（`:59,76`）；自省非 200 转 `fmt.Errorf("upstream %s: %s", resp.StatusText, resp.Snippet)` 与现 `aichat.go:646` 一致（`:77`）。**残留**：`OpenStream` 内部执行 `json.Marshal`/`http.NewRequestWithContext`/`aiClient.Do` 并只返回普通 `error`（`:76`），没有定义可区分“请求构造失败（`build`）/建连失败（`upstream`）”的错误类型或结果字段，而 `§3.2:158` 要求适配器据此分流 `serverError("build ai upstream request failed")` vs `aiUpstreamFailMsg`/502/SSE，无法实现；`req.Headers` 在基础头之后拷贝（`:76`）允许覆盖 `Authorization`/`Content-Type`/`X-Model-Request-Id`，与“仅追踪头/不含鉴权”约束缺少强制/校验；自省 `newAIUpstreamRequest`/连接错误当前由 `handleAIChat` 用 `aiUpstreamFailMsg`/`writeFailMsg` 映射（`aichat.go:147-156,634-642`），V2 `§3.2:158` 的 `build→serverError` 只适用于主循环，未同列自省。 |
| **B-06** 双轨校验映射 | **已关闭（拆出）；N-03 残留** | V2 `§1.1:30` 明确将 `ai_sessions` 双轨校验与 `web` 拆出到 `2026-12-28_web-session-verification`（P1-S5-3）；V2 `§3` 不再有双轨设计/不可验证口径；新阶段 `MANIFEST.md` 已创建（PLANNED，首屏/关键要点提及按 `run_id → ai_runs.db_session_id` 关联和消息形状问题），`STAGES.md:28` 已登记新阶段。残留：V2 `§1.1:11`、本阶段 `MANIFEST.md:5,10-11`、`STAGES.md:18` 仍描述 S5-2C/`ai_sessions 双轨/web`（N-03），且 `STAGES.md:28` 行落在规则段之后不在原表体内，建议治理时整理。 |
| **B-07** `web/mcp` Provider/`web_search` 别名 | **已关闭（拆出）；N-03 残留** | 同上，V2 `§1.1:30` 已拆出，`§3`/T3 不再包含 `web` 设计；新阶段 MANIFEST 首屏明确 `capability.MCP` 当前无 `web.search` 能力发现、`web_search` 别名/审批保持问题（`2026-12-28_web-session-verification/MANIFEST.md:7`）。残留旧文同上（N-03）。 |

---

## 新发现问题（V2 引入/残留）

### B-08（BLOCKING，S5-2B，新引入）`internal/agent/streaming.go` 重复定义 `Usage`，与既有 `runtime.go` 冲突且文件边界未包含 `runtime.go`

- **证据**：V2 `§3.2:84` 标注代码位于 `internal/agent/streaming.go`，`:87-91` 定义：
  `type Usage struct { PromptTokens int64 `json:"prompt_tokens"`; ... }`；
  但 S5-1 基线已有的 `internal/agent/runtime.go:20-25` 已在同包定义无 JSON tag 的 `type Usage struct { PromptTokens… }`。同一 Go 包重复声明 `Usage` 会直接编译失败。若改法是把 JSON tag 加到既有 `Usage`，则需修改 `runtime.go`；但 V2 `§4:170` 的 S5-2B 文件边界只列 `internal/agent/streaming.go` 与 `streaming_test.go`，未列 `internal/agent/runtime.go`（且不得隐式修改 S5-1 基线冻结文件）。
- **影响**：S5-2B 无法编译；`ChatRunResult.Usage Usage` 引用哪个类型、`aiUsage` 与 `agent.Usage` JSON 是否一致都不确定。
- **建议**：明确二选一并更新设计/文件边界：(a) 保持 `runtime.go` 的 `Usage` 不动，在 `streaming.go` 用不同名类型（如 `StreamUsage`）并在 server 侧转换 `aiUsage`；或 (b) 在 S5-2B 文件边界显式加入 `runtime.go`，给现有 `Usage` 增加 JSON tag（确认不影响 S5-1 `RunResult` 任何序列化）并删除重复定义；T2 断言 `usage` SSE JSON 字段。

### N-01（NON-BLOCKING，S5-2B）`ToolRound` 细节：`ChatRoundInput` 字段、`prep.msgs` 回写、`iris.Context` 捕获

- **证据**：`§3.2:93-98` `ChatRoundInput` 仅 `Content/FinishReason/ToolCalls/Round/MaxRounds`；`:162` 却要求 adapter 填 `aiRoundResult{Content, ToolCalls, TTFTMs: step.TTFTMs, DurationMs: step.DurationMs}`（`step` 是 Runtime 局部，adapter 不可见，且 `ChatRoundInput` 无这两字段；现 `runAIChatToolRound` 实际不使用 TTFT/Duration）；`:162` 说调用 `s.runAIChatToolRound(ctx, w, run, prep.msgs, res, round, maxRounds)`，`runAIChatToolRound` 返回 `([]aiMessage,int)`，现调用点赋值 `prep.msgs, failures = ...`（`aichat.go:263,552-599`），V2 未明确回写；`ToolRound` 参数 `ctx context.Context` 而 `runAIChatToolRound` 首参为 `iris.Context`（`aichat.go:551`），需说明 adapter 捕获原始 `iris.Context` 而非 Runtime 的 `context.Context`。
- **建议**：删除/补充 `ChatRoundInput` 的 TTFT/Duration 字段或明确 adapter 不需要；写明 `prep.msgs, failures = s.runAIChatToolRound(irisCtx,...)`；`ToolRound` ctx 由 adapter 捕获 iris ctx。

### N-02（NON-BLOCKING，S5-2B/文档）B-04 的 V1 残留表述

- **证据**：`§1.1:28` 仍称 `handleAIChat` 只做请求校验/初始化/defer/sink/executor；`§2:46` 仍写“S5-2B 可复用 ChatSink 或保留 server 辅助（按切片验收）”，与 V2 `§3.2:163`（自省保留 server、仅 S5-2A 迁 OpenStream）不一致；建议统一清理。

### N-03（NON-BLOCKING，治理/文档）`Manifest/STAGES` 的 S5-2C 旧文、版本与表格位置

- **证据**：本阶段 `MANIFEST.md:5,10-11` 仍写“后续切片做 ai_sessions 双轨校验与 web”“3. S5-2C…”“三个切片独立验收”，与本文件 `:30` 及 V2 `§1.1:30` 的“已拆出 S5-3”冲突；`:17` 仍 `Manifest Version：V1`；`STAGES.md:18` 本阶段行仍写 `+ ai_sessions 双轨/web`，而新阶段行 `:28` 追加在“规则”段之后、不在原索引表内；`MANIFEST.md` 的 `DEL-177` 行仍 `NOT_CREATED`（本报告创建后应由 Maintainer 更新）。

### N-04（NON-BLOCKING，S5-2B）`ChatSink.WriteRaw`/`!alive` 与 `Open`/`Done` 错误语义需明确

- **证据**：`§3.2:132` `WriteRaw(line) bool // ... 返回是否存活`，`:161` `!alive` 立即返回 `RunStatus="failed"`；现 `forwardAIStream`（`ai.go:1368-1388`）的 tap 在 `io.WriteString(w,line)` 返回非 nil error 时返回 false，而 `sseStreamWriter.Write`（`sse.go:41-52`）即使底层断连也返回 `len(p),nil`、只置 `alive=false`，因此生产中 `forwardAIStream` 通常仍返回 `alive=true`，循环继续跑完并落库（`aichat.go:133-136,228-239`）。设计必须规定 `WriteRaw` 返回 `err==nil`（而不是读取 `sseStreamWriter.alive`），否则断连会提前停止运行，违反“断连后继续运行/轮询恢复”。`Open() error`（`:131`）与 `Done() error`（`:136`）的错误处理、`Done` 失败时是否仍 `RunStatus="done"`/`Finish` 也应明确。
- **建议**：在 `ChatSink` 注释写明 `WriteRaw` 与现 `forwardAIStream` tap 的 `err==nil` 等价；`Open`/`Done` 错误按现 `openAIChatStream`/`[DONE]` 提前返回语义定义并加 T2 测试。

### N-05（NON-BLOCKING，S5-2A/测试）`OpenStream`/`Round` payload 差异与 fake 清单仍未文档化

- **证据**：V2 `§3.1:78` 仅说“与 Round 不同，OpenStream 不做 `_thinking`/model/stream 改写”，但现 `buildAIChatPayload`（`aichat.go:429-496`）只按全局 `s.cfg.AI.Chat.Thinking` 写 `chat_template_kwargs`（`:471-473`），无 `_thinking`，不读取 `Gateway.Thinking`；`Round`（`capability_providers.go:171-191`）会消费 `_thinking`/用 `Gateway.Thinking` 覆盖。需明确 `OpenStream` 不应用网关 Thinking 是保持现状的设计决定（当前主循环/自省本来直接发送 `buildAIChatPayload`，`aichat.go:178-186,621-634`），否则与 `Round` 语义混淆。另 `§3.1:78` 仅笼统提“S4 已有单测 fake 需同步补方法”；实际全仓库实现 `capability.LLM` 的测试 fake 为 `internal/server/capability_providers_test.go:285-298` 的 `fakeLLMProvider`（`registry_test.go` 仅有不实现 LLM 的 `wrongImpl`），应列出文件并定义其 `OpenStream` 返回 Body/Status/error 行为供 T1 注入。
- **建议**：补充 `OpenStream`/`Round` thinking 差异说明与测试；T1 增补带/不带 `_thinking`、`Gateway.Thinking` 的 payload 恒等断言；在测试设计列出 fake 文件与 fake `OpenStream` 行为。

---

## 结论与是否可进入实施

- **整体结论**：**FAIL**。
  - **B-02 残留（BLOCKING）**：`ErrKind` 无法由通用 `OpenStream` error 区分 `build`/`upstream`；`build` 的 `ErrMsg` 与现 `"请求组装失败"` 不符；非 200 未设置 `ErrKind` 与 `UpstreamFail=(ErrKind=="upstream")` 矛盾；`Opened` 连接错误事件 `DetailMsg` 与现 `runErrMsg` 不符；`slog` `status` 用 `StatusText` 而非 `StatusCode`；原始 error/`RunStatus`/`runStatus`/`runErrMsg` 回填未完整定义。
  - **B-03 残留（BLOCKING）**：`sink.Event("usage")` 改变现 usage 顺序/条件/立即 flush 语义；`Finish(ctx, run.content.String())` 在 Runtime 侧无 `run.content` 访问路径；trace/`run.finalContent`/`runStatus` 回填与 `Done` 错误未明确。
  - **B-05 残留（BLOCKING）**：`StatusText`/snippet/自省非 200 已明确，但请求构造 vs 建连错误分类仍无法通过 `OpenStream` 普通 error 实现，`serverError` vs 502/SSE 分流不可验证；`Headers` 覆盖顺序/校验仍未约束。
  - **B-08（新引入，BLOCKING）**：`streaming.go` 重复定义 `Usage` 与既有 `runtime.go:20-25` 冲突，文件边界未包含 `runtime.go`。
  - **B-01/B-04/B-06/B-07 核心已关闭**；B-01 有 N-01 实现细节、B-04 有 N-02 文案冲突、B-06/B-07 有 N-03 Manifest/STAGES 残留，均需清理但不单独阻断。
- **是否可进入实施**：**否（当前不可进入任何切片实施授权）**。需 Designer 修订 V3 关闭 B-02/B-03/B-05/B-08，清理 N-01~N-05（尤其 `§1.1:28`、`§2:46`、V2/Manifest/STAGES 的 S5-2C 旧文与 `Usage` 文件边界），再提交第 3 轮独立设计复审；S5-2A/B 仍需分别授权、分别验收。**本审查结论不代表用户批准、验收或实施/提交授权**。
- **声明**：本次仅静态审查与只读命令（`git status`/`git rev-parse`/`ls`/`sed`/`grep`；未运行测试/构建，设计未实施），未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件 `DESIGN_REVIEW_STREAMING_RUNTIME_ROUND2.md`（`DEL-177`）。Manifest 中 `DEL-177` 的登记与版本号由 Maintainer 后续按治理流程更新。
