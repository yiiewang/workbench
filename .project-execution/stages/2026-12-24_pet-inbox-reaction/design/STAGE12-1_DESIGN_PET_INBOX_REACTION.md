# STAGE12-1 Design：桌宠主动感知、记忆与融合反应设计方案

## 首屏摘要（面向人）

- **一句话结论**：桌宠同时接收两条流——**被动推送**（`inbox_messages` 记录）与**主动关注**（用户当前在做什么/看什么/写什么的指针与停留元数据）——融合进后端内存工作记忆与现有 `memories` 长期记忆，由同一个 PetMind（复用 `aiChatAgentWith` + 只读工具 + 联网检索）判断是否主动开口，经现有气泡建议与回复链路输出。
- **当前状态**：设计 V7（按第 4 轮独立审查 `DEL-082` 关闭 N-08：移除不存在的记忆管理 HTTP API/页面声明、修正错误文案与验收），**设计未批准、实施未授权**；待第 5 轮独立设计审查。
- **需要你做什么**：审阅本设计 V4 与测试计划 V4 并决定是否批准；批准后另行授权实施。
- **关键要点**：
  1. **主动感知**：前端新增可选开关 `attention`，只上报“对象指针 + 模式 + 停留时长”（当前模块、文件路径、任务/运行/对话 id、view/edit），不采键值、输入框内容、页面文本；桌宠需要内容时用现有只读工具（`read_file`/`list_tasks` 等）按指针读取；
  2. **记忆**：工作记忆为后端内存态（TTL 30 分钟）；长期记忆直接复用现有 `memories` 表与 `memoryPreamble`/`recall`，新增桌宠来源（`source=pet`）的后台整理器，沿用现有记忆抽取的 JSON ops 模式，不新增表、不加迁移；
  3. **融合与工具复用（V4）**：inbox 与主动关注进入同一个 PetMind 单 worker，上下文 = 触发输入 + 工作记忆 + 长期记忆 + 工具结果，输出仍是 `ignore/suggest` 气泡建议；桌宠工具集合直接取 `toolsForProfile("pet")`（12-0a）；为解决 `authorizeTool` 对 `NeedApproval=false` 工具不校验名单的缺口，扩展 `toolGrant.AllowedTools`（nil 兼容旧行为；非 nil 时未列入工具一律 Deny，即使 `NeedApproval=false`）；PetMind 与 `pet` 聊天均使用 `petGrant{Profile:"pet", AllowedTools: petSet, AllowTools: petSet, AllowEntries:{}, AllowApproval:false, Stack:["agent:pet"], Depth:0}`；`runToolWithApproval` 优先使用当前 grant、`Deny` 直接返回错误且不审批/不执行；`currentToolGrantFromIris` 把零值 grant 视为不存在（避免复合工具执行后污染后续聊天审批）；
  4. **记忆与前端边界（V4）**：桌宠整理器新增 DB 层“仅新建不覆盖既有来源”方法，遇到同内容非 `source=pet` 记忆直接跳过（不覆写 auto/chat/job/manual 的 source/tags）；`pet` 聊天抑制既有 `asyncExtractMemories`（避免双模型/双写），只运行桌宠整理器单飞；前端显式扩展 `PET_FEATURE_KEYS`/`FeatureFlags`/`PetFeatureConsent`（含状态与 Provider 契约及精确键测试），`AttentionObserver` 独立敏感页拒绝表（`/admin` 等）；路由模板只给模块，动态对象 id 由显式 `usePetFocus` 适配器提供；
  5. **范围更新（V4）**：本阶段需在现有未提交桌宠聊天改动基础上增量修改 `PetLayer.vue`、`usePetChat.ts`、`AiChat.vue`；其余未提交文件仍不触碰，该范围以用户批准本设计为准。
- **未决问题 / 风险**：主动关注与记忆整理增加模型调用频率与成本（可由配置关闭与限额控制）；工作记忆重启丢失（接受）；“用户在思考什么”只能基于焦点与历史做谨慎推断，不确定时应询问而非断言；审计/邮件记录仍留待后续阶段。

> Deliverable ID：`DEL-049`（V7）
> Stage ID：`stage12-1` / Task ID：`TASK-001`
> 日期：2026-12-24
> 类型：`DESIGN`（事前设计）
> 状态声明：**设计尚未获用户批准，实施尚未授权。**

## 1. 目标与非目标

### 1.1 目标

1. 建立被动推送链路：`inbox_messages` 写入 → 后端 PetMind → 前端气泡建议（沿用 V1 设计）。
2. 建立主动关注链路：前端可选采集用户在做什么/看什么/写什么的**对象指针与行为元数据**，上报后端形成短期工作记忆。
3. 建立桌宠记忆：工作记忆（当前焦点 + 最近活动摘要）与长期记忆（复用 `memories`，桌宠来源独立整理），在思考与气泡聊天中融合使用。
4. 复用现有模块：`aiChatAgentWith`、工具注册表、`web_search` 别名、`withToolContext`、`memoryPreamble`/`recall`、`aimemory_extract` 的 ops 抽取模式、`usePetChat` 与现有气泡 UI。
5. 保持低打扰、安全与用户可控：显式开关、只读工具、敏感页面不采集、频率与预算限制。

### 1.2 非目标（本阶段不做）

- 不接入 `audit_logs`、`mail_logs`（后续阶段复用同一 PetMind 入口扩展 `recordKind`）。
- 不执行任何业务写动作（创建任务、写文件、发邮件、重跑任务），不接 `aiapproval` 写审批。
- 不新增数据库表 / 迁移；长期记忆复用 `memories`，工作记忆不落库。
- 不采集键盘内容、输入框值、DOM 文本、截图或页面全文；不做键鼠录制。
- 不改行为策略、现有主动聊天触发（面板打开/空闲/手动）与既有 `PetEventBus` 白名单语义。
- 不改 `docs/` 既有文档；除本阶段列明的桌宠聊天相关既有未提交文件（`PetLayer.vue`/`usePetChat.ts`/`AiChat.vue` 等，用户授权 `DEC-20261224-024` / `DEL-079` 纳入）外，不触碰其他未提交改动。
- 不新增/运行前端集成测试（遵循用户此前要求，改完由用户自行启动前端验证）；但须同步更新既有精确键契约测试以匹配新增 `attention` 开关。

## 2. 总体架构

```mermaid
flowchart TB
  subgraph SRC["输入：两条流"]
    A["被动推送<br/>inbox_messages 写入<br/>（定时任务 / notify_user / 抄送）"]
    B["主动关注<br/>前端 attention 开关<br/>焦点指针 + 模式 + 停留时长"]
  end

  subgraph BE["后端（进程内常驻）"]
    A --> H["s.insertInboxMessage<br/>写库成功后非阻塞入队"]
    B --> E1["POST /api/pet/attention<br/>严格白名单校验"]
    E1 --> WM["工作记忆 Working Memory<br/>当前焦点 + 最近 20 段摘要<br/>按 user+org，TTL 30min"]
    H --> Q["PetMind 有界队列 + 单 worker"]
    WM -->|焦点变化/停留达标<br/>冷却 180s / 每小时上限| Q
    WM --> CTX["上下文组装<br/>触发输入 + 工作记忆 + 长期记忆"]
    Q --> CTX
    LM[("长期记忆 memories 表<br/>source=pet / 共享记忆")] -->|memoryPreamble / recall| CTX
    CTX --> THINK["PetMind 思考<br/>aiChatAgentWith<br/>只读工具 + web_search"]
    THINK --> DEC{"JSON decision"}
    DEC -->|ignore / 失败| DROP["丢弃"]
    DEC -->|suggest| RQ["petReactions 内存队列<br/>按 user+org，最多 3 条，TTL 30min"]
    THINK -.->|回复后/定期整理 ops| ORG["桌宠记忆整理器<br/>写入/更新/删除 source=pet 记忆"]
    ORG --> LM
  end

  subgraph FE["前端（沿用现有桌宠 UI）"]
    RQ -->|"GET /api/pet/reactions<br/>取出即消费"| POLL["PetLayer 轮询<br/>20s，启用/可见/未静音/空闲"]
    POLL --> BUB["现有 .pet-speech.is-chat 气泡<br/>hover 回复 usePetChat"]
    BUB -->|"用户回复（pet 模式）"| CHAT["/api/ai/chat<br/>工作记忆 + 长期记忆 + 只读工具"]
    CHAT -->|回复后才创建 AI Chat 会话| BUB
    FE_OBS["AttentionObserver + usePetFocus<br/>路由/文件/Todo/运行/任务/对话适配"] -->|60s 节流上报| E1
  end
```

原则：**业务只写记录；前端只报指针；后端 Memory 与思考统一复用现有 Agent 工具环；输出统一走现有气泡。**

## 3. 后端设计

### 3.1 配置

#### `ai.pet_reaction`（V1 保留）

| 字段 | 缺省 | 含义 |
|---|---|---|
| `enabled` `*bool` | `true` | 是否生成收件箱反应 |
| `web_search` `*bool` | `true` | 允许联网检索（MCP 未配置自动缺席） |
| `thinking` `*bool` | `true` | 允许模型思考 |
| `max_rounds` `int` | `2` | 工具轮次预算 |
| `timeout_seconds` `int` | `30` | 单条反应硬超时 |

#### `ai.pet_attention`（V2 新增）

| 字段 | 缺省 | 含义 |
|---|---|---|
| `enabled` `*bool` | `true` | 后端是否接受主动关注与评估（前端另有 `attention` 开关，双门禁） |
| `evaluate_interval_seconds` `int` | `180` | 同一用户主动观察评估最小间隔（冷却） |
| `min_dwell_seconds` `int` | `30` | 当前焦点最短停留才值得评估 |
| `working_ttl_minutes` `int` | `30` | 工作记忆 TTL |
| `max_recent` `int` | `20` | 工作记忆最近焦点段上限 |
| `organize_interval_seconds` `int` | `600` | 桌面记忆整理最小间隔 |
| `max_evals_per_hour` `int` | `20` | 主动关注评估每小时上限 |

配置实现沿用 `PetReactionConfig` 模式：指针布尔 + `IsEnabled()/UseWebSearch()/UseThinking()/Rounds()/TimeoutSecondsOr()`，新增方法 `EvaluateInterval()/MinDwell()/WorkingTTL()/MaxRecent()/OrganizeInterval()/MaxEvalsPerHour()`；`mergeConfig` 同步合并；`config.yaml` 增加 `pet_attention` 段（`${AI_PET_ATTENTION:-true}` 等）。

### 3.2 被动推送：收件箱写入钩子（V1 保留）

- `Server.insertInboxMessage(ctx, m)` 包装 `s.db.InsertInboxMessage`：成功后填 `m.ID` 并调用 `enqueuePetMindJob`；替换 `aijob_trigger.go:114/128`、`aitools.go:1956` 三处直接调用；失败与非目标行为不变。
- 队列：channel 容量 32，满即丢弃；`petReactionQueue` 互斥锁保护，键 `userID`、条目带 `OrgID`，每用户最多 3 条、TTL 30 分钟，`take(userID, orgID)` 取出即删除（至多一次）。
- 输入只含记录指针：`source/status/subject/summary(≤200 rune)/link`，**不含 `body`**。

### 3.3 主动关注接入：`POST /api/pet/attention`

前端上报只含对象指针与行为元数据，严格校验（参考 `aipet.go` 的 `DisallowUnknownFields` 风格）：

```json
{
  "focus": {
    "module": "file",
    "objectType": "file",
    "objectId": "docs/design.md",
    "mode": "edit",
    "dwellMs": 42000
  },
  "recent": [
    { "module": "file", "objectType": "file", "objectId": "docs/design.md", "mode": "edit", "dwellMs": 300000 }
  ],
  "activityState": "active",
  "idleMs": 0
}
```

- 枚举白名单：
  - `module`: `home | file | todo | jobs | runs | inbox | ai-chat | admin | other`（`admin` 前端不上报）；
  - `objectType`: `none | file | task | job | run | inbox-message | ai-session`；
  - `mode`: `view | edit`（`none` 对象只允许 `view`）；
  - `activityState`: `active | idle`。
- 字段约束：`objectId` 允许空或安全路径/id（≤200 rune，禁止换行/控制字符，不存在的类型不接受自由文本）；`recent` 最多 10 条；`dwellMs` 0..86_400_000；严格拒绝未知字段、错误类型、超限请求体（≤16KB）。
- 鉴权 `auth`；每用户限流（12 次/分钟，复用 `petThinkRateLimiter` 同类内存实现）；加入 `shouldAuditHTTP` 排除列表（不写业务审计）；配置关闭时 200 忽略不存储。
- 校验通过后写入工作记忆并按条件触发评估（见 3.5）。

### 3.4 工作记忆（内存）

`internal/server/pet_attention.go`：

```go
type petFocus struct {
    Module     string
    ObjectType string
    ObjectID   string
    Mode       string
    DwellMs    int64 // 服务端按多次上报累计/取上报值上限
}
type petWorkingMemory struct {
    OrgID, UserID int64
    Current       petFocus
    Recent        []petFocus // 同对象合并，最多 max_recent
    ActivityState string
    IdleMs        int64
    UpdatedAt     time.Time
    ChangedAt     time.Time // 最近有意义变化（用于整理节流）
}
```

- 按 `userID` 存 `map`，互斥锁保护；每次写入/读取清理超过 TTL 的条目；不同 `orgID` 视为独立条目（切换组织不混用）。
- 同一 `(objectType, objectId, mode)` 合并并累加停留（按上报 `dwellMs` 单调取大，避免客户端重放导致无限增长）；`Recent` 超过 `max_recent` 丢最旧。
- `takeWorkingMemoryPrompt(orgID, userID)` 生成人类可读摘要块（最多 10 段、无原始内容），供思考与气泡聊天注入。

### 3.5 融合：PetMind 思考层（扩展 `pet_reactor.go`）

- **`PetMindJob`**：`{kind: "inbox" | "attention", orgID, userID, msg?}`；单 worker 顺序处理，job panic 捕获后继续。
- **主动评估触发条件**（全部满足才入队，非阻塞）：
  1. `ai.pet_attention.enabled` 且 AI 默认网关存在；
  2. 当前焦点 `dwellMs ≥ min_dwell_seconds`，`activityState == active`；
  3. 距上次评估 ≥ `evaluate_interval_seconds`；
  4. 最近 1 小时评估次数 < `max_evals_per_hour`；
  5. 若 worker 已有待处理的 attention job，则只标记“脏”，处理时取最新工作记忆快照（自然合并，避免逐条上报触发多次调用）。
- **上下文组装**（inbox 与 attention 共用）：
  1. **触发段**：inbox 记录指针（subject/summary/status/source/link）或主动关注摘要（当前焦点 + recent 摘要 + activityState）；
  2. **工作记忆块**：`petWorkingMemoryPrompt(orgID, userID)`；
  3. **长期记忆块**：复用 `s.memoryPreamble(ctx, orgID, userID, query)`，`query` 由当前焦点 objectId/module + 记录 subject/summary + 触发类型组成；同时保留 `recall` 工具主动检索；
  4. **System prompt**：更新为“你有两个信息来源：系统推送的记录 + 你持续关注的用户当前活动；主动关注要低调、基于事实、不确定时用问句；可调用只读工具核实（例如读取用户正在查看的文件、任务、运行详情）；禁止任何写操作；只输出 JSON”。
- **工具集合与 grant（V4，修复 F-01/F-02）**：
  - 统一 helper `petTools()`：取 `s.toolsForProfile("pet")`（12-0a 定义：`Access=read` 且 `Group∈{files,tasks,memory,activity,jobs}` 或能力 `web.search`，按 catalog 顺序）；当 `ai.pet_reaction.web_search=false` 时过滤掉 `Capabilities` 含 `web.search` 的工具；不再手写 `petReadOnlyToolNames()`；
  - 结果固定包含：`list_dir`、`read_file`、`search_files`、`list_tasks`、`list_jobs`、`query_activity`、`recall`（catalog 顺序）+ 只读的 `mcp_*` 且含 `web.search` 的检索工具；天然不含 `create_task`/`write_file`/`update_task`/`delete_task`/`notify_user`/`send_email`/`run_pipeline`/`run_job`/`run_code`/`remember`/`update_memory`/`forget`（12-0a 已排除，含无审批写工具例外）；
  - **`toolGrant` 扩展（stage12-1 实施变更 `tool_registry.go`/`ai.go`）**：新增 `AllowedTools map[string]bool`（模型可调用全集；`nil` 表示不限制，完全兼容 12-0a/12-0b 现有 grant 与测试）。`authorizeTool` 规则：先 `Access==inference` 拒绝；再若 `grant.AllowedTools != nil && !grant.AllowedTools[tool.Name]` → `toolAuthDeny`，文案固定 `tool "..." is not allowed in current profile`（**先于 `NeedApproval` 判断**，因此 `NeedApproval=false` 的 `create_task`/`remember`/`update_memory`/`forget` 以及 Profile 外只读工具也拒绝）；然后按原规则（`!NeedApproval` allow / `AllowTools` 放行 / `AllowApproval` NeedApproval / Deny 旧文案）；`AllowedTools == nil` 时行为与 12-0a/12-0b 完全一致；
  - 构造 `petGrant`：`Profile="pet"`、`AllowedTools=petSet`、`AllowTools=petSet`、`AllowEntries=空 map`、`AllowApproval=false`、`Stack=["agent:pet"]`、`Depth=0`；`ToolNames` 传 `petTools()` 名称（供 `aiChatAgentWith` 的 `scheduledAgentTools` 过滤）；
  - **零值 grant 清理（F-02）**：`currentToolGrantFromIris` 对零值 `toolGrant{}`（`Profile==""` 且 `AllowedTools/AllowTools/AllowEntries/AllowWrite` 全 nil、`Stack` 空、`AllowApproval=false`、`Depth==0`）返回 `ok=false`；`execChatTool` 结束仍可写零值清理；普通 chat 在任意复合工具执行后仍回退 `chatGrant`（`AllowApproval=true`），写工具审批行为不变（新增回归测试）。
- **调用**：`aiChatAgentWith(agentOptions{StepID:"pet_mind", Prompt, System, ToolNames: petNames, Grant: &petGrant, MaxRounds: 2, Thinking: ...}, ctx, pipeline.NewRunContext(orgID,userID))`；`RunContext.JobID=0`（不追加 `update_state`）；超时按 `ai.pet_reaction.timeout_seconds`（或 30s）；超时/失败/空输出仅记录不含内容的 warn。授权判定统一由 `execPipelineTool` → `authorizeTool(*tool, petGrant)` 完成；模型幻觉调用任何不在 `AllowedTools` 的工具（如 `create_task`、`remember`、`write_file`、`run_pipeline`）返回 `tool "..." is not allowed in current profile` 且不执行、不审批。
- **输出协议**：`{"decision":"ignore","text":""}` 或 `{"decision":"suggest","text":"…"}`；解析复用 `parsePetReaction`（清理工具标记、去围栏、非法按 ignore、文本截断 ≤120 rune）。`suggest` 入 `petReactions`（`sourceKind: "inbox" | "attention"`）。

### 3.6 长期记忆：复用 `memories` 表 + 桌宠整理器

不新增表，复用 `internal/db/memories.go` 与 `memories` 表：

- 写入约定：`Source = "pet"`，`SourceRef = "attention" | "pet-chat"`，`Tags` 至少包含 `"pet"` 及模块标签（如 `file`/`todo`），`Kind` 复用 `fact | preference | decision | todo`；利用既有 `content_hash` 去重。
- 读取约定：思考与聊天已通过 `memoryPreamble` + `recall` 使用同一套长期记忆（共享可见）；整理器另用 `ListMemories(org, user, 50, 0)` 过滤 `Source == "pet"` 的现有条目作为 update/delete 候选。
- **整理器触发（V4，修复 F-04 双整理器冲突）**：
    a. 桌宠气泡聊天完成且 `req.Pet` 时：**跳过既有 `asyncExtractMemories`（`source=auto`）**，只调用 `s.asyncOrganizePetMemory(orgID,userID,"pet-chat", lastUserText, answer)`；普通对话（`!req.Pet`）仍只走既有自动抽取，行为不变；
    b. 主动关注评估结束后，距上次整理 ≥ `organize_interval_seconds` 且工作记忆有变化。
  - 单飞（跨触发共享同一 per-user+org in-flight）：处理中再触发只标记待整理，结束后补跑一次；桌宠整理器与 `asyncExtractMemories` 在 `req.Pet` 路径上不会同时被调用；`pet` 聊天的记忆提取只由桌宠整理器负责。
  - 输入：工作记忆摘要（仅指针与停留，不含原始内容）、最近桌宠对话摘录（若有，最多 6 条）、已有 `source=pet` 记忆清单（id/content/kind/tags）。不读 `body`、不读文件正文（文件正文只在主思考按需用工具读取，不进入记忆整理 prompt）。
  - 输出：复用 `aimemory_extract` 的 JSON ops：`add` / `update` / `delete`，单次最多 4 条；**服务端校验 update/delete 的 id 必须属于 `source=pet`**，防止污染对话/任务记忆。
  - 内容规则：只记稳定的偏好、决定、正在推进的工作与待跟进事项；不记一次性的页面切换、寒暄、未经确认的猜测、密码/凭据/文件正文片段；`pinned` 默认 false，仅用户明确强调的规则才 true。
  - 写入（V4，修复 F-03 来源覆写）：**不得直接使用既有 `AddMemory` 做 `add`**（其 `ON CONFLICT(content_hash)` 会改写已有记忆的 `source/source_ref/tags/kind/pinned`）。新增 `internal/db/memories.go` 方法 `AddMemoryIfAbsent(ctx, orgID, userID, m) (id int64, inserted bool, err error)`：
    - 实现：`INSERT ... ON CONFLICT(org_id,user_id,content_hash) DO NOTHING`；若未插入则查询已有 id 并返回 `inserted=false`（不修改既有行任何字段）；
    - 整理器 `add`：若 `inserted=false` 且已有记忆 `source != "pet"` → **跳过该条**（不覆写 auto/chat/job/manual 记忆）；若已有记忆 `source=="pet"` → 视为 update 候选（仅在 ops 列表中的 `source=pet` id 可被更新/删除）；
    - 写入 `source` 固定 `"pet"`、`source_ref` 按触发、`tags` 含 `"pet"`；失败只记无内容日志。
  - 测试须覆盖：同内容已有 `source=auto/chat/job/manual` 时 pet `add` 不改变其 source/tags/kind/pinned、不新增第二行；已有 `source=pet` 时走更新且仍只有一行；正常新内容写入 `source=pet`。
  - **既有自动抽取的来源保护（V4，修复 N-01，`aimemory_extract.go`）**：`applyMemoryOps` 的 `update/delete` 执行前先用 `GetMemory(org,user,id)` 校验目标，`Source == "pet"` 的 id 一律跳过（不修改/不删除）；`add` 改用 `AddMemoryIfAbsent`，若内容已存在且 `Source == "pet"` 则跳过（不覆写 source/tags/kind/pinned），若已存在为非 pet 来源则保持既有 `AddMemory` upsert 行为不变；从而 `pet` 与 `auto/chat/job/manual` 双向来源隔离，普通对话记忆抽取行为不变。测试覆盖：auto `add` 同内容 pet 记忆不覆写 pet、auto `update/delete` pet id 无效、auto 对非 pet 记忆行为保持。
- **助手记忆工具对 pet 来源的保护（V6，关闭 N-06，`aimemory.go`）**：除整理器外，普通对话/任务中模型可调用的 `remember`、`update_memory`、`forget` 也不得改写或删除 `source=pet` 记忆，以免破坏双向来源隔离：
  - `remember`（`execRemember`）：改用 `AddMemoryIfAbsent`；若同内容已存在且 `Source=="pet"` → 返回结构化错误（如 `{"error":"a pet-sourced memory with the same content already exists"}`），不调用 `AddMemory` 覆盖；若已存在非 pet 来源则保持既有 `AddMemory` 行为（兼容既有测试）；新内容正常写入 `source` 沿用现有默认（chat/job）。
  - `update_memory` / `forget`：执行前 `GetMemory(org,user,id)`；若目标 `Source=="pet"` → 返回错误（`{"error":"pet-sourced memories are managed by the pet organizer and cannot be modified by assistant tools"}`），不执行 `UpdateMemory`/`DeleteMemory`；非 pet 目标行为不变（含不存在 id 的既有错误语义）。
  - **用户手动管理能力（V7，关闭 N-08）**：当前仓库**不存在**记忆管理/删除的 HTTP API 或前端页面；本阶段不新增（保持非目标），不得在设计中声称已有“用户可查看/删除”接口。桌宠长期记忆仍存放在用户自己的 `memories` 表（org/user 隔离），用户数据可被运维/数据库管理；记忆管理 API/页面与用户自助删除留待后续阶段另立设计，本阶段验收不包含该项。`update_memory`/`forget` 错误文案不得再提及不存在的“deleted by the user”。
  - 测试覆盖：`remember` 同内容 pet 记忆 → 报错且原行 `source/tags/kind/pinned` 不变、无新行；`update_memory`/`forget` 指向 pet id → 报错且数据不变；非 pet 记忆的 remember/update/forget 既有行为回归通过；不断言不存在的记忆管理 HTTP API/页面。

- 本设计不新增独立记忆管理页面；记忆管理/删除 API 与页面为已知非目标/后续阶段。

### 3.7 桌宠气泡聊天的融合（`/api/ai/chat` 的 `pet` 模式）

- 现有 `/api/ai/chat` 已自动注入 `memoryPreamble` 并提供 `allTools()`（含写工具审批），工具循环以 chat 根 grant 判定授权；桌宠气泡聊天暂未启用工具、未注入工作记忆。
- 新增请求字段 `pet: true`（`aiChatRequest.Pet bool`，`chatStream` 可选参数，仅前端桌宠气泡使用）：
  - **工具表**：`prepareAIChat`/`buildAIChatPayload` 在 `req.Pet` 时标记 `prep.petMode`，工具表改为 `aiToolsPayload(s.petTools())`（与 PetMind 同一 `toolsForProfile("pet")` 及 `web_search` 过滤），并令 `prep.toolsOn=true`（不依赖全局 Chat tools 开关；无可用工具时退化为空工具列表，不报错）；仍注入 `aiSystemPrompt` 与 `memoryPreamble`；
  - **授权 grant（V4）**：`handleAIChat` 在运行前把 `petGrant`（同 §3.5：`Profile="pet"`、`AllowedTools=petTools` 名称集合、`AllowTools=petTools` 名称集合、`AllowEntries={}`、`AllowApproval=false`、`Stack=["agent:pet"]`、`Depth=0`）写入 `ctx.Values().Set(irisKeyToolGrant, petGrant)`；`runToolWithApproval`（`ai.go`）先读取 `currentToolGrantFromIris(ctx)`（零值 grant 视为无），有则使用该 grant，无则回退 chat 根 grant（`AllowApproval=true`）；`Allow` 才执行，`NeedApproval` 才进审批，**`Deny` 直接返回 `{"error": reason}`，不创建审批、不执行工具**；
  - 由于 `petTools()` 全部为 `NeedApproval=false` 且已列入 `AllowedTools`，正常调用不触发 `aiapproval`；模型幻觉调用 Profile 外工具（包括 `create_task`/`remember`/`update_memory`/`forget` 等 `NeedApproval=false` 写工具，以及 `write_file`/`run_pipeline`/`run_job`/`run_code`）由 `AllowedTools` 直接拒绝，不弹审批、不执行；
  - **工作记忆注入**：`prepareAIChat` 在 `req.Pet` 时追加 `petWorkingMemoryPrompt(orgID,userID)`（长期记忆仍由既有 `memoryPreamble` 注入一次，不重复）；不修改普通对话的 system prompt 与工具行为；
  - **记忆整理触发（V4）**：`req.Pet` 时**不调用** `s.asyncExtractMemories`（auto）；请求正常完成（最终回答落库/结束后）只调用 `s.asyncOrganizePetMemory(orgID,userID,"pet-chat", lastUserText, answer)`（异步单飞，失败静默）；`!req.Pet` 路径保持既有 `asyncExtractMemories` 不变。
  - **零值 grant 清理**：`currentToolGrantFromIris` 对零值 grant 返回 `ok=false`；`execChatTool` 执行复合工具后清理零值不会污染后续普通聊天工具审批（回归测试覆盖：chat 调 `run_pipeline` 完成后调 `write_file` 仍进审批）。
  - 消息校验、流式 SSE、会话落库、普通 `memoryPreamble`/RAG/审计等既有逻辑不变。
- 历史仍按既有规则落 AI Chat 会话。

### 3.8 拉取接口（V1 保留）

`GET /api/pet/reactions`（auth）→ `{"code":0,"msg":"ok","data":{"reactions":[{id,text,sourceKind,sourceId,createdAt}]}}`；按当前用户+组织取出即清空；无记录返回空数组；GET 非导出不写审计。

## 4. 前端设计

### 4.1 主动关注：`attention` 开关与 `AttentionObserver`

- 功能开关与同意契约（V4，修复 F-06）：`attention` 需同时接入四处，缺一不可：
  - `frontend/src/platform/events/types.ts`：`PET_FEATURE_KEYS` 追加 `'attention'`；
  - `frontend/src/living-pet/runtime/FeatureFlags.ts`：`DEFAULT_PET_FEATURE_FLAGS.flags` 与 `createDefaultFlags()` 增加 `attention: false`；
  - `frontend/src/living-pet/runtime/PetFeatureConsent.ts`：`PetFeatureConsentKey` 联合类型、`PET_FEATURE_CONSENT_KEYS`、`PetFeatureConsentState`、`EMPTY_STATE`、`normalizeState` 全部增加 `attention`（默认 false）；`PetRuntimeHost`/consent provider 通过既有 `getFlag/setFlag/subscribe` 透传新 key；`PetLayer.vue` 不直接依赖 `FeatureFlags`，而是通过 `petFeatureConsentPort`/`petFeatureConsent` reactive 读写并渲染开关；
  - 既有精确键列表测试（`frontend/tests/pet/stage10_4/...`、`stage10_6/...` 等）同步更新期望键集合：`PET_FEATURE_KEYS` 8 个、`PET_FEATURE_CONSENT_KEYS` 6 个；未接入前不得合并。
- 新增 `frontend/src/living-pet/attention/AttentionObserver.ts`（只读、无 DOM 文本采集）：
  - 管理当前焦点段：`{module, objectType, objectId, mode, startedAt, dwellMs}`；同对象切换/合并、段停留累计；
  - 保存最近 10 段 `recent`（仅指针与时长）；
  - 上报节流：每 60s 上报一次当前快照；焦点对象/模式变化时 debounce 2s 并保证距上次上报至少 10s；后台标签/隐藏/空闲/静音/开关关闭/敏感页面不上报；
  - 敏感排除（F-07）：`AttentionObserver`/`usePetFocus` 内维护独立 `SENSITIVE_ATTENTION_ROUTES` 拒绝表（至少 `/login`、`/admin`、`/m/*`、`/s/*`、`/settings`、`/m/profile` 及带敏感凭据的页面；不依赖 `routeEligibility` 的既有可见性列表——其当前放行 `/admin`）；命中即清空当前焦点并暂停上报；不读取任何输入值/页面文本/按键内容。
- 新增 `frontend/src/composables/usePetFocus.ts`：窄接口 `setFocus({module, objectType, objectId, mode})` / `clearFocus()`，由视图适配器调用（不是全局业务事件）：
  - **动态对象 id 只来自适配器**：`RouteObserver`/`RouteDescriptor` 只有路由模板且明确剥离 `params`/`query`（`RouteObserver.ts:2`），因此 `RouteFocusResolver` 仅把静态路由模板映射为 `module` + `objectType:"none"`（不解析参数、不猜 id）；
  - 适配器（首批核心视图，显式传入安全对象 id）：文件查看/编辑（`IndexView`/`FileViewer` → `file` + 路径 + view/edit）、`TodoView`（任务/看板 → `task` + id）、`RunView`/`PipelineRunView`（`run` + run id）、`AiJobsView`（`job` + job id）、`AiChat`（`ai-session` + 会话 id）。只传对象指针与模式，不传内容/标题/自由文本；id 在发送前按后端口径做长度/字符校验；
  - 生命周期：`PetLayer` 挂载/卸载时启动/停止 observer，切页/隐藏/静音/关闭开关即暂停上报；`AttentionObserver` 与 `petFeatureConsent.attention`/设置中的 enabled/muted/visibility 联动。
- 新增 `frontend/src/api/pet.ts`：
  - `listPetReactions()`；`postPetAttention(snapshot)`（POST `/api/pet/attention`，失败静默）。

### 4.2 建议气泡：`usePetChat.presentSuggestion`

- 与 V1 一致：写入 `lines=[pet text]` 与 `baseMessages=[system, assistant suggestion]`，不调用模型、不落会话；用户回复时才 `userEngaged=true` 并走 `sendReply()` 创建/追加 AI Chat 会话。
- `usePetChat` 调用 `chatStream` 时传 `pet: true`；system prompt 更新为：可参考长期记忆与用户当前关注的对象，必要时使用只读工具核实，不执行写操作，保持简短自然。

### 4.3 `PetLayer.vue`

- 轮询建议：`GET /api/pet/reactions`，间隔 20s、首轮 3s；仅在启用/可见/未静音/非拖拽/无聊天/无待触发时拉取；取第一条展示，条件复用 V1（`presentSuggestion`、`wake`、`nextTick` 测量气泡）。
- 启动/停止 `AttentionObserver`（受 `attention` flag、`settings.enabled`、`settings.muted`、页面可见性控制）；卸载时清理定时器与上报。
- 气泡、hover 回复、15s 自动隐藏、Esc、流式停止按钮全部沿用现有实现。

## 5. 并发、失败与边界

| 场景 | 处理 |
|---|---|
| 站内信写入失败 / 队列满 | 不投递 / 直接丢弃，不阻塞写入 |
| AI 未配置 / 超时 / 上游失败 / 输出非法 | 记录不含内容的 warn，丢弃；不影响收件箱与工作记忆 |
| 主动关注上报非法（未知字段/超限/枚举外） | 400 拒绝；不写工作记忆 |
| 主动关注高频上报 | 前端 60s 节流 + 服务端限流 12 次/分钟 |
| 主动评估过频 | 冷却 180s + 每小时上限 20 + 单飞/脏标记合并 |
| 工作记忆过期 / 重启 | TTL 30 分钟清理；重启丢失未整理内容（接受） |
| 记忆整理与主对话并发 | 按用户单飞；update/delete 仅允许 `source=pet`；失败静默 |
| 用户切换组织 | 工作记忆、队列、记忆查询均按 org+user 隔离 |
| 用户静音 / 隐藏 / 敏感页 / 关闭开关 | 前端不采集不上报；后端无新输入 |
| 服务重启 | 内存队列与工作记忆清空（接受） |

## 6. 安全与隐私

- **不采集**：按键内容、输入框值、密码/凭据、页面正文、聊天正文、文件正文、截图、Cookie/Token；前端只上报白名单枚举 + 安全对象指针 + 停留时长。
- **按需读取**：桌宠思考/聊天需要理解“看什么/写什么”时，通过现有只读工具按当前用户身份读取（`read_file` 等，受既有沙箱与大小限制），读取结果只用于本次思考，不写入记忆整理 prompt。
- **推断边界**：“思考他想什么”仅基于当前焦点、工作记忆与长期记忆做谨慎假设；prompt 要求不确定时提出问句或轻量建议，不武断断言，不输出敏感推断。
- **权限与审计**：新增接口均需登录鉴权；`/api/pet/attention` 加入 HTTP 业务审计排除；不新增写接口；日志不记录内容/正文/模型输出。
- **可关闭**：前端 `attention` 开关 + 后端 `ai.pet_attention.enabled` + `ai.pet_reaction.enabled` 三层均可独立关闭。

## 7. 实施边界（预计修改文件）

| 文件 | 变更 |
|---|---|
| `internal/config/config.go`、`config.yaml` | `PetReactionConfig` + `PetAttentionConfig`、缺省与合并、配置段 |
| `internal/server/server.go` | PetMind 队列/worker、工作记忆、反应队列、单飞整理字段 |
| `internal/server/pet_reactor.go`（新增） | 写入钩子、PetMind 队列/worker、上下文组装、`petTools()`/`petGrant`（复用 `toolsForProfile("pet")`/`toolGrant`）、解析、`/api/pet/reactions` |
| `internal/server/pet_attention.go`（新增） | `/api/pet/attention` 校验/限流、工作记忆存储与摘要、评估触发 |
| `internal/server/pet_memory.go`（新增） | 桌宠记忆整理器（ops 抽取、来源隔离、单飞） |
| `internal/server/tool_registry.go` | `toolGrant.AllowedTools` 扩展；`authorizeTool` 先检查 AllowedTools（文案 `tool "..." is not allowed in current profile`）；`currentToolGrantFromIris` 零值 grant 视为无 |
| `internal/server/aichat.go` | `pet` 模式：`Pet` 字段、工具表取 `petTools()`、注入工作记忆、设置 `petGrant`（含 AllowedTools）、完成触发整理、`req.Pet` 跳过 `asyncExtractMemories` |
| `internal/server/ai.go` | `runToolWithApproval` 优先使用当前 grant；`Deny` 直接返回错误不审批/不执行；`execChatTool` 零值清理兼容（普通 chat 行为不变） |
| `internal/db/memories.go`、`internal/db/memories_test.go` | 新增 `AddMemoryIfAbsent`（`ON CONFLICT DO NOTHING` 不覆写既有来源）及测试 |
| `internal/server/aimemory_extract.go`、`internal/server/aimemory_test.go` | 自动抽取来源保护：update/delete 跳过 `source=pet`；add 冲突 pet 时跳过；非 pet 行为保持 |
| `internal/server/aimemory.go`、`internal/server/aimemory_test.go` | 助手工具来源保护：`remember` 冲突 pet 不覆写；`update_memory`/`forget` 拒绝 pet id；非 pet 行为保持 |
| `internal/server/routes.go`、`internal/server/audit.go` | 新增路由；审计排除 `/api/pet/attention` |
| `internal/server/aijob_trigger.go`、`internal/server/aitools.go` | 3 处站内信写入改用包装函数 |
| `internal/server/*_test.go`、`internal/config/config_test.go` | 新增/追加 Go 单元测试（testify） |
| `frontend/src/api/pet.ts`、`frontend/src/api/ai.ts` | 建议拉取/关注上报 API；`chatStream` 的 `pet` 选项 |
| `frontend/src/composables/usePetChat.ts` | `presentSuggestion`、`pet:true`、system prompt |
| `frontend/src/living-pet/attention/AttentionObserver.ts`、`frontend/src/composables/usePetFocus.ts` | 新增主动关注采集与焦点适配接口 |
| `frontend/src/components/pet/PetLayer.vue` | 建议轮询、关注开关与 observer 生命周期 |
| `frontend/src/living-pet/runtime/FeatureFlags.ts`、`frontend/src/platform/events/types.ts`、`frontend/src/living-pet/runtime/PetFeatureConsent.ts` | 新增 `attention` 开关 key、默认值、consent 状态/键/Provider 透传；同步既有精确键集合测试 |
| 核心视图（`IndexView`/`FileViewer`、`TodoView`、`RunView`/`PipelineRunView`、`AiJobsView`、`AiChat.vue`） | 经 `usePetFocus` 显式上报对象指针与模式（不含内容/路由参数） |
| `CHANGELOG.md` | `[Unreleased]` 记录功能变更 |

**范围更新（F-05）**：`frontend/src/components/pet/PetLayer.vue`、`frontend/src/composables/usePetChat.ts`、`frontend/src/components/ai/AiChat.vue` 当前工作区含上一轮未提交的桌宠聊天/UI 改动；`stage12-1` 必须在其基础上增量修改，用户已授权（`DEC-20261224-024` / `DEL-079`）将上述桌宠聊天相关未提交文件纳入本阶段增量修改范围，覆盖 `DEL-047` 中“不修改既有未提交改动”的约束（其他无关未提交文件仍不触碰）。实现时以当前工作区基线为 diff 基准，不丢弃既有改动。

不修改上述范围外文件；不改 `docs/`；不触碰既有未提交改动以外的无关文件。

## 8. 验收标准

1. **被动推送**：新站内信写入后，开启时后端生成且至多投递一条建议；普通消息不产生气泡；关闭配置后无调用、不影响写入。
2. **主动关注**：开启 `attention` 后，用户停留/查看/编辑文件、任务、运行、任务计划或对话时，后端工作记忆出现对应指针与停留摘要；未开启/静音/隐藏/敏感页面不上报不采集。
3. **融合思考**：PetMind 生成的建议在 prompt 上下文中同时包含触发输入、工作记忆与相关长期记忆；工具集合等于 `toolsForProfile("pet")`（按 `web_search` 过滤），由显式 `petGrant` 经 `authorizeTool` 校验；不出现写/执行工具（`create_task`/`write_file`/`remember`/`run_pipeline`/`run_job`/`run_code` 等均不存在或被拒绝）。
4. **记忆**：桌宠整理器产出的长期记忆 `source=pet` 并写入现有 `memories` 表；只能更新/删除 `source=pet` 条目；不新增表/迁移；工作记忆 TTL 与上限生效。
5. **气泡聊天**：气泡建议与回复正常；回复后才创建 AI Chat 会话；`pet` 模式聊天能引用工作记忆与长期记忆，工具表与 `petGrant` 均只含 pet Profile 工具；幻觉调用任何 Profile 外工具（含无审批写工具）直接按 `tool "..." is not allowed in current profile` 拒绝、不触发审批、不执行；`req.Pet` 不触发 `asyncExtractMemories`、只触发桌宠整理器；
6. **工具授权回归**：`AllowedTools` 非 nil 时拒绝名单外工具（即使 `NeedApproval=false`），为 nil 时 12-0a/12-0b 行为不变；零值 grant 清理后普通 chat 写工具仍正常审批；`go test ./internal/server/ ./internal/db/... ./internal/config/...` 通过；
7. **来源隔离与前端边界**：同内容非 `source=pet` 记忆不被 pet `add` 覆写；auto 抽取与助手 `remember`/`update_memory`/`forget` 均不得 update/delete/覆写 `source=pet` 记忆（AI 侧双向隔离；记忆管理 HTTP API/页面本阶段不新增、不作验收声称）；`attention` 开关同时接入 `PET_FEATURE_KEYS`/`FeatureFlags`/`PetFeatureConsent` 且既有键契约测试同步更新；`/admin` 等敏感页面不采集；动态对象 id 仅由 `usePetFocus` 适配器提供；
8. **质量门禁**：设计测试计划中 TC-01~TC-20 通过（后端单元测试 + `go build ./...` + 前端 `npm run build`）；不改表、不加迁移。

## 9. 风险、回滚与后续

- 风险：主动感知与记忆整理增加模型调用成本 → 双开关 + 冷却 + 每小时上限 + 整理间隔；工具读取文件可能增加延迟 → 轮次限制 2 轮、超时 30s；推断偏差 → prompt 要求不确定时询问；长期记忆污染 → 仅 `source=pet` 可被整理器改写、单次 4 条、内容规则。
- 回滚：配置关闭即停止生成；前端关闭开关即停止采集；无数据库迁移、无业务数据副作用；代码文件可独立回退。
- 后续阶段（另立设计）：接入 `audit_logs` / `mail_logs`；在需要写动作时接 `aiapproval`；评估主动关注由轮询改为 SSE/长连接；长期记忆整理触发与策略调优。

## 变更记录

- V1（2026-12-24）：初版设计（仅 inbox 写入 → PetReactor → 气泡建议）。
- V2（2026-12-24）：按用户范围调整（`DEC-20261224-014`）加入主动感知（`attention` 开关、焦点指针上报、工作记忆）、长期记忆复用与桌宠整理器、PetMind 融合思考与桌宠聊天 `pet` 模式；同步更新架构图、配置、实施边界、验收标准与风险。V2 尚未提交设计审查。
- V3（2026-12-24）：基于已验收的 `stage12-0`（12-0a/12-0b）做工具消费修订——用 `toolsForProfile("pet")` + `petGrant`/`authorizeTool` 取代局部工具白名单；PetMind 显式传 `agentOptions.Grant`；`pet` 模式聊天设置 pet grant 且 `runToolWithApproval` 支持当前 grant 与 `Deny` 直返；更新 §3.5/§3.7/§7/§8 与验收标准。待独立设计审查。
- V4（2026-12-24）：按第 1 轮独立审查 `DEL-078` 的 F-01~F-07 修订：扩展 `toolGrant.AllowedTools` 并在 `authorizeTool` 前置校验（即使 `NeedApproval=false` 也拒绝 Profile 外工具）；零值 grant 视为不存在/清理避免普通聊天审批回归；桌宠整理器新增 `AddMemoryIfAbsent` 防 `AddMemory` upsert 覆写既有来源；`req.Pet` 跳过 auto 抽取避免双整理器双写；明确 `PetLayer.vue`/`usePetChat.ts`/`AiChat.vue` 既有未提交改动纳入本阶段范围；补全 `PetFeatureConsent`/精确键测试集成；路由模板不解析动态 id、敏感页独立拒绝表含 `/admin`；更新 §3.5/§3.6/§3.7/§4.1/§7/§8 与验收标准。待第 2 轮独立审查。
- V5（2026-12-24）：按第 2 轮独立审查 `DEL-080` 关闭 F-05/N-01：用户授权 `DEC-20261224-024`（`DEL-079`）将既有未提交桌宠聊天前端文件纳入本阶段范围并统一清理 §1.2/Discovery 首屏/Manifest 冲突表述；`aimemory_extract.go` 自动抽取对 `source=pet` 做 update/delete/add 双向来源保护并补充测试；更新 §3.6/§7/§8。待第 3 轮独立审查。
- V6（2026-12-24）：按第 3 轮独立审查 `DEL-081` 关闭 N-06：新增 `remember`/`update_memory`/`forget` 对 `source=pet` 的来源保护（`remember` 用 `AddMemoryIfAbsent` 冲突 pet 报错不覆写；`update_memory`/`forget` 对 pet id 返回错误；用户手动管理接口保留；非 pet 行为不变），同步 §7/§8 与测试计划。待第 4 轮独立审查。
- V7（2026-12-24）：按第 4 轮独立审查 `DEL-082` 关闭 N-08：删除“既有记忆管理 HTTP API/页面可查看删除”的不实声明，明确本阶段不新增（已知非目标/后续），修正 `update_memory`/`forget` 错误文案与验收 §8.7；更新 §3.6/§8 与测试计划 TC-17。待第 5 轮独立审查。
