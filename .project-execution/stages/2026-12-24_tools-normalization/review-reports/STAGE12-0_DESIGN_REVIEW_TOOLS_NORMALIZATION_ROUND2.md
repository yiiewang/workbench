# STAGE12-0 独立设计审查报告（第 2 轮）：tools 体系规范化（DEL-057）

## 首屏摘要（面向人）

- **一句话结论**：**整体 FAIL**（因 12-0b 仍有阻断项）；**12-0a：PASS**，第 1 轮 F-01~F-09 的阻断项已在 V4 设计/测试计划中关闭；**12-0b：FAIL**，F-10/F-11/F-13 已关闭，但 F-12 未完全关闭（新发现阻断项 B-01：`mergeAllowWrite`/`with.tools` 在 chat `run_pipeline`/`run_job` 与 `/api/pipeline/run` 根授权下的行为不一致）。
- **当前状态**：静态设计审查完成；**未运行任何测试或构建**；未修改任何被审查文档、源码、配置或测试；本次审查结论**不等于用户批准，也不等于实施授权**。
- **需要你做什么**：可考虑单独审阅/批准 **12-0a**（其设计阻断已关闭，剩余为 3 项 NON-BLOCKING 文档/测试一致性修订）；**暂不要整体批准设计包或授权 12-0b 实施**。请要求 Designer/Maintainer 关闭 B-01（并同步修订 12-0b 验收/测试与设计表述）后，再对 12-0b 单独复审。
- **关键要点**：
  1. 12-0a：`Access` 与 `NeedApproval` 已解耦，无审批写工具例外（`create_task`/`remember`/`update_memory`/`forget`/`update_state`）与当前源码一致；`web_search`、`mail_advice` `UseWebSearch()` 门控、测试注入 MCP 兜底、`Internal` 描述隔离、Profile 过滤公式、`inference` 拒绝文案、A 组基线快照均已补齐。
  2. 12-0b：共享 `RunContext` 栈被取消，改为不可变 grant + `context.Context` 传播；复合身份/深度起算/桥接清单/非工具条目（`api/`、`email:`）交集均已定义，F-10/F-11/F-13 可判定关闭。
  3. 12-0b 残留阻断（B-01）：当前源码允许 `llm` 步 `with.tools` 中的写工具通过 `mergeAllowWrite` 获得该步授权（`aijob_agent.go:164`、`aijob_target.go:483-495`）。V4 只在“定时任务根”把各步 `with.tools` 并入父 `AllowTools`（Design §4.3：291），但 chat 审批快照（:297）和 `/api/pipeline/run` 根（:293）只取 `def.AllowWrite`；按 §4.3 的交集公式，chat 批准 `run_pipeline`（`allowWrite=[]`、`llm` 步 `tools=["write_file"]`）及直接 API 运行等既有可用路径会被父 grant 交集拒绝，与 §6“`mergeAllowWrite` 既有行为保持”“单层调用不变”相矛盾，且 TR-B01 未覆盖。
  4. 12-0a 非阻断残留：Design §3.4 的 `pet` 内置顺序写成 `recall, query_activity`，与当前 `aiTools` 顺序（`query_activity` 在 `recall` 前）及“Ordered 子序列”公式不一致；Design 元数据表未给出 `Source` 列，而 TR-A03/A07/A09 对 `Source`（尤其 `synthetic`）有精确断言。

---

## 元数据

- **Deliverable ID**：`DEL-057`
- **Stage ID**：`stage12-0`
- **Task ID**：`TASK-001`（12-0a）/ `TASK-002`（12-0b）
- **日期**：2026-12-24
- **审查类型**：`DESIGN_REVIEW`（第 2 轮复审）
- **审查结论**：整体 `FAIL`（12-0a：`PASS`；12-0b：`FAIL`）
- **Reviewer 独立性声明**：本报告由独立子 Agent Reviewer 创建；**未参与本阶段 Discovery/Design/Test Plan 的编写、修订或实施**，仅做只读核对并写入本报告文件，未修改任何被审查文档、源码、配置或测试。

## 审查对象版本与路径

- Manifest：`/data/workspace/workbench/.project-execution/stages/2026-12-24_tools-normalization/MANIFEST.md`（V4）
- Discovery：`/data/workspace/workbench/.project-execution/stages/2026-12-24_tools-normalization/discovery/STAGE12-0_DISCOVERY_TOOLS_NORMALIZATION.md`（`DEL-053` V3）
- Design：`/data/workspace/workbench/.project-execution/stages/2026-12-24_tools-normalization/design/STAGE12-0_DESIGN_TOOLS_NORMALIZATION.md`（`DEL-054` V4）
- Test Plan：`/data/workspace/workbench/.project-execution/stages/2026-12-24_tools-normalization/test-plans/STAGE12-0_TEST_PLAN_TOOLS_NORMALIZATION.md`（`DEL-055` V4）
- 第 1 轮审查报告：`/data/workspace/workbench/.project-execution/stages/2026-12-24_tools-normalization/review-reports/STAGE12-0_DESIGN_REVIEW_TOOLS_NORMALIZATION.md`（`DEL-056` V1，FAIL，F-01~F-14）
- 证据源码仓库：`/data/workspace/workbench`（只读核对，关键文件：`internal/server/aitools.go`、`aitools_mcp.go`、`aitool_alias.go`、`aicode.go`、`aimemory.go`、`aiactivity.go`、`aistate.go`、`mail_advice.go`、`aijob_agent.go`、`aijob_target.go`、`aijob_exec.go`、`aijob_trigger.go`、`pipeline.go`、`pipeline_http.go`、`ai.go`，`internal/pipeline/pipeline.go`，`internal/config/config.go`，以及 `aitool_alias_test.go`、`mail_advice_test.go`、`aitools_mcp_test.go`、`aistate_test.go`、`aijob_agent_test.go`）

## 方法与限制

### 方法

1. 对照第 1 轮 F-01~F-14 逐条检查 V4 设计、测试计划与 Discovery，核对文本是否给出明确规则/断言。
2. 逐项对照当前源码（路径+行号）验证 V4 规则可实现、与现状行为等价、权限/审批/并发语义无矛盾。
3. 对 12-0a 与 12-0b 分别判定阻断项，区分 `BLOCKING`（具体失败场景/授权/等价缺口/验收矛盾）与 `NON-BLOCKING`（文档/可选细化）。

### 限制

- **未运行任何测试、构建或静态检查命令**（任务要求静态设计审查；本报告不伪造任何执行结果）。
- 未修改被审查文档、源码、配置或测试；唯一写入文件为本报告。
- 12-0b 为后续设计，本报告只审查设计完整性与可实施性，不代表已具备实施授权。

---

## 第 1 轮问题关闭核对表（F-01~F-14）

> 结论口径：`关闭` = 设计/测试计划已给出可验证规则且与当前源码一致；`未完全关闭` = 仍有阻断或关键缺口；非阻断残留列入“新发现问题”。

| 编号 | 级别（第 1 轮） | 第 2 轮结论 | 证据（Design/Test Plan 与源码核对） |
|---|---|---|---|
| F-01 | BLOCKING | **关闭** | Design §3.1 规则 1/2（`STAGE12-0_DESIGN_TOOLS_NORMALIZATION.md:93-94`）保留 `NeedApproval` 原值、`Access` 仅做回退；元数据表将 `create_task`/`remember`/`update_memory`/`forget`/`update_state` 标为 `Access=write, NeedApproval=false`（`:109`、`:125-130`、`:132`）；§3.5 以 `NeedApproval` 驱动授权（`:232-238`）。源码核对：`create_task` 无 `NeedApproval`（`internal/server/aitools.go:164-210`），`remember`/`update_memory`/`forget` 无 `NeedApproval`（`internal/server/aimemory.go:56-88`、`:91-126`、`:151-167`），`update_state` 无 `NeedApproval`（`internal/server/aistate.go:104-122`）；审批/日志/allowWrite/重试源码依据见 `ai.go:1189-1193`、`pipeline.go:110-112`、`aijob_target.go:504-513`、`aijob_exec.go:119-121`、`aitools.go:663-666`。测试 TR-A03/TR-A06 已改为按 `NeedApproval` 精确断言（Test Plan `:66-70`、`:88-96`）。 |
| F-02 | BLOCKING | **关闭** | V4 已取消 `Exposable` 字段（Design §3.1 `:74-88`）；内部 `llm`/`agent` 改为独立 `toolDescriptor`（非 `aiTool`、无 `Exec`、不进入 `Ordered`/`ByName`/payload，`:133-147`）；§3.2 `:154-162` 与 TR-A01/A09（Test Plan `:58-61`、`:106-108`）均断言不可见。 |
| F-03 | BLOCKING | **关闭** | `normalizeTool` 规则 5 对所有 `Source==mcp` 或 `mcp_` 前缀且名称含 `search` 的工具注入 `web.search`，**不区分 Access/NeedApproval**（Design `:97`），与旧 `expandToolAliases` 规则（`aitool_alias.go:57-63`）一致；`expandToolAliases` 的 `web_search` 按能力匹配（Design `:177`）。`mail_advice` Profile 为 `AllowAccess:{read,write}, Sources:["mcp"], Capabilities:["web.search"]`（`:193`、`:213`），并明确保留 `if !UseWebSearch(){return nil}`（`:213`），与旧实现（`mail_advice.go:84-97`、`config.go:72-73`）一致；TR-A04/A05 覆盖非只读 MCP search 与 `UseWebSearch=false`（Test Plan `:72-84`）。 |
| F-04 | BLOCKING | **关闭** | `normalizeTool` 规则 3-6（Design `:95-98`）与 §3.2 `:164` 对直接注入 `s.mcpTools` 的裸 `aiTool` 兜底 `Source=mcp`、`Group=mcp`、`Access=NeedApproval?write:read`、search 工具含 `web.search`。核对现有测试：`aitool_alias_test.go:14-16`、`:54` 的 `mcp_exa-websearch_web_search_exa` 会获得 `web.search` 且被 `web_search` 命中；`mail_advice_test.go:77` 会获得 `Source=mcp` 被 `mail_advice` 命中；`aitools_mcp_test.go:29-34` 保留 `NeedApproval=true` 且仍进入 `allTools`。注意：§3.2 `:164` “注入的 `s.mcpTools` 自动获得 `Source=mcp`”表述过宽（见 N-02，对既有测试行为无影响）。 |
| F-05 | BLOCKING | **关闭** | Design §3.2 `:153-162` 明确 `ByName` 仅含 `Ordered`、不含 `Internal`；`aiToolByName` 只查 `ByName`，未知及 `llm`/`agent`/`update_state` 返回 `nil`；`execAITool`/`checkToolAllowWrite`/`authorizeTool` 不接触 `Internal`。与现状 `aiToolByName` 只遍历 `allTools` 返回 `nil`（`aitools_mcp.go:50-58`）一致。TR-A01/A09（Test Plan `:60`、`:107`）覆盖。 |
| F-06 | BLOCKING | **关闭** | Design §3.5 规则 1（`:234`）明确 `Access==inference → toolAuthDeny`，固定文案 `tool "..." is internal and cannot be invoked`，且置于 `!NeedApproval` 规则之前；TR-A06（Test Plan `:89-96`）改为精确枚举与文案断言，去除“按实现断言”。 |
| F-07 | BLOCKING | **关闭** | Design §3.4 `:199-206` 给出明确过滤公式：`AllowAccess` 与 `Sources` 为硬约束，`Groups`/`Capabilities` 为选择集（各自内部 OR、二者之间 OR；全空视为不限制）；`:208-214` 给出 `chat`/`pet`/`mail_advice`/显式白名单语义与顺序；TR-A05（Test Plan `:81-86`）断言精确序列与顺序。残留笔误见 N-01（`pet` 顺序）。 |
| F-08 | BLOCKING | **关闭（主体）** | Design §3.1 元数据基线表 `:100-130` 覆盖全部内置/合成工具：补齐 `run_code` Group=`sandbox`/Source=`sandbox`（`:124`）、所有工具 `Capabilities`（含 `job`/`sandbox`/`agent.state`）、`update_state` 行（`:130`）；§3.2 `:163` 明确 `update_state` 不加入 `Ordered`/`ByName`，`rctx.JobID>0` 时由 `scheduledAgentTools` 追加并 normalize；TR-A03、TR-A07 覆盖（Test Plan `:66-70`、`:98-101`）。`Source` 列缺失/不一致列入 N-02（非阻断）。 |
| F-09 | BLOCKING | **关闭** | Test Plan V4 新增实施前基线快照（Test Plan `:47-53`），A 组断言覆盖：顺序/目录（TR-A01）、`aiToolsPayload` 全量 JSON（TR-A02）、元数据表（TR-A03）、别名含非只读 MCP search 与大小写/子串/空白/重复/空输入（TR-A04）、Profile 与 `UseWebSearch=false`（TR-A05）、授权矩阵与 `inference` 精确文案（TR-A06）、`validateAIJobDefinition` 6 项黑名单与 `defHasWrite`（TR-A07）、`email:`/`api/` 预授权（TR-A08）、复合描述隔离（TR-A09）、回归/构建（TR-A10）。残留覆盖细节见 N-03（非阻断）。 |
| F-10 | BLOCKING（12-0b） | **关闭** | Design §4.1 `:271-272` 明确禁止把 `Stack/Depth` 存入共享 `pipeline.RunContext`，改为不可变 `toolGrant` 经 `context.Context`/`ictx.Values()` 传播，每次派生复制 `Stack` 到新切片；TR-B03（Test Plan `:125-127`）增加同一 pipeline 同层并行复合步骤的 `-race` 用例并断言 `RunContext` 不被用于可变栈。核对源码 `pipeline.RunContext`（`internal/pipeline/pipeline.go:311-327`）与并行执行（`:570`、`:623-637`、`:678`）确实共享同一 `rctx`，V4 规避方向正确。 |
| F-11 | BLOCKING（12-0b） | **关闭** | Design §4.2 `:276-281` 给出根入口身份（`agent:chat`/`agent:mail_advice`/`agent:pet`/`job:<jobID>`）、复合标识（`pipeline:<sha1 fingerprint>`、`job:<jobID>`、`agent:<fingerprint>:<stepID>`、`agent:job:<jobID>:<stepID>`、`/api/pipeline/run` 根 `pipeline:<fingerprint>`）、根 `Depth=0` 与 4 允许/5 拒绝规则；§4.3 `:299-305` 列出 `withToolGrant/toolGrantFromContext`、`withToolContext`、`runToolWithApproval`、`execRunPipeline`/`execRunJob`、`agentOptions.Grant` 等修改点。TR-B02（Test Plan `:119-123`）覆盖真实嵌套入口、自递归、空名称/不同定义指纹、深度与黑名单。 |
| F-12 | BLOCKING（12-0b） | **未完全关闭（仍阻断，见 B-01）** | 已定义 scheduled 父 grant（Design `:291`）、chat 对复合工具的一次性审批快照（`:297`）、pipeline `llm` 步交集公式（`:292`）与 TR-B01 确定性期望（Test Plan `:113-117`）。但 `mergeAllowWrite` 等价性仅在 scheduled 根成立：chat 审批快照和 `/api/pipeline/run` 根只取 `expanded(def.AllowWrite)`（`:293`、`:297`），而当前 `llm` 步 `with.tools` 写工具通过 `mergeAllowWrite` 进入该步授权（`aijob_agent.go:164`、`aijob_target.go:483-495`、`pipeline.go:193`）。按交集公式会拒绝既有可用路径，且 chat→`run_job` 的快照是否应用 scheduled 根合并规则在 `:297` 与 `:291` 之间不明确。该缺口与 §6 12-0b #2/#3（“`mergeAllowWrite` 既有行为保持”“单层调用不变”）矛盾，列为 B-01。 |
| F-13 | BLOCKING（12-0b） | **关闭** | Design §4.1 `:264` 定义 `AllowEntries map[string]bool`；§4.3 `:296` 明确 `AllowEntries` 按精确字符串比较（`api/<path>`、`email:<地址>` 不得绕过交集），子级 `AllowTools∩expanded(child.AllowWrite)`、`AllowEntries∩nonToolEntries(child.AllowWrite)`，并由 `AllowTools∪AllowEntries` 重建 `jobAllowWrite`；TR-B01（Test Plan `:117`）覆盖父/子 `api/tasks` 与 `email:a@x.com` 放行/拒绝。核对当前非工具项读取点：`aijob_target.go:560-573`、`aitools.go:2041-2056`、`:2085-2100`、`:2149-2166`。实现注意：当前 `resolveAPIRequest` 读取 `def.AllowWrite`（`aijob_target.go:571`），12-0b 需按设计以有效 grant 重建后的列表传入（属实现落点，非设计阻断）。 |
| F-14 | NON-BLOCKING | **关闭（残留并入 N-01/N-02/N-03）** | Discovery V3 已补 `UseWebSearch()` 门控（`DISCOVERY:57`）与无审批写工具例外（`:35`）；Design 已补 `job` 能力与 `sandbox` 分组（`:120-130`）；Test Plan 已补顺序断言与 §5 说明（`:81-86`、`:140-148`）。仍有 `pet` 顺序、`Source` 规范、initMCPTools 矩阵测试等次要一致性问题，见 N-01~N-03。 |

---

## 新发现问题（分级）

### 总览

| 编号 | 级别 | 对象 | 一句话问题 |
|---|---|---|---|
| B-01 | **BLOCKING（12-0b）** | Design §4.3 `:291-297`、§6 12-0b #2/#3；Test Plan TR-B01 | `mergeAllowWrite`/`with.tools` 仅在 scheduled 根被保留；chat 审批 `run_pipeline`/`run_job` 与 `/api/pipeline/run` 根的 `llm` 步 `with.tools` 写授权会被父 grant 交集拒绝，与“既有行为保持”矛盾且无测试覆盖 |
| N-01 | NON-BLOCKING（12-0a） | Design §3.4 `:211`、§6 12-0a #3 | `pet` 内置工具顺序写成 `recall, query_activity`，与实际 `Ordered` 顺序（`query_activity` 在 `recall` 前）及公式/TR-A05 矛盾 |
| N-02 | NON-BLOCKING（12-0a） | Design §3.1 `:100-130`、§3.2 `:164`；Test Plan TR-A03/A07/A09 | 元数据表缺 `Source` 列，TR-A07/A09 却精确断言 `Source=synthetic`；`normalizeTool` 默认非 `mcp_` 为 `builtin`，两者不一致；另对注入 `mcpTools` 非 `mcp_` 名称（测试 `agent_echo`）的表述不准确 |
| N-03 | NON-BLOCKING（12-0a 证据细化） | Test Plan TR-A03/A04、§5 `:144` | 未直接测试 `initMCPTools` 的 `readOnly`/`readOnlyHint`→`NeedApproval`/`Access` 映射全矩阵，仅测纯函数 `mcpToolNeedsApproval` 与裸注入 normalize；建议补一个映射级测试以闭环 F-09 第 7 点 |

### B-01 `BLOCKING`（12-0b）：`mergeAllowWrite`/`with.tools` 在非 scheduled 根下被交集收紧，且设计声称与现状等价

- **对象**：Design §4.3 `:288-298`（尤其 `:291`、`:292`、`:293`、`:297`）、§6 12-0b #2/#3（`:327-329`）；Test Plan TR-B01（`:113-117`）。
- **证据**：
  - 当前源码中，`aiChatAgentWith` 在 `internal/server/aijob_agent.go:164` 构造 `stepDef := pipeline.Definition{AllowWrite: mergeAllowWrite(opt.AllowWrite, opt.ToolNames)}`；`validateAIJobDefinition` 对 `llm` 步同样执行 `mergeAllowWrite(def.AllowWrite, names)`（`internal/server/aijob_target.go:483-495`）；`execPipelineLLM` 将 `def` 与展开后的 `names` 传给 `aiChatAgent`（`internal/server/pipeline.go:193`）。因此**当前 `llm` 步的 `with.tools` 写工具无需出现在 `def.AllowWrite` 即可在该步调用**（`create_task` 等无审批写工具不受影响，但 `write_file`/`notify_user` 等 `NeedApproval=true` 工具会被 `mergeAllowWrite` 预授权）。
  - V4 Design §4.3 表格中，只有“scheduled 任务根”将 `def.AllowWrite` 展开 + **所有 `llm` 步 `with.tools` 展开合并**作为父 `AllowTools`（`:291`）；而“chat 对复合工具的一次性审批”生成子 grant 为 `AllowTools = expanded(child.AllowWrite)`、`AllowEntries = nonToolEntries(child.AllowWrite)`（`:297`）；“pipeline 直接 API 运行”根也仅 `expanded(def.AllowWrite)`（`:293`）。
  - 同一表格的 pipeline 内 `llm` 步规则是 `parent ∩ expanded(mergeAllowWrite(def.AllowWrite, stepWithTools))`（`:292`），注释称“由于 job 根已包含各步 `with.tools`，与现有 `stepDef` 行为等价”——该说明只对 scheduled 根成立。
- **具体失败场景**：
  1. **chat → `run_pipeline`**：用户批准一次 `run_pipeline`，参数 `allowWrite=[]`，`steps` 含 `llm` 步且 `with.tools=["write_file"]`。当前代码：`execPipelineLLM` → `aiChatAgent` → `stepDef.AllowWrite=mergeAllowWrite([], ["write_file"])`，`write_file` 在该步可调用；按 V4：父 grant（chat 审批快照）`AllowTools=expanded([])=∅`，子 `llm` 步交集为空，`write_file` 被拒（`parent grant denies tool "write_file"`）。
  2. **`/api/pipeline/run` 直接运行**：根 grant `AllowTools=expanded(def.AllowWrite)`（`:293`），同样会拒绝仅出现在 `llm` 步 `with.tools` 里的写工具，而当前 `validateAIJobDefinition`/`execPipelineLLM` 均按 `mergeAllowWrite` 放行该步。
  3. **chat → `run_job`**：chat 审批快照按 `:297` 只取 `child.AllowWrite`（即 job 的 `def.AllowWrite`），但 scheduled 根规则（`:291`）会把 job 各 `llm` 步 `with.tools` 并入根；`run_job` 手动触发到底应用哪条规则未定义，若按 `:297` 字面实现，job 的 `llm` 步 `with.tools` 写工具同样会被收紧，与现有 `RunJobNow`→`execAIJob`→`execPipelineLLM` 行为不一致。
- **影响**：12-0b 作为“行为收紧”阶段可以收紧权限，但本项属于**未声明、与设计自身“保持现有 `mergeAllowWrite` 语义 / 单层调用不变”断言矛盾的授权行为变化**；实现者按设计实现会破坏既有 chat/API/手动任务路径，按现有行为实现又会违背 §4.3 交集公式。TR-B01 只覆盖 scheduled 根 `def.AllowWrite=[]`+`with.tools=["write_file"]`（`:115`），未覆盖 chat `run_pipeline`、`/api/pipeline/run`、`run_job` 下的 `llm` 步 `with.tools`，无法验证。
- **建议**：
  - 在 §4.3 明确各入口“父可用工具集”的统一构造规则：若目标是保持 `mergeAllowWrite` 既有语义，则 chat 审批快照、`/api/pipeline/run` 根、`run_job` 根都应将**该 Definition 自身 `llm` 步 `with.tools` 展开**纳入父 `AllowTools`（或明确只有进入其子复合工具时才与当前步 `mergeAllowWrite` 结果取交集，基础工具调用仍按当前步 `mergeAllowWrite` 授权）；若目标是收紧，则明确写出这是行为变更、更新 §6 验收与用户提示，并取得用户批准。
  - TR-B01 增加上述 3 条入口的确定性用例（含 `with.tools` 写工具在 `allowWrite=[]` 下的当前/目标期望）。

### N-01 `NON-BLOCKING`（12-0a）：`pet` Profile 内置顺序与源码/公式不一致

- **对象**：Design §3.4 `:211`、§6 12-0a #3（`:322`）。
- **证据**：Design `:211` 写 `pet` 内置顺序为 `list_dir, read_file, search_files, list_tasks, list_jobs, recall, query_activity`；当前 `aiTools` 顺序为 `activityTool()` 在 `memoryTool/updateMemoryTool/recallTool/forgetTool` 之前（`internal/server/aitools.go:452-456`），即只读子序列应为 `list_dir, read_file, search_files, list_tasks, list_jobs, query_activity, recall`。同节 `:208` 明确返回 `Ordered` 子序列，TR-A05（Test Plan `:83`）也断言“顺序与 Ordered 一致”，§6 12-0a #3 却引用 §3.4 列表，形成自相矛盾。
- **影响**：不改变实现公式，但可能导致验收/测试按错误手工列表编写。建议修正 `:211` 顺序或改为引用 `Ordered` 子序列，避免验收歧义。

### N-02 `NON-BLOCKING`（12-0a）：`Source` 元数据未在设计中逐项定义，与测试断言不一致

- **对象**：Design §3.1 `:95`、`:100-130`、`:148`；§3.2 `:164`；Test Plan TR-A03 `:67`、TR-A07 `:99`、TR-A09 `:108`。
- **证据**：
  - Design §3.1 元数据表列为“工具 | Group | Access | NeedApproval | Capabilities”，无 `Source` 列；只有 `run_code` 行注明 `Source=sandbox`（`:124`）。`normalizeTool` 规则 3（`:95`）仅规定空 `Source`：`mcp_` 前缀→`mcp`，否则 `builtin`。
  - Test Plan TR-A03 `:67` 要求逐项断言 `Source`；TR-A07 `:99` 要求 `update_state` `Source=synthetic`；TR-A09 `:108` 要求 `run_pipeline`/`run_job` `Source=synthetic`。若实现只按设计表标注且不额外写 `Source=synthetic`，normalize 会得到 `builtin`，TR-A07/A09 将失败。
  - Design §3.2 `:164` 称“现有测试直接注入的 `s.mcpTools` 经 `normalizeTool` 自动获得 `Source=mcp`”，但现有 `agentTestServer` 将无 `mcp_` 前缀的 `agent_echo` 注入 `s.mcpTools`（`internal/server/aijob_agent_test.go:38-49`）；按规则 3 其 `Source` 为 `builtin`（现有测试不依赖该值，故无行为影响）。
- **影响**：仅影响元数据测试预期与文档准确性，不影响现有执行路径/授权；但会造成 TR-A03/A07/A09 与设计表不一致。建议在 §3.1 表补 `Source`（明确 `run_pipeline`/`run_job`/`update_state` 为 `synthetic`，其他 `builtin`/`sandbox`/`mcp`），并修正 §3.2 `:164` 表述为“按名称前缀/显式字段归一化，而非按 `mcpTools` 切片归属”。

### N-03 `NON-BLOCKING`（12-0a 测试证据细化）：`initMCPTools` MCP 分类矩阵未直接覆盖

- **对象**：Test Plan §5 `:144`、TR-A03 `:69`、TR-A04 `:76`；现有 `aitools_mcp_test.go:16-26`。
- **证据**：现有测试只直接测试 `mcpToolNeedsApproval` 纯函数，V4 TR-A03/A04 通过 `s.mcpTools` 注入 + `normalizeTool` 验证，未直接调用/封装测试 `initMCPTools` 的 `cfg.ReadOnly` 与 `ToolAnnotations.ReadOnlyHint` 组合到 `NeedApproval`/`Access` 的完整映射；`§5 :144` 以注入 + normalize 覆盖作为替代说明。
- **影响**：设计规则本身明确（Design §3.3 `:179`），不构成阻断；建议补充一个映射级测试（服务只读/工具只读/均非三矩阵 → `NeedApproval`/`Access`），以完整闭环 F-09 第 7 点证据。

---

## 12-0a 结论（TASK-001：纯规范化，严格行为不变）

- **结论：PASS**。
- **关闭情况**：第 1 轮阻断项 F-01~F-09 均已关闭（证据见上表）。F-10~F-13 为 12-0b 项，不影响本子任务；F-14 为非阻断项，残留并入 N-01/N-02/N-03。
- **非阻断注意项**：N-01（`pet` 顺序笔误）、N-02（`Source` 元数据定义/测试对齐）、N-03（`initMCPTools` 映射矩阵测试细化）。建议在实施前顺手修正，但不构成阻断。
- **边界**：12-0a 仍不得声称“已执行/已验证”；实施仍需用户单独授权，测试执行需 `L2-TEST-EXEC` 授权。

## 12-0b 结论（TASK-002：复合嵌套保护，后做设计）

- **结论：FAIL**。
- **关闭情况**：F-10（共享 `RunContext` 并发栈）、F-11（复合身份/深度/桥接）、F-13（`api/`/`email:` 非工具条目交集）已关闭；F-12 未完全关闭，存在阻断项 B-01。
- **阻断项**：B-01（`mergeAllowWrite`/`with.tools` 在 chat `run_pipeline`/`run_job` 与 `/api/pipeline/run` 根下被交集收紧，与“既有行为保持”矛盾，TR-B01 未覆盖）。
- **要求**：修订 Design §4.3 父 grant 构造规则（或明确列为行为变更并更新验收/取得批准）、补充 TR-B01 用例后，单独进行 12-0b 设计复审；12-0b 不随 12-0a 实施。

---

## 是否可进入用户设计批准

- **整体不可进入用户设计批准**：`stage12-0` 设计包（`DEL-054` V4 / `DEL-055` V4）包含 12-0b 阻断项 B-01；整体结论 `FAIL`。
- **分项说明**：
  - **12-0a**：审查结论为 `PASS`，可按子任务单独提请用户审阅/批准（非阻断项 N-01~N-03 建议同步修订）；
  - **12-0b**：审查结论为 `FAIL`，在 B-01 关闭并重新复审前不可批准，更不可实施。
- **权限边界声明**：本报告仅为独立设计审查结论，**不等于用户批准，也不等于任何实施或测试执行授权**；用户批准设计后仍需另行授权实施/测试执行（`L2-TEST-EXEC`），且 12-0b 必须在 12-0a 验收后单独评审/授权。

---

## 审查记录

- 2026-12-24：完成第 2 轮静态独立设计审查（`DEL-053` V3 / `DEL-054` V4 / `DEL-055` V4 / `MANIFEST` V4）；核对 F-01~F-14 与当前源码；创建本报告 `DEL-057`；未运行测试/构建，未修改任何被审查文件。
