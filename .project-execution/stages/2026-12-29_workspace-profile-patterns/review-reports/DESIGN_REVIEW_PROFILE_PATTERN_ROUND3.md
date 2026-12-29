# Workspace Profile 与渐进式固化（P2-2）详细设计 V3 独立设计审查报告（第 3 轮）

## 首屏摘要（面向人）

- **一句话结论**：**FAIL**。第 2 轮唯一 BLOCKING **B-05 已关闭**：V3 改为 workflow 步骤仅映射 `step.started`（`§5.1:174`），明确忽略 `step.finished`/`step.skipped`，理由与源码一致（`internal/server/execution_shadow.go:161-191` 每步先 started 后 finished；`internal/server/pipeline.go:382-387` 运行中快照与终态对账）；T3/T4 已加入 `step.started`+`step.finished` 夹具断言每步仅一信号（`§7:206-207`）；B-01~B-04 保持关闭。但 V3 新引入 **1 项 BLOCKING（B-06，DTO 契约未定义/跨包矛盾）**：`§5.1:146-150` 在“零内部依赖”的 `internal/pattern` 代码块中定义 `PatternConfirmResult{Workflow workflowLikeWorkflow; Version workflowLikeVersion; Simulate SimulationResult}`，但 `workflowLikeWorkflow`/`workflowLikeVersion`/`SimulationResult` 在整个设计中**没有任何定义**，且 `workflow.Workflow`/`workflow.Version`/`workflow.Simulation` 属于 P2-1 `internal/workflow` 包（`internal/workflow/workflow.go:39-84`），`pattern` 零依赖不能引用；`§5.2:186-189` 的 `ConfirmPattern` 返回值又与 `§1.1:29` 的 `(workflow.Workflow, workflow.Version, error)` 不一致；同代码块还新增 `type Service struct{}` 及 `func (Service) ExtractSignature(...)` 占位方法（`§5.1:151-154`），与包级函数 `§5.1:167-169` 重复且 `pattern.ErrPatternNotFound`/`ErrNoPattern`/`ErrDisabled` 仍未声明；`Signature` 仍无 `ExcludedWriteSteps` 字段承载新入参 `excludedWrite`（`§5.1:125-130,167`）。另有 N-01~N-13 残余（`§1.1:25,29` 旧签名/旧返回类型、`§1.1:25`/`§5.1:121` 仍写 `step.finished` 与 `§5.1:174` 忽略相矛盾、`ListExecutionEvents` 返回签名/未找到语义、`profile.DomainEvent`/`Activate` 边界与变更记录声称不符——`§4:77-111` 正文未改、handler 接入顺序 `aichat.go:58` vs `:75` 等）。当前不可进入实施授权。
- **当前状态**：`DEL-228` 第 3 轮独立设计审查完成（仅静态只读；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；`DEL-225` V3 待修订 V4。
- **用户需要做什么**：要求 Designer 修订 V4 关闭 **B-06**（把 `PatternConfirmResult` 放到 `internal/server` 适配层并直接使用 P2-1 `workflow.Workflow`/`workflow.Version`/`workflow.Simulation`，或定义有明确字段/JSON tag 的独立 DTO 与转换函数；删除未定义的 `workflowLike*`/`SimulationResult`；明确是否保留 `pattern.Service` 及补齐错误哨兵/完整签名；给 `Signature` 增 `ExcludedWriteSteps` 或明确聚合方式），并顺带清理 N 项残余，再提交第 4 轮复审。
- **关键要点**：
  1. **B-05 关闭**：V3 `§5.1:174`“`events.KindStepStarted`（`step.started`）…**`step.finished`/`step.skipped` 忽略**——真实 pipeline 每步先发 `step.started` 再发 `step.finished`…只取 started 保证一步一信号”；源码核对：`execution_shadow.go:161-171` 对 `status=="running"` 发 `step.started`、`:172-191` 对 `"ok"/"failed"` 发 `step.finished`，`pipeline.go:382-387` 运行中与终态均回调 tracker；非重试步骤现为 1 个信号；T3/T4 `§7:206-207` 用 `step.started`+`step.finished` 夹具断言每步仅一信号。**非阻断边界**：重试/多 attempt 时 `execution_shadow.go:161-171` 会在 attempt 变化时再次发 `step.started`（见 R-01）。
  2. **B-01~B-04 保持关闭**：B-01 真实 `tool.call`/`step.started` 映射（`§5.1:172-175`）；B-02 `needs` 省略、DTO/`Validate()`/`Layers()`（`§5.1:156-165,180`、`§7:206`）；B-03 只读门禁与 `CreateDraft` 前二次校验（`§5.1:178`、`§5.2:186-189`）；B-04 严格正则+长度+注册表过滤（`§5.1:176-178`）。E2E `72/36/36` 仍正确（当前基线 70/35，新增 1 对迁移）。
  3. **B-06（新，BLOCKING）证据**：`§5.1:146-150` 的 `PatternConfirmResult` 字段类型 `workflowLikeWorkflow`/`workflowLikeVersion`/`SimulationResult` 无定义；`PatternConfirmResult` 位于 `internal/pattern`（§1.1:25 零内部依赖），而 P2-1 返回类型是 `internal/workflow.Workflow/Version/Simulation`（`workflow.go:39-84`），不能 import；`§5.2:186,189` 与 `§1.1:29` 返回值矛盾；`§5.1:151-154` `Service` 方法带 `...` 占位且与 `:167-169` 包级函数重复；`§5.2:187` 引用 `pattern.ErrPatternNotFound`/`ErrNoPattern`、`:190` 缺 `pattern.ErrDisabled` 声明；`§5.1:167` 新增 `excludedWrite int` 但 `Signature`（`:125-130`）无字段，`:138` `Pattern.ExcludedWriteSteps` 无法由 `Cluster([]Signature)` 得到。
  4. **残余矛盾（NON-BLOCKING）**：`§1.1:25` 仍写旧签名 `ExtractSignature(events []StepSignal)`/`Cluster(..., maxAgeDays)`、`§1.1:29` 仍写 `patternID` 与旧返回类型；`§5.1:121` 注释仍列 `"step.finished"` 而 `:174` 已忽略；`§5.2:184` `ListExecutionEvents` 无返回签名/未找到语义；`§4:77-111` 正文未增加 `profile.DomainEvent` 与 `Activate` 目标存在性/归属回滚/`Update` 字段约束（与变更记录 `§doc:12` “补齐 `profile.DomainEvent` DTO 与签名、Activate 边界”不符）；`§5.2:191` 仍要求“在 `orgID,userID` 之后、`Gateway` 之前”，但源码 `aichat.go:58` 的 `Gateway` 早于 `:75` 的 `orgID,userID`（需明确将 owner 获取上移）；T2/T5 仍缺部分边界断言。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-228` |
| Stage | `2026-12-29_workspace-profile-patterns` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-29 |
| 文档类型 | `DESIGN_REVIEW`（第 3 轮复审） |
| 审查对象 | `DEL-225` Workspace Profile 与渐进式固化（P2-2）详细设计 V3 |
| 前序审查 | `DEL-226`（第 1 轮 FAIL：B-01~B-04）、`DEL-227`（第 2 轮 FAIL：仅 B-05） |
| 前序决策 | `DEL-224` / `DEC-20261229-008` |
| 上游基线 | `BASELINE-WORKFLOW-VERSIONING-V1`（P2-1，schema 35；当前 `e2e_schema_digest.go:16-17` 70/35、`e2e_bootstrap.go:29` 35） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer（非 Maintainer/Designer），未参与 P2-2 设计或实施；仅依据只读设计/治理文档、现状源码与只读命令独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或实施授权。 |
| 本轮结论 | **FAIL**（1 项新 BLOCKING：B-06；B-05 已关闭；B-01~B-04 保持关闭；N-01~N-13 为 NON-BLOCKING） |

---

## 审查对象版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-29_workspace-profile-patterns/MANIFEST.md` | V4（登记 `DEL-224` ACCEPTED、`DEL-225` V3 SUBMITTED、`DEL-226`/`DEL-227` VERIFIED、`DEL-228` NOT_CREATED） |
| 详细设计（受审） | `.../design/DESIGN_PROFILE_PATTERN.md` | `DEL-225` V3（224 行） |
| 第 1/2 轮审查报告 | `.../review-reports/DESIGN_REVIEW_PROFILE_PATTERN.md`、`..._ROUND2.md` | `DEL-226`、`DEL-227` |
| 启动决策 | `.../decisions/DECISION_RECORD_PROFILE_PATTERN_DESIGN_SCOPE.md` | `DEL-224` / `DEC-20261229-008` |
| 重点核对源码 | `internal/server/execution_shadow.go:150-205`、`internal/pipeline/pipeline.go:22-26,225-270,382-387`、`internal/server/pipeline.go:378-395`、`internal/server/aichat.go:58-75,518-527`、`internal/events/events.go:26-38`、`internal/server/aitools_mcp.go:43-48,84`、`internal/server/tool_registry.go:325-348`、`internal/server/workflow_adapter.go:30-43`、`internal/workflow/workflow.go:39-84`、`internal/pipeline/pipeline.go:22-26,225-270`、`internal/db/e2e_schema_digest.go:16-21`、`internal/db/e2e_bootstrap.go:29` | 只读 |

---

## 方法与限制

1. **静态只读核对**：逐条比对 `DEL-227` 的 B-05 与 V3 修订文本，重新读取 `execution_shadow.go`/`pipeline.go`/`aichat.go` 确认事件发射次数与顺序；复核 V3 的类型/签名/契约与源码一致性。
2. **只读命令**：`git status --short --untracked-files=all`、`git rev-parse --short HEAD`、`grep`/`sed`/`ls`（迁移计数 35 up/35 down，当前 `Entries=70/UpFiles=35`）；未运行测试/构建（设计尚未实施），未修改任何文件。
3. **限制**：结论针对 V3 文本与现状源码的一致性与可实现性，不验证尚未编写的实现行为。

---

## B-05 关闭核对

| 要求 | V3 证据 | 结论 |
|---|---|---|
| 只映射 `step.started`，忽略 `step.finished`/`step.skipped` | `§5.1:172-175`：`events.KindStepStarted` → `payload["uses"]` 仅接受 `tool/<name>`；`step.finished`/`step.skipped` 忽略；`StepSignal.Kind` 白名单（`§5.1:121` 注释仍含 `step.finished`，见 N-13） | 通过 |
| 源码事实一致性 | `internal/server/execution_shadow.go:161-171` `step.started` payload 含 `uses`；`:172-191` `step.finished` 含 `uses`；`internal/server/pipeline.go:382-387` 运行中/终态均回调 tracker，每步先 started 后 finished | 通过 |
| 保证一步一信号（常规路径） | 仅取 `step.started` 后，成功/失败步骤各 1 个信号；`execution_shadow.go:161-171` 同一 `(step, attempt)` 的持续 running 快照被 `continue` 去重，不会重复 | 通过（重试/多 attempt 边界见 R-01） |
| T3/T4 断言真实事件夹具一步一信号 | `§7:206` T3“给 `step.started`+`step.finished` 夹具断言每步仅一信号”；`§7:207` T4“真实 SQLite `tool.call`+`step.started`/`step.finished` 事件（一步一信号）” | 通过 |
| 避免 Signature/Key/草案重复 | `BuildDraft` 仍省略 `needs`（`§5.1:180`）；`Key=sha256(JSON(Steps))`（`§5.1:133,179`）；`Cluster` 按 ExecutionID 去重（`:179`） | 通过 |

- **B-05 结论**：**已关闭**。**非阻断边界 R-01**：`execution_shadow.go:161-171` 在步骤重试（`attempt` 变化）时会再次发射 `step.started`，`ExtractSignature` 无 `stepId`/`attempt` 去重，因此“每步一信号”仅在每步单次尝试时成立；建议设计明确重试语义（按 `stepId` 去重只计首次/末次，或显式声明按 attempt 计数），并在 T3/T4 加 `Retry>0` 夹具；不阻断本次 B-05 关闭。

---

## 复核 B-01~B-04 与 N-01~N-12

| 项 | V3 状态 | 证据/残余 |
|---|---|---|
| B-01 | 保持关闭 | `§5.1:172-175` 映射 `KindToolCall`/`KindStepStarted`，忽略 `api`/`llm`/其它 kind，与 `events.go:26-38`、`execution_shadow.go:165-170`、`aichat.go:522-526` 一致；`step.finished` 已在映射规则忽略（仅 `§5.1:121` 注释残留，见 N-13）。 |
| B-02 | 保持关闭 | `§5.1:180` 省略 `needs`、`AllowWrite` 留空、`pattern.Definition`/`Step` DTO（`§5.1:156-165`）；`§5.2:188` 校验前置；T3 `§7:206` `Validate()`/`Layers()` 逐层单步；`§1.1:25` 仍为旧签名（N-02）。 |
| B-03 | 保持关闭 | `§5.1:178` 注册表存在性/`Access != inference`/`!NeedApproval`/黑名单门禁；`§5.2:186-189` 二次校验在 `CreateDraft` 前，不调用 `Publish`；T4 `§7:207` 写/未知/黑名单剔除且不建草案；仅 `ConfirmPattern` 结果类型见 B-06。 |
| B-04 | 保持关闭 | `§5.1:176-178` 严格正则 `^[a-z][a-z0-9_-]{0,63}$` + 长度 ≤64 + 注册表存在性；URL/路径/邮箱/幻造工具被拒；T3 `§7:206` 覆盖；MCP 大写/超长名可能被过度排除（N-07 备注）。 |
| N-01 | 部分 | `§5.2:184` 增 `ListRecentDoneExecutions(...) ([]ExecInfo, error)` 并内联 `ExecInfo{ID, Status, StartedAt, FinishedAt}`；`ListExecutionEvents` 仍无返回签名/未找到语义，limit/排序细节未定。 |
| N-02 | 残余 | `§1.1:25` 仍写 `ExtractSignature(events []StepSignal)`/`Cluster(sigs []Signature, minCount int, maxAgeDays int) []Pattern`，与 `§5.1:167-169`（含 `execID/orgID/userID/occurredAt/excludedWrite/now`）不一致；`OccurredAt` 来源仍未定义。 |
| N-03 | 部分 | `PatternSuggestion` 已在 `§5.1:141-145` 定义；`PatternConfirmResult` 定义了但字段类型未定义（B-06）；`§1.1:29` 仍为旧返回类型/参数 `patternID`；`pattern.ErrPatternNotFound`/`ErrNoPattern` 未在 `§5.1` 错误块声明。 |
| N-04 | 部分 | `§5.1:167` 给 `ExtractSignature` 增 `excludedWrite int`，但 `Signature`（`§5.1:125-130`）无 `ExcludedWriteSteps` 字段，`Cluster([]Signature,...)`（`:168`）无法把计数汇入 `Pattern.ExcludedWriteSteps`（`:138`）；`pattern.Step` 仅含 `id/uses/with`，与“与 `pipeline.Definition` 同构”（`:180`）措辞仍偏宽（作为输出子集可接受）。 |
| N-05 | 残余（变更记录与正文不符） | `§doc:12` 称 V3 补齐 `profile.DomainEvent` DTO 与签名，但 `§4:77-108` 代码块仍无 `DomainEvent` 类型；`profile` 事件 `workflow_id=''`/审计读取路径仍未说明。 |
| N-06 | 残余（变更记录与正文不符） | `§doc:12` 称补齐 `Activate` 边界，但 `§4:110-111` 仍无 `Activate` 目标存在性/同 owner 校验与失败回滚、`Update` 禁止改 `active/owner` 的约束、重名/JSON 校验与 `ErrNameExists` 映射。 |
| N-07 | 残余 | `§5.2:191` 仍说在 `orgID,userID` 之后、`Gateway` 之前接入，但源码 `aichat.go:58` 的 `Gateway` 早于 `:75` 的 `orgID,userID`；需明确上移 owner 获取；`ctx.Request().Context()` 已正确；MCP 大写/长名过度排除（`aitools_mcp.go:22-28` 保留大写且长度无界）未说明。 |
| N-08 | 残余/与 B-06 关联 | `§5.2:190` `Server.patterns *pattern.Service`，`§5.1:151-154` 新增 `type Service struct{}` 但方法为 `...` 占位且与包级函数重复；`pattern` 包无 `ErrDisabled`/`ErrPatternNotFound`/`ErrNoPattern` 声明；`SuggestPatterns`/`ConfirmPattern` 是否需要 `pattern.Service` 未明。 |
| N-09 | 部分 | `§5.2:188` 纯 `pipeline.Definition.Validate()`+注册表二次校验在 `CreateDraft` 前；P2-1 `Validate` 仍在 `CreateDraft` 后，若服务端规则失败仍留 draft，残留失败语义未说明。 |
| N-10 | 已处理 | `§5.1:175` 其它 kind 跳过、不解析/不记录 payload；`StepSignal.Kind` 注释（`:121`）仍列 `step.finished` 与 `:174` 不一致（N-13）。 |
| N-11 | 部分 | T3/T4 `§7:206-207` 已补一步一信号夹具；仍缺重试/多 attempt（R-01）、`ExcludedWriteSteps` 聚合、T2 `Activate` 目标不存在/跨 owner/重名/JSON 非法、T5 具体 handler 入口断言。 |
| N-12 | 残余 | `§1.1:25,29` 旧签名/旧返回类型与 `§5.1:167-169`、`§5.2:186` 不一致；`§1.1:28` 仍写 `Server.patterns` 而无对应字段定义；`§doc:12` 声称补齐的若干项正文未落。 |

---

## 新发现问题

### B-06（BLOCKING，DTO/契约歧义）：`PatternConfirmResult` 使用未定义占位类型并与零依赖/返回契约冲突

- **证据**：
  - `§5.1:146-150`：
    ```
    type PatternConfirmResult struct {
        Workflow workflowLikeWorkflow
        Version  workflowLikeVersion
        Simulate SimulationResult
    }
    ```
    `workflowLikeWorkflow`、`workflowLikeVersion`、`SimulationResult` 在整个 V3 设计中**均无定义**（全文检索仅此三处出现）。
  - `§5.1` 位于 `package pattern` 代码块，而 `§1.1:25` 明确 `internal/pattern`“零内部依赖”；真实返回类型在 P2-1 `internal/workflow`：`Workflow`/`Version`/`Simulation`（`internal/workflow/workflow.go:39-84`），`pattern` 不能 import `workflow`。若放在 `internal/pattern` 则无法编译/引用；若放在 `internal/server` 则与 `§5.1` 位置矛盾。
  - `§5.2:186` `ConfirmPattern(...) (PatternConfirmResult, error)` 与 `§1.1:29` `ConfirmPattern(...) (workflow.Workflow, workflow.Version, error)` 返回契约不一致；`§5.2:189` 的 `PatternConfirmResult{Workflow, Version, Simulate}` 依赖上述未定义类型。
  - 同代码块 `§5.1:151-154` 新增 `type Service struct{}` 及 `func (Service) ExtractSignature(...)`/`Cluster(...)`/`BuildDraft(...)` 占位方法，与 `:167-169` 包级函数重复；`§5.2:187` 使用 `pattern.ErrPatternNotFound`/`ErrNoPattern`、`:190` 提及 `s.patterns == nil` 返回 `ErrDisabled`，但这些错误变量在 `§5.1` 中未声明。
- **影响**：`ConfirmPattern` 的结果 DTO 无法按设计落地/编译，调用方无法确定 `Workflow/Version/Simulate` 的确切类型、字段与 JSON 语义（是否即 `workflow.Workflow`/`workflow.Version`/`workflow.Simulation`）；`pattern` 零依赖约束被破坏；T4 `§7:207` 的确认结果断言不可验证；`pattern.Service`/错误哨兵缺失使 `Server.patterns` 及 `ErrPattern*` 分支无法实现。
- **建议**：将 `PatternConfirmResult`（及 `Server.patterns` 所需的 service 契约）移到 `internal/server` 适配层（如 `pattern_adapter.go`），字段直接使用 `workflow.Workflow`、`workflow.Version`、`workflow.Simulation`（`internal/workflow` 既有公开类型），或在无依赖包中定义完整字段/JSON tag 的 DTO 并给出转换函数；删除 `workflowLike*`/`SimulationResult` 占位名；`§1.1:29`/`§5.2:186` 统一返回契约；在 `§5.1` 明确 `pattern` 包错误哨兵或删除未使用的 `pattern.Service`/`Server.patterns`，并给 `Signature` 增加 `ExcludedWriteSteps`（或明确 `Cluster` 聚合输入）使 `Pattern.ExcludedWriteSteps` 可实现。

### R-01（NON-BLOCKING，边界语义）：重试/多 attempt 时 `step.started` 仍会每 attempt 发一次

- **证据**：`internal/server/execution_shadow.go:161-171` 的 `apply` 在 `status=="running"` 且 `attempt` 变化时再次发射 `KindStepStarted`（仅同 `attempt` 的连续 running 被 `continue` 去重）；`StepSignal`（`§5.1:120-123`）无 `stepId/attempt`，`ExtractSignature` 无按 stepId 去重规则；V3 `§5.1:174` 称“只取 started 保证一步一信号”。
- **建议**：定义重试语义（按 stepId 仅计一次，或显式按 attempt 计数并在文档改措辞），T3/T4 增加 `Retry>0`/失败重试夹具；不阻断 B-05 关闭本身。

### N-13（NON-BLOCKING，文档残留/变更记录不符）

- **证据**：`§5.1:121` `StepSignal.Kind` 注释仍含 `"step.finished"`，但 `§5.1:174` 已忽略 `step.finished`；`§4:77-111` 未出现 `DomainEvent` 定义与 `Activate` 边界新增内容，与 `§doc:12` V3 变更记录“补齐 `profile.DomainEvent` DTO 与签名、Activate 边界”不符；`§1.1:25,29` 仍为 V1 旧签名/旧返回类型；`§5.2:184` `ListExecutionEvents` 无完整返回签名；`§5.2:191` 插入点与 `aichat.go:58/75` 实际顺序相反。
- **建议**：V4 同步更新正文与变更记录，统一 §1.1/§5.1/§5.2 签名与命名，补 `ListExecutionEvents` 返回签名/错误语义、handler 插入前移 owner 获取说明、T2/T5 补充断言。

---

## 结论与是否可进入实施

- **整体结论**：**FAIL**。**B-05 已关闭**（仅映射 `step.started`、忽略 `step.finished`/`step.skipped`，T3/T4 已断言一步一信号；源码 `execution_shadow.go:161-191`、`pipeline.go:382-387` 一致）；B-01~B-04 保持关闭。**新发现 1 项 BLOCKING：B-06**——`PatternConfirmResult` 在零依赖 `pattern` 代码块中引用未定义占位类型 `workflowLikeWorkflow`/`workflowLikeVersion`/`SimulationResult`，与 P2-1 `workflow.Workflow/Version/Simulation`（`internal/workflow/workflow.go:39-84`）及 `§1.1:29` 返回契约矛盾，另 `pattern.Service`/错误哨兵/`ExcludedWriteSteps` 数据通路未闭合。R-01 与 N-01~N-13 为 NON-BLOCKING。
- **是否可进入实施**：**否（当前不可进入实施授权）**。需 Designer 修订 V4 关闭 B-06 并清理 N 项残余后，提交第 4 轮独立设计复审。**本审查结论不代表用户批准、验收或实施/提交授权。**
- **声明**：本次仅静态审查与只读命令（`git status`/`git rev-parse`/`grep`/`sed`/`ls`；设计未实施，无测试/构建可运行），未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件 `DESIGN_REVIEW_PROFILE_PATTERN_ROUND3.md`（`DEL-228`）。Manifest 中 `DEL-228` 的登记与版本号由 Maintainer 后续按治理流程更新。
