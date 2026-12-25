# STAGE12-0 Design：tools 体系规范化设计方案

## 首屏摘要（面向人）

- **一句话结论**：将 `stage12-0` 拆为 **TASK-001（12-0a）纯规范化** 与 **TASK-002（12-0b）复合嵌套保护**；本 V4 按独立设计审查 `DEL-056` 的 13 项阻断意见修订：`Access` 与既有 `NeedApproval` 解耦、内部 `llm/agent` 描述移出 `aiTool` 可执行目录、严格保留 `web_search`/邮件建议旧规则与测试注入兼容、Profile 过滤语义精确化、12-0b 改用不可变 grant 与显式身份/桥接，12-0a 仍严格行为不变。
- **当前状态**：设计 V4（`DEL-056` 审查 FAIL 后修订），**待第 2 轮独立设计审查**；**设计未批准、实施未授权**。
- **需要你做什么**：审阅本设计 V4 与测试计划 V4；待复审结果后再决定是否批准与授权。
- **关键要点**：
  1. `Access`（`read/write/execute/inference`）只做分类与 Profile 过滤；`NeedApproval` 保留现状原值不做推导（`create_task`/`remember`/`update_memory`/`forget`/`update_state` 仍为 false，审批/allowWrite/日志/重试行为不变）；`authorizeTool` 以 `NeedApproval` 判定授权；
  2. 目录 `Ordered` 只含现有可执行工具且顺序不变；`ByName` 只查 `Ordered`（`aiToolByName` 对未知/内部名仍返回 nil）；`llm`/`agent` 仅放在独立 `Internal` 描述表，无 `Exec`、不可调用；`Exposable` 字段取消；
  3. `web_search` 严格保留旧规则（`mcp_` 前缀 + 名称含 `search`，不区分 Access），并在 `normalizeTool` 对 `mcp_` 工具兜底填 `Source/Group/Capabilities`，兼容现有测试直接注入的 `mcpTools`；邮件建议保留 `UseWebSearch()` 门控与原 mcp 过滤结果；
  4. Profile 过滤语义明确为：`AllowAccess` 与 `Sources` 是硬约束，`Groups`/`Capabilities` 为选择集（各自内部 OR、二者之间 OR）；`chat` 等价 `allTools`、`pet` 只读 7 工具 + 只读 mcp search、`mail_advice` 在配置开启时等价旧名单；
  5. 12-0b 的权限交集覆盖 `api/`、`email:` 等非工具条目，显示聊天对复合工具的一次性审批语义，grant 通过不可变值 + `context.Context` 传播，复合身份/深度起算与并行隔离全部定义；12-0b 仍不随 12-0a 实施。
- **未决问题 / 风险**：12-0a 依赖基线与等价测试锁定行为；12-0b 存在对嵌套/聊天审批流程的收紧或语义固化，需独立评审确认；`pet` Profile 仍留给 `stage12-1` 消费。

> Deliverable ID：`DEL-054`（V7）
> Stage ID：`stage12-0` / Task ID：`TASK-001`（12-0a）、`TASK-002`（12-0b）
> 日期：2026-12-24
> 类型：`DESIGN`（事前设计）
> 状态声明：**设计尚未获用户批准，实施尚未授权。**

## 1. 目标与非目标

### 1.1 目标

1. 共享模型：基础工具 / 复合工具 / 功能形态；`llm` 为内部推理原语，`agent = llm + 工具集循环` 为 aichat 核心/任务 llm 步/邮件建议共同执行器，`pipeline` 可套娃基础与复合工具且兼具独立功能与 `run_pipeline` 工具双重身份。
2. **12-0a（纯规范化，先做）**：元数据、统一目录、声明式别名/能力、最小 Profile（`chat`/`pet`/`mail_advice`）、统一授权判定；严格保持现有行为、顺序、payload、别名/审批/配置门控/测试注入兼容。
3. **12-0b（复合嵌套保护，后做）**：嵌套权限交集（含非工具 allowWrite 条目与聊天审批语义）、循环/深度保护、上下文显式传播与并行隔离。
4. 12-0a 以基线/不变量/既有回归测试证明等价；12-0b 单独评审与验收。

### 1.2 非目标

- 12-0a 不改变任何工具的名称/Desc/Params/Exec/NeedApproval/顺序/payload/审批或 allowWrite 语义、不改日志与重试判定、不改嵌套语义。
- 不把 `llm`/`agent` 做成可执行工具，不重写 `aichat.go` 流式循环、`aiChatAgentWith`、`pipeline.Runner`、`aiapproval`。
- 不做动态 Profile DSL、Include/Exclude 等前瞻设计。
- 不实现桌宠（`stage12-1`）；不改前端、DB/迁移、配置与 `docs/`；不处理既有未提交改动。

## 2. 工具分层模型（共享概念）

```mermaid
flowchart TB
  subgraph SURF["功能形态（入口/界面/触发与存储）"]
    S1["AIChat 面板"]; S2["定时任务 / 触发"]; S3["/runs"]; S4["邮件 AI 建议"]; S5["桌宠（stage12-1）"]
  end
  subgraph COMP["复合工具（组合执行器，元数据描述）"]
    AG["agent = llm + 工具集循环"]
    PL["pipeline = 步骤编排（可嵌套；也是 run_pipeline 工具）"]
    RJ["run_job 复合适配器"]
  end
  subgraph PRIM["基础工具（单能力）"]
    LLM["llm（内部推理原语）"]
    RD["read 工具"]; WR["write 工具"]; EX["execute 工具"]; MCP["MCP 外部工具"]
  end
  S1 --> AG; S2 --> PL; S2 --> AG; S3 -.-> PL; S4 --> AG; S5 --> AG
  AG --> LLM & RD & WR & EX & MCP
  PL --> RD & WR & EX & MCP
  PL --> AG
  PL -->|12-0b 保护| PL
  EX --> PL
  RJ --> PL
```

12-0a 只声明模型元数据；12-0b 才实施嵌套执行保护。

## 3. 12-0a 设计（TASK-001：纯规范化，先做）

### 3.1 `aiTool` 元数据（`internal/server/tool_registry.go` 为主）

```go
type toolKind string   // primitive | composite
type toolAccess string // read | write | execute | inference
type toolSource string // builtin | synthetic | sandbox | mcp

type aiTool struct {
  Name   string
  Desc   string
  Params map[string]any
  Exec   func(s *Server, ctx iris.Context, args map[string]any) any

  Kind         toolKind
  Group        string
  Access       toolAccess
  Capabilities []string
  Source       toolSource

  // 授权语义字段：保留现状原值，不随 Access 改写
  NeedApproval bool
}
```

**`normalizeTool(tool) aiTool` 精确规则（仅补缺省，不改变已有语义）：**

1. `NeedApproval` 原样保留（不推导、不强制等于 `Access != read`）。
2. `Access` 为空时回退：`NeedApproval ? write : read`；已标注则以标注为准。
3. `Kind` 为空回退 `primitive`；`Source` 为空时若 `strings.HasPrefix(Name,"mcp_")` 则 `mcp`，否则 `builtin`。
4. `Group` 为空时若 `mcp_` 前缀则 `mcp`，否则 `other`。
5. 若 `Source == mcp` 或名称有 `mcp_` 前缀：若 `strings.Contains(Name, "search")` 则确保 `Capabilities` 含 `web.search`（**不区分 Access/NeedApproval，严格复刻旧 `web_search` 规则**）。
6. `Capabilities` 去重，保持原顺序。

**内置工具元数据基线表（逐一对应现状，含 `NeedApproval` 例外）：**

| 工具 | Group | Access | NeedApproval（现状原值） | Capabilities |
|---|---|---|---|---|
| `list_dir` | files | read | false | `files.read` |
| `read_file` | files | read | false | `files.read` |
| `search_files` | files | read | false | `files.read`, `files.search` |
| `list_tasks` | tasks | read | false | `tasks.read` |
| `list_contacts` | contacts | read | false | `contacts.read` |
| `create_task` | tasks | write | **false** | `tasks.write` |
| `write_file` | files | write | true | `files.write` |
| `update_task` | tasks | write | true | `tasks.write` |
| `delete_task` | tasks | write | true | `tasks.write` |
| `list_events` | events | read | false | `events.read` |
| `list_jobs` | jobs | read | false | `jobs.read` |
| `create_job` | jobs | write | true | `jobs.write` |
| `update_job` | jobs | write | true | `jobs.write` |
| `delete_job` | jobs | write | true | `jobs.write` |
| `notify_user` | notify | write | true | `notify.write` |
| `send_email` | notify | write | true | `notify.write`, `email.send` |
| `reindex_files` | index | write | true | `index.write` |
| `reindex_status` | index | read | false | `index.read` |
| `run_pipeline` | agent | execute | true | `pipeline` |
| `run_job` | agent | execute | true | `job` |
| `run_code` | sandbox | execute | true | `sandbox`（Source=sandbox，条件注册） |
| `remember` | memory | write | **false** | `memory.write` |
| `update_memory` | memory | write | **false** | `memory.write` |
| `recall` | memory | read | false | `memory.read` |
| `forget` | memory | write | **false** | `memory.write` |
| `query_activity` | activity | read | false | `activity.read` |
| `update_state` | agent | write | **false** | `agent.state`（任务作用域合成；见 §3.2） |

- `create_task`/`remember`/`update_memory`/`forget`/`update_state` 是既有“无审批写工具例外”；12-0a **不修改**其 `NeedApproval`（改变审批属行为变更，不在本阶段）。
- 内部描述独立结构（**不是 `aiTool`，无 `Exec`，不进入 `Ordered`/`ByName`/模型 payload**）：

```go
type toolDescriptor struct {
  Name         string
  Desc         string
  Kind         toolKind   // primitive | composite
  Access       toolAccess
  Group        string
  Capabilities []string
}
// toolCatalog().Internal:
//   llm:   {Kind:primitive, Access:inference, Group:model, Capabilities:["llm"]}
//   agent: {Kind:composite, Access:read,        Group:agent, Capabilities:["agent"]}
```
- `run_pipeline`/`run_job` 的 `aiTool` 同时标 `Kind=composite`、`Access=execute`，是真实的对外工具适配器。

### 3.2 统一目录与查找

```go
type toolCatalogView struct {
  Ordered  []aiTool                   // 模型可执行工具，顺序与现 allTools() 完全一致
  ByName   map[string]aiTool          // 仅 Ordered（不含 Internal）
  Internal map[string]toolDescriptor  // llm/agent 仅元数据
}
func (s *Server) toolCatalog() toolCatalogView
```

- `Ordered` 顺序 = `aiTools` → `pipelineTool()` → `runJobTool()` → `codeTool()`（若启用）→ `mcpTools`；每项经 `normalizeTool`；每次调用重建，避免测试改 `mcpTools`/`codeSandbox` 后缓存失效。
- `allTools()` 返回 `Ordered`；`aiToolByName(name)` 只查 `ByName`（与现状一致：未知名称及 `llm`/`agent`/`update_state` 等不在 `allTools` 的名称返回 `nil`）；`execAITool`/`checkToolAllowWrite`/`authorizeTool` 永不接触 `Internal`。
- `scheduledAgentTools(names, rctx)` 基于 `Ordered` 过滤（保持名单顺序、跳过缺失）；`rctx.JobID > 0` 时末尾追加 `normalizeTool(updateStateTool())`；`update_state` **不加入** `Ordered`/`ByName`，保持“`aiToolByName("update_state")==nil`”与既有行为不变（其元数据用于不变量测试/后续展示）。
- 现有测试直接注入的 `s.mcpTools`（未写新字段）经 `normalizeTool` 自动获得 `Source=mcp`、`Group=mcp`、`Capabilities` 含 `web.search`（若名称含 `search`）、`Access=NeedApproval?write:read`，既有测试无需修改。
- `aiToolsPayload` 不变（只读 Name/Desc/Params）。

### 3.3 声明式别名与能力

```go
var toolAliases = map[string]toolAliasSpec{
  "web_search": {Capabilities: []string{"web.search"}},
  "files":      {Names: []string{"read_file", "write_file", "search_files", "list_dir"}},
  "sandbox":    {Names: []string{"run_code"}},
}
```

- `expandToolAliases(names)`：基于 `Ordered`：普通名称 trim 后原样保留（未知不吞）；`files`/`sandbox` 按 `Names` 找存在工具；`web_search` 按能力 `web.search`（由 §3.1 第 5 条按旧规则注入，因此含非只读 `mcp_*search*` 工具，与旧逻辑一致）；去重、保持首次出现顺序；空输入返回 `nil`。
- `allowWriteAllows`、`hasToolAlias` 委托新实现；删除局部 `fileToolNames`。
- MCP 初始化时除元数据外不改变 `mcpToolNeedsApproval` 结果：`NeedApproval = mcpToolNeedsApproval(...)` 原样保留，`Access = NeedApproval ? write : read`；旧 `initMCPTools` 行为等价。

### 3.4 工具 Profile（精确过滤语义）

```go
type toolProfile struct {
  AllowAccess  map[toolAccess]bool // 硬约束：必须允许 tool.Access
  Sources      []string            // 硬约束：非空时 tool.Source 必须在列
  Groups       []string            // 选择集（与 Capabilities 之间 OR）
  Capabilities []string            // 选择集（与 Groups 之间 OR）
}
var toolProfiles = map[string]toolProfile{
  "chat":        {AllowAccess: {read, write, execute}}, // 无 Sources/Groups/Capabilities → 全部 Ordered = allTools()
  "pet":         {AllowAccess: {read}, Groups: ["files", "tasks", "jobs", "memory", "activity"], Capabilities: ["web.search"]},
  "mail_advice": {AllowAccess: {read, write}, Sources: ["mcp"], Capabilities: ["web.search"]},
}
```

精确语义：

```
selected(tool) =
  AllowAccess[tool.Access] == true
  && (len(Sources)==0 || contains(Sources, tool.Source))
  && ( (len(Groups)==0 && len(Capabilities)==0)
       || contains(Groups, tool.Group)
       || intersects(Capabilities, tool.Capabilities) )
```

- `toolsForProfile(name)` 返回 `Ordered` 中满足上述条件的子序列（保持 `Ordered` 顺序）。
- `chat` = `allTools()`（Ordered 中无 inference 工具）。
- `pet` = `Access==read` 且（Group ∈ {files,tasks,jobs,memory,activity} 或 能力含 `web.search`）：
  - 内置顺序（按 `Ordered` 实际顺序）：`list_dir`, `read_file`, `search_files`, `list_tasks`, `list_jobs`, `query_activity`, `recall`；
  - 末尾 MCP 顺序：只读的 `mcp_*` 且能力含 `web.search`（非只读 MCP search 为 `Access=write`，被硬约束排除）；不含任何 write/execute 工具（含无审批写工具 `create_task`/`remember`/`update_memory`/`forget`）。
- `mail_advice`：`mailAdviceToolNames()` 保留 `if !UseWebSearch() { return nil }`，否则取 `toolsForProfile("mail_advice")` 的名称（`Sources=mcp` 且能力 `web.search`；允许 read/write，包含非只读 MCP search，与旧规则逐项一致；顺序为 `Ordered` 顺序，旧实现也是 `allTools` 顺序）。
- `scheduled` 不做固定 Profile：任务 `ToolNames` 经 alias 展开后由 `toolsByNames` 从 `Ordered` 取对象（保持原顺序/跳过缺失），行为不变。

### 3.5 统一授权判定（12-0a 严格等价）

```go
type toolGrant struct {
  AllowWrite    []string // 静态预授权（原样含别名、api/...、email:...）
  AllowApproval bool     // 仅对话入口为 true
}
type toolAuthDecision int
const (
  toolAuthAllow toolAuthDecision = iota
  toolAuthNeedApproval
  toolAuthDeny
)
func (s *Server) authorizeTool(tool aiTool, grant toolGrant) (toolAuthDecision, string)
```

**判定规则（按现行为：以 `NeedApproval` 为准，不由 `Access` 推导）：**

1. `tool.Access == toolAccessInference`（防御性拒绝；正常仅 Internal 描述有该值且不会传入）→ `toolAuthDeny`，错误文案固定 `tool "..." is internal and cannot be invoked`。
2. `!tool.NeedApproval` → `toolAuthAllow`（包括 read 工具与无审批写工具 `create_task`/`remember`/`update_memory`/`forget`/`update_state`，与现行为一致）。
3. `tool.NeedApproval && s.allowWriteAllows(grant.AllowWrite, tool.Name)` → `toolAuthAllow`。
4. `tool.NeedApproval && grant.AllowApproval` → `toolAuthNeedApproval`。
5. 其余 → `toolAuthDeny`，错误文案固定 `write tool %q must be listed in allowWrite`（`%q` 为工具名，与现状一致）。

- 调用方迁移（仅替换判断实现，不改语义）：
  - `ai.go:runToolWithApproval`：`tool == nil` 沿旧路径（unknown tool → `execAITool` 返回错误）；否则 `authorizeTool(tool, {AllowApproval:true})`：`Allow` 直接执行，`NeedApproval` 走现审批协调器，`Deny` 按原行为处理（正常不会出现，因为 AllowApproval=true 覆盖所有 NeedApproval 工具；inference 不在可查找目录）。
  - `pipeline.go:execPipelineTool`：`authorizeTool(tool, {AllowWrite: def.AllowWrite})`；`Deny` 返回 `write tool %q must be listed in allowWrite`（与现状一致）。
  - `aijob_exec.go:defHasWrite`、`aijob_target.go:checkToolAllowWrite` 继续按 `NeedApproval`（或 `authorizeTool` 同一判定）保持语义不变；`aijob_target.go` 的 `scheduledJobBlacklist` 不改。
  - `aitools.go:execAITool` 日志级别与 `aiTools` 的 `defHasWrite`/重试判定继续按 `NeedApproval`（与现状一致）。
- **12-0a 不做**：不引入嵌套 Stack/Depth、不做权限交集、不修改 `pipeline.RunContext`、不改 `execAITool`/签名。

### 3.6 行为等价与兼容

- 既有测试不改：`NeedApproval` 保留、`aiToolByName` 语义不变、测试注入 MCP 由 normalize 兜底、`mailAdviceToolNames` 保留配置门控与旧结果、`scheduledJobBlacklist`/`validateAIJobDefinition` 不变。
- 实施时须从改动前代码生成并纳入测试基线：`allTools()` 名称顺序、`aiToolsPayload(allTools())` 完整 JSON 快照（Name/Desc/Params）、`mailAdviceToolNames` 结果、别名展开结果；测试与快照对比证明等价。

## 4. 12-0b 设计（TASK-002：复合嵌套保护，后做）

> 仅在 12-0a 实施完成并通过验收后，另行设计审查与实施授权才可开始；本节为目标设计。

### 4.1 不可变 grant 与传播载体

```go
const maxToolCompositionDepth = 4

type toolGrant struct {
  Profile       string          // chat | pet | mail_advice | scheduled | pipeline
  AllowTools    map[string]bool // 展开后的具体工具名集合（交集用）
  AllowEntries  map[string]bool // 精确字符串项：api/<path>、email:<地址>（交集用）
  AllowApproval bool            // 仅 chat 根入口允许审批
  Stack         []string        // 不可变快照；子级 append 到新切片，绝不修改父切片
  Depth         int             // 根入口为 0
}
```

- **禁止把 Stack/Depth 存进共享 `pipeline.RunContext`**（`Runner` 同层并行步骤共享同一指针，见 Discovery §2.5）。grant 以不可变值传递：`context.Context` 携带 `withToolGrant(ctx, grant)` / `toolGrantFromContext(ctx)`；进入 `iris.Context` 时由 `withToolContext` 复制到 `ictx.Values()`；每次调用派生 `childGrant = copy(parent); child.Stack = append(copy(parent.Stack), childID); child.Depth = parent.Depth+1`。
- 并行步骤各自从父 grant 派生独立子切片，互不共享可变状态；`go test -race` 覆盖同层并行复合步骤。

### 4.2 复合身份、深度起算与循环检测

- 根入口：`chat` → `agent:chat`、`mail_advice` → `agent:mail_advice`、`pet` → `agent:pet`、定时任务执行 → `job:<jobID>`；根 `Depth=0`、`Stack=[rootID]`。
- 复合工具进入子级时压入标识：
  - `run_pipeline` / pipeline 执行：`pipeline:<fingerprint>`，`fingerprint = sha1Hex(json.Marshal(defToRun))`（对规范化后的 Definition 的 JSON 取 SHA1；空 Name 也有稳定值；同一定义递归必命中同一标识；不同定义不误判循环）；
  - `run_job`：`job:<jobID>`（随后按目标进入 `pipeline:<fingerprint>` 或 `agent:job:<jobID>`）；
  - pipeline `llm` 步/任务 agent：`agent:<pipelineFingerprint>:<stepID>` 或 `agent:job:<jobID>:<stepID>`；`/api/pipeline/run` 直接入口根为 `pipeline:<fingerprint>`。
- 进入子复合前检查：`contains(parent.Stack, childID)` → `Deny`，文案 `composite cycle detected: <chain>`；`newDepth = parent.Depth+1 > 4` → `Deny`，文案 `composite depth limit exceeded (4)`；否则子 grant 携带新 Stack/Depth。根（Depth 0）→ 第 1 层（Depth 1）… 第 4 层（Depth 4）允许，第 5 层（Depth 5）拒绝。
- 定时任务 `scheduledJobBlacklist` 保持生效（现有校验仍拒绝 `run_pipeline`/`run_job` 等），与栈保护并存。

### 4.3 权限继承与作用域 grant（V7：关闭 B-01 与 B-02）

**原则：`with.tools` 是「某个 llm 步的局部静态预授权」，不是整份定义的全局预授权；`AllowWrite` 是定义级预授权。两者作用域分离，嵌套复合调用再与父 grant 取交集。**

- **定义级作用域 helper**（仅用于根模式执行某份定义自己的步骤）：
  - `toolStepGrant(def)`（供该定义的 `tool/<name>` / `api/<path>` 步骤）：
    - `AllowTools = expanded(def.AllowWrite 的工具项/别名)`（**不含**任何 `llm` 步 `with.tools`）；
    - `AllowEntries = nonToolEntries(def.AllowWrite)`（精确 `api/<path>`、`email:<地址>`）。
  - `llmStepGrant(def, step)`（仅供该定义的某一个 `llm` 步的 agent）：
    - `AllowTools = expanded(def.AllowWrite 工具项 ∪ step.with.tools 工具名)`（保持现有 `mergeAllowWrite(def.AllowWrite, step.tools)` 语义，仅该步生效）；
    - `AllowEntries = nonToolEntries(def.AllowWrite)`。
  - 由此：`def.AllowWrite=[]`、`llm` 步 `with.tools=["write_file"]` 时，该 `llm` 步 agent 可调用 `write_file`，但同定义的 `tool/write_file` 步骤仍被拒绝（**关闭 B-02**）。

- **根模式入口**（用户/任务/API 直接授权整份定义；该定义自己的步骤按上面两个 helper 取 grant）：

| 入口 | Profile | 自身步骤 grant | AllowApproval |
|---|---|---|---|
| chat | `chat` | 根 chat grant：`AllowTools/AllowEntries` 为空（静态无预授权） | true |
| scheduled 任务根 | `scheduled` | 根模式执行 `jobDef`：`tool/api` 步骤用 `toolStepGrant(jobDef)`，`llm` 步（含超时/重试）用 `llmStepGrant(jobDef, step)` | false |
| `/api/pipeline/run` 根 | `pipeline` | 根模式执行 `def`：同上（`llm` 步 `with.tools` 保留，修复 B-01；不影响 `tool/` 步骤，修复 B-02） | false |
| chat 批准 `run_pipeline` | `pipeline` 根模式 | 根模式执行 `args` 中的 `def`：`tool/api` 步骤 `toolStepGrant(def)`，`llm` 步 `llmStepGrant(def, step)` | false（审批已完成） |
| chat 批准 `run_job` | `scheduled` 根模式 | 根模式执行 `run_job` 目标任务归一化后的 `jobDef`：同上（修复 B-01；`tool/` 步骤不继承 `with.tools`，修复 B-02） | false（审批已完成） |
| pet / mail_advice | `pet` / `mail_advice` | 空集（且 Profile 不允许 execute，无法进入 pipeline/job） | false |

- **嵌套复合调用（由正在运行的 agent 通过 `run_pipeline`/`run_job` 调用子复合）**：设调用时当前有效 grant 为 `G`（来自 `toolStepGrant`/`llmStepGrant` 或外层子 grant），子定义自己的步骤 grant 为上面的 `toolStepGrant(childDef)`/`llmStepGrant(childDef, step)`，则子级实际生效 grant 对每一步取交集：
  - `child tool/api step`：`AllowTools = G.AllowTools ∩ toolStepGrant(childDef).AllowTools`；`AllowEntries = G.AllowEntries ∩ toolStepGrant(childDef).AllowEntries`；
  - `child llm step agent`：`AllowTools = G.AllowTools ∩ llmStepGrant(childDef, step).AllowTools`；`AllowEntries = G.AllowEntries ∩ llmStepGrant(childDef, step).AllowEntries`；
  - 即：子复合自身的 `with.tools`/`allowWrite` 只有在父 `G` 已包含对应条目时才生效，**不能借嵌套提权**；子级再嵌套第三层时继续用其当前步 grant 取交集。
- **严格交集**：`AllowTools` 按展开后的具体工具名比较；`AllowEntries` 按精确字符串比较（`api/<path>`、`email:<地址>` 不得绕过交集）；`authorizeTool` 使用 `AllowTools`，`resolveAPIRequest`/`emailRecipientAllowed` 读取由 `AllowTools ∪ AllowEntries` 重建的 `jobAllowWrite` 列表。
- **聊天对复合工具的一次性审批**：chat 调用 `run_pipeline`/`run_job` 且用户批准后，以**根模式**执行该复合工具（即按上表使用定义自身作用域的 grant，而不是与 chat 空 grant 求交），从而保持现有“一次审批后定义内 `tool/`、`api/`、`email:` 与各 `llm` 步 `with.tools` 均可按定义声明执行”的体验；但从该定义内部再嵌套调用其它复合工具时，按嵌套交集规则受当前步骤 grant 约束；用户拒绝/超时则不执行。
- `pet`/`mail_advice` 父 grant 为空集 → 无法调用 `run_pipeline`/`run_job`（Profile execute 不可用且 grant 为空）；其内部任何写工具均被拒绝。
- **函数/上下文桥接清单（修改点）**：
  - 新增 `withToolGrant/toolGrantFromContext`；`withToolContext` 从 `ctx` 取 grant 写入 `ictx.Values()`；`execPipelineTool` 从 `ctx`/`ictx` 读取当前步 grant 调用 `authorizeTool(tool, grant)`；
  - `ai.go:runToolWithApproval` 使用根 chat grant；chat 批准 `run_pipeline`/`run_job` 后以根模式调用 `execRunPipeline`/`execRunJob`（无需先构造并集 grant）；
  - `pipeline.go`：`runPipeline` 增加运行模式/grant 上下文参数（`rootDefMode bool` 或 `rootGrant + nestedCeiling *toolGrant`；**不改 `pipeline.RunContext` 结构**），并在调度每个步骤时按 `toolStepGrant`/`llmStepGrant` 及嵌套 ceiling 计算步 grant；
  - `pipeline_http.go:handlePipelineRun` 以根模式调用 `runPipeline`（使 `/api/pipeline/run` 的 `with.tools` 保留且不泄漏到 `tool/` 步骤）；
  - `ai.go`/`aitools.go`：chat 批准的 `execRunPipeline`/`execRunJob` 以根模式进入；`run_pipeline`/`run_job` 被普通 agent 调用时读取当前 grant 作为嵌套 ceiling；
  - `aijob_trigger.go`/`aijob_exec.go`/`aijob_target.go`：任务执行（`runAIJobOnce`→`runPipeline`）以根模式执行 `jobDef`；`execRunJob` 从目标任务解析 `jobDef` 以根模式执行；
  - `aijob_agent.go`：`aiChatAgentWith/execAgentTool` 的 `agentOptions` 携带当前 grant；`execPipelineLLM` 以 `llmStepGrant`（根模式）或与父 ceiling 交集（嵌套模式）派生 agent grant；`execAITool` 不承担权限判定。
- **错误文案**：工具授权拒绝统一沿用 12-0a 文案 `write tool %q must be listed in allowWrite`（不新增/不破坏既有断言）；复合进入保护新增 `composite cycle detected: <chain>`、`composite depth limit exceeded (4)`；复合工具自身被 Profile/父 grant 拒绝时仍由 `authorizeTool` 返回 `write tool "run_pipeline" must be listed in allowWrite`（或对应工具名）。

## 5. 实施边界与门禁

| 任务 | 文件 | 门禁 |
|---|---|---|
| TASK-001 / 12-0a | `internal/server/aitools.go`（aiTool 字段/additive 标注、normalize 调用、日志不变）、`tool_registry.go`（新增：枚举/normalize/catalog/别名/Profile/authorizeTool）、`aitools_mcp.go`（catalog 委托、MCP normalize 兼容测试注入）、`aitool_alias.go`（声明式别名委托）、`aijob_agent.go`（catalog 过滤）、`ai.go`/`pipeline.go`/`aijob_exec.go`/`aijob_target.go`（仅授权判定委托，错误/行为不变）、`aicode.go`/`aimemory.go`/`aiactivity.go`/`aistate.go`（元数据标注）、`mail_advice.go`（Profile + 保留 UseWebSearch 门控）、`tool_registry_test.go`（新增 A 组测试与基线快照）、`CHANGELOG.md` | 设计审查→用户批准→单独实施授权；验收后可进入 `stage12-1` |
| TASK-002 / 12-0b | `tool_registry.go`、`ai.go`、`pipeline.go`、`aijob_agent.go`、`aijob_exec.go`/`aijob_target.go`、`aitools.go`（run_pipeline/run_job 适配器）、测试 `tool_registry_test.go` B 组 + `go test -race` | 12-0a 验收后独立设计复核/批准与实施授权；不随 12-0a 实施 |

不修改前端、DB/迁移、配置与 `docs/`；不触碰既有未提交改动。

## 6. 验收标准

### 12-0a
1. 基线等价：`allTools()` 名称顺序、`aiToolsPayload(allTools())` JSON、别名展开结果、`mailAdviceToolNames`（含 `UseWebSearch=false`）与实施前逐项一致；既有测试全部通过。
2. 元数据表与 §3.1 一致（含无审批写工具例外）；`NeedApproval` 全部保持原值；`aiToolByName` 对未知及 `llm`/`agent`/`update_state` 仍返回 `nil`；测试注入的 `mcpTools` 经 normalize 后别名/Profile 结果与旧行为一致。
3. Profile：`chat`==`allTools()`；`pet` 严格等于 §3.4 列表且无 write/execute；`mail_advice` 在门控开启时等于旧名单、关闭时为空。
4. 授权矩阵精确等价（`NeedApproval` 驱动；`inference` Deny 文案固定）；`execAITool` 日志/审计/限长与 `defHasWrite`/黑名单不变。
5. `go test ./internal/server/ ./internal/config/... ./internal/pipeline/...`、`go build ./...` 通过；无前端/DB/配置/嵌套行为变更。

### 12-0b（后续单独验收）
1. 根/子复合身份、深度 0→4 允许/5 拒绝、A→B→A 真实嵌套拒绝，错误文案确定。
2. 权限按作用域隔离：`toolStepGrant(def)`（仅 `AllowWrite`）用于 `tool/`/`api/` 步骤，`llmStepGrant(def, step)`（`AllowWrite ∪ step.with.tools`）仅用于该 `llm` 步 agent；根模式入口（scheduled/API/chat 审批 `run_pipeline`/`run_job`）按定义自身作用域授权；嵌套子复合每一步与父 grant 取交集不可提权；`with.tools` 不得泄漏到同定义 `tool/` 步骤；`pet`/`mail_advice` 写/执行全拒；TR-B01 期望唯一确定。
3. 同层并行复合步骤无数据竞争（`-race`）、grant 隔离；单层调用与定时任务黑名单行为不变。

## 7. 风险、回滚与后续

- 12-0a 风险：少量行为漂移 → 基线快照 + 既有回归锁定；回滚为纯代码重构，无数据/配置副作用。
- 12-0b 风险：嵌套权限交集与聊天审批一次性授权是对嵌套路径的行为收紧/固化，可能拒绝历史复杂嵌套任务 → 设计评审确认、错误文案明确、独立验收。
- 后续：`stage12-1` 消费 `pet` Profile 与 `authorizeTool`；12-0b 完成后复合工具可按受控权限嵌套。

## 变更记录

- V1（2026-12-24）：初版设计（元数据、目录、别名、Profile、统一授权）。
- V2（2026-12-24）：加入基础/复合工具/功能形态分层模型、`Kind/inference/Exposable`、嵌套保护。
- V3（2026-12-24）：按用户确认拆为 12-0a（纯规范化）与 12-0b（嵌套保护），收敛 Profile。
- V4（2026-12-24）：按独立设计审查 `DEL-056` 的 F-01~F-13 修订：Access 与 NeedApproval 解耦并列出无审批写工具例外；取消 Exposable，内部 llm/agent 改用独立 descriptor 且 aiToolByName 不包含；保留 web_search 旧匹配与 mail_advice UseWebSearch 门控；normalize 兜底测试注入 MCP；补全工具元数据表/run_code/sandbox/update_state 处理；明确 Profile 过滤公式；明确 inference 授权拒绝文案；12-0b 改用不可变 grant + 显式身份/深度/桥接/聊天审批快照/非工具 allowWrite 交集。待第 2 轮独立审查。
- V5（2026-12-24，小修）：按实施基线核对，将 §3.4 `pet` 内置工具顺序改为实际 catalog 顺序（`query_activity` 在 `recall` 前）；其余设计不变（第 2 轮审查 `DEL-057` 已 PASS 12-0a，本小修已记录于实施报告）。
- V6（2026-12-24，12-0b 修订，关闭 B-01）：新增 `staticPreauth(def)`（`AllowWrite` 工具展开 ∪ 所有 `llm` 步 `with.tools` 展开 + 非工具项），统一用于 scheduled 根、`/api/pipeline/run` 根与 chat 审批 `run_pipeline`/`run_job` 的一次性子 grant；嵌套子复合仍与父 grant 取交集；同步 §6 验收标准。仅修订 12-0b 设计，12-0a 已冻结内容不变（V5 已基线）。
- V7（2026-12-24，12-0b 修订，关闭 B-02）：用作用域分离取代 `staticPreauth` 并集——`toolStepGrant(def)` 只含 `AllowWrite`（用于 `tool/`/`api/` 步骤），`llmStepGrant(def, step)` 含 `AllowWrite ∪ step.with.tools`（仅用于该 `llm` 步 agent）；根模式入口按定义自身作用域授权，嵌套子复合按步与父 grant 取交集；补充 `pipeline_http.go`/`aijob_trigger.go`/`aijob_exec.go` 桥接点与错误文案边界；同步 §6 验收标准。仅修订 12-0b 设计。
