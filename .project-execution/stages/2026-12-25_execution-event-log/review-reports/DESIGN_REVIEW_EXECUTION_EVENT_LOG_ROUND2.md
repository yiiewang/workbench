# 事件与执行日志底座（P0-S2）详细设计 V2 独立复审报告（第 2 轮）

## 首屏摘要（面向人）

- **一句话结论**：V2 已实质关闭第 1 轮 **B-03（Pipeline `onStep`/`reconcile`）**、**B-05（`Server.execEvents`/`newWithDeps` 装配）**，并补齐 B-01 的 Store/Service 接口与 B-04 的事件表达规则；但仍有 **3 项 BLOCKING 残留（B-01、B-02、B-04）**：`StartExecution` 未定义调用方零值字段的默认归一（`EventFormat=0` 会使 `Messages` 返回 `ErrUnsupportedEventFormat`）；Chat 的 `CreateAIRun` 失败早退并不经过现有 defer，且最终 `assistant.message` 取累计 `run.content` 会在工具轮产生重复内容；T5 将 `DeriveMessages`（含最终 assistant 消息）与“发往上游的 payload messages”逐项比较，但最终 assistant 响应不在任何上游 payload 中。**整体结论 FAIL**，仍不可进入用户批准与实施授权。
- **当前状态**：`DEL-122` 第 2 轮独立设计复审完成；`DEL-120` V2、`MANIFEST` V3 已读；设计未实施；本次仅静态只读核对，未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。
- **用户需要做什么**：要求设计者修订 `DEL-120` V3，关闭 **B-01/B-02/B-04 残留**（并处理 N-06/N-07/N-08）后重新提交独立设计审查；在阻断项关闭前不要批准/授权实施。
- **关键要点**：
  1. **B-01 部分关闭**：V2 已新增 `Store.GetExecution`、`Service/NewService(enabled)`、`Messages` 的 `event_format` 校验与禁用语义、`Finish` degraded 仍尝试终态（`:137-164,207`）；但 `StartExecution`/`CreateExecution` 未规定 `Execution.Status`、`EventFormat`、`InputJSON` 的默认值，而 §5.2 `:241`/§5.3 `:281` 调用方字面量省略这些字段（零值 `EventFormat=0`），按 §4.2/§5.1 的 `Messages` 校验会直接返回 `ErrUnsupportedEventFormat`；
  2. **B-02 部分关闭**：V2 明确了 `user.message`（`lastUserContent`）、工具轮 `assistant.message`/`tool.call`/`tool.result`、审批 payload、`runCtx` 携带 recorder、`req.Pet` source、统一终态 defer（`:239-273`）；但 `handleAIChat` 现有 defer block 位于 `internal/server/aichat.go:90-98`，**在 `CreateAIRun`（`:79-82`）之后**，`CreateAIRun` 失败 early return 不会经过该 defer（`:244` 断言不成立）；若按 `:251` 把 defer 移到 `CreateAIRun` 前，`runStatus/runErrMsg`（`:86`）尚未声明且 `run.flush`/`auditRunFinish` 在 CreateAIRun 失败时的既有行为会改变；另外最终 `assistant.message` 取 `run.content.String()`，而 `run.content` 在工具轮也累加 delta（`:200-201`），会在工具轮有 content 时与工具轮 `assistant.message` 重复；
  3. **B-04 部分关闭**：V2 已把 `assistant.message.toolCalls` 设为唯一模型可见表达，取消 `tool.call` 生成消息并统一 `step.finished{status:"failed"}`（`:172-183,198-205`）；但 T5 `:207,253` 把 `DeriveMessages`（含最终 `assistant.message` 与 `tool.result`）与“stub 网关捕获发往上游的 payload 中 `messages`”逐项比较——最终 assistant 响应由 stub 返回、不会再出现在任何发往上游的 payload 中（无工具单轮只有 user 请求）；且最终 `assistant.message` 使用累计 `run.content`（B-02），`runAIChatToolRound` 的 `tool.call` 循环使用未 sanitize 的 `res.ToolCalls` 而 `assistant.message` 使用 `sanitizeToolCalls`（`:246-247` 与 `aichat.go:520-522`），T5 规则仍不可唯一判定；
  4. **B-03 已关闭**：§2/§5.3 使用 `internal/pipeline/pipeline.go:553-568` 已有 `onStep` 快照 + `:543-728` 最终 `results` 对账设计覆盖 when/if skip、if 求值失败、失败即停 pending→skipped、重试 attempt；`step.failed` 已取消并统一为 `step.finished{status:"failed"}`；`runPipeline` 顶部声明 `var runErr error; var results []pipeline.StepResult` + defer（`:282-292`）覆盖 `CreatePipelineRun` 失败早退；仅需实施时明确把 `results, runErr := runner.Run` 改为赋值、补 `executionIDFromContext` helper（见 N-07）；
  5. **B-05 已关闭**：`Server.execEvents *events.Service` 经 `newWithDeps` 构造（`:214-223`），legacy/`NewFromApp`/`&Server{}` nil-safe（`:224,319`），`execution_log.enabled=false` 返回 nil/零写入（`:223`），并明确 S2 不注册 `core.App`、延期至 S4/P1（`:45,234`）；与 S1 `Server` 手工装配无冲突。
- **未决问题 / 风险**：N-06（`Events` 默认字段/`Recorder.finished` 字段/`ListEvents limit=0` 语义）、N-07（B-03 文档细节：`executionIDFromContext` 未定义、`results, runErr :=` 需显式改为 `=`、onStep 在 Runner 锁内同步写 DB 的延迟）、N-08（`source`/`trigger` 边界与 `execRunJob`/`execAIJob` 的包装顺序）。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-122` |
| Stage | `2026-12-25_execution-event-log` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-25 |
| 文档类型 | `DESIGN_REVIEW`（第 2 轮复审） |
| 审查对象 | `DEL-120` 事件与执行日志底座详细设计 V2 |
| 前序审查 | `DEL-121`（第 1 轮，FAIL：B-01~B-05 + N-01~N-05） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer，未参与 P0-S2 设计、实施或修订；仅依据只读设计/治理文档、S1 基线、上游架构与现状源码独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或实施授权。 |
| 本轮结论 | **FAIL**（3 项 BLOCKING 残留：B-01、B-02、B-04；N-06~N-08 为 NON-BLOCKING） |

---

## 审查对象与版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-25_execution-event-log/MANIFEST.md` | V3 |
| 受审详细设计 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_execution-event-log/design/DESIGN_EXECUTION_EVENT_LOG.md` | `DEL-120` V2 / SUBMITTED |
| 第 1 轮审查 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_execution-event-log/review-reports/DESIGN_REVIEW_EXECUTION_EVENT_LOG.md` | `DEL-121` V1 / VERIFIED |
| 源码基线 | git `HEAD` = `1f64d19`（与设计证据仓库一致）；只读核对 | 只读 |
| 重点核对源码 | `internal/server/{aichat.go,ai.go,pipeline.go,pipeline_http.go,aitools.go,aijob_exec.go,aijob_trigger.go,server.go,app.go}`、`internal/pipeline/pipeline.go`、`internal/db/{db.go,migrate.go,e2e_schema_digest.go,e2e_schema_digest_test.go,e2e_bootstrap.go,e2e_init_guard.go,migration_baseline_test.go,ai_runs.go,pipeline_runs.go}`、`internal/config/config.go`、`config.yaml`、迁移 `000004/000005/000030/000031` | 只读 |

---

## 方法与限制

1. **逐项复审**：对照 `DEL-121` B-01~B-05/N-01~N-05 与 V2 章节/行号，核对真实源码调用链、类型/字段和生命周期位置。
2. **只读检查**：仅 Read/Grep 及只读 shell（`grep`/`sed`/`ls`/`git log`/`git rev-parse`）；未运行测试/构建/vet（设计未实施），未修改任何文件。
3. **限制**：设计尚未实施；结论针对 V2 文本可实现性、行为等价与验收可验证性；未验证未来运行时结果。

---

## 第 1 轮 B-01~B-05 关闭核对

### 汇总

| 编号 | 第 1 轮问题 | V2 结论 | 关键证据（V2 设计 / 源码） |
|---|---|---|---|
| B-01 | Store 缺 `GetExecution`/`Service`/`enabled`/`Messages` 格式校验 | **部分关闭（BLOCKING 残留）** | V2 `:137-164,207` 已补；但 `:159,241,281` 未定义 `Status/EventFormat/InputJSON` 默认值；`internal/db/ai_runs.go:40-45` / schema `:65-82` |
| B-02 | Chat 接线与消息/终态生命周期不匹配 | **部分关闭（BLOCKING 残留）** | V2 `:239-273` 细化；`aichat.go:74-98,200-201,518-535` 实际 defer 在 `CreateAIRun` 之后、`run.content` 累计全轮 |
| B-03 | Pipeline `exec` 无法覆盖 skip/重试、`step.failed` 矛盾 | **已关闭**（附 N-07） | V2 `:275-302`；`internal/pipeline/pipeline.go:543-568,573-728,730-758`；`internal/server/pipeline.go:325-440` |
| B-04 | `deriveMessages` `tool.call` 矛盾、payload 不一致、T5 不可判定 | **部分关闭（BLOCKING 残留）** | V2 `:166-183,198-207,253`；`aichat.go:518-535`；`ai.go:208-225`；T5 payload 比较问题 |
| B-05 | `events.Service` 与 S1 Core/`Server` 装配未定义 | **已关闭** | V2 `:45,211-234,319`；`internal/server/server.go:29-71`；`internal/server/app.go:91-134` |

### B-01 核对：部分关闭（BLOCKING 残留）

**已关闭部分**：
- `Store` 增加 `GetExecution` 并定义 `ErrExecutionNotFound`（V2 `:137-143`）；`Service` 定义 `NewService(store, enabled)`、`Enabled()`、`Messages`、`GetExecution`（`:145-150`）；禁用语义明确（`:158`：`StartExecution` 返回 `(nil,nil)`、`Messages/GetExecution` 返回 `ErrDisabled`、零 DB 操作）；
- `Messages` 明确 `GetExecution` → `EventFormat != 1` 返回 `ErrUnsupportedEventFormat` → `ListEvents` → `DeriveMessages`（`:162`）；`StartExecution` 写 execution + `execution.started`、失败置 failed 并返回错误（`:159`）；`Finish` degraded 仍尝试终态并写 `execution.finished`（`:161`）；`Recorder` 持锁串行（`:152,160`）；
- `*db.DB` 实现 `events.Store`、包依赖方向明确（`:213`），无同名方法冲突（核对 `internal/db` 无 `CreateExecution/GetExecution/AppendEvent/FinishExecution/ListEvents` 既有方法）。

**残留阻断（默认值语义缺口）**：
- `Execution` 结构包含 `Status`、`EventFormat int`、`InputJSON/OutputJSON []byte`（`:117-125`），schema `status TEXT NOT NULL`、`event_format INTEGER NOT NULL DEFAULT 1`、`input_json TEXT NOT NULL DEFAULT '{}'`（`:71,76,79`）；
- V2 调用方构造 `events.Execution` 时均未设置 `Status`/`EventFormat`/`InputJSON`：
  - Chat `:241`：`events.Execution{OrgID:..., UserID:..., Kind:"agent", Source:..., Trigger:..., SessionID:..., RunID:..., InputJSON: marshal(...)}`（只设 InputJSON，未设 Status/EventFormat）；
  - Pipeline `:281`：`events.Execution{OrgID, UserID, Kind:"workflow", Source, Trigger, RunID, ParentExecutionID, InputJSON}`（未设 Status/EventFormat）；
- `StartExecution` `:159` 只写 `store.CreateExecution`，没有说归一化零值；`Store.CreateExecution` 的 SQL 未给（可能按字段插入或省略字段）。若按结构值插入，`EventFormat=0`，随后 `Messages` 按 `:162` 返回 `ErrUnsupportedEventFormat`；`Status=""` 也不是合法 `running`；schema 的 `DEFAULT 1` 只在 SQL 省略该列时生效，设计未约定。
- **影响**：所有通过 Chat/Pipeline 创建的 execution 都可能被 `Messages` 判为不支持格式；T3/T5/T7 与后续读路径直接失败；`status` 字段语义不确定。
- **建议**：在 `StartExecution` 或 `Store.CreateExecution` 明确默认归一（空 `Status`→`"running"`、`EventFormat==0`→`1`、`InputJSON==nil`→`{}`），并在 `CreateExecution` SQL 中显式写入或绑定默认；T4 增加“调用方零值 EventFormat/Status → GetExecution 后为 1/running 且 Messages 成功”的断言。

### B-02 核对：部分关闭（BLOCKING 残留）

**已关闭部分**：
- V2 `:239-243`：Chat `run` 创建后、`CreateAIRun` 前启动 execution；`source/trigger` 按 `req.Pet` 映射 `pet/pet_chat`；`user.message` 取 `lastUserContent(req.Messages)`（源码 `ai.go:137-144` 为最后一条非空 user 消息）；`run.execRecorder = rec`，`runCtx = withExecutionRecorder(runCtx, rec)` 且重设 `ctx.Values().Set(aiRunCtxKey, runCtx)` 与现有 `aiToolRunCtx`（`ai.go:120-127`）取用方式一致；`gw.ID` 字段存在（`config.go:249-258`）；
- `runAIChatToolRound`（`:245-248`）与真实 `aichat.go:518-535` 对齐：先 `msgs = append(assistant{ToolCalls: sanitizeToolCalls(res.ToolCalls)})`，写 `assistant.message{content: res.Content, toolCalls: ...}`，每个 call 写 `tool.call`，结果后写 `tool.result`；保留 `emitRunEvent` 原 SSE 调用；
- 审批（`:249`）对应 `runToolWithApproval`（`ai.go:1191-1268`）真实 payload 字段：`approval_request{id,name,arguments,rememberable}`、`approval_resolved{id,outcome,remembered?}`；
- `streamAIChatRefine`（`:250`）最终稿在 `run.content` 累计（`aichat.go:609-615` 仅 final 写入），草稿不写事件；终态 defer（`:251-273`）明确 `flush("running")` 不触发 Finish、失败写 `assistant.attempt`、使用 `context.Background()` 3s 超时（不随 `runCtx` 取消而丢 Finish）、`cancelled` 保留未来取消接口；
- `cancelled` 当前现有 `runStatus` 只 `done/failed`（`aichat.go:86,126,249`），V2 明确映射 failed、保留 cancelled（`:266,272`），与现状一致。

**残留阻断**：
1. **`CreateAIRun` 早退不经过现有 defer**：实际 `aichat.go:74` 创建 `run`，`:79-82` `CreateAIRun` 失败立即 `return`；现有 `runStatus/runErrMsg` 与 defer 在 `:86-98`（**CreateAIRun 之后**）。V2 `:244` 写“`CreateAIRun` 失败：现有 early return 走统一 defer，`Finish(failed)`”与源码不符；V2 `:251` 又要求“改造现有 defer block，需在所有 early return 之前注册，且位于 run 创建后”，若把现有 defer 移到 `CreateAIRun` 前，则 `runStatus`/`runErrMsg` 声明（`:86`）也要前移，且 `run.flush` 会调用 `SaveAIRun`（`internal/db/ai_runs.go:40-45` 的 `UPDATE ... WHERE id...`；未创建行时更新 0 行）和 `auditRunFinish`，改变 `CreateAIRun` 失败时的既有审计/落库行为；若不移动，新 execution 会留在 running 无 Finish；
   - **建议**：保留现有 `run.flush` defer 位置；在 `run` 创建后、`CreateAIRun` 前单独注册“仅 recorder 终态”的 defer，或在 `CreateAIRun` 错误分支显式 `rec.Finish(bgCtx,"failed",..., "create ai run failed")`（并避免重复 Finish）；明确 `runStatus/runErrMsg` 变量作用域。
2. **最终 `assistant.message` 使用累计 `run.content` 会重复工具轮内容**：`aichat.go:200-201` 在 `forwardAIStream` 回调中把**每一轮**（包括工具调用轮）的 delta 写入 `run.content`；`runAIChatToolRound` 又写 `assistant.message{content: res.Content, toolCalls}`（`:246`）。V2 `:259` 在 done 时写 `assistant.message{content: run.content.String()}`；如果工具轮 `res.Content` 非空，最终消息会把工具轮内容再次拼入，且与最终模型 round 的实际 assistant 文本不一致（模型 payload 中工具轮是 assistant `${res.Content}+tool_calls`，最终轮才是最终文本）。
   - **建议**：记录最终轮 assistant 文本（或单独 `finalContent`；或仅在最终 round 累加），最终 `assistant.message` 使用最终轮内容而非全轮累计；`run.content` 仍保留作旧 `ai_runs.result` 不变。
3. **`tool.call` 与 `assistant.message` 参数可能不一致（细节，建议纳入 B-04/实现说明）**：`runAIChatToolRound` 实际 `aiMessage.ToolCalls` 使用 `sanitizeToolCalls(res.ToolCalls)`（`aichat.go:520`，将非法 arguments 置 `{}`，`ai.go:722-731`），而 `for _, call := range res.ToolCalls` 逐个 `emitRunEvent`/执行（`:521-533`）；V2 `:247` `tool.call` 若取 `call.Function.Arguments` 会保留未 sanitize 的非法参数，与 `assistant.message.toolCalls` 不一致；可将 `tool.call` 改用 sanitized 副本的 `call` 或明确其记录原值。

### B-03 核对：已关闭（附 N-07 文档细节）

- V2 `:275-302` 使用现有 `pipeline.Runner` 的 `onStep`（`internal/pipeline/pipeline.go:519-568`）与 `Runner.Run` 返回值（`:543-728`）：
  - `when`/`if` skip 在 Runner 内直接设置 `results[idx].Status="skipped"` 并 `update`（`:573-615`），`onStep` 快照会观察到 skipped；
  - `if` 求值失败设置 `Status="failed"` + Error 并 `update`（`:600-610`），可生成 `step.finished{status:"failed"}`；
  - 失败即停后 pending→skipped 在 `:706-722` 通过 `update` 回调，可生成 `step.skipped`；
  - 重试 `execWithRetry` 每次 `onAttempt(attempt+1,total,...)` 更新 `running{Attempt,Attempts}`（`:640-645,730-758`），tracker 可按 attempt 增大生成多次 `step.started{attempt,attempts}`，最终结果 `Attempt:used, Attempts:attempts` 生成 `step.finished{attempt,attempts,...}`；
  - `reconcile(results)` 处理 `Runner.Run` 返回后仍无终态的步骤；`step.failed` 已从目录取消，统一 `step.finished{status:"failed"}`（`:178-183,297-301`）；
  - `runPipeline` 顶部 `var runErr error; var results []pipeline.StepResult` + `defer`（`:282-292`）覆盖 `CreatePipelineRun` 失败早退（`:291`）；`workCtx := withExecutionRecorder(ctx, rec)` 传入 `runner.Run`（`:292`），步骤 `stepCtx` 经 `withToolContext`（`internal/server/pipeline.go:43-67`）带着 `execRunPipeline` 的 `aiToolRunCtx` 供嵌套 parent 读取；
  - `internal/pipeline` 不改（设计 `:41,338`），`pipelineLive.update` 与 `pipeline_runs.save` 保留（`:293,318`）。
- **N-07 非阻断细节**：V2 `:280` 使用 `executionIDFromContext(ctx)`，但 `:229` 只定义 `executionRecorderFromContext`；应补该 helper（或从 recorder 取 `ExecutionID()`）；实施时须把现有 `internal/server/pipeline.go:409` 的 `results, runErr := runner.Run(...)` 改为前置声明的 `results, runErr = runner.Run(...)`，并把 `CreatePipelineRun` 失败早退改为给 `runErr` 赋值（设计 `:282,291` 已提出但需在实施蓝图中明确 `=`）；`tracker.observe` 在 `Runner` 的 `onStep` 内调用（`pipeline.go:561-567` 持 Runner 自身 `mu`），同步 `Recorder.Emit` 会延长锁持有时间（性能风险，见 N-08）。

### B-04 核对：部分关闭（BLOCKING 残留）

**已关闭部分**：
- 事件目录唯一化（V2 `:166-183`）：`assistant.message{content, toolCalls?:[{id,name,arguments}]}` 为模型可见 assistant 轮；`tool.call` 仅执行事实（`:174` 非模型可见）；`tool.result{id,name,result}` 为 role=tool；`approval.*`、`step.*`、`execution.*` 非模型可见；明确无 `step.failed`；
- `deriveMessages` 规则（`:185-205`）：`tool.call` 不产生消息；`tool.result` → role=tool、`Content=canonicalJSON(result)`（对应 `aichat.go:529-533` 的 `string(resultJSON)`）；`assistant.message` 携带完整 `toolCalls`；`ToolCall{ID,Name,Arguments string}` 对应 `aiToolCall.Function.name/arguments`；未知 kind ignorable 规则/seq 检查明确；`Messages` 经 `GetExecution` 校验格式（B-01 已补）。

**残留阻断**：
1. **T5 比较目标与真实上游 payload 不一致**：V2 `:207,253` 要求“stub 网关捕获发往上游的 payload 中 `messages`，过滤 system 且取本轮新增部分后与 `DeriveMessages` 逐项比较（role/content/toolCalls/toolCallID）”，且 `DeriveMessages` 包含最终 `assistant.message`（`:201,253` 事件序列 `...→assistant.message(final)→execution.finished`）。实际 `handleAIChat` 中 `buildAIChatPayload`（`aichat.go:396-463`）只把**请求侧 messages**发给上游；最终 assistant 回答是上游响应经 `forwardAIStream` 流式返回（`aichat.go:200-201,229-253`），**不会出现在任何发往上游的 payload 中**；无工具单轮时 stub 捕获的 payload 只有请求侧 user/history（无最终 assistant）；工具调用场景第二轮 payload 只有 user、assistant(toolCalls)、tool(result)，仍无最终 assistant。按 T5 文本无法逐项等于 `DeriveMessages`（包含最终 assistant）；
   - **建议**：把 T5 拆成两项明确断言：(a) 请求侧 payload（过滤 system/历史后）与 `DeriveMessages` 的子序列（user + 工具 `assistant.message` + `tool.result`）逐项相等；(b) 最终 `assistant.message` 与 stub 返回的最终响应文本独立断言（或由 stub 记录“请求消息 + 自身响应消息”合并序列）；明确 `tool.result` 的 `canonicalJSON` 精确定义为与 `json.Marshal(result)` 字节一致（`aichat.go:531-533` 使用 `resultJSON,_ := json.Marshal(result)`）；
2. **最终 assistant 内容来源（与 B-02 共享）**：`run.content.String()` 累计多轮内容（`aichat.go:200-201`），在工具调用轮有 content 时与 V2 `:246` 已写入的 `assistant.message{res.Content}` 重复；`DeriveMessages` 会得到两条含重复文本的 assistant 消息，而模型实际消息序列不重复；
3. **tool.call 参数与 sanitized assistant.toolCalls 不一致**（同 B-02 第 3 点）：`res.ToolCalls` 与 `sanitizeToolCalls(res.ToolCalls)`（`aichat.go:520`、`ai.go:722-731`）可能对非法 arguments 产生不同值；
4. **测试缺口**：T5 未覆盖多工具调用时 `assistant.message` 只有一条带多 `toolCalls` + 多个 `tool.result`（V2 T3 有单测但 T5 未明确断言）；未覆盖工具轮 `assistant.message` 的 `res.Content` 与最终 content 区分；需补上述断言。

### B-05 核对：已关闭

- V2 `:211-234` 明确 `internal/db/execution_events.go` 在 `*db.DB` 实现 `events.Store`，`internal/db` import `internal/events`，`events` 保持零内部依赖（无环）；`events` 不 import `db`；`db` 现有包无同名方法冲突（已 grep 核对）；
- `Server` 增加 `execEvents *events.Service`；`newWithDeps(deps)` 依据 `deps.Cfg.ExecutionLog.IsEnabled() && deps.DB != nil` 构造 `events.NewService(deps.DB, true)`；关闭时 nil（零写入/不构造 Service）（`:214-223`）；`newWithDeps` 为 S1 `New`/`NewAssembleOnly`/`NewFromApp` 共用路径（`internal/server/app.go:91-134`）；
- `&Server{}` struct literal 路径 `execEvents==nil`，helper nil-safe；`execution_log.enabled=false` 时 `execEvents==nil`，不依赖 DB；S2 明确不注册 `core.App`，延期到 S4/P1（`:45,234`），与 S1 兼容；
- 需实施时记得将 `ExecutionLogConfig` 加入 `Config`/`DefaultConfig`/`mergeConfig`/`config.yaml`（V2 §6 `:333`）；设计模式与现有 `EmailAdviceConfig` 一致，可行。

---

## 前序 N-01~N-05 复核

| 编号 | 第 1 轮问题 | V2 处理 | 结论 |
|---|---|---|---|
| N-01 | `source`/`trigger` 映射、pet/mail_advice、job 优先级 | V2 §5.4 `:304-314` 给出表：chat/pet、api、tool、job/cron、parent；mail_advice 明确不写；`execRunJob`/`execAIJob` 需按表包装 | **基本关闭**；`execRunJob` 经 `RunJobNow`→`execAIJob` 的 trigger 细化见 N-08 |
| N-02 | `Recorder` 降级/错误/终态语义 | V2 `:158-164` 明确禁用、StartExecution 失败置 failed、Emit degraded 短路、Finish degraded 仍尝试一次、Finish 后 ErrRecorderFinished、错误哨兵 | **已关闭**；`Recorder` 结构体未列出 `finished` 字段（仅文档字段 `:152`），实施时补（N-06） |
| N-03 | E2E 摘要更新清单遗漏 | V2 §7 `:340-351` 已显式列 `ConfusableSchemaHexTextSHA256`、测试注释/FixedVector、`migration_baseline_test.go` 新表/关键列、`E2EMigrationsFinalVersion=32`、`e2eExpectedMigrationNames`、`E2EExpectedSchemaSHA256`、`ExpectedMigrationSchemaEntries=64/UpFiles=32` 与重算步骤 | **已关闭** |
| N-04 | 同步影子写性能/默认开启影响 | V2 `:381,383` 承认风险，settled 事件、可关闭、失败 warn；但 `onStep` 回调在 Runner 锁内同步写 DB、默认 true 对既有测试/生产延迟未量化 | **部分处理，仍为 NON-BLOCKING（N-08）** |
| N-05 | 字段/边界精度 | V2 `:71-76,203,272` 明确 `run_id`（agent=ai_runs.id、workflow=pipeline_runs.id、job 经 job_runs.pipeline_run_id）、`user.message` 最后一条 user、`cancelled` 未来保留；仍可明确 `FinishExecution` 重复终态的 updated_at 语义（T2 已规定不变更 finished_at） | **基本关闭**（细节见 N-06/N-08） |

---

## 新发现问题（均为 NON-BLOCKING）

| 编号 | 级别 | 主题 | 主要证据 |
|---|---|---|---|
| N-06 | NON-BLOCKING | `StartExecution`/`CreateExecution` 默认值与 `Recorder.finished` 字段、`ListEvents(...,limit=0)` 语义未完全落文 | V2 `:117-125,145-164`；§5.2 `:241`、§5.3 `:281` |
| N-07 | NON-BLOCKING | B-03 文档细节：`executionIDFromContext` 未列 helper；`results, runErr := runner.Run` 改 `=` 未显式写；`CreatePipelineRun` 早退赋值 `runErr`、`onStep` 同步 DB 写在 Runner 锁内 | V2 `:229,280-292,293`；`internal/server/pipeline.go:409`、`internal/pipeline/pipeline.go:561-567` |
| N-08 | NON-BLOCKING | `source/trigger` 包装顺序（`execRunJob`→`RunJobNow`→`execAIJob` 的 job/tool 触发）、`mail_advice` 保留、`onStep`/同步写性能、现有测试默认新表写入 | V2 `:279,304-314,381`；`aitools.go:1604-1627`；`aijob_exec.go:35-102`；`db.go:148-152` |

#### N-06 — 默认字段/结构细节

- **证据**：V2 `Execution` 有 `EventFormat int` 但 §5.2 `:241`/§5.3 `:281` 构造字面量未设 `Status`/`EventFormat`；`Recorder` 字段草图 `:152` 没有 `finished bool`，但 `:161` 要求 `Finish` 后 `Emit` 返回 `ErrRecorderFinished`；`:162` `ListEvents(executionID,0,0)` 未说明 `limit=0` 是否表示不限。
- **影响**：实现时易产生 B-01 残留的零值 `EventFormat`、无法实现 `Finish` 后拒绝 Emit、分页语义歧义。
- **建议**：明确默认归一（也见 B-01）、补 `Recorder` `finished` 字段与状态转换、定义 `ListEvents` `limit<=0` 语义并纳入 T2。

#### N-07 — B-03 实现细节

- **证据**：V2 `:280` `executionIDFromContext` 与 `:229` 提供的 `executionRecorderFromContext` 名称不一致；V2 `:282` 声明 `var runErr error; var results []pipeline.StepResult`，但未明示将现有 `internal/server/pipeline.go:409` 的 `:=` 改为 `=`；`CreatePipelineRun` 失败路径现有 `return nil, fmt.Errorf(...)` 需改为给 `runErr` 赋值并返回，`:291` 仅文字说明；`:293` `onStep` 回调内 `tracker.observe` 同步 `Recorder.Emit` 在 `Runner` `update` 持 `mu` 时执行（`internal/pipeline/pipeline.go:561-567`），会增加锁持有时间。
- **影响**：若 `:=` 未改，defer 捕获的 `results/runErr` 恒为零值，`Finish` 摘要/状态错误；若 `executionIDFromContext` 未实现，嵌套 parent 取不到；“锁内同步 DB 写”增加并行步骤阻塞风险（但非死锁）。
- **建议**：在设计 `:292` 明确 `results, runErr = runner.Run(...)` 与 `CreatePipelineRun` 失败赋值；定义 `executionIDFromContext`（或直接 `executionRecorderFromContext(ctx).ExecutionID()`）；考虑 `onStep` 仅记录内存 pending 事件、在 `runPipeline` 协程外/批量落库，或明确接受同步写延迟。

#### N-08 — 来源/性能与测试扰动

- **证据**：V2 §5.3 `:279` 列 `execRunPipeline → ("tool","tool")`、`execRunJob`/`execAIJob` → `("job","job")`，但 `execRunJob`（`aitools.go:1604-1627`）调用 `RunJobNow`→`execAIJob`（`aijob_exec.go:35-102`），同一 ctx 上可能先后包装 tool/job，需明确保留 parent rec 且 source 最终按表（job）；`execAIJob` 的 `trigger`（manual/cron）需映射为 `job/cron`（V2 表 `:312` 写 cron）；同步影子写默认 true 会使既有测试/生产 DB 多写新表（`db.go:148-152` 单连接），`:381` 已接受风险但无量化。
- **建议**：明确 source/trigger 设置顺序（建议在最终 `execAIJob` 处按 trigger 覆盖 source/trigger，保留 ctx 中 parent recorder）；在 `config` 测试/服务测试中提供可关闭开关；补充延迟/失败隔离的可接受阈值或明确风险接受。

---

## 结论与是否可进入用户批准/实施授权

- **整体结论**：**FAIL**（3 项 BLOCKING 残留：`B-01`、`B-02`、`B-04`；N-06~N-08 为 NON-BLOCKING；`B-03`、`B-05` 已关闭）。
  - **B-01 残留**：接口/Service/禁用/格式校验已补齐，但 `StartExecution`/`CreateExecution` 未定义调用方省略的 `Status`/`EventFormat`/`InputJSON` 默认值；按 V2 调用示例会写出 `event_format=0`，随后 `Messages` 返回 `ErrUnsupportedEventFormat`。
  - **B-02 残留**：`CreateAIRun` 失败发生在现有 defer（`aichat.go:79-98`）之前，V2 `:244` 的“走统一 defer”不成立；移动现有 defer 又会改变 `run.flush`/`auditRunFinish` 的既有失败行为/作用域；此外最终 `assistant.message` 取累计 `run.content` 会在工具轮有内容时重复，`tool.call` 未使用 sanitized 参数与 `assistant.message` 不一致。
  - **B-04 残留**：事件唯一表达和 `deriveMessages` 规则已清晰，但 T5 的逐项比较对象（发往上游 payload 的 messages）不包含最终 assistant 响应，无法与含 `assistant.message(final)` 的 `DeriveMessages` 相等；需重新定义 T5 拆分断言并把最终内容来源定稿。
- **是否可进入用户批准与实施授权**：**否（当前不可进入）**。建议设计者修订 `DEL-120` 为 V3，关闭 B-01/B-02/B-04 残留并纳入 N-06~N-08 澄清（同时保持 B-03/B-05 已关闭方案不变），更新 T3/T5/T6/T7 断言使其与实际调用链/payload 一一对应后，再提请第 3 轮独立设计审查；复审通过后再由用户决定批准与实施授权。**本审查结论不代表用户批准/验收/实施授权**。
- **声明**：本次仅静态审查与只读检查，未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。`MANIFEST.md` V3 中 `DEL-122` 仍为 `NOT_CREATED`，由 Maintainer 后续治理更新（本次不修改）。
