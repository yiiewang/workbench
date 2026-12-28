# Capability 首批 seam（P1-S4）详细设计独立审查报告

## 首屏摘要（面向人）

- **一句话结论**：设计方向（`internal/capability` 零内部依赖 Registry + server 内默认 Provider 适配、首批迁移 fs/llm/mcp/notify/store、延后主 SSE 与 web）与现状调用链大体匹配；但核对真实源码后发现 **5 项 BLOCKING 设计缺陷**：`NotifyScope` 遗漏 `sendEmail` 实际使用的 `UserName`（会改变 `user.notify` 事件与邮件问候语）；FS Provider 声称 `&Server{}` 且 `cfg==nil` 时安全，却调用会解引用 `s.cfg` 的 `resolvePathUnder`/`fsWriteUnder`/`isHidden`，且 `pathfs.go`/`fsx.go` 不在设计文件边界；Store Provider 在装配时捕获 `*workspace.Service` 与现有 S3 测试的 `srvOn.workspaces = ...` 后置替换及 helper 的 `s.workspaces==nil` 短路冲突；LLM 契约未明确 `_thinking` 的优先级（实际它覆盖 gateway/全局配置，`aicompact`/`aimemory_extract`/`pet_memory`/`aipet` 依赖 `_thinking:false` 强制关思考）；FS `Search`/`Read`/`List` 的真实上下文、校验顺序、错误文案与输出 path 格式未完整落入契约（`aiToolRunCtx`、`s.rag==nil` 预检查、`read file failed`、`/` 前导等）。**整体结论 FAIL**，当前不建议进入实施，须修订设计后复审。
- **当前状态**：`DEL-150` 独立设计审查完成（仅静态只读核对；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；`DEL-149` V1 待修订，未改代码。
- **用户需要做什么**：要求设计者修订 `DEL-149` 为 V2（或修订版）：补齐 Notify `UserName`/ctx 语义与 `IsJob` 事实核对；明确 FS Provider 的 `cfg==nil` 路径策略/文件边界与完整行为契约；明确 Store Provider 动态读取或兼容 `s.workspaces` 替换；写清 LLM `_thinking` 优先级与 Payload 复制/修改规则；修正 FS/Search/Read/List 上下文与错误/输出契约；并补充对应测试断言后提交独立复审。阻断项关闭前不要进入实施。
- **关键要点**：
  1. **B-01（Notify）**：`internal/server/aitools.go:2050-2102` 的 `sendEmail` 在 `:2086` 使用 `currentUserName(ctx)` 填充 `schedule.UserNotifyEvent.UserName`；`internal/schedule/jobs.go:39` 说明其为信件式模板问候名，`internal/notify/email_letter.go:48` 实际渲染 `{{.UserName}}，你好！`；但设计 `§4.3:277-281` 的 `NotifyScope` 只有 OrgID/UserID/AllowWrite/IsJob，`:296` 的 `sendEmailFor(ctx context.Context, scope NotifyScope, ...)` 无法取得 `UserName`，丢失后用户收到的邮件问候语变化。另 `IsJob` 在当前 `sendEmail` 中完全未被读取（当前只读 `jobAllowWrite` 与 `source`），`:280` 的事实描述不成立；`execNotifyUser`/`execSendEmail` 的 `s.bus` 非空检查与 `sendEmail` 内无保护 `s.bus.Publish` 的边界也需说明。
  2. **B-02（FS `&Server{}`）**：设计 `§4.3:178-183` 让 `localFS.List/Read` 调用 `s.resolvePathUnder(scope.RootAbs, path)`、`Write` 调用 `s.fsWriteUnder`、并依赖 `s.isHidden`，同时承诺 `§4.3:183`、`§6:410` 的 `&Server{}`/`cfg==nil` 不 panic；但 `internal/server/pathfs.go:50-59` `isHidden` 直接遍历 `s.cfg.Server.Hidden`，`:159-179` `resolvePathUnder` 在 `:164` 解引用 `s.cfg.Server.AllowSymlink`，`:194-245` `ensureDirUnder` 在 `:199,214,227` 解引用 `s.cfg`，`internal/server/fsx.go:36-80` 的 `fsWriteUnder` 经 `ensureDirUnder` 同样会 panic；`§5.3:403-406` 文件边界不含 `pathfs.go`/`fsx.go`。仅靠 localFS 内部 `AllowSymlink`/`isHidden` 守卫无法实现设计承诺；需把 nil-guard 纳入修改边界，或明确 localFS 在 cfg nil 时返回何种安全错误/自实现路径校验。`buildCapabilityRegistry`（`§5.1:353-360`）对 `&Server{}` 默认 Provider（尤其 MCP 读 `s.cfg.AI.MCP.Servers`）也需显式 nil cfg 守卫。
  3. **B-03（Store 兼容/捕获）**：设计 `§4.3:327-328` 让默认 `workspace` Provider “包装 `*workspace.Service` / Store Provider 内部持有它”，并让 `workspace_artifacts.go` 的 helpers 改经 `s.capabilities().Store()`；但现有 S3 测试 `internal/server/workspace_artifacts_test.go:306-334` 在 `New` 之后执行 `srvOn.workspaces = workspace.NewService(failingWorkspaceStore{}, ...)`（`:308`）注入 failing Store，若 Provider 在 `newWithDeps` 时捕获旧 `*workspace.Service`，该后置替换不会生效，既有“failing Store 隔离”用例失去验证意义；同时现有 helper（`internal/server/workspace_artifacts.go:17,33,54,61,72,83,95`）先判断 `s.workspaces == nil`，若不改为判断 Provider/动态服务，fake Store 注入在禁用/未装配路径也无法到达 Provider。另 `workspaceListByTask` 当前返回 `[]workspace.Artifact`（`:94-106`），而 `Store.ListByTask` 返回 `[]StoreArtifact`（`§4.3:303-324`），转换方向/返回签名未明确。
  4. **B-04（LLM `_thinking`）**：设计 `§4.3:191` 称 `LLMRequest.Payload` 不含 thinking 覆盖，`:233-234` 只说处理 `payload["_thinking"]` 读取删除、应用 thinking（gateway 覆盖 > req.Thinking）；真实 `internal/server/aijob_agent.go:50-65` 的顺序是 `s.cfg.AI.Chat.Thinking` → `gw.Thinking` 覆盖 → `payload["_thinking"]` **再次覆盖**并删除。`aicompact.go:138-148`、`aimemory_extract.go:112-122`、`pet_memory.go:128-136`、`aipet.go:214-225` 显式传 `_thinking:false` 强制关闭思考（`agentOptions` 还会在 `aijob_agent.go:211-215` 注入 `_thinking`）；若按设计文字把 gateway/req 放在 `_thinking` 之后或忽略 `_thinking`，在全局/网关 `thinking=true` 时会让摘要/记忆整理/桌宠思考错误开启，属可复现行为回归。`LLMToolCall` 还缺少现有 `aiToolCall.Type` 字段的映射说明（`streamAIReader` 赋予 `"function"`）。
  5. **B-05（FS 行为契约）**：设计 `§4.3:179-182` 声称保持 `list_dir`/`read_file`/`write_file`/`search_files` 的错误文案与输出字段完全一致，但真实源码的若干契约未写入 Provider 边界：`execSearchFiles` 在 `aitools.go:962-975` 先检查 `s.rag==nil`、再校验 `query`，且以 `aiToolRunCtx(ctx)` 调 `s.rag.Search`；设计 `:182` 把 `s.rag==nil` 错误放进 Provider 却未说明工具是否移除预检查、也未说明调用 `Search` 时传 `aiToolRunCtx(ctx)` 还是 iris `ctx`（若传请求 ctx 会改变后台/断连语义，若保留 `s.rag==nil` 预检查则 fake FS 的 Search 永远到不了 Provider）。`execReadFile` 的 `"path is required"`（`:874-876`）、`"read file failed"`（`:903-906`）未在 `:180` 列出；`execListDir` 输出 `"path": path` 使用原始输入（`:841-845,867`），`execReadFile` 输出 `cleanRel` 带前导 `/`（`:877,918`），而 `FSListResult.Path`/`FSReadResult.Path`（`:151-162`）未明确前导 `/`/原输入语义；`FSEntry` 目录是否输出 `size` 亦未说明。
- **未决问题 / 风险**：MCP 设计 `:263` 声称“同名校验保留”，但当前 `initMCPTools`（`aitools_mcp.go:53-82`）只校验空 name/url，没有重名校验，Provider 以 serverName 建 map 会在重名时覆盖客户端；Notify `s.bus` nil/错误哨兵跨 capability 边界的替代语义；`&Server{}` 懒 Registry 每次新建 Provider；S4 仅首批 seam，尚未覆盖上游 P1 的 `runtime` capability/AgentRuntime 全量入口；T1~T8 需补对应断言。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-150` |
| Stage | `2026-12-28_capability-seams` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-28 |
| 文档类型 | `DESIGN_REVIEW` |
| 审查对象 | `DEL-149` Capability 首批 seam（P1-S4）详细设计 V1 |
| 前序决策 | `DEL-148` / `DEC-20261228-001`（设计启动/灵活模式；非设计批准） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer，未参与 P1-S4 设计、实施或决策；仅依据只读设计/治理文档、上游目标架构、S1/S2/S3 基线、现状源码与只读命令独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或实施授权。 |
| 本轮结论 | **FAIL**（5 项 BLOCKING：B-01~B-05；N-01~N-07 为 NON-BLOCKING） |

---

## 审查对象与版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-28_capability-seams/MANIFEST.md` | V1（`DEL-149` SUBMITTED、`DEL-150` 未登记） |
| 详细设计（受审） | `/data/workspace/workbench/.project-execution/stages/2026-12-28_capability-seams/design/DESIGN_CAPABILITY_SEAMS.md` | `DEL-149` V1 / SUBMITTED |
| 决策记录 | `/data/workspace/workbench/.project-execution/stages/2026-12-28_capability-seams/decisions/DECISION_RECORD_CAPABILITY_SEAMS_DESIGN_SCOPE.md` | `DEL-148` / `DEC-20261228-001` |
| 上游目标架构 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_dsh-architecture-design/design/DESIGN_WORKBENCH_TARGET_ARCHITECTURE.md` | `DEL-102` Part 4.5/6.4、Roadmap P1/§5 |
| 冻结基线 | `.../2026-12-25_core-foundation/baseline/`、`.../2026-12-25_execution-event-log/baseline/`、`.../2026-12-25_workspace-artifact/baseline/` | `BASELINE-*` 均已核对存在 |
| 源码基线 | git `HEAD` = `52080a4`；`git status --short` 仅见既有 `.project-execution` 治理改动/本阶段未跟踪目录，无本 Reviewer 修改 | 只读 |
| 重点核对源码 | `internal/server/{aitools.go,aitools_mcp.go,tool_registry.go,aijob_agent.go,ai.go,aichat.go,pipeline.go,workspace_artifacts.go,fsx.go,pathfs.go,upload.go,fsops.go,server.go,app.go}`、`internal/rag/service.go`、`internal/mcpclient/client.go`、`internal/workspace/{workspace.go,service.go}`、`internal/config/{config.go,config_test.go}`、`config.yaml`、`internal/notify/{email.go,email_letter.go}`、`internal/schedule/jobs.go`、测试 `aichat_test.go`/`workspace_artifacts_test.go`/`execution_shadow_test.go`/`aitools_mcp_test.go`/`aitools_test.go`/`aitools_email_test.go`/`aitools_notify_test.go` | 只读 |

---

## 方法与限制

1. **静态核对**：逐节阅读 `DEL-149` V1，逐项比对 `DEL-102` Part 4.5/6.4/P1 Roadmap 与现状源码函数/调用链/错误文案/测试；重点追踪 FS、LLM、MCP、Notify、Store 与 Server 装配的真实实现。
2. **只读命令**：仅使用 `git status --short`、`git rev-parse --short HEAD`、`ls`、`grep`、`sed`/`head` 等只读命令；未运行测试/构建（设计未实施），未修改任何文件。设计 V1 未改代码，故无源码 diff 可审。
3. **限制**：未验证未来实现运行时行为；未启动临时二进制；结论针对 V1 设计文本的正确性、可实现性、行为等价/安全性/边界与测试可验证性。

---

## 事实核对与通过项（设计可成立部分）

1. **Registry 方向**：`internal/capability` 仅接口/Registry/错误/DTO（`§4.1-4.3:73-176`），无不依赖 `iris`/`db`/`config` 类型；默认 Provider 放 `internal/server` 不会形成 `capability`→server 的反向依赖，符合上游 Part 4.5/6.4 的“定义/Provider/Consumer”分层方向；`Server.caps` + `capabilities()` 懒构建思路可行（但需修 B-02 的 cfg nil 细节）。
2. **迁移范围**：无新迁移/DB/路由/前端/依赖；不改 `internal/pipeline`/`internal/events`/`internal/workspace`/`internal/db`/`internal/mcpclient`/旧表；E2E schema 摘要不变（当前 schema=33）表述正确。
3. **LLM 调用图事实基本准确**：真实 `aiChatRound`（`aijob_agent.go:50-95`）的 `_thinking`/`chat_template_kwargs`/headers（`:73-80`）/`aiClient.Do`/`streamAIReader`/错误文案（`:86-92`）与设计 `§4.3:232-239` 主干一致；调用方 `aiChatCompletion*`/`aiChatAgentWith`/`execPipelineLLM`/`aiChatOnce`/`aiChatRefine`/`aimemory_extract`/`mail_advice`/`email_format`/`aicompact`/`aipet`/`pet_memory`/`pet_reactor` 均经 `aiChatRound`；主 SSE `handleAIChat`（`aichat.go:194` 等）与 `streamAIChatRefine`（`aichat.go:613-639`）直接构造请求，设计将其列非目标属实（“覆盖”清单本身准确，唯 B-04 的 `_thinking` 契约不够精确）。
4. **MCP 主体与 `mcpclient` 匹配**：`mcpclient.Tool`（`client.go:30-40`）字段 Name/Description/InputSchema/Annotations(ReadOnlyHint) 可完整映射 `capability.MCPTool`；`initMCPTools`（`aitools_mcp.go:53-82`）的 10s 超时、不可达 warn 跳过、`mcpToolName`、`[MCP: name] ` 描述、`mcpToolNeedsApproval`、nil schema 归一与 `mcpToolExec` 的 `{"result":text}`/`{"error":err.Error()}`、`ctx.Request().Context()` 语义均与设计 `§4.3:263-265` 一致（重名问题见 N-01）。
5. **Store 方法签名匹配**：`workspace.Service` 的 `RecordWrite`/`MovePath`/`DeletePath`/`RenameTaskRefs`/`ListByTask`（`workspace/service.go:92,154,175,189,275`）与设计 `Store` 方法语义对齐，`WriteObservation` 字段（`service.go:20-28`）与 `StoreWriteRequest`（设计 `:312-319`）一致；`workspace.Service` 已禁用时方法整体 nil-safe（`service.go:37-41` 等）。
6. **配置风格**：`Config` 的既有 `ExecutionLog`/`WorkspaceArtifacts` 指针开关与 `mergeConfig` 模式（`config.go:18-46,705-719`）说明 `CapabilitiesConfig` + 非空覆盖 + `ResolvedCapabilities` 可行；`config.yaml` 已有 env 展开段，新增注释段风格一致。
7. **测试范围识别**：T1~T8 覆盖 Registry、FS/MCP/Notify/LLM/Store 默认与 fake、config/装配、回归/E2E；`TestReadFileWindow`/write_file/email notify 等现有回归路径存在，但需补下列设计级断言（见 N-03）。

---

## 发现清单

### BLOCKING

#### B-01 — Notify `NotifyScope` 丢失 `sendEmail` 实际依赖的 `UserName`，且 `IsJob` 与现状不符

- **级别**：BLOCKING（具体正确性/行为等价；直接改变已发布通知事件与邮件内容）
- **证据**：
  - 设计 `§4.3:277-281` 定义 `NotifyScope{OrgID,UserID int64; AllowWrite []string; IsJob bool}`；`:296` 定义 `sendEmailFor(ctx context.Context, scope NotifyScope, subject, body, to string, cc []string, source string)`；`:298` 仅提醒核对 `userFeatureEnabled` 等“仅取 org/user/uid”的 iris 依赖。
  - 现状 `internal/server/aitools.go:2050-2102` `sendEmail`：`s.userFeatureEnabled(ctx, uid, oid, db.FeatureTaskEmail)` `:2055`、`s.db.GetUserEmail(ctx, uid)` `:2058`、`allowWrite` 从 `ctx.Values().Get("jobAllowWrite")` `:2062-2065`、`s.bus.Publish(context.Background(), schedule.Event{Payload: schedule.UserNotifyEvent{..., UserName: currentUserName(ctx), Source: "tool." + source}})` `:2082-2088`；`currentUserName`（`auth.go:221-227`）从 iris ctx Values 取 `"userName"`，不是 `scope` 字段。
  - `internal/schedule/jobs.go:39`：`UserName string // 信件式模板的问候名；空则降级为「你好！」`；`internal/notify/email_letter.go:48` 的模板实际按 `.UserName` 渲染问候语。
  - `sendEmail` 中不存在对 `IsJob` 的任何读取；现有区分来自 `source` 与 `jobAllowWrite`，设计 `:280` 对 `IsJob` 的事实描述不正确。
  - 另 `execNotifyUser`（`:1993`）已在调用前检查 `s.bus == nil`（`:1963-1965`），`execSendEmail` 同样（`:2010-2012`），而 `sendEmail` 自身 `:2082` 未判 `s.bus`；由 Provider 直接 `Send` 的调用契约未包含该前置条件（T4 fake 注入也可能在 `s.bus` nil 时被工具提前拒绝而到不了 fake）。
- **影响**：按设计抽取 `sendEmailFor` 后，HTTP/chat 发送路径的 `user.notify` 事件 `UserName` 变为空（或需额外 DB 查询导致与 auth ctx 的名称来源不同），通知邮件模板从“艺，你好！”降级为“你好！”；`NotifyScope` 设计无法做到 `§6:412` 声称的“语义不变”。`IsJob` 作为未使用字段会误导实现/测试；`s.bus` nil 在 Provider 层存在 panic 风险。
- **建议**：在 `NotifyScope` 增加 `UserName string`（或明确由 `Scope`/Provider 通过同一名称来源解析并说明与 `currentUserName(ctx)` 等价），并在 `execNotifyUser`/`execSendEmail` 构造 scope 时从 iris ctx 取 `currentUserName(ctx)`；明确 `Send` 传入的 `ctx` 是 `aiToolRunCtx(ctx)`/请求 ctx（`GetUserEmail` 取消语义）；删除或定义 `IsJob` 的真实用途；`sendEmailFor` 入口或 `Send` 对 `s.bus==nil` 做保守处理并让 T4 断言事件 `UserName`/`UserName` 为空时的降级、fake Notify 不触碰 SMTP/bus 且工具仍写站内信/审计。补对应测试（现有 `aitools_notify_test.go` 未设置/断言 `userName`/`UserName`，无法发现该回归）。

#### B-02 — FS Provider 的 `&Server{}`/`cfg==nil` 安全承诺无法在现有方法与文件边界内实现

- **级别**：BLOCKING（可实现性/兼容/测试安全）
- **证据**：
  - 设计 `§4.3:179` `localFS.List` 调 `s.resolvePathUnder(scope.RootAbs, path)`；`:180` `Read` 同；`:181` `Write` 调 `s.fsWriteUnder(scope.RootAbs, path, content, maxBytes)`；`:179` 还调用 `s.isHidden`；`:183` 声称 “`s.cfg == nil` 防御：`&Server{}` 且 cfg nil 时 `localFS` 的 `AllowSymlink` 取零值 false、`isHidden` 遍历 `cfg.Server.Hidden` 需守卫 nil（`if s.cfg != nil`），保持测试不 panic”；`§6:410` 再承诺 “`&Server{}` 下 `cfg==nil` 防 panic 且安全默认（不允许符号链接、无 hidden 配置）”；T7 `:427` 要求 `&Server{}`（caps nil）调用 `capabilities()` 不 panic 且默认 Provider 可用。
  - 现状 `internal/server/pathfs.go:50-59` `isHidden` 直接 `for _, pattern := range s.cfg.Server.Hidden`；`:159-179` `resolvePathUnder` 在 `:164` `if s.cfg.Server.AllowSymlink`；`:194-245` `ensureDirUnder` 在 `:199`、`:214`、`:227` 多处解引用 `s.cfg`；`internal/server/fsx.go:36-80` 的 `fsWriteUnder` 在 `:61` 调用 `s.ensureDirUnder`。因此 `&Server{}` 下只要 localFS 调上述任一方法就会在 `s.cfg` nil 上 panic；仅在 localFS 内判断 `AllowSymlink`/`isHidden` 无法阻止 `resolvePathUnder`/`fsWriteUnder` 内部解引用。
  - 设计 `§5.3:403-406` 的“新增/修改文件边界”没有列出 `internal/server/pathfs.go` 或 `internal/server/fsx.go`（修改文件清单只列 `aitools.go`、`aitools_mcp.go`、`aijob_agent.go`、`workspace_artifacts.go`、`server.go`、`app.go` 等）；按当前边界无法修改这些方法做 nil guard。
  - 此外 `§5.1:353-360` 对 `&Server{}` 的 `caps==nil` 走“按默认名构造临时 Registry”时，默认 MCP Provider 需从 `s.cfg.AI.MCP.Servers` 构造客户端、Store Provider 需 `s.workspaces`，设计未明确所有默认 Provider 构造器对 `s.cfg==nil`/`s.workspaces==nil` 的守卫顺序（`s.cfg.Capabilities` 读取本身也会 nil 指针）。
- **影响**：T7 要求“`&Server{}` caps nil 不 panic 且默认 Provider 可用”，但按设计写法的 localFS 在实际调用 `List/Read/Write` 时必然 panic；若为了规避 panic 修改 `pathfs.go`/`fsx.go` 又违反设计文件边界。无法确定实现应复制路径安全逻辑（导致行为/安全漂移）还是扩大修改边界，属于实施前必须解决的设计矛盾。
- **建议**：二选一并写清：（a）将 `pathfs.go`/`fsx.go` 纳入修改边界，为 `isHidden`/`resolvePathUnder`/`ensureDirUnder`/`fsWriteUnder` 增加 `cfg==nil` 安全默认（等同于 `AllowSymlink=false`、无 hidden）并保持非 nil cfg 行为不变；或（b）明确 localFS 在 `s.cfg==nil` 时的行为（例如 List/Read/Write 返回空/错误，不调用这些 helper），并明确与“默认 Provider 可用”的测试断言；同时为 `buildCapabilityRegistry`/各默认 Provider 构造器补 `s==nil`/`s.cfg==nil` 守卫和 T2/T7 用例。

#### B-03 — Store Provider 捕获 `*workspace.Service` 与现有 S3 测试/helper 短路不兼容，fake 注入路径不明确

- **级别**：BLOCKING（兼容/可替换性/验收）
- **证据**：
  - 设计 `§4.3:327-328`：默认 `workspace` Provider “包装 `*workspace.Service`（`newWithDeps` 在 `workspace_artifacts.enabled` 为真时创建并注入；禁用时 Service 为 nil，Provider 方法返回 nil/空）”；“`s.workspaces` 字段保留（构造/兼容与现有测试断言 `srvOff.workspaces==nil`），Store Provider 内部持有它；helpers 改为通过 `s.capabilities().Store()` 调用”。`§5.1:357` 规定 `newWithDeps` 构造 Registry 时注册默认 Provider（即启动时捕获当前 `srv.workspaces`）。
  - 现有 S3 测试 `internal/server/workspace_artifacts_test.go:306-334` 在 `newExecutionShadowTestServer` 创建 server（`caps` 已按 `srv.workspaces` 注册）之后，于 `:308` 执行 `srvOn.workspaces = workspace.NewService(failingWorkspaceStore{}, failingWorkspaceStore{}, true)`；若 Provider 按设计“包装/持有 `*workspace.Service`”取的是旧指针，则后续 `workspaceRecordWrite`/`MovePath`/`RenameTaskRefs` 调用的仍是原真实 Service，failing Store 不再生效；该测试虽可能仍因文件写入成功而通过，却不再验证“failing Store 隔离”，T6 要求“S3 全部测试在默认 Provider 下通过”失去实际意义。
  - 现状 helpers `internal/server/workspace_artifacts.go:17,33,54,61,72,83,95` 都先 `if s == nil || s.workspaces == nil { return }`；若 S4 保持这些早退，则当 `s.workspaces==nil`（禁用/字面量）时只靠 `s.capabilities().Store()` 注入 fake 也永远不会被调用（T6 的 fake Store 注入在禁用/nil 场景不可行）；若改判断 Provider，则必须保证默认 Store Provider 包装 nil Service 的方法正确 no-op 并把 `ErrDisabled` 映射为空（`workspace.Service.ListByTask` 对 nil receiver 返回 `ErrDisabled`，见 `internal/workspace/service.go:275` 起及 `Enabled` `:41`）。
  - 设计 `Store.ListByTask` 返回 `[]capability.StoreArtifact`（`:309,320-324`），而现有 helper `workspaceListByTask` 返回 `[]workspace.Artifact`（`internal/server/workspace_artifacts.go:94-106`）；设计 `:327` 的“`StoreArtifact` 转 `workspace.Artifact`（只暴露 server helpers 实际使用的字段）”转换方向/函数签名未明确，现有测试 `workspace_artifacts_test.go:173,191,234` 依赖该 helper。
- **影响**：按设计字面实现会改变既有测试中 `srvOn.workspaces` 替换的语义，导致 failing Store 回归用例失效/未被真正覆盖；helper 的 nil-safe 判定与 Provider fake 注入互斥，T6“fake Store 注入后 helpers 走 fake”在禁用/未装配路径不可验证；方法返回类型不明确会使实施需要自行决定是否改 helper 签名/现有测试。
- **建议**：让默认 Store Provider 持有 `*Server` 或 `func() *workspace.Service`，调用时动态读取 `s.workspaces`（这样既兼容 New 后替换字段的既有测试，也兼容 `workspace_artifacts.enabled=false` 的 nil 服务）；或明确要求现有测试改为替换 `caps` 并同步修改测试/文档（但不能声称既有测试原样覆盖 failing Store）。helpers 改为先取 `store := s.capabilities().Store()`，仅当 `store==nil` 早退，Provider 内部对 nil `workspace.Service` 返回 nil/空（List 将 `ErrDisabled` 归一为空）；明确 `workspaceListByTask` 返回 `[]StoreArtifact` 还是内部转换回 `[]workspace.Artifact`，补 disabled/fake 两路径测试。

#### B-04 — LLM 契约未定义 `_thinking` 的覆盖优先级，可能导致强制关闭 thinking 失效

- **级别**：BLOCKING（具体正确性/行为等价）
- **证据**：
  - 设计 `§4.3:191-192` 定义 `LLMRequest.Payload` “不含 model/stream/stream_options/thinking 覆盖，由 Provider 按现有 aiChatRound 规则补齐”，并称 Provider 不得修改调用方在 `req.Gateway` 之外关心的状态；`:233-234` 写“处理 `payload["_thinking"]`（读取后删除，不转发非 OpenAI 字段）；应用 `thinking`（gateway 覆盖 > req.Thinking；为 true 时 `payload["chat_template_kwargs"]=map{"thinking":true}`）”，未说明 `_thinking` 相对 `gateway/req.Thinking` 的优先级。
  - 现状 `internal/server/aijob_agent.go:50-65` 的实际顺序为：`thinking := s.cfg.AI.Chat.Thinking`（`:51`）→ `if gw.Thinking != nil { thinking=*gw.Thinking }`（`:52-54`）→ `if v, ok := payload["_thinking"]; ok { if b, ok := v.(bool); ok { thinking=b }; delete(payload, "_thinking") }`（`:57-61`）→ 仅 `thinking==true` 写入 `chat_template_kwargs`（`:63-65`）。因此 `_thinking` 是**最高优先级**且会从调用方 payload map 删除。
  - 多个现有调用方依赖该优先级在全局/网关开启 thinking 时强制关闭：`internal/server/aicompact.go:138-148`（`"_thinking": false`）、`aimemory_extract.go:112-122`（`"_thinking": false`）、`pet_memory.go:128-136`（`"_thinking": false`）、`aipet.go:214-225`（`"_thinking": false`）；`aijob_agent.go:211-215` 的 agent loop 也会注入 `payload["_thinking"] = *opt.Thinking`。
  - 设计 `:191` 的“Payload 不含 thinking 覆盖”与上述真实调用方（均在 payload 放 `_thinking`）直接矛盾；若实现者按 `:234` 先应用 gateway/req 再处理/不处理 `_thinking`，会导致 compact/记忆整理/桌宠请求意外开启 thinking。另 `LLMResponse.ToolCalls` 只有 `ID/Name/Arguments`（`:213-216`），而现状 `aiToolCall` 带 `Type: "function"`（`ai.go`/`aijob_agent.go:90`），设计未写 `aiChatRound` 转换时的 `Type` 填充。
- **影响**：`aicompact`、记忆抽取、桌宠 think、agent 强制关闭思考的行为取决于未定义顺序；全局 `ai.chat.thinking: true` 或网关 `thinking: true` 时可能出现 token 超限/超时/输出为空；`Payload` 契约关于修改 caller map 的规则自相矛盾，实现可能复制 map（改变 `_thinking` 删除可见性）或直接改 map（违反“不得修改调用方状态”）。
- **建议**：在 `§4.3` 明确逐行顺序：`thinking = req.Thinking`（来自 `cfg.AI.Chat.Thinking`）→ `gw.Thinking != nil` 覆盖 → `payload["_thinking"]` 若为 bool 则覆盖并删除（不转发），然后仅 true 设置 `chat_template_kwargs`；说明是否克隆 payload（推荐克隆以避免改变 caller map，但要明确所有调用方不依赖删除副作用），补 `Type: "function"` 映射规则；T5 增加“全局/网关 thinking=true + `_thinking:false` 时请求体无 `chat_template_kwargs`、无 `_thinking`”及 compact/memory/pet 或至少 `aiChatRound` 直接用例，并覆盖 headers/error/empty response。

#### B-05 — FS `Search`/`Read`/`List` 的真实上下文、检查顺序与错误/输出字段未完整落入契约

- **级别**：BLOCKING（行为等价/可验证性）
- **证据**：
  - `Search`：设计 `§4.3:182` 将 `s.rag == nil → 明确错误` 写在默认 Provider；现状 `internal/server/aitools.go:962-998` 在工具入口先 `s.rag == nil`（`:963-965`）再校验 `query`（`:966-970`）、`topK`（`:971-974`），最后以 **`aiToolRunCtx(ctx)`** 调 `s.rag.Search`（`:975`），失败返回 `"search failed: " + err.Error()`（`:976-978`）。设计未说明：工具是否移除 `s.rag==nil` 预检查（若保留，`s.rag==nil` 时 fake FS 的 Search 永远到不了 Provider，T2 的 fake Search 测试不成立）；`FS.Search(ctx,...)` 传 `aiToolRunCtx(ctx)` 还是 iris `ctx`（后者会随请求断开/取消，改变 chat/pipeline 后台检索语义）；query/topK 校验与 Provider 错误的先后/文案。
  - `Read`：`execReadFile` 的错误还包括 `"path is required"`（`aitools.go:874-876`）与 `"read file failed"`（`:903-906`），`FSReadResult` 设计 `:180` 只列 file not found/目录/offset/二进制，未列这两项；`execReadFile` 输出 `path: cleanRel` 带前导 `/`（`:877,917-918`），而 `FSReadResult.Path` 仅注释“规范化相对路径”（`:156-157`）未明确是否带前导 `/`。
  - `List`：`execListDir` 输出 `"path": path` 使用工具入参原值（`aitools.go:841-845,867`；空串转为 `/`，`"notes"` 保持 `"notes"`），目录条目仅 `{"name","isDir"}`、文件才带 `size`（`:859-864`）；设计 `FSListResult.Path`（`:151-152`）与 `FSEntry`（`:146-150`）未说明 Provider 应返回原输入还是 cleanRel、目录是否输出 size、错误 `"invalid path"`/`"read dir failed: ..."` 之外的空/缺参行为。
  - 设计 `§4.3:179-181` 同时提到 `isHidden`/`resolvePathUnder`/`fsWriteUnder` 与 `s.cfg` nil 守卫，和 B-02 的 nil 路径问题相互牵连；fake FS 注入时 `execWriteFile` 仍会走 RAG 写钩子与 `workspaceRecordToolWrite`（`aitools.go:2245-2250`），设计未说明 fake 测试如何隔离这些真实副作用。
- **影响**：T2 要求“默认 Provider 与现有工具用例输出完全一致”以及 fake FS 生效，但上述上下文/错误优先级/输出格式没有精确契约；实现者按设计直觉把 `s.rag==nil` 留在工具、传请求 ctx、返回 cleanRel/目录 size 或省略 `read file failed` 都会造成可见输出/取消语义/测试失败；无法凭设计判定实现是否符合行为等价。
- **建议**：在 `§4.3 FS`/`§5.3` 明确：`execSearchFiles` 删除 `s.rag==nil` 预检查（或说明 fake Provider 可覆盖）、`Search` 接收 `aiToolRunCtx(ctx)`、错误映射（`RAG...`/`query is required`/`search failed:`）与 500 rune 截断归属；`Read` 完整错误表（含 `path is required`/`read file failed`）及 `FSReadResult.Path` 前导 `/` 规则；`List` `Path` 原输入/clean 规则、目录/文件字段与错误文案；明确 fake FS 下 RAG/artifact 钩子行为并在 T2 添加逐字段对比测试（含空 path、hidden、binary、offset 越界/续读、symlink/`..`、`s.rag` nil/enabled、fake Search/Write）。

---

### NON-BLOCKING

#### N-01 — MCP “同名校验保留”与现状不符；Provider 以 serverName 建 map 存在覆盖风险

- **证据**：设计 `§4.3:263` 称“同名校验保留”；现状 `internal/server/aitools_mcp.go:53-82` 只检查 `cfg.Name == "" || cfg.URL == ""`（`:55-57`），没有重名校验；每个配置项 `mcpclient.New` 独立客户端并逐个 append 工具。按设计 Provider 用 `map[serverName]*mcpclient.Client` 时，重名配置会覆盖前一个客户端，`initMCPTools` 两次 `ListTools(ctx, cfg.Name)` 都调用最后客户端，与现状行为不同。
- **建议**：明确选择“拒绝重名（`ai.mcp.servers: duplicate name` 启动错误）”或 Provider 按索引/配置 key 保留多个客户端；若增加校验，需在设计/测试/错误文案中明确。当前属配置边缘，不单独阻断主流程，但应修正事实表述。

#### N-02 — Notify 跨 capability 错误哨兵与 `s.bus` nil 边界

- **证据**：`errNoUserEmail`/`errTaskEmailDisabled` 定义在 `internal/server/aitools.go:2037-2041`，工具 `errors.Is` 分支在 `:1994-2002`、`:2024-2026`；`internal/capability` 零内部依赖，`Notify` 接口不能引用 server 错误。若 future/fake Notify Provider 返回自定义错误，工具无法进入“仅站内信/跳过邮件”分支；设计 `§4.3:297` 只保留默认 Provider 的哨兵行为。另 `sendEmail` 的 `s.bus.Publish` 未判 nil（`:2082`），工具入口 `execNotifyUser`/`execSendEmail` 已判 `s.bus`（`:1963`、`:2010`），Provider `Send` 的直接调用者不在该保护内。
- **建议**：在 `capability` 包定义/导出 Notify 错误哨兵（或明确 Provider 契约要求返回哪些错误语义），或改由工具通过结果字段区分；明确 `sendEmailFor`/`Notify.Send` 对 `s.bus==nil` 的处理，避免 panic；T4 覆盖 fake provider 与默认 provider 两条路径。

#### N-03 — 测试 T1~T8 需补关键断言/夹具

- **证据/缺口**：
  - T2：现有 FS 测试主要覆盖 `readFileWindow` 与 `execWriteFile`（`aitools_test.go:341-444`），缺少 `list_dir`/`read_file`/`search_files` 工具级逐字段对比（错误文案、前导 `/`、hidden、symlink、RAG 关闭/启用、fake FS 的 Search/Write 不触真实磁盘）；需按 B-05 补。
  - T3：需覆盖 `initMCPTools` 缺 name/url、不可达跳过、readOnly/annotation 审批、fake MCP `ListTools`/`Call` 不触碰 HTTP、重名配置（N-01）；现有 `aitools_mcp_test.go` 只测 `mcpToolName`/`mcpToolNeedsApproval`/静态 `mcpTools` 合并。
  - T4：fake Notify 测试需设置 `s.bus`（否则工具先返回 `event bus not available`）并断言 `NotifyRequest` 的 `Scope.AllowWrite/UserName`、默认 Provider 的 `UserNotifyEvent.UserName`、CC 限制/拒绝整封不发布事件（现有 `aitools_email_test.go` 覆盖了默认 CC/事件但未断言 `UserName`）。
  - T5：需增加 `_thinking` 优先级、payload 不泄漏 `_thinking`、fake LLM 不访问上游、`aiChatCompletionStream`/agent loop/compact/memory/pet 至少回归；明确主 SSE 不迁移的回归保护（现有 `aichat_test` 仍通过）。
  - T6：需按 B-03 处理 `srvOn.workspaces` 动态替换/或改测试为替换 `caps`；增加 Store disabled/fake ListByTask 空返回、`workspaceListByTask` 返回类型断言；保留现有 S3 全部测试。
  - T7：增加 `&Server{}` 下 `capabilities().FS().List/Search` 等路径不 panic 的明确期望（若按 B-02 选择返回错误/安全默认，要写清），以及 `config.yaml` 解析/`ResolvedCapabilities`/非法 provider 错误前缀（`init capabilities:`）测试；`newWithDeps` 部分初始化失败清理无资源要求。
  - T8：命令覆盖 `internal/capability`、`go test -race`、build/vet/smoke；无新迁移 schema=33 正确。

#### N-04 — Registry/配置实现细节

- **证据**：`Registry.Register(capName, providerName string, impl any)`（`§4.2:112-125`）只检查 `impl == nil`；Go 中 typed nil 接口（如 `var f *localFS=nil; Register("fs","local",f)`）`impl != nil` 但类型断言得到非 nil interface 持有 nil 指针，后续调用会 panic；建议用 reflect/typed nil 检查或用泛型/构造函数约束，或在设计说明 `impl` 必须非 typed nil。`NewRegistry` 是必需入口，零值 `Registry{}` 未说明；`ErrNotRegistered` 已定义但 getter 返回 nil 不返回该错误，文档需明确。
- **证据**：`s.capabilities()`（`§5.1:358-361`）对 `s.caps==nil` 每次返回新临时 Registry；`&Server{}`/测试中 `fs` Provider 绑定 `s`、`mcp` Provider 会从 `s.cfg` 重建客户端 map；建议明确该懒路径只用于兼容/测试、不持有持久资源，并为 `s==nil`/`s.cfg==nil`/`s.workspaces==nil` 提供统一构造守卫（见 B-02）。
- **建议**：补 typed nil/零值/构造失败测试，明确 `buildCapabilityRegistry` 对 nil cfg/部分 cfg 的行为。

#### N-05 — FS 路径/安全细节与 `FSScope` 字段的补充说明

- **证据/说明**：`FSScope`（`§4.3:141-144`）只含 `OrgID/UserID/RootAbs`；`localFS` 绑定 `*Server` 读取 `s.cfg` 的 `AllowSymlink`/`Hidden`，fake Provider 只依赖 scope（符合设计），但设计未说明 `RootAbs` 为空、`s.userRoot(ctx)` 创建目录失败、`AllowSymlink=true` 时 `resolvePathUnder` 返回逻辑路径的既有语义如何保持；`FS` Provider 不得成为新的路径授权入口，`List/Read/Write` 都须使用 `RootAbs` 而非全局 root。另 `Search` 的 `s.rag` 绑定 `*Server` 使 fake `FS.Search` 与真实 `s.rag` 解耦，需在 T2 明确。
- **建议**：明确 `FSScope.RootAbs` 的来源/空值错误、`AllowSymlink`/hidden 配置归属，并确保 fake FS 不读真实 `s.rag`/`s.userRoot` 以验证可替换性。

#### N-06 — Notify/LLM/MCP Provider 命名与可替换性语言需收紧

- **证据**：`Notify` `Source` 与 `schedule.UserNotifyEvent.Source` 的 `"tool."+source` 组装仍在 `sendEmailFor`，Provider 返回 `NotifyResult` 不含 channel/审计结果；设计 `§3:65`、`§4.3:273` 声称“换 Provider 即换能力”，但工具层仍依赖 server 私有错误哨兵（N-02）、FS 依赖 server 的 hidden/安全 helper（B-02）、Store 依赖 `s.workspaces`（B-03）、LLM 依赖 server `aiClient`/`normalizeAIEndpoint`/`aiMessage` 类型（实现仍在 server）；建议在文档明确“接口可替换”的边界是行为/测试替换，不是外部独立包无 server 依赖实现，避免高估可替换性。
- **建议**：在 `§3`/验收标准补“Provider 可替换性验证范围”与 fake 注入位置（通过 `Server.caps` 注入）；若要外部 Provider，需把这些辅助契约上移到 capability 包或定义清晰接口。

#### N-07 — S4 范围与上游 P1 Roadmap 的关系

- **证据**：`DEL-102` Part 4.5 `:168` 与 P1 Roadmap `:475-489` 将 `internal/capability` 首批列为 `fs/llm/web/mcp/store/notify` + `runtime`，且 P1 整体验收要求“所有 AI 入口（chat/pet/job/pipeline llm/mail advice）只通过 AgentRuntime/capability 执行”；本设计 `§1.2:38-46`、`§5.3` 明确不迁移 `runtime` capability、`internal/agent`、主对话 SSE/`streamAIChatRefine`、web 消费者，仅迁移非主 SSE 的 `aiChatRound` 等。作为 S4 首个 seam 切片是合理渐进拆分且设计已如实声明；但不得将 S4 验收等同于 P1 全部验收，且上游“runtime 首批”在 S4 无接口槽位，建议在 Manifest/验收中明确 S4 是 P1 子集及 S5 后续项。
- **建议**：在 `MANIFEST`/设计验收标准注明 “S4 仅 Capability 首批 seam，不满足 P1 全量入口/AgentRuntime 验收”；若用户期望 S4 覆盖 runtime，应补 `Runtime` 接口/Provider 或明确改期；否则保持现状并在后续阶段跟踪。

---

## 结论与是否可进入实施

- **整体结论**：**FAIL**（5 项 BLOCKING：B-01~B-05；N-01~N-07 为 NON-BLOCKING）。
  - **B-01**：`NotifyScope` 缺失 `UserName`（`sendEmail` `aitools.go:2086` 与邮件模板实际使用），且 `IsJob` 与现状不符，抽取后事件/问候语语义会变、`s.bus` nil 边界未闭合。
  - **B-02**：localFS 调用 `resolvePathUnder`/`fsWriteUnder`/`isHidden` 会解引用 `s.cfg`，`pathfs.go`/`fsx.go` 又不在修改边界，`&Server{}` cfg=nil 承诺与文件边界矛盾。
  - **B-03**：Store Provider 静态持有 `*workspace.Service` 与现有 S3 测试 `srvOn.workspaces = ...` 后置替换/helper `s.workspaces==nil` 短路冲突，fake/禁用路径不明确。
  - **B-04**：LLM `_thinking` 优先级（`_thinking` 覆盖 gateway/全局）及 payload 复制/修改契约未定义，compact/memory/pet 强制关思考有回归风险。
  - **B-05**：FS `Search`/`Read`/`List` 的真实 `aiToolRunCtx` 上下文、`s.rag==nil`/query 校验顺序、完整错误文案及 path/entries 输出字段未落入 Provider 契约。
- **是否可进入实施**：**否（当前不可进入）**。建议设计者将 `DEL-149` 修订为 V2：补齐 B-01~B-05 的接口字段/行为契约/文件边界与 Store 动态读取方案，完善 N-01~N-07 的说明与 T1~T8 断言后重新提交独立设计审查；阻断项关闭前不要进入实施。**本审查结论不代表用户批准、验收或实施授权**。
- **声明**：本次仅静态审查与只读命令（`git status`/`git rev-parse`/`ls`/`grep`/`sed`/`head`），未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件 `DESIGN_REVIEW_CAPABILITY_SEAMS.md`。`MANIFEST` V1 尚未登记 `DEL-150`，由 Maintainer 后续按治理流程更新（本次未修改）。
