# AI Builder 工作流草案（P3-2c）详细设计 V1.1

## 首屏摘要（面向人）

- **一句话结论**：在 `internal/builder` 增加工作流生成通道：自然语言 → LLM 只输出 P2-1 `workflow.Definition` JSON → 严格解码 + **pipeline 结构校验 + 只读白名单策略**（仅 `tool/<只读工具>` 与 `llm` 步骤；`allowWrite` 必须为空；`llm` 步 `with.tools` 只能是**具体的只读工具名、禁止任何别名**）→ P2-1 `CreateDraft`/`SaveDraft` → `Validate` → `Simulate`；新增 HTTP 接口生成草案与显式发布，**不自动发布**。
- **当前状态**：详细设计 V1.1（`DEL-294` V1.1）；第 1 轮独立设计审查 `DEL-295` FAIL（B-01~B-04）→ V1.1 已关闭四项阻断并处理 N 项；**待第 2 轮复审；未改源码**。
- **关键要点**：
  1. 安全边界是服务端 `checkReadOnlyWorkflow`，在生成循环内、落库前、发布前三处执行；`with.tools` 禁止别名（别名在运行期才展开，可能随沙箱/MCP 配置变化变成写工具或执行工具）；
  2. 生成循环内同时执行 `pipeline.Definition.Validate()` 与 `llm` 步 `with.prompt` 非空检查，结构不合格的输出走修复轮，不落库；
  3. 复用 P3-2 的修复循环：`internal/builder` 抽出通用循环，业务定义与工作流各自提供 system/user prompt 与解析器；
  4. 复用 P3-2b 的 HTTP 外壳，新增 `/api/builder/workflows/drafts` 与 `/api/builder/workflows/{wfId}/publish`；
  5. 无迁移（E2E schema 保持 38）、无前端、无依赖；不改 `internal/workflow`、`internal/pipeline`、`internal/db`。
- **未决问题 / 风险**：只读判定基于发布时刻的工具注册表元数据；发布后若管理员改动 MCP/插件只读配置，已发布工作流的运行期行为由既有授权链路决定（§9）。

> 文档类型：`DESIGN`
> Deliverable ID：`DEL-294`（V1.1）
> 变更记录：V1（2026-12-30）初版，依据 `DEC-20261230-005`。V1.1（2026-12-30，按 `DEL-295` 修订）：**B-01** `llm` 步 `with.tools` 禁止任何别名（`files`/`web_search`/`sandbox` 及 `toolAliases` 中的键），只接受精确的具体工具名并逐个判只读，不再「先展开再判定」；**B-02** 生成循环内执行 `pipeline.Definition.Validate()` + `llm` 步 `with.prompt` 非空检查，失败走修复轮，结构非法输出不落库；**B-03** 统一 prompt 契约：`WorkflowSystemPrompt(tools []ToolBrief) string`、`WorkflowUserPrompt`/`WorkflowRepairPrompt`，通用循环接收 `userPrompt`/`repairPrompt` 函数；`pipeline.ParseUses` 按三返回值使用；**B-04** `workflow.Service.Validate` 只返回 `([]string, error)`，Validate 成功后以 `GetVersion` 重取版本状态；N-01 W5 改用 `llm with.tools` 含写工具构造；N-02 W3 补齐绕过用例；N-03 W4 以 `ListVersions` 断言旧版本仍 published；N-04 发布拒绝空 `versionID` 并定义解析失败映射；N-05 补齐 DTO；N-06 行号更正并删除 P2-2「同类口径」误述；N-07 明确 `validateAIJobDefinition` 不拦截写工具；N-08 更正 MCP 推导方向并补目录漂移风险；N-09 写明 handler 顺序与测试；N-10 澄清 `with` 不受 `DisallowUnknownFields` 约束；N-11 定义 policy nil 检查与错误截断；N-12 工具 brief 长度约束与目录快照；N-13 工具名口径；N-14 工作流名来源；N-15 告警与错误文本边界。
> Stage：`2026-12-30_ai-builder-workflow` / Task ID：`TASK-001`
> 日期：2026-12-30
> 状态声明：**设计待第 2 轮复审；未改代码。**

---

## 1. 目标与非目标

### 1.1 目标

1. `internal/builder`：
   - 抽出内部通用循环 `run(ctx, gen, system string, userPrompt func(string) string, repairPrompt func(req, prev, err string) string, requirement string, parse func(raw string) error) ([]Attempt, string, error)`；`Build`（业务定义）以 `SystemPrompt`/`UserPrompt`/`RepairPrompt` 调用它，**行为与对外签名不变**；
   - 新增 `BuildWorkflow`、工作流 prompt 三件套、`ParseWorkflowDefinition`（§3）；
   - 只读策略由 server 注入（`WorkflowPolicy`），`internal/builder` 不认识工具注册表。
2. `internal/server/builder_workflow.go`：`readOnlyToolSet`（目录快照）、`checkReadOnlyWorkflow`、`BuildWorkflowDraft`、`PublishBuilderWorkflow`（§4、§5）。
3. `internal/server/builder_http.go`：两个 handler、DTO、错误映射分支，复用 `readBuilderBody`、`builderLimiter`（与业务定义生成共享同一用户额度）、`builderUpstreamTimeout`。
4. 测试、`CHANGELOG.md`、10.1 测试报告、执行报告。

### 1.2 非目标

- 不生成写工具、需审批工具、执行类工具（`run_code`/`run_pipeline`/`run_job`）、`api/*`、`condition/*`、`transform/*`、`llm/<name>` 步骤；不支持 `allowWrite`；`with.tools` 不支持别名；
- 不改 `internal/workflow`、`internal/pipeline`、`internal/business`、`internal/db`、job 调度与运行时授权；
- 不做反馈指标（P3-2d）、前端、读取接口；不自动发布、不自动创建定时任务。

## 2. 现状证据

| 现状 | 证据 | 处理 |
|---|---|---|
| `workflow.Service.CreateDraft/SaveDraft/Validate/Simulate/Publish`；`Validate` 返回 `([]string, error)`，仅 draft→validated 写事件、**不返回版本**；`Publish` 仅接受 `validated` | `internal/workflow/service.go:85,136-165,167-195,197-221` | Validate 后 `GetVersion` 重取（B-04） |
| `resolveVersion` 在 `versionID==""` 时取 `CurrentVersionID`；版本不属于工作流返回 `ErrUnauthorizedOwner` | `internal/workflow/service.go:242-258` | 发布前拒绝空 versionID（N-04） |
| `Validate` 失败以 `fmt.Errorf("%w: %v", ErrValidationFailed, err)` 包装 | `internal/workflow/service.go:149-152` | `errors.Is(err, ErrValidationFailed)` 可命中 |
| `workflow.Service` 构造时注入 `validateAIJobDefinition` 作为阻断校验 | `internal/server/workflow_adapter.go:30-43` | 它校验 pipeline 结构与授权，但**会把 `llm with.tools` 并入 allowWrite 放行写工具，也放行 api GET/condition/transform**（`aijob_target.go:458-515`），因此**不能**作为只读保证（N-07） |
| `canonicalize` 用 `json.Unmarshal`（不拒绝未知字段） | `internal/workflow/service.go:47-57` | Builder 先严格解码 |
| `workflow.Definition`/`Step` 字段；`With` 为 `map[string]any` | `internal/workflow/workflow.go:21-37` | `DisallowUnknownFields` 只约束结构体字段，`with` 内键由策略白名单约束（N-10） |
| pipeline 结构校验（≤50 步、id 正则、uses 形态、needs 无环、if 闭包、condition/transform 形态）不检查 `llm with.prompt` | `internal/pipeline/pipeline.go:78-118` | 循环内调用 `Validate()` + 单独检查 prompt（B-02） |
| `pipeline.ParseUses(uses) (kind, name string, ok bool)` | `internal/pipeline/pipeline.go:294` | 三返回值（B-03） |
| `llm` 步无 `with.tools` 时只走 `aiChatOnce`/`aiChatRefine`，payload 不含工具 | `internal/server/pipeline.go:139-170`、`ai.go:833-847,870` | 无工具 llm 步无副作用 |
| `llm` 步有 tools 时，运行期 `expandToolAliases` 后经 `llmStepGrant` 把 tools 预授权为 `AllowTools` | `internal/server/pipeline.go:403-432`、`tool_registry.go:422-428` | **别名在运行期才展开**，`sandbox`/`web_search` 可随配置变成执行/需审批工具 → 禁止别名（B-01） |
| 别名定义：`files`→四个文件工具、`web_search`→能力 `web.search` 的 `mcp_*` 工具、`sandbox`→`run_code`；不存在时展开为空 | `internal/server/tool_registry.go:218-222`、`aitool_alias.go:22-64` | 策略按 `toolAliases` 键拒绝 |
| 工具元数据：`Access ∈ {read,write,execute,inference}`、`NeedApproval`；未设 Access 的工具按 `NeedApproval` 推导 | `internal/server/tool_registry.go:28-33,128-136` | 只读判定：`Access==read && !NeedApproval` |
| MCP/插件工具 `NeedApproval = !cfg.ReadOnly && !ann.ReadOnlyHint`：**缺注解 → 需审批 → write** | `internal/server/aitools_mcp.go:30-35,84`、`plugin_adapter.go:99-107` | 缺注解的 MCP 工具天然被只读判定排除（N-08） |
| 定时任务黑名单 | `internal/server/aijob_target.go:58-65` | 再查一次 |
| 工作流名 UNIQUE `(org_id,user_id,name)`；`db.CreateDraft` 直接返回 SQLite 原始错误 | `000034_workflow_versioning.up.sql:12`、`internal/db/workflow_versioning.go:55-70` | server 层文本匹配映射 409（§5.4） |
| P3-2b HTTP 外壳与错误码 | `internal/server/builder_http.go`、`codes.go` | 复用 |

## 3. `internal/builder` 契约变更

```go
type ToolBrief struct {
    Name string // 具体工具名
    Desc string // ≤120 rune，由 server 截断；来源为工具注册表 Desc（服务端配置，非用户数据）
}

type Request struct {
    Requirement string
    Tools       []ToolBrief // 仅工作流通道使用；业务定义通道忽略
}

// WorkflowPolicy 由 server 注入；返回的 error 文本会进入修复轮 prompt 与 Attempt.Error（截断 ≤512B），不得含用户数据。
type WorkflowPolicy func(workflow.Definition) error

type WorkflowResult struct {
    Definition workflow.Definition
    RawJSON    string
    Attempts   []Attempt
}

func ParseWorkflowDefinition(raw []byte) (workflow.Definition, error)
func WorkflowSystemPrompt(tools []ToolBrief) string
func WorkflowUserPrompt(requirement string) string
func WorkflowRepairPrompt(requirement, previousReply, parseErr string) string
func (b *Builder) BuildWorkflow(ctx context.Context, req Request, policy WorkflowPolicy) (WorkflowResult, error)
```

- 依赖：`internal/builder` 新增导入 `internal/workflow` 与 `internal/pipeline`（两者均零内部依赖，无环）。
- `BuildWorkflow` 检查顺序：`!b.Enabled()` → `ErrDisabled`；`policy == nil` → `ErrDisabled`（编程错误，在需求校验前返回）；需求空/超长 → `ErrInvalidInput`；`len(req.Tools)==0` → `ErrInvalidInput`（无可用只读工具时不调用 LLM）。
- 每轮 `parse(raw)`：`ExtractJSON` → `ParseWorkflowDefinition` → `checkStructure(def)` → `policy(def)`；任一失败记 `Attempt{N, 截断(err.Error(), 512B)}` 进入修复轮。错误语义与 `Build` 一致（`ErrGenerate`/`ErrNoValidDraft`/`ctx.Err()`）。
- `ParseWorkflowDefinition`：限长 `MaxJSONBytes`（64KiB）、`DisallowUnknownFields`（约束 `Definition`/`Step` 结构体字段，**不约束 `with` 内部键**）、尾随数据拒绝、`steps` 为空拒绝、`allowWrite` 非空拒绝。
- `checkStructure(def)`（包内）：转换为 `pipeline.Definition` 调 `Validate()`；每个 `uses=="llm"` 步要求 `with.prompt` 为非空字符串。
- `UserPrompt`/`RepairPrompt` 保持业务定义文案；工作流使用独立的 `WorkflowUserPrompt`（文案「请为以下需求生成工作流定义 JSON」）与 `WorkflowRepairPrompt`，分隔块格式一致。
- 通用循环抽取后，`Build` 既有测试原样通过（不改测试意图）。

### 3.1 工作流 prompt 约束（`WorkflowSystemPrompt`）

- 只输出一个 JSON 对象；顶层键仅 `name`、`steps`；**不得输出 `allowWrite`**；
- 步骤键仅 `id`、`uses`、`needs`、`when`、`if`、`retry`、`with`；
- `uses` 只能是 `llm` 或 `tool/<名称>`，名称只能取自注入的只读工具清单（列出 `Name: Desc`，最多 40 个，按名称排序）；
- `llm` 步 `with` 只允许 `prompt`（必填，非空字符串）与 `tools`（可选，只能填清单中的具体工具名，**不得使用 files/web_search/sandbox 等别名**）；
- 示例：两步「`tool/list_tasks` → `llm` 汇总」（示例中的工具名在实施时取自真实只读工具，测试固定）。

## 4. 只读策略

### 4.1 `readOnlyToolSet`（目录快照，N-12）

`func (s *Server) readOnlyToolSet() map[string]aiTool`：对 `s.toolCatalog().Ordered` 一次遍历，收录满足以下全部条件的工具：`tool.Access == toolAccessRead`、`!tool.NeedApproval`、`!scheduledJobBlacklist["tool/"+tool.Name]`、名称不是 `toolAliases` 的键。每次生成或发布只构造一次快照，策略与工具清单共用同一快照。

### 4.2 `checkReadOnlyWorkflow(def, set)`

逐条拒绝（错误文本只含步骤 id、uses 字符串与固定原因；步骤 id 与工具名来自模型输出而非用户需求，长度受 pipeline 正则与清单约束）：

1. `len(def.AllowWrite) > 0` → 拒绝；
2. 每个步骤 `kind, name, ok := pipeline.ParseUses(step.Uses)`；`!ok` → 拒绝；
   - `step.Uses` 必须与 `strings.TrimSpace(step.Uses)` 相等（拒绝首尾空白，N-13）；
   - `kind == "tool"`：`name` 必须精确命中 `set`（大小写敏感，与运行时 `aiToolByName` 口径一致）；
   - `kind == "llm"`：`name` 必须为空（拒绝 `llm/<name>`）；`with` 的键只允许 `prompt`、`tools`（拒绝 `render`、`reasoning`、`maxRounds` 等）；`tools` 若存在必须是字符串数组（经 `stepToolNames` 解析，非数组或含非字符串 → 拒绝），每个元素先拒绝 `toolAliases` 中的键，再要求精确命中 `set`（**不调用 `expandToolAliases`**，B-01）；
   - 其他 kind（`api`、`condition`、`transform`、未知）→ 拒绝；
3. `when`/`if`/`retry` 不额外限制（结构由 `pipeline.Validate` 约束，不引入新能力）。

### 4.3 执行点

1. `BuildWorkflow` 循环内（作为 `WorkflowPolicy`，失败进入修复轮）；
2. `BuildWorkflowDraft` 落库前（再次构造快照执行）；
3. `PublishBuilderWorkflow` 发布前（以发布时刻的快照执行）。

> `validateAIJobDefinition`（P2-1 `Validate`/`Publish` 内）继续提供 pipeline 结构与授权校验，但它**允许**写工具（经 `with.tools` 并入 allowWrite）、`api` GET、`condition`、`transform`，因此只读保证完全由本节策略承担。

## 5. Server 适配

### 5.1 DTO

```go
type WorkflowDraftRequest struct {
    Requirement, Name, Description, WorkflowID, Gateway string
}
type WorkflowDraftResult struct {
    Workflow   workflow.Workflow
    Version    workflow.Version    // 最近一次成功读取的版本：Validate 成功后重取为 validated，否则 draft
    Warnings   []string            // Validate 返回的告警（模拟结果中的 Warnings 不再单独返回，见 §6）
    Simulation workflow.Simulation
    Attempts   []builder.Attempt
}
```

### 5.2 `BuildWorkflowDraft`

步骤 1~3 在调用 LLM 前完成：
1. `!s.builderEnabled || s.workflows == nil || !s.workflows.Enabled()` → `builder.ErrDisabled`；网关不可用 → `builder.ErrInvalidInput`；新建且 `TrimSpace(Name)==""` → `builder.ErrInvalidInput`；
2. `WorkflowID != ""` → `s.workflows.GetWorkflow`（不存在/跨 owner → `workflow.ErrNotFound`）；
3. `set := s.readOnlyToolSet()`；构造 `[]builder.ToolBrief`（按名称排序取前 40，`Desc` 截断 120 rune）；为空 → `builder.ErrInvalidInput`；
4. `BuildWorkflow(ctx, Request{Requirement, Tools}, func(d) error { return s.checkReadOnlyWorkflow(d, set) })`；
5. 落库前以新快照再执行 `checkReadOnlyWorkflow`；
6. 落库：新建 `CreateDraft(ctx, org, user, req.Name, req.Description, RawJSON)`（**工作流名取 `req.Name`**，模型输出的 `name` 仅存于定义 JSON，N-14）；既有 `SaveDraft(WorkflowID, RawJSON)` 后 `GetWorkflow` 取最新元数据；
7. 审计：`s.db.AppendDomainEvent(workflow.DomainEvent{Type:"workflow.builder_drafted", SubjectType:"workflow_version", SubjectID:verID, WorkflowID:wfID, Actor:"builder", PayloadJSON:{workflowId, attempts:int, requirementRunes:int, gateway}})`，失败只 warn；
8. `warnings, err := s.workflows.Validate(wfID, verID)`；成功后 `ver, err = s.workflows.GetVersion(verID)` 重取（B-04）；
9. `sim, err := s.workflows.Simulate(wfID, verID)`；`sim.Errors` 非空不是错误，原样返回；
10. 不调用 `Publish`。失败路径：已落库后失败返回已有 `Workflow`/`Version` + 错误，不补偿删除。

### 5.3 `PublishBuilderWorkflow(ctx, org, user, wfID, versionID) (workflow.Workflow, workflow.Version, error)`

1. `s.workflows` 不可用 → `builder.ErrDisabled`；`TrimSpace(wfID)==""` 或 `TrimSpace(versionID)==""` → `builder.ErrInvalidInput`（N-04）；
2. `ver := s.workflows.GetVersion(versionID)`（跨 owner → `ErrVersionNotFound`），要求 `ver.DefinitionID == wfID`（否则 `workflow.ErrUnauthorizedOwner`）；
3. 严格解析 `ver.DefinitionJSON`（`builder.ParseWorkflowDefinition`）：解析失败 → `ErrWorkflowNotReadOnly`；`checkReadOnlyWorkflow(def, s.readOnlyToolSet())` 失败 → `ErrWorkflowNotReadOnly`（server 包内哨兵）；
4. `s.workflows.Publish(wfID, versionID)`。
- TOCTOU：P2-1 版本一经创建内容不可变（`checksum` 校验，`ErrVersionImmutable`），步骤 3 与 4 读取的是同一不可变版本；状态变化（如被其他入口发布）由 `Publish` 的状态检查拒绝。
- 该接口对任何工作流都强制只读策略；非只读工作流不能经 Builder 发布接口发布。

### 5.4 错误映射（`writeBuilderError` 追加，位于既有 business 分支之后、`ErrNoValidDraft` 之前）

| 错误 | HTTP | code | msg |
|---|---|---|---|
| `workflow.ErrDisabled` | 404 | `CodeNotFound` | 默认 |
| `workflow.ErrNotFound` / `ErrVersionNotFound` / `ErrUnauthorizedOwner` | 404 | `CodeNotFound` | 默认 |
| `workflow.ErrInvalidTransition` / `ErrVersionImmutable` | 409 | `CodeBuilderConflict` | "version is not publishable" |
| 工作流重名（`isWorkflowNameConflict(err)`） | 409 | `CodeBuilderConflict` | "workflow name already exists" |
| `ErrWorkflowNotReadOnly` | 400 | `CodeInvalidParam` | "workflow must use read-only tools and llm steps only" |
| `workflow.ErrValidationFailed` | 400 | `CodeInvalidParam` | "invalid workflow" |
| `workflow.ErrChecksumMismatch` | 500 | `CodeInternalError` | 只记类别 |

- `isWorkflowNameConflict(err) = strings.Contains(err.Error(), "UNIQUE constraint failed: workflow_definitions.")`：只匹配工作流定义表的唯一约束，不影响其他表；本切片不改 `internal/db`；由测试固定（失效只会退化为 500，不影响安全）。

## 6. HTTP 接口

- `POST /api/builder/workflows/drafts`
  - 检查顺序：`builderEnabled`/`workflows` 不可用 404 → AI 未配置 503 → `readBuilderBody`（≤32KiB，413/400）→ `builderLimiter.allow`（与业务定义生成**共享**同一用户额度，代码注释写明）→ 90s `upstreamCtx` → `BuildWorkflowDraft`；
  - 请求 `{requirement, name, description, workflowId, gateway}`；
  - 响应 `{workflow, version, warnings, simulation, attempts}`：
    - `workflow`：`{id, name, description, currentVersionId, status, createdAt, updatedAt}`；
    - `version`：`{id, definitionId, version, status, checksum, definitionJson, validatedAt, publishedAt, createdAt}`（`definitionJson` 为 P2-1 canonical 内容）；
    - `warnings`：Validate 告警；
    - `simulation`：`{errors, warnings, checksum}`（不重复返回 `definitionJson`）；
    - `attempts`：`[{n, error}]`。
  - 告警与模拟错误文本由 pipeline/lint 产生，可能引用步骤 id 或模型生成的 prompt 片段：只返回请求者本人，不落库、不记日志（N-15）。
- `POST /api/builder/workflows/{wfId}/publish`：请求 `{versionId}`；不限流、不要求 AI 已配置；响应 `{workflow, version}`。
- `TestBuilderWiringAndNoRoutes` 路由断言扩为四条。

## 7. 文件边界

- 新增：`internal/builder/workflow.go`、`internal/builder/workflow_test.go`、`internal/server/builder_workflow.go`、`internal/server/builder_workflow_test.go`。
- 修改：`internal/builder/builder.go`（抽出通用循环、`Request.Tools` 字段，`Build` 行为不变）、`internal/server/builder_http.go`（两个 handler、DTO、错误映射分支）、`internal/server/builder_http_test.go`（工作流 HTTP 用例）、`internal/server/routes.go`（2 行）、`internal/server/builder_adapter_test.go`（路由断言扩为四条）、`CHANGELOG.md`、治理文档。
- 不改：`internal/workflow`、`internal/pipeline`、`internal/business`、`internal/db`、迁移、前端、`go.mod`。

## 8. 测试设计（testify）

| ID | 场景与断言 |
|---|---|
| W1 | `ParseWorkflowDefinition`：合法；顶层/步骤结构体未知字段、尾随数据、超长、空 steps、`allowWrite` 非空均拒绝；`with` 内任意键可被解码（由策略约束） |
| W2 | `BuildWorkflow`（fake Generator + fake policy）：首轮成功；policy 拒绝 → 第 2 轮 prompt 为 `WorkflowRepairPrompt` 且含拒绝原因；缺步骤 id / needs 成环 / llm 缺 prompt 均进入修复轮（B-02）；三轮皆败 `ErrNoValidDraft` 且不返回 `RawJSON`；nil policy 与空 Tools 不调用 Generator；`Build` 既有用例原样通过 |
| W3 | `checkReadOnlyWorkflow`：只读工具步与无 tools 的 llm 步通过；以下均拒绝：`allowWrite` 非空；`tool/write_file`、`tool/send_email`、需审批 MCP 工具、`tool/run_code`、`tool/run_pipeline`、`tool/run_job`、未知工具、大小写变体、首尾空白；`api/*`、`condition/eval`、`transform/map`、`llm/x`、空 uses；llm `with.tools` 含 `files`/`web_search`/`sandbox`（沙箱未启用时同样拒绝）、含写工具、含非字符串、`tools` 为字符串而非数组；llm `with` 含 `render`/`reasoning`/`maxRounds` |
| W4 | `BuildWorkflowDraft`（真实 SQLite + fake LLM）：新建 → `Version.Status=="validated"`（重取后）、无 `workflow.published` 事件、`workflow.builder_drafted` payload 仅含约定键且不含需求原文；`WorkflowID` 路径：先发布 v1，再生成 v2，`ListVersions` 断言 v1 仍 `published`、v2 `validated`；跨 owner → `ErrNotFound` 且 LLM 0 次；模型三次输出写工具流程 → `ErrNoValidDraft` 且 `ListWorkflows` 为空 |
| W5 | `PublishBuilderWorkflow`：Builder 草案发布成功；经 `workflows.CreateDraft` 直接写入「`llm` 步 `with.tools:["write_file"]`」的定义并 `Validate`（`validateAIJobDefinition` 放行）后，经本接口发布 → `ErrWorkflowNotReadOnly`（N-01）；版本不属于该工作流 → `ErrUnauthorizedOwner`；空 versionID → `ErrInvalidInput` |
| W6 | HTTP：生成/发布成功；未鉴权 401；跨用户 404；重名 409；422 带 attempts；非只读版本发布 400；AI 未配置 503 但发布不受影响；超时 504；限流共享（先用满 5 次业务定义生成，工作流生成即 429）；审计只记字段名 |
| W7 | 回归：全量 `go test -tags sqlite_fts5 ./internal/...`、`-race`（builder/server 相关）、build、vet；E2E schema 仍 38；路由断言四条 |

## 9. 风险与回滚

| 风险 | 影响 | 缓解 |
|---|---|---|
| 模型生成写操作流程 | 越权副作用 | 只读策略三处执行；`allowWrite` 强制为空；发布前复检 |
| `with.tools` 别名在运行期展开为写/执行工具 | 越权 | 禁止别名，只接受具体只读工具名（B-01） |
| 结构不合格输出落库 | 孤儿草案、运行必败 | 循环内 `pipeline.Validate` + prompt 检查（B-02） |
| MCP 工具缺只读注解 | — | 缺注解 → 需审批 → 被只读判定排除（安全默认，N-08） |
| 发布后工具目录漂移（管理员把某 MCP 服务改为 `ReadOnly` 以外配置、插件更新） | 已发布工作流中该工具变为需审批；定时运行时 `llmStepGrant` 已将其列入 `AllowTools` | 属既有运行期授权链路行为，本切片不改；在实施报告与验收记录列为已知限制；P3-2d 可增加发布后只读复检指标 |
| 通用循环抽取改变 `Build` 行为 | 回归 | `Build` 既有测试原样通过 |
| 重名识别依赖 SQLite 文本 | 退化为 500 | 只匹配 `workflow_definitions.`；测试固定 |

**回滚**：删除新增文件，撤销 `builder.go`/`builder_http.go`/`routes.go` 改动与测试断言；已落库的工作流草案与审计事件保留，撤销后不可再经 Builder 生成或发布。

## 10. 待确认

无（第 2 轮设计审查先进行，实施另授权）。
