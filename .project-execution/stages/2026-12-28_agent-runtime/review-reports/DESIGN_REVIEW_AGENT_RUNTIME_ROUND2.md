# Agent Runtime 与工具执行管线（P1-S5）详细设计 V2 独立复审报告（第 2 轮）

## 首屏摘要（面向人）

- **一句话结论**：V2 已关闭第 1 轮 `B-01`（`ToolStage.Handle` 现携带 `outcome`，短路/错误/空管线/并发语义补齐）与 `B-03` 的 static 顺序问题（`§5.1:259-263` 改为 `lookup→guard→filepath→execute`，与 `pipeline.go:108-150` 一致）；但**仍有 3 项未完全关闭的 BLOCKING 残留**：`§5.1:268-275` 仍保留 V1 的旧审批适配器/observer 描述，与新增的正确契约 `§4.2:146-157` 相互矛盾（事件会在 allowed/create 前发出、scope 归属相反），且 `ApprovalOutcome` 结构体代码块未包含新增的 `FromSessionAllow` 字段；`§5.1:255` 让 interactive guard 在 `outcome` 上写 `needApproval=false`，但 `ToolOutcome` 只有 `Result/Err`，且 static 的 `grant/hasGrant`/interactive 的 `tool/needApproval` 如何跨 stage 传递未定义，`§5.1:266` 还忽略 `ToolPipeline.Run` 返回的管线错误；`§5.2:284,290,293` 仍保留 V1 的旧 Runtime 实现描述，与 `§4.3:223-228` 新契约冲突（`Options["toolCtx"]` vs `agentRunExtrasKey`、`Logf` 直接绑定 `rctx.Logf` vs stepID 闭包、grant/runCtx 归属摇摆、Kind 无映射）。**整体结论 FAIL**，当前不可进入实施，需清理/统一设计后复审。
- **当前状态**：`DEL-163` 第 2 轮独立设计复审完成（仅静态只读核对；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；`DEL-161` V2 待修订，未改代码。
- **用户需要做什么**：要求设计者修订 V3（或修订版）：删除/统一 `§5.1:268-275` 旧审批适配器段与 `toolPipelineDeps.onApprovalReq/onApprovalRes` 残留，把 `FromSessionAllow` 加入 `ApprovalOutcome` 结构并明确唯一事件归属；定义 `ToolOutcome`/stage 状态传递（至少 `needApproval`、`grant/hasGrant`、tool lookup）及 `Run` 返回 error 的处理；把 `§5.2:284-294` 更新为与 `§4.3:223-228` 一致（Logf 闭包、extras/Options、grant/runCtx、Kind 映射），补齐测试后重新提交复审。
- **关键要点**：
  1. **B-01 已关闭**：`§4.1:94-113` `ToolStage.Handle(..., outcome *ToolOutcome, next ...)`，`Run` 支持 nil outcome 内部创建、短路写 `Result/Err` 返回 nil、非 nil error 停止并原样返回、`next` 仅一次、空 stages 直接 nil、stages 固定/无状态可并发；`T1` 可验证 outcome 写入/短路/错误透传/空管线/并发。`§5.1:252-266` 管线按模式构造；但仍需修 B-03 的 stage 状态传递与 Run error 处理。
  2. **B-02 未完全关闭（BLOCKING 残留）**：新增 `§4.2:146-157` 正确规定 adapter 每次调用绑定 iris/run/w 并发事件：allowed 不创建 pending、只发 resolved `remembered:true`；否则 `hub.create` 后才发 `approval_request`；`runCtx=aiToolRunCtx(irisCtx)`；ctx Done 对外事件 `"declined"`、错误 `"运行已结束，写操作已跳过"`、remove/log；timer 清理。但同一文档 `§5.1:268-275` 仍完整保留 V1 旧实现：`aiApprovalAdapter` 仅绑定 `*Server`/hub/timeout/scope，`RequestApproval` 无事件回调/`FromSessionAllow`，`§5.1:274` 明写“事件由管线 observer 在调用 `RequestApproval` 前后发出”和“被拒绝/超时/运行结束同样发 approval_resolved”，直接回到 allowed 也发 request、request 早于 `hub.create`、scope 由 adapter 计算与 `§4.2:153` 由 `runToolWithApproval` 计算相反的旧方案；`§5.1:248-249` 的 `onApprovalReq/onApprovalRes` 与 §4.2 adapter 回调职责也重复。另 `§4.2:146` 说“增加 `FromSessionAllow bool`”，但 `§4.2:134-139` 的 `ApprovalOutcome` 代码块没有该字段。
  3. **B-03 部分关闭（BLOCKING 残留）**：`§5.1:259-263` static `lookup → guard → filepath → execute` 与 `pipeline.go:108-150` 的 `tool==nil → grant → authorizeTool → validateFileStepPath → withToolContext/jobAllowWrite → execAITool → map error` 顺序/文案已对齐，`execAgentTool` 外层 pre 保留且不重复；但 `§5.1:255` interactive guard 写“`outcome` 标记 `needApproval=false` / 标记继续”，而 `§4.1:89-92` `ToolOutcome` 只有 `Result`/`Err`，没有该字段；`§5.1:261` guard 的局部 `grant,hasGrant` 与 `§5.1:263` execute 使用之间、interactive 的 `tool/needApproval` 在 lookup/guard/approval/execute 之间的传递没有定义（除非依赖未说明的 server stage 闭包捕获）；`§5.1:266` `execPipelineTool` 返回 `(outcome.Result, outcome.Err)`，未处理 `ToolPipeline.Run` 返回的非 nil 管线错误（`§4.1:110` 定义错误停止并返回，若忽略会导致结果/错误丢失）。`§1.1:36`/`§2:56` 仍写旧 pre 包含文件路径校验，与 `§4.1:112`/`§5.1:259` 新顺序不一致（文档残留）。
  4. **B-04 未完全关闭（BLOCKING 残留）**：新增 `§4.3:223-228` 已明确错误路径 partial `RunResult`（Content 空、Reasoning/Usage/Rounds/ToolCallsUsed 保留）、`Logf` 闭包绑定 `rctx.Logf(stepID,format,args...)`、`aiChatAgentWith` 构造 tools/effectiveGrant/stepDef/`runCtx=withToolGrant`、`Options[agentRunExtrasKey]` 的 `agentRunExtras{tools,toolPayload}`、Kind 映射（`mail_advice`/`pet_mind→pet_reactor`/其余 `pipeline_llm`）、executor 包装；但 `§5.2:284,290,293` 仍保留 V1 旧文本：`s.aiChatRound(runCtx,...)` 说 `req.Options["toolCtx"]` 承载 runCtx、`Logf` “绑定 `rctx.Logf` 或 no-op”（与 `pipeline.go:344` 的 `Logf(stepID,format,...)` 不可直接绑定且与 §4.3 的闭包矛盾）、`Options` 携带 `opt/allowedNames/stepDef/rctx/runCtx`（与 `agentRunExtrasKey` 冲突）、grant/runCtx “或移入 adapter 前”、Kind 无映射表。实现者读到 `§5.2` 会采用旧错误契约，T5 的 fake Runtime/Logf/Options 断言也无法一致。
- **未决问题 / 风险**：`ApprovalOutcome.FromSessionAllow` 字段遗漏；`toolPipelineDeps` 的 `onApprovalReq/onApprovalRes` 与 adapter 回调双轨；`needApproval`/grant 状态跨 stage 传递；`execPipelineTool` 忽略 `Run` 返回 error；`§5.2` 与 `§4.3` 重复冲突；N-01~N-06 其余项（范围/测试/边界）仍属非阻断。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-163` |
| Stage | `2026-12-28_agent-runtime` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-28 |
| 文档类型 | `DESIGN_REVIEW`（第 2 轮） |
| 审查对象 | `DEL-161` Agent Runtime 与工具执行管线（P1-S5）详细设计 V2 |
| 前序审查 | `DEL-162` 第 1 轮（V1，FAIL：B-01~B-04 + N-01~N-06） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer，未参与 P1-S5 设计、实施或决策；仅依据只读设计/治理文档、上游目标架构、现状源码与只读命令独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或提交/实施授权。 |
| 本轮结论 | **FAIL**（3 项未完全关闭的 BLOCKING 残留：B-02、B-03、B-04；B-01 已关闭；N-01~N-06 为 NON-BLOCKING） |

---

## 审查对象与版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-28_agent-runtime/MANIFEST.md` | V2（`DEL-161` V2 SUBMITTED；`DEL-162` VERIFIED；`DEL-163` NOT_CREATED；注：元数据行仍写 `Manifest Version：V1`，见 N-05） |
| 详细设计（受审） | `/data/workspace/workbench/.project-execution/stages/2026-12-28_agent-runtime/design/DESIGN_AGENT_RUNTIME.md` | `DEL-161` V2 / SUBMITTED |
| 第 1 轮审查 | `/data/workspace/workbench/.project-execution/stages/2026-12-28_agent-runtime/review-reports/DESIGN_REVIEW_AGENT_RUNTIME.md` | `DEL-162` V1 / VERIFIED |
| 决策记录 | `.../decisions/DECISION_RECORD_AGENT_RUNTIME_DESIGN_SCOPE.md` | `DEL-160` / `DEC-20261228-005` |
| 上游目标架构 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_dsh-architecture-design/design/DESIGN_WORKBENCH_TARGET_ARCHITECTURE.md` | `DEL-102` Part 4.5/4.6/6.4/6.5、Roadmap P1 |
| 源码基线 | git `HEAD` = `d0efab1`；工作区仅既有 `.project-execution` 治理改动/本阶段未跟踪目录 | 只读 |
| 重点核对源码 | `internal/server/{ai.go,aichat.go,aijob_agent.go,aiapproval.go,pipeline.go,tool_registry.go,aitools.go,pet_reactor.go,mail_advice.go,execution_shadow.go}`、`internal/pipeline/pipeline.go`、测试 `internal/server/{aiapproval_test.go,ai_runs_test.go,aijob_agent_test.go,aitools_email_test.go}` | 只读 |

---

## 方法与限制

1. **静态对照**：逐项复核 V2 对第 1 轮 B-01~B-04、N-01~N-06 的修订，重点比对 `§4.1~4.3` 新契约、`§5.1/5.2` Server 实现段与现状源码（`runToolWithApproval`、`execPipelineTool`、`execAgentTool`、`aiChatAgentWith`、`aiApprovalHub`、`RunContext.Logf/SetReasoning`、既有测试断言）。
2. **只读命令**：仅使用 `git status --short`、`git rev-parse --short HEAD`、`ls`、`grep`、`sed`/`head`；未运行测试/构建（设计未实施），未修改任何文件。
3. **限制**：设计尚未实施；结论针对 V2 设计文本的正确性、可实现性、行为/权限等价与测试可验证性；未验证未来实现运行时行为。

---

## B-01~B-04 与前序项关闭核对

### B-01 — ToolStage/Pipeline 携带 ToolOutcome、短路/空管线/并发语义：**已关闭**

| 检查点 | 结论 | 证据/说明 |
|---|---|---|
| `ToolStage.Handle` 是否携带 `outcome` | **已满足** | V2 `§4.1:94-97` `Handle(ctx, req, outcome *ToolOutcome, next func(context.Context) error) error`；`:89-92` `ToolOutcome{Result any; Err error}`。 |
| 短路/错误/空管线/next/并发语义 | **已满足** | V2 `§4.1:107-113`：`Run` nil outcome 内部创建/结束后丢弃；正常调用 `next`；短路不调用 `next`、写 `Result/Err` 后返回 nil；stage 返回 nonnil error 立即停止并原样返回；`next` 仅一次；空 stages 返回 nil（outcome 不变）；stages 固定/无可变状态可并发，server 每次调用构造。 |
| T1 可验证性 | **已满足** | T1 `§7:319` 覆盖阶段顺序、短路不调 next、错误透传、outcome 写入、并发 `-race`、空/单阶段；按新签名可直接实现。 |
| Run 返回 error 的调用方处理 | **NON-BLOCKING 残留（并入 B-03）** | `§4.1:110` 定义 stage error 返回；但 `§5.1:266` 的 `execPipelineTool` 只返回 `(outcome.Result, outcome.Err)`，未处理 `Run` 的非 nil error；需在 B-03 修复。 |

**B-01 结论**：关闭。

### B-02 — 审批适配器事件/session 放行/ctx/outcome 映射：**未完全关闭（BLOCKING 残留）**

| 检查点 | 结论 | 证据/说明 |
|---|---|---|
| 允许会话不创建 pending、只发 resolved remembered | **新 §4.2 已满足，但 §5.1 仍相反** | 新 `§4.2:153-155`：allowed 为真不发 `approval_request`，只回调 resolved `{id,outcome:"approved",remembered:true}`；用 `FromSessionAllow=true` 标记。`§5.1:268-275` 仍完整保留旧 `aiApprovalAdapter` 段：`§5.1:274` 写“事件由管线 observer 在调用 `RequestApproval` 前后发出”；若按 §5.1 实现，allowed 也发 request，且 request 早于 `RequestApproval` 内的 `hub.create`。 |
| `hub.create` 后才发 `approval_request` | **新 §4.2 已满足，但 §5.1 未同步** | `§4.2:155`：`hub.create` → 回调 request → select；`§5.1:274` 旧文本仍把事件交给 observer 在 `RequestApproval` 前后发；`§5.1:248-249` `toolPipelineDeps.onApprovalReq/onApprovalRes` 也未删除，和 adapter 内部回调双轨。 |
| 运行 ctx 使用 `aiToolRunCtx`、请求取消仍等待 | **新 §4.2 已满足，但 §5.1 未写明** | `§4.2:155` 明确 `runCtx` 由调用方传 `aiToolRunCtx(irisCtx)`、非请求 Connect ctx；`§5.1:256` 也写 `RequestApproval(aiToolRunCtx(ctx), req)`；但 `§5.1:269-273` 旧 adapter 段无 `runCtx` 来源/绑定；需以 §4.2 为准并删除旧段。既有 `TestRunToolWithApproval_RequestCancelKeepsWaiting`（`ai_runs_test.go:83-123`）必须保留。 |
| ctx Done 事件映射 `"declined"`/错误/`slog.Info`/remove | **新 §4.2 已满足** | `§4.2:150`：内部 `Outcome="run_ended"`、错误 `"运行已结束，写操作已跳过"`、对外事件 `outcome` 固定 `"declined"`；`§4.2:155` ctx Done remove、`slog.Info("ai approval aborted", "tool", name, "reason", "run ended")`；与现 `ai.go:1253-1261` 一致。但 `§5.1:269-274` 旧段未体现这些映射。 |
| `FromSessionAllow` 字段 | **结构体缺字段** | `§4.2:146` 称“`ApprovalOutcome` 增加 `FromSessionAllow bool`”，但 `§4.2:134-139` 代码块只有 `Decision/Outcome/Remembered/Error`，无 `FromSessionAllow`；需加入结构体。 |
| `SessionKey/Rememberable` 来源 | **新 §4.2 已满足，但旧 §5.1 相反** | `§4.2:153` 明确 `runToolWithApproval` 从 `run.sessionID` 计算 scope 填入 `ApprovalRequest.SessionKey/Rememberable`；`§5.1:269` 旧段却写“scope 由 `aiApprovalScope(userID, sessionID)` 计算”在 adapter 内，未说明 sessionID 来源。 |
| timer 清理/超时文案 | **新 §4.2 已满足** | `§4.2:155` `time.NewTimer(timeout)` 停止并 drain；timeout remove、`Outcome "timeout"`、错误文案与 `ai.go:1250-1277` 一致；adapter timeout 可注入。 |
| 事件 observer 归属与 shadow | **新 §4.2 已满足，旧 §5.1 冲突** | `§4.2:153-155` adapter 持 `onRequest/onResolved` 并内部调 `emitRunEvent`+`emitApprovalShadow`；`§5.1:248-249,268-274` 仍保留旧 observer/dep 双轨；需删除旧约定并明确唯一归属。 |

**B-02 结论**：新 §4.2 契约本身已覆盖第 1 轮问题，但 `§5.1:268-275`/`§5.1:248-249` 未同步删除，文档存在互斥的两套审批实现规范，且 `ApprovalOutcome.FromSessionAllow` 未落到结构体；**未完全关闭（BLOCKING 残留）**。

### B-03 — static 顺序/lookup→guard→filepath→execute、外层预校验、jobAllowWrite 与错误包装：**部分关闭（BLOCKING 残留）**

| 检查点 | 结论 | 证据/说明 |
|---|---|---|
| static 顺序与 `pipeline.go:108-150` 一致 | **已满足** | V2 `§4.1:112`/`§5.1:259-263`：lookup（nil→`unknown tool %q`）→ guard（`toolGrantFromContext`/`splitAllowWrite`、`authorizeTool` 非 Allow→reason/default）→ filepath（仅 `pipelineFileTools`、在 guard 后）→ execute（`pipe-<uuid>`、`withToolContext` 注入 `jobAllowWrite=hasGrant?grantAllowList(grant):def.AllowWrite`、`execAITool`、map error→`outcome.Err`）。与现 `pipeline.go:108-150` 顺序/文案一致；T3 `:321` 增加未授权+非法 path 优先级用例。 |
| `execAgentTool` 外层预校验与 pipeline 分工 | **已满足** | `§5.1:259` 明确 `execAgentTool` 外层 whitelist/`invalid tool arguments:` 保持在 `execPipelineTool` 之前且不重复进入管线；`§5.1:266` 保持 `execAgentTool` 的 `map{"error": err.Error()}` 包装。 |
| interactive 的 `needApproval`/tool 状态与 static `grant/hasGrant` 跨 stage 传递 | **未满足** | `§5.1:255` interactive guard 写“Allow → 写 `outcome` 标记 `needApproval=false` 继续；NeedApproval → 标记继续”，但 `§4.1:89-92` `ToolOutcome` 只有 `Result`/`Err`，无 `needApproval` 字段；`§5.1:254` lookup 得到的 `tool` 与 `§5.1:261` static guard 的 `grant/hasGrant` 在后续 filepath/approval/execute stage 的传递未定义（只能依赖未说明的 per-call closure 捕获状态，且与 “stage 实例无状态/并发”要求冲突）。 |
| `Run` 返回 error 的处理 | **未满足** | `§4.1:110` stage 返回非 nil error 时 `Run` 立即停止并原样返回；`§5.1:266` `execPipelineTool` 仅 `(outcome.Result, outcome.Err)`，未接收/传播 `ToolPipeline.Run` 的返回 error；stage 若返回非 nil error 会被静默丢弃。`§5.1:265` `runToolWithApproval` 同样只提 `outcome.Result`，需明确 `runErr` 处理（通常应转为 map error/保留原错误）。 |
| `§1.1:36`/`§2:56` 旧 pre 描述 | **NON-BLOCKING 文档残留** | 仍写 `pre` 包含文件路径校验，与 `§4.1:112`/`§5.1:259` 的 static `lookup→guard→filepath→execute` 不一致；应以 §4.1/§5.1 为准更新摘要/现状表。 |

**B-03 结论**：static 顺序/外层预校验已关闭，但 interactive outcome 标记字段缺失、stage 间状态传递与 `Run` error 传播未闭合；**部分关闭（BLOCKING 残留）**。

### B-04 — Runtime error partial reasoning、Logf、grant/runCtx/stepDef、Kind、Tools extras、executor 错误包装：**未完全关闭（BLOCKING 残留）**

| 检查点 | 结论 | 证据/说明 |
|---|---|---|
| 错误路径 partial reasoning / Content 空 | **新 §4.3 已满足，§5.2 未同步** | `§4.3:223` 明确错误路径仍返回累计 `Reasoning/Usage/Rounds/ToolCallsUsed`、`Content` 必须为空；与现 `aijob_agent.go:241-255` 及 `pipeline.go:213-221` `SetReasoning` 一致。但 `§5.2:284-293` 未写此错误语义，仍为“成功终止”旧描述。 |
| Logf 绑定 `rctx.Logf(stepID,format...)` | **新 §4.3 已满足，§5.2 仍矛盾** | `§4.3:224` 明确 `Logf` 闭包 `if rctx != nil { rctx.Logf(stepID, format, args...) }`，列出初始/轮次/工具/最终/失败日志；但 `§5.2:290` 仍写“`Logf` 绑定 `rctx.Logf` 或 no-op”；实际 `RunContext.Logf` 签名 `Logf(stepID, format, args...)`（`pipeline.go:344`），直接绑定不可编译/丢 stepID。 |
| grant/runCtx/stepDef 归属、Tools extras | **新 §4.3 已满足，§5.2 仍矛盾** | `§4.3:225` 明确 `aiChatAgentWith` 在 Run 前构造 `tools`/`effectiveGrant`/`stepDef`/`runCtx=withToolGrant`，`Options[agentRunExtrasKey]` 放 `agentRunExtras{tools,toolPayload}`，`Run(runCtx, req, executor,nil)` 与 executor 捕获同一 runCtx/opt/stepDef/rctx；但 `§5.2:284` 仍写 `req.Options["toolCtx"]` 承载 runCtx，`:290` 写 `Options` 携带 `opt/allowedNames/stepDef/rctx/runCtx`，`:293` 仍写 grant/runCtx“或移入 adapter 前”；三处与 §4.3 的 `agentRunExtrasKey`/唯一归属冲突。 |
| Kind 映射 | **新 §4.3 已满足，§5.2 旧文无映射** | `§4.3:226` 明确 `mail_advice`→`"mail_advice"`、`pet_mind`→`"pet_reactor"`、其余→`"pipeline_llm"`；`§5.2:290` 仍只写“Kind 由 opt.StepID/调用分类”，无映射表。 |
| Tools descriptor→`aiToolsPayload`/scheduledAgentTools `update_state` | **新 §4.3 已满足** | `§4.3:225` `Options[agentRunExtrasKey]` 携带 `tools []aiTool`/`toolPayload`，`ToolDescriptor`（Name/Desc/Params）供观测/fake；`§5.2:291` executor 闭包调用 `s.execAgentTool`；`scheduledAgentTools` 的 `JobID>0` 追加 `update_state`（`aijob_agent.go:276-282`）需在 Runtime/fake 测试保持；新 §4.3 明确。
| executor 返回/错误包装 | **已满足** | `§4.3:227` 明确 `ToolExecutor.ExecuteTool` 返回 any，static `execPipelineTool` 将 `outcome.Err` 转 Go error，`execAgentTool` 再转 `map{"error": err.Error()}`，与现 `pipeline.go:145-149`、`aijob_agent.go:296-300` 一致。 |
| §5.2 旧文本冲突 | **BLOCKING 残留** | `§5.2:284,290,293` 仍保留 V1 旧契约（`Options["toolCtx"]`、直接绑定 `rctx.Logf`、grant/runCtx 归属摇摆、Kind 无映射），与 `§4.3:223-228` 直接矛盾；实现/T5 fake 测试无法同时满足，必须删除或重写 §5.2。 |

**B-04 结论**：`§4.3` 新契约本身已覆盖第 1 轮 B-04，但 `§5.2:284,290,293` 旧实现段未同步，文档存在互斥规范；**未完全关闭（BLOCKING 残留）**。

---

## 复核 N-01~N-06 / 新发现问题

### N-01 — 管线空阶段/短路/并发细节（部分已补，仍有可补充项，NON-BLOCKING）

- V2 `§4.1:107-113` 已明确 `next` 仅一次、空 stages、outcome nil、stage 无状态/每调用构造管线；但未规定 `outcome==nil` 时 stage 写结果是否允许、`stage` 重复 `next` 是否由 `Run` 运行时检测/忽略、`Run` 对 `stages` 复制（`NewToolPipeline` 应复制切片）及并发 fake stage 状态归属；T1 应覆盖 nil outcome、重复 `next`、并发 `-race`。建议补，不阻断。

### N-02 — 审批适配器细节（新 §4.2 已补，旧 §5.1 冲突见 B-02）

- `§4.2:155` timer `time.NewTimer` 停止+drain、`slog.Info`、remove、`FromSessionAllow` 事件映射均明确；`§4.2:146` 字段遗漏见 B-02。`onRequest/onResolved` 回调在 adapter 内调用 `emitRunEvent`/`emitApprovalShadow`，需确保 `run==nil`（合成 ctx）时 `emitRunEvent` 仅 SSE、shadow no-op（`ai.go:94-100`、`execution_shadow.go:208-215`）；T4 应断言。

### N-03 — 文件边界/范围表述（NON-BLOCKING）

- V2 `§6:309-313` 修改清单清晰，新增 zero-change 列表 `aichat.go`/`pet_reactor.go`/`mail_advice.go`/`app.go`/`tool_registry.go`/`aiapproval.go`，与现状调用方一致；无 `internal/capability`/events/workspace/pipeline/db/config/go.mod/迁移变更，S5-2 留 chat 流式主循环/LLM 主 SSE/`ai_sessions` 双轨/web。注：`§5.2:284` 仍提及 `runCtx`/`Options["toolCtx"]` 与 §4.3 冲突（见 B-04）；`MANIFEST.md` 顶部 `Manifest Version：V1` 未更新，`DEL-163` 尚未登记。

### N-04 — 测试 T1~T8 补强（NON-BLOCKING）

- T1 需覆盖 `outcome` 写入/短路/错误/空管线/`next` 重入/并发 nil outcome；T2 需覆盖 `TestAIWriteToolApprovalSessionAllow`、`TestRunToolWithApproval_RequestCancelKeepsWaiting`、allowed 无 request、create→request→resolved、run ctx done `declined` 事件/slog/remove、timeout/timer；T3 需覆盖未授权+非法 path 顺序、unknown tool、whitelist/JSON、`hasGrant`/`def.AllowWrite` 两分支 `jobAllowWrite`、map error→Go error；T4 adapter 全分支/归属/一次性/session allow/rememberable/timer 无泄漏；T5 fake Runtime 断言 Kind/StepID/Tools/Logf/Options extras/Thinking/MaxRounds、错误 partial reasoning/Content 空、全日志、grant/runCtx、pet/mail identity/update_state/forceAnswer；T6 fake Approver/ToolExecutor/Runtime、`&Server{}`/nil-safe；T8 全量/`-race`/build/vet/烟测。T3/T5 设计已列多数，仍需把 B-02/B-03/B-04 修正后的断言落实到测试。

### N-05 — Manifest/文档一致性（NON-BLOCKING）

- `MANIFEST.md` 首屏称 V2，但 `:19 Manifest Version：V1` 未更新；`DEL-162` VERIFIED 后 `DEL-163` 仍是 NOT_CREATED（治理维护）；`§5.2` 旧段与 `§4.3` 新段重复冲突（B-04），`§5.1` 旧 adapter 段与 `§4.2` 冲突（B-02），`§1.1/§2` 旧 pre 描述（B-03）；修订 V3 时请清除所有 V1 残留段落，避免实现者按旧段编码。

### N-06 — 范围/上游 P1 边界（NON-BLOCKING）

- 上游 `DEL-102` P1 Roadmap（`:475-489`）要求能力首批 + `internal/runtime`/`internal/agent`、所有 AI 入口经 AgentRuntime/capability；S5-1 仅统一工具管线与非流式 `aiChatAgentWith` Runtime，chat 主 SSE、`streamAIChatRefine`/LLM 主 SSE、`ai_sessions` 双轨校验、web 消费者留 S5-2（V2 `§1.2:41-43`、`§8:335`），设计边界声明诚实；验收文档应继续明确 S5-1 是 P1 子集，不声称全部入口迁移完成。`§4.3:206-228` `EventSink` S5-1 传 nil、`StreamingRuntime` 预留与 S5-2 一致。

---

## 核对通过项汇总

1. **B-01**：`§4.1:94-113` `ToolStage.Handle` 携带 `outcome`、短路/错误/空 stages/next/并发语义明确；T1 可验证。
2. **B-02 新契约**：`§4.2:146-157` allowed 无 request、create 后 request、resolved remembered、`runCtx=aiToolRunCtx`、ctx Done 事件 `"declined"`/错误文案/slog/remove、`FromSessionAllow`、`SessionKey/Rememberable` 由 `runToolWithApproval` 计算、`time.NewTimer` 清理、adapter 回调事件归属均正确（旧 `§5.1` 需删）。
3. **B-03 static 顺序**：`§4.1:112`/`§5.1:259-263` `lookup→guard→filepath→execute` 与 `pipeline.go:108-150`、`aijob_agent.go:287-301` 一致；`execAgentTool` 外层预校验保留；未授权+非法 path 先授权；`jobAllowWrite` 两分支、execAITool map error→Go error 保持（interactive needApproval/状态/Run 错误见 B-03 残留）。
4. **B-04 新契约**：`§4.3:223-228` 错误 partial reasoning/Content 空、Logf 闭包、tools/grant/stepDef/runCtx 归属、`Options[agentRunExtrasKey]`、Kind 映射、executor 错误包装均正确（旧 `§5.2` 需删/改）。
5. **其余**：`§4.1:113` 包零内部依赖；`§5.3:296-302` 授权/审批/执行/上下文不变量方向正确；`§6:304-313` 文件边界与 S5-2 范围声明完整；`§7:315-326` T1~T8 覆盖项基本齐全；无新迁移/路由/前端/依赖/旧表变更，E2E schema=33。

---

## 结论与是否可进入实施

- **整体结论**：**FAIL**（未完全关闭的 BLOCKING 残留：**B-02、B-03、B-04**；B-01 已关闭；N-01~N-06 为 NON-BLOCKING）。
  - **B-02**：`§4.2:146-157` 新审批契约已正确，但 `§5.1:268-275`/`§5.1:248-249` 仍保留 V1 旧 adapter/observer 规范（事件在 `RequestApproval` 前后、`hub.create` 前发 request、allowed 也发 request、adapter 计算 scope），且 `ApprovalOutcome` 代码块缺 `FromSessionAllow` 字段；同一设计存在互斥实现路径，不能直接实施。
  - **B-03**：static 顺序已对齐，但 `§5.1:255` 引用 `outcome` 的 `needApproval` 标记而 `ToolOutcome` 只有 `Result/Err`；interactive `tool/needApproval` 与 static `grant/hasGrant` 的跨 stage 传递未定义；`§5.1:266` 未处理 `ToolPipeline.Run` 返回的 error；`§1.1:36`/`§2:56` 旧 pre 描述未同步。
  - **B-04**：`§4.3:223-228` 新 Runtime 契约已正确，但 `§5.2:284,290,293` 仍旧（`Options["toolCtx"]`、直接绑定 `rctx.Logf`、grant/runCtx 摇摆、Kind 无映射），与 §4.3 冲突，T5 fake/Logf/Options 断言无法一致。
- **是否可进入实施**：**否（当前不可进入）**。建议设计者修订 V3：删除/统一 §5.1 旧审批段及 `toolPipelineDeps` 旧回调，补齐 `ApprovalOutcome.FromSessionAllow`；为 `ToolOutcome`/server per-call stage state 定义 `needApproval`/tool/grant 传递，并处理 `Run` 返回 error；将 `§5.2` 全部改为与 `§4.3:223-228` 一致（Logf 闭包、extras/Options、grant/runCtx、Kind 映射），同步 `§1.1`/`§2`/Manifest 文案，补齐 T1~T8 断言后重新提交第 3 轮独立设计复审。**本审查结论不代表用户批准、验收或提交/实施授权**。
- **声明**：本次仅静态审查与只读命令（`git status`/`git rev-parse`/`ls`/`grep`/`sed`/`head`），未运行测试/构建（设计未实施），未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件 `DESIGN_REVIEW_AGENT_RUNTIME_ROUND2.md`。`MANIFEST` V2 中 `DEL-163` 仍为 `NOT_CREATED`，由 Maintainer 后续按治理流程更新（本次未修改）。
