# 事件与执行日志底座（P0-S2）详细设计 V4 独立复审报告（第 4 轮）

## 首屏摘要（面向人）

- **一句话结论**：V4 已关闭第 3 轮的 **B-01**（`StartExecution` 空 ID 自动生成 UUID、Store 直接调用契约、T4 覆盖）并恢复 **B-02** 的原始工具执行循环；但 **B-02 仍未完全关闭（1 项 BLOCKING 残留）**：T5 `DESIGN_EXECUTION_EVENT_LOG.md:371` 将畸形/截断 tool call 断言写为“`assistant.message.toolCalls` 使用 sanitized calls（畸形 call 被剔除）”，而真实 `sanitizeToolCalls`（`internal/server/ai.go:722-731`）**保留全部 call**、仅把非法 `arguments` 替换为 `"{}"`；按 T5 字面实现/断言会失败，若真正剔除 call 又会改变模型历史与既有行为。另有 `finalAssistantContent` 自省传递机制、`executionIDFromContext` 未定义、`canonicalJSON` 定义等 NON-BLOCKING 细节。整体结论 **FAIL**，当前不可进入用户批准与实施授权。
- **当前状态**：`DEL-124` 第 4 轮独立设计复审完成；`DEL-120` V4、`MANIFEST` V5 已读；设计未实施；本次仅静态只读核对，未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。
- **用户需要做什么**：要求设计者仅需修正 T5 畸形 call 断言（保留 sanitized call、arguments 归一 `"{}"`，不剔除 call；`tool.call` 记录原始 raw）并澄清 N-09/N-10 后重新提交复审；修正前不要批准/授权实施。
- **关键要点**：
  1. **B-01 已关闭**：V4 `:159-163` 在 `StartExecution` 对空 `ID` 自动 `uuid.NewString()`（使用既有 `github.com/google/uuid`），`OrgID/UserID>0`、`Kind∈{agent,workflow}`、`Source` 非空、`Status/EventFormat/InputJSON` 归一；`Store.CreateExecution` 直接调用需显式 ID 并同样默认 `Status/EventFormat/InputJSON`；Chat/Pipeline 构造无需预置 ID（`:248,291`）；T4 `:370` 覆盖空 ID 自动生成、默认与校验错误；`Recorder.ExecutionID()`（`:153`）可用于取得生成的 ID；
  2. **B-02 未完全关闭（BLOCKING）**：V4 恢复 `runAIChatToolRound` 原有执行/SSE 循环遍历原始 `res.ToolCalls`（`:252-258` 对照 `aichat.go:518-535`），`assistant.message.toolCalls` 使用 `sanitizeToolCalls` 结果、`tool.call` 记录原始 call，设计方向正确且保持行为等价；但 T5 `:371` 写“畸形 call 被剔除”与真实 `sanitizeToolCalls` 矛盾：`ai.go:722-731` 仅 `out[i].Function.Arguments = "{}"`，**不减少调用数量/不删除 call**；T5 若断言“剔除”将与实际不一致，若实现“剔除”则改变 `msgs` 模型历史（下一轮 payload 与事件不同）及既有行为；
  3. **B-04 已关闭**：`assistant.message` 唯一携带 `toolCalls`、`tool.call` 不产生消息、`tool.result`→role=tool `canonicalJSON(result)`、T5 两段断言（工具轮后对比第 2 次请求 payload；最终 `assistant.message` 与 stub 回复比对）明确（`:170-214,371`）；仅 `canonicalJSON` 精确定义、畸形 call 断言随 B-02 修正（N-09）；
  4. **B-03/B-05 保持关闭**：`onStep` 快照差分 + `reconcile`、`step.finished{status:"failed"}`、`runPipeline` defer、`execEvents` 经 `newWithDeps` 装配与 nil-safe 均保持 V2/V3 方案；N-10 仍有 `executionIDFromContext` 未定义、`results, runErr :=` 改 `=` 未明示、`onStep` 锁内同步 DB 写等细节；
  5. **文档冲突（N-09）**：V4 `:160` 使用 `github.com/google/uuid`（`go.mod:7` 已有直接依赖），但 `:10` 仍写“`internal/events` 只依赖标准库”；`:163` “UUID 格式非法或重复由 Store 主键冲突报错”表述不精确（SQLite TEXT 主键不校验 UUID 格式）；`:401` 待确认仍写“V2”；`Recorder` 结构 `:152` 未列 `finished` 字段、`ListEvents(...,0,0)` 语义未定义。
- **未决问题 / 风险**：B-02/T5 畸形 call 断言修正；`finalAssistantContent` 自省传递机制与 `finalAssistantContent` 声明；`executionIDFromContext`/自动生成 ID 获取方式（`Recorder.ExecutionID()`）与 `run_id` 关系；`canonicalJSON` 与 `string(json.Marshal(result))` 字节一致；`events` 依赖文本同步。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-124` |
| Stage | `2026-12-25_execution-event-log` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-25 |
| 文档类型 | `DESIGN_REVIEW`（第 4 轮复审） |
| 审查对象 | `DEL-120` 事件与执行日志底座详细设计 V4 |
| 前序审查 | `DEL-121`（第 1 轮）、`DEL-122`（第 2 轮）、`DEL-123`（第 3 轮，FAIL：残留 B-01/B-02） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer，未参与 P0-S2 设计、实施或修订；仅依据只读设计/治理文档、S1 基线、上游架构与现状源码独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或实施授权。 |
| 本轮结论 | **FAIL**（1 项 BLOCKING 残留：B-02；B-01/B-03/B-04/B-05 已关闭；N-09/N-10 为 NON-BLOCKING） |

---

## 审查对象与版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-25_execution-event-log/MANIFEST.md` | V5 |
| 受审详细设计 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_execution-event-log/design/DESIGN_EXECUTION_EVENT_LOG.md` | `DEL-120` V4 / SUBMITTED |
| 第 3 轮审查 | `.../review-reports/DESIGN_REVIEW_EXECUTION_EVENT_LOG_ROUND3.md` | `DEL-123` V1 / VERIFIED |
| 源码基线 | git `HEAD` = `1f64d19`；只读核对 | 只读 |
| 重点核对源码 | `internal/server/{aichat.go,ai.go,pipeline.go,pipeline_http.go,aitools.go,aijob_exec.go,aijob_trigger.go,server.go,app.go}`、`internal/pipeline/pipeline.go`、`internal/db/{db.go,migrate.go,e2e_schema_digest.go,e2e_schema_digest_test.go,e2e_bootstrap.go,migration_baseline_test.go}`、`internal/config/config.go`、`config.yaml`、`go.mod` | 只读 |

---

## 方法与限制

1. **逐项复核**：对照 `DEL-123` 残留 B-01/B-02 与 V4 章节/行号、源码实际行为核对；重点检查自动 UUID/Recorder ID、工具轮 raw/sanitized、T5 畸形断言、`finalAssistantContent`、`events` 依赖文本与 `canonicalJSON`。
2. **只读检查**：仅 Read/Grep 及只读 shell（`grep`/`sed`/`ls`/`git log`/`git rev-parse`）；未运行测试/构建/vet（设计未实施），未修改任何文件。
3. **限制**：设计尚未实施；结论针对 V4 文本可实现性、行为等价与验收可验证性。

---

## 第 3 轮残留 B-01/B-02 关闭核对

### 汇总

| 编号 | 第 3 轮问题 | V4 结论 | 关键证据（V4 设计 / 源码） |
|---|---|---|---|
| B-01 | `StartExecution`/`CreateExecution` 默认值与 ID | **已关闭**（附 N-09 文档/契约细节） | V4 `:159-163,248,291,370`；`Recorder.ExecutionID` `:153`；`go.mod:7` |
| B-02 | 工具轮 sanitized 遍历改变行为；T5 畸形断言 | **未完全关闭（BLOCKING）** | V4 `:252-258,371`；`aichat.go:518-535`；`ai.go:722-731`；`aitools.go:663-668` |
| B-04 | deriveMessages 规则与 T5 两段断言 | **保持关闭**（附 N-09 `canonicalJSON`） | V4 `:170-214,371`；`aichat.go:518-535`；`ai.go:208-225` |
| B-03 | Pipeline onStep/reconcile/defer | **保持关闭**（附 N-10） | V4 `:285-312`；`internal/pipeline/pipeline.go:543-568,573-728,730-758`；`internal/server/pipeline.go:409` |
| B-05 | `Server.execEvents`/`newWithDeps` | **保持关闭** | V4 `:45,218-241,326`；`internal/server/server.go:29-71`；`internal/server/app.go:91-134` |

### B-01 核对：已关闭（附 N-09）

**已关闭证据**：
- V4 `:159-163`：`StartExecution` 对空 `ID` 自动 `uuid.NewString()`（使用 `github.com/google/uuid`；核对 `go.mod:7` 已有 `github.com/google/uuid v1.6.0` 直接依赖，不改 `go.mod`）；`OrgID/UserID>0`、`Kind ∈ {agent,workflow}`、`Source` 非空；`Status` 空→`running`、`EventFormat<=0`→`1`、`InputJSON` 空/nil→`"{}"`（非法 JSON 报错）；
- Chat `:248` / Pipeline `:291` 构造 `events.Execution` 不再需要预置 `ID`，由 Service 自动生成；`Store.CreateExecution` 直接调用契约（`:163`）：直接调用须提供 ID，同时默认 `Status/EventFormat/InputJSON`，保证 `event_format` 不为 0；`Messages` 经 `GetExecution` 校验格式（`:166`）；
- T4 `:370` 改为“空 ID 自动生成 UUID、空 Status/EventFormat/InputJSON 归一”，校验失败覆盖 `OrgID=0`/非法 `Kind`/非法 `InputJSON`（不再要求空 ID 报错）；T2 `:368` 覆盖 Create 默认值；
- 生成 ID 的获取：`Recorder.ExecutionID()`（`:153`）存在，Chat 存入 `run.execRecorder`、Pipeline 保存 `rec` 并注入 `ctx` 供嵌套读取；`run_id` 仍按 schema 语义为 `ai_runs.id`/`pipeline_runs.id`，与 execution `ID` 独立（`:66,74`）。

**NON-BLOCKING 备注（N-09）**：
- V4 `:10` 仍写“`internal/events` 只依赖标准库”，而 `:160` 使用既有 `github.com/google/uuid`；应同步为“标准库 + 既有 google/uuid（go.mod 不变）”，或在硬性要求零第三方时改用 `crypto/rand` 生成 UUID；
- `:160` “UUID 格式非法或重复由 Store 主键冲突报错”表述不准确：SQLite `TEXT PRIMARY KEY` 只保证唯一，不校验 UUID 格式；建议明确“显式 ID 只要求非空/唯一，格式由调用方约定”或增加格式校验；
- `:163` Store 直接调用空 ID 的返回值/错误未明确，T2 未覆盖 direct Store 空 ID；建议明确拒绝（如 `ErrInvalid...`）或文档化；
- `Recorder` 结构 `:152` 未列 `finished bool`/状态以支撑 `:165` `ErrRecorderFinished`；`ListEvents(...,0,0)` 的 `limit=0` 语义（`:166`）需定义；
- V4 `:24` 变更记录明确用 `google/uuid`，`:10` 摘要未同步；`:401` 待用户确认仍写“V2”，应为 V4 笔误。

### B-02 核对：未完全关闭（BLOCKING 残留：T5 畸形 call 断言与真实 sanitize 规则矛盾）

**已关闭部分**：
- V4 恢复 `runAIChatToolRound` 现有执行/SSE 循环：`:253` 明确 `calls := sanitizeToolCalls(res.ToolCalls)` 仅用于 `msgs = append(msgs, assistant{ToolCalls: calls})`；`:256` 仍遍历**原始 `res.ToolCalls`** 执行工具、发 SSE `tool_call`/`tool_result`、保留 failures 统计，与真实 `internal/server/aichat.go:518-535` 一致；`:255` 影子 `assistant.message{content: res.Content, toolCalls: toEventToolCalls(calls)}` 与模型历史 `msgs` 追加一致；`:256` `tool.call` 记录实际执行原始 `call.Function.Arguments`（含畸形/截断原样），`tool.result` 记录 `result`；
- `StartExecution` 移到 `CreateAIRun` 成功之后（`:246`）：实际 `aichat.go:79-82` 失败直接 return、不产生 execution；成功后在现有 `runStatus` defer（`aichat.go:90-98`）覆盖范围内；`runCtx` 重设 `aiRunCtxKey` 与 `aiToolRunCtx` 一致；`finalAssistantContent` 普通路径可由 `forwardAIStream` 的 `res.Content`（`ai.go:1327-1328`）取得，自省最终轮 `res.Content` 位于 `aichat.go:609-643`（传递机制见 N-09）；
- 审批 payload 与 `ai.go:1216-1258` 一致；`req.Pet` source/trigger 映射明确；`StartExecution`/`CreateAIRun` 失败不产生 execution 写入 T5。

**残留阻断（T5 畸形 call 断言错误）**：
- 真实 `sanitizeToolCalls`（`internal/server/ai.go:722-731`）：
  ```go
  out := make([]aiToolCall, len(calls))
  copy(out, calls)
  for i := range out {
      if !json.Valid([]byte(out[i].Function.Arguments)) {
          out[i].Function.Arguments = "{}"
      }
  }
  return out
  ```
  **不删除/不剔除任何 call**，仅将无法解析的 arguments 归一为 `"{}"`；call 数量、ID、name 保持，`ai.go:733-737` 注释也明确“参数降级成 {} 即可让调用/结果序列自洽，不必删它”；
- V4 T5 `:371` 断言写为：“`assistant.message.toolCalls` 使用 sanitized calls（**畸形 call 被剔除**），`tool.call` 记录实际执行原始 call（合法参数下二者一致；畸形场景执行/SSE/failures 与改造前一致）”；
  - 若测试断言畸形 call 从 `assistant.message.toolCalls` 中消失，实际 `sanitizeToolCalls` 仍保留该 call（arguments 为 `"{}"`），T5 必失败；
  - 若实现为满足 T5 而真正从 assistant message/msgs 剔除 call，则下一轮上游 payload、模型历史与现有 `msgs` 追加行为均改变，`tool.result` 会缺少对应 assistant toolCall（或产生孤儿 tool 结果），违反“行为不变”；
  - 正确可判定断言应为：`assistant.message.toolCalls` **保留原调用数量/ID/name**，仅畸形 `arguments` 变为 `"{}"`（与 `sanitizeToolCalls` 的 `msgs` 结果逐项相同）；`tool.call` 记录 raw 原始 arguments（畸形原样）；执行/SSE/`failures` 计数与改造前一致；下一轮 payload 中 assistant toolCalls 为 `"{}"`、tool 消息为 `string(resultJSON)`，`DeriveMessages` 与非 system payload 逐项一致。
- **影响**：T5 的核心验收断言之一与真实 `sanitizeToolCalls` 语义直接冲突，无法按设计同时通过“剔除断言”与“行为不变”；必须修正设计/测试文本后才能实施验收。
- **建议**：修正 V4 T5 行 `:371` 为上述正确断言，并明确 malformed call 的 `tool.call` 与 `assistant.message.toolCalls` 的差异是预期（执行事实 raw vs 模型历史 sanitized）；同时补充 T5 malformed 用例的具体构造（半截 JSON arguments、断言 calls 数量不变/arguments `"{}"` / `tool.call` raw / failures 1 / SSE 与 `ai_runs` 不变）。

### B-04 核对：保持关闭（附 N-09）

- V4 §4.1/§4.2/§4.3（`:170-214`）与 V3 一致：`assistant.message` 唯一携带 `toolCalls`；`tool.call` 不产生消息；`tool.result` → `Message{Role:"tool", ToolCallID:id, Content: canonicalJSON(result)}`；`ToolCall{ID,Name,Arguments string}` 与 `aiToolCall.Function` 一致；`DeriveMessages` 忽略 `execution.*`/`assistant.attempt`/`approval.*`/`step.*`，严格递增 seq；未知 kind/ignorable 规则明确；
- T5 两段（`:211-214`）：
  - 工具轮后 `DeriveMessages(已写事件)` 等于第 2 次上游请求 payload 非 system messages（`[user, assistant(toolCalls sanitized), tool(string(resultJSON))]`；`tool.call` 忽略），与 `aichat.go:518-535` 及 `buildAIChatPayload`（`aichat.go:396-463`）一致；
  - 完成后 `DeriveMessages(全部事件)` 等于第 1 段 + 最终 `assistant{finalAssistantContent}`，且最终 assistant 不参与上游 payload 比较、只与 stub 最终回复一致，修复了第 2 轮“最终 assistant 不在上游 payload”的问题；无工具单轮规则（`:214`）与 `lastUserContent` 一致；
- **N-09 备注**：`canonicalJSON(result)` 未给实现定义；必须明确其与 `aichat.go:531-533` 的 `resultJSON, _ := json.Marshal(result); string(resultJSON)` 字节一致（Go `json.Marshal` 的 map key 排序/HTML 转义行为），否则 `DeriveMessages` 与模型历史 `msgs` 的 `string(resultJSON)` 可能不相等；`finalAssistantContent` 为空时 `:270` 不写最终 assistant 消息，T5 第 2 段需明确空回复预期；`tool.result` 的 `result` JSON 序列化失败（如 NaN）时 `resultJSON` 为空与事件规则需一致（建议显式错误/降级）。

### B-03 / B-05 保持关闭核对

- **B-03**：V4 `:285-312` 保持 V2/V3 方案；`onStep`（`internal/pipeline/pipeline.go:519-568`）覆盖 when/if skip、if 求值失败、失败即停 pending→skipped、`execWithRetry` attempt（`:640-645,730-758`），`reconcile` 处理最终结果；`step.failed` 取消，失败 `step.finished{status:"failed"}`；`runPipeline` 顶部 `var runErr/results` + defer（`:292-301`）覆盖 `CreatePipelineRun` 失败；`workCtx` 注入 recorder 供嵌套 parent；`internal/pipeline` 不改；
- **B-05**：V4 `:45,218-241,326` 保持 V2/V3 方案；`newWithDeps` 按 `deps.Cfg.ExecutionLog.IsEnabled() && deps.DB != nil` 构造 `events.Service`；关闭为 nil/零写入；`&Server{}`/legacy/`NewFromApp` nil-safe；S2 不注册 `core.App` 明确延期；
- 保留 N-10：`:290` `executionIDFromContext` 未列入 §5.1 helper（`:234-238` 只有 `executionRecorderFromContext`；可用 `executionRecorderFromContext(ctx).ExecutionID()` 或在 §5.1 补定义）；`:292-301` 需明示将 `internal/server/pipeline.go:409` 的 `results, runErr := runner.Run(...)` 改为前置声明后的 `=`，并展示 `CreatePipelineRun` 失败早退给 `runErr` 赋值；`onStep` 回调在 Runner `mu` 内同步 `Recorder.Emit` 写 DB（`internal/pipeline/pipeline.go:561-567`）的延迟风险；`execRunJob`→`RunJobNow`→`execAIJob`（`aitools.go:1604-1627`、`aijob_exec.go:35-102`）source/trigger 包装顺序建议澄清。

---

## 前序项复核

| 编号 | 状态 | V4 说明 |
|---|---|---|
| N-01/N-02/N-03/N-05 | 保持关闭/基本关闭 | `source` 表、Recorder 禁用/降级/终态、E2E 完整清单、字段边界均沿用 V2/V3；`Recorder` 字段/N-09 细节仍在 |
| N-04 | 仍 NON-BLOCKING | 同步影子写性能风险接受，未新增量化；`onStep` 锁内写 DB 的性能风险见 N-10 |
| N-09 | 新增/残余 NON-BLOCKING | `events` 仅标准库文本冲突（`:10` vs `:160`）、Store direct 空 ID/UUID 格式措辞、`Recorder.finished`/`ListEvents limit`、`canonicalJSON`、自省 `finalAssistantContent` 传递机制/变量声明、V4 `:262` defer 表述、`:401` 仍写 V2 |
| N-10 | 残余 NON-BLOCKING | B-03 helper `executionIDFromContext`、`results, runErr :=` 改 `=`、`CreatePipelineRun` 失败赋值、`onStep` 锁内同步写、`execRunJob`/`execAIJob` source/trigger 顺序 |

#### N-09 — V4 文档/契约细节

- **证据**：
  1. V4 `:10` 写“`internal/events` 只依赖标准库”，但 `:160` 明确使用 `github.com/google/uuid`（`go.mod:7` 已有直接依赖）；V4 未同步摘要文本，且 `:24` 变更记录已承认使用 uuid；
  2. `:160` “UUID 格式非法或重复由 Store 主键冲突报错”不准确：SQLite TEXT PRIMARY KEY 只校验唯一性，不校验 UUID 格式；`:163` Store direct 空 ID 的错误行为未明确（T2 未测）；
  3. `Recorder` 结构草图 `:152` 无 `finished` 字段/状态，但 `:165` 要求 `Finish` 后 `Emit` 返回 `ErrRecorderFinished`；`Messages` `ListEvents(...,0,0)` 的 `limit=0` 语义未定义（`:166`）；
  4. `streamAIChatRefine` 当前签名只返回 `(bool, error)`（`aichat.go:557-558`），V4 `:259,261,270` 要求最终轮记录 `finalAssistantContent` 并在 defer 使用；未说明通过修改方法返回值、`run` 字段还是闭包变量传出；`finalAssistantContent` 在 `handleAIChat` 的声明/初始化未展示；最终回复为空时 `:270` 跳过 `assistant.message`，T5 需明确；
  5. `canonicalJSON` 未定义（见 B-04）；V4 `:262` 仍写“改造现有 defer block，需在所有 early return 之前注册，且位于 run 创建后”与 `:251`“不新起/搬动 defer”措辞矛盾；`:401` 待用户确认仍写“是否认可 V2 对 B-01~B-05 的关闭方案”。
- **影响**：实现者需自行决定依赖文本、自省内容传递、JSON 序列化、字段，增加返工；不构成主流程阻断，但 `events` 标准库约束若为硬性要求需明确改用标准库 UUID 生成。
- **建议**：同步 `:10` 与 `:24` 依赖描述（或改用 `crypto/rand`）；明确 Store direct 空 ID/UUID 格式约定；补 `Recorder` 字段与 `ListEvents` limit 语义；明确 `streamAIChatRefine` 返回最终文本或给 `aiRunState` 加字段并声明 `finalAssistantContent`；定义 `canonicalJSON = string(json.Marshal(result))`；修正 `:262/:401` 文本。

#### N-10 — B-03 实现细节（沿用第 3 轮）

- 证据/建议同第 3 轮报告（`executionIDFromContext` 未定义、`results, runErr :=` 需显式改 `=`、`CreatePipelineRun` 失败需赋值给 `runErr`、`onStep` 在 Runner `mu` 内同步 DB 写需接受/优化、`execRunJob`→`execAIJob` source/trigger 包装顺序）。

---

## 结论与是否可进入用户批准/实施授权

- **整体结论**：**FAIL**（1 项 BLOCKING 残留：`B-02`；`B-01`/`B-03`/`B-04`/`B-05` 已关闭；N-09/N-10 为 NON-BLOCKING）。
  - **B-02 残留**：工具轮原始执行/SSE 循环已正确保留（`:252-258` 对应 `aichat.go:518-535`），但 T5 `:371` 将 `sanitizeToolCalls` 的结果错误描述为“畸形 call 被剔除”；真实实现（`ai.go:722-731`）保留全部 call、仅将非法 `arguments` 设为 `"{}"`。按 T5 字面断言会失败，按“剔除”改造则改变模型历史/行为；必须修正为“call 数量/ID/name 保留、arguments 归一 `"{}"`；tool.call 记录 raw 原始参数；执行/SSE/failures 不变”的可判定断言后再实施。
- **是否可进入用户批准与实施授权**：**否（当前不可进入）**。建议设计者仅需修正 V4 T5 畸形 call 断言并同步 N-09/N-10 文档细节（无需改变已关闭的 B-01/B-03/B-04/B-05 方案），提交后复审即可；复审通过后再由用户决定批准与实施授权。**本审查结论不代表用户批准/验收/实施授权**。
- **声明**：本次仅静态审查与只读检查，未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。`MANIFEST.md` V5 尚未登记 `DEL-124`，由 Maintainer 后续按治理流程更新（本次不修改）。
