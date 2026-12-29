# 工作流版本化底座（P2-1）详细设计 V2 独立设计审查报告（第 2 轮）

## 首屏摘要（面向人）

- **一句话结论**：**FAIL**。V2 对第 1 轮 `B-02`、`B-04` 已实质关闭，`B-03`/`N-01~N-06` 大部分有合理处理；但仍存在 **3 项未关闭的 BLOCKING**：**B-01 残留**——首屏关键要点第 4 条仍写 `Entries 72`（`§首屏:11`），与变更记录 `§doc:16`、`§6:245`、T1 `§7:258` 的 `70` 矛盾；**B-03 残留**——`Validate`/`MarkValidated` 未限制源状态（`published`/`superseded` 版本可被回写为 `validated`），与 `§8:270` “Store 无更新已发布版本接口”的缓解声明冲突，且缺少显式 from→to 迁移表与 `ErrInvalidTransition`/`ErrVersionImmutable` 触发点；**B-05 未关闭**——`workflow.Step.Needs` 写成 `json:"needs,omitempty"`（`§4.1:142`），而 `pipeline.Step.Needs` 是 `json:"needs"` 且源码明确注释**不能带 omitempty**（`internal/pipeline/pipeline.go:26,225-231`），否则显式 `needs: []`（无依赖可并行）在 canonical JSON / marshal→unmarshal 往返中被吞掉、退化为 nil（依赖前一步顺序执行），破坏并行语义与“严格同构”声明。
- **当前状态**：`DEL-213` 第 2 轮独立设计审查完成（仅静态只读；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；`DEL-211` V2 待修订 V3。
- **用户需要做什么**：要求 Designer 修订 V3 修正 3 处：① 首屏 `Entries 72`→`70`；② 补全状态迁移表与 Store/Validate/Publish/Rollback 源状态守卫；③ 将 `workflow.Step.Needs` 改为 `json:"needs"`（同步修正 canonical JSON/测试与“同 tag”说明）。其余 N 项一并澄清后再复审。
- **关键要点**：
  1. **B-01（未完全关闭）**：`§6:245` 已改 `66→70`、`UpFiles 33→35`、`FinalVersion 35`，T1 断言 70/35/35 正确；但 `§首屏:11` 仍写“（Entries 72、UpFiles 35）”，是 V1 错误数字残留。按 `e2e_schema_digest.go:16-17` 现 33 up + 33 down = 66，新增 2 个迁移 = 4 个文件 → **70**。
  2. **B-03（部分关闭）**：definition 状态 `{draft, published}`、version 状态 `{draft, validated, published, superseded}`、发布后 `SaveDraft` 新建 `MAX+1` 草稿并置 `current_version_id`、`Rollback` 目标同 definition 且 `{published, superseded}`、`current_version_id` 归属由 Store 每事务校验（`§4.2:205-212`）均已给出；但 `Validate`（`§4.2:209`）无源状态限制，会无条件 `status='validated'` / 改写 `validated_at`，可将 `published`/`superseded` 版本回写，与“已发布版本不可变”和 `§8:270` “Store 无更新已发布版本接口”矛盾；同时未定义 `Publish`/`Rollback` 的非法迁移错误（`ErrInvalidTransition`/`ErrVersionImmutable` 无触发点）。
  3. **B-05（未关闭）**：除 `Needs` tag 错误外，其余 tag 与 `pipeline.Definition/Step` 一致（`name,omitempty`/`allowWrite,omitempty`/`steps`/`id`/`uses`/`when,omitempty`/`if,omitempty`/`retry,omitempty`/`with,omitempty`），canonical JSON + checksum 闭环（Service 反序列化→canonical→Store 校验→读取路径复验→`ErrChecksumMismatch`）已定义（`§4.2:201-203`）；**但 `Needs` 的 omitempty 是功能级错误**：canonical 后 `definition_json` 丢失 `"needs":[]`，执行反序列化为 `pipeline.Definition` 时变成 nil，`dependencies()` 退化为“依赖前一步”，破坏调用方显式并行声明。需改为 `Needs []string` 配 json tag “needs”（不带 omitempty），并加 `needs:[]` 往返测试。（说明：第 1 轮报告在 B-05 建议中把 `needs` 误写为 `needs,omitempty`，本报告按源码更正。）
  4. **B-02 已关闭**：`§5:230-237` 明确修改 `aiJobTarget.validate()`（`Definition != nil || WorkflowVersionID != ""`；两者共存报 `workflowVersionId cannot be combined with inline definition`；均空保留原错误）与 `buildAIJobDefinition` 守卫（`t.Type != pipeline || (t.Definition == nil && t.WorkflowVersionID == "")`），并定义版本解析（`s.workflows == nil` 报错不回退、状态 `{published, superseded}`、checksum 校验、反序列化）与汇合后 `def.AllowWrite = job.AllowWrite`。源码 `buildAIJobDefinition(ctx, job AIJobWithOwner, _ bool)` 已有 ctx 与 `job.OrgID/UserID`（`aijob_target.go:137`、`db/time_reminders.go:AIJobWithOwner`），路径可达。
  5. **B-04 已关闭**：`Store` 改为原子方法 `CreateDraft/SaveDraft/MarkValidated/RecordSimulation/Publish/Rollback(..., evt DomainEvent)`（`§4.2:170-176`），事件矩阵覆盖 `created/draft_saved/validated/simulated/published/rolled_back` 的 type/subject/payload/actor/causation（`§4.2:215-222`，与 DDL 注释 `§3.2:99` 一致），T2 增加事务失败回滚与事件断言（`§7:259`）；append-only 明示为应用层约定、不加 trigger（`§4.2:224`）。
  6. **N 项**：`N-01`（版本 AllowWrite 仅结构/告警、job AllowWrite 执行权威，`§5:237`）、`N-03`（`§4.2:206`+T2/T3）、`N-04`（`§4.2:224`）已处理；`N-02` 残留 `§1.1:30` 仍写值类型 `Server.workflows workflow.Service`（`§5:238` 为指针）；`N-05`/`N-06` 大部分补齐，仍有 `Version` 缺 `ValidatedAt`、Service 签名省略号、DDL 注释含 `archived`、测试缺口等 NON-BLOCKING 残余（见 N-07~N-11）。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-213` |
| Stage | `2026-12-29_workflow-versioning` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-29 |
| 文档类型 | `DESIGN_REVIEW`（第 2 轮复审） |
| 审查对象 | `DEL-211` 工作流版本化底座（P2-1）详细设计 V2 |
| 前序审查 | `DEL-212`（第 1 轮，FAIL：B-01~B-05 + N-01~N-06） |
| 前序决策 | `DEL-210` / `DEC-20261229-004` |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer（非 Maintainer/Designer），未参与 P2-1 设计或实施；仅依据只读设计/治理文档、现状源码与只读命令独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或实施授权。 |
| 本轮结论 | **FAIL**（3 项未关闭 BLOCKING：B-01 残留、B-03 残留、B-05 未关闭；N-07~N-11 为新增 NON-BLOCKING） |

---

## 审查对象版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-29_workflow-versioning/MANIFEST.md` | 登记 `DEL-211` V2 SUBMITTED、`DEL-212` VERIFIED、`DEL-213` NOT_CREATED（文件头部 `Manifest Version：V1` 未随内容更新） |
| 详细设计（受审） | `.../design/DESIGN_WORKFLOW_VERSIONING.md` | `DEL-211` V2（278 行） |
| 第 1 轮审查报告 | `.../review-reports/DESIGN_REVIEW_WORKFLOW_VERSIONING.md` | `DEL-212` V1 |
| 启动决策 | `.../decisions/DECISION_RECORD_WORKFLOW_VERSIONING_DESIGN_SCOPE.md` | `DEL-210` / `DEC-20261229-004` |
| 源码基线 | git `HEAD` = `3a7f75a`；工作区仅既有治理/本阶段文档未跟踪，无源码修改 | 只读 |
| 重点核对源码 | `internal/pipeline/pipeline.go`、`internal/server/{aijob_target.go,aijob_lint.go,app.go,server.go}`、`internal/db/{e2e_schema_digest.go,e2e_bootstrap.go,migration_baseline_test.go,time_reminders.go}`、`internal/db/migrations/*.sql` 计数 | 只读 |

---

## 方法与限制

1. **逐条核对**：将 V2 对 `B-01~B-05` 的修订与 `DEL-212` 原发现逐项对照，并对设计引用源码位置重新读取确认（`pipeline.go:23-41,225-237`、`aijob_target.go:29-40,77-156,312-322,350-378,390-433,436-514`、`aijob_lint.go:34-43`、`db/time_reminders.go:AIJobWithOwner`、`e2e_schema_digest.go:16-17`、`e2e_bootstrap.go:29`）。
2. **只读命令**：`git rev-parse --short HEAD`、`git status --short --untracked-files=all`、`ls internal/db/migrations/*.up.sql | wc -l`（33）、`ls internal/db/migrations/*.down.sql | wc -l`（33）、`sed`/`grep`；未运行测试或构建（设计尚未实施），未修改任何文件。
3. **限制**：设计尚未实施；结论针对 V2 文本可实现性、语义自洽与验收可执行性，不验证未来运行行为；不评价未纳入本轮范围的功能（HTTP/UI/P2-2）。

---

## B-01~B-05 关闭核对

### B-01：E2E `Entries=70`、`UpFiles=35`、`FinalVersion=35` —— **未完全关闭（BLOCKING 残留）**

- **已修订**：`§6:245` `ExpectedMigrationSchemaEntries 66→70`、`ExpectedMigrationSchemaUpFiles 33→35`、重算摘要与注释；`§6:246` `e2eExpectedMigrationNames` 追加两项、`E2EMigrationsFinalVersion 33→35`；T1 `§7:258` 断言 `Entries=70、UpFiles=35、FinalVersion=35`。核对源码：`e2e_schema_digest.go:16-17` 当前 `Entries=66`、`UpFiles=33`，实际 `*.up.sql` 33 个 + `*.down.sql` 33 个 = 66，新增 2 个迁移（2 up + 2 down）→ **70**，`UpFiles=35`、`FinalVersion=35` 正确；`e2e_bootstrap.go:29` 现为 33。
- **残留**：`§首屏:11` 关键要点第 4 条仍写“E2E schema 摘要同步重算至 version 35（**Entries 72**、UpFiles 35）”，与变更记录 `§doc:16`（Entries 改为 70）、`§6:245`（→70）、T1（70）自相矛盾，仍是 V1 被指出的错误数值。
- **影响**：首屏为“面向人”的结论性摘要，实施者若按摘要设 `72` 将复现 B-01 的 E2E 摘要失败（entries 70 vs 72）。
- **建议**：`§首屏:11` 改为 `Entries 70、UpFiles 35`；全文检索确认无其它 `72` 残留。

### B-02：`aiJobTarget.validate()` / `buildAIJobDefinition` 守卫与冲突/优先级/错误文案 —— **已关闭**

- **证据**：
  - `§5:230-232`：`aiJobTarget` 增 `WorkflowVersionID string`（json tag “workflowVersionId,omitempty”）；`validate()` 的 `pipeline` 分支改为 `t.Definition != nil || t.WorkflowVersionID != ""` 才通过；两者同时存在返回明确错误 `workflowVersionId cannot be combined with inline definition`；两者均空保留 `pipeline target requires definition`；`buildAIJobDefinition` 守卫改为 `t.Type != aiJobTypePipeline || (t.Definition == nil && t.WorkflowVersionID == "")`。
  - 对照源码：`parseAIJobTarget` 末尾 `return t, t.validate()`（`aijob_target.go:93`）；原 `validate()` pipeline 分支要求 `t.Definition != nil`（`:110-113`）；原 `buildAIJobDefinition` 守卫 `t.Type != aiJobTypePipeline || t.Definition == nil`（`:137-144`）；两处均被 V2 显式纳入修改，路径闭合。
  - 版本分支（`§5:235`）：`s.workflows == nil` 返回 `workflow: service disabled`（不回退）；否则 `GetVersion` 读取，要求 `status ∈ {published, superseded}`、checksum 校验通过，反序列化 `definition_json` 为 `pipeline.Definition`；与内联路径在 `§5:237` 汇合后执行 `def.Name` 兜底、`expandJobParams`、`injectOutputRule`、`def.AllowWrite = job.AllowWrite`（对应 `aijob_target.go:145-155`）。`buildAIJobDefinition(ctx, job AIJobWithOwner, _ bool)` 已含 `ctx`，`AIJobWithOwner` 提供 `OrgID/UserID`（`db/time_reminders.go`），版本查询参数来源可达。
  - 测试：T4（`§7:261`）覆盖旧内联回归、仅版本引用、versionId+inline 冲突、草稿/不存在/篡改 checksum/`s.workflows==nil`、`&Server{}` nil-safe。
- **非阻断残余**（并入 N 项）：非 `pipeline` 类型 target 携带 `workflowVersionId` 时未定义校验（当前会被 `buildAIJobDefinition` 的类型守卫拒绝，非静默）；`workflowVersionId` 空白字符串未定义；`applyPromptToDefinition`/`firstLLMPrompt` 仅识别内联 `Definition`（`aijob_target.go:320,350,377`），对版本引用 job 为 no-op（P2-1 无创建路径，见 N-08）。

### B-03：状态机（draft→validated→published→superseded）、发布后新草稿、回滚不变量与 `current_version_id` 归属 —— **部分关闭（BLOCKING 残留）**

- **已修订**：
  - `§4.2:205` definition `{draft, published}`（无 archived）、version `{draft, validated, published, superseded}`；DDL `workflow_versions.status DEFAULT 'draft'`（`§3.1:77`）、`validated_at`（`:78`）一致。
  - `§4.2:206` `current_version_id` 始终指向同一 `definition_id` 下已存在版本，无 DB 外键、Store 每事务校验归属与存在性；jobs 通过显式已发布 `version_id` 引用，草稿切换不影响 job。
  - `§4.2:207-212`：`CreateDraft` 单事务建 definition(draft)+version(1,draft)+`workflow.created`；`SaveDraft` 在 definition 为 `draft`/`published` 时均可新建 `MAX+1` draft 版本并置 `current_version_id` 与 `definition.status='draft'`（发布后新草稿路径闭合）；`Validate` 成功后写 `status='validated'`、`validated_at`、`workflow.validated`；`Publish` 要求 `version.status=='validated'`、重新 `ValidateFunc`，旧 published 置 `superseded`、definition 置 `published`、`current_version_id=target`；`Rollback` 目标同 `definition_id` 且 `{published, superseded}`，只切 `current_version_id=target`、definition 置 `published`、写 `workflow.rolled_back`，不改写 `Version.Status`。
  - 测试：T3（`§7:260`）覆盖 CreateDraft→Validate→Simulate→Publish→发布后 SaveDraft→Rollback 全链路、回滚 draft/跨 definition 拒绝。
- **残留（BLOCKING）**：
  1. `Validate`（`§4.2:209`）未限定可校验的源状态：文字为“读取版本→checksum→ValidateFunc→成功后将版本 `status='validated'`、`validated_at=now`”。一个已 `published` 或 `superseded` 的版本再次调用 `Validate` 会被回写为 `validated`（`MarkValidated` 无守卫），随后可被再次 `Publish`；这与 `§首屏:5` “已发布版本定义不可变”、`§8:270` 缓解措施“Store 无更新已发布版本接口”直接矛盾（`MarkValidated` 实际会 UPDATE 已发布版本行的 status/validated_at）。
  2. 未定义显式迁移表（from→to × 操作）与失败语义：`ErrInvalidTransition`/`ErrVersionImmutable` 在后文无任何触发条件；`Simulate` 对已发布/已取代/草稿版本是否允许写 `workflow.simulated` 未限定；`Rollback` 到当前 `current_version_id` 自身、或 definition 处于 `draft`（存在更新未发布草稿）时回滚对草稿版本的影响未定义。
  3. `§4.2:206` 称 `current_version_id` “始终指向已存在版本”，但 DDL `DEFAULT ''`（`§3.1:62`）；若 `CreateDraft` 事务内必设则应写明，否则不变量与 DDL 默认值不一致（可一并澄清）。
- **建议**：在 `§4.2` 增加状态迁移矩阵（例如 `MarkValidated` 仅允许源 `draft|validated`，否则 `ErrInvalidTransition`；`Publish` 仅允许源 `validated`；`SaveDraft` 永不修改已有版本行；已发布版本除 `Publish` 的 selected→superseded 外禁止任何 UPDATE，违者 `ErrVersionImmutable`；`superseded` 为终态）；明确 `Simulate` 允许的源状态及是否允许对已发布版本写模拟事件；明确 `Rollback` 到当前版本/存在未发布草稿时的行为；补 T2/T3 断言“已发布/已取代版本 Validate/SaveDraft 拒绝、回滚到当前版本、回滚后草稿保留”。

### B-04：Store 原子版本+事件方法、生命周期事件矩阵、事务失败回滚、append-only —— **已关闭**

- **证据**：
  - `§4.2:170-183` `Store` 提供 `CreateDraft(ctx, wf, first, evt)`、`SaveDraft(..., evt)`、`MarkValidated(..., evt)`、`RecordSimulation(ctx, evt)`、`Publish(..., evt)`、`Rollback(..., evt)`，版本/状态与事件在同一方法/事务；`§4.2:207-212` 每个操作均声明“单事务”；`§4.2:213` “全部与状态变更同事务”；`AppendDomainEvent` 仅作通用追加，不再承担状态变更事件的唯一路径。
  - 生命周期事件矩阵 `§4.2:215-222` 覆盖 `workflow.created`（definition/def.ID，`{version,name}`）、`workflow.draft_saved`（version，`{version,checksum}`）、`workflow.validated`（version，`{checksum,warnings}`）、`workflow.simulated`（version，`{errors,warnings}`）、`workflow.published`（version，`{version,checksum,previousVersionId}`）、`workflow.rolled_back`（version，`{fromVersionId,toVersionId}`），actor/causation_id 赋值明确；与 DDL 注释 `§3.2:99` 六种 type 完全一致。
  - `§4.2:224` append-only 明示为应用层约定（Store 不暴露 UPDATE/DELETE，与 `execution_events` 一致，不加 SQLite trigger，down 直接 DROP），回应 N-04；T2 `§7:259` 断言事务失败回滚（版本与 `domain_events` 原子性、`current_version_id` 同步）、事件矩阵与 append-only。
- **非阻断残余**：事件 `id`/`occurred_at` 由 Store 还是 Service 生成未写明（Store 事务内生成即可）；`RecordSimulation(ctx, evt)` 无独立 owner 参数，依赖 evt 内 owner 字段与 Service 先读版本校验，建议明示。

### B-05：DTO JSON tag 与 pipeline 同构、canonical JSON/checksum 闭环与 `ErrChecksumMismatch` 触发点 —— **未关闭（BLOCKING）**

- **已修订**：`§4.1:134-147` 的 `Definition`/`Step` 已为 `Name`/`AllowWrite`/`Steps`/`ID`/`Uses`/`When`/`If`/`Retry`/`With` 加 tag 与 `omitempty`，与 `pipeline.Definition/Step`（`pipeline.go:23-41`）一致；`§4.2:201-203` 定义 `canonicalJSON(def)=json.Marshal(def)`、`checksum=hex(sha256(canonicalJSON))` 小写 64 hex，Service 写入前反序列化→canonical→Store 校验 `checksum == sha256(definitionJSON)` 且 `definitionJSON == canonical`（否则 `ErrChecksumMismatch`），读取路径 `GetVersion/Validate/Simulate/Publish/buildAIJobDefinition` 每次复算比对、不一致返回 `ErrChecksumMismatch`；T2/T4 含篡改 checksum 拒绝。
- **残留（BLOCKING）**：`§4.1:142` `Step.Needs` 写为 `Needs []string` 配 json tag “needs,omitempty”，但源码 `pipeline.Step.Needs` 是 `Needs []string` 配 json tag “needs” 与 yaml tag “needs,omitempty”（`pipeline.go:26`），仅 yaml 带 omitempty；`pipeline.go:225-231` 明确注释：“Needs 缺省（nil）时依赖数组中的前一步……显式 `needs: []` 表示无依赖，可并行。**Needs 的 json tag 不能带 omitempty**，否则空数组会在 marshal→unmarshal 往返中被吞掉、退化成 nil。”
- **影响**：按 V2 实现时，`workflow.Step` 的 canonical JSON 会把显式 `"needs":[]` 省略；存入 `workflow_versions.definition_json` 的规范定义丢失“无依赖可并行”声明，`buildAIJobDefinition` 反序列化为 `pipeline.Definition` 后 `Needs==nil`，`dependencies()` 退化为依赖前一步（顺序），版本执行语义与原始内联定义不一致；这同时使 `§4.1:133,165` “与 `pipeline.Definition/Step` 严格同构（相同 json tag 与 omitempty）”声明失实，且 T2/T4 若无 `needs:[]` 往返断言无法发现。
- **说明**：第 1 轮 `DEL-212` 在 B-05 建议中列出了 `"needs,omitempty"`，该建议与源码 `pipeline.go:26,227-228` 不符，本轮按源码更正为 `json:"needs"`；Designer 依建议修订不构成 Design 方单方过失，但 V2 现文须修正。
- **建议**：`Step.Needs` 改为 `json:"needs"`（保留 yaml 无关，因为 workflow 包仅用 json）；`§4.1:133,165` 的“相同 json tag 与 omitempty”逐字段核对；补测试：定义含并行步 `needs: []` 经 CreateDraft/SaveDraft canonical 存储→`buildAIJobDefinition` 读回后 `Needs != nil && len == 0`、`Layers()` 并行层正确；同时补 `Needs` 缺省（nil）时顺序语义不变的断言。

---

## 新发现问题（NON-BLOCKING）

### N-07（文档/类型，N-06 延伸）：`Version` DTO 缺 `ValidatedAt` 字段

- **证据**：DDL `workflow_versions.validated_at`（`§3.1:78`），`Validate` 写 `validated_at=now`（`§4.2:209`），但 `Version` 结构体（`§4.1:154-158`）字段仅 `ID, DefinitionID, DefinitionJSON, Checksum, Status, PublishedAt string; Version, CreatedBy int64; CreatedAt string`，无 `ValidatedAt`；Store 返回的 `Version` 无法承载该列。
- **建议**：`Version` 增加 `ValidatedAt string`，并在 `MarkValidated`/`GetVersion`/`ListVersions` 映射中覆盖；T2 增加 `validated_at` 非空断言。

### N-08（兼容边界，N-01 延伸）：版本引用 job 与 prompt/归一化辅助函数不识别 `workflowVersionId`

- **证据**：`applyPromptToDefinition`（`aijob_target.go:320`）与 `firstLLMPrompt`（`:374-378`）在 `tgt.Definition == nil` 时直接返回原值/`ok=false`，`updateJobPrompt` 路径（`:350`）要求 `tgt.Definition != nil` 否则报错；`normalizeTargetToPipeline`（`:392-408`）对 `TargetType != pipeline` 的 job 调 `legacyTargetToDefinition`，遇 `type:"pipeline"` 走入 default 返回错误（启动归一化仅 warn 跳过）。P2-1 明示不提供创建版本引用 job 的 HTTP/AI 路径（`§5:239`），当前无触发面，但 DB 直插/后续切片创建后这些路径行为未定义。
- **建议**：在 `§5` 兼容说明中列出这些受影响的旧辅助函数及预期行为（报错/no-op/忽略），或明确 P2-1 仅保证 `resolveAIJobTarget` 执行读取与 `validateAIJobTarget` 预检路径，后续切片补齐编辑路径。

### N-09（文档一致性）：DDL 注释与状态枚举不一致

- **证据**：`§3.1:63` 注释 `status -- draft | published | archived`，而 `§4.2:205` 明确“P2-1 无 archived”，`§4.2` 状态机无 archived 迁移；`§3.1:77` 版本状态无注释枚举但 `§4.2:205` 有。
- **建议**：DDL 注释改为 `draft | published`，避免实现/后续误加 archived。

### N-10（canonical JSON 边界）：`With map[string]any` 数字经 float64 往返的精度

- **证据**：`§4.2:201-202` 以 `json.Marshal(def)` 作为 canonical 并强制 `definitionJSON == canonical`；`With map[string]any` 经 `json.Unmarshal` 后数字为 `float64`，超过 2^53 的整数或 `1.0` 等字面量会被改写（现有内联 `jobs.target_json` 解析同样经 `pipeline.Definition`/`map[string]any`，属同源行为，但版本化会把它固化为不可变 canonical 字节）。
- **建议**：可接受与 pipeline 行为一致则在设计注记；否则 canonical 解码使用 `json.Decoder.UseNumber()` 保留数字字面量，并加含大整数的 canonical 往返测试。

### N-11（治理/清单细节）

- **证据**：`MANIFEST.md:13` 头部仍 `Manifest Version：V1`，但交付物已更新为 `DEL-211` V2 并新增 `DEL-213`（NOT_CREATED）；`DEL-213` 状态需由 Maintainer 在审查归档后更新（本报告不修改 Manifest）。
- **建议**：Maintainer 更新 Manifest 版本号与 `DEL-213` 状态/结论登记。

### N-01~N-06 本轮复核状态（均 NON-BLOCKING）

| 编号 | 状态 | 证据/残余 |
|---|---|---|
| N-01 | 已处理 | `§5:229,237-238` 明确版本 `AllowWrite` 仅用于 Save/Validate/Simulate 的结构与告警校验，执行期 `def.AllowWrite = job.AllowWrite` 保持 job 级权威（对应 `aijob_target.go:153-154`）；`Validate`/`Simulate` 仍依赖 server 工具目录（`validateAIJobDefinition`→`checkToolAllowWrite`→`s.aiToolByName`，`aijob_target.go:436-514`），未知/未配置工具会阻断发布，T5 fake 可注入验证；非阻断。 |
| N-02 | 部分处理 | `§2:49`、`§5:229,238` 统一为 `*workflow.Service` 指针 + nil-safe；但 `§1.1:30` 仍写值类型 `Server.workflows workflow.Service`，残留文档不一致；非阻断。 |
| N-03 | 已处理 | `§4.2:206` Store 每事务校验 `current_version_id` 归属/存在；T2/T3 跨 definition 拒绝断言；非阻断。 |
| N-04 | 已处理 | `§4.2:224` 明示 append-only 为应用层约定、不加 trigger；非阻断。 |
| N-05 | 基本处理 | T2/T3/T4/T5 已扩失败路径（`§7:259-262`）；`Validate` 返回 `([]string,error)` 语义已注 `§4.2:193`；残余：`Validate`/`Simulate` 对已发布/已取代版本的行为断言（并入 B-03）、Simulate 阻断错误是返回 err 还是写入 `Simulation.Errors`（`§4.2:194,210` 未明）、`Rollback`/`ListVersions` 读取路径是否复验 checksum（`§4.2:203` 只列 `GetVersion/Validate/Simulate/Publish/buildAIJobDefinition`）；非阻断。 |
| N-06 | 部分处理 | `§5:238` 明确依赖方向 `internal/db` 可 import `internal/workflow`、`internal/workflow` 零内部依赖；`§6:246` 修正 `e2e_bootstrap.go` 注释 35；残余：`§4.2:197` Service 方法仍省略完整签名（`GetWorkflow / ListWorkflows / GetVersion / ListVersions / ListDomainEvents ...`）、`Version` 缺 `ValidatedAt`（N-07）、`config.yaml` 是否新增未说明；非阻断。 |

---

## 结论与是否可进入实施

- **整体结论**：**FAIL**。仍有 **3 项未关闭 BLOCKING**：
  1. **B-01 残留**：`§首屏:11` 仍写 `Entries 72`，与 `§6:245`/变更记录/T1 的 `70` 矛盾（应为 70 = 66 + 4）。
  2. **B-03 残留**：状态机缺源状态守卫与迁移表——`Validate`/`MarkValidated` 可把 `published`/`superseded` 版本回写为 `validated`，与“已发布版本不可变”及 `§8:270` “Store 无更新已发布版本接口”矛盾；`ErrInvalidTransition`/`ErrVersionImmutable` 无触发点；回滚到当前版本/存在未发布草稿时的行为未定义。
  3. **B-05 未关闭**：`workflow.Step.Needs` 使用 `json:"needs,omitempty"`（`§4.1:142`），与 `pipeline.Step` 的 `json:"needs"`（`pipeline.go:26`）及源码“不能带 omitempty”注释（`:225-231`）冲突；canonical JSON 会吞掉显式 `needs: []`，使并行步骤退化为顺序依赖。
- **已关闭**：`B-02`、`B-04`；`N-01`、`N-03`、`N-04` 已处理，`N-02`/`N-05`/`N-06` 仅余非阻断细节；新增 `N-07~N-11` 为非阻断。
- **是否可进入实施**：**否（当前不可进入实施授权）**。需 Designer 修订 V3 关闭上述 3 项并处理 N 项残余，再提交第 3 轮独立设计复审。**本审查结论不代表用户批准、验收或实施/提交授权。**
- **声明**：本次仅静态审查与只读命令（`git rev-parse`/`git status`/`ls`/`sed`/`grep`；设计未实施，无测试/构建可运行），未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件 `DESIGN_REVIEW_WORKFLOW_VERSIONING_ROUND2.md`（`DEL-213`）。Manifest 中 `DEL-213` 的登记与版本号由 Maintainer 后续按治理流程更新。
