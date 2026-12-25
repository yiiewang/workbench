# Workbench 现状审计与 DSH 架构研究报告

## 首屏摘要（面向人）

- **一句话结论**：Workbench 已是“单 Go 二进制 + SQLite + Vue SPA”的模块化单体，业务/文件/编排/调度/AI 工具/记忆/桌宠均已落地；与 DSH 的差距集中在 **统一 Core 上下文与服务注册、可卸载插件生命周期、持久化事件日志、Agent 运行时抽象、Capability Seam、Profile/Bundle 组合**，而非功能缺失。
- **当前状态**：只读调研完成（`DEL-101`）：Workbench 工作区 @ `336c56f`，DSH 源码 @ `e018ed8`；**未修改任何源码/配置/数据**。
- **需要你做什么**：结合 `DEL-102` 目标架构一起审阅；重点确认“借鉴哪些 DSH 设计、哪些不照搬”。
- **关键要点**：
  1. Workbench 现有能力大多以 `internal/server` 包内具体实现 + `Server` 字段装配的方式存在，`schedule.EventBus` 仅是进程内通知总线，无持久化、无类型化拦截点；
  2. 已有很好的“声明式”基础：`internal/pipeline` Definition 纯数据编排、`tool_registry.go` 工具元数据/Profile/统一授权、`jobs.target_json` 执行对象归一化，可直接演化为 Capability/Runtime 模型；
  3. DSH 的核心价值是 **“一切皆 Cordis 插件 + 可逆注册 + 三类事件 + Capability Seam + 单一 Session 事件日志”**；其代价是 TS/Node 生态、大量包和 Cordis 心智负担，不能直接搬进 Go 单体；
  4. 不可照搬点：全插件化启动（Workbench 仍需单二进制开箱可用）、Cordis HMR/pnpm 插件市场、多进程/桌面 Electron 宿主假设、完整 Session 投影体系的一次性落地。
- **未决问题 / 风险**：DSH 为公开仓库静态阅读，未运行其测试；Workbench 现状中部分数字（表/路由/工具数）随开发变动，以本文标注的 commit 为准。

> 文档类型：`DISCOVERY`（含 Part 1 现状审计 + Part 2 DSH 架构研究）
> Deliverable ID：`DEL-101`
> Stage：`2026-12-25_dsh-architecture-design` / Task ID：`TASK-001`
> 日期：2026-12-25
> 证据仓库：Workbench `336c56f`；DSH `e018ed8`（本地克隆 `/tmp/dsh-src`）

---

# 第一部分：Workbench 现状审计

状态标注约定：**已实现** / **部分实现** / **尚未实现** / **无法从代码确认**。

## 1.1 目录结构与核心模块

```text
workbench/
├── cmd/workbench/            入口：config → db.Open(迁移) → Server.New → iris 启动
├── cmd/probedb, cmd/probeui  运维探针
├── embed.go                  //go:embed frontend/dist（UI 编译期嵌入）
├── internal/
│   ├── config/               YAML 配置、默认值、非零合并、env 覆盖（含 pet.go）
│   ├── db/                   SQLite 连接/31 个迁移/RBAC/任务/会话/编排/Job/收件箱/审计/记忆/RAG
│   ├── server/               全部 HTTP handler、AI 代理/Agent/审批、工具表、编排装配、定时任务、桌宠、邮件
│   ├── rag/                  文件索引、混合检索（vec0 + FTS5 + RRF）、embedding、judge
│   ├── schedule/             手写 cron Scheduler + 进程内 EventBus + triggers
│   ├── notify/               SMTP 邮件、订阅 EventBus、模板/AI 排版
│   ├── mcpclient/            MCP Streamable HTTP 最小客户端（initialize/tools/list/call）
│   ├── pipeline/             声明式编排引擎（Definition/Step/Layers/Runner，零外部依赖）
│   └── sqlitevec/            sqlite-vec 静态扩展注册
├── frontend/                 Vue3 + TS + Vite SPA（PC + 移动 /m/*，共享 composables/api）
└── docs/                     01~12 历史设计/指南
```

规模快照（当前工作区统计）：`internal/server` 约 3.17 万行 Go（含测试）；`internal/db` 53 个 Go 文件；前端 `views` 10 个目录项；路由注册约 80+ 个 API（`routes.go` 按域拆 3 个 register 函数）。

| 维度 | 现状 | 证据 | 状态 |
|---|---|---|---|
| 交付形态 | 单 Go 二进制（iris v12），前端 `embed` 进二进制，静态资源只读；用户文件走磁盘目录（org/user 分根） | `cmd/workbench/main.go`、`embed.go`、`internal/server/server.go`、`docs/03-design.md` §2.1 | 已实现 |
| 数据库 | SQLite 单文件 WAL、单连接；31 个内嵌迁移（`000001`~`000031`）；表约 23 张（orgs/users/roles/user_orgs/user_org_feature/shares/rate_limits/app_secrets/notify_log/tasks/file_index_state/file_chunks/rag_meta/ai_sessions/ai_session_messages/ai_runs/pipeline_runs/jobs/job_runs/schedule_triggers/inbox_messages/audit_logs/job_state/memories/mail_logs） | `internal/db/migrations/*.up.sql`、`internal/db/db.go` | 已实现 |
| 服务装配 | `Server` 结构体直接持有 `db/cfg/rag/scheduler/bus/mcpTools/aiApprovals/pipelineLive/petSubsys/...`，`New()`/`NewAssembleOnly()` 手工装配 | `internal/server/server.go:28-84` | 已实现（硬编码装配） |
| 配置 | YAML struct + `DefaultConfig` + `mergeConfig` + `ApplyEnv`；配置项逐步膨胀（`server/ai/notify/schedule/pet_reaction/pet_attention/...`） | `internal/config/config.go`、`internal/config/pet.go` | 已实现（无组合/继承） |
| 鉴权与身份 | 无状态 Bearer token（HMAC），`X-Org-Id` 切组织；每请求 `AuthMiddleware` 解析 org/user；`org_id + user_id` 是存储隔离键 | `internal/server/auth.go`、`middleware.go` | 已实现 |
| 模块依赖 | `server` 单向依赖 `db/rag/schedule/notify/mcpclient/pipeline/config`；`pipeline` 零依赖，通过注入 `Executor` 回调 server | `docs/03-design.md` §3.3 | 已实现 |
| 扩展落点 | 新增能力需改 `server` 内多处：工具写 `aitools.go`/`tool_registry.go`，编排类别改 `parseUses`+`Executor`，事件 topic 改 `KnownTopics`，定时 job 改 `Server.New`，路由改 `routes.go` | `docs/03-design.md` §9 | 部分实现（有约定、无插件机制） |

## 1.2 数据模型与存储

| 领域 | 表 | 说明 | 状态 |
|---|---|---|---|
| 身份/RBAC | `orgs`, `users`, `roles`, `user_orgs`, `user_org_feature`, `app_secrets`, `rate_limits` | 组织/用户/角色/功能开关/密钥/限流 | 已实现 |
| 任务 | `tasks`（含标签、提醒、重复、父子、完成时间等多次迁移）、`job_state` | 个人/成员任务，revision 乐观锁 + 30s 轮询 | 已实现 |
| 文件/检索 | `file_index_state`, `file_chunks`, `rag_meta`；磁盘 org/user 根目录 | 文件本体在磁盘，DB 只存索引/元数据（**文件与 DB 关联弱**） | 部分实现 |
| AI 会话 | `ai_sessions`（前端 UI 快照 JSON）、`ai_session_messages`, `ai_runs`（后台运行镜像） | 服务端不理解消息语义；后台 run 300ms 游标增量 | 部分实现（非事件日志） |
| 编排/调度 | `pipeline_runs`（终态归档，运行态内存 `pipelineLive`）、`jobs`（`target_json` 内联 Definition）、`job_runs`, `schedule_triggers` | 无独立 Workflow Definition/Version 表 | 部分实现 |
| 消息/审计 | `inbox_messages`（统一投影：来源/状态/主题/摘要/link/body）、`audit_logs`, `mail_logs`, `notify_log` | 收件箱已是统一消费面 | 已实现 |
| 记忆 | `memories`（kind/content/tags/source/source_ref/pinned；`source=pet/auto/chat/...`） | 来源隔离 + 长期记忆注入/抽取 | 已实现 |
| 事件 | 无持久化业务事件表；`schedule.EventBus` 仅进程内 topic→handler | 无事件顺序/重放/类型化事件目录 | 尚未实现 |

## 1.3 API、前端与交互

- **API**：全部集中在 `internal/server/routes.go` + 各域 handler；统一响应封装（`response.go`/`codes.go`）；全平台审计中间件按副作用请求写 `audit_logs`（`audit.go`）。状态：**已实现**。
- **前端**：`frontend/src/{api,composables,components,views,layouts,stores,router,living-pet,pet2d}`；PC 与移动两套视图共享 `useAIChat`/`api/*`/`AiMessage.vue`；断连通过 `run_id` + 300ms 游标轮询恢复。状态：**已实现**。
- **前端 ↔ 后端契约**：REST + SSE（`/api/ai/chat`、`/api/pipeline/runs/{id}/stream`）；无 WebSocket；事件/通知由轮询或收件箱投影消费。状态：**已实现**。

## 1.4 现有插件/扩展机制与 AI 能力

| 能力 | 现状 | 证据 | 状态 |
|---|---|---|---|
| 外部工具（MCP） | 配置 `ai.mcp.servers`，启动拉取 tools，命名 `mcp_<server>_<tool>`，默认审批；仅 stateless HTTP | `internal/mcpclient/client.go`、`internal/server/aitools_mcp.go` | 部分实现 |
| 内置 AI 工具 | 20+ 个内置工具（文件/任务/作业/通知/邮件/编排/代码/记忆/活动），统一 `aiTool` + `toolCatalog()` + Profile（`chat/pet/mail_advice`）+ `authorizeTool` | `internal/server/tool_registry.go`、`aitools.go` | 已实现（框架化但仍在 server 包内） |
| Agent 循环 | `aiChatAgentWith(agentOptions{StepID,Prompt,System,ToolNames,Grant,...})`；流式 SSE；写工具审批 `aiapproval.go`；多轮工具调用；无独立 Agent Runtime 抽象/恢复/暂停 | `internal/server/aijob_agent.go`、`ai.go`、`aiapproval.go` | 部分实现 |
| 编排 Pipeline | `pipeline.Definition{Name,AllowWrite,Steps}`，`Step{Uses: tool/*|api/*|llm, Needs, When, If, Retry, With}`，DAG 分层并行、插值、步骤日志、运行态 SSE、失败即停；`run_pipeline`/`run_job` 套娃保护（作用域 grant、循环/深度 4） | `internal/pipeline/pipeline.go`、`internal/server/pipeline.go` | 已实现（无版本化定义库；Definition 内联 job） |
| 调度 | 手写 cron + `EventBus`（异步 goroutine + panic recover）+ 通用触发 `schedule_triggers` CAS 租约 | `internal/schedule/{scheduler,bus,triggers}.go` | 部分实现（无持久化队列/重试/死信） |
| 长期记忆 | `memories` + `memoryPreamble` + 自动抽取 + 桌宠整理器 + 来源隔离 | `internal/server/aimemory*.go`、`pet_memory.go` | 已实现 |
| 桌宠感知 | `POST /api/pet/attention` 工作记忆 + PetMind 单 worker + 只读 `petGrant` + 反应队列 + 前端 `AttentionObserver` | `pet_attention.go`、`pet_reactor.go` | 已实现 |
| 插件系统/生命周期 | 无插件注册表、无 loader/卸载、无服务接口抽象 | 全仓库无 plugin 实现 | 尚未实现 |
| 技能（Skills） | 无（仅工具/Profile） | `grep skill` 无实现 | 尚未实现 |
| 事件系统 | 仅 `schedule.EventBus` 进程内通知；无持久业务/Agent 事件日志、无订阅去重/重放 | `internal/schedule/bus.go` | 尚未实现 |
| 能力抽象（Capability Seam） | 部分：AI 工具统一描述符；但文件、邮件、检索、模型、沙箱等仍是 `Server`/包直接调用 | `tool_registry.go` vs `fsx.go`/`mail.go`/`rag/` | 部分实现 |
| Profile/Bundle | 仅有工具 Profile（`chat/pet/mail_advice`），无 Workspace/环境 Profile 组合 | `tool_registry.go` | 部分实现 |

## 1.5 主要缺口（对应用户目标）

1. **没有统一 Core / 服务注册**：`Server` 是“上帝对象”，所有能力直接作为字段或包函数被调用，替换实现需要改 `server`。
2. **没有可卸载插件生命周期**：注册只增不减，配置变更需重启；工具/触发/job 在 `New`/`init` 内硬编码。
3. **事件不是一等公民**：业务事实、Agent 执行过程、运行时通知混在 `audit_logs`/`inbox_messages`/`ai_runs`/`pipeline_runs` 中，无统一事件总线和持久日志；也没有“什么模型可见必须可重建”的约束。
4. **Agent 运行时绑定 `server`**：定时任务、对话、桌宠、邮件建议各自调用 agent；无统一 `AgentRuntime`/Session 恢复/回放/分叉。
5. **工作流无版本化定义**：Definition 内联在 `jobs.target_json`，无 `workflow_definitions/versions`、无草案/模拟/发布/回滚；渐进式工作流固化缺少数据基础。
6. **Workspace 概念薄弱**：文件在磁盘、任务/记忆/会话在 DB，无统一 Workspace/Artifact 实体与文件↔执行记录关联。
7. **Profile 只有工具白名单**：没有把 AI Provider、工作流、Skills、权限策略、Workspace 模板组合成一个可切换环境。

---

# 第二部分：DSH 架构研究报告

> 证据来源：`/tmp/dsh-src` @ `e018ed8`；重点文件 `AGENTS.md`、`docs/architecture.md`、`docs/cordis-primer.md`、`docs/tool-execution-pipeline.md`、`docs/capability-seams.md`、`packages/README.md`、`docs/subsystems/persistence.md`、`packages/{core,preset,bundle,boot/plugin-manager,workspace,session}/README.md`。

## 2.1 总体：all-plugin Cordis 架构

- DSH 是 TypeScript/Node 的 **all-plugin Cordis agent harness**（`AGENTS.md`）：“几乎所有产品部件都是插件，包括模型适配器、工具注册表、Session 日志与 Agent Loop 本身”，因此每一块都可被配置替换，没有特权核心。
- 包组织：`packages/` 下 61 个包组（`core/`, `llm/`, `fs/`, `shell/`, `sandbox/`, `skill/`, `mcp/`, `session/`, `storage/`, `workspace/`, `preset/`, `bundle/`, `boot/`, `interaction/`, `client/`...），每个组 README 是权威包地图（`packages/README.md`）。
- 交付：`apps/` 提供 CLI/Web/Electron Desktop；`dsh --profile <name>` 按 profile+bundle 层叠装配插件树（`docs/architecture.md` 「Profiles and bundles」「Application launch」）。

**为什么这样设计**：一个 harness 要同时服务 CLI、Web、桌面、SDK、headless，不同宿主需要不同能力组合；把能力做成可替换插件 + 分层配置，才能一套内核多形态交付。
**对 Workbench**：思想值得借鉴（能力可替换、可组合、可关闭），但 Workbench 是单二进制 Go + SQLite 的模块化单体，不需要 pnpm/进程内 HMR/桌面宿主这一整套。

## 2.2 插件系统与生命周期

- **插件定义**：实现 `Service` 的对象/函数（可带 `inject` 与 `apply(ctx)`）或 `Service` 子类（`docs/cordis-primer.md` “Cordis In Five Ideas”）。
- **依赖声明**：`inject` 声明所需服务，插件等待依赖就绪再激活；加载顺序由服务依赖表达而非手工 boot 顺序。
- **可逆注册**：所有贡献（prompt 段、tool schema、adapter、provider、listener）都通过 `ctx.effect()` / `ctx.on()` 安装，返回 disposer；卸载/重载时自动回滚（`AGENTS.md`: “Registrations are effects”）。
- **插件管理**：`packages/boot/plugin-manager` 管理当前 profile 的 plugin/bundle（启停/安装/卸载），有 HMR 时即时生效否则 `restart-required`；模型侧 `plugin_manager` 工具需要 `danger-full-access` 或逐次审批，且 Host 代码在 workspace sandbox 外执行（README plugin-manager）。
- **错误隔离/安全**：见 `docs/defensive-patterns/README.md`、`SAFETY.md`；插件安装/卸载需审批。
- **评估**：DSH 插件粒度极细（一能力一包，60+ 组），Workbench 若照搬会引入巨大调度/构建/心智成本。建议 Workbench 走“**编译期内置模块 + 运行期可选插件（规则/工具/能力 Provider）**”，插件模型只覆盖真正需要外部扩展的边界（工具、Provider、事件订阅、工作流步骤），不把核心循环插件化。

## 2.3 Cordis Context 与 Service Registry

- **Context 是服务仓库**：服务以稳定 key 挂在 `ctx.<key>`（`ctx.tools`, `ctx.llm`, `ctx.sessions`），插件按 key 查找，不 import 具体实现。
- **依赖注入**：`inject` 声明依赖；scope（`packages/core/scope`）提供按 Agent/分组隔离的注册世界：子 scope 继承祖先贡献、最近定义优先、`dispose()` 回收该 scope 全部注册。
- **事件与服务的分工**：拦截/策略优先事件（waterfall），直接能力调用优先 service 方法（`cordis-primer.md` Practical Rules）。
- **评估**：适合 Go 的等价实现是：轻量 `core.App/Context`（显式注册服务接口 + 逆序关闭）+ 基于接口的依赖注入 + `Scope`（按 org/user/job/agent 派生可回收注册）。无需反射 DI 容器，也无需复制 Cordis API。

## 2.4 Event System（三类事件 + 五种分发）

DSH 把事件分三域（`docs/architecture.md`「Events」）：

| 域 | 例子 | 是否持久 | 用途 |
|---|---|---|---|
| Session events | `turn/*`, `step/*`, `user/message`, `assistant/message`, `tool/call`, `tool/result` | 持久（append-only log） | 模型可见历史的事实来源，可重放/分叉/恢复 |
| Agent events | `agent/creating`, `agent/status`, `agent/pre-step`, `agent/request`, `agent/request-finish`, `tools/pre-execute`… | 进程内 live | 观测/拦截在途工作（waterfall 可改写） |
| Capability events | `fs/*`, `tools/*`, `telemetry/*` | 进程内 | 给能力缝挂策略与适配器，无需 import loop |

- **分发模式**：`emit`（不等待观察）、`waterfall`（环绕中间件，必须 `next()`）、`parallel`（并行等待）、`serial`（串行有序）、`bail`（首个 bail 短路）。事件名通过 TS declaration merging 扩展，并生成目录（`docs/persistence-catalog.md`、`gen-doc-graphs`）。
- **错误/顺序**：`agent/turn-stopping` 串行无 next；持久事件通过 `session/event` 同步通知、后台批量落盘，`session/flush` 作为排序/错误观察点（`docs/subsystems/persistence.md`）。
- **对 Workbench**：现有 `schedule.EventBus` 只有“无序异步 emit”且无持久化。建议建立 **统一 But 分域** 的事件总线（业务事实事件、Agent 执行事件、系统通知），但**不要把业务事实塞进 Agent Session**；持久化用独立的 `domain_events`/`execution_events` 表。Go 侧无需五种模式全量实现：先提供 `Publish`（异步通知）+ `EmitSync`/`Hook`（同步拦截链表，可改写/短路）即可覆盖 90% 需求。

## 2.5 Agent Runtime 与工具执行管线

- **核心职责分离**：`core/session`（事件定义/日志）、`core/system-prompt`（prompt 段与 tool schema 装配）、`core/tools`（scoped 工具注册 + 受守卫执行管线）、`core/agent`（Agent 接口/注册/事件）、`core/agent-loop`（默认驱动实现）、`llm/llm`（消息/流词汇 + adapter seam）。
- **Turn/Step 流程**（`docs/architecture.md`「Turn flow」）：`turn/start` → 声明输入并快照 model 选择与 `ToolStep` → 组装 prompt/tool schema → `agent/pre-step`（可 reject/rewrite）→ `step/start` → `agent/request` → 流式调用模型 → 记录 `assistant/message`/`assistant/attempt` → `tool/call` → `tools/pre-execute` → guards → `ctx.approval` → `tools/execute` → `toolBody` → fs/write-intent → `tools/post-execute` → `finalizeContent` → `tools/result` → 下一 step 或 `turn/end`。
- **工具执行管线**（`docs/tool-execution-pipeline.md`）：模型工具调用先记 `tool/call` 再执行；pre-execute waterfall（hooks/permission/sandbox）→ 单调 guards（deny/abstain）→ 一次性审批 `ctx.approval`（不可用则拒绝）→ execute waterfall（timeout/retry/metrics 环绕）→ 工具体 → post-execute（accept/block/replace/add context）→ finalize → `tools/result` 通知 → 落 `tool/result` 事件。
- **约束**：“Model-visible ⟺ logged”：凡进入模型请求的内容必须能从 Session 日志重建；新行为挂文档化扩展点，改 loop 必须更新架构文档（`AGENTS.md`）。
- **Adapter**：`llm/llm` 定义 adapter seam，`llm-deepseek`/`llm-pi-ai` 等作为 provider 注册。
- **评估**：Workbench 已有类似雏形（`tool_registry.go` 的统一工具描述符/Profile/授权 + `aiChatAgentWith` 循环 + `run_pipeline`），但缺少：可被拦截的 pre/post 工具管线事件、审批作为独立 seam、多 Agent Runtime 适配接口、Session 日志即事实来源。**建议直接借鉴“工具管线 = 多个可插拔阶段 + 单一结果归一化”，用 Go 中间件/函数链实现，不引入 Cordis。**

## 2.6 Session Log 与持久化

- **单一事实来源**：Session 是 append-only `SessionEvent` 日志；`deriveMessages()` 从日志投影模型历史；`assistant/message` 内嵌完整紧凑流，`assistant/attempt` 保留失败/重试/取消尝试但不进模型历史（`docs/architecture.md`「Session log」）。
- **持久化缝**：`SessionPersistence` 抽象，内置 JSONL（zstd 帧、崩溃安全追加）与 SQLite（一事件一行、大 payload 压缩、派生表支持 SQL 查询模型调用/工具调用/压缩）两个 backend（`docs/subsystems/persistence.md`）。
- **格式演进**：`SESSION_FORMAT_VERSION` + 相邻 `vN→vN+1` 迁移包；提交的代际文件不重命名/覆盖/删除；未知事件默认拒绝除非 `ignorable`（`AGENTS.md`、`docs/session-format-status.md`）。
- **恢复/分叉/投影**：崩溃留下未闭合 `turn/start` 由 reader 计算 `interruptedTurnClosers` 补 `turn/end`；fork 复制父前缀；`ctx.sessionProjections` 提供可注册折叠投影；`session-query` 提供全文/语义检索（`docs/subsystems/persistence.md`、`packages/session/README.md`）。
- **对 Workbench**：这是最值得借鉴、也最难一步到位的部分。Workbench 当前 `ai_sessions.messages` 是前端 UI 快照，`ai_runs` 只是输出镜像，服务端无法重建 Agent 过程。建议分两步：**P0 建立不可变执行事件追加表（含 step/tool_call/tool_result/assistant_attempt），提供“按日志重建消息”纯函数；P2 再补分叉/回放/压缩**。不要合并业务事件表、Workflow 执行日志、Session 日志。

## 2.7 Profile / Bundle / Preset

- **Profile**：Harness home 中的命名组合，列出 stacks bundles、独立安装插件、用户 `cordis.patch.yml`；**Bundle**：可安装的分发层，声明 `dsh.bundle.patch`（patch 层叠在空 entry 列表上，固定优先级：bundle → profile patch → home/invocation patch）；`dsh --profile web --dump-config` 可查看最终插件树。
- **Agent Preset**：按 Session 选择不同 Agent 组合（`packages/preset`）：Host 共享同一 Agent loop，每个 Agent 只看到所选 revision 的 tools/prompts/skills；`isolate` realm 支持服务隔离；profiles/agent-preset rows 只读由 profile 管理。
- **配置模型**：`cordis.yml` 是显式配置树，可 patch；没有隐式默认（“Misconfiguration fails loud”）。
- **对 Workbench**：可用“**Workspace Profile**”轻量版：一个 Profile 资产（YAML/JSON）组合：AI Provider/模型、工具 Profile 与 MCP 列表、Skills、权限策略（allowWrite/审批规则）、工作流模板、Workspace 模板与默认目录；内置 `personal/developer/business` 三模板 + 自定义。实现上用“配置覆盖链（内置默认 < Profile < 环境变量/运行参数）”+ 强校验，不做 HMR/插件市场。

## 2.8 Capability Seam（能力接口/Provider/Consumer）

- DSH 定义 **Seam = Service Definition（接口）+ Service Provider（实现）+ Consumer（通常是模型工具）**；只承担一个角色不算 seam。示例：`ctx.fs`、`ctx.shell`、`ctx.subprocess`、`ctx.sandbox`、`ctx.llm`、`ctx.web`、`ctx.skill`、`ctx.agentPresets`、`ctx.attachments`、`ctx.sessionPersistence`。
- 好处（`docs/architecture.md`「Capability seams」）：换文件系统/子进程 Provider 到远程 sandbox，Bash/PTY/LSP 整体跟着换，无需 fork 工具；Subagent Provider 可从“新子 Agent”到“委派给另一个产品”自由替换。
- 生成图见 `docs/capability-seams.md`（自动生成，含每个服务的 owner/provider/consumer）。
- **对 Workbench**：应统一为 `internal/capability`：`Capability`（接口/描述）+ `Registry` + `Provider` + `Consumer`；首批 seam：`fs`、`shell/sandbox`、`llm`、`web`、`skill`(后续)、`mcp`、`sessionStore`、`workflowRuntime`、`eventSink`。Workflow/工具只依赖接口，不依赖具体 HTTP/MCP/内置实现。

## 2.9 DSH 做得好的地方 / 不适合 Workbench 的地方 / 需要重新设计

| 领域 | 为什么好（解决的问题） | 可直接借鉴 | 不适合 Workbench / 需重设计 |
|---|---|---|---|
| all-plugin Cordis | 多宿主（CLI/Web/桌面/SDK）复用同一内核，能力可替换 | 能力可替换、按 key 取服务、可逆注册 | 61 个包组、pnpm/HMR/插件市场/进程内模型热重载过重；Go 单体无需“每个 prompt 段都是插件” |
| Service + inject | 去掉硬编码装配顺序与强耦合 | 显式服务注册与依赖声明 | 不引入反射 DI 容器；用构造器/注册表显式装配 |
| 三类事件 + waterfall | 观察/拦截/策略与核心解耦，可追踪 | 分为持久事件/运行态拦截/系统通知；Go 用函数链 `Hook` | 不做 5 种分发模式全量；不把业务事实混入 Session 事件 |
| Tool pipeline | 权限/审批/沙箱/超时/重试/后处理可组合 | pre-execute→guards→approval→execute→post-execute→result 阶段 | 现有 Go `authorizeTool` 保留为 guard 之一；管线由 `tool_registry` 演化 |
| Session 事件日志 | 模型可见=可重建，可恢复/分叉/回放/迁移 | 追加式日志、纯函数 deriveMessages、格式版本 | 一次性全量迁移到 vN 生成式不适合；Workbench 用 SQLite 单表 append + 版本列即可 |
| Profile/Bundle | 多形态、多团队共享同一内核 | 内置 Profile 模板 + 显式覆盖优先级 + 启动校验 | 不引入 bundle 安装/依赖解析；Profile 是数据资产而非 npm 包 |
| Capability Seam | 换 Provider 即换产品能力 | 接口+注册表+Provider+Consumer | 首批只做 5~8 个核心 seam，避免过度抽象 |
| Workspace 实体 | 把项目/会话/目录分组，会话历史不丢 | Workspace/Artifact 与执行记录通过 id 关联 | Workbench 文件在磁盘，需要新增 `workspaces`/`artifacts` 元数据映射，不改用户目录可读性 |
| 约束/门禁 | “插件而非改 loop”、错误类型化、prose/文档生成 | 扩展点清单 + 失败显式/不可用降级策略 | 不照搬其严格 TS/文档生物链，按 Workbench 现有 Go 测试与治理流程落地 |
