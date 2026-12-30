# AI Builder 工作流草案（P3-2c）详细设计 V1 第 1 轮独立设计审查报告

## 首屏摘要（面向人）

- **一句话结论**：**FAIL**（4 项 BLOCKING：B-01 `with.tools` 别名展开存在空展开/晚绑定绕过只读策略；B-02 生成修复循环未做结构校验，结构非法的模型输出会落库为不可校验草案；B-03 设计内部契约签名自相矛盾且通用循环缺少工作流 prompt 注入；B-04 `Validate` 不会返回更新后的 `Version`，设计流程与 W4 断言无法按描述达成）。另有 15 项 NON-BLOCKING。
- **当前状态**：`DEL-295` 第 1 轮独立设计审查完成（仅静态只读核对；未运行测试/构建，未修改任何源码、测试、配置、设计文档、Manifest 或 STAGES.md，唯一写入为本报告文件）；`DEL-294` V1 需修订并复审后再进入实施授权。
- **用户需要做什么**：退回 Designer 修订 V1（至少 B-01~B-04），修订后可发起第 2 轮独立设计审查；本结论不代表用户批准、验收或实施授权。
- **关键要点**：
  1. **安全边界总体方向正确但有一处实质缺口**：`allowWrite` 强制为空、拒绝 `tool/*` 非只读工具、拒绝 `api/condition/transform`、`llm` 步 `with` 只允许 `prompt/tools`、发布前复检、版本不可变（无 TOCTOU 内容篡改）均成立；但 `llm` 步 `with.tools` 采用“展开后再判只读”会在别名当前展开为空（如沙箱未启用时的 `sandbox`、无匹配 MCP 的 `web_search`）或后续新增 MCP/工具时漏放/放大授权（见 B-01）。
  2. **事实核对大部分通过**：`canonicalize` 不拒未知字段（`workflow/service.go:47-57`）；`db.CreateDraft` 重名返回原始 SQLite 错误（`workflow_versioning.go:64-70`）；`resolveVersion` 空 `versionID` 取 `CurrentVersionID`（`service.go:247-249`）；`expandToolAliases` 会丢弃“目标不存在”的别名（`aitool_alias.go:43-49`）、`web_search` 按能力匹配 `mcp_*`（`:50-62`）；`aiToolByName` 只查 `Ordered`（`aitools_mcp.go:43-49`）；MCP `Access` 由 `NeedApproval` 推导（`tool_registry.go:131-137`、`aitools_mcp.go:33-35,84`）；`stepToolNames` 接受 `[]string`/`[]any` 并 trim/去重（`aijob_target.go:540-568`）。
  3. **`internal/builder` 新增 `internal/workflow` 依赖无环**：`workflow` 仅依赖标准库（`internal/workflow/workflow.go:5-8`、`service.go:3-11`）；`builder` 已依赖 `business`、后者不依赖 `builder`，无循环。
  4. **错误映射链成立**：`workflow.ErrValidationFailed` 用 `%w` 包装（`service.go:150,214`），`ErrUnauthorizedOwner` 在 `resolveVersion` 直接返回（`service.go:254-255`），`ErrNotFound`/`ErrVersionNotFound`/`ErrInvalidTransition` 均可 `errors.Is` 命中；`writeBuilderError` 插入位置无分支冲突。
  5. **P3-2 路由断言已是“两条”**（`builder_adapter_test.go:186-189`），设计扩为四条并把 `builder_adapter_test.go` 纳入文件边界，无 P3-2b 式遗漏；`builderLimiter` 为 Server 级单实例（`builder_http.go:37-66`），共享额度可测。
  6. **关键修订**：B-01 别名晚绑定、B-02 结构校验前置、B-03 契约统一与 prompt 参数化、B-04 `Validate` 后重取版本；其余见 N 项。

> 文档类型：`DESIGN_REVIEW`
> Deliverable ID：`DEL-295`
> Stage：`2026-12-30_ai-builder-workflow` / Task ID：`TASK-001`
> 日期：2026-12-30
> 审查对象：`DEL-294` V1（`DESIGN_AI_BUILDER_WORKFLOW.md`，193 行）
> 本轮结论：**FAIL**（4 项 BLOCKING；15 项 NON-BLOCKING）

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-295` |
| Stage | `2026-12-30_ai-builder-workflow` |
| Task ID | `TASK-001` |
| 日期 | 2026-12-30 |
| 文档类型 | `DESIGN_REVIEW`（第 1 轮独立设计审查） |
| 审查对象 | `DEL-294` AI Builder 工作流草案详细设计 V1（`DESIGN_AI_BUILDER_WORKFLOW.md`，193 行） |
| 范围决策 | `DEL-293` / `DEC-20261230-005`；约束来源 `DEC-20261230-001`（只读工具 + `llm` 步骤、`allowWrite` 强制为空、拒绝写工具与 `api/*`） |
| 仓库基线 | `/data/workspace/workbench` @ `24ad005`（工作树仅本阶段治理文档未提交） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer（非 Designer/Implementer），仅依据只读设计/决策/源码独立审查；未修改任何源码、测试、配置、既有文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或实施授权。 |

---

## 方法与限制

1. **静态只读核对**：逐节对照设计 §1~§10 与 `DEC-20261230-005`/`DEC-20261230-001`，核对 `internal/builder/{builder,prompt}.go` 及测试、`internal/workflow/{workflow,service}.go`、`internal/pipeline/pipeline.go`、`internal/server/{builder_adapter,builder_http,workflow_adapter,pattern_adapter,tool_registry,aitools,aitools_mcp,aitool_alias,aijob_target,aijob_agent,aijob_lint,pipeline,routes,codes,aicode,aistate,app,builder_adapter_test,builder_http_test}.go`、`internal/db/workflow_versioning.go` 与 `000034_workflow_versioning.up.sql`、`internal/business/{service,definition}.go`、`internal/db/business_objects.go`。
2. **只读命令**：`git log`/`git status`、`grep`、`sed`、`awk` 读取源码；未运行测试/构建（避免写缓存），未修改任何源码或文档（仅创建本报告）。
3. **限制**：不验证尚未编写的实现行为；不评价 UI、Prompt 文案质量。结论基于 V1 文本的安全边界、事实准确性、可编译/可实现性、语义一致性与测试可执行性。

---

## 审查对象版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| 受审设计 | `.project-execution/stages/2026-12-30_ai-builder-workflow/design/DESIGN_AI_BUILDER_WORKFLOW.md` | `DEL-294` V1（193 行） |
| 本阶段决策 | `.project-execution/stages/2026-12-30_ai-builder-workflow/decisions/DECISION_RECORD_BUILDER_WORKFLOW_SCOPE.md` | `DEL-293` / `DEC-20261230-005` |
| 约束来源 | `.project-execution/stages/2026-12-30_ai-builder-http/decisions/DECISION_RECORD_BUILDER_HTTP_SCOPE.md` | `DEL-280` / `DEC-20261230-001` |
| 阶段清单 | `.project-execution/stages/2026-12-30_ai-builder-workflow/MANIFEST.md` | V2（`DEL-294` SUBMITTED；`DEL-295` 未登记） |
| 依赖实现 | `internal/builder`、`internal/workflow`、`internal/server`、`internal/pipeline`、`internal/db` | `24ad005` |
| 格式参考 | `.project-execution/stages/2026-12-30_ai-builder-http/review-reports/DESIGN_REVIEW_AI_BUILDER_HTTP.md` | `DEL-282` |

---

## 关键事实与安全边界核对

| 核对项 | 结论 | 证据 |
|---|---|---|
| 设计 §3 依赖 `internal/workflow` 是否成环 | **通过** | `workflow.go:5-8` 与 `service.go:3-11` 仅标准库；`workflow_adapter` 在 server；无环 |
| `canonicalize` 不拒未知字段 | **通过** | `workflow/service.go:47-57` 用普通 `json.Unmarshal` |
| `db.CreateDraft` 重名返回原始 SQLite 错误 | **通过** | `workflow_versioning.go:64-70` 直接 `return ..., err` |
| `resolveVersion` 空 `versionID` 语义 | **通过** | `service.go:242-258` 空串取 `wf.CurrentVersionID`（故 handler 与 server 方法都必须拒绝空 `versionId`，见 N-04） |
| `expandToolAliases` 行为 | **通过（但有别名漏放）** | `aitool_alias.go:22-68`；目标不存在时不加入（`:45-49`）→ 空展开绕过，见 B-01 |
| `aiToolByName` / `mcpToolNeedsApproval` | **通过** | `aitools_mcp.go:33-35,43-49,84`；`tool_registry.go:96-157`（`:131-137` 由 `NeedApproval` 推导 `Access`） |
| `stepToolNames` | **通过** | `aijob_target.go:540-568`（`[]string`/`[]any`、trim、去重、非法类型报错） |
| `scheduledJobBlacklist` | **通过** | `aijob_target.go:58-65`；设计再查 `"tool/"+name` 正确 |
| `Validate` 注入 `validateAIJobDefinition` 的关系 | **基本正确，需澄清** | `workflow_adapter.go:30-43`；`validateAIJobDefinition`（`aijob_target.go:458-523`）会放行 `llm with.tools` 中的写工具（`mergeAllowWrite` `:469-477,572-580`）以及 `api` GET、`condition/*`、`transform/*`，**不承担只读职责**；设计“只读策略是其上更严格子集”结论正确，但“含 checkToolAllowWrite 的工具授权校验”易被误读（见 N-07） |
| 发布前复检是否可被 TOCTOU 绕过 | **内容篡改不可行；晚绑定别名/元数据可行** | 版本表无 `UPDATE definition_json`（`workflow_versioning.go` 仅 `SaveDraft` 插入新版本、`Publish/MarkValidated` 改状态）；但工具注册表随配置/插件/MCP/沙箱变化，见 B-01 与 N-08 |
| 错误映射 `errors.Is` 链 | **通过** | `ErrValidationFailed` `%w`（`service.go:150,214`）；`ErrUnauthorizedOwner`（`:254-255`）；`ErrNotFound`（`workflow_versioning.go:300-307`）；`ErrVersionNotFound`（`:330-346`） |
| 路由断言扩四条 | **通过** | 当前测试已断言 2 条（`builder_adapter_test.go:177-189`），文件边界已纳入该测试（设计 `:164`） |
| 限流共享 | **通过** | `Server.builderLimiter` 单实例（`server.go:92-93`、`builder_http.go:37-66`） |
| 无迁移/E2E schema 38 | **通过** | 迁移最高 `000038_business_objects.up.sql`；本设计无 DDL |

---

## 发现清单

### BLOCKING

#### B-01 `llm` 步 `with.tools` 的别名“先展开再判只读”存在空展开与晚绑定绕过，无法真正保证发布后的只读边界

- **违反要求**：`DEC-20261230-005`/`DEC-20261230-001`「AI 生成工作流仅允许只读工具与 `llm` 步骤、拒绝写工具」；设计自身 §4:101「先 `expandToolAliases` 再逐个判只读，展开后含写工具即拒绝」与首屏:8「安全边界由服务端策略校验，在落库前与发布前各执行一次」。
- **证据**：
  - 设计 §4:101 只要求对**展开结果**逐个 `isReadOnlyTool`，未要求别名必须展开为非空、也不禁止在 `with.tools` 中保存别名。
  - `expandToolAliases`（`internal/server/aitool_alias.go:22-68`）对 `sandbox`（`tool_registry.go:221` → `Names:["run_code"]`）只在 `run_code` 已存在时加入（`:43-49`）；沙箱不可用时 `codeTool()` 返回 `nil`（`aicode.go:91-93`），`sandbox` 展开为空 `[]`，策略循环没有名字可判，**放行**。`web_search`（`tool_registry.go:219` → `Capabilities:["web.search"]`）在无匹配 `mcp_*` 搜索工具时同样展开为空，**放行**；即使当前非空，后续新增匹配的 MCP 工具也会加入同一别名展开（`:50-62`）。
  - 运行期 `execPipelineLLM` 会在当时目录上**再次展开**（`pipeline.go:133-138`），`pipelineStepContext` 用展开后的名字构造 `llmStepGrant`（`pipeline.go:403-432`、`tool_registry.go:422-428`），`splitAllowWrite` 又会展开别名并把结果放进 `AllowTools`（`tool_registry.go:390-412`）。`authorizeTool`（`tool_registry.go:330-353`）对 `NeedApproval` 工具在 `AllowTools[name]` 为真时直接 `toolAuthAllow`。
  - 具体复现：在沙箱未启用时生成/发布 `{"steps":[{"id":"s","uses":"llm","with":{"prompt":"x","tools":["sandbox"]}}]}` → `checkReadOnlyWorkflow` 看到空展开，通过并落库/发布；之后启用沙箱（`codeTool()` 返回 `NeedApproval:true` 的 `run_code`，`aicode.go:116-120`），同一已发布版本运行期 `sandbox` 展开为 `run_code`，`llmStepGrant` 将其预授权，模型可执行任意代码。`web_search` 同理：发布后新增的 MCP 搜索工具（甚至 `NeedApproval:true`）会被该别名自动纳入并预授权，无需重新校验。
  - 即使不考虑“后续变化”，`with.tools:["sandbox"]` 在沙箱禁用时也绕过了设计“拒绝 `run_code` / 写操作”的语义（模型意图被静默当作无工具执行）。
- **影响**：已发布的“只读”工作流可在配置变化（沙箱启用、MCP/插件工具增删或注解变化）后获得执行/写工具权限，并在无审批管线中直接放行；发布前复检对别名晚绑定无效。
- **建议**：
  1. 策略层**拒绝别名**：对 `stepToolNames` 解析出的每个原始 token，若命中 `toolAliases`（`files`/`web_search`/`sandbox`）直接拒绝（要求模型只输出具体工具名），或对别名做展开后要求“每个原始 token 至少展开出一个工具且全部只读”，但前者才能消除晚绑定；
  2. 更彻底：将 `with.tools` 规范化/固化为具体工具名后再落库（需在保存前改写定义，且与“原样保存 RawJSON”策略一致化），或在 job 执行期对 `workflowVersionId` 再次执行只读策略（本切片声明不改 job 运行时的话至少应选“拒绝别名”）；
  3. W3 增补 `sandbox`（沙箱禁用时也必须拒绝）、`web_search`（无 MCP 命中时拒绝/有命中时按具体工具判定）、后续新增 MCP 工具的回归用例。

#### B-02 生成修复循环未校验 pipeline 结构（及 `llm` 步 `prompt`），结构非法的模型输出会落库为不可校验草案并阻断重试

- **违反要求**：设计 §1.1:28-30「解析器…失败视为本轮无效进入修复」、§3:81「任一失败记 Attempt 并进入修复轮」、§5.1:125-135「BuildWorkflow → 落库 → Validate → Simulate」及「模型三次输出写工具流程 → `ErrNoValidDraft` 且不落库」的数据洁净意图；§2:53 明确 pipeline 结构校验“经 `Validate` 生效”。
- **证据**：
  - 设计 `ParseWorkflowDefinition` 仅「`DisallowUnknownFields`、尾随拒绝、限长、steps 为空拒绝」（§3:75、§1.1:29），`checkReadOnlyWorkflow` 只判 `allowWrite`、`uses` kind、`tool`/`with.tools` 只读与 `llm with` 键集合（§4:98-104）；两者都不调用 `pipeline.Definition.Validate()`，也不检查 `llm` 的 `prompt`。
  - `workflow.Service.Validate` 才调用注入的 `validateAIJobDefinition` → `def.Validate()`（`workflow_adapter.go:34-40`、`aijob_target.go:458-462`、`pipeline.go:78-117`）。
  - 可复现：模型输出 `{"name":"x","steps":[{"uses":"llm","with":{"prompt":"hi"}}]}`（缺 `id`）→ 严格解码把 `ID` 解为零值不报错，策略按 `llm` 放行 → `CreateDraft`/`SaveDraft` 已落库 → `Validate` 返回 `steps[0].id invalid` 包装的 `ErrValidationFailed` → 映射 400 “invalid workflow”，`attempts` 仅 `ErrNoValidDraft` 回填，用户得不到“修复轮”；且同名重试会命中 `workflow_definitions` UNIQUE 返回 409。同理 `needs` 成环、重复/非法 id、`>50` 步、`when`/`if`/`retry` 非法都会落库后失败。
  - 另一可复现：模型输出 `{"name":"x","steps":[{"id":"a","uses":"llm","with":{}}]}` → `pipeline.Validate` 不校验 `llm` 的 `prompt`（`pipeline.go:78-117` 只对 `condition/llm` 检查 prompt，`validateCondition` `:136-141`），`validateAIJobDefinition` 也不检查；`Validate` 会成功标记 `validated`，但运行期在 `execPipelineLLM` 直接返回 `llm step requires prompt`（`pipeline.go:119-122`），发布出一份必然失败的“已验证”工作流。
  - 设计 §5.1:133 虽声明“已落库后失败返回已有 Workflow/Version + 错误，不补偿删除”，但未意识到 `BuildWorkflow` 的成功条件比 `Validate` 宽松，导致常见模型结构错误**全部**落入此路径而非修复轮（与业务定义的 `business.ParseDefinition` 全量校验不同）。
- **影响**：高频浪费 LLM 配额、用户只见 400 无 attempts、留下不可删除/不可校验的孤儿草案霸占唯一工作流名（后续同名 409）；可能把缺 prompt 的工作流标为 `validated` 并允许发布，运行期必败。
- **建议**：
  1. 在 `BuildWorkflow` 的解析/策略回调中（或 `checkReadOnlyWorkflow` 开头）执行 `workflowToPipeline(def).Validate()`（server 侧已有转换，`workflow_adapter.go:8-17`），把结构错误作为本轮 Attempt 进入修复；
  2. 同时校验 `llm` 步 `with.prompt` 为非空字符串、`tool` 步 `uses`/`with` 基本形态（无需重复工具参数 schema），使 `Validate` 在策略通过后**结构性必然成功**（或在落库前预跑注入的 `validateAIJobDefinition` 等价校验）；
  3. W1/W2/W4 增补：缺 `id`、`needs` 环、超 50 步、非法 `when/retry/if`、缺 `prompt` 的用例，断言进入修复轮且成功前不落库/无孤儿草案。

#### B-03 设计内部契约签名自相矛盾、通用循环缺少工作流 user/repair prompt 注入，按文实现无法编译或会生成错误提示词

- **违反要求**：审查重点「契约可编译/可实现：`WorkflowSystemPrompt(tools)` 与 `Request.Tools` 的签名一致性；通用循环抽取后 `Build` 行为不变的可行性；`errors.Is` 链」；设计 §1.1:28-30 自身要求“新增工作流 prompt（`WorkflowSystemPrompt`/`WorkflowUserPrompt` 复用分隔块）”。
- **证据**：
  - 设计 §3:76 声明 `func WorkflowSystemPrompt() string`，但同文件 §3.1:92 又写「`WorkflowSystemPrompt` 签名改为 `WorkflowSystemPrompt(tools []ToolBrief) string`」；§3 的“新增”清单未列 `WorkflowUserPrompt`，而 §1.1:29 声称新增它。
  - 通用循环签名 `run(ctx, gen, system, requirement, parse func(raw string) error)`（§1.1:28）没有传入 user/repair prompt 构造函数；现有 `UserPrompt`/`RepairPrompt` 文案硬编码「请为以下需求生成**业务对象定义** JSON」（`internal/builder/prompt.go:42-51`）。若按该签名复用，工作流请求的 user 轮会要求模型生成“业务对象定义”，与工作流 system prompt 冲突，模型很可能持续输出业务定义并三轮失败；若 `run` 内部写死 `UserPrompt`，`Build` 行为虽不变但工作流通道不可用。
  - 设计 §4:99 写 `kind, name := pipeline.ParseUses(step.Uses)`，而 `pipeline.ParseUses` 实际返回三值 `(kind, name string, ok bool)`（`internal/pipeline/pipeline.go:294-310`）；且未说明 `!ok`（如 `uses:"tool/"`、`uses:"/"`）的拒绝分支。照抄会产生编译错误或漏分支。
  - 另：`WorkflowResult.Definition` 需由 `parse func(raw string) error` 的闭包回填，签名本身可工作但设计未说明闭包捕获与 `RawJSON` 赋值位置；`ErrPolicyRejected`（§3:65）既声明为导出变量又称“不对外返回”，未定义它与 policy 原始错误的包装关系。
- **影响**：实施者必须自行猜测签名/改写通用循环；若照文实现会编译失败或工作流 prompt 退化为业务对象提示词，W2 的“policy 拒绝 → 修复轮 prompt 含拒绝原因”可能通过但真实生成质量/行为不可预期。
- **建议**：
  1. 统一 §3 与 §3.1 的签名：`WorkflowSystemPrompt(tools []ToolBrief) string` 与 `WorkflowUserPrompt`/`WorkflowRepairPrompt`（复用 `<<< >>>` 分隔与截断逻辑，声明清晰）；
  2. 将通用循环参数化为 `run(ctx, gen, system, userPrompt, repairPrompt func(...) string, parse func(raw string) error)`（或把“提示词构造器”作为一个小接口），`Build` 传入业务 prompt 构造器以保持既有行为与测试原样通过，`BuildWorkflow` 传入工作流构造器；
  3. 修正 `ParseUses` 三值用法并明确 `!ok` 拒绝；明确 `ErrPolicyRejected` 是否包装及 `Attempt.Error` 的截断（≤512 字节）与不含用户原文。

#### B-04 `BuildWorkflowDraft` 声明的 `Version` 状态（Validate 成功为 `validated`）无法由所述流程达成：`workflow.Service.Validate` 不返回 Version

- **违反要求**：设计 §5.1:117-121 `WorkflowDraftResult.Version // Validate 成功为 validated，否则 draft`、§5.1:130-132 步骤 5~7、W4「新建 → validated」。
- **证据**：
  - `internal/workflow/service.go:136-165`：`func (s *Service) Validate(...) ([]string, error)` 仅返回 `warnings`；内部 `MarkValidated` 返回的新版本被丢弃（`:157-163`），调用方拿不到 `validated` 版本。
  - 对比 `business.Service.Validate` 返回 `(BusinessVersion, error)`（`business/service.go:150-170`），P3-2b 才可直接 `out.Version = validated`；设计步骤 5 只在 `SaveDraft` 后调用 `GetWorkflow`（工作流元数据，不返回 Version），步骤 6 审计、步骤 7 `Validate → Simulate` 均未说明重取版本。
  - 若按流程实现，`out.Version` 保持 `CreateDraft/SaveDraft` 返回的 `draft` 版本（`service.go:109-112,121-124`），响应中 `version.status` 为 `draft`，W4 断言直接失败；且 `Validate` 失败时设计又要求返回“已有 Version”，需要明确失败时是否仍回填已落库的 draft 版本（当前 `workflow_service.Validate` 返回空 warnings + err）。
  - 另 `workflow.Simulation` 自身已有 `Warnings`（`workflow.go:79-84`），与 `WorkflowDraftResult.Warnings` 重复，DTO 来源未定义（见 N-05）。
- **影响**：HTTP 草案响应契约（`version.status`）与 W4 不成立；实施者若机械照抄 `pattern_adapter.ConfirmPattern`（`pattern_adapter.go:131-142` 同样未在 Validate 后重取 Version），会返回 `draft`。
- **建议**：在流程中明确：`Validate` 成功后调用 `s.workflows.GetVersion(ctx, orgID, userID, out.Version.ID)` 刷新 `out.Version`（并同步 `ValidatedAt`）；`Validate` 失败时返回已落库的 draft `Version` + 错误；`Warnings` 取 `Validate` 返回值，`Simulation` 字段单独映射；实现测试断言 `version.status == "validated"`、`validatedAt` 非空。

---

### NON-BLOCKING

#### N-01 W5 的「含 `write_file` 的版本并 Validate 后」需要特定构造，按字面写 `tool/write_file` 步骤无法通过 `Validate`

- **证据**：`validateAIJobDefinition` 对 `tool` 步调用 `checkToolAllowWrite`（`aijob_target.go:469-477,526-536`），`write_file` 的 `NeedApproval=true`（`aitools.go:225-241`）且 `def.AllowWrite` 为空时 `authorizeTool` 返回 `toolAuthDeny`（`tool_registry.go:330-353`）；因此设计 W5（`:175`）若构造 `tool/write_file` 步骤，`Validate` 会先失败，到不了 `PublishBuilderWorkflow`。可行写法是 `llm` 步 `with.tools:["write_file"]`（`validateAIJobDefinition` 的 `mergeAllowWrite` `:572-580` 会把它并入该步预授权，从而 `Validate` 通过），或显式 `allowWrite:["write_file"]`（但会被策略以 allowWrite 非空拒绝，测不到写工具分支）。建议在 W5 写明构造与预期拒绝分支（`ErrWorkflowNotReadOnly`），并分别覆盖 `allowWrite` 非空与 `llm with.tools` 写工具两种版本。

#### N-02 W3 绕过用例不完整

- **证据**：设计 W3（`:173`）只覆盖 `files`、`render`/`maxRounds` 等；缺少：`sandbox`（沙箱禁用空展开，即 B-01）、`web_search`（MCP 命中/未命中/后续新增）、`llm` 步 `uses:"llm/x"`（`parseUses` 返回 `kind="llm", name="x"`，`pipeline`/`validateAIJobDefinition` 都不看 name，当前会被策略与 Validate 接受，需明确拒绝或文档化）、`with.tools` 含 `api/...`/`email:...`、`with.tools` 非数组、`with.prompt` 缺失/非字符串、`with` 含 `reasoning`/未知键、非法 `uses`（`tool/`、`/x`、空串）以及 MCP 工具 `ReadOnlyHint` 推导的只读/需审批正反例。建议补齐并在策略实现中对 `kind=="llm" && name!=""` 显式拒绝。

#### N-03 W4「当前已发布版本不变」在 workflow 模型中需按版本状态断言，且 `Workflow` 无 `PublishedVersionID`

- **证据**：`workflow.Workflow` 字段仅 `CurrentVersionID/Status`（`workflow.go:39-49`），没有业务定义的 `PublishedVersionID`；`db.SaveDraft` 会把 `workflow_definitions.status` 改回 `draft` 并推进 `current_version_id`（`workflow_versioning.go:125-135`），旧 published 版本行本身不被修改（除非再次 Publish 将其标为 superseded）。建议 W4 通过 `ListVersions` 断言旧版本仍为 `published`、新版本为 `draft`，并通过 domain events 无新增 `workflow.published` 验证未发布。

#### N-04 `PublishBuilderWorkflow` 应自行拒绝空 `versionID`，并明确版本 JSON 解析失败映射

- **证据**：`workflow.Service.resolveVersion` 对空 `versionID` 会取 `wf.CurrentVersionID`（`service.go:242-249`），设计只在 HTTP handler 层写「wfId/versionId TrimSpace 后为空 400」（§6:158）；server 方法（§5.2:138）直接 `GetVersion(versionID)` 目前虽会以 `ErrVersionNotFound` 兜底，但建议方法入口显式拒绝空串以防未来改为调用 `Publish` 时误发布当前版本。另 `ver.DefinitionJSON` 解析失败（GetVersion 已验 checksum，但 JSON 损坏）应返回固定 500/400 错误而非落入 default 记录未知内部错误；建议在设计写明。

#### N-05 §5.2/§6 发布接口返回类型与 DTO 未定义；草案 DTO 字段未展开

- **证据**：设计 §5.2 的 `PublishBuilderWorkflow` 未写返回签名/返回内容，§6 只定义草案响应 `{workflow, version, warnings, simulation, attempts}`，未写发布响应结构（P3-2b 发布返回 `{definition, version}`，`builder_http.go:237-240`）；`workflow.Workflow`/`workflow.Version` 无 JSON tag（`workflow.go:39-62`），`workflow.Simulation` 字段是大写开头且与 `WorkflowDraftResult.Warnings` 重复（`:79-84`）。建议像 P3-2b 一样给出显式 `builderWorkflowDTO`/`builderWorkflowVersionDTO`/`builderWorkflowSimulationDTO` 字段与 camelCase tag（尤其 `currentVersionId`、`definitionJson`、`validatedAt`、`publishedAt`），并明确发布响应与 `PublishBuilderWorkflow` 返回 `(workflow.Workflow, workflow.Version, error)`。

#### N-06 §2 部分行号/先例引用与源码不符

- **证据**：§2:54 把「MCP 工具无显式 Access 时由 NeedApproval 推导」引到 `aitools.go:52-68`，该处实际是 `aiTool` 结构定义（`aitools.go:52-68`，含「NeedApproval 不由 Access 推导」注释）；真正推导在 `tool_registry.go:131-137` 与 `aitools_mcp.go:33-35,84`；同格 `tool_registry.go:128-136` 实际函数体为 131-137。§2:57 称 `pattern_adapter.go:30-58,95-144` 为「只读工具 + 不发布先例/同类判定口径」不准确：`signalsFromEvents` 的过滤条件是 `tool==nil || Access==inference || NeedApproval || blacklist`（`pattern_adapter.go:52-55`），**不要求 `Access==read`**，因此 `Access=write` 但无审批的 `create_task`（`aitools.go:178-224`、`tool_registry.go:71`）会被纳入并由 `ConfirmPattern` 生成写步骤工作流；P3-2c 的 `Access==read && !NeedApproval` 比它严格，不应作为“同类口径”依据。另 `pattern_adapter.go:95-144` 实际 `ConfirmPattern` 为 96-143。建议修正引用并在设计里明确“本策略不沿用 pattern 的放宽口径”。

#### N-07 「Validate 注入的 validateAIJobDefinition」与只读策略关系需写明其不拦截写工具

- **证据**：§4:106 说明「pipeline 结构与工具授权（含 `checkToolAllowWrite`）仍由 P2-1 `Validate` 注入的 `validateAIJobDefinition` 执行；只读策略是其上更严格的子集」。经核 `validateAIJobDefinition` 对 `llm` 步会把 `with.tools` 并入 `stepDef.AllowWrite`（`aijob_target.go:469-477`），随后 `checkToolAllowWrite` 会放行其中的 `write_file`（`mergeAllowWrite` `:572-580`）；它也放行 `api` GET、`condition/*`、`transform/*`（`:484-515`）。因此“工具授权校验”不能被理解为阻断写工具，唯一只读闸门是 `checkReadOnlyWorkflow`。建议在 §4 明确列出这三个可放行点，并加测试证明 `Validate` 单独会通过含写工具的 `llm with.tools`（从而反证策略不可省略）。

#### N-08 风险表对 MCP 推导的描述与代码相反，且缺少“发布后工具元数据/目录漂移”风险

- **证据**：风险表（§9:184）写「MCP 工具缺注解被推导为只读」，实际 `mcpToolNeedsApproval = !readOnly && !ReadOnlyHint`（`aitools_mcp.go:33-35`），缺注解/`ReadOnly=false` 时 `NeedApproval=true`，`normalizeTool` 据此把空 `Access` 推导为 `write`（`tool_registry.go:131-137`），**不是只读**；真正风险是配置 `ReadOnly:true` 或 MCP `ReadOnlyHint=true` 的误标，以及发布后同名 MCP/插件工具注解或行为变化/目录增删（`llmStepGrant` 会把存储的 `with.tools` 名字在运行期再次展开并预授权，`tool_registry.go:390-428`、`pipeline.go:403-432`）。插件工具使用同一推导（`plugin_adapter.go:99-110`）。建议修正风险表述，并把“发布后元数据漂移”列为独立风险；缓解同 B-01（拒绝别名/固化具体名/运行期复检）。

#### N-09 HTTP handler 前置检查顺序、共享限流注释与测试补充未写明

- **证据**：设计 §6:157 只说「检查顺序、读体、限流、超时、成功响应结构与 P3-2b 一致」；P3-2b handler 在读体/限流前先做 `!s.builderEnabled || s.business == nil → 404`、`!cfg.AI.Enabled() → 503`（`builder_http.go:176-184`）。本设计应显式写出工作流草案的等价条件 `!s.builderEnabled || s.workflows == nil || !s.workflows.Enabled() → 404`、`!cfg.AI.Enabled() → 503`，发布 handler 只检查 workflows enabled（不要求 AI），且应在读体前判断以免消耗额度/返回层级不一致。`builderRateLimiter` 注释仍写“仅 `/api/builder/business/drafts`”（`builder_http.go:37`），需更新；W6 建议补：发布在 AI 未配置时仍成功、工作流生成 90s 超时/客户端取消映射、审计只记键名（P3-2b 已有 `TestBuilderHTTPTimeout/TestBuilderHTTPClientCanceled/TestBuilderHTTPAuditRecordsKeysOnly` 可复用）。

#### N-10 W1「未知字段（顶层与步骤内）」需澄清 `with` 为 `map[string]any`

- **证据**：`workflow.Definition/Step` 的 `With map[string]any`（`workflow.go:21-37`）；`DisallowUnknownFields` 只约束结构体字段，不会拒绝 `with` 内的任意键（工具参数需要任意键）。设计 W1（`:171`）写“未知字段（顶层与步骤内）拒绝”，若测试把未知字段放进 `with` 会与实现不符。建议明确：只拒绝顶层/`Step` 层未知字段，`with` 内键由 §4 对 `llm` 步限制为 `prompt/tools`，`tool/*` 步 `with` 作为工具参数放行。

#### N-11 `WorkflowPolicy` nil 语义、检查顺序与 `ErrPolicyRejected` 使用方式需细化

- **证据**：§3:81 写「nil policy 视为编程错误，返回 `ErrDisabled`」；未说明该检查在 `Enabled`/输入校验之前还是之后（W2 同时测 nil policy 与输入时需固定顺序）；`ErrPolicyRejected`（§3:65）称“仅作为 Attempt 错误前缀语义，不对外返回”，但未写是否用 `fmt.Errorf("%w: %s", ErrPolicyRejected, reason)` 包装、`Attempt.Error` 如何截断以及是否禁止把策略原因中的模型输入/工具名回显。建议补明顺序（建议：`Enabled` → `policy==nil` → 输入校验）与包装规则，或直接去掉未使用的导出哨兵。

#### N-12 只读工具清单的 `Desc` 来源与长度未约束（prompt 注入/膨胀），构建提示词应快照目录

- **证据**：设计 §3.1:87 要求工具清单「工具名 + 一句描述」注入 system prompt；但 `Desc` 来自内置/MCP/插件元数据（`aitools.go`、`aitools_mcp.go:81`、`plugin_adapter.go:104-110`），内容可能很长或含外部指令；虽 prompt 不承担安全职责（模型仍受策略限制），但会挤占上下文并放大 B-02 的无效输出概率。建议截断（如 ≤160/200 字符）并固定排序（已要求按名排序），并说明描述属于运维配置内容、不是可信用户数据。另 `isReadOnlyTool` 每次调用 `aiToolByName` 都会重建 `toolCatalog()`（`tool_registry.go:187-210`、`aitools_mcp.go:43-49`），策略循环与 40 个 brief 应快照一次目录，避免重复锁与分配。

#### N-13 名称 trim/大小写与 `llm/<name>` 语义在策略与运行时需一致

- **证据**：`parseUses` 不 trim（`pipeline.go:297-310`），运行期 `aiToolByName` 精确查表（`aitools_mcp.go:43-49`），而 `validateAIJobDefinition` 的 `checkToolAllowWrite` 会 `TrimSpace(name)`（`aijob_target.go:527-528`）。若策略实现里 trim，`tool/read_file ` 可能被策略与 Validate 放行但运行期报 unknown tool；若不 trim 则二者不一致。建议策略明确按运行时口径（拒绝带首尾空白/非精确名），并显式拒绝 `kind=="llm" && name!=""`。W3 可加边界用例。

#### N-14 草案 `name` 来源与 `Definition.Name` 关系未说明；重名识别依赖 SQLite 文本的容错边界

- **证据**：§3.1:86 要求模型输出顶层 `name`，但 §5.1:130 `CreateDraft(name, ...)` 使用请求体 `req.Name`（与 P3-2 `BuildBusinessDraft` 的 `req.Name` 一致），模型 `Definition.Name` 仅存入定义 JSON；建议明确“工作流名称由请求 `name` 决定，模型 `name` 仅写入定义 `Definition.Name`（或要求二者一致）”。重名检测用 `strings.Contains(err.Error(), "UNIQUE constraint failed: workflow_definitions")`（§5.3:153）与 `business_objects.go:45` 的宽匹配 `"UNIQUE constraint failed"` 不同：SQLite 并发下 `workflow_versions` 的 UNIQUE 错误也可能返回原始文本（`workflow_versioning.go:125-130`），建议匹配更精确前缀并仅作用于 `CreateDraft` 阶段，或至少在测试中固定驱动错误文本（不同 sqlite 驱动格式可能带 `constraint failed:` 前缀，包含子串仍可命中，但不保证前缀顺序）。

#### N-15 `WorkflowDraftResult.Warnings` 与 `Simulation.Warnings`/`Simulate` 错误语义重复

- **证据**：`workflow.Simulation` 含 `Errors []string`、`Warnings []string`、`Checksum`、`DefinitionJSON`（`workflow.go:79-84`）；`Validate` 返回 warnings（`service.go:153-164`），`Simulate` 又通过 `warn` 产出 `Simulation.Warnings`（`:185-187`）。设计 §5.1:118-120 同时暴露顶层 `Warnings` 与 `Simulation`，建议明确响应 DTO 是否两者都保留、以及 `Simulation.DefinitionJSON` 是否与 `version.definitionJson` 重复（避免泄露/体积重复）；`Simulate` 的 `Errors` 目前设计称“非空不是错误原样返回”，但 `simulation.errors` 可能包含校验错误文本（`service.go:180-183`），需像 P3-2b 一样声明仅回请求者本人、不落库不记日志。

---

## 结论与是否可进入实施

- **整体结论**：**FAIL**（**4 项 BLOCKING**：B-01、B-02、B-03、B-04；15 项 NON-BLOCKING：N-01~N-15）。
  - **通过的核心方面**：范围与非目标清晰且符合 `DEC-20261230-005`/`DEC-20261230-001`（只读工具 + `llm`、`allowWrite` 为空、不自动发布、无迁移/无依赖/无前端）；`internal/builder`→`internal/workflow` 依赖无环；`canonicalize`/`db.CreateDraft`/`resolveVersion`/`expandToolAliases`/`aiToolByName`/`stepToolNames`/MCP `Access` 推导等引用的事实核对基本准确；错误映射 `errors.Is` 链与 `writeBuilderError` 插入位置可行；版本内容不可变，发布前复检不存在内容级 TOCTOU；共享限流、P3-2b HTTP 外壳复用与路由断言扩四条可执行；`checkReadOnlyWorkflow` 的 `Access==read && !NeedApproval && !blacklist` 口径本身能拒绝 `create_task`/`write_file`/`run_code`/`api/*`/`condition/*`/`transform/*` 等直接写路径；P2-1 `Validate` 注入关系总体理解正确。
  - **阻断项**：B-01 必须消除 `with.tools` 别名空展开/晚绑定（安全边界）；B-02 必须把 pipeline 结构与 `llm prompt` 校验前置到生成修复循环（避免孤儿草案与必然失败的已验证版本）；B-03 必须统一 `WorkflowSystemPrompt`/`WorkflowUserPrompt`/`Request.Tools`/通用循环/`ParseUses` 契约；B-04 必须明确 `Validate` 后重取版本以兑现 `version.status=validated` 与 W4。
- **是否可进入实施**：**暂不可**；请 Designer 按 B-01~B-04 修订设计 V2（可一并处理 N 项），再发起新一轮独立设计审查。**本审查结论不代表用户批准、验收或实施/提交授权。**
- **声明**：本次仅静态审查与只读命令，未运行测试/构建，未修改任何源码、测试、配置、设计文档、Manifest、STAGES.md 或既有报告，仅创建本报告文件 `DESIGN_REVIEW_AI_BUILDER_WORKFLOW.md`（`DEL-295`）。Manifest 中 `DEL-295` 的登记与版本号由 Maintainer 后续按治理流程更新。
