# Changelog

本项目的所有显著变更记录在此文件中。
格式基于 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/)，版本号遵循 [SemVer](https://semver.org/)。

## [Unreleased]

### Changed

- **AI Builder 工作流草案（P3-2c，无迁移）**
  - `internal/builder` 抽出两条通道共用的修复循环 `run`（每轮 Generate → `ExtractJSON` → parse，成功返回去围栏 JSON）；`Build`（业务定义）行为与签名不变，`Request` 新增 `Tools []ToolBrief`
  - 新增 `BuildWorkflow`：`ParseWorkflowDefinition` 严格解码（拒绝结构体未知字段、尾随数据、>64KiB、空 steps、非空 `allowWrite`）→ `CheckWorkflowStructure`（复用 `pipeline.Definition.Validate` + llm 步 `with.prompt` 非空）→ 注入的只读策略；任一失败进入修复轮；工作流专用 system/user/repair prompt，system prompt 注入只读工具清单（按名排序、最多 40 个、描述截断 120 字）
  - 新增 `internal/server/builder_workflow.go`：`readOnlyToolSet` 以 `toolCatalog().ByName` 快照 `Access=read`、免审批、不在定时黑名单、非别名的工具；`checkReadOnlyWorkflow` 要求 `allowWrite` 为空、步骤只能是只读 `tool/*` 或纯 `llm`（拒绝 `llm/<name>`、`api/*`、`condition/*`、`transform/*`、执行类与需审批工具、大小写变体与首尾空白），llm 步 `with` 只允许 `prompt`/`tools`，`tools` 经与运行期相同的 `stepToolNames` 解析后**禁止任何别名**（`files`/`web_search`/`sandbox` 在运行期才展开，可能随配置变成写/执行工具）
  - `BuildWorkflowDraft`：LLM 前校验网关、新建名称与既有工作流 owner；策略在生成循环内与落库前各执行一次；`CreateDraft`/`SaveDraft` → `domain_events` 追加 `workflow.builder_drafted`（仅计数类 payload）→ `Validate` 后 `GetVersion` 重取版本状态 → `Simulate`；不发布
  - `PublishBuilderWorkflow`：发布前以当前工具目录复检严格解码、结构与只读策略，非只读版本（如经其他入口写入的 llm `with.tools:["write_file"]` 或 `allowWrite` 非空）返回 400；空 ID 拒绝；版本须属于该工作流
  - 新增 `POST /api/builder/workflows/drafts` 与 `POST /api/builder/workflows/{wfId}/publish`，复用 P3-2b 读体/超时/错误映射，与业务定义生成**共享**每用户每分钟 5 次额度；新增 workflow 错误映射（404/409/400/500），工作流重名以 `UNIQUE constraint failed: workflow_definitions.` 识别为 409；`TestBuilderWiringAndNoRoutes` 扩为四条路由
- **AI Builder HTTP 入口（P3-2b，无迁移）**
  - 新增 `POST /api/builder/business/drafts`：鉴权后调用 `Server.BuildBusinessDraft` 生成并校验/模拟草案，**不发布**；返回 `definition`/`version`（含 canonical `definitionJson`，不回显模型原始回复）/`simulation`/`attempts`（`n`/`error`）
  - 新增 `POST /api/builder/business/{defId}/publish`：显式传 `versionId`（`defId`/`versionId` 均 TrimSpace，空值 400，避免被 P3-1 当作「取当前版本」），仅 `validated` 版本可发布，否则 409
  - 生成接口：功能不可用 404、AI 未配置 503（均不消耗限流额度）；请求体 ≤32KiB（超限 413、空/非法 JSON 400）；每用户每分钟 5 次（读体之后、参数校验之前计数，参数非法也计数）；整次生成 `context.WithTimeout` 90s（包级 `builderUpstreamTimeout`），超时 504、客户端断开 499
  - 固定错误映射：新增 `CodeBuilderConflict=40903`（重名/版本不可发布）、`CodeBuilderInvalid=42201`（模型 3 次非法，附 `attempts`）、`CodeBuilderUpstreamError=50203`、`CodeBuilderClientClosed=49901`；不使用 `serverError`，日志只记错误类别，不记 err 文本、需求、attempts 或模型输出；HTTP 审计照常只记字段名
  - `codes.go` 中 502/504 段注释去掉「桌宠行为 AI」限定；`TestBuilderWiringAndNoRoutes` 改为断言恰有上述两条 `/api/builder/` 路由
- **AI Builder（P3-2，自然语言→声明式业务定义草案，无迁移）**
  - 新增 `internal/builder`（仅依赖标准库与 `internal/business`）：封闭词汇 system prompt + 分隔块嵌入不可信需求；`ExtractJSON` 去代码围栏、限长 `MaxReplyBytes=64KiB`；`Build` 只把模型输出交给 P3-1 `business.ParseDefinition` 严格解码，失败时带错误摘要（≤512B）与上次回复（≤8KiB）修复，至多 `MaxAttempts=3` 次；Generator 出错不重试，ctx 结束返回 `ctx.Err()`，否则返回 `ErrGenerate` 且不包装上游原始错误
  - 新增 `internal/server/builder_adapter.go`：`Server.BuildBusinessDraft` 在调用 LLM 前校验网关、新建时的名称与既有定义 owner（跨 owner 返回 `ErrNotFound`）；经 `CreateDraft`/`SaveDraft`→`Validate`→`Simulate` 产出 validated 草案与模拟结果，**不调用 `Publish`**；非法 sample 以 `Simulation.Valid=false` 返回而非错误
  - LLM 经 `aiChatCompletionWith`→`capability.LLM`：payload 不带 `tools`、`_thinking:false`、`reasoning_effort:"none"`、`temperature 0.2`、`max_tokens 4096`；`finish=="length"` 或出现 tool_calls 视为失败
  - 草案落库后经既有 `db.AppendDomainEvent` 追加 `business.builder_drafted`（Actor=`builder`，payload 仅 `definitionId`/整数 `attempts`/`requirementRunes`/`gateway`，不含需求原文、模型输出与错误摘要；非同事务、失败仅 warn）
  - `Server` 新增 `builderEnabled`（依赖 `business` 与 `cfg`，`&Server{}` 为 false）；无新表/迁移（E2E schema 保持 38）、无 HTTP/UI/依赖
- **声明式业务对象引擎（P3-1，迁移 000038）**
  - 新增 `business_definitions`（逻辑父表 + `current_version_id` 工作指针 + `published_version_id` 发布指针）、`business_versions`、`business_records`、`business_events` 四表与 `internal/business` 契约/服务、`dbBusinessStore` 包装
  - 声明式 Definition 封闭词汇表（字段类型 string/number/boolean/datetime/enum、规则 required/range/enum/max_length、显式生命周期转换与字段相等 Guard），`ParseDefinition`/`ParseRecordData` 严格解码拒绝未知字段与超大输入，不执行任意代码/表达式
  - 版本化 draft→validate→simulate→publish 与发布不可变；记录绑定逻辑定义并解析当前发布版本，草稿版本窗口不改发布指针；Store 原子 `ApplyTransition`/仅数据 `UpdateRecord` 与 `expectedVersion` 乐观并发、守卫/并发失败不写事件
  - E2E schema 摘要重算至 38（Entries 76、UpFiles 38）；无新 HTTP/前端/依赖
- **运行期插件机制（P2-3，迁移 000037，全局声明式 MCP 工具贡献）**
  - 新增 `plugins` 表与 `internal/plugin`：封闭权限白名单 `{"mcp.call"}`、`Permissions.Tools`/`MCPServers` 与 `ToolSpec` 双向精确相等、canonical JSON/checksum、`plugin.*` 生命周期事件与状态同事务
  - 新增 `internal/server/plugin_adapter.go`：`newWithDeps` 启动期加载全局 `(0,0)` 启用插件并追加到 `toolCatalog()`（`toolSourcePlugin`），`NeedApproval` 由真实 MCP server `ReadOnly` 与工具 `Annotations` 推导（忽略 manifest 伪称），单插件故障隔离标记 failed 不阻塞启动；`UnloadPlugin`/`DisablePlugin`/`UnloadAllPlugins` 逆序清理并通过 `app.OnClose` 注册
  - 插件工具完全走既有 `aiToolByName`/`checkToolAllowWrite`/审批/`AllowWrite` 管线，不加载任意代码、不新增 HTTP/前端/依赖；E2E schema 摘要重算至 37（Entries 74、UpFiles 37）
- **Workspace Profile 与渐进式固化（P2-2，迁移 000036）**
  - 新增 `workspace_profiles` 与 `internal/profile`：模型/工具/MCP/权限偏好组合、单 org/user 唯一 active Profile、切换写 `domain_events`；active Profile 仅在 chat 未指定网关且网关可用时生效，显式网关与无 Profile 行为零回归
  - 新增 `internal/pattern` 与 server 适配：仅用同 org/user 真实脱敏只读工具序列（`tool.call`/`step.started`，严格正则+工具注册表存在性+`!NeedApproval`+黑名单门禁）聚类；`SuggestPatterns` 只读建议、`ConfirmPattern` 用户显式确认后生成声明式草案（省略 `needs` 顺序依赖）并经 P2-1 `CreateDraft`→`Validate`→`Simulate`，绝不自动发布
  - E2E schema 摘要重算至 version 36（Entries 72、UpFiles 36）；10.1 模板测试报告与 §8 执行报告；无新 HTTP/前端/依赖
- **工作流版本化底座（P2-1，迁移 000034/000035）**
  - 新增 `workflow_definitions` / `workflow_versions` / `domain_events` 三表与 `internal/workflow` 契约/服务、`internal/db/workflow_versioning.go` Store；草稿→校验→模拟→发布→回滚全链路，发布版本定义/checksum 不可变，回滚只切 `current_version_id` 并追加 `domain_events` 生命周期事件（与状态同事务）
  - canonical JSON（与 `pipeline.Definition`/`Step` 同 tag，含 `needs` 无 omitempty 保护显式 `[]`）+ sha256 checksum 读写校验；owner 隔离与显式状态迁移表（`ErrVersionImmutable`/`ErrInvalidTransition`/`ErrChecksumMismatch`）
  - `aiJobTarget` 增可选 `workflowVersionId`：`parseAIJobTarget`/`buildAIJobDefinition` 守卫同步更新，引用已发布版本并沿用 job 级 `AllowWrite`，旧内联 `jobs.target_json` 行为零变化；P2-1 不新增 HTTP/前端
  - E2E schema 摘要重算至 version 35（Entries 70、UpFiles 35）；测试与实施/测试报告已补
- **ai_sessions 双轨校验与 web Provider（P1-S5-3A/B，只读/opt-in）**
  - 新增 `internal/sessionverify`：`ParseSessionMessagesJSON` 解析 `GetAISession.Messages` 扁平数组、`NormalizeSessionRows`/`NormalizeDerived`（先过滤 tool 行再折叠 assistant、`normalizeArgs` 归一非法/截断 JSON arguments）、`CompareSessionRun` 纯函数对比
  - 新增 `Server.VerifyRun`：按 `executions.run_id → ai_runs.id → ai_runs.db_session_id` 校验 owner/run/status，显式传入 `sessionRows` 窗口（拒绝隐式全量），仅成功 execution 只读对比并记录 warn；不接路由、不切 `ai_sessions` 读路径
  - 新增 `capability.ErrWebUnavailable` 与 opt-in `capabilities.web: mcp`：`webMCPProvider` 复用只读 MCP 检索/抓取工具实现 `capability.Web`（ListTools 失败跳过、大小写敏感启发式、空参数校验）；`web_search` 别名与工具表/审批不变
  - 校验：新增 `internal/sessionverify/sessionverify_test.go`、`internal/server/{session_verify,web_provider}_test.go`、config 用例；`go test -tags sqlite_fts5` 全量相关包、`-race`、`go build`、`go vet` 与启动烟测通过
- **流式 Runtime 与 LLM 流式能力（P1-S5-2A/B，行为等价）**
  - `capability.LLM` 增 `OpenStream` / `StreamRequest` / `StreamResponse` / `StreamError`（区分 build/upstream、headers 白名单 `X-QA-Id`/`X-Session-Id`、非 200 返回 `StatusText` 与 1024 字节 snippet）；`openai_compat` Provider 实现原生流式建连，chat 主循环与自省路径改经 Provider
  - `internal/agent` 增 `StreamingRuntime`/`ChatSink`/`ChatRequest`/`ChatRunResult`（零内部依赖；`Usage` 补 snake_case JSON tag）；`internal/server/streaming_runtime.go` 实现 `serverStreamingRuntime` 与 `chatSinkAdapter`，`handleAIChat` 主循环委托 Runtime，复用 S5-1 `runAIChatToolRound` / `aiApprovalAdapter`，保留 SSE 帧顺序、心跳、断连恢复、usage/trace、错误分流、记忆抽取与 execution shadow
  - `Server` 新增 `agentStreamRT` 字段（nil-safe 懒构建）；S5-2C（`ai_sessions` 双轨校验、`web` Provider）拆出为 P1-S5-3
  - 校验：新增 `internal/server/streaming_runtime_test.go`、扩展 `capability_providers_test.go`；`go test -tags sqlite_fts5` 全量相关包、`-race`、`go build`、`go vet` 与启动烟测通过
- **Agent Runtime 与工具执行管线（P1-S5-1，行为等价）**
  - 新增 `internal/agent`（零内部依赖）：`ToolPipeline`/`ToolStage`/`ToolOutcome`（阶段显式携带 outcome、短路/空管线/并发语义）、`Approver`/`ApprovalRequest`/`ApprovalOutcome`、`Runtime`/`RunRequest`/`RunResult`/`EventSink`/`ToolExecutor`
  - 新增 `internal/server/tool_pipeline.go` 与 `approval_adapter.go`：interactive 管线（`lookup→guard→approval→execute→post`）与 static 管线（`lookup→guard→filepath→execute`）按模式保留既有校验顺序、错误文案、授权判定、复合工具根 grant、`jobAllowWrite` 与结果截断；`aiApprovalAdapter` 适配 `aiApprovalHub`，保持会话放行无 request 事件、create 后发 request、runCtx 取消退回 declined 事件、`5 分钟`超时与归属/一次性语义
  - 新增 `internal/server/agent_runtime.go`：`serverAgentRuntime.Run` 承接原 `aiChatAgentWith` 非流式循环，错误路径保留 partial reasoning，`aiChatAgentWith` 变薄委托；`execPipelineLLM`/桌宠/邮件建议经 Runtime 执行
  - 调用点：`runToolWithApproval`、`execPipelineTool` 改经管线；`aiChatAgentWith` 改经 Runtime；`Server` 新增 `agentRT` 字段（nil-safe 懒构建）；chat 主 SSE 循环与 LLM 主 SSE（S5-2）、web 消费者不动
  - 校验：新增 `internal/agent/tool_test.go`、`internal/server/{tool_pipeline,approval_adapter,agent_runtime}_test.go`；`go test -tags sqlite_fts5` 全量相关包、`-race`、`go build`、`go vet` 与启动烟测通过
- **Capability 首批 seam（P1-S4，可装配 Provider，行为等价）**
  - 新增 `internal/capability`：`Registry`（`Register/Provider/Infos` + `FS/LLM/MCP/Notify/Store/Web` 类型化读取，唯一 Provider、typed-nil/重复/未知能力校验、零值安全、`-race` 并发读取）与能力接口/DTO/错误哨兵（`FSError`、`ErrNotifyEmailDisabled/ErrNotifyNoUserEmail`）
  - 默认 Provider 适配器（`internal/server/capability_providers.go` / `capability_wiring.go`）：`fs/local`（复用 `resolvePathUnder`/`isHidden`/`fsWriteUnder`/`readFileWindow`/RAG 500 rune 截断与校验顺序）、`llm/openai_compat`（原 `aiChatRound` 传输/聚合，`_thinking` 最高优先级覆盖并删除、payload 浅克隆、headers/错误/空响应判定保真）、`mcp/http`（`mcpclient` 列表/调用、schema 归一）、`notify/default`（抽取 `sendEmailFor`，保留 `UserName`/`AllowWrite`/CC 预授权/审计/`user.notify` 与 `bus==nil` 保护）、`store/workspace`（动态读取 `s.workspaces`，nil Service no-op）
  - 调用点迁移：`list_dir`/`read_file`/`write_file`/`search_files`、`initMCPTools`/`mcpToolExec`（新增重名配置报错）、`execSendEmail`/`execNotifyUser`、`aiChatRound`、S3 `workspace_*` helpers；`pathfs.go`/`fsx.go` 增加 `cfg==nil` 安全默认（AllowSymlink=false、无 hidden）
  - 配置：`capabilities.{fs,llm,mcp,notify,store}` Provider 选择（缺省内置，空值回落默认；未知 provider 启动前以 `init capabilities:` 前缀报错）；`config.yaml` 注释段；无新迁移/路由/前端/依赖
  - 边界：LLM 主对话 SSE 路径（`handleAIChat`/`streamAIChatRefine`）与 `web` 消费者未迁移（留待 S5 AgentRuntime）；S4 为 P1 Capability 子集
  - 校验：新增 `internal/capability/registry_test.go`、`internal/server/capability_providers_test.go`、config 用例；`go test -tags sqlite_fts5` 全量相关包、`-race`、`go build`、`go vet` 通过
- **Workspace/Artifact 元数据底座（P0-S3，影子索引，行为等价）**
  - 迁移 `000033_workspace_artifacts`：新增 `workspaces`（默认工作区 partial unique、`root_path`/`is_default`/`template`）与 `artifacts`（`(workspace_id,path)` 唯一、`sha256`/`size_bytes`/`version`/`produced_by`/`execution_id`/`step_id`、级联删除）；同步重算 E2E schema 摘要（Entries 66、UpFiles 33、Bytes 32055、新 SHA/Manifest/Confusable）、`E2EMigrationsFinalVersion=33`、`e2eExpectedMigrationNames` 与迁移基线断言
  - 新增 `internal/workspace`：`Workspace`/`Artifact`/`Store`/`TaskFiles` 接口、`NormalizeFilePath`（先按段拒绝 `.`/`..`，拒绝空/控制字符/盘符）与 `NormalizeWorkspaceRoot`（空串仅默认工作区，拒绝 procdata 与隐藏目录）、`Service`（`EnsureDefaultWorkspace`/`RecordWrite`/`MovePath`/`DeletePath`/`CreateWorkspace`/`ListByTask`/`RenameTaskRefs` 等，禁用/nil-safe、路径选择最长 `root_path` 前缀、procdata/隐藏路径排除、sha256 流式计算、version 内容变化递增）
  - `internal/db/workspace_artifacts.go`：`*db.DB` 实现 Store 与 TaskFiles（事务 Upsert/version 规则、`length()/substr()` 精确前缀 Move/Delete、跨工作区重绑 `workspace_id` 与冲突回滚、`RenameTaskFileRefs` 保留前导 `/` 风格并 bump `users.revision`）
  - Server 影子埋点：`workspace_artifacts.enabled`（默认 true）+ `Server.workspaces`（`newWithDeps` 装配，nil-safe）；`write_file`（chat/pipeline/job，经 `withExecutionStep`+`withExecutionSource` 关联 execution/step/source）、上传、rename/move（同步 `tasks.files` 引用）、delete；所有元数据失败仅 warn 不影响文件操作与 HTTP 响应；不改旧表结构/路由/前端/`internal/pipeline`/`internal/events`
  - 校验：新增 `internal/workspace/{workspace,service}_test.go`、`internal/db/workspace_artifacts_test.go`、`internal/server/workspace_artifacts_test.go`、config 用例；`go test -tags sqlite_fts5`、`-race`、`go build`、`go vet` 通过
- **事件与执行日志底座（P0-S2，影子双写，行为等价）**
  - 迁移 `000032_execution_events`：新增 `executions`（kind/source/status/parent/session/run/trigger/input/output/error/event_format）与 `execution_events`（append-only，`(execution_id, seq)` 唯一，级联删除）；同步重算 E2E schema 摘要常量（Entries 64、UpFiles 32、Bytes 30465、新 SHA/Manifest/Confusable）、`E2EMigrationsFinalVersion=32`、`e2eExpectedMigrationNames` 与迁移基线断言
  - 新增 `internal/events`：类型与 kind 常量、`Store` 接口、`Service/NewService(store, enabled)`、`Recorder`（串行 Emit、degraded 降级、Finish 仍尝试关闭状态）、纯函数 `DeriveMessages`（user/assistant(toolCalls)/tool 折叠，忽略元/审批/step/attempt 事件，未知 kind 按 ignorable 处理）；标准库 + 既有 `google/uuid`，零内部依赖
  - `internal/db/execution_events.go`：`*db.DB` 实现 `events.Store` 五方法（默认值归一、事务内 `MAX(seq)+1`、终态幂等与终态冲突拒绝、JSON 校验）；`internal/config` 新增 `execution_log.enabled`（默认 true）+ `config.yaml`
  - Server 影子双写：`newWithDeps` 按开关构造 `Server.execEvents`（nil-safe/struct literal 路径 no-op）；Chat 在 `CreateAIRun` 后创建 execution，写 `user.message`、工具轮 `assistant.message.toolCalls`（sanitize 语义与模型历史一致，保留全部 call 数量/ID/name、非法 arguments 归一 `{}`）+ `tool.call`（raw）+ `tool.result`、审批事件、最终 `assistant.message`（最终轮 `finalContent`，不重复工具轮内容）与失败 `assistant.attempt`，统一 defer 收尾；`runPipeline` 顶部 defer 收尾（含 `CreatePipelineRun` 失败），用 Runner `onStep` 快照差分 + 结果对账生成 `step.started/step.finished/step.skipped`，不改 `internal/pipeline` 执行语义；source/trigger 按 chat/pet/api/tool/job/cron 传递
  - 校验：新增 `internal/events/{events,derive}_test.go`、`internal/db/execution_events_test.go`、`internal/server/execution_shadow_test.go`、`internal/config` 用例；更新 `internal/db/e2e_schema_digest_test.go` 注释；`go test -tags sqlite_fts5`（events/db/server/config/pipeline/cmd）+ `-race` + `go build` + `go vet` 通过
- **Core 骨架（P0-S1，行为等价的内部启动装配重构）**
  - 新增 `internal/core`：`App` 服务注册表（`Provide/Get/MustGet/GetAs`、`Registry` 接口）、模块生命周期（`Module{Name/Provides/Requires/Init/Close}`，按 `(depth, 注册索引)` 分层拓扑排序，缺失依赖/循环/重复提供报错）、`Init` 后 `Provides` 实际提供校验（`ErrProvideMismatch`/`ErrUndeclaredProvide`）、启动前校验挂点（`AddValidator/Validate` 缓存）、`OnClose` 逆序回调与并发单飞 `Close`；启动失败统一 `cleanup`（逆序关闭已 Init 模块 + OnClose），`ModuleError` 保留原错误文本与 `errors.Is/As` 链
  - `internal/server/app.go`：新增 `NewFromApp` / `FromAppOptions`（读取 `config/db/tokenSecret/logFile` 服务；legacy 与 `AssembleOnly + InitState(OPEN/CLOSED)` 路径保留 `create server`/`assemble server`/`e2e startup recovery` 错误前缀）；`New`/`NewAssembleOnly` 复用 `newWithDeps` 行为不变；`Server` 新增 `coreApp` 字段（legacy 为 nil）
  - `cmd/workbench`：拆出 `run.go` 的 `runWith`，用 `core.App` 组织校验/服务/`serverModule` 启动，完整保留既有配置校验、错误文案、E2E 监听前 `VerifyExplicitE2EFileUnchanged` 复验与 `AfterInit` 配置；`main.go` 仅保留参数解析、`runWith` 调用与工具函数
  - 校验：新增 `internal/core/{app,module,config}_test.go`、`internal/server/app_test.go`、`cmd/workbench/run_test.go`；`go test -tags sqlite_fts5 ./internal/core ./internal/server/ ./internal/config/... ./internal/db/... ./internal/pipeline/... ./cmd/workbench` 通过
- **桌宠主动感知、记忆与融合反应（stage12-1）**
  - 主动感知：新增 `POST /api/pet/attention`（严格字段校验、每用户 12 次/分钟限流、不写业务审计）与后端工作记忆（按 org+user 隔离、TTL 30min、最近焦点合并、停留摘要）；前端新增 `attention` 功能开关（同步 `PET_FEATURE_KEYS`/`FeatureFlags`/`PetFeatureConsent`/精确键测试）、`AttentionObserver`、`usePetFocus` 与 Run/Todo 视图适配器；敏感页（`/admin` 等）不采集，只上报对象指针/模式/停留时长
  - 融合反应：新增 `pet_reactor.go`（收件箱写入包装 `insertInboxMessage`、PetMind 单 worker、`POST /api/pet/reactions` 拉取队列、`petTools()`/`petGrant()` 复用 `toolsForProfile("pet")`）；`aiChatAgentWith` 以显式 `petGrant` 只读工具执行；`GET /api/pet/reactions` 前端 20s 轮询并在气泡展示 `presentSuggestion`
  - 长期记忆：新增 `pet_memory.go` 桌宠整理器（`source=pet`、单飞、完成/关注触发、最多 4 条 ops）与 `db.AddMemoryIfAbsent`（不覆写既有来源）；`remember`/`update_memory`/`forget` 与 `aimemory_extract` 自动抽取均保护 `source=pet` 不被改写/删除；`req.Pet` 聊天跳过 auto 抽取，只走桌宠整理器
  - `/api/ai/chat` 新增 `pet: true` 模式：工具表只下发 `petTools()`、注入工作记忆、设置 `petGrant`（`AllowedTools` 限制全集）、`Deny` 直接返回不进入审批；`toolGrant` 扩展 `AllowedTools`，`currentToolGrantFromIris` 将零值视为不存在
  - 动态焦点补齐：`PetLayer` 监听 `indexStore.activeTabPath` 上报文件指针、`AiChat` 在面板打开时上报会话 id、`AiJobsView` 以路由 `?id=`（详情权威）上报任务 id；`usePetFocus` 注册 sink 时补发初始焦点并新增 `clearPetFocusIfModule`；被 `KeepAlive` 缓存的 Run/Todo/AiJobs 页面改用 `onActivated`/`onDeactivated` 并按当前路由路径同步校验，避免失活页响应全局路由变化而串台
  - 气泡定位修复：`updateSpeechLayout()` 原仅在普通气泡 `speech.value` 存在时计算，气泡内对话（`.pet-speech.is-chat`）激活期间 `speech.value` 为空导致 `shiftX`/`below` 永不更新；改为 `!speech.value && !petChatActive.value` 才跳过，使聊天气泡同样随桌宠位置左右收拢、顶部翻转并持续重定位
  - 校验：新增 `pet_attention_test.go`/`pet_reactor_test.go`/`pet_memory_test.go`/`config/pet_test.go` 与 `tool_registry_test.go` 授权扩展用例（含 `POST /api/pet/attention` HTTP 级 401/200/400/关闭忽略且不写工作记忆、`pet` 模式工具表与工作记忆注入、stub 网关下幻写工具被拒绝）；`go test -tags sqlite_fts5 ./internal/server/ ./internal/config/... ./internal/db/... ./internal/pipeline/...` 通过；`go build`/`go vet` 通过；`npm run build`（token 门禁 + vue-tsc + vite build）通过

- **AI 工具复合嵌套保护（stage12-0 / 12-0b）**
  - 新增作用域授权 `toolStepGrant(def)`（仅 `AllowWrite`，用于 `tool/`/`api/` 步骤）与 `llmStepGrant(def, step)`（`AllowWrite ∪ step.with.tools`，仅用于该 `llm` 步 agent），避免 `llm` 步 `with.tools` 泄漏到同定义 `tool/` 步骤；根模式入口（scheduled 任务根、`/api/pipeline/run`、chat 审批 `run_pipeline`/`run_job`）按定义自身作用域授权，保持既有 `mergeAllowWrite` 单层行为
  - 嵌套复合调用（agent/工具调用 `run_pipeline`/`run_job`）按步与父 grant 取交集（`AllowTools` 与 `AllowEntries` 精确交集，不可提权）；新增复合调用栈与深度上限（`maxToolCompositionDepth = 4`），循环调用返回 `composite cycle detected: ...`，超深返回 `composite depth limit exceeded (4)`；定时任务既有黑名单保持不变
  - grant 以不可变值经 `context.Context` 传播（不进共享 `pipeline.RunContext`），同层并行步骤独立派生；`execPipelineTool`/`execPipelineAPI`/`execPipelineLLM`/`execRunPipeline`/`execRunJob`/`execAIJob`/`runToolWithApproval` 接入作用域与嵌套规则
  - 校验：新增 `TestToolCompositionScopeGrants`、`TestToolCompositionCycleAndDepth`、`TestToolCompositionEntryStates`、`TestToolCompositionChatRootModeComposite`、`TestToolCompositionParallelStepsRace`、`TestToolCompositionExecPipelineToolGrant`；`go test -race -tags sqlite_fts5 ./internal/server -run TestToolComposition` 通过；全量 `go test -tags sqlite_fts5 ./internal/server/ ./internal/config/... ./internal/pipeline/...` 通过，`go build`/`go vet` 通过

- **AI 工具系统规范化（stage12-0 / 12-0a，行为等价的内部重构）**
  - 新增 `internal/server/tool_registry.go`：`aiTool` 元数据（`Kind`/`Group`/`Access`/`Capabilities`/`Source`）与统一 `toolCatalog()`（`Ordered` 模型可见工具 + 独立 `Internal` 描述 `llm`/`agent`，后者无 `Exec`、不进入 `ByName`/payload/Profile）；`NeedApproval` 保持现状授权语义，不由 `Access` 推导（保留 `create_task`/`remember`/`update_memory`/`forget`/`update_state` 等无审批写工具例外）
  - 声明式别名（`web_search` 按旧规则 `mcp_*search*` 能力展开，含非只读；`files`/`sandbox` 集中声明），测试直接注入的裸 MCP 工具由 `normalizeTool` 兜底；工具 Profile（`chat`/`pet`/`mail_advice`）集中定义，`mailAdviceToolNames` 改用 `mail_advice` Profile 并保留 `UseWebSearch()` 门控
  - 统一授权判定 `authorizeTool`（基于 `NeedApproval` 与 `allowWrite`/交互审批，`inference` 固定拒绝），对话/流水线/任务校验委托同一判定；`allTools()` 顺序、`aiToolsPayload` 输出、别名展开与既有审批/allowWrite 行为不变
  - 校验：新增 `internal/server/tool_registry_test.go` 与基线夹具 `internal/server/testdata/tool_registry_baseline.json`（工具顺序/payload/别名/邮件建议配置等价）；`go test -tags sqlite_fts5 ./internal/server/ ./internal/config/... ./internal/pipeline/...` 通过，`go build -tags sqlite_fts5 ./...` 通过；未修改前端/数据库/配置

- **桌宠主动聊天与建议：删除业务信号“看一眼”，改为跑近用户气泡内对话**
  - 删除业务界面信号产生的 `look` 行为建议（`ai-panel-opened`、`job.run` 成功不再让桌宠“看一眼”；保留 `user:returned` 的既有 look 与动画本身）
  - 支持多种主动触发：打开 AI 面板（`AiChat` 新增 `workbench:ai-panel-opened` UI 事件）、空闲约 2 分钟自动触发（复用既有 rAF 主循环做轻量检查，5 分钟冷却）、右键菜单新增“聊聊天”
  - 桌宠主动走到鼠标附近（AI 面板触发时走到面板左侧边缘，避开障碍物；`prefers-reduced-motion` 或距离很近时直接原地开口）；消息以普通消息样式单个气泡展示（只显示最新消息，无外层卡片/标题），15 秒无交互自动收起；鼠标悬浮气泡或聚焦输入时显示胶囊回复框与发送/停止按钮，支持 Esc 关闭
  - 对话内容复用现有 AI Chat 能力：调用 `frontend/src/api/ai.ts` 的 `chatStream`（`/api/ai/chat` 流式接口）与既有会话/消息存储接口；**桌宠主动发起但用户未回复时不创建 AI Chat 会话**，首次 reply 后才落库（会话标题以 `桌宠发起 · ` 开头）；后续 reply 带历史上下文继续对话；气泡使用独立高层浮层 `--z-pet-bubble: 899` 避免被 AI 面板遮挡
  - 校验：新增 `frontend/tests/pet/stage11_1/test_stage11_1_pet_chat.py` 8/8 PASS；Stage 11.1 UI 测试 26/26 PASS；`7.3:ui`（20/20）、`10.4:core`（11/11）、`10.6:core`（9/9）、`9.2:ui`（24/24）、`9.2R4:ui`（19/19）回归通过；`npm run build` 通过

- **生产模式桌宠角色切换为咕嘎、Trump、Usagi，移除三花小猫**
  - 将用户提供的 8×9 宠物包迁入生产内置素材：`frontend/src/pet2d/assets/{guga,trump,usagi}/`（含 `manifest.json` 与 `spritesheet.webp`），按既有 `CodexAtlasAdapter` 行映射生成 Pet2D `manifest`（idle/walk/run/jump/sit/sleep/stretch/groom/look/paw 与 aliases，frameSize 192×208，defaultFacing right）
  - `frontend/src/pet2d/config/manifest.json` 默认角色改为 `guga`（咕嘎），注册 `guga`/`trump`/`usagi`；`DEFAULT_CHARACTER` 回退值改为 `guga`；旧本地存储的 `calico-cat` 经 `sanitizeCharacter` 自动回退默认角色
  - 删除三花小猫生产素材 `frontend/src/pet2d/assets/calico-cat/` 与生成脚本 `frontend/scripts/pet2d/gen-calico-cat-2d.py`；默认性格/桌面宠物 AI 提示词改为咕嘎（`DEFAULT_PET_PERSONALITY`，默认 `personalityId: 'guga'`）；设置页角色说明改由注册表 `note` 驱动；开发模式本地素材列表过滤已内置角色，避免重复选项
  - 校验：`npm run build` 通过且 `dist` 含 3 张角色图集、无 `calico-cat`；浏览器实测默认咕嘎加载、设置中咕嘎/Trump/Usagi 切换均 ready 且无 console error；`go test -tags sqlite_fts5 ./internal/server/ -run 'TestPetThink|TestHandlePetThink'` 通过

- **桌宠 UI 重设计（Stage 11.1）**
  - 比例：桌宠视觉/Canvas/视觉副本/点击与物理边界统一由 `PET_SIZE = 64` 单一尺寸源驱动（`--pet-size` 注入样式），阴影按 0.5× 桌宠宽（32×6）同步；移除旧 44/45.5 与两处 `innerWidth - 68` 硬编码（视觉副本改用 `visualCopyMaxX()` 统一右侧 24px 留白）
  - 气泡：由 44px 容器 shrink-to-fit 造成的固定 56px 窄条改为 `width: max-content` 自适应（`min-width: 48px`、`max-width: min(280px, calc(100vw - 32px))`、13px/1.6 行高、8×12 内边距、14px 圆角），短句紧凑单行、长句在最大宽度换行并自适应高度；按实测气泡尺寸做水平收拢、顶部空间不足（`bubbleH > 64px`）翻转至下方、箭头 20px inset 补偿 1px 边框后指向桌宠中心；`applyTransform()` 作为位置更新唯一后置点做纯算术重算，不每帧读取布局
  - 可访问性与细节：`.pet` 提升至 `--z-local-2` 避免被视觉副本遮挡；`.pet:focus-visible` 恢复可见焦点环；`.pet-host` 常驻视觉隐藏 `role="status"` live region 播报气泡文案（视觉气泡 `aria-hidden`）；气泡 150ms 淡入并在 `prefers-reduced-motion` 下禁用；菜单 13px/最小宽 172px/`var(--sp-1) var(--sp-2)` 内边距/`max-height` 滚动/按钮 focus-visible；设置分组标题 13px、说明与备注 12px；入口按钮 13px 并保持既有位置与避让（不对齐动态 FAB）
  - 校验：新增 `frontend/tests/pet/stage11_1/test_stage11_1_pet_ui.py` 真实 Vite + 无头 Chrome 测试 26/26 PASS；既有桌宠回归 `9.2:ui` 24/24、`9.2R4:ui` 19/19、`10.6:core` 9/9 PASS；`npm run build`（token 门禁、`vue-tsc --noEmit`、`vite build`）通过

### Fixed

- **E2E 服务端 `server.host="::1"` 监听地址拼接非法（F-01）**
  - 现象：`E2EConfig.Validate` 接受 `server.host="::1"`，但 `cmd/workbench/main.go` 以 `fmt.Sprintf("%s:%d", host, port)` 拼出 `::1:<port>`，`app.Run` 绑定失败，按设计应支持的 IPv6 loopback 配置不可用
  - 修复：`cmd/workbench/main.go` 抽取 `listenAddr(host, port)` 并统一使用 `net.JoinHostPort`，E2E identity 上下文与最终 `app.Run` 地址保持一致（IPv6 字面量输出 `[::1]:<port>`，空 host 仍输出 `:<port>`）
  - 校验：新增 `cmd/workbench/main_test.go`（`TestListenAddr` 覆盖空 host、`127.0.0.1`、`::1`；`TestListenAddrIPv6LoopbackBind` 实测 `::1` loopback 绑定）；`go test ./cmd/workbench/ ./internal/config/ -count=1`、`go test -tags sqlite_fts5 ./... -count=1`、`go build -tags sqlite_fts5 ./cmd/workbench/` 全部通过

- **阶段 10.1 已审查发现整改（DEL-020 F-01 复审 LOW-1/LOW-2/INFO-1；DEL-013 F-02～F-07）**
  - F-02：`internal/server/e2e_init_guard.go` 守卫中间件在 `OPEN`/`INITIALIZING` 状态仅放行 `GET`/`HEAD`/`OPTIONS`（非 `/api`、`/api/__e2e/*`、`/api/userinfo`）与 `POST /api/set-password`，其余请求在审计/限流/业务 handler 前以 403 拒绝；`internal/server/audit.go` 在守卫启用且未进入 `CLOSED` 前跳过全部审计写入（`set-password` 路径始终跳过），避免初始化前写 `audit_logs`/`rate_limits` 导致 Step A 空表校验失败并 latch `BROKEN`
  - F-05：`internal/db/e2e_bootstrap.go` 的 `e2eValidateOpenData` 复用 `e2eIsMetaTable` 元数据白名单，消除与 `e2e_init_guard.go` 的重复实现
  - F-06/INFO-1：`cmd/workbench/main.go` 新增 `serverLogURL(host, port)`，启动日志 URL 随 `server.host` 生成（空 host 回退 `localhost`、IPv6 加方括号），并将 `server started` 日志移至监听前配置复核之后
  - F-01 LOW-1/LOW-2：`cmd/workbench/main_test.go` 补充 `// TestXxx ...` 测试意图注释与行为化子测试名；`TestListenAddrIPv6LoopbackBind` 仅在 `EAFNOSUPPORT`/`EADDRNOTAVAIL`/`EPROTONOSUPPORT` 时跳过，并显式断言 IPv6 loopback 与有效端口
  - F-03：`frontend/tests/pet/stage10_1a/test_ai_local_stub.py` 补充 `read_control_token` 文件长度/缺失拒绝与 `/__stub/state`、`/__stub/scenario` 缺失/错误 `X-Stub-Control` 返回 403、正确 token 返回 200 的 HTTP 鉴权测试
  - F-04：`frontend/tests/pet/stage10_1a/e2e_harness.py` 文件头修正依赖说明（Chrome CDP 路径复用既有第三方 `websockets`，缺失显式报 `unsupported_dependency`；其余仅使用 Python 标准库、不自动安装依赖）
  - F-07：`internal/db/e2e_bootstrap_test.go` 拒绝类断言校验 `db_identity_mismatch`/`e2e_existing_db_unsupported`/`db_preflight_wrote` 错误码，并新增 `TestE2EValidateOpenDataWhitelist`
  - 校验：`go test -tags sqlite_fts5 ./... -count=1` 11 包 `ok`；`python3 -m unittest test_ai_local_stub.py test_harness_state_machine.py test_vite_guard_contract.py` 24 tests OK；`go build -tags sqlite_fts5 ./cmd/workbench/` 通过；Harness Mode B off/local-stub、Mode A off/local-stub 全部 PASS 且 `cleanupStatus=CLEAN`

- **桌面宠物关闭后 UIWorldObserver 仍持续采集页面几何信息（阶段 8.2-R1）**
  - 修复：扩展窄 Adapter 状态通知（`PetLayerAdapter.subscribeEnabled/notifyEnabledChange` + `registry.subscribePetLayerAdapter`），`PetLayer` 仅在 `settings.enabled` 变化时以同步 watcher 传布尔值，不传 DOM/坐标/页面内容、无轮询、不重建 Runtime；`PetRuntimeHost` 订阅适配器注册/启用状态并转发 `world.sync()`，初始状态由订阅时立即读取 `getSnapshot().enabled` 同步
  - Observer 门控：`UIWorldObserver` 新增窄布尔 `getPetEnabled` 门控并统一接入 `sync/getSnapshot/scheduleRefresh/flush` 及 RO/IO/scroll/resize/visibility/route/page 回调；关闭桌宠立即 `teardownAll()`：取消 100ms 合并定时器、断开 RO/IO、移除 scroll/resize/visibility 与 EventBus 订阅、清空快照/DOM 引用；用 `gateEpoch` + `observationGeneration` 隔离关闭前已排队回调（关闭后立即重开也不会写入过期快照）
  - 恢复与双开关：重新开启仅按 `uiWorldGeometry` + Runtime 状态 + 当前路由策略重新 `sync()`，等待 Runtime pause 恢复后才启动；关闭/开启桌宠不改 `uiWorldGeometry` 值、持久化位置或默认值，其他 FeatureFlag 语义不变
  - 校验：R1 核心测试 84/84（含双开关四组合、20 项竞态/清理场景、快速交替开关、Runtime dispose 全清理、路由+pause+Flag 同时变化、Adapter/Registry/Host 接线）与无头 Chrome 前端 App UI 集成测试 23/23（业务 API mock）；阶段 7.1/7.2/7.3、8.2 核心/UI 回归全通过；`vue-tsc --noEmit`、UI Token 门禁、`pnpm build` 通过；最终自审补清 `teardownAll()` 中 `eventRoutePath` 残留；详见 `frontend/src/pet2d/docs/STAGE8_2_R1_FIX_REPORT.md`

- **文件浏览器侧栏根目录行与其他目录行样式不一致**
  - 根目录行 `/` 原先缺少展开箭头、名称被特殊加粗白色（`.explorer-root .nm`），并单独加了 `margin-top: 2px`，与普通目录行视觉不统一
  - 修复（`ExplorerSidebar.vue`）：补齐与 `TreeNode` 相同的展开箭头（`rootExpanded` 默认展开）；点击整行与普通目录行一样切换展开/收起（展开时选中根目录，收起保持选中态），箭头不再单独拦截点击；选中态补齐右侧 `.dot-live` 指示点；移除 `desktop.css` 中 `.d-shell .explorer-root .nm` 覆盖与组件内 `margin-top`，名称、缩进、悬停/选中态完全复用 `.tree-row` 规则
  - 另修复根目录行展开/收起时高度变化：`.sidebar-body` 是纵向 flex 滚动容器，根目录行作为直系 flex 子项默认 `flex-shrink:1`，展开后目录列表溢出时行高会被压到内容高度 17px（收起后恢复 30px）；`desktop.css` 的 `.d-shell .tree-row` 增加 `flex-shrink:0`，收藏分区标签/行同样禁止压缩

- **Markdown 打印：目录栏一起打进纸面、正文只占版心一半**
  - 现象：文件预览点打印，纸上正文之后多出一栏目录链接；正文两侧空白很大，一行排不了多少字（A4 版心 182mm 里正文只有 600px 左右）
  - 根因：`lib/print.ts` 的 `PRINT_CSS` 只隐藏了窄屏悬浮目录（`.md-toc-fab` / `.md-toc-panel`），漏掉桌面双栏形态的 `aside.toc-pane`，`.md-split` 摊平成 block 后那一栏就顺着正文排到后面；宽度沿用屏幕版限宽——`.doc { max-width:730px; margin:0 auto }` + `.doc-scroll { padding:24px 40px }` + `.markdown-body { max-width:730px; padding:24px 40px }`，纸面上再吃掉 80px 内边距
  - 修复：目录与标题折叠按钮（`.toc-pane` / `.md-toc` / `.md-fold-btn`）打印时一律隐藏；`.md-split` / `.doc-scroll` / `.doc` / `.markdown-body` 打印时 `max-width:none; margin:0; padding:0`，留白统一交给 `@page` 边距，正文按版心满排；`.md-table-scroll` 解除 `max-height:70vh` 与 `overflow:auto`，长表交给分页避免被裁成一屏；并给容器补 `break-inside: avoid`，否则容器盒体留在页尾、`table` 被推到下一页，页尾出现一个空白圆角框
  - 字号：满排后每行字数变多，打印版正文由 11.8px 提到 12.5px（行距 1.85）、h2 → 16.5px、h3 → 14px，表格与代码块 → 11px，保持标题层级与正文的落差；以上仅覆盖打印样式，屏幕字号不变
  - 校验：`npx vite build` 通过；打印预览效果需在浏览器里实测（改动全在 `PRINT_CSS` 字符串内，无类型面）

- **编排运行视图运行中流程图空白（「没有可渲染的步骤」）**
  - 根因：SSE `progress` 的运行中快照只有 `status` / `steps`（`name` / `definition` / `startedAt` / `error` 为空），前端 `PipelineRunView.applyRun` 无条件整体覆盖——首个运行中快照就把 `GET /api/pipeline/runs/{id}` 拿到的 Definition 冲成 `{}`，`parsedSteps` 变空，流程图显示「没有可渲染的步骤」，顶栏任务名也一起丢；右栏回退到运行步骤清单所以看起来正常
  - 前端修复：`applyRun` 改为有值才覆盖 `name` / `error` / `startedAt` / `definition`，只整体更新 `status` / `steps`；切换 run 时在 `load()` 开头清空上次的名称 / 定义 / 错误，避免残留
  - 后端修复：SSE 终态分支改推库里的完整归档行（`save()` 先于 `finish()`，此刻已含 name / definition / error / startedAt），失败原因也能带到前端；运行中快照仍保持精简，读库失败退回内存快照
  - 校验：新增 `TestPipelineRunStreamTerminalCarriesArchive`（运行中 progress 不含 definition；终态 progress 带 `name` / `definition` / `status=failed` / `error`，后接 `end`）；`go test -tags sqlite_fts5 ./...` 全绿，`npm run build` 通过

- **AI 移动端切换模型网关后头部仍显示默认模型（看着像参数没生效）**
  - 根因：`MAI.vue` 头部用的是 `/api/ai/status` 下发的 `aiModel`（配置默认网关的 model），桌面端用的是 `currentModel`（按 `modelSettings.gateway` 从网关列表取）；改网关后 `updateModelSettings` 已更新、`/api/ai/chat` 请求也带上了新 `gateway`，只是手机端 UI 没有任何变化
  - 修复：`MAI.vue` 改为展示 `currentModel`（网关未命中时 `currentModel` 内部自动回落 `aiModel`），切网关立即反映在头部模型名；顺带去掉了未再使用的 `aiModel` 解构
  - 顺带核实：手机端（390px 移动视口 + 触摸事件）改设置后，`api/ai/chat` 请求体里 `gateway` / `maxTokens` / `reasoningEffort` / `maxRounds` 都是新值并写入 `localStorage['ai.chat.model-settings']`；设置按浏览器/设备隔离存储，不跨设备同步
  - 校验：无头 Chrome 模拟 390px 触摸点击，切到 haihub-gateway 后头部由 `hy4` 变为 `DeepSeek-V4-Pro`、localStorage 同步更新、请求参数完整；`npm run build`（含 `vue-tsc --noEmit`）通过

- **AI 侧栏会话列表的状态徽标在 216px 窄栏里被压成竖排**
  - 根因：`.ai-session-meta` 是单行 flex，`当前` / `生成中` / `待确认 N` 没设 `white-space: nowrap` 且默认允许收缩，窄栏里按 CJK 逐字断行（「当/前」「生/成/中」竖排）；删除按钮 `margin-left:auto` 又和徽标抢同一行宽度
  - 修复（`AiRailPanel.vue`）：meta 改 `flex-wrap: wrap` + `gap: 4px 6px`，时间与徽标 `flex: none; white-space: nowrap`（整枚徽标换行、不折字），徽标补 `line-height: 1.5` 与统一内边距；删除按钮改为 `.ai-session-item` 内绝对定位到右上角（item 右侧留 26px），不再占用 meta 行宽
  - 校验：`npm run build`（含 `vue-tsc --noEmit`）通过；按 216px 侧栏宽度静态还原截图确认：三枚徽标时分两行水平展示、两枚时单行，标题正常省略，删除图标在右上角不与标题重叠

- **AI 对话被历史里截断的工具调用参数打成 400（`unexpected end of data`）**
  - 现象：会话「【12/16字节FORCE大会】催化仓位准备」在 2026-12-14 08:20 提问返回「上游返回 400 Bad Request」，消息落成「（生成失败）」
  - 根因：12/12 那轮 `write_file` 的 `arguments` 打满模型 8192 输出上限被截断（恰好 11694 字节，JSON 断在字符串中间）。当时执行已报 `invalid arguments JSON: unexpected end of JSON input`，但 assistant 消息连同坏参数一起存进了会话；重放时上游校验 `tool_calls[].function.arguments` 必须是合法 JSON，报 `unexpected end of data: line 1 column 11695 (char 11694)`——与截断长度精确对应
  - 修复：`handleAIChat` 入站调用 `sanitizeHistoryToolCalls`，把非法/空 `arguments` 降级成 `{}`（对应工具结果已在历史里，调用与结果序列仍自洽），并 `slog.Warn` 记录修正条数；旧会话不必改库即可继续
  - 未改：SSE `tool_call` 事件仍发原始参数（便于定位断在哪），本轮模型输出的同类修复仍由 `sanitizeToolCalls` 负责
  - 文档：`03` §5.3 新增「历史容错（截断的工具调用参数）」
  - 校验：`TestHandleAIChat_SanitizesTruncatedToolCallHistory`（半截 JSON → 上游收到 `{}`、请求 200）；`go test -tags sqlite_fts5 ./internal/server/ -run 'TestHandleAIChat'` 通过

- **AI 对话窄栏排版：宽表错位 / 代码块折行 / 图表被压扁（`.ai-md` 块级元素）**
  - 根因：`.ai-md table { display:block; overflow-x:auto }` 让 `<table>` 不再生成表盒，thead / tbody 各自生成匿名表、列宽独立计算 → 表头与内容错位；块级元素也没有滚动容器，窄栏（320px 浮动面板 / 剧场模式 / 移动端）里被压回容器宽
  - 后处理：`renderMarkdown` 在解析 + 消毒后调 `wrapWideBlocks`（新增 `lib/markdownBlocks.ts`），给 `table` / `pre` 套 `.ai-md-scroll` + 相邻 `.ai-md-swipe` 提示；AI 对话 / 收件箱 / 审计 / 运行视图共用同一出口，一处生效
  - 表格：`width:max-content; min-width:100%`，表头 `white-space:nowrap`、单元格 6em 下限 + `overflow-wrap:anywhere` 兜底长 URL；移除 `display:block`
  - 滚动体验：`overscroll-behavior-x:contain` 防滚动穿透、`scrollbar-width:thin` + hover 加深、`data-overflow`（none/start/middle/end）驱动的边缘渐隐与「← 左右滑动 →」提示（滚到端点自动消失）、桌面 Shift+滚轮横向滚动
  - 代码块 / 图表：盒子画在容器上、内层 `pre` `overflow:visible`（不出现双层滚动条）；mermaid 白底从 `pre` 移到容器（`:has(svg)`），svg 等比缩放；图片补 `max-width:100%; height:auto`，图片与 mermaid 支持点击放大（Esc / 点遮罩关闭，走 `escStack` 先关放大再收面板）
  - 流式兼容：尾部正文按 rAF 合并重排（`displayed`），`v-html` 重建前后 `captureScrollLeft` / `restoreScrollLeft` 保住横向位置——用户拖到中间看宽表不会被下一个 token 拽回 0；`ResizeObserver` 在面板拖宽 / 剧场切换 / 软键盘弹起时重算溢出状态
  - 移动端：`MAI.vue` 里 `pre/table { max-width:100% }` 覆盖删除（会把 max-content 压回容器宽），滚动条样式改挂 `.ai-md-scroll`
  - 文档：`02` §8.6「窄栏排版」、`03` §5.4 同步
  - 校验：`npm run build`（含 `vue-tsc --noEmit`）通过；用无头 Chrome 对 320px 容器做了静态截图核对（8 列宽表列对齐并可横向滚动、长代码行不折行、短表撑满、提示与右缘渐隐按 `data-overflow` 出现）——流式滚动保持与软键盘场景未做浏览器实测，需人工过一遍

- **站内信提示条正文只显示两行、无处展开**（`components/shell/NotificationCenter.vue`）
  - 现象：`每日观察` 这类 4 行正文被截在第 2 行末尾，「依据」那半句恰好看不到；整张卡片只绑 `goInbox()`，点哪都跳收件箱，没有就地读全文的路径
  - 根因：`.ntf-body` 固定 `-webkit-line-clamp: 2` + `overflow: hidden`，组件注释写明「不承担回顾与处置」，但 2 行连「值不值得点过去」都判断不了
  - 折叠态：新增 `.ntf-card:hover .ntf-body` → `display: block` 并取消 clamp，悬停即预览全文、移开还原；不改点击语义，点卡片仍是跳收件箱
  - 展开态：新增 `.ntf-row .ntf-body` 同样取消截断——此时用户已在做回顾，两行截断没有意义
  - 限高：正文放开后 5 条长消息会把提示层顶出视口，`.ntf-stack.expanded` 加 `max-height: calc(100vh - 48px)` + `overflow-y: auto`，超出部分列内滚动
  - 移动端不受影响：`≤900px` 时 `.ntf-global` 整体 `display: none`，回顾走 `/m/inbox`
  - 校验：`npm run build`（含 `vue-tsc --noEmit`）通过；UI 由 `embed.go` 编译期打包，需 `vite build` + `go build` 并重启后生效

### Added

- **E2E Harness Vite Mode A 冻结配置、运行时守卫与完整代理验收（阶段 10.1A-2 Phase 1/Mode A）**
  - 新增 `frontend/tests/pet/stage10_1a/vite_e2e_plugin.mjs`：测试专用代理守卫插件；仅允许声明内的 `/api -> 本次 Go` 代理（配置被改写返回 503）；`/__e2e/vite-identity` 仅校验 `X-E2E-Nonce` 存在且 64 hex（不校验值、不回显）；代理响应注入 `X-Workbench-E2E-Vite-Instance` 实例 token
  - 新增 `frontend/tests/pet/stage10_1a/vite-runtime-guard.mjs`：Node `--import` preload；加载并校验 `vite-manifest.json`（配置/冻结配置/插件/guard/package/lock/env 文件哈希）、`fs.watch` 覆盖清单父目录 + 500ms 心跳/事件序号/覆盖集合写入 guard 状态；拦截未授权 `spawn/exec/spawnSync/execFileSync/fork`（仅允许 esbuild 0.21.5 `--service/--ping`）、未授权 `Worker`（仅允许 esbuild 0.21.5 worker，并注入 guard preload）、非 loopback `http/https/net/tls/fetch`；违规写入 violation 状态并退出 Vite
  - `frontend/tests/pet/stage10_1a/e2e_harness.py`：新增 `--mode a|b`（默认 b）；Mode A 生成 runRoot 内只读冻结 `vite.config.frozen.mjs` + 依赖清单哈希，以 `--config` 冻结配置 + `NODE_OPTIONS=--import=guard` 启动独立 Vite（随机端口/严格端口、最小 env、`WB_E2E_ROLE=vite`、精确 `VITE_API_TARGET`），校验进程 cmdline/cwd/environ/socket 全持有者、esbuild 子进程允许清单、guard 状态/心跳/coverage、冻结清单未变
  - Mode A 就绪校验：`/__e2e/vite-identity` 字段/实例 token/摘要/心跳/nonce 格式校验不通过返回 403；经 Vite 代理的 identity 与直连 Go 完全一致并带代理 token 头；全量 `/api` 路由（本次 103 条）逐条经 Vite/直连 `route-probe` 对比 `matchedPattern/routeID/probeSignature` 一致；未知 `/api` 不落 Vite HTML；Chrome 登录 UI 强制访问 Vite origin，所有 `/api` 请求经 Vite 代理，无 Console error/Runtime exception
  - 生命周期：Chrome → Vite（含已验证 esbuild 子进程）→ AI stub → Go 后端逐成员清理；残留扫描包含 Vite 端口与 `WB_E2E_RUN_ID` 进程；`--fault-inject vite-config` 篡改冻结配置后 guard/watcher 检出 `config_changed`、Vite 退出、清理 CLEAN
  - 实测：Mode B off 13 项 PASS；Mode B local-stub 14 项 PASS；Mode A off 17 项 PASS（103 条路由探针）；Mode A local-stub 18 项 PASS；Mode A `--fault-inject vite-config` 18 项 PASS（fault detected）；Mode A local-stub `--timeout 0.001` 失败注入清理 CLEAN；`unittest test_ai_local_stub.py` 7 tests OK；Go `internal/db`、`internal/config`、`internal/server -run 'TestE2E|TestHandler_SetPassword'` 通过
  - 已知边界（UNKNOWN）：Vite guard 未实现完整递归 node_modules 内容哈希、动态 import 与 FS 读取白名单、Worker 内 fs/import 隔离；`fs.watch` 未覆盖原生 inotify 溢出/IN_IGNORED 细粒度诊断；Mode A 仍使用现有预构建 `frontend/dist` 构建 Go 二进制

- **E2E AI Local-Stub 与 Harness 集成（阶段 10.1B）**
  - 新增 `frontend/tests/pet/stage10_1a/ai_stub.py`：仅绑定 `127.0.0.1` 的 OpenAI 兼容 `/v1/chat/completions` 本地桩，支持 SSE/非流式、`normal/empty-stream/empty-content/error/timeout/slow/cancel-ready` 场景队列、token 保护控制面（healthz/scenario/state）与脱敏计数；日志只记录元数据，不记录请求正文/Authorization/控制 token/密码
  - `frontend/tests/pet/stage10_1a/e2e_harness.py`：新增 `--ai-mode` / `WB_E2E_AI_MODE`（仅 `off`/`local-stub`，`real`/未知拒绝）；按模式生成临时配置（显式关闭 tools/thinking/memory_extract/embedding/mcp/code）并执行 `preflight_ai_config`（拒绝 `${AI_*}`、`https://`、非 loopback/多 gateway）；local-stub 时复制并启动 `<runRoot>/ai-stub.py`（最小 env、`WB_E2E_ROLE=ai-stub`），校验 healthz/PID/UID/cmdline/cwd/environ/socket 归属，按 PID+starttime 清理并纳入残留扫描/`cleanup.json`
  - 场景校验：正常 200 合法 intent；empty-stream 502/50201；empty-content 502/50202；error 500 → 502/50201 且无上游/密钥泄漏；timeout 4500ms → 504/50401（4.0s）；非法请求 Go 前置 400 且不触 stub；重复+并发 2 请求均 200 且 `maxConcurrent=2`；客户端断开触发 stub `canceledRequests` 增加且 `activeRequests=0`；`/__stub/state` 与日志脱敏断言
  - 新增 `frontend/tests/pet/stage10_1a/test_ai_local_stub.py`：7 项 preflight/场景校验单元测试；新增 `frontend/src/pet2d/docs/STAGE10_1B_AI_LOCAL_STUB_IMPLEMENTATION_REPORT.md`
  - 实测：off 模式 13 项检查全 PASS；local-stub 模式 14 项检查全 PASS（`UI_LOGIN_AI_STUB`、`cleanupStatus=CLEAN`、无残留）；`--ai-mode real` 直接失败；local-stub `--timeout 0.001` 失败注入清理 CLEAN 且保留现场与 `artifacts/cleanup.json`

- **E2E 只读探针接入配置与 loopback 绑定（阶段 10.1A-2 Phase 0 切片 1）**
  - 配置：`server.host` 新增监听地址（空保持全接口兼容）；`server.e2e` 新增 `enabled/run_id/instance_nonce/init_guard/expected_db_dev/ino/expected_db_dir_dev/ino`；启用时校验 host 必须为 `127.0.0.1` 或 `::1`、nonce 为 64 位 hex、run_id/init_guard/预期 DB 身份齐全，否则启动 fail-fast
  - 启动：`main.go` 按 `server.host:port` 监听；`server.e2e.enabled=true` 时以 `instance_nonce` 启用只读探针 `/api/__e2e/routes`、`/api/__e2e/route-probe`（请求头 `X-E2E-Nonce` 常量时间校验、不回显 nonce）
  - 探针：路由发现/匹配改为基于 `ctx.Application().GetRoutesReadOnly()` 的只读路由表，不执行 handler、不读写业务 DB
  - 校验：新增 `TestE2EConfigValidate`、`TestLoad_E2EMerge`；`TestE2ERouteDiscoveryAndProbe` 通过；`go build ./cmd/workbench/` 通过

- **E2E Harness 清理状态与残留核验（CLEAN/CLEANUP_FAILED）**
  - `frontend/tests/pet/stage10_1a/e2e_harness.py`：启动后立即记录后端 starttime（进程身份校验失败时仍可按自有子进程 PID+starttime 清理，避免泄漏）；清理后执行残留核验（扫描 `/proc/*/environ` 不含本次 `WB_E2E_RUN_ID`、后端与 CDP 端口无 LISTEN inode、Chrome 进程树全部终止），结果写入 `cleanupStatus`（`CLEAN`/`CLEANUP_FAILED`）与 `residual`；清理不成立时即使主流程通过也判失败并保留 runRoot；失败/保留现场时在 `artifacts/cleanup.json` 落盘清理摘要
  - 实测：成功路径 `cleanupStatus=CLEAN`、runRoot 删除；`--timeout 0.001` 启动超时失败注入下后端被终止、残留为空、`cleanupStatus=CLEAN`、runRoot 保留且 `artifacts/cleanup.json` 存在

- **E2E Harness Chrome CDP 真实登录页 UI 测试**
  - `frontend/tests/pet/stage10_1a/e2e_harness.py`：临时 config 补齐 SPA `routes`（含 `/login: "__spa__"` 等，否则同源访问 `/login` 落入 API 鉴权返回 401）；新增无头 Chrome 启动（随机 CDP 端口、runRoot 内独立 profile/HOME/XDG、日志 `logs/chrome.log`）；CDP socket 持有者全部为 Chrome 进程树成员且同 UID/exe 校验
  - 真实登录流程：加载 `http://127.0.0.1:<port>/` → 等待登录页 `#account/#password/.login-submit` 渲染 → 原生 setter 触发 Vue v-model 输入初始管理员邮箱/密码并真实点击提交 → 等待 token 写入 `localStorage['workbench_auth_token']` 且跳转到非 `/login` 页面 → 用浏览器内真实 token 调 `/api/userinfo` 核对 admin 邮箱；断言观察到真实 `POST /api/login` 与 `/api/userinfo` 请求、无 fetch mock 注入、无 Console error / Runtime exception
  - 清理：按 Chrome 进程树逐成员（PID+starttime+同 UID）SIGTERM→SIGKILL 并回收，验证 CDP 端口与进程退出
  - 实测：重新构建 binary 后 harness 12 项检查全部 PASS（`UI_LOGIN_PASSED`），Chrome 与后端均正常清理、runRoot 已删除

- **E2E Harness 服务就绪与 AI-off 边界校验**
  - `frontend/tests/pet/stage10_1a/e2e_harness.py`：Phase R 增加 `service_readiness`（`GET /` 返回 embed HTML 含 `id="app"`；无 token `GET /api/userinfo` 返回 401/code 40102）；Phase I 后增加 `aiOffBoundary`（带真实登录 token 调用 `POST /api/pet/think` 返回 503/code 50301，确认 AI 关闭无上游请求）
  - 实测：重新构建 binary 后 harness 11 项检查全部 PASS（`CLOSED_AUTHENTICATED`）

- **E2E Harness Phase I 初始化/登录闭环与守卫路径审计隔离**
  - `frontend/tests/pet/stage10_1a/e2e_harness.py`：Phase R 只读校验后增加 `phase_i_initialize`——再次核验 identity `OPEN/persisted`；错误 setupToken 拒绝且保持 OPEN；单发 `POST /api/set-password` 创建初始管理员（校验 token/admin 角色/组织）；后置 identity `CLOSED/persisted` 复核与 DB main/WAL/SHM/边车锁 fd 计数不变复核；真实 `/api/userinfo` 校验管理员邮箱/平台超管/组织 `Acme` owner 角色；`POST /api/login` 获取真实 token；`GET /api/admin/users` 列表含初始管理员；CLOSED 后再次 `set-password` 返回 403 且身份仍 CLOSED
  - `internal/server/audit.go`：E2E 初始化守卫启用时跳过 `/api/set-password` 审计写入，避免 OPEN 初始化前错误/失败请求先写 `audit_logs` 导致 Step A 空业务表校验失败与提前写库
  - 校验：`internal/server` 全量通过（23.3s）；`go build -tags sqlite_fts5` 后 harness 实测 10 项检查全部 PASS（`CLOSED_AUTHENTICATED`），SIGTERM 正常退出、runRoot 已清理

- **E2E Harness Phase 1 核心切片（Phase R 只读 Mode B 骨架）**
  - 新增 `frontend/tests/pet/stage10_1a/e2e_harness.py`（Python 标准库）：环境检查（Linux `/proc`、最外层 PID namespace、无 hidepid）；dirfd/`O_EXCL`/`O_NOFOLLOW` 创建 `runRoot(0700)/data(0700)/test.db(0600)` 并记录 dev+ino；生成 0600 临时 config（`server.host=127.0.0.1`、随机端口、`server.e2e` 身份字段、关闭调度/邮件/AI）并计算原始字节 SHA-256；HOME/XDG/runId/role 隔离启动真实 Go 后端并写入 `logs/backend.stdout.log`
  - 独立校验：`/proc` 进程身份（UID/cmdline/cwd/environ/starttime）、稳定扫描 `/proc/net/tcp(|6)` LISTEN inode 与全可见 PID fd 持有者集合恰好目标 PID、`/proc/<pid>/fd` 中 DB main/WAL/SHM/边车锁各恰好 1 个且 inode 独立
  - 只读探针：`GET /api/__e2e/identity` v2 固定 12 字段/值复算（configSha256、dbPathHash）/nonce 不回显/错误 nonce 拒绝；`GET /api/__e2e/routes` 与无副作用 `route-probe` 校验
  - 清理：SIGTERM→等待→SIGKILL + waitpid 回收，仅清理 starttime 匹配的已验证 PID；成功销毁 runRoot，失败保留现场；`--binary/--timeout/--keep` 参数
  - 实测：`go build -tags sqlite_fts5 -o /tmp/wb-e2e-bin ./cmd/workbench/` 后执行 harness，9 项检查全部 PASS（`READY_READONLY`），SIGTERM 正常终止、runRoot 已清理
  - 未包含（后续切片）：Vite 冻结配置/运行时守卫/父目录 watcher/代理身份、AI stub、Chrome CDP 与 `cdpAllowedHolders`、完整取消状态机/CLEANUP_FAILED/OUTCOME_UNKNOWN、Phase I/II 初始化与登录

- **docs(stage 10.1A-2)**：新增 `frontend/src/pet2d/docs/STAGE10_1A_2_PHASE0_SERVER_IMPLEMENTATION_REPORT.md`，汇总 Phase 0 服务端 12 个切片的实现清单、测试验证结果、与设计口径的偏差及未完成项（Harness Phase 1/2、dirfd/openat2、WAL/SHM 缺失策略等）

- **E2E Phase 0 关键行为验证补齐（阶段 10.1A-2 Phase 0 切片 12）**
  - 新增 `TestE2EConnBeginTxIsImmediate`：持有一个 guard 事务时第二个连接写入被 SQLite busy 拒绝、回滚后恢复，验证 `_txlock=immediate` 实际生效
  - 新增 `TestOpenE2EVerifiedLegacyDBFailsClosedWithoutMigration`：旧库（无 `e2e_init_state`/`schema_sha256`）走 guard 启动 fail closed，且不迁移、不创建守卫表，旧库仍可正常以 legacy 打开
  - 校验：`internal/db` 全量通过

- **E2E 初始化 DBTX 事务接口补全（阶段 10.1A-2 Phase 0 切片 11）**
  - `internal/db/e2e_init_guard.go`：补齐导出的事务感知方法 `FindUserByEmailTx`、`HasAnyUserTx`、`EmailTakenTx`、`FindUserIDByNameTx`、`FindOrgIDTx`、`EnsureOrgTx`、`EnsureUserOrgTx`、`SeedUserOrgFeaturesTx`、`CreateUserTx`（全部只通过传入 `q DBTX` 执行，不使用 `d.conn`）
  - 校验：新增 `TestE2EInitTxHelpers`（事务内验证用户/组织查询、邮箱占用、初始管理员角色）；`internal/db` 全量、`go build ./cmd/workbench/` 通过

- **E2E 监听前配置未变更校验（阶段 10.1A-2 Phase 0 切片 10）**
  - `internal/config/config.go`：新增 `VerifyExplicitE2EFileUnchanged(path, expectedSHA256)`，监听前重新检查配置文件仍为常规 0600 且 SHA-256 与首次解析一致
  - `cmd/workbench/main.go`：`app.Run` 监听前调用，配置文件被替换/修改则启动 fail closed
  - 校验：新增 `TestVerifyExplicitE2EFileUnchanged`；`internal/config` 测试、`go build ./cmd/workbench/` 通过

- **E2E BROKEN 终态关闭监听与既有 WAL/SHM 校验收紧（阶段 10.1A-2 Phase 0 切片 9）**
  - `internal/server/e2e_init_guard.go`：`latchE2EGuardBroken` 幂等设置 BROKEN 并仅首次触发注册的 shutdown 回调（`SetE2EShutdown`）；`internal/server/server.go` 增加 `e2eShutdown` 字段
  - `cmd/workbench/main.go`：E2E 启用时注册 `app.Shutdown`（2s 超时）为 BROKEN 回调
  - `internal/db/e2e_bootstrap.go`：既有 DB 若存在 `-wal`/`-shm` 但非常规 0600/nlink=1/同 UID，返回 `db_wal_identity_mismatch` fail closed（缺失仍按现状兼容既有重启）
  - 校验：新增 `TestOpenE2EVerifiedRejectsMalformedWALSHM`、`TestE2EInitGuardBrokenInvokesShutdownOnce`；`internal/db` 全量、`internal/server` 的 `TestE2E|TestHandler_SetPassword`、`go build ./cmd/workbench/` 通过

- **E2E WAL/SHM 身份校验、边车锁与进程 umask（阶段 10.1A-2 Phase 0 切片 8）**
  - `internal/db/e2e_bootstrap.go`：guard 路径打开 SQLite 前 `syscall.Umask(0077)`；在 DB 同目录创建/锁定 `e2e-open.lock`（`O_NOFOLLOW`/常规文件/0600/nlink=1/同 UID/inode 不同于 DB，`flock LOCK_EX|LOCK_NB`，冲突返回 `db_locked`）；fresh bootstrap 提交后校验 `test.db-wal`/`test.db-shm` 常规文件/0600/nlink=1/同 UID 并记录 dev/ino，且 main/WAL/SHM 各自 `/proc/self/fd` 恰好 1 个 fd；结果写入 `E2EInitInfo` 的 `WALDev/WALIno/SHMDev/SHMIno`
  - `internal/db/db.go`：`DB` 增加 `lockFile`，`Close()` 同时解锁/关闭边车锁
  - 校验：新增 `TestE2EFreshWALSHMLockIdentity`（WAL/SHM 权限与身份、边车锁存在与 inode 独立、重复 open 因锁失败、释放后可重开）；`internal/db` 全量、`internal/server`（`TestE2E|TestHandler_SetPassword`）、`go build ./cmd/workbench/` 通过

- **E2E 运行期 CLOSED 不变量复验接入管理操作（阶段 10.1A-2 Phase 0 切片 7）**
  - `internal/server/e2e_init_guard.go`：新增 `e2ePostMutationGuard`，复验失败返回 503 并 latch `BROKEN`
  - `internal/server/admin.go`：`POST /api/admin/users`、`PATCH /api/admin/users/{id}`、`DELETE /api/admin/users/{id}` 成功写后调用 CLOSED 不变量复验；不满足（初始管理员被降级/删除/改空邮箱/改名等）即 `closed_invariant_violated` 并进入 fail-closed
  - 校验：新增 `TestE2EValidateClosedInitDetectsViolation`；`internal/server` 全量（23.3s）、`go build ./cmd/workbench/` 通过

- **E2E 启动装配与恢复拆分（阶段 10.1A-2 Phase 0 切片 6）**
  - `internal/server/server.go`：`New` 拆为 `NewAssembleOnly`（只装配结构/静态目录/iris app，不写 DB、不启动后台）与 `RunStartupRecovery(ctx, initState)`；`OPEN` 只做不写业务装配（跳过 markInterruptedRuns/normalize/purge/RAG DDL/调度启动），`CLOSED` 执行 `MarkInterruptedRuns` + 数据清理，`legacy` 保持旧行为
  - `internal/db/db.go`：导出 `MarkInterruptedRuns()`，仅 guard `CLOSED` 启动路径与旧路径使用
  - `cmd/workbench/main.go`：E2E guard 路径改为 `NewAssembleOnly` + `RunStartupRecovery(e2eInit.State)`，非 E2E 仍走 `New`
  - 校验：`internal/db` 全量、`internal/server` 全量（23.2s）、`internal/config`、`go build ./cmd/workbench/` 通过

- **E2E 初始化守卫 Step A/B 与 set-password 门禁（阶段 10.1A-2 Phase 0 切片 5）**
  - `internal/db/e2e_init_guard.go`：定义 `DBTX` 与事务辅助（`InitDataCountsTx`、`CountBusinessRowsTx`、`ValidateClosedInitDataTx`、`ValidateClosedInitTx`、`GetClosedInitSummaryTx`）；`E2EInitStepA` 单事务校验 `OPEN`/身份/空库/空业务表/roles 种子后 CAS `OPEN→INITIALIZING`；`E2EInitStepB` 单事务校验 `INITIALIZING` 后仅插入初始组织/管理员/成员关系与功能种子，写前 `ValidateClosedInitDataTx`、条件更新 `CLOSED + initial IDs`、写后 `ValidateClosedInitTx`，提交失败返回 `ErrE2ECommitUnknown`
  - `internal/server/e2e_init_guard.go`：守卫运行时状态（mutex + `OPEN/INITIALIZING/CLOSED/BROKEN`）；`BROKEN` 后中间件拒绝全部 HTTP（503）；`handleSetPasswordE2E` 仅 `OPEN` 且引导码匹配时执行 Step A→B，失败即 latch `BROKEN`；`E2EValidateClosedInit` 提供 CLOSED 不变量复验入口
  - `internal/server/server.go`、`routes.go`、`e2e_probe.go`：`/api/set-password` 在进入既有用户改密/空密码激活分支前统一走守卫门禁；identity 能力字段改为读取运行时状态快照；BROKEN 时不再提供 identity
  - 校验：新增 `TestE2EInitStepAB`、`TestE2EInitStepBRequiresInitializing`、`TestE2EInitGuardSetPasswordFlow`、`TestE2EInitGuardBrokenBlocksRequests`；`internal/db` 全量、`internal/server` 的 `TestE2E|TestHandler_SetPassword`、`internal/config`、`go build ./cmd/workbench/` 通过

- **E2E 既有 DB 只读分类与状态校验（阶段 10.1A-2 Phase 0 切片 4）**
  - `internal/db/e2e_bootstrap.go`：新增 `OpenE2EVerified`（空库转 `OpenE2EFresh`，既有库转只读分类）；校验 `schema_migrations` 单行 `(31, dirty=0)`、`schema_sha256` 单行且等于 `cc3ac983…`、`e2e_init_state` 单行/协议/`fresh_bootstrap=1`/`db_dev+db_ino` 匹配、DB 仍为 WAL 模式
  - 状态分支：`OPEN` 校验业务表全空（白名单 `schema_migrations`/`schema_sha256`/`app_secrets`/`e2e_init_state`、`roles` 精确 3 行种子、FTS/vec shadow 前缀除外）；`CLOSED` 校验初始管理员（平台管理员/密码/姓名/邮箱）、初始组织、active owner-or-admin 成员关系；`INITIALIZING` 在事务内条件 `UPDATE ... SET state='BROKEN', initial_org_id=NULL, initial_admin_user_id=NULL` 后拒绝启动；`BROKEN`/缺失表/损坏/未知状态一律 fail closed 不写入；`OPEN`/`CLOSED` 校验通过后 `query_only=0`/`foreign_keys=ON` 读回并 `foreign_key_check` 无行
  - `cmd/workbench/main.go`：E2E 启动改调 `OpenE2EVerified`
  - 校验：新增 `TestOpenE2EVerifiedReopenOpen`、`TestOpenE2EVerifiedClosed`、`TestOpenE2EVerifiedInitializingPersistsBroken`、`TestOpenE2EVerifiedBrokenRefused`；`internal/db` 全量、`internal/config`、server `TestE2E`、`go build ./cmd/workbench/` 通过

- **E2E fresh DB 身份校验与单事务 bootstrap（阶段 10.1A-2 Phase 0 切片 3）**
  - `internal/db/e2e_bootstrap.go`：新增 `OpenE2EFresh`——校验 DB 路径规范绝对/常规文件/0600/nlink=1/dev+ino 匹配预期、父目录 dev+ino 匹配、WAL/SHM/journal 不存在、空库无用户表；以 `file:` URI `mode=rw&_query_only=1&_txlock=immediate&_busy_timeout=5000` 单连接打开，校验 `PRAGMA database_list` 路径与 `/proc/self/fd` 中恰好 1 个目标 DB fd
  - bootstrap：读取后校验预期一致（`file:` URI、`query_only=0`/`foreign_keys=OFF`/`journal_mode=WAL` PRAGMA 读回），在单个 `BEGIN IMMEDIATE` 事务内按固定 31 个 `*.up.sql` 顺序执行全部迁移（总项数 62 / 名称序列 / 摘要固定向量 `cc3ac983…` 校验），建 `schema_migrations(31,0)`、`schema_sha256(31, digest)` 与 `e2e_init_state(OPEN, fresh_bootstrap=1, db_dev, db_ino)`；提交后恢复 `foreign_keys=ON`、`foreign_key_check` 无行并读回状态
  - `internal/sqlitevec/vec.go`：新增 `AutoChecked()`（`sync.Once` + 检查 `sqlite3_auto_extension` 返回值），`Auto()` 复用
  - `cmd/workbench/main.go`：`server.e2e.enabled=true` 时改走 `db.OpenE2EFresh`（不调用 `db.Open`，不代建 data 目录），成功后调用 `ConfigureE2EInitGuard(1, true, OPEN, true)` 注册 identity 端点
  - 校验：新增 `TestOpenE2EFreshBootstrap`、`TestOpenE2EFreshRejectsInvalid`（dev/ino 不符、非空库、预存 WAL、错误权限）；`go test -tags sqlite_fts5 ./internal/db/`、`./internal/config/`、`-run TestE2E ./internal/server/`、`go build ./cmd/workbench/` 均通过

- **E2E 身份探针 v2 与显式配置哈希（阶段 10.1A-2 Phase 0 切片 2）**
  - 配置加载：`config.LoadWithRaw` 返回同一次读取的原始字节（`Load` 行为不变）；新增 `ValidateExplicitE2EFile` 校验 E2E 配置文件必须显式存在、规范绝对路径、非符号链接常规文件、权限 0600
  - 启动：`server.e2e.enabled=true` 时校验配置文件并用同一份原始字节计算 `configSha256`，按规范绝对 `database.path` 计算 `dbPathHash = sha256(nonce + "\n" + path)`，记录 `listenAddress`/`pid`/`startedAt` 上下文
  - 探针：新增 `GET /api/__e2e/identity`（v2，`X-E2E-Nonce` 常量时间校验、不回显 nonce）：返回 `identityProtocolVersion/service/runId/pid/listenAddress/configSha256/dbPathHash/startedAt/initGuardProtocolVersion/initGuardEnabled/initEndpointState/initStatePersisted` 固定 12 字段；init guard 能力字段只接受运行时守卫快照（`OPEN|INITIALIZING|CLOSED` 且已持久化），未配置守卫时端点不注册（fail closed），拒绝 `BROKEN`/未持久化状态
  - 校验：新增 `TestE2EIdentityProbe`、`TestLoadWithRawAndExplicitE2EFile`；`go test ./internal/config/`、`go test -tags sqlite_fts5 ./internal/server/ -run TestE2E` 通过；`go build ./cmd/workbench/` 通过

- **AI 审批确认条固定在输入区上方**：审批卡片在长对话 / 已滚动视图里容易被错过（手机端尤其明显），补一条始终可见的确认条
  - `useAIChat` 新增 `pendingApproval` 计算属性：取当前会话最新一个 `approval === 'pending'` 的工具调用，随消息响应式更新；无待确认时为 `null`
  - 新增 `components/ai/AiApprovalBar.vue`（PC 面板与移动端共用，经 `inject(aiChatKey)` 走同一个 `approveToolCall`）：显示「AI 等待确认：<工具名>」+ 本会话内允许（`rememberable` 时）/ 批准 / 拒绝
  - 位置：`AiChat.vue` 的 `.ai-composer-area` 顶部、`MAI.vue` 的消息列表与输入区之间；样式 `.ai-approval-bar` 全部走设计令牌（`--c-warn` / `--c-warn-bg` / `--sp-*` / `--r-lg` / `--fs-2`）
  - 校验：`npm run build`（`check-ui-tokens.mjs` + `vue-tsc --noEmit` + `vite build`）通过

- **桌面宠物 P0 行为与交互升级（对齐灰白虎斑猫规格，过渡模型）**
  - 动画：`rig-cat-glb.py` 扩展为 16 段剪辑——新增 `Sit`（坐姿）、`Stretch`（伸懒腰）、`Groom`（洗脸）、`Look`（好奇张望）、`Paw`（伸爪挥动），`Lie` 更名 `Sleep`，`Pounce` 去除前进位移改为原地；引擎状态映射更新、新增 `paw/stretch` 一次性剪辑配置
  - 交互：鼠标靠近宠物（<230px）自动进入 `look` 并 360° 转身朝向鼠标，`Neck/Head` 骨骼叠加 yaw/pitch 视线追踪（离开 >360px 回 idle）；单击 → `paw` 伸爪 + 气泡 + Web Audio 合成猫叫（`lib/petSound.ts`，静音联动）；双击 → 开心跳跃（`jump`）+ 猫叫；入睡后点击缓慢醒来再说话；随机活动扩展为走动 / 坐下 / 伸懒腰 / 洗脸
  - 菜单：右键菜单新增「坐下 / 伸懒腰 / 洗脸」（含站起切换）
  - 说明：当前 `pet-cat-rigged.glb` 仍为过渡模型（棕虎斑、22 骨、无耳/下颌与 BlendShape）；灰白虎斑猫 `Cat_Pet.glb` 按 Blender 规格后续替换
  - 校验：`pnpm build` 通过；无头 Chrome 验证 Look / Paw / Sit / Stretch / Groom 姿态与状态切换正常、无 JS/控制台报错
- **桌面宠物 M1.5：写实小猫骨骼动画 + 360° 朝向 + 检视模式**
  - 资产：新增 `frontend/scripts/rig-cat-glb.py`，基于 CC0 `pet-cat.glb` 程序化注入 22 根骨骼（Root/Hips/Spine/Chest/Neck/Head/尾×4/四肢各 3 节）、蒙皮权重（腿/尾/头颈/躯干分区 + 平滑过渡）与 11 段动画（Idle / Walk / Run / Jump / Lie / Touch / Drag / Fall / Bump / Puff / Pounce），产出 `pet-cat-rigged.glb`（2.5 MB；本机无 Blender，等效实现决策 B 的绑骨 + 关键帧；原静态文件保留）
  - 引擎 `lib/petEngine.ts`：检测 SkinnedMesh/动画后接 `AnimationMixer`，按状态映射剪辑并 0.18s 交叉淡入，一次性剪辑 `LoopOnce + clampWhenFinished`；`render` 参数改为任意 `heading`（弧度）；炸毛时整体轻微膨胀；无骨骼模型继续走原有顶点形变/PBR 路径
  - 交互 `PetLayer.vue`：小猫角色切到 `pet-cat-rigged.glb`；移动方向 → `heading = atan2(dx, dy)` 最短路径 360° 转向（上/背对、下/朝向镜头、左右侧身）；骨骼模型禁用旧 CSS 晃动避免叠加；右键菜单新增「360° 检视」（拖拽旋转模型查看全身）、「跳一下」「扑一下」「炸毛」；休息/睡眠改用卧姿 `Lie` 剪辑
  - 校验：`pnpm build` 通过；无头 Chrome 加载骨骼小猫（`has-skel`）截图验证待机 / 行走（四肢摆动、尾巴竖起）/ 趴卧 / 腾空跳跃 / 炸毛 / 扑击姿态正常，无 JS/控制台报错
  - 文档：`docs/12-pet-design.md` 状态、M1.5 行、资产清单与决策 B 实现方式同步；`CREDITS.md` 记录派生来源
- **桌面宠物设计完备化（docs/12）**：补齐 360° 写实小猫骨骼动画规格（Blender 绑骨 + 动画剪辑清单：跑/走/跳/趴/卧/睡/扑/摸头/拖拽/炸毛/剧幕）、视口边缘屏幕震动、DOM 组件碰撞歪斜回弹（独立 CSS 变换属性 + 弹簧回正，淘气程度 calm/normal/chaos）、剧幕系统（撕屏离场/回归、屏幕长树跳下、炸毛/裂痕/粒子/互斥锁）、AI 行为剧本协议与 M1.5–M5 分期；确认骨骼模型走 B（现有写实猫绑骨）、剧幕随机触发但仅 M4 AI 思考上线后由 AI 决策触发（此前仅调试面板手动）、组件碰撞默认 normal 档

- **桌面宠物写实模型肢体动画：顶点着色器程序化骨骼形变**
  - 小猫（`rig: 'quadruped'`）：在 `lib/petEngine.ts` 通过 `onBeforeCompile` 注入顶点形变——对角步四足步态（前/后腿按区域绕髋部旋转摆动、前摆抬爪）、尾巴侧摆/下垂、头颈转向与点头（避开前腿顶点）、胸腔呼吸；身体起伏/左右倾改由步态相位驱动，与腿相位同步，`walk / run` 幅度与频率不同；参数平滑过渡（进出移动不跳变）
  - 水豚（`rig: 'sit'`）：坐姿头颈转动/点头与呼吸微动，避免拉扯坐姿身体
  - 机器人仍走原节点级动画；`PetLayer` 按角色传入 `rig` 选项
  - 校验：`pnpm build` 通过；无头 Chrome 验证着色器编译通过、无 JS/Shader 报错，小猫行走截图确认腿部/尾巴姿态变化且无破面
- **桌面宠物写实化：CC0 写实小猫 / 水豚 GLB + PBR 写实渲染**
  - 模型：接入 Mint（mint.gg）CC0 1.0 写实模型（无需署名、可商用，来源记录 `frontend/src/assets/pet/CREDITS.md`）：`pet-cat.glb`（Realistic Kitten，19,846 面 / 2.1 MB，内嵌 PBR 贴图，默认角色）、`pet-capybara.glb`（Sitting Capybara，19,280 面 / 2.4 MB）；程序化水豚输出改名 `pet-capybara-proc.glb` 且脚本默认不再生成，避免覆盖写实模型
  - 角色选项改为「小猫 / 水豚 / 机器人」，默认小猫；`PetLayer` 画布/命中区由 148 放大到 176px（`PET_W 176 / PET_H 182`）
  - 引擎升级 `lib/petEngine.ts`：RoomEnvironment 程序化环境反射（PMREM）、ACES Filmic 色调映射、PCF 方向光阴影 + `ShadowMaterial` 接地阴影、轮廓光；写实单网格模型自动居中/按高度归一化/脚底对齐并做整体姿态动画（转向、行走起伏、前倾、呼吸、按压、抛飞晃动）；检测 `PetRoot/Head` 节点时仍走占位机器人节点级动画；Three.js 阴影类型改用 `PCFShadowMap`（r187 移除 PCFSoftShadowMap）
  - 校验：`pnpm build` 通过；无头 Chrome 分别加载小猫 / 水豚角色截图确认写实渲染、朝向与阴影正常，无 JS 报错；`docs/12-pet-design.md` 同步角色表与渲染说明
- **桌面宠物 M1：正式前端内嵌 Three.js + GLB 3D 伙伴**
  - 依赖：新增 `three`（运行时按需动态加载，独立 chunk）与 `@types/three`（dev）
  - 模型：`frontend/src/assets/pet/pet.glb`（程序化占位 3D 机器人，约 155 KB；由 `frontend/scripts/gen-pet-glb.py` 生成，节点按 `PetRoot/Body/Head/ArmL/ArmR/FootL/FootR/EyeL/...` 命名，替换为真实猫模型时保留同名节点即可复用眨眼/摆臂/迈步/歪头动画）
  - 组件：`components/pet/PetLayer.vue` 挂到 `App.vue`；`lib/petEngine.ts` 负责 Three.js 场景、GLB 加载、PBR 材质光照与节点动画；无 WebGL / 加载失败降级为平面 SVG 角色
  - 行为：全视口漫游（walk/run/idle/睡眠）、点击摸头、拖拽抛出（重力/回弹/碰边）、双击占位提示（AI 对话 M2 接入）、右键菜单（摸摸头 / 休息 / 漫游 / 静音 / 设置 / 关闭宠物）、键盘 Enter/Space；不拦截页面操作（层 `pointer-events:none`，仅宠物本体接收事件）
  - 设置：默认关闭；关闭态右下角「桌面伙伴」入口，弹窗内可开关启用 / 允许漫游 / 静音、重置位置；配置持久化 `localStorage['wb-pet-settings']`
  - 令牌：`--z-pet: 930`（高于侧栏、低于通知与弹窗）；组件样式全部走语义/刻度令牌，通过 `check-ui-tokens` 门禁
  - 校验：`pnpm build`（令牌门禁 + `vue-tsc` + `vite build`）通过；构建产物启动静态服务 + 无头 Chrome 实测启用/3D 渲染/点击/菜单/关闭/持久化通过、无 JS 报错；`docs/12-pet-design.md` 与 `docs/README.md` 同步
- **桌面宠物新角色：水豚吉他手占位 GLB + 设置角色切换**
  - 模型：`frontend/src/assets/pet/pet-capybara.glb`（由 `gen-pet-glb.py` 程序化生成，暖棕水豚抱吉他；沿用 `PetRoot/Head/ArmL/ArmR/FootL/FootR/EyeL/...` 节点约定，眨眼/摆臂/迈步/歪头/嘴型切换均可复用）
  - 角色选择：`PetSettings` 新增 `character: 'robot' | 'capybara'`（存 `wb-pet-settings`），设置弹窗「角色」分段切换；切换时销毁旧 WebGL 引擎并按角色 GLB 重建画布，旧请求竞态用 generation 丢弃
  - 文档：`docs/12-pet-design.md` 新增角色候选表（忍者猫 / 水豚吉他手 / 机器人）与皮肤切换说明

- **桌面宠物入口调整与 AI 对话避让**
  - 新增 `composables/usePetUi.ts` 共享 `petSettingsOpen`；`AiChat.vue` 头部动作区新增「桌面宠物设置」`IconButton`（剧场/新对话/收起旁，桌面端），点击打开桌面伙伴设置弹窗；原右下角入口与右键菜单保留
  - 解决与 AI Chat 重叠：`--z-pet` 由 930 调到 890（低于 FAB dock 898 与弹窗），宠物层不再盖住 AI 面板/悬浮按钮；`PetLayer` 新增避让区（`.ai-panel` 与 `#fab-dock`，200ms 刷新），漫游选点与每帧移动均避开，AI 面板打开时宠物自动挪到最近空白位置（节流提示「我挪一下，不挡你聊天」）；默认出生点改为视口 36% 处；关闭态「桌面伙伴」入口右移避开 AI FAB

- **新增桌面宠物 M0 行为原型 `frontend/prototype/pet.html`**：单文件零依赖（符合 `frontend/prototype/README.md` 规范），**内置迷你 WebGL 引擎实时渲染 3D 机器人**（球/柱/圆锥程序化几何、Blinn-Phong 光照、眨眼/摆臂/迈步/歪头/思考脉动，无 WebGL 降级 SVG）+ 全视口漫游状态机；单击摸头、拖拽抛出（重力/回弹/碰边）、双击本地模拟对话、右键菜单（休息/漫游/静音/隐藏）；HUD 原型控制面板支持主动程度（安静/正常/活跃）、模拟事件（站内信/任务成败/待办到期）触发思考流程与状态日志；背景模拟页面验证宠物层不拦截页面点击与输入；已用无头 Chrome 验证 3D 渲染、点击/拖拽/对话/菜单、移动端无横向溢出且无 JS 报错。`docs/12-pet-design.md` 状态与 M0 行同步

- **新增 `docs/12-pet-design.md`（桌面宠物设计稿，未实现）**：确定 Web 内嵌、3D 渲染（Three.js + GLB）、全视口自由漫游、点击/拖拽/双击/右键交互、基于现有 AI 网关的自主思考（事件驱动 + 周期自省、冷却与打扰预算、`POST /api/pet/think`、白名单 JSON 动作协议、只传统计摘要）、模块拆分与 M0–M3 分期；`docs/README.md` 目录树/编号表/`docs v3.03` 同步

- **M2 批 2（M2 完成）：P1 基础组件落地 + `PromptModal` 去 Element Plus + `CcTokenInput` 令牌化**
  - 新增 7 个基础组件（全部 `<style scoped>`、零 hex / 零 `rgb()` / 零旧变量）：
    - `components/ui/Select.vue`：原生 `<select>` 统一样式包装（不引入 Element Plus 下拉，下拉实现收敛为一种）；props `modelValue` / `options`（`{label,value,disabled}`）/ `placeholder` / `disabled` / `size`（sm/md），无 `options` 时渲染默认插槽 `<option>`，`change` 按原始类型回传 `number` 或 `string`
    - `components/ui/Segmented.vue`：props `modelValue` / `options` / `size`（sm/md），`role="group"` + `aria-pressed`，视觉承接 `.td-seg`（3px 内距 / 11px 圆角 / 选中强调色底与内描边）
    - `components/ui/Empty.vue`：props `title` / `description` / `size`（sm/md）+ `icon` / `default` / `actions` 插槽，`role="status"`
    - `components/ui/Spinner.vue`：props `size`（sm 12 / md 16 / lg 24）/ `label`（默认「加载中」），`role="status"`，`prefers-reduced-motion` 下降速
    - `components/ui/DataTable.vue`：props `columns`（`{key,label,width?,class?,align?,mono?}`）/ `rows` / `rowKey`（字段名或函数）/ `activeKey` / `clickable` / `loading` / `loadingText` / `emptyText` / `emptyHint`；`cell-<key>` 作用域插槽（`row`/`value`/`index`）、`detail` 展开行插槽、`empty` 插槽、`row-click` 事件；视觉承接 `.data-card` / `.data-table` / `.data-row` / `.data-detail` / `.data-empty` 骨架
    - `components/ui/Tooltip.vue`：props `content` / `placement`（top/bottom/left/right）/ `disabled`，纯 CSS hover + `focus-within` 显示，`role="tooltip"`，反色表面取 `--c-text` / `--c-bg-screen`，`z-index: --z-context-menu`
    - `components/ui/Popover.vue`：props `modelValue`（`v-model`）/ `placement`（bottom-start/bottom-end/top-start/top-end）/ `padded`，`content` 插槽 + Teleport 到 body + fixed 定位（视口内钳制、resize/scroll 重算）、点外部 / Esc 关闭
  - `components/modal/PromptModal.vue`：去掉 `<el-input>` / `<el-button>`，改 `Input`（`Input.vue` 新增 `defineExpose({ focus, select })` 供 ref 聚焦）+ `Button`（secondary / primary），交互与 `window.openPrompt` 入口不变
  - `components/ui/CcTokenInput.vue`：颜色 / 阴影 / 圆角 / 字体改为语义令牌（`--c-border` / `--c-accent-bg` / `--c-err-bg` / `--c-bg-raised` / `--c-text*` / `--sh-popover` / `--r-sm|md|lg` / `--fs-code` 等），新增 L2 令牌 `--sh-popover: 0 14px 36px rgba(15, 20, 40, .18)`（`styles/tokens/components.css`）
  - 文档同步：`docs/11-ui-design-system.md` §4.1 补 P1 组件与 PromptModal / CcTokenInput 实际 API 与状态、§8 把 M2 标为已完成；`docs/README.md` `docs v2.84` 记录
  - 校验：`pnpm build`（`vue-tsc --noEmit` + `vite build`）通过；`components/ui/` 全量 grep `#hex` / `rgba?()` / 旧令牌引用均为 0；`<el-*>` 仅剩 `ShareModal.vue`（13 处）与 `TodoView.vue`（3 处），归 M4 包装回收

- **M2 批 1：P0 基础组件落地（`components/ui/`）+ 弹层外壳去硬编码色值**
  - 新增 L2 组件令牌 `frontend/src/styles/tokens/components.css`（`--sh-sheet` / `--sh-drawer` / `--toast-bg` / `--toast-fg` / `--sh-toast`），在 `main.ts` 加载顺序中位于 `tokens/layout.css` 之后、`themes/index.css` 之前
  - 新增 9 个基础组件（全部 `<style scoped>`、零 hex / 零 `rgb()` / 零旧变量，颜色走语义令牌与 `color-mix()`，常用尺寸走刻度令牌；个别沿用原组件像素值不合理的留待 M3 归并到刻度）：
    - `components/ui/Button.vue`：`variant`（default / primary / secondary / ghost / danger / danger-ghost）、`size`（sm 26 / md 34 / lg 40）、`disabled` / `loading` / `type`、`icon` 插槽，loading 内置旋转指示并尊重 `prefers-reduced-motion`，`:focus-visible` 焦点环
    - `components/ui/IconButton.vue`：`label` 必填（同时作 title / aria-label）、`size`（sm 24 / md 32）、`disabled` / `active`（`aria-pressed` + 选中态）
    - `components/ui/Input.vue` / `Textarea.vue`：`modelValue` + `update:modelValue` 受控输入，支持 `placeholder` / `readonly` / `disabled` / `mono`（Textarea 另有 `rows`），外观对齐原 `.form-input`
    - `components/ui/Field.vue`：`label` / `hint` / `error` / `for` + `label` 插槽，error 以 `role="alert"` 替代 hint
    - `components/ui/Tag.vue`：`tone`（neutral / accent / ok / warn / err / info）+ `dot`，映射 `--c-accent/ok/warn/err/info` 语义令牌，高取 `--tag-h`
    - `components/ui/Card.vue`：`title` / `as`（默认 `section`）+ `header` / `actions` / `footer` 插槽，表面 / 边框 / 分隔取语义令牌
    - `components/ui/Switch.vue`：`modelValue` + `update:modelValue`、`disabled` / `label`，`role="switch"` + `aria-checked`，视觉承接桌面弹窗 `.switch`（30×17）
    - `components/ui/Toast.vue` + `composables/useToast.ts`：全局 Toast 唯一实现（原 `#toast` + `.toast` 全局样式删除，`App.vue` 改挂 `<Toast />`；`lib/common.ts` 的 `showToast` 保留为委托入口，旧页面零改动；新代码可用 `useToast()`，新增 `kind` 字段预留状态样式）
  - 清理外壳组件硬编码色值：`ModalShell.vue`（`background` → `--c-bg-screen`、`border-radius` → `--r-md`、`box-shadow` → `--sh-modal`；移动端 sheet 的 `#ffffff` / `var(--border)` / 内联阴影 → `--c-bg-raised` / `--c-border` / `--sh-sheet`）、`DrawerShell.vue`（`--dw-screen` / `--dw-line` / `--dw-line-soft` / `--dw-text` / `--dw-mute` / `--dw-hover` / `--dw-c` 与内联阴影 → 语义令牌 + `--sh-drawer`，动效改 `--dur-base` / `--dur-fast` / `--ease-standard`，尺寸取 `--ctl-sm` / `--r-md` / `--fs-6`）、`ConfirmHost.vue`（文案色 `--text` → `--c-text`）
  - 文档同步：`docs/11-ui-design-system.md` §2.2 目标树补 `tokens/components.css`、§2.3 现行加载顺序补该文件、§4.1 组件清单标记 P0 与外壳清理为已有并写明实际 props、§8 M2 标为进行中（P0 完成、P1 待做）；`docs/README.md` `docs v2.83` 记录
  - 校验：`pnpm build`（`vue-tsc --noEmit` + `vite build`）通过；新增 / 清理的 `components/ui/` 12 个文件 grep `#hex` / `rgb()` / 旧令牌引用均为 0

- **新增 `docs/11-ui-design-system.md`（UI 设计系统规范，仅文档）**：为「全系统组件统一、后续整体换样式换 UI」定下分层与单一事实源——L0 原始色板 → L1 语义令牌 → L2 组件令牌 → L3 基础组件（`components/ui/`）→ L4 业务组件/页面，依赖方向单向、视觉值只允许出现在令牌/主题/皮肤层
  - 现状基线（2026-12-15）：72 个 `.vue` 中 58 个带 scoped 样式；48 个文件 358 处 hex、332 处 `rgb()/rgba()`、约 3514 处 px、565 处 `font-size`、371 处 `border-radius`；5 个全局 CSS 共 5611 行；令牌三套并存（`style.css` 旧变量、`desktop.css` `--dw-*`、`mobile.css` `.m-app/.aurora-theme`）；47 处裸 `z-index`、16 处 `!important`；3 个 `.vue` 直接用 Element Plus（`PromptModal`/`ShareModal`/`TodoView`）、12 条 `.el-*` 覆盖
  - 令牌契约：L1 颜色语义集（bg/text/border/accent/ok/warn/err/info/overlay/focus/code）+ 间距/圆角/字号/行高/字重/阴影/动效/层级/控件高度/图标/断点刻度；给出 `--dw-*` 与旧变量的去向映射（皮肤类 → `--skin-*`、文档/语法高亮 → `--md-*`/`--hl-*`、`--dw-w` 叠色废止改具名叠色令牌或 `color-mix()`、半透明卡片改不透明 `--c-bg-raised`）
  - 基础组件：清单与优先级（Button/IconButton/Input/Field/Tag/Card/Toast 等 P0，Select/Segmented/Empty/Spinner/DataTable 等 P1，既有 ModalShell/DrawerShell/ConfirmHost 等 P2、待建 DatePicker/MarkdownView）、通用契约（variant/size/状态/插槽事件/无障碍/业务边界）、Element Plus 仅允许在 `components/ui/` 包装、主题映射集中在 `themes/<name>/element.css`
  - 换肤机制：`<html data-theme data-color-scheme>`，主题 = `styles/themes/<name>/`（light/dark 全量令牌 + 可选 skin.css + meta.ts；`styles/tokens/contract.css` 声明必选集合），验收判据是「换肤提交不改 `views/` 与业务 `components/`」；10 条禁止项（R1–R10）与检查脚本口径、M0–M5 迁移路线（令牌收口 → 基础组件沉淀 → 去硬编码 → EP 收口与门禁 → 新皮肤验证）
  - 文档同步：`docs/03-design.md` §12 精简为速查表并链接 11（原 §12.1–§12.5 并入 11）；`docs/README.md` 收录 11（§2 目录树与编号表、§3.2 基线、§4 v2.81 更新记录、§5.2 触发规则增加「基础组件/令牌/主题/页面样式」一行）；根 `CHANGELOG.md` 记本条

- **任务列表页 + 紧凑 AI JOBS 侧栏按最新原型 1:1 落进正式系统**
  - **全局 Activity Bar 保持系统原样**；AI JOBS 侧栏（`AiJobsSidebar.vue` 重写）沿用系统共享侧栏组件与可拖拽宽度（`DefaultLayout.vue` 的 `useSidebarResize`，180–600px 拖拽持久化、折叠把手与移动端 280px 抽屉；紧凑样式自适应任意宽度）：`AI JOBS + 数量` 头部（layout 原有）→ 主按钮「新建任务」→ `任务 / 运行` 分段导航（运行数字取 `listPipelineRuns(50).length`）→ 侧栏筛选框（与主区搜索通过 `composables/useAiJobsUi.ts` 的 `aiJobsQuery` 双向联动）→ 紧凑任务项（39px：状态点 + 名称 + 公共标 / 频率 + 启停，选中左侧强调条、停用置灰、运行中/失败点色）→ 底部启用进度条（`N / M 启用` + 细条）；列表页点侧栏任务为“预览选中”（不跳详情），详情/运行页点任务跳转 `/jobs?id=`
  - **列表页 `AiJobsView.vue` 重排为全屏两栏**（去掉 PageTopbar + 旧三栏）：crumb + hero（标题 + 调度器正常 / N 个任务·M 个启用 pill + 说明 + 搜索框 + 运行记录 + 新建任务）+ 两栏 = 列表卡 + 338px 右栏；列表卡 = 标题/计数 + 筛选 Tab（全部 / 已启用 / 已停用实时计数）+ 按下次执行 + 6 列紧凑行（图标 / 名称+公共标+提示词单行省略 / 人读频率+cron / 下次执行 / 状态 pill+最近时间 / 启用开关调用 `PUT /api/jobs/:id` 并刷新侧栏进度）+ 底部统计；空态覆盖无任务 / 搜索无结果 / 筛选无结果；保留观察任务引导条
  - **右栏（338px）**：任务头（图标/名称/启用与 target pill/cron）+ 分组 Tab「最近运行（计数） / 概览」+ 底部固定操作（编排工作台 / 立即执行 / ↗）；最近运行 = 耗时·步骤·结果三统计 + 最近一次步骤时间线（状态点/id/uses/状态/耗时）+ 提示条 + 历史运行列表（失败/任意 error 状态统一显示红色「失败」pill，错误文本单行省略悬停可见，点一条跳 `/runs?run=<pipelineRunId>`）；概览 = 任务指令 Prompt + 调度（频率/下次/重试/最近）+ 投递与预授权 tags + 说明
  - 共享状态 `useAiJobsUi.ts`：`aiJobsQuery`（主区/侧栏搜索联动）、`aiJobsPreviewId`（侧栏与主表共用选中，`watch` 统一加载该任务最近 10 条执行记录，侧栏点选也会刷新右栏统计/时间线/历史）；`loadJobs` 在选中任务失效时回退首个任务
  - 响应式：`>1180px` 页面不滚、列表与右栏各自内部滚动；`≤1180px` 保留完整侧栏列表，右栏下移、页面内部滚动；`≤720px` 隐藏频率/下次执行列；`≤640px` 行压缩为图标+名称+状态+开关
  - 校验：`npm run build`（含 vue-tsc）通过；临时 Vite 页 + memory router + mock `/api/jobs*` / `/api/pipeline/runs` 加载真实 `AiJobsView` + `AiJobsSidebar`：1440×900 页面不滚动、侧栏 8 项（39px）、列表 8 行紧凑（行高修复：右栏 Prompt 样式改为 `.ajl-promptbox`，避免与行 `.ajl-prompt` 冲突）、右栏 3 条历史/2 步时间线；侧栏搜索「周报」与主区双向联动命中 1 条；点侧栏 A股收盘总结不跳路由，主表/侧栏/右栏三处高亮同步且右栏统计刷新为 41s/3 步；概览 Prompt/调度/投递 tags 正常；开关启用任务 8 发 `PUT /api/jobs/8` 后 hero 变 8/8、侧栏进度 8/8；筛选已停用空态；点历史运行跳 `/runs?run=run-a2`；1080×800 侧栏仍 204 列表全宽、右栏下移无横向溢出；点「编排工作台」进入 `/jobs?id=2` 工作台正常（2 节点/三 Tab）；全程无 JS 异常

- **修正原型响应式断点（侧栏列表在 1080 左右窗口也可见）**：之前 `≤1180px` 就把 AI JOBS 侧栏自动收成 52px 图标列，1080 宽窗口下看不到重设计的侧栏任务列表；现在两个原型都改为：
  - `>1180px`：全局 Activity Bar(56) + AI JOBS 侧栏(204) + 主区两栏（列表 + 338 右栏 / 画布 + 338 检查器）
  - `≤1180px`：**保留完整 AI JOBS 侧栏列表（204）**，主区内部滚动、右栏/检查器堆叠到下方，列表/画布获得整行宽度
  - `≤900px`：侧栏才自动收成 52px 图标列；`≤720px` 列表隐藏频率/下次执行列；`≤640px` 隐藏 Activity Bar、侧栏 48px
  - 验证：列表原型 1080×800：Activity 56 / 侧栏 204（8 项列表可见）/ 列表 773 满宽 / 右栏下移，主区内部滚动、无横向溢出；1440 保持 790+338 两栏、页面不滚动；900 宽侧栏 52 图标列；工作台原型 1080：侧栏 204（4 项）、画布 773×440（90%）、检查器下移；1440 保持 790+338；均无 JS 异常

- **原型外壳按系统真实结构重做（全局 Activity Bar + AI JOBS 侧栏）**
  - 之前两版原型把全局 Activity Bar 与 AI JOBS 侧栏合并成一条侧栏，没有对齐系统现有左侧栏体系；现在 `docs/jobs-list-redesign-prototype.html` 与 `docs/pipeline-studio-redesign-prototype.html` 都改为三列外壳：最左 56px 深色 **全局导航 Activity Bar**（W logo / 首页 / 文件 / Todo / 定时(active) / 收件箱(未读角标 2) / 管理 / 底部头像 Y）+ 204px **重设计的 AI JOBS 侧栏**（`AI JOBS` + 数量徽标 → 绿色「新建任务」按钮 → `任务 / 运行` 分段导航（带计数）→ 侧栏筛选框（与主区搜索联动）→ `任务列表` 标签与紧凑任务项（状态点 + 名称 + 公共标 / 人读频率 + 启停，选中左侧强调条、停用置灰）→ 底部启用进度条 `7 / 8 启用`）
  - 侧栏右缘加系统同款折叠把手：手动收起时 AI JOBS 侧栏整列隐藏（`--side:0`，保留 Activity Bar，主区扩到满宽），再点展开；`≤1180px` 自动收成 52px 图标列（任务/运行/新建）；`≤640px` 隐藏 Activity Bar、侧栏 48px 图标列；页面与画布自适应宽度同步扣除 Activity Bar 宽度
  - 工作台原型侧栏同步同一套视觉（AI JOBS 头、紧凑任务项、分段导航切「任务 / 运行记录」联动视图、折叠把手与画布重算）；两原型顶栏保留互跳链接
  - 验证：无头 Chrome 1440×900：列表页 Activity 56 / 侧栏 204 / 列表 790 / 右栏 338、页面不滚动；导航 Tab `任务 8 / 运行 12`、侧栏搜索联动主区、点选联动右栏；折叠后侧栏 0px、Activity 保留、主区 1344px；1080 宽侧栏 52px 图标列无溢出；390 宽隐藏 Activity、无横向溢出；工作台原型 Activity 56 / 侧栏 204 / 画布 788（91%）、导航切运行记录正常、折叠主区 1384；全程无 JS 异常

- **任务列表页重设计原型 `docs/jobs-list-redesign-prototype.html`（单文件可交互）**
  - **侧边栏单独重设计**：宽 204px 的紧凑侧栏 = 品牌行（可手动收起）+ 主按钮「新建任务」+ 主导航分段 Tab（任务 8 / 运行 12）+ 侧栏内筛选框（与主区搜索联动）+ 任务列表（44px 紧凑两行：状态点/名称/公共标 + 人类可读频率与启停态，选中态左侧强调条）+ 底部启用进度条（`7 / 8 启用` + 细进度条）与用户行；去掉原底部大统计卡与孤立运行入口；手动收起 / ≤1120px 时同一侧栏变为 52px 图标列；工作台原型 `pipeline-studio-redesign-prototype.html` 的侧栏同步为同一套紧凑设计（204px、任务/运行记录分段导航、紧凑任务项），顶栏互相加了对端原型链接
  - **主区重排**：全屏高度（页面不滚，列表与右栏各自内部滚动）= hero（标题 + 调度器正常 / N 个任务·M 个启用 pill + 说明 + 搜索框 + 运行记录 + 新建任务）+ 两栏 = 任务列表卡 + 338px 右栏；列表卡带筛选 Tab（全部 / 已启用 / 已停用，实时计数）、排序说明与 6 列紧凑行（图标 / 名称+提示词摘要 / 频率+mono cron / 下次执行 / 最近状态 pill+时间 / 启用开关），行高 52px
  - **右栏重做**：顶部固定当前任务头（图标、名称、启用与 target pill、cron）；两个分组 Tab「最近运行（带次数） / 概览」+ 底部固定操作（编排工作台 / 立即执行 / 打开工作台图标）；最近运行 = 3 个统计卡（耗时 / 步骤 / 结果）+ 时间线（步骤 id / uses / 状态点 / 耗时）+ 提示条 + 历史运行列表；概览 = 任务指令 Prompt + 调度（频率 / 下次 / 重试 / 最近）+ 投递与预授权 tags + 说明
  - 交互：点主表行 / 侧栏任务 / 历史运行选中并联动右栏；开关即时更新行状态、计数、筛选结果与 hero；搜索按名称/指令/cron 过滤；筛选切换；右栏 Tab 切换；手动收起/展开侧栏；点击「编排工作台」「任务工作台原型 ↗」跳已有工作台原型 `docs/pipeline-studio-redesign-prototype.html`；新建/立即执行给原型 toast
  - 验证：无头 Chrome 1440×900：页面无滚动、侧栏 200px、8 行 52px 高、8 项侧栏项 42px 高、列表无内部滚动（8 行完整显示）；选中 A股收盘总结联动右栏（3 步时间线/概览 6 个 tags）；筛选已停用 1 条，开启后该筛选空态、计数变 全 8 / 启 8 / 停 0；搜索「周报」命中 1 条；手动收起侧栏 52px 图标列且页面不滚动，展开回 200px；1080 宽自动图标列、两栏 672/304；390 宽无横向溢出、行高压缩为单行名称+状态+开关；全程无 JS 异常

- **修复任务详情「运行」Tab 失败记录行样式溢出**：调度器失败时 `job_runs.status` 是自由文本 `error: ...`，之前被原样塞进右栏状态 pill 导致长文本撑破面板、日期被挤没；现在状态 pill 统一显示「失败」（红色 hot 样式），长错误改用副标题单行省略并在悬停 title 展示完整内容；记录行补 `min-width:0; overflow:hidden` 且 pill `flex:none`，不再横向溢出

- **Pipeline 工作台按最新原型 1:1 适配到正式系统**
  - **`PipelineBoard.vue` 重构为纯画布卡片**（不再内置右侧检查器）：编辑态 = 标题/步数层数/缩放/JSON、图例、悬浮组件库（点击 / 拖拽添加，落节点=依赖该节点）、画布（拖端口 / 点端口连线加依赖、连线选中高亮）、实时校验底栏 + 问题列表跳转；只读态 = 回放图例（成功 / 跳过 / 失败 / if 门控边 / 只读）+ 只读提示底栏；`selected` 与 `highlightEdge` 受控，事件 `update:selected` / `select` / `edge-select` / `json` 上抛；内置 JSON 内联模式保留给 `/runs/:id` 运行视图兼容
  - **任务详情（`AiJobsView.vue`）改为全屏工作台**：去掉 PageTopbar + 长表单左列；内容按最新原型 = crumb + hero（标题 + 编排流程/启用/草稿徽标、cron/下一步/预授权摘要、撤销/模拟运行/立即执行/停用/保存）+ 两栏 = 画布（自动铺满高度）+ 338px 右栏三分组 Tab（检查器 / 任务设置 / 运行）；右栏内部滚动、切换 Tab / 选中节点自动回顶；`≤980px` 回退整页滚动
  - **检查器**：内联 `PipelineStepEditor`（即时写回、改 ID 同步 needs/if/with 引用、清空/重名时暂存旧 ID 避免编辑器卸载）/ 依赖边面板（needs 可移除、if 门控只解释来源）/ 概览（空态提示 + 当前定义 4 项 + 首条错误/提醒 + 查看校验详情弹窗，弹窗可跳步骤）
  - **任务设置 Tab**：迁移现有全部表单项并按原型分组——基础（名称、cron + 预设、新建模板、allowWrite）、编排选项（失败重试、每天上限、事件订阅、CcTokenInput 抄送）、静默时段与打扰预算、启用任务草稿开关（与 hero 停用/启用一致，保存后生效）、立即执行 / 删除任务；改名称 / cron 即时更新 hero、侧栏摘要、Next run
  - **运行 Tab**：NEXT RUN 卡、执行记录（现有 job runs：状态点/时间/步骤统计/耗时/状态 pill，点一条以 `?run=<pipelineRunId>` 进运行回放页；非 pipeline 记录展开看输出；保留刷新 / 查看全部 / 全部运行记录入口）、结果投递（站内信/邮件/target/allowWrite + 说明 + 邮件投递开关）
  - **草稿 / 保存 / 撤销 / JSON**：新增 `savedSnapshot` 脏状态（hero 显示已保存 / 草稿 · 未保存）、Definition 变更 800ms 合并的撤销栈（撤销后强制刷新步骤编辑器）、保存前拦截结构错误并打开校验结果弹窗；新增 `PipelineJsonDialog.vue`（ModalShell，解析+结构校验通过且点「应用到草稿」才替换，支持格式化）
  - **模拟运行**：新增 `lib/pipelineSimulator.ts`（从原型移植确定性模拟引擎：分支 if / when、condition/eval、transform/map、send_email 按 allowWrite email: 白名单整封拒绝、write_file 沙箱路径检查、示例输出与耗时；支持附加任务级 allowWrite）+ `PipelineSimDialog.vue`（选周三/周五示例日期、列文件写入/邮件投递/站内写入/静态预授权/将失败步骤，结构错误拦截）；画布逐层揭示状态（模拟中隐藏组件库并锁定连线），底部模拟条支持取消 / 退出 / 在回放中查看；模拟结果写入 `localSimRuns` 并可在运行记录页回放（带「模拟」标记，不落库）
  - **运行记录页（`PipelineRunsView.vue`）按最新原型重排**：去掉左栏运行列表；改为 crumb + hero（日期星期 运行回放 + 模拟/状态 pill + 开始/步数/耗时摘要 + 刷新/返回任务详情）+ 两栏 = 只读回放画布（`PipelineBoard readonly` + 头部日期/状态/成功跳过失败统计）+ 338px 右栏分组 Tab「运行记录 / 回放详情」；运行记录 Tab 列出 API 运行 + 本地模拟运行（状态点、日期星期、名称/开始、统计或 run 短码），点一条切回放详情并定位失败→跳过→首步；回放详情顶部上下文行（返回概览 / 切换运行）+ 嵌入 `PipelineReplayInspector`（新增 `embedded` 属性去掉自身头部/外框、支持模拟运行「模拟」pill 与「本地模拟 · 未真实执行」）；保留 `?run=&node=` 深链与运行中 1.8s 轮询；全屏高度右栏内部滚动；窄屏整页滚动
  - **框架联动**：`DefaultLayout.vue` 活动栏「定时」高亮包含 `/runs`；`AiJobsSidebar.vue` 在 `/runs` 点任务正确跳回 `/jobs?id=...`；保留既有系统外壳（Activity Bar + AI JOBS 侧栏），不引入原型里的演示外壳/标注角标/布局指南等原型元信息
  - **画布默认 100%**：`PipelineGraph.vue` 自动适应上限由 1.5 改为 1（与原型一致，不再自动放大超过 100%；放不下时按 5% 档缩到最小 50%，手动 −/+ 仍可放大到 160%）
  - 校验：`npm run build`（含 vue-tsc）通过；临时 Vite 页 + memory router + mock `/api/jobs*`、`/api/pipeline/runs*` 加载真实 `AiJobsView` / `PipelineRunsView`，无头 Chrome 1440×900 断言：详情默认 7 节点 / 三 Tab / 检查器概览、页面无滚动；点 `digest` 出现内联编辑器并改 prompt → 脏状态 + 撤销可用 → 撤销后编辑器值恢复、状态回已保存；改名称 / cron 预设即时更新 hero、侧栏与下一步；保存调 PUT 后回「已保存」；JSON 对话框非法 JSON 禁用「应用到草稿」、合法修改应用后编辑器与脏状态同步；模拟弹窗选周五开始后逐层跑完 7/7 成功，模拟条转回放进入 `/runs?run=sim-...`（顶部含「模拟」pill、7 节点、右栏回放详情）；切换运行记录 Tab 显示 3 条（含模拟）并点失败记录进入回放详情定位失败原因；节点联动分段检查器（状态/输入参数/输出/日志）与返回概览（6 成功 / 0 跳过 / 1 失败）；全程无 JS 异常

- **新版布局原型 `docs/pipeline-studio-redesign-prototype.html`（把 Pipeline Studio 原型与现有页面外壳结合）**
  - 外壳沿用现有应用结构并**合并为单条自适应左侧栏**：宽屏 = Workbench / AI JOBS 侧栏（新建任务、任务列表、运行记录入口与计数、本地用户），≤1120px 同一侧栏自动收成 52px 图标列（不再同时出现深色图标栏 + 任务列表两条左栏）；主区顶部深色栏只显示当前页与标注开关、布局指南
  - **全屏高度布局**：主内容区占满 `100vh` 剩余高度（页面本身不再滚动）——画布卡片与右栏等高撑满 `#workspace`（flex:1 / grid 行 1fr），右侧面板内部 `overflow-y:auto` 且分组 Tab `position:sticky` 吸顶；修改任务设置 / 选中长步骤时只在右栏滚动；底部原则卡移出正常流（编号角标与顶部「布局指南」保留），`≤980px` 回退整页滚动
  - **任务详情重排**：顶栏改为任务 hero（标题 + 编排流程/已启用/草稿徽标 + 频率/下一步/预授权摘要），操作为 撤销 / 模拟运行 / 立即执行 / 停用 / 保存；主区两栏 = 画布（约 782px，自动适应 90–95%）+ 338px 上下文右栏（Tab：检查器 / 任务设置 / 运行）；组件库仍为画布左上角悬浮框；JSON 入口移入画布头；底栏校验与问题跳转保留
  - 右栏 Tab：检查器 = 原步骤编辑器 / 依赖边面板 / 概览（概览带「任务设置」「运行信息」快捷按钮）；任务设置 = 现有任务表单字段（任务名称、cron + 预设、静态预授权 allowWrite、失败重试、每天上限、事件订阅、邮件抄送、静默时段与开关、启用任务、删除 / 立即执行），改名称 / cron / allowWrite 即时反映到 hero、侧栏与校验栏；运行 = Next run、执行记录（点一条直接进对应回放）、结果投递（站内信 / 邮件 / target / allowWrite chips）
  - **运行记录页（回放）调整为画布 + 右栏分组 Tab**：左侧任务侧栏「运行记录」/ 画布顶部「全部运行记录」/ 运行 Tab 均可进入；两栏 = 只读回放画布（826px，与任务详情同宽，7 节点自动适应不滚动）+ 338px 右栏分组 Tab「运行记录 / 回放详情」（带运行数角标与 07 标注）；「运行记录」Tab 列出全部运行（含模拟，成功/跳过/失败计数与耗时），点一条自动切到「回放详情」并定位失败 → 跳过 → 首步；回放详情顶部有当前运行摘要 +「切换运行」，点画布节点也会切回「回放详情」；从侧栏进入默认停在「运行记录」Tab，从执行记录/模拟转回放进入默认停在「回放详情」；「返回任务详情」回到工作台且草稿保留
  - 7 条布局原则更新为：画布为主设置让位 / 上下文右栏 / 组件库悬浮 / 画布连线与选中 / 校验就地保存拦截 / 模拟先看副作用 / 运行记录同屏；标注编号对应新布局
  - 样式修正：去掉概览里与右栏 Tab 重复的「任务设置 / 运行信息」快捷入口（空态提示后直接接「当前定义」）；图例文案缩短避免编号 04 换行；画布宽度随单侧栏调整后 1440 宽为 826px（自适应 95%）、1120 以下侧栏收成图标列（1080 宽画布 660px / 75%）
  - 校验：无头 Chrome 1440×960 跑通：单侧栏 224px + 主区 1216px、画布 826px + 右栏 338px、自动适应 95%、7 节点；运行记录页 826px 画布 + 338px 右栏，从侧栏进入默认「运行记录」Tab（3 条），点第二条切「回放详情」定位 send_digest，点「切换运行」回列表且选中项同步，列表态点画布节点切回回放详情，从任务运行 Tab 点执行记录进入默认回放详情；点节点切检查器；任务设置改名称 / cron 预设同步 hero + 侧栏 + 下一步；运行 Tab 3 卡 3 条执行记录；点执行记录进运行记录页（topPage / 侧栏高亮 / 7 节点 / 回放检查器）；返回任务详情草稿保留；悬浮组件库开合并添加第 8 步；运行记录页画布整体适应无横向滚动；全程无 JS 异常

- **Pipeline 原型对齐第二轮：悬浮组件库同步 + 拖拽添加 + 独立运行记录页**
  - **原型 HTML 同步**：`docs/pipeline-editor-prototype.html` 去掉固定左栏，组件库改为画布左上角「+ 组件」按钮 + 悬浮在画布左侧的浮层（不占网格列宽、内部滚动；点画布空白 / Esc / 关闭按钮收起；点组分保持打开可连续添加）；说明文案与移动端样式一并更新
  - **组件库拖拽添加**：`PipelineBoard.vue` 的组件库项 `draggable`，拖到画布空白 = 追加到末尾（默认依赖前一步），拖到节点上 = 新步骤的 `needs` 设成该节点；拖拽经过画布有虚线高亮，拖拽结束/落下清理状态
  - **新增 `/runs` 运行记录页（按原型「运行记录」模式）**：`views/PipelineRunsView.vue` 三栏 = 最近运行列表（`GET /api/pipeline/runs?limit=50`，`api/pipelines.ts` 新增 `listPipelineRuns`）/ 只读回放画布（复用 `PipelineBoard readonly`）/ 右侧分段回放检查器；支持 `?run=<id>&node=<stepId>` 深链；选中运行后默认落到失败 → 跳过 → 首步；运行中的记录每 1.8s 轮询刷新到终态并同步列表状态；列表与画布顶部均有「完整运行页 ↗」入口；路由 `runs`（`/jobs` 列表顶栏、任务详情顶栏、`/runs/:id` 顶栏都加了「运行记录」入口）
  - **回放检查器分段卡片**：新增 `components/pipeline/PipelineReplayInspector.vue`，选中步骤展示 状态 / 跳过或失败原因 callout / 状态字段（状态·耗时·重试·依赖·运行时间，condition 附判定）/ 输入参数 with（定义参数）/ 输出 / 日志；未选中时展示本次运行总览（成功·跳过·失败统计 + 可点击步骤状态清单 + 查看完整运行页）。`/runs/:id` 仍保留原实时日志控制台与 tab 式检查器（SSE 日志跟随/复制/拖拽调宽），未做替换
  - **画布可读性**：`PipelineGraph.vue` 节点收紧为 172×76、横向间距 36、pad 16（4 层流程在工作台/回放栏内自动适应比例更高）
  - 校验：临时 Vite 页 + memory router + mock `/api/pipeline/runs*` 加载真实 `PipelineRunsView`：2 条记录/7 节点/默认选中跳过的 `send_digest`（跳过原因、状态·输入·输出·日志四段）/点节点切到 `digest` 实时更新输出与日志/返回概览 6 成功·1 跳过·0 失败/步骤行点选/切到失败记录显示失败原因 callout；`runs_test` 验证原型悬浮组件库开合、点组分连续添加、空白与 Esc 收起；两套验证均无 JS 异常；`npm run build`（含 vue-tsc）通过

- **Pipeline 前端按原型重塑：编排工作台（组件库 / 画布 / 检查器）**
  - `PipelineBoard.vue` 重写为工作台：非只读时两栏 = 画布（步数·层数、图例、缩放 −/+ 与适应、底栏校验与可展开问题列表）+ 检查器；**组件库改为画布内悬浮层**：画布左上角「+ 组件」按钮触发，默认收起，点开以悬浮框贴在画布左侧（不占布局列宽，内部滚动，点画布空白 / Esc / 关闭按钮 / 切换 JSON 时收起，点组分追加后可连续添加；`lib/pipelineFieldSpec.ts` 提供类型元数据 / 专用参数规格 / 起始模板与 id 避让）；容器宽度 ≥1080px 时检查器 300px，<760px 纵向堆叠；只读（运行回放）只保留图例 + 画布，检查器仍由 `PipelineRunView` 提供
  - 步骤编辑从弹窗改为**检查器内联表单**（`PipelineStepEditor.vue`，删除旧 `PipelineStepForm.vue`）：基本信息（id / uses / when / retry / if）、依赖 needs 三段模式（默认前一步 / 无依赖并行 / 指定上游，勾选上游时判环拦截）、参数 with 按 uses 专用字段 + 其它参数 + 「全部参数（键值）」切换、输出契约、上移/下移、即时 emit 写回 Definition；`when` 默认空串修复下拉空白问题
  - 画布交互：点节点选中并展示检查器；端口支持**拖线**与**点选连线**（先点端口再点目标节点，Esc / 点空白取消）；**点连线改为先选中**（高亮 + 检查器切到「依赖边」面板），再点「移除这条依赖」，`if` 门控虚线只解释来源不可移除；拖拽落点高亮、拖拽预览线保持；画布空白点击取消选中
  - `PipelineGraph.vue`：新增 `edge-select` / `highlight-edge` / `fit` / `zoom` / `scale-change` 能力（编辑态自动缩小整体入画、支持手动缩放）；节点尺寸收紧（184×76，间距 64→48，pad 20）以便工作台内可读；`pg-edge-hit` 加 `data-edge`；边选中高亮 `.edge-sel`
  - 校验与提醒：`lib/pipelineDefinition.ts` 新增 `collectDefinitionIssues(def, allowWrite)` 收集全部结构错误 + 未授权的静态邮件收件人提醒，`validateDefinition` 保持返回首条错误；`upsertStep` 改 id 时同步重写其它步骤的 `needs`、`if` 及 `with` 字符串中的 `{{ steps.<old>. }}` 引用
  - `AiJobsView.vue` 传 `:allow-write="form.allowWrite"` 让工作台可提示未授权收件人；`styles/desktop.css` 去掉 `.d-shell .pipe-board` 固定 360px 高度（改由组件控制：编辑态 560px，运行视图仍由 `.run-view .pipe-board { height: 100% }` 填满）
  - 校验：临时构建页加载真实 `PipelineBoard`（编辑态 998px 宽 + 只读态 900px 宽）用无头 Chrome 断言：组件库 12 项 / 7 节点 / 4 层 / 校验通过 / 只读无组件库无端口带图例；悬浮框默认收起、点开后 12 项、位于画布内左侧 8px 且不改变画布宽度；点组分连续添加保持打开、点空白 / Esc / 关闭按钮 / 点节点均收起；点节点出现内联检查器并改 prompt 即时写回 JSON；组件库加「规则判定」步骤→清空 expr 出现校验错误→问题列表可跳转→改回通过→删除步骤；改 id `digest→summarize` 后 `archive.with.content` / `send_digest.with.body` 同步更新；点依赖边出现「移除这条依赖」并移除成功（archive.needs → []）、点 if 门控边只显示说明无移除按钮；点端口再点目标节点加依赖、拖拽加依赖均成功、成环被拒；缩放 70%→80%→适应 70%；JSON 写坏显示 `Definition 不是合法 JSON`；全程无 JS 异常；`npm run build`（含 vue-tsc）通过

- **编排前端重塑原型（`docs/pipeline-editor-prototype.html`（`docs/pipeline-editor-prototype.html`，单文件可交互，仅原型不动正式代码）**
  - 信息架构：顶部模式切换「流程设计 / 运行记录」；设计态三栏 = 组件库（按 输入/处理/输出 分组，点组分追加）/ 编排画布（DAG + 菱形判定节点 + 端口拖线 + 点连线选中）/ 检查器（按 uses 分型的参数表单 + 依赖 + 输出契约）；回放态三栏 = 运行记录列表 / 只读回放画布 / 运行详情（状态、原因、输入、输出、日志）
  - 可交互：点节点选中编辑、组件库加步骤、删步骤、改 ID 同步 needs 与 if 引用、needs 三模式（默认前一步 / 并行 / 指定上游）、端口拖线或点端口再点目标加依赖（自连 / 重复 / 成环当场拒绝）、点连线查看并移除依赖、按 uses 专用字段（llm / condition / send_email / write_file / transform 键值等）与「全部参数（键值）」切换、实时结构校验（画布底栏红字 + 问题列表跳转）、撤销、JSON 对话框（解析与校验通过且点「应用到草稿」才替换）、模拟运行（先看日期与副作用清单 → 分层揭示结果）、模拟结果转只读回放
  - 交互原则：7 条编号原则（模式边界、组件库、画布连线与选中、按类型配置、校验先定位、模拟先看副作用、回放状态可解释），以编号角标标在对应区域，可在「交互指南」弹窗查看全文，顶栏可一键隐藏标注；底部常驻原则总览
  - 视觉：桌面三栏等高、画布图在 1440 宽下 100% 可读；≤760px 宽自动切为步骤列表 + 组件库横向滚动，无横向溢出
  - 校验：无头 Chrome + CDP 脚本跑通全流程（初渲染 7 节点 / 11 组件 / 7 原则；选节点改 prompt 进入草稿；加删步骤；点边移除 + 撤销；点击连线与真实拖拽连线；成环拦截；周三模拟 6 成功 1 跳过并写 skipReason；未授权 cap 地址模拟整步失败；模拟转回放 4 条记录；回放失败详情；非法 JSON 不覆盖草稿；合法 JSON 应用；保存；指南高亮；标注开关；390px 无溢出），无 JS 异常；截图核对桌面主视图、检查器、模拟弹窗、模拟结果、回放、失败回放与移动端

- **Admin 左侧用户列表重设计（`AdminSidebar.vue`）**
  - 工具区：搜索框加放大镜图标与清空按钮（store 过滤范围扩到 name / nickname / org / email）；下方一行 `All / Active / 未激活` 状态筛选 chip（带各自计数）+ 右侧 `＋ New` 按钮，窄栏自动换行
  - 用户行：未激活用户头像统一灰化、名称弱化、虚线 `未激活` badge；激活用户按角色着色头像（admin 紫 / org_admin 橙 / member 粉）；角色、`you` 改用独立 `.u-tag` 样式（不再复用主区 `.role-tag`）；副行展示状态点（激活绿 / 未激活灰）+ 组织名 + 邮箱（过长省略）
  - 选中态改为左侧 3px 紫色强调条 + 淡紫底；列表独立滚动细滚动条；底部新增 `Active N · 未激活 M` 与当前显示条数汇总
  - 移除 `desktop.css` 中旧的 `.d-shell .admin-sidebar` 覆盖规则（原 11px/9px 紧凑覆盖与新层级冲突），布局尺寸交给组件 scoped 样式
  - 原型：`docs/admin-sidebar-prototype.html`；校验：`make build`（含 `vue-tsc --noEmit`）通过

- **成员功能面板改为后端元数据驱动 + 分组导航 UI**
  - 后端注册表：新增 `FeatureGroup{Key, Label, Order}` 与 `FeatureDef{Code, Label, Description, Icon, Group, Order}`；定义 `FeatureGroups`（`workspace` Workspace / `notify` Notifications / `admin` Administration）和 `FeatureDefs`（现有 5 项，含 `task_email`），`AllFeatures` 改为由 `FeatureDefs` 派生；以后加开关只需在 `FeatureDefs` 登记
  - 接口 `GET /api/admin/users/{id}/features` 返回 `{features: [{code, label, description, icon, group, order, enabled}], groups: [{key, label, order}]}`（原 `UserOrgFeature{featureCode}` 结构替换为带元数据的 `userFeatureItem`）
  - 前端 `AdminView.vue` 删除 `featureLabels` / `featureIcons` 两处硬编码：只保留 `featureIconLib`（icon key → svg，未知 icon 回退默认），按 `groups` 渲染左侧分组导航（组名 + 启用数/总数 + 状态点），右侧仅渲染当前分组的功能项，未声明的 `group` 自动成组、缺省 `label` 回退 `code`；切换分组才重建列表，开关切换采用乐观更新（只改当前条目并失败回滚，不再全量 reload）
  - 样式：双栏布局（窄屏分组导航变横向标签）、条目描述副标题、关闭态灰化、列表区限高滚动；原型见 `docs/member-features-prototype.html`
  - 校验：`TestHandler_AdminUserFeatures` 改为断言 `code/label/group/groups`；`go test -tags sqlite_fts5 ./internal/db/ ./internal/notify/ ./internal/server/` 全绿，`npm run build`（含 `vue-tsc`）通过

- **成员功能开关新增 `task_email`（任务邮件提醒）**
  - `user_org_feature` 新增功能标识 `task_email`（显示名 `Task Email Notify`，`AllFeatures` 第 5 项）；`SeedUserOrgFeatures` 改为遍历 `AllFeatures` 写入，不再硬编码 code 列表
  - 迁移 `000031_user_org_feature_task_email`：按 `user_orgs` 全量回填 `task_email enabled=1`（存量成员默认开启）；down 删除该 code 行
  - 成员关系非 `active` 时所有功能一律不可用：`ListUserOrgFeatures` / `featuresForUserOrgs`  JOIN `user_orgs.status='active'`，`ListUserOrgFeaturesWithState` 对非 active 关系全部返回 `enabled=false`；新增 `UserHasFeature(ctx, userID, orgID, code)`（同样只认 active 关系）
  - 关闭后三处发信路径跳过邮件（站内信与审计照常）：`runAIJobOnce` 任务结果邮件（不发布 `user.notify`）、`sendEmail` 工具（`send_email` 返回 `ok+skipped`，`notify_user` 只写站内信）、`EmailNotifier` 的 `task.due` / `task.reminder` / `user.notify` 三个回调入口兜底拦截
  - 前端 `AdminView.vue` 的 Member Features 面板补 `Task Email Notify` 标签与邮件图标
  - 校验：新增 `TestUserOrgFeatureTaskEmail`、`TestTaskEmailAllowed`、`TestSendEmailSkippedWhenTaskEmailDisabled`；`go build ./...` 与 `go test -tags sqlite_fts5 ./internal/db/ ./internal/notify/ ./internal/server/` 全绿，`npm run build` 通过

- **编排分支可视化：菱形判定节点 / true·false 门控标注 / skipped 灰化虚线 / 文件节点落盘路径**
  - 判定节点（`PipelineGraph.vue`）：`condition/eval`、`condition/llm` 渲染为 SVG 菱形（沿用 208×76 节点格，左右顶点与 `needs` 连线锚点重合，不改 Kahn 分层），节点内显示 `pass → true/false`（未运行给 `uses`，运行中/失败/跳过各有文案）
  - 门控边：`if` 引用的上游若不在目标步骤 `needs` 里直连，补一条虚线门控边；标签 `true` / `false` 落在目标节点前的间隙（跨多层时放中点会压在中间节点上），运行时 `skippedBy=if` 的一侧写 `false` 且边灰化虚线；`needs` 已直连则复用原边只加标签；`with` 引用 `steps.<id>.pass` 的边标 `pass`（数据驱动）
  - skipped：节点整体灰化 + 虚线边框（含 `when` / `upstream`），相连边 `off` 灰化虚线；窄屏列表同步显示 `◇` 标记、跳过原因与路径
  - 文件节点：`tool/write_file` / `read_file` / `list_dir` 第二行显示路径（运行后取 `result.output.path`，未运行回退 `with.path` 模板，超长省略、悬停看全路径），kind chip 换成具体工具名
  - 运行视图（`PipelineRunView.vue`）：Inspector 增「数据 if」「判定（pass + reason）」「跳过（skippedBy + skipReason）」「文件」四行；顶栏与总览加「跳过 N 步」；`doneSteps` 只算 `ok` / `failed`（skipped 不再计入完成）；步骤清单 skipped 圆点灰色
  - 深链：`?node=<stepId>` 沿用，选中节点若在视口外自动滚进画布（9 步流程画布宽于面板）
  - 共用只读解析抽到 `frontend/src/lib/pipelineView.ts`（`parseIfRef` / `filePathOf` / `conditionVerdict` / `conditionText` / `refsStepPass`）；`api/pipelines.ts` 补 `if`、`skippedBy`、`skipReason` 类型；JSON 编辑提示补 `if` 语法
  - 验收测试：新增 `internal/pipeline/force_scenario_test.go`（引擎级，桩替身不调模型、不发信）：按真实 FORCE 定义形态验证 12/16、12/17 `send_early` 执行（无 cc）、`send_final` 为 skipped（`skippedBy=if`，reason 为 `{{ steps.is_final_day.pass }} → false`），12/18 `send_final` 执行（cc 为 `route` 产出的 6 人 JSON 数组、主题为收官主题）、`send_early` 为 skipped；每次运行只执行一个 `send_email` 步；`persist` / `publish` 路径展开为 `/notes/force-2026/2026-12-1X/{collect,push}.md`
  - 文档：`02` §9.1 分支可视化行 + §9.3、`03` §5.9 前端分支可视化 + §6.1 无新迁移说明、`platform-improvement-suggestions` C1、设计文档 §3/§6/§7/§8
  - 校验：`go test -tags sqlite_fts5 ./internal/pipeline/`（含 `TestForceScenarioEndToEnd`）、`npm run build`（含 `vue-tsc --noEmit`）通过；无头 Chrome 对 12/16、12/18 运行视图截图核对菱形 / true·false 标注 / skipped 灰化 / 落盘路径 / Inspector 四行；12/16–12/18 真实 cron 推送待实跑确认

- **编排流程图可视化编辑（任务详情不再只能手写 JSON）**
  - 入口：`/jobs` 任务详情的「Definition」卡片；非只读时头部多一个「+ 添加步骤」，点任意节点打开步骤表单，JSON 仍保留为「查看 / 编辑 JSON」高级模式，两态共用同一份 `form.definition`
  - 表单字段：步骤 ID、能力 `uses`（带常用取值 datalist）、依赖 `needs`（默认依赖前一步 / 无依赖并行 / 指定上游 chips）、`when`、`if`、`retry`、`with` 键值行（值按 JSON 解析数组 / 对象 / 布尔 / 数字，其余按文本，多行原样保留，prompt 可直接换行粘贴）
  - 专用参数表单：按 `uses` 展示常用字段（llm：prompt / tools / maxRounds / reasoning；send_email：to / cc / subject / body；write_file：path / content；condition/eval：expr；condition/llm：prompt；create_task / update_task / notify_user / read_file / search_files / list_dir / api/* 同理），其余键收在「其它参数」行，也可切「全部参数（键值）」回到原始行
  - 图编辑：节点右侧端口**拖到目标节点 = 加依赖**（隐含的前一步依赖先展开成显式数组再追加；目标若是上游则拒绝，避免成环），**点连线 = 删依赖**（隐含依赖摘掉后写成显式 `[]`）；拖拽预览线画在 fixed 视口层、落点用 `elementFromPoint`，不需要换算画布 scale/scroll
  - 结构操作：新增（id 自动避让 `step_N`）、删除、上移 / 下移（数组顺序即「缺省依赖前一步」的执行顺序）、改 id 时同步其它步骤的 `needs` 引用；顶层字段（`name` / `allowWrite` 等）与不认识的步骤字段原样保留
  - 打开编辑器的入口挂在 DOM 点击上而非 `PipelineGraph` 的 `select` 事件——该事件在 definition 更新后会为重同步详情再发一次，挂在 select 上会导致保存后表单被自己重开（实测踩到并修正）
  - 前端结构校验（对齐服务端 `Definition.Validate`）：新增 `validateDefinition` / `parseUsesKind` / `depsOfStep` / `needClosure` / `parseIfRefId`，实时检查 steps 数量（1–50）/ id / uses 形态 / when / retry / if（字面量或单个 `{{ steps.<id>.<字段> }}`，且必须在 needs 上游闭包内）/ condition（eval 要 expr、llm 要 prompt、其它名拒绝）/ transform 只认 map / needs 未知或自依赖或成环；`validateStep` 合入候选步骤后再查环与 if 闭包，步骤表单里选成环上游或引用非上游的 if 直接拦下（`依赖成环：needs 间接绕回了本步骤` / `if 引用了「x」，但它不在本步的 needs 上游里`）；编辑区图/JSON 两态底部红字显示首条错误（JSON 坏掉显示 `Definition 不是合法 JSON`），不必等保存任务被 400 打回；`condition/eval` 表达式语法、工具白名单 / `allowWrite` 等平台规则仍由服务端兜底
  - 校验：`lib/pipelineDefinition.ts` 纯函数（解析 / 序列化 / 增删改移 / 步骤校验 / with 值解析）；无头浏览器加载真实组件验证：点节点开表单 → 改 uses 与新增 `path` 参数 → 保存后 JSON 正确更新且 `name` / `allowWrite` / 原 prompt 保留、表单关闭；`+ 添加步骤` 生成 `step_3` 并可保存；拖 `fetch_a` 端口到 `task` 后 `task.needs` 由缺省展开为 `["summary","fetch_a"]`（拖拽中目标节点出现落点高亮）、点 `fetch_a → summary` 连线后 `summary.needs=["fetch_b"]`；`task`（tool/create_task）表单展示 title/content/priority/status，切 `tool/send_email` 后展示 to/cc/subject/body 并成功保存 subject/cc；前端结构校验无头断言：`validateDefinition` 空步骤 / 重名 / uses 斜杠畸形 / when 非法 / 成环 / if 闭包 / condition 必填 / transform 名错误返回预期文案；表单里给 `fetch_a` 选上游 `summary` 保存被拦（`依赖成环`）、`if` 改成 `{{ steps.summary.pass }}` 被拦（不在上游闭包）、改成 `true` 可正常保存并关闭；JSON 模式写坏 `needs:["ghost"]` 实时红字提示 `步骤 fetch_b 依赖了不存在的步骤 ghost`；`npm run build`（含 `vue-tsc --noEmit`）通过
  - 文档：`02` §9.2「编辑与可视化」行；静态原型 `docs/pipeline-editor-prototype.html`（可直接打开交互：点节点、改参数、加/删/移步骤、JSON 实时联动）

- **文件预览支持打印（标签栏操作组新增 `Print`）**
  - 入口：`TabBar` 的 Share / Print / Download 并排，仅当前有激活文件时显示（分享页隐藏）
  - 实现：`lib/print.ts` 把 `.file-viewer` 克隆进隐藏 iframe，连同页面 `<link>`/`<style>` 一起写入；页头补「文件名 + 路径 + 打印时间」，避免只打出一段无语境正文
  - 打印样式：强制浅色（深色主题下仍是白底黑字，浅色令牌覆盖 `--dw-*` / `--text` 等变量）、摊平屏幕上 `height:100% + overflow:auto` 的预览容器（否则只出第一屏）、隐藏 Copy/Wrap/折叠箭头与悬浮目录、图片 `max-height:none`、长代码行折行、表格 / 代码块 / 图 `break-inside:avoid` 不跨页
  - 保留作用域：克隆内容包在 `.d-shell` 里，Markdown 的 `.d-shell .markdown-body` 系列样式仍然生效
  - 校验：临时构建页直接 import `printElement`，无头 Chrome 断言 iframe 生成、样式复制、页头文案、正文含标题与表格、`body` 背景为白色；`npm run build`（含 `vue-tsc --noEmit`）通过
  - 文档：`02` §4「打印」

- **编排运行明细外置：`/runs/_pipeline/<runId>/steps.json`**
  - `internal/server/pipeline_artifacts.go`：运行终态 `save()` 在写 `pipeline_runs` 之后，把 `{runId,status,error,finishedAt,steps}` 落成缩进 JSON（给人看，不追求体积）；目录在用户根下、**不隐藏**，可直接浏览/grep/自行删除
  - 安全：`pipelineRunIDRe`（1–64 位 `[A-Za-z0-9_-]`）先挡 `..`、路径分隔符、空白与超长；校验不过直接跳过，连 `runs/` 目录都不建
  - 与索引 / 保留的关系：路径属于 `procdata` 载荷子树（`/runs/_pipeline/`），RAG 与 `query_activity(files)` 跳过；`process_data.go` 按「最近 `keep_runs` 次 + `max_age_days` 到期」清理，保留策略从此有真实数据可清
  - 降级：写失败只 `slog.Warn`，不影响运行结果；`pipeline_runs` 仍是权威副本（列表 / 详情 / 重跑都以库为准，文件只是副本）
  - 文档：`02` §9.2「运行明细落盘」、`03` §5.9、设计文档 §4.5/§6
  - 校验：`TestPipelineRunDetailExternalized`（文件存在、`runId`/`status`/`steps` 正确且与库内归档一致）、`TestPipelineRunDetailRejectsBadRunID`（`../escape`、`a/b`、空串、超长、含空格均不落盘且不创建目录）；`go test -tags sqlite_fts5 ./...` 全绿

- **`create_task` 支持 `status`：已完成的事一次调用落地**
  - 现状：`create_task` 只能建「待办」，要标完成得再调一次 `update_task`；而 `update_task` 是 `NeedApproval`，实际是「两次工具轮次 + 一次用户确认」
  - 变更：`create_task` 新增可选 `status`（`todo` 默认 / `progress` / `done`，与 `update_task` 同一套枚举与错误文案）；`done` 同时把 `progress` 置 100（对齐 `update_task` 改 done 的语义），非法取值显式报错、不静默降级成待办
  - 回显：创建结果带 `status`，模型与用户都能确认落库状态
  - 提示词三处同步：① `create_task` 工具描述改为「默认待办，已做完直接传 done，不要再补 update_task」；② `aiSystemPrompt`（`internal/server/ai.go`）补一条跨工具工作流约束「已完成的事一次建好，不要先建待办再 update_task」——这条拿不到单个工具描述里，属于 system 该管的范围；③ `02` §8.3 参数表补 `status` 与说明
  - 校验：`TestExecCreateTaskStatus`（done 的 `status`/`progress` 落库与回显、默认 todo、progress、非法值报错）、`TestAISystemPromptProtocol` 补两条提示词断言；`go test -tags sqlite_fts5 ./internal/server/ -run 'TestExecCreateTask|TestAISystemPrompt'` 通过

- **过程数据索引分级与保留策略（`/workbench` 载荷子树）**
  - 新增 `internal/procdata`：`/workbench/{jobs,pipelines,sessions,skills}` 与 `/runs/_pipeline/` 为载荷子树，按目录边界匹配（`/workbenchish` 不算）；`IndexableRel` 只放行 `memory.md`。目录不隐藏、不引入 `indexable:false` 开关
  - RAG：`IndexFile` 在 `os.Stat` 之前判定（载荷文件连存在性都不看，直接清历史索引返回）；`ReindexTree.collect` 收集时跳过，全量重建不再把步骤 JSON / 日志收进来；写入钩子写 `/workbench/...` 不再产生索引
  - `query_activity(files)`：`recentFiles` 用同一谓词跳过载荷文件（仍保留 `memory.md`），`.agent` 继续按点开头隐藏
  - 保留策略：新增 `internal/server/process_data.go`，清 `/workbench/pipelines/<runId>` 与 `/runs/_pipeline/<runId>` 两类运行目录——每用户每个根保留最近 `keep_runs`（默认 50）、超过 `max_age_days`（默认 30 天）必删；启动清一次 + 每天 04:40（与审计保留 04:30 错开）。只动这两类「跑一次产生一个」的目录，`/workbench/{jobs,sessions,skills}` 不动；符号链接目录不跟随（`ReadDir` 的 DirEntry 不跟随 + `Lstat` 兜底）
  - 配置：`server.process_data.{keep_runs,max_age_days}`（缺省 50 / 30），README 配置样例同步
  - 文档：`02` §5「过程数据与索引分级 / 保留」、`03` §5.5、设计文档 §3/§4.5/§6
  - 校验：`TestInPayload` / `TestIndexableRel` / `TestRunRoots`、`TestReindexTreeSkipsPayloadSubtree`（含 `.agent` 隐藏）、`TestIndexFileSkipsPayload`、`TestRecentFilesSkipsPayload`、`TestPurgeProcessData`（超龄 + 符号链接 + jobs 不动）、`TestPurgeProcessDataKeepNewest`；`go test -tags sqlite_fts5 ./...` 全绿

- **编排 P1：`condition/llm`、`transform/map`、`cc` 白名单子集与 3 类保存期提示**
  - `condition/llm`（`internal/server/pipeline_condition.go`）：一次 `aiChatOnce`，判定指令拼在用户 prompt 前；输出剥掉代码围栏/前后解释后取 `{...}`，`pass` 必须是 JSON 布尔（`"pass":"true"` 算 schema 失败）、`reason` 必须非空字符串；失败按步失败，`Step.Retry` 由 `execWithRetry` 生效，错误带上游输出前 200 字；`Validate` 要求 `with.prompt`
  - `transform/map`（`internal/pipeline/transform.go`）：Runner 内置映射，`with` 求值后原样输出为字典；`pass` 归一布尔、`cc` 归一 `[]string`（数组 / 逗号分号换行 / JSON 数组文本），其余字段透传
  - `send_email` 的 cc：`emailCCArgs` 认 JSON 数组文本（`{{ steps.route.cc }}` 插值后的形态），`normalizeEmailCC` 逐个过 `email:<地址>` 白名单，任一未授权整封拒绝并点出地址（不静默丢弃）
  - `definitionWarnings` 新增 3 类：`if` 引用未来/不存在/自身步骤（HTTP 保存已被 `Validate` 拒绝，提示服务不跑预检的 AI 工具保存路径）、`cc` 超预授权或使用插值、`path` 含 `..`/`://`/空白（先剥 `{{...}}` 再判断，避免 `{{ run.date }}` 里的空格误报）
  - Runner 分流：`condition/eval` 与 `transform/map` 内置执行；`condition/llm` 走 Executor（可重试）；`condition/llm` / `transform/map` 照常做通用插值
  - 工具 schema：`run_pipeline` 的 `uses` / `with` 补两类新能力与产出约定
  - 文档：`02` §9.1（判定器 / 映射两行）、§10 保存期提示 ③④⑤；`03` §5.9；`pipeline-primitive-components-design` §3/§4.2/§4.4/§6
  - 校验：新增 `TestTransformMapNormalize`、`TestDefinitionValidateTransformAndLLMCondition`、`TestTransformStepRunner`、`TestParseConditionResult`、`TestExecPipelineConditionLLM`、`TestPipelineConditionLLMRetryOnSchemaError`、`TestPipelineConditionLLMSchemaFailure`、`TestDefinitionWarningsIfRef` / `TestDefinitionWarningsCCAllowWrite` / `TestDefinitionWarningsPathEscape`，`TestEmailCCArgs` 补 JSON 数组用例；`go test -tags sqlite_fts5 ./...` 全绿

- **编排内置判定器 `condition/eval`：声明式谓词求值（不调模型、日期判断确定）**
  - 定位：`internal/pipeline/condition.go` 纯内置求值器；Runner 在步骤 goroutine 里按 `kind=condition` 直接执行，**不进 Executor**、无外部超时/重试、零模型调用
  - 语法：`not` > `and` > `or`（可加括号），比较符 `eq / neq / in / gte / lte / contains / regex`；操作数 `{{ run.* }}` / `{{ steps.<id>.<字段> }}` / `{{ params.* }}`（任务解析期替换）
  - 语义：`eq`/`neq`/`gte`/`lte` 两侧都是数字按数值比、否则按字符串比（ISO 日期可直接比大小）；`in` 右侧必须是列表 `['周一','周二']`；`contains` 子串；`regex` 右侧当正则；裸操作数只接受 `true/false/1/0`
  - 关键实现：操作数**运行期按边界解析**（不提前整串插值）——否则上游输出含空格/引号时会把表达式拼坏；字符串转义只认 `\" \' \\`，正则里的 `\d` 原样保留
  - 产出固定 `{pass, reason}` 落 `steps.<id>.pass`（字段引用直接取布尔），`reason` 形如 `2026-12-17 eq 2026-12-18 → false`，写步骤日志并在运行视图可见；配合步骤级 `if` 即「判定 → 分路」闭环，不靠模型猜日期
  - `Validate`：保存期解析表达式（语法、引用形态、`in` 列表、裸布尔、字面量正则编译），`condition/<非 eval>` 直接拒绝；定时任务校验新增 `condition` 分支放行
  - 工具 schema：`run_pipeline` 的 `uses` / `with` 说明补 `condition/eval` 与 `expr`
  - 文档：`02` §9.1 判定器行 + §9.3，`03` §5.9 判定器段，`pipeline-primitive-components-design` §3/§4.1/§6 状态
  - 校验：新增 `TestConditionTruthTable`（eq/neq/in/gte/lte/contains/regex/and/or/not/裸引用/数值与日期字典序共 18 条）、`TestConditionErrors`（未产出引用、裸值非布尔、非法正则、未实现 condition）、`TestDefinitionValidateCondition`（9 条校验用例）、`TestConditionStepRunner`（12/17 跳过 send、12/18 执行 send，且 condition 不进 Executor）、`TestValidateAIJobDefinitionCondition`；`go test -tags sqlite_fts5 ./...` 全绿

- **编排步骤级 `if`：数据条件分路 + `skipped` 原因 + SSE `skip` 事件**
  - 设计决策：`when` 保持纯状态补偿语义（`on_success` / `on_failure` / `always`），另加独立 `if`，避免状态条件与数据条件在同一字段打架
  - 语法：`true` / `false` / `1` / `0`，或单个 `{{ steps.<id>.<字段> }}` 引用（`output` 取整份产出，其余取产出对象字段——`condition/eval` 的 `pass`、`transform/map` 的 `cc` 都走这条）
  - `Validate` 三条：表达式语法合法；引用步骤必须在 `needs` 传递闭包内（`needClosure()`，禁止未来步骤与自身）；条件引用不成环——闭包只含祖先，if 边只能指向更早步骤，互指必先违反闭包，环检测作为推论实现
  - Runner：层内先 `when` 后 `if`；false 的步骤保留在 DAG 里但不进入 running，迁移 `skipped` 并写 `skippedBy=if` / `skipReason`（形如 `{{ steps.gate.pass }} → false`）；`when` 跳过写 `skippedBy=when`，失败即停的未执行步骤写 `skippedBy=upstream`；求值失败（引用未产出 / 产出不是布尔）按步失败，不静默当成 false
  - SSE：`progress` 快照本身带 `skippedBy` / `skipReason`，另发一次性 `skip` 事件（按步骤去重，中途接入从当前快照补齐）；`Layers()` 未改动
  - 工具 schema：`run_pipeline` 补 `steps[].if` 说明与 `{{ steps.<id>.<字段> }}` 取值说明
  - 校验：`TestStepIfSkipped`、`TestStepIfFieldReference`、`TestStepIfEvalFailure`、`TestDefinitionValidateIf`（字面量 / 祖先引用 / 非法语法 / 未来步骤 / 自身 / 未知步骤 / 互指）、`TestPipelineRunStreamSkipEvent`（skip 事件 + 去重 + 终态）；`go test -tags sqlite_fts5 ./internal/pipeline/ ./internal/server/` 全绿

- **编排文件路径沙箱与 per-run 命名空间（`with.path`）**
  - `with.path` 走同一个插值器展开 `{{ run.date }}` / `{{ run.id }}`，业务过程数据落 `/notes/<场景>/{{ run.date }}/`，同层并发（上限 4）与定时任务重叠触发各写各的目录
  - `execPipelineTool` 进工具前对 `list_dir` / `read_file` / `write_file` 的 `path` 做形态校验：`..`、`://`、空白字符一律拒绝（与 `api/<rel>` 同规则）；真正的沙箱仍由 `resolveUserPathSafe` / `fsWriteUnder` 负责（用户根、符号链接、逐级目录），身份由 `withToolContext` 绑定，跨用户不可达
  - `read_file` 单次 ≤12KB 的 `hasMore` / `nextOffset` 分片约定沿用既有实现，补进 `02` §9.1 文件路径行与 `03` §5.9 文件总线段
  - 校验：`TestPipelineFilePathGuard`（`..` / `://` / 空格 / 多级穿越）、`TestRunVarsPerRunNamespace`（同一模板两次运行路径不重合）、`TestPipelineFileNamespaceAndSandbox`（端到端：`/notes/force/{{run.date}}/{{run.id}}.md` 两次运行分别落在 user root 下 `2026-12-16/run-a.md` 与 `2026-12-18/run-b.md`、内容互不覆盖；`..` / `://` / 空格在执行前拒绝且不落盘）

- **编排 `run.*` 运行上下文字段字典固化（`internal/pipeline`）**
  - 根因：`{{run.date}}` 只在 `expandJobParams` 里替换，而它仅在 `target.params` 非空时执行——无 params 的任务（含 `interface` 示例、AI 提示词）里占位符原样输出；`run.time` / `run.weekday` / `run.id` / `run.jobId` / `run.triggeredAt` 没有实现，`with.path` 能否插值取决于任务是否配了 params
  - 字段字典：`RunContext.RunID` / `JobID` / `StartedAt` → `runVars()`，`Interpolate` 在每步 goroutine 启动前一次性展开；`run.date`=`2006-01-02`、`run.time`=`15:04`、`run.weekday`=`周一`…`周日`、`run.id`=本次 `pipeline_runs.id`、`run.jobId`=所属任务（非任务触发 `0`）、`run.triggeredAt`=RFC3339；`run.datetime` 保留为兼容别名
  - 可用位置：`with` 下任意字符串，`with.path`（如 `/notes/force-2026/{{ run.date }}/collect.md`）与 prompt / subject / body 走同一条路径；展开顺序为 run.* → steps.*，避免把上游输出里的同名文本二次展开；未收录字段原样保留
  - 装配：`runPipeline` 写入 `RunID` / `JobID`（后者取 `jobIDFrom(ctx)`），`withToolContext` 同步补 `jobID`，任务作用域下 `update_state` / `remember` 不再出现「工具可见但一调就报无作用域」
  - 收敛：`expandJobParams` 只展开 `params.*`，参数值里的 `{{run.date}}` 留给运行期；顺带修掉「参数名 date 会把 `{{run.date}}` 顶成自定义值」
  - 文档：`02` §9.1 新增字段表与可用位置、§10 限制行；`03` §5.9 补插值节点与字段段；`06` §4 区分 prelude / 解析期 / 运行期三类展开；`pipeline-primitive-components-design` §3/§6 状态同步
  - 校验：新增 `TestRunContextRunVars`（path / prompt / 嵌套 query、未知字段保留、固定时区取值）；`TestExpandJobParams` 改为断言 `run.*` 留给运行期；`go test ./internal/pipeline/` 与 `go test -tags sqlite_fts5 ./internal/server/ -run 'TestExpandJobParams|TestRunPipeline|TestExecPipeline|TestRunContext'` 通过

- **AI 对话：跨设备/换标签页找回运行中的对话 + 会话列表「待确认」徽标**
  - 根因：运行恢复只依赖 `sessionStorage` 里的 PendingRun（按标签页隔离）。换设备、换标签页或本地记录丢失后，正在等待审批的 run 无法被发现，审批卡片也就永远不会出现
  - 迁移 `000030_ai_runs_session`：`ai_runs.db_session_id` + `(org_id, user_id, db_session_id, status)` 索引；`CreateAIRun` / `GetAIRun` / `ListAIRuns` 带上会话归属
  - 请求：`POST /api/ai/chat` 新增 `dbSessionId`；前端 `send()` 先 `await persistSession`（拿到/创建会话）再开流，新对话也能挂上归属；落库失败不阻断对话
  - 列表：`GET /api/ai/sessions` 为运行中的会话补 `runningRunId` 与 `pendingApprovals`（`ListRunningAIRuns` + `pendingApprovalCount`，只算 35 分钟内的 running）；前端 `loadSession` 据此 `resumeKnownRun` 直接接管轮询，PC 会话栏与移动端抽屉显示「待确认 N」
  - 启动回收：`markInterruptedRuns` 把上一次进程遗留的 `ai_runs(running)` 标为 `failed`（原因「服务重启，运行已中断」），避免会话列表一直挂着待确认、前端对着死 run 轮询
  - 文档：`03` §5.3/§5.4、`05` §7 同步
  - 校验：新增 `TestAISessionListPendingApprovalBadge`（等待期徽标=1、结束后清零）、`TestPendingApprovalCount`；`TestMarkInterruptedRuns` 增 ai_run 回收断言；`go test -tags sqlite_fts5 ./internal/db/ ./internal/server/` 全绿，`vue-tsc --noEmit` / `npm run build` 通过

- **两道防线：工具参数白名单 + 定时任务定义保存期提示**
  - 参数白名单：`execAITool` 按工具 schema 校验参数名，未声明的字段返回 `unknown argument(s) … only accepts …`。此前只做 JSON 解析，模型塞的 `cc` 这类字段被静默忽略——任务返回 ok、实际少发，模型也收不到纠错信号
  - 保存期提示（`aijob_lint.go` 的 `definitionWarnings`，warning 不阻断）：① 多个 `tool/send_email` 步骤 `subject`/`body` 相同、只有 `to` 不同（应合并为一步用 `cc`；现在是 N 封独立邮件、N 条 `mail_logs`，收件人互相看不到抄送名单）；② llm 步 `prompt` 含执行期不会展开的占位符（`{{日期}}` 等，只有 `{{ params.* }}` / `{{ run.* }}` / `{{ steps.*.output }}` 会被替换），这些 `{{...}}` 会原样交给模型
  - 出口：`saveAIJob` 返回 `warnings` → HTTP 保存响应带 `warnings` 字段、前端 `/jobs` 在表单顶部展示可关闭的建议块；`create_job` / `update_job` 工具结果带 `warnings` + `hint`，模型可据此改完再保存
  - 文档：`02` §9「定义保存期提示」、`03` 安全模型段、`05` 排查表（建议提示与 `unknown argument` 两条）
  - 校验：`TestValidateToolArgs`、`TestDefinitionWarningsDuplicateSend`、`TestDefinitionWarningsPlaceholders`、`TestSaveAIJobReturnsWarnings`；`go test -tags sqlite_fts5 ./...` 与 `vue-tsc --noEmit` 通过

- **站内信保留策略改为分级裁剪：归档不再被新消息挤掉**
  - 此前 `InsertInboxMessage` 统一按「最近 200 条」删最旧，归档过的消息也会被后续任务挤掉，与「归档 = 处理完毕、以后还要回看」矛盾
  - 抽出两个常量 `inboxKeepPerUser = 200`（未归档）与 `inboxKeepArchived = 2000`（归档兜底）；写入后执行两条删除：先按 `archived_at = ''` 裁未归档，再按 `archived_at <> ''` 裁归档——归档件只有超过 2000 条才被裁
  - 单用户总量上限约 2200 条（200 + 2000），仍是有界；正文上限仍是 32KB/条，2000 条约 6MB 量级
  - 文档：`10` §5.3 保留策略表与 §10 A1（选 ③ 分级 + 兜底）、`02` §10.1、`03` §6.2、`08` §5/§11；前端收件箱与审计侧栏的说明文案同步
  - 校验：新增 `TestInboxTrimKeepsArchived`（归档件在 205 条新消息后仍在，未归档恰为 200 条）；`go test -tags sqlite_fts5 ./internal/db/ -run TestInbox` 通过

- **站内信 P3：结果字段 + 就地处置 + 移动端收件箱**
  - 迁移 `000029_inbox_outcome`：`inbox_messages` 增 `status`（ok / failed）/ `summary`（一句话结论）/ `entity_type` / `entity_id` / `anchor`（失败步骤）+ `(user_id, status, id DESC)` 索引
  - 投递派生：`inboxOutcome`（有失败步骤即 `failed`，证据指向优先 `pipeline_run`，无运行行落 `job_run`）、`inboxSummary`（失败取错误文本；成功从后往前找以「结论 / 总结 / 综上 / 建议 / 结果 / 一句话」开头的段落，找不到取最后一段；去围栏与标题符号、压空白、200 rune 截断）；`notify_user` 也写摘要
  - 列表与提示条改读 `summary` + 状态徽标，不再截正文开头；失败判定优先用 `status`，历史消息才退回标题前缀
  - 筛选：`f=failed`（按 `status`，不靠 `subject LIKE '失败%'`）、`CountInboxStats` 增 `failed`，收件箱侧栏变四档（全部 / 未读 / 失败 / 已归档）
  - 详情页就地拉证据：`entity_type=pipeline_run` 时展示每一步的状态与失败原因（数据来自 `GET /api/pipeline/runs/{id}`），需要全貌再点「查看运行」
  - 就地重跑：新增 `POST /api/inbox/{id}/rerun`——消息只存 `source_id`（`job_runs.id`），后端 `GetAIJobRunJobID` 反查任务后走 `RunJobNow`（与手动执行同路径，自带归属校验）；非任务类 400、执行记录不存在 404；重跑产生的新结果另起一条消息，旧消息不改
  - 移动端：新增 `/m/inbox`（`MInbox.vue`：分段筛选 + 列表 + `ModalShell` 底部抽屉详情，可回复 / 重跑 / 归档），底部导航由 5 项变 6 项并带未读角标；`PC_TO_MOBILE` 的 `/inbox` 指向 `/m/inbox`
  - 文档：`01` SPA 清单、`02` §10.1、`03` §6.1/§6.2/§7.2、`05` §7（迁移 28/56 → 29/58）、`10` 状态与 §5/§6/§7/§8/§9/§10、`docs/README.md` §3.2/§4
  - 校验：新增 `TestInboxSummary` / `TestInboxSummaryTruncate`（结论段优先、无结论取末段、失败取错误、空输出、超长截断）、`TestGetAIJobRunJobID`（命中 / 不存在）、`TestInboxAPIFailedAndRerunGuards`（失败档 + 提醒类 400 + 记录缺失 404），并把失败筛选与单条查询并入 `TestInboxArchiveAndFilter`；`go test -tags sqlite_fts5 ./internal/server/ ./internal/db/` 全绿，`vue-tsc --noEmit` 与 `npm run build` 通过；本地起服务实测 `/inbox`、`/m/inbox`、`/runs/x` 均 200，`/api/inbox?f=failed` 未登录仍 401

- **站内信 P2：通知与收件箱分面，`/inbox` 建档 + 已读 / 归档分离**
  - 迁移 `000028_inbox_archive`：`inbox_messages.archived_at`（与 `read_at` 正交，`''` = 未归档）+ `(user_id, archived_at, id DESC)` 索引
  - 数据层：`ListInboxMessages` 增加 `f` 口径（缺省只返回未归档、`unread` / `archived` 单档，`InboxFilterAll/Unread/Archived` 常量）；新增 `CountInboxStats`（未读 / 已归档 / 全部，一次扫描）、`ArchiveInboxMessage`（幂等，同时补 `read_at`，避免归档后徽标还挂着数字）、`UnarchiveInboxMessage`；`CountUnreadInbox` 排除已归档
  - 接口：`GET /api/inbox` 增 `f` 参数与 `counts` 字段；新增 `POST /api/inbox/{id}/archive`、`POST /api/inbox/{id}/unarchive`
  - 收件箱页 `/inbox`（`InboxView.vue` + `InboxSidebar.vue` + `useInboxList`）：左栏三档筛选带计数，右栏详情，选中即已读、归档才是「处理完毕」；详情动作 回复 / 查看运行（带 `from=msg&m=`）/ 归档；`?m=<id>` 深链定位、`?f=` 还原筛选，列表支持「加载更多」
  - 通知面降级：`NotificationCenter` 只保留提示条（折叠=最新一条，展开=最近 5 条 + 「打开收件箱」，不再有逐条「打开/回复/清除/全部已读」）；`useInboxCenter` 收敛为轮询 + 未读数 + 定位跳转 + 单条「不再提示」
  - 入口：首页铃铛与活动栏新增的「收件箱」都进 `/inbox`，活动栏带未读角标（>99 显示 99+，`useInboxCenter` 同一份轮询）；窄屏隐藏活动栏入口、`/inbox` 回 `/m`（移动端收件箱留到 P3）
  - 文档：`01` SPA 路由、`02` §10.1、`03` §5.10/§6.1/§6.2/§7.2、`05` §2/§7（迁移 27/54 → 28/56）、`08` §8、`10` 状态与 §5/§6/§7/§8/§10、`docs/README.md` §3.2/§4
  - 校验：新增 `TestInboxArchiveAndFilter`（归档 / 默认列表 / 未读 / 取消归档 + 三档计数）与 `TestInboxAPIArchiveAndFilter`（接口层同上 + `f` 筛选 + link 保留）；`go test -tags sqlite_fts5 ./internal/server/ ./internal/db/` 全绿，`vue-tsc --noEmit` 与 `npm run build` 通过；本地起服务实测 `/inbox` 返回 200 `text/html`、`/api/inbox` 未登录仍 401

- **站内信 P1：运行结果可寻址，独立证据页 `/runs/:id`**
  - 根因：`pipeline_runs` 一行本来自足（`definition` 快照 + `steps` + `status` + `err_msg`），却被实现成 `AiJobsView` 的 `activeRunId` 内部状态，只有本页那个按钮能点亮；收件箱 / 审计 / 邮件都只能退化到 `/jobs?id=` 的编辑环境，落地即「看不懂发生了什么」
  - 新增 `components/pipeline/PipelineRunView.vue`（自足运行视图：GET 取数、运行中 SSE 跟随、节点详情、运行日志）与 `views/RunView.vue`（页面外壳）；路由 `/runs/:id`，`?node=<stepId>` 定位节点、点节点回写 URL，失败运行默认选中首个失败步骤，`?from=msg&m=<id>` 显示「← 返回站内信」
  - `AiJobsView` 删除运行视图的状态、模板与样式（约 350 行），三个入口（立即执行、执行记录「查看运行」、进页自动跟随运行中的那次）统一改为跳转；自动跟随用 `router.replace`，返回不会来回跳
  - `PipelineGraph` 增加受控 `selected` prop 与 `update:selected`，`PipelineBoard` 增加 `readonly`（运行页只读 Definition）并透传选中
  - 站内信 `link` 改由 `aijob_trigger.go` 的 `inboxRunLink` 派生：有运行行给 `/runs/<pipelineRunId>`，失败再带 `?node=<首个失败步骤>`；失败邮件的「详细结果」同样带链接；前端 `useInboxCenter.open()` 追加 `from=msg&m=<id>`
  - 后端 `static.go` 新增 `matchRoute`：`routes` 键名以 `/*` 结尾表示前缀匹配（`/runs/*` 命中 `/runs/<id>`，裸 `/runs` 保持 404），`isPublicEntry` 与 `handleRouteRedirect` 共用；`config.yaml` 新增 `/runs/*`
  - 移动端：`PC_TO_MOBILE` 按 `/runs/` 前缀回 `/m`（运行页只桌面提供）；`DefaultLayout` 的活动栏高亮把 `/runs/*` 归入定时任务
  - 清理：`desktop.css` 中 `.aijobs-scroll.run-view` 的栅格与窄屏选择器（已迁入组件自身样式）
  - 文档：`01` §SPA 路由（前缀键）、`02` §9 运行视图拆成「编辑 / 运行」两行、`03` §5.10、`05` §2、`08` §5/§6、`10` 状态改「P1 已实现」并补 §6 路由与实现落点、`docs/README.md` §2/§3.2/§4
  - 校验：新增 `TestInboxRunLink`（成功 / 失败落步骤 / 无运行行退回）与 `TestMatchRoutePrefix`（精确 / 前缀 / 裸路径 / 未知）；`go test -tags sqlite_fts5 ./internal/server/ ./internal/db/` 全绿，`vue-tsc --noEmit` 与 `npm run build` 通过；本地起服务实测 `/runs/abc123` 返回 200 `text/html`（SPA 兜底生效）、`/nosuchpath` 仍 401

- **新增设计稿 `docs/10-inbox-design.md`：站内信拆成「通知面」与「收件箱面」（不含代码改动）**
  - 定性：通知负责打断、收件箱负责解释；消息是指向一次事件的、可寻址的入口，不承载证据
  - 记录四层断层（空间 / 语义 / 时间 / 操作）与根因：`pipeline_runs` 一行本已自足（`definition` 快照 + `steps` + `status` + `err_msg`），却被实现成 `AiJobsView` 的 `activeRunId` 内部状态，任何外部入口只能退化到 `/jobs?id=` 的编辑环境
  - 给出概念模型（事实 / 投影 / 展示 / 动作四层）、三层连续交互（摘要 → 就地详情 → 证据）、`inbox_messages` 扩展字段与迁移 `000028` 草案、`link` 由后端派生规则、`/runs/:id` 与 `/inbox` 路由、接口扩展、P1–P3 分期与 4 项待定
  - 文档：`docs/README.md` §2 目录与编号表、§3.2 版本基线、§4 更新记录同步

- **邮件附「AI 建议」：三类邮件按内容给行动建议与风险提示**
  - 覆盖 `task.due` / `task.reminder`（卡片式）与 `user.notify`（信件式，含定时任务结果与工具发信）：正文之后渲染「AI 建议 · 仅供参考」区块（灰底 + 3px 蓝左边框），纯文本同步追加，`mail_logs.Body` 与实际投递一致
  - 生成走独立 Agent：把 `aiChatAgent` 抽出 `agentOptions`（system 提示词 / 工具白名单 / 轮次 / thinking），pipeline 的 llm 步与建议共用同一条循环；建议侧 system 要求 2–4 条、行动建议为主 + 风险提示其次、只写有依据的话、不输出 URL，工具白名单**只有** `web_search`（MCP 检索别名，未配置自动缺席，兜底只放行 `mcp_*`），轮次预算 3、允许思考，硬超时 90s；不带用户身份、不提供任何站内工具（信息边界见下方 Fixed）
  - 注入方式与 `BodyFormatter` 一致：`notify.AdviceGenerator`，notify 包仍不依赖 AI 配置；失败 / 超时 / 空白一律静默降级为「不带建议」，邮件照发（只记 `slog.Warn`）
  - 配置 `notify.email.ai_advice.{enabled,web_search,thinking,max_rounds,timeout_seconds}`：三个开关用 `*bool` 穿零值合并、缺省全开；`config.yaml` 带 `${EMAIL_ADVICE_*}` 占位
  - 文档：`02` §7「提醒」与 §9 通知链路补建议口径与成本（每封多 1+N 次调用，与 60s 排版串行），`05` §2 配置表、§6 前置条件、§9 排查与常用变量
  - 校验：`TestDueMailContentWithAdvice` / `TestDueMailContentWithoutAdvice` / `TestReminderMailContentWithAdvice` / `TestNotifyUserBodyWithAdvice` / `TestAdviseDegradesOnError` / `TestAdviseTimeout` / `TestAdviseWithoutGenerator` / `TestMailAdvicePrompt` / `TestMailAdviceSystemProtocol` / `TestGenerateMailAdviceDisabled` / `TestGenerateMailAdviceWithToolRound` / `TestMailAdviceToolNames` / `TestTrimMailAdvice` / `TestEmailAdviceDefaults` / `TestLoad_EmailAdviceMerge`；`go test -tags sqlite_fts5 ./internal/notify/ ./internal/server/ ./internal/config/` 全绿

- **邮件记录（`mail_logs`，000027）+ 审计详情升级**
  - 新表 `mail_logs`：每封真实投递一行（入队时间、来源、收件人、抄送、主题、纯文本正文、状态、错误、发送成功时间、关联任务/定时任务、归属用户），索引 `(org_id,ts)`/`(user_id,ts)`，与审计同窗口保留 180 天
  - 埋点收敛到 `EmailNotifier.deliver()`：投递前写 `queued`，成功后回写 `sent + sent_at`，失败回写 `failed + error`——覆盖 Todo 到期/时刻提醒（含抄送）、定时任务结果、工具发信；此前 Todo 提醒完全没有记录，`notify.email` 审计也只能看到 subject/to/source 且「入队即 ok」
  - 事件 payload 扩展：`UserNotifyEvent` 增加 `Source`/`JobID`，`sendEmail` 与 `aijob_trigger` 显式带上来源，用于区分 `tool.send_email` / `tool.notify_user` / `job.run`
  - 清理：`audit_retention` 定时任务与启动清理一并清 `mail_logs`（`schedule.AuditPurger` 加 `PurgeMailLogs`）
  - 接口：`GET /api/mail`（列表，不带正文、给 200 字预览与 total/hasMore）、`GET /api/mail/{id}`（正文全文 + 抄送，他人 404）、`GET /api/mail/export`（CSV，UTF-8 BOM，默认最多 5000 行）；隔离同审计
  - 前端：`/audit` 顶部「审计日志 / 邮件记录」双页签；邮件列表支持来源/状态/关键词/日期筛选与分页，点行打开右侧抽屉看收件人、抄送 chips、正文全文、SMTP 错误与关联跳转（任务 → `/todo?task=`，定时任务 → `/jobs?id=`）；审计行展开从「JSON 原文」改为「结构化键值 + 原始 JSON 折叠」
  - 文档：`08` §5 增补表结构/状态机/保留、§7 接口、§8 前端；`02` §10.2 详情与 §10.2.1 邮件记录；`03` §6.1 迁移表补 000024–000027、§6.2 表清单；`docs/README.md` 迁移基线
  - 校验：新增 `TestMailLogsCRUD` / `TestMailLogBodyTruncate` / `TestPurgeMailLogs` / `TestHandler_MailLogs`（列表隔离、来源过滤、详情正文、他人 404、CSV 头）；`go test -tags sqlite_fts5 ./internal/db/ ./internal/server/ -run 'TestMailLog|TestPurgeMailLogs|TestHandler_MailLogs'` 与 `vue-tsc --noEmit` 通过

- **AI 工具支持任务抄送：`create_task` / `update_task` 增加 `cc`，新增 `list_contacts` 查人**
  - 此前 Todo 任务本身有抄送（`tasks.cc`，到期/时刻提醒邮件带 `Cc`），但 AI 工具没暴露：模型只能建议用户去界面里设置
  - `cc`：同组织 user id 数组，复用 HTTP 同款 `normalizeCCIDs` + `validateTaskCC`（去重、剔本人、≤10、同组织），非法值明确报错；`update_task` 不传保留原值、传 `[]` 清空
  - `list_contacts`（只读）：`query` 按姓名/昵称/邮箱模糊过滤，返回 `id`/`hasEmail`/`disabled`，给 `cc` 提供 id 来源（模型不知道 id 时先查再建，不编造）；未激活联系人也可被抄送
  - 文档：`02` §8.3 工具表（19 → 20）、`03` §10 工具数、`docs/README.md` §3.2 与偏差 D04/D10
  - 校验：新增 `TestExecTaskCC`（create 归一 / 跨组织报错 / update 不传保留 / 传 `[]` 清空 / `list_contacts` 过滤）；`go test -tags sqlite_fts5 ./internal/server/ -run TestExecTaskCC` 通过

- **新增 `delete_task` 工具：AI 可以真正删任务，不再只能改成 done**
  - 入参 `taskId` + `scope`（`one` 默认 / `after` / `series`），直接复用 `db.DeleteTaskScoped`，与 HTTP `DELETE /api/tasks/{id}?scope=` 同一套逻辑：`series` 连已完成实例一起删，删首条时把计划日最早的实例扶正；回显 `deleted` 与 `promotedRootId`
  - `NeedApproval: true`；任务不存在回 `not found`、非法 `scope` 明确报错；描述里点明「只标记完成请用 `update_task` 改 `status=done`」，避免模型把删除当完成用
  - 文档同步：`02` §8.3 工具表（18 → 19）、`03` §10 工具数、`docs/README.md` §3.2 与偏差 D04/D10
  - 校验：新增 `TestExecDeleteTask`（单条 / 非法 scope / 系列整删 / 任务不存在）；`go test -tags sqlite_fts5 ./internal/server/ -run TestExecDeleteTask` 通过

- **提示词收紧任务查询口径：非必要不查已完成任务**
  - 系统提示词新增第 7 条（原记忆条顺延为 8）：查 Todo 默认 `status=open`，只有用户明确要求回顾、统计、核对已完成任务时才传 `done`/`all`，避免完成任务挤占上下文（`aiSystemPrompt`；`TestAISystemPromptProtocol` 加断言）
  - `list_tasks` 工具描述与 `status`/`includeDone` 参数描述同步劝退：`done`/`all` 标注「仅用户明确要求时」，找任务、看进度、做规划一律走默认 `open`

- **AI 建任务支持多档提前提醒（`repeat.leadDays` 数组）**：`create_task` / `update_task` 的 `repeat.leadDays` 此前只收单个整数，模型表达不了「提前 7 天 + 3 天 + 1 天」，只能给单档或建议建多条循环任务；实际前端 chips 早已支持多选（最小天档写 `leadDays`、其余档换算成 `reminders` 分钟偏移），缺的只是工具入口
  - schema：`leadDays` 改为 `oneOf(integer | integer[])`（≤8 档），描述写明「`scheduled` = 锚点 − min(`leadDays`)」与「不要为每一档单独建任务」
  - 解析：`repeatRuleFromArgs` 改回 `(*RepeatRule, repeatLead, error)`；数组升序去重后最小档进 `rule.LeadDays`，全档（含最小档 = 0）换算成 `(d − min) × 1440` 写 `task.Reminders`；单值保持旧行为（不写 `reminders`，不改变到点提醒）
  - 更新语义：`update_task` 给了 `leadDays` 就整体覆盖提醒（单值会清掉旧的多档残留）；跨天重复任务（`due > scheduled`）不落提前量，与前端 `normalizeSpanRepeatTask` 归一一致
  - 回显：新增 `reminders` 与 `repeatLead`（如「提前 7 天 / 提前 3 天 / 提前 1 天」），模型可自查档位；非法值（负数 / 非整数 / >365 / 空数组）明确报错
  - 一致性收尾（同日复审补齐）：
    - 跨天归一两端对齐：`create_task` / `update_task` 在 `repeat != nil && due > scheduled` 时把规则压成 `{freq, interval}` 并清 `reminders`（此前只有前端 `normalizeSpanRepeatTask` 会清，AI 把单日任务改成跨天会留下「看不见的提醒」），回显 `repeatNormalized` 说明提前量/结束条件已忽略
    - 提前量 ≥ 周期：AI 侧补 `validateRepeatLead`（名义周期 天 N / 工作日 7N / 周 7N / 月 28N / 年 365N），与前端 `leadOverlapDays` 同口径报错，不静默建出与上一条重叠的提醒
    - `repeatLead` 的 0 偏移按最小档显示：`leadDays>0` 时输出「提前 1 天」，只有 `leadDays=0` 才是「准时」（原先一律显示「准时」，三档会被念成两档加准时）
    - 前端 `formatRepeatSummary` 补回最小档（原 `if (!off) continue` 把 `leadDays` 那档漏掉，多档摘要少一档）；`leadOverlapDays(rule, scheduled, reminders)` 改看最大档并接收 `reminders`，`editor.ts` 校验与 `TodoView.vue` 行内警告同步传参
    - `update_task` 的 `repeat` 描述补「传 null = 取消重复」（实现在此前就支持，schema 没写导致模型不知道）
    - 文档同步：`02` §7.1 `repeatRule`/§7.2 提前量改多选口径/§8.3 `create_task`·`update_task` 参数、`03` §6.2 重复规则结构
  - 校验：`TestExecCreateTaskWithRepeat` 补多档（`leadDays [7,3,1]` → `LeadDays=1`、`reminders [0,2880,8640]`）、跨天给提前量（不落库 + `repeatNormalized`）、单日改跨天（规则归一 + reminders 清空）、`update` 单值清残留、负值报错、提前量压过周期报错六个用例；`go test -tags sqlite_fts5 ./internal/server/ ./internal/db/` 与 `vue-tsc --noEmit` 通过（`TestAIWriteToolApprovalSessionAllow` 稳定失败，失败点在 `write_file` 审批自动放行的 `approval_resolved`，与本次改动无交集）

- **记忆可改写：`update_memory` 工具**（第 1 步「自动写入/维护/更新」的基础件）
  - `db.UpdateMemory` / `db.GetMemory` / `MemoryPatch{Content,Kind,Tags,Pinned}`：nil 字段表示不改；改正文重算 `content_hash`，撞上另一条的同一句话返回 `ErrMemoryDuplicate{ID}`（由调用方决定合并还是改写措辞，不静默删行）；只能改自己的，不存在返回 `sql.ErrNoRows`
  - `update_memory(id, content?, kind?, tags?, pinned?)`：id 来自 `recall`，`tags` 是替换而非增量；`remember` 的描述补一句「同一件事已有记忆时改写，不要写第二条」，避免自动写入堆近义条目
  - 顺手修掉一处与设计不符：`SearchMemories` 原先在 query 非空时只按关键词过滤，pinned 会被裁掉，并没有"每轮都带上"；改为 `pinned = 1 OR 关键词命中`，pinned 恒在且排最前（`memories_test.go` 按新契约更新）
  - 校验：`TestUpdateMemory`（部分更新不丢字段 / 不多出行 / pinned 进每轮注入 / 重复报对方 id / 跨用户改不动）、`TestMemoryToolsRegistered` 扩到四个工具；`go test -tags sqlite_fts5 ./...` 全绿

- **记忆自动抽取：对话结束后自动写入 / 改写 / 删除**（第 2 步，`internal/server/aimemory_extract.go`）
  - 触发：正常对话与「深度思考」两条路径在 `[DONE]` 之后各调一次 `asyncExtractMemories`；`context.WithoutCancel` 剥掉请求取消信号（`runCtx` 在 handler 返回时会被 cancel），自带 60s 超时后台跑，失败只记 `slog.Warn`
  - 输入：本轮 user 提问（`lastUserContent`）+ 最终回答（`run.content`，正文只含最终稿）+ 候选记忆（pinned + 最近 10 条——`SearchMemories` 的关键词是整串 LIKE，一句话那么长的 query 基本命不中，故不按原话检索）
  - 输出契约：`{"ops":[{"op":"add|update|delete",...}]}`，一次最多 4 条；`update` 用 `*bool` 区分「没传 pinned」与「显式取消固定」；空白 content 丢弃；`parseAIMemoryOps` 容忍代码块围栏与前后解释，解析不了当作「没有要记的」
  - 落库：复用 `AddMemory` / `UpdateMemory` / `DeleteMemory`，`source=auto`、`source_ref=会话 id`；撞 `ErrMemoryDuplicate` 视为已合并、跳过；单条失败不打断其余
  - 成本开关：`ai.chat.memory_extract`（缺省开；`config.yaml` 写 `${AI_MEMORY_EXTRACT:-true}`，显式 false 关闭——`*bool` 才能穿过 `mergeConfig` 的零值合并）
  - 跳过：user 提问 < 6 字（"好""继续"）或回答为空时不花这次调用
  - 校验：`TestExtractMemoriesAppliesOps`（update/add/delete 全路径 + 空白 op 丢弃 + 输入带 id）、`TestExtractMemoriesIgnoresJunkReply`、`TestAsyncExtractSkipsTrivialTurn`、`TestHandleAIChatTriggersMemoryExtract`（端到端接线：对话后库里真多一条 `source=auto`）；HTTP 用例默认关抽取（`setupTestServerWith` / `aiApprovalTestServer`），避免上游调用计数被多打一次；`go test -tags sqlite_fts5 ./...` 全绿

### Changed

- **桌面宠物尺寸缩小到原来的 1/4**
  - `PetLayer.vue` 的 `PET_W/PET_H` 由 `176/182` 调整为 `44/45.5`，位置边界、拖拽、碰撞避让及 World 目标尺寸随之同步；`.pet` 改为 `44px × 45.5px`，`.pet-canvas` 与 `<Pet2D :size>` 改为 `44`，接地阴影缩放为 `24px × 5px` 并同步缩小画布投影

- **M5：换皮肤验证（新增 `slate` 主题 + 主题注册表 / 切换器 + 明暗属性完整支持）**
  - 新增验证主题 `frontend/src/styles/themes/slate/`：
    - `light.css`：暖灰纸感浅色（`--c-bg-page: #e9e7e2`、`--c-accent: #0f766e`、墨绿强调），覆盖 contract 全部 32 个 `--c-*` 令牌 + `--md-*` / `--hl-*` / `--td-ev-*` / `--sh-card` / `--sh-panel`
    - `dark.css`：深墨绿暗色（`--c-bg-page: #0c1110`、`--c-accent: #2dd4bf`），显式 `[data-color-scheme="dark"]` 与 `@media (prefers-color-scheme: dark)` auto 两份选择器完整覆盖
    - `skin.css`：实色 / 细线 / 低饱和纸感皮肤，覆盖全部 `--skin-*`（含移动 `--skin-glass*` / `--skin-ring`）与 `--ntf-*` 令牌，明暗与 auto 媒体双份
    - `element.css`：Element Plus 圆角微调；`meta.ts`：主题元数据（id `slate` / name `Slate` / preview 色号）
  - 主题注册与持久化：新增 `styles/themes/registry.ts`（`THEMES` / `getStoredTheme` / `getStoredScheme` / `applyTheme` / `initTheme`，`localStorage` key `wb:theme` / `wb:color-scheme`，默认 `aurora + auto`）；`main.ts` 启动调用 `initTheme()`；`index.html` 根节点补 `data-color-scheme="auto"`
  - 切换入口：新增 `components/shell/ThemeSwitcher.vue`（`Segmented` 选择主题与外观 auto/light/dark，只改 `<html data-theme data-color-scheme>`）；挂在 `layouts/DefaultLayout.vue` Account 弹窗
  - `aurora` 主题适配：`light.css` 补 `color-scheme: light`；`dark.css` 支持 `data-color-scheme="light"` 排除与显式 `dark`；`mobile.css` / `skin.css` 的移动分支限定 `:root[data-theme="aurora"] .m-app/.aurora-theme` 并支持显式明暗（auto 媒体 + 显式 dark 双份），避免移动端色板泄漏到 `slate`；`themes/index.css` 注册 `slate` 并按主题分组加载
  - 门禁：`scripts/check-ui-tokens.mjs` 新增主题完整性校验（`contract.css` 全部 `--c-*` 必须同时出现在每个主题 `light.css` 与 `dark.css`）
  - 文档同步：`docs/11-ui-design-system.md` 头部状态、§1 现状、§2.2 主题树、§4.1 / §5.2、§6.1 新增 `.theme-` 前缀、§7.2 主题完整性校验、§8 M5 标为已完成与验收结果；`docs/README.md` `docs v3.06` 记录
  - 校验：`pnpm build`（UI 门禁 + 主题完整性 + `vue-tsc --noEmit` + `vite build`）通过；无头浏览器实测 `aurora/light`、`aurora/dark`、`slate/light`、`slate/dark`、`slate/auto`（OS 明 / 暗）、`localStorage` 刷新恢复均命中正确令牌（`--c-bg-page` / `--c-accent` / `--skin-grad`）

- **M3 批 17：裸 `z-index` / `!important` 清零 + 门禁扩展（M3 完成）**
  - 新增 L2 局部层叠令牌（`styles/tokens/components.css`）：`--z-local-1/2/3/4/5/6/8/9/10/30/40/60/61/100/1499/1500/1600`，承载组件内部相对层叠层级（与全局 `--z-*` 浮层表分离）；脚本将 `.vue` 与 5 个全局样式表 46 处裸 `z-index` 全部替换为 `--z-local-*`（3000 用全局 `--z-context-menu`）
  - 去 `!important`（业务侧仅允许 `themes/*/element.css` 与 `lib/print.ts`）：
    - `layouts/DefaultLayout.vue` + `styles/style.css`：侧栏内联宽度改 CSS 变量 `--sb-w`，`.sidebar { width: var(--sb-w, 280px) }`；移动端抽屉 `.sidebar, .sidebar.collapsed { width: 280px }` 直接生效，移除 `width:280px !important`；`.sidebar-toggle { display:none }` 去掉 `!important`；`[v-cloak]` 去掉 `!important`
    - `components/ai/AiChat.vue`：面板内联宽度改 `--ai-panel-w`，`.ai-panel { width: var(--ai-panel-w, 440px) }`，移动断点 `.ai-panel:not(.theater) { width: calc(100vw - 24px) }` 去掉 `!important`；`styles/ai-chat.css` `.ai-zoom-svg svg` 去掉 `max-width: none !important`
    - `components/ui/ModalShell.vue` / `DrawerShell.vue`：内联宽度分别改 `--modal-w` / `--drawer-w` 自定义属性，CSS 基础宽度消费变量，移动断点直接覆写 CSS 宽度（移除 `100vw !important`）
    - `components/pipeline/PipelineStepEditor.vue`：`.pse-fld .ui-textarea.pse-karea, .pse-kv .ui-textarea.pse-karea { height: auto }` 用选择器权重替代 `height:auto !important`
    - `styles/mobile.css` iOS 输入字号 16px 去掉 `!important`；`styles/desktop.css` `.tdlg .postponed-info` 去掉 `font-size !important`
    - `styles/style.css`（body / `.json-viewer` / `.markdown-body code` / `.text-preview`）与 `styles/todo.css`（Markdown 编辑区）共 5 处 `font-family` 字面量改为 `var(--font-sans)` / `var(--font-mono)`
  - `frontend/scripts/check-ui-tokens.mjs`：新增裸 `z-index:`、`!important`、`font-family` 字面量检查（忽略注释；`styles/tokens` / `styles/themes` 豁免，`lib/print.ts` 不在扫描范围）
  - 文档同步：`docs/11-ui-design-system.md` 头部状态、§1 现状说明、§3.3 层级行（L2 `--z-local-*`）、§8 M3 标为已完成并追加批 17；`docs/README.md` `docs v3.05` 记录
  - 校验：`pnpm build`（扩展门禁 + `vue-tsc --noEmit` + `vite build`）通过；全仓 `.vue` 与 5 个全局样式表裸 `z-index` / `!important` 为 0（`styles/themes/aurora/element.css` 与 `lib/print.ts` 打印层按规范豁免）

- **M3 批 16：分段控件迁移 `Segmented`（Todo / 定时任务 / 管线 / 移动端筛选项）**
  - `components/ui/Segmented.vue`：新增 `block` prop（通栏等分：`display:flex; width:100%` + item `flex:1`）与 `SegmentedOption.badge`（可选计数角标，渲染 `.ui-segmented-badge`）；item 改 inline-flex 以容纳角标
  - `components/pipeline/PipelineStepEditor.vue`：needs 模式 `.pse-seg`（默认前一步 / 无依赖并行 / 指定上游）→ `Segmented block size="sm"`（新增 `NEEDS_MODE_OPTIONS` 与 `onNeedsModeChange`）
  - `views/TodoView.vue`：顶栏视图切换（四象限 / 看板 / 日历）与日历视图切换（日 / 周 / 月 / 列表）两处 `.td-seg` → `Segmented`（新增 `TAB_SEG_OPTIONS` / `CAL_SEG_OPTIONS` 与 `onTabSeg` / `onCalSeg`），删除 `desktop.css` 的 `.td-seg*` / `.td-cal-seg` 规则
  - `views/AiJobsView.vue`：任务列表筛选 `.ajl-filter-tabs` / `.ajl-ftab` ×3 → `Segmented`（`listFilterOptions` 带 `badge` 计数），删除局部 `.ajl-filter-tabs` / `.ajl-ftab*` 规则
  - 移动端：`views/mobile/MInbox.vue` `.mi-seg` → `Segmented block`（`.mi-seg-wrap` 仅保留外边距）；`views/mobile/MTodo.vue` `.mt-seg` → `Segmented block`（选项 label 拼接计数，删除深色媒体覆盖）
  - 保留各页结构的非分段形态：下划线页内 Tabs（`.sidebar-tab` / `.rec-tab` / `.ai-rail-tab`）、底部导航 `.m-tab`、操作/状态 chip（`.jw-chip` / `.pg-chip`）
  - 文档同步：`docs/11-ui-design-system.md` §4.1 `Segmented` 补 `block` / `badge` 与迁移范围、§8 M3 进度追加批 16 与剩余清单；`docs/README.md` `docs v3.03` 记录
  - 校验：`pnpm build`（UI 门禁 + `vue-tsc --noEmit` + `vite build`）通过；`.td-seg` / `.mi-seg` / `.mt-seg` / `.pse-seg` / `.ajl-ftab` 模板与样式引用清零（仅 `Segmented.vue` 注释保留 `.td-seg` 来源说明）

- **M3 批 15：padding / margin / gap 间距 px 刻度全仓归并 + 门禁扩展**
  - 新增 L2 大留白令牌（`styles/tokens/components.css`）：`--sp-lg-1: 48px` / `--sp-lg-2: 56px` / `--sp-lg-3: 64px` / `--sp-lg-4: 72px` / `--sp-lg-5: 80px`（承接 Hero / 登录页 / 目录缩进 / 空态等 >40px 留白）
  - 脚本机械清扫 `.vue` 与 5 个全局样式表，共改动 71 个文件：`padding` / `margin` / `gap` / `row-gap` / `column-gap` 及方向简写（`-top/right/bottom/left/inline/block`）内的 px 值按 4px 基准就近归并到 `--sp-1..8` 与 `--sp-lg-1..5`；负值输出 `calc(var(--sp-*) * -1)`；`0px` 归一为 `0`；`calc(...)` / `env(...)` 内嵌 px 同步替换
  - `frontend/scripts/check-ui-tokens.mjs`：新增 padding / margin / gap 硬编码 px 检查（忽略注释）
  - 文档同步：`docs/11-ui-design-system.md` §3.3 间距行补 L2 大留白令牌、§7.2 门禁口径补间距检查、§8 M3 进度追加批 15 与剩余清单；`docs/README.md` `docs v3.02` 记录
  - 校验：`pnpm build`（扩展后的 UI 门禁 + `vue-tsc --noEmit` + `vite build`）通过；全仓 `.vue` 与 5 个全局样式表扫描 padding / margin / gap 硬编码 px 为 0

- **M3 批 14：字号 / 字重 / 圆角 px 刻度全仓清扫 + 打印样式令牌化 + 门禁扩展**
  - 新增 L2 刻度令牌（`styles/tokens/components.css`）：`--fs-display-sm: 28px` / `--fs-display-md: 32px` / `--fs-display-lg: 38px`（承接登录品牌 / 首页 hero / 移动端页头 / 空态图标等 >22px 展示型字号）与 `--modal-sheet-r: 26px`（底部抽屉上圆角，替代 ModalShell 等处的裸 26px）
  - 脚本机械清扫 `.vue` 与 5 个全局样式表（`style.css` / `desktop.css` / `mobile.css` / `todo.css` / `ai-chat.css`），共改动 63 个文件：
    - `font-size`：<=10.5 → `--fs-code`；11–11.5 → `--fs-1`；12–12.5 → `--fs-2`；13–13.5 → `--fs-3`；14–15 → `--fs-4`；16–17 → `--fs-5`；18–19 → `--fs-6`；20–22 → `--fs-7`；23–29 → `--fs-display-sm`；30–35 → `--fs-display-md`；>35 → `--fs-display-lg`
    - `font-weight`：400 → `--fw-regular`；500/550 → `--fw-medium`；600/650 → `--fw-semibold`；700/800 → `--fw-bold`
    - `border-radius`：逐值映射 <=6 → `--r-sm`、<=8 → `--r-md`、<=11 → `--r-lg`、<=25 → `--r-xl`、<=30 → `--modal-sheet-r`、更大 → `--r-pill`（99/999），`50%` 圆形与 `0` 保留；复合四角写法逐角替换
    - `font:` 简写中的字重 / 字号一并替换为 `--fw-*` / `--fs-*` 令牌
  - `lib/print.ts`：补齐打印样式说明（为何固定浅色、为何允许颜色字面量 / `!important`）；打印 iframe `:root` 强制浅色覆盖从旧 `--dw-*` / `--bg` 变量改为完整语义令牌 `--c-*` / `--md-*` / `--hl-*` 与关键 `--skin-*`，与当前样式消费的变量一致
  - `frontend/scripts/check-ui-tokens.mjs`：新增字号 / 字重 / 圆角 / `font:` 简写硬编码 px 检查（忽略注释行）
  - 文档同步：`docs/11-ui-design-system.md` §3.3 补展示型字号 L2 说明、§7.2 门禁口径补刻度检查、§8 M3 进度追加批 14 与剩余清单；`docs/README.md` `docs v3.01` 记录
  - 校验：`pnpm build`（扩展后的 UI 门禁 + `vue-tsc --noEmit` + `vite build`）通过；全仓 `.vue` 与 5 个全局样式表扫描 `font-size` / `font-weight` / `border-radius` / `font:` 硬编码 px 为 0

- **M3 批 13：页面自有控件迁移批 2（流水线 / AI 工具审批 / 管理侧栏 / 移动端按钮 → 基础组件）**
  - `components/ui/IconButton.vue`：新增 `plain` prop（透明无边框 + hover 轻底），用于移动端顶栏 / 面板工具图标按钮
  - `components/pipeline/PipelineRunView.vue`：`.pc-btn` ×2（只看某步 / 复制日志）→ `Button size="sm" variant="secondary"`，删除 `.pc-btn*` 样式
  - `components/pipeline/PipelineStepEditor.vue`：步骤删除 `.pse-iconbtn` → `IconButton size="sm" label="删除步骤"`，删除 `.pse-iconbtn*` 样式
  - `components/sidebar/AdminSidebar.vue`：搜索清除 `.clear-btn` → `IconButton size="sm" plain`（`.search-clear` 只留绝对定位），`.new-btn` → `Button size="sm" variant="primary"`（`style="margin-left:auto"` 右对齐）；删除 `.new-btn*` / `.clear-btn` 样式与皮肤令牌 `--skin-btn-new-grad` / `--skin-btn-new-shadow`
  - `components/ai/ToolCallList.vue`：审批区 3 个 `.ai-tool-btn` → `Button size="sm"`（本会话内允许 secondary / 批准 primary / 拒绝 danger-ghost），删除 `styles/ai-chat.css` 中 `.ai-tool-btn*` 规则
  - 移动端：`views/mobile/MAI.vue` 6 处 `.mai-icon-btn` → `IconButton plain`（设置 / 会话支持 `:active`），局部只留 accent 色与 22px 图标尺寸；`MFileView.vue` / `MFiles.vue` / `MHome.vue` / `MTodo.vue` / `MShareView.vue` 的 `.m-back-btn` / `.m-icon-btn` → `IconButton(plain)`（`MTodo` 刷新保留 `.m-header-refresh` 绝对定位），`MShareView` `.ms-pwd-btn` → `Button(primary)`（`.ms-pwd-row` 仅调高度 38px）；删除 `styles/mobile.css` 的 `.m-back-btn` / `.m-icon-btn` 及各页 scoped 视觉规则
  - `views/mobile/MProfile.vue`：邮箱编辑取消 / 保存 `.m-btn-s` ×2 → `Button size="sm"`（secondary / primary）；退出登录 `.m-logout` → `Button size="lg" variant="danger-ghost"`（`.m-logout-wrap` 负责外边距，`:deep(.ui-btn)` 保留 50px 通栏高度）
  - `views/mobile/MHome.vue`：`.m-btn` 实为 RouterLink 内装饰 CTA，改名 `.m-cta` + `.m-cta--primary` / `.m-cta--ghost`
  - 文档同步：`docs/11-ui-design-system.md` §4.1 `IconButton` 补 `plain`、§8 M3 进度追加批 13 与剩余清单；`docs/README.md` `docs v3.00` 记录
  - 校验：`pnpm build`（UI 门禁 + `vue-tsc --noEmit` + `vite build`）通过；全仓扫描已无 `.pv-btn` / `.ai-icon-btn` / `.pc-btn` / `.ai-tool-btn` / `.clear-btn` / `.new-btn` / `.pse-iconbtn` / `.mai-icon-btn` / `.m-back-btn` / `.m-icon-btn` / `.ms-pwd-btn` / `.m-btn-s` / `.m-logout` 等页面自有按钮类

- **M3 批 12：页面自有控件迁移批 1（预览工具栏 / AI 头部图标 / 下载与返回类按钮 → 基础组件）**
  - `components/editor/CodePreview.vue` / `JsonViewer.vue` / `XmlViewer.vue` / `FileViewer.vue`：13 处 `.pv-btn` → `Button size="sm"`；`Wrap` 开关用 `:variant="wrap ? 'primary' : 'default'"` + `:aria-pressed="wrap"`；删除 `style.css` 的 `.pv-btn*` 与 `desktop.css` 的 `.editor-area .pv-btn*` 覆盖
  - `components/ai/AiChat.vue`：头部 3 个 `.ai-icon-btn`（剧场模式 / 新对话 / 收起）→ `IconButton`（`label` 必填、剧场模式 `:active="theater"`），删除局部及 `desktop.css` 的 `.ai-icon-btn*` 样式；`components/ai/AiRailPanel.vue`：2 处刷新按钮 → `IconButton`，删除局部样式
  - `components/editor/FileViewer.vue`：二进制下载 / 微信兜底下载两个 `<a class="btn-download">` → `Button`（`onDownload` 已全部走程序化下载），删除 `style.css` 的 `.btn-download*` 规则；`lib/print.ts` 打印隐藏交互控件选择器 `.btn-download` 改 `.ui-btn`
  - `views/TodoView.vue`：只读提示条 `.btn-return` → `Button size="sm" variant="ghost"`（`style="margin-left:auto"` 保留右对齐），删除 `todo.css` / `desktop.css` 的 `.btn-return*` 规则
  - `views/RunView.vue`：顶部 `.rv-ghost` → `Button size="sm" variant="ghost"`，删除 scoped `.rv-ghost` 样式
  - `components/audit/AuditPane.vue`：邮件抽屉 `.mail-link` → `Button size="sm" variant="ghost"`，删除 `.mail-link` 样式
  - 文档同步：`docs/11-ui-design-system.md` §8 M3 进度追加批 12 与剩余清单；`docs/README.md` `docs v2.99` 记录
  - 校验：`pnpm build`（UI 门禁 + `vue-tsc --noEmit` + `vite build`）通过；全局样式表不再含 `.pv-btn` / `.ai-icon-btn` / `.btn-download` / `.btn-return` 选择器

- **M4 完成：Element Plus 收口（日期选择器包装 + 移动端表单组件化 + 主题映射 + UI 门禁）**
  - 新增 `frontend/src/components/ui/DatePicker.vue`：Element Plus 日期 / 日期时间 / 范围选择器的唯一包装（`defineOptions({ inheritAttrs: false })` + `v-bind="$attrs"` 透传 type / format / value-format / placeholder / style / clearable，统一接管 `modelValue` / `update:modelValue`）
  - `components/modal/ShareModal.vue`：移动端表单从 `el-form / el-form-item / el-input / el-input-number / el-date-picker / el-button` 改为 `Field` + `Input` + `DatePicker` + `Button`（ `maxAccessCount` 用 `Number(v) || 0` 保持数字；新增 `.share-mobile-form` / `.share-mobile-row` 局部布局样式）；底部按钮桌面 / 移动统一 `Button`
  - `views/TodoView.vue`：3 处 `el-date-picker`（计划开始 / 截止 / 重复截止日）改 `DatePicker` 并注册组件
  - 新增 `frontend/src/styles/themes/aurora/element.css`：把 Element Plus 主题变量（`--el-color-*` / `--el-text-color-*` / `--el-bg-color*` / `--el-fill-color-*` / `--el-border-color-*` / `--el-border-radius-*` / `--el-font-size-base` / `--el-box-shadow-light` / `--el-mask-color`）映射到语义令牌；并把 `.el-date-range-picker` 3 条（原 `style.css`）与 `.tdlg` 日期 / 输入相关 5 条 / 2 条（原 `todo.css` / `desktop.css`）迁入；在 `themes/index.css` 中位于 `aurora/skin.css` 之后加载
  - 新增 `frontend/scripts/check-ui-tokens.mjs` 门禁脚本并接入 `package.json`（`check:ui`；`build` 变为 `node scripts/check-ui-tokens.mjs && vue-tsc --noEmit && vite build`）：检查非令牌 / 主题文件中的硬编码颜色（hex / rgb / rgba）、业务侧 `<el-*>` / `:deep(.el-*)` 直引、`.vue` 模板中的 legacy 全局控件类
  - 文档同步：`docs/11-ui-design-system.md` 头部状态、§2.2 主题目录树补 `element.css`、§4.3 Element Plus 规则与 `.el-*` 覆盖迁移说明、§8 M3 剩余与 M4 标为已完成；`docs/README.md` `docs v2.98` 记录
  - 校验：`pnpm build`（UI 门禁 + `vue-tsc --noEmit` + `vite build`）通过；业务代码 `<el-*>` / `:deep(.el-*)` 为 0；`.el-*` 仅存在于 `components/ui/DatePicker.vue` 与 `themes/aurora/element.css`（原生控件 `:not(.el-*)` 排除选择器除外）

- **M3 批 11：`DataTable` 迁移收件箱 / 审计 / 邮件三表 + 删除 legacy 全局控件样式 + Spinner 收口**
  - `components/ui/DataTable.vue`：新增 `rowClass` prop（字符串或 `(row, index) => string`），行 `<tr>` 合并 `clickable / open / rowClass` 类名，供未读行等业务态样式（`InboxPane` 未读加粗）
  - `components/audit/AuditPane.vue`：审计日志表（9 列）与邮件记录表（8 列）迁移到 `DataTable`；审计列定义 `auditColumns` / 邮件 `mailColumns`（宽度走 colgroup），单元格用 `cell-category/action/target/status/duration/user` 等具名插槽，审计详情展开行用 `detail` 插槽，空态 / loading 走组件 props；`clickable` + `@row-click` 接 `onAuditRowClick` / `onMailRowClick`；`audit-target` / `mail-to` / `mail-subject` / `mail-related` 改行内块排版；删除局部 `.data-table .c-*` 列宽样式
  - `components/inbox/InboxPane.vue`：消息表迁移 `DataTable`（`inboxColumns`、`row-key="id"`、`:row-class` 未读、`empty-text` 按筛选切换、`cell-status/subject/summary/source/createdAt` 插槽），删除局部 `.data-table` 样式，`inb-subject` / `inb-sum` 加 `display:block` 保持省略
  - Spinner 收口：`views/LoginView.vue` 登录按钮加载态改 `<Spinner size="sm" />`（局部 `:deep(.ui-spinner)` 覆盖为白色系），`components/editor/FileViewer.vue` 加载态改 `<Spinner />`，`components/sidebar/TreeNode.vue` 树加载态用 `<Spinner size="sm" />` 替代 `v-html` 注入的字符串；`desktop.css` 树行 `.tw .spinner` 改 `.tw .ui-spinner`
  - 删除已无引用的 legacy 全局样式：`style.css` 的 `.btn` / `.btn:hover` / `.btn-primary` / `.btn-danger` 与 `.spinner` / `@keyframes spin`；`desktop.css` 的 `.btn*`（含 ghost / secondary / danger-ghost）、`.form-input*`、`.icon-btn*`、`.pill*`、`.switch` / `.slider`、`.data-card` / `.data-table` / `.data-row` / `.data-detail` / `.data-empty`、`.rp-actions .btn`、`.ub-actions .btn`、`.aijobs-page .form-input` 等；保留仍在用的 `.btn-download`（`FileViewer` 下载链接）与 `.btn-return`（`TodoView` 只读条）
  - 文档同步：`docs/11-ui-design-system.md` §4.1 `DataTable` 补 `rowClass` 与迁移完成说明、§8 M3 进度追加批 11 与剩余清单；`docs/README.md` `docs v2.97` 记录
  - 校验：`pnpm build`（`vue-tsc --noEmit` + `vite build`）通过；全仓 `.vue` 无 `.spinner` / `.data-card` / `.data-table` / `.data-row` / `.data-detail` / `.data-empty` / `.btn` 等 legacy 类引用；`style.css` / `desktop.css` 去注释后不再含已删 legacy 选择器（仅余 `.btn-download` / `.btn-return`）

- **M3 批 10：存量控件迁移批 3（PipelineStepEditor / AdminView / AiJobsView → 基础组件；全仓 `.vue` 清零全局 `.btn` / `.icon-btn` / `.pill` / `.form-input` / `.switch`）**
  - `components/pipeline/PipelineStepEditor.vue`：13 处 `.form-input` 迁 `Input` / `Select` / `Textarea`（含 id / uses / retry / if、`type=select|textarea|list|number|text` 动态字段、extraRows 与通用键值行）；retry 用 `:model-value` + `@update:model-value="form.retry = Number($event) || 0"` 保数字类型；`pse-fld` / `pse-kv` 尺寸规则改 `.ui-input` / `.ui-textarea` / `.ui-select-wrap` / `:deep(.ui-select)`
  - `views/AdminView.vue`：页头 / 用户操作 / 新建 / 启用 / 编辑 / 重置密码弹窗按钮 `.btn*` → `Button`；15 处表单控件 → `Input` / `Select`（新增 `roleOptions` 保留 `r.id` 类型，避免原生 select 字符串化）；功能开关自绘 `.switch` / `.slider` → `Switch` 并删除 42 行局部样式；`.ub-actions .btn` 响应式规则改 `.ui-btn`；`.form-row .form-input` 改 `.form-row .ui-input, .form-row .ui-select-wrap`
  - `views/AiJobsView.vue`：全部 `.btn` / `.router-link.btn` → `Button`（21 处：任务列表 / 详情面板 / 模拟条 / 校验弹窗 / 观察提示；small → `size="sm"`、danger → `variant="danger"`、primary → `variant="primary"`、`router.push('/runs')` 代替 router-link）；全部 `.pill` → `Tag`（7 处 + 状态辅助函数 `jobStatusClass` / `jobRunStatusClass` 改为 `jobStatusTone` / `jobRunStatusTone` 返回 `ok/err/info/neutral`）；scoped `.pill*` / `.btn*` 样式改为 `.ui-tag` / `.ui-btn`（`.ajl-page .ui-btn` 保持 30px，`.ui-btn--sm` 26px，`.jw-page .ui-btn--sm` 26px）或删除重复皮肤
  - 文档同步：`docs/11-ui-design-system.md` §8 M3 进度追加批 10 与剩余清单；`docs/README.md` `docs v2.96` 记录
  - 校验：`pnpm build`（`vue-tsc --noEmit` + `vite build`）通过；全仓 `.vue` 类属性扫描 `.btn` / `.icon-btn` / `.pill` / `.form-input` / `.switch` 引用为 0

- **M3 批 9：存量控件迁移批 2（HomeView / TodoView / AuditPane / InboxPane → `Button` / `IconButton` / `Tag` / `Input` / `Select`）**
  - `views/HomeView.vue`：站内信铃铛 `.icon-btn.plain` → `IconButton class="plain"`；`kindCls` / `PRIORITY_PILL.cls` 改为 `kindTone` / `tone`（`info` / `warn` / `err` / `neutral`），模板 `pill` → `Tag`；个人资料昵称 / 邮箱 `<input class="form-input">` → `Input`；弹窗取消 / 保存 → `Button`；删除局部 `.icon-btn*` 与 `.pill*` 规则，`.profile-row .form-input` 改 `.profile-row .ui-input`
  - `views/TodoView.vue`：顶栏导入 / 清空 / 导出 `.icon-btn` → `IconButton`；新建任务 / 弹窗删除（danger）/ 跳过 / 取消 / 保存 → `Button`；已完成、优先级、任务标签、状态 pill → `Tag`（`priorityPill` / `statusPill` 重命名为 `priorityTone` / `statusTone` 并返回 tone）；标签自定义色点通过 `Tag` 新增的 `--tag-dot-color` CSS 变量透传（`components/ui/Tag.vue` `.ui-tag-dot { background: var(--tag-dot-color, currentColor) }`）
  - `components/audit/AuditPane.vue`：筛选工具条的下拉 → `Select`（新增 `LIMIT_OPTIONS` 数值选项走 `options`，保留原始类型）、文本 / 日期输入 → `Input`；查询与上一页 / 下一页 → `Button`；样式 `.audit-filters .form-input` 改 `:deep(.ui-input)` / `:deep(.ui-select)` 收窄高度字号
  - `components/inbox/InboxPane.vue`：筛选下拉 → `Select`（默认插槽保留 `<option>`，`onFilterChange` 改接收值）、加载更多 / 详情抽屉动作按钮 → `Button`；`.inb-select` 改为 `:deep(.ui-select)` 尺寸
  - 文档同步：`docs/11-ui-design-system.md` §8 M3 进度追加批 9 与剩余清单；`docs/README.md` `docs v2.95` 记录
  - 校验：`pnpm build`（`vue-tsc --noEmit` + `vite build`）通过；4 个文件 grep 全局 `.btn` / `.icon-btn` / `.pill` / `.form-input` 均为 0（`AuditPane` / `InboxPane` 的 `.data-card` / `.data-table` 留待 `DataTable` 迁移）

- **M3 批 8：存量控件迁移批 1（全局 `.btn` / `.icon-btn` / `.pill` / `.form-input` → 基础组件，14 个文件）**
  - `layouts/DefaultLayout.vue`：关闭按钮 `.btn` → `Button`
  - `components/modal/ShareModal.vue`：关闭按钮 `.icon-btn.sd-close` → `IconButton`（保留 `sd-close` 类名兼容弹窗全局样式）
  - `components/editor/FileViewer.vue`：「已分享」`.pill.cool` → `Tag(tone="info")`
  - `components/ai/AiChat.vue`：剧场状态 `.pill.cool` + 手写 `.dot` → `Tag(tone="info", dot)`，局部样式选择器改 `:deep(.ui-tag-dot)`
  - `views/IndexView.vue`、`components/sidebar/SharesSidebar.vue`、`components/pipeline/PipelineRunView.vue`：`.pill` 状态标签 → `Tag`（s / cool / hot / ok 映射为 neutral / info / err / ok）
  - `views/PipelineRunsView.vue`：状态 / 模拟标签 → `Tag`（`statusCls` 的 ok/bad 映射到 ok/err，`.ri-dot` 保持原类名），刷新 / 返回按钮 → `Button`；删除文件内重复的 `.pill` / `.pill.ok` / `.pill.bad` / `.pill.accent` 局部样式
  - `components/sidebar/ExplorerSidebar.vue`：头部上传 / 刷新 `.icon-btn` → `IconButton size="sm"`（保持 24px 头部尺寸）
  - `components/pipeline/PipelineBoard.vue`：内联 JSON 编辑 `<textarea class="form-input mono">` → `Textarea(mono)`
  - `components/pipeline/PipelineSimDialog.vue`、`components/pipeline/PipelineJsonDialog.vue`、`views/InboxView.vue`、`views/RunView.vue`：底部 / 顶栏 `.btn` / `.btn-primary` → `Button`（primary / 默认）；`RunView` 的 `router-link.btn` 改 `Button` + `router.push('/runs')`
  - 文档同步：`docs/11-ui-design-system.md` §8 M3 进度追加批 8 与剩余清单；`docs/README.md` `docs v2.94` 记录
  - 校验：`pnpm build`（`vue-tsc --noEmit` + `vite build`）通过；14 个文件不再出现全局 `.btn` / `.icon-btn` / `.pill` / `.form-input` 类（`FileViewer` 的 `btn-download` 链接、页面自有 `.pv-btn` / `.ai-icon-btn` / `.pc-btn` 属自研控件，待后续批次处理）

- **M3 批 7b：`desktop.css` 收尾去硬编码 + 删除旧变量别名层 `legacy/aliases.css`**
  - `styles/desktop.css`（3096 行）：旧通用变量与 `--dw-*` 全量换成语义令牌并去掉新令牌的冗余 fallback；`--dw-hl-*` → `--hl-*`、`--dw-doc-*` → `--md-*`；`rgba(var(--dw-w), a)` → `color-mix(--c-text)`；主色 / 状态色 / 信息色的 `rgba(...)` 与十六进制值统一映射为 `--c-accent` / `--c-accent-alt` / `--c-err` / `--c-ok` / `--c-warn` / `--c-accent-hot` / `--c-accent-warm` 的 `color-mix()` 或对应 `-bg` 令牌；头像 / 用户圆角渐变改 `--skin-avatar-grad` / `--skin-avatar-fg`；阴影统一 `--sh-card` / `--sh-modal` / `--sh-panel`；`#fab-dock` Teleport 选择器保持原样
  - 全仓扫描确认无任何文件再引用旧变量（`--dw-*` / `--bg` / `--text` / `--border` / `--glass` 等 52 + 22 项），删除 `frontend/src/styles/legacy/aliases.css`，并从 `main.ts` 移除对应导入与注释（加载顺序变为 tokens → themes → style → todo → ai-chat → mobile → desktop）
  - 文档同步：`docs/11-ui-design-system.md` 更新头部状态、§1 现状说明、§2.2 目标树、§2.3 现行加载顺序、§3.2 映射表、§8 M3 进度追加批 7b；`docs/README.md` `docs v2.93` 记录
  - 校验：`pnpm build`（`vue-tsc --noEmit` + `vite build`）通过；5 个全局样式表（`style.css` / `desktop.css` / `mobile.css` / `todo.css` / `ai-chat.css`）与全部 `.vue` 扫描 `#hex` / `rgb()` / `--dw-` 为 0（`lib/print.ts` 打印专用浅色覆盖不在换肤层，未改）；旧变量全仓引用为 0

- **M3 批 7a：小型全局样式表去硬编码（`style.css` / `mobile.css` / `todo.css` / `ai-chat.css`）**
  - 机械迁移：四个样式表的旧通用变量与 `--dw-*` 全部换成语义令牌，并去掉新令牌后的冗余 fallback；`rgba(var(--dw-w))` 已在先前批次处理，剩余 `rgba(...)` 全部改 `color-mix()` 或语义令牌
  - `style.css`：滚动条 / 标签关闭 / 编辑器滚动条改 `--c-border` / `--c-text-mute`；JSON viewer 着色改 `--hl-key/str/num/type` + `--c-text-dim/mute`；表格滚动阴影改 `--c-scroll-shadow`；下载 / 主 / 危险按钮前景改 `--c-text-on-accent`，active/hover 用 `filter: brightness()` 代替暗色硬编码；移动端侧栏遮罩 / 抽屉阴影改 `--c-backdrop` / `--c-backdrop-soft` / `--sh-modal`
  - `mobile.css`：磁贴 / 胶囊 / 空态错误色改 `--c-ok` / `--c-warn` / `--c-err` / `--c-accent` 混色；Markdown 链接 / 表格 hover 改 `--c-accent` 混色；highlight.js 移动端配色改 `--c-code-body` / `--hl-*`
  - `todo.css`：任务弹窗浮层阴影、附件 chip hover、重复规则按钮前景、延期提示改 `--sh-modal` / `--c-err-bg` / `--c-text-on-accent` / `--c-warn-bg`
  - `ai-chat.css`：气泡 / 发送按钮 / 缩放控件前景改 `--c-text-on-accent`；工具卡片 / 审批态 / 按钮态改语义混色；RAG 引用 hover 改 `--c-accent` 混色；横向滚动遮罩改 `var(--c-text)`；SVG 预览底 / 图片缩放底 / 遮罩改 `--c-bg-panel` / `--c-backdrop-strong`；`mark` 高亮改 `color-mix(--c-warn)`
  - 新增 L2 令牌：`--c-backdrop`、`--c-backdrop-soft`、`--c-backdrop-strong`、`--c-scroll-shadow`（`styles/tokens/components.css`）
  - 文档同步：`docs/11-ui-design-system.md` §8 M3 进度追加批 7a；`docs/README.md` `docs v2.92` 记录
  - 校验：`pnpm build`（`vue-tsc --noEmit` + `vite build`）通过；四个样式表 grep `#hex` / `rgb()` / 旧 `--dw-*` / 旧通用变量均为 0

- **M3 批 6：移动端 + 首页 / 登录 / 管理页去硬编码（11 个文件；`.vue` 层颜色字面量与旧令牌清零）**
  - 机械迁移：`views/mobile/{MobileLayout,MHome,MFiles,MAI,MTodo,MInbox,MProfile,MShareView}.vue`、`views/{HomeView,LoginView,AdminView}.vue` 的旧通用变量 / `--dw-*` 全量换成语义令牌，并去掉新令牌冗余 fallback；`body` 内的渐变 / 阴影 / 内联 style 颜色同步迁移
  - 移动端：`MobileLayout` 未读角标改 `--c-accent-hot` / `--c-text-on-accent`；`MAI` 模型状态点 `--c-ok`、面板遮罩 `--c-overlay`、拖拽把手 `--sh-sheet`、玻璃卡阴影 `--sh-soft` / `--sh-modal`、mark 高亮 `color-mix(--c-warn)` + `--c-text`；`MTodo` 分段条 / 勾选圆点 / 状态按钮 / 上传按钮改 `--c-border` / `--c-ok` / `--c-warn` / `--c-accent`；`MInbox` 分段与标签改 `--c-err-bg` / `--c-ok`；`MHome` / `MFiles` / `MProfile` / `MShareView` 的强调底、绿色图标、密码按钮与错误色改语义令牌
  - 首页 / 登录 / 管理：`HomeView` 卡片渐变、头像、orb、进度条全部改 `--skin-grad` / `--skin-avatar-*` / `--skin-hero-*` / `--skin-prompt` / `--skin-float` 或 `color-mix()`，脚本内走势渐变字符串改 `var(--c-accent-warm)` / `var(--c-ok)`；`LoginView` 背景光斑、登录卡、错误条、提交按钮改语义令牌混色；`AdminView` 概览卡片色对象（`bg` / `color` 字符串）改 `color-mix()` 与令牌、开关滑块改 `--c-text-on-accent` / `--sh-thumb`、头像渐变改 `--skin-avatar-grad`、角色标签改 `--c-err` / `--c-warn` 浅底
  - 新增 L2 阴影令牌 `--sh-soft: 0 1px 2px rgba(0, 0, 0, .08)`（`styles/tokens/components.css`）
  - 文档同步：`docs/11-ui-design-system.md` §8 M3 进度追加批 6；`docs/README.md` `docs v2.91` 记录
  - 校验：`pnpm build`（`vue-tsc --noEmit` + `vite build`）通过；上述 11 个文件 grep `#hex` / `rgb()` / 旧 `--dw-*` / 旧通用变量均为 0；全仓 `.vue` 剩余匹配仅 `#fab-dock` Teleport 目标与 `#todo-app` 选择器

- **M3 批 5：编辑器与 Markdown 域去硬编码与令牌迁移（8 个组件）**
  - `components/editor/{EditorArea,CodePreview,FileViewer,XmlNode,JsonNode,XmlViewer,JsonViewer}.vue` 与 `components/markdown/MarkdownToc.vue`：旧通用变量 / `--dw-*` 换成语义令牌并去掉新令牌的冗余 fallback 色
  - JSON / XML 语法着色：`--dw-hl-key/fn/str/num` 改直接消费 `--hl-key` / `--hl-fn` / `--hl-str` / `--hl-num`；`CodePreview` 查找命中高亮改 `color-mix(in srgb, var(--c-warn) 28%, transparent)`
  - 媒体与预览：`FileViewer` 媒体舞台 `#000` 抽为皮肤令牌 `--skin-media-bg`（`themes/aurora/skin.css`）、iframe 预览底色 `#fff` → `--c-bg-panel`、媒体图标内白点 → `--c-text-on-accent`；`EditorArea` 关联任务状态 chip 底色 → `--c-warn-bg` / `--c-ok-bg`、浮层阴影 → `--sh-modal`
  - `MarkdownToc` 悬浮按钮 / 面板阴影 → `--sh-card` / `--sh-modal`；`lib/print.ts` 打印专用浅色覆盖（强制定白底）不在换肤层内，未改动
  - 文档同步：`docs/11-ui-design-system.md` §8 M3 进度追加批 5；`docs/README.md` `docs v2.90` 记录
  - 校验：`pnpm build`（`vue-tsc --noEmit` + `vite build`）通过；`components/editor/` 与 `components/markdown/` grep `#hex` / `rgb()` / 旧 `--dw-*` / 旧通用变量均为 0

- **M3 批 4：定时任务 / 管线编辑器 / Todo 去硬编码与令牌迁移（8 个文件）**
  - 机械迁移：`views/AiJobsView.vue`、`components/pipeline/{PipelineBoard,PipelineGraph,PipelineStepEditor,PipelineSimDialog,PipelineJsonDialog}.vue`、`components/todo/TaskConflictCard.vue`、`views/TodoView.vue` 的旧通用变量 / `--dw-*` 换成语义令牌并去掉新令牌的冗余 fallback；`rgba(var(--dw-w), a)` 改 `color-mix(--c-text)`
  - 颜色 / 阴影映射：强调 / 错误 / 成功 / 警告 / 信息 / 条件色统一走 `--c-accent` / `--c-err` / `--c-ok` / `--c-warn` / `--c-info` / `--pipe-cat-condition` 的 `color-mix()` 或对应 `-bg` 令牌；阴影改 `--sh-card` / `--sh-modal` / `--sh-thumb` / `--sh-drop`；步骤类别色板 `k-file/api/model/decision/map/mail/task/other` 在 `PipelineBoard` / `PipelineStepEditor` / `PipelineReplayInspector` 三处统一复用 L2 令牌 `--pipe-kind-*-fg/bg`（原重复内联色值删除）；流程图节点 / 端口类别色抽成 L2 令牌 `--pipe-cat-tool/api/llm/transform/condition/muted`；新增 `--sh-thumb`（开关滑块阴影）与 `--sh-drop`（SVG 节点 hover 投影）到 `styles/tokens/components.css`
  - `AiJobsView`：新工作台 / 列表页（`.jw-*` / `.ajl-*`）的 pill、callout、状态点、警告条、自定义开关、tab 选中阴影、卡片边框阴影、`--bg-soft` / `--accent-soft` 私有 fallback 全部令牌化；`TodoView` 指标圆点内联 `#8f93a8` → `var(--c-text-mute)`；`TaskConflictCard` 冲突行底色 → `--c-warn-bg`、对勾色 → `--c-text-on-accent`
  - 文档同步：`docs/11-ui-design-system.md` §8 M3 进度追加批 4；`docs/README.md` `docs v2.89` 记录
  - 校验：`pnpm build`（`vue-tsc --noEmit` + `vite build`）通过；上述 8 个文件 grep `#hex` / `rgb()` / 旧 `--dw-*` / 旧通用变量均为 0（`#todo-app` 为选择器、`Teleport to="#fab-dock"` 为目标节点 id）

- **M3 批 3：AI / 收件箱 / 审计 / 运行视图去硬编码与令牌迁移（13 个组件 / 视图）**
  - 机械迁移（脚本校验替换）：13 个文件里的旧通用变量与 `--dw-*` 全部换成对应语义令牌（`--c-*` / `--skin-*` / `--sh-*` / `--font-mono` / `--page-*`），并去掉新令牌后的冗余 fallback 色值（`var(--c-bg-active, #e4e6f1)` 等 → `var(--c-bg-active)`）；`rgba(var(--dw-w), a)` → `color-mix(in srgb, var(--c-text) a%, transparent)`
  - 硬编码色映射：`rgba(124,92,255,a)` → `color-mix(--c-accent)`、`rgba(255,77,157,a)` → `--c-err` / `--c-err-bg` / 混色、`rgba(52,211,153,a)` / `(43,150,114,a)` → `--c-ok` / `--c-ok-bg`、`rgba(34,211,238,a)` → `--c-accent-alt`、`rgba(255,176,32,a)` / `(207,154,58,a)` → `--c-warn` / `--c-warn-bg`、灰阶 `rgba(127,127,127,a)` / `rgba(0,0,0,a)` → `color-mix(--c-text)`；状态色 `#2b9672` → `--c-ok`、`#c8575d` / `#a5224a` → `--c-err`、`#9aa8a2` / `#b7c5be` / `#9e9e9e` → `--c-text-mute`、`#10a37f` → `--c-ok`；`#fff` → `--c-text-on-accent`
  - AI 域：`AiChat` / `AiComposer` 的主按钮 / 品牌渐变改 `--skin-ai-grad`（`themes/aurora/skin.css` 新增），浮层 / 面板阴影改 `--sh-modal` / `--sh-panel`；`AiSettingsPopover` 的 hover 改用 `--c-bg-hover`（删 `--hover-bg` 私有 fallback）；`RagRefTooltip` 阴影改 `--sh-modal`；`AiRailPanel` 用户角色徽标、删除按钮 hover 改语义令牌
  - 收件箱 / 审计：`InboxPane` / `AuditPane` 的状态徽标、分类徽标、证据标签边框 / 底色全部改语义令牌或 `color-mix()`，err 统一改 `--c-err`
  - 运行视图：`PipelineRunView`（拖拽分隔线聚焦环、日志行底色、错误输出块、跳过状态点、tab 标记）、`PipelineReplayInspector`（callout、状态点、pill）、`views/PipelineRunsView.vue`（列表 pill、tab 计数、状态点、选中态阴影）去色值；步骤类别色板 `k-file/api/model/decision/map/mail/task/other` 的 `--tone` / `--tint` 抽成 L2 令牌 `--pipe-kind-*-fg/bg`（`styles/tokens/components.css`），组件内改用 `var(--pipe-kind-*-fg/bg)`（`PipelineBoard` / `PipelineStepEditor` 待批次 4 同步复用）
  - 文档同步：`docs/11-ui-design-system.md` §8 M3 进度追加批 3；`docs/README.md` `docs v2.88` 记录
  - 校验：`pnpm build`（`vue-tsc --noEmit` + `vite build`）通过；13 个文件 grep `#hex` / `rgb()` / 旧 `--dw-*` / 旧通用变量均为 0（剩余 `#fab-dock` 为 Teleport 选择器、非颜色）

- **M3 批 2：弹层存量去硬编码 + 迁移到基础组件（`components/modal/`）**
  - `FilePickerModal.vue`：关闭按钮改 `IconButton`、底部取消 / 确定改 `Button`（secondary / primary），删除 `.fp-close` / `.fp-btn*` 局部样式；把手 / 分隔线 / 文字 / 选中态 / 勾选态全部改语义令牌（`--c-border-soft` / `--c-text*` / `--c-accent-bg` / `--c-accent` / `--c-bg-panel` / `--c-accent-text` / `--font-mono`）
  - `QuickSearchModal.vue`：遮罩改 `--c-overlay` + 模糊（与桌面弹窗一致）、`z-index: var(--z-modal)`、面板 `--c-bg-panel` / `--c-border` / `--sh-panel`；条目 / 分类徽标 / 边框 / 文字改语义令牌与 `color-mix()`（file = `--c-code-text` + `--c-accent-alt` 混色、task = `--c-accent-text` + `--c-accent`、session = `--c-err`）
  - `TaskPickerModal.vue`：底部按钮改 `Button`（取消 secondary / 挂载 primary），删除局部 `.btn` / `.btn-primary` 重复皮肤；提示、代码块、列表项、状态徽标、已关联标签颜色改语义令牌
  - `SharePasswordModal.vue`：输入框改 `Input`（`ref` 直接调用 `defineExpose` 的 `focus`）+ 取消 / 确认改 `Button`（secondary / primary），删除自写 `input` / `button` 样式，仅保留 `.error`（`--c-err`）
  - `ShareModal.vue`：桌面表单密码开关改 `Switch`（`togglePassword` 接受目标值）、桌面底部取消 / 提交改 `Button`（ghost / primary + `loading`）、移动端内联色 `--dw-mute` → `--c-text-mute`；关闭按钮沿用 `icon-btn sd-close`（受弹窗全局样式控制）、移动端表单仍用 `el-*`（13 处，归 M4 DatePicker / Select 包装回收）
  - 文档同步：`docs/11-ui-design-system.md` §8 M3 进度追加批 2；`docs/README.md` `docs v2.87` 记录
  - 校验：`pnpm build`（`vue-tsc --noEmit` + `vite build`）通过；`components/modal/` 全量 grep `#hex` / `rgb()` / 旧令牌 为 0；`<el-*>` 仅剩 `ShareModal.vue`（13 处）与 `TodoView.vue`（3 处，M4）

- **M3 批 1：外壳 / 侧栏 / 全局浮层去硬编码（颜色 / 渐变 / 阴影全部改语义令牌或 `color-mix()`，旧令牌引用清零）**
  - 改动文件：`App.vue`（`.form-required` `#e53935` → `--c-err`）、`layouts/DefaultLayout.vue`（侧栏头部 / 徽标 / 关闭按钮 / 用户徽标 / 账户弹窗 / 角色标签 / 组织列表 / kv 列表 / 退出按钮；头像装饰改 `--skin-avatar-fg|grad|shadow`）、`components/sidebar/{FileSidebar,InboxSidebar,AiJobsSidebar,AdminSidebar,AuditSidebar,ExplorerSidebar}.vue`、`components/shell/NotificationCenter.vue`、`components/tab/TabBar.vue`、`components/menu/FileContextMenu.vue`、`components/ui/ConfirmHost.vue`（按钮从 `.btn` / `.btn-primary` / `.btn-danger` 改为 `<Button variant="secondary | danger | primary">`）
  - `themes/aurora/skin.css` 承接装饰 / 玻璃表面令牌：`--skin-avatar-fg` / `--skin-avatar-grad` / `--skin-avatar-shadow`（用户头像）、`--skin-btn-new-grad` / `--skin-btn-new-shadow`（管理侧栏新建按钮）、`--ntf-*` 通知中心玻璃令牌（原散落在 `NotificationCenter.vue` 组件内，含明暗两套 + 新增 `--ntf-pill-shadow` / `--ntf-foot-shadow`，NotificationCenter 组件内局部令牌块删除）
  - 替换规则：`rgba(var(--dw-w), a)` → `color-mix(in srgb, var(--c-text) a%, transparent)`；`rgba(124,92,255,a)` → `color-mix(in srgb, var(--c-accent) a%, transparent)`；`--dw-*` / 旧通用变量 → 对应语义令牌（`--c-*` / `--skin-*` / `--font-mono` / `--sh-card` 等）；`AdminSidebar` 头像渐变用 `color-mix(--c-accent|warm|hot 55%, --c-text-on-accent)` 派生，避免硬编码浅色端点；`FileContextMenu` 阴影改 `--sh-card`、危险项 hover 底色改 `--c-err-bg`
  - 文档同步：`docs/11-ui-design-system.md` §4.1 `ConfirmHost` 行更新、§8 M3 标为进行中并记录批 1 进度；`docs/README.md` `docs v2.85` 记录
  - 校验：`pnpm build`（`vue-tsc --noEmit` + `vite build`）通过；上述 12 个组件文件 grep `#hex` / `rgb()` / 旧 `--dw-*` / 旧通用变量 均为 0

- **M1 令牌收口：设计系统令牌迁入 `styles/tokens/` + `styles/themes/`，旧变量名走兼容别名层（视觉零变化）**
  - 新增 `frontend/src/styles/tokens/contract.css`（L1 语义令牌契约清单，只声明名称不赋值）、`tokens/scales.css`（间距 / 圆角 / 字体 / 字号 / 行高 / 字重 / 两套阴影 / 动效 / 8 个 `--z-*` 层级）、`tokens/layout.css`（`--page-x/y/rail`、控件高度、图标四档）
  - 新增 `frontend/src/styles/themes/index.css`（唯一主题入口，`@import` 顺序 light → dark → mobile → skin）与 `themes/aurora/{light,dark,mobile,skin}.css`、`meta.ts`：`light.css` 承接原 `desktop.css` 浅色 `:root` 并赋值全部 32 个 L1 颜色令牌 + 文档域 `--md-*`、语法高亮 `--hl-*`、Todo 月视图 `--td-ev-*`；`dark.css` 承接原深色媒体块并覆盖全部 L1 令牌与深色阴影；`mobile.css` 承接原 `mobile.css` 的 `.m-app, .aurora-theme` 移动色板（只覆盖原改动过的令牌，`--dw-*` 继续按桌面值解析，保持移动端混用行为一致）；`skin.css` 承接 `--skin-*` 装饰 / 表面令牌（grad / rail / side / topbar / hero / prompt / float / ai-input / glass / ring / header-bg / preview-bg / code-bg / tab-active-bg）
  - 新增 `frontend/src/styles/legacy/aliases.css`：旧名兼容别名（52 个 `--dw-*` = 全局 49 + `.d-shell` 作用域 3，22 个通用旧变量，移动端作用域局部重声明 `--bg/--text/--accent/--grad/--glass*/--ring` 等；`--dw-w` 保留明暗两值），M3 清零后整文件删除
  - `style.css` 删除原 `:root` 旧变量与层级块；`desktop.css` 删除整段主题令牌 / 重映射 / 深色块与 `.d-shell` 骨架变量（仅保留外壳与覆盖规则）；`mobile.css` 删除整段令牌块（仅留 `.m-app, .aurora-theme { color: var(--text) }`）
  - `main.ts` 加载顺序改为 `tokens/contract → tokens/scales → tokens/layout → themes/index → legacy/aliases → style → todo → ai-chat → mobile → desktop`；`index.html` 的 `<html>` 挂 `data-theme="aurora"`
  - 文档同步：`docs/11-ui-design-system.md` M1 标为已完成并按实际落地修订（移动端色板先以作用域分支承接，`ModalShell` 的 `.aurora-theme` 补丁推迟到 M3 统一色板后删除）；`docs/README.md` `docs v2.82` 记录
  - 校验：`pnpm build`（`vue-tsc --noEmit` + `vite build`）通过，产物 `index-*.css` 含新令牌 / 皮肤 / 别名层；无头 Chrome 对比改动前后 99 个旧变量 × 5 种 DOM 作用域（login / desktop / desktop-modal / mobile / mobile-modal）× 浅色 / 深色，共 3366 个 `getComputedStyle` 计算值，`diffs=0`

- **MCP 只读工具免逐次审批 + 超长结果改为截断而不是报错**
  - 审批策略：新增 `mcpToolNeedsApproval`——服务配置 `read_only: true`（`ai.mcp.servers[]`）或 `tools/list` 自带 `readOnlyHint=true` 时 `NeedApproval=false`，搜索/抓取这类只读服务不再每个查询都弹确认；未声明只读的服务保持逐次审批。示例配置为 `exa-websearch` / `tavily` 打开 `read_only`（需重启生效）
  - 结果降级：`degradeToolResult` 新增单字段字符串截断——按 rune 二分出 16KB 预算内的前缀，保留原字段名并附 `truncated` / `bytes` / `note`。MCP 的 `{"result": "..."}` 大结果不再返回 `tool result too large` 让模型反复换词重试；数组截断与深层嵌套兜底行为不变
  - 文档：`02`（对话工具与审批）、`03`（跨请求状态与断连语义）、`05`（配置表）、`06`（安全边界）、`07`（能力现状）同步
  - 校验：新增 `TestMCPToolNeedsApproval`、`TestDegradeToolResultClipsLongString`；`TestDegradeToolResultFallsBackToPrefix` 改用深层嵌套形状；`go test -tags sqlite_fts5 ./internal/server/ ./internal/config/ ./internal/mcpclient/` 全绿

- **`/jobs` 列表的任务图标改为按目标类型区分**：原来一律是「上涨折线图」，与定时任务语义无关
  - `pipeline` 任务 → 流程图节点（两个圆角方块 + 连线），青色底
  - `ai` 任务 → 星芒（一大一小两个四角星），紫色底
  - 状态色优先级不变：`.dim`（未执行）/ `.err`（失败）排在类型色之后，仍会盖掉类型色
  - 校验：`vite build` 通过

- **收件箱 / 审计 / 邮件三张表统一到一套骨架**：此前是三份复制粘贴的样式（`inb-*` 一套、`audit-*` 一套，且 `table-layout` 一个 fixed 一个 auto，导致邮件表被挤断行）
  - 新增全局 `.data-card` / `.data-table` / `.data-row` / `.data-detail` / `.data-empty` / `.data-table .mono`（`styles/desktop.css`）：卡片外壳、吸顶表头、行 hover/展开态、空态、等宽列（`nowrap` + `ellipsis` 防溢出）一处定义，`table-layout: fixed`
  - `InboxPane.vue`：删掉 `inb-card` / `inb-table` / `inb-row` / `inb-empty` 及整段重复样式，只留列宽（状态 72 / 标题 220 / 来源 96 / 时间 132，摘要吃剩余）
  - `AuditPane.vue`：审计表与邮件表一起迁移，删掉 `audit-card` / `audit-table` / `audit-row` / `audit-detail-row` / `audit-empty` 规则，改为列宽类（时间 132、分类 80、目标 240、触发 88、状态 76、耗时 72、渠道 110、用户 90；邮件侧 来源 92、收件人 200、抄送 56、关联 180）
  - 效果：三张表 padding / 字号 / 边框 / hover 完全一致，列宽固定后「任务到期」「已发送」不再被压成两行
  - 校验：`vue-tsc --noEmit` / `vite build` 通过

- **抽屉改为「无蒙版面板」并补出入场动效**（`components/ui/DrawerShell.vue`）
  - 去掉 `.drawer-mask` 的全屏半透明遮罩与「点遮罩关闭」：`maskClose` 属性一并删除（无调用点）。宿主 `.drawer-host` 改为 `fixed inset: 0` + `pointer-events: none`，只有抽屉本体 `pointer-events: auto`——抽屉打开时左半边页面照常可点，收件箱/邮件记录能直接切下一条
  - 动效：挂载后一帧置 `open`，抽屉由 `translateX(100%)` + `opacity: .4` 过渡到原位（240ms `cubic-bezier(.22,.61,.36,1)`）；关闭时先退回再 `emit('close')`，否则父级 `v-if` 会立刻卸载，退场动画根本没机会播；`×` 与 ESC 都走同一条 `requestClose`
  - 无障碍：`prefers-reduced-motion: reduce` 下取消过渡，直接落到终态
  - 校验：`vue-tsc --noEmit` / `vite build` 通过

- **运行证据页 `/runs/:id` 补上「AI JOBS」侧栏**：此前该路由 `meta: { hideSidebar: true }`，进到运行视图就只剩流程图，想切到别的任务只能后退
  - 路由：`runs/:id` 由单 `component` 改为命名视图 `components: { default: RunView, sidebar: AiJobsSidebar }`，`meta.sidebarTitle = 'AI JOBS'`（与 `/jobs` 共用同一份任务侧栏；`DefaultLayout` 已按 `/runs/` 前缀让活动栏保持定时任务高亮）
  - 侧栏 `open()` 补跨页分支：当前路径在 `/runs/` 下时 `router.push({ path: '/jobs', query })`，否则仍只改 query——只改 query 会留在运行页
  - 校验：`vue-tsc --noEmit` 无错

- **运行视图右栏空态改为「本次运行」总览**：未选中节点时原来铺的是提示语 + 配色图例 + 四行虚线摘要，大半屏留白，且状态/步数与顶栏重复
  - 替换为一行 meta（状态 pill · `N / N 步` · 失败步数（有才显示）· 总耗时）+ 一份可点的步骤清单（状态点 / 步骤 id / 能力 / 单步耗时）；点一行即 `selectNode`，同时过滤下方运行日志
  - 右栏标题按态切换：未选中「本次运行」，选中「节点详情」；删掉 `.pi-sum` / `.pi-hint` / `.pi-legend`（含 `.lg` 配色图例）四组样式，新增 `.pi-run-meta` / `.pi-step*`
  - 新增 `runStepRows`：按定义里的步骤顺序对齐运行结果，定义缺失时退回运行步骤本身
  - 校验：`vue-tsc --noEmit` 无错

### Fixed

- **AI 对话：断连后审批卡片不再出现，手机端对话莫名失败**
  - 现象：手机端锁屏 / 切换 App / Wi-Fi 与蜂窝切换后，对话看起来仍在生成，但需要确认的工具卡片迟迟不出现；5 分钟后工具被判未确认，两次审批耗尽上游预算，run 以「对话未完成（上游错误或运行中断）」失败
  - 根因：`approval_request` / `approval_resolved` 只走 SSE、不写 `ai_runs.events`；断连后前端改用 `GET /api/ai/runs/{id}` 轮询恢复，`applyRunSnapshot` 只能重建 tool_call / tool_result，卡片没有 pending 态。服务端又只在写 socket 报错时才置 `disconnected`，半开连接下仍往死管道推审批
  - 事件落库：新增 `aiRunState.emit` / `Server.emitRunEvent` 统一出口（写 SSE + 立即落一次 running 快照），`run_id` / `rag_hits` / `tool_call` / `tool_result` / `approval_request` / `approval_resolved` / `error` 全部改走它；断连作废审批也补一条 `approval_resolved(declined)`，卡片不会永远停在待确认
  - 事件游标：`GET /api/ai/runs/{id}` 支持 `?events=<已消费条数>`，只回增量事件并返回 `eventsOffset`（`splitRunEvents`），轮询不再每 300ms 重传历史工具结果
  - 时间预算：上游流超时由整次运行共用一个 10 分钟窗口改为每轮各 10 分钟（审批等待不再挤占后续轮次）；run 总预算 15 → 30 分钟，客户端轮询上限同步 35 分钟
  - 前端：`applyRunSnapshot` 回放审批事件恢复 pending / remembered；`AiMessage.processOpen` 在存在 pending 审批时强制展开过程块；非可恢复失败时未决卡片定格为已拒绝
  - 连接存活：AI 对话 SSE 每 15 秒发一帧 `: ping`（首次建流、响应头已发出后启动，handler 退出前等待心跳 goroutine 结束，写路径加锁串行）；客户端 45 秒收不到任何字节判半开连接已死，取消流并转 `pollRun` 恢复（`frontend/src/lib/sse.ts`）
  - 审批与连接解耦：等待只受 run 上下文约束（原先是请求上下文），客户端断连——包括上面的主动取消——不再中止审批，决定可从轮询恢复的页面提交；删除「断连即跳过写工具」的快捷路径与 `aiRunState.disconnected` 标记
  - 失败原因：run 失败时 `err_msg` 记录具体阶段（上游返回 4xx/5xx、上游请求失败、上游响应超时、对话运行超时、请求组装失败），不再一律落到通用兜底；消息末尾新增一行「⚠ 原因」（`ChatMessage.error`，随会话 extras 落库），SSE 失败与轮询失败共用同一展示
  - 校验：新增 `TestSplitRunEvents`、`TestAIApprovalPendingPersistedWhileWaiting`、`TestRunToolWithApproval_RequestCancelKeepsWaiting`、`TestSSEStreamWriter_Ping`、`TestHandleAIChat_UpstreamErrorReason`；`TestAIWriteToolApprovalFlow` 增加 run 快照含审批事件与事件游标增量断言；`go test -tags sqlite_fts5 ./internal/server/ ./internal/db/` 全绿，`vue-tsc --noEmit` 通过

- **`/jobs` 执行记录行在窄侧栏下「运行中」被压成竖排**：
  - 根因：`AiJobsView.vue` 模板里有 `.aijob-run-live`，但样式里没有这条规则，它作为 flex 子项参与收缩，中文逐字换行；`.aijob-run-head` 也没有换行能力，同一行的时间同时被挤成两行
  - 修复：补 `.aijob-run-live`（`flex-shrink: 0; white-space: nowrap;`，11px 主色加粗）；`.aijob-run-head` 加 `flex-wrap: wrap; row-gap: 6px`；`.aijob-run-time` 由 `flex: 1` 改为 `flex: 0 0 auto; white-space: nowrap; margin-right: auto`
  - 效果：宽屏保持单行（时间靠左、状态与运行入口靠右）；右栏变窄时整行折行，不再出现竖排文字
  - 校验：`npm run build`（`vue-tsc --noEmit` + `vite build`）通过

### Removed

- **清理原型与已完成的设计/建议文档**：原型统一收归 `frontend/prototype/`
  - 移动 7 个原型：`docs/{inbox,run-view,notify-email,admin-sidebar,member-features,jobs-list-redesign,pipeline-studio-redesign}-prototype.html` → `frontend/prototype/`；`docs/` 不再存放原型
  - 删除已被 `pipeline-studio-redesign.html` 取代的 `docs/pipeline-editor-prototype.html`
  - 删除已全部落地的 `docs/pipeline-primitive-components-design.md`（P0–P2 均已实现并并入 `02`/`03`）与 `docs/platform-improvement-suggestions.md`（A/B/C 项均已完成）
  - 同步引用：`docs/02-functional-guide.md`、`docs/03-design.md`、`docs/10-inbox-design.md`、`docs/11-ui-design-system.md`、`docs/README.md`（目录树/清单/`docs v2.85`）以及 `internal/notify/email_template.go`、`frontend/src/lib/pipelineSimulator.ts` 注释路径
  - 命名统一：7 个原型去掉 `-prototype` 后缀（`inbox.html` / `run-view.html` / `notify-email.html` / `admin-sidebar.html` / `member-features.html` / `jobs-list-redesign.html` / `pipeline-studio-redesign.html`），原型间互跳链接一并更新
  - 总览页：`frontend/prototype/index.html` 重写为轻量分组导航页（全局视觉 / 定时任务与编排 / 收件箱与通知 / Todo / 用户管理 / 文档），取代原 955 KB 内联合并页；根 `README.md` 原型说明同步
  - 新增 `frontend/prototype/README.md` **原型规范**：以 `jobs-list-redesign.html` 为样板，约定存放与命名、单文件头部与零依赖、视觉令牌、真实外壳与无障碍交互、响应式断点、元信息标注、总览维护与交付自检清单；`index.html` 增加规范入口，`docs/11-ui-design-system.md` §9 与 `docs/README.md` 同步链接
  - 按规范统一存量原型：`doctype` 小写统一、补齐缺失的 `viewport`、在 `<title>` 后加「目的 / 对照实现」注释块；除两个全屏工作台外统一在右下角加「← 原型总览」入口（工作台原型在顶栏加「原型总览」）；`index.html` 卡片补「现行 / 已落地」状态标注
  - 移动端原型去重：删除已被 v2 取代的旧 Aurora Glass 稿 `mobile-ui.html` / `mobile-ui-light.html`，`mobile-ui-v2.html` 重命名为 `mobile-ui.html`（注释修正为 `frontend/src/views/mobile/`，状态「已落地」）；桌面 `desktop-ui.html` / `desktop-ui-light.html` 仍为现行基线，状态由「历史」更正为「现行」；根 `README.md` 截图说明同步
  - 原型分层口径：`desktop-ui*.html` 定位为全站视觉基线（通用页面，不追写专题改版），12-10 后的改版以 `jobs-list-redesign.html` / `pipeline-studio-redesign.html` / `run-view.html` / `inbox.html` / `admin-sidebar.html` 等独立专题原型为准；已写入 `frontend/prototype/README.md`、两份桌面原型注释与 `index.html`

- **列表页去掉内联运行日志 console**：`/jobs` 列表底部的「运行日志」区块连同它的 LIVE 订阅链一起删除，运行证据只留独立运行页 `/runs/:id`
  - 前端：`AiJobsView.vue` 删 `.aj-console` 模板块与 `listLiveRunId` / `listLiveSteps` / `stopListStream` / `followListRun` / `maybeFollowListRun`，以及 `watch([hoverJobId, selected])` 这个订阅触发点；不再需要的 `streamPipelineRun` / `PipelineStepResult` 导入一并移除
  - 步骤解析收敛：原先 `consoleLines` 与 `timelineItems` 各自解析一遍 `stepsSummary`，现合并为单个 `lastSteps`，timeline 由它派生（右栏「N 步」统计同源）
  - 样式：`desktop.css` 删 `.aj-console` 及其 head / pre / 状态色共 6 条规则
  - 校验：`vue-tsc --noEmit` 无错

- **移除文件树的「显示隐藏文件」开关**：过程数据目录已回退到数据库、`/.agent` 不再使用，开关失去存在意义，整条链路删干净而不留半截
  - 后端：`listTreeItems` 去掉 `showHidden` 参数，恒按 `server.hidden` 规则过滤（`pathfs.go`）；`/api/tree` 不再解析 `showHidden=1`（`server.go`），分享目录视图同步改单参调用（`share.go`）；删除 `tree_hidden_test.go`
  - 前端：`getTree(path)` 去掉可选参数（`api/files.ts`）；`indexStore` 删 `showHidden` / `setShowHidden` 与 `localStorage['wb-show-hidden']`；侧栏删眼睛按钮、`onToggleHidden`、激活态样式 `.d-shell .icon-btn.active`（`ExplorerSidebar.vue`、`desktop.css`）
  - 保留：配置项 `server.hidden` 与过滤逻辑本身不变（点号目录仍默认不出现在树里）
  - 校验：`go build` / `go vet` 通过，`go test -tags sqlite_fts5 ./internal/server/ ./internal/config/` 全绿；`vue-tsc --noEmit` 无错

### Added

- **新增运行视图原型 `docs/run-view-prototype.html`（静态稿，同批已按此实现）**
  - 针对三处问题给排布：**节点详情栏 280px 太窄**（`with` 的 JSON 每行折 3–4 段）、**「输出」是纯文本不渲染 markdown**、**参数 `with` 常驻展开把高度吃光**（输出只剩约 120px）
  - 方案：右栏 380px 且左边缘可拖（320–560，记忆 `wb-run-insp-w`）；`with` 折叠成一行「字段名 · 字段数」，点开才展开；输出走 `renderMarkdown` + `.ai-md`（日志仍等宽）；顶部 kv 改两列网格省 2 行
  - 附标注开关与折叠态演示；`02` §9 运行视图行指到该原型并注明「尚未实现」

- **新增收件箱原型 `docs/inbox-prototype.html`（静态稿，与线上实现同构）**
  - 与「审计日志 / 邮件记录」同一套骨架：工具条（筛选 + 计数）→ 表格（状态 / 标题 / 摘要 / 来源 / 时间）→ 点行右侧抽屉（正文 markdown + 运行证据 + 回复/重跑/归档）
  - 勾选框可叠加间距标注（页签→工具条 14px、工具条→表格 14px、元信息→证据块 14px、证据块→正文 16px），并列出列取值与摘要口径
  - `02` §10.1、`10` §7 指到该原型

### Fixed

- **审计日志展开行与上一行粘连**：展开块的底色原先铺在 `td` 上，`td` 的上边距为 0，灰底直接从上一行的分隔线开始，看着像被裁断
  - 改法：`.data-table tr.data-detail td` 只留内边距（`0 12px 10px`）不再铺底色，底色交给内层 `.audit-detail-box` 并加 `margin-top: 10px` —— 底色若留在 `td` 上，加多少 `padding-top` 都只会把文字下移，块本身仍贴住上一行；同时把底色换成 `rgba(var(--dw-w), .04)`，深浅主题都跟得上
  - 注意：UI 由 `embed.go` 在编译期打包，改完需 `vite build` + 重新 `go build`（或 `make all`）并重启服务才能看到

- **卡片式邮件在手机上留白过大**（`internal/notify/email_template.go`）：卡片是 `width:100%` + `max-width:880px`，不会溢出，但 `body` 的 `48px 16px` 加卡片 `32px 36px` 在 390px 宽的屏上吃掉 104px。head 里补 `@media only screen and (max-width:600px)`：`.card-body` 收到 `20px 8px`、`.card-box` 收到 `22px 18px`；桌面内联值不变，客户端不支持 `<style>` 时退回原值
  - 回归：`TestCardEmailMobilePadding`

- **信件式邮件在手机上被 80% 宽度挤成窄条**（`internal/notify/email_letter.go`）
  - 卡片 table 一直是 `width="80%"` + `max-width:880px`：桌面是刻意收窄的阅读栏，手机上 80% 再减掉 `44px 48px` 的内边距，正文只剩 200px 左右
  - 改法：head 里补一段媒体查询，`max-width:600px` 下 `.letter-card` 改 `width:100%`、内边距收到 `26px 18px`，并把外层 `.letter-wrap` 的 12px、`body` 的边距、页脚上间距一起收窄；桌面仍走属性上的 80%，观感不变
  - 降级：客户端不执行 `<style>` 时退回 80%，与改动前一致，不会更差
  - 回归：新增 `TestLetterEmailMobileWidth`（断言 80% 仍在 + 媒体查询与 `.letter-card` 类名存在）；`go build ./...`、`go test -tags sqlite_fts5 ./internal/notify/` 通过

- **进收件箱会自动弹开第一条消息**
  - 原因：`useInboxList.load()` 保留了旧「列表 + 右侧常驻详情栏」时期的兜底——`reset` 时若当前选中不在新列表里就把 `selectedId` 指向第一条；抽屉条件是 `v-if="selected"`，于是首条被自动打开。切筛选、归档当前消息也走同一路径，会连带「自动开下一条」
  - 改法：兜底改为**清空**选中（`selectedId = 0`），归档后同样置 0；只有深链 `?m=<id>` 经 `selectById` 才打开抽屉
  - 校验：`vue-tsc --noEmit` / `vite build` 通过

- **邮件/审计表格的短标签被挤成两行**：表头「抄送」竖排、`来源` 的「任务到期」变「任务到 / 期」、状态「已发送」变「已发 / 送」
  - 原因：表格 `table-layout: auto` 下窄列被 主题 / 关联 的长文本挤压，而 `.audit-cat` / `.audit-status` 只是 `inline-block`，中文可在标签内部任意换行
  - 改法：`.audit-table th`、`.audit-cat`、`.audit-status` 加 `white-space: nowrap`（收件箱面板的 `.inb-status` / `.inb-cat` 同源问题一并加）；时间列 `td.mono` 也锁定单行，`2026-12-11 09:00:27` 不再拆成两行；溢出仍由 主题 / 关联 / 收件人 三列自己的 `ellipsis` 承担
  - 校验：`vite build` 通过

- **清理同源的「写死颜色 / 作用域外」主题缺陷**（`Markdown 预览深底深字` 的同类问题全量排查后一次修完）
  - 浅底浅字：`TaskConflictCard` 的差异行 `background:#fff8e6` 改为半透明琥珀 `rgba(255,176,32,.12)`，深色下不再出现浅底 + 浅字
  - 深色深字：JSON/XML 语法色（`#0a3069` / `#0550ae` / `#d63384` / `#2c5fa3` / `#c0392b` / `#27ae60` / `#666` / `#999`）改用 `--dw-hl-key|fn|str|num`、`--dw-mute`、`--text-dim`；`FilePickerModal` 上传按钮 `#3f6486` → `--dw-accent-text`；`PipelineGraph` 报错条 `#c62828` → `--dw-err`
  - 只适合一种主题的粉彩标签：`AuditPane` 的分类/运行状态（`#c9bcff` / `#8ff0ff` / `#a5ffd8` / `#ffd0a8` / `#fbbf24`）、`QuickSearchModal` 的结果类型（`#7ee2ff` / `#c9bcff` / `#ffb4d4`）全部换成 `--dw-accent-text` / `--dw-code` / `--dw-ok` / `--dw-warn` / `--dw-err`（浅色下原本在白底上几乎看不见）
  - 浅色 chip 混进深色界面：`TaskPickerModal`、`EditorArea` 关联任务的进度/完成状态改用 `--dw-warn` / `--dw-ok` + 半透明底
  - 零散：`.error`/`.viewer-error`/`.ctx-item.danger` 的 `#d00` → `--dw-err`（3 个编辑器 viewer + 分享密码弹窗 + 右键菜单）、`AiRailPanel` 的 `#c04040`、`AdminSidebar` 的 `#b35900`、`ShareModal` 内联 `#999`
  - 作用域补齐：`desktop.css` 的 `.form-input`（base/focus/readonly/textarea/mono）与 `.pill`（base/dot/cool/hot/ok）选择器组补上 `.drawer`——抽屉同样 Teleport 到 body，此前只有 `.d-shell` 与 `.modal-mask` 两个作用域有外观
  - 校验：`vite build` 通过

- **任务弹窗的 Markdown 预览在深色下不可读（深底深字）**
  - 根因两层叠加：① `style.css` 的 `.markdown-body` 写死 GitHub 浅色 `#24292f`（引用 `#666`、链接 `#007acc`、单元格线 `#ebebeb` 同样写死）；② 深色适配只写在 `.d-shell .markdown-body:not(.markdown-body-compact)`，而 `ModalShell` 用 `Teleport to body`（弹窗不在 `.d-shell` 内）且编辑器的分栏预览传 `compact`，两个条件同时不命中。弹窗自身靠 `:root` 上的 `--dw-*` 拿到深色底，正文却仍是浅色主题的深字
  - 修复：正文 / 引用 / 链接 / 表格分隔线改用令牌（`--text` / `--text-dim` / `--accent` / `--border`）。`main.ts` 里 `desktop.css` 最后加载，其 `:root` 已把 `--text` 映射到 `--dw-text`，Teleport 出去的弹窗同样吃到深色值，不再依赖 `.d-shell` 祖先
  - 影响面：文件预览被 `.d-shell` 的文档配色覆盖，观感不变；移动端 `:is(.m-app, .aurora-theme)` 覆盖仍在（同步更新注释）
  - 校验：`vite build` 通过

- **收件箱页签栏与内容之间 0 间距**
  - 面板容器上内边距是 0，列表首行与详情标题直接贴着页签下边框；重写为表格布局后统一由 `.inbox-pane` 的 `padding: var(--dw-page-y) var(--dw-page-x)` 提供（与审计 / 邮件页签一致）

- **任务详情支持复制引用：头部 `ID: <id>` 胶囊 + 「复制标题和链接 / 复制 ID」菜单**
  - 任务在系统里没有外部工单号，靠 `/todo?task=<id>` 定位；此前要引用一条任务只能手抄 id
  - 编辑弹窗头部新增 `ID: <任务 id>` 胶囊（26px 高，与状态徽章 / 关闭按钮对齐），点开是两项复制菜单：`标题 <站点>/todo?task=<id>`、纯 `id`；复制后 toast 提示，点菜单外自动收起
  - 只对已存在的任务显示（新建态没有 id）；链接用 `window.location.origin` 拼接，与站内 `?task=` 深链同源
  - 涉及：`views/TodoView.vue`（`copyMenuOpen` / `taskPermalink` / `copyTaskTitleLink` / `copyTaskId`）、`styles/todo.css`（`.tdlg-id*` / `.tdlg-copy-menu`）
  - 校验：`vue-tsc --noEmit`、`npm run build` 通过

### Changed

- **运行视图节点详情：右栏可拖宽、参数折叠、输出渲染 markdown**
  - 右栏默认宽改为 **左右 6:4**（`minmax(0,6fr) minmax(0,4fr)`），拖过左边缘后转成像素并记住（`wb-run-insp-w2`，下限 320px、上限「60% 宽且给画布留 420px」，换 key 避免旧版 380px 覆盖新比例）；窄屏（≤1100px）纵向堆叠时隐藏拖拽条
  - 「参数 with」折叠成一行摘要（`prompt · 1 个字段` / `32 字` / `3 项`），点开才展开，切换节点自动收起；长 prompt 不再吃掉半屏
  - 字段从 5 行 flex 改为两列网格（能力｜状态 / 条件｜重试 / 依赖跨列），省下 2 行高度
  - 「输出」按 `outputMode` 分流：字符串结果走 `renderMarkdown` + `.ai-md`（标题/列表/代码块/链接），错误、pending/running、非字符串（JSON、数组）仍用等宽 `pre`；错误态加浅红底
  - 输出与日志改为 `flex: 1` 占满剩余高度、各自滚动（此前是固定 160/240px 的 `max-height`）；两个页签共用同一种带边框的输出框（`1px` 边 + 圆角 10 + 10/12 内边距，错误态浅红框），不再是一片裸文本
  - 运行页 `.run-scroll` 补 12px 上内边距：此前只有页头自带的下边距，卡片直接贴上分隔线
  - 涉及：`components/pipeline/PipelineRunView.vue`

- **收件箱列表改为表格 + 详情抽屉，与审计 / 邮件记录同构**
  - 此前是「左列表 + 右详情」双栏：列表行把状态、来源挤成第三行 tag，标题到摘要 3px、摘要到 tag 5px，页签栏下方还是 0 间距；右栏正文又窄又空
  - 现在三页签共用一套骨架：`工具条（筛选 + 计数）` → `.inb-card` 表格（状态 / 标题 / 摘要 / 来源 / 时间，`table-layout: fixed`，摘要单行省略）→ 点行滑出 `DrawerShell`（宽度可拖、记忆 `wb-inbox-drawer-w`）
  - 未读不再占一列：标题加粗 + 5px 圆点；状态列用与审计同款的 `.inb-status`（成功绿 / 失败红）
  - 详情抽屉里保留正文 markdown 渲染、运行证据片段与四个动作（回复 / 重跑 / 查看运行 / 归档）；关闭抽屉只清 `?m=`，消息仍在列表里
  - 侧栏从「筛选器」改为「计数 + 说明」，筛选收进工具条，与审计 / 邮件页签的侧栏职责一致
  - 涉及：`components/inbox/InboxPane.vue`（重写）、`components/sidebar/InboxSidebar.vue`、`docs/inbox-prototype.html`
  - 默认宽度改为**视口 30%**（`widthRatio`，随窗口缩放；拖过左边缘后转为固定像素并记住，下限 320px），邮件与收件箱两处不再写死 560
  - 暗色模式修正：抽屉底色改用不透明的 `--dw-screen`（`--dw-card` 在暗色下是 `rgba(255,255,255,.05)`，整高抽屉当底会透出下面的表格）

- **收件箱与审计合并为「消息与记录」一页三页签**
  - `/inbox` 成为页签容器：收件箱 / 审计日志 / 邮件记录；三者骨架相同（筛选 + 列表 + 详情），此前是两套页面（`/inbox` 与 `/audit`）各维护一份左栏与列表
  - `views/AuditView.vue` 降级为页签内容 `components/audit/AuditPane.vue`：去掉自带的 `PageTopbar` 与内部页签栏，只留内容区；通过 `defineExpose({ busy, reloadCurrent, exportCsv })` 让外层顶栏统一驱动「刷新 / 导出 CSV」，并按 `pane` 懒加载（从邮件页签进来不先拉一遍审计）
  - `views/InboxView.vue` 重写为容器：标题 / 副标题（收件箱页签显示未读与归档数，其余显示只读口径）、页签栏、按页签渲染 `InboxPane` 或 `AuditPane`；`?tab=logs|mail` 可深链，`/audit` 保留为重定向到 `/inbox?tab=logs`
  - 侧栏 `InboxSidebar` 按页签切换：收件箱页签给三档筛选 + 计数，审计 / 邮件页签复用 `AuditSidebar` 的说明
  - 活动栏去掉「审计」入口，只留「收件箱」（带未读角标）；`/audit` 仍算该入口的高亮，窄屏 `audit-only` 样式随之删除
  - 文档：`01` SPA 路由说明、`02` §2.1/§10.2/§10.2.1/§12/§13、`03` §5.10、`05` §8/§9、`10` §6.1/§7

### Fixed

- **收件箱详情布局：正文短时动作按钮沉到页面最底部，中间留半屏空白**
  - 右栏改为「头部固定 + 内容与动作同一滚动区」：证据片段、正文、动作按钮按顺序排列，正文结束处就是按钮，不再被 `flex:1` 推到栏底；详情栏宽度固定 520px（原来 `width:46%` 会被 flex 压缩，列表被撑得过宽）
  - 列表选中态加强（浅紫底 + 左边框色条），失败计数为 0 时不再标红
  - 移动端同步：抽屉里的正文与动作顺序一致
  - 边距与消息样式二轮调整：详情栏左内边距 16 → 22px，标题 14 → 15px、行高 1.55，元信息行间距 6 → 8px；状态徽标补描边；正文 12.5px / 行高 1.85，markdown 列表缩进、段落间距、长链接 `word-break: break-all` 不再撑破行；证据片段改三列栅格（步骤 / 状态 / 错误原因）、行间虚线分隔、步骤名用等宽字体
  - 活动栏「收件箱」入口从首页下方挪到「定时」之后（原「审计」位置），保持原有活动栏顺序不变

- **运行页：右栏空态浪费 1/4 屏、日志区死高度 226px**
  - 未选中节点时右栏不再只剩一行提示：先显示本次运行摘要（状态 / 已完成步数 / 失败数 / 总耗时），图例退到最下面；同时进入页面默认选中失败步，没有失败则选最后一个已执行步骤
  - 日志区高度可拖拽：三行栅格 `flow / split / log`，拖拽条改 `--log-h`（120px ~ 容器高-220px），高度写入 `localStorage`（键 `wb-run-log-h`）；窄屏纵向堆叠时隐藏拖拽条
  - 流程图自适应放大：节点是固定 208×76 的绝对定位块，画布不会自己长大，1–2 步的小流程在大屏上只占中间一小块。现在用 `ResizeObserver` 量可用空间，等比放大（`min(可用宽/画布宽, 可用高/画布高)`，0.05 步进、上限 1.5×），放不下仍走滚动、绝不缩小；缩放走 `transform: scale()`，连线与节点同一坐标系不错位，外层 `.pg-stage` 占缩放后尺寸保证居中与滚动范围
  - 涉及：`components/pipeline/PipelineRunView.vue`、`components/pipeline/PipelineGraph.vue`

- **看板列卡片被压扁、底部「＋ 添加任务」挤成一条**
  - 根因：`.col-body` 是「固定高度 + 纵向 flex + overflow-y:auto」，子项默认 `flex-shrink:1`，溢出前会先被压扁——卡片被裁掉半截、尾卡只剩几像素高
  - 修法：`.col-body > * { flex: 0 0 auto }`，溢出交给滚动；同时把列尾虚线卡（新建 / 查看全部）从滚动列表里挪到 `.col-foot` 固定在列底，卡片再多也不用滚到底才能新建
  - 同源问题一并修：收件箱列表 `.inbox-list`、运行页窄屏步骤列表 `.pg-list` 同样禁止子项收缩
  - 涉及：`views/TodoView.vue`、`styles/desktop.css`、`components/inbox/InboxPane.vue`、`components/pipeline/PipelineGraph.vue`

- **邮件详情抽屉：正文不渲染 markdown、宽度写死 420px、外壳不可复用**
  - 抽出全局 `components/ui/DrawerShell.vue`：贴右滑出 + 遮罩 + `escStack` 层叠（与 `ModalShell` 同一套 ESC 语义）+ 左边缘拖拽改宽（`storage-key` 开启并记忆，默认 560px、下限 360px、上限 960px 且不超过视口宽 -80px）；窄屏铺满、隐藏拖拽条。外壳只管布局，内容与排版留给使用方
  - 邮件详情改用它：宽度可调并记住（`wb-mail-drawer-w`），ESC / 点遮罩关闭；正文从 `<pre>{{body}}</pre>` 改为 `renderMarkdown` + `.ai-md` 渲染，`## 标题`、管道表格、代码块终于正常显示，长内容横向滚动由 `.ai-md table` 自带
  - 删除 `AuditPane` 里自带的 `.mail-mask` / `.mail-drawer*` / `.mail-close` 与 640px 媒体查询，避免两套抽屉样式并存
  - 文档：`02` §10.2.1、`03` §12.4（侧边详情优先 `DrawerShell`）
  - 校验：`vue-tsc --noEmit`、`npm run build` 通过

- **收件箱详情正文被排成三列：类名 `.d-body` 撞上桌面外壳的布局类**
  - 现象：`执行步骤` / 列表 / `详细结果` 横着排成三列，标题被挤成两字一行
  - 根因：详情正文用了 `.d-body`，而 `desktop.css` 里 `.d-shell .d-body { display:flex }` 是外壳「rail + sidebar + main」的布局类；两条规则同时命中，正文的三个子元素（h2 / ul / p）变成了 flex 行项目
  - 修法：收件箱详情的所有内部类改用 `inb-` 前缀（`.inb-body` / `.inb-head` / `.inb-scroll` / `.inb-evi*` / `.inb-steps` / `.inb-tag`），与仓库「组件类必须带前缀」的约定一致；`.tag` 这类通用名一并换掉
  - 校验：`vue-tsc --noEmit`、`npm run build` 通过；构建产物里正文规则为 `.inb-body[data-v-*]`，不再带 `display:flex`

- **收件箱详情不渲染 markdown，正文原样显示 `## 执行步骤`**
  - 站内信正文与邮件同源、本身就是 markdown（列表、标题、代码块、`详细结果：` 链接），但收件箱右栏与移动端抽屉一直按纯文本 `pre-wrap` 渲染，读起来是带符号的原始文本
  - 详情改为走全局渲染层 `renderMarkdown`（`lib/markdownRenderer.ts`：marked + hljs 高亮 + 脚本/内联事件兜底）并挂 `ai-md` 全局样式类，与 AI 对话、移动端任务详情共用同一套 markdown 排版
  - 列表摘要仍是纯文本（`summaryText` 去符号截断），卡片不渲染 HTML；正文为空时显示占位文案而不是空白
  - 涉及：`views/InboxView.vue`、`views/mobile/MInbox.vue`；`vue-tsc --noEmit` 与 `npm run build` 通过

- **邮件「AI 建议」泄漏用户其他任务**：建议的工具白名单里放了 `list_tasks` / `recall`，模型据此查了全部任务并写进建议（实测出现「两条 12-09 到期的 SDK 任务已逾期」「11-21 扎堆 4 条高优任务」「12-15 催化仓位准备」），而邮件会抄送给他人——收件人看到了与自己无关的个人任务清单
  - 白名单只保留外部检索：`mailAdviceToolNames` 只返回 `web_search` 别名展开结果，并兜底过滤成 `mcp_*` 前缀（内置工具即使被误加也进不去）
  - 身份剥离：`notify.AdviceRequest` 去掉 `OrgID`/`UserID`，`generateMailAdvice` 的 `RunContext` 置为 `(0,0)`——工具即使被误加也读不到用户数据
  - 提示词加硬约束：新增「信息边界（硬性）」一条，禁止查询/引用站内任务、定时任务、文件、记忆、对话历史，并写明「邮件会抄送他人，出现无关个人信息即视为泄漏」；同时禁止评价邮件本身（此前建议里出现过「多项标『未取得』」「情景 C 文字被截断」这类对邮件的吐槽）
  - 文档：`02` §9 AI 建议段、`03` 投递链路、`05` 新增「建议会不会带出我的其他任务」排查行
  - 校验：`TestMailAdviceToolNames`（站内工具不得出现 / 无检索工具时为空 / 关联网后为空）、`TestMailAdviceSystemProtocol`（信息边界、泄漏、不评价邮件）；`go test -tags sqlite_fts5 ./internal/server/ ./internal/notify/` 全绿

- **`send_email` 的 `cc` 被静默丢弃，只发本人**：任务定义里写了 `cc: "a@x,b@x"`，实际只收到本人一封，`mail_logs` 里 `cc_addrs=[]` 且不报错。工具 schema 只有 `subject` / `body` / `to`，`execSendEmail` 也只读 `to`——`cc` 既没进预授权校验，也没进事件载荷，属"看起来配了、实际没发"
  - schema 加 `cc`（地址数组；同时接受逗号/分号/中文逗号/换行分隔的字符串，库里已有定义不必改写）
  - `sendEmail` 加 `cc []string` 并返回实际生效的抄送：去空、去重（大小写不敏感）、剔除本人与主收件人，再逐个过 `email:<地址>` 预授权，**任一未授权整封拒绝**（不做部分发出），上限 10
  - `notify.email` 审计 detail 与 `mail_logs.cc_addrs` 记录实际抄送；工具结果回显 `cc` 便于核对
  - 文档：`02` §8.3 工具表、§10.3 参数（并写明"多收件人用一封邮件的 To+Cc，不要为每个抄送人建一步"），`08` 预授权说明
  - 校验：`TestSendEmailCC`（字符串入参归一/去重/剔本人 + 事件 CC）、`TestSendEmailCCArray`、`TestSendEmailCCUnauthorizedRejectsWholeMail`（整封拒绝且不发布事件）、`TestSendEmailCCLimit`、`TestEmailCCArgs`；`go test -tags sqlite_fts5 ./internal/server/` 全绿

- **任务到期提醒邮件没有任务详情**：邮件正文区恒为空，只有标题、状态行和「查看任务」按钮。`dueMailContent` 取 `ev.Task.Content` 渲染正文，而数据源 `ScanDueTasks` 的 SELECT 漏了 `t.content` 列（`tasks.go`），`TaskItem.Content` 恒为零值 → `mdToHTML("")` 输出空串，模板的正文 `<td>` 无条件渲染成一片空白
  - 现象只出现在「到期兜底」这一路：精确时刻提醒（`ScanTimeReminders` / `ScanSpanRepeatReminders` / `ScanCustomReminders`）的 SQL 都带 `content`，所以配了 `scheduled_time`/`due_time`/自定义提醒的任务收到的邮件是有详情的，日期级到期邮件没有——同一任务按不同通道触发，表现不一致
  - 修复：`ScanDueTasks` 补 `t.content` 并同步 Scan 参数顺序（与 `GetTasks`/`GetTaskByID` 一致）
  - 校验：`go build ./...`、`go test -tags sqlite_fts5 ./internal/db/ ./internal/schedule/ ./internal/notify/` 全绿

- **`list_tasks` 看不到任务抄送，模型只能瞎猜 cc**：`tasks.cc` 早就存在（迁移 `000024`，`TaskItem.CC` 已由 `GetTasks` 读出），但工具结果只拼了 id/title/status/priority/due/progress，`cc` 被漏掉。于是对话里出现「我的 API 查不到 cc 字段，如果你在界面上看到了，我可以直接 `update_task` 清空」这种凭描述盲改的回答——清空/改人全靠用户口述，改错也没有依据
  - `execListTasks` 每条带 `cc`（`users.id` 数组，仅在非空时出现，避免空数组白占工具结果长度）；工具描述同步说明 cc 语义与「人名先用 `list_contacts` 映射」
  - 校验：`TestExecListTasksExposesCC`（有抄送 → 返回 `[bobID]`；无抄送 → 不出现该字段）；`go test -tags sqlite_fts5 ./...` 全绿

- **原型画廊页 `prototype/index.html` 控制台报错**（在文件查看器里以 iframe `srcdoc` 打开时暴露）
  - `Uncaught SyntaxError: redeclaration of const solo`：同一个 `?solo=` 片段被内联了两次，两份 `<script>` 顶层 `const solo` 共用一个全局作用域 → 整块脚本被丢弃；删掉后一份
  - `can't access property "innerHTML", root is null`：日历脚本查 `getElementById('weeks')`，而标记里是 `p6-weeks`（内联时统一加了 `p6-` 前缀）；`#daypop` 的点击外部收起与 CSS 选择器同步改成 `p6-daypop`
  - `can't access property "appendChild", dayGrid is null`：重复区脚本查 12 个无前缀 id（`repeatSel`/`dayGrid`/`endMode`…），标记里全是 `p9-*`；12 处补齐前缀
  - 图标 404（`/src/assets/icons/jetbrains/*.svg`）：`srcdoc` 文档的相对路径按父页面 URL 解析，`../src/assets/...` 变成站点根的 `/src/assets/...`，服务端不提供该路径。把 `desktop-ui.html` / `desktop-ui-light.html` / `index.html` 里 64 处引用（14 个图标）全部内联成 `data:image/svg+xml;base64,`，原型自此不依赖任何外部资源，双击打开与查看器预览表现一致；逐个 base64 解码比对源 SVG 哈希全部一致

- **弹窗表单控件裸奔（浏览器原生输入框）**：输入框外观由 `.d-shell .form-input` 提供，而 `ModalShell` Teleport 到 body 后脱离了 `.d-shell` 作用域，管理端新建/编辑/重置密码弹窗的输入框、下拉全是原生样式。把 `.form-input` 基础外观/焦点/只读/mono 规则扩展到 `.modal-mask .form-input`；管理端三个弹窗的英文标签（Org/Name/Password…）同步改中文对齐原型

- **日视图矮事件块标题消失、时间行被裁半截**：`.td-dev` 固定高度 flex 列装不下内容时（如 13:00–15:00 的 68px 块放标题+时间+chips+两行备注），标题 `<b>` 与时间行因自身 `overflow:hidden` 使 flex 的 `min-height:auto` 下限归零，被 `flex-shrink` 压成 0 高（实测 height=0），标题凭空消失、时间只剩半行字形，chips/备注沉底。给两行补 `flex: none`（与 `.td-dev-rep` 既有处理一致），收缩只落在允许裁切的尾部备注行；用真实数据静态复现页验证（修复前可复现、修复后标题时间恒可见）

- **大写用户名登录返回 403「Password not set」**：`FindUserByIdentity` 的用户名回退 `u.name = ?` 是大小写敏感的，而邮箱（`lower(email)`）与手机号（`NormalizeMobile`）都已归一化，`ALICE` 这类大写写法查不到用户，误走「用户不存在」分支。改为 `LOWER(u.name) = LOWER(?)`；`users_identity_test.go` 补 `"ALICE"` 用例（大小写/空格/区号等 7 种写法全部命中同一用户），handler 层 `TestHandler_LoginByIdentity` 覆盖四种登录写法

- **`query_activity` 没进工具表，保存观察型任务报 `unknown tool "query_activity"`**：实现时只在 `aiactivity.go` 定义了 `activityTool()`，`aiTools` 里那次插入因锚点后多了空行而**静默失败**（`strings.replace` 未命中却未校验），导致工具从未注册；`aiToolByName` 查不到，`checkToolAllowWrite` 直接判未知工具。补注册 + 加回归测试 `TestQueryActivityRegistered`（断言工具在表里、且观察型 Definition 能过保存校验），避免同类静默失败再次发生
  - 教训：脚本化改代码后必须断言替换命中，不能只看构建通过——`query_activity` 的单测都是直接调 `execQueryActivity`，绕过了注册表，所以全绿也没发现

### Fixed

- **`run.json` 的步骤是转义字符串而不是结构化字段**：`jobRunFileRun.Steps` 原为 `string`，回填时直接塞了库里的 `steps_summary`（本身就是 JSON 文本），于是整段明细被二次转义成一个超长字符串，`output` 反而只剩「## 执行步骤」的骨架
  - 改为 `steps []slimStep`：每步只留 `id`/`uses`/`status`/`durationMs`/`attempt(s)`，`output`/`reasoning`/`log` 不重复进 `run.json`（明细在同目录 `steps.json`）
  - 执行结束时由 `writeRunArtifact` 用 `slimSteps(res.Steps)` 填充；`stepsSummary` 字段彻底移除
  - 存量 65 个 `run.json` 用 `scripts/normalize-run-json.py` 规范化：解析旧字符串 → 明细写 `steps.json` → `run.json` 换成骨架数组 → 旧 `output` 若是骨架则提升为该步真实正文（57 个转换、8 个本就无该字段、0 失败）
  - 校验：`TestRenderJobRunJSONStructure`（steps 是数组、无 `stepsSummary`、明细不重复）、`TestParseJobRunJSONToleratesLegacy`（旧文件仍可读）

### Changed

- **站内信改为 iOS 式通知堆叠（全局层）**（`components/shell/NotificationCenter.vue`，替换首页下拉列表）
  - 全局常驻：挂到 App 根，任何页面（/file /todo /admin）右上角都会弹出；30s 轮询 + 标签页可见时立即补拉，新消息滑入置顶（仅 id 超过已见最大值时播放入场动画）
  - 折叠态：只全显最新一条 + 两层旧卡堆叠边缘 + 「还有 N 条通知」pill；展开态逐条处理（打开=跳转 link 并已读、回复=预填引用进对话、×=仅清除）+「全部已读 / 收起」
  - 深浅色适配：卡片/边缘/文字/chip 全部走主题令牌（浅色白玻璃、深色暗玻璃），修掉浅色主题下深色卡片、边缘半透明透出页面文字、计数 pill 压住边缘的问题；点空白或 Esc 收起
  - 首页顶栏只保留铃铛未读 badge（与全局层共用单例状态 `useInboxCenter`，轮询只起一份）；移动端（≤900px）不显示该层
  - 层级 `--z-notify: 950`：低于业务弹窗（1000）、高于侧栏；原型同步在 `frontend/prototype/inbox-ios-notifications.html`

- **邮箱成为用户唯一键且必填**
  - 迁移 `000023_users_email_key`：现有邮箱统一小写去空格；空邮箱回填 `<name>@workbench.local`（本地 `admin` 已回填，可在设置里改）；建唯一索引 `idx_users_email`
  - `db.CheckEmail`：必填 + 格式校验（单个 `@`、域名含点、无空白），`NormalizeEmail` 统一小写；`ErrEmailRequired/ErrEmailInvalid/ErrEmailTaken`
  - `CreateUser` / `UpdateUserEmailByID` 强制校验并查重（`EmailTaken` 支持排除自己）；清空邮箱现在会被拒绝
  - 登录改为**只认邮箱**（`POST /api/login {email, password}`，大小写不敏感，不再需要 `orgId`）；`/api/set-password` 同样以邮箱定位账号，首次初始化新增 `email` 与可选 `name`（缺省取邮箱前缀）
  - `UpsertUser` 保留给种子/测试，内部派生 `<name>@seed.local`；生产初始化走新增的 `UpsertUserWithEmail`
  - 管理端：创建用户必填邮箱；改邮箱不能清空；冲突分别返回 `email already used`
  - 前端：登录表单改「邮箱」+ `type=email`；`authApi.login(email, password)`
  - 校验：`TestHandler_Login` / `TestHandler_LoginWithoutOrg` / `TestHandler_SetPassword_*` / `TestHandler_AdminCreateUser` / `TestHandler_AdminUpdateUser` 同步；删除已不可能出现的「无邮箱跳过邮件」用例

### Added

- **邮箱联系人：抄送可直接录入平台外的邮箱**（落库为禁用账户，仅抄送；启用需管理员操作）
  - `POST /api/users/contacts`：邮箱不存在则建禁用用户（users 行 + `user_orgs.status='disabled'`，密码为空无法登录，默认登录名取邮箱前缀）；`nickname` 可选，缺省取 @ 前内容占位（迁移 `000026_contact_nickname_prefix` 把历史「昵称=完整邮箱」的存量用户/邮箱联系人统一归一）；已存在则幂等复用（带昵称重复录入会更新显示名，已激活成员的真实昵称不会被覆盖）
  - `/api/users/directory` 与用户选择器返回 `disabled` 标记：下次填写可直接快选（显示「未激活 · 仅抄送」）
  - 抄送校验与解析放行禁用账户（同组织校验不限状态）；job 抄送站内信副本跳过禁用账户（只发邮件）
  - 管理端：用户列表包含未激活账户并带 `disabled` 标记；选中后「启用」弹窗（必填密码、可改名）→ `POST /api/admin/users/{id}/activate` 补密码 + 关系翻 active，启用后即可登录
  - 前端：job / task 两处抄送改为 Outlook 式内联 token 选人（`components/ui/CcTokenInput.vue`）：已选显示为 token，输入姓名/昵称/邮箱即时过滤下拉（成员在前、未激活单列），↑↓/回车选中、Backspace 删末个、点外收起；目录里没有的邮箱可直接添加（支持 `邮箱(昵称)` 写法，回车即选中），不再平铺全组织成员
  - 校验：`TestEmailContact` / `TestEmailContactFlow` / `TestTaskCCAllowsDisabledContact` / `TestTaskCCEmails`（禁用联系人可解析邮箱）

- **用户显示昵称（nickname）**：昵称只影响展示，登录名 `name` 不变（仍是唯一键与目录层路径来源），展示统一「昵称 || 登录名」
  - 迁移 `000025_users_nickname`；`db.SetUserNickname`；`Member/UserInfo/UserProfile/UserOption` 全带上 nickname
  - 用户自助：首页头像 → 个人资料弹窗（昵称 + 通知邮箱），新增 `POST /api/profile/nickname`（≤24 字，空 = 清除回退登录名）
  - 管理端：新建/编辑用户加「昵称」字段，列表与成员看板展示昵称
  - 展示侧：登录响应、`/api/me`、`/api/userinfo`、管理端列表/侧栏、抄送选人、首页问候与头像首字母一律昵称优先
  - 原型：`desktop-ui.html` 第 17 屏与浅色版 New User 弹窗补「昵称（可选）」字段
  - 校验：`TestNicknameSelfService` / `TestNicknameAdmin`

- **任务提醒支持邮件抄送**（与 job 抄送同一套口径，`tasks.cc` 存同组织用户 id）
  - 迁移 `000024_task_cc`：`tasks.cc TEXT NOT NULL DEFAULT '[]'`；`db.TaskItem` 增 `CC []int64`，读写/重复实例/提醒扫描/到期扫描全链路带上
  - 保存时校验：去重、排除本人、最多 10 人、必须同组织（`validateTaskCC`，POST/PATCH 共用）；快捷 PATCH 缺 `cc` 字段时回填服务端现值，不会误清空
  - 投递：`task.due` / `task.reminder` 事件携带任务 cc，`EmailNotifier.taskCCEmails` 解析同组织+有邮箱的地址（本人/重复/跨组织跳过），作为 `Cc:` 头随到期与提醒邮件发出
  - 站内信：任务提醒本身没有站内信渠道（owner 也不收），抄送只作用于邮件
  - 前端：任务编辑弹窗新增「邮件抄送」选人（复用 `/api/users/directory`，无邮箱成员置灰不可选）
  - 校验：`TestTaskCCRoundTrip` / `TestHandler_TaskCC` / `TestValidateTaskCCMax` / `TestTaskCCEmails`

- **任务邮件抄送：直接在 users 表里选人**
  - `jobs.notify_json` 增加 `cc: [userID…]`（与 `email` 同结构），不新增关系表——抄送对象就是同组织的真实用户
  - 保存时校验：去重、排除本人、最多 10 人、必须同组织（`validateJobCC` + `db.CountOrgUsers`）
  - 投递时 `jobCCUsers` 解析：同组织 + 有邮箱才发；没邮箱的进审计 `cc.skipped`，不阻塞主收件人
  - 邮件：`schedule.UserNotifyEvent.CC` → `EmailNotifier.send(..., cc)`，逐个 `RCPT TO` + `Cc:` 头（仅定时任务结果邮件带，任务到期/提醒邮件仍只发本人）
  - 站内信：抄送对象各收一条 `抄送 · <任务名>` 的副本（`source=job_run`，可追溯）
  - 界面：`/jobs` 表单新增「邮件抄送」选择器（同组织用户，无邮箱的置灰），`PUT` 时随 `notify` 一起提交；用户目录接口 `GET /api/users/directory` 只回 id / 名字 / 是否有邮箱
  - 校验：`TestValidateJobCC`（同组织/本人/跨组织/超量）、`TestJobCCResolution`（有邮箱解析、无邮箱跳过）、`TestBuildMailCC`（Cc 头有无）、`TestCCInboxSubject`

- **任务定义的「能力别名」：`files` / `web_search` / `sandbox`**
  - 起因：MCP 工具名随部署变化（`mcp_exa-websearch_web_search_exa`、`mcp_tavily_*`），沙箱开关与否也影响 `run_code` 是否存在；模板里写死具体名字换机器就失效
  - `Server.expandToolAliases`：`files` → `read_file`/`write_file`/`search_files`/`list_dir`；`sandbox` → `run_code`（沙箱未启用则展开为空）；`web_search` → 所有 `mcp_*` 且名字含 `search` 的工具；其余名字原样保留（未知名仍由校验报 `unknown tool`）
  - 展开点：`validateAIJobDefinition`（工具白名单与 allowWrite）、`runLLMStep`（注入给模型的工具表）、`defHasWrite`（写副作用判定，别名含写工具时任务不自动重试）、`checkToolAllowWrite`（allowWrite 里的别名同样展开）
  - 观察型模板改用别名：`tools: [recall, query_activity, remember, files, web_search, sandbox]`、`allowWrite: [files, web_search, sandbox]`、`maxRounds: 8`；prompt 说明「需要外部信息用 web_search 核实、需要计算用 sandbox、结论要留档用 write_file」
  - 校验：`TestExpandToolAliases`（四类展开、不误带非检索 MCP、沙箱开关影响、去重与未知名保留）、`TestDefinitionWithToolAliases`（别名过校验、`files` 能授权 `write_file`、无 allowWrite 时拒绝）、`TestDefHasWriteWithAliases`（`files` 视为写）

### Changed

- **回退「过程数据文件化」：正文回到数据库，`/.agent` 目录不再使用**
  - 对话：重建 `ai_session_messages`（迁移 `000023`），从 `/.agent/sessions/*.json` 导回 **158 条消息**；`/api/ai/sessions` 回到「库里读正文、库里写正文」，文件写入与删除逻辑全部移除
  - 任务执行：`job_runs.output` 恢复写入与读取（4KB 截断），从 64 个 `run.json` 导回正文；不再写 `run.json` / `steps.json` / `job.json`
  - 编排明细：`pipeline_runs.steps` 恢复完整步骤（从 `steps.json` 导回 1 条，其余 37 条本就是全量），删除 `payload_path` 与读取合并逻辑
  - 记忆：回到 `job_state`（`update_state` 工具 + 执行前注入），观察型模板改回 `query_activity` + `update_state`，去掉 `read_file` / `write_file` 与 `context.memory`
  - 站内信落点回到 `/jobs?id=N`，回复不再带记忆文件；RAG 恢复「隐藏目录一律跳过」，去掉 `.agent` 例外与 `/runs/` 载荷判断
  - 删除的模块：`agentdir.go`、`aisession_files.go`、`aisession_store.go`、`aijob_artifacts.go`、`jobrun_file.go`、`pipeline_payload.go`、`session_sync.go` 及对应测试；`-sync-sessions` / `-sync-job-runs` 开关一并移除
  - 库结构：`jobs` / `job_runs` / `pipeline_runs` / `ai_sessions` 删掉 `file_id`、`artifact_path`、`payload_path`；`schema_migrations` 回到 23
  - 磁盘：`preview/cm/.agent`、`preview/cm/yiiewang/.agent` 已删除（共 4.3 MB / 141 个文件），数据先导回库再删
  - 校验：`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 与 `pnpm build` 全绿；抽查会话 12 个、消息 158 条、任务执行正文 64 条、编排 92 条均在库

- **`.agent` 目录完整重构：按对象组织 + 统一 12 位 file_id**
  - 结构：`jobs/<jobFileID>/{job.json, memory.md, runs/<runFileID>/{run.json, steps.json}}`、`pipelines/<fileID>.json`（仅独立编排）、`sessions/<fileID>.json`；一次执行的“结果 + 每步明细”进同一目录，不再分居 `jobs/` 与 `pipelines/` 两棵树
  - id 统一：`jobs` / `job_runs` / `pipeline_runs` 各加 `file_id`（迁移 `000025`，12 位 base32，`file_id <> ''` 的部分唯一索引）；会话 16 位统一成 12 位；主键不变（整数/UUID 仍是内部键，只用于文件名的是 `file_id`）
  - 域：个人任务 `<org>/<user>/.agent`、公共任务 `<org>/.agent`（取消 `_global`）；任务已删的孤儿执行落 `jobs/_orphan/<runFileID>/`
  - 新增 `job.json`（定义快照，执行后刷新，标注“以库为准”）与 `.agent/README.md`（首次写入时生成的一次性自述）
  - 执行结束写 `run.json`；编排过程写 `runs/<runFileID>/steps.json`（任务内）/ `pipelines/<fileID>.json`（独立编排）；读取仍走库里的 `artifact_path` / `payload_path`
  - 数据搬迁一次性完成：`scripts/migrate-agent-layout.py`、`scripts/migrate-run-artifacts.py`；本地 `moved=55/pruned=4` + `moved=12/skipped=46`，最终 65 个 `run.json`、10 个会话、6 个 `job.json`，`_global` 已删除
  - 顺带修正公共任务数据：`jobs.org_id = 0`（每日工作总结）改为所属机构，否则产物无处归属
  - 校验：`TestAgentLayout`（路径与 12 位命名）、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`、`TestJobRunArtifactWriteAndHydrate` / `TestJobRunArtifactGlobalRoot`（机构域读取）；`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 全绿

- **决策记录：观察型任务不预置**（2026-12-08）：明确由用户在 `/jobs` 点「模板 → 观察型」创建，服务端不在启动时幂等建任务。理由：创建即授权；启动预置会在未同意前消耗 token，且删除后会被重建。已写入 `docs/09` §7 判据第 4 条。本轮无代码改动

### Fixed

- **`run.json` 的步骤是转义字符串而不是结构化字段**：`jobRunFileRun.Steps` 原为 `string`，回填时直接塞了库里的 `steps_summary`（本身就是 JSON 文本），于是整段明细被二次转义成一个超长字符串，`output` 反而只剩「## 执行步骤」的骨架
  - 改为 `steps []slimStep`：每步只留 `id`/`uses`/`status`/`durationMs`/`attempt(s)`，`output`/`reasoning`/`log` 不重复进 `run.json`（明细在同目录 `steps.json`）
  - 执行结束时由 `writeRunArtifact` 用 `slimSteps(res.Steps)` 填充；`stepsSummary` 字段彻底移除
  - 存量 65 个 `run.json` 用 `scripts/normalize-run-json.py` 规范化：解析旧字符串 → 明细写 `steps.json` → `run.json` 换成骨架数组 → 旧 `output` 若是骨架则提升为该步真实正文（57 个转换、8 个本就无该字段、0 失败）
  - 校验：`TestRenderJobRunJSONStructure`（steps 是数组、无 `stepsSummary`、明细不重复）、`TestParseJobRunJSONToleratesLegacy`（旧文件仍可读）

### Changed

- **邮箱成为用户唯一键且必填**
  - 迁移 `000023_users_email_key`：现有邮箱统一小写去空格；空邮箱回填 `<name>@workbench.local`（本地 `admin` 已回填，可在设置里改）；建唯一索引 `idx_users_email`
  - `db.CheckEmail`：必填 + 格式校验（单个 `@`、域名含点、无空白），`NormalizeEmail` 统一小写；`ErrEmailRequired/ErrEmailInvalid/ErrEmailTaken`
  - `CreateUser` / `UpdateUserEmailByID` 强制校验并查重（`EmailTaken` 支持排除自己）；清空邮箱现在会被拒绝
  - 登录改为**只认邮箱**（`POST /api/login {email, password}`，大小写不敏感，不再需要 `orgId`）；`/api/set-password` 同样以邮箱定位账号，首次初始化新增 `email` 与可选 `name`（缺省取邮箱前缀）
  - `UpsertUser` 保留给种子/测试，内部派生 `<name>@seed.local`；生产初始化走新增的 `UpsertUserWithEmail`
  - 管理端：创建用户必填邮箱；改邮箱不能清空；冲突分别返回 `email already used`
  - 前端：登录表单改「邮箱」+ `type=email`；`authApi.login(email, password)`
  - 校验：`TestHandler_Login` / `TestHandler_LoginWithoutOrg` / `TestHandler_SetPassword_*` / `TestHandler_AdminCreateUser` / `TestHandler_AdminUpdateUser` 同步；删除已不可能出现的「无邮箱跳过邮件」用例

### Added

- **任务邮件抄送：直接在 users 表里选人**
  - `jobs.notify_json` 增加 `cc: [userID…]`（与 `email` 同结构），不新增关系表——抄送对象就是同组织的真实用户
  - 保存时校验：去重、排除本人、最多 10 人、必须同组织（`validateJobCC` + `db.CountOrgUsers`）
  - 投递时 `jobCCUsers` 解析：同组织 + 有邮箱才发；没邮箱的进审计 `cc.skipped`，不阻塞主收件人
  - 邮件：`schedule.UserNotifyEvent.CC` → `EmailNotifier.send(..., cc)`，逐个 `RCPT TO` + `Cc:` 头（仅定时任务结果邮件带，任务到期/提醒邮件仍只发本人）
  - 站内信：抄送对象各收一条 `抄送 · <任务名>` 的副本（`source=job_run`，可追溯）
  - 界面：`/jobs` 表单新增「邮件抄送」选择器（同组织用户，无邮箱的置灰），`PUT` 时随 `notify` 一起提交；用户目录接口 `GET /api/users/directory` 只回 id / 名字 / 是否有邮箱
  - 校验：`TestValidateJobCC`（同组织/本人/跨组织/超量）、`TestJobCCResolution`（有邮箱解析、无邮箱跳过）、`TestBuildMailCC`（Cc 头有无）、`TestCCInboxSubject`

- **任务定义的「能力别名」：`files` / `web_search` / `sandbox`**
  - 起因：MCP 工具名随部署变化（`mcp_exa-websearch_web_search_exa`、`mcp_tavily_*`），沙箱开关与否也影响 `run_code` 是否存在；模板里写死具体名字换机器就失效
  - `Server.expandToolAliases`：`files` → `read_file`/`write_file`/`search_files`/`list_dir`；`sandbox` → `run_code`（沙箱未启用则展开为空）；`web_search` → 所有 `mcp_*` 且名字含 `search` 的工具；其余名字原样保留（未知名仍由校验报 `unknown tool`）
  - 展开点：`validateAIJobDefinition`（工具白名单与 allowWrite）、`runLLMStep`（注入给模型的工具表）、`defHasWrite`（写副作用判定，别名含写工具时任务不自动重试）、`checkToolAllowWrite`（allowWrite 里的别名同样展开）
  - 观察型模板改用别名：`tools: [recall, query_activity, remember, files, web_search, sandbox]`、`allowWrite: [files, web_search, sandbox]`、`maxRounds: 8`；prompt 说明「需要外部信息用 web_search 核实、需要计算用 sandbox、结论要留档用 write_file」
  - 校验：`TestExpandToolAliases`（四类展开、不误带非检索 MCP、沙箱开关影响、去重与未知名保留）、`TestDefinitionWithToolAliases`（别名过校验、`files` 能授权 `write_file`、无 allowWrite 时拒绝）、`TestDefHasWriteWithAliases`（`files` 视为写）

### Changed

- **回退「过程数据文件化」：正文回到数据库，`/.agent` 目录不再使用**
  - 对话：重建 `ai_session_messages`（迁移 `000023`），从 `/.agent/sessions/*.json` 导回 **158 条消息**；`/api/ai/sessions` 回到「库里读正文、库里写正文」，文件写入与删除逻辑全部移除
  - 任务执行：`job_runs.output` 恢复写入与读取（4KB 截断），从 64 个 `run.json` 导回正文；不再写 `run.json` / `steps.json` / `job.json`
  - 编排明细：`pipeline_runs.steps` 恢复完整步骤（从 `steps.json` 导回 1 条，其余 37 条本就是全量），删除 `payload_path` 与读取合并逻辑
  - 记忆：回到 `job_state`（`update_state` 工具 + 执行前注入），观察型模板改回 `query_activity` + `update_state`，去掉 `read_file` / `write_file` 与 `context.memory`
  - 站内信落点回到 `/jobs?id=N`，回复不再带记忆文件；RAG 恢复「隐藏目录一律跳过」，去掉 `.agent` 例外与 `/runs/` 载荷判断
  - 删除的模块：`agentdir.go`、`aisession_files.go`、`aisession_store.go`、`aijob_artifacts.go`、`jobrun_file.go`、`pipeline_payload.go`、`session_sync.go` 及对应测试；`-sync-sessions` / `-sync-job-runs` 开关一并移除
  - 库结构：`jobs` / `job_runs` / `pipeline_runs` / `ai_sessions` 删掉 `file_id`、`artifact_path`、`payload_path`；`schema_migrations` 回到 23
  - 磁盘：`preview/cm/.agent`、`preview/cm/yiiewang/.agent` 已删除（共 4.3 MB / 141 个文件），数据先导回库再删
  - 校验：`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 与 `pnpm build` 全绿；抽查会话 12 个、消息 158 条、任务执行正文 64 条、编排 92 条均在库

- **`.agent` 目录完整重构：按对象组织 + 统一 12 位 file_id**
  - 结构：`jobs/<jobFileID>/{job.json, memory.md, runs/<runFileID>/{run.json, steps.json}}`、`pipelines/<fileID>.json`（仅独立编排）、`sessions/<fileID>.json`；一次执行的“结果 + 每步明细”进同一目录，不再分居 `jobs/` 与 `pipelines/` 两棵树
  - id 统一：`jobs` / `job_runs` / `pipeline_runs` 各加 `file_id`（迁移 `000025`，12 位 base32，`file_id <> ''` 的部分唯一索引）；会话 16 位统一成 12 位；主键不变（整数/UUID 仍是内部键，只用于文件名的是 `file_id`）
  - 域：个人任务 `<org>/<user>/.agent`、公共任务 `<org>/.agent`（取消 `_global`）；任务已删的孤儿执行落 `jobs/_orphan/<runFileID>/`
  - 新增 `job.json`（定义快照，执行后刷新，标注“以库为准”）与 `.agent/README.md`（首次写入时生成的一次性自述）
  - 执行结束写 `run.json`；编排过程写 `runs/<runFileID>/steps.json`（任务内）/ `pipelines/<fileID>.json`（独立编排）；读取仍走库里的 `artifact_path` / `payload_path`
  - 数据搬迁一次性完成：`scripts/migrate-agent-layout.py`、`scripts/migrate-run-artifacts.py`；本地 `moved=55/pruned=4` + `moved=12/skipped=46`，最终 65 个 `run.json`、10 个会话、6 个 `job.json`，`_global` 已删除
  - 顺带修正公共任务数据：`jobs.org_id = 0`（每日工作总结）改为所属机构，否则产物无处归属
  - 校验：`TestAgentLayout`（路径与 12 位命名）、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`、`TestJobRunArtifactWriteAndHydrate` / `TestJobRunArtifactGlobalRoot`（机构域读取）；`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 全绿

- **会话正文不再入库：文件成为唯一事实来源（不做兼容）**
  - 迁移 `000022_drop_session_messages` 删除 `ai_session_messages`；`ai_sessions` 只留 `title`/`file_id`/时间/`summary`/`summary_upto`
  - 消息读写迁到 `server/aisession_store.go`：`PUT /messages` 在文件上做增量（按 `clientMsgId` 覆盖/追加、`truncateAfter` 截断、锚点不存在回 404），写完再刷 `updated_at`；`GET` 详情从文件读正文
  - 列表与压缩摘要仍走库（小字段）；活动查询 `chats` 改为「按 `updated_at` 收窄会话 → 读文件里的 user 消息」
  - `DeleteAISession` 只删元数据，文件由 `removeSessionFile` 删；`CreateAISession` 返回 `(id, fileId)`
  - 修一个越权写风险：`userRootByOwner` 在属主被删除（`GetUserNames` 返回空名）时不再退化成 `preview/<org>/`，回填时按「跳过」计数
  - 存量已于本地库执行：`sessions: total=11 written=9 skipped=2 failed=0`（2 个属主已删除）；顺带清掉误写到 `preview/cm/.agent` 的 2 个文件与 1 个孤儿文件
  - 校验：`TestAISessionCRUD`/`TestAISessionSummaryAndTouch`（元数据与 touch 语义）、`TestApplyMessageUpsert`（追加/覆盖/截断/锚点未命中/不改入参）、`TestHandler_AISessionMessages`（接口层往返与 404）、`TestSessionFileLifecycle`、`TestBackfillSessionFiles`

- **存量会话回填 + 维护开关 `-sync-sessions`**
  - `./workbench -sync-sessions`：只做回填，不启动 HTTP/调度，打印 `total/written/skipped/failed`；实现为 `server.BackfillSessionFiles`（复用 `syncSessionFile`，幂等，重复执行只覆盖不新增）
  - 新增 `db.ListAISessionRefs`（跨用户取会话定位信息）与 `syncSessionFile`（返回相对路径，接口与回填共用）
  - 已在本地库执行：11 个会话 → `/.agent/sessions/<fileId>.json`（43KB–435KB），`fileId` 由迁移 `000021` 回填
  - 校验：`TestBackfillSessionFiles`（全量写入、文件数与后缀、二次执行幂等）

- **会话文件改用短 ID 命名（不再用标题）**
  - 迁移 `000021_session_file_id`：`ai_sessions.file_id`（存量用 `randomblob(8)` 回填并建唯一索引）；新会话由 `newSessionFileID()` 生成 12 位小写 base32（字符集去掉 `l/o/0/1`，60 bit 熵）
  - 文件路径 `/.agent/sessions/<fileId>.json`；标题继续留在 JSON 的 `name` 里，随时可改而不影响文件名；`fileId` 同时下发到接口与文件内容
  - 早期按标题命名的 `<id>-<slug>.md` / `.json` 在下次写入时清理
  - 校验：`TestNewSessionFileID`（定长、字符集、千次不重复）、`TestSessionDataPath`（用 fileId、缺失退化为数字 id）、`TestSessionFileLifecycle` 同步更新

- **过程数据根目录改名并隐藏：`/.agent/`（原 `/workbench/`）**
  - 名字与仓库/产品重名容易混淆，改为点号开头；命中 `server.hidden: [".*"]` 默认不出现在文件树
  - `/api/tree` 新增 `showHidden=1`；侧栏头部加「眼睛」按钮切换，偏好存 `localStorage['wb-show-hidden']`，切换后整树重载（`treeStore.reset()` 后重读根）
  - 开关状态可见化：按钮加激活态（`.icon-btn.active`，紫色描边）、`aria-pressed`、title 标注当前状态；切换后 toast 反馈，且当 `/.agent` 尚未生成时提示「还没有内容，跑一次任务或发一条消息后出现」——避免"点了没反应"的误判
  - 目录结构：`jobs/<id>-<slug>/{memory.md,runs/<runId>/output.md}`、`pipelines/<runId>/steps.json`、`sessions/<id>-<slug>.md`、`skills/`（预留）
  - **对话写入文件（不再是"预留导出"）**：会话消息保存成功后覆盖写 `/.agent/sessions/<id>-<slug>.json`，压缩后同步更新，删除会话时一并删文件；库仍是唯一事实来源，文件是镜像
  - **格式为 JSON 而非 Markdown**：`{schema:"workbench.conversation", schemaVersion:1, exportedAt, data:{conversation:{id,name,createdAt,lastMessageAt,summary,summaryUpto,messageCount,messages[]}}}`；`messages[]` 保留 `role` / `content` / `clientMsgId` / `createdAt` / `extras`（工具调用、引用文件等），比 Markdown 保真且可被程序再消费（导出、迁移、切片）。消息读取补 `createdAt`；旧版 `.md` 镜像在下次写入时自动清理
  - 索引与感知口径：`memory.md` 与 `sessions/*.json` 进 RAG；`pipelines/**` 与 `**/runs/**` 跳过；`query_activity(files)` 额外跳过会话镜像（每条消息都在变，不算「动静」）
  - 修一个隐藏目录带来的回归：RAG 遍历原本跳过所有点号目录，会让 `/.agent` 里的记忆与对话永不进索引；抽出 `shouldSkipEntry` 对 `.agent` 开例外（其它点号目录仍跳过），并补 `TestShouldSkipEntry` / `TestProcessPayloadPath`
  - 校验：`TestRenderSessionMarkdown`（标题/摘要/角色映射/空消息跳过）、`TestSessionDataPath`、`TestSessionMarkdownLifecycle`（落盘内容与删除）；`TestWorkbenchLayout` 等路径断言同步到 `/.agent`

- **用户工作区目录规范：过程数据统一收敛到 `/workbench/`**
  - 布局：`/workbench/jobs/<id>-<slug>/memory.md`、`.../runs/<runId>/output.md`、`/workbench/pipelines/<runId>/steps.json`，`sessions/` 与 `skills/` 预留
  - 记忆路径改由系统生成（`context_json.memory` 可覆盖），执行前注入 prompt；模板不再写死 `/memory/...`（该目录是用户自己的笔记，已有真实内容，不混入系统数据）
  - RAG 跳过载荷子树（`pipelines/**`、`**/runs/**`），`memory.md` 照常索引；`query_activity(files)` 同样跳过，避免执行明细淹没真实改动
  - 新增 `workbench_dir.go`（路径构造 + `isProcessDataPath` / `isProcessPayloadPath`）；旧路径函数删除
  - 校验：`TestWorkbenchLayout`、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`，并更新受影响的产物路径测试

- **编排运行明细外置（P1 收尾）**：`pipeline_runs.steps` 只留摘要，`output` / `reasoning` / `log` 写文件
  - 迁移 `000020_pipeline_payload_path` 加 `payload_path`；落库闭包改为「摘要 JSON + `/runs/_pipeline/<runId>/steps.json`（8MB 上限）」
  - 读侧 `hydratePipelineRun`：详情与 SSE 首帧按 `payload_path` 合并明细回来；文件缺失/损坏时退回摘要，不报错——前端结构不变，无需改动
  - 收益：列表与轮询不再搬运大字段；单步日志可在文件浏览器里直接看、RAG 可索引
  - 校验：`TestSlimSteps`（摘要不含 output/reasoning/log、保留 id/status/耗时）、`TestPipelinePayloadRoundtrip`（落盘→合并→删文件后退回摘要）

- **写入能力抽出共用层 `fsWriteUnder`，AI 工具与任务执行共用同一套路径规则**
  - `pathfs.go` 把 `resolveUserPathSafe` / `ensureUserDir` 拆出以 root 为参数的 `resolvePathUnder` / `ensureDirUnder`（iris 版变成薄壳），新增 `fsx.go` 的 `fsWriteUnder(root, path, content, maxBytes)`：路径归一 → 逐级建目录（每层校验真实路径在根内）→ 写文件，返回 `{Path, Bytes, Overwritten}`
  - `write_file` 改为调用它，行为不变（256KB 上限、错误文案、`overwritten` 标记、RAG 索引钩子都保持；`gofmt`+全量测试通过即验证）
  - 任务执行产物落盘：`/runs/<jobID>-<slug>/<runId>/output.md`，上限 512KB；空跑（`SKIP`）与空输出不写；写失败只记日志，不影响任务成败；落盘路径进 `job.run.finish` 审计的 `artifact` 字段
  - `artifactSlug` 只保留字母数字/中文/`-_`，截断 24 字符，空名退化为 `job-<id>`
  - 校验：`TestFsWriteUnder`（多级建目录、归一、覆盖标记、上限、非法名、穿越拒绝）、`TestRunArtifactPath`、`TestWriteRunArtifact`（落盘内容、空跑/空输出不写）

- **「回复」把记忆文件挂进对话（第 3 步，闭环）**
  - `POST /api/inbox/{id}/reply` 新增返回 `memoryPath`：从消息 `link`（`/file#/<编码路径>`）反解，只认这一种形态，其它返回空
  - 前端回复时把该路径塞进 `workbench:ai-prefill` 的 `files`；`AiChat` 收到后并入 `pendingCtxFiles`（去重），用户直接提问即可让模型读到任务写的那份记忆
  - 对话侧写回沿用现有 `write_file`（需审批）；任务下一轮 `read_file` 读到的就是改过的内容——**改记忆 = 给 agent 下指令**
  - 校验：`TestMemoryPathFromLink`（编码/未编码/空/坏转义/非文件落点）、既有 `TestInboxReply` 与 `TestJobInboxLink` 保持通过

- **站内信落点指向记忆文件（第 2 步）**
  - 任务 `context_json.memory` 存记忆文件路径；有值时站内信 `link` 直接打开该文件（`/file#/<url 编码路径>`），正文末尾补一行「记忆：/memory/xxx.md（本轮结论已写入，点标题可直接打开）」
  - 无记忆文件的任务仍回 `/jobs?id=N`；空跑（`SKIP`）不投递也不改落点
  - hash 构造与前端 `getHashPath()` 对齐：`#/` 自带一个前导斜杠，所以编码前先去掉路径首 `/`，`decodeURIComponent` 后正好是绝对路径（否则会变成 `//memory/...`）
  - 观察型模板预填 `memoryPath=/memory/daily-observe.md`，随表单回落 `context.memory`
  - 校验：`TestJobMemoryPath`（解析容错）、`TestJobInboxLink`（无记忆回任务详情、有记忆可逆编解码、前导斜杠不重复）

- **任务记忆改为文件承载（`/memory/*.md`），DB 只留控制字段**
  - 观察型模板改造：cron `0 */2 * * *`、`tools: [read_file, query_activity, write_file]`、`allowWrite: [write_file]`、记忆文件 `/memory/daily-observe.md`；prompt 规定「先读记忆 → 查动静 → 无新结论输出 SKIP 且不写文件 → 有结论则追加记忆并输出 ≤4 行」
  - 理由：文件已有沙箱/浏览器/RAG/对话引用，「人改文件 = 给 agent 下指令」；`job_state` 只保留 `status`/`iteration`/`meta`（游标、配额），因为调度正确性不能交给模型写文件
  - 引导卡与模板说明同步（每 2 小时、记忆文件路径、除记忆外不写）
  - 校验：`TestObserveTemplateDefinition`（三工具在表内、Definition 可过保存校验、未知工具在保存期被拒）；`go test -tags sqlite_fts5 ./...` 与 `pnpm build` 通过

- **`/jobs` 观察任务引导（能力铺路，不替用户决定）**
  - 列表顶部出现一条引导卡，条件：当前没有任何任务的 Definition 把 `query_activity` 当工具、且未被手动忽略、且没在搜索
  - 卡片说明「让我每天读一遍最近的动静，只在有结论时发站内信；预算 3 条/天、夜间不打扰」，两个动作：`暂时不用`（写 `localStorage['wb-observer-hint']=1`，之后不再出现）/ `创建观察任务`
  - 「创建观察任务」跳 `?id=new&tpl=observe`，新建表单直接套用「观察型」模板（不新增页面、不预置任务）；保存后 URL 的 `tpl` 参数被清掉
  - 模板 prompt 改为管家口吻（同事发消息式：一句结论、不寒暄、不列长清单），仍保留 `SKIP` 契约
  - 校验：`pnpm build` 通过；检测条件走 `definition.steps[].with.tools` 结构判定，不依赖任务名

- **任务完成时间 + 日历按完成日收窄**（已完成的任务不再铺到原定截止日）
  - 新增列 `tasks.completed_at`（迁移 `000019_task_completed_at`）：`status` 迁到 `done` 时写一次，已完成任务再保存其它字段**不刷新**，迁出 `done` 清空；存量的已完成任务按 `updated_at` 近似回填
  - `TaskItem.CompletedAt` 随列表/详情下发（`completedAt`）；`AddTask` 直接建成 done 也会带时间
  - 前端 `taskSpanEnd(t)`：已完成且有完成时间 → 结束日取 `min(due, 完成日)`；无 `due` → 收到完成日；完成日晚于截止 → 仍按 `due`；缺完成时间/未完成 → 原逻辑不变
  - 日历的 5 处跨度计算（周甘特取数、轨道打包排序、甘特条宽度、覆盖日期、时间轴裁剪）统一改走该函数
  - 校验：`TestTaskCompletedAt`（写入 / 重复保存不刷新 / 迁出清空 / 直接建成 done）；`taskSpanEnd` 用 5 组样例验证（含「完成早于截止」「无 due」「完成晚于截止」「缺完成时间」）
  - 说明：`updated_at` 在改标题、调优先级、拖排序时都会变，所以不能顶替完成时间

- **原型合并页 `frontend/prototype/index.html`**：把 10 份独立原型（桌面深/浅、移动三套、Todo 月视图/看板/日历、编辑弹窗两份）合成一页，顶部导航跳转
  - 各原型样式按作用域重命名（`.p1` … `.p10`），`:root` 令牌、`body` 复位、`*` 重置都收敛在各自作用域内，互不覆盖
  - 合并前做了三处等价改写：`position: fixed` → `absolute`（浮层/弹窗不再盖住整页）、`min-height:100vh` → `0`、`id` 加 `pN-` 前缀并同步 `url(#…)` / `href="#…"` / `for="…"`（跨节不会再撞 `uid`、`ringGrad` 这类同名 id）
  - 原文件全部保留，可单独打开对照；合并页只做展示，不替代源文件
  - 校验：headless Chrome 逐节渲染（深色桌面、浅色桌面、移动端、编辑弹窗），确认样式不串味、弹层不溢出；`grep` 确认合并页无重复 id

- **`query_activity`：agent 的感知原语**（一个聚合只读工具，`scope` 枚举 `files` / `tasks` / `jobs` / `chats` / `inbox`）
  - 只回摘要行、不回正文（需要细节时模型再用 `read_file` / `list_tasks`），整体按 8KB 截断并标 `truncated`；`limit` 默认 20 / 上限 50
  - `since` 支持 `24h` / `3d` / `7d`（默认 7d，封顶 30 天），非法值直接报错而不是静默兜底
  - `files` 走用户根目录遍历：不跟符号链接、隐藏目录与 `node_modules/vendor/target/build/dist/preview` 整棵跳过、按 mtime 倒序、扫描上限 2 万文件
  - 只查当前用户自己的行（org/user 隔离），永不写库，因此不占 `allow_write`；定时任务里把它加进 `with.tools` 白名单即可用
  - 新增 `db.RecentTasks` / `RecentUserMessagesOf` / `RecentInboxOf` / `RecentAuditOf` 四个只读查询（复用现有表，不新增表）
  - `audit` scope：读 `audit_logs`（写请求 / 工具调用 / 任务执行），行内只给 action + 目标名 + 状态 + detail 摘要（`error` / `args` 键名 / `path`），不搬 detail 全文
  - **观察扫描改为 agent 自己查**：不再预取消息塞进 prompt（那等于替模型判断），改为给它**只一个** `query_activity` 工具跑一轮 agent 循环（≤4 轮），自己决定查 tasks / files / audit / chats / inbox；值得说就输出 ≤4 行，不值得输出 `SKIP`。站内信由 runner 写（`postObservation`，唯一写入口），模型不直接发信
  - 校验：`TestParseActivitySince`（默认/小时/天/封顶/非法）、`TestExecQueryActivityRejectsUnknownScope`、`TestClipActivityItems`、`TestRecentFiles`（跳过忽略目录、按 mtime 倒序、时间窗过滤）、`TestActivityTasks` / `TestActivityAudit`（摘要字段与窗口过滤）、`TestAuditDetailSummary`（只挑 error/args/path）、`TestObservationPrompt` / `TestObservationSubject` / `TestPostObservation`（SKIP 语义与落库形态）；`go build`/`vet`/`go test -tags sqlite_fts5 ./...` 全绿

- **任务记忆闭环：`update_state` + 执行前注入**
  - 执行前由 runner 把 `job_state` 渲染成 prompt 前缀（目标 / 已推进轮次 / 目前最好 / 进展正文 + 「结束前写回」提示），模型不必从头再来
  - 新增 `update_state` 工具（`state` 整段替换、`best` 一行、`status` 枚举），**只在任务作用域注册**（`RunContext.JobID > 0`），对话里不可见；无任务作用域调用直接报错
  - 任务标识经 `withJobScope(ctx, jobID)` 传到 `RunContext.JobID` 与工具上下文（`jobID`），不新增表/列
  - `job_state.status = done/paused` 后 cron 与事件都不再推进（手动执行仍可跑），替代已删除的 `researchSkip` 门禁
  - 校验：`TestStatePreamble`（有状态才注入、字段齐全）、`TestScheduledAgentToolsScoped`（对话无 / 任务有）、`TestExecUpdateState`（写入、局部更新不串字段、非法 status、空参数、无作用域报错）、`TestJobPolicySkip` 增补 done/paused/manual 分支

- **事件触发：任务能被「平台里发生的事」唤醒**
  - **不加表、不加配置**：订阅写 `jobs.context_json.subscribe`（白名单 `job.failed` / `task.overdue`），游标写 `job_state.meta.cursor`（失败按 `job_runs.id`，逾期按日期一天一次）
  - 派发器 `job_events` 每分钟一轮：命中事件 → `runAIJobOnce(trigger="event")`，与 cron 走同一条执行路径；失败不前进游标，下一分钟重试
  - 打扰预算同样生效（`manual` 才豁免），命中静默/配额时跳过并留日志；全局公共任务不参与订阅（事件按用户隔离）
  - 新增 `db.RecentFailedRuns` / `db.CountOverdueTasks`；表单加「事件订阅」两枚 chip，清空时显式写 `[]`（否则被 `COALESCE` 留下旧订阅）
  - 校验：`TestJobSubscribe`（白名单过滤）、`TestEventCursor`（编解码/坏 JSON）、`TestDispatchJobEventsCheck`（失败命中一次、游标抑制、逾期每天一次）；`go build`/`vet`/`go test -tags sqlite_fts5 ./...` 与 `pnpm build` 通过

- **站内信「回复」→ 对话预填**（补上「人接话」闭环，agent 能看出哪条被接话）
  - 后端 `POST /api/inbox/{id}/reply`：写 `replied_at`（首次，不覆盖）同时把 `read_at` 补齐，返回 `{subject, link, prefill}`；越权（别人点）404；新增 `db.MarkInboxReplied`
  - 前端：站内信条目里加「回复」（条目由 `<button>` 改为 `div[role=button]`，避免按钮嵌套）；点击后关面板、派发 `workbench:ai-prefill`，`AiChat` 打开面板并写入输入框——**不自动发送**
  - 预填文案：`关于你 12-07 10:12 的那条消息（<标题>）：`，与设计稿一致
  - 校验：`TestInboxReply`（首次写入、返回预填、幂等不覆盖、越权读不到）；`go test -tags sqlite_fts5 ./...` 与 `pnpm build` 通过

- **任务模板 + 空跑不投递**（让「观察型任务」不用新页面就能建出来，也让「没什么可说」真的不打扰）
  - 新建任务表单加一排 `模板`：`空白` / `观察型`；观察型预填名称、`0 9 * * *`、只读 Definition（`tools: ["query_activity"]`，`maxRounds: 4`）、`quota.perDay=3`、静默 `23:00–08:00`，`allowWrite` 留空（全程不可写）
  - `isNoOpOutput`：输出首行为 `SKIP` / `NOOP` / `无需打扰` / 无新进展 时，跳过站内信与邮件投递，`job_runs` 与审计照记并标 `noop: true`——「今天没什么可说」不该占用用户注意力
  - 判定只看首行且长度 ≤12 字，避免正文里偶然出现 skip 被整条吞掉；手动执行同样适用
  - 校验：`TestIsNoOpOutput`（多种标记命中、长句与正文出现 skip 不误判）；`go build`/`vet`/`go test -tags sqlite_fts5 ./...` 与 `pnpm build` 通过

- **任务打扰预算：静默时段 + 每天执行上限**（由 runner 强制，不靠模型自觉）
  - 配置复用任务已有的 `context_json`（**不新增列、不新增页面**）：`{"policy":{"quota":{"perDay":3},"quiet":["23:00","08:00"]}}`
  - 门禁在 `runAIJobOnce` 入口：命中即整轮跳过——不写 `job_runs`、不发站内信、不烧 token；跳过不算失败，调度器照常推进（新增 `db.CountJobRunsSince` 按天计数，含手动执行——预算是「打扰」次数）
  - 手动「立即执行」不受限：那是人当下的要求，不是打扰
  - 表单加两栏「每天最多执行次数」「静默时段（支持跨天）」；编辑时保留 `context_json` 其余键（`tasks` / `ragTopK`），清空预算时写 `policy:null`（后端 `COALESCE(NULLIF(...))` 会保留空值，必须显式置空）
  - 校验：`TestJobPolicyFromContext`（缺省/坏 JSON）、`TestInQuiet`（同日区间、跨天、端点排他、非法格式）、`TestJobPolicySkip`（静默跳过、手动绕过、配额达上限、无 policy 不跳过）；`go test -tags sqlite_fts5 ./...` 与 `pnpm build` 通过

- **通用任务状态 `job_state` + 站内信接话位**（迁移 `000016_state`）：任意 job 都可带一段自己维护的状态（`goal` / `state` / `best` / `iteration` / `status` / `meta`），跨 cron 轮次冷启动；写状态不刷新定义行 `updated_at`，列表查询也不搬正文。`inbox_messages.replied_at` 记录"用户从这条消息进了对话"的时刻，供 agent 下一轮判断人接没接话
- **观察型扫描（只发一条站内信）**：`schedule.interest_scan_cron` 到点读用户最近 7 天的提问，模型判断有没有「值得主动说一句」的事，有就投一条站内信（`source=interest_scan`，跳 `/chat`）——**不建任务、不建对象、不新增页面**；解析失败不产生任何副作用
- **`run_code`：AI 在 docker 沙箱里跑代码**（补齐 Agent 的「实验」环节——此前只有文件/任务/编排类工具，「枚举 100 万个候选、筛出满足约束的组合」这类真计算做不了，只能靠模型估算）

  - 工具形态：`run_code(interpreter, code, timeout_seconds?)`，`interpreter` 只接受白名单 `python3` / `node`（脚本分别落到容器内 `/sandbox/main.py`、`/sandbox/main.mjs`），返回 `{exit_code, stdout, stderr, duration_ms, timed_out, truncated}`
  - 隔离：一次性 `docker run --rm`——`--network none`（`ai.code.network: true` 才切 bridge）、`--read-only` + 可写 `--tmpfs /tmp`、`--cap-drop ALL`、`--security-opt no-new-privileges`、`--memory/--memory-swap`（不留 swap 余量）、`--cpus`、`--pids-limit 128`、`--user <宿主 uid:gid>`；只挂载用户文件根目录到 `/work`（产物直接进文件浏览器）与只读的脚本目录（异常栈显示真实文件名而不是 `<stdin>`）
  - 超时回收：先 `docker kill <容器名>`，再兜底按进程组 `SIGKILL`——只杀 docker CLI 会漏掉仍在运行的容器（`--rm` 只在容器自己退出时生效）
  - 输出：stdout/stderr **共享**一个字节预算（两路各占一份会翻倍撑爆上下文），默认 8KB、硬上限 12KB（工具结果总上限 16KB，留 JSON 包装余量），超出置 `truncated` 并提示写文件后用 `read_file` 分段读
  - 注册是条件式的：`ai.code.enabled=false`、docker 缺失、镜像不存在任一条成立时工具**不注册**（模型看不见该能力，而不是运行时报错）；启动探测只做一次，失败 warn 并给 `hint: make sandbox-image`
  - 审批：`NeedApproval: true`，对话侧走既有审批弹窗；定时任务必须把 `run_code` 写进 job 的 `allowWrite` 才会被允许（复用 `execPipelineTool` 的静态预授权校验，零新增机制）
  - 镜像：`scripts/sandbox/Dockerfile`（`node:22-slim` → `python:3.12-slim` 拷 node 二进制 + `numpy`，构建期冒烟两个运行时），`make sandbox-image` 构建；配置 `ai.code.{enabled,image,network,timeout_seconds,memory_mb,cpus,max_output_bytes}` 全部支持 `${VAR}` 引用
  - 校验：新增 `TestCodeToolRegistration` / `TestCodeDockerArgsIsolation` / `TestCodeTimeout` / `TestCodeOutputLimit` / `TestCodeOutputSharedBudget` / `TestExecCodeProcessTimeout` / `TestExecCodeProcessExitCode` / `TestExecRunCodeRequiresSandbox`；`go test -tags sqlite_fts5 ./internal/config ./internal/server` 全绿；端到端实测：容器内 `/` 不可写、外连被拒、numpy 2.5.5 可用、写到 `/work` 的文件在宿主可见

- **Todo 重复任务支持实例生成（`docs/platform-improvement-suggestions.md` A4）**：此前 `repeat_rule` 只是「视图展开」——日历能预览未来实例，但不会生成真实任务，未来周期没有提醒，也无法逐条完成/跳过
  - 数据模型：迁移 `000014_task_parent` 给 `tasks` 加 `parent_task_id`（空 = 一次性任务 / 系列首条）；`RepeatRule` 补齐 RFC 5545 子集——新增 `count`（总次数，含首条）与 `byDay`（`{weekday:1-7, ordinal:1|-1}`），`freq/interval/until` 不变（`until` 即 `endDate`）
  - 生成时机：完成（`status` 非 done → done）时在 `UpdateTask` 同一事务内插入下一条实例，`status=todo`、`scheduled/due` 按规则推进、`scheduledTime/dueTime/reminders/tags/files` 继承、`parent_task_id` 指向系列首条；`until`/`count` 到达终点不再生成（条数按系列现有行数判定）
  - BYDAY：`monthly` + `byDay` 支持「每月第 N 个星期 X」与「最后一个」；实例相对锚点的日差会被保留，因此「非农日提前一周提醒」（`scheduled` = 第一个周五 - 7 天）能按月推进（11-27 → 12-25 → 01-29）；`ordinal=5` 遇短月自动跳过该周期；`monthly` 31 号遇短月夹到月末
  - 跳过本次：新增 `POST /api/tasks/{id}/skip?baseRevision=N`，生成下一条后删除当前实例，返回 `{revision, nextTaskId}`（规则已结束则 `nextTaskId` 为空）；任务不存在返回 404
  - 前端：日历/列表展开改为「只从系列首条展开 + 同系列同日期以真实实例为准」（生成实例带 `parentTaskId`），消除「虚拟预览 + 真实实例」重复；`repeat.ts` 补 `byDay/count` 类型、`seriesId()` 与 BYDAY 预览推算（锚点偏移与服务端一致）
  - 编辑弹窗：重复区参考腾讯会议重排为四段——「重复」（不重复 / 自定义）、「频率」（每 `N` 日/周/月/年/工作日，`N` 上限按单位给：天 30 / 工作日 5 / 周 8 / 月 12 / 年 5，切换单位时超限自动夹回，避免「每 30 个工作日」这类无意义组合）、「发生于」（周：周一…周日单选按钮，点选把计划开始移到本周该天；月：日期 / 星期两种模式，日期给 1-31 网格、超出当月天数灰显不可点，星期给「第 N 个 + 周X」）、「结束于」（永不 / 某天 / 次数）。切换频率保留间隔与结束条件，`byDay` 仅 `monthly` 生效。后端模型不变，仍由计划开始的星期/日锚定。操作区新增「跳过本次」按钮（仅重复任务显示，调用 `POST /tasks/{id}/skip` 后整体重拉）
  - 周期性任务表单收敛：选「重复」后隐藏「全天 + 计划开始/截止」与下方「提醒」presets，只保留重复组内的「提醒时间」（默认 09:00，截止固定为 +1 小时）与「提前」；重复组改为浅底卡片并后置到「责任人 / 标签」之后（两列），首个实例在保存时按规则从今天起算（今天匹配但时刻已过则顺延一个周期），「发生于」点选按今天（编辑时取不早于现有锚点）重算、不会落到过去；`每 N 个工作日` 的日历预览同步改为按工作日步进（与服务端一致）；日期网格单元格改为固定 26×26 正圆
  - 提前量：可选档位「准时 / 提前 5 分钟 / 15 分钟 / 30 分钟 / 提前 1 / 3 / 7 天」**可多选**，不提供自由输入。映射：天档里最小的那个写 `repeat.leadDays`（提醒日 = 锚点 − 最小天档，锚点保持不动），所有档位再换算成相对提醒日的分钟偏移写进 `reminders`（`(d − 最小天档) × 1440` + 分钟档）。例如「准时 + 提前 7 天」= `leadDays` 0 + `reminders [0, 10080]`；「提前 1 天 + 提前 3 天」= `leadDays` 1 + `reminders [0, 2880]`。多选后单个提醒由服务端 `ScanCustomReminders` 逐档投递（`reminders` 非空时 `ScanTimeReminders` 让位，不会重复发），生成的后续实例继承同一组 `reminders`
  - 提前量全选时 ≥ 周期间隔仍行内警告 + 保存前阻断（说明会与上一条重叠）；老数据没有 `leadDays` 时按「最近锚点 − 提醒日」反推，非农「提前一周」可直接显示为「提前 7 天」；非预设天数（如「提前 2 天」）渲染成可取消的 chip，避免看起来没选中
  - 规则摘要（`formatRepeatSummary`）支持多提醒：有 `reminders` 时按档位拼「提前 3 天 + 提前 1 天 + 提前 15 分钟」，没有时退回 `leadDays`
  - 重复弹窗对齐原型（`frontend/prototype/edit-modal-repeat-screens.html`）：每月·星期模式行内展示锚点「每月第一个周五（2027-01-01）」；「每 N 个工作日」常驻警告色提示「周六/周日不提醒」；「结束于」补「含本条共 N 条 / 最后一条不晚于 X」行内说明，选「永不」时给警告色提示「系列会一直生成，不随本条截止日（X）结束」（对 AI 建的任务尤其必要：AI 常把 `due` 当成系列结束）；切换频率丢弃 `byDay` 时即时 toast「原发生于规则已重置」；提前量改为固定档位 chips（取消自由输入，见上一条）；日频补说明「从首个提醒起，每 N 天一条」；创建态若规则本落在今天但时刻已过，行内说明「今天 HH:mm 已过，首个提醒顺延到 X」（仅在今天确实匹配规则时出现，不误报）；不重复时「全天 + 计划开始/截止」也并入同一浅底卡片（标题改「时间 · 重复」），时间与重复设置不再分置两处
  - 保存前校验（阻断并解释，不再静默丢弃）：周期任务必须有提醒时间；次数=1（等于不重复）；结束日期早于首个提醒；提前量 ≥ 周期间隔
  - 日历/列表标记统一（原型 `frontend/prototype/todo-calendar-repeat-views.html`）：`formatRepeatSummary()`（`lib/repeat.ts`）统一出「每周五 · 20:00」「每月第一个周五 · 提前 7 天 · 20:00」「每 1 个工作日 · 09:30 · 跳过周末」这类一句话摘要，日历事件块与列表项共用同一拼装函数（看板卡片标记尚未落地，另一份原型 `todo-board-repeat-badges.html` 待确认）
    - 周视图：甘特条补 `↻` 前缀，并按日展开本周的预览实例（`ganttTasks` 内展开，跨天实例从周首前推 span 天起算以免漏掉延续段；id 加 `@日期` 保证轨内唯一，与已生成实例按日期去重）；预览条虚线描边、右侧标「预览」、不可拖拽，点击打开系列首条
    - 此前周视图完全不展开，重复任务只显示首条/已生成实例，未来几周看不到任何预览
    - 日视图：事件块新增规则摘要行，全天 chip 补 `↻`（此前无标记）
    - 列表视图：补规则摘要 pill 与「第 N 条」（序号由 `calendar.seriesSeq()` 按系列计划日排序得出，首条不显示）
    - 月视图：chip 补「第 N 条」序号，chip / 跨天条带的 `title` 显示规则摘要；当日浮层 `↻` 判据补 `parentTaskId`
    - 未来预览实例（由规则展开、库里没有对应行）改用虚线描边，与已生成的真实实例区分；点击行为不变（预览打开系列首条）
    - 判定收敛：`repeatMark()` 统一标题前的 `↻`、`repeatMonthlyAnchor()` 统一「每月第一个周五」、`leadOverlapDays()` 统一「提前量压过周期」；`calendar.seriesSeq()` 改为基于一张 `seriesSeqMap`（一次分组排序），删掉弹窗里重复实现的 `seriesIndex`，模板不再逐 chip 排序
  - 系列可见性与高风险确认：已生成实例弹窗顶部显示「↻ 周期任务 · 第 N 条 / 查看系列」（按计划日排序定位，点击打开系列首条）；删除周期任务/实例二次确认「只删除这一条，后续实例不受影响」；已生成实例改规则后保存二次确认「只影响本条及之后，已完成的前几条不变」（规则未变则静默保存）；底部「删除范围」三档全部可用：`DELETE /api/tasks/{id}?scope=one|after|series`，事务内按范围删并返回 `{deleted, promotedRootId}`——`one` 只删本条、`after` 删本条 + 同系列计划日不早于它的行（落在首条时等同整个系列）、`series` 清掉首条与全部实例（含已完成）；**删首条时把剩余实例里计划日最早的扶正为新首条**（`parent_task_id` 置空、规则保留，否则其余实例指向已删除行、系列直接哑掉）。前端下拉可选（`.td-del-scope` 与同排按钮统一为 34px 高 / 10px 圆角 / 12px 字号，此前是 26px / 7px / 9.5px 的提示条尺寸，挨着按钮一排控件高低不齐），主按钮文案随档位变为「删除 / 删除及以后 / 删除整个系列」，确认弹窗按档位说明条数（含已完成几条），删除后整体重拉；非法 scope 返回 400、任务不存在返回 404；「跳过本次」toast 带上生成实例的提醒时间（如「已生成下一条 2026-12-25 20:00」），按钮显示条件改为 `repeat || parentTaskId`（此前用 `repeatFreq`，其默认值恒为 weekly，导致非重复任务也显示该按钮）
  - AI 工具：`create_task` / `update_task` 增加 `repeat` 参数（`freq/interval/byDay/until/count/leadDays`，兼容 Calendar 命名 `frequency`/`endDate`；`update_task` 传 `null` 取消重复），非法 `weekday`/`ordinal`/日期/提前量明确报错。参数描述写明「任务的 `due` 只是本条截止、不会终止系列，用户说『到某天截止』又要求重复时必须同时写 `repeat.until`」；工具结果回显 `repeatEnd`（`至 2026-12-11` / `共 12 次` / `无限重复（不随任务的 due 结束）`），未设 `until`/`count` 时再附 `repeatHint` 提示模型补参数——此前模型只设 `freq`、口头把 `due` 当系列结束，弹窗里就显示「结束于：永不」
  - 校验：新增 `TestNextRepeatDate`（含非农 -7 天、最后一个周五、短月夹取）、`TestTasks_RepeatInstanceOnComplete`（连续两代 + count 用尽）、`TestTasks_RepeatUntilStops`、`TestTasks_SkipTaskGeneratesNext`、`TestExecCreateTaskWithRepeat`；`go test -tags sqlite_fts5 ./internal/db ./internal/server` 与 `vue-tsc --noEmit` 通过

- **`list_tasks` 支持过滤与翻页，修「79 条任务只回 28 条」的截断**
  - 现象：任务全量 79 条（其中 69 条已完成），一次性返回序列化后约 6.5 KB，被工具结果上限切掉，只剩按 `sort_order` 排在前面的一批；调用方拿不到 `id`，无法定位要改的任务，也看不到剩下多少
  - 修法：新增 `status`（`open` 默认 / `done` / `all`）、`query`（标题包含，不区分大小写）、`limit`（默认 50、上限 100）、`offset`，返回 `{tasks, total, returned, offset, hasMore}`；`includeDone=true` 保留为 `status=all` 的兼容写法，原先「最多 100 条后静默截断」的逻辑删除
  - 场景收益：找历史「【逾期跟进】」用 `query` 一次命中；周报只拉 `status=open`（当前 10 条）不再被 69 条已完成任务淹没
  - 校验：新增 `TestExecListTasksFilterAndPage`（默认排除 done、status/query 过滤、limit+offset 分页与 hasMore、非法 status 报错）；`go build ./...`、`go test -tags sqlite_fts5 ./internal/server/` 通过；`docs/02` §8.3 参数表同步

- **任务编辑弹窗新增「全天」开关**：全天的判定是 `scheduledTime` / `dueTime` 都为空，此前只能把时间调到 00:00 来表达，很反直觉
  - 开关独立成一行（进度下方、两个日期字段上方）：26×15 的滑动开关 + 「只选日期，不设具体时刻」提示，不再挤在「计划开始」标签行里被压成一字一行
  - 勾选后两个日期选择器从 `datetime` 降级为 `date`（`YYYY-MM-DD`），保存时写入空时刻；取消勾选补默认时刻 09:00 / 18:00——否则选择器回填 00:00、归一后又变回全天，开关会显得没生效
  - 落点：`composables/todo/editor.ts`（`editingAllDay` / `setEditingAllDay` / `syncEditingDateRange`）、`views/TodoView.vue` 日期行、`styles/desktop.css` 的 `.allday-row` / `.allday-toggle`；`docs/02` §7.1 补「两个时刻都为空即全天」的口径与提醒差异（无开始提醒，只有截止日 09:00 起的日期级提醒）
  - 校验：`vue-tsc --noEmit`、`vite build` 通过

- **AI 工具层补三个基础能力：单资源查询 / 编排结果回传 / 超限降级**（对应 `docs/platform-improvement-suggestions.md` A1–A3）
  - `GET /api/jobs/{id}`：单条任务详情（含完整 Definition），归属规则同 `/jobs/{id}/runs`——全局任务同 org 可读、私有任务仅归属人，其余 `404`；列表接口语义不变
  - `list_jobs` 拆成两种形态：不传参只回摘要（`id/name/cron/enabled/isGlobal/targetType/retry/lastRunAt/lastStatus`），传 `jobId` 回单条完整定义（`target` + `prompt` + `allowWrite`；随后按实测改为三档读取，见 `### Changed` 首条）。此前每条都带 `target` 全文，几条大任务就把结果顶到 4KB 上限、排在后面的任务被整条丢掉——这是「想改某个任务的 prompt 却看不到它」的根因
  - `run_pipeline` 结果新增 `output` / `outputStep` / `outputBytes` / `outputTruncated`：默认回传最后一个成功步骤的产出，`returnStep` 指定中间步骤（执行前校验，写错 id 不会白跑一遍）。此前只回 `status/error/durationMs`，`note` 指向的 `GET /api/pipeline/runs/{id}` 自己也要经 pipeline 跑、跑完同样拿不到输出，形成死循环
  - 步骤产出按 `aiToolMaxResult - 1KB` 预算并在 rune 边界截断，避免整条工具结果被降级替换成错误说明
  - 工具结果超限改为降级：map 里有数组字段时二分出能装下的条数，只回前 N 条 + `truncated: true` + `total` + `returned` + `bytes`；其它形状保留「错误 + 前 4KB 原文」并补 `remain`（未返回字节数）。上限仍是 4KB，不抬高
  - 文档：`docs/03-design.md` 接口表补单条查询，`docs/platform-improvement-suggestions.md` 按核对结果重写；`docs/02` §8.3/§9.2 增 `returnStep` 与产出回传、§9.4 增结果长度上限、§8.2 增对话侧`maxRounds`/`reasoning`；`docs/04` §6 补新增单测覆盖；根 `README.md` 工具清单 16 → 18（补 `send_email`/`run_job`）并说明轮次可配与深度思考

- **AI 对话支持 mermaid 图**：正文里的 ```mermaid 代码块渲染成图（此前只显示成源码文本块）
  - 渲染层 `markdownRenderer.ts` 本来就产出 `<pre class="mermaid-source"><code class="language-mermaid">`，缺的是挂载：新增 `frontend/src/lib/mermaid.ts`，把 `MarkdownPreview.vue` 里那份 CDN 懒加载 + `mermaid.run()` 抽成共享单例，文件预览与 AI 对话共用（不新增 npm 依赖，mermaid 全量 1 MB+ 仍按需从 jsdelivr 加载）
  - `AiMessage.vue` 在消息容器上 watch「正文文本 + `streaming`」，**流式期间不渲染**（半截图语法必然报错，且每个增量重排一次图的代价太高），消息输出结束或历史消息首次挂载后一次性渲染
  - `ai-chat.css`：源码阶段沿用普通代码块外观，`pre:has(svg)` 换成浅底居中容器（mermaid default 主题按浅色画线，暗色主题下直接铺深底会看不清），`svg { max-width: 100% }` 防横向撑破移动端
  - 失败兜底：CDN 不可用或图语法错误时保留源码块（`suppressErrors`），不阻塞消息其余内容
  - 校验：`vue-tsc --noEmit`、`vite build` 通过；`docs/02` §8.6 补说明


- **跨天任务的 `repeat` 改为「持续期内重复提醒」，不再生成实例**（现象：一条 12-07→12-11 的 5 天任务配 `repeat=daily`，周/月视图把规则展开成 5 条互相覆盖的 5 天长条，日历整片糊掉；完成一次还会再生成一条同样跨 5 天的新任务）
  - 语义：`due === scheduled`（单日）的 `repeat` 仍是「系列」——完成/跳过生成下一条实例；`due > scheduled`（跨天）的 `repeat` 只决定提醒节奏——任务本身已覆盖这几天，不再产生新任务
  - 视图：`calendar.ts` 三处展开（周甘特 / 月·日覆盖 / 列表）都加 `due === scheduled` 前置条件，跨天重复任务按普通跨天任务画一条，每个日期格里都能看到它
  - 生成：`generateNextRepeatInstance` 遇到 `due > scheduled` 直接返回空——完成不生成下一条；「跳过本次」等价于删除当前条
  - 提醒：新增 `ScanSpanRepeatReminders`（每分钟扫 `scheduled < due`、今天落在跨度内、`scheduled_time` 命中当前分钟的任务），再用 `repeatHitsDate()` 按 `freq/interval` 判断今天是否在提醒节拍上（每天 / 工作日 / 每周同星期 / 每月同日含短月夹月末 / 每年同日）；事件 `Kind=repeat`，邮件标题「任务提醒」、正文「持续期内每日提醒」；去重键仍为「任务:分钟」，与「准时」撞车只发一封
  - 表单：选「重复」时若任务已有跨度（`due` 晚于 `scheduled`）就保留「计划开始 / 截止」（不再一起隐藏），默认频率给 `daily`；隐藏「发生于 / 结束于 / 提醒时间 / 提前量」——提醒时刻取自计划开始，改动时刻也不会把截止收回到 +1 小时；行内说明「任务持续 N 天（A → B）：期内按频率在 HH:mm 提醒，不会生成新任务」，缺时刻时警告色阻断保存
  - 归一：跨天重复任务保存时 `repeat` 只留 `{freq, interval}`，清掉 `until/count/byDay/leadDays` 与 `reminders`（这些是系列专属，隐藏后仍生效会造成「看不见的提醒」）；单日任务路径不变，仍由 `normalizeRepeatTask` 推首个实例
  - 动作区：跨天重复任务没有实例，隐藏「跳过本次」与「删除范围」下拉，只留「删除」
  - AI 工具：`repeat` 参数描述按跨度说明两种含义（单日=生成实例、跨天=持续期内重复提醒），回显改用 `repeatOutcome()`——跨天任务 `repeatEnd` 为「持续期内提醒（至 2026-12-11）」且不再附 `repeatHint`
  - 备注：存量那条跨天重复任务按「脏数据」直接删除处理，不做数据迁移
  - 校验：新增 `TestTasks_RepeatSpanTaskNoInstance`、`TestRepeatHitsDate`、`TestScanSpanRepeatReminders`，`TestExecCreateTaskWithRepeat` 补跨天用例；`go test -tags sqlite_fts5 ./internal/db ./internal/schedule ./internal/notify ./internal/server`、`vue-tsc --noEmit`、`vite build` 通过

- **删掉原生 `confirm()`，统一用应用内确认弹窗**
  - 现象：删除文件 / 目录、删除定时任务、删除用户、清空全部任务、撤销分享走的是 `window.confirm()`，浏览器渲染成带站点来源与「不再提示」勾选的系统对话框（即 localhost:4000 那个），样式与应用脱节，移动端更明显
  - 修法：新增 `lib/confirm.ts`（`confirmAction()` 返回 `Promise<boolean>`，并发调用时旧的按取消收尾）+ `components/ui/ConfirmHost.vue`（复用既有 `ModalShell`，ESC / 遮罩 / 移动端抽屉行为一致），在 `App.vue` 挂一次；五处调用点改为 `await confirmAction({ title, message, confirmText, danger })`
  - 效果：危险操作确认按钮走 `.btn-danger`（`#b3245c`），标题与正文分开展示；桌面 360px 居中卡片，≤900px 自动切全屏弹窗
  - 校验：`vue-tsc --noEmit`、`vite build` 通过；临时挂载预览页实测 1200px 下 360×173 居中、按钮样式与文案正确、ESC 关闭后遮罩移除（预览页已删除）

- **`list_jobs` 改为三档读取，`update_job` 支持按步改 prompt**（A1 落地后实测：单条任务定义按 UTF-8 计 4–7 KB，`jobId` 只解决「不拉全量」，解决不了「单条本身就超限」）
  - 去重：`list_jobs(jobId)` 不再同时回 `prompt` 与 `target`——`jobs.prompt` 是第一个 llm 步 prompt 的历史镜像，同一段 1.7–2.9 KB 文本被序列化了两次（实测占响应 41–43%）
  - 三档：不传参回任务摘要；`jobId` 回步骤骨架（`id/uses/needs/when/retry` + `withBytes` 各字段字节数，不含 prompt 原文）；`jobId + stepId` 回该步完整定义。实测 Job 12（6,809 B）骨架后 < 1 KB，最长单步 3.4 KB 可完整取到
  - 单步自身仍超限（超长 prompt）时降级为骨架 + `truncated`/`bytes` + 下一步提示，不再被通用超限兜底换成一串截断原文
  - `update_job` 新增 `stepId`：`prompt` 默认仍改第一个 llm 步，传 `stepId` 则只改该步（须为 llm 步，否则明确报错），不需要先读出整段 Definition 再覆盖；`jobs.prompt` 镜像按改后的第一个 llm 步回填
  - 校验：新增 `TestExecUpdateAIJobStepPrompt`（只改指定步、其余步骤与调度配置不变、非 llm 步报错）、`TestExecListAIJobsSummaryAndSingle` 扩展为三档 + 超限降级断言；`go build ./...`、`go test -tags sqlite_fts5 ./internal/server/` 通过；顺手 `gofmt` 了 `aijob_target.go` 的历史对齐问题

- **工具轮次与自省能力下沉到 LLM 底座，pipeline 与 chat 同源可配**
  - `aiMaxToolRounds` 保留为默认值，新增 `aiMaxToolRoundsLimit = 20` 与 `normalizeMaxRounds`
  - 编排 llm 步支持 `with.maxRounds`（透传 `aiChatAgent`）；对话请求体新增 `maxRounds`（`0` = 默认 5）。两条链路共用同一个归一化，不再各自魔改
  - 无工具的 llm 步支持 `with.reasoning: true`：新增 `aiChatRefine`，第 1 轮出初稿，之后每轮「审阅并输出改进后的完整版本」，默认 3 轮、上限 8 轮，修订失败沿用上一稿（宁可交付初稿也不整步失败）
  - 对话侧同时接上：新增 `streamAIChatRefine`（`POST /api/ai/chat` 的 `reasoning=true`，无工具时生效）。草稿与修订经 `refine` / `refine_delta` 事件下发、由前端放进可折叠过程块并按「【初稿】/【修订 1/2】」分段，最终稿才走正文增量——`run.content` 始终只有最终稿，断连按游标恢复不会出现多稿拼接；草稿轮用 `discardStreamWriter` 吞掉上游原始分片，避免被当成正文
  - 前端：设置弹层新增「深度思考」开关（`ModelSettings.deepThink`）与「工具轮次上限」（默认 5 / 10 / 20，深度思考时不下发、交给后端默认 3），均随 `ai.chat.model-settings` 存 localStorage；`chatStream` 透传 `reasoning` / `maxRounds` 并消费 `refine` / `refine_delta`；草稿走思考通道，沿用 `keepReasoningTail` 的 4k 上限，不额外撑大会话快照；移动端 `/m/ai` 顶栏补设置入口，底部弹层复用同一面板（此前移动端没有任何模型设置入口）
  - 校验：`go build ./...`；`CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/server/ ./internal/pipeline/ ./internal/db/` 通过（新增 `TestHandleAIJobGetOwnership`、`TestExecListAIJobsSummaryAndSingle`、`TestDegradeToolResultTruncatesLargestSlice`、`TestDegradeToolResultFallsBackToPrefix`、`TestLargestSliceField`、`TestClipPipelineOutput`、`TestPickPipelineStep`、`TestDefinitionHasStep`、`TestExecRunPipelineRejectsUnknownReturnStep`、`TestExecRunPipelineReturnsStepOutput`、`TestArgInt`、`TestNormalizeMaxRounds`、`TestNormalizeRefineRounds`、`TestHandleAIChat_Refine`）；`npx vue-tsc --noEmit` 通过

- **`notify_user` 与 `send_email` 共用一条发信路径，邮件模板统一为信件式**：
  - 现象：`notify_user` 与 `send_email` 发出去的都是卡片式邮件（类型行 + 标题 + 灰底卡片 + 按钮），只有定时任务结果邮件（带 `JobName`）才走 AI 排版 + 信件式模板；同样是「发一条通知」，外观却分两套
  - 发信核心：`server/aitools.go` 抽出 `(*Server).sendEmail(ctx, subject, body, to, source)`——收件人预授权 → 发布 `user.notify` → 记 `notify.email` 审计；`execSendEmail` 与 `execNotifyUser` 都调它，`notify.email` 只有一个产生点，detail 新增 `source`（`send_email` / `notify_user`）供审计区分来源
  - `notify_user`：站内信与 `notify.inbox` 仍留在本工具（`send_email` 不写站内信），随后以「`to`＝本人邮箱」调发信核心；用户未配置邮箱时只写站内信，返回 `channels: inbox`，不再发布一条注定被跳过的空转事件
  - 模板统一（`notify/email.go`）：所有 `user.notify` 邮件都走 `email_letter.go` 的信件式模板；仅 `JobName` 非空时交给 AI 排版器，`notify_user` / `send_email` / 排版失败 / 未配置 AI 时正文用 `mdToHTML` 渲进同一模板，不额外产生 LLM 调用。模板新增 `Footer` 字段，非定时任务邮件页脚写「本邮件由 Workbench 自动发出…」
  - 问候名：`UserNotifyEvent` 增加 `UserName`，由工具上下文（`withToolContext` 已按 id 反查补齐）传入，`notify_user` / `send_email` 邮件同样显示「<名字>，你好！」
  - `task.due` / `task.reminder` 提醒邮件仍是卡片式模板，不在本次范围
  - 文档：`docs/02`（通知链路 / 结果邮件排版 / 留痕 / 排查表）、`docs/03`（事件分发图）、`docs/08`（`notify_user` 审计与模板）同步为新结论
  - 校验：新增 `TestNotifyUserSendsViaSendEmail`、`TestNotifyUserWithoutEmailSkipsMail`、`TestOnUserNotifyUsesEventRecipient`，改写 4 个模板断言；`go test -tags sqlite_fts5 ./internal/notify/ ./internal/server/ ./internal/schedule/` 通过

- **移动端首页 + 底部导航按 v2 原型重做（克制 / 系统原生）**：`frontend/prototype/mobile-ui-v2.html` 的 13 屏原型落到真实页面
  - `MobileLayout`：去掉极光背景层与居中悬浮 AI 球，底部导航改为平铺 5 项（首页/文件/AI/待办/我的）+ 顶部发丝线，高度含 `safe-area-inset-bottom`
  - `MHome`：问候改为 28px 大标题 + 组织副标题 + 铃铛；AI 入口由渐变 Hero 换成素卡（状态点 + 一句说明 + 主/次按钮）；快捷入口与最近文件改为系统分组列表（白卡、0.5px 分割线、32px 图标块、右侧类型徽标）
  - `MFiles`：标题居中、图标按钮去掉边框；面包屑下移到 13px；目录/文件改为分组卡片 + 发丝线，文件行右侧显示类型徽标
  - `MFileView`：顶栏加只读徽标；底部新增状态条（语言 · 行数 · 体积，取自 `FileViewer` 的 `meta` 事件），正文底色改为卡片白
  - `MTodo`：顶栏标题居中（17px）并改叫「待办」；去掉完成度渐变色环（计数已在分段控件里），分段改为 iOS 样式（灰轨道 + 白色滑块），任务行改为整块白卡 + 发丝线，去左侧色条与头像圆圈，优先级用浅色 pill，文件数改用文字
  - `MAI`：顶栏标题与模型行居中、右上历史/新对话；历史会话由左侧抽屉改为底部弹层（把手 + 15px 行 + 发丝线）；输入卡去掉毛玻璃与阴影，发送按钮改主色；用户气泡改主色底
  - Markdown 预览：去掉手机端「白卡 + 13px 压平标题」那套，改成与 PC 文档同构——h1 24px、h2 17px 带下边框、正文 15px/1.8、行内码/代码块 13px、表格 13.5px 且首列不折行；手机走单栏直接作用于 `.markdown-body`，平板双栏只补布局
  - 手机端表格不吸顶、首列不吸左：桌面靠 `.md-table-scroll` 的 `max-height: 70vh` + sticky 表头 / 首列做内部滚动；手机上冻结的表头占高、首列占宽，把内容挤成窄带。改为 `max-height: none` 整页纵向滚动、横向整表一起滚（`thead th` 与首列 `position: static`），首列的几层不透明遮罩底色改为透明，直接透出所在行的斑马纹 / hover
  - `MobileLayout` 补 `#fab-dock` 悬浮按钮区（fixed 右下角，压在底部导航 / 预览页底部状态条之上，`z-index: 10`），与桌面 `DefaultLayout` 同 id，Markdown 目录按钮在手机上可用
  - `MProfile`：补页面标题「我的」（居中）；用户卡去掉渐变与阴影改为素卡，头像改圆形强调色底、角色徽标改为浅底色；统计行用发丝线分隔；账户/组织改为标准分组卡；退出登录改为白卡红字
  - 令牌：移动端浅色底 `#f2f2f7`、主色 `#5856d6`；深色底 `#000`、卡片 `#1c1c1e`、主色 `#7d7aff`、发丝线 `rgba(84,84,88,.55)`，跟随系统
  - 预览页沉浸式：进入 `/m/file` 不显示底部导航（同时修掉「隐藏 5 项导航后误显示登录条」的 v-if/v-else 漏洞）；无扩展名文件类型徽标由 `FILE` 改 `TXT`
  - 截图比对：按 390×844 逐页验证首页 / 文件 / 预览 / AI / 待办 / 我的 / Markdown 文档；修掉文件页底栏错位、我的缺标题、待办标题左对齐、Markdown 排版口径与 PC 不一致
  - 校验：`vue-tsc`、`vite build` 通过

- **普通文本文件预览默认带行号（对齐 VS Code，不再裸 `<pre>` 展示原文）**：
  - 现象：`Makefile` / `LICENSE` / `.env` 这类无扩展名文件走的是 `<pre class="text-preview">`，只有原文、没有行号，长行直接横向溢出
  - 修复：`FileViewer.vue` 的文本兜底统一改为 `CodePreview`——无扩展名与未知扩展名文件也享受行号槽、折叠、复制、Wrap 开关；超大文件仍由组件内部降级（>512KB 或 >5000 行）
  - 顺带清理：`highlighter.ts` 里只为这条分支服务的 `isCodeExt` / `CODE_EXTS` 删除（已无消费者），`FileViewer` 的 `.text-preview` 样式删除
  - 行号槽对齐 VS Code：去掉行号与代码之间的竖分隔线（`border-right`），行号右留白 14px、代码左留白 14px，正文不再贴着分隔线
  - 校验：`vue-tsc`、`vite build` 通过

- **预览面板基础 UI 收口：一套 `pv-*` 操作按钮 + 文件信息进状态栏**：
  - 现象：JSON 是树视图 + `📋 Copy raw` / `{ } Raw view` 两个大药丸，XML 是另一套反色按钮，Markdown 有独立药丸行，音视频又有自己的顶栏；代码预览再单独占一行显示语言/行数/体积，和底部状态栏完全重复
  - 公共层：`style.css` 只保留 `.pv-btn` / `.pv-actions`（`.pv-toolbar` / `.pv-title` / `.pv-meta` / `.pv-spacer` 已删），桌面主题在 `desktop.css` 覆盖同一组类
  - 布局：预览区顶部的独立工具栏整行去掉；操作按钮（Copy / Collapse all / Expand all / Wrap / Tree view / Code view）用 `Teleport` 挂到面包屑行右侧 `#editor-actions`，移动端没有该容器时自动就地渲染成一条窄条
  - 状态栏：`语言 · N lines · UTF-8 … 体积`，行数与字节由 `FileViewer` 上报（文本分支按解码后内容算，媒体/二进制回落到 tab 记录的体积）
  - JSON / XML：默认代码视图（行号 + 高亮 + 折叠 + Wrap），树视图与代码视图互切；JSON 解析失败在操作区标注 `Invalid JSON` 并禁用树视图；XML 解析改为随 `text` 重新解析（原来只在 setup 跑一次）
  - Markdown：已分享等徽标并入面包屑操作区，删掉无数据来源的「AI 摘要已生成」；音视频去掉独立顶栏（名称/类型/体积在面包屑与状态栏）
  - 原型同步：`desktop-ui.html` / `desktop-ui-light.html` 面包屑加 `.crumb-actions`（Copy / Collapse all / Expand all / Wrap）、状态栏加 `211 lines`、Markdown 页移除文档内药丸行
  - 校验：`vue-tsc`、`vite build` 通过；本地实例实测 Go / JSON / Markdown 三种预览与移动端就地渲染，浅色深色都看过

- **关联任务从编辑器顶部横栏收进状态栏悬框**：
  - 现象：`关联任务 N | ＋ 挂到任务` 常驻占掉一条 40px 横栏，多数文件关联数为 0 时纯属浪费，且把预览内容整体下压
  - 改动：横栏删除，改为状态栏右侧的 `● 关联任务 N`（有任务时圆点高亮）；鼠标悬停即在上方弹出浮层（任务状态 / 标题 / 截止），移出后自动消失（不做点击钉住）；浮层右上角是「＋ 挂到任务」，点任务行仍跳 Todo 看板
  - 悬停细节：关闭留 140ms 缓冲、浮层底部用伪元素补上 8px 视觉空隙，鼠标从状态栏移进浮层不会中途消失（否则点不到里面的按钮）；浮层本体不裁剪，滚动交给内部列表，避免桥接条撑出一条多余的竖向滚动条
  - 切换文件自动收起悬框；分享访问页不显示该入口
  - 原型同步：`desktop-ui.html` / `desktop-ui-light.html` 状态栏加入 `关联任务 2` 与纯 CSS `:hover` 浮层
  - 校验：本地实例造两条关联任务实测悬停/点击/挂到任务入口，浮层定位与深色主题正常

- **配置统一用 `${VAR}` 引用环境变量（不再由代码硬编码环境变量名）**：
  - 加载：`config.Load` 解析 YAML 前先把文本里的 `${VAR}` / `${VAR:-默认值}` 展开一次（docker-compose 同款写法），只认 `${...}`，裸 `$` 与 `$VAR` 原样保留；未设置时用默认值，无默认值则空串
  - 收敛：`ApplyEnv` 整体删除（含 `main` 里的调用），程序不再直接读任何环境变量——`PORT` / `STATIC_DIR` / `DB_PATH` / `LOG_DIR` / `ALLOW_SYMLINK` / `ADMIN_SETUP_TOKEN` 也改为在 `config.yaml` 里写 `${VAR:-默认值}`
  - 基本能力：所有配置项（字符串、路径、端口、布尔、数组元素、`routes` 键值、MCP `url`/`headers`）都支持 `${...}`；支持 `${VAR:-${OTHER:-默认}}` 嵌套默认值（最多 8 层）；非字符串字段的占位符不加引号
  - 顺带修复：`mergeConfig` 漏合并 `server.allow_symlink` 与 `notify.email.password`——之前 YAML 里写 `allow_symlink: true` 会被静默忽略（只有环境变量生效）
  - SMTP：`notify.email` 新增 `password` 字段，配置写 `password: "${EMAIL_PASS}"`；未配置时仍回落到环境变量 `EMAIL_PASS`（兼容旧部署）
  - 取消 MCP 客户端的逐请求 `os.ExpandEnv`（已由配置层统一展开，避免二次展开把密钥里的 `$` 吃掉）
  - `config.yaml`：密钥、账号之外，把**部署地址与模型名**也改成引用——`site_url`、网关 `base_url`/`name`/`model`、`ai.embedding.base_url`/`model`/`judge_model`/`digest_model`、MCP `url`、SMTP `host`/`from_name`，都写成 `${VAR:-默认值}`，仓库配置保持开箱可跑而真实地址由部署侧注入
  - 本地 `.env`：仓库生成 `.env` 覆盖 `config.yaml` 引用的全部 31 个变量并加入 `.gitignore`；启动前手动 `set -a; source .env; set +a`，程序不自动读取（避免二进制悄悄改环境）
  - 校验：新增 `TestLoadExpandsEnvRefs`（展开、缺失为空、裸 `$` 保留）、`TestLoadEnvRefDefault`（默认值 + 环境变量优先）、`TestLoadEnvRefAnyField`（数字/布尔 + 嵌套默认值）；`go test ./internal/config/ ./internal/notify/ ./internal/mcpclient/` 通过

- **定时任务详情页与运行视图共用同一个编排流程图卡片**：两处原本各写一套——详情页是「JSON 文本框 + 下方可收起的 `def-graph` 预览」，运行视图是 `pipe-board` 卡片 + 右上角 JSON 切换，外观、高度、交互都不一致。
  - 抽出 `frontend/src/components/pipeline/PipelineBoard.vue`：头部固定「流程图」标题 + 右侧切换按钮（`查看 / 编辑 JSON` ⇄ `返回流程图`），主体在 `PipelineGraph` 与占满卡片的 JSON 文本域之间切换，JSON 模式下 uses 语法说明贴底
  - 接口：`v-model` 绑 Definition、`v-model:json` 绑当前是否 JSON 态、`steps` 可选（运行视图传运行结果叠加状态）、`@select` 透传节点点击；头部状态徽标（运行中 / N/M 步完成）经 `tools` 插槽注入，详情页不传即为空
  - 详情页：Definition 行换成 `<PipelineBoard v-model="form.definition" />`，删除 `showDefGraph` 开关与 `def-textarea` / `def-graph` 系列样式；卡片高度由 280px 统一为 360px（沿用 `desktop.css` 的 `.pipe-board` 规格）
  - 运行视图：改为 `<PipelineBoard v-model:json="showJson" :steps="runSteps" @select="onInspect">`，删掉视图内重复的 `pipe-board` / `pipe-board-head` / `pipe-tool` / `pipe-json` 样式
  - 校验：`vue-tsc --noEmit` 通过

- **定时任务详情页增加 DAG 预览**：`Definition` 编辑框下方直接渲染 `PipelineGraph`（默认展开、可收起），跟随 JSON 实时重绘；JSON 非法或没有步骤时组件内提示，不必先跑一次才能在运行视图看到流程图

- **所有需审批的 AI 工具都支持「本会话内允许」**：此前删除类工具（`delete_job`）与外部 MCP 工具标记 `AlwaysConfirm`，只能逐次确认
  - 后端：删除 `aiTool.AlwaysConfirm` 字段；`aiApprovalHub.create` 去掉 `rememberable` 参数，是否可记住只看对话有无会话 ID（`sessionKey != ""`）；`approval_request` 事件的 `rememberable` 改为 `scope != ""`；无会话 ID 的对话勾选放行仍降级为本次批准
  - 前端：`ToolCallList.vue` 按钮提示去掉「删除类工具不适用」，`api/ai.ts` 相关注释同步
  - 校验：删除 `TestAIToolAlwaysConfirm`；`TestAIApprovalHubSessionAllow` 改为断言 `delete_job` 可被放行；`CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/server/` 通过

- **工具结果上限 4 KB → 16 KB，`read_file` 改为按窗口分段读取**
  - 上限：`aiToolMaxResult` 由 `4 * 1024` 提到 `16 * 1024`（`internal/server/aitools.go`），`pipelineOutputBudget` 自动跟随为 15 KB；超限降级逻辑不变（数组字段只回前 N 条 + `total`/`returned`，其它形状回错误 + 前 16 KB 原文 + `remain`）
  - `read_file` 新增 `offset`（起始字节，默认 0）与 `limit`（默认/上限 12 KB），返回 `{path, size, offset, content, hasMore, nextOffset}`；文件本体 4 MB 硬拒删除，改为只读窗口（`ReadFile` 全文读改 `ReadAt`），大文件靠 `nextOffset` 续读
  - 窗口取 12 KB 而非 15 KB：给 JSON 包装与转义膨胀（换行、引号）留 4 KB 余量，否则窗口本身没超限、序列化后超限会被通用降级整条换成错误提示
  - 窗口尾部切断多字节字符时退到完整 rune 边界（`trimPartialRune`），`nextOffset` 指向该字符首字节，续读既不漏字也不出乱码；二进制粗判仍只看文件前 512 字节
  - 校验：新增 `TestReadFileWindow`（30 字节窗口首尾相接可还原全文、尾窗 end 落在文件尾）与 `TestReadFileWindowRuneBoundary`（4 字节窗口只回「中」且 end=3、续读拼回「文中文」）；`TestDegradeToolResultTruncatesLargestSlice` / `TestExecListAIJobsSummaryAndSingle` 夹具按新上限放大；`go build ./...`、`go test -tags sqlite_fts5 ./internal/...` 通过；`docs/02` §8.3 工具表、§8 限制说明、§9.4 结果长度、§12 限制总表同步

- **`write_file` 支持父目录缺失时自动创建**：AI 写 `/memory/黄金投资核心逻辑笔记.md` 这类首次使用的分类目录时，此前直接报 `parent directory not found`，只能先让用户手动建目录再重写
  - 新增 `(*Server).ensureUserDir`（`internal/server/pathfs.go`）：逐级 `Mkdir` 并在每层之前用 `EvalSymlinks` 确认当前层真实路径仍在用户根内——不能直接用 `MkdirAll`，那会顺着中间层的符号链接把目录建到沙箱外；已存在条目必须是目录（`AllowSymlink` 关闭时不穿链接），`../` 与绝对路径逃逸仍由 `validateEntryName` + `safeJoin` 拒绝
  - `execWriteFile` 的「父目录必须已存在」判定换成 `ensureUserDir`，写成功后返回的 `path` 与覆盖判定（`overwritten`）不变；工具 schema 与 `docs/02` §8.3 的「父目录必须已存在」改为「不存在会自动创建」
  - 范围：只改 AI 写工具；HTTP 侧 `POST /api/mkdir`、上传仍要求父目录已存在（前端有建目录入口，语义保持单层）
  - 校验：新增 `TestExecWriteFileCreatesParentDirs`（建 `/memory/*.md` 后文件真实落盘在用户根下、`/../../etc/x.md` 仍被拒）；`go build ./...`、`go test -count=1 -tags sqlite_fts5 ./internal/...` 通过

### Fixed

- **`run.json` 的步骤是转义字符串而不是结构化字段**：`jobRunFileRun.Steps` 原为 `string`，回填时直接塞了库里的 `steps_summary`（本身就是 JSON 文本），于是整段明细被二次转义成一个超长字符串，`output` 反而只剩「## 执行步骤」的骨架
  - 改为 `steps []slimStep`：每步只留 `id`/`uses`/`status`/`durationMs`/`attempt(s)`，`output`/`reasoning`/`log` 不重复进 `run.json`（明细在同目录 `steps.json`）
  - 执行结束时由 `writeRunArtifact` 用 `slimSteps(res.Steps)` 填充；`stepsSummary` 字段彻底移除
  - 存量 65 个 `run.json` 用 `scripts/normalize-run-json.py` 规范化：解析旧字符串 → 明细写 `steps.json` → `run.json` 换成骨架数组 → 旧 `output` 若是骨架则提升为该步真实正文（57 个转换、8 个本就无该字段、0 失败）
  - 校验：`TestRenderJobRunJSONStructure`（steps 是数组、无 `stepsSummary`、明细不重复）、`TestParseJobRunJSONToleratesLegacy`（旧文件仍可读）

### Changed

- **邮箱成为用户唯一键且必填**
  - 迁移 `000023_users_email_key`：现有邮箱统一小写去空格；空邮箱回填 `<name>@workbench.local`（本地 `admin` 已回填，可在设置里改）；建唯一索引 `idx_users_email`
  - `db.CheckEmail`：必填 + 格式校验（单个 `@`、域名含点、无空白），`NormalizeEmail` 统一小写；`ErrEmailRequired/ErrEmailInvalid/ErrEmailTaken`
  - `CreateUser` / `UpdateUserEmailByID` 强制校验并查重（`EmailTaken` 支持排除自己）；清空邮箱现在会被拒绝
  - 登录改为**只认邮箱**（`POST /api/login {email, password}`，大小写不敏感，不再需要 `orgId`）；`/api/set-password` 同样以邮箱定位账号，首次初始化新增 `email` 与可选 `name`（缺省取邮箱前缀）
  - `UpsertUser` 保留给种子/测试，内部派生 `<name>@seed.local`；生产初始化走新增的 `UpsertUserWithEmail`
  - 管理端：创建用户必填邮箱；改邮箱不能清空；冲突分别返回 `email already used`
  - 前端：登录表单改「邮箱」+ `type=email`；`authApi.login(email, password)`
  - 校验：`TestHandler_Login` / `TestHandler_LoginWithoutOrg` / `TestHandler_SetPassword_*` / `TestHandler_AdminCreateUser` / `TestHandler_AdminUpdateUser` 同步；删除已不可能出现的「无邮箱跳过邮件」用例

### Added

- **任务邮件抄送：直接在 users 表里选人**
  - `jobs.notify_json` 增加 `cc: [userID…]`（与 `email` 同结构），不新增关系表——抄送对象就是同组织的真实用户
  - 保存时校验：去重、排除本人、最多 10 人、必须同组织（`validateJobCC` + `db.CountOrgUsers`）
  - 投递时 `jobCCUsers` 解析：同组织 + 有邮箱才发；没邮箱的进审计 `cc.skipped`，不阻塞主收件人
  - 邮件：`schedule.UserNotifyEvent.CC` → `EmailNotifier.send(..., cc)`，逐个 `RCPT TO` + `Cc:` 头（仅定时任务结果邮件带，任务到期/提醒邮件仍只发本人）
  - 站内信：抄送对象各收一条 `抄送 · <任务名>` 的副本（`source=job_run`，可追溯）
  - 界面：`/jobs` 表单新增「邮件抄送」选择器（同组织用户，无邮箱的置灰），`PUT` 时随 `notify` 一起提交；用户目录接口 `GET /api/users/directory` 只回 id / 名字 / 是否有邮箱
  - 校验：`TestValidateJobCC`（同组织/本人/跨组织/超量）、`TestJobCCResolution`（有邮箱解析、无邮箱跳过）、`TestBuildMailCC`（Cc 头有无）、`TestCCInboxSubject`

- **任务定义的「能力别名」：`files` / `web_search` / `sandbox`**
  - 起因：MCP 工具名随部署变化（`mcp_exa-websearch_web_search_exa`、`mcp_tavily_*`），沙箱开关与否也影响 `run_code` 是否存在；模板里写死具体名字换机器就失效
  - `Server.expandToolAliases`：`files` → `read_file`/`write_file`/`search_files`/`list_dir`；`sandbox` → `run_code`（沙箱未启用则展开为空）；`web_search` → 所有 `mcp_*` 且名字含 `search` 的工具；其余名字原样保留（未知名仍由校验报 `unknown tool`）
  - 展开点：`validateAIJobDefinition`（工具白名单与 allowWrite）、`runLLMStep`（注入给模型的工具表）、`defHasWrite`（写副作用判定，别名含写工具时任务不自动重试）、`checkToolAllowWrite`（allowWrite 里的别名同样展开）
  - 观察型模板改用别名：`tools: [recall, query_activity, remember, files, web_search, sandbox]`、`allowWrite: [files, web_search, sandbox]`、`maxRounds: 8`；prompt 说明「需要外部信息用 web_search 核实、需要计算用 sandbox、结论要留档用 write_file」
  - 校验：`TestExpandToolAliases`（四类展开、不误带非检索 MCP、沙箱开关影响、去重与未知名保留）、`TestDefinitionWithToolAliases`（别名过校验、`files` 能授权 `write_file`、无 allowWrite 时拒绝）、`TestDefHasWriteWithAliases`（`files` 视为写）

### Changed

- **回退「过程数据文件化」：正文回到数据库，`/.agent` 目录不再使用**
  - 对话：重建 `ai_session_messages`（迁移 `000023`），从 `/.agent/sessions/*.json` 导回 **158 条消息**；`/api/ai/sessions` 回到「库里读正文、库里写正文」，文件写入与删除逻辑全部移除
  - 任务执行：`job_runs.output` 恢复写入与读取（4KB 截断），从 64 个 `run.json` 导回正文；不再写 `run.json` / `steps.json` / `job.json`
  - 编排明细：`pipeline_runs.steps` 恢复完整步骤（从 `steps.json` 导回 1 条，其余 37 条本就是全量），删除 `payload_path` 与读取合并逻辑
  - 记忆：回到 `job_state`（`update_state` 工具 + 执行前注入），观察型模板改回 `query_activity` + `update_state`，去掉 `read_file` / `write_file` 与 `context.memory`
  - 站内信落点回到 `/jobs?id=N`，回复不再带记忆文件；RAG 恢复「隐藏目录一律跳过」，去掉 `.agent` 例外与 `/runs/` 载荷判断
  - 删除的模块：`agentdir.go`、`aisession_files.go`、`aisession_store.go`、`aijob_artifacts.go`、`jobrun_file.go`、`pipeline_payload.go`、`session_sync.go` 及对应测试；`-sync-sessions` / `-sync-job-runs` 开关一并移除
  - 库结构：`jobs` / `job_runs` / `pipeline_runs` / `ai_sessions` 删掉 `file_id`、`artifact_path`、`payload_path`；`schema_migrations` 回到 23
  - 磁盘：`preview/cm/.agent`、`preview/cm/yiiewang/.agent` 已删除（共 4.3 MB / 141 个文件），数据先导回库再删
  - 校验：`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 与 `pnpm build` 全绿；抽查会话 12 个、消息 158 条、任务执行正文 64 条、编排 92 条均在库

- **`.agent` 目录完整重构：按对象组织 + 统一 12 位 file_id**
  - 结构：`jobs/<jobFileID>/{job.json, memory.md, runs/<runFileID>/{run.json, steps.json}}`、`pipelines/<fileID>.json`（仅独立编排）、`sessions/<fileID>.json`；一次执行的“结果 + 每步明细”进同一目录，不再分居 `jobs/` 与 `pipelines/` 两棵树
  - id 统一：`jobs` / `job_runs` / `pipeline_runs` 各加 `file_id`（迁移 `000025`，12 位 base32，`file_id <> ''` 的部分唯一索引）；会话 16 位统一成 12 位；主键不变（整数/UUID 仍是内部键，只用于文件名的是 `file_id`）
  - 域：个人任务 `<org>/<user>/.agent`、公共任务 `<org>/.agent`（取消 `_global`）；任务已删的孤儿执行落 `jobs/_orphan/<runFileID>/`
  - 新增 `job.json`（定义快照，执行后刷新，标注“以库为准”）与 `.agent/README.md`（首次写入时生成的一次性自述）
  - 执行结束写 `run.json`；编排过程写 `runs/<runFileID>/steps.json`（任务内）/ `pipelines/<fileID>.json`（独立编排）；读取仍走库里的 `artifact_path` / `payload_path`
  - 数据搬迁一次性完成：`scripts/migrate-agent-layout.py`、`scripts/migrate-run-artifacts.py`；本地 `moved=55/pruned=4` + `moved=12/skipped=46`，最终 65 个 `run.json`、10 个会话、6 个 `job.json`，`_global` 已删除
  - 顺带修正公共任务数据：`jobs.org_id = 0`（每日工作总结）改为所属机构，否则产物无处归属
  - 校验：`TestAgentLayout`（路径与 12 位命名）、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`、`TestJobRunArtifactWriteAndHydrate` / `TestJobRunArtifactGlobalRoot`（机构域读取）；`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 全绿

- **沙箱镜像改用 Docker Hub 命名空间前缀**：`workbench-sandbox:latest` → `cloaks/workbench-sandbox:latest`，便于推送到个人仓库与他人区分。同步 `Makefile`（`SANDBOX_IMAGE`）、`config.yaml` 默认值、`internal/config` 默认值、`.env`、README 与 `aicode_test.go` 断言；本地已 `docker tag` 好新名，`make sandbox-image` 会直接构建该名
- **预置任务「每日工作总结」补邮件投递**（迁移 `000018_global_daily_summary_email`）：全局任务 id=6 原定义只有单个 `llm` 步，结果只写站内信；迁移幂等地追加 `tool/send_email` 步（`needs: ["run"]`、`body: {{ steps.run.output }}`、主题固定「每日工作总结」），并同时写 `jobs.allow_write` 列与 `definition.allowWrite`——`buildAIJobDefinition` 以列为运行时权威，列侧缺 `send_email` 会被 `checkToolAllowWrite` 直接拒掉
  - 守卫条件为「`user_id IS NULL` 且仍是单 `llm` 步」才改写，已手工加过 `send_email` 的库跳过；down 用 `json_remove` 摘掉该步与两处预授权，回到只发站内信
  - 主题不用 `{{run.date}}`：`expandJobParams` 只在 `target.params` 非空时执行，无 params 的任务里占位符会原样输出
  - 校验：临时库演练 up（步数 1→2、`allow_write` 落 `["send_email"]`）、重复执行幂等（步数仍 2）、down 回退（2→1、`allow_write` 回 `[]`）；`go test -tags sqlite_fts5 ./internal/db/` 通过

### Removed

- **清理废弃代码**（重构后留下的零引用实现与一次性脚本）
  - `db.MarkAIJobRun`：旧版执行历史包装，零调用（`MarkAIJobRunDetail` 才是入口）
  - `jobs.kind` 列 + `AIJobSpec.Kind`：从未读写的死字段；迁移 `000026_drop_jobs_kind` 用「重建表 + 改名」删除（兼容 SQLite < 3.35），重建时补回 `idx_jobs_owner` 与 `idx_jobs_file_id`
  - 一次性数据迁移脚本 `scripts/migrate-agent-layout.py`、`migrate-run-artifacts.py`、`normalize-run-json.py`：目标布局已不存在，且都已执行完毕（迁移过程记在本文件与 `docs/03` 里）
  - 前端零引用导出：`api/scheduleTriggers.ts`（整文件删除）、`listPipelineRuns`、`listAIRuns`、`fetchUserInfo`、`setPassword`、`restoreAuth`、`STORAGE_KEY_SHARE_PWD`、`base64ToText`、`escapeAttr`、`isPopstateNavigating`、`weekdayDateOf`
  - 校验：`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 全绿；`pnpm build` 全绿（TS 严格模式会直接报未使用 import，删完顺手清了一个）

- **删除服务端专用的 `interest_scan` 路径**（与「观察型 job」重复，保留 job）：删 `internal/server/aiinterest.go`、`internal/db/interest.go` 及测试，`server.go` 里的 cron 装配、`config.schedule.interest_scan_cron`、`.env` 的 `AI_INTEREST_CRON`、README 的配置样例与特性条目、`config.yaml` 的注释一并移除。同一件事现在只有一条实现：用户在 `/jobs` 里用「观察型」模板建任务（可改 prompt、看历史、暂停、调预算），而不是由服务端代码另开一条路径
- **回收「研究任务 / AI 管家」的功能化设计**（把一种 agent 用法做成了产品模块，已全部撤掉）：`jobs.kind`（research/concierge 标签）、`research_topics` 表（迁移 `000017_drop_research` 把 `goal/state/best/iteration/status` 回填进 `job_state` 后删表）、`/research` 路由与页面、`ResearchSidebar`、活动栏「研究」入口、首页卡片、`/api/research*` 三个端点、`get_research` / `update_research` / `create_research_job` 三个专用工具、pipeline 的 `with.researchId` 注入与 `triggerJob` 的研究跳过门禁、五屏原型 `docs/prototype/concierge-flows.html`；设计稿 `09` 改写为《AI Agent 能力设计》——一个执行体、四类原语（感知/计算/写/记忆）、三种 prompt 姿势，并写明判据：需要新表/页面/路由的是功能，只新增工具或字段的才是能力

### Fixed

- **编辑弹窗头部右上角三处不一致**（截图：「待办」青色徽章 + 纯文字「×」紧挨着）
  - 状态徽章在模板里写死 `pill cool`：待办显示为青色，已完成同样青色，与列表卡片（已完成用 `pill ok` 绿）和看板列头（待办灰 / 进行中橙 / 已完成绿）语义对不上 → 新增 `statusPill()`：待办中性、进行中 `cool`、已完成 `ok`
  - 关闭按钮是 17px 文字「×」装进 26px 方框，字重与居中都不稳，也与其他弹窗（文件选择等统一为 15px SVG 图标 + 30px 圆角按钮）不是一套 → 改为同一套 14px SVG 关闭图标（`stroke-width: 2`，26px 圆角按钮）
  - 徽章 21px 高 / 11px 圆角、关闭按钮 26px 高 / 7px 圆角，同一行高度与圆角都对不齐 → 弹窗头部徽章提升到 26px 高 / 13px 圆角（`.pill` 全局仍是 21px，只覆盖 `:has(.tdlg) .modal-header`），并删掉原先用于补偿的 `margin-top: 2px`
  - 校验：`vue-tsc --noEmit` 通过

- **编辑弹窗「责任人」下拉与同一行的「标签 · 日历」输入框尺寸不一**（截图：左侧 select 28px 高 / 7px 圆角 / 10.5px 字号，右侧 input 30px 高 / 4px 圆角 / 13px 字号，并排时一矮一高、圆角一圆一方）
  - 根因：`todo.css` 的旧规则给 input 多带一个 `:not(.el-range-input)`，特异性高于 `desktop.css` 的桌面规格（`.tdlg .form-field input:not(...)/select` → 28px / 7px / 10.5px），于是 input 停留在旧规格、select 走到新规格，两套尺寸同屏并存
  - 修复：`desktop.css` 该选择器补齐同一个 `:not(.el-range-input)`，特异性等价后靠加载顺序（desktop.css 最后引入）稳定取胜；输入框与下拉统一为 28px 高 / 7px 圆角 / 10.5px 字号，与同弹窗 el-input（`min-height: 28px`）基准一致
  - 校验：CSS 改动，`read_lints` 无告警

- **编辑弹窗「时间 · 重复」卡片内的控件规格与弹窗外其他表单不一致**（截图：提前量 chips 偏大、天数输入框撑满整行且原生上下箭头巨大、「自定义」前缀被挤成一字一行、原生 time 控件字号明显大于其他字段）
  - 根因：`.tdlg .form-field input:not(...)/select` 用两级 `:not()` 堆高了优先级，把卡片内定宽规则（`.td-lead-input{width:64px}`、`.td-repeat-interval{max-width:72px}`）压掉，`width:100%` 生效后输入框拉满；`td-lead-chip` 另写了一套 padding/圆角，和「提醒」presets 不是同一规格；`.td-lead-custom` 的 flex 允许前缀压缩，「自定义」三字被折成竖排
  - 修复：提前量 chips 与「提醒」presets 统一为 24px 高 / 7px 圆角 / 10px 字号（同一套底色与选中态）；天数框固定 64px 并隐藏原生 spinner；前缀 `flex: none` + `nowrap`；频率行间隔框 64px、单位框弹性、模式框 92px 均显式给 width 与 flex；卡片内 `input/select` 兜底 28px / 10.5px / 7px 圆角；time 控件内部文本与取色器按钮对齐表单字号
  - 校验：`vue-tsc --noEmit` 与 `vite build` 通过

- **审计日志「分类」列出现「未分类」**（截图：定时任务「任务结束」、AI 工具「邮件投递」两行分类为空）
  - 根因：分类列渲染的是写库时的 `audit_logs.category`，前端 `categoryLabel()` 只在空串时回落「未分类」；`audit.go` 的中间件与 `auditAIChat`/`auditToolCall` 等写入点都显式赋了 category，但 4 个非 HTTP 写入点漏传，落库即为空串
  - 补赋值：`aijob_exec.go` 的 `job.run.start`、`aijob_trigger.go` 的 `job.run.finish` → `job`；`aitools.go` 的 `notify.inbox`、`notify.email` → `system`（复用既有 8 个分类码值，前端映射与筛选选项无需改动）
  - 范围说明：只修今后写入的审计；历史行仍为空串，不做数据回填（如需重写历史分类需另跑一次 UPDATE）
  - 校验：`go build ./...`、`go vet ./internal/server` 通过

- **平板宽度下 Todo 顶栏的视图分段被压成「一字一行」**（截图：内容区 ~540–610px 时「四象限/看板/日历」竖排成三列）
  - 根因：`.page-head` 不换行，flex 收缩按基准宽度等比分配，三条中文标签的 min-content 只有一个字符宽，于是分段控件被压窄后逐字折行；`.td-seg` 本身也没有禁止收缩
  - 修复：`.td-seg` 加 `flex: none`、按钮加 `white-space: nowrap`，分段控件不再参与压缩；`PageTopbar` 把槽位包进 `.acts` 操作组（`margin-left: auto` + 组内可换行），`.page-head` 允许整行换行（`flex-wrap: wrap` + `row-gap`）
  - 效果：1024×768（侧栏 240）恢复单行、副标题完整显示；侧栏拉宽或更窄的平板（910）时操作组整体换到第二行右对齐，不再压字或裁掉按钮
  - 校验：用 `desktop.css` + 真实顶栏 DOM 做 1024/960/910/880 四档截图对照，`vue-tsc --noEmit` 通过

- **移动端打开带标题的 Markdown 文档，每次滚动都抛 `nextSibling` / `__vnode` 为 null**：
  - 现象：`/m/file` 预览多标题文档时控制台先报 `Failed to locate Teleport target with selector "#fab-dock"`，随后大纲更新与每次 scroll 各抛一次 `TypeError`，刷屏
  - 根因：`FileViewer` 写死 `toc`，窄屏走单栏分支渲染 `MarkdownToc` 的默认 `fab` 形态，经 `<Teleport to="#fab-dock">` 挂到全局悬浮区；而 `#fab-dock` 只在桌面 `DefaultLayout` 里，`MobileLayout` 没有。目标缺失时 Vue 只告警不挂载子节点，之后每次 patch 这批未挂载节点都抛错
  - 修复：`MobileLayout` 补 `#fab-dock` 容器（定位见 Changed），手机上 Markdown 目录按钮恢复可用：点开为 280px 面板，点标题定位后自动收起
  - 校验：390×844 下打开 5 标题 + 宽表格文档，连续滚动 8 次控制台 0 条 warn/error；`vue-tsc`、`vite build` 通过

- **`send_email` 覆盖收件人实际不生效（邮件仍投给本人邮箱）**：
  - 现象：`allowWrite` 里有 `email:<地址>` 时调用 `send_email` 指定 `to`，工具返回与审计都记的是该地址，但订阅者仍按事件 `userID` 查本人邮箱投递——本人无邮箱时直接跳过，指定收件人收不到
  - 根因：`execSendEmail` 只把 `to` 写进返回值与审计，`schedule.UserNotifyEvent` 没有收件人字段，`EmailNotifier.onUserNotify` 一律 `GetUserEmail(ev.UserID)`
  - 修复：`UserNotifyEvent` 新增 `To`，发信核心填入实际收件人，`onUserNotify` 优先用 `ev.To`，为空才查库；`TestOnUserNotifyUsesEventRecipient` 用 nil `db` 断言收件人来自事件（查库会 panic）

- **编排运行视图「查看 / 编辑 JSON」文本域被压成一行高**：
  - **现象**：运行视图切到 JSON 后，Definition 文本域只有约 30px 高，只露出首行 `{`
  - **原因**：`desktop.css` 的 `.d-shell .form-input { height: 30px }` 同时命中 `textarea.form-input`，`rows` 失效
  - **修复**：补 `.d-shell textarea.form-input { height: auto; }`，文本域高度交还 `rows`（详情编辑页 Definition 同样受益）；运行视图 `.pipe-json` 改为纵向 flex 撑满流程图卡片，JSON 文本域 `flex: 1` 占满剩余高度（`resize: none`，内容超长内部滚动），提示文字贴底，不再留大片空白

- **侧栏/标签页里 Go 文件等图标不显示（SVG 被当成 `application/octet-stream` 下发）**：
  - **现象**：文件树里 `.go` 行图标位置整片空白，文件夹、Makefile（通用文本）却有图标
  - **根因**：`internal/server/static.go` 的 `mimeTypeByExt` 只映射 html/css/js/字体，`.svg` 落到 `application/octet-stream`。浏览器只在 MIME 为 `image/svg+xml` 时把 SVG 当图片渲染，`background-image` 静默失败
  - **为何只有部分图标中招**：Vite 默认把 <4KB 的资源内联成 data URI（文件夹、Markdown、HTML、YAML、通用文本都走的这条），只有 `go.svg`（8.5KB）被单独发出成 `/assets/go-<hash>.svg`，要求网络加载
  - **修复**：`mimeTypeByExt` 补 `.svg` → `image/svg+xml`，顺带补 `.png`/`.jpg`/`.jpeg`/`.gif`/`.webp`/`.ico`；新增 `TestMimeTypeByExtUIImages`
  - 校验：本地起服务 `curl -I /assets/go-*.svg` 返回 `200 image/svg+xml`；测试通过

### Removed

- **清理废弃代码**（重构后留下的零引用实现与一次性脚本）
  - `db.MarkAIJobRun`：旧版执行历史包装，零调用（`MarkAIJobRunDetail` 才是入口）
  - `jobs.kind` 列 + `AIJobSpec.Kind`：从未读写的死字段；迁移 `000026_drop_jobs_kind` 用「重建表 + 改名」删除（兼容 SQLite < 3.35），重建时补回 `idx_jobs_owner` 与 `idx_jobs_file_id`
  - 一次性数据迁移脚本 `scripts/migrate-agent-layout.py`、`migrate-run-artifacts.py`、`normalize-run-json.py`：目标布局已不存在，且都已执行完毕（迁移过程记在本文件与 `docs/03` 里）
  - 前端零引用导出：`api/scheduleTriggers.ts`（整文件删除）、`listPipelineRuns`、`listAIRuns`、`fetchUserInfo`、`setPassword`、`restoreAuth`、`STORAGE_KEY_SHARE_PWD`、`base64ToText`、`escapeAttr`、`isPopstateNavigating`、`weekdayDateOf`
  - 校验：`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 全绿；`pnpm build` 全绿（TS 严格模式会直接报未使用 import，删完顺手清了一个）

- **删除两个被取代的原型文件**：
  - `docs/notify-email-prototype.svg`：静态矢量版停留在「卡片式 vs 信件式对照 / 不建议封装」的旧立论，与现行「一条发信路径、一个模板」相反，留着只会误导
  - `docs/email-template-preview.html`：信件式模板的旧样张，外观已由 `docs/notify-email-prototype.html`（含结构标注与真实效果切换）覆盖；`docs/03` 此前已按「预览已移除」记述，本次让文件与记述一致
  - `docs/notify-email-prototype.html` 同步改为「已实现」表述：去掉待确认清单与旧版脚注，③ 段改为四条实现记录；页脚依据改指向代码与章节号（不再用易漂移的行号）

### Security

- **提交历史脱敏（作者/提交者邮箱）**：全部 118 个提交的 author/committer 都是公司邮箱，公开仓库可直接看到。用 `git filter-repo --email-callback` 统一改成 `yiiewang@qq.com`，所有提交与 `v1.1.x`–`v1.4.x` 标签哈希再次变化并强推；仓库本地 `user.email` 同步改为该地址（全局配置仍指向公司邮箱，是否改由你决定）
- 复核：从远端重新镜像克隆后，`git log --all --format='%ae|%ce'` 只剩 `yiiewang@qq.com`，历史 diff 中 `tencent.com` 命中数为 0

## [1.4.2] - 2026-12-02

### Fixed

- **`run.json` 的步骤是转义字符串而不是结构化字段**：`jobRunFileRun.Steps` 原为 `string`，回填时直接塞了库里的 `steps_summary`（本身就是 JSON 文本），于是整段明细被二次转义成一个超长字符串，`output` 反而只剩「## 执行步骤」的骨架
  - 改为 `steps []slimStep`：每步只留 `id`/`uses`/`status`/`durationMs`/`attempt(s)`，`output`/`reasoning`/`log` 不重复进 `run.json`（明细在同目录 `steps.json`）
  - 执行结束时由 `writeRunArtifact` 用 `slimSteps(res.Steps)` 填充；`stepsSummary` 字段彻底移除
  - 存量 65 个 `run.json` 用 `scripts/normalize-run-json.py` 规范化：解析旧字符串 → 明细写 `steps.json` → `run.json` 换成骨架数组 → 旧 `output` 若是骨架则提升为该步真实正文（57 个转换、8 个本就无该字段、0 失败）
  - 校验：`TestRenderJobRunJSONStructure`（steps 是数组、无 `stepsSummary`、明细不重复）、`TestParseJobRunJSONToleratesLegacy`（旧文件仍可读）

### Changed

- **邮箱成为用户唯一键且必填**
  - 迁移 `000023_users_email_key`：现有邮箱统一小写去空格；空邮箱回填 `<name>@workbench.local`（本地 `admin` 已回填，可在设置里改）；建唯一索引 `idx_users_email`
  - `db.CheckEmail`：必填 + 格式校验（单个 `@`、域名含点、无空白），`NormalizeEmail` 统一小写；`ErrEmailRequired/ErrEmailInvalid/ErrEmailTaken`
  - `CreateUser` / `UpdateUserEmailByID` 强制校验并查重（`EmailTaken` 支持排除自己）；清空邮箱现在会被拒绝
  - 登录改为**只认邮箱**（`POST /api/login {email, password}`，大小写不敏感，不再需要 `orgId`）；`/api/set-password` 同样以邮箱定位账号，首次初始化新增 `email` 与可选 `name`（缺省取邮箱前缀）
  - `UpsertUser` 保留给种子/测试，内部派生 `<name>@seed.local`；生产初始化走新增的 `UpsertUserWithEmail`
  - 管理端：创建用户必填邮箱；改邮箱不能清空；冲突分别返回 `email already used`
  - 前端：登录表单改「邮箱」+ `type=email`；`authApi.login(email, password)`
  - 校验：`TestHandler_Login` / `TestHandler_LoginWithoutOrg` / `TestHandler_SetPassword_*` / `TestHandler_AdminCreateUser` / `TestHandler_AdminUpdateUser` 同步；删除已不可能出现的「无邮箱跳过邮件」用例

### Added

- **任务邮件抄送：直接在 users 表里选人**
  - `jobs.notify_json` 增加 `cc: [userID…]`（与 `email` 同结构），不新增关系表——抄送对象就是同组织的真实用户
  - 保存时校验：去重、排除本人、最多 10 人、必须同组织（`validateJobCC` + `db.CountOrgUsers`）
  - 投递时 `jobCCUsers` 解析：同组织 + 有邮箱才发；没邮箱的进审计 `cc.skipped`，不阻塞主收件人
  - 邮件：`schedule.UserNotifyEvent.CC` → `EmailNotifier.send(..., cc)`，逐个 `RCPT TO` + `Cc:` 头（仅定时任务结果邮件带，任务到期/提醒邮件仍只发本人）
  - 站内信：抄送对象各收一条 `抄送 · <任务名>` 的副本（`source=job_run`，可追溯）
  - 界面：`/jobs` 表单新增「邮件抄送」选择器（同组织用户，无邮箱的置灰），`PUT` 时随 `notify` 一起提交；用户目录接口 `GET /api/users/directory` 只回 id / 名字 / 是否有邮箱
  - 校验：`TestValidateJobCC`（同组织/本人/跨组织/超量）、`TestJobCCResolution`（有邮箱解析、无邮箱跳过）、`TestBuildMailCC`（Cc 头有无）、`TestCCInboxSubject`

- **任务定义的「能力别名」：`files` / `web_search` / `sandbox`**
  - 起因：MCP 工具名随部署变化（`mcp_exa-websearch_web_search_exa`、`mcp_tavily_*`），沙箱开关与否也影响 `run_code` 是否存在；模板里写死具体名字换机器就失效
  - `Server.expandToolAliases`：`files` → `read_file`/`write_file`/`search_files`/`list_dir`；`sandbox` → `run_code`（沙箱未启用则展开为空）；`web_search` → 所有 `mcp_*` 且名字含 `search` 的工具；其余名字原样保留（未知名仍由校验报 `unknown tool`）
  - 展开点：`validateAIJobDefinition`（工具白名单与 allowWrite）、`runLLMStep`（注入给模型的工具表）、`defHasWrite`（写副作用判定，别名含写工具时任务不自动重试）、`checkToolAllowWrite`（allowWrite 里的别名同样展开）
  - 观察型模板改用别名：`tools: [recall, query_activity, remember, files, web_search, sandbox]`、`allowWrite: [files, web_search, sandbox]`、`maxRounds: 8`；prompt 说明「需要外部信息用 web_search 核实、需要计算用 sandbox、结论要留档用 write_file」
  - 校验：`TestExpandToolAliases`（四类展开、不误带非检索 MCP、沙箱开关影响、去重与未知名保留）、`TestDefinitionWithToolAliases`（别名过校验、`files` 能授权 `write_file`、无 allowWrite 时拒绝）、`TestDefHasWriteWithAliases`（`files` 视为写）

### Changed

- **回退「过程数据文件化」：正文回到数据库，`/.agent` 目录不再使用**
  - 对话：重建 `ai_session_messages`（迁移 `000023`），从 `/.agent/sessions/*.json` 导回 **158 条消息**；`/api/ai/sessions` 回到「库里读正文、库里写正文」，文件写入与删除逻辑全部移除
  - 任务执行：`job_runs.output` 恢复写入与读取（4KB 截断），从 64 个 `run.json` 导回正文；不再写 `run.json` / `steps.json` / `job.json`
  - 编排明细：`pipeline_runs.steps` 恢复完整步骤（从 `steps.json` 导回 1 条，其余 37 条本就是全量），删除 `payload_path` 与读取合并逻辑
  - 记忆：回到 `job_state`（`update_state` 工具 + 执行前注入），观察型模板改回 `query_activity` + `update_state`，去掉 `read_file` / `write_file` 与 `context.memory`
  - 站内信落点回到 `/jobs?id=N`，回复不再带记忆文件；RAG 恢复「隐藏目录一律跳过」，去掉 `.agent` 例外与 `/runs/` 载荷判断
  - 删除的模块：`agentdir.go`、`aisession_files.go`、`aisession_store.go`、`aijob_artifacts.go`、`jobrun_file.go`、`pipeline_payload.go`、`session_sync.go` 及对应测试；`-sync-sessions` / `-sync-job-runs` 开关一并移除
  - 库结构：`jobs` / `job_runs` / `pipeline_runs` / `ai_sessions` 删掉 `file_id`、`artifact_path`、`payload_path`；`schema_migrations` 回到 23
  - 磁盘：`preview/cm/.agent`、`preview/cm/yiiewang/.agent` 已删除（共 4.3 MB / 141 个文件），数据先导回库再删
  - 校验：`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 与 `pnpm build` 全绿；抽查会话 12 个、消息 158 条、任务执行正文 64 条、编排 92 条均在库

- **`.agent` 目录完整重构：按对象组织 + 统一 12 位 file_id**
  - 结构：`jobs/<jobFileID>/{job.json, memory.md, runs/<runFileID>/{run.json, steps.json}}`、`pipelines/<fileID>.json`（仅独立编排）、`sessions/<fileID>.json`；一次执行的“结果 + 每步明细”进同一目录，不再分居 `jobs/` 与 `pipelines/` 两棵树
  - id 统一：`jobs` / `job_runs` / `pipeline_runs` 各加 `file_id`（迁移 `000025`，12 位 base32，`file_id <> ''` 的部分唯一索引）；会话 16 位统一成 12 位；主键不变（整数/UUID 仍是内部键，只用于文件名的是 `file_id`）
  - 域：个人任务 `<org>/<user>/.agent`、公共任务 `<org>/.agent`（取消 `_global`）；任务已删的孤儿执行落 `jobs/_orphan/<runFileID>/`
  - 新增 `job.json`（定义快照，执行后刷新，标注“以库为准”）与 `.agent/README.md`（首次写入时生成的一次性自述）
  - 执行结束写 `run.json`；编排过程写 `runs/<runFileID>/steps.json`（任务内）/ `pipelines/<fileID>.json`（独立编排）；读取仍走库里的 `artifact_path` / `payload_path`
  - 数据搬迁一次性完成：`scripts/migrate-agent-layout.py`、`scripts/migrate-run-artifacts.py`；本地 `moved=55/pruned=4` + `moved=12/skipped=46`，最终 65 个 `run.json`、10 个会话、6 个 `job.json`，`_global` 已删除
  - 顺带修正公共任务数据：`jobs.org_id = 0`（每日工作总结）改为所属机构，否则产物无处归属
  - 校验：`TestAgentLayout`（路径与 12 位命名）、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`、`TestJobRunArtifactWriteAndHydrate` / `TestJobRunArtifactGlobalRoot`（机构域读取）；`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 全绿

- **AI 会话消息瘦身：工具结果不再存两份、截断从 32KB 收到 4KB**：
  - **重复**：`steps[].call` 与 `toolCalls[]` 是同一个对象，`onToolResult` 赋值后同一份结果被 JSON 序列化两次。线上一条 130KB 的会话消息里约 64KB 是重复内容
  - **去重**：新增 `persistableMessage()` / `hydrateMessage()`（`composables/useAIChat.ts`）——落库前把 `steps[].call.result` 剥掉（只在该 id 也出现在 `toolCalls` 时才剥，老数据不受影响），读回时按 id 回填完整对象；`saved` 快照与 diff 用同一份投影，不会因此重复上传
  - **截断**：`aiToolMaxResult` 32KB → **4KB**，超限响应改为 `{error, bytes, truncated}`——错误文案已经要求模型缩小查询，剩下的大段原文它用不上，却要一直带在上下文和库里
  - 校验：`vue-tsc`、`vite build`、`go test ./internal/server/`、`make build` 通过；同一条消息的落库体积预计从 ~130KB 降到 ~4–6KB

### Fixed

- **修复超过 64KB 的 JSON 请求一律 400 Invalid JSON（审计中间件截断请求体后未还原）**：
  - **现象**：保存一条较大的 AI 会话消息（如 130KB，含工具调用结果）→ `PUT /api/ai/sessions/{id}/messages` 返回 `{"code":40001,"msg":"Invalid JSON"}`；浏览器"Copy as cURL"重放同样报错
  - **根因**：审计中间件 `jsonBodyKeys` 用 `io.LimitReader(body, 64KB+1)` 探测顶层字段名，然后把**已读前缀**塞回 `ctx.Request().Body`——超过 64KB 的请求体被静默截断，handler 拿到半截 JSON
  - **修复**：超限时把已读前缀与剩余流拼回去（`io.MultiReader`），探测仍只读 64KB、不占额外内存，handler 拿到完整 body
  - **为何之前没暴露**：小请求（<64KB）不受影响；恰好被截断在合法 JSON 边界的大请求（如 `{"messages":[]}` + 大量空白）也能通过，所以只有"大且结构完整"的请求必现
  - 校验：新增 `TestAuditMiddlewareKeepsLargeJSONBody`（100KB 合法 JSON → 200；回退该修复时稳定 400）；`go test ./internal/server/ ./internal/db/` 全绿，`make build` 通过

- **修复 Windows 交叉编译（`make build-all` 五平台恢复）**：
  - 现象：`windows/amd64` 目标编译 `go-sqlite3` 报 `GetTickCount64 undeclared`，v1.4.1 首次发版只有 linux/darwin 四个产物
  - 根因：xgo 从 target 字符串的 `windows-<ver>` 后缀推导 `-D_WIN32_WINNT`，裸 `windows` 会按 NT 4.0（`0x0400`）编译；cgo 版 sqlite3 需要 ≥ `0x0600`（`GetTickCount64` / `SRWLock`）。`-env CGO_CFLAGS` 会被 xgo 覆写，所以之前怎么传都不生效
  - 修复：`Makefile` 的 `--targets` 改 `windows-7/amd64`，产物仍按约定重命名成 `workbench-v<ver>-win-x86_64.exe`；`docs/04` §9 的故障条目改成这个结论；v1.4.1 Release 已补上 Windows 包（五个平台齐全）
  - 校验：`xgo ... --targets=windows-7/amd64` 编译通过，`scripts/package.sh` 打出 `win-x86_64.exe.zip`（9.4 MB）
- **`make build-all` 重复执行中断（重命名循环的退出码）**：循环最后一条 `[ "$f" != "$newname" ] && mv ...` 在「名字已正确、无需改名」时返回 1，`make` 直接判失败；改成 `if ... then mv ...; fi`，重复构建不再中断

### Security

- **仓库全量脱敏（明文网关 key、内网域名、个人邮箱、内网模型别名）**：
  - `ai.chat.gateways[]` 里第二个网关的 `api_key` 是明文真 key（还重复出现在注释块里），改为留空走 `AI_API_KEY`；示例网关的 `id`/`name`/`base_url`/`model` 一并改成占位值
  - 默认网关的 `base_url` 由内网域名改为 `https://llm-gateway.example.com/...`，MCP `exa-websearch` 的 `url` 由内网地址改为 `http://mcp.example.com:8080/mcp`；网关/模型别名统一改为 `llm-gateway` / `chat-model`
  - 登录页与原型审计表里的个人邮箱改为 `contact@example.com`，`docs` 与 `CHANGELOG` 里的初始化示例账号改为 `acme/alice`；删除临时抓包脚本
  - **历史一并重写**：`git filter-repo --replace-text` 全历史替换上述字符串、删除脚本，所有提交与 `v1.4.x` 标签哈希已变化并强推；该 key 曾长期存在于公开仓库历史，仍需在服务侧吊销重签

## [1.4.1] - 2026-12-02

### Fixed

- **`run.json` 的步骤是转义字符串而不是结构化字段**：`jobRunFileRun.Steps` 原为 `string`，回填时直接塞了库里的 `steps_summary`（本身就是 JSON 文本），于是整段明细被二次转义成一个超长字符串，`output` 反而只剩「## 执行步骤」的骨架
  - 改为 `steps []slimStep`：每步只留 `id`/`uses`/`status`/`durationMs`/`attempt(s)`，`output`/`reasoning`/`log` 不重复进 `run.json`（明细在同目录 `steps.json`）
  - 执行结束时由 `writeRunArtifact` 用 `slimSteps(res.Steps)` 填充；`stepsSummary` 字段彻底移除
  - 存量 65 个 `run.json` 用 `scripts/normalize-run-json.py` 规范化：解析旧字符串 → 明细写 `steps.json` → `run.json` 换成骨架数组 → 旧 `output` 若是骨架则提升为该步真实正文（57 个转换、8 个本就无该字段、0 失败）
  - 校验：`TestRenderJobRunJSONStructure`（steps 是数组、无 `stepsSummary`、明细不重复）、`TestParseJobRunJSONToleratesLegacy`（旧文件仍可读）

### Changed

- **邮箱成为用户唯一键且必填**
  - 迁移 `000023_users_email_key`：现有邮箱统一小写去空格；空邮箱回填 `<name>@workbench.local`（本地 `admin` 已回填，可在设置里改）；建唯一索引 `idx_users_email`
  - `db.CheckEmail`：必填 + 格式校验（单个 `@`、域名含点、无空白），`NormalizeEmail` 统一小写；`ErrEmailRequired/ErrEmailInvalid/ErrEmailTaken`
  - `CreateUser` / `UpdateUserEmailByID` 强制校验并查重（`EmailTaken` 支持排除自己）；清空邮箱现在会被拒绝
  - 登录改为**只认邮箱**（`POST /api/login {email, password}`，大小写不敏感，不再需要 `orgId`）；`/api/set-password` 同样以邮箱定位账号，首次初始化新增 `email` 与可选 `name`（缺省取邮箱前缀）
  - `UpsertUser` 保留给种子/测试，内部派生 `<name>@seed.local`；生产初始化走新增的 `UpsertUserWithEmail`
  - 管理端：创建用户必填邮箱；改邮箱不能清空；冲突分别返回 `email already used`
  - 前端：登录表单改「邮箱」+ `type=email`；`authApi.login(email, password)`
  - 校验：`TestHandler_Login` / `TestHandler_LoginWithoutOrg` / `TestHandler_SetPassword_*` / `TestHandler_AdminCreateUser` / `TestHandler_AdminUpdateUser` 同步；删除已不可能出现的「无邮箱跳过邮件」用例

### Added

- **任务邮件抄送：直接在 users 表里选人**
  - `jobs.notify_json` 增加 `cc: [userID…]`（与 `email` 同结构），不新增关系表——抄送对象就是同组织的真实用户
  - 保存时校验：去重、排除本人、最多 10 人、必须同组织（`validateJobCC` + `db.CountOrgUsers`）
  - 投递时 `jobCCUsers` 解析：同组织 + 有邮箱才发；没邮箱的进审计 `cc.skipped`，不阻塞主收件人
  - 邮件：`schedule.UserNotifyEvent.CC` → `EmailNotifier.send(..., cc)`，逐个 `RCPT TO` + `Cc:` 头（仅定时任务结果邮件带，任务到期/提醒邮件仍只发本人）
  - 站内信：抄送对象各收一条 `抄送 · <任务名>` 的副本（`source=job_run`，可追溯）
  - 界面：`/jobs` 表单新增「邮件抄送」选择器（同组织用户，无邮箱的置灰），`PUT` 时随 `notify` 一起提交；用户目录接口 `GET /api/users/directory` 只回 id / 名字 / 是否有邮箱
  - 校验：`TestValidateJobCC`（同组织/本人/跨组织/超量）、`TestJobCCResolution`（有邮箱解析、无邮箱跳过）、`TestBuildMailCC`（Cc 头有无）、`TestCCInboxSubject`

- **任务定义的「能力别名」：`files` / `web_search` / `sandbox`**
  - 起因：MCP 工具名随部署变化（`mcp_exa-websearch_web_search_exa`、`mcp_tavily_*`），沙箱开关与否也影响 `run_code` 是否存在；模板里写死具体名字换机器就失效
  - `Server.expandToolAliases`：`files` → `read_file`/`write_file`/`search_files`/`list_dir`；`sandbox` → `run_code`（沙箱未启用则展开为空）；`web_search` → 所有 `mcp_*` 且名字含 `search` 的工具；其余名字原样保留（未知名仍由校验报 `unknown tool`）
  - 展开点：`validateAIJobDefinition`（工具白名单与 allowWrite）、`runLLMStep`（注入给模型的工具表）、`defHasWrite`（写副作用判定，别名含写工具时任务不自动重试）、`checkToolAllowWrite`（allowWrite 里的别名同样展开）
  - 观察型模板改用别名：`tools: [recall, query_activity, remember, files, web_search, sandbox]`、`allowWrite: [files, web_search, sandbox]`、`maxRounds: 8`；prompt 说明「需要外部信息用 web_search 核实、需要计算用 sandbox、结论要留档用 write_file」
  - 校验：`TestExpandToolAliases`（四类展开、不误带非检索 MCP、沙箱开关影响、去重与未知名保留）、`TestDefinitionWithToolAliases`（别名过校验、`files` 能授权 `write_file`、无 allowWrite 时拒绝）、`TestDefHasWriteWithAliases`（`files` 视为写）

### Changed

- **回退「过程数据文件化」：正文回到数据库，`/.agent` 目录不再使用**
  - 对话：重建 `ai_session_messages`（迁移 `000023`），从 `/.agent/sessions/*.json` 导回 **158 条消息**；`/api/ai/sessions` 回到「库里读正文、库里写正文」，文件写入与删除逻辑全部移除
  - 任务执行：`job_runs.output` 恢复写入与读取（4KB 截断），从 64 个 `run.json` 导回正文；不再写 `run.json` / `steps.json` / `job.json`
  - 编排明细：`pipeline_runs.steps` 恢复完整步骤（从 `steps.json` 导回 1 条，其余 37 条本就是全量），删除 `payload_path` 与读取合并逻辑
  - 记忆：回到 `job_state`（`update_state` 工具 + 执行前注入），观察型模板改回 `query_activity` + `update_state`，去掉 `read_file` / `write_file` 与 `context.memory`
  - 站内信落点回到 `/jobs?id=N`，回复不再带记忆文件；RAG 恢复「隐藏目录一律跳过」，去掉 `.agent` 例外与 `/runs/` 载荷判断
  - 删除的模块：`agentdir.go`、`aisession_files.go`、`aisession_store.go`、`aijob_artifacts.go`、`jobrun_file.go`、`pipeline_payload.go`、`session_sync.go` 及对应测试；`-sync-sessions` / `-sync-job-runs` 开关一并移除
  - 库结构：`jobs` / `job_runs` / `pipeline_runs` / `ai_sessions` 删掉 `file_id`、`artifact_path`、`payload_path`；`schema_migrations` 回到 23
  - 磁盘：`preview/cm/.agent`、`preview/cm/yiiewang/.agent` 已删除（共 4.3 MB / 141 个文件），数据先导回库再删
  - 校验：`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 与 `pnpm build` 全绿；抽查会话 12 个、消息 158 条、任务执行正文 64 条、编排 92 条均在库

- **`.agent` 目录完整重构：按对象组织 + 统一 12 位 file_id**
  - 结构：`jobs/<jobFileID>/{job.json, memory.md, runs/<runFileID>/{run.json, steps.json}}`、`pipelines/<fileID>.json`（仅独立编排）、`sessions/<fileID>.json`；一次执行的“结果 + 每步明细”进同一目录，不再分居 `jobs/` 与 `pipelines/` 两棵树
  - id 统一：`jobs` / `job_runs` / `pipeline_runs` 各加 `file_id`（迁移 `000025`，12 位 base32，`file_id <> ''` 的部分唯一索引）；会话 16 位统一成 12 位；主键不变（整数/UUID 仍是内部键，只用于文件名的是 `file_id`）
  - 域：个人任务 `<org>/<user>/.agent`、公共任务 `<org>/.agent`（取消 `_global`）；任务已删的孤儿执行落 `jobs/_orphan/<runFileID>/`
  - 新增 `job.json`（定义快照，执行后刷新，标注“以库为准”）与 `.agent/README.md`（首次写入时生成的一次性自述）
  - 执行结束写 `run.json`；编排过程写 `runs/<runFileID>/steps.json`（任务内）/ `pipelines/<fileID>.json`（独立编排）；读取仍走库里的 `artifact_path` / `payload_path`
  - 数据搬迁一次性完成：`scripts/migrate-agent-layout.py`、`scripts/migrate-run-artifacts.py`；本地 `moved=55/pruned=4` + `moved=12/skipped=46`，最终 65 个 `run.json`、10 个会话、6 个 `job.json`，`_global` 已删除
  - 顺带修正公共任务数据：`jobs.org_id = 0`（每日工作总结）改为所属机构，否则产物无处归属
  - 校验：`TestAgentLayout`（路径与 12 位命名）、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`、`TestJobRunArtifactWriteAndHydrate` / `TestJobRunArtifactGlobalRoot`（机构域读取）；`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 全绿

- **更换 favicon 为品牌标（原来借用的是 VS Code 图标）**：
  - `frontend/index.html` 的 icon 从「蓝色 #007acc 方块 + 白色文件路径」换成品牌标：紫青渐变（`#7c5cff → #22d3ee`）圆角方块 + 白色 W 字形（`<text>` 渲染，比路径描边在 16px 下更清晰），内联 SVG data URI（不新增静态资源，embed 白名单无需改动）
  - 顺带补 `theme-color`：浅色 `#f7f8fd`、深色 `#0a0b13`，移动端 Safari/Chrome 地址栏跟随明暗
  - 校验：`vite build` 后浏览器加载该 SVG 正常（naturalWidth 150、无解析错误），128/32/16 px 三档预览清晰；`make build` 通过

## [1.4.0] - 2026-12-02

### Fixed

- **`run.json` 的步骤是转义字符串而不是结构化字段**：`jobRunFileRun.Steps` 原为 `string`，回填时直接塞了库里的 `steps_summary`（本身就是 JSON 文本），于是整段明细被二次转义成一个超长字符串，`output` 反而只剩「## 执行步骤」的骨架
  - 改为 `steps []slimStep`：每步只留 `id`/`uses`/`status`/`durationMs`/`attempt(s)`，`output`/`reasoning`/`log` 不重复进 `run.json`（明细在同目录 `steps.json`）
  - 执行结束时由 `writeRunArtifact` 用 `slimSteps(res.Steps)` 填充；`stepsSummary` 字段彻底移除
  - 存量 65 个 `run.json` 用 `scripts/normalize-run-json.py` 规范化：解析旧字符串 → 明细写 `steps.json` → `run.json` 换成骨架数组 → 旧 `output` 若是骨架则提升为该步真实正文（57 个转换、8 个本就无该字段、0 失败）
  - 校验：`TestRenderJobRunJSONStructure`（steps 是数组、无 `stepsSummary`、明细不重复）、`TestParseJobRunJSONToleratesLegacy`（旧文件仍可读）

### Changed

- **邮箱成为用户唯一键且必填**
  - 迁移 `000023_users_email_key`：现有邮箱统一小写去空格；空邮箱回填 `<name>@workbench.local`（本地 `admin` 已回填，可在设置里改）；建唯一索引 `idx_users_email`
  - `db.CheckEmail`：必填 + 格式校验（单个 `@`、域名含点、无空白），`NormalizeEmail` 统一小写；`ErrEmailRequired/ErrEmailInvalid/ErrEmailTaken`
  - `CreateUser` / `UpdateUserEmailByID` 强制校验并查重（`EmailTaken` 支持排除自己）；清空邮箱现在会被拒绝
  - 登录改为**只认邮箱**（`POST /api/login {email, password}`，大小写不敏感，不再需要 `orgId`）；`/api/set-password` 同样以邮箱定位账号，首次初始化新增 `email` 与可选 `name`（缺省取邮箱前缀）
  - `UpsertUser` 保留给种子/测试，内部派生 `<name>@seed.local`；生产初始化走新增的 `UpsertUserWithEmail`
  - 管理端：创建用户必填邮箱；改邮箱不能清空；冲突分别返回 `email already used`
  - 前端：登录表单改「邮箱」+ `type=email`；`authApi.login(email, password)`
  - 校验：`TestHandler_Login` / `TestHandler_LoginWithoutOrg` / `TestHandler_SetPassword_*` / `TestHandler_AdminCreateUser` / `TestHandler_AdminUpdateUser` 同步；删除已不可能出现的「无邮箱跳过邮件」用例

### Added

- **任务邮件抄送：直接在 users 表里选人**
  - `jobs.notify_json` 增加 `cc: [userID…]`（与 `email` 同结构），不新增关系表——抄送对象就是同组织的真实用户
  - 保存时校验：去重、排除本人、最多 10 人、必须同组织（`validateJobCC` + `db.CountOrgUsers`）
  - 投递时 `jobCCUsers` 解析：同组织 + 有邮箱才发；没邮箱的进审计 `cc.skipped`，不阻塞主收件人
  - 邮件：`schedule.UserNotifyEvent.CC` → `EmailNotifier.send(..., cc)`，逐个 `RCPT TO` + `Cc:` 头（仅定时任务结果邮件带，任务到期/提醒邮件仍只发本人）
  - 站内信：抄送对象各收一条 `抄送 · <任务名>` 的副本（`source=job_run`，可追溯）
  - 界面：`/jobs` 表单新增「邮件抄送」选择器（同组织用户，无邮箱的置灰），`PUT` 时随 `notify` 一起提交；用户目录接口 `GET /api/users/directory` 只回 id / 名字 / 是否有邮箱
  - 校验：`TestValidateJobCC`（同组织/本人/跨组织/超量）、`TestJobCCResolution`（有邮箱解析、无邮箱跳过）、`TestBuildMailCC`（Cc 头有无）、`TestCCInboxSubject`

- **任务定义的「能力别名」：`files` / `web_search` / `sandbox`**
  - 起因：MCP 工具名随部署变化（`mcp_exa-websearch_web_search_exa`、`mcp_tavily_*`），沙箱开关与否也影响 `run_code` 是否存在；模板里写死具体名字换机器就失效
  - `Server.expandToolAliases`：`files` → `read_file`/`write_file`/`search_files`/`list_dir`；`sandbox` → `run_code`（沙箱未启用则展开为空）；`web_search` → 所有 `mcp_*` 且名字含 `search` 的工具；其余名字原样保留（未知名仍由校验报 `unknown tool`）
  - 展开点：`validateAIJobDefinition`（工具白名单与 allowWrite）、`runLLMStep`（注入给模型的工具表）、`defHasWrite`（写副作用判定，别名含写工具时任务不自动重试）、`checkToolAllowWrite`（allowWrite 里的别名同样展开）
  - 观察型模板改用别名：`tools: [recall, query_activity, remember, files, web_search, sandbox]`、`allowWrite: [files, web_search, sandbox]`、`maxRounds: 8`；prompt 说明「需要外部信息用 web_search 核实、需要计算用 sandbox、结论要留档用 write_file」
  - 校验：`TestExpandToolAliases`（四类展开、不误带非检索 MCP、沙箱开关影响、去重与未知名保留）、`TestDefinitionWithToolAliases`（别名过校验、`files` 能授权 `write_file`、无 allowWrite 时拒绝）、`TestDefHasWriteWithAliases`（`files` 视为写）

### Changed

- **回退「过程数据文件化」：正文回到数据库，`/.agent` 目录不再使用**
  - 对话：重建 `ai_session_messages`（迁移 `000023`），从 `/.agent/sessions/*.json` 导回 **158 条消息**；`/api/ai/sessions` 回到「库里读正文、库里写正文」，文件写入与删除逻辑全部移除
  - 任务执行：`job_runs.output` 恢复写入与读取（4KB 截断），从 64 个 `run.json` 导回正文；不再写 `run.json` / `steps.json` / `job.json`
  - 编排明细：`pipeline_runs.steps` 恢复完整步骤（从 `steps.json` 导回 1 条，其余 37 条本就是全量），删除 `payload_path` 与读取合并逻辑
  - 记忆：回到 `job_state`（`update_state` 工具 + 执行前注入），观察型模板改回 `query_activity` + `update_state`，去掉 `read_file` / `write_file` 与 `context.memory`
  - 站内信落点回到 `/jobs?id=N`，回复不再带记忆文件；RAG 恢复「隐藏目录一律跳过」，去掉 `.agent` 例外与 `/runs/` 载荷判断
  - 删除的模块：`agentdir.go`、`aisession_files.go`、`aisession_store.go`、`aijob_artifacts.go`、`jobrun_file.go`、`pipeline_payload.go`、`session_sync.go` 及对应测试；`-sync-sessions` / `-sync-job-runs` 开关一并移除
  - 库结构：`jobs` / `job_runs` / `pipeline_runs` / `ai_sessions` 删掉 `file_id`、`artifact_path`、`payload_path`；`schema_migrations` 回到 23
  - 磁盘：`preview/cm/.agent`、`preview/cm/yiiewang/.agent` 已删除（共 4.3 MB / 141 个文件），数据先导回库再删
  - 校验：`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 与 `pnpm build` 全绿；抽查会话 12 个、消息 158 条、任务执行正文 64 条、编排 92 条均在库

- **`.agent` 目录完整重构：按对象组织 + 统一 12 位 file_id**
  - 结构：`jobs/<jobFileID>/{job.json, memory.md, runs/<runFileID>/{run.json, steps.json}}`、`pipelines/<fileID>.json`（仅独立编排）、`sessions/<fileID>.json`；一次执行的“结果 + 每步明细”进同一目录，不再分居 `jobs/` 与 `pipelines/` 两棵树
  - id 统一：`jobs` / `job_runs` / `pipeline_runs` 各加 `file_id`（迁移 `000025`，12 位 base32，`file_id <> ''` 的部分唯一索引）；会话 16 位统一成 12 位；主键不变（整数/UUID 仍是内部键，只用于文件名的是 `file_id`）
  - 域：个人任务 `<org>/<user>/.agent`、公共任务 `<org>/.agent`（取消 `_global`）；任务已删的孤儿执行落 `jobs/_orphan/<runFileID>/`
  - 新增 `job.json`（定义快照，执行后刷新，标注“以库为准”）与 `.agent/README.md`（首次写入时生成的一次性自述）
  - 执行结束写 `run.json`；编排过程写 `runs/<runFileID>/steps.json`（任务内）/ `pipelines/<fileID>.json`（独立编排）；读取仍走库里的 `artifact_path` / `payload_path`
  - 数据搬迁一次性完成：`scripts/migrate-agent-layout.py`、`scripts/migrate-run-artifacts.py`；本地 `moved=55/pruned=4` + `moved=12/skipped=46`，最终 65 个 `run.json`、10 个会话、6 个 `job.json`，`_global` 已删除
  - 顺带修正公共任务数据：`jobs.org_id = 0`（每日工作总结）改为所属机构，否则产物无处归属
  - 校验：`TestAgentLayout`（路径与 12 位命名）、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`、`TestJobRunArtifactWriteAndHydrate` / `TestJobRunArtifactGlobalRoot`（机构域读取）；`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 全绿

- **README 截图与发版准备（v1.4.0）**：
  - 根 `README.md` 新增 Screenshots 段：桌面 7 张（首页 / 文件浏览器 / Markdown 预览 / Todo 四象限 / 定时任务 / AI 对话 / 审计日志）+ 移动端 4 张（首页 / 文件 / 待办 / 我的），图片存 `docs/images/`（共 1.8 MB），并注明截图取自 `frontend/prototype/*-light.html` 静态原型、数据为示例
  - **脱敏**：README 与 `docs/01` 的初始化示例账号改为占位账号 `acme/alice`；`config.yaml` 的 `site_url` 改为 `https://workbench.example.com`、SMTP `user` 改为 `workbench@example.com`（真实账号由部署侧注入）
  - **新增环境变量**：`EMAIL_USER` / `EMAIL_FROM` 覆盖 `notify.email.user` / `from`（`config.ApplyEnv`），仓库配置只留占位值；`docs/05` 环境变量表与「无环境变量覆盖的段」同步
  - **版本归档**：`CHANGELOG.md` 的 `[Unreleased]` 冻结为 `[1.4.0] - 2026-12-02` 并新开空的 `[Unreleased]`；`docs/README` 基线更新为 `docs v2.13` / 代码基线 `v1.4.0`，§4 补更新记录
  - 校验：`go vet ./...`、`go test ./internal/config/`、`vue-tsc`、`vite build` 通过

### Fixed

- **分享链接在浏览器里返回 401 JSON 而不是分享页**：
  - **根因**：`/s/{token}` 依赖 parametrized 路由命中，一旦请求落到静态兜底 `/{path:path}`，`isPublicEntry` 只认 `/`、embed UI 资源和 `cfg.Routes` 里的精确路径，`/s/...` 不在其中 → 直接 `40101 Authentication required`；手机端常用的 `/m/s/{token}` 更是从来没有对应路由，必然 401。浏览器于是把这段 JSON 当文档渲染（Safari/微信还会提示下载 `<token>.json`）
  - **修复**（`internal/server/static.go`）：新增 `isShareEntry`，兜底入口遇到 `/s/`、`/m/s/` 前缀时直接返回 embed 的 `index.html`，由前端路由接管（分享页、密码弹窗、只读提示都在 SPA 里）
  - 校验：新增 `TestHandler_ShareEntryServesSPA`（`/s/{token}` 与 `/m/s/{token}` 都返回 HTML 而非 401）；`go test ./internal/server/` 全绿；`make build` 通过

- **定时任务列表选中行与左侧 AI JOBS 侧栏不同步**：
  - 列表行点击只是「预览选择」（`hoverJobId`，右侧显示该任务的运行日志），不改路由；而侧栏高亮只认 `route.query.id`，所以在列表里换一行，左侧仍停在原来那条（或没有高亮）
  - `AiJobsView` 监听 `hoverJobId`，变化时派发 `aijobs:select` 事件（含 id）；`AiJobsSidebar` 订阅该事件直接更新 `activeId`，不改路由、不影响侧栏点击进详情的原行为；组件卸载时移除监听
  - 顺带：列表首屏自动选中第一条时也会同步高亮，不再出现「右侧有选中态、左侧空着」
  - 校验：`vue-tsc`、`vite build`、`make build` 通过；dev 实测点击第 2 行「A股收盘总结」，侧栏对应项同步高亮

- **修复分享「访问次数=1」时链接直接打不开（计数口径按请求而非按访问）**：
  - **根因**：`GET /api/share/{token}` 每被调用一次就 `access_count + 1`，而打开一个分享页至少要发两次请求（首屏拉元信息 + 编辑器加载内容；目录分享每次下钻/预览也是新请求），`maxAccessCount=1` 时第二个请求就撞上限返回 `41002`，页面表现为「链接不能访问」
  - **后端**：新增 `db.MarkFirstSeen`（复用 `rate_limits` 表做窗口内去重），`handleShareData` 改为按 `token + X-Share-Visit` 在 12 小时内去重——同一访问只有首个成功请求累加，后续只校验上限；密码校验在标记之前（输错密码不消耗次数），被上限拒绝时回滚标记；无该请求头的老客户端按客户端 IP 兜底；响应里的 `accessCount` 只在真正累加时 +1
  - **前端**：`api/share.ts` 打开分享时在 `sessionStorage` 生成并携带 `X-Share-Visit`；`useEditor.ts` 新增 `shareFileCache`，文件分享首屏响应里已带内容，编辑器直接复用、不再补发一次 `GET /api/share/{token}`（退出分享时清缓存）
  - **文档**：`docs/02` 分享章节补「访问次数口径」说明
  - 校验：新增 `TestHandler_ShareAccessCountedPerVisit`（同一 visit 三次请求只计 1、新访问 410、被拒的访问不留标记）；`go test ./internal/db/ ./internal/server/` 全绿，`vite build`、`make build` 通过

- **修复微信内置浏览器打开 HTML 文件时预览区空白**：
  - 现象：微信（X5 / WKWebView）对 `<iframe srcdoc>` 支持不完整，大单文件（如 1.7MB 的量化回测报告）会被整块忽略，预览区只剩空白；同一文件在桌面浏览器正常
  - 处理：`FileViewer.vue` 按 UA 判断「移动端微信」（`/micromessenger/i` + 移动端标记），`html/htm` 在微信内不再读入文本、不写 srcdoc，改为居中提示「点右上角 ··· → 在浏览器打开」+「下载文件」按钮，并显示扩展名与大小；非微信环境（含桌面微信）保持原 srcdoc 渲染不变
  - 没有改成同源 `iframe src`：用户上传的 HTML 会拿到 same-origin 权限、可读 localStorage 里的 token，需要另起只读域才能安全承载
  - 校验：`vue-tsc --noEmit` 通过；真机微信需重新构建前端后确认

- **修复 AI 助手「索引」面板布局塌陷**：
  - `.ai-body` 是 grid 但没定义行高，`auto` 行被左栏内容（几百条索引记录）撑到上千 px，列表自身的 `overflow-y: auto` 永不触发，内容直接溢出到面板外、和底部输入框叠在一起。补 `grid-template-rows: minmax(0, 1fr)` + `.ai-rail { min-height: 0 }`，左栏回到面板高度内滚动
  - 索引统计卡由「数字与标签同行」改成纵向两行（数字在上、标签在下），并对标签加 `nowrap` + 省略号；此前 3 列在 212px 栏里放不下，`文本块` / `失败` 被逐字竖排
  - 校验：`vite build`、`make build` 通过；实测剧场模式下 `.ai-rail` 高度 554px、索引列表 `scrollHeight > clientHeight` 正常滚动，会话 tab 同样受约束（360px 可滚动），输入框不再与左栏重叠

- **修复「关联任务」折叠条按钮嵌套（Vite 告警 `<button> cannot be child of <button>`）**：
  - 原来整行「关联任务 ⋯ ＋挂到任务」是一个 `<button>`，里面又放了「＋挂到任务」按钮，违反 HTML 的 interactive content 不可嵌套规则（dev 控制台告警，读屏会读成嵌套控件，将来上 SSR 会直接报 hydration 错误）
  - 改为 `<div class="related-tasks-row">` 承载整行点击，内部是并列的 `button.related-tasks-toggle`（图标 + 文案 + 计数）、`span.spacer`、`button.rt-extract-btn`、装饰箭头；「挂到任务」保留 `@click.stop`，点它只开选择器、不连带折叠
  - 样式随之调整：`padding` 从 toggle 移到 row（scoped + `desktop.css` 同步），箭头由 `margin-left:auto` 改为靠 `spacer` 推到右侧
  - 校验：`vue-tsc`、`vite build`、`make build` 通过；dev 实测 DOM 无 `button button`，点整行可展开/收起（箭头随之旋转），点「＋挂到任务」弹选择器且不改变折叠态

- **MCP 工具恢复审批要求**（`d038311` 误删）：
  - `initMCPTools()` 构造 `aiTool` 时丢了 `NeedApproval` / `AlwaysConfirm`，而 `runToolWithApproval` 只对 `NeedApproval` 的工具走审批——外部 MCP 工具在对话里实际免确认执行、还能被「本会话内允许」记住，与 `docs/02` §8.3、`docs/03` §5.3 写的「一律需审批」不符
  - 恢复两个标记（外部系统操作逐次确认、不参与会话放行）；同步 `config.yaml` 的 MCP 段注释（原写「直接执行、不弹审批」）与 `TestMCPToolsMerge`（原先断言「不设审批」）
  - 校验：`CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/server/ -run MCP` 通过

- **任务新建/编辑弹窗的提醒 chip、关联文件、Markdown 编辑区样式丢失**（`ModalShell` 改壳的连带回归）：
  - 弹窗内容改由 `<ModalShell>` 渲染后会被 teleport 到 `body`，脱离了 `#todo-app`，而这几组样式仍挂在 `#todo-app .xxx` 下，于是：提醒 chip（准时 / 提前 15 分钟 / 提前 1 小时 / 提前 1 天）退化成裸文字、`postponed-info` 提示卡无底色、Markdown 编辑区因为 `.md-editor-wrapper` 的 `display:flex; height:100%` 没命中而塌成一条
  - 修正：`desktop.css` 的 `.td-remind-chips / .td-remind-chip(:hover/.on)`、`.postponed-info`，`todo.css` 的 `.postponed-info` 与全部 `.md-editor-wrapper` 及其子规则（含 ≤900px 分支）统一改为 `.tdlg` 作用域（`#todo-app` 共 16 处 md-* 规则）
  - 校验：`vue-tsc --noEmit`、`vite build`、`make build` 通过；dev 打开新建弹窗确认提醒 chip 恢复胶囊样式、关联文件为虚线选择框、Markdown 工具栏（含「仅编辑」）与底部「Markdown / 0 字符 / ⌘S 保存」行正常

- **拖拽任务时关闭浏览器默认拖影**：
  - `board.ts` `onDragStart` 增加 `hideDragGhost()`：用 1×1 透明 GIF 调 `setDragImage`，原生 ghost 不再与原任务条叠成「两条」
  - 覆盖看板卡、四象限、周甘特条、日期格等所有走同一 `onDragStart` 的拖拽源；`setDragImage` 不可用时静默跳过
  - 校验：`pnpm build`（含 `vue-tsc --noEmit`）通过；已重编 `build/workbench`（需重启）

### Fixed

- **`run.json` 的步骤是转义字符串而不是结构化字段**：`jobRunFileRun.Steps` 原为 `string`，回填时直接塞了库里的 `steps_summary`（本身就是 JSON 文本），于是整段明细被二次转义成一个超长字符串，`output` 反而只剩「## 执行步骤」的骨架
  - 改为 `steps []slimStep`：每步只留 `id`/`uses`/`status`/`durationMs`/`attempt(s)`，`output`/`reasoning`/`log` 不重复进 `run.json`（明细在同目录 `steps.json`）
  - 执行结束时由 `writeRunArtifact` 用 `slimSteps(res.Steps)` 填充；`stepsSummary` 字段彻底移除
  - 存量 65 个 `run.json` 用 `scripts/normalize-run-json.py` 规范化：解析旧字符串 → 明细写 `steps.json` → `run.json` 换成骨架数组 → 旧 `output` 若是骨架则提升为该步真实正文（57 个转换、8 个本就无该字段、0 失败）
  - 校验：`TestRenderJobRunJSONStructure`（steps 是数组、无 `stepsSummary`、明细不重复）、`TestParseJobRunJSONToleratesLegacy`（旧文件仍可读）

### Changed

- **邮箱成为用户唯一键且必填**
  - 迁移 `000023_users_email_key`：现有邮箱统一小写去空格；空邮箱回填 `<name>@workbench.local`（本地 `admin` 已回填，可在设置里改）；建唯一索引 `idx_users_email`
  - `db.CheckEmail`：必填 + 格式校验（单个 `@`、域名含点、无空白），`NormalizeEmail` 统一小写；`ErrEmailRequired/ErrEmailInvalid/ErrEmailTaken`
  - `CreateUser` / `UpdateUserEmailByID` 强制校验并查重（`EmailTaken` 支持排除自己）；清空邮箱现在会被拒绝
  - 登录改为**只认邮箱**（`POST /api/login {email, password}`，大小写不敏感，不再需要 `orgId`）；`/api/set-password` 同样以邮箱定位账号，首次初始化新增 `email` 与可选 `name`（缺省取邮箱前缀）
  - `UpsertUser` 保留给种子/测试，内部派生 `<name>@seed.local`；生产初始化走新增的 `UpsertUserWithEmail`
  - 管理端：创建用户必填邮箱；改邮箱不能清空；冲突分别返回 `email already used`
  - 前端：登录表单改「邮箱」+ `type=email`；`authApi.login(email, password)`
  - 校验：`TestHandler_Login` / `TestHandler_LoginWithoutOrg` / `TestHandler_SetPassword_*` / `TestHandler_AdminCreateUser` / `TestHandler_AdminUpdateUser` 同步；删除已不可能出现的「无邮箱跳过邮件」用例

### Added

- **任务邮件抄送：直接在 users 表里选人**
  - `jobs.notify_json` 增加 `cc: [userID…]`（与 `email` 同结构），不新增关系表——抄送对象就是同组织的真实用户
  - 保存时校验：去重、排除本人、最多 10 人、必须同组织（`validateJobCC` + `db.CountOrgUsers`）
  - 投递时 `jobCCUsers` 解析：同组织 + 有邮箱才发；没邮箱的进审计 `cc.skipped`，不阻塞主收件人
  - 邮件：`schedule.UserNotifyEvent.CC` → `EmailNotifier.send(..., cc)`，逐个 `RCPT TO` + `Cc:` 头（仅定时任务结果邮件带，任务到期/提醒邮件仍只发本人）
  - 站内信：抄送对象各收一条 `抄送 · <任务名>` 的副本（`source=job_run`，可追溯）
  - 界面：`/jobs` 表单新增「邮件抄送」选择器（同组织用户，无邮箱的置灰），`PUT` 时随 `notify` 一起提交；用户目录接口 `GET /api/users/directory` 只回 id / 名字 / 是否有邮箱
  - 校验：`TestValidateJobCC`（同组织/本人/跨组织/超量）、`TestJobCCResolution`（有邮箱解析、无邮箱跳过）、`TestBuildMailCC`（Cc 头有无）、`TestCCInboxSubject`

- **任务定义的「能力别名」：`files` / `web_search` / `sandbox`**
  - 起因：MCP 工具名随部署变化（`mcp_exa-websearch_web_search_exa`、`mcp_tavily_*`），沙箱开关与否也影响 `run_code` 是否存在；模板里写死具体名字换机器就失效
  - `Server.expandToolAliases`：`files` → `read_file`/`write_file`/`search_files`/`list_dir`；`sandbox` → `run_code`（沙箱未启用则展开为空）；`web_search` → 所有 `mcp_*` 且名字含 `search` 的工具；其余名字原样保留（未知名仍由校验报 `unknown tool`）
  - 展开点：`validateAIJobDefinition`（工具白名单与 allowWrite）、`runLLMStep`（注入给模型的工具表）、`defHasWrite`（写副作用判定，别名含写工具时任务不自动重试）、`checkToolAllowWrite`（allowWrite 里的别名同样展开）
  - 观察型模板改用别名：`tools: [recall, query_activity, remember, files, web_search, sandbox]`、`allowWrite: [files, web_search, sandbox]`、`maxRounds: 8`；prompt 说明「需要外部信息用 web_search 核实、需要计算用 sandbox、结论要留档用 write_file」
  - 校验：`TestExpandToolAliases`（四类展开、不误带非检索 MCP、沙箱开关影响、去重与未知名保留）、`TestDefinitionWithToolAliases`（别名过校验、`files` 能授权 `write_file`、无 allowWrite 时拒绝）、`TestDefHasWriteWithAliases`（`files` 视为写）

### Changed

- **回退「过程数据文件化」：正文回到数据库，`/.agent` 目录不再使用**
  - 对话：重建 `ai_session_messages`（迁移 `000023`），从 `/.agent/sessions/*.json` 导回 **158 条消息**；`/api/ai/sessions` 回到「库里读正文、库里写正文」，文件写入与删除逻辑全部移除
  - 任务执行：`job_runs.output` 恢复写入与读取（4KB 截断），从 64 个 `run.json` 导回正文；不再写 `run.json` / `steps.json` / `job.json`
  - 编排明细：`pipeline_runs.steps` 恢复完整步骤（从 `steps.json` 导回 1 条，其余 37 条本就是全量），删除 `payload_path` 与读取合并逻辑
  - 记忆：回到 `job_state`（`update_state` 工具 + 执行前注入），观察型模板改回 `query_activity` + `update_state`，去掉 `read_file` / `write_file` 与 `context.memory`
  - 站内信落点回到 `/jobs?id=N`，回复不再带记忆文件；RAG 恢复「隐藏目录一律跳过」，去掉 `.agent` 例外与 `/runs/` 载荷判断
  - 删除的模块：`agentdir.go`、`aisession_files.go`、`aisession_store.go`、`aijob_artifacts.go`、`jobrun_file.go`、`pipeline_payload.go`、`session_sync.go` 及对应测试；`-sync-sessions` / `-sync-job-runs` 开关一并移除
  - 库结构：`jobs` / `job_runs` / `pipeline_runs` / `ai_sessions` 删掉 `file_id`、`artifact_path`、`payload_path`；`schema_migrations` 回到 23
  - 磁盘：`preview/cm/.agent`、`preview/cm/yiiewang/.agent` 已删除（共 4.3 MB / 141 个文件），数据先导回库再删
  - 校验：`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 与 `pnpm build` 全绿；抽查会话 12 个、消息 158 条、任务执行正文 64 条、编排 92 条均在库

- **`.agent` 目录完整重构：按对象组织 + 统一 12 位 file_id**
  - 结构：`jobs/<jobFileID>/{job.json, memory.md, runs/<runFileID>/{run.json, steps.json}}`、`pipelines/<fileID>.json`（仅独立编排）、`sessions/<fileID>.json`；一次执行的“结果 + 每步明细”进同一目录，不再分居 `jobs/` 与 `pipelines/` 两棵树
  - id 统一：`jobs` / `job_runs` / `pipeline_runs` 各加 `file_id`（迁移 `000025`，12 位 base32，`file_id <> ''` 的部分唯一索引）；会话 16 位统一成 12 位；主键不变（整数/UUID 仍是内部键，只用于文件名的是 `file_id`）
  - 域：个人任务 `<org>/<user>/.agent`、公共任务 `<org>/.agent`（取消 `_global`）；任务已删的孤儿执行落 `jobs/_orphan/<runFileID>/`
  - 新增 `job.json`（定义快照，执行后刷新，标注“以库为准”）与 `.agent/README.md`（首次写入时生成的一次性自述）
  - 执行结束写 `run.json`；编排过程写 `runs/<runFileID>/steps.json`（任务内）/ `pipelines/<fileID>.json`（独立编排）；读取仍走库里的 `artifact_path` / `payload_path`
  - 数据搬迁一次性完成：`scripts/migrate-agent-layout.py`、`scripts/migrate-run-artifacts.py`；本地 `moved=55/pruned=4` + `moved=12/skipped=46`，最终 65 个 `run.json`、10 个会话、6 个 `job.json`，`_global` 已删除
  - 顺带修正公共任务数据：`jobs.org_id = 0`（每日工作总结）改为所属机构，否则产物无处归属
  - 校验：`TestAgentLayout`（路径与 12 位命名）、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`、`TestJobRunArtifactWriteAndHydrate` / `TestJobRunArtifactGlobalRoot`（机构域读取）；`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 全绿

- **文件图标改用 JetBrains 官方图标集（原型 + 实现）**：
  - 去掉原来的灰底字母药丸（`MD`/`HTML` 挤在 17×17 圆角块里），改用 VS Code 扩展「JetBrains Icon Theme for VSCode」（`ardonplay.vscode-jetbrains-icon-theme` 0.0.4，MIT）里 2023+ 新 UI 的原图：Go 地鼠、Markdown `M↓`、HTML 绿 `<>`、YAML 红框 `Y`、图片蓝框、通用文本灰页、目录灰文件夹
  - 图标统一放 `frontend/src/assets/icons/jetbrains/{dark,light}/`（各 8 个 SVG），原型改为 `../src/assets/...` 相对引用同一份；`.ft-*` 不再内嵌 data URI，`ft-dir` 的内联文件夹换成 `<img class="ft-folder">`
  - 实现侧：`desktop.css` 新增全局图标规则（浅色默认 + `prefers-color-scheme: dark` 切深色版），三档尺寸沿用（侧栏 16px / 标签页 15px / 首页最近文件 20px），图标类徽标隐藏 DOM 里的字母；`TreeNode.vue` 目录图标改 `ft-folder` 背景、`TabBar.vue` 与 `HomeView.vue` 补 `ft-html` 与图片类型映射
  - 标签页上 14 处写死的 `width/height/font-size` 内联样式删掉（否则 6px 字号会把旧字母露出来）；`ft-dir` 仍承担收藏 ★ 与优先级胶囊（高/中/低）复用
  - 文件树补 `site/` 示例组（`index.html` / `logo.svg` / `notes.txt`），用来展示 HTML、图片、通用文件三档图标
  - 校验：`vue-tsc --noEmit`、`vite build` 通过；用构建产物 CSS 在 1000px 视口渲染浅/深两版截图核对（侧栏树 / 标签页 / 最近文件 / 收藏 ★ 均正常）
  - 版权：SVG 文件头声明 `Copyright 2000-2022 JetBrains s.r.o.`、Apache-2.0；主题包为 MIT。自用无碍，若公开分发需确认 JetBrains 图标授权

- **移动端支持深色（跟随系统）**：
  - `mobile.css` 的 `.m-app / .aurora-theme` 令牌块补 `@media (prefers-color-scheme: dark)`：底色 `#0b0e14`、文本 `#d6d9e2`、玻璃 `rgba(255,255,255,.06)`、强调色 `#9db2cc`，与桌面端同一套「跟随系统自动切换」方式
  - 新增三个层次令牌：`--glass-panel`（底部导航/吸底条）、`--glass-hl`（玻璃内高光）、`--ring`（悬浮球外环），浅色取原值，深色单独给值
  - 把移动端各页写死的浅色收进令牌：用户卡片/统计卡/角色标签、消息卡与用户气泡、输入框、次级按钮、任务卡与分段器、表格斑马纹等处的 `#ffffff` / `rgba(22,25,34,…)` 边框与底色，改用 `--glass / --hover / --border / --text-muted`；AI 悬浮球与主按钮改为 `var(--text)` + `var(--bg)` 反相，深色下不再是一个黑圆
  - 校验：`vite build`、`make build` 通过；390×844 移动视口 + 强制 `prefers-color-scheme: dark` 逐页看过首页、文件、待办、AI、我的，切回 light 观感与之前一致

- **文档追平 `docs v2.12`**（审计 000013 + Todo 视图口径 + 提醒规则）：
  - `02`：新增 §7.3 视图与交互（四象限判定 / 看板列规则 / 日历日·周·月·列表 / 月视图 6 周固定条带与「+N more」/ 拖拽 60px 与 ←/→），§7.1 补 `tags`/`reminders`/`repeatRule`，§8.3 工具 16 → 18（补 `send_email`、`run_job`），§10 补 `POST /api/jobs/{id}/run`，§10.2 修正短 id 规则（首 8 + … + 尾 4），§12 补移动端 Todo 能力，§2.1 修正 Todo / 分享 / 审计三行
  - `03`：§4.1 迁移数 20 → 26，§4.2 恢复 `triggerJob` / `runJobTool` 与 MCP 审批描述，§6.1 补 `000013`，§6.2 `tasks` 补 `tags`/`reminders`/`repeat_rule`，§7.2 补站内信/审计接口、拆开 `index-status` 与 `reindex/status`、修正会话无 `PUT`，§9 工具数 18
  - `05`：§2 配置表补 `ai.chat.default` / `gateways[]`（含网关级 `tools`/`thinking`）、示例 SPA 键 12 → 13、MCP 示例两个服务；§7 迁移基线改 `000013`（13 版 / 26 脚本）
  - `06`：§9 补「提醒口径统一」后续变更说明（原写「链路完全不动」）
  - `07`：§2 现状表把上下文压缩 / 会话轨迹 / 用量分项 / 对话级权限四项改为「已实施」
  - `README.md`：文件头 v2.10 → v2.12、§3.2 基线刷新、§4 新增 v2.12 记录、§6 的 D02/D04/D10 事实与 D20 状态更新

- **移动端只读入口原型（新增 11–13 屏，明暗两版）**：
  - **11 站内信**：今天 / 更早分组，未读用实心点 + 加粗标题、已读弱化，失败消息用红点；底部说明「点开即读，不提供回复与删除」
  - **12 我的分享**：生效中 / 已失效两段，行内是路径 + 访问次数/有效期 + `密码` `公开` `失效` pill；说明「创建、撤销、改密码请在桌面端操作」
  - **13 成员（只读 · 管理员）**：管理员 / 成员分组，角色与 `待接受` `停用` 状态 pill，行内带最近活跃或任务数；说明「新增、改角色、重置密码请在桌面端操作」
  - 「我的」页新增「只读入口」分组（站内信 / 我的分享 / 成员），08 屏同步
  - 本轮按定稿范围**不做**移动端定时任务与审计页：任务结果仍通过站内信看到；原型总览说明与屏幕清单同步更新，两版 13 屏、标签闭合校验通过

- **移动端顶部留白收窄（「我的」页卡片贴得更近）**：
  - `.m-app` 的安全区兜底从 24px 降到 12px（`max(env(safe-area-inset-top), 12px)`）——有刘海/灵动岛时仍由系统安全区决定，桌面窄窗口预览与安卓（env=0）不再无谓空出 24px
  - `.m-profile` 顶部内边距 10px → 4px，用户卡片与统计卡整体上移
  - 实测（390×844 移动视口）：卡片顶端到屏幕顶边由 ~34px 收到 ~16px
  - 校验：`vite build`、`make build` 通过

- **任务提醒规则统一：一个任务只由一个来源负责，同一分钟只发一封**：
  - 原状三处问题：勾「准时」（offset=0）与系统 `start` 在同一分钟各发一封（去重键 `任务:start:HH:mm` vs `任务:custom:0:HH:mm`）；`task.due` 用 `due <= today`，截止日 00:05 就发「到期」，有 `due_time` 的任务到点再收一封；只有截止日期、没有计划日期的任务设了提醒却永远不触发（基准只认 `scheduled`）
  - 显式优先：配了 `reminders` 的任务只按 offset 发，`ScanTimeReminders` 与 `todo_due_scan` 都跳过它（含逾期催办），系统默认的开始/截止/到期提醒不再叠加
  - 一刻度一条：`task.reminder` 去重键统一成 `任务ID:HH:mm`（去掉 kind / offset），同一分钟命中多条原因只发第一封
  - 基准回退：`reminderBase` 改为 `scheduled + scheduled_time` → 无计划日期用 `due + due_time` → 有日期无时刻按 09:00；`ScanCustomReminders` 候选窗口同步接受「无 scheduled、due 在今天~+31 天」的任务
  - 到期兜底：`todo_due_scan` **09:00 之前不发**（不再有 0 点邮件），当天到期只兜底「只有日期」的任务（有 `due_time` 的交给精确提醒），逾期每天 09:00 催一次、**最多 7 天**（`dueScanOverdueDays`）
  - 任务弹窗提示改为「相对计划开始时刻，无计划日期用截止时刻（无时刻按 09:00）。勾选后不再收系统默认的开始/截止/到期提醒」
  - 校验：`go test -tags sqlite_fts5 ./internal/db/... ./internal/schedule/... ./internal/notify/...` 通过（新增 `TestScanTimeReminders_ExcludesCustomReminderTasks`、`TestScanCustomReminders_BaseFallsBackToDue`、`TestRunDueScan_DateOnlyWindow`）；`vue-tsc --noEmit` 通过

- **AI 工具 `create_task` 补默认时间窗（开始 + 1 小时）**：
  - **问题**：工具描述只说 `scheduled`/`due` 「均可省略」，模型经常只给日期不给截止时刻，建出来的任务是「当天无时刻」，与前端「新建任务」的默认（当前时刻 → 一小时后）不一致
  - **提示词**：`create_task` 的工具描述明确写「省略开始取当前时刻，省略截止取开始 + 1 小时，不要自行编造更远的日期」；`scheduled/due/scheduledTime/dueTime` 四个字段说明同步补默认语义；系统提示新增一条——用户没说截止时间就按默认值处理，并在回复里点明这是默认
  - **实现**：新增 `resolveTaskWindow()`（`internal/server/aitools.go`）统一算默认值并做校验：未给开始 → 今天 + 当前 `HH:mm`（整点 00:00 归一为空 = 无精确提醒）；未给截止 → 开始 + 1 小时，跨零点时截止日顺延；只给日期时截止同日且不设时刻。工具结果额外返回 `scheduledTime`/`dueTime`，模型能确认自己写入了什么
  - **文档**：`docs/02-functional-guide.md` 的 AI 工具表与说明段补默认规则
  - 校验：新增 `TestResolveTaskWindow`（6 个正常用例含跨零点、只给日期、显式截止不被覆盖、00:00 归一；3 个非法用例），`go build ./...`、`go test -run TestResolveTaskWindow ./internal/server/` 通过；`make build` 通过

- **审计页目标列显示可读名，不再只有 id**：
  - 根因：`audit_logs` 只存 `target_type` + `target_id`，前端直接拼成 `job #15`、`task #ai-1796100333537-c7ea7cdc`、`ai_run #754dc850-…`，看不出跑的是哪个定时任务、哪篇任务、哪个会话
  - 迁移 `000013_audit_target_label` 给 `audit_logs` 加 `target_label`（`TEXT NOT NULL DEFAULT ''`，写入时快照、只对新增记录生效、不回填历史）；`db.AuditTargetLabel` 按类型取名并按字截断 80 字：`job`→`jobs.name`、`task`→`tasks.title`、`ai`→`ai_sessions.title`、`user`→`users.name`、`pipeline_run`→`pipeline_runs.name`
  - 各写入点：`job.run.start`（`aijob_exec.go`）/ `job.run.finish`（`aijob_trigger.go`）直接复用 `job.Name` 不额外查库，`notify.inbox` / `notify.email`（`aitools.go`）查用户名，`http.*`（`audit.go`）按路由参数查；`tool` 的 id 本身就是工具名、`ai_run` 只有前端 uuid，都不做快照
  - `AuditView.vue` 目标列改为「名字 + 弱化 id」：名字单行省略、`title` 悬停给全量，uuid 类 id 截 8 位，没有快照的老记录退回 `类型 #id`；`GET /api/audit/export` 同步加 `target_label` 列
  - 顺手修 `http.*` 动作名重复方法：`Route.String()` 自带 `PUT ` 前缀，原逻辑又拼了一次方法名，审计页出现 `PUT PUT /api/ai/sessions/{id}/messages`；现在只留模板路径，`detail.route` 一并归一，历史记录在 `actionLabel` 里展示时也去掉重复前缀（存量行不重写）
  - 校验：`CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/db/... ./internal/server/...` 通过（新增 `TestAuditTargetLabelSnapshot`），`vue-tsc --noEmit` 通过；未重编 `build/workbench`

- **深色界面正文也压暗一档（`--dw-text` #eef1ff → #d6d9e2）**：
  - 上一条只改了文档/代码区；界面本身的标题、行名、按钮文字仍是近纯白，在纯黑底上依旧偏亮
  - 深色令牌 `--dw-text` 改为 `#d6d9e2`（对齐 VS Code Dark+ 的 `#cccccc` 一档，保留一点冷蓝倾向），`--dw-dim` / `--dw-mute` 不变以维持层级
  - 浅色模式不受影响；主按钮、`--dw-code` 等强调色未动
  - 校验：`vue-tsc`、`vite build`、`make build` 通过；dev 复查深色下定时任务列表/详情、文件页、Todo 页可读性与层级正常

- **修复周甘特任务条标题折行**：
  - `.g-bar .bar-title` 的样式规则在前几次布局调整中整段丢失（只剩 `.pct`），标题失去 `white-space: nowrap`，窄条带时折成两行（截图里的「store-leveldb / pinned key」「【逾期跟进】 / sdk 汇报」）
  - 恢复 `.g-bar .bar-title, .gantt-bar .bar-title { flex: 1; min-width: 0; white-space: nowrap; overflow: hidden; text-overflow: ellipsis }`，标题单行省略
  - 校验：`pnpm build`（含 `vue-tsc --noEmit`）通过；已重编 `build/workbench`（未提交）

- **深色模式下文档 / 代码配色改为 VS Code Dark+ 色系**：
  - 原深色前台是霓虹粉彩（标题 `#eef1ff`、正文 `rgba(238,241,255,.58)`、行内代码 `#b8f2ff` 青底青框、语法高亮 `#c9bcff/#8ff0ff/#ffd894/#ffb4d4/#a5ffd8`），在纯黑底上过亮、对比过陡
  - 新增文档专用令牌 `--dw-doc-text / --dw-doc-head / --dw-doc-code / --dw-doc-code-bg / --dw-doc-pre-bg`（浅色默认继承界面色，深色覆盖）：正文 `#c9c9c9`、标题与粗体 `#d4d4d4`、行内代码 `#d7ba7d` + `rgba(255,255,255,.06)` 底且去掉描边、代码块底色 `#17181c`、正文色 `#d4d4d4`
  - 语法高亮换成 Dark+ 令牌：关键字 `#569cd6`、函数 `#dcdcaa`、字符串 `#ce9178`、数字 `#b5cea8`、注释 `#6a9955`、类型 `#4ec9b0`
  - 浅色模式不受影响（新令牌默认指向原 `--dw-dim / --dw-text / --dw-code`）
  - 校验：`vue-tsc`、`vite build`、`make build` 通过；dev 实测深色文档页 —— 正文 `rgb(201,201,201)`、标题 `rgb(212,212,212)`、行内代码 `rgb(215,186,125)`、注释 `rgb(106,153,85)`、字符串 `rgb(206,145,120)`

- **删除未使用的任务卡片组件与其样式**：
  - `components/todo/TaskItem.vue` 仅在 `TodoView` 里 import + 注册，模板中从未渲染（Aurora 重写后任务卡片由 `.td-card` 等承担），连同它的 35 条 `.task-item*` 规则一起删除：`todo.css` 485 → 364 行
  - 删后重跑死类扫描：除动态族（`dot-` / `is-`）与第三方（`hljs-` / `el-`）外没有残留零引用类
  - 校验：`vue-tsc`、`vite build`、`make build` 通过；dev 复查 Todo 四象限/看板/日历渲染正常

- **修复 AI 对话框关闭按钮不水平对齐**：
  - 根因：`.ai-header-actions` / `.ai-icon-btn` 从未写过基础样式，按钮走 UA 默认盒模型（内边距、行高不一）；剧场模式的关闭按钮还是文字 `×`（`.ai-theater-x`，19px 文本基线），与旁边 SVG 图标的盒子对不齐
  - 修复：`desktop.css` 补 `.ai-header-actions { display:flex; align-items:center; gap:6px }` 与 `.ai-icon-btn`（28×28、`inline-flex` 居中、无边框、hover/active 底色）；`AiChat.vue` 剧场模式的 `×` 换成与其它按钮同规格的 SVG 叉号，删除 `.ai-theater-x` 规则
  - 校验：`pnpm build`（含 `vue-tsc --noEmit`）通过；已重编 `build/workbench`（未提交）

- **修复用户消息里的附件图标过大**：
  - `.ai-msg-file` 的 svg 没有尺寸约束，内联 SVG 按默认可视尺寸（300×150）渲染，紫底气泡里出现一个巨大白色文档图标
  - `ai-chat.css` 给 `.ai-msg-file svg` 补 `width/height: 12px`、`flex: none`、`opacity: .9`，与输入框引用 chip（`ai-ctx-icon` 11px / `ai-chip svg` 12px）保持同一套细线文档样式
  - 校验：`pnpm build`（含 `vue-tsc --noEmit`）通过；已重编 `build/workbench`（未提交）

- **图标按钮与卡片圆角对齐原型**：
  - `.icon-btn` 由 26×26 / r8 / 透明改为原型的 32×32 / r10 / 淡底 + 1px 描边（hover 加深描边）；页面头部的导入·清空·导出、首页站内信铃铛等统一到这个尺寸，侧栏头仍是 24px 的紧凑覆盖
  - 卡片圆角 14 → 18（原型 `.card`）：定时任务列表卡与运行面板、任务详情卡、流程图/Inspector/控制台、用户管理右栏三卡、审计表格卡
  - 校验：`vue-tsc`、`vite build`、`make build` 通过；dev 抽查 Todo 四象限（头部三个图标按钮 + 卡片）、审计表格页

- **剩余硬编码颜色收进令牌（样式约定 §12.2 落地）**：
  - `style.css` 的 Markdown 表格与提示文字：表头/单元格底色 `#f5f5f5 → var(--code-bg)`、斑马纹 `#fafafa → rgba(var(--dw-w), .015)`、行 hover `#eff4fa → rgba(124, 92, 255, .06)`、边框 `#ddd / #dcdcdc / #e5e5e5 → var(--border)`、次要文字 `#999 → var(--text-muted)`
  - `ai-chat.css` 的审批与工具状态：成功 `#2e7d32 → var(--dw-ok)`、失败 `#a04040 → var(--dw-err)`、待审批 `#b8860b → var(--dw-warn)`、高亮 `#fff3a0 → rgba(255, 176, 32, .28)`，同步调整描边与底色为 Aurora 语义色
  - `todo.css` 延期提示卡：`#fff3e0 / #e65100 → rgba(255, 176, 32, .14) / var(--dw-warn)`，圆角 4 → 8（并入紧凑圆角档）
  - 校验：`vue-tsc`、`vite build`、`make build` 通过；运行时确认 `--code-bg / --border / --text-muted / --dw-ok / --dw-err / --dw-warn` 全部解析到值

- **样式代码整理：清理死样式 + 落地前端样式约定**：
  - 用「类名在 `src` 中零引用」扫描（排除 `hljs-*` / `el-*` / `dot-*` / `is-*` 等动态或第三方族）找出 102 个死类，删除对应规则：`todo.css` 835 → 485 行、`style.css` 1065 → 998、`mobile.css` 427 → 370，连同上一轮删掉的 `.admin-modal / .modal-body / .gantt-bar / .column-header / .switch-label / .btn-sm / .share-item-* / .tree-*` 共约 620 行
  - 清掉的是历史遗留：旧 Todo 看板/甘特/列表/冲突 diff/popover/旧按钮变体、移动端旧列表行样式、旧分享条目样式、私有弹窗壳
  - `docs/03-design.md` 新增 §12「前端样式约定」：分层（令牌 → 外壳 → 通用控件 → 页面/组件）、颜色只用令牌、尺寸与圆角三档、命名前缀与作用域规则（含「禁止在页面里覆盖全局控件类」「teleport 内容用自有前缀」两条踩坑记录）
  - 校验：`vue-tsc --noEmit`、`vite build`（无 CSS 语法告警）、`make build` 通过；dev 抽查 Todo 四象限/看板/日历、文件树与分享页、定时任务、审计、用户管理，渲染正常

- **日/周/月视图支持键盘左右键切换**：
  - `TodoView` 注册全局 `keydown`：仅在 `/todo` 且日历 tab 激活、非列表视图、编辑弹窗关闭、焦点不在输入框/可编辑区时生效；`ArrowLeft` → 上一个、`ArrowRight` → 下一个（跟随当前视图粒度），并 `preventDefault` 阻止页面横向滚动
  - 与拖拽手势共用 `calPrev/calNext`；`onUnmounted` 移除监听（KeepAlive 场景下不残留）
  - 校验：`pnpm build`（含 `vue-tsc --noEmit`）通过；已重编 `build/workbench`（未提交）

- **任务弹窗尺寸回到原型规格（940×760）+ 原型同步纯色按钮**：
  - 弹窗此前是 `max-width: 1300px / width: 95% / height: 88vh`（ModalShell 改造后固定 1240px），比原型 11 屏 `.task-dialog`（`940×760`、296px 表单列）大了一圈，留白显得空。现改为 `width="940px"` + `height: 760px`（`max-height: 88vh`），表单列仍是 296px
  - `frontend/prototype/desktop-ui.html` / `desktop-ui-light.html`：把主按钮、侧栏 CTA、登录提交、两处发送键、开关开启态、组织勾选、任务勾选框、AI 悬浮球共 12 条规则的 `var(--grad)` 渐变同步为 `var(--v)` 纯色，与实现保持一致
  - 校验：`vue-tsc`、`vite build`、`make build` 通过；dev 打开新建弹窗实测 940×760、296px 表单列，右侧 Markdown 区比例与原型一致

- **日历视图补全悬浮动效**：
  - 此前月条带、单日 chip、日视图事件、周甘特条、全天 chip 基本没有 hover 反馈
  - 统一加过渡（`filter / background-color / outline-color` 160ms）与悬浮态：任务本体加亮 + 强调色 `outline`（不覆盖各自的阴影与左侧色条）；日事件/甘特条悬浮时抬升层级
  - 月视图整格悬浮加淡底（今天格用紫色调）、列表视图行悬浮加强、周视图日期头悬浮加淡底
  - **跨周条带联动高亮**：跨多天的任务在月视图里每周是一段独立元素，此前只亮鼠标下那一段；新增 `hoverBarKey`（`id@起始日`）在 `pointerenter/leave` 时设置，所有同 key 段加 `.is-hover`（加亮 + 强调色描边）一起高亮
  - 校验：`pnpm build`（含 `vue-tsc --noEmit`）通过；已重编 `build/workbench`（未提交）

- **主按钮改纯色（去掉紫青渐变）**：`.btn-primary`（含弹窗变体）、侧栏底部 CTA `.side-cta`、首页 AI 输入框发送键 `.prompt .send`、登录提交 `.login-submit`、AI 悬浮按钮 `.ai-fab` 的背景由 `var(--dw-grad)` 渐变改为 `var(--dw-v)` 纯色紫（hover 仍走 `filter: brightness(1.06)`）；开关开启态（`.switch.on` / `.aj-switch.on` / `.org-row .tick` / 登录页勾选）与任务完成勾选框 `.cb.done` 同步改为纯色；渐变只保留在装饰性元素（品牌标、头像、进度条、环形图、hero 底色）

- **紧凑控件圆角收口到 8px（`.btn` 10px / `.pill` 全圆）**：
  - 一次性按钮类此前各写一套圆角：`.icon-btn` 7、`.q-add` 6、`.json-btn` 4、`.code-btn` 4/6、`.ai-icon-btn` 4、`.tcc-btn` 6、`.seg-btn` 4、`.btn-return` 4、`.preset-btn` 12、`.fp-btn` 12，与公共 `.btn-sm`（8）不成体系
  - 统一规则：标准按钮 `.btn` = 10px，紧凑控件（图标按钮 / 工具栏按钮 / 分段 / 预设 chip / 弹窗小按钮）= 8px，`.pill` 保持全圆。改的是各规则内的 `border-radius`，尺寸、颜色、交互不动
  - 涉及 `desktop.css`、`todo.css`、`JsonViewer.vue`、`CodePreview.vue`、`AiJobsView.vue`、`FilePickerModal.vue`、`TaskConflictCard.vue`、`AiChat.vue`
  - 校验：`vue-tsc --noEmit`、`vite build`、`make build` 通过；dev 抽查定时任务详情（cron 预设 chip）、文件页、Todo 日历按钮，形态正常

- **用户管理三个弹窗改用 `ModalShell` + 桌面弹窗头部统一为一行**：
  - `AdminView.vue` 的「新建用户 / 编辑用户 / 重置密码」原来各写一层 `.modal-mask > .modal-content.admin-modal > .modal-header/.modal-body/.modal-actions`，改为 `<ModalShell title=… width="400px">`（标题走 `title` prop，按钮走 `#actions` 插槽），删除 `.admin-modal` 的两条宽度规则（宽屏 / ≤540px），遮罩点击关闭与 ESC 交由 ModalShell
  - `desktop.css` 的 `.modal-mask:not(.aurora-theme) .modal-header` 补 `display: flex; align-items: center; gap: 10px`——此前只有 padding 没有布局，带多元素的头部（标题 + 状态/关闭）会竖着堆；现在所有桌面弹窗头部都是「标题在左、操作在右」的一行（移动端 `aurora-theme` 不受影响）
  - 校验：`vue-tsc --noEmit`、`vite build`、`make build` 通过；dev 实测用户管理「New User」弹窗（20px 圆角壳 / 头部 / 底部按钮）与账户弹窗（标题 + 副标题纵向排列）均正常

- **日历日/周/月视图支持滑动拖拽切换上/下一个**：
  - `.calendar-scroll-wrapper` 绑定 `pointerdown/pointerup/pointercancel`：横向位移 ≥ 60px 且横向主导（`|dx| > |dy| * 1.5`）时，左滑 → `calNext()`、右滑 → `calPrev()`，按当前视图切换日/周/月
  - 手势排除：任务条/卡片/按钮（`[draggable="true"], .td-mbar, .td-mtask, .td-mmore, .td-dev, .g-bar, button, a`）上的拖拽与点击不触发切换；列表视图不参与
  - 样式：`.calendar-scroll-wrapper { touch-action: pan-y }`，纵向滚动保留、横向手势交给指针事件；`pointercancel` 复位状态
  - **手势提示（对齐浏览器侧滑返回）**：拖动时在对应边缘浮出 44px 圆形箭头（`.td-swipe-hint`，渐变底 + 白色箭头，右滑箭头朝左/左滑朝右），透明度 = `min(1, |dx|/120)`，跟随拖动实时变化；纵向意图更强（`|dy| > |dx|*1.2`）时不显示
  - 校验：`pnpm build`（含 `vue-tsc --noEmit`）通过；已重编 `build/workbench`（需重启）

- **颜色收口到语义令牌 + Todo 任务弹窗改用 `ModalShell`**：
  - **调色板字面量 → 令牌**（66 处）：`#7c5cff / #22d3ee / #ff4d9d / #ffb020` → `var(--dw-v / --dw-c / --dw-p / --dw-y)`（浅色值相同，深色自动跟随）；`#34d399` → `var(--dw-ok)`；`#cf222e / #fde8ea / #fff5f5` → `var(--dw-err)` 与粉底 `rgba(255,77,157,…)`；`#2e7d32` → `var(--dw-ok)`。涉及 HomeView / TodoView / LoginView / AdminView / AuditView / AiJobsView / DefaultLayout / AdminSidebar / ExplorerSidebar / AiJobsSidebar / PipelineGraph / AiComposer / AiRailPanel / MAI
  - **遗留 Material / VS Code 色**：`todo.css` 只读提示条 `#e3f2fd / #1976d2 / #90caf9` → 淡紫 `var(--dw-v)` 系；`#d73a49` 全量（todo.css 8 处、style.css 2 处）→ `var(--dw-err)`；`style.css` 主按钮 hover `#005a9e` → `var(--dw-v)`；`AiChat.vue` 悬浮按钮的蓝渐变 `#007acc → #4d8de0` → `var(--dw-grad)`。剩余 `#007acc` 12 处均为 `var(--accent, #007acc)` 回退值或基础令牌定义，属渐进降级，未动
  - **任务弹窗换壳**：TodoView 原来手写 `.modal-mask / .modal-content / .modal-header / .modal-actions`（radius 8、`rgba(0,0,0,.2)` 阴影，且与全局同名类互相污染），改为 `<ModalShell width="1240px">`——遮罩、ESC、头部、操作条统一；内容类改名到 `.tdlg-*` 命名空间，`desktop.css` 与 `todo.css` 里原先挂在 `#todo-app .modal-*` 下的样式同步改挂到 `.modal-mask:has(.tdlg)` / `.tdlg`（teleport 到 body 后已脱离 `#todo-app` 作用域）；`Ctrl/Cmd+S` 改为 window 级监听（弹窗打开时生效），删除不再使用的 `handleModalKeydown`
  - **弹窗内 pill**：`.pill` 的桌面弹窗变体补齐（`.modal-mask:not(.aurora-theme) .pill` 及 `ok/cool/hot`），此前 teleport 出去后 pill 在弹窗里没有样式
  - 校验：`vue-tsc --noEmit`、`vite build`、`make build` 通过；dev 实测新建/编辑两种形态（296px 表单列 + Markdown 编辑区、底部 删除/取消/保存、ESC 关闭、按钮 34px / radius 10 / 渐变），首页与 Todo 页在浅色下外观无回退

- **月视图格子固定高度：溢出用 `+N more` 兜底，more 永不被裁**：
  - 行高六周等分（`.td-mweek { flex: 1 1 0; min-height: 64px }`）；格内三段：日期数字（绝对定位）/ `.td-mchips`（可压缩、`overflow: hidden`）/ `.td-mmore`（绝对定位贴底，恒定可见）
  - **容量改为实测**：`ResizeObserver` 观察 `.td-mweeks`，直接读每格 `.td-mchips` 的 `clientHeight`，`cap = floor((h + 3) / 19)`（chip 16px + gap 3px）——不再用「行高 − 固定偏移」估算（此前估算偏差导致格子里明明有空位却报 more、且 `+3` 与浮层里 5 项对不上：被裁掉的那个 chip 没被计入）
  - 单元格底部固定留 24px 给 more 行（`padding-bottom: 24px` + `.td-mmore { position:absolute; bottom:4px }`），chips 区高度不随 more 显隐变化，避免容量测量来回抖动
  - `monthWeeks` 相应把「被折叠条带」改为按日记录 `hiddenBars`；折叠数 = 放不下的 chip + hiddenBars
  - 校验：`pnpm build`（含 `vue-tsc --noEmit`）通过；已重编 `build/workbench`（需重启）

- **月视图条带优先级：长任务永远在上（跨度降序）**：
  - 此前 `monthWeeks` 按「开始位置」排序后分道，周内先出现的短任务会占住上面几道，长任务反而被压到下面甚至折叠
  - 改为按跨度降序排序（`endIdx - startIdx` 降序，同跨度按开始位置），再贪心分道——5 天 → 5 天 → 4 天 → 其余进 `+N more`，被折叠的永远是最短的那几条
  - 原型 `todo-month.html` 同步该排序规则
  - 校验：`pnpm build`（含 `vue-tsc --noEmit`）通过；已重编 `build/workbench`（需重启）

- **按钮与表单控件收口到一套（Todo 页此前是独立皮肤）**：
  - **按钮**：`styles/todo.css` 的 `#todo-app .btn/.btn-primary/.btn-secondary/.btn-danger/.btn-ghost/.btn-sm` 覆盖段删除——它的特异性（1,1,0）压过 `desktop.css` 的 `.d-shell .btn*`（0,2,0），导致 Todo 页按钮是「`padding: 5px 12px` / `border-radius: 4px` / 纯色 `--accent` / hover `#005a9e`」，与定时任务、用户管理、审计页的「34px / 10px 圆角 / 渐变主色」同场景不同皮。删除后 Todo 恢复公共皮肤（`.btn-icon` 属图标按钮，单独保留）
  - **补齐公共变体**：新增 `.d-shell .btn-secondary`（透明填充，弹窗「取消」）与 `.d-shell .btn-danger-ghost`（红字 + 描边、hover 粉底）；删掉 `AiJobsView.vue` scoped 里硬编码的 `.btn-danger-ghost { color: #a04040 }`
  - **表单控件**：`.form-input` 原有两份互不相同的 scoped 定义（任务详情 `radius 8 / padding 8-10 / 13px`，用户管理 `radius 3 / padding 6-8 / 12px`，focus 还带旧的蓝色光晕 `rgba(0,122,204,.1)`）。统一为 `desktop.css` 的 `.d-shell .form-input`（`radius 8`、`padding 7px 10px`、12px、focus 用 `--dw-v` + 3px 紫光，`[readonly]` / `textarea` / `.mono` 一并提供），两页 scoped 只留宽度约束（`.aijob-form/.pipe-json` 撑满、`.form-row` 里 `flex: 1`）
  - **审计筛选条**：`.audit-select` / `.audit-input` 改为叠加公共 `.form-input`，只保留 30px 工具条高度与 240px 最小宽度，去掉重复的边框/圆角/focus 定义
  - 校验：`vue-tsc --noEmit`、`vite build`、`make build` 通过；dev 实测 Todo 头部主按钮 `h34 / radius 10px / linear-gradient`（与定时任务页一致）、Todo 弹窗「取消 / 创建」同款几何、审计筛选条与用户管理弹窗输入框统一 8px 圆角

- **文档追平全平台审计与桌面工作台（`docs v2.11`）**：
  - `docs/README.md`：文档版本 → `v2.11`；代码基线补 `000008`–`000012`；迁移基线改 `000012_audit_scope`（12 版本 / 24 脚本）；AI 工具数改 18 个入口（9 个需审批）；§4 更新记录新增 v2.11 行（站内信 / 全平台审计 / 桌面工作台 / 08 号文档）
  - `docs/01-getting-started.md`：SPA 路由清单补 `/audit`；修正 `/jobs` 的移动端口径——与 `PC_TO_MOBILE` 一致，`/jobs`、`/audit` 窄屏回 `/m`
  - `docs/02-functional-guide.md`：能力矩阵两行与脚注同步（`/jobs`、`/audit` 窄屏回移动首页），§10.2 补「用户列显示用户名」
  - `docs/05-operations.md`：日志通道「审计日志」改写为 `audit_logs` 全平台口径 + 180 天保留；新增「审计留存与查询」小节（任务执行 / 失败工具调用 / 按人查写操作三条 SQL + 手工清理）
  - `docs/03-design.md` §5.10/§6.1：`/jobs`、`/audit` 移动端口径与 000007–000012 增量迁移清单
  - `docs/06-schedule-executable-design.md`：现行状态补充调度器 4 个任务（含每日 04:30 `audit_retention`）与审计/站内信口径
  - `docs/08-aijob-notify-audit-design.md`：状态行加 P3，分期表补「全平台审计（已实现）」行
  - 校验：文档内引用的文件均存在（`08` 在 `README` 索引已登记）、无遗留 `000007` 迁移基线与「16 个工具」旧值

- **Todo 页面宽度适配（四象限/看板被 min-content 顶出横向滚动）**：
  - **现象**：四象限视图右侧内容被切掉、整页出现横向滚动（侧栏只露一半），摘要栏也被拉宽到超出窗口
  - **根因**：布局链上多个 flex/grid 容器缺 `min-width: 0`（`.main-panel` 作为 flex 子项不能收缩到内容以下），摘要栏 `.metrics`（4 个指标 + 26px 间距）与 `.sum-progress`（固定 210px）的最小内容宽度把整列顶宽
  - **修复**：`.main-panel`/`.tab-content`/`.td-quad`/`.td-q-cell` 补 `min-width: 0`；`.td-summary` 允许 `flex-wrap: wrap`（行间距 12px）、`.metrics` 可换行
  - **二轮定位（上一轮未生效）**：真正的顶宽源是 grid 轨道写 `1fr`（隐含 `minmax(auto, 1fr)`，下限 = min-content）——`.td-quad` 的 `1fr 1fr` 被长标题/长英文串撑住无法收缩。改为 `repeat(2, minmax(0, 1fr))`（月视图 `td-mweek` 的 7 列同样改 `minmax(0, 1fr)`），并给 `.q-task .n` 加 `overflow-wrap: anywhere`
  - **摘要卡随内容滚动的问题**：`.tab-content` 原为 `overflow: auto`，摘要卡跟着整页滚、顶部被切（原型 09 里 `.content` 不整体滚动，只有泳道内部滚）。改为 `overflow: hidden`，滚动交给 `.q-body` / `.col-body`
  - **三轮定位（摘要卡紧贴边框）**：`.td-summary` 是 `.main-panel` 的直接子元素、位于 `.tab-content`（有 `padding: var(--dw-page-y) var(--dw-page-x)`）之外，因此不受页面内边距约束，左右紧贴主区边缘；原型里摘要在 `.content { padding: 22px 26px }` 内部。修复：`.td-summary` 自带 `margin: 18px var(--dw-page-x) 0`，并用 `.td-summary ~ .tab-content { padding-top: 16px }` 把下方间距定为 16px——原先 `margin-bottom:16` 与 `.tab-content` 的 `padding-top:22` 叠加，实际间距 38px（原型 16px）
  - 校验：真实 dist CSS harness 测量 `scrollWidth == clientWidth`；`pnpm build` 通过；已重编 `build/workbench`（需重启）

- **新建任务默认时间窗：当前时刻 → 一小时后**：
  - `composables/todo/editor.ts` `createTask()`：原来只填日期（`scheduled = due = 今天`、时刻留空 = 无精确时间），现在按打开弹窗的时刻算——`scheduled = 今天 + HH:mm(now)`、`due = HH:mm(now+1h)`，`editingDateRange` 同步为 `[YYYY-MM-DD HH:mm, ...]`，弹窗里两个日期框直接显示这对时间
  - **跨零点**：23:30 新建 → 截止日顺延到次日 00:30（`due` 用 `+1h` 后的日期，不是固定今天）
  - **00:00 约定不变**：时刻落在整点 00:00 时仍归一为空串（无精确提醒），避免午夜提醒风暴
  - 顶栏 / 侧栏 CTA / 象限加号 / 看板列加号 四条新建入口共用 `createTask`，全部生效；编辑已有任务的回填逻辑未动
  - 校验：`vue-tsc --noEmit`、`vite build` 通过；vite dev（:4010 代理到 :8001）打开新建弹窗实测 17:35 → 计划开始 `12-01 17:35`、截止 `12-01 18:35`

- **审计日志用户列显示用户名**：
  - **后端**（`internal/db/inbox_audit.go`）：`AuditLog` 增 `UserName`（`json:"userName"`）；`ListAuditLogs` 改为 `FROM audit_logs a LEFT JOIN users u ON u.id = a.user_id`，带出 `COALESCE(u.name,'')`，筛选条件同步加 `a.` 前缀；CSV 导出增 `user_name` 列
  - **前端**：`AuditLog` 类型加 `userName`，表格「用户」列改为显示用户名（悬停显示 `user #id`）；无对应用户（如未登录的登录尝试）显示 `—`
  - **原型**：15a 表格用户列由数字 id 改为用户名（`Yiie`）
  - **文档**：`docs/02` §10.2 字段说明补「用户列显示用户名」，`docs/03` §6.2 补 JOIN 说明
  - 校验：`go test ./internal/server/ -run "TestHTTPSAudit|TestAuditAPI"` 通过（新增断言 `userName=dave`）；`pnpm build`（含 vue-tsc）通过

- **看板视图对齐原型 09（卡片信息层级 + 已完成折叠 + 底部虚线卡）**：
  - **已完成卡简化**：原型里已完成卡只有 `✓ 已完成` 胶囊 + 时间，不再带优先级/标签/责任人底栏；`done` 卡渲染改为该结构
  - **卡片底栏右侧信息**：原显 `N%`，改为按「逾期 N 天 > N 个附件 > 进度 N%」优先级展示（对应原型 `#标签 / 子项 / 逾期` 的位置），`boardMetaRight()`
  - **进行中卡进度条**：仅在 `progress > 0` 时渲染底部 `.track`（原为恒显示空条）
  - **已完成列折叠**：默认只显示最新 4 条（沿用倒序），底部虚线卡显示 `查看全部 N 项 →`，点击展开/收起（`doneExpanded` + `boardColumnTasks()`）；其他列保持「＋ 添加任务」
  - 样式沿用原型 09 的数值（卡片 10/12 padding、13px 圆角、虚线卡 38px 高、bar 5px），无需改 CSS
  - 校验：`pnpm build`（含 `vue-tsc --noEmit`）通过；已重编 `build/workbench`（需重启）

- **月视图事件配色随主题适配 + 条带与 chip 边距对齐**：
  - **问题**：条带/chip 的配色写死了深色主题的浅色文字（`#cbb9ff`/`#9ff0cc`/`#ffb0cf`），浅色主题下变成「浅底浅字」看不清；跨天条带贴到单元格边缘，而单日 chip 有 6px 内边距，两者左右不齐
  - **配色**：`desktop.css` `:root` 新增 `--td-ev-*` 语义变量（浅色底：深字 + 低饱和底，如 `#4b32c3` on `rgba(124,92,255,.14)`），并在 `@media (prefers-color-scheme: dark)` 里覆盖为原深色主题值；月视图条带/chip 改用变量，字重 500 提升可读性
  - **对齐**：条带 `left/width` 改为 `calc(比例% + 6px)` / `calc(比例% - 12px)`，与 chip 的单元格内边距一致；补 `box-sizing: border-box`
  - 校验：用真实 dist CSS 搭 harness 在浅色主题下截图确认（文字清晰、条带与 chip 左右对齐），确认后删除 harness；`pnpm build` 通过；已重编 `build/workbench`（需重启）

- **修复月视图与列表视图同时渲染、月视图被压到 5 行**：
  - **根因**：`+N more` 的浮层 `<template v-if>` 被插在月视图 `v-else-if` 与列表视图 `v-else` 之间，打断了 `v-if/v-else` 链——列表的 `v-else` 改挂到浮层上，导致「没开浮层」时列表一直渲染，两个视图同时占高度，月视图 6 行被挤成 5 行、条带与 chip 挤压重叠
  - **修复**（`TodoView.vue`）：浮层移到视图链之外（列表视图之后、`.tab-content` 内），视图链恢复 day/week/month/list 四选一；同时清掉一处多余的 `</div>`
  - **顺带修布局**：`.td-mcell` 补 `min-width: 0`（此前 grid 列被单元格内长标题的 min-content 撑到 7×180px，第 7 列周日溢出容器看不到）；`.td-mtask` 补 `flex: none`（否则 flex 收缩把 chip 压扁、文字重叠）；`.td-mweek` 最小行高改为 `calc(70px + var(--band))`（条带层 + 数字行 + 内容各留够空间，不再把 chip 挤到条带上）；`.td-mweeks` 改为纵向滚动
  - **折叠计数**：按日统计（`隐藏条带覆盖该日 + 超出 3 个的 chip`），所以被折叠条带覆盖的每一天都会出现各自的 `+N more`，不再只出现在首日
  - 校验：用真实构建 CSS 搭临时 harness 截图核对（7 列完整、6 行齐全、30/1 各显示 `+1 more`、11 号显示 `+2 more`）；`pnpm build`（含 `vue-tsc --noEmit`）通过；已重编 `build/workbench` 并确认新 UI 嵌入（需重启）

- **AI 审计补齐对话与后台 run，审计页支持展开 detail**：
  - **采集**：`handleAIChat` 创建 run 后写 `ai.chat`（网关、消息条数、run id，不含对话内容）；`aiRunState.flush` 在 `done`/`failed` 终态写 `ai.run.finish`（状态、输出字节数、错误），`running` 快照不记；中间件排除 `/api/ai/chat` 与 `/api/ai/approval`，避免与专门记录重复
  - **界面**：审计页行可点击展开 `detail`（JSON 美化、只读、`pre` 内滚动），便于直接看路由模板/字段名/错误；行悬停与展开态有底色反馈
  - **原型**：15a 增补「对话请求」示例行（`ai_run #…`），与实现动作类型对齐
  - **文档**：`docs/02` §10.2 AI 专项补 `ai.chat` / `ai.run.finish`；`docs/03` §5.8、`docs/08` 全平台采集段同步
  - 校验：`go test ./internal/server/ ./internal/db/` 通过；`pnpm build`（含 vue-tsc）通过

- **页面骨架宽度统一（header / body / 右栏共用一套尺寸）**：
  - **问题**：头部样式统一后，各页主体仍是各自尺寸——内容区左右留白 26（Todo / 定时任务 / 审计）、22（用户管理 / 任务详情）、12·20·16（文件页 tab 栏 / 面包屑 / 状态栏）、38（首页）；且 `AiJobsView`、`AdminView` 的 scoped 根节点残留 `padding: 24px 28px`、`padding: 12px 16px`——这两条与 `desktop.css` 的 `.d-shell .xxx { padding: 0 }` 同权重（0,2,0）但后加载，等于把整页又缩进一次，头部与内容都不在 26px 网格上
  - **尺寸令牌**：`.d-shell` 新增 `--dw-page-x: 26px` / `--dw-page-y: 22px` / `--dw-page-rail: 340px`，头部、主体、页脚统一引用
  - **主体**：`#todo-app .tab-content`、`.jobs-layout`、`.aijobs-scroll`（含 run-view）、`.admin-board > .board`、`.audit-body` 统一 `var(--dw-page-y) var(--dw-page-x)`；右栏 330 / 348 / 286 → `var(--dw-page-rail)`（340）
  - **清除覆盖**：删掉 `AiJobsView` 的 `.aijobs-page { padding: 24px 28px }` 与 `AdminView` 的 `.admin-board { padding: 12px 16px; overflow: auto }`，骨架交回 `desktop.css`
  - **文件页**：tab 栏 12 → 26、面包屑 20 → 26、状态栏 16 → 26，内容边与其它页对齐
  - **首页**：顶栏 64px / 38px 内边距 → 60px / 26px，内容区 38px → 26px
  - **侧栏**：删除 `AiJobsSidebar` / `AuditSidebar` 自己渲染的第二行标题（`定时任务` / `审计` + 分隔线），标题与数量徽标统一由 layout 的 `.sidebar-header` 渲染（与 `EXPLORER` / `TASKS 78` 一致）
  - **路由**：`config.yaml` 补 `"/audit": "__spa__"`（此前访问 `/audit` 落到 API 兜底，返回裸 JSON）
  - 校验：`vue-tsc --noEmit`、`vite build` 通过；浏览器实测 `/`、`/file`、`/todo`、`/jobs`、`/admin`、`/audit` 六屏 head.x=337、标题 x=363、主体 padding 22/26、右栏 340

- **审计扩展到全平台操作（含 AI），补分类、网段与 180 天保留**：
  - **采集方式**：新增 `auditHTTPMiddleware`（`internal/server/audit.go`，挂在全局中间件链，鉴权后执行）——记录所有 `POST/PUT/PATCH/DELETE`；GET 只记 `export` 类，列表/预览不记；审计自身查询与站内信已读标记不记。`action=http.<method> <route 模板>`，`trigger=http`，`status` 记 HTTP 码
  - **分类**：迁移 `000012_audit_scope` 给 `audit_logs` 加 `category` / `ip` 与 `(org_id,category,id DESC)` 索引；按路径首段映射 `auth`/`user`/`file`/`task`/`share`/`ai`/`job`/`system`，历史行回填（`job.*`→job、`notify.*`→system）
  - **AI 专项**：`execAITool` 每次调用写 `tool.<name>`（参数键、结果字节数、错误、耗时）；`handleAIApproval` 写 `ai.approval`（`allow` / `allow-session` / `deny`）
  - **隐私边界**：`detail` 只放路由模板/方法/状态码/耗时/JSON 顶层字段名与错误文本，不落请求体与响应体原文；IP 只存网段（IPv4 /24、IPv6 /48），由 `maskClientIP` 处理
  - **保留**：`PurgeAuditLogs` + `schedule.NewAuditRetentionJob`（每天 04:30）清理 180 天前记录；`server.New` 启动时也清一次（调度关闭时的兜底）
  - **接口与界面**：`/api/audit`、`/api/audit/export` 增加 `category` 过滤，CSV 增列 `category`/`ip`；审计页「类型」改为分类下拉、表格加「分类」列（AI/定时任务/任务/认证着色），动作文案支持 `http.*` / `tool.*` / `ai.approval`，侧栏补采集口径与 180 天保留；原型 15a 同步（分类列、分类筛选、采集口径、保留策略、8 类示例行）
  - **文档**：`docs/02` §10.2 改写为全平台审计（覆盖范围/字段/隐私/保留）、限制汇总更新；`docs/03` §5.8 补中间件说明、§6.2 `audit_logs` 行补列；`docs/08` 数据模型与全平台采集章节更新
  - 校验：`go test ./internal/db/ ./internal/server/ ./internal/schedule/` 全绿（新增 `TestHTTPSAuditMiddleware` 断言写请求留痕、读请求不留痕、只存字段名不泄露值；`TestPurgeAuditLogs`）；`pnpm build`（含 vue-tsc）通过

- **月视图设计原型独立成文件（`frontend/prototype/todo-month.html`）**：
  - **背景**：月视图条带布局在实现里反复调不干净（日期被条带挤下去、行高不齐），改为先出独立静态原型定稿再回填实现
  - **原型内容**：完整 2026-12 月视图（6 周），含跨整月长任务、3 条同跨度任务（超出 3 道折叠 `+N`）、单日 chips、今天徽标；数据与真实截图一致
  - **设计要点**：1px 细网格线代替圆角卡片；日期数字**绝对定位在单元格行首**（各周同一基线，不参与条带占位）；条带层固定在数字行下方（`BAND_TOP=22px`，道高 18px），淡色底 + 同色系文字 + 前导圆点；跨周只在实际首尾处圆角，延续侧外溢连成一条；单日 chip 同风格，窄宽度下文字省略
  - **验证**：用 IDE 内置浏览器截图核对；CDP 量取 `.month-head` 与 `.week` 均为 1178px、7 列各 168px，头部与日期列对齐
  - **已回填实现**（`calendar.ts` `monthWeeks` + `TodoView.vue` + `desktop.css`）：每周条带最多 3 道、单格最多 3 个 chip，超出部分（含被折叠的条带，按覆盖日计）折叠为 **`+N more`**；点击在按钮下方弹出当日全部任务浮层（`.td-daypop`，列出覆盖该日的条带 + 单日 chip，点条目直接打开任务，点遮罩关闭）；条带 `top = 22 + lane*18`，日期数字绝对定位行首、单元格 `padding-top: calc(22px + var(--band))`
  - **原型同步**：`todo-month.html` 增加同样的 `+N more` 按钮与浮层交互（点击已在内置浏览器验证）

- **看板视图按创建时间倒序（最新在最上）**：
  - `board.ts` `getTasksByStatus`：标签筛选后按 `createdAt` 降序，`createdAt` 相同或缺失时回落 `sortOrder` 降序（本地新建、尚未回读服务端的任务）
  - 仅影响展示顺序，不改变 `sort_order` 落库与拖拽逻辑
  - 校验：`pnpm build`（含 `vue-tsc --noEmit`）通过；已重编 `build/workbench`（需重启进程生效）

- **页面头部统一为 `PageTopbar`（原型共用一个 `.topbar`，实现此前拆成了 6 套）**：
  - **问题**：原型各屏头部是同一份 `.topbar`（60px / padding 0 26 / 底部分隔线 / 标题 15.5px 650 / 说明 11px），但增量移植时各页各写一套——Todo `.td-topbar`（60px、26px 内边距、有分隔线）、定时任务列表 `.aj-topbar`（`padding: 16px 26px 0`、无分隔线、标题 15px）、任务详情 `.aijobs-head`（`h2 16px + p`，完全另一套字号）、用户管理 `.adm-topbar`（14/22 内边距、标题 16px）、审计 `.audit-head`（塞在 24/28 页面内边距里、无分隔线、`h2 16px`），高度 44–60 不一、标题字号 15/15.5/16px 不一，页面底部主体内边距也各是 22/26、18/26/22、14/22、24/28
  - **新增** `frontend/src/components/shell/PageTopbar.vue`：`title` / `subtitle` 两个 prop + 默认插槽放右侧操作区；样式收进 `styles/desktop.css` 的 `.d-shell .page-head`（`min-height: 60px`、`gap: 14px`、`padding: 12px 26px`、`border-bottom: 1px solid var(--dw-line-soft)`、`background: var(--dw-topbar)`、`.ttl` 15.5px/650、`.crumbs` 11px 单行省略），窄屏（≤900px）自动折行
  - **替换**：`TodoView.vue`（标题/范围 + 导入·清空·导出 + 视图分段 + 新建，逻辑不变）、`AiJobsView.vue` 列表屏（标题/说明 + 搜索框 + 新建）与详情/运行屏（原来的 `h2 + p` 改为 `headTitle` / `headSubtitle` 两个 computed，覆盖运行视图、新建、编辑三种形态）、`AdminView.vue`、`AuditView.vue`
  - **审计页顺带**：页面从「内边距里放头部」改为 `PageTopbar` + `.audit-body`（`flex: 1` + 18/26/22 内边距）承载过滤条与表格，头部与其它屏同高同分隔线
  - **删除**旧头部样式：`.td-topbar`、`.aj-topbar`、`.aijobs-head` / `.aijobs-head h2` / `.aijobs-status`、`.adm-topbar`、`.audit-head`（保留列表搜索框 `.aj-search`、详情按钮组 `.aijobs-head-actions`）
  - **不动的两处**：首页工作台头（品牌 + 全局搜索 + 站内信 + 头像，原型里本就不是 `.topbar`）与文件页标签栏（44px + 面包屑 + 状态栏，原型 04 同构）；移动端已有统一的 `.m-page-header`，未改
  - 校验：`vue-tsc --noEmit` 通过；界面渲染未在本环境验证

### Fixed

- **`query_activity` 没进工具表，保存观察型任务报 `unknown tool "query_activity"`**：实现时只在 `aiactivity.go` 定义了 `activityTool()`，`aiTools` 里那次插入因锚点后多了空行而**静默失败**（`strings.replace` 未命中却未校验），导致工具从未注册；`aiToolByName` 查不到，`checkToolAllowWrite` 直接判未知工具。补注册 + 加回归测试 `TestQueryActivityRegistered`（断言工具在表里、且观察型 Definition 能过保存校验），避免同类静默失败再次发生
  - 教训：脚本化改代码后必须断言替换命中，不能只看构建通过——`query_activity` 的单测都是直接调 `execQueryActivity`，绕过了注册表，所以全绿也没发现

### Fixed

- **`run.json` 的步骤是转义字符串而不是结构化字段**：`jobRunFileRun.Steps` 原为 `string`，回填时直接塞了库里的 `steps_summary`（本身就是 JSON 文本），于是整段明细被二次转义成一个超长字符串，`output` 反而只剩「## 执行步骤」的骨架
  - 改为 `steps []slimStep`：每步只留 `id`/`uses`/`status`/`durationMs`/`attempt(s)`，`output`/`reasoning`/`log` 不重复进 `run.json`（明细在同目录 `steps.json`）
  - 执行结束时由 `writeRunArtifact` 用 `slimSteps(res.Steps)` 填充；`stepsSummary` 字段彻底移除
  - 存量 65 个 `run.json` 用 `scripts/normalize-run-json.py` 规范化：解析旧字符串 → 明细写 `steps.json` → `run.json` 换成骨架数组 → 旧 `output` 若是骨架则提升为该步真实正文（57 个转换、8 个本就无该字段、0 失败）
  - 校验：`TestRenderJobRunJSONStructure`（steps 是数组、无 `stepsSummary`、明细不重复）、`TestParseJobRunJSONToleratesLegacy`（旧文件仍可读）

### Changed

- **邮箱成为用户唯一键且必填**
  - 迁移 `000023_users_email_key`：现有邮箱统一小写去空格；空邮箱回填 `<name>@workbench.local`（本地 `admin` 已回填，可在设置里改）；建唯一索引 `idx_users_email`
  - `db.CheckEmail`：必填 + 格式校验（单个 `@`、域名含点、无空白），`NormalizeEmail` 统一小写；`ErrEmailRequired/ErrEmailInvalid/ErrEmailTaken`
  - `CreateUser` / `UpdateUserEmailByID` 强制校验并查重（`EmailTaken` 支持排除自己）；清空邮箱现在会被拒绝
  - 登录改为**只认邮箱**（`POST /api/login {email, password}`，大小写不敏感，不再需要 `orgId`）；`/api/set-password` 同样以邮箱定位账号，首次初始化新增 `email` 与可选 `name`（缺省取邮箱前缀）
  - `UpsertUser` 保留给种子/测试，内部派生 `<name>@seed.local`；生产初始化走新增的 `UpsertUserWithEmail`
  - 管理端：创建用户必填邮箱；改邮箱不能清空；冲突分别返回 `email already used`
  - 前端：登录表单改「邮箱」+ `type=email`；`authApi.login(email, password)`
  - 校验：`TestHandler_Login` / `TestHandler_LoginWithoutOrg` / `TestHandler_SetPassword_*` / `TestHandler_AdminCreateUser` / `TestHandler_AdminUpdateUser` 同步；删除已不可能出现的「无邮箱跳过邮件」用例

### Added

- **任务邮件抄送：直接在 users 表里选人**
  - `jobs.notify_json` 增加 `cc: [userID…]`（与 `email` 同结构），不新增关系表——抄送对象就是同组织的真实用户
  - 保存时校验：去重、排除本人、最多 10 人、必须同组织（`validateJobCC` + `db.CountOrgUsers`）
  - 投递时 `jobCCUsers` 解析：同组织 + 有邮箱才发；没邮箱的进审计 `cc.skipped`，不阻塞主收件人
  - 邮件：`schedule.UserNotifyEvent.CC` → `EmailNotifier.send(..., cc)`，逐个 `RCPT TO` + `Cc:` 头（仅定时任务结果邮件带，任务到期/提醒邮件仍只发本人）
  - 站内信：抄送对象各收一条 `抄送 · <任务名>` 的副本（`source=job_run`，可追溯）
  - 界面：`/jobs` 表单新增「邮件抄送」选择器（同组织用户，无邮箱的置灰），`PUT` 时随 `notify` 一起提交；用户目录接口 `GET /api/users/directory` 只回 id / 名字 / 是否有邮箱
  - 校验：`TestValidateJobCC`（同组织/本人/跨组织/超量）、`TestJobCCResolution`（有邮箱解析、无邮箱跳过）、`TestBuildMailCC`（Cc 头有无）、`TestCCInboxSubject`

- **任务定义的「能力别名」：`files` / `web_search` / `sandbox`**
  - 起因：MCP 工具名随部署变化（`mcp_exa-websearch_web_search_exa`、`mcp_tavily_*`），沙箱开关与否也影响 `run_code` 是否存在；模板里写死具体名字换机器就失效
  - `Server.expandToolAliases`：`files` → `read_file`/`write_file`/`search_files`/`list_dir`；`sandbox` → `run_code`（沙箱未启用则展开为空）；`web_search` → 所有 `mcp_*` 且名字含 `search` 的工具；其余名字原样保留（未知名仍由校验报 `unknown tool`）
  - 展开点：`validateAIJobDefinition`（工具白名单与 allowWrite）、`runLLMStep`（注入给模型的工具表）、`defHasWrite`（写副作用判定，别名含写工具时任务不自动重试）、`checkToolAllowWrite`（allowWrite 里的别名同样展开）
  - 观察型模板改用别名：`tools: [recall, query_activity, remember, files, web_search, sandbox]`、`allowWrite: [files, web_search, sandbox]`、`maxRounds: 8`；prompt 说明「需要外部信息用 web_search 核实、需要计算用 sandbox、结论要留档用 write_file」
  - 校验：`TestExpandToolAliases`（四类展开、不误带非检索 MCP、沙箱开关影响、去重与未知名保留）、`TestDefinitionWithToolAliases`（别名过校验、`files` 能授权 `write_file`、无 allowWrite 时拒绝）、`TestDefHasWriteWithAliases`（`files` 视为写）

### Changed

- **回退「过程数据文件化」：正文回到数据库，`/.agent` 目录不再使用**
  - 对话：重建 `ai_session_messages`（迁移 `000023`），从 `/.agent/sessions/*.json` 导回 **158 条消息**；`/api/ai/sessions` 回到「库里读正文、库里写正文」，文件写入与删除逻辑全部移除
  - 任务执行：`job_runs.output` 恢复写入与读取（4KB 截断），从 64 个 `run.json` 导回正文；不再写 `run.json` / `steps.json` / `job.json`
  - 编排明细：`pipeline_runs.steps` 恢复完整步骤（从 `steps.json` 导回 1 条，其余 37 条本就是全量），删除 `payload_path` 与读取合并逻辑
  - 记忆：回到 `job_state`（`update_state` 工具 + 执行前注入），观察型模板改回 `query_activity` + `update_state`，去掉 `read_file` / `write_file` 与 `context.memory`
  - 站内信落点回到 `/jobs?id=N`，回复不再带记忆文件；RAG 恢复「隐藏目录一律跳过」，去掉 `.agent` 例外与 `/runs/` 载荷判断
  - 删除的模块：`agentdir.go`、`aisession_files.go`、`aisession_store.go`、`aijob_artifacts.go`、`jobrun_file.go`、`pipeline_payload.go`、`session_sync.go` 及对应测试；`-sync-sessions` / `-sync-job-runs` 开关一并移除
  - 库结构：`jobs` / `job_runs` / `pipeline_runs` / `ai_sessions` 删掉 `file_id`、`artifact_path`、`payload_path`；`schema_migrations` 回到 23
  - 磁盘：`preview/cm/.agent`、`preview/cm/yiiewang/.agent` 已删除（共 4.3 MB / 141 个文件），数据先导回库再删
  - 校验：`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 与 `pnpm build` 全绿；抽查会话 12 个、消息 158 条、任务执行正文 64 条、编排 92 条均在库

- **`.agent` 目录完整重构：按对象组织 + 统一 12 位 file_id**
  - 结构：`jobs/<jobFileID>/{job.json, memory.md, runs/<runFileID>/{run.json, steps.json}}`、`pipelines/<fileID>.json`（仅独立编排）、`sessions/<fileID>.json`；一次执行的“结果 + 每步明细”进同一目录，不再分居 `jobs/` 与 `pipelines/` 两棵树
  - id 统一：`jobs` / `job_runs` / `pipeline_runs` 各加 `file_id`（迁移 `000025`，12 位 base32，`file_id <> ''` 的部分唯一索引）；会话 16 位统一成 12 位；主键不变（整数/UUID 仍是内部键，只用于文件名的是 `file_id`）
  - 域：个人任务 `<org>/<user>/.agent`、公共任务 `<org>/.agent`（取消 `_global`）；任务已删的孤儿执行落 `jobs/_orphan/<runFileID>/`
  - 新增 `job.json`（定义快照，执行后刷新，标注“以库为准”）与 `.agent/README.md`（首次写入时生成的一次性自述）
  - 执行结束写 `run.json`；编排过程写 `runs/<runFileID>/steps.json`（任务内）/ `pipelines/<fileID>.json`（独立编排）；读取仍走库里的 `artifact_path` / `payload_path`
  - 数据搬迁一次性完成：`scripts/migrate-agent-layout.py`、`scripts/migrate-run-artifacts.py`；本地 `moved=55/pruned=4` + `moved=12/skipped=46`，最终 65 个 `run.json`、10 个会话、6 个 `job.json`，`_global` 已删除
  - 顺带修正公共任务数据：`jobs.org_id = 0`（每日工作总结）改为所属机构，否则产物无处归属
  - 校验：`TestAgentLayout`（路径与 12 位命名）、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`、`TestJobRunArtifactWriteAndHydrate` / `TestJobRunArtifactGlobalRoot`（机构域读取）；`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 全绿

- **决策记录：观察型任务不预置**（2026-12-08）：明确由用户在 `/jobs` 点「模板 → 观察型」创建，服务端不在启动时幂等建任务。理由：创建即授权；启动预置会在未同意前消耗 token，且删除后会被重建。已写入 `docs/09` §7 判据第 4 条。本轮无代码改动

### Fixed

- **`run.json` 的步骤是转义字符串而不是结构化字段**：`jobRunFileRun.Steps` 原为 `string`，回填时直接塞了库里的 `steps_summary`（本身就是 JSON 文本），于是整段明细被二次转义成一个超长字符串，`output` 反而只剩「## 执行步骤」的骨架
  - 改为 `steps []slimStep`：每步只留 `id`/`uses`/`status`/`durationMs`/`attempt(s)`，`output`/`reasoning`/`log` 不重复进 `run.json`（明细在同目录 `steps.json`）
  - 执行结束时由 `writeRunArtifact` 用 `slimSteps(res.Steps)` 填充；`stepsSummary` 字段彻底移除
  - 存量 65 个 `run.json` 用 `scripts/normalize-run-json.py` 规范化：解析旧字符串 → 明细写 `steps.json` → `run.json` 换成骨架数组 → 旧 `output` 若是骨架则提升为该步真实正文（57 个转换、8 个本就无该字段、0 失败）
  - 校验：`TestRenderJobRunJSONStructure`（steps 是数组、无 `stepsSummary`、明细不重复）、`TestParseJobRunJSONToleratesLegacy`（旧文件仍可读）

### Changed

- **邮箱成为用户唯一键且必填**
  - 迁移 `000023_users_email_key`：现有邮箱统一小写去空格；空邮箱回填 `<name>@workbench.local`（本地 `admin` 已回填，可在设置里改）；建唯一索引 `idx_users_email`
  - `db.CheckEmail`：必填 + 格式校验（单个 `@`、域名含点、无空白），`NormalizeEmail` 统一小写；`ErrEmailRequired/ErrEmailInvalid/ErrEmailTaken`
  - `CreateUser` / `UpdateUserEmailByID` 强制校验并查重（`EmailTaken` 支持排除自己）；清空邮箱现在会被拒绝
  - 登录改为**只认邮箱**（`POST /api/login {email, password}`，大小写不敏感，不再需要 `orgId`）；`/api/set-password` 同样以邮箱定位账号，首次初始化新增 `email` 与可选 `name`（缺省取邮箱前缀）
  - `UpsertUser` 保留给种子/测试，内部派生 `<name>@seed.local`；生产初始化走新增的 `UpsertUserWithEmail`
  - 管理端：创建用户必填邮箱；改邮箱不能清空；冲突分别返回 `email already used`
  - 前端：登录表单改「邮箱」+ `type=email`；`authApi.login(email, password)`
  - 校验：`TestHandler_Login` / `TestHandler_LoginWithoutOrg` / `TestHandler_SetPassword_*` / `TestHandler_AdminCreateUser` / `TestHandler_AdminUpdateUser` 同步；删除已不可能出现的「无邮箱跳过邮件」用例

### Added

- **任务邮件抄送：直接在 users 表里选人**
  - `jobs.notify_json` 增加 `cc: [userID…]`（与 `email` 同结构），不新增关系表——抄送对象就是同组织的真实用户
  - 保存时校验：去重、排除本人、最多 10 人、必须同组织（`validateJobCC` + `db.CountOrgUsers`）
  - 投递时 `jobCCUsers` 解析：同组织 + 有邮箱才发；没邮箱的进审计 `cc.skipped`，不阻塞主收件人
  - 邮件：`schedule.UserNotifyEvent.CC` → `EmailNotifier.send(..., cc)`，逐个 `RCPT TO` + `Cc:` 头（仅定时任务结果邮件带，任务到期/提醒邮件仍只发本人）
  - 站内信：抄送对象各收一条 `抄送 · <任务名>` 的副本（`source=job_run`，可追溯）
  - 界面：`/jobs` 表单新增「邮件抄送」选择器（同组织用户，无邮箱的置灰），`PUT` 时随 `notify` 一起提交；用户目录接口 `GET /api/users/directory` 只回 id / 名字 / 是否有邮箱
  - 校验：`TestValidateJobCC`（同组织/本人/跨组织/超量）、`TestJobCCResolution`（有邮箱解析、无邮箱跳过）、`TestBuildMailCC`（Cc 头有无）、`TestCCInboxSubject`

- **任务定义的「能力别名」：`files` / `web_search` / `sandbox`**
  - 起因：MCP 工具名随部署变化（`mcp_exa-websearch_web_search_exa`、`mcp_tavily_*`），沙箱开关与否也影响 `run_code` 是否存在；模板里写死具体名字换机器就失效
  - `Server.expandToolAliases`：`files` → `read_file`/`write_file`/`search_files`/`list_dir`；`sandbox` → `run_code`（沙箱未启用则展开为空）；`web_search` → 所有 `mcp_*` 且名字含 `search` 的工具；其余名字原样保留（未知名仍由校验报 `unknown tool`）
  - 展开点：`validateAIJobDefinition`（工具白名单与 allowWrite）、`runLLMStep`（注入给模型的工具表）、`defHasWrite`（写副作用判定，别名含写工具时任务不自动重试）、`checkToolAllowWrite`（allowWrite 里的别名同样展开）
  - 观察型模板改用别名：`tools: [recall, query_activity, remember, files, web_search, sandbox]`、`allowWrite: [files, web_search, sandbox]`、`maxRounds: 8`；prompt 说明「需要外部信息用 web_search 核实、需要计算用 sandbox、结论要留档用 write_file」
  - 校验：`TestExpandToolAliases`（四类展开、不误带非检索 MCP、沙箱开关影响、去重与未知名保留）、`TestDefinitionWithToolAliases`（别名过校验、`files` 能授权 `write_file`、无 allowWrite 时拒绝）、`TestDefHasWriteWithAliases`（`files` 视为写）

### Changed

- **回退「过程数据文件化」：正文回到数据库，`/.agent` 目录不再使用**
  - 对话：重建 `ai_session_messages`（迁移 `000023`），从 `/.agent/sessions/*.json` 导回 **158 条消息**；`/api/ai/sessions` 回到「库里读正文、库里写正文」，文件写入与删除逻辑全部移除
  - 任务执行：`job_runs.output` 恢复写入与读取（4KB 截断），从 64 个 `run.json` 导回正文；不再写 `run.json` / `steps.json` / `job.json`
  - 编排明细：`pipeline_runs.steps` 恢复完整步骤（从 `steps.json` 导回 1 条，其余 37 条本就是全量），删除 `payload_path` 与读取合并逻辑
  - 记忆：回到 `job_state`（`update_state` 工具 + 执行前注入），观察型模板改回 `query_activity` + `update_state`，去掉 `read_file` / `write_file` 与 `context.memory`
  - 站内信落点回到 `/jobs?id=N`，回复不再带记忆文件；RAG 恢复「隐藏目录一律跳过」，去掉 `.agent` 例外与 `/runs/` 载荷判断
  - 删除的模块：`agentdir.go`、`aisession_files.go`、`aisession_store.go`、`aijob_artifacts.go`、`jobrun_file.go`、`pipeline_payload.go`、`session_sync.go` 及对应测试；`-sync-sessions` / `-sync-job-runs` 开关一并移除
  - 库结构：`jobs` / `job_runs` / `pipeline_runs` / `ai_sessions` 删掉 `file_id`、`artifact_path`、`payload_path`；`schema_migrations` 回到 23
  - 磁盘：`preview/cm/.agent`、`preview/cm/yiiewang/.agent` 已删除（共 4.3 MB / 141 个文件），数据先导回库再删
  - 校验：`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 与 `pnpm build` 全绿；抽查会话 12 个、消息 158 条、任务执行正文 64 条、编排 92 条均在库

- **`.agent` 目录完整重构：按对象组织 + 统一 12 位 file_id**
  - 结构：`jobs/<jobFileID>/{job.json, memory.md, runs/<runFileID>/{run.json, steps.json}}`、`pipelines/<fileID>.json`（仅独立编排）、`sessions/<fileID>.json`；一次执行的“结果 + 每步明细”进同一目录，不再分居 `jobs/` 与 `pipelines/` 两棵树
  - id 统一：`jobs` / `job_runs` / `pipeline_runs` 各加 `file_id`（迁移 `000025`，12 位 base32，`file_id <> ''` 的部分唯一索引）；会话 16 位统一成 12 位；主键不变（整数/UUID 仍是内部键，只用于文件名的是 `file_id`）
  - 域：个人任务 `<org>/<user>/.agent`、公共任务 `<org>/.agent`（取消 `_global`）；任务已删的孤儿执行落 `jobs/_orphan/<runFileID>/`
  - 新增 `job.json`（定义快照，执行后刷新，标注“以库为准”）与 `.agent/README.md`（首次写入时生成的一次性自述）
  - 执行结束写 `run.json`；编排过程写 `runs/<runFileID>/steps.json`（任务内）/ `pipelines/<fileID>.json`（独立编排）；读取仍走库里的 `artifact_path` / `payload_path`
  - 数据搬迁一次性完成：`scripts/migrate-agent-layout.py`、`scripts/migrate-run-artifacts.py`；本地 `moved=55/pruned=4` + `moved=12/skipped=46`，最终 65 个 `run.json`、10 个会话、6 个 `job.json`，`_global` 已删除
  - 顺带修正公共任务数据：`jobs.org_id = 0`（每日工作总结）改为所属机构，否则产物无处归属
  - 校验：`TestAgentLayout`（路径与 12 位命名）、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`、`TestJobRunArtifactWriteAndHydrate` / `TestJobRunArtifactGlobalRoot`（机构域读取）；`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 全绿

- **会话正文不再入库：文件成为唯一事实来源（不做兼容）**
  - 迁移 `000022_drop_session_messages` 删除 `ai_session_messages`；`ai_sessions` 只留 `title`/`file_id`/时间/`summary`/`summary_upto`
  - 消息读写迁到 `server/aisession_store.go`：`PUT /messages` 在文件上做增量（按 `clientMsgId` 覆盖/追加、`truncateAfter` 截断、锚点不存在回 404），写完再刷 `updated_at`；`GET` 详情从文件读正文
  - 列表与压缩摘要仍走库（小字段）；活动查询 `chats` 改为「按 `updated_at` 收窄会话 → 读文件里的 user 消息」
  - `DeleteAISession` 只删元数据，文件由 `removeSessionFile` 删；`CreateAISession` 返回 `(id, fileId)`
  - 修一个越权写风险：`userRootByOwner` 在属主被删除（`GetUserNames` 返回空名）时不再退化成 `preview/<org>/`，回填时按「跳过」计数
  - 存量已于本地库执行：`sessions: total=11 written=9 skipped=2 failed=0`（2 个属主已删除）；顺带清掉误写到 `preview/cm/.agent` 的 2 个文件与 1 个孤儿文件
  - 校验：`TestAISessionCRUD`/`TestAISessionSummaryAndTouch`（元数据与 touch 语义）、`TestApplyMessageUpsert`（追加/覆盖/截断/锚点未命中/不改入参）、`TestHandler_AISessionMessages`（接口层往返与 404）、`TestSessionFileLifecycle`、`TestBackfillSessionFiles`

- **存量会话回填 + 维护开关 `-sync-sessions`**
  - `./workbench -sync-sessions`：只做回填，不启动 HTTP/调度，打印 `total/written/skipped/failed`；实现为 `server.BackfillSessionFiles`（复用 `syncSessionFile`，幂等，重复执行只覆盖不新增）
  - 新增 `db.ListAISessionRefs`（跨用户取会话定位信息）与 `syncSessionFile`（返回相对路径，接口与回填共用）
  - 已在本地库执行：11 个会话 → `/.agent/sessions/<fileId>.json`（43KB–435KB），`fileId` 由迁移 `000021` 回填
  - 校验：`TestBackfillSessionFiles`（全量写入、文件数与后缀、二次执行幂等）

- **会话文件改用短 ID 命名（不再用标题）**
  - 迁移 `000021_session_file_id`：`ai_sessions.file_id`（存量用 `randomblob(8)` 回填并建唯一索引）；新会话由 `newSessionFileID()` 生成 12 位小写 base32（字符集去掉 `l/o/0/1`，60 bit 熵）
  - 文件路径 `/.agent/sessions/<fileId>.json`；标题继续留在 JSON 的 `name` 里，随时可改而不影响文件名；`fileId` 同时下发到接口与文件内容
  - 早期按标题命名的 `<id>-<slug>.md` / `.json` 在下次写入时清理
  - 校验：`TestNewSessionFileID`（定长、字符集、千次不重复）、`TestSessionDataPath`（用 fileId、缺失退化为数字 id）、`TestSessionFileLifecycle` 同步更新

- **过程数据根目录改名并隐藏：`/.agent/`（原 `/workbench/`）**
  - 名字与仓库/产品重名容易混淆，改为点号开头；命中 `server.hidden: [".*"]` 默认不出现在文件树
  - `/api/tree` 新增 `showHidden=1`；侧栏头部加「眼睛」按钮切换，偏好存 `localStorage['wb-show-hidden']`，切换后整树重载（`treeStore.reset()` 后重读根）
  - 开关状态可见化：按钮加激活态（`.icon-btn.active`，紫色描边）、`aria-pressed`、title 标注当前状态；切换后 toast 反馈，且当 `/.agent` 尚未生成时提示「还没有内容，跑一次任务或发一条消息后出现」——避免"点了没反应"的误判
  - 目录结构：`jobs/<id>-<slug>/{memory.md,runs/<runId>/output.md}`、`pipelines/<runId>/steps.json`、`sessions/<id>-<slug>.md`、`skills/`（预留）
  - **对话写入文件（不再是"预留导出"）**：会话消息保存成功后覆盖写 `/.agent/sessions/<id>-<slug>.json`，压缩后同步更新，删除会话时一并删文件；库仍是唯一事实来源，文件是镜像
  - **格式为 JSON 而非 Markdown**：`{schema:"workbench.conversation", schemaVersion:1, exportedAt, data:{conversation:{id,name,createdAt,lastMessageAt,summary,summaryUpto,messageCount,messages[]}}}`；`messages[]` 保留 `role` / `content` / `clientMsgId` / `createdAt` / `extras`（工具调用、引用文件等），比 Markdown 保真且可被程序再消费（导出、迁移、切片）。消息读取补 `createdAt`；旧版 `.md` 镜像在下次写入时自动清理
  - 索引与感知口径：`memory.md` 与 `sessions/*.json` 进 RAG；`pipelines/**` 与 `**/runs/**` 跳过；`query_activity(files)` 额外跳过会话镜像（每条消息都在变，不算「动静」）
  - 修一个隐藏目录带来的回归：RAG 遍历原本跳过所有点号目录，会让 `/.agent` 里的记忆与对话永不进索引；抽出 `shouldSkipEntry` 对 `.agent` 开例外（其它点号目录仍跳过），并补 `TestShouldSkipEntry` / `TestProcessPayloadPath`
  - 校验：`TestRenderSessionMarkdown`（标题/摘要/角色映射/空消息跳过）、`TestSessionDataPath`、`TestSessionMarkdownLifecycle`（落盘内容与删除）；`TestWorkbenchLayout` 等路径断言同步到 `/.agent`

- **用户工作区目录规范：过程数据统一收敛到 `/workbench/`**
  - 布局：`/workbench/jobs/<id>-<slug>/memory.md`、`.../runs/<runId>/output.md`、`/workbench/pipelines/<runId>/steps.json`，`sessions/` 与 `skills/` 预留
  - 记忆路径改由系统生成（`context_json.memory` 可覆盖），执行前注入 prompt；模板不再写死 `/memory/...`（该目录是用户自己的笔记，已有真实内容，不混入系统数据）
  - RAG 跳过载荷子树（`pipelines/**`、`**/runs/**`），`memory.md` 照常索引；`query_activity(files)` 同样跳过，避免执行明细淹没真实改动
  - 新增 `workbench_dir.go`（路径构造 + `isProcessDataPath` / `isProcessPayloadPath`）；旧路径函数删除
  - 校验：`TestWorkbenchLayout`、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`，并更新受影响的产物路径测试

- **编排运行明细外置（P1 收尾）**：`pipeline_runs.steps` 只留摘要，`output` / `reasoning` / `log` 写文件
  - 迁移 `000020_pipeline_payload_path` 加 `payload_path`；落库闭包改为「摘要 JSON + `/runs/_pipeline/<runId>/steps.json`（8MB 上限）」
  - 读侧 `hydratePipelineRun`：详情与 SSE 首帧按 `payload_path` 合并明细回来；文件缺失/损坏时退回摘要，不报错——前端结构不变，无需改动
  - 收益：列表与轮询不再搬运大字段；单步日志可在文件浏览器里直接看、RAG 可索引
  - 校验：`TestSlimSteps`（摘要不含 output/reasoning/log、保留 id/status/耗时）、`TestPipelinePayloadRoundtrip`（落盘→合并→删文件后退回摘要）

- **写入能力抽出共用层 `fsWriteUnder`，AI 工具与任务执行共用同一套路径规则**
  - `pathfs.go` 把 `resolveUserPathSafe` / `ensureUserDir` 拆出以 root 为参数的 `resolvePathUnder` / `ensureDirUnder`（iris 版变成薄壳），新增 `fsx.go` 的 `fsWriteUnder(root, path, content, maxBytes)`：路径归一 → 逐级建目录（每层校验真实路径在根内）→ 写文件，返回 `{Path, Bytes, Overwritten}`
  - `write_file` 改为调用它，行为不变（256KB 上限、错误文案、`overwritten` 标记、RAG 索引钩子都保持；`gofmt`+全量测试通过即验证）
  - 任务执行产物落盘：`/runs/<jobID>-<slug>/<runId>/output.md`，上限 512KB；空跑（`SKIP`）与空输出不写；写失败只记日志，不影响任务成败；落盘路径进 `job.run.finish` 审计的 `artifact` 字段
  - `artifactSlug` 只保留字母数字/中文/`-_`，截断 24 字符，空名退化为 `job-<id>`
  - 校验：`TestFsWriteUnder`（多级建目录、归一、覆盖标记、上限、非法名、穿越拒绝）、`TestRunArtifactPath`、`TestWriteRunArtifact`（落盘内容、空跑/空输出不写）

- **「回复」把记忆文件挂进对话（第 3 步，闭环）**
  - `POST /api/inbox/{id}/reply` 新增返回 `memoryPath`：从消息 `link`（`/file#/<编码路径>`）反解，只认这一种形态，其它返回空
  - 前端回复时把该路径塞进 `workbench:ai-prefill` 的 `files`；`AiChat` 收到后并入 `pendingCtxFiles`（去重），用户直接提问即可让模型读到任务写的那份记忆
  - 对话侧写回沿用现有 `write_file`（需审批）；任务下一轮 `read_file` 读到的就是改过的内容——**改记忆 = 给 agent 下指令**
  - 校验：`TestMemoryPathFromLink`（编码/未编码/空/坏转义/非文件落点）、既有 `TestInboxReply` 与 `TestJobInboxLink` 保持通过

- **站内信落点指向记忆文件（第 2 步）**
  - 任务 `context_json.memory` 存记忆文件路径；有值时站内信 `link` 直接打开该文件（`/file#/<url 编码路径>`），正文末尾补一行「记忆：/memory/xxx.md（本轮结论已写入，点标题可直接打开）」
  - 无记忆文件的任务仍回 `/jobs?id=N`；空跑（`SKIP`）不投递也不改落点
  - hash 构造与前端 `getHashPath()` 对齐：`#/` 自带一个前导斜杠，所以编码前先去掉路径首 `/`，`decodeURIComponent` 后正好是绝对路径（否则会变成 `//memory/...`）
  - 观察型模板预填 `memoryPath=/memory/daily-observe.md`，随表单回落 `context.memory`
  - 校验：`TestJobMemoryPath`（解析容错）、`TestJobInboxLink`（无记忆回任务详情、有记忆可逆编解码、前导斜杠不重复）

- **任务记忆改为文件承载（`/memory/*.md`），DB 只留控制字段**
  - 观察型模板改造：cron `0 */2 * * *`、`tools: [read_file, query_activity, write_file]`、`allowWrite: [write_file]`、记忆文件 `/memory/daily-observe.md`；prompt 规定「先读记忆 → 查动静 → 无新结论输出 SKIP 且不写文件 → 有结论则追加记忆并输出 ≤4 行」
  - 理由：文件已有沙箱/浏览器/RAG/对话引用，「人改文件 = 给 agent 下指令」；`job_state` 只保留 `status`/`iteration`/`meta`（游标、配额），因为调度正确性不能交给模型写文件
  - 引导卡与模板说明同步（每 2 小时、记忆文件路径、除记忆外不写）
  - 校验：`TestObserveTemplateDefinition`（三工具在表内、Definition 可过保存校验、未知工具在保存期被拒）；`go test -tags sqlite_fts5 ./...` 与 `pnpm build` 通过

- **`/jobs` 观察任务引导（能力铺路，不替用户决定）**
  - 列表顶部出现一条引导卡，条件：当前没有任何任务的 Definition 把 `query_activity` 当工具、且未被手动忽略、且没在搜索
  - 卡片说明「让我每天读一遍最近的动静，只在有结论时发站内信；预算 3 条/天、夜间不打扰」，两个动作：`暂时不用`（写 `localStorage['wb-observer-hint']=1`，之后不再出现）/ `创建观察任务`
  - 「创建观察任务」跳 `?id=new&tpl=observe`，新建表单直接套用「观察型」模板（不新增页面、不预置任务）；保存后 URL 的 `tpl` 参数被清掉
  - 模板 prompt 改为管家口吻（同事发消息式：一句结论、不寒暄、不列长清单），仍保留 `SKIP` 契约
  - 校验：`pnpm build` 通过；检测条件走 `definition.steps[].with.tools` 结构判定，不依赖任务名

- **任务完成时间 + 日历按完成日收窄**（已完成的任务不再铺到原定截止日）
  - 新增列 `tasks.completed_at`（迁移 `000019_task_completed_at`）：`status` 迁到 `done` 时写一次，已完成任务再保存其它字段**不刷新**，迁出 `done` 清空；存量的已完成任务按 `updated_at` 近似回填
  - `TaskItem.CompletedAt` 随列表/详情下发（`completedAt`）；`AddTask` 直接建成 done 也会带时间
  - 前端 `taskSpanEnd(t)`：已完成且有完成时间 → 结束日取 `min(due, 完成日)`；无 `due` → 收到完成日；完成日晚于截止 → 仍按 `due`；缺完成时间/未完成 → 原逻辑不变
  - 日历的 5 处跨度计算（周甘特取数、轨道打包排序、甘特条宽度、覆盖日期、时间轴裁剪）统一改走该函数
  - 校验：`TestTaskCompletedAt`（写入 / 重复保存不刷新 / 迁出清空 / 直接建成 done）；`taskSpanEnd` 用 5 组样例验证（含「完成早于截止」「无 due」「完成晚于截止」「缺完成时间」）
  - 说明：`updated_at` 在改标题、调优先级、拖排序时都会变，所以不能顶替完成时间

- **原型合并页 `frontend/prototype/index.html`**：把 10 份独立原型（桌面深/浅、移动三套、Todo 月视图/看板/日历、编辑弹窗两份）合成一页，顶部导航跳转
  - 各原型样式按作用域重命名（`.p1` … `.p10`），`:root` 令牌、`body` 复位、`*` 重置都收敛在各自作用域内，互不覆盖
  - 合并前做了三处等价改写：`position: fixed` → `absolute`（浮层/弹窗不再盖住整页）、`min-height:100vh` → `0`、`id` 加 `pN-` 前缀并同步 `url(#…)` / `href="#…"` / `for="…"`（跨节不会再撞 `uid`、`ringGrad` 这类同名 id）
  - 原文件全部保留，可单独打开对照；合并页只做展示，不替代源文件
  - 校验：headless Chrome 逐节渲染（深色桌面、浅色桌面、移动端、编辑弹窗），确认样式不串味、弹层不溢出；`grep` 确认合并页无重复 id

- **月视图：跨天任务改为连续条带（参考 iOS 月视图）**：
  - **问题**：此前月视图每个日期格各贴一个 chip，长周期任务在整月每天重复出现，看不出真实跨度
  - **改动**（`calendar.ts`）：新增 `monthWeeks`——按 6 周分行；跨天任务按周切成条带（记录 `startIdx`/`endIdx`/`lane` 与 `contLeft`/`contRight` 延续标记，同周贪心分道避免重叠）；单日任务仍落在单元格 chips 里
  - **模板/样式**（`TodoView.vue` + `desktop.css`，视觉按 iOS 日历 12 月视图重做）：日期格去掉圆角卡片与间隙，改为 1px 细网格线（右/上分隔）；日期数字左上小字、今天为红色圆形徽标；日期行统一 `padding-top: monthBarPad + 4`（取各周条带层最大高度）保证跨周纵向对齐；条带绝对定位浮在格子顶部，淡色底 + 同色系文字 + 前导圆点（待办灰 / 进行中紫 / 已完成绿 / 逾期粉），跨周延续侧去圆角外溢连成一条；单日任务 chip 同样改为淡色底 + 圆点，不再实心紫白字
  - 校验：`pnpm build`（含 `vue-tsc --noEmit`）通过；已重编 `build/workbench` 并确认嵌入（需重启进程生效）

- **日视图长事件块补充信息（含附件数 / 创建日期 / 备注展开）**：
  - **背景**：跨天任务按天裁剪后常见「00:00–24:00」的整块，块内只有标题 + 时间，大片空白
  - **改动**（`calendar.ts` + `TodoView.vue`）：`dayTimed` 增加 `tall` 标记（跨度 ≥ 90 分钟），高块内追加——状态/优先级/进度/负责人/附件数/创建日期小胶囊（`.td-dev-chip`）、标签色点列表（`.td-dev-tag`）、正文摘要两行截断（`.td-dev-desc`）
  - **备注展开**：摘要下方「展开备注」点击后按需 `GET /api/tasks/{id}` 拉全文（列表只有 `contentPreview`），展开态取消行数限制、`max-height: 132px` 块内滚动、保留换行；再点收起；展开区 `@click.stop` 不触发编辑弹窗
  - **后端**：`TaskItem.CreatedAt`（`created_at`，只读）随列表/详情/JSON 接口下发，PATCH 不写该列（库默认值）
  - **实现顺带**：`lib/todoTags` 新增 `tagsOfTask`（返回全部标签及颜色，供块内多标签展示）
  - 校验：`go build ./...`、`go test -tags sqlite_fts5 ./internal/db`、`pnpm build`（含 `vue-tsc`）通过；已重编 `build/workbench` 并确认新 UI 嵌入（需重启进程生效）

- **文档同步：功能说明 / 软件设计 / 原型对照（站内信与审计）**：
  - `docs/02-functional-guide.md`：功能地图补「站内信」「审计日志」两行；§10 通知链路改写为「默认站内信 + 审计，邮件需显式」，结果邮件排版标注「仅显式邮件路径」；新增 §10.1 站内信（写入/读取/前端/保留）、§10.2 审计日志（动作、字段、查询与 CSV 导出、隔离与保留）、§10.3 邮件投递（`notify.email` 与 `tool/send_email`、收件人授权规则）；能力矩阵补两行，限制汇总补「站内信 / 审计」约束与「邮件不再默认」
  - `docs/03-design.md`：§5.8 执行链路图改为 `runPipeline → job_runs + 站内信 + 审计 →（仅 notify.email）user.notify`，并补投递策略与 `email:<地址>` 授权说明；§6.2 表清单 23 → 25 项，新增 `inbox_messages` / `audit_logs` 行；§6.3 关系图补两条
  - `frontend/prototype/parity-audit.md`：头部补「2026-12-01 增量」说明（02/14/15a 已与实现同步产出、逐项核对无差异；未重跑其余屏的既有结论）
  - **实现顺带加固**：`InsertInboxMessage` 对正文做 32 KB 截断、空主题兜底「(无主题)」，避免单条站内信撑爆页面/库
  - 校验：`go test ./internal/db/ ./internal/server/` 通过

- **原型补齐站内信 / 投递策略 / 审计屏（02、14、15a）**：
  - **02 功能首页**：顶栏铃铛由「小红点」改为站内信入口——数字未读 badge（示例 2）+ 展开态浮层（3 条示例：未读、已读、失败·已读），figcaption 下补交互注释（未读数、点条目已读并跳转、全部已读）
  - **14 任务详情**：结果投递卡由「收件人邮箱 chips + SMTP 正常」改为策略卡——`站内信 ✓` / `邮件 ✗` pill、target 与静态预授权 chips、策略说明（默认只投站内信，邮件需显式开启或流程含 `tool/send_email`）、底部「开启邮件投递」按钮
  - **新增 15a 审计日志屏**（深浅两版）：左栏「审计」入口（active 态）、侧栏说明（只读、保留策略、可见范围）、过滤条（类型 / 目标 ID / 条数 / 结果计数）、只读表格（时间/动作/目标/触发/状态/耗时/渠道/用户，含 ok / running / error: 429 三种状态示例）、「导出 CSV」按钮；新增 `.inbox-*` 与 `.audit-*` 样式
  - **编号与统计**：屏号用 `15a` 后缀（沿用 10a/10b/10c 先例，不打乱既有 16 屏号）；模块条 E 组 `03 screens` → `04 screens`、desc 补「审计」；总览 `6 组 20 屏` → `6 组 21 屏`，分组名改为「定时任务编排与审计」
  - 校验：两份原型 `<figure>` 21/21 闭合、标签栈无错；15a 用到的 35 个 class 均能在各自 CSS 中解析到定义（浏览器运行时本环境注入失败，改用静态校验）

- **日视图重叠任务横向排布（泳道）**：
  - **问题**：当天时间重叠的任务（尤其按天裁剪后的跨天任务，都是 00:00–24:00 整天）全部画在同一横向位置，标题互相压住、无法区分
  - **修复**（`calendar.ts` `dayTimed`）：重叠簇内**一律按泳道等分**（互不重叠、标题都可读），并按下任务 id 去重。参考图里「长事件沉底全宽」的做法依赖长短事件在竖直方向错开，而本应用大量是整天裁剪的跨天任务（跨度完全相同），沉底会导致标题压字（看起来像重复），因此不采用
  - **部署提醒**：UI 经 `//go:embed frontend/dist` 打进 Go 二进制，仅 `pnpm build` 不会更新运行中的服务——需重新 `go build`（或 `make all`）并重启进程
  - **模板/样式**：事件改由 `.td-dev-layer` 承载（绝对定位铺满时间轴、左侧让出 50px 刻度）；`.td-dev` 改为 iOS 式外观——淡色底 + 左侧 3px 强调条（按状态取色：进行中紫 / 待办灰 / 已完成绿 / 逾期粉）+ 标题 + 时钟图标时间行；跨天裁剪边保持虚线
  - 校验：`pnpm build`（含 `vue-tsc --noEmit`）通过

- **审计查询页、CSV 导出与收件人参数级预授权（P2）**：
  - **页面**：新增 `/audit`（`AuditView.vue` + `AuditSidebar.vue`），桌面左栏加「审计」入口（移动端隐藏，`/audit` 窄屏回 `/m`，与定时任务一致）；表格列 时间/动作/目标/触发/状态/耗时/渠道/用户，支持类型（job/user/全部）、目标 ID、条数（50/100/200）过滤，动作中文化（任务开始/任务结束/邮件投递/站内信），状态按 ok/run/error 着色
  - **导出**：`GET /api/audit/export?target=&id=&limit=` 返回 CSV（UTF-8 BOM，Excel 友好，默认最多 5000 行），隔离规则与列表一致；前端 `exportAudit` 走 `authFetch` 取 blob 触发下载（鉴权走 header，不能用裸链）
  - **db**：`ListAuditLogs` limit 上限 200 → 5000（导出一次取全，接口默认仍是 50）
  - **收件人参数级预授权**（`execPipelineTool` + `execSendEmail`）：执行工具前把 `def.AllowWrite` 放入工具上下文；`emailRecipientAllowed` 允许「空地址 / 本人邮箱」，其他地址必须在 `allowWrite` 精确列出 `email:<地址>`（大小写不敏感，非法地址直接拒绝）。`send_email` 的审计 detail 改为 JSON（subject + 实际收件人）
  - 校验：`go test ./internal/db/ ./internal/server/ ./internal/notify/` 全绿（新增 `TestAuditAPIExportCSV`、`TestEmailRecipientAllowed`）；`pnpm build`（含 vue-tsc）通过

- **Todo 周甘特行高与任务条对齐（去掉「大格子 + 小任务条」）**：
  - **问题**：`.g-row` 用 `flex: 1` 把行撑满甘特容器，而任务条固定 34px，导致单行被拉到约 90px、任务条上下留出大片空白带
  - **修复**（`styles/desktop.css`）：`.g-row` 改 `flex: none; height: 34px`（与 `.g-bar` 同高，`.g-cell` 随行高收缩）；行数超出容器时 `.g-body` 内部纵向滚动（`overflow-y: auto`），不再压缩行高
  - 原型 10 屏同步（深浅两版 `.g-row`/`.g-body`）
  - 校验：`pnpm build`（含 `vue-tsc --noEmit`）通过

- **Todo 日历头部按钮重排 + 日视图跨天任务按天裁剪**：
  - **布局**：`‹ / 今天(本周/本月) / ›` 三键成组，统一放到「日 / 周 / 月 / 列表」分段左侧（此前 ‹ 在标题左侧、今天与 › 在分段右侧，前后切换被拆成两处）；列表视图不显示翻页；原型 10 / 10a / 10b / 10c 四屏同步，深浅两版
  - **跨天任务**（`calendar.ts` `dayTimed`）：此前多日任务在覆盖的每一天都按同一时间窗整体渲染（如 11-29 09:00 → 12-01 18:00，三天都显示 09:00–18:00，看不出延续）。现在按天裁剪——开始日：起点 → 24:00；中间日：整天；结束日：00:00 → 截止时刻；被裁剪的边用虚线（`.td-dev.clip-top` / `.clip-bottom`）；时间标签改为真实跨度（如「11-29 09:00 – 至 12-01 18:00」）。无时刻的跨天任务仍归「全天」区（chips）
  - 校验：`pnpm build`（含 `vue-tsc --noEmit`）通过

- **站内信与审计查询接口 + 前端入口（P1）**：
  - **接口**（`internal/server/inbox.go`，路由 `routes.go`）：
    - `GET /api/inbox?limit=&before=` → `{messages, unread}`，倒序分页（`before` 为上一页最后一条 id）
    - `POST /api/inbox/{id}/read`、`POST /api/inbox/read-all`（幂等，只能操作自己的信）
    - `GET /api/audit?target=&id=&limit=` → `{logs}`，按组织隔离；`isOrgManager` 可查全组织，普通成员只看自己的记录
  - **db 读操作**（`internal/db/inbox_audit.go`）：`ListInboxMessages`（limit 上限 100，默认 30）、`CountUnreadInbox`、`MarkInboxRead`、`MarkAllInboxRead`、`ListAuditLogs`（target_type/target_id 过滤，limit 上限 200）
  - **前端**：
    - `src/api/inbox.ts`：列表/单条已读/全部已读
    - 首页顶栏铃铛（`HomeView.vue`）：未读数 badge（>99 显示 99+）、点击浮层列表（标题/时间/两行摘要/未读点）、点条目标记已读并跳 `link`、`全部已读`；原「暂无新通知」toast 移除
    - 任务详情「结果投递」卡（`AiJobsView.vue`）：显示「站内信 ✓ / 邮件 ✓|✗」；邮件开关按钮写 `notify.email`（`PUT /api/jobs/{id}`）；检测 Definition 含 `tool/send_email` 时提示「流程已定义 send_email 步骤」
  - 校验：`go test ./internal/server/ -run "TestInboxAPI|TestAuditAPI"` 通过（新增 2 个接口测试）；`pnpm build`（含 vue-tsc）通过

- **Todo 重复任务（视图展开语义）**：
  - 迁移 `000011_task_repeat`：`tasks.repeat_rule TEXT`（JSON `{"freq","interval","until"}`），空串归一 nil，未知频率丢弃、interval 缺省为 1
  - `db.TaskItem.Repeat *RepeatRule`（daily / weekdays / weekly / monthly / yearly）+ `encodeTaskRepeat`/`decodeTaskRepeat`；Update/Add/Get/GetByID/GetTasksJSONByOwner 全链路读写；PATCH 缺字段回填同 tags/reminders
  - 前端 `lib/repeat.ts`：`expandRepeatDates`（区间展开；weekdays 跳周末、monthly/yearly 短月跳过、until 上限、最多 1000 次迭代）、`occurrenceEnd`、`shiftDate`、`REPEAT_OPTIONS`
  - `calendar.ts`：`getTasksCoveringDate` 与 `listDays` 对重复任务展开虚拟实例（复用基础任务 id → 点击即编辑基础任务；跨天实例从 dateStr 前推 span 天回看），月/日/列表视图带 ↻ 标记
  - 编辑弹窗新增「重复」下拉（不重复 / 每天 / 工作日 / 每周 / 每月 / 每年），新建与快捷保存携带 `repeat`
  - 校验：`go build ./...`、`go test -tags sqlite_fts5 ./internal/db ./internal/schedule`、`pnpm build` 全部通过（新增 `TestTasks_RepeatRoundTrip`：往返、interval 归一、非法频率丢弃、列表 JSON 下发）
  - 已知限制：周甘特仍按基础任务展示（不做实例展开）；重复实例不额外触发提醒（提醒扫描以基础任务的 scheduled 日期为准）

- **Todo 多重提醒（iOS Calendar 提醒层对齐）**：
  - 迁移 `000009_task_reminders`：`tasks.reminders TEXT`（JSON 数组，元素为相对计划开始时刻提前的分钟数，0 = 准时），空串/`[]` 归一为 nil
  - `db.TaskItem.Reminders []int` + `encodeTaskReminders`/`decodeTaskReminders`（负偏移丢弃）；Update/Add/Get/GetByID/GetTasksJSONByOwner 全链路读写；PATCH 缺字段回填同 tags
  - 新增 `ScanCustomReminders(now)`：取未完成、带 reminders 且 `scheduled` 在 [今天, +31 天] 的候选，在 Go 侧按 `base = scheduled + scheduled_time`（无时刻按当天 09:00）减偏移计算命中分钟；`scan` 与既有 start/due 到点提醒并存，每项提醒各自发一条 `task.reminder`（Kind=custom，带 Offset），去重键 `id:custom:<offset>:<hhmm>`
  - `schedule/jobs.go`：`TimeReminderQuerier` 增 `ScanCustomReminders`，每分钟扫描后追加自定义提醒发布；`notify/email.go` 增加 custom 类型渲染（「任务提醒 / 提前 N 分钟提醒」，含分钟/小时/天的人话换算）
  - 前端：`api/tasks.ts` 增 `reminders?: number[]`；编辑弹窗新增「提醒」chips（准时 / 提前 15 分钟 / 1 小时 / 1 天，可多选，样式 `.td-remind-chip`）
  - **顺带修复**：`confirmCreate` 与 `quickSaveEdit` 此前丢掉 `scheduledTime`/`dueTime`（编辑器里设的时刻保存不上），`EDIT_FIELDS` 也缺这些字段——现在新建/快捷保存/冲突检测都带 `scheduledTime`/`dueTime`/`tags`/`reminders`
  - 校验：`go test -tags sqlite_fts5 ./internal/db ./internal/schedule` 通过（新增 `TestTasks_RemindersRoundTrip`、`TestScanCustomReminders`：时刻/全天 09:00 基准、已完成后跳过、分钟精度）；`pnpm build`（含 vue-tsc）通过

- **定时任务结果投递改为「站内信 + 审计」优先，邮件改为显式动作（P0 后端）**：
  - **背景**：此前 `runAIJobOnce` 无条件 `bus.Publish(TopicUserNotify)`，每次执行成功/失败都经 `notify.EmailNotifier` 发邮件，且 pipeline 结果还要过 AI 排版（额外一次 LLM 调用）；`jobs.notify_json` 自建表起就没被任何代码消费；全仓无站内信与审计表。设计见 `docs/08-aijob-notify-audit-design.md`
  - **迁移 `000010_inbox_audit`**（真实库当前停在 000007，已在数据副本上验证 000008→000010 升级）：`inbox_messages`（org/user、source、source_id、subject、body、link、read_at）+ `audit_logs`（ts、action、target、trigger、status、duration_ms、channels、detail，只追加）
  - **db 层**（`internal/db/inbox_audit.go`）：`InsertInboxMessage`（写入后按用户裁剪到最近 200 条，裁剪不跨用户）、`InsertAuditLog`（detail 超 4KB 截断）
  - **执行链路**：
    - `execAIJob(ctx, job, trigger)` 新增触发来源参数；每次尝试写一条 `job.run.start` 审计（含 pipeline_run_id / run_runs 行号）
    - `runAIJobOnce(ctx, job, trigger)`：删除无条件邮件发布；改为写站内信（source=job_run、source_id=job_runs.id、link=`/jobs?id=<job>`、失败主题加「失败 · 」前缀）+ 一条 `job.run.finish` 审计（最终状态、耗时、attempts、实际渠道 `inbox` / `inbox,email`）
    - 邮件只在 `notify_json.email=true`（`jobEmailNotifyEnabled`）时发布；cron 与手动两条路径分别标记 `trigger=cron|manual`
  - **新工具 `tool/send_email`**（`aitools.go`）：显式发邮件步骤，`NeedApproval`（定时执行须列入 `allowWrite` 才放行）；收件人缺省为本人邮箱，其他地址直接拒绝（跨用户收件人的 `email:<addr>` 参数级预授权留 P2）；写 `notify.email` 审计
  - **`notify_user` 工具**：额外落一条站内信 + `notify.inbox` 审计，邮件行为不变
  - 校验：`CGO_ENABLED=1 go build -tags sqlite_fts5 ./...` 通过；`go test ./internal/db/ ./internal/server/ ./internal/notify/` 全绿（新增 `TestInboxInsertAndTrim`、`TestInsertAuditLog`、`TestJobEmailNotifyEnabled`）

- **Todo 标签显隐筛选（原型第 3 期交互落地）**：
  - `stores/todoStore` 新增 `hiddenTags`；`lib/todoTags.ts` 新增 `isTaskVisible`——任务全部标签都被取消勾选才隐藏，多标签任务有一个可见即保留，无标签任务始终可见
  - 视图取数统一过滤：`board.ts` 新增 `visibleTasks`，四象限/看板分组/摘要计数（完成率、逾期、延期、拥挤日期）全部走它；`calendar.ts` 的周甘特、日期格、月格、日视图、列表分组全部加过滤；写操作（拖拽改状态、勾选完成、新建、编辑）仍走全量 `tasks`，不会因筛选丢失数据
  - 侧栏「标签 · 日历」改为勾选框行（`.td-tag-item` + `.cal-check`，同原型 10b 方形勾选框）：点击切换显隐，隐藏项降透明度，标题右侧显示「N 隐藏」，底部提供「显示全部」复位；计数仍为全量
  - 校验：`pnpm build`（含 `vue-tsc --noEmit`）通过
  - 未做：筛选状态仅存内存（刷新/切页恢复），如需持久化再加 localStorage；标签管理（改名/改色/删除）

- **Todo 日视图落地 + 任务标签字段（iOS Calendar 对齐：视图层收官 / 标签后端化）**：
  - **日视图**（纯前端，未改后端）：`calendar.ts` 新增 `currentDate`/`dayTitle`/`changeDay`/`goToToday`；`dayTasks`（按 `scheduled..due` 覆盖当日）、`dayAllDay`（无任何精确时刻的归全天区）、`dayTimed`（`HH:mm` → 当日分钟数 → 百分比定位，缺一端时刻时另一端按 60 分钟补）、`dayHours`（24 小时刻度）
  - **关键发现**：`tasks.scheduled_time`/`due_time` 列与 API `scheduledTime`/`dueTime` 字段早已存在（`db.go:71-74`，`time_reminders.go` 到点提醒在用），格式 `HH:mm`、空 = 无精确时间；「全天」即两端都为空，因此**日视图与全天语义均无需新字段**（上一轮「日视图需加时刻字段」的结论有误，已在此更正）
  - `TodoView.vue`：日历分段补「日」（日/周/月/列表）；‹ › / 今天按钮改用 `calPrev`/`calNext`/`calToday` 统一分发（列表视图无翻页）；日视图 = 全天 chips 区 + 24 行 × 34px 时间轴（`.td-dbody` 816px，事件绝对定位），进入视图自动滚到 07:00
  - `desktop.css`：新增 `.td-dgrid`/`.td-allday`/`.td-achip`/`.td-dscroll`/`.td-dbody`/`.td-drow`/`.td-dtime`/`.td-dline`/`.td-dev`
- **任务标签字段 tags（后端 + 前端接入）**：
  - 迁移 `000008_task_tags`（up/down）：`ALTER TABLE tasks ADD COLUMN tags TEXT NOT NULL DEFAULT ''`，存 JSON 数组，空串/`[]` 读出归一为 nil（omitempty 不下发，空标签序列化与旧版一致）
  - `db.TaskItem.Tags []string` + `encodeTaskTags`/`decodeTaskTags`；`UpdateTask`/`AddTask`/`GetTasks`/`GetTaskByID`/`GetTasksJSONByOwner` 全部读写 tags
  - `server.go` PATCH 缺字段回填：tags 走 omitempty，请求未携带时回填服务端现值（与 content/scheduledTime/dueTime 同规则），显式传 `[]` 即清空
  - 前端：`api/tasks.ts` 增加 `tags?: string[]`；`lib/todoTags.ts` 从「按 id 假造标签」改为真实字段（`tagColor` 预设三色 + 调色板哈希、`tagOfTask`、`collectTags`）；侧栏「标签 · 日历」按真实 tags 汇总计数，无标签显示「暂无标签」；编辑弹窗新增「标签 · 日历」输入（datalist 提示已有标签，留空 = 未分类）；看板卡片与四象限任务行加标签 pill（色点 + 名称）
  - 校验：`go test -tags sqlite_fts5 ./internal/db`（新增 `TestTasks_TagsRoundTrip`：写入/读出/清空/列表 JSON 往返）通过；`pnpm build`（含 `vue-tsc --noEmit`）通过
  - 未做：标签侧栏显隐筛选（勾选过滤）、标签管理（重命名/改色/删除）、重复与多重提醒字段

- **Todo 日历实现：新增月视图 / 列表视图（原型 10b/10c 落地 · iOS Calendar 对齐第 1 期，纯前端部分）**：
  - **背景**：原型四期已验收，进入实现。任务数据只有纯日期 `scheduled`/`due`（无时刻），故日视图（小时时间轴）需先加时刻字段，属后端模型改动；本轮先落地不依赖新字段的月/列表两视图
  - **`composables/todo/calendar.ts`**：新增 `TodoCalView`（week/month/list）、`calView`/`setCalView`；月域 `currentMonthStart`/`monthTitle`/`monthCells`（周一开头 6×7=42 格，`inMonth` 标记补位日期，`getTasksCoveringDate` 按 `scheduled..due` 覆盖 + 已完成置后排序）/`changeMonth`/`goToThisMonth`；列表域 `listDays`（未来 7 天按 `scheduled||due` 归组，空日略过，今天/明天/周X 标签）/`listTitle`；统一 `calRangeTitle`（顶栏范围文案）与 `calVisibleCount`（当前视图任务数）
  - **`views/TodoView.vue`**：日历头部加 `周/月/列表` 分段（复用 `.td-seg`，类名 `td-cal-seg`）；‹ › / 今天按钮按视图切换为 `changeMonth`/`changeWeek`（列表视图固定未来 7 天不显示翻页）；副标题按视图切换；月视图 6×7 网格（状态着色：待办灰 / 进行中紫 / 已完成绿+删除线 / 逾期粉，单日超 3 项折叠「还有 N 项」）；列表视图按日分组（状态色条 + 标题 + 状态·负责人 + 优先级 pill）；点击任务打开编辑弹窗，只读成员查看时禁用
  - **`styles/desktop.css`**：新增 `.td-mgrid`/`.td-mweeks`/`.td-mcell`/`.td-mtask`/`.td-mmore`/`.td-list`/`.td-lday`/`.td-litem` 等暗色 shell 样式，全部走 `--dw-*` 变量，与周甘特同视觉语言
  - 校验：`pnpm build`（含 `vue-tsc --noEmit`）通过
  - 当时判断「日视图需加时刻字段」有误——`scheduled_time`/`due_time` 早已存在，日视图已于下一轮补齐（见上方条目）

- **修复「手动执行成功但最近状态显示未执行」**：
  - **现象**：任务 15（每周五个人周报与下周规划）2026-11-30 19:17 手动「立即执行」成功，`job_runs` 有 ok 记录，但列表/详情头部仍显示「未执行」
  - **根因**：`AIJob.LastRunAt/LastStatus` 取的是 `schedule_triggers`（`aiJobSelectCols` 子查询）；手动执行走 `RunJobNow`，按设计不占用/回写调度租约，所以该任务从未被 cron 触发过时触发器的 `last_run_at/last_status` 始终为空——状态源与实际执行记录脱节
  - **修复**（`internal/db/time_reminders.go`）：`last_run_at/last_status` 改为优先取该任务最近一条 `job_runs`（`ORDER BY id DESC LIMIT 1`），没有执行记录时才回落 `schedule_triggers`；cron 与手动两条执行路径都会落 `job_runs`（`execAIJob` 统一写入），因此这是唯一真实来源。僵尸 `running` 行由已有的 `markInterruptedRuns` 在启动时改成 `error: interrupted`，不会卡在「运行中」
  - **前端无需改动**：`ok / error: … / running` 文案映射上一轮已对齐（成功 / 失败 / 运行中）
  - **真实库验证**：5 个任务全部返回真实最近执行——job 15 → `2026-11-30 19:17 ok`，job 9 → `2026-11-30 16:39 ok`（此前显示 11-30 15:10 的 429 失败）
  - 校验：`CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/db/ ./internal/server/` 通过（不带 tag 时全量测试因环境缺 fts5 失败，与本改动无关）

- **修复详情页右栏整块消失（CSS 权重定胜负）**：
  - **根因**：详情页网格写在 `desktop.css` 的 `.d-shell .aijobs-scroll`（权重 0,2,0），而组件 scoped 的 `.aijobs-scroll` 编译成 `.aijobs-scroll[data-v-*]` 也是 0,2,0；打包后组件样式单独成文件（`AiJobsView-*.css`）在主样式之后加载，同权重后者胜 → `display:flex; flex-direction:column` 覆盖 `display:grid`，右栏（Next run / 执行记录 / 结果投递）被挤到表单下方、首屏不可见。运行视图不受影响是因为 `.d-shell .aijobs-scroll.run-view` 权重 0,3,0
  - **修复**：详情与运行视图的容器/子项选择器统一加 `.aijobs-page` 提到 0,3,0（`run-view` 系列到 0,4,0），窄屏媒体查询里同选择器在后、仍按单列生效；产物 CSS 已确认新规则生效、scoped 规则被压住
  - 排查方法记录：`dist/assets/index-*.css` 搜 `.aijobs-scroll` 与 `AiJobsView-*.css` 的 scoped 规则对比权重与加载顺序，不再只靠 `pnpm build` 通过判断"改好了"
- **详情表单按原型 14 屏收口**：
  - 静态预授权 + 失败重试改为两列并排（`form-row-cols`：`minmax(0,1fr) 200px`），提示文案精简为「未列出的写操作步骤会失败」「仅无写操作时生效」
  - 启用任务改为原型 `.switch-row` 结构：左侧「启用任务 / 增删改下一分钟生效，无需重启」，右侧 CSS 开关（`switch-ctl` + `switch-track/thumb`，不再用原生 checkbox 直接裸露）
  - Definition 编辑框由 `rows=12 / min-height 220px` 收到 `rows=8 / max-height 220px`，长流程内部滚动，贴近原型紧凑的 def-box 比例
  - 校验：`pnpm build`（含 `vue-tsc --noEmit`）通过；UI 走 `go:embed`，`:4000` 需 `make run` 重新编译后才看到新产物

- **原型 08/09/10a 屏：日历交互示意——拖拽/右键菜单/搜索（iOS Calendar 交互层对齐 · 第 4 期/共 4 期，iOS Calendar 对齐收官）**：
  - **10a 日视图拖拽示意**：超时单测事件条加 `.d-ev.drag` 拖拽中态（紫色描边 + 下坠阴影），下方加 `.d-ghost` 落点虚线框（12:30–14:00），事件 sub 标注「11:00 – 12:30 → 12:30」，副标题改为「拖拽中，落点吸附 15 分钟刻度」——小时级拖拽 + 网格吸附规格
  - **09 看板右键快捷菜单**：待办列首卡加 `.ctx-menu`（打开 ↗ / 编辑 / 改期… / 重复… / 分隔线 / 删除任务 danger），solid 面板（`var(--screen)`）+ 大投影，可跨列悬浮（col 无 overflow 裁切）——对应 iOS 长按快捷操作
  - **08 四象限搜索展开态**：顶栏搜索 icon → `.search.on` 展开输入框（query「超时」+ ⌘K）+ `.search-drop` 下拉（结果 3 条：标签色点 + 任务名 + 日期/全天，首条选中态；底部「在日历中查看 ↗」）——iOS 日历搜索结果跳日历的口径
  - **CSS**（新增 6 个类 + `.topbar` 补 `position:relative` 作定位锚）：深浅两版面板投影/danger 色分别适配（深 rgba(0,0,0,.55)/#ff4d9d，浅 rgba(16,24,45,.18)/#b3245c）；figcaption 同步标注交互示意
  - 四期收官：视图（日/周/月/列表）→ 字段（全天/重复/多重提醒）→ 分类（标签即日历）→ 交互（拖拽/菜单/搜索）已全部落到原型；实现侧排期未动

- **定时任务详情页 / 编排运行视图按原型 14、15 屏重新适配**：
  - **背景**：上一轮只修了失败状态与运行入口，两个视图的整体结构未对原型——详情页把「流程图 + Inspector」和表单并排（原型 14 屏只有表单卡 + 右栏三卡，DAG 属于运行页），Definition 只有一句提示没有编辑面，Next run 卡显示 cron 原文而不是下一次时间；运行视图头部仍是详情页的「立即执行/停用/删除/保存」，缺 run 标识与本次运行摘要，日志区固定 240px 撑破网格行
  - **详情视图（14 屏）**：
    - 表单卡头部补 `编排流程` / `已启用·已停用` pill（`ach-left` 容器）；Definition 改为表单内 JSON 编辑面（`textarea.def-textarea`，与流程图同一份 `form.definition`），提示文案同步为 uses/needs/when/retry/预授权规则
    - 流程图 + Inspector 改为 `v-if="activeRunId"`，仅运行视图渲染；`desktop.css` 详情网格改单行 `"form side"`，表单卡占满左列并在卡内滚动（原型 `.job-form-scroll`）
    - Next run 卡主数字改为 `cronNextLabel` 真值（今天/明天/周X HH:mm），副行显示 cron + 启停 + 最近执行时间
    - 执行记录卡按原型只列最近 5 条（`RUNS_PREVIEW`），超出时头部「查看全部 / 收起」展开已加载的全量记录；刷新按钮并入 `ach-actions`
    - 头部副标题补「· 下次 {时间}」（启用时）
  - **运行视图（15 屏）**：
    - 头部切为「编排运行」+ `{任务名} · run #短ID · 运行中/已完成/失败`，操作区换成「关闭运行视图 / 跟随最新」（原型同位置），隐藏立即执行/停用/删除/保存
    - 流程图工具栏只留「运行中 pill / N / M 步完成 / 查看·编辑 JSON」；「跟随最新 / 关闭运行视图」移到头部
    - 运行日志头运行中显示 `LIVE`（其余显示已完成/失败），移除重复的「关闭」；`desktop.css` 让控制台撑满 run-grid 的 log 行（日志区自身滚动）
    - 侧栏新增「本次运行」摘要（run 短 ID · 状态 · 步骤进度 · 订阅 SSE 实时更新）：主区域通过 `aijobs:run` 自定义事件下发，`AiJobsSidebar` 订阅并与 `aijobs:changed` 同一套事件约定，关闭运行视图时下发 null 收起
  - **原型同步**（desktop-ui.html / desktop-ui-light.html）：15 屏交互注释改为「头部『关闭运行视图』返回任务详情，侧栏『本次运行』显示 run 短 ID 与步骤进度」
  - 校验：`pnpm build`（含 `vue-tsc --noEmit`）通过

- **原型 08/09/10b/11 屏：标签即日历（iOS Calendar 分类体系对齐 · 第 3 期/共 4 期）**：
  - **背景**：对应 iOS Calendar 的多日历体系——标签=日历分类，侧栏可勾选显隐、带颜色标识，任务可归入某个分类；这也是 parity-audit 高优项（实现 TodoView 无标签体系）的原型规格补全
  - **侧栏标签区**（08 四象限补区块 / 09 看板 / 10b 月视图改造）：圆点 `.key` → 方形勾选框 `.cal-check`（12px 圆角，选中=标签色填充+发光，未勾选=空心，示意「内容」「其他」分类隐藏）；分区标题改「标签 · 日历」并加右侧「管理」入口
  - **11 屏编辑弹窗**：新增「标签 · 日历」单选下拉（色点 + pipeline ▾），与「责任人」并排一行——对应 iOS 日历事件的单日历归属；屏 08/09/10b 侧栏同步
  - **弹窗尺寸修正**：第 2 期三字段加入后 638px 实际放不下（按控件高度精算左列会溢出 ~150px 被 `overflow:hidden` 裁切），task-dialog 高度 638 → 760px（frame 860px 内）；同时删除重复/提醒两条 hint 腾空间（预设规格已记录在本文件第 2 期条目）
  - **深浅两版同步**（desktop-ui.html / desktop-ui-light.html）：`.cal-check` 未勾选描边深色版 rgba(255,255,255,.28) / 浅色版 rgba(20,28,54,.3)；浅色版新增屏残留的深色内联色 #ffb4d4 → #b3245c
  - 范围备案：第 4 期交互（小时级拖拽/长按菜单/搜索）待后续推进

- **原型 11 屏：任务编辑弹窗补全天/重复/多重提醒字段（iOS Calendar 字段层对齐 · 第 2 期/共 4 期）**：
  - **背景**：第 1 期补齐日历视图层后，第 2 期对齐 iOS Calendar 的事件字段——弹窗原只有 标题/状态/优先级/进度/起止时间/责任人/关联文件/Markdown 正文，缺 全天、重复、提醒三项；起止时间已有（计划开始/截止），不重复加
  - **全天**（`switch-row` 复用现有开关组件，默认关）：开启后归入日历全天区、不显示具体时刻（与 10a 屏全天区呼应）
  - **重复**：下拉「不重复」+ hint 列出 iOS 同款预设（每天 / 工作日 / 每周 / 每月 / 每年 / 自定义）
  - **提醒**：chips 多重提醒示意（`准时 ×` / `提前 15 分钟 ×` / `＋ 添加提醒`），hint 标注上限与预设（准时 / 提前 5–30 分钟 / 1 小时 / 1 天）；样式复用关联文件的 `tagchip`
  - **深浅两版同步**（desktop-ui.html / desktop-ui-light.html），屏 11 figcaption 更新为「表单 + 全天/重复/多重提醒 + Markdown 正文」；未新增 CSS，全部复用现有组件（switch-row / tagchip / hint）

- **原型 10a/10b/10c 屏：Todo 日历新增日/月/列表视图（iOS Calendar 视图层对齐 · 第 1 期/共 4 期）**：
  - **背景**：todo 功能要对齐 iOS Calendar 全部能力，分四期做且原型先行；第 1 期为视图扩展——原日历视图只有周甘特一种，补齐 iOS Calendar 的日/月/列表三视图（日历内 `日/周/月/列表` 分段切换，`cal-seg` 新组件，放在 cal-head 右侧）
  - **10a 日视图**（day view）：小时时间轴（08:00–19:00，`daygrid`/`d-row`/`d-time`），任务条按起止时间绝对定位（`d-ev` 四色：紫=pipeline/青=移动端/粉=逾期或高优/灰=其他），顶部「全天」区（`d-allday` + `d-chip`），当前时刻红线 + 时间标签（`d-now`，15:40）；侧栏「今日概览」按状态计数
  - **10b 月视图**（month view）：6 周 × 7 天网格（`monthgrid`/`m-cell`），任务 chip 按标签着色（同日视图四色，已完成绿 + 删除线），非本月日期 `dim` 减淡，今天单元格高亮，单日超出显示「还有 N 项」（`m-more`）；侧栏改「标签 · 日历分类」着色图例（为第 3 期标签即日历铺垫）
  - **10c 列表视图**（list view）：按日期分组聚合未来 7 天（`listview`/`l-day`/`l-item`），无安排日期自动略过；行 = 时间段 + 标签色条（`l-stripe`）+ 任务名 + 标签·负责人 sub + 状态 pill（提醒/进度/逾期）
  - **深浅两版同步**（desktop-ui.html / desktop-ui-light.html）：Todo 分组 04 screens → 07 screens，总览文案 17 屏 → 20 屏；屏号用 10a/10b/10c 后缀插入在周甘特（10）与编辑弹窗（11）之间，不打乱 parity-audit.md 既有屏号引用；屏 10 figcaption 由「日历甘特」改为「日历周视图」（与 10a/10b/10c 命名对齐，即 cal-seg 四视图中的「周」）
  - 范围备案：第 2 期字段扩展（全天/起止时间/重复/多重提醒，改 11 屏编辑弹窗）、第 3 期标签即日历（audit 高优）、第 4 期交互（小时级拖拽/长按菜单/搜索）待后续推进

- **修复任务失败被显示为「未执行」（error: 前缀状态未适配）**：
  - **现象**：cron 触发失败时调度器回写自由文本状态（`error: 原因`，如 `error: step "run" failed: upstream 429 … 触发限流`），前端 `jobStatusText/Class` 只认 `running/ok/failed` 字面量，其余兜底显示「未执行」——失败与从未执行不可区分（截图实测：job 9 在 2026-11-30 15:10 因上游 429 限流失败，列表与详情头部均显示「未执行」）
  - **修复**（`AiJobsView.vue`）：`jobStatusText/jobStatusClass/jobIconClass/statusText` 增加 `lastStatus` 以 `error` 开头 → 失败/hot/err 的判断；列表状态胶囊与详情头部悬停可见完整错误文本（`title`）；列表内联 console 头的 run pill 失败时显示「失败」+ `hot` 样式（原样输出整串 error 文本且无样式类）
  - **原型同步**（desktop-ui.html / desktop-ui-light.html）：13 屏交互注释补「最近状态口径」——error 前缀显示 ✕ 失败、悬停看完整错误，从未触发才显示未执行；14 屏补「头部最近状态同列表口径」
  - 校验：`pnpm build`（含 `vue-tsc --noEmit`）通过

- **原型 13/14/15 屏：编排运行视图入口规格对齐**：
  - **背景**：实现里运行视图的入口缺失或藏得太深——执行记录里「跟随本次运行 / 查看运行日志」按钮在每条记录展开后才可见；列表「跟进运行 · 查看运行详情」只跳详情表单页（`openJobDetail`），不会进入运行视图；自动跟随仅在进页时 `selected === null` 生效
  - **14 屏执行记录**（desktop-ui.html / desktop-ui-light.html）：最新一条改为「运行中」示意行（琥珀 dot + `pill warn`），行上直接带「跟随本次运行 ↗」入口；次条成功行带「查看运行 ↗」入口——入口不再藏在展开后的详情里，复用 `.more` 样式
  - **交互注释**：13 屏运行中状态胶囊「直达运行视图跟随本次运行」（原为进详情页再跟随）；14 屏「跟进运行」/状态胶囊/执行记录行入口均「直达运行视图」；15 屏进入来源改为「列表运行中任务的『跟进运行』直达，或执行记录行上的『跟随本次运行 / 查看运行』」

- **定时任务执行记录行直出「查看运行 / 跟随本次运行」入口**：
  - **问题**：运行视图入口藏在每条执行记录展开后的「查看运行日志」按钮里，未展开完全不可见；任务运行中想回看/跟随只能先展开记录再点按钮
  - **模板**（`AiJobsView.vue` 执行记录卡片）：行头部（`aijob-run-head`）新增 `aijob-run-open` 入口（`@click.stop`，不触发行展开）——仅 `pipelineRunId` 存在时显示；文案三态：「跟随本次运行 ↗」（运行中）/「查看运行 ↗」（已结束）/「关闭运行视图」（该 run 正在运行视图中查看，点击即 `clearRun`）；移除展开区底部原 `aijob-run-link` 按钮及其样式
  - **无需改动的路径**：列表页「跟进运行」与运行中状态胶囊（`openJobDetail`）已可用——`watch(selected)` 进详情时会自动跟随最近一次运行中的 run；从列表触发执行（`runJobFromList` / `runNow`）也早已直达运行视图
  - 校验：`pnpm build`（含 `vue-tsc --noEmit`）通过

- **用户管理看板视觉细节对齐原型 16（统计卡/功能行/头部信息）**：
  - **统计卡**：居中紫色数字 → **左对齐 + 深色数字**（原型 stat-num 为近黑 `var(--dw-text)`），padding 加大（18px 20px）、圆角 14px，label 下移 6px
  - **Member Features 行**：两列网格 → **单列全宽行**；每行新增**彩色图标块**（32px 圆角方块，file 青色文件夹 / share 粉色分享节点 / todo 紫色勾选 / admin 琥珀人员，SVG 同原型 ufeatures）；行 padding 10px 14px、圆角 12px；头部副标题由用户名改为原型说明「当前组织内的功能开关 · 仅 owner / admin 可操作」
  - **头部信息**：org 行补邮箱（`orgName · email`，无邮箱不显示）；操作按钮改中文「编辑 / 重置密码 / 删除」（同原型）；头像恢复 56px / 圆角 18px / 原型渐变投影
  - **udetail kv 卡**：行距 6px → 9px、圆角 14px，与原型行高一致
  - **右栏三卡**：圆角 14px、padding 13px 15px 微调
  - **间距**：`.uboard` 纵向 gap 12 → 14px
  - 改动文件：`AdminView.vue`（script 增 `featureIcons` 映射 + 模板 feature-item 图标块）与 `desktop.css`（桌面主题 stat/feature/detail/av/aside 规则）
  - 校验：`pnpm build`（含 `vue-tsc --noEmit`）通过

- **用户管理看板布局重构为原型 16 结构（修正上一轮三列实现）**：
  - **问题**：上一轮在旧两列（`.board-left` 240px 竖窄概览列 + `.board-right`）基础上加右栏三卡成三列 grid，与原型 16 的「左主卡 + 右 340px 三卡列」结构不符；且 `desktop.css` 仍有 `.d-shell .admin-board > .board { 240px minmax(0,1fr) }` 旧规则，特异性压过 scoped 样式，实际渲染仍是旧两列
  - **模板（`AdminView.vue`）**：改为原型结构——左主卡 `.uboard` 纵向堆叠（`.uboard-top` 横排：56px 圆角方形渐变头像 + 名称/组织/role 标签 + spacer + Edit/Reset Pwd/Delete 按钮横排 → `stats-grid` 四统计 → `detail-card` kv → `features-panel`）+ 右列 `.board-aside` 三卡（最近活动/账号状态/权限提示，内容不变）；删除 `board-left`/`board-right` 包裹
  - **样式**：scoped 与 `desktop.css` 同步改——`.board { minmax(0,1fr) 340px; gap:0 }`，左主卡 `padding-right:18px + border-right` 分隔、右卡列 `padding-left:18px`（与原型 desktop-ui.html:1062-1069 同构）；`desktop.css` 删除 `board-left`/`avatar`/`ov-*`/`overview-actions`/`board-right` 旧规则，新增 `.uboard`/`.uboard-top`/`.av`/`.ub-*`/`.aside-*` 桌面主题规则
  - **响应式**：≤900px 单列堆叠（主卡取消右边框、右栏取消左 padding、头部横排可换行）；≤540px 操作按钮占满整行
  - 校验：`pnpm build`（含 `vue-tsc --noEmit`）通过

- **低级文案微差打包对齐原型（4 处）**：
  - **登录页脚**（`LoginView.vue`，原型 desktop-ui.html:1165-1171）：「Workbench · 私有部署」→「© {年份} Workbench · v{版本} · 私有部署」；版本号取自 `package.json`（import 解构，`resolveJsonModule` 已开启）；原型中的虚构公司名不照抄
  - **首页 Hero tag**（`HomeView.vue`，原型 :1269）：「AI 工作台 · 组织协同」→「{问候语} · AI 助手在线」（复用既有 `greeting` computed，与 h2 问候同源）；原型里的演示模型名 gpt-4o 不照抄
  - **任务优先级 pill「低」**（`HomeView.vue`，原型 :1378）：绿色 `ok` 样式改回中性灰（`cls: ''`），与原型一致
  - **账号弹窗补「通知邮箱」行**（`DefaultLayout.vue`，原型 :1467-1472）：kv 列表第四行 `currentUser.email`，未设置时显示「—」
  - **核实后跳过的项**：MTodo 任务行 📎 徽标（audit 标未实现，实际 MTodo.vue:211 已有 `mt-files`）；最近文件行相对时间（`treeItem` 无 mtime 字段，后端不动不添加）；其余「低·有意 / 低·增强 / 低·待确认」条目（演示凭据、状态分区、导入导出按钮、角色三卡片等）维持现状
  - 校验：`pnpm build`（含 `vue-tsc --noEmit`）通过

- **首页搜索框升级为全局 ⌘K 快速搜索（对齐原型 02 全局搜索入口）**：
  - **原型差异**：原型 home-top 搜索框「搜索文件、任务、会话… + ⌘K」是全局搜索入口（desktop-ui.html:1254-1258）；实现点击只是跳 `/file`
  - **新增 `components/modal/QuickSearchModal.vue`**：⌘K 弹窗，四组检索、分组展示（导航 / 文件 / 任务 / 会话，各组彩色 kind 徽标），输入小写包含过滤（每组最多 6 条）；↑↓ 跨组连续切换、Enter 执行选中项、Esc 关闭，底部操作提示条；打开时自动聚焦
  - **数据源（全部真实）**：导航按 `hasFeature`/`canManageUsers` 过滤（文件/Todo/定时任务/用户管理）；文件用 HomeView 已加载的根目录列表（props 传入，仅根目录——树深层未加载，暂不递归）；任务用 `getTasks` 结果；AI 会话打开弹窗时调 `listAISessions()` 现拉一次（失败降级为空，不影响其余搜索）
  - **选择行为**：文件 → `/file#/文件名`（同首页最近文件打开方式）；任务/导航 → 对应路由；**会话 → 新事件 `workbench:ai-open-session`**（`AiChat.vue` 新增监听：校验登录与 AI 启用后打开面板并 `loadSession(id)` 直达该会话，与既有 `workbench:ai-open` / `workbench:ai-ask` 外部事件同模式）
  - **`HomeView.vue`**：全局 keydown 监听 ⌘K / Ctrl+K（`preventDefault`）打开弹窗，搜索框点击从「跳 /file」改为打开弹窗（title 改「全局搜索（⌘K）」）；`goFiles` 仍被「查看全部」引用，无死代码
  - 校验：`pnpm build`（含 `vue-tsc --noEmit`）通过

- **用户管理补右栏三卡与组织概览统计（部分占位，对齐原型 16/17）**：
  - **右栏三卡（原型 16 `.admin-board` 右列，desktop-ui.html:3463-3483）**：`AdminView.vue` 用户看板由两列（概览 + 统计详情）扩为三列（`240px 1fr 236px`），新增 `.board-aside`
    - 「最近活动」：**占位假数据**——`recentActivities` 写死四条（同原型文案：完成自测 / 创建分享 / 更新任务 / 登录设备），彩色圆点 + 时间；后端无活动流数据源，注释标明待接入
    - 「账号状态」：**通知邮箱为真实数据**（`selectedUser.email`，超宽省略）；「状态 active」「待处理邀请 0」无数据源，占位写死（`AdminUser` 无 status 字段）
    - 「权限提示」：静态说明卡（平台 admin 跨组织 / org_admin 仅本组织且不能授予 admin 角色），纯文案
  - **组织概览统计（原型 17 主区，desktop-ui.html:3527-3532）**：未选中用户的空状态区改为「四统计卡 + 虚线占位卡 + New User 按钮」——Members（`users.length`）、Admins（`admin`/`org_admin` 计数）为**真实数据**；Invites / Inactive 无数据源，占位 0 并带「·占位」角标
  - **显示边界**：AdminView 进入页面会自动选中第一个用户（既有 watch 逻辑），空状态仅在成员列表为空时出现，组织概览四卡因此大多不展示——与原型「未选中态」语义一致
  - 响应式：≤900px 三列纵向堆叠（既有 `.board { 1fr }` 规则覆盖），组织概览 4→2 列
  - 后端未改动；原型 17 的角色三卡片选择 / 继承组织配置 switch 属低优先项，本次未做
  - 校验：`pnpm build`（含 `vue-tsc --noEmit`）通过

- **文件浏览器侧栏补收藏分区（占位假数据，对齐原型 04）**：
  - **原型差异**：原型 Explorer 树底部有「收藏 / 管理」分区（★ 星标文件两行：`02-functional-guide.md`、`runner.go`，desktop-ui.html:1602-1612）；实现 `ExplorerSidebar.vue` 无
  - **改动（`ExplorerSidebar.vue`）**：`TreeNode` 之后新增收藏分区——`side-label`（复用既有 `.d-shell .side-label` 样式，「管理」占位无交互）+ 两条 `tree-row`（★ 星标 + 假文件名，写死在 `FAVORITE_FILES` 常量，代码注释标明占位、接入真实收藏接口后替换）
  - **显示条件**：`showFavorites = dsMode === 'browser'`——分享模式（`/s/*`）下分享范围内不存在收藏概念，不展示
  - **交互边界**：纯展示、不绑定打开/右键逻辑（假路径点击会 404）；行内 `cursor: default`
  - 样式：scoped 新增 `.exp-fav-label`（顶距 18px 与树分隔）与 `.exp-fav-row .ftype`（星标 `#ffb020`）
  - 后端未改动；原型 04 的 tab dirty/已保存状态项按用户决定跳过
  - 校验：`pnpm build`（含 `vue-tsc --noEmit`）通过

- **Todo 标签体系补位（占位数据，对齐原型 09）**：
  - **原型差异**：原型 09 侧栏有「标签」筛选区（pipeline / 移动端 / 内容，彩色圆点 + 计数）+ 看板卡片标签 pill（如「移动端」「#keyboard」）；实现的任务数据无标签字段、两处均缺失
  - **占位标签模块（新文件 `lib/todoTags.ts`）**：预设 `TODO_TAGS` 三项（pipeline `#7c5cff` / 移动端 `#22d3ee` / 内容 `#ff4d9d`，颜色取自原型 desktop-ui.html:2304-2309）；`tagForTask(task)` 按任务 id 字符码求和取模，确定性分配一个标签——同一任务每次渲染标签一致，侧栏计数与卡片 pill 同源。注释标明纯假数据，接入真实标签字段后整体替换
  - **卡片标签 pill（`TaskItem.vue`）**：meta 行优先级标签后新增 `.task-item-tag`，颜色经 CSS 变量 `--tag-color` 注入（`color-mix` 12% 透明底 + 同色文字），list / card 两种变体统一显示
  - **侧栏标签分区（`TodoSidebar.vue`）**：「状态」分区后新增「标签」区，沿用 `.td-nav-item` 结构（彩色圆点 inline `background` + `box-shadow` 辉光，同原型），计数由 `tagCounts` computed 对现有任务逐一 `tagForTask` 统计得出；不做点击筛选（数据为假，筛选无意义）
  - 样式：`todo.css` 新增 `#todo-app .task-item-tag`；侧栏零新增样式
  - 后端未改动（任务模型无标签字段，符合「后端不动、假数据占位」约束）
  - 校验：`pnpm build`（含 `vue-tsc --noEmit`）通过

- **Markdown 文档头部信息条与目录统计块对齐原型 21（doc-meta 三徽标 + toc-stat）**：
  - **doc-meta 徽标（原型 21 `.doc-meta`）**：`FileViewer.vue` 的 `#meta` 槽新增三个信息 pill，插在「修改时间 / 大小 / 标签」之后
    - 「已分享 N 人」：**真实数据**——新增 `allShares` 拉取（watch `[sharesRevision, path]`，`listShares()` 全量列表后按 `resourcePath === props.path` 过滤出 `shared` computed；`sharesRevision` 为 useShare 既有修订信号，分享/取消分享后自动刷新；`dsMode === 'share'`（分享预览态）时不拉取）；无分享记录时不显示
    - 「关联任务 N」：**真实数据**——`EditorArea.vue` 以 `dsMode === 'share' ? undefined : relatedTasks.length` 经新 prop `relatedCount` 传入（`relatedTasks` 为既有 `getTasksByFile` 数据，分享预览态下本就清空）；为空时隐藏
    - 「AI 摘要已生成」：**占位假数据**（原型有此项但暂无数据源，写死展示，代码注释已标明）
  - **toc-stat 统计块（原型 21 `.toc-stat`）**：`MarkdownToc.vue` pane 形态（桌面双栏右栏）末尾新增统计块——「Linked / 关联任务 N 项 · 引用来源 3 处」；关联任务数经新 prop `relatedCount` 由 `MarkdownPreview.vue`（splitMode 分支）透传为真实数据，「引用来源 3 处」为占位假数据（注释标明）；样式 `.toc-pane .toc-stat`（顶部虚线分隔 + 灰色小字，`.l` / `.v` 行样式）
  - **数据流**：`FileViewer`（取数与注 pill）→ `MarkdownPreview`（透传 prop）→ `MarkdownToc`（展示统计块），三级 prop 均为可选，移动端 / 非 split 模式不受影响
  - 后端未改动；文件 dirty/已保存状态徽标项按用户决定跳过
  - 校验：`pnpm build`（含 `vue-tsc --noEmit`）通过

- **定时任务列表页补顶栏 / 真搜索 / 下次执行列（对齐原型 13 topbar）**：
  - **顶栏**：`AiJobsView.vue` 列表态新增 topbar（标题「AI 定时任务」+ 说明「到点自动执行 · 结果邮件送达」+ 搜索框 + 「＋ 新建任务」按钮，样式 `.aj-topbar` / `.aj-search`）；原先放在列表卡片头的新建按钮移入顶栏，卡片头保留「全部任务」描述与「调度器正常」pill
  - **搜索（真过滤）**：`jobQuery` + `filteredJobs` 按任务名称 / prompt 文本小写包含匹配，无结果时空态显示「没有匹配『xx』的任务」；无任务时的引导空态不变
  - **下次执行列改真值**：新增 `lib/cronNext.ts`——5 段 cron 的下次触发计算，语义对照后端 `internal/schedule/scheduler.go` 的 `CronSpec.Matches`/`Next`（Vixie cron：dom 与 dow 均受限取并集、7 归一周日、支持 `*`/列表/区间/步进/英文别名），求值时区固定 UTC+8（与列表页脚注「按服务器时区（UTC+8）」同口径）；天不命中按天跳过、月不命中直接跳月，避免逐分钟扫 4 年。`aj-next` 列改为显示「今天 15:10 / 明天 09:30 / 周X 15:00 / MM-DD HH:mm」，small 注记启用状态；`lastRunAt` 从该列挪到「最近状态」下方（新增 `.aj-status-cell` / `.aj-last`）。停用任务显示「— / 已停用」
  - 后端未改动（`internal/**` 无变更）；时段语义与调度器实际触发对齐依赖 `cfg.Schedule.Timezone` 为 UTC+8
  - 校验：`pnpm build`（含 `vue-tsc --noEmit`）通过；`cronNextLabel` 用例验证——周五 16:00(+08) 基准下 `0 15 * * 1-5`→周一 15:00、`0 18 * * 5`→今天 18:00、`*/15 * * * *`→16:15、`0 15 * 12 *`→明天 15:00（月过滤）、`0 15 1 1 *`→01-01 15:00、非法表达式→「—」

- **AI 创建/更新任务的工具描述补时间换算约束（修复 AI 建任务时刻默认零点）**：
  - **现象**：AI 通过 `create_task` 建任务时，`dueTime/scheduledTime` 常被省略或填 `00:00`，「明天下午3点」这类真实时刻落不到任务上
  - **根因**：`aiSystemPrompt`（`ai.go`）已注入「当前时间」并约束日期推算，但 `aitools.go` 的工具描述只写了日期格式（YYYY-MM-DD）与「可选」，没有告诉模型：相对日期要按当前时间换算、用户给出明确时刻时必须换成 HH:mm 传入、未提及时刻时省略时刻字段
  - **改动（仅工具描述文案，`execCreateTask` / `execUpdateTask` 逻辑与校验未动）**：
    - `create_task.Desc` 补「日期与时刻一律按系统提示中的当前时间换算为真实值，不要凭空猜测」
    - `scheduled` / `due` 参数描述注明「明天/下周五」等相对表述按当前时间换算（默认值语义不变）
    - `create_task` 的 `scheduledTime` / `dueTime` 描述改为「用户给出明确时刻（如「下午3点」「晚上8点前」）时必须换算为 24 小时制传入；未提及时刻时省略本字段，不要传 00:00」
    - `update_task` 的 `scheduled` / `due` / `scheduledTime` / `dueTime` 同步加换算与「勿默认 00:00」约束（「传空串清除」语义保留）
  - 校验：`go build ./...` 通过；`CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/server/ -count=1` ok

- **定时任务列表页交互对齐原型 interact-note（LIVE 日志 + 节点过滤联动）**：
  - **列表页 LIVE 日志（原型 13「点任务行 → 右栏 Run log 概览 + 左栏 LIVE 日志」）**：此前列表内联 console（`.aj-console`）只回放最近一次运行的 `stepsSummary` 归档，任务运行中时不实时。`AiJobsView.vue` 新增列表态 SSE 跟随：选中任务 `lastStatus === 'running'` 时拉最近一条 `job_runs`，有 `pipelineRunId` 则 `streamPipelineRun` 订阅（`listStreamAbort` 独立 AbortController，与详情页 `runStreamAbort` 互不干扰）；`onProgress` 快照实时驱动内联 console 与 run-panel timeline（`listLiveSteps` 优先，无流时回落归档数据），console 头显示 LIVE pill；终态自动停订阅并刷新 `loadHoverRuns` / `loadJobs` 让状态回落归档。触发点统一在 `watch([hoverJobId, selected])`——切走选中行、进详情（`selected !== null`）、run 结束三个路径都会 `stopListStream`，不残留订阅
  - **点 DAG 节点联动过滤控制台（原型 15「点节点可过滤」）**：`onInspect` 在选中节点时同步设置 `logFilter = step.id`（控制台只看该步日志），再次点击同一节点或点空白清除过滤回到「全部步骤」；Inspector 里的手动「只看 xxx」按钮与下拉过滤行为不变
  - **执行记录「跟随本次运行」入口**：核对已存在（`.aijob-run-link`，`pipelineRunId` 存在即显示，运行中文案为「跟随本次运行」，查看态与关闭态互切），本次未改动
  - 回归项确认：运行中状态胶囊 ↗ 进详情自动跟随最近 run（`watch(selected)` 既有逻辑）、详情页「立即执行」就地跟随不跳页、SSE 断流兜底拉最终详情，均未受影响
  - 边界：列表页断流不重连（保留已收快照），详情页的断流兜底逻辑不变；原型 13/14/15 其余交互（Run log 悬浮概览、跟随最新、关闭运行视图、日志折叠置底）此前已实现
  - 校验：`pnpm build`（含 `vue-tsc --noEmit`）通过

- **外部 MCP 工具不再要求审批**：`aitools_mcp.go` 桥接进来的工具硬编码 `NeedApproval` / `AlwaysConfirm` 为 `true`，每次调用都弹确认卡片且不能「本会话内允许」，与内置检索类工具体验割裂。改为不设这两项（零值即 `false`），MCP 工具与 `list_dir` / `web_search` 等读类工具走同一条 `execAITool` 直接执行路径
  - **连带简化**：`execAITool` 的日志分级不再需要 `!strings.HasPrefix(tool.Name, "mcp_")` 例外——MCP 工具已非 `NeedApproval`、本就落在 Debug 分支，条件收敛为 `tool.NeedApproval`
  - **连带行为**：`checkToolAllowWrite`（编排/定时任务创建与执行期共用，`pipeline.go`、`aijob_target.go`）以 `NeedApproval` 判定写类工具，MCP 工具因此无需登记进 `allowWrite` 即可用作 llm 步 `with.tools` 或 `tool/mcp_*` 步骤
  - 注释同步：`aiapproval.go`「删除类与 MCP 工具永不放行」→「删除类工具」、`aiTool.AlwaysConfirm` 字段注释、`aitools_mcp.go` 包注释与 `mcpToolExec` 注释、`aijob_target.go` 调度校验清单、`config.yaml` 的 mcp 段说明
  - 测试：`TestMCPToolsMerge` 断言改为「MCP 工具不要求审批（`NeedApproval` / `AlwaysConfirm` 均为 false）」
  - 校验：`go build ./...`、`CGO_ENABLED=1 go test -tags sqlite_fts5 ./... -count=1`（rc=0，8 个包 ok，无 FAIL）

- **移动端不再提供 AI 定时任务（/jobs 回落 /m，首页移除入口）**：
  - 移动端 `/m/*` 是独立壳、功能做减法（分享管理、用户管理等只在 PC 提供）；但 `/jobs` 此前未列入 `PC_TO_MOBILE`，手机上会直接渲染 PC 版 `AiJobsView.vue`（靠 `desktop.css` 的 ≤900px 规则兜底），首页还保留「AI 定时任务」入口，等于半支持一个 PC 功能
  - `router/index.ts`：`PC_TO_MOBILE` 增加 `'/jobs': '/m'`，手机访问 `/jobs`（含 `?id=` 旧链接）回落到移动首页；守卫的 `{ path, replace }` 不保留 query，不会把 `id` 带到首页；`MOBILE_TO_PC` 不新增（没有 `/m/jobs` 路由）
  - `views/mobile/MHome.vue`：移除「AI 定时任务」快捷入口（快捷入口只剩文件 / 待办，`.m-grid` 两列布局自然成立），清理只服务于该卡片的 `listAIJobs` / `AIJob` / `jobs` / `enabledJobs` 及 `Promise.allSettled` 里的对应请求；Hero 文案「对话、@ 引用文件、定时任务」改为「历史会话」，避免引导到移动端不存在的功能
  - **边界**：PC 端 `/jobs`、`desktop.css` 的 ≤900px 兜底样式、`PipelineGraph.vue` 的窄屏纵向列表全部保留——桌面浏览器窗口缩到 900px 以下仍会用到，不属于移动端专属路径；`AiJobsView.vue` / `useAIJobForm` / `useJobRuns` 未改
  - 校验：`pnpm build`（含 vue-tsc）；CDP 375px 访问 `/jobs?id=15` 最终落在 `/m`、快捷入口只剩「文件 / 待办」、无横向溢出；1400px 下 `/jobs` 仍正常渲染 PC 详情

- **定时任务详情页窄屏流程图改为纵向步骤列表（≤900px 只剩第一列节点可见）**：
  - **现象**：375px 视口下 `/jobs` 详情/运行视图的流程图是一块 `1176×438` 的横向画布塞进 `295×300` 的板子里，横向纵向都要滚，首屏只能看到 `fetch_tasks` / `fetch_news` 两个节点，后续 `analyze → create_followups → notify` 全部在可视区外，看起来像「详情页没适配」
  - **根因**：上一轮的 ≤900px 适配只把外层 `.aijobs-scroll` / `.pipe-main` 改成纵向 flex、板高落回 300px，但 `PipelineGraph.vue` 的画布尺寸仍是固定 `NODE_W=208` + `GAP_X=96` + `PAD=28`，按层横向铺开；层数越多画布越宽，窄屏必然溢出，且 4 层高度也超过 300px
  - **修复（`components/pipeline/PipelineGraph.vue`）**：新增 `narrow` 状态（`matchMedia('(max-width: 900px)')`，与全局断点一致，挂载/卸载时同步监听）；窄屏改渲染 `.pg-list` 纵向步骤列表，按 Kahn 层序排列，每项保留节点 id、uses、状态徽标、类型/耗时 chips，并把连线语义写成文字（`承接上一步` / `无依赖` / `← fetch_tasks、fetch_news`）；点击仍 `emit('select')`，Inspector 选中联动不变。样式新增 `.pg-list` / `.pg-item`（左侧能力色条、pending 虚线、running/failed 描边），依赖与状态 chip 在列表内允许换行
  - **配套（`styles/desktop.css` ≤900px 段）**：`.pipe-board` 由固定 `height: 300px` 改为 `height: auto; min-height: 0; max-height: 60vh`，高度交给列表内容，超高时列表内部滚动，不再裁掉后续节点
  - **边界**：>900px 仍走原 SVG DAG（实测 1400px 下 `pg-scroll` 存在、canvas 1176px、板高 320px），布局算法与连线生成未改；`AiJobsView.vue` 模板与逻辑未动
  - 校验：`pnpm build`（含 `vue-tsc --noEmit`）通过；CDP 375px / dpr=2 / mobile 实测 5 个步骤全部渲染、`docScrollWidth=375` 无横向溢出、点击 `analyze` 后 Inspector 显示「依赖 needs fetch_tasks、fetch_news」；1400px 桌面回归确认 SVG DAG 与三栏不变

- **定时任务 13–15 屏补齐 ≤900px 移动端布局（此前窄屏仍套桌面双栏 grid）**：
  - **根因**：`/jobs` 未列入 `PC_TO_MOBILE`，≤900px 依旧渲染 `AiJobsView.vue`；但 `desktop.css` 的 `.d-shell .aijobs-scroll` 写死 `minmax(0,1fr) 348px`、`.run-view` 写死 `minmax(0,1fr) 286px` + `overflow:hidden` + `grid-template-rows: minmax(0,1fr) 226px`，全文件唯一的 900px 断点只改了 `.d-body`。手机上固定右栏把主区挤空，且 `display:contents` + `height:100%` 的 DAG 板失去 grid 行高后会塌高 → 详情页表现为「渲染不了」
  - 在 `desktop.css` **末尾**新增 `@media (max-width: 900px)`（置于详情页规则之后，保证同特异性时后写覆盖）：编辑态 / 运行态 `.aijobs-scroll` 统一改 `flex-direction:column` + `overflow-y:auto`，底部留 `calc(72px + env(safe-area-inset-bottom))` 给固定底部导航；`grid-area` / `grid-template-*` 在 flex 下自动失效，**零模板改动**
  - `.pipe-main` 由运行态 `display:contents` / 编辑态 `1fr 286px` 改为纵向 flex，顺序 DAG → 节点详情 → 运行日志；DAG 板 `height:100%` 落回 300px、日志体 240→200px、Inspector `overflow:auto` → `visible`、执行记录卡取消嵌套滚动（避免手机上滚不动）
  - 顶栏操作按钮、DAG 头、日志头加 `flex-wrap`，`.pipe-board-tools` 换行占满一行；屏 13 列表页 `jobs-layout` 改单列并自身滚动、任务行收成「名称 + 状态」两列（隐藏 cron / 下次执行 / 开关 / 表头）、run-panel 限高 420px
  - **iOS 防缩放**：`.d-shell` 不在 `.m-app` 内，`mobile.css` 的 `@supports (-webkit-touch-callout:none)` 16px 规则覆盖不到；把 `.form-input` 由 12px/30px 提到 16px/40px，textarea 改 `height:auto` + `min-height:120px`
  - **边界**：`AiJobsView.vue` 模板与逻辑、`PipelineGraph.vue`、原型 `frontend/prototype/*` 均未改；>900px 桌面双栏 / run-grid 保持原样（新断点只在窄屏生效，且位于文件末尾）
  - 校验：`vue-tsc --noEmit`、`vite build` 通过（仅有既有的 chunk 体积警告）；用打包后的 `dist/assets/index-*.css` 在 500px 视口实测计算样式（`aijobs-scroll: flex/auto/72px`、`pipe-main: flex`、`pipe-board: 300px`、输入框 16px、无横向溢出），1400px 视口仍为 `grid` + `display:contents`；真实渲染效果交由用户确认

- **AI 对话头部按原型精简为 3 个按钮（剧场 / 新对话 / 关闭），模型设置迁到输入区**：原型 `.ap-head` 只有这三个入口，实现多出「模型设置」与剧场态「侧栏切换」。直接删会丢模型参数入口，故先把入口迁走再删：
  - `AiComposer.vue` 的模型 pill 从 `<span>` 改为 `<button>`（新增 `settingsOpen` prop + `openSettings` 事件），hover/激活态高亮；`AiChat.vue` 监听后切 `settingsOpen`
  - `AiSettingsPopover` 从 `.ai-header` 移到新增的 `.ai-composer-area` 内，定位由 `top:46px/right:10px` 改为 `bottom: calc(100% + 8px)`，相对输入区向上浮出，不再出现在面板顶部
  - 删掉头部「模型设置」齿轮按钮与剧场态「侧栏切换」按钮；`data-settings-toggle` 属性一并移除（无外部引用）
  - **防回归**：删掉侧栏开关后，`openRail` 原「同一 tab 再点即收起」会让侧栏收起且再无入口打开，改为只切 tab 不收起——剧场态侧栏固定展示（进入自动展开、退出由 `toggleTheater` 自动隐藏），与原型一致
  - 校验：`vue-tsc --noEmit`、`vite build`

- **AI 对话 screen 12 按原型收尾（RAG / 调用轨迹 / 索引卡）**：
  - **RAG 引用常显**：`RagCitations.vue` 从「引用来源(N) 折叠开关 + 展开路径列表」改为原型 `.rag-row` 的一行常显 chips（编号 + 路径 + `#L行号`，点击跳转）；从 `AiMessage.vue` 的 `.ai-meta` 里移出、独立成行（原型在正文与 trace 之间），同步删除 `ai-chat.css` 里 `display:contents` 等折叠期样式
  - **调用轨迹**：`<details>` 的 summary 改成原型 `.ap-trace` 单行卡片（padding/圆角/描边/底色常显），文案补「首字 Ns」；表格明细仍可点击展开，功能不丢
  - **索引卡**：第三行从「文本块」改为原型「上次重建」，值取 `AIIndexStatus.items[].indexedAt` 的最近一次并用 `timeAgo()` 格式化——不编造全量重建时间
  - **剧场态配色**：`.rag-chip` 用 `var(--dw-code)`（浅 `#0d6b78` / 暗 `#b8f2ff`）+ 淡青底与青边框，`.ap-trace` / `.ap-reason` 同款单行卡片，颜色随主题一处切换
  - **头部按钮未精简**：原型只有「剧场 / 新对话 / 关闭」3 个，实现还有「模型设置」和剧场态「侧栏切换」。去掉会丢模型参数入口与侧栏开关（后者是之前「退出剧场侧栏未隐藏」修复的一部分），需要单独确认，本轮不动
  - 校验：`vue-tsc --noEmit`、`vite build`

- **定时任务 13–15 屏继续对齐原型（侧栏运行概览 + 结果投递 chips）**：
  - **屏 13 侧栏**：任务行补「运行中」状态 pill（`lastStatus === 'running'`）；新增 `section-label`「运行概览」+ 两格统计（`enabledCount` 启用任务、`okCount` 最近成功，均取自 `AIJob` 已有字段，**不冒充原型示例里的「今日执行 18 / 成功率 94%」**）；「＋ 新建任务」从顶部移到底部 CTA（`margin-top:auto`，对应原型 `side-foot`）；侧栏设 `height:100%` + `overflow-y:auto`，任务多时可滚
  - **屏 14 结果投递**：`allowWrite` 从单个 pill 拆成逐个 chip（`writeChips` computed，`allowWrite` 逗号分隔解析），无授权时显示 `no-write` 灰 chip，对应原型 `.tagchip.on`；补 `.delivery-chip` 主题样式
  - `Definition` 的 JSON 语法高亮块**未做**：实现已有 `pipe-json` textarea + `PipelineGraph` 流程图切换，功能等价，补高亮需另引入渲染层，成本高收益低
  - 校验：`vue-tsc --noEmit`、`vite build`

- **定时任务 13–15 屏继续对齐原型（执行记录归位 + DAG 头部补全）**：
  - **屏 14**：执行记录卡原先留在详情页左栏第三行，原型 14 的 `job-side` 右栏顺序是 `Next run → 执行记录 → 结果投递`。把执行记录卡移进 `.job-side` 并按此顺序排列，`.aijobs-scroll` 编辑态 grid 从三行 `form/pipe/runs + side` 简化为两行 `form/pipe + side`；右栏 `runs-card` 设 `flex:1` + `min-height:0`，`.aijobs-card-body` 自身滚动，对应原型 `.run-list { flex:1 }`
  - **屏 15**：`pipe-board-head` 补原型 dag-head 的两个元素——`运行中` 状态 pill 与 `N / M 步完成` 进度 pill（`doneSteps` 统计非 `pending`/`running` 的步骤），以及「跟随最新」按钮（调 `openRunStream(activeRunId, runSteps)` 重新订阅，内部先 `stopRunStream` 避免双订阅）；`pipe-board-tools` 加 `flex-wrap` 防止 5 个元素挤在一起
  - 补 `.d-shell .pill .dot` 通用小圆点样式（此前列表页「调度器正常」pill 里的 `.dot` 无样式，是个空 span）
  - 校验：`vue-tsc --noEmit`、`vite build`

- **定时任务 13–15 屏按原型补齐页面结构**：交互链路上一轮已落地，但页面视觉仍与原型有差距——13 屏右栏缺结果说明卡，14 屏是纵向堆叠而非 `1fr 348px` 双栏，15 屏的 DAG/日志/Inspector 没有排成 `flow insp / log insp`。按原型补齐：
  - **屏 13**：`.rp-body` 在 timeline 与 prompt 之间新增 `.rp-note` 青色结果说明卡（执行结果写入执行记录、失败自动重试 N 次，取自 `AIJob.retry`）；`rp-head .meta` 第三格改为「目标 · targetType」；`rp-prompt .tags` 补能力 pill（`pipeline` / `llm`）
  - **屏 14 详情双栏**：`.d-shell .aijobs-scroll` 改 grid `minmax(0,1fr) 348px` + `grid-template-areas: "form side" "pipe side" "runs side"`，表单卡 / 流程图区 / 执行记录各占左栏一行，右侧新增 `.job-side`（`Next run` 卡 + `结果投递` 卡）。数据只用现有字段（`cronExpr` / `lastRunAt` / `targetType` / `form.allowWrite` / `form.retry`），不编造原型示例里的收件人与 Token 统计
  - **屏 15 运行视图**：`.aijobs-scroll` 加 `run-view` class（`!!activeRunId`），运行时切 `grid-template-areas: "flow insp" "log insp"` + `minmax(0,1fr) 226px`，隐藏表单 / 执行记录 / 右栏；用 `display: contents` 拆掉 `.pipe-main` 的盒子，让 `.pipe-board`(flow)、`.pipe-console`(log)、`.pipe-inspector`(跨两行 insp) 成为 run-grid 的直接项目——**零模板搬动**，编辑态与运行态共用同一份 DOM。编辑态 `.pipe-main` 固定 `1fr 286px` 并排，不再依赖 1700px 媒体查询
  - 校验：`vue-tsc --noEmit`、`vite build`；无头浏览器被登录页拦截，渲染效果交由用户确认

- **AI 定时任务列表补齐「运行中查看」与「立即执行跳转」交互**：原型 13→14→15 的链路是列表选中运行中任务 → LIVE 日志/run-panel → 运行视图，但实现里：列表行点击只高亮 + 拉运行记录，右栏只有「编辑任务」「立即执行」；`runJobFromList` 触发后仅 toast「已触发执行」并刷新列表，原地不动，用户看不到本次执行过程。补充：
  - 新增 `openJobDetail(id)`：设 `hoverJobId` 后 `router.push({ query: { id } })`；详情页 `watch(selected)` 已有「进入时自动跟随仍在运行的那次执行」逻辑，跳转即为完整解法，无需另建运行视图
  - `runJobFromList` 触发成功后 `loadJobs()` + `openJobDetail(id)`，toast 改为「已触发，正在跟随本次运行」
  - `watch(selected)` 的自动跟随从 `await viewRun(...)`（先 GET 详情）改为直接 `openRunStream(live.pipelineRunId)`，与 `runNow` 一致——刚触发的 run 落库与详情可读之间存在读竞态，先 GET 会失败
  - 列表行「最近状态」列的运行中 pill 改为可点按钮（`运行中 ↗` + `title="查看运行详情"` + `@click.stop` 避免触发行选中）；非运行中保持纯展示
  - 右栏 `.rp-actions` 仅在运行时多一个整行的「跟进运行 · 查看运行详情」按钮；详情页本就是「详情 + 编辑」合一（原型 14），故不再另加与「编辑任务」同目标的重复按钮。`desktop.css` 给 `.rp-actions` 加 `flex-wrap`，`.rp-open` 独占一行，并给状态胶囊补 hover 反馈
  - 两份原型（`desktop-ui.html` / `desktop-ui-light.html`）在 13/14/15 屏 figcaption 下新增 `.interact-note` 交互标注（列表→详情→运行视图的跳转与 SSE 跟随关系），并补对应 CSS；两份内容一致
  - 校验：`vue-tsc --noEmit`、`vite build`，两份原型 `interact-note` 差异比对为空

- **AI 对话面板按原型 screen 12 全面对齐**：原实现与原型 `.ap` 结构存在多处偏差，逐项修正：
  - **布局**：输入区从 `.ai-body` grid 内部移出，改为 `.ai-panel` flex 列的第三个子元素（与 `.ai-header`、`.ai-body` 同级），匹配原型 `ap > ap-head + ap-body + ap-input` 三段式结构；`.ai-body` grid 从双行改为单行
  - **头部**：orb + 标题 + 副标题 + 状态 pill 从仅剧场态可见改为始终显示；移除头部的侧栏切换按钮（原型无此按钮）；移除 `.ai-model` 芯片（模型信息已在副标题和输入区展示）
  - **消息**：移除头像（原型无头像）；新增 `.ai-who` 元信息行（"AI · 思考 6s · 读取了 3 个文件"，取自 trace 首轮 ttft 与 ragHits 数量）；气泡限宽 user 72% / assistant 88%；user 气泡圆角改为 `14px 14px 4px 14px`
  - **输入区**：紫色描边边框（`rgba(124,92,255,.2)`，剧场态 `.34`）；新增模型 pill 展示在工具行右侧；发送按钮从圆形改为圆角方形（32px / `border-radius: 9px`）配渐变背景与阴影
  - **侧栏会话**：新增日期分组标签（"今天"/"更早"）；每条会话项增加 SVG 图标；会话项布局改为图标 + 信息列水平排列
  - **剧场背景**：新增 `.ai-stage-bg` 模糊布局骨架（三列 grid + blur(2px) + opacity .5），剧场模式下 teleport 到 body 层叠在面板下方
  - 校验：`vue-tsc --noEmit`、`vite build`

- **AI 定时任务列表页按原型重构为双栏布局**：原实现只有单栏列表占满宽度，与原型 `jobs-layout: grid 1fr 330px` 不一致。改为：
  - 左栏：任务列表卡片（行点击高亮选中，不跳转详情）+ 底部内联 console 展示最近运行步骤日志
  - 右栏 330px：run-panel（运行统计 3 格 + 竖向 timeline 展示步骤状态 + prompt 展示 + 编辑/执行按钮）
  - 脚本新增 `hoverJobId` 选中态、`loadHoverRuns` 加载选中任务的最近 5 次运行、`runJobFromList` 从列表直接触发执行
  - `jobs-layout` grid 容器替代原 `aj-list-card` 独占宽度；列表卡片改为 flex 列布局，console 区域 flex:1 填充剩余高度
  - 校验：`vue-tsc --noEmit`、`vite build`，无头 Chrome 1440×900：左栏 649px + 右栏 330px，4 行数据首行高亮，console 4 步日志，timeline 4 项，统计 3 格

### Fixed

- **Tavily MCP 配了 API key 却拉不到工具（启动静默跳过）**：
  - **现象**：`config.yaml` 里 `tavily` 写的是 `url: https://mcp.tavily.com/mcp/?tavilyApiKey=tvly-${TVLY_API_KEY}`，启动不报错，但 AI 可用的工具里没有 `mcp_tavily_*`
  - **根因**：`internal/mcpclient` 只在发请求时对 **headers 的值**做 `os.ExpandEnv`（`client.go:194`），url 原样交给 `http.NewRequestWithContext`（`client.go:180`），config 加载阶段也没有展开逻辑；`${TVLY_API_KEY}` 被当字面量发出去（`{`/`}` 序列化成 `%7B`/`%7D`），Tavily 判为无效 key，`initMCPTools` 对「非缺 name/url」的错误只 `slog.Warn` 后 `continue`（`internal/server/aitools_mcp.go:60`），于是工具静默消失
  - **修复**：Tavily 远端 MCP 除 `?tavilyApiKey=` 外也支持 `Authorization: Bearer <key>`（官方文档「you can also authenticate with your API key in the URL or the `Authorization` header」），改为 `url: https://mcp.tavily.com/mcp/` + `headers.Authorization: "Bearer ${TVLY_API_KEY}"`，直接复用既有 header 展开路径，**代码零改动**；附带好处是 key 不再进 URL，避免 Go `url.Error` 把明文 key 打进错误日志
  - 校验：`config.yaml` 经 yaml 解析确认 `tavily` 项为 `url=mcp/` + `headers.Authorization="Bearer ${TVLY_API_KEY}"`；对 `https://mcp.tavily.com/mcp/` 实发 `initialize` / `tools/list` 均 200（无 session 也通，与该客户端无状态假设一致）；`tools/call tavily_map` 用无效 Bearer 时传输层 200、工具内返回 `401 missing or invalid API key`，而不带任何认证时传输层直接 401 —— 说明 header 认证被服务端识别，而非被忽略。**未做真实 key 端到端验证**（本机无 `TVLY_API_KEY`），需在部署环境 `export TVLY_API_KEY=tvly-...` 后确认 `mcp server tools loaded` 日志

- **AI 对话流式生成时消息区完全无法上滑**：`useStickyScroll.ts` 用「程序拉底后 120ms 内忽略 scroll 事件」区分程序滚动与用户滚动，但 `useAIChat.ts` 的 `sc()` 在每个 SSE 增量都会调 `scrollToBottom()` 并刷新 `lastProgScroll`；增量间隔通常小于 120ms，窗口一直开着，用户上滚的 scroll 事件被全部吞掉，`stickBottom` 始终为 `true`，下一个增量立刻把列表拉回底部。改为按滚动方向判定、彻底去掉时间窗口：贴底（`距底 < 40px`）恢复跟随；仅当 `scrollTop` 减小（用户主动向上离开底部）或首帧就不在底部时暂停跟随；程序拉底是 `scrollTop` 增大、内容增长是 `scrollTop` 不变，两者都不会误判为「用户离开」。`lastTop` 用 `null` 作未初始化哨兵，避免首次滚动因基准为 0 而失效。PC 面板 `AiChat.vue` 与移动端 `MAI.vue` 共用该 composable，一并修复
  - 校验：`vue-tsc --noEmit`、`vite build`

- **长会话压缩接口偶发 502 `compact returned empty summary`（26s 后返回）**：全局 `config.yaml` 开了 `thinking: true`，`aiChatRound` 会给所有请求（含 compact）加 `chat_template_kwargs.thinking`；而 `aiCompactMaxTokens` 只有 1200，推理模型先耗在思考上，配额用尽时 `finish_reason=length`、正文 `content` 为空。`streamAIReader` 把 `reasoning_content` 单独存 `res.Reasoning` 不并入 `Content`，`aiChatRound` 因 finish_reason 非空不报错，最终 `aicompact.go` 只取空的 `msg.Content` → 502。日志里同一 session 的 compact 200/502 交替，正是思考长度不稳定所致；前端 `compactSessionOnce` 虽 catch 降级不阻塞提问，但水位 `summaryUpto` 不推进，导致每轮提问都重试压缩、白等 26s 并反复计费。按源头修（不加运行时兜底）：
  - **提高输出上限**：`aiCompactMaxTokens` 1200 → 4000，摘要要求不超过 600 字，这里留出思考开销
  - **压缩请求关掉推理**：新增内部覆盖键 `_thinking`（`aiChatRound` 消费后立即 `delete`，不把非 OpenAI 字段转发给上游），compact 传 `false`；`_thinking` 未传时行为完全不变，定时任务/编排 llm/邮件排版不受影响
  - **空摘要错误带诊断**：`aiChatCompletionWith` 返回的 `finish` 不再丢弃，错误信息改为 `compact returned empty summary (finish=%s, reasoning=%d chars)`，可直接区分「思考耗光配额」与「上游真的没回内容」
  - **回归测试** `TestHandleAISessionCompactEmptySummary`：mock 只回 `reasoning_content` + `finish_reason=length`，断言 502 错误含 `finish`/`reasoning`、上游 payload 里无 `_thinking` 与 `chat_template_kwargs`（全局 thinking 开启时）、`max_tokens` 等于新常量
  - 校验：`go build ./...`、`CGO_ENABLED=1 go test -tags sqlite_fts5 ./... -count=1`（全量通过；不带 `sqlite_fts5` 标签会因 `no such module: fts5` 失败，见 Makefile）

- **控制台 `Unknown property 'line-clamp'` 警告**：`AiRailPanel.vue` 的 `.ai-toc-summary` 同时写了 `-webkit-line-clamp: 2` 与 `line-clamp: 2`，Chrome 尚不支持标准属性，后者被丢弃并报警告，两行截断实由前者生效。删掉冗余的 `line-clamp: 2`
  - 校验：`vue-tsc --noEmit`

- **浅色主题下 AI 剧场模式内容几乎不可见：白底白字、输入框变成黑块、背景骨架消失**：对齐原型 screen 12 时把暗色版 `desktop-ui.html` 的硬编码颜色直接写进了 `.ai-panel.theater` 覆盖，未做明暗适配——消息正文写死 `rgba(238,241,255,.86)`（浅色 `#ffffff` 面板上白字）、输入框写死 `rgba(9,11,19,.9)` 黑底、`.ai-stage-bg` 骨架写死 `rgba(255,255,255,.07)` 白条（浅色底上不可见），而浅色原型 `desktop-ui-light.html` 对应值分别是 `rgba(16,21,40,.86)` / `rgba(255,255,255,.96)` / `rgba(20,28,54,...)`。改为：
  - 新增主题变量 `--dw-ai-input-bg`、`--dw-ai-input-shadow`（浅/深两套值直接取原型两版），theater 输入卡改用变量
  - theater 消息正文从写死白字改为 `var(--dw-text)`（浅 `#101528` / 暗 `#eef1ff`）
  - `.ai-stage-bg` 骨架改用 `rgba(var(--dw-w), a)`——`--dw-w` 浅色为深墨 `20,28,54`、暗色为 `255,255,255`，一处自动切换；删掉 desktop.css 里无条件覆盖成白色的 4 条规则
  - theater 面板大阴影改用主题变量 `--dw-shadow-panel`，去掉浅色下过重的 `rgba(0,0,0,.42)` 黑影
  - 校验：`vue-tsc --noEmit`、`vite build`

- **退出剧场模式后 AI 会话侧栏未隐藏，且缺少手动开关**：`toggleTheater` 只在进入剧场时 `railOpen = true`，退出时保留；对齐原型时又删掉了头部侧栏开关按钮，导致非剧场态常驻 212px 侧栏且无法收起。改为进入剧场自动展开、退出自动收起；仅在剧场态显示一个侧栏切换按钮（orb 左侧，非剧场态不渲染，与原型头部一致）
  - 校验：`vue-tsc --noEmit`、`vite build`

- **AI 定时任务列表与原型不一致：网格列宽、图标尺寸、行间距、开关样式、顶栏高度等均偏离原型**：实现用 `1fr` 给首列（任务名+描述），原型用 `1.6fr`，首列偏窄；图标 28px/8px 圆角 vs 原型 30px/9px；行用 `border-bottom` vs 原型 `border-top`（首行无线）；开关 28×16 vs 原型 30×17 且启用态用纯色而非渐变+发光；顶栏高度与 padding 也不一致。改为按原型对齐：网格 `minmax(0, 1.6fr) 88px 96px 84px 44px`、行 `padding: 13px 20px` + `border-top`、图标 30px/9px 圆角/默认青色底、开关 30×17 渐变+box-shadow、顶栏 60px/`padding: 0 26px`、列表头 `padding: 18px 20px 14px`
  - 校验：`vue-tsc --noEmit`、`vite build`，无头 Chrome 1440×900 明暗双主题：5 行数据，网格 `593px 88px 96px 84px 44px`，首列含图标(30×30)+任务名+描述，各列内容完整渲染

- **AI 会话的上下文摘要按纯文本显示，markdown 标记原样露出**：摘要由模型按 markdown 生成（`## 摘要`、`**功能**`、列表项里的 `frame.go`、`### RAG 使用规范`），`AiSummary.vue` 直接 `{{ summary }}` 输出，展开后是一整段带星号/反引号/井号的纯文本，与消息正文的格式完全割裂。改为复用消息同一套 `renderMarkdown()` + `.ai-md` 样式渲染；`ai-chat.css` 去掉 `white-space: pre-wrap`（块级标签之间会多出空行）并把摘要正文字号补到 12px。移动端摘要条位于消息滚动区之外，展开后限高 `34vh` 自身滚动，避免长摘要把消息区挤没
  - 校验：`npx vue-tsc --noEmit`、`npx vite build`

- **移动端 AI 对话页与原型不一致：助手回复没有气泡卡、正文直接压在极光背景上，超宽代码块还会横向溢出到消息区外**：全局 `ai-chat.css` 里 assistant 本就是「无底色正文流」，移动端沿用后在深色极光底上既没有层级也不好读；消息列与 `pre` 没有溢出兜底，长代码行被裁剩行首字符贴在屏幕右侧。改为（`views/mobile/MAI.vue`）：
  - 助手消息整列包一张玻璃卡（`rgba(255,255,255,.06)` + 1px 描边 + 18px 圆角），元信息行（操作/引用/token）加分隔线作为卡内页脚
  - 移动端隐藏两侧头像（原型无头像）；用户气泡限宽 `max-width: 80%`，保持右对齐渐变胶囊
  - 溢出兜底：消息列 `overflow: hidden`、`.mai-list` 加 `overflow-x: hidden`、`pre`/`table` 限 `max-width: 100%`；长代码在卡内横向滚动，滚动条改细并使用半透明深色滑块
  - `mark` 高亮改为深色友好的暖黄底，避免浅黄底 + 浅色字
  - 校验：`npx vue-tsc --noEmit`、`npx vite build`，并用无头 Chrome 按真实 DOM 结构与 scoped 选择器渲染长代码/表格核对卡片层级与溢出

- **移动端深色皮肤下文件预览与弹窗不可读**：换肤只覆盖了 `.m-app` 内的令牌，两处漏在外层——① 全局 `.markdown-body` 与 highlight.js 是浅色硬编码（正文 `#24292f`、表头 `#f5f5f5`、github 亮色语法主题），文件预览在深色底上正文与代码几乎看不见；② `ModalShell` 用 `<Teleport to="body">`，任务详情等弹窗脱离 `.m-app` 后仍按浅色令牌渲染成白底。改为：
  - `styles/mobile.css`：令牌宿主扩为 `.m-app, .aurora-theme`，并显式补 `color: var(--text)`（`body` 的 `color` 在根节点已按浅色 `--text` 解析，不重设会让未设色文本继承 `#333`）
  - 同文件按 `:is(.m-app, .aurora-theme)` 补深色 Markdown 覆盖（正文/标题分隔线/引用块/链接/表格斑马纹与 sticky 表头）与一套 hljs 深色语法配色；PC 端选择器不命中
  - `components/ui/ModalShell.vue`：≤900px 时给遮罩加 `aurora-theme` 类，弹窗与外壳同色；`views/mobile/MFileView.vue` 给预览容器加深色底，避免极光背景透上来影响阅读
  - 校验：`npx vue-tsc --noEmit`、`npx vite build`，并用无头 Chrome 渲染 Markdown/弹窗结构核对对比度

- **移动端（iOS）聚焦输入框时页面被顶偏、底部导航悬空、中间留白**：iOS 弹键盘只压缩视觉视口（`visualViewport`），布局视口与 `100vh`/`100dvh` 都不变，`.m-app` 仍按整屏高度排版；Safari 又会为露出输入框滚动布局视口，于是整屏外壳被顶飞、内联底部导航停在半空。叠加输入框字号 14px 触发聚焦自动放大，观感就是「整页缩放 + 错位」。改为：
  - `frontend/src/views/mobile/MobileLayout.vue`：应用壳改 `position: fixed` 脱离文档流，挂载时监听 `visualViewport` 的 `resize`/`scroll`（rAF 合并高频回调），用内联 `height = vv.height`、`top = vv.offsetTop` 把外壳钉在当前可视区；键盘收起自动还原，`vv.scale > 1.05`（双指缩放）不介入，无 `visualViewport` 的老 WebView 回落到 CSS `height: 100%`
  - `frontend/src/styles/mobile.css`：`@supports (-webkit-touch-callout: none)` 下把 `.m-app` 内 `input`/`textarea`/`select` 字号统一提到 16px，规避 Safari 聚焦自动放大；桌面与安卓样式不受影响
  - `frontend/index.html`：viewport 补 `viewport-fit=cover`，配合 `.m-tabbar` 已有的 `env(safe-area-inset-bottom)` 与 `.m-app` 的 `env(safe-area-inset-top)` 处理刘海/Home 指示条
  - 校验：`npx vue-tsc --noEmit`、`npx vite build`

- **编排运行进度在长步骤执行期间停滞在 `running attempt 1/1`（前端看起来不会动态更新）**：进度快照只在「每次尝试开始」和「整层结束」两个时机落库，LLM 步骤跑几分钟期间 `pipeline_runs` 没有任何变化，SSE（1s 轮询比对差异）也就没有新事件可推；同时 attempt 文本借用 `StepResult.Error` 字段，界面上落在「输出 / 错误」区块里，读起来像报错。另外 server 侧的 `progress[]` 与 Runner 的 `results[]` 是两份状态源，下层步骤 attempt 落库时会用 `progress` 覆盖，已完成的节点可能从 ok 回退成 running。改为：
  - `Runner` 持有唯一状态源：步骤进入 running / 重试 / 结束时原地更新 `results` 并立刻回调全量快照（互斥锁保证并发步骤的回调顺序），删除 `OnAttempt` 与 server 侧 `progress[]`
  - `StepResult` 新增 `attempt` / `attempts` / `startedAt`（Unix 毫秒），`error` 只保留真实错误；每次状态迁移都落库——迁移次数是「步骤数 × 尝试次数」，量级很小，不做节流，避免丢掉最后一次 running 或终态前的快照
  - 前端：流程图 chip 与 Inspector 显示「第 N/M 次」；运行中用 `startedAt` 本地每秒走秒（新增 `composables/useNow.ts` 与 `lib/common.ts` 的 `formatElapsed`），长步骤期间也有"在动"的反馈；Inspector 改为只记选中 id、按 id 从 `runSteps` 实时取结果，不再依赖 `select` 事件穿透的旧快照；「输出 / 错误」按状态拆成「运行进度 / 输出 / 错误」
  - 细节：无 `retry` 的步骤不再显示「第 1/1 次」（仅 `attempts > 1` 时显示）；Inspector 对 `pending` 步骤显示「运行进度 · 等待执行…」，不再落到「输出 ·（无输出）」
  - 校验：`go build -tags sqlite_fts5 ./...`、`go test -tags sqlite_fts5 ./internal/pipeline/ ./internal/server/ -count=1`、`npx vue-tsc --noEmit`、`npx vite build`
  - 后续：本条「每次迁移都整份落库」的写法已被 `### Changed` 首条「内存直推 + 终态归档」取代，`StepResult` 新增字段与前端展示沿用

- **工具轮预算提示里的「已调用次数」恒为 0**：`handleAIChat` 的 `toolCallsUsed` 声明后从未递增，每轮注入的系统提示固定是「已调用 0 次工具」，模型无法据此判断预算消耗。改为在工具轮分支按 `len(res.ToolCalls)` 累加
  - 校验：`go test -tags sqlite_fts5 ./internal/server/ -run TestHandleAIChat -count=1`

- **`update_job` 丢弃/清零任务级 `retry`**：`execUpdateAIJob` 的合并体没有继承 `cur.Retry`，也没处理 `args["retry"]`，导致每次 update 都把 `jobs.retry` 写成 0（实测 id 6/9/12 传 `retry:2` 后仍为 0）。改为继承现值并支持覆盖。`retry` 是任务顶层字段，不在 pipeline Definition 内；`list_jobs` 返回顶层 `retry`，Definition 里的 `retry` 是步骤级重试
  - 校验：`go build -tags sqlite_fts5 ./...`、`go test -tags sqlite_fts5 ./internal/server/ -count=1`

- **工具参数被截断时回灌 messages 导致上游 400**：模型生成 `update_job` 的 `target`（完整 Definition）时被 max_tokens 截断，`arguments` 不完整，工具返回 `invalid arguments JSON: unexpected end of JSON input`；下一轮把截断的 `assistant.tool_calls.arguments` 原样回传上游，上游解析请求体报 `unexpected end of data: ... (char 1567)` 400，模型只看到 400、看不到工具错误。新增 `sanitizeToolCalls`：回灌前把非法 arguments 置为 `{}`（工具执行仍用原始 call），对话与定时任务两条路径统一处理。新增 `TestSanitizeToolCalls`
  - 校验：`go build -tags sqlite_fts5 ./...`、`go test -tags sqlite_fts5 ./internal/server/ -count=1`

- **`update_job` 的 `prompt` 对 pipeline 任务静默无效**：pipeline 的 prompt 嵌在 `target.definition.steps[].with.prompt`，此前只更新 `jobs.prompt` 列，API 返回 `ok:true` 但执行仍用旧 prompt（实测 id=12 前 4 次更新均未生效）。新增 `applyPromptToDefinition`：传 `prompt` 时自动写入第一个 llm 步；同时更新 `update_job` 描述，说明无需再手拼完整 target。新增 `TestApplyPromptToDefinition`
  - 校验：`go build -tags sqlite_fts5 ./...`、`go test -tags sqlite_fts5 ./internal/server/ -count=1`

- **启动时回收遗留的 `running` 状态**：进程在执行中被强杀时，`job_runs` 会永远停在 `running`（任务详情页一直显示运行中），`schedule_triggers` 的租约也要等 15min 过期。`db.Open` 在迁移后执行 `markInterruptedRuns`：`job_runs.status='running'` → `error: interrupted` 并写 `finished_at`，`schedule_triggers.last_status='running'` → `error: interrupted` 且清空 `lease_until`。新增 `TestMarkInterruptedRuns`
  - 校验：`go build -tags sqlite_fts5 ./...`、`go test -tags sqlite_fts5 ./internal/db/ ./internal/server/ -count=1`

- **编排 `llm` 步超时放宽到 10min**：job 9「A股收盘总结」连续在 15:10 自动执行与手动 `run_job` 时失败于 `step "run" failed: ... context deadline exceeded`。`Runner.StepTimeout` 统一 5min，而该步是 5 轮 MCP 联网检索 + 长文生成，5min 不够。`Runner` 新增 `LLMStepTimeout`（默认 10min），`execWithRetry` 按 `kind` 选择；重试总预算同步按该值计算，仍受父 ctx（cron 15min）截断。新增 `TestRunnerLLMStepTimeout`
  - 校验：`go build -tags sqlite_fts5 ./...`、`go test -tags sqlite_fts5 ./internal/pipeline/ ./internal/server/ -count=1`

- **`run_pipeline` 的 `llm` 步把工具调用标记当正文，原样进入邮件**：模型在带 tools 的 `llm` 步里偶发以 `<tool_calls:6124c78e><tool_call:6124c78e>mcp_exa…</tool_call:…></tool_calls:…>` 文本形式回传工具调用，`aiChatAgent` 直接作为答复返回，`notify_user` 原样拼进邮件正文（实测 A股收盘补跑第 2 次的邮件 body 全是该片段）。新增 `stripToolMarkers`：先删除完整块，再清理未闭合的残留尾巴与嵌套块留下的孤立标签；在 `aiChatAgent` 返回前统一清洗，覆盖定时任务与 `run_pipeline` 两条路径（对话侧流式输出不在本次范围）
  - 校验：`go build -tags sqlite_fts5 ./...`、`go test -tags sqlite_fts5 ./internal/server/ -count=1`；新增 `TestStripToolMarkers`

- **pipeline 类型的定时任务 `llm` 步没有任何输出格式约束**：`renderAIJobPrompt` 的输出格式要求只注入 `type:"ai"` 的 job；`pipeline` 类型直接采用内联 Definition（`buildAIJobDefinition`），llm 步 prompt 写不写约束全凭配置者，模型把工具调用当正文输出（实测 `<tool_calls>…mcp_exa-websearch_web_search_exa…`）时就原样进了邮件。抽出 `aiJobOutputRule` 常量（新增第 6 条：禁止输出 `<tool_call>`/`<arg_key>` 等工具调用标记），新增 `injectOutputRule` 在 pipeline 归一化后给每个有 prompt 的 `llm` 步拼接；`tool`/`api` 步骤不动。初版要求「只输出 HTML 片段」，实测 pipeline 的 `tool/notify_user` 事件不带 `JobName`、跳过 AI 排版器走卡片模板 `mdToHTML`（只认 markdown），模型输出的 `<p>`/`<table>` 被整体转义成源码显示；最终统一改为要求 markdown（`#` 标题、`-` 列表、`|` 表格、`**` 粗体、`>` 引用），`mdToHTML` 与 AI 排版器都能正确处理。新增 `TestPipelineLLMOutputRuleInjected` 验证注入、原 prompt 保留与 tool 步不受影响
- **AI 邮件通知里的 markdown 表格与引用块未渲染**：`mdToHTML` 是极简转换器，只认标题/列表/粗体/行内代码/站内链接，`|...|` 表格和 `> ` 引用行走 default 分支原样输出成纯文本 div——A股收盘总结邮件里两张表格的 `|---|---|` 分隔行和 `> 说明` 直接以管道符/尖括号出现在正文中。补齐两类语法：管道表格以「表头行 + `|---|` 分隔行 + 数据行」识别（分隔行仅用于判定、不输出），生成 `table` 布局 + 内联边框样式（`border-collapse:collapse`、表头灰底），单元格内容仍经 `inline()` 做 HTML 转义与粗体/链接处理；连续 `>` 行合并为灰底左边框引文块。新增 `TestMdToHTML_TableAndQuote` 锁住渲染结果与转义
- **邮件卡片宽度过窄**：`emailTmpl` 的 `<table>` 写死 `max-width:560px`，A股收盘总结这类正文（含表格）被压在中间窄条、列多时尤其拥挤。改为 `max-width:880px`，保留 `width="100%"` + `margin:0 auto` 居中，窄屏下仍按视口自适应
- **分享创建表单两处收尾清理**：
  - **设置生效/失效时间无效**：`ShareModal.vue` 的 `el-date-picker` 用 `value-format="X"`，v-model 拿到 Unix **秒**时间戳字符串，`watch(dateRange)` 却直接 `new Date(v[0])`，解析成 Invalid Date 后 `.toISOString()` 抛 `RangeError`，`effectiveAt` / `expiresAt` 始终为空（后端 `POST /api/share` 用 `time.Parse(time.RFC3339, ...)` 校验）。改为 `new Date(Number(v[0]) * 1000).toISOString()`，结束时间同理；清空或单值时仍重置为空串
  - **删除无调用方的 `getShareFileRaw`**：`api/share.ts` 该导出在前端 / 后端 / 文档中均无引用，分享模式下载实际走 `dataSource.getFile` 的 blob；随之移除 `authFetch` 导入
  - 校验：`pnpm build`（`vue-tsc --noEmit` + `vite build`）通过

- **流水线里 `reindex_files` 后紧跟 `reindex_status` 误报「尚未触发过全量重建」**：`startReindex` 返回 `started:true` 后、后台 goroutine 执行到 `ReindexTree` 写进度快照（收集完全部文件之后）之前存在调度窗口，窗口内 `ProgressOf` 返回 nil——AI 聊天路径下一轮工具调用隔数秒（模型流式生成），总是错过窗口；流水线 `reindex → status` 背靠背步骤则命中（实测 16:50 定时触发的运行：`reindex` 步骤 `started:true`，`status` 步骤却返回 `{"note":"尚未触发过全量重建","running":false}`，llm 分析步骤把"状态不一致"写进了结果邮件）。修复：`startReindex` 起 goroutine 前同步调 `rag.MarkReindexStarted` 预写一份 `running=true`（Total=0）的初始快照，`ReindexTree` 收集完成后以带 Total 的快照覆盖；新增 `TestMarkReindexStarted` 锁住「预写后立即可查、不泄漏到其他 owner」
- **定时任务跑编排时 `reindex_files` 扫空目录"成功"结束（日志 `rag: reindex walk error path ""`）**：`withToolContext` 合成的 iris.Context 只注入 `userID`/`orgID`，而真实请求的 `userName`/`orgName` 由 auth 中间件写入——`userRoot()` 靠这两个 name 拼 `serDirAbs/{orgName}/{userName}/`，拿不到就返回空串。于是 `startReindex` 拿着空 root 调 `ReindexTree`，`os.ReadDir("")` 报错只记 warn，最终以 total=0"成功"结束，索引实际什么也没建。聊天里用同一个工具正常（有中间件），定时任务/编排路径必现。修复：`withToolContext` 按 id 经 `db.GetUserNames` 反查补齐 `userName`/`orgName` 两个 Values，合成上下文与真实请求身份对齐（`s.db` 为 nil 的单测构造跳过反查，保持原语义）。同一条日志里 `notify_user` 邮件投递成功，顺带验证了上一条 ctx 取消的修复

- **AI 侧栏「会话」列表显示 0 个会话，必须手动点刷新**：库里有历史会话（实测 user 1 有 2 条），`GET /api/ai/sessions` 也正常，但侧栏有两个打开入口——tab 走 `openRail()` 会拉数据，标题栏图标直接 `railOpen = !railOpen` 不拉数据；后者打开后默认停在「会话」tab，于是显示空列表。抽出 `loadRailData(tab)` 供两个入口共用，标题栏图标改走 `toggleRail()`；另加 `watch(dbSessionId)`，会话首次落库后若侧栏正停在会话 tab 就自动刷新一次（此前新建会话的条目不会出现在已打开的列表里）。校验：`vue-tsc --noEmit`、`pnpm build` 通过
- **AI 审批卡片的「批准 / 拒绝」点击失效，改变窗口大小后才生效**：剧场模式 `.ai-panel.theater` 用 `position:fixed` + `transform: translate(-50%,-50%)` 居中，`transform` 会新建合成层；面板内消息流式插入内容时 Chrome 的命中测试区域不随之更新，按钮视觉可见但点击落到旧区域，resize 强制重排才恢复。改为 `inset:0` + `margin:auto` 居中（同样居中、无合成层副作用）；同时给 `.ai-tool-confirm` 加 `position:relative; z-index:1`，避免被相邻消息的悬浮元素盖住命中区域。校验：`pnpm exec vue-tsc --noEmit`、`pnpm build` 通过

- **`notify_user` 工具触发邮件通知时报 `email notify: get user email failed` / `context canceled`**：`execNotifyUser` 发布 `user.notify` 事件用的是 `aiToolRunCtx(ctx)`（AI run 的 `runCtx`，或非对话路径的请求 ctx），而 `EventBus.Publish` 为每个订阅者起独立 goroutine 异步执行——run 结束时 `runCtx` 被 `defer runCancel()` 取消（请求路径则是 HTTP 响应完成即取消），异步 goroutine 里的 `GetUserEmail(ctx, ...)` 直接返回 `context canceled`，被误记为"获取邮箱失败"（用户邮箱实际已配置）。改为发布时使用 `context.Background()`，与 `aijob_trigger.go` 的既有处理一致；`send` 内部仍有 30s 独立超时，不受影响

- **每次打开文件都会多一条 `GET /api/tree?path=<文件>` 404**：打开文件 → `activeTabPath` 变化 → `ExplorerSidebar` watch → `treeStore.expandTo(文件路径)`，`expandTo` 为区分「未加载的目录」与「文件」会直接对目标调 `loadDir`，而 `/api/tree` 只接受目录，文件必然 404（前端 catch 静默忽略，功能正常但控制台每次一条红）。新增 `knownFile`：探测前先查父目录 `dirCache` 清单，该名字已出现在 `files` 里就跳过 `loadDir`（根目录/祖先目录在展开时必然已加载，常规打开文件都能命中），实现放在 `useTreeStore.ts`；`pnpm exec vue-tsc --noEmit` 通过
- **删除当前 AI 会话后页面报 `TypeError: can't access property "streaming", w.value is undefined`**：`removeSession` 先 `chatSessions.delete(s.key)` 再判断 `s === current.value`，删除后 `current`（`chatSessions.get(currentKey.value)`）已解析为 `undefined`，比较恒为 `false`，`activate(newSession())` 永不执行，`currentKey` 悬空指向已删除会话；随后 `streaming` / `dbSessionId` 等 `computed` 重算直接读 `undefined.streaming` 抛错（只有一个会话时必然命中，删非当前会话不受影响）。改为删除前先取 `isCurrent = s === current.value`，删除后据此切换新会话；`pnpm exec vue-tsc --noEmit` 通过
- **删除指向目录的符号链接后，RAG 索引残留成孤儿**：`handleDeleteFile` 用 `os.Lstat` 的 `info.IsDir()` 作索引清理的目录判定，符号链接返回 `ModeSymlink`、`IsDir()` 恒为 `false`，于是 `HandleDelete` 走精确路径分支 `path = '/docs'`，索引里实际存的 `/docs/xxx` 子路径（实测 151 个文件 / 3937 个 chunk）一条也没删掉——文件已不可达却仍被 AI 检索命中。新增 `indexIsDir`：链接条目用 `os.Stat` 跟随目标判定目录（断链退化为非目录），在 `os.RemoveAll` 之前求值（删除后链接不存在，无法再 Stat），磁盘操作仍只删链接本身、不动目标；日志里的 `isDir` 保留 `Lstat` 语义，表示被删除的条目类型
  - 同一判定用在 `handleRename` / `handleMove`：`HandleRename` 收到的 `IsDir()` 同样来自 `Lstat`，重命名/移动目录链接时走精确路径改写，`/link/...` 子路径索引全部留在旧路径下（指向已不存在的路径），改为在 `os.Rename` 之前用 `indexIsDir` 求值并按前缀改写
- **`000021` 迁移在存量库半途中断，留下 `dirty version 21` 导致服务无法启动**：`ai_sessions_v2` 声明了 `FOREIGN KEY(user_id) REFERENCES users(id)`，连接串又开启 `_foreign_keys=on`，历史库里 2 条会话的 `user_id`（2、5）指向已删除用户，复制进新表时被 `FOREIGN KEY constraint failed` 拒绝；`golang-migrate` 把版本标为 dirty，此后每次 `m.Up()` 都直接报 `Dirty database version 21`：
  - `000021` 的 `up`/`down` 脚本在表重建段用 `PRAGMA foreign_keys=OFF` → 重建 → `PRAGMA foreign_keys=ON` 包裹（与 `000003`/`000007` 一致；`migrate.go` 的 `NoTxWrap=true` 保证 PRAGMA 在事务外生效），孤儿会话不再阻断迁移与回滚
  - 新增 `TestMigration000021WithOrphanSession`：`Migrate(20)` 后造一条孤儿会话再 `Up()`，复现并锁住该场景；此前 `TestMigration000021RoundTrip` 为省事关掉了 FK，与生产环境不一致，未能暴露该问题
  - 修复前用 `sqlite3 .backup` 做了库备份；当前库在单事务里补完半迁移状态（复制 4 行会话 → 重建主表 → 恢复索引 → `dirty=0`），实测重新编译后启动正常
  - 校验：`go test -tags sqlite_fts5 ./...` 全绿
- **工具审批卡片下方多出一条空白条**：`ToolCallList.vue` 的结果区 `<pre class="ai-tool-result">` 在卡片处于「待确认」时被 watch 预先展开，但此时工具尚未执行、`c.result === undefined`，`resultText()` 返回空串，于是渲染出只有 padding 与上边框的空白区域；改为 `v-show="open.has(i) && c.result !== undefined"`，结果到达后才显示。同时修正 watch 注释——原写「自动展开是为让批准/拒绝按钮可见」，实际按钮由独立的 `v-if="c.approval === 'pending'"` 控制，预先展开是为了批准后结果直接可见
- **编排流程图画布未铺满、圆角双层缝隙**：`PipelineGraph` 的 `.pg-scroll` 自带 `border` + `border-radius` 且高度只随内容，父级 `.pipe-board` 同样是圆角容器，导致左上角出现双重描边缝隙、点阵网格只占顶部一条、下方大片空白。改为 `.pg-wrap` / `.pg-scroll` 在 board 内 `flex:1` 撑满剩余高度，去掉内部边框与圆角（由父级 `overflow:hidden` 统一裁切），画布用 `flex + margin:auto` 在可用空间居中（超宽时仍可横向滚动且不裁左侧）
- **刷新后 AI 回复变成 `⚠ Error in input stream` 且不再续输出**：上一轮把 `streamReply` finally 里的 `setRunId(s, null)` 改为无条件执行，而 catch 又把任何异常（含浏览器刷新导致的 `ReadableStream` 中断）一律设为 `recoverable=false` —— pending run 记录被清、reader 的原生错误被当作业务错误写成 `⚠` 占位并落进会话快照，刷新后 `resumePendingRuns()` 无记录可恢复。实测服务端 `ai_runs` 里对应 run 已 `status=done` 且有完整回复，纯前端误判：
  - `api/ai.ts`：SSE `event: error` 抛出的错误打 `business=true`，与客户端流中断区分（`chatStream` 的重抛逻辑保留该标记）
  - `useAIChat.ts`：catch 里只有「用户主动停止（`s.resumeStopped`，不依赖 `AbortError` 名称）」或「服务端业务错误（`e.business`）」才判为不可恢复；刷新/网络中断且已拿到 runId 时保持 `recoverable`，不写 `⚠` 占位、不弹 toast、保留 pending 记录，由本 tab 的 `pollRun` 或刷新后的 `resumeOne` 按游标补齐
  - 局限：修复前已落库的 `⚠` 占位消息不会被自动纠正（当时 pending 记录已被清、消息本身也未存 runId），需点「重新生成」或删掉该条；之后的刷新均走恢复链路
- **邮件列表项里的 `**粗体**` 失效**：`mdToHTML` 原用 `strings.TrimLeft(t, "-*·• ")` 剥离列表符号，会一并吃掉内容前导的 `*`（`- **重点**` → `重点**`，粗体标记残缺）；改为按 `- ` / `* ` / `· ` / `• ` 具体前缀 `TrimPrefix`，只剥离列表符号本身
- **AI 对话面板左缘拖拽调宽失效**：消息目录刻度容器 `.ai-toc`（z-index:2，left:0 宽 48px）盖住了拖拽条 `.ai-resizer`（z-index:1，宽 8px），面板中部拖拽条不可点击、仅头尾狭窄区域可触发；将 `.ai-resizer` 提到 z-index:3 恢复整条可拖拽

### Fixed

- **`run.json` 的步骤是转义字符串而不是结构化字段**：`jobRunFileRun.Steps` 原为 `string`，回填时直接塞了库里的 `steps_summary`（本身就是 JSON 文本），于是整段明细被二次转义成一个超长字符串，`output` 反而只剩「## 执行步骤」的骨架
  - 改为 `steps []slimStep`：每步只留 `id`/`uses`/`status`/`durationMs`/`attempt(s)`，`output`/`reasoning`/`log` 不重复进 `run.json`（明细在同目录 `steps.json`）
  - 执行结束时由 `writeRunArtifact` 用 `slimSteps(res.Steps)` 填充；`stepsSummary` 字段彻底移除
  - 存量 65 个 `run.json` 用 `scripts/normalize-run-json.py` 规范化：解析旧字符串 → 明细写 `steps.json` → `run.json` 换成骨架数组 → 旧 `output` 若是骨架则提升为该步真实正文（57 个转换、8 个本就无该字段、0 失败）
  - 校验：`TestRenderJobRunJSONStructure`（steps 是数组、无 `stepsSummary`、明细不重复）、`TestParseJobRunJSONToleratesLegacy`（旧文件仍可读）

### Changed

- **邮箱成为用户唯一键且必填**
  - 迁移 `000023_users_email_key`：现有邮箱统一小写去空格；空邮箱回填 `<name>@workbench.local`（本地 `admin` 已回填，可在设置里改）；建唯一索引 `idx_users_email`
  - `db.CheckEmail`：必填 + 格式校验（单个 `@`、域名含点、无空白），`NormalizeEmail` 统一小写；`ErrEmailRequired/ErrEmailInvalid/ErrEmailTaken`
  - `CreateUser` / `UpdateUserEmailByID` 强制校验并查重（`EmailTaken` 支持排除自己）；清空邮箱现在会被拒绝
  - 登录改为**只认邮箱**（`POST /api/login {email, password}`，大小写不敏感，不再需要 `orgId`）；`/api/set-password` 同样以邮箱定位账号，首次初始化新增 `email` 与可选 `name`（缺省取邮箱前缀）
  - `UpsertUser` 保留给种子/测试，内部派生 `<name>@seed.local`；生产初始化走新增的 `UpsertUserWithEmail`
  - 管理端：创建用户必填邮箱；改邮箱不能清空；冲突分别返回 `email already used`
  - 前端：登录表单改「邮箱」+ `type=email`；`authApi.login(email, password)`
  - 校验：`TestHandler_Login` / `TestHandler_LoginWithoutOrg` / `TestHandler_SetPassword_*` / `TestHandler_AdminCreateUser` / `TestHandler_AdminUpdateUser` 同步；删除已不可能出现的「无邮箱跳过邮件」用例

### Added

- **任务邮件抄送：直接在 users 表里选人**
  - `jobs.notify_json` 增加 `cc: [userID…]`（与 `email` 同结构），不新增关系表——抄送对象就是同组织的真实用户
  - 保存时校验：去重、排除本人、最多 10 人、必须同组织（`validateJobCC` + `db.CountOrgUsers`）
  - 投递时 `jobCCUsers` 解析：同组织 + 有邮箱才发；没邮箱的进审计 `cc.skipped`，不阻塞主收件人
  - 邮件：`schedule.UserNotifyEvent.CC` → `EmailNotifier.send(..., cc)`，逐个 `RCPT TO` + `Cc:` 头（仅定时任务结果邮件带，任务到期/提醒邮件仍只发本人）
  - 站内信：抄送对象各收一条 `抄送 · <任务名>` 的副本（`source=job_run`，可追溯）
  - 界面：`/jobs` 表单新增「邮件抄送」选择器（同组织用户，无邮箱的置灰），`PUT` 时随 `notify` 一起提交；用户目录接口 `GET /api/users/directory` 只回 id / 名字 / 是否有邮箱
  - 校验：`TestValidateJobCC`（同组织/本人/跨组织/超量）、`TestJobCCResolution`（有邮箱解析、无邮箱跳过）、`TestBuildMailCC`（Cc 头有无）、`TestCCInboxSubject`

- **任务定义的「能力别名」：`files` / `web_search` / `sandbox`**
  - 起因：MCP 工具名随部署变化（`mcp_exa-websearch_web_search_exa`、`mcp_tavily_*`），沙箱开关与否也影响 `run_code` 是否存在；模板里写死具体名字换机器就失效
  - `Server.expandToolAliases`：`files` → `read_file`/`write_file`/`search_files`/`list_dir`；`sandbox` → `run_code`（沙箱未启用则展开为空）；`web_search` → 所有 `mcp_*` 且名字含 `search` 的工具；其余名字原样保留（未知名仍由校验报 `unknown tool`）
  - 展开点：`validateAIJobDefinition`（工具白名单与 allowWrite）、`runLLMStep`（注入给模型的工具表）、`defHasWrite`（写副作用判定，别名含写工具时任务不自动重试）、`checkToolAllowWrite`（allowWrite 里的别名同样展开）
  - 观察型模板改用别名：`tools: [recall, query_activity, remember, files, web_search, sandbox]`、`allowWrite: [files, web_search, sandbox]`、`maxRounds: 8`；prompt 说明「需要外部信息用 web_search 核实、需要计算用 sandbox、结论要留档用 write_file」
  - 校验：`TestExpandToolAliases`（四类展开、不误带非检索 MCP、沙箱开关影响、去重与未知名保留）、`TestDefinitionWithToolAliases`（别名过校验、`files` 能授权 `write_file`、无 allowWrite 时拒绝）、`TestDefHasWriteWithAliases`（`files` 视为写）

### Changed

- **回退「过程数据文件化」：正文回到数据库，`/.agent` 目录不再使用**
  - 对话：重建 `ai_session_messages`（迁移 `000023`），从 `/.agent/sessions/*.json` 导回 **158 条消息**；`/api/ai/sessions` 回到「库里读正文、库里写正文」，文件写入与删除逻辑全部移除
  - 任务执行：`job_runs.output` 恢复写入与读取（4KB 截断），从 64 个 `run.json` 导回正文；不再写 `run.json` / `steps.json` / `job.json`
  - 编排明细：`pipeline_runs.steps` 恢复完整步骤（从 `steps.json` 导回 1 条，其余 37 条本就是全量），删除 `payload_path` 与读取合并逻辑
  - 记忆：回到 `job_state`（`update_state` 工具 + 执行前注入），观察型模板改回 `query_activity` + `update_state`，去掉 `read_file` / `write_file` 与 `context.memory`
  - 站内信落点回到 `/jobs?id=N`，回复不再带记忆文件；RAG 恢复「隐藏目录一律跳过」，去掉 `.agent` 例外与 `/runs/` 载荷判断
  - 删除的模块：`agentdir.go`、`aisession_files.go`、`aisession_store.go`、`aijob_artifacts.go`、`jobrun_file.go`、`pipeline_payload.go`、`session_sync.go` 及对应测试；`-sync-sessions` / `-sync-job-runs` 开关一并移除
  - 库结构：`jobs` / `job_runs` / `pipeline_runs` / `ai_sessions` 删掉 `file_id`、`artifact_path`、`payload_path`；`schema_migrations` 回到 23
  - 磁盘：`preview/cm/.agent`、`preview/cm/yiiewang/.agent` 已删除（共 4.3 MB / 141 个文件），数据先导回库再删
  - 校验：`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 与 `pnpm build` 全绿；抽查会话 12 个、消息 158 条、任务执行正文 64 条、编排 92 条均在库

- **`.agent` 目录完整重构：按对象组织 + 统一 12 位 file_id**
  - 结构：`jobs/<jobFileID>/{job.json, memory.md, runs/<runFileID>/{run.json, steps.json}}`、`pipelines/<fileID>.json`（仅独立编排）、`sessions/<fileID>.json`；一次执行的“结果 + 每步明细”进同一目录，不再分居 `jobs/` 与 `pipelines/` 两棵树
  - id 统一：`jobs` / `job_runs` / `pipeline_runs` 各加 `file_id`（迁移 `000025`，12 位 base32，`file_id <> ''` 的部分唯一索引）；会话 16 位统一成 12 位；主键不变（整数/UUID 仍是内部键，只用于文件名的是 `file_id`）
  - 域：个人任务 `<org>/<user>/.agent`、公共任务 `<org>/.agent`（取消 `_global`）；任务已删的孤儿执行落 `jobs/_orphan/<runFileID>/`
  - 新增 `job.json`（定义快照，执行后刷新，标注“以库为准”）与 `.agent/README.md`（首次写入时生成的一次性自述）
  - 执行结束写 `run.json`；编排过程写 `runs/<runFileID>/steps.json`（任务内）/ `pipelines/<fileID>.json`（独立编排）；读取仍走库里的 `artifact_path` / `payload_path`
  - 数据搬迁一次性完成：`scripts/migrate-agent-layout.py`、`scripts/migrate-run-artifacts.py`；本地 `moved=55/pruned=4` + `moved=12/skipped=46`，最终 65 个 `run.json`、10 个会话、6 个 `job.json`，`_global` 已删除
  - 顺带修正公共任务数据：`jobs.org_id = 0`（每日工作总结）改为所属机构，否则产物无处归属
  - 校验：`TestAgentLayout`（路径与 12 位命名）、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`、`TestJobRunArtifactWriteAndHydrate` / `TestJobRunArtifactGlobalRoot`（机构域读取）；`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 全绿

- **移动端布局与交互对齐浅色原型（`frontend/prototype/mobile-ui-light.html`），并把原型有、应用缺的模块以真实数据或占位补齐**：原移动端只做了功能收敛，信息层级与原型差距明显（首页无通知入口与最近文件、文件页无面包屑与分组、待办无分段筛选且详情是全屏弹窗、我的页没有概览与账户分区、AI 页摘要条混在消息流里、分享页没有只读提示）。按原型逐页重排：
  - 首页（`MHome.vue`）：问候区补通知铃铛（当前无通知中心，点击提示「暂无新通知」占位）；Hero 标签显示 AI 模型与在线状态（`getAIStatus`）；快捷入口描述改为实际计数（文件数 / 进行中任务数 / 已启用定时任务数）；新增「最近文件」区块（根目录前 3 个文件，点击进预览）与「全部 N →」入口
  - 文件（`MFiles.vue`）：顶栏固定为「返回 + 文件 + 刷新」；补面包屑（根目录 → 逐级可点）；目录与文件拆成两张卡，带 `目录 · N` / `文件 · N` 计数头；文件行改用类型徽标（GO/MD/YML…）+ 大小；移除 `..` 上级行
  - 待办（`MTodo.vue`）：列表改为「概览卡 + 三态分段筛选（进行中/待办/已完成，各带计数）」，任务行补优先级色条、负责人首字母与友好截止时间（今天/明天/周X/逾期 N 天）；详情从全屏弹窗改为底部抽屉（`ModalShell` 新增 `sheet` 形态，仅 ≤900px 生效），含三态切换、markdown 正文、计划/截止 kv、关联文件胶囊
  - 我的（`MProfile.vue`）：补概览统计（文件 / AI 会话 / 任务，均为现有接口真实数据）与「账户」「组织」分区；账号行补说明副标题，邮箱编辑改为行内单行（输入框 + 取消/保存）；组织列表常显并标注各组织角色，当前组织打勾
  - AI（`MAI.vue`）：上下文摘要与对话共用同一个滚动容器，摘要是 `.mai-list` 内首个 `position: sticky; top: 0` 元素，圆角 20px 20px 14px 14px（上圆角跟随容器）；消息区 `padding-top: 0`、20px 圆角，去掉会把内容盒顶边上移的负 top / 负 margin 方案；表头下沿补 14px 白色→透明渐变遮罩（挂在 `summary::after`，不会被 `<details>` 收起隐藏，`[open]` 时隐藏以免盖住浮层），消息滚到 sticky 表头下时淡出而不是硬切出半行字，高度与列表 flex gap 的首条消息留白一致；无摘要时首条消息用 `margin-top: 14px` 留白；顶栏下内边距 10→4px；展开的摘要正文改为绝对定位浮层（`top: 100%`、`max-height: 34vh` 内滚、投影托起），不参与布局，展开时消息区高度不变、不被挤压；展开态表头去掉下边框与下圆角、上圆角保持 20px，由浮层补下圆角；模型胶囊补状态点；顶栏、消息区、输入区左右留白统一为 18px
  - 引用文件（`FilePickerModal.vue`）：原来是一个「工具行 + 直角方框树 + 底部按钮」的方框弹窗，与任务详情抽屉不是一套语言。改为与任务详情相同的底部抽屉：把手 + 15px 粗标题 + 右上关闭；分区卡片式排版——当前目录路径 + 「上传到当前目录」胶囊按钮，目录树收进 14px 圆角白卡（行 10px 内圆角、文件夹/文件图标、选中态浅钢蓝底），文件右侧改为圆形勾选圈；底部「已选 N 个」+ 取消 / 确定（石墨底主按钮）。PC 端保持普通弹窗形态、只把方框换成同一套卡片与按钮
  - 预览排版（`styles/mobile.css`）：文件预览的 Markdown 与 AI 对话正文统一到同一套口径（`ai-chat.css` 的 `.ai-md`）——正文 13px/1.65、h1–h4 14px/600、行内码与代码块 12px、表格 12px、引用块只留 3px 左竖线；预览卡改为助手消息卡同款（18px 圆角、13×15px 内边距、1px 描边 + 轻投影），此前 12px 正文 / 18px h1 / 10.5px 代码的「文档口径」与对话不一致；手机隐藏常驻目录栏与文档元信息行（没有横向空间，原型也只有正文）
  - 分享（`MShareView.vue`）：补「只读分享 · 有效期内可查看」提示条（公开接口不返回到期时间，文案为占位）；目录/文件分组卡片与类型徽标；取消密码弹窗后保留页内密码卡，可直接输入重试
  - 公共层（`styles/mobile.css`）：顶栏去掉分隔线并统一 18px 内边距，返回键/图标键改为 32/34px 圆角块，新增区块标题、卡片列表、行、类型徽标等共享类；新增 `views/mobile/fileTile.ts` 统一文件类型徽标映射
  - 顶栏底色（`styles/mobile.css`、`MAI.vue`）：原顶栏带 `rgba(243,244,247,.88)` + 毛玻璃，会把顶部极光压成一条近乎纯白的横带，与下方蓝色调背景出现硬分界（原型顶栏直接透出极光）。改为透明、取消 sticky（各页正文均在自己的滚动容器里），页面顶部恢复原型那种连续冷蓝渐变
  - 版心宽度（`MobileLayout.vue`）：移动端版式原来在 ≤900px 的宽屏下会一路拉宽到 640px（平板/桌面预览时卡片与 12–19px 的固定字号比例明显偏离 390px 原型，统计卡被拉成扁长条）。改为正文列 `max-width: 430px`、底部导航 `max-width: 402px` 居中，宽屏下保持手机版尺，真机（≤430px）仍按全宽自适应
  - 顶部留白（`MobileLayout.vue`、`MProfile.vue`）：原型状态栏 48px、内容从其下方开始；应用只写了 `env(safe-area-inset-top)`，桌面预览/安卓上该值为 0，正文直接贴住视口顶端，比原型高出一整条状态栏。外壳顶部改为 `max(env(safe-area-inset-top), 48px)`（刘海机取系统安全区，其余兜底 48px），「我的」正文上内边距 4→10px，卡片距顶 58px 与原型对齐
  - 校验：`npx vue-tsc --noEmit`、`npx vite build`（未启动服务，按 `?solo=N` 单帧对照原型核对结构）
- **移动端 UI 由深色极光改为浅色 Aurora Glass（严格换色，布局与交互不变）**：深色版在内容页上颜色过重——导航中央的紫青发光球、Hero 卡的紫青渐变与粉青光斑把注意力从正文上拉走。按已确认的浅色原型（`frontend/prototype/mobile-ui-light.html`）只替换配色，DOM 结构、尺寸、间距、圆角、字号与交互逻辑一律不动；PC 端选择器不命中，观感不变：
  - 令牌（`styles/mobile.css`）：`--bg #f3f4f7`、`--glass #ffffff`、`--sidebar-bg #f7f8fa`、`--text #16181f`、`--text-dim/-muted` 改为深色低透明、`--accent/--selected #4f6785`（钢蓝）、`--border rgba(22,25,34,.10)`、`--code-bg #f6f7fa`、`--grad` 改为钢蓝→灰青
  - 背景（`MobileLayout.vue`）：紫/青/粉三团光斑改为冷灰蓝(.42) + 灰青(.30) 两团，另两团隐藏，暗部回归接近白
  - 底部导航：深色玻璃改白色玻璃（`rgba(255,255,255,.88)` + 深色 8% 描边 + 浅投影）；AI 球由渐变发光改为深石墨球 + 白色 5px 抠边，选中态加 2px 灰青内描边；当前 tab 不再用白色文字，改 `--text`，取消紫色 drop-shadow
  - 首页（`MHome.vue`）：Hero 渐变改「灰蓝 → 白」，主按钮改深石墨底白字，光球改银灰金属球，功能图标底色降饱和（灰青/钢蓝/中性灰），未读点改灰青
  - AI 对话（`MAI.vue`）：顶栏/输入区改白玻璃与浅色渐变遮罩、发送键改深石墨圆钮；用户气泡由渐变胶囊改浅灰蓝底深字；助手消息卡改纯白 + 1px 描边；代码滚动条与卡内分隔线改深色低透明；`mark` 改浅黄底深字；抽屉改 `--sidebar-bg` + 白卡片
  - 我的（`MProfile.vue`）：身份卡改「灰蓝 → 白」浅渐变，头像改浅银灰，角色胶囊改中性；输入框/组织项改白底，选中组织与主按钮改钢蓝/深石墨，退出登录改淡玫瑰底
  - 待办（`MTodo.vue`）：完成度圆环渐变改钢蓝→灰青，优先级三色（高/中/低）与详情状态按钮降饱和，复选框描边改深色 20%
  - 文件预览（`MFileView.vue`）与 Markdown/hljs（`mobile.css`）：预览底色改浅色，正文/表头/斑马纹/链接/语法高亮全部换深色端配色，避免浅字压浅底
  - 校验：`npx vue-tsc --noEmit`、`npx vite build`；浅色原型逐帧截图核对，并脚本比对两版原型的布局属性（padding/margin/宽高/gap/flex/圆角/字号/定位）差异为 0、DOM 结构一致

- **移动端 UI 换肤为「Aurora Glass」**：按已确认的原型重做视觉层，页面逻辑与接口不动（原型留存 `frontend/prototype/mobile-ui.html`；配色已于后续改为浅色，见本分节首条）：
  - 主题令牌：`.m-app` 内覆盖全局浅色变量（`--bg/--text/--border/--accent/--code-bg` 等）为深色极光配色，新增 `--grad`（紫青渐变）与 `--glass`（玻璃底）；`MobileLayout` 增加 `.m-aurora` 光斑背景层，各页沿用原变量即自动跟随，PC 端不受影响
  - 底部导航：整条改悬浮玻璃胶囊（圆角 24 + 背景模糊），AI 拆出做成居中悬浮球（紫青渐变 + 光晕），其余 4 项左右各 2，安全区用 `margin-bottom: calc(12px + env(safe-area-inset-bottom))`
  - 首页：问候区 + AI Hero 卡（渐变底 + 光球 + 白色 CTA「开始对话」）+ 功能宫格（文件/待办各占半栏，AI 定时任务整行宽）；移除原纵向大列表
  - 文件：列表统一圆角玻璃卡（`.m-list`），文件图标按扩展名分组配色（`ext-code/doc/conf/img/other`，新增 `extCls()`），目录独立粉色
  - AI 对话：顶栏玻璃悬浮、用户气泡改渐变胶囊（`:deep(.ai-bubble.user)` 覆盖全局气泡）、输入区改悬浮玻璃框 + 渐变发送键
  - 待办：新增完成度圆环概览卡（`donePct`/`ringOffset` 由 `tasks` 派生，含三状态计数），任务卡改玻璃卡，优先级改彩色胶囊（高/中/低三色），详情弹窗状态按钮同步深色
  - 我的：身份卡改渐变背景 + 圆角方形头像 + 半透明角色胶囊，信息行/组织项/退出按钮改深色玻璃
  - 校验：`npx vue-tsc --noEmit`、`npx vite build`

- **定时任务详情页「叠加运行」改为「运行视图」**：日志上来之后，原来的叠加模型暴露了四个问题——日志只在 Inspector 里按节点看（一次运行要逐个点节点，时间线断开）、进详情页不会自动跟随正在跑的运行、DAG 走 SSE 而执行记录卡片另走 3s 轮询 `pipeline_runs`（两套实时机制状态会打架）、跑完只有 `stepsSummary`，归档的 `steps[].log` 没有入口。改为：
  - 一次运行 = 一个 `activeRunId` 上下文：DAG 只管步骤状态，新增「运行控制台」按到达顺序把全部步骤日志分块合并（相邻同步骤聚成一块、可按步骤过滤、复制、可折叠、运行中自动跟底、上翻暂停跟随）
  - 入口统一：`viewRun` 打开运行视图（运行中建 SSE 订阅，已结束直接回放归档结果与日志）；「立即执行」拿到 `pipelineRunId` 后直接订阅（不先 GET，避开新建 run 的读竞态）；进入任务详情页自动跟随最近一次 `running` 的执行
  - 日志状态收敛为一份 `runLog`（`{step,text}[]`）：SSE `log` 增量追加、`reset` 回放替换该步、终态快照用 `logsFromSteps` 整体校正；Inspector 的「日志」页签由 `logsByStep` 从同一份日志派生，不再维护副本
  - 删除 `useJobRuns` 的 3s 轮询与 `runLiveSteps`：执行记录只读 `stepsSummary`，运行中的实时步骤交给运行视图；SSE 结束后照旧刷新执行记录。文案相应改为「跟随本次运行 / 查看运行日志」
  - 校验：`npx vue-tsc --noEmit`、`npx vite build`（后端接口未改）
  - 文档同步：`02` §9.3 / §9.4、`03` §5.9
- **编排 `llm` 步改为流式读取 + CI 风格步骤日志**：此前后台模型调用是整包非流式请求（`io.ReadAll` 后一次解析），一步 llm 跑几分钟期间前端只有「运行中…」，看不出卡在哪一轮；慢运行的典型形态（`fetch_news` 2m27s → `analyze` 3m57s）只能从耗时反推：
  - 后端流式化：新增 `aiChatRound`（自 `aiChatCompletionStream` 拆出，额外返回本轮 `usage`），定时任务 / 编排 llm 步 / 会话摘要 / 邮件排版统一发 `stream:true` + `stream_options.include_usage`；新增 `streamAIReader` 承接原 `forwardAIStream` 的逐行解析循环（`tap` 转发下游 + `onDelta(kind,text)` 回调增量），`parseAIDataLine` 同时返回正文与思考增量并累计 `Reasoning`
  - 步骤日志：`pipeline.RunContext` 增 `SetLogHook` 与 `Logf`（`[HH:MM:SS]` 前缀 + 换行），`StepResult` 增 `log` 字段；`runPipeline` 注入钩子写 `pipelineLive`，单步上限 64KB、触顶截断并补一行提示，终态 `attachLogs` 并进步骤结果后随 `pipeline_runs` 归档；`GET /api/pipeline/runs/{id}` 运行中也返回已产生的日志
  - SSE：新增 `log` 事件（`{step,text,reset?}`），执行侧逐块写入、下发按 200ms 合批（攒满 16KB 立即刷），订阅时先回放已有日志（`reset:true`，前端按覆盖处理，刷新/中途接入不重不漏）
  - 日志内容：执行包装层记每步 `开始 <kind>：<name>` 与「完成/失败（耗时）」；`execPipelineLLM` 记 prompt 字数与工具清单、上游首字、每累计 2000 字一条推进、最终生成字数；`aiChatAgent` 记工具轮次上限与模型、每轮请求（消息数/工具数）、首字/耗时/`finish_reason`/正文与思考字数、工具名与参数（200 字截断）、工具返回字节数与耗时、累计 tokens、最终回答字数
  - 前端：节点 Inspector 拆「输出 / 日志」页签（等宽、自动跟底部、用户上翻后暂停跟随、一键复制），`api/pipelines.ts` 增 `onLog` 与 `PipelineStepResult.log`；新增 `formatDuration`（`147548ms` → `2m28s`，1s 以下保留毫秒）替换执行记录与流程图 chip 的原始毫秒显示
  - 测试：`aijob_agent_test.go` 的 `agentTestServer` 与 `aicompact_test.go` 的上游 mock 从整包 JSON 改为 SSE 分片（新增 `writeChatReplySSE` 转换器）；新增 `TestPipelineLiveLogs`（订阅回放、增量、单步截断、归档合并），`TestPipelineRunStreamLive` 增 `log` 事件断言
  - 校验：`go build -tags sqlite_fts5 ./...`、`go test -tags sqlite_fts5 ./internal/... -count=1`、`go test -race -tags sqlite_fts5 ./internal/server/ -run TestPipeline`、`npx vue-tsc --noEmit`、`npx vite build`
  - 文档同步：`02` §9.3 / §9.4、`03` §5.9 / §7.3
- **编排运行进度改为「内存直推 + 终态归档」**：上一版每次步骤状态迁移都整份重写 `pipeline_runs.steps`，SSE 端点再 1s 轮询这张表比对 JSON 当消息总线用——写入量随「已完成步的大输出 × 剩余迁移次数」放大，实时性也被 1s 轮询卡住：
  - 运行态：新增 `server/pipeline_live.go` 的 `pipelineLive` hub（`start` / `update` / `finish` / `snapshot` / `subscribe`，单把互斥锁；订阅缓冲 1，落后时丢旧值保最新）。`runPipeline` 每次状态迁移只 `update` 内存并广播，`Runner.Run` 返回后先 `save()` 归档终态再 `finish()` 摘掉内存态——读取方任一时刻看到的都是「内存里 running」或「库里终态」
  - SSE：`GET /api/pipeline/runs/{id}/stream` 改为订阅内存态，状态迁移即推送，不再查库；无内存态（已结束 / 进程重启遗留）读一次库推终态后关闭（遗留的 `running` 行不再挂到连接寿命上限）。`GET /api/pipeline/runs/{id}` 运行中把内存步骤覆盖到库里的行上，「立即执行」后 3s 轮询的卡片照常看到进度
  - 修一个被旧实现掩盖的缺陷：`loggingMiddleware` 的 `ctx.Record()` 会把整个响应体攒到请求结束才吐，而跳过名单里只有 `/api/media`、`/api/ai/chat`——编排进度 SSE 一直拿不到增量（旧实现事件大且间隔久，看起来"在更新"）。抽出 `streamingSkipPrefixes()` + `isStreamingPath()`，压缩与 `Record()` 共用，名单补 `/api/pipeline/runs/`
  - 崩溃回收：`markInterruptedRuns` 补 `pipeline_runs`（`running` → `failed` + `service restarted`），进程被强杀后不再留一条永远 running 的运行记录
  - 校验：`go build -tags sqlite_fts5 ./...`、`go test -tags sqlite_fts5 ./internal/server/ ./internal/db/ ./internal/pipeline/ -count=1`、`go test -race ./internal/server/ -run TestPipeline`；新增 `TestPipelineLiveHub`（广播/落后丢弃/跨 run 隔离/终态摘除/重复 cancel）、`TestPipelineRunStreamLive`（订阅即推、迁移即推、终态 progress+end、未被压缩）、`TestPipelineRunGetOverlaysLive`（运行中读内存、结束后读归档），`TestMarkInterruptedRuns` 补 `pipeline_runs` 断言
  - 文档同步：`02` §9.2 / §9.3 / §9.4、`03` §5.9 / §7.3
- **AI 系统提示词协议优化：检索前置、引用可溯源、read_file 边界收敛**：
  - `aiSystemPrompt` 重写为 6 条：文件内容类问题**必须先 `search_files`**（即使已知路径也不跳过）；通用知识/方案讨论不检索（独立成条）；回答必须标注来源（服务端注入的编号片段标 `[n]`，工具检索结果标「路径 第N行」）；`read_file` 仅限「检索命中但片段上下文不足」与「用户明确要求看完整内容」两种场景；写操作先说明计划、一次一个等确认；结论优先、不编造
  - `search_files` 工具描述同步为「必须先检索」，片段不足时换关键词而不是转为读取整个文件
  - 引用标注的取舍：`[n]` 只对服务端注入的编号片段生效（前端 `ragHits` 只含前置检索结果，工具二次检索的命中没有对应卡片），因此工具结果改用「路径 第N行」标注，避免产生点了没反应的悬空编号
  - 新增 `TestAISystemPromptProtocol` 锁定时间锚点与上述协议要点
  - 校验：`go build -tags sqlite_fts5 ./...`、`go test -tags sqlite_fts5 ./internal/server/ -run 'TestAISystemPromptProtocol|TestHandleAIChat' -count=1`
- **定时任务侧栏选中态与 AI 会话列表统一**：`.aijobs-s-item.active` 原为左侧 3px accent 竖条 + `--code-bg` 底色 + 标题变 accent 色，改为与 `.ai-session-item.current` 一致（`--active` 浅底 + 1px accent 描边）；描边用 `inset 0 0 0 1px` 绘制，避免加 border 造成 1px 尺寸抖动，标题不再变色
  - 校验：`npx vite build`
- **重构：断开 `indexStore ↔ useTreeStore` 循环依赖，auth 收敛为单一入口**：
  - `useTreeStore` 依赖 `indexStore` 的 `dsListDir`，而 `indexStore` 为做身份重置反向 import `treeStore`（`resetIdentityScopedState`）与 `openFileFromHash` 里的 `treeStore.expandTo`，形成双向依赖。新增 `stores/identityReset.ts`（聚合 indexStore/treeStore/todoStore 的重置逻辑与新位置的 `registerTodoAppReset`）与 `composables/openByHash.ts`（`openFileFromHash`），`indexStore` 现在除 API 与类型外不再 import 任何项目内模块
  - 移除 `stores/indexStore.ts` 与 `stores/todoStore.ts` 的 auth 转发（`authToken`/`currentUser`/`checkAuth` 等），8 个消费方改为直接从 `stores/auth` 导入；`stores/auth` 成为唯一状态入口，`lib/common.ts` 只保留 localStorage 持久化助手
  - 校验：`npx vue-tsc --noEmit`、`npx vite build`（改动涉及登录/登出、组织切换、分享页打开文件、RAG 引用跳转，建议手工回归这四条路径）
- **重构：`streamReply` 与 `AiJobsView` 逻辑外移为 composable**：
  - `useAIChat.ts`：`streamReply` 从 151 行降到 39 行，拆出 `buildStreamPayload`（引用文件并入 + 历史裁剪）、`buildStreamHandlers`（SSE 事件 → 展示态，47 行）、`applyStreamFailure`（停止/错误两类用户可见收尾）、`finishStream`（可恢复则交给 `pollRun` 补齐，否则落定流式态并清 pending）；`keepReasoningTail` / `appendStep` / `classifyStreamFailure` 提到模块级
  - 新增 `composables/useAIJobForm.ts`：表单状态、`fillForm`、`validateForm`、`buildBody`、`CRON_PRESETS`/`DEFAULT_DEF`
  - 新增 `composables/useJobRuns.ts`：执行记录加载、展开、运行中 `pipelineRunId` 轮询、卸载清理
  - `AiJobsView.vue` 脚本从 466 行降到 259 行；删除已无模板引用的 `ai/tool/interface` 快捷表单残留状态（`targetType`/`tool`/`toolParams`/`method`/`path`/`query`/`body`/`prompt`），`validateForm` 原先按 4 种 targetType 校验、`buildBody` 只提交 pipeline 的分叉随之消失
  - 顺带修正：`validateForm` 增加 Definition JSON 校验（此前 JSON 非法要等保存时由 `buildBody` 抛错，提示为「保存失败」）；切换任务时停掉上一任务遗留的运行轮询并清空实时步骤快照
  - 校验：`npx vue-tsc --noEmit`、`npx vite build`
- **重构：`AiChat.vue` 模板拆分为 3 个组件 + 滚动逻辑提取**：
  - 新增 `components/ai/AiSettingsPopover.vue`（模型设置弹层）、`AiRailPanel.vue`（会话 / 索引 / 消息目录左栏）、`AiComposer.vue`（输入卡片），`AiChat.vue` 从 1166 行降到 590 行；各组件样式随模板一起迁入自身 scoped 块，容器类（`.ai-panel` / `.ai-rail` / `.ai-settings` / `.ai-input`）的布局样式留在父级——子组件根元素共享父作用域，容器查询与移动端抽屉样式不受影响
  - `AiRailPanel` 通过 `inject(aiChatKey)` 读取会话数据与操作（与 `AiMessage` 同一约定），索引面板的数据加载/分组仍由 `AiChat` 持有，经 props/emits 传递；tab 定义与索引分组类型抽到 `components/ai/rail.ts`
  - 新增 `composables/useStickyScroll.ts`：`AiChat.vue` 与 `views/mobile/MAI.vue` 各自一份的 stick-to-bottom 逻辑（40px 阈值 + 120ms 程序滚动忽略窗口）收敛为一处
  - 校验：`npx vue-tsc --noEmit`、`npx vite build`（CSS/布局改动建议再手工过一遍对话面板：设置弹层、左栏三个 tab、输入卡片、@ 引用 chips）
- **重构：分享子路径沙箱复用 `safeJoin`、时间窗解析合并、目录列举收敛**：
  - `handleShareData` 的子路径拼接改为 `safeJoin(shareRoot, rel)`：此前手写 `filepath.Abs + strings.HasPrefix` 判断越界，且 `shareRoot` 被重复解析两次（拼接前 + 计算 `relPath` 时）；现在一次解析、`safeJoin` 统一做 `..` 逃逸校验。同时修正 `?path=` 传完整分享根路径时会把分享根再拼一遍（`/docs` + `/docs/x` → `/docs/docs/x`）的问题
  - 新增 `parseShareWindow`：创建分享的格式校验（原 11 行双段 parse）与访问时的生效/过期判断（原 13 行）共用同一份 RFC3339 解析；历史脏数据解析失败时按该侧不限制降级，与原来「parse 失败跳过该侧检查」等价
  - 新增 `listTreeItems`（`pathfs.go`）：`/api/tree` 与分享目录视图的「隐藏过滤 + 符号链接跟随后归类 + 自然排序」列表逻辑此前两份逐行重复，现收敛为一处
  - 新增 `share_test.go`：分享目录子路径（相对/完整路径两种写法）、子路径文件读取、三种 `..` 越界均 404
  - 校验：`go build -tags sqlite_fts5 ./...`、`go vet`、`go test -tags sqlite_fts5 ./internal/server/ ./internal/db/ -count=1`
- **重构：`handleAIChat` 按职责拆分为 5 段**：
  - 函数迁到 `internal/server/aichat.go`，原 272 行降到 144 行：`prepareAIChat`（端点归一化 / 网关工具开关 / Agent 系统提示 / RAG 前置检索）、`buildAIChatPayload`（按轮次组装 messages：首轮 RAG 全文、后续摘要、工具轮预算提示、轮次用尽后移除 tools）、`newAIUpstreamRequest`（鉴权与链路排障 header）、`openAIChatStream`（首帧 SSE 头 + `run_id` + `rag_hits`）、`runAIChatToolRound`（工具调用轮：SSE 通知 → 执行/审批 → 结果回灌）
  - 行为不变：SSE 帧顺序、错误分支（已开流走 `event: error`、未开流走标准信封）、断连后循环继续跑完并落库
  - 新增 `aichat_test.go` 回归基线：`TestHandleAIChat_SingleRound`（payload 无 tools、usage/[DONE]、run 落库 done）、`TestHandleAIChat_ToolRound`（system 提示注入、assistant tool_calls + tool 结果回灌、两轮上游调用）
  - 校验：`go build -tags sqlite_fts5 ./...`、`go test -tags sqlite_fts5 ./internal/server/ ./internal/db/ -count=1`
- **重构：SSE 写出器统一为 `sseStreamWriter`**：
  - 新增 `internal/server/sse.go`：`sseStreamWriter` 写入即 flush，写失败标记 `alive=false` 后静默吞掉后续写入（底层 error 不向上传播，SSE 推送方无法有意义地处理）；`newSSEStreamWriter(w, state)` 构造，`aiStreamWriter` 接口与 `sseWriteEvent` 一并迁入
  - 删除 `ai.go` 的 `aiRunWriter` 与 `pipeline_http.go` 的 `pipelineStreamWriter`：AI 对话传 `state`（断连置 `aiRunState.disconnected`，Agent 循环继续跑完并落库），pipeline 订阅传 `nil`（只保留断连静默语义）
  - `captureWriter` 保留：它是进程内 `app.ServeHTTP` 用的 `http.ResponseWriter`（`Header`/`WriteHeader`），与 SSE 写出器不是同一类
  - 校验：`go build -tags sqlite_fts5 ./...`、`go vet -tags sqlite_fts5 ./internal/server/`、`go test -tags sqlite_fts5 ./internal/server/ ./internal/db/ -count=1`
- **重构：定时任务创建/更新四份实现收敛为 `saveAIJob`**：
  - 新增 `internal/server/aijob_save.go`：`saveAIJob(..., jobID, preflight)` 统一「校验请求体 → 归属校验（jobID>0）→ target 归一化为 pipeline → 调度预检 → 落库 + 同步 cron trigger」；`ai.go` 的 `handleAIJobCreate/Update` 与 `aitools.go` 的 `execCreateAIJob/execUpdateAIJob` 各保留 5~15 行适配
  - 错误统一为 `aiJobSaveError{status, code, msg}`：HTTP 侧按 400/404/500 写响应，AI 工具侧转 `map{"error": msg}`；内部错误在 `saveAIJob` 内一次性记日志并带上 org/user/job 字段
  - 顺带修正：创建任务时 trigger 写失败的回滚此前只删 job，现同时删 trigger；`aiJobArgsToBody` 不再重复调用 `validateAIJobBody`
  - `preflight` 为可空回调：HTTP 路径传 `validateAIJobTarget`（保持原有 fail-fast 预检），工具路径传 nil——工具执行器被包级 `aiTools` 表静态引用，直接静态引用 `validateAIJobTarget` 会形成 `aiTools → execCreateAIJob → … → aiTools` 的初始化环
  - 新增 `aijob_save_test.go`：创建+更新（trigger 不重复）、4 类非法输入、预检失败不落库
  - 校验：`go build -tags sqlite_fts5 ./...`、`go test -tags sqlite_fts5 ./internal/server/ ./internal/db/ -count=1`
- **重构：后端 `server.go` 按职责拆分 + 重复样板收敛（零行为变更）**：
  - 1609 行的 `internal/server/server.go` 拆为 `routes.go`（`App` 装配中间件后按域注册：公开/用户文件任务/AI/Admin/CORS/页面兜底）、`middleware.go`（压缩、访问日志、安全响应头 + 登录限流与 `clientIP`）、`static.go`（embed UI 资源、静态文件、`/api/file`、目录列表、MIME 表）、`pathfs.go`（用户根目录解析、`safeJoin` 沙箱、`isHidden`）；`server.go` 只保留 Server 装配、登录/设密与任务增量接口
  - 新增 `ctxutil.go`：`pathID` 收敛 15 处 `strconv.ParseInt(ctx.Params().Get("id"))` + 400 响应样板；`queryLimit` 收敛 3 处 `?limit=` 解析；`isUniqueViolation` 收敛 3 处 `strings.Contains(err, "UNIQUE constraint failed")`。`admin.go` 的 id 非法提示由手写 "invalid user id" 统一为字典文案 "Invalid parameter"
  - 校验：`go build -tags sqlite_fts5 ./...`、`go test -tags sqlite_fts5 ./internal/server/ ./internal/db/ -count=1` 全绿
- **重构：前端 SSE 解析与错误提取收敛**：
  - 新增 `lib/sse.ts`（`openSSE` / `readSSE`），合并 `api/ai.ts` 与 `api/pipelines.ts` 两份逐行 SSE 解析：统一 401 跳登录、开流前 `{code,msg}` 信封转 Error、`[DONE]` 终态、心跳注释行跳过、跨 chunk 半截 JSON 丢弃；`chatStream` 与 `streamPipelineRun` 缩为事件处理表
  - `handleUnauthorized` 从 `api/ai.ts` 迁至 `lib/common.ts`，供 `apiCall` 与 SSE 共用（消除 `api/pipelines.ts → api/ai.ts` 的反向依赖）
  - `apiCall` 新增 `json` 选项（自动 POST + JSON 头 + 序列化），19 处 `headers: {...} + body: JSON.stringify(...)` 样板改为一处；新增 `errMsg(e, fallback)` 统一 22 处 `e?.msg || e?.message || '...'`，新增 `prettyJson` 替代 9 处 `JSON.stringify(v, null, 2)`
  - 校验：`npx vue-tsc --noEmit`、`npx vite build`

- **支持多模型网关并在对话中切换**：
  - `ai.chat` 由单网关改为 `gateways` 列表 + `default`；每项含 `id/name/base_url/api_key/model`，可选 `tools`/`thinking` 覆盖全局；网关 `api_key` 留空时回落到 `AI_API_KEY`
  - `GET /api/ai/status` 返回可用 `gateways`（仅 id/name/model，不含 key）；默认模型取 `default` 网关
  - `POST /api/ai/chat` 新增 `gateway`；未知/不可用网关返回 400；定时任务与邮件排版固定用默认网关
  - 前端对话设置面板新增「模型网关」切换，选中项随其他模型设置存 `localStorage`；顶部模型名显示当前网关
  - 校验：`go build -tags sqlite_fts5 ./...`、`go test -tags sqlite_fts5 ./internal/server/ ./internal/config/ -count=1`、`pnpm build`

- **对话支持模型参数设置**：AI 助手面板头部新增齿轮入口（此前只有全局 `thinking` 开关）。
  - 上下文长度 64K/128K/256K：前端 `buildPayloadHistory` 按 token 预算裁剪历史（约 4 字符/token，留 25% 给输出），与原有 28 条上限取小；不依赖上游参数
  - 输出上限 默认/4096/8192：透传 `max_tokens`，缓解长 `target`/长文被截断
  - 推理强度 默认/low/medium/high/max：透传 `reasoning_effort`，上游不支持时忽略
  - 设置存 `localStorage`（`ai.chat.model-settings`），刷新后保留；每次请求随 payload 带上；后端 `aiChatRequest` 增加 `maxTokens`/`reasoningEffort` 并按枚举校验
  - 校验：`go build -tags sqlite_fts5 ./...`、`go test -tags sqlite_fts5 ./internal/server/ -count=1`、`pnpm build`

- **工具描述统一为结构化说明**：`list_dir`/`read_file`/`search_files`/`list_tasks`/`create_task`/`list_events`/`list_jobs`/`create_job`/`update_job`/`delete_job`/`reindex_files` 等描述去掉「建议/优先/不要/无需/据此…」这类操作指令与过时类型枚举，只保留「工具做什么、参数结构、返回什么、是否需审批」；由模型根据 schema 自行推理该用哪个工具、怎么传参。行为不变，仅提示词层
  - 校验：`go build -tags sqlite_fts5 ./...`、`go test -tags sqlite_fts5 ./internal/server/ -count=1`

- **新增模型思考模式开关**：`ai.chat.thinking`（Env `AI_THINKING=true`），默认关闭。开启后对话流式与定时任务非流式请求都会带 `chat_template_kwargs: {"thinking": true}`；上游不支持时忽略。非流式 `aiMessage` 已能接收 `reasoning_content`，定时任务会把它落到 `StepResult.reasoning`
  - 校验：`go build -tags sqlite_fts5 ./...`、`go test -tags sqlite_fts5 ./internal/server/ ./internal/config/ -count=1`；新增 `TestAIThinkingPayload`

- **定时任务只支持 pipeline（收口）**：`buildAIJobDefinition` 删除 `ai`/`tool`/`interface` 执行分支，只接受内联 Definition；旧类型仅在创建/启动迁移时由新增的 `legacyTargetToDefinition` 转换一次，转换后库里不再保留旧类型。
  - 前端 `AiJobsView` 删除「任务类型」选择器与三套快捷表单，统一为 Definition 编辑器 + 流程图/JSON 切换；`fillForm`/`buildBody`/`validateForm` 同步简化，「立即执行」不再按类型判断
  - `normalizeTargetToPipeline` 改用 `legacyTargetToDefinition`；删除 `renderAIJobPrompt`（迁移后由 `execPipelineLLM` 的 `render` 元数据渲染任务数据与 RAG）
  - 测试同步：`TestBuildAIJobDefinitionAITools` 改测 legacy 转换，`TestValidateAIJobTargetPreview` 先归一化再校验
  - 校验：`go build -tags sqlite_fts5 ./...`、`go test -tags sqlite_fts5 ./... -count=1`、`pnpm build`

- **存量定时任务启动时统一转 pipeline**：阶段 2 数据迁移。`Server.New` 在装配调度前调用 `normalizeLegacyTargets`，把 `target_type != 'pipeline'` 的存量任务逐个归一化并写回 `target_type/target_json`；幂等，单个失败只记日志、不影响启动，旧类型读取分支保留作回退。新增 `db.ListAllAIJobs`、`db.UpdateAIJobTarget`
  - 效果：id=9 等 `ai` 任务启动后 `target_type='pipeline'`，`target_json` 为单步 `llm` Definition（带 `render` 元数据），执行行为不变
  - 校验：`go build -tags sqlite_fts5 ./...`、`go test -tags sqlite_fts5 ./... -count=1`

- **新建/更新定时任务统一存 pipeline Definition**：执行核心本来就只认 Definition，`ai`/`tool`/`interface` 只是创建时的快捷表单。新增 `normalizeTargetToPipeline`：创建/更新（HTTP 与 `create_ai_job`/`update_ai_job` 工具）先把非 pipeline target 归一化为内联 Definition 再落库；读取路径继续兼容旧 `target_type`，存量任务不迁移。
  - `ai` 归一化时 llm 步带 `with.render`（任务名 + `context_json`），`execPipelineLLM` 执行时调用 `renderTaskContext` 重新渲染任务数据与 RAG，避免把当天数据写死
  - `renderAIJobPrompt` 拆出 `renderTaskContext`；旧 `ai` 记录仍走原入口（含 `aiJobOutputRule`），pipeline 内的 llm 步由 `injectOutputRule` 注入规则，不重复
  - 前端 `fillForm` 从单步 Definition 反推回 `ai`/`tool`/`interface` 快捷表单，编辑体验不变
  - 新增 `TestNormalizeTargetToPipeline`
  - 校验：`go build -tags sqlite_fts5 ./...`、`go test -tags sqlite_fts5 ./... -count=1`、`pnpm build`

- **任务执行链路补输出详情与思考过程，空响应不再记 ok**：job 详情页只能看到「run（llm）：ok，耗时 188809ms」，`pipeline_runs.steps` 的 `output` 为空、`aiChatAgent` 的 `reasoning_content` 被丢弃；同时空正文被当成正常完成，邮件只剩步骤列表。
  - `pipeline.StepResult` 增加 `reasoning`；`Executor` 签名增加 `stepID`；`RunContext` 增加 `SetReasoning/Reasoning`（mutex 保护，同层并行安全）；`Runner` 构造 `StepResult` 时带出 reasoning
  - `aiChatAgent` 返回 `(content, reasoning, err)`，累加每轮 `msg.ReasoningContent`；最终正文清洗后为空则返回 `empty model response`（带 reasoning 长度），让步骤变 failed 而不是 ok
  - `execPipelineLLM` 把 reasoning 写入 `RunContext`；`pipeline_runs.steps` 与 `job_runs.steps_summary` 自动包含
  - `summarizeAIJobResults` 单步 llm 空输出文案改为「模型未返回正文（可能只返回了思考内容）」
  - 前端运行历史步骤支持展开「输出 / 思考」，`PipelineStepResult` 增加 `reasoning?`
  - 新增 `TestAIJobAgentEmptyResponse`
  - 校验：`go build -tags sqlite_fts5 ./...`、`go test -tags sqlite_fts5 ./internal/pipeline/ ./internal/server/ ./internal/rag/ -count=1`、`pnpm build`

- **任务执行历史支持运行中状态与步骤过程**：`job_runs` 原先只在执行结束写，运行中 job 详情看不到任何记录。`execAIJob` 改为执行前先插一条 `running`（带 `pipeline_run_id`），结束用新增的 `UpdateAIJobRun` 补终态；job 详情页运行历史展示 `stepsSummary`（步骤/状态/耗时/错误），`running` 记录每 3 秒轮询 `pipeline_runs.steps` 显示当前尝试（`attempt N/M`），并加「运行中」标识与独立颜色。新增 `TestAIJobRunInsertUpdate`
  - 校验：`go build -tags sqlite_fts5 ./...`、`go test -tags sqlite_fts5 ./internal/db/ ./internal/server/ -count=1`、`pnpm build`

- **定时任务命名收口与迁移 squash**：`ai_jobs` / `ai_job_runs` → `jobs` / `job_runs`；工具 `list_ai_jobs` / `create_ai_job` / `update_ai_job` / `delete_ai_job` → `list_jobs` / `create_job` / `update_job` / `delete_job`；API `/api/ai/jobs*` → `/api/jobs*`；前端 `aiJobs.ts` 路径同步。Go 类型名 `AIJob*` 暂保留（内部实现，214 处引用，后续可单独收口）
  - 迁移 000001–000028 squash 为按域拆分的 6 组 baseline：`000001_core`（组织/用户/角色/成员/分享/限流/密钥/通知 + roles 种子）、`000002_tasks`、`000003_files_rag`（文件索引 + FTS5；向量表仍由 `EnsureVecIndex` 建）、`000004_ai_sessions`、`000005_pipeline_runs`、`000006_jobs`（`jobs` / `job_runs` / `schedule_triggers`）
  - baseline 保留全部后期增量列：`users.email`、`tasks.files/scheduled_time/due_time`、`file_chunks.start_line`、`schedule_triggers.lease_until/finished_at`、`jobs.retry`、`job_runs.finished_at/pipeline_run_id` 等
  - `migrate.go` 存量库基线 `Force(1)` → `Force(baselineVersion=6)`；现有库已 `ALTER TABLE` 重命名并把 `schema_migrations` 标记为 `version=6`
  - 历史迁移专项测试（000021/000023/000024/000025/000026）随 squash 移除，新增 `migration_baseline_test.go` 校验最终表/列
  - 校验：`go build -tags sqlite_fts5 ./...`、`go test -tags sqlite_fts5 ./...`、`pnpm build`；改前已备份 `data/workbench.db.bak-20261126`

- **重构 Agent 思考协议，压缩 system prompt 常驻规则**：实测一次「主动触发 A股收盘总结任务」产生 6 轮 thinking 共 29070 字（153→1268→4009→6805→14024→2811）、8 次工具调用（其中 5 次近义 `search_files`）、prompt 71360 / completion 13748 tokens。根因不是任务复杂，而是 system prompt 的 7 条常驻规则与工具描述重复，模型每轮重发完整 messages 后反复自检与重述：
  - `internal/server/ai.go` `aiSystemPrompt` 由 7 条改为 5 条，新增「思考与执行协议」：每轮只推进一个步骤、已确认事实与已排除方案不复述、信息足够即结论、思考过程不撰写/润色最终答复
  - 「同一问题换关键词不超过两次」的计数约束改为「无命中即停止」的决策约束（实测计数约束未生效，本次仍检索 5 次）；`allowWrite` 与任务时间参数从 system prompt 移除，由 `create_job` / `create_task` 工具描述承担，避免同一知识两处维护
  - `internal/server/aitools.go` `execSearchFiles` 无命中提示由「无命中，换关键词重试」改为「无命中：停止检索，直接说明未找到」，去掉诱发近义重复检索的强提示
  - 校验：`go build -tags sqlite_fts5 ./...`、`go test -tags sqlite_fts5 ./...`；回归普通问答/文件检索/写操作/定时任务创建四类对话

- **Agent 上下文与轮次预算优化**：实测每轮把完整 messages（含 RAG 片段全文、全部工具结果）重发，模型靠复述理解进度，thinking 逐轮膨胀到 29070 字。本次不改功能，只减少重复上下文与隐式预算：
  - `internal/server/ai.go` 每轮按需组装 payload messages：RAG 片段首轮注入全文，后续轮换成 `ragBriefPrompt` 摘要（编号/行号不变、正文各 200 字），避免整段原文随每轮重发，同时不丢失无状态请求下的片段定位
  - 工具轮注入剩余轮次与已用工具数（「工具轮次预算：剩余 N 轮（已调用 M 次工具）」），把收敛要求从「最后一轮才提示」提前到每轮
  - `role:tool` 回填时前置 `summarizeToolResult` 模板摘要（ok/error/关键集合大小/字节数），模型无需为确认结果内容而整段复述 JSON
  - `frontend/src/composables/useAIChat.ts` `CTX_TEXT_LIMIT` 20000 → 2000，截断提示明确要求用 `read_file` 读取完整内容
  - 校验：`go build -tags sqlite_fts5 ./...`、`go test -tags sqlite_fts5 ./...`、`pnpm build`

- **思考过程落库做有界截断**：单条 AI 回复的 `extras.reasoning` 与 `steps[].text` 各存一份思考全文（实测 29070 字 + 65KB），刷新/回放时既拖慢持久化也没人从头读。`useAIChat.ts` 新增 `keepReasoningTail`：两处都只保留末 4000 字，更早内容折叠为「…（前 N 字已折叠）」，超过 1.5 倍阈值才重组以避免每个流式 delta 做字符串替换；`AiMessage.vue` 的时间线直接展示截断后的文本，无需改渲染层
  - 校验：`pnpm build`（`vue-tsc --noEmit` + `vite build`）通过

- **AI 工具调用日志改为参数摘要**：`ai tool call` 原先直接打印 `call.Function.Arguments` 全量 JSON，`notify_user` 的邮件正文、`run_pipeline` 的整段 Definition、每次联网检索的 query 全部进日志（单条数 KB）；`aijob_agent.go` 另打一行同名工具，形成成对冗余。新增 `summarizeToolArgs`：query/path/subject/prompt 截断到 120 字，jobId/taskId/topK/numResults 原值，`body`/`content` 只打字节数，`steps` 打数量 + 前 5 个 id（如 `steps=2[gen,send]`，一眼能看出哪几步）；`ai tool call` 补 `org` 字段并删除 `scheduled job agent tool` 重复行
  - 校验：`go build -tags sqlite_fts5 ./...`、`go test -tags sqlite_fts5 ./internal/server/ -count=1`

- **新增 `run_job` 工具：AI 可手动触发已有定时任务**：此前 job 只能由 cron 扫描器通过 `triggerJob` 执行，对话里没有按 id 触发的入口。抽出 `RunJobNow(ctx, orgID, userID, jobID)`：`GetAIJob` 校验归属；全局公共任务（`user_id IS NULL`）按调用者身份执行一次，不 `ListUsersWithEmail` 展开；复用 `runAIJobOnce` 写 `ai_job_runs` 并发通知。工具 `run_job(jobId)` 为写类（`NeedApproval`），加入 `scheduledJobBlacklist` 防定时任务递归触发
  - 校验：`go build -tags sqlite_fts5 ./...`、`go test -tags sqlite_fts5 ./internal/server/ -count=1`

- **`run_pipeline` 支持关联定时任务写执行历史**：此前 AI 在对话里触发编排只写 `pipeline_runs`，`ai_job_runs` 无记录，任务详情页看不到这次执行。`run_pipeline` 新增可选 `jobId`：校验归属后执行，完成后补一条 `ai_job_runs`（`status`/`steps_summary`/`pipeline_run_id`/`duration_ms`/`finished_at`，`output` 前缀标注「[AI 对话触发]」），不重复发通知、不读取或覆盖任务 Definition；越权或全局只读任务直接返回错误。新增 `TestAIJobIDFromArgs`
  - 校验：`go build -tags sqlite_fts5 ./...`、`go test -tags sqlite_fts5 ./internal/server/ -count=1`

- **编排重试增加总预算与进度快照**：`Runner.execWithRetry` 每次 attempt 都新建 `StepTimeout=5min`，`retry=2` 时单步最坏 15min，正好吃满 `cronTriggerTimeout=15min`；期间 `pipeline_runs.steps` 一直是空数组（`emit` 只在整层结束调用），排障看起来像「一步都没开始」。改为单步总预算 `StepTimeout*(Retry+1)` 且继承父 ctx；新增 `Runner.OnAttempt`，`runPipeline` 每次尝试前落 `running` + `attempt N/M` 快照，并用 mutex 串行写避免快照乱序。新增 `TestRunnerOnAttemptPerRetry`
  - 校验：`go build -tags sqlite_fts5 ./...`、`go test -tags sqlite_fts5 ./internal/pipeline/ ./internal/server/ -count=1`

- **cron 触发器新增完成时刻与过期租约接管**：`last_run_at` 同时承担「同分钟防重」与「展示」，长任务跨分钟结束仍显示触发时刻（实测 id 14 16:53 触发、17:08 结束，列表仍显示 16:53），`last_status=running` 也无法区分「正在跑」与「进程已死」。新增迁移 000028 给 `schedule_triggers` 加 `finished_at`，`MarkCronTriggerRun` 完成时写入，`last_run_at` 语义保持不变；`ClaimCronTrigger` 增加 `recovered` 返回值，租约过期被接管时 `runCronTriggers` 记 `cron trigger lease expired, takeover` 警告，避免僵尸执行与新执行静默并发。新增 `TestClaimCronTriggerLeaseRecovery`
  - 校验：`go build -tags sqlite_fts5 ./...`、`go test -tags sqlite_fts5 ./internal/db/ ./internal/schedule/ ./internal/server/ -count=1`

- **定时任务审计漏报 llm 步的外部 MCP 工具，工具调用日志降噪**：`mcpStepUses` 只扫 `tool/mcp_*` 步骤，`llm` 步 `with.tools` 里的 MCP 白名单不计入——实测任务实际调了 `mcp_exa-websearch_web_search_exa`，审计却输出 `mcpSteps: null`。改为同时解析 llm 步 `with.tools` 并去重；`ai tool call` 对读类/检索类（`!NeedApproval` 或 `mcp_` 前缀）降为 Debug，写操作与编排保留 Info，避免定时任务每轮检索刷屏
  - 校验：`go build -tags sqlite_fts5 ./...`、`go test -tags sqlite_fts5 ./internal/server/ -count=1`

- **Agent 提示词协议按实测再收紧**：上一版协议里「每轮只推进一个步骤」与真实行为冲突（日志中单轮并行 7~8 个 `tool_calls`），「思考过程只用于决策」对模型 hidden reasoning 不可控，实测仍出现大段推演。对话侧改为「同一轮可并行发起互不依赖的调用，同一目的不重复」；补「只有用户文件内容相关的问题才用 `search_files`」判据；删掉不可执行的思考约束，改为输出约束「只给结论与依据，不复述已排除方案」。定时任务侧补「正文即交付物：不输出工具调用标记、检索过程或『我将要…』说明」
  - 校验：`go build -tags sqlite_fts5 ./...`、`go test -tags sqlite_fts5 ./internal/server/ -count=1`

- **`create_job` 工具描述补齐机制事实**：模型在创建临时任务时反复推演「创建后是否立刻执行 / 要不要 `enabled=false` / 用户说的『批准』指什么」，一次约 2000 字的 thinking 里 80% 用于同一歧义。Desc 补充「创建即启用、cron 到点自动执行、没有单独的『批准执行』步骤、最小粒度分钟、增删改下一分钟生效」；`target` 参数说明补 pipeline 的 `definition` 需含 `{name, steps}`、写类工具仍由顶层 `allowWrite` 静态预授权
  - 校验：`go build -tags sqlite_fts5 ./...`、`go test -tags sqlite_fts5 ./internal/server/ -count=1`

- **RAG 命中按文件限流并聚合日志**：一次对话的前置检索 top5 里 4 条来自同一文档（`02-functional-guide.md`，distance 0.753~0.775），既占满注入上下文，也让模型误判资料不足而反复检索；日志又逐条打印同一文件的相似项。`rrfFuse` 在 topK 截断前按文件限流（`maxHitsPerFile=2`），从完整候选里补足其它文件；`ai.go` 的 `rag: context injected` 改为 `path×N (minD~maxD)` 聚合输出，query 压成单行并截到 80 字
  - 校验：`go build -tags sqlite_fts5 ./...`、`go test -tags sqlite_fts5 ./internal/server/ ./internal/rag/ -count=1`；新增 `TestRRFFusePerFileCap`

- **定时任务 Agent 循环补齐思考协议与轮次预算**：`run_pipeline` 的 `llm` 步与定时任务走 `aiChatAgent`（非流式），此前对话侧 P0/P1 优化未覆盖：system prompt 只有一句角色说明、5 轮循环无预算提示、工具结果原样回填。实测一次 A股收盘补跑日志中出现约 59 次 `exa` 联网检索（含两段重试与对话侧请求叠加）。改为与对话侧同一套协议：每轮只推进一个步骤、已确认事实不复述、信息足够即停；每轮注入「剩余 N 轮（已调用 M 次工具）」；`role:tool` 前置 `summarizeToolResult` 摘要行
  - 校验：`go build -tags sqlite_fts5 ./...`、`go test -tags sqlite_fts5 ./internal/server/ -count=1`

- **分享管理并入文件页侧栏，取消独立 `/shares` 页面**：旧 `/shares` 路由复用文件页主区（`IndexView` = `TabBar` + `EditorArea`）却把侧栏换成 `SharesSidebar`，主区没有驱动源，常驻「Select a file from the Explorer to preview」空白。改为 `/file` 侧栏新增 EXPLORER / MY SHARES 双 Tab（新组件 `FileSidebar.vue`），Tab 状态放 URL query `?tab=shares`，右侧保持文件编辑器可用：
  - 路由：`/file` 的 sidebar 命名视图指向新容器；`/shares` 改为 redirect 到 `/file?tab=shares`，旧链接与收藏不失效；移动端 PC→M 映射保持不变
  - 外壳与入口收敛：`DefaultLayout` 依据 query 切换侧栏标题（EXPLORER / MY SHARES）；删除活动栏「分享」图标（含 `#shareBadge`、`isSharesActive`、`handleShareClick`）与首页「分享管理」卡片，入口统一收敛到侧栏 Tab，`/file` 无论哪个 Tab 都高亮「文件」图标；`hasFeature('share')` 为假时不渲染 Tab 头；同步清掉随之失去使用方的 `.activity-item .badge` 全局样式
  - 联动清理：`useIndexApp.initApp` 与 `IndexView` watch 里为旧 `/shares` 准备的 `loadSharesFn?.()` 分支移除——前者原本 `return` 掉根目录树加载，正是右侧空白的直接原因；分享列表改由 `SharesSidebar` 挂载时自行加载
  - 校验：`pnpm build`（`vue-tsc --noEmit` + `vite build`）通过
  - 调用链重构分两步完成：第一步（删除 `window.loadShares()` 死代码与两套桥接）、第二步（密码弹窗 register 模式与 `api/share.ts` 类型）见下两条

- **分享创建链路去掉全局桥接，统一到 `composables/useShare.ts`**：同一处功能此前有两套互不相通的注册机制——`ShareModal.vue` 把打开函数挂到 `window.openShareModal`（`lib/shareModal.ts` 薄封装供右键菜单 / TabBar 调用），`SharesSidebar.vue` 通过 `indexStore.setLoadSharesFn` 注册刷新回调；而 `ShareModal.submit()` 创建成功后调的是 `window.loadShares()`，window 上从未有人赋值，这条是死代码，创建分享后侧栏列表不刷新（需切走再切回 Tab 才更新）：
  - 新增 `useShare.ts` 作为唯一入口：`shareModalVisible` / `shareResourceType` 驱动弹窗，`openShareModal(type)` 收口登录与资源路径校验（未登录跳登录页时带 `pathname + search`，可回到 `?tab=shares`），`notifySharesChanged()` 递增 `sharesRevision`
  - `ShareModal.vue` 只读状态、打开时 watch 重置表单；资源路径直接取 `activeTabPath`，删掉 `resourcePath` / `resourceType` 本地副本与 `useRouter`；提交成功改调 `notifySharesChanged()` 修掉死代码
  - `SharesSidebar.vue` 改为 `watch(sharesRevision, loadShares)`，删除注册/反注册与无使用方的 `defineExpose`；`indexStore` 里 `loadSharesFn` / `setLoadSharesFn` 一并移除；`lib/shareModal.ts` 删除，右键菜单与 TabBar 改从 `useShare` 导入
  - 校验：`pnpm build`（`vue-tsc --noEmit` + `vite build`）通过

- **密码弹窗并入 `useShare`、`api/share.ts` 补齐类型**：分享访问时 `lib/sharePasswordModal.ts` 靠 `registerSharePasswordModal(show)` 在组件挂载时注册函数，调用方（`FileViewer` / `useIndexApp` / 移动端 `MShareView`）再经薄封装取用；`api/share.ts` 另有三处显式 `any`（创建入参、两处请求 opts）：
  - `useShare.ts` 增加 `sharePasswordVisible` / `sharePasswordError` 与 `showSharePasswordModal()` / `submitSharePassword()`，Promise resolver 由模块单例持有；`SharePasswordModal.vue` 只读状态、打开时 watch 重置输入并聚焦，删除注册与 `defineExpose`；三个调用方改从 `useShare` 导入，`lib/sharePasswordModal.ts` 删除
  - `api/share.ts` 新增 `CreateShareBody` / `ShareItem` / `ShareData` 接口：`createShare` 返回 `{ token }`、`listShares` 返回 `{ shares: ShareItem[] }`、`getShareData` 返回 `ShareData`，两处 `opts: any` 改为 `RequestInit`；`SharesSidebar.vue` 删掉重复的本地 `interface Share`，复用 `ShareItem`
  - `ShareData` 字段全部可选：后端按资源类型返回目录列表或文件元信息，调用方仍以 `any` 接收，取值逻辑不动
  - 校验：`pnpm build`（`vue-tsc --noEmit` + `vite build`）通过

- **`GET /api/tasks` 列表响应继续瘦身（摘要化）**：线上该接口 24.71 kB 未压缩 / 7.30 kB 传输，压缩中间件已生效，但重复键名被 br/gzip 吃掉后剩下的主要是高熵中文 `contentPreview`，删冗余字段对传输帮助有限，故收紧摘要本身：
  - `taskPreviewLen` 80 → 24 rune，单条约省 168 B；只有正文超过 24 rune 才生成预览（`makeContentPreview` 按 rune 截断 + `…`），短正文直接返回空串由 `omitempty` 省略，避免列表把短正文原文整段带回（此前短正文不截断 = 全文下发）。正文全文仍只在 `GET /api/tasks/{id}` 返回，看板卡片备注相应变短或不显示
  - 删除 `db.TaskItem` 的旧版兼容字段 `text`/`done`（无 `omitempty`，每条固定输出 `"text":"","done":false`，全库确认无读写方）；`GetTasksJSONByOwner` 去掉无人读取的外层 `version`/`lastUpdated`，返回体收敛为单一 `orgs` 键，并移除 `tasks.go` 的 `time` import
  - 校验：`go build ./...`、`go test -tags sqlite_fts5 ./...` 全绿；`tasks_detail_test.go` 预览长度断言 81 → 25 rune 并补删字段断言，新增 `internal/db/tasks_preview_test.go` 覆盖空正文/短正文/恰好 24 字/25 字四种边界
  - 文档同步：`02` §7.1/§7.2、`03` §5.6/§10、`docs/README.md` §3.2/§4（随当前 `docs v2.6` 工作树批次）；根 `README.md` 的 `/tasks.json` 旧条目按 §6 偏差清单约定保持登记不动
- **「立即执行」编排改为 SSE 实时进度长连接**：此前 `POST /api/pipeline/run` 后台异步执行、按 DAG 层全量快照落 `pipeline_runs`，但前端拉一次快照后不再更新——流程图节点要等执行全部结束、手动点执行记录叠加才能看到状态，执行中完全无感知。本次打通实时链路：
  - 后端：新增 `GET /api/pipeline/runs/{id}/stream`（auth，`pipeline_http.go`）：SSE 推送进度，推送源为 `pipeline_runs` 表 1s 轮询（比对 `status`/`steps`/`err_msg` 变化推 `progress` 事件，data 为整份运行快照），终态推 `end` 后关闭连接——不做进程内 pub/sub，DB 轮询对定时触发等所有入口的 run 一视同仁，执行端零改动。细节：连接建立先推一份当前快照（叠加历史 run 也即时有状态）；15s 心跳注释行防代理/浏览器按空闲掐断（llm 单步最长 5min 无事件）；连接寿命上限 = 执行总超时 + 1min，兜住进程崩溃导致 run 永远停在 `running` 的连接挂起；SSE 头与 `sseWriteEvent` 复用 `ai.go` 的写法，另加 8 行 `pipelineStreamWriter`（裸 `http.Flusher` 断言，不带 aiRunWriter 的镜像落库逻辑）
  - 前端：`api/pipelines.ts` 新增 `streamPipelineRun(id, { onProgress, signal })`（fetch + ReadableStream 逐行解析，事件模型精简为 progress/end/error，忽略心跳注释行；断流以 resolve 收场由调用方决定降级）；`api/ai.ts` 的 `handleUnauthorized` 改为导出供复用
  - `AiJobsView`：`runNow` 启动后叠加本次 run 并建立 SSE 订阅，`onProgress` 实时更新 `runSteps`（流程图节点随层推进显示 ok/failed/skipped 与耗时），流程图头部新增闪烁圆点「运行中…」指示；终态/断流后自动刷新执行记录，断流兜底拉一次最终详情补齐；切换叠加目标 / 清除运行状态 / 离开页面时 `abort` 旧连接（`onBeforeUnmount`）
  - 校验：`go build ./...`、`go test -tags sqlite_fts5 ./internal/server/ ./internal/pipeline/`、`pnpm exec vue-tsc --noEmit` 全绿
  - 文档同步（`docs v2.5`）：`02` §9.1/§9.2、`03` §5.8/§10、`05` §9、根 `README.md`、`docs/README.md` 基线表

- **「编排模板」整体移除，编排流程收敛为定时任务的一个可执行对象**：此前 `/pipelines` 是独立入口，模板另有一套表（`pipeline_templates` / `pipeline_template_versions`）、CRUD/版本回滚 API、独立页面与侧栏，而 AI 本就能直接生成复杂 Definition，模板复用与版本历史反而是多余的产品概念。本次把编排定义内联进 `ai_jobs.target_json`，并把模板页的流程图能力并进定时任务详情页：
  - 数据库：新增 `000027_drop_pipeline_templates`（`up` 删两张表并清理 `schedule_triggers` 里 `target_type='pipeline_template'` 的孤儿规则；`down` 重建空表以维持回滚链）。历史迁移 `000018/019/020/026` 保留不动，避免新建库迁移链断裂；存量库靠新迁移删表；已有模板数据不可恢复
  - 后端：删除 `internal/db/pipeline_templates.go`（模板 CRUD、版本列表与恢复）与其测试；`pipeline_http.go` 只保留 `POST /api/pipeline/run`（Definition 直调）与 `parsePipelineDefinition`，移除 8 条 `/api/pipeline/templates/*` 路由、`triggerPipelineTemplate` 调度入口；`schedule_triggers.go` 白名单只留 `job`；`aijob_target.go` 移除 `TemplateID` 字段与「按模板 ID 读 Definition」分支，`pipeline` target 现在必须有内联 `definition`；`create_job` 工具描述去掉 `templateId?`
  - 前端：删除 `PipelineView.vue`、`PipelineSidebar.vue`、`PipelineVersionCard.vue`、`PipelineTriggerCard.vue` 与 `/pipelines` 路由 / activity-bar 入口 / 首页卡片 / `config.yaml` 路由映射；`api/pipelines.ts` 精简为 `runPipeline` / `listPipelineRuns` / `getPipelineRun` 与共享步骤类型；`AiJobsSidebar` 回到纯任务列表
  - `AiJobsView` 承接模板页能力：任务详情下方为 `PipelineGraph` 流程图 + 节点 Inspector（uses/needs/when/retry/with/输出），可切换 JSON 编辑；执行记录里带 `pipelineRunId` 的运行可「叠加到流程图」，节点显示 ok/failed/skipped 与耗时；顶部「立即执行」用当前 Definition 直调 `POST /api/pipeline/run` 并自动叠加结果。主区域改为单一纵向滚动列，避免嵌套 `flex:1` 高度塌陷；`pipeline` 类型不再有模板 ID 输入框
  - 校验：`go test -tags sqlite_fts5 ./internal/db/... ./internal/server/...` 全绿，`pnpm build` 通过且 dist 无模板 API 残留
  - 文档同步（`docs v2.4`）：`01` 启动自检与 SPA 路由清单、`02` §2/§9/§10/§12/§13/§14/§15、`03` §3/§5.8/§5.9/§5.10/§6/§7.2/§8/§9/§10/§11、`04` 单测覆盖、`05` 配置/迁移基线/运维排查、`docs/README.md` 基线与偏差清单（新增 D21）、根 `README.md` Features / API Endpoints 全部追平；`06` 由「现行设计」转为**设计决策记录**，顶部加现行状态说明，正文中的模板描述保留为历史决策；迁移基线 26/52 → 27/54、现行表 24 → 22 项
  - 顺带修正结果邮件死链：`renderAIJobNotify` 里 `pipeline` 类型原本拼 `/pipelines?run=<pipelineRunId>`，页面删除后改为 `/jobs?id=<jobId>`
- **全量重建索引的周期进度行补打孤儿清理数量**：`pruneOrphans` 的结果原先只写进 `ReindexStats.Pruned` / 进度快照 `pruned` 与收尾的 `rag: reindex done` 一行，每 20 个文件的 `rag: reindex progress` 只有 `processed/total/indexed/skipped/failed`，长任务中途看不出「跳过 407 条」之外还删了多少孤儿索引（本次 `/docs` 链接删除后的 151 条正是靠重建顺带清掉的）。进度行追加 `pruned` 字段，中途即可确认清理数量，收尾行不变
- **AI 会话消息从全量覆盖改为行级追加**：此前 `ai_sessions.messages` 是整份 UI 快照 JSON，前端每 3s 与流末都用 `PUT /api/ai/sessions/{id}` 全量覆盖——长会话反复传几百 KB、多 tab 写同一会话时后写者抹掉先写的内容，且 256KB 单列上限会截断带工具结果的历史。改为一行一消息 + `clientMsgId` UPSERT：
  - 迁移 `000021_ai_session_messages`：新建 `ai_session_messages(session_id, client_msg_id, org_id, user_id, role, content, extras)` 与 `UNIQUE(session_id, client_msg_id)`；用 `json_each` 把存量快照按下标展开导入（`client_msg_id = idx:<n>`，与缺少 id 时的兜底一致），`role/content` 单独成列、其余展示字段（`reasoning`/`toolCalls`/`steps`/`usage`/`ragHits`/`files`）留在 `extras`；重建 `ai_sessions` 物理删掉 `messages` 列。子表刻意不声明外键：连接串 `_foreign_keys=on`，删主表会级联删掉刚导入的消息，改由 `DeleteAISession` 在事务里显式清理；`down` 用 `json_patch` + 有序 `group_concat` 把行聚合回旧列，保证可回滚
  - 后端：新增 `PUT /api/ai/sessions/{id}/messages`，只提交变动的一批消息（≤50 条 / 512KB、每条必带 `clientMsgId`），事务内按 `ON CONFLICT DO UPDATE` 逐条写入；`truncateAfter` 保留锚点消息、删除其后的旧回复供「重新生成」使用，锚点不存在返回 404 且事务回滚不误删。`GET /api/ai/sessions/{id}` 从子表按写入顺序组装回展示态数组并带回 `clientMsgId`；旧全量接口 `handleAISessionUpdate` / `UpdateAISession` / `updateAISession` 与路由全部移除
  - 前端：`ChatMessage` 增加 `clientMsgId`（发给上游 LLM 时由 `toPayloadMessages` 剥掉）；`ChatSession` 维护 `saved` 快照表与 `truncateAfter`，`persistSession` 用 JSON diff 只提交变化的消息、用提交时快照更新 `saved`，保存期间的增量由排队补一轮继续提交；`regenerate` pop 掉旧回复后设置截断锚点；历史会话载入时沿用后端返回的 id，切回后不重发整份消息
  - 局限：跨 tab 写同一会话不再互相覆盖，但 `truncateAfter` 会删掉其它 tab 在锚点之后写入的消息——这是「重新生成」的预期语义
  - 校验：`go test -tags sqlite_fts5 ./...` 全绿（含消息级写入端到端路由测试、`000021` up→down→up 往返测试），`pnpm exec vue-tsc --noEmit` 通过
- **AI 对话面板「索引」tab 改为按目录分组的紧凑列表**：此前明细平铺，每行是「绿点 + 完整路径 + `N 块`」，窄栏里路径前缀占满宽度、文件名全被省略号吃掉，同类目录反复出现，异常项也不醒目：
  - `AiChat.vue` 新增 `indexGroups` computed，按 `path.lastIndexOf('/')` 拆出目录与文件名，借助后端 `ListFileIndexState` 的 `ORDER BY path` 顺序把相邻同目录项合并；每组累加块数与失败数，接口与 `AIIndexStatus` 类型均不变
  - 模板改为「可折叠分组头 + 组内单行文件」：分组头 `position: sticky` 吸顶，显示目录、文件数、块数合计（有失败时追加红色失败数），点击经 `collapsedDirs` 收起/展开该组；组内只显示文件名，完整路径与错误信息保留在 `title`
  - 汇总区由三个纯文字标签改为 `ai-index-stat` 卡片，数字与单位并排（数字 13px 粗体、tabular 对齐）；失败数非 0 时数字转红
  - 列表减噪：成功项不再逐行显示绿点、块数改为数字深色单位淡色的弱化样式；只有失败项显示红点、红色文件名与「失败」标记，异常更易定位
  - 行距收紧：文件行 22px、分组头 20px、组间距 3px、`.ai-sessions-list.ai-index-list` 的 gap 归零，字号保持 11.5px；hover 为通栏 `--code-bg` 淡底，不带圆角卡片感
  - 校验：`AiChat.vue` lint 无告警；`pnpm exec vue-tsc --noEmit` 未对本文件报错（工作区现存 `useAIChat.ts` 的 3 处 TS 错误属其它未提交改动，与本次无关）
- **文档体系追平 `c0577c4`（`docs v2.2`）**：把上一轮登记在 `docs/README.md` §6 的待同步项按 §3.3「下一轮统一纳入」写进正文，代码基线从 `v1.3.0-25-g517f88c` / 迁移 000017 刷新为 `v1.3.0-26-gc0577c4` / `000020_pipeline_templates_pure`（20 版本 / 40 脚本）：
  - `docs/README.md`：§3.2 基线、迁移数与 16 个工具 / 8 类 SSE 事件复核，`docs v2.2` 更新记录、§5.5 一致性核对表；§6 偏差清单 D02 表数 21→23、D14 迁移基线 000020、D16/D18 关闭、D17 事实补充，新增 D19 登记代码注释与历史条目里的旧 `design.md` / `docs/email-template-preview.html` 路径漂移；归档目录移除另见本段下方的 `Removed` 条目
  - `docs/02-functional-guide.md`：§9 重写为编排模板 CRUD / Definition 直调 / 手动触发 / 通用定时触发 / `/pipelines` 流程图页，补 DAG `needs`（缺省依赖前一步、`needs: []` 并行）、`when`（`on_success`/`on_failure`/`always`）、`retry`（0–5）、同层并发 4 与 `allowWrite`；§8.5 断连恢复改为 300ms `offset`/`delta` 游标与多会话 `resumePendingRuns()`，§8.6 改为 `AiMessage.vue` + PC 左栏三 tab；§2.1/§8.3/§12/§13/§14/§15 的功能地图、参数、能力矩阵、限制汇总、FAQ 与术语表同步
  - `docs/03-design.md`：§5.9 编排流程改为 `runPipeline` 共享核心 + `Layers()` 分层并行 + 模板/调度解耦，§5.8 补 `cron_triggers_runner` 的分钟键防重与状态回写，§7.2 补 14 条编排/通用触发路由，§6 表清单 21→23 项并补 000018–000020 迁移；§3/§4/§5.4/§7.3/§8/§9/§10/§11 同步模块清单、四个 job、增量游标、`error.business`、安全模型、扩展点与设计取舍
  - `docs/01-getting-started.md` / `docs/04-build-and-release.md` / `docs/05-operations.md`：文件头基线刷新；SPA 路由清单与启动验证补 `/pipelines`；单测覆盖清单补 DAG、通用触发与增量游标用例；§7 迁移基线从 000016 直接追到 000020，启用矩阵、备份清单、告警示例与故障排查补定时触发和 `pipeline_templates` / `schedule_triggers` 两张表
- **编排流程图组件归位到 `components/pipeline/`**：`PipelineGraph.vue` 原本放在 `components/ai/`，但它只服务编排模板详情（`PipelineView.vue` 的 DAG 画布），与 AI 对话无关；本轮 `ai/` 收敛成清一色的对话组件后，这个错位更明显：
  - `frontend/src/components/ai/PipelineGraph.vue` → `frontend/src/components/pipeline/PipelineGraph.vue`（新建 `components/pipeline/`），文件内容零改动：组件内部只 import `../../api/pipelines`，新旧目录同为 `components/<子目录>/`，相对层级不变
  - `PipelineView.vue` 的 import 路径同步更新；全仓仅此一处代码引用（`[Unreleased] Added` 的历史条目记录的是组件创建时路径，按事实保留不改）
  - 校验：`pnpm exec vue-tsc --noEmit` 通过，`PipelineView.vue` / `PipelineGraph.vue` lint 无告警
- **移动端历史会话改为左侧抽屉，不再整页替换消息区**：此前 `MAI.vue` 打开会话列表时用 `v-if` 渲染一个占满内容区的 `mai-sessions` 视图，同时用 `v-show="!sessionsOpen"` 把消息列表和输入区一起隐藏——翻会话时整个对话从眼前消失，且没有明确的「关闭」出口（只能再点头部图标或选一条会话）：
  - 改为 `.mai-mask` 遮罩 + `.mai-drawer` 左侧滑入抽屉（宽 `min(280px, 82%)`、`--sidebar-bg` 底色、0.18s 滑入动画），消息区与输入区始终可见；`.m-ai` 加 `position: relative` 提供定位上下文
  - 关闭路径补齐：点遮罩、抽屉标题栏新增 X 按钮、选中会话（`loadSession` 内部会置 `sessionsOpen=false`）、点新对话，均自动收起；刷新按钮保留，与 X 一起收进 `.mai-drawer-actions`
  - 与 PC 面板在 <=900px 视口下把 `.ai-rail` 退化为 absolute 覆盖抽屉的行为对齐：窄屏不做并排左栏（375px 屏宽下剩不下可读的消息区）
  - 校验：`pnpm exec vue-tsc --noEmit` 通过，`MAI.vue` lint 无告警
- **AI 对话输入区补上显式「@ 引用文件」入口**：此前引用文件只能靠键盘输入 `@` 触发 `FilePickerModal`，提示文字写着「@ 引用文件」却没有任何可点击入口，移动端触屏切符号键盘尤其不便：
  - PC `AiChat.vue`：底部工具行新增 `.ai-chip` 按钮（图标 + 文字），点击置 `showFilePicker = true`；提示文字缩为「Enter 发送 · Shift+Enter 换行」，不再与按钮和 placeholder 重复；顺带删掉 `.ai-chip` 里从未使用的 `.ai-chip-name` / `.active` / `:disabled` 规则
  - 移动端 `MAI.vue`：输入卡片顶部新增 `.mai-input-tools` 一行，引用按钮与已选文件 chips 合并显示（原 `mai-ctx-list` 带 `v-if`，只在有引用文件时才出现），触屏无需手动敲 `@`
  - 键盘 `@` 路径保留（`onInputKeydown` 仍打开选择器），两种入口并存；两端入口语义一致，外观各沿用原有卡片形态
  - 校验：`pnpm exec vue-tsc --noEmit` 通过，改动文件 lint 无告警
- **pipeline 与 schedule 解耦（pipeline 成为可被 schedule 执行的一个对象）**：此前 `internal/schedule` 里有 pipeline 专属 Job、`PipelineTemplateRunner` 签名直接带 `db.PipelineTemplateWithOwner`，模板表还混着调度列——依赖方向反了。现在 schedule 只认通用规则行 + handler，pipeline 在装配层注册自己：
  - 依赖方向：`server.go` 用 `schedule.NewTriggersJob(database, {"pipeline_template": srv.triggerPipelineTemplate}, loc)` 取代 `NewPipelineTemplatesJob`；`triggerPipelineTemplate(ctx, db.CronTriggerWithOwner)` 按 `target_id` 读模板 Definition → `runPipeline`，schedule 不需要知道 pipeline 是什么；`internal/schedule/pipelinetemplates.go` 及 `PipelineTemplateRunner` 删除
  - 迁移 000020 用 SQLite「建新表 → 复制 → 删旧表 → 改名」重建 `pipeline_templates`，去掉 `cron_expr/enabled/last_run_at/last_status`；`PipelineTemplate` 只剩 id/name/definition/时间戳，模板 CRUD 签名瘦身，删掉 `PipelineTemplateWithOwner` / `ListEnabledPipelineTemplates` / `MarkPipelineTemplateRun`；`000020.down` 加回 4 列并从 `schedule_triggers` 反向回填（多规则取最近一条），回滚不丢配置
  - 手动触发 `POST /api/pipeline/templates/{id}/run` 不再写模板的调度状态，过程与结果统一由 `pipeline_runs` 记录；模板提交不再校验 cron
  - 前端：`pipelines.ts` 去掉模板调度字段；`PipelineView.vue` 表单只留名称、顶部状态改由运行记录提供、模板启停按钮移除，cron/启用/最近执行全部交给独立组件 `PipelineTriggerCard` 通过通用 API 管理；`PipelineSidebar.vue` 不再显示启用圆点 / cron，改显示创建日期
  - 取代关系：`[Unreleased] Added` 中「编排能力第 2 步」条目关于迁移 000018 的调度列、`pipeline_templates_runner`、模板页 cron 预设 / 启停的描述，均以本条为准；`internal/pipeline` 引擎、`run_pipeline` 工具、`pipeline_runs`、DAG 流程图、`POST /api/pipeline/run`、手动触发端点路径不变
  - 单测覆盖：通用触发 CRUD / 过滤 / 隔离、000019 回填语义、000020 回滚反向回填、Job 按类型分发 / 防重 / 未知类型 / 错误回写、cron 校验与目标归属；`make test` + `pnpm build` 全绿
- **AI 对话消息区去气泡化 + 抽出 PC/移动端共用消息组件**：此前 `AiChat.vue` 与 `MAI.vue` 各维护一份近 70 行的消息模板和一套过程块折叠逻辑，样式又散在 `AiChat.vue` scoped 与全局 `ai-chat.css`，改一处要顾三处：
  - 新增 `components/ai/AiMessage.vue`：单条消息渲染（头像 / 时序分段 / 过程块折叠 / 工具调用 / RAG 引用 / token / 操作按钮），PC 面板与移动端模板各缩成一行 `<AiMessage :message :index />`；两侧重复的 `processManual` / `processOpen` / `processTitle` 等逻辑一并下沉，折叠 key 从「消息 idx:段 idx」简化为组件内段 idx
  - 上下文注入：`useAIChat.ts` 导出 `aiChatKey` / `AIChatContext`，两个父组件各自 `provide` 自己的 composable 实例，`AiMessage` 用 `inject` 复用；子组件若自行调用 `useAIChat` 会生成独立会话状态，导致审批 / 复制 / 重新生成 / 保存作用在错误实例上
  - assistant 回复去掉 `.ai-bubble.assistant` 灰底卡片，改为 `.ai-msg-col` 正文流（user 保留蓝色气泡）；过程块改为左侧细线的轻量折叠行（展开区去掉卡片边框），代码块 / 行内代码背景由 `--bg` 改 `--code-bg`，否则与页面背景融为一体
  - 新增统一「元信息行」`.ai-meta`：复制 / 保存 / 重新生成 + RAG 引用来源 + token 消耗收成一条 10px 轻量行，操作按钮 hover 显示（触屏常显）、token 右对齐；`RagCitations` 不改模板，靠 `.ai-meta .rag-cites { display: contents }` 让 toggle 成为行内项、展开列表 `flex: 1 1 100%` 独占一行
  - 顺带统一两端差异（保存按钮 title、user 引用文件 chip 图标、`data-idx` 供目录跳转），把 `.ai-msg-file-name` 从面板 scoped 迁入全局，删除未被引用的 `.ai-reasoning*` 死样式与旧 `.ai-usage` 定义
  - 校验：`pnpm exec vue-tsc --noEmit` 通过，改动文件 lint 无告警
- **AI 对话面板 UI 骨架分层（PC 浮动面板）**：功能叠加后头部挤了 5 个无文字图标、历史会话与文件索引状态各占一个覆盖消息区的互斥抽屉、消息目录刻度条常驻左缘（消息区被迫留 52px 左内边距）。本轮只重排骨架，消息内部与移动端不动：
  - `AiChat.vue` 新增可收起左栏 `.ai-rail`，用单一 `railOpen` + `railTab`（`sessions` / `index` / `toc`）把会话列表、索引状态、消息目录合成三个 tab；同一 tab 再点或 Esc 收起。头部只留侧栏开关 + 标题 + 模型 + 新建 + 收起，剧场模式入口下放到左栏底部
  - 消息区不再被抽屉覆盖：`.ai-body` 改用 `grid-template-columns: auto 1fr` + 消息/输入两行，左栏固定 216px（固定 px 避免百分比宽度与 `auto` 轨道互相依赖），侧栏收起时 auto 轨道塌缩为 0、消息区自动占满；`.ai-list` 去掉 `padding-left: 52px`
  - 消息目录由「左缘律动刻度条 + Teleport 悬浮摘要卡」改为左栏内的摘要列表：角色徽标 + 两行截断摘要、滚动高亮当前消息、点击跳转；相应删除 `tocHover` / `tocVisible` / `tocTipStyle` / `onTocEnter` / `onTocLeave` / `tocBarStyle` 及刻度条、悬浮卡样式与 Teleport
  - 抽屉状态不再依赖 composable 的 `sessionsOpen` / `toggleSessions`（`loadSession` 等内部仍会写该 ref，但 PC 面板不再读取），`watch(sessionsOpen)` 互斥逻辑删除；切到索引 tab 时按需拉取索引状态
  - 响应式：面板被拖到 <460px（`@container`）或 <=900px 视口时，左栏退化为 absolute 覆盖式抽屉（默认收起），不与消息区争宽度；剧场模式保持并排
  - 校验：`pnpm exec vue-tsc --noEmit` 通过，CSS lint 无告警
- **AI 对话消息区重设计（PC / 移动端共用 `AiMessage.vue`）**：此前 `AiChat.vue` 与 `MAI.vue` 各维护一整段消息模板（过程块、正文 markdown、RAG 引用、token、hover 操作），两端细节已分叉（灯泡图标、文件引用 chip 图标、保存按钮文案）：
  - 新增 `components/ai/AiMessage.vue`：单条消息统一渲染，包含时序分段（过程块折叠 + 正文段）、流式光标、头像、user 气泡与文件 chips、统一元信息行；两个父组件的消息循环各缩为一行 `<AiMessage :message="m" :index="i" />`
  - 状态注入：`useAIChat.ts` 导出 `aiChatKey`（`InjectionKey<ReturnType<typeof useAIChat>>`），父组件 `provide` 自己的实例；消息组件 `inject` 后直接调用 `copyMessage` / `regenerate` / `saveReplyAsFile` / `approveToolCall` / `isStreamingTail` 等，避免子组件再调 `useAIChat` 生成独立会话状态（审批、重新生成会作用到错误实例）。过程块折叠状态随组件实例保存，key 由 `消息idx:段idx` 简化为段 idx，父组件里的重复逻辑删除
  - 视觉：assistant 去掉 `--code-bg` 气泡底色与内边距，正文直接铺在 `.ai-msg-col`；user 保留右对齐蓝色气泡。复制 / 保存 / 重新生成、RAG 引用来源、token 消耗收进 `.ai-meta` 轻量行（hover 显示操作、触屏常显），`RagCitations` 以 `display: contents` 融入该行且展开列表独占一行；过程块改为左侧 2px 竖线的折叠行，展开区去掉边框底色
  - 配套：`.ai-md code/pre` 背景由 `--bg` 改为 `--code-bg`（正文无底色后仍需区分代码块）；`styles/ai-chat.css` 清理未使用的 `.ai-reasoning*` 规则，`.ai-msg-file-name` 的 ellipsis 规则从 `AiChat.vue` scoped 移到公共样式表
  - 校验：`pnpm exec vue-tsc --noEmit` 通过，相关文件 lint 无告警
- **邮件通知器装配简化**：原 `NewEmailNotifier` 在 `notify.email.enabled=false` 时仍构造一个未订阅任何事件的 `EmailNotifier` 并返回，调用方 `server.go` 用 `_` 丢弃实例（全仓仅此一处调用）——该对象无人持有、永不触发；且原顺序是先构造再校验 `host/user`，校验失败时构造白做。改为 `SubscribeEmailNotifier(...)` 只返回 `error`：`enabled=false` 直接返回，随后前置校验 `host/user` 再构造实例并订阅三类事件（事件总线持有方法值，无需返回实例）；`server.go` 直接判 error
- **邮件模板可读性与样式**：`mdToHTML` 输出由 `<br>` 连续拼接改为每项独立 `<div>`——列表项加 `padding:5px 0 5px 14px;text-indent:-14px` 悬挂缩进（长句折行与首行文字对齐）+ 项间留白，解决多个长 bullet 挤成一片文字墙；分节标题（`##` / 中文序号）加左侧 3px 蓝色色条与上间距，正文行距 1.9 → 1.8、段落自带下间距；新增行内代码（反引号）渲染为浅灰底小字，AI 日报里的 `done` / `CERTS_DELETE` 等内部标识不再露出反引号。行内标记统一由 `inlineRe` 正则（链接/粗体/代码）处理，用户内容仍经 `escHTML` 转义；`docs/email-template-preview.html` 同步更新
- **`ai` 配置结构嵌套化（破坏性变更）**：聊天配置收进 `ai.chat` 子段（`ai.base_url/api_key/model/tools` → `ai.chat.*`），与 `ai.embedding` 子段对称——两者常指向不同服务。旧平铺写法不再识别，存量 config.yaml 需手动迁移；环境变量（`AI_BASE_URL`/`AI_API_KEY`/`AI_MODEL`/`AI_TOOLS`）不受影响

### Fixed

- **`query_activity` 没进工具表，保存观察型任务报 `unknown tool "query_activity"`**：实现时只在 `aiactivity.go` 定义了 `activityTool()`，`aiTools` 里那次插入因锚点后多了空行而**静默失败**（`strings.replace` 未命中却未校验），导致工具从未注册；`aiToolByName` 查不到，`checkToolAllowWrite` 直接判未知工具。补注册 + 加回归测试 `TestQueryActivityRegistered`（断言工具在表里、且观察型 Definition 能过保存校验），避免同类静默失败再次发生
  - 教训：脚本化改代码后必须断言替换命中，不能只看构建通过——`query_activity` 的单测都是直接调 `execQueryActivity`，绕过了注册表，所以全绿也没发现

### Fixed

- **`run.json` 的步骤是转义字符串而不是结构化字段**：`jobRunFileRun.Steps` 原为 `string`，回填时直接塞了库里的 `steps_summary`（本身就是 JSON 文本），于是整段明细被二次转义成一个超长字符串，`output` 反而只剩「## 执行步骤」的骨架
  - 改为 `steps []slimStep`：每步只留 `id`/`uses`/`status`/`durationMs`/`attempt(s)`，`output`/`reasoning`/`log` 不重复进 `run.json`（明细在同目录 `steps.json`）
  - 执行结束时由 `writeRunArtifact` 用 `slimSteps(res.Steps)` 填充；`stepsSummary` 字段彻底移除
  - 存量 65 个 `run.json` 用 `scripts/normalize-run-json.py` 规范化：解析旧字符串 → 明细写 `steps.json` → `run.json` 换成骨架数组 → 旧 `output` 若是骨架则提升为该步真实正文（57 个转换、8 个本就无该字段、0 失败）
  - 校验：`TestRenderJobRunJSONStructure`（steps 是数组、无 `stepsSummary`、明细不重复）、`TestParseJobRunJSONToleratesLegacy`（旧文件仍可读）

### Changed

- **邮箱成为用户唯一键且必填**
  - 迁移 `000023_users_email_key`：现有邮箱统一小写去空格；空邮箱回填 `<name>@workbench.local`（本地 `admin` 已回填，可在设置里改）；建唯一索引 `idx_users_email`
  - `db.CheckEmail`：必填 + 格式校验（单个 `@`、域名含点、无空白），`NormalizeEmail` 统一小写；`ErrEmailRequired/ErrEmailInvalid/ErrEmailTaken`
  - `CreateUser` / `UpdateUserEmailByID` 强制校验并查重（`EmailTaken` 支持排除自己）；清空邮箱现在会被拒绝
  - 登录改为**只认邮箱**（`POST /api/login {email, password}`，大小写不敏感，不再需要 `orgId`）；`/api/set-password` 同样以邮箱定位账号，首次初始化新增 `email` 与可选 `name`（缺省取邮箱前缀）
  - `UpsertUser` 保留给种子/测试，内部派生 `<name>@seed.local`；生产初始化走新增的 `UpsertUserWithEmail`
  - 管理端：创建用户必填邮箱；改邮箱不能清空；冲突分别返回 `email already used`
  - 前端：登录表单改「邮箱」+ `type=email`；`authApi.login(email, password)`
  - 校验：`TestHandler_Login` / `TestHandler_LoginWithoutOrg` / `TestHandler_SetPassword_*` / `TestHandler_AdminCreateUser` / `TestHandler_AdminUpdateUser` 同步；删除已不可能出现的「无邮箱跳过邮件」用例

### Added

- **任务邮件抄送：直接在 users 表里选人**
  - `jobs.notify_json` 增加 `cc: [userID…]`（与 `email` 同结构），不新增关系表——抄送对象就是同组织的真实用户
  - 保存时校验：去重、排除本人、最多 10 人、必须同组织（`validateJobCC` + `db.CountOrgUsers`）
  - 投递时 `jobCCUsers` 解析：同组织 + 有邮箱才发；没邮箱的进审计 `cc.skipped`，不阻塞主收件人
  - 邮件：`schedule.UserNotifyEvent.CC` → `EmailNotifier.send(..., cc)`，逐个 `RCPT TO` + `Cc:` 头（仅定时任务结果邮件带，任务到期/提醒邮件仍只发本人）
  - 站内信：抄送对象各收一条 `抄送 · <任务名>` 的副本（`source=job_run`，可追溯）
  - 界面：`/jobs` 表单新增「邮件抄送」选择器（同组织用户，无邮箱的置灰），`PUT` 时随 `notify` 一起提交；用户目录接口 `GET /api/users/directory` 只回 id / 名字 / 是否有邮箱
  - 校验：`TestValidateJobCC`（同组织/本人/跨组织/超量）、`TestJobCCResolution`（有邮箱解析、无邮箱跳过）、`TestBuildMailCC`（Cc 头有无）、`TestCCInboxSubject`

- **任务定义的「能力别名」：`files` / `web_search` / `sandbox`**
  - 起因：MCP 工具名随部署变化（`mcp_exa-websearch_web_search_exa`、`mcp_tavily_*`），沙箱开关与否也影响 `run_code` 是否存在；模板里写死具体名字换机器就失效
  - `Server.expandToolAliases`：`files` → `read_file`/`write_file`/`search_files`/`list_dir`；`sandbox` → `run_code`（沙箱未启用则展开为空）；`web_search` → 所有 `mcp_*` 且名字含 `search` 的工具；其余名字原样保留（未知名仍由校验报 `unknown tool`）
  - 展开点：`validateAIJobDefinition`（工具白名单与 allowWrite）、`runLLMStep`（注入给模型的工具表）、`defHasWrite`（写副作用判定，别名含写工具时任务不自动重试）、`checkToolAllowWrite`（allowWrite 里的别名同样展开）
  - 观察型模板改用别名：`tools: [recall, query_activity, remember, files, web_search, sandbox]`、`allowWrite: [files, web_search, sandbox]`、`maxRounds: 8`；prompt 说明「需要外部信息用 web_search 核实、需要计算用 sandbox、结论要留档用 write_file」
  - 校验：`TestExpandToolAliases`（四类展开、不误带非检索 MCP、沙箱开关影响、去重与未知名保留）、`TestDefinitionWithToolAliases`（别名过校验、`files` 能授权 `write_file`、无 allowWrite 时拒绝）、`TestDefHasWriteWithAliases`（`files` 视为写）

### Changed

- **回退「过程数据文件化」：正文回到数据库，`/.agent` 目录不再使用**
  - 对话：重建 `ai_session_messages`（迁移 `000023`），从 `/.agent/sessions/*.json` 导回 **158 条消息**；`/api/ai/sessions` 回到「库里读正文、库里写正文」，文件写入与删除逻辑全部移除
  - 任务执行：`job_runs.output` 恢复写入与读取（4KB 截断），从 64 个 `run.json` 导回正文；不再写 `run.json` / `steps.json` / `job.json`
  - 编排明细：`pipeline_runs.steps` 恢复完整步骤（从 `steps.json` 导回 1 条，其余 37 条本就是全量），删除 `payload_path` 与读取合并逻辑
  - 记忆：回到 `job_state`（`update_state` 工具 + 执行前注入），观察型模板改回 `query_activity` + `update_state`，去掉 `read_file` / `write_file` 与 `context.memory`
  - 站内信落点回到 `/jobs?id=N`，回复不再带记忆文件；RAG 恢复「隐藏目录一律跳过」，去掉 `.agent` 例外与 `/runs/` 载荷判断
  - 删除的模块：`agentdir.go`、`aisession_files.go`、`aisession_store.go`、`aijob_artifacts.go`、`jobrun_file.go`、`pipeline_payload.go`、`session_sync.go` 及对应测试；`-sync-sessions` / `-sync-job-runs` 开关一并移除
  - 库结构：`jobs` / `job_runs` / `pipeline_runs` / `ai_sessions` 删掉 `file_id`、`artifact_path`、`payload_path`；`schema_migrations` 回到 23
  - 磁盘：`preview/cm/.agent`、`preview/cm/yiiewang/.agent` 已删除（共 4.3 MB / 141 个文件），数据先导回库再删
  - 校验：`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 与 `pnpm build` 全绿；抽查会话 12 个、消息 158 条、任务执行正文 64 条、编排 92 条均在库

- **`.agent` 目录完整重构：按对象组织 + 统一 12 位 file_id**
  - 结构：`jobs/<jobFileID>/{job.json, memory.md, runs/<runFileID>/{run.json, steps.json}}`、`pipelines/<fileID>.json`（仅独立编排）、`sessions/<fileID>.json`；一次执行的“结果 + 每步明细”进同一目录，不再分居 `jobs/` 与 `pipelines/` 两棵树
  - id 统一：`jobs` / `job_runs` / `pipeline_runs` 各加 `file_id`（迁移 `000025`，12 位 base32，`file_id <> ''` 的部分唯一索引）；会话 16 位统一成 12 位；主键不变（整数/UUID 仍是内部键，只用于文件名的是 `file_id`）
  - 域：个人任务 `<org>/<user>/.agent`、公共任务 `<org>/.agent`（取消 `_global`）；任务已删的孤儿执行落 `jobs/_orphan/<runFileID>/`
  - 新增 `job.json`（定义快照，执行后刷新，标注“以库为准”）与 `.agent/README.md`（首次写入时生成的一次性自述）
  - 执行结束写 `run.json`；编排过程写 `runs/<runFileID>/steps.json`（任务内）/ `pipelines/<fileID>.json`（独立编排）；读取仍走库里的 `artifact_path` / `payload_path`
  - 数据搬迁一次性完成：`scripts/migrate-agent-layout.py`、`scripts/migrate-run-artifacts.py`；本地 `moved=55/pruned=4` + `moved=12/skipped=46`，最终 65 个 `run.json`、10 个会话、6 个 `job.json`，`_global` 已删除
  - 顺带修正公共任务数据：`jobs.org_id = 0`（每日工作总结）改为所属机构，否则产物无处归属
  - 校验：`TestAgentLayout`（路径与 12 位命名）、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`、`TestJobRunArtifactWriteAndHydrate` / `TestJobRunArtifactGlobalRoot`（机构域读取）；`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 全绿

- **决策记录：观察型任务不预置**（2026-12-08）：明确由用户在 `/jobs` 点「模板 → 观察型」创建，服务端不在启动时幂等建任务。理由：创建即授权；启动预置会在未同意前消耗 token，且删除后会被重建。已写入 `docs/09` §7 判据第 4 条。本轮无代码改动

### Fixed

- **`run.json` 的步骤是转义字符串而不是结构化字段**：`jobRunFileRun.Steps` 原为 `string`，回填时直接塞了库里的 `steps_summary`（本身就是 JSON 文本），于是整段明细被二次转义成一个超长字符串，`output` 反而只剩「## 执行步骤」的骨架
  - 改为 `steps []slimStep`：每步只留 `id`/`uses`/`status`/`durationMs`/`attempt(s)`，`output`/`reasoning`/`log` 不重复进 `run.json`（明细在同目录 `steps.json`）
  - 执行结束时由 `writeRunArtifact` 用 `slimSteps(res.Steps)` 填充；`stepsSummary` 字段彻底移除
  - 存量 65 个 `run.json` 用 `scripts/normalize-run-json.py` 规范化：解析旧字符串 → 明细写 `steps.json` → `run.json` 换成骨架数组 → 旧 `output` 若是骨架则提升为该步真实正文（57 个转换、8 个本就无该字段、0 失败）
  - 校验：`TestRenderJobRunJSONStructure`（steps 是数组、无 `stepsSummary`、明细不重复）、`TestParseJobRunJSONToleratesLegacy`（旧文件仍可读）

### Changed

- **邮箱成为用户唯一键且必填**
  - 迁移 `000023_users_email_key`：现有邮箱统一小写去空格；空邮箱回填 `<name>@workbench.local`（本地 `admin` 已回填，可在设置里改）；建唯一索引 `idx_users_email`
  - `db.CheckEmail`：必填 + 格式校验（单个 `@`、域名含点、无空白），`NormalizeEmail` 统一小写；`ErrEmailRequired/ErrEmailInvalid/ErrEmailTaken`
  - `CreateUser` / `UpdateUserEmailByID` 强制校验并查重（`EmailTaken` 支持排除自己）；清空邮箱现在会被拒绝
  - 登录改为**只认邮箱**（`POST /api/login {email, password}`，大小写不敏感，不再需要 `orgId`）；`/api/set-password` 同样以邮箱定位账号，首次初始化新增 `email` 与可选 `name`（缺省取邮箱前缀）
  - `UpsertUser` 保留给种子/测试，内部派生 `<name>@seed.local`；生产初始化走新增的 `UpsertUserWithEmail`
  - 管理端：创建用户必填邮箱；改邮箱不能清空；冲突分别返回 `email already used`
  - 前端：登录表单改「邮箱」+ `type=email`；`authApi.login(email, password)`
  - 校验：`TestHandler_Login` / `TestHandler_LoginWithoutOrg` / `TestHandler_SetPassword_*` / `TestHandler_AdminCreateUser` / `TestHandler_AdminUpdateUser` 同步；删除已不可能出现的「无邮箱跳过邮件」用例

### Added

- **任务邮件抄送：直接在 users 表里选人**
  - `jobs.notify_json` 增加 `cc: [userID…]`（与 `email` 同结构），不新增关系表——抄送对象就是同组织的真实用户
  - 保存时校验：去重、排除本人、最多 10 人、必须同组织（`validateJobCC` + `db.CountOrgUsers`）
  - 投递时 `jobCCUsers` 解析：同组织 + 有邮箱才发；没邮箱的进审计 `cc.skipped`，不阻塞主收件人
  - 邮件：`schedule.UserNotifyEvent.CC` → `EmailNotifier.send(..., cc)`，逐个 `RCPT TO` + `Cc:` 头（仅定时任务结果邮件带，任务到期/提醒邮件仍只发本人）
  - 站内信：抄送对象各收一条 `抄送 · <任务名>` 的副本（`source=job_run`，可追溯）
  - 界面：`/jobs` 表单新增「邮件抄送」选择器（同组织用户，无邮箱的置灰），`PUT` 时随 `notify` 一起提交；用户目录接口 `GET /api/users/directory` 只回 id / 名字 / 是否有邮箱
  - 校验：`TestValidateJobCC`（同组织/本人/跨组织/超量）、`TestJobCCResolution`（有邮箱解析、无邮箱跳过）、`TestBuildMailCC`（Cc 头有无）、`TestCCInboxSubject`

- **任务定义的「能力别名」：`files` / `web_search` / `sandbox`**
  - 起因：MCP 工具名随部署变化（`mcp_exa-websearch_web_search_exa`、`mcp_tavily_*`），沙箱开关与否也影响 `run_code` 是否存在；模板里写死具体名字换机器就失效
  - `Server.expandToolAliases`：`files` → `read_file`/`write_file`/`search_files`/`list_dir`；`sandbox` → `run_code`（沙箱未启用则展开为空）；`web_search` → 所有 `mcp_*` 且名字含 `search` 的工具；其余名字原样保留（未知名仍由校验报 `unknown tool`）
  - 展开点：`validateAIJobDefinition`（工具白名单与 allowWrite）、`runLLMStep`（注入给模型的工具表）、`defHasWrite`（写副作用判定，别名含写工具时任务不自动重试）、`checkToolAllowWrite`（allowWrite 里的别名同样展开）
  - 观察型模板改用别名：`tools: [recall, query_activity, remember, files, web_search, sandbox]`、`allowWrite: [files, web_search, sandbox]`、`maxRounds: 8`；prompt 说明「需要外部信息用 web_search 核实、需要计算用 sandbox、结论要留档用 write_file」
  - 校验：`TestExpandToolAliases`（四类展开、不误带非检索 MCP、沙箱开关影响、去重与未知名保留）、`TestDefinitionWithToolAliases`（别名过校验、`files` 能授权 `write_file`、无 allowWrite 时拒绝）、`TestDefHasWriteWithAliases`（`files` 视为写）

### Changed

- **回退「过程数据文件化」：正文回到数据库，`/.agent` 目录不再使用**
  - 对话：重建 `ai_session_messages`（迁移 `000023`），从 `/.agent/sessions/*.json` 导回 **158 条消息**；`/api/ai/sessions` 回到「库里读正文、库里写正文」，文件写入与删除逻辑全部移除
  - 任务执行：`job_runs.output` 恢复写入与读取（4KB 截断），从 64 个 `run.json` 导回正文；不再写 `run.json` / `steps.json` / `job.json`
  - 编排明细：`pipeline_runs.steps` 恢复完整步骤（从 `steps.json` 导回 1 条，其余 37 条本就是全量），删除 `payload_path` 与读取合并逻辑
  - 记忆：回到 `job_state`（`update_state` 工具 + 执行前注入），观察型模板改回 `query_activity` + `update_state`，去掉 `read_file` / `write_file` 与 `context.memory`
  - 站内信落点回到 `/jobs?id=N`，回复不再带记忆文件；RAG 恢复「隐藏目录一律跳过」，去掉 `.agent` 例外与 `/runs/` 载荷判断
  - 删除的模块：`agentdir.go`、`aisession_files.go`、`aisession_store.go`、`aijob_artifacts.go`、`jobrun_file.go`、`pipeline_payload.go`、`session_sync.go` 及对应测试；`-sync-sessions` / `-sync-job-runs` 开关一并移除
  - 库结构：`jobs` / `job_runs` / `pipeline_runs` / `ai_sessions` 删掉 `file_id`、`artifact_path`、`payload_path`；`schema_migrations` 回到 23
  - 磁盘：`preview/cm/.agent`、`preview/cm/yiiewang/.agent` 已删除（共 4.3 MB / 141 个文件），数据先导回库再删
  - 校验：`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 与 `pnpm build` 全绿；抽查会话 12 个、消息 158 条、任务执行正文 64 条、编排 92 条均在库

- **`.agent` 目录完整重构：按对象组织 + 统一 12 位 file_id**
  - 结构：`jobs/<jobFileID>/{job.json, memory.md, runs/<runFileID>/{run.json, steps.json}}`、`pipelines/<fileID>.json`（仅独立编排）、`sessions/<fileID>.json`；一次执行的“结果 + 每步明细”进同一目录，不再分居 `jobs/` 与 `pipelines/` 两棵树
  - id 统一：`jobs` / `job_runs` / `pipeline_runs` 各加 `file_id`（迁移 `000025`，12 位 base32，`file_id <> ''` 的部分唯一索引）；会话 16 位统一成 12 位；主键不变（整数/UUID 仍是内部键，只用于文件名的是 `file_id`）
  - 域：个人任务 `<org>/<user>/.agent`、公共任务 `<org>/.agent`（取消 `_global`）；任务已删的孤儿执行落 `jobs/_orphan/<runFileID>/`
  - 新增 `job.json`（定义快照，执行后刷新，标注“以库为准”）与 `.agent/README.md`（首次写入时生成的一次性自述）
  - 执行结束写 `run.json`；编排过程写 `runs/<runFileID>/steps.json`（任务内）/ `pipelines/<fileID>.json`（独立编排）；读取仍走库里的 `artifact_path` / `payload_path`
  - 数据搬迁一次性完成：`scripts/migrate-agent-layout.py`、`scripts/migrate-run-artifacts.py`；本地 `moved=55/pruned=4` + `moved=12/skipped=46`，最终 65 个 `run.json`、10 个会话、6 个 `job.json`，`_global` 已删除
  - 顺带修正公共任务数据：`jobs.org_id = 0`（每日工作总结）改为所属机构，否则产物无处归属
  - 校验：`TestAgentLayout`（路径与 12 位命名）、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`、`TestJobRunArtifactWriteAndHydrate` / `TestJobRunArtifactGlobalRoot`（机构域读取）；`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 全绿

- **会话正文不再入库：文件成为唯一事实来源（不做兼容）**
  - 迁移 `000022_drop_session_messages` 删除 `ai_session_messages`；`ai_sessions` 只留 `title`/`file_id`/时间/`summary`/`summary_upto`
  - 消息读写迁到 `server/aisession_store.go`：`PUT /messages` 在文件上做增量（按 `clientMsgId` 覆盖/追加、`truncateAfter` 截断、锚点不存在回 404），写完再刷 `updated_at`；`GET` 详情从文件读正文
  - 列表与压缩摘要仍走库（小字段）；活动查询 `chats` 改为「按 `updated_at` 收窄会话 → 读文件里的 user 消息」
  - `DeleteAISession` 只删元数据，文件由 `removeSessionFile` 删；`CreateAISession` 返回 `(id, fileId)`
  - 修一个越权写风险：`userRootByOwner` 在属主被删除（`GetUserNames` 返回空名）时不再退化成 `preview/<org>/`，回填时按「跳过」计数
  - 存量已于本地库执行：`sessions: total=11 written=9 skipped=2 failed=0`（2 个属主已删除）；顺带清掉误写到 `preview/cm/.agent` 的 2 个文件与 1 个孤儿文件
  - 校验：`TestAISessionCRUD`/`TestAISessionSummaryAndTouch`（元数据与 touch 语义）、`TestApplyMessageUpsert`（追加/覆盖/截断/锚点未命中/不改入参）、`TestHandler_AISessionMessages`（接口层往返与 404）、`TestSessionFileLifecycle`、`TestBackfillSessionFiles`

- **存量会话回填 + 维护开关 `-sync-sessions`**
  - `./workbench -sync-sessions`：只做回填，不启动 HTTP/调度，打印 `total/written/skipped/failed`；实现为 `server.BackfillSessionFiles`（复用 `syncSessionFile`，幂等，重复执行只覆盖不新增）
  - 新增 `db.ListAISessionRefs`（跨用户取会话定位信息）与 `syncSessionFile`（返回相对路径，接口与回填共用）
  - 已在本地库执行：11 个会话 → `/.agent/sessions/<fileId>.json`（43KB–435KB），`fileId` 由迁移 `000021` 回填
  - 校验：`TestBackfillSessionFiles`（全量写入、文件数与后缀、二次执行幂等）

- **会话文件改用短 ID 命名（不再用标题）**
  - 迁移 `000021_session_file_id`：`ai_sessions.file_id`（存量用 `randomblob(8)` 回填并建唯一索引）；新会话由 `newSessionFileID()` 生成 12 位小写 base32（字符集去掉 `l/o/0/1`，60 bit 熵）
  - 文件路径 `/.agent/sessions/<fileId>.json`；标题继续留在 JSON 的 `name` 里，随时可改而不影响文件名；`fileId` 同时下发到接口与文件内容
  - 早期按标题命名的 `<id>-<slug>.md` / `.json` 在下次写入时清理
  - 校验：`TestNewSessionFileID`（定长、字符集、千次不重复）、`TestSessionDataPath`（用 fileId、缺失退化为数字 id）、`TestSessionFileLifecycle` 同步更新

- **过程数据根目录改名并隐藏：`/.agent/`（原 `/workbench/`）**
  - 名字与仓库/产品重名容易混淆，改为点号开头；命中 `server.hidden: [".*"]` 默认不出现在文件树
  - `/api/tree` 新增 `showHidden=1`；侧栏头部加「眼睛」按钮切换，偏好存 `localStorage['wb-show-hidden']`，切换后整树重载（`treeStore.reset()` 后重读根）
  - 开关状态可见化：按钮加激活态（`.icon-btn.active`，紫色描边）、`aria-pressed`、title 标注当前状态；切换后 toast 反馈，且当 `/.agent` 尚未生成时提示「还没有内容，跑一次任务或发一条消息后出现」——避免"点了没反应"的误判
  - 目录结构：`jobs/<id>-<slug>/{memory.md,runs/<runId>/output.md}`、`pipelines/<runId>/steps.json`、`sessions/<id>-<slug>.md`、`skills/`（预留）
  - **对话写入文件（不再是"预留导出"）**：会话消息保存成功后覆盖写 `/.agent/sessions/<id>-<slug>.json`，压缩后同步更新，删除会话时一并删文件；库仍是唯一事实来源，文件是镜像
  - **格式为 JSON 而非 Markdown**：`{schema:"workbench.conversation", schemaVersion:1, exportedAt, data:{conversation:{id,name,createdAt,lastMessageAt,summary,summaryUpto,messageCount,messages[]}}}`；`messages[]` 保留 `role` / `content` / `clientMsgId` / `createdAt` / `extras`（工具调用、引用文件等），比 Markdown 保真且可被程序再消费（导出、迁移、切片）。消息读取补 `createdAt`；旧版 `.md` 镜像在下次写入时自动清理
  - 索引与感知口径：`memory.md` 与 `sessions/*.json` 进 RAG；`pipelines/**` 与 `**/runs/**` 跳过；`query_activity(files)` 额外跳过会话镜像（每条消息都在变，不算「动静」）
  - 修一个隐藏目录带来的回归：RAG 遍历原本跳过所有点号目录，会让 `/.agent` 里的记忆与对话永不进索引；抽出 `shouldSkipEntry` 对 `.agent` 开例外（其它点号目录仍跳过），并补 `TestShouldSkipEntry` / `TestProcessPayloadPath`
  - 校验：`TestRenderSessionMarkdown`（标题/摘要/角色映射/空消息跳过）、`TestSessionDataPath`、`TestSessionMarkdownLifecycle`（落盘内容与删除）；`TestWorkbenchLayout` 等路径断言同步到 `/.agent`

- **用户工作区目录规范：过程数据统一收敛到 `/workbench/`**
  - 布局：`/workbench/jobs/<id>-<slug>/memory.md`、`.../runs/<runId>/output.md`、`/workbench/pipelines/<runId>/steps.json`，`sessions/` 与 `skills/` 预留
  - 记忆路径改由系统生成（`context_json.memory` 可覆盖），执行前注入 prompt；模板不再写死 `/memory/...`（该目录是用户自己的笔记，已有真实内容，不混入系统数据）
  - RAG 跳过载荷子树（`pipelines/**`、`**/runs/**`），`memory.md` 照常索引；`query_activity(files)` 同样跳过，避免执行明细淹没真实改动
  - 新增 `workbench_dir.go`（路径构造 + `isProcessDataPath` / `isProcessPayloadPath`）；旧路径函数删除
  - 校验：`TestWorkbenchLayout`、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`，并更新受影响的产物路径测试

- **编排运行明细外置（P1 收尾）**：`pipeline_runs.steps` 只留摘要，`output` / `reasoning` / `log` 写文件
  - 迁移 `000020_pipeline_payload_path` 加 `payload_path`；落库闭包改为「摘要 JSON + `/runs/_pipeline/<runId>/steps.json`（8MB 上限）」
  - 读侧 `hydratePipelineRun`：详情与 SSE 首帧按 `payload_path` 合并明细回来；文件缺失/损坏时退回摘要，不报错——前端结构不变，无需改动
  - 收益：列表与轮询不再搬运大字段；单步日志可在文件浏览器里直接看、RAG 可索引
  - 校验：`TestSlimSteps`（摘要不含 output/reasoning/log、保留 id/status/耗时）、`TestPipelinePayloadRoundtrip`（落盘→合并→删文件后退回摘要）

- **写入能力抽出共用层 `fsWriteUnder`，AI 工具与任务执行共用同一套路径规则**
  - `pathfs.go` 把 `resolveUserPathSafe` / `ensureUserDir` 拆出以 root 为参数的 `resolvePathUnder` / `ensureDirUnder`（iris 版变成薄壳），新增 `fsx.go` 的 `fsWriteUnder(root, path, content, maxBytes)`：路径归一 → 逐级建目录（每层校验真实路径在根内）→ 写文件，返回 `{Path, Bytes, Overwritten}`
  - `write_file` 改为调用它，行为不变（256KB 上限、错误文案、`overwritten` 标记、RAG 索引钩子都保持；`gofmt`+全量测试通过即验证）
  - 任务执行产物落盘：`/runs/<jobID>-<slug>/<runId>/output.md`，上限 512KB；空跑（`SKIP`）与空输出不写；写失败只记日志，不影响任务成败；落盘路径进 `job.run.finish` 审计的 `artifact` 字段
  - `artifactSlug` 只保留字母数字/中文/`-_`，截断 24 字符，空名退化为 `job-<id>`
  - 校验：`TestFsWriteUnder`（多级建目录、归一、覆盖标记、上限、非法名、穿越拒绝）、`TestRunArtifactPath`、`TestWriteRunArtifact`（落盘内容、空跑/空输出不写）

- **「回复」把记忆文件挂进对话（第 3 步，闭环）**
  - `POST /api/inbox/{id}/reply` 新增返回 `memoryPath`：从消息 `link`（`/file#/<编码路径>`）反解，只认这一种形态，其它返回空
  - 前端回复时把该路径塞进 `workbench:ai-prefill` 的 `files`；`AiChat` 收到后并入 `pendingCtxFiles`（去重），用户直接提问即可让模型读到任务写的那份记忆
  - 对话侧写回沿用现有 `write_file`（需审批）；任务下一轮 `read_file` 读到的就是改过的内容——**改记忆 = 给 agent 下指令**
  - 校验：`TestMemoryPathFromLink`（编码/未编码/空/坏转义/非文件落点）、既有 `TestInboxReply` 与 `TestJobInboxLink` 保持通过

- **站内信落点指向记忆文件（第 2 步）**
  - 任务 `context_json.memory` 存记忆文件路径；有值时站内信 `link` 直接打开该文件（`/file#/<url 编码路径>`），正文末尾补一行「记忆：/memory/xxx.md（本轮结论已写入，点标题可直接打开）」
  - 无记忆文件的任务仍回 `/jobs?id=N`；空跑（`SKIP`）不投递也不改落点
  - hash 构造与前端 `getHashPath()` 对齐：`#/` 自带一个前导斜杠，所以编码前先去掉路径首 `/`，`decodeURIComponent` 后正好是绝对路径（否则会变成 `//memory/...`）
  - 观察型模板预填 `memoryPath=/memory/daily-observe.md`，随表单回落 `context.memory`
  - 校验：`TestJobMemoryPath`（解析容错）、`TestJobInboxLink`（无记忆回任务详情、有记忆可逆编解码、前导斜杠不重复）

- **任务记忆改为文件承载（`/memory/*.md`），DB 只留控制字段**
  - 观察型模板改造：cron `0 */2 * * *`、`tools: [read_file, query_activity, write_file]`、`allowWrite: [write_file]`、记忆文件 `/memory/daily-observe.md`；prompt 规定「先读记忆 → 查动静 → 无新结论输出 SKIP 且不写文件 → 有结论则追加记忆并输出 ≤4 行」
  - 理由：文件已有沙箱/浏览器/RAG/对话引用，「人改文件 = 给 agent 下指令」；`job_state` 只保留 `status`/`iteration`/`meta`（游标、配额），因为调度正确性不能交给模型写文件
  - 引导卡与模板说明同步（每 2 小时、记忆文件路径、除记忆外不写）
  - 校验：`TestObserveTemplateDefinition`（三工具在表内、Definition 可过保存校验、未知工具在保存期被拒）；`go test -tags sqlite_fts5 ./...` 与 `pnpm build` 通过

- **`/jobs` 观察任务引导（能力铺路，不替用户决定）**
  - 列表顶部出现一条引导卡，条件：当前没有任何任务的 Definition 把 `query_activity` 当工具、且未被手动忽略、且没在搜索
  - 卡片说明「让我每天读一遍最近的动静，只在有结论时发站内信；预算 3 条/天、夜间不打扰」，两个动作：`暂时不用`（写 `localStorage['wb-observer-hint']=1`，之后不再出现）/ `创建观察任务`
  - 「创建观察任务」跳 `?id=new&tpl=observe`，新建表单直接套用「观察型」模板（不新增页面、不预置任务）；保存后 URL 的 `tpl` 参数被清掉
  - 模板 prompt 改为管家口吻（同事发消息式：一句结论、不寒暄、不列长清单），仍保留 `SKIP` 契约
  - 校验：`pnpm build` 通过；检测条件走 `definition.steps[].with.tools` 结构判定，不依赖任务名

- **任务完成时间 + 日历按完成日收窄**（已完成的任务不再铺到原定截止日）
  - 新增列 `tasks.completed_at`（迁移 `000019_task_completed_at`）：`status` 迁到 `done` 时写一次，已完成任务再保存其它字段**不刷新**，迁出 `done` 清空；存量的已完成任务按 `updated_at` 近似回填
  - `TaskItem.CompletedAt` 随列表/详情下发（`completedAt`）；`AddTask` 直接建成 done 也会带时间
  - 前端 `taskSpanEnd(t)`：已完成且有完成时间 → 结束日取 `min(due, 完成日)`；无 `due` → 收到完成日；完成日晚于截止 → 仍按 `due`；缺完成时间/未完成 → 原逻辑不变
  - 日历的 5 处跨度计算（周甘特取数、轨道打包排序、甘特条宽度、覆盖日期、时间轴裁剪）统一改走该函数
  - 校验：`TestTaskCompletedAt`（写入 / 重复保存不刷新 / 迁出清空 / 直接建成 done）；`taskSpanEnd` 用 5 组样例验证（含「完成早于截止」「无 due」「完成晚于截止」「缺完成时间」）
  - 说明：`updated_at` 在改标题、调优先级、拖排序时都会变，所以不能顶替完成时间

- **原型合并页 `frontend/prototype/index.html`**：把 10 份独立原型（桌面深/浅、移动三套、Todo 月视图/看板/日历、编辑弹窗两份）合成一页，顶部导航跳转
  - 各原型样式按作用域重命名（`.p1` … `.p10`），`:root` 令牌、`body` 复位、`*` 重置都收敛在各自作用域内，互不覆盖
  - 合并前做了三处等价改写：`position: fixed` → `absolute`（浮层/弹窗不再盖住整页）、`min-height:100vh` → `0`、`id` 加 `pN-` 前缀并同步 `url(#…)` / `href="#…"` / `for="…"`（跨节不会再撞 `uid`、`ringGrad` 这类同名 id）
  - 原文件全部保留，可单独打开对照；合并页只做展示，不替代源文件
  - 校验：headless Chrome 逐节渲染（深色桌面、浅色桌面、移动端、编辑弹窗），确认样式不串味、弹层不溢出；`grep` 确认合并页无重复 id

- **桌面端视觉体系落地（第一批：主题层 + 外壳 + 登录 / 首页 / 账号弹窗）**：按 `prototype/desktop-ui.html`（深色）与 `prototype/desktop-ui-light.html`（白天色）两版原型适配真实界面，颜色 / 布局 / 交互与原型对齐，且**跟随系统外观**（`prefers-color-scheme`）
  - 新增 `frontend/src/styles/desktop.css`：`--dw-*` 令牌两套（浅色为默认，`prefers-color-scheme: dark` 覆盖），并把旧组件令牌（`--bg/--text/--border/--accent/--code-bg/...`）在同一作用域重映射，未改写的桌面组件也自动跟随明暗；中性叠色统一 `rgba(var(--dw-w), a)`（浅色 `20,28,54` / 深色 `255,255,255`），避免两份硬编码
  - 与移动端隔离：移动端令牌仍由 `styles/mobile.css` 的 `.m-app / .aurora-theme` 作用域提供，本文件一行未改 `mobile.css` 与 `views/mobile/**`；`color-scheme` 只挂 `.d-shell` / 弹窗卡片，不污染 `:root`
  - 外壳（`layouts/DefaultLayout.vue`）：新增窗口栏（窗控圆点 + `workbench.app / <route>` 路径 + 连接状态）、`#app` 内改 `.d-shell > .d-body` 两段结构；Activity Bar 换成原型 Rail（76px 宽、36px 渐变 Logo、54×52 圆角入口、常显文字标签、激活态左侧渐变光条）；侧栏/折叠手柄按新玻璃层级重排
  - 登录页（`views/LoginView.vue`）：改为原型的分屏极光 + 玻璃表单（左侧品牌叙事与能力点、右侧 372px 卡片、密码可见性切换、错误条），≤900px 自动收成单列卡片，不新增移动端专属页面
  - 首页（`views/HomeView.vue`）：按原型 Hero + 入口宫格 + 最近文件 / 进行中任务双面板重排；接真实接口（`getTree('/')`、`getTasks()`），搜索框进文件页、Hero 输入框唤起 AI 面板、文件行直接带 hash 打开、任务面板跳看板
  - 账号弹窗（03 屏）：会话卡头部文案、46px 渐变头像、组织单选行（打勾态）、`User ID / Org ID / Role` 键值列表与「退出登录 / 关闭」底栏；桌面弹窗外壳统一为 20px 圆角玻璃卡（移动端 `aurora-theme` 弹窗不受影响），按钮尺寸统一为原型 34px / 圆角 10
  - 校验：`npx vue-tsc --noEmit`、`npx vite build` 通过；无头 Chromium 以 1440×900 分别用 `colorScheme: light|dark` 截图核对登录、首页、账号弹窗与未改版文件页外壳，控制台无报错

- **桌面端视觉体系落地（第二批：04 文件浏览器 / 05 Markdown 预览）**：按同一套原型把文件页与文档预览的密度、层级对齐，仍未触碰移动端样式与页面
  - 文件树（`components/sidebar/TreeNode.vue`）：行高 30px、圆角 9px、激活行渐变底 + 右侧发光点；箭头（折叠态旋转 90°）、文件夹描边图标、扩展名徽标（GO/MD/YML/IMG/PDF/… 各自配色）、符号链接 `↗` 角标，缩进 `8 + depth*14`；删掉旧的整块 SVG 图标表
  - 侧栏（`ExplorerSidebar.vue` + `DefaultLayout.vue`）：上传 / 刷新收进侧栏头部的图标按钮（`Teleport defer` 注入 `#sidebar-head-actions`，避免侧栏比头部后挂载导致目标不存在），根节点徽标显示根目录条目数，底部 `side-foot` 提示右键可分享 / 重命名 / 删除（仅文件树侧栏出现，不参与滚动）
  - 标签栏（`TabBar.vue`）：44px 高、文件类型小徽标、`只读` 状态胶囊与右侧操作区
  - 编辑器（`EditorArea.vue`）：面包屑（`workbench / 目录 / 文件` + 语言胶囊）与底部状态栏（根路径、语言、编码、只读预览、大小）；代码预览改用 52px 行号槽与 11.5/22px 等宽正文，hljs 按原型 `.c-*` 重配色
  - Markdown 预览（`MarkdownPreview.vue` / `MarkdownToc.vue` / `FileViewer.vue`）：桌面改为 `.md-split` 两栏——正文 730px 居中 + 232px 常驻目录栏（`On this page`，滚动高亮当前章节，跳过文档主标题，点击平滑定位）；正文顶部补类型 / 大小 / 字数药丸；正文排版按原型 `.doc`（25px 标题、15.5px 带分隔线小标题、11.8/1.95 正文、代码与引用块配色）。`MarkdownToc` 增加 `variant` 参数，窄屏（≤900px，移动端 `MFileView` 复用同一预览）仍走原来的悬浮目录，不出现侧边栏
  - 校验：`npx vue-tsc --noEmit`、`npx vite build` 通过；无头 Chromium 1440×900 以 `colorScheme: light|dark` 截图核对文件页、Markdown 双栏与目录高亮，控制台无报错

- **桌面端视觉体系落地（第三批：06 我的分享 + 创建分享 / 07 只读访问页）**：分享管理列表、创建弹窗与分享落地页按原型重排；创建流程走真实接口验证过一遍
  - 分享列表（`components/sidebar/SharesSidebar.vue`）：改为原型 `.share-sitem` 卡片——等宽字体路径、备注、`密码 / 无密码`、有效期（`N 天后过期` / `今天过期` / `永久有效`）、`12 / 50 次` 访问量药丸；用尽或已过期时整体降到 60% 并改挂 `次数已用尽` 红药丸、不再显示有效期；操作为「复制链接 / 撤销」，撤销仍二次确认
  - 创建分享弹窗（`components/modal/ShareModal.vue`）：桌面按原型 06 dialog 重排——标题 + 「创建后自动复制…」副标题、`Resource path` 只读框 + Type 提示、Max access 与访问密码两列、备注、生效 / 过期时间两列、`需要密码访问` 开关（与原密码输入联动，关闭即清空密码）；时间输入改普通文本框（`2026-12-04 23:59` 与 ISO 均可解析，留空表示立即 / 永久）。**≤900px 保留原 Element Plus 表单**，移动端不受改版影响
  - 侧栏底注（`layouts/DefaultLayout.vue`）：按 Tab 切换文案——explorer 为右键菜单提示、My Shares 为密码限流 / 撤销说明、分享页为「只读访问 · 不含上传 / 右键 / AI」
  - 只读访问页（`views/IndexView.vue`、`stores/indexStore.ts`、`composables/useIndexApp.ts`、`api/share.ts`）：新增分享元信息 `shareMeta`（取自 `/api/share/{token}` 已有但前端未声明的 `accessCount/maxAccessCount/expiresAt/hasPassword/remark`），在标签栏上方渲染原型 `share-hero`（对象图标、名称、`N 个文件 · 只读`、`密码已验证` / `无需登录` 药丸）与 `share-banner`（锁定图标、有效期文案、访问次数）；窗口栏路径改为 `workbench.app / s / <token 缩略>`、连接状态显示「只读访问」、侧栏标题旁挂「只读」徽标
  - 顺带修复：分享页打开文件时 `EditorArea` 会请求 `/api/tasks/by-file`（需鉴权），401 触发全局跳登录，导致分享链接直接落到登录页。分享模式跳过该请求并隐藏「关联任务」条；状态栏左侧文案在分享模式下为「只读访问」
  - 校验：`npx vue-tsc --noEmit`、`npx vite build` 通过；无头 Chromium 1440×900 以 `colorScheme: light|dark` 截图核对分享列表、创建弹窗、只读访问页（含打开 Markdown 的双栏）与状态栏；创建分享端到端跑通（填密码 / 备注 / 过期时间 → 创建 → toast + 自动复制 → 列表出现卡片 → 撤销），临时分享与测试数据已清理，控制台无报错

- **桌面端视觉体系落地（第四批：08 Todo 四象限 / 09 看板 / 10 日历甘特）**：Todo 三视图按原型重排，视图切换、新建入口与拖拽都走原有数据链路
  - 顶栏（`views/TodoView.vue`）：旧的 `📋 待办事项看板` 标题栏 + 状态药丸行 + 独立 Tab 行，合并为原型 `topbar`——标题随视图变化（`Todo 四象限 / 看板 / 日历`）、右侧范围文案、导入 / 清空 / 导出三个图标按钮、`四象限 / 看板 / 日历` 分段控件、`＋ 新建任务`；视图选择从 board 模块的局部 `ref` 提到 `stores/todoStore.ts` 的 `todoView`，顶栏与侧栏共用
  - 进度摘要（`summary`）：环形完成率（渐变描边、`stroke-dashoffset` 按完成率计算）+ 进行中 / 待办 / 已完成 / 逾期四项计数 + 右侧完成度条；日历视图不显示
  - 四象限（`-08`）：2×2 等高格子（q1 粉 / q2 紫 / q3 琥珀 / q4 灰渐变边框），格头圆点 + 名称 + 计数 + `＋`（按象限预设优先级直接新建）；任务卡改为紧凑行——勾选框（点击即完成 / 取消完成）、标题、优先级药丸、到期文案（今天 / 逾期 N 天 / M/D）、责任人首字母头像，整行点击进编辑弹窗
  - 看板（`-09`）：三列等高泳道，列头圆点 + 状态名 + 计数 + 新建；卡片按原型 `.tcard`（进行中紫调、逾期粉调、已完成划线 + 绿色勾选药丸、进度条、责任人页脚），保留 HTML5 拖拽改状态；列底为虚线「＋ 添加任务」
  - 日历（`-10`）：左侧标题改为「周标题 + 本周 N 项任务 · M 项逾期 · 拖拽任务条可调整日期」，翻周 / 本周按钮靠右；甘特改为铺满内容高度的 7 列网格，今天列高亮，任务条按状态着色并保留进度环与逾期标记
  - 侧栏（`components/sidebar/TodoSidebar.vue`）：从「按状态分组的任务列表」改为原型导航——`视图`（三视图 + 计数，当前项高亮）、`成员`（头像 + 任务数 / 只读标记，点击切换查看他人日程）、`提醒`（今天到期 / 逾期）、`状态`（待办 / 进行中 / 已完成），底部 `＋ 新建任务` 渐变 CTA（经 `createSignal` 通知主区打开创建弹窗，不依赖事件总线）
  - 新建任务：编辑器域新增通用 `createTask(status, priority)`，`addTask` 复用它；顶栏、象限加号、看板列头、侧栏 CTA 四处入口统一走空表单创建
  - 校验：`npx vue-tsc --noEmit`、`npx vite build` 通过；无头 Chromium 1440×900 以 `colorScheme: light|dark` 截图核对三视图与侧栏；点击顶栏 / 象限 ＋ 均能打开空表单创建弹窗，控制台无报错
  - 说明：原型的顶栏搜索图标与侧栏筛选图标未做——应用暂无任务搜索 / 筛选后端，避免放无行为的按钮

- **桌面端视觉体系落地（第五批：11 任务编辑弹窗）**：弹窗按原型 `.task-dialog` 改为 940×638、296px 表单列 + Markdown 列的两栏布局
  - 头部（`views/TodoView.vue`）：标题 + 副标题（草稿自动保存 / 关联文件数）、右侧状态药丸与独立关闭按钮；表单列按原型排为「任务标题 / 状态 + 优先级 / 进度 / 计划开始 + 截止 / 责任人 / 关联文件 + 双向关联提示」
  - 日期控件：原单一 `datetimerange` 拆为并排两个 `datetime` 输入框（显示 `MM-DD HH:mm`、存储 `YYYY-MM-DD HH:mm`），`onDatePart` 仍走编辑域的 `onEditingDateRangeChange` 解析时刻字段；日期必填，清空一侧时用另一侧补齐保证校验可通过
  - 进度五档按钮、关联文件 chips、输入 / select / Element Plus 日期框按原型紧凑令牌重绘，深色下延期提示条改为琥珀描边（原先是白底）
  - 创建表单修复：标题输入框不再 `disabled`（第四批的 ＋ 入口因此无法填写标题），状态在创建时也可直接选择
  - Markdown 列（`components/todo/MarkdownEditor.vue`）：新增可选 `initialMode` prop（默认仍为原分屏，桌面弹窗传入 `edit` 与原型一致）；原型式工具条（24px 按钮）、无边框编辑区和底栏（字符数 / ⌘S 保存 / 自动保存草稿）
  - 校验：`npx vue-tsc --noEmit`、`npx vite build` 通过；无头 Chromium 1440×900 以 `colorScheme: light|dark` 截图核对弹窗实测 940×638，编辑已有任务回显标题 / 状态 / 进度 / 日期，日期输入改值后另一侧保持不变，控制台无报错

- **桌面端视觉体系落地（第六批：12 AI 对话剧场模式）**：剧场态按原型 `.ap` 重排为 1040×724、212px 会话栏 + 消息列；普通浮动面板与移动端对话页不变
  - `components/ai/AiChat.vue`：进入剧场自动展开会话栏并加载会话 / 索引状态；头部补渐变球、模型副标题（`gpt-4o · Agent 工具已开启 · 后台运行可恢复`）、流式状态药丸与 `×` 关闭按钮（退出剧场/浮动态仍用原按钮）
  - `components/ai/AiRailPanel.vue`：新增 `theater` prop，剧场会话栏底部常驻原型式索引摘要卡（已索引文件 / 失败跳过 / 文本块，取真实 `indexData.summary`）
  - `styles/desktop.css`：剧场面板尺寸 / 圆角 / 阴影、头部与胶囊式三 tab、紧凑会话行与索引卡、消息列 11.5px 正文与渐变用户气泡、输入区留白；全部只在 `.ai-panel.theater` 下生效
  - 顺带修复：`layouts/DefaultLayout.vue` 的 AI 入口此前完全不渲染——`AiChat` 在布局挂载前就 Teleport 到同组件内的 `#fab-dock`，目标节点当时尚未插入文档（控制台报 `Failed to locate Teleport target`）。改为 `onMounted` 后再挂载 `AiChat`，fab 与剧场入口恢复可用
  - 校验：`npx vue-tsc --noEmit`、`npx vite build` 通过；无头 Chromium 1440×900 以 `colorScheme: light|dark` 实测面板 1040×724、会话栏与索引卡正常，进入 / 退出剧场无报错

- **桌面端视觉体系落地（第七批：13–15 定时任务列表 / 详情 / DAG）**：定时任务三屏按原型重排，空态改为任务列表表格、详情页 topbar 化、流程图 / Inspector / 执行记录 / 控制台按原型紧凑卡片重绘
  - 列表（`views/AiJobsView.vue`）：空态引导改为原型 `jobs-panel`——顶栏（标题 / 副标题 / 新建按钮）+ 卡片（表头行 + 任务行：图标 / 名称 + prompt 摘要 / cron / 最近执行时间 / 状态药丸 / 开关），底部统计行；点击行进详情页
  - 详情页：head 改为原型 `topbar` 风格（标题 + 最近执行 / 下次执行 + 操作按钮：立即执行 / 停用 / 删除 / 保存）；表单 / 流程图 / Inspector / 控制台 / 执行记录卡片按原型圆角 14px + `--dw-card` 底色重绘，输入框紧凑 30px、label 改 9.5px 大写
  - 侧栏（`components/sidebar/AiJobsSidebar.vue`）：标题栏改为原型 `side-head` 风格——去底色 + 计数徽标（`data-count` 属性 + CSS `::after`），任务行改为紧凑行（9px cron / 状态点带辉光）
  - `styles/desktop.css`：新增 `.aj-*` 列表样式（行 grid 5 列、开关 `.aj-switch`、状态药丸）+ 详情页 `.aijobs-head` / `.aijobs-card` / `.pipe-board` / `.pipe-inspector` / `.pipe-console` / `.aijob-run` 的 `--dw-*` 令牌覆盖
  - 校验：`npx vue-tsc --noEmit`、`npx vite build` 通过；无头 Chromium 1440×900 以 `colorScheme: light|dark` 截图核对列表（5 行任务）与详情页（表单 6 行 + 流程图 + Inspector + 2 条执行记录），控制台无报错

- **桌面端视觉体系落地（第八批：16–17 用户管理）**：管理页按原型 `admin-board` 重排——新增 topbar、看板卡片化、侧栏带头像
  - `views/AdminView.vue`：新增原型 `topbar`（标题 / 组织·成员数 / New User 按钮），空态与看板向下移入滚动区；弹窗保留原逻辑
  - `components/sidebar/AdminSidebar.vue`：用户列表行补首字母头像（按角色分色：admin 紫渐变 / org_admin 琥珀 / user 粉），行布局改为 avatar + info 两列
  - `styles/desktop.css`：新增 `.adm-topbar` + 看板卡片圆角 14px / `--dw-card` 底色、统计卡 / 详情卡 / 功能开关面板 / 开关 / 弹窗 / 侧栏的 `--dw-*` 令牌覆盖；角色标签改为原型药丸风格（admin 粉 / org_admin 琥珀 / user 灰）
  - 校验：`npx vue-tsc --noEmit`、`npx vite build` 通过；无头 Chromium 1440×900 以 `colorScheme: light|dark` 截图核对——topbar、2 个用户列表项（带头像）、选中后看板（4 统计卡 + 4 功能开关），控制台无报错

- **桌面端视觉体系落地（修复：10 Todo 日历甘特重写）**：此前日历仅做了颜色覆盖，DOM 结构仍是旧 `.week-view` flat grid + `.gantt-grid-area` + absolute `.gantt-bar` + SVG 进度环，与原型 `.gantt` 卡片容器 / `.g-head` + `.g-day` / `.g-body` + `.g-row` + `.g-cell` + `.g-bar` 完全不同
  - `views/TodoView.vue`：日历模板重写为原型结构——`.gantt` 圆角卡片容器 + `.g-head`（7 个 `.g-day` 日期头，今天高亮、周末弱化）+ `.g-body`（`.g-row` 每行一个轨道，内含 7 个 `.g-cell` 背景格 + absolute 定位的 `.g-bar` 任务条）；任务条用 `.pct` 显示百分比/逾期/待开始文字，去掉旧的 SVG progress-ring 和 `.bar-status`
  - `styles/desktop.css`：删除旧 `.week-view` / `.gantt-header-cell` / `.gantt-grid-area` / `.gantt-bar .progress-ring` 样式；新增 `.gantt`（flex 卡片 + 圆角 16px）、`.g-head` / `.g-day`（圆角日期格、今天紫色高亮）、`.g-body` / `.g-row`（flex:1 等高行）/ `.g-cell`（背景网格、今天微紫）、`.g-bar`（absolute 定位 + 渐变背景 + 状态色：todo 灰 / done 绿划线 / overdue 粉 / 默认紫青渐变）+ `.pct` 百分比文字；`.calendar-scroll-wrapper` 改 `overflow: hidden` + flex 布局让 gantt 撑满高度；`.tab-content:has(.gantt)` 关闭滚动
  - 校验：`npx vue-tsc --noEmit`、`npx vite build` 通过；无头 Chromium 1440×900 以 `colorScheme: light|dark` 实测——`.gantt` 1051×707 撑满、7 日期头、6 行 42 背景格、10 任务条（含百分比文字），控制台无报错

- **编排 DAG 运行态可视化：执行过程中在流程图上显示运行动效**：此前运行中只有顶部「正在执行…」一行字，节点上 `running` 没有任何样式，且「还没跑」与「已跳过」都渲染成 `skipped`（同为淡出），看不出跑到了哪一步
  - 状态语义：Runner 初始状态由 `skipped` 改为 `pending`，`when` 不满足时显式写 `skipped`，失败即停后剩余的 `pending` 在收尾统一回落为 `skipped`（最终结果不会残留 pending）；`server/pipeline.go` 的进度快照同步改 `pending`，前端 `PipelineStepResult.status` 扩展为 `pending | running | ok | failed | skipped`
  - 动效：运行中节点外扩呼吸环（`pg-ping`）+ 左侧色条脉冲 + 徽标改旋转缺口圈，重试时 chip 显示「第 N/M 次」；指向运行中节点的连线变 accent 色流动虚线（含独立的 accent 箭头 marker）；未执行节点虚线弱化、已跳过整体淡出、失败节点红框且色条转红。`prefers-reduced-motion` 下保留颜色、关闭动画
  - 叠加入口：`overlayRun` 在运行仍为 `running` 时建立 SSE 订阅实时跟随（此前只拉一次静态快照）；已存任务点「立即执行」后，若已排到 running 的编排运行则自动叠加并跟随
  - 校验：`go test -tags sqlite_fts5 ./internal/pipeline/ ./internal/server/`、`npx vue-tsc --noEmit`、`npx vite build`；新增 `TestRunnerPendingStatus`
  - 文档同步：`02` §9.2 / §9.3、`03` §5.9
- **长会话压缩：预算装不下的旧轮次改为摘要，不再静默丢弃**：此前 `buildPayloadHistory` 装不下就直接丢弃最旧轮次，丢掉的往往是最早定下的需求与约束（「只改 master」「不要动 site/」），且用户无感知
  - 存储：迁移 `000007_session_summary` 给 `ai_sessions` 加 `summary` / `summary_upto`（后者记录被摘要纳入的最后一条消息 clientMsgId，前端据此跳过已摘要的消息）；`SaveAISessionSummary` 落库；`UpsertAISessionMessages` 在 `truncateAfter` 截断时清空摘要（被摘要的消息已不可核对，宁可下次重新压缩）
  - 接口：`POST /api/ai/sessions/{id}/compact`（`{gateway?, keepRounds?}`）读取会话消息，保留最近 `keepRounds`（默认 4、上限 10）轮，把更早且未被摘要覆盖的部分交给**当前所选模型**生成摘要；`aiChatCompletionWith` 新增按网关调用入口，`aiChatCompletion` 保留为默认网关的薄封装。单次输入上限 24k 字、单条截断 2k 字，水位只推进到实际并入的最后一条，剩余下次继续
  - 前端：`buildPayloadHistory` 改为返回「被裁掉且未被摘要覆盖」的条数，`buildStreamPayload` 据此触发一次压缩后重算；payload 按「摘要 system 消息 + 水位之后原文 + 当前问题」组装；水位在本 tab 找不到时不再触发压缩（避免每轮调用模型），`regenerate` 同步清空本地摘要；新增 `AiSummary.vue`，PC 与移动端会话顶部展示可展开的「上下文摘要 · 已替代 N 条旧消息」
  - 校验：`go test -tags sqlite_fts5 ./internal/server/ ./internal/db/`、`npx vue-tsc --noEmit`、`npx vite build`；新增 `TestHandleAISessionCompact`（水位推进 + 重复调用不再打模型 + 保留区间不进摘要）、`TestAISessionSummary`（往返 + 截断清空）
  - 文档同步：`02` §8.6、`03` §6.1 / §6.2 / §7.2、`docs/README.md`（迁移基线改为 squash 后 7 版本 / 14 脚本、表 23 项）
- **AI 对话新增会话轨迹（每轮上游调用的耗时与消耗）**：此前只有整轮 `usage` 聚合，看不到单次调用的耗时、首字延迟与工具失败，提示词改动是否生效无从验证。现在每轮记录一条 `aiTraceStep`：
  - 采集：`forwardAIStream` 记录 TTFT（开始读流 → 首个增量分片，思考增量也算，避免带 reasoning 的模型被记成正文首字），`handleAIChat` 记录 duration（发出请求 → 流结束，含建连与排队）与当轮 usage；`runAIChatToolRound` 改为返回失败数（结果带 `error` 字段计一次），工具名由 `aiTraceToolNames` 提取
  - 下发与落库：最终轮 `sseWriteEvent(w, "trace", trace)`（AI 对话流第 9 类自定义事件）；同一份数据在 defer 里 `run.addEvent("trace", trace)`，失败的运行也保留已跑过的轮次
  - 前端：`api/ai.ts` 新增 `TraceStep` 与 `toTraceSteps`（SSE 与后台 run 回放共用一份 snake_case → camelCase 映射），`applyRunSnapshot` 补 `trace` 事件，`AiMessage.vue` 在回答下方加「调用轨迹 · N 轮」折叠表（轮 / 首字 / 耗时 / 输入 / 输出 / 工具），样式见 `ai-chat.css`
  - 校验：`go build -tags sqlite_fts5 ./...`、`go test -tags sqlite_fts5 ./internal/server/ -count=1`；新增 `TestForwardAIStreamTTFTWithReasoning`，`TestHandleAIChat_ToolRound` 补 trace 断言
  - 文档同步：`02` §8.2 / §8.6、`03` §5.3 / §7.3、`docs/README.md`（SSE 自定义事件 8 → 9 类）
- **AI 对话上下文用量分项（估算）**：`prompt_tokens` 只有总量，看不出系统提示词、检索片段、工具定义、历史各占多少，调整提示词或检索条数时无从评估。`buildAIChatPayload` 在组装本轮请求时同步累计 `aiContextBreakdown`（`system` 含工具轮预算提示，`rag` 首轮全文/后续轮摘要，`tools` 为实际下发的工具定义 JSON，`history` 含工具调用参数与结果），随每轮 trace 的 `context` 字段下发；`aiEstimateTokens` 按 ASCII 4 字符 / 非 ASCII 1 字符估算，与网关 `prompt_tokens` 同量级但不逐 token 相等
  - 前端：轨迹表新增「上下文」列（悬停看四项构成），表下列末轮构成
  - 校验：`go test -tags sqlite_fts5 ./internal/server/ -run 'TestHandleAIChat|TestAIEstimateTokens'`、`npx vue-tsc --noEmit`
  - 文档同步：`02` §8.6、`03` §5.3 / §7.3
- **写工具审批新增「本会话内允许该工具」（对话级权限档）**：此前每个写类工具调用都要单独点一次「批准」，同一轮 Agent 循环里连续写文件 / 改任务时反复打断
  - 协调器：`aiApproval` 记录会话键、工具名与 `rememberable`，`resolve` 改收 `aiApprovalDecision`（declined / approve / allowSession）；选 `allowSession` 时顺带写入 `aiApprovalHub.allow`（键为 `aiApprovalScope(userID, req.sessionId)`）。`allowed()` 命中则跳过 `approval_request`，直接以 `approval_resolved{remembered:true}` 定格卡片后执行。放行表仅在内存，12 小时未使用失效，条目达 256 时顺带清理过期会话
  - 不可放行：`aiTool` 新增 `AlwaysConfirm`，`delete_job` 与全部 MCP 工具置 true——勾选「本会话内允许」也只作本次批准，前端在 `rememberable=false` 时不显示该按钮
  - 接口与事件：`POST /api/ai/approval` 增 `allowSession` 并回 `{status, remembered}`；`approval_request` 增 `rememberable`，`approval_resolved` 增可选 `remembered`
  - 前端：`ToolCallList.vue` 待确认区新增「本会话内允许」按钮（`flex-wrap` 兼容窄屏），徽标在 `remembered` 时显示「会话内已授权」；`useAIChat` 的 `approveToolCall(id, approved, allowSession)` 同步本地卡片状态
  - 校验：`go test -tags sqlite_fts5 ./internal/server/ ./internal/db/ ./internal/pipeline/ -count=1`、`npx vue-tsc --noEmit`、`npx vite build`；新增 `TestAIWriteToolApprovalSessionAllow`（同会话第二次不再弹审批、文件仍落盘）、`TestAIApprovalHubSessionAllow`（按用户/会话/工具隔离、过期失效、不可记住降级）、`TestAIToolAlwaysConfirm`
  - 文档同步：`02` §8.3、`03` §5.3 / §7.3
- **新增 AI 助手能力对标文档 `docs/07-ai-capability-benchmark.md`**：以 CodeBuddy 5.0.0 发布说明为参照，只取与「单人、单入口、自建网关」同构的部分，核对工作台现状后列出六项演进候选
  - 现状核对：前端 `buildPayloadHistory` 按 `HISTORY_BUDGET` 与 `contextTokens * 0.75` 从最新轮往前装，装不下即**静默丢弃最旧轮次**（丢的多是最早的需求与约束）；`handleAIChat` 只有整轮 `usage` 聚合，无单次调用耗时/工具失败/首字延迟；`aiApprovalHub` 逐次审批且无会话级放行（P2 已补，见上方会话级放行条目）；`sqlite_fts5` 已编译但只有 RAG 在用
  - 候选与优先级：P0 会话轨迹 + 上下文用量分项（无迁移，直接支撑提示词效果验证）→ P1 长会话压缩（摘要 + 保留最近轮，替换静默截断）→ P2 对话级权限档 / Fork 会话 / 历史提问全文检索
  - 明确不采纳：安全扫描、Team 模式 / ACP / CLI、Steer / `/btw` / Split、会话导出导入、模型收藏等（理由逐条写在文档 §5）
  - 文档同步：新增 `docs/07-ai-capability-benchmark.md`、`docs/README.md` 升 `docs v2.8` 并补 §2 导航 / §3.2 基线 / §4 更新记录；本文档只作规划，**未改动任何代码**
- **定时任务结果邮件改为信件式模板 + AI 排版**：此前所有 `user.notify` 邮件都走同一张卡片式模板（类型行 / 大标题 / Markdown 转 HTML / 蓝色按钮），AI 提示词任务虽已能输出 HTML 片段，也只被 `mdToHTML` 当 Markdown 转义。本次按 `docs/email-template-preview.html` 原型改成「固定信件外框 + AI 整理正文版式」：
  - 模板与消毒：新增 `internal/notify/email_letter.go`，`renderLetterEmailHTML` 渲染品牌标识 / `{{.UserName}}` 问候 / 正文 / 落款 / 页脚；`sanitizeAIHTML` 基于 `golang.org/x/net/html` 做标签白名单（脚本/图片/表单整棵丢弃、未知标签 unwrap、文本重新转义、`style`/`class`/`on*` 全丢），链接沿用 `safeHref` 只放行 `site_url` 同域、外链降级为纯文字，样式由 `letterTagStyle` 统一注入；`htmlToPlainText` 从同一份 HTML 提取 multipart 的 text 部分
  - 投递链路：`notify.EmailNotifier` 注入 `BodyFormatter`（60s 超时），`notifyUserBody` 仅在 `UserNotifyEvent.JobName` 非空时把任意格式正文（HTML 片段 / 工具输出 / JSON / Markdown / 纯文本）交给排版器，再消毒嵌入信件式模板；`notify_user` 短通知、任务到期/时刻提醒，以及 AI 未配置 / 超时 / 返回空时降级回卡片式 + `mdToHTML`，邮件照发。`notify` 包不反向依赖 `Server`，排版器实现在 `server/email_format.go`（复用 `aiChatCompletion`），由 `Server.New` 装配时注入
  - 排版提示词：`notifyFormatPrompt` 要求只做版面整理、不改写/补充/删除事实，只输出正文 HTML 片段、标签限白名单、不写属性、不写问候/落款/任务名；站内链接可生成 `/jobs` / `/todo` 但不得编造路径或外链，`site_url` 未配置时禁止生成任何链接
  - 事件字段：`UserNotifyEvent` 去掉 `BodyHTML`、改带 `JobName`（同时作为信件式页脚任务名，不再从邮件主题 `TrimPrefix` 反推）与 `UserName`（`db.GetUserNames` 反查，查不到降级「你好！」）；`KnownTopics` 的 `user.notify` 描述同步；`renderAIJobNotify` 恢复两返回值
  - 原型稿：`docs/email-template-preview.html`（可切换结构标注查看「AI 输出 HTML 片段」嵌入区与真实效果）
  - 代价：定时任务结果邮件消耗 2 次 LLM 调用（内容生成 + 排版），异步投递延迟增加数秒到数十秒
  - 校验：`go build -tags sqlite_fts5 ./...`、`go test -tags sqlite_fts5 ./...` 全绿；新增单测覆盖消毒 / 模板 / 纯文本 / 排版分支 / 降级 / 短通知跳过 / 提示词约束
  - 文档同步：`02` §10 / §14、`03` §1 / §2 / §5.8 / §9、`04` 单测清单、`05` §3 / §9 / §10、`docs/README.md` 升 `docs v2.7`、根 `README.md` Features
- **AI 提示词定时任务可按白名单自主调用工具**：此前 `type:"ai"` 归一化后只有单 `llm` 步走非流式 `aiChatOnce`，提示词里写「请调用 xx 工具」不会真的执行；`/jobs` 表单里的「静态预授权」在 AI 类型下入库却没有任何消费方，还因 `Retryable = len(def.AllowWrite)==0` 误让「失败重试次数」失效。本次复用这个已有字段作为模型工具白名单，前端不新增输入框：
  - 归一化：`buildAIJobDefinition` 在 `ai` target 下把 `job.AllowWrite` 写进 `llm` 步的 `with.tools`；留空则完全保持原单次生成路径。`pipeline` 内联 Definition 的 `llm` 步手写 `with.tools` 也走同一分派，其余 target 的 `allowWrite` 语义不变
  - 执行：新增 `internal/server/aijob_agent.go`，`aiChatAgent` 按白名单顺序组装 `tools` payload → 非流式解析 `choices[0].message.tool_calls` → `execPipelineTool` 执行 → `role:"tool"` 结果回灌，最多 5 轮（复用 `aiMaxToolRounds`），上限轮不带 `tools` 强制模型用已有结果出文本；工具失败或越权以 `{"error":...}` 回灌而不中断任务，与对话侧一致。`aiChatOnce` 与 Agent 循环共用抽出的 `aiChatCompletion`；`runPipeline` 的 llm 分支补传 `def`/`rctx`
  - 安全：白名单即该步的静态预授权，`mergeAllowWrite` 把它并入 `def.AllowWrite` 后复用 `checkToolAllowWrite` / `execPipelineTool` 的既有判定，写类工具无需重复填写；创建时校验拒绝未知工具名、黑名单工具（`run_pipeline`、`create_job` 等）与 `api/<path>` 条目；执行时再按白名单拦截模型幻觉出的工具名；每次调用写 `scheduled job agent tool` 审计日志（org / user / tool）
  - `retry`：`Retryable` 由「`allowWrite` 非空」改为 `defHasWrite`，按预授权与 llm 白名单里是否真含写类工具 / `api/<path>` 判定，只填 `list_tasks` 这类只读工具不再禁用 job 级重试
  - 前端：`AiJobsView.vue` 按任务类型切换该输入框的标签 / 占位 / 说明，AI 类型下提示「填写即预授权，留空不调工具」；文档同步 `02` §9.3 / §10、`03` §5.8 / §6 / §9 / §10、`04` 单测清单、`05` §7 / §9、`06` 顶部现行状态补充、`docs/README.md`（本批统一升 `docs v2.7`）、根 `README.md` Features
  - 前提：上游需支持非流式 `tools` / `tool_calls`；不依赖 `ai.chat.tools` 全局开关
  - 校验：`go build -tags sqlite_fts5 ./...`、`go test -tags sqlite_fts5 ./...` 全绿；新增 8 个单测覆盖归一化、白名单校验、多轮回灌、轮次上限、越权工具拒绝、无白名单不触发与重试判定
  - 对话侧 AI 认知同步：`create_job` / `update_job` 的工具 schema 与 `aiSystemPrompt` 原本仍把 `allowWrite` 描述成纯静态预授权、`retry` 写成「仅无写步骤」，模型会误答「`ai` 类型不能调工具、必须改成 pipeline」。补齐 `ai` 类型下的白名单语义（填写即预授权、最多 5 轮、留空不调工具），系统提示明确「不要建议用户改用 pipeline」，`run_pipeline` 的 `with` 说明补 `llm` 步 `tools`；`02` §8.3 / §15 同步
- **定时任务执行对象多态化（P0-a，迁移 000022）**：`ai_jobs` 从固定 `prompt` 扩展为多态 `target`，四类执行对象统一归一化为 `pipeline.Definition` 后复用 `runPipeline`，不再为定时任务单独写执行器：
  - 迁移 000022 加 `target_type` / `target_json` / `allow_write` / `context_json` / `notify_json` 五列，并从 `prompt` 回填 `{"type":"ai","prompt":...}`；`prompt` 列保留，老前端与只读查询零改动；down 删除五列可完整回滚（迁移测试覆盖往返）
  - `target.type` 支持 `ai`（单 `llm` 步 + 任务数据 ≤50 条 + RAG top3，保持日报正文形态）、`tool`（`tool/<name>`）、`interface`（站内 `api/<path>`，method/query/body，`/api/` 前缀由执行器补）、`pipeline`（内联 Definition 或模板引用）；解析与归一化集中在 `server/aijob_target.go`
  - 调度安全：创建/更新 job 时都用与执行期共享的 `allowWrite` 判定做 Definition 级预检（`ai` 预检不查任务数据/RAG），拒绝 `tool/run_pipeline`、`tool/create_job|update_job|delete_job`、`api/ai/chat`、非 GET `api/jobs`、`api/pipeline/*`，避免「创建时放过、执行时才失败」；定时执行不进入 SSE 审批分支，不存在「无人确认挂死」
  - `interface` 的 `query` 拼进站内请求 URL；`pipeline` 的 `params` 支持 `{{run.date}}` / `{{run.datetime}}` / `{{params.*}}` 展开（参数值本身也可引用 `{{run.*}}`）；执行前写审计日志（job_id / target / steps / allowWrite）
  - runner 改为注入 `JobExecutor`（`schedule` 包只负责扫描/判重/超时/通知），`buildAIJobPrompt` 与 `aiJobLLM` 的 RAG 注入迁到 server 侧；单次执行总超时 5min → 15min（对齐编排多步）
  - API/工具：`POST/PUT /api/jobs`、`create_job` / `update_job` 接受 `target` / `allowWrite` / `context` / `notify`，`prompt` 仍兼容（等价 `target={"type":"ai","prompt":...}`）；`list_jobs` 返回 `targetType` / `target` / `allowWrite`；旧 `UpdateAIJob` 不清空已有 target
  - 单测覆盖 target 解析与非法输入、调度黑名单/预授权、结果摘要、target 列 CRUD 与旧更新兼容；迁移测试改为按版本回滚（不再依赖「最新版恰好是 000021」）；`go vet` + `go test -tags sqlite_fts5 ./internal/...` 全绿
- **定时任务调度收敛（P0-b，迁移 000023）**：`cron` / 启停 / 最近执行状态统一归 `schedule_triggers`，`ai_jobs` 只留执行定义，全仓只剩一个 `cron_triggers_runner`：
  - 迁移 000023：`schedule_triggers` 加 `lease_until`；从 `ai_jobs.cron_expr <> ''` 回填 `target_type='job'` 规则（全局任务用 org/user=0 标记）；重建 `ai_jobs` 删掉 `cron_expr/enabled/last_run_at/last_status`；`.down` 加回 4 列并从 job 规则反向回填（多规则取最近一条），回滚不丢配置
  - `internal/schedule/aijobs.go`（`ai_jobs_runner` / `LLMCaller` / `buildAIJobPrompt`）删除；`server.go` 在 `NewTriggersJob` 注册 `"job": srv.triggerJob`，`triggerJob` 负责读任务、全局按有邮箱用户展开、执行、写 `ai_job_runs`、发 `user.notify`
  - `ClaimCronTrigger` 用 CAS + 租约占用：同分钟不重跑，跑超过 1 分钟的任务在租约过期前不会被下一分钟重复触发；`MarkCronTriggerRun` 完成时清租约
  - `AIJob` 的 `cronExpr` / `enabled` / `lastRunAt` / `lastStatus` 改为从 job 规则派生（子查询），`ListAIJobs` / `GetAIJob` 响应字段不变；创建/更新/删除经 `upsertAIJobTrigger` / `deleteAIJobTriggers` 维护规则，REST 与三个 AI 工具行为一致；旧 `prompt` / `cronExpr` / `enabled` 请求字段仍兼容
  - `supportedTriggerTargets` 增加 `job`，`validateTriggerTarget` 校验 job 归属；`internal/schedule` 不再含任何业务标识符
  - 测试：000023 往返（回填/去列/回滚）、调度字段派生、租约下的触发分发与状态回写；`go vet` + `go test -tags sqlite_fts5 ./internal/...` 全绿
- **定时任务 P1：执行历史联动、邮件分型与前端类型选择器（迁移 000024）**：
  - 迁移 000024 给 `ai_job_runs` 加 `target_type` / `pipeline_run_id` / `steps_summary` / `err_msg` / `duration_ms` / `finished_at`；`MarkAIJobRunDetail` 落详情，`ListAIJobRuns` 一并返回，`/api/jobs/{id}/runs` 可直接跳 `/pipelines?run=<id>`
  - `execAIJob` 返回结构化结果（输出、runID、步骤、耗时）；邮件按 target 分型：`ai` 原正文、`tool`/`interface` 代码块、`pipeline` 步骤摘要 + `site_url` 详情链接
  - `AiJobsView`：任务类型选择器（AI 提示词 / 工具 / 站内接口 / 编排）；工具参数、接口 method/path/query/body、模板 ID 或 Definition 分别编辑，`allowWrite` 逗号分隔；编辑按 `target` 回填，启停只改规则不动 target
  - 模板引用：`target.templateId` 走现有 `/api/pipeline/templates`，执行时读 Definition；外部 MCP 沿用 `allowWrite` 白名单判定（`NeedApproval` 工具必须在清单中），未额外放宽
  - 测试：000024 往返、后端全量 `go test`、前端 `vue-tsc` + `pnpm build` 全绿
- **定时任务 P2：job 级失败重试（迁移 000025）**：`ai_jobs.retry`（0-3）仅对**无写步骤**的执行生效（`allowWrite` 为空），避免重跑写操作造成重复副作用：
  - 重试按 2s/4s/6s 退避，每次尝试各落一条 `pipeline_runs`；最终只写一条 `ai_job_runs`（最后一次输出 + 总耗时 + 错误）
  - 有写步骤的任务即使配置 `retry` 也不重试，审计日志与执行历史仍记录首次结果
  - REST、`create_job` / `update_job` 工具与 `/jobs` 表单均支持 `retry`；迁移 000025 加列默认 0，down 可回滚
- **定时任务 P2：模板版本化与 MCP 审计（迁移 000026）**：
  - `pipeline_template_versions` 表：创建模板写 v1，每次保存写新版本；`GET /api/pipeline/templates/{id}/versions`、`POST .../versions/{version}/restore` 支持回滚（回滚也写新版本，当前内容不丢）；删除模板级联清理版本
  - `/pipelines` 模板页新增「版本历史」卡片：列表 + 回滚，回滚后自动重载 Definition
  - 外部 MCP 定时执行仍按 `allowWrite` 白名单，审计日志新增 `mcpSteps`（`tool/mcp_*` 步骤）便于追踪外部调用
  - 测试：模板版本递增 / 隔离 / 回滚 / 级联删除、000026 建表与回滚；`make check`、`vue-tsc`、`pnpm build` 全绿
- **通用定时触发规则（调度领域自己的持久化对象）**：`schedule_triggers` 表 + `GET/POST /api/schedule/triggers`、`GET/PUT/DELETE /{id}`，让任何领域对象都能成为「可被 schedule 执行的目标」：
  - 迁移 000019 建表（org/user、`target_type`、`target_id`、`cron_expr`、`enabled`、`last_run_at/last_status` + owner/enabled/target 三个索引），并从 000018 的 `pipeline_templates` **回填**已有 cron 配置（含停用状态与最近执行状态；纯手动模板不产生规则）；`internal/db/cron_triggers.go` 提供 CRUD、按类型/目标可选过滤、启用规则全库扫描、分钟键状态回写、按目标批量删除
  - `internal/schedule/triggers.go`：`TriggerHandler func(ctx, db.CronTriggerWithOwner) error` + handlers 注册表；`cron_triggers_runner` 每分钟只扫通用规则、按 `target_type` 分发、`YYYY-MM-DD HH:mm` 分钟键防重，非法 cron / 未注册类型各记状态互不阻塞，15min 超时 + 独立 ctx 回写；复用现有 `Job`/`Scheduler`，调度内核不动，**schedule 生产代码零 pipeline 标识符**
  - `internal/server/schedule_triggers.go`：CRUD handler；`schedule.ParseCron` 校验 cron，`supportedTriggerTargets` 白名单 + `validateTriggerTarget` 在装配层校验目标归属（跨用户 / 跨组织 / 不存在一律拒绝）；更新只允许改 cron/启用，目标绑定创建后不可变
  - 前端 `frontend/src/api/scheduleTriggers.ts` + 独立组件 `PipelineTriggerCard.vue`：模板页新增「定时触发」区块自管理新建 / 编辑 / 启停 / 删除，显示 cron 与最近执行状态；未保存的新模板禁用配置；第一版一个模板在界面上管理一条规则（后端支持多条）
  - 删除模板时 `DeleteCronTriggersForTarget` 级联清理指向它的规则，避免通用调度器每分钟报「目标不存在」
  - 边界：`ai_jobs` 仍是 schedule 的原生任务类型，未迁入通用表（避免把已有数据的迁移混进来）
- **AI 对话刷新恢复改为按游标增量续着输出**：此前 `pollRun` 每 2s 拉一次全量 `result` 并整段覆盖 `live.content`，断流期间看不到打字过程，刷新后要等下一次轮询才整块出现：
  - `api/ai.ts`：`AIRun` 增加 `delta`/`offset`，`getAIRun(id, offset=0)` 请求 `?offset=<rune 数>`；`useAIChat.ts` 的 `RESUME_POLL_MS` 2000 → 300（与后端 300ms 落库节流对齐）
  - `pollRun` 维护游标：首次以服务端累积正文覆盖 `live.content`（清掉本地半截或「（已停止）」占位），之后只 `live.content += run.delta`，并用服务端返回的 `run.offset` 前进；`applyRunSnapshot` 不再用 `run.result` 覆盖正文，只按 id 去重补工具卡片 / RAG 引用 / usage，正文与结构化事件两条通道互不干扰
  - 主动停止 / 业务错误时统一 `setRunId(s, null)` 清 pending 记录：否则 `resumeOne` 会把「用户已停止」的 run 当成待恢复任务、重置 `resumeStopped` 后又把内容补回来
  - 局限：仍是轮询而非真正附着到后台 run 的 SSE 重连，粒度受 300ms 落库节流约束；静默断流时服务端快照最多落后 300ms，首次覆盖可能让末尾几个字短暂回退、下一次轮询即补齐；reasoning 增量仍不落库
- **AI 后台 run 正文增量落库 + offset 游标查询（刷新续读的服务端基础）**：此前 `ai_runs.result` 只在每个工具轮结束与 run 收尾时写一次，纯文本流中途库里一直是空的，刷新恢复只能等跑完拿整段快照：
  - `parseAIDataLine` 返回每行正文增量，`forwardAIStream` 新增可选 `onDelta` 回调（3 处既有单测调用点传 `nil`）；`handleAIChat` 用回调把分片即时并入 `run.content` 并 `maybeFlush` 按 300ms 节流写 `running` 快照，删掉原先整轮结束后的 `WriteString(res.Content)`（`res.Content` 仍保留供 Agent 工具轮组消息用）
  - `GET /api/ai/runs/{id}` 支持 `offset=<rune 数>`：响应由 `db.AIRun` 扩为 `aiRunDetail`，多出 `delta`（游标之后的增量正文）与 `offset`（下次请求应带的游标）；`splitRunResult` 按 rune 而非字节切分（中文/emoji 口径一致），游标越界钳到两端、重复请求同一游标返回空增量，游标由服务端返回免去前端换算
  - 按是否带 `offset` 分流：不带游标返回原有 `db.AIRun` 全量快照（只查状态/归属的调用），带游标时 `result` 置空、只回 `delta`/`offset`/`events`/元信息，长回复每 300ms 轮询不再重复传输全量正文；前端 `getAIRun(id, offset?)` 不传游标时不带 query
  - 无迁移：`ai_runs` 表结构不变；不带游标的响应仍是全量文本，旧调用读 `result` 行为不变；文件头过时的「断连即取消上游」注释同步修正
  - 单测 `internal/server/ai_runs_test.go`：`TestSplitRunResult`（中文/emoji、空/负数/越界游标）、`TestForwardAIStream_DeltaCallback`（分片回调拼出的文本与整轮累积一致）；`make test`（`-tags sqlite_fts5`）全绿
  - 局限：仍是轮询而非 SSE 重连，增量可见性受 300ms 落库节流约束；reasoning 增量不落库（与原 `result` 语义一致）；前端已改为按 `delta` 增量追加，见上一条
- **AI 对话支持多个会话同时生成、生成中自由切换会话**：此前 `useAIChat` 只有一组 `messages`/`dbSessionId`/`streaming`，`send`/`askWith`/`regenerate`/`loadSession` 四处被单一 `streaming` 守卫拦截，生成中切会话被静默忽略：
  - 状态按会话隔离：`ChatSession`（`shallowReactive`）持有自己的消息数组（`reactive<ChatMessage[]>`）、`dbSessionId`、上游 `sessionId`、`streaming`、`abortCtrl`、runId/恢复标记与持久化防重入标记；`Map` + `currentKey` 决定当前展示会话，`streaming`/`dbSessionId` 改为依赖它的 `computed`。导出名与类型不变，`AiChat.vue` / `MAI.vue` 零改动
  - 流与会话绑定：`streamReply(userMsg, s)` 的 `live` 取自 `s.messages`（切到别的会话后增量仍写原会话的响应式代理），`AbortController`/runId/`completed`/`recoverable` 改为局部变量；`persistSession(s)`、`throttledPersist(s)`、`pollRun(..., s)`、`stopStreaming()` 都只作用于自己的会话，后台会话不抢当前会话的滚动、也不会把消息 `PUT` 到别的会话记录
  - 切换无阻：`loadSession` 去掉 `if (streaming) return`，命中内存态直接 `activate`；`clearChat` 改为新建空白会话而非清空数组，原会话的流继续跑完并落库；`removeSession` 只 abort 被删会话的流并清理它的 pending run
  - 恢复不串台：`sessionStorage` 的 `workbench-ai-active-run` 由单个 runId 改为 `PendingRun[]`（`{id, key, sessionId, dbSessionId}`），会话首次落库后 `backfillPendingRuns` 补归属；每条记录用 `GET /api/ai/runs/{id}` 的 `sessionId` 二次校验归属，删掉「按 org+user 找第一条 running」的兜底（多会话/多 tab 时那正是串台来源）；结束轮询按 runId 删记录，兼容刷新后会话 key 变化
  - 刷新后自动恢复所有会话：从「只恢复当前展示会话的第一条 run」升级为 `resumePendingRuns()` 遍历全部 pending run，每条交给独立异步任务 `resumeOne`（30min 过期保护 → `ensureSession(dbId)` 按 `dbSessionId` 重建会话内存态但不切换展示 → 尾部挂 live → `pollRun`），多个会话的轮询并行且不阻塞 UI，`resuming` 按 runId 防重复；`ensureSession` 并发载入时二次查 `findByDbId` 复用，避免同一会话两份状态，`loadSession` 也改用它；`maybeRestoreLastSession` 把扫描放到最前，面板每次打开都扫一遍，`workbench-ai-new-chat` 标记存在时也不再跳过其它会话的恢复；归属不符或过期的记录由 `forgetRun` 清理，`dbSessionId` 为空的先跳过等回填（不误删刚开跑的流）
  - 会话列表「生成中」标记：`chatSessions` 改为 `shallowReactive(Map)`（会话增删也进响应式依赖），新增导出 `streamingSessions`（聚合 `streaming && dbSessionId != null` 的会话 ID）；PC 面板与移动端会话列表项用它显示带脉冲圆点的「生成中」标签，切到别的会话也能看到哪些会话仍在后台跑
  - 局限：会话在首条消息落库前就刷新（run 尚无 dbSessionId）无法恢复；同一会话内仍串行（一轮未回完不能发下一轮）；跨 tab 写同一会话仍是 `PUT` 全量覆盖，未做版本/CAS；会话列表只在打开时拉取，新落库的会话需重新打开列表才会出现；恢复为按游标 300ms 增量追加，仍是轮询而非 SSE 重连
- **全量重建自动清理孤儿索引**：`POST /api/ai/reindex` / Agent 工具 `reindex_files` 触发的 `rag.ReindexTree` 在收集完待索引文件后新增一步清理，解决「文件已删但索引仍在、AI 仍检索并引用旧内容」：
  - 新增 `db.ListIndexedPaths(ctx, orgID, userID)`：只查 `file_index_state.path`、无 limit、按 org+user 隔离（现有 `ListFileIndexState` 有 500 条截断，不适合作全量比对）
  - `rag.orphanPaths` 把库中路径拼回用户根并 `os.Stat`，**仅 `os.IsNotExist` 判为孤儿**；刻意不用「本次遍历 `entries` 差集」——`collect` 遇 `os.ReadDir` 失败只记 warn 并跳过子树，差集会把整棵仍存在文件的索引误删
  - 复用 `DeleteFileIndex` 在事务内清 `file_chunk_vec` / `file_chunk_fts` / `file_chunks` / `file_index_state` 四表；清理失败只记 warn，不中断重建
  - 可观测：`ReindexStats` 与 `ReindexProgress` 新增 `pruned`，写入 `GET /api/ai/reindex/status` 快照（工具 `reindex_status` 同步可见）与 `rag: reindex done` 日志
  - 边界：只清「文件已不存在」；文件仍在但变成不可索引类型、隐藏/依赖目录里的旧索引、未跟随的 symlink、以及 `status='error'` 且文件仍存在的状态行都不清（分别由写钩子、`ragclean` 默认模式 / `--reset` 负责）
  - 单测 `internal/rag/service_test.go`：`TestOrphanPaths`（存在/嵌套/已删）、`TestPruneOrphans`（按 owner 隔离、他人索引不误删、error 状态行同判定）、`TestReindexTreePrunesOrphans`（空目录端到端验证清理接入与进度快照）；`make test` 全绿
  - 文档同步：`docs/05-operations.md` §5.3–§5.5/§9、`docs/02-functional-guide.md` §8.4/§14、`docs/03-design.md` §5.5/§10、`docs/README.md` 版本与更新记录
- **重建 `docs/` 文档体系（编号化 + 补齐构建/运维 + 基线追平）**：主文档改为两位序号命名并按阅读顺序组织——`00 README.md`（文档中心）、`01-getting-started.md`、`02-functional-guide.md`、`03-design.md`、`04-build-and-release.md`、`05-operations.md`，两份 2026-08-21 历史设计稿与邮件模板预览归拢 `archive/`（A1–A3），所有跨文档相对链接、归档文件头链接与根 `README.md` 引用同步改写；新增 `01`（环境/构建启动/首次超管初始化/SPA 路由注册/公网部署）、`04`（构建链路、Makefile target 全表及 `build: frontend` 每次重建前端的副作用、`CGO_ENABLED=1` / `sqlite_fts5` / embed / vec 头文件约束、质量门禁、xgo 五平台打包与 `package.sh`、发布流程、9 类构建故障）、`05`（配置非零值合并语义、启用矩阵、**RAG 索引运维**、备份、17 个迁移、日志、故障排查），并把根 `README.md` 的 Quick Start 与 Release Process 迁入这两份文档后改为链接，消除重复并顺带修正 D05（默认端口 `80` → `8080`）与 D06（`make build` 只编译 Go 的错误描述）；`02` / `03` 全量重写，追平 `000016_ai_runs` 后台运行（`runCtx` 15min + `aiRunWriter`）、1b 按 runId 2s 轮询恢复（15min 上限 / 30min 过期保护）、16 个内置工具（含 `reindex_files` / `reindex_status` / `run_pipeline`）、声明式编排（`internal/pipeline` 的 `Definition`/`Runner`/`RunContext.Interpolate`、`allowWrite` 预授权、三类 `uses`、`pipeline_runs`）、17 个迁移 / 21 项表 / 8 类 SSE 事件 / 4 条新路由；`05` §5 明确记录「删除文件会在事务内同步清 `file_chunk_vec` / `file_chunk_fts` / `file_chunks` / `file_index_state`，而 `ReindexTree` 只遍历现存文件、不做差集清理，孤儿索引需 `make ragclean ARGS=--reset` + 重启 + 全量 reindex」；`00` 建立编号规则、版本说明（`docs v2.0`，基线 `v1.3.0-25-g517f88c` + 工作树未提交的 000017 编排引擎）、更新记录、单一事实源 / 变更触发规则 / 提交前检查清单 / 一致性核对方法 / 归档规则，偏差清单复核到 17 项（D05/D06/D14/D15 标记为已处理）
- **补充三套项目文档（`docs/`）**：`docs/functional-guide.md`（功能说明，16 章：功能地图、快速开始与首次超管初始化、通用约定、各功能模块统一的「场景→操作流程→输入/输出→参数→限制」模板、PC/移动能力矩阵、配置默认值 vs `config.yaml` 示例值与环境变量表、限制条件汇总、FAQ、术语表）；`docs/design.md`（软件设计，12 章：分层架构与 3 个全局中间件链、后端 8 个包与前端目录的职责/依赖、`main.run` → `server.New` 装配顺序与失败语义、8 条关键流程时序、15 个迁移版本 + 19 项表的数据模型、全量路由与 7 类 SSE 自定义事件、安全模型、10 类扩展点、17 项设计取舍与已知约束）；`docs/README.md`（文档中心：目录结构与状态标记、文档版本规则、更新记录、单一事实源 + 变更触发规则 + 提交前检查清单 + 一致性核对方法、15 项已知文档偏差清单）。两份 2026-08-21 历史设计稿（`rbac-design.md` / `migration-strategy.md`）原位保留，文件头加归档提示与主要漂移说明（modernc/`CGO_ENABLED=0` → mattn + cgo + sqlite-vec、`org_features` → `user_org_feature` 等）；根 `README.md` 的过时描述按约定**仅登记不修改**。事实依据为 `Server.App()` 路由注册、`config.DefaultConfig` / `mergeConfig` / `ApplyEnv`、15 个迁移脚本、`aitools.go` 的 15 个工具注册表、`ai.go` 的 SSE 事件、`schedule.KnownTopics` 的逐项核对；文档内容基线锁定 `v1.3.0-23-g8f70235` + 迁移 000015；撰写期间 HEAD 前进到 `5d28238`（`000016_ai_runs` / `/api/ai/runs` / `run_id` 等），未纳入正文，登记在 `docs/README.md` §3.3「基线差距与待同步内容」
- **AI 对话面板 ESC 最小化**：`AiChat.vue` 原有 `onEsc` 只处理剧场模式退出，普通面板收起只能点右上角「收起」。扩展为分层优先级：有 `ModalShell` 弹窗（如引用文件选择器）时让路不响应 → 退出剧场模式 → 关闭历史会话 / 索引状态抽屉 → `panelOpen=false` 最小化回悬浮按钮；流式对话与 1a 的后台 run 不受影响。为让面板知道弹窗是否占用按键，把 `ModalShell.vue` 的模块级 `escStack` 抽到 `frontend/src/lib/modalEsc.ts` 并导出 `escStack` / `hasOpenModal()`，弹窗自身行为不变；移动端 `MAI.vue` 全屏页无悬浮按钮，不处理
- **编排模板页 UI 重设计（流程图即模板详情）**：上一版把 `.form-row` / `.form-input` 当成全局样式用（实际定义在 `AiJobsView.vue` 的 scoped CSS），输入框被压到约 150px、label 与输入挤成一行；流程图又藏在 Tab 后、只出现在执行记录里。重做后：
  - 信息架构：模板详情主体**默认就是流程图画布**；名称 / cron / 启用收成顶部紧凑设置栏；右侧节点 Inspector（uses / needs / when / retry / with / 该步运行输出）；JSON 降级为「查看 / 编辑 JSON」次级入口
  - 运行记录移到底部紧凑列表，点某次运行把 ok/failed/skipped + 耗时**叠加到同一张模板流程图**，不再在记录里另画一张图；「清除运行状态」可还原
  - 组件拆分：`PipelineGraph` 只管布局与渲染，选中节点 `emit('select', {step, result})` 交给父级 Inspector；共享类型 `PipelineGraphStep` 提到 `api/pipelines.ts`
  - 视觉：节点 208×76 卡片（tool 蓝 / api 紫 / llm 绿 类别色条、圆形状态徽标、id 与 uses 两行不截断、when/retry/耗时 chip）、点阵网格画布、细贝塞尔连线、hover 抬升；表单样式在本组件内完整定义（输入 100% 宽、label 块级、预设按钮 6px 间距）
  - Inspector 第一版只读，内容编辑仍走 JSON，避免双向同步复杂度
- **编排模板页渲染 DAG 流程图**：纯 JSON 文本框与长文本执行记录不直观，改为可视化：
  - 新组件 `frontend/src/components/ai/PipelineGraph.vue`：SVG 贝塞尔连线 + HTML 节点，不引入 mermaid/dagre（避免继续放大 bundle）；分层规则复刻 `internal/pipeline` 的 needs 语义（缺省=依赖前一步、`[]`=同层并行、id 列表=菱形 DAG），Kahn 分层并对未知依赖 / 自依赖 / 环给出可读错误
  - 节点显示 id / uses / when / retry / 耗时；`steps` 结果按 ok / failed / skipped 上色；点击节点展开该步 with 参数与输出/错误；画布可横向滚动，SVG marker id 按实例随机避免多图冲突
  - 模板编辑页 Definition 区加「定义 / 流程图」Tab，切到流程图时实时解析当前 JSON（解析失败给提示、不影响编辑）；名称 / cron / 启用表单始终可见
  - 运行记录展开时上部叠加状态流程图，逐步原始输出收进 `<details>` 默认折叠；`PipelineRun.definition` 类型改为 `unknown`，兼容后端 `json.RawMessage` 返回的对象
- **编排 DAG 依赖与同层并行（第 3 步前半）**：`Step` 新增 `needs`，引擎从顺序循环改为拓扑分层 + 层内并行：
  - 语义：`needs` 缺省 = 依赖数组前一步（保持原有顺序语义，旧模板零改动）；显式 `needs: []` = 无依赖可并行；`needs: ["a","b"]` = 等两者完成（菱形 DAG）。json tag 不带 `omitempty`，避免空数组在工具参数的 marshal→unmarshal 往返中被吞掉退化成 nil
  - `Definition.Validate` 增加未知依赖 / 自依赖 / 环检测；`Layers()` 用 Kahn 算法分层并对层内索引排序，保证结果顺序稳定
  - `Runner.Run` 按层启动 goroutine（并发上限 4，避免一次打满 LLM/embedding 上游），`sync.WaitGroup` 收齐一层后才写 `RunContext.Outputs` 并落一次全量快照；变量插值在启动前完成，层内并发不共享写。任一步失败即停，未执行步骤保持 skipped
  - 结果数组按 Definition 顺序输出（不再是完成顺序），`onStep` 改为每层一次
  - 工具描述与模板页提示同步 needs 语法；补菱形 DAG、环检测、并行 barrier 与跨步骤插值单测
  - 条件与重试（第 3 步后半）：`Step.When`（on_success 默认 / on_failure / always）——主流程失败即停，显式声明的补偿步骤仍执行，无失败时 on_failure 步骤自动 skipped；`Step.Retry`（0–5）按 200ms×次数固定退避重试，耗时计入单步 `durationMs`；`Validate` 校验取值与上限。失败后仍遍历剩余层做 when 判定，每层各落一次快照
  - 工具描述与模板页提示同步 needs / when / retry；补菱形 DAG、环检测、并行 barrier、跨步骤插值、失败补偿、重试次数、成功时跳过 on_failure 等单测
  - 局限：无表达式型条件（rules.if）与动态分支；Definition 仍用 JSON 文本框编辑（无可视化编排器）
- **编排能力第 2 步（后端）：HTTP 入口 / cron 触发 / 模板固化**：第 1 步的执行核心变成多入口共用能力，模板只是把 Definition 存库复用：
  - 共享核心：`execRunPipeline` 拆出 `runPipeline(ctx, orgID, userID, runID, def)`，与 `iris.Context` 完全解耦；AI 工具仍走 `aiToolRunCtx`（1a 后台上下文），HTTP / cron / 模板各自用 `context.Background()` + 15min 超时派生
  - `POST /api/pipeline/run`：直接提交一份 Definition，后台异步执行并立即返回 runId，逐步结果仍由 `GET /api/pipeline/runs/{id}` 查询
  - 模板：迁移 000018 `pipeline_templates`（definition JSON、cron_expr、enabled、last_run_at/last_status、org+user 隔离）；`GET/POST /api/pipeline/templates`、`PUT/DELETE /{id}`、`POST /{id}/run` 手动触发；提交时校验 Definition 与 cron 表达式
  - cron：`internal/schedule` 新增 `pipeline_templates_runner`，每分钟扫描启用模板、`YYYY-MM-DD HH:mm` 分钟键防重（同分钟重复 tick / 重启不重跑）、独立 goroutine + 15min 超时，状态回写用独立 ctx（沿用 `aijobs.go` 的异步 ctx 约定）；执行函数由 server 注入，schedule 不反向依赖 server
  - app 初始化时机：`New()` 内提前 `iris.New()` 并复用给 `App()`，避免 cron 早于路由装配触发时 `ContextPool` 为空导致工具步骤 panic
  - 前端：`frontend/src/api/pipelines.ts`（模板 CRUD / 手动触发 / Definition 直调 / 运行记录）、`PipelineView.vue`（Definition JSON 编辑、cron 预设、启停、立即执行、最近执行按 runId 展开逐步输出）、`PipelineSidebar.vue`（列表 + 新建）；补 `GET /api/pipeline/templates/{id}` 供编辑表单读取 Definition；路由 `/pipelines` + Activity Bar / PC 首页 / 移动端首页三处入口，移动端复用 DefaultLayout 的 ≤900px 适配
  - 局限：仍顺序执行；Definition 用 JSON 文本框编辑（无可视化编排器）；条件 / 并行 / 重试 / DAG 待第 3 步
- **声明式编排引擎（第 1 步：编排能力本身，模板后置）**：一次编排 = 一份纯数据 Definition 交给统一 Runner 按序执行；对话里 AI 自己构造步骤数组调 `run_pipeline` 即实现「自主规划多步」，无需改造 Agent 循环：
  - 新包 `internal/pipeline`（不依赖 HTTP/iris/db）：`Definition{name,allowWrite,steps}` + `Step{id,uses,with}`；`RunContext` 递归插值 `{{ steps.<id>.output }}`（字符串直嵌、其余 JSON 序列化，未产出引用原样保留）；`Runner` 每步独立超时（5min）、失败即停并把剩余步骤记 skipped，`onStep` 交出累积快照便于逐步落库；`Executor` 由调用方注入
  - 三类能力（`internal/server/pipeline.go`）：`tool/<name>` 复用现有 AI 工具、`api/<path>` 仅站内 `/api/*`（`GenerateToken` 自签短期 token + `X-Org-Id` 带当前用户身份，经 `app.ServeHTTP` 内部调用）、`llm` 走 `aiChatOnce` 非流式生成
  - 后台执行上下文：`withToolContext` 从 `app.ContextPool` 合成 `iris.Context` 预置 userID/orgID，`Request().Context()` 直接绑后台 run ctx，工具层零改动，与 1a 的 `aiToolRunCtx` 天然衔接
  - 审批：`run_pipeline` 一次界面确认覆盖整条流程；写类工具与非 GET 的 api 步骤必须在 `allowWrite` 显式列出，否则该步失败（工具层与 HTTP 写操作统一预授权）
  - 状态：迁移 000017 `pipeline_runs`（definition/status/steps/err_msg/时间戳，org+user 隔离），每步落库；`GET /api/pipeline/runs` 与 `/{id}` 查询；工具只回传步骤摘要，完整输出走查询接口
  - 初始化循环规避：`aiTools` 直接引用 `execRunPipeline` 会形成「aiTools → execRunPipeline → execAITool → aiToolByName → aiTools」包级变量初始化环；改为 `pipelineTool()` 由 `allTools()` 运行时合成，`aiToolByName` 统一查合并表
  - 形态取舍：保留 GitLab CI 的「声明式纯数据、逐步状态」，砍掉 stages/并行 job/artifacts/runner（单进程平台无构建集群）；步骤采用 GitHub Actions 式 `uses` + `with` + 插值，比 shell script 更贴合「每步是一种能力」
  - 局限：第一版仅顺序执行，无模板存库 / HTTP 直调入口 / cron 触发 / 条件与重试（第 2、3 步）；Definition 目前来自工具参数（JSON）
- **AI 对话后台运行结果前端恢复（1b）**：断连/刷新后自动按 runId 补齐后台跑完的回复，让 1a 落库的结果真正可见：
  - `chatStream` 新增 `onRunId` / `onDone` 回调并分发 `run_id` 事件；`onDone` 只在收到 `data: [DONE]` 时触发，用于区分「完整结束」与「静默断流」（后者 `reader.read()` 正常结束、不抛错）
  - `useAIChat` 把 runId 存入 `sessionStorage`；静默断流时保持 `streaming` 并启动 `pollRun`（2s 轮询 `/api/ai/runs/{id}`，上限 15min），不再补「（已中断）」占位；用户主动停止与业务错误仍走原有收尾
  - `applyRunSnapshot` 以后端 `result` 覆盖半截正文，按 id 去重补齐工具调用/结果、RAG 引用与 token 消耗；`steps` 置空交给 `legacySteps` 归一化重建，避免半截时序步骤与完整正文不一致
  - 刷新/打开面板时由 `maybeRestoreLastSession` 末尾触发 `resumePendingRun`：优先本地 runId（含已完成的断流遗留，30 分钟过期保护），本地记录丢失时用 `GET /api/ai/runs` 兜底找仍 running 的；PC 面板与移动端共用同一 composable，组件零改动
  - 轮询结束才清 runId 并 `persistSession()`；`stopStreaming` 同时终止轮询（服务端 run 仍会跑完，结果仍可查）
- **AI 对话与请求连接解耦（断连后继续跑完）**：一次 `/api/ai/chat` 抽象成后台 run，关闭面板/断网不再掐断 Agent 循环：
  - 运行上下文：`runCtx`（`context.Background()` + 15min 总超时）取代 `ctx.Request().Context()` 派生上游请求；前置 RAG 检索与全部工具执行经 `aiToolRunCtx` 取用同一上下文（`aitools.go` 内 11 处 `ctx.Request().Context()` 统一替换），断连后 DB/RAG 操作仍可继续
  - 镜像输出：`aiRunWriter` 包装 SSE ResponseWriter，首次写失败即标记 `disconnected` 并静默吞掉后续写入，`forwardAIStream` 继续解析上游分片；断连时不再 `return`，剩余工具轮与最终回复照常生成
  - 状态落库：迁移 000016 `ai_runs`（runId、org/user、status= running/done/failed、events、result、err_msg、时间戳）；开跑插一条 running，每个工具轮结束落一次快照，任一路径退出由 defer 落最终态；`events` 为 `run_id/rag_hits/tool_call/tool_result/usage` 结构化事件，`result` 累积各轮文本
  - 查询接口：`GET /api/ai/runs`（最近 20 条，不含 events）与 `GET /api/ai/runs/{id}`（含事件，按 org+user 隔离）；SSE header 就绪后先推 `run_id` 事件，供前端后续按 runId 轮询恢复（1b）
  - 审批策略：断连后写类工具无人确认，直接跳过并回传 `{error:"用户已断开连接，写操作已跳过"}` 让模型基于已有结果收尾；审批等待期间断开同样作废审批，不再阻塞循环
  - 局限：运行状态跨进程重启不恢复（循环仍绑定当前进程）；前端恢复 UI 待 1b
- **AI 可触发索引重建并查询进度**：新增内置工具 `reindex_files` / `reindex_status`，Agent 不再只能读索引、把重建推给界面或后台：
  - 共用启动逻辑：`handleAIReindex` 的「RAG 可用性检查 → org:user 防重 → 后台 `ReindexTree`」抽成 `startReindex`，返回 `reindexStarted / reindexUnavailable / reindexAlreadyRunning` 三态；`POST /api/ai/reindex` 映射为 200 / 50301 / 40902，工具映射为 `started` 或明确说明，HTTP 与 Agent 不再有两套防重/异步语义
  - `reindex_files`：写类工具、`NeedApproval=true`——全量 embed 有实际成本，复用 `runToolWithApproval` → `approval_request` SSE → 界面批准/拒绝（5 分钟超时）后才执行；适用于刚写入/上传的文件搜不到、或改过 `ai.embedding.dim` 后索引失效；后台异步执行，返回 `started` 并提示用 `reindex_status` 查进度
  - `reindex_status`：只读无审批，直接回传 `rag.ProgressOf` 的快照副本（`running/total/processed/indexed/skipped/failed/currentPath/startedAt/updatedAt`，`running=false` 即最近一次已完成记录），从未触发过时给出提示；`ProgressOf` 在锁内做值拷贝，重建 goroutine 并发更新不影响工具结果
  - 零前端改动：工具调用/结果/审批卡片沿用既有 `tool_call` / `tool_result` / `approval_*` SSE 事件；事件总线与 MCP 工具表未动
- **AI 接入 MCP 外部工具**（`ai.mcp.servers`）：让 Agent 能调用外部 MCP 服务的工具，范围限定为 **HTTP 型无状态服务**——不引入会话生命周期与权限模型：
  - 配置：`MCPConfig.Servers`（`name` / `url` / `headers`），headers 值支持 `${ENV_VAR}` 展开使凭据不落仓库；`mergeConfig` 按 slice 合并，`DefaultConfig` 保持零值（无服务 = 功能关闭）
  - 新包 `internal/mcpclient`：JSON-RPC 2.0 `initialize` → `notifications/initialized` → `tools/list` → `tools/call`，30s 超时；响应兼容 `application/json` 与 `text/event-stream`（取首条 `data:`）；`Mcp-Session-Id` 仅从握手响应透传，不维护会话表/重连/子进程
  - 工具桥接（`internal/server/aitools_mcp.go`）：启动时各服务拉一次 `tools/list` 转成与 `aiTools` 同构的静态表，`mcp_<server>_<tool>` 命名空间防冲突、`inputSchema → parameters`、结果以 `{"result": text}` 回传并沿用 32KB 限长；`aiToolByName` 改为 `Server` 方法、`aiToolsPayload` 改为接受合并表，`execAITool` / `runToolWithApproval` 链路原样复用，前端 SSE 事件零改动
  - 安全：外部工具一律 `NeedApproval=true`（复用 `runToolWithApproval` → `approval_request` SSE → `aiApprovalHub`），可信 endpoint 由配置白名单决定；启动握手 10s 超时，配置缺 `name`/`url` fail fast，服务不可达只记日志并跳过
- **邮件跳转链接**：新增顶层 `site_url` 全局配置（环境变量 `WORKBENCH_SITE_URL` 覆盖；由 `Server` 装配时传给 `EmailNotifier`，notify 包不耦合整个 `Config`）——站点对外地址不只服务邮件，分享链接/AI 内容等场景亦可复用；邮件通知运行在 schedule 事件总线、无 HTTP 请求上下文，站点根地址无法像分享链接那样从 `ctx.Host()` 推断，只能由部署环境提供。配置后三类邮件正文下方渲染蓝色 CTA 按钮（table + `bgcolor` 内联样式，兼容邮件客户端），纯文本兜底同步附上 URL；未配置或地址非 http(s) 时不渲染任何链接，避免发出 `localhost` 死链。跳转目标：任务到期/精确时间提醒 → `/todo?task=<id>`（`url.QueryEscape` 编码任务 ID，前端 `TodoView` 的 `route.query.task` watcher 自动打开编辑弹窗；未登录由路由守卫带 `redirect` 回跳），AI 定时任务报告 → `/jobs`（管理该定时任务），普通 `user.notify` → `/todo`。`mdToHTML` 新增 `[文字](url)` 渲染，`safeHref` 只允许 http(s) 且与 site_url 同 host，外域 / `javascript:` / 站点未配置时降级为纯文字，防 AI 编造链接与 href 属性注入
- **AI 定时任务注入 RAG 检索**：`LLMCaller` 签名扩展任务归属用户身份（全局公共任务展开后的实际执行者），执行 prompt 前以该用户身份做 RAG 前置检索（top-3），命中片段（`ReferencePrompt`，无编号标注要求）拼进 prompt——日报/总结类定时任务可自动引用个人文件（周报文档、项目笔记）；检索失败静默降级
- **文件索引状态可视化**：`GET /api/ai/index-status`（汇总 files/chunks/errors + 明细 500 条）；AI 面板头部新增数据库图标按钮，抽屉式展示（绿点=ok 红点=失败、路径/块数/错误悬浮提示，与历史会话抽屉互斥，可刷新）
- **AI 对话 token 消耗显示**：请求上游时携带 `stream_options.include_usage`（流式响应末尾携带 usage 分片），后端解析并**聚合 Agent 多轮**消耗后在 [DONE] 前以自定义 SSE 事件 `usage` 推给前端；assistant 气泡底部右对齐小字显示 `prompt 1.2K · completion 800 · 共 2.1K tokens`（>1000 缩写 K）。usage 随消息持久化到会话快照（历史回看保留）；上游网关不支持 include_usage 时分片缺失，不显示（无害降级）。PC 面板与移动端同步
- **混合检索（FTS5 关键词路 + RRF 融合）**：向量 KNN（语义路）之外增加 FTS5 trigram 全文检索（关键词路），双路召回（各 topK×4）经 Reciprocal Rank Fusion（`score = Σ 1/(60+rank)`）融合取 topK——**专有名词/函数名/错误码的精确匹配不再受向量距离阈值误杀**（阈值只作用于语义路候选，FTS 命中按 bm25 直接入围），两路同时命中的块显著加权；query <3 字符（trigram 无 gram）自然降级纯向量；FTS 失败降级纯向量。迁移 000015 建 `file_chunk_fts`（trigram 分词，中英文通用子串匹配；unicode61 对中文是整段单 token 不可用）+ 存量回填；写删路径事务内同步维护；mattn 驱动需 build tag `sqlite_fts5`（Makefile 全部构建入口统一携带）；ragclean --reset 同步清 FTS

### Fixed

- **`query_activity` 没进工具表，保存观察型任务报 `unknown tool "query_activity"`**：实现时只在 `aiactivity.go` 定义了 `activityTool()`，`aiTools` 里那次插入因锚点后多了空行而**静默失败**（`strings.replace` 未命中却未校验），导致工具从未注册；`aiToolByName` 查不到，`checkToolAllowWrite` 直接判未知工具。补注册 + 加回归测试 `TestQueryActivityRegistered`（断言工具在表里、且观察型 Definition 能过保存校验），避免同类静默失败再次发生
  - 教训：脚本化改代码后必须断言替换命中，不能只看构建通过——`query_activity` 的单测都是直接调 `execQueryActivity`，绕过了注册表，所以全绿也没发现

### Fixed

- **`run.json` 的步骤是转义字符串而不是结构化字段**：`jobRunFileRun.Steps` 原为 `string`，回填时直接塞了库里的 `steps_summary`（本身就是 JSON 文本），于是整段明细被二次转义成一个超长字符串，`output` 反而只剩「## 执行步骤」的骨架
  - 改为 `steps []slimStep`：每步只留 `id`/`uses`/`status`/`durationMs`/`attempt(s)`，`output`/`reasoning`/`log` 不重复进 `run.json`（明细在同目录 `steps.json`）
  - 执行结束时由 `writeRunArtifact` 用 `slimSteps(res.Steps)` 填充；`stepsSummary` 字段彻底移除
  - 存量 65 个 `run.json` 用 `scripts/normalize-run-json.py` 规范化：解析旧字符串 → 明细写 `steps.json` → `run.json` 换成骨架数组 → 旧 `output` 若是骨架则提升为该步真实正文（57 个转换、8 个本就无该字段、0 失败）
  - 校验：`TestRenderJobRunJSONStructure`（steps 是数组、无 `stepsSummary`、明细不重复）、`TestParseJobRunJSONToleratesLegacy`（旧文件仍可读）

### Changed

- **邮箱成为用户唯一键且必填**
  - 迁移 `000023_users_email_key`：现有邮箱统一小写去空格；空邮箱回填 `<name>@workbench.local`（本地 `admin` 已回填，可在设置里改）；建唯一索引 `idx_users_email`
  - `db.CheckEmail`：必填 + 格式校验（单个 `@`、域名含点、无空白），`NormalizeEmail` 统一小写；`ErrEmailRequired/ErrEmailInvalid/ErrEmailTaken`
  - `CreateUser` / `UpdateUserEmailByID` 强制校验并查重（`EmailTaken` 支持排除自己）；清空邮箱现在会被拒绝
  - 登录改为**只认邮箱**（`POST /api/login {email, password}`，大小写不敏感，不再需要 `orgId`）；`/api/set-password` 同样以邮箱定位账号，首次初始化新增 `email` 与可选 `name`（缺省取邮箱前缀）
  - `UpsertUser` 保留给种子/测试，内部派生 `<name>@seed.local`；生产初始化走新增的 `UpsertUserWithEmail`
  - 管理端：创建用户必填邮箱；改邮箱不能清空；冲突分别返回 `email already used`
  - 前端：登录表单改「邮箱」+ `type=email`；`authApi.login(email, password)`
  - 校验：`TestHandler_Login` / `TestHandler_LoginWithoutOrg` / `TestHandler_SetPassword_*` / `TestHandler_AdminCreateUser` / `TestHandler_AdminUpdateUser` 同步；删除已不可能出现的「无邮箱跳过邮件」用例

### Added

- **任务邮件抄送：直接在 users 表里选人**
  - `jobs.notify_json` 增加 `cc: [userID…]`（与 `email` 同结构），不新增关系表——抄送对象就是同组织的真实用户
  - 保存时校验：去重、排除本人、最多 10 人、必须同组织（`validateJobCC` + `db.CountOrgUsers`）
  - 投递时 `jobCCUsers` 解析：同组织 + 有邮箱才发；没邮箱的进审计 `cc.skipped`，不阻塞主收件人
  - 邮件：`schedule.UserNotifyEvent.CC` → `EmailNotifier.send(..., cc)`，逐个 `RCPT TO` + `Cc:` 头（仅定时任务结果邮件带，任务到期/提醒邮件仍只发本人）
  - 站内信：抄送对象各收一条 `抄送 · <任务名>` 的副本（`source=job_run`，可追溯）
  - 界面：`/jobs` 表单新增「邮件抄送」选择器（同组织用户，无邮箱的置灰），`PUT` 时随 `notify` 一起提交；用户目录接口 `GET /api/users/directory` 只回 id / 名字 / 是否有邮箱
  - 校验：`TestValidateJobCC`（同组织/本人/跨组织/超量）、`TestJobCCResolution`（有邮箱解析、无邮箱跳过）、`TestBuildMailCC`（Cc 头有无）、`TestCCInboxSubject`

- **任务定义的「能力别名」：`files` / `web_search` / `sandbox`**
  - 起因：MCP 工具名随部署变化（`mcp_exa-websearch_web_search_exa`、`mcp_tavily_*`），沙箱开关与否也影响 `run_code` 是否存在；模板里写死具体名字换机器就失效
  - `Server.expandToolAliases`：`files` → `read_file`/`write_file`/`search_files`/`list_dir`；`sandbox` → `run_code`（沙箱未启用则展开为空）；`web_search` → 所有 `mcp_*` 且名字含 `search` 的工具；其余名字原样保留（未知名仍由校验报 `unknown tool`）
  - 展开点：`validateAIJobDefinition`（工具白名单与 allowWrite）、`runLLMStep`（注入给模型的工具表）、`defHasWrite`（写副作用判定，别名含写工具时任务不自动重试）、`checkToolAllowWrite`（allowWrite 里的别名同样展开）
  - 观察型模板改用别名：`tools: [recall, query_activity, remember, files, web_search, sandbox]`、`allowWrite: [files, web_search, sandbox]`、`maxRounds: 8`；prompt 说明「需要外部信息用 web_search 核实、需要计算用 sandbox、结论要留档用 write_file」
  - 校验：`TestExpandToolAliases`（四类展开、不误带非检索 MCP、沙箱开关影响、去重与未知名保留）、`TestDefinitionWithToolAliases`（别名过校验、`files` 能授权 `write_file`、无 allowWrite 时拒绝）、`TestDefHasWriteWithAliases`（`files` 视为写）

### Changed

- **回退「过程数据文件化」：正文回到数据库，`/.agent` 目录不再使用**
  - 对话：重建 `ai_session_messages`（迁移 `000023`），从 `/.agent/sessions/*.json` 导回 **158 条消息**；`/api/ai/sessions` 回到「库里读正文、库里写正文」，文件写入与删除逻辑全部移除
  - 任务执行：`job_runs.output` 恢复写入与读取（4KB 截断），从 64 个 `run.json` 导回正文；不再写 `run.json` / `steps.json` / `job.json`
  - 编排明细：`pipeline_runs.steps` 恢复完整步骤（从 `steps.json` 导回 1 条，其余 37 条本就是全量），删除 `payload_path` 与读取合并逻辑
  - 记忆：回到 `job_state`（`update_state` 工具 + 执行前注入），观察型模板改回 `query_activity` + `update_state`，去掉 `read_file` / `write_file` 与 `context.memory`
  - 站内信落点回到 `/jobs?id=N`，回复不再带记忆文件；RAG 恢复「隐藏目录一律跳过」，去掉 `.agent` 例外与 `/runs/` 载荷判断
  - 删除的模块：`agentdir.go`、`aisession_files.go`、`aisession_store.go`、`aijob_artifacts.go`、`jobrun_file.go`、`pipeline_payload.go`、`session_sync.go` 及对应测试；`-sync-sessions` / `-sync-job-runs` 开关一并移除
  - 库结构：`jobs` / `job_runs` / `pipeline_runs` / `ai_sessions` 删掉 `file_id`、`artifact_path`、`payload_path`；`schema_migrations` 回到 23
  - 磁盘：`preview/cm/.agent`、`preview/cm/yiiewang/.agent` 已删除（共 4.3 MB / 141 个文件），数据先导回库再删
  - 校验：`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 与 `pnpm build` 全绿；抽查会话 12 个、消息 158 条、任务执行正文 64 条、编排 92 条均在库

- **`.agent` 目录完整重构：按对象组织 + 统一 12 位 file_id**
  - 结构：`jobs/<jobFileID>/{job.json, memory.md, runs/<runFileID>/{run.json, steps.json}}`、`pipelines/<fileID>.json`（仅独立编排）、`sessions/<fileID>.json`；一次执行的“结果 + 每步明细”进同一目录，不再分居 `jobs/` 与 `pipelines/` 两棵树
  - id 统一：`jobs` / `job_runs` / `pipeline_runs` 各加 `file_id`（迁移 `000025`，12 位 base32，`file_id <> ''` 的部分唯一索引）；会话 16 位统一成 12 位；主键不变（整数/UUID 仍是内部键，只用于文件名的是 `file_id`）
  - 域：个人任务 `<org>/<user>/.agent`、公共任务 `<org>/.agent`（取消 `_global`）；任务已删的孤儿执行落 `jobs/_orphan/<runFileID>/`
  - 新增 `job.json`（定义快照，执行后刷新，标注“以库为准”）与 `.agent/README.md`（首次写入时生成的一次性自述）
  - 执行结束写 `run.json`；编排过程写 `runs/<runFileID>/steps.json`（任务内）/ `pipelines/<fileID>.json`（独立编排）；读取仍走库里的 `artifact_path` / `payload_path`
  - 数据搬迁一次性完成：`scripts/migrate-agent-layout.py`、`scripts/migrate-run-artifacts.py`；本地 `moved=55/pruned=4` + `moved=12/skipped=46`，最终 65 个 `run.json`、10 个会话、6 个 `job.json`，`_global` 已删除
  - 顺带修正公共任务数据：`jobs.org_id = 0`（每日工作总结）改为所属机构，否则产物无处归属
  - 校验：`TestAgentLayout`（路径与 12 位命名）、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`、`TestJobRunArtifactWriteAndHydrate` / `TestJobRunArtifactGlobalRoot`（机构域读取）；`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 全绿

- **决策记录：观察型任务不预置**（2026-12-08）：明确由用户在 `/jobs` 点「模板 → 观察型」创建，服务端不在启动时幂等建任务。理由：创建即授权；启动预置会在未同意前消耗 token，且删除后会被重建。已写入 `docs/09` §7 判据第 4 条。本轮无代码改动

### Fixed

- **`run.json` 的步骤是转义字符串而不是结构化字段**：`jobRunFileRun.Steps` 原为 `string`，回填时直接塞了库里的 `steps_summary`（本身就是 JSON 文本），于是整段明细被二次转义成一个超长字符串，`output` 反而只剩「## 执行步骤」的骨架
  - 改为 `steps []slimStep`：每步只留 `id`/`uses`/`status`/`durationMs`/`attempt(s)`，`output`/`reasoning`/`log` 不重复进 `run.json`（明细在同目录 `steps.json`）
  - 执行结束时由 `writeRunArtifact` 用 `slimSteps(res.Steps)` 填充；`stepsSummary` 字段彻底移除
  - 存量 65 个 `run.json` 用 `scripts/normalize-run-json.py` 规范化：解析旧字符串 → 明细写 `steps.json` → `run.json` 换成骨架数组 → 旧 `output` 若是骨架则提升为该步真实正文（57 个转换、8 个本就无该字段、0 失败）
  - 校验：`TestRenderJobRunJSONStructure`（steps 是数组、无 `stepsSummary`、明细不重复）、`TestParseJobRunJSONToleratesLegacy`（旧文件仍可读）

### Changed

- **邮箱成为用户唯一键且必填**
  - 迁移 `000023_users_email_key`：现有邮箱统一小写去空格；空邮箱回填 `<name>@workbench.local`（本地 `admin` 已回填，可在设置里改）；建唯一索引 `idx_users_email`
  - `db.CheckEmail`：必填 + 格式校验（单个 `@`、域名含点、无空白），`NormalizeEmail` 统一小写；`ErrEmailRequired/ErrEmailInvalid/ErrEmailTaken`
  - `CreateUser` / `UpdateUserEmailByID` 强制校验并查重（`EmailTaken` 支持排除自己）；清空邮箱现在会被拒绝
  - 登录改为**只认邮箱**（`POST /api/login {email, password}`，大小写不敏感，不再需要 `orgId`）；`/api/set-password` 同样以邮箱定位账号，首次初始化新增 `email` 与可选 `name`（缺省取邮箱前缀）
  - `UpsertUser` 保留给种子/测试，内部派生 `<name>@seed.local`；生产初始化走新增的 `UpsertUserWithEmail`
  - 管理端：创建用户必填邮箱；改邮箱不能清空；冲突分别返回 `email already used`
  - 前端：登录表单改「邮箱」+ `type=email`；`authApi.login(email, password)`
  - 校验：`TestHandler_Login` / `TestHandler_LoginWithoutOrg` / `TestHandler_SetPassword_*` / `TestHandler_AdminCreateUser` / `TestHandler_AdminUpdateUser` 同步；删除已不可能出现的「无邮箱跳过邮件」用例

### Added

- **任务邮件抄送：直接在 users 表里选人**
  - `jobs.notify_json` 增加 `cc: [userID…]`（与 `email` 同结构），不新增关系表——抄送对象就是同组织的真实用户
  - 保存时校验：去重、排除本人、最多 10 人、必须同组织（`validateJobCC` + `db.CountOrgUsers`）
  - 投递时 `jobCCUsers` 解析：同组织 + 有邮箱才发；没邮箱的进审计 `cc.skipped`，不阻塞主收件人
  - 邮件：`schedule.UserNotifyEvent.CC` → `EmailNotifier.send(..., cc)`，逐个 `RCPT TO` + `Cc:` 头（仅定时任务结果邮件带，任务到期/提醒邮件仍只发本人）
  - 站内信：抄送对象各收一条 `抄送 · <任务名>` 的副本（`source=job_run`，可追溯）
  - 界面：`/jobs` 表单新增「邮件抄送」选择器（同组织用户，无邮箱的置灰），`PUT` 时随 `notify` 一起提交；用户目录接口 `GET /api/users/directory` 只回 id / 名字 / 是否有邮箱
  - 校验：`TestValidateJobCC`（同组织/本人/跨组织/超量）、`TestJobCCResolution`（有邮箱解析、无邮箱跳过）、`TestBuildMailCC`（Cc 头有无）、`TestCCInboxSubject`

- **任务定义的「能力别名」：`files` / `web_search` / `sandbox`**
  - 起因：MCP 工具名随部署变化（`mcp_exa-websearch_web_search_exa`、`mcp_tavily_*`），沙箱开关与否也影响 `run_code` 是否存在；模板里写死具体名字换机器就失效
  - `Server.expandToolAliases`：`files` → `read_file`/`write_file`/`search_files`/`list_dir`；`sandbox` → `run_code`（沙箱未启用则展开为空）；`web_search` → 所有 `mcp_*` 且名字含 `search` 的工具；其余名字原样保留（未知名仍由校验报 `unknown tool`）
  - 展开点：`validateAIJobDefinition`（工具白名单与 allowWrite）、`runLLMStep`（注入给模型的工具表）、`defHasWrite`（写副作用判定，别名含写工具时任务不自动重试）、`checkToolAllowWrite`（allowWrite 里的别名同样展开）
  - 观察型模板改用别名：`tools: [recall, query_activity, remember, files, web_search, sandbox]`、`allowWrite: [files, web_search, sandbox]`、`maxRounds: 8`；prompt 说明「需要外部信息用 web_search 核实、需要计算用 sandbox、结论要留档用 write_file」
  - 校验：`TestExpandToolAliases`（四类展开、不误带非检索 MCP、沙箱开关影响、去重与未知名保留）、`TestDefinitionWithToolAliases`（别名过校验、`files` 能授权 `write_file`、无 allowWrite 时拒绝）、`TestDefHasWriteWithAliases`（`files` 视为写）

### Changed

- **回退「过程数据文件化」：正文回到数据库，`/.agent` 目录不再使用**
  - 对话：重建 `ai_session_messages`（迁移 `000023`），从 `/.agent/sessions/*.json` 导回 **158 条消息**；`/api/ai/sessions` 回到「库里读正文、库里写正文」，文件写入与删除逻辑全部移除
  - 任务执行：`job_runs.output` 恢复写入与读取（4KB 截断），从 64 个 `run.json` 导回正文；不再写 `run.json` / `steps.json` / `job.json`
  - 编排明细：`pipeline_runs.steps` 恢复完整步骤（从 `steps.json` 导回 1 条，其余 37 条本就是全量），删除 `payload_path` 与读取合并逻辑
  - 记忆：回到 `job_state`（`update_state` 工具 + 执行前注入），观察型模板改回 `query_activity` + `update_state`，去掉 `read_file` / `write_file` 与 `context.memory`
  - 站内信落点回到 `/jobs?id=N`，回复不再带记忆文件；RAG 恢复「隐藏目录一律跳过」，去掉 `.agent` 例外与 `/runs/` 载荷判断
  - 删除的模块：`agentdir.go`、`aisession_files.go`、`aisession_store.go`、`aijob_artifacts.go`、`jobrun_file.go`、`pipeline_payload.go`、`session_sync.go` 及对应测试；`-sync-sessions` / `-sync-job-runs` 开关一并移除
  - 库结构：`jobs` / `job_runs` / `pipeline_runs` / `ai_sessions` 删掉 `file_id`、`artifact_path`、`payload_path`；`schema_migrations` 回到 23
  - 磁盘：`preview/cm/.agent`、`preview/cm/yiiewang/.agent` 已删除（共 4.3 MB / 141 个文件），数据先导回库再删
  - 校验：`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 与 `pnpm build` 全绿；抽查会话 12 个、消息 158 条、任务执行正文 64 条、编排 92 条均在库

- **`.agent` 目录完整重构：按对象组织 + 统一 12 位 file_id**
  - 结构：`jobs/<jobFileID>/{job.json, memory.md, runs/<runFileID>/{run.json, steps.json}}`、`pipelines/<fileID>.json`（仅独立编排）、`sessions/<fileID>.json`；一次执行的“结果 + 每步明细”进同一目录，不再分居 `jobs/` 与 `pipelines/` 两棵树
  - id 统一：`jobs` / `job_runs` / `pipeline_runs` 各加 `file_id`（迁移 `000025`，12 位 base32，`file_id <> ''` 的部分唯一索引）；会话 16 位统一成 12 位；主键不变（整数/UUID 仍是内部键，只用于文件名的是 `file_id`）
  - 域：个人任务 `<org>/<user>/.agent`、公共任务 `<org>/.agent`（取消 `_global`）；任务已删的孤儿执行落 `jobs/_orphan/<runFileID>/`
  - 新增 `job.json`（定义快照，执行后刷新，标注“以库为准”）与 `.agent/README.md`（首次写入时生成的一次性自述）
  - 执行结束写 `run.json`；编排过程写 `runs/<runFileID>/steps.json`（任务内）/ `pipelines/<fileID>.json`（独立编排）；读取仍走库里的 `artifact_path` / `payload_path`
  - 数据搬迁一次性完成：`scripts/migrate-agent-layout.py`、`scripts/migrate-run-artifacts.py`；本地 `moved=55/pruned=4` + `moved=12/skipped=46`，最终 65 个 `run.json`、10 个会话、6 个 `job.json`，`_global` 已删除
  - 顺带修正公共任务数据：`jobs.org_id = 0`（每日工作总结）改为所属机构，否则产物无处归属
  - 校验：`TestAgentLayout`（路径与 12 位命名）、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`、`TestJobRunArtifactWriteAndHydrate` / `TestJobRunArtifactGlobalRoot`（机构域读取）；`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 全绿

- **会话正文不再入库：文件成为唯一事实来源（不做兼容）**
  - 迁移 `000022_drop_session_messages` 删除 `ai_session_messages`；`ai_sessions` 只留 `title`/`file_id`/时间/`summary`/`summary_upto`
  - 消息读写迁到 `server/aisession_store.go`：`PUT /messages` 在文件上做增量（按 `clientMsgId` 覆盖/追加、`truncateAfter` 截断、锚点不存在回 404），写完再刷 `updated_at`；`GET` 详情从文件读正文
  - 列表与压缩摘要仍走库（小字段）；活动查询 `chats` 改为「按 `updated_at` 收窄会话 → 读文件里的 user 消息」
  - `DeleteAISession` 只删元数据，文件由 `removeSessionFile` 删；`CreateAISession` 返回 `(id, fileId)`
  - 修一个越权写风险：`userRootByOwner` 在属主被删除（`GetUserNames` 返回空名）时不再退化成 `preview/<org>/`，回填时按「跳过」计数
  - 存量已于本地库执行：`sessions: total=11 written=9 skipped=2 failed=0`（2 个属主已删除）；顺带清掉误写到 `preview/cm/.agent` 的 2 个文件与 1 个孤儿文件
  - 校验：`TestAISessionCRUD`/`TestAISessionSummaryAndTouch`（元数据与 touch 语义）、`TestApplyMessageUpsert`（追加/覆盖/截断/锚点未命中/不改入参）、`TestHandler_AISessionMessages`（接口层往返与 404）、`TestSessionFileLifecycle`、`TestBackfillSessionFiles`

- **存量会话回填 + 维护开关 `-sync-sessions`**
  - `./workbench -sync-sessions`：只做回填，不启动 HTTP/调度，打印 `total/written/skipped/failed`；实现为 `server.BackfillSessionFiles`（复用 `syncSessionFile`，幂等，重复执行只覆盖不新增）
  - 新增 `db.ListAISessionRefs`（跨用户取会话定位信息）与 `syncSessionFile`（返回相对路径，接口与回填共用）
  - 已在本地库执行：11 个会话 → `/.agent/sessions/<fileId>.json`（43KB–435KB），`fileId` 由迁移 `000021` 回填
  - 校验：`TestBackfillSessionFiles`（全量写入、文件数与后缀、二次执行幂等）

- **会话文件改用短 ID 命名（不再用标题）**
  - 迁移 `000021_session_file_id`：`ai_sessions.file_id`（存量用 `randomblob(8)` 回填并建唯一索引）；新会话由 `newSessionFileID()` 生成 12 位小写 base32（字符集去掉 `l/o/0/1`，60 bit 熵）
  - 文件路径 `/.agent/sessions/<fileId>.json`；标题继续留在 JSON 的 `name` 里，随时可改而不影响文件名；`fileId` 同时下发到接口与文件内容
  - 早期按标题命名的 `<id>-<slug>.md` / `.json` 在下次写入时清理
  - 校验：`TestNewSessionFileID`（定长、字符集、千次不重复）、`TestSessionDataPath`（用 fileId、缺失退化为数字 id）、`TestSessionFileLifecycle` 同步更新

- **过程数据根目录改名并隐藏：`/.agent/`（原 `/workbench/`）**
  - 名字与仓库/产品重名容易混淆，改为点号开头；命中 `server.hidden: [".*"]` 默认不出现在文件树
  - `/api/tree` 新增 `showHidden=1`；侧栏头部加「眼睛」按钮切换，偏好存 `localStorage['wb-show-hidden']`，切换后整树重载（`treeStore.reset()` 后重读根）
  - 开关状态可见化：按钮加激活态（`.icon-btn.active`，紫色描边）、`aria-pressed`、title 标注当前状态；切换后 toast 反馈，且当 `/.agent` 尚未生成时提示「还没有内容，跑一次任务或发一条消息后出现」——避免"点了没反应"的误判
  - 目录结构：`jobs/<id>-<slug>/{memory.md,runs/<runId>/output.md}`、`pipelines/<runId>/steps.json`、`sessions/<id>-<slug>.md`、`skills/`（预留）
  - **对话写入文件（不再是"预留导出"）**：会话消息保存成功后覆盖写 `/.agent/sessions/<id>-<slug>.json`，压缩后同步更新，删除会话时一并删文件；库仍是唯一事实来源，文件是镜像
  - **格式为 JSON 而非 Markdown**：`{schema:"workbench.conversation", schemaVersion:1, exportedAt, data:{conversation:{id,name,createdAt,lastMessageAt,summary,summaryUpto,messageCount,messages[]}}}`；`messages[]` 保留 `role` / `content` / `clientMsgId` / `createdAt` / `extras`（工具调用、引用文件等），比 Markdown 保真且可被程序再消费（导出、迁移、切片）。消息读取补 `createdAt`；旧版 `.md` 镜像在下次写入时自动清理
  - 索引与感知口径：`memory.md` 与 `sessions/*.json` 进 RAG；`pipelines/**` 与 `**/runs/**` 跳过；`query_activity(files)` 额外跳过会话镜像（每条消息都在变，不算「动静」）
  - 修一个隐藏目录带来的回归：RAG 遍历原本跳过所有点号目录，会让 `/.agent` 里的记忆与对话永不进索引；抽出 `shouldSkipEntry` 对 `.agent` 开例外（其它点号目录仍跳过），并补 `TestShouldSkipEntry` / `TestProcessPayloadPath`
  - 校验：`TestRenderSessionMarkdown`（标题/摘要/角色映射/空消息跳过）、`TestSessionDataPath`、`TestSessionMarkdownLifecycle`（落盘内容与删除）；`TestWorkbenchLayout` 等路径断言同步到 `/.agent`

- **用户工作区目录规范：过程数据统一收敛到 `/workbench/`**
  - 布局：`/workbench/jobs/<id>-<slug>/memory.md`、`.../runs/<runId>/output.md`、`/workbench/pipelines/<runId>/steps.json`，`sessions/` 与 `skills/` 预留
  - 记忆路径改由系统生成（`context_json.memory` 可覆盖），执行前注入 prompt；模板不再写死 `/memory/...`（该目录是用户自己的笔记，已有真实内容，不混入系统数据）
  - RAG 跳过载荷子树（`pipelines/**`、`**/runs/**`），`memory.md` 照常索引；`query_activity(files)` 同样跳过，避免执行明细淹没真实改动
  - 新增 `workbench_dir.go`（路径构造 + `isProcessDataPath` / `isProcessPayloadPath`）；旧路径函数删除
  - 校验：`TestWorkbenchLayout`、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`，并更新受影响的产物路径测试

- **编排运行明细外置（P1 收尾）**：`pipeline_runs.steps` 只留摘要，`output` / `reasoning` / `log` 写文件
  - 迁移 `000020_pipeline_payload_path` 加 `payload_path`；落库闭包改为「摘要 JSON + `/runs/_pipeline/<runId>/steps.json`（8MB 上限）」
  - 读侧 `hydratePipelineRun`：详情与 SSE 首帧按 `payload_path` 合并明细回来；文件缺失/损坏时退回摘要，不报错——前端结构不变，无需改动
  - 收益：列表与轮询不再搬运大字段；单步日志可在文件浏览器里直接看、RAG 可索引
  - 校验：`TestSlimSteps`（摘要不含 output/reasoning/log、保留 id/status/耗时）、`TestPipelinePayloadRoundtrip`（落盘→合并→删文件后退回摘要）

- **写入能力抽出共用层 `fsWriteUnder`，AI 工具与任务执行共用同一套路径规则**
  - `pathfs.go` 把 `resolveUserPathSafe` / `ensureUserDir` 拆出以 root 为参数的 `resolvePathUnder` / `ensureDirUnder`（iris 版变成薄壳），新增 `fsx.go` 的 `fsWriteUnder(root, path, content, maxBytes)`：路径归一 → 逐级建目录（每层校验真实路径在根内）→ 写文件，返回 `{Path, Bytes, Overwritten}`
  - `write_file` 改为调用它，行为不变（256KB 上限、错误文案、`overwritten` 标记、RAG 索引钩子都保持；`gofmt`+全量测试通过即验证）
  - 任务执行产物落盘：`/runs/<jobID>-<slug>/<runId>/output.md`，上限 512KB；空跑（`SKIP`）与空输出不写；写失败只记日志，不影响任务成败；落盘路径进 `job.run.finish` 审计的 `artifact` 字段
  - `artifactSlug` 只保留字母数字/中文/`-_`，截断 24 字符，空名退化为 `job-<id>`
  - 校验：`TestFsWriteUnder`（多级建目录、归一、覆盖标记、上限、非法名、穿越拒绝）、`TestRunArtifactPath`、`TestWriteRunArtifact`（落盘内容、空跑/空输出不写）

- **「回复」把记忆文件挂进对话（第 3 步，闭环）**
  - `POST /api/inbox/{id}/reply` 新增返回 `memoryPath`：从消息 `link`（`/file#/<编码路径>`）反解，只认这一种形态，其它返回空
  - 前端回复时把该路径塞进 `workbench:ai-prefill` 的 `files`；`AiChat` 收到后并入 `pendingCtxFiles`（去重），用户直接提问即可让模型读到任务写的那份记忆
  - 对话侧写回沿用现有 `write_file`（需审批）；任务下一轮 `read_file` 读到的就是改过的内容——**改记忆 = 给 agent 下指令**
  - 校验：`TestMemoryPathFromLink`（编码/未编码/空/坏转义/非文件落点）、既有 `TestInboxReply` 与 `TestJobInboxLink` 保持通过

- **站内信落点指向记忆文件（第 2 步）**
  - 任务 `context_json.memory` 存记忆文件路径；有值时站内信 `link` 直接打开该文件（`/file#/<url 编码路径>`），正文末尾补一行「记忆：/memory/xxx.md（本轮结论已写入，点标题可直接打开）」
  - 无记忆文件的任务仍回 `/jobs?id=N`；空跑（`SKIP`）不投递也不改落点
  - hash 构造与前端 `getHashPath()` 对齐：`#/` 自带一个前导斜杠，所以编码前先去掉路径首 `/`，`decodeURIComponent` 后正好是绝对路径（否则会变成 `//memory/...`）
  - 观察型模板预填 `memoryPath=/memory/daily-observe.md`，随表单回落 `context.memory`
  - 校验：`TestJobMemoryPath`（解析容错）、`TestJobInboxLink`（无记忆回任务详情、有记忆可逆编解码、前导斜杠不重复）

- **任务记忆改为文件承载（`/memory/*.md`），DB 只留控制字段**
  - 观察型模板改造：cron `0 */2 * * *`、`tools: [read_file, query_activity, write_file]`、`allowWrite: [write_file]`、记忆文件 `/memory/daily-observe.md`；prompt 规定「先读记忆 → 查动静 → 无新结论输出 SKIP 且不写文件 → 有结论则追加记忆并输出 ≤4 行」
  - 理由：文件已有沙箱/浏览器/RAG/对话引用，「人改文件 = 给 agent 下指令」；`job_state` 只保留 `status`/`iteration`/`meta`（游标、配额），因为调度正确性不能交给模型写文件
  - 引导卡与模板说明同步（每 2 小时、记忆文件路径、除记忆外不写）
  - 校验：`TestObserveTemplateDefinition`（三工具在表内、Definition 可过保存校验、未知工具在保存期被拒）；`go test -tags sqlite_fts5 ./...` 与 `pnpm build` 通过

- **`/jobs` 观察任务引导（能力铺路，不替用户决定）**
  - 列表顶部出现一条引导卡，条件：当前没有任何任务的 Definition 把 `query_activity` 当工具、且未被手动忽略、且没在搜索
  - 卡片说明「让我每天读一遍最近的动静，只在有结论时发站内信；预算 3 条/天、夜间不打扰」，两个动作：`暂时不用`（写 `localStorage['wb-observer-hint']=1`，之后不再出现）/ `创建观察任务`
  - 「创建观察任务」跳 `?id=new&tpl=observe`，新建表单直接套用「观察型」模板（不新增页面、不预置任务）；保存后 URL 的 `tpl` 参数被清掉
  - 模板 prompt 改为管家口吻（同事发消息式：一句结论、不寒暄、不列长清单），仍保留 `SKIP` 契约
  - 校验：`pnpm build` 通过；检测条件走 `definition.steps[].with.tools` 结构判定，不依赖任务名

- **任务完成时间 + 日历按完成日收窄**（已完成的任务不再铺到原定截止日）
  - 新增列 `tasks.completed_at`（迁移 `000019_task_completed_at`）：`status` 迁到 `done` 时写一次，已完成任务再保存其它字段**不刷新**，迁出 `done` 清空；存量的已完成任务按 `updated_at` 近似回填
  - `TaskItem.CompletedAt` 随列表/详情下发（`completedAt`）；`AddTask` 直接建成 done 也会带时间
  - 前端 `taskSpanEnd(t)`：已完成且有完成时间 → 结束日取 `min(due, 完成日)`；无 `due` → 收到完成日；完成日晚于截止 → 仍按 `due`；缺完成时间/未完成 → 原逻辑不变
  - 日历的 5 处跨度计算（周甘特取数、轨道打包排序、甘特条宽度、覆盖日期、时间轴裁剪）统一改走该函数
  - 校验：`TestTaskCompletedAt`（写入 / 重复保存不刷新 / 迁出清空 / 直接建成 done）；`taskSpanEnd` 用 5 组样例验证（含「完成早于截止」「无 due」「完成晚于截止」「缺完成时间」）
  - 说明：`updated_at` 在改标题、调优先级、拖排序时都会变，所以不能顶替完成时间

- **原型合并页 `frontend/prototype/index.html`**：把 10 份独立原型（桌面深/浅、移动三套、Todo 月视图/看板/日历、编辑弹窗两份）合成一页，顶部导航跳转
  - 各原型样式按作用域重命名（`.p1` … `.p10`），`:root` 令牌、`body` 复位、`*` 重置都收敛在各自作用域内，互不覆盖
  - 合并前做了三处等价改写：`position: fixed` → `absolute`（浮层/弹窗不再盖住整页）、`min-height:100vh` → `0`、`id` 加 `pN-` 前缀并同步 `url(#…)` / `href="#…"` / `for="…"`（跨节不会再撞 `uid`、`ringGrad` 这类同名 id）
  - 原文件全部保留，可单独打开对照；合并页只做展示，不替代源文件
  - 校验：headless Chrome 逐节渲染（深色桌面、浅色桌面、移动端、编辑弹窗），确认样式不串味、弹层不溢出；`grep` 确认合并页无重复 id

- **RAG 引用卡片（编号引用 + 行级定位跳转）**：AI 回答基于检索片段作答时，底部展示可折叠的"引用来源"列表——每条含编号、文件路径（可点击）、起始行号、命中的原文片段（引用了哪句话直接可见，不依赖模型转述）：
  - **编号引用制**：注入 prompt 的片段按 `[1]…[n]` 编号，要求模型以 `[n]` 标注结论出处（比让模型复述路径稳定）；命中数据经 SSE 自定义事件 `rag_hits` 一次性推给前端，挂在当前回答上
  - **行号链路**：迁移 000014 `file_chunks` 加 `start_line` 列；chunker 切分时记录每块原文起始行（1-based，重叠块锚定新正文）；**行号定位是粘性的**——文件内容异步加载完成前到达的定位请求会保留重试
  - **跳转**：点击路径 → PC 端 `#/路径#L12` hash（`useIndexApp` 新增 `route.hash` 活页 watcher，顺带修复 markdown 内链在已打开页面不生效的问题）→ 展开目录树 + 打开 tab + `CodePreview` 滚动到目标行居中并闪烁高亮（自动展开覆盖该行的折叠区；超大文件降级时仅打开）；移动端走 `/m/file?path=&line=` query
  - 前端新组件 `RagCitations`（PC 面板与移动端共用）；`ChatMessage` 类型加 `ragHits` 字段（会话历史快照一并持久化）
- **RAG 文件语义检索**（`ai.embedding` 配置段启用；迁移 000013）：AI 对话自动检索用户个人文件——提问时以最新一条 user 消息做向量检索，命中片段以独立 system 消息注入上下文（含来源路径，模型按相关性取舍，与前端"引用文件"机制并存），全程零手动 `@` 引用：
  - **向量基建**：SQLite 驱动从 modernc（纯 Go）换 mattn/go-sqlite3（cgo）+ sqlite-vec v0.1.6 静态扩展（源码 vendor 于 `internal/sqlitevec/`，配套 sqlite3.h 复制自 mattn 的 sqlite3-binding.h，与实际链接的 sqlite 版本严格一致，升级 mattn 后 `make sync-vec-headers` 刷新）；vec0 虚拟表按 org:user 分区（partition key），KNN 查询只扫本人分区（无跨用户泄漏）；构建需 `CGO_ENABLED=1`（Makefile 已内建），交叉编译走既有 xgo 流程
  - **索引链路**（`internal/rag`）：文本类扩展名白名单（md/txt/json/yaml/go/py 等，≤2MB）→ SHA-256 整文件幂等判重（内容未变零 embed 成本）→ 按空行段落边界切分（目标 ~800 字 + 相邻块 100 字重叠，超长段按句末标点硬切）→ OpenAI 兼容 `/embeddings` 批量向量化（`dimensions` 参数下发 Matryoshka 降维，批 16 条）→ 替换式事务写表（`file_chunks` 存原文 + `file_chunk_vec` 存向量 + `file_index_state` 存状态）
  - **写钩子自动索引**：上传（编辑器保存统一走 /api/upload）、AI `write_file`、删除/重命名/移动（fsops，含目录前缀递归）三处钩子维护索引；写钩子异步执行不阻塞主流程；embedding 失败记 error 状态行，下次钩子或全量重建时重试；非文本/超限文件若已有索引自动清理（文件被替换场景）
  - **检索与重建**：对话前置检索 top-5，8s 超时静默降级（对话可用性优先于检索完整性）；`POST /api/ai/reindex` 手动全量重建（幂等，hash 未变跳过；同用户并发触发 409）
  - **配置**：`ai.embedding.{base_url, api_key, model, dim}` 独立于聊天网关（Qwen3-Embedding-8B 原生 4096 维，默认降 1024——精度损失很小，存储与 KNN 扫描量降 1/4）；dim 与库中记录不一致时自动 DROP 向量表并作废全部索引状态（等全量重建）；环境变量 `AI_EMBEDDING_BASE_URL / AI_EMBEDDING_API_KEY / AI_EMBEDDING_MODEL / AI_EMBEDDING_DIM` 同名覆盖

### Removed

- **清理废弃代码**（重构后留下的零引用实现与一次性脚本）
  - `db.MarkAIJobRun`：旧版执行历史包装，零调用（`MarkAIJobRunDetail` 才是入口）
  - `jobs.kind` 列 + `AIJobSpec.Kind`：从未读写的死字段；迁移 `000026_drop_jobs_kind` 用「重建表 + 改名」删除（兼容 SQLite < 3.35），重建时补回 `idx_jobs_owner` 与 `idx_jobs_file_id`
  - 一次性数据迁移脚本 `scripts/migrate-agent-layout.py`、`migrate-run-artifacts.py`、`normalize-run-json.py`：目标布局已不存在，且都已执行完毕（迁移过程记在本文件与 `docs/03` 里）
  - 前端零引用导出：`api/scheduleTriggers.ts`（整文件删除）、`listPipelineRuns`、`listAIRuns`、`fetchUserInfo`、`setPassword`、`restoreAuth`、`STORAGE_KEY_SHARE_PWD`、`base64ToText`、`escapeAttr`、`isPopstateNavigating`、`weekdayDateOf`
  - 校验：`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 全绿；`pnpm build` 全绿（TS 严格模式会直接报未使用 import，删完顺手清了一个）

- **访问统计（visit_logs）**（迁移 000012 drop 表）：移除 `GET /api/stats` 接口与每请求的 visit_logs INSERT（无谓写放大）；文本访问日志（access log 文件）保留。历史统计数据随表删除，需要时可经 down 迁移恢复表结构重新启用
- **移除 `docs/archive/` 归档目录**：`rbac-design.md`、`migration-strategy.md` 两份 2026-08-21 历史设计稿与 `email-template-preview.html` 邮件模板预览不再随仓库分发；设计稿结论早已被现行实现取代（mattn + cgo + sqlite-vec、`user_org_feature`、golang-migrate 版本化迁移），历史背景以根 `CHANGELOG.md` 与 `docs/README.md` §4 更新记录为准：
  - `docs/README.md`：删除 A1–A3 编号、目录树与导航表 / 状态表中的归档条目、事实优先级里的 `archive/` 及 §5.6 归档规则；§4 历史行按「不删历史行」保留并加注；D14 关闭，D19 收敛为代码注释里的旧路径引用
  - `docs/03-design.md`：开头的归档设计稿说明改为「已从 `docs/` 移除」，不再指向不存在的文件；根 `README.md` 原本就没有 `archive/` 引用
  - `internal/notify/email_template.go` 注释仍写 `docs/email-template-preview.html`（本就指向重命名前的旧路径），登记为 D19 待修正，本次不改代码；`CHANGELOG.md` 历史条目按「不删历史行」保留

### Fixed

- **`query_activity` 没进工具表，保存观察型任务报 `unknown tool "query_activity"`**：实现时只在 `aiactivity.go` 定义了 `activityTool()`，`aiTools` 里那次插入因锚点后多了空行而**静默失败**（`strings.replace` 未命中却未校验），导致工具从未注册；`aiToolByName` 查不到，`checkToolAllowWrite` 直接判未知工具。补注册 + 加回归测试 `TestQueryActivityRegistered`（断言工具在表里、且观察型 Definition 能过保存校验），避免同类静默失败再次发生
  - 教训：脚本化改代码后必须断言替换命中，不能只看构建通过——`query_activity` 的单测都是直接调 `execQueryActivity`，绕过了注册表，所以全绿也没发现

### Fixed

- **`run.json` 的步骤是转义字符串而不是结构化字段**：`jobRunFileRun.Steps` 原为 `string`，回填时直接塞了库里的 `steps_summary`（本身就是 JSON 文本），于是整段明细被二次转义成一个超长字符串，`output` 反而只剩「## 执行步骤」的骨架
  - 改为 `steps []slimStep`：每步只留 `id`/`uses`/`status`/`durationMs`/`attempt(s)`，`output`/`reasoning`/`log` 不重复进 `run.json`（明细在同目录 `steps.json`）
  - 执行结束时由 `writeRunArtifact` 用 `slimSteps(res.Steps)` 填充；`stepsSummary` 字段彻底移除
  - 存量 65 个 `run.json` 用 `scripts/normalize-run-json.py` 规范化：解析旧字符串 → 明细写 `steps.json` → `run.json` 换成骨架数组 → 旧 `output` 若是骨架则提升为该步真实正文（57 个转换、8 个本就无该字段、0 失败）
  - 校验：`TestRenderJobRunJSONStructure`（steps 是数组、无 `stepsSummary`、明细不重复）、`TestParseJobRunJSONToleratesLegacy`（旧文件仍可读）

### Changed

- **邮箱成为用户唯一键且必填**
  - 迁移 `000023_users_email_key`：现有邮箱统一小写去空格；空邮箱回填 `<name>@workbench.local`（本地 `admin` 已回填，可在设置里改）；建唯一索引 `idx_users_email`
  - `db.CheckEmail`：必填 + 格式校验（单个 `@`、域名含点、无空白），`NormalizeEmail` 统一小写；`ErrEmailRequired/ErrEmailInvalid/ErrEmailTaken`
  - `CreateUser` / `UpdateUserEmailByID` 强制校验并查重（`EmailTaken` 支持排除自己）；清空邮箱现在会被拒绝
  - 登录改为**只认邮箱**（`POST /api/login {email, password}`，大小写不敏感，不再需要 `orgId`）；`/api/set-password` 同样以邮箱定位账号，首次初始化新增 `email` 与可选 `name`（缺省取邮箱前缀）
  - `UpsertUser` 保留给种子/测试，内部派生 `<name>@seed.local`；生产初始化走新增的 `UpsertUserWithEmail`
  - 管理端：创建用户必填邮箱；改邮箱不能清空；冲突分别返回 `email already used`
  - 前端：登录表单改「邮箱」+ `type=email`；`authApi.login(email, password)`
  - 校验：`TestHandler_Login` / `TestHandler_LoginWithoutOrg` / `TestHandler_SetPassword_*` / `TestHandler_AdminCreateUser` / `TestHandler_AdminUpdateUser` 同步；删除已不可能出现的「无邮箱跳过邮件」用例

### Added

- **任务邮件抄送：直接在 users 表里选人**
  - `jobs.notify_json` 增加 `cc: [userID…]`（与 `email` 同结构），不新增关系表——抄送对象就是同组织的真实用户
  - 保存时校验：去重、排除本人、最多 10 人、必须同组织（`validateJobCC` + `db.CountOrgUsers`）
  - 投递时 `jobCCUsers` 解析：同组织 + 有邮箱才发；没邮箱的进审计 `cc.skipped`，不阻塞主收件人
  - 邮件：`schedule.UserNotifyEvent.CC` → `EmailNotifier.send(..., cc)`，逐个 `RCPT TO` + `Cc:` 头（仅定时任务结果邮件带，任务到期/提醒邮件仍只发本人）
  - 站内信：抄送对象各收一条 `抄送 · <任务名>` 的副本（`source=job_run`，可追溯）
  - 界面：`/jobs` 表单新增「邮件抄送」选择器（同组织用户，无邮箱的置灰），`PUT` 时随 `notify` 一起提交；用户目录接口 `GET /api/users/directory` 只回 id / 名字 / 是否有邮箱
  - 校验：`TestValidateJobCC`（同组织/本人/跨组织/超量）、`TestJobCCResolution`（有邮箱解析、无邮箱跳过）、`TestBuildMailCC`（Cc 头有无）、`TestCCInboxSubject`

- **任务定义的「能力别名」：`files` / `web_search` / `sandbox`**
  - 起因：MCP 工具名随部署变化（`mcp_exa-websearch_web_search_exa`、`mcp_tavily_*`），沙箱开关与否也影响 `run_code` 是否存在；模板里写死具体名字换机器就失效
  - `Server.expandToolAliases`：`files` → `read_file`/`write_file`/`search_files`/`list_dir`；`sandbox` → `run_code`（沙箱未启用则展开为空）；`web_search` → 所有 `mcp_*` 且名字含 `search` 的工具；其余名字原样保留（未知名仍由校验报 `unknown tool`）
  - 展开点：`validateAIJobDefinition`（工具白名单与 allowWrite）、`runLLMStep`（注入给模型的工具表）、`defHasWrite`（写副作用判定，别名含写工具时任务不自动重试）、`checkToolAllowWrite`（allowWrite 里的别名同样展开）
  - 观察型模板改用别名：`tools: [recall, query_activity, remember, files, web_search, sandbox]`、`allowWrite: [files, web_search, sandbox]`、`maxRounds: 8`；prompt 说明「需要外部信息用 web_search 核实、需要计算用 sandbox、结论要留档用 write_file」
  - 校验：`TestExpandToolAliases`（四类展开、不误带非检索 MCP、沙箱开关影响、去重与未知名保留）、`TestDefinitionWithToolAliases`（别名过校验、`files` 能授权 `write_file`、无 allowWrite 时拒绝）、`TestDefHasWriteWithAliases`（`files` 视为写）

### Changed

- **回退「过程数据文件化」：正文回到数据库，`/.agent` 目录不再使用**
  - 对话：重建 `ai_session_messages`（迁移 `000023`），从 `/.agent/sessions/*.json` 导回 **158 条消息**；`/api/ai/sessions` 回到「库里读正文、库里写正文」，文件写入与删除逻辑全部移除
  - 任务执行：`job_runs.output` 恢复写入与读取（4KB 截断），从 64 个 `run.json` 导回正文；不再写 `run.json` / `steps.json` / `job.json`
  - 编排明细：`pipeline_runs.steps` 恢复完整步骤（从 `steps.json` 导回 1 条，其余 37 条本就是全量），删除 `payload_path` 与读取合并逻辑
  - 记忆：回到 `job_state`（`update_state` 工具 + 执行前注入），观察型模板改回 `query_activity` + `update_state`，去掉 `read_file` / `write_file` 与 `context.memory`
  - 站内信落点回到 `/jobs?id=N`，回复不再带记忆文件；RAG 恢复「隐藏目录一律跳过」，去掉 `.agent` 例外与 `/runs/` 载荷判断
  - 删除的模块：`agentdir.go`、`aisession_files.go`、`aisession_store.go`、`aijob_artifacts.go`、`jobrun_file.go`、`pipeline_payload.go`、`session_sync.go` 及对应测试；`-sync-sessions` / `-sync-job-runs` 开关一并移除
  - 库结构：`jobs` / `job_runs` / `pipeline_runs` / `ai_sessions` 删掉 `file_id`、`artifact_path`、`payload_path`；`schema_migrations` 回到 23
  - 磁盘：`preview/cm/.agent`、`preview/cm/yiiewang/.agent` 已删除（共 4.3 MB / 141 个文件），数据先导回库再删
  - 校验：`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 与 `pnpm build` 全绿；抽查会话 12 个、消息 158 条、任务执行正文 64 条、编排 92 条均在库

- **`.agent` 目录完整重构：按对象组织 + 统一 12 位 file_id**
  - 结构：`jobs/<jobFileID>/{job.json, memory.md, runs/<runFileID>/{run.json, steps.json}}`、`pipelines/<fileID>.json`（仅独立编排）、`sessions/<fileID>.json`；一次执行的“结果 + 每步明细”进同一目录，不再分居 `jobs/` 与 `pipelines/` 两棵树
  - id 统一：`jobs` / `job_runs` / `pipeline_runs` 各加 `file_id`（迁移 `000025`，12 位 base32，`file_id <> ''` 的部分唯一索引）；会话 16 位统一成 12 位；主键不变（整数/UUID 仍是内部键，只用于文件名的是 `file_id`）
  - 域：个人任务 `<org>/<user>/.agent`、公共任务 `<org>/.agent`（取消 `_global`）；任务已删的孤儿执行落 `jobs/_orphan/<runFileID>/`
  - 新增 `job.json`（定义快照，执行后刷新，标注“以库为准”）与 `.agent/README.md`（首次写入时生成的一次性自述）
  - 执行结束写 `run.json`；编排过程写 `runs/<runFileID>/steps.json`（任务内）/ `pipelines/<fileID>.json`（独立编排）；读取仍走库里的 `artifact_path` / `payload_path`
  - 数据搬迁一次性完成：`scripts/migrate-agent-layout.py`、`scripts/migrate-run-artifacts.py`；本地 `moved=55/pruned=4` + `moved=12/skipped=46`，最终 65 个 `run.json`、10 个会话、6 个 `job.json`，`_global` 已删除
  - 顺带修正公共任务数据：`jobs.org_id = 0`（每日工作总结）改为所属机构，否则产物无处归属
  - 校验：`TestAgentLayout`（路径与 12 位命名）、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`、`TestJobRunArtifactWriteAndHydrate` / `TestJobRunArtifactGlobalRoot`（机构域读取）；`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 全绿

- **决策记录：观察型任务不预置**（2026-12-08）：明确由用户在 `/jobs` 点「模板 → 观察型」创建，服务端不在启动时幂等建任务。理由：创建即授权；启动预置会在未同意前消耗 token，且删除后会被重建。已写入 `docs/09` §7 判据第 4 条。本轮无代码改动

### Fixed

- **`run.json` 的步骤是转义字符串而不是结构化字段**：`jobRunFileRun.Steps` 原为 `string`，回填时直接塞了库里的 `steps_summary`（本身就是 JSON 文本），于是整段明细被二次转义成一个超长字符串，`output` 反而只剩「## 执行步骤」的骨架
  - 改为 `steps []slimStep`：每步只留 `id`/`uses`/`status`/`durationMs`/`attempt(s)`，`output`/`reasoning`/`log` 不重复进 `run.json`（明细在同目录 `steps.json`）
  - 执行结束时由 `writeRunArtifact` 用 `slimSteps(res.Steps)` 填充；`stepsSummary` 字段彻底移除
  - 存量 65 个 `run.json` 用 `scripts/normalize-run-json.py` 规范化：解析旧字符串 → 明细写 `steps.json` → `run.json` 换成骨架数组 → 旧 `output` 若是骨架则提升为该步真实正文（57 个转换、8 个本就无该字段、0 失败）
  - 校验：`TestRenderJobRunJSONStructure`（steps 是数组、无 `stepsSummary`、明细不重复）、`TestParseJobRunJSONToleratesLegacy`（旧文件仍可读）

### Changed

- **邮箱成为用户唯一键且必填**
  - 迁移 `000023_users_email_key`：现有邮箱统一小写去空格；空邮箱回填 `<name>@workbench.local`（本地 `admin` 已回填，可在设置里改）；建唯一索引 `idx_users_email`
  - `db.CheckEmail`：必填 + 格式校验（单个 `@`、域名含点、无空白），`NormalizeEmail` 统一小写；`ErrEmailRequired/ErrEmailInvalid/ErrEmailTaken`
  - `CreateUser` / `UpdateUserEmailByID` 强制校验并查重（`EmailTaken` 支持排除自己）；清空邮箱现在会被拒绝
  - 登录改为**只认邮箱**（`POST /api/login {email, password}`，大小写不敏感，不再需要 `orgId`）；`/api/set-password` 同样以邮箱定位账号，首次初始化新增 `email` 与可选 `name`（缺省取邮箱前缀）
  - `UpsertUser` 保留给种子/测试，内部派生 `<name>@seed.local`；生产初始化走新增的 `UpsertUserWithEmail`
  - 管理端：创建用户必填邮箱；改邮箱不能清空；冲突分别返回 `email already used`
  - 前端：登录表单改「邮箱」+ `type=email`；`authApi.login(email, password)`
  - 校验：`TestHandler_Login` / `TestHandler_LoginWithoutOrg` / `TestHandler_SetPassword_*` / `TestHandler_AdminCreateUser` / `TestHandler_AdminUpdateUser` 同步；删除已不可能出现的「无邮箱跳过邮件」用例

### Added

- **任务邮件抄送：直接在 users 表里选人**
  - `jobs.notify_json` 增加 `cc: [userID…]`（与 `email` 同结构），不新增关系表——抄送对象就是同组织的真实用户
  - 保存时校验：去重、排除本人、最多 10 人、必须同组织（`validateJobCC` + `db.CountOrgUsers`）
  - 投递时 `jobCCUsers` 解析：同组织 + 有邮箱才发；没邮箱的进审计 `cc.skipped`，不阻塞主收件人
  - 邮件：`schedule.UserNotifyEvent.CC` → `EmailNotifier.send(..., cc)`，逐个 `RCPT TO` + `Cc:` 头（仅定时任务结果邮件带，任务到期/提醒邮件仍只发本人）
  - 站内信：抄送对象各收一条 `抄送 · <任务名>` 的副本（`source=job_run`，可追溯）
  - 界面：`/jobs` 表单新增「邮件抄送」选择器（同组织用户，无邮箱的置灰），`PUT` 时随 `notify` 一起提交；用户目录接口 `GET /api/users/directory` 只回 id / 名字 / 是否有邮箱
  - 校验：`TestValidateJobCC`（同组织/本人/跨组织/超量）、`TestJobCCResolution`（有邮箱解析、无邮箱跳过）、`TestBuildMailCC`（Cc 头有无）、`TestCCInboxSubject`

- **任务定义的「能力别名」：`files` / `web_search` / `sandbox`**
  - 起因：MCP 工具名随部署变化（`mcp_exa-websearch_web_search_exa`、`mcp_tavily_*`），沙箱开关与否也影响 `run_code` 是否存在；模板里写死具体名字换机器就失效
  - `Server.expandToolAliases`：`files` → `read_file`/`write_file`/`search_files`/`list_dir`；`sandbox` → `run_code`（沙箱未启用则展开为空）；`web_search` → 所有 `mcp_*` 且名字含 `search` 的工具；其余名字原样保留（未知名仍由校验报 `unknown tool`）
  - 展开点：`validateAIJobDefinition`（工具白名单与 allowWrite）、`runLLMStep`（注入给模型的工具表）、`defHasWrite`（写副作用判定，别名含写工具时任务不自动重试）、`checkToolAllowWrite`（allowWrite 里的别名同样展开）
  - 观察型模板改用别名：`tools: [recall, query_activity, remember, files, web_search, sandbox]`、`allowWrite: [files, web_search, sandbox]`、`maxRounds: 8`；prompt 说明「需要外部信息用 web_search 核实、需要计算用 sandbox、结论要留档用 write_file」
  - 校验：`TestExpandToolAliases`（四类展开、不误带非检索 MCP、沙箱开关影响、去重与未知名保留）、`TestDefinitionWithToolAliases`（别名过校验、`files` 能授权 `write_file`、无 allowWrite 时拒绝）、`TestDefHasWriteWithAliases`（`files` 视为写）

### Changed

- **回退「过程数据文件化」：正文回到数据库，`/.agent` 目录不再使用**
  - 对话：重建 `ai_session_messages`（迁移 `000023`），从 `/.agent/sessions/*.json` 导回 **158 条消息**；`/api/ai/sessions` 回到「库里读正文、库里写正文」，文件写入与删除逻辑全部移除
  - 任务执行：`job_runs.output` 恢复写入与读取（4KB 截断），从 64 个 `run.json` 导回正文；不再写 `run.json` / `steps.json` / `job.json`
  - 编排明细：`pipeline_runs.steps` 恢复完整步骤（从 `steps.json` 导回 1 条，其余 37 条本就是全量），删除 `payload_path` 与读取合并逻辑
  - 记忆：回到 `job_state`（`update_state` 工具 + 执行前注入），观察型模板改回 `query_activity` + `update_state`，去掉 `read_file` / `write_file` 与 `context.memory`
  - 站内信落点回到 `/jobs?id=N`，回复不再带记忆文件；RAG 恢复「隐藏目录一律跳过」，去掉 `.agent` 例外与 `/runs/` 载荷判断
  - 删除的模块：`agentdir.go`、`aisession_files.go`、`aisession_store.go`、`aijob_artifacts.go`、`jobrun_file.go`、`pipeline_payload.go`、`session_sync.go` 及对应测试；`-sync-sessions` / `-sync-job-runs` 开关一并移除
  - 库结构：`jobs` / `job_runs` / `pipeline_runs` / `ai_sessions` 删掉 `file_id`、`artifact_path`、`payload_path`；`schema_migrations` 回到 23
  - 磁盘：`preview/cm/.agent`、`preview/cm/yiiewang/.agent` 已删除（共 4.3 MB / 141 个文件），数据先导回库再删
  - 校验：`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 与 `pnpm build` 全绿；抽查会话 12 个、消息 158 条、任务执行正文 64 条、编排 92 条均在库

- **`.agent` 目录完整重构：按对象组织 + 统一 12 位 file_id**
  - 结构：`jobs/<jobFileID>/{job.json, memory.md, runs/<runFileID>/{run.json, steps.json}}`、`pipelines/<fileID>.json`（仅独立编排）、`sessions/<fileID>.json`；一次执行的“结果 + 每步明细”进同一目录，不再分居 `jobs/` 与 `pipelines/` 两棵树
  - id 统一：`jobs` / `job_runs` / `pipeline_runs` 各加 `file_id`（迁移 `000025`，12 位 base32，`file_id <> ''` 的部分唯一索引）；会话 16 位统一成 12 位；主键不变（整数/UUID 仍是内部键，只用于文件名的是 `file_id`）
  - 域：个人任务 `<org>/<user>/.agent`、公共任务 `<org>/.agent`（取消 `_global`）；任务已删的孤儿执行落 `jobs/_orphan/<runFileID>/`
  - 新增 `job.json`（定义快照，执行后刷新，标注“以库为准”）与 `.agent/README.md`（首次写入时生成的一次性自述）
  - 执行结束写 `run.json`；编排过程写 `runs/<runFileID>/steps.json`（任务内）/ `pipelines/<fileID>.json`（独立编排）；读取仍走库里的 `artifact_path` / `payload_path`
  - 数据搬迁一次性完成：`scripts/migrate-agent-layout.py`、`scripts/migrate-run-artifacts.py`；本地 `moved=55/pruned=4` + `moved=12/skipped=46`，最终 65 个 `run.json`、10 个会话、6 个 `job.json`，`_global` 已删除
  - 顺带修正公共任务数据：`jobs.org_id = 0`（每日工作总结）改为所属机构，否则产物无处归属
  - 校验：`TestAgentLayout`（路径与 12 位命名）、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`、`TestJobRunArtifactWriteAndHydrate` / `TestJobRunArtifactGlobalRoot`（机构域读取）；`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 全绿

- **会话正文不再入库：文件成为唯一事实来源（不做兼容）**
  - 迁移 `000022_drop_session_messages` 删除 `ai_session_messages`；`ai_sessions` 只留 `title`/`file_id`/时间/`summary`/`summary_upto`
  - 消息读写迁到 `server/aisession_store.go`：`PUT /messages` 在文件上做增量（按 `clientMsgId` 覆盖/追加、`truncateAfter` 截断、锚点不存在回 404），写完再刷 `updated_at`；`GET` 详情从文件读正文
  - 列表与压缩摘要仍走库（小字段）；活动查询 `chats` 改为「按 `updated_at` 收窄会话 → 读文件里的 user 消息」
  - `DeleteAISession` 只删元数据，文件由 `removeSessionFile` 删；`CreateAISession` 返回 `(id, fileId)`
  - 修一个越权写风险：`userRootByOwner` 在属主被删除（`GetUserNames` 返回空名）时不再退化成 `preview/<org>/`，回填时按「跳过」计数
  - 存量已于本地库执行：`sessions: total=11 written=9 skipped=2 failed=0`（2 个属主已删除）；顺带清掉误写到 `preview/cm/.agent` 的 2 个文件与 1 个孤儿文件
  - 校验：`TestAISessionCRUD`/`TestAISessionSummaryAndTouch`（元数据与 touch 语义）、`TestApplyMessageUpsert`（追加/覆盖/截断/锚点未命中/不改入参）、`TestHandler_AISessionMessages`（接口层往返与 404）、`TestSessionFileLifecycle`、`TestBackfillSessionFiles`

- **存量会话回填 + 维护开关 `-sync-sessions`**
  - `./workbench -sync-sessions`：只做回填，不启动 HTTP/调度，打印 `total/written/skipped/failed`；实现为 `server.BackfillSessionFiles`（复用 `syncSessionFile`，幂等，重复执行只覆盖不新增）
  - 新增 `db.ListAISessionRefs`（跨用户取会话定位信息）与 `syncSessionFile`（返回相对路径，接口与回填共用）
  - 已在本地库执行：11 个会话 → `/.agent/sessions/<fileId>.json`（43KB–435KB），`fileId` 由迁移 `000021` 回填
  - 校验：`TestBackfillSessionFiles`（全量写入、文件数与后缀、二次执行幂等）

- **会话文件改用短 ID 命名（不再用标题）**
  - 迁移 `000021_session_file_id`：`ai_sessions.file_id`（存量用 `randomblob(8)` 回填并建唯一索引）；新会话由 `newSessionFileID()` 生成 12 位小写 base32（字符集去掉 `l/o/0/1`，60 bit 熵）
  - 文件路径 `/.agent/sessions/<fileId>.json`；标题继续留在 JSON 的 `name` 里，随时可改而不影响文件名；`fileId` 同时下发到接口与文件内容
  - 早期按标题命名的 `<id>-<slug>.md` / `.json` 在下次写入时清理
  - 校验：`TestNewSessionFileID`（定长、字符集、千次不重复）、`TestSessionDataPath`（用 fileId、缺失退化为数字 id）、`TestSessionFileLifecycle` 同步更新

- **过程数据根目录改名并隐藏：`/.agent/`（原 `/workbench/`）**
  - 名字与仓库/产品重名容易混淆，改为点号开头；命中 `server.hidden: [".*"]` 默认不出现在文件树
  - `/api/tree` 新增 `showHidden=1`；侧栏头部加「眼睛」按钮切换，偏好存 `localStorage['wb-show-hidden']`，切换后整树重载（`treeStore.reset()` 后重读根）
  - 开关状态可见化：按钮加激活态（`.icon-btn.active`，紫色描边）、`aria-pressed`、title 标注当前状态；切换后 toast 反馈，且当 `/.agent` 尚未生成时提示「还没有内容，跑一次任务或发一条消息后出现」——避免"点了没反应"的误判
  - 目录结构：`jobs/<id>-<slug>/{memory.md,runs/<runId>/output.md}`、`pipelines/<runId>/steps.json`、`sessions/<id>-<slug>.md`、`skills/`（预留）
  - **对话写入文件（不再是"预留导出"）**：会话消息保存成功后覆盖写 `/.agent/sessions/<id>-<slug>.json`，压缩后同步更新，删除会话时一并删文件；库仍是唯一事实来源，文件是镜像
  - **格式为 JSON 而非 Markdown**：`{schema:"workbench.conversation", schemaVersion:1, exportedAt, data:{conversation:{id,name,createdAt,lastMessageAt,summary,summaryUpto,messageCount,messages[]}}}`；`messages[]` 保留 `role` / `content` / `clientMsgId` / `createdAt` / `extras`（工具调用、引用文件等），比 Markdown 保真且可被程序再消费（导出、迁移、切片）。消息读取补 `createdAt`；旧版 `.md` 镜像在下次写入时自动清理
  - 索引与感知口径：`memory.md` 与 `sessions/*.json` 进 RAG；`pipelines/**` 与 `**/runs/**` 跳过；`query_activity(files)` 额外跳过会话镜像（每条消息都在变，不算「动静」）
  - 修一个隐藏目录带来的回归：RAG 遍历原本跳过所有点号目录，会让 `/.agent` 里的记忆与对话永不进索引；抽出 `shouldSkipEntry` 对 `.agent` 开例外（其它点号目录仍跳过），并补 `TestShouldSkipEntry` / `TestProcessPayloadPath`
  - 校验：`TestRenderSessionMarkdown`（标题/摘要/角色映射/空消息跳过）、`TestSessionDataPath`、`TestSessionMarkdownLifecycle`（落盘内容与删除）；`TestWorkbenchLayout` 等路径断言同步到 `/.agent`

- **用户工作区目录规范：过程数据统一收敛到 `/workbench/`**
  - 布局：`/workbench/jobs/<id>-<slug>/memory.md`、`.../runs/<runId>/output.md`、`/workbench/pipelines/<runId>/steps.json`，`sessions/` 与 `skills/` 预留
  - 记忆路径改由系统生成（`context_json.memory` 可覆盖），执行前注入 prompt；模板不再写死 `/memory/...`（该目录是用户自己的笔记，已有真实内容，不混入系统数据）
  - RAG 跳过载荷子树（`pipelines/**`、`**/runs/**`），`memory.md` 照常索引；`query_activity(files)` 同样跳过，避免执行明细淹没真实改动
  - 新增 `workbench_dir.go`（路径构造 + `isProcessDataPath` / `isProcessPayloadPath`）；旧路径函数删除
  - 校验：`TestWorkbenchLayout`、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`，并更新受影响的产物路径测试

- **编排运行明细外置（P1 收尾）**：`pipeline_runs.steps` 只留摘要，`output` / `reasoning` / `log` 写文件
  - 迁移 `000020_pipeline_payload_path` 加 `payload_path`；落库闭包改为「摘要 JSON + `/runs/_pipeline/<runId>/steps.json`（8MB 上限）」
  - 读侧 `hydratePipelineRun`：详情与 SSE 首帧按 `payload_path` 合并明细回来；文件缺失/损坏时退回摘要，不报错——前端结构不变，无需改动
  - 收益：列表与轮询不再搬运大字段；单步日志可在文件浏览器里直接看、RAG 可索引
  - 校验：`TestSlimSteps`（摘要不含 output/reasoning/log、保留 id/status/耗时）、`TestPipelinePayloadRoundtrip`（落盘→合并→删文件后退回摘要）

- **写入能力抽出共用层 `fsWriteUnder`，AI 工具与任务执行共用同一套路径规则**
  - `pathfs.go` 把 `resolveUserPathSafe` / `ensureUserDir` 拆出以 root 为参数的 `resolvePathUnder` / `ensureDirUnder`（iris 版变成薄壳），新增 `fsx.go` 的 `fsWriteUnder(root, path, content, maxBytes)`：路径归一 → 逐级建目录（每层校验真实路径在根内）→ 写文件，返回 `{Path, Bytes, Overwritten}`
  - `write_file` 改为调用它，行为不变（256KB 上限、错误文案、`overwritten` 标记、RAG 索引钩子都保持；`gofmt`+全量测试通过即验证）
  - 任务执行产物落盘：`/runs/<jobID>-<slug>/<runId>/output.md`，上限 512KB；空跑（`SKIP`）与空输出不写；写失败只记日志，不影响任务成败；落盘路径进 `job.run.finish` 审计的 `artifact` 字段
  - `artifactSlug` 只保留字母数字/中文/`-_`，截断 24 字符，空名退化为 `job-<id>`
  - 校验：`TestFsWriteUnder`（多级建目录、归一、覆盖标记、上限、非法名、穿越拒绝）、`TestRunArtifactPath`、`TestWriteRunArtifact`（落盘内容、空跑/空输出不写）

- **「回复」把记忆文件挂进对话（第 3 步，闭环）**
  - `POST /api/inbox/{id}/reply` 新增返回 `memoryPath`：从消息 `link`（`/file#/<编码路径>`）反解，只认这一种形态，其它返回空
  - 前端回复时把该路径塞进 `workbench:ai-prefill` 的 `files`；`AiChat` 收到后并入 `pendingCtxFiles`（去重），用户直接提问即可让模型读到任务写的那份记忆
  - 对话侧写回沿用现有 `write_file`（需审批）；任务下一轮 `read_file` 读到的就是改过的内容——**改记忆 = 给 agent 下指令**
  - 校验：`TestMemoryPathFromLink`（编码/未编码/空/坏转义/非文件落点）、既有 `TestInboxReply` 与 `TestJobInboxLink` 保持通过

- **站内信落点指向记忆文件（第 2 步）**
  - 任务 `context_json.memory` 存记忆文件路径；有值时站内信 `link` 直接打开该文件（`/file#/<url 编码路径>`），正文末尾补一行「记忆：/memory/xxx.md（本轮结论已写入，点标题可直接打开）」
  - 无记忆文件的任务仍回 `/jobs?id=N`；空跑（`SKIP`）不投递也不改落点
  - hash 构造与前端 `getHashPath()` 对齐：`#/` 自带一个前导斜杠，所以编码前先去掉路径首 `/`，`decodeURIComponent` 后正好是绝对路径（否则会变成 `//memory/...`）
  - 观察型模板预填 `memoryPath=/memory/daily-observe.md`，随表单回落 `context.memory`
  - 校验：`TestJobMemoryPath`（解析容错）、`TestJobInboxLink`（无记忆回任务详情、有记忆可逆编解码、前导斜杠不重复）

- **任务记忆改为文件承载（`/memory/*.md`），DB 只留控制字段**
  - 观察型模板改造：cron `0 */2 * * *`、`tools: [read_file, query_activity, write_file]`、`allowWrite: [write_file]`、记忆文件 `/memory/daily-observe.md`；prompt 规定「先读记忆 → 查动静 → 无新结论输出 SKIP 且不写文件 → 有结论则追加记忆并输出 ≤4 行」
  - 理由：文件已有沙箱/浏览器/RAG/对话引用，「人改文件 = 给 agent 下指令」；`job_state` 只保留 `status`/`iteration`/`meta`（游标、配额），因为调度正确性不能交给模型写文件
  - 引导卡与模板说明同步（每 2 小时、记忆文件路径、除记忆外不写）
  - 校验：`TestObserveTemplateDefinition`（三工具在表内、Definition 可过保存校验、未知工具在保存期被拒）；`go test -tags sqlite_fts5 ./...` 与 `pnpm build` 通过

- **`/jobs` 观察任务引导（能力铺路，不替用户决定）**
  - 列表顶部出现一条引导卡，条件：当前没有任何任务的 Definition 把 `query_activity` 当工具、且未被手动忽略、且没在搜索
  - 卡片说明「让我每天读一遍最近的动静，只在有结论时发站内信；预算 3 条/天、夜间不打扰」，两个动作：`暂时不用`（写 `localStorage['wb-observer-hint']=1`，之后不再出现）/ `创建观察任务`
  - 「创建观察任务」跳 `?id=new&tpl=observe`，新建表单直接套用「观察型」模板（不新增页面、不预置任务）；保存后 URL 的 `tpl` 参数被清掉
  - 模板 prompt 改为管家口吻（同事发消息式：一句结论、不寒暄、不列长清单），仍保留 `SKIP` 契约
  - 校验：`pnpm build` 通过；检测条件走 `definition.steps[].with.tools` 结构判定，不依赖任务名

- **任务完成时间 + 日历按完成日收窄**（已完成的任务不再铺到原定截止日）
  - 新增列 `tasks.completed_at`（迁移 `000019_task_completed_at`）：`status` 迁到 `done` 时写一次，已完成任务再保存其它字段**不刷新**，迁出 `done` 清空；存量的已完成任务按 `updated_at` 近似回填
  - `TaskItem.CompletedAt` 随列表/详情下发（`completedAt`）；`AddTask` 直接建成 done 也会带时间
  - 前端 `taskSpanEnd(t)`：已完成且有完成时间 → 结束日取 `min(due, 完成日)`；无 `due` → 收到完成日；完成日晚于截止 → 仍按 `due`；缺完成时间/未完成 → 原逻辑不变
  - 日历的 5 处跨度计算（周甘特取数、轨道打包排序、甘特条宽度、覆盖日期、时间轴裁剪）统一改走该函数
  - 校验：`TestTaskCompletedAt`（写入 / 重复保存不刷新 / 迁出清空 / 直接建成 done）；`taskSpanEnd` 用 5 组样例验证（含「完成早于截止」「无 due」「完成晚于截止」「缺完成时间」）
  - 说明：`updated_at` 在改标题、调优先级、拖排序时都会变，所以不能顶替完成时间

- **原型合并页 `frontend/prototype/index.html`**：把 10 份独立原型（桌面深/浅、移动三套、Todo 月视图/看板/日历、编辑弹窗两份）合成一页，顶部导航跳转
  - 各原型样式按作用域重命名（`.p1` … `.p10`），`:root` 令牌、`body` 复位、`*` 重置都收敛在各自作用域内，互不覆盖
  - 合并前做了三处等价改写：`position: fixed` → `absolute`（浮层/弹窗不再盖住整页）、`min-height:100vh` → `0`、`id` 加 `pN-` 前缀并同步 `url(#…)` / `href="#…"` / `for="…"`（跨节不会再撞 `uid`、`ringGrad` 这类同名 id）
  - 原文件全部保留，可单独打开对照；合并页只做展示，不替代源文件
  - 校验：headless Chrome 逐节渲染（深色桌面、浅色桌面、移动端、编辑弹窗），确认样式不串味、弹层不溢出；`grep` 确认合并页无重复 id

- **任务精确时间提醒**（迁移 000009：tasks 加 `scheduled_time`/`due_time` 列，HH:mm 可选）：编辑弹窗时间范围选择器升级为 `datetimerange`（一个控件选日期 + 时刻；约定时刻 `00:00` = 未指定，归一为空，避免无时间任务触发凌晨提醒风暴）；每分钟扫描 job（`todo_time_reminder`）——`scheduled_time` 到点发"计划开始"提醒、`due_time` 到点且未完成发"即将截止"提醒，经 `task.reminder` 事件 → 邮件投递（含任务状态/优先级/进度）；去重键含时刻（`taskID:kind:HH:mm`），同分钟重跑不重发。PATCH 缺省保留语义扩展至 `scheduledTime`/`dueTime`（omitempty 空值省略，快捷修改不清空时刻）；AI 工具 `create_task`/`update_task` 支持 `dueTime`/`scheduledTime` 参数（HH:mm 校验，空串清除）
- **AI 定时任务**（迁移 000009/000010/000011；功能栏「定时」入口 `/jobs`，首页功能卡片）：用户自建"到点让 AI 执行 prompt"的任务——
  - **全局公共任务模型**（000010）：`user_id IS NULL` = 全局任务只存一条（预置"每日工作总结"），执行时对所有有邮箱的用户逐个以本人身份展开（各自任务数据/投递），避免按用户复制记录导致数据量膨胀；私有任务（user_id 归属）用户自建自管；前端「公共」徽标 + 只读
  - 管理：侧栏任务列表（名称/cron/启用状态点/新建）+ 主区域左右双卡片（左详情表单含 cron 频率预设，右执行记录）；CRUD API `/api/jobs`（cron 创建时校验 fail fast）
  - **执行记录**（000011 `ai_job_runs` 表）：每次触发留痕（时间/状态/输出前 4KB），`GET /api/jobs/{id}/runs` 查看（全局任务的记录所有用户可查）
  - 执行引擎：`ai_jobs_runner` 每分钟读库（增删改下一分钟生效，无需重载调度器）→ cron 命中且 `last_run_at` 非本分钟（幂等，重启不重跑）→ 组 prompt（平台角色 + 该用户任务数据精简 ≤50 条 + 指令）→ 非流式 LLM 调用（`aiChatOnce`，复用上游 AI 配置，2 分钟超时）→ 结果经 `user.notify` 事件邮件投递；失败也通知；单任务独立 goroutine 慢任务不阻塞 tick
  - **Agent 工具接入**：`list_jobs`（只读）/ `create_job` / `update_job`（先读后合并，公共任务不可改）/ `delete_job`（写类走审批）——对话里一句话即可安排定时任务
  - 典型用法：每天 18:00 AI 总结任务发日报；每周一 09:00 生成周报与本周优先级建议

### Fixed

- **`query_activity` 没进工具表，保存观察型任务报 `unknown tool "query_activity"`**：实现时只在 `aiactivity.go` 定义了 `activityTool()`，`aiTools` 里那次插入因锚点后多了空行而**静默失败**（`strings.replace` 未命中却未校验），导致工具从未注册；`aiToolByName` 查不到，`checkToolAllowWrite` 直接判未知工具。补注册 + 加回归测试 `TestQueryActivityRegistered`（断言工具在表里、且观察型 Definition 能过保存校验），避免同类静默失败再次发生
  - 教训：脚本化改代码后必须断言替换命中，不能只看构建通过——`query_activity` 的单测都是直接调 `execQueryActivity`，绕过了注册表，所以全绿也没发现

### Fixed

- **`run.json` 的步骤是转义字符串而不是结构化字段**：`jobRunFileRun.Steps` 原为 `string`，回填时直接塞了库里的 `steps_summary`（本身就是 JSON 文本），于是整段明细被二次转义成一个超长字符串，`output` 反而只剩「## 执行步骤」的骨架
  - 改为 `steps []slimStep`：每步只留 `id`/`uses`/`status`/`durationMs`/`attempt(s)`，`output`/`reasoning`/`log` 不重复进 `run.json`（明细在同目录 `steps.json`）
  - 执行结束时由 `writeRunArtifact` 用 `slimSteps(res.Steps)` 填充；`stepsSummary` 字段彻底移除
  - 存量 65 个 `run.json` 用 `scripts/normalize-run-json.py` 规范化：解析旧字符串 → 明细写 `steps.json` → `run.json` 换成骨架数组 → 旧 `output` 若是骨架则提升为该步真实正文（57 个转换、8 个本就无该字段、0 失败）
  - 校验：`TestRenderJobRunJSONStructure`（steps 是数组、无 `stepsSummary`、明细不重复）、`TestParseJobRunJSONToleratesLegacy`（旧文件仍可读）

### Changed

- **邮箱成为用户唯一键且必填**
  - 迁移 `000023_users_email_key`：现有邮箱统一小写去空格；空邮箱回填 `<name>@workbench.local`（本地 `admin` 已回填，可在设置里改）；建唯一索引 `idx_users_email`
  - `db.CheckEmail`：必填 + 格式校验（单个 `@`、域名含点、无空白），`NormalizeEmail` 统一小写；`ErrEmailRequired/ErrEmailInvalid/ErrEmailTaken`
  - `CreateUser` / `UpdateUserEmailByID` 强制校验并查重（`EmailTaken` 支持排除自己）；清空邮箱现在会被拒绝
  - 登录改为**只认邮箱**（`POST /api/login {email, password}`，大小写不敏感，不再需要 `orgId`）；`/api/set-password` 同样以邮箱定位账号，首次初始化新增 `email` 与可选 `name`（缺省取邮箱前缀）
  - `UpsertUser` 保留给种子/测试，内部派生 `<name>@seed.local`；生产初始化走新增的 `UpsertUserWithEmail`
  - 管理端：创建用户必填邮箱；改邮箱不能清空；冲突分别返回 `email already used`
  - 前端：登录表单改「邮箱」+ `type=email`；`authApi.login(email, password)`
  - 校验：`TestHandler_Login` / `TestHandler_LoginWithoutOrg` / `TestHandler_SetPassword_*` / `TestHandler_AdminCreateUser` / `TestHandler_AdminUpdateUser` 同步；删除已不可能出现的「无邮箱跳过邮件」用例

### Added

- **任务邮件抄送：直接在 users 表里选人**
  - `jobs.notify_json` 增加 `cc: [userID…]`（与 `email` 同结构），不新增关系表——抄送对象就是同组织的真实用户
  - 保存时校验：去重、排除本人、最多 10 人、必须同组织（`validateJobCC` + `db.CountOrgUsers`）
  - 投递时 `jobCCUsers` 解析：同组织 + 有邮箱才发；没邮箱的进审计 `cc.skipped`，不阻塞主收件人
  - 邮件：`schedule.UserNotifyEvent.CC` → `EmailNotifier.send(..., cc)`，逐个 `RCPT TO` + `Cc:` 头（仅定时任务结果邮件带，任务到期/提醒邮件仍只发本人）
  - 站内信：抄送对象各收一条 `抄送 · <任务名>` 的副本（`source=job_run`，可追溯）
  - 界面：`/jobs` 表单新增「邮件抄送」选择器（同组织用户，无邮箱的置灰），`PUT` 时随 `notify` 一起提交；用户目录接口 `GET /api/users/directory` 只回 id / 名字 / 是否有邮箱
  - 校验：`TestValidateJobCC`（同组织/本人/跨组织/超量）、`TestJobCCResolution`（有邮箱解析、无邮箱跳过）、`TestBuildMailCC`（Cc 头有无）、`TestCCInboxSubject`

- **任务定义的「能力别名」：`files` / `web_search` / `sandbox`**
  - 起因：MCP 工具名随部署变化（`mcp_exa-websearch_web_search_exa`、`mcp_tavily_*`），沙箱开关与否也影响 `run_code` 是否存在；模板里写死具体名字换机器就失效
  - `Server.expandToolAliases`：`files` → `read_file`/`write_file`/`search_files`/`list_dir`；`sandbox` → `run_code`（沙箱未启用则展开为空）；`web_search` → 所有 `mcp_*` 且名字含 `search` 的工具；其余名字原样保留（未知名仍由校验报 `unknown tool`）
  - 展开点：`validateAIJobDefinition`（工具白名单与 allowWrite）、`runLLMStep`（注入给模型的工具表）、`defHasWrite`（写副作用判定，别名含写工具时任务不自动重试）、`checkToolAllowWrite`（allowWrite 里的别名同样展开）
  - 观察型模板改用别名：`tools: [recall, query_activity, remember, files, web_search, sandbox]`、`allowWrite: [files, web_search, sandbox]`、`maxRounds: 8`；prompt 说明「需要外部信息用 web_search 核实、需要计算用 sandbox、结论要留档用 write_file」
  - 校验：`TestExpandToolAliases`（四类展开、不误带非检索 MCP、沙箱开关影响、去重与未知名保留）、`TestDefinitionWithToolAliases`（别名过校验、`files` 能授权 `write_file`、无 allowWrite 时拒绝）、`TestDefHasWriteWithAliases`（`files` 视为写）

### Changed

- **回退「过程数据文件化」：正文回到数据库，`/.agent` 目录不再使用**
  - 对话：重建 `ai_session_messages`（迁移 `000023`），从 `/.agent/sessions/*.json` 导回 **158 条消息**；`/api/ai/sessions` 回到「库里读正文、库里写正文」，文件写入与删除逻辑全部移除
  - 任务执行：`job_runs.output` 恢复写入与读取（4KB 截断），从 64 个 `run.json` 导回正文；不再写 `run.json` / `steps.json` / `job.json`
  - 编排明细：`pipeline_runs.steps` 恢复完整步骤（从 `steps.json` 导回 1 条，其余 37 条本就是全量），删除 `payload_path` 与读取合并逻辑
  - 记忆：回到 `job_state`（`update_state` 工具 + 执行前注入），观察型模板改回 `query_activity` + `update_state`，去掉 `read_file` / `write_file` 与 `context.memory`
  - 站内信落点回到 `/jobs?id=N`，回复不再带记忆文件；RAG 恢复「隐藏目录一律跳过」，去掉 `.agent` 例外与 `/runs/` 载荷判断
  - 删除的模块：`agentdir.go`、`aisession_files.go`、`aisession_store.go`、`aijob_artifacts.go`、`jobrun_file.go`、`pipeline_payload.go`、`session_sync.go` 及对应测试；`-sync-sessions` / `-sync-job-runs` 开关一并移除
  - 库结构：`jobs` / `job_runs` / `pipeline_runs` / `ai_sessions` 删掉 `file_id`、`artifact_path`、`payload_path`；`schema_migrations` 回到 23
  - 磁盘：`preview/cm/.agent`、`preview/cm/yiiewang/.agent` 已删除（共 4.3 MB / 141 个文件），数据先导回库再删
  - 校验：`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 与 `pnpm build` 全绿；抽查会话 12 个、消息 158 条、任务执行正文 64 条、编排 92 条均在库

- **`.agent` 目录完整重构：按对象组织 + 统一 12 位 file_id**
  - 结构：`jobs/<jobFileID>/{job.json, memory.md, runs/<runFileID>/{run.json, steps.json}}`、`pipelines/<fileID>.json`（仅独立编排）、`sessions/<fileID>.json`；一次执行的“结果 + 每步明细”进同一目录，不再分居 `jobs/` 与 `pipelines/` 两棵树
  - id 统一：`jobs` / `job_runs` / `pipeline_runs` 各加 `file_id`（迁移 `000025`，12 位 base32，`file_id <> ''` 的部分唯一索引）；会话 16 位统一成 12 位；主键不变（整数/UUID 仍是内部键，只用于文件名的是 `file_id`）
  - 域：个人任务 `<org>/<user>/.agent`、公共任务 `<org>/.agent`（取消 `_global`）；任务已删的孤儿执行落 `jobs/_orphan/<runFileID>/`
  - 新增 `job.json`（定义快照，执行后刷新，标注“以库为准”）与 `.agent/README.md`（首次写入时生成的一次性自述）
  - 执行结束写 `run.json`；编排过程写 `runs/<runFileID>/steps.json`（任务内）/ `pipelines/<fileID>.json`（独立编排）；读取仍走库里的 `artifact_path` / `payload_path`
  - 数据搬迁一次性完成：`scripts/migrate-agent-layout.py`、`scripts/migrate-run-artifacts.py`；本地 `moved=55/pruned=4` + `moved=12/skipped=46`，最终 65 个 `run.json`、10 个会话、6 个 `job.json`，`_global` 已删除
  - 顺带修正公共任务数据：`jobs.org_id = 0`（每日工作总结）改为所属机构，否则产物无处归属
  - 校验：`TestAgentLayout`（路径与 12 位命名）、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`、`TestJobRunArtifactWriteAndHydrate` / `TestJobRunArtifactGlobalRoot`（机构域读取）；`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 全绿

- **决策记录：观察型任务不预置**（2026-12-08）：明确由用户在 `/jobs` 点「模板 → 观察型」创建，服务端不在启动时幂等建任务。理由：创建即授权；启动预置会在未同意前消耗 token，且删除后会被重建。已写入 `docs/09` §7 判据第 4 条。本轮无代码改动

### Fixed

- **`run.json` 的步骤是转义字符串而不是结构化字段**：`jobRunFileRun.Steps` 原为 `string`，回填时直接塞了库里的 `steps_summary`（本身就是 JSON 文本），于是整段明细被二次转义成一个超长字符串，`output` 反而只剩「## 执行步骤」的骨架
  - 改为 `steps []slimStep`：每步只留 `id`/`uses`/`status`/`durationMs`/`attempt(s)`，`output`/`reasoning`/`log` 不重复进 `run.json`（明细在同目录 `steps.json`）
  - 执行结束时由 `writeRunArtifact` 用 `slimSteps(res.Steps)` 填充；`stepsSummary` 字段彻底移除
  - 存量 65 个 `run.json` 用 `scripts/normalize-run-json.py` 规范化：解析旧字符串 → 明细写 `steps.json` → `run.json` 换成骨架数组 → 旧 `output` 若是骨架则提升为该步真实正文（57 个转换、8 个本就无该字段、0 失败）
  - 校验：`TestRenderJobRunJSONStructure`（steps 是数组、无 `stepsSummary`、明细不重复）、`TestParseJobRunJSONToleratesLegacy`（旧文件仍可读）

### Changed

- **邮箱成为用户唯一键且必填**
  - 迁移 `000023_users_email_key`：现有邮箱统一小写去空格；空邮箱回填 `<name>@workbench.local`（本地 `admin` 已回填，可在设置里改）；建唯一索引 `idx_users_email`
  - `db.CheckEmail`：必填 + 格式校验（单个 `@`、域名含点、无空白），`NormalizeEmail` 统一小写；`ErrEmailRequired/ErrEmailInvalid/ErrEmailTaken`
  - `CreateUser` / `UpdateUserEmailByID` 强制校验并查重（`EmailTaken` 支持排除自己）；清空邮箱现在会被拒绝
  - 登录改为**只认邮箱**（`POST /api/login {email, password}`，大小写不敏感，不再需要 `orgId`）；`/api/set-password` 同样以邮箱定位账号，首次初始化新增 `email` 与可选 `name`（缺省取邮箱前缀）
  - `UpsertUser` 保留给种子/测试，内部派生 `<name>@seed.local`；生产初始化走新增的 `UpsertUserWithEmail`
  - 管理端：创建用户必填邮箱；改邮箱不能清空；冲突分别返回 `email already used`
  - 前端：登录表单改「邮箱」+ `type=email`；`authApi.login(email, password)`
  - 校验：`TestHandler_Login` / `TestHandler_LoginWithoutOrg` / `TestHandler_SetPassword_*` / `TestHandler_AdminCreateUser` / `TestHandler_AdminUpdateUser` 同步；删除已不可能出现的「无邮箱跳过邮件」用例

### Added

- **任务邮件抄送：直接在 users 表里选人**
  - `jobs.notify_json` 增加 `cc: [userID…]`（与 `email` 同结构），不新增关系表——抄送对象就是同组织的真实用户
  - 保存时校验：去重、排除本人、最多 10 人、必须同组织（`validateJobCC` + `db.CountOrgUsers`）
  - 投递时 `jobCCUsers` 解析：同组织 + 有邮箱才发；没邮箱的进审计 `cc.skipped`，不阻塞主收件人
  - 邮件：`schedule.UserNotifyEvent.CC` → `EmailNotifier.send(..., cc)`，逐个 `RCPT TO` + `Cc:` 头（仅定时任务结果邮件带，任务到期/提醒邮件仍只发本人）
  - 站内信：抄送对象各收一条 `抄送 · <任务名>` 的副本（`source=job_run`，可追溯）
  - 界面：`/jobs` 表单新增「邮件抄送」选择器（同组织用户，无邮箱的置灰），`PUT` 时随 `notify` 一起提交；用户目录接口 `GET /api/users/directory` 只回 id / 名字 / 是否有邮箱
  - 校验：`TestValidateJobCC`（同组织/本人/跨组织/超量）、`TestJobCCResolution`（有邮箱解析、无邮箱跳过）、`TestBuildMailCC`（Cc 头有无）、`TestCCInboxSubject`

- **任务定义的「能力别名」：`files` / `web_search` / `sandbox`**
  - 起因：MCP 工具名随部署变化（`mcp_exa-websearch_web_search_exa`、`mcp_tavily_*`），沙箱开关与否也影响 `run_code` 是否存在；模板里写死具体名字换机器就失效
  - `Server.expandToolAliases`：`files` → `read_file`/`write_file`/`search_files`/`list_dir`；`sandbox` → `run_code`（沙箱未启用则展开为空）；`web_search` → 所有 `mcp_*` 且名字含 `search` 的工具；其余名字原样保留（未知名仍由校验报 `unknown tool`）
  - 展开点：`validateAIJobDefinition`（工具白名单与 allowWrite）、`runLLMStep`（注入给模型的工具表）、`defHasWrite`（写副作用判定，别名含写工具时任务不自动重试）、`checkToolAllowWrite`（allowWrite 里的别名同样展开）
  - 观察型模板改用别名：`tools: [recall, query_activity, remember, files, web_search, sandbox]`、`allowWrite: [files, web_search, sandbox]`、`maxRounds: 8`；prompt 说明「需要外部信息用 web_search 核实、需要计算用 sandbox、结论要留档用 write_file」
  - 校验：`TestExpandToolAliases`（四类展开、不误带非检索 MCP、沙箱开关影响、去重与未知名保留）、`TestDefinitionWithToolAliases`（别名过校验、`files` 能授权 `write_file`、无 allowWrite 时拒绝）、`TestDefHasWriteWithAliases`（`files` 视为写）

### Changed

- **回退「过程数据文件化」：正文回到数据库，`/.agent` 目录不再使用**
  - 对话：重建 `ai_session_messages`（迁移 `000023`），从 `/.agent/sessions/*.json` 导回 **158 条消息**；`/api/ai/sessions` 回到「库里读正文、库里写正文」，文件写入与删除逻辑全部移除
  - 任务执行：`job_runs.output` 恢复写入与读取（4KB 截断），从 64 个 `run.json` 导回正文；不再写 `run.json` / `steps.json` / `job.json`
  - 编排明细：`pipeline_runs.steps` 恢复完整步骤（从 `steps.json` 导回 1 条，其余 37 条本就是全量），删除 `payload_path` 与读取合并逻辑
  - 记忆：回到 `job_state`（`update_state` 工具 + 执行前注入），观察型模板改回 `query_activity` + `update_state`，去掉 `read_file` / `write_file` 与 `context.memory`
  - 站内信落点回到 `/jobs?id=N`，回复不再带记忆文件；RAG 恢复「隐藏目录一律跳过」，去掉 `.agent` 例外与 `/runs/` 载荷判断
  - 删除的模块：`agentdir.go`、`aisession_files.go`、`aisession_store.go`、`aijob_artifacts.go`、`jobrun_file.go`、`pipeline_payload.go`、`session_sync.go` 及对应测试；`-sync-sessions` / `-sync-job-runs` 开关一并移除
  - 库结构：`jobs` / `job_runs` / `pipeline_runs` / `ai_sessions` 删掉 `file_id`、`artifact_path`、`payload_path`；`schema_migrations` 回到 23
  - 磁盘：`preview/cm/.agent`、`preview/cm/yiiewang/.agent` 已删除（共 4.3 MB / 141 个文件），数据先导回库再删
  - 校验：`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 与 `pnpm build` 全绿；抽查会话 12 个、消息 158 条、任务执行正文 64 条、编排 92 条均在库

- **`.agent` 目录完整重构：按对象组织 + 统一 12 位 file_id**
  - 结构：`jobs/<jobFileID>/{job.json, memory.md, runs/<runFileID>/{run.json, steps.json}}`、`pipelines/<fileID>.json`（仅独立编排）、`sessions/<fileID>.json`；一次执行的“结果 + 每步明细”进同一目录，不再分居 `jobs/` 与 `pipelines/` 两棵树
  - id 统一：`jobs` / `job_runs` / `pipeline_runs` 各加 `file_id`（迁移 `000025`，12 位 base32，`file_id <> ''` 的部分唯一索引）；会话 16 位统一成 12 位；主键不变（整数/UUID 仍是内部键，只用于文件名的是 `file_id`）
  - 域：个人任务 `<org>/<user>/.agent`、公共任务 `<org>/.agent`（取消 `_global`）；任务已删的孤儿执行落 `jobs/_orphan/<runFileID>/`
  - 新增 `job.json`（定义快照，执行后刷新，标注“以库为准”）与 `.agent/README.md`（首次写入时生成的一次性自述）
  - 执行结束写 `run.json`；编排过程写 `runs/<runFileID>/steps.json`（任务内）/ `pipelines/<fileID>.json`（独立编排）；读取仍走库里的 `artifact_path` / `payload_path`
  - 数据搬迁一次性完成：`scripts/migrate-agent-layout.py`、`scripts/migrate-run-artifacts.py`；本地 `moved=55/pruned=4` + `moved=12/skipped=46`，最终 65 个 `run.json`、10 个会话、6 个 `job.json`，`_global` 已删除
  - 顺带修正公共任务数据：`jobs.org_id = 0`（每日工作总结）改为所属机构，否则产物无处归属
  - 校验：`TestAgentLayout`（路径与 12 位命名）、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`、`TestJobRunArtifactWriteAndHydrate` / `TestJobRunArtifactGlobalRoot`（机构域读取）；`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 全绿

- **会话正文不再入库：文件成为唯一事实来源（不做兼容）**
  - 迁移 `000022_drop_session_messages` 删除 `ai_session_messages`；`ai_sessions` 只留 `title`/`file_id`/时间/`summary`/`summary_upto`
  - 消息读写迁到 `server/aisession_store.go`：`PUT /messages` 在文件上做增量（按 `clientMsgId` 覆盖/追加、`truncateAfter` 截断、锚点不存在回 404），写完再刷 `updated_at`；`GET` 详情从文件读正文
  - 列表与压缩摘要仍走库（小字段）；活动查询 `chats` 改为「按 `updated_at` 收窄会话 → 读文件里的 user 消息」
  - `DeleteAISession` 只删元数据，文件由 `removeSessionFile` 删；`CreateAISession` 返回 `(id, fileId)`
  - 修一个越权写风险：`userRootByOwner` 在属主被删除（`GetUserNames` 返回空名）时不再退化成 `preview/<org>/`，回填时按「跳过」计数
  - 存量已于本地库执行：`sessions: total=11 written=9 skipped=2 failed=0`（2 个属主已删除）；顺带清掉误写到 `preview/cm/.agent` 的 2 个文件与 1 个孤儿文件
  - 校验：`TestAISessionCRUD`/`TestAISessionSummaryAndTouch`（元数据与 touch 语义）、`TestApplyMessageUpsert`（追加/覆盖/截断/锚点未命中/不改入参）、`TestHandler_AISessionMessages`（接口层往返与 404）、`TestSessionFileLifecycle`、`TestBackfillSessionFiles`

- **存量会话回填 + 维护开关 `-sync-sessions`**
  - `./workbench -sync-sessions`：只做回填，不启动 HTTP/调度，打印 `total/written/skipped/failed`；实现为 `server.BackfillSessionFiles`（复用 `syncSessionFile`，幂等，重复执行只覆盖不新增）
  - 新增 `db.ListAISessionRefs`（跨用户取会话定位信息）与 `syncSessionFile`（返回相对路径，接口与回填共用）
  - 已在本地库执行：11 个会话 → `/.agent/sessions/<fileId>.json`（43KB–435KB），`fileId` 由迁移 `000021` 回填
  - 校验：`TestBackfillSessionFiles`（全量写入、文件数与后缀、二次执行幂等）

- **会话文件改用短 ID 命名（不再用标题）**
  - 迁移 `000021_session_file_id`：`ai_sessions.file_id`（存量用 `randomblob(8)` 回填并建唯一索引）；新会话由 `newSessionFileID()` 生成 12 位小写 base32（字符集去掉 `l/o/0/1`，60 bit 熵）
  - 文件路径 `/.agent/sessions/<fileId>.json`；标题继续留在 JSON 的 `name` 里，随时可改而不影响文件名；`fileId` 同时下发到接口与文件内容
  - 早期按标题命名的 `<id>-<slug>.md` / `.json` 在下次写入时清理
  - 校验：`TestNewSessionFileID`（定长、字符集、千次不重复）、`TestSessionDataPath`（用 fileId、缺失退化为数字 id）、`TestSessionFileLifecycle` 同步更新

- **过程数据根目录改名并隐藏：`/.agent/`（原 `/workbench/`）**
  - 名字与仓库/产品重名容易混淆，改为点号开头；命中 `server.hidden: [".*"]` 默认不出现在文件树
  - `/api/tree` 新增 `showHidden=1`；侧栏头部加「眼睛」按钮切换，偏好存 `localStorage['wb-show-hidden']`，切换后整树重载（`treeStore.reset()` 后重读根）
  - 开关状态可见化：按钮加激活态（`.icon-btn.active`，紫色描边）、`aria-pressed`、title 标注当前状态；切换后 toast 反馈，且当 `/.agent` 尚未生成时提示「还没有内容，跑一次任务或发一条消息后出现」——避免"点了没反应"的误判
  - 目录结构：`jobs/<id>-<slug>/{memory.md,runs/<runId>/output.md}`、`pipelines/<runId>/steps.json`、`sessions/<id>-<slug>.md`、`skills/`（预留）
  - **对话写入文件（不再是"预留导出"）**：会话消息保存成功后覆盖写 `/.agent/sessions/<id>-<slug>.json`，压缩后同步更新，删除会话时一并删文件；库仍是唯一事实来源，文件是镜像
  - **格式为 JSON 而非 Markdown**：`{schema:"workbench.conversation", schemaVersion:1, exportedAt, data:{conversation:{id,name,createdAt,lastMessageAt,summary,summaryUpto,messageCount,messages[]}}}`；`messages[]` 保留 `role` / `content` / `clientMsgId` / `createdAt` / `extras`（工具调用、引用文件等），比 Markdown 保真且可被程序再消费（导出、迁移、切片）。消息读取补 `createdAt`；旧版 `.md` 镜像在下次写入时自动清理
  - 索引与感知口径：`memory.md` 与 `sessions/*.json` 进 RAG；`pipelines/**` 与 `**/runs/**` 跳过；`query_activity(files)` 额外跳过会话镜像（每条消息都在变，不算「动静」）
  - 修一个隐藏目录带来的回归：RAG 遍历原本跳过所有点号目录，会让 `/.agent` 里的记忆与对话永不进索引；抽出 `shouldSkipEntry` 对 `.agent` 开例外（其它点号目录仍跳过），并补 `TestShouldSkipEntry` / `TestProcessPayloadPath`
  - 校验：`TestRenderSessionMarkdown`（标题/摘要/角色映射/空消息跳过）、`TestSessionDataPath`、`TestSessionMarkdownLifecycle`（落盘内容与删除）；`TestWorkbenchLayout` 等路径断言同步到 `/.agent`

- **用户工作区目录规范：过程数据统一收敛到 `/workbench/`**
  - 布局：`/workbench/jobs/<id>-<slug>/memory.md`、`.../runs/<runId>/output.md`、`/workbench/pipelines/<runId>/steps.json`，`sessions/` 与 `skills/` 预留
  - 记忆路径改由系统生成（`context_json.memory` 可覆盖），执行前注入 prompt；模板不再写死 `/memory/...`（该目录是用户自己的笔记，已有真实内容，不混入系统数据）
  - RAG 跳过载荷子树（`pipelines/**`、`**/runs/**`），`memory.md` 照常索引；`query_activity(files)` 同样跳过，避免执行明细淹没真实改动
  - 新增 `workbench_dir.go`（路径构造 + `isProcessDataPath` / `isProcessPayloadPath`）；旧路径函数删除
  - 校验：`TestWorkbenchLayout`、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`，并更新受影响的产物路径测试

- **编排运行明细外置（P1 收尾）**：`pipeline_runs.steps` 只留摘要，`output` / `reasoning` / `log` 写文件
  - 迁移 `000020_pipeline_payload_path` 加 `payload_path`；落库闭包改为「摘要 JSON + `/runs/_pipeline/<runId>/steps.json`（8MB 上限）」
  - 读侧 `hydratePipelineRun`：详情与 SSE 首帧按 `payload_path` 合并明细回来；文件缺失/损坏时退回摘要，不报错——前端结构不变，无需改动
  - 收益：列表与轮询不再搬运大字段；单步日志可在文件浏览器里直接看、RAG 可索引
  - 校验：`TestSlimSteps`（摘要不含 output/reasoning/log、保留 id/status/耗时）、`TestPipelinePayloadRoundtrip`（落盘→合并→删文件后退回摘要）

- **写入能力抽出共用层 `fsWriteUnder`，AI 工具与任务执行共用同一套路径规则**
  - `pathfs.go` 把 `resolveUserPathSafe` / `ensureUserDir` 拆出以 root 为参数的 `resolvePathUnder` / `ensureDirUnder`（iris 版变成薄壳），新增 `fsx.go` 的 `fsWriteUnder(root, path, content, maxBytes)`：路径归一 → 逐级建目录（每层校验真实路径在根内）→ 写文件，返回 `{Path, Bytes, Overwritten}`
  - `write_file` 改为调用它，行为不变（256KB 上限、错误文案、`overwritten` 标记、RAG 索引钩子都保持；`gofmt`+全量测试通过即验证）
  - 任务执行产物落盘：`/runs/<jobID>-<slug>/<runId>/output.md`，上限 512KB；空跑（`SKIP`）与空输出不写；写失败只记日志，不影响任务成败；落盘路径进 `job.run.finish` 审计的 `artifact` 字段
  - `artifactSlug` 只保留字母数字/中文/`-_`，截断 24 字符，空名退化为 `job-<id>`
  - 校验：`TestFsWriteUnder`（多级建目录、归一、覆盖标记、上限、非法名、穿越拒绝）、`TestRunArtifactPath`、`TestWriteRunArtifact`（落盘内容、空跑/空输出不写）

- **「回复」把记忆文件挂进对话（第 3 步，闭环）**
  - `POST /api/inbox/{id}/reply` 新增返回 `memoryPath`：从消息 `link`（`/file#/<编码路径>`）反解，只认这一种形态，其它返回空
  - 前端回复时把该路径塞进 `workbench:ai-prefill` 的 `files`；`AiChat` 收到后并入 `pendingCtxFiles`（去重），用户直接提问即可让模型读到任务写的那份记忆
  - 对话侧写回沿用现有 `write_file`（需审批）；任务下一轮 `read_file` 读到的就是改过的内容——**改记忆 = 给 agent 下指令**
  - 校验：`TestMemoryPathFromLink`（编码/未编码/空/坏转义/非文件落点）、既有 `TestInboxReply` 与 `TestJobInboxLink` 保持通过

- **站内信落点指向记忆文件（第 2 步）**
  - 任务 `context_json.memory` 存记忆文件路径；有值时站内信 `link` 直接打开该文件（`/file#/<url 编码路径>`），正文末尾补一行「记忆：/memory/xxx.md（本轮结论已写入，点标题可直接打开）」
  - 无记忆文件的任务仍回 `/jobs?id=N`；空跑（`SKIP`）不投递也不改落点
  - hash 构造与前端 `getHashPath()` 对齐：`#/` 自带一个前导斜杠，所以编码前先去掉路径首 `/`，`decodeURIComponent` 后正好是绝对路径（否则会变成 `//memory/...`）
  - 观察型模板预填 `memoryPath=/memory/daily-observe.md`，随表单回落 `context.memory`
  - 校验：`TestJobMemoryPath`（解析容错）、`TestJobInboxLink`（无记忆回任务详情、有记忆可逆编解码、前导斜杠不重复）

- **任务记忆改为文件承载（`/memory/*.md`），DB 只留控制字段**
  - 观察型模板改造：cron `0 */2 * * *`、`tools: [read_file, query_activity, write_file]`、`allowWrite: [write_file]`、记忆文件 `/memory/daily-observe.md`；prompt 规定「先读记忆 → 查动静 → 无新结论输出 SKIP 且不写文件 → 有结论则追加记忆并输出 ≤4 行」
  - 理由：文件已有沙箱/浏览器/RAG/对话引用，「人改文件 = 给 agent 下指令」；`job_state` 只保留 `status`/`iteration`/`meta`（游标、配额），因为调度正确性不能交给模型写文件
  - 引导卡与模板说明同步（每 2 小时、记忆文件路径、除记忆外不写）
  - 校验：`TestObserveTemplateDefinition`（三工具在表内、Definition 可过保存校验、未知工具在保存期被拒）；`go test -tags sqlite_fts5 ./...` 与 `pnpm build` 通过

- **`/jobs` 观察任务引导（能力铺路，不替用户决定）**
  - 列表顶部出现一条引导卡，条件：当前没有任何任务的 Definition 把 `query_activity` 当工具、且未被手动忽略、且没在搜索
  - 卡片说明「让我每天读一遍最近的动静，只在有结论时发站内信；预算 3 条/天、夜间不打扰」，两个动作：`暂时不用`（写 `localStorage['wb-observer-hint']=1`，之后不再出现）/ `创建观察任务`
  - 「创建观察任务」跳 `?id=new&tpl=observe`，新建表单直接套用「观察型」模板（不新增页面、不预置任务）；保存后 URL 的 `tpl` 参数被清掉
  - 模板 prompt 改为管家口吻（同事发消息式：一句结论、不寒暄、不列长清单），仍保留 `SKIP` 契约
  - 校验：`pnpm build` 通过；检测条件走 `definition.steps[].with.tools` 结构判定，不依赖任务名

- **任务完成时间 + 日历按完成日收窄**（已完成的任务不再铺到原定截止日）
  - 新增列 `tasks.completed_at`（迁移 `000019_task_completed_at`）：`status` 迁到 `done` 时写一次，已完成任务再保存其它字段**不刷新**，迁出 `done` 清空；存量的已完成任务按 `updated_at` 近似回填
  - `TaskItem.CompletedAt` 随列表/详情下发（`completedAt`）；`AddTask` 直接建成 done 也会带时间
  - 前端 `taskSpanEnd(t)`：已完成且有完成时间 → 结束日取 `min(due, 完成日)`；无 `due` → 收到完成日；完成日晚于截止 → 仍按 `due`；缺完成时间/未完成 → 原逻辑不变
  - 日历的 5 处跨度计算（周甘特取数、轨道打包排序、甘特条宽度、覆盖日期、时间轴裁剪）统一改走该函数
  - 校验：`TestTaskCompletedAt`（写入 / 重复保存不刷新 / 迁出清空 / 直接建成 done）；`taskSpanEnd` 用 5 组样例验证（含「完成早于截止」「无 due」「完成晚于截止」「缺完成时间」）
  - 说明：`updated_at` 在改标题、调优先级、拖排序时都会变，所以不能顶替完成时间

- **原型合并页 `frontend/prototype/index.html`**：把 10 份独立原型（桌面深/浅、移动三套、Todo 月视图/看板/日历、编辑弹窗两份）合成一页，顶部导航跳转
  - 各原型样式按作用域重命名（`.p1` … `.p10`），`:root` 令牌、`body` 复位、`*` 重置都收敛在各自作用域内，互不覆盖
  - 合并前做了三处等价改写：`position: fixed` → `absolute`（浮层/弹窗不再盖住整页）、`min-height:100vh` → `0`、`id` 加 `pN-` 前缀并同步 `url(#…)` / `href="#…"` / `for="…"`（跨节不会再撞 `uid`、`ringGrad` 这类同名 id）
  - 原文件全部保留，可单独打开对照；合并页只做展示，不替代源文件
  - 校验：headless Chrome 逐节渲染（深色桌面、浅色桌面、移动端、编辑弹窗），确认样式不串味、弹层不溢出；`grep` 确认合并页无重复 id

- **定时调度系统**（`internal/schedule`，`schedule.enabled` 开启，默认关闭）：cron 引擎 + 进程内事件总线（ebus）+ 订阅式通知渠道，三层解耦——定时触发、事件分发、投递通道各自独立，未来 webhook/站内信只需新增订阅者：
  - **手写 cron 引擎**（零依赖）：标准 5 段表达式（分 时 日 月 周），支持 `*`、`*/n` 步进、`a-b` 区间、逗号列表与英文别名（`wed`/`nov`）；预编译为 5 个 bitset，每分钟整点对齐 tick 后 O(1) 匹配；日/周均受限时取 Vixie cron 并集语义；表达式配置错误启动即失败（fail fast）
  - **EventBus**：topic → handlers 发布订阅；Publish 为每个 handler 起独立 goroutine（发布方不阻塞），handler panic recover 不影响总线与其他订阅者
  - **TodoDueScan 内置 job**（`todo_due_cron` 默认每 5 分钟）：全库扫描 `due <= today && status != done` 的任务 → 逐条经 `notify_log` 表去重（同任务同天只提醒一次：截止日当天 + 逾期每天各一次，`INSERT OR IGNORE` + 受影响行数判断，无竞态窗口）→ 发布 `task.due` 事件；任务完成后自然停止提醒
  - **邮件通知渠道**（`internal/notify`，`notify.email.enabled` 开启）：`EmailNotifier` 订阅 `task.due`，向**任务归属用户**的邮箱投递（含任务标题/截止日/逾期天数/优先级/进度）；SMTP 587 STARTTLS（`net/smtp`，465 出站常被云厂商干预故不使用），授权码走环境变量 `EMAIL_PASS`；UTF-8 base64 编码正文/主题（RFC 2045 76 字符折行）；用户未设邮箱跳过记日志，投递失败不影响其他事件
  - 时区支持（`schedule.timezone`，IANA 名，默认 Asia/Shanghai）；单测覆盖表达式解析/匹配/非法输入、总线分发与 panic 隔离、去重扫描（当天去重/次日重发/逾期天数）、邮件内容与报文组装
- **AI 事件总线工具**（Agent 与事件系统打通）：
  - `list_events`（只读）：总线内省——`KnownTopics` 注册表（topic → 用途说明）+ 实时订阅者数，AI 据此了解可触发什么
  - `notify_user(subject, body)`（写类，走审批）：向当前用户发布 `user.notify` 自定义通知事件 → EmailNotifier 订阅并按用户邮箱投递；发布异步（受理即返回），用户未配置邮箱时跳过记日志
- **用户邮箱字段**（迁移 000008：users 加 `email` 列 + `notify_log` 去重表）：通知投递目标。admin 用户管理创建/编辑支持邮箱（格式校验）；用户自助修改接口 `POST /api/profile/email`（空串 = 清空不再接收提醒），移动端「我的」页提供编辑入口；`userinfo` 聚合接口携带 email
- **AI 工具调用（Agent 模式）**（`config.yaml` `ai.tools: true` 或环境变量 `AI_TOOLS=true` 开启，默认关闭保持纯对话；要求上游模型支持 function calling）：`/api/ai/chat` 从透传代理升级为服务端 Agent 循环——模型可调用 4 个内置工具（`list_dir` 列目录 / `read_file` 读文件 / `list_tasks` 查任务 / `create_task` 建任务），后端执行并把结果以 tool 消息回传模型继续决策，最多 5 轮（防无限循环）：
  - 安全：工具一律在后端执行，文件路径复用 `resolveUserPathSafe` 沙箱校验（safeJoin + EvalSymlinks），前端只做展示；工具结果限长 32KB（防撑爆上下文）、执行 panic 兜底转为错误结果回传模型
  - 流式解析：`tool_calls` 分片按 index 累积（id/name 首片携带、arguments 逐片拼接）；中间轮上游 `data: [DONE]` 抑制、最终轮统一补发（否则前端提前断流）；流已开启后上游再失败改走 SSE `error` 事件（HTTP 状态码已不可改）
  - SSE 协议扩展：新增 `event: tool_call` / `tool_result` / `error` 自定义事件
  - 前端：消息气泡内可折叠工具调用卡片（工具名/参数摘要/执行结果 JSON，执行中闪烁、出错红框），PC 面板与移动端共用新组件 `ToolCallList`；会话历史保留工具上下文（`toPayloadMessages` 展开为 assistant(tool_calls)+tool(结果) 序列回传，多轮对话模型可见自己调过什么）；`/api/ai/status` 新增 `tools` 字段
  - 消息校验扩展：role 支持 `tool`，assistant 带 `tool_calls` 时 content 允许为空；新增流式分片拼接/[DONE] 抑制/断开/校验单测
- **AI 写类工具与审批机制（Human-in-the-loop）**：Agent 模式新增 2 个写工具——`write_file`（写/覆盖文件，父目录须已存在，内容限 256KB）与 `update_task`（更新已有任务，先读现有任务再合并改动字段——db 层 UpdateTask 为全字段覆盖写，防未提供字段被清空）；写工具执行前必须经用户确认：
  - 跨请求协调：SSE 对话流发 `approval_request` 事件后阻塞等待，用户经 `POST /api/ai/approval {id, approved}`（独立 HTTP 连接）提交决定，`aiApprovalHub`（channel + 一次性条目 + 用户绑定）接通两条连接；审批 ID 直接复用上游 tool_call ID
  - 安全：审批绑定发起用户（归属校验通过才消费/删除条目——陌生人请求无法作废他人审批）、一次性语义（重复提交失败）、60s 超时视为拒绝、客户端断开（关面板/停止生成）自动作废不执行
  - SSE 新增 `approval_request` / `approval_resolved` 事件；拒绝/超时以说明性结果作为 tool 消息回传模型，由模型向用户解释原因后继续对话
  - 前端：工具卡片待确认态显示「批准/拒绝」按钮与状态徽标（待确认/已批准/已拒绝/已超时），本地先更新防重复点击、提交失败回滚可重试；中断生成时未决审批定格为已拒绝；PC 面板与移动端共用 `ToolCallList`
  - 新增审批协调器单测（决定传递/归属校验/一次性/作废语义），首版实现"先删后校验归属"的缺陷由测试暴露后修复
- **回复时序渲染与过程折叠**：Agent 多步回答从"类别堆叠"（工具卡片全在顶部）改为按发生顺序的时间线——思考 → 调工具 → 分析结果 → 继续调工具 → 最终回答。消息新增 `steps` 时序数组（SSE 回调按序追加，相邻同类增量合并），渲染时连续过程步骤归入可折叠"思考与工具调用"块（标题显示工具步数，流式执行中默认展开、完成后折叠，手动 toggle 覆盖），正文片段独立渲染（中间轮说明文本自然穿插在过程块之间）；旧会话快照无 steps 时从扁平字段归一化重建，历史回看不受影响；原思考过程独立折叠条移除（并入过程块）。PC 面板与移动端同步
- **RAG 引用编号悬浮预览**：正文中模型标注的 `[n]` 引用编号渲染为可悬浮的角标元素——hover 显示浮动卡片（文件路径可点击跳转 + 起始行号 + 命中原文片段，可滚动），不用展开底部引用列表即可核对出处。实现：`linkRagRefs` 对渲染后 HTML 做 DOM 后处理注入 `data-*`（跳过代码块、编号前字符边界检查排除 `a[1]` 数组下标误伤、超编号的幻觉引用不处理）；全局单例 `RagRefTooltip` 组件 document 级委托（PC/移动共用，z-index 高于剧场模式）；底部"引用来源"列表同步简化为仅文件清单（编号/路径/行号可点击），原文详情收敛到悬浮卡片一处；跳转逻辑提取共用 `lib/ragNav.ts`
- **AI 面板剧场模式**：面板头部新增切换按钮——开启后面板脱离右下角锚定，视口居中放大（宽 `min(1100px, 100vw-80px)`、高 `min(820px, 100vh-60px)`），背景可见不遮挡全屏；Esc 或再点按钮退出；移动端不提供（面板本就近乎全宽），窗口缩到移动断点自动退出剧场态；宽度拖拽在剧场模式下隐藏（尺寸由视口决定）
- **Agent 工具 `search_files`（语义检索）**：模型可按自然语言问题主动检索用户文件（query + topK≤10），返回带路径/起始行号/原文的片段列表——检索片段不足以回答时模型换关键词多轮检索，替代此前"猜路径盲调 read_file"的失败模式（RAG 未启用时返回明确错误）
- **Agent 系统提示补检索纪律**：文件内容类问题优先用语义检索片段；不够时 search_files 换关键词，read_file 只用于已确认存在的具体文件
- **Agent 系统提示加停止准则（用户实测：多轮对话中反复 search_files"确认细节"）**：新增规则——本会话已检索到/已读取过的内容视为已知，足以回答时直接总结作答，不为确认细节反复检索；只有关键内容确有缺口才再检索，同一问题换关键词不超过两次
- **RAG 全量重建进度可观测**：`GET /api/ai/reindex/status` 返回进度快照（running/total/processed/indexed/skipped/failed/currentPath/startedAt/updatedAt，保留最近一次已完成记录）；`ReindexTree` 重构为"先收集后处理"两阶段——预扫描全部可索引文件得到准确 total（进度分母），处理阶段逐文件更新快照并每 20 个输出周期日志（`rag: reindex progress`，tail 日志可观测）。快照按 org:user 维度互斥存取，多用户并发互不覆盖
- **RAG 文件级摘要卡（两层索引，可选）**：`ai.embedding.digest_model` 配置 flash 级小模型——索引时为每个文件生成语义摘要卡（是什么/核心内容/关键点，80~150 字），作为特殊块（`chunk_index=-1`）与原文块**同表共存、同等参与 KNN 检索**（表结构零迁移）：宏观问题（"这个项目怎么做的"）命中摘要卡，token 极省且无源码噪音；细节问题（"那行配置具体怎么写"）继续走原文块 + 引用行号定位。摘要只在文件内容变化时重新生成（hash 幂等保证），生成失败降级只索引原文块；输入截 3000 字控制成本。Env: `AI_EMBEDDING_DIGEST_MODEL`
- **RAG LLM 相关性预判（可选）**：`ai.embedding.judge_model` 配置 flash 级小模型（如 deepseek-flash，复用 embedding 网关的 base_url/api_key 走 /chat/completions）——检索命中过完距离阈值后，把问题 + 候选片段（各截 300 字）一次调用批量判断实际相关性（结构化输出相关编号），拦住阈值拦不住的语义无关命中（中文 embedding 空间各向异性）。判断标准写明"仅主题相近、词面重合但答非所问的不算"；失败/超时降级保留阈值结果（预判不拖垮对话可用性）；模型明确判定全不相关返回空（有效结论）；留空 = 关闭。Env: `AI_EMBEDDING_JUDGE_MODEL`

### Fixed

- **AI 对话刷新后不自动恢复上一次会话**：点「新对话」设置的 sessionStorage 标记（`NEW_CHAT_FLAG`，语义"用户明确要空白"）在后续新提问落库后从不清除——同一浏览器 tab 内只要点过一次"新对话"，之后刷新页面就永远不自动恢复历史（尽管库里有最新会话）。修复：`persistSession` 成功保存后清除标记（新内容已产生，空白语义失效；标记只在"明确开了新会话且还没说话"时有效）
- **已完成任务的"计划开始"提醒仍发邮件**：`ScanTimeReminders` 的 due 条件早有 `status != 'done'` 过滤，但 start（scheduled_time 到点）条件没有——已完成任务到了计划开始时刻照样投递提醒。改为整查询统一 `t.status != 'done'`；顺带修正注释（两条件同时命中实际只返回一行、start 优先，原注释称"返回两行"与实现不符）
- **刷新后 token 消耗丢失**：`persistSession` 的防重入竞态——流末的最终保存（含 usage）恰逢节流保存进行中时被 `if (persisting) return` 直接丢弃，库停留在无 usage 的中途快照。改为排队补一轮：被挡时置队列标记，当前保存完成后自动重存拿到最新数据（含 usage 与最后的增量）
- **中断的回复没有重新生成按钮（用户实测：中断发生在思考/工具阶段时操作行消失）**：操作行显示条件依赖 `m.content`，中断在思考/工具阶段时正文为空 → 连保存/复制也没有，用户只能重新手打问题。修复：① 新增 `hasReplyContent`（正文/思考/工具/时序步骤任一存在即算有产出），重新生成按钮条件放宽——中断消息可直接点 ↻ 重问；② 流结束兜底放宽为"无正文即补"（此前有工具调用时不补"（已中断）"，中断发生在工具阶段时气泡只有一个思考折叠条、看不出被打断）
- **流式中断后对话卡死（用户实测：中断的空 assistant 消息导致后续提问整体 400 "content is empty"）**：两条路径漏兜底——① 上游静默断流（EOF 无内容不抛错）时 content 为空落库（`（已停止）`兜底只在 catch 分支）；② 流式中途的节流持久化已把空 assistant 写进会话，中断后残留。修复：finally 统一兜底（content 空且无工具调用 → 补"（已中断）"文本步）；`toPayloadMessages` 跳过空 assistant（历史脏数据不再发给上游，存量会话无需手动清理即恢复可用）
- **ragclean 直连 go run 报 no such module: fts5**：FTS5 是 mattn 驱动的编译期 build tag，Makefile 的 build/test 已统一携带但独立 go run 入口天然缺 tag。加 `make ragclean [ARGS=--reset]` target 统一携带（tag 管理收敛 Makefile 一处），工具头注释同步更新
- **FTS5 段式存储惰性删除（与 vec0 同款，用户实测 --reset 后仍占 18.5MB）**：FTS5 的 DELETE 是标记式删除，VACUUM 只回收空闲页、影子表内已删数据仍占页——`--reset` 改为整表 DROP；启动时 `EnsureFTS` 自动重建（表缺失即建 + 回填存量，与 EnsureVecIndex 双信号思路一致），FTS 重建失败仅降级纯向量不挡 RAG。实测 --reset 后 18.5MB → 404KB
- **短问题跨话题歧义命中（用户实测："v5 版本怎么使用"命中另一项目的 v5 报告）**：短 query 的指代（"v5"指 minibridge 的 v5）依赖对话上下文，孤立检索会命中库中其他项目的话题相近内容，且向量/关键词两路同时命中被 RRF 加权放大。修复：当前问题 <30 字时拼接上一条 user 消息前缀（80 字）补充语境（"minibridge 是什么 v5 版本怎么使用"可精确命中 minibridge/README）；引用来源列表改为**只展示模型实际引用的片段**（正文出现对应 `[n]` 才显示）——检索命中 ≠ 被引用，模型判定无关忽略的命中不再上墙
- **RAG 索引清理工具 `scripts/ragclean.go`**（`go run` 单文件，build tag ignore 不参与常规构建）：系统 sqlite3 CLI 缺 vec0 模块无法直接操作虚拟表，本工具复用项目驱动（mattn + sqlite-vec）执行。两种模式：默认按排除规则清垃圾；`--reset` 全量重置——**vec0 v0.1.6 的 DELETE 是标记失效位的惰性删除，向量 blob 空间不回收**（实测 3.3 万垃圾块删除后 196MB blob 残留、VACUUM 无效），只有 DROP 整表重建才能真正释放（实测 251MB → 352KB）。重置后服务启动自动重建空表（EnsureVecIndex），reindex 重新灌入
- **ragclean --reset 后 reindex 全部失败（用户实测：`file_index_state` 全空）**：`--reset` 只 DROP 了 vec0 表但残留 `rag_meta` 的维度记录，`EnsureVecIndex` 见"维度一致"误判表已存在而跳过建表，后续写入全部 no such table。修复：一致性判定改为**双信号**（meta 记录与表实际存在缺一即重建），表缺失重建时顺带作废 `file_index_state`（防 hash 命中跳过导致向量永远缺失）；工具 `--reset` 同步清 meta。新增回归用例（DROP 表 + meta 残留 → 自动重建可写）
- **RAG 误索引依赖/隐藏目录**（用户实测：reindex 逐个向量化 `.venv` 里的 site-packages）：遍历排除规则——隐藏目录（`.` 前缀，覆盖 .venv/.git/.idea）与依赖/构建目录（node_modules/\_\_pycache\_\_/vendor/target）整个子树跳过；隐藏文件（.env/.gitignore 等）同步排除（Indexable 层，上传钩子一致生效）。依赖产物无知识价值且数量庞大（一个 .venv 上千文件，纯浪费 embed 费用）
- **RAG HTML 索引正文提取（去标签噪音）**：`.html`/`.htm` 此前按源码原样切分——`<div>`/`<style>` 等高频标签污染 embedding 向量（检索质量下降）且浪费注入 token。索引前经 `golang.org/x/net/html` 提取可见正文：跳过 script/style/svg 等无语义子树，`<head>` 只取 `<title>`（页面主题锚点），块级元素空行分段（与 chunker 段落边界天然对齐）、行内文本空格拼接；提取后文本与源码行号无法映射，HTML 命中的引用行号记 0（跳转只打开文件不定位行），代码/markdown 类行号定位不受影响；文件变更检测仍用原始内容 hash（提取消耗不影响幂等）。顺带修复 chunk_test 一处 vet 格式错误；依赖锁定 go 1.25 兼容版本（x/net v0.43.0）
- **RAG 全量索引不覆盖符号链接**（用户实测：软链目录整个子树零索引）：`filepath.WalkDir` 默认不跟随符号链接，链接到别处的目录（如 blog_example）被静默跳过，而文件浏览器/AI read_file 在 `allow_symlink=true` 下能正常访问——同一文件"能读却搜不到"。`ReindexTree` 改为自写递归遍历：跟随开关与 `server.allow_symlink` 语义一致（关闭时严格限定根内、链接条目跳过），跟随时解析真实路径去重防循环链接（A→B→A 死循环），索引路径记用户视角的链接侧路径，内容读真实文件
- **RAG 检索相关度阈值过滤**：KNN 没有"不相关"概念——问天气这类库中完全没有相关内容的提问，也会返回"距离最近的 topK 个垃圾片段"（截图案例：天气问题引用了 5 个测试报告）。`ai.embedding.max_distance`（默认 0.9，归一化向量 L2 距离 ≈ 余弦相似度 0.6）以上的命中直接丢弃，KNN 按距离升序返回故首个超阈值即可截断；`rag_hits` 事件与注入 prompt 同源过滤。中文 embedding 空间各向异性（无关文本距离普遍 <1.0），首版默认 1.1 实测拦不住无关命中，收紧至 0.9；`rag: context injected` 日志同步输出每条命中的实际 distance（阈值调参依据）。Env: `AI_EMBEDDING_MAX_DISTANCE`
- **RAG 全链路自查优化（6 项）**：① chunker 超长段切分的行号统计 O(n²)——无空行的 MB 级单行文件（minified js）索引卡死，改为增量计数 O(n)（含句子边界回退时 [cut, i] 换行的补偿计算）；② CodePreview 行定位用 scrollIntoView 会连带滚动整个页面，改为仅滚代码容器自身（rect 差值计算居中）；③ 定位请求 pendingLocate 在切换 tab 时不丢弃，旧文件的定位会错误落到新文件上；④ RagRefTooltip 状态/委托从实例级闭包提升为模块级单例（双实例共存时后挂载实例的 handler 未注册、tooltip 失效），实例卸载改引用计数；⑤ search_files 工具 topK=10 全中文长块逼近 32KB 工具结果上限（超限整个结果变错误提示），片段截断 500 字；⑥ RAG 检索 query 无长度限制（超长问题直发 embedding API 可能 4xx），截断 2000 字
- **Agent 工具轮次用尽后"只有工具卡片没有回答"**：达到 5 轮上限时模型往往仍在请求调工具，被掐断后直接补发 [DONE]，整次回答零文本。改为上限轮不再携带 tools（模型只能文本输出），并在进入上限轮前注入 system 提示"轮次已达上限，基于已获得的工具结果直接回答，不足部分明确说明"

- **AI 对话流式期间"思考过程"无法滚动**：每个 reasoning/正文增量回调都无条件把消息列表拉到底部（每秒数十次），用户展开思考过程往上滚立即被拉回底部。改为 stick-to-bottom——scroll 事件感知用户上滚（距底 >40px 即暂停跟随，滚回底部自动恢复；程序拉底自带 120ms 事件窗口防误判）；发消息/载入会话/流结束等用户主动场景仍无条件拉底并恢复跟随（`scrollBottom(force)` 分级）。首版纯距离阈值方案（距底 >80px 才暂停）在高频增量拉底下用户单次滚轮滚不出逃逸距离，表现为"完全滚不动"，故废弃

- **邮件主题显示原始编码（`=?UTF-8?B?...`）**：`b64()` 对最后一段也补 `\r\n`，主题 encoded-word 被裸换行截断且无 `?=` 闭合，收件方无法解码原样显示。新增 `encodeWord`（RFC 2047）：按 ~40 字节切段（回退 UTF-8 字符边界防切断中文）、每段独立闭合、段间 CRLF+空格续行折叠；显示名同样处理（支持中文）
- **AI 定时任务执行成功但邮件查询失败（context canceled）**：`runAIJob` 的 `runCtx` 在函数 return 时被 `defer cancel()` 取消，而 `bus.Publish` 的邮件 handler 是异步 goroutine——LLM 完成后主流程毫秒级返回并取消 ctx，handler 的查库请求被打断（竞态）。发布事件改用独立长生命周期 ctx（事件分发不绑定发布方生命周期）
- **AI 写工具审批按钮不显示（用户反馈超时取消的根因）**：`useAIChat.streamReply` 中 `reply` 对象 push 进响应式数组后，流式回调仍在修改**原始对象**（raw）——Vue 深层代理不为 raw 修改触发视图更新，`approval: 'pending'` 状态变化无法到达 `ToolCallList`，批准/拒绝按钮永不渲染（60s 超时必然发生）。改为 push 后取 `messages.value[len-1]` 响应式代理操作；顺带：审批超时 60s → 5 分钟（人工操作场景），待确认的工具卡片自动展开（不依赖用户点开折叠卡片）
- **长会话报错 too many messages (max 30)**：Agent 对话中一条"AI 回复"在 payload 展开为 assistant(tool_calls) + N 条 tool 消息，原 `HISTORY_LIMIT=20`（按显示条数）展开后突破后端 30 条上限。历史截断改为**按"轮"预算**（user + 其回复为原子单位，展开后总条数 ≤28，从尾部往前取）——既不超限，也不把 assistant 与其 tool 消息拆开（OpenAI 语义非法）
- **TodoView 打开即崩（TypeError: e.showModal is undefined）**：useTodoApp 拆分重构时编辑弹窗 store refs（`showModal`/`isCreating`/`editingTask`/`editingDateRange`/`activeTaskId`）经 ctx 传入各域模块后不再经域模块转发，主 return 导出面遗漏——TodoView 的 `watch(todoApp.showModal.value)` 与模板 `v-if="showModal"` 全部失效；导出面补齐

### Fixed

- **`query_activity` 没进工具表，保存观察型任务报 `unknown tool "query_activity"`**：实现时只在 `aiactivity.go` 定义了 `activityTool()`，`aiTools` 里那次插入因锚点后多了空行而**静默失败**（`strings.replace` 未命中却未校验），导致工具从未注册；`aiToolByName` 查不到，`checkToolAllowWrite` 直接判未知工具。补注册 + 加回归测试 `TestQueryActivityRegistered`（断言工具在表里、且观察型 Definition 能过保存校验），避免同类静默失败再次发生
  - 教训：脚本化改代码后必须断言替换命中，不能只看构建通过——`query_activity` 的单测都是直接调 `execQueryActivity`，绕过了注册表，所以全绿也没发现

### Fixed

- **`run.json` 的步骤是转义字符串而不是结构化字段**：`jobRunFileRun.Steps` 原为 `string`，回填时直接塞了库里的 `steps_summary`（本身就是 JSON 文本），于是整段明细被二次转义成一个超长字符串，`output` 反而只剩「## 执行步骤」的骨架
  - 改为 `steps []slimStep`：每步只留 `id`/`uses`/`status`/`durationMs`/`attempt(s)`，`output`/`reasoning`/`log` 不重复进 `run.json`（明细在同目录 `steps.json`）
  - 执行结束时由 `writeRunArtifact` 用 `slimSteps(res.Steps)` 填充；`stepsSummary` 字段彻底移除
  - 存量 65 个 `run.json` 用 `scripts/normalize-run-json.py` 规范化：解析旧字符串 → 明细写 `steps.json` → `run.json` 换成骨架数组 → 旧 `output` 若是骨架则提升为该步真实正文（57 个转换、8 个本就无该字段、0 失败）
  - 校验：`TestRenderJobRunJSONStructure`（steps 是数组、无 `stepsSummary`、明细不重复）、`TestParseJobRunJSONToleratesLegacy`（旧文件仍可读）

### Changed

- **邮箱成为用户唯一键且必填**
  - 迁移 `000023_users_email_key`：现有邮箱统一小写去空格；空邮箱回填 `<name>@workbench.local`（本地 `admin` 已回填，可在设置里改）；建唯一索引 `idx_users_email`
  - `db.CheckEmail`：必填 + 格式校验（单个 `@`、域名含点、无空白），`NormalizeEmail` 统一小写；`ErrEmailRequired/ErrEmailInvalid/ErrEmailTaken`
  - `CreateUser` / `UpdateUserEmailByID` 强制校验并查重（`EmailTaken` 支持排除自己）；清空邮箱现在会被拒绝
  - 登录改为**只认邮箱**（`POST /api/login {email, password}`，大小写不敏感，不再需要 `orgId`）；`/api/set-password` 同样以邮箱定位账号，首次初始化新增 `email` 与可选 `name`（缺省取邮箱前缀）
  - `UpsertUser` 保留给种子/测试，内部派生 `<name>@seed.local`；生产初始化走新增的 `UpsertUserWithEmail`
  - 管理端：创建用户必填邮箱；改邮箱不能清空；冲突分别返回 `email already used`
  - 前端：登录表单改「邮箱」+ `type=email`；`authApi.login(email, password)`
  - 校验：`TestHandler_Login` / `TestHandler_LoginWithoutOrg` / `TestHandler_SetPassword_*` / `TestHandler_AdminCreateUser` / `TestHandler_AdminUpdateUser` 同步；删除已不可能出现的「无邮箱跳过邮件」用例

### Added

- **任务邮件抄送：直接在 users 表里选人**
  - `jobs.notify_json` 增加 `cc: [userID…]`（与 `email` 同结构），不新增关系表——抄送对象就是同组织的真实用户
  - 保存时校验：去重、排除本人、最多 10 人、必须同组织（`validateJobCC` + `db.CountOrgUsers`）
  - 投递时 `jobCCUsers` 解析：同组织 + 有邮箱才发；没邮箱的进审计 `cc.skipped`，不阻塞主收件人
  - 邮件：`schedule.UserNotifyEvent.CC` → `EmailNotifier.send(..., cc)`，逐个 `RCPT TO` + `Cc:` 头（仅定时任务结果邮件带，任务到期/提醒邮件仍只发本人）
  - 站内信：抄送对象各收一条 `抄送 · <任务名>` 的副本（`source=job_run`，可追溯）
  - 界面：`/jobs` 表单新增「邮件抄送」选择器（同组织用户，无邮箱的置灰），`PUT` 时随 `notify` 一起提交；用户目录接口 `GET /api/users/directory` 只回 id / 名字 / 是否有邮箱
  - 校验：`TestValidateJobCC`（同组织/本人/跨组织/超量）、`TestJobCCResolution`（有邮箱解析、无邮箱跳过）、`TestBuildMailCC`（Cc 头有无）、`TestCCInboxSubject`

- **任务定义的「能力别名」：`files` / `web_search` / `sandbox`**
  - 起因：MCP 工具名随部署变化（`mcp_exa-websearch_web_search_exa`、`mcp_tavily_*`），沙箱开关与否也影响 `run_code` 是否存在；模板里写死具体名字换机器就失效
  - `Server.expandToolAliases`：`files` → `read_file`/`write_file`/`search_files`/`list_dir`；`sandbox` → `run_code`（沙箱未启用则展开为空）；`web_search` → 所有 `mcp_*` 且名字含 `search` 的工具；其余名字原样保留（未知名仍由校验报 `unknown tool`）
  - 展开点：`validateAIJobDefinition`（工具白名单与 allowWrite）、`runLLMStep`（注入给模型的工具表）、`defHasWrite`（写副作用判定，别名含写工具时任务不自动重试）、`checkToolAllowWrite`（allowWrite 里的别名同样展开）
  - 观察型模板改用别名：`tools: [recall, query_activity, remember, files, web_search, sandbox]`、`allowWrite: [files, web_search, sandbox]`、`maxRounds: 8`；prompt 说明「需要外部信息用 web_search 核实、需要计算用 sandbox、结论要留档用 write_file」
  - 校验：`TestExpandToolAliases`（四类展开、不误带非检索 MCP、沙箱开关影响、去重与未知名保留）、`TestDefinitionWithToolAliases`（别名过校验、`files` 能授权 `write_file`、无 allowWrite 时拒绝）、`TestDefHasWriteWithAliases`（`files` 视为写）

### Changed

- **回退「过程数据文件化」：正文回到数据库，`/.agent` 目录不再使用**
  - 对话：重建 `ai_session_messages`（迁移 `000023`），从 `/.agent/sessions/*.json` 导回 **158 条消息**；`/api/ai/sessions` 回到「库里读正文、库里写正文」，文件写入与删除逻辑全部移除
  - 任务执行：`job_runs.output` 恢复写入与读取（4KB 截断），从 64 个 `run.json` 导回正文；不再写 `run.json` / `steps.json` / `job.json`
  - 编排明细：`pipeline_runs.steps` 恢复完整步骤（从 `steps.json` 导回 1 条，其余 37 条本就是全量），删除 `payload_path` 与读取合并逻辑
  - 记忆：回到 `job_state`（`update_state` 工具 + 执行前注入），观察型模板改回 `query_activity` + `update_state`，去掉 `read_file` / `write_file` 与 `context.memory`
  - 站内信落点回到 `/jobs?id=N`，回复不再带记忆文件；RAG 恢复「隐藏目录一律跳过」，去掉 `.agent` 例外与 `/runs/` 载荷判断
  - 删除的模块：`agentdir.go`、`aisession_files.go`、`aisession_store.go`、`aijob_artifacts.go`、`jobrun_file.go`、`pipeline_payload.go`、`session_sync.go` 及对应测试；`-sync-sessions` / `-sync-job-runs` 开关一并移除
  - 库结构：`jobs` / `job_runs` / `pipeline_runs` / `ai_sessions` 删掉 `file_id`、`artifact_path`、`payload_path`；`schema_migrations` 回到 23
  - 磁盘：`preview/cm/.agent`、`preview/cm/yiiewang/.agent` 已删除（共 4.3 MB / 141 个文件），数据先导回库再删
  - 校验：`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 与 `pnpm build` 全绿；抽查会话 12 个、消息 158 条、任务执行正文 64 条、编排 92 条均在库

- **`.agent` 目录完整重构：按对象组织 + 统一 12 位 file_id**
  - 结构：`jobs/<jobFileID>/{job.json, memory.md, runs/<runFileID>/{run.json, steps.json}}`、`pipelines/<fileID>.json`（仅独立编排）、`sessions/<fileID>.json`；一次执行的“结果 + 每步明细”进同一目录，不再分居 `jobs/` 与 `pipelines/` 两棵树
  - id 统一：`jobs` / `job_runs` / `pipeline_runs` 各加 `file_id`（迁移 `000025`，12 位 base32，`file_id <> ''` 的部分唯一索引）；会话 16 位统一成 12 位；主键不变（整数/UUID 仍是内部键，只用于文件名的是 `file_id`）
  - 域：个人任务 `<org>/<user>/.agent`、公共任务 `<org>/.agent`（取消 `_global`）；任务已删的孤儿执行落 `jobs/_orphan/<runFileID>/`
  - 新增 `job.json`（定义快照，执行后刷新，标注“以库为准”）与 `.agent/README.md`（首次写入时生成的一次性自述）
  - 执行结束写 `run.json`；编排过程写 `runs/<runFileID>/steps.json`（任务内）/ `pipelines/<fileID>.json`（独立编排）；读取仍走库里的 `artifact_path` / `payload_path`
  - 数据搬迁一次性完成：`scripts/migrate-agent-layout.py`、`scripts/migrate-run-artifacts.py`；本地 `moved=55/pruned=4` + `moved=12/skipped=46`，最终 65 个 `run.json`、10 个会话、6 个 `job.json`，`_global` 已删除
  - 顺带修正公共任务数据：`jobs.org_id = 0`（每日工作总结）改为所属机构，否则产物无处归属
  - 校验：`TestAgentLayout`（路径与 12 位命名）、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`、`TestJobRunArtifactWriteAndHydrate` / `TestJobRunArtifactGlobalRoot`（机构域读取）；`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 全绿

- **决策记录：观察型任务不预置**（2026-12-08）：明确由用户在 `/jobs` 点「模板 → 观察型」创建，服务端不在启动时幂等建任务。理由：创建即授权；启动预置会在未同意前消耗 token，且删除后会被重建。已写入 `docs/09` §7 判据第 4 条。本轮无代码改动

### Fixed

- **`run.json` 的步骤是转义字符串而不是结构化字段**：`jobRunFileRun.Steps` 原为 `string`，回填时直接塞了库里的 `steps_summary`（本身就是 JSON 文本），于是整段明细被二次转义成一个超长字符串，`output` 反而只剩「## 执行步骤」的骨架
  - 改为 `steps []slimStep`：每步只留 `id`/`uses`/`status`/`durationMs`/`attempt(s)`，`output`/`reasoning`/`log` 不重复进 `run.json`（明细在同目录 `steps.json`）
  - 执行结束时由 `writeRunArtifact` 用 `slimSteps(res.Steps)` 填充；`stepsSummary` 字段彻底移除
  - 存量 65 个 `run.json` 用 `scripts/normalize-run-json.py` 规范化：解析旧字符串 → 明细写 `steps.json` → `run.json` 换成骨架数组 → 旧 `output` 若是骨架则提升为该步真实正文（57 个转换、8 个本就无该字段、0 失败）
  - 校验：`TestRenderJobRunJSONStructure`（steps 是数组、无 `stepsSummary`、明细不重复）、`TestParseJobRunJSONToleratesLegacy`（旧文件仍可读）

### Changed

- **邮箱成为用户唯一键且必填**
  - 迁移 `000023_users_email_key`：现有邮箱统一小写去空格；空邮箱回填 `<name>@workbench.local`（本地 `admin` 已回填，可在设置里改）；建唯一索引 `idx_users_email`
  - `db.CheckEmail`：必填 + 格式校验（单个 `@`、域名含点、无空白），`NormalizeEmail` 统一小写；`ErrEmailRequired/ErrEmailInvalid/ErrEmailTaken`
  - `CreateUser` / `UpdateUserEmailByID` 强制校验并查重（`EmailTaken` 支持排除自己）；清空邮箱现在会被拒绝
  - 登录改为**只认邮箱**（`POST /api/login {email, password}`，大小写不敏感，不再需要 `orgId`）；`/api/set-password` 同样以邮箱定位账号，首次初始化新增 `email` 与可选 `name`（缺省取邮箱前缀）
  - `UpsertUser` 保留给种子/测试，内部派生 `<name>@seed.local`；生产初始化走新增的 `UpsertUserWithEmail`
  - 管理端：创建用户必填邮箱；改邮箱不能清空；冲突分别返回 `email already used`
  - 前端：登录表单改「邮箱」+ `type=email`；`authApi.login(email, password)`
  - 校验：`TestHandler_Login` / `TestHandler_LoginWithoutOrg` / `TestHandler_SetPassword_*` / `TestHandler_AdminCreateUser` / `TestHandler_AdminUpdateUser` 同步；删除已不可能出现的「无邮箱跳过邮件」用例

### Added

- **任务邮件抄送：直接在 users 表里选人**
  - `jobs.notify_json` 增加 `cc: [userID…]`（与 `email` 同结构），不新增关系表——抄送对象就是同组织的真实用户
  - 保存时校验：去重、排除本人、最多 10 人、必须同组织（`validateJobCC` + `db.CountOrgUsers`）
  - 投递时 `jobCCUsers` 解析：同组织 + 有邮箱才发；没邮箱的进审计 `cc.skipped`，不阻塞主收件人
  - 邮件：`schedule.UserNotifyEvent.CC` → `EmailNotifier.send(..., cc)`，逐个 `RCPT TO` + `Cc:` 头（仅定时任务结果邮件带，任务到期/提醒邮件仍只发本人）
  - 站内信：抄送对象各收一条 `抄送 · <任务名>` 的副本（`source=job_run`，可追溯）
  - 界面：`/jobs` 表单新增「邮件抄送」选择器（同组织用户，无邮箱的置灰），`PUT` 时随 `notify` 一起提交；用户目录接口 `GET /api/users/directory` 只回 id / 名字 / 是否有邮箱
  - 校验：`TestValidateJobCC`（同组织/本人/跨组织/超量）、`TestJobCCResolution`（有邮箱解析、无邮箱跳过）、`TestBuildMailCC`（Cc 头有无）、`TestCCInboxSubject`

- **任务定义的「能力别名」：`files` / `web_search` / `sandbox`**
  - 起因：MCP 工具名随部署变化（`mcp_exa-websearch_web_search_exa`、`mcp_tavily_*`），沙箱开关与否也影响 `run_code` 是否存在；模板里写死具体名字换机器就失效
  - `Server.expandToolAliases`：`files` → `read_file`/`write_file`/`search_files`/`list_dir`；`sandbox` → `run_code`（沙箱未启用则展开为空）；`web_search` → 所有 `mcp_*` 且名字含 `search` 的工具；其余名字原样保留（未知名仍由校验报 `unknown tool`）
  - 展开点：`validateAIJobDefinition`（工具白名单与 allowWrite）、`runLLMStep`（注入给模型的工具表）、`defHasWrite`（写副作用判定，别名含写工具时任务不自动重试）、`checkToolAllowWrite`（allowWrite 里的别名同样展开）
  - 观察型模板改用别名：`tools: [recall, query_activity, remember, files, web_search, sandbox]`、`allowWrite: [files, web_search, sandbox]`、`maxRounds: 8`；prompt 说明「需要外部信息用 web_search 核实、需要计算用 sandbox、结论要留档用 write_file」
  - 校验：`TestExpandToolAliases`（四类展开、不误带非检索 MCP、沙箱开关影响、去重与未知名保留）、`TestDefinitionWithToolAliases`（别名过校验、`files` 能授权 `write_file`、无 allowWrite 时拒绝）、`TestDefHasWriteWithAliases`（`files` 视为写）

### Changed

- **回退「过程数据文件化」：正文回到数据库，`/.agent` 目录不再使用**
  - 对话：重建 `ai_session_messages`（迁移 `000023`），从 `/.agent/sessions/*.json` 导回 **158 条消息**；`/api/ai/sessions` 回到「库里读正文、库里写正文」，文件写入与删除逻辑全部移除
  - 任务执行：`job_runs.output` 恢复写入与读取（4KB 截断），从 64 个 `run.json` 导回正文；不再写 `run.json` / `steps.json` / `job.json`
  - 编排明细：`pipeline_runs.steps` 恢复完整步骤（从 `steps.json` 导回 1 条，其余 37 条本就是全量），删除 `payload_path` 与读取合并逻辑
  - 记忆：回到 `job_state`（`update_state` 工具 + 执行前注入），观察型模板改回 `query_activity` + `update_state`，去掉 `read_file` / `write_file` 与 `context.memory`
  - 站内信落点回到 `/jobs?id=N`，回复不再带记忆文件；RAG 恢复「隐藏目录一律跳过」，去掉 `.agent` 例外与 `/runs/` 载荷判断
  - 删除的模块：`agentdir.go`、`aisession_files.go`、`aisession_store.go`、`aijob_artifacts.go`、`jobrun_file.go`、`pipeline_payload.go`、`session_sync.go` 及对应测试；`-sync-sessions` / `-sync-job-runs` 开关一并移除
  - 库结构：`jobs` / `job_runs` / `pipeline_runs` / `ai_sessions` 删掉 `file_id`、`artifact_path`、`payload_path`；`schema_migrations` 回到 23
  - 磁盘：`preview/cm/.agent`、`preview/cm/yiiewang/.agent` 已删除（共 4.3 MB / 141 个文件），数据先导回库再删
  - 校验：`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 与 `pnpm build` 全绿；抽查会话 12 个、消息 158 条、任务执行正文 64 条、编排 92 条均在库

- **`.agent` 目录完整重构：按对象组织 + 统一 12 位 file_id**
  - 结构：`jobs/<jobFileID>/{job.json, memory.md, runs/<runFileID>/{run.json, steps.json}}`、`pipelines/<fileID>.json`（仅独立编排）、`sessions/<fileID>.json`；一次执行的“结果 + 每步明细”进同一目录，不再分居 `jobs/` 与 `pipelines/` 两棵树
  - id 统一：`jobs` / `job_runs` / `pipeline_runs` 各加 `file_id`（迁移 `000025`，12 位 base32，`file_id <> ''` 的部分唯一索引）；会话 16 位统一成 12 位；主键不变（整数/UUID 仍是内部键，只用于文件名的是 `file_id`）
  - 域：个人任务 `<org>/<user>/.agent`、公共任务 `<org>/.agent`（取消 `_global`）；任务已删的孤儿执行落 `jobs/_orphan/<runFileID>/`
  - 新增 `job.json`（定义快照，执行后刷新，标注“以库为准”）与 `.agent/README.md`（首次写入时生成的一次性自述）
  - 执行结束写 `run.json`；编排过程写 `runs/<runFileID>/steps.json`（任务内）/ `pipelines/<fileID>.json`（独立编排）；读取仍走库里的 `artifact_path` / `payload_path`
  - 数据搬迁一次性完成：`scripts/migrate-agent-layout.py`、`scripts/migrate-run-artifacts.py`；本地 `moved=55/pruned=4` + `moved=12/skipped=46`，最终 65 个 `run.json`、10 个会话、6 个 `job.json`，`_global` 已删除
  - 顺带修正公共任务数据：`jobs.org_id = 0`（每日工作总结）改为所属机构，否则产物无处归属
  - 校验：`TestAgentLayout`（路径与 12 位命名）、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`、`TestJobRunArtifactWriteAndHydrate` / `TestJobRunArtifactGlobalRoot`（机构域读取）；`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 全绿

- **会话正文不再入库：文件成为唯一事实来源（不做兼容）**
  - 迁移 `000022_drop_session_messages` 删除 `ai_session_messages`；`ai_sessions` 只留 `title`/`file_id`/时间/`summary`/`summary_upto`
  - 消息读写迁到 `server/aisession_store.go`：`PUT /messages` 在文件上做增量（按 `clientMsgId` 覆盖/追加、`truncateAfter` 截断、锚点不存在回 404），写完再刷 `updated_at`；`GET` 详情从文件读正文
  - 列表与压缩摘要仍走库（小字段）；活动查询 `chats` 改为「按 `updated_at` 收窄会话 → 读文件里的 user 消息」
  - `DeleteAISession` 只删元数据，文件由 `removeSessionFile` 删；`CreateAISession` 返回 `(id, fileId)`
  - 修一个越权写风险：`userRootByOwner` 在属主被删除（`GetUserNames` 返回空名）时不再退化成 `preview/<org>/`，回填时按「跳过」计数
  - 存量已于本地库执行：`sessions: total=11 written=9 skipped=2 failed=0`（2 个属主已删除）；顺带清掉误写到 `preview/cm/.agent` 的 2 个文件与 1 个孤儿文件
  - 校验：`TestAISessionCRUD`/`TestAISessionSummaryAndTouch`（元数据与 touch 语义）、`TestApplyMessageUpsert`（追加/覆盖/截断/锚点未命中/不改入参）、`TestHandler_AISessionMessages`（接口层往返与 404）、`TestSessionFileLifecycle`、`TestBackfillSessionFiles`

- **存量会话回填 + 维护开关 `-sync-sessions`**
  - `./workbench -sync-sessions`：只做回填，不启动 HTTP/调度，打印 `total/written/skipped/failed`；实现为 `server.BackfillSessionFiles`（复用 `syncSessionFile`，幂等，重复执行只覆盖不新增）
  - 新增 `db.ListAISessionRefs`（跨用户取会话定位信息）与 `syncSessionFile`（返回相对路径，接口与回填共用）
  - 已在本地库执行：11 个会话 → `/.agent/sessions/<fileId>.json`（43KB–435KB），`fileId` 由迁移 `000021` 回填
  - 校验：`TestBackfillSessionFiles`（全量写入、文件数与后缀、二次执行幂等）

- **会话文件改用短 ID 命名（不再用标题）**
  - 迁移 `000021_session_file_id`：`ai_sessions.file_id`（存量用 `randomblob(8)` 回填并建唯一索引）；新会话由 `newSessionFileID()` 生成 12 位小写 base32（字符集去掉 `l/o/0/1`，60 bit 熵）
  - 文件路径 `/.agent/sessions/<fileId>.json`；标题继续留在 JSON 的 `name` 里，随时可改而不影响文件名；`fileId` 同时下发到接口与文件内容
  - 早期按标题命名的 `<id>-<slug>.md` / `.json` 在下次写入时清理
  - 校验：`TestNewSessionFileID`（定长、字符集、千次不重复）、`TestSessionDataPath`（用 fileId、缺失退化为数字 id）、`TestSessionFileLifecycle` 同步更新

- **过程数据根目录改名并隐藏：`/.agent/`（原 `/workbench/`）**
  - 名字与仓库/产品重名容易混淆，改为点号开头；命中 `server.hidden: [".*"]` 默认不出现在文件树
  - `/api/tree` 新增 `showHidden=1`；侧栏头部加「眼睛」按钮切换，偏好存 `localStorage['wb-show-hidden']`，切换后整树重载（`treeStore.reset()` 后重读根）
  - 开关状态可见化：按钮加激活态（`.icon-btn.active`，紫色描边）、`aria-pressed`、title 标注当前状态；切换后 toast 反馈，且当 `/.agent` 尚未生成时提示「还没有内容，跑一次任务或发一条消息后出现」——避免"点了没反应"的误判
  - 目录结构：`jobs/<id>-<slug>/{memory.md,runs/<runId>/output.md}`、`pipelines/<runId>/steps.json`、`sessions/<id>-<slug>.md`、`skills/`（预留）
  - **对话写入文件（不再是"预留导出"）**：会话消息保存成功后覆盖写 `/.agent/sessions/<id>-<slug>.json`，压缩后同步更新，删除会话时一并删文件；库仍是唯一事实来源，文件是镜像
  - **格式为 JSON 而非 Markdown**：`{schema:"workbench.conversation", schemaVersion:1, exportedAt, data:{conversation:{id,name,createdAt,lastMessageAt,summary,summaryUpto,messageCount,messages[]}}}`；`messages[]` 保留 `role` / `content` / `clientMsgId` / `createdAt` / `extras`（工具调用、引用文件等），比 Markdown 保真且可被程序再消费（导出、迁移、切片）。消息读取补 `createdAt`；旧版 `.md` 镜像在下次写入时自动清理
  - 索引与感知口径：`memory.md` 与 `sessions/*.json` 进 RAG；`pipelines/**` 与 `**/runs/**` 跳过；`query_activity(files)` 额外跳过会话镜像（每条消息都在变，不算「动静」）
  - 修一个隐藏目录带来的回归：RAG 遍历原本跳过所有点号目录，会让 `/.agent` 里的记忆与对话永不进索引；抽出 `shouldSkipEntry` 对 `.agent` 开例外（其它点号目录仍跳过），并补 `TestShouldSkipEntry` / `TestProcessPayloadPath`
  - 校验：`TestRenderSessionMarkdown`（标题/摘要/角色映射/空消息跳过）、`TestSessionDataPath`、`TestSessionMarkdownLifecycle`（落盘内容与删除）；`TestWorkbenchLayout` 等路径断言同步到 `/.agent`

- **用户工作区目录规范：过程数据统一收敛到 `/workbench/`**
  - 布局：`/workbench/jobs/<id>-<slug>/memory.md`、`.../runs/<runId>/output.md`、`/workbench/pipelines/<runId>/steps.json`，`sessions/` 与 `skills/` 预留
  - 记忆路径改由系统生成（`context_json.memory` 可覆盖），执行前注入 prompt；模板不再写死 `/memory/...`（该目录是用户自己的笔记，已有真实内容，不混入系统数据）
  - RAG 跳过载荷子树（`pipelines/**`、`**/runs/**`），`memory.md` 照常索引；`query_activity(files)` 同样跳过，避免执行明细淹没真实改动
  - 新增 `workbench_dir.go`（路径构造 + `isProcessDataPath` / `isProcessPayloadPath`）；旧路径函数删除
  - 校验：`TestWorkbenchLayout`、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`，并更新受影响的产物路径测试

- **编排运行明细外置（P1 收尾）**：`pipeline_runs.steps` 只留摘要，`output` / `reasoning` / `log` 写文件
  - 迁移 `000020_pipeline_payload_path` 加 `payload_path`；落库闭包改为「摘要 JSON + `/runs/_pipeline/<runId>/steps.json`（8MB 上限）」
  - 读侧 `hydratePipelineRun`：详情与 SSE 首帧按 `payload_path` 合并明细回来；文件缺失/损坏时退回摘要，不报错——前端结构不变，无需改动
  - 收益：列表与轮询不再搬运大字段；单步日志可在文件浏览器里直接看、RAG 可索引
  - 校验：`TestSlimSteps`（摘要不含 output/reasoning/log、保留 id/status/耗时）、`TestPipelinePayloadRoundtrip`（落盘→合并→删文件后退回摘要）

- **写入能力抽出共用层 `fsWriteUnder`，AI 工具与任务执行共用同一套路径规则**
  - `pathfs.go` 把 `resolveUserPathSafe` / `ensureUserDir` 拆出以 root 为参数的 `resolvePathUnder` / `ensureDirUnder`（iris 版变成薄壳），新增 `fsx.go` 的 `fsWriteUnder(root, path, content, maxBytes)`：路径归一 → 逐级建目录（每层校验真实路径在根内）→ 写文件，返回 `{Path, Bytes, Overwritten}`
  - `write_file` 改为调用它，行为不变（256KB 上限、错误文案、`overwritten` 标记、RAG 索引钩子都保持；`gofmt`+全量测试通过即验证）
  - 任务执行产物落盘：`/runs/<jobID>-<slug>/<runId>/output.md`，上限 512KB；空跑（`SKIP`）与空输出不写；写失败只记日志，不影响任务成败；落盘路径进 `job.run.finish` 审计的 `artifact` 字段
  - `artifactSlug` 只保留字母数字/中文/`-_`，截断 24 字符，空名退化为 `job-<id>`
  - 校验：`TestFsWriteUnder`（多级建目录、归一、覆盖标记、上限、非法名、穿越拒绝）、`TestRunArtifactPath`、`TestWriteRunArtifact`（落盘内容、空跑/空输出不写）

- **「回复」把记忆文件挂进对话（第 3 步，闭环）**
  - `POST /api/inbox/{id}/reply` 新增返回 `memoryPath`：从消息 `link`（`/file#/<编码路径>`）反解，只认这一种形态，其它返回空
  - 前端回复时把该路径塞进 `workbench:ai-prefill` 的 `files`；`AiChat` 收到后并入 `pendingCtxFiles`（去重），用户直接提问即可让模型读到任务写的那份记忆
  - 对话侧写回沿用现有 `write_file`（需审批）；任务下一轮 `read_file` 读到的就是改过的内容——**改记忆 = 给 agent 下指令**
  - 校验：`TestMemoryPathFromLink`（编码/未编码/空/坏转义/非文件落点）、既有 `TestInboxReply` 与 `TestJobInboxLink` 保持通过

- **站内信落点指向记忆文件（第 2 步）**
  - 任务 `context_json.memory` 存记忆文件路径；有值时站内信 `link` 直接打开该文件（`/file#/<url 编码路径>`），正文末尾补一行「记忆：/memory/xxx.md（本轮结论已写入，点标题可直接打开）」
  - 无记忆文件的任务仍回 `/jobs?id=N`；空跑（`SKIP`）不投递也不改落点
  - hash 构造与前端 `getHashPath()` 对齐：`#/` 自带一个前导斜杠，所以编码前先去掉路径首 `/`，`decodeURIComponent` 后正好是绝对路径（否则会变成 `//memory/...`）
  - 观察型模板预填 `memoryPath=/memory/daily-observe.md`，随表单回落 `context.memory`
  - 校验：`TestJobMemoryPath`（解析容错）、`TestJobInboxLink`（无记忆回任务详情、有记忆可逆编解码、前导斜杠不重复）

- **任务记忆改为文件承载（`/memory/*.md`），DB 只留控制字段**
  - 观察型模板改造：cron `0 */2 * * *`、`tools: [read_file, query_activity, write_file]`、`allowWrite: [write_file]`、记忆文件 `/memory/daily-observe.md`；prompt 规定「先读记忆 → 查动静 → 无新结论输出 SKIP 且不写文件 → 有结论则追加记忆并输出 ≤4 行」
  - 理由：文件已有沙箱/浏览器/RAG/对话引用，「人改文件 = 给 agent 下指令」；`job_state` 只保留 `status`/`iteration`/`meta`（游标、配额），因为调度正确性不能交给模型写文件
  - 引导卡与模板说明同步（每 2 小时、记忆文件路径、除记忆外不写）
  - 校验：`TestObserveTemplateDefinition`（三工具在表内、Definition 可过保存校验、未知工具在保存期被拒）；`go test -tags sqlite_fts5 ./...` 与 `pnpm build` 通过

- **`/jobs` 观察任务引导（能力铺路，不替用户决定）**
  - 列表顶部出现一条引导卡，条件：当前没有任何任务的 Definition 把 `query_activity` 当工具、且未被手动忽略、且没在搜索
  - 卡片说明「让我每天读一遍最近的动静，只在有结论时发站内信；预算 3 条/天、夜间不打扰」，两个动作：`暂时不用`（写 `localStorage['wb-observer-hint']=1`，之后不再出现）/ `创建观察任务`
  - 「创建观察任务」跳 `?id=new&tpl=observe`，新建表单直接套用「观察型」模板（不新增页面、不预置任务）；保存后 URL 的 `tpl` 参数被清掉
  - 模板 prompt 改为管家口吻（同事发消息式：一句结论、不寒暄、不列长清单），仍保留 `SKIP` 契约
  - 校验：`pnpm build` 通过；检测条件走 `definition.steps[].with.tools` 结构判定，不依赖任务名

- **任务完成时间 + 日历按完成日收窄**（已完成的任务不再铺到原定截止日）
  - 新增列 `tasks.completed_at`（迁移 `000019_task_completed_at`）：`status` 迁到 `done` 时写一次，已完成任务再保存其它字段**不刷新**，迁出 `done` 清空；存量的已完成任务按 `updated_at` 近似回填
  - `TaskItem.CompletedAt` 随列表/详情下发（`completedAt`）；`AddTask` 直接建成 done 也会带时间
  - 前端 `taskSpanEnd(t)`：已完成且有完成时间 → 结束日取 `min(due, 完成日)`；无 `due` → 收到完成日；完成日晚于截止 → 仍按 `due`；缺完成时间/未完成 → 原逻辑不变
  - 日历的 5 处跨度计算（周甘特取数、轨道打包排序、甘特条宽度、覆盖日期、时间轴裁剪）统一改走该函数
  - 校验：`TestTaskCompletedAt`（写入 / 重复保存不刷新 / 迁出清空 / 直接建成 done）；`taskSpanEnd` 用 5 组样例验证（含「完成早于截止」「无 due」「完成晚于截止」「缺完成时间」）
  - 说明：`updated_at` 在改标题、调优先级、拖排序时都会变，所以不能顶替完成时间

- **原型合并页 `frontend/prototype/index.html`**：把 10 份独立原型（桌面深/浅、移动三套、Todo 月视图/看板/日历、编辑弹窗两份）合成一页，顶部导航跳转
  - 各原型样式按作用域重命名（`.p1` … `.p10`），`:root` 令牌、`body` 复位、`*` 重置都收敛在各自作用域内，互不覆盖
  - 合并前做了三处等价改写：`position: fixed` → `absolute`（浮层/弹窗不再盖住整页）、`min-height:100vh` → `0`、`id` 加 `pN-` 前缀并同步 `url(#…)` / `href="#…"` / `for="…"`（跨节不会再撞 `uid`、`ringGrad` 这类同名 id）
  - 原文件全部保留，可单独打开对照；合并页只做展示，不替代源文件
  - 校验：headless Chrome 逐节渲染（深色桌面、浅色桌面、移动端、编辑弹窗），确认样式不串味、弹层不溢出；`grep` 确认合并页无重复 id

- **HTML 邮件模板**（简约版，设计稿 `docs/email-template-preview.html`）：三封邮件共用骨架（类型灰字/加粗标题/meta 信息行/正文/细分隔线/底部说明），`multipart/alternative`（HTML 优先 + 纯文本兜底，老客户端自动降级）；`mdToHTML` 极简渲染——markdown `##/-/**`（AI 执行 prompt 强制要求输出标准 markdown）+ 中文序号小标题（"一、二、"）+ `·/•` 列表兜底识别，用户内容经 `html/template` 转义防 XSS；AI 报告标题去掉 `[定时任务]` 前缀（类型标识移至顶部灰字）
- **Agent 系统提示**：Agent 模式注入 system prompt——平台角色 + 当前日期时间（修复模型无时间感知、任务日期靠猜）+ 写操作礼仪（先说明计划再请求确认、一次一个写操作）+ 创建任务给全时间范围（只说截止则起止相同、涉及钟点给 Time 参数）
- **任务时间范围参数补全**：`create_task`/`update_task` 新增 `scheduled`（计划开始日期）；创建默认值兜底（due 未给 → 当天、scheduled 未给 → 与 due 相同），AI 创建的任务永远有时间范围

### Fixed

- **`run.json` 的步骤是转义字符串而不是结构化字段**：`jobRunFileRun.Steps` 原为 `string`，回填时直接塞了库里的 `steps_summary`（本身就是 JSON 文本），于是整段明细被二次转义成一个超长字符串，`output` 反而只剩「## 执行步骤」的骨架
  - 改为 `steps []slimStep`：每步只留 `id`/`uses`/`status`/`durationMs`/`attempt(s)`，`output`/`reasoning`/`log` 不重复进 `run.json`（明细在同目录 `steps.json`）
  - 执行结束时由 `writeRunArtifact` 用 `slimSteps(res.Steps)` 填充；`stepsSummary` 字段彻底移除
  - 存量 65 个 `run.json` 用 `scripts/normalize-run-json.py` 规范化：解析旧字符串 → 明细写 `steps.json` → `run.json` 换成骨架数组 → 旧 `output` 若是骨架则提升为该步真实正文（57 个转换、8 个本就无该字段、0 失败）
  - 校验：`TestRenderJobRunJSONStructure`（steps 是数组、无 `stepsSummary`、明细不重复）、`TestParseJobRunJSONToleratesLegacy`（旧文件仍可读）

### Changed

- **邮箱成为用户唯一键且必填**
  - 迁移 `000023_users_email_key`：现有邮箱统一小写去空格；空邮箱回填 `<name>@workbench.local`（本地 `admin` 已回填，可在设置里改）；建唯一索引 `idx_users_email`
  - `db.CheckEmail`：必填 + 格式校验（单个 `@`、域名含点、无空白），`NormalizeEmail` 统一小写；`ErrEmailRequired/ErrEmailInvalid/ErrEmailTaken`
  - `CreateUser` / `UpdateUserEmailByID` 强制校验并查重（`EmailTaken` 支持排除自己）；清空邮箱现在会被拒绝
  - 登录改为**只认邮箱**（`POST /api/login {email, password}`，大小写不敏感，不再需要 `orgId`）；`/api/set-password` 同样以邮箱定位账号，首次初始化新增 `email` 与可选 `name`（缺省取邮箱前缀）
  - `UpsertUser` 保留给种子/测试，内部派生 `<name>@seed.local`；生产初始化走新增的 `UpsertUserWithEmail`
  - 管理端：创建用户必填邮箱；改邮箱不能清空；冲突分别返回 `email already used`
  - 前端：登录表单改「邮箱」+ `type=email`；`authApi.login(email, password)`
  - 校验：`TestHandler_Login` / `TestHandler_LoginWithoutOrg` / `TestHandler_SetPassword_*` / `TestHandler_AdminCreateUser` / `TestHandler_AdminUpdateUser` 同步；删除已不可能出现的「无邮箱跳过邮件」用例

### Added

- **任务邮件抄送：直接在 users 表里选人**
  - `jobs.notify_json` 增加 `cc: [userID…]`（与 `email` 同结构），不新增关系表——抄送对象就是同组织的真实用户
  - 保存时校验：去重、排除本人、最多 10 人、必须同组织（`validateJobCC` + `db.CountOrgUsers`）
  - 投递时 `jobCCUsers` 解析：同组织 + 有邮箱才发；没邮箱的进审计 `cc.skipped`，不阻塞主收件人
  - 邮件：`schedule.UserNotifyEvent.CC` → `EmailNotifier.send(..., cc)`，逐个 `RCPT TO` + `Cc:` 头（仅定时任务结果邮件带，任务到期/提醒邮件仍只发本人）
  - 站内信：抄送对象各收一条 `抄送 · <任务名>` 的副本（`source=job_run`，可追溯）
  - 界面：`/jobs` 表单新增「邮件抄送」选择器（同组织用户，无邮箱的置灰），`PUT` 时随 `notify` 一起提交；用户目录接口 `GET /api/users/directory` 只回 id / 名字 / 是否有邮箱
  - 校验：`TestValidateJobCC`（同组织/本人/跨组织/超量）、`TestJobCCResolution`（有邮箱解析、无邮箱跳过）、`TestBuildMailCC`（Cc 头有无）、`TestCCInboxSubject`

- **任务定义的「能力别名」：`files` / `web_search` / `sandbox`**
  - 起因：MCP 工具名随部署变化（`mcp_exa-websearch_web_search_exa`、`mcp_tavily_*`），沙箱开关与否也影响 `run_code` 是否存在；模板里写死具体名字换机器就失效
  - `Server.expandToolAliases`：`files` → `read_file`/`write_file`/`search_files`/`list_dir`；`sandbox` → `run_code`（沙箱未启用则展开为空）；`web_search` → 所有 `mcp_*` 且名字含 `search` 的工具；其余名字原样保留（未知名仍由校验报 `unknown tool`）
  - 展开点：`validateAIJobDefinition`（工具白名单与 allowWrite）、`runLLMStep`（注入给模型的工具表）、`defHasWrite`（写副作用判定，别名含写工具时任务不自动重试）、`checkToolAllowWrite`（allowWrite 里的别名同样展开）
  - 观察型模板改用别名：`tools: [recall, query_activity, remember, files, web_search, sandbox]`、`allowWrite: [files, web_search, sandbox]`、`maxRounds: 8`；prompt 说明「需要外部信息用 web_search 核实、需要计算用 sandbox、结论要留档用 write_file」
  - 校验：`TestExpandToolAliases`（四类展开、不误带非检索 MCP、沙箱开关影响、去重与未知名保留）、`TestDefinitionWithToolAliases`（别名过校验、`files` 能授权 `write_file`、无 allowWrite 时拒绝）、`TestDefHasWriteWithAliases`（`files` 视为写）

### Changed

- **回退「过程数据文件化」：正文回到数据库，`/.agent` 目录不再使用**
  - 对话：重建 `ai_session_messages`（迁移 `000023`），从 `/.agent/sessions/*.json` 导回 **158 条消息**；`/api/ai/sessions` 回到「库里读正文、库里写正文」，文件写入与删除逻辑全部移除
  - 任务执行：`job_runs.output` 恢复写入与读取（4KB 截断），从 64 个 `run.json` 导回正文；不再写 `run.json` / `steps.json` / `job.json`
  - 编排明细：`pipeline_runs.steps` 恢复完整步骤（从 `steps.json` 导回 1 条，其余 37 条本就是全量），删除 `payload_path` 与读取合并逻辑
  - 记忆：回到 `job_state`（`update_state` 工具 + 执行前注入），观察型模板改回 `query_activity` + `update_state`，去掉 `read_file` / `write_file` 与 `context.memory`
  - 站内信落点回到 `/jobs?id=N`，回复不再带记忆文件；RAG 恢复「隐藏目录一律跳过」，去掉 `.agent` 例外与 `/runs/` 载荷判断
  - 删除的模块：`agentdir.go`、`aisession_files.go`、`aisession_store.go`、`aijob_artifacts.go`、`jobrun_file.go`、`pipeline_payload.go`、`session_sync.go` 及对应测试；`-sync-sessions` / `-sync-job-runs` 开关一并移除
  - 库结构：`jobs` / `job_runs` / `pipeline_runs` / `ai_sessions` 删掉 `file_id`、`artifact_path`、`payload_path`；`schema_migrations` 回到 23
  - 磁盘：`preview/cm/.agent`、`preview/cm/yiiewang/.agent` 已删除（共 4.3 MB / 141 个文件），数据先导回库再删
  - 校验：`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 与 `pnpm build` 全绿；抽查会话 12 个、消息 158 条、任务执行正文 64 条、编排 92 条均在库

- **`.agent` 目录完整重构：按对象组织 + 统一 12 位 file_id**
  - 结构：`jobs/<jobFileID>/{job.json, memory.md, runs/<runFileID>/{run.json, steps.json}}`、`pipelines/<fileID>.json`（仅独立编排）、`sessions/<fileID>.json`；一次执行的“结果 + 每步明细”进同一目录，不再分居 `jobs/` 与 `pipelines/` 两棵树
  - id 统一：`jobs` / `job_runs` / `pipeline_runs` 各加 `file_id`（迁移 `000025`，12 位 base32，`file_id <> ''` 的部分唯一索引）；会话 16 位统一成 12 位；主键不变（整数/UUID 仍是内部键，只用于文件名的是 `file_id`）
  - 域：个人任务 `<org>/<user>/.agent`、公共任务 `<org>/.agent`（取消 `_global`）；任务已删的孤儿执行落 `jobs/_orphan/<runFileID>/`
  - 新增 `job.json`（定义快照，执行后刷新，标注“以库为准”）与 `.agent/README.md`（首次写入时生成的一次性自述）
  - 执行结束写 `run.json`；编排过程写 `runs/<runFileID>/steps.json`（任务内）/ `pipelines/<fileID>.json`（独立编排）；读取仍走库里的 `artifact_path` / `payload_path`
  - 数据搬迁一次性完成：`scripts/migrate-agent-layout.py`、`scripts/migrate-run-artifacts.py`；本地 `moved=55/pruned=4` + `moved=12/skipped=46`，最终 65 个 `run.json`、10 个会话、6 个 `job.json`，`_global` 已删除
  - 顺带修正公共任务数据：`jobs.org_id = 0`（每日工作总结）改为所属机构，否则产物无处归属
  - 校验：`TestAgentLayout`（路径与 12 位命名）、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`、`TestJobRunArtifactWriteAndHydrate` / `TestJobRunArtifactGlobalRoot`（机构域读取）；`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 全绿

- **AI 对话 UI**：操作按钮布局重做——user 提问 hover 悬浮显示、AI 回答常驻，均在气泡下方流内排列（对齐文字列、避开头像列），轻量线性图标（无边框、hover 主题色）；长会话渲染窗口（打开只渲染最近 5 条，顶部"加载更早"逐批 +10 展开）
- **AI 对话目录刻度**（PC 面板左缘，消息 >6 条时出现）：条宽随内容长度变化、点击平滑跳转、滚动律动（活跃条拉长变深、相邻按距离衰减，随滚动实时跟随）；摘要卡 `Teleport` 到 body 修复被 toc 容器 overflow 裁剪不显示的问题；滚动监听改模板 `@scroll` 声明式绑定（原 `onMounted` 手动绑定在面板未打开时绑了个空——律动失效的根因）；刻度条垂直居中/左对齐向右伸展/活跃条 28px；hover 期间摘要卡常驻（水平固定于目录列右缘、垂直平滑跟随选中条居中、内容原地更新不闪烁）、出现时淡入、两段式内容（粗体角色标题 + 灰色摘要）
- **Todo 编辑弹窗时间选择**：`datetimerange` 一体选择（日期 + 时刻），宽度撑满表单列；约定时刻 `00:00` = 未指定（归一为空，避免无时间任务触发凌晨提醒风暴）
- **AI 定时任务执行**：LLM 调用超时 2 → 5 分钟（推理模型生成日报类长文实测需要数分钟）；执行 prompt 明确输出格式要求（Markdown 分节/列表/粗体，禁用中文序号与 `·` 符号）
- **移动端**：MHome 新增「AI 定时任务」入口（/jobs 响应式单列可用）；README 更新（Agent 工具 13 个清单、schedule/notify 配置段、8 个新 API 端点、Features）

### Performance

- **任务列表/详情分离（content 瘦身）**：`GET /api/tasks` 列表不再携带任务正文（content）全文，以 80 字截断的 `contentPreview`（按 rune 截，防中文乱码）替代；新增 `GET /api/tasks/{id}` 详情接口返回完整任务（含 content）。配套防丢数据设计：
  - **PATCH content 缺省语义**：`db.UpdateTask` 为全字段覆盖写，列表瘦身后看板拖拽/勾选完成/移动端快捷操作等路径的任务对象没有 content 字段——patchTask 解析请求体探测 `task.content` 字段是否存在，缺失时回填服务端现值（快捷修改零改动且不再清空正文）；显式传空串 = 用户主动清空
  - `TaskItem.Content` 加 `omitempty`（空正文序列化省略，与旧版响应兼容）+ 新增 `ContentPreview` 字段
  - 前端：PC 编辑弹窗改为**先拉详情成功再弹窗**（失败不弹，杜绝无正文对象进入保存链路）；移动端任务详情点击时拉取（失败降级）；看板卡片预览用 `contentPreview`；冲突对比卡两侧（编辑对象/服务端副本）均含 content，对比逻辑不变
  - AI 的 `update_task` 工具本就先读后合并全量写，不受影响
- **API/静态资源响应压缩**：全局压缩中间件（iris `CompressWriter`，gzip/deflate/br 按客户端 Accept-Encoding 协商，不声明则自动回退不压缩）。排查 `/api/tasks` 公网访问慢（0.59s）定位：服务端直连仅 2.2ms，慢在网络传输——56KB 未压缩 JSON 在公网 RTT 下需多轮传输。压缩后 JSON/前端静态资源（embed 的 JS/CSS）预计缩减 70-85%；流式接口显式排除：`/api/media`（`http.ServeContent` 的 Range 字节区间与压缩语义冲突，视频拖动会失效）、`/api/ai/chat`（SSE 逐行透传，压缩徒增小 gzip 块）。压缩中间件与访问日志的 `Record` 顺序兼容（记录未压缩数据）；附压缩行为单测（声明/不声明 Accept-Encoding、流式路径跳过三例）

## [1.3.0] - 2026-11-10

### Changed（Breaking：任务同步机制重设计）

- **服务端权威版本号（revision）+ 任务级乐观锁**，彻底替代旧版 md5/version_json 对账体系（users 表迁移 000007：新增 revision 列、删除 version_json 列）：
  - 所有任务写入（增/改/删）revision 单调 +1；增量接口 PATCH/POST/DELETE `/api/tasks/{id}` 携带 `baseRevision`（必填），与服务端不一致返回 409 + 服务端任务副本
  - 全量 PUT `/api/tasks` 端点废弃；任务 id 生成改为 UUID（消除多设备并发重复 id）
  - GET `/api/tasks` 响应改为 `{revision, tasks}`；新增轻量端点 GET `/api/tasks/revision`
- **冲突处理重做**：旧版三层冲突弹窗链（选择→逐项 radio→汇总确认，中途关闭丢选择）与整套 md5 推断逻辑删除；409 时同字段碰撞才弹**单任务对比卡**（本地 vs 服务端并排、差异字段逐项选择，一次解决），无碰撞静默合并，新增/删除冲突自动重拉
- **多设备自动对账**：30s revision 轮询 + 页面切回前台立即对账，他端写入后本端视图自动刷新（编辑弹窗打开/冲突待裁决/离线时自动跳过）
- ⚠️ 升级注意：旧客户端的 PUT 全量同步不再可用，前后端需同版本部署

### Fixed

- Todo 页运行时崩溃（批次手术残留）：return 导出残留已删除的 `save`（ReferenceError）、`conflictCard` 未导入（冲突卡永不显示）
- `importJSON` 调用已删除的 unwrapData；改为合并导入语义（同 id 跳过、新任务逐条上传）
- `clearAll` 此前只改本地不同步服务器（刷新即复活）；改为逐条 DELETE

### Refactored

- `useTodoApp.ts` 拆分（1275→1005 行）：同步层抽 `composables/todoSync.ts`（全新类型化实现）、纯工具抽 `lib/todoUtils.ts`（日期/逾期判定/标签映射，类型化）

## [1.2.0] - 2026-11-10

### Fixed

- **`query_activity` 没进工具表，保存观察型任务报 `unknown tool "query_activity"`**：实现时只在 `aiactivity.go` 定义了 `activityTool()`，`aiTools` 里那次插入因锚点后多了空行而**静默失败**（`strings.replace` 未命中却未校验），导致工具从未注册；`aiToolByName` 查不到，`checkToolAllowWrite` 直接判未知工具。补注册 + 加回归测试 `TestQueryActivityRegistered`（断言工具在表里、且观察型 Definition 能过保存校验），避免同类静默失败再次发生
  - 教训：脚本化改代码后必须断言替换命中，不能只看构建通过——`query_activity` 的单测都是直接调 `execQueryActivity`，绕过了注册表，所以全绿也没发现

### Fixed

- **`run.json` 的步骤是转义字符串而不是结构化字段**：`jobRunFileRun.Steps` 原为 `string`，回填时直接塞了库里的 `steps_summary`（本身就是 JSON 文本），于是整段明细被二次转义成一个超长字符串，`output` 反而只剩「## 执行步骤」的骨架
  - 改为 `steps []slimStep`：每步只留 `id`/`uses`/`status`/`durationMs`/`attempt(s)`，`output`/`reasoning`/`log` 不重复进 `run.json`（明细在同目录 `steps.json`）
  - 执行结束时由 `writeRunArtifact` 用 `slimSteps(res.Steps)` 填充；`stepsSummary` 字段彻底移除
  - 存量 65 个 `run.json` 用 `scripts/normalize-run-json.py` 规范化：解析旧字符串 → 明细写 `steps.json` → `run.json` 换成骨架数组 → 旧 `output` 若是骨架则提升为该步真实正文（57 个转换、8 个本就无该字段、0 失败）
  - 校验：`TestRenderJobRunJSONStructure`（steps 是数组、无 `stepsSummary`、明细不重复）、`TestParseJobRunJSONToleratesLegacy`（旧文件仍可读）

### Changed

- **邮箱成为用户唯一键且必填**
  - 迁移 `000023_users_email_key`：现有邮箱统一小写去空格；空邮箱回填 `<name>@workbench.local`（本地 `admin` 已回填，可在设置里改）；建唯一索引 `idx_users_email`
  - `db.CheckEmail`：必填 + 格式校验（单个 `@`、域名含点、无空白），`NormalizeEmail` 统一小写；`ErrEmailRequired/ErrEmailInvalid/ErrEmailTaken`
  - `CreateUser` / `UpdateUserEmailByID` 强制校验并查重（`EmailTaken` 支持排除自己）；清空邮箱现在会被拒绝
  - 登录改为**只认邮箱**（`POST /api/login {email, password}`，大小写不敏感，不再需要 `orgId`）；`/api/set-password` 同样以邮箱定位账号，首次初始化新增 `email` 与可选 `name`（缺省取邮箱前缀）
  - `UpsertUser` 保留给种子/测试，内部派生 `<name>@seed.local`；生产初始化走新增的 `UpsertUserWithEmail`
  - 管理端：创建用户必填邮箱；改邮箱不能清空；冲突分别返回 `email already used`
  - 前端：登录表单改「邮箱」+ `type=email`；`authApi.login(email, password)`
  - 校验：`TestHandler_Login` / `TestHandler_LoginWithoutOrg` / `TestHandler_SetPassword_*` / `TestHandler_AdminCreateUser` / `TestHandler_AdminUpdateUser` 同步；删除已不可能出现的「无邮箱跳过邮件」用例

### Added

- **任务邮件抄送：直接在 users 表里选人**
  - `jobs.notify_json` 增加 `cc: [userID…]`（与 `email` 同结构），不新增关系表——抄送对象就是同组织的真实用户
  - 保存时校验：去重、排除本人、最多 10 人、必须同组织（`validateJobCC` + `db.CountOrgUsers`）
  - 投递时 `jobCCUsers` 解析：同组织 + 有邮箱才发；没邮箱的进审计 `cc.skipped`，不阻塞主收件人
  - 邮件：`schedule.UserNotifyEvent.CC` → `EmailNotifier.send(..., cc)`，逐个 `RCPT TO` + `Cc:` 头（仅定时任务结果邮件带，任务到期/提醒邮件仍只发本人）
  - 站内信：抄送对象各收一条 `抄送 · <任务名>` 的副本（`source=job_run`，可追溯）
  - 界面：`/jobs` 表单新增「邮件抄送」选择器（同组织用户，无邮箱的置灰），`PUT` 时随 `notify` 一起提交；用户目录接口 `GET /api/users/directory` 只回 id / 名字 / 是否有邮箱
  - 校验：`TestValidateJobCC`（同组织/本人/跨组织/超量）、`TestJobCCResolution`（有邮箱解析、无邮箱跳过）、`TestBuildMailCC`（Cc 头有无）、`TestCCInboxSubject`

- **任务定义的「能力别名」：`files` / `web_search` / `sandbox`**
  - 起因：MCP 工具名随部署变化（`mcp_exa-websearch_web_search_exa`、`mcp_tavily_*`），沙箱开关与否也影响 `run_code` 是否存在；模板里写死具体名字换机器就失效
  - `Server.expandToolAliases`：`files` → `read_file`/`write_file`/`search_files`/`list_dir`；`sandbox` → `run_code`（沙箱未启用则展开为空）；`web_search` → 所有 `mcp_*` 且名字含 `search` 的工具；其余名字原样保留（未知名仍由校验报 `unknown tool`）
  - 展开点：`validateAIJobDefinition`（工具白名单与 allowWrite）、`runLLMStep`（注入给模型的工具表）、`defHasWrite`（写副作用判定，别名含写工具时任务不自动重试）、`checkToolAllowWrite`（allowWrite 里的别名同样展开）
  - 观察型模板改用别名：`tools: [recall, query_activity, remember, files, web_search, sandbox]`、`allowWrite: [files, web_search, sandbox]`、`maxRounds: 8`；prompt 说明「需要外部信息用 web_search 核实、需要计算用 sandbox、结论要留档用 write_file」
  - 校验：`TestExpandToolAliases`（四类展开、不误带非检索 MCP、沙箱开关影响、去重与未知名保留）、`TestDefinitionWithToolAliases`（别名过校验、`files` 能授权 `write_file`、无 allowWrite 时拒绝）、`TestDefHasWriteWithAliases`（`files` 视为写）

### Changed

- **回退「过程数据文件化」：正文回到数据库，`/.agent` 目录不再使用**
  - 对话：重建 `ai_session_messages`（迁移 `000023`），从 `/.agent/sessions/*.json` 导回 **158 条消息**；`/api/ai/sessions` 回到「库里读正文、库里写正文」，文件写入与删除逻辑全部移除
  - 任务执行：`job_runs.output` 恢复写入与读取（4KB 截断），从 64 个 `run.json` 导回正文；不再写 `run.json` / `steps.json` / `job.json`
  - 编排明细：`pipeline_runs.steps` 恢复完整步骤（从 `steps.json` 导回 1 条，其余 37 条本就是全量），删除 `payload_path` 与读取合并逻辑
  - 记忆：回到 `job_state`（`update_state` 工具 + 执行前注入），观察型模板改回 `query_activity` + `update_state`，去掉 `read_file` / `write_file` 与 `context.memory`
  - 站内信落点回到 `/jobs?id=N`，回复不再带记忆文件；RAG 恢复「隐藏目录一律跳过」，去掉 `.agent` 例外与 `/runs/` 载荷判断
  - 删除的模块：`agentdir.go`、`aisession_files.go`、`aisession_store.go`、`aijob_artifacts.go`、`jobrun_file.go`、`pipeline_payload.go`、`session_sync.go` 及对应测试；`-sync-sessions` / `-sync-job-runs` 开关一并移除
  - 库结构：`jobs` / `job_runs` / `pipeline_runs` / `ai_sessions` 删掉 `file_id`、`artifact_path`、`payload_path`；`schema_migrations` 回到 23
  - 磁盘：`preview/cm/.agent`、`preview/cm/yiiewang/.agent` 已删除（共 4.3 MB / 141 个文件），数据先导回库再删
  - 校验：`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 与 `pnpm build` 全绿；抽查会话 12 个、消息 158 条、任务执行正文 64 条、编排 92 条均在库

- **`.agent` 目录完整重构：按对象组织 + 统一 12 位 file_id**
  - 结构：`jobs/<jobFileID>/{job.json, memory.md, runs/<runFileID>/{run.json, steps.json}}`、`pipelines/<fileID>.json`（仅独立编排）、`sessions/<fileID>.json`；一次执行的“结果 + 每步明细”进同一目录，不再分居 `jobs/` 与 `pipelines/` 两棵树
  - id 统一：`jobs` / `job_runs` / `pipeline_runs` 各加 `file_id`（迁移 `000025`，12 位 base32，`file_id <> ''` 的部分唯一索引）；会话 16 位统一成 12 位；主键不变（整数/UUID 仍是内部键，只用于文件名的是 `file_id`）
  - 域：个人任务 `<org>/<user>/.agent`、公共任务 `<org>/.agent`（取消 `_global`）；任务已删的孤儿执行落 `jobs/_orphan/<runFileID>/`
  - 新增 `job.json`（定义快照，执行后刷新，标注“以库为准”）与 `.agent/README.md`（首次写入时生成的一次性自述）
  - 执行结束写 `run.json`；编排过程写 `runs/<runFileID>/steps.json`（任务内）/ `pipelines/<fileID>.json`（独立编排）；读取仍走库里的 `artifact_path` / `payload_path`
  - 数据搬迁一次性完成：`scripts/migrate-agent-layout.py`、`scripts/migrate-run-artifacts.py`；本地 `moved=55/pruned=4` + `moved=12/skipped=46`，最终 65 个 `run.json`、10 个会话、6 个 `job.json`，`_global` 已删除
  - 顺带修正公共任务数据：`jobs.org_id = 0`（每日工作总结）改为所属机构，否则产物无处归属
  - 校验：`TestAgentLayout`（路径与 12 位命名）、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`、`TestJobRunArtifactWriteAndHydrate` / `TestJobRunArtifactGlobalRoot`（机构域读取）；`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 全绿

- **决策记录：观察型任务不预置**（2026-12-08）：明确由用户在 `/jobs` 点「模板 → 观察型」创建，服务端不在启动时幂等建任务。理由：创建即授权；启动预置会在未同意前消耗 token，且删除后会被重建。已写入 `docs/09` §7 判据第 4 条。本轮无代码改动

### Fixed

- **`run.json` 的步骤是转义字符串而不是结构化字段**：`jobRunFileRun.Steps` 原为 `string`，回填时直接塞了库里的 `steps_summary`（本身就是 JSON 文本），于是整段明细被二次转义成一个超长字符串，`output` 反而只剩「## 执行步骤」的骨架
  - 改为 `steps []slimStep`：每步只留 `id`/`uses`/`status`/`durationMs`/`attempt(s)`，`output`/`reasoning`/`log` 不重复进 `run.json`（明细在同目录 `steps.json`）
  - 执行结束时由 `writeRunArtifact` 用 `slimSteps(res.Steps)` 填充；`stepsSummary` 字段彻底移除
  - 存量 65 个 `run.json` 用 `scripts/normalize-run-json.py` 规范化：解析旧字符串 → 明细写 `steps.json` → `run.json` 换成骨架数组 → 旧 `output` 若是骨架则提升为该步真实正文（57 个转换、8 个本就无该字段、0 失败）
  - 校验：`TestRenderJobRunJSONStructure`（steps 是数组、无 `stepsSummary`、明细不重复）、`TestParseJobRunJSONToleratesLegacy`（旧文件仍可读）

### Changed

- **邮箱成为用户唯一键且必填**
  - 迁移 `000023_users_email_key`：现有邮箱统一小写去空格；空邮箱回填 `<name>@workbench.local`（本地 `admin` 已回填，可在设置里改）；建唯一索引 `idx_users_email`
  - `db.CheckEmail`：必填 + 格式校验（单个 `@`、域名含点、无空白），`NormalizeEmail` 统一小写；`ErrEmailRequired/ErrEmailInvalid/ErrEmailTaken`
  - `CreateUser` / `UpdateUserEmailByID` 强制校验并查重（`EmailTaken` 支持排除自己）；清空邮箱现在会被拒绝
  - 登录改为**只认邮箱**（`POST /api/login {email, password}`，大小写不敏感，不再需要 `orgId`）；`/api/set-password` 同样以邮箱定位账号，首次初始化新增 `email` 与可选 `name`（缺省取邮箱前缀）
  - `UpsertUser` 保留给种子/测试，内部派生 `<name>@seed.local`；生产初始化走新增的 `UpsertUserWithEmail`
  - 管理端：创建用户必填邮箱；改邮箱不能清空；冲突分别返回 `email already used`
  - 前端：登录表单改「邮箱」+ `type=email`；`authApi.login(email, password)`
  - 校验：`TestHandler_Login` / `TestHandler_LoginWithoutOrg` / `TestHandler_SetPassword_*` / `TestHandler_AdminCreateUser` / `TestHandler_AdminUpdateUser` 同步；删除已不可能出现的「无邮箱跳过邮件」用例

### Added

- **任务邮件抄送：直接在 users 表里选人**
  - `jobs.notify_json` 增加 `cc: [userID…]`（与 `email` 同结构），不新增关系表——抄送对象就是同组织的真实用户
  - 保存时校验：去重、排除本人、最多 10 人、必须同组织（`validateJobCC` + `db.CountOrgUsers`）
  - 投递时 `jobCCUsers` 解析：同组织 + 有邮箱才发；没邮箱的进审计 `cc.skipped`，不阻塞主收件人
  - 邮件：`schedule.UserNotifyEvent.CC` → `EmailNotifier.send(..., cc)`，逐个 `RCPT TO` + `Cc:` 头（仅定时任务结果邮件带，任务到期/提醒邮件仍只发本人）
  - 站内信：抄送对象各收一条 `抄送 · <任务名>` 的副本（`source=job_run`，可追溯）
  - 界面：`/jobs` 表单新增「邮件抄送」选择器（同组织用户，无邮箱的置灰），`PUT` 时随 `notify` 一起提交；用户目录接口 `GET /api/users/directory` 只回 id / 名字 / 是否有邮箱
  - 校验：`TestValidateJobCC`（同组织/本人/跨组织/超量）、`TestJobCCResolution`（有邮箱解析、无邮箱跳过）、`TestBuildMailCC`（Cc 头有无）、`TestCCInboxSubject`

- **任务定义的「能力别名」：`files` / `web_search` / `sandbox`**
  - 起因：MCP 工具名随部署变化（`mcp_exa-websearch_web_search_exa`、`mcp_tavily_*`），沙箱开关与否也影响 `run_code` 是否存在；模板里写死具体名字换机器就失效
  - `Server.expandToolAliases`：`files` → `read_file`/`write_file`/`search_files`/`list_dir`；`sandbox` → `run_code`（沙箱未启用则展开为空）；`web_search` → 所有 `mcp_*` 且名字含 `search` 的工具；其余名字原样保留（未知名仍由校验报 `unknown tool`）
  - 展开点：`validateAIJobDefinition`（工具白名单与 allowWrite）、`runLLMStep`（注入给模型的工具表）、`defHasWrite`（写副作用判定，别名含写工具时任务不自动重试）、`checkToolAllowWrite`（allowWrite 里的别名同样展开）
  - 观察型模板改用别名：`tools: [recall, query_activity, remember, files, web_search, sandbox]`、`allowWrite: [files, web_search, sandbox]`、`maxRounds: 8`；prompt 说明「需要外部信息用 web_search 核实、需要计算用 sandbox、结论要留档用 write_file」
  - 校验：`TestExpandToolAliases`（四类展开、不误带非检索 MCP、沙箱开关影响、去重与未知名保留）、`TestDefinitionWithToolAliases`（别名过校验、`files` 能授权 `write_file`、无 allowWrite 时拒绝）、`TestDefHasWriteWithAliases`（`files` 视为写）

### Changed

- **回退「过程数据文件化」：正文回到数据库，`/.agent` 目录不再使用**
  - 对话：重建 `ai_session_messages`（迁移 `000023`），从 `/.agent/sessions/*.json` 导回 **158 条消息**；`/api/ai/sessions` 回到「库里读正文、库里写正文」，文件写入与删除逻辑全部移除
  - 任务执行：`job_runs.output` 恢复写入与读取（4KB 截断），从 64 个 `run.json` 导回正文；不再写 `run.json` / `steps.json` / `job.json`
  - 编排明细：`pipeline_runs.steps` 恢复完整步骤（从 `steps.json` 导回 1 条，其余 37 条本就是全量），删除 `payload_path` 与读取合并逻辑
  - 记忆：回到 `job_state`（`update_state` 工具 + 执行前注入），观察型模板改回 `query_activity` + `update_state`，去掉 `read_file` / `write_file` 与 `context.memory`
  - 站内信落点回到 `/jobs?id=N`，回复不再带记忆文件；RAG 恢复「隐藏目录一律跳过」，去掉 `.agent` 例外与 `/runs/` 载荷判断
  - 删除的模块：`agentdir.go`、`aisession_files.go`、`aisession_store.go`、`aijob_artifacts.go`、`jobrun_file.go`、`pipeline_payload.go`、`session_sync.go` 及对应测试；`-sync-sessions` / `-sync-job-runs` 开关一并移除
  - 库结构：`jobs` / `job_runs` / `pipeline_runs` / `ai_sessions` 删掉 `file_id`、`artifact_path`、`payload_path`；`schema_migrations` 回到 23
  - 磁盘：`preview/cm/.agent`、`preview/cm/yiiewang/.agent` 已删除（共 4.3 MB / 141 个文件），数据先导回库再删
  - 校验：`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 与 `pnpm build` 全绿；抽查会话 12 个、消息 158 条、任务执行正文 64 条、编排 92 条均在库

- **`.agent` 目录完整重构：按对象组织 + 统一 12 位 file_id**
  - 结构：`jobs/<jobFileID>/{job.json, memory.md, runs/<runFileID>/{run.json, steps.json}}`、`pipelines/<fileID>.json`（仅独立编排）、`sessions/<fileID>.json`；一次执行的“结果 + 每步明细”进同一目录，不再分居 `jobs/` 与 `pipelines/` 两棵树
  - id 统一：`jobs` / `job_runs` / `pipeline_runs` 各加 `file_id`（迁移 `000025`，12 位 base32，`file_id <> ''` 的部分唯一索引）；会话 16 位统一成 12 位；主键不变（整数/UUID 仍是内部键，只用于文件名的是 `file_id`）
  - 域：个人任务 `<org>/<user>/.agent`、公共任务 `<org>/.agent`（取消 `_global`）；任务已删的孤儿执行落 `jobs/_orphan/<runFileID>/`
  - 新增 `job.json`（定义快照，执行后刷新，标注“以库为准”）与 `.agent/README.md`（首次写入时生成的一次性自述）
  - 执行结束写 `run.json`；编排过程写 `runs/<runFileID>/steps.json`（任务内）/ `pipelines/<fileID>.json`（独立编排）；读取仍走库里的 `artifact_path` / `payload_path`
  - 数据搬迁一次性完成：`scripts/migrate-agent-layout.py`、`scripts/migrate-run-artifacts.py`；本地 `moved=55/pruned=4` + `moved=12/skipped=46`，最终 65 个 `run.json`、10 个会话、6 个 `job.json`，`_global` 已删除
  - 顺带修正公共任务数据：`jobs.org_id = 0`（每日工作总结）改为所属机构，否则产物无处归属
  - 校验：`TestAgentLayout`（路径与 12 位命名）、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`、`TestJobRunArtifactWriteAndHydrate` / `TestJobRunArtifactGlobalRoot`（机构域读取）；`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 全绿

- **会话正文不再入库：文件成为唯一事实来源（不做兼容）**
  - 迁移 `000022_drop_session_messages` 删除 `ai_session_messages`；`ai_sessions` 只留 `title`/`file_id`/时间/`summary`/`summary_upto`
  - 消息读写迁到 `server/aisession_store.go`：`PUT /messages` 在文件上做增量（按 `clientMsgId` 覆盖/追加、`truncateAfter` 截断、锚点不存在回 404），写完再刷 `updated_at`；`GET` 详情从文件读正文
  - 列表与压缩摘要仍走库（小字段）；活动查询 `chats` 改为「按 `updated_at` 收窄会话 → 读文件里的 user 消息」
  - `DeleteAISession` 只删元数据，文件由 `removeSessionFile` 删；`CreateAISession` 返回 `(id, fileId)`
  - 修一个越权写风险：`userRootByOwner` 在属主被删除（`GetUserNames` 返回空名）时不再退化成 `preview/<org>/`，回填时按「跳过」计数
  - 存量已于本地库执行：`sessions: total=11 written=9 skipped=2 failed=0`（2 个属主已删除）；顺带清掉误写到 `preview/cm/.agent` 的 2 个文件与 1 个孤儿文件
  - 校验：`TestAISessionCRUD`/`TestAISessionSummaryAndTouch`（元数据与 touch 语义）、`TestApplyMessageUpsert`（追加/覆盖/截断/锚点未命中/不改入参）、`TestHandler_AISessionMessages`（接口层往返与 404）、`TestSessionFileLifecycle`、`TestBackfillSessionFiles`

- **存量会话回填 + 维护开关 `-sync-sessions`**
  - `./workbench -sync-sessions`：只做回填，不启动 HTTP/调度，打印 `total/written/skipped/failed`；实现为 `server.BackfillSessionFiles`（复用 `syncSessionFile`，幂等，重复执行只覆盖不新增）
  - 新增 `db.ListAISessionRefs`（跨用户取会话定位信息）与 `syncSessionFile`（返回相对路径，接口与回填共用）
  - 已在本地库执行：11 个会话 → `/.agent/sessions/<fileId>.json`（43KB–435KB），`fileId` 由迁移 `000021` 回填
  - 校验：`TestBackfillSessionFiles`（全量写入、文件数与后缀、二次执行幂等）

- **会话文件改用短 ID 命名（不再用标题）**
  - 迁移 `000021_session_file_id`：`ai_sessions.file_id`（存量用 `randomblob(8)` 回填并建唯一索引）；新会话由 `newSessionFileID()` 生成 12 位小写 base32（字符集去掉 `l/o/0/1`，60 bit 熵）
  - 文件路径 `/.agent/sessions/<fileId>.json`；标题继续留在 JSON 的 `name` 里，随时可改而不影响文件名；`fileId` 同时下发到接口与文件内容
  - 早期按标题命名的 `<id>-<slug>.md` / `.json` 在下次写入时清理
  - 校验：`TestNewSessionFileID`（定长、字符集、千次不重复）、`TestSessionDataPath`（用 fileId、缺失退化为数字 id）、`TestSessionFileLifecycle` 同步更新

- **过程数据根目录改名并隐藏：`/.agent/`（原 `/workbench/`）**
  - 名字与仓库/产品重名容易混淆，改为点号开头；命中 `server.hidden: [".*"]` 默认不出现在文件树
  - `/api/tree` 新增 `showHidden=1`；侧栏头部加「眼睛」按钮切换，偏好存 `localStorage['wb-show-hidden']`，切换后整树重载（`treeStore.reset()` 后重读根）
  - 开关状态可见化：按钮加激活态（`.icon-btn.active`，紫色描边）、`aria-pressed`、title 标注当前状态；切换后 toast 反馈，且当 `/.agent` 尚未生成时提示「还没有内容，跑一次任务或发一条消息后出现」——避免"点了没反应"的误判
  - 目录结构：`jobs/<id>-<slug>/{memory.md,runs/<runId>/output.md}`、`pipelines/<runId>/steps.json`、`sessions/<id>-<slug>.md`、`skills/`（预留）
  - **对话写入文件（不再是"预留导出"）**：会话消息保存成功后覆盖写 `/.agent/sessions/<id>-<slug>.json`，压缩后同步更新，删除会话时一并删文件；库仍是唯一事实来源，文件是镜像
  - **格式为 JSON 而非 Markdown**：`{schema:"workbench.conversation", schemaVersion:1, exportedAt, data:{conversation:{id,name,createdAt,lastMessageAt,summary,summaryUpto,messageCount,messages[]}}}`；`messages[]` 保留 `role` / `content` / `clientMsgId` / `createdAt` / `extras`（工具调用、引用文件等），比 Markdown 保真且可被程序再消费（导出、迁移、切片）。消息读取补 `createdAt`；旧版 `.md` 镜像在下次写入时自动清理
  - 索引与感知口径：`memory.md` 与 `sessions/*.json` 进 RAG；`pipelines/**` 与 `**/runs/**` 跳过；`query_activity(files)` 额外跳过会话镜像（每条消息都在变，不算「动静」）
  - 修一个隐藏目录带来的回归：RAG 遍历原本跳过所有点号目录，会让 `/.agent` 里的记忆与对话永不进索引；抽出 `shouldSkipEntry` 对 `.agent` 开例外（其它点号目录仍跳过），并补 `TestShouldSkipEntry` / `TestProcessPayloadPath`
  - 校验：`TestRenderSessionMarkdown`（标题/摘要/角色映射/空消息跳过）、`TestSessionDataPath`、`TestSessionMarkdownLifecycle`（落盘内容与删除）；`TestWorkbenchLayout` 等路径断言同步到 `/.agent`

- **用户工作区目录规范：过程数据统一收敛到 `/workbench/`**
  - 布局：`/workbench/jobs/<id>-<slug>/memory.md`、`.../runs/<runId>/output.md`、`/workbench/pipelines/<runId>/steps.json`，`sessions/` 与 `skills/` 预留
  - 记忆路径改由系统生成（`context_json.memory` 可覆盖），执行前注入 prompt；模板不再写死 `/memory/...`（该目录是用户自己的笔记，已有真实内容，不混入系统数据）
  - RAG 跳过载荷子树（`pipelines/**`、`**/runs/**`），`memory.md` 照常索引；`query_activity(files)` 同样跳过，避免执行明细淹没真实改动
  - 新增 `workbench_dir.go`（路径构造 + `isProcessDataPath` / `isProcessPayloadPath`）；旧路径函数删除
  - 校验：`TestWorkbenchLayout`、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`，并更新受影响的产物路径测试

- **编排运行明细外置（P1 收尾）**：`pipeline_runs.steps` 只留摘要，`output` / `reasoning` / `log` 写文件
  - 迁移 `000020_pipeline_payload_path` 加 `payload_path`；落库闭包改为「摘要 JSON + `/runs/_pipeline/<runId>/steps.json`（8MB 上限）」
  - 读侧 `hydratePipelineRun`：详情与 SSE 首帧按 `payload_path` 合并明细回来；文件缺失/损坏时退回摘要，不报错——前端结构不变，无需改动
  - 收益：列表与轮询不再搬运大字段；单步日志可在文件浏览器里直接看、RAG 可索引
  - 校验：`TestSlimSteps`（摘要不含 output/reasoning/log、保留 id/status/耗时）、`TestPipelinePayloadRoundtrip`（落盘→合并→删文件后退回摘要）

- **写入能力抽出共用层 `fsWriteUnder`，AI 工具与任务执行共用同一套路径规则**
  - `pathfs.go` 把 `resolveUserPathSafe` / `ensureUserDir` 拆出以 root 为参数的 `resolvePathUnder` / `ensureDirUnder`（iris 版变成薄壳），新增 `fsx.go` 的 `fsWriteUnder(root, path, content, maxBytes)`：路径归一 → 逐级建目录（每层校验真实路径在根内）→ 写文件，返回 `{Path, Bytes, Overwritten}`
  - `write_file` 改为调用它，行为不变（256KB 上限、错误文案、`overwritten` 标记、RAG 索引钩子都保持；`gofmt`+全量测试通过即验证）
  - 任务执行产物落盘：`/runs/<jobID>-<slug>/<runId>/output.md`，上限 512KB；空跑（`SKIP`）与空输出不写；写失败只记日志，不影响任务成败；落盘路径进 `job.run.finish` 审计的 `artifact` 字段
  - `artifactSlug` 只保留字母数字/中文/`-_`，截断 24 字符，空名退化为 `job-<id>`
  - 校验：`TestFsWriteUnder`（多级建目录、归一、覆盖标记、上限、非法名、穿越拒绝）、`TestRunArtifactPath`、`TestWriteRunArtifact`（落盘内容、空跑/空输出不写）

- **「回复」把记忆文件挂进对话（第 3 步，闭环）**
  - `POST /api/inbox/{id}/reply` 新增返回 `memoryPath`：从消息 `link`（`/file#/<编码路径>`）反解，只认这一种形态，其它返回空
  - 前端回复时把该路径塞进 `workbench:ai-prefill` 的 `files`；`AiChat` 收到后并入 `pendingCtxFiles`（去重），用户直接提问即可让模型读到任务写的那份记忆
  - 对话侧写回沿用现有 `write_file`（需审批）；任务下一轮 `read_file` 读到的就是改过的内容——**改记忆 = 给 agent 下指令**
  - 校验：`TestMemoryPathFromLink`（编码/未编码/空/坏转义/非文件落点）、既有 `TestInboxReply` 与 `TestJobInboxLink` 保持通过

- **站内信落点指向记忆文件（第 2 步）**
  - 任务 `context_json.memory` 存记忆文件路径；有值时站内信 `link` 直接打开该文件（`/file#/<url 编码路径>`），正文末尾补一行「记忆：/memory/xxx.md（本轮结论已写入，点标题可直接打开）」
  - 无记忆文件的任务仍回 `/jobs?id=N`；空跑（`SKIP`）不投递也不改落点
  - hash 构造与前端 `getHashPath()` 对齐：`#/` 自带一个前导斜杠，所以编码前先去掉路径首 `/`，`decodeURIComponent` 后正好是绝对路径（否则会变成 `//memory/...`）
  - 观察型模板预填 `memoryPath=/memory/daily-observe.md`，随表单回落 `context.memory`
  - 校验：`TestJobMemoryPath`（解析容错）、`TestJobInboxLink`（无记忆回任务详情、有记忆可逆编解码、前导斜杠不重复）

- **任务记忆改为文件承载（`/memory/*.md`），DB 只留控制字段**
  - 观察型模板改造：cron `0 */2 * * *`、`tools: [read_file, query_activity, write_file]`、`allowWrite: [write_file]`、记忆文件 `/memory/daily-observe.md`；prompt 规定「先读记忆 → 查动静 → 无新结论输出 SKIP 且不写文件 → 有结论则追加记忆并输出 ≤4 行」
  - 理由：文件已有沙箱/浏览器/RAG/对话引用，「人改文件 = 给 agent 下指令」；`job_state` 只保留 `status`/`iteration`/`meta`（游标、配额），因为调度正确性不能交给模型写文件
  - 引导卡与模板说明同步（每 2 小时、记忆文件路径、除记忆外不写）
  - 校验：`TestObserveTemplateDefinition`（三工具在表内、Definition 可过保存校验、未知工具在保存期被拒）；`go test -tags sqlite_fts5 ./...` 与 `pnpm build` 通过

- **`/jobs` 观察任务引导（能力铺路，不替用户决定）**
  - 列表顶部出现一条引导卡，条件：当前没有任何任务的 Definition 把 `query_activity` 当工具、且未被手动忽略、且没在搜索
  - 卡片说明「让我每天读一遍最近的动静，只在有结论时发站内信；预算 3 条/天、夜间不打扰」，两个动作：`暂时不用`（写 `localStorage['wb-observer-hint']=1`，之后不再出现）/ `创建观察任务`
  - 「创建观察任务」跳 `?id=new&tpl=observe`，新建表单直接套用「观察型」模板（不新增页面、不预置任务）；保存后 URL 的 `tpl` 参数被清掉
  - 模板 prompt 改为管家口吻（同事发消息式：一句结论、不寒暄、不列长清单），仍保留 `SKIP` 契约
  - 校验：`pnpm build` 通过；检测条件走 `definition.steps[].with.tools` 结构判定，不依赖任务名

- **任务完成时间 + 日历按完成日收窄**（已完成的任务不再铺到原定截止日）
  - 新增列 `tasks.completed_at`（迁移 `000019_task_completed_at`）：`status` 迁到 `done` 时写一次，已完成任务再保存其它字段**不刷新**，迁出 `done` 清空；存量的已完成任务按 `updated_at` 近似回填
  - `TaskItem.CompletedAt` 随列表/详情下发（`completedAt`）；`AddTask` 直接建成 done 也会带时间
  - 前端 `taskSpanEnd(t)`：已完成且有完成时间 → 结束日取 `min(due, 完成日)`；无 `due` → 收到完成日；完成日晚于截止 → 仍按 `due`；缺完成时间/未完成 → 原逻辑不变
  - 日历的 5 处跨度计算（周甘特取数、轨道打包排序、甘特条宽度、覆盖日期、时间轴裁剪）统一改走该函数
  - 校验：`TestTaskCompletedAt`（写入 / 重复保存不刷新 / 迁出清空 / 直接建成 done）；`taskSpanEnd` 用 5 组样例验证（含「完成早于截止」「无 due」「完成晚于截止」「缺完成时间」）
  - 说明：`updated_at` 在改标题、调优先级、拖排序时都会变，所以不能顶替完成时间

- **原型合并页 `frontend/prototype/index.html`**：把 10 份独立原型（桌面深/浅、移动三套、Todo 月视图/看板/日历、编辑弹窗两份）合成一页，顶部导航跳转
  - 各原型样式按作用域重命名（`.p1` … `.p10`），`:root` 令牌、`body` 复位、`*` 重置都收敛在各自作用域内，互不覆盖
  - 合并前做了三处等价改写：`position: fixed` → `absolute`（浮层/弹窗不再盖住整页）、`min-height:100vh` → `0`、`id` 加 `pN-` 前缀并同步 `url(#…)` / `href="#…"` / `for="…"`（跨节不会再撞 `uid`、`ringGrad` 这类同名 id）
  - 原文件全部保留，可单独打开对照；合并页只做展示，不替代源文件
  - 校验：headless Chrome 逐节渲染（深色桌面、浅色桌面、移动端、编辑弹窗），确认样式不串味、弹层不溢出；`grep` 确认合并页无重复 id

- **代码高亮折叠预览**：代码文件 hljs 高亮 + 区块折叠，超大文件降级纯文本；修复二进制文件预览与下载
- **音视频在线预览**：媒体短时效 ticket 流式播放（分享模式 blob 整文件回退）
- **AI 对话助手**（OpenAI 兼容协议代理，`config.yaml` `ai:` 段或 `AI_BASE_URL`/`AI_API_KEY`/`AI_MODEL` 环境变量）：右下角浮动面板（fab-dock 统一悬浮容器），SSE 流式输出、markdown 渲染（复用文件预览高亮链路）、推理模型思考过程折叠展示（`reasoning_content`）、`@` 引用文件（文件树选择器，多选，内容并入当轮 user 消息）、停止生成、面板拖拽调宽（持久化）；API key 只留后端，前端经 `/api/ai/chat` 代理访问，透传 `X-Model-Request-Id`/`X-QA-Id`/`X-Session-Id` 链路排障头
- **AI 会话历史**（SQLite `ai_sessions` 表，迁移 000006）：每轮对话自动落库（流式中 3s 节流，刷新/断网保住半截回复），历史列表可恢复继续沟通，刷新后自动接上最近会话（页签内主动新开除外），支持删除；修复详情接口 `json.RawMessage` Scan 500（TEXT 需经 string 中转，附回归测试）
- **AI 消息操作**：hover 显示工具条——复制任意消息、重新生成末尾回复（复用原提问与引用文件）、回复保存为文件（`/ai/YYYY-MM-DD-主题.md`，自动建目录）
- **文档 AI 摘要**：文件 tab 工具栏新增「AI 摘要」按钮（仅 markdown 文件显示），一键引用当前文档并让 AI 总结（`workbench:ai-ask` 全局事件，其他场景可复用）
- **Todo ↔ File 关联**（任务 `files` 字段，迁移 000005）：todo 编辑弹窗经文件树选择器（`FilePickerModal`，支持上传）关联文件，chips 点击直达文件；文件浏览顶部「关联任务」条可跳转定位任务（关闭弹窗自动回跳）、「挂到任务」反向建立关联（`TaskPickerModal` 未完成任务多选）；版本 md5 与旧数据兼容（空关联归一为 nil + omitempty）
- **markdown 编辑器视图模式切换**：分屏 / 仅编辑 / 仅预览三态循环切换
- **统一弹窗外壳 `ModalShell`**：遮罩/ESC（层叠栈只关最上层）/层级管理收敛，PromptModal、ShareModal、SharePasswordModal、用户菜单弹窗迁移；全局 z-index 层级变量表（`--z-*`）替代散落魔法数
- **全局悬浮按钮区 fab-dock**：Markdown 目录与 AI 按钮统一容器叠放（order 控制），组件间零感知

### Security

- **首个管理员创建需一次性初始化 token**：启动时生成 setup token，防止裸奔部署被抢注管理员
- **AI api_key 不落 config**：仅 `AI_API_KEY` 环境变量传入；README 增补部署安全指南（admin 初始化、nginx HTTPS、secrets 环境变量化）

### Fixed

- **全局 `.modal-mask` 遮挡 Element Plus 弹层**：z-index 9000 高于 EP 弹层（2000+），弹窗内下拉/日期选择被遮罩盖住；统一为 1000（`--z-modal`）
- **fab-dock 浮于移动端抽屉遮罩之上**：抽屉展开时悬浮按钮仍可点击；层级降为 898（`--z-fab-dock`）
- **关联任务跳转后二次点击无响应**：TodoView 定位 watcher 首次成功即停，KeepAlive 缓存下 setup 不再执行；改为持续监听 `?task=`
- **路由切换后 Markdown 目录悬浮按钮残留**：IndexView 被 KeepAlive 缓存不卸载，Teleport 到 fab-dock 的按钮残留到其他路由；`onDeactivated` 隐藏、`onActivated` 恢复

### Fixed

- **`run.json` 的步骤是转义字符串而不是结构化字段**：`jobRunFileRun.Steps` 原为 `string`，回填时直接塞了库里的 `steps_summary`（本身就是 JSON 文本），于是整段明细被二次转义成一个超长字符串，`output` 反而只剩「## 执行步骤」的骨架
  - 改为 `steps []slimStep`：每步只留 `id`/`uses`/`status`/`durationMs`/`attempt(s)`，`output`/`reasoning`/`log` 不重复进 `run.json`（明细在同目录 `steps.json`）
  - 执行结束时由 `writeRunArtifact` 用 `slimSteps(res.Steps)` 填充；`stepsSummary` 字段彻底移除
  - 存量 65 个 `run.json` 用 `scripts/normalize-run-json.py` 规范化：解析旧字符串 → 明细写 `steps.json` → `run.json` 换成骨架数组 → 旧 `output` 若是骨架则提升为该步真实正文（57 个转换、8 个本就无该字段、0 失败）
  - 校验：`TestRenderJobRunJSONStructure`（steps 是数组、无 `stepsSummary`、明细不重复）、`TestParseJobRunJSONToleratesLegacy`（旧文件仍可读）

### Changed

- **邮箱成为用户唯一键且必填**
  - 迁移 `000023_users_email_key`：现有邮箱统一小写去空格；空邮箱回填 `<name>@workbench.local`（本地 `admin` 已回填，可在设置里改）；建唯一索引 `idx_users_email`
  - `db.CheckEmail`：必填 + 格式校验（单个 `@`、域名含点、无空白），`NormalizeEmail` 统一小写；`ErrEmailRequired/ErrEmailInvalid/ErrEmailTaken`
  - `CreateUser` / `UpdateUserEmailByID` 强制校验并查重（`EmailTaken` 支持排除自己）；清空邮箱现在会被拒绝
  - 登录改为**只认邮箱**（`POST /api/login {email, password}`，大小写不敏感，不再需要 `orgId`）；`/api/set-password` 同样以邮箱定位账号，首次初始化新增 `email` 与可选 `name`（缺省取邮箱前缀）
  - `UpsertUser` 保留给种子/测试，内部派生 `<name>@seed.local`；生产初始化走新增的 `UpsertUserWithEmail`
  - 管理端：创建用户必填邮箱；改邮箱不能清空；冲突分别返回 `email already used`
  - 前端：登录表单改「邮箱」+ `type=email`；`authApi.login(email, password)`
  - 校验：`TestHandler_Login` / `TestHandler_LoginWithoutOrg` / `TestHandler_SetPassword_*` / `TestHandler_AdminCreateUser` / `TestHandler_AdminUpdateUser` 同步；删除已不可能出现的「无邮箱跳过邮件」用例

### Added

- **任务邮件抄送：直接在 users 表里选人**
  - `jobs.notify_json` 增加 `cc: [userID…]`（与 `email` 同结构），不新增关系表——抄送对象就是同组织的真实用户
  - 保存时校验：去重、排除本人、最多 10 人、必须同组织（`validateJobCC` + `db.CountOrgUsers`）
  - 投递时 `jobCCUsers` 解析：同组织 + 有邮箱才发；没邮箱的进审计 `cc.skipped`，不阻塞主收件人
  - 邮件：`schedule.UserNotifyEvent.CC` → `EmailNotifier.send(..., cc)`，逐个 `RCPT TO` + `Cc:` 头（仅定时任务结果邮件带，任务到期/提醒邮件仍只发本人）
  - 站内信：抄送对象各收一条 `抄送 · <任务名>` 的副本（`source=job_run`，可追溯）
  - 界面：`/jobs` 表单新增「邮件抄送」选择器（同组织用户，无邮箱的置灰），`PUT` 时随 `notify` 一起提交；用户目录接口 `GET /api/users/directory` 只回 id / 名字 / 是否有邮箱
  - 校验：`TestValidateJobCC`（同组织/本人/跨组织/超量）、`TestJobCCResolution`（有邮箱解析、无邮箱跳过）、`TestBuildMailCC`（Cc 头有无）、`TestCCInboxSubject`

- **任务定义的「能力别名」：`files` / `web_search` / `sandbox`**
  - 起因：MCP 工具名随部署变化（`mcp_exa-websearch_web_search_exa`、`mcp_tavily_*`），沙箱开关与否也影响 `run_code` 是否存在；模板里写死具体名字换机器就失效
  - `Server.expandToolAliases`：`files` → `read_file`/`write_file`/`search_files`/`list_dir`；`sandbox` → `run_code`（沙箱未启用则展开为空）；`web_search` → 所有 `mcp_*` 且名字含 `search` 的工具；其余名字原样保留（未知名仍由校验报 `unknown tool`）
  - 展开点：`validateAIJobDefinition`（工具白名单与 allowWrite）、`runLLMStep`（注入给模型的工具表）、`defHasWrite`（写副作用判定，别名含写工具时任务不自动重试）、`checkToolAllowWrite`（allowWrite 里的别名同样展开）
  - 观察型模板改用别名：`tools: [recall, query_activity, remember, files, web_search, sandbox]`、`allowWrite: [files, web_search, sandbox]`、`maxRounds: 8`；prompt 说明「需要外部信息用 web_search 核实、需要计算用 sandbox、结论要留档用 write_file」
  - 校验：`TestExpandToolAliases`（四类展开、不误带非检索 MCP、沙箱开关影响、去重与未知名保留）、`TestDefinitionWithToolAliases`（别名过校验、`files` 能授权 `write_file`、无 allowWrite 时拒绝）、`TestDefHasWriteWithAliases`（`files` 视为写）

### Changed

- **回退「过程数据文件化」：正文回到数据库，`/.agent` 目录不再使用**
  - 对话：重建 `ai_session_messages`（迁移 `000023`），从 `/.agent/sessions/*.json` 导回 **158 条消息**；`/api/ai/sessions` 回到「库里读正文、库里写正文」，文件写入与删除逻辑全部移除
  - 任务执行：`job_runs.output` 恢复写入与读取（4KB 截断），从 64 个 `run.json` 导回正文；不再写 `run.json` / `steps.json` / `job.json`
  - 编排明细：`pipeline_runs.steps` 恢复完整步骤（从 `steps.json` 导回 1 条，其余 37 条本就是全量），删除 `payload_path` 与读取合并逻辑
  - 记忆：回到 `job_state`（`update_state` 工具 + 执行前注入），观察型模板改回 `query_activity` + `update_state`，去掉 `read_file` / `write_file` 与 `context.memory`
  - 站内信落点回到 `/jobs?id=N`，回复不再带记忆文件；RAG 恢复「隐藏目录一律跳过」，去掉 `.agent` 例外与 `/runs/` 载荷判断
  - 删除的模块：`agentdir.go`、`aisession_files.go`、`aisession_store.go`、`aijob_artifacts.go`、`jobrun_file.go`、`pipeline_payload.go`、`session_sync.go` 及对应测试；`-sync-sessions` / `-sync-job-runs` 开关一并移除
  - 库结构：`jobs` / `job_runs` / `pipeline_runs` / `ai_sessions` 删掉 `file_id`、`artifact_path`、`payload_path`；`schema_migrations` 回到 23
  - 磁盘：`preview/cm/.agent`、`preview/cm/yiiewang/.agent` 已删除（共 4.3 MB / 141 个文件），数据先导回库再删
  - 校验：`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 与 `pnpm build` 全绿；抽查会话 12 个、消息 158 条、任务执行正文 64 条、编排 92 条均在库

- **`.agent` 目录完整重构：按对象组织 + 统一 12 位 file_id**
  - 结构：`jobs/<jobFileID>/{job.json, memory.md, runs/<runFileID>/{run.json, steps.json}}`、`pipelines/<fileID>.json`（仅独立编排）、`sessions/<fileID>.json`；一次执行的“结果 + 每步明细”进同一目录，不再分居 `jobs/` 与 `pipelines/` 两棵树
  - id 统一：`jobs` / `job_runs` / `pipeline_runs` 各加 `file_id`（迁移 `000025`，12 位 base32，`file_id <> ''` 的部分唯一索引）；会话 16 位统一成 12 位；主键不变（整数/UUID 仍是内部键，只用于文件名的是 `file_id`）
  - 域：个人任务 `<org>/<user>/.agent`、公共任务 `<org>/.agent`（取消 `_global`）；任务已删的孤儿执行落 `jobs/_orphan/<runFileID>/`
  - 新增 `job.json`（定义快照，执行后刷新，标注“以库为准”）与 `.agent/README.md`（首次写入时生成的一次性自述）
  - 执行结束写 `run.json`；编排过程写 `runs/<runFileID>/steps.json`（任务内）/ `pipelines/<fileID>.json`（独立编排）；读取仍走库里的 `artifact_path` / `payload_path`
  - 数据搬迁一次性完成：`scripts/migrate-agent-layout.py`、`scripts/migrate-run-artifacts.py`；本地 `moved=55/pruned=4` + `moved=12/skipped=46`，最终 65 个 `run.json`、10 个会话、6 个 `job.json`，`_global` 已删除
  - 顺带修正公共任务数据：`jobs.org_id = 0`（每日工作总结）改为所属机构，否则产物无处归属
  - 校验：`TestAgentLayout`（路径与 12 位命名）、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`、`TestJobRunArtifactWriteAndHydrate` / `TestJobRunArtifactGlobalRoot`（机构域读取）；`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 全绿

- AI 面板输入区改 DeepSeek 风格卡片（textarea 融入、圆形发送钮、引用 chips 在卡片上方）
- todo 编辑弹窗「关联文件」UI 重做：label 行选择入口 + 文件名 chips + 虚线空态占位，移除手动路径输入
- 后端自然排序工具（章节号路径感知）从 server.go 独立到 sortutil.go；移动视图公共样式抽 `styles/mobile.css`

### Added（独立移动端 UI）

- **完全两套 UI**：移动端走 `/m/*` 独立路由（MobileLayout + `views/mobile/*`），PC 端零改动；窄视口（≤900px）访问 PC 路径自动 redirect 到移动版，桌面打开 `/m` 回 PC；登录页不分流，分享页有移动专属视图（`/m/s/:token`）。共用 api/stores/lib 与纯展示组件（FileViewer、ModalShell 等），仅视图层独立
- **MobileLayout**：底部导航（首页/文件/AI/Todo/我的），100dvh + safe-area
- **MHome / MProfile**：时段问候 + 功能入口卡片；用户信息 + 组织切换 + 登出
- **MFiles / MFileView**：单层目录下钻（query 驱动可回退）；文件预览复用 FileViewer（markdown/代码/媒体全类型），内链拦截走移动路由
- **MAI**：全屏 AI 对话页（进入自动恢复最近会话、@ 引用、思考过程、历史会话、消息操作）——对话核心逻辑抽 `composables/useAIChat`、消息样式抽全局 `styles/ai-chat.css`，与 PC 面板共用
- **MTodo**：按状态分组的任务列表（轻编辑：勾选/状态切换，失败回滚），详情 markdown 渲染、关联文件可跳移动预览；四象限/甘特等复杂视图留在 PC
- **ModalShell ≤900px 全屏化 + 触屏适配**：FilePickerModal 行高/热区加大、树占满可用高度（移动端弹窗共用）

## [1.1.4] - 2026-10-26

### Fixed

- **Markdown 预览中 mermaid 渲染失败**（报 `Syntax error in text`）：mermaid 代码块此前会落入 highlight.js 的 `highlightAuto`，被插入 `<span>` 标签；mermaid 的 `run()` 以节点 `innerHTML` 作为源码，这些标签被当成源码文本导致解析失败。现 mermaid 代码块原样输出（仅转义 `&`、`<`、`>`），文件预览与 todo 编辑器预览一致
- **侧栏折叠按钮位置**：`left` 加 `Math.max(0, ...)` 下限钳制，分享模式下折叠时不再算出 `-6px` 导致按钮左半边被视口左缘裁掉

### Fixed

- **`run.json` 的步骤是转义字符串而不是结构化字段**：`jobRunFileRun.Steps` 原为 `string`，回填时直接塞了库里的 `steps_summary`（本身就是 JSON 文本），于是整段明细被二次转义成一个超长字符串，`output` 反而只剩「## 执行步骤」的骨架
  - 改为 `steps []slimStep`：每步只留 `id`/`uses`/`status`/`durationMs`/`attempt(s)`，`output`/`reasoning`/`log` 不重复进 `run.json`（明细在同目录 `steps.json`）
  - 执行结束时由 `writeRunArtifact` 用 `slimSteps(res.Steps)` 填充；`stepsSummary` 字段彻底移除
  - 存量 65 个 `run.json` 用 `scripts/normalize-run-json.py` 规范化：解析旧字符串 → 明细写 `steps.json` → `run.json` 换成骨架数组 → 旧 `output` 若是骨架则提升为该步真实正文（57 个转换、8 个本就无该字段、0 失败）
  - 校验：`TestRenderJobRunJSONStructure`（steps 是数组、无 `stepsSummary`、明细不重复）、`TestParseJobRunJSONToleratesLegacy`（旧文件仍可读）

### Changed

- **邮箱成为用户唯一键且必填**
  - 迁移 `000023_users_email_key`：现有邮箱统一小写去空格；空邮箱回填 `<name>@workbench.local`（本地 `admin` 已回填，可在设置里改）；建唯一索引 `idx_users_email`
  - `db.CheckEmail`：必填 + 格式校验（单个 `@`、域名含点、无空白），`NormalizeEmail` 统一小写；`ErrEmailRequired/ErrEmailInvalid/ErrEmailTaken`
  - `CreateUser` / `UpdateUserEmailByID` 强制校验并查重（`EmailTaken` 支持排除自己）；清空邮箱现在会被拒绝
  - 登录改为**只认邮箱**（`POST /api/login {email, password}`，大小写不敏感，不再需要 `orgId`）；`/api/set-password` 同样以邮箱定位账号，首次初始化新增 `email` 与可选 `name`（缺省取邮箱前缀）
  - `UpsertUser` 保留给种子/测试，内部派生 `<name>@seed.local`；生产初始化走新增的 `UpsertUserWithEmail`
  - 管理端：创建用户必填邮箱；改邮箱不能清空；冲突分别返回 `email already used`
  - 前端：登录表单改「邮箱」+ `type=email`；`authApi.login(email, password)`
  - 校验：`TestHandler_Login` / `TestHandler_LoginWithoutOrg` / `TestHandler_SetPassword_*` / `TestHandler_AdminCreateUser` / `TestHandler_AdminUpdateUser` 同步；删除已不可能出现的「无邮箱跳过邮件」用例

### Added

- **任务邮件抄送：直接在 users 表里选人**
  - `jobs.notify_json` 增加 `cc: [userID…]`（与 `email` 同结构），不新增关系表——抄送对象就是同组织的真实用户
  - 保存时校验：去重、排除本人、最多 10 人、必须同组织（`validateJobCC` + `db.CountOrgUsers`）
  - 投递时 `jobCCUsers` 解析：同组织 + 有邮箱才发；没邮箱的进审计 `cc.skipped`，不阻塞主收件人
  - 邮件：`schedule.UserNotifyEvent.CC` → `EmailNotifier.send(..., cc)`，逐个 `RCPT TO` + `Cc:` 头（仅定时任务结果邮件带，任务到期/提醒邮件仍只发本人）
  - 站内信：抄送对象各收一条 `抄送 · <任务名>` 的副本（`source=job_run`，可追溯）
  - 界面：`/jobs` 表单新增「邮件抄送」选择器（同组织用户，无邮箱的置灰），`PUT` 时随 `notify` 一起提交；用户目录接口 `GET /api/users/directory` 只回 id / 名字 / 是否有邮箱
  - 校验：`TestValidateJobCC`（同组织/本人/跨组织/超量）、`TestJobCCResolution`（有邮箱解析、无邮箱跳过）、`TestBuildMailCC`（Cc 头有无）、`TestCCInboxSubject`

- **任务定义的「能力别名」：`files` / `web_search` / `sandbox`**
  - 起因：MCP 工具名随部署变化（`mcp_exa-websearch_web_search_exa`、`mcp_tavily_*`），沙箱开关与否也影响 `run_code` 是否存在；模板里写死具体名字换机器就失效
  - `Server.expandToolAliases`：`files` → `read_file`/`write_file`/`search_files`/`list_dir`；`sandbox` → `run_code`（沙箱未启用则展开为空）；`web_search` → 所有 `mcp_*` 且名字含 `search` 的工具；其余名字原样保留（未知名仍由校验报 `unknown tool`）
  - 展开点：`validateAIJobDefinition`（工具白名单与 allowWrite）、`runLLMStep`（注入给模型的工具表）、`defHasWrite`（写副作用判定，别名含写工具时任务不自动重试）、`checkToolAllowWrite`（allowWrite 里的别名同样展开）
  - 观察型模板改用别名：`tools: [recall, query_activity, remember, files, web_search, sandbox]`、`allowWrite: [files, web_search, sandbox]`、`maxRounds: 8`；prompt 说明「需要外部信息用 web_search 核实、需要计算用 sandbox、结论要留档用 write_file」
  - 校验：`TestExpandToolAliases`（四类展开、不误带非检索 MCP、沙箱开关影响、去重与未知名保留）、`TestDefinitionWithToolAliases`（别名过校验、`files` 能授权 `write_file`、无 allowWrite 时拒绝）、`TestDefHasWriteWithAliases`（`files` 视为写）

### Changed

- **回退「过程数据文件化」：正文回到数据库，`/.agent` 目录不再使用**
  - 对话：重建 `ai_session_messages`（迁移 `000023`），从 `/.agent/sessions/*.json` 导回 **158 条消息**；`/api/ai/sessions` 回到「库里读正文、库里写正文」，文件写入与删除逻辑全部移除
  - 任务执行：`job_runs.output` 恢复写入与读取（4KB 截断），从 64 个 `run.json` 导回正文；不再写 `run.json` / `steps.json` / `job.json`
  - 编排明细：`pipeline_runs.steps` 恢复完整步骤（从 `steps.json` 导回 1 条，其余 37 条本就是全量），删除 `payload_path` 与读取合并逻辑
  - 记忆：回到 `job_state`（`update_state` 工具 + 执行前注入），观察型模板改回 `query_activity` + `update_state`，去掉 `read_file` / `write_file` 与 `context.memory`
  - 站内信落点回到 `/jobs?id=N`，回复不再带记忆文件；RAG 恢复「隐藏目录一律跳过」，去掉 `.agent` 例外与 `/runs/` 载荷判断
  - 删除的模块：`agentdir.go`、`aisession_files.go`、`aisession_store.go`、`aijob_artifacts.go`、`jobrun_file.go`、`pipeline_payload.go`、`session_sync.go` 及对应测试；`-sync-sessions` / `-sync-job-runs` 开关一并移除
  - 库结构：`jobs` / `job_runs` / `pipeline_runs` / `ai_sessions` 删掉 `file_id`、`artifact_path`、`payload_path`；`schema_migrations` 回到 23
  - 磁盘：`preview/cm/.agent`、`preview/cm/yiiewang/.agent` 已删除（共 4.3 MB / 141 个文件），数据先导回库再删
  - 校验：`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 与 `pnpm build` 全绿；抽查会话 12 个、消息 158 条、任务执行正文 64 条、编排 92 条均在库

- **`.agent` 目录完整重构：按对象组织 + 统一 12 位 file_id**
  - 结构：`jobs/<jobFileID>/{job.json, memory.md, runs/<runFileID>/{run.json, steps.json}}`、`pipelines/<fileID>.json`（仅独立编排）、`sessions/<fileID>.json`；一次执行的“结果 + 每步明细”进同一目录，不再分居 `jobs/` 与 `pipelines/` 两棵树
  - id 统一：`jobs` / `job_runs` / `pipeline_runs` 各加 `file_id`（迁移 `000025`，12 位 base32，`file_id <> ''` 的部分唯一索引）；会话 16 位统一成 12 位；主键不变（整数/UUID 仍是内部键，只用于文件名的是 `file_id`）
  - 域：个人任务 `<org>/<user>/.agent`、公共任务 `<org>/.agent`（取消 `_global`）；任务已删的孤儿执行落 `jobs/_orphan/<runFileID>/`
  - 新增 `job.json`（定义快照，执行后刷新，标注“以库为准”）与 `.agent/README.md`（首次写入时生成的一次性自述）
  - 执行结束写 `run.json`；编排过程写 `runs/<runFileID>/steps.json`（任务内）/ `pipelines/<fileID>.json`（独立编排）；读取仍走库里的 `artifact_path` / `payload_path`
  - 数据搬迁一次性完成：`scripts/migrate-agent-layout.py`、`scripts/migrate-run-artifacts.py`；本地 `moved=55/pruned=4` + `moved=12/skipped=46`，最终 65 个 `run.json`、10 个会话、6 个 `job.json`，`_global` 已删除
  - 顺带修正公共任务数据：`jobs.org_id = 0`（每日工作总结）改为所属机构，否则产物无处归属
  - 校验：`TestAgentLayout`（路径与 12 位命名）、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`、`TestJobRunArtifactWriteAndHydrate` / `TestJobRunArtifactGlobalRoot`（机构域读取）；`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 全绿

- todo 编辑器分栏预览开启 mermaid 渲染，与文件预览行为一致；mermaid 渲染加 300ms 防抖，避免边输入边重排图形

## [1.1.3] - 2026-10-23

### Fixed

- **`query_activity` 没进工具表，保存观察型任务报 `unknown tool "query_activity"`**：实现时只在 `aiactivity.go` 定义了 `activityTool()`，`aiTools` 里那次插入因锚点后多了空行而**静默失败**（`strings.replace` 未命中却未校验），导致工具从未注册；`aiToolByName` 查不到，`checkToolAllowWrite` 直接判未知工具。补注册 + 加回归测试 `TestQueryActivityRegistered`（断言工具在表里、且观察型 Definition 能过保存校验），避免同类静默失败再次发生
  - 教训：脚本化改代码后必须断言替换命中，不能只看构建通过——`query_activity` 的单测都是直接调 `execQueryActivity`，绕过了注册表，所以全绿也没发现

### Fixed

- **`run.json` 的步骤是转义字符串而不是结构化字段**：`jobRunFileRun.Steps` 原为 `string`，回填时直接塞了库里的 `steps_summary`（本身就是 JSON 文本），于是整段明细被二次转义成一个超长字符串，`output` 反而只剩「## 执行步骤」的骨架
  - 改为 `steps []slimStep`：每步只留 `id`/`uses`/`status`/`durationMs`/`attempt(s)`，`output`/`reasoning`/`log` 不重复进 `run.json`（明细在同目录 `steps.json`）
  - 执行结束时由 `writeRunArtifact` 用 `slimSteps(res.Steps)` 填充；`stepsSummary` 字段彻底移除
  - 存量 65 个 `run.json` 用 `scripts/normalize-run-json.py` 规范化：解析旧字符串 → 明细写 `steps.json` → `run.json` 换成骨架数组 → 旧 `output` 若是骨架则提升为该步真实正文（57 个转换、8 个本就无该字段、0 失败）
  - 校验：`TestRenderJobRunJSONStructure`（steps 是数组、无 `stepsSummary`、明细不重复）、`TestParseJobRunJSONToleratesLegacy`（旧文件仍可读）

### Changed

- **邮箱成为用户唯一键且必填**
  - 迁移 `000023_users_email_key`：现有邮箱统一小写去空格；空邮箱回填 `<name>@workbench.local`（本地 `admin` 已回填，可在设置里改）；建唯一索引 `idx_users_email`
  - `db.CheckEmail`：必填 + 格式校验（单个 `@`、域名含点、无空白），`NormalizeEmail` 统一小写；`ErrEmailRequired/ErrEmailInvalid/ErrEmailTaken`
  - `CreateUser` / `UpdateUserEmailByID` 强制校验并查重（`EmailTaken` 支持排除自己）；清空邮箱现在会被拒绝
  - 登录改为**只认邮箱**（`POST /api/login {email, password}`，大小写不敏感，不再需要 `orgId`）；`/api/set-password` 同样以邮箱定位账号，首次初始化新增 `email` 与可选 `name`（缺省取邮箱前缀）
  - `UpsertUser` 保留给种子/测试，内部派生 `<name>@seed.local`；生产初始化走新增的 `UpsertUserWithEmail`
  - 管理端：创建用户必填邮箱；改邮箱不能清空；冲突分别返回 `email already used`
  - 前端：登录表单改「邮箱」+ `type=email`；`authApi.login(email, password)`
  - 校验：`TestHandler_Login` / `TestHandler_LoginWithoutOrg` / `TestHandler_SetPassword_*` / `TestHandler_AdminCreateUser` / `TestHandler_AdminUpdateUser` 同步；删除已不可能出现的「无邮箱跳过邮件」用例

### Added

- **任务邮件抄送：直接在 users 表里选人**
  - `jobs.notify_json` 增加 `cc: [userID…]`（与 `email` 同结构），不新增关系表——抄送对象就是同组织的真实用户
  - 保存时校验：去重、排除本人、最多 10 人、必须同组织（`validateJobCC` + `db.CountOrgUsers`）
  - 投递时 `jobCCUsers` 解析：同组织 + 有邮箱才发；没邮箱的进审计 `cc.skipped`，不阻塞主收件人
  - 邮件：`schedule.UserNotifyEvent.CC` → `EmailNotifier.send(..., cc)`，逐个 `RCPT TO` + `Cc:` 头（仅定时任务结果邮件带，任务到期/提醒邮件仍只发本人）
  - 站内信：抄送对象各收一条 `抄送 · <任务名>` 的副本（`source=job_run`，可追溯）
  - 界面：`/jobs` 表单新增「邮件抄送」选择器（同组织用户，无邮箱的置灰），`PUT` 时随 `notify` 一起提交；用户目录接口 `GET /api/users/directory` 只回 id / 名字 / 是否有邮箱
  - 校验：`TestValidateJobCC`（同组织/本人/跨组织/超量）、`TestJobCCResolution`（有邮箱解析、无邮箱跳过）、`TestBuildMailCC`（Cc 头有无）、`TestCCInboxSubject`

- **任务定义的「能力别名」：`files` / `web_search` / `sandbox`**
  - 起因：MCP 工具名随部署变化（`mcp_exa-websearch_web_search_exa`、`mcp_tavily_*`），沙箱开关与否也影响 `run_code` 是否存在；模板里写死具体名字换机器就失效
  - `Server.expandToolAliases`：`files` → `read_file`/`write_file`/`search_files`/`list_dir`；`sandbox` → `run_code`（沙箱未启用则展开为空）；`web_search` → 所有 `mcp_*` 且名字含 `search` 的工具；其余名字原样保留（未知名仍由校验报 `unknown tool`）
  - 展开点：`validateAIJobDefinition`（工具白名单与 allowWrite）、`runLLMStep`（注入给模型的工具表）、`defHasWrite`（写副作用判定，别名含写工具时任务不自动重试）、`checkToolAllowWrite`（allowWrite 里的别名同样展开）
  - 观察型模板改用别名：`tools: [recall, query_activity, remember, files, web_search, sandbox]`、`allowWrite: [files, web_search, sandbox]`、`maxRounds: 8`；prompt 说明「需要外部信息用 web_search 核实、需要计算用 sandbox、结论要留档用 write_file」
  - 校验：`TestExpandToolAliases`（四类展开、不误带非检索 MCP、沙箱开关影响、去重与未知名保留）、`TestDefinitionWithToolAliases`（别名过校验、`files` 能授权 `write_file`、无 allowWrite 时拒绝）、`TestDefHasWriteWithAliases`（`files` 视为写）

### Changed

- **回退「过程数据文件化」：正文回到数据库，`/.agent` 目录不再使用**
  - 对话：重建 `ai_session_messages`（迁移 `000023`），从 `/.agent/sessions/*.json` 导回 **158 条消息**；`/api/ai/sessions` 回到「库里读正文、库里写正文」，文件写入与删除逻辑全部移除
  - 任务执行：`job_runs.output` 恢复写入与读取（4KB 截断），从 64 个 `run.json` 导回正文；不再写 `run.json` / `steps.json` / `job.json`
  - 编排明细：`pipeline_runs.steps` 恢复完整步骤（从 `steps.json` 导回 1 条，其余 37 条本就是全量），删除 `payload_path` 与读取合并逻辑
  - 记忆：回到 `job_state`（`update_state` 工具 + 执行前注入），观察型模板改回 `query_activity` + `update_state`，去掉 `read_file` / `write_file` 与 `context.memory`
  - 站内信落点回到 `/jobs?id=N`，回复不再带记忆文件；RAG 恢复「隐藏目录一律跳过」，去掉 `.agent` 例外与 `/runs/` 载荷判断
  - 删除的模块：`agentdir.go`、`aisession_files.go`、`aisession_store.go`、`aijob_artifacts.go`、`jobrun_file.go`、`pipeline_payload.go`、`session_sync.go` 及对应测试；`-sync-sessions` / `-sync-job-runs` 开关一并移除
  - 库结构：`jobs` / `job_runs` / `pipeline_runs` / `ai_sessions` 删掉 `file_id`、`artifact_path`、`payload_path`；`schema_migrations` 回到 23
  - 磁盘：`preview/cm/.agent`、`preview/cm/yiiewang/.agent` 已删除（共 4.3 MB / 141 个文件），数据先导回库再删
  - 校验：`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 与 `pnpm build` 全绿；抽查会话 12 个、消息 158 条、任务执行正文 64 条、编排 92 条均在库

- **`.agent` 目录完整重构：按对象组织 + 统一 12 位 file_id**
  - 结构：`jobs/<jobFileID>/{job.json, memory.md, runs/<runFileID>/{run.json, steps.json}}`、`pipelines/<fileID>.json`（仅独立编排）、`sessions/<fileID>.json`；一次执行的“结果 + 每步明细”进同一目录，不再分居 `jobs/` 与 `pipelines/` 两棵树
  - id 统一：`jobs` / `job_runs` / `pipeline_runs` 各加 `file_id`（迁移 `000025`，12 位 base32，`file_id <> ''` 的部分唯一索引）；会话 16 位统一成 12 位；主键不变（整数/UUID 仍是内部键，只用于文件名的是 `file_id`）
  - 域：个人任务 `<org>/<user>/.agent`、公共任务 `<org>/.agent`（取消 `_global`）；任务已删的孤儿执行落 `jobs/_orphan/<runFileID>/`
  - 新增 `job.json`（定义快照，执行后刷新，标注“以库为准”）与 `.agent/README.md`（首次写入时生成的一次性自述）
  - 执行结束写 `run.json`；编排过程写 `runs/<runFileID>/steps.json`（任务内）/ `pipelines/<fileID>.json`（独立编排）；读取仍走库里的 `artifact_path` / `payload_path`
  - 数据搬迁一次性完成：`scripts/migrate-agent-layout.py`、`scripts/migrate-run-artifacts.py`；本地 `moved=55/pruned=4` + `moved=12/skipped=46`，最终 65 个 `run.json`、10 个会话、6 个 `job.json`，`_global` 已删除
  - 顺带修正公共任务数据：`jobs.org_id = 0`（每日工作总结）改为所属机构，否则产物无处归属
  - 校验：`TestAgentLayout`（路径与 12 位命名）、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`、`TestJobRunArtifactWriteAndHydrate` / `TestJobRunArtifactGlobalRoot`（机构域读取）；`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 全绿

- **决策记录：观察型任务不预置**（2026-12-08）：明确由用户在 `/jobs` 点「模板 → 观察型」创建，服务端不在启动时幂等建任务。理由：创建即授权；启动预置会在未同意前消耗 token，且删除后会被重建。已写入 `docs/09` §7 判据第 4 条。本轮无代码改动

### Fixed

- **`run.json` 的步骤是转义字符串而不是结构化字段**：`jobRunFileRun.Steps` 原为 `string`，回填时直接塞了库里的 `steps_summary`（本身就是 JSON 文本），于是整段明细被二次转义成一个超长字符串，`output` 反而只剩「## 执行步骤」的骨架
  - 改为 `steps []slimStep`：每步只留 `id`/`uses`/`status`/`durationMs`/`attempt(s)`，`output`/`reasoning`/`log` 不重复进 `run.json`（明细在同目录 `steps.json`）
  - 执行结束时由 `writeRunArtifact` 用 `slimSteps(res.Steps)` 填充；`stepsSummary` 字段彻底移除
  - 存量 65 个 `run.json` 用 `scripts/normalize-run-json.py` 规范化：解析旧字符串 → 明细写 `steps.json` → `run.json` 换成骨架数组 → 旧 `output` 若是骨架则提升为该步真实正文（57 个转换、8 个本就无该字段、0 失败）
  - 校验：`TestRenderJobRunJSONStructure`（steps 是数组、无 `stepsSummary`、明细不重复）、`TestParseJobRunJSONToleratesLegacy`（旧文件仍可读）

### Changed

- **邮箱成为用户唯一键且必填**
  - 迁移 `000023_users_email_key`：现有邮箱统一小写去空格；空邮箱回填 `<name>@workbench.local`（本地 `admin` 已回填，可在设置里改）；建唯一索引 `idx_users_email`
  - `db.CheckEmail`：必填 + 格式校验（单个 `@`、域名含点、无空白），`NormalizeEmail` 统一小写；`ErrEmailRequired/ErrEmailInvalid/ErrEmailTaken`
  - `CreateUser` / `UpdateUserEmailByID` 强制校验并查重（`EmailTaken` 支持排除自己）；清空邮箱现在会被拒绝
  - 登录改为**只认邮箱**（`POST /api/login {email, password}`，大小写不敏感，不再需要 `orgId`）；`/api/set-password` 同样以邮箱定位账号，首次初始化新增 `email` 与可选 `name`（缺省取邮箱前缀）
  - `UpsertUser` 保留给种子/测试，内部派生 `<name>@seed.local`；生产初始化走新增的 `UpsertUserWithEmail`
  - 管理端：创建用户必填邮箱；改邮箱不能清空；冲突分别返回 `email already used`
  - 前端：登录表单改「邮箱」+ `type=email`；`authApi.login(email, password)`
  - 校验：`TestHandler_Login` / `TestHandler_LoginWithoutOrg` / `TestHandler_SetPassword_*` / `TestHandler_AdminCreateUser` / `TestHandler_AdminUpdateUser` 同步；删除已不可能出现的「无邮箱跳过邮件」用例

### Added

- **任务邮件抄送：直接在 users 表里选人**
  - `jobs.notify_json` 增加 `cc: [userID…]`（与 `email` 同结构），不新增关系表——抄送对象就是同组织的真实用户
  - 保存时校验：去重、排除本人、最多 10 人、必须同组织（`validateJobCC` + `db.CountOrgUsers`）
  - 投递时 `jobCCUsers` 解析：同组织 + 有邮箱才发；没邮箱的进审计 `cc.skipped`，不阻塞主收件人
  - 邮件：`schedule.UserNotifyEvent.CC` → `EmailNotifier.send(..., cc)`，逐个 `RCPT TO` + `Cc:` 头（仅定时任务结果邮件带，任务到期/提醒邮件仍只发本人）
  - 站内信：抄送对象各收一条 `抄送 · <任务名>` 的副本（`source=job_run`，可追溯）
  - 界面：`/jobs` 表单新增「邮件抄送」选择器（同组织用户，无邮箱的置灰），`PUT` 时随 `notify` 一起提交；用户目录接口 `GET /api/users/directory` 只回 id / 名字 / 是否有邮箱
  - 校验：`TestValidateJobCC`（同组织/本人/跨组织/超量）、`TestJobCCResolution`（有邮箱解析、无邮箱跳过）、`TestBuildMailCC`（Cc 头有无）、`TestCCInboxSubject`

- **任务定义的「能力别名」：`files` / `web_search` / `sandbox`**
  - 起因：MCP 工具名随部署变化（`mcp_exa-websearch_web_search_exa`、`mcp_tavily_*`），沙箱开关与否也影响 `run_code` 是否存在；模板里写死具体名字换机器就失效
  - `Server.expandToolAliases`：`files` → `read_file`/`write_file`/`search_files`/`list_dir`；`sandbox` → `run_code`（沙箱未启用则展开为空）；`web_search` → 所有 `mcp_*` 且名字含 `search` 的工具；其余名字原样保留（未知名仍由校验报 `unknown tool`）
  - 展开点：`validateAIJobDefinition`（工具白名单与 allowWrite）、`runLLMStep`（注入给模型的工具表）、`defHasWrite`（写副作用判定，别名含写工具时任务不自动重试）、`checkToolAllowWrite`（allowWrite 里的别名同样展开）
  - 观察型模板改用别名：`tools: [recall, query_activity, remember, files, web_search, sandbox]`、`allowWrite: [files, web_search, sandbox]`、`maxRounds: 8`；prompt 说明「需要外部信息用 web_search 核实、需要计算用 sandbox、结论要留档用 write_file」
  - 校验：`TestExpandToolAliases`（四类展开、不误带非检索 MCP、沙箱开关影响、去重与未知名保留）、`TestDefinitionWithToolAliases`（别名过校验、`files` 能授权 `write_file`、无 allowWrite 时拒绝）、`TestDefHasWriteWithAliases`（`files` 视为写）

### Changed

- **回退「过程数据文件化」：正文回到数据库，`/.agent` 目录不再使用**
  - 对话：重建 `ai_session_messages`（迁移 `000023`），从 `/.agent/sessions/*.json` 导回 **158 条消息**；`/api/ai/sessions` 回到「库里读正文、库里写正文」，文件写入与删除逻辑全部移除
  - 任务执行：`job_runs.output` 恢复写入与读取（4KB 截断），从 64 个 `run.json` 导回正文；不再写 `run.json` / `steps.json` / `job.json`
  - 编排明细：`pipeline_runs.steps` 恢复完整步骤（从 `steps.json` 导回 1 条，其余 37 条本就是全量），删除 `payload_path` 与读取合并逻辑
  - 记忆：回到 `job_state`（`update_state` 工具 + 执行前注入），观察型模板改回 `query_activity` + `update_state`，去掉 `read_file` / `write_file` 与 `context.memory`
  - 站内信落点回到 `/jobs?id=N`，回复不再带记忆文件；RAG 恢复「隐藏目录一律跳过」，去掉 `.agent` 例外与 `/runs/` 载荷判断
  - 删除的模块：`agentdir.go`、`aisession_files.go`、`aisession_store.go`、`aijob_artifacts.go`、`jobrun_file.go`、`pipeline_payload.go`、`session_sync.go` 及对应测试；`-sync-sessions` / `-sync-job-runs` 开关一并移除
  - 库结构：`jobs` / `job_runs` / `pipeline_runs` / `ai_sessions` 删掉 `file_id`、`artifact_path`、`payload_path`；`schema_migrations` 回到 23
  - 磁盘：`preview/cm/.agent`、`preview/cm/yiiewang/.agent` 已删除（共 4.3 MB / 141 个文件），数据先导回库再删
  - 校验：`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 与 `pnpm build` 全绿；抽查会话 12 个、消息 158 条、任务执行正文 64 条、编排 92 条均在库

- **`.agent` 目录完整重构：按对象组织 + 统一 12 位 file_id**
  - 结构：`jobs/<jobFileID>/{job.json, memory.md, runs/<runFileID>/{run.json, steps.json}}`、`pipelines/<fileID>.json`（仅独立编排）、`sessions/<fileID>.json`；一次执行的“结果 + 每步明细”进同一目录，不再分居 `jobs/` 与 `pipelines/` 两棵树
  - id 统一：`jobs` / `job_runs` / `pipeline_runs` 各加 `file_id`（迁移 `000025`，12 位 base32，`file_id <> ''` 的部分唯一索引）；会话 16 位统一成 12 位；主键不变（整数/UUID 仍是内部键，只用于文件名的是 `file_id`）
  - 域：个人任务 `<org>/<user>/.agent`、公共任务 `<org>/.agent`（取消 `_global`）；任务已删的孤儿执行落 `jobs/_orphan/<runFileID>/`
  - 新增 `job.json`（定义快照，执行后刷新，标注“以库为准”）与 `.agent/README.md`（首次写入时生成的一次性自述）
  - 执行结束写 `run.json`；编排过程写 `runs/<runFileID>/steps.json`（任务内）/ `pipelines/<fileID>.json`（独立编排）；读取仍走库里的 `artifact_path` / `payload_path`
  - 数据搬迁一次性完成：`scripts/migrate-agent-layout.py`、`scripts/migrate-run-artifacts.py`；本地 `moved=55/pruned=4` + `moved=12/skipped=46`，最终 65 个 `run.json`、10 个会话、6 个 `job.json`，`_global` 已删除
  - 顺带修正公共任务数据：`jobs.org_id = 0`（每日工作总结）改为所属机构，否则产物无处归属
  - 校验：`TestAgentLayout`（路径与 12 位命名）、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`、`TestJobRunArtifactWriteAndHydrate` / `TestJobRunArtifactGlobalRoot`（机构域读取）；`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 全绿

- **会话正文不再入库：文件成为唯一事实来源（不做兼容）**
  - 迁移 `000022_drop_session_messages` 删除 `ai_session_messages`；`ai_sessions` 只留 `title`/`file_id`/时间/`summary`/`summary_upto`
  - 消息读写迁到 `server/aisession_store.go`：`PUT /messages` 在文件上做增量（按 `clientMsgId` 覆盖/追加、`truncateAfter` 截断、锚点不存在回 404），写完再刷 `updated_at`；`GET` 详情从文件读正文
  - 列表与压缩摘要仍走库（小字段）；活动查询 `chats` 改为「按 `updated_at` 收窄会话 → 读文件里的 user 消息」
  - `DeleteAISession` 只删元数据，文件由 `removeSessionFile` 删；`CreateAISession` 返回 `(id, fileId)`
  - 修一个越权写风险：`userRootByOwner` 在属主被删除（`GetUserNames` 返回空名）时不再退化成 `preview/<org>/`，回填时按「跳过」计数
  - 存量已于本地库执行：`sessions: total=11 written=9 skipped=2 failed=0`（2 个属主已删除）；顺带清掉误写到 `preview/cm/.agent` 的 2 个文件与 1 个孤儿文件
  - 校验：`TestAISessionCRUD`/`TestAISessionSummaryAndTouch`（元数据与 touch 语义）、`TestApplyMessageUpsert`（追加/覆盖/截断/锚点未命中/不改入参）、`TestHandler_AISessionMessages`（接口层往返与 404）、`TestSessionFileLifecycle`、`TestBackfillSessionFiles`

- **存量会话回填 + 维护开关 `-sync-sessions`**
  - `./workbench -sync-sessions`：只做回填，不启动 HTTP/调度，打印 `total/written/skipped/failed`；实现为 `server.BackfillSessionFiles`（复用 `syncSessionFile`，幂等，重复执行只覆盖不新增）
  - 新增 `db.ListAISessionRefs`（跨用户取会话定位信息）与 `syncSessionFile`（返回相对路径，接口与回填共用）
  - 已在本地库执行：11 个会话 → `/.agent/sessions/<fileId>.json`（43KB–435KB），`fileId` 由迁移 `000021` 回填
  - 校验：`TestBackfillSessionFiles`（全量写入、文件数与后缀、二次执行幂等）

- **会话文件改用短 ID 命名（不再用标题）**
  - 迁移 `000021_session_file_id`：`ai_sessions.file_id`（存量用 `randomblob(8)` 回填并建唯一索引）；新会话由 `newSessionFileID()` 生成 12 位小写 base32（字符集去掉 `l/o/0/1`，60 bit 熵）
  - 文件路径 `/.agent/sessions/<fileId>.json`；标题继续留在 JSON 的 `name` 里，随时可改而不影响文件名；`fileId` 同时下发到接口与文件内容
  - 早期按标题命名的 `<id>-<slug>.md` / `.json` 在下次写入时清理
  - 校验：`TestNewSessionFileID`（定长、字符集、千次不重复）、`TestSessionDataPath`（用 fileId、缺失退化为数字 id）、`TestSessionFileLifecycle` 同步更新

- **过程数据根目录改名并隐藏：`/.agent/`（原 `/workbench/`）**
  - 名字与仓库/产品重名容易混淆，改为点号开头；命中 `server.hidden: [".*"]` 默认不出现在文件树
  - `/api/tree` 新增 `showHidden=1`；侧栏头部加「眼睛」按钮切换，偏好存 `localStorage['wb-show-hidden']`，切换后整树重载（`treeStore.reset()` 后重读根）
  - 开关状态可见化：按钮加激活态（`.icon-btn.active`，紫色描边）、`aria-pressed`、title 标注当前状态；切换后 toast 反馈，且当 `/.agent` 尚未生成时提示「还没有内容，跑一次任务或发一条消息后出现」——避免"点了没反应"的误判
  - 目录结构：`jobs/<id>-<slug>/{memory.md,runs/<runId>/output.md}`、`pipelines/<runId>/steps.json`、`sessions/<id>-<slug>.md`、`skills/`（预留）
  - **对话写入文件（不再是"预留导出"）**：会话消息保存成功后覆盖写 `/.agent/sessions/<id>-<slug>.json`，压缩后同步更新，删除会话时一并删文件；库仍是唯一事实来源，文件是镜像
  - **格式为 JSON 而非 Markdown**：`{schema:"workbench.conversation", schemaVersion:1, exportedAt, data:{conversation:{id,name,createdAt,lastMessageAt,summary,summaryUpto,messageCount,messages[]}}}`；`messages[]` 保留 `role` / `content` / `clientMsgId` / `createdAt` / `extras`（工具调用、引用文件等），比 Markdown 保真且可被程序再消费（导出、迁移、切片）。消息读取补 `createdAt`；旧版 `.md` 镜像在下次写入时自动清理
  - 索引与感知口径：`memory.md` 与 `sessions/*.json` 进 RAG；`pipelines/**` 与 `**/runs/**` 跳过；`query_activity(files)` 额外跳过会话镜像（每条消息都在变，不算「动静」）
  - 修一个隐藏目录带来的回归：RAG 遍历原本跳过所有点号目录，会让 `/.agent` 里的记忆与对话永不进索引；抽出 `shouldSkipEntry` 对 `.agent` 开例外（其它点号目录仍跳过），并补 `TestShouldSkipEntry` / `TestProcessPayloadPath`
  - 校验：`TestRenderSessionMarkdown`（标题/摘要/角色映射/空消息跳过）、`TestSessionDataPath`、`TestSessionMarkdownLifecycle`（落盘内容与删除）；`TestWorkbenchLayout` 等路径断言同步到 `/.agent`

- **用户工作区目录规范：过程数据统一收敛到 `/workbench/`**
  - 布局：`/workbench/jobs/<id>-<slug>/memory.md`、`.../runs/<runId>/output.md`、`/workbench/pipelines/<runId>/steps.json`，`sessions/` 与 `skills/` 预留
  - 记忆路径改由系统生成（`context_json.memory` 可覆盖），执行前注入 prompt；模板不再写死 `/memory/...`（该目录是用户自己的笔记，已有真实内容，不混入系统数据）
  - RAG 跳过载荷子树（`pipelines/**`、`**/runs/**`），`memory.md` 照常索引；`query_activity(files)` 同样跳过，避免执行明细淹没真实改动
  - 新增 `workbench_dir.go`（路径构造 + `isProcessDataPath` / `isProcessPayloadPath`）；旧路径函数删除
  - 校验：`TestWorkbenchLayout`、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`，并更新受影响的产物路径测试

- **编排运行明细外置（P1 收尾）**：`pipeline_runs.steps` 只留摘要，`output` / `reasoning` / `log` 写文件
  - 迁移 `000020_pipeline_payload_path` 加 `payload_path`；落库闭包改为「摘要 JSON + `/runs/_pipeline/<runId>/steps.json`（8MB 上限）」
  - 读侧 `hydratePipelineRun`：详情与 SSE 首帧按 `payload_path` 合并明细回来；文件缺失/损坏时退回摘要，不报错——前端结构不变，无需改动
  - 收益：列表与轮询不再搬运大字段；单步日志可在文件浏览器里直接看、RAG 可索引
  - 校验：`TestSlimSteps`（摘要不含 output/reasoning/log、保留 id/status/耗时）、`TestPipelinePayloadRoundtrip`（落盘→合并→删文件后退回摘要）

- **写入能力抽出共用层 `fsWriteUnder`，AI 工具与任务执行共用同一套路径规则**
  - `pathfs.go` 把 `resolveUserPathSafe` / `ensureUserDir` 拆出以 root 为参数的 `resolvePathUnder` / `ensureDirUnder`（iris 版变成薄壳），新增 `fsx.go` 的 `fsWriteUnder(root, path, content, maxBytes)`：路径归一 → 逐级建目录（每层校验真实路径在根内）→ 写文件，返回 `{Path, Bytes, Overwritten}`
  - `write_file` 改为调用它，行为不变（256KB 上限、错误文案、`overwritten` 标记、RAG 索引钩子都保持；`gofmt`+全量测试通过即验证）
  - 任务执行产物落盘：`/runs/<jobID>-<slug>/<runId>/output.md`，上限 512KB；空跑（`SKIP`）与空输出不写；写失败只记日志，不影响任务成败；落盘路径进 `job.run.finish` 审计的 `artifact` 字段
  - `artifactSlug` 只保留字母数字/中文/`-_`，截断 24 字符，空名退化为 `job-<id>`
  - 校验：`TestFsWriteUnder`（多级建目录、归一、覆盖标记、上限、非法名、穿越拒绝）、`TestRunArtifactPath`、`TestWriteRunArtifact`（落盘内容、空跑/空输出不写）

- **「回复」把记忆文件挂进对话（第 3 步，闭环）**
  - `POST /api/inbox/{id}/reply` 新增返回 `memoryPath`：从消息 `link`（`/file#/<编码路径>`）反解，只认这一种形态，其它返回空
  - 前端回复时把该路径塞进 `workbench:ai-prefill` 的 `files`；`AiChat` 收到后并入 `pendingCtxFiles`（去重），用户直接提问即可让模型读到任务写的那份记忆
  - 对话侧写回沿用现有 `write_file`（需审批）；任务下一轮 `read_file` 读到的就是改过的内容——**改记忆 = 给 agent 下指令**
  - 校验：`TestMemoryPathFromLink`（编码/未编码/空/坏转义/非文件落点）、既有 `TestInboxReply` 与 `TestJobInboxLink` 保持通过

- **站内信落点指向记忆文件（第 2 步）**
  - 任务 `context_json.memory` 存记忆文件路径；有值时站内信 `link` 直接打开该文件（`/file#/<url 编码路径>`），正文末尾补一行「记忆：/memory/xxx.md（本轮结论已写入，点标题可直接打开）」
  - 无记忆文件的任务仍回 `/jobs?id=N`；空跑（`SKIP`）不投递也不改落点
  - hash 构造与前端 `getHashPath()` 对齐：`#/` 自带一个前导斜杠，所以编码前先去掉路径首 `/`，`decodeURIComponent` 后正好是绝对路径（否则会变成 `//memory/...`）
  - 观察型模板预填 `memoryPath=/memory/daily-observe.md`，随表单回落 `context.memory`
  - 校验：`TestJobMemoryPath`（解析容错）、`TestJobInboxLink`（无记忆回任务详情、有记忆可逆编解码、前导斜杠不重复）

- **任务记忆改为文件承载（`/memory/*.md`），DB 只留控制字段**
  - 观察型模板改造：cron `0 */2 * * *`、`tools: [read_file, query_activity, write_file]`、`allowWrite: [write_file]`、记忆文件 `/memory/daily-observe.md`；prompt 规定「先读记忆 → 查动静 → 无新结论输出 SKIP 且不写文件 → 有结论则追加记忆并输出 ≤4 行」
  - 理由：文件已有沙箱/浏览器/RAG/对话引用，「人改文件 = 给 agent 下指令」；`job_state` 只保留 `status`/`iteration`/`meta`（游标、配额），因为调度正确性不能交给模型写文件
  - 引导卡与模板说明同步（每 2 小时、记忆文件路径、除记忆外不写）
  - 校验：`TestObserveTemplateDefinition`（三工具在表内、Definition 可过保存校验、未知工具在保存期被拒）；`go test -tags sqlite_fts5 ./...` 与 `pnpm build` 通过

- **`/jobs` 观察任务引导（能力铺路，不替用户决定）**
  - 列表顶部出现一条引导卡，条件：当前没有任何任务的 Definition 把 `query_activity` 当工具、且未被手动忽略、且没在搜索
  - 卡片说明「让我每天读一遍最近的动静，只在有结论时发站内信；预算 3 条/天、夜间不打扰」，两个动作：`暂时不用`（写 `localStorage['wb-observer-hint']=1`，之后不再出现）/ `创建观察任务`
  - 「创建观察任务」跳 `?id=new&tpl=observe`，新建表单直接套用「观察型」模板（不新增页面、不预置任务）；保存后 URL 的 `tpl` 参数被清掉
  - 模板 prompt 改为管家口吻（同事发消息式：一句结论、不寒暄、不列长清单），仍保留 `SKIP` 契约
  - 校验：`pnpm build` 通过；检测条件走 `definition.steps[].with.tools` 结构判定，不依赖任务名

- **任务完成时间 + 日历按完成日收窄**（已完成的任务不再铺到原定截止日）
  - 新增列 `tasks.completed_at`（迁移 `000019_task_completed_at`）：`status` 迁到 `done` 时写一次，已完成任务再保存其它字段**不刷新**，迁出 `done` 清空；存量的已完成任务按 `updated_at` 近似回填
  - `TaskItem.CompletedAt` 随列表/详情下发（`completedAt`）；`AddTask` 直接建成 done 也会带时间
  - 前端 `taskSpanEnd(t)`：已完成且有完成时间 → 结束日取 `min(due, 完成日)`；无 `due` → 收到完成日；完成日晚于截止 → 仍按 `due`；缺完成时间/未完成 → 原逻辑不变
  - 日历的 5 处跨度计算（周甘特取数、轨道打包排序、甘特条宽度、覆盖日期、时间轴裁剪）统一改走该函数
  - 校验：`TestTaskCompletedAt`（写入 / 重复保存不刷新 / 迁出清空 / 直接建成 done）；`taskSpanEnd` 用 5 组样例验证（含「完成早于截止」「无 due」「完成晚于截止」「缺完成时间」）
  - 说明：`updated_at` 在改标题、调优先级、拖排序时都会变，所以不能顶替完成时间

- **原型合并页 `frontend/prototype/index.html`**：把 10 份独立原型（桌面深/浅、移动三套、Todo 月视图/看板/日历、编辑弹窗两份）合成一页，顶部导航跳转
  - 各原型样式按作用域重命名（`.p1` … `.p10`），`:root` 令牌、`body` 复位、`*` 重置都收敛在各自作用域内，互不覆盖
  - 合并前做了三处等价改写：`position: fixed` → `absolute`（浮层/弹窗不再盖住整页）、`min-height:100vh` → `0`、`id` 加 `pN-` 前缀并同步 `url(#…)` / `href="#…"` / `for="…"`（跨节不会再撞 `uid`、`ringGrad` 这类同名 id）
  - 原文件全部保留，可单独打开对照；合并页只做展示，不替代源文件
  - 校验：headless Chrome 逐节渲染（深色桌面、浅色桌面、移动端、编辑弹窗），确认样式不串味、弹层不溢出；`grep` 确认合并页无重复 id

- **移动端适配**（≤768px 断点）：侧栏变抽屉（transform 滑入滑出，`collapsed` 类驱动显隐），遮罩点击关闭、抽屉头关闭按钮、打开文件自动收起；隐藏 resizer，移动端默认收起不影响桌面宽度偏好；PromptModal 加 max-width 防小屏溢出
- **Markdown 预览宽屏展示**：`.markdown-body` 去掉 860px 固定宽度与居中留白，内容铺满预览区（窄屏保留 16px 内边距）
- **Markdown 表格增强**（文件预览与 todo 编辑器预览一致）：宽表格在容器内左右滚动、左右边缘渐变阴影提示可滚动、表头 sticky 常驻、首列 sticky 常驻；观感改为细横线 + 表头底色 + 斑马纹 + 行 hover + 圆角卡片
- **统一 Markdown 预览组件**（`components/markdown/MarkdownPreview.vue`）：文件预览与 todo 编辑器预览共用同一渲染链路（`marked` → `DOMPurify` → `v-html`），均支持 mermaid（CDN 按需懒加载）与表格滚动容器；`compact` prop 保留 todo 侧小尺寸
- **HTML 预览页内锚点可跳转**：改用 `srcdoc` 渲染并注入锚点拦截脚本，TOC 类 `#hash` 链接正常滚动定位
- **Markdown 标题折叠与目录**：标题可折叠（VSCode 式：折父标题时子标题与内容一并隐藏，不持久化）；文件预览右下角新增悬浮目录按钮，点击展开标题列表、层级缩进、滚动高亮当前标题、点击平滑定位；目标处于折叠区时自动展开。标题 `id` 在 DOM 上补齐（marked 默认不生成），同名标题自动加 `-1`/`-2`
- **正文内页内锚点统一处理**：`[链接](#标题)` 改为 `preventDefault` + `scrollIntoView`，不再往浏览器历史里塞 hash；目标被折叠时同样自动展开

### Fixed

- **`run.json` 的步骤是转义字符串而不是结构化字段**：`jobRunFileRun.Steps` 原为 `string`，回填时直接塞了库里的 `steps_summary`（本身就是 JSON 文本），于是整段明细被二次转义成一个超长字符串，`output` 反而只剩「## 执行步骤」的骨架
  - 改为 `steps []slimStep`：每步只留 `id`/`uses`/`status`/`durationMs`/`attempt(s)`，`output`/`reasoning`/`log` 不重复进 `run.json`（明细在同目录 `steps.json`）
  - 执行结束时由 `writeRunArtifact` 用 `slimSteps(res.Steps)` 填充；`stepsSummary` 字段彻底移除
  - 存量 65 个 `run.json` 用 `scripts/normalize-run-json.py` 规范化：解析旧字符串 → 明细写 `steps.json` → `run.json` 换成骨架数组 → 旧 `output` 若是骨架则提升为该步真实正文（57 个转换、8 个本就无该字段、0 失败）
  - 校验：`TestRenderJobRunJSONStructure`（steps 是数组、无 `stepsSummary`、明细不重复）、`TestParseJobRunJSONToleratesLegacy`（旧文件仍可读）

### Changed

- **邮箱成为用户唯一键且必填**
  - 迁移 `000023_users_email_key`：现有邮箱统一小写去空格；空邮箱回填 `<name>@workbench.local`（本地 `admin` 已回填，可在设置里改）；建唯一索引 `idx_users_email`
  - `db.CheckEmail`：必填 + 格式校验（单个 `@`、域名含点、无空白），`NormalizeEmail` 统一小写；`ErrEmailRequired/ErrEmailInvalid/ErrEmailTaken`
  - `CreateUser` / `UpdateUserEmailByID` 强制校验并查重（`EmailTaken` 支持排除自己）；清空邮箱现在会被拒绝
  - 登录改为**只认邮箱**（`POST /api/login {email, password}`，大小写不敏感，不再需要 `orgId`）；`/api/set-password` 同样以邮箱定位账号，首次初始化新增 `email` 与可选 `name`（缺省取邮箱前缀）
  - `UpsertUser` 保留给种子/测试，内部派生 `<name>@seed.local`；生产初始化走新增的 `UpsertUserWithEmail`
  - 管理端：创建用户必填邮箱；改邮箱不能清空；冲突分别返回 `email already used`
  - 前端：登录表单改「邮箱」+ `type=email`；`authApi.login(email, password)`
  - 校验：`TestHandler_Login` / `TestHandler_LoginWithoutOrg` / `TestHandler_SetPassword_*` / `TestHandler_AdminCreateUser` / `TestHandler_AdminUpdateUser` 同步；删除已不可能出现的「无邮箱跳过邮件」用例

### Added

- **任务邮件抄送：直接在 users 表里选人**
  - `jobs.notify_json` 增加 `cc: [userID…]`（与 `email` 同结构），不新增关系表——抄送对象就是同组织的真实用户
  - 保存时校验：去重、排除本人、最多 10 人、必须同组织（`validateJobCC` + `db.CountOrgUsers`）
  - 投递时 `jobCCUsers` 解析：同组织 + 有邮箱才发；没邮箱的进审计 `cc.skipped`，不阻塞主收件人
  - 邮件：`schedule.UserNotifyEvent.CC` → `EmailNotifier.send(..., cc)`，逐个 `RCPT TO` + `Cc:` 头（仅定时任务结果邮件带，任务到期/提醒邮件仍只发本人）
  - 站内信：抄送对象各收一条 `抄送 · <任务名>` 的副本（`source=job_run`，可追溯）
  - 界面：`/jobs` 表单新增「邮件抄送」选择器（同组织用户，无邮箱的置灰），`PUT` 时随 `notify` 一起提交；用户目录接口 `GET /api/users/directory` 只回 id / 名字 / 是否有邮箱
  - 校验：`TestValidateJobCC`（同组织/本人/跨组织/超量）、`TestJobCCResolution`（有邮箱解析、无邮箱跳过）、`TestBuildMailCC`（Cc 头有无）、`TestCCInboxSubject`

- **任务定义的「能力别名」：`files` / `web_search` / `sandbox`**
  - 起因：MCP 工具名随部署变化（`mcp_exa-websearch_web_search_exa`、`mcp_tavily_*`），沙箱开关与否也影响 `run_code` 是否存在；模板里写死具体名字换机器就失效
  - `Server.expandToolAliases`：`files` → `read_file`/`write_file`/`search_files`/`list_dir`；`sandbox` → `run_code`（沙箱未启用则展开为空）；`web_search` → 所有 `mcp_*` 且名字含 `search` 的工具；其余名字原样保留（未知名仍由校验报 `unknown tool`）
  - 展开点：`validateAIJobDefinition`（工具白名单与 allowWrite）、`runLLMStep`（注入给模型的工具表）、`defHasWrite`（写副作用判定，别名含写工具时任务不自动重试）、`checkToolAllowWrite`（allowWrite 里的别名同样展开）
  - 观察型模板改用别名：`tools: [recall, query_activity, remember, files, web_search, sandbox]`、`allowWrite: [files, web_search, sandbox]`、`maxRounds: 8`；prompt 说明「需要外部信息用 web_search 核实、需要计算用 sandbox、结论要留档用 write_file」
  - 校验：`TestExpandToolAliases`（四类展开、不误带非检索 MCP、沙箱开关影响、去重与未知名保留）、`TestDefinitionWithToolAliases`（别名过校验、`files` 能授权 `write_file`、无 allowWrite 时拒绝）、`TestDefHasWriteWithAliases`（`files` 视为写）

### Changed

- **回退「过程数据文件化」：正文回到数据库，`/.agent` 目录不再使用**
  - 对话：重建 `ai_session_messages`（迁移 `000023`），从 `/.agent/sessions/*.json` 导回 **158 条消息**；`/api/ai/sessions` 回到「库里读正文、库里写正文」，文件写入与删除逻辑全部移除
  - 任务执行：`job_runs.output` 恢复写入与读取（4KB 截断），从 64 个 `run.json` 导回正文；不再写 `run.json` / `steps.json` / `job.json`
  - 编排明细：`pipeline_runs.steps` 恢复完整步骤（从 `steps.json` 导回 1 条，其余 37 条本就是全量），删除 `payload_path` 与读取合并逻辑
  - 记忆：回到 `job_state`（`update_state` 工具 + 执行前注入），观察型模板改回 `query_activity` + `update_state`，去掉 `read_file` / `write_file` 与 `context.memory`
  - 站内信落点回到 `/jobs?id=N`，回复不再带记忆文件；RAG 恢复「隐藏目录一律跳过」，去掉 `.agent` 例外与 `/runs/` 载荷判断
  - 删除的模块：`agentdir.go`、`aisession_files.go`、`aisession_store.go`、`aijob_artifacts.go`、`jobrun_file.go`、`pipeline_payload.go`、`session_sync.go` 及对应测试；`-sync-sessions` / `-sync-job-runs` 开关一并移除
  - 库结构：`jobs` / `job_runs` / `pipeline_runs` / `ai_sessions` 删掉 `file_id`、`artifact_path`、`payload_path`；`schema_migrations` 回到 23
  - 磁盘：`preview/cm/.agent`、`preview/cm/yiiewang/.agent` 已删除（共 4.3 MB / 141 个文件），数据先导回库再删
  - 校验：`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 与 `pnpm build` 全绿；抽查会话 12 个、消息 158 条、任务执行正文 64 条、编排 92 条均在库

- **`.agent` 目录完整重构：按对象组织 + 统一 12 位 file_id**
  - 结构：`jobs/<jobFileID>/{job.json, memory.md, runs/<runFileID>/{run.json, steps.json}}`、`pipelines/<fileID>.json`（仅独立编排）、`sessions/<fileID>.json`；一次执行的“结果 + 每步明细”进同一目录，不再分居 `jobs/` 与 `pipelines/` 两棵树
  - id 统一：`jobs` / `job_runs` / `pipeline_runs` 各加 `file_id`（迁移 `000025`，12 位 base32，`file_id <> ''` 的部分唯一索引）；会话 16 位统一成 12 位；主键不变（整数/UUID 仍是内部键，只用于文件名的是 `file_id`）
  - 域：个人任务 `<org>/<user>/.agent`、公共任务 `<org>/.agent`（取消 `_global`）；任务已删的孤儿执行落 `jobs/_orphan/<runFileID>/`
  - 新增 `job.json`（定义快照，执行后刷新，标注“以库为准”）与 `.agent/README.md`（首次写入时生成的一次性自述）
  - 执行结束写 `run.json`；编排过程写 `runs/<runFileID>/steps.json`（任务内）/ `pipelines/<fileID>.json`（独立编排）；读取仍走库里的 `artifact_path` / `payload_path`
  - 数据搬迁一次性完成：`scripts/migrate-agent-layout.py`、`scripts/migrate-run-artifacts.py`；本地 `moved=55/pruned=4` + `moved=12/skipped=46`，最终 65 个 `run.json`、10 个会话、6 个 `job.json`，`_global` 已删除
  - 顺带修正公共任务数据：`jobs.org_id = 0`（每日工作总结）改为所属机构，否则产物无处归属
  - 校验：`TestAgentLayout`（路径与 12 位命名）、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`、`TestJobRunArtifactWriteAndHydrate` / `TestJobRunArtifactGlobalRoot`（机构域读取）；`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 全绿

- **Tab 栏右上角按钮改为 flex 右对齐**：Share/Download 不再用绝对定位硬编码 `right`，tab 区也不再靠 `padding-right: 150px` 预留位置；分享模式下 Share 隐藏时 Download 自动贴右，tab 再多也不会压到按钮下方
- Markdown 渲染依赖统一走 npm（`marked` 既有，新增 `dompurify`），文件预览不再依赖 CDN 加载 marked/DOMPurify
- **Markdown 渲染配置收敛到 `lib/markdownRenderer.ts`**：`==高亮==` 语法与 highlight.js 代码高亮原先是 `useTodoApp` setup 里的全局副作用（隐式影响文件预览），现改为幂等的 `configureMarked()`，由 `MarkdownPreview` 通过动态 import 按需装配——highlight.js 拆成独立 chunk，首屏不加载
- todo 编辑器预览关闭 mermaid（分栏空间小，且避免每次输入都触发 CDN 检查）
- 前端 `tsconfig.json` 开启 `noUnusedLocals`，未使用的 import/变量会被类型检查拦下

### Removed

- **清理废弃代码**（重构后留下的零引用实现与一次性脚本）
  - `db.MarkAIJobRun`：旧版执行历史包装，零调用（`MarkAIJobRunDetail` 才是入口）
  - `jobs.kind` 列 + `AIJobSpec.Kind`：从未读写的死字段；迁移 `000026_drop_jobs_kind` 用「重建表 + 改名」删除（兼容 SQLite < 3.35），重建时补回 `idx_jobs_owner` 与 `idx_jobs_file_id`
  - 一次性数据迁移脚本 `scripts/migrate-agent-layout.py`、`migrate-run-artifacts.py`、`normalize-run-json.py`：目标布局已不存在，且都已执行完毕（迁移过程记在本文件与 `docs/03` 里）
  - 前端零引用导出：`api/scheduleTriggers.ts`（整文件删除）、`listPipelineRuns`、`listAIRuns`、`fetchUserInfo`、`setPassword`、`restoreAuth`、`STORAGE_KEY_SHARE_PWD`、`base64ToText`、`escapeAttr`、`isPopstateNavigating`、`weekdayDateOf`
  - 校验：`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 全绿；`pnpm build` 全绿（TS 严格模式会直接报未使用 import，删完顺手清了一个）

- 清理多轮迭代残留的死代码：`passwordRequired` 整条 emit 链路（FileViewer 声明但从不 emit、EditorArea 转发、IndexView 空处理）、`useTabs` 中零调用的 `closeTab`/`activateTab`/`closeAndActivatePrev`、`indexStore` 的 `storeTabCount`/`dsGetFile`/`b64`、CSS 中无对应逻辑的 `.tab-share.copied`
- 合并表格样式的重复定义（`.md-table-scroll` 分散的两块、`thead th` 的重复定义）

### Fixed

- **HTML 预览锚点点击无反应**：原 `blob:` URL 在无 `allow-same-origin` 的 sandbox iframe 中被 Chrome 拒绝（`Not allowed to load local resource`）；srcdoc 方案下 `href="#id"` 又会被解析为导航到 `about:srcdoc#id` 触发整页重载。现用 srcdoc + 注入脚本拦截锚点点击改为 `scrollIntoView`
- **右上角 Download 按钮重复渲染**：同一按钮在 `TabBar.vue` 与 `IndexView.vue` 各有一份且位置重叠，现统一收敛到 TabBar
- **移动端抽屉无法收起**：媒体查询的 `width: 280px !important` 覆盖了折叠态的内联 `width: 0`，导致抽屉常驻、遮罩不渲染、toggle 被隐藏。改为 `transform` 驱动显隐，并补充抽屉头关闭按钮
- **分享弹窗无限递归（栈溢出）**：`SharesSidebar` 把 `lib/shareModal` 的包装函数又写回 `window.openShareModal`，而该包装函数内部正是调用 `window.openShareModal` —— 访问过 `/shares` 后再点任意 Share 都会 `Maximum call stack size exceeded`。删除该覆盖，注册统一由 `App.vue` 挂载的 `ShareModal` 完成

### Security

- **todo Markdown 预览此前未做 HTML 净化**（`v-html` 直接渲染 marked 输出，存在 XSS 风险）；统一组件后两处预览均经 `DOMPurify` 清理
- HTML 预览 iframe 的 sandbox 仍不含 `allow-same-origin`：注入的锚点脚本运行在独立源，无法访问父页面 DOM 与 `localStorage`（登录 token）

## [1.1.2] - 2026-10-22

### Fixed

- **`query_activity` 没进工具表，保存观察型任务报 `unknown tool "query_activity"`**：实现时只在 `aiactivity.go` 定义了 `activityTool()`，`aiTools` 里那次插入因锚点后多了空行而**静默失败**（`strings.replace` 未命中却未校验），导致工具从未注册；`aiToolByName` 查不到，`checkToolAllowWrite` 直接判未知工具。补注册 + 加回归测试 `TestQueryActivityRegistered`（断言工具在表里、且观察型 Definition 能过保存校验），避免同类静默失败再次发生
  - 教训：脚本化改代码后必须断言替换命中，不能只看构建通过——`query_activity` 的单测都是直接调 `execQueryActivity`，绕过了注册表，所以全绿也没发现

### Fixed

- **`run.json` 的步骤是转义字符串而不是结构化字段**：`jobRunFileRun.Steps` 原为 `string`，回填时直接塞了库里的 `steps_summary`（本身就是 JSON 文本），于是整段明细被二次转义成一个超长字符串，`output` 反而只剩「## 执行步骤」的骨架
  - 改为 `steps []slimStep`：每步只留 `id`/`uses`/`status`/`durationMs`/`attempt(s)`，`output`/`reasoning`/`log` 不重复进 `run.json`（明细在同目录 `steps.json`）
  - 执行结束时由 `writeRunArtifact` 用 `slimSteps(res.Steps)` 填充；`stepsSummary` 字段彻底移除
  - 存量 65 个 `run.json` 用 `scripts/normalize-run-json.py` 规范化：解析旧字符串 → 明细写 `steps.json` → `run.json` 换成骨架数组 → 旧 `output` 若是骨架则提升为该步真实正文（57 个转换、8 个本就无该字段、0 失败）
  - 校验：`TestRenderJobRunJSONStructure`（steps 是数组、无 `stepsSummary`、明细不重复）、`TestParseJobRunJSONToleratesLegacy`（旧文件仍可读）

### Changed

- **邮箱成为用户唯一键且必填**
  - 迁移 `000023_users_email_key`：现有邮箱统一小写去空格；空邮箱回填 `<name>@workbench.local`（本地 `admin` 已回填，可在设置里改）；建唯一索引 `idx_users_email`
  - `db.CheckEmail`：必填 + 格式校验（单个 `@`、域名含点、无空白），`NormalizeEmail` 统一小写；`ErrEmailRequired/ErrEmailInvalid/ErrEmailTaken`
  - `CreateUser` / `UpdateUserEmailByID` 强制校验并查重（`EmailTaken` 支持排除自己）；清空邮箱现在会被拒绝
  - 登录改为**只认邮箱**（`POST /api/login {email, password}`，大小写不敏感，不再需要 `orgId`）；`/api/set-password` 同样以邮箱定位账号，首次初始化新增 `email` 与可选 `name`（缺省取邮箱前缀）
  - `UpsertUser` 保留给种子/测试，内部派生 `<name>@seed.local`；生产初始化走新增的 `UpsertUserWithEmail`
  - 管理端：创建用户必填邮箱；改邮箱不能清空；冲突分别返回 `email already used`
  - 前端：登录表单改「邮箱」+ `type=email`；`authApi.login(email, password)`
  - 校验：`TestHandler_Login` / `TestHandler_LoginWithoutOrg` / `TestHandler_SetPassword_*` / `TestHandler_AdminCreateUser` / `TestHandler_AdminUpdateUser` 同步；删除已不可能出现的「无邮箱跳过邮件」用例

### Added

- **任务邮件抄送：直接在 users 表里选人**
  - `jobs.notify_json` 增加 `cc: [userID…]`（与 `email` 同结构），不新增关系表——抄送对象就是同组织的真实用户
  - 保存时校验：去重、排除本人、最多 10 人、必须同组织（`validateJobCC` + `db.CountOrgUsers`）
  - 投递时 `jobCCUsers` 解析：同组织 + 有邮箱才发；没邮箱的进审计 `cc.skipped`，不阻塞主收件人
  - 邮件：`schedule.UserNotifyEvent.CC` → `EmailNotifier.send(..., cc)`，逐个 `RCPT TO` + `Cc:` 头（仅定时任务结果邮件带，任务到期/提醒邮件仍只发本人）
  - 站内信：抄送对象各收一条 `抄送 · <任务名>` 的副本（`source=job_run`，可追溯）
  - 界面：`/jobs` 表单新增「邮件抄送」选择器（同组织用户，无邮箱的置灰），`PUT` 时随 `notify` 一起提交；用户目录接口 `GET /api/users/directory` 只回 id / 名字 / 是否有邮箱
  - 校验：`TestValidateJobCC`（同组织/本人/跨组织/超量）、`TestJobCCResolution`（有邮箱解析、无邮箱跳过）、`TestBuildMailCC`（Cc 头有无）、`TestCCInboxSubject`

- **任务定义的「能力别名」：`files` / `web_search` / `sandbox`**
  - 起因：MCP 工具名随部署变化（`mcp_exa-websearch_web_search_exa`、`mcp_tavily_*`），沙箱开关与否也影响 `run_code` 是否存在；模板里写死具体名字换机器就失效
  - `Server.expandToolAliases`：`files` → `read_file`/`write_file`/`search_files`/`list_dir`；`sandbox` → `run_code`（沙箱未启用则展开为空）；`web_search` → 所有 `mcp_*` 且名字含 `search` 的工具；其余名字原样保留（未知名仍由校验报 `unknown tool`）
  - 展开点：`validateAIJobDefinition`（工具白名单与 allowWrite）、`runLLMStep`（注入给模型的工具表）、`defHasWrite`（写副作用判定，别名含写工具时任务不自动重试）、`checkToolAllowWrite`（allowWrite 里的别名同样展开）
  - 观察型模板改用别名：`tools: [recall, query_activity, remember, files, web_search, sandbox]`、`allowWrite: [files, web_search, sandbox]`、`maxRounds: 8`；prompt 说明「需要外部信息用 web_search 核实、需要计算用 sandbox、结论要留档用 write_file」
  - 校验：`TestExpandToolAliases`（四类展开、不误带非检索 MCP、沙箱开关影响、去重与未知名保留）、`TestDefinitionWithToolAliases`（别名过校验、`files` 能授权 `write_file`、无 allowWrite 时拒绝）、`TestDefHasWriteWithAliases`（`files` 视为写）

### Changed

- **回退「过程数据文件化」：正文回到数据库，`/.agent` 目录不再使用**
  - 对话：重建 `ai_session_messages`（迁移 `000023`），从 `/.agent/sessions/*.json` 导回 **158 条消息**；`/api/ai/sessions` 回到「库里读正文、库里写正文」，文件写入与删除逻辑全部移除
  - 任务执行：`job_runs.output` 恢复写入与读取（4KB 截断），从 64 个 `run.json` 导回正文；不再写 `run.json` / `steps.json` / `job.json`
  - 编排明细：`pipeline_runs.steps` 恢复完整步骤（从 `steps.json` 导回 1 条，其余 37 条本就是全量），删除 `payload_path` 与读取合并逻辑
  - 记忆：回到 `job_state`（`update_state` 工具 + 执行前注入），观察型模板改回 `query_activity` + `update_state`，去掉 `read_file` / `write_file` 与 `context.memory`
  - 站内信落点回到 `/jobs?id=N`，回复不再带记忆文件；RAG 恢复「隐藏目录一律跳过」，去掉 `.agent` 例外与 `/runs/` 载荷判断
  - 删除的模块：`agentdir.go`、`aisession_files.go`、`aisession_store.go`、`aijob_artifacts.go`、`jobrun_file.go`、`pipeline_payload.go`、`session_sync.go` 及对应测试；`-sync-sessions` / `-sync-job-runs` 开关一并移除
  - 库结构：`jobs` / `job_runs` / `pipeline_runs` / `ai_sessions` 删掉 `file_id`、`artifact_path`、`payload_path`；`schema_migrations` 回到 23
  - 磁盘：`preview/cm/.agent`、`preview/cm/yiiewang/.agent` 已删除（共 4.3 MB / 141 个文件），数据先导回库再删
  - 校验：`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 与 `pnpm build` 全绿；抽查会话 12 个、消息 158 条、任务执行正文 64 条、编排 92 条均在库

- **`.agent` 目录完整重构：按对象组织 + 统一 12 位 file_id**
  - 结构：`jobs/<jobFileID>/{job.json, memory.md, runs/<runFileID>/{run.json, steps.json}}`、`pipelines/<fileID>.json`（仅独立编排）、`sessions/<fileID>.json`；一次执行的“结果 + 每步明细”进同一目录，不再分居 `jobs/` 与 `pipelines/` 两棵树
  - id 统一：`jobs` / `job_runs` / `pipeline_runs` 各加 `file_id`（迁移 `000025`，12 位 base32，`file_id <> ''` 的部分唯一索引）；会话 16 位统一成 12 位；主键不变（整数/UUID 仍是内部键，只用于文件名的是 `file_id`）
  - 域：个人任务 `<org>/<user>/.agent`、公共任务 `<org>/.agent`（取消 `_global`）；任务已删的孤儿执行落 `jobs/_orphan/<runFileID>/`
  - 新增 `job.json`（定义快照，执行后刷新，标注“以库为准”）与 `.agent/README.md`（首次写入时生成的一次性自述）
  - 执行结束写 `run.json`；编排过程写 `runs/<runFileID>/steps.json`（任务内）/ `pipelines/<fileID>.json`（独立编排）；读取仍走库里的 `artifact_path` / `payload_path`
  - 数据搬迁一次性完成：`scripts/migrate-agent-layout.py`、`scripts/migrate-run-artifacts.py`；本地 `moved=55/pruned=4` + `moved=12/skipped=46`，最终 65 个 `run.json`、10 个会话、6 个 `job.json`，`_global` 已删除
  - 顺带修正公共任务数据：`jobs.org_id = 0`（每日工作总结）改为所属机构，否则产物无处归属
  - 校验：`TestAgentLayout`（路径与 12 位命名）、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`、`TestJobRunArtifactWriteAndHydrate` / `TestJobRunArtifactGlobalRoot`（机构域读取）；`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 全绿

- **决策记录：观察型任务不预置**（2026-12-08）：明确由用户在 `/jobs` 点「模板 → 观察型」创建，服务端不在启动时幂等建任务。理由：创建即授权；启动预置会在未同意前消耗 token，且删除后会被重建。已写入 `docs/09` §7 判据第 4 条。本轮无代码改动

### Fixed

- **`run.json` 的步骤是转义字符串而不是结构化字段**：`jobRunFileRun.Steps` 原为 `string`，回填时直接塞了库里的 `steps_summary`（本身就是 JSON 文本），于是整段明细被二次转义成一个超长字符串，`output` 反而只剩「## 执行步骤」的骨架
  - 改为 `steps []slimStep`：每步只留 `id`/`uses`/`status`/`durationMs`/`attempt(s)`，`output`/`reasoning`/`log` 不重复进 `run.json`（明细在同目录 `steps.json`）
  - 执行结束时由 `writeRunArtifact` 用 `slimSteps(res.Steps)` 填充；`stepsSummary` 字段彻底移除
  - 存量 65 个 `run.json` 用 `scripts/normalize-run-json.py` 规范化：解析旧字符串 → 明细写 `steps.json` → `run.json` 换成骨架数组 → 旧 `output` 若是骨架则提升为该步真实正文（57 个转换、8 个本就无该字段、0 失败）
  - 校验：`TestRenderJobRunJSONStructure`（steps 是数组、无 `stepsSummary`、明细不重复）、`TestParseJobRunJSONToleratesLegacy`（旧文件仍可读）

### Changed

- **邮箱成为用户唯一键且必填**
  - 迁移 `000023_users_email_key`：现有邮箱统一小写去空格；空邮箱回填 `<name>@workbench.local`（本地 `admin` 已回填，可在设置里改）；建唯一索引 `idx_users_email`
  - `db.CheckEmail`：必填 + 格式校验（单个 `@`、域名含点、无空白），`NormalizeEmail` 统一小写；`ErrEmailRequired/ErrEmailInvalid/ErrEmailTaken`
  - `CreateUser` / `UpdateUserEmailByID` 强制校验并查重（`EmailTaken` 支持排除自己）；清空邮箱现在会被拒绝
  - 登录改为**只认邮箱**（`POST /api/login {email, password}`，大小写不敏感，不再需要 `orgId`）；`/api/set-password` 同样以邮箱定位账号，首次初始化新增 `email` 与可选 `name`（缺省取邮箱前缀）
  - `UpsertUser` 保留给种子/测试，内部派生 `<name>@seed.local`；生产初始化走新增的 `UpsertUserWithEmail`
  - 管理端：创建用户必填邮箱；改邮箱不能清空；冲突分别返回 `email already used`
  - 前端：登录表单改「邮箱」+ `type=email`；`authApi.login(email, password)`
  - 校验：`TestHandler_Login` / `TestHandler_LoginWithoutOrg` / `TestHandler_SetPassword_*` / `TestHandler_AdminCreateUser` / `TestHandler_AdminUpdateUser` 同步；删除已不可能出现的「无邮箱跳过邮件」用例

### Added

- **任务邮件抄送：直接在 users 表里选人**
  - `jobs.notify_json` 增加 `cc: [userID…]`（与 `email` 同结构），不新增关系表——抄送对象就是同组织的真实用户
  - 保存时校验：去重、排除本人、最多 10 人、必须同组织（`validateJobCC` + `db.CountOrgUsers`）
  - 投递时 `jobCCUsers` 解析：同组织 + 有邮箱才发；没邮箱的进审计 `cc.skipped`，不阻塞主收件人
  - 邮件：`schedule.UserNotifyEvent.CC` → `EmailNotifier.send(..., cc)`，逐个 `RCPT TO` + `Cc:` 头（仅定时任务结果邮件带，任务到期/提醒邮件仍只发本人）
  - 站内信：抄送对象各收一条 `抄送 · <任务名>` 的副本（`source=job_run`，可追溯）
  - 界面：`/jobs` 表单新增「邮件抄送」选择器（同组织用户，无邮箱的置灰），`PUT` 时随 `notify` 一起提交；用户目录接口 `GET /api/users/directory` 只回 id / 名字 / 是否有邮箱
  - 校验：`TestValidateJobCC`（同组织/本人/跨组织/超量）、`TestJobCCResolution`（有邮箱解析、无邮箱跳过）、`TestBuildMailCC`（Cc 头有无）、`TestCCInboxSubject`

- **任务定义的「能力别名」：`files` / `web_search` / `sandbox`**
  - 起因：MCP 工具名随部署变化（`mcp_exa-websearch_web_search_exa`、`mcp_tavily_*`），沙箱开关与否也影响 `run_code` 是否存在；模板里写死具体名字换机器就失效
  - `Server.expandToolAliases`：`files` → `read_file`/`write_file`/`search_files`/`list_dir`；`sandbox` → `run_code`（沙箱未启用则展开为空）；`web_search` → 所有 `mcp_*` 且名字含 `search` 的工具；其余名字原样保留（未知名仍由校验报 `unknown tool`）
  - 展开点：`validateAIJobDefinition`（工具白名单与 allowWrite）、`runLLMStep`（注入给模型的工具表）、`defHasWrite`（写副作用判定，别名含写工具时任务不自动重试）、`checkToolAllowWrite`（allowWrite 里的别名同样展开）
  - 观察型模板改用别名：`tools: [recall, query_activity, remember, files, web_search, sandbox]`、`allowWrite: [files, web_search, sandbox]`、`maxRounds: 8`；prompt 说明「需要外部信息用 web_search 核实、需要计算用 sandbox、结论要留档用 write_file」
  - 校验：`TestExpandToolAliases`（四类展开、不误带非检索 MCP、沙箱开关影响、去重与未知名保留）、`TestDefinitionWithToolAliases`（别名过校验、`files` 能授权 `write_file`、无 allowWrite 时拒绝）、`TestDefHasWriteWithAliases`（`files` 视为写）

### Changed

- **回退「过程数据文件化」：正文回到数据库，`/.agent` 目录不再使用**
  - 对话：重建 `ai_session_messages`（迁移 `000023`），从 `/.agent/sessions/*.json` 导回 **158 条消息**；`/api/ai/sessions` 回到「库里读正文、库里写正文」，文件写入与删除逻辑全部移除
  - 任务执行：`job_runs.output` 恢复写入与读取（4KB 截断），从 64 个 `run.json` 导回正文；不再写 `run.json` / `steps.json` / `job.json`
  - 编排明细：`pipeline_runs.steps` 恢复完整步骤（从 `steps.json` 导回 1 条，其余 37 条本就是全量），删除 `payload_path` 与读取合并逻辑
  - 记忆：回到 `job_state`（`update_state` 工具 + 执行前注入），观察型模板改回 `query_activity` + `update_state`，去掉 `read_file` / `write_file` 与 `context.memory`
  - 站内信落点回到 `/jobs?id=N`，回复不再带记忆文件；RAG 恢复「隐藏目录一律跳过」，去掉 `.agent` 例外与 `/runs/` 载荷判断
  - 删除的模块：`agentdir.go`、`aisession_files.go`、`aisession_store.go`、`aijob_artifacts.go`、`jobrun_file.go`、`pipeline_payload.go`、`session_sync.go` 及对应测试；`-sync-sessions` / `-sync-job-runs` 开关一并移除
  - 库结构：`jobs` / `job_runs` / `pipeline_runs` / `ai_sessions` 删掉 `file_id`、`artifact_path`、`payload_path`；`schema_migrations` 回到 23
  - 磁盘：`preview/cm/.agent`、`preview/cm/yiiewang/.agent` 已删除（共 4.3 MB / 141 个文件），数据先导回库再删
  - 校验：`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 与 `pnpm build` 全绿；抽查会话 12 个、消息 158 条、任务执行正文 64 条、编排 92 条均在库

- **`.agent` 目录完整重构：按对象组织 + 统一 12 位 file_id**
  - 结构：`jobs/<jobFileID>/{job.json, memory.md, runs/<runFileID>/{run.json, steps.json}}`、`pipelines/<fileID>.json`（仅独立编排）、`sessions/<fileID>.json`；一次执行的“结果 + 每步明细”进同一目录，不再分居 `jobs/` 与 `pipelines/` 两棵树
  - id 统一：`jobs` / `job_runs` / `pipeline_runs` 各加 `file_id`（迁移 `000025`，12 位 base32，`file_id <> ''` 的部分唯一索引）；会话 16 位统一成 12 位；主键不变（整数/UUID 仍是内部键，只用于文件名的是 `file_id`）
  - 域：个人任务 `<org>/<user>/.agent`、公共任务 `<org>/.agent`（取消 `_global`）；任务已删的孤儿执行落 `jobs/_orphan/<runFileID>/`
  - 新增 `job.json`（定义快照，执行后刷新，标注“以库为准”）与 `.agent/README.md`（首次写入时生成的一次性自述）
  - 执行结束写 `run.json`；编排过程写 `runs/<runFileID>/steps.json`（任务内）/ `pipelines/<fileID>.json`（独立编排）；读取仍走库里的 `artifact_path` / `payload_path`
  - 数据搬迁一次性完成：`scripts/migrate-agent-layout.py`、`scripts/migrate-run-artifacts.py`；本地 `moved=55/pruned=4` + `moved=12/skipped=46`，最终 65 个 `run.json`、10 个会话、6 个 `job.json`，`_global` 已删除
  - 顺带修正公共任务数据：`jobs.org_id = 0`（每日工作总结）改为所属机构，否则产物无处归属
  - 校验：`TestAgentLayout`（路径与 12 位命名）、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`、`TestJobRunArtifactWriteAndHydrate` / `TestJobRunArtifactGlobalRoot`（机构域读取）；`go build` / `vet` / `go test -tags sqlite_fts5 ./...` 全绿

- **会话正文不再入库：文件成为唯一事实来源（不做兼容）**
  - 迁移 `000022_drop_session_messages` 删除 `ai_session_messages`；`ai_sessions` 只留 `title`/`file_id`/时间/`summary`/`summary_upto`
  - 消息读写迁到 `server/aisession_store.go`：`PUT /messages` 在文件上做增量（按 `clientMsgId` 覆盖/追加、`truncateAfter` 截断、锚点不存在回 404），写完再刷 `updated_at`；`GET` 详情从文件读正文
  - 列表与压缩摘要仍走库（小字段）；活动查询 `chats` 改为「按 `updated_at` 收窄会话 → 读文件里的 user 消息」
  - `DeleteAISession` 只删元数据，文件由 `removeSessionFile` 删；`CreateAISession` 返回 `(id, fileId)`
  - 修一个越权写风险：`userRootByOwner` 在属主被删除（`GetUserNames` 返回空名）时不再退化成 `preview/<org>/`，回填时按「跳过」计数
  - 存量已于本地库执行：`sessions: total=11 written=9 skipped=2 failed=0`（2 个属主已删除）；顺带清掉误写到 `preview/cm/.agent` 的 2 个文件与 1 个孤儿文件
  - 校验：`TestAISessionCRUD`/`TestAISessionSummaryAndTouch`（元数据与 touch 语义）、`TestApplyMessageUpsert`（追加/覆盖/截断/锚点未命中/不改入参）、`TestHandler_AISessionMessages`（接口层往返与 404）、`TestSessionFileLifecycle`、`TestBackfillSessionFiles`

- **存量会话回填 + 维护开关 `-sync-sessions`**
  - `./workbench -sync-sessions`：只做回填，不启动 HTTP/调度，打印 `total/written/skipped/failed`；实现为 `server.BackfillSessionFiles`（复用 `syncSessionFile`，幂等，重复执行只覆盖不新增）
  - 新增 `db.ListAISessionRefs`（跨用户取会话定位信息）与 `syncSessionFile`（返回相对路径，接口与回填共用）
  - 已在本地库执行：11 个会话 → `/.agent/sessions/<fileId>.json`（43KB–435KB），`fileId` 由迁移 `000021` 回填
  - 校验：`TestBackfillSessionFiles`（全量写入、文件数与后缀、二次执行幂等）

- **会话文件改用短 ID 命名（不再用标题）**
  - 迁移 `000021_session_file_id`：`ai_sessions.file_id`（存量用 `randomblob(8)` 回填并建唯一索引）；新会话由 `newSessionFileID()` 生成 12 位小写 base32（字符集去掉 `l/o/0/1`，60 bit 熵）
  - 文件路径 `/.agent/sessions/<fileId>.json`；标题继续留在 JSON 的 `name` 里，随时可改而不影响文件名；`fileId` 同时下发到接口与文件内容
  - 早期按标题命名的 `<id>-<slug>.md` / `.json` 在下次写入时清理
  - 校验：`TestNewSessionFileID`（定长、字符集、千次不重复）、`TestSessionDataPath`（用 fileId、缺失退化为数字 id）、`TestSessionFileLifecycle` 同步更新

- **过程数据根目录改名并隐藏：`/.agent/`（原 `/workbench/`）**
  - 名字与仓库/产品重名容易混淆，改为点号开头；命中 `server.hidden: [".*"]` 默认不出现在文件树
  - `/api/tree` 新增 `showHidden=1`；侧栏头部加「眼睛」按钮切换，偏好存 `localStorage['wb-show-hidden']`，切换后整树重载（`treeStore.reset()` 后重读根）
  - 开关状态可见化：按钮加激活态（`.icon-btn.active`，紫色描边）、`aria-pressed`、title 标注当前状态；切换后 toast 反馈，且当 `/.agent` 尚未生成时提示「还没有内容，跑一次任务或发一条消息后出现」——避免"点了没反应"的误判
  - 目录结构：`jobs/<id>-<slug>/{memory.md,runs/<runId>/output.md}`、`pipelines/<runId>/steps.json`、`sessions/<id>-<slug>.md`、`skills/`（预留）
  - **对话写入文件（不再是"预留导出"）**：会话消息保存成功后覆盖写 `/.agent/sessions/<id>-<slug>.json`，压缩后同步更新，删除会话时一并删文件；库仍是唯一事实来源，文件是镜像
  - **格式为 JSON 而非 Markdown**：`{schema:"workbench.conversation", schemaVersion:1, exportedAt, data:{conversation:{id,name,createdAt,lastMessageAt,summary,summaryUpto,messageCount,messages[]}}}`；`messages[]` 保留 `role` / `content` / `clientMsgId` / `createdAt` / `extras`（工具调用、引用文件等），比 Markdown 保真且可被程序再消费（导出、迁移、切片）。消息读取补 `createdAt`；旧版 `.md` 镜像在下次写入时自动清理
  - 索引与感知口径：`memory.md` 与 `sessions/*.json` 进 RAG；`pipelines/**` 与 `**/runs/**` 跳过；`query_activity(files)` 额外跳过会话镜像（每条消息都在变，不算「动静」）
  - 修一个隐藏目录带来的回归：RAG 遍历原本跳过所有点号目录，会让 `/.agent` 里的记忆与对话永不进索引；抽出 `shouldSkipEntry` 对 `.agent` 开例外（其它点号目录仍跳过），并补 `TestShouldSkipEntry` / `TestProcessPayloadPath`
  - 校验：`TestRenderSessionMarkdown`（标题/摘要/角色映射/空消息跳过）、`TestSessionDataPath`、`TestSessionMarkdownLifecycle`（落盘内容与删除）；`TestWorkbenchLayout` 等路径断言同步到 `/.agent`

- **用户工作区目录规范：过程数据统一收敛到 `/workbench/`**
  - 布局：`/workbench/jobs/<id>-<slug>/memory.md`、`.../runs/<runId>/output.md`、`/workbench/pipelines/<runId>/steps.json`，`sessions/` 与 `skills/` 预留
  - 记忆路径改由系统生成（`context_json.memory` 可覆盖），执行前注入 prompt；模板不再写死 `/memory/...`（该目录是用户自己的笔记，已有真实内容，不混入系统数据）
  - RAG 跳过载荷子树（`pipelines/**`、`**/runs/**`），`memory.md` 照常索引；`query_activity(files)` 同样跳过，避免执行明细淹没真实改动
  - 新增 `workbench_dir.go`（路径构造 + `isProcessDataPath` / `isProcessPayloadPath`）；旧路径函数删除
  - 校验：`TestWorkbenchLayout`、`TestIsProcessPayloadPath`、`TestResolveJobMemoryPath`，并更新受影响的产物路径测试

- **编排运行明细外置（P1 收尾）**：`pipeline_runs.steps` 只留摘要，`output` / `reasoning` / `log` 写文件
  - 迁移 `000020_pipeline_payload_path` 加 `payload_path`；落库闭包改为「摘要 JSON + `/runs/_pipeline/<runId>/steps.json`（8MB 上限）」
  - 读侧 `hydratePipelineRun`：详情与 SSE 首帧按 `payload_path` 合并明细回来；文件缺失/损坏时退回摘要，不报错——前端结构不变，无需改动
  - 收益：列表与轮询不再搬运大字段；单步日志可在文件浏览器里直接看、RAG 可索引
  - 校验：`TestSlimSteps`（摘要不含 output/reasoning/log、保留 id/status/耗时）、`TestPipelinePayloadRoundtrip`（落盘→合并→删文件后退回摘要）

- **写入能力抽出共用层 `fsWriteUnder`，AI 工具与任务执行共用同一套路径规则**
  - `pathfs.go` 把 `resolveUserPathSafe` / `ensureUserDir` 拆出以 root 为参数的 `resolvePathUnder` / `ensureDirUnder`（iris 版变成薄壳），新增 `fsx.go` 的 `fsWriteUnder(root, path, content, maxBytes)`：路径归一 → 逐级建目录（每层校验真实路径在根内）→ 写文件，返回 `{Path, Bytes, Overwritten}`
  - `write_file` 改为调用它，行为不变（256KB 上限、错误文案、`overwritten` 标记、RAG 索引钩子都保持；`gofmt`+全量测试通过即验证）
  - 任务执行产物落盘：`/runs/<jobID>-<slug>/<runId>/output.md`，上限 512KB；空跑（`SKIP`）与空输出不写；写失败只记日志，不影响任务成败；落盘路径进 `job.run.finish` 审计的 `artifact` 字段
  - `artifactSlug` 只保留字母数字/中文/`-_`，截断 24 字符，空名退化为 `job-<id>`
  - 校验：`TestFsWriteUnder`（多级建目录、归一、覆盖标记、上限、非法名、穿越拒绝）、`TestRunArtifactPath`、`TestWriteRunArtifact`（落盘内容、空跑/空输出不写）

- **「回复」把记忆文件挂进对话（第 3 步，闭环）**
  - `POST /api/inbox/{id}/reply` 新增返回 `memoryPath`：从消息 `link`（`/file#/<编码路径>`）反解，只认这一种形态，其它返回空
  - 前端回复时把该路径塞进 `workbench:ai-prefill` 的 `files`；`AiChat` 收到后并入 `pendingCtxFiles`（去重），用户直接提问即可让模型读到任务写的那份记忆
  - 对话侧写回沿用现有 `write_file`（需审批）；任务下一轮 `read_file` 读到的就是改过的内容——**改记忆 = 给 agent 下指令**
  - 校验：`TestMemoryPathFromLink`（编码/未编码/空/坏转义/非文件落点）、既有 `TestInboxReply` 与 `TestJobInboxLink` 保持通过

- **站内信落点指向记忆文件（第 2 步）**
  - 任务 `context_json.memory` 存记忆文件路径；有值时站内信 `link` 直接打开该文件（`/file#/<url 编码路径>`），正文末尾补一行「记忆：/memory/xxx.md（本轮结论已写入，点标题可直接打开）」
  - 无记忆文件的任务仍回 `/jobs?id=N`；空跑（`SKIP`）不投递也不改落点
  - hash 构造与前端 `getHashPath()` 对齐：`#/` 自带一个前导斜杠，所以编码前先去掉路径首 `/`，`decodeURIComponent` 后正好是绝对路径（否则会变成 `//memory/...`）
  - 观察型模板预填 `memoryPath=/memory/daily-observe.md`，随表单回落 `context.memory`
  - 校验：`TestJobMemoryPath`（解析容错）、`TestJobInboxLink`（无记忆回任务详情、有记忆可逆编解码、前导斜杠不重复）

- **任务记忆改为文件承载（`/memory/*.md`），DB 只留控制字段**
  - 观察型模板改造：cron `0 */2 * * *`、`tools: [read_file, query_activity, write_file]`、`allowWrite: [write_file]`、记忆文件 `/memory/daily-observe.md`；prompt 规定「先读记忆 → 查动静 → 无新结论输出 SKIP 且不写文件 → 有结论则追加记忆并输出 ≤4 行」
  - 理由：文件已有沙箱/浏览器/RAG/对话引用，「人改文件 = 给 agent 下指令」；`job_state` 只保留 `status`/`iteration`/`meta`（游标、配额），因为调度正确性不能交给模型写文件
  - 引导卡与模板说明同步（每 2 小时、记忆文件路径、除记忆外不写）
  - 校验：`TestObserveTemplateDefinition`（三工具在表内、Definition 可过保存校验、未知工具在保存期被拒）；`go test -tags sqlite_fts5 ./...` 与 `pnpm build` 通过

- **`/jobs` 观察任务引导（能力铺路，不替用户决定）**
  - 列表顶部出现一条引导卡，条件：当前没有任何任务的 Definition 把 `query_activity` 当工具、且未被手动忽略、且没在搜索
  - 卡片说明「让我每天读一遍最近的动静，只在有结论时发站内信；预算 3 条/天、夜间不打扰」，两个动作：`暂时不用`（写 `localStorage['wb-observer-hint']=1`，之后不再出现）/ `创建观察任务`
  - 「创建观察任务」跳 `?id=new&tpl=observe`，新建表单直接套用「观察型」模板（不新增页面、不预置任务）；保存后 URL 的 `tpl` 参数被清掉
  - 模板 prompt 改为管家口吻（同事发消息式：一句结论、不寒暄、不列长清单），仍保留 `SKIP` 契约
  - 校验：`pnpm build` 通过；检测条件走 `definition.steps[].with.tools` 结构判定，不依赖任务名

- **任务完成时间 + 日历按完成日收窄**（已完成的任务不再铺到原定截止日）
  - 新增列 `tasks.completed_at`（迁移 `000019_task_completed_at`）：`status` 迁到 `done` 时写一次，已完成任务再保存其它字段**不刷新**，迁出 `done` 清空；存量的已完成任务按 `updated_at` 近似回填
  - `TaskItem.CompletedAt` 随列表/详情下发（`completedAt`）；`AddTask` 直接建成 done 也会带时间
  - 前端 `taskSpanEnd(t)`：已完成且有完成时间 → 结束日取 `min(due, 完成日)`；无 `due` → 收到完成日；完成日晚于截止 → 仍按 `due`；缺完成时间/未完成 → 原逻辑不变
  - 日历的 5 处跨度计算（周甘特取数、轨道打包排序、甘特条宽度、覆盖日期、时间轴裁剪）统一改走该函数
  - 校验：`TestTaskCompletedAt`（写入 / 重复保存不刷新 / 迁出清空 / 直接建成 done）；`taskSpanEnd` 用 5 组样例验证（含「完成早于截止」「无 due」「完成晚于截止」「缺完成时间」）
  - 说明：`updated_at` 在改标题、调优先级、拖排序时都会变，所以不能顶替完成时间

- **原型合并页 `frontend/prototype/index.html`**：把 10 份独立原型（桌面深/浅、移动三套、Todo 月视图/看板/日历、编辑弹窗两份）合成一页，顶部导航跳转
  - 各原型样式按作用域重命名（`.p1` … `.p10`），`:root` 令牌、`body` 复位、`*` 重置都收敛在各自作用域内，互不覆盖
  - 合并前做了三处等价改写：`position: fixed` → `absolute`（浮层/弹窗不再盖住整页）、`min-height:100vh` → `0`、`id` 加 `pN-` 前缀并同步 `url(#…)` / `href="#…"` / `for="…"`（跨节不会再撞 `uid`、`ringGrad` 这类同名 id）
  - 原文件全部保留，可单独打开对照；合并页只做展示，不替代源文件
  - 校验：headless Chrome 逐节渲染（深色桌面、浅色桌面、移动端、编辑弹窗），确认样式不串味、弹层不溢出；`grep` 确认合并页无重复 id

- **文件上传**（`POST /api/upload`）：multipart 多文件上传，沙箱限定在当前用户根目录（`{org}/{user}/`）内；同名文件跳过不覆盖（`O_EXCL` 防并发竞态）；单请求 512MB / 100 文件上限；命中 hidden 过滤规则的文件单独提示。前端侧栏新增 Upload 按钮（目标目录 = 当前选中目录，选中文件取父目录，未选中传根）
- **文件管理操作**：新建目录（`POST /api/mkdir`）、删除（`DELETE /api/file`，目录递归，拒绝删除用户根）、重命名（`POST /api/rename`）、移动（`POST /api/move`，环检测防止目录移进自身）。前端新增文件树右键菜单（新建文件夹 / 分享 / 重命名 / 移动 / 删除），移动采用"标记 → 移动到此处"剪贴模式；操作后自动刷新目录树并联动迁移/关闭受影响的 tab
- **软链接支持**：目录树与分享页展示链接标识（`treeItem.isLink`，图标右下角徽章 + title 提示）；文件管理操作（移动/重命名/删除）对符号链接**只操作链接本身**，不触及真实目标（父目录真实路径仍做沙箱校验，内容访问的 EvalSymlinks 校验不变）
- **树根目录行**：侧栏渲染根目录条目，支持右键（移动到根 / 在根新建文件夹），根目录菜单不含分享/重命名/移动/删除
- **预览页下载按钮**：TabBar 右端新增当前激活文件的下载入口，覆盖全部文件类型（原来仅二进制详情页有 Download），分享模式同样可用
- **查看成员日程端点**（`GET /api/tasks/user/{id}`）：TodoView"查看成员日程"改走专用端点，服务端校验目标成员与当前用户同 org 且关系 active 后返回该成员任务；不走前端 3 秒缓存

### Fixed

- **Markdown Mermaid 图不渲染**：`mermaid.run` 在 Vue DOM 更新前执行导致 `querySelector` 匹配不到容器（第二次起打开必现）。改为 `loading` 解除后 `await nextTick()` 再渲染，且限定组件作用域、按需加载、失败不再完全静默
- **`/file`、`/admin` 刷新 401**：两条 SPA 路由未在 `config.yaml routes` 注册为 `__spa__`，浏览器刷新直接 GET 不带 Authorization 头被静态兜底拦截。已补注册（部署需同步配置并重启）
- **身份切换状态残留**：SPA 内登出→换账号 / 切换组织不刷新页面，内存单例（树缓存 dirCache、打开的 tab、todo 任务列表、查看成员状态、`/api/tasks` 请求缓存）残留上一身份数据——新用户会看到旧用户的目录树，todo 场景甚至会把旧账号任务全量写入新账号存储。新增 `resetIdentityScopedState()` 统一清理，接入登出 / 登录成功 / 切换组织三个调用点
- **查看成员日程显示"暂无任务"**：RBAC 收紧后 `GET /api/tasks` 仅返回当前登录用户自己的任务，前端仍从中读取 `org[memberId]` 必然落空。改调新增的 `/api/tasks/user/{id}`
- **move 后目录树变空**：`refreshDir` 只对 `expanded` 集合内的目录重载，而根目录永远不在其中——对根目录的任何刷新（移动到根、根下删除/重命名、上传到根）都会清缓存不重载导致整树空白。重载条件扩展为"有缓存（=树上正显示）或已展开"
- **登出残留**：`clearAuthState` 顺带清理 `share_pwd_*` 分享密码缓存

### Security

- 上传与文件管理操作全部复用 `resolveUserPathSafe`/`safeJoin` 用户沙箱（防路径穿越与跨用户/跨组织越权）、`validEntryName`/`sanitizeUploadName` 文件名校验，每操作记录 slog 审计日志（user/org/path）
- 软链接操作安全模型明确：操作链接条目不访问内容；非链接条目保持 EvalSymlinks 全路径沙箱（防中间目录链接逃逸）；内容访问（预览/下载/分享）沙箱不变，指向用户根外的链接依旧 404

## [1.1.1] - 2026-08-28

- 跨平台打包（xgo 五平台）、前端 embed、发布流程文档化。

## [1.1.0]

- RBAC 多组织支持 + 迁移 + UI 改进（owner/admin/member 角色、组织切换、per-user-per-org 功能开关）。
- `GET /api/tasks` 按 org+user 收紧为仅返回当前用户任务（防跨用户数据泄露）。
- Todo 增量任务接口（PATCH/POST/DELETE `/api/tasks/{id}`）、任务看板与用户看板 UI 改版。

## [1.0.0]

- 初始发布：文件浏览器、Markdown/JSON/XML 预览、分享链接（密码/有效期/访问次数）、Todo 看板、Token 认证、访问统计。
