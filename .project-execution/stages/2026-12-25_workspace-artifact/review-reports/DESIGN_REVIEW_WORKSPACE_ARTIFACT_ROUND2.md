# Workspace/Artifact 元数据（P0-S3）详细设计独立复审报告（第 2 轮）

## 首屏摘要（面向人）

- **一句话结论**：V2 已实质关闭第 1 轮的大部分阻断项——`B-01` 目录前缀 SQL 改为 `length()/substr()` 精确大小写敏感匹配（已在内存 SQLite 验证）、`B-02` 将 `aichat.go` 纳入边界并在 `handleAIChat` 补 source context、`B-05` 规定了移动时按目标路径重绑 `workspace_id` 及冲突回滚；但仍有 **2 项 BLOCKING 残留**（`B-03`、`B-04`）：`CreateWorkspace` 仍把空 `rootPath` 定义为“默认”却创建 `is_default=false`，与 DDL 唯一约束、`RecordWrite` 的 `is_default=1` 调用直接矛盾；`RenameTaskFileRefs` 的直接 DB 调用与“只通过 helper、禁用短路”冲突，且“更新 updated_at 与 revision”未落到 `tasks` 无 `revision` 列、应经 `bumpUserRevision` 更新 `users.revision` 的真实机制，另遗留 `ErrWorkspaceNotFound?`。**整体结论 FAIL**，当前不可进入用户批准与实施授权；需修订 V3 关闭 B-03/B-04 残留并清理矛盾表述后重新独立复审。
- **当前状态**：`DEL-138` 第 2 轮独立设计审查完成（仅静态只读核对；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；`DEL-136` V2 待审/待修订，实施未授权，仓库中无 S3 代码与 `000033` 迁移。
- **用户需要做什么**：暂不批准详细设计/不授权实施；要求设计者修订 `DEL-136` 为 V3，明确默认工作区创建的唯一入口与 `CreateWorkspace(rootPath="")` 行为、明确 `RenameTaskFileRefs` 的调用/开关/事务/`users.revision` 契约并删除 `§4.3:189` 的 `?`，同步更新 `§3:86` 枚举注释与 `§10:281` 的旧 LIKE/ESCAPE 风险描述后重新提交审查。
- **关键要点**：
  1. **B-01 已关闭（核心契约）**：`§4.2:167-178`、`§4.3:188` 使用 `path = old OR (length(path) > length(old) AND substr(path,1,length(old)+1) = old || '/')` 精确二进制前缀，不再用 `LIKE`/`len()`；本机 `sqlite3 :memory:` 验证 `notes/a.md`、`notes` 命中而 `Notes/b.md`、`notes2/c.md` 不命中；仅剩 `§10:281` 风险表旧描述（NON-BLOCKING）。
  2. **B-02 已关闭（主路径）**：`§5.2:204,211`、`§6:235` 把 `aichat.go` 纳入边界并在 `handleAIChat` 的 recorder 创建处补 `withExecutionSource(runCtx, source, trigger)`；`aichat.go:84-99` 已存在 `source/trigger` 变量，`events.Source*` 取值（`events.go:43-47`）与 `chat/pet/api/tool/job` 对齐；`execRunPipeline`/`runPipeline`/`withToolContext`/`aiToolRunCtx` 链路可传递 source（`pipeline.go:48-75,329-354,379-411,595`、`ai.go:127-134`）。剩余为 `executionSourceFromContext` 缺省 `api/api` 与设计“无 source → unknown”的偏差、DDL 枚举注释旧值等 NON-BLOCKING。
  3. **B-03 未完全关闭（BLOCKING）**：`§4.2:180` 称 `rootPath` 经 `NormalizeWorkspaceRoot`（允许空串 = 默认、不能重复默认/名字/root_path）但“创建的 workspace `is_default=false`”，与 `§3:66,72`（空 `root_path` 为默认、`UNIQUE(org_id,user_id,root_path)`）及 `§4.2:164`（`RecordWrite` 调 `CreateWorkspace(默认 Personal, root_path='', is_default=1)`，而 `CreateWorkspace` 签名无 `is_default` 参数）矛盾；`§4.3:189` 还遗留 `ErrWorkspaceNotFound?`。
  4. **B-04 部分关闭（BLOCKING 残留）**：`ListByTask` 错误/排序/前导 `/` 契约与 T6 已补齐（`§4.2:179`、`§8:260`）；但 `§4.2:181` 直接调用 `db.RenameTaskFileRefs` 与 `§5.1:198`“所有调用点只通过 helper 且 `s.workspaces==nil` 短路”及 `§4.2:153` 禁用零 DB 调用冲突；`§4.1:141` 的 `TaskFiles.RenameTaskFileRefs` 无 Service 出口；`§4.2:181`/`§4.3:186` 写“更新 `updated_at` 与 `revision`”，而 `tasks` 表无 `revision` 列（`000002_tasks.up.sql:3-25`），实际为 `users.revision`（`000001_core.up.sql:17`）经 `bumpUserRevision`（`internal/db/tasks.go:181-192`）递增；且 `fsops.go:198,221,249,289` 传入的 `oldRel/newRel` 带前导 `/`，需明确归一化与保留条目前导 `/` 规则。
  5. **B-05 已关闭（核心契约）**：`§4.1:135`、`§4.2:176`、`§4.3:188`、`§8:256` 已规定按目标路径最长 `root_path` 前缀重绑 `workspace_id`、单事务冲突回滚 `ErrArtifactConflict`；剩余为无默认工作区时的边界说明等 NON-BLOCKING。
- **未决问题 / 风险**：`§4.3:189` 遗留 `?`；`§3:86` `produced_by` 注释仍为 `'chat'|'pipeline'|'upload'|'api'|'unknown'`；`§10:281` 仍写 `ESCAPE`/`LIKE`；`NormalizeFilePath` 仍是先 `path.Clean` 后拒绝 `.`/`..`（V1 N-05）；`WriteObservation`/Service 方法签名未在 `§4.1` 完整给出；`RecordWrite` “读失败跳过”与 `sha256=""` 更新规则需统一；`MoveArtifact` 目标默认工作区不存在、`EnsureDefaultWorkspace` 与自定义 `Personal` 重名边界需澄清。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-138` |
| Stage | `2026-12-25_workspace-artifact` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-25 |
| 文档类型 | `DESIGN_REVIEW`（第 2 轮） |
| 审查对象 | `DEL-136` Workspace/Artifact 元数据（P0-S3）详细设计 V2 |
| 前序审查 | `DEL-137` 第 1 轮设计审查（V1，FAIL：B-01~B-05） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer，未参与 P0-S3 设计、实施或决策；仅依据只读设计/治理文档、上游架构、S1/S2 基线与现状源码独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或实施授权。 |
| 本轮结论 | **FAIL**（仍未关闭的 BLOCKING：B-03、B-04；B-01/B-02/B-05 主契约已关闭，余下为 NON-BLOCKING） |

---

## 审查对象与版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-25_workspace-artifact/MANIFEST.md` | V3（`DEL-138` 登记为 NOT_CREATED） |
| 详细设计（受审） | `/data/workspace/workbench/.project-execution/stages/2026-12-25_workspace-artifact/design/DESIGN_WORKSPACE_ARTIFACT.md` | `DEL-136` V2 / SUBMITTED |
| 第 1 轮审查报告 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_workspace-artifact/review-reports/DESIGN_REVIEW_WORKSPACE_ARTIFACT.md` | `DEL-137` V1 / VERIFIED |
| 决策记录 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_workspace-artifact/decisions/DECISION_RECORD_WORKSPACE_ARTIFACT_DESIGN_SCOPE.md` | `DEL-135` / `DEC-20261225-011` |
| 源码基线 | git `HEAD` = `6df97c8`（S2 实现后工作区；只读核对） | 只读 |
| 重点核对源码 | `internal/server/{pathfs.go,fsx.go,fsops.go,upload.go,aitools.go,ai.go,aichat.go,pipeline.go,pipeline_http.go,execution_shadow.go,app.go,server.go}`、`internal/procdata/procdata.go`、`internal/events/events.go`、`internal/db/{tasks.go,db.go,tasks.go,e2e_schema_digest.go,e2e_bootstrap.go,migration_baseline_test.go,migrations/000001_core.up.sql,migrations/000002_tasks.up.sql}`、`internal/config/config.go`、`config.yaml`、`frontend/src/components/modal/FilePickerModal.vue`、`frontend/src/components/editor/EditorArea.vue` | 只读 |
| S3 不存在性核对 | `internal/workspace/`、`internal/db/workspace_artifacts.go` 不存在；`internal/db/migrations/` 最新为 `000032_execution_events.{up,down}.sql` | 只读 `ls` |

---

## 方法与限制

1. **静态对照**：逐项复核 V2 相对 `DEL-137` 的修订，核对 `DESIGN_WORKSPACE_ARTIFACT.md` 的 `§3` DDL、`§4` 接口/契约、`§5` Server 埋点与装配、`§6` 文件边界、`§7` E2E 摘要、`§8` 测试设计与现状源码。
2. **只读检查**：仅使用 Read/Grep 及只读 shell（`ls`、`git status --porcelain`、`git rev-parse --short HEAD`、`sqlite3 :memory:`）；`git status` 显示`.project-execution` 治理文件有既有的未提交修改/未跟踪目录（非本 Reviewer 修改）；未运行项目测试/构建/vet（设计未实施），未修改任何文件。
3. **SQLite 只读验证**：`sqlite3 :memory:` 执行 V2 `§4.2:171-174` 的同款前缀条件于 `notes/a.md`、`notes`、`Notes/b.md`、`notes2/c.md`，返回 `1/1/0/0`，确认大小写敏感与目录边界正确；未执行任何落盘 SQL。
4. **限制**：设计尚未实施；审查结论针对 V2 设计文本的正确性、可实现性、一致性与验收可验证性，未验证未来实现运行时行为。

---

## 第 1 轮阻断项逐项关闭核对（B-01~B-05）

| 编号 | 第 1 轮主题 | V2 核对结论 | 主要证据与说明 |
|---|---|---|---|
| **B-01** | 目录前缀 SQL `len()`/不区分大小写 `LIKE`/ESCAPE | **已关闭（核心 SQL 契约）** | `§4.2:167-178`、`§4.3:188` 明确 `length()`/`substr()` 二进制精确比较、新路径 `substr(path,length(?old)+1)` 拼接、大小写敏感；`§8:256` T2 增加 `notes/` 不匹配 `Notes/` 用例。内存 SQLite 验证通过。仅 `§10:281` 风险表仍写旧 `ESCAPE`/`LIKE`（N-01）。 |
| **B-02** | Chat/Pet source 不可达、边界不含 `aichat.go`、枚举矛盾 | **已关闭（主路径）** | `§6:235` 把 `internal/server/aichat.go` 纳入修改边界；`§5.2:204,211` 明确 `ProducedBy` 取 source，`handleAIChat` 补 `withExecutionSource(runCtx, source, trigger)`。`aichat.go:84-99` 已有 `source/trigger` 与 `if run.execRecorder != nil` 块（可在 `ctx.Values().Set(aiRunCtxKey, runCtx)` 前包装）；`events.go:43-47` 的值与 `chat/pet/api/tool/job` 一致；`execRunPipeline`（`pipeline.go:595`）与 `runPipeline`（`:329-354`）已传 source。剩余为缺省 `api` 与 `unknown` 偏差、DDL 注释旧枚举、T5 覆盖不全（N-02）。 |
| **B-03** | 默认 `root_path=''` 与路径规范化拒绝空串矛盾 | **未完全关闭（BLOCKING 残留）** | 规范化拆分正确（`§4.2:154-157` `NormalizeFilePath` 拒绝空串、`NormalizeWorkspaceRoot` 允许空串）。但 `§4.2:180` 允许 `CreateWorkspace` 的 `rootPath` 空串（= 默认）却规定创建 `is_default=false`，与 `§3:66,72` 空 `root_path` 默认语义及 `UNIQUE(org_id,user_id,root_path)` 冲突；`§4.2:164` 的 `RecordWrite` 调 `CreateWorkspace(默认 Personal, root_path='', is_default=1)`，但 `§4.2:180` 的 `CreateWorkspace` 无 `is_default` 参数且称创建 `is_default=false`。`EnsureDefaultWorkspace` 才是正确的内部默认创建入口。另 `§4.3:189` 遗留 `ErrWorkspaceNotFound?`。 |
| **B-04** | `ListByTask` 契约/前导 `/`/rename-move 任务关联 | **部分关闭（BLOCKING 残留）** | `ListByTask` 已明确：`§4.2:179` 归一化 `tasks.files`（含前导 `/`）、非法跳过、去重、按 `path ASC, workspace_id ASC` 排序、任务不存在/无文件 `(nil,nil)`、禁用 `ErrDisabled`；T6（`§8:260`）已用 `files:["/notes/a.md"]`。rename/move 同步 `tasks.files` 已新增 `RenameTaskFileRefs`（`§4.1:141`、`§4.2:181`、`§4.3:186`）。但（1）`§4.2:181` 直接调用 `db.RenameTaskFileRefs`，与 `§5.1:198` 只通过 helper 且 `s.workspaces==nil` 短路冲突，Service 无导出方法，禁用时是否改写 `tasks.files` 未定且 T7 未断言；（2）`§4.2:181`/`§4.3:186` 的“更新 `updated_at` 与 `revision`”未说明 `tasks` 无 `revision` 列，应为 `users.revision` 经 `bumpUserRevision` 递增，并明确事务内 +1 次数及 `tasks.updated_at`/`users.updated_at`；（3）`fsops.go:198,221,249,289` 的旧/新路径带前导 `/`，`RenameTaskFileRefs` 的输入归一化、目录边界、条目前导 `/` 保持规则需写入契约；（4）`§4.3:189` 仍留 `ErrWorkspaceNotFound?`。 |
| **B-05** | `MovePath` 跨工作区不重绑 `workspace_id` | **已关闭（核心契约）** | `§4.1:135` `Store.MoveArtifact` 注明按目标路径重绑、冲突返回 `ErrArtifactConflict`；`§4.2:176` 明确逐条计算新路径、按最长 `root_path` 前缀选目标工作区、单事务更新 `workspace_id,path`、目标冲突回滚；`§4.3:188` DB 实现一致；T2（`§8:256`）覆盖跨工作区重绑与冲突回滚。剩余为默认工作区不存在时边界与 Service/Store 选择逻辑归属澄清（N-04）。 |

---

## BLOCKING 详细说明（仍未关闭）

### B-03（残留）— `CreateWorkspace` 空 `rootPath`/`is_default` 语义与 DDL、`RecordWrite` 自相矛盾

- **证据**：
  - 设计 `§3:66`：`root_path TEXT NOT NULL DEFAULT '' -- '' = 默认工作区（覆盖整个用户根）`；`§3:72`：`UNIQUE (org_id, user_id, root_path)`；`§3:74`：`CREATE UNIQUE INDEX idx_workspaces_default ... WHERE is_default = 1`。
  - 设计 `§4.2:180`：`CreateWorkspace(...)` “`rootPath` 经 `NormalizeWorkspaceRoot`（允许空串 = 默认，但不能重复默认/重复名字/重复 root_path，否则 `ErrWorkspaceConflict` 新哨兵）……创建的 workspace `is_default=false`；`EnsureDefaultWorkspace` 内部使用 `is_default=true, root_path="", name="Personal"`（并发冲突时重读）”。
  - 设计 `§4.2:164` `RecordWrite` 第 2 步：“无则 `GetDefaultWorkspace`，不存在则 `CreateWorkspace(默认 Personal, root_path='', is_default=1)`（懒创建，唯一约束冲突时重读）”。
  - 设计 `§4.3:189` 仍有未定稿句：“`CreateWorkspace` 默认工作区唯一索引冲突返回 `ErrWorkspaceNotFound`? 返回封装错误供 Service 冲突重读。”
  - 现状 `000002_tasks.up.sql` 无 `revision` 列与 `000001_core.up.sql:17` 见 B-04；此处 DDL 自身 `UNIQUE(org_id,user_id,root_path)` 与 `is_default` 语义如上述。
- **矛盾/影响**：
  1. 若调用 `CreateWorkspace(name="X", rootPath="")` 且默认工作区尚不存在：按 `§4.2:180` 会创建一条 `is_default=false, root_path=""` 的行；它占据了 `(org_id,user_id,root_path="")` 唯一键，并使根路径被非默认工作区宣称覆盖。随后 `EnsureDefaultWorkspace`/`RecordWrite` 创建默认工作区（`root_path=""`）必然触发唯一冲突；`GetDefaultWorkspace`（按 `is_default=1`）重读仍无默认 → 默认工作区永远无法创建，所有未命中自定义 root 的写入都会持续失败/warn。
  2. 若默认工作区已存在：`CreateWorkspace(rootPath="")` 同样因 `UNIQUE(org_id,user_id,root_path)` 冲突；但 `§4.2:180` 又说“允许空串 = 默认”，实现者无法判断应返回 `ErrWorkspaceConflict`、应转入 `EnsureDefaultWorkspace` 并返回默认行，还是应创建非默认空 root 行。
  3. `§4.2:164` 要求调用 `CreateWorkspace(..., is_default=1)`，但 `§4.2:180` 的方法签名只有 `name, rootPath, template` 且明确创建 `is_default=false`；`EnsureDefaultWorkspace` 才是 `is_default=true` 的入口。按蓝图实现 `RecordWrite` 会创建非默认默认工作区或编译不通过/参数被忽略。
  4. `§4.3:189` 的 `ErrWorkspaceNotFound?` 与 `§4.2:180` 的 `ErrWorkspaceConflict` 矛盾，DB 层唯一冲突映射未定，T4“默认唯一”断言无法确定期望。
- **建议**：
  - 将 `CreateWorkspace` 收窄为**只创建自定义非默认工作区**：`rootPath` 必须经 `NormalizeWorkspaceRoot` 后非空，否则 `ErrInvalidWorkspace`（或明确约定空串直接 `ErrWorkspaceConflict`）；不允许创建 `root_path=""` 的行。
  - 默认工作区唯一创建入口改为 `EnsureDefaultWorkspace`（`is_default=true, root_path="", name="Personal"`，冲突后 `GetDefaultWorkspace` 重读）；`RecordWrite` 第 2 步改用 `EnsureDefaultWorkspace`，并明确并发重读仍无默认时的错误/warn 行为。
  - 删除 `§4.3:189` 的 `?`，统一 DB 唯一冲突返回 `ErrWorkspaceConflict` 或包装错误（由 Service 重读/映射），并在 T4 增加 `CreateWorkspace(rootPath="")` 的明确期望用例与“自定义工作区先于默认工作区创建/懒创建默认”用例。

### B-04（残留）— `RenameTaskFileRefs` 调用路径/禁用开关/任务 revision 机制与输入归一未闭合

- **证据**：
  - 设计 `§4.1:139-142`：`TaskFiles` 接口新增 `RenameTaskFileRefs(ctx, orgID, userID int64, oldPath, newPath string) (int, error)`；`Service` 结构（`§4.1:144-146`）仅列 `NewService/Enabled`，没有 `RenameTaskFileRefs`/转发的导出方法，`tasks TaskFiles` 属于 Service 私有字段。
  - 设计 `§4.2:181`：“S3 在 `handleRename`/`handleMove` 磁盘操作成功后、artifact `MovePath` 前后，调用新增 `db.RenameTaskFileRefs(ctx, orgID,userID, oldRel, newRel)`……并按既有规则更新 `updated_at` 与 `revision`……失败仅 warn”。
  - 设计 `§5.1:198`：“所有调用点只通过 helper `s.workspaceRecordWrite(ctx, ...)` 等；先用 `if s == nil || s.workspaces == nil` 短路，错误仅 `slog.Warn(...)`，**绝不改变文件操作/HTTP 响应**”；`§4.2:153`：“`enabled=false` 或 `store==nil` → `Enabled()==false`；`RecordWrite/MovePath/DeletePath` 直接返回 nil；读取方法返回 `ErrDisabled`（或领域错误）；零 DB 调用.”
  - 现状 `000002_tasks.up.sql:3-25`：`tasks` 表列包含 `id,user_id,org_id,title,...,files,...,created_at,updated_at`，**没有 `revision` 列**；`000001_core.up.sql:17` `users.revision INTEGER NOT NULL DEFAULT 1`；`internal/db/tasks.go:181-192` `bumpUserRevision(ctx, tx, userID)` 执行 `UPDATE users SET revision = revision + 1 WHERE id = ?` 并读回；`UpdateTask`（`:202-251`）在事务内调用 `bumpUserRevision` 且 `:247` 另更新 `users.updated_at`；`AddTask`/`DeleteTask` 也经该方式递增 `users.revision`。
  - 设计 `§4.2:181`/`§4.3:186` 写“更新 `updated_at` 与 `revision`”，未指出表/列与事务次数；`§4.3:186`：`RenameTaskFileRefs` 在事务内遍历该 owner 任务、按规范化后的精确/目录前缀替换 `files` JSON 条目（保留前导 `/` 风格）、更新 `updated_at` 与 `revision`，返回受影响任务数。
  - 现状 `internal/server/fsops.go:198,221`（rename 的 `srcRel`/`newRel`）、`:249,289`（move 的 `srcRel`/`newPath`）均带前导 `/`（`resolveFsEntrySafe`/`resolveUserPathSafe` 返回 `cleanRel="/..."`，见 `pathfs.go`/`fsx.go`）；`tasks.files` 由前端保存 `/notes/a.md`（`FilePickerModal.vue:75-79`），设计 `§4.2:181` 要求“按规范化后的精确/目录前缀替换……保留原有前导 `/` 风格”，但未说明是 `handleRename/handleMove` 先把 `srcRel/newRel` 归一为无前导 `/` 再调用，还是 `db.RenameTaskFileRefs` 内部归一化并比较。
  - 设计 `§4.3:189` 遗留 `CreateWorkspace` 冲突 `ErrWorkspaceNotFound?`（同一未决句也属于 B-04 原要求“删除所有 `?`”）。
- **矛盾/影响**：
  1. **调用路径与禁用门控矛盾**：`§4.2:181` 明确写 `db.RenameTaskFileRefs` 直接调用，这会绕过 `§5.1:198` 的 helper/`s.workspaces==nil` 短路和 `Service` 注入；在 `workspace_artifacts.enabled=false` 时 rename/move 仍会写 `tasks`（并递增 `users.revision`），使“禁用零副作用/旧行为不变”存疑；T7 只断言 `workspaces/artifacts` 零行，不会发现该差异。若改为只通过 helper 且禁用短路，则需说明 `Service` 如何暴露（当前 `TaskFiles` 接口方法未被 Service 使用），`&Server{}` nil 测试下不能 panic。
  2. **revision 目标错误/不可实现**：`tasks` 无 `revision` 列，按字面“更新 tasks 的 revision”会 SQL 失败；若实现者自行改用 `users.revision`，还需明确：一个 rename/move 事务只 `bumpUserRevision` 一次还是每个受影响任务一次（`bumpUserRevision` 每次 +1）、是否也更新 `users.updated_at`、是否对未变化任务不更新 `tasks.updated_at`/不增加 revision、失败时整个事务回滚但仅 warn。现稿无法直接编码，也无法确定 T6 对 revision 的断言。
  3. **路径匹配可能全部失配**：若 `handleRename/handleMove` 直接把带前导 `/` 的 `oldRel/newRel` 传给 `db.RenameTaskFileRefs`，而内部把 `tasks.files` 条目归一为无前导 `/` 后比较（或反之），容易出现 `oldPath="/notes"` 与任务条目 `"notes/a.md"` 不匹配，导致 `tasks.files` 不更新、T6 失败；`oldPath` 自身含 `%`/`_` 时也需 Go 字符串边界比较（`p==old || strings.HasPrefix(p, old+"/")`，区分大小写），不能引入 SQL LIKE。
  4. **未决 `?` 残留**：`§4.3:189` 的 `ErrWorkspaceNotFound?` 与 `§4.2:180` 新增 `ErrWorkspaceConflict` 不一致，属于第 1 轮 B-04/N-02 明确要求删除的未定稿。
- **建议**：
  - 在 `§4.1` 明确 Service 暴露方法（如 `RenameTaskRefs`/`RenamePathRefs`），或明确由 Server helper 在 `s.workspaces != nil` 时调用 `s.db.RenameTaskFileRefs`；统一 `§4.2:181` 与 `§5.1:198` 的表述，定义 `workspace_artifacts.enabled=false` 时是否完全不改写 `tasks.files`（建议跟随开关短路，保持禁用零副作用；若决定即使禁用也同步任务引用，则需在 §1.2/§4.2/§5.4 明确并让 T7 断言）。
  - 将 DB 契约写成可执行细节：事务内遍历 `SELECT id, files FROM tasks WHERE org_id=? AND user_id=?`；解析/规范化条目（旧/新路径均先按无前导 `/` 归一，条目保留其前导 `/` 风格）；精确 `p==old` 或目录前缀 `strings.HasPrefix(p, old+"/")`（大小写敏感，目录边界）；仅对发生变化的行 `UPDATE tasks SET files=?, updated_at=datetime('now')`；事务内调用 `bumpUserRevision(ctx, tx, userID)` 一次（明确 +1 次数）并按既有 `UpdateTask` 规则更新 `users.updated_at`；失败回滚，返回受影响任务数或 `ErrWorkspaceConflict`/具体错误由调用方 warn；`§4.3:189` 删除 `?` 统一为 `ErrWorkspaceConflict` 或封装错误。
  - 在 T6 增加断言：带前导 `/` 的 rename/move、目录前缀 move、大小写边界、`tasks.files` 条目保持 `/` 风格、`updated_at` 变化、`users.revision` 递增可被 `GetRevision` 读到；T7 增加禁用时 `tasks.files`/`users.revision` 不变（若采用禁用短路）。

---

## NON-BLOCKING 说明

#### N-01 — B-01/B-02 残留文档与旧表述清理（与规范条款矛盾，但不应照旧实现）

- **证据**：`§3:86` `produced_by TEXT NOT NULL DEFAULT '' -- 'chat'|'pipeline'|'upload'|'api'|'unknown'`，与 `§5.2:204,211` 的 `chat/pet/api/tool/job`（及 upload、unknown）不一致；`§10:281` 风险缓解仍写“ESCAPE 处理 `%`/`_`；按目录边界匹配（`path=? OR path LIKE prefix/%`）”，与 `§4.2:169-175`、`§4.3:188` 的 `length()/substr()` 精确匹配相反；`§4.3:189` 仍留 `ErrWorkspaceNotFound?`（见 B-03/B-04）。
- **建议**：修订 V3 时同步清除旧枚举/旧 LIKE/ESCAPE/`?` 文案；`§4.2:171-174` 的 `?old`/`?new` 为蓝图记号，实施时使用 `:old`/`:new` 或位置 `?` 绑定（SQLite 不识别 `?name` 语法），并在 `§4.2` 注明。

#### N-02 — `ProducedBy` 缺省 `unknown` 与 `handleAIChat` source 放置细节

- **证据**：`§5.2:204` 写 `ProducedBy=executionSourceFromContext(aiToolRunCtx(ctx)) 的 source（...无 source → unknown）`；实际 `executionSourceFromContext`（`internal/server/execution_shadow.go:61-68`）缺省返回 `events.SourceAPI, events.SourceAPI`（不是空/unknown），且返回两个值。`§5.2:211` 称在 `handleAIChat`“创建 recorder 的同一处”补 `runCtx = withExecutionSource(runCtx, source, trigger)`；`aichat.go:70-72` 已先将初始 `runCtx` 写入 `ctx.Values().Set(aiRunCtxKey, runCtx)`，`:93-95` 仅在 `run.execRecorder != nil` 时 `withExecutionRecorder` 并重写 `aiRunCtxKey`。若 `withExecutionSource` 放在 `if run.execRecorder != nil` 内且执行日志被禁用/`startExecution` 失败（recorder==nil），chat 的 `write_file` 取不到 source，按旧 helper 返回 `api` 而非 `unknown`；若放在块外则必须同步更新 `aiRunCtxKey` 的 Values。
- **建议**：在 Server helper（`internal/server/workspace_artifacts.go` 新文件）实现独立 `ProducedBy` 推导：检查 context 是否存在 execution source/recorder，存在则取其 source（`chat/pet/api/tool/job`），不存在返回 `unknown`（不要直接依赖 `executionSourceFromContext` 的 `api` 缺省）；`handleAIChat` 明确无条件设置 source 并更新 `aiRunCtxKey`（或在 rec==nil 分支也设置），T5 补 `pet`、`tool`、`job` 与无 source→`unknown` 断言；DDL 注释改为实际枚举。

#### N-03 — `NormalizeFilePath` 的 `path.Clean` 先于拒绝 `.`/`..` 段（V1 N-05 未处理）

- **证据**：`§4.2:155` 仍为“反斜杠转 `/`；`path.Clean`；去前导/尾随 `/`；**拒绝空串**、`.`、`..` 段、控制字符、盘符”；`path.Clean("a/../b")` 得 `b`、`path.Clean("./a")` 得 `a`，若严格按“拒绝 `.`/`..` 段”契约应先分段检查再 Clean；现状 `safeJoin`（`pathfs.go:255-275`）仍做根边界保护，属规范化契约一致性而非越权漏洞。
- **建议**：在 Clean 前拆分 `/`/`\` 段拒绝 `.`/`..`（或明确 Clean 后接受语义并修改 T3/T4 断言），并补 `a/../b`、`./a`、`a//b` 用例。

#### N-04 — `MoveArtifact` 目标默认工作区不存在与 Service/Store 职责边界

- **证据**：`§4.2:176` 称 `MovePath` 按“最长 `root_path` 前缀，缺省默认工作区”重绑，但 `RecordWrite`（`§4.2:164`）仅在“无自定义匹配”时才懒创建默认工作区；若用户先创建自定义工作区并只在其 root 下写入（默认工作区未创建），随后把 artifact 移出其 root，目标“缺省默认工作区”不存在。`§4.2:176` 未规定此时是创建默认、返回 error（调用方 warn、artifact 仍属旧 workspace）或不迁移；`§4.3:188` 称由 DB `MoveArtifact` 逐行重绑，但 `MovePath`（Service）如何把“目标 workspace 选择”交给无 workspace 参数的 `Store.MoveArtifact` 未写明（只能由 DB 内重复实现选择规则，或 Service 先查后逐行调用，无法保证单事务）。
- **建议**：明确 `MoveArtifact` 在 DB 事务内查询 owner 工作区并复现选择规则（或为 Store 增加批量/目标 workspace 参数）；目标默认工作区不存在时定义行为（建议在事务内懒创建默认工作区或返回明确 error 并文档化）；T4 增加“无默认工作区时跨 root 移动”用例。

#### N-05 — `EnsureDefaultWorkspace` 与自定义 `Personal` 重名、`CreateWorkspace` 名称/模板细节

- **证据**：`§4.2:180` `EnsureDefaultWorkspace` 固定 `name="Personal"`；`workspaces` 有 `UNIQUE(org_id,user_id,name)`（`§3:71`）。若用户先通过 `CreateWorkspace(name="Personal", rootPath="notes")` 创建自定义工作区（默认尚不存在），后续懒创建默认会因 name 唯一冲突进入“重读”，`GetDefaultWorkspace` 按 `is_default=1` 仍查不到默认；`RecordWrite` 将无法完成默认创建。`§3:68` DDL `template` 默认 `''`，`§4.2:180` 缺省 `custom`，Store 直调场景未说明。
- **建议**：保留 `Personal` 名称或将默认名称生成/冲突重读策略明确（如确保默认创建使用不冲突名或限制自定义占用），T4 覆盖；`template` 默认值在 DDL/Service 间对齐或说明由 Service 负责。

#### N-06 — `RecordWrite` 的 sha 读失败语义与 `§4.2:163`/`§4.3:187` 需统一

- **证据**：`§4.2:163` 写“`sha256`（流式读取，读失败则跳过记录并 warn，不阻塞写入返回）”；`§3:84` 注释“读文件失败时可为空”、`§4.3:187` 写“`sha256=""`（读取失败/不可读）时按内容未知处理：不递增 version，仅更新 size/来源/时间”。两条路径（跳过记录 vs 写空 sha 行）互斥，T2 断言 `sha=""` 不增版本，T4 需确定 `RecordWrite` 是否可能产生空 sha 行。
- **建议**：明确 `RecordWrite` 读文件失败是“完全跳过 `UpsertArtifact`”还是“以空 sha 记录”；若保留空 sha 语义，统一 `§4.2:163` 文案并在 T4 覆盖；若跳过，则 `§4.3:187`/T2 仅作为 Store 直接调用契约保留并注明来源。

#### N-07 — `§4.1` Service 方法/`WriteObservation` 类型未完整列出；T4/T5/T7 覆盖缺口

- **证据**：`§4.2:162` 使用 `WriteObservation{OrgID, UserID, RootAbs, Path, ProducedBy, ExecutionID, StepID}` 与 `RecordWrite/MovePath/DeletePath/ListByTask/CreateWorkspace`，但 `§4.1:144-146` 的 `Service` 仅给 `NewService/Enabled`，未列 `WriteObservation` 定义和方法签名（V1 N-02 未补）；`§8:258` T4 未明确 `CreateWorkspace(rootPath="")` 期望，`§8:259` T5 未列 `pet`/`job`/`tool` 的 `produced_by` 断言，`§8:261` T7 仅断言 `workspaces/artifacts` 零行而未断言 `tasks.files`/`users.revision` 在禁用时不变。
- **建议**：在 `§4.1` 补全 `WriteObservation`/Service 导出方法签名与错误映射；按 B-03/B-04/N-02 补测试断言；`Service` 补齐 logger 或明确使用 `slog` 全局。

#### N-08 — 其它核对说明

- `§4.2:179` `ListByTask` 明确跨默认/自定义工作区可返回同 path 多行并按 `path ASC, workspace_id ASC` 排序；该行为已显式化，视为可接受，但 T4/T6 可加“同 path 多工作区”用例确认调用方预期；`§4.2:172` 的 SQL 蓝图 `?old`/`?new` 为记号（见 N-01）。
- `§5.2:204` 写埋点在 `execAITool` 的 `write_file` 成功分支；当前实际写入函数为 `execWriteFile`（`aitools.go:2227-2255`，`fsWriteUnder` 在 `:2230`，RAG 钩子在 `:2245-2248`），`execAITool` 只是分发（`:651-689`）。`aitools.go` 已在边界内且 hook 点明确，建议在 V3 将措辞改为 `execWriteFile` 的 `fsWriteUnder` 成功分支，避免实现者改错位置。

---

## 核对通过项（V2 相对现状源码的可行部分）

1. **DDL/迁移基础**：`§3` 两表字段、`UNIQUE(org_id,user_id,name)`、`UNIQUE(org_id,user_id,root_path)`、默认部分唯一索引、`artifacts` 的 `UNIQUE(workspace_id,path)`、FK `ON DELETE CASCADE`、`idx_artifacts_owner_path`/`idx_artifacts_execution` 均结构合法；`down` 先 `DROP artifacts` 后 `DROP workspaces`；不加 `BEGIN/COMMIT`/`IF NOT EXISTS` 符合既有迁移风格；`dsn` 已开 `_foreign_keys=on`（`db.go`，S2 结论），级联删除成立。
2. **E2E Schema 摘要联动**：现状 `e2e_schema_digest.go:16-17` `Entries=64`/`UpFiles=32`、`:70` 末项 `000032_execution_events.up.sql`；`e2e_bootstrap.go:29` `E2EMigrationsFinalVersion=32`、`:65` 末项 `000032_execution_events.up.sql`。V2 `§7:243-249` 的 64→66、32→33、`E2EMigrationsFinalVersion=33` 及常量/清单/基线测试联动方向正确，未发现漏项；实际数值需实施时按真实文件重算并记录。
3. **B-01 的 SQLite 实测依据**：内存 SQLite 验证 V2 前缀条件对 `notes/a.md`、`notes` 匹配（1），对 `Notes/b.md`、`notes2/c.md` 不匹配（0）；`length`/`substr` 均为 SQLite 原生函数，`=` 使用 BINARY 排序；规范条款已移除 `len()`/`LIKE`。
4. **写/上传/重命名/移动/删除埋点位置**：`execWriteFile`（`aitools.go:2227-2255`）、`handleUpload`（`upload.go:48-117`，逐文件 `saveUploadFile` 成功在 `:96`）、`handleRename`（`fsops.go:184-233`，`os.Rename` 在 `:217`）、`handleMove`（`fsops.go:239-296`，`os.Rename` 在 `:284`）、`handleDeleteFile`（`fsops.go:146-178`，`os.RemoveAll` 在 `:167`）均有明确成功插入点；`execPipelineTool`（`pipeline.go:108-150`）经 `withToolContext`（`:48-75`，`http.NewRequestWithContext(ctx,...)`）把 request context 传给 `execAITool`（`:135-143`），`aiToolRunCtx`（`ai.go:127-134`）在无 `aiRunCtxKey` 时回退 `ctx.Request().Context()`，`withExecutionStep` 在 `runPipeline` 的 exec 回调入口（`pipeline.go:379-411`）包装可在不改 `internal/pipeline` 的前提下传递 stepID，路径可行；chat 路径由 `aichat.go:93-95` 更新 `aiRunCtxKey`，工具经 `aiToolRunCtx` 取同一 context。
5. **任务关联读取依据**：`tasks.files` 为 JSON 数组（`tasks.go:13-34` `encodeTaskFiles`/`decodeTaskFiles`，`000002_tasks.up.sql:20`），`GetTaskByID`（`tasks.go:387-410`）按 `(org_id,user_id,id)` 返回 `Files` 数组；`users.revision` 为全局任务 revision（`000001_core.up.sql:17`、`tasks.go:181-199`），前端 `FilePickerModal.vue:75-79` 生成前导 `/` 路径；V2 `ListByTask` 归一化并 T6 使用 `/notes/a.md` 的方向正确（但 `RenameTaskFileRefs` 仍见 B-04）。
6. **范围/边界/配置**：V2 `§6:226-241` 新增/修改文件与现状一致（`aichat.go` 已纳入，`internal/pipeline`/`internal/events`/前端/`go.mod` 不改）；配置 `WorkspaceArtifactsConfig{Enabled *bool}` + `IsEnabled()` 缺省 true 与既有 `ExecutionLogConfig`（`config.go:28-37`）及 `mergeConfig` 显式非 nil 覆盖（`:705-707`）模式一致；`newWithDeps` 装配方式与 `execEvents`（`app.go:88-90`）一致；`&Server{}` nil-safe 设计明确；`procdata.InPayload` 内部 `Normalize` 补前导 `/`（`procdata.go:44-61`），`NormalizeFilePath` 的无前导 `/` 路径可正确排除 procdata。

---

## 结论与是否可进入用户批准/实施授权

- **整体结论**：**FAIL**（仍未关闭的 BLOCKING：`B-03`、`B-04`；`B-01`/`B-02`/`B-05` 主契约已关闭，`N-01`~`N-08` 为 NON-BLOCKING）。
  - **B-03（残留）**：`CreateWorkspace` 空 `rootPath`（“= 默认”）与创建 `is_default=false`、DDL `UNIQUE(org_id,user_id,root_path)`/默认工作区语义冲突，`RecordWrite` 还调用不存在的 `is_default=1` 参数；`§4.3:189` 遗留 `ErrWorkspaceNotFound?`。
  - **B-04（残留）**：`db.RenameTaskFileRefs` 直接调用与“只通过 helper、`s.workspaces==nil` 短路、禁用零 DB 调用”冲突且 Service 无导出路径；`tasks` 无 `revision` 列，修订需明确 `users.revision`/`bumpUserRevision` 的事务次数与 `users.updated_at`/`tasks.updated_at`；旧/新路径前导 `/` 的归一化与条目风格保持规则缺失；`§4.3:189` 未决 `?`。
- **是否可进入用户批准与实施授权**：**否（当前不可进入）**。建议设计者将 `DEL-136` 修订为 V3：统一默认工作区创建入口（`EnsureDefaultWorkspace`）并禁止 `CreateWorkspace` 创建空 `root_path` 非默认行；定义 `RenameTaskFileRefs` 的 Service/helper 调用、禁用开关、事务与 `users.revision` 契约及路径归一化；清理 `§3:86` 枚举注释、`§4.3:189` 的 `?`、`§10:281` 旧 LIKE/ESCAPE 文案，并补充 N-02~N-08 的测试断言后重新提交第 3 轮独立设计审查。**本审查结论不代表用户批准、验收或实施授权**。
- **声明**：本次仅静态审查与只读检查（含 `sqlite3 :memory:` 只读验证），未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件 `DESIGN_REVIEW_WORKSPACE_ARTIFACT_ROUND2.md`。`MANIFEST.md` V3 中 `DEL-138` 仍为 `NOT_CREATED`，由 Maintainer 后续按治理流程更新（本次未修改）。
