# Workspace/Artifact 元数据（P0-S3）详细设计 V4

## 首屏摘要（面向人）

- **一句话结论**：新增迁移 `000033_workspace_artifacts`（`workspaces`、`artifacts` 两张元数据表）与 `internal/workspace` 服务，在既有文件写入/上传/重命名/移动/删除路径上**影子记录**文件产物元数据（sha256、大小、版本、关联的 execution/step），任务↔文件关联直接复用既有 `tasks.files`（用户根相对路径）；**磁盘目录布局、文件系统可读性和现有接口完全不变**。
- **当前状态**：详细设计 V4（`DEL-136` V4），第 3 轮 `DEL-139` **CONDITIONAL PASS**（0 阻断；N-01~N-08 已勘误）；**待用户批准设计并授权实施与测试；未改代码**。
- **需要你做什么**：等待第 2 轮复审结果后再决定是否批准并授权实施。
- **关键要点**：
  1. 只加 2 张表（`workspaces`、`artifacts`），不新增任务关联表（任务关联由 `tasks.files` 按 path 推导，避免双写漂移）；不改旧表/前端/依赖；
  2. 元数据是**影子索引/GPS**，不是权限或路径解析依据：文件访问仍一律走现有 `resolveUserPathSafe`/`userRoot` 沙箱；所有元数据写失败只 warn，不影响文件操作；
  3. `workspaces` 默认工作区（`root_path=""`）懒创建，覆盖整个用户根；自定义工作区以 `root_path` 映射用户根下的子目录，删除工作区只删元数据、**不删磁盘文件**；
  4. 埋点范围：AI `write_file`（含 pipeline/job 工具步）、HTTP 上传、`rename`/`move`/`delete`；跳过 `procdata.InPayload` 过程数据与点开头隐藏路径；**存量文件不回溯**（no backfill）；
  5. 新增迁移会再次改变 E2E schema 摘要，必须同提交重算 `e2e_schema_digest.go`/`e2e_bootstrap.go` 常量与清单（`E2EMigrationsFinalVersion=33`）并通过全部 E2E 测试；
  6. S3 不新增 HTTP 路由/前端页面；`workspace.Service` 由 `newWithDeps` 按 `workspace_artifacts.enabled`（默认 true）装配，nil-safe。
- **未决问题 / 风险**：存量文件无 artifact 行（后续可提供扫描/回填工具）；`run_code` 沙箱写入、分享导入、直接磁盘改动不覆盖（S4 统一 fs Capability 时收口）；事件/元数据增长暂无清理策略（P2）。

> 文档类型：`DESIGN`
> Deliverable ID：`DEL-136`（V4）
> Stage：`2026-12-25_workspace-artifact` / Task ID：`TASK-001`
> 日期：2026-12-25
> 状态声明：**设计待复审、实施未授权。** 以下 DDL/接口为蓝图，当前仓库无该迁移与 `internal/workspace`。
> 变更记录：V1（2026-12-25）初版；V2（2026-12-25）按 `DEL-137` 关闭 B-01（目录前缀 SQL 改按长度/substr 精确匹配，移除 LIKE/len）、B-02（S3 边界包含 `aichat.go` 写入 execution source；`produced_by` 枚举对齐 source）、B-03（规范化区分文件路径与工作区 root_path，空 root_path 合法）、B-04（明确 `ListByTask`/`CreateWorkspace` 错误与排序契约、`tasks.files` 前导 `/` 归一、rename/move 同步更新 `tasks.files` 引用以保持任务关联）、B-05（Move 时按目标路径重绑 workspace_id 并处理唯一冲突）。

---

## 1. 目标与非目标

### 1.1 目标

1. 新迁移 `000033_workspace_artifacts.up/down.sql`：`workspaces` + `artifacts` + 索引。
2. 新增 `internal/workspace`：`Workspace`/`Artifact` 类型、`Store` 接口、`Service`（开关、路径规范化、排除规则、sha256、版本递增、工作区选择、按任务查询）。
3. `internal/db/workspace_artifacts.go`：`*db.DB` 实现 `workspace.Store` 与 `TaskFiles` 读取适配。
4. 影子埋点（best-effort）：AI `write_file`、上传、rename/move/delete；按 `(executionID, stepID)` 关联 S2 的 execution。
5. 保持：磁盘文件路径/权限/接口/前端零变化；旧表零改动（仅新增 2 表与配置项）。

### 1.2 非目标（S3 不做）

- 不新增 HTTP API/前端页面/路由；不提供工作区 CRUD 接口（仅内部 Service/Store 方法与测试，后续阶段接 UI/API）；
- 不移动/重组用户目录，不把文件元数据迁出磁盘；不改 `resolveUserPathSafe`/`userRoot` 权限边界；
- 不做 artifact 版本历史表（仅 `version` 自增计数；历史版本留 P2）；
- 不做存量文件扫描/回填、不做 RAG 重建、不做分享导入钩子；
- 不覆盖 `run_code` 沙箱写入、直连磁盘改动、`writeRunDetail`/procdata 等过程数据（明确排除）；
- 不建 `artifact_tasks` 关联表；任务关联按 `tasks.files` 派生；
- 不改 `internal/execution_log`/`events` 语义；不改前端、`go.mod`。

## 2. 现状证据

| 现状 | 证据 | S3 处理 |
|---|---|---|
| 用户文件根：`serDirAbs/{orgName}/{userName}/`，整数 id 存储 + 名称路径双轨 | `internal/server/pathfs.go:65-94`、`pathfs.go:96-120` | 元数据用 `org_id/user_id`，磁盘路径不改 |
| 任务关联文件：`tasks.files` 为「相对用户根」的路径数组 | `internal/db/db.go:86-88`、`tasks.go` `encodeTaskFiles`/`TaskItem.Files` | `artifacts.path` 与 `tasks.files` 同一坐标系（用户根相对，规范化无前导 `/`），任务关联按 path 派生 |
| 文件写入路径：AI 工具 `write_file` 经 `fsWriteUnder`；上传 `handleUpload`；`handleRename`/`handleMove`/`handleDeleteFile` | `internal/server/aitools.go:2230`、`upload.go:48`、`fsops.go:146-300`、`fsx.go:36` | 在成功后调用影子记录/移动/删除 |
| 过程数据目录 `/workbench/{jobs,pipelines,sessions,skills}`、`/runs/_pipeline` 不进业务索引 | `internal/procdata/procdata.go:18-50` | artifact 明确排除 `procdata.InPayload` 与点开头路径 |
| S2 已有 `executions` + `execution_events` 与 `executionIDFromContext`；pipeline `exec` 回调拥有 `stepID` | `internal/server/execution_shadow.go`、`pipeline.go` exec 回调 | artifact 记录 `execution_id`/`step_id`；pipeline `exec` 入口给 stepCtx 注入 stepID |
| 迁移 32 个（`000032`），E2E schema 摘要硬编码校验 | `internal/db/e2e_schema_digest.go`、`e2e_bootstrap.go:29-30` | §7 同提交更新全部常量与清单 |
| `Server` 依赖统一由 `newWithDeps` 构造，测试存在 `&Server{}` 字面量 | `internal/server/app.go`、`server.go` | 新增 `Server.workspaces *workspace.Service`，nil-safe |

## 3. 数据模型（迁移 `000033_workspace_artifacts`）

```sql
CREATE TABLE workspaces (
    id         TEXT PRIMARY KEY,                 -- UUID，Service 生成
    org_id     INTEGER NOT NULL,
    user_id    INTEGER NOT NULL,
    name       TEXT NOT NULL,                    -- 显示名；默认 "Personal"
    root_path  TEXT NOT NULL DEFAULT '',         -- 相对用户根的目录；'' = 默认工作区（覆盖整个用户根）
    is_default INTEGER NOT NULL DEFAULT 0,
    template   TEXT NOT NULL DEFAULT '',         -- 'personal' | 'developer' | 'business' | 'custom'（S3 仅存值，不做组合）
    created_at TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at TEXT NOT NULL DEFAULT (datetime('now')),
    UNIQUE (org_id, user_id, name),
    UNIQUE (org_id, user_id, root_path)
);
CREATE UNIQUE INDEX idx_workspaces_default ON workspaces(org_id, user_id) WHERE is_default = 1;

CREATE TABLE artifacts (
    id           TEXT PRIMARY KEY,               -- UUID
    org_id       INTEGER NOT NULL,
    user_id      INTEGER NOT NULL,
    workspace_id TEXT NOT NULL,
    path         TEXT NOT NULL,                  -- 相对用户根的规范化路径（"notes/a.md"，无前导/尾随斜杠）
    kind         TEXT NOT NULL DEFAULT 'file',   -- S3 仅 'file'
    size_bytes   INTEGER NOT NULL DEFAULT 0,
    sha256       TEXT NOT NULL DEFAULT '',       -- 小写 64 hex；读文件失败时可为空
    version      INTEGER NOT NULL DEFAULT 1,     -- 内容 sha 变化时 +1
    produced_by  TEXT NOT NULL DEFAULT '',       -- 'chat'|'pet'|'api'|'tool'|'job'|'upload'|'unknown'
    execution_id TEXT NOT NULL DEFAULT '',       -- 关联 executions.id（S2）
    step_id      TEXT NOT NULL DEFAULT '',       -- pipeline 步骤 id（无则空）
    created_at   TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at   TEXT NOT NULL DEFAULT (datetime('now')),
    UNIQUE (workspace_id, path),
    FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE
);
CREATE INDEX idx_artifacts_owner_path ON artifacts(org_id, user_id, path);
CREATE INDEX idx_artifacts_execution ON artifacts(execution_id);
```

- 不新增任务关联表；任务↔artifact 关系由 `tasks.files`（用户根相对路径）与 `artifacts.path` 按 owner 匹配派生（读取时通过现有 `db.GetTaskByID`）。
- `down`：`DROP TABLE artifacts; DROP TABLE workspaces;`（先子表后父表）；不加 `BEGIN/COMMIT`/`IF NOT EXISTS`。
- 删除工作区：只删 `workspaces` 行（`artifacts` 级联删除元数据），**不触碰磁盘文件**；文件仍在原目录，用户可读。

## 4. `internal/workspace` 设计

### 4.1 类型、Store、Service

```go
package workspace

type Workspace struct {
    ID, Name, RootPath, Template string
    OrgID, UserID int64
    IsDefault bool
    CreatedAt, UpdatedAt string
}

type Artifact struct {
    ID, WorkspaceID, Path, Kind, SHA256, ProducedBy, ExecutionID, StepID string
    OrgID, UserID int64
    SizeBytes int64
    Version int
    CreatedAt, UpdatedAt string
}

type Store interface {
    GetWorkspace(ctx context.Context, id string) (Workspace, error)
    GetDefaultWorkspace(ctx context.Context, orgID, userID int64) (Workspace, error) // 不存在返回 ErrWorkspaceNotFound
    CreateWorkspace(ctx context.Context, ws Workspace) error
    ListWorkspaces(ctx context.Context, orgID, userID int64) ([]Workspace, error)
    DeleteWorkspace(ctx context.Context, orgID, userID int64, id string) error // 只删元数据，不删文件
    FindWorkspaceByRoot(ctx context.Context, orgID, userID int64, rootPath string) (Workspace, bool, error)
    UpsertArtifact(ctx context.Context, art Artifact) (Artifact, error) // 唯一(workspace_id,path)；sha 变化则 version+1
    GetArtifactByPath(ctx context.Context, workspaceID, path string) (Artifact, error)
    ListArtifacts(ctx context.Context, orgID, userID int64, workspaceID string, limit int) ([]Artifact, error)
    ListArtifactsByPaths(ctx context.Context, orgID, userID int64, paths []string) ([]Artifact, error)
    MoveArtifact(ctx context.Context, orgID, userID int64, oldPath, newPath string) error // 文件与目录前缀；按目标路径重绑 workspace_id，冲突返回 ErrArtifactConflict
    DeleteArtifact(ctx context.Context, orgID, userID int64, path string) error         // 文件与目录前缀（substr 精确匹配）
}

type TaskFiles interface {
    TaskFiles(ctx context.Context, orgID, userID int64, taskID string) ([]string, error)
    RenameTaskFileRefs(ctx context.Context, orgID, userID int64, oldPath, newPath string) (int, error) // rename/move 同步任务 files 引用
}

type WriteObservation struct {
    OrgID, UserID int64
    RootAbs       string // 用户根绝对路径（仅用于读文件计算 hash/size；不用于路径授权）
    Path          string // 用户根相对路径
    ProducedBy    string
    ExecutionID   string
    StepID        string
}

type Service struct { store Store; tasks TaskFiles; enabled bool }
func NewService(store Store, tasks TaskFiles, enabled bool) *Service
func (s *Service) Enabled() bool
func (s *Service) EnsureDefaultWorkspace(ctx context.Context, orgID, userID int64) (Workspace, error)
func (s *Service) RecordWrite(ctx context.Context, obs WriteObservation) error
func (s *Service) CreateWorkspace(ctx context.Context, orgID, userID int64, name, rootPath, template string) (Workspace, error)
func (s *Service) GetWorkspace(ctx context.Context, orgID, userID int64, id string) (Workspace, error)
func (s *Service) ListWorkspaces(ctx context.Context, orgID, userID int64) ([]Workspace, error)
func (s *Service) DeleteWorkspace(ctx context.Context, orgID, userID int64, id string) error
func (s *Service) ListArtifacts(ctx context.Context, orgID, userID int64, workspaceID string, limit int) ([]Artifact, error)
func (s *Service) MovePath(ctx context.Context, orgID, userID int64, oldPath, newPath string) error
func (s *Service) DeletePath(ctx context.Context, orgID, userID int64, path string) error
func (s *Service) ListByTask(ctx context.Context, orgID, userID int64, taskID string) ([]Artifact, error)
func (s *Service) RenameTaskRefs(ctx context.Context, orgID, userID int64, oldPath, newPath string) (int, error)
```

- **Store 不提供 `EnsureDefaultWorkspace`**：`EnsureDefaultWorkspace` 是 Service 方法——先 `GetDefaultWorkspace`，未找到再 `CreateWorkspace(Workspace{Name:"Personal", RootPath:"", IsDefault:true, Template:"personal"})`；若 `CreateWorkspace` 返回 `ErrWorkspaceConflict`（并发创建）则重读 `GetDefaultWorkspace` 返回。

错误哨兵：`ErrDisabled`、`ErrWorkspaceNotFound`、`ErrArtifactNotFound`、`ErrInvalidPath`、`ErrInvalidWorkspace`、`ErrWorkspaceConflict`、`ErrArtifactConflict`。

### 4.2 Service 行为契约

- **禁用/未装配**：`enabled=false` 或 `store==nil` → `Enabled()==false`；`RecordWrite/MovePath/DeletePath` 直接返回 nil；读取方法返回 `ErrDisabled`（或领域错误）；零 DB 调用。`&Server{}` 测试字面量 nil-safe。
- **路径规范化（唯一入口，B-03）**：提供两个变体避免“空串合法”矛盾：
  - `NormalizeFilePath(input string) (string, error)`：输入支持前导 `/` 或相对路径；反斜杠转 `/`；**先按 `/` 切段拒绝任何 `.`/`..` 段**（`a/../b` 直接拒绝，不做清理放过）；再 `path.Clean`、去前导/尾随 `/`；**拒绝空串**、控制字符、盘符；失败返回 `ErrInvalidPath`；
  - `NormalizeWorkspaceRoot(input string) (string, error)`：**允许空串/`/` → 返回 `""`**（默认工作区，覆盖整个用户根）；非空时按 `NormalizeFilePath` 规则得到子目录相对路径；若落在 `procdata.InPayload` 或任一目录段以 `.` 开头 → `ErrInvalidPath`；
  - 文件路径（`artifacts.path`、`tasks.files` 归一值）始终是**用户根相对路径**（规范化后无前导 `/`），不依赖 Workspace 的 `root_path`；`RootPath` 为空仅用于默认工作区。
- **排除规则（`RecordWrite`）**：
  - `procdata.InPayload(path)` 为真 → 跳过（含 `/workbench/*`、`/runs/_pipeline/*`）；
  - 任一路径段以 `.` 开头（如 `.agent`）→ 跳过；
  - 文件不存在/非普通文件（目录、socket 等）→ 跳过；stat 失败 → 跳过（warn）。
- **`RecordWrite(ctx, WriteObservation{OrgID, UserID, RootAbs, Path, ProducedBy, ExecutionID, StepID})`**（`Path` 为用户根相对路径，`RootAbs` 为用户根绝对路径）：
  1. 规范化/排除；`os.Stat` 失败/非普通文件 → 跳过并 warn；stat 成功后计算 `size` 与 `sha256`（流式读取）：若文件可读但读取失败，仍记录 artifact 但 `sha256=""`（内容未知，Store 不递增 version，仅更新非版本字段）；不阻塞写入返回；
  2. 选工作区：查 owner 的 workspaces，取 `root_path` 是 `path` 最长前缀匹配（按目录边界）的那个；无则调 `EnsureDefaultWorkspace(ctx, orgID, userID)`（见下），懒创建唯一默认工作区（`root_path=""`、`is_default=1`、`name="Personal"`；并发/唯一索引冲突时重读）；
  3. `UpsertArtifact`：按 `(workspace_id, path)` upsert；新建 `version=1`；已存在时：`sha256` 相同 → 仅更新 size/produced_by/execution_id/step_id（保留 version）；`sha256` 不同 → `version+1` 并更新全部字段；`updated_at=now`；
  4. 任何错误只返回 error 给调用方 warn 忽略；`RecordWrite` 不 panic。
- **`MovePath(ctx, orgID,userID, oldPath, newPath)`**（B-01/B-05）：
  - 规范化两者（均为非空文件/目录路径，拒绝 `..` 等）；
  - 精确/目录前缀匹配**不使用 `LIKE`**（SQLite LIKE 对 ASCII 大小写不敏感且需 ESCAPE），改为按长度与 `substr` 的精确二进制比较：
    ```sql
    WHERE org_id=? AND user_id=?
      AND (path = ?old
           OR (length(path) > length(?old) AND substr(path, 1, length(?old)+1) = ?old || '/'))
    ```
    新路径：`substr(path, length(?old)+1)` 拼接 `?new`（目录保持前缀）；`length()`/`substr()` 按字符计，与 Go `path` 字节无关但前缀/切片在同一 SQL 内一致，且大小写敏感（BINARY 比较）；
  - **跨工作区重绑**（B-05/N-06）：Service.MovePath 先调用 `EnsureDefaultWorkspace` 确保默认工作区存在，再调用 Store.MoveArtifact；Store 对每条命中的 artifact 计算新路径，按最长 `root_path` 前缀选择已有工作区，无匹配则落到默认工作区（root_path=""）得到目标 `workspace_id`，在**单事务**内更新 `workspace_id,path`；若目标 `(workspace_id, newPath)` 已存在 → 事务回滚返回 `ErrArtifactConflict`（不覆盖，调用方 warn）；无匹配返回 nil；
  - 冲突/错误返回 error 由调用方 warn 忽略，不改变磁盘文件。
- **`DeletePath(ctx, orgID,userID, path)`**：使用同一 `substr` 精确/目录前缀条件（不用 `LIKE`）删除匹配 artifact 行；不删文件；无匹配返回 nil。
- **`ListByTask(ctx, orgID,userID, taskID)`（B-04 契约）**：`TaskFiles` 取 `tasks.files`（相对用户根；真实数据可能带前导 `/`、反斜杠、空串条目）；对每个条目用 `NormalizeFilePath` 归一（非法条目跳过并 warn），去重后调用 `ListArtifactsByPaths` 返回匹配 artifact（跨默认/自定义工作区按 `org_id,user_id,path` 匹配；结果按 `path ASC, workspace_id ASC` 排序）；**任务不存在或任务无可用文件均返回 `(nil, nil)`（空切片不报错）**；`enabled=false` → `ErrDisabled`；不扫描磁盘、不回溯未记录文件。
- **`EnsureDefaultWorkspace(ctx, orgID,userID)`**：仅 Service 内部/导出方法；懒创建默认工作区 `Workspace{Name:"Personal", RootPath:"", IsDefault:true, Template:"personal"}`（`root_path=""` 的合法写入口**只有**此方法；唯一索引冲突时重读并返回）；返回已存在或新建的默认工作区。
- **`CreateWorkspace(ctx, orgID,userID,name,rootPath,template)`**（B-03）：仅内部 Service 方法（S3 无 HTTP 入口）；`name` trim 后非空且 ≤128 字符；`rootPath` **必须非空**且经 `NormalizeWorkspaceRoot` 得到子目录相对路径（空串/`/` 返回 `ErrInvalidPath`，不得绕过 `EnsureDefaultWorkspace`），禁止 procdata/隐藏路径；`template` 仅存值（缺省 `custom`）；创建的 workspace 固定 `is_default=false`；与现有 owner 的 name 或 root_path 冲突返回 `ErrWorkspaceConflict`；`DeleteWorkspace` 仅删元数据（artifacts 级联），不删磁盘文件。
- **`RenameTaskRefs(ctx, orgID,userID, oldPath,newPath)`**（B-04）：Service 对任务文件引用同步的唯一出口：规范化新旧路径（`NormalizeFilePath`，失败返回 `ErrInvalidPath`）；禁用/nil/tasks==nil 直接返回 nil；调用 `tasks.RenameTaskFileRefs(ctx, orgID,userID, oldRel,newRel)` 返回受影响任务数；错误原样返回由调用方 warn。
- **rename/move 与 `tasks.files`（B-04）**：现有 `handleRename`/`handleMove` 不更新任务引用，会导致任务↔artifact 关联断裂。S3 在 `handleRename`/`handleMove` 磁盘操作成功后，由 server helper 调用 `workspace.Service.RenameTaskRefs(ctx, orgID,userID, oldRel,newRel)`（**不得在 server 直接调 db 方法**），Service 内部规范化后调用 `TaskFiles.RenameTaskFileRefs(ctx, orgID,userID, oldRel,newRel)`：
  - DB 实现（`*db.DB`）在单事务内扫描该 owner 的 `tasks`（`org_id=? AND user_id=?`），解析 `files` JSON（复用 `decodeTaskFiles` 语义，非法/空数组跳过不报错），对精确匹配或目录前缀匹配（按目录边界）的条目替换：保留原条目前导 `/` 风格（原条目以 `/` 开头则新值也带 `/`，否则不带）；有改动才写回 `files` 并更新 `updated_at`，并复用既有 `bumpUserRevision`/`users.revision` 机制（tasks 表无 revision 列）让任务列表对账感知；返回受影响任务数；
  - 失败仅 warn（不改文件操作结果）；任务删除/文件删除不修改 `tasks.files`（保持现状；`ListByTask` 仅返回仍存在的 artifact）。
- **`GetWorkspace/ListWorkspaces/ListArtifacts`** 透传 Store；读取时 `enabled=false` 返回 `ErrDisabled`。

### 4.3 DB 实现（`internal/db/workspace_artifacts.go`）

- `*db.DB` 实现 `workspace.Store`（编译期断言 `var _ workspace.Store = (*DB)(nil)`）；`TaskFiles` 实现 `workspace.TaskFiles`：`TaskFiles` 调用现有 `GetTaskByID` 返回 `task.Files`（不存在返回 `(nil, nil)`）；`RenameTaskFileRefs` 在事务内遍历该 owner 任务、按规范化后的精确/目录前缀替换 `files` JSON 条目（保留前导 `/` 风格）、更新 `updated_at` 与 `revision`，返回受影响任务数。
- `UpsertArtifact` 在单事务内 `SELECT sha256, version FROM artifacts WHERE workspace_id=? AND path=?` → 不存在 INSERT；存在且 sha 相同 UPDATE 非版本字段（保留 `version`）；sha 不同 UPDATE version=version+1；`UNIQUE` 冲突按重试一次（并发同路径写）后报错；`sha256=""`（读取失败/不可读）时按内容未知处理：不递增 version，仅更新 size/来源/时间。
- `MoveArtifact`/`DeleteArtifact` 使用 §4.2 的 `length()/substr()` 精确前缀条件；`MoveArtifact` 逐行重绑目标 `workspace_id`（事务内，冲突回滚 `ErrArtifactConflict`）。
- `Store.CreateWorkspace` 遇 name/root_path/默认唯一索引冲突返回 `ErrWorkspaceConflict`；默认工作区并发创建冲突由 Service 的 `EnsureDefaultWorkspace` 捕获后重读 `GetDefaultWorkspace`（Store 不实现 `EnsureDefaultWorkspace`）。

## 5. Server 装配与影子埋点

### 5.1 装配

- 配置新增 `workspace_artifacts.enabled`（`WorkspaceArtifactsConfig{Enabled *bool}`，`IsEnabled()` 缺省 true；`mergeConfig` 显式非 nil 覆盖；`config.yaml` 增加段）。
- `Server` 新增字段 `workspaces *workspace.Service`（nil = 禁用/未装配）。
- `newWithDeps`：`if cfg.WorkspaceArtifacts.IsEnabled() && deps.DB != nil { srv.workspaces = workspace.NewService(deps.DB, deps.DB, true) }`（`DB` 同时实现 Store 与 TaskFiles）。
- 所有调用点只通过 helper `s.workspaceRecordWrite(ctx, orgID,userID, relPath, producedBy, execID, stepID)` 等；先用 `if s == nil || s.workspaces == nil` 短路，错误仅 `slog.Warn("workspace artifact shadow failed", …)`，**绝不改变文件操作/HTTP 响应**。

### 5.2 埋点（S3 覆盖范围）

| 路径 | 接入点 | 调用 |
|---|---|---|
| AI `write_file` 工具（chat / pipeline 工具步 / 定时 job 共用） | `execAITool` 的 `write_file` 成功分支（`fsWriteUnder` 返回成功后） | `RecordWrite`：`orgID/userID` 取自当前 iris ctx；`RootAbs` 用 `s.userRoot(ctx)`（空则跳过）；`ExecutionID=executionIDFromContext(aiToolRunCtx(ctx))`；`StepID=executionStepIDFromContext(aiToolRunCtx(ctx))`；`ProducedBy=executionSourceFromContext(aiToolRunCtx(ctx))` 的 `source`（chat/pet/api/tool/job；无 source → `unknown`；S3 在 `handleAIChat` 补 `withExecutionSource(runCtx, source, trigger)` 使 chat/pet 路径也有明确 source，见 §6） |
| HTTP 上传 | `handleUpload` 每个文件写入成功后 | `RecordWrite` `ProducedBy="upload"`，无 execution/step |
| HTTP 重命名 / 移动 | `handleRename`、`handleMove` 成功返回前 | `MovePath(oldRel,newRel)`（文件或目录前缀） |
| HTTP 删除 | `handleDeleteFile` 成功返回前 | `DeletePath(relPath)`（文件或目录前缀） |
| 目录创建 | `handleMkdir` | 不参与（只记普通文件） |

- **stepID 上下文**：`runPipeline` 的 `exec` 回调入口用 `withExecutionStep(stepCtx, stepID)` 包装（`execution_shadow.go` 新增 context key + helper），使 `pipelineStepContext` → `withToolContext` → `execAITool` 链路上的 `aiToolRunCtx(ctx)` 可读取；chat 路径无 stepID（空串）。
- **ProducedBy 推导（B-02）**：直接取 `executionSourceFromContext(ctx)` 的 `source`（取值为 `chat`/`pet`/`api`/`tool`/`job`，与 `events.Source*` 完全一致；无 execution/source 时 `unknown`）；上传固定 `upload`。`handleAIChat` 在创建 recorder 的同一处补 `runCtx = withExecutionSource(runCtx, source, trigger)`，使 chat（source=chat）与 pet（source=pet）工具写入可正确映射；`runPipeline` 已有 source 包装不变。
- **明确不覆盖**：`run_code` 沙箱写入、`aicode` 其他输出路径、分享导入、`writeRunDetail`/procdata、直接修改磁盘、存量文件（无回填扫描）。这些在 S4/P1 用统一 `fs` Capability 收口；S3 文档/测试如实声明。

### 5.3 任务关联（读取）

- 复用既有 `tasks.files`；`workspace.Service.ListByTask(ctx, orgID, userID, taskID)` 调 `TaskFiles` 取路径数组，规范化后 `ListArtifactsByPaths`（按 `org_id,user_id,path`，跨工作区匹配同 path）。
- 无新表/无写入钩子；删除任务不影响 artifact；任务里引用了未被记录过的文件（存量/未埋点路径）时返回空数组（不回退扫描磁盘），文档明确。

### 5.4 行为不变

- 不改任何 HTTP 路由/响应/状态码；不改文件系统权限、沙箱、`resolveUserPath`、`userRoot`；不改前端；不改老表；
- 文件写入/上传/移动/删除在元数据服务失败、禁用、nil 时结果完全不变。

## 6. 实施文件边界

| 文件 | 类型 | 内容 |
|---|---|---|
| `internal/db/migrations/000033_workspace_artifacts.up.sql` / `.down.sql` | 新增 | 2 表 + 索引 |
| `internal/db/workspace_artifacts.go` | 新增 | `*db.DB` 实现 `workspace.Store` + `TaskFiles` |
| `internal/db/workspace_artifacts_test.go` | 新增 | T1/T2 |
| `internal/workspace/workspace.go`、`service.go` | 新增 | 类型/Store/错误哨兵；Service（开关/路径/排除/sha/版本/工作区选择/任务查询/移动删除） |
| `internal/workspace/workspace_test.go`、`service_test.go` | 新增 | T3/T4 |
| `internal/server/workspace_artifacts.go` | 新增 | Server 侧 helper（record/move/delete/ListByTask）与 context 推导 |
| `internal/server/workspace_artifacts_test.go` | 新增 | T5~T7（真实文件写入/上传/move/rename/delete 埋点、execution/step 关联、禁用/故障隔离、任务关联） |
| `internal/server/{server.go,app.go,execution_shadow.go,pipeline.go,aitools.go,upload.go,fsops.go,aichat.go}` | 修改（小） | `workspaces` 字段与装配；`withExecutionStep`；`handleAIChat` 补 `withExecutionSource`；各埋点调用（不改原文件操作逻辑） |
| `internal/config/config.go`、`config_test.go`、`config.yaml` | 修改（小） | `WorkspaceArtifactsConfig`（默认 true）+ 测试 |
| `internal/db/e2e_schema_digest.go`、`e2e_bootstrap.go`、`e2e_schema_digest_test.go`、`migration_baseline_test.go` | 修改 | §7 全部摘要常量/清单 + 新表断言 |
| `CHANGELOG.md` | 修改 | `[Unreleased]` 条目 |
| `.project-execution/stages/2026-12-25_workspace-artifact/` | 治理 | 实施/测试/审查/验收/基线文档 |

不改：`internal/pipeline/**`、`internal/events/**`、前端、`go.mod`、HTTP 路由、旧表结构、`internal/procdata`。

## 7. 迁移与 E2E Schema 摘要（同提交）

新增 `000033_workspace_artifacts.up.sql`/`.down.sql` 后必须同提交更新：
1. `internal/db/e2e_schema_digest.go`：`canonicalMigrationSchemaFiles` 追加 `{"000033_workspace_artifacts.up.sql", <bytes>}`；`ExpectedMigrationSchemaEntries` 64→**66**；`ExpectedMigrationSchemaUpFiles` 32→**33**；重算 `ExpectedMigrationSchemaBytes`、`ExpectedMigrationSchemaSHA256`、`ExpectedMigrationManifestSHA256`、`ConfusableSchemaHexTextSHA256`（按现有固定向量规则）；同步注释；
2. `internal/db/e2e_bootstrap.go`：`e2eExpectedMigrationNames` 追加 000033；`E2EMigrationsFinalVersion` 32→**33**；`E2EExpectedSchemaSHA256` 更新；
3. `internal/db/migration_baseline_test.go`：表清单增加 `workspaces`、`artifacts`（关键列 `artifacts.version`、`artifacts.execution_id` 等）；
4. 运行 `TestMigrationSchemaDigest_*`、`TestOpenE2EFreshBootstrap`、`TestE2E*` 必跑通过；在实施/测试报告记录旧→新常量值。

## 8. 测试设计

| ID | 场景 | 断言（testify） | 位置 |
|---|---|---|---|
| T1 | 迁移/表/索引/down | 两表与索引存在；`migration_baseline_test` 更新；独立库执行 down 删表 | `internal/db/workspace_artifacts_test.go`、`migration_baseline_test.go` |
| T2 | Store 语义 | 默认工作区唯一（唯一索引）；Create/Get/List/Delete 工作区（级联删 artifact 元数据）；Upsert 新建 version=1、sha 相同不增版本、sha 变化 version+1 并更新字段（`sha=""` 不增版本）；`MoveArtifact` 精确/目录前缀（大小写敏感：`notes/` 不匹配 `Notes/`）且跨工作区重绑 `workspace_id`、目标冲突 `ErrArtifactConflict` 回滚；`DeleteArtifact` 精确/前缀；按路径查；错误映射 | `internal/db/workspace_artifacts_test.go` |
| T3 | Service 基础/禁用 | 禁用/nil store：`RecordWrite/MovePath/DeletePath` 返回 nil、读取 `ErrDisabled`、零存储调用；nil `Service` 安全；路径规范化/拒绝 `..`/空/控制字符/反斜杠；`procdata.InPayload` 与点开头路径排除；非普通文件跳过 | `internal/workspace/workspace_test.go`、`service_test.go` |
| T4 | Service 业务 | sha256 与 size 计算；内容变更 version+1；工作区选择（默认懒创建；自定义 root_path 最长前缀匹配）；`NormalizeWorkspaceRoot` 允许空串（默认）而 `NormalizeFilePath` 拒绝空串且先拒绝 `..` 段（`a/../b` 报错）；`CreateWorkspace(rootPath=""|"/")` 返回 `ErrInvalidPath`、`is_default=false`；冲突 name/root_path 返回 `ErrWorkspaceConflict`；`EnsureDefaultWorkspace` 懒创建且并发冲突重读（`-race`）；不能指向 procdata/隐藏路径；`MovePath` 前无默认工作区时自动创建；sha 读失败记录 `sha=""` 且 version 不增；`DeleteWorkspace` 不删磁盘文件；`MovePath`/`DeletePath` 文件与目录前缀；`ListByTask` 通过 TaskFiles（含带前导 `/` 的 files 条目）返回匹配 artifacts、无文件/任务不存在返回空 | `internal/workspace/service_test.go` |
| T5 | 文件写埋点 | pipeline 工具步 `write_file`（`AllowWrite:["write_file"]`）：文件落盘且 artifact 行记录 `path`/`size`/`sha256`/`version=1`/`produced_by=api 或指定 source`/`execution_id`=当前执行/`step_id`；chat 路径 `write_file`（stub 网关，审批自动放行或 mock）记录 `produced_by=chat`；同路径再次写入内容变化→version=2；内容不变→version 不变；上传接口落 artifact（produced_by=upload）；rename/move 更新 path（含目录前缀、跨工作区重绑）；delete 删除元数据且**磁盘文件行为不变** | `internal/server/workspace_artifacts_test.go` |
| T6 | 任务关联与读取 | 建任务（`files:["/notes/a.md"]` 带前导 `/`），通过 artifact 写该文件后 `ListByTask` 返回对应 artifact；改名/移动（含目录前缀 move、`users.revision` 递增）后 `tasks.files` 引用被同步替换（保留前导 `/` 风格、非法 JSON 跳过）且 `ListByTask` 仍匹配；任务引用不存在文件返回空；无新表/旧任务其它字段行为不变 | `internal/server/workspace_artifacts_test.go` |
| T7 | 开关/隔离/nil-safe | `workspace_artifacts.enabled=false`：`srv.workspaces==nil`，写文件/上传/rename/delete 成功且 `workspaces`/`artifacts` 表零行、`tasks.files`/`users.revision` 不变；注入 failing Store：上述操作仍成功、仅 warn；`&Server{}` 上下文 helper 不 panic | `internal/server/workspace_artifacts_test.go`、`internal/config` |
| T8 | E2E schema 摘要 | 新摘要常量与 fresh/open 成功；`TestMigrationSchemaDigest_*`、`TestOpenE2EFreshBootstrap`、`TestE2E*` 必跑 PASS（不得跳过） | `internal/db/*_test.go`、`internal/server/e2e_*_test.go` |
| T9 | 回归/构建 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/workspace ./internal/db ./internal/server/ ./internal/events ./internal/config/... ./internal/pipeline/... ./cmd/workbench -count=1` PASS；`go test -race ... ./internal/workspace ./internal/db ./internal/server -run 'TestWorkspace|TestArtifact|TestStore|TestE2E'` PASS；`go build -tags sqlite_fts5 ./...`、`go vet -tags sqlite_fts5 ./...` 通过 | 命令记录 |
| T10 | 启动烟测 | 临时二进制启动：`/` 200、`/api/userinfo` 401；DB 有 `workspaces`/`artifacts` 表且 schema version=33；无启动错误 | 实施/测试报告 |

## 9. 验收标准

1. 改动限定在 §6；仅新增迁移 `000033`（2 表）与 `workspace_artifacts.enabled` 配置，不改旧表/旧 API/路由/前端/依赖/`internal/pipeline`/`internal/events`；`CHANGELOG.md` 已补条目；
2. T1~T10 有真实执行记录并通过；E2E schema 摘要与 E2E 测试必跑通过；
3. 行为等价：文件上传/写入/rename/move/delete 的响应、磁盘结果、权限边界不变；元数据失败/禁用/未装配不影响主流程；
4. 任务关联通过 `tasks.files` 推导正确；`workspaces`/`artifacts` 元数据语义与设计一致（默认懒创建、删除工作区不删文件、version 递增规则）；
5. 独立实施审查无阻断；用户验收通过后冻结基线（`BASELINE-WORKSPACE-ARTIFACT-V1`）。

## 10. 风险与回滚

| 风险 | 影响 | 缓解 |
|---|---|---|
| 新迁移再次改变 E2E schema 摘要 | E2E/启动受阻 | §7 同提交重算全部常量/清单，E2E 必跑 |
| 元数据写失败影响文件操作 | 可用性回归 | 所有埋点 best-effort + 独立 helper 捕获；禁用开关；T7 注入失败 Store 验证 |
| 大文件计算 sha256 延迟 | 写入/上传变慢 | 流式计算、失败跳过不阻塞；仅对成功写/上传计算；若后续性能问题可在 P1 改异步 |
| 目录移动/删除前缀 SQL 错配 | 元数据脏 | 使用 `length()/substr()` 精确二进制前缀（不用 LIKE/ESCAPE），大小写敏感、目录边界匹配；T2/T5 覆盖 |
| 未覆盖写路径导致元数据不全 | 一致性预期 | 文档明确不覆盖清单；S4 统一 fs Capability 收口；不把元数据作为业务事实 |
| 工作区/artifact 管理缺口（无 UI/API） | 用户不可见 | S3 定位元数据底座；Service 方法已测；后续阶段接 API/UI |

**回滚**：删除埋点调用与 `internal/workspace`/`internal/db/workspace_artifacts.go`、配置项；`000033.down.sql` 删除两表；恢复 E2E 摘要常量到 32；无旧数据/API 兼容负担。

## 11. 待用户确认

1. 是否认可 S3 范围（2 张元数据表 + 影子埋点 + 任务关联复用 `tasks.files` + 无新 HTTP API/UI）？
2. 是否批准本详细设计并授权独立设计审查（或直接进入实施授权，需单独记录）？
