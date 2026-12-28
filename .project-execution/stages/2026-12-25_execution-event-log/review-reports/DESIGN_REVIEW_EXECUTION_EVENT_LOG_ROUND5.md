# 事件与执行日志底座（P0-S2）详细设计 V5 独立复审报告（第 5 轮）

## 首屏摘要（面向人）

- **一句话结论**：V5 已关闭第 4 轮唯一阻断项 **B-02**：工具轮执行/SSE/failures 恢复遍历原始 `res.ToolCalls`（`aichat.go:518-535`），影子 `assistant.message.toolCalls` 与 `sanitizeToolCalls` 真实语义一致（保留全部 call 数量/ID/name、仅非法/截断 `arguments` 归一为 `"{}"`），`tool.call` 记录 raw，T5 畸形/截断断言已改为可判定且不改行为；B-01/B-03/B-04/B-05 均保持关闭，**无 BLOCKING 项**。但设计内部仍有若干未同步旧表述（最明显：`finalAssistantContent` 旧名仍在 V5 defer 伪代码/自省段落中使用，而字段名已改为 `aiRunState.finalContent`）以及 `ErrInvalidPayload` 未列入错误哨兵、Store 方法数“六个”笔误等（N-09/N-10）。整体结论 **CONDITIONAL PASS**：可进入用户批准与实施授权流程，建议实施前同步修正 N-09/N-10 文档勘误（不改变设计语义）。
- **当前状态**：`DEL-125` 第 5 轮独立设计复审完成；`DEL-120` V5、`MANIFEST` V6 已读；设计未实施；本次仅静态只读核对，未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。
- **用户需要做什么**：可进入用户批准/实施授权决策；若批准，请实施者先同步 V5 中 `finalAssistantContent` 旧名、`ErrInvalidPayload` 错误哨兵、Store 方法计数与文末“V2”等文本勘误（并建议补 T3 `ErrInvalidPayload`/T2 Store direct 空 ID 断言），再开始编码。
- **关键要点**：
  1. **B-02 已关闭**：V5 `:253-259` 明确保持现有 `runAIChatToolRound` 执行循环遍历原始 `res.ToolCalls`（`emitRunEvent`/`runToolWithApproval`/`failures`/`msgs` 追加不变），仅用 `sanitizeToolCalls` 结果写 `assistant.message.toolCalls`，`tool.call` 记 raw；核对 `internal/server/ai.go:722-731` 确认 `sanitizeToolCalls` 不剔除 call、仅把非法 `arguments` 置 `"{}"`；T5 `:372` 已改为“保留全部 call 的数量/ID/name，仅非法/截断 arguments 归一 `"{}"`；tool.call raw；执行/SSE/failures 不变”；`DeriveMessages` 只消费 `assistant.message`/`tool.result`，与 `aichat.go:520-533` 追加的 `msgs`（assistant sanitized + 每个 raw call 的 `tool{Content: resultJSON}`）及下一轮 payload 一致；
  2. **B-01 保持关闭**：V5 `:159-163` 空 ID 自动 `uuid.NewString()`（既有 `google/uuid`；`:10,220` 已同步依赖表述为“标准库 + 既有 google/uuid”），T4 `:371` 覆盖空 ID 自动生成、默认值、OrgID/Kind/InputJSON 校验；`Recorder.ExecutionID`（`:153`）可取生成 ID；
  3. **B-03/B-04/B-05 保持关闭**：`onStep`/`reconcile`、`step.finished{status:"failed"}`、`runPipeline` defer、`execEvents` 经 `newWithDeps` 装配/nil-safe、`executionIDFromContext`（V5 `:237` 已补）、`canonicalJSON`（`:207` 已定义）、`Recorder.finished`（`:152` 已补）、`run.finalContent`（`:260,283` 已替换旧累计 `run.content`）、T5 两段断言、E2E 摘要清单均保持；
  4. **新发现（NON-BLOCKING）**：V5 `:262`（自省段落）与 `:271-274`（defer 伪代码）、T5 `:372` 仍使用旧名 `finalAssistantContent`（而字段为 `run.finalContent`，`:260,283`）；`:167` 错误哨兵清单缺少 `:207` 引用的 `ErrInvalidPayload`；`:220` 写 Store “六个方法”实际接口为 5 个；`:402` 待用户确认仍写“V2”；`:163` Store direct 空 ID 的错误行为与 T2 断言未明确；
  5. **行为等价核对**：V5 恢复 raw 执行循环，`assistant.message.toolCalls` 使用 sanitized `calls`（`msgs` 同值），`tool.call` raw arguments，`tool.result` result JSON 与 `canonicalJSON` = `json.Marshal` 一致；malformed call 场景 `assistant.message` 保留 call（arguments `"{}"`）、`tool.call` raw、下一轮 payload 与 `DeriveMessages` 一致，执行/SSE/failures 与现状一致。
- **未决问题 / 风险**：N-09（旧变量名/缺失 `ErrInvalidPayload`/方法计数/文末 V2/Store direct 空 ID 约定）、N-10（B-03 `results, runErr :=` 改 `=` 与 `CreatePipelineRun` 失败赋值未显式展示、`onStep` 在 Runner 锁内同步写 DB 的延迟、`execRunJob`/`execAIJob` source/trigger 顺序）；均不构成 BLOCKING。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-125` |
| Stage | `2026-12-25_execution-event-log` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-25 |
| 文档类型 | `DESIGN_REVIEW`（第 5 轮复审） |
| 审查对象 | `DEL-120` 事件与执行日志底座详细设计 V5 |
| 前序审查 | `DEL-121`（第 1 轮）、`DEL-122`（第 2 轮）、`DEL-123`（第 3 轮）、`DEL-124`（第 4 轮，FAIL：仅残留 B-02） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer，未参与 P0-S2 设计、实施或修订；仅依据只读设计/治理文档、S1 基线、上游架构与现状源码独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或实施授权。 |
| 本轮结论 | **CONDITIONAL PASS**（0 BLOCKING；B-02 关闭；N-09/N-10 为非阻断勘误，建议实施前同步） |

---

## 审查对象与版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-25_execution-event-log/MANIFEST.md` | V6 |
| 受审详细设计 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_execution-event-log/design/DESIGN_EXECUTION_EVENT_LOG.md` | `DEL-120` V5 / SUBMITTED |
| 第 4 轮审查 | `.../review-reports/DESIGN_REVIEW_EXECUTION_EVENT_LOG_ROUND4.md` | `DEL-124` V1 / VERIFIED |
| 源码基线 | git `HEAD` = `1f64d19`；只读核对 | 只读 |
| 重点核对源码 | `internal/server/{aichat.go,ai.go,pipeline.go,pipeline_http.go,aitools.go,server.go,app.go}`、`internal/pipeline/pipeline.go`、`internal/db/{db.go,migrate.go,e2e_schema_digest.go,e2e_bootstrap.go,migration_baseline_test.go}`、`internal/config/config.go`、`config.yaml`、`go.mod` | 只读 |

---

## 方法与限制

1. **逐项复核**：对照 `DEL-124` 的 B-02 残留与 V5 章节/行号、真实源码调用/序列化行为核对；同步检查 B-01/B-03/B-04/B-05 前序项与 V5 新增文本一致性。
2. **只读检查**：仅 Read/Grep 及只读 shell（`grep`/`sed`/`ls`/`git log`/`git rev-parse`）；未运行测试/构建/vet（设计未实施），未修改任何文件。
3. **限制**：设计尚未实施；结论针对 V5 文本可实现性、行为等价与验收可验证性。

---

## 第 4 轮残留 B-02 关闭核对

### 结论：**已关闭**

**源码核对证据（`internal/server/aichat.go:518-535`、`internal/server/ai.go:722-731`）**：
- `runAIChatToolRound` 现有实现：
  - `msgs = append(msgs, aiMessage{Role:"assistant", Content: res.Content, ToolCalls: sanitizeToolCalls(res.ToolCalls)})`（`aichat.go:520`）；
  - `for _, call := range res.ToolCalls`（`:521`）逐个 `emitRunEvent("tool_call", call)`、`runToolWithApproval(ctx,w,call)`、`emitRunEvent("tool_result", data)`、`resultJSON,_ := json.Marshal(result)`、`msgs = append(aiMessage{Role:"tool", ToolCallID: call.ID, Content: string(resultJSON)})`（`:522-533`）；
- `sanitizeToolCalls`（`ai.go:722-731`）逐项复制 `out := make([]aiToolCall, len(calls))`，对非法 `arguments` 仅执行 `out[i].Function.Arguments = "{}"`：**保留全部 call 数量/ID/name，不剔除 call**；
- `execAITool` 对 raw `call.Function.Arguments` 做 `json.Unmarshal`，畸形 JSON 返回 `{"error":"invalid arguments JSON: ..."}`（`aitools.go:663-668`）。

**V5 设计核对**：
- V5 `:253-259`（B-02）明确：
  - `calls := sanitizeToolCalls(res.ToolCalls)` **仅用于** `msgs = append(msgs, assistant{ToolCalls: calls})`；
  - 仍遍历**原始 `res.ToolCalls`** 执行工具、发 SSE `tool_call`/`tool_result`、追加 tool 结果并统计 failures（行为零变化，`:254`）；
  - 影子 `assistant.message{content: res.Content, toolCalls: toEventToolCalls(calls)}`（与 `msgs` 的 sanitized `ToolCalls` 一致，`:256`）；
  - 原始循环内 `Emit("tool.call", "assistant", {id, name, arguments: call.Function.Arguments})` 记录实际执行 raw call（含截断/畸形原样），结果后 `Emit("tool.result", "tool", {id, name, result})`（`:257`）；
  - `:259` 明确“`assistant.message.toolCalls` 结构为数量/ID/name 与 raw 相同，`arguments` 为 sanitized 值（合法不变、非法/截断为 `"{}"`）；`tool.call` raw；`DeriveMessages` 只消费 `assistant.message`/`tool.result`，与模型历史 `msgs` 一致；执行/SSE/failures 按 raw”；
- V5 T5 `:372` 已修正为与真实 `sanitizeToolCalls` 一致的断言：
  - `assistant.message.toolCalls` 与 `sanitizeToolCalls` 一致（保留全部 call 的数量/ID/name，仅非法/截断 `arguments` 归一为 `"{}"`）；
  - `tool.call` 记录实际执行 raw 参数；
  - 畸形场景执行/SSE/failures 与改造前一致，且 `DeriveMessages` 仍等于下一请求非 system messages；
- **`DeriveMessages` 与下一轮请求一致性**：下一轮 `prep.msgs`（`aichat.go:520-533`）中 assistant 为 `sanitizeToolCalls`（`calls`）的 ToolCalls，tool 消息为 raw 循环的 `call.ID` + `string(resultJSON)`；`DeriveMessages` 从影子事件读取 `assistant.message.toolCalls`（sanitized `calls`）与 `tool.result`（`canonicalJSON(result)` 与 `string(resultJSON)` 同 `json.Marshal` 规则，V5 `:207`），二者逐项一致；`tool.call` 不产生消息（`:206`），故不引入额外差异；畸形 call 场景下 `assistant.message` 保留 call（arguments `"{}"`）、`tool.result` 对应 raw call 的 error result，与 payload 中 assistant/tool 消息一致；执行/SSE/failures 由 raw 循环保持不变；
- **结论**：B-02 关闭，无兼容性/行为等价阻断。

---

## 前序 B-01/B-03/B-04/B-05 复核

| 编号 | 状态 | V5 证据/说明 |
|---|---|---|
| B-01 | **保持关闭** | `:159-163` 空 ID 自动 `uuid.NewString()`（既有 `google/uuid`）；`:10,220` 已同步“标准库 + 既有 google/uuid（不改 go.mod）”；`Status/EventFormat/InputJSON` 默认与 `OrgID/Kind/InputJSON` 校验；Store direct 须显式 ID（`:163`）；T4 `:371` 覆盖自动 UUID/默认/校验；`Recorder.ExecutionID`（`:153`）可取生成 ID；`executionIDFromContext`（`:237`）已补。附 N-09 Store direct 空 ID 错误语义未明、UUID 格式表述不精确。 |
| B-03 | **保持关闭** | `:286-313` `onStep` 快照差分 + `reconcile` 覆盖 when/if skip、if 求值失败、失败即停、重试 attempt；`step.failed` 已取消，失败 `step.finished{status:"failed"}`；`runPipeline` 顶部 `var runErr/results` + defer 覆盖 `CreatePipelineRun` 失败；`workCtx` 注入 recorder；`internal/pipeline` 不改。N-10 保留实现细节。 |
| B-04 | **保持关闭** | `:170-214` 事件目录/`deriveMessages` 规则明确；`:207` 已定义 `canonicalJSON(v)=json.Marshal(v)` 同 `resultJSON` 规则；T5 两段断言与 `aichat.go:518-535` payload 一致；无 `step.failed`。附 N-09 `ErrInvalidPayload` 未列入哨兵清单。 |
| B-05 | **保持关闭** | `:45,218-242,327` `newWithDeps` 按 `ExecutionLog.IsEnabled()` 构造 `Server.execEvents`，legacy/`NewFromApp`/`&Server{}` nil-safe，关闭零写入；S2 不注册 `core.App` 明确延期。 |

---

## 新发现/未同步旧表述（均为 NON-BLOCKING）

| 编号 | 级别 | 主题 | 主要证据 |
|---|---|---|---|
| N-09 | NON-BLOCKING | V5 未同步旧变量名 `finalAssistantContent`、`ErrInvalidPayload` 未列入错误哨兵、Store 方法计数笔误、文末仍写“V2”、Store direct 空 ID/UUID 格式约定 | V5 `:262,271-274,372` vs `:260,283`；`:167` vs `:207`；`:220`；`:402`；`:160,163`；T2/T3/T4 `:369-371` |
| N-10 | NON-BLOCKING | B-03 实现细节：`results, runErr :=` 改 `=` 与 `CreatePipelineRun` 失败赋值未显式展示；`onStep` 在 Runner 锁内同步写 DB 的延迟；`execRunJob`/`execAIJob` source/trigger 包装顺序 | V5 `:292-304,308-313,323`；`internal/server/pipeline.go:409`；`internal/pipeline/pipeline.go:561-567`；`aitools.go:1604-1627`；`aijob_exec.go:35-102` |

#### N-09 — V5 内部旧表述/契约细节（建议实施前同步）

- **旧变量名 `finalAssistantContent`**：
  - V5 `:260` 已定义 `aiRunState` 新字段 `finalContent string`，`:283` 写 `run.finalContent` 由普通/自省最终轮赋值；
  - 但 `:262`（自省分支说明）仍写“最终轮正文记录为 `finalAssistantContent`，成功 defer 写 `assistant.message{content: finalAssistantContent}`”；
  - `:271-274` 的 defer 伪代码仍直接引用 `finalAssistantContent`（未写 `run.finalContent`），而该变量已改名为 `run.finalContent`；`T5 :372` 也仍写 `assistant{finalAssistantContent}`；
  - 若实施者照抄 defer 伪代码会出现未定义变量；应按 `:260,283` 统一为 `run.finalContent`（并更新 `:262`/T5 文本）。
- **错误哨兵缺失**：`:207` 规定 `json.Marshal` 失败 `DeriveMessages` 返回 `ErrInvalidPayload`，但 `:167` 错误哨兵清单（`ErrDisabled`、`ErrExecutionNotFound`、`ErrRecorderFinished`、`ErrUnknownEventKind`、`ErrEventOrder`、`ErrUnsupportedEventFormat`、`ErrExecutionTerminal`）未包含 `ErrInvalidPayload`；T3 `:370` 也未覆盖该错误。建议补充导出哨兵与 T3 断言。
- **Store 方法数笔误**：`:220` 写 `*db.DB` 实现 `events.Store` “六个方法（含 GetExecution）”，但 `:137-143` 接口实际为 5 个方法（CreateExecution/GetExecution/AppendEvent/FinishExecution/ListEvents）；修正为五个。
- **文末旧版本**：`:402` 待用户确认仍写“是否认可 V2 对 B-01~B-05 的关闭方案”，应为 V5。
- **Store direct 契约细节**：`:163` 写直接调用须提供 ID、空 ID 不生成，但未明确空 ID 时 `CreateExecution` 的错误行为（SQLite TEXT 主键本身允许空串），T2 `:369` 未测试；`:160` “UUID 格式非法或重复由 Store 主键冲突报错”不准确（SQLite 主键仅保证唯一性、不校验 UUID 格式）；建议明确 Store direct 空 ID 拒绝并补 T2，或把“格式非法”从主键冲突表述中移除。
- **影响**：属文档/契约精度项，不改变 V5 已确认的主流程语义；但旧变量名/缺失哨兵可能导致实施时编译或测试摩擦，建议在实施前同步。

#### N-10 — B-03 实现细节（沿用前轮）

- **证据/建议**：
  - V5 `:293` 声明 `var runErr error; var results []pipeline.StepResult`，但现有 `internal/server/pipeline.go:409` 为 `results, runErr := runner.Run(...)`；实施时必须改为 `results, runErr = runner.Run(...)`，否则 defer 捕获零值；
  - V5 `:302` 要求覆盖 `CreatePipelineRun` 失败早退（现有 `pipeline.go:326-329` 直接 `return nil, fmt.Errorf(...)`），需明确改成先给 `runErr` 赋值并返回（或使用具名返回）；
  - `onStep` 回调内 `tracker.observe` 同步 `Recorder.Emit` 会在 `internal/pipeline/pipeline.go:561-567` 的 Runner `mu` 持有期间写 DB，延长锁持有/影响并行步骤推进（性能风险，不改变语义）；可考虑内存暂存或明确接受；
  - `execRunJob`/`execAIJob` 包装：`execRunJob`（`aitools.go:1604-1627`）→`RunJobNow`→`execAIJob`（`aijob_exec.go:35-102`）同一 ctx 可能先后包装 tool/job；建议明确最终由 `execAIJob` 按 `trigger` 设置 source=job/trigger=job|cron，并保留 ctx 中 parent recorder。
- **影响**：非阻断实现细节；按上述修正即可。

---

## 结论与是否可进入用户批准/实施授权

- **整体结论**：**CONDITIONAL PASS**（0 BLOCKING；`B-02` 已关闭；`B-01`/`B-03`/`B-04`/`B-05` 保持关闭；N-09/N-10 为 NON-BLOCKING 文档/实现细节）。
  - **B-02 关闭**：V5 `:253-259` 保持原始 `res.ToolCalls` 执行循环与 SSE/failures 行为，影子 `assistant.message.toolCalls` 使用 `sanitizeToolCalls` 的“保留全部 call、非法 arguments 归一 `"{}"`”语义，`tool.call` 记 raw；`DeriveMessages` 只消费 `assistant.message`/`tool.result`，与 `aichat.go:518-535` 下一轮 payload 一致；T5 `:372` 畸形/截断断言已可执行且不改变行为。
  - **条件**：实施前同步 N-09 的旧名 `finalAssistantContent`→`run.finalContent`（V5 `:262,271-274`、T5 `:372`）、补充 `ErrInvalidPayload` 哨兵及 T3、修正 Store 方法计数/文末 V2/Store direct 空 ID 约定，并落实 N-10 的 `results, runErr =` 等实现细节。
- **是否可进入用户批准与实施授权**：**可以进入用户批准与实施授权流程**（前提是实施前同步上述非阻断勘误；本审查结论**不代表用户批准/验收/实施授权**，实施/测试仍需用户按治理流程另行授权）。
- **声明**：本次仅静态审查与只读检查，未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。`MANIFEST.md` V6 尚未登记 `DEL-125`，由 Maintainer 后续按治理流程更新（本次不修改）。
