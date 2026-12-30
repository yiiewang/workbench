# AI Builder 工作流草案（P3-2c）详细设计 V1.1 第 2 轮独立设计审查报告

## 首屏摘要（面向人）

- **一句话结论**：**CONDITIONAL PASS（0 项 BLOCKING）**。第 1 轮 4 项 BLOCKING（B-01 别名绕过、B-02 结构未校验、B-03 契约矛盾、B-04 Validate 不返回版本）在 V1.1 均已实质关闭，N-01~N-15 均已处理且未引入新阻断；安全再审未发现 V1.1 规则下 Builder 生成/发布的工作流存在写/执行/未审批副作用的新路径——`tool/*` 精确匹配只读集合、`llm with.tools` 禁别名且逐个精确判定、`allowWrite` 强制为空、发布前复检均成立；定时任务 job 级 `allowWrite` 当前**不会**突破只读（模型可用工具清单被 `opt.ToolNames` 锁死），但这属于隐含依赖既有运行期行为的假设，设计未写明；另有 14 项文档/契约/边界细节（含审计事件漏 `OrgID/UserID`、通用循环 `RawJSON` 归属、发布路径未做 `llm prompt` 结构检查、元数据漂移影响表述不完整等）列为 NON-BLOCKING，建议实施前/实施中清理。
- **当前状态**：`DEL-296` 第 2 轮独立设计审查完成（仅静态只读核对与只读命令；未运行测试/构建，未修改任何源码、测试、配置、设计文档、Manifest 或既有报告，唯一写入为本报告文件）；`DEL-294` V1.1 可进入实施授权流程。
- **用户需要做什么**：确认是否接受 CONDITIONAL PASS，并决定是否授予 P3-2c 实施/测试权限；建议实施前顺带处理 N-01~N-14（优先 N-01 审计事件 OrgID/UserID、N-02 通用循环 RawJSON 契约、N-04/N-05 风险表述与 job 级 allowWrite 说明）。**本结论不代表用户批准、验收或实施/提交授权。**
- **关键要点**：
  1. **B-01~B-04 已关闭**：`with.tools` 不再展开别名而是拒绝 `toolAliases` 键并逐个精确匹配只读集合（V1.1 §4.2:122、§3.1:105、W3:215）；`checkStructure` 在生成循环内做 `pipeline.Definition.Validate()` + `llm with.prompt` 非空检查（§3:96、§4.3:128、W2:214）；`WorkflowSystemPrompt(tools []ToolBrief)`/`WorkflowUserPrompt`/`WorkflowRepairPrompt` 与通用循环签名统一、`ParseUses` 按三返回值使用（§3:85-95）；`Validate` 后以 `GetVersion` 重取 `validated` 版本（§5.2:161、W4:216）。
  2. **安全再审结论**：运行期三条路径逐一追踪——`tool/<readonly>` 步经 `toolStepGrant`（allowWrite 为空）+ `authorizeTool`；无 tools 的 `llm` 步走 `aiChatOnce`（无 tools payload）；带 tools 的 `llm` 步经 `llmStepGrant` 预授权，但模型可调用名只来自步骤 `with.tools` 且 `execAgentTool` 做名字白名单检查。唯一残留风险是**发布后工具元数据漂移**：`llm with.tools` 中的名字在运行期被 `llmStepGrant` 按名预授权，若该 MCP/插件工具之后变为需审批/写类，会不经审批直接放行（`tool/<name>` 步则会被拒绝）；设计 §9:229 已列为已知限制但只写“定时运行时”，且影响列未明说“跳过审批执行”。
  3. **job 级 `allowWrite`**：`buildAIJobDefinition` 以 `def.AllowWrite = job.AllowWrite` 覆盖（`aijob_target.go:175-176`），但 job 引用已发布只读工作流时不会把写工具加进模型可用清单（`aiChatAgentWith` 只用 `opt.ToolNames`，`execAgentTool` 二次校验 `containsString(names, name)`），`uses/with.tools` 在不可变版本中固定、`expandJobParams` 只替换 `with` 内文本，不能向 `with.tools` 数组追加元素 → **当前不突破只读**；属既有运行期行为、本切片范围外，建议显式写入 §9 并加回归用例（见 N-05）。
  4. **契约/事实核对**：`builder`→`workflow`/`pipeline` 无环；`isWorkflowNameConflict` 的 `"UNIQUE constraint failed: workflow_definitions."` 与 `mattn/go-sqlite3` 实际报错格式匹配（同 `workspace_profiles.go:72`/`plugins.go:69` 做法）；错误映射 `errors.Is` 链与插入位置成立；`workflow.Version` 含 `ValidatedAt`，§6 DTO 字段齐全；W1~W7 可执行且覆盖关键不变量。
  5. **需清理的非阻断细节**：N-01 审计事件片段漏 `OrgID/UserID`（照抄照查不到、W4 payload 断言行不通）；N-02 通用循环返回的 raw 与 `ExtractJSON` 归属未定义（照抄可能让 `Build.Result.RawJSON` 带代码围栏，破坏既有测试）；N-03 发布路径未做 `checkStructure`，可能发布缺 `prompt` 的已验证版本（运行必败但无写副作用）；N-04 漂移风险表述；N-05 job 级 allowWrite 说明；N-06 `update_state` 合成工具范围；N-07 `s.scheduledJobBlacklist` 写法编译不成立；N-08 只读工具 `with.path` 读取范围；N-09 文件边界漏 `server.go` 限流注释；N-10 发布路径 `ErrInvalidInput` 映射文案；N-11~N-14 其它措辞/测试细节。

> 文档类型：`DESIGN_REVIEW`
> Deliverable ID：`DEL-296`
> Stage：`2026-12-30_ai-builder-workflow` / Task ID：`TASK-001`
> 日期：2026-12-30
> 审查对象：`DEL-294` V1.1（`DESIGN_AI_BUILDER_WORKFLOW.md`，237 行）
> 前序审查：`DEL-295` 第 1 轮设计审查（FAIL：B-01~B-04 + N-01~N-15）
> 本轮结论：**CONDITIONAL PASS（0 项 BLOCKING；14 项 NON-BLOCKING）**

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-296` |
| Stage | `2026-12-30_ai-builder-workflow` |
| Task ID | `TASK-001` |
| 日期 | 2026-12-30 |
| 文档类型 | `DESIGN_REVIEW`（第 2 轮独立设计审查） |
| 审查对象 | `DEL-294` AI Builder 工作流草案详细设计 V1.1（`DESIGN_AI_BUILDER_WORKFLOW.md`，237 行） |
| 范围决策 | `DEL-293` / `DEC-20261230-005`；约束来源 `DEC-20261230-001`（只读工具 + `llm` 步骤、`allowWrite` 强制为空、拒绝写工具与 `api/*`） |
| 仓库基线 | `/data/workspace/workbench` @ `24ad005`（工作树仅本阶段治理文档未提交） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer（非 Designer/Implementer），仅依据只读设计/决策/源码独立审查；未修改任何源码、测试、配置、既有文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或实施授权。 |

---

## 方法与限制

1. **静态只读核对**：逐项核对 V1.1 §1~§10 与 `DEC-20261230-005`/`DEC-20261230-001`、第 1 轮报告 `DEL-295`；追踪运行期路径 `internal/server/{pipeline,tool_pipeline,tool_registry,aitools_mcp,aitool_alias,plugin_adapter,aicode,aijob_target,aijob_agent,agent_runtime,ai,aistate,aimemory,aiactivity,capability_providers,pathfs,builder_adapter,builder_http,workflow_adapter,routes,codes,pattern_adapter}.go`、`internal/pipeline/pipeline.go`、`internal/workflow/{workflow,service}.go`、`internal/builder/{builder,prompt}.go` 及测试、`internal/db/workflow_versioning.go`、`internal/db/business_objects.go`、`000034_workflow_versioning.up.sql`、`000035_domain_events.up.sql`、`internal/agent/runtime.go`。
2. **只读命令**：`git log`、`ls`、`grep`、`sed`、`wc`、`cat` 读取源码与迁移；未运行测试/构建（避免写缓存），未修改任何源码或文档（仅创建本报告）。
3. **限制**：不验证尚未编写的实现行为；结论基于 V1.1 文本的安全性、事实准确性、可编译/可实现性、语义一致性与测试可执行性。

---

## 审查对象版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| 受审设计 | `.project-execution/stages/2026-12-30_ai-builder-workflow/design/DESIGN_AI_BUILDER_WORKFLOW.md` | `DEL-294` V1.1（237 行） |
| 前序审查 | `.project-execution/stages/2026-12-30_ai-builder-workflow/review-reports/DESIGN_REVIEW_AI_BUILDER_WORKFLOW.md` | `DEL-295`（FAIL） |
| 本阶段决策 | `.project-execution/stages/2026-12-30_ai-builder-workflow/decisions/DECISION_RECORD_BUILDER_WORKFLOW_SCOPE.md` | `DEL-293` / `DEC-20261230-005` |
| 约束来源 | `.project-execution/stages/2026-12-30_ai-builder-http/decisions/DECISION_RECORD_BUILDER_HTTP_SCOPE.md` | `DEL-280` / `DEC-20261230-001` |
| 阶段清单 | `.project-execution/stages/2026-12-30_ai-builder-workflow/MANIFEST.md` | V3（`DEL-294` V1.1 SUBMITTED） |
| 依赖实现 | `internal/builder`、`internal/workflow`、`internal/server`、`internal/pipeline`、`internal/db` | `24ad005` |

---

## 1. 第 1 轮 BLOCKING 关闭核对

| ID | 核对结论 | 证据 |
|---|---|---|
| B-01 `with.tools` 别名绕过 | **已关闭**。§4.2:122 明确不调用 `expandToolAliases`，对 `stepToolNames` 解析出的每个 token 先拒绝 `toolAliases` 的键、再要求精确命中只读集合；§3.1:105 prompt 同步禁止别名；§4.1:112 只读集合排除别名键；§4.3:128 循环内/落库前/发布前三处执行；W3:215 覆盖 `files`/`web_search`/`sandbox`（含沙箱未启用）、写工具、非字符串/非数组等。判据：`toolAliases` 仅 `web_search`/`files`/`sandbox` 三键（`tool_registry.go:218-222`），运行期 `execPipelineLLM`/`pipelineStepContext` 的 `expandToolAliases`（`pipeline.go:138,411`）在定义中不再可能出现别名字面量，晚绑定通道被切断。 | design:105,112,122,128,215; tool_registry.go:218-222; aitool_alias.go:22-68; pipeline.go:133-138,406-413 |
| B-02 生成循环未做结构校验 | **已关闭**。§3:96/§3:94 把 `checkStructure(def)`（转 `pipeline.Definition` 调 `Validate()` + 每个 `uses=="llm"` 步要求 `with.prompt` 非空字符串）放入每轮 `parse(raw)` 链，位于 `policy(def)` 之前，失败记 `Attempt` 进入修复轮；W2:214 覆盖缺 id、needs 成环、llm 缺 prompt；W4:216 断言三轮写工具输出后 `ErrNoValidDraft` 且不落库。核对：`pipeline.Validate` 不检查 `llm` 步 prompt（仅 `condition/llm`，`pipeline.go:136-141`），`validateAIJobDefinition` 也不检查，故该补充必要且充分。 | design:94-96,128,214,216; pipeline.go:78-117,119-145; aijob_target.go:458-523 |
| B-03 契约签名矛盾 | **已关闭**。§3:85-89 统一 `ParseWorkflowDefinition`/`WorkflowSystemPrompt(tools []ToolBrief)`/`WorkflowUserPrompt`/`WorkflowRepairPrompt`/`BuildWorkflow`；§1.1:29/§3:85 通用循环 `run(ctx, gen, system, userPrompt func(string) string, repairPrompt func(req, prev, err string) string, requirement, parse func(raw string) error) ([]Attempt, string, error)` 可同时适配 `UserPrompt`/`RepairPrompt` 与 `WorkflowUserPrompt`/`WorkflowRepairPrompt`；§4.2:119 使用 `pipeline.ParseUses` 三返回值并处理 `!ok`；`ErrPolicyRejected` 已移除，policy 错误只进 `Attempt.Error`（截断 512B）与修复轮（§3:76,94）。残留 `RawJSON` 归属细节见 N-02。 | design:29,76,85-96,119,122; prompt.go:42-51; pipeline.go:294-308 |
| B-04 Validate 不返回 Version | **已关闭**。§5.1:144 定义 `Version` 为“最近一次成功读取的版本：Validate 成功后重取为 validated，否则 draft”；§5.2:161 步骤 8 明确 `Validate` 成功后 `GetVersion(verID)` 重取；W4:216 断言重取后 `Version.Status=="validated"`。核对：`workflow.Service.Validate` 返回 `([]string, error)`（`service.go:136-165`），`MarkValidated` 已把状态写为 `validated` 并写 `validated_at`（`workflow_versioning.go:168-179`），`GetVersion` 可读回。 | design:144,161,216; service.go:136-165; workflow_versioning.go:146-181,330-345 |

---

## 2. 安全再审（运行期路径追踪）

### 2.1 `tool/*` 步

- `pipelineStepContext` 非 llm 步使用 `toolStepGrant(def)`（`pipeline.go:414-416`），即仅 `def.AllowWrite`（`tool_registry.go:416-419`）。Builder 工作流 `allowWrite` 强制为空（§4.2:118），故正常执行时 `AllowTools` 为空。
- `execPipelineTool` → `staticToolPipeline`（`pipeline.go:109-116`、`tool_pipeline.go:113-175`）：lookup `aiToolByName` 精确查表；guard 取 context grant，`authorizeTool`（`tool_registry.go:330-353`）对 `NeedApproval=false` 的只读工具返回 allow，对 `NeedApproval=true` 且不在 `AllowTools` 的工具因 `AllowApproval=false`（`pipeline.go:423`）返回 deny（不弹审批、不执行）。
- 步骤 `uses` 在已发布版本中不可变；`job` 的 `expandJobParams` 只替换 `with` 内字符串，不改 `uses`（`aijob_target.go:244-255`）。
- **结论**：无写/执行/审批副作用路径。发布后元数据漂移（只读→需审批）对 `tool/*` 步表现为 deny（安全降级），见 2.4。

### 2.2 `llm` 步（无 `with.tools`）

- `execPipelineLLM`：`stepToolNames` 为空 → 不进入 agent 分支；`reasoning` 键被策略拒绝（§4.2:122）；走 `aiChatOnce`（payload 仅 messages，无 tools，`ai.go:833-847`）；`render` 键被拒绝（否则会混入任务数据/RAG，`pipeline.go:124-132`）。**无工具调用、无副作用**。

### 2.3 `llm` 步（有 `with.tools`）

- 策略要求 `with` 键仅 `prompt`/`tools`，`tools` 为字符串数组、非别名、逐个精确命中只读集合（§4.2:122）。
- 运行期 `pipelineStepContext` 对 `names` 再次 `expandToolAliases`（定义里已无别名，等价恒等），`llmStepGrant(def, names)` 将 `def.AllowWrite`（空）∪ `names` 放入 `AllowTools`（`pipeline.go:406-413`；`tool_registry.go:422-429`）。`execPipelineLLM` 以 `ToolNames: names`、`Grant: scope` 调 `aiChatAgentWith`（`pipeline.go:173-185`）。
- `aiChatAgentWith` 只把 `scheduledAgentTools(opt.ToolNames, rctx)` 给模型（`aijob_agent.go:153,181-182`）；每次工具调用经 `execAgentTool` 校验 `containsString(opt.ToolNames, name)`（`aijob_agent.go:217-221`）后才进 `execPipelineTool`，再由 `authorizeTool` 用同一 grant 判定。模型无法调用 `with.tools` 之外的任何名字（即使 `job.AllowWrite` 往 grant 里塞了别的名字）。
- job 上下文下 `scheduledAgentTools` 额外向模型 tools schema 追加 `update_state`（`aijob_agent.go:206-213`），但 `execAgentTool` 名字白名单不含它 → 调用返回 `tool not allowed`，无副作用（见 N-06）。

### 2.4 发布后工具目录/元数据漂移（残留已知限制）

- **`llm with.tools` 步**：`llmStepGrant` 按存储的工具名无条件预授权，`authorizeTool` 对 `grant.AllowTools[tool.Name]` 为真的 `NeedApproval` 工具直接 `toolAuthAllow`（`tool_registry.go:340-348`）。若某只读 MCP/插件工具在发布后被管理员改为 `ReadOnly=false`/注解变化而变为 `NeedApproval=true`（写类），已发布工作流运行该 llm 步时会**跳过审批直接执行**；该路径对定时任务与 `run_pipeline`/手动执行同样生效（共用 `pipelineStepContext`），不限“定时运行时”。
- **`tool/<name>` 步**：无 `AllowTools` 预授权，`AllowApproval=false` → deny（`tool_registry.go:349-352`）。两类步骤行为不同。
- 设计 §9:229 已承认该限制并声明本切片不改运行期授权（§1.2:39、§3:132），属可接受的范围外已知限制；但表述只覆盖“定时运行时”且影响列未明说“仍会被执行”，建议修正（N-04）。另“MCP/插件只读注解由服务端管理员配置/外部声明”是信任边界前提，风险表“缺注解→需审批→排除”（§9:228）正确（`aitools_mcp.go:33-35,84`、`plugin_adapter.go:99-110`、`tool_registry.go:131-137`）。

### 2.5 定时任务 job 级 `allowWrite`

- `buildAIJobDefinition`：`def.AllowWrite = job.AllowWrite`（`aijob_target.go:175-176`），注释“定时执行的授权以任务创建时的静态清单为准；Definition 自带的 allowWrite 不参与”。
- 对已发布只读工作流：`def.AllowWrite` 会被并入 `toolStepGrant`/`llmStepGrant` 的 `AllowTools`（`tool_registry.go:416-428`），但：
  1. 模型可调用名只来自步骤 `with.tools`，且 `execAgentTool` 二次校验 `containsString(opt.ToolNames, name)`（`aijob_agent.go:153,181,199,217-221`）；
  2. `tool/*` 步的 `uses` 固定为只读工具名；
  3. `expandJobParams` 仅替换 `with` 中 `{{params.*}}` 文本，无法向 `with.tools` 数组追加元素，且策略拒绝含占位符的工具名（`aijob_target.go:244-255`）；
  4. `condition/*`、`transform/*`、`api/*` 均被策略拒绝，不经过 `execPipelineAPI`（`execPipelineAPI` 才会使用 `def.AllowWrite` 的 api 条目，`pipeline.go:225-230`）。
- **结论：当前 job 级 `allowWrite` 不突破只读**。但这依赖 `execAgentTool` 名字白名单与 `aijob_agent` 现行实现，设计未写明；属既有运行期行为、本切片范围外（§1.2 声明不改 job 调度与运行时授权）。建议在 §9 显式列出该场景与结论，并加回归用例锁定（N-05）。

### 2.6 只读工具 `with` 参数（`read_file` 等）

- `read_file`/`list_dir`/`search_files` 经 FS Provider：`scope.RootAbs = s.userRoot(ctx)`，`resolvePathUnder`/`safeJoin` 校验真实路径在用户根内（`capability_providers.go:39-42,70-73`、`pathfs.go:151-176,259-275`）；`staticToolPipeline` 的 filepath 阶段另经 `validateFileStepPath` 拒绝 `..`/`://`/空白（`pipeline.go:87-106`）。身份由 `withToolContext` 按 `rctx.OrgID/UserID` 绑定（`pipeline.go:49-76`），不跨用户。
- 残留可接受面：只读工具仍会把**调用者本人**工作区内容读入步骤产出，并可经 `{{ steps.<id>.output }}` 进入后续 llm 步 prompt 送往外部模型网关——这是“只读 + llm”约束下的预期数据流，并非越权；`AllowSymlink` 全局配置属既有行为。建议 §4 补一句边界说明（N-08）。

### 2.7 `readOnlyToolSet` 覆盖面与工具名口径

- `toolCatalog().Ordered` = `aiTools`（内置 + `query_activity`/`remember`/`update_memory`/`recall`/`forget`）+ `run_pipeline`/`run_job` + `codeTool` + `mcpTools` + `pluginTools`（`tool_registry.go:187-210`、`aitools.go:457-470`）。条件 `Access==read && !NeedApproval && !blacklist && 非别名键` 正确排除：写/执行内置工具、`run_code`（Access=execute, NeedApproval）、`run_pipeline`/`run_job`（execute + NeedApproval + blacklist）、需审批 MCP/插件工具；收录只读 MCP/插件工具（`plugin_adapter.go:99-110` 显式设 Access；MCP 空 Access 由 `normalizeTool` 按 NeedApproval 推导，`tool_registry.go:131-137`）。
- `update_state` 不在 `Ordered`，仅 `scheduledAgentTools` 在 job 上下文临时追加（`aijob_agent.go:209-211`），故既不能被策略判定为可用，也不能作为步骤 `uses`（`aiToolByName` 查不到）；且其 `toolMetaByName` 为 `Access=write`（`tool_registry.go:92`）。安全，但设计未写明（N-06）。
- 大小写/空白：策略大小写敏感精确匹配；运行期 `aiToolByName` 为 `ByName` 精确 map 查表（`aitools_mcp.go:43-49`）、`parseUses` 不 trim（`pipeline.go:297-308`）；§4.2:120-122 明确拒绝首尾空白，口径一致。细节：`stepToolNames` 会 trim/去重/丢空（`aijob_target.go:540-568`），策略经同一函数解析，与运行期一致。

---

## 3. 契约/可实现性核对

| 核对项 | 结论 | 证据 |
|---|---|---|
| `builder` 新增 `internal/workflow`+`internal/pipeline` 依赖 | **无环**（两包仅标准库；`business` 仅标准库） | `workflow/workflow.go:5-8`、`workflow/service.go:3-11`、`pipeline/pipeline.go:9-19`、`business/definition.go:5-19` |
| 通用循环签名适配 `Build`/`BuildWorkflow` | **可编译**；`RawJSON` 归属待明确（N-02） | design:29,85-89,94; builder.go:61-97; prompt.go:39-51 |
| `ParseWorkflowDefinition` 在 builder 包、server 复用 | **可行**（server 已导入 builder；`[]byte(ver.DefinitionJSON)` 转换自然） | builder_adapter.go:11; design:85,169 |
| `checkStructure` 包内转换 | **可行**，`workflow.Definition`/`Step` 与 `pipeline.Definition`/`Step` JSON 标签同构 | workflow.go:21-37; pipeline.go:23-41; workflow_adapter.go:8-17 |
| `WorkflowPolicy` 闭包捕获快照 | **可行**（捕获 `set` map 只读共享；落库前/发布前另建新快照） | design:112,129-130,157-158 |
| `ToolBrief`/`Request.Tools` | **兼容**：`Build` 忽略 `Tools`，既有 `Request{Requirement:...}` 调用不变 | design:66-74; builder.go:32-34; builder_adapter.go:87; builder_test.go:37-46 |
| DTO 字段 vs `workflow.Workflow/Version`（含 `ValidatedAt`） | **一致**：§6:194-198 覆盖 `workflow.Version` 全部业务字段（除 CreatedBy）；`Workflow` 字段一致 | workflow.go:39-62; design:142-148,193-198 |
| `Validate` 后 `GetVersion` 重取 | **可行**，状态已落库 | service.go:157-163; workflow_versioning.go:168-179,330-345 |
| 错误映射顺序与 `errors.Is` 链 | **成立**：`ErrValidationFailed` `%w`（`service.go:150,214`）、`ErrInvalidTransition` `%w`（`:206`）、`ErrUnauthorizedOwner` 直接返回（`:254-255`）、`ErrNotFound`/`ErrVersionNotFound`/`ErrChecksumMismatch` 直接返回；新增分支无重叠，插入 business 分支之后与 `ErrNoValidDraft` 之前无冲突 | service.go:136-258; design:174-186; builder_http.go:244-276 |
| `isWorkflowNameConflict` 文本匹配 | **正确**：`mattn/go-sqlite3` 报错为 `UNIQUE constraint failed: workflow_definitions.org_id, workflow_definitions.user_id, workflow_definitions.name`（与 `plugins.go:36`/`workspace_profiles.go:72` 相同前缀匹配方式；`CreateDraft` 直接返回原始错误，`workflow_versioning.go:64-70`） | workflow_versioning.go:55-70; 000034_workflow_versioning.up.sql:12; plugins.go:36 |
| 文件边界 | **基本完整**；`internal/server/server.go` 的限流注释未纳入（N-09）；无迁移、无前端、无 `go.mod` 改动 | design:203-207; server.go:92-93 |
| 行号/符号事实 | **基本准确**；§2:49 `aijob_target.go:458-515` 实为 458-523（误差不阻断） | design:44-61; aijob_target.go:458-523 |

---

## 4. 测试 W1~W7 可执行性核对

| ID | 结论 | 说明 |
|---|---|---|
| W1 | **可执行** | `ParseWorkflowDefinition` 限长 64KiB（`business.MaxJSONBytes`，`business/definition.go:32`）、`DisallowUnknownFields` 仅约束结构体字段、`with` 内键可由策略约束；`ExtractJSON` 限长 `MaxReplyBytes=business.MaxJSONBytes`（`builder.go:24`、`prompt.go:64`）。细节见 N-11。 |
| W2 | **可执行** | fake Generator + fake policy；`checkStructure` 错误来源可复现（`pipeline.go:87-116` 的 id/环/uses 校验）；nil policy/空 Tools 在 Generator 前返回（§3:93）。`RawJSON` 断言依赖 N-02 明确。 |
| W3 | **可执行且覆盖完整** | 各拒绝分支均可由真实策略命中；含 `sandbox`（沙箱未启用时由别名静态拒绝，不依赖 `codeTool()`）、`web_search`、`files`、写工具、需审批 MCP、大小写/空白、api/condition/transform/llm/x/空 uses、非数组/非字符串、with 额外键。建议补只读 MCP/插件正例与 `update_state`（N-06）。 |
| W4 | **可执行（依赖 N-01 修正）** | 新建→`validated` 需 `GetVersion` 重取；`WorkflowID` 路径：先发布 v1 后 `SaveDraft` v2 只插入新行并把 workflow 置 draft，v1 版本行保持 `published`（`workflow_versioning.go:125-135,230-240`），`ListVersions` 断言成立；审计断言要求事件写入 `org_id/user_id`（目前 §5.2:160 片段缺失，见 N-01）。 |
| W5 | **可执行且构造正确** | `llm with.tools:["write_file"]` 经 `validateAIJobDefinition`：`mergeAllowWrite` 并入 `stepDef.AllowWrite` → `checkToolAllowWrite` 放行（`aijob_target.go:498-517,572-580`、`tool_registry.go:340-348`），`Validate` 通过；随后 `PublishBuilderWorkflow` 的 `checkReadOnlyWorkflow` 拒绝为 `ErrWorkflowNotReadOnly`。建议补 `allowWrite` 非空版本断言（N-13）。 |
| W6 | **可执行** | `builderRateLimiter` 为 Server 级单实例（`server.go:92-93`、`builder_http.go:38-66`），先用满 5 次业务生成后工作流生成 429 可测；发布不受 AI 配置影响（§6:200、§5.3:165-171）；超时/跨用户/重名/422/400/审计只记键名均有既有 helper 可复用（`builder_http_test.go:89-280`）。重名用例需处理生成先于 `CreateDraft`（N-13）。 |
| W7 | **可执行** | 迁移最高 `000038`（`E2EMigrationsFinalVersion=38`，`e2e_bootstrap.go:29`），无新迁移；路由断言由两条扩为四条（`builder_adapter_test.go:177-189`）。 |

---

## 发现清单

### BLOCKING

无。B-01~B-04 已关闭，V1.1 规则下未发现可复现的写/执行/未审批副作用路径或编译/语义阻断矛盾。

### NON-BLOCKING

#### N-01 §5.2 步骤 7 的 `workflow.builder_drafted` 事件片段遗漏 `OrgID/UserID`，照抄会使审计事件不可查询、W4 断言失败

- **证据**：design:160 的 `workflow.DomainEvent{Type:..., SubjectType:"workflow_version", SubjectID:verID, WorkflowID:wfID, Actor:"builder", PayloadJSON:...}` 未设置 `OrgID`/`UserID`；`db.AppendDomainEvent` 仅补 `ID`（`workflow_versioning.go:367-378`），`domain_events` 的 `org_id/user_id` 为 NOT NULL（`000035_domain_events.up.sql:2-3`），而 `ListDomainEvents` 按 `org_id`/`user_id` 过滤（`workflow_versioning.go:380-412`）。对照既有 `appendBuilderDrafted` 明确设置 `OrgID/UserID`（`builder_adapter.go:145-148`）。
- **建议**：显式写入 `OrgID: orgID, UserID: userID`（及 `s.db == nil` 保护、PayloadJSON 的确定 JSON 字段名），确保与 W4 的审计断言一致。

#### N-02 通用循环 `run(...) ([]Attempt, string, error)` 未定义返回的 string 与 `ExtractJSON` 的位置，可能破坏 `Build` 既有 `RawJSON` 断言

- **证据**：design:29 签名中 `parse func(raw string) error` 无法返回去围栏后的 JSON；design:94 写“每轮 `parse(raw)`：`ExtractJSON` → `ParseWorkflowDefinition` → …”；若 `run` 直接返回模型原始 reply，则 `Build` 的 `Result.RawJSON` 会包含 ```json 围栏（`builder.go:83-90` 现为 `ExtractJSON(reply)` 的返回值），打破既有 `TestBuildFirstAttemptSucceeds`（`builder_test.go:41` 断言等于 `exampleDefinition`，`builder_test.go:33` 回复带围栏）。
- **建议**：明确由 `run` 统一执行 `ExtractJSON`（`prompt.go:54-71`），把提取后的 raw 传给 `parse` 并作为成功返回值（或 `parse` 改为返回 `(string, error)`）；同时写明 `WorkflowResult.Definition` 由闭包捕获。

#### N-03 `PublishBuilderWorkflow` 未执行 `checkStructure`，可能经 Builder 发布接口发布缺 `prompt` 的已 `validated` 版本（无写副作用但运行必败）

- **证据**：design:169 发布前只做 `ParseWorkflowDefinition` + `checkReadOnlyWorkflow`；`ParseWorkflowDefinition`（design:95）不调用 `pipeline.Definition.Validate()`、不查 `llm with.prompt`；`validateAIJobDefinition` 的 `llm` 分支也不查 prompt（`aijob_target.go:498-517`），`pipeline.Validate` 只查 `condition/llm` 的 prompt（`pipeline.go:136-141`）。因此一份经 `workflows.Service` 直接 `Validate` 成功的 `{"steps":[{"id":"s","uses":"llm","with":{}}]}` 版本可经本接口发布，但 `execPipelineLLM` 运行期直接报 `llm step requires prompt`（`pipeline.go:119-122`）。
- **建议**：`PublishBuilderWorkflow` 复用同一结构检查（或至少校验 `llm with.prompt` 非空），失败映射固定 400；不影响只读安全。

#### N-04 §9:229 元数据漂移风险表述不准确/不完整

- **证据**：`llmStepGrant` 无条件把 `with.tools` 名称放入 `AllowTools`（`tool_registry.go:422-428`），`authorizeTool` 对 `AllowTools[name]` 的 `NeedApproval` 工具直接 allow（`tool_registry.go:340-348`）；该路径在定时任务与 `run_pipeline`/手动执行共用（`pipeline.go:403-432`），不只“定时运行时”。设计 §9:229 只写“定时运行时 `llmStepGrant` 已将其列入 `AllowTools`”，影响列未明说“仍会跳过审批执行”；且 `tool/<name>` 步在漂移后会 deny（`pipeline.go:423`、`tool_registry.go:349-352`），与 llm 步行为不同。
- **建议**：把影响写为“发布后元数据变为需审批时，`with.tools` 中的名字仍会被 `llmStepGrant` 预授权并跳过审批执行（`tool/<name>` 步则被拒绝）”，适用范围改为“所有 pipeline 运行路径”，并明确列为已知限制与 P3-2d/后续切片的复检建议。

#### N-05 定时任务 job 级 `allowWrite` 场景未在设计中说明

- **证据**：`buildAIJobDefinition` 覆盖 `def.AllowWrite = job.AllowWrite`（`aijob_target.go:175-176`），`toolStepGrant`/`llmStepGrant` 会把 `def.AllowWrite` 并入 `AllowTools`（`tool_registry.go:416-428`）；但 `aiChatAgentWith` 仅以 `opt.ToolNames` 构造工具清单（`aijob_agent.go:153,181-182`），`execAgentTool` 校验 `containsString(names, name)`（`aijob_agent.go:217-221`），`expandJobParams` 不改变 `with.tools` 数组元素（`aijob_target.go:244-255`），且 `api/*`/`condition/*`/`transform/*` 已被策略拒绝，因此当前不突破只读。
- **建议**：在 §9（或 §4）明确写出该场景与“当前不突破只读、依赖 `execAgentTool` 名字白名单、本切片不改运行期授权”的结论，并在 W 系列加回归用例（job 引用已发布只读工作流 + `job.AllowWrite:["write_file"]`/别名，断言 llm 步仍只能调用 `with.tools` 中的只读工具、`tool/*` 步不变）。

#### N-06 `update_state` 等合成工具的覆盖范围未写明（安全但需固定）

- **证据**：`update_state` 不在 `toolCatalog().Ordered`（`tool_registry.go:187-210`），仅 `scheduledAgentTools` 在 `rctx.JobID>0` 时追加到模型工具 schema（`aijob_agent.go:206-213`、`agent_runtime.go:68-71`）；`execAgentTool` 名字白名单拦截其调用（`aijob_agent.go:219-221`）；其元数据为 `Access=write`（`tool_registry.go:92`）。`run_pipeline`/`run_job` 在 `Ordered` 中但被 Access/NeedApproval/黑名单排除。
- **建议**：§4.1 注明“合成工具 `run_pipeline`/`run_job` 在目录内被 Access/NeedApproval/黑名单排除；`update_state` 仅在 job 运行期临时注入、不在目录中、策略必然拒绝”；W3 增加 `with.tools:["update_state"]`/`tool/update_state` 拒绝用例。

#### N-07 §4.1 条件 `!s.scheduledJobBlacklist[...]` 与源码不符（包级变量误写为字段）；重名工具口径建议与运行期对齐

- **证据**：`scheduledJobBlacklist` 是包级变量（`aijob_target.go:58-65`），写 `s.scheduledJobBlacklist` 不能编译；另 design:112 遍历 `Ordered` 构造 map 时后见覆盖，运行期 `aiToolByName` 取 `ByName` 先到先得（`aitools_mcp.go:43-49`、`tool_registry.go:200-209`）。
- **建议**：改为 `scheduledJobBlacklist["tool/"+tool.Name]`；`readOnlyToolSet` 以 `catalog.ByName` 或首见优先构造，与运行期一致（正常初始化无重名，仅防御）。

#### N-08 只读工具 `with` 参数读取范围需一句边界说明

- **证据**：`execReadFile`/`execListDir` 使用 `capability.FSScope{RootAbs: s.userRoot(ctx)}`（`aitools.go:848,879`），Provider 经 `resolvePathUnder`/`safeJoin` 限定用户根（`capability_providers.go:39-42,70-73`、`pathfs.go:151-176,259-275`）；`validateFileStepPath` 拒绝 `..`/`://`/空白（`pipeline.go:93-106`）。只读工具不会跨用户读取；但会把用户本人工作区内容输出到步骤结果并可经 `{{ steps.<id>.output }}` 进入 llm prompt 送上游网关（预期数据流）；`AllowSymlink` 为既有全局配置。
- **建议**：§4 补一句“只读工具的参数与读取范围沿用既有工具沙箱与调用者身份；其输出进入 llm 步 prompt 属预期数据流；`AllowSymlink` 属既有平台配置、不在本切片范围”。

#### N-09 文件边界漏 `internal/server/server.go`（限流注释）

- **证据**：`builderLimiter` 注释“仅 POST /api/builder/business/drafts”同时位于 `server.go:92-93` 与 `builder_http.go:37`；design:191 要求“代码注释写明（共享额度）”，但 §7:206 修改清单未列 `server.go`。
- **建议**：把 `internal/server/server.go` 加入修改清单（仅注释）或说明保留现状。

#### N-10 发布路径的空 ID 错误消息沿用了业务定义文案

- **证据**：§5.3:167 空 `wfID`/`versionID` 返回 `builder.ErrInvalidInput`，既有 `writeBuilderError` 分支（`builder_http.go:254-255`）输出 400 “invalid requirement, name or gateway”；P3-2b 发布 handler 是前置检查并给“defId and versionId are required”（`builder_http.go:226-231`）。
- **建议**：工作流发布 handler 前置检查 `wfId/versionId` 空并给专门消息，或为发布路径新增明确映射。

#### N-11 命名/语义小项：`MaxJSONBytes`、`with.tools:[]`、W1 覆盖

- **证据**：design:95 写“`MaxJSONBytes`（64KiB）”，builder 包内无此标识符（应为 `business.MaxJSONBytes`，或复用 `builder.MaxReplyBytes`，`builder.go:22-25`）；`with.tools:[]` 经 `stepToolNames` 归一为空（`aijob_target.go:540-568`），运行期不进入 agent 而走 `aiChatOnce`（`pipeline.go:133-142`），策略未明确是否接受空数组。
- **建议**：写清常量来源与空数组预期（建议接受并文档化为等价于无 tools，或拒绝）；W1 可补 `with.prompt` 缺失（W2 已有）与空数组用例。

#### N-12 开关/额度细节

- **证据**：`newBuilderEnabled` 依赖 `s.business.Enabled()`（`builder_adapter.go:48-50`、`server.go:65`），因此工作流生成被业务服务开关间接门控（§6:191 只写 `builderEnabled`/`workflows` 不可用）；草案 handler 在限流后才做需求/名称/网关校验（与 P3-2b 一致，`builder_http.go:189-198`）。
- **建议**：明确工作流生成复用 `builderEnabled` 是否有意；W6 可补“先 5 次业务生成 → 工作流 429”的顺序与额度消耗说明（输入校验失败也耗额度）。

#### N-13 W5/W6 细节补充

- **证据**：W5（design:217）未覆盖 `allowWrite` 非空版本的发布拒绝（策略 §4.2:118 与 `ParseWorkflowDefinition` 均已拒绝并映射 `ErrWorkflowNotReadOnly`）；W6 重名用例（design:218）第二次生成在 `CreateDraft` 之前会再调用一次 LLM（流程 §5.2:157-159），测试需准备两轮 fake reply 或同一回复，并注意与限流 5 次共享。
- **建议**：W5 加 `allowWrite` 非空拒绝断言；W6 注明 fake LLM 轮次。

#### N-14 §2:49 行号范围小误差

- **证据**：design:49 引 `aijob_target.go:458-515`，`validateAIJobDefinition` 实际 458-523（`api`/`llm`/`default`/返回值在 479-523）。其余 §2 引用（`service.go:85,136-165,167-195,197-221,242-258,47-57`、`workflow_adapter.go:30-43`、`pipeline.go:78-118,294`、`ai.go:833-847,870`、`tool_registry.go:218-222,422-428,28-33,128-136`、`aitool_alias.go:22-64`、`aitools_mcp.go:30-35,84`、`plugin_adapter.go:99-107`、`aijob_target.go:58-65`、`000034:12`、`workflow_versioning.go:55-70`）核对准确。
- **建议**：改为 458-523。

---

## 结论与是否可进入实施

- **整体结论**：**CONDITIONAL PASS**（**0 项 BLOCKING**；14 项 NON-BLOCKING：N-01~N-14）。
  - **已关闭**：B-01~B-04 均按第 1 轮要求实质关闭；N-01~N-15 均已处理或转化为上述更细的 N 项，未引入新阻断。
  - **安全结论**：V1.1 规则下（仅 `tool/<只读工具>` + `llm`、`allowWrite` 为空、`with.tools` 禁别名且逐个精确判定、`with` 仅 `prompt/tools`、三处复检）未发现新的写/执行/需审批副作用路径；job 级 `allowWrite` 当前不突破只读；发布后工具元数据漂移是既有限制，设计已列入 §9 但表述需按 N-04/N-05 补正。
- **是否可进入实施**：**可进入实施授权流程**（接受 CONDITIONAL PASS），建议实施前/实施中处理 N-01~N-05（尤其 N-01 审计事件 OrgID/UserID、N-02 通用循环 RawJSON 契约、N-03 发布结构检查、N-04/N-05 风险表述与回归用例），其余 N 项可随实施清理。**本审查结论不代表用户批准、验收或实施/提交授权。**
- **声明**：本次仅静态审查与只读命令，未运行测试/构建，未修改任何源码、测试、配置、设计文档、Manifest、STAGES.md 或既有报告，仅创建本报告文件 `DESIGN_REVIEW_AI_BUILDER_WORKFLOW_ROUND2.md`（`DEL-296`）。Manifest 中 `DEL-296` 的登记与版本号由 Maintainer 后续按治理流程更新。
