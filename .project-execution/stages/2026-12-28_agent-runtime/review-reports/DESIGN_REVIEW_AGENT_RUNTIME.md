# Agent Runtime 与工具执行管线（P1-S5）详细设计独立审查报告

## 首屏摘要（面向人）

- **一句话结论**：设计方向（`internal/agent` 零内部依赖契约 + server 内默认 Runtime/管线/审批适配 + S5-1 只迁非流式 Runtime、S5-2 留 chat 流式）与现状架构基本吻合，但存在 **4 项 BLOCKING 设计缺陷**：`ToolStage`/`ToolPipeline` 接口无法写入/读取 `ToolOutcome`，pre/guard/approval/post 阶段无法实现短路结果与 outcome（T1“outcome 写入”也不可测）；审批适配器/管线 observer 的事件时序与现有 `runToolWithApproval` 不符（会话已放行时现有只发 `approval_resolved`、不发 `approval_request`，设计却在 `RequestApproval` 前无条件发 request，且 request 早于 `hub.create`；运行 ctx Done 现有事件 outcome 为 `"declined"` 而设计 adapter 为 `"run_ended"`；未明确使用 `aiToolRunCtx` 会破坏请求断开仍等待审批的既有语义）；static 模式固定阶段顺序 `pre→guard` 将文件步路径校验放在 `authorizeTool` 之前，与既有 `execPipelineTool` 的 `unknown tool→authorize→validateFileStepPath` 顺序相反；`serverAgentRuntime` 迁移未定义错误路径的 partial reasoning、`Logf` 与 `rctx.Logf(stepID,...)` 的桥接、`RunRequest.Kind`/Options/grant/runCtx 归属等契约，可能改变 `aiChatAgentWith`/`execPipelineLLM` 行为。**整体结论 FAIL**，当前不可进入实施，须修订设计后复审。
- **当前状态**：`DEL-162` 第 1 轮独立设计审查完成（仅静态只读核对；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；`DEL-161` V1 待修订，未改代码。
- **用户需要做什么**：要求设计者修订 `DEL-161` 为 V2（或修订版）：为 `ToolStage`/管线补 outcome 传递与短路结果契约；重画审批适配器与 observer 时序、ctx/scope/事件字段；修正 static 阶段顺序（至少把文件路径校验放在 authorize 之后/与现逻辑一致）；明确 Runtime 的错误结果、Logf 绑定、Options/grant/runCtx 归属与 Kind 映射；补充 T1~T8 对应断言后重新提交独立复审。阻断项关闭前不要进入实施。
- **关键要点**：
  1. **B-01**：`§4.1:88-107` 定义 `ToolOutcome`/`ToolStage.Handle(ctx, req, next) error`/`ToolPipeline.Run(ctx, req, outcome)`；`outcome` 只在 `Run` 参数中，stage 接口无 `*ToolOutcome`；`§5.1:236-245` 却要求 guard/approval 短路并返回 `map{"error":...}`、execute 写 `outcome`、post 读失败计数/转换 `ToolOutcome.Err`。按当前接口 stage 无法写 outcome，short-circuit 只能返回 error，无法区分执行结果/业务拒绝/管线错误；T1“outcome 写入”不可实现。
  2. **B-02**：现有 `runToolWithApproval`（`ai.go:1195-1280`）在 session allowed 时（`:1219-1228`）不创建 pending、不发 `approval_request`，只发 `approval_resolved{outcome:"approved",remembered:true}` 后执行；设计 `§5.1:242,256` 规定 `onApprovalReq` 在 `approver.RequestApproval` 之前发出，而 `RequestApproval` 内部才做 `hub.allowed`/`create`，会导致已放行会话多发 request、且 request 事件可能早于 `hub.create`（审批回调竞争）。现有 `TestAIWriteToolApprovalSessionAllow`（`aiapproval_test.go:351-383`）明确断言第二会话无 `approval_request`。此外运行 ctx Done（`ai.go:1253-1261`）现有事件是 `{outcome:"declined"}` 并返回 `"运行已结束，写操作已跳过"`，设计 `§5.1:254` 将 adapter outcome 设为 `"run_ended"`，而 `§5.1:256` 又要求事件字段不变，映射未定义；等待必须绑定 `aiToolRunCtx(ctx)`（`ai_runs_test.go:83-123` 证明请求取消不能中断审批等待），设计只写“运行 ctx Done”未明确传哪个 ctx；adapter 如何取得 `run.sessionID`/`scope`（`ApprovalRequest.SessionKey` 来源）也不明确。
  3. **B-03**：现有 `execPipelineTool`（`pipeline.go:108-150`）顺序为 `tool==nil → unknown tool` → 取/构造 grant → `authorizeTool` → `pipelineFileTools[name]` 的 `validateFileStepPath` → 构造 `pipe-<uuid>` call → `withToolContext`（设置 `jobAllowWrite`）→ `execAITool` → 错误 map 转 Go error；设计 `§5.1:107` 固定阶段顺序 `pre→guard→approval→execute→post`，`§5.1:237,240` 把 static 的 `validateFileStepPath` 放入调用的 `pre` 闭包、`authorizeTool` 放在 `guard`，会先做文件路径校验再做授权，和现顺序相反（同时 unauthorized 写工具 + 非法 path 的错误文案会从 `write tool ... must be listed in allowWrite` 变成 `invalid file path ...`）；`tool==nil` 的 `unknown tool %q` 在 `execAgentTool`/`execPipelineTool` 的归属也需明确；`execAgentTool` 的 whitelist/`invalid tool arguments:` 与 `execPipelineTool` 的 pre/guard 如何组合未定，可能出现双重校验/顺序变化。
  4. **B-04**：`aiChatAgentWith`（`aijob_agent.go:151-273`）迁移到 `serverAgentRuntime` 的契约不完整：当前在 `aiChatRound` 失败/空正文时仍返回已有 `reasoning.String()`（`:241-255`），且 `execPipelineLLM` 在错误路径也 `rctx.SetReasoning(stepID, reasoning)`（`pipeline.go:213-221`）；设计 `§5.2:267-274` 只定义成功终态 `RunResult`，未要求错误时返回 partial `RunResult{Reasoning:...}`，`Run` 返回零值会让 `aiChatAgentWith` 返回空 reasoning，行为/步骤推理记录回归。`RunRequest.Logf` 类型为 `func(format string, args ...any)`（`:172`），设计 `:272` 说“绑定 `rctx.Logf` 或 no-op”，但 `RunContext.Logf` 实际签名是 `Logf(stepID, format string, args ...any)`（`pipeline.go:344`），直接绑定不可编译/会丢 stepID，需明确 closure。`RunRequest.Kind` 的三种取值（`:161`）与 `agentOptions`/`StepID` 的映射未定义；`Options["toolCtx"]`、`Grant`/`withToolGrant`/`runCtx` 应由 `aiChatAgentWith` 还是 Runtime 构造（`:266,271-275`）表述摇摆；`Tools` descriptors 转 `aiToolsPayload` 的 helper 也需明确。
- **未决问题 / 风险**：审批事件 `approval_request`/`approval_resolved` 与 execution shadow 的具体映射；`ApprovalOutcome.Outcome "run_ended"` 与现有事件 `"declined"` 的差异；`ToolPipeline` 空阶段/短路 outcome 语义；`Runtime` 失败时 partial usage/reasoning、日志与 `rctx.SetReasoning`；S5-1 只覆盖非流式 Runtime/工具管线，chat 主 SSE、LLM 主 SSE、`ai_sessions` 双轨校验与 web 仍留 S5-2，不能声称 P1 全量完成。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-162` |
| Stage | `2026-12-28_agent-runtime` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-28 |
| 文档类型 | `DESIGN_REVIEW` |
| 审查对象 | `DEL-161` Agent Runtime 与工具执行管线（P1-S5）详细设计 V1 |
| 前序决策 | `DEL-160` / `DEC-20261228-005`（设计启动决策；非设计批准） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer，未参与 P1-S5 设计、实施或决策；仅依据只读设计/治理文档、上游目标架构、现有源码与只读命令独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或提交/实施授权。 |
| 本轮结论 | **FAIL**（4 项 BLOCKING：B-01~B-04；N-01~N-06 为 NON-BLOCKING） |

---

## 审查对象与版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-28_agent-runtime/MANIFEST.md` | V1（`DEL-161` SUBMITTED；`DEL-162` 未登记） |
| 详细设计（受审） | `/data/workspace/workbench/.project-execution/stages/2026-12-28_agent-runtime/design/DESIGN_AGENT_RUNTIME.md` | `DEL-161` V1 / SUBMITTED |
| 决策记录 | `.../decisions/DECISION_RECORD_AGENT_RUNTIME_DESIGN_SCOPE.md` | `DEL-160` / `DEC-20261228-005` |
| 上游目标架构 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_dsh-architecture-design/design/DESIGN_WORKBENCH_TARGET_ARCHITECTURE.md` | `DEL-102` Part 4.5/4.6/6.4/6.5、Roadmap P1 |
| 冻结基线 | 各阶段 `baseline/`（S1~S4） | 已核对目录存在；设计未改源码 |
| 源码基线 | git `HEAD` = `d0efab1`；工作区仅既有 `.project-execution` 治理改动与本阶段未跟踪目录 | 只读 |
| 重点核对源码 | `internal/server/{aijob_agent.go,aichat.go,ai.go,aiapproval.go,pipeline.go,tool_registry.go,aitools.go,pet_reactor.go,mail_advice.go,execution_shadow.go,capability_*.go}`、`internal/pipeline/pipeline.go`、`internal/capability/*.go`、测试 `internal/server/{aiapproval_test.go,ai_runs_test.go,aijob_agent_test.go,pipeline_condition_test.go,pet_reactor_test.go,mail_advice_test.go,tool_registry_test.go}` | 只读 |

---

## 方法与限制

1. **静态对照**：逐节阅读 `DEL-161` V1，逐项比对 `DEL-102` Part 4.5/4.6/6.4/6.5/P1 与现有三条工具路径、`aiChatAgentWith`、`aiApprovalHub`、`runToolWithApproval`、`execPipelineTool`、`execAgentTool`、`execAITool`、`execChatTool`、`pipeline.RunContext` 的真实实现。
2. **只读命令**：仅使用 `git status --short`、`git rev-parse --short HEAD`、`ls`、`find`、`grep`、`sed`/`head`；未运行测试/构建（设计未实施），未修改任何文件。
3. **限制**：设计尚未实施；结论针对 V1 设计文本的正确性、可实现性、行为/权限等价与测试可验证性；未验证未来实现运行时行为。

---

## 发现清单

### BLOCKING

#### B-01 — `ToolStage`/`ToolPipeline` 没有传递 `ToolOutcome` 的能力，短路阶段无法写出结果/错误，post 无法读取 outcome

- **级别**：BLOCKING（契约不可实现/验收不可验证）
- **证据**：
  - 设计 `§4.1:88-91` 定义 `ToolOutcome{Result any; Err error}`；`:93-96` `ToolStage.Handle(ctx context.Context, req *ToolRequest, next func(context.Context) error) error`（无 outcome 参数）；`:98-107` `ToolPipeline.Run(ctx, req, outcome *ToolOutcome) error`；`:106` 说“`outcome` 由末端 execute stage 写入；stage 返回非 nil error 表示管线错误”。
  - 设计 `§5.1:235-245` 要求 `pre`/`guard`/`approval` 短路（guard deny/approval decline 返回 `map{"error":...}` 或 static Go error），`execute` 写结果，`post` 读取失败计数/将 `ToolOutcome.Err` 转为模式化错误；但 `ToolStage` 实现没有任何方式取得 `Run` 的 `outcome` 指针（`req` 只有 `Call/Meta`；`next` 只传 `context.Context`）；`post` 无法检查 execute 写入的 outcome；stage 短路时只能返回 error，不能写 `outcome.Result`。
  - T1 `§7:301` 明确要求测试“outcome 写入”“某阶段短路不调 next；错误透传”；按当前接口 fake stage 无法写 outcome（除非偷偷通过未定义的 `req.Meta` 约定），契约与测试目标不一致。
- **影响**：无法在不破坏契约的情况下实现统一管线；chat 的 guard/approval 业务拒绝需要返回 `map{"error":...}`（不是 pipeline error），static 的 `execPipelineTool` 需要把 execute 的 map error 转 Go error，`post` 无法区分/读取；T1 无法兑现；实现者可能被迫在 server 侧绕开 `internal/agent.ToolStage`，使“契约 + 可替换管线”目标失效。
- **建议**：将 `ToolStage` 签名改为显式携带 outcome（如 `Handle(ctx, req *ToolRequest, outcome *ToolOutcome, next func(context.Context) error) error`），或让 `next(ctx, *ToolOutcome) error`/`Run` 返回 outcome 并定义 stage 访问方式；明确短路阶段可设置 `outcome.Result`/`outcome.Err` 及 stage 返回 error 的优先级/覆盖规则；补 T1 fake stage 写入/短路/错误传播测试。

#### B-02 — 审批适配器/管线 observer 与现有 `runToolWithApproval` 的会话放行、ctx 取消和事件字段不一致

- **级别**：BLOCKING（权限/审批行为与 SSE/执行事件回归，直接违反既有测试）
- **证据**：
  1. **会话已放行分支**：现有 `runToolWithApproval`（`internal/server/ai.go:1219-1228`）在 `aiApprovals.allowed(scope, name)` 为真时**不创建 pending、不发送 `approval_request`**，只发送 `approval_resolved{id,outcome:"approved",remembered:true}`（+ shadow）后执行；现有 `TestAIWriteToolApprovalSessionAllow`（`aiapproval_test.go:351-383`）明确断言第二会话 `"must not ask for approval"`（无 `approval_request`）。设计 `§5.1:242` 写 `approver` 内先 `session 放行检查`，但顺序写成 `onApprovalReq → approver.RequestApproval → onApprovalRes`；`:256` 又要求事件由 observer 在调用 `RequestApproval` 前后发出。按此实现，所有需要审批的工具都会在 `RequestApproval` 前发 `approval_request`，已放行会话也会多发 request；并且 `hub.create` 在 `RequestApproval` 内（`:251-253`），`onApprovalReq` 在 `create` 之前发出，审批回调可能在 pending 登记前到达而 `resolve` 失败/事件先于 pending 持久化。
  2. **运行 ctx 取消/字段**：现有 `ai.go:1253-1261` 用 **`aiToolRunCtx(ctx).Done()`** 等待，ctx Done 时 remove pending、写 `slog.Info("ai approval aborted", "tool", ..., "reason","run ended")`，并发送 `approval_resolved{id,outcome:"declined"}`（注意是 `"declined"`，不是 `"run_ended"`），返回 `"运行已结束，写操作已跳过"`；现有 `TestRunToolWithApproval_RequestCancelKeepsWaiting`（`ai_runs_test.go:83-123`）明确验证请求连接取消不能中断审批等待。设计 `§5.1:254` 将 `ApprovalOutcome.Outcome` 设为 `"run_ended"`；`:256` 声称事件字段不变但未定义 `"run_ended"` 到 `"declined"` 的映射，也未明确 `Approver.RequestApproval(ctx)` 的 `ctx` 必须是 `aiToolRunCtx(ctx)` 而非 iris request ctx（若传请求 ctx，上述既有测试直接失败）。
  3. **session scope 来源**：现有 `runToolWithApproval` 在 `ai.go:1211-1217` 从 iris `aiRunStateKey` 取 `run.sessionID` 再计算 `scope := aiApprovalScope(userID, sessionID)`。设计 `§4.2:121-127` 的 `ApprovalRequest` 有 `SessionKey`（注释 `user|sessionID`），`:251` 却说 adapter 计算 `scope`；`Approver.RequestApproval(ctx context.Context, req)` 只收到 plain context，没有 iris Values，设计未说明谁把 `run.sessionID`/scope 填入 `ApprovalRequest` 并确保 `rememberable = scope != ""` 与 `allowed`/`create`/事件一致。
  4. **`onApprovalReq/Res` 签名/事件载体**：`toolPipelineDeps`（`§5.1:224-232`）回调只接收 `map[string]any`，未定义 `approval_request`/`approval_resolved`/shadow 的调用顺序与超时/decline/run ended 分支；现有 `runToolWithApproval` 在每个分支的 `emitRunEvent` 与 `emitApprovalShadow` 调用（`ai.go:1225-1226,1238-1239,1259-1260,1268-1269`）及 `tool_result` 外层事件都需保持。
  5. **未知工具/默认 grant**：现有未知工具在 `ai.go:1196-1199` 直接 `execAITool`；设计 `§5.1:236` 说未知工具由 execute 核心返回，但 guard `:239` 直接 `authorizeTool(tool,...)` 未定义 `tool==nil` 时跳过/报错；interactive 默认 chat grant 与 `execChatTool` 复合工具根 grant 需在阶段内保持（`:239,244` 声称但未写明 nil 分支）。
- **影响**：已放行会话多出 `approval_request` 事件（前端卡片/测试失败）；`approval_request` 早于 pending 创建导致审批竞争/丢失；请求取消会错误中断审批等待（`TestRunToolWithApproval_RequestCancelKeepsWaiting` 回归）；ctx Done 的 `approval_resolved.outcome` 从 `"declined"` 变 `"run_ended"`；session scope/rememberable 可能丢失，违反审批安全/归属语义。
- **建议**：把 `aiApprovalAdapter`/管线 observer 的职责重新划分：要么在 adapter 内先检查 `allowed` 并在 `create` 后才触发 request 事件/回调（例如 `ApprovalRequest` 增加 `PreApproved`/事件回调或 adapter 返回 `fromSessionAllow` 标志），确保 allowed 分支只发 resolved、`remembered:true`，普通分支严格 `create → emit approval_request → select → emit approval_resolved`；`Approver.RequestApproval` 明确接收 `aiToolRunCtx(ctx)`（或独立 runCtx 字段），保留 `slog.Info` 与 `remove`；定义 `ApprovalOutcome` 内部 `outcome` 与事件 `outcome` 的映射（run ended 事件仍 `"declined"`），明确 `ApprovalRequest.SessionKey`/`Rememberable` 由 `runToolWithApproval` 从 `run.sessionID` 填充；补 T2/T4 断言事件序列、字段、请求取消等待、allowed 会话无 request、ctx Done `declined` 事件。

#### B-03 — static 管线阶段 `pre→guard` 把 `validateFileStepPath` 放在 `authorizeTool` 之前，改变既有错误顺序/文案，且未知工具/pre 归属未闭合

- **级别**：BLOCKING（兼容/授权错误优先级）
- **证据**：
  - 现有 `execPipelineTool`（`internal/server/pipeline.go:108-150`）精确顺序：`aiToolByName(name)` 为 nil 返回 `unknown tool %q`（`:109-112`）→ 取/构造 grant（`:113-117`）→ `authorizeTool(*tool, grant)` 非 allow 返回 `reason`/默认 `write tool %q must be listed in allowWrite`（`:118-123`）→ 仅当 `pipelineFileTools[name]` 才 `validateFileStepPath(args)`（`:124-128`）→ 构造 `pipe-<uuid>` call、`withToolContext` 设置 `jobAllowWrite`（`:129-143`）→ `execAITool`（`:143`）→ result map error 转 Go error（`:145-149`）。
  - 设计 `§5.1:107` 固定阶段顺序 `pre → guard → approval → execute → post`；`:237` 写 static 的 `pipeline step 先 validateFileStepPath`；`:240` 写“白名单/文件路径校验在静态调用方 pre 闭包保持原顺序/文案”，但 `pre` 在 `guard` 之前执行，必然先于 `authorizeTool`。对同时不满足 `allowWrite` 且 path 非法的 `pipelineFileTools`（如 `write_file`）调用，现返回授权错误 `write tool "write_file" must be listed in allowWrite`，设计管线会先返回 `invalid file path ...`，违反“错误文案/授权顺序不变”。
  - 设计 `§5.1:236-237` 说 unknown tool 由 execute core 返回，但 `execPipelineTool` 现有 `unknown tool` 发生在工具查找之后、授权之前；`execAgentTool`（`aijob_agent.go:287-301`）的 `tool not allowed:`/`invalid tool arguments:` 又在 `execPipelineTool` 之前。设计 `§5.1:249` 又说 `execPipelineTool` 保持签名/逻辑但通过 static 管线；`execAgentTool` 预校验/调用保持不变，未说明 static 管线是在 `execPipelineTool` 内统一一次还是 agent wrapper 外再套一次，及哪一层负责 `unknown tool`/`invalid tool arguments`/文件路径校验，存在双重校验或顺序变化。
  - 设计 `§5.1:239-240` guard 要求 static 非 Allow 返回 `map{"error": reason}`（再转 Go error），但 `ToolOutcome`/stage 接口没有写 map 的通道（见 B-01）；`execPipelineTool` 的 `jobAllowWrite` 在 `hasGrant`/`def.AllowWrite` 两种来源的差异（`:138-142`）也未在阶段契约中明确。
- **影响**：静态工具步（agent/pipeline/job）的错误文案/优先级可能回归，特别是未授权写工具 + 非法 path 的调用；unknown tool 与参数校验顺序、`jobAllowWrite` email CC 预授权可能改变；现有 T3 若只分别测试单项未必覆盖，但行为等价验收明确要求逐项保持。
- **建议**：按现有精确顺序设计 static 阶段：tool lookup/unknown → grant → authorize →（仅 pipelineFileTools）validateFileStepPath → build call → withToolContext/jobAllowWrite → execAITool → map error；可把路径校验放在 `guard` 之后、`execute` 之前的独立静态步骤，或让 `pre` 显式声明不先于 guard；明确 `execAgentTool` 外层预校验与 `execPipelineTool` 内层阶段各自负责的检查，避免双重校验；为 `execPipelineTool` 保留 `hasGrant`/`def.AllowWrite` 分支补测试（含同时未授权+非法 path、unknown tool、agent whitelist/JSON、jobAllowWrite CC）。

#### B-04 — `serverAgentRuntime` 迁移 `aiChatAgentWith` 的错误 partial reasoning、Logf 绑定、Options/grant/runCtx 与 Kind 契约不完整

- **级别**：BLOCKING（行为/日志/推理记录回归，接口不可直接实现）
- **证据**：
  - **错误时 reasoning**：现有 `aiChatAgentWith` 在 `aiChatRound` 失败（`aijob_agent.go:241-243`）及空正文（`:249-255`）都返回已有 `reasoning.String()`；`execPipelineLLM` 无论成功/失败都执行 `rctx.SetReasoning(stepID, reasoning)`（`pipeline.go:213-221`），`rctx.SetReasoning` 定义见 `pipeline.go:354`。设计 `§5.2:266-269` 只描述成功终态 `RunResult`，`§4.3:177-183,203-209` 未规定 `Run` 返回 error 时是否填充 `RunResult.Reasoning`/`Content`/`Usage`；`§5.2:274` 直接返回 `result.Content, result.Reasoning, err`，若实现按常见方式在错误时返回零 `RunResult`，会丢失现有 partial reasoning，`execPipelineLLM` 的 `SetReasoning` 记录变成空，T5“usage/reasoning 一致”也无法保证。
  - **Logf 签名**：`RunRequest.Logf func(format string, args ...any)`（`:171-174`），设计 `:272` 说“`Logf` 绑定 `rctx.Logf` 或 no-op”；现状 `RunContext.Logf(stepID, format string, args ...any)`（`pipeline.go:344`），且 `aiChatAgentWith` 的 `logf` 闭包是以 `stepID` 固定绑定（`aijob_agent.go:187-193`）调用。直接赋值不可编译，且若丢 `stepID` 会改变步骤日志归属；设计未给 closure 签名/实现方式。初始 `"工具轮次上限 %d，模型 %s"`（`aijob_agent.go:186-188`）在 Runtime 中由谁/用哪个 `Logf` 输出也未列全。
  - **Options/grant/runCtx 归属**：设计 `§4.3:160-175` `RunRequest` 无 `Grant` 字段，`§5.2:266` 说 `runCtx` 由 `req.Options["toolCtx"]` 承载；`:271-275` 又说 `aiChatAgentWith` 构造 `RunRequest` 的 `Options` 携带 `opt/allowedNames/stepDef/rctx/runCtx`，grant 生成/`withToolGrant`/`runCtx` “仍保持（或移入 adapter 前）”；`:274` 调用 `Run(runCtx, req, executor, nil)`。实现者无法确定 `runCtx` 是 `ctx` 参数还是 Options 值、grant 构造在 `aiChatAgentWith` 还是 Runtime、`execAgentTool` closure 捕获的是哪个 `runCtx`（`aijob_agent.go:195,266` 现有 `withToolGrant`/`execAgentTool(runCtx,...)` 必须完全一致）。
  - **Kind/工具描述**：`RunRequest.Kind` 取值 `"pipeline_llm"|"pet_reactor"|"mail_advice"`（`:161`），但 `agentOptions` 无 Kind 字段，`mail_advice`/`pet_reactor` 只通过 `StepID`（`mail_advice` 为 `"mail_advice"`，`pet_reactor` 为 `"pet_mind"`、pipeline step 任意）传入；设计 `:272` 说“Kind 由 opt.StepID/调用分类”，无映射规则。`Tools []ToolDescriptor` 需转回 `aiToolsPayload` 的 `[]aiTool`/payload 格式（`aitools.go:555-570`），设计未说明由 Runtime 内构造还是 adapter 提供；`scheduledAgentTools` 的 `rctx.JobID>0` 追加 `update_state` 条件（`aijob_agent.go:276-282`）及 `pet_reactor`/`mail_advice` identity/白名单必须保持。
  - **委托返回值/日志**：设计 `:274` `Run` 签名 `(RunResult,error)`，若 `Run` 出错但 `RunResult` 有部分内容，`aiChatAgentWith` 当前错误时不应把非空 Content 当成功返回；需定义错误时 `Content==\"\"`、`Reasoning` 保留、`Usage` 可选等精确语义；T5 需断言。
- **影响**：按设计实现容易出现编译失败（Logf 类型不匹配）、错误路径 reasoning 丢失、`execPipelineLLM` 步骤推理记录回归、grant/runCtx 传递错位导致权限/工具上下文变化、`pet_reactor`/`mail_advice`/pipeline 工具日志/行为变化；S5-1 核心验收“Runtime 迁移行为等价”不可验证。
- **建议**：在 `§4.3/§5.2` 明确 `RunResult` 错误语义（错误时 Content 空、Reasoning/Usage 尽量保留，具体字段）、`Logf` 由 `aiChatAgentWith` 以 `func(format,args...){rctx.Logf(stepID, format, args...)}` 绑定并列出初始/轮次/工具/最终所有日志；明确 `aiChatAgentWith` 构造 `effectiveGrant`/`runCtx=withToolGrant`、`Run` 使用 `runCtx`、`executor` 捕获相同 `runCtx`/`opt`/`stepDef`/`rctx`（或给 `RunRequest` 增加显式字段）；补 `Kind` 映射表、`Tools` descriptor→payload helper 说明及 `update_state`/identity 测试；T5 增加错误 reasoning、全日志、grant 传播与 fake Runtime 断言。

---

### NON-BLOCKING

#### N-01 — `ToolPipeline` 空阶段/短路/继续调用语义与并发契约需补充

- **证据**：设计 `§4.1:98-107` 定义 `Run` 按 stage 顺序执行、stage 可短路，但未规定：空 `stages` 时 `Run` 是否成功且 `outcome` 保持零值；`next` 多次调用/不调用；stage 调用 `next` 返回 error 后能否继续/改写 outcome；`outcome==nil` 处理；同一 pipeline 并发 `Run` 是否共享 stage 状态（T1 要求并发 Run `-race`，但 `ToolStage` 实现可能捕获共享 vars）。`§5.1:107` “禁止运行期增删阶段”无 API 约束。
- **建议**：明确空/单阶段/`next` 重入/`outcome==nil` 语义和并发要求（建议 stage 无状态或每次调用实例化，文档明确）；T1 补 `-race` fake stage 和 nil outcome 用例。

#### N-02 — `Runtime.EventSink`/`ToolExecutor`/`RunRequest.Options` 的可替换性与观测语义需更具体

- **证据**：`§4.3:191-205` `EventSink` 有 `OnDelta/OnRound/OnToolCall/OnToolResult`，`§5.2:268` 说 Runtime 在 delta/round/tool 触发，但未定义 `sink` 为 nil 以外的调用顺序、`OnToolResult` 的 `errMsg` 来源（工具结果 `map["error"]` 还是 Go error）、`resultBytes` 计算（`json.Marshal` 前后）、`OnRound` 在错误轮是否触发；`ToolExecutor.ExecuteTool(ctx, call, req *RunRequest) any` 无 error 返回，与 static `ToolOutcome.Err` 的映射需说明；`Options map[string]any` 承载 `iris.Context`/`pipeline.RunContext` 等 server 私有对象，应约定键/生命周期/不可跨请求复用（`§10:333` 风险已列但无具体 key/类型说明）。
- **建议**：定义 sink 回调在成功/失败/空响应路径的触发顺序与字段，明确 `Options` 的 server 私有 key（建议内部 typed struct 由 server 适配器持有，而非仅裸 map），T5/T6 补 fake Runtime/Executor/Sink 断言。

#### N-03 — 文件边界/文档与 S5 范围表述

- **证据**：`§6:291-295` 修改清单包含 `ai.go`/`aijob_agent.go`/`pipeline.go`/`server.go`/`app.go`，未列 `tool_registry.go`（无需改，确认）；`aichat.go` 写“若仅调用不变可零改或仅注释/保留”，但 `runAIChatToolRound` 外层保留 `runToolWithApproval` 调用、仅内部管线变更，需明确 `aichat.go` 无需改或仅注释；`app.go` 标“可选装配/无需改，懒构建即可”，与 `server.go` 新增 `agentRT` 字段需明确 `newWithDeps` 是否初始化（可 nil 懒构建）；`pet_reactor.go`/`mail_advice.go` 未列（若仅调用 `aiChatAgentWith` 无需改，确认）。`MANIFEST.md`/设计首屏写 S5-1/S5-2，但设计一句话结论“将 chat 工具轮、agent 循环、pipeline/job 工具步统一到一条管线”易被误读为 chat 主循环/所有 AI 入口已迁移；`§1.2:42`/`§5.2:276`/`§8:317` 已明确主 SSE/chat 外层留 S5-2，建议在首屏/验收再写明 S5-1 不等同 P1 全量 Runtime/AgentRuntime 验收。
- **建议**：把 `aichat.go`/`pet_reactor.go`/`mail_advice.go`/`app.go` 的零改/可选改原因写明，确保边界清单与实际 diff 匹配；首屏/验收明确 S5-1 范围与 S5-2 遗留（chat 流式主循环、LLM 主 SSE、`ai_sessions` 双轨、web）。

#### N-04 — 静态/审批测试断言需覆盖既有高风险行为

- **证据**：T2 `§7:302` 泛称事件/审批与迁移前一致，但设计自身 B-02 的 allowed/ctx Done 分支可能改变；需明确断言：已放行会话无 `approval_request`、`approval_resolved{outcome:"approved",remembered:true}`、`TestRunToolWithApproval_RequestCancelKeepsWaiting` 请求取消仍等待、ctx Done 事件 `outcome:"declined"` + `"运行已结束，写操作已跳过"` + remove pending、timeout 文案与事件、`approval_request` 在 `create` 后且在 `approval_resolved` 前、shadow 事件次数/字段。
- **证据**：T3 `§7:303` 需增加“未授权 + 非法文件 path 同时存在”的优先级用例、unknown tool/agent whitelist/JSON/文件 path 顺序、`jobAllowWrite` CC（现有 `aitools_email_test` 可复用）、`execAgentTool` map error vs `execPipelineTool` Go error。
- **证据**：T5 `§7:305` 需断言 `aiChatAgentWith` 经 Runtime 的日志完整文本（含初始“工具轮次上限”、轮次、工具、最终、失败）、错误时 partial reasoning、`rctx.SetReasoning`（`execPipelineLLM`）、`pet_reactor`/`mail_advice` identity/白名单、`forceAnswer`、`update_state` 条件、`aiChatRound` 调用次数；T6 fake Approver/Runtime/Executor；T8 加 `-race` 及 `&Server{}`/nil-safe 用例。
- **建议**：按 B-01~B-04 修复后把这些断言落到 T1~T6，并明确 T8 命令记录。

#### N-05 — 审批适配器细节（timeout timer/日志/shadow）与 `ApprovalOutcome` 字段

- **证据**：`§5.1:251-256` adapter 修改 `aiApprovalHub` 之外，需保持现有 `slog.Info("ai approval aborted", "tool", ..., "reason", "run ended")`（`ai.go:1257`）和 `approve/allowSession` 的 `remembered` 规则；`time.After(aiApprovalTimeout)` 每次等待创建 timer（现有也如此）可在 adapter 使用 `time.NewTimer` 避免泄漏；`ApprovalOutcome.Outcome` 的 `"run_ended"` 仅内部值，事件映射需固定；`aiApprovalHub` 保持不改（`:58` 现状证据）正确。
- **建议**：在 adapter 契约明确日志、timer 清理、`ApprovalOutcome.Outcome` 内部值与事件字段映射；T4 补 timeout/ctx 取消/session allow/hub 归属与一次性断言。

#### N-06 — `agent.Runtime`/`ToolPipeline` 的依赖与可替换性测试边界

- **证据**：`internal/agent` 零内部依赖（`§4.1-4.3:73-212`）成立；`agent.ToolPipeline` 是具体结构体而非接口，`ToolStage`/`Runtime`/`Approver`/`ToolExecutor` 可注入；`RunRequest.Options`/`ToolRequest.Meta` 将 `iris.Context`/`pipeline.RunContext`/`toolGrant` 以 `any` 传递，fake 注入可运行但难以静态约束；`Server.agentRT` 懒构建无状态默认实现（`§5.2:270`）与 `&Server{}` nil-safe 设计需 T6/T8 验证；`S5-1` 不注册 agent capability（与 S4 范围一致）。
- **建议**：明确 fake 注入点（`Server.agentRT`、pipeline deps/approver、Runtime executor/sink）及 `Options` 的 server 适配器 typed 封装；T6 增加 fake Runtime/Approver/Executor 调用路径与 `&Server{}` 不 panic 断言。

---

## 核对通过项（V1 可成立部分）

1. **契约分层方向**：`internal/agent` 用标准库 DTO/接口（`ToolCall/ToolRequest/ToolOutcome/ToolPipeline`、`ApprovalRequest/ApprovalOutcome/Approver`、`Runtime/RunRequest/RunResult/EventSink/ToolExecutor`），不引 `iris/db/config/server`，与上游 Part 6.4/6.5 的接口/实现分离方向一致（但 B-01/B-04 的契约完整性不足）。
2. **审批 hub 不改语义**：`aiApprovalHub`（`aiapproval.go:77-180`）的 `allowed/create/resolve/remove`、归属校验、一次性、会话放行 TTL、超时 5m 常量保持；设计改为 adapter 包装方向正确（但 B-02 的 observer/ctx/scope 需修正）。
3. **工具核心复用**：`execAITool`（`aitools.go:652-690`）的 unknown tool/panic/JSON 解析/validate/log/Exec/audit/降级截断、`execChatTool`（`ai.go:1284-1295`）复合工具根 grant 压栈清理、`authorizeTool`（`tool_registry.go:325-346`）判定表与 `withToolGrant`/`toolGrantFromContext`（`:481-492`）保持不动，方向正确。
4. **非流式调用方识别**：`aiChatAgentWith` 调用方为 `execPipelineLLM`（`pipeline.go:213`）、`pet_reactor.go:311`、`mail_advice.go:120`；`aiChatAgent`（`aijob_agent.go:140-150`）及 `aiChatAgentWith` 现有循环/日志/usage/forceAnswer/空响应/`execAgentTool` 等源码位置与设计现状表基本一致；主 SSE `handleAIChat`/`streamAIChatRefine` 未迁移声明属实。
5. **范围/无迁移**：设计不改 `internal/pipeline`/`events`/`workspace`/`capability`/DB/`go.mod`/前端/路由/旧表；无新迁移、schema=33 保持；`S5-2` 明确列出 chat 流式主循环、LLM 主 SSE、`ai_sessions` 双轨、web（但首屏表述需收紧，见 N-03）。
6. **静态工具路径证据准确**：`§2:55` 对 `execAgentTool`/`execPipelineTool` 现有顺序（白名单→参数解析→unknown→authorize→文件路径→withToolContext→execAITool→error map）描述与 `aijob_agent.go:287-301`、`pipeline.go:108-150` 一致（但 §5.1 的固定阶段设计违背该顺序，见 B-03）。

---

## 结论与是否可进入实施

- **整体结论**：**FAIL**（4 项 BLOCKING：B-01~B-04；N-01~N-06 为 NON-BLOCKING）。
  - **B-01**：`ToolStage`/`ToolPipeline` 无 outcome 传递通道，stage 无法写结果/错误/读取 outcome，pre/guard/approval/post 短路与 T1 不可实现。
  - **B-02**：审批 adapter/observer 的 request/resolved 事件时序、allowed 会话短路、`create` 前事件竞争、`aiToolRunCtx` 等待语义、run-ended 事件 outcome（现 `declined` vs 设计 `run_ended`）及 session scope 来源与现有 `runToolWithApproval`/`TestAIWriteToolApprovalSessionAllow`/`TestRunToolWithApproval_RequestCancelKeepsWaiting` 不一致。
  - **B-03**：static 固定 `pre→guard` 把 `validateFileStepPath` 放在 `authorizeTool` 前，与 `execPipelineTool` 现有顺序及错误优先级相反；unknown tool/pre 归属与 `jobAllowWrite` 分支未闭合。
  - **B-04**：`serverAgentRuntime` 迁移未定义错误路径 partial reasoning、`RunRequest.Logf` 与 `rctx.Logf(stepID,...)` 桥接、`Options/grant/runCtx` 归属、`Kind` 映射、descriptor→payload 及错误返回语义，可能使 `aiChatAgentWith`/`execPipelineLLM`/pet/mail 行为回归。
- **是否可进入实施**：**否（当前不可进入）**。建议设计者修订 `DEL-161` 为 V2：先解决 B-01 的 outcome/阶段接口、B-02 的审批时序/ctx/事件映射、B-03 的 static 精确顺序、B-04 的 Runtime 错误/日志/上下文契约，并按 N-01~N-06 补测试断言与范围表述后重新提交独立设计审查；阻断项关闭前不要进入实施。**本审查结论不代表用户批准、验收或提交/实施授权**。
- **声明**：本次仅静态审查与只读命令（`git status`/`git rev-parse`/`ls`/`find`/`grep`/`sed`/`head`），未运行测试/构建（设计未实施），未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件 `DESIGN_REVIEW_AGENT_RUNTIME.md`。`MANIFEST` V1 尚未登记 `DEL-162`，由 Maintainer 后续按治理流程更新（本次未修改）。
