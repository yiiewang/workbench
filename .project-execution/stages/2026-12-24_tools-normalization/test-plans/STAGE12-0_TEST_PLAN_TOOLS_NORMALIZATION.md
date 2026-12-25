# STAGE12-0 Test Plan：tools 体系规范化测试计划

## 首屏摘要（面向人）

- **一句话结论**：A 组（12-0a）用**实施前生成的基线快照** + 不变量测试 + 既有回归证明“严格行为不变”；B 组（12-0b）定义确定性断言覆盖权限交集、循环/深度、并发隔离与聊天审批，分别执行/门禁。
- **当前状态**：测试设计 V4（按 `DEL-056` 审查意见修订），**尚未执行**；执行需 `L2-TEST-EXEC` 授权（12-0b 另行授权）。
- **需要你做什么**：审阅测试设计；批准设计与实施后授权测试执行。
- **关键要点**：
  1. 新增 `internal/server/tool_registry_test.go`（对应 `tool_registry.go`），使用 testify；
  2. 实施前**先采集基线**：`allTools()` 名称顺序、`aiToolsPayload` 全量 JSON 快照、别名展开、`mailAdviceToolNames`（开/关配置）；作为测试夹具提交，不得实施后重写基线；
  3. 既有测试不改语义；测试注入的裸 MCP 工具靠 `normalizeTool` 兜底；
  4. A 组不测嵌套保护；B 组覆盖真实嵌套入口、并行同层 `-race`、非工具 allowWrite 交集。
- **未决问题 / 风险**：无；基线采集必须在改代码前完成并记录在实施报告中。

> Deliverable ID：`DEL-055`（V6）
> Stage ID：`stage12-0` / Task ID：`TASK-001`（12-0a）、`TASK-002`（12-0b）
> 日期：2026-12-24

## 1. 测试目标与追溯链

### A 组：12-0a（必须先通过）

| 需求 / 不变量 | 测试目标 | 场景 | 用例 | 目的 | 关键断言 | 当前结果 |
|---|---|---|---|---|---|---|
| 目录/顺序与旧实现完全一致 | 基线等价 | `allTools()` 名称顺序、数量、`update_state` 不在目录 | TR-A01 | 防顺序/成员漂移 | 与实施前基线完全相等；名称唯一；`aiToolByName` 未知/`llm`/`agent`/`update_state` 返回 nil | `NOT EXECUTED` |
| payload 与 schema 不变 | 基线等价 | `aiToolsPayload(allTools())` 全量 JSON | TR-A02 | 防 Desc/Params 漂移 | JSON 与实施前基线逐字节一致（忽略测试环境差异时按固定序列化） | `NOT EXECUTED` |
| 元数据表逐项正确 | 元数据 | §3.1 表全部工具（含无审批写工具、run_code、update_state、MCP 注入） | TR-A03 | 防错标 Access/Group/Capabilities | 每项与设计表一致；`NeedApproval` 原值保留（不强制等于 Access） | `NOT EXECUTED` |
| 别名展开等价 | 别名兼容 | `files`/`web_search`/`sandbox`/未知/重复/空白/空输入；非只读 MCP search；大小写与子串边界 | TR-A04 | 防 web_search 等规则变化 | 输出与实施前基线逐项一致；非只读 `mcp_*search*` 仍被 `web_search` 命中；`mcp_other_fetch` 不命中 | `NOT EXECUTED` |
| Profile 精确结果与顺序 | Profile 单一来源 | `chat`/`pet`/`mail_advice`/显式白名单；注入 MCP | TR-A05 | 防写/执行工具进入只读场景、防顺序不确定 | `chat` 名称序列 == `allTools()`；`pet` 严格等于设计 §3.4 顺序且无 write/execute；`mail_advice` 开/关配置与旧名单一致 | `NOT EXECUTED` |
| 授权矩阵精确等价 | 授权集中判定 | read、无审批写工具、NeedApproval+allowWrite、NeedApproval+审批、NeedApproval 拒绝、inference | TR-A06 | 防审批/allowWrite/日志语义变化 | 决策枚举与错误文案逐字匹配设计 §3.5；`create_task`/`remember`/`update_memory`/`forget` 仍 Allow；inference 固定 Deny 文案 | `NOT EXECUTED` |
| 调度装配/黑名单/重试判定不变 | 回归边界 | `scheduledAgentTools`、`validateAIJobDefinition`、`defHasWrite` | TR-A07 | 防任务工具/黑名单/重试行为变化 | 名单顺序与追加 `update_state` 不变；6 项黑名单经校验入口仍拒绝；`defHasWrite` 仍按 `NeedApproval` | `NOT EXECUTED` |
| 参数级预授权回归 | 非工具 allowWrite | `send_email` 的 `email:<地址>`、非 GET `api/<path>` | TR-A08 | 防迁移授权实现破坏旧逻辑 | 未授权拒绝/已授权放行，错误文案与现状一致 | `NOT EXECUTED` |
| 复合描述元数据 | 分层模型 | `Internal` 中 `llm`/`agent`，`run_pipeline`/`run_job` | TR-A09 | 防内部描述进入可执行目录 | `Internal` 字段符合设计；`llm`/`agent` 不在 Ordered/ByName/payload/Profile；`run_pipeline`/`run_job` `Kind=composite, Access=execute` | `NOT EXECUTED` |
| 既有回归/构建 | 回归 | 现有 server/config/pipeline 测试 + 构建 | TR-A10 | 防隐藏回归 | `go test`/`go build` 退出码 0 | `NOT EXECUTED` |

### B 组：12-0b（12-0a 验收后单独执行）

| 需求 / 不变量 | 测试目标 | 场景 | 用例 | 目的 | 关键断言 | 当前结果 |
|---|---|---|---|---|---|---|
| 嵌套权限交集不提权 | 复合授权继承 | 工具项 + `api/`/`email:` 条目；各入口父 grant；聊天一次性审批；mergeAllowWrite | TR-B01 | 防提权、防误拒现有能力 | 见 §3 TR-B01 确定性期望 | `NOT EXECUTED` |
| 身份/循环/深度 | 复合调用栈 | 真实入口自递归、A→B→A、深度 0..5、空名称/同名定义指纹、run_job 嵌套 | TR-B02 | 防无限递归与误判 | 与设计 §4.2 一致；错误文案确定 | `NOT EXECUTED` |
| 并发隔离 | 并行同层步骤 | 同一 pipeline 同层两个并行复合步骤 + `-race` | TR-B03 | 防串栈/竞争 | 无 data race、各自 grant 独立 | `NOT EXECUTED` |
| 既有行为保持 | 单层/黑名单 | 普通单层调用、定时任务黑名单、既有测试 | TR-B04 | 防保护逻辑误伤 | 单层行为不变；黑名单仍生效；全套测试通过 | `NOT EXECUTED` |

## 2. 测试资产与基线

- 新增：`internal/server/tool_registry_test.go`（A 组 TR-A01~A09；B 组 TR-B01~B03 后续补充）。
- 基线夹具（实施前生成，纳入代码评审/实施报告）：
  1. `allTools()` 名称序列快照（含启用/未启用 `run_code`）；
  2. `aiToolsPayload(allTools())` 完整 JSON（Name/Desc/Params）快照；
  3. `expandToolAliases` 多组输入输出快照（`files`、`web_search`、`sandbox`、混合/未知/空白/重复/空）；
  4. `mailAdviceToolNames()` 在 `WebSearch=true/false` 下快照（含只读与非只读 MCP search、非 search MCP）。
- 既有：`internal/server/*_test.go`（TR-A10 回归；不修改既有断言；测试注入裸 MCP 工具由 `normalizeTool` 兜底）。
- 前端：无改动，不新增测试。

## 3. 用例设计

### TR-A01 目录/顺序与查找
- 断言 `Ordered` 名称序列与基线快照完全一致、无重复；`allTools()` 返回同一序列；
- `ByName` 仅包含 `Ordered`；`aiToolByName("missing"|"llm"|"agent"|"update_state") == nil`；
- `Internal` 含 `llm`/`agent` 描述（结构见设计 §3.1）。

### TR-A02 payload 全量等价
- 重新生成 `aiToolsPayload(s.allTools())` 与基线 JSON 快照逐字段比较（用 JSON 规范序列化后比较字符串）；断言 NotContains 元数据字段（如 `access`/`kind` 不进入 payload）。

### TR-A03 元数据表
- 表驱动逐项断言设计 §3.1 全部工具 `(Group, Access, NeedApproval, Capabilities, Source)`；
- 特别断言：`create_task/remember/update_memory/forget/update_state` `NeedApproval=false` 且 `Access=write`；`write_file/update_task/.../run_pipeline/run_job/run_code` `NeedApproval=true`；`run_code` Group=sandbox、Source=sandbox；
- 注入裸 MCP 工具 `aiTool{Name:"mcp_exa_web_search"}` 后 normalize 结果：`Source=mcp, Group=mcp, Access=read, NeedApproval=false, Capabilities⊇{web.search}`；`mcp_other_fetch` 无 `web.search`；
- 断言不存在“NeedApproval 必须等于 Access!=read”的强制关系（即 `create_task` 等保持 false）。

### TR-A04 别名等价
- 与基线快照逐项比较：
  - `files` → 四工具中存在的（定义顺序）；
  - `sandbox` → `run_code`（按 ready 状态）；
  - `web_search` → 所有 Ordered 中 `mcp_` 前缀且名称含 `search` 的工具（**包括 NeedApproval=true 的非只读 MCP search**），顺序同 Ordered；
  - 大小写/子串：`mcp_x_WEB_SEARCH`、`mcp_x_search`、`mcp_x_fetch` 按旧规则（区分大小写、含子串）断言；
  - 空白项 trim、重复去重、未知名称保留、空输入 `nil`；
  - `allowWriteAllows`/`hasToolAlias` 结果与旧语义一致。

### TR-A05 Profile
- `chat`：名称序列 == `allTools()`；
- `pet`：严格等于基线 `Ordered` 中满足 `Access=read` 且（Group∈指定组 或 能力含 `web.search`）的子序列（预期内置 7 项 + 只读 MCP search；不含 `create_task/remember/update_memory/forget/write_file/run_pipeline/run_job/run_code`）；断言顺序与 Ordered 一致；
- `mail_advice`：`UseWebSearch=true` 时名称序列 == `Ordered` 中 `Source=mcp` 且能力含 `web.search` 的工具（含非只读）；与基线一致；`UseWebSearch=false` 时 `mailAdviceToolNames()` 必须为空；
- 显式白名单：`toolsByNames(["read_file","mcp_x","missing"])` 跳过缺失、保持输入顺序；
- `update_state` 不出现在任何 Profile/Ordered。

### TR-A06 授权矩阵
- `authorizeTool(tool, toolGrant{...})` 表驱动精确断言决策与错误文案：
  - read 工具 → Allow；
  - 无审批写工具（`create_task` 等）→ 空 allowWrite + AllowApproval=false 也 Allow；
  - NeedApproval 工具 + `allowWrite` 含具体名/别名 → Allow；
  - NeedApproval 工具 + 空 allowWrite + AllowApproval=true → NeedApproval；
  - NeedApproval 工具 + 空 allowWrite + AllowApproval=false → Deny + `write tool "..." must be listed in allowWrite`；
  - 构造 `Access=inference` 的测试工具 → Deny + `tool "..." is internal and cannot be invoked`。
- 复用/补充现有审批测试：对话写工具仍弹审批、读/无审批写在对话直接执行；`execAITool` 日志分支仍按 `NeedApproval`（不按 Access）；`defHasWrite` 仍把 `create_task` 等视为无写工具（与现状一致）。

### TR-A07 调度与校验
- `scheduledAgentTools(names, rctx)`：名称顺序/缺失跳过/`rctx.JobID>0` 追加 `update_state`（且其元数据经 normalize 为 Group=agent、Access=write、NeedApproval=false、Source=synthetic、Capabilities 含 `agent.state`）；`JobID==0` 不追加；
- 调用 `validateAIJobDefinition` 覆盖 `scheduledJobBlacklist` 6 项（`tool/run_pipeline`、`tool/run_job`、`tool/create_job`、`tool/update_job`、`tool/delete_job`、`api/ai/chat`）仍被拒绝；
- `TestDefinitionWithToolAliases` 等既有测试不变通过。

### TR-A08 参数级预授权回归
- `send_email` 向非本人地址需 `email:<addr>` 授权（同现有测试行为）；非 GET `api/<path>` 需 `api/<name>` 授权；断言迁移后错误文案与行为未变。

### TR-A09 复合工具描述
- `Internal["llm"]`、`Internal["agent"]` 字段与设计一致；`llm`/`agent` 不在 `Ordered`/`ByName`/`aiToolsPayload`/任何 Profile；
- `run_pipeline`/`run_job` `Kind=composite, Access=execute, Capabilities=["pipeline"]/["job"], Source=synthetic`。

### TR-A10 回归/构建
- `go test ./internal/server/ ./internal/config/... ./internal/pipeline/...` 与 `go build ./...` 退出码 0。

### TR-B01 权限作用域与交集（确定性期望，V6：关闭 B-01/B-02）
- 根/Profile：`pet`/`mail_advice` 下调用 `run_pipeline`/`run_job` → Deny（Profile/Access 不允许 execute）；嵌套写工具 → Deny（空 AllowTools）；
- **作用域 helper（B-02 负向用例）**：`def.AllowWrite=[]` 且 `llm` 步 `with.tools=["write_file"]`：
  - `llmStepGrant(def, step).AllowTools` 含 `write_file` → 该 `llm` 步 agent 调用 `write_file` **Allow**；
  - `toolStepGrant(def).AllowTools` 为空 → 同定义 `tool/write_file` 步骤 **Deny**（`write_file` 不得因兄弟 `llm` 步的 `with.tools` 被放行）；
  - `def.AllowWrite=["files","api/tasks","email:a@x.com"]`：`toolStepGrant` 的 `AllowTools` 含四个文件工具、`AllowEntries` 含 `api/tasks` 与 `email:a@x.com`（不含 `with.tools` 中工具）；
- 定时任务根：`def.AllowWrite=[]`、`llm` 步 `with.tools=["write_file"]` → 该 `llm` 步 `write_file` Allow；同定义 `tool/write_file` 步骤 Deny；`def.AllowWrite=["files"]`、嵌套 pipeline `allowWrite=["write_file"]` → 父 `G` 含 `write_file` 时 Allow（交集非空）；父 `G` 不含 `write_file` 时子 pipeline 自带 `allowWrite=["write_file"]` → Deny；
- **chat 审批 `run_pipeline`（B-01）**：chat 调 `run_pipeline`（`allowWrite=[]`、`llm` 步 `with.tools=["write_file"]`）且用户批准 → 根模式执行：该 `llm` 步 `write_file` Allow，同定义 `tool/write_file` 步骤 Deny；子 pipeline 内再嵌套另一 pipeline 其 `with.tools=["notify_user"]` → 当前步 grant 不含 `notify_user` → Deny；用户拒绝/超时 → 不执行；
- **chat 审批 `run_job`（B-01）**：chat 调 `run_job` 且用户批准 → 目标任务 definition 根模式执行：其 `llm` 步 `with.tools` 写工具按现有行为 Allow，`tool/write_file` 步骤若未在 `jobDef.AllowWrite` 声明则 Deny；嵌套复合仍与当前步 grant 取交集；
- **`/api/pipeline/run` 根（B-01）**：直接 API 运行 `def` 且 `def.AllowWrite=[]`、`llm` 步 `with.tools=["write_file"]` → 该 `llm` 步写工具 Allow、同定义 `tool/write_file` 步骤 Deny；`def.AllowWrite` 外的 `tool/`/`llm` 写工具均 Deny；
- 非工具项：父 `allowWrite=["api/tasks","email:a@x.com"]`、子相同 → Allow；父无 `api/...` 子有 → `resolveAPIRequest` 拒绝；父无 `email:a@x.com` 子有 → `emailRecipientAllowed` 拒绝；交集结果由 `jobAllowWrite` 正确传递；嵌套子级不得借自身 `api/`/`email:` 条目提权；
- `llm` 步的 `AllowEntries`：根模式为 `nonToolEntries(def.AllowWrite)`；嵌套模式为 `父 G.AllowEntries ∩ nonToolEntries(childDef.AllowWrite)`；
- 错误文案：工具拒绝沿用 `write tool %q must be listed in allowWrite`；循环/深度使用各自固定文案。

### TR-B02 身份/循环/深度
- 根 Depth=0；构造真实入口：chat→`run_pipeline`（Depth1）→其内 `llm` 步 agent（Depth2）→再 `run_pipeline` 同/不同定义；断言深度计数与预期允许/拒绝；
- 同一 pipeline 定义自递归（即使每次 runID 不同）`pipeline:<sha1>` 命中 Stack → Deny `composite cycle detected`；不同定义嵌套不误判；
- 深度 4 允许、5 拒绝 `composite depth limit exceeded (4)`；空名称/同名不同定义按 canonical JSON 指纹区分；
- `run_job` 嵌套同 jobID → cycle；定时任务黑名单仍先拒绝 `tool/run_pipeline` 等。

### TR-B03 并发隔离
- 构造同一 pipeline 同层两个并行步骤，各自调用复合工具：断言授权结果互不干扰、无 data race；执行 `go test -race ./internal/server/ -run TestToolComposition`；
- 断言 `pipeline.RunContext` 未被用于存放可变 Stack/Depth（类型/字段检查）。

### TR-B04 既有保持
- 普通单层调用授权/执行与 12-0a 一致；`scheduledJobBlacklist` 仍生效；既有测试无回归。

## 4. 执行环境与命令（授权后执行）

- 仓库 `/data/workspace/workbench`，Go 工具链就绪（以实际输出为准）。
- 12-0a 定向：`go test ./internal/server/ -run 'TestTool|TestExpandTool|TestMailAdvice|TestAIChat' -count=1`
- 12-0a 全量相关：`go test ./internal/server/ ./internal/config/... ./internal/pipeline/...`
- 12-0b（后续）：`go test -race ./internal/server/ -run 'TestToolComposition' -count=1`
- 构建：`go build ./...`

## 5. 未覆盖项与证明边界

| 项 | 原因 | 处理 |
|---|---|---|
| 真实 MCP 服务 tools/list 与 tools/call | 需外部服务 | 用 `s.mcpTools` 注入 + `normalizeTool`/`mcpToolNeedsApproval` 覆盖读/写/搜索矩阵 |
| 真实模型工具选择行为 | 非确定 | 只保证清单/顺序/schema/payload 与基线一致 |
| 前端与端到端 | 本阶段无前端改动 | 不新增前端测试 |
| `stage12-1` 桌宠消费 Profile | 后续阶段 | 在 stage12-1 实施时增加测试 |
| 12-0b 嵌套保护 | 尚未获批实施 | 12-0a 验收后单独评审/执行 |

## 变更记录

- V1（2026-12-24）：初版测试计划。
- V2（2026-12-24）：补充复合工具描述与嵌套保护用例。
- V3（2026-12-24）：拆分为 A 组（12-0a）与 B 组（12-0b）。
- V4（2026-12-24）：按 `DEL-056` 审查意见修订：新增实施前基线快照（顺序/payload/别名/mail advice 配置）；覆盖无审批写工具、非只读 MCP search、测试注入 MCP、UseWebSearch=false、validateAIJobDefinition 黑名单 6 项、email/api 预授权；inference 精确断言；TR-B01~B03 改为真实嵌套入口、确定性权限/审批/非工具项/并行 `-race` 断言；未执行。
- V5（2026-12-24）：按 `DEL-057` B-01 修订 12-0b 测试：补充 `staticPreauth(def)` 断言、chat 审批 `run_pipeline`/`run_job` 含 `with.tools` 预授权用例、`/api/pipeline/run` 根授权用例；A 组不变（12-0a 已验收/基线）；未执行。
- V6（2026-12-24）：按 `DEL-066` B-02 修订 12-0b 测试：改为 `toolStepGrant`/`llmStepGrant` 作用域分离，新增同定义 `tool/write_file` 步骤不得继承 `llm` 步 `with.tools` 的负向用例、run_job/API/chat 详情、`AllowEntries` 公式与错误文案断言；未执行。
