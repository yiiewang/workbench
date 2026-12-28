# 事件与执行日志底座（P0-S2）实施结果独立审查报告

## 首屏摘要（面向人）

- **一句话结论**：实现整体符合 `DEL-120` V6 设计，迁移/E2E schema 摘要、`internal/events`、`*db.DB` Store、Chat/Pipeline/Job 影子接线与旧路径保持均通过静态核对，复跑全量测试、`-race`、`go build`、`go vet` 全部 PASS；但 **T5 核心验收断言未按设计落地**（测试只比较 `role`/长度，未逐项比较 `content`/`toolCalls`/`toolCallID`，且 `CreateAIRun` 失败、自省分支、cron/`execRunJob` 包装、注入失败 Store 等场景未覆盖），测试报告对 T5~T7 覆盖的表述超过实际断言，属 **BLOCKING 证据不足/验收不可验证项（I-01）**。整体结论 **FAIL**，代码静态核对未见明确功能错误，但需补强测试证据（并处理 N-01~N-05 非阻断项）后提请用户验收。
- **当前状态**：`DEL-129` 独立实施审查完成（静态审查 + 只读复跑测试）；实施/测试报告已读；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。
- **用户需要做什么**：要求实施/验证者补强 T5 严格断言与缺失场景测试（I-01），并酌情处理 N-01~N-05；重新执行全量/`-race` 并提交复审后，再提请用户验收。commit/push/deploy 仍需另行授权。
- **关键要点**：
  1. **I-01（BLOCKING）**：`internal/server/execution_shadow_test.go:155-185` 对 `DeriveMessages` 与第 2 次上游 payload 只断言 `Len` 和 `role`，未比较 `content`/`toolCalls`/`toolCallID`（与设计 V6 T5 “role/content/toolCalls/toolCallID 逐项”及 §9.4 “严格一致”不符）；`:291-296` 畸形 call 仅 `role` + `len>=`；无 `CreateAIRun` 失败不产生 execution、无自省（Reasoning/refine）影子测试、无 `execRunJob`/`execAIJob`/cron 包装测试、无注入失败 Store 的 server 路径测试；测试报告 `:30` 声称已覆盖这些但实际测试函数仅 7 个（`execution_shadow_test.go:102,188,246,299,347,389,421`）；
  2. **实现核对通过**：`internal/db/migrations/000032_execution_events.up/down.sql` 表/索引/字段/默认值/外键级联与 down 顺序符合设计；E2E 摘要常量（Entries=64、UpFiles=32、Bytes=30465、SHA=`749368de…c8828b`、Manifest=`b77a736d…b5218eb1f`、Confusable=`00c4b45f…99dc439`、`E2EMigrationsFinalVersion=32`、`e2eExpectedMigrationNames` 追加 000032、`migration_baseline_test.go` 加表和列）与 `internal/db` 测试全部通过；
  3. **`internal/events`/`*db.DB` 核对通过**：`normalizeExecution` 空 ID 自动 UUID、默认 Status/EventFormat/InputJSON、校验；`StartExecution` started 失败置 failed；`Recorder` nil-safe/degraded/Finish 仍尝试/Finish 后 Emit 拒绝/并发互斥；`DeriveMessages` 折叠规则/错误哨兵齐全（含 `ErrInvalidPayload`）；`*db.DB` 五方法、事务 seq、终态幂等/冲突、不存在错误、级联、`sql.ErrNoRows` 映射、`var _ events.Store = (*DB)(nil)` 均实现；
  4. **Server 接线核对通过**：`Server.execEvents` 由 `newWithDeps` 按 `ExecutionLog.IsEnabled()` 构造、`&Server{}` nil-safe；Chat 在 `CreateAIRun` 成功后创建 execution，`user.message`/工具轮 `assistant.message(toolCalls)`+`tool.call` raw+`tool.result`/审批/`run.finalContent`/统一 defer/失败 `assistant.attempt`/`req.Pet`；Pipeline 顶部 defer 覆盖 `CreatePipelineRun` 失败、`runErr`/`results` 赋值、`onStep` + `reconcile`、source/trigger ctx 传递且 `internal/pipeline` 未改；`runWith`/旧 SSE/`ai_runs`/`pipeline_runs`/`pipelineLive` 代码路径保持；
  5. **范围**：`git status` 仅见授权范围内源码/测试/配置/迁移/E2E 摘要/CHANGELOG/治理文档改动；未发现 `internal/pipeline/**`、前端、旧表结构、`go.mod` 修改；`internal/events/events_test.go` 合并了设计列出的 `derive_test.go`（实施报告已说明，非授权外文件）；`internal/server/aijob_trigger.go` 未改（设计列边界但实际由 `execAIJob`/`execRunJob` 完成 source 包装，无需改动）。
- **未决问题 / 风险**：I-01 测试证据；N-01 `canonicalJSON` 用 `json.Compact(raw)` 而非设计定义的 `json.Marshal(v)`（对任意原始 payload 的键序/转义不严格等价，生产 Recorder 生成 payload 下一致）；N-02 其他测试/报告精度；N-03 `normalizeExecution` 显式非法 UUID 未校验；N-04 `onStep` 在 Runner 锁内同步写 DB 的延迟；N-05 `derive_test.go` 命名/报告措辞。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-129` |
| Stage | `2026-12-25_execution-event-log` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-25 |
| 文档类型 | `IMPLEMENTATION_REVIEW` |
| 审查对象 | `DEL-127` 实施结果（`DEL-120` V6 实现） |
| 授权依据 | `DEL-126` / `DEC-20261225-008`（批准 V6 + 实施/测试授权；不含 commit/push/deploy） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer，未参与 P0-S2 设计、实施或测试报告编写；仅依据只读设计/治理文档、源码、测试及只读复跑结果独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户验收、批准或 commit/push 授权。 |
| 本轮结论 | **FAIL**（1 项 BLOCKING：I-01 测试证据不足/验收不可验证；N-01~N-05 为 NON-BLOCKING） |

---

## 审查对象与证据

| 类别 | 路径 | 版本/说明 |
|---|---|---|
| 设计 V6 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_execution-event-log/design/DESIGN_EXECUTION_EVENT_LOG.md` | `DEL-120` V6（`DEL-125` CONDITIONAL PASS 后勘误） |
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-25_execution-event-log/MANIFEST.md` | V8 |
| 授权记录 | `.../decisions/DECISION_RECORD_EVENT_LOG_APPROVAL_AUTH.md` | `DEL-126` / `DEC-20261225-008` |
| 实施报告 | `.../implementation-reports/IMPLEMENTATION_REPORT_EXECUTION_EVENT_LOG.md` | `DEL-127` V1 / SUBMITTED |
| 测试报告 | `.../test-reports/TEST_REPORT_EXECUTION_EVENT_LOG.md` | `DEL-128` V1 / SUBMITTED |
| 源码基线 | git `HEAD` = `1f64d19`；工作区变更见“范围核对” | 只读 |
| 新增/修改实现 | `internal/db/migrations/000032_execution_events.{up,down}.sql`、`internal/db/execution_events.go`、`internal/db/execution_events_test.go`、`internal/events/{events.go,derive.go,events_test.go}`、`internal/server/execution_shadow.go`、`internal/server/execution_shadow_test.go`；`internal/config/{config.go,config_test.go}`、`config.yaml`、`internal/db/{e2e_schema_digest.go,e2e_bootstrap.go,e2e_schema_digest_test.go,migration_baseline_test.go}`、`internal/server/{aichat.go,ai.go,pipeline.go,pipeline_http.go,aitools.go,aijob_exec.go,server.go,app.go}`、`CHANGELOG.md`、治理文档 | 只读核对 |

---

## 方法与限制

1. **逐项对照**：按设计 V6 `§3/§4/§5/§6/§7/§8/§9` 核对迁移、`internal/events`、`*db.DB`、Server 接线、E2E schema 摘要与测试设计。
2. **只读复跑**：执行用户指定的全量测试、`-race`、构建、`go vet`（结果见下）；未修改任何文件；未运行 T10 真实端口启动烟测。
3. **限制**：设计/实现静态审查 + 本地测试复跑；不验证真实模型/外部服务/浏览器链路；不替代用户验收。

---

## 设计与实现对照

### 1. 迁移 `000032` 与 E2E schema 摘要

- `internal/db/migrations/000032_execution_events.up.sql:1-40`：
  - `executions` 字段/默认值（`status`、`parent_execution_id`、`session_id`、`run_id`、`trigger`、`input_json`、`output_json`、`error`、`event_format`、`started_at`/`updated_at` datetime('now')）与设计 §3.1 一致；4 个索引齐全；
  - `execution_events` 字段/`PRIMARY KEY (execution_id, seq)`/`FOREIGN KEY ... ON DELETE CASCADE`/kind 索引与设计 §3.2 一致；无 `domain_events`；无 `BEGIN/COMMIT`/`IF NOT EXISTS`；
  - `000032_execution_events.down.sql:1-3` 先 `DROP execution_events` 再 `DROP executions`；
  - 核对 `internal/db/e2e_schema_digest.go:15-22,70`：`ExpectedMigrationSchemaEntries=64`、`UpFiles=32`、`Bytes=30465`、三条 SHA 常量与 `canonicalMigrationSchemaFiles` 末项 `000032_execution_events.up.sql:1778` 一致；`e2e_schema_digest_test.go:19` 注释更新为 64/32/32；
  - 核对 `internal/db/e2e_bootstrap.go:29-30,33-65`：`E2EMigrationsFinalVersion=32`、`E2EExpectedSchemaSHA256=749368de…c8828b`、`e2eExpectedMigrationNames` 追加 `000032_execution_events.up.sql`；
  - `internal/db/migration_baseline_test.go:16-18,36` 加 `executions`/`execution_events` 表与 `executions.event_format`/`execution_events.payload_json` 列；
  - `internal/db/execution_events_test.go:14-38` 验证两表/五索引及 down 删除两表；全量测试与 E2E `TestOpenE2E*`/`TestE2E*` 通过。
  - **结论**：迁移与 E2E schema 摘要与设计一致、准确，无阻断。

### 2. `internal/events`

- `internal/events/events.go:15-57`：全部错误哨兵（含 `ErrInvalidPayload`）、kind/status/source 常量、Execution/Event/Store/Service/Recorder 类型与设计一致；`Store` 5 方法齐（`:92-98`）。
- `normalizeExecution`（`:112-141`）：空 `ID` 自动 `uuid.NewString()`（既有 `google/uuid`）、OrgID/UserID>0、Kind∈{agent,workflow}、Source 非空、Status 默认 running、EventFormat<=0→1、InputJSON 空/nil→`{}` 且 JSON 有效、OutputJSON 默认 `{}`；与 V6 `:159-163` 一致。
- `Service.StartExecution`（`:143-174`）：disabled 返回 `(nil,nil)`；CreateExecution → 构造 started payload（`input` 为 raw JSON）→ AppendEvent；started 失败 best-effort `FinishExecution(failed)` 并返回错误；成功返回带 `executionID` 的 Recorder。
- `Service.GetExecution/Messages`（`:176-200`）：disabled 返回 `ErrDisabled`；Messages 经 GetExecution 校验 `EventFormat != EventFormatV1` → `ErrUnsupportedEventFormat` → ListEvents → DeriveMessages。
- `Recorder`（`:202-325`）：nil-safe（Emit/Finish/ExecutionID）；`degraded`/`degradedErr` 由 `mu` 保护；`finished atomic.Bool`；Emit 串行，degraded 短路，Finish 即使 degraded 仍调用 `FinishExecution` + 写 `execution.finished`，Finish 后 Emit 返回 `ErrRecorderFinished`，重复 Finish 返回 nil；`marshalPayload` 拒绝非法 JSON 返回 `ErrInvalidPayload`；`Recorder` 行为与设计 §4.1 一致。
- `internal/events/derive.go:9-89`：`ToolCall`/`Message` 类型、`DeriveMessages` 严格递增 seq（非递增 `ErrEventOrder`）、user/assistant/tool.result 折叠、tool.call/元事件/审批/step/attempt 忽略、未知 kind ignorable 处理、`canonicalJSON`；
  - **N-01（非阻断）**：`canonicalJSON(raw)`（`:79-88`）使用 `json.Compact` 保留原始键序/转义，而设计 V6 `:207` 定义为 `json.Marshal(v)` 的紧凑字节串；对 Recorder 生成的 payload（`json.Marshal` 已规范）等价，但对任意手工/外部 payload（空格、非规范键序、未转义 HTML）不严格等价；建议改为解码后 `json.Marshal` 或明确“输入已为规范 JSON”的契约。
  - `derive.go` 未单独设置 `ErrInvalidPayload` 触发 `json.Marshal` 失败路径，只对非法 JSON `json.Compact` 返回错误；与设计“json.Marshal 失败返回 ErrInvalidPayload”边界略不同（实际非法 raw JSON 已由 `json.Compact` 捕获），N-01 同源。
- **测试核对**：`internal/events/events_test.go:15-75` 覆盖 Derive 正常/错误/多工具/未知 kind/非法 JSON；`:168-338` 覆盖 disabled、normalize、StartExecution started 失败、Recorder degraded/Finish/Finish 后 Emit/并发 Emit/-race；`:333-338` nil service。**T3/T4 基本兑现**。

### 3. `internal/db/execution_events.go`

- `var _ events.Store = (*DB)(nil)`（`:15`）编译期确认实现五个方法；
- `CreateExecution`（`:29-63`）：空 ID 拒绝（`ErrInvalidPayload`）、默认 Status running/EventFormat 1/InputJSON `{}`/OutputJSON `{}`、JSON 合法性校验；写入字段与设计一致；
- `GetExecution`（`:65-86`）：SELECT 全部字段，`sql.ErrNoRows`→`ErrExecutionNotFound`；
- `AppendEvent`（`:88-146`）：校验 execution ID/kind、payload JSON；事务内校验 execution 存在（未知返回 `ErrExecutionNotFound`）、`COALESCE(MAX(seq),0)+1` 分配 seq、插入、读取 ts、更新 executions.updated_at、提交；返回带 seq/ts/payload 的 Event；
- `FinishExecution`（`:148-188`）：校验终态 status（非法 `ErrInvalidPayload`）、output JSON；事务读取 status，不存在 `ErrExecutionNotFound`；已终态同状态幂等返回 nil、不同终态 `ErrExecutionTerminal`；running→终态更新 status/output/error/finished_at/updated_at；
- `ListEvents`（`:190-217`）：按 seq 升序、afterSeq 游标、limit<=0 不限；返回 `Err`；
- 单连接 `db.Open`（`internal/db/db.go:148-152`）下事务串行；测试 `execution_events_test.go` 覆盖迁移/down/默认/seq/分页/非法 JSON/终态幂等/冲突/未知/级联；**实现符合设计，无阻断**。

### 4. Server 接线与行为等价

- **装配 B-05**：`internal/server/server.go:37-40` 新增 `execEvents *events.Service`（nil 注释）；`internal/server/app.go:87-90` `newWithDeps` 在 `deps.Cfg != nil && deps.DB != nil && deps.Cfg.ExecutionLog.IsEnabled()` 时 `events.NewService(deps.DB,true)`；`New`/`NewAssembleOnly`/`NewFromApp` 共用；`&Server{}` nil-safe；config `ExecutionLogConfig.Enabled *bool`/`IsEnabled`/`mergeConfig`（`config.go:30-37,702-707`）与 `config.yaml:143-146` 符合设计；测试 `TestExecutionShadowDisabledAndNilSafe` 验证关闭零写入/nil-safe。
- **Chat B-02**：
  - `aichat.go:81-99` 在 `CreateAIRun` 成功后执行 `startExecution`（`Execution{Kind:agent, Source:chat|pet, Trigger:chat|pet_chat, SessionID, RunID, InputJSON}`），设置 `run.execRecorder`，更新 `runCtx = withExecutionRecorder(...)`/`ctx.Values().Set(aiRunCtxKey, runCtx)`，写 `user.message`；`CreateAIRun` 失败直接 return 不产生 execution；
  - `aichat.go:107-124` 现有 `runStatus` defer 统一写 `assistant.message`（`run.finalContent` 非空时）或 `assistant.attempt`，并 `rec.Finish(done/failed)`；使用 3s background ctx，不随 `runCtx` 取消；`run.flush("running")` 不触发 Finish；
  - `aichat.go:269` 普通最终轮 `run.finalContent = res.Content`；`:709` 自省最终轮 `run.finalContent = current`（`streamAIChatRefine` 内 final 轮 `res.Content`）；未用累计 `run.content`；
  - `aichat.go:547-590` 保持 `calls := sanitizeToolCalls(res.ToolCalls)` 仅用于 `msgs`；影子 `assistant.message{content:res.Content,toolCalls:eventToolCalls(calls)}`；仍遍历原始 `res.ToolCalls` 发 SSE/执行/统计 failures；每个原始 call 写 `tool.call{id,name,arguments raw}`；结果后写 `tool.result{id,name,result}`；`resultJSON` 仍用 `json.Marshal(result)`；
  - `ai.go:1217-1268` 在审批四个 `emitRunEvent` 点同步 `emitApprovalShadow` 写 `approval.request`/`approval.resolved`，payload 与源一致；
  - `ai.go:68-73` `aiRunState` 新增 `execRecorder`/`finalContent`。
- **Pipeline B-03**：
  - `internal/server/pipeline.go:325-360` 顶部计算 `inputJSON`、`source/trigger := executionSourceFromContext`、`parentExecID := executionIDFromContext`，`startExecution`，声明 `var results/runErr`，defer 按 `runErr` Finish done/failed，`CreatePipelineRun` 失败赋 `runErr=err` 后返回，覆盖早退；
  - `:360-365` `if rec != nil { ctx = withExecutionRecorder(ctx, rec) }`；`tracker := newExecutionStepTracker(rec)`；
  - `:416-424` `runner.Run(ctx, def, rctx)` 用 `=` 赋值（无 `:=` 遮蔽），`tracker.reconcile(results)` 在返回后执行；`onStep` 回调保持 `pipelineLive.update` 并调用 `tracker.observe`；
  - `execution_shadow.go:105-179` tracker 按 `running/attempt`、`ok/failed`、`skipped` 差分写 `step.started/step.finished/step.skipped`，`reconcile` 补终态；未改 `internal/pipeline`；
  - `pipeline.go:595` `execRunPipeline` 包装 `withExecutionSource(..., SourceTool,"tool")`；`pipeline_http.go:91` `handlePipelineRun` `SourceAPI,"api"`；`aitools.go:1618` `execRunJob` `SourceJob,"job"`；`aijob_exec.go:95-99` `execAIJob` `SourceJob, jobTrigger`（cron→"cron"）；`withExecutionSource` 保留 parent recorder，source/trigger 与设计 §5.4 一致。
- **旧路径**：`emitRunEvent`/SSE 顺序/内容、`ai_runs` flush、审批、`pipelineLive`/`pipeline_runs`、`pipeline` 包执行语义均未改；`runWith`/S1 Core 未改；`config.yaml` 默认 execution_log 开启；无新路由/前端/依赖。
- **N-04（非阻断）**：`executionStepTracker.apply` 在 `internal/pipeline/pipeline.go:561-567` 的 Runner `mu` 内同步调用 `Recorder.Emit` 写 DB（`execution_shadow.go:124-179`），会延长锁持有/并行步骤延迟；设计已接受该风险，建议后续考虑内存暂存或异步批写。

### 5. 测试证据与命令记录

#### 本次只读复跑（2026-12-25，工作区未修改）

| # | 命令 | 结果 |
|---|---|---|
| 1 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/events ./internal/db ./internal/server/ ./internal/config/... ./internal/pipeline/... ./cmd/workbench -count=1` | **PASS**（events 0.008s、db 5.379s、server 27.342s、config 0.009s、pipeline 1.215s、cmd/workbench 0.208s） |
| 2 | `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/events ./internal/db ./internal/server -run 'TestRecorder\|TestExecution\|TestShadow\|TestDerive\|TestService\|TestMessages\|TestStartExecution' -count=1` | **PASS**（events 1.026s、db 1.370s、server 10.284s） |
| 3 | `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...` | **PASS**（`BUILD_OK`） |
| 4 | `CGO_ENABLED=1 go vet -tags sqlite_fts5 ./...` | **PASS**（`VET_OK`） |
| 5 | T10 启动烟测（报告 `:23` 自述 `/` 200、`/api/userinfo` 401、schema version=32） | 本次**未独立启动二进制复核**（需执行者补充可复现记录；不虚构结果） |

#### T1~T10 兑现核对

- **T1**：`internal/db/execution_events_test.go:14-38` 表/五索引/独立临时库 down 删除两表；`migration_baseline_test.go` 更新；**兑现**。
- **T2**：`execution_events_test.go:40-111` Create 默认、seq 1..N、List 分页、payload 非法拒绝、Finish running→done/同状态幂等/不同终态冲突/未知 execution、级联删事件、Store 直接空 ID/非法 input/output 校验；**兑现**（未直接断言 `updated_at` 变化/不变，但静态实现一致）。
- **T3/T4**：`events_test.go:15-75,168-338` Derive 正常/错误/多工具/未知 kind/ignorable/乱序/空/非法 payload；Service disabled/normalize/started 失败；Recorder payload 非法/degraded 短路/Finish degraded 仍尝试/重复 Finish/Finish 后 Emit/并发 Emit/null service；`Messages` format 校验；**基本兑现**（未测试显式非法 UUID 格式、FinishExecution 失败后 behavior，属 N-02/N-03）。
- **T5**：`execution_shadow_test.go:102-297` 有事件顺序、Pet source、失败 attempt、畸形 call payload 字符串等，但 **严格断言未兑现（I-01）**：
  - `:176-179` 只 `assert.Equal(round2Msgs[i]["role"], derivedTool[i].Role)`，未比较 `content`/`toolCalls`/`toolCallID`；`:183-185` 只检查长度与最终 role/content；
  - `:291-296` 畸形 call 仅 `len>=` + role，未比较消息内容、未验证 `failures`/SSE 与改造前一致；
  - 无 `CreateAIRun` 失败不产生 execution 测试；无 `Reasoning`/`streamAIChatRefine` 自省影子测试；无 `runAIChatToolRound` 多工具/失败计数完整断言。
- **T6**：`TestExecutionShadowPipelineSteps`（ok/if skip/failed/upstream skip 计数 + `execution.finished` + `pipeline_runs` 不变）、`TestExecutionShadowPipelineRetryAndEarlyFailure`（retry 2 started/1 finished + 早退 failed）、`TestExecutionShadowParentAndSourceContext`（嵌套 parent tool source）；**较好兑现**；未直接验证 `pipelineLive` snapshot 不变，但代码路径未改且全量既有测试通过。
- **T7**：`TestExecutionShadowDisabledAndNilSafe` 覆盖 enabled=false 零写入、默认非 nil、`&Server{}` nil-safe；**未覆盖**设计 T7 的 `NewFromApp` 路径 enabled=false、注入失败 Store 时 chat/pipeline 主流程仍成功、`execRunJob`/`execAIJob`/cron source/trigger 实际包装；`TestExecutionShadowChatWithTool` 有 `orgID` 无意义断言（`:140`）；`NewFromApp` 条件构造静态代码正确但测试证据缺失。
- **T8**：全量测试包含 `./internal/db`/`./internal/server`，E2E 测试无 skip；摘要常量与 `TestMigrationSchemaDigest_*`/`TestOpenE2EFreshBootstrap`/`TestE2E*` 通过；**兑现**。
- **T9**：命令 #1~#4 本次复跑 PASS；`-race` 命令包含 core 相关测试；**兑现**。
- **T10**：报告自述启动烟测通过；本次未启动二进制复核；**自述证据，不独立确认**。

#### 测试质量/报告一致性

- 新增测试真实执行、无真实外部网络依赖（server 测试用 `httptest` 本地 stub）；`-race` 通过；但 **测试报告 `:30` 声称 T5~T7 覆盖“两段 Derive 断言/嵌套 parent/source/enabled=false/nil-safe”等，实际 T5 断言仅比较 role/长度、T7 未覆盖 NewFromApp/failure Store/cron 包装**；测试报告结论超出实际断言，构成 I-01。
- 无基线回归测试失败；`go test` 全量通过，但通过不等于严格验收断言已存在。

---

## 范围核对

`git status --short` 所示变更：
- 修改：`CHANGELOG.md`、`config.yaml`、`internal/config/{config.go,config_test.go}`、`internal/db/{e2e_bootstrap.go,e2e_schema_digest.go,e2e_schema_digest_test.go,migration_baseline_test.go}`、`internal/server/{ai.go,aichat.go,aijob_exec.go,aitools.go,app.go,pipeline.go,pipeline_http.go,server.go}`、治理文档（`STAGES.md`、`MANIFEST.md`）；
- 新增：`internal/db/execution_events.go`、`internal/db/execution_events_test.go`、`internal/db/migrations/000032_execution_events.{up,down}.sql`、`internal/events/{events.go,derive.go,events_test.go}`、`internal/server/execution_shadow.go`、`internal/server/execution_shadow_test.go`、阶段治理子目录。
- 与设计 §6 边界/用户清单一致；**未发现 `internal/pipeline/**`、前端、旧表结构、`go.mod`/`go.sum`、HTTP 路由变更**；`internal/server/aijob_trigger.go` 未改但 source 包装已在 `execRunJob`/`execAIJob` 实现，无范围外改动。`internal/events/derive_test.go` 未单建，测试合并于 `events_test.go`（实施报告 `:40` 已说明；文件命名偏差属 NON-BLOCKING）。

---

## 发现清单

| 编号 | 级别 | 主题 | 证据 |
|---|---|---|---|
| **I-01** | **BLOCKING** | T5 核心严格断言未落地、测试报告覆盖表述超出实际，核心验收不可验证 | `internal/server/execution_shadow_test.go:155-185,291-296`；`TEST_REPORT_EXECUTION_EVENT_LOG.md:30`；`DESIGN_EXECUTION_EVENT_LOG.md:211-214,372`；`:378-384` |
| N-01 | NON-BLOCKING | `canonicalJSON` 用 `json.Compact(raw)` 非设计定义的 `json.Marshal(v)`，对非规范原始 payload 不严格等价 | `internal/events/derive.go:79-88`；设计 V6 `:207` |
| N-02 | NON-BLOCKING | 测试/报告覆盖缺口：`CreateAIRun` 失败、自省分支、`execRunJob`/`execAIJob`/cron、失败 Store server 路径、`NewFromApp` 开关、`failures`/SSE 前后对比未独立覆盖；`orgID` 无意义断言 | `internal/server/execution_shadow_test.go:102,188-244,246-297,347-387,421-442`；`TEST_REPORT_EXECUTION_EVENT_LOG.md:30` |
| N-03 | NON-BLOCKING | `normalizeExecution` 仅校验 ID 非空/自动生成，不校验显式 ID UUID 格式；设计“UUID 格式非法由 Store 主键冲突”表述不精确 | `internal/events/events.go:112-140`；`internal/db/execution_events.go:29-33`；设计 V6 `:160` |
| N-04 | NON-BLOCKING | `onStep` 在 Runner `mu` 内同步 `Recorder.Emit` 写 DB 的延迟/锁持有风险（设计已接受） | `internal/server/execution_shadow.go:116-179`；`internal/pipeline/pipeline.go:561-567`；`DESIGN...:300` |
| N-05 | NON-BLOCKING | `derive_test.go` 未按设计文件边界单建（合并 `events_test.go`）；测试报告仅列 `events_test.go` | `IMPLEMENTATION_REPORT...:40`；`TEST_REPORT...:27-30` |

### I-01（BLOCKING）详细说明

- **位置/证据**：
  - 设计 V6 `:211-214` T5 明确两段：工具轮后 `DeriveMessages(events)` 必须等于第 2 次上游请求 payload 过滤 system 后的 messages；结束后必须等于该序列 + 最终 `assistant{content: run.finalContent}`；`:372` 进一步要求 `role/content/toolCalls/toolCallID 逐项` 且畸形场景执行/SSE/failures 不变；§9.4 `:384` 要求“严格一致”。
  - 实际 `internal/server/execution_shadow_test.go:155-185`：
    ```
    require.Len(t, derivedTool, len(round2Msgs))
    for i := range round2Msgs {
        assert.Equal(t, round2Msgs[i]["role"], derivedTool[i].Role)
    }
    ```
    只比较 `role`（且 `round2Msgs` 使用 `tool_calls`/`tool_call_id` JSON 键，而 `Derived` 使用 `ToolCalls`/`ToolCallID`），未比较 `content`、工具名/参数、`toolCallID`，也未断言 `tool_calls` 完整结构；`:183-185` 只断言长度和最终 role/content，未复验全部序列；
  - `:291-296` 畸形 call 仅 `len >=` 和 `role`，未比较 `assistant.message` 内容/工具调用（仅 `:287-288` 用字符串包含 arguments）、未断言 `tool.result`、未比较 `failures`/SSE 响应与改造前一致；
  - 缺失场景：`TestExecutionShadowChat...` 无 `CreateAIRun` 失败 no-execution 测试；无 `req.Reasoning=true` 自省测试（无法验证 `streamAIChatRefine` 设置 `run.finalContent` / 草稿不写事件）；无 `execRunJob`/`execAIJob`/cron source/trigger 包装测试；无注入失败 Store 的 chat/pipeline 主流程成功测试；`TestExecutionShadowDisabledAndNilSafe` 仅用 `New` 未直接测 `NewFromApp`；测试报告 `:30` 却列称覆盖“两段 Derive 断言/嵌套 parent/source”等。
- **影响**：T5 的严格等价断言是设计 §9.4 验收核心；现有测试无法证明 `DeriveMessages` 的 content/toolCalls/toolCallID 与模型历史一致，也无法覆盖上述关键路径；测试报告结论不能作为验收证据；若未来代码在该路径回归，测试不会失败。
- **建议**：
  1. 在 `TestExecutionShadowChatWithTool` 对 `round2Msgs` 与 `derivedTool` 逐项比较：role、content（`assistant` 的 `Content`/`tool_calls[].function.name/arguments` 映射、`tool` 的 `tool_call_id`/content），以及 `allMsgs` 与 `round2Msgs + final assistant` 完整逐项相等；
  2. 畸形 call 测试断言：`assistant.message.toolCalls` 保持 call 数量/ID/name、arguments 为 `"{}"`；`tool.call` raw `"{bad"`；`tool.result` 与 `DeriveMessages` 一致；`failures`/SSE `tool_call`/`tool_result`/`ai_runs` 与改造前基线一致；
  3. 补 `CreateAIRun` 失败（可用关闭/只读 DB 或失败注入）无 execution；补 Reasoning 自省最终稿/草稿不写事件；补 `execRunJob`/`execAIJob`/cron source/trigger 与 `NewFromApp` enabled=false、失败 Store server 路径；
  4. 补齐后重跑全量/`-race` 并更新测试报告，删除“已覆盖”但实际未断言的陈述。

### NON-BLOCKING 详情

#### N-01 — `canonicalJSON` 语义偏差

- **证据**：`internal/events/derive.go:79-88` 对 `json.RawMessage` 使用 `json.Compact`，未按设计 V6 `:207` 的“`json.Marshal(v)` 紧凑字节串”对值重新编码；例如事件 payload 中 `result` 为 `{"b":1, "a":2}`（空白/非规范键序）时 `json.Compact` 返回 `{"b":1,"a":2}`，而 `json.Marshal(map)` 会输出 `{"a":2,"b":1}`；未转义 HTML 字符也可能不同。生产路径由 `Recorder.Emit` 的 `json.Marshal(payload)` 生成 payload，故当前 Chat/Pipeline 路径通常一致；纯函数 `DeriveMessages` 对任意输入不完全满足设计定义。
- **影响**：对非规范/外部导入事件可能生成与 `json.Marshal(result)` 不一致的 `tool` 消息内容；当前生产事件不触发。
- **建议**：将 `canonicalJSON` 改为解码为 `any` 后 `json.Marshal`（保留数字需注意 UseNumber），或明确“输入 payload 已由 Recorder 规范序列化”的契约并在 T3 增加空白/键序用例；保持与 `string(resultJSON)` 严格一致。

#### N-02 — 测试覆盖与报告精度

- **证据**：见 I-01 中缺失场景；`execution_shadow_test.go:140` `assert.Equal(t, orgID, int64(orgID))` 为无意义断言；T7 未实测 `NewFromApp`/失败 Store；T5 未实测多工具/失败计数/SSE/`ai_runs` 不变；测试报告 `:30` 声称 T5~T7 覆盖超过实际。
- **影响**：回归保护不足，验收报告可信度下降；不影响当前代码静态正确性。
- **建议**：按 I-01 补强并更新测试报告；补充 `orgID`/`userID` 实际断言（`shadowExecRow` 可增字段或查库）。

#### N-03 — 显式 ID UUID 格式/Store direct 契约

- **证据**：`events.normalizeExecution`（`events.go:112-140`）只对空 ID 自动生成 UUID，对显式非 UUID 字符串不拒绝；设计 V6 `:160` 写“UUID 格式非法或重复由 Store 主键冲突报错”，但 SQLite `TEXT PRIMARY KEY` 不校验格式，`CreateExecution` 仅校验非空；`T4` 只测自动生成/其他校验，未测非法显式 ID。
- **影响**：契约文档与实际行为不完全一致；不影响正常 UUID 调用。
- **建议**：明确显式 ID 允许任意非空追踪 ID（修正设计文本）或增加 UUID 解析校验并补 T4；`Store.CreateExecution` 直接空 ID 已拒绝且已测（`execution_events_test.go:105-106`）。

#### N-04 — `onStep` 同步写 DB 性能

- **证据**：`execution_shadow.go:124-179` 在 `tracker.apply` 内同步 `Recorder.Emit` 写 SQLite；`onStep` 由 `internal/pipeline/pipeline.go:561-567` 在 Runner `mu` 内调用；设计 `:300` 已注明该行为并接受风险。
- **影响**：多步骤/并行步骤下写放大和锁持有延长；不改变功能语义（`Recorder` 失败降级）。
- **建议**：若性能观测不可接受，后续改为内存队列/批量写；当前按设计接受。

#### N-05 — 测试文件命名/报告

- **证据**：设计 §6 列 `internal/events/derive_test.go`，实际只有 `events_test.go`（包含 `TestDeriveMessages*`）；实施报告 `:40` 说明；`TEST_REPORT` 覆盖说明仅列 `events_test.go`。
- **影响**：无语义影响；与文件边界文本有轻微偏差。
- **建议**：在治理文档记录该命名合并或补 `derive_test.go`（非必须）。

---

## 结论与验收建议

- **整体结论**：**FAIL**（1 项 BLOCKING：`I-01` T5 严格断言/测试证据不足；N-01~N-05 为 NON-BLOCKING）。
  - **实现本身**：迁移/`internal/events`/`*db.DB` Store/Server 接线/E2E schema 摘要与范围控制静态核对符合设计，全量测试、`-race`、构建、`go vet` 复跑通过；未发现明确的功能性代码缺陷（除 N-01 边界语义、N-03 文档契约）。
  - **阻断原因**：设计 V6 T5 的核心“两段严格等价”及关键场景未被测试断言证明，测试报告表述超出实际；按验收标准 §9.4 不能直接以现有证据验收。
- **验收建议**：
  1. 先按 I-01 补强 T5 严格断言与缺失场景测试，重新运行 `go test`/`-race` 并更新测试报告；
  2. 处理 N-01（`canonicalJSON` 与 `json.Marshal` 等价性或契约说明）、N-02~N-05；
  3. 复审通过后，再由用户进行验收；T10 启动烟测建议补充可复现命令/日志记录；**本报告不代表用户验收、批准或 commit/push 授权**。
- **声明**：本次仅静态审查 + 只读复跑指定命令，未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件；`MANIFEST.md` V8 中 `DEL-129` 状态仍为 `NOT_CREATED`，由 Maintainer 后续治理更新（本次不修改）。
