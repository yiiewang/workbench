# 软件设计文档

> 面向：开发者、维护者 ｜ 代码基线：`v1.3.0-36-g2ac0c57` + 工作树（迁移 `000007`–`000013`）
> 使用者视角见 [`02-functional-guide.md`](02-functional-guide.md)；构建与发布见 [`04-build-and-release.md`](04-build-and-release.md)；配置与运维见 [`05-operations.md`](05-operations.md)；文档维护规范与基线说明见 [`README.md`](README.md)。

## 1. 关于本文档

| 项 | 说明 |
|---|---|
| 覆盖范围 | 系统架构、模块划分、关键流程、数据模型、接口设计、依赖关系、扩展性与设计取舍 |
| 不覆盖 | 构建/发布（[`04-build-and-release.md`](04-build-and-release.md)）、运行期配置与运维（[`05-operations.md`](05-operations.md)）、功能操作与 FAQ（[`02-functional-guide.md`](02-functional-guide.md)） |
| 阅读路径 | §2 架构 → §4 启动装配 → §6 数据模型 / §7 接口 → §5 流程 → §9 扩展点 |
| 引用约定 | 「文件路径 + 函数/类型/常量名」，不写行号 |

2026-08-21 的 RBAC / 迁移方案设计稿与旧邮件模板预览已从 `docs/` 移除（现行原型稿为 `frontend/prototype/notify-email.html`）；其中的 `CGO_ENABLED=0` + modernc、`org_features`、自愈式迁移等结论早已被取代，本文件只描述现行实现，历史决策见根 `CHANGELOG.md`。

## 2. 架构总览

### 2.1 分层与交付形态

```mermaid
flowchart LR
  subgraph FE["浏览器 · Vue3 SPA（PC DefaultLayout / 移动 /m/*）"]
    direction TB
    F1["lib/common.ts<br/>authHeaders / X-Org-Id / apiCall / 401 拦截"]
    F2["composables/useAIChat.ts<br/>SSE / 审批 / runId 轮询恢复"]
  end

  subgraph BE["单 Go 二进制（cmd/workbench · iris v12）"]
    direction TB
    MW["全局中间件<br/>压缩 → 访问日志 → 安全头 / CORS"]
    AU["路由级鉴权<br/>AuthMiddleware（Bearer + X-Org-Id）<br/>→ RequireUserManager"]
    SRV["internal/server<br/>handler / 沙箱 / 分享 / AI 代理与工具<br/>后台 run / 编排执行器装配"]
    MW --> AU --> SRV
  end

  subgraph PKG["internal/* 包"]
    direction TB
    DB["db<br/>SQLite 连接 / 迁移 / RBAC"]
    RAG["rag<br/>索引 + 检索"]
    SCH["schedule<br/>cron + EventBus"]
    MCP["mcpclient<br/>JSON-RPC"]
    PIPE["pipeline<br/>声明式编排"]
    MAIL["notify<br/>邮件订阅者"]
  end

  SQL[("SQLite 单文件<br/>业务表 · ai_runs · pipeline_runs<br/>inbox / audit · schedule_triggers<br/>vec0 + FTS5")]
  EMB["embed.go<br/>//go:embed frontend/dist"]

  F1 -->|"同源 /api/*"| MW
  F2 --> MW
  SRV --> DB
  SRV --> RAG
  SRV --> SCH
  SRV --> MCP
  SRV --> PIPE
  SRV --> EMB
  SCH -. "发布事件" .-> MAIL
  DB --> SQL
  RAG --> SQL
  SCH --> SQL
```

**两条存储通道刻意解耦**：UI 资源来自编译期 embed 的 `frontend/dist`（运行时只读），用户文件来自 `server.static_dir` 磁盘目录（按 `orgName/userName` 分根），不共用路径空间。

### 2.2 请求生命周期

`Server.App()` 注册 3 个全局中间件，顺序固定：

| # | 中间件 | 职责 | 跳过路径 |
|---|---|---|---|
| 1 | `compressionMiddleware` | `ctx.CompressWriter(true)`，按 `Accept-Encoding` 协商 gzip/deflate/br | `/api/media`、`/api/ai/chat` |
| 2 | `loggingMiddleware` | `ctx.Record()` + 写 `preview.log` | 同上 |
| 3 | `securityHeadersMiddleware` | `nosniff` / `SAMEORIGIN` / `no-referrer`；`/api/*` 加 `Access-Control-Allow-Origin: null` | `/api/*` 的 OPTIONS 直接 204 |

压缩与 `Record` 必须同时跳过 SSE（逐行透传被压缩缓冲破坏）与媒体（Range 与压缩语义冲突）。鉴权不是全局中间件：`AuthMiddleware` 逐条挂在 `api` 分组路由上，`/api/admin` 再加 `RequireUserManager`。限流同样是 handler 内查 `rate_limits`（登录失败 5 次/分钟/IP、分享密码 5 次/5 分钟，DB 故障 fail-open）。

### 2.3 关键设计原则

- **单二进制、零外部中间件**：HTTP、调度、事件分发、向量检索、编排执行全在进程内；外部服务都是可选增强，缺失时降级关闭。
- **服务端权威**：路径、权限、版本号、索引状态、cron 合法性、编排写授权一律服务端判定。
- **身份维度贯穿**：`org_id + user_id` 是存储隔离键，也是 vec0 的 `owner` 分区键；文件根用 `orgName/userName` 拼接，构成「整数 id 存储 / 名称路径」双轨。
- **可用性优先于完整性**：RAG 检索、FTS、embedding、judge、MCP 失败均静默降级；对话主链路不被检索与通知拖垮。
- **长任务与请求解耦**：后台 run 与编排运行都把状态逐步落库，客户端断开不影响执行结果，靠轮询/查询恢复。
- **写操作显式确认**：AI 写类工具、外部 MCP 工具、编排流程走 Human-in-the-loop 审批，审批绑定发起用户且一次性。

## 3. 模块划分

### 3.1 后端 `internal/`

| 包 | 职责 | 关键文件与符号 | 主要依赖 |
|---|---|---|---|
| `config` | YAML 结构、默认值、非零值合并、环境变量覆盖、`~/` 展开 | `config.go`：`Config`、`DefaultConfig`、`Load`、`mergeConfig`、`ApplyEnv`、`ResolvePath` | yaml.v3 |
| `db` | SQLite 连接/迁移、RBAC、任务、分享、会话、AI job、后台 run、编排运行/触发规则、RAG 表读写、密钥与限流 | `db.go`（`Open`/`TaskItem`）、`migrate.go`（`detectBaseVersion`）、`users.go`、`tasks.go`、`shares.go`、`ai_sessions.go`、`ai_runs.go`、`pipeline_runs.go`、`cron_triggers.go`、`time_reminders.go`、`rag.go`（`EnsureVecIndex`/`EnsureFTS`）、`secrets.go` | mattn/go-sqlite3、golang-migrate、sqlitevec |
| `server` | iris 路由与全部 handler、鉴权、沙箱、AI 代理/Agent/审批、后台 run、编排与通用触发的装配层 | `server.go`（`Server`/`New`/`App`/`safeJoin`）、`auth.go`、`ai.go`（`handleAIChat`/`aiRunWriter`/`handleAIRuns*`）、`aitools.go`、`aitools_mcp.go`、`aiapproval.go`、`pipeline.go`（`runPipeline`）、`pipeline_http.go`、`aijob_target.go`（`ResolveTarget`/`ValidateJobTarget`）、`aijob_exec.go`、`aijob_trigger.go`、`schedule_triggers.go`（`supportedTriggerTargets`/`validateTriggerTarget`）、`fsops.go`、`upload.go`、`media.go`、`share.go`、`admin.go`、`org.go`、`codes.go`、`response.go` | iris、db、rag、schedule、notify、mcpclient、pipeline、UIFS |
| `rag` | 文件索引与混合检索、LLM 相关性预判与摘要卡 | `service.go`（`Service`/`IndexFile`/`ReindexTree`/`Search`）、`chunk.go`、`embedding.go`、`judge.go`、`extract.go` | db、OpenAI 兼容 HTTP |
| `schedule` | 手写 cron 引擎、进程内事件总线、通用定时触发分发 | `scheduler.go`（`ParseCron`/`Scheduler`）、`bus.go`（`EventBus`）、`jobs.go`（`KnownTopics`）、`triggers.go`（`NewTriggersJob`/`TriggerHandler`/`runCronTriggers`/`ClaimCronTrigger`） | db、标准库；包内无业务对象类型 |
| `notify` | 订阅事件总线并发邮件；注入 `BodyFormatter` 做 AI 排版、`AdviceGenerator` 生成 AI 建议 | `email.go`（`SubscribeEmailNotifier`/`notifyUserBody`/`advise`）、`email_template.go`（`mdToHTML`/`safeHref`）、`email_letter.go`（`renderLetterEmailHTML`/`sanitizeAIHTML`/`htmlToPlainText`）、`email_helper.go`；排版器在 `server/email_format.go`，建议生成器在 `server/mail_advice.go` | net/smtp、schedule、db |
| `mcpclient` | MCP Streamable HTTP 最小客户端 | `client.go`（`initialize` → `notifications/initialized` → `tools/list` / `tools/call`） | net/http |
| `pipeline` | **声明式编排执行引擎**（DAG 分层 + 同层并行），不依赖 HTTP/iris/db | `pipeline.go`：`Definition` / `Step`（`Needs`/`When`/`Retry`）/ `StepResult` / `Layers()` / `RunContext.Interpolate` / `Runner.Run` / `Executor` | 仅标准库 |
| `sqlitevec` | 注册 sqlite-vec 静态扩展、向量序列化 | `vec.go`（`Auto`/`SerializeFloat32`）+ vendor C 源码 | cgo |

顶层还有 `embed.go`（`UIFS`）、`cmd/workbench/main.go`、`cmd/probedb`、`cmd/probeui`、`scripts/ragclean.go`（运维工具，不参与主服务启动）。

### 3.2 前端 `frontend/src/`

| 目录 | 职责 | 代表文件 |
|---|---|---|
| `api/` | 按域封装 HTTP 与 SSE | `ai.ts`（`chatStream`/`listAIRuns`/`getAIRun(id, offset)`）、`pipelines.ts`、`scheduleTriggers.ts`、`auth.ts`、`files.ts`、`share.ts`、`tasks.ts`、`aiJobs.ts`、`admin.ts` |
| `lib/` | 请求/渲染/工具层 | `common.ts`（`authHeaders`/`apiCall`/401 拦截）、`markdownRenderer.ts`、`ragNav.ts`、`modalEsc.ts`（`escStack`/`hasOpenModal`） |
| `stores/` | 跨组件状态与身份作用域清理 | `auth.ts`、`indexStore.ts`（`resetIdentityScopedState`）、`todoStore.ts` |
| `composables/` | 组件无关业务逻辑 | `useAIChat.ts`（`ChatSession`/`aiChatKey`/`PendingRun`/SSE/审批/会话/**`pollRun`/`resumePendingRuns`/`resumeOne`**）、`todoSync.ts`、`useTodoApp.ts` + `todo/*`、`useTreeStore.ts` |
| `components/` | 展示与交互，按域分目录 | `ai/`（`AiMessage.vue`/`PipelineTriggerCard.vue`）、`pipeline/PipelineGraph.vue`、`sidebar/PipelineSidebar.vue`、`editor/`、`markdown/`、`modal/`、`tab/`、`todo/` |
| `views/` + `views/mobile/` | PC 与移动两套独立视图 | `IndexView`、`TodoView`、`PipelineView`、`AdminView`、`AiJobsView`；`MobileLayout`、`MAI`、`MTodo`、`MShareView` 等 |
| `router/` / `layouts/` / `styles/` | 路由与设备分流 / PC 外壳 / 全局样式 | `router/index.ts`、`DefaultLayout.vue`、`style.css` |

**PC 与移动端共享业务层、只拆视图层**：`useAIChat`、`FileViewer`、`ModalShell`、`api/*` 两侧复用，断连恢复逻辑也由同一 composable 承担。

### 3.3 依赖关系

```mermaid
flowchart LR
  MAIN["cmd/workbench/main.go"] --> CFG["config"]
  MAIN --> DB["db"]
  DB --> VEC["sqlitevec"]
  DB --> MIG["migrations"]
  MAIN --> SRV["server"]
  SRV --> DB
  SRV --> CFG
  SRV --> RAG["rag"]
  SRV --> SCH["schedule"]
  SRV --> NTF["notify"]
  SRV --> MCPC["mcpclient"]
  SRV --> PL["pipeline"]
  SRV --> UIFS["workbench.UIFS（embed）"]
  NTF -. "订阅 EventBus" .-> SCH
  RAG -. "embedding 网关" .-> EXT["OpenAI 兼容 / embeddings"]
  NTF -. "SMTP 587" .-> SMTP["外部 SMTP"]
  MCPC -. "HTTP" .-> MCPX["外部 MCP 服务"]
  PL -. "Executor 由 server 注入" .-> SRV
```

| 类别 | 依赖 |
|---|---|
| Go 核心 | iris v12.2.11、mattn/go-sqlite3 v1.14.53、golang-migrate v4.19.0、yaml.v3、`golang.org/x/crypto`、`golang.org/x/net`、`google/uuid` |
| 前端核心 | Vue 3.5、vue-router、Element Plus、marked、DOMPurify、highlight.js、Vite 5、TypeScript |
| 外部（可选） | OpenAI 兼容 `/chat/completions`、兼容 `/embeddings`、SMTP 587 STARTTLS、stateless HTTP MCP |
| 构建期 | Go 1.25+、`CGO_ENABLED=1`、tag `sqlite_fts5`、Node 18+/pnpm、xgo+Docker（跨平台） |

## 4. 启动流程与装配

### 4.1 `cmd/workbench/main.go` → `run()`

| 步 | 动作 |
|---|---|
| 1 | 默认 JSON `slog`；解析 `-config`（默认 `config.yaml`） |
| 2 | `config.Load` → 按 `logging.level` 重建 logger → `config.ApplyEnv` |
| 3 | `ResolvePath` 展开 `staticDir`/`dbPath`/`logDir` 的 `~/`；`MkdirAll` |
| 4 | `db.Open`：注册 sqlite-vec → WAL + `busy_timeout=5000` + `foreign_keys=on` + `SetMaxOpenConns(1)` → 执行 26 个内嵌迁移 |
| 5 | `db.LoadOrCreateSecret("token", ...)` 取/生成 32 字节签名密钥 |
| 6 | 无用户且未配置 `ADMIN_SETUP_TOKEN` 时打印抢占窗口告警 |
| 7 | `server.New(...)`（见 4.2）→ `srv.App()` 注册路由与中间件 |
| 8 | `app.Run(iris.Addr(":"+port), iris.WithoutServerError(iris.ErrServerClosed))` 阻塞监听 |

`defer database.Close()` 是唯一确定的清理动作。

### 4.2 `server.New` 子系统装配

| 序 | 动作 | 失败语义 |
|---|---|---|
| 1 | 解析并创建 `static_dir` 绝对路径与 `{static_dir}/_admin` | 返回 error |
| 2 | `initMCPTools()` 拉取各 MCP 服务 `tools/list` 转静态 `aiTool` 表 | 配置缺 `name`/`url` fail fast；不可达仅告警跳过 |
| 3 | `schedule.NewEventBus()` → `notify.SubscribeEmailNotifier(...)` | `enabled=true` 且缺 `host`/`user` 返回 error |
| 4 | `schedule.enabled`：`time.LoadLocation` → `NewScheduler` → AddJob **四个** job（含 `cron_triggers_runner`）→ `Start` | 时区非法回退 UTC；cron 非法 fail fast |
| 5 | `embedding.Enabled()`：`EnsureVecIndex(dim)` → `EnsureFTS()` → `rag.NewService` | vec 建表失败 RAG 关闭；FTS 失败降级纯向量 |

`Server` 持有的跨请求状态：`aiApprovals`（审批 hub）、`scheduler`、`bus`、`rag`、`mcpTools`、`tokenSecret`。`New()` 提前创建 `iris.Application`，并把 `triggerJob` 以 `TriggerHandler` 注册进 `NewTriggersJob` 的 `target_type` 分发表，使 `schedule` 包只认通用规则行、不 import 任何业务对象类型。编排与任务触发工具**不进 `aiTools` 静态表**：`pipelineTool()`、`runJobTool()` 由 `allTools()` 在运行时合成（`allTools = aiTools + pipelineTool() + runJobTool() + mcpTools`），用于规避「`aiTools` → `execRunPipeline` → `execAITool` → `aiToolByName` → `aiTools`」的包级变量初始化环。MCP 工具在 `initMCPTools()` 里按 `mcpToolNeedsApproval` 决定审批：服务配置 `read_only: true` 或 `tools/list` 自带 `readOnlyHint=true` 时免审批（只读检索类），其余外部工具一律逐次确认；需审批的 MCP 工具与内置写类工具同样参与「本会话内允许」放行。

### 4.3 生命周期约束

- 仓库源码无 `signal.Notify` / 自定义 `Shutdown`；`Scheduler.Stop()` 存在但无调用点，job 均为短扫描。不要把「SIGTERM 优雅关闭」当作既有能力。
- `EventBus.Publish` 为每个 handler 起独立 goroutine，事件 ctx 不能绑定发布方请求生命周期：AI 定时任务与 `notify_user` 工具都刻意用 `context.Background()` 发布（`send` 自带 30s 独立超时）。
- **后台 run 的状态不跨进程重启恢复**：循环绑定当前进程，重启后 `ai_runs` 中残留的 `running` 记录不会续跑（前端靠 30 分钟过期保护与列表兜底处理）。
- 升级 `mattn/go-sqlite3` 后必须 `make sync-vec-headers` 保持 vendor 头文件与实际链接版本一致。

## 5. 关键流程

### 5.1 认证与组织上下文

```mermaid
flowchart TD
  subgraph LOGIN["登录：POST /api/login"]
    direction TB
    L1["{email, password}"] --> L2["登录失败限流（rate_limits）"]
    L2 --> L3["FindUserByName / FindUserByGlobalName"]
    L3 --> L4["VerifyPassword<br/>bcrypt；失败时兼容旧 SHA-256 无盐 hex"]
    L4 --> L5["ResolveUserOrgIdentity"]
    L5 --> L6["GenerateToken<br/>payload = userID:expiryUnix<br/>HMAC-SHA256 签名 → base64.URLEncoding"]
    L6 --> L7["{token, user}"]
  end

  subgraph AUTH["每个受保护请求"]
    direction TB
    A1["Bearer 解码"] --> A2["hmac.Equal 校验签名"]
    A2 --> A3["检查 expiry"]
    A3 --> A4["X-Org-Id（缺省 0）"]
    A4 --> A5["ResolveUserOrgIdentity<br/>校验 status = active"]
    A5 --> A6["写入 ctx：userID / orgID / userName / orgName<br/>orgRole / isPlatformAdmin / role"]
  end
```

`externalRole`：平台超管 → `admin`，组织 `owner`/`admin` → `org_admin`，其余 → `user`。token **不固化 orgID**（组织切换无需重新签发），代价是每请求一次身份查询。首用户初始化见 `handleSetPassword`（`AdminSetupToken` 用 `subtle.ConstantTimeCompare` 校验）。

### 5.2 文件路径沙箱与写操作

```mermaid
flowchart TD
  R["userRoot(ctx)<br/>{staticDir}/{orgName}/{userName}/"] --> S["safeJoin<br/>Clean → Join → Rel 校验"]
  S -->|"含 .. 或越界"| X["拒绝访问"]
  S --> P["resolveUserPathSafe<br/>AllowSymlink=false：EvalSymlinks(fsPath)<br/>与 EvalSymlinks(root) 双重校验真实路径"]
  P --> E["resolveFsEntrySafe<br/>条目是软链接时只操作链接，不跟随目标"]
```

所有文件 handler、分享（`userRootByOwner` 反查 name）、AI 工具路径复用该链路。RAG 写钩子挂在操作之后：`HandleWrite`（异步，上传/AI `write_file`）、`HandleDelete`（同步，目录按前缀删）、`HandleRename`（重命名/移动）；`mkdir` 无钩子。删除钩子清 `file_chunk_vec` / `file_chunk_fts` / `file_chunks` / `file_index_state` 四表，细节见 [`05-operations.md`](05-operations.md#52-删除文件时会清理哪些-rag-数据)。

### 5.3 AI 对话：Agent 循环与后台 run

```mermaid
flowchart TD
  C0["POST /api/ai/chat（SSE）"] --> C1["校验 messages / body / qaId / sessionId"]
  C1 --> C2["创建后台 run<br/>15min 总超时 · CreateAIRun（running）"]
  C2 --> C3["aiRunWriter 包装<br/>断连后静默丢弃，先推 run_id"]
  C3 --> C4["RAG 前置检索（8s，静默降级）<br/>→ rag_hits"]
  C4 --> LOOP["round = 0 … 上限（默认 5）"]
  LOOP --> UP["上游 /chat/completions<br/>stream + include_usage"]
  UP --> FWD["逐行透传<br/>tool_calls 按 index 累积"]
  FWD --> DEC{"有 tool_calls 且未达上限？"}
  DEC -->|"是"| TOOL["tool_call / tool_result<br/>结果回灌 messages"]
  TOOL --> NEXT["round++"]
  NEXT --> LOOP
  DEC -->|"否"| FIN["补 data: [DONE]<br/>达上限轮不下发 tools"]
  FIN --> FLUSH["300ms 增量落库<br/>defer 写终态 done / failed"]
  FIN --> TRACE["每轮 trace 快照"]
  TRACE --> OUT["usage + trace 事件 → [DONE]"]
```

工具执行统一经 `aiToolRunCtx` 取 `runCtx`，断连后 DB/RAG 操作仍可继续。写类工具走 `runToolWithApproval`：`approval_request` → 三路 `select`（用户决定 / 5 分钟超时 / run 结束）→ `approval_resolved`；**审批等待只受 run 上下文约束，客户端断连不中止**——前端转轮询恢复后，审批事件随 `ai_runs.events` 回放重建卡片，仍可从任意同账号连接提交。审批 ID 复用上游 `tool_call.ID`，`aiApprovalHub` 校验绑定用户、一次性、作废语义，`POST /api/ai/approval` 对不存在/已处理/非本人统一 404。

**历史容错（截断的工具调用参数）**：前端重放的 assistant 消息可能带被 `max_tokens` 截断的 `tool_calls[].arguments`（半截 JSON）。上游会校验该字段是合法 JSON，原样重放整轮 400（`unexpected end of data: line 1 column N`）。入站 `sanitizeHistoryToolCalls` 把非法/空参数降级成 `{}`——对应工具结果已在历史里（执行时已报 `invalid arguments JSON`），调用与结果序列仍自洽，不必删消息；本轮模型输出的同类问题仍由 `sanitizeToolCalls` 在回灌时修（`aichat.go` SSE `tool_call` 事件保留原始参数，便于看到断在哪）。

会话级放行：`approval_request` 携带 `rememberable`（有会话 ID 即可），用户提交 `allowSession=true` 时 `resolve` 顺带把工具写进 `aiApprovalHub.allow`，键为 `aiApprovalScope(userID, req.sessionId)`；此后同会话同工具的调用跳过 `approval_request`，直接以 `approval_resolved{remembered:true}` 定格卡片后执行。放行表仅在内存（`aiApprovalHub.allow`，与待审批表共用一把互斥锁），条目 12 小时未使用即失效，条目数达 256 时顺带清理过期会话；`delete_job` 等需审批的写类工具同样可勾选放行。

### 5.4 前端断连恢复（1b）

```mermaid
flowchart TD
  ST["chatStream 收到 run_id<br/>useAIChat 把 PendingRun 写入 sessionStorage"] --> D1{"流怎么结束"}
  D1 -->|"收到 [DONE]"| OK["onDone → 常规收尾，清 runId"]
  D1 -->|"静默断流 / 45s 无任何分片（心跳缺失）"| POLL["保持 streaming → pollRun<br/>每 300ms GET /api/ai/runs/{id}?offset=正文游标&events=事件游标（上限 35min）<br/>splitRunResult 切 delta 续写；事件只取新增<br/>tool_call / approval_request / approval_resolved / trace / usage 按序回放"]
  D1 -->|"主动停止 / error.business"| STOP["原有收尾"]
  D1 -.->|"ReadableStream 原生异常（刷新 / 断网）"| KEEP["判为可恢复：保留 pending 记录"]

  RF["刷新 / 打开面板"] --> MR["maybeRestoreLastSession → resumePendingRuns"]
  MR --> R1["sessionStorage 的 PendingRun<br/>按 ChatSession 归属逐个 resumeOne<br/>含已完成遗留，30min 过期保护"]
  MR --> R2["会话列表带 runningRunId / pendingApprovals<br/>（ai_runs.db_session_id）→ loadSession 直接接管<br/>换设备、换标签页、本地记录丢失都靠这条"]
```

PC 面板与移动端共用 `useAIChat` 与 `AiMessage.vue`（经 `aiChatKey` provide/inject 各自实例），恢复逻辑只落在 composable 里；多个会话可同时生成并各自恢复。

**窄栏 markdown 排版**：`renderMarkdown`（`lib/markdownRenderer.ts`）在 marked 解析 + 消毒之后加一步 DOM 后处理 `wrapWideBlocks`（`lib/markdownBlocks.ts`）：给 `table` / `pre` 套 `.ai-md-scroll` 横向滚动容器，表格 `width:max-content; min-width:100%` 且不再 `display:block`（否则表头与内容退化成两张匿名表、列宽错位），滚动只发生在容器一层。挂载后 `enhanceMarkdownScroll` 绑定滚动并写 `data-overflow`（none/start/middle/end），驱动边缘渐隐与「左右滑动」提示、Shift+滚轮横向滚动；`AiMessage` 在 `v-html` 重建前 `captureScrollLeft`、重建后 `restoreScrollLeft`，并按 rAF 合并流式尾段的重排，宽表横向位置与图表细节在流式期间不被重置。图片 / mermaid 点击放大走 `escStack`，Esc 先关放大再收面板。

### 5.5 RAG：索引与混合检索

```mermaid
flowchart LR
  subgraph IDX["索引（写钩子 / reindex）"]
    direction TB
    A1["Indexable<br/>24 类扩展名 · ≤2MiB · 非隐藏"] --> A2["HTML 剥标签 → SHA-256 判重"]
    A2 --> A3["SplitChunks<br/>空行分段 · 800 字 + 100 字重叠 · 1-based start_line"]
    A3 --> A4["可选 digest 摘要卡<br/>chunk_index = -1"]
    A4 --> A5["Embedder<br/>批 16 · 降维 · L2 归一化"]
    A5 --> A6["ReplaceFileIndex 事务<br/>删 vec / fts / chunks → 写三表<br/>→ upsert file_index_state"]
    A6 --> A7["失败记 error 状态<br/>下次钩子 / 重建重试"]
  end

  subgraph SEA["检索（Search · 8s 预算）"]
    direction TB
    B1["query ≤ 2000 字"] --> B2["向量 KNN<br/>topK×4 · owner 分区 · max_distance 过滤"]
    B1 --> B3["FTS bm25<br/>topK×4 · trigram · query ≥ 3 字"]
    B2 --> B4["RRF score = Σ 1/(60+rank) → topK（对话 5）"]
    B3 --> B4
    B4 --> B5["可选 judge_model 批量预判<br/>失败保留原结果"]
    B5 --> B6["ContextPrompt 编号 1..n 注入<br/>+ rag_hits 事件"]
  end
```

**索引分级（过程数据不进检索）**：`internal/procdata` 定义载荷子树 `/workbench/{jobs,pipelines,sessions,skills}` 与 `/runs/_pipeline/`；`IndexFile` 在 `os.Stat` 之前就按 `procdata.IndexableRel(rel)` 判定——载荷里只有 `memory.md` 进索引，其余直接清掉历史索引返回；`ReindexTree.collect` 与 `query_activity(files)` 的 `recentFiles` 用同一个谓词跳过这些文件（仍照常递归目录，不隐藏、不加 `indexable:false` 开关）。系统元数据 `.agent/` 继续走「点开头即隐藏」的既有规则。成品要进检索就显式落 `.md` 并触发 `reindex_files`。

**过程数据保留**：`/workbench/pipelines/<runId>` 与 `/runs/_pipeline/<runId>` 是「跑一次产生一个」的目录，按数量 + 时间双阈值清理：每个用户每个根保留最近 `keep_runs`（默认 50）个，超过 `max_age_days`（默认 30 天）一律删；启动清一次 + 每天 04:40（`processDataRetentionCron`，与审计保留 04:30 错开）。只动这两类目录，`/workbench/{jobs,sessions,skills}` 不动；符号链接目录不跟随（`ReadDir` 的 DirEntry 不跟随链接，另有 `Lstat` 兜底）。

`EnsureVecIndex(dim)` 双信号判定（meta 一致 **且** vec 表存在），否则 DROP 重建并作废 `file_index_state`；`EnsureFTS` 表缺失时重建回填。**`ReindexTree` 在收集完文件后先按 owner 清孤儿索引**：`db.ListIndexedPaths` 取该用户全部已索引路径 → `orphanPaths` 用 `os.Stat` 判「文件已不存在」 → `DeleteFileIndex` 事务清四表，计数写入 `ReindexStats.Pruned` / 进度 `pruned` / 完成日志。刻意**不用「本次遍历文件差集」**：`collect` 遇 `os.ReadDir` 失败只记 warn 并跳过子树，差集会误删整棵仍存在文件的索引；清理失败只记 warn 不中断重建。详见 [`05-operations.md`](05-operations.md#5-rag-索引运维)。

### 5.6 Todo：revision 乐观锁

```mermaid
flowchart TD
  G1["GET /api/tasks<br/>{revision, tasks} 摘要<br/>无 content 全文；正文超过 24 rune 才给 contentPreview"]
  G2["GET /api/tasks/{id}<br/>{task 含 content 全文, revision}"]
  S1["前端 todoSync<br/>30s GET /api/tasks/revision 轮询 + 回前台对账"] --> S2{"revision 变了"}
  S2 -->|"是"| G1
  W1["写路径 PATCH / POST / DELETE /api/tasks/{id}<br/>携带 baseRevision"] --> W2{"与 users.revision 一致"}
  W2 -->|"否"| W3["409 + 40901 + 服务端任务副本"]
  W3 --> S3["差异字段对比卡<br/>POST / DELETE 直接重拉"]
  W2 -->|"是"| W4["单条写入 + revision + 1 → 返回新 revision"]
```

`db.UpdateTask` 是全字段覆盖写，故 `patchTask` 探测请求体中 `task.content` 是否存在：缺失回填服务端现值，显式空串才是主动清空。

### 5.7 分享访问

`/s/{token}` 是公开路由，后端校验分享存在后返回 embed 的 `index.html`；前端切 `dataSource.mode='share'`，数据走 `GET/POST /api/share/{token}`。`handleShareData` 统一校验时间窗、次数、bcrypt 密码哈希，按实际 `os.Stat` 返回目录列表或文件元信息（含 base64 内容）。`40304`/`40305` 触发前端密码弹窗循环，密码存 `sessionStorage`。

### 5.8 定时任务与事件投递

```mermaid
flowchart TD
  TICK["Scheduler<br/>整分钟 ticker · Vixie cron bitset 匹配"]
  TICK --> DUE["todo_due_scan<br/>cron = schedule.todo_due_cron（默认 */5 * * * *）"]
  TICK --> TIM["todo_time_reminder<br/>cron = * * * * *"]
  TICK --> TRG["cron_triggers_runner<br/>cron = * * * * *"]

  DUE --> DUE1["ScanDueTasks → MarkNotified（INSERT OR IGNORE）"] --> DUE2["task.due"]
  TIM --> TIM1["ScanTimeReminders → MarkNotified"] --> TIM2["task.reminder（start / due）"]
  TIM --> TIM3["ScanCustomReminders → MarkNotified"] --> TIM4["task.reminder（kind = custom）"]

  TRG --> TRG1["ListEnabledCronTriggers<br/>Matches && last_run_at ≠ 当前分钟"]
  TRG1 --> TRG2["ClaimCronTrigger（nowKey, leaseUntil）<br/>CAS 占租约"]
  TRG2 --> TRG3["handlers[target_type]<br/>15min 独立 runCtx"]
  TRG3 --> JOB["job → triggerJob<br/>读 jobs → ResolveTarget / Validate<br/>→ runPipeline → job_runs + 站内信 + 审计<br/>（仅 notify.email = true 时）user.notify"]
  TRG3 --> MARK["MarkCronTriggerRun（ok / error, nowKey）<br/>同时清租约"]

  DUE2 --> BUS["EventBus.Publish<br/>每 handler 独立 goroutine（panic recover）"]
  TIM2 --> BUS
  TIM4 --> BUS
  BUS --> MAIL["EmailNotifier.onUserNotify<br/>BodyFormatter（60s，AI 排版）→ sanitizeAIHTML<br/>失败 / 未配置 → mdToHTML"]
  MAIL --> SMTP["GetUserEmail（空跳过）→ SMTP STARTTLS<br/>multipart/alternative（text + html）"]
```

扫描口径与去重：

- 到期扫描：09:00 前不发；跳过 `reminders` 非空的任务（显式优先）；当天到期且有 `due_time` 的跳过（交给精确提醒）；逾期 > 7 天不再催；去重键 = 任务 ID + 日期。
- 精确提醒：只扫 `reminders` 为空的任务，去重键 = 任务 ID + HH:mm。
- 自定义提醒：基准依次取 `scheduled + scheduled_time` → `due + due_time` → 当天 09:00，去重键同「任务 + 分钟」。
- 触发租约：同分钟不重跑；跨分钟的长任务因租约未过期不会被重复触发；状态回写用独立 ctx。
- 邮件：`notify_user` / `send_email` 共用同一套信件式模板，`To` 非空用该地址，否则查本人邮箱。
- AI 建议（`notify.email.ai_advice`，缺省开）：三条投递路径（`task.due` / `task.reminder` / `user.notify`）在组装正文后各调一次 `EmailNotifier.advise`，由 `server.generateMailAdvice` 复用 `aiChatAgentWith` 的 Agent 循环产出 2–4 条 markdown（轮次 3、thinking 可关），渲染进模板的 `AdviceHTML` 区块并同步纯文本；硬超时 90s，失败只丢建议。notify 通过 `AdviceGenerator` 注入，不反向依赖 server 与 AI 配置。**信息边界**：`AdviceRequest` 不带 OrgID/UserID、Agent 的 RunContext 身份置零、工具白名单只放行 `mcp_*` 检索工具（`mailAdviceToolNames` 兜底过滤），因为邮件会抄送他人——建议只能来自邮件本身与公开检索，读到站内任务/记忆就等于泄露。

结果投递策略（`docs/08`）：任务执行结束默认只写 `inbox_messages`(source=`job_run`) + `audit_logs`（`job.run.start` / `job.run.finish`），不发布 `user.notify`；邮件必须显式——任务 `notify_json.email=true`，或 Definition 里含 `tool/send_email` 步骤（该步自行发布 `user.notify`）。`send_email` 收件人默认本人邮箱，其他地址需在 `allow_write` 列出 `email:<地址>`（`execPipelineTool` 把 allowWrite 放进工具上下文，`emailRecipientAllowed` 校验）。

**事件触发与预算**：`job_events` 每分钟一轮，扫 `jobs.context_json.subscribe`（`job.failed` 按 `job_runs.id` 游标、`task.overdue` 按日期游标，游标存 `job_state.meta.cursor`），命中后调同一个 `runAIJobOnce(trigger="event")`——与 cron 共用执行路径、审计与投递。`runAIJobOnce` 入口先过 `jobPolicySkip`：`manual` 直接放行；`cron`/`event` 需过 `job_state.status`（done/paused 跳过）、`policy.quiet`（支持跨天）与 `policy.quota.perDay`（按 `job_runs` 当天计数）。

**空跑**：执行成功但输出首行为 `SKIP` / `NOOP` / `无需打扰`（≤12 字）时，不写站内信、不发邮件，`job_runs` 与审计照记并标 `noop: true`。

`KnownTopics`：`task.due`、`task.reminder`、`user.notify`（仅 `user.notify` 允许 AI 发布）。全局公共任务（`user_id IS NULL`）的 job 规则用 `org_id=0 / user_id=0` 标记，`triggerJob` 内按 `ListUsersWithEmail` 展开为每用户独立执行与投递；规则行的 `last_run_at` 记录本次触发。`cron_triggers_runner` 不走事件总线：只按 `target_type` 调装配层 `TriggerHandler`，未注册类型或非法 cron 记 `error: ...` 状态并跳过，不影响其他规则。

**全平台审计**：`auditHTTPMiddleware` 在全局中间件链里（压缩/访问日志/安全头之后、路由之前），鉴权后记录所有 `POST/PUT/PATCH/DELETE`；GET 只记 `export` 类，审计自身的查询、站内信已读、`/api/ai/chat`、`/api/ai/approval` 不重复记。分类由路径首段映射，`detail` 只放路由模板/方法/状态/耗时/JSON 顶层字段名，IP 只存网段；AI 侧 `handleAIChat` 记 `ai.chat`、`aiRunState.flush` 终态记 `ai.run.finish`、`execAITool` 记 `tool.<name>`、`handleAIApproval` 记 `ai.approval`。保留 180 天：启动清理一次 + 每日 04:30（`schedule.NewAuditRetentionJob`）。

### 5.9 声明式编排与定时触发

三条执行入口共用 `runPipeline(ctx, org, user, runID, def)`（`server/pipeline.go`）：

```mermaid
flowchart TD
  E1["run_pipeline 工具<br/>一次界面确认"] --> CORE
  E2["POST /api/pipeline/run<br/>直调 Definition / 立即执行"] --> CORE
  E3["triggerJob<br/>读 jobs.target_json → ResolveTarget 归一化"] --> CORE

  CORE["runPipeline（ctx, org, user, runID, def）"] --> CR["db.CreatePipelineRun（status = running）"]
  CR --> VAL["Definition.Validate<br/>步骤非空 · ≤50 · id 唯一合法<br/>uses / when / retry 合法 · needs 存在且无环<br/>if 语法合法且只引用 needs 闭包内步骤"]
  VAL --> LAY["Definition.Layers 拓扑分层<br/>同层并行（maxParallelSteps = 4）"]
  LAY --> CTX["withToolContext 合成 iris.Context<br/>预置 userID / orgID 并反查 userName / orgName<br/>Request ctx 绑后台 run"]
  LAY --> ITP["RunContext.Interpolate<br/>每步启动前展开 run.* 与 steps 引用"]
  LAY --> WH["when 判定（状态补偿）<br/>on_success（默认）/ on_failure / always"]
  WH --> IFV["if 求值（数据条件）<br/>false → skipped · skippedBy=if + skipReason"]
  IFV --> EXE["Executor 按 uses 分派<br/>tool / api / llm（condition/eval 由 Runner 内置，不进 Executor）"]
  EXE --> T1["tool/name → execAITool<br/>复用内置 / MCP 工具"]
  EXE --> T2["api/path → 站内 /api/*<br/>自签短期 token + X-Org-Id"]
  EXE --> T3["llm → aiChatOnce 单轮<br/>有 with.tools 则 aiChatAgent<br/>最多 maxRounds 轮，默认 5"]
  EXE --> RT["execWithRetry<br/>retry ≤5 · 退避 200ms×次数 · 每步 5min 超时"]

  EXE --> ST["步骤状态<br/>pending → running（attempt / attempts / startedAt）<br/>→ ok / failed；if / when / 上游失败 → skipped<br/>（skippedBy + skipReason）"]
  ST --> LIVE["onStep → 内存态 pipelineLive + SSE 广播<br/>skip 事件（每步一次）· 日志经 SetLogHook 追加（单步 64KB 截断）"]
  LIVE --> ARCH["Runner 返回：日志并入步骤结果<br/>终态归档一次 pipeline_runs"]
  ARCH --> OUT["工具回步骤摘要 + 指定步骤产出<br/>默认最后一步 · returnStep 取中间 · 3KB 截断<br/>直调返回 runId"]
  LIVE --> SSE["GET /api/pipeline/runs/{id}/stream<br/>progress 整份快照 · skip 关路通知 · log 200ms 合批 · end 关闭"]
```

图中两处细节：`RunContext.Interpolate` 在每个步骤的 goroutine **启动之前**替换 `{{ run.* }}` 与 `{{ steps.<id>.<字段> }}`（`output` 取整份产出，其余取对象字段）；`withToolContext` 之所以要反查 `userName` / `orgName`，是因为真实请求由 auth 中间件写入这两个 name，而 `userRoot` 拼用户目录依赖它们（定时任务没有中间件，缺了会拼出空根目录）。前端 DAG 动效与运行控制台（呼吸环 / 流动连线 / 「第 N/M 次」/ `startedAt` 本地走秒 / 日志按到达顺序合并、可过滤可复制）都由同一个 SSE 订阅驱动。

**运行上下文字段（`run.*`）**：字典固化在 `internal/pipeline` 的 `RunContext`（`RunID` / `JobID` / `StartedAt` → `runVars()`，随 `Interpolate` 递归带下去），`runPipeline` 在启动 Runner 前写入这三项——所以一次运行内所有步骤拿到的是同一组值，定时任务重叠触发也各算各的。字段与格式：`run.date`（`2006-01-02`）、`run.time`（`15:04`）、`run.weekday`（`周一`…`周日`）、`run.id`（= `pipeline_runs.id`，即 `/runs/<id>` 那一段）、`run.jobId`（所属定时任务，非任务触发为 `0`）、`run.triggeredAt`（RFC3339），另保留兼容别名 `run.datetime`（`2006-01-02 15:04`）。可用位置是全部 `with` 字符串（含 `with.path`，可按 `/notes/<场景>/{{ run.date }}/` 做 per-run 命名空间）；`{{ params.* }}` 仍在任务解析期由 `expandJobParams` 展开，参数值里的 `run.*` 留给运行期，未收录字段原样保留。`run.*` 先于 `steps` 展开，避免把上游输出里的同名文本二次展开。

**步骤级 `if` 与 `skipped`**：`when` 保持纯状态补偿语义（on_success / on_failure / always），数据条件另开 `if` 字段，避免两种条件在同一字段上打架。`Validate` 三条：① `if` 只接受布尔字面量（true/false/1/0）或单个 `{{ steps.<id>.<字段> }}` 引用，其余语法直接拒绝；② 引用步骤必须在 `needs` 传递闭包内（`needClosure()`，禁止引用未来步骤 / 自身）；③ 闭包只含祖先，if 边只能指向更早的步骤，条件引用互指必然先违反 ②，因此「条件引用不成环」是 ② 的推论，不再单列环检测。`Layers()` 不变——执行层在层内先判 `when`、再对每步 `evalIf`（插值后只认 true/false/1/0），false 的步骤不进入 running，直接迁移 `skipped` 并写 `SkippedBy=if` / `SkipReason="<表达式> → <值>"`；求值失败（引用未产出、产出不是布尔）按步失败，不静默当成 false，避免「模板写错 = 静默跳过」。`when` 跳过写 `SkippedBy=when`，失败即停后的未执行步骤写 `SkippedBy=upstream`。SSE 侧：`progress` 快照本身已带 `skippedBy` / `skipReason`，另有一次性 `skip` 事件（按步骤去重，中途接入的订阅方从当前快照补齐），前端不必自己做差集。

**前端分支可视化**：`PipelineGraph.vue` 把 `condition/eval`、`condition/llm` 渲染成 SVG 菱形判定节点（`viewBox` 208×76，左右顶点与 `needs` 连线锚点重合，不改 Kahn 分层与节点尺寸），节点内写 `pass → true/false`（未跑给 `uses`，运行中/失败/跳过各有文案）；`if` 引用的上游若不在 `needs` 里直连，补一条虚线「门控边」，标签 `true` / `false` 落在目标节点前的间隙（运行时 `skippedBy=if` 的一侧写 `false`，`needs` 已直连则复用原边只加标签），`with` 里引用 `steps.<id>.pass` 的边标 `pass`；`skipped` 节点整体灰化 + 虚线边框，相连边灰化虚线；`tool/write_file` / `read_file` / `list_dir` 节点第二行显示路径（运行后取 `result.output.path`，未运行回退 `with.path` 模板，超长省略）。`PipelineRunView.vue` 的 Inspector 增「数据 if」「判定（`pass` + `reason`）」「跳过（`skippedBy` + `skipReason`）」「文件」四行，顶栏与总览加「跳过 N 步」，`doneSteps` 不再把 skipped 计入完成；选中节点由 `?node=<stepId>` 驱动并把对应节点滚进画布视口。两组件共用的只读解析（`parseIfRef` / `filePathOf` / `conditionVerdict` / `conditionText` / `refsStepPass`）在 `frontend/src/lib/pipelineView.ts`。

**`condition/eval` 判定器**：纯内置求值（`internal/pipeline/condition.go`），不经过 `Executor`——Runner 在步骤 goroutine 里按 `kind=condition` 直接求值，因此没有外部超时/重试语义，也不产生任何模型调用。语法：`not` > `and` > `or`（可加括号），比较符 `eq / neq / in / gte / lte / contains / regex`；操作数取 `{{ run.* }}` / `{{ steps.<id>.<字段> }}`（`{{ params.* }}` 由任务解析期替换）。操作数**在运行期按操作数边界解析**，不提前整串插值——否则上游输出里带空格/引号时会拼坏表达式边界。比较语义：两侧都是数字按数值比、否则按字符串比（ISO 日期可直接 `gte`/`lte`）；`in` 右侧必须是列表，`regex` 右侧当正则。产出固定 `{pass, reason}` 落 `steps.<id>.pass`（字段引用 `{{ steps.<id>.pass }}` 直接取布尔），`reason` 同时写步骤日志与运行视图。`Validate` 在保存期解析表达式：语法、操作数引用形态、字面量正则、`in` 的列表形态、裸操作数必须是布尔；运行期解析失败（引用未产出、裸值不是 true/false/1/0）按步失败，不静默当 false。

**`condition/llm` 与 `transform/map`**：`condition/llm` 走注入的 Executor（`execPipelineCondition`）：一次 `aiChatOnce`，判定指令拼在用户 prompt 前；输出只认 JSON 对象（剥掉代码围栏/前后解释后取 `{...}`），`pass` 必须是 JSON 布尔、`reason` 必须非空字符串——`"pass":"true"` 算 schema 失败。失败按步失败，`Step.Retry` 由 `execWithRetry` 生效，错误里带上游输出前 200 字。`transform/map` 是 Runner 内置的纯映射：`with` 求值后原样输出为结构化字典，`pass` 归一布尔、`cc` 归一 `[]string`（数组 / 分隔字符串 / JSON 数组文本），其余字段透传。于是 `send_email` 的 `cc` 可以直接插值：`emailCCArgs` 认 JSON 数组文本，`normalizeEmailCC` 仍逐个过 `email:<地址>` 白名单，任一未授权整封拒绝、错误里点出地址。

**文件过程数据总线**：`with.path` 由同一个插值器展开 `{{ run.* }}`（`run.id` / `run.date` 是天然命名空间），执行前在 `execPipelineTool` 里按 api 步骤同款规则拒绝 `..`、`://`、空白字符——挡住插值出的畸形/越权形态；真正的沙箱仍由工具自身的 `resolveUserPathSafe` / `fsWriteUnder` 负责（用户根、符号链接、逐级目录校验），身份由 `withToolContext` 绑定的 org/user 决定，跨用户不可达。业务过程数据用 `/notes/<场景>/{{ run.date }}/` 可读路径（目录不隐藏，RAG 只跳过 `/workbench/{jobs,pipelines,sessions,skills}` 载荷子树）；`read_file` 单次 ≤12KB，长产物按 `hasMore` / `nextOffset` 分段续读，或由下游 `search_files` 按语义取片段。

**运行明细外置**：`runPipeline` 的终态 `save()` 在写完 `pipeline_runs` 后，把步骤明细再落一份 `<用户根>/runs/_pipeline/<runId>/steps.json`（`{runId,status,error,finishedAt,steps}`，`MarshalIndent`；`pipelineRunIDRe` 先挡 `..`/分隔符/超长）。目录不隐藏、属于 `procdata` 载荷子树——RAG 与 `query_activity(files)` 跳过，保留策略按「最近 N 次 + 到期」清理（`process_data.go`）。写失败只 `slog.Warn`，不能把一次成功的运行改成失败；库里仍是权威副本。

**领域解耦**：编排 Definition 内联在 `jobs.target_json` 里（`000027` 删除独立模板表与版本表）；`jobs` 只存执行定义（`target_type` / `target_json` / `allow_write` / context / notify），cron / 启停 / 最近状态由 `target_type='job'` 的 `schedule_triggers` 规则提供。`db` 层不解析 Definition。`schedule.NewTriggersJob` 只按 `target_type` 分发，`supportedTriggerTargets` 白名单只登记 `job`，目标是否存在与归谁所有由 `server/schedule_triggers.go` 的 `validateTriggerTarget` 在装配层校验（创建后目标绑定不可变）；删除任务经 `DeleteCronTriggersForTarget` 清理孤儿规则。`jobs` / `pipeline_runs` / `schedule_triggers` 都按 `org_id + user_id` 隔离，跨身份读任务返回 `40401`。

安全模型：`allowWrite` 必须显式列出写类工具与非 GET 的 api 步骤，否则该步失败；`api/<path>` 限定站内 `/api/*`，不能外访。定时执行无人审批，创建 / 更新时即做 Definition 级预检，并拒绝 `tool/run_pipeline`、任务自修改工具、`api/ai/chat`、非 GET `api/jobs`、`api/pipeline/*`。`ai` 类型下 `allowWrite` 还是模型唯一可见的工具白名单（填写即预授权，写类工具无需重复填写），归一化后写进 `llm` 步 `with.tools`，由非流式 Agent 循环消费；创建时拒绝未知工具名与 `api/<path>` 条目，执行时再拦截白名单外的工具名。`internal/pipeline` 不依赖 HTTP/iris/db，`Executor` 由 server 注入，可独立单测。工具参数在 `execAITool` 里按 schema 白名单校验（未知字段直接报错，避免"模型塞了参数、系统静默忽略"）；`saveAIJob` 在结构校验之外跑 `definitionWarnings`（`aijob_lint.go`）产出**不阻断**的保存期提示：同一封邮件拆成多个 `tool/send_email` 步骤、llm 步 prompt 里的死占位符。

### 5.10 SPA 路由与深链兜底

前端用 `createWebHistory()`，深链由后端兜底：`handleStaticWithAuth` → `handleRouteRedirect`，`routes` 为 `__spa__` 时返回 embed 的 `index.html`，`__listdir__` 时列目录。**新增前端路由必须同步在 `config.yaml` 的 `routes` 注册**，否则刷新该 URL 得到 401。带参数的页面用前缀键：`matchRoute` 先精确匹配，再对以 `/*` 结尾的键（如 `/runs/*`）做前缀匹配，裸 `/runs` 不命中；`isPublicEntry` 与 `handleRouteRedirect` 共用这一处判断。`/jobs`、`/inbox` 仅桌面提供，在 `PC_TO_MOBILE` 中分别映射回 `/m`（`/m/inbox` 为移动端收件箱；`/audit` 已并入 `/inbox`，同样只桌面）；`/runs/:id` 同样仅桌面，路由守卫按 `/runs/` 前缀回 `/m`。编排流程已并入 `/jobs`，无独立 `/pipelines` 路由；运行视图是独立证据页 `/runs/:id`（[`10-inbox-design.md`](10-inbox-design.md) §6），它只读运行行自身，不依赖任务表单。站内信同样分成两个面：全局浮层只做「来了一条新的」提示，历史与处置在 `/inbox`（收件箱）。`/inbox` 现在是三个页签的容器——收件箱（左栏四档筛选 + 右栏详情 + 归档 / 重跑）与审计日志、邮件记录（只读，见 `AuditPane.vue`），三者共用同一套筛选/列表/详情骨架；原 `/audit` 改为重定向到 `/inbox?tab=logs`，活动栏只保留「收件箱」一个入口（带未读角标）。未读数由 `useInboxCenter` 单例轮询，浮层与角标共用。

## 6. 数据模型

### 6.1 迁移体系

`internal/db/migrations/` 用 golang-migrate，`//go:embed migrations/*.sql` 内嵌，每版本一对 `.up.sql` / `.down.sql`。`db.migrate()` 用 `sqlite3.Config{NoTxWrap:true}`（PRAGMA 在事务内无效）；存量库无 `schema_migrations` 但有 `users` 时 `Force(baselineVersion)` 跳过 baseline。禁止手写 `BEGIN`/`COMMIT`；仅 baseline 允许 `IF NOT EXISTS`。

**现行文件（squash 后）**：`000001_core` ~ `000006_jobs` 六组按域合并的 baseline（`baselineVersion = 6`），其后为 21 个增量迁移：

| 版本 | 主题 | 关键变更 |
|---|---|---|
| `000007` | 长会话压缩 | `ai_sessions.summary` / `summary_upto` |
| `000008` | 任务标签 | `tasks.tags` |
| `000009` | 精确提醒 | `tasks.scheduled_time` / `due_time` |
| `000010` | 站内信 + 审计 | `inbox_messages`、`audit_logs` |
| `000011` | 重复规则 | `tasks.repeat_rule` |
| `000012` | 审计范围 | `audit_logs.category` / `ip` |
| `000013` | 审计目标名 | `audit_logs.target_label` |
| `000014` | 重复实例链 | `tasks.parent_task_id` |
| `000015` | 研究对象（**已废弃**） | 建 `research_topics` |
| `000016` | 任务状态 + 接话位 | 建 `job_state`；`inbox_messages.replied_at` |
| `000017` | 回收研究对象 | `research_topics` 回填进 `job_state` 后删表 |
| `000018` | 日报补邮件 | 预置任务 6 的定义追加 `tool/send_email` |
| `000019` | 任务完成时间 | `tasks.completed_at` |
| `000020` | 会话正文回库 | 重建 `ai_session_messages`（曾有一次「过程数据文件化」实验，已回退） |
| `000021` | 长期记忆 | `memories`（org/user 维度、`content_hash` 去重、pinned/hits） |
| `000022` | 状态去内容 | `job_state` 删 `goal` / `state` / `best`（内容归记忆） |
| `000023` | 邮箱唯一键 | `users.email` 规范化为小写、空值回填占位、建唯一索引 |
| `000024` | 任务抄送 | `tasks.cc`（同组织 user id 数组，到期/提醒邮件带 Cc） |
| `000025` | 用户昵称 | `users.nickname` |
| `000026` | 联系人昵称 | 邮箱联系人昵称归一为 `@` 前内容 |
| `000027` | 邮件记录 | 建 `mail_logs`（收件人/抄送/正文/投递状态，见 `08` §5） |
| `000028` | 站内信归档 | `inbox_messages.archived_at`（与 `read_at` 正交，「处理完毕」的显式标记）+ `(user_id, archived_at, id DESC)` 索引，见 `10` §5 |
| `000029` | 站内信结果 | `inbox_messages` 增 `status` / `summary` / `entity_type` / `entity_id` / `anchor` + `(user_id, status, id DESC)` 索引（失败筛选与结论摘要），见 `10` §5.1 |

> `000015` 与 `000017` 是一对：前者建表、后者删表，历史上存在过「研究对象」这一功能模块，现已回收（见 `09-agent-capability-design.md` §9）。新建库会完整走完两条迁移，净效果是无此表。
>
> 编排判定/分路（`if`、`condition/*`、`transform/map`）与 P2 的前端分支可视化**不新增迁移**：`skippedBy` / `skipReason` 随 `StepResult` 序列化进 `pipeline_runs.steps` JSON，Definition 内联在 `jobs.target_json`，运行进度只在内存态流转。

下方表格是 squash **前**的历史版本链，仅作决策追溯，不代表当前文件清单。

| 版本 | 主题 | 版本 | 主题 |
|---|---|---|---|
| 000001 | baseline | 000010 | 全局公共 AI 任务 |
| 000002 | RBAC 多组织 | 000011 | `job_runs` |
| 000003 | 删遗留列 | 000012 | 删 `visit_logs` |
| 000004 | `user_org_feature` | 000013 | RAG 索引三表 + `rag_meta` |
| 000005 | `tasks.files` | 000014 | `file_chunks.start_line` |
| 000006 | `ai_sessions` | 000015 | FTS5 混合检索 |
| 000007 | `users.revision` | 000016 | `ai_runs`（后台对话运行） |
| 000008 | 用户邮箱 + `notify_log` | 000017 | `pipeline_runs`（编排运行） |
| 000009 | 任务精确时刻 + `jobs` | | |
| 000018 | `pipeline_templates`（初版含 `cron_expr` / `enabled` / `last_run_at` / `last_status`） | | |
| 000019 | `schedule_triggers` 通用规则表，并从模板 `cron_expr <> ''` 回填已有配置 | | |
| 000020 | 模板表纯化：建新表 → 复制 → 删旧表 → 改名，删掉 4 个调度列 | | |
| 000021 | AI 会话消息表（`ai_session_messages`，行级消息） | 000022 | `jobs` 执行对象：target 五列 + `prompt` 回填 |
| 000023 | 调度收敛：`jobs` 去 4 个调度列 + `schedule_triggers.lease_until` + job 规则回填 | 000024 | `job_runs` 详情列（run id / steps / 耗时） |
| 000025 | `jobs.retry`（job 级失败重试，0-3，仅无写操作时生效；按预授权 / llm 白名单里是否真含写类工具判定） | | |
| 000026 | `pipeline_template_versions`（模板版本历史，历史迁移保留） | 000027 | 删除模板两张表 + 清理 `pipeline_template` 孤儿触发规则；编排 Definition 改为内联在 `jobs.target_json` |

000020 是 SQLite 无 `DROP COLUMN` 时的标准重建写法；其 `.down.sql` 建回 `pipeline_templates_legacy`，按 `target_type='pipeline_template'` 从 `schedule_triggers` 取最近一条反向回填调度列。`000018`–`000026` 的历史脚本保留不动以维持新建库迁移链，`000027` 在运行时删表；其 `.down.sql` 只重建空表，模板数据不可恢复。

### 6.2 现行表清单（按域分组，含虚拟表与框架表）

| 组 | 表 | 关键列 / 约束 |
|---|---|---|
| 组织权限 | `orgs`、`roles`、`users`、`user_orgs`、`user_org_feature`、`app_secrets`、`rate_limits` | `users` 含 `is_platform_admin`/`revision`/`email`；`user_org_feature` 唯一 `(user_id,org_id,feature_code)` |
| 业务 | `tasks`、`shares`、`notify_log` | `tasks.PK(id,user_id,org_id)` + `files`/`scheduled_time`/`due_time`/`tags`/`reminders`/`repeat_rule`/`parent_task_id`（000008/000009/000011/000014）+ `completed_at`（000019：`status` 迁到 done 时写、迁出清空、重复保存不刷新；日历据它把已完成任务收窄到完成当天）；`notify_log` 唯一 `(topic,dedup_key,notify_date)` |
| 任务投递 | `jobs.notify_json` | `{email: bool, cc: [userID…]}`：`email` 显式开启才发邮件；`cc` 直接引用 `users.id`（同组织、非本人、≤10），发送时解析邮箱并抄送，同时给每人写一条站内信副本 |
| 长期记忆 | `memories` | `org_id + user_id` 维度，`kind`（fact/preference/decision/todo）、`content`（一句话）、`tags`、`source`（chat/job/manual/auto）、`pinned`、`hits`、`content_hash` 唯一；对话与任务读写同一张表，没有「任务记忆 / 会话记忆」之分；对话结束后由后台抽取 pass 写 `source=auto` 的条目 |
| AI 会话调度 | `ai_sessions`、`ai_session_messages`、`jobs`、`job_runs` | `ai_session_messages` 一行一条消息（`(session_id, client_msg_id)` 唯一，`extras` 存展示态字段）；`ai_sessions.summary`/`summary_upto` 为长会话压缩摘要与水位；`jobs` 只存执行定义（`target_type`/`target_json`/`allow_write`/context/notify/`retry`）；`job_runs` 存每次执行的状态、耗时、错误、`pipeline_run_id` 与 `output`（4KB 截断）、`steps_summary` |
| **后台运行** | `ai_runs` | `id TEXT PK`、org/user、`qa_id`/`session_id`、`status running/done/failed`、`events JSON`、`result`、`err_msg`、时间戳；索引 `(org_id,user_id,started_at DESC)` |
| **编排运行** | `pipeline_runs` | `id TEXT PK`、org/user、`name`、`definition JSON`、`status`、`steps JSON`（完整步骤）、`err_msg`、时间戳；同款 owner 索引；Definition 由任务 `target_json` 内联提供 |
| **通用触发规则** | `schedule_triggers` | `id`、org/user、`target_type`（当前仅 `job`）、`target_id`、`cron_expr`、`enabled`、`last_run_at`/`last_status`、`lease_until`、时间戳；索引含 owner、enabled 与 `(target_type,target_id)` |
| **站内信** | `inbox_messages` | `id`、org/user、`source`（`job_run`/`notify_user`/`system`/`observation`）、`source_id`、`subject`、`body`(Markdown)、`link`（运行类指向 `/runs/<pipelineRunId>[?node=]`）、`status` / `summary` / `entity_type` / `entity_id` / `anchor`（000029：结果状态、一句话结论、证据指向与落地锚点）、`read_at`、`replied_at`（000016：用户从这条消息进了对话的时刻，供 agent 判断「哪条被接话」）、`archived_at`（000028：显式「处理完毕」，与已读正交）、`created_at`；索引 `(user_id,id DESC)` / `(user_id,read_at)` / `(user_id,archived_at,id DESC)` / `(user_id,status,id DESC)`；写入后分级裁剪：未归档留最近 200 条、归档留最近 2000 条（`inboxKeepPerUser` / `inboxKeepArchived`，见 `10` §5.3） |
| **任务状态** | `job_state` | 与 `jobs` 1:1（`job_id` 为主键，`ON DELETE CASCADE`）：`iteration` / `status`（active/paused/done）/ `meta`（JSON，系统用：事件游标与打扰预算）/ `last_run_at` / `updated_at`。**只放调度控制，不放内容**——进展与结论一律进 `memories`（000022 删掉 `goal`/`state`/`best`）。执行前由 runner 注入「第几轮 + 状态」，模型用 `update_state` 只改 status；`status=done/paused` 后 cron 与事件不再推进（手动仍可跑） |
| **邮件记录** | `mail_logs` | 每封真实投递一行（000027）：`ts`/org/user、`source`（`task.due`/`task.reminder`/`job.run`/`tool.send_email`/`tool.notify_user`）、`to_addr`、`cc_addrs`(JSON)、`subject`、`body`（纯文本≤64KB，rune 边界截断）、`status`（`queued`/`sent`/`failed`）、`error`、`sent_at`、`related_type`/`related_id`/`related_label`（task/job 快照）；索引 `(org_id,ts)`、`(user_id,ts)`；与审计同窗口保留 180 天；由 `notify.EmailNotifier.deliver()` 写入并回写投递结果 |
| **审计** | `audit_logs` | 只追加：`ts`、org/user、`category`（auth/user/file/task/share/ai/job/system）、`action`（`job.run.*` / `tool.<name>` / `ai.approval` / `http.<m> <route>`）、`target_type`/`target_id`/`target_label`（000013：目标当时的可读名快照，job 名 / 任务标题 / 会话标题 / 用户名，≤80 字，不回填历史）、`trigger`（http/ai/cron/manual）、`status`、`duration_ms`、`channels`、`ip`（脱敏网段）、`detail` JSON（≤4KB，不含请求体原文）；索引 `(target_type,target_id,id DESC)`、`(org_id,user_id,id DESC)`、`(org_id,category,id DESC)`；列表查询 `LEFT JOIN users` 带出 `user_name`；保留 180 天 |
| RAG | `file_index_state`、`file_chunks`、`rag_meta`、`file_chunk_fts`、`file_chunk_vec` | `file_chunks.chunk_index=-1` 为摘要卡；FTS5 `tokenize=trigram`，`rowid = file_chunks.id`；vec0 的 `owner = "orgID:userID"` 为分区键，**运行时由 `EnsureVecIndex` 创建，不在迁移脚本中** |
| 框架 | `schema_migrations` | golang-migrate 维护 |

已删除的历史表：`visit_logs`（000012）、`org_features`（000004 被 `user_org_feature` 取代）、`pipeline_templates` 与 `pipeline_template_versions`（历史迁移，编排模板概念移除；squash 后编号已回收，当前文件清单无此迁移）、`research_topics`（000017，研究对象概念回收，内容先回填进 `job_state`）。

### 6.3 关系与约束要点

```mermaid
erDiagram
  ORGS ||--o{ USER_ORGS : "成员关系"
  USERS ||--o{ USER_ORGS : "成员关系"
  USER_ORGS ||--o{ USER_ORG_FEATURE : "功能开关"
  USERS ||--o{ TASKS : "拥有"
  USERS ||--o{ AI_SESSIONS : "拥有"
  USERS ||--o{ JOBS : "拥有"
  USERS ||--o{ SHARES : "拥有"
  USERS ||--o{ AI_RUNS : "拥有"
  USERS ||--o{ PIPELINE_RUNS : "拥有"
  USERS ||--o{ SCHEDULE_TRIGGERS : "拥有"
  USERS ||--o{ INBOX_MESSAGES : "拥有"
  ORGS ||--o{ AUDIT_LOGS : "产生"
  JOBS ||--o{ JOB_RUNS : "运行历史"
  JOBS ||--o| JOB_STATE : "1:1 跨轮状态"
  JOBS ||--o{ SCHEDULE_TRIGGERS : "target_type = job，逻辑关联无外键"
```

- 外键 `PRAGMA foreign_keys=on`，WAL + `busy_timeout=5000` + `SetMaxOpenConns(1)` 串行写。
- 存储层整数 id / 磁盘路径 `orgName/userName` 双轨，改名需同步迁移目录。
- `users.revision` 是所有任务写入的单调版本号；`tasks.files` 为 JSON 数组，空关联归一 `nil` + `omitempty`。
- **任务完成时间**：`tasks.completed_at` 由 `UpdateTask` 在做状态跃迁时维护（非 done → done 记一次、迁出 done 清空、已完成保存其它字段不刷新），`AddTask` 直接建成 done 也写入。日历渲染以 `min(due, completed_at)` 作为结束日（无 `due` 时取 `completed_at`），前端集中在 `taskSpanEnd()` 一个函数里。**不要用 `updated_at` 顶替完成时间**——改标题、调优先级、拖排序都会刷新它。
- **用户工作区写入只有一套规则**：`write_file`（模型）与任务产物落盘都走 `fsWriteUnder`（`internal/server/fsx.go`），路径归一、逐级建目录、符号链接穿越校验共用一份实现；差异只在调用方——工具层加审批与工具结果形状，runner 直接写并记审计。任务产物落 `/runs/<jobID>-<slug>/<runId>/output.md`（512KB 上限，空跑不写），与记忆文件同在用户工作区，因此 `read_file` 与 RAG 都能直接用。
- **任务定义的工具可用能力别名**：`files` / `web_search` / `sandbox` 在校验与执行时展开成具体工具名（`expandToolAliases`），因此任务定义不依赖「这台机器上 MCP 服务叫什么」；`allowWrite` 里的别名同样展开，`defHasWrite` 也据此判断是否需要禁用自动重试。
- **job_state 只存控制位**：`meta`（事件游标、打扰预算）是系统字段，模型不可写；模型只能通过 `update_state` 改 `status`。内容型进展走 `memories`，不存在「任务记忆」这第二个记忆体系。
- **重复任务实例链**：`tasks.repeat_rule` 存规则（`{freq, interval, byDay:[{weekday,ordinal}], until, count, leadDays}`，`until` 即 endDate，`leadDays` 为最小提前天数、锚点 = 提醒日 + 提前量；多档提前量只存最小档，其余档换算成 `tasks.reminders` 的分钟偏移，如「提前 7/3/1 天」= `leadDays:1` + `reminders:[0,2880,8640]`）；`parent_task_id` 为空表示一次性任务或系列首条，非空表示自动生成的实例。完成（`status` 非 done → done）或 `POST /api/tasks/{id}/skip` 时，在 `UpdateTask` / `SkipTask` 的同一事务内生成下一条真实任务：`status=todo`，`scheduled/due` 按规则推进（保留 scheduled→due 跨度），`scheduledTime/dueTime/reminders/tags/files` 继承，`parent_task_id` 指向系列首条；`until` / `count`（含首条，按系列现有行数判定）到点即停。`monthly + byDay` 支持「每月第 N 个星期 X / 最后一个」，实例相对锚点的日差会被保留（如「非农日提前一周」= 第一个周五 - 7 天），`ordinal=5` 遇短月跳过该周期、按日期推进遇短月夹到月末。日历仍按规则展开虚拟实例做预览，前端按 `parent_task_id` 去重：同系列同日期以真实实例为准。
- `notify_log` 去重在 **Publish 之前**用 `INSERT OR IGNORE` + `RowsAffected` 原子判定，SMTP 失败不重投；`user.notify` 不去重。
- `ai_runs` / `pipeline_runs` / `jobs` / `schedule_triggers` 均按 org+user 隔离；列表不含大字段（events / steps / definition 由详情接口返回）；任务详情跨身份访问返回 `40401`。

## 7. 接口设计

### 7.1 统一约定

| 项 | 约定 |
|---|---|
| 响应 | `Response{code,msg,data}`；`writeOK`/`writeFail`/`writeFailMsg`/`writeFailData`/`serverError` 收敛样板 |
| 错误码 | `HTTP 状态码 × 100 + 序号`，`codes.go` + `errMsgMap`；`40901` 冲突、`40902` 重建中、`50301` AI 未配置 |
| 认证头 | Bearer + `X-Org-Id`；`/api/admin/*` 额外 `RequireUserManager` |
| CORS | `/api/*` 固定 `Access-Control-Allow-Origin: null`，不设 `Allow-Credentials` |
| 流式 | `/api/ai/chat`（SSE）、`/api/media`（Range）跳过压缩与 `ctx.Record()` |

### 7.2 路由全量清单

`api := app.Party("/api")`，下表省略前缀。公开路由无 Bearer；其余需有效 token + 组织上下文。

**公开**：`POST /api/login`、`POST /api/set-password`、`GET|POST /api/share/{token}`、`GET /api/media`（2h HMAC ticket）、`GET /s/{token}[/{p:path}]`、`GET /{path:path}`（静态兜底，`isPublicEntry` 放行 `/`、UI 资源与 `routes` 键）、`/api/*` 的 OPTIONS（全局中间件直接 204）。

**认证与组织**：`/api/me`、`/api/userinfo`、`/api/org/switch`(POST)、`/api/org/features`、`/api/profile/email`(POST)、`/api/map`、`/api/tree`、`/api/org-members`。

**任务**：`GET /api/tasks`、`GET /api/tasks/revision`、`GET /api/tasks/{id}`、`GET /api/tasks/user/{id}`、`GET /api/tasks/by-file`、`GET /api/tasks/open`、`PATCH|POST|DELETE /api/tasks/{id}`。

**文件与分享**：`GET /api/file`、`GET /api/media/ticket`、`POST /api/upload`、`POST /api/mkdir`、`DELETE /api/file`、`POST /api/rename`、`POST /api/move`、`GET|POST /api/share`、`DELETE /api/share/{id}`。

**AI**：

| Method | 路径 | 说明 |
|---|---|---|
| GET | `/api/ai/status` | `{enabled, model, tools}` |
| POST | `/api/ai/chat` | SSE 对话（后台 run + Agent 循环） |
| POST | `/api/ai/approval` | 写工具审批 `{id, approved, allowSession}`（`allowSession` = 本会话内允许该工具） |
| POST | `/api/ai/reindex` | 全量重建（并发 `40902`）；与 `reindex_*` 工具共用 `startReindex` |
| GET | `/api/ai/reindex/status` | 重建进度：阶段、已处理/总数、`pruned` 孤儿数、`currentPath` |
| GET | `/api/ai/index-status` | 文件索引快照 `{summary, items}`（按 owner 统计已索引/失败/待索引） |
| GET | `/api/ai/runs` · `/api/ai/runs/{id}?offset=` | 后台运行列表（不含 events）/ 详情（含 events，按 `offset` 切出 `delta` 与新游标） |
| GET · POST | `/api/jobs` | 定时任务列表（含完整 Definition；模型侧的 `list_jobs` 另走摘要）/ 创建（`target` 四类执行对象；老 `prompt` 兼容） |
| GET | `/api/jobs/{id}` | 单条详情（含完整 Definition / prompt 原文；模型侧用 `list_jobs` 的 `jobId` 调它） |
| PUT · DELETE | `/api/jobs/{id}` | 更新 / 删除（同步 `/api/schedule/triggers` 的 job 规则） |
| GET | `/api/jobs/{id}/runs` | 执行历史（含 targetType / pipelineRunId / stepsSummary / durationMs） |
| POST | `/api/jobs/{id}/run` | 立即执行一次（列表/详情「立即执行」；写 `job_runs` 与通知，不经过 cron） |
| GET · POST | `/api/ai/sessions` | 会话列表 / 创建 |
| GET · DELETE | `/api/ai/sessions/{id}` | 会话详情（含 `summary`/`summaryUpto`）/ 删除 |
| PUT | `/api/ai/sessions/{id}/messages` | 消息级追加（`truncateAfter` 截断；截断时摘要作废） |
| POST | `/api/ai/sessions/{id}/compact` | 长会话压缩：摘要旧轮次并推进 `summary_upto`，`{gateway?, keepRounds?}` |

**站内信与审计**（`auth`，按 org+user 隔离；审计对组织管理员放宽到全组织）：

| Method | 路径 | 说明 |
|---|---|---|
| GET | `/api/inbox?limit=&before=&f=` | 站内信分页（倒序，`before` 为翻页令牌），同时返回 `unread` 与 `counts{unread,failed,archived,total}`；`f` 为筛选口径：缺省 = 未归档的全部，`unread` / `failed` / `archived` 单档 |
| POST | `/api/inbox/{id}/read` · `/api/inbox/read-all` | 标记已读（幂等）/ 全部已读（只清未读，不动归档） |
| POST | `/api/inbox/{id}/archive` · `/api/inbox/{id}/unarchive` | 归档（幂等，同时补已读）/ 取消归档（已读保持）；归档件退出默认列表，可按 `f=archived` 取回 |
| POST | `/api/inbox/{id}/rerun` | 就地重跑：按消息的 `source_id`（`job_runs.id`）反查任务，走 `RunJobNow`（与手动执行同路径）；非任务类 400、执行记录不存在 404 |
| POST | `/api/inbox/{id}/reply` | 记录「人接话了」的时刻并返回对话预填文案 |
| GET | `/api/audit?category=&target=&id=&limit=` | 审计查询：分类 / `target_type` / `target_id` 过滤，列表 `LEFT JOIN users` 带出 `userName` |
| GET | `/api/audit/export?…` | 同过滤条件的 CSV 导出（UTF-8 BOM，默认最多 5000 行，含 `target_label` 列） |

**编排与通用触发**（8 条，全部带 `auth` 且按 org+user 隔离）：

| Method | 路径 | 说明 |
|---|---|---|
| GET | `/api/pipeline/runs` · `/api/pipeline/runs/{id}` | 运行列表（不含 steps）/ 详情（含逐步结果；运行中覆盖内存里的进度） |
| GET | `/api/pipeline/runs/{id}/stream` | SSE 实时进度：`progress`（整份运行快照，状态迁移即推）→ 终态 `end` 关闭；推送源是进程内 `pipelineLive`，无内存态时读库推一次终态 |
| POST | `/api/pipeline/run` | 直调 Definition，后台异步执行，返回 `runId`；任务的编排定义走 `jobs.target_json`，无模板 CRUD 接口 |
| GET · POST | `/api/schedule/triggers` | 规则列表（可按 `targetType`/`targetId` 过滤）/ 创建；`targetType` 仅 `job` |
| GET · PUT · DELETE | `/api/schedule/triggers/{id}` | 规则详情 / 更新 / 删除 |

**管理**（`auth` + `RequireUserManager`）：`GET|POST /api/admin/users`、`PATCH|DELETE /api/admin/users/{id}`、`GET /api/admin/roles`、`GET /api/admin/users/{id}/dashboard`、`GET /api/admin/users/{id}/features`、`PATCH /api/admin/users/{id}/features/{code}`。handler 内另有细粒度约束（组织管理员仅本组织、不能授予 `admin`、禁止删自己或最后一个 admin）。

> 根 `README.md` 仍提到的 `/__map__`、`/__tree__`、`/tasks.json` 未在代码注册，实际为 `/api/map`、`/api/tree`、`/api/tasks*`。

### 7.3 SSE 协议

服务端 `sseWriteEvent` 发出 **9 类**自定义事件，另有 OpenAI 兼容无名增量与最终 `data: [DONE]`：

| event | 载荷 | 时机 |
|---|---|---|
| `run_id` | `{id}` | 流 header 就绪后一次性，供断连恢复 |
| `rag_hits` | `{hits:[{path,content,startLine,distance}]}` | RAG 命中后一次性 |
| `tool_call` / `tool_result` | `aiToolCall{...}` / `{id,name,result}` | 每轮工具调用与结果 |
| `approval_request` / `approval_resolved` | `{id,name,arguments,rememberable}` / `{id,outcome,remembered?}` | 写工具等待 / 定格；`remembered` 表示该工具已按会话放行（自动放行时无 `approval_request` 前导） |
| `usage` | `{prompt_tokens,completion_tokens,total_tokens}` | 最终轮（Agent 多轮累加） |
| `trace` | `[{round,model,ttft_ms,duration_ms,prompt_tokens,completion_tokens,total_tokens,finish_reason,tools,tool_failures,context:{system,rag,tools,history}}]` | 最终轮一次性下发每轮上游调用的耗时、消耗与上下文构成（估算）；同一份数据作为 `trace` 事件写入 `ai_runs.events`，刷新后回放 |
| `error` | `{msg}` | 流已开启后上游失败；前端重抛时打 `business=true`，与刷新/网络造成的客户端流中断区分 |

前端 `api/ai.ts` 逐行解析 `event:` + `data:`，`chatStream` 把 `run_id` / `onDone` 交给 `useAIChat`；断连后经 `getAIRun(id, offset)` 按 300ms 取 `delta/offset` 增量续写；历史按「轮」预算（展开后 ≤28 条）裁剪以适配后端 30 条上限。

编排运行流（`/api/pipeline/runs/{id}/stream`，`api/pipelines.ts`）是另一套事件：`progress`（整份运行快照）、`log`（步骤日志增量 `{step,text,reset?}`，服务端 200ms 合批）、`end` / `error`，见 §5.9。

### 7.4 前端请求封装

无 axios / baseURL，端点写同源相对路径；`lib/common.ts` 的 `authHeaders()` 注入 Bearer 与 `X-Org-Id`，`apiCall` 解包信封并对 401 全局跳转（排除 `/api/login`、`/api/me`、`/api/share`——分享密码错误也返回 401）。任务写路径用 `parseMutationResponse` 把 `40901` 增强为带 `serverTask`/`serverRevision` 的 Error。

## 8. 安全模型

| 面 | 机制 |
|---|---|
| 认证 | HMAC-SHA256 Bearer（无状态、不存 Cookie）；bcrypt 密码，兼容旧 SHA-256 仅供存量升级 |
| 授权 | 每请求校验 `X-Org-Id` 归属；`RequireUserManager` + handler 内细粒度约束；功能开关控制入口 |
| 首用户 | `ADMIN_SETUP_TOKEN` 常量时间比较，仅用户表为空时校验 |
| 路径 | `safeJoin` + `resolveUserPathSafe`（`EvalSymlinks` 双校验）+ `sanitizeUploadName`；软链接条目只操作链接 |
| 后台 run / 编排数据 | `ai_runs` / `pipeline_runs` / `jobs` / `schedule_triggers` 按 org+user 隔离；断连后写工具跳过；审批绑定用户且一次性 |
| 编排 | `run_pipeline` 一次确认覆盖整条流程；`allowWrite` 显式预授权；`api/<path>` 限站内 `/api/*`，自签短期 token 带当前身份 |
| 定时任务 | 创建 / 更新时按 Definition 预检 `allowWrite`；执行不进审批分支；拒绝 `tool/run_pipeline`、任务自修改工具、`api/ai/chat`、非 GET `api/jobs`、`api/pipeline/*`；外部 MCP 仅白名单；`ai` 类型按工具白名单限制模型可见能力（填写即预授权、轮数由 `with.maxRounds` 控制，默认 5、上限 20），执行时再拦截白名单外的工具名 |
| 通用触发 | 创建规则时校验 `target_type` 白名单（当前仅 `job`）与目标归属，创建后目标绑定不可变；任务 / 规则详情跨身份返回 `40401`，不泄露存在性 |
| 凭据 | AI keys / SMTP 授权码 / MCP header token 走环境变量（`${ENV_VAR}` 展开），不落仓库 |
| 渲染 | Markdown 经 DOMPurify；HTML 预览用无 `allow-same-origin` 沙箱 iframe + null-origin CORS |
| 邮件 | 用户内容 HTML 转义；`safeHref` 只允许 http(s) 且与 `site_url` 同 host；AI 排版结果经 `sanitizeAIHTML` 标签白名单（脚本/图片/表单丢弃、属性全丢、样式统一注入），信件外框由代码固定 |
| 链路头 | `qaId`/`sessionId` 用 `validTraceID` 限长 64 可见 ASCII 防 header 注入 |
| 限流 | 登录失败 5 次/分钟/IP、分享密码 5 次/5 分钟，`rate_limits` 持久化 |
| 已知边界 | token 无法单独吊销（只能轮换密钥）；Bearer 而非 Cookie，无 CSRF 面 |

## 9. 扩展性

| 要新增 | 落点 | 注意 |
|---|---|---|
| REST 接口 | `server/server.go` 的 `App()` + 单独 handler；载荷放 `response.go`；错误码放 `codes.go` | 需 auth 就挂 `AuthMiddleware`；SSE/Range 接口要加入压缩与日志跳过前缀 |
| 数据表 | `internal/db/migrations/NNNNNN_name.up.sql` + `.down.sql` | 每版本一对；禁止 `BEGIN/COMMIT`；不用 `IF NOT EXISTS` 掩盖增量 |
| 内置 AI 工具 | `aitools.go` 的 `aiTools` 表 + `execAITool`；写类设 `NeedApproval` | 路径走 `resolveUserPathSafe`；结果 32KB；当前 20 个工具（含 `run_pipeline` / `run_job`，外加 `mcp_<server>_<tool>` 外部工具），更新后同步 `02-functional-guide.md` §8.3 |
| 外部工具 | `ai.mcp.servers` 配置（无需改代码） | stateless HTTP；`mcp_<server>_<tool>` 命名空间；一律审批 |
| 编排能力类别 | `internal/pipeline` 的 `parseUses` + `server/pipeline.go` 的 `Executor` 分派 | 本包保持零外部依赖；新类别需补 `allowWrite` 判定 |
| 通用触发目标类型 | `server/schedule_triggers.go` 的 `supportedTriggerTargets` + `Server.New` 注册 `TriggerHandler` + `validateTriggerTarget` | `schedule` 包只认 `target_type/target_id`；目标归属在装配层校验 |
| 事件 topic | `schedule/jobs.go` 的 `KnownTopics` + 载荷 + 发布方 | 订阅者在 `Server.New` 注册；异步 handler 不依赖发布方 ctx |
| 通知渠道 | 实现 `schedule.Handler` 并在 `Server.New` 订阅 | `Publish` 不等待、panic 隔离；渠道自管去重与失败 |
| 定时 job | `schedule/` 新增 `New*Job` 并在 `Server.New` 中 `AddJob` | cron 非法 fail fast；DB 扫描要短；通用触发复用 `NewTriggersJob`，无需新增 job |
| 前端页面 | `router/index.ts` + `views/` + `api/` + `components/` | **同步 `config.yaml` 的 `routes`**；移动版需加 `/m/*` 与分流映射；`/jobs` 未进映射，走响应式 PC 布局 |
| 预览类型 | `FileViewer.vue` 分派 + `mimeTypeByExt` | 二进制走下载/blob；媒体需 ticket + Range |
| 配置项 | `config.go` 结构体 + `DefaultConfig` + `mergeConfig` + 可选 `ApplyEnv` | 注意非零值合并语义；同步 `config.yaml`、`05-operations.md` 与两份文档 |

## 10. 设计取舍与已知约束

| 决策 | 选择 | 理由 | 代价 / 约束 |
|---|---|---|---|
| 交付形态 | 单二进制 + embed | 部署只需一个文件 | 前端改动必须重编；`make build` 每次重建前端 |
| 数据库 | SQLite 单文件、WAL、单连接 | 零运维、便携 | 写入串行、吞吐有限、不支持多实例共享 |
| SQLite 驱动 | mattn + cgo + sqlite-vec 静态扩展 | 原生 vec0 KNN，向量存库内 | `CGO_ENABLED=1`、xgo 交叉编译、升级需 `sync-vec-headers` |
| 检索 | 向量 KNN + FTS5 trigram + RRF | 专有名词不被距离阈值误杀 | `sqlite_fts5` tag 全局统一；惰性删除需 DROP 重建 |
| 孤儿索引清理 | 按 owner 逐个 `os.Stat` 判「文件已不存在」，而非与本次遍历结果做差集 | `collect` 遇目录读取失败会跳过子树，差集会误删整棵仍存在文件的索引 | 只清真正孤儿；不可索引文件 / 排除目录 / 未跟随 symlink 的旧索引仍需 `ragclean` |
| 调度 | 手写 cron + 进程内 EventBus | 零依赖、纯函数易测、三层解耦 | 单实例、无持久化队列/重试、重启丢事件 |
| 事件分发 | 每 handler 独立 goroutine + panic recover | 发布方不被拖住、故障隔离 | ctx 不能绑定发布方生命周期 |
| 会话 | 无状态 token，`X-Org-Id` 传组织 | 无会话表、支持切换组织 | 不能单独吊销；每请求身份解析 |
| 路径标识 | 整数 id 存储 / 名称路径 | 目录可读、账号隔离 | 改名需同步迁移磁盘 |
| 任务同步 | 服务端 `revision` + 乐观锁 + 30s 轮询 | 增量写、多设备对账 | 1.3.0 起废弃 `PUT /api/tasks`，前后端须同版本 |
| 列表摘要化 | `content` 不下发；长正文 24 字 `contentPreview` + `GET /api/tasks/{id}` 详情 | 压缩已把重复键名吃掉，中文预览是高熵大头，缩短/省略才能降传输 | `PATCH` 必须实现「缺省保留」语义；短正文卡片无备注 |
| **对话与请求解耦** | 后台 run（`runCtx` 15min + `aiRunWriter` 镜像输出） | 断网/关面板不掐断 Agent 循环，结果可查 | 状态不跨进程重启；断连后写类工具跳过；15min 总超时 |
| **断连恢复** | `run_id` + 300ms 游标轮询 `/api/ai/runs/{id}?offset=` | 无需 WebSocket/推送，改动集中在一个 composable，多个会话可并行恢复 | 轮询上限 15min、本地 runId 30min 过期保护；静默断流需与 `[DONE]` 区分；刷新中断判为可恢复，SSE `error` 带 `business` 才是业务错误 |
| **编排 vs 改造 Agent** | 声明式纯数据 `Definition` + 独立 Runner（编排）；定时任务另给 `ai` target 加白名单驱动的非流式 Agent 循环 | 编排由模型自主规划多步且逐步可观测；定时侧复用同一套工具执行与预授权判定，对话侧 SSE Agent 循环零改动；借鉴 GitLab CI 逐步状态、GitHub Actions `uses`/`with`/插值 | Definition 由模型生成需校验；写步骤须 `allowWrite` 预授权；定时侧模型仅可见白名单工具、轮数由 maxRounds 控制 |
| **DAG 分层并行** | `needs` 缺省依赖前一步（默认顺序），显式 `needs` 拓扑分层 + 同层并发 4 | 保留旧定义的顺序语义，同时支持并行；`when`/`retry` 补条件与补偿 | 插值在启动 goroutine 前完成，层内不共享写；每层落一次全量快照 |
| **编排内联在任务里** | Definition 存 `jobs.target_json`（000027 删独立模板表） | 编排只是定时任务的一种可执行对象，AI 直接生成复杂流程，无需模板库与版本历史；调度不绑定业务对象，直调 / 定时共用同一 `runPipeline` | Definition 由模型生成需校验；任务删除需级联清规则 |
| **通用定时触发** | `cron_triggers_runner` + `TriggerHandler` 按 `target_type` 分发 | `schedule` 包零业务依赖，新增领域只需装配层注册 | `ClaimCronTrigger` CAS 租约（同分钟 + 长任务跨分钟防重）、15min 独立超时、无持久化队列 |
| **定时任务执行对象** | `jobs.target` 四类对象（ai / tool / interface / pipeline）归一化为 `Definition`，复用 `runPipeline`；cron 与启停归 `schedule_triggers` | 不为 schedule 写四套执行器，AI 工具 / 站内接口能力直接复用 | 写操作必须静态 `allowWrite`（`ai` 下白名单即预授权）；外部 MCP 仅白名单；`api/*` 限站内；`pipeline` 单次总超时 15min |
| **消息渲染共用** | PC/移动共用 `AiMessage.vue` + `aiChatKey` provide/inject | 消除两套消息模板分叉，审批/重新生成作用于正确会话 | 子组件依赖注入，不能独立调用 `useAIChat` |
| 编排执行器注入 | `internal/pipeline` 不依赖 HTTP/iris/db，`Executor` 由 server 注入 | 可独立单测、职责清晰 | `withToolContext` 需从 `ContextPool` 合成 iris.Context 预置身份 |
| 编排写授权 | 一次审批覆盖整条流程 + `allowWrite` 显式列出 | 不让模型在长流程里绕过确认 | 写步骤未预授权即失败；Definition 由模型生成需校验 |
| 工具表合成 | `pipelineTool()` 由 `allTools()` 运行时合成 | 规避包级变量初始化环（`aiTools → execRunPipeline → aiToolByName → aiTools`） | 工具表分两段，查询统一走 `aiToolByName` 合并表 |
| API 步骤 | 自签短期 token + 内部 `ServeHTTP` | 复用现有 handler 与鉴权语义 | 只能调站内 `/api/*`，不能外访 |
| AI 会话持久化 | 前端 UI 快照 JSON 存 `ai_sessions.messages` | 刷新/断网保住半截回复 | 服务端不理解消息语义；按「轮」预算裁剪 ≤28 条；快照 ≤256KB；后台 run 正文另按 300ms 增量落 `ai_runs.result` 供游标恢复 |
| MCP 接入 | 仅 stateless HTTP | 不引入会话生命周期与权限模型 | 不支持 stdio / 有状态 SSE / 重连 |
| 可用性 | RAG / FTS / embedding / judge / MCP 失败静默降级 | 对话主链路优先 | 检索不完整时用户无感，需查 `/api/ai/index-status` |
| 前端形态 | PC 与移动两套视图，共用业务层与 `AiMessage.vue` | 浏览优先、PC 零改动 | 两套视图需同步能力；`PC_TO_MOBILE` 未含 `/jobs` |
| 优雅关闭 | 无自定义信号处理，仅 `defer db.Close()` | job 为短扫描，中断无害 | 长请求/SSE 可能被截断；后台 run 重启不恢复 |

**其他已核实的实现现状（中性记录，非缺陷判断）**：

- `create_task` 是写操作但未设 `NeedApproval`，与系统提示「写操作先请求确认」表述不完全一致。
- AI job 幂等用 `last_run_at` 字符串比对（job 侧按 `schedule.timezone`、写回侧按进程本地时区），时区不一致时同分钟存在理论重跑窗口。
- `config.mergeConfig` 未合并 `Server.AllowSymlink`，该 YAML 项不生效，只能由 `ALLOW_SYMLINK` 开启。
- `DefaultConfig` 的默认 `routes` 仍是 3 个历史键，SPA 深链依赖 `config.yaml` 覆盖。
- 前端无「设置密码」UI；`api/auth.ts` 的 `setPassword` 无调用点，也未提供 `setupToken`/`oldPassword`。
- `vite.config.ts` 是**单入口**；`todo.html` 在 `embed.go` 注释、`isUIAsset` 白名单与 `config.yaml` 中属历史遗留。
- 根 `README.md` 的构建/发布章节已迁入 `04-build-and-release.md`；其余偏差见 [`README.md`](README.md#6-已知文档偏差清单)。

## 11. 代码索引

| 主题 | 入口 |
|---|---|
| 配置 / 启动 | `internal/config/config.go`、`cmd/workbench/main.go`（`run`）、`internal/server/server.go`（`New`/`App`） |
| 认证与沙箱 | `internal/server/auth.go`、`server.go`（`safeJoin`/`resolveUserPathSafe`）、`fsops.go` |
| 响应与错误码 | `internal/server/response.go`、`codes.go` |
| 数据层 | `internal/db/*.go`、`internal/db/migrations/*.sql` |
| AI / 后台 run | `internal/server/ai.go`（`handleAIChat`/`aiRunWriter`/`handleAIRuns*`）、`aitools.go`、`aiapproval.go`、`aitools_mcp.go`、`internal/db/ai_runs.go`（`splitRunResult`） |
| 编排 | `internal/pipeline/pipeline.go`、`internal/server/pipeline.go`（`runPipeline`）、`pipeline_http.go`、`schedule_triggers.go`、`aijob_target.go`、`internal/db/pipeline_runs.go`、`cron_triggers.go` |
| RAG | `internal/rag/*.go`、`internal/db/rag.go`、`internal/sqlitevec/vec.go` |
| 调度与通知 | `internal/schedule/*.go`（含 `triggers.go` 的 `NewTriggersJob`/`runCronTriggers`）、`internal/notify/*.go` |
| 前端 | `frontend/src/router/index.ts`、`lib/common.ts`、`api/ai.ts`、`api/pipelines.ts`、`api/scheduleTriggers.ts`、`composables/useAIChat.ts`、`components/ai/AiMessage.vue`、`components/pipeline/PipelineGraph.vue`、`views/AiJobsView.vue`、`composables/todoSync.ts` |
| 构建 | `Makefile`、`frontend/vite.config.ts`、`embed.go`（详见 [`04-build-and-release.md`](04-build-and-release.md)） |

## 12. 前端样式约定（Style Guide）

完整规范已独立成文：[`11-ui-design-system.md`](11-ui-design-system.md)（分层与令牌契约、基础组件清单、换肤机制、命名作用域、检查门禁、迁移路线）。本节只留速查；样式约定产生冲突时以 `11` 为准。

| 项 | 速查 |
|---|---|
| 分层 | 令牌（`styles/tokens/` + `styles/themes/<name>/`，目标结构）→ 基础组件（`components/ui/*`）→ 业务组件 → 页面；视觉值只允许出现在令牌 / 主题 / 皮肤层 |
| 加载顺序 | 现行：`style.css` → `todo.css` → `ai-chat.css` → `mobile.css` → `desktop.css`（M1 后改为 tokens → themes → base → 业务域） |
| 颜色 | 只用语义令牌；禁止 hex / 裸 rgb / 裸 `z-index` / `font-family` 字面量；语义固定：错误 `--dw-err`、成功 `--dw-ok`、提醒 `--dw-warn`、强调 `--dw-v`（新令牌名见 `11` §3.2） |
| 布局骨架 | 左右留白 `--dw-page-x`（26px）、主体上下 `--dw-page-y`（22px）、右栏 `--dw-page-rail`（340px）；控件高度标准 34 / 紧凑 26 / 标签 21；圆角标准 10 / 紧凑 8 / 标签全圆 |
| 弹层 | 弹窗用 `components/ui/ModalShell.vue`；抽屉用 `components/ui/DrawerShell.vue`；Teleport 内容用自有前缀（如 `.tdlg-*`） |
| 命名与作用域 | kebab-case + 已登记的页面前缀；**禁用 `.d-*`**；组件样式一律 `<style scoped>`；禁止页面重定义全局控件类；状态类后缀 `on` / `active` / `done` / `is-*` |
| 评审 | 新增 / 修改页面按 `11` §7.3 自检清单逐项核对 |
