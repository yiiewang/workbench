# 事件与执行日志底座（P0-S2）详细设计独立审查报告

## 首屏摘要（面向人）

- **一句话结论**：设计在范围控制、迁移兼容与旧路径不改的总体方向上成立，但存在 **5 项 BLOCKING 设计缺陷（B-01~B-05）**：`internal/events` 接口无法实现 `Messages` 的 `event_format` 校验；Chat/`emitRunEvent` 接线点无法产出要求的 `user.message`/`assistant.message` 及终态/取消语义；`runPipeline` 的 `exec` 回调无法产生 `step.skipped`/重试事件且事件目录自相矛盾；`deriveMessages` 对 `tool.call`/`toolCalls` 的折叠规则自相矛盾且与真实 payload 形态不一致；`events.Service` 与 S1 `Core`/`Server` 的装配关系完全未定义。**整体结论 FAIL，不建议进入用户批准与 S1 之后的实施授权**；需修订设计后重新独立审查。
- **当前状态**：`DEL-121` 独立设计审查完成（仅静态只读核对；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；设计 `DEL-120` V1 待审，实施未授权。
- **用户需要做什么**：要求设计者按本报告修订 `DEL-120`（重点 B-01~B-05），明确接口/接线/事件语义与 S1 Core 的装配关系并补足 T1~T10 可验证断言后重新提交审查；在阻断项关闭前不要批准实施或授权实施。
- **关键要点**：
  1. **B-01**：`Store`（设计 `:140-145`）没有 `GetExecution`/读取 `executions.event_format` 的方法，但 §4.2 `:175` 要求 `Messages` 对 `event_format != 1` 返回 `ErrUnsupportedEventFormat`；同时 `Service` 无结构/构造器定义，配置开关与 `Service` 绑定方式缺失；
  2. **B-02**：设计 `:203,209` 称 `emitRunEvent` 映射 `user.message`（首条用户消息）/`assistant.message`（结束时）/失败 `assistant.attempt`，但实际 `emitRunEvent`（`internal/server/ai.go:88-96`）只接收 SSE 事件名；用户消息在 `req.Messages`、助手正文在 `run.content`（`aichat.go:74,90-98,200-253,507-533,557-660`），`run.flush` 在 running 期间被反复调用（`ai.go:81-86,98-110`）；设计未定义这些数据来源、调用点及失败/取消/自省/早退路径的 execution 终态；
  3. **B-03**：§5.1 `:204` 把 `step.skipped`/`step.failed` 放在 `runPipeline` 的 `exec` 回调内，但 `internal/pipeline/pipeline.go:543-728` 的 `if`/`when`/上游失败 skip 不调用 `exec`，`exec` 只在执行尝试时调用（重试多次）；§4.2 `:171-172` 只有 `step.started/step.finished/step.skipped`，不存在 `step.failed`；T6 的 skip/failure/retry 断言无法按设计实现；
  4. **B-04**：§4.3 `:193` 对 `tool.call` 的规则先称“不单独产生消息（由相邻 `assistant.message.toolCalls` 或保留顺序决定）”，随即“设计采用后者：`tool.call` → `Role:"assistant", ToolCalls:[call]`”，自相矛盾；实际 `tool_call` 是逐个 `aiToolCall` 事件（`aichat.go:522`，`aiToolCall` 结构 `ai.go:208-213`），而 `assistant.message` 又声明可带 `toolCalls`（`:166`），`tool.result` 设计 payload 也与实际 `{id,name,result}`（`aichat.go:529-533`）不一致；T5 “与 stub payload 模型可见消息语义一致”无可执行的唯一判定；
  5. **B-05**：设计未说明 `events.Service` 如何装配进 S1 的 `Server`/`core.App`（无 `Server` 字段/构造器/核心服务/模块，也未声明延期）；`Server` 现状无事件字段（`internal/server/server.go:29-71`），`NewFromApp`/`newWithDeps`（`internal/server/app.go:91-134`）与大量 `&Server{}` 测试字面量需要明确 nil 安全与 legacy/NewFromApp/runWith 路径装配。
- **未决问题 / 风险**：E2E schema 摘要更新清单中 `ConfusableSchemaHexTextSHA256` 未显式点名（测试会校验）；`Recorder` 降级/错误返回语义、`execution.started/finished` 与状态更新原子性、同步影子写性能/默认 true 对既有测试的影响、`source` 的 pet/mail_advice 与 job 触发优先级未明确（均列 NON-BLOCKING）。
- **核对通过项**：迁移 `000032` 命名/无 `BEGIN/COMMIT` 符合现有 `migrate.go:48-50`（`NoTxWrap=true`）与既有迁移风格；`db.Open` 已 `_foreign_keys=on` 且 `SetMaxOpenConns(1)`（`db.go:148-152`）；`execution_log.enabled` 采用 `*bool` + `IsEnabled()` 与现有 `EmailAdviceConfig` 模式一致（`config.go:61-70,560-581`）；设计已识别 `E2EMigrationsFinalVersion`/`e2eExpectedMigrationNames`/`e2e_schema_digest.go`/`E2EExpectedSchemaSHA256`/`migration_baseline_test.go` 的联动方向。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-121` |
| Stage | `2026-12-25_execution-event-log` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-25 |
| 文档类型 | `DESIGN_REVIEW` |
| 审查对象 | `DEL-120` 事件与执行日志底座（P0-S2）详细设计 V1 |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer，未参与 P0-S2 设计或实施；仅依据只读设计/治理文档、S1 基线、上游架构与现状源码独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或实施授权。 |
| 本轮结论 | **FAIL**（5 项 BLOCKING：B-01~B-05；另列 NON-BLOCKING 项 N-01~N-05） |

---

## 审查对象、版本与路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-25_execution-event-log/MANIFEST.md` | V2 |
| 详细设计（受审） | `/data/workspace/workbench/.project-execution/stages/2026-12-25_execution-event-log/design/DESIGN_EXECUTION_EVENT_LOG.md` | `DEL-120` V1 / SUBMITTED |
| 决策记录 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_execution-event-log/decisions/DECISION_RECORD_EVENT_LOG_DESIGN_SCOPE.md` | `DEL-119` V1 / ACCEPTED |
| 上游目标架构 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_dsh-architecture-design/design/DESIGN_WORKBENCH_TARGET_ARCHITECTURE.md` | `DEL-102`（Part 4.4/Part 5/P0-S2） |
| S1 基线 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_core-foundation/baseline/BASELINE_CORE_FOUNDATION_V1.md` | `BASELINE-CORE-FOUNDATION-V1` |
| 源码基线 | git `HEAD` = `1f64d19`（与设计证据仓库一致） | 只读核对 |
| 重点核对源码 | `internal/server/{aichat.go,ai.go,aijob_agent.go,pipeline.go,pipeline_http.go,aitools.go,aijob_exec.go,aijob_trigger.go,pipeline_live.go,server.go}`、`internal/pipeline/pipeline.go`、`internal/db/{db.go,migrate.go,e2e_schema_digest.go,e2e_schema_digest_test.go,e2e_bootstrap.go,e2e_init_guard.go,migration_baseline_test.go,ai_runs.go,pipeline_runs.go}`、`internal/config/config.go`、`config.yaml`、migrations `000004/000005/000030/000031` | 只读 |

---

## 方法与限制

1. **静态对照**：逐项核对设计 §2 现状描述、§3 DDL、§4 `internal/events` 接口/规则、§5 Server 接线、§6 文件边界、§7 E2E schema 摘要、§8 测试设计与源码真实调用链。
2. **只读检查**：仅使用 Read/Grep 及只读 shell（`grep`/`sed`/`ls`/`git log`/`git rev-parse`）；另用内存 `sqlite3 :memory: CREATE TABLE` 核对 `trigger` 列名可用性（无文件写入）；未运行测试/构建/vet（设计尚未实施）。
3. **限制**：设计未实施，结论针对设计文本的正确性、可实现性与验收可验证性；未验证未来实现运行时行为；未修改任何文件。

---

## 发现清单

### 汇总

| 编号 | 级别 | 主题 | 主要证据 |
|---|---|---|---|
| B-01 | **BLOCKING** | `Store` 缺少读取 execution/event_format 的接口；`Service`/构造器/配置绑定未定义，`Messages` 无法实现 `ErrUnsupportedEventFormat` | 设计 `:139-157,175`；`internal/db/e2e_schema_digest.go` 仅作背景；设计 `:73-76` |
| B-02 | **BLOCKING** | Chat 影子接线点与真实事件/消息/flush 生命周期不匹配，无法可靠产出 `user.message`/`assistant.message`/attempt 与终态 | 设计 `:203,209`；`aichat.go:74,90-98,200-253,507-533,557-660`；`ai.go:81-110,88-96,208-225` |
| B-03 | **BLOCKING** | Pipeline 的 `exec` 回调无法产出 skip/重试事件，且 `step.failed` 未在事件目录定义；T6 断言不可实现 | 设计 `:171-172,204,254`；`internal/pipeline/pipeline.go:543-728`；`internal/server/pipeline.go:325-440` |
| B-04 | **BLOCKING** | `deriveMessages` 的 `tool.call`/`assistant.message.toolCalls` 规则自相矛盾，payload 形态与实际事件不一致，T5 等价性不可判定 | 设计 `:166-170,191-195,253`；`aichat.go:518-533`；`ai.go:208-225` |
| B-05 | **BLOCKING** | 未定义 `events.Service` 与 S1 Core/`Server` 的装配位置与依赖注入，无法确定 nil/legacy/NewFromApp 路径 | 设计 `:197-209,226-228`；`internal/server/server.go:29-71`；`internal/server/app.go:91-134` |
| N-01 | NON-BLOCKING | `source` 的 `pet`/`mail_advice` 与 `execRunJob`/`execAIJob` 优先级、`trigger` 字段映射未定义；chat `req.Pet` 仍标 chat | 设计 `:67,118,203-205`；`aichat.go:66-68`；`aitools.go:1604-1627`；`aijob_exec.go:35-102` |
| N-02 | NON-BLOCKING | `Recorder` 降级/错误语义有歧义；`degraded` 后跳过写入可能连 `Finish` 也跳过；`execution.started`/`finished` 与执行状态更新缺少原子性约定 | 设计 `:147-158,164-175` |
| N-03 | NON-BLOCKING | E2E 摘要更新清单未显式点名 `ConfusableSchemaHexTextSHA256`、测试固定向量/注释；漏更新将导致 `TestMigrationSchemaSHA256_FixedVector` 失败 | 设计 `:236-243`；`e2e_schema_digest.go:15-22,38-70`；`e2e_schema_digest_test.go:51-72,100-118` |
| N-04 | NON-BLOCKING | 同步 best-effort 写入默认开启对 SQLite 单连接延迟/并行 pipeline 写放大的影响未量化；既有测试默认开启后新表行数/清理需注意 | 设计 `:156-158,271-275`；`db.go:148-152` |
| N-05 | NON-BLOCKING | `executions.source` 注释含 `job_runs.id` 但 `runPipeline` 传 `pipeline_runs.id`；`FinishExecution` 终态幂等/更新时间、empty vs nil recorder、首条 `user.message` 多历史定义等细节需澄清 | 设计 `:71-76,140-156,203`；`aijob_exec.go:35-102` |

---

### B-01（BLOCKING）— `internal/events` 接口缺少 `event_format`/execution 读取能力，`Service` 未定义

- **证据**：
  - 设计 §4.1 `Store`（`:140-145`）仅有 `CreateExecution`、`AppendEvent`、`FinishExecution`、`ListEvents` 四个方法，没有 `GetExecution` 或返回 `event_format` 的方法；
  - 设计 §4.2 `:175` 明确要求“`event_format != 1` 由 `Messages` 返回 `ErrUnsupportedEventFormat`”；`executions.event_format` 定义在 §3.1 `:76`；
  - `Messages` 签名 `func (s *Service) Messages(ctx, executionID) ([]Message, error)`（`:152`）只有 `executionID`，无法从 `Store` 读取 `executions.event_format`；`Event`（`:129-137`）也无 format 字段；
  - 设计多处使用 `Service`（`:149,152`），但未定义 `type Service struct`、`NewService`/构造参数、`enabled` 配置与 `Store` 的持有方式；`execution_log.enabled` 只在 `:157` 描述为配置项，未说明 `Service` 如何接收/判定关闭。
- **影响**：`Messages` 无法实现设计承诺的格式校验（需额外查询或修改接口）；`execution_shadow.go` 工厂无法按设计创建 `Service/Recorder`；T3/T7 无法按文本实现；后续实现者可能自行发明接口，导致设计合同漂移。
- **建议**：在 `Store` 增加 `GetExecution(ctx, id) (Execution, error)`（或 `GetExecutionFormat`）；定义 `Service` 结构及 `NewService(store Store, enabled bool)`（或通过 Core 提供），明确关闭时 `StartExecution`/`Messages` 行为；明确 `StartExecution` 是否同时写入 `execution.started`、`Finish` 是否同时写 `execution.finished` 以及失败时是否保留 execution；在 T3/新增用例覆盖 `event_format != 1`。

### B-02（BLOCKING）— Chat 影子接线点无法产出要求的消息/终态事件

- **证据**：
  - 设计 §5.1 `:203`：`handleAIChat` 创建 `aiRunState` 后 `StartExecution`；`run.flush` 终态时 `Finish`；`emitRunEvent` 中按事件名映射写 `user.message`（首条用户消息）/`assistant.message`（结束时）/`tool.call`/`tool.result`/`approval.*`/失败 `assistant.attempt`；
  - 实际 `handleAIChat`（`internal/server/aichat.go:66-98`）：`runCtx` 为后台 `context.WithTimeout(context.Background(), aiRunTimeout)`；`run` 创建于 `:74`；`req.Messages`（含历史/用户消息）未通过 `emitRunEvent` 产生任何事件；正文仅写入 `run.content`（`:200-201`、`aichat.go:249`，自省分支 `:609-615`），最终 `run.content` 只在 `run.flush` 落 `ai_runs.result`；
  - `emitRunEvent`（`internal/server/ai.go:88-96`）只负责将 `name,data` 发 SSE/写 `ai_runs.events`，没有用户消息或最终助手正文的数据通道；现有事件名见 `aichat.go:507-533`（`run_id`/`rag_hits`/`tool_call`/`tool_result`）及 `ai.go:1216-1258`（审批），无 `user_message`/`assistant_message`；
  - `run.flush` 在 `emit`/`maybeFlush` 期间以 `status="running"` 多次调用（`ai.go:81-86,112-117`；`aichat.go:537`），只有 defer 收尾时才是终态（`aichat.go:86-98`）；`runStatus` 仅出现 `"failed"`/`"done"`（`:86,126,249`），schema 允许的 `"cancelled"` 无映射；上游超时/取消（`aiUpstreamFailMsg` `aichat.go:25-32`）、自省分支（`:557-660`）、早退错误（`:119,168,184`）均无 shadow 收尾规则；
  - `req.Pet` 为 true 时仍走 `handleAIChat`（`:66-68`），而设计 source 枚举含 `pet`（`:67,118`），映射未定义。
- **影响**：按设计把影子写入挂在 `emitRunEvent` 无法得到 `user.message`/`assistant.message`/`assistant.attempt`；若挂在 `flush` 不区分 running/终态会重复 Finish 或覆盖终态；超时/断连/自省/早退可能留下永远 `running` 的 execution 或缺失 `execution.finished`，违反 §8 的 T5/T7 及“旧路径行为不变”下的可观测性目标。
- **建议**：明确逐段接线点：
  1. `StartExecution` 在 `run` 创建后、`CreateAIRun`/执行前，并把 execution ID 写入工具所用 `runCtx`（`withExecutionID`，保证 `execRunPipeline`/`execRunJob` 子执行 parent 可取到）；
  2. `user.message` 在 `handleAIChat` 确认请求/取用本次用户消息处直接写入（定义取 `req.Messages` 最后一条还是全部/仅首条）；
  3. `assistant.message` 在最终成功分支由 `run.content`（自省分支最终稿）写入；多轮 assistant 工具调用消息与 `tool.call` 关系按 B-04 统一；
  4. `Finish` 统一挂在 `handleAIChat` 的 defer（以 `runStatus`/取消状态映射 `done/failed/cancelled`），使用 `context.Background()` + 独立短超时，且 `flush("running")` 不得触发 Finish；定义 `assistant.attempt` 的触发点（上游错误/重试/轮次失败）与 payload；
  5. 明确 `req.Pet` 的 source 选择（`pet` 或 `chat` + trigger）。

### B-03（BLOCKING）— `runPipeline` 的 `exec` 接线无法覆盖 skipped/重试，事件目录不一致

- **证据**：
  - 设计 §2 `:52` 称“步骤执行在 `exec` 回调内”，§5.1 `:204` 称 `exec`“每步前 `step.started`，返回后 `step.finished`/`step.failed`/`step.skipped`”，T6 `:254` 要求“skip/failure/retry 对应事件正确”；
  - 实际 `internal/server/pipeline.go:363-391` 的 `exec` 回调只在真正执行步骤时被 `pipeline.Runner` 调用；`internal/pipeline/pipeline.go:543-728` 中：
    - `when` 不满足 / `if` 为 false 时在 `Runner.Run` 循环内直接设置 `results[idx].Status = "skipped"`，**不调用 `exec`**（`:589,612`）；
    - 失败即停后未执行步骤由 `:706-722` 统一回落 skipped，**不调用 `exec`**；
    - 重试由 `execWithRetry`（`:730-758`）对同一 `Step` 多次调用 `r.exec`，`exec` 回调参数不包含 `attempt`/总次数；设计目录虽在 payload 写 `attempt?`，但 §5.1 未定义按 attempt 去重/编号；
    - 事件目录 §4.2 `:171-172` 定义的是 `step.started`、`step.finished`、`step.skipped`，**没有 `step.failed` 事件 kind**，与 §5.1 的 `step.failed` 矛盾；
  - `runPipeline` 在 `Runner.Run` 前有 `CreatePipelineRun` 失败早退（`internal/server/pipeline.go:326-329`），设计未说明此时是否已 `StartExecution`、如何 `Finish`（会否留下 running execution）；`pipeline` 包执行语义明确不在本次修改范围（设计 §1.2 `:41`、§6 `:234`）。
- **影响**：按设计在 `exec` 回调写 `step.skipped` 永远无法触发 skip 事件；重试时会重复/错乱 step 事件；`step.failed` 与 `step.finished` 语义未定导致实现与 T6 不一致；`CreatePipelineRun` 失败可能留下孤儿 execution。
- **建议**：明确采用 `pipeline.Runner` 已提供的 `onStep` 快照回调（`internal/pipeline/pipeline.go:553-558`）或 `Runner.Run` 返回的 `[]StepResult` 做状态差异检测（不修改 `internal/pipeline`）来生成 `step.skipped`/失败终态；或明确允许在 `internal/pipeline` 增加事件钩子；在事件目录中定义失败使用 `step.finished{status:"failed"}`（删除 `step.failed`）并定义重试的 `attempt`/`attempts` 字段与每个 attempt 的事件规则；明确 `runPipeline` 全程 `defer Finish`（包括 `CreatePipelineRun` 失败）与 `source` 传递。

### B-04（BLOCKING）— `deriveMessages` 规则自相矛盾，payload 形态与实际事件不一致

- **证据**：
  - 设计 §4.3 `:193` 同一句先写“`tool.call` 不单独产生消息（由相邻 `assistant.message.toolCalls` 或保留顺序决定；若只有 `tool.call` 也生成一条 `assistant` 的 tool call 信息，避免丢信息——设计采用后者：`tool.call` → `Role:"assistant", ToolCalls:[call]`）”——“不单独产生”与“设计采用后者（产生）”、以及与 `assistant.message.toolCalls` 聚合关系互相冲突；
  - 设计 §4.2 `:166` 的 `assistant.message` payload 可含 `toolCalls?:[{id,name,args}]`，同时 `:168` 又将 `tool.call` 作为独立事件；实际 `runAIChatToolRound`（`aichat.go:518-533`）每个调用发一条 `tool_call`，模型消息是 `aiMessage{Role:"assistant", ToolCalls:sanitizeToolCalls(res.ToolCalls)}`（`aichat.go:520`；`ai.go:215-225`），多调用属于同一个 assistant 消息；
  - 实际事件 payload 形态：`tool_call` 发送的是 `aiToolCall{id,type,function:{name,arguments}}`（`aichat.go:522`；`ai.go:208-213`），设计 `:168` 写 `{id,name,args}`；`tool_result` 实际为 `{id,name,result}`（`aichat.go:529-533`），设计 `:169` 写 `{id,name,output?,error?}`；审批事件实际字段 `{id,name,arguments,rememberable}`/`{id,outcome,remembered?}`（`ai.go:1216-1258`），设计与 `approval.*` payload `{id,tool?,name?,args?,outcome}` 未给转换规则；
  - `Message` 类型 `ToolCalls []ToolCall`（`:180-185`）未定义 `ToolCall` 的字段/JSON 映射；`deriveMessages` 未处理 `system` 消息与 `buildAIChatPayload` 实际注入的系统提示/历史消息，T5 `:253` 却要求“与本次 stub payload 中模型可见消息语义一致”，比较范围/规则未定义。
- **影响**：同一组事件可被折叠出重复/不同数量的 assistant 消息；`DeriveMessages` 无法通过单一确定性规则同时满足 `assistant.message.toolCalls` 与独立 `tool.call`；T5 无法判定/复核；后续读取路径“从事件重建消息”会语义漂移。
- **建议**：确定唯一事件表达：建议以 `assistant.message` 携带完整 `toolCalls`（每个 assistant turn 一条），`tool.call` 仅作为执行事实/不进入消息拼接，或明确 `tool.call` 聚合规则（相邻同 turn 合并为一条 assistant 消息；与 `assistant.message` 去重）；给出统一 `ToolCall` 结构及从 `aiToolCall`/`tool.result` 到事件 payload 的精确转换；明确 `DeriveMessages` 只比较事件覆盖的 user/assistant/tool 子序列（排除 system/注入上下文），并定义多工具调用、并行/失败/重试、空 content 的期望事件序列纳入 T3/T5。

### B-05（BLOCKING）— `events.Service` 与 S1 Core/`Server` 装配关系未定义

- **证据**：
  - 设计 §5.1 `:197-209` 只说新增 `execution_shadow.go` 工厂与 context parent 传递；§6 文件边界 `:226-228` 只说修改 `server.go` 等“接线影子写与关闭”，未定义 `Server` 新字段（如 `execEvents *events.Service`/`Store`）、`New`/`NewAssembleOnly`/`NewFromApp`/`newWithDeps` 的依赖解析/注入方式；也没有 `events` 服务名常量、`core.App` 注册/模块或“延后到后续阶段”的明确说明；
  - S1 现状 `Server` 结构无事件字段（`internal/server/server.go:29-71`）；`NewFromApp`/`newWithDeps`（`internal/server/app.go:91-134`）只解析 `db/config/tokenSecret/logFile`；`New`/`NewAssembleOnly` 及大量测试使用 struct literal（如 `e2e_init_guard_test.go`、`e2e_probe_test.go`、`pipeline_test.go:194,266` 的 `&Server{}`）构造；
  - 设计 §5.1 说“若 execution_log 关闭或 Store 未装配则不登记（nil recorder）”，但未说明 Store 何时由谁装配、`Server` 为 nil 时 `runPipeline`/`handleAIChat` 是否跳过、`config.execution_log` 从 `New` legacy 与 `NewFromApp` 路径如何进入 `Service`；`runWith` 的 `core.App` 是否提供/加载 `events.Service` 也未提及；
  - `events.Service` 类型/构造器本身在 §4.1 未定义（见 B-01），无法据此判断注入点。
- **影响**：实现者无法确定 S2 是沿用 S1 手工装配还是新增 Core 服务/模块；可能造成 `Server` 构造路径分叉、测试 struct literal nil 解引用或 `events` 服务重复初始化；用户特别关注的“与 S1 Core 能力衔接/避免与 `Server` 手工装配冲突”没有答案。
- **建议**：在设计中明确选择并写清：
  1. 推荐将 `events.Service`（内部构造 store=db 实现）在 `newWithDeps`/`NewFromApp`（以及 `runWith` 的 Core App 服务若采用）统一装配，或注册为 `core.App` 服务（新增 `server.ServiceEvents` 常量/login 模块），并说明 `NewFromApp` 与 legacy `New` 的依赖来源；
  2. 为 `Server` 增加字段（nil 表示禁用/未装配）及 `New`/`NewAssembleOnly`/`NewFromApp`/测试 struct literal 的 nil-safe 行为；
  3. 明确 `execution_log.enabled=false` 时是否跳过构造 Store/Recorder（零写入）以及 `Server` 不依赖 `events` 服务的测试断言（对应 T7）。

---

### NON-BLOCKING 详细说明

#### N-01 — `source`/`trigger` 映射缺口（NON-BLOCKING）

- **证据**：设计 `:67`/`:118` 定义 source 含 `pet|mail_advice`，§5.1 `:203-205` 只见 chat（强制 `source=chat`）、runPipeline（context 或默认 api）、execAIJob（job）；`handleAIChat` `req.Pet` 分支（`aichat.go:66-68`）未给 source；`execRunJob`（`aitools.go:1604-1627`）经 `RunJobNow`→`execAIJob`（`aijob_exec.go:35-102`），tool 与 job source 优先级未定义；`trigger` 字段（`:72`）无赋值规则（execAIJob trigger `cron/manual` 未映射）。
- **影响**：source/trigger 失真但不影响主路径；后续查询分组可能不准。
- **建议**：明确各入口 source/trigger 取值及上下文优先级；`pet`/`mail_advice` 若 S2 不接则标注保留枚举/后续阶段，不在语义上暗示已覆盖。

#### N-02 — `Recorder` 降级/错误与终态原子性语义歧义（NON-BLOCKING）

- **证据**：设计 `:148,156` 说 `Recorder` 捕获所有错误仅 Warn，但 T4 `:252` 说“Store 返回错误时 `Emit/Finish` 仅返回错误且 Recorder 置 degraded”；“后续可跳过写以省开销”若在 `Finish` 时 degraded 跳过会导致 execution 永远 `running`；`StartExecution` 写 execution 与 `execution.started`、`Finish` 改 status 与 `execution.finished` 是否同一事务/顺序未定义；`execution_events` 无 `updated_at`，注释 `AppendEvent`“upsert updated_at”实际指 executions 表未说明。
- **影响**：降级行为与测试断言可能不一致；终态状态与事件可能短暂/永久不一致（shadow 允许降级但应定义可接受结果）。
- **建议**：明确 `Emit/Finish` 返回 error 与调用方忽略策略；`degraded` 后是否仍尝试 `Finish`；`StartExecution`/`Finish` 内是否原子写 `execution.started/finished`；补充 T4/T5 断言。

#### N-03 — E2E schema 摘要更新清单精度（NON-BLOCKING）

- **证据**：设计 §7 `:238-243` 已列 `E2EMigrationsFinalVersion=32`、`e2eExpectedMigrationNames` 追加、`ExpectedMigrationSchemaEntries`（+2）、`ExpectedMigrationSchemaUpFiles`（32）、`Bytes/SHA256/ManifestSHA256`、`canonicalMigrationSchemaFiles`、`E2EExpectedSchemaSHA256`；但未显式点名 `ConfusableSchemaHexTextSHA256`（`e2e_schema_digest.go:21`，由 `TestMigrationSchemaSHA256_FixedVector` `e2e_schema_digest_test.go:72` 断言必须等于 `hashBytes(新 ExpectedMigrationSchemaSHA256)`）以及 `e2e_schema_digest_test.go:15` 的 “62 项/31 up” 注释；`migration_baseline_test.go` 增表在 §6 提及但 §7 步骤未重申。
- **影响**：若按 §7 列举漏改 `ConfusableSchemaHexTextSHA256`，E2E 摘要测试必失败（会在实施阶段暴露）；属可避免返工。
- **建议**：在 §7 步骤 3 明确写出 `ConfusableSchemaHexTextSHA256` 与相关测试/注释，并给出 `e2eExpectedMigrationNames`/`canonicalMigrationSchemaFiles` 的精确追加项及 `migration_baseline_test.go` 断言。

#### N-04 — 同步影子写性能/默认开启影响（NON-BLOCKING）

- **证据**：设计 `:156-158` 选择同步 best-effort 写入，默认 `execution_log.enabled=true`；`db.Open` 为 SQLite `SetMaxOpenConns(1)`（`db.go:148-152`）；`pipeline.Runner` 同层并行（`internal/pipeline/pipeline.go:577-704`），`Recorder` 互斥串行；设计 `:273-275` 承认延迟/写放大但无基准/超时预算/对既有测试默认新表写入的影响说明。
- **影响**：对话/编排延迟与 SQLite 写锁争用可能增加；现有测试默认开启可能产生额外新表行/清理成本；不改变功能语义但需在验收中可接受。
- **建议**：明确同步写入的可接受延迟预算与失败退化路径；评估测试中是否默认关闭或提供测试注入；§8 增加关键路径延迟/失败隔离断言（或明确接受风险）。

#### N-05 — 字段/边界精度（NON-BLOCKING）

- **证据**：设计 §3.1 `:71` 注释 `run_id` 关联 `ai_runs.id / pipeline_runs.id / job_runs.id`，但 `runPipeline` 使用 `pipeline_runs.id`（`pipeline.go:325,567`），`execAIJob` 的 `job_runs.id`（`runRowID`）未传到 `runPipeline`；“首条用户消息”在含历史 `req.Messages` 场景未定义；`FinishExecution` 重复终态/终态时间/`updated_at` 行为未定义；`execution_events` 未限制 payload JSON 形状（文档约定）。
- **影响**：追踪字段语义可能偏差；事件边界测试易出现歧义。
- **建议**：在 §3/§4 明确 `run_id` 实际取值与 `job_runs` 关联字段，定义 `FinishExecution` 幂等/状态迁移及 `user.message` 选取规则。

---

## 核对通过项（供参考）

1. **迁移格式/编号**：新增 `000032_execution_events.up.sql`/`.down.sql` 与现有 `internal/db/migrations` 编号连续；`internal/db/migrate.go:48-50` 使用 `NoTxWrap: true`，SQLite `PRAGMA foreign_keys` 不在事务内；设计明确不写 `BEGIN/COMMIT` 与 `IF NOT EXISTS`（注：现存部分迁移使用 `IF NOT EXISTS`，但新迁移避免它不是兼容性问题）；`.down` 先删子表 `execution_events` 再删 `executions` 顺序正确。
2. **SQLite 约束/语法**：`db.Open` DSN 已 `_foreign_keys=on` 且 `SetMaxOpenConns(1)`（`db.go:148-152`）；`datetime('now')` 默认值、`DESC` 索引与 `audit_logs.trigger` 的既有写法（`000010_inbox_audit.up.sql:31`）一致；`FOREIGN KEY ... ON DELETE CASCADE` 在 E2E fresh bootstrap（先 `PRAGMA foreign_keys=OFF` 事务建表再 `foreign_key_check`，`e2e_bootstrap.go:354-365,449-460`）下可用；schema 字段基本可支撑 §4 事件目录。
3. **seq 分配方向**：SQLite 单连接（`SetMaxOpenConns(1)`）+ 单 execution 内 `MAX(seq)+1` 事务/唯一主键思路可行；`Recorder` 互斥可降低同 execution 并发冲突；需在实现中保证事务回滚/重试边界（见 N-02）。
4. **配置模式**：`execution_log.enabled` 采用 `Enabled *bool` + `IsEnabled() bool { Enabled == nil || *Enabled }` 与现有 `EmailAdviceConfig`/`mergeConfig` 显式非 nil 模式（`config.go:61-70,560-581`）一致，默认 true 可行；`config.yaml` 可只放显式覆盖项。
5. **范围控制**：设计 §1.2/§6 明确不改旧表/旧读取/SSE/审批/`ai_runs`/`pipeline_runs`/`pipelineLive`/前端/依赖/路由；文件边界覆盖新迁移、`internal/db` 实现、`internal/events`、`internal/server` 接线、配置、E2E 摘要、CHANGELOG；未发现额外新表/新路由/依赖引入的文本声明。
6. **E2E 摘要联动方向**：`e2e_schema_digest.go` 的 `ExpectedMigrationSchemaEntries/UpFiles/Bytes/SHA256/ManifestSHA256`、`canonicalMigrationSchemaFiles`、`ConfusableSchemaHexTextSHA256`（需补显式）、`e2e_bootstrap.go` 的 `E2EMigrationsFinalVersion`/`E2EExpectedSchemaSHA256`/`e2eExpectedMigrationNames`、`migration_baseline_test.go` 表断言、`e2e_init_guard.go:229` 的版本校验均已被设计识别或可由已列项推导（N-03 补全）。

---

## 结论与是否可进入用户批准/实施授权

- **整体结论**：**FAIL**（5 项 BLOCKING：`B-01`、`B-02`、`B-03`、`B-04`、`B-05`；另有 `N-01`~`N-05` NON-BLOCKING）。
- **原因概述**：现有设计尚未把“影子写入”落到真实调用链的可实现接口与生命点上：chat 的消息/终态来源与 `emitRunEvent` 不匹配、pipeline 的 `exec` 无法覆盖 skip/重试、`deriveMessages` 规则与真实 payload 冲突、`Store`/`Service` 缺少 `event_format` 查询与构造定义、`events.Service` 与 S1 `Server`/`core.App` 装配未定义。这些问题会导致实现阶段无法按设计完成 T1~T10，或需要实现者自行发明关键契约，验收不可验证。
- **是否可进入用户批准与实施授权**：**否（当前不可进入）**。建议设计者修订 `DEL-120` 为 V2，关闭 `B-01`~`B-05`（并纳入 `N-01`~`N-05` 澄清），更新 T1~T10 使之与实际 payload/调用链一一对应后重新提交独立设计审查；复审通过再提请用户批准与实施授权。**本审查结论不代表用户批准/验收/实施授权**。
- **声明**：本次仅静态审查与只读检查，未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。Manifest V2 尚未登记 `DEL-121`，由 Maintainer 后续按治理流程更新（本次不修改）。
