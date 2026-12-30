# AI Builder 工作流草案（P3-2c）第 1 轮独立实施审查报告

## 首屏摘要（面向人）

- **一句话结论**：**PASS（0 项 BLOCKING；N-01~N-10 为 NON-BLOCKING）**。实现逐项对齐获批设计 `DEL-294` V1.1（§3 契约、§4 只读策略与三处执行点、§5 Server 适配与错误映射、§6 HTTP、§7 文件边界、§8 W1~W7）及第 2 轮设计审查 `DEL-296` 的关键 N 项（N-01 审计 OrgID/UserID、N-02 通用循环 RawJSON、N-03 发布路径结构校验、N-07 ByName 口径、N-09 server.go 注释、N-10 发布空 ID 文案等）。只读策略在生成循环内、落库前、发布前 3 处真实执行；`with.tools` 经 `stepToolNames` 归一后先禁 `toolAliases` 全部键、再逐名精确命中只读集合，与运行期 `pipelineStepContext`/`llmStepGrant` 看到的工具名一致；`Build` 抽取通用循环后行为等价；新增测试为真实断言（W3 绕过用例齐全、W5 真实断言 P2-1 Validate 放行写工具而 Builder 发布拒绝、W6 限流共享与重名 409 实际命中）；文件边界内无授权外改动；我复跑的 build、vet、builder/server 定向测试（含 `-race`、`-count=3`）全部 PASS。
- **当前状态**：`DEL-300` 第 1 轮独立实施审查完成（静态只读核对 + 只读复跑；未修改任何源码、测试、配置、设计、Manifest、STAGES、CHANGELOG 或既有报告，唯一写入为本报告文件）。结论不代表用户验收、批准或提交授权。
- **关键要点**：
  1. **安全**：唯一可生成的步骤形态为 `tool/<只读工具>` 与纯 `llm`（`allowWrite` 强制为空）；`llm with` 仅允许 `prompt`/`tools`，`tools` 非数组/含非字符串拒绝，别名字面量（`files`/`web_search`/`sandbox`）拒绝且不调用 `expandToolAliases`；`readOnlyToolSet` 使用与运行期相同的 `toolCatalog().ByName`（首见优先）与 `Access==read && !NeedApproval` 口径，排除定时黑名单与别名键；发布路径复用严格解码 + `CheckWorkflowStructure` + 只读复检。
  2. **正确性**：`run` 统一 `ExtractJSON` 并返回去围栏 JSON，`Build` 的 Attempts/RawJSON/错误返回与原实现逐行等价；`Validate` 后 `GetVersion` 重取；`writeBuilderError` 新分支位于 business 分支之后、`ErrNoValidDraft` 之前，`%w` 包装使 `errors.Is(ErrWorkflowNotReadOnly)`/`ErrValidationFailed` 均可达；`isWorkflowNameConflict` 真实命中 SQLite UNIQUE 报错（HTTP 409 用例通过）；`ctx.Params().Get("wfId")` 与路由一致；限流单实例共享。
  3. **测试**：源/测对应（`workflow.go ↔ workflow_test.go`、`builder_workflow.go ↔ builder_workflow_test.go`、HTTP 用例在 `builder_http_test.go`），全部使用 testify；关键不变量均有可观测断言。
  4. **非阻断**：N-01~N-10 主要为第 2 轮审查建议的补充（`update_state`/job allowWrite 回归用例、`with.tools:[]` 语义与风险说明文档化、builder 包注释、`s.cfg` 直调防御等），不影响安全或功能正确性。
  5. **环境观察**：仓库工作树存在与本阶段无关的陈旧 `revert in progress` 标记（`.git/sequencer/todo` 为 10 月遗留），未影响本阶段改动与验证；本审查未触碰任何 git 状态。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-300` |
| Stage | `2026-12-30_ai-builder-workflow` |
| Task ID | `TASK-001` |
| 日期 | 2026-12-30 |
| 文档类型 | `IMPLEMENTATION_REVIEW`（第 1 轮独立实施审查） |
| 审查对象 | 工作树未提交变更（HEAD `24ad005`）：新增 `internal/builder/workflow.go`（174 行）、`internal/builder/workflow_test.go`（153 行）、`internal/server/builder_workflow.go`（245 行）、`internal/server/builder_workflow_test.go`（217 行）；修改 `internal/builder/builder.go`、`internal/server/{builder_http,routes,server}.go`、`internal/server/builder_http_test.go`、`internal/server/builder_adapter_test.go`、`CHANGELOG.md` 及治理文档 |
| 设计依据 | `DEL-294` V1.1（`design/DESIGN_AI_BUILDER_WORKFLOW.md`，237 行） |
| 设计审查 | `DEL-295` FAIL（B-01~B-04 + N-01~N-15）→ `DEL-296` CONDITIONAL PASS（0 阻断，N-01~N-14） |
| 实施授权 | `DEL-297` / `DEC-20261230-006`（`decisions/DECISION_RECORD_BUILDER_WORKFLOW_IMPL_AUTH.md`） |
| 仓库基线 | `/data/workspace/workbench` @ `24ad005`（改动均未提交、未暂存） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer（非 Designer/Maintainer/Implementer），仅依据只读源码/文档、`git status`/`git diff` 与只读复跑命令审查；未修改任何源码、测试、配置、设计、Manifest、STAGES、CHANGELOG 或既有报告，仅创建本报告文件。审查结论不代表用户验收、批准或提交授权。 |
| 本轮结论 | **PASS**（0 项 BLOCKING；N-01~N-10 为 NON-BLOCKING） |

---

## 审查范围与证据

| 类别 | 路径 | 状态 |
|---|---|---|
| 受审新增源码 | `internal/builder/workflow.go`、`internal/server/builder_workflow.go` | 逐行只读核对 |
| 受审修改源码 | `internal/builder/builder.go`、`internal/server/builder_http.go`、`internal/server/routes.go`、`internal/server/server.go` | `git diff` 逐行核对 |
| 受审新增/修改测试 | `internal/builder/workflow_test.go`、`internal/server/builder_workflow_test.go`、`internal/server/builder_http_test.go`、`internal/server/builder_adapter_test.go` | 逐行只读核对 |
| 其他修改 | `CHANGELOG.md`、`.project-execution/project-management/STAGES.md`、阶段 `MANIFEST.md`（`L2-DOC`） | `git diff` 核对 |
| 依赖基线 | `internal/workflow/{workflow,service}.go`、`internal/pipeline/pipeline.go`、`internal/server/{tool_registry,aitools,aitools_mcp,aitool_alias,aijob_target,aijob_agent,pipeline,workflow_adapter,plugin_adapter,builder_adapter}.go`、`internal/db/workflow_versioning.go` | 只读核对 |
| 格式参考 | `.project-execution/stages/2026-12-30_ai-builder-http/review-reports/IMPLEMENTATION_REVIEW_AI_BUILDER_HTTP.md` | 已参考 |

---

## 1. 设计与实现逐项对照

### 1.1 §3 `internal/builder` 契约

| 设计要求 | 实现位置 | 结论 |
|---|---|---|
| `ToolBrief{Name,Desc}`、`Request.Tools`、`WorkflowPolicy`、`WorkflowResult`、`ParseWorkflowDefinition`、`WorkflowSystemPrompt/UserPrompt/RepairPrompt`、`BuildWorkflow` | `internal/builder/workflow.go:23-36,40-61,87-114,136-167`；`builder.go:32-36` | 一致 |
| `BuildWorkflow` 检查顺序：disabled / `policy==nil` → `ErrDisabled`；需求空/超长、`Tools` 为空 → `ErrInvalidInput`（不调用 LLM） | `workflow.go:87-94`；`builder.go:85-91` | 一致（`len(req.Tools)==0` 与需求校验同处返回 `ErrInvalidInput`，语义等价） |
| 每轮 `ExtractJSON` → `ParseWorkflowDefinition` → `CheckWorkflowStructure` → `policy`；失败记 `Attempt`（≤512B）进入修复轮；三轮败 `ErrNoValidDraft` 且 `RawJSON` 为空 | `builder.go:95-129`；`workflow.go:96-113`；`prompt.go:12-13` | 一致（`ExtractJSON` 在 `run` 内统一执行，满足 N-02） |
| `ParseWorkflowDefinition`：`business.MaxJSONBytes` 限长、`DisallowUnknownFields`、尾随数据拒绝、空 `steps` 拒绝、非空 `allowWrite` 拒绝；`with` 内键不受解码器约束 | `workflow.go:40-61` | 一致（`null` 由空 steps 拒绝，W1 覆盖） |
| `CheckWorkflowStructure`：转 `pipeline.Definition.Validate()` + 每个 `uses=="llm"` 步 `with.prompt` 非空字符串 | `workflow.go:64-84`（导出为 `CheckWorkflowStructure`，供发布路径复用） | 一致（导出为完成 N-03 的必要调整） |
| 工作流 prompt 约束：顶层仅 name/steps、禁 allowWrite；uses 仅 `llm`/`tool/<名>`；llm `with` 仅 `prompt`/`tools` 且禁别名；示例用真实只读工具 `tool/list_tasks` | `workflow.go:116-155` | 一致 |
| 工具 brief：按名排序、最多 40、Desc 截断 120 rune、换行空白折叠 | `workflow.go:136-155`；`builder_test` 断言见 `workflow_test.go:131-153` | 一致（排序/截断/上限在 `WorkflowSystemPrompt` 内实现而非 server，输出结果等价，见 N-03） |
| 通用循环抽取后 `Build` 对外签名/行为不变 | `builder.go:63-83,95-129`；既有 `builder_test.go` 全量通过 | 一致（逐行核对见 §2.2） |

### 1.2 §4 只读策略与执行点

| 设计要求 | 实现位置 | 结论 |
|---|---|---|
| `readOnlyToolSet` 一次快照：`Access==read && !NeedApproval`、不在定时黑名单、不是 `toolAliases` 键；与运行期 `aiToolByName` 同口径（`ByName` 首见优先，N-07） | `builder_workflow.go:22-37`；`tool_registry.go:187-210`；`aitools_mcp.go:43-49` | 一致（已按 N-07 用 `ByName` 而非设计原文 `Ordered`，更贴近运行期） |
| `checkReadOnlyWorkflow`：`allowWrite` 非空拒绝；uses 首尾空白拒绝；`ParseUses` 非法拒绝 | `builder_workflow.go:41-52` | 一致 |
| `tool/<name>` 精确命中集合（大小写敏感） | `builder_workflow.go:54-57` | 一致 |
| `llm`：`name` 必须为空；`with` 键仅 `prompt`/`tools`；`tools` 由 `stepToolNames` 解析，字符串数组且无别名、逐个精确命中集合 | `builder_workflow.go:58-79`；`aijob_target.go:540-568` | 一致（与运行期同一归一函数 + 同一集合，判定与执行看到同一工具名，见 §2.1） |
| 其他 kind（`api`/`condition`/`transform`/未知）拒绝 | `builder_workflow.go:80-82` | 一致 |
| `when`/`if`/`retry` 不额外限制 | —（未限制，结构由 `pipeline.Validate` 约束） | 一致 |
| 执行点 1：生成循环内（作为 policy） | `builder_workflow.go:133-137`；`workflow.go:104-106` | 一致 |
| 执行点 2：落库前（新快照复检） | `builder_workflow.go:142-144` | 一致 |
| 执行点 3：发布前（发布时刻新快照） | `builder_workflow.go:211-213` | 一致 |

### 1.3 §5 Server 适配

| 设计要求 | 实现位置 | 结论 |
|---|---|---|
| DTO `WorkflowDraftRequest`/`WorkflowDraftResult` | `builder_workflow.go:95-109` | 一致 |
| `BuildWorkflowDraft` 前置检查：disabled/workflows 不可用 → `ErrDisabled`；网关不可用 → `ErrInvalidInput`；新建空名 → `ErrInvalidInput`；`WorkflowID` owner 校验 → `ErrNotFound`（均在 LLM 前） | `builder_workflow.go:111-132` | 一致（`s.cfg` 在 `builderEnabled` 成立的生产不变量下非 nil；直接构造零值 Server 的防御见 N-07） |
| 工具快照 → `ToolBrief`；为空走 `BuildWorkflow` 返回 `ErrInvalidInput`（不调用 LLM） | `builder_workflow.go:133-137`；`workflow.go:91-93` | 一致 |
| 落库：新建 `CreateDraft(org,user,req.Name,req.Description,RawJSON)`；既有 `SaveDraft(WorkflowID,RawJSON)` 后 `GetWorkflow` | `builder_workflow.go:146-164` | 一致（工作流名取 `req.Name`，符合 N-14） |
| 审计 `workflow.builder_drafted`：`OrgID/UserID/WorkflowID/SubjectType/SubjectID`，payload 仅 `workflowId/attempts/requirementRunes/gateway`，失败只 warn | `builder_workflow.go:166-167,217-240` | 一致（N-01 已落实；无需求原文/模型输出） |
| `Validate` 成功后 `GetVersion` 重取 | `builder_workflow.go:169-178` | 一致（B-04 已落实） |
| `Simulate`；`sim.Errors` 非空不是错误；不发布 | `builder_workflow.go:180-184`（无 `Publish` 调用） | 一致 |
| `PublishBuilderWorkflow`：空 ID 拒绝；`GetVersion`；`DefinitionID != wfID` → `ErrUnauthorizedOwner`；严格解析 + 结构校验 + 只读复检 → 失败 `ErrWorkflowNotReadOnly`；最后 `Publish` | `builder_workflow.go:189-215` | 一致（结构校验按 N-03 复用 `CheckWorkflowStructure`，`fmt.Errorf("%w: %v", ...)` 保证 `errors.Is` 命中） |
| 错误映射分支位于既有 business 分支之后、`ErrNoValidDraft` 之前；`workflow.ErrDisabled`/`ErrNotFound`/`ErrVersionNotFound`/`ErrUnauthorizedOwner` → 404；`ErrInvalidTransition`/`ErrVersionImmutable` → 409；重名 → 409；`ErrWorkflowNotReadOnly`/`ErrValidationFailed` → 400；`ErrChecksumMismatch` → 500 只记类别 | `builder_http.go:374-411`（新分支 `394-408`） | 一致 |
| `isWorkflowNameConflict` 仅匹配 `UNIQUE constraint failed: workflow_definitions.` | `builder_workflow.go:242-245` | 一致（HTTP 重名 409 用例实测命中） |
| 发布空 `wfId`/`versionId` 专门文案（N-10） | `builder_http.go:347-361` | 一致（"wfId and versionId are required"） |

### 1.4 §6 HTTP 接口

| 设计要求 | 实现位置 | 结论 |
|---|---|---|
| `POST /api/builder/workflows/drafts`：404 → 503 → 读体（≤32KiB/413/400）→ 限流（与业务生成共享）→ 90s `upstreamCtx` → `BuildWorkflowDraft` | `builder_http.go:302-345`；`routes.go:171`；`server.go:92-93` | 一致 |
| 请求 `{requirement,name,description,workflowId,gateway}` | `builder_http.go:244-250` | 一致 |
| 响应 `{workflow,version,warnings,simulation,attempts}`；version 含 `definitionJson`；simulation 不含 `definitionJson` | `builder_http.go:252-300,338-345` | 一致（DTO 显式 camelCase；`nonNilStrings` 保证空数组） |
| `POST /api/builder/workflows/{wfId}/publish`：请求 `{versionId}`；不限流、不要求 AI 配置；响应 `{workflow,version}` | `builder_http.go:347-372`；`routes.go:172` | 一致 |
| 路由断言扩为四条 | `builder_adapter_test.go:185-191` | 一致 |
| 错误响应/日志不含需求原文、模型输出、上游文本；尝试/告警仅返回请求者 | `builder_http.go:374-421`（无 err 文本日志，仅固定文案/`kind`）；`builder_workflow.go:229,238`（仅固定文案/workflow_id）；`builder_adapter.go:22-43`（`llmGenerator` 不透传上游错误） | 一致 |

### 1.5 §7 文件边界

- 新增：`internal/builder/workflow.go`、`internal/builder/workflow_test.go`、`internal/server/builder_workflow.go`、`internal/server/builder_workflow_test.go`（全部在授权范围）。
- 修改：`internal/builder/builder.go`、`internal/server/builder_http.go`、`internal/server/routes.go`（3 行：2 路由 + 1 注释）、`internal/server/server.go`（1 行限流注释，N-09）、`internal/server/builder_http_test.go`、`internal/server/builder_adapter_test.go`、`CHANGELOG.md`（全部在 `DEC-20261230-006` 的 L2-PROD/L2-TEST/L2-DOC 内）。
- 治理文档：`.project-execution/stages/2026-12-30_ai-builder-workflow/`（decisions/design/review-reports/MANIFEST）与 `.project-execution/project-management/STAGES.md` 属 L2-DOC 授权。
- 未改：`internal/workflow`、`internal/pipeline`、`internal/business`、`internal/db`、迁移（无新迁移，E2E schema 不变）、前端、`go.mod`。`git status` 核对无授权外源码/配置改动。
- 备注：仓库存在陈旧 `revert in progress` 元数据（`.git/sequencer/todo` 指向历史 docs/ui 提交，日期 10 月），与本阶段无关，未产生任何 diff。

### 1.6 §8 W1~W7 与测试真实性

| ID | 设计要求 | 实现/测试证据 | 结论 |
|---|---|---|---|
| W1 | `ParseWorkflowDefinition` 合法/未知字段/尾随/超长/空 steps/allowWrite/`with` 任意键 | `builder/workflow_test.go:22-46`（testify；逐项 `require.Error`/`ErrorIs`；`with` 含 `render` 可解码） | 兑现 |
| W2 | 首轮成功；policy 拒绝进入修复轮且 prompt 为 `WorkflowRepairPrompt` 含拒绝原因；缺 id/缺 prompt/成环走修复；三轮败 `ErrNoValidDraft` 不返回 `RawJSON`；nil policy/空 Tools/disabled 不调用 Generator；`Build` 既有用例原样通过 | `workflow_test.go:48-129`；成环/缺 prompt 在 `CheckWorkflowStructure` 用例与 `TestBuildWorkflowRepairsStructureAndPolicy` 覆盖；`builder` 全量测试通过 | 基本兑现（缺「成环经由 `BuildWorkflow` 修复轮」的端到端断言，见 N-05） |
| W3 | 只读工具 + 无 tools llm 通过；allowWrite、写/邮件/审批 MCP/run_*、未知、大小写、空白、api/condition/transform/llm/x/空 uses、别名三键、写工具、非字符串/非数组、with 额外键均拒绝 | `server/builder_workflow_test.go:41-80`（25 个拒绝用例 + 2 个正例；`ErrorIs(ErrWorkflowNotReadOnly)`） | 兑现（`update_state` 未显式列用例，见 N-06） |
| W4 | 新建 → `validated`（重取后）；无 `workflow.published`；审计 payload 仅约定键且不含需求原文；`WorkflowID` 路径 v1 仍 `published`、v2 `validated`；跨 owner `ErrNotFound` 且 LLM 0 次；三次写工具输出 → `ErrNoValidDraft` 且 `ListWorkflows` 空 | `builder_workflow_test.go:82-173`（`ListDomainEvents`/`ListVersions`/`ListWorkflows` 真实 SQLite 断言） | 兑现 |
| W5 | Builder 草案发布成功；直接 `CreateDraft` + `Validate` 的 `llm with.tools:["write_file"]` 被 P2-1 放行后经本接口发布 → `ErrWorkflowNotReadOnly`；版本不属于工作流 → `ErrUnauthorizedOwner`；空 versionID → `ErrInvalidInput` | `builder_workflow_test.go:175-217`（`Validate` 处 `require.NoError` 真实锁定 P2-1 行为，随后断言拒绝；另覆盖 allowWrite 非空与缺 prompt 版本） | 兑现（N-01/N-13 已落实） |
| W6 | HTTP 成功/401/跨用户 404/重名 409/422 attempts/非只读发布 400/AI 未配置 503 但发布可用/超时 504/限流共享/审计只记键名 | `builder_http_test.go:321-412` | 兑现（重名 409 通过真实 SQLite UNIQUE 报错路径命中；限流为「先 5 次业务生成（400）→ 工作流 429」） |
| W7 | 回归测试/race/build/vet/路由断言四条；无新迁移 | `builder_adapter_test.go:177-191`；本人复跑 build/vet/测试见 §3；`git status` 无迁移文件 | 兑现（本审查未跑全量 `./internal/...`，见 §3 声明） |

---

## 2. 安全性、正确性与测试深度专项核对

### 2.1 安全（最重点）

1. **别名禁止完整且与运行期同口径**：`checkReadOnlyWorkflow` 对 `stepToolNames(step.With)` 的结果（已 trim、去空、去重）先判 `toolAliases[n]` 再判 `set[n]`（`builder_workflow.go:67-79`）；`toolAliases` 全部键为 `web_search`/`files`/`sandbox`（`aitool_alias.go:15-22`、`tool_registry.go:218-222`）。策略不调用 `expandToolAliases`。运行期 `pipelineStepContext`（`pipeline.go:406-416`）与 `execPipelineLLM`（`pipeline.go:136-139`）同样调用 `stepToolNames` 后再 `expandToolAliases`；由于定义中不可能出现别名字面量（含首尾空白经 trim 后的别名），展开为恒等映射，策略判定与运行期 `llmStepGrant`/模型白名单看到的是同一份工具名（`tool_registry.go:422-429`、`aijob_agent.go:217-221`）。不存在「策略看 A、运行期看 B」的通道。
2. **`tool/<name>` 精确判定与运行期一致**：策略拒绝 `uses` 首尾空白后按未二次 trim 的名称查 `set`（`builder_workflow.go:46-57`）；`set` 以 `toolCatalog().ByName` 构建（与 `aiToolByName` 同一 map，`builder_workflow.go:24`、`aitools_mcp.go:43-49`）。大小写变体、内部空白（如 `tool/ list_tasks`）均无法命中；`llm` 步只接受 `kind=="llm" && name==""`，拒绝 `llm/x`。
3. **只读集合覆盖面**：`readOnlyToolSet` 要求 `Access==read && !NeedApproval`，再排除 `scheduledJobBlacklist["tool/"+name]`（`aijob_target.go:58-65`）与全部 `toolAliases` 键（`builder_workflow.go:24-35`）。内置写/执行工具、`run_pipeline`/`run_job`/`run_code`、需审批 MCP 工具均被排除；只读 MCP 工具（`NeedApproval=false` 且 `Access` 由 `normalizeTool` 推导为 read，`tool_registry.go:128-137`、`aitools_mcp.go:30-35`）与只读插件工具（`plugin_adapter.go:99-110` 显式设 `Access=read`）可被收录；`update_state` 不在目录中，且 `toolMetaByName` 为 write（`tool_registry.go:92`），不可被收录或通过名字判定。测试 `TestReadOnlyToolSet` 覆盖上述正反例（`builder_workflow_test.go:25-39`）。
4. **三处执行点真实存在**：生成循环内 `policy` 在 `CheckWorkflowStructure` 之后调用（`workflow.go:96-108`）；落库前以新快照复检（`builder_workflow.go:142-144`）；发布前以发布时刻快照复检（`builder_workflow.go:204-214`）。`BuildWorkflowDraft` 全程不调用 `Publish`；发布接口仅接受 `GetVersion` 读取且 `DefinitionID == wfID` 的版本（不可变），状态检查交给 P2-1 `Publish`。
5. **发布路径结构校验**：`PublishBuilderWorkflow` 先 `ParseWorkflowDefinition` 再 `CheckWorkflowStructure` 再 `checkReadOnlyWorkflow`（`builder_workflow.go:204-213`），缺 `prompt` 的已 `validated` 版本被拒绝（测试 `builder_workflow_test.go:203-209`），N-03 已落实；失败统一包装为 `%w: %v` 的 `ErrWorkflowNotReadOnly`，映射 400。
6. **错误/日志脱敏**：`writeBuilderError` 所有分支仅输出固定文案/固定 code，`slog` 仅记固定文案与 `kind`（`builder_http.go:374-421`）；审计事件仅 4 个计数/标识键 + `OrgID/UserID/WorkflowID`（`builder_workflow.go:217-240`）；`W4` 断言 payload 键集合且不含需求原文 `sentinel`，`W6` 与 `TestBuilderHTTPWorkflowDraftThenPublish` 验证响应不出现模型原文/上游文本；`llmGenerator` 失败统一返回 `errBuilderLLM` 不透传上游（`builder_adapter.go:22-43`）。`Attempt.Error`/`Simulation` 告警仅回请求者本人，不落库不记日志（设计 §6 N-15 允许）。

### 2.2 正确性

- **`run` 抽取等价性**（逐行对比 `git diff internal/builder/builder.go`）：原循环的 `requirement` 归一化抽为 `normalizeRequirement`（`builder.go:85-91`，TrimSpace + 空/4000 rune）；每轮先 userPrompt、第 2 轮起 repairPrompt；`Generate` 失败时 `ctx.Err()!=nil` 返回 `ctx.Err()`，否则 `ErrGenerate`（不包装原始错误）；成功路径 `ExtractJSON` 后 parse，成功追加 `Attempt{N:n}` 并返回去围栏 `raw`；失败路径记录截断 ≤512B 的错误与原始回复，三轮后 `ErrNoValidDraft`；所有错误路径返回已累积的 `Attempts` 且 `Definition`/`RawJSON` 为零值。`Build` 调用处 `Result{Attempts: attempts}` 与 `Result{Definition, RawJSON, Attempts}` 与原实现返回结构一致（`builder.go:63-83`）；既有 `builder_test.go` 全部通过。
- **`Validate` 后重取**：`out.Version = ver`（`builder_workflow.go:174-178`），测试断言 `Status=="validated"` 且 `ValidatedAt` 非空（`builder_workflow_test.go:91-92`）。
- **错误映射顺序与 `errors.Is` 链**：新分支插入在 `business.ErrVersionConflict` 之后、`builder.ErrNoValidDraft` 之前（`builder_http.go:391-409`），无重叠；`workflow.Service.Validate/Publish` 用 `%w` 包装 `ErrValidationFailed`（`service.go:149-152,213-215`），发布路径用 `%w` 包装 `ErrWorkflowNotReadOnly`（`builder_workflow.go:206,209`），均可被 `errors.Is` 命中。
- **重名识别**：`isWorkflowNameConflict` 匹配 `UNIQUE constraint failed: workflow_definitions.`，与 `db.CreateDraft` 透传的 SQLite 报错前缀一致（`internal/db/workflow_versioning.go:55-70`、`000034_workflow_versioning.up.sql:12`）；`TestBuilderHTTPWorkflowDraftThenPublish` 实际得到 409 + "workflow name already exists"。
- **路由参数/限流**：`ctx.Params().Get("wfId")` 与 `routes.go:172` 的 `{wfId}` 一致；`builderLimiter` 为 Server 级单实例，两个 handler 使用同一字段与同一 `allow(userID, now)`（`builder_http.go:190,315`），`TestBuilderHTTPWorkflowFailuresAndSharedLimit` 先耗尽 5 次业务额度后工作流生成 429 实测共享。

### 2.3 测试质量

- 全部使用 testify（`assert`/`require`）；测试文件与源文件一一对应；断言为真实行为观测（真实 SQLite 的 `ListDomainEvents`/`ListVersions`/`ListWorkflows`、HTTP 状态码与响应体、fake LLM 调用次数与请求 payload，无仅「调用不报错」的假阳性）。
- W3 绕过集合覆盖 `files`/`web_search`/`sandbox`（含沙箱未启用场景）、`llm with.tools` 写工具、非字符串/非数组、额外 `with` 键、`api`/`condition`/`transform`/`llm/x`/空 uses/大小写/空白/需审批 MCP；W5 以 `require.NoError` 锁定 P2-1 `Validate` 确实放行写工具版本，再由 Builder 发布接口拒绝，属于有效的安全回归。
- 小幅覆盖空白见 N-05/N-06。

---

## 3. 实际执行的验证命令与结果

所有命令均在 `/data/workspace/workbench` 只读执行（未改文件；构建/测试仅使用 Go 缓存）：

| 命令 | 结果 |
|---|---|
| `go build -tags sqlite_fts5 ./...` | PASS（exit 0） |
| `go vet -tags sqlite_fts5 ./internal/builder/ ./internal/server/` | PASS（exit 0，无输出） |
| `go test -tags sqlite_fts5 -count=1 ./internal/builder/` | PASS（`ok github.com/yiiewang/workbench/internal/builder 0.007s`） |
| `go test -tags sqlite_fts5 -count=1 -run 'TestBuilder\|TestBuildBusinessDraft\|TestBuildWorkflowDraft\|TestReadOnlyToolSet\|TestCheckReadOnlyWorkflow\|TestPublishBuilderWorkflow' ./internal/server/` | PASS（`ok .../internal/server 4.430s`） |
| `go test -tags sqlite_fts5 -race -count=1 ./internal/builder/` | PASS（exit 0，1.030s） |
| `go test -tags sqlite_fts5 -race -count=1 -run '<同上>' ./internal/server/` | PASS（exit 0，33.711s） |
| `go test -tags sqlite_fts5 -count=3 ./internal/builder/` | PASS（exit 0，0.009s） |
| `go test -tags sqlite_fts5 -count=3 -run '<同上>' ./internal/server/` | PASS（exit 0，13.169s） |

未执行项（声明）：未运行全量 `go test -tags sqlite_fts5 ./internal/...` 与 E2E（超出本轮指定验证范围；路由断言与迁移边界已由静态检查 + `TestBuilderWiringAndNoRoutes` 覆盖）。

---

## 发现清单

### BLOCKING

无。

### NON-BLOCKING

- **N-01（第 2 轮 N-05 残留）**：未在设计中补充「定时任务 job 级 `allowWrite` 不突破只读」的说明，也未增加对应回归用例。证据：设计 §9 未列出该场景；测试中无 job + `job.AllowWrite:["write_file"]`/别名 引用只读工作流的用例。影响：仅文档/测试补充项；现状依赖既有 `execAgentTool` 名字白名单（`aijob_agent.go:217-221`）与 `expandJobParams` 不改 `with.tools` 数组（`aijob_target.go:244-255`），本切片未改运行期授权，无安全回归。
- **N-02（第 2 轮 N-04 残留）**：发布后工具元数据漂移的已知限制（`llm with.tools` 名字在运行期经 `llmStepGrant` 预授权，元数据变为需审批时可能跳过审批执行；`tool/<name>` 则被拒绝）未在本切片可交付文档（`CHANGELOG.md`/实施报告）中显式记录。证据：设计 §9 原文仍为旧表述，`CHANGELOG.md` 未提及该限制。属既有运行期行为与本切片外风险说明，不影响本次实现安全边界。
- **N-03（第 2 轮 N-12 口径小异）**：设计 §3/§5.2 写「Desc 由 server 截断 120 rune、按名称排序取前 40」，实现将排序/上限/截断统一放在 `builder.WorkflowSystemPrompt`（`internal/builder/workflow.go:136-155`），server 仅传全量 `ToolBrief`（`builder_workflow.go:87-93`）。输出效果等价且已有测试锁定（`workflow_test.go:131-153`）；仅实现位置与文档措辞不同。
- **N-04（第 2 轮 N-06 残留）**：`TestCheckReadOnlyWorkflow` 未显式加入 `tool/update_state` 与 `with.tools:["update_state"]` 拒绝用例。虽然 `update_state` 不在 `toolCatalog().Ordered/ByName`（`tool_registry.go:187-210`）且元数据为 write（`tool_registry.go:92`），会被现有 `unknown tool`/`not a read-only tool` 分支拒绝，行为安全；建议补显式用例固定语义。
- **N-05（W2 覆盖细节）**：`BuildWorkflow` 修复轮测试用缺 id + 缺 prompt 两个结构错误，未单独验证「`needs` 成环」经 `BuildWorkflow` 进入修复轮；成环语义已由 `TestCheckWorkflowStructure` 覆盖（`internal/builder/workflow_test.go:55`）。建议补一条端到端断言。
- **N-06（第 2 轮 N-11 残留）**：`with.tools: []`（及 `null`）经 `stepToolNames` 归一为空、被策略接受并按无工具 llm 运行（`builder_workflow.go:68-79`；`pipeline.go:133-142`），未在代码注释或测试中显式固定该等价语义。行为安全且与运行期一致，建议补测试/注释。
- **N-07（防御性 nil 检查）**：`BuildWorkflowDraft` 在 `workflowBuilderEnabled()` 为真后直接访问 `s.cfg.AI.Chat.Gateway`（`builder_workflow.go:121`），未像 draft handler 那样显式判 `s.cfg == nil`。生产装配下 `builderEnabled` 要求 `cfg != nil`（`builder_adapter.go:48-50`），HTTP 入口也已先行判 `s.cfg == nil`（`builder_http.go:306`），仅影响手工构造 `Server{builderEnabled:true}` 的直调测试场景；建议与 handler 对齐加防御。
- **N-08（测试正例覆盖）**：`TestCheckReadOnlyWorkflow` 未包含「只读 MCP/插件工具作为 `with.tools` 正例通过」的断言（`mcp_s_search` 已在 `TestReadOnlyToolSet` 正例收录，且同一 `set` 供策略使用）。建议补一条正例固定只读 MCP 工具允许进入 `llm with.tools`。
- **N-09（文档/注释小项）**：`internal/builder/builder.go` 包注释仍只描述「P3-1 声明式业务定义草案」（`builder.go:1-2`），未提及工作流通道；不影响行为。
- **N-10（信任边界提示）**：`WorkflowSystemPrompt` 直接拼接工具注册表 `Desc`（含 MCP 服务返回的描述，`aitools_mcp.go:75-77`）。设计将其视为服务端配置信任边界，属既有前提；若未来接入不可信 MCP 服务需再评估 prompt 注入面，本轮不阻断。

---

## 结论

- **整体结论**：**PASS**（**0 项 BLOCKING**；10 项 NON-BLOCKING N-01~N-10）。
  - 设计 V1.1 §3/§4/§5/§6/§7/§8 W1~W7 与第 2 轮关键 N 项（N-01/N-02/N-03/N-07/N-09/N-10/N-13 等）均已落实；B-01~B-04 实施态成立；唯一偏差为文档/测试补充与实现位置细节，均不影响安全或功能正确性。
  - 安全结论：`checkReadOnlyWorkflow` + `readOnlyToolSet` 在生成循环、落库前、发布前三处一致执行，别名（`files`/`web_search`/`sandbox`）与写/执行/需审批工具均无法通过，`with.tools` 解析与运行期使用同一 `stepToolNames` 归一结果，未发现策略绕过或写/执行/审批副作用路径。
  - 验证结论：build、vet、builder/server 定向测试（含 `-race`、`-count=3`）全部 PASS。
- **声明**：本次审查仅静态只读核对与只读复跑，未修改任何源码、测试、配置、设计、Manifest、STAGES、CHANGELOG 或既有报告，仅创建本报告文件 `IMPLEMENTATION_REVIEW_AI_BUILDER_WORKFLOW.md`（`DEL-300`）。Manifest 中 `DEL-300` 的登记与版本号由 Maintainer 后续按治理流程更新。
