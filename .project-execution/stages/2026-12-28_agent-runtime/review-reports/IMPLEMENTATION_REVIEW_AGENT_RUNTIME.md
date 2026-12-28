# Agent Runtime 与工具执行管线（P1-S5-1）独立实施审查报告

## 首屏摘要（面向人）

- **一句话结论**：**FAIL**。当前实现存在 2 项 BLOCKING：`aiChatAgentWith` 构造 `agent.RunRequest` 时遗漏 `Prompt`/`System`（`internal/server/aijob_agent.go:176-189` vs 设计 V4 `§5.2:296`），导致所有经 Runtime 的非流式入口（pipeline llm/agent、pet_reactor、mail_advice）向模型发送空用户提示与错误默认 system；同时当前 `internal/server` 测试包无法编译（`internal/server/tool_pipeline_test.go:32` 声明未使用变量 `run`），`TEST_REPORT_AGENT_RUNTIME.md` 宣称的测试/`-race`/`go vet` PASS 不可复现，验收证据不成立。
- **当前状态**：`DEL-168` 独立实施审查完成（仅静态审查 + 只读复跑；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；`DEL-166`/`DEL-167` 需修订后重新提交审查；未 commit/push。
- **用户需要做什么**：暂不验收/不合入。要求 Implementer 修复 `B-01`（补齐 `RunRequest.System`/`Prompt` 并增加断言）与 `B-02`（修复 `tool_pipeline_test.go:32` 编译错误并真实重跑全量/`-race`/`vet`，更新测试报告），同时清理测试产生的未跟踪文件 `internal/server/acme/alice/a.md`；复审通过后再进入验收。
- **关键要点**：
  1. **B-01（功能/兼容回归）**：`RunRequest` 字段 `System`/`Prompt` 在 `internal/agent/runtime.go:32-34` 定义，Runtime 在 `internal/server/agent_runtime.go:37-44` 直接用 `req.System`（空则回退 `defaultAgentSystem`）和 `req.Prompt` 构造 `[system, user]` 消息；但 `internal/server/aijob_agent.go:176-189` 的 `RunRequest` 字面量完全没有赋值这两个字段。所有调用 `aiChatAgentWith` 的入口（`pipeline.go:178-185` 带工具 llm 步、`pet_reactor.go:298-311`、`mail_advice.go:120-127`）均传入非空 `Prompt`（pet/mail 还传入专用 `System`），实际会被丢弃/替换；现有测试未断言 fields，故未暴露。
  2. **B-02（测试证据不可复现/编译失败）**：按用户指定命令只读复跑：`go test ... ./internal/server` 与 `-race ... ./internal/server` 均因 `internal/server/tool_pipeline_test.go:32:2: declared and not used: run` 构建失败；`go vet -tags sqlite_fts5 ./...` 同样失败（exit 1）；只有 `go build -tags sqlite_fts5 ./...` 通过（exit 0）。`TEST_REPORT_AGENT_RUNTIME.md:18-20` 宣称这些命令 PASS，与当前工作区不符，T2~T6/既有 server 回归无法验证。
  3. **其余实现静态核对**：`internal/agent` 仅依赖标准库（`go list` 输出仅 `context`，零内部依赖）；interactive/static 管线顺序与错误文案基本保持；审批适配器事件顺序、会话放行、create→request、runCtx/timeout/ctx Done 语义与现行为一致；Runtime 循环除 `Prompt`/`System` 外与旧实现逐行基本等价。仍有多项 NON-BLOCKING：测试写入仓库文件、allowSession 测试分支被 allowed 短路绕过、Runtime 测试未断言 Prompt/System、`DecisionAllowSession` 契约偏差、interactive `post` 不可达/`approver==nil` 绕过、static `Run` error 优先级偏差、Manifest 元数据等。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-168` |
| Stage | `2026-12-28_agent-runtime` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-28 |
| 文档类型 | `IMPLEMENTATION_REVIEW` |
| 审查对象 | `DEL-166` P1-S5-1 实施结果 / `DEL-167` 测试报告（对应 `DEL-161` V4 详细设计） |
| 前序依据 | `DEL-161` V4（设计）、`DEL-164` 第 3 轮设计审查（CONDITIONAL PASS）、`DEL-165` 实施授权决策记录 |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer，未参与 P1-S5 设计或实施；仅依据只读设计/治理文档、现状源码、差异、只读命令与复跑结果独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户验收、批准或提交/发布授权。 |
| 本轮结论 | **FAIL**（2 项 BLOCKING：B-01、B-02；另有 N-01~N-07 NON-BLOCKING） |

---

## 审查对象与证据

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| 详细设计（基准） | `/data/workspace/workbench/.project-execution/stages/2026-12-28_agent-runtime/design/DESIGN_AGENT_RUNTIME.md` | `DEL-161` V4（第 3 轮 `DEL-164` CONDITIONAL PASS 后勘误版） |
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-28_agent-runtime/MANIFEST.md` | V5 内容（`DEL-161` V4、`DEL-165`~`DEL-167`；`DEL-168` NOT_CREATED；`:19` 仍写 Manifest Version V1） |
| 实施授权 | `.../decisions/DECISION_RECORD_AGENT_RUNTIME_IMPL_AUTH.md` | `DEL-165` / `DEC-20261228-006` |
| 实施报告 | `.../implementation-reports/IMPLEMENTATION_REPORT_AGENT_RUNTIME.md` | `DEL-166`（宣称 S5-1 行为等价、测试完成） |
| 测试报告 | `.../test-reports/TEST_REPORT_AGENT_RUNTIME.md` | `DEL-167`（宣称全量/`-race`/build/vet/烟测 PASS） |
| 新增源码 | `internal/agent/{tool.go,approval.go,runtime.go}`、`internal/server/{tool_pipeline.go,approval_adapter.go,agent_runtime.go}` | 只读核对 |
| 新增测试 | `internal/agent/tool_test.go`、`internal/server/{tool_pipeline_test.go,approval_adapter_test.go,agent_runtime_test.go}` | 只读核对 + 复跑 |
| 修改源码 | `internal/server/{ai.go,aijob_agent.go,pipeline.go,server.go}`、`CHANGELOG.md`、`.project-execution/project-management/STAGES.md` | `git diff` 只读核对 |
| 源码基线 | git `HEAD` = `d0efab1`；工作区有上述修改/新增及未跟踪 `internal/server/acme/alice/a.md` | 只读 |

---

## 方法与命令记录

### 审查方法

1. **静态对照**：逐项核对 V4 设计 §4.1~4.3、§5.1~5.3、§6~§8 与新增/修改源码；重点比对原 `runToolWithApproval`/`execPipelineTool`/`aiChatAgentWith` 的行为顺序、错误文案、上下文与事件契约。
2. **只读复跑**：执行用户指定的全量测试、`-race` 子集、`go build`、`go vet`，并执行 `go list` 核对 `internal/agent` 依赖、`git status`/`git diff` 核对范围；未修改任何文件（测试自身若运行可能产生文件，本次因编译失败未再生成新产物，报告如实记录已有未跟踪产物）。
3. **限制**：因 `internal/server` 测试包构建失败，无法执行 T2~T6 及 `internal/server` 既有回归用例；无法验证未来修复后的运行时行为；未重跑临时二进制烟测（测试报告宣称的烟测无法与当前失败测试状态同时采信）。结论基于当前工作区快照。

### 实际命令结果

| # | 命令 | 实际结果 |
|---|---|---|
| 1 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/agent ./internal/server ./internal/capability ./internal/config/... ./internal/events/... ./internal/workspace ./internal/db/... ./internal/pipeline/... ./cmd/workbench -count=1` | **FAIL（exit 1）**：`# github.com/yiiewang/workbench/internal/server [github.com/yiiewang/workbench/internal/server.test]` / `internal/server/tool_pipeline_test.go:32:2: declared and not used: run`；其余包通过：agent 0.006s、capability 0.004s、config 0.010s、events 0.006s、workspace 0.008s、db 5.732s、pipeline 1.215s、cmd 0.216s。与 `TEST_REPORT_AGENT_RUNTIME.md:18` 宣称 server PASS 不符。 |
| 2 | `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/agent ./internal/server -run 'TestToolPipeline\|TestApprovalAdapter\|TestAgentRuntime\|TestServerAgentRuntime\|TestRunToolWithApproval\|TestAIWriteToolApproval\|TestWorkspaceArtifact' -count=1` | **FAIL（exit 1）**：同一编译错误 `tool_pipeline_test.go:32:2: declared and not used: run`；`internal/agent` 通过 1.021s，`internal/server [build failed]`。与 `TEST_REPORT_AGENT_RUNTIME.md:19` 不符。 |
| 3 | `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...` | **PASS（BUILD_EXIT=0）**。 |
| 4 | `CGO_ENABLED=1 go vet -tags sqlite_fts5 ./...` | **FAIL（VET_EXIT=1）**：`vet: internal/server/tool_pipeline_test.go:32:2: declared and not used: run`。与 `TEST_REPORT_AGENT_RUNTIME.md:20` 宣称 vet PASS 不符。 |
| 5 | `go list -f '{{join .Imports "\n"}}' ./internal/agent` / `go list -deps ./internal/agent \| grep -c '^github.com/yiiewang/workbench/'` | 生产 imports 仅 `context`；内部依赖计数为 1（即包自身 `./internal/agent`），确认零内部依赖。 |
| 6 | `git status --short --untracked-files=all`、`git diff --stat`、`git diff` | 修改文件仅 `internal/server/{ai.go,aijob_agent.go,pipeline.go,server.go}`、`CHANGELOG.md`、`.project-execution/project-management/STAGES.md`；新增声明文件齐全；另发现未跟踪 `internal/server/acme/alice/a.md`（见 N-01）。 |
| 7 | 临时二进制烟测 | **未复跑**（需启动临时服务/数据库；且当前测试证据已因 B-02 失效）；`TEST_REPORT_AGENT_RUNTIME.md:21` 的烟测结果本次无法独立确认。 |

---

## 设计与实现对照

### 1. `internal/agent` 契约（`tool.go` / `approval.go` / `runtime.go`）

| 设计要求（V4） | 实现核对 | 结论 |
|---|---|---|
| 包零内部依赖（仅标准库） | `tool.go:5`/`approval.go:3`/`runtime.go:3` 均仅 import `context`；`go list` 确认无 `github.com/yiiewang/workbench/...` 依赖（测试依赖 testify 仅测试文件） | 通过 |
| `ToolCall/ToolRequest/ToolOutcome/ToolStage/ToolPipeline` | `tool.go:7-72` 字段/接口与设计 §4.1:77-105 一致；`NewToolPipeline` 复制 stages（`:48-52`）；`Run` 支持 nil outcome 内部创建、空管线/nil receiver 返回 nil（`:55-61`）、按序递归执行（`:62-71`）、stage error 原样返回 | 通过 |
| 短路/错误/outcome/并发语义 | `tool_test.go:13-77` 在 `./internal/agent` 实际通过（含 `-race` 子集）；`next` 仅调用一次属于调用约定，`Run` 未做运行时二次调用检测（设计只作约束，非阻断） | 通过（N 级细节） |
| `ApprovalDecision`/`ApprovalRequest`/`ApprovalOutcome`/`Approver` | `approval.go:8-34` 与设计 §4.2:118-144 一致，含 `FromSessionAllow`；`ApprovalOutcome.Error` 为独立字段 | 通过 |
| `Runtime`/`RunRequest`/`RunResult`/`Message`/`EventSink`/`ToolExecutor` | `runtime.go:5-77` 字段与设计 §4.3:162-221 一致；`RunResult` 注释包含部分结果语义；新增 `ToolStageFunc`/`ToolExecutorFunc` 适配器不改变契约 | 通过 |

### 2. 工具执行管线（`internal/server/tool_pipeline.go` + 接入点）

| 检查项 | 实现核对 | 结论 |
|---|---|---|
| `toolRunState` 经 `ToolRequest.Meta[serverToolStateKey]` 传递 | `tool_pipeline.go:17-31` 定义键/状态/getter；interactive（`:46-109`）与 static（`:113-178`）每次调用新建 state 并放入 `Meta`；stage 闭包读写同一 state，无跨请求状态 | 通过 |
| interactive 顺序 `lookup→guard→approval→execute→post` | `tool_pipeline.go:52-108`：lookup 未知工具 `outcome.Result = s.execAITool(ctx, call)` 短路（`:53-57`）；guard 取 `currentToolGrantFromIris` 或默认 chat grant，`authorizeTool` Allow/Deny/NeedApproval 分支（`:61-79`）；approval 仅 `needApproval` 调用 `approver.RequestApproval(aiToolRunCtx(ctx), ...)`，`Decline` 写 `map{"error": ap.Error}` 短路（`:80-101`）；execute 调 `execChatTool`（`:102-105`）。与原 `ai.go` 实现（`git diff` 被删代码及历史 `runToolWithApproval`）逐分支文案/上下文一致 | 通过（`post` 不可达见 N-05；`approver==nil` 见 N-05） |
| interactive 未知工具/拒绝/批准/超时/取消语义 | 未知工具走 `execAITool`；Deny 返回 `reason`；Decline 返回 `ap.Error`；Allow 继续 execute；adapter 负责 timeout/run_ended 文案；`runToolWithApproval`（`ai.go:1195-1210` 附近）对 `pipeline.Run` error 返回 `map{"error": err.Error()}`、否则返回 `outcome.Result`；与设计 §5.1:255-260 一致 | 通过 |
| static 顺序 `lookup→guard→filepath→execute` | `tool_pipeline.go:119-176`：lookup nil → `outcome.Err = fmt.Errorf("unknown tool %q", name)`；guard `toolGrantFromContext`/`splitAllowWrite`、`authorizeTool` 非 Allow 用 reason 或 `"write tool %q must be listed in allowWrite"`；filepath 在 guard 之后、仅 `pipelineFileTools[name]` 校验；execute 生成 `pipe-<uuid>`、`withToolContext(ctx, rctx.OrgID, rctx.UserID, ...)` 内按 `state.hasGrant ? grantAllowList(state.grant) : def.AllowWrite` 设置 `jobAllowWrite`、调 `execAITool`，map 非空 error 转 `outcome.Err` 否则写 `outcome.Result`。与原 `execPipelineTool`（git diff 删除段，原 `pipeline.go:108-150`）顺序/文案一致 | 通过 |
| `execAgentTool` 外层预校验/包装 | `aijob_agent.go:215-229` 未改：白名单 `"tool not allowed: "`、`json.Unmarshal` `"invalid tool arguments: "`、调 `execPipelineTool`、`err → map{"error": err.Error()}`；与设计 §5.1:261,268 一致 | 通过 |
| `execPipelineTool` 返回与 `Run` error | `pipeline.go:108-115` 构造 static pipeline、`Run` error 非 nil 时直接 `return nil, err`，否则返回 `outcome.Result, outcome.Err`；正常 stage 均返回 nil（短路写 `outcome.Err`），行为等价；与设计 §5.1:253「仅 `outcome.Err==nil` 时返回 Run error，否则返回 outcome」在两者同时非 nil 的不可达分支有文字偏差（N-06） | 基本通过（N-06） |
| 并发/上下文隔离 | 每次调用构造新 pipeline/stage 闭包，闭包捕获当次 `ctx`/`call`/`run`；`ToolPipeline` 无可变状态；`go test -race ./internal/agent` 通过（server `-race` 因编译失败未验证） | 通过（server 侧未验证） |

### 3. 审批适配器（`internal/server/approval_adapter.go` + `ai.go` 接入）

| 检查项 | 实现核对 | 结论 |
|---|---|---|
| 唯一事件发射点 | `ai.go:1195-1210` 构造 `approvalEventEmitter` 与 `aiApprovalAdapter`，回调 `onRequest`/`onResolved` 统一经 `emitRunEvent` + `emitApprovalShadow`（`tool_pipeline.go:34-43`）；审批阶段只调用 adapter，无双层 observer 发事件 | 通过 |
| allowed 无 request、仅 resolved remembered | `approval_adapter.go:27-33` 检查 `hub.allowed(req.SessionKey, req.ToolName)`，直接 `onResolved({id,outcome:"approved",remembered:true})`，返回 `FromSessionAllow:true`；不 create、不 onRequest；与原 `ai.go`/设计 §5.1:272 一致 | 通过 |
| create → request | `approval_adapter.go:34-37` 先 `create` 后 `onRequest({id,name,arguments,rememberable})`；与原实现/设计 §5.1:273 一致 | 通过 |
| runCtx 使用 `aiToolRunCtx`，请求断连仍等待 | `tool_pipeline.go:89` 调用 `approver.RequestApproval(aiToolRunCtx(ctx), ...)`；`approval_adapter.go:61` 监听 `runCtx.Done()` 而非请求 ctx；与 `TestRunToolWithApproval_RequestCancelKeepsWaiting` 设计一致（当前 server 测试未编译，未能复跑） | 通过（未运行验证） |
| timeout / ctx Done / decline 文案与 remove/log | `approval_adapter.go:55-60` timeout `remove`+`"timeout"`+`"user did not confirm within 5 minutes, operation cancelled"`；`:61-66` runCtx Done `remove`+`slog.Info("ai approval aborted","tool",...,"reason","run ended")`+`"run_ended"`+`"运行已结束，写操作已跳过"`；`:45-54` decline `"user declined this operation"`；`:68-76` `run_ended` 对外映射 `"declined"`，其他原样，`remembered` 仅 allowSession 且 SessionKey 非空/允许分支；与旧 `ai.go:1250-1277` 逐分支一致 | 通过 |
| remembered / 归属 / 一次性 / session 语义 | `aiApprovalHub` 未改（`aiapproval.go` 不在 diff）；adapter 用 `a.userID` 与 `req.SessionKey` 调 `hub.create/allowed`；`resolve` 归属/一次性仍由 hub 保持；`approval_adapter_test.go` 对 decline/timeout/runCtx/允许分支有断言（但 allowSession 分支测试有缺陷，见 N-02） | 通过（测试缺口 N-02） |
| timer 清理 | `approval_adapter.go:38-39` `time.NewTimer(a.timeout); defer timer.Stop()`；符合 V4 §5.1:274「停止后不 drain」；生产 `runToolWithApproval` 传入 `timeout: aiApprovalTimeout`（`ai.go:1201` 附近）；未发现 timer 泄漏路径 | 通过 |
| `ApprovalOutcome.Decision` 对 AllowSession 的取值 | `approval_adapter.go:49-53` 将 `aiApprovalAllowSession` 结果写为 `Decision: agent.DecisionApprove`（配合 `Remembered:true`），而 V4 §4.2:152 写 `Decision=Approve/AllowSession`；`approval_adapter_test.go:50` 断言 `DecisionApprove`；当前管线只判断 `DecisionDecline`（`tool_pipeline.go:96-99`）故暂无行为差异（N-04） | 契约偏差（N-04） |

### 4. `serverAgentRuntime.Run` 与 `aiChatAgentWith` 适配

| 检查项 | 实现核对 | 结论 |
|---|---|---|
| `RunRequest` 适配全部字段 | **缺陷（B-01）**：`aijob_agent.go:176-189` 的 `agent.RunRequest` 未设置 `System`/`Prompt`；设计 V4 `§5.2:296` 明确要求 `System: opt.System, Prompt: opt.Prompt`；`runtime.go:32-34` 定义字段，`agent_runtime.go:37-44` 使用它们 | **BLOCKING** |
| tools/empty 处理、默认网关、maxRounds/system | `agent_runtime.go:27-44`：从 `Options[agentRunExtrasKey]` 取 `agentRunExtras.tools`，为空返回 `"no usable tools in whitelist"`；调 `DefaultGateway` 失败返回 `"AI not configured (ai.chat.gateways)"`；`normalizeMaxRounds`；system 空回退 `defaultAgentSystem`；初始 messages `[system, user(req.Prompt)]`；顺序与旧 `aiChatAgentWith` 一致（但 `req.System/Prompt` 为空由 B-01 导致实际值错误） | 结构一致；B-01 影响结果 |
| 循环/forceAnswer/工具预算/thinking/tools payload | `agent_runtime.go:54-76` 与旧循环逐行对照：`forceAnswer := round >= maxRounds`、`round>0` 追加预算 system 文案、`_thinking`、`tools`/`tool_choice`；文案一致 | 通过（在字段正确传递前提下） |
| `aiChatRound`/usage/reasoning/日志 | `agent_runtime.go:105-126`：`r.s.aiChatRound(ctx, gw, payload, onDelta)`；成功/失败日志文案与顺序逐条一致（`:49,73,75,111,120-121,130,136-137`）；usage 累加、`reasoning.WriteString` 顺序一致；`ctx` 为 `Run` 的 `runCtx`（带 grant） | 通过 |
| 错误路径 partial RunResult / Content 空 | `agent_runtime.go:106-112` 在错误前设置 `Rounds/ToolCallsUsed/Reasoning/Usage`；`aiChatRound` 失败返回 `result, err`（Content 保持空）；空正文 `:127-135` 返回 `result` + `empty model response...`；与设计 §4.3:224/旧 `aijob_agent.go` 返回语义一致 | 通过 |
| 终止/tool 消息/sanitize/executor | `agent_runtime.go:127-169`：`stripToolMarkers`、空正文判定含 reasoning 前缀、`sanitizeToolCalls`、`executor.ExecuteTool(ctx, ac, &req)`、`json.Marshal(result)`、`summarizeToolResult + resultJSON` 追加 `tool` 消息；错误轮不调 `OnRound`；顺序与旧实现一致 | 通过 |
| EventSink nil 语义 | `agent_runtime.go:80-104,122-124,148-150,163-165`：sink 为 nil 时仍计算 `firstAt`/字数；非 nil 时额外调用 `OnDelta/OnRound/OnToolCall/OnToolResult`；S5-1 调用方传 nil（`aijob_agent.go:199`），不影响既有行为 | 通过 |
| `aiChatAgentWith` grant/runCtx/stepDef/Logf/Kind/Options/executor | `aijob_agent.go:151-200`：scheduledAgentTools、空/网关检查、stepDef、effectiveGrant（`opt.Grant` 克隆或兼容 agent grant）、`withToolGrant`、`kindFromStepID`、Tools descriptors、Logf 闭包（rctx 非空才 `rctx.Logf(stepID,...)`）、extras tools、executor 调 `execAgentTool`、`s.agentRuntime().Run(runCtx, req, executor, nil)`、返回 `result.Content, result.Reasoning, err`；除 B-01 缺 `System/Prompt` 外均符合 §5.2:294-298 | 部分通过（B-01） |
| `Server.agentRT` nil-safe | `server.go:48-49` 新增字段；`agent_runtime.go:192-197` `s.agentRT != nil` 返回，否则返回临时 `&serverAgentRuntime{s:s}`（不写回）；`&Server{}` 下不会 panic 构造；与原设计一致 | 通过 |
| `aiChatAgentWith` 调用方不改 | `git diff` 显示 `aichat.go`/`pet_reactor.go`/`mail_advice.go`/`app.go`/`tool_registry.go`/`aiapproval.go` 均未修改；`pet_reactor.go:298-311`、`mail_advice.go:120-127`、`pipeline.go:178-185` 仍调 `aiChatAgentWith`，因 B-01 实际行为受影响 | 范围通过；行为受 B-01 影响 |

### 5. 范围/兼容核对

- `git status --short --untracked-files=all`：已跟踪修改仅 `CHANGELOG.md`、`internal/server/{ai.go,aijob_agent.go,pipeline.go,server.go}`、`.project-execution/project-management/STAGES.md`；新增文件为 `internal/agent/{tool.go,approval.go,runtime.go,tool_test.go}` 与 `internal/server/{tool_pipeline.go,tool_pipeline_test.go,approval_adapter.go,approval_adapter_test.go,agent_runtime.go,agent_runtime_test.go}`；**额外未跟踪 `internal/server/acme/alice/a.md`**（N-01）。
- 无新迁移/路由/前端/`go.mod`/旧表变更；`internal/capability`/`events`/`workspace`/`internal/pipeline`/`db`/`config` 未在差异中；`aichat.go`/`pet_reactor.go`/`mail_advice.go`/`app.go`/`tool_registry.go`/`aiapproval.go` 未修改；`CHANGELOG.md` 已补条目；E2E schema 未改（无迁移）。
- S5-2 范围（chat 流式主循环、LLM 主 SSE、`ai_sessions` 双轨、web）未声称迁移，`agent_runtime.go` 仅实现非流式 Runtime，符合 §6/§9 边界。

---

## 测试证据与 T1~T6 兑现程度

| ID | 报告/测试内容 | 本轮实际核对 | 结论 |
|---|---|---|---|
| T1 | `internal/agent/tool_test.go`：顺序/短路/错误/nil outcome/空管线/并发 | `go test ./internal/agent` 通过（0.006s）；`-race` 子集 agent 通过（1.021s）；源码核对覆盖上述断言 | 通过（测试自身存在 N 级健壮性问题，见 N-02） |
| T2 | `internal/server/tool_pipeline_test.go` + 既有 chat/审批回归 | `internal/server` 测试包因 `tool_pipeline_test.go:32` 编译失败，T2 与既有 `aichat_test`/`ai_*`/`execution_shadow_test` 无法运行；静态核对 interactive 管线基本等价，但 T2 测试本身有 N-01 污染/弱断言问题 | **未验证（B-02）** |
| T3 | static 顺序/错误/`jobAllowWrite` 等 | 测试文件存在 `TestToolPipelineStaticOrderAndErrors`，但 server 包编译失败无法运行；静态核对 static 管线与旧实现顺序/文案一致；新测试未覆盖 `jobAllowWrite` 两分支/`execAgentTool` 外层错误/`send_email` CC（既有测试可能覆盖但无法运行） | **未验证（B-02）** |
| T4 | `internal/server/approval_adapter_test.go` 全分支 | server 包无法编译；静态核对 adapter 事件/timer/ctx Done 逻辑与旧实现一致；但 `allowSession` 测试分支被 `allowed` 短路绕过（N-02），timer 无泄漏/归属/一次性未在新增测试中验证 | **未验证（B-02）+ N-02** |
| T5 | `internal/server/agent_runtime_test.go` + 既有 agent/pipeline/pet/mail 测试 | server 包无法编译；静态核对 Runtime 循环大部分等价；**测试未断言 `RunRequest.Prompt/System`，未发现 B-01**；fake Runtime 测试仅校验 Kind/StepID/OrgID/UserID/MaxRounds/Thinking/Tools/Logf/Options，`TestServerAgentRuntimeWithExecutorInjection` 直接构造 req 绕过 `aiChatAgentWith` | **未验证（B-02）+ N-03** |
| T6 | fake Approver / ToolExecutor / Runtime 可替换性 | 新测试文件含 `fakeApprover`、`capturingExecutor`、`fakeRuntime`；因 server 包编译失败无法运行；`internal/agent` 契约测试通过 | **未验证（B-02）** |
| T7 | 范围/兼容 | 已跟踪 diff 范围符合 §6，无迁移/依赖/旧表；但存在未跟踪 `internal/server/acme/alice/a.md` 污染（N-01），测试未执行完整 | 部分通过（N-01） |
| T8 | 全量/`-race`/build/vet/烟测 | 实际：全量测试 FAIL（server 编译）、`-race` FAIL（同）、`go build` PASS、`go vet` FAIL（同）；烟测未复跑；与 `TEST_REPORT_AGENT_RUNTIME.md:18-21` 宣称的 PASS 不一致 | **FAIL（B-02）** |

---

## 发现清单

### BLOCKING

#### B-01 — `aiChatAgentWith` 未向 `agent.RunRequest` 传递 `Prompt`/`System`，导致所有 Runtime 非流式调用丢失用户提示并使用错误 system prompt

- **位置/证据**：
  - 设计 V4 `§5.2:296` 要求构造 `agent.RunRequest{... System: opt.System, Prompt: opt.Prompt ...}`。
  - 实现 `internal/server/aijob_agent.go:176-189`：`req := agent.RunRequest{Kind, StepID, ToolNames, Tools, MaxRounds, Thinking, Logf, Options}`，**没有 `System`/`Prompt`**（字段定义见 `internal/agent/runtime.go:32-34`）。
  - Runtime `internal/server/agent_runtime.go:37-44` 直接以 `req.System`（空则 `defaultAgentSystem`）和 `req.Prompt` 构造消息；`req.Prompt` 为空使 `msgs` 中 user 消息 `Content` 为空串。
  - 受影响的生产调用方均传入非空提示：`internal/server/pipeline.go:178-185`（带工具 llm 步 `Prompt: prompt`）、`internal/server/pet_reactor.go:298-311`（`Prompt: payload`, `System: petMindSystemPrompt`）、`internal/server/mail_advice.go:120-127`（`Prompt: prompt`, `System: mailAdviceSystem()`）；`execPipelineLLM` 无工具路径不走此处，但有工具/agent 路径全部受影响。
  - 测试未覆盖：`internal/server/agent_runtime_test.go:30-69` 只断言 Kind/StepID/OrgID/UserID/MaxRounds/Thinking/Tools/Logf/Options，未断言 `fr.req.Prompt`/`System`；既有 `aijob_agent_test`/`pet_attention_test` 的 mock 上游不校验消息内容，故未暴露。
- **影响**：所有经 `serverAgentRuntime.Run` 的 pipeline llm（带工具）、pet_reactor、mail_advice 会向模型发送空用户提示，并使用 `defaultAgentSystem` 替代各自的专用 system prompt；属于明确的功能/兼容回归，且 pet/mail 专用系统角色丢失，影响工具调用与输出安全边界。受阻于 B-02 的测试编译问题，现有测试无法给出有效保护。
- **修复要求**：在 `aijob_agent.go` 的 `RunRequest` 字面量补上 `System: opt.System, Prompt: opt.Prompt`；在 `TestAgentRuntimeDelegationAndKind` 增加 `fr.req.Prompt == "p"`/System 断言；增加 `aiChatAgentWith`→真实 runtime→mock 上游的集成断言（检查上游 `messages` 中 system/user 内容与 `opt.System/opt.Prompt` 一致）；修复测试编译后重跑全量/`-race`/vet 并更新测试报告。

#### B-02 — 当前 `internal/server` 测试包无法编译，测试报告宣称的测试/`-race`/`vet` PASS 不可复现，验收证据失效

- **位置/证据**：
  - `internal/server/tool_pipeline_test.go:31-32` 辅助函数 `runToolWithApprovalWithApprover` 中 `run, _ := ctx.Values().Get(aiRunStateKey).(*aiRunState)` 声明 `run` 后未使用。
  - 实际命令输出（2026-12-28 只读复跑）：全量 `CGO_ENABLED=1 go test -tags sqlite_fts5 ... -count=1` → `internal/server/tool_pipeline_test.go:32:2: declared and not used: run`，`internal/server [build failed]`；`-race` 子集同样失败；`go vet -tags sqlite_fts5 ./...` → `vet: internal/server/tool_pipeline_test.go:32:2: declared and not used: run`（exit 1）；仅 `go build -tags sqlite_fts5 ./...` exit 0。
  - `TEST_REPORT_AGENT_RUNTIME.md:18-20` 宣称全量测试（server 30.040s）、`-race`（server 10.220s）、build/vet 均 PASS，与当前工作区结果冲突。
- **影响**：`internal/server` 下所有新增测试（T2~T6 及既有 `aichat`/`ai_*`/`execution_shadow`/`aijob_agent`/`pet`/`mail`/`pipeline` 回归）均无法构建/执行；无法验证行为等价、审批事件、回归保护；`go vet ./...` 未通过；验收条件 T2~T6/T8 及“测试证据真实”不成立。
- **修复要求**：修复 `tool_pipeline_test.go:32`（删除/使用 `run` 变量），确认 `go test` 全量、`-race` 指定用例、`go build`、`go vet` 在当前工作区全部真实通过后，重新生成 `TEST_REPORT_AGENT_RUNTIME.md`（含命令/耗时/结果）；同时清理 N-01 的仓库内测试产物。修复前不能进入验收。

### NON-BLOCKING

1. **N-01 — `TestToolPipelineInteractiveFakeApprover` 向源码工作区写入文件，且断言/注释与实际行为不符（测试隔离）**
   - `internal/server/tool_pipeline_test.go:84-104` 使用 `&Server{}` + `newS5IrisCtx`（`orgName=acme`、`userName=alice`），审批通过后执行 `write_file`；`pathfs.go:68-76` 在 `serDirAbs == ""` 时 `userRoot` 返回相对路径 `acme/alice`，测试实际写入 `internal/server/acme/alice/a.md`（`git status` 显示未跟踪该文件，不在 §6 范围）。
   - 测试注释 `:99` 称「&Server{} 无 userRoot，返回 invalid path」与事实相反；断言 `:103` 仅 `assert.NotEqual("user declined this operation", m["error"])`，既未验证写入成功，也未验证预期错误。
   - 建议：使用临时 `serDirAbs`/临时目录或改用不产生副作用的工具；断言具体结果/错误；清理已有 `internal/server/acme/` 产物并在提交前保证 `git status` 仅含 §6/治理文件。

2. **N-02 — `approval_adapter_test.go` 的 `allowSession` 分支未真正被覆盖；并发测试健壮性可改进**
   - `internal/server/approval_adapter_test.go:25` 先 `rememberLocked(scope, "write_file")`；`:45-51` 的 `a3` 又使用同一 `scope` 且 `ToolName: "write_file"`，因此 `approval_adapter.go:27-33` 直接走 allowed 短路，并不进入 `case decision = <-ch` / `aiApprovalAllowSession` 分支（`:35` goroutine 的 `resolve` 实际返回 false）；测试仍通过但掩盖真实 `AllowSession` 未验证。
   - 建议：为 `a3` 使用未被放行的工具/新 session，或清空 allow map 后单独测试 `aiApprovalAllowSession`，并断言 `request`/`resolved`、`Remembered` 与 `Decision`；补充 timer 清理/重复调用/归属不符/一次性断言（部分可由既有 `aitools_test` 覆盖，但需真实跑起来）。
   - `internal/agent/tool_test.go:57-74` 使用忙等 `for wg.Load() > 0 {}` 且 `errs` 缓冲按每 goroutine 1 条设置，若出现错误可能因每 goroutine 最多发 2 条导致阻塞；建议 `sync.WaitGroup` + 足够缓冲/收集错误。

3. **N-03 — Runtime 测试缺少 `Prompt`/`System` 与真实上游消息断言，未覆盖 B-01**
   - `internal/server/agent_runtime_test.go:30-69` 的 `fakeRuntime` 仅记录并断言 Kind/StepID/OrgID/UserID/MaxRounds/Thinking/Tools/Logf/Options，未断言 `Prompt`/`System`；`TestServerAgentRuntimeWithExecutorInjection`（`:80-117`）直接构造 `req`（`Prompt:"hi"`）调用 `serverAgentRuntime.Run`，绕过了 `aiChatAgentWith`，无法发现 B-01。
   - 建议：补 `fr.req.Prompt/System` 断言；增加 `aiChatAgentWith`→默认 runtime→mock 上游的 `messages`（system/user）断言；补充完整日志文本、真实 Runtime 错误 partial reasoning、`update_state` 仅 `JobID>0`、`pet_reactor`/`mail_advice` 身份与白名单等 T5 项，并真实执行。

4. **N-04 — `ApprovalOutcome.Decision` 对 `AllowSession` 返回值与设计契约不一致；adapter 有未使用字段**
   - `internal/server/approval_adapter.go:49-53` 在 `decision == aiApprovalAllowSession && req.SessionKey != ""` 时仍返回 `Decision: agent.DecisionApprove`（仅 `Remembered:true`）；设计 V4 `§4.2:152` 写「`Decision=Approve/AllowSession`」；`approval_adapter_test.go:50` 断言 `DecisionApprove`。
   - 当前 `tool_pipeline.go:96-99` 只判断 `Decision == DecisionDecline`，故当前无用户可见行为差异；但契约消费者若依赖 `DecisionAllowSession` 会误判。建议按契约返回 `DecisionAllowSession` 并同步测试，或在新设计/注释中明确只使用 `DecisionApprove + Remembered`。
   - `approval_adapter.go:16,19` 的 `ctx iris.Context`/`run *aiRunState` 字段当前未在 `RequestApproval` 内使用（生产构造传入但冗余）；可删除或注明预留，避免误导（不影响行为）。

5. **N-05 — interactive 管线 `post` 阶段当前不可达；`approver == nil` 对需要审批的工具静默跳过**
   - `internal/server/tool_pipeline.go:102-105` 的 `execute` stage 写结果后直接 `return nil`，未调用 `next`，因此注册在后的 `post`（`:106-108`）永远不会执行；当前 `post` 为 no-op，行为等价，但设计 §4.1:112/§5.1:260 将 `post` 作为观测阶段预留，后续接入会失效。建议 execute 后调用 `next(ctx)`（或将 post 明确移除/调整设计）。
   - `internal/server/tool_pipeline.go:81` 当 `state.needApproval && approver == nil` 时直接 `next(ctx)` 继续执行写工具；`runToolWithApproval` 生产始终传入非 nil adapter（`ai.go:1200-1205` 附近），当前不是生产路径，但违背“需审批工具不可因缺 approver 而跳过”的 fail-closed 原则；建议 `approver == nil` 时返回管线错误或写拒绝结果。

6. **N-06 — static `execPipelineTool` 对 `Run` error 与 `outcome.Err` 同时非 nil 时优先级未按 V4 文字实现**
   - `internal/server/pipeline.go:108-115`：`if err := toolPipeline.Run(...); err != nil { return nil, err }`；V4 `§5.1:253` 规定 static 在 `Run` error 非 nil 且 `outcome.Err==nil` 时返回该 error，否则返回 `(outcome.Result, outcome.Err)`。当前 static stage 不会返回非 nil `Run` error（均短路写 `outcome.Err` 并返回 nil），故实际行为无差异；建议按设计统一错误优先级并在测试中覆盖 fake stage error 分支。

7. **N-07 — Manifest/治理元数据与测试报告一致性**
   - `MANIFEST.md:19` 仍为 `Manifest Version：V1`（内容已是 V5/V4 设计）；`DEL-168` 当前 `NOT_CREATED`（本报告创建后应由 Maintainer 登记）；`MANIFEST.md:40-41` 阶段门禁“设计审查”存在重复行；`STAGES.md` 已更新为本阶段 `IMPLEMENTING`（属治理范围）。建议 Maintainer 统一版本/门禁行并登记 `DEL-168`，同时修正 `TEST_REPORT_AGENT_RUNTIME.md` 与真实复跑结果不一致的记录（B-02）。

---

## 结论与验收建议

- **整体结论**：**FAIL**。
  - **B-01**：`aiChatAgentWith` 的 `RunRequest` 遗漏 `Prompt`/`System`（`aijob_agent.go:176-189`），导致 pipeline llm（带工具）、pet_reactor、mail_advice 的模型用户提示为空、system 被默认角色替代，属于明确的功能/兼容回归，不能验收。
  - **B-02**：当前 `internal/server/tool_pipeline_test.go:32` 编译错误使全量测试、`-race` 子集与 `go vet` 失败，`TEST_REPORT_AGENT_RUNTIME.md:18-20` 的 PASS 结论不可复现，T2~T6/T8 验收证据不足；`go build` 虽通过，但不足以验证行为等价。
- **验收建议**：**暂不验收、不合入**。要求 Implementer 完成：
  1. 修复 B-01 并在 `agent_runtime_test.go`/集成测试中补充 `Prompt`/`System` 与上游 `messages` 断言；
  2. 修复 B-02（清理 `tool_pipeline_test.go:32` 未使用变量），真实重跑用户指定全量测试、`-race`、`go build`、`go vet` 与烟测，更新 `TEST_REPORT_AGENT_RUNTIME.md` 与实际一致；
  3. 清理 N-01 的 `internal/server/acme/alice/a.md` 测试产物并修正测试隔离/断言；同时修复 N-02/N-03 的测试覆盖缺陷（建议一并处理 N-04~N-07）；
  4. 重新提交实施报告/测试报告并请求第 2 轮独立实施审查；修复前不得进入用户验收或提交授权。
- **声明**：本次仅静态审查与只读复跑（`go test`、`-race`、`go build`、`go vet`、`go list`、`git status/diff`；因编译失败未产生新的测试文件写入，已有未跟踪产物 `internal/server/acme/alice/a.md` 属于既有工作区状态，未由本次审查修改），未运行/修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件 `IMPLEMENTATION_REVIEW_AGENT_RUNTIME.md`。本审查结论不代表用户验收、批准或提交/发布授权。
