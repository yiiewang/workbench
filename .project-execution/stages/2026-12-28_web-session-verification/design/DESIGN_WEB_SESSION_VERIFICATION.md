# ai_sessions 双轨校验与 web Provider（P1-S5-3）详细设计 V3

## 首屏摘要（面向人）

- **一句话结论**：新增只读的 `ai_sessions.messages` ↔ `execution_events` 双轨对比校验（不切读路径、不新增路由/表），并新增可选的 `web/mcp` Provider 实现 `capability.Web`；`web_search` 别名与工具授权语义保持原样。
- **当前状态**：详细设计 V3（`DEL-191` V3），第 1 轮 `DEL-192` FAIL → V2 → 第 2 轮 `DEL-193` FAIL（仅 B-04 扁平 JSON 契约）→ V3 已修正；**待第 3 轮复审/确认；未改源码**。
- **切片**：
  - **S5-3A**：纯函数规范化对比 + `VerifyRun` 只读诊断（无生产调用）；
  - **S5-3B**：`capabilities.web` 配置（`""`/`"mcp"`）+ `webMCPProvider` 实现 `capability.Web`（opt-in，不改工具表）。
- **关键约束**：不新增迁移/路由/前端/依赖，E2E schema 保持 33；不切 `ai_sessions` 读路径；不改 `web_search` 别名、工具名、审批与授权。

> 文档类型：`DESIGN`
> Deliverable ID：`DEL-191`（V3）
> 变更记录：V1（2026-12-28）初版；V2（2026-12-28，按 `DEL-192` 修订）：`VerifyRun` 使用 `exec.RunID` 并校验 owner/ok/status；新增可测试的 `RawSessionMessage`/`NormalizeSessionRows`/`DerivedEvent`/`NormalizeDerived` 与 `normalizeArgs`；`VerifyRun` 改为显式 `sessionRows` 窗口参数（nil/空拒绝，不再隐式全量比较）；补齐 web provider 错误/只读/启发式/配置接线细节与源码引用。V3（2026-12-28，按 `DEL-193` B-04 修订）：`RawSessionMessage` 改为承载扁平字段 `Fields map[string]json.RawMessage`，新增 `ParseSessionMessagesJSON` 解析 `GetAISession.Messages` 扁平数组；`NormalizeSessionRows` 从 `Fields["toolCalls"]` 解析（兼容嵌套 extras），明确 malformed 顶层 JSON 报错、行级 toolCalls 非法忽略。
> Stage：`2026-12-28_web-session-verification` / Task ID：`TASK-001`
> 日期：2026-12-28
> 状态声明：**设计待审查；未改代码。**

---

## 1. 目标与非目标

### 1.1 目标（S5-3A/B）

1. **S5-3A**：
   - 新增 `internal/sessionverify`（零内部依赖）定义规范化消息 DTO 与 `CompareSessionRun(session, derived) Diff` 纯函数，按明确规则对比 `ai_sessions` 展示态消息与 `events.Service.Messages` 派生消息；
   - server 侧新增只读诊断入口 `VerifyRun(ctx, orgID, userID, executionID, sessionRows) (Diff, error)`：调用方显式传入该 execution 对应的会话消息窗口（按 `executions.run_id → ai_runs.id → ai_runs.db_session_id → ai_sessions` 关联后切片），仅比较成功 execution，差异仅返回/`slog.Warn`，**不接入任何 HTTP 路由或生产读路径**；
   - 测试覆盖真实 chat 执行与会话行一致、差异（正文/工具调用/顺序/缺失）可检出。
2. **S5-3B**：
   - `CapabilitiesConfig` 增 `Web string`（空=不注册；`"mcp"`=注册 `web/mcp` Provider）；
   - `internal/server/web_provider.go` 实现 `capability.Web`：`Search`/`Fetch` 通过 `capability.MCP` 调用已配置的 MCP 只读检索/抓取工具；
   - `capability` 增 `ErrWebUnavailable` 哨兵；`web_search` 别名与 MCP 工具表不变；
   - 测试覆盖配置、fake MCP 注入、无候选工具错误、既有别名回归。

### 1.2 非目标

- 不切换 `ai_sessions`/前端会话读路径为 `execution_events`；不新增 `/api/ai/sessions/.../verify` 路由；
- 不新增 `workflow`/`domain_events`、不修改 `ai_sessions`/`ai_session_messages`/`ai_runs`/`executions` 表结构；
- 不实现 `web` 的 URL/标题结构化解析（首版为纯文本 snippet/content 透传）；
- 不把 `web_search` 别名改为消费 `capability.Web`（避免工具表/审批/权限变化；留待后续评估）；
- 不改 `internal/pipeline`、`internal/events`、`internal/workspace`、`internal/agent`、`go.mod`、前端、E2E schema=33。

## 2. 现状证据

| 现状 | 证据 | S5-3 处理 |
|---|---|---|
| 前端 `PUT /api/ai/sessions/{id}/messages` 增量写 `ai_session_messages(client_msg_id, role, content, extras)`；`ChatMessage` 展示态含 `toolCalls`/`steps`/`usage`/`ragHits`/`reasoning`/`files`，`role` 仅 `system|user|assistant`；工具结果与上游 payload 的 `tool_call_id` 在前端组装，不单独持久化为 `role=tool` 行 | `internal/server/ai.go:426-446`、`internal/db/ai_sessions.go:20-41`、`frontend/src/api/ai.ts:115-151`、`frontend/src/composables/useAIChat.ts:115-124,746` | 规范化对比只取 `role=user|assistant` 的会话行；assistant 的 `extras.toolCalls` 与正文参与对比；忽略展示态 extras 与 `role=tool` 派生行 |
| `executions.run_id = ai_runs.id`（S2 chat hook）；`ai_runs.db_session_id = ai_sessions.id`；`executions.session_id` 是前端会话 ID 字符串，**不是** `ai_sessions.id` | `internal/server/aichat.go:81`、`internal/db/ai_runs.go:19-33`、`internal/db/migrations/000030_ai_runs_session.up.sql` | 关联路径：`executions.run_id → ai_runs.id → ai_runs.db_session_id → ai_sessions.messages`；不使用 `executions.session_id` 作 DB 会话键 |
| `events.Service.Messages(ctx, executionID)` 返回 `[]events.Message{Role,Content,ToolCallID,ToolCalls}`（S2 `DeriveMessages`：user + assistant(toolCalls) + tool.result + 最终 assistant） | `internal/events/events.go`、`derive.go` | 规范化派生消息：丢弃 `tool` 行，合并连续 assistant 的 `toolCalls` 并取最后非空正文，得到 `[user, assistant]` 序列与会话行对比 |
| `db.GetAISession` 返回 `AISession.Messages`（`readSessionMessages` 按 `id` 顺序拼回的 JSON 数组） | `internal/db/ai_sessions.go:202-222` | `VerifyRun` 复用该读取，不新增 DB 方法 |
| `capability.Web{Search,Fetch}` 接口已定义但无 Provider、无配置；`web_search` 别名展开为带 `Capabilities:["web.search"]` 的 MCP 工具；`normalizeTool` 对 `mcp_` 且名称含 `search` 的工具补 `web.search` | `internal/capability/capability.go:241-245`、`internal/server/aitool_alias.go:213-216`、`internal/server/tool_registry.go:122-124` | `web/mcp` Provider 复用 `capability.MCP.ListTools/Call` 与相同启发式发现候选工具；别名不动 |

## 3. S5-3A：`ai_sessions` 双轨只读校验

### 3.1 契约与规范化（`internal/sessionverify`，零内部依赖）

```go
package sessionverify

type ToolCall struct { ID, Name, Arguments string }

// RawSessionMessage 对应 GetAISession.Messages 扁平化后的单行
// （readSessionMessages 将 extras 字段展开到顶层，不再有嵌套 extras 键）。
type RawSessionMessage struct {
    ClientMsgID string
    Role        string
    Content     string
    Fields      map[string]json.RawMessage // 其余顶层字段；仅解析 toolCalls，忽略 steps/usage/ragHits/reasoning/files/error
}

// ParseSessionMessagesJSON 把 GetAISession.Messages 的扁平 JSON 数组按原顺序转为 []RawSessionMessage；
// 顶层非数组/非法 JSON 返回 error；行级 toolCalls 非法不在此报错。
func ParseSessionMessagesJSON(raw json.RawMessage) ([]RawSessionMessage, error)

type Message struct {
    Role      string
    Content   string
    ToolCalls []ToolCall
}

type DerivedEvent struct {
    Role       string // user | assistant | tool
    Content    string
    ToolCallID string
    ToolCalls  []ToolCall
}

type DiffItem struct {
    Index  int
    Field  string // "count" | "role" | "content" | "toolCalls"
    Expect string
    Got    string
}

type Diff struct { Items []DiffItem }
func (d Diff) OK() bool { return len(d.Items) == 0 }

// NormalizeSessionRows 解析 Fields["toolCalls"]（亦兼容嵌套 extras.toolCalls 的调用方），
// 仅保留 user/assistant，按输入顺序输出；行级 toolCalls 非法 JSON 忽略并按无 toolCalls 处理。
func NormalizeSessionRows(rows []RawSessionMessage) []Message
// NormalizeDerived 先丢弃 role=tool 行，再折叠连续 assistant（toolCalls 按 ID 首次出现顺序去重拼接，Content 取最后非空），
// 并用 normalizeArgs 归一 toolCalls.arguments。
func NormalizeDerived(evts []DerivedEvent) []Message
// CompareSessionRun 比较已规范化的两个序列；纯函数。
func CompareSessionRun(session, derived []Message) Diff
```

- **规范化顺序（B-02，可测试）**：`NormalizeDerived` **先过滤掉 `role=="tool"` 行**，再对连续 assistant 折叠——因此事件流 `[user, assistant(toolCalls), tool, assistant(final)]` 折叠为 `[user, assistant{content: final, toolCalls: union}]`，与前端单条 assistant（`ChatMessage` 仅 `user|assistant`，工具调用结果在 `extras.toolCalls`，不落 `role=tool` 行）对齐；`NormalizeSessionRows` 同样用 `normalizeArgs` 归一 `extras.toolCalls[].arguments`。
- **`normalizeArgs(s string) string`**：`json.Valid([]byte(strings.TrimSpace(s)))` 为真 → `json.Compact` 后的紧凑文本；否则返回 `"{}"`。原因：事件侧 `assistant.message.toolCalls` 经 `sanitizeToolCalls` 把非法/截断 JSON 参数归一为 `"{}"`，而前端 SSE `tool_call` 与会话保存原始 arguments；归一后合法参数精确比较、非法/截断参数双方均视为 `"{}"`，消除误报。
- **比较范围与边界**：仅比较 `role/content/toolCalls`（id/name/arguments）；忽略 `clientMsgId`、`steps`、`usage`、`ragHits`、`reasoning`、`files`、`error`、`toolCallID` 等展示态字段；空 assistant 行（Content 空且 ToolCalls 空）在 `NormalizeDerived` 中丢弃；`CompareSessionRun` 输出 count/role/content/toolCalls 差异项。
- **扁平 JSON 转换（B-04）**：`GetAISession.Messages` 由 `readSessionMessages` 拼成 `[{role, content, clientMsgId, toolCalls?, steps?, ...}]`（`extras` 已展开为顶层字段，没有嵌套 `extras` 键）；`ParseSessionMessagesJSON` 从顶层提取 `role`/`content`/`clientMsgId`，其余键放入 `Fields`；顶层 JSON 非法返回 error；行级 `Fields["toolCalls"]` 非法（非数组/字段缺失）在 `NormalizeSessionRows` 中忽略并按无 toolCalls 处理（诊断容错，不产生虚假 diff 崩溃）。
- **失败/中断与非就绪（N-03）**：`VerifyRun` 仅支持 `status=="done"` 的 execution；失败/取消/空响应返回明确错误 `session verify: execution not done`，不产生虚假 diff；前端 `persistSession` 异步保存的时序由调用方控制（显式传入已落库的 `sessionRows`），诊断器不自动等待/重试。

### 3.2 server 只读诊断（`internal/server/session_verify.go`）

```go
func (s *Server) VerifyRun(ctx context.Context, orgID, userID int64, executionID string, sessionRows []sessionverify.RawSessionMessage) (sessionverify.Diff, error)
```

1. `exec, err := s.execEvents.GetExecution(ctx, executionID)`（`s.execEvents == nil` 或 disabled → `events.ErrDisabled`）；
2. **归属与关联校验（B-01）**：`exec.OrgID == orgID && exec.UserID == userID` 否则返回 `session verify: execution owner mismatch`；`exec.RunID == ""` 返回 `session verify: execution has no run_id`；
3. `run, ok, err := s.db.GetAIRun(ctx, orgID, userID, exec.RunID)`（按 `ai_runs.id`，即 `exec.RunID`）；`!ok` 返回 `session verify: ai run not found`；`run.DBSessionID == 0` 返回 `session verify: run has no db_session_id`；`exec.Status` 非 `done` 返回 `session verify: execution not done`；
4. `sessionRows == nil` 或 `len(sessionRows) == 0` → 返回 `session verify: sessionRows window required`（**不再隐式调用 `GetAISession` 做全量比较**）；调用方按 `run.DBSessionID` 取会话行并切出该 execution 的增量窗口后传入；多轮自动切窗不在 S5-3A 范围，如实声明；
5. `derived, err := s.execEvents.Messages(ctx, executionID)`；把 `[]events.Message` 映射为 `[]sessionverify.DerivedEvent`，调用 `NormalizeSessionRows(sessionRows)`、`NormalizeDerived(...)`、`CompareSessionRun(...)`；
6. `!diff.OK()` 时 `slog.Warn("session verify mismatch", "execution", executionID, "dbSession", run.DBSessionID, "items", diff.Items)`；返回 `(diff, nil)`；
7. **不修改任何数据、不接入路由、不在生产流程自动调用**；`GetAISession` 用于调用方自行取窗口，不作为 `VerifyRun` 内部行为。

## 4. S5-3B：`web/mcp` Provider

### 4.1 配置与注册

- `CapabilitiesConfig` 增 `Web string `yaml:"web"``；`Resolved()` 中 `Web==""` 保持空（不注册）；支持值仅 `""` 或 `"mcp"`；`mergeConfig` 非空覆盖；`config.yaml` 追加注释 `# web: mcp`（默认注释/空）。
- **wiring 细节（N-02）**：`defaultCapabilityProviders()` 不设 web（默认空）；`resolveCapabilityNames` 读取 `cfg.Capabilities.Resolved().Web`；`supportedProvider(capability.NameWeb, p)` 仅接受 `""` 或 `"mcp"`；`buildCapabilityRegistry` 的 `order` 在 5 个默认能力之后追加 `NameWeb`，仅 `web == "mcp"` 时 `reg.Register(NameWeb, "mcp", newWebMCPProvider(s))`（`""` 跳过注册）；非法值返回 `capabilities.web: unsupported provider %q`；`s.capabilities()` 懒构建沿用 `buildCapabilityRegistry(s)`，非法配置时返回空 Registry（同既有懒构建语义，不 panic）。
- `capability` 增 `ErrWebUnavailable = errors.New("capability: web provider unavailable")`（无候选 MCP 工具或 MCP Provider 未注册时）。

### 4.2 `webMCPProvider`（`internal/server/web_provider.go`）

```go
type webMCPProvider struct {
    s *Server // 动态读取 s.capabilities().MCP()
}
func (p *webMCPProvider) Name() string { return "mcp" }
func (p *webMCPProvider) Search(ctx context.Context, req capability.WebSearchRequest) ([]capability.WebResult, error)
func (p *webMCPProvider) Fetch(ctx context.Context, req capability.WebFetchRequest) (capability.WebFetchResult, error)
```

- **候选发现（N-01）**：`s.capabilities().MCP() == nil` 或 `s.cfg == nil` → `ErrWebUnavailable`；按 `s.cfg.AI.MCP.Servers` 顺序，对每个 server 调 `MCP().ListTools(ctx, cfg.Name)`；**`ListTools` 失败只 `slog.Warn` 跳过继续**（与 `initMCPTools` 的不可达跳过一致）；候选启发式与 `tool_registry.go:122-124` 保持大小写敏感：`strings.Contains(t.Name, "search")` / `strings.Contains(t.Name, "fetch")`，且仅接受 `t.Annotations.ReadOnlyHint || cfg.ReadOnly` 的只读工具；每请求重新发现（MCP 表启动期静态、无缓存需要）；均取首个匹配，找不到返回 `ErrWebUnavailable`。
- `Search`：query 空白返回 `errors.New("web search query is required")`；参数 `{"query": req.Query}`（`req.TopK > 0` 时加 `"topK": req.TopK`），调 `MCP().Call(ctx, server, tool, args)`；返回文本 `text` 归一为 `[]capability.WebResult{{Snippet: text}}`（无 URL/Title 解析，首版限制）；空文本返回空切片；`Call` 错误原样透传。
- `Fetch`：url 空白返回 `errors.New("web fetch url is required")`；参数 `{"url": req.URL}`，调 `MCP().Call`；返回 `capability.WebFetchResult{URL: req.URL, Content: text}`；`Call` 错误原样透传。
- 不修改 `mcpTools` 表、`toolCatalog()`、`expandToolAliases` 或 `NeedApproval`；Provider 仅通过 `s.capabilities().Web()` 供后续消费者使用。

## 5. 文件边界与测试

- 新增：`internal/sessionverify/{sessionverify.go,sessionverify_test.go}`、`internal/server/{session_verify.go,session_verify_test.go,web_provider.go,web_provider_test.go}`；
- 修改：`internal/capability/registry.go`（`ErrWebUnavailable`）、`internal/server/capability_wiring.go`（web 配置注册）、`internal/config/config.go`、`config_test.go`、`config.yaml`、`CHANGELOG.md`；
- 不改：`internal/db/**`、`internal/events/**`、`internal/agent/**`、`internal/workspace/**`、`internal/pipeline/**`、`go.mod`、前端、路由、旧表、E2E schema=33。

| ID | 切片 | 场景与断言 |
|---|---|---|
| T1 | S5-3A | `ParseSessionMessagesJSON`（扁平数组解析、顶层非法 JSON 报错）、`NormalizeSessionRows`（Fields.toolCalls 解析、malformed 忽略、仅 user/assistant）、`NormalizeDerived`（先过滤 tool 再折叠连续 assistant、toolCalls 去重、normalizeArgs 非法参数→`{}`）、`CompareSessionRun`（一致、正文/toolCalls/顺序/长度差异、空序列）；`DerivedEvent` 映射与 `events.DeriveMessages` 输出对齐 |
| T2 | S5-3A | `VerifyRun` 真实 DB/事件：用 `exec.RunID` 关联 `ai_runs.db_session_id`，显式传入单轮 `sessionRows` 断言 diff OK；篡改正文/toolCalls/非法参数归一场景检出差异；覆盖 owner 不匹配、`exec.RunID==""`、`GetAIRun` 不存在、`DBSessionID==0`、非 done 状态、`sessionRows` 空/缺失、events disabled、malformed 顶层 JSON 与行级 toolCalls；无新路由、无生产调用 |
| T3 | S5-3B | `capabilities.web` 默认空（Web nil）、`mcp` 注册、非法值报错、`mergeConfig`、懒构建无 panic；fake MCP 注入验证 Search/Fetch 候选选择（大小写敏感）、只读过滤、ListTools 失败跳过、参数与返回值、空 query/url 错误；无 MCP/无候选 `ErrWebUnavailable`；`web_search` 别名与工具表回归不变 |
| T4 | 全切片 | 全量相关 `go test -tags sqlite_fts5`、`-race`、build、vet、临时二进制启动烟测（schema=33） |

## 6. 风险与回滚

| 风险 | 影响 | 缓解 |
|---|---|---|
| 会话行与事件消息形态不一致导致大量误报 | 诊断噪音 | 规范化规则显式、忽略展示态 extras；仅只读诊断、不阻断主流程；多轮窗口限制如实声明 |
| `web/mcp` 候选工具启发式误选 | 搜索/抓取结果不符 | 只读条件约束 + 名称启发式与现有 `web.search` 规则一致；opt-in 配置、可随时关闭 |
| 误切读路径或改变工具表 | 前端回归 | 不接路由、不改 `expandToolAliases`/`toolCatalog`；全量回归 |

**回滚**：撤销新增文件与配置段/注册分支；无 DB/数据兼容负担。

## 7. 待确认

无（设计审查先进行，实施按切片授权）。
