# Workspace/Artifact 元数据（P0-S3）详细设计独立复审报告（第 3 轮）

## 首屏摘要（面向人）

- **一句话结论**：V3 已关闭第 2 轮两项残留阻断：`B-03` 通过 `EnsureDefaultWorkspace` 成为 `root_path=""` 的唯一合法创建入口，`CreateWorkspace` 强制非空 `rootPath`、固定 `is_default=false` 并对 name/root_path 冲突返回 `ErrWorkspaceConflict`，同时清除了 `§4.3` 遗留问号；`B-04` 定义了 Service `RenameTaskRefs` 唯一出口（归一化/禁用/nil/tasks==nil 短路），server 只经 helper 调用，DB `RenameTaskFileRefs` 基于真实 `tasks` 表并复用 `users.revision`/`bumpUserRevision` 机制。复核 `B-01`/`B-02`/`B-05` 主契约仍成立，未发现新的 BLOCKING 缺陷；但存在若干 **NON-BLOCKING** 文档矛盾、归属表述与测试覆盖缺口（如 `§4.3:190` 仍简写“更新 revision”、`§4.3:193` 将 `EnsureDefaultWorkspace` 写在 DB 段、`§10:285`/`§3:86` 旧文案未清、T4/T6/T7 未显式覆盖 V3 新契约）。**整体结论 CONDITIONAL PASS**，可进入用户批准与实施授权，但建议将下列非阻断条件纳入实施前整改/测试清单；审查结论不代表用户批准或授权。
- **当前状态**：`DEL-139` 第 3 轮独立设计复审完成（仅静态只读核对；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；`DEL-136` V3 待用户接受/修订，实施未授权，仓库中无 S3 代码与 `000033` 迁移。
- **用户需要做什么**：决定接受 V3 并授权实施，或要求 Maintainer 先按 N-01~N-08 清理文档/测试清单后进入实施；本报告不代替用户批准。
- **关键要点**：
  1. **B-03 已关闭**：`§4.2:180` `EnsureDefaultWorkspace` 定义 `Workspace{Name:"Personal", RootPath:"", IsDefault:true, Template:"personal"}` 且声明 `root_path=""` 合法写入口只有它；`§4.2:164` `RecordWrite` 已改为调用它；`§4.2:181` `CreateWorkspace` 要求非空 `rootPath`（空串/`/` 返回 `ErrInvalidPath`）、固定 `is_default=false`、name/root_path 冲突 `ErrWorkspaceConflict`；与 `§3:66,71-72,74` 的 `UNIQUE(org_id,user_id,name)`、`UNIQUE(org_id,user_id,root_path)`、默认部分唯一索引一致；`§4.3:193` 已无未决 `?`。
  2. **B-04 已关闭**：`§4.2:182` 定义 Service `RenameTaskRefs`（`NormalizeFilePath`、禁用/nil/tasks==nil 返回 nil、调用 `TaskFiles.RenameTaskFileRefs`、返回受影响数）；`§4.2:183`、`§5.1:202` 明确 server 只经 helper 调用且禁止 server 直调 db；`§4.2:184`/`§4.3:190` DB 实现基于真实 `tasks` 表（`000002_tasks.up.sql:3-25` 无 revision 列），复用 `bumpUserRevision`/`users.revision`（已在 `internal/db/tasks.go:181-192` 核对存在；`users.go` 无此函数），`decodeTaskFiles` 非法/空数组跳过（`tasks.go:24-34`）、保留前导 `/` 风格、目录边界、affected 任务数、仅改动行写回并更新 `updated_at`、失败仅 warn、删除不改 `tasks.files` 均已明确。
  3. **前序 B-01/B-02/B-05 主契约仍关闭**：B-01 `length()/substr()` 精确前缀（`§4.2:169-175`、`§4.3:192`）与内存 SQLite 验证一致；B-02 `aichat.go` 在边界（`§6:239`）且 `handleAIChat` 补 source（`§5.2:208,215`）；B-05 跨工作区重绑与冲突回滚（`§4.2:176`、`§4.3:192`）保持。
  4. **NON-BLOCKING 条件**：`§4.3:190` 仍写“更新 `updated_at` 与 `revision`”未指明 `users.revision`；`§4.3:193` 把 `EnsureDefaultWorkspace` 放在 DB 实现段但 `Store` 接口（`§4.1:124-137`）无该方法（应澄清为 Service 捕获 Store 冲突后重读）；`§3:86` 旧 `produced_by` 枚举、`§10:285` 旧 `LIKE/ESCAPE` 风险文案仍在；T4/T6/T7 未显式断言 V3 的 `CreateWorkspace` 拒绝空 rootPath、默认懒创建、rename/move 同步 `tasks.files` 的目录边界/revision/禁用行为；`Personal` 名称冲突、`MoveArtifact` 默认工作区缺失、`sha` 读失败语义等既有边缘项仍未写清。
- **未决问题 / 风险**：`§4.3:193` 方法归属表述；`EnsureDefaultWorkspace` 与自定义 `"Personal"` 重名时重读仍无默认的边缘；`RenameTaskFileRefs` 条目比较前归一化细节与 `bumpUserRevision` 每事务 +1 次数；`MoveArtifact` 无默认工作区场景；`RecordWrite` 读失败 vs `sha=""` 更新规则；`NormalizeFilePath` 仍先 `path.Clean` 后拒绝 `.`/`..`；`Manifest` V4 存在重复 `DEL-138` 行且未登记 `DEL-139`（治理观察，非设计阻断）。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-139` |
| Stage | `2026-12-25_workspace-artifact` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-25 |
| 文档类型 | `DESIGN_REVIEW`（第 3 轮） |
| 审查对象 | `DEL-136` Workspace/Artifact 元数据（P0-S3）详细设计 V3 |
| 前序审查 | `DEL-137` 第 1 轮（V1，FAIL：B-01~B-05）；`DEL-138` 第 2 轮（V2，FAIL：仅 B-03/B-04 残留） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer，未参与 P0-S3 设计、实施或决策；仅依据只读设计/治理文档、上游架构、S1/S2 基线与现状源码独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或实施授权。 |
| 本轮结论 | **CONDITIONAL PASS**（无 BLOCKING；B-03/B-04 已关闭；N-01~N-08 为非阻断条件） |

---

## 审查对象与版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-25_workspace-artifact/MANIFEST.md` | V4（`DEL-136` V3 SUBMITTED、`DEL-137`/`DEL-138` VERIFIED；注：第 27-28 行存在重复 `DEL-138` 行，尚未登记 `DEL-139`） |
| 详细设计（受审） | `/data/workspace/workbench/.project-execution/stages/2026-12-25_workspace-artifact/design/DESIGN_WORKSPACE_ARTIFACT.md` | `DEL-136` V3 / SUBMITTED |
| 第 2 轮审查报告 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_workspace-artifact/review-reports/DESIGN_REVIEW_WORKSPACE_ARTIFACT_ROUND2.md` | `DEL-138` V1 / VERIFIED |
| 第 1 轮审查报告 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_workspace-artifact/review-reports/DESIGN_REVIEW_WORKSPACE_ARTIFACT.md` | `DEL-137` V1 / VERIFIED |
| 决策记录 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_workspace-artifact/decisions/DECISION_RECORD_WORKSPACE_ARTIFACT_DESIGN_SCOPE.md` | `DEL-135` / `DEC-20261225-011` |
| 源码基线 | git `HEAD` = `6df97c8`（只读核对；工作区已有 `.project-execution` 治理文件改动/未跟踪目录，非本 Reviewer 修改） | 只读 |
| 重点核对源码 | `internal/server/{pathfs.go,fsx.go,fsops.go,upload.go,aitools.go,ai.go,aichat.go,pipeline.go,pipeline_http.go,execution_shadow.go,app.go,server.go}`、`internal/procdata/procdata.go`、`internal/events/events.go`、`internal/db/{tasks.go,task_repeat.go,users.go,db.go,e2e_schema_digest.go,e2e_bootstrap.go,migration_baseline_test.go,migrations/000001_core.up.sql,migrations/000002_tasks.up.sql}`、`internal/config/config.go`、`config.yaml`、`frontend/src/components/modal/FilePickerModal.vue`、`frontend/src/components/editor/EditorArea.vue` | 只读 |
| S3 不存在性核对 | `internal/workspace/`、`internal/db/workspace_artifacts.go` 不存在；`internal/db/migrations/` 最新为 `000032_execution_events.{up,down}.sql`（无 `000033`） | 只读 `ls` |

---

## 方法与限制

1. **静态对照**：逐项核对 V3 对第 2 轮残留 B-03/B-04 的修订（`§4.2:180-185`、`§4.3:190-193`），并复核对 `§4.1` 接口、`§3` DDL、`§5` 埋点/装配、`§6` 文件边界、`§7` E2E 摘要、`§8` T1~T10 的联动；同时用 Read/Grep 核对现状源码函数名与行为。
2. **只读检查**：仅使用 Read/Grep 及只读 shell（`ls`、`git rev-parse --short HEAD`、`git status --porcelain`、`grep`）；未运行项目测试/构建/vet（设计未实施）；未修改任何文件。前一轮内存 SQLite 验证（`length()/substr()` 大小写敏感、目录边界）的结论继续适用于 V3 未改动的 `§4.2:169-175`。
3. **限制**：设计尚未实施；结论针对 V3 设计文本的正确性、可实现性、一致性与验收可验证性，未验证未来实现运行时行为。未独立验证 `bumpUserRevision` 事务在并发下的行为，仅核对函数存在与现有调用点。

---

## B-03/B-04 与前序项关闭核对

### B-03 — 已关闭

| 检查点 | 结论 | 证据与说明 |
|---|---|---|
| `EnsureDefaultWorkspace` 是否为唯一允许 `root_path=""` 的入口，且 `is_default=true`、`name="Personal"` | **已满足** | `§4.2:180` 明确 `EnsureDefaultWorkspace(ctx, orgID,userID)` 为 Service 内部/导出方法，创建 `Workspace{Name:"Personal", RootPath:"", IsDefault:true, Template:"personal"}`，并声明 `root_path=""` 的合法写入口只有此方法；`§4.2:164` `RecordWrite` 在无匹配工作区时改为调用 `EnsureDefaultWorkspace`（不再调用 `CreateWorkspace(..., is_default=1)`），并注明并发/唯一索引冲突时重读。 |
| `CreateWorkspace` 是否强制非空 rootPath、固定 `is_default=false`、冲突返回 `ErrWorkspaceConflict` | **已满足** | `§4.2:181`：`rootPath` 必须非空且经 `NormalizeWorkspaceRoot` 得到子目录相对路径（空串/`/` 返回 `ErrInvalidPath`，不得绕过 `EnsureDefaultWorkspace`）；禁止 procdata/隐藏路径；创建的工作区固定 `is_default=false`；与 owner 的 name/root_path 冲突返回 `ErrWorkspaceConflict`；`template` 缺省 `custom`。 |
| 与 DDL 唯一索引/默认唯一索引是否一致 | **已满足** | `§3:66` `root_path` 空串仅默认；`§3:71-72` `UNIQUE(org_id,user_id,name)`、`UNIQUE(org_id,user_id,root_path)`；`§3:74` partial unique `WHERE is_default=1`。`CreateWorkspace` 不再创建 `root_path=""` 非默认行，`EnsureDefaultWorkspace` 创建唯一空 root/默认行，`CreateWorkspace` 固定 `is_default=false`，三处一致；Store 接口 `§4.1:124-137` 的 `CreateWorkspace(ctx, ws Workspace)` 支持 `EnsureDefaultWorkspace` 传入 `IsDefault=true` 的 `Workspace`。 |
| 遗留问号文本是否清理 | **已清理** | `§4.3:193` 已改为明确规则（`CreateWorkspace` 唯一索引冲突返回 `ErrWorkspaceConflict` 供 Service 映射；`EnsureDefaultWorkspace` 并发冲突时重读返回既有默认工作区）；全文检索除 SQL 绑定记号 `?`/`?old`/`?new` 外无未决 `?`/`ErrWorkspaceNotFound?` 文案。 |
| 归属/表述一致性 | **NON-BLOCKING（N-02）** | `EnsureDefaultWorkspace` 定义在 Service（`§4.2:180`），`§4.1 Store` 接口未声明该方法；`§4.3:193` 将其“并发冲突重读”写在 DB 实现段，容易被误读为 Store 方法。需澄清为 Service 捕获 Store.CreateWorkspace 的 `ErrWorkspaceConflict` 后重读 `GetDefaultWorkspace`（DB 不需要实现 `EnsureDefaultWorkspace` 方法）。 |
| 相关测试覆盖 | **NON-BLOCKING（N-03）** | `§8:262` T4 仍写“`CreateWorkspace` 校验/重名/默认唯一”，未明确列出 `CreateWorkspace(rootPath="")`/`"/"` → `ErrInvalidPath`、`is_default=false`、`EnsureDefaultWorkspace` 懒创建与并发重读断言，建议补充。 |

**B-03 结论**：核心契约已闭合，无阻断。

### B-04 — 已关闭

| 检查点 | 结论 | 证据与说明 |
|---|---|---|
| `RenameTaskRefs` Service 出口（归一化/禁用短路/`tasks==nil`） | **已满足** | `§4.2:182` 定义 Service `RenameTaskRefs(ctx, orgID,userID, oldPath,newPath)`：用 `NormalizeFilePath` 归一化新旧路径（失败返回 `ErrInvalidPath`）；禁用/nil/tasks==nil 直接返回 nil；调用 `tasks.RenameTaskFileRefs(ctx, orgID,userID, oldRel,newRel)` 返回受影响任务数；错误原样返回由调用方 warn。`§4.2:183` 要求 server helper 通过 `workspace.Service.RenameTaskRefs` 调用（**不得在 server 直接调 db 方法**）。 |
| server 是否只经 helper 调用 | **已满足** | `§4.2:183` 明确由 server helper 调用 Service；`§5.1:202` 要求所有调用点仅经 helper 并先 `if s == nil || s.workspaces == nil` 短路、错误仅 warn；`§6:239` 的 `fsops.go` 负责 hook，`§6:237` 的 `internal/server/workspace_artifacts.go` 承担 helper（该行列举 helper 时未写 renameTaskRefs 名称，见 N-01/N-03）。 |
| DB `RenameTaskFileRefs` 是否基于真实 `tasks` 表、使用 `users.revision`/现有 bump 机制 | **已满足（函数已核对存在）** | 当前 `tasks` 表（`000002_tasks.up.sql:3-25`）无 `revision` 列，只有 `files`（`:20`）和 `updated_at`；`users.revision` 在 `000001_core.up.sql:17`。设计 `§4.2:184` 明确 `tasks` 表无 revision 列、复用 `bumpUserRevision`/`users.revision` 机制；`§4.3:190` 也描述事务遍历。实际函数已核对：`internal/db/tasks.go:181-192` `bumpUserRevision(ctx, tx, userID)` 执行 `UPDATE users SET revision = revision + 1 WHERE id = ?` 并读回（被 `tasks.go:243,280,302` 与 `task_repeat.go:334,445` 使用）；`tasks.go:194-199` `GetRevision` 可读取；`internal/db/users.go` 无 revision/bump 函数（grep 无匹配）。`internal/db/workspace_artifacts.go` 与 `tasks.go` 同属 `db` 包，可调用未导出的 `bumpUserRevision`/`decodeTaskFiles`。 |
| `decodeTaskFiles` 语义/非法 JSON 跳过 | **已满足** | 设计 `§4.2:184` 写“解析 `files` JSON（复用 `decodeTaskFiles` 语义，非法/空数组跳过不报错）”；实际 `internal/db/tasks.go:24-34` 对 `""`/`"[]"`/`"null"`、非法 JSON、空数组均返回 nil（跳过，不覆盖原值），与设计一致。 |
| 前导 `/` 风格保留、目录前缀边界、affected 计数 | **已满足（有细节建议）** | `§4.2:184` 明确精确/目录前缀匹配（按目录边界）、原条目以 `/` 开头则新值带 `/`、否则不带；有改动才写回 `files` 并更新 `updated_at`；返回受影响任务数（任务数非条目数）。`§4.2:182` Service 已用 `NormalizeFilePath` 归一 old/new，`fsops.go:198,221,249,289` 传入的带前导 `/` 的 `srcRel/newRel` 会被归一；DB 比较时对条目去前导 `/`（并处理反斜杠）再匹配、保留原风格可基于现有代码实现。建议实现说明中明确条目归一化步骤（N-05）。 |
| rename/move/delete 与任务引用边界 | **已满足** | `§4.2:183` 在 `handleRename`/`handleMove` 磁盘操作成功后由 server helper 调用 Service `RenameTaskRefs`；`§4.2:185` 明确失败仅 warn（不改文件操作结果），任务删除/文件删除不修改 `tasks.files`（保持现状；`ListByTask` 仅返回仍存在的 artifact），与第 2 轮要求一致。 |
| 相关测试覆盖 | **NON-BLOCKING（N-03）** | `§8:264` T6 已覆盖带前导 `/` 的 `ListByTask` 与改名/移动后 `tasks.files` 同步，但未显式列目录前缀 move、`users.revision` 递增、非法 JSON 跳过；`§8:265` T7 未断言禁用时 `tasks.files`/`users.revision` 不变。建议补充。 |

**B-04 结论**：核心契约已闭合，无阻断；剩余为实现细节与测试补强（NON-BLOCKING）。

### B-01/B-02/B-05 及其余前序项复核

| 前序项 | V3 复核结论 | 证据与残留 |
|---|---|---|
| **B-01** | **仍关闭（核心 SQL 契约）** | `§4.2:169-175`、`§4.3:192` 保持 `length()/substr()` 精确二进制前缀，无 `len()`/`LIKE` 规范条款；T2（`§8:260`）仍覆盖大小写/目录前缀。前轮内存 SQLite 验证适用。残留：`§10:285` 风险表仍写旧 `ESCAPE`/`LIKE` 文案（N-01 非阻断）。 |
| **B-02** | **仍关闭（主路径）** | `§6:239` 包含 `aichat.go`；`§5.2:208,215` 保留 `ProducedBy` source 推导与 `handleAIChat` `withExecutionSource` 约定；`aichat.go:84-99` 有 `source/trigger` 与 recorder 块；`events.Source*`（`events.go:43-47`）与 `chat/pet/api/tool/job` 对齐；`execRunPipeline`/`runPipeline` 均传 source（`pipeline.go:329-354,595`）。残留：`§3:86` 旧枚举、`§5.2:208/215` 未写明 `executionSourceFromContext` 缺省 `api` 偏差/`handleAIChat` source 位置的精确条件（N-01/N-02 非阻断）；T5 仍未显式覆盖 pet/tool/job/unknown（N-03）。 |
| **B-05** | **仍关闭（核心契约）** | `§4.1:135`、`§4.2:176`、`§4.3:192`、`§8:260` T2 的跨工作区按最长 `root_path` 前缀重绑 `workspace_id`、单事务冲突回滚 `ErrArtifactConflict` 仍在。残留：无默认工作区时 `MoveArtifact` 目标选择行为与 Service/Store 职责归属未细化（N-06 非阻断）。 |
| `ListByTask` 契约（B-04 前半） | **仍关闭** | `§4.2:179` 保留前导 `/` 归一、非法条目跳过、去重、`path ASC, workspace_id ASC` 排序、任务不存在/无文件 `(nil,nil)`、禁用 `ErrDisabled`；T6 用 `files:["/notes/a.md"]`。 |
| `MovePath`/`DeletePath` SQLite 安全 | **仍关闭** | `§4.2:169-178`、`§4.3:192` 使用 `substr` 精确/目录边界，无 LIKE/len；`DeletePath` 不删磁盘；T2/T5 覆盖。 |

---

## 新发现与剩余 NON-BLOCKING 项（均不构成阻断）

### N-01 — 文档旧表述/旧枚举与规范条款不一致，需实施前清理

- **证据**：
  - `§3:86` 仍为 `produced_by ... -- 'chat'|'pipeline'|'upload'|'api'|'unknown'`，与 `§5.2:208,215` 的 `chat/pet/api/tool/job` + `upload`/`unknown` 不一致；
  - `§10:285` 风险缓解仍写“ESCAPE 处理 `%`/`_`；按目录边界匹配（`path=? OR path LIKE prefix/%`）”，与 `§4.2:169-175`、`§4.3:192` 的 `length()/substr()` 精确匹配相反；
  - `§4.3:190` 仍写“更新 `updated_at` 与 `revision`”，未指明 `tasks` 无 revision 列、实际由 `bumpUserRevision` 递增 `users.revision`（尽管 `§4.2:184` 已写清）；`§4.3:193` 将 `EnsureDefaultWorkspace` 写在 DB 实现段，而 `§4.1 Store` 无该方法（Service 方法定义见 `§4.2:180`）；
  - 首屏 `:7` 仍写“等待第 2 轮复审结果”、`§11:294` 仍写“授权独立设计审查”、变更记录 `:22` 未列 V3 修订；`§6:237` helper 描述未列 renameTaskRefs（但 `§4.2:183` 已明确 helper 调用）。
- **影响**：规范章节（§4.2/§4.3 正文）与摘要/风险表存在矛盾，若实现者只读风险表/DB 小节可能误用 `LIKE` 或误认为 `tasks.revision` 存在；不影响已明确的核心契约，但应在实施前统一。
- **建议**：V3 实施前同步修改 `§3:86` 枚举为实际取值、`§10:285` 改为 `length()/substr()` 精确匹配、`§4.3:190` 改为“更新 `tasks.updated_at`，经 `bumpUserRevision` 更新 `users.revision`”、`§4.3:193` 明确“保证 Store.CreateWorkspace 冲突返回 `ErrWorkspaceConflict`，由 Service `EnsureDefaultWorkspace` 重读”；更新首屏/§11/变更记录及 `§6:237`。

### N-02 — `§4.3:193` `EnsureDefaultWorkspace` 实现归属需明确

- **证据**：`§4.1:124-137` Store 接口仅有 `GetDefaultWorkspace`/`CreateWorkspace(ctx, ws Workspace)`，没有 `EnsureDefaultWorkspace`；`§4.2:180` 将 `EnsureDefaultWorkspace` 定义为 Service 方法；`§4.3:193` 却在“DB 实现”段写“`EnsureDefaultWorkspace` 并发冲突时重读返回既有默认工作区”。
- **影响**：方法归属表述不一致，可能导致实现者猜测是否需在 `*db.DB` 新增未声明接口；但 Service 层实现路径明确（GetDefaultWorkspace → CreateWorkspace(IsDefault=true) → 捕获 `ErrWorkspaceConflict` → GetDefaultWorkspace 重读），不构成阻断。
- **建议**： `§4.3:193` 改为“Store `CreateWorkspace` 将 name/root_path/默认唯一冲突映射为 `ErrWorkspaceConflict`；Service `EnsureDefaultWorkspace` 捕获后重读 `GetDefaultWorkspace` 返回既有默认（仍无则返回错误）”，并明确 `EnsureDefaultWorkspace` 不在 Store 接口。

### N-03 — 测试 T4/T6/T7 未显式覆盖 V3 新契约的若干断言

- **证据**：`§8:262` T4 仍为“工作区选择（默认懒创建；自定义 root_path 最长前缀匹配）；... `CreateWorkspace` 校验/重名/默认唯一/不能指向 procdata/隐藏路径”，未点名 `CreateWorkspace(rootPath="")`/`"/"` → `ErrInvalidPath`、创建的 `is_default=false`、`EnsureDefaultWorkspace` 返回 `is_default=true/root_path=""/name="Personal"` 及并发冲突重读；`§8:264` T6 未列目录前缀 move 的 `tasks.files` 替换、`users.revision` 递增/非法 JSON 跳过；`§8:265` T7 只断言 `workspaces`/`artifacts` 零行，未断言禁用时 `tasks.files` 与 `users.revision` 不变。
- **建议**：实施前在 T4 增补上述默认/空 rootPath 用例；T6 增补 `users.revision` 经 `GetRevision` 递增、目录前缀替换、保留前导 `/`、非法 JSON 跳过；T7 增补禁用 rename/move 不改 `tasks.files`/revision。

### N-04 — `EnsureDefaultWorkspace` 与自定义 `"Personal"` 重名的边缘（第 2 轮 N-05 仍在）

- **证据**：`§4.2:180` 固定 `Name:"Personal"`；`§3:71` `UNIQUE(org_id,user_id,name)`。若默认工作区尚未懒创建时先通过 `CreateWorkspace(name="Personal", rootPath="notes")` 创建自定义工作区，`EnsureDefaultWorkspace` 创建默认会因 name 冲突落入“重读”，而 `GetDefaultWorkspace` 按 `is_default=1` 仍无行。
- **建议**：保留默认名（禁止自定义占用 `"Personal"`，或在 `CreateWorkspace` 校验中拒绝该保留名），或在 `EnsureDefaultWorkspace` 对 name 冲突且重读无默认时返回明确错误/选择可用默认名；T4 覆盖。属于内部 Service 边缘场景，不阻断主流程。

### N-05 — `RenameTaskRefs`/`RenameTaskFileRefs` 若干可执行细节仍可更明确

- **证据/说明**：`§4.2:184`/`§4.3:190` 已定义 `decodeTaskFiles` 复用、前导 `/` 风格、目录边界、affected 任务数；但未明说扫描条目比较前是否对条目去前导 `/` 并 `\`→`/`（`fsops.go` 传入带 `/` 的 old/new 经 Service 归一，真实 `tasks.files` 条目带 `/`，实现必须对条目做同口径归一后再按 `p==old || strings.HasPrefix(p, old+"/")` 匹配并恢复原 `/` 风格）；也未明说单事务 `bumpUserRevision` 是调用一次（建议一次）还是每个受影响任务一次、是否更新 `users.updated_at`。`§4.2:182` 提到 `tasks==nil` 返回 nil，但未写 `store==nil` 时依赖 `Enabled()`（`§4.2:153` 已规定 store==nil 为禁用）。
- **建议**：在 `§4.2:184` 增补条目归一化规则、无改动/无匹配时的 0 返回值与不 bump revision、每事务 `bumpUserRevision` 一次（并说明是否更新 `users.updated_at`）；`RenameTaskRefs` 使用 `!s.Enabled() || s.tasks==nil` 短路。不影响可实现性，作为条件记录。

### N-06 — `MoveArtifact` 无默认工作区时的目标选择（第 2 轮 N-04 仍在）

- **证据**：`§4.2:176`/`§4.3:192` 规定按目标路径最长 `root_path` 前缀、缺省默认工作区重绑，但 `RecordWrite`（`§4.2:164`）只在无自定义匹配时创建默认；若默认工作区尚未创建且用户拥有自定义工作区，移动 artifact 到自定义 root 外时“缺省默认工作区”不存在。`Store.MoveArtifact(ctx, orgID,userID, oldPath,newPath)` 无目标 workspace 参数，设计让 DB `MoveArtifact` 逐行重绑，但 Service/Store 选择职责未写明（DB 可事务内查询 `workspaces` 实现，或需扩展签名）。
- **建议**：明确 `MoveArtifact` 在事务内查询 owner 工作区并执行选择规则，目标默认不存在时的行为（懒创建默认或返回 `ErrWorkspaceNotFound`/warn），并在 T4/T2 加用例。属于边界场景，不阻断主流程。

### N-07 — 其他前序 NON-BLOCKING 未变化

- **`RecordWrite` sha 读失败语义**：`§4.2:163` 写读失败“跳过记录”，而 `§3:84`/`§4.3:191` 允许 `sha256=""` 并按内容未知更新（不递增 version）；两条路径仍并存，建议统一并注明适用来源（第 2 轮 N-06）。
- **`NormalizeFilePath` 顺序**：`§4.2:155` 仍先 `path.Clean` 再拒绝 `.`/`..` 段；`a/../b` 会被 Clean 为 `b`，与“拒绝 `.`/`..` 段”字面契约不一致（根沙箱仍由现有 `safeJoin` 保护，不构成越权）；建议 Clean 前分段拒绝或明确接受语义（第 2 轮 N-03）。
- **`§4.1` 方法清单**：`§4.1:144-146` 的 `Service` 仅列 `NewService/Enabled`，未列出 `WriteObservation`、`RecordWrite/MovePath/DeletePath/ListByTask/CreateWorkspace/EnsureDefaultWorkspace/RenameTaskRefs` 签名（`§4.2` 已描述行为）；建议实现前补齐接口声明（第 2 轮 N-07）。
- **`§5.2:208` 埋点措辞**：实际写文件函数为 `execWriteFile`（`internal/server/aitools.go:2227-2255`，`fsWriteUnder` 在 `:2230`，RAG 钩子在 `:2245-2248`），`execAITool` 为分发（`:651-689`）；设计写“execAITool 的 write_file 成功分支”，建议改为 `execWriteFile` 成功分支以免钩错位置（`aitools.go` 已在边界内）。

### N-08 — 治理观察（非设计缺陷）

- **Manifest V4**：第 27、28 行重复登记 `DEL-138`（一行 `VERIFIED`、一行 `NOT_CREATED`），尚未登记本轮 `DEL-139`；建议 Maintainer 按治理流程修正（本 Reviewer 未修改 Manifest）。
- **V3 首屏/§11**：首屏 `:7` 仍写“等待第 2 轮复审结果后再决定”、`§11:294` 仍写“授权独立设计审查”，与已完成第 2 轮/当前第 3 轮状态不一致；`变更记录 :22` 未追加 V3 条目；建议同步。

---

## 核对通过项（V3 可实施性复核）

1. **B-03/B-04 关闭核对结论**：`EnsureDefaultWorkspace`（`§4.2:180`）唯一写 `root_path=""`、`is_default=true`、`name="Personal"`，`RecordWrite` 已使用它（`§4.2:164`）；`CreateWorkspace`（`§4.2:181`）强制非空 rootPath、固定 `is_default=false`、冲突 `ErrWorkspaceConflict`；DDL `§3:66,71-72,74` 唯一约束与 Service 行为一致；`RenameTaskRefs`（`§4.2:182`）归一化/短路/调用 `TaskFiles.RenameTaskFileRefs`，server 只经 helper（`§4.2:183`、`§5.1:202`），DB 实现基于真实 `tasks` 表与 `bumpUserRevision`/`users.revision`（`§4.2:184`；源码 `tasks.go:181-192`）。
2. **源码函数核对**：`bumpUserRevision(ctx, tx, userID)` 确实存在于 `internal/db/tasks.go:181-192`（`UPDATE users SET revision = revision + 1` 并 `SELECT` 读回），被 `UpdateTask/AddTask/DeleteTask` 及 `task_repeat.go` 使用；`GetRevision` 在 `tasks.go:194-199`；`users.go` 无同名/替代函数（grep 无匹配）；`decodeTaskFiles` 在 `tasks.go:24-34` 对空/非法 JSON 返回 nil，符合设计“跳过不报错”。`*db.DB` 与这些函数同包，新文件可直接复用。
3. **DDL/迁移与 E2E 摘要**：`§3:61-96` 两表/索引/FK/级联与 down 顺序仍合法；`§7:250-251` 的 `Entries 64→66`、`UpFiles 32→33`、`E2EMigrationsFinalVersion 32→33` 与现状 `e2e_schema_digest.go:16-17,70`、`e2e_bootstrap.go:29,65` 匹配；`migration_baseline_test.go` 需增加 `workspaces`/`artifacts` 表及关键列；T8 必跑要求仍在。
4. **埋点与路径安全**：`execWriteFile`（`aitools.go:2227-2255`）、`handleUpload`（`upload.go:48-117`，逐文件 `saveUploadFile` 在 `:96`）、`handleRename`（`fsops.go:184-233`，`os.Rename` 在 `:217`）、`handleMove`（`fsops.go:239-296`，`os.Rename` 在 `:284`）、`handleDeleteFile`（`fsops.go:146-178`，`os.RemoveAll` 在 `:167`）均有明确成功 hook 点；`withToolContext`（`pipeline.go:48-75`）将 `stepCtx` 作为 request context，`aiToolRunCtx`（`ai.go:127-134`）在无 `aiRunCtxKey` 时回退 `ctx.Request().Context()`，`runPipeline` exec 回调（`pipeline.go:379-411`）可注入 stepID；`execRunPipeline`（`:595`）传 `SourceTool`，`runPipeline`（`:329-354`）设 recorder/source；`procdata.InPayload` 内部 `Normalize` 补前导 `/`（`procdata.go:44-61`），路径排除可用；所有路径安全仍依赖现有 `resolveUserPathSafe`/`userRoot`，S3 不修改。
5. **范围/行为不变**：`§6:230-245` 仍不改旧表/前端/HTTP 路由/`internal/pipeline`/`internal/events`/`go.mod`；`§5.4:225-226` 保持行为等价；配置 `WorkspaceArtifactsConfig` 缺省 true 与 `ExecutionLogConfig`（`config.go:28-37`）及 `mergeConfig`（`:705-707`）模式一致，`newWithDeps`（`app.go:65-91`）装配方式与 `execEvents`（`:88-90`）一致；`&Server{}` nil-safe 与 helper 短路约定仍在。

---

## 结论与是否可进入用户批准/实施授权

- **整体结论**：**CONDITIONAL PASS**（无 BLOCKING；`B-03`、`B-04` 已关闭；`B-01`/`B-02`/`B-05` 主契约仍关闭；N-01~N-08 为非阻断条件/建议）。
  - **B-03**：`EnsureDefaultWorkspace`（`§4.2:180`）成为 `root_path=""` 唯一合法入口并创建 `is_default=true`/`name="Personal"`，`RecordWrite` 已改调用它（`§4.2:164`）；`CreateWorkspace`（`§4.2:181`）强制非空 rootPath、固定 `is_default=false`、冲突 `ErrWorkspaceConflict`；DDL 唯一索引一致；`§4.3:193` 无遗留 `?`。
  - **B-04**：Service `RenameTaskRefs`（`§4.2:182`）定义完整，server 只经 helper（`§4.2:183`、`§5.1:202`），DB `RenameTaskFileRefs`（`§4.2:184`、`§4.3:190`）基于真实 `tasks` 表并复用已存在的 `bumpUserRevision`/`users.revision`（`tasks.go:181-192`）、`decodeTaskFiles`（`tasks.go:24-34`）、保留前导 `/` 风格、目录边界、affected 任务数；rename/move/delete 任务引用边界明确。
- **是否可进入用户批准与实施授权**：**可以进入（CONDITIONAL PASS，附非阻断条件）**。建议用户在批准/授权实施时将 N-01/N-02 的文档矛盾（尤其 `§4.3:190`、`§4.3:193`、`§3:86`、`§10:285`）清理与 N-03 的 T4/T6/T7 断言补齐纳入实施任务/验收；这些不影响 V3 核心设计成立，也无需再走一轮完整设计审查（若治理要求所有条件先落到设计 V3.1，再按流程更新即可）。**本审查结论不代表用户批准、验收或实施授权**。
- **声明**：本次仅静态审查与只读检查，未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件 `DESIGN_REVIEW_WORKSPACE_ARTIFACT_ROUND3.md`。Manifest V4 未修改（重复 `DEL-138`、未登记 `DEL-139` 由 Maintainer 后续按治理流程处理）。
