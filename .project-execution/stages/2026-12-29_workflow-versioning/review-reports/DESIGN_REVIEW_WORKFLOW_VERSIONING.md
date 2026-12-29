# 工作流版本化底座（P2-1）详细设计 V1 独立设计审查报告

## 首屏摘要（面向人）

- **一句话结论**：**FAIL**。设计方向（3 张表 + `internal/workflow` 服务 + 旧 `jobs.target_json` 兼容）正确，DDL 基本符合迁移约定（无 BEGIN/COMMIT/IF NOT EXISTS、down 顺序/外键/append-only 约定清楚），`ValidateFunc` 通过 server 适配层注入不会形成 import 环；但存在 **5 项 BLOCKING**：**B-01** E2E schema 条目数算错（`66→72` 应为 `66+4=70`）；**B-02** 现有 `parseAIJobTarget`/`buildAIJobDefinition` 的 `Definition == nil` 守卫未被设计修改，`type:"pipeline" + workflowVersionId`（无内联 definition）在 parse 阶段就会失败，版本引用分支不可达；**B-03** 版本/工作流状态机不自洽（`workflow_versions.status` 枚举/默认 `validated` 与 `draft` 说法冲突、Validate/Publish 校验通过状态无持久化、发布后无法新建草稿版本、候选状态/回滚语义需固定）；**B-04** `Store` 接口无法实现设计声称的“创建/保存草稿 + 生命周期事件”事务原子性（`CreateWorkflow` 无版本/事件、`UpdateDraft` 无事件参数、`AppendDomainEvent` 独立调用），且 `workflow.validated`/`workflow.simulated` 生命周期事件没有明确写入路径；**B-05** `workflow.Definition`/`Step` DTO 代码块没有 `json` tag、与 `pipeline.Definition`/`Step` 严格同构声明冲突，checksum 的规范化/计算/校验位置与错误行为未定义（`ErrChecksumMismatch` 无落点），T4 篡改 checksum 用例不可执行。另有 N-01~N-06（`validateAIJobDefinition`/`definitionWarnings` 依赖与 AllowWrite 权威语义、`Server.workflows` 类型/ nil-safe、`current_version_id` 无 FK 的应用层校验、`domain_events` 仅应用层 append-only、测试覆盖缺口等）。当前不可进入实施授权。
- **当前状态**：`DEL-212` 独立设计审查完成（仅静态只读核对；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；`DEL-211` V1 待修订。
- **用户需要做什么**：要求 Designer 修订 V2 关闭 B-01~B-05，并明确 N-01~N-06；重点修正 E2E 计数、`aiJobTarget.validate`/`buildAIJobDefinition` 版本分支守卫、状态机/事件事务契约、DTO JSON tag/checksum 规则，再提交第 2 轮设计复审。
- **关键要点**：
  1. **B-01**：设计 `§6:211` 写 `ExpectedMigrationSchemaEntries 66→72`，但 `migrationSchemaDigest` 的 entries 是 `migrations/*.sql` 全部文件（up+down，`internal/db/e2e_schema_digest.go:16-17` 当前 `Entries=66`、`UpFiles=33`）；新增 `000034`/`000035` 两对文件增加 4 项，应为 **70**（`UpFiles=35`、`FinalVersion=35` 正确）。按 V1 实施 digest/E2E 必然失败。
  2. **B-02**：`aiJobTarget.validate()` 的 `pipeline` 分支要求 `t.Definition != nil`（`internal/server/aijob_target.go:110-113`），`parseAIJobTarget` 末尾调用 `t.validate()`（`:93`）；`buildAIJobDefinition` 又以 `t.Type != pipeline || t.Definition == nil` 拒绝（`:137-144`）。设计 `§5:200-204` 只在 `parseAIJobTarget` 之后增加 `WorkflowVersionID` 分支，未修改 `validate()`/`buildAIJobDefinition` 守卫；因此只有 `type:"pipeline"` + `workflowVersionId`（无内联 definition）在进入版本分支前已报错，`workflowVersionId` 引用不可用。
  3. **B-03**：`workflow_versions.status` DDL 默认 `'validated'`、枚举 `validated|published|superseded`（`§3.1:76`），但 `§4.2:185` 说 `current_version_id` 指向新草稿版本且 `status='draft'`、`§4.2:187` 说可从 `validated`/`draft` 版本发布；版本没有 `draft` 状态，`workflow_definitions.status` 才有 `draft`。`Validate` 不更新任何状态/记录，版本默认 `validated` 导致“未验证也可发布”；`SaveDraft` 仅 `draft` 定义可写，`Publish` 把定义置 `published` 后没有创建新草稿版本/恢复 `draft` 的路径，历史 draft 版本也无从选择；`Publish` 对 `validated/draft` 版本“校验通过状态”的判定与 `Validate`/`ValidateFunc` 的关联未定义。`Rollback` 到 `superseded` 明确用“历史标记”解释（`§4.2:188`），但需把 `current_version_id` 权威性、版本 `Status` 枚举与 Store 校验写成不变量并补测试。
  4. **B-04**：`Store` 接口（`§4.2:155-166`）的 `CreateWorkflow(ctx,wf)` 只创建定义、无初始版本/事件；`UpdateDraft(...,definitionJSON,checksum,createdBy)` 无 `DomainEvent` 参数；`AppendDomainEvent` 是独立调用。设计 `§1.1:28`/`§4.2:159,185` 要求 Store 在事务内分配版本/校验 checksum/写生命周期 `domain_events`，但无法把创建/保存版本与事件放进同一事务（`CreateDraft` 也可能变成 `CreateWorkflow`+`UpdateDraft` 两个事务，失败留空定义）。另外 DDL 定义 `workflow.validated`/`workflow.simulated`（`§3.2:97`），但 `§4.2:186` 的 Validate/Simulate 没有写事件，`§4.2:185` 反而把 `workflow.created|workflow.validated` 写在 `SaveDraft` 下，事件矩阵不完整/语义错误；`domain_events` 仅靠 Store 不提供 UPDATE/DELETE 维持 append-only，DDL 无触发器/约束（可作为 N-05，但需声明应用层约束或加 trigger）。
  5. **B-05**：`§4.1:131-132` 的 `workflow.Definition`/`Step` 代码块没有 `json` tag（仅 `ID, Uses, When, If string; Needs []string; ...`），而 `§4.1:150` 要求 JSON 字段与 `pipeline.Definition`/`Step` 严格同构（`internal/pipeline/pipeline.go:23-42` 使用 `json:"name,omitempty"`/`json:"allowWrite,omitempty"`/`json:"steps"`/`json:"id"`/`json:"uses"`/`json:"needs,omitempty"`/`json:"when,omitempty"`/`json:"if,omitempty"`/`json:"retry,omitempty"`/`json:"with,omitempty"`）；按代码块实现会 Marshal 出 `Name/AllowWrite/Steps`/`ID/Uses/...` 且包含零值字段，破坏 `definition_json` 规范/checksum/与 `pipeline.Definition` 的往返。同时 `checksum=sha256(definition_json)`（`§3.1:75`）没有规定 canonical JSON 规则、由 Service 还是 Store 计算/验证、`UpdateDraft` 是否校验 `checksum == sha256(definitionJSON)`、`GetVersion`/`Validate`/`Simulate`/`Publish`/`buildAIJobDefinition` 哪里触发 `ErrChecksumMismatch`；T4“篡改 checksum 拒绝”没有可执行契约。
- **N-01（`validateAIJobDefinition`/`definitionWarnings` 复用）**：可通过 server 适配层闭包注入，`internal/workflow` 零内部依赖、不 import `pipeline`/server，**不会产生 import 环**；但 `validateAIJobDefinition` 是 `*Server` 方法，依赖 `s.aiToolByName`/`expandToolAliases`/`checkToolAllowWrite`（`aijob_target.go:436-513`），`definitionWarnings` 依赖 server 包 `pipelineFileTools`（`aijob_lint.go:34-40`），`Simulate` 并非纯静态定义校验且无显式 context/owner/DB 校验。更关键：`validateAIJobDefinition` 按 `def.AllowWrite` 校验写工具，而版本解析后执行会 `def.AllowWrite = job.AllowWrite`（`aijob_target.go:153-154`），`execAIJob` 再校验（`aijob_exec.go:77-85`）；`Validate`/`Simulate`/`Publish` 用版本自身 `AllowWrite`，可能与 job 级权威授权不一致（版本空 AllowWrite 的写步骤可能无法发布，或版本宽 AllowWrite 与 job 窄授权产生不同告警/校验）。需明确版本 `AllowWrite` 要求、Simulate 是否接受 job AllowWrite 上下文及运行时工具目录依赖。
- **N-02（`Server.workflows` 类型/ nil-safe）**：`§1.1:29` 写 `Server.workflows workflow.Service`（值），`§5:195` 写 `*workflow.Service`；现有服务字段均为指针（`server.go:43-55`）；`§4.2:191` 仅说 `Server.workflows==nil` 时版本解析分支不触发，但若 target 带 `workflowVersionId` 且 `workflows==nil`，应返回明确 `ErrDisabled`/错误而非回退/忽略，需定义并测试。
- **N-03（`current_version_id` 无 FK）**：`workflow_definitions.current_version_id` 无外键（`§3.1:61`）可避免与 `workflow_versions.definition_id` 的循环外键并简化插入，属于合理取舍；但 Store/Service 必须显式校验 `current_version_id` 指向同一 `definition_id` 已存在版本，并在 Publish/Rollback/SaveDraft 中检查目标版本归属/状态；设计只在 Rollback 文字声明“同一 definition_id”，应写入所有 Store 不变量与测试（N/B 交叉 B-03）。
- **N-04（domain_events append-only / 生命周期）**：`§3.2:110` 仅靠 Store 无 UPDATE/DELETE 方法声明 append-only，DDL 无 SQLite trigger/权限约束，直接 DB 连接或未来 Store 方法可改写；如可接受为应用层约定应明确，或加 `BEFORE UPDATE/DELETE` trigger（需评估迁移/回滚）。（生命周期事件写入路径缺失见 B-04。）
- **N-05（测试覆盖/验证）**：T1~T6 存在关键缺口：T2 未列发布事务中“事件写入失败回滚/旧版本 superseded/current_version_id 同步”的原子性断言、checksum 篡改拒绝；T3 未列 `Publish` 未验证版本拒绝、`Rollback` 目标 draft/跨 definition、发布后新建草稿、`Validate` 返回 `[]string` 的语义断言；T4 未列 `parseAIJobTarget` 仅 `workflowVersionId` 路径及 `workflowVersionId` 与 inline `definition` 同时存在时的优先级；`domain_events` 生命周期事件类型/字段断言缺失；T6 需补 schema 入口 70/35；另 `Validate` 返回 `[]string,error` 的 `[]string` 是 warnings 还是 errors 未定义。
- **N-06（文件/治理细节）**：`e2e_bootstrap.go` 顶部注释“31 个 up 迁移”将过期；`§5:219` `config.yaml（可选无）` 与设计其余未说明是否需要配置项；`Server.workflows` 装配位置/字段命名需与现有 `execEvents`/`workspaces` 风格一致；`workflow.Store` 方法 `GetWorkflow/ListWorkflows/...` 的完整签名在 `§4.2:180` 仅省略号，Service API 需补全。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-212` |
| Stage | `2026-12-29_workflow-versioning` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-29 |
| 文档类型 | `DESIGN_REVIEW` |
| 审查对象 | `DEL-211` 工作流版本化底座（P2-1）详细设计 V1 |
| 前序决策 | `DEL-210` / `DEC-20261229-004` |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer，未参与 P2-1 设计或实施；仅依据只读设计/治理文档、现状源码与只读命令独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或实施授权。 |
| 本轮结论 | **FAIL**（5 项 BLOCKING：B-01~B-05；N-01~N-06 为 NON-BLOCKING） |

---

## 审查对象版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-29_workflow-versioning/MANIFEST.md` | V1（`DEL-211` SUBMITTED；`DEL-212` 未登记） |
| 详细设计（受审） | `/data/workspace/workbench/.project-execution/stages/2026-12-29_workflow-versioning/design/DESIGN_WORKFLOW_VERSIONING.md` | `DEL-211` V1（244 行） |
| 启动决策 | `.../decisions/DECISION_RECORD_WORKFLOW_VERSIONING_DESIGN_SCOPE.md` | `DEL-210` / `DEC-20261229-004` |
| 上游架构/基线 | `DEL-102` P2 路线与已部署 P1（S4/S5-1/S5-2/S5-3）基线 | 只读 |
| 源码基线 | git `HEAD` = `3a7f75a`；工作区仅既有治理/其他阶段文档未跟踪，无源码修改 | 只读 |
| 重点核对源码 | `internal/pipeline/pipeline.go`、`internal/server/{aijob_target.go,aijob_lint.go,aijob_exec.go,aijob_trigger.go,app.go,server.go}`、`internal/db/{e2e_schema_digest.go,e2e_bootstrap.go,migration_baseline_test.go,migrate.go,db.go}`、既有迁移 `000032/000033`、`internal/core`/`internal/capability` 接口 | 只读 |

---

## 方法与限制

1. **静态只读核对**：对照 V1 `§1~§9` 与当前 `pipeline.Definition`/`aiJobTarget`/`validateAIJobDefinition`/`definitionWarnings`/`get`/执行链路、E2E schema 摘要常量/文件计数、SQLite 迁移约定逐项核对。
2. **只读命令**：`git status --short --untracked-files=all`、`git rev-parse --short HEAD`、`ls`、`sed`、`grep`；未运行测试/构建（设计未实施，无实现可验证），未修改任何文件。
3. **限制**：设计尚未实施；结论针对 V1 文本的可实现性、兼容/权限语义与验收可验证性，不验证未来运行行为。

---

## 发现清单

（证据与建议见首屏关键要点，按编号汇总如下。）

### B-01（BLOCKING，证据/可验证性）：E2E schema 条目数 `66→72` 计算错误，应为 70

- **证据**：设计 `§6:211`；`internal/db/e2e_schema_digest.go:16-17` 当前 `ExpectedMigrationSchemaEntries=66`、`ExpectedMigrationSchemaUpFiles=33`；`migrationSchemaDigest` 统计 `fs.ReadDir("migrations")` 的**所有** `.up.sql`/`.down.sql` 文件（`e2e_schema_digest.go:126-151`），当前 33 对=66；新增 `000034`/`000035` 两对（4 个文件）后应为 **70**，不是 72。`UpFiles=35`、`E2EMigrationsFinalVersion=35` 正确。
- **影响**：按 V1 更新 `ExpectedMigrationSchemaEntries=72` 后 `MigrationSchemaSHA256`/`TestMigrationSchemaDigest_*`/`TestOpenE2EFreshBootstrap*` 必然报 entries 70 vs 72，迁移/E2E 验收失败。
- **建议**：改为 `ExpectedMigrationSchemaEntries=70`；复核 `ExpectedMigrationSchemaBytes/SHA256/ManifestSHA256/ConfusableSchemaHexTextSHA256` 按实际文件重算；T1 明确断言 entries=70、up=35、final version=35、schema 摘要。

### B-02（BLOCKING，正确性/兼容）：`parseAIJobTarget`/`buildAIJobDefinition` 旧 `Definition == nil` 守卫使 `workflowVersionId` 引用分支不可达

- **证据**：设计 `§5:200-204` 说“先按现逻辑 `parseAIJobTarget(job.AIJob)`；若 `t.WorkflowVersionID != ""` 从版本读取；否则内联”，但当前：
  - `parseAIJobTarget` 末尾 `return t, t.validate()`（`aijob_target.go:93`）；`validate()` 对 `aiJobTypePipeline` 要求 `if t.Definition == nil { return fmt.Errorf("pipeline target requires definition") }`（`:110-113`）。
  - `buildAIJobDefinition` 还有 `if t.Type != aiJobTypePipeline || t.Definition == nil { return ... expected pipeline }`（`:137-144`）。
  一个 `target_json` 为 `{"type":"pipeline","workflowVersionId":"..."}`（无内联 `definition`）在 `parseAIJobTarget` 已失败，`buildAIJobDefinition` 的版本分支永远到不了；设计未说明修改 `aiJobTarget.validate()` 或 `buildAIJobDefinition` 守卫，也未定义 `workflowVersionId` 与 inline `definition` 同时存在/都为空时的优先级与错误。
- **影响**：核心新能力（job 引用已发布工作流版本）无法执行；T4 无法通过；可能误改为绕过 `validate()` 导致旧 inline 行为/错误文案回归。
- **建议**：修改 `aiJobTarget.validate()`：`pipeline` 类型要求 `Definition != nil || WorkflowVersionID != ""`（两者均有定义优先级：建议 reference 优先或明确拒绝冲突）；`buildAIJobDefinition` 先接受 pipeline + 有 `WorkflowVersionID` 或 `Definition`，再按设计分支；补充 `WorkflowVersionID` 仅 reference、空白/格式非法、`s.workflows==nil`、inline 共存、旧 inline 回归测试。

### B-03（BLOCKING，状态机/语义）：draft/validated/published/superseded 状态机不自洽，发布后无新增草稿版本路径

- **证据**：设计 `§3.1:76` `workflow_versions.status DEFAULT 'validated'`（枚举 `validated|published|superseded`）与 `§4.2:185` “current_version_id 指向新草稿版本，`status='draft'`”、`§4.2:187` “仅允许从 `validated`/`draft` 版本的校验通过状态发布”冲突（version 无 `draft`；`draft` 属于 `workflow_definitions.status`）；`Validate`（`§4.2:186`）只读校验、不更新状态/不记录“校验通过”；`Publish` 允许 `validated` 版本（DDL 默认即 validated）发布但未明确是否重新调用 `ValidateFunc`/校验通过标志；`SaveDraft` 仅限 `draft` 定义，`Publish` 置 `workflow_definitions.status='published'` 后无 API 把定义恢复为 `draft`/新增草稿版本，已存在但未发布的其它 draft 版本也无法被选择/发布；`Rollback` 到 `superseded` 用历史标记解释（`§4.2:188`），需固定 `current_version_id` 为权威、`Version.Status` 枚举含义及校验不变量。
- **影响**：无法明确“哪些版本可发布/何时算校验通过/发布后如何迭代新版本”；可能出现未验证版本直接发布、旧草稿版本成孤儿、回滚语义与状态展示混乱；T3 状态机断言不可执行。
- **建议**：给出明确状态转换表（definition status × version status × 操作）、定义版本 `validated` 状态如何产生（Validate 写 `validated_at`/status 或 Publish 强制校验）、允许发布前从 draft 定义创建/切换版本、发布后新草稿/新版本流程（新增 `CreateVersion`/编辑已发布定义的规则或明确 P2-1 只允许发布前多草稿并声明限制）；固定 Rollback 后 `current_version_id` 指向 superseded 的约束和测试（发布未验证、rollback draft、跨 definition、发布后新版本、rollback 当前 superseded）。

### B-04（BLOCKING，事务/生命周期）：`Store` 接口无法保证 Create/SaveDraft 与 `domain_events` 原子性，生命周期事件矩阵不完整

- **证据**：
  - 设计 `§1.1:28` 要求 `*db.DB` 实现 Store“事务内版本号分配、checksum、不可变约束、生命周期 `domain_events` 写入”；`§4.2:159` `UpdateDraft(... definitionJSON, checksum string, createdBy int64) (Version, error)` 无 `DomainEvent` 参数，`§4.2:164` `AppendDomainEvent` 独立；`§4.2:156` `CreateWorkflow(ctx,wf) error` 不创建初始版本/事件，`Service.CreateDraft`（`:174`）需创建 workflow+首版本+事件但无原子 Store 方法；独立调用 `AppendDomainEvent` 失败/崩溃会导致版本存在而事件缺失或先事件后版本失败的半状态。
  - DDL `§3.2:97` 列出事件 `workflow.created|workflow.validated|workflow.simulated|workflow.published|workflow.rolled_back`；设计 `§4.2:185` 把 `workflow.created|workflow.validated` 写在 `SaveDraft` 下，`§4.2:186` 的 `Validate`/`Simulate` 无任何事件写入说明，`§4.2:187/188` 仅 Publish/Rollback 事件；`workflow.validated`/`workflow.simulated` 生命周期事件无明确产生时机/Store 事务，事件 `subject_type/subject_id/payload/actor/causation_id` 取值未定义；`domain_events` 仅靠 Store 不提供 UPDATE/DELETE 维持 append-only，DDL 无触发器（见 N-04）。
- **影响**：生命周期事件不完整/可能与版本状态不一致；审计/后续 P2-2 消费的证据不可靠；Store 实现无法同时满足设计声明的原子性。
- **建议**：在 Store 接口增加原子操作（如 `CreateWorkflowWithVersion(..., event)`/`UpdateDraft(..., event)` 或 Store 内部按 Service 明确规则构造事件并在同一事务写入）；列出每个生命周期事件 matrix（操作、type、subject_type/id、payload、actor、causation_id、发生时机），明确 Validate/Simulate 是否写 `workflow.validated`/`workflow.simulated`（以及模拟是否算事件）；明确 `domain_events` append-only 是否仅应用层约定或加 SQLite trigger；补 T2/T3 事务回滚与事件断言。

### B-05（BLOCKING，序列化/完整性）：`workflow.Definition`/`Step` DTO 无 JSON tag，checksum 规范化/计算/验证未定义

- **证据**：设计 `§4.1:131-132` 代码块 `Definition{ Name string; AllowWrite []string; Steps []Step }`、`Step{ ID, Uses, When, If string; Needs []string; Retry int; With map[string]any }` 无 `json` tag/`omitempty`；`§4.1:150` 声称 DTO JSON 字段与 `pipeline.Definition`/`Step` 严格同构（`internal/pipeline/pipeline.go:23-42` 均为小写 tag + `omitempty`）。按代码块实现 `json.Marshal(workflow.Definition)` 产生 `Name/AllowWrite/Steps`、`ID/Uses/...` 且输出零值字段，`definition_json` 与 `pipeline.Definition` 规范不一致、`buildAIJobDefinition` 往返/checksum 基准不稳定。另 `§3.1:75` `checksum=sha256(definition_json)` 未规定规范化字节（谁 Marshal、字段 tag/omitempty、map/数字、是否保留原输入）；`§4.2:159` `UpdateDraft` 直接接受 `definitionJSON,checksum` 未声明校验一致性；`§4.2:186`/`§5:202` 只说“校验 checksum”，未定义在 `GetVersion`/`Validate`/`Simulate`/`Publish`/`buildAIJobDefinition` 何处比对 `sha256(definition_json)==Version.Checksum`、不一致返回 `ErrChecksumMismatch` 还是覆盖；T4 篡改 checksum 拒绝无可执行规则。
- **影响**：版本 `definition_json` 规范/兼容不可保证，checksum 完整性和不可变性约束可被绕过或误报；保存合法定义可能反序列化为空/零值（Tag 大小写虽可能被 Go JSON 大小写不敏感匹配，但 `omitempty`/规范字节/checksum 仍不一致）；T4 验收不可验证。
- **建议**：在 DTO 上明确 `json:"name,omitempty"`/`"allowWrite,omitempty"`/`"steps"`/`"id"`/`"uses"`/`"needs,omitempty"`/`"when,omitempty"`/`"if,omitempty"`/`"retry,omitempty"`/`"with,omitempty"` 或统一经 `pipeline.Definition` canonical 转换；定义 canonical JSON（建议 `json.Marshal` 规范化 DTO/pipeline，再 `sha256` 小写 hex）；规定 Service/Store 写入时计算并由 Store 校验 `checksum == sha256(definitionJSON)`，读取/Validate/Simulate/Publish/版本引用时重新校验 `definition_json` 与 checksum，篡改返回 `ErrChecksumMismatch`；补 T1/T2/T4 夹具（tag 往返、篡改 json/checksum、重复发布）。

### N-01（NON-BLOCKING，建议澄清）：`validateAIJobDefinition`/`definitionWarnings` 注入可行、无 import 环，但存在 server 工具目录依赖与 `AllowWrite` 权威语义冲突

- **证据**：`internal/workflow` 只定义 `ValidateFunc func(Definition) error`/`WarnFunc func(Definition) []string`，server 侧转换后调用；不 import `pipeline`/`db`/server，无 import 环。`validateAIJobDefinition` 是 `*Server` 方法（`aijob_target.go:436-513`），依赖 `s.aiToolByName`/`expandToolAliases`/`checkToolAllowWrite` 与 `s` 工具目录；`definitionWarnings` 使用 `pipelineFileTools`（`aijob_lint.go:34-40`）；两者无 DB/owner 校验但依赖 server 运行期工具表/MCP 配置，`Simulate` 的“静态”结论随工具目录变化。更关键：`validateAIJobDefinition` 按 `def.AllowWrite` 校验写工具，而版本引用执行时 `buildAIJobDefinition` 将 `def.AllowWrite = job.AllowWrite`（`aijob_target.go:153-154`），`execAIJob` 再校验（`aijob_exec.go:77-85`）；`Validate`/`Simulate`/`Publish` 用版本 definition 自身 `AllowWrite`，与 job 级权威授权可能不同（version 空 AllowWrite 的写步骤无法发布/模拟通过，或 version 宽授权与 job 窄授权告警/校验不一致）。
- **建议**：明确版本 definition 的 `AllowWrite` 是否必须自包含（若 job.AllowWrite 权威，Simulate/Validate 是否需要接收 job 上下文或使用空/子集规则）；说明 Simulate 依赖 `Server` 工具目录的边界与 fake 注入；无需改 import 结构。

### N-02（NON-BLOCKING，文档/类型）：`Server.workflows` 字段类型写法冲突、nil-safe 语义未定义

- **证据**：`§1.1:29` `Server.workflows workflow.Service`（值）vs `§5:195` `*workflow.Service`；现有 `Server` 服务字段为指针（`server.go:43-55`）；`§4.2:191` 说 `Server.workflows==nil` 时 job 版本解析分支不触发，但 target 带 `workflowVersionId` 时 nil 应返回明确错误还是回退未定义。
- **建议**：统一为 `*workflow.Service`；定义 `s.workflows == nil || !Enabled()` 且 `workflowVersionId` 非空时返回错误（如 `workflow.ErrDisabled`），并加 `&Server{}` 用例。

### N-03（NON-BLOCKING，schema/约束）：`current_version_id` 无 FK 可接受但需 Store 显式归属校验

- **证据**：`§3.1:61` `current_version_id TEXT NOT NULL DEFAULT ''` 无 FK，避免与 `workflow_versions.definition_id` 的循环外键/插入顺序问题；`workflow_versions.definition_id` 有 `ON DELETE CASCADE`（`:81`），`db.go:148` 连接开启 `_foreign_keys=on`，down 顺序先子后父正确；但无 FK 表示 DB 不保证 current_version_id 指向同 definition 的版本。
- **建议**：在 Store 的 `Publish`/`Rollback`/`SaveDraft` 事务中强制校验 `version.definition_id == workflow.id` 且目标存在/状态合法；`current_version_id` 作为唯一权威当前指针写入不变量并加跨 definition 测试；无需为无 FK 单独改 DDL。

### N-04（NON-BLOCKING，append-only 强度）：`domain_events` 仅应用层 append-only

- **证据**：`§3.2:110` 声明无 UPDATE/DELETE 路径，Store 接口无更新/删除方法；DDL `§3.2:91-108` 无 SQLite `BEFORE UPDATE/DELETE` trigger/权限约束，直接 SQL/未来代码仍可改写。
- **建议**：若仅应用层约定请在设计中明示；若要求数据库级 append-only，评估加 trigger（并纳入 down/E2E schema 摘要）。（生命周期事件矩阵缺失见 B-04。）

### N-05（NON-BLOCKING，测试设计）：T1~T6 关键失败路径/断言缺口

- **证据**：设计 `§7:224-229`：T2 未列 Publish/Rollback 事件与状态更新事务失败回滚、篡改 `definition_json`/checksum、并发版本号分配；T3 未列发布未验证版本拒绝、Rollback 到 draft/跨 definition、发布后新建草稿、`Validate` 返回 `[]string` 语义（warnings vs errors）；T4 未列仅 `workflowVersionId` 无 definition、versionId+inline 冲突、`s.workflows==nil`、checksum 校验；T5 fake Store/Validate/Warn 可行但未列 `enabled=false`/store nil；T6 schema 断言应顺手检查 70/35；此外 `Validate` 返回 `[]string,error` 的 `[]string` 未定义。
- **建议**：按上述 B-01~B-05 补齐可执行断言与失败路径，确保“测试目的不超出断言”。

### N-06（NON-BLOCKING，文件/治理细节）

- **证据**：`§4.2:180` `GetWorkflow/ListWorkflows/GetVersion/ListVersions/ListDomainEvents ...` 省略完整签名；`§5:219` `config.yaml（可选无）` 未明确是否新增配置；`e2e_bootstrap.go` 注释“31 个 up 迁移”将过期；`workflow.Store` 接口与 `*db.DB` 实现文件 `internal/db/workflow_versioning.go` 需与 `internal/workflow` DTO 转换位置（server 适配 vs db）明确（设计含 `server/workflow_adapter.go`，需说明 Store 接收 `workflow.Definition` 还是字符串/JSON 以及转换发生点，避免 `internal/db` 反向依赖 `internal/workflow` 造成层次/循环风险——`db` 可 import `workflow`，但设计需明确）。
- **建议**：补齐 Store/Service 方法签名、转换层依赖方向、E2E 注释和文件边界细节。

---

## 结论与是否可进入实施

- **整体结论**：**FAIL**。5 项 BLOCKING：
  1. **B-01** E2E schema `Entries 66→72` 应为 70（2 个迁移 4 个文件），否则摘要/E2E 测试必败；
  2. **B-02** `parseAIJobTarget`/`buildAIJobDefinition` 现有 `Definition==nil` 守卫未修改，`workflowVersionId` 引用分支不可达；
  3. **B-03** `workflow_versions.status`（无 `draft`、默认 `validated`）与 `§4.2:185-187` 状态/发布/校验语义冲突，发布后无新增草稿版本路径，Rollback 语义需不变量；
  4. **B-04** Store 接口无法原子写入 Create/SaveDraft 版本与 `domain_events`，`workflow.validated`/`workflow.simulated` 生命周期事件缺少写入路径/事件矩阵；
  5. **B-05** `workflow.Definition`/`Step` DTO 无 JSON tag 与严格同构声明冲突，checksum canonicalization/计算/校验及 `ErrChecksumMismatch` 行为未定义。
  N-01~N-06 为 NON-BLOCKING（`validateAIJobDefinition`/`definitionWarnings` 注入可行但 AllowWrite/工具目录需澄清、Server 字段类型/nil-safe、无 FK 的 Store 校验、append-only 强度、测试缺口、接口/文档细节）。
- **是否可进入实施**：**否（当前不可进入实施授权）**。需 Designer 修订 V2 关闭 B-01~B-05、明确 N-01~N-06，再提交第 2 轮独立设计审查；P2-1 实施、迁移/E2E 摘要更新和 server 兼容分支仍按设计授权后再实施。**本审查结论不代表用户批准、验收或实施/提交授权**。
- **声明**：本次仅静态审查与只读命令（`git status`/`git rev-parse`/`ls`/`sed`/`grep`；设计未实施，无测试/构建可运行），未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件 `DESIGN_REVIEW_WORKFLOW_VERSIONING.md`（`DEL-212`）。Manifest 中 `DEL-212` 的登记与版本号由 Maintainer 后续按治理流程更新。
