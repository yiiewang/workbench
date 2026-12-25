# Workbench 目标技术架构与演进设计（DSH 借鉴）

## 首屏摘要（面向人）

- **一句话结论**：在保留“单 Go 二进制 + SQLite + 模块化单体”的前提下，借鉴 DSH 的 **服务注册、可逆模块、三类事件、工具执行管线、Capability Seam、Session 事件日志、Profile 组合**，把 Workbench 演进为“Core + Workspace + Business + Capability + Runtime + AI”的六层平台，而不是照搬 Cordis/插件市场成为另一个 Agent Harness。
- **当前状态**：设计方案（`DEL-102`），**未修改任何源码/配置/数据结构**；待用户确认架构方向。
- **需要你做什么**：确认（1）六层目标架构与首批 Capability Seam；（2）P0/P1 范围与顺序；（3）是否认可“**自建轻量 Core，不直接集成 DSH，仅通过 Adapter 兼容**”的路线。
- **关键要点**：
  1. **Core 是轻的**：`App` 提供一个显式服务注册表和有序关闭；不引入反射 DI，不把现有 `Server` 拆成 60 个包；
  2. **事件分域**：业务事实（`domain_events`）、执行事实（`execution_events`，含 Agent/Workflow）、系统通知（进程内总线）三套，不合并成一张日志表；
  3. **Agent 与 Workflow 统一到可恢复执行模型**：定义/版本/执行/事件分层；Agent Session 是执行事件的一种，不是业务状态存储；
  4. **渐进式工作流固化**用数据闭环：记录（执行事件 + 产物 + 用户修改）→ 识别相似模式（规则+嵌入）→ 生成 Definition 草案 → 校验/模拟 → 用户确认 → 版本发布 → 观察/回滚；
  5. **渐进落地**：P0 只做 Core/事件/执行日志/Workspace 元数据四件底座；P1 做 Capability + Unified Runtime + Agent Adapter；P2 插件与工作流版本化/固化；P3 自然语言业务构建。
- **未决问题 / 风险**：P0 会触碰执行主链路（建议先影子写入/双写过渡）；工作流固化依赖足够样本量，早期只做“建议草案”不做自动发布；详见 §十。

> 文档类型：`DESIGN`
> Deliverable ID：`DEL-102`
> Stage：`2026-12-25_dsh-architecture-design` / Task ID：`TASK-001`
> 日期：2026-12-25
> 状态声明：**设计尚未获用户批准，未授权实施。** 本文所有 Go 接口为设计草图，不是现有代码。

---

# 第三部分：架构对比

| 设计领域 | Workbench 当前实现 | DSH 设计 | 建议方案（Workbench） |
|---|---|---|---|
| 内核/装配 | `Server` 上帝对象 + `New()` 手工装配；包级依赖 | Cordis `Context` 服务仓库 + `inject` + 可逆 `effect` | `internal/core`: `App` 服务注册表 + 生命周期（`Register/Get/MustGet/Provide`）+ 模块 `Init(ctx)`/按逆序 `Close`；`Server` 保留为 HTTP 适配层 |
| 插件/扩展 | 无；新增能力改多处；MCP 仅工具级 | all-plugin，60+ 包组，bundle/profile 层叠，HMR + 插件市场 | 编译期内置模块 + 运行期 `plugin` 仅用于外部扩展（工具/Provider/事件订阅/工作流步骤）；不热重载、不做插件市场 |
| 事件系统 | `schedule.EventBus` 进程内异步通知，无持久化 | 持久 Session 事件、live Agent 事件、Capability 事件；5 种分发 | 三类：`domain_events`（持久业务事实）、`execution_events`（持久执行事实）、`EventBus`（进程内通知）；Hook 链替代 waterfall，先不做 bail/serial |
| Agent Runtime | `aiChatAgentWith` 写死在 `server`，工具直接调用 | `core/agent` 接口 + `agent-loop` 驱动 + llm adapter seam + tools pipeline | `internal/runtime/agent`: `AgentRuntime` 接口 + 内置循环实现；`AgentAdapter` 适配外部 runtime；工具执行管线 `PreExecute→Guards→Execute→PostExecute` |
| 工具/权限 | `tool_registry.go` 元数据/Profile/`authorizeTool`，已有基础 | scoped tool registry + guarded pipeline + `ctx.approval` 一次性审批 | 保留 `tool_registry` 并演进为 `capability.Registry` 的 consumer 视图；审批作为管线阶段；权限继续以 `NeedApproval + grant` 为准 |
| 执行历史 | `ai_sessions.messages`（UI 快照）、`ai_runs`（输出镜像）、`pipeline_runs`（终态） | 单一 append-only SessionEvent 日志，`deriveMessages()` 纯投影，格式版本化 | 新增 `execution_events` append-only 表（`execution_id, seq, kind, payload`）+ 纯函数重建消息；`ai_sessions` 保留 UI 元数据；Workflow 运行/Agent 会话共享执行事件模型 |
| Workflow | `pipeline.Definition` 内联 `jobs.target_json`，无版本/草案/模拟 | 无独立 Workflow 引擎（Agent Loop + tools/preset 组合） | 建 `workflow_definitions`/`workflow_versions`；执行仍复用 `internal/pipeline` Runner；支持 draft→validated→published→archived 与回滚 |
| Capability | 工具统一描述符；fs/mail/rag/sandbox 直接调用 | Seam=Definition+Provider+Consumer；换 Provider 即换能力 | `internal/capability`: `Capability` 接口 + `Registry` + `Provider`；首批 `fs/llm/web/mcp/runtime/store`；工具与 Workflow 只消费接口 |
| Profile/Bundle | 仅工具 Profile（chat/pet/mail_advice） | Profile 层叠 bundle + patch，Agent preset 每会话组合 | Workspace Profile 资产（YAML）：模型/工具 Profile/MCP/Skills/权限策略/默认工作流/Workspace 模板；内置三模板 + 自定义；不做安装式 bundle |
| Workspace | 磁盘目录分根 + 任务/记忆/会话分表，缺统一实体 | `workspace` 实体 + 会话归属 + 环境目录，解绑项目不删文件 | 新增 `workspaces`/`artifacts` 元数据（id、路径、hash、来源执行），文件系统仍是用户可见载体 |
| 业务对象/流程 | 固定 `tasks` 表 + `jobs/pipeline`；无通用业务引擎 | 无（DSH 不是业务平台） | 本项 DSH 无直接参考：以 `workflow_definitions` + 声明式动作/条件 + `domain_events` 演进轻量 Business Engine，不急于造通用低代码引擎 |
| 部署/运维 | 单二进制 + SQLite，零外部中间件 | CLI/Web/Electron/SDK，Node 生态 | 保持单二进制；新增模块全部进程内库；日志/状态继续落 SQLite；可观测性用结构化日志 + 执行事件 |

---

# 第四部分：目标架构

## 4.1 总体架构图

```text
┌──────────────────────────── 交互形态（薄入口） ─────────────────────────────┐
│  Web SPA（PC/移动）   CLI（后续）   SDK/Webhook（后续）   MCP Client（外部）  │
└──────────────────────────────────┬─────────────────────────────────────────┘
                                   │ HTTP/SSE（现 iris 层，保留）
┌──────────────────────────────────▼─────────────────────────────────────────┐
│                         A. Core（轻内核，internal/core）                     │
│  App/Context · ServiceRegistry · Module 生命周期 · 配置加载与强校验           │
│  EventDispatcher（Hook 链）· 逆序关闭 · 健康检查                              │
└───────┬───────────────┬───────────────┬───────────────┬───────────────┬─────┘
        │               │               │               │               │
┌───────▼──────┐ ┌──────▼───────┐ ┌─────▼───────┐ ┌─────▼───────┐ ┌─────▼───────┐
│ B. Workspace │ │ C. Business  │ │ D. Capability│ │ E. Unified  │ │ F. AI System│
│   System     │ │   Engine     │ │   System     │ │   Runtime   │ │             │
│ files/project│ │ entity/rule/ │ │ Registry +   │ │ Executions  │ │ ModelRouter │
│ artifact/ver │ │ lifecycle/   │ │ Providers:   │ │ Scheduler   │ │ AgentRuntime│
│ 关联执行记录 │ │ workflow     │ │ fs/llm/web/  │ │ TaskQueue   │ │ ContextAsm  │
│              │ │ engine       │ │ mcp/skill/   │ │ Permission  │ │ Prompt/Skills│
│              │ │              │ │ store/runtime│ │ Approval    │ │ AI Builder  │
│              │ │              │ │              │ │ Recovery/   │ │             │
│              │ │              │ │              │ │ Retry/Audit │ │             │
└──────┬───────┘ └──────┬───────┘ └──────┬──────┘ └──────┬──────┘ └──────┬──────┘
       │                │                │               │               │
       └────────────────┴────────┬───────┴───────────────┴───────────────┘
                                 │
┌────────────────────────────────▼─────────────────────────────────────────────┐
│ G. 存储与事件底座（internal/store / internal/events）                          │
│ SQLite（业务表 + execution_events + domain_events + workflow_* + memories）   │
│ 磁盘文件（org/user 根，Workspace 映射）  ·  进程内 EventBus（通知）            │
└──────────────────────────────────────────────────────────────────────────────┘
```

约束：所有层只能通过 Core 拿服务；业务层不 import HTTP/MCP/DB 具体驱动；AI System 不直接改业务表（写操作必须经 Capability/Runtime 的权限与审批）。

## 4.2 模块依赖图

```text
cmd/workbench
  └─> internal/server (HTTP/SSE 薄适配 + 向后兼容 handler)
        ├─> internal/core (App/Registry/Config/Events)
        ├─> internal/workspace  (Workspace/Artifact/FileMeta)
        ├─> internal/capability (Registry + Providers: fs, llm, web, mcp, store)
        ├─> internal/runtime    (Execution, Scheduler, Queue, Permission, Approval, Recovery)
        ├─> internal/agent      (AgentRuntime 接口 + 内置循环 + Prompt/Context)
        ├─> internal/workflow   (Definition/Version/Runner；复用 internal/pipeline)
        ├─> internal/business   (Entity/Rule/Lifecycle —— P2+ 轻量)
        ├─> internal/events     (EventBus + Store)
        └─> internal/{db, rag, notify, schedule, mcpclient, pipeline}  (现有包保留)
internal/pipeline 保持零外部依赖（现状），被 workflow 复用
```

依赖规则（架构约束）：`core` 与 `pipeline` 不依赖任何业务包；`capability` 只依赖接口与配置；`agent`/`workflow` 只依赖 `capability` 与 `runtime` 接口；`server` 是唯一知道 iris 的包。

## 4.3 插件系统架构图

```text
内置模块（编译期，固定）         运行期插件（可选，配置启用）
┌────────────────────────┐       ┌─────────────────────────────────────┐
│ core / db / server     │       │ plugin.yaml / config.plugins[]      │
│ runtime / capability   │       │  ├─ tool plugins（注册 aiTool）      │
│ agent / workflow       │◄──────┤  ├─ provider plugins（llm/web/fs...）│
└──────────┬─────────────┘       │  ├─ event subscribers（topic 订阅） │
           │                     │  └─ workflow step plugins（uses）    │
           ▼                     └──────────────┬──────────────────────┘
     PluginLoader ─── 校验清单（名称/版本/权限/依赖） ─── 初始化 ─── 注册
           │                                                │
           └────── 失败/禁用 ──> 记录状态（error/disabled），不阻塞启动
           └────── Close() ───> 逆序释放所有注册（effect disposer）
```

- 插件只描述“**贡献**”（注册工具/能力 Provider/订阅/步骤），**不得直接持有 DB 连接或绕过 Capability**；
- 插件生命周期：`validate → init(ctx) → ready → (error/disabled) → close()`；
- 安全：插件声明 `permissions`（读文件/写文件/联网/发邮件/调用模型），由权限策略与审批约束；`.so` 动态加载暂不支持（Phase P2 评估，默认只支持内置注册表 + 声明式扩展）。

## 4.4 事件系统架构图

```text
                    ┌──────────────── EventDispatcher ────────────────┐
 Publish(domain/exec)│ 同步/异步分发 → 匹配订阅者 → (可选)Hook 链拦截   │
                    └───────┬───────────────────┬────────────────────┘
                            │                   │
              ┌─────────────▼────────┐  ┌───────▼──────────────┐
              │ 持久事件存储          │  │ 进程内订阅（通知）     │
              │ execution_events     │  │ EventBus: email/桌宠/  │
              │ domain_events        │  │ inbox/audit/telemetry │
              │ （append-only, seq） │  │ （不持久，失败隔离）    │
              └──────────┬───────────┘  └───────────────────────┘
                         │ 读取
        ┌────────────────┴────────────────┐
        ▼                                 ▼
  执行重放/deriveMessages            投影/查询（执行详情、收件箱、审计、统计）
```

| 事件域 | 典型事件 | 存储 | 消费者 |
|---|---|---|---|
| Business Events | `task.created/updated/completed`、`invoice.issued`（未来） | `domain_events` | 自动化规则、Workflow 触发器、收件箱、审计 |
| Execution Events | `execution.started/step.*/tool.call/tool.result/assistant.message/execution.finished` | `execution_events` | 会话重建、运行详情页、恢复/重试、桌宠活动 |
| System/Notification | `notify_user`、`email.send`、`job.finished`、`pet.attention` | 进程内 `EventBus` + 可选 `inbox_messages`/`notify_log` | 邮件、站内信、桌宠、日志 |

边界：**业务状态不得依赖 Agent Session**；Agent 过程只能读 `domain_events`/业务表，不得作为业务事实来源；Workflow 产出业务事实必须写 `domain_events`。

## 4.5 Capability 架构图

```text
                    ┌────────────── Capability Registry ──────────────┐
                    │ Register(def) / Resolve(name) / List(scope)     │
                    └───────┬──────────────┬──────────────┬───────────┘
                            │              │              │
                 ┌──────────▼───┐  ┌───────▼──────┐  ┌────▼──────────┐
                 │ Native       │  │ MCP Bridge   │  │ Skill/DSH/    │
                 │ Provider     │  │ (mcpclient)  │  │ Remote Adapter│
                 │ fs/shell/llm │  │ mcp_<srv>_*  │  │ (未来)         │
                 └──────┬───────┘  └───────┬──────┘  └────┬──────────┘
                        └──────────────────┴──────────────┘
                                           │
               ┌───────────────────────────┼───────────────────────────┐
               ▼                           ▼                           ▼
       AI 工具（tool_registry）      Workflow 步骤（tool/<cap>）      HTTP API（站内接口）
       Consumer 只依赖 Capability 接口，不关心 Provider 是内置/MCP/远程
```

统一接口草图见 Part 6.4。首批 Capability：`fs`（读/写/列举/搜索）、`llm`（chat/stream）、`web`（search/fetch）、`mcp`（外部工具命名空间）、`store`（workspace/artifact）、`runtime`（提交执行）、`notify`（站内/邮件）。后续扩展：`skill`（提示包/能力手册）、`dsh`（通过 Adapter 调 DSH Session）、`browser/office` 等。

## 4.6 Agent 执行流程图

```text
POST /api/ai/chat 或 job/场景触发
        │ create execution(execution_events: execution.started)
        ▼
AgentRuntime.Run(req, sink)
   ├─ ContextAssembler：system prompt + 长期记忆(memoryPreamble) + 工作记忆/桌宠上下文 + profile
   ├─ loop (maxRounds / timeout / cancel)
   │    ├─ LLM.stream(messages, tools)   [capability llm]
   │    ├─ assistant.message 落 execution_events（含 usage）
   │    ├─ 若有 tool_calls:
   │    │    ├─ tool.call 落事件
   │    │    ├─ ToolPipeline:
   │    │    │    pre-execute(Hook) → guards(authorizeTool: Profile/AllowedTools/NeedApproval)
   │    │    │    → approval(一次性, 绑定发起用户/执行) → execute(capability/tool)
   │    │    │    → post-execute(结果归一化/截断/脱敏) → tool.result 落事件
   │    │    └─ 进入下一轮（或终止）
   │    └─ 无 tool_calls → 结束
   ├─ 用户回复/审批/取消可经 Runtime 注入（暂停/恢复：execution 状态 + 事件日志）
   └─ execution.finished（ok/failed/cancelled/interrupted）
        │
        ▼ 可选副作用：记忆抽取 / 桌宠反应 / 收件箱投影（都通过事件/订阅，不写回执行本身）
```

与现状对应：`aiChatAgentWith` 即为内置 `AgentRuntime` 雏形；P1 把循环搬到 `internal/agent`，现有 `server` 调用改为适配器，SSE/审批/断连恢复语义不变。

## 4.7 Workflow 执行流程图

```text
定义阶段（版本化）                      运行阶段（复用 internal/pipeline）
workflow_definitions ──┐               POST /api/workflows/{id}/run | job/trigger
   └─ workflow_versions ├─ publish ──>  Execution(runtime) ──> workflow_id + version + inputs
      (draft→validated                  │
       →published→archived)             ├─ 展开 Definition（纯数据：steps/needs/when/if/retry/with）
                                        ├─ 校验（Validate + 权限预检 + capability 解析）
                                        ├─ DAG 分层并行，每步:
                                        │    workflow.step.started → Capability/Agent/API
                                        │    → workflow.step.finished/failed/skipped（事件落 execution_events）
                                        ├─ 恢复：重启后对 running 执行按事件尾标 interrupted，可从安全步重跑
                                        └─ 成功/失败 → 更新 execution 状态 + 产出 artifacts + 通知/业务事件
```

版本/幂等/恢复：`execution` 持有 `workflow_version_id` 与 `idempotency_key`；步骤结果按 `(execution_id, step_id, attempt)` 记录；重试只重跑未完成/失败步骤；定义不可变（发布后只能新版本）。

## 4.8 Workspace 与 Runtime 数据关系图

```text
 organizations 1─* users 1─* workspaces 1─* artifacts 1─* file_versions
                                     │            │
                                     │            ├─ 关联 execution / step（产出）
                                     │            └─ 关联 task（业务任务）
                                     │
                                     └─* sessions/executions（workflow/agent 运行）
                                                │
                                                └─* execution_events（append-only）
                                                └─* business events? （业务事实写 domain_events）
 磁盘：staticDir/<org>/<user>/...  ← artifacts.storage_path 指向（不改用户目录可读性）
```

原则：文件是用户可见载体；DB 只保存元数据/版本/关联；删除 Workspace 不删文件；删除文件不删除执行历史（标记 artifact 失效）。

---

# 第五部分：数据模型

只列核心表；**不是所有表都第一阶段落地**，阶段说明见末列。

| 表 | 关键字段 | 关系/说明 | 阶段 |
|---|---|---|---|
| `plugins` | id, name, version, source, config_json, permissions_json, status(enabled/disabled/error), installed_at | 运行期外部插件注册记录；内置模块不写此表 | P2 |
| `capabilities` | id, name, kind(native/mcp/skill/remote), provider_id, config_json, enabled, scope(org/user/global) | 能力登记；Provider 实现可内置/插件/MCP | P1 |
| `providers` | id, capability, name, impl, config_json, health | 能力实现实例（如某个 LLM 网关/某个 fs provider） | P1 |
| `workspaces` | id, org_id, user_id, name, root_path, profile_id, template, created_at | 对应 org/user 下项目目录；只存元数据 | P0/P1 |
| `artifacts` | id, workspace_id, path, kind(file/dir/output), size, sha256, version, execution_id, step_id, task_id, created_at | 文件↔执行/任务关联；文件本体仍在磁盘 | P1 |
| `business_entities`（通用） / 或领域表 | id, org_id, workspace_id, type, data_json, lifecycle_state, created_at, updated_at | P2+ 轻量 Entity Engine（先不急，现有 tasks 保持） | P2+ |
| `workflow_definitions` | id, org_id, user_id, name, description, current_version_id, status(draft/published/archived), created_at | 逻辑定义；含来源（手动/AI Builder/固化草案） | P2 |
| `workflow_versions` | id, definition_id, version, definition_json, checksum, created_by, created_at, published_at, status(validated/published/superseded) | 不可变版本；回滚=切 current_version 或新版本 | P2 |
| `workflow_executions`（或并入 `executions`） | id, org_id, user_id, workflow_version_id, trigger_type, status, idempotency_key, input_json, output_json, started_at, finished_at, error | 运行实例；与 Agent 执行统一 `executions` 表（加 `kind`） | P1/P2 |
| `execution_events` | execution_id, seq, ts, kind, actor, payload_json, ignorable | append-only，`(execution_id,seq)` 唯一；派生会话消息/运行详情 | P0 |
| `agent_sessions`（复用/扩展现有 `ai_sessions`） | id, org_id, user_id, workspace_id, execution_id?, title, model, format_version, meta_json | 会话元数据；消息主体由 `execution_events` 重建，UI 快照表降级为缓存/兼容 | P0/P1 |
| `domain_events` | id, org_id, workspace_id, type, subject_type, subject_id, payload_json, occurred_at, actor, causation_id | 持久业务事实（append-only）；供自动化/工作流触发/审计/统计 | P0/P1 |
| `workspace_sessions`（可选） | workspace_id, execution_id, hidden, created_at | Workspace 关联会话/执行的投影（参照 DSH workspace 分组，不删历史） | P2 |
| `user_profiles` / `workspace_profiles` | id, org_id, user_id, name, definition_json, is_builtin | Workspace Profile（模型/工具/MCP/Skills/权限/工作流模板） | P2 |
| `settings` / `secrets`（现有 `app_secrets`） | 复用现有 | 不新增重复表 | — |

**关系说明**：`workspaces` 1→* `artifacts`；`artifacts` *→1 `executions`/`step`（产出）；`executions` 1→* `execution_events`；`executions` *→1 `workflow_versions`（workflow 类）或 `agent_sessions`；业务动作产生 `domain_events`，不写入 `execution_events`；`ai_sessions` 现有表保留为 UI 兼容层，逐步以执行事件重建会话。

**第一阶段不建的表**：`business_entities`、`plugins`、`user_profiles`、`workspace_sessions` 可延后；`providers/capabilities` 在 P1 评估后建（若首批全内置，可先用代码注册表+配置，不必落表）。

---

# 第六部分：Go 代码设计（关键接口草图）

> 目标：接口精简、贴合 Go 习惯、避免过度抽象；所有示例为设计草案，不要求一次实现完整。

## 6.1 Core：App 与服务注册（`internal/core`）

```go
type App struct {
    mu      sync.RWMutex
    services map[string]any
    modules  []Module
    closers  []func(context.Context) error
    cfg      *config.Config
}

type Module interface {
    Name() string
    Init(ctx context.Context, app *App) error // 注册服务/订阅事件/启动后台
}

func (a *App) Provide(name string, svc any)            // 服务注册（key 约定如 "db"、"llm"）
func (a *App) Get(name string) (any, bool)
func (a *App) MustGet(name string) any                 // 缺失直接 panic/启动失败（fail loud）
func (a *App) OnClose(fn func(context.Context) error)  // 逆序关闭（插件/订阅清理）
func (a *App) Start(ctx context.Context) error         // 按依赖顺序 Init 所有模块
```

等价 DSH 的 `ctx.<key>` + `inject` + `effect`：Go 用显式注册表与模块依赖声明（`Requires() []string` 可选），不引入反射容器。

## 6.2 Service Registry 泛型访问（`internal/core/registry.go`）

```go
// 以 key 服务注册；业务通过接口类型取值，模块之间不互相 import 具体实现
type Registry interface {
    Provide(name string, svc any)
    Get(name string) (any, bool)
    OnClose(fn func(context.Context) error)
}

func GetAs[T any](r Registry, name string) (T, bool) {
    var zero T
    v, ok := r.Get(name)
    if !ok { return zero, false }
    t, ok := v.(T)
    return t, ok
}
```

## 6.3 Event Bus（`internal/events`，区分持久事件与通知）

```go
type Event struct {
    ID          int64
    Type        string         // domain: task.completed / exec: tool.result / notify: ...
    Domain      string         // "business" | "execution" | "system"
    OrgID       int64
    ExecutionID string         // execution 域必填
    Seq         int64          // execution 域必填，单调递增
    Payload     json.RawMessage
    OccurredAt  time.Time
}

type Store interface {
    Append(ctx context.Context, evt Event) (int64, error)
    ListExecutions(ctx context.Context, executionID string, afterSeq int64, limit int) ([]Event, error)
}

type Bus struct { /* subscribers map[string][]Handler; hook chains */ }

func (b *Bus) Subscribe(topic string, h func(context.Context, Event)) func() // 返回 disposer（可逆注册）
func (b *Bus) Publish(ctx context.Context, evt Event)                         // 异步通知，失败隔离
func (b *Bus) Hook(phase string, fn func(context.Context, *Event) error) func() // 同步拦截/改写链（对应 waterfall）
```

## 6.4 Capability Seam（`internal/capability`）

```go
// Service Definition：Consumer 只依赖该接口
type Capability interface {
    Name() string           // 如 "fs"、"llm"、"web"
    Kind() string           // file / model / search / tool ...
    Describe() CapabilityInfo
}

type Provider interface {
    Capability() string
    Open(ctx context.Context, cfg map[string]any) (Capability, error)
    Close(ctx context.Context) error
}

type Registry struct {
    mu        sync.RWMutex
    providers map[string]Provider
    instances map[string]Capability
}

func (r *Registry) Register(p Provider) error
func (r *Registry) Resolve(ctx context.Context, name string) (Capability, error)

// 示例 seam：FS
type FS interface {
    Capability
    List(ctx context.Context, root, rel string) ([]FileInfo, error)
    Read(ctx context.Context, root, rel string) ([]byte, error)
    Write(ctx context.Context, root, rel string, data []byte) error
    Search(ctx context.Context, root, query string, limit int) ([]Match, error)
}

// 示例 seam：LLM
type LLM interface {
    Capability
    Chat(ctx context.Context, req ChatRequest, sink func(Delta) error) (ChatResponse, error)
}

// 示例 seam：外部工具/技能作为 capability 的 tool provider
type ToolProvider interface {
    Tools(ctx context.Context) ([]aiTool, error)
    Call(ctx context.Context, name string, args map[string]any) (any, error)
}
```

Workflow 步骤 `tool/<name>` 与模型工具都解析到 `capability.Registry`/ToolProvider，不直接依赖 HTTP/MCP/内置实现。

## 6.5 Agent Adapter 与 Runtime（`internal/agent`、`internal/runtime`）

```go
// Runtime 统一执行抽象：Workflow 与 Agent 都落在 executions/execution_events
type Runtime interface {
    Submit(ctx context.Context, req ExecutionRequest) (executionID string, err error)
    Cancel(ctx context.Context, executionID string) error
    Snapshot(ctx context.Context, executionID string) (ExecutionSnapshot, error)
    Events(ctx context.Context, executionID string, afterSeq int64) ([]Event, error)
}

// Agent 适配器：内置循环是默认实现；未来可接其他 Agent Runtime（含 DSH Adapter）
type AgentAdapter interface {
    Name() string
    Run(ctx context.Context, req AgentRequest, sink EventSink) (AgentResult, error)
}

type AgentRequest struct {
    WorkspaceID string
    ProfileID   string
    Prompt      string
    Messages    []Message   // 由 execution_events 重建
    Tools       ToolScope   // Profile/AllowedTools/grant
    MaxRounds   int
    Timeout     time.Duration
}

type EventSink func(evt Event) // 落 execution_events + 广播实时事件（SSE/前端）
```

内置循环即现有 `aiChatAgentWith` 的迁移：上下文组装 → LLM capability → 工具管线 → 事件落库。

## 6.6 Workflow Runtime 与 Execution Store

```go
type WorkflowRuntime interface {
    Validate(ctx context.Context, def pipeline.Definition, profileID string) error
    Simulate(ctx context.Context, def pipeline.Definition, input map[string]any) (SimulationResult, error)
    Run(ctx context.Context, versionID string, input map[string]any, idemKey string) (executionID string, err error)
    Resume(ctx context.Context, executionID string) error
    Rollback(ctx context.Context, definitionID string, toVersion int) error
}

type ExecutionStore interface {
    Create(ctx context.Context, exec Execution) error
    UpdateStatus(ctx context.Context, id string, status string, errMsg string) error
    AppendEvent(ctx context.Context, evt Event) error           // 同一事务维护 seq
    ListEvents(ctx context.Context, id string, afterSeq int64, limit int) ([]Event, error)
    FindByIdempotencyKey(ctx context.Context, key string) (*Execution, error)
}
```

## 6.7 Plugin Interface（P2）

```go
type PluginManifest struct {
    Name        string   `yaml:"name"`
    Version     string   `yaml:"version"`
    Requires    []string `yaml:"requires"`    // 依赖的 core 版本/服务
    Permissions []string `yaml:"permissions"` // fs.read / fs.write / net / llm / mail
}

type Plugin interface {
    Manifest() PluginManifest
    Init(ctx context.Context, app *core.App, reg *capability.Registry) error // 只能通过接口注册贡献
    Close(ctx context.Context) error
}
```

`App.OnClose` 逆序调用 `Plugin.Close`；插件注册的订阅/工具/Provider 全部经 `effect` 式 disposer 回收。首个版本仅支持编译期注册表 + 配置启用/禁用（无动态加载 `.so`/脚本）。

---

# 第七部分：架构演进 Roadmap

> 原则：每个阶段可独立验收、可回滚；不改变现有外部行为与数据的前提下先加底座；每阶段实施前需独立设计与评审。

## P0：基础架构（Core + 事件/执行日志底座 + Workspace 元数据）

- **目标**：建立 `internal/core`（App/Registry/Module/Config 强校验）、`internal/events`（EventBus + execution_events 存储 + deriveMessages 纯函数）、`workspaces/artifacts` 元数据表；现有 `Server` 逐步注册到 Core，行为不变。
- **涉及模块**：新增 `internal/core`、`internal/events`、`internal/workspace`；`cmd/workbench/main.go`、`internal/server/server.go`、`internal/db/migrations`、`internal/server/ai*.go`（影子写 execution_events）。
- **依赖**：无。
- **改造范围**：`Server` 构造改为从 App 取服务（保留兼容包装）；AI 对话与定时任务/编排在既有路径上**双写** `execution_events`（影子模式，读取仍用旧表）；先建 `executions` + `execution_events` + `workspaces` + `artifacts` 四表；`execution_events` 以 `seq` 单调，写入与状态更新同事务。
- **风险**：双写增加写放大（SQLite 单写连接）；需确保旧路径故障不影响新写入（异步批量/失败降级）；此阶段不要改 `ai_sessions` 读取。
- **验收标准**：
  1. `go test` 全量通过；现有 API/SSE/审批/桌宠行为零回归；
  2. 每次 AI 对话/编排/定时任务产生完整 `execution_events`（含 tool.call/result/assistant.message），并有单测验证 `deriveMessages(events)` 与旧输出一致；
  3. `workspaces/artifacts` 可按 id 关联文件与执行记录，删除 workspace 不删磁盘文件；
  4. `App` 支持模块注册、健康检查与逆序关闭；进程退出无泄漏 goroutine。

## P1：统一能力接入与执行 Runtime

- **目标**：`internal/capability` 首批 seam（fs/llm/web/mcp/store/notify）+ Registry；`internal/runtime` 执行生命周期（队列/超时/取消/审批/恢复）；`internal/agent` 抽出 `AgentRuntime` 接口，现有 AI 对话/定时/桌宠/邮件建议迁到统一 Runtime；工具管线化（pre/guards/approval/execute/post）。
- **涉及模块**：新增 `internal/capability`、`internal/runtime`、`internal/agent`；改造 `internal/server/{tool_registry,aitools*,ai,aijob_agent,pipeline,pet_reactor,mail_advice}.go`；`internal/mcpclient` 包装为 MCP Provider；`rag`/`fs` 包装为 capability。
- **依赖**：P0（Core + execution_events）。
- **改造范围**：工具执行不再直接调具体函数，统一经管线；`authorizeTool/NeedApproval/grant/AllowedTools` 语义不变；审批阶段从 `aiapproval` 抽为 runtime 接口；`ai_sessions.messages` 可逐步由 execution_events 重建（先读双轨校验）；MCP 仅 stateless HTTP 能力入 Registry。
- **风险**：重构工具调用链易破坏审批/权限边界（需沿用 12-0a/12-0b 不变量测试与基线夹具）；外部 Runtime 适配接口过度设计风险（先只做内置 loop 一个实现）。
- **验收标准**：
  1. 所有 AI 入口（chat/pet/job/pipeline llm/mail advice）只通过 `AgentRuntime`/capability 执行；无直接跨层调用；
  2. 工具管线单测覆盖：pre 拦截、guard 拒绝、审批放行/拒绝/超时、post 归一化、结果截断；
  3. 断连/重启后执行可从 `execution_events` 恢复终态（运行中标记 interrupted），重复任务按 `idempotency_key` 幂等；
  4. `go test -race` 关键并发（execution 状态、事件 seq、审批）通过；前端行为回归通过。

## P2：插件生态与工作流（版本化 + 渐进式固化）

- **目标**：运行期插件（工具/Provider/订阅/步骤贡献，权限清单+逆序清理）；`workflow_definitions/versions` + draft/validate/simulate/publish/rollback；渐进式工作流固化闭环（记录→模式识别→草案→模拟→用户确认→发布→观察/回滚）；Workspace Profile（personal/developer/business + 自定义）。
- **涉及模块**：新增 `internal/plugin`、`internal/workflow`（复用 `internal/pipeline`）、`internal/profile`、`internal/pattern`（模式识别）；表：`plugins`、`workflow_definitions`、`workflow_versions`、`domain_events`、`workspace_profiles`、`workspace_sessions`；业务对象轻量引擎 `business`（可选）。
- **依赖**：P1。
- **改造范围**：`internal/pipeline` 保持纯执行引擎；Definition 从“内联 job”迁出为版本化资产（`jobs.target_json` 兼容读取）；工具步骤解析到 Capability Registry；固化识别用 `domain_events` + `execution_events` 相似度（工具序列、步骤类型、输入特征）+ 用户显式“另存为工作流”；AI Builder 只产出声明式 Definition（禁止生成任意代码）；用户确认/测试前为 draft，发布走版本与回滚。
- **风险**：模式识别误报/隐私（只用 org/user 自己的执行记录，脱敏样本）；自动生成 Definition 可能不可执行（必须校验+模拟）；版本迁移影响历史 job（只读兼容旧内联定义）；插件权限过宽（必须先落权限模型）。
- **验收标准**：
  1. Definition 草案→校验→模拟→发布→回滚全链路可用，发布后不可变，版本可追溯；
  2. 插件启停不影响既有内置能力，失败插件不阻塞启动并可卸载；
  3. 至少一个真实场景（如“每周汇总任务→邮件”）可由相似执行记录生成可模拟草案并经用户确认发布；
  4. Workspace Profile 可切换模型/工具/MCP/权限组合，切换后新执行生效且审计可查。

## P3：自然语言业务构建与持续进化

- **目标**：AI Builder 将自然语言转为声明式业务定义（Entity 字段/规则/Workflow/界面描述），经校验/模拟/确认后生成业务对象与工作流；执行数据持续反馈优化；多 Agent Runtime/外部生态接入（DSH Adapter、SDK/Webhook/CLI 入口）。
- **涉及模块**：`internal/business`（Entity/Rule/Lifecycle）、`internal/builder`、`internal/agent` 外部 Adapter（DSH/SDK）、`api` 入口扩展。
- **依赖**：P2。
- **改造范围**：在版本化 Workflow 之上增加声明式业务对象与规则（不直接生成任意 Go 代码）；AI 生成物全部是带校验的 JSON/YAML 资产；外部 Agent Runtime 通过 `AgentAdapter` 接入，不允许绕过 Runtime 权限/审计直接写业务状态；评测/指标记录进 `execution_events` 与业务事件。
- **风险**：范围过大、需求不确定；需要限制“AI Builder 生成内容”的爆炸半径（沙箱/审批/版本/回滚）；多 Runtime 兼容成本。
- **验收标准**：
  1. 自然语言生成一个可运行的业务对象+工作流草案（声明式、可校验、可模拟），不包含任意代码执行；
  2. 外部 Agent Runtime 通过 Adapter 注册并被 Runtime 统一管控（权限/审批/审计/事件一致）；
  3. 业务运行指标与工作流版本可被持续观测，可回滚到上一版本。

---

# 第八部分：最终架构决策

1. **Workbench 最值得借鉴 DSH 的五个设计**
   1) **可逆的服务注册与模块生命周期**（`ctx.effect`/disposer → Go 的 App 服务注册 + 逆序关闭）；
   2) **事件分域**：持久业务事实、持久执行事实、进程内通知分离；模型可见必须可重建；
   3) **工具执行管线**：pre/guards/approval/execute/post/result 阶段化，权限与审批不写进工具体；
   4) **Capability Seam**：接口 + Provider + Consumer，工具/Workflow 只依赖接口，换 Provider 即换能力；
   5) **执行事件日志作为事实来源**：append-only、可重放/恢复/分叉/迁移，而非 UI 快照。

2. **哪些 DSH 机制不应该照搬**
   - all-plugin 化到 60+ 包组与 Cordis 运行时；pnpm 安装式 bundle/插件市场与 HMR；Electron/Desktop 宿主假设；5 种事件分发模式全量；一次性迁移到 DSH 的 `vN` 生成式 Session 格式；`as unknown`/严格文档生物链等其仓库特有门禁。

3. **Workbench 哪些核心能力必须自己掌握**
   - Workspace/Artifact 与文件系统映射；Business 对象/规则/生命周期；Workflow Definition/Version/执行/回滚；Runtime 权限/审批/恢复/幂等/审计；AI Builder 的声明式生成与校验；执行历史/事件存储与 Profile 组合；**不能把业务状态和权限交给外部 Agent Runtime**。

4. **是否应该直接集成 DSH，还是通过 Adapter 接入？**
   - **通过 Adapter 接入**。Workbench 运行在 Go + SQLite 单二进制里，直接集成 DSH 会引入 Node runtime/进程边界/两套插件体系与权限模型；把 DSH（或其它 Agent Runtime）作为 `AgentAdapter` 的一种能力 Provider，由 Runtime 统一处理权限、审批、事件与审计。

5. **如何避免 Workbench 变成一个简单的 Agent Harness？**
   - Agent 只是执行入口之一：平台核心价值在 Workspace（成果沉淀）、Business（状态与规则）、Workflow（版本/恢复/幂等）、Execution History（可审计可重放）、AI Builder（把自然语言转为声明式资产）；Agent 不拥有业务状态，所有写操作走 Capability + Runtime 权限审批，业务事实写 `domain_events` 而非 Session 日志。

6. **如何让 Workspace、Business、Workflow、Runtime 形成统一体系？**
   - 以 `workspace_id` / `execution_id` / `artifact_id` / `workflow_version_id` 作为统一关联键：Workspace 承载文件与 Artifact；Workflow 定义“做什么”；Runtime 记录“怎么执行”并产生执行事件与 Artifact；Business 对象通过 `domain_events` 与执行/产物关联；Profile 负责把模型/工具/权限/模板组合成可切换环境；所有层通过 Core 服务注册与 Capability 接口交互。

7. **未来如何让其他 Agent Runtime 接入 Workbench？**
   - 定义 `AgentAdapter` 接口（接收 `AgentRequest`：workspace/profile/messages/tools scope/maxRounds，输出 `EventSink` 事件流 + `AgentResult`）；Adapter 只负责协议转换与模型调用，权限/工具审批/事件落库/恢复由 Workbench Runtime 掌控；注册为 `capability`（name=`agent`）的 Provider 或 `AgentAdapter` 插件；外部 runtime 不得直接访问业务表或文件系统，只能通过 Tool/Capability 接口。

---

# 九、非目标与边界

- 不重写现有 `internal/server`、不改现有 API 契约与数据库表（仅新增表/迁移）；不引入微服务、消息队列、外部依赖（Redis/Kafka/Node）；
- 不在本阶段修改任何源码、配置、迁移、依赖或数据结构；
- 不把 `ai_sessions.messages` 立即废弃，双轨过渡直至 P1 验收；
- 工作流固化不是“把自然语言存成 Prompt”：必须产出经校验的声明式 Definition 并走测试/确认/版本流程；
- Business Engine 仅做用户定义对象的声明式承载，不追求通用低代码平台。

# 十、风险与待确认

| 风险/待确认 | 说明 | 建议 |
|---|---|---|
| P0 双写影响 SQLite 写入吞吐 | 单写连接 + AI 事件量较大 | `execution_events` 批量追加 + 异步队列 + 失败降级；压测后决定是否分表/归档 |
| 现有工具语义回归 | 工具管线改造触及 12-0a/12-0b 授权不变量 | 沿用 `tool_registry_test.go` 基线夹具，新增管线用例，先影子运行再切换 |
| 执行日志膨胀 | 长期运行会累积大量事件 | 保留策略（按 org/时间归档/压缩 payload），默认保留完整用于恢复/审计 |
| 模式识别准确率/隐私 | 固化草案依赖相似执行样本 | 仅采集用户本人/本组织记录；草案只建议不自动发布；展示依据与脱敏样本 |
| 过度抽象 | 一次性做太多 seam/表 | 首批只做 6 个 seam 与 4 张表；其余随需求增加 |
| DSH 与 Workbench 差异误用 | DSH 无业务/Workspace/工作流模型 | 明确“业务引擎与版本化 Workflow 自研，DSH 只提供运行时/插件/能力/日志思想” |

# 十一、待用户确认的问题

1. 是否认可 **“自建轻量 Go Core + 单二进制 + 通过 Adapter 兼容 DSH/其他 Runtime”** 的路线？
2. P0 范围是否就定为：Core + events/execution_events + workspaces/artifacts（影子写入，行为不变）？
3. 是否需要先做一份 P0 的详细设计（含迁移编号、接口签名、验收用例）再实施？
