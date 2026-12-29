# Workspace Profile 与渐进式固化（P2-2）详细设计 V1 独立设计审查报告

## 首屏摘要（面向人）

- **一句话结论**：**FAIL**。方向（Profile 收敛偏好 + 模式识别生成声明式草案 + 用户确认后走 P2-1 校验/模拟/发布）合理，E2E schema 计数（36 → Entries 72、UpFiles 36）正确，SQLite 部分唯一索引在本仓库已有先例（`000033_workspace_artifacts.up.sql:17`）；但存在 **4 项 BLOCKING**：**B-01** 设计使用的 `step.use` 执行事件**不存在**（`events.go:26-38` 无此 kind；真实步骤事件是 `step.started`/`step.finished`/`step.skipped`，payload 字段为 `uses`，`execution_shadow.go:165-201`；`tool.call` 只在 chat 路径发射 `aichat.go:522-526`），按设计实现将无法从 workflow 执行提取步骤信号；**B-02** `BuildDraft` 规定 `needs: []` 并称“顺序依赖，避免自动并行”（`§5.1:144`），但 `pipeline.go:22,225-231` 明确 `needs: []`（非 nil 空切片）表示**无依赖可并行**、nil/缺省才依赖前一步，草案会并行执行；且 `tool.call` 的裸工具名与 `step.use` 的 `uses`（如 `tool/list_tasks`）未定义归一化/去重前缀，`BuildDraft` 直接 `tool/<name>` 会双重前缀/非法 uses；**B-03** 写工具草案 `AllowWrite` 留空 + `ConfirmPattern` 无补充入口，P2-1 `Validate`（`workflow_adapter.go:36` → `validateAIJobDefinition` → `checkToolAllowWrite`/`authorizeTool`，`aijob_target.go:458,526-534`、`tool_registry.go:325-348`）会对 `NeedApproval` 写工具返回 “write tool ... must be listed in allowWrite”，写工具模式确认必然失败并遗留 draft；`internal/pattern` 零内部依赖也无法按 server 工具注册表（含动态 MCP `NeedApproval`，`aitools_mcp.go:84`）判断哪些是写工具；**B-04** 脱敏白名单 `[A-Za-z0-9_./:-]`（`§5.1:142`）包含 `/`、`.`、`:`，URL（`https://...`）、绝对/相对路径（`/etc/passwd`、`C:/...`）与任意单 token 文本全部可通过，且无长度上限、`tool.call.name` 是模型可控且在工具存在性校验前发射（`aichat.go:518-527`），无法兑现“不接收路径、URL、邮箱、用户文本”的脱敏不变量。另有 N-01~N-11 非阻断（缺“列举最近 100 条 done execution”的 DB 方法定义、签名不一致、`PatternSuggestion`/`Definition`/`DomainEvent` 类型缺失、`ConfirmPattern` 的 Validate 失败孤儿草稿、`handleAIChat` 取 owner/context 的位置与 DB 错误处理、测试缺口等）。当前不可进入实施授权。
- **当前状态**：`DEL-226` 独立设计审查完成（仅静态只读核对；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；`DEL-225` V1 待修订 V2。
- **用户需要做什么**：要求 Designer 修订 V2 关闭 B-01~B-04，并明确 N-01~N-11；重点把 `StepSignal` 映射到真实事件（`step.started`/`step.finished` 的 `uses` + `tool.call`）、修正 `BuildDraft` 的 `needs` 语义与 uses 归一化、闭合写工具 `AllowWrite`/`ConfirmPattern` 流程（或明确禁止写工具并报错）、收紧脱敏校验（工具注册表白名单/严格正则/长度上限），再提交第 2 轮设计复审。
- **关键要点**：
  1. **事实核对通过项**：迁移 DDL 无 BEGIN/COMMIT/IF NOT EXISTS、down `DROP TABLE`、部分唯一索引 `WHERE active = 1` 合法（SQLite 3.8+ / 本仓库 `000033:17` 同用法）；当前基线 `e2e_schema_digest.go:16-17` 为 Entries 70、UpFiles 35、`e2e_bootstrap.go:29` FinalVersion 35，新增 1 对迁移 → **72/36/36** 计算正确；`db.ListExecutionEvents` 可按 `executions` 的 `org_id/user_id/status` JOIN 过滤（表结构见 `000032_execution_events.up.sql`），`tool.call` payload 含 `id/name/arguments`（`aichat.go:522-526`）属实；`Server` 有 `db`/`cfg` 字段（`server.go:35-36`），`newWithDeps` 装配点存在（`app.go:89-101`）；无 HTTP/前端/依赖/`pipeline` 误改。
  2. **B-01 证据链**：`events.go:31-37` 常量只有 `tool.call`、`step.started`、`step.finished`、`step.skipped`、`execution.*` 等，无 `step.use`；`execution_shadow.go:165-170` 的 `step.started` payload 含 `{stepId, uses, attempt, attempts}`，`:176-190` 的 `step.finished` 也含 `uses`，`:196-201` 的 `step.skipped` 同理；`derive.go:65-67` 将三者归为非模型可见事件；`aichat.go:522-526` 的 `tool.call` 仅在 chat 工具轮发射（workflow/pipeline 步骤执行不走该路径）。`SuggestPatterns` 若只映射 `tool.call`/`step.use`，workflow 执行（`step.*` 事件）将零信号，agent chat 之外的典型工作流无法被识别。
  3. **B-02 证据链**：`pipeline.go:22` 注释“Needs 缺省时依赖数组中的前一步（顺序），显式 [] 表示无依赖可并行”；`pipeline.go:225-237` `dependencies()` 在 `Needs != nil`（含非 nil 空切片）时直接返回 `Needs`，nil 才取前一步；`json:"needs"` 无 omitempty（`:26`）。`§5.1:144` 生成 `{"id":"s1","uses":"tool/<name>","needs":[]}` 并声称顺序依赖，语义相反：所有步骤入度 0，`Layers()`（`pipeline.go:239-270`）会将它们放同一并行层。修正应省略 `needs`（nil）或显式 `needs: ["s<prev>"]`，并定义 StepSignal→uses 归一化规则（`tool.call` name 裸名加前缀，`step.*` 的 `uses` 原样规范化，拒绝双前缀/非法形态）。
  4. **B-03 证据链**：`§5.1:144` 写“若 Steps 含 `send_email`/`write_file` 等写工具，草案 `AllowWrite` 留空由用户显式补充”；`§5.2:150-154` `ConfirmPattern` 只有 `CreateDraft→Validate→Simulate`，无 `allowWrite` 入参、无 `SaveDraft`/编辑路径、无 HTTP/UI（§1.2:33）；P2-1 `Validate` 的注入闭包调用 `s.validateAIJobDefinition(workflowToPipeline(def))`（`workflow_adapter.go:34-37`），后者对 `tool/<name>` 调 `checkToolAllowWrite`（`aijob_target.go:458-501,526-534`），`authorizeTool` 对 `NeedApproval` 且 `AllowWrite` 为空返回 `write tool ... must be listed in allowWrite`（`tool_registry.go:325-348`）；同时 `validateAIJobDefinition` 对未知工具返回 `unknown tool`（`checkToolAllowWrite` 中 `aiToolByName` 为 nil，`aijob_target.go:526-533`），而 `tool.call` 是模型可控名称、可在工具不存在时仍被发射（`aichat.go:518-527`）。`pattern` 包零内部依赖（`§1.1:24`）无法读取 server 工具注册表，硬编码 `send_email`/`write_file` 也覆盖不了动态 MCP `NeedApproval`（`aitools_mcp.go:84`）。结果：任何含写工具/未知工具的模式在 ConfirmPattern 必失败，且在 `CreateDraft` 后失败会留下孤立 draft（P2-1 无删除接口，`internal/workflow/service.go` 无 Delete）。
  5. **B-04 证据链**：`§5.1:142` 声称“不接收正文、arguments、路径、URL、邮箱、clientMsgId 或任何用户文本”，但同一句给出的白名单 `[A-Za-z0-9_./:-]` 明确允许 `/`、`.`、`:`；`https://example.com/a`、`/etc/passwd`、`/home/user/.ssh/id_rsa`、`C:/secret` 全部满足白名单；未定义最大长度；`tool.call` 的 `name` 来自模型 `call.Function.Name`（`aichat.go:524`），`runAIChatToolRound` 在真正执行工具前就发射 `tool.call`（`:518-527`），模型可产出 URL/路径形态字符串进入 `Signature.Steps`/`Pattern.Steps` 并由 `SuggestPatterns` 返回；`step.*` 的 `uses` 自带 `api/<path>` 等含 `/` 值也同样通过。脱敏不变量存在可绕过点，T3“路径不进入 Signature”无法成立（若测试只测合法工具名，则测试目的超出断言）。
  6. **非阻断要点**：`§5.2:149` 要求“列举最近 100 条 done execution”，但设计只定义了 `db.ListExecutionEvents(ctx, orgID, userID, executionID)`，未定义列举 execution 的方法/签名/SQL（`executions` 现无按 owner+status 列表方法）；`§1.1:24` 与 `§5.1:137-139` 的 `ExtractSignature`/`Cluster` 签名不一致（`now`、元数据参数），`OccurredAt` 来源与 `Key=sha256(Signature.Steps)` 的序列化未定义；`PatternSuggestion`、`internal/pattern.Definition`、`internal/profile.DomainEvent` 类型未在代码块定义；`ConfirmPattern` 的 `patternID` vs `key` 命名、无 not-found 哨兵；`Activate` 未明确目标版本存在性/owner 检查与旧 active 清理回滚；`handleAIChat` 插入点位于 `aichat.go:58` 之前，但 `orgID,userID` 当前在 `:75` 才获取且 `ctx` 是 `iris.Context`（需明确 context.Context 与 owner 获取时机），profile DB 错误当前仅 `err == nil` 分支未说明 warn；`Server.patterns` 字段类型未定义；测试 T3/T4 缺真实 `step.started/finished` 事件、写工具确认、未知工具、URL/路径拒绝等失败路径。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-226` |
| Stage | `2026-12-29_workspace-profile-patterns` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-29 |
| 文档类型 | `DESIGN_REVIEW` |
| 审查对象 | `DEL-225` Workspace Profile 与渐进式工作流固化（P2-2）详细设计 V1 |
| 前序决策 | `DEL-224` / `DEC-20261229-008` |
| 上游基线 | `BASELINE-WORKFLOW-VERSIONING-V1`（P2-1，schema 35；当前 `e2e_schema_digest.go:16-17` 70/35、`e2e_bootstrap.go:29` 35） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer，未参与 P2-2 设计或实施；仅依据只读设计/治理文档、现状源码与只读命令独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或实施授权。 |
| 本轮结论 | **FAIL**（4 项 BLOCKING：B-01~B-04；N-01~N-11 为 NON-BLOCKING） |

---

## 审查对象版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-29_workspace-profile-patterns/MANIFEST.md` | V2（登记 `DEL-224` ACCEPTED、`DEL-225` V1 SUBMITTED；`DEL-226` 未登记） |
| 详细设计（受审） | `.../design/DESIGN_PROFILE_PATTERN.md` | `DEL-225` V1（189 行） |
| 启动决策 | `.../decisions/DECISION_RECORD_PROFILE_PATTERN_DESIGN_SCOPE.md` | `DEL-224` / `DEC-20261229-008` |
| 重点核对源码 | `internal/config/config.go:346-376`、`internal/server/{aichat.go:38-130,503-553,execution_shadow.go:140-205,app.go:65-102,server.go:33-75}`、`internal/server/{aijob_target.go:458-534,workflow_adapter.go:30-43,tool_registry.go:325-348,aitools_mcp.go:84}`、`internal/events/{events.go:26-38,derive.go:24-77}`、`internal/db/{execution_events.go:29-217,e2e_schema_digest.go:16-21,e2e_bootstrap.go:29-35}`、`internal/db/migrations/000032_execution_events.up.sql`、`000033_workspace_artifacts.up.sql:17`、`internal/pipeline/pipeline.go:22-41,225-237`、`internal/workflow/service.go` | 只读 |

---

## 方法与限制

1. **只读核对**：逐段核对设计 V1 的 DDL/索引、`internal/profile`/`internal/pattern` 契约、server 适配与 `handleAIChat` 接入描述，对照上述源码确认事件类型、payload 字段、`Validate`/`AuthorizeTool` 语义、pipeline `needs` 语义、E2E 常量与迁移计数。
2. **只读命令**：`git status --short --untracked-files=all`、`git rev-parse --short HEAD`、`grep`/`sed`/`ls` 核对 `events.go` 常量、`execution_shadow.go` step payload、`tool_registry.go` 授权逻辑、迁移文件计数（当前 35 up/35 down=70 entries）；未运行测试/构建（设计尚未实施，无实现可验证），未修改任何文件。
3. **限制**：结论针对 V1 文本事实正确性、脱敏/权限安全、P2-1 衔接可执行性与验收可验证性；不验证尚未编写的实现行为。

---

## 发现清单

### B-01（BLOCKING，事实/可实现性）：`step.use` 事件不存在，`StepSignal` 映射无法覆盖真实执行事件

- **证据**：设计 `§5.1:117-120`（`StepSignal.Kind` 为 `"tool.call" | "step.use" | "assistant.message"`）、`§5.2:148-150`（映射 `tool.call`/`step.use`）。源码 `internal/events/events.go:26-38` 的事件常量只有 `execution.started`、`user.message`、`assistant.message`、`assistant.attempt`、`tool.call`、`tool.result`、`approval.request`、`approval.resolved`、`step.started`、`step.finished`、`step.skipped`、`execution.finished`——**没有 `step.use`**；步骤事件 payload 在 `internal/server/execution_shadow.go:165-170`（`step.started`: `stepId/uses/attempt/attempts`）、`:176-190`（`step.finished`: `stepId/uses/status/...`）、`:196-201`（`step.skipped`: `stepId/uses/...`）；`internal/events/derive.go:65-67` 也确认三种 step 事件为非模型可见事件。`tool.call` 只在 chat 工具轮发射（`internal/server/aichat.go:520-527`，payload `id/name/arguments`），workflow/pipeline 执行不发射 `tool.call`。
- **影响**：按 V1 文字实现，workflow 执行的步骤事件不会被提取（`step.use` 永不出现）；agent chat 之外的工作流无法产生模式建议，T4 若只造 `tool.call` 夹具会掩盖缺口，真实 workflow 识别功能不可用；“仅处理工具名/步骤类型/结构特征”的目标无法达成。
- **建议**：改为映射真实事件：`step.started`/`step.finished`（是否含 `step.skipped` 明确）payload 的 `uses`，以及 `tool.call` 的 `name`；显式定义 `StepSignal.Kind` 取值（如 `tool.call`/`step.started`/`step.finished`）、各自 `Name` 归一化（`tool.call` 裸工具名 vs `step.*` 的完整 `uses`）；在 T3/T4 中用真实 SQLite `execution_events`（`events.Service`/`db.CreateExecution`+`AppendEvent`+`FinishExecution`）分别构造 workflow 步骤事件与 chat 工具事件验证。

### B-02（BLOCKING，正确性）：`BuildDraft` 的 `needs: []` 语义与“顺序依赖，避免自动并行”相反，且 uses 归一化缺失

- **证据**：设计 `§5.1:144` 规定生成 `{"id":"s1","uses":"tool/<name>","needs":[]}` 并称“（顺序依赖，避免自动并行）”。源码 `internal/pipeline/pipeline.go:22`：“Needs 缺省时依赖数组中的前一步（顺序），显式 [] 表示无依赖可并行”；`:26` `Needs []string json:"needs"`（无 omitempty）；`:225-237` `dependencies()` 在 `Needs != nil`（含 `[]string{}`）时返回 `Needs`、nil 才返回 `dependencies[i-1].ID`；`:239-270` `Layers()` 据此分层。另 `§5.1:119,144` 的 `StepSignal.Name` 对 `tool.call` 是工具名（如 `list_tasks`），对 `step.use` 是 `uses`（如 `tool/list_tasks`，见 `execution_shadow.go:167`），`BuildDraft` 未定义归一化，直接加 `tool/` 前缀会产生 `tool/tool/list_tasks`/非法 `uses`。
- **影响**：生成的草案会按并行层执行（同层步骤并发）而非声明式顺序，可能造成依赖顺序错误/并发调用副作用；step 来源的 `uses` 双重前缀或被 `Validate` 拒绝，ConfirmPattern 失败。
- **建议**：草案步骤省略 `needs`（nil，默认依赖前一步）或显式 `needs: ["s<prev>"]`；定义 `StepSignal.Name` 归一化规则（`tool.call` 裸名 → `tool/<name>`；step `uses` 保留/校验 `pipeline.ParseUses` 后统一形式），拒绝空/非法 uses；`BuildDraft` 产出明确同构 `Definition` DTO（含 JSON tag，见 N-04）；T3 断言 `pipeline.Definition.Validate()` 通过、`Layers()` 为逐层单步（非并行），并覆盖 `tool.call` 与 `step.started` 两种信号。

### B-03（BLOCKING，流程闭环/权限语义）：写工具草案 `AllowWrite` 留空 + `ConfirmPattern` 无补充入口，P2-1 Validate 必然拒绝写工具模式

- **证据**：设计 `§5.1:144`“若 Steps 含 `send_email`/`write_file` 等写工具，草案 `AllowWrite` 留空由用户显式补充（防止过宽授权）”；`§5.2:150-154` `ConfirmPattern` 只有 `CreateDraft→Validate→Simulate`，不接收 `allowWrite`/`definition` 参数，不调用 `SaveDraft`，无编辑/HTTP/UI 路径（`§1.2:33`）。P2-1 实际链路：`internal/server/workflow_adapter.go:34-37` 的 validate 闭包调用 `s.validateAIJobDefinition(workflowToPipeline(def))`；`internal/server/aijob_target.go:458-501` 对 `tool/<name>` 调 `checkToolAllowWrite`（`:526-534`），后者调 `s.authorizeTool(*tool, toolGrant{AllowWrite: def.AllowWrite})`；`internal/server/tool_registry.go:325-348` 对 `tool.NeedApproval` 且 `allowWriteAllows(...)` 为假返回 `toolAuthDeny`（“write tool %q must be listed in allowWrite”），空 `AllowWrite` 必拒绝；`checkToolAllowWrite` 对 `aiToolByName(name)==nil` 还返回 `unknown tool %q`（`:526-530`）；MCP 工具的 `NeedApproval` 由配置动态决定（`aitools_mcp.go:84`）。`internal/pattern` 零内部依赖（`§1.1:24`）无法读取 server 工具注册表，硬编码 `send_email`/`write_file` 不能覆盖 MCP 写工具/其它 `NeedApproval` 工具。
- **影响**：任何含写工具（或未知/黑名单工具，例如模型幻造的 `tool.call` 名称）的模式经 `ConfirmPattern` 调 `Validate` 必然返回 `ErrValidationFailed`；并且失败发生在 `CreateDraft` 之后，留下不可删除的孤立 draft（P2-1 无 Delete 接口）；“由用户显式补充 AllowWrite”在 P2-2 范围内没有可执行路径，流程不闭合。即使草案构造阶段不按注册表分类，也会误判或漏判写工具。
- **建议**：给出闭合流程二选一并明确：① `ConfirmPattern` 在 server 适配层用工具注册表（`aiToolByName`/`NeedApproval`/黑名单）分类并过滤/标注建议，接收显式 `allowWrite`（或先建 draft 后经 `SaveDraft` 接受用户补充的完整 Definition，再 `Validate`/`Simulate`），校验排在 CreateDraft 前或失败可回滚；② P2-2 明确只允许**只读工具**模式固化，写工具模式在 SuggestPatterns 标注并 `ConfirmPattern` 返回明确错误（不创建 draft），后续切片再做授权编辑；同时定义未知/幻造工具、黑名单、`s.workflows` 禁用等失败路径与 T3/T4 断言。

### B-04（BLOCKING，隐私/安全不变量）：脱敏白名单允许 URL/路径/用户文本，`tool.call.name` 模型可控导致可绕过

- **证据**：设计 `§5.1:142` 声称“不接收正文、arguments、路径、URL、邮箱、clientMsgId 或任何用户文本”，但同句白名单 `[A-Za-z0-9_./:-]` 允许 `/`、`.`、`:`，未给出最大长度数值；`https://example.com/a`、`//evil/x`、`/etc/passwd`、`/home/user/.ssh/id_rsa`、`C:/secret` 均满足白名单；`step.*` 的 `uses`（`api/<path>` 等）也含 `/`；`tool.call` 的 `name` 来自模型输出 `call.Function.Name`（`internal/server/aichat.go:524`），且 `runAIChatToolRound` 在工具执行/存在性检查前即 `Emit(KindToolCall, ...)`（`:518-527`），模型可把 URL/路径形状文本作为 function name 注入事件；`ExtractSignature` 未说明拒绝规则（长度上限、前缀校验、注册表存在性校验）。
- **影响**：`Signature`/`Pattern.Steps`/`SuggestPatterns` 返回值可能包含 URL、文件路径或任意单 token 模型文本，违反设计自述的脱敏不变量与 P2-2 隐私目标；后续若草案生成/日志/UI 展示 `Steps` 会泄露敏感字符串，或生成 `tool/https://...` 等非法 uses；T3“路径不进入 Signature”若未覆盖 URL/路径形态则测试目的超出断言。
- **建议**：收紧校验并在 server 适配层（非零依赖 pattern 包）做工具目录校验：工具名使用严格白名单（如 `^[a-z][a-z0-9_]{0,63}$`，禁止 `/`、`.`、`:`），或仅接受 `aiToolByName`/注册表中已存在的工具名；步骤 `uses` 用 `pipeline.ParseUses` 校验并按受限 kind/name 重新序列化；显式最大长度（如 64/128）与空值/非法丢弃规则；`StepSignal.Kind` 只允许实际映射的 kind（去掉 `assistant.message` 或明确忽略）；补 URL、绝对/相对路径、邮箱、超长、未知工具测试断言“不进入 Signature/Pattern”。

---

### N-01（NON-BLOCKING，接口缺失）：未定义“列举最近 100 条 done execution”的 DB 方法

- **证据**：`§5.2:149` 要求“列举该用户最近 100 条 `done` execution”，但 `§4`/`§5.2`/`§6` 只定义 `db.ListExecutionEvents(ctx, orgID, userID, executionID)`（且未写返回签名）；`internal/db/execution_events.go` 现有方法只有 `GetExecution/CreateExecution/FinishExecution/ListEvents`，没有按 `org_id,user_id,status` 列举 execution 的方法；`executions` 表有 `idx_executions_owner(org_id,user_id,started_at DESC)` 与 `status` 列（`000032_execution_events.up.sql`）可支撑。
- **建议**：明确新增 `db.ListDoneExecutions(ctx, orgID, userID, limit) ([]events.Execution, error)`（或复用/扩展现有 Read 文件），定义 `status='done'`、按 `finished_at/started_at DESC`、limit 上限、owner 过滤；`ListExecutionEvents` 明确返回 `([]events.Event, error)` 及“不存在/跨 owner/非 done”返回空切片还是 `ErrExecutionNotFound`（设计文字“跳过”需落为确定语义）。

### N-02（NON-BLOCKING，契约不一致）：`ExtractSignature`/`Cluster` 签名、`OccurredAt` 来源与 `Key` 序列化未定

- **证据**：`§1.1:24`：`ExtractSignature(events []StepSignal) (Signature, error)`、`Cluster(sigs []Signature, minCount int, maxAgeDays int) []Pattern`；`§5.1:137-139`：`ExtractSignature(execID string, orgID, userID int64, occurredAt string, signals []StepSignal)`、`Cluster(sigs []Signature, minCount int, maxAgeDays int, now time.Time)`。`Signature.OccurredAt` 来源（execution `started_at`/`finished_at` 或事件 `ts`）未定；`Key = sha256(signature.Steps)` 未定义字节序列化（JSON 数组/分隔符/编码），影响跨进程/跨版本稳定性与 ConfirmPattern 重算一致性；`maxAgeDays` 比较时区/格式未定。
- **建议**：统一两组签名（建议 §5.1 版，`now` 可注入）；定义 `OccurredAt` 取 `executions.finished_at`（或 `started_at`）并统一 RFC/SQLite `datetime` 解析；定义 Key 规范化（如 `json.Marshal(steps)` 或 `strings.Join(steps, "\x00")`）并在设计/测试固定向量。

### N-03（NON-BLOCKING，类型/命名）：`PatternSuggestion`、`ConfirmPattern` 参数命名与未找到错误未定义

- **证据**：`§5.2:149` 返回 `[]PatternSuggestion{Key, Steps, Count, LastSeenAt, ExecutionIDs}`，但未定义 `PatternSuggestion` 类型（`§5.1` 只有 `Pattern`）；`§1.1:28` 参数名 `patternID`，`§5.2:150` 为 `key`（`Pattern` 无 ID 字段）；`ConfirmPattern` 重新调用 `SuggestPatterns` 未命中时返回何种错误（新建 `ErrPatternNotFound`？`ErrNotFound`？）未定义；`§5.2:155` 的 `s.profiles==nil` 对 `SuggestPatterns`/`ConfirmPattern`（不使用 profile 服务）返回 `profile.ErrDisabled` 的适用方法范围不清。
- **建议**：定义 `PatternSuggestion`（或直接复用 `Pattern`）与错误哨兵/语义；统一参数名 `key`；逐方法列出 `s.profiles`/`s.workflows`/`s.db` nil-safe 与 `ErrDisabled` 行为（含 `&Server{}` 字面量测试）。

### N-04（NON-BLOCKING，DTO 定义缺失）：`internal/pattern.BuildDraft` 返回的 `Definition` 类型/JSON tag 未定义

- **证据**：`§5.1:139` `BuildDraft(p Pattern, name string) (Definition, error)`，但 `§5.1` 代码块只定义 `StepSignal`/`Signature`/`Pattern`，没有 `Definition`/`Step` 类型或 JSON tag；`internal/pattern` 零内部依赖不能 import `pipeline`/`workflow`，server 需把它序列化为 `workflow.CreateDraft` 的 `definitionJSON`；P2-1 已踩过 `Needs` omitempty 与 tag 同构问题（`pipeline.go:26,225-231`、`workflow.go:22-37`）。
- **建议**：在设计中给出 `pattern.Definition`/`pattern.Step` 字段与 JSON tag（`name,omitempty`/`allowWrite,omitempty`/`steps`/`id`/`uses`/`needs`（无 omitempty）/`when,omitempty`/`if,omitempty`/`retry,omitempty`/`with,omitempty`）或明确由 server 转换；说明序列化位置与 canonical 校验（`workflow.CreateDraft` 会 canonicalize）及往返测试。

### N-05（NON-BLOCKING，类型/审计）：`internal/profile.DomainEvent` 未定义，profile 事件审计读取路径未说明

- **证据**：`§4:94-101` Store 接口参数使用 `DomainEvent`，但 §4 代码块未给该类型字段（`§4:109` 仅文字称“复用 `internal/workflow.DomainEvent` 形态（本包定义同构 DTO，零内部依赖）”）；`domain_events` 表有 `workflow_id TEXT NOT NULL DEFAULT ''`（`000035_domain_events.up.sql`），P2-1 `db.ListDomainEvents`/`workflow.Service.ListDomainEvents` 按 `workflow_id` 过滤（`internal/db/workflow_versioning.go` 对应读取）；profile 事件若 `workflow_id` 留空，P2-1 的 `ListDomainEvents(..., workflowID, ...)` 无法按 workflow 查询（虽可按 org/user+type 查询），设计未说明 profile 审计事件读取接口/`workflow_id` 语义。
- **建议**：补 `profile.DomainEvent` 字段定义（与 `workflow.DomainEvent` 对齐并在 `workspace_profiles.go` 映射插入 `domain_events`）；明确 `workflow_id=''`（或写入什么值）、`subject_type='workspace_profile'`、`id/occurred_at` 生成与查询方式；补 T2 断言事件可按 org/user/type 读出且同事务。

### N-06（NON-BLOCKING，Profile 状态/边界）：`Activate` 目标存在性/归属与 `Update`/`Create` 约束需明确

- **证据**：`§4:110` “`Activate` 事务内 `UPDATE ... SET active=0 WHERE org_id=? AND user_id=?` 再置目标 `active=1`，唯一部分索引兜底”；未明确目标 `id` 不存在/跨 owner 时返回 `ErrNotFound` 并回滚（若先清旧 active 后目标更新 0 行，可能成无 active 状态）；`Update(ctx,..., p Profile, evt)` 接收完整 `Profile` 但声明只改描述/网关/清单，未说明 SQL 不写 `active`/`org_id`/`user_id`/`created_by`；`Create/Update` 对 `ToolNames/MCPServers/AllowWrite` 的 JSON 数组校验、长度上限与 `ErrInvalidProfile`、`UNIQUE(org_id,user_id,name)` 冲突映射 `ErrNameExists` 未规定。
- **建议**：明确 `Activate` 在事务内先校验目标同 owner 存在否则返回 `ErrNotFound` 并回滚；`Update` SQL 仅更新 `name/description/default_gateway/*_json/updated_at`（禁止改 `active`/owner）；补 Create/Update JSON 校验与唯一约束错误映射；T2 覆盖目标不存在/跨 owner/并发激活/重复名。

### N-07（NON-BLOCKING，接入细节）：`handleAIChat` 插入位置的 owner/context 与错误/审计细节

- **证据**：设计 `§5.2:156` 在 `gw, ok := s.cfg.AI.Chat.Gateway(req.Gateway)` 之前接入，但 `internal/server/aichat.go:58` 处尚未执行 `orgID, userID := currentOrgID(ctx), currentUserID(ctx)`（`:75`），且 handler 参数 `ctx` 是 `iris.Context`（`:38`），而 `s.profiles.Active(ctx, orgID, userID)` 需要 `context.Context`（现有 DB 调用用 `runCtx` `:71-81`）；设计只写 `err == nil` 分支，对 `ErrNotFound` 之外的 DB 错误是否 warn 未定；`req.Gateway` 被改写后 `s.auditAIChat(..., req.Gateway, ...)`（`:104`）记录的是 profile 网关（需明确是否为预期）；`s.cfg.AI.Chat.Gateway(p.DefaultGateway)` 可用性校验通过后还会再次 `Gateway(req.Gateway)`（`:58`）。
- **建议**：明确在 handler 顶部获取 `orgID,userID` 并传 `context.Context`（如 `ctx.Request().Context()`/已有 `runCtx` 前移），DB 非 `ErrNotFound` 错误 `slog.Warn` 并回退；明确审计字段记录实际生效网关；T5 用 handler 级/抽取纯函数测试显式网关、无 profile、profile 网关不可用回退。

### N-08（NON-BLOCKING，字段/错误语义）：`Server.patterns` 与 disabled 错误归属不清

- **证据**：`§1.1:27` 写“`Server.patterns` 只读诊断入口 `SuggestPatterns`”，但 `§5.2` 未定义 `patterns` 字段/类型（`server.go:34-75` 现有字段也无）；`§5.2:155` 同时提到 `s.profiles == nil` 或 `s.workflows == nil` 返回 `profile.ErrDisabled`/`workflow.ErrDisabled`，但 `SuggestPatterns` 既不使用 profile 也不使用 workflow 服务（仅 DB + pattern 纯函数），`ConfirmPattern` 才使用 `s.workflows`；`&Server{}` 字面量的 nil-safe 行为未逐方法说明。
- **建议**：删除 `Server.patterns` 或定义实际字段/服务；逐方法列 `s.db==nil`/`s.profiles==nil`/`s.workflows==nil` 的返回值与测试。

### N-09（NON-BLOCKING，失败原子性）：`ConfirmPattern` 在 CreateDraft 后 Validate 失败会遗留孤立 draft

- **证据**：`§5.2:150-154` 顺序为 `CreateDraft→Validate→Simulate`；`internal/workflow/service.go` 的 `CreateDraft` 无删除/回滚接口，`Validate` 可能因定义校验失败返回 `ErrValidationFailed`（如 B-02/B-03 场景、未知/黑名单工具），设计未规定失败后是否保留 draft、是否返回 draft ID 或预先校验 `BuildDraft` 结果的 `pipeline.Definition.Validate()`。
- **建议**：在调用 `CreateDraft` 前先做纯校验/工具过滤，或明确失败语义（返回 error 且保留 draft 需可清理/重试）；说明 `Validate` warnings、`Simulate.Errors`、`ErrChecksumMismatch` 等错误如何向调用方呈现，以及绝不调用 `Publish` 的断言。

### N-10（NON-BLOCKING，数据边界）：`ListExecutionEvents` 返回原始事件 payload 时的最小化处理

- **证据**：`§5.2:148` 写 `db.ListExecutionEvents` 返回 `[]events.Event`（含 `assistant.message` 正文、`tool.call.arguments`、`step.finished.output` 等敏感/大字段，见 `aichat.go:511-526`、`execution_shadow.go:176-190`）；`§5.2:149` 只在映射阶段取 `tool.call`/`step.use`，未要求丢弃其他 kind 与日志不输出原始 payload；`§5.1:118` `StepSignal.Kind` 注释含 `assistant.message` 但与 §5.1:142 接受规则矛盾。
- **建议**：明确 `ListExecutionEvents` 只作内部读取、server 映射前按 kind 严格过滤、解析失败丢弃且不记录 payload；移除/明确 `assistant.message` kind 的处理；T3/T4 断言 Signature/Pattern 不包含正文/arguments/路径/邮箱/URL。

### N-11（NON-BLOCKING，测试设计缺口/目的超出断言风险）

- **证据**：`§7:167-174`：T3 声称验证“脱敏不变量（正文/arguments/路径不进入 Signature）”，但按 §5.1:142 当前白名单路径/URL 会进入（B-04，测试目的超出断言或测试本身失败）；T4 未明确用真实 `step.started`/`step.finished` 事件造 workflow 信号（B-01）、未覆盖写工具/未知工具 `ConfirmPattern` 失败与 AllowWrite 流程（B-03）、未列出 `ListExecutionEvents` 跨 owner/非 done 过滤断言；T4“重算 Key 防绕过脱敏”在 `ConfirmPattern(ctx,orgID,userID,key,name)` 不接收 Steps 的接口下无法直接构造“调用方传入 Steps”，需定义具体测试输入（伪造/过期 key、篡改 key 等）；T2 未列 `Activate` 目标不存在/跨 owner/重复名/JSON 非法断言；T5 需明确 handler 级测试入口（见 N-07）。T1 计数（72/36/36）正确、可执行。
- **建议**：按 B-01~B-04 修订补 T3/T4 失败路径与真实事件夹具，明确 T4“防绕过”具体测试断言，避免测试目的超出实际断言；T2/T5 补上述边界。

---

## 结论与是否可进入实施

- **整体结论**：**FAIL**。4 项 BLOCKING：
  1. **B-01** `step.use` 事件不存在（`events.go:26-38`；真实为 `step.started`/`step.finished`/`step.skipped`，payload 含 `uses`，`execution_shadow.go:165-201`），`tool.call` 仅 chat 路径发射（`aichat.go:522-526`），当前映射不可执行；
  2. **B-02** `BuildDraft` 的 `needs: []` 表示无依赖并行（`pipeline.go:22,225-237`），与设计“顺序依赖，避免自动并行”相反；且 `tool.call` 裸名与 step `uses` 归一化/前缀规则缺失；
  3. **B-03** 写工具草案 `AllowWrite` 留空 + `ConfirmPattern` 无补充/编辑入口，P2-1 `Validate` 对 `NeedApproval` 写工具必然拒绝（`workflow_adapter.go:34-37`、`aijob_target.go:458-534`、`tool_registry.go:325-348`），且 `pattern` 零依赖无法读取动态 MCP 写工具注册表（`aitools_mcp.go:84`），流程不闭合且会遗留 draft；
  4. **B-04** 脱敏白名单 `[A-Za-z0-9_./:-]`（`§5.1:142`）允许 URL/路径/单 token 文本，`tool.call.name` 模型可控且在工具校验前发射（`aichat.go:518-527`），无长度上限/注册表校验，脱敏不变量可绕过。
  另 N-01~N-11 为 NON-BLOCKING（列举 execution 的 DB 方法缺失、签名/Key 序列化、类型/字段缺失、Profile 边界、`handleAIChat` 接入细节、测试缺口等）。
- **是否可进入实施**：**否（当前不可进入实施授权）**。需 Designer 修订 V2 关闭 B-01~B-04、明确 N-01~N-11，再提交第 2 轮独立设计审查；**本审查结论不代表用户批准、验收或实施/提交授权**。
- **声明**：本次仅静态审查与只读命令（`git status`/`git rev-parse`/`grep`/`sed`/`ls`；设计未实施，无测试/构建可运行），未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件 `DESIGN_REVIEW_PROFILE_PATTERN.md`（`DEL-226`）。Manifest 中 `DEL-226` 的登记与版本号由 Maintainer 后续按治理流程更新。
