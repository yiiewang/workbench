# Capability 首批 seam（P1-S4）独立实施审查报告

## 首屏摘要（面向人）

- **一句话结论**：按设计 V2 核查实现后，`internal/capability`、默认 FS/LLM/MCP/Notify/Store Provider、调用点迁移、配置与装配整体正确，未发现 BLOCKING 功能/安全/兼容缺陷；独立复跑用户指定的全量相关包测试、`-race` 关键用例、`go build`、`go vet` 均 PASS。存在若干 NON-BLOCKING 边界/测试补强项（`capabilities()` 对字面量 Server 非法配置返回空 Registry、`localFSProvider` 对 nil Server 的防御、`sendEmailFor` 错误检查顺序、`execSearchFiles` 额外 `userRoot` 副作用、`Resolved` 命名/文档、部分 T2~T7 断言覆盖不足，以及既有 `TestSendEmailCC` `-race` 竞态已独立复现且确认非 S4 引入）。**整体结论 CONDITIONAL PASS（0 个 BLOCKING）**；建议补齐 N-01~N-07 后验收，审查结论不代表用户验收/提交授权。
- **当前状态**：`DEL-155` 独立实施审查完成（仅静态核对源码与只读测试复跑；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；`DEL-153`/`DEL-154` 已提交，未 commit/push。
- **用户需要做什么**：决定是否接受当前实现并授权后续提交；建议要求实施者补齐 N-01~N-07 所列非阻断边界/测试项，并将既有 `TestSendEmailCC` `-race` 测试 helper 竞态单独登记（不应归因于 S4）。
- **关键要点**：
  1. **内建实现核对通过**：`internal/capability`（`capability.go:16-216`、`registry.go:11-185`）接口/DTO/哨兵完整，`Registry` typed-nil/重复/未知能力/零值懒初始化/并发读取实现符合 V2；`StoreArtifact` 已含 `OrgID/UserID`（`capability.go:174-180`）；server `errNoUserEmail`/`errTaskEmailDisabled` 为 capability 哨兵别名（`aitools.go:1995-1999`）。
  2. **默认 Provider 核心行为匹配**：`localFSProvider`（`capability_providers.go:24-162`）的 FSError 文案/顺序、`List` 原始 path、`Read` 窗口/rune/offset size、`Search` 先 `rag==nil` 再 query、传入 ctx、500 rune 截断与工具映射（`aitools.go:841-957,2199-2224`）核对一致；`openAICompatLLMProvider`（`:164-235`）`_thinking` 最高优先级并删除（含非 bool 删除）、payload 浅克隆、headers/非 200/空响应、`Type/Usage` 映射一致；`httpMCPProvider`（`:237-301`）按配置有序客户端、schema 归一、缺 name/url 与重名校验（`aitools_mcp.go:53-105`）正确；`defaultNotifyProvider`（`:303-319`）与 `sendEmailFor`（`aitools.go:2008-2074`）隔离 UserName/AllowWrite/CC/审计/`bus==nil` 正确；`workspaceStoreProvider`（`:321-409`）动态读取 `s.workspaces`、nil no-op、`ListByTask` 全字段转换正确；`workspace_artifacts.go:17-127` helpers 已改走 Store Provider。
  3. **装配/配置/边界核对**：`capability_wiring.go:11-96` 默认 5 Provider、非法 provider 返回 `capabilities.<x>: unsupported provider`，`newWithDeps`（`app.go:92-99`）包装 `init capabilities:`；`config.go:27-58,748-764`、`config.yaml`、`config_test.go` 覆盖 `Resolved`/merge/默认；`pathfs.go:50-59,164,198-228` 已增加 cfg nil guard，非 nil 逻辑不变；全量测试/构建/vet 均 PASS，无新迁移（schema=33）。
  4. **非阻断项重点**：`Server.capabilities()`（`capability_wiring.go:87-95`）对 `s.caps==nil` 且 `s.cfg` 含非法 provider 返回空 Registry，不符合 V2 `:411`“忽略配置校验、使用默认内置”；`localFSProvider.List/Read/Write` 未检查 `p.s==nil`（`capability_providers.go:35,66,113`）；`sendEmailFor` 先检查 `db` 后检查 `bus`（`:2021-2027`，V2 `:331` 说入口先 bus）；`execSearchFiles` 为构造 scope 调用 `s.userRoot(ctx)`（`aitools.go:940`）会在搜索/早期错误路径创建目录；`config.go:42-43` 方法名 `Resolved()` 与 V2 `:426` `ResolvedCapabilities()` 不一致；T2/T4/T5/T3/T7 仍有部分断言未覆盖（见 N-06）。
  5. **既有 `-race` 竞态核实**：独立运行 `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/server -run 'TestSendEmailCC' -count=1` 复现 `aitools_email_test.go:34/37` `captureNotify` 切片读写数据竞争；该测试文件不在 S4 修改清单（`git status` 无该文件改动），竞态为既有测试 helper 问题，非 S4 引入；用户指定的 `-race` 过滤命令不包含该用例且 PASS。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-155` |
| Stage | `2026-12-28_capability-seams` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-28 |
| 文档类型 | `IMPLEMENTATION_REVIEW` |
| 审查对象 | `DEL-153` 实施结果 / `DEL-154` 测试证据（对照 `DEL-149` V2、`DEL-151` N-01~N-07） |
| 前序 | `DEL-149` V2 设计；`DEL-151` 第 2 轮设计审查 CONDITIONAL PASS（0 阻断）；`DEL-152` / `DEC-20261228-002` 实施授权 |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer，未参与 P1-S4 设计、实施或决策；仅依据只读设计/治理文档、实施/测试报告、`git diff`/源码静态核对与只读测试命令独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或提交/实施授权。 |
| 本轮结论 | **CONDITIONAL PASS**（0 个 BLOCKING；N-01~N-07 为非阻断事项） |

---

## 审查对象 / 证据

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-28_capability-seams/MANIFEST.md` | V3（`DEL-155` NOT_CREATED；注：顶部元数据行仍写 `Manifest Version：V1`，门禁区有重复“实施/测试/实施审查”行，见 N-05） |
| 设计 V2（基准） | `/data/workspace/workbench/.project-execution/stages/2026-12-28_capability-seams/design/DESIGN_CAPABILITY_SEAMS.md` | `DEL-149` V2 / SUBMITTED |
| 第 2 轮设计审查 | `/data/workspace/workbench/.project-execution/stages/2026-12-28_capability-seams/review-reports/DESIGN_REVIEW_CAPABILITY_SEAMS_ROUND2.md` | `DEL-151` V1 / VERIFIED |
| 实施授权 | `.../decisions/DECISION_RECORD_CAPABILITY_SEAMS_IMPL_AUTH.md` | `DEL-152` / `DEC-20261228-002` |
| 实施报告 | `.../implementation-reports/IMPLEMENTATION_REPORT_CAPABILITY_SEAMS.md` | `DEL-153` V1 / SUBMITTED |
| 测试报告 | `.../test-reports/TEST_REPORT_CAPABILITY_SEAMS.md` | `DEL-154` V1 / SUBMITTED |
| 源码基线 | git `HEAD` = `52080a4`；工作区有 S4 未提交改动（见下） | 只读 |
| 新增文件 | `internal/capability/{capability.go,registry.go,registry_test.go}`、`internal/server/{capability_providers.go,capability_wiring.go,capability_providers_test.go}` | 已读 |
| 修改文件 | `internal/server/{aitools.go,aitools_mcp.go,aijob_agent.go,workspace_artifacts.go,pathfs.go,server.go,app.go}`、`internal/config/{config.go,config_test.go}`、`config.yaml`、`CHANGELOG.md`（注：`fsx.go` 未改动，见 N-05） | 已读 diff |
| 重点核对源码/测试 | `internal/server/{aichat.go,ai.go,pipeline.go,aicompact.go,aimemory_extract.go,pet_memory.go,aipet.go,auth.go}`、`internal/workspace/{workspace.go,service.go}`、`internal/notify/*.go`、`internal/schedule/jobs.go`、`internal/schedule/bus.go`、`internal/server/{aitools_email_test.go,aitools_notify_test.go,workspace_artifacts_test.go}` | 只读 |

---

## 方法与限制

1. **静态核对**：逐文件阅读新增实现与全部修改 diff，对照设计 V2/N-01~N-07 核对接口/DTO/Registry、FS/LLM/MCP/Notify/Store 默认 Provider、调用点迁移、config/wiring、pathfs cfg nil guard 与测试断言。
2. **只读命令复跑**：执行用户列出的全量测试、`-race` 过滤测试、`go build`、`go vet`，以及针对性 `TestSendEmailCC -race` 核实既有竞态；测试只使用系统临时目录/SQLite，测试临时资源由 Go 测试清理。未运行临时二进制启动烟测（`DEL-154` #4 仅记录）。
3. **限制**：未对真实前端/浏览器（S4 无前端改动）或真实外部 MCP/SMTP 服务器做端到端验证；未改变任何仓库文件；结论针对当前未提交工作区实现。

---

## 设计与实现对照

### 1. `internal/capability`

| 设计 V2 / N 项 | 实现核对 | 结论 |
|---|---|---|
| 接口/DTO/错误哨兵（`:71-216`、`:85-88`） | `capability.go:16-216`：`FSError`（nil-safe `Error()`）、FS/LLM/MCP/Notify/Store/Web DTO/接口、`LLMUsage` int64（与 `aiUsage` `ai.go:1354-1358` 一致）、`StoreArtifact` 含 `OrgID/UserID`/`Kind/CreatedAt/UpdatedAt`；`registry.go:11-19` 哨兵含 `ErrNotifyEmailDisabled/ErrNotifyNoUserEmail`；server `errNoUserEmail/errTaskEmailDisabled` 别名（`aitools.go:1995-1999`）保留 `errors.Is` 兼容 | 通过 |
| Registry `Register/Provider/Infos/getter`、typed-nil/未知/重复/零值/并发（`:107-135`、T1） | `registry.go:51-87` `isTypedNil`（reflect Ptr/Interface/Map/Slice/Func/Chan）+ 类型断言；`:90-113` `Register` 校验 capName/providerName/impl、`r==nil` 返回错误、锁内懒初始化 map、重复检查；`:115-185` get/Provider/Infos/getters `RLock`、nil map 安全；`registry_test.go:30-78` 覆盖注册/查找/重复/未知/非法/空名/typed-nil/零值/并发； | 通过（小限制见 N-02） |
| `Registry` 零值/未注册语义 | `Registry{}` `Register` 懒初始化（`registry.go:103-111`），读取零值安全返回 nil；`ErrNotRegistered` 定义未用、`Provider` 返回 `(string,bool)`；设计 V2 `:133-134` 的备选表述已由实现选择懒初始化，建议文档同步 | 通过（N-05/N-06） |

### 2. 默认 Provider 与调用点

| 设计 V2 / N 项 | 实现核对 | 结论 |
|---|---|---|
| FS Provider（`:142-216`） | `capability_providers.go:24-162`：`List` path 空/空白→`/`、RootAbs 空/安全校验失败→`invalid path`、ReadDir 错误 `read dir failed: ...`、hidden 过滤、目录 size 不输出、`Path` 原入参；`Read` 顺序 `path is required`→RootAbs/invalid path→`file not found`/`is_dir`→`offset_beyond` 带 `Size`→limit 12KB/剩余→open `read file failed`/binary NUL/`readFileWindow`/`HasMore`/`Next`；`Write` `fsWriteUnder` 错误映射含 `path_required`/`too_large`/`invalid_name`/`invalid_path`/`invalid root`/`write_failed` 且 Message 原样；`Search` 先 `rag==nil`→query→topK（<1/>10 默认 5）→用传入 ctx、500 rune 截断、空 hits 由工具 hint；对应 `aitools.go:841-957,2199-2224` 迁移：工具映射 `FSError.Message`、保留 `offset_beyond` size、保留 RAG/`workspaceRecordToolWrite` 钩子，`execSearchFiles` 移除 rag/query 预检查并传 `aiToolRunCtx(ctx)`；`pathfs.go:50-59,101-134,159-245` cfg nil guard 非 nil 行为不变，`TestLocalFSProviderZeroServerDoesNotPanic` 验证 | 通过（N-01/N-04/N-06 细节） |
| LLM Provider（`:221-271`） | `capability_providers.go:164-235`：payload 复制、`thinking=req.Thinking`→`Gateway.Thinking` 覆盖→`_thinking` bool 最高覆盖并删除（非 bool 也删除，见 `:180-185`）、true 才写 `chat_template_kwargs`、model/stream/stream_options、headers、`aiClient.Do`、非 200 4KB/`upstream %s: %s`/truncate 200、`streamAIReader`、空响应检查、ToolCalls Type/ID/Name/Arguments 与 Usage 映射；`aijob_agent.go:50-95` `aiChatRound` 浅克隆后委托、`aiChatThinkingDefault` nil 安全、响应转回 `aiMessage/ToolCalls/Usage`；`capability_providers_test.go:285-391` 覆盖 fake 替换、`_thinking` 覆盖/删除/克隆/非 bool、502 文案 | 通过（测试缺口见 N-06） |
| MCP Provider（`:273-299`） | `capability_providers.go:237-301`：`newHTTPMCPProvider(s)` cfg nil 空列表、按配置顺序建 `mcpServerEntry{name,client}`、跳过缺项；`ListTools` 首个匹配/schema nil 归一/Annotations 转 DTO；`Call` 查找/原始 `CallTool`；`aitools_mcp.go:53-105`：`initMCPTools` 经 `s.capabilities().MCP()`、缺 name/url 返回原文案、重名 `duplicate name %q`、10s 超时、不可达 warn 跳过、命名/描述/审批保留、`mcpToolExec(serverName,tool)` 经 Provider `Call(ctx.Request().Context(),...)`，成功/失败 map 不变 | 通过（默认 HTTP provider/schema 测试见 N-06） |
| Notify Provider（`:301-341`） | `capability_providers.go:303-319` default provider 调 `s.sendEmailFor`；`aitools.go:2008-2074` `sendEmail` 薄包装构造 scope（含 `UserName`/`AllowWrite`）并调 `sendEmailFor`；`sendEmailFor` 使用 scope.OrgID/UserID/UserName/AllowWrite、保留 userFeatureEnabled/GetUserEmail/allowWrite 收件人及 CC、`user.notify`（含 `UserName`、`"tool."+source`）、`notify.email` 审计、`s.bus==nil` 错误；`execNotifyUser`/`execSendEmail`（`aitools.go:1951,1981`）走 `sendEmailViaCapability`（`capability_providers.go:411-433`），保留入参校验/站内信/审计/返回 note、`errors.Is` 哨兵；`capability_providers_test.go:239-283` 验证 default UserName 事件、fake Notify 请求字段/不触发真实 SMTP | 通过（bus 顺序/覆盖见 N-03/N-06） |
| Store Provider/helpers（`:343-379`） | `capability_providers.go:321-409`：`workspaceStoreProvider.svc()` 每次动态读 `s.workspaces`，nil service 写 no-op、`ListByTask` 吞 `workspace.ErrDisabled` 返回 `(nil,nil)`，非 nil 全字段转 `StoreArtifact`；`convertStoreArtifacts` 转回含 `OrgID/UserID` 的 `[]workspace.Artifact`；`workspace_artifacts.go:17-127` 所有 helper 改 `s==nil`+`s.capabilities().Store()`，`workspaceListByTask` 转回；`capability_providers_test.go:393-443` 验证 disabled/fake/字段；既有 `workspace_artifacts_test.go:306-334` 后置 `srvOn.workspaces` 测试全量通过 | 通过 |
| Server 装配/配置（`:397-452`） | `capability_wiring.go:11-96`：5 默认 Provider、配置 `Resolved()`、`supportedProvider` 校验、`buildCapabilityRegistry` 顺序注册、`capabilities()` `s.caps` 优先/懒构建；`app.go:92-99` `newWithDeps` 字段初始化后构建并 `init capabilities: %w`；`server.go:43-45` `caps` 字段；`config.go:27-58,748-764` `CapabilitiesConfig.Resolved()` + merge、`config_test.go:425-445`；`config.yaml:151-158`；`TestNewWithDepsRejectsUnknownProvider` 验证前缀 | 通过（N-01/N-05 细节） |

### 3. 行为等价 / 安全 / 兼容专项

- **FS 安全**：`pathfs.go` 的 `isHidden`/`resolveUserPath`/`resolveUserPathByOwner`/`resolvePathUnder`/`ensureDirUnder` 均有 `s==nil || s.cfg==nil` 安全默认（`AllowSymlink=false`、无 hidden），非 nil 分支保持原逻辑；`localFSProvider` 复用 `resolvePathUnder`/`fsWriteUnder`/`isHidden`/`readFileWindow`/`s.rag.Search`，未新增路径入口；`&Server{}` 的 `TestLocalFSProviderZeroServerDoesNotPanic` 验证 List/Read/Search 安全错误与 Write 正常落盘；`execWriteFile` 的 RAG/artifact 钩子留在工具层。
- **LLM**：`aiChatRound` 调用方（`aiChatCompletion*`/`aiChatAgentWith`/`execPipelineLLM`/`aiChatOnce`/`aiChatRefine`/`aimemory_extract`/`mail_advice`/`email_format`/`aicompact`/`aipet`/`pet_memory`/`pet_reactor`）行为通过全量测试；主 SSE `handleAIChat`/`streamAIChatRefine` 未改动、非目标声明成立；fake LLM 注入不访问上游（测试 `hits=0`）。
- **MCP/Notify/Store**：审批仍由 `mcpToolNeedsApproval` 与 `cfg.ReadOnly`/annotation 决定；Notify 功能开关/收件人/CC 预授权/审计/事件保持；Store 动态读取兼容后置替换，disabled/no-store 走 Provider nil/no-op。
- **范围**：`git diff --stat` 修改仅在 `CHANGELOG.md`、`config.yaml`、`internal/config/{config.go,config_test.go}`、`internal/server/{aitools.go,aitools_mcp.go,aijob_agent.go,workspace_artifacts.go,pathfs.go,server.go,app.go}`；新增 `internal/capability` 与 `internal/server/capability_*`；无 `go.mod`/前端/路由/旧表/`internal/pipeline`/`internal/events`/`internal/workspace`/`internal/db` 变更；无新迁移，E2E schema 33 不变。注：`fsx.go` 未出现在 diff 中，见 N-05。

---

## 测试证据 / 命令记录

### 独立复跑（只读，测试临时资源由测试清理）

| # | 命令 | 结果 |
|---|---|---|
| 1 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/capability ./internal/server ./internal/config/... ./internal/events/... ./internal/workspace ./internal/db/... ./internal/pipeline/... ./cmd/workbench -count=1` | PASS：capability 0.006s、server 32.199s、config 0.016s、events 0.006s、workspace 0.007s、db 6.626s、pipeline 1.214s、cmd/workbench 0.261s |
| 2 | `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/capability ./internal/server -run 'TestRegistry\|TestFS\|TestLocalFS\|TestMCP\|TestNotify\|TestLLM\|TestStore\|TestCapabilityWiring\|TestNewWithDeps\|TestWorkspaceArtifact' -count=1` | PASS：capability 1.022s、server 11.387s |
| 3 | `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...` / `CGO_ENABLED=1 go vet -tags sqlite_fts5 ./...` | PASS（`BUILD_OK`/`VET_OK`） |
| 4 | `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/server -run 'TestSendEmailCC' -count=1` | **FAIL（既有测试 helper 竞态）**：`aitools_email_test.go:34` 写 vs `:37/:64` 读；`sendEmailFor` 经 `defaultNotifyProvider`→`sendEmailViaCapability` 发布事件触发既有 `captureNotify` 无锁切片；测试文件未在 S4 diff 中修改，确认非 S4 引入 |
| 5 | 临时二进制启动烟测（`DEL-154` #4） | 未由 Reviewer 独立复跑；仅记录报告声称 `/` 200、`/api/userinfo` 401、schema=33；不伪造结果 |

### T1~T8 兑现与覆盖

| ID | 结论 | 实际证据/缺口 |
|---|---|---|
| T1 | **兑现** | `registry_test.go:30-78`：注册/查找、重复/未知/错误实现/空 provider 名/typed-nil、零值懒初始化、并发读取；`-race` 通过。`Provider`/`ErrNotRegistered` 语义仍按实现 `(string,bool)`。 |
| T2 | **主路径兑现，部分断言缺口** | `capability_providers_test.go:54-166` 覆盖默认 FS list/read/write/search、offset 越界 size、fake FS 四工具与不写真实磁盘、`&Server{}` List/Read/Search 不 panic + Write 本地 root；现有 `aitools_test.go` 覆盖 write 创建父目录/readFileWindow；**缺口**：fake FS 返回 `*FSError` 的 map 映射、`topK` 合法/缺省/越界、Read binary/权限失败模拟、Write 空 root/超大/`invalid root` 精确断言、Search query 空与 rag==nil 顺序未在新增测试显式覆盖。 |
| T3 | **部分兑现** | `capability_providers_test.go:188-227`：fake MCP `initMCPTools` 命名/描述/readOnly 审批/Call 返回、缺 name/url、重名；但未测默认 `httpMCPProvider` 真实 HTTP/ schema nil 归一/不可达跳过/`unknown mcp server` 错误分支；现有 `aitools_mcp_test.go` 覆盖命名/审批/静态合并，未测 Provider HTTP。 |
| T4 | **主路径兑现，部分缺口** | `capability_providers_test.go:239-283`：默认 Notify 事件 UserName、fake Notify 请求 UserName/AllowWrite/Source/CC/返回；既有 `aitools_email_test.go` 覆盖 CC/拒绝整封/功能关闭、`aitools_notify_test.go` 覆盖 notify_user 站内信/审计。**缺口**：`s.bus==nil` 直接 Provider/Send 返回 `event bus not available` 的新增断言、fake Notify 的 `notify_user` 路径/站内信审计断言；既有 `TestSendEmailCC*` `-race` 竞态未修（既有测试 helper，非 S4）。 |
| T5 | **部分兑现** | `capability_providers_test.go:285-391`：fake LLM 替换、`_thinking` 优先级/删除/调用方 map 不变/非 bool 删除、502 错误文本；`aijob_agent_test.go`/`pipeline_condition_test.go` 等既有 stub 网关回归。**缺口**：headers（Authorization/Accept/X-Model-Request-Id）、空响应 `unexpected upstream response`、ToolCalls `Type`/Usage 映射、gateway `Thinking` 覆盖显式断言、`aiChatCompletion*` 等所有调用方中至少某些直接覆盖未新增。 |
| T6 | **基本兑现** | `capability_providers_test.go:393-443`：`srv.workspaces=nil` no-op、fake Store 注入（含 disabled 状态）、ListByTask 字段（ID/Path/Version/OrgID/UserID）；既有 `workspace_artifacts_test.go` S3 测试全量通过，动态后置替换生效。**小缺口**：未直接断言 `workspaceListByTask` 转换 `Kind/CreatedAt/UpdatedAt` 等其余字段（OrgID/UserID 已断言）。 |
| T7 | **部分兑现** | `capability_providers_test.go:445-478`：默认 5 Provider、`&Server{}` 懒 Registry、直接 `buildCapabilityRegistry` 非法 provider、`newWithDeps` `init capabilities:` 前缀；`config_test.go` `Resolved`/merge。**缺口**：未测 `NewFromApp` 错误前缀、`newWithDeps` 成功装配的显式断言（现有 helper覆盖）、`&Server{}` 下 FS List 错误（新增测试只在 `TestLocalFSProviderZeroServerDoesNotPanic` 测 provider 直接调用）、`capabilities()` 对 `&Server{cfg: invalid}` 的行为（见 N-01）。 |
| T8 | **复跑兑现，既有 -race 例外** | 用户命令 #1/#2/#3 独立 PASS；无新迁移/E2E schema 33 未变；`TestSendEmailCC -race` 既有竞态复现并确认非 S4；临时二进制烟测仅报告未独立复跑。 |

---

## 范围核对

- **文件边界**：新增 `internal/capability/{capability.go,registry.go,registry_test.go}`、`internal/server/{capability_providers.go,capability_wiring.go,capability_providers_test.go}`；修改 `internal/server/{aitools.go,aitools_mcp.go,aijob_agent.go,workspace_artifacts.go,pathfs.go,server.go,app.go}`、`internal/config/{config.go,config_test.go}`、`config.yaml`、`CHANGELOG.md`。`git status --short` 无其他源码/测试（除新建测试）/前端/路由/旧表/`go.mod` 改动；`internal/pipeline`、`internal/events`、`internal/workspace`、`internal/db`、`internal/mcpclient` 未改；无新迁移，E2E schema 保持 33。
- **与设计 V2 边界差异**：V2 `§5.3:450` 列 `pathfs.go` 与 `fsx.go` 修改，实际只改 `pathfs.go`（`fsx.go` 通过调用 `ensureDirUnder` 已受覆盖，无直接 `s.cfg` 访问；`CHANGELOG` 仍写“pathfs.go/fsx.go”）；`config.go` 使用 `Resolved()` 而 V2 `:426` 写 `ResolvedCapabilities()`（实现/测试统一使用 `Resolved()`）；`MANIFEST.md` 顶部仍 `Manifest Version：V1` 且门禁区有重复“实施/测试/实施审查”行；均属 NON-BLOCKING 文档/治理差异（N-05）。
- **未改动行为/安全**：主 SSE `handleAIChat`/`streamAIChatRefine` 未迁移；`web` 无 Provider；审批/Profile/tool schema/工具名未改；`pathfs.go` 非 nil 逻辑保持不变；`sendEmail` 权限/审计/事件语义保留；无新增 DB/路由/前端/依赖。

---

## 发现清单

### BLOCKING

- **无**。未发现导致功能错误、权限/安全边界回归、迁移/schema 错误或现有核心测试失败的 S4 缺陷。

### NON-BLOCKING

#### N-01 — `Server.capabilities()` 对字面量 Server + 非法配置返回空 Registry，与 V2 的“忽略配置、使用默认”不一致

- **证据**：`internal/server/capability_wiring.go:87-95`：`s.caps==nil` 时调用 `buildCapabilityRegistry(s)`，若返回 `err != nil` 则 `return capability.NewRegistry()`（空 Registry，无任何 Provider）。设计 V2 `§5.1:409-411` 说“否则按默认名构建临时 Registry（忽略配置），所有 Provider 构造器 guard...”；`buildCapabilityRegistry` 在 `s.cfg.Capabilities.FS="nope"` 时会返回错误（`capability_providers.go:52-65`），所以 `(&Server{cfg: invalidCfg}).capabilities()` 得到空 Registry，而非默认 5 Provider；生产路径 `newWithDeps` 会先返回 `init capabilities:` 不会进入此分支，但测试/字面量 Server 路径与设计声明不符。`TestCapabilityWiringDefaultsAndErrors:456-460` 只测试 `&Server{}`（cfg nil），未覆盖非法 cfg 字面量。
- **建议**：`capabilities()` 懒构建失败时回退到“默认名”构建（忽略 cfg.Capabilities），或明确设计/测试此场景返回空并让消费者报 `capability not available`；补 `&Server{cfg: invalid}` 测试。

#### N-02 — `localFSProvider` 未对 `p.s == nil` 做防御（nil `*Server` 懒 Registry 的边界）

- **证据**：`capability_providers.go:35-45,66-75,113-115` 的 `List`/`Read`/`Write` 直接调用 `p.s.resolvePathUnder`/`p.s.fsWriteUnder`，无 `p.s==nil` 检查；`buildCapabilityRegistry(nil)` 会构造 `&localFSProvider{s:nil}`（`capability_wiring.go:53-70`），`(&Server)(nil).capabilities()` 可返回该 Registry；`&Server{}`（非 nil）测试已覆盖，但 nil Server 字面量/方法调用会 panic。设计 V2 `§5.1:411` 声称各默认 Provider 构造器 guard `s==nil`。
- **建议**：`localFSProvider` 构造时对 nil s 使用安全错误/provider，或 List/Read/Write 入口 `if p.s == nil` 返回 `invalid_path`/`write_failed`；补 nil `*Server` 测试，或明确不支持 nil 接收者。

#### N-03 — `sendEmailFor` 对 `db==nil`/`bus==nil` 检查顺序与设计 V2 不一致

- **证据**：`aitools.go:2021-2027` 先 `if s.db == nil` 返回 `"database not available"`，再 `if s.bus == nil` 返回 `"event bus not available"`；V2 `§4.3:331` 写“入口先判断 `if s.bus == nil`”。工具层 `execNotifyUser`/`execSendEmail` 先检查 `s.bus`（`aitools.go:1963-1965,1968-1970`），默认路径不受影响；但直接调用 Provider/Send 且 db、bus 均 nil 时错误文本与设计不同。
- **建议**：按 V2 将 bus 检查置于 db 之前（或在设计中改为 db 优先），并补直接调用 `Notify.Send` 在 bus nil（db 非 nil/nil）两种错误断言。

#### N-04 — `execSearchFiles` 为构造 `FSScope.RootAbs` 调用 `s.userRoot(ctx)` 产生额外目录创建副作用

- **证据**：`aitools.go:929-941` 每次 `execSearchFiles` 调 `s.userRoot(ctx)`（`pathfs.go:65-74` 内 `os.MkdirAll(root,0755)`）以填 `FSScope.RootAbs`；`localFSProvider.Search`（`capability_providers.go:137-161`）实际只用 `scope.OrgID/UserID` 与 `s.rag`，不使用 RootAbs。旧实现 `execSearchFiles` 在 `s.rag==nil` 或 query 为空时直接返回错误、不会先调用 `userRoot`；新实现在 rag 关闭/query 无效时也会先创建用户根目录；`&Server{}` 字面量下若 ctx 有名称还会拼出非绝对相对路径。
- **建议**：Search 的 scope 不需要 RootAbs（或仅在需要时取），工具可传 `FSScope{OrgID,UserID}` 给 Search；若保留设计约束则在 `localFSProvider.Search` 明确忽略 RootAbs 并接受该副作用，补 `&Server{}`/不存在根目录的 Search 测试。

#### N-05 — 文档/命名/治理一致性（非阻断）

- **证据**：
  - `internal/config/config.go:42-43` 方法名 `Resolved()`，V2 设计 `§5.2:426` 写 `ResolvedCapabilities()`；实现/测试内部使用 `Resolved()`，属内部 API 命名偏差。
  - V2 `§5.3:450` 与 `CHANGELOG.md` 写 `pathfs.go`/`fsx.go` 均增加 cfg nil guard；实际 `git diff` 只有 `pathfs.go`，`fsx.go` 未改（经 `fsWriteUnder`→`pathfs.ensureDirUnder` 已满足安全，但文档应准确列明仅 `pathfs.go` 修改）。
  - `MANIFEST.md` V3 首屏称 V3，但元数据行 `Manifest Version：V1`（`:18`）未更新；门禁表 `:44-49` 存在重复“实施/测试”“实施审查”行且状态混杂（`详细设计`/`设计审查`旧描述）；`DEL-155` 仍 NOT_CREATED（治理维护项）。
- **建议**：同步设计/CHANGELOG/Manifest 文案，将 `Resolved()` 与设计命名统一或更新 V2 文档，准确记录 `fsx.go` 未修改的事实。

#### N-06 — 测试覆盖仍有关键补强项（T2~T7）

- **证据**：见上节 T1~T8 逐项缺口：
  - T2：`capability_providers_test.go:54-166` 未覆盖 fake FS 返回 `*FSError` 的 map 映射、`summarize` 的 topK 1..10/越界、binary/权限失败/Write 空 root/超大/`invalid root` 精确断言；`TestLocalFSProviderZeroServerDoesNotPanic:144-166` 只测 provider 直接调用，未覆盖工具层 `execListDir/Read/Write/Search` 在 `&Server{}`/cfg nil（现有 T7 只测 capabilities）。
  - T3：未用真实 HTTP test server 测 `httpMCPProvider` schema nil 归一/不可达跳过/`unknown mcp server`/`Call` 错误；`TestMCPCapabilityReplaceAndValidation:218-226` 只测校验字符串。
  - T4：`TestNotifyCapabilityReplaceAndDefaultUserName` 未测 `s.bus==nil` Provider 直接返回、fake Notify 的 `notify_user` 路径、完整 `notify_user` 站内信/审计断言（现有 `aitools_notify_test` 覆盖默认，但非 fake；`TestSendEmailCC*` 既有 `-race` 竞态未修，见下）。
  - T5：`TestLLMCapabilityReplace`/`TestLLMProviderThinkingPrecedence`/`TestLLMProviderErrorText` 未显式断言请求 headers、空响应 `unexpected upstream response`、ToolCalls `Type`/Usage 映射、gateway `Thinking` 覆盖；`TestLLMCapabilityReplace` 只断言 fake payload 含 `_thinking`，未直接断言 `aiChatRound` 对调用方 map 未变（后者在 ThinkingPrecedence 有）。
  - T6：`TestStoreCapabilityReplaceAndDisabled` 验证 ID/Path/Version/OrgID/UserID，未验证 `Kind/SHA256/ProducedBy/ExecutionID/StepID/SizeBytes/CreatedAt/UpdatedAt` 全部转换字段。
  - T7：未测 `NewFromApp` 路径的 `init capabilities:` 前缀、`&Server{cfg: invalid}` 的 `capabilities()` 行为；`config_test` 未覆盖 `config.yaml` 实际 Load（若已有 config 测试可保持）。
  - **既有 `TestSendEmailCC` `-race`**：独立复现（`aitools_email_test.go:34/37,64/68/71`；测试文件未在 S4 修改清单），是 `captureNotify` 异步回调写切片无同步的既有测试竞态；用户指定 `-race` 过滤命令不包含该测试所以 PASS；全量 `-race ./internal/server` 会因此失败。应在单独变更/测试修复中加锁或通道，避免误归因 S4。
- **建议**：按上列补测试断言（尤其 `Notify bus nil`、FS `FSError`/topK、LLM headers/empty/Usage/Type/gateway override、MCP HTTP/schema、Store 全字段、`NewFromApp` 错误前缀、`&Server{}` 工具层 FS），并修复既有 `captureNotify` 竞态（不属于 S4 功能缺陷，需在测试报告明确保留）。

---

## 核对通过项汇总

1. **Registry/capability**：`capability.go:16-216` 6 能力接口/DTO/`FSError`/`StoreArtifact` 含 OrgID/UserID；`registry.go:11-185` typed-nil、未知/重复/非法校验、零值懒初始化、`Provider/Infos` 排序、RLock 并发；`registry_test.go:30-78` 覆盖且 `-race` PASS。
2. **FS**：`capability_providers.go:24-162` 与 `aitools.go:841-957,2199-2224` 的行为/错误/path/窗口/rune/offset size/rag 先于 query/`aiToolRunCtx`/500 rune/fake 隔离与设计 V2 对齐；`pathfs.go` cfg nil guard 已覆盖 `isHidden`/`resolveUserPath`/`resolveUserPathByOwner`/`resolvePathUnder`/`ensureDirUnder`，非 nil 行为不变；`fsx.go` 通过 `ensureDirUnder` 无需改动（N-05 文档）。
3. **LLM**：`capability_providers.go:164-235` 与 `aijob_agent.go:50-95` 的 `_thinking` 最高优先级、非 bool 删除、浅克隆、gateway/global/`_thinking` 顺序、chat_template_kwargs、model/stream/stream_options、headers、非 200/空响应、ToolCalls Type/Usage、fake 隔离、调用方兼容均已核对；主 SSE 未迁移。
4. **MCP**：`capability_providers.go:237-301` 有序 clients、schema 归一、Annotations/`Call`；`aitools_mcp.go:53-105` 缺 name/url 原错误、重名 `duplicate name`、10s 超时、不可达跳过、命名/描述/审批/`mcpToolExec` 通过 Provider、成功/错误 map 不变。
5. **Notify**：`capability_providers.go:303-319,411-433` + `aitools.go:1935-2074` 保留 `UserName`/`AllowWrite`/CC 预授权/审计/`user.notify`/`bus==nil`、capability 哨兵别名、工具 note/返回字段/站内信审计；`TestNotifyCapabilityReplaceAndDefaultUserName` 验证事件 UserName 与 fake 调用。
6. **Store**：`capability_providers.go:321-409` 动态读取 `s.workspaces`、nil no-op、`ErrDisabled` 归一、全字段转换；`workspace_artifacts.go:17-127` helpers 改判 Store Provider，`workspaceListByTask` 转回 `[]workspace.Artifact`；现有 S3 测试与新增 fake/disabled 测试通过。
7. **配置/装配/范围**：`capability_wiring.go:11-96` 默认/显式/非法 provider、`app.go:92-99` `init capabilities:` 前缀、`capabilities()` 懒构建；`config.go:27-58,748-764`、`config_test.go:425-445`、`config.yaml:151-158`；无新迁移/路由/前端/依赖/旧表/`internal/pipeline`/`internal/events` 改动；独立全量测试、`-race` 过滤测试、build、vet 均 PASS。

---

## 结论与验收建议

- **整体结论**：**CONDITIONAL PASS**（**0 个 BLOCKING**；N-01~N-06 为非阻断条件）。
  - 实现主体与设计 V2/N-01~N-07 一致，核心 FS/LLM/MCP/Notify/Store seam、Registry、调用点迁移、配置与装配均通过静态核对和指定测试/构建/vet；未发现功能/安全/兼容阻断。
  - 剩余为边界防御/行为细节与测试证据补强（N-01~N-06）；既有 `TestSendEmailCC -race` 竞态已确认来自既有 `captureNotify` 测试 helper（非 S4 引入），但应在测试报告中保留并单独修复/跟踪。
- **是否可进入验收**：**可进入验收（CONDITIONAL PASS，附非阻断条件）**。建议验收前/实施后补 N-01~N-06（尤其 `capabilities()` 非法 cfg 字面量回退、`localFSProvider` nil Server guard、`sendEmailFor` bus/db 顺序、`execSearchFiles` 去掉不必要 `userRoot`、补齐 T2~T7 断言、同步 `Resolved`/`fsx.go`/Manifest 文档），并单独修复既有 `captureNotify` race；这些不影响当前 S4 主体接受性。**本审查结论不代表用户验收、提交/实施授权**。
- **声明**：本次仅静态审查与只读测试/构建命令（测试临时目录/SQLite 由 Go 测试管理），未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件 `IMPLEMENTATION_REVIEW_CAPABILITY_SEAMS.md`。`DEL-155` 在 `MANIFEST.md` 中仍为 `NOT_CREATED`，由 Maintainer 后续按治理流程更新（本次未修改）。
