# Agent Runtime 与工具执行管线（P1-S5）详细设计 V3 独立复审报告（第 3 轮）

## 首屏摘要（面向人）

- **一句话结论**：V3 已关闭第 2 轮 `DEL-163` 的 3 项 BLOCKING 残留（`B-02` 审批适配器/旧 observer 双轨、`B-03` `ToolOutcome`/跨 stage 状态与 `Run` 错误、`B-04` `§5.2` 与 `§4.3` 的 Runtime 契约冲突），`B-01` 保持关闭；未发现新的 BLOCKING 项。仍存在若干 **NON-BLOCKING** 旧摘要/风险文案残留与实现细节未明确（`N-01`~`N-07`），不影响设计整体可实现性。**整体结论 CONDITIONAL PASS（0 BLOCKING）**，建议清理文档残留后在用户批准前提下进入实施。
- **当前状态**：`DEL-164` 第 3 轮独立设计复审完成（仅静态只读核对；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；`DEL-161` V3 待用户/下一轮确认，未改源码。
- **用户需要做什么**：确认是否接受 V3 及本轮非阻断项；若要求文档完全一致，可先让 Maintainer 清理 `N-01`/`N-02`/`N-03`/`N-04`/`N-05` 的残留文案并更新 Manifest，再进入实施授权；这些清理不构成新的设计阻断。
- **关键要点**：
  1. **B-02 已关闭**：`§4.2:134-140` `ApprovalOutcome` 已包含 `FromSessionAllow bool`（`:138`）；`§4.2:147-158` 与 `§5.1:270-279` 已统一为「`aiApprovalAdapter` 唯一事件发射点」：allowed 仅发 resolved `remembered:true`、不发 request；否则先 `hub.create` 再发 `approval_request`；`runCtx` 使用 `aiToolRunCtx(irisCtx)`（非请求 ctx）；ctx Done 内部 `run_ended`、对外事件 `"declined"`、错误 `"运行已结束，写操作已跳过"`、`remove`+`slog.Info`；timeout 文案/remove/事件映射齐全。与现 `ai.go:1195-1280`、`ai_runs_test.go:83-123`、`aiapproval_test.go:351-383` 一致。
  2. **B-03 已关闭**：`§5.1:243-252` 定义 per-call `toolRunState{tool,needApproval,grant,hasGrant,args}` 经 `ToolRequest.Meta[serverToolStateKey]` 在 stage 间传递；`§5.1:253` 明确 interactive/static 对 `ToolPipeline.Run` 非 nil error 的处理；`§5.1:255-260` interactive 顺序与现 `runToolWithApproval` 等价；`§5.1:261-265` static `lookup→guard→filepath→execute` 与 `pipeline.go:108-150`、`aijob_agent.go:287-301` 精确对齐，外层 `execAgentTool` 预校验保留且不重复；`jobAllowWrite` 两分支与 `map error→Go error` 保持。
  3. **B-04 已关闭**：`§4.3:223-230` 与 `§5.2:284-299` 已一致：错误路径 partial `RunResult`（`Content` 空、`Reasoning/Usage/Rounds/ToolCallsUsed` 保留）、`Logf` 绑定 `rctx.Logf(stepID,...)` 闭包、`aiChatAgentWith` 构造 `tools/effectiveGrant/stepDef/runCtx`、明确不读取 `Options["toolCtx"]`、`Kind` 映射（`mail_advice`/`pet_mind→pet_reactor`/其余 `pipeline_llm`）、`Options[agentRunExtrasKey]`、executor 闭包与错误包装均与现 `aijob_agent.go:151-273`、`pipeline.go:213-221` 对齐。
  4. **剩余非阻断项**：旧摘要/证据/风险表仍有 V1/V2 的 `pre`/observer 措辞（`§1.1:36`、`§2:55-56`、`§10:354`、`§5.1:255`），adapter 结构字段/命名细节（`§4.2:154` vs `§5.1:271`），timer drain 表述不一致（`§4.2:156` vs `§5.1:274`），`rctx==nil` 调用方括号说明与现源码不符（`§4.3:225`），`agentRunExtras.toolPayload` 字段说明不一致（`§4.3:226` vs `§5.2:286,296`），`Run` 错误优先级细节（`§5.1:253`），以及 Manifest 元数据/`DEL-164` 登记；均列为 NON-BLOCKING。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-164` |
| Stage | `2026-12-28_agent-runtime` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-28 |
| 文档类型 | `DESIGN_REVIEW`（第 3 轮） |
| 审查对象 | `DEL-161` Agent Runtime 与工具执行管线（P1-S5）详细设计 V3 |
| 前序审查 | `DEL-162` 第 1 轮（V1，FAIL：B-01~B-04 + N-01~N-06）；`DEL-163` 第 2 轮（V2，FAIL：B-02/B-03/B-04 残留旧文） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer，未参与 P1-S5 设计、实施或决策；仅依据只读设计/治理文档、上游目标架构、现状源码与只读命令独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或提交/实施授权。 |
| 本轮结论 | **CONDITIONAL PASS**（**0 项 BLOCKING**；B-02/B-03/B-04 已关闭，B-01 保持关闭；N-01~N-07 为 NON-BLOCKING） |

---

## 审查对象与版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-28_agent-runtime/MANIFEST.md` | V3 内容（`DEL-161` V3 SUBMITTED；`DEL-162`/`DEL-163` VERIFIED；`DEL-164` 尚未登记；注：`:19` 元数据仍写 `Manifest Version：V1`，见 N-07） |
| 详细设计（受审） | `/data/workspace/workbench/.project-execution/stages/2026-12-28_agent-runtime/design/DESIGN_AGENT_RUNTIME.md` | `DEL-161` V3 / SUBMITTED（363 行） |
| 第 1 轮审查 | `/data/workspace/workbench/.project-execution/stages/2026-12-28_agent-runtime/review-reports/DESIGN_REVIEW_AGENT_RUNTIME.md` | `DEL-162` V1 / VERIFIED |
| 第 2 轮审查 | `/data/workspace/workbench/.project-execution/stages/2026-12-28_agent-runtime/review-reports/DESIGN_REVIEW_AGENT_RUNTIME_ROUND2.md` | `DEL-163` V1 / VERIFIED |
| 决策记录 | `.../decisions/DECISION_RECORD_AGENT_RUNTIME_DESIGN_SCOPE.md` | `DEL-160` / `DEC-20261228-005` |
| 上游目标架构 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_dsh-architecture-design/design/DESIGN_WORKBENCH_TARGET_ARCHITECTURE.md` | `DEL-102` Part 4.5/4.6/6.4/6.5、Roadmap P1 |
| 源码基线 | git `HEAD` = `d0efab1`；`git status --short` 仅显示既有 `.project-execution/project-management/STAGES.md` 修改及未跟踪的 `.project-execution/stages/2026-12-28_agent-runtime/` | 只读 |
| 重点核对源码 | `internal/server/{ai.go,aichat.go,aijob_agent.go,aiapproval.go,pipeline.go,tool_registry.go,aitools.go,pet_reactor.go,mail_advice.go,execution_shadow.go}`、`internal/pipeline/pipeline.go`、测试 `internal/server/{aiapproval_test.go,ai_runs_test.go,aijob_agent_test.go}` | 只读 |

---

## 方法与限制

1. **静态对照**：逐项复核 V3 对第 2 轮 `B-02/B-03/B-04` 的整改，并重扫 `§1.1/§2/§4.1/§4.2/§4.3/§5.1/§5.2/§5.3/§10/§7/§6` 是否仍有 V1/V2 旧文冲突；同时对照现状源码（`runToolWithApproval`、`execPipelineTool`、`execAgentTool`、`aiChatAgentWith`、`aiApprovalHub`、`RunContext.Logf/SetReasoning`、`pet_reactor`/`mail_advice` 调用点、既有审批测试）。
2. **只读命令**：使用 `git status --short`、`git rev-parse --short HEAD`、`ls`、`sed`、`grep`；未运行测试/构建（设计未实施，无可执行产物），未修改任何源码、测试、配置、文档或既有报告。
3. **限制**：设计尚未实施；结论针对 V3 设计文本的正确性、可实现性、行为/权限/事件等价与测试可验证性；不验证未来实现运行时行为，也不构成用户批准、验收或提交/实施授权。

---

## B-02 / B-03 / B-04 与 B-01 关闭核对

### B-02 — 审批适配器事件 / session 放行 / ctx / outcome 映射：**已关闭**

| 检查点 | 结论 | 证据/说明 |
|---|---|---|
| `ApprovalOutcome.FromSessionAllow` 字段 | **已满足** | V3 `§4.2:134-140` 代码块已含 `FromSessionAllow bool`（`:138`），`:147` 说明仅内部用于事件映射；第 2 轮「结构体缺字段」已关闭。 |
| allowed 分支不创建 pending、不发 `approval_request`，仅 resolved remembered | **已满足** | `§4.2:155` 与 `§5.1:272` 一致：`hub.allowed(...)` 为真时不 `create`、不发 request，只 `emitRes({id,outcome:"approved",remembered:true})` 并返回 `Remembered:true/FromSessionAllow:true`；与现 `ai.go:1219-1227`、`aiapproval_test.go:351-383` 一致。 |
| `hub.create` 之后才发 `approval_request` | **已满足** | `§4.2:155`、`§5.1:273`：`ch := hub.create(...)` 之后 `emitReq(...)`；第 2 轮旧 `§5.1:268-275` 的 observer/双轨描述已删除；与现 `ai.go:1231-1239` 一致。 |
| `runCtx` 为 `aiToolRunCtx(irisCtx)`、请求断连仍等待 | **已满足** | `§4.2:156`、`§5.1:258`、`§5.1:271`、`§5.1:277` 均规定 `runCtx` 由调用方传入 `aiToolRunCtx(irisCtx)`，非请求 Connect ctx；与现 `ai.go:1253`、`ai_runs_test.go:83-123`（`TestRunToolWithApproval_RequestCancelKeepsWaiting`）一致。 |
| ctx Done 内部 `run_ended` / 对外事件 `"declined"` / 错误文案 / remove+slog | **已满足** | `§4.2:150-151`、`§5.1:277-278`：`remove`、`slog.Info("ai approval aborted","tool",...,"reason","run ended")`、内部 `run_ended`、对外事件值 `"declined"`、错误 `"运行已结束，写操作已跳过"`；与现 `ai.go:1253-1261` 一致。 |
| timeout / decline / approve / allowSession 语义与文案 | **已满足** | `§4.2:149-152`、`§5.1:275-278`：decline `"user declined this operation"`、timeout `"user did not confirm within 5 minutes, operation cancelled"` + remove、approve/allowSession `Remembered=(AllowSession && SessionKey!="")`；与现 `ai.go:1240-1278` 一致。 |
| `SessionKey/Rememberable` 计算归属 | **已满足** | `§4.2:154` 与 `§5.1:271-272` 规定由 `runToolWithApproval` 从 `run.sessionID`/`currentUserID` 计算 `aiApprovalScope` 并填入请求，adapter 不再自行计算；与现 `ai.go:1212-1218,1233` 一致。 |
| 唯一事件发射点 / shadow 成对 | **已满足** | `§4.2:154-156` 与 `§5.1:270-279` 声明 adapter 为唯一事件发射点，`emitReq/emitRes` 内部调用 `emitRunEvent` + `emitApprovalShadow`；与 `ai.go:94-100`、`execution_shadow.go:208-215` 一致。adapter 结构/命名细节见 N-02。 |
| timer 清理与 `§4.2`/`§5.1` 一致性 | **NON-BLOCKING（N-03）** | `§4.2:156` 写「停止并 drain」，`§5.1:274` 仅写 `defer timer.Stop()`；Go timer channel 有缓冲、不造成 goroutine 泄漏，属于表述细节，见 N-03。 |
| 旧 observer 文案残留 | **NON-BLOCKING（N-01）** | 规范性段落 `§4.2`/`§5.1` 已统一，但 `§2:55`、`§10:354` 仍有「observer」旧措辞（`§10:354`「事件由原位置 observer 保持字段」）；见 N-01。 |

**B-02 结论：关闭。** 第 2 轮指出的「`§5.1` 旧 adapter/observer 双轨」与「`FromSessionAllow` 结构体缺字段」均已消除。

### B-03 — 跨 stage 状态、`Run` 错误处理、static 顺序与错误包装：**已关闭**

| 检查点 | 结论 | 证据/说明 |
|---|---|---|
| per-call 状态定义与跨 stage 传递 | **已满足** | `§5.1:243-252` 定义 `toolRunState{tool,needApproval,grant,hasGrant,args}`，每次调用新建并通过 `ToolRequest.Meta[serverToolStateKey]` 传给各 stage；指针仅存活于一次 `Run`，不跨请求共享、stage 实例无状态。`ToolOutcome` 保持只含 `Result/Err`（`§4.1:89-92`），不再用 `outcome` 错误承载 `needApproval`。 |
| `ToolPipeline.Run` 返回 error 的处理 | **已满足** | `§5.1:253`：interactive 若 `Run` 返回非 nil error 则由 `runToolWithApproval` 返回 `map{"error": err.Error()}`；static 若 `Run` 返回 nonnil 且 `outcome.Err==nil` 则返回该 error，否则返回 `(outcome.Result, outcome.Err)`。均不再静默丢弃 `Run` error。细节优先级见 N-06。 |
| interactive 阶段顺序与现实现等价 | **已满足** | `§5.1:255-260`：`lookup/classify → guard → approval → execute → post`；未知工具短路走 `execAITool(ctx, call)`（对应 `ai.go:1196-1199`）；默认 grant `Profile:"chat",AllowApproval:true,Stack:["agent:chat"]`（`ai.go:1200-1205`）；`authorizeTool` Allow/Deny/NeedApproval（`ai.go:1206-1211`）；approval 仅 `needApproval` 时执行并走 adapter；execute 走 `execChatTool`（`ai.go:1284`）；`tool_result` SSE/执行事件仍由 `runAIChatToolRound` 外层保持（`§5.1:260`）。 |
| static 顺序与现实现精确一致 | **已满足** | `§5.1:261-265`：`guard` 中 `toolGrantFromContext` 否则 `splitAllowWrite(def.AllowWrite)` 并 `authorizeTool`，非 Allow 写 `outcome.Err = fmt.Errorf("%s", reasonOrDefault)`（默认 `"write tool %q must be listed in allowWrite"`）；`filepath` 仅 `pipelineFileTools` 且位于 guard 之后；`execute` 生成 `pipe-<uuid>`、`withToolContext` 内按 `hasGrant ? grantAllowList(grant) : def.AllowWrite` 设置 `jobAllowWrite`、调 `execAITool`，结果 map 中非空 `error` 转 `outcome.Err`；与 `pipeline.go:108-150` 逐行一致（`validateFileStepPath` 在 guard 后，`jobAllowWrite` 分支在 `pipeline.go:139-142`，map error 转 Go error 在 `pipeline.go:145-149`）。 |
| `execAgentTool` 外层预校验不重复、错误包装保持 | **已满足** | `§5.1:261,268`：白名单 `"tool not allowed: "`、预解析 `"invalid tool arguments: "` 保持在 `execPipelineTool` 之前且不进入管线；`execAgentTool` 的 `map{"error": err.Error()}` 包装保持；与 `aijob_agent.go:287-301` 一致。 |
| `runToolWithApproval` / `execPipelineTool` 签名与核心函数不变 | **已满足** | `§5.1:267-269`：两入口签名、返回语义保持，`execAITool`/`execChatTool`/`authorizeTool`/`aiApprovalHub` 继续为底层核心不重写。 |
| 旧 `pre` 描述残留 | **NON-BLOCKING（N-01）** | `§1.1:36` 仍写管线阶段 `pre` 含「文件步路径校验」，`§2:56` 仍写 static `pre（白名单/参数/文件路径校验按现有顺序与文案）`，与 `§4.1:112`/`§5.1:261-265` 的 `lookup→guard→filepath→execute` 不一致；规范性 §5.1 已正确，见 N-01。 |
| `§5.1:255`「写 outcome 标记」措辞 | **NON-BLOCKING（N-01）** | `§5.1:257` 仍写「Allow → 写 `outcome` 标记 `needApproval=false` 继续」，按 `§5.1:252` 语义应写 `toolRunState` 而非 `ToolOutcome`；仅为措辞残留，见 N-01。 |

**B-03 结论：关闭。** 第 2 轮指出的 three 项（`ToolOutcome` 无 `needApproval`、stage 间状态传递未定义、`Run` 错误被忽略）均已解决；static 顺序与错误包装与现状源码一致。

### B-04 — Runtime 错误语义 / Logf / grant/runCtx/stepDef / Kind / extras / executor：**已关闭**

| 检查点 | 结论 | 证据/说明 |
|---|---|---|
| 错误路径 partial `RunResult`（Content 空、Reasoning/Usage/Rounds/ToolCallsUsed 保留） | **已满足** | `§4.3:224` 明确要求；`§5.2:290` 成功/空正文终止返回 `RunResult{Content,Reasoning,Usage,Rounds,ToolCallsUsed}`，`§5.2:298` 错误返回 `result.Content, result.Reasoning, err`。与现 `aijob_agent.go:236-255`（错误/空正文返回 `""`, `reasoning.String()`, err）及 `pipeline.go:213-221`（始终 `SetReasoning`）一致。 |
| `Logf` 绑定与日志文案 | **已满足** | `§4.3:225` 明确 `Logf` 闭包 `if rctx != nil { rctx.Logf(stepID, format, args...) }`，Runtime 全部日志经 `req.Logf`；`§5.2:291` 统一经 `req.Logf`；与 `aijob_agent.go:188-195` 闭包及 `pipeline.go:344` `Logf(stepID, format, args...)` 签名一致；第 2 轮「直接绑定 `rctx.Logf`」已删除。括号中调用方说明见 N-04。 |
| grant / runCtx / stepDef 归属与 runCtx 传递 | **已满足** | `§4.3:226` 与 `§5.2:294-298` 一致：`aiChatAgentWith` 在调用 Runtime 前构造 `tools := s.scheduledAgentTools(...)`、`effectiveGrant`（`opt.Grant` 克隆或兼容 grant）、`stepDef`、`runCtx := withToolGrant(ctx, effectiveGrant)`；`§5.2:289` 明确 Runtime 不读取 `Options["toolCtx"]`；`§5.2:298` `Run(runCtx, req, executor, nil)`；与 `aijob_agent.go:154-177` 一致。第 2 轮 `§5.2` 旧 `Options`/runCtx 摇摆文本已删除。 |
| `Options[agentRunExtrasKey]`、tools / `update_state` / `aiToolsPayload` | **已满足（细节见 N-05）** | `§4.3:226` 放 `agentRunExtras{tools []aiTool, toolPayload any}`，`§5.2:286` 从 `req.Options[agentRunExtrasKey]` 取 `tools` 并保持 `scheduledAgentTools` 顺序、`rctx.JobID>0` 追加 `update_state`（`aijob_agent.go:276-282`）与 `aiToolsPayload` 格式；`§5.2:296` 构造 `Options: map[string]any{agentRunExtrasKey: agentRunExtras{tools: tools}}`。`toolPayload` 字段填充说明小差异见 N-05。 |
| Kind 映射 | **已满足** | `§4.3:227`：`mail_advice`→`"mail_advice"`、`pet_mind`→`"pet_reactor"`、其余→`"pipeline_llm"`；`§5.2:296` 使用 `kindFromStepID(opt.StepID)`；与实际调用点 `pet_reactor.go:299`（`StepID:"pet_mind"`）、`mail_advice.go:121`（`StepID:"mail_advice"`）、`pipeline.go:214`（任意 stepID）一致。 |
| executor 闭包、返回 any、错误包装 | **已满足** | `§4.3:228`、`§5.2:291,297`：executor 捕获 `opt/allowedNames/stepDef/rctx` 调 `s.execAgentTool(ctx, aiToolCall{...}, opt.ToolNames, stepDef, rctx)`；static `outcome.Err` 在 `execPipelineTool` 转 Go error，`execAgentTool` 再转 `map{"error": err.Error()}`；与 `pipeline.go:145-149`、`aijob_agent.go:295-300` 一致。 |
| `Server.agentRuntime()` nil-safe、EventSink、零内部依赖 | **已满足** | `§5.2:293` `s.agentRT != nil` 返回，否则临时 `&serverAgentRuntime{s:s}`；`§4.3:229` EventSink S5-1 传 nil；`§5.2:292` server 侧仍调 `s.aiChatRound`（保持 S4 LLM capability seam），`§4.1:113`/`§4.3:230` `internal/agent` 仅依赖标准库。 |

**B-04 结论：关闭。** 第 2 轮指出的 `§5.2:284,290,293` 与 `§4.3` 的冲突（`Options["toolCtx"]`、直接 `rctx.Logf`、grant/runCtx 摇摆、Kind 无映射）均已消除。

### B-01 — `ToolStage`/`ToolPipeline` 携带 `outcome`、短路/空管线/并发语义：**保持关闭**

- `§4.1:89-92` `ToolOutcome{Result any; Err error}`；`§4.1:94-97` `ToolStage.Handle(ctx, req, outcome *ToolOutcome, next func(context.Context) error) error`；`§4.1:103-113` `NewToolPipeline`/`Run`、nil outcome 内部创建并丢弃、正常 `next(ctx)`、短路写 `Result/Err` 返回 nil、stage 非 nil error 停止并返回、`next` 仅一次、空 stages 返回 nil、`stages` 固定且可并发、每次调用构造管线。T1 `§7:324` 覆盖对应断言。与第 2 轮一致，无回退。

---

## 前序 N-01~N-06 复核与新增 NON-BLOCKING 项

### 前序 N-01~N-06 复核

| 项 | 状态 | 说明 |
|---|---|---|
| N-01 管线空阶段/短路/并发细节 | 已闭合/残留建议 | `§4.1:107-113` 已明确 nil outcome、`next` 仅一次、空 stages、stage 无状态；未要求运行时检测 stage 重复调用 `next`，可由 T1 验证正常约定，不影响实现。 |
| N-02 审批适配器细节（`run==nil` 合成 ctx） | 部分明确 | `emitRunEvent` 在 `run==nil` 时仅写 SSE（`ai.go:94-100`），`emitApprovalShadow` 在 `run==nil` 或 `execRecorder==nil` 时 no-op（`execution_shadow.go:208-215`）；设计未显式写适配器对 `run==nil` 的行为，但 `runToolWithApproval` 可通过 `*aiRunState` 为 nil 沿用现有函数；T4 已有事件/归属断言，建议补充合成 ctx 用例。 |
| N-03 文件边界/范围 | 已明确 | `§6:309-318` 新增/修改/零改文件边界清晰；`§8:335-340`、`§9:342-347` 明确 S5-2 留 chat 流式主循环、LLM 主 SSE、`ai_sessions` 双轨、web；无迁移/路由/前端/依赖变更。Manifest 登记见 N-07。 |
| N-04 测试 T1~T8 补强 | 已覆盖 | `§7:325` T2 覆盖既有审批/取消测试与 allowed 无 request、create→request、ctx Done 事件/错误/remove、timeout、shadow；`:326` T3 覆盖白名单/非法参数/未知工具/未授权+非法 path 顺序/两分支 `jobAllowWrite`/map error；`:327` T4 覆盖 adapter 全分支/归属/一次性/session allow/timer 无泄漏；`:328` T5 覆盖 fake Runtime 字段断言、partial reasoning/Content 空、日志、grant/runCtx、pet/mail 条件、`forceAnswer`、`update_state`；`:329` T6 fake Approver/ToolExecutor/Runtime；`:330`/`:331` 范围与回归/构建/烟测。建议在实施报告列出实际命令与结果。 |
| N-05 Manifest/文档一致性 | 部分残留 | 设计 V3 规范性段落已统一，但仍有 N-01 的旧摘要/风险文案；`MANIFEST.md:19` `Manifest Version：V1` 未更新；`DEL-164` 未登记（见 N-07）。 |
| N-06 上游 P1 范围边界 | 保持一致 | S5-1 明确仅契约+统一工具管线+非流式 Runtime 迁移；S5-2 留 chat 流式主循环/LLM 主 SSE/`ai_sessions` 双轨/web，未声称 P1 全部入口迁移完成，符合 `DEL-102` P1 子集边界。 |

### 本轮 NON-BLOCKING 发现（N-01~N-07）

1. **N-01 — 旧摘要/证据/风险表的 V1/V2 措辞残留（NON-BLOCKING，文档一致性）**
   - `§1.1:36` 仍写「管线阶段：`pre`（参数解析/校验与文件步路径校验）…」；`§2:55` 写「SSE/事件发射保留在 server observer 回调」；`§2:56` static 行仍写「`pre`（白名单/参数/文件路径校验按现有顺序与文案）」；`§10:354` 风险缓解仍写「事件由原位置 observer 保持字段」；`§5.1:255` 标题段写「写 `outcome` 标记 `needApproval=false`」。
   - 影响：规范性段落 `§4.1:112`、`§4.2:154-156`、`§5.1:243-279` 已明确 interactive/static 实际顺序、adapter 为唯一事件发射点、状态在 `toolRunState`/`ToolRequest.Meta` 中传递；这些残留不改变实现，但可能误导阅读者。
   - 建议：将 `§1.1`/`§2` 的 `pre` 描述同步为 `§4.1:112`/`§5.1:255-265`；把 `§2:55`/`§10:354` 的「observer」措辞改为「审批事件由审批适配器回调（`emitRunEvent`+`emitApprovalShadow`）发射；`tool_result` 等执行事件仍由外层发出」；`§5.1:255` 改为写 `toolRunState`。

2. **N-02 — 审批适配器字段/命名细节未完全写实（NON-BLOCKING，实现可澄清）**
   - `§4.2:154` 称 adapter 持有 `onRequest/onResolved` 回调并绑定当前 `iris.Context`、`aiRunState`、`aiStreamWriter`；`§5.1:271` 的 struct 定义为 `aiApprovalAdapter{s; hub; timeout; run; emitReq; emitRes}`，字段名为 `emitReq/emitRes`，且未列出 `ctx`/`userID` 字段，而 `§5.1:272-273` 使用 `req.SessionKey`/`userID` 调用 `hub.allowed`/`hub.create`。`§5.1:271` 又写 `RequestApproval(runCtx, req)` 中 `runCtx` 必须为 `aiToolRunCtx(irisCtx)`，但 struct 未含 `irisCtx`。
   - 影响：实现者可按 §4.2:154 在每次调用构造时绑定 `ctx`/`run`/`w` 或通过闭包捕获 `userID/irisCtx` 实现，不构成行为矛盾；但字段清单与命名不一致，易产生两种写法。
   - 建议：统一命名（`onRequest/onResolved` 或 `emitReq/emitRes`），在 struct 中补 `ctx iris.Context`/`userID int64` 或注明由构造时闭包绑定；同时把 `§4.2:153` 的 `outcome.Error` 明确为审批结果字段（避免与 `ToolOutcome` 混淆）。

3. **N-03 — timer 停止/drain 表述不一致（NON-BLOCKING，行为细节）**
   - `§4.2:156` 写 `time.NewTimer(timeout)`「停止并 drain」；`§5.1:274` 仅写 `timer := time.NewTimer(timeout); defer timer.Stop()`，未写 drain。
   - 影响：`time.Timer` 通道带缓冲，`Stop` 后不 drain 不会泄漏 goroutine，也不影响本次调用结果；但与设计文字不完全一致，T4「timer 停止无泄漏」的验证口径可能产生歧义。
   - 建议：统一为 `defer timer.Stop()`（或对未触发分支执行非阻塞 drain），并在 T4 断言多次调用/超时后无 pending 残留。

4. **N-04 — `rctx==nil` 调用方括号说明与现源码不符（NON-BLOCKING，事实澄清）**
   - `§4.3:225` 写「`rctx==nil`（mail_advice/pet_reactor 的部分调用）时 no-op」；但现 `mail_advice.go:120-127` 传入 `pipeline.NewRunContext(0, 0)`、`pet_reactor.go:311` 传入 `pipeline.NewRunContext(orgID, userID)`，均非 nil；`aijob_agent.go:151` 签名/注释允许 nil（测试或未来调用方可能传 nil），因此闭包的 `if rctx != nil` 仍应保留。
   - 影响：不改变 `if rctx != nil` 的实现（必要防御）；但括号内的调用方事实错误，会误导测试是否覆盖 nil。
   - 建议：改为「`rctx==nil`（签名允许的独立/测试调用）时 no-op；现有 mail_advice/pet_reactor 生产调用传非 nil `NewRunContext`」。

5. **N-05 — `agentRunExtras.toolPayload` 字段说明不一致（NON-BLOCKING，实现细节）**
   - `§4.3:226` 定义 `agentRunExtras{tools []aiTool, toolPayload any}`，并写「`toolPayload = aiToolsPayload(tools)` 在 Runtime 内按现有格式构造」；`§5.2:296` 构造为 `agentRunExtras{tools: tools}`（未设置 `toolPayload`），`§5.2:286` 只取 `agentRunExtras.tools`。
   - 影响：若 Runtime 在每轮直接用 `aiToolsPayload(tools)` 构造 payload，则 `toolPayload` 字段无实际用途；若设计意图缓存 payload，则 §5.2 字面未填充。两种做法行为等价（`payload` 构造逻辑保持一致即可）。
   - 建议：删除未使用的 `toolPayload` 字段，或明确 `aiChatAgentWith` 构造时赋值/ Runtime 首次构造缓存；T5 断言 `aiToolsPayload` 输出与 `update_state` 条件即可。

6. **N-06 — `ToolPipeline.Run` error 与 `outcome.Err` 同时非 nil 时的优先级（NON-BLOCKING）**
   - `§5.1:253`：interactive 对 `Run` 返回非 nil error 返回 `map{"error": err.Error()}`；static 仅当 `outcome.Err==nil` 时返回 `Run` error，否则返回 `(outcome.Result, outcome.Err)`。
   - 影响：正常 stage 在业务错误时短路返回 nil（`§4.1:109`），只有管线内部错误才返回非 nil `Run` error，此时 `outcome.Err` 通常为 nil；两模式差异在实践中不触发，但契约文字不统一。
   - 建议：统一优先级（例如 `Run` error 优先，或明确 static 以 `outcome.Err` 优先并说明理由），并在 T1/T3 增加 fake stage 返回 error 的断言。

7. **N-07 — Manifest 元数据与 `DEL-164` 登记（NON-BLOCKING，治理）**
   - `MANIFEST.md:19` 仍为 `Manifest Version：V1`（正文首屏/交付物已是 V3）；`DEL-164` 尚未登记（本轮报告创建后由 Maintainer 登记）；`MANIFEST.md:26` `DEL-161` V3 SUBMITTED、`:27-28` `DEL-162`/`DEL-163` VERIFIED 与现状一致。
   - 建议：Maintainer 后续更新 Manifest 元数据版本（V3 或相应版本）并补 `DEL-164` 行及阶段门禁结果。

---

## 核对通过项汇总（现状源码对照）

1. **审批行为**：`ai.go:1195-1280`（unknown tool `:1196-1199`、默认 chat grant `:1200-1205`、`authorizeTool` `:1206-1211`、scope `:1212-1218`、allowed 短路 `:1219-1227`、create→request `:1231-1239`、`time.After`/`aiToolRunCtx.Done`/remove/slog `:1250-1261`、resolved/remembered `:1263-1267`、decline/timeout 文案 `:1269-1277`、execChatTool `:1280`）与 V3 `§4.2:147-158`、`§5.1:255-260,270-279` 一致；`aiapproval.go:77-176` 的 scope/create/resolve/allowed/remove 语义未要求改动；`aiapproval_test.go:351-383`、`ai_runs_test.go:83-123` 的回归断言被 T2/T4 覆盖。
2. **静态工具管线**：`pipeline.go:108-150` 的 `unknown tool %q`→grant→`authorizeTool`→`validateFileStepPath`→`pipe-<uuid>`→`withToolContext`/`jobAllowWrite` 两分支→`execAITool`→map error 转 error，与 V3 `§5.1:261-265` 一致；`aijob_agent.go:287-301` 的白名单/预解析/错误包装与 V3 `§5.1:261,268` 一致。
3. **Runtime 循环**：`aijob_agent.go:151-273`（tools/ grant/ stepDef/ runCtx `:154-177`、初始日志 `:188-189`、`logf` 闭包 `:191-195`、循环/forceAnswer/tool budget/payload `:196-223`、`aiChatRound` `:225`、usage/reasoning `:236-240`、空正文错误 `:248-255`、assistant/tool 消息与 `execAgentTool` `:258-267`）与 V3 `§4.3:223-228`、`§5.2:284-298` 一致；`pipeline.go:213-221` 的 `SetReasoning` 保留；`pet_reactor.go:299,311`、`mail_advice.go:121,120-127` 调用点不改/经 Runtime 与 Kind 映射一致。
4. **事件/日志**：`emitRunEvent` 的 `run==nil` SSE-only 分支（`ai.go:94-100`）与 `emitApprovalShadow` 的 nil guard（`execution_shadow.go:208-215`）支持 V3 `§4.2:154-156`/`§5.1:271,278` 的成对事件契约；`RunContext.Logf(stepID, format, args...)`（`pipeline.go:344`）与 `§4.3:225` 闭包一致。
5. **范围与测试**：`§6:309-318` 新增 `internal/agent/{tool,approval,runtime}.go` 与 server 四文件、修改 `ai.go/aijob_agent.go/pipeline.go/server.go`、零改 `aichat.go/pet_reactor.go/mail_advice.go/app.go/tool_registry.go/aiapproval.go`，无迁移/路由/前端/依赖/旧表；`§7:324-331` T1~T8 覆盖管线、审批、静态路径、adapter、Runtime、可替换性、范围与全量/`-race`/build/vet/烟测；`§8:335-340` 验收与 S5-2 边界（`§9:342-347`）清晰。

---

## 结论与是否可进入实施

- **整体结论**：**CONDITIONAL PASS（0 项 BLOCKING；B-02/B-03/B-04 已关闭；B-01 保持关闭；N-01~N-07 为 NON-BLOCKING）**。
  - `B-02`：`§4.2:134-158` 与 `§5.1:270-280` 的审批适配器已统一，`FromSessionAllow` 字段已入结构体，allowed/create/request/runCtx/ctx Done/timeout/remembered 与 `ai.go:1195-1280` 一致。
  - `B-03`：`§5.1:243-253` 定义 per-call `toolRunState` 与 `Run` error 处理，interactive/static 顺序及 `execAgentTool` 外层预校验/错误包装与 `pipeline.go:108-150`、`aijob_agent.go:287-301` 一致。
  - `B-04`：`§4.3:223-230` 与 `§5.2:284-299` 的 Runtime 契约/实现、partial reasoning、Logf、grant/runCtx/stepDef、Kind、extras、executor 均已对齐；无旧 `Options["toolCtx"]`/直接 `rctx.Logf` 残留。
- **是否可进入实施**：**可以进入实施授权流程（前提是用户/治理方给出实施授权）**。建议实施前或实施中同步清理 N-01~N-05 的文档残留（尤其 `§1.1`/`§2`/`§10` 旧 pre/observer 措辞、`§4.2` vs `§5.1` 适配器字段/命名、timer drain、`rctx==nil` 括号说明、`toolPayload` 字段），并由 Maintainer 更新 Manifest（N-07）；这些均为 NON-BLOCKING，不要求再次设计复审。**本审查结论不代表用户批准、验收或提交/实施授权**。
- **声明**：本次仅静态审查与只读命令（`git status --short`、`git rev-parse --short HEAD`、`ls`、`sed`、`grep`），未运行测试/构建（设计未实施），未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件 `DESIGN_REVIEW_AGENT_RUNTIME_ROUND3.md`。`MANIFEST.md` 中 `DEL-164` 尚未登记及 `:19 Manifest Version：V1` 由 Maintainer 后续按治理流程更新（本次未修改）。
