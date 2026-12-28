# Workspace/Artifact 元数据（P0-S3）详细设计独立审查报告

## 首屏摘要（面向人）

- **一句话结论**：设计范围控制与“影子元数据、不改磁盘/旧接口”的方向成立，但存在 **5 项 BLOCKING 设计缺陷**：`MoveArtifact`/`DeleteArtifact` 的目录前缀 SQL 使用 SQLite 不存在的 `len()` 且 `LIKE` 默认大小写不敏感、ESCAPE 未落到 SQL 契约；`ProducedBy` 从 S2 ctx source 推导对 Chat/Pet 实际不可行（`handleAIChat` 不写 source context，且 S3 文件边界不含 `aichat.go`/`ai.go`）且与 schema 枚举矛盾；`workspaces.root_path` 默认空串与“路径规范化拒绝空串”矛盾导致默认工作区懒创建不可按蓝图实现；`ListByTask` 的错误/不存在契约未定且 rename/move 后 `tasks.files` 不更新导致任务关联失真；`MovePath` 不重绑 `workspace_id`，跨自定义工作区移动会产生错误归属/重复 artifact。**整体结论 FAIL**，当前不建议进入用户批准与实施授权；需修订设计后重新独立审查。
- **当前状态**：`DEL-137` 独立设计审查完成（仅静态只读核对；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；`DEL-136` V1 待审，实施未授权。
- **用户需要做什么**：要求设计者修订 `DEL-136`（关闭 B-01~B-05，并澄清 N-01~N-06），明确精确 DDL/SQL、路径/工作区/任务关联契约与测试断言后重新提交审查；阻断项关闭前不要批准实施或授权实施。
- **关键要点**：
  1. **B-01**：`DESIGN_WORKSPACE_ARTIFACT.md:165-166,175` 目录前缀 SQL 写 `substr(path, len(oldPath)+1)`；本机 `sqlite3 :memory:` 实测 `len` 为 `no such function: len`（SQLite 用 `length`），且 `db.go:148-152` DSN 未开启 `case_sensitive_like`，SQLite `LIKE` 默认 ASCII 大小写不敏感，`notes/%` 会匹配 `Notes/...`；同时公式未给出 `ESCAPE` 子句/转义函数，`%`/`_` 路径会误伤；
  2. **B-02**：`ProducedBy` 设计 `:191,198` 用 `executionSourceFromContext(ctx)` 推导 chat/pet→chat 等；但 S2 `handleAIChat`（`internal/server/aichat.go:81-99`）只写 `withExecutionRecorder`，没有写 `executionSourceCtxKey`，`executionSourceFromContext`（`execution_shadow.go:61-67`）缺省返回 `api/api`；S3 §6 `:222` 文件边界又不含 `aichat.go`/`ai.go`，无法在边界内修复；且 schema `produced_by` 枚举 `:85` 不含设计 `:198` 要求的 `tool`/`job`；
  3. **B-03**：§4.2 `:152-155` 将“路径规范化唯一入口”规定为拒绝空串/`.`，但默认工作区 `root_path=''`（`:65`）且 `CreateWorkspace` `:168` 要求 rootPath“必须为子目录或空”、`:162` 懒创建默认工作区；按唯一入口实现默认工作区无法创建/规范化，必须区分 artifact 路径与 workspace root 路径规范；
  4. **B-04**：`ListByTask` `:167` 自身留下多个 `?`（`ErrWorkspaceNotFound`/`ErrInvalidWorkspace`/(nil,nil)/记 warn）未定；`tasks.files` 实际由前端存 `/notes/a.md` 前导斜杠（`FilePickerModal.vue:75-79`、`getTasksByFile` `server.go:532-552`），设计 artifacts.path 无前导斜杠且称“同坐标系”但 T6 只测 `notes/a.md`；更关键：`handleRename`/`handleMove`（`fsops.go:184-300`）不更新 `tasks.files`，而 `MovePath`（`:165`）移动 artifact 后任务仍指旧路径，`ListByTask` 返回空，任务关联在常见操作后失真；无 `task_id`/link 表时这是核心边界；
  5. **B-05**：`MovePath`（`:165`）只更新 `path`/`updated_at`，不重新计算/更新 `workspace_id`；跨自定义工作区根（如 `notes/` → `archive/`）移动后 artifact 仍属旧 workspace，之后 `RecordWrite` 按新路径选择新 workspace 会再建一行，`UNIQUE(workspace_id,path)` 允许重复，`ListArtifacts`/`ListByTask` 产生错误归属或重复；设计未规定跨工作区移动策略。
- **未决问题 / 风险**：`tasks.files` 与 `artifacts.path` 前导 `/`/反斜杠/空串/`.`/大小写口径；`ListByTask` 错误契约与多工作区重复；`CreateWorkspace` 冲突错误 `:176` 仍带 `?`；`workspace.Service`/`WriteObservation` 类型/签名未完整定义；`RecordWrite`/`MovePath` 失败隔离与 root/身份来源；`E2E` §7 清单基本完备；`workspaces`/`artifacts` DDL 本身合法。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-137` |
| Stage | `2026-12-25_workspace-artifact` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-25 |
| 文档类型 | `DESIGN_REVIEW` |
| 审查对象 | `DEL-136` Workspace/Artifact 元数据（P0-S3）详细设计 V1 |
| 前序决策 | `DEL-135` / `DEC-20261225-011`（仅设计启动范围记录，非设计批准） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer，未参与 P0-S3 设计、实施或决策；仅依据只读设计/治理文档、上游架构、S1/S2 基线与现状源码独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或实施授权。 |
| 本轮结论 | **FAIL**（5 项 BLOCKING：B-01~B-05；N-01~N-06 为 NON-BLOCKING） |

---

## 审查对象与版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-25_workspace-artifact/MANIFEST.md` | V2 |
| 详细设计（受审） | `/data/workspace/workbench/.project-execution/stages/2026-12-25_workspace-artifact/design/DESIGN_WORKSPACE_ARTIFACT.md` | `DEL-136` V1 / SUBMITTED |
| 决策记录 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_workspace-artifact/decisions/DECISION_RECORD_WORKSPACE_ARTIFACT_DESIGN_SCOPE.md` | `DEL-135` / `DEC-20261225-011` |
| 上游目标架构 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_dsh-architecture-design/design/DESIGN_WORKBENCH_TARGET_ARCHITECTURE.md` | `DEL-102` Part 4.8/Part 5/P0-S3 |
| 冻结基线 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_core-foundation/baseline/`、`/2026-12-25_execution-event-log/baseline/` | `BASELINE-CORE-FOUNDATION-V1`、`BASELINE-EXECUTION-EVENT-LOG-V1` |
| 源码基线 | git `HEAD` = `1f64d19`（S2 实现后工作区；只读核对） | 只读 |
| 重点核对源码 | `internal/server/{pathfs.go,fsx.go,fsops.go,upload.go,aitools.go,pipeline.go,execution_shadow.go,aichat.go,ai.go,server.go,app.go}`、`internal/procdata/procdata.go`、`internal/db/{tasks.go,db.go,e2e_schema_digest.go,e2e_bootstrap.go,migration_baseline_test.go,migrations/*}`、`internal/config/config.go`、`config.yaml`、`frontend/src/components/modal/FilePickerModal.vue`、`frontend/src/components/editor/EditorArea.vue`、`frontend/src/api/tasks.ts` | 只读 |

---

## 方法与限制

1. **静态对照**：逐项核对设计 §2 现状证据、§3 DDL、§4 `internal/workspace` 接口/契约、§5 Server 埋点/装配、§6 文件边界、§7 E2E 摘要、§8 测试与真实路径/Call Chain。
2. **只读检查**：仅使用 Read/Grep 及只读 shell（`grep`/`sed`/`ls`/`git log`/`git rev-parse`）；另用 `sqlite3 :memory:` 验证 SQLite `len()`/`length()`/LIKE 行为（无文件写入）；未运行项目测试/构建/vet（设计未实施），未修改任何文件。
3. **限制**：设计尚未实施；结论针对 V1 设计文本的正确性、可实现性、安全与验收可验证性；未验证未来实现运行时行为。

---

## 发现清单

### 汇总

| 编号 | 级别 | 主题 | 主要证据 |
|---|---|---|---|
| **B-01** | **BLOCKING** | `MoveArtifact`/`DeleteArtifact` 目录前缀 SQL 使用 SQLite 不存在的 `len()`，且 `LIKE` 默认大小写不敏感/ESCAPE 未定义 | 设计 `:165-166,175`；`internal/db/db.go:148-152`；`sqlite3 :memory:` 验证 |
| **B-02** | **BLOCKING** | `ProducedBy` 的 Chat/Pet context source 实际不存在且文件边界不可修复；`produced_by` schema 枚举与映射矛盾 | 设计 `:85,191,198,222`；`internal/server/aichat.go:81-99`；`execution_shadow.go:48-67` |
| **B-03** | **BLOCKING** | 默认工作区 `root_path=''` 与“路径规范化拒绝空串”矛盾，默认工作区懒创建/`CreateWorkspace` 不可按蓝图实现 | 设计 `:65,152-155,162,168` |
| **B-04** | **BLOCKING** | `ListByTask` 错误契约未定；`tasks.files` 真实前导 `/` 口径未覆盖；rename/move 不更新 `tasks.files` 导致任务↔artifact 关联失真 | 设计 `:50,80,155,167,203-204`；`fsops.go:184-300`；`FilePickerModal.vue:75-79`；`server.go:532-552` |
| **B-05** | **BLOCKING** | `MovePath` 不重绑 `workspace_id`，跨自定义工作区移动产生错误归属/重复 artifact | 设计 `:162,165,193`；`workspaces`/`artifacts` DDL `:60-94` |
| N-01 | NON-BLOCKING | `tasks.files` 与 `artifacts.path` 实际格式边界（前导 `/`、反斜杠、空串/`.`、大小写、重复）需在设计中明确规范化/测试 | 设计 `:50,80,153-155,167,203`；`FilePickerModal.vue:75-79`；`server.go:532-552`；`tasks.go:13-33,387-404` |
| N-02 | NON-BLOCKING | `CreateWorkspace` 冲突错误 `:176` 仍有 `?`；`GetWorkspace(id)` 无 owner 过滤；`WriteObservation`/Service 方法签名未完整定义；`Service` 无 logger 字段却要求 warn | 设计 `:138-147,167-176` |
| N-03 | NON-BLOCKING | `RecordWrite` `RootAbs`/`userRoot` 身份来源与 `executionStepID` 传播链需显式写出；`withToolContext` 不复制 Iris Values、依赖 request context 的可行性需测试 | 设计 `:160-161,191,197`；`internal/server/pipeline.go:48-75,108-145`；`pathfs.go:65-90` |
| N-04 | NON-BLOCKING | 大文件 sha256 计算/同步影子写延迟、点路径/隐藏/非普通文件/符号链接边界、``procdata.InPayload` 精确路径/`memory.md` 取舍 | 设计 `:156-164,267,269`；`procdata.go:18-50` |
| N-05 | NON-BLOCKING | 路径规范化 `path.Clean` 先于拒绝 `.`/`..` 段可能吞掉原始点段；需在 clean 前检查每段并按目录边界校验 | 设计 `:152-155`；`internal/server/pathfs.go:255-275` |
| N-06 | NON-BLOCKING | 上游 `DEL-102` Part 4.8 模型 `artifacts` 含 `task_id`，设计以 `tasks.files` 派生替代需明确延期/与上游 Schema 差异；无新 HTTP API 与 P0-S3 验收需说明验证方式 | 上游 `DEL-102:243-256,464-473`；设计 `:9,37,42,97,201-204,276` |

---

## BLOCKING 详细说明

### B-01 — 目录前缀 SQL `len()` 不存在、`LIKE` 大小写不敏感且 ESCAPE 未落到 SQL 契约（SQLite 正确性/数据一致性）

- **证据**：
  - 设计 §4.2 `:165` `MovePath` SQL：`UPDATE artifacts SET path = newPath || substr(path, len(oldPath)+1), updated_at=now WHERE org_id=? AND user_id=? AND (path=? OR path LIKE oldPath||'/%')`；`:166` `DeletePath` “同上删除精确路径或目录前缀下的 artifact 行”；§4.3 `:175` 仅文字称“使用 ESCAPE（对 `%`/`_` 转义）”，未给精确 SQL/转义字符/函数；
  - 本机只读验证 `sqlite3 :memory: "select length('abc'), substr('abcdef', 4), len('abc');"` 返回 `Error: no such function: len`（SQLite 标准为 `length()`，不是 `len()`）；按设计字面 SQL 执行目录前缀移动/删除会直接 SQL 失败；
  - `internal/db/db.go:148-152` DSN 为 `?_journal_mode=WAL&_busy_timeout=...&_foreign_keys=on`，**未设置 `case_sensitive_like`**；SQLite `LIKE` 默认 ASCII 大小写不敏感，`path LIKE 'notes/%'` 会命中 `Notes/a.md`（Linux 上 `notes` 与 `Notes` 是不同目录），目录移动/删除会误改不同大小写路径的元数据；`MovePath`/`DeleteArtifact` 也未体现 `ESCAPE '\'` 及对 `\`/`%`/`_` 的转义构造，`%`/`_` 路径会通配误伤。
- **影响**：`MoveArtifact`/`DeleteArtifact` 在目录移动/删除（T2/T5 核心场景）会失败或误改/误删其他大小写/通配路径的 artifact 行；元数据一致性被破坏，且实现阶段会被测试失败/返工阻塞。
- **建议**：用 SQLite `length()` 且按 1-based `substr(path, length(?)+1)`；采用大小写敏感的目录边界判断（如 `path = ? OR substr(path, 1, length(?)+1) = ? || '/'` 或 `GLOB` + 正确转义，或显式 `PRAGMA case_sensitive_like` 并评估全局影响）；给出完整 SQL 与 ESCAPE 规则（对 `\`、`%`、`_` 转义），在 T2 增加 `notes`/`Notes` 大小写、`a%b`/`a_b` 通配、目录前缀/精确路径用例。

### B-02 — `ProducedBy` 的 Chat/Pet source 推导与文件边界/枚举不一致（正确性/可实现性）

- **证据**：
  - 设计 `:191`：`write_file` 埋点 `ProducedBy` 按上下文 `executionSourceFromContext` 推导；`:198` 映射：`chat/pet→chat，api→pipeline，tool→tool，job→job；缺省 unknown`；
  - 实际 S2 `handleAIChat`（`internal/server/aichat.go:81-99`）只调用 `s.startExecution` + `withExecutionRecorder(runCtx, rec)` + 设置 `aiRunCtxKey`，**没有调用 `withExecutionSource`**；`execChatTool`/`runToolWithApproval` 传入 `execAITool` 的 `ctx` 中 `executionSourceCtxKey` 不存在；
  - S2 `executionSourceFromContext`（`internal/server/execution_shadow.go:48-67`）：当 context 无 source value 时返回 `events.SourceAPI, events.SourceAPI`（不是空/unknown）；因此 Chat/Pet 的 `write_file` 会得到 `source=api`，按设计 `api→pipeline`，即 `produced_by=pipeline` 而非 `chat`；S3 §6 `:222` 的文件边界只列 `server.go, app.go, execution_shadow.go, pipeline.go, aitools.go, upload.go, fsops.go`，**不含 `internal/server/aichat.go`/`ai.go`**，设计内无法修正 Chat/Pet source（`aiRunState` 也未记录 source/pet）；
  - 枚举矛盾：schema `:85` `produced_by` 注释仅 `'chat'|'pipeline'|'upload'|'api'|'unknown'`，但设计 `:198` 要写 `tool`/`job`（`api→pipeline` 而 `api` 值又未使用），没有 DB CHECK 约束但语义契约不一致；`executionSourceFromContext` 缺省 `api` 与设计“缺省 unknown”矛盾。
- **影响**：Chat/Pet 写文件产出的 `produced_by` 错误（变为 `pipeline`）；pipeline/tool/job/upload 的枚举值与 schema/测试可能不一致；无法按设计/验收证明“ProducedBy 推导正确”（T5 只写 pipeline/upload，未测 chat/pet）。
- **建议**：在 S2/S3 明确设置 Chat/Pet source 于 `runCtx`（需把 `aichat.go`/`ai.go` 纳入 S3 文件边界，或明确在 `execAITool` 从 `aiRunState` 读取新增的 source 字段并扩展边界）；为 `ProducedBy` 定义独立映射函数（无 execution/source 时 `unknown`，不要复用 S2 的 `api` 缺省）；统一 `produced_by` 枚举（确定 `tool`/`job`/`api` 是否写入）；T5 增加 Chat/Pet `write_file` 的 produced_by 断言。

### B-03 — 默认工作区 `root_path=''` 与路径规范化拒绝空串矛盾（核心数据/实现契约）

- **证据**：
  - 设计 §3 `:65` `root_path TEXT NOT NULL DEFAULT '' -- '' = 默认工作区（覆盖整个用户根）`；§4.2 `:168` 允许 `rootPath`“必须为子目录或空”；`:162` 默认工作区懒创建 `root_path=''`；
  - 但 §4.2 `:152-155` 把路径规范化定义为**唯一入口**，要求 `path.Clean` 后“拒绝空串、`.`、`..` 段、含控制字符、绝对盘符；规范化失败返回 `ErrInvalidPath`”；
  - `CreateWorkspace`（`:168`）若复用该唯一入口，`rootPath=""` 会被拒绝，无法懒创建/创建默认工作区；若为默认绕过入口，则设计未给出两套规范化边界，易造成 `root_path` 与 `artifacts.path`/`FindWorkspaceByRoot`/最长前缀匹配不一致。
- **影响**：S3 默认工作区是所有 `RecordWrite` 的兜底（T4/T5/T6 核心）；按蓝图会创建失败或产生空/非规范 root_path，导致 artifact 无 workspace 可归属。
- **建议**：明确区分 `normalizeArtifactPath`（拒绝空/`.`/`..`/点段/控制字符）与 `normalizeWorkspaceRoot`（允许空串代表默认、否则必须是用户根下规范化子目录且不得是 procdata/隐藏路径；拒绝 `..`/绝对盘符/控制字符）；在 T4 覆盖默认工作区懒创建 `root_path==''`、自定义空串/非法路径拒绝。

### B-04 — 任务关联边界与 `ListByTask` 契约未定/rename-move 后失真（功能/验收）

- **证据**：
  - `ListByTask` `:167` 自身未定稿：“任务不存在返回 `ErrWorkspaceNotFound`? 定义为 `(nil, nil)` 或错误——统一返回 `ErrInvalidWorkspace`? 采用 `(nil, nil)` 并记 warn；测试覆盖。”同一句给出 3 个互斥选项，且 `ErrWorkspaceNotFound`/`ErrInvalidWorkspace` 均不是“task not found”语义；`CreateWorkspace` `:176` 同样有 “返回 `ErrWorkspaceNotFound`?” 未决；`TaskFiles` `:173` 又写不存在返回 `(nil,nil)`；
  - `tasks.files` 真实数据由前端文件选择器生成**前导 `/`**路径：`frontend/src/components/modal/FilePickerModal.vue:75-79` `childPath` 返回 `/name`/`/dir/name`，`EditorArea.vue:118` 将 `storeActiveTabPath`（`/...`）加入 `files`；服务端 `getTasksByFile`（`internal/server/server.go:532-552`）明确按 `"/"+TrimPrefix(clean(f),"/")` 归一化。设计 `:80`/`:155` 规定 `artifacts.path` 无前导 `/`，§2 `:50` 称与 `tasks.files`“同坐标系”，但 §4.2 `ListByTask` 仅一句“规范化后调用”，T6 `:247` 只使用 `files:["notes/a.md"]`（无前导 `/`），未覆盖真实 `/notes/a.md`、反斜杠、空串/`.`、大小写；
  - **rename/move 后任务关联断裂**：`handleRename`/`handleMove`（`internal/server/fsops.go:184-300`）只做 `os.Rename`/RAG 更新/响应，没有更新 `tasks.files`；设计 §5.2 `:193` 只调用 `workspace.MovePath(oldRel,newRel)` 更新 artifact 路径；§5.3 `:201-204` 明确无 link 表、无写入钩子、按 `tasks.files` 派生。文件 `notes/a.md` 被重命名/移动为 `notes/b.md` 后，tasks.files 仍为 `/notes/a.md`，`ListByTask` 归一化后查 `notes/a.md`，新 artifact 路径为 `notes/b.md` → 返回空；任务关联在常见操作后失真；
  - **多工作区重复**：`ListArtifactsByPaths`（`:133,203`）按 owner/path 跨 workspace 返回，若同 path 存在默认/自定义 workspace 行会返回多条，设计 `:167`“含默认/自定义工作区中 path 相同的行”未定义去重/优先级；删除任务/文件/路径不存在的返回语义（`:204` 提到无 artifact 返回空，但未定义 task not found、invalid path 跳过或错误）；
  - **验收**：上游 P0 验收（`DEL-102:472`）要求 `workspaces/artifacts` 可按 id 关联文件与执行记录；设计无 `task_id`/link 表（上游模型 `DEL-102:244` 有 `task_id`），用 `tasks.files` 派生在 rename/move 后失去关联且无同步策略。
- **影响**：T6 只能覆盖静态创建路径；真实 `/path` 路径、rename/move、跨 workspace、任务不存在等边界无法按设计确定；任务↔artifact 关联不可靠，验收标准 `:258`“任务关联通过 tasks.files 推导正确”无法成立。
- **建议**：先统一 `ListByTask`/`CreateWorkspace` 错误哨兵与不存在/非法路径/空任务的返回契约（删除所有 `?` 选项，定义明确 sentinel）；明确 `normalizeTaskPath` 与 `artifacts.path` 规范化（覆盖 `/notes/a.md`、`notes\a.md`、空/`.`/`..`/重复/大小写）；对 rename/move 明确策略：要么在成功点同步重写当前用户的 `tasks.files`（会改变旧行为，需设计/验收明确），要么明确记录“任务关联仅在路径稳定时成立/不随移动同步”的边界并调整验收/T6；`ListByTask` 明确按 workspace 去重或返回多行规则并补测试；说明与上游 `task_id` 的延期差异。

### B-05 — `MovePath` 不重绑 `workspace_id`，跨自定义工作区移动产生错误归属/重复（多工作区正确性）

- **证据**：
  - 设计 `:165` `MovePath` SQL `UPDATE artifacts SET path = newPath || substr(...) WHERE org_id/user_id ...`，**不更新 `workspace_id`**；
  - `RecordWrite` `:162` 按 `root_path` 最长前缀选择 workspace；`workspaces` 支持自定义 `root_path`（`:65,168`）；`artifacts` 唯一键 `(workspace_id,path)`（`:90`）；
  - 场景：自定义工作区 `A root_path="notes"`、`B root_path="archive"`；文件 `notes/a.md` 产生 artifact（workspace=A, path=notes/a.md）；`handleMove` 移动到 `/archive/a.md`，`MovePath` 把 A 行改为 path=archive/a.md（仍 workspace=A）；之后 `RecordWrite`（或新写入）路径 `archive/a.md` 按最长前缀选择 workspace=B，`UpsertArtifact` 因 `(B,archive/a.md)` 不存在新建第二行；同 owner/path 两行（A 行 + B 行），`ListArtifacts(workspace=A)` 返回不在 A root 下的 artifact，`ListByTask` 返回重复/归属错误；
  - 设计未定义跨工作区移动是否更新 `workspace_id`、是否拒绝、或是否按新路径重算 workspace；`MovePath` 也无 workspace 参数/Service 选择逻辑。
- **影响**：自定义工作区（S3 明确支持并通过 Service/T4 测试）移动/重命名后元数据与磁盘/工作区映射不一致；后续 `RecordWrite` 产生重复 artifact；违反 `workspaces/artifacts` 关系与验收。
- **建议**：`MovePath` 按新路径重新执行 `RecordWrite` 的工作区选择（或由 Service 查询新 workspace 并 `UPDATE workspace_id`，并在同一事务内处理 `(workspace_id,path)` 唯一冲突）；明确跨工作区移动/重名冲突策略；T4/T5 增加“自定义工作区 root_path 移动跨界”用例；若 S3 不支持自动重绑，则应明确禁止/文档化并调整验收。

---

## NON-BLOCKING 说明

#### N-01 — `tasks.files` 与 `artifacts.path` 真实格式口径需补全

- **证据**：`FilePickerModal.vue:75-79` 生成前导 `/`；`EditorArea.vue:118` 直接使用 `/...` 路径；`server.go:532-552` `getTasksByFile` 用 `/` 归一；`internal/db/tasks.go:13-33` JSON 原样保存，`GetTaskByID:387-404` 原样返回；设计 `:80,155` artifacts.path 无前导 `/`、`:50` 称同坐标系、`:203` 仅写“规范化”；T6 只用无前导 `notes/a.md`。
- **建议**：在 Service 明确 `normalizeTaskPath`（去前导 `/`、`\`→`/`、Clean、拒绝空/`.`/`..`、保留大小写）并在 T6 覆盖 `/notes/a.md`、`notes\a.md`、空/重复；不改现有 `getTasksByFile` 行为。

#### N-02 — Workspace API/错误/类型完整性

- **证据**：`:167` `ListByTask` 错误多个 `?`、`:176` `CreateWorkspace` 冲突错误 `?`；`Store.GetWorkspace(ctx,id)` 无 `orgID/userID` 归属过滤（metadata 不是权限，但未来 API 使用需防跨用户）；`WriteObservation` 类型/`RecordWrite/MovePath/DeletePath/ListByTask` 方法签名未在 §4.1 Service 接口定义中给出；`Service` 结构无 logger 字段却在 `:167` 要求“记 warn”。
- **建议**：在 §4.1 补全 `WriteObservation` 与方法签名、错误哨兵映射；`Service` 增加 `log *slog.Logger` 或明确用 `slog` 全局；`GetWorkspace` 若供外部使用增加 owner 校验或文档内部约束。

#### N-03 — `RootAbs`/身份/stepID 传播链需显式化

- **证据**：设计 `:191` 说 `RootAbs` 用 `resolveUserPath` 对应根或 `s.userRoot(ctx)`；实际 `resolveUserPath` 返回目标文件路径而非用户根（`pathfs.go:93-119`），只有 `userRoot(ctx)` 返回根且会 `MkdirAll`（`:65-74`）；`userRootByOwner` 可能返回空（`:77-90`）；pipeline 工具通过 `withToolContext`（`pipeline.go:48-75`）创建新 iris ctx，只设 `userID/orgID/userName/orgName`，请求 context 为传入 `stepCtx`；`aiToolRunCtx` 返回 `ictx.Request().Context()`，因此若 `exec` 入口 `withExecutionStep` 包装正确可传 stepID，但需在设计中明确 `withExecutionStep` 置于 `pipelineStepContext` 之前且 `withToolContext` 保留 request context；`execAITool` 需用 `s.userRoot(ctx)`（不能误用 `resolveUserPath`）。
- **建议**：明确 `RootAbs` 只取 `userRoot(ctx)`（失败跳过），`org/user` 从 ctx 获取并在缺失时跳过（不 panic）；在 T5 覆盖 pipeline `write_file` 的 `execution_id`/`step_id` 与 chat 无 stepID。

#### N-04 — 路径排除/符号链接/性能边界

- **证据**：设计 `:156-164` 排除 `procdata.InPayload` 和点开头的路径段，`:159` 用 `os.Stat` 判断普通文件（会跟随 symlink；`fsWriteUnder`/`resolveFsEntrySafe` 对 symlink 有既有语义）；`procdata.IndexableRel` 保留 `/workbench/.../memory.md`（`procdata.go:41-44`）但设计 `:157` 直接排除整个 `InPayload`（是否要索引 `memory.md` 需明确）；大文件流式 sha256 按设计 `:267` 接受同步开销，但未说明 `RecordWrite` 在上传/写入主 goroutine 同步阻塞的预算；并发写同一路径 `UpsertArtifact` 重试一次（`:174`）与 SQLite 单连接。
- **建议**：明确 `Lstat`/普通文件/符号链接/目录跳过策略与 `memory.md` 取舍；在测试中覆盖大文件/点文件/procdata；明确同步 SHA256 延迟接受或后续异步方案。

#### N-05 — 路径规范化 `path.Clean` 与点段拒绝顺序

- **证据**：设计 `:153-154` 先 `path.Clean` 再“拒绝空串、`.`、`..` 段”；`path.Clean("a/../b")` 变 `b`、`a/./b` 变 `a/b`，若按文本顺序实现会接受包含原始 `..`/`.` 的输入（不穿越根但违背“拒绝 `.`/`..` 段”契约）；`safeJoin`（`pathfs.go:255-275`）自身仅用 `filepath.Clean` 后 `Rel` 检查 `..` 前缀。
- **建议**：在 Clean 前按 `/`/`\` 分段拒绝 `.`/`..`（或明确 Clean 后语义并更新测试/文档）；路径规范化对空串/绝对盘符/控制字符给出明确返回值与错误哨兵。

#### N-06 — 上游模型差异与 S3 验收说明

- **证据**：上游 `DEL-102:243-256` `artifacts` 字段含 `task_id`（以及 `file_versions` 关系），P0 验收 `:472` 要求 `workspaces/artifacts` 可按 id 关联文件与执行记录；设计 `:9,97,201-204` 不建 `task_id`/link 表、以 `tasks.files` 路径派生；`S3` 无新 HTTP API/UI（`:37,276`），验收只能依赖内部 Service/Store 测试。
- **建议**：在非目标/风险中明确与上游 `task_id`/`file_versions` 的延期差异及任务关联派生边界；验收标准明确“无 HTTP API 下通过 Service/Store 测试证明关联”的方法；若后续需要 API/UI，安排 S3+ 阶段。

---

## 核对通过项

1. **DDL 基础语法/结构**：`workspaces`（`UNIQUE(org_id,user_id,name)`、`UNIQUE(org_id,user_id,root_path)`、部分唯一索引 `WHERE is_default = 1`）与 `artifacts`（`UNIQUE(workspace_id,path)`、`FOREIGN KEY ... ON DELETE CASCADE`、索引）字段/类型/默认值符合设计；`down` 先 `DROP artifacts` 再 `DROP workspaces` 顺序正确；不写 `BEGIN/COMMIT`/`IF NOT EXISTS` 符合既有迁移风格；`trigger` 等 SQLite 保留字经验证可用（现有 `audit_logs.trigger` 同列名）。
2. **E2E schema 摘要联动位置**：设计 §7 `:230-236` 已列 `e2e_schema_digest.go`（`canonicalMigrationSchemaFiles`、Entries 64→66、UpFiles 32→33、Bytes/SHA/Manifest/Confusable、注释）、`e2e_bootstrap.go`（`e2eExpectedMigrationNames`、`E2EMigrationsFinalVersion=33`、`E2EExpectedSchemaSHA256`）、`migration_baseline_test.go` 新表/关键列、FixedVector/注释及必跑 E2E 测试；对照 S2 当前 32 迁移/64 项/32 up 常量，更新方向完整（未发现漏项，注释/固定向量需按现有 `e2e_schema_digest_test.go:19,72` 同步）。
3. **范围控制**：设计 §1.2/§6 明确不改旧表/旧读路径/HTTP 路由/前端/`internal/pipeline`/`internal/events`/`go.mod`；S3 无新 HTTP API/UI 与 `DEL-135` 决策一致；Server 装配 `workspaces` 字段经 `newWithDeps`、nil-safe、配置 `workspace_artifacts.enabled` 默认 true 与现有模式一致（`:180-185,223`）。
4. **文件写/上传/rename/move/delete 埋点位置**：`execAITool`（`aitools.go:651-689`）调用 `execWriteFile`（`aitools.go:2227-2253`）后可在成功分支读取结果；`handleUpload`（`upload.go:48-143`）逐文件 `saveUploadFile` 成功点明确；`handleRename`（`fsops.go:184-237`）/`handleMove`（`:239-300`）/`handleDeleteFile`（`:146-182`）成功返回前均有明确插入点；`execPipelineTool`（`pipeline.go:108-145`）通过 `withToolContext`（`:48-75`）将 `stepCtx` 传到 `execAITool`，`withExecutionStep` 不改 `internal/pipeline` 即可经 request context 传播（需按 N-03 明确位置）。
5. **任务关联读路径**：`*db.DB` 可实现 `workspace.TaskFiles`，复用 `GetTaskByID`（`internal/db/tasks.go:387-404`）返回 `task.Files`；无新表/无写入钩子可避免双写漂移（但需处理 B-04 的契约/移动边界）。

---

## 结论与是否可进入用户批准/实施授权

- **整体结论**：**FAIL**（5 项 BLOCKING：`B-01`~`B-05`；`N-01`~`N-06` 为 NON-BLOCKING）。
  - **B-01**：目录前缀 SQL 使用 SQLite 不存在的 `len()`，`LIKE` 默认大小写不敏感且 `ESCAPE` 未落到精确公式，移动/删除目录元数据会失败或误伤；
  - **B-02**：Chat/Pet `ProducedBy` 所需 source context 在 S2 实际不存在，且 S3 文件边界不含 `aichat.go`/`ai.go`，同时 schema 枚举与 `tool`/`job`/`api` 映射矛盾；
  - **B-03**：默认工作区 `root_path=''` 与“路径规范化拒绝空串”相互否定，默认工作区懒创建/`CreateWorkspace` 无法按唯一入口实现；
  - **B-04**：`ListByTask`/`CreateWorkspace` 错误契约仍有多个 `?` 未定，`tasks.files` 真实 `/` 前缀未覆盖，rename/move 不更新 `tasks.files` 使任务关联失真，多工作区/不存在路径语义不完整；
  - **B-05**：`MovePath` 不更新 `workspace_id`，跨自定义工作区移动产生错误归属与重复 artifact。
- **是否可进入用户批准与实施授权**：**否（当前不可进入）**。建议设计者修订 `DEL-136` 为 V2，关闭 B-01~B-05（并纳入 N-01~N-06 澄清），更新 DDL/SQL/接口契约与 T1~T10 断言（尤其目录前缀 SQL、大小写/通配、Chat/Pet produced_by、默认工作区空 root、tasks.files `/` 路径、rename/move 任务关联、跨 workspace 移动）后重新提交独立设计审查；复审通过后再提请用户批准与实施授权。**本审查结论不代表用户批准/验收/实施授权**。
- **声明**：本次仅静态审查与只读检查（含 `sqlite3 :memory:` 只读验证），未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。`MANIFEST.md` V2 尚未登记 `DEL-137`，由 Maintainer 后续按治理流程更新（本次不修改）。
