# STAGE12-0 独立实施审查报告：tools 体系规范化 12-0a（DEL-061）

## 首屏摘要（面向人）

- **一句话结论**：**PASS**。12-0a 纯规范化实现与批准的 `DEL-054` V5（12-0a 部分）逐项一致，严格保持现有工具行为/顺序/payload/别名/Profile/授权语义；未发现阻断项。共 4 项 `NON-BLOCKING` 观察/改进建议（规则文字与实现边界、少量测试覆盖缺口、空切片 nil/empty 细节、对话入口防御性分支）。
- **当前状态**：独立实施审查完成；**未修改任何源码、测试、配置、被审查文档或既有报告**，仅创建本报告文件。本次结论**不等于用户验收**。
- **关键核对结果**：
  1. 元数据/`normalizeTool`/`toolCatalog`（`Ordered`/`ByName`/`Internal` 分离）、声明式别名与 `web_search` 旧规则（含非只读 MCP search 与测试注入裸 MCP）、Profile 公式（`chat`/`pet`/`mail_advice` + `UseWebSearch` 门控）、`authorizeTool`（以 `NeedApproval` 为准、无审批写工具例外、`inference` 拒绝文案）、`aiToolByName` 不返回内部描述、`scheduledAgentTools`/`update_state`、`scheduledJobBlacklist`/`defHasWrite`、日志级别均符合批准设计。
  2. 基线夹具 `internal/server/testdata/tool_registry_baseline.json` 内容与 HEAD 旧实现规则逐项相符，修改时间（18:43:38）早于实现代码（18:43–18:46），未发现实施后改写的证据；测试断言能捕获顺序/payload/别名/Profile/授权/调度/黑名单变化（细节缺口见非阻断项）。
  3. 实际修改均在 `DEL-058` 授权文件范围内；前端既有未提交改动与 `stage12-1` 文档时间戳（16:42–18:30）均早于本阶段 Go 实施（18:43 起）且内容无关，未被触碰；未实施 12-0b（仓库无 Stack/Depth/toolGrant 传播符号）；无提交/推送。
  4. 独立复跑结果与 `DEL-059`/`DEL-060` 一致：新测试 6 个用例（含 8 个授权子用例）全部 PASS；`go test` 相关三包全部 PASS；`go build`、`go vet` 通过。
- **未决问题 / 风险**：非阻断项建议在后续阶段顺手收敛；12-0b 仍为设计 FAIL（B-01）、未批准、未实施；Commit/Push/部署仍待另行授权。

---

## 元数据

- **Deliverable ID**：`DEL-061`
- **Stage ID**：`stage12-0`
- **Task ID**：`TASK-001`（12-0a）
- **日期**：2026-12-24
- **审查类型**：`IMPLEMENTATION_REVIEW`（独立实施审查）
- **审查结论**：`PASS`（无 `BLOCKING`；4 项 `NON-BLOCKING`）
- **Reviewer 独立性声明**：本报告由独立 Reviewer 子 Agent 创建；**未参与本阶段 Discovery/Design/Test Plan 的编写、修订或实施**，仅做只读核对、运行不修改仓库文件的 Go 测试/构建/vet 命令，并写入本报告文件；未修改任何源码、测试、配置、被审查文档或既有报告。

## 审查对象与证据

### 审查输入（均已只读核对）

- Manifest：`.project-execution/stages/2026-12-24_tools-normalization/MANIFEST.md`（V5）
- Design（批准 V4 + V5 小修）：`.project-execution/stages/2026-12-24_tools-normalization/design/STAGE12-0_DESIGN_TOOLS_NORMALIZATION.md`（`DEL-054` V5）
- Test Plan：`.project-execution/stages/2026-12-24_tools-normalization/test-plans/STAGE12-0_TEST_PLAN_TOOLS_NORMALIZATION.md`（`DEL-055` V4）
- 设计审查（第 1/2 轮）：`.project-execution/stages/2026-12-24_tools-normalization/review-reports/STAGE12-0_DESIGN_REVIEW_TOOLS_NORMALIZATION.md`（`DEL-056`）、`..._ROUND2.md`（`DEL-057`）
- 授权决策：`.project-execution/stages/2026-12-24_tools-normalization/decisions/STAGE12-0_DECISION_RECORD_12_0A_APPROVAL_AUTH_V1.md`（`DEL-058` / `DEC-20261224-017`）
- 实施报告：`.project-execution/stages/2026-12-24_tools-normalization/implementation-reports/STAGE12-0_IMPLEMENTATION_REPORT_TOOLS_NORMALIZATION.md`（`DEL-059`）
- 测试报告：`.project-execution/stages/2026-12-24_tools-normalization/test-reports/STAGE12-0_TEST_REPORT_TOOLS_NORMALIZATION.md`（`DEL-060`）

### 实际变更（工作区未提交，`HEAD=f78ee37`）

- 新增：`internal/server/tool_registry.go`、`internal/server/tool_registry_test.go`、`internal/server/testdata/tool_registry_baseline.json`
- 修改：`internal/server/aitools.go`、`aitools_mcp.go`、`aitool_alias.go`、`ai.go`、`pipeline.go`、`aijob_target.go`、`aijob_agent.go`、`mail_advice.go`、`CHANGELOG.md`
- `.project-execution` 治理文档（本阶段目录、`STAGES.md`、`DEL-054` V5 变更记录）
- 既有未提交、不属本阶段：`frontend/src/components/ai/AiChat.vue`、`frontend/src/components/pet/PetLayer.vue`、`frontend/src/living-pet/behavior/PetBehaviorPolicy.ts`、`frontend/src/styles/tokens/scales.css`、前端测试与 `frontend/src/composables/usePetChat.ts` 等

### 逐项实现核对（对照 DEL-054 V5 §3）

| 要求 | 实现证据 | 核对结论 |
|---|---|---|
| `aiTool` 元数据字段；`NeedApproval` 保持原值不推导 | `internal/server/aitools.go:53-65`；`tool_registry.go:57-86` 元数据表；`create_task`/`remember`/`update_memory`/`forget` 原字面量仍无 `NeedApproval`，`update_state` 同样无审批 | 一致；无审批写工具例外保留（`tool_registry.go:58-86`、`89-150` 不触 `NeedApproval`） |
| `normalizeTool` 缺省规则（Kind/Access/Source/Group/Capabilities 去重；mcp `web.search`） | `tool_registry.go:89-150`：元数据表填充 → `mcp_` 前缀兜底 `Source=mcp`/`Group=mcp`/`web.search`（名称含小写 `search`）→ 默认 `primitive`/`access=NeedApproval?write:read`/`other`/`builtin` → capabilities 去重保序 | 与设计行为等价；与 V5 规则 5“`Source==mcp` 或 `mcp_` 前缀”的字面差异见 IR-NB-01（非阻断） |
| `toolCatalog`：`Ordered` 顺序、`ByName` 仅 Ordered、`Internal` 仅 llm/agent 描述 | `tool_registry.go:152-199`：`aiTools → pipelineTool → runJobTool → codeTool → mcpTools`，逐项 normalize；`ByName` 先到先得；`Internal` 为 `toolDescriptor` 无 `Exec` | 一致；`aiToolByName`（`aitools_mcp.go:42-49`）对未知/`llm`/`agent`/`update_state` 返回 nil |
| 声明式别名与 `web_search` 旧规则（非只读 MCP、测试注入裸 MCP） | `tool_registry.go:207-211`；`aitool_alias.go:22-68`：`files` 四工具按名字顺序、`sandbox`→`run_code`、`web_search` 按 `web.search`（且前缀 `mcp_`）；normalize 对 `mcp_*search*` 注入能力，不区分 Access/NeedApproval；trim/去重/未知保留/空输入 nil | 一致（与旧 `fileToolNames`/前缀+子串规则逐项等价；注入裸 MCP 测试通过，如 `mcp_exa_web_search` 读、`mcp_exa_write_search` 写均可被 `web_search` 命中） |
| Profile 过滤公式（硬约束 AllowAccess/Sources；选择集 Groups/Capabilities OR；chat/pet/mail_advice） | `tool_registry.go:213-277`：`chat` AllowAccess 三值全开（等于 allTools）；`pet` read + files/tasks/jobs/memory/activity 或 `web.search`，实际输出 `list_dir, read_file, search_files, list_tasks, list_jobs, query_activity, recall` + 只读 MCP search；`mail_advice` read/write + Source=mcp + `web.search` | 一致；`mail_advice.go:84-94` 保留 `if !UseWebSearch(){return nil}`，开启时按 Ordered 产出 MCP search（含非只读） |
| `authorizeTool` 以 `NeedApproval` 为准；inference 文案；拒绝文案 | `tool_registry.go:294-322`：inference → `tool %q is internal and cannot be invoked`；`!NeedApproval` Allow；`allowWriteAllows` Allow；`AllowApproval` NeedApproval；否则 `write tool %q must be listed in allowWrite` | 一致；`AllowWrite` 支持别名（`allowWriteAllows` 展开） |
| 调用方迁移行为不变（对话/流水线/任务校验） | `ai.go:1189-1196`（nil→exec；非 NeedApproval→exec；NeedApproval→走审批）；`pipeline.go:103-112`（Deny 返回原文案）；`aijob_target.go:504-514`（原文案经 reason 返回） | 一致；`ai.go` 对 Deny 未显式区分属不可达防御性分支，见 IR-NB-04（非阻断） |
| `scheduledAgentTools` 与 `update_state` | `aijob_agent.go:263-271`；`tool_registry.go:279-292`：按名单顺序取 `ByName` 跳过缺失，保留重复；`JobID>0` 追加 `normalizeTool(updateStateTool())`；`update_state` 不入 Ordered/ByName | 行为一致；空名单 nil/empty 细节见 IR-NB-03（非阻断） |
| `scheduledJobBlacklist`/`defHasWrite`/日志级别不变 | `aijob_target.go:55-62` 未改；`aijob_exec.go:101-123` 未改且仍按 `NeedApproval`；`aitools.go:671-674` `execAITool` 日志分支未改；`aitools.go` diff 仅新增字段/注释 | 一致；测试报告引用覆盖缺口见 IR-NB-02（非阻断） |
| 未实施 12-0b | 全仓 grep `maxToolCompositionDepth`/`toolGrantFromContext`/`AllowEntries`/`withToolGrant`/Cycle/Depth 文案均无结果；`toolGrant` 仅 `AllowWrite`/`AllowApproval`（`tool_registry.go:294-297`）；`internal/pipeline/pipeline.go`、`aijob_exec.go`、`aicode.go`、`aimemory.go`、`aiactivity.go`、`aistate.go` 未修改 | 未实施 12-0b，符合授权 |

### 设计 V5 小修核对

- 批准版本为 `DEL-054` V4；V5（18:46:20 更新）仅修正 §3.4 `pet` 内置顺序为 `query_activity` 在 `recall` 前（设计 `:211`），与实现 catalog 顺序、`tool_registry_test.go:223-226` 及 `DEL-059` 说明一致；未发现 V5 引入其他设计变更。该小修属文档纠错，不超出 `DEC-20261224-017` 对 12-0a 的批准范围。

## 范围/授权核对

| 检查项 | 结果 | 证据 |
|---|---|---|
| 仅修改 `DEL-054` §5 TASK-001 / `DEL-058` 授权文件 | 符合 | `git status --porcelain` 与 `git diff --stat`：Go 改动仅 `internal/server/{ai.go,aijob_agent.go,aijob_target.go,aitool_alias.go,aitools.go,aitools_mcp.go,mail_advice.go,pipeline.go}` + 新增 `tool_registry.go`/`tool_registry_test.go`/`testdata/tool_registry_baseline.json`；`CHANGELOG.md` 与阶段治理文档属 `L2-DOC`/`L2-PROD` |
| 未改前端（既有未提交桌宠改动未被触碰） | 符合 | 前端文件 mtime 为 16:42–17:13，Go/基线/报告为 18:43–18:47；前端 diff 内容为桌宠主动聊天（`workbench:ai-panel-opened`、`usePetChat` 等），与 12-0a 无关；`git diff --stat` 未见 frontend 被本阶段文档引用为 12-0a 变更 |
| 未实施 12-0b | 符合 | 无 `Stack/Depth`、`toolGrantFromContext`、`AllowEntries`、循环/深度错误文案等实现；`pipeline.RunContext` 相关文件未改 |
| 未触碰 DB/迁移/配置/`docs/`/`internal/pipeline` | 符合 | `git status` 无相关路径；`config.yaml`/迁移目录未出现在 diff |
| 未 Commit/Push/部署 | 符合 | `HEAD` 仍为 `f78ee37`；`git diff --cached` 为空，无暂存区变更 |
| 其他未提交内容归属 | 无阻断 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/`（17:31–18:30）与 `CHANGELOG.md` 中“桌宠主动聊天”条目为既有并行/前序阶段内容；本阶段 `STAGES.md` 追加了 `stage12-0`/`stage12-1` 索引行，属治理索引更新 |
| 未伪造/夸大证据 | 未发现伪造；有少量覆盖表述偏乐观 | 报告命令结果与独立复跑一致；测试覆盖/断言细节差异见 IR-NB-02（非阻断） |

## 发现清单

### 总览

| 编号 | 级别 | 对象 | 一句话问题 |
|---|---|---|---|
| IR-NB-01 | NON-BLOCKING | `tool_registry.go:109-119`、`aitool_alias.go:50-62` vs Design V5 `:97`/`:177` | `web.search` 仅按 `mcp_` 前缀注入/匹配，未按设计字面处理 `Source==mcp`；当前与旧行为一致，但规则与设计文字不完全对齐 |
| IR-NB-02 | NON-BLOCKING | `tool_registry_test.go:76-78`、`aijob_agent_test.go:343-368` vs Test Plan `:96`/`:107-108` | 少量测试计划断言未直接覆盖：Internal 描述字段、`initMCPTools` 映射矩阵（N-03 残留）、`defHasWrite(create_task)` 用例、日志分支 |
| IR-NB-03 | NON-BLOCKING | `tool_registry.go:280-283` | `toolsByNames` 空名单返回 `nil`，旧 `scheduledAgentTools` 返回非 nil 空切片；内部调用不可观测 |
| IR-NB-04 | NON-BLOCKING | `ai.go:1193-1196` | 对话入口把“非 NeedApproval”一律直通执行并丢弃 Deny 文案；当前 inference 不在目录故不可达，属未来防御性风险 |

### IR-NB-01 `NON-BLOCKING`：`web.search` 规则比设计字面更窄，但保持旧行为

- **证据**：
  - 实现 `tool_registry.go:109-119` 仅在 `strings.HasPrefix(tool.Name, "mcp_")` 时补 `Source=mcp`/`Group=mcp`/`web.search`；对显式 `Source= mcp` 但名称无 `mcp_` 前缀的工具不补 `web.search`。`aitool_alias.go:50-62` 的别名能力匹配又额外要求 `strings.HasPrefix(tool.Name, "mcp_")`。
  - 设计 V5 §3.1 规则 5（`:97`）写“若 `Source == mcp` 或名称有 `mcp_` 前缀：若名称含 `search` 则确保 `Capabilities` 含 `web.search`”；§3.3（`:177`）写“`web_search` 按能力 `web.search`（由 §3.1 第 5 条按旧规则注入……）”；§3.4（`:213`）`mail_advice` 按 `Sources:["mcp"]` + 能力 `web.search` 过滤。
  - 旧实现（`HEAD:aitool_alias.go:57-63`、`HEAD:mail_advice.go:88-95`）只按 `mcp_` 前缀创建/过滤；当前 `initMCPTools`（`aitools_mcp.go:71-77`）生成的名字也都是 `mcp_` 前缀。
- **影响**：对当前全部可达工具（内置、合成、`initMCPTools`、测试注入）行为与旧实现完全等价，不构成功能/安全回归。风险仅在于：若未来出现显式 `Source=mcp` 但非 `mcp_` 前缀的工具，或按设计字面实现/测试 `normalizeTool`/别名能力扩展，当前实现会与设计文本不一致（`web_search` 不纳入、`mail_advice` 视该工具是否被注入能力而定）。
- **建议**：二选一并保持单一来源：①按设计字面扩展 `normalizeTool` 对 `Source == mcp` 的 search 工具注入 `web.search`，并评估 `expandToolAliases` 是否解除前缀守卫（需单独评审是否属行为变更）；②在设计与注释中明确“沿用旧规则：仅 `mcp_` 前缀且名称含 `search`”，避免未来按能力扩展时歧义。12-0a 无需改动代码。

### IR-NB-02 `NON-BLOCKING`：少量测试计划断言未直接覆盖（证据强度弱于 DEL-060 表述）

- **证据**：
  - Test Plan TR-A09 `:106-108` 要求断言 `Internal["llm"]`/`Internal["agent"]` 字段与设计一致；`tool_registry_test.go:76-78` 只断言 `catalog.Internal` 含两个 key，未断言 `Kind/Access/Group/Capabilities/Desc`。实现字段本身与设计一致（`tool_registry.go:152-171`），无功能缺陷。
  - 设计审查 `DEL-057` N-03（`initMCPTools` 的 `readOnly`/`readOnlyHint` → `NeedApproval`/`Access` 映射矩阵未直接测试）仍存在；新测试只测 `mcpToolNeedsApproval` 纯函数与注入后 normalize（`tool_registry_test.go:169-196`）。
  - Test Plan TR-A06 `:96` 提到“`defHasWrite` 仍把 `create_task` 等视为无写工具”；既有 `TestDefHasWrite`（`aijob_agent_test.go:343-368`）未包含 `create_task` 用例；`defHasWrite` 代码未改（`aijob_exec.go:103-123`），且新测试已断言 `create_task` `NeedApproval=false`（`tool_registry_test.go:154-160`），因此行为可由代码 diff + 元数据测试推断，但未被单测直接锁定。
  - Test Plan TR-A06 提到日志分支按 `NeedApproval`；`execAITool` 代码未改（`aitools.go:671-674`），测试未直接断言日志级别。TR-A08 依赖既有 `TestEmailRecipientAllowed`/`TestEmailCCArgs` 与 `aitools_email_test.go`、`aijob_target_test.go` 的 allowWrite 回归，未新增独立用例。
- **影响**：不构成当前实现缺陷；但若未来重构 `Internal` 描述、MCP 初始化映射或 `defHasWrite`，现有 A 组测试可能捕获不到漂移。`DEL-060` 将其全部标为 PASS 的主要依据是“实现一致 + 全量回归通过 + 相关纯函数/注入测试”，表述略强于逐条断言，未发现虚构结果。
- **建议**：后续阶段（如 `stage12-1` 消费 Profile 或 12-0b 改动授权）顺手补 3-4 个小断言/用例：`Internal` 字段逐项、`initMCPTools` 三矩阵、`defHasWrite` 的 `create_task` 用例、日志级别或 `runToolWithApproval` 的无审批写直通。

### IR-NB-03 `NON-BLOCKING`：`scheduledAgentTools` 空名单返回值 nil vs 非 nil 空切片

- **证据**：旧实现 `HEAD:internal/server/aijob_agent.go:264-275` 先 `out := make([]aiTool, 0, len(names))`，空名单返回非 nil 空切片；新 `toolsByNames`（`tool_registry.go:280-283`）在 `len(names)==0` 时返回 `nil`。非空名单/缺失跳过/重复保留/JobID 追加行为一致。
- **影响**：`scheduledAgentTools` 唯一调用方 `aiChatAgentWith`（`aijob_agent.go:155-158`）仅做 `len(tools)==0` 判断，`nil` 与空切片无可观测差异；不影响 JSON/模型 payload/测试。
- **建议**：无需为 12-0a 改动；若追求严格值等价，可在 `toolsByNames` 初始化 `make([]aiTool, 0, len(names))` 并在空名单返回空切片（注意与 `expandToolAliases` 空输入返回 nil 的既有语义区分，后者应保持 nil）。

### IR-NB-04 `NON-BLOCKING`：对话入口对 `Deny` 未显式处理（当前不可达）

- **证据**：`ai.go:1192-1196` 在 `decision != toolAuthNeedApproval` 时直接 `s.execAITool`，包括未来的 `toolAuthDeny`（并丢弃 reason）。实现注释与设计 §3.5（`:241`）均说明正常不会出现 Deny（因为 `AllowApproval=true`，且 `inference` 工具不在 `Ordered`/`ByName`）。
- **影响**：当前任何目录内工具（Access 仅 read/write/execute）都不会触发 Deny；`authorizeTool` 的 inference 拒绝在单测（`tool_registry_test.go:278`）被覆盖，但执行路径若未来有人把 `Access=inference` 工具误放进 `Ordered` 会被直通执行而非拒绝，属于潜在防御性隐患。
- **建议**：在后续变更中改为显式三态处理：`Allow` 直通、`NeedApproval` 走审批、`Deny` 返回错误/拒绝说明（并保留 `reason`）。不影响 12-0a 验收。

## 测试证据核对

### 基线夹具

- 文件：`internal/server/testdata/tool_registry_baseline.json`（2020 行，13 个键：`order_default`、`order_code_ready`、`order_with_mcp`、`payload_default`、`payload_with_mcp`、`alias_files`、`alias_web_search`、`alias_mixed`、`sandbox_alias`、`allow_write_files`、`has_alias_files`、`mail_advice_on`、`mail_advice_off`）。
- **真实性核对**：
  - `order_default`/`order_code_ready`/`order_with_mcp` 与 HEAD 旧 `allTools()` 拼接顺序（`aiTools → pipelineTool → runJobTool → codeTool → mcpTools`）完全对应，`run_code` 在 `run_job` 之后；
  - `alias_mixed` 与旧 `expandToolAliases` 对 `[" files ", "read_file", "web_search", "sandbox", "recall", "recall", "no_such_tool", ""]` 的旧规则输出（files 顺序、web_search 命中 `mcp_*search*`、sandbox 未启用为空、去重、未知保留、空项忽略）一致；
  - `mail_advice_on` 仅含 `mcp_exa_web_search`、`mcp_exa_write_search`（含 NeedApproval=true 的非只读），`mail_advice_off` 为 `null`；
  - `payload_default`（25 项）与 `payload_with_mcp`（29 项）结构与 `aiToolsPayload` 输出一致，未含 `Kind/Access/Group/Capabilities/Source/NeedApproval` 等元数据字段；`aitools.go`、`pipelineTool`/`runJobTool`/`codeTool` 的 Desc/Params 在本次 diff 中未改。
- **是否实施后改写**：文件 mtime `18:43:38` 早于实现代码（`tool_registry.go` `18:44:40`、`aitools.go` `18:44:03`、报告 `18:46+`），未发现实施后重写或测试运行修改夹具的迹象（复跑前后夹具内容/状态不变）。无法从文件本身密码学证明生成时刻，但内容与旧实现语义逐项一致，支持“实施前采集”的声明。

### 测试断言有效性

- `TestToolRegistryCatalogBaseline`（`tool_registry_test.go:56-90`）：顺序与基线逐项相等；payload 用 `require.JSONEq`（数组顺序敏感，可捕获 Name/Desc/Params/顺序变化；不校验字节级 key 顺序，属可接受语义比较）；`llm/agent/update_state/missing` 不在 `ByName`/`Ordered` 且 `aiToolByName` 为 nil；`run_pipeline` 复合/execute/synthetic/能力断言。能有效捕获目录/payload 漂移。
- `TestToolRegistryMetadataTable`（`:92-196`）：逐项断言设计表全部 27 个可执行工具（含 `run_code`）的 `Group/Access/NeedApproval/Source/Capabilities/Kind`；单独断言无审批写工具例外与 `update_state` 元数据；测试注入裸 MCP（读/写 search、大小写 `SEARCH`、fetch）验证前缀兜底与大小写敏感。能有效捕获元数据错标。
- `TestToolRegistryAliasesBaseline`（`:198-215`）：覆盖 `files`/`web_search`/混合/空白/重复/未知/空输入、非只读 MCP search 命中、`SEARCH`/非 search 不命中、`allowWriteAllows`/`hasToolAlias`；结合既有 `TestExpandToolAliases`/`TestAllowWriteAllows`/`TestDefinitionWithToolAliases` 能捕获别名回归。
- `TestToolRegistryProfiles`（`:217-251`）：`chat == allTools`、`pet` 精确有序只读 7 项 + 只读 MCP search、排除 write/execute 与无审批写工具、`mail_advice` 开/关配置与旧名单一致、`toolsByNames` 顺序/跳过缺失；能有效锁定 Profile 行为。仅未直接断言 `llm/agent` 不在 Profile，但各 Profile 精确序列/相等断言已隐含覆盖。
- `TestToolRegistryAuthorizeMatrix`（`:253-291`）：8 子用例覆盖 read、无审批写、静态 allowWrite 别名、对话审批、拒绝文案、复合 execute 允许/拒绝、inference 固定文案；结合既有 `aiapproval_test.go`、`pipeline_test.go`、`aijob_target_test.go` 对 `AllowApproval`/`execPipelineTool`/`checkToolAllowWrite` 的回归，能有效锁定授权迁移。
- `TestToolRegistryScheduledAndBlacklist`（`:293-321`）：名单顺序/缺失跳过、JobID 追加 `update_state` 及元数据、`validateAIJobDefinition` 拒绝 5 个 tool 黑名单 + `api/ai/chat`（共 6 项）；覆盖调度边界。
- 细节缺口见 IR-NB-02（非阻断）。

### 独立复跑命令与结果（未修改仓库文件）

| # | 命令 | 结果 |
|---|---|---|
| 1 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/server -run 'TestToolRegistry' -count=1 -v` | **PASS**：`TestToolRegistryCatalogBaseline`、`TestToolRegistryMetadataTable`、`TestToolRegistryAliasesBaseline`、`TestToolRegistryProfiles`、`TestToolRegistryAuthorizeMatrix`（8 子用例全部 PASS）、`TestToolRegistryScheduledAndBlacklist`；`ok github.com/yiiewang/workbench/internal/server 0.458s` |
| 2 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/server/ ./internal/config/... ./internal/pipeline/... -count=1` | **PASS**：server `ok 23.959s`；config `ok 0.007s`；pipeline `ok 1.217s`（与报告 24.168s/0.009s/1.216s 一致，耗时差异正常） |
| 3 | `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...` | **PASS**（退出码 0） |
| 4 | `CGO_ENABLED=1 go vet -tags sqlite_fts5 ./internal/server/ ./internal/config/... ./internal/pipeline/...` | **PASS**（退出码 0） |
| 5 | `git status --porcelain` 对照复跑前后 | 无新增/变更文件（除本报告尚未写入前状态），测试未污染工作区 |

结论：`DEL-060` 测试报告的测试名称、通过状态、全量包结果及构建/vet 结果与独立复跑一致；未发现伪造或夸大执行结果。未运行 12-0b 的 B 组测试（未授权、未实施，符合范围）。

## 结论与验收建议

- **结论**：**PASS**。12-0a（TASK-001）纯规范化实现完整、行为与既有实现等价、测试与构建通过、范围与授权合规；无 `BLOCKING` 项。
- **非阻断项**：IR-NB-01（`web.search` 规则文字与实现边界）、IR-NB-02（测试覆盖细节缺口）、IR-NB-03（空切片 nil/empty 细节）、IR-NB-04（对话入口 Deny 防御性分支）建议在后续阶段或文档修订中顺手收敛，不阻断 12-0a 验收。
- **验收建议**：
  1. 可按 `DEL-060` / 本报告结果将 12-0a 提交用户验收；验收前无需修改代码；若用户要求证据完全对齐 Test Plan，可补 IR-NB-02 所列小测试（非必须）。
  2. 12-0b 仍未批准（设计 FAIL B-01）、未实施、未测试；需先修订 12-0b 设计/测试计划并重新审查、取得单独实施授权后再进入。
  3. 本次仅代码与测试复核；Commit/Push/部署仍需用户另行授权（`DEC-20261224-017` 未包含）。
  4. 本报告结论仅为独立实施审查结论，**不代表用户验收，也不授予后续阶段实施权限**。
