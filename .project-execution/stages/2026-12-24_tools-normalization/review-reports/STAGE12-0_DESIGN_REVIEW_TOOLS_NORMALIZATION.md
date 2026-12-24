# STAGE12-0 独立设计审查报告：tools 体系规范化（DEL-056）

## 首屏摘要（面向人）

- **一句话结论**：**FAIL**。12-0a 设计 V3 存在多项阻断级行为等价/授权/元数据矛盾（尤其 `NeedApproval` 与 `Access` 被错误绑定、MCP `web.search` 规则变化、`aiToolByName` 纳入无 `Exec` 的内部描述、`Exposable` 默认值语义不可实现、Profile 过滤语义未定义）；12-0b 作为后做设计也存在阻断级未定义项（共享 `RunContext` 并发栈、栈标识/深度/上下文边界、权限交集与现有 `mergeAllowWrite` 及审批流冲突）。
- **当前状态**：静态设计审查完成；**未运行测试或构建**；未修改任何被审查文档、源码、配置或测试；本次仅为设计审查，**不等于用户批准，也不等于实施授权**。
- **需要你做什么**：**暂不要批准设计 V3，也不要授权 12-0a/12-0b 实施**。请要求 Designer/Maintainer 按本报告修订 `DEL-054` V3 与 `DEL-055` V3（至少关闭所有 `BLOCKING` 项），修订后重新提交设计审查；审查通过后再由你决定是否批准设计，批准后再单独授权实施（12-0a 先做，12-0b 另行评审/授权）。
- **关键要点**：
  1. `create_task`、`remember`、`update_memory`、`forget` 当前**没有** `NeedApproval`，但设计/测试计划把它们当写工具并要求 `NeedApproval == (Access==write||execute)`；无论按哪边实现都会改变审批/allowWrite 行为或把写工具判成只读。
  2. MCP `web_search` 当前匹配所有名称含 `search` 的 `mcp_*` 工具（不区分只读），设计却只在只读 MCP 工具上写 `web.search` 能力；`mail_advice` 还漏掉现有 `UseWebSearch()` 配置门控。
  3. `Exposable` 是普通 `bool`，设计说“默认 true”同时又要用 `false` 表示内部 `llm/agent`；零值无法区分“未设置”和“显式 false”。
  4. `aiToolByName` 设计为走含内部描述的 `ByName`，但内部 `llm/agent` 没有 `Exec`；模型猜测调用或任务白名单可出现空执行器 panic/授权语义变化，且与“`aiToolByName` 语义不变”自相矛盾。
  5. 12-0b 的 `Stack` 若挂在共享的 `pipeline.RunContext` 上，同层并行步骤（最多 4 个 goroutine）会并发读写同一栈；且内联 pipeline 的 `pipeline:<id>`、`agent:<surface>` 标识和深度起算/上下文跨 `iris.Context` 与 `RunContext` 传播均未定义。
- **未决问题 / 风险**：`B` 组（12-0b）设计尚属后续阶段，可选择先修订 12-0a 再单独修订 12-0b；但只要按当前版本实施，将破坏 12-0a 声明的“严格行为不变”，并可能在 12-0b 引入并发串栈、权限误拒或旧任务写步骤失效。

---

## 元数据

- **Deliverable ID**：`DEL-056`
- **Stage ID**：`stage12-0`
- **Task ID**：`TASK-001`（12-0a）/ `TASK-002`（12-0b）
- **日期**：2026-12-24
- **审查类型**：`DESIGN_REVIEW`
- **审查结论**：整体 `FAIL`（12-0a：`FAIL`；12-0b：`FAIL`，需单独修订）
- **Reviewer 角色声明**：独立子 Agent Reviewer；**未参与本阶段 Discovery/Design/Test Plan 的编写或实施**，仅做只读核对并创建本报告。
- **审查对象版本**：
  - Manifest：`.project-execution/stages/2026-12-24_tools-normalization/MANIFEST.md`（V3）
  - Discovery：`.project-execution/stages/2026-12-24_tools-normalization/discovery/STAGE12-0_DISCOVERY_TOOLS_NORMALIZATION.md`（`DEL-053` V2）
  - Design：`.project-execution/stages/2026-12-24_tools-normalization/design/STAGE12-0_DESIGN_TOOLS_NORMALIZATION.md`（`DEL-054` V3）
  - Test Plan：`.project-execution/stages/2026-12-24_tools-normalization/test-plans/STAGE12-0_TEST_PLAN_TOOLS_NORMALIZATION.md`（`DEL-055` V3）
  - 证据源码仓库：`/data/workspace/workbench`（只读核对）

## 审查范围与方法

### 范围

1. 核对 Discovery 事实是否与当前代码一致，尤其是工具定义、`allTools()` 顺序、别名硬编码、MCP 审批映射、`NeedApproval` 使用点、邮件建议白名单、定时任务黑名单。
2. 核对 Design 是否覆盖需求、边界、失败处理、严格行为等价、实施边界与验收标准；重点检查三层模型与 12-0a/12-0b 拆分，以及以下明确风险点：
   - `Exposable` 默认值语义；
   - `aiToolByName` 与内部描述；
   - MCP `web.search` 能力判定与旧别名行为是否等价；
   - `inference` 在授权矩阵中的处理；
   - Profile 过滤与结果等价；
   - 12-0b 的 `Stack/Depth` 传递、并发隔离与错误语义。
3. 核对 Test Plan 是否有可追溯的断言，能证明 12-0a 行为不变（工具顺序、payload、别名展开、Profile 结果、授权/审批语义、定时任务黑名单、MCP 分类），以及 12-0b 的验收条件是否可测。

### 方法

- 静态阅读上述四份治理文档与以下源码/测试：
  - `internal/server/aitools.go`、`aitools_mcp.go`、`aitool_alias.go`、`aijob_agent.go`、`aijob_target.go`、`aijob_exec.go`、`ai.go`、`aichat.go`、`pipeline.go`、`mail_advice.go`、`aicode.go`、`aimemory.go`、`aiactivity.go`、`aistate.go`；
  - `internal/pipeline/pipeline.go`、`internal/config/config.go`；
  - 相关现有测试：`aitool_alias_test.go`、`mail_advice_test.go`、`aitools_mcp_test.go`、`aistate_test.go`、`aitools_test.go`、`aicode_test.go`、`aimemory_test.go`、`pipeline_test.go` 等。
- 对照设计/测试计划逐条检查与当前代码的语义差异，并对每个问题给出文件路径与行号证据。

### 限制

- **未运行任何测试、构建或静态检查命令**（本次任务为静态设计审查，且未获得测试执行授权）；本报告不伪造任何执行结果。
- 未修改被审查文档、源码、配置或测试；唯一写入的文件为本报告。
- 12-0b 属后续阶段设计，本报告对其只做设计完整性审查，不代表其已具备实施条件。

---

## 发现清单

> 严重级别定义：`BLOCKING` 仅用于具体正确性、行为等价、授权语义、证据不足导致无法证明等价或具体失败场景；其余文档表述/可选改进列为 `NON-BLOCKING`。

### 总览

| 编号 | 级别 | 对象 | 一句话问题 |
|---|---|---|---|
| F-01 | BLOCKING | Design §3.1 / Test Plan TR-A02/A03 | `Access=write` 强制 `NeedApproval=true` 与现有 `create_task`/`remember`/`update_memory`/`forget` 行为冲突 |
| F-02 | BLOCKING | Design §3.1 | `Exposable bool` 无法区分“默认 true”与“显式 false”，内部 `llm/agent` 可能泄漏或现有工具被误排除 |
| F-03 | BLOCKING | Design §3.1/§3.3/§3.4 | MCP `web.search` 能力改为“只读+名含 search”改变旧 `web_search` 别名行为；`mail_advice` 漏掉 `UseWebSearch()` 门控 |
| F-04 | BLOCKING | Design §3.3 / existing tests | 现有测试直接注入无新元数据的 MCP 工具；Design 只在 `initMCPTools` 写元数据，目录/别名/Profile 过滤会失配 |
| F-05 | BLOCKING | Design §3.2/§3.6 | `aiToolByName` 纳入无 `Exec` 的内部描述，改变未知工具语义并可能触发空执行器 panic；“语义不变”自相矛盾 |
| F-06 | BLOCKING | Design §3.5 / Test Plan TR-A06 | `authorizeTool` 的 `inference` 行未给出决策/错误语义，测试“按实现断言”不可验证 |
| F-07 | BLOCKING | Design §3.4 / Test Plan TR-A05 | Profile 的 `AllowAccess/Groups/Capabilities/Sources` 组合语义（AND/OR）未定义，`pet`/`mail_advice` 结果不确定 |
| F-08 | BLOCKING | Design §3.1 / Test Plan TR-A02 | 元数据不完整：`run_code` 无 Group，多数工具无 Capability，`update_state` 不在目录却仍由 `scheduledAgentTools` 追加 |
| F-09 | BLOCKING | Test Plan A 组 | 缺少 payload/顺序/MCP 只读写分支/配置关闭/黑名单入口等可证明严格等价的断言，证据不足 |
| F-10 | BLOCKING（12-0b） | Design §4.3 | `Stack` 挂在共享 `pipeline.RunContext` 上会被同层并行步骤并发读写，存在串栈/误判循环 |
| F-11 | BLOCKING（12-0b） | Design §4.3 | `pipeline:<id>`/`agent:<surface>` 标识、深度起算与 `iris.Context`↔`RunContext` 跨边界传递未定义 |
| F-12 | BLOCKING（12-0b） | Design §4.2 / Test Plan TR-B01 | 权限交集与现有 `mergeAllowWrite`/聊天审批冲突；`scheduled` 父 Profile 未定义；TR-B01 期望结果不确定 |
| F-13 | BLOCKING（12-0b） | Design §4.2 | `effectiveAllowWrite` 按“工具名”取交集，未覆盖 `api/<path>`、`email:<地址>` 等非工具预授权项 |
| F-14 | NON-BLOCKING | Discovery/Design/Test Plan | 文档证据与描述细节不一致（能力示例、`job`/`sandbox` 等命名、部分测试覆盖描述） |

---

### F-01 `BLOCKING`：`Access=write` 强制 `NeedApproval=true` 与现有写工具行为冲突

- **对象**：Design §3.1（`STAGE12-0_DESIGN_TOOLS_NORMALIZATION.md:130`、`:135`），Test Plan TR-A02/TR-A03（`STAGE12-0_TEST_PLAN_TOOLS_NORMALIZATION.md:60`、`:64`）。
- **证据**：
  - 设计 §3.1 `:130` 规定 `normalizeTool` 强制 `NeedApproval = (Access==write || Access==execute)`；`:135` 称“访问级别与现状 `NeedApproval` 一一对应：读工具 `read`；写工具 `write`”。
  - 当前 `create_task` 定义在 `internal/server/aitools.go:164-210`，到 `Exec: execCreateTask`（`:209`）均**没有** `NeedApproval: true`（对比 `write_file` 在 `:228`、`update_task` 在 `:255` 等）。
  - 当前 `remember`/`update_memory`/`forget` 分别定义在 `internal/server/aimemory.go:56-88`、`:91-126`、`:151-167`，均**没有** `NeedApproval`。
  - 测试计划 TR-A03 `:64` 却把 `create_task`、`remember`、`update_memory`、`forget` 明确列入“写工具集合”；TR-A02 `:60` 又要求 `NeedApproval == (Access == write || Access == execute)`。
  - 当前审批路径 `internal/server/ai.go:1189-1193` 按 `tool.NeedApproval` 决定是否弹审批；当前流水线授权 `internal/server/pipeline.go:110-112` 和任务校验 `internal/server/aijob_target.go:504-513` 也按 `NeedApproval` 决定是否要求 `allowWrite`；当前 `defHasWrite` 在 `internal/server/aijob_exec.go:119-121` 按 `NeedApproval` 判定是否允许 job 级重试。
- **影响**：
  1. 若按测试计划把上述 4 个工具标成 `Access=write`，则按设计归一化会变成 `NeedApproval=true`：聊天侧对 `create_task`、`remember` 等突然弹出审批；流水线/定时任务的 `tool/create_task`、`tool/remember` 等步骤必须列入 `allowWrite`；`defHasWrite` 也会改变重试判定；`execAITool` 日志级别（`aitools.go:663-666`）随之变化。这违反 12-0a“严格行为不变”。
  2. 若按现状（`NeedApproval=false`）把这些工具归为 `Access=read`，则它们是写工具却被判成只读；`pet` Profile（设计 `:182` 包含 `Groups: files,tasks,jobs,memory,activity` + `AllowAccess: read`）会把 `create_task`、`remember`、`update_memory`、`forget` 纳入只读桌宠工具集，直接违反设计/TR-A05“pet 不含这些写工具”的验收条件，也造成授权误判。
  3. Discovery §2.1 `:34` 只列举了带 `NeedApproval: true` 的工具，没有指出“存在无审批的写工具”这一关键例外；Design 建立在错误的“写工具 = NeedApproval”假设上。
- **建议**：不要把 `NeedApproval` 强行从 `Access` 推导。二选一并写入设计：
  - 保留独立兼容字段/明确审批语义（如 `Access=write` 但 `NeedApproval` 保留现状值，另设 `ApprovalRequired`/来源规则），并说明 `runToolWithApproval`、`execPipelineTool`、`checkToolAllowWrite`、`defHasWrite` 的判定来源；或
  - 如确要改变这些工具的审批行为，单独列为行为变更并取得用户批准，不得放在“12-0a 严格行为不变”范围内。
  同时修正 Discovery、Design §3.1 与 Test Plan TR-A02/TR-A03，使清单与代码逐项一致。

---

### F-02 `BLOCKING`：`Exposable bool` 的“默认 true”与内部 `false` 语义不可区分

- **对象**：Design §3.1（`STAGE12-0_DESIGN_TOOLS_NORMALIZATION.md:124`、`:130-133`）。
- **证据**：
  - 设计 `:124` 声明 `Exposable bool`；`:130` 说“`Exposable` 对现有工具默认 `true`”；`:131-133` 要求内部 `agent` 等“`Exposable=false`”。
  - Go 普通 `bool` 的零值是 `false`，在 `normalizeTool` 中无法区分“调用方忘记填写、应默认 true”与“调用方显式填写 false 的内部描述”。
- **影响**：
  - 若 `normalizeTool` 将零值统一改为 `true`，则内部 `llm`/`agent` 的 `Exposable=false` 也会被改写为 `true`，泄漏进 `Ordered`、`aiToolsPayload` 与 Profile 结果，违反验收标准 12-0a #1 和 TR-A08。
  - 若 `normalizeTool` 不将零值改为 `true`，则所有直接以字面量构造、未显式写 `Exposable: true` 的工具（包括现有测试注入的 `mcpTools`、`codeTool()` 若未补字段、其他运行时合成工具）都会从 `Ordered` 被排除，破坏 `allTools()` 内容和现有测试。
- **建议**：明确可实现的表示法，例如：使用 `Exposable *bool`（nil = 默认 true）、或新增 `NonExposable bool`/`Internal bool`、或内部描述放入独立表且不经过“默认 true”归一化；在 Test Plan 中增加零值与显式 `false` 的构造测试，明确“缺省”与“显式内部”的判定。

---

### F-03 `BLOCKING`：MCP `web.search` 能力判定改变旧 `web_search` 别名行为；`mail_advice` 漏掉 `UseWebSearch()` 门控

- **对象**：Design §3.1 `:136`、§3.3 `:169`、§3.4 `:183`、`:187`、`§3.6 :223`。
- **证据**：
  - 当前 `expandToolAliases` 的 `web_search` 逻辑在 `internal/server/aitool_alias.go:57-63`：遍历 `allTools()`，匹配所有 `strings.HasPrefix(n, "mcp_") && strings.Contains(n, "search")` 的工具，**没有检查只读/`NeedApproval`**。
  - 当前 MCP 审批策略在 `internal/server/aitools_mcp.go:33-35`：`!readOnly && !ann.ReadOnlyHint` 需要审批；即存在“名称含 search 但需要审批（非只读）”的 MCP 工具。
  - 设计 §3.1 `:136` / §3.3 `:169` 规定只给“MCP 只读且名含 `search`”写 `Capabilities=["web.search"]`；§3.4 `:183` 的 `mail_advice` Profile 使用 `AllowAccess: {read}, Sources: ["mcp"], Capabilities: ["web.search"]`。
  - 当前 `mail_advice.go:84-97` 先用 `s.cfg.Notify.Email.AIAdvice.UseWebSearch()` 门控（`internal/config/config.go:72-73`），再 `expandToolAliases(["web_search"])` 并额外过滤 `mcp_` 前缀；没有只读过滤。现有测试 `mail_advice_test.go:88-93` 明确验证 `WebSearch=false` 时返回空。
  - 设计 §3.4 `:187` / §3.6 `:223` 声称 `mail_advice` 与现名单一致，但没有说明保留 `UseWebSearch()` 配置门控，也没有说明对非只读 MCP search 工具的处理。
- **影响**：
  1. 旧的 `expandToolAliases(["web_search"])`、`allowWriteAllows(..., "web_search")`、`defHasWrite` 会匹配非只读 `mcp_*search*` 工具；按新能力定义则会漏掉它们，属于 12-0a 别名/授权行为漂移。
  2. 即使把 `web.search` 写给所有 MCP search 工具，`mail_advice` Profile 仍带 `AllowAccess: read`，会排除旧的“非只读但名含 search”的 MCP 工具，仍不等价。
  3. 若迁移 `mail_advice.go` 直接用 `toolsForProfile("mail_advice")` 而不保留 `UseWebSearch()`，则配置关闭时仍会返回检索工具，违反当前配置语义并会破坏现有 `TestMailAdviceToolNames`。
  4. 名称匹配的边界（大小写、前缀 `mcp_`、清洁后的名称）在设计中未显式与原实现对齐。
- **建议**：为 12-0a 明确保持旧规则：`web.search` 能力应按旧 `mcp_` 前缀 + 名称含 `search` 的精确规则注入（与 Access 解耦，或同时说明如何处理非只读）；`mail_advice` Profile 必须保留 `UseWebSearch()` 门控与旧的 `mcp_` 过滤结果，或将其列为独立行为变更并取得用户批准。补充测试：非只读 MCP search、`UseWebSearch=false`、大小写/非 search 名称不匹配。

---

### F-04 `BLOCKING`：现有测试直接注入 MCP 工具，缺少新元数据时目录/别名/Profile 过滤会失配

- **对象**：Design §3.2 `:149-151`、§3.3 `:169`、§3.6 `:221-223`；Test Plan TR-A09 `:98-100`、§5 `:134`。
- **证据**：
  - 设计 §3.1 `:130` 的 `normalizeTool` 只列了 `Kind/Access/Exposable/NeedApproval` 回退，未规定根据 `mcp_` 名称推断 `Source`/`Group`/`Capabilities`；§3.3 `:169` 只在 `initMCPTools` 初始化路径写入 `Source=mcp`、`Group=mcp`、`Access`、`Capabilities`。
  - 现有测试直接构造 `s.mcpTools`，不经过 `initMCPTools`：
    - `internal/server/aitool_alias_test.go:14-16`：`srv.mcpTools = append(..., aiTool{Name: "mcp_exa-websearch_web_search_exa", Desc: "x"})`，随后 `:19-25` 断言 `web_search` 展开包含该工具；
    - `internal/server/aitool_alias_test.go:54` 再次直接追加同名 MCP 工具；
    - `internal/server/mail_advice_test.go:77` 追加 `aiTool{Name: "mcp_exa_web_search", Desc: "检索"}`，`:79-80` 断言 `mailAdviceToolNames()` 返回它；`:105-111` 构造完整 MCP 工具但同样未设置新字段；
    - `internal/server/aitools_mcp_test.go:29-34` 只设置 `Name/Desc/Params/NeedApproval`。
  - 若 `expandToolAliases`/`toolsForProfile` 只根据 `Capabilities`/`Source` 过滤，这些测试工具的能力与来源为空，`web_search` 展开和 `mail_advice` Profile 都会得到空结果；与设计 §3.6 `:221` “既有测试无需改动即可编译/通过”和 TR-A09 “不修改既有断言”直接冲突。
- **影响**：12-0a 在未改测试的前提下必然出现失败或必须依赖未声明的兜底推断；若实现者为了过测试在 `expandToolAliases` 中硬编码 `mcp_` 名称规则，又会与设计“声明式能力解析”目标冲突。另 TR-A02 要求所有工具 `Group != ""`，这些测试注入工具在未归一化/未推断时也不满足。
- **建议**：在设计中明确 `normalizeTool`/catalog 对 `mcpTools` 的兜底规则（例如：名称前缀 `mcp_` → `Source=mcp`、`Group=mcp`；`Capabilities` 按旧名称规则或显式测试辅助函数设置；`Access` 按 `NeedApproval` 回退），并说明测试注入路径如何保持旧行为；或者明确修订测试资产（但需修改 Test Plan 的“既有测试不改”承诺并逐项列出）。补充 TR-A01/A04/A05 对测试注入 MCP 工具的元数据断言。

---

### F-05 `BLOCKING`：`aiToolByName` 纳入内部描述后语义变化、`Exec` 为 nil，且与“语义不变”自相矛盾

- **对象**：Design §3.2 `:150`、§3.6 `:222`；内部描述定义 `:131-133`。
- **证据**：
  - 当前 `internal/server/aitools_mcp.go:49-58` 的 `aiToolByName` 只遍历 `allTools()`；未知名称返回 `nil`，`execAITool` 在 `internal/server/aitools.go:639-642` 返回 `{"error":"unknown tool: ..."}`。
  - 设计 §3.2 `:150` 明确写“`aiToolByName` 走 `ByName`（含内部描述，语义先到先得）”；但 §3.6 `:222` 又声称“`aiToolByName` 语义、…全部不变”。
  - 设计 `:131-133` 规定内部 `llm`/`agent` 仅是元数据，“不提供 `Exec`”。`execAITool` 在 `aitools.go:671` 直接调用 `tool.Exec(s, ctx, args)`；`runToolWithApproval` 在 `ai.go:1191` 对 `!tool.NeedApproval` 的 `agent`（设计中 Access=read）将直接走 `execAITool`。
  - 任务校验 `aijob_target.go:504-513` 的 `checkToolAllowWrite` 也调用 `aiToolByName`；若内部描述命中且无 `NeedApproval`，原“unknown tool”会被放过。
- **影响**：
  - 模型幻觉调用 `llm`/`agent`（常见名称）时，错误从 `unknown tool` 变成 `tool internal error: runtime error: ...`（`aitools.go:644-649` recover）；调用可能被审计/日志记录为非读工具，行为不等价。
  - 任务定义若出现 `tool/llm`/`tool/agent`，校验可能错误通过，执行时因 `Exec==nil` 触发 panic 兜底，产生错误语义与潜在绕过。
  - `ByName` 同时含 `Ordered` 与 `Internal` 时“先到先得”的插入顺序未定义，若未来出现同名冲突不可预测。
- **建议**：明确区分“模型可执行查找”和“内部元数据查找”：`aiToolByName` 继续只查 `Ordered`/可执行工具（返回 `nil` 行为不变），另设 `internalToolByName`；或在 `execAITool`/`authorizeTool`/`checkToolAllowWrite` 显式拒绝 `Exposable=false` 或 `Exec==nil` 的内部描述，并保持“unknown tool”错误文本。删除或修正 §3.6 的自相矛盾表述，并补充未知名称与内部名称的测试。

---

### F-06 `BLOCKING`：`authorizeTool` 的 `inference` 决策与错误语义未定义，TR-A06 断言不可验证

- **对象**：Design §3.5 `:194-213`；Test Plan TR-A06 `:85`。
- **证据**：
  - 设计 `:198-203` 定义 `toolAuthDecision` 只有 `toolAuthAllow / toolAuthNeedApproval / toolAuthDeny`；`:213` 的表格对 `inference` 只写“— | 仅内部执行器可调用 | `llm` 不暴露”，没有指定返回哪个决策及错误文案。
  - Test Plan TR-A06 `:85` 写“inference → 非模型可见/不可直接授权（按实现断言）”，没有可验证的预期值。
  - 设计与 `aiToolByName` 纳入内部描述（F-05）、以及模型可见性过滤共同作用时，`inference` 是否可达并不确定；若实现漏写分支，`toolAuthAllow` 是 `iota` 零值，可能默认放行。
- **建议**：为 `inference` 明确矩阵行为（建议 `Deny` + 固定错误文案，或明确断言其不可达并返回 `Deny`），并规定 `allowWrite` 中出现 `llm`/`agent` 等非 exposed 名称的处理；TR-A06 改为精确断言决策枚举与错误文本，不使用“按实现断言”。

---

### F-07 `BLOCKING`：Profile 过滤字段的组合语义未定义，`pet`/`mail_advice` 结果不确定

- **对象**：Design §3.4 `:174-188`；Test Plan TR-A05 `:73-77`。
- **证据**：
  - 设计 `:174-179` 定义 `toolProfile` 含 `AllowAccess map[toolAccess]bool`、`Groups []string`、`Capabilities []string`、`Sources []string`；`:187` 说 `toolsForProfile` “按 `Ordered` 过滤”，但没有说明非空字段之间是 AND 还是 OR、同一字段内是 AND 还是 OR。
  - `pet` Profile `:182` 同时有 `AllowAccess: {read}`、`Groups: ["files","tasks","jobs","memory","activity"]`、`Capabilities: ["web.search"]`；文本 `:187` 要求结果为固定 7 个内置只读工具“+ 可选 `mcp_* web.search`”。MCP 工具的 `Group` 在设计里是 `mcp`（`:120`），不在 `pet.Groups` 中：
    - 若 Groups 与 Capabilities 是 AND，MCP search 永远无法进入 `pet`（与 `:187` 矛盾）；
    - 若是 OR，`pet` 的 `AllowAccess=read` 下会把所有 `web.search` 的 MCP search 加入（符合文字但实现规则不同），同时 `Groups` 与 `AllowAccess` 如何组合仍不明确。
  - `mail_advice` Profile `:183` 同时有 `AllowAccess: read`、`Sources: ["mcp"]`、`Capabilities: ["web.search"]`；不同 AND/OR 解释会改变结果（尤其 F-03 所述非只读 MCP search）。
  - Test Plan TR-A05 `:74-76` 只写“结果集合等于…”，没有断言顺序；对 `pet`/`mail_advice` 的精确顺序与字段组合无定义。
- **建议**：在 Design 中写出明确的过滤函数语义（例如：允许集合内 OR；维度间 AND；空的维度忽略；或直接将 `pet` 定义为一个 `Names` 白名单 + 可选能力），并给出精确的 `Ordered` 序列期望；TR-A05 增加顺序断言与字段组合边界用例。

---

### F-08 `BLOCKING`：元数据不完整：`run_code` 无 Group、多数工具无 Capability、`update_state` 未纳入目录

- **对象**：Design §3.1 `:120-136`、§3.2 `:142-151`；Test Plan TR-A02 `:59-61`、TR-A08 `:92-96`。
- **证据**：
  - 设计 `:120` 的 Group 枚举为 `files | tasks | contacts | events | jobs | memory | activity | notify | index | agent | pipeline | mcp | model`，没有 `run_code` 所属 Group（`run_code` 是 `source=sandbox`、`Access=execute` 的条件工具，见 `internal/server/aicode.go:95-122`）；`:134` 给 `run_job` 的 `Capabilities=["job"]`，但 `:122` 的 Capability 示例未包含 `job`。
  - 设计 `:136` 只给 `files` 工具、`run_code`（`sandbox`）、MCP 只读 search（`web.search`）指定 Capabilities；内置只读工具（`list_tasks`、`list_contacts`、`list_events`、`list_jobs`、`reindex_status`、`recall`、`query_activity` 等）和多数写/执行工具没有 Capability 定义。
  - Test Plan TR-A02 `:61` 断言“所有 `Capabilities` 非空且无重复（按工具）”；按当前设计无法满足（`run_code` Group 也为空会先触发 `:59` 的 `Group != ""`）。
  - 当前 `internal/server/aistate.go:104-122` 定义 `update_state` 工具（无 `NeedApproval`，是任务作用域内可见工具），`scheduledAgentTools` 在 `internal/server/aijob_agent.go:274-277` 直接追加 `updateStateTool()`；但 Discovery §2.1/§2.2 未提及它，Design 的 `aiTool` 元数据与 `toolCatalog` 也没有覆盖它（`Ordered` 不包含它，`ByName` 也不包含它）。
- **影响**：要么 TR-A02 按当前设计必然失败，要么实现者必须自行发明未在设计中定义的 Group/Capabilities；`update_state` 停留在无新元数据的裸 `aiTool`，如果 `authorizeTool` 或 Profile/目录逻辑触及它，其默认 `Access`（空串）不在授权矩阵内，行为不可预测；同时“统一目录覆盖所有工具”的声明不成立。
- **建议**：在设计中给出完整工具元数据表（含 `run_code` 的 Group、`update_state`、`update_state` 是否纳入或不纳入并说明原因、每个工具的 Capabilities），并在 TR-A02 中断言与实际表一致；若保留“所有 Capabilities 非空”，为所有显式工具分配能力；若不想为 `update_state` 做目录，应明确它在 `scheduledAgentTools` 中保持原样且不参与新授权/Profiles，并补测试。

---

### F-09 `BLOCKING`：Test Plan A 组未能证明“严格行为不变”（payload、别名边界、配置门控、黑名单入口等证据不足）

- **对象**：Test Plan（`STAGE12-0_TEST_PLAN_TOOLS_NORMALIZATION.md:23-34`、`:53-96`）。
- **证据/缺口**：
  1. **payload/schema 等价**：12-0a 验收标准 #1 要求 `aiToolsPayload` 输出/工具顺序不变，但 A 组没有针对 `aiToolsPayload` 的完整基线条目（名称、描述、`Params`、顺序逐项对比）断言；现有测试仅检查部分名称存在（`aitools_mcp_test.go:51-57`、`aitools_test.go:200-212`），HTML/`Desc`/`Params` 内容变化不会失败。
  2. **工具顺序**：TR-A01 `:55` 只写“顺序 = 内置 `aiTools` 顺序 + …”，若实现和测试共同修改预期序列，无法证明与实施前基线一致；没有固定基线快照或从旧实现提取的期望序列。
  3. **别名边界**：TR-A04 `:67-71` 未覆盖“非只读 `mcp_*search*` 工具”的 `web_search` 语义（见 F-03），也未覆盖名称包含 `search` 的大小写/子串边界、空字符串输入元素、别名前后空格等现有 `expandToolAliases` 行为（`aitool_alias.go:37-66`）。
  4. **邮件建议配置门控**：TR-A05 `:75` 只验证“仅 `mcp_*` 且 `web.search`”，没有测试 `AIAdvice.WebSearch=false` 时结果为空（现有 `mail_advice_test.go:88-93` 已有，但迁移 Profile 后若丢失门控，需要显式回归断言）。
  5. **授权矩阵**：TR-A06 `:79-86` 没有覆盖 `send_email` 的 `email:<地址>` 参数级预授权、`api/<path>` 非 GET 的 `allowWrite` 判定、`run_pipeline` 的单次审批后内部步骤既有行为；`inference` 用例“按实现断言”`：85` 不可验证。
  6. **黑名单**：TR-A07 `:89-90` 将 `scheduledJobBlacklist` 断言放在 `scheduledAgentTools` 用例下，但 `scheduledAgentTools` 本身不执行黑名单；没有指定必须调用 `validateAIJobDefinition`（`aijob_target.go:436-501`）验证 6 个禁止项（`scheduledJobBlacklist` 定义在 `aijob_target.go:56-63`）。
  7. **MCP 分类**：TR-A03 `:65` 断言 `readOnlyHint=true` 或服务 `read_only=true` → `Access==read`，但没有通过 `initMCPTools` 路径覆盖服务只读/工具只读/两者皆非的完整矩阵；现有 `aitools_mcp_test.go:16-26` 只测试 `mcpToolNeedsApproval` 函数本身。
- **影响**：A 组即使全部通过，也不能证明 12-0a 的严格行为等价；上述任一实现偏差（payload 描述/schema、非只读 MCP search、配置关闭、黑名单校验路径）不会被捕获，证据不足即阻断 12-0a 验收。
- **建议**：在 A 组增加固定的基线条目/快照（由实施前代码生成并纳入评审）、`aiToolsPayload` 全量比对、`UseWebSearch=false`、MCP 只读/非只读 search、`validateAIJobDefinition` 黑名单 6 项、`authorizeTool` 精确决策与错误文案、以及 `email:`/`api/` 参数级预授权回归断言；删除“按实现断言”措辞。

---

### F-10 `BLOCKING`（12-0b）：`Stack` 挂在共享 `pipeline.RunContext` 上会被同层并行步骤并发读写

- **对象**：Design §4.3 `:240-251`；Test Plan TR-B03 `:116-117`。
- **证据**：
  - 设计 §4.3 `:249-251` 要求“进入子复合工具前：若标识已在 `Stack` → Deny；否则压栈/`Depth+1`，返回时恢复”，并把栈/深度放进 `toolGrant`；`:250` 说流水线侧经 `pipeline.RunContext` 新增内存字段，禁止全局状态、并发请求互不共享。
  - 当前 `pipeline.RunContext` 是单次运行共享指针（`internal/pipeline/pipeline.go:311-334`），`Runner.Run` 对同层步骤启动多个 goroutine 并并发执行（`internal/pipeline/pipeline.go:570`、`:623-636`、`:678`、`:755`），每个步骤都接收同一个 `*pipeline.RunContext`。
  - 若 `Stack/Depth` 作为 `RunContext` 的可变字段，在同层并行步骤中会同时 push/pop 同一个切片：产生数据竞争、A 步骤看见 B 步骤压入的复合标识而被误判循环、返回时互相覆盖/丢失栈帧、深度被并发累加；这是具体可复现的并发错误。TR-B03 `:116-117` 只测试“并发两个独立 RunContext/请求各自压栈”，漏掉同一 pipeline 同层并行步骤共享 `rctx` 的路径。
- **影响**：12-0b 的循环/深度保护会在合法并行编排中误拒绝或破坏栈状态，可能导致 `-race` 失败；同时违反设计自身“禁止全局状态；并发请求互不共享栈”的隔离目标（同一 run 的并行步骤也未隔离）。
- **建议**：不要把可变栈挂在共享 `RunContext` 上；将 `toolGrant`/栈设计为每次调用不可变的值（从父 grant 复制派生，子调用只读取父快照；或在 `context.Context` 中携带不可变值；如必须共享则加锁并明确复制返回语义）。TR-B03 增加“同一 pipeline 同层两个并行复合步骤”的并发用例与 `go test -race` 要求。

---

### F-11 `BLOCKING`（12-0b）：`pipeline:<id>`/`agent:<surface>` 标识、深度起算与跨上下文传递未定义

- **对象**：Design §4.3 `:240-251`；Test Plan TR-B02 `:111-114`。
- **证据**：
  - 设计 `:244-246` 只举例 `pipeline:<id>`、`agent:<surface>`；但内联 `run_pipeline` 的定义名称可选（`aitools.go:469` `name` 不是 required；`pipeline.Definition.Name` 可为空，见 `internal/pipeline/pipeline.go:37-41`），`run_pipeline` 每次调用还可生成新的 `runID`（`pipeline.go:420`），设计没有定义 `<id>` 取什么、空名称如何处理、`run_pipeline` 工具调用本身与内部 pipeline 是否同一栈元素、同名不同定义是否应视为循环、`agent:<surface>` 的 surface 对 pipeline `llm` 步/邮件建议/聊天如何取值。
  - 设计 `:240-241` 定义 `maxToolCompositionDepth=4` 与 `Depth`，但没有定义根调用的初始 `Depth`、初始 `Stack`（例如 `run_pipeline` 进入时是否先压 `pipeline:<runID>`、`pipeline` 内 `llm` 步是否再算一层 `agent`、`run_job` 是否映射 `pipeline` 栈项）；TR-B02 `:111-114` 只手工构造 `Stack=["pipeline:12"]` 和“深度 4/5”，无法证明真实调用链上的深度语义。
  - 设计 `:250` 说“对话侧经 `iris.Context.Values()`，任务/流水线侧经 `pipeline.RunContext` 新增内存字段”，但没有定义两者之间的桥接：
    - 当前工具执行器签名为 `Exec func(s *Server, ctx iris.Context, args map[string]any) any`（`aitools.go:50-58`），`execPipelineTool` 通过 `withToolContext`（`pipeline.go:47-70`）新建 `iris.Context` 只设置身份/`jobID`/`jobAllowWrite`；`execRunPipeline` 在 `pipeline.go:421` 调用 `s.runPipeline(..., def)`，后者在 `:311` 新建 `pipeline.RunContext`，既不从父 `iris.Context` 读取 grant/stack，也不从父 `rctx` 传递 grant/stack；`execRunPipeline` 也不接收 `rctx`。
    - 同样 `execPipelineLLM` → `aiChatAgentWith` → `execAgentTool` → `execPipelineTool` 路径需要把当前栈/grant 从 `rctx` 带入 `opt`/`stepDef` 与后续 `iris.Context`；设计文件清单只列了 `pipeline.go`、`internal/pipeline/pipeline.go`、`ai.go`、`aijob_exec.go`/`aijob_target.go`、`aitools.go`，没有定义 `withToolContext`、`execRunPipeline`、`agentOptions`、`execAITool` 签名/上下文载体如何传递。
- **影响**：循环检测可能因每次 `run_pipeline` 使用新 `runID` 而永远检测不到自递归，也可能因按名称复用而把并行同名流程误判循环；深度计数不可预测；嵌套 `run_pipeline`/`llm` 步 agent 的父授权/栈丢失，12-0b 核心保护无法正确实现，TR-B02 无法覆盖真实路径。
- **建议**：先定义规范化的“复合调用栈元素”和初始化规则：
  - 明确每个复合工具进入/退出的栈标识规则（例如：`pipeline:<Definition.Name|runID|canonical hash>` 需说明；空名称/重复名称策略；`run_pipeline` 工具与内部 `runPipeline` 是否共享元素；`run_job:<jobID>`、`agent:<surface>` 的取值）；
  - 明确根 `Depth=0` 还是 `1` 及每个复合层如何递增，给出深度 4/5 的完整调用示例；
  - 明确 grant/stack 作为不可变容器在 `iris.Context.Values()` 与 `pipeline.RunContext`（或统一 `toolRun` 结构）之间的双向传递点，列出需要修改的函数签名；
  - TR-B02 增加真实嵌套入口用例（run_pipeline 自递归、pipeline→llm→run_pipeline、run_job 嵌套）而非只测手工 `toolGrant.Stack`。

---

### F-12 `BLOCKING`（12-0b）：权限交集与现有 `mergeAllowWrite`/审批流冲突；`scheduled` 父 Profile 未定义；TR-B01 期望不确定

- **对象**：Design §4.2 `:233-237`；Test Plan TR-B01 `:105-109`。
- **证据**：
  - 设计 §4.2 `:235`：`effectiveAllowWrite = parentGrant.AllowWrite ∩ child.AllowWrite`，“父级未授权写，子级不得凭自身 `allowWrite` 获得写权限”；`:236`：“`AllowApproval` 不跨层传播为静态许可；子级仍需满足自身授权交集”。
  - 当前 `aiChatAgentWith` 在 `internal/server/aijob_agent.go:164` 构造 `stepDef := pipeline.Definition{AllowWrite: mergeAllowWrite(opt.AllowWrite, opt.ToolNames)}`，`mergeAllowWrite` 在 `internal/server/aijob_target.go:548-558` 把 `llm` 步 `with.tools` 白名单并入静态预授权；校验侧 `aijob_target.go:483-494` 对 llm 步也做同样合并。也就是说，**当前普通 llm 步的 `with.tools` 本身可替代 job `allowWrite` 为写工具授权**，而设计 §4.2 的“子级不得凭自身 allowWrite 提权”若把 `agent` 视为 pipeline 的子复合层，会改变这一既有单层能力。
  - 任务顶层：`aijob_target.go:153-154` 把 `def.AllowWrite = job.AllowWrite`，`execPipelineTool` 在 `pipeline.go:110-112` 用 `def.AllowWrite` 判定；在设计中 `scheduled` 没有固定 Profile（§3.4 `:188`），而 §4.2 `:234` 要求“子级可用工具 ⊆ 父级 Profile 可用工具 ∩ 子定义显式白名单”；定时任务的父 Profile/父可用工具集未定义。
  - 聊天对 `run_pipeline`/`run_job` 的审批：当前 `runToolWithApproval`（`ai.go:1189-1255`）对 `run_pipeline` 一次审批后执行；`execRunPipeline` 在 `pipeline.go:388-421` 直接把参数中的 `allowWrite` 作为 `def.AllowWrite` 供内部步骤检查。聊天父 grant 只有 `{AllowApproval:true}`、`AllowWrite` 为空；按 §4.2 的字面交集，聊天调用 `run_pipeline`/`run_job` 时子级 `AllowWrite` 与空集交集为空，所有写步骤都会被拒绝（包括以前通过一次审批可写的流水线/任务），但设计没有定义如何把“对复合工具的审批”映射为子级静态授权，也没有说明这是否是预期的破坏性收紧。
  - TR-B01 `:107` 写“结果**为拒绝或按父审批规则处理**”，同一用例给出两个不确定期望，无法作为验收断言；也没有覆盖定时任务/`run_job` 父作用域用例。
- **影响**：12-0b 可能错误收紧现有普通 llm 步（`with.tools` 直接列写工具）及聊天 `run_pipeline`/`run_job` 写流程，却没有明确的迁移/错误提示/审批设计；测试计划本身无法判定通过或失败。这属于具体授权/行为变更缺口。
- **建议**：在 §4.2 明确：
  - “父 grant”对四种入口（chat、scheduled job、pipeline llm step/agent、mail_advice/pet）分别是什么，特别是 `scheduled` 的父可用工具与父 allowWrite；
  - 聊天对复合工具的审批是否生成一次性的子级 `AllowWrite` 快照（若否，明确写流程被拒且更新错误文案/用户提示，并列入行为变更评审）；
  - `mergeAllowWrite`（`with.tools` 预授权）是否保留、在 12-0b 中如何与交集模型共存；
  - TR-B01 改为确定性期望（拒绝或具体审批结果），并增加 chat→run_pipeline、chat→run_job、job llm step with.tools 写工具的用例。

---

### F-13 `BLOCKING`（12-0b）：`effectiveAllowWrite` 交集不覆盖 `api/<path>`、`email:<地址>` 等非工具预授权项

- **对象**：Design §4.2 `:235`。
- **证据**：
  - 设计 `:235` 写“`effectiveAllowWrite = parentGrant.AllowWrite ∩ child.AllowWrite`（按展开后的具体工具名取交集）”。
  - 当前 `allowWrite` 并不只存工具名：
    - `api/<path>` 非 GET 预授权由 `resolveAPIRequest` 检查（`internal/server/aijob_target.go:560-573`）；
    - `email:<地址>` 参数级预授权由 `sendEmail`/`normalizeEmailCC`/`emailRecipientAllowed` 从 `ctx.Values().Get("jobAllowWrite")` 读取（`internal/server/aitools.go:2041-2056`、`:2085-2100`、`:2149-2166`）；
    - 现有 `expandToolAliases`（`aitool_alias.go:25-69`）对 `api/...`、`email:...` 原样保留。
  - 设计没有说明交集是否保留这些非工具项、是否只对工具名求交、以及 `jobAllowWrite` 传入子工具时是否应传交集后的完整列表还是仅工具子集。
- **影响**：12-0b 若按“具体工具名”实现而过滤掉 `api/`/`email:` 项，嵌套 pipeline 的非 GET API 或跨地址邮件授权会被意外拒绝；若错误地把非工具项跳过交集直接传给子级，又可能允许父级未授权的 `api/`/`email:` 项提权。两种实现会产生不同授权结果。
- **建议**：在 §4.2 明确将 `allowWrite` 条目按类别处理（工具名/别名按交集；`api/<path>`、`email:<地址>` 同样按字符串交集且父未授权不得进入子级；`expandToolAliases` 仅对工具别名生效），并补充嵌套 `api/` 与 `send_email` 的 B 组用例。

---

### F-14 `NON-BLOCKING`：文档与测试描述的次要一致性问题

- **对象**：Discovery §2.3；Design §3.1；Test Plan §5。
- **证据**：
  - Discovery §2.3 `:56` 对 `mail_advice` 只描述“手写 `expandToolAliases([web_search])` 并额外过滤 `mcp_` 前缀”，未记录 `UseWebSearch()` 配置门控（`mail_advice.go:85-87`、`config.go:72-73`）。
  - Design §3.1 `:122` Capability 示例未列 `job`，但 `:134` 给 `run_job` 使用 `Capabilities=["job"]`；Group 枚举 `:120` 未列 `sandbox`（与 F-08 的 `run_code` 归属相关）。
  - Test Plan §5 `:134` 称“现有 MCP 测试覆盖映射结构”，但现有 `aitools_mcp_test.go` 只测 `mcpToolNeedsApproval`、工具合并与 payload 名称，不覆盖完整 `ReadOnly`/`ReadOnlyHint`→`Access/Capabilities` 分类矩阵。
  - TR-A05 `:73-77` 对 `pet`/`mail_advice` 使用“集合等于”，未明确顺序断言。
- **影响**：不影响本次结论方向，但会降低追溯性，后续实现者容易按不同理解补齐；建议与阻断项修订一并修正文档表述，确保术语与证据一一对应。

---

## 12-0a 与 12-0b 结论

### 12-0a（TASK-001：纯规范化，严格行为不变）

- **结论：FAIL**。
- 阻断项：F-01、F-02、F-03、F-04、F-05、F-06、F-07、F-08、F-09。
- 核心原因：12-0a 的验收前提是“工具名称/schema/顺序、别名展开、Profile 结果、单层授权与审批、调度与 MCP 分类严格等价”，但当前设计与现状存在多处确定性冲突（`NeedApproval` 与 `Access` 绑定、MCP `web.search`/`mail_advice` 规则、`aiToolByName` 内部描述、`Exposable` 默认值、测试注入 MCP 元数据、Profile 过滤语义、元数据完整性），且 A 组测试缺少证明等价所需的关键断言。
- **处理要求**：修订 `DEL-054` V3 与 `DEL-055` V3，逐项关闭上述阻断项；重新提交独立设计审查并得到 PASS 后，才可进入用户设计批准判断；用户批准后仍需单独授权 `L2-TEST-EXEC`/实施。

### 12-0b（TASK-002：复合嵌套保护，后做设计）

- **结论：FAIL（作为后续设计稿，需单独修订后再评审）**。
- 阻断项：F-10、F-11、F-12、F-13。
- 核心原因：虽然 12-0b 被定位为“行为收紧、后做”，但当前方案对共享 `pipeline.RunContext` 的并发栈、内联 `run_pipeline`/`agent` 的栈标识与深度起算、`iris.Context`↔`RunContext` 传递、`scheduled` 父权限、审批与 `mergeAllowWrite` 的关系，以及 `api/`/`email:` 非工具预授权交集均未定义；按当前文本无法实现可验证的循环/深度与权限交集，也无法证明“单层调用行为不变”。
- **处理要求**：12-0b 不随 12-0a 实施；建议在 12-0a 修订/验收后再按本报告 F-10~F-13 完成 12-0b 设计修订，并单独进行设计审查、用户批准与实施授权。12-0b 的阻断项不改变 12-0a 自身的 FAIL 结论，但也不应被当作已可批准的后做方案。

---

## 是否可进入用户设计批准

- **当前版本：否，不能进入用户设计批准。** 原因是 12-0a 存在阻断性正确性/行为等价/授权/证据问题（F-01~F-09），12-0b 也存在阻断性未定义项（F-10~F-13）；整体结论为 `FAIL`。
- **审查 PASS 的边界声明**：即使后续修订版获得 Reviewer `PASS`，也只表示“设计审查通过”，**不等于用户批准设计**，更**不等于实施授权**；实施仍需用户另行明确授权，且 12-0b 不得随 12-0a 实施。
- **建议下一步**：
  1. Designer/Maintainer 按 F-01~F-09 修订 `DEL-054` V3、`DEL-055` V3，并同步修正 Discovery 中缺失的事实（F-01/F-03/F-08 相关）。
  2. 将修订稿重新提交独立设计审查；审查通过后由用户决定是否批准设计。
  3. 12-0b 待 12-0a 验收后，按 F-10~F-13 单独修订并重新评审；在此之前不进入实施授权。

---

## 审查记录

- 2026-12-24：完成 `DEL-053` V2 / `DEL-054` V3 / `DEL-055` V3 静态独立审查；创建本报告 `DEL-056`；未运行测试、未修改任何被审查文件。
