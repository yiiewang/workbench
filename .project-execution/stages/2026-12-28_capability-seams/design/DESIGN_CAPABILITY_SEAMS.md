# Capability 首批 seam（P1-S4）详细设计 V2

## 首屏摘要（面向人）

- **一句话结论**：新增 `internal/capability`（Registry + fs/llm/mcp/notify/store/web 接口，零内部依赖），把现有实现包装为可注册的默认 Provider；工具与调用点改为从 Registry 取能力，行为、配置默认值与现有接口参数完全等价。
- **当前状态**：详细设计 V2（`DEL-149` V2），按第 1 轮独立设计审查 `DEL-150`（FAIL：B-01~B-05 + N-01~N-07）修订；**待第 2 轮独立复审；未改源码**。
- **需要你做什么**：无需操作（灵活模式）；阶段内审查/修订/实施/测试由 Maintainer 自主推进，提交/推送前汇报。
- **关键要点**：
  1. 只新增 `internal/capability` 与 `internal/server/capability_*.go`；修改少量既有 server/config 文件（含 `pathfs.go`/`fsx.go` 的 `cfg==nil` 安全默认）；**不新增迁移/路由/前端/依赖**，E2E schema 摘要不变；
  2. 首批真实消费者：FS（4 个文件工具）、MCP（`initMCPTools`/`mcpToolExec`）、Notify（`notify_user`/`send_email` 的投递核心）、Store（S3 helpers，动态读取 `s.workspaces`）、LLM（`aiChatRound` 及所有非主 SSE 调用方）；
  3. 明确边界：**LLM 主对话 SSE 路径**（`handleAIChat` 上游请求 / `streamAIChatRefine`）与 **`web` 消费者**在 S4 不迁移，留待 S5 AgentRuntime；S4 是 P1 的 Capability 子集，不等同 P1 全部验收；
  4. 配置新增可选 `capabilities:{fs,llm,mcp,notify,store}`（web 预留），缺省内置；未知 provider 名启动前报错（显式配置才触发）；
  5. 所有 Registry 替换通过单测（fake Provider 注入 `Server.caps`）验证；原有工具/影子/审批/通知/配置测试全部继续通过。

> 文档类型：`DESIGN`
> Deliverable ID：`DEL-149`（V2）
> Stage：`2026-12-28_capability-seams` / Task ID：`TASK-001`
> 日期：2026-12-28
> 状态声明：**设计待复审；未改代码。**
> 变更记录：V1（2026-12-28）初版；V2（2026-12-28，按 `DEL-150` 关闭 B-01~B-05 并处理 N-01~N-07）：Notify 增加 `UserName` 与 capability 哨兵、去除错误 `IsJob`、补 `s.bus` nil 约束；FS 将 `pathfs.go`/`fsx.go` 的 cfg nil 安全默认纳入边界，完整化 List/Read/Write/Search 上下文/错误/输出契约；Store 改动态读取 `s.workspaces` 并明确 helper 判定/返回类型；LLM 明确 `_thinking` 最高优先级与 payload 克隆/`Type` 映射；MCP 明确重名拒绝；补测试断言与范围声明。

---

## 1. 目标与非目标

### 1.1 目标

1. 新增 `internal/capability`：`Registry`、6 个能力接口（`FS`/`LLM`/`MCP`/`Notify`/`Store`/`Web`）、请求/响应 DTO、错误哨兵、能力信息查询；包内零内部依赖（仅标准库）。
2. 新增默认 Provider 适配器（`internal/server/capability_providers.go`，实现放 server 以复用既有安全/权限/审计逻辑），包装现有实现：
   - `fs/local`：既有 `resolvePathUnder`/`isHidden`/`fsWriteUnder`/`rag.Search`/`readFileWindow` 语义；
   - `llm/openai_compat`：既有 `aiChatRound` 的上游 HTTP + `streamAIReader` 聚合（含 `_thinking` 覆盖、headers、错误文案）；
   - `mcp/http`：既有 `mcpclient`（`ListTools`/`CallTool`）；
   - `notify/default`：既有 `sendEmail` 的权限/审计/事件发布逻辑；
   - `store/workspace`：既有 `workspace.Service` 的写/移动/删除/任务引用/查询方法（调用时动态读取 `s.workspaces`）；
3. `newWithDeps` 构造并按配置注册默认 Provider 到 `Server.caps`；`New`/`NewAssembleOnly`/`NewFromApp` 自动装配；`&Server{}` 字面量路径通过 `s.capabilities()` 懒构建默认 Registry，安全默认不 panic。
4. 迁移真实调用点：fs 工具、MCP 工具桥接、notify 发送工具、S3 workspace helpers、`aiChatRound`；Provider 可替换（单测注入 fake 验证）。
5. 新增 `capabilities.*` 配置（缺省值等价内置）；`config.yaml` 段；`CHANGELOG.md`；测试与文档。

### 1.2 非目标（S4 不做）

- 不新增数据库表/迁移（`capabilities`/`providers` 表延后）；不新增 HTTP API/前端/路由；
- 不改变工具名、工具 JSON Schema、审批规则（`NeedApproval`/`allowWrite`/`grant`）、Profile、审计日志字段；
- 不迁移 LLM 主对话 SSE 请求路径（`handleAIChat` 直接构造上游请求、`forwardAIStream` 输出、`streamAIChatRefine` 直接请求）——S5 `AgentRuntime` 统一迁移；`aiChatRound`/`aiChatCompletion*` 覆盖的非主 SSE 调用方在本阶段迁移；
- `web` 仅定义接口与 Registry 槽位，不注册默认 Provider、不改变 `web_search`（仍是 MCP 工具别名）；S5 再接 Provider/消费者；
- 不引入 `runtime` capability、`internal/agent`、`internal/runtime`（S5）；**S4 仅 Capability 首批 seam，不满足 P1 全量入口/AgentRuntime 验收**；
- 不做运行期插件/热插拔、多实例 provider（`web` 槽位除外）、Provider 健康检查、Provider 级配置 DTO 仓库化（S9）；
- 不改 `internal/pipeline`、`internal/events`、`internal/workspace`、`internal/db`、`internal/mcpclient`、`go.mod`、旧表结构；
- 不改变文件磁盘布局/沙箱/权限边界，不改变 `sendEmail` 的收件人/抄送授权、审计、`user.notify` 事件与邮件问候语语义。

## 2. 现状证据（改造点）

| 现状 | 证据 | S4 处理 |
|---|---|---|
| 工具执行器静态表 `aiTools []aiTool`，`Exec func(*Server, iris.Context, map[string]any) any`；`execAITool` 经 `toolCatalog()` 查找并执行，结果统一 `aiToolMaxResult` 降级 | `internal/server/aitools.go`、`tool_registry.go` | 表结构与调度不变；fs/notify 工具执行器内部调用 `s.capabilities()` 对应能力；输出 map 与错误文案不变 |
| fs 工具行为：`list_dir` 输出 `path` 为入参原值（空→`/`）、目录无 `size`、跳过 hidden；`read_file` 先校验 `path is required`、`resolveUserPathSafe`、`file not found`/目录/offset 越界(带 size)/`read file failed`/二进制 NUL 判/12KB 窗口+尾部 rune；`write_file` 经 `fsWriteUnder`（`path is required`/`body too large`/`invalid file name`/`invalid path`/`write file failed`）；`search_files` 先 `s.rag==nil` 再校验 query，使用 `aiToolRunCtx(ctx)`，片段 500 rune 截断 | `aitools.go`（`execListDir`/`execReadFile`/`execWriteFile`/`execSearchFiles`）、`fsx.go`、`pathfs.go` | FS Provider 完整承载路径安全/读写/搜索与校验顺序；工具只做结果 map 格式化与错误映射；默认 Provider 复用现有 helper（新增 `cfg==nil` 守卫） |
| `pathfs.go`/`fsx.go` 的 `isHidden`/`resolvePathUnder`/`ensureDirUnder` 直接解引用 `s.cfg` | `pathfs.go:50-59,159-179,194-245`、`fsx.go:36-80` | **纳入修改边界**：`cfg==nil` 时安全默认（`AllowSymlink=false`、无 hidden）；非 nil 行为不变 |
| MCP 启动时 `initMCPTools` 逐个 `mcpclient.New(...).ListTools`，生成 `aiTool`（`mcp_<server>_<tool>`、`NeedApproval` 由 read_only/readOnlyHint 决定）；调用 `mcpToolExec` 执行 `c.CallTool` | `aitools_mcp.go` | `MCP` Provider 持有按配置顺序构建的 `{name, client}` 列表；`initMCPTools`/`mcpToolExec` 经 Provider；命名/审批/结果不变；配置重名明确拒绝 |
| 通知：`execNotifyUser` 写站内信+审计后调 `sendEmail`；`execSendEmail` 校验参数后调 `sendEmail`；`sendEmail` 使用 `currentUserName(ctx)` 填 `UserNotifyEvent.UserName`（邮件问候语 `{{.UserName}}，你好！`），负责功能开关、邮箱、`user.notify` 发布、`notify.email` 审计、CC 预授权 | `aitools.go:1962-2102`、`notify/email_letter.go:48`、`schedule/jobs.go:39` | `Notify` Provider 包装抽取的 `sendEmailFor`；`NotifyScope` 带 `UserName`、`AllowWrite`；`s.bus` nil 前置返回错误；哨兵移到 capability 包 |
| LLM：`aiChatRound` 顺序为全局 `s.cfg.AI.Chat.Thinking` → `gw.Thinking` 覆盖 → `payload["_thinking"]` **最高优先级覆盖并删除**；随后设 `chat_template_kwargs`/model/stream/stream_options/headers；`aicompact`/`aimemory_extract`/`pet_memory`/`aipet` 依赖 `_thinking:false` 强制关闭思考 | `aijob_agent.go:50-95`、`aicompact.go:138-148` 等 | LLM Provider 原样承载全部顺序；`aiChatRound` 克隆 payload 后委托 Provider，调用方 map 不被修改（wire 等价） |
| S3 埋点通过 `s.workspaces`；现有测试在 `New` 之后替换 `srvOn.workspaces = workspace.NewService(failingStore, ...)`；helpers 先判 `s.workspaces == nil` | `workspace_artifacts.go`、`workspace_artifacts_test.go:306-334` | Store Provider 动态读取 `s.workspaces`；helpers 改判 Provider 是否存在；nil Service no-op；`workspaceListByTask` 转换回 `[]workspace.Artifact` |
| Server 统一装配 `newWithDeps(appDeps)`；`Server` 有 `execEvents`、`workspaces` 字段 | `internal/server/app.go`、`server.go` | 新增 `caps *capability.Registry`；`newWithDeps` 注册默认 Provider；`capabilities()` nil-safe |
| 配置结构 `Config` 已有 `execution_log`/`workspace_artifacts` 开关；`config.yaml` 集中配置 | `internal/config/config.go`、`config.yaml` | 新增 `CapabilitiesConfig` + merge + `config.yaml` 段 |

## 3. 架构原则

1. **接口在 `internal/capability`，实现在 `internal/server`**：`capability` 只依赖标准库，DTO 不出现 `iris`/`db`/`config` 类型；默认适配器在 server 复用现有安全/权限/审计实现，避免复制逻辑造成行为漂移。
2. **可替换性边界**：消费者只依赖 capability 接口；替换通过在 `Server.caps` 注入实现同接口的 Provider 完成（单测 fake 或后续外部实现）。默认 Provider 仍依赖 server 内部 helper（`s.rag`/`s.cfg`/`s.bus`/`s.workspaces`/`aiClient`/`normalizeAIEndpoint`），因此 S4 的“可替换”是**行为/消费入口可替换**，不宣称外部独立包零 server 依赖即可实现。
3. **单实例 Provider**：每个能力名在 Registry 中最多一个 Provider；启动阶段注册，之后只读；不做运行期热替换（S9）。
4. **行为等价优先**：只改调用入口；安全边界（`resolvePathUnder`/`AllowSymlink`/hidden）、校验顺序、错误文案、输出字段、审批/授权、审计/事件、超时/取消语义保持不变。
5. **nil-safe**：`Server.caps == nil` 时 `s.capabilities()` 返回按默认构建的临时 Registry（仅兼容/测试，不持有持久资源）；各默认 Provider 构造器对 `s==nil`/`s.cfg==nil`/`s.workspaces==nil` guard。

## 4. `internal/capability` 设计

### 4.1 类型与错误

```go
package capability

var (
    ErrUnknownCapability = errors.New("capability: unknown capability")
    ErrDuplicateProvider = errors.New("capability: provider already registered")
    ErrInvalidProvider   = errors.New("capability: invalid provider implementation")
    ErrNotRegistered     = errors.New("capability: not registered")

    // Notify 语义哨兵（默认 Provider 与 fake 都应返回；工具按 errors.Is 分支）
    ErrNotifyEmailDisabled = errors.New("任务邮件提醒未开启")
    ErrNotifyNoUserEmail   = errors.New("当前用户未配置邮箱，无法发送邮件")
)

const (
    NameFS     = "fs"
    NameLLM    = "llm"
    NameMCP    = "mcp"
    NameNotify = "notify"
    NameStore  = "store"
    NameWeb    = "web"
)

type Info struct {
    Capability string `json:"capability"`
    Provider   string `json:"provider"`
}
```

- server 侧原有 `errTaskEmailDisabled`/`errNoUserEmail` 改为引用 capability 同名哨兵（变量别名），既有 `errors.Is` 行为与测试不变。

### 4.2 Registry

```go
type Registry struct {
    mu        sync.RWMutex
    providers map[string]registered
}

type registered struct {
    name string
    impl any
}

func NewRegistry() *Registry
func (r *Registry) Register(capName, providerName string, impl any) error
func (r *Registry) Provider(capName string) (string, bool)
func (r *Registry) Infos() []Info
func (r *Registry) FS() FS
func (r *Registry) LLM() LLM
func (r *Registry) MCP() MCP
func (r *Registry) Notify() Notify
func (r *Registry) Store() Store
func (r *Registry) Web() Web
```

- `Register` 校验：`capName` 已知；`providerName` 非空；`impl` 非 nil 且**非 typed nil**（`reflect.ValueOf(impl)` 为指针/接口等且 `IsNil()` 时返回 `ErrInvalidProvider`）；按 capName 类型断言对应接口（不匹配 `ErrInvalidProvider`）；重复 `ErrDuplicateProvider`。
- 零值 `Registry{}` 不支持写（`Register` 返回错误/或方法要求 `NewRegistry`；实现时 `Register` 懒初始化 map 并在文档注明推荐 `NewRegistry`；读取零值安全返回 nil）。
- 读取加 `RLock`；未注册返回 nil（`ErrNotRegistered` 仅用于 `Provider(name)` 等需要显式报错的场景，getter 不返回错误）。
- 无 `Close`（内置 Provider 无自有资源；S9 再引入可逆注册/关闭）。

### 4.3 能力接口

#### FS（`fs/local`）

```go
type FS interface {
    Name() string
    List(ctx context.Context, scope FSScope, path string) (FSListResult, *FSError)
    Read(ctx context.Context, scope FSScope, path string, offset int64, limit int) (FSReadResult, *FSError)
    Write(ctx context.Context, scope FSScope, path, content string, maxBytes int) (FSWriteResult, *FSError)
    Search(ctx context.Context, scope FSScope, query string, topK int) (FSSearchResult, *FSError)
}

type FSScope struct {
    OrgID, UserID int64
    RootAbs       string // 当前用户根（s.userRoot(ctx) 解析结果）；空 = 无效，Provider 返回 invalid path/相应错误
}

type FSError struct {
    Code    string // "path_required" | "invalid_path" | "not_found" | "is_dir" | "offset_beyond" | "read_failed" | "binary" | "read_dir_failed" | "too_large" | "invalid_name" | "write_failed" | "rag_disabled" | "query_required" | "search_failed"
    Message string // 既有工具输出文案（精确一致）
    Size    int64  // offset_beyond 用
}
func (e *FSError) Error() string { return e.Message }

type FSEntry struct {
    Name  string
    IsDir bool
    Size  int64 // 仅 IsDir=false 有效；工具对目录不输出 size
}
type FSListResult struct {
    Path    string    // 与 execListDir 输出一致：空输入归 "/"，否则为入参原值
    Entries []FSEntry
}
type FSReadResult struct {
    Path    string // resolvePathUnder 返回的 cleanRel（带前导 "/"）
    Size    int64
    Offset  int64
    Content string
    HasMore bool
    Next    int64
}
type FSWriteResult struct {
    Path        string // fsWriteUnder 返回的 cleanRel（带前导 "/"）
    Bytes       int
    Overwritten bool
}
type FSHit struct {
    Path      string
    StartLine int
    Content   string
}
type FSSearchResult struct {
    Hits []FSHit
}
```

- 默认 `local` Provider 绑定 `*Server`：
  - **路径/配置安全**：`List`/`Read` 用 `s.resolvePathUnder(scope.RootAbs, path)`；`Write` 用 `s.fsWriteUnder(scope.RootAbs, path, content, maxBytes)`；`isHidden` 跳过；`pathfs.go`/`fsx.go` 增加 `s.cfg == nil` 守卫（`AllowSymlink=false`、无 hidden），非 nil 行为逐行不变。
  - `List`：`path` 空白 → `/`；`resolvePathUnder` 失败 → `FSError{Code:"invalid_path", Message:"invalid path"}`（RootAbs 空同样）；`os.ReadDir` 失败 → `invalid_path`/`read_dir_failed` 按现有文案 `"read dir failed: "+err`；`Result.Path` 保持工具入参规则（空→`/`，否则原值）；隐藏条目跳过；目录 `IsDir=true`（Size 不输出），文件输出 size。
  - `Read`：
    1. `strings.TrimSpace(path)==""` → `"path is required"`（`path_required`）；
    2. `resolvePathUnder` 失败 → `"invalid path"`；
    3. `os.Stat` 失败 → `"file not found"`；目录 → `"path is a directory, use list_dir instead"`；
    4. `offset > size` → `FSError{Code:"offset_beyond", Message:"offset beyond file size", Size:size}`；
    5. `limit` 上限 `aiReadFileMaxBytes`（12KB，入参更小则取入参；剩余不足取剩余）；
    6. `os.Open` 失败 → `"read file failed"`；前 512 字节含 NUL → `"binary file not supported"`；`readFileWindow`（尾部 rune 裁剪）+ `HasMore/Next`。
  - `Write`：直接调用 `s.fsWriteUnder`，错误字符串按既有原文映射 `FSError`（`path is required`/`content too large (max %dKB)`/`invalid file name`/`invalid path`/`prepare user root failed: ...`/`write file failed: ...`，后两者归 `write_failed` 但 Message 原样）；成功返回 `fsWriteUnder` 结果（Path 带前导 `/`）。Provider 不读 `s.rag`/不写 workspace 钩子（这些留在工具，见下）。
  - `Search`（**校验顺序移入 Provider 以保持等价**）：
    1. `s.rag == nil` → `FSError{Code:"rag_disabled", Message:"RAG not enabled (ai.embedding not configured)"}`；
    2. `strings.TrimSpace(query)==""` → `FSError{Code:"query_required", Message:"query is required"}`；
    3. `topK` 归一（默认 5，1..10 才生效，出界用默认/忽略：与现有“仅 1<=v<=10 覆盖”一致）；
    4. 用调用方传入的 `ctx`（工具传 `aiToolRunCtx(ctx)`）调用 `s.rag.Search(ctx, scope.OrgID, scope.UserID, query, topK)`；错误 → `FSError{Code:"search_failed", Message:"search failed: "+err.Error()}`；hits 内容 500 rune 截断；空 hits 不报错。
  - `&Server{}` / `cfg==nil`：安全默认（`AllowSymlink=false`、无 hidden）下，对给定 `RootAbs` 执行 List/Read/Write/Search 不 panic；`s.rag==nil` 时 Search 返回 `rag_disabled` 错误。
  - `AllowSymlink=true`/hidden 配置仍从 `s.cfg.Server` 读取；`s.userRoot(ctx)` 创建目录失败导致 RootAbs 空时由工具/Provider 返回 `invalid path`（不新增行为）。
- 工具迁移（`aitools.go`）：
  - `execListDir`：空/空白 path→`/`，构造 `FSScope{OrgID: currentOrgID, UserID: currentUserID, RootAbs: s.userRoot(ctx)}`，调 `s.capabilities().FS().List(ctx, scope, path)`；`FSError` → `map{"error": Message}`；成功 → `map{"path": result.Path, "entries": [...]}`（目录项仅 name/isDir，文件带 size）。
  - `execReadFile`：path 空白校验仍由 Provider 做（或工具先做等价映射，顺序保持一致）；输出字段 `path/size/offset/content/hasMore/nextOffset`；`offset_beyond` 附带 `size`。
  - `execWriteFile`：调 `FS().Write(...)`；错误映射保持现有 switch 文案；成功后仍执行 RAG `HandleWrite` 与 `workspaceRecordToolWrite`（钩子留在工具，fake FS 测试时可用 `rag==nil`/`workspaces==nil` 隔离）。
  - `execSearchFiles`：**移除** `s.rag == nil` 预检查与 query/topK 处理，全部交 Provider；传 `aiToolRunCtx(ctx)`；`FSError` 直接映射 `map{"error": Message}`（保持原 `"RAG not enabled..."` / `"query is required"` / `"search failed: ..."` 文案，不加前缀）；成功拼 `{"ok":true,"hits":[...],"hint":...}`（空 hits 保留原 hint）与 500 rune 截断（截断由 Provider 或工具任一处完成，设计定为 **Provider 返回截断后的 Content**，工具只拼 hint/结构）。

#### LLM（`llm/openai_compat`）

```go
type LLM interface {
    Name() string
    Round(ctx context.Context, req LLMRequest, onDelta func(Delta)) (LLMResponse, error)
}

type LLMGateway struct {
    BaseURL  string
    APIKey   string
    Model    string
    Thinking *bool
}
type LLMRequest struct {
    Gateway  LLMGateway
    Payload  map[string]any // 调用方构造的请求体；允许含内部键 "_thinking"
    Thinking bool           // 全局默认（cfg.AI.Chat.Thinking）
}
type Delta struct { Kind, Text string }
type LLMToolCall struct {
    Type      string // 现有 streamAIReader 产出，如 "function"
    ID        string
    Name      string
    Arguments string
}
type LLMUsage struct {
    PromptTokens     int
    CompletionTokens int
    TotalTokens      int
}
type LLMResponse struct {
    Content      string
    Reasoning    string
    FinishReason string
    ToolCalls    []LLMToolCall
    Usage        *LLMUsage
}
```

- **Payload 处理顺序（精确等价 `aiChatRound`）**：
  1. server 侧 `aiChatRound` 先**浅克隆** `payload`（复制顶层 map；不修改调用方 map），再交给 Provider；
  2. Provider：`thinking := req.Thinking`（调用方传 `s.cfg.AI.Chat.Thinking`）→ 若 `req.Gateway.Thinking != nil` 覆盖 → 若 `payload["_thinking"]` 存在且为 bool，则**最终覆盖** `thinking` 并从克隆 payload 删除该键（永不转发上游）；
  3. `thinking == true` → `payload["chat_template_kwargs"] = map[string]any{"thinking": true}`（false 不写该键）；
  4. 设置 `payload["model"]=req.Gateway.Model`、`payload["stream"]=true`、`payload["stream_options"]=map{"include_usage":true}`；
  5. `json.Marshal` → POST `normalizeAIEndpoint(BaseURL)`，headers：`Content-Type: application/json`、`Authorization: Bearer <key>`、`Accept: text/event-stream`、`X-Model-Request-Id: uuid.NewString()`；`aiClient.Do`；
  6. 非 200 → `fmt.Errorf("upstream %s: %s", resp.Status, truncateStr(string(raw),200))`（读 4KB）；网络错误原样；
  7. `streamAIReader(bufio.NewReader(resp.Body), nil, onDelta适配)`；空 `FinishReason=="" && Content=="" && len(ToolCalls)==0` → `fmt.Errorf("unexpected upstream response")`；
  8. 返回 `LLMResponse`（ToolCalls 映射保留 `Type/ID/Name/Arguments`；Usage 映射 `PromptTokens/CompletionTokens/TotalTokens` 对应现有 `aiUsage` 字段；onDelta kind 原样透传）。
- server 侧 `aiChatRound` 委托 `s.capabilities().LLM().Round`，将响应转回 `(aiMessage, finishReason, *aiUsage, error)`：
  - `aiMessage{Role:"assistant", Content, ReasoningContent, ToolCalls: []aiToolCall{Type,ID,Function{Name,Arguments}}}`；`aiUsage` 同现有字段名；`finishReason` 原样。
  - 全部调用方（`aiChatCompletion*`、`aiChatAgentWith`、`execPipelineLLM`、`aiChatOnce`、`aiChatRefine`、`aimemory_extract`、`mail_advice`、`email_format`、`aicompact`、`aipet`、`pet_memory`、`pet_reactor`）经 `aiChatRound` 自动迁移；签名与行为不变（`_thinking` 优先级已覆盖强制关闭思考场景）。
- **不迁移**：`handleAIChat` 主对话循环（`aichat.go:194` 等）与 `streamAIChatRefine`（`aichat.go:613-639`）的直接上游请求保持原代码；S5 `AgentRuntime` 统一。
- 设计默认 Provider 使用现有 `aiClient`/`normalizeAIEndpoint`/`streamAIReader`（均在 server 包内）；替换 fake LLM 后 `aiChatRound` 不访问上游。

#### MCP（`mcp/http`）

```go
type MCP interface {
    Name() string
    ListTools(ctx context.Context, server string) ([]MCPTool, error)
    Call(ctx context.Context, server, tool string, args map[string]any) (string, error)
}

type MCPTool struct {
    Name        string
    Description string
    InputSchema map[string]any
    Annotations MCPAnnotations
}
type MCPAnnotations struct {
    ReadOnlyHint bool
}
```

- 默认 `http` Provider：构造时遍历 `cfg.AI.MCP.Servers`（`cfg==nil` → 空列表）：
  - 任一配置 `name=="" || url==""` → 构造/初始化返回错误 `ai.mcp.servers: name and url are required`（保持现有启动错误；在 `initMCPTools` 阶段触发或 Provider 构造时，设计定为 **initMCPTools 仍做校验并返回同文案**，Provider 构造对缺项跳过/不 panic）；
  - **重名**：新增校验，遇重复 `name` → `initMCPTools` 返回 `fmt.Errorf("ai.mcp.servers: duplicate name %q", cfg.Name)`（当前无重名校验，边缘配置从“重复工具”变为明确启动错误；N-01 处理）；
  - Provider 按配置顺序持有 `[]mcpServerEntry{name, client}`；`ListTools(ctx, server)` 查找匹配项（首个）并调用 `client.ListTools`，将 `InputSchema==nil` 归一为 `{"type":"object","properties":{}}`；转换 `Description` 与 `Annotations.ReadOnlyHint`；找不到 server → 错误 `unknown mcp server %q`；
  - `Call(ctx, server, tool, args)` 查找匹配项并 `client.CallTool(ctx, tool, args)` 返回原始字符串。
- `initMCPTools`：保持遍历、10s `mcpInitTimeout` 超时、不可达 `slog.Warn("mcp server unavailable, skip")` 继续、成功 `slog.Info("mcp server tools loaded")`、工具名 `mcpToolName(cfg.Name, t.Name)`、描述 `"[MCP: "+cfg.Name+"] "+t.Description`、`NeedApproval: mcpToolNeedsApproval(cfg.ReadOnly, t.Annotations)`、`mcpTools` append 逻辑；数据来源改为 `MCP().ListTools`。
- `mcpToolExec(serverName, tool string)`：执行时取 `s.capabilities().MCP().Call(ctx.Request().Context(), serverName, tool, args)`；成功 `map{"result": text}`，失败 `map{"error": err.Error()}`（原样）。

#### Notify（`notify/default`）

```go
type Notify interface {
    Name() string
    Send(ctx context.Context, req NotifyRequest) (NotifyResult, error)
}

type NotifyScope struct {
    OrgID, UserID int64
    UserName      string   // 来自 currentUserName(iris ctx)，用于 user.notify UserName（邮件问候语）
    AllowWrite    []string // 来自 iris ctx Values["jobAllowWrite"]
}
type NotifyRequest struct {
    Scope   NotifyScope
    Subject string
    Body    string
    To      string
    CC      []string
    Source  string // "send_email" | "notify_user"（现有 source 语义）
}
type NotifyResult struct {
    Recipient string
    CCSent    []string
}
```

- 默认 `default` Provider 绑定 `*Server`，`Send` 调 `s.sendEmailFor(ctx, req.Scope, req.Subject, req.Body, req.To, req.CC, req.Source)`。
- `sendEmail` 重构：把现有函数体按原语句搬入 `sendEmailFor(ctx context.Context, scope NotifyScope, subject, body, to string, cc []string, source string) (string, []string, error)`：
  - 使用 `scope.OrgID/UserID` 替代 `currentUserID/currentOrgID`；使用 `scope.UserName` 填 `schedule.UserNotifyEvent.UserName`；使用 `scope.AllowWrite` 替代读取 `jobAllowWrite`；`source` 语义保持 `"tool."+source`；
  - **入口先判断 `if s.bus == nil { return "", nil, errors.New("event bus not available") }`**（工具原本已前置检查同文案；Provider 直接调用也不 panic；非 nil 行为不变）；
  - `s.db == nil`、`userFeatureEnabled(ctx, uid, oid, db.FeatureTaskEmail)`、`GetUserEmail(ctx, uid)`、`errNoUserEmail`/`errTaskEmailDisabled`（现为 capability 哨兵）、`allowWrite` 参数级预授权（CC）、审计 `notify.email`、`bus.Publish(context.Background(), ...)` 等逻辑/顺序/错误文本逐行保持；
  - 原 `sendEmail(irisCtx,...)` 保留为薄包装：取 `currentOrgID(currentUserID(currentUserName(ctx))`、`jobAllowWrite` 后调用 `sendEmailFor(ctx.Request().Context(), scope, ...)`（现有 db/feature 调用用 iris ctx；`ctx.Request().Context()` 与 iris ctx 的请求取消语义一致；如实现中考证 iris ctx 的 `Done/Value` 与 `Request().Context()` 不一致，则直接把 iris ctx 作为 `context.Context` 传入以保持完全等价，实现时以代码为准并在实施报告记录）。
- `execNotifyUser`/`execSendEmail`：保留入参长度/必填校验、站内信写入/审计、`s.bus == nil` 预检查（返回 `event bus not available`，保持“fake Notify 注入测试需设置 bus”的事实）、返回 map/note 文案；把 `s.sendEmail(ctx,...)` 调用替换为：
  ```go
  res, err := s.capabilities().Notify().Send(ctx.Request().Context(), capability.NotifyRequest{
      Scope: capability.NotifyScope{OrgID: currentOrgID(ctx), UserID: currentUserID(ctx), UserName: currentUserName(ctx), AllowWrite: jobAllowWriteFromCtx(ctx)},
      Subject: subject, Body: body, To: to, CC: cc, Source: "send_email",
  })
  ```
  成功用 `res.Recipient/res.CCSent` 填返回 map；错误分支继续用 `errors.Is(err, capability.ErrNotifyEmailDisabled/ErrNotifyNoUserEmail)` 返回原 note，其他错误 `map{"error": err.Error()}`。`notify_user` 同理（`To=""`、`Source="notify_user"`），站内信/审计在工具内先执行。

#### Store（`store/workspace`）

```go
type Store interface {
    Name() string
    RecordWrite(ctx context.Context, req StoreWriteRequest) error
    MovePath(ctx context.Context, orgID, userID int64, oldPath, newPath string) error
    DeletePath(ctx context.Context, orgID, userID int64, path string) error
    RenameTaskRefs(ctx context.Context, orgID, userID int64, oldPath, newPath string) (int, error)
    ListByTask(ctx context.Context, orgID, userID int64, taskID string) ([]StoreArtifact, error)
}

type StoreWriteRequest struct {
    OrgID, UserID int64
    RootAbs       string
    Path          string
    ProducedBy    string
    ExecutionID   string
    StepID        string
}
type StoreArtifact struct {
    ID, WorkspaceID, Path, Kind, SHA256, ProducedBy, ExecutionID, StepID string
    SizeBytes                                                           int64
    Version                                                             int
    CreatedAt, UpdatedAt                                                string
}
```

- 默认 `workspace` Provider 绑定 `*Server`，**每次调用动态读取 `s.workspaces`**（兼容现有测试在 `New` 之后替换 `srvOn.workspaces`）：
  - Service 为 nil（`workspace_artifacts.enabled=false` 或字面量）→ `RecordWrite`/`MovePath`/`DeletePath`/`RenameTaskRefs` 返回 nil；`ListByTask` 返回 `(nil, nil)`（吞掉 `workspace.ErrDisabled`）；
  - Service 非 nil → 调对应方法（`RecordWrite` 转 `workspace.WriteObservation`；`ListByTask` 将 `workspace.Artifact` 全字段转 `StoreArtifact`）；
  - `RenameTaskRefs` 返回 `(int, error)` 透传；错误由 helper warn。
- server helpers（`workspace_artifacts.go`）改动：
  - 每个 helper 入口从 `if s == nil || s.workspaces == nil` 改为 `if s == nil { return }` + `store := s.capabilities().Store(); if store == nil { return }`；构造请求调用 store；错误 warn 文案保持 `"workspace artifact shadow failed"`；
  - `workspaceListByTask` 返回类型保持 `[]workspace.Artifact`：调 `store.ListByTask` 后将 `[]capability.StoreArtifact` 转换回 `[]workspace.Artifact`（字段一一对应）；错误/禁用返回 nil；现有 S3 测试（检查 `.Path/.Version` 等）继续通过；
  - `s.workspaces` 字段保留（装配/测试断言 `srvOff.workspaces==nil` 兼容）；直接伪造 `srv.workspaces = ...` 测试仍生效（动态读取）。
- fake Store 注入：测试通过 `srv.caps = testRegistryWithStore(fake)` 验证 helpers 走 fake（即使 `s.workspaces==nil`）；并保留现有 failing workspace 测试证明动态读取生效。

#### Web（`web`，S4 仅接口）

```go
type Web interface {
    Name() string
    Search(ctx context.Context, req WebSearchRequest) ([]WebResult, error)
    Fetch(ctx context.Context, req WebFetchRequest) (WebFetchResult, error)
}
type WebSearchRequest struct { Query string; TopK int }
type WebResult struct { Title, URL, Snippet string }
type WebFetchRequest struct { URL string }
type WebFetchResult struct { URL, Title, Content string }
```

- S4 不注册内置 `web` Provider、无消费者迁移；`Registry.Web()` 未注册返回 nil；`web_search` 别名与 MCP 链路零变化。

## 5. Server 装配与调用点迁移

### 5.1 装配（`newWithDeps`）

- `Server` 新增字段 `caps *capability.Registry`。
- 新增 `internal/server/capability_wiring.go`：
  - `defaultCapabilityProviders()`：`fs: local`、`llm: openai_compat`、`mcp: http`、`notify: default`、`store: workspace`（`web` 无默认）。
  - `buildCapabilityRegistry(s *Server) (*capability.Registry, error)`：
    1. 读取配置覆盖（**若 `s == nil || s.cfg == nil` 用默认名**）；空值用默认；
    2. 校验名称：`fs` 仅 `local`；`llm` 仅 `openai_compat`；`mcp` 仅 `http`；`notify` 仅 `default`；`store` 仅 `workspace`；`capabilities.web` 允许空/`none`/`""`（不注册）且配置结构不提供 web 字段（预留）；未知返回 `fmt.Errorf("capabilities.%s: unsupported provider %q", name, provider)`；
    3. 构造适配器 `Register`（typed nil/重复/非法错误向上返回）；返回 Registry。
  - `newWithDeps` 在 `srv` 字段初始化后调用 `buildCapabilityRegistry(srv)`，失败返回 `fmt.Errorf("init capabilities: %w", err)`。
- `func (s *Server) capabilities() *capability.Registry`：
  - `s.caps != nil` → 返回；
  - 否则按默认名构建临时 Registry（忽略配置），所有 Provider 构造器 guard `s == nil`/`s.cfg == nil`/`s.workspaces == nil`；不写回 `s.caps`（避免数据竞争）；`cfg==nil` 时安全默认：hidden 空、AllowSymlink=false、MCP 空、workspace nil、Notify 返回 `"event bus not available"`/未配置错误、FS 按 `scope.RootAbs` 安全工作。
- `New`/`NewAssembleOnly`/`NewFromApp` 全部经 `newWithDeps`；Registry 无资源，失败无需清理；`app_test.go` 既有断言保持。

### 5.2 配置（`internal/config`）

```go
type CapabilitiesConfig struct {
    FS     string `yaml:"fs"`
    LLM    string `yaml:"llm"`
    MCP    string `yaml:"mcp"`
    Notify string `yaml:"notify"`
    Store  string `yaml:"store"`
}
```

- `Config` 新增 `Capabilities CapabilitiesConfig `yaml:"capabilities"``；`mergeConfig`：`src` 非空字段覆盖 `dst`（空保留默认/已存在）；`ResolvedCapabilities() CapabilitiesConfig` 将空值归一为默认名（`local`/`openai_compat`/`http`/`default`/`workspace`）。
- `config.yaml` 追加注释段（等同默认值）：

```yaml
# 能力 Provider 装配（P1-S4）：缺省均为内置实现；当前仅接受下列取值
capabilities:
  fs: local
  llm: openai_compat
  mcp: http
  notify: default
  store: workspace
```

- 校验时机：`buildCapabilityRegistry` 于 `newWithDeps` 中返回错误；显式非法配置启动失败（`init capabilities:` 前缀）；不改变 `runWith` 的既有配置校验顺序/文案。

### 5.3 调用点迁移与文件边界

| 文件 | 迁移内容 | 不变量 |
|---|---|---|
| `internal/server/aitools.go` | `execListDir`/`execReadFile`/`execWriteFile`/`execSearchFiles` 经 `s.capabilities().FS()`；`FSError` 映射为原 `map{"error":...}`；RAG 写钩子/`workspaceRecordToolWrite` 保留 | 工具 Schema/顺序、结果字段、错误文案、校验顺序、`aiToolMaxResult` 降级不变 |
| `internal/server/aitools_mcp.go` | `initMCPTools` 经 MCP Provider `ListTools`（增加重名校验）；`mcpToolExec` 经 `Call` | 超时/跳过/日志/命名/描述/`NeedApproval`/`{"result"/"error"}` 不变 |
| `internal/server/aitools.go`（notify）+ `capability_providers.go` | `execNotifyUser`/`execSendEmail` 经 Notify Provider；`sendEmail` 拆 `sendEmailFor`（保留薄包装） | 入参校验、站内信/审计、`s.bus` 检查、`UserName`、CC 预授权、哨兵与 note 文案不变 |
| `internal/server/aijob_agent.go` | `aiChatRound` 克隆 payload 后经 `LLM().Round` 委托；保留响应转换与错误 | `_thinking` 优先级、headers、错误文案、usage/Type 映射、所有经 `aiChatRound` 的调用方行为不变 |
| `internal/server/workspace_artifacts.go` | helpers 经 `Store()`；动态 `s.workspaces`；ListByTask 转换 | best-effort/warn/3s 超时/禁用与 nil-safe/测试后置替换语义不变 |
| `internal/server/pathfs.go`、`fsx.go` | `cfg==nil` 安全默认守卫（`isHidden`/`resolvePathUnder`/`ensureDirUnder`/`fsWriteUnder`） | 非 nil cfg 逐行行为不变 |
| `internal/server/server.go`、`app.go` | `caps` 字段、装配、`capabilities()` | 既有构造/错误前缀/测试 helper 不变 |
| `internal/config/config.go`、`config_test.go`、`config.yaml` | 新配置结构/merge/Resolved/注释段 | 旧配置兼容（无段→默认） |

- 新增：`internal/capability/{capability.go,registry.go,capability_test.go,registry_test.go}`（或按接口拆分，测试遵循生产文件同名）、`internal/server/capability_providers.go`、`capability_wiring.go`、对应 `*_test.go`；
- 修改：`aitools.go`、`aitools_mcp.go`、`aijob_agent.go`、`workspace_artifacts.go`、`pathfs.go`、`fsx.go`、`server.go`、`app.go`、`internal/config/{config.go,config_test.go}`、`config.yaml`、`CHANGELOG.md`；
- 不改：`internal/pipeline/**`、`internal/events/**`、`internal/workspace/**`、`internal/db/**`、`internal/mcpclient/**`、`go.mod`、前端、HTTP 路由、旧表结构、E2E 摘要常量（无新迁移）。

## 6. 行为等价与安全边界

- 文件安全：FS Provider 继续用 `safeJoin`/`resolvePathUnder`/`ensureDirUnder`（`AllowSymlink`、hidden、路径穿越、符号链接规则不变）；`RootAbs` 仅来自 `s.userRoot(ctx)`/`scope`；`cfg==nil` 安全默认；不新增路径授权入口；Provider 写入只经 `fsWriteUnder`。
- MCP：审批仍由 `mcpToolNeedsApproval` 决定；Provider 只做传输；`ListTools` 超时由调用方 context 控制（10s）；重名配置显式报错。
- Notify：`sendEmailFor` 保留功能开关、邮箱查询、CC 参数级预授权、审计与 `user.notify`（含 `UserName`）；`s.bus==nil` 显式错误不 panic；Provider 不新增收件人能力。
- LLM：Provider 不改变上游地址/headers/请求体字段（含 `_thinking` 不转发）/错误文本/空响应判定；不改变调用方 grant/工具白名单；调用方 payload map 不被修改（浅克隆），wire 行为等价。
- Store：仍影子索引、失败只 warn；disabled 时零 DB 写入；动态读取兼容既有测试注入。
- 不删除/更改任何现有 `audit_logs`/`execution_events`/`workspace` 写入；execution source/trigger 逻辑不变。

## 7. 测试设计

| ID | 场景 | 断言（testify） | 位置 |
|---|---|---|---|
| T1 | Registry 基础 | 6 能力注册/读取；`Infos` 排序；未知能力/重复注册/错误实现/typed nil/空名拒绝；未注册 getter 返回 nil；零值安全；并发 Register/读取 `-race` | `internal/capability/*_test.go` |
| T2 | FS Provider 等价与可替换 | 工具级逐字段对比：`list_dir`（空 path→`/`、原 path 输出、hidden 跳过、目录无 size）、`read_file`（`path is required`、`invalid path`、`file not found`、目录、`offset_beyond` 带 size、`read file failed` 模拟权限/打不开或删除后、二进制 NUL、12KB 窗口+rune 截断+续读、`..`/symlink 规则）、`write_file`（覆盖/超大/非法名/非法路径）、`search_files`（rag nil 先报 `RAG not enabled...` 再 query、`query is required`、500 rune 截断、使用 `aiToolRunCtx` 语义）；fake FS 注入后 4 个工具均走 fake（不读写真实磁盘；fake 返回 fake entries/hits/write result，RAG 写钩子用 `rag==nil`/`workspaces==nil` 隔离）；`&Server{}`（cfg nil）下 FS List/Read/Search 不 panic且返回安全错误/结果 | `internal/server/capability_providers_test.go`、`capability_wiring_test.go`（复用现有 fs 工具测试） |
| T3 | MCP Provider 等价与可替换 | 缺 name/url 报错；重名报 `ai.mcp.servers: duplicate name`；不可达跳过；`ListTools` schema 归一、`mcpToolName`、`[MCP: name] `、readOnly/annotation 审批；fake MCP 注入后 `initMCPTools`/`mcpToolExec` 走 fake 不访问 HTTP；`Call` 成功/失败 map | `internal/server/capability_providers_test.go` |
| T4 | Notify Provider 等价与可替换 | 默认 Provider：`send_email`/`notify_user` 现有回归（功能关闭/无邮箱/allowWrite 拒绝/CC 限制/整封拒绝不发布事件/审计/note）；新增断言 `user.notify` 事件 `UserName` 为 `currentUserName`、邮件模板问候语；`s.bus==nil` 时 Provider 返回 `event bus not available` 不 panic；fake Notify 注入（`s.bus` 非 nil）后工具调用 fake 且请求字段含 `UserName/AllowWrite/Source/CC`，不触碰 SMTP/bus | `internal/server/capability_providers_test.go`（扩展现有 email/notify 测试） |
| T5 | LLM Provider 等价与可替换 | stub 网关下 `aiChatRound`/pipeline llm/agent loop/摘要等现有测试通过；`_thinking` 优先级用例：全局/gateway thinking=true + payload `_thinking:false` → 上游请求体无 `chat_template_kwargs` 且无 `_thinking`；`_thinking:true` + 全局 false → 有 `chat_template_kwargs`；调用方 map 未被修改；headers/非 200 文案/空响应错误保真；ToolCalls `Type` 映射；fake LLM 注入后 `aiChatRound` 不访问上游（请求计数=0）；主 SSE 测试仍通过（未迁移回归保护） | `internal/server/capability_providers_test.go` |
| T6 | Store Provider 等价与可替换 | S3 全部测试默认 Provider 下通过；现有 `srvOn.workspaces = failing...` 后置替换仍生效（动态读取）；fake Store 注入 `srv.caps`（含 `s.workspaces==nil` 禁用）后 helpers 走 fake（记录调用，ListByTask 返回 fake）；`workspaceListByTask` 返回 `[]workspace.Artifact` 字段完整 | `internal/server/capability_providers_test.go`（及既有 S3 测试） |
| T7 | 配置与装配 | 默认 → 5 默认 Provider（web nil）；显式合法名生效；非法 provider 名在 `newWithDeps` 返回 `init capabilities:` 前缀错误且不启动；`mergeConfig` 空值保留默认；`ResolvedCapabilities`；`&Server{}`（caps/cfg nil）`capabilities()` 返回 5 Provider 不 panic，FS 调 List 返回错误而非 panic；`config.yaml` 解析通过 | `internal/config/config_test.go`、`internal/server/capability_wiring_test.go` |
| T8 | 回归/构建 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/capability ./internal/server ./internal/config/... ./internal/events/... ./internal/workspace ./internal/db/... ./internal/pipeline/... ./cmd/workbench -count=1` PASS；`-race` 关键包 PASS；`go build -tags sqlite_fts5 ./...`、`go vet -tags sqlite_fts5 ./...` PASS；临时二进制启动烟测 `/` 200、`/api/userinfo` 401、schema=33 无新迁移 | 实施/测试报告 |

## 8. 验收标准

1. 改动限定在 §5.3 文件边界；无新迁移/路由/前端/旧表/`go.mod`；`CHANGELOG.md` 已补；
2. T1~T8 真实执行并通过；既有全量测试零回归；`-race`/`go build`/`go vet`/启动烟测通过；
3. 可替换性验证：fake FS/MCP/Notify/LLM/Store 注入 `Server.caps` 生成独立实例或复用测试 Server，调用点走 fake；
4. 行为等价：工具输出/错误/校验顺序、审批与授权、通知事件 `UserName`/审计、SSE/持久化、文件安全边界、Store 动态替换语义不变；
5. 边界如实：LLM 主 SSE 路径与 `web` 未迁移；S4 是 P1 Capability 子集，不等同 P1 全量验收；报告明确声明；
6. 独立实施审查无阻断；提交/推送另行授权。

## 9. 风险与回滚

| 风险 | 影响 | 缓解 |
|---|---|---|
| 抽取 `sendEmail`/fs 逻辑回归 | 安全/行为回归 | 逐行搬运不改语义；薄包装保留；补齐 UserName/事件/错误文案测试；全部既有测试 |
| `aiChatRound` 委托 Provider 改变 `_thinking`/payload/headers | 上游调用回归 | 精确顺序 + 浅克隆 + headers/错误/空响应保真；stub 网关测试；主 SSE 不迁 |
| `pathfs.go`/`fsx.go` nil guard 影响旧行为 | 安全变更 | 仅 `s.cfg==nil` 分支生效；非 nil 代码不变；测试覆盖 |
| `&Server{}` 测试字面量缺 caps/cfg | 测试 panic | `capabilities()` 懒构建 + 各 Provider guard；T7 覆盖 |
| 旧测试访问 `s.workspaces`/`s.mcpTools` 等字段 | 测试失败 | 字段保留、动态读取；全量回归 |
| 配置未知 provider | 启动失败 | 仅显式配置触发；错误前缀与支持值清晰；默认不失败 |
| 被误解为 P1 全部完成 | 验收偏差 | 文档/报告显式列非目标/延后项 |

**回滚**：撤销调用点迁移、Registry 装配与 `pathfs/fsx` guard，删除 `internal/capability` 与 `internal/server/capability_*`，移除 `capabilities` 配置段；无 DB/数据兼容负担。

## 10. 待确认

无（灵活模式；按上述默认推进设计复审与实施，提交/推送前汇报）。
