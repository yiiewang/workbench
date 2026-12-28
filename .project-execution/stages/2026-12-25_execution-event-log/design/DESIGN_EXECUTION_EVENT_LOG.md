# 事件与执行日志底座（P0-S2）详细设计 V6

## 首屏摘要（面向人）

- **一句话结论**：新增 `executions` / `execution_events`（迁移 `000032`）与 `internal/events`（append-only 事件 + 纯函数 `deriveMessages`），在 AI 对话、编排/定时任务执行路径上**影子双写**；旧读取路径、SSE、审批、`ai_runs`/`pipeline_runs`/`ai_sessions` 行为不变。
- **当前状态**：详细设计 V6（`DEL-120` V6），第 5 轮独立审查 `DEL-125` **CONDITIONAL PASS**（0 阻断；残留 N-09/N-10 文档/实施细节已勘误）；**待用户批准设计并授权实施与测试；未改代码**。
- **需要你做什么**：决定是否批准 V6 设计并授权 P0-S2 实施与测试（`L2-PROD`/`L2-TEST`/`L2-TEST-EXEC`）。
- **关键要点**：
  1. 只新增 2 张表（`executions`、`execution_events`），不改旧表/路由/前端/依赖；事件 append-only，`(execution_id, seq)` 唯一；
  2. `internal/events` 定义完整：`Store`（含 `GetExecution`）、`Service`/`NewService(store, enabled)`、`Recorder`、`deriveMessages`；`*db.DB` 实现 `Store`（SQL 在 `internal/db`，`internal/events` 零内部依赖，仅标准库 + 项目既有 `github.com/google/uuid`，不改 `go.mod`）；
  3. **事件表达唯一化（B-04）**：模型可见 assistant 轮以 `assistant.message{content,toolCalls}` 表达；`tool.call`/`tool.result` 仅作执行事实/工具结果，`tool.result` 进入消息拼接为 role=tool（与真实 `msgs` 追加一致）；`tool.call` 不单独产生消息；`deriveMessages` 规则明确且与真实 payload 字段一一对应；
  4. **Chat 接线（B-02）**：`handleAIChat` 创建 run 后 `StartExecution`，`user.message` 取本次请求最后一条 user 消息；工具轮在 `runAIChatToolRound` 写 `assistant.message(toolCalls)`+`tool.call`+`tool.result`；最终成功在统一 defer 写 `assistant.message(final content)`；失败写 `assistant.attempt` 并 `Finish(failed)`；`runCtx` 携带 execution id 供嵌套 pipeline parent；`req.Pet` → source=`pet`；
  5. **Pipeline 接线（B-03）**：不改 `internal/pipeline`，用 `Runner` 的 `onStep` 快照差分 + `Run` 返回结果最终对账生成 `step.started`（每次 attempt）/`step.finished`（ok/failed）/`step.skipped`；`runPipeline` 全程 defer `Finish`（含 `CreatePipelineRun` 失败）；取消 `step.failed`，失败统一 `step.finished{status:"failed"}`；
  6. **装配（B-05）**：`newWithDeps` 统一根据 `execution_log.enabled`（默认 true）构造 `events.Service` 存于 `Server.execEvents`；legacy/`NewFromApp`/struct literal 测试路径 nil 安全（nil=禁用，no-op）；S2 不注册 `core.App` 服务（延后到 S4/P1）；
  7. **E2E schema 摘要**：`000032` 改变摘要，必须同提交重算 `e2e_schema_digest.go`（含 `ConfusableSchemaHexTextSHA256`、`canonicalMigrationSchemaFiles`、Entries/UpFiles/Bytes/SHA256/ManifestSHA256）、`e2e_bootstrap.go` 常量与 `e2eExpectedMigrationNames`、`migration_baseline_test.go`，并跑通全部 E2E 测试。
- **未决问题 / 风险**：事件量增长/无归档（S2 接受）；同步影子写延迟+写放大（单连接 SQLite，settled 事件量小，可配置关闭）；`deriveMessages` 仅覆盖事件已记录的本轮 user/assistant/tool 序列（不含 system prompt/历史消息复制）。

> 文档类型：`DESIGN`
> Deliverable ID：`DEL-120`（V6）
> Stage：`2026-12-25_execution-event-log` / Task ID：`TASK-001`
> 日期：2026-12-25
> 状态声明：**设计待复审与授权，未改代码。**
> 变更记录：V1（2026-12-25）初版；V2（2026-12-25）按 `DEL-121` 关闭 B-01（Store 增加 `GetExecution`、定义 `Service/NewService/enabled` 与 `Messages` 格式校验）、B-02（Chat 精确接线点/消息来源/终态 defer/超时/自省/早退/source 映射）、B-03（改用 `onStep` 差分 + 结果对账，定义重试/skip/failed 事件与 `runPipeline` defer）、B-04（`assistant.message.toolCalls` 唯一定义、`tool.call` 不进消息、真实 payload 字段与 `deriveMessages` 规则）、B-05（`Server.execEvents` 经 `newWithDeps` 装配、nil-safe/禁用语义、与 S1 Core 边界）；并澄清 N-01~N-05。V3（2026-12-25，按 `DEL-122` 残留及自查）：B-01（`StartExecution`/`CreateExecution` 统一默认 `Status=running`、`EventFormat=1`、`InputJSON="{}"`，测试覆盖）；B-02（`StartExecution` 移到 `CreateAIRun` 成功之后、复用现有 defer；新增 `finalAssistantContent` 取最终轮 `res.Content` 而非累计 `run.content`；工具轮 `assistant.message`/`tool.call` 均使用 `sanitizeToolCalls` 后的 call）；B-04（T5 改为两段断言：工具轮结束时 `DeriveMessages` 等于下一轮上游请求 payload 的非 system 消息；最终 `assistant.message` 与 stub 最终回复内容比对）。V4（2026-12-25，按 `DEL-123` 及自查）：B-01（`StartExecution`/`CreateExecution` 在 `ID` 为空时自动生成 UUID（`github.com/google/uuid`，既有依赖），Chat/Pipeline 构造无需预先设置 `ID`）；B-02（恢复现有执行/SSE 循环遍历原始 `res.ToolCalls` 不变；影子 `assistant.message.toolCalls` 用 `sanitizeToolCalls` 结果、`tool.call` 记录实际执行的原始 call；补充畸形/截断 tool call 行为不变测试）。V5（2026-12-25，按 `DEL-124` 及自查）：B-02 精确化为真实 `sanitizeToolCalls` 语义（保留全部 call 的数量/ID/name，仅非法 `arguments` 归一为 `"{}"`；`tool.call` 记 raw 参数）；同步 N-09（`events` 依赖既有 `google/uuid`、`canonicalJSON` 定义、`Recorder.finished`、`executionIDFromContext`、`finalAssistantContent` 存放于 `aiRunState.finalContent` 传给 defer）。V6（2026-12-25，按 `DEL-125` N-09/N-10 勘误）：正文统一 `run.finalContent`；补 `ErrInvalidPayload` 哨兵；Store 方法数修正为五个；补充 `results, runErr =` 赋值与 `CreatePipelineRun` 失败赋值、`onStep` 锁内同步写库说明、`execRunJob`/`execAIJob` source 优先级。

---

## 1. 目标与非目标

### 1.1 目标

1. 新迁移 `000032_execution_events.up/down.sql`：`executions` + `execution_events`。
2. 新增 `internal/events`：类型/常量/Store 接口/Service/Recorder/`deriveMessages`（纯函数）。
3. `internal/db/execution_events.go`：`*db.DB` 实现 `events.Store`（SQLite 事务、seq 分配）。
4. 影子双写：AI 对话（`/api/ai/chat`，含工具轮/审批/失败/超时）、编排与定时任务（统一 `runPipeline`）。
5. 零行为变化：SSE、`ai_runs`、审批、`pipeline_runs`/`pipelineLive`、`ai_sessions`、错误文案、响应码不变。

### 1.2 非目标（S2 不做）

- 不切换读取路径、不新增 HTTP API/前端/页面；`deriveMessages` 只用于测试与后续阶段；
- 不建 `domain_events`、`workspaces/artifacts`、`workflow_definitions`；
- 不改造 `AgentRuntime`/Capability/工具管线；不改 `internal/pipeline` 包执行语义（只用其既有 `onStep`/返回值）；
- 不做事件归档/保留清理/跨进程恢复/分叉/投影；
- 不改 `ai_sessions`/`ai_runs`/`pipeline_runs` 表结构与旧数据；
- 不接入 `mail_advice`（source 枚举保留但 S2 不写）；不记录流式 delta。
- `events.Service` 在 S2 由 `Server` 持有（经 `newWithDeps` 从 `db/config` 构造），**不注册为 `core.App` 服务**；待 S4/P1 抽 Capability 时再迁入 Core（明确延期，不违背 S1）。

## 2. 现状证据（改造点）

| 现状 | 证据 | S2 处理 |
|---|---|---|
| Chat run 内存态 `aiRunState{id,orgID,userID,sessionID,events,content}`；`runStatus` defer 收尾 `flush` 写 `ai_runs` | `ai.go:61-70`、`aichat.go:74-98` | 新增 `aiRunState.execRecorder *events.Recorder`；`runStatus` defer 统一写 `assistant.message`/`assistant.attempt` + `Finish` |
| 用户消息来自 `req.Messages`（`lastUserContent(req.Messages)` 已在记忆抽取处使用）；正文累计在 `run.content`（普通与自省最终轮）；自省分支 `streamAIChatRefine` | `aichat.go:113,200-201,249,557-660` | `handleAIChat` 创建 run 后写 `user.message{content: lastUserContent}`；每轮工具调用在 `runAIChatToolRound` 写 `assistant.message{toolCalls}`；结束写最终 `assistant.message` |
| 工具调用 `runAIChatToolRound` 发 SSE `tool_call`（`aiToolCall{id,type,function:{name,arguments}}`）、`tool_result`（`{id,name,result}`），并向 `msgs` 追加 `assistant{ToolCalls}` 与 `tool{ToolCallID,Content: resultJSON}` | `aichat.go:518-535` | 同一处影子写 `assistant.message{content,toolCalls}` / `tool.call{id,name,arguments}` / `tool.result{id,name,result}`，字段映射固定（§4.2） |
| 审批事件 `approval_request`/`approval_resolved` 经 `emitRunEvent`；只影响 SSE/`ai_runs.events` | `ai.go:1216-1258` | 影子写 `approval.request{id,name,arguments,rememberable}`/`approval.resolved{id,outcome,remembered}`（非模型可见） |
| `runPipeline`：`CreatePipelineRun` 后构造 `rctx`/`exec`；`pipeline.NewRunner(exec, onStep)` 的 `onStep` 回调现用于 `pipelineLive.update`；`Runner.Run` 返回含 `StepResult` 的结果切片（含 skipped/failed/ok/running attempt） | `pipeline.go:325-440`、`internal/pipeline/pipeline.go:519-568` | `onStep` 里追加 `executionStepTracker` 差分写 step 事件；`Run` 后对账；`defer Finish` |
| `internal/pipeline` 的 `onStep` 快照：`running{Attempt,Attempts,StartedAt}`、终态 `ok/failed{Error,DurationMs,Attempt,Attempts}`、`skipped{SkippedBy,SkipReason}`；重试由 `execWithRetry` 多次执行同一 step | `internal/pipeline/pipeline.go:553-568,640-645,706-758` | 不修改 pipeline 包；事件由快照差分生成 |
| 迁移 31 个（`000001`~`000031`），E2E schema digest 校验每个 up.sql 字节数/摘要/清单 | `internal/db/e2e_schema_digest.go`、`e2e_bootstrap.go:23-30` | §7 同提交更新全部常量与 E2E 清单 |
| `Server` 依赖由 `newWithDeps(appDeps)` 统一构造；测试大量 `&Server{}` struct literal | `internal/server/server.go:28-90`、`app.go:91-134` | 新增 `execEvents *events.Service` 字段；`newWithDeps` 按配置构造；nil 安全 |

## 3. 数据模型（迁移 `000032_execution_events`）

### 3.1 `executions`

```sql
CREATE TABLE executions (
    id                  TEXT PRIMARY KEY,            -- UUID；独立于 ai_runs/pipeline_runs id
    org_id              INTEGER NOT NULL,
    user_id             INTEGER NOT NULL,
    kind                TEXT NOT NULL,               -- 'agent' | 'workflow'
    source              TEXT NOT NULL,               -- 'chat' | 'pet' | 'api' | 'job' | 'tool'（'mail_advice' 保留未写入）
    status              TEXT NOT NULL,               -- 'running' | 'done' | 'failed' | 'cancelled' | 'interrupted'
    parent_execution_id TEXT NOT NULL DEFAULT '',
    session_id          TEXT NOT NULL DEFAULT '',    -- ai_sessions 前端会话 id（仅 agent）
    run_id              TEXT NOT NULL DEFAULT '',    -- agent: ai_runs.id；workflow: pipeline_runs.id（job 关联经 job_runs.pipeline_run_id）
    trigger             TEXT NOT NULL DEFAULT '',    -- 'chat'|'pet_chat'|'api'|'tool'|'job'|'manual'|'cron'
    input_json          TEXT NOT NULL DEFAULT '{}',
    output_json         TEXT NOT NULL DEFAULT '{}',
    error               TEXT NOT NULL DEFAULT '',
    event_format        INTEGER NOT NULL DEFAULT 1,
    started_at          TEXT NOT NULL DEFAULT (datetime('now')),
    finished_at         TEXT NOT NULL DEFAULT '',
    updated_at          TEXT NOT NULL DEFAULT (datetime('now'))
);
CREATE INDEX idx_executions_owner ON executions(org_id, user_id, started_at DESC);
CREATE INDEX idx_executions_status ON executions(status);
CREATE INDEX idx_executions_run ON executions(run_id);
CREATE INDEX idx_executions_parent ON executions(parent_execution_id);
```

### 3.2 `execution_events`

```sql
CREATE TABLE execution_events (
    execution_id TEXT NOT NULL,
    seq          INTEGER NOT NULL,
    ts           TEXT NOT NULL DEFAULT (datetime('now')),
    kind         TEXT NOT NULL,
    actor        TEXT NOT NULL DEFAULT '',      -- 'user'|'assistant'|'tool'|'runtime'|'system'
    payload_json TEXT NOT NULL DEFAULT '{}',
    ignorable    INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (execution_id, seq),
    FOREIGN KEY (execution_id) REFERENCES executions(id) ON DELETE CASCADE
);
CREATE INDEX idx_execution_events_kind ON execution_events(execution_id, kind);
```

- 迁移不写 `BEGIN/COMMIT`、不写 `IF NOT EXISTS`；down 先 `DROP TABLE execution_events` 再 `DROP TABLE executions`；`trigger` 可用（同 `audit_logs.trigger` 既有列名）。
- 不建 `domain_events`。

## 4. `internal/events` 设计

### 4.1 类型、Store、Service、Recorder

```go
package events

type Execution struct {
    ID, ParentExecutionID, SessionID, RunID string
    OrgID, UserID int64
    Kind, Source, Status, Trigger string
    InputJSON, OutputJSON []byte
    Error string
    EventFormat int
    StartedAt, FinishedAt, UpdatedAt string
}

type Event struct {
    ExecutionID string
    Seq         int64
    TS          string
    Kind        string
    Actor       string
    Payload     json.RawMessage
    Ignorable   bool
}

type Store interface {
    CreateExecution(ctx context.Context, exec Execution) error
    GetExecution(ctx context.Context, id string) (Execution, error) // 不存在返回 ErrExecutionNotFound
    AppendEvent(ctx context.Context, evt Event) (Event, error)      // 分配 seq；未知 execution 返回 ErrExecutionNotFound
    FinishExecution(ctx context.Context, id, status, outputJSON, errMsg string) error
    ListEvents(ctx context.Context, executionID string, afterSeq int64, limit int) ([]Event, error)
}

type Service struct { store Store; enabled bool }
func NewService(store Store, enabled bool) *Service      // store nil 或 !enabled → 禁用
func (s *Service) Enabled() bool
func (s *Service) StartExecution(ctx context.Context, exec Execution) (*Recorder, error)
func (s *Service) Messages(ctx context.Context, executionID string) ([]Message, error)
func (s *Service) GetExecution(ctx context.Context, id string) (Execution, error)

type Recorder struct { svc *Service; executionID string; mu sync.Mutex; degraded atomic.Bool; finished atomic.Bool; log *slog.Logger }
func (r *Recorder) ExecutionID() string
func (r *Recorder) Emit(ctx context.Context, kind, actor string, payload any, ignorable bool) error
func (r *Recorder) Finish(ctx context.Context, status string, output any, errMsg string) error
```

- **禁用**：`NewService(nil, ...)` 或 `enabled=false` → `Enabled()==false`、`StartExecution` 返回 `(nil, nil)`（调用方 no-op）、`Messages`/`GetExecution` 返回 `(nil, ErrDisabled)`；不触发任何 DB 操作。
- **`StartExecution` 默认值与校验（B-01）**：调用前统一 normalize：
  - `ID` 为空 → 自动生成 `uuid.NewString()`（使用既有依赖 `github.com/google/uuid`；调用方无需预先生成，也可显式传入以复用追踪 id）；UUID 格式非法或重复由 Store 主键冲突报错；`OrgID/UserID` 须 >0（否则错误）；`Kind` ∈ {`agent`,`workflow`}；`Source` 非空；
  - `Status` 为空 → 置 `running`；`EventFormat` <= 0 → 置 `1`；`InputJSON` 为空/nil → `"{}"`（非法 JSON 返回错误）；
  - 之后 `store.CreateExecution` → 写 `execution.started`（payload `{kind, source, trigger, runId, sessionId, input}`，`actor=runtime`）；若 `execution.started` 写失败：best-effort `FinishExecution(id,"failed","{}","execution.started append failed")` 并返回错误（调用方降级为 nil recorder，不中断主流程）。`StartExecution` 失败返回 `(nil, err)`。
  - `Store.CreateExecution`（`db` 实现）对直接调用者同样应用默认值（`ID` 空不生成——直接调用须提供 ID；`Status=running`、`EventFormat=1`、`InputJSON="{}"`），保证无论经过 Service 还是直接写入，`event_format` 永不为 0。
- **`Emit`**：`Recorder` 持锁串行；`degraded=true` 时直接返回上次错误（跳过 store，省开销）；成功则 `store.AppendEvent`；失败置 degraded 并返回 err（调用方忽略并记 warn）。payload 用 `json.Marshal`，失败不写库并返回错误。
- **`Finish`**：**即使 degraded 也尝试一次** `store.FinishExecution`（避免 execution 永久 `running`）+ 写 `execution.finished{status, output, error}`；若 FinishExecution 成功但事件失败，仍返回错误仅 warn；幂等由 Store 约定（见下）。`Finish` 后不再接受 `Emit`（返回 `ErrRecorderFinished`，调用方忽略）。
- **`Messages`**：`GetExecution` → `EventFormat != 1` 返回 `ErrUnsupportedEventFormat` → `ListEvents(executionID, 0, 0)` → `DeriveMessages`。
- **错误哨兵**：`ErrDisabled`、`ErrExecutionNotFound`、`ErrRecorderFinished`、`ErrUnknownEventKind`、`ErrEventOrder`、`ErrUnsupportedEventFormat`、`ErrExecutionTerminal`、`ErrInvalidPayload`。
- **影子降级**：`Server` 侧所有 `Emit/Finish` 错误只 `slog.Warn("execution event shadow write failed", "execution", id, "err", err)`；不影响主流程返回。nil `*Recorder` 的方法安全 no-op（`Server` 侧 helper 判空）。

### 4.2 事件目录（唯一 payload 形态）

| kind | actor | payload | 模型可见 |
|---|---|---|---|
| `execution.started` | runtime | `{kind, source, trigger, runId, sessionId, input}` | 否 |
| `user.message` | user | `{content}` | 是 |
| `assistant.message` | assistant | `{content, toolCalls?:[{id,name,arguments}], usage?}`；`arguments` 为 JSON 字符串 | 是 |
| `assistant.attempt` | assistant | `{error}` | 否 |
| `tool.call` | assistant | `{id, name, arguments}`（与 `aiToolCall` 的 `function.name/arguments` 对应） | 否（执行事实） |
| `tool.result` | tool | `{id, name, result}`（`result` 为任意 JSON 值，与 `resultJSON` 对应） | 是（role=tool） |
| `approval.request` | runtime | `{id, name, arguments, rememberable}` | 否 |
| `approval.resolved` | runtime | `{id, outcome, remembered?}` | 否 |
| `step.started` | runtime | `{stepId, uses, attempt, attempts}` | 否 |
| `step.finished` | runtime | `{stepId, uses, status:"ok"|"failed", attempt, attempts, output?, error?, durationMs?}` | 否 |
| `step.skipped` | runtime | `{stepId, uses, skippedBy, skipReason}` | 否 |
| `execution.finished` | runtime | `{status, output?, error?}` | 否 |

（无 `step.failed`；失败用 `step.finished{status:"failed"}`。）

### 4.3 `deriveMessages`（纯函数，`derive.go`）

```go
type ToolCall struct { ID, Name, Arguments string } // Arguments 保持 JSON 字符串
type Message struct {
    Role       string // user|assistant|tool
    Content    string
    ToolCallID string
    ToolCalls  []ToolCall
}
func DeriveMessages(events []Event) ([]Message, error)
```

折叠规则（唯一确定）：
1. 校验 `seq` 严格递增（非递增 → `ErrEventOrder`）；忽略 `execution.started/finished`、`assistant.attempt`、`approval.*`、`step.*`；
2. `user.message` → `Message{Role:"user", Content}`；
3. `assistant.message` → `Message{Role:"assistant", Content, ToolCalls: 转换(payload.toolCalls)}`（若 `toolCalls` 为空则仅文本）；
4. **`tool.call` 不产生消息**（执行事实，仅审计/帧顺序参考）；`assistant.message` 已携带本轮全部 `toolCalls`，避免重复或分裂；
5. `tool.result` → `Message{Role:"tool", ToolCallID: id, Content: canonicalJSON(result)}`；`canonicalJSON(v)` 定义为 `json.Marshal(v)` 的紧凑字节串（与 `runAIChatToolRound` 的 `resultJSON, _ := json.Marshal(result)` 完全同规则，含对象整体序列化与默认 HTML 转义）；`json.Marshal` 失败时 `DeriveMessages` 返回 `ErrInvalidPayload`（不静默造字符串）；
6. 未知 kind：`ignorable=true` 跳过，否则返回 `ErrUnknownEventKind`；
7. 输出顺序即事件 seq 顺序；`DeriveMessages` 不访问 DB/时钟/随机数。

**T5 比对规则（B-04，两段可判定断言）**：仅比较本次请求新产生的增量消息，**不含 system prompt、注入上下文、历史对话**：
1. **工具轮后**：stub 第 2 次上游请求的 payload 中过滤掉 `system` 后的 `messages`（历史为空时即 `[user, assistant(toolCalls), tool(...)]`）必须等于当时 `DeriveMessages(已写入事件)`（此时事件为 `user.message`、工具轮 `assistant.message(toolCalls)`、`tool.result`；`tool.call` 不产生消息）；
2. **结束后**：`DeriveMessages(全部事件)` 等于“第 1 段的消息序列 + 一条 `assistant{content: stub 最终回复内容}`”；最终 `assistant.message` 不参与任何上游请求 payload 比较，只与该段语义的 `run.finalContent` 相等。
无工具的单轮对话：`DeriveMessages(全部事件)` 等于 `[user(req 最后一条用户消息), assistant(stub 最终回复内容)]`，其中前者等于上游请求中非 system 的 user 消息。

## 5. Server 影子接入与装配

### 5.1 装配（B-05）

- `internal/db/execution_events.go` 在 `*db.DB` 上实现 `events.Store` 五个方法（CreateExecution/GetExecution/AppendEvent/FinishExecution/ListEvents；`internal/db` import `internal/events`；`events` 保持零内部依赖，除既有 `google/uuid` 外仅标准库，无环）。
- `internal/server/server.go`：`Server` 新增字段 `execEvents *events.Service`。
- `newWithDeps(deps)`（`internal/server/app.go`，legacy `New`/`NewAssembleOnly` 与 `NewFromApp` 共用）：
  ```go
  var ev *events.Service
  if deps.Cfg.ExecutionLog.IsEnabled() && deps.DB != nil {
      ev = events.NewService(deps.DB, true)
  }
  srv.execEvents = ev
  ```
  `execution_log.enabled=false` 时 `execEvents==nil`（零写入、不构造 Service）；配置关闭时不依赖 DB 实现。
- **nil-safe**：`&Server{}` struct literal（现有测试）`execEvents==nil` → `s.startExecution(...)` 返回 nil recorder；server helper 对 nil recorder 安全 no-op。
- `Server` 内部 helper（`internal/server/execution_shadow.go`）：
  ```go
  func (s *Server) startExecution(ctx context.Context, exec events.Execution) *events.Recorder
  func withExecutionRecorder(ctx context.Context, rec *events.Recorder) context.Context
  func executionRecorderFromContext(ctx context.Context) *events.Recorder // nil-safe
  func executionIDFromContext(ctx context.Context) string                  // 从 ctx 取父 execution id；无则空串
  func withExecutionSource(ctx context.Context, source, trigger string) context.Context
  func executionSourceFromContext(ctx context.Context) (source, trigger string) // 缺省 api/api
  ```
  `startExecution` 调 `s.execEvents.StartExecution`，失败 `slog.Warn` 返回 nil；成功由调用方写入 ctx。
- 不在 `core.App` 注册 `events` 服务（S2 明确延期到 S4/P1），与 S1 兼容：`core`/`runWith` 不改。

### 5.2 Chat 接线（B-02）

入口 `handleAIChat`（`aichat.go`）：
1. **`CreateAIRun` 成功之后**（`aichat.go:76-80` 成功分支；创建失败直接 return，不产生 execution，避免孤儿）：
   - `source := "chat"; trigger := "chat"; if req.Pet { source="pet"; trigger="pet_chat" }`
   - `rec := s.startExecution(runCtx, events.Execution{OrgID: orgID, UserID: userID, Kind:"agent", Source:source, Trigger:trigger, SessionID:req.SessionId, RunID:run.id, InputJSON: marshal({messages: len(req.Messages), gateway: gw.ID})})`
   - `run.execRecorder = rec`；`if rec != nil { runCtx = withExecutionRecorder(runCtx, rec); ctx.Values().Set(aiRunCtxKey, runCtx) }`（工具执行器经 `aiToolRunCtx` 取到的 ctx 带父 execution，供嵌套 pipeline 取 parent；`withExecutionSource(...,"tool","tool")` 由 execRunPipeline 设置）
   - 写 `user.message{content: lastUserContent(req.Messages)}`（最后一条 role=user 的内容；历史不复制）。
   - 此后所有 early return / 自省 / 正常完成都落在现有 `runStatus` defer（`aichat.go:85-98`）范围内，由该 defer 统一收尾 execution（不新起/搬动 defer）。
2. 工具轮 `runAIChatToolRound`（**不改现有执行循环**）：
   - 现有代码保持：`calls := sanitizeToolCalls(res.ToolCalls)` 仅用于 `msgs = append(msgs, assistant{ToolCalls: calls})`；`sanitizeToolCalls`（`ai.go:722-731`）**保留全部 call 的数量/ID/name，仅将非法/截断 `arguments` 归一为 `"{}"`**；随后仍遍历**原始 `res.ToolCalls`** 执行工具、发 SSE `tool_call`/`tool_result`、追加 `tool` 结果并统计 failures（`aichat.go:518-535` 行为零变化）；
   - 影子写（不影响执行顺序/SSE/审计/failures）：
     - `assistant.message{content: res.Content, toolCalls: toEventToolCalls(calls)}`（与模型历史 `msgs` 的 sanitized toolCalls 一致；始终在进入原始循环前写一次）；
     - 原始循环内每个 `call := range res.ToolCalls`：`Emit("tool.call", "assistant", {id:call.ID, name:call.Function.Name, arguments:call.Function.Arguments})`（记录**实际执行**的原始 call，含截断/畸形参数原样）；结果后 `Emit("tool.result", "tool", {id: call.ID, name: call.Function.Name, result: result})`；
     - 保留原 `emitRunEvent` 的 `tool_call`/`tool_result` SSE 写入不变。
   - 说明：`assistant.message.toolCalls` 的结构为“数量/ID/name 与 raw 相同，`arguments` 为 sanitized 值（合法参数不变，非法/截断参数为 `"{}"`）”；`tool.call` 记录实际执行的 raw call（`arguments` 原样）；`DeriveMessages` 只消费 `assistant.message`/`tool.result`，与模型历史 `msgs` 一致；执行/SSE/failures 仍按 raw，与现状一致。
3. **最终正文变量**：`aiRunState` 新增字段 `finalContent string`；普通路径在最终轮（非工具轮）`run.finalContent = res.Content`；自省路径 `streamAIChatRefine` 在最终轮成功写入 `run.finalContent = res.Content`（草稿轮不赋值）；defer 读取 `run.finalContent`，不用累计 `run.content`（后者包含工具轮正文，会与工具轮 `assistant.message` 重复）。`output_json` 存 `{content: run.finalContent}`。
4. 审批：`runToolWithApproval` 的 `emitRunEvent("approval_request"/"approval_resolved")` 处同步 `Emit("approval.request", {id: call.ID, name: call.Function.Name, arguments: call.Function.Arguments, rememberable})` / `Emit("approval.resolved", resolved payload)`（映射函数 `s.recordApprovalEvent(run, ...)`，recorder 从 `aiRunState` 取）。
5. 自省分支 `streamAIChatRefine`：草稿轮不写事件；最终轮成功写入 `run.finalContent = res.Content`，成功 defer 写 `assistant.message{content: run.finalContent}`。
6. 终态统一 defer（改造现有 `defer` block，需在所有 early return 之前注册，且位于 `run` 创建后）：
   ```
   defer func() {
       ...现有 trace/runStatus/run.flush 保持...
       if rec := run.execRecorder; rec != nil {
           bgCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
           defer cancel()
           if runStatus == "done" {
               if run.finalContent != "" {
                   rec.Emit(bgCtx, "assistant.message", "assistant", {content: run.finalContent}, false)
               }
               rec.Finish(bgCtx, "done", {content: run.finalContent}, "")
           } else {
               rec.Emit(bgCtx, "assistant.attempt", "assistant", {error: runErrMsg}, false)
               // 超时亦记 failed；cancelled 保留未来取消接口
               rec.Finish(bgCtx, "failed", {}, runErrMsg)
           }
       }
   }()
   ```
   `flush("running")` 不触发 Finish；自省成功/失败均经同一 defer；`run.finalContent` 由普通最终轮/自省最终轮的 `res.Content` 赋值（失败时为空）；`cancelled` 保留（当前无显式取消）。
   - `assistant.attempt` 触发点：本次请求最终失败（上游错误/超时/流中断/自省空稿）写一条，payload `{error: runErrMsg}`。

### 5.3 Pipeline/Job 接线（B-03）

`runPipeline(ctx, orgID, userID, runID, def)`（`pipeline.go`）：
1. 顶部（`CreatePipelineRun` 之前）：
   - `source, trigger := executionSourceFromContext(ctx)`（缺省 `api/api`）；调用方包装：`handlePipelineRun` → `withExecutionSource(ctx,"api","api")`；`execRunPipeline` → `("tool","tool")`；`execRunJob`/`execAIJob` → `("job","job")`；job cron 触发 → `("job","cron")`；
   - `parent := executionIDFromContext(ctx)`（chat/嵌套 pipeline 父 execution）；
   - `rec := s.startExecution(ctx, events.Execution{OrgID, UserID, Kind:"workflow", Source:source, Trigger:trigger, RunID:runID, ParentExecutionID:parent, InputJSON:{name:def.Name, steps:len(def.Steps)}})`；
   - 声明 `var runErr error; var results []pipeline.StepResult`；`CreatePipelineRun` 失败时 `runErr = err; return nil, err`（必须给 `runErr` 赋值后早退，defer 才能记 failed）；`runner.Run` 结果用 `results, runErr = runner.Run(...)`（赋值，不用 `:=`，确保 defer 捕获）；`defer` 结束：
     ```
     defer func() {
         if rec == nil { return }
         bgCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second); defer cancel()
         summary := summarizeSteps(results)
         if runErr != nil { rec.Finish(bgCtx, "failed", {steps: summary}, runErr.Error()) } else { rec.Finish(bgCtx, "done", {steps: summary}, "") }
     }()
     ```
     覆盖 `CreatePipelineRun` 失败早退（`runErr=err`，results 空，`Finish(failed)`）；
   - 将 `rec` 注入 ctx：`workCtx := withExecutionRecorder(ctx, rec)`，并用 `workCtx` 派生 `rctx`/`exec`/`runner.Run`（使嵌套 `run_pipeline`/`run_job` 的 `parent_execution_id` 为当前 workflow execution）。
2. **步骤事件（不改 `internal/pipeline`）**：`pipeline.NewRunner(exec, func(results []pipeline.StepResult){ s.pipelineLive.update(runID, results); tracker.observe(results) })`；`runner.Run` 后 `tracker.reconcile(results)`。`onStep` 在 Runner 内部锁内同步调用，`tracker.observe` 内同步写 DB（影子写失败仅 warn、不阻塞/不 panic）；`execRunJob` 经 `RunJobNow(aiToolRunCtx(ctx),...)` 透传 ctx 时，`execAIJob` 设置 `source=job, trigger=job`（若调用方已带 parent execution 则保留；cron 触发 `trigger=cron`）。
   - `executionStepTracker`：`map[string]stepState{status, attempt}` + 互斥（`onStep` 已由 Runner 内部锁串行调用，但 `reconcile` 需同锁安全）。
   - 差分规则（每快照对每个 StepResult）：
     - 首次见到 `running` 或 `attempt` 增大 → `Emit("step.started", runtime, {stepId, uses, attempt, attempts})`（重试每次 attempt 各一条 started）；
     - 首次进入终态 `ok`/`failed` → `Emit("step.finished", runtime, {stepId, uses, status, attempt, attempts, output?, error?, durationMs?})`；
     - 首次进入 `skipped` → `Emit("step.skipped", runtime, {stepId, uses, skippedBy, skipReason})`；
     - 其他（状态与 attempt 未变）不重复写。
   - `reconcile(results)`：对返回值中仍无终态事件的步骤补写（覆盖 Runner 末尾 pending→skipped 回落或跳过快照未触达的场景），保证每步恰好一个终态事件（`ok`/`failed`/`skipped`）；在 `Finish` 之前执行。
   - 字段映射：`stepId=ID`、`uses=Uses`、`status`（`ok`/`failed`）、`error=Error`、`output=Output`、`durationMs=DurationMs`、`attempt=Attempt`、`attempts=Attempts`、`skippedBy=SkippedBy`、`skipReason=SkipReason`。
3. `execRunPipeline`/`execRunJob`/`handlePipelineRun`/`execAIJob` 仅增加 ctx 包装（source/trigger），不改原有参数、返回值与错误；`internal/pipeline` 源码不改。

### 5.4 `source`/`trigger` 映射（N-01）

| 入口 | kind | source | trigger | parent |
|---|---|---|---|---|
| `/api/ai/chat` 普通 | agent | `chat` | `chat` | 无 |
| `/api/ai/chat` `pet=true` | agent | `pet` | `pet_chat` | 无 |
| `POST /api/pipeline/run` | workflow | `api` | `api` | 无（调用方 ctx 无 execution 时） |
| `run_pipeline` 工具（含嵌套） | workflow | `tool` | `tool` | 调用方 ctx 的 execution（chat 或父 workflow） |
| `run_job` 工具 / job 手动/cron 执行 | workflow | `job` | `job`（cron 为 `cron`） | 工具调用方 ctx 的 execution（cron 无） |

`mail_advice` 枚举保留但 S2 不写入（后续阶段接入）。

### 5.5 用户可见行为不变

- 无新/改路由、无响应字段变化；SSE、`ai_runs`、`pipelineLive`/`pipeline_runs`、审批流程、错误文案、退出码不变；
- 影子写任何失败只 warn；`execution_log.enabled=false` 零写入；struct literal `&Server{}` nil-safe。

## 6. 实施文件边界

| 文件 | 类型 | 内容 |
|---|---|---|
| `internal/db/migrations/000032_execution_events.up.sql` / `.down.sql` | 新增 | 2 表 + 索引 |
| `internal/db/execution_events.go` | 新增 | `*db.DB` 实现 `events.Store`（SQL 事务、seq 分配、终态幂等） |
| `internal/db/execution_events_test.go` | 新增 | T1/T2 |
| `internal/events/events.go`、`derive.go` | 新增 | 类型/常量/Store/Service/Recorder/错误哨兵；`DeriveMessages` |
| `internal/events/events_test.go`、`derive_test.go` | 新增 | T3/T4 |
| `internal/server/execution_shadow.go` | 新增 | `startExecution`、recorder/source context helpers、payload 转换、`executionStepTracker` |
| `internal/server/execution_shadow_test.go` | 新增 | T5~T7 |
| `internal/server/{aichat.go,ai.go,pipeline.go,pipeline_http.go,aitools.go,aijob_exec.go,aijob_trigger.go,server.go,app.go}` | 修改（小） | `Server.execEvents` + `newWithDeps` 构造；chat/pipeline 接线与 ctx 包装；nil-safe |
| `internal/config/config.go`、`internal/config/config_test.go`、`config.yaml` | 修改（小） | `ExecutionLogConfig{Enabled *bool}` + `IsEnabled()` 默认 true + mergeConfig |
| `internal/db/e2e_schema_digest.go`、`e2e_bootstrap.go`、`migration_baseline_test.go`（及摘要相关测试向量/注释） | 修改 | §7 全部摘要常量/清单 + 新表断言 |
| `CHANGELOG.md` | 修改 | `[Unreleased]` 条目 |
| `.project-execution/stages/2026-12-25_execution-event-log/` | 治理 | 实施/测试/审查/验收/基线文档 |

不改：`internal/pipeline/**`、前端、旧表结构、`go.mod`、HTTP 路由。

## 7. 迁移与 E2E Schema 摘要（同提交，N-03 完整清单）

新增 `000032_execution_events.up.sql` 与 `.down.sql` 后必须同提交更新：
1. `internal/db/e2e_schema_digest.go`：
   - `canonicalMigrationSchemaFiles` 追加 `{"000032_execution_events.up.sql", <bytes>}`（保持字典序）；
   - `ExpectedMigrationSchemaEntries` 62 → **64**；`ExpectedMigrationSchemaUpFiles` 31 → **32**；
   - `ExpectedMigrationSchemaBytes`、`ExpectedMigrationSchemaSHA256`、`ExpectedMigrationManifestSHA256`、`ConfusableSchemaHexTextSHA256` 重算；
   - 文件顶部注释与 `e2e_schema_digest_test.go` 中固定向量/“62 项/31 up”等文字同步更新；
2. `internal/db/e2e_bootstrap.go`：`e2eExpectedMigrationNames` 追加 `"000032_execution_events.up.sql"`；`E2EMigrationsFinalVersion` 31 → **32**；`E2EExpectedSchemaSHA256` 更新为新摘要；
3. `internal/db/migration_baseline_test.go`：表清单增加 `executions`、`execution_events`（关键列可加 `executions.event_format`、`execution_events.payload_json`）；
4. 重算方法：用 `db.MigrationSchemaDigest(...)`（或临时测试输出）得到新字节数/三项 SHA；`ConfusableSchemaHexTextSHA256` 按 `e2e_schema_digest_test.go` 现有固定向量定义计算；
5. 运行并通过：`TestMigrationSchemaDigest_*`（含 FixedVector）、`TestOpenE2EFreshBootstrap`/`TestOpenE2EVerified*`、`TestMigrationsBaselineSchema`、`internal/server` 的 `TestE2E*`；实施/测试报告记录旧→新常量。

## 8. 测试设计

| ID | 场景 | 断言（testify） | 位置 |
|---|---|---|---|
| T1 | 迁移/表 | 两表与索引存在；`TestMigrationsBaselineSchema` 更新；down 在独立临时库删除两表 | `internal/db/execution_events_test.go`、`migration_baseline_test.go` |
| T2 | Store 语义 | Create 默认值（空 Status→running、EventFormat 0→1、InputJSON 空→`{}`）；Create/Append 分配 seq 1..N；List 分页(afterSeq/limit)；Finish：running→终态更新 finished_at/updated_at；重复 Finish 同状态幂等（不变更 finished_at）；终态→不同终态返回 `ErrExecutionTerminal`；未知 execution 的 Append 返回 `ErrExecutionNotFound`；payload 非 JSON 拒绝；删除 execution 级联删 events | `internal/db/execution_events_test.go` |
| T3 | deriveMessages | `user.message`/`assistant.message(content+toolCalls)`/`tool.result` 折叠顺序；`tool.call` 不产生消息；审批/step/attempt 忽略；未知 kind ignorable=false 报 `ErrUnknownEventKind`、true 跳过；乱序/重复 seq 报 `ErrEventOrder`；空事件→空；多工具调用→单 assistant 消息带多 toolCalls | `internal/events/derive_test.go` |
| T4 | Service/Recorder | 禁用（nil store 或 enabled=false）`StartExecution`→(nil,nil)、`Messages`→`ErrDisabled`、零 DB 调用；`StartExecution` 默认值（空 ID 自动生成 UUID、空 Status/EventFormat/InputJSON 归一）并写 execution+started；校验失败（OrgID=0/非法 Kind/非法 InputJSON）返回错误且不写库；started 写失败→返回错误且 execution 置 failed；Emit payload 非法返回错误；Store 出错→degraded=true、后续 Emit 短路且返回错误；degraded 后 Finish 仍尝试一次并写 finished（成功/失败断言）；Finish 后 Emit 返回 `ErrRecorderFinished`；并发 Emit seq 单调无重复（`-race`）；`Messages` 对 `event_format!=1` 返回 `ErrUnsupportedEventFormat` | `internal/events/events_test.go` |
| T5 | Chat 影子写 | stub 网关单轮对话（无工具）、含工具调用对话与畸形/截断 tool call 对话：execution(kind=agent,source=chat/trigger=chat，`CreateAIRun` 失败时不产生 execution) 与事件顺序 `execution.started`→`user.message`→[工具轮 `assistant.message(toolCalls)`→`tool.call`→`tool.result`]→`assistant.message(final)`→`execution.finished`；`assistant.message.toolCalls` 与 `sanitizeToolCalls` 一致（保留全部 call 的数量/ID/name，仅非法/截断 `arguments` 归一为 `"{}"`），`tool.call` 记录实际执行原始 raw 参数（合法参数下二者 arguments 一致；畸形场景执行/SSE/failures 与改造前一致，且 `DeriveMessages` 仍等于下一请求非 system messages）；按 §4.3 两段断言：工具轮结束后的 `DeriveMessages(events)` == 第 2 次上游请求 payload 非 system messages；全部事件 `DeriveMessages` == 该序列 + 最终 `assistant{run.finalContent}`（与 stub 最终回复一致、不与工具轮内容重复）；`req.Pet`→source=pet；失败/超时路径写 `assistant.attempt`+`finish failed`；自省成功写最终稿且不混入草稿；SSE/`ai_runs` 行为不变 | `internal/server/execution_shadow_test.go` |
| T6 | Pipeline/Job 影子写 | `runPipeline`（api/tool/job source；含 `CreatePipelineRun` 失败早退）生成 workflow execution；ok/failed/skipped 步骤事件分别正确（失败用 `step.finished{status:"failed"}`，跳过 `step.skipped{skippedBy,skipReason}`）；`when/if` 跳过与上游失败回落 skipped 均有事件且每步恰一个终态；retry 产生多个 `step.started{attempt}` 与一个 `step.finished`；嵌套 `run_pipeline` 子 execution parent 指向父；`pipeline_runs`/`pipelineLive` 不变 | `internal/server/execution_shadow_test.go` |
| T7 | 开关/装配/隔离 | `newWithDeps`/`NewFromApp` 在 enabled=false 时 `srv.execEvents==nil` 且不产生任何表行；enabled=true 时非 nil；`&Server{}` struct literal 路径 nil-safe 不 panic；注入失败 Store（或关闭 DB）时 chat/pipeline 主流程仍成功、仅 warn；source/trigger 映射表逐项断言（chat/pet/api/tool/job/cron） | `internal/server/execution_shadow_test.go`、`internal/config` |
| T8 | E2E schema 摘要 | 新常量与 `e2e_bootstrap` fresh/open 成功；`TestMigrationSchemaDigest_*`、`TestOpenE2EFreshBootstrap`、`TestE2E*` 全部 PASS（必跑，不得跳过） | `internal/db/*_test.go`、`internal/server/e2e_*_test.go` |
| T9 | 回归/构建 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/events/... ./internal/db/... ./internal/server/... ./internal/config/... ./internal/pipeline/... ./cmd/workbench -count=1` PASS；`go test -race ... ./internal/events ./internal/db ./internal/server -run 'TestRecorder|TestExecution|TestShadow|TestDerive'` PASS；`go build -tags sqlite_fts5 ./...`、`go vet -tags sqlite_fts5 ./...` 通过 | 命令记录 |
| T10 | 启动烟测 | 临时配置启动二进制：`/` 200、`/api/userinfo` 401；执行一次简单请求后 DB 有对应 execution/事件（至少 `execution.started`） | 实施/测试报告 |

## 9. 验收标准

1. 改动限定在 §6；仅新增 `000032`（2 表 + 索引）与 `execution_log.enabled` 配置，不改旧表/旧 API/路由/前端/依赖/`internal/pipeline`；`CHANGELOG.md` 已补条目；
2. T1~T10 有真实执行记录并通过（含 E2E schema 摘要与 E2E 测试必跑）；
3. 行为等价：chat SSE/审批/`ai_runs`、pipeline/`pipeline_runs`/`pipelineLive`、job 行为无回归；`execution_log.enabled=false` 零写入；struct literal Server 路径 nil-safe；
4. 影子写故障不影响主流程；T5 的 `DeriveMessages` 与 stub payload 增量消息严格一致；
5. 独立实施审查无阻断；用户验收通过后冻结基线（`BASELINE-EXECUTION-EVENT-LOG-V1`）。

## 10. 风险与回滚

| 风险 | 影响 | 缓解 |
|---|---|---|
| 新迁移改变 E2E schema 摘要 | E2E/启动受阻 | §7 同提交重算全部常量（含 `ConfusableSchemaHexTextSHA256`）并跑 E2E 必跑测试 |
| 同步影子写增加延迟/SQLite 单连接写放大 | 对话/编排延迟 | 仅按 settled 事件写（不记 delta）；单事件预期 < 数 ms；失败 warn 不影响主流程；可配置 `execution_log.enabled=false` 关闭；`-race` 与测试覆盖；若性能不可接受可在 P2 改批量写（已知风险接受） |
| 事件量增长 | DB 体积/查询变慢 | 索引按 execution/owner/kind；S2 不做归档，列入 P2 保留策略（按天/执行数清理） |
| 终态/事件不一致 | 追踪失真 | `StartExecution`/`Finish` 失败有明确降级与 failed 标记；`FinishExecution` 幂等/终态保护；T2/T4 覆盖 |
| 旧路径被误改 | 行为回归 | 只双写不切读路径；对比断言 SSE/ai_runs/pipeline 不变；`internal/pipeline` 零改动 |
| 事件字段后续变更 | 旧事件解析 | `event_format=1`；`Messages` 对未知版本报 `ErrUnsupportedEventFormat`；后续追加 kind + ignorable |

**回滚**：回退影子写调用与 `internal/events`/`internal/db/execution_events.go`、配置项；迁移 `000032.down.sql` 删除两表；恢复 E2E 摘要常量到 31；无旧数据依赖。

## 11. 待用户确认

1. 是否认可 V6 设计（尤其事件唯一表达、`onStep` 差分、`newWithDeps` 装配 `execEvents`）；
2. 是否批准本设计并授权实施与测试（`L2-PROD`/`L2-TEST`/`L2-TEST-EXEC`）。
