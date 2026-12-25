# STAGE12-1 Discovery：桌宠收件箱反应现状调查

## 首屏摘要（面向人）

- **一句话结论**：收件箱已有统一投影表与写入点，AI 侧已有可复用的 Agent 工具环、联网检索别名、邮件建议先例、共享长期记忆与活动汇总工具；缺少的是“主动感知（用户在做什么/看什么/写什么）→ 工作记忆/长期记忆 → 融合思考 → 前端气泡”的桌宠感知与记忆链路。
- **当前状态**：只读调查完成（V2：补充主动感知与记忆事实）；**设计未批准、实施未授权**，本阶段尚无代码改动。
- **需要你做什么**：审阅现状与设计文档；无需其他操作。
- **关键要点**：
  1. `inbox_messages` 是已存在的用户可见投影，写入点仅 3 处（`aijob_trigger.go` 2 处、`aitools.go` 1 处），天然适合做唯一输入钩子；
  2. 文档 `docs/10-inbox-design.md` 已确立“事实层 → 投影层 → 展示层 → 动作层”模型，收件箱只放“需要你知道的事”，审计记录全量；
  3. 后端可直接复用 `aiChatAgentWith` 工具循环、工具白名单、`web_search` 别名与 `withToolContext` 身份注入；`mail_advice.go` 是“记录 → LLM 建议”的现成先例；
  4. 前端已有主动聊天气泡与 `usePetChat`（仅回复后才落 AI Chat 会话），只需增加建议展示与拉取；
  5. 工作区存在上一轮未提交的桌宠聊天改动；经用户授权（`DEC-20261224-024` / `DEL-079`）将下列桌宠聊天相关文件纳入本阶段增量修改范围，其他无关未提交改动不触碰。
- **未决问题 / 风险**：设计尚未审查；审计 / 邮件记录的接入属于后续阶段，本阶段不实现。

> 文档类型：`DISCOVERY`
> Deliverable ID：`DEL-048`（V5）
> Stage ID：`stage12-1` / Task ID：`TASK-001`
> 日期：2026-12-24

## 1. 调查范围

- 后端：收件箱 / 审计 / 邮件记录模型与写入点、AI Agent 循环与工具注册表、配置结构、服务装配与路由。
- 前端：桌宠气泡与聊天 composable、AI 会话接口、轮询/生命周期位置。
- 治理文档：`docs/10-inbox-design.md`、`.project-execution/` 当前阶段索引。
- 非范围：不改动 `docs/` 既有文档；不评审工作区既有未提交改动。

## 2. 事实清单（代码证据）

### 2.1 收件箱与记录层

| 事实 | 证据 |
|---|---|
| `inbox_messages` 表字段：id/org_id/user_id/source/source_id/subject/body/link/read_at/created_at，后续迁移追加 status/summary/entity_type/entity_id/anchor/archived_at/replied_at | `internal/db/migrations/000010_inbox_audit.up.sql:6-20`；`internal/db/inbox_audit.go:28-55`（结构体字段） |
| 写入函数 `InsertInboxMessage` 写库并按用户裁剪保留条数 | `internal/db/inbox_audit.go:61` |
| 收件箱写入点仅 3 处：定时任务主消息、抄送站内信、`notify_user` 工具 | `internal/server/aijob_trigger.go:114`、`:128`；`internal/server/aitools.go:1956` |
| 审计写入 `InsertAuditLog` 分布在任务执行 / 通知 / HTTP 审计等 | `internal/server/audit.go`、`internal/server/aijob_trigger.go`、`internal/server/aijob_exec.go` |
| 邮件记录 `mail_logs` 由通知投递写入 | `internal/db/mail_logs.go`、`internal/notify/email.go` |
| 设计文档确立“事实层（job_runs/pipeline_runs/audit_logs）→ 投影层（inbox_messages）→ 展示层 → 动作层”，收件箱只放需要用户知道的事，不作为审计备份 | `docs/10-inbox-design.md` §1、§3 |

### 2.2 后端 AI / 工具 / 配置

| 事实 | 证据 |
|---|---|
| 统一非流式 Agent 循环 `aiChatAgentWith(agentOptions, ctx, rctx)`，按 `ToolNames` 白名单驱动多轮工具调用 | `internal/server/aijob_agent.go:132`、`:153` |
| 工具定义含写类审批标记 `NeedApproval`；内置只读工具含 `list_tasks`、`list_jobs`、`search_files`、`recall`、`query_activity` 等 | `internal/server/aitools.go:50-60`、`:120`、`:280`、`:289`；`internal/server/aimemory.go:131`；`internal/server/aiactivity.go:46` |
| 工具名解析 `expandToolAliases` 支持 `web_search` 别名，展开为名称含 search 的 `mcp_*` 工具 | `internal/server/aitool_alias.go:15`、`:25`、`:57` |
| 工具执行通过 `withToolContext(ctx, orgID, userID, ...)` 注入身份，身份来自 `pipeline.RunContext` | `internal/server/pipeline.go:45-47`、`:104`、`:124` |
| 邮件 AI 建议 `mail_advice.go` 复用同一 Agent 循环，工具仅放行 `web_search`（限制为 `mcp_*`），并说明站内工具用于邮件内容会泄露 | `internal/server/mail_advice.go:1-20`、`:100-140` |
| 桌宠行为 AI 独立接口 `/api/pet/think` 有用户级内存限流、超时、固定 JSON 输出协议，且按 ADR 不写业务审计 | `internal/server/aipet.go:176-260`、`internal/server/aipet_ratelimit.go` |
| 配置 `AIConfig` 当前含 `chat/embedding/mcp/code`，缺省配置在 `DefaultConfig`，合并逻辑在 `mergeConfig` | `internal/config/config.go:196-201`、`:368`、`:497` |
| 服务结构含进程内事件总线 `bus`、内存态 `pipelineLive`、`petThinkLimiter`；路由注册 `/api/pet/think` 与 `/api/inbox` 系列 | `internal/server/server.go:43`、`:51-55`；`internal/server/routes.go:106`、`:145-151` |
| 全平台 HTTP 审计排除 `/api/pet/think`、`/api/inbox` 等查询/无副作用端点 | `internal/server/audit.go:68` |

### 2.3 前端桌宠

| 事实 | 证据 |
|---|---|
| 桌宠气泡为独立浮层 `.pet-bubble-anchor`，单气泡样式 `.pet-speech.is-chat`，悬浮显示回复输入框 | `frontend/src/components/pet/PetLayer.vue:2549-2588` |
| 主动聊天入口 `requestPetChat(trigger)`，支持 `ai-panel` / `idle` / `manual`；`openPetChat` 调用 `usePetChat.startConversation` | `frontend/src/components/pet/PetLayer.vue:1145-1165`、`:1220-1267` |
| 气泡 15 秒自动隐藏，流式输出或悬浮/聚焦输入时暂停 | `frontend/src/components/pet/PetLayer.vue:213`、`:1091-1105` |
| `usePetChat` 复用 `/api/ai/chat` 流式与会话接口，维护 `baseMessages`，仅在 `userEngaged` 后 `queuePersistComplete` 落库 | `frontend/src/composables/usePetChat.ts:76`、`:102`、`:177`、`:182`、`:207` |
| 桌宠挂载/卸载生命周期在 `onMounted` / `onUnmounted` 管理监听器与定时器 | `frontend/src/components/pet/PetLayer.vue:2353`、`:2399` |

## 3. 缺口

1. 收件箱写入后没有统一的后台消费链路；桌宠现有主动聊天只由前端面板打开 / 空闲 / 手动触发，与业务记录无关。
2. 业务事件白名单仅 2 个 UI 信号且只更新上下文，不产生可见建议；各功能页面没有也不会成为桌宠输入源。
3. 前端没有拉取“后端生成建议”的接口与轮询；现有 `usePetChat` 只能由 AI 现场生成开场白，不能直接展示预生成文本并在回复后继续。
4. 审计 / 邮件记录尚未进入统一记录源；第一阶段只接 inbox，后续通过同一反应器扩展。

### 2.4 主动感知与记忆相关（V2 补充）

| 事实 | 证据 |
|---|---|
| 前端活动观察器仅记录离散活动分类与时间戳，明确不读键值、输入框内容、坐标、目标 DOM、页面文本，也不监听 keyup/keypress/pointermove | `frontend/src/living-pet/awareness/ActivityObserver.ts:1-6` |
| UIWorldObserver 只观察显式白名单区域与 `.main` 布局壳，不读文本/业务属性/输入值，不向 AI/存储/遥测写快照 | `frontend/src/living-pet/world/UIWorldObserver.ts:1-6` |
| 事件载荷白名单禁止输入框内容、密码/认证信息、聊天正文、文件内容、用户敏感业务数据 | `frontend/src/platform/events/types.ts:1-3` |
| 现有长期记忆为全系统唯一一套 `memories` 表（org/user/kind/content/tags/source/source_ref/pinned/content_hash 去重），由 DB 层 `AddMemory`/`UpdateMemory`/`DeleteMemory`/`SearchMemories`/`ListMemories` 提供 | `internal/db/migrations/000021_memories.up.sql:1-20`、`internal/db/memories.go:21-32`、`:52`、`:177`、`:216` |
| `memoryPreamble` 每轮按 pinned + 相关搜索注入最多 6 条长期记忆；`recall` 工具供模型主动查 | `internal/server/aimemory.go:20-32`、`:129`；`internal/server/aichat.go:337` |
| 对话记忆自动整理 `aimemory_extract.go` 已实现“后台一次 LLM 抽取 → JSON ops（add/update/delete）→ 复用 db 接口写入”，并有单次操作数上限与超时 | `internal/server/aimemory_extract.go:1-20`、`:47-60`、`:80` |
| `/api/ai/chat` 已有工具开关与 `memoryPreamble` 注入；工具表 `allTools` 包含内置只读/写工具、编排工具与 MCP 工具 | `internal/server/aichat.go:326-340`、`:431-433`；`internal/server/aitools_mcp.go:38-47` |
| `query_activity` 已能按 files/tasks/jobs/chats/inbox/audit 汇总“最近动静”，只回摘要行、只查当前用户 | `internal/server/aiactivity.go:1-12`、`:44-80` |
| 桌宠行为接口 `/api/pet/think` 无状态、不读记忆；桌宠气泡聊天的 system prompt 明确禁止调用工具 | `internal/server/aipet.go:51-78`；`frontend/src/composables/usePetChat.ts:86-88` |
| 桌宠功能开关 key 列表固定 7 个，默认关闭，需在 `PET_FEATURE_KEYS` / 默认存储中显式增加 `attention` 类开关 | `frontend/src/platform/events/types.ts:125`、`frontend/src/living-pet/runtime/FeatureFlags.ts` |

## 4. 约束与未知项

- 约束：不改 `inbox_messages` 表结构；不新增数据库迁移；后台消费不得阻塞站内信写入；日志不输出记录正文或用户内容；不新增写工具调用。
- 未知项：设计阶段需确认前端轮询间隔、内存队列 TTL/上限、默认开关与超时预算；这些作为设计参数给出并在设计评审中审查。
- 既有未提交改动（V5 范围定稿）：原 V1/V2 约束为“不修改既有未提交改动”；经 `DEL-078` F-05 指出本阶段必须扩展 `frontend/src/components/pet/PetLayer.vue`、`frontend/src/composables/usePetChat.ts`、`frontend/src/components/ai/AiChat.vue`，用户已授权（`DEC-20261224-024` / `DEL-079`，见 `decisions/STAGE12-1_DECISION_RECORD_SCOPE_UPDATE_V1.md`）将上述桌宠聊天相关未提交文件纳入本阶段增量修改范围；其他无关未提交文件仍不触碰。

## 5. V2 缺口补充（主动感知与记忆）

1. 桌宠当前没有“用户正在做什么/看什么/写什么”的语义焦点输入：只有页面模板与活动分类，没有当前文件/任务/运行/对话指针与停留时长。
2. 桌宠没有工作记忆：不知道用户最近一段时间的关注对象与操作节奏；`/api/pet/think` 无状态。
3. 桌宠气泡聊天没有接入长期记忆/工作记忆，system prompt 禁止调用工具，无法结合用户当前焦点读文件或任务。
4. 长期记忆虽已存在，但没有“桌宠观察 → 整理 → 沉淀”的写入路径与来源隔离；共享 `memories` 表需避免桌宠自动整理污染人工/对话记忆。

## 6. V3 事实补充（stage12-0 工具规范化已落地）

- `stage12-0/12-0a` 与 `12-0b` 已验收、基线冻结并部署（`BASELINE-STAGE12-0-V2`）：新增 `internal/server/tool_registry.go` 的 `toolCatalog()`、`toolsForProfile("pet")`、`authorizeTool`、`toolGrant`（`Profile/AllowTools/AllowEntries/AllowApproval/Stack/Depth`）；`aiChatAgentWith` 支持 `agentOptions.Grant`（见 `tool_registry.go`、`aijob_agent.go`、`pipeline.go`）。
- `toolsForProfile("pet")` 精确结果（catalog 顺序，`AllowAccess=read` + Groups files/tasks/jobs/memory/activity ⊕ Capabilities `web.search`）：`list_dir`、`read_file`、`search_files`、`list_tasks`、`list_jobs`、`query_activity`、`recall` + 只读 `mcp_*` 且能力 `web.search` 的检索工具；不含无审批写工具（`create_task`/`remember`/`update_memory`/`forget`）与 execute 工具（`run_pipeline`/`run_job`/`run_code`）。
- `runToolWithApproval` 当前默认使用 chat 根 grant（`AllowApproval=true`）且 `Deny` 分支未显式拦截（仅聊天普通场景不可达）；`handleAIChat`/`prepareAIChat`/`buildAIChatPayload` 当前固定下发 `allTools()`，尚未支持 `pet` 模式、pet 工具表/`petGrant` 与工作记忆注入。
- 因此 stage12-1 设计应直接消费 `toolsForProfile("pet")` + `petGrant`/`authorizeTool`，并补充 `aichat.go` 的 `pet` 模式与 `runToolWithApproval` 对既有 grant/`Deny` 的处理，不再维护局部工具白名单。

## 变更记录

- V2（2026-12-24）：按用户范围调整要求（`DEC-20261224-014`）补充 §2.4 主动感知/记忆相关现状事实与 §5 缺口；其余调查内容不变。V2 尚未提交设计审查。
- V3（2026-12-24）：补充 §6：stage12-0 工具规范化已交付，明确 `toolsForProfile("pet")` 结果、`agentOptions.Grant`、`runToolWithApproval`/`aichat.go` 现状与 stage12-1 消费方式。
- V4（2026-12-24）：按 `DEL-078` F-05 更新“既有未提交改动”约束（桌宠聊天相关前端文件纳入本阶段范围）；其余事实不变。
- V5（2026-12-24）：按第 2 轮审查 `DEL-080` 与用户授权 `DEC-20261224-024`（`DEL-079`）统一首屏/§4 范围表述，补充 auto 抽取来源隔离相关事实（`aimemory_extract.go` 当前可无过滤 update/delete/覆写 pet 记忆，需在设计中做双向来源保护）。

