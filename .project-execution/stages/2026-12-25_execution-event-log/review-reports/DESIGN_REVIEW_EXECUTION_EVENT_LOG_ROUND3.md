# 事件与执行日志底座（P0-S2）详细设计 V3 独立复审报告（第 3 轮）

## 首屏摘要（面向人）

- **一句话结论**：V3 已实质关闭第 2 轮的 **B-04（事件表达唯一化 + T5 两段断言）** 与 **B-02 的主体（StartExecution 移到 CreateAIRun 成功后、finalAssistantContent 来源普通/自省最终轮）**，并保持 **B-03/B-05** 关闭；但仍残留 **2 项 BLOCKING（B-01、B-02）**：① `StartExecution` 校验要求 `Execution.ID` 非空，但 Chat/Pipeline 两处构造 `events.Execution` 均未设置 `ID`，按设计实现所有影子执行都会创建失败；② 工具轮改为遍历 `sanitizeToolCalls` 后的 `calls` 执行/发 SSE，与现有 `aichat.go:521` 遍历原始 `res.ToolCalls` 不一致，会改变非法 arguments 时的工具行为/SSE/审计；此外自省路径 `finalAssistantContent` 的传递机制未写明（N-09）。**整体结论 FAIL**，当前不可进入用户批准与实施授权。
- **当前状态**：`DEL-123` 第 3 轮独立设计复审完成；`DEL-120` V3、`MANIFEST` V4 已读；设计未实施；本次仅静态只读核对，未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。
- **用户需要做什么**：要求设计者修订 `DEL-120` V4 关闭 B-01/B-02 残留（并补 N-09/N-10 细节）后复审；在阻断项关闭前不要批准/授权实施。
- **关键要点**：
  1. **B-01 未完全关闭（BLOCKING）**：V3 §4.1 `:159-163` 规定 `ID` 非空（空返回错误）、`Status/EventFormat/InputJSON` 默认归一，T2/T4 也补了默认/校验断言；但 Chat `:248` 与 Pipeline `:288` 的 `events.Execution{...}` 字面量均未设置 `ID`，`Server.startExecution`（`:234,240`）与 `events.Service.StartExecution`（`:148,160`）也没有生成 ID 的约定，空 ID 将直接返回错误；
  2. **B-02 未完全关闭（BLOCKING）**：V3 把 `StartExecution` 移到 `CreateAIRun` 成功之后（`:246`），`CreateAIRun` 失败不产生 execution，且后续 early return 均落在现有 `runStatus` defer（`aichat.go:85-98`，实际 defer 在 `:90-98`）；但工具轮 `:253-254` 写 `calls := sanitizeToolCalls(res.ToolCalls)` 并要求“由 `calls` 遍历”，而现有 `aichat.go:520` 只在 `msgs` 追加时 sanitize、`:521` 实际遍历的是原始 `res.ToolCalls`（`execAITool` 对非法 JSON 参数返回错误，`aitools.go:663-668`；`sanitizeToolCalls` 将非法 arguments 改为 `"{}"`，`ai.go:722-731`），切换遍历会改变工具执行结果/SSE/审计，违反“旧行为不变”；若保持原始遍历，则 T5 `:368` 的“`tool.call` 参数与 sanitize 后一致”无法同时成立；
  3. **B-04 已关闭**：`assistant.message` 唯一携带 `toolCalls`、`tool.call` 不产生消息、`tool.result` → role=tool `canonicalJSON(result)` 规则明确（`:176-180,202-209`）；T5 拆成“工具轮后 `DeriveMessages` == 第 2 次上游 payload 非 system messages”与“全部事件 == 该序列 + 最终 `assistant{finalAssistantContent}`”两段可判定断言（`:211-214`），修复了第 2 轮最终 assistant 不在上游 payload 的问题；但 `canonicalJSON` 需明确定义为与 `json.Marshal(result)` 字节一致，且 `tool.call` sanitize 一致性与 B-02 兼容冲突需一并解决（N-09/N-10）；
  4. **B-03/B-05 保持关闭**：`onStep` 快照差分 + `reconcile` 覆盖 when/if skip、if 求值失败、失败即停、重试 attempt，`step.failed` 已取消，`runPipeline` defer 覆盖 `CreatePipelineRun` 失败；`execEvents` 经 `newWithDeps` 装配、legacy/`NewFromApp`/`&Server{}` nil-safe、关闭零写入、S2 不注册 `core.App` 的延期明确（`:211-241,275-319`）；仅保留 N-07/N-08 的文档/实现细节；
  5. **最终正文来源**：普通路径最终轮 `forwardAIStream` 返回的 `res.Content` 是本轮增量文本（`ai.go:1327-1328`、`aichat.go:200`），可在最终分支赋给 `finalAssistantContent`；自省路径在 `streamAIChatRefine` 最终轮 `res.Content`（`aichat.go:609-643`）也存在，但该方法当前只返回 `(opened bool, err error)`，需明确改为返回最终文本/写入 `run` 字段（N-09）。
- **未决问题 / 风险**：N-09（`finalAssistantContent` 自省传递机制/声明、`canonicalJSON` 精确定义、空最终回复、V3 `:259` 与 `:251` 的 defer 表述、`:398` 仍写“V2”）、N-10（B-03 `executionIDFromContext` 未定义、`results, runErr :=` 改 `=` 未明示、`onStep` 在 Runner 锁内同步写 DB 的性能、`execRunJob`/`execAIJob` source/trigger 包装）。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-123` |
| Stage | `2026-12-25_execution-event-log` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-25 |
| 文档类型 | `DESIGN_REVIEW`（第 3 轮复审） |
| 审查对象 | `DEL-120` 事件与执行日志底座详细设计 V3 |
| 前序审查 | `DEL-121`（第 1 轮，FAIL：B-01~B-05 + N-01~N-05）、`DEL-122`（第 2 轮，FAIL：B-03/B-05 关闭，残留 B-01/B-02/B-04） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer，未参与 P0-S2 设计、实施或修订；仅依据只读设计/治理文档、S1 基线、上游架构与现状源码独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或实施授权。 |
| 本轮结论 | **FAIL**（2 项 BLOCKING 残留：B-01、B-02；N-09/N-10 为 NON-BLOCKING） |

---

## 审查对象与版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-25_execution-event-log/MANIFEST.md` | V4 |
| 受审详细设计 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_execution-event-log/design/DESIGN_EXECUTION_EVENT_LOG.md` | `DEL-120` V3 / SUBMITTED |
| 第 2 轮审查 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_execution-event-log/review-reports/DESIGN_REVIEW_EXECUTION_EVENT_LOG_ROUND2.md` | `DEL-122` V1 / VERIFIED |
| 第 1 轮审查 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_execution-event-log/review-reports/DESIGN_REVIEW_EXECUTION_EVENT_LOG.md` | `DEL-121` V1 / VERIFIED |
| 源码基线 | git `HEAD` = `1f64d19`；只读核对 | 只读 |
| 重点核对源码 | `internal/server/{aichat.go,ai.go,pipeline.go,pipeline_http.go,aitools.go,aijob_exec.go,aijob_trigger.go,server.go,app.go}`、`internal/pipeline/pipeline.go`、`internal/db/{db.go,migrate.go,e2e_schema_digest.go,e2e_schema_digest_test.go,e2e_bootstrap.go,e2e_init_guard.go,migration_baseline_test.go,ai_runs.go,pipeline_runs.go}`、`internal/config/config.go`、`config.yaml`、迁移 `000004/000005/000030/000031` | 只读 |

---

## 方法与限制

1. **逐项核对**：对照 `DEL-121`/`DEL-122` 的 B-01~B-05、N-01~N-05 与 V3 章节/行号，核对 V3 新增声明与真实源码调用链、事件顺序、payload 字段和生命周期位置。
2. **只读检查**：仅 Read/Grep 及只读 shell（`grep`/`sed`/`ls`/`git log`/`git rev-parse`）；未运行测试/构建/vet（设计未实施），未修改任何文件。
3. **限制**：设计尚未实施；结论针对 V3 文本可实现性、行为等价与验收可验证性；未验证未来运行时结果。

---

## 第 2 轮残留 B-01/B-02/B-04 关闭核对

### 汇总

| 编号 | 第 2 轮残留 | V3 结论 | 关键证据（V3 设计 / 源码） |
|---|---|---|---|
| B-01 | `StartExecution`/`CreateExecution` 默认值与校验 | **未完全关闭（BLOCKING）** | V3 `:159-163` 要求 ID 非空；但 `:248,288` 调用方字面量均无 `ID`；T4 `:367` 断言空 ID 报错 |
| B-02 | Chat 接线/终态/内容来源/工具轮行为 | **未完全关闭（BLOCKING）** | V3 `:246-256`；`aichat.go:520-533` 实际循环 raw `res.ToolCalls`；`aitools.go:663-668`；`ai.go:722-731`；`ai.go:1327-1328` |
| B-04 | `deriveMessages` 规则与 T5 判定 | **已关闭**（附 N-09 `canonicalJSON`/tool.call 冲突随 B-02） | V3 `:170-214,368`；`aichat.go:518-535`；`ai.go:208-225` |
| B-03 | `onStep`/`reconcile`/defer/ctx | **保持关闭**（附 N-10） | V3 `:282-309`；`internal/pipeline/pipeline.go:543-568,573-728,730-758`；`internal/server/pipeline.go:325-440` |
| B-05 | `Server.execEvents`/`newWithDeps`/nil-safe | **保持关闭** | V3 `:45,211-241,326`；`internal/server/server.go:29-71`；`internal/server/app.go:91-134` |

### B-01 核对：未完全关闭（BLOCKING 残留）

**已关闭部分**：
- V3 `:159-163` 明确 `StartExecution` 前校验/归一：`ID` 非空、`OrgID/UserID >0`、`Kind ∈ {agent,workflow}`、`Source` 非空；`Status` 空→`running`、`EventFormat <=0`→`1`、`InputJSON` 空/nil→`"{}"`（非法 JSON 报错）；`Store.CreateExecution` 直接调用也应用相同默认，保证 `event_format` 不为 0；
- `Messages` 通过 `GetExecution` 检查 `EventFormat != 1`（`:166`）；T2 `:365` 增加 Create 默认值断言，T4 `:367` 增加默认/校验断言（空 ID/OrgID=0/非法 Kind/非法 InputJSON 返回错误且不写库）；`Service/NewService/enabled` 禁用语义（`:145-158`）已补齐。

**残留阻断（调用方全部缺少 `ID`）**：
- V3 校验明确“`ID` 非空（空返回错误）”（`:160`），但：
  - Chat `:248`：`events.Execution{OrgID: orgID, UserID: userID, Kind:"agent", Source:source, Trigger:trigger, SessionID:req.SessionId, RunID:run.id, InputJSON: marshal(...)}`——未设置 `ID`；
  - Pipeline `:288`：`events.Execution{OrgID, UserID, Kind:"workflow", Source:source, Trigger:trigger, RunID:runID, ParentExecutionID:parent, InputJSON:{name:def.Name, steps:len(def.Steps)}}`——未设置 `ID`；
  - `Server.startExecution` helper（`:234,240`）只调用 `s.execEvents.StartExecution(exec)`，未说明生成 ID；`Service.StartExecution` 也未定义空 ID 自动生成（反而明确报错）；
  - Schema `executions.id TEXT PRIMARY KEY`、注释“UUID；独立于 ai_runs/pipeline_runs id”（`:66`），不能把 `runID` 直接当 `ID` 复用；
- 按 V3 蓝图实现，Chat/Pipeline 每次 `startExecution` 都会因 `ID == ""` 校验失败返回 `(nil, err)`，随后 `startExecution` 返回 nil recorder（`:240`），所有影子事件（T5/T6/T7）都无法产生；T4 的空 ID 校验测试与调用方构造互相矛盾。
- **影响**：B-01 仍阻断实现；所有影子写开关打开时仍为零事件（被误判为影子降级），验收 T5/T6/T7 不可能通过。
- **建议**：明确 ID 生成位置（推荐 `Server.startExecution` 在 `exec.ID == ""` 时用 `uuid.NewString()` 填充，或 `Service.StartExecution` 生成并写入；并在 Chat/Pipeline 调用处显式 `ID: uuid.NewString()`）；在 T5/T6 断言 execution.ID 为非空 UUID 且与 `run_id` 不同；保持 T4 空 ID 直接调用校验行为需与“自动生成”二选一并写清（若 Service 自动生成，T4 空 ID 用例改为显式非法输入/错误预期）。

### B-02 核对：未完全关闭（BLOCKING 残留）

**已关闭部分**：
- `StartExecution` 移到 `CreateAIRun` 成功之后（V3 `:246`）：实际 `aichat.go:74` 创建 `run`、`:79-82` `CreateAIRun`，失败直接 return 且不产生 execution；成功后的 `auditAIChat`（`:84`）→ `runStatus/runErrMsg`（`:86`）→ 现有 `defer`（`:90-98`）之间无 early return；`run.execRecorder` 在 `run` 创建后设置，现有 `runStatus` defer 在函数退出时统一写 `assistant.message`/`assistant.attempt` + `Finish`；`runCtx` 重设 `ctx.Values().Set(aiRunCtxKey, runCtx)` 与 `aiToolRunCtx`（`ai.go:120-127`）取用方式一致；
- `finalAssistantContent` 普通路径来源可定位：`forwardAIStream` 返回 `aiRoundResult.Content` 为本轮增量文本（`ai.go:1327-1328`、`aichat.go:200-201`），最终非工具轮赋值可得到最终回答；自省路径最终轮 `res.Content` 在 `aichat.go:609-643` 也存在（需补传递机制，N-09）；
- `req.Pet` → source `pet`/trigger `pet_chat`（`:247`）；审批事件 payload 与 `runToolWithApproval`（`ai.go:1216-1258`）一致（`:257`）；`assistant.message`/`tool.call`/`tool.result` 字段映射与 `aichat.go:518-535` 对齐（除下述循环兼容性问题）；
- `StartExecution` 成功后 `runCtx` 注入 recorder；`CreateAIRun` 失败无 execution 已按预期写入设计/T5。

**残留阻断（工具轮遍历 sanitized calls 改变既有行为）**：
- 实际 `runAIChatToolRound`（`internal/server/aichat.go:518-533`）：
  - `:520` `msgs = append(msgs, aiMessage{Role:"assistant", Content:res.Content, ToolCalls: sanitizeToolCalls(res.ToolCalls)})`（仅模型回灌用 sanitized 副本）；
  - `:521` `for _, call := range res.ToolCalls` 使用**原始** `res.ToolCalls` 逐个 `emitRunEvent("tool_call", call)`、`runToolWithApproval(ctx,w,call)` 执行、`tool_result`、`json.Marshal(result)`；
  - `execAITool` 对 `call.Function.Arguments` 做 `json.Unmarshal`，非法 JSON 直接返回 `{"error":"invalid arguments JSON: ..."}`（`aitools.go:663-668`）；
  - `sanitizeToolCalls`（`ai.go:722-731`）会把非法 `Arguments` 替换为 `"{}"`；
- V3 `:253-254` 写 `calls := sanitizeToolCalls(res.ToolCalls)`，并要求“每个 `call`（由 `calls` 遍历，保持现有执行顺序与行为不变）”，同时 T5 `:368` 要求 `tool.call` 参数与 sanitize 后一致；**把执行循环从 `res.ToolCalls` 改为 `calls` 会改变非法 arguments 时的 `runToolWithApproval` 执行结果、`tool_call` SSE、`tool_result`/审计/失败计数，违反 §1.1/§9 行为等价**；若保留原始循环以保持行为，则 `tool.call` 事件参数与 `assistant.message.toolCalls`（sanitized）不一致，T5 的该项断言无法成立，且 `tool.call`（“执行事实”）与真实执行参数的关系不清晰。
- **影响**：现有模型输出被截断产生半截 JSON arguments 时（代码注释 `ai.go:733-737` 明确存在该历史场景），行为将发生可见变化（原本报 invalid arguments，改为空 `{}` 尝试执行工具）；属于兼容性回归，且 T5 断言与“行为不变”不可同时满足。
- **建议**：**保持 `runAIChatToolRound` 执行循环遍历原始 `res.ToolCalls`**（并保持原 SSE/`runToolWithApproval` 入参），影子 `assistant.message.toolCalls` 使用现有 `msgs` 的 `sanitizeToolCalls` 副本（与模型收到的消息一致）；对影子 `tool.call` 明确定义为记录“实际执行的原始 arguments”或“与 assistant.message 同源的 sanitized arguments”，二选一并在 T5 同步断言（若沿用原始执行，T5 不应要求 `tool.call` 参数与 sanitized 一致；若 `tool.call` 记 sanitized，需说明其不代表执行入参）；不得改变原始执行循环。

### B-04 核对：已关闭（附 N-09/N-10 细节）

- 事件目录（V3 `:170-187`）：`assistant.message{content, toolCalls?:[{id,name,arguments}]}` 为唯一模型可见 assistant 轮；`tool.call{id,name,arguments}` actor=assistant 仅执行事实、不产生消息；`tool.result{id,name,result}` actor=tool 产生 `role=tool`；`approval.*`/`step.*`/`assistant.attempt`/`execution.*` 非模型可见；无 `step.failed`（失败统一 `step.finished{status:"failed"}`）；
- `deriveMessages`（`:189-209`）：`seq` 严格递增、`user.message`/`assistant.message`/`tool.result` 映射、`tool.call` 不产生消息、未知 kind ignorable 规则、纯函数无 DB/时钟/随机数；`ToolCall{ID,Name,Arguments string}` 与真实 `aiToolCall.Function`（name/arguments JSON 字符串）一致；`tool.result` 的 `canonicalJSON(result)` 对应 `aichat.go:531-533` 的 `string(resultJSON)`；
- T5 两段规则（`:211-214`）：
  - 第 1 段：工具轮后 `DeriveMessages(已写入事件)` 只含 `user`/`assistant(toolCalls)`/`tool(resultJSON)`（`tool.call` 忽略），与第 2 次上游请求 payload 过滤 system（历史为空时）一致；`aichat.go:520` 的 `msgs` 追加 `/`buildAIChatPayload` `aichat.go:396-463` 可支撑；
  - 第 2 段：全部事件 `DeriveMessages` = 第 1 段序列 + 最终 `assistant{finalAssistantContent}`，且最终 assistant 不参与上游 payload 比较、只与 stub 最终回复比对，已解决第 2 轮“最终 assistant 不在 payload”的问题；无工具单轮规则（`:214`）与 `user.message` 取 `lastUserContent` 一致；
  - 事件顺序 `execution.started`→`user.message`→…→`assistant.message(final)`→`execution.finished` 与 `StartExecution`/最终 defer 顺序一致；`execution.*` 被 `DeriveMessages` 忽略（`:203`）。
- **附注（N-09）**：`canonicalJSON(result)` 需明确等于 `string(json.Marshal(result))`（Go 标准 JSON 的 map key 排序/转义行为），否则 `tool.result` 与 `msgs` 的 `string(resultJSON)` 可能不一致；最终 `assistant.message` 仅在 `finalAssistantContent != ""` 时写（`:267`），若 stub 最终回复为空则 T5 第 2 段应明确预期无该消息或仍写空内容；`tool.call` sanitize 一致性与 B-02 行为冲突需按 B-02 建议统一。

### B-03 / B-05 回归核对：仍关闭

- **B-03**：V3 `:282-309` 与 V2 一致，未引入破坏；`onStep` 快照（`internal/pipeline/pipeline.go:519-568`）覆盖 when/if skip、if 求值失败、失败即停 pending→skipped，`execWithRetry` 每次 `onAttempt` 支持 attempt 差分，`reconcile` 处理最终结果；`step.failed` 取消；`runPipeline` 顶部 `var runErr/results` + defer 覆盖 `CreatePipelineRun` 失败；`workCtx := withExecutionRecorder(ctx, rec)` 传入 runner 供嵌套 parent；`internal/pipeline` 不改。保留 N-10（`executionIDFromContext` 未定义、`results, runErr :=` 改 `=` 未明示、`onStep` 锁内同步 DB 写延迟）。
- **B-05**：V3 `:45,211-241,326` 与 V2 一致，保持关闭；`Server.execEvents` 经 `newWithDeps` 构造、legacy/`NewFromApp`/`&Server{}` nil-safe、关闭零写入、S2 不注册 `core.App` 明确。

---

## 前序 N-01~N-05 复核

| 编号 | 第 1 轮问题 | V2/V3 处理 | 结论 |
|---|---|---|---|
| N-01 | `source`/`trigger` 映射、pet/mail_advice、job 优先级 | V2 §5.4 `:304-314` 表明确 chat/pet/api/tool/job/cron 与 parent；mail_advice 明确不写 | 基本关闭；`execRunJob`/`execAIJob` 包装顺序仍建议澄清（N-10） |
| N-02 | `Recorder` 降级/终态语义 | V2 `:158-164` 明确禁用、StartExecution 失败置 failed、degraded 短路 Emit 但 Finish 仍尝试一次、Finish 后 ErrRecorderFinished | 已关闭；`Recorder` 结构体草图 `:152` 未列 `finished bool`，实施时补（N-09） |
| N-03 | E2E 摘要清单遗漏 | V2 §7 `:340-351` 显式列 `ConfusableSchemaHexTextSHA256`、测试注释/FixedVector、表断言、版本/名称/条目/字节/摘要 | 已关闭 |
| N-04 | 同步影子写性能/默认开启 | V2/V3 `:383-388` 承认风险、settled 事件、可关闭；未量化，`onStep` 在 Runner 锁内同步写 DB | 仍 NON-BLOCKING（N-10） |
| N-05 | 字段/边界精度 | V2 `:71-76,203,272` 明确 run_id 取值、user.message 最后一条、cancelled 保留；T2 终态幂等 | 基本关闭（N-09/N-10 细节） |

---

## 新发现问题（均为 NON-BLOCKING）

| 编号 | 级别 | 主题 | 主要证据 |
|---|---|---|---|
| N-09 | NON-BLOCKING | `finalAssistantContent` 自省传递机制/变量声明未落文；`canonicalJSON` 定义；`Recorder.finished` 字段缺失；空最终回复；V3 `:259` 与 `:251` defer 表述、`:398` 仍写“V2” | V3 `:152,161,212-214,256-259,267,398`；`aichat.go:557-660` |
| N-10 | NON-BLOCKING | B-03 文档/实现细节：`executionIDFromContext` 未列 helper；`results, runErr :=` 改 `=` 未显式；`CreatePipelineRun` 失败赋值；`onStep` 锁内同步 DB 写；`execRunJob`→`execAIJob` 包装顺序/trigger | V3 `:236,287-299,300,309,319,388`；`internal/server/pipeline.go:409`；`internal/pipeline/pipeline.go:561-567`；`aitools.go:1604-1627`；`aijob_exec.go:35-102` |

#### N-09 — Chat/Recorder 文档细节

- **证据**：
  - `streamAIChatRefine` 当前签名 `func (s *Server) streamAIChatRefine(ctx iris.Context, w aiStreamWriter, run *aiRunState, prep *aiChatPrep, req *aiChatRequest, gw config.ChatGateway, upCtx context.Context, trace *[]aiTraceStep) (bool, error)`（`aichat.go:557-558`），最终轮 `res.Content` 在方法内部（`:609-643`）；V3 `:256,258` 只说“自省路径在最终轮记录 `finalAssistantContent`”，未说明通过返回值、`run` 字段还是闭包变量传出；`finalAssistantContent` 在 `handleAIChat` defer 中引用（`:267`），需在 defer 作用域前声明并赋值；
  - `canonicalJSON(result)`（`:207,213`）未给实现定义；应与 `aichat.go:531-533` 的 `resultJSON,_ := json.Marshal(result); string(resultJSON)` 完全一致（包括 map key 排序/HTML 转义），建议明确；
  - `Recorder` 草图 `:152` 未包含 `finished` 字段/状态，但 `:165` 要求 `Finish` 后 `Emit` 返回 `ErrRecorderFinished`；`ListEvents(...,0,0)` 的 `limit=0` 语义未定义（`:166`）；
  - V3 `:251` 写“不新起/搬动 defer”，`:259` 又写“改造现有 defer block，需在所有 early return 之前注册，且位于 run 创建后”；现有 defer 在 `aichat.go:90-98`，位于 `CreateAIRun` 之后但在 `StartExecution`（若插在成功分支后）之后无 early return；建议明确“在 `CreateAIRun` 成功后、现有 defer 之前插入，仅使用现有 defer，不改位置”；
  - V3 `:398` 待用户确认仍写“是否认可 V2 对 B-01~B-05 的关闭方案”，应为 V3 笔误。
- **影响**：实现者需自行决定自省内容返回方式、JSON 序列化细节与字段，增加偏差风险；不构成主流程设计阻断。
- **建议**：明确 `streamAIChatRefine` 返回最终文本或给 `aiRunState` 增加 `finalAssistantContent`；明确 `canonicalJSON`；补 `Recorder` 字段/limit 语义；修正 defer 插入点描述与文末 V2 字样。

#### N-10 — B-03 与来源/性能细节

- **证据**：
  - V3 `:287` 使用 `executionIDFromContext(ctx)`，但 §5.1 helper（`:234-238`）只有 `executionRecorderFromContext`，没有定义 `executionIDFromContext`；
  - V3 `:282-298` 声明 `var runErr error; var results []pipeline.StepResult`，但未明示把现有 `internal/server/pipeline.go:409` 的 `results, runErr := runner.Run(...)` 改为 `=`，也未展示 `CreatePipelineRun` 失败早退（现有 `pipeline.go:326-329` 直接 `return nil, fmt.Errorf`）如何给 `runErr` 赋值并走 defer；
  - V3 `:300` `onStep` 回调内 `tracker.observe` 同步 `Recorder.Emit` 在 Runner `update` 持锁期间（`internal/pipeline/pipeline.go:561-567`）执行 DB 写，可能延长 Runner 锁持有并影响并行步骤推进（性能/延迟风险，不改变语义）；
  - V3 `:286,319` 对 `execRunJob`/`execAIJob` 的 source/trigger 包装：`execRunJob`（`aitools.go:1604-1627`）→`RunJobNow`→`execAIJob`（`aijob_exec.go:35-102`）同一 ctx 可能连续被包装 tool/job；需明确保留 parent recorder、最终 source job、cron trigger 的覆盖顺序。
- **影响**：`:=` 未改会使 defer 看到零值 `results/runErr`（状态错/摘要空）；`executionIDFromContext` 未实现会使嵌套 parent 缺失；锁内同步写入影响性能；均为实现细节/非阻断（B-03 核心方案成立）。
- **建议**：改名/补 `executionIDFromContext`（或直接 `executionRecorderFromContext(ctx).ExecutionID()`）；在设计蓝图明确 `results, runErr = runner.Run` 与 `CreatePipelineRun` 失败赋值 `runErr`；考虑 `onStep` 仅记录内存待写事件或接受延迟风险；明确 `execAIJob` 最终按 trigger 设置 source/trigger 且保留 parent recorder。

---

## 结论与是否可进入用户批准/实施授权

- **整体结论**：**FAIL**（2 项 BLOCKING 残留：`B-01`、`B-02`；`B-03`/`B-04`/`B-05` 已关闭；N-09/N-10 为 NON-BLOCKING）。
  - **B-01 残留**：`StartExecution` 校验要求 `ID` 非空并规定空 ID 返回错误，但 V3 的 Chat `:248`、Pipeline `:288` 两处 `events.Execution` 字面量均未设置 `ID`，`startExecution`/Service 也无 ID 生成约定；按蓝图所有影子 execution 会创建失败（T5/T6/T7 不可通过）。
  - **B-02 残留**：`StartExecution` 移到 `CreateAIRun` 成功后、普通/自省最终正文来源设计方向正确；但工具轮 V3 `:253-254` 改为遍历 `sanitizeToolCalls` 后的 `calls` 执行，与现有 `aichat.go:521` 遍历原始 `res.ToolCalls` 不同，会在半截 JSON arguments 场景改变工具执行/SSE/审计/失败计数（`aitools.go:663-668`、`ai.go:722-731`），违反行为等价；若保留原始循环则 T5 `:368` 的 `tool.call` 参数与 sanitize 后一致断言不能成立。需按上述建议保持原始执行循环并明确定义 `tool.call` 与 `assistant.message.toolCalls` 的事件语义/T5 断言。
- **是否可进入用户批准与实施授权**：**否（当前不可进入）**。建议设计者修订 `DEL-120` 为 V4 关闭 B-01/B-02 残留，并纳入 N-09/N-10 澄清后重新提交第 4 轮独立设计审查；复审通过后再由用户决定批准与实施授权。**本审查结论不代表用户批准/验收/实施授权**。
- **声明**：本次仅静态审查与只读检查，未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。`MANIFEST.md` V4 尚未登记 `DEL-123`，由 Maintainer 后续按治理流程更新（本次不修改）。
