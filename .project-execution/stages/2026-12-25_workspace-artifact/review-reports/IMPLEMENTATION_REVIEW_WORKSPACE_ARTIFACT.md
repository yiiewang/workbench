# Workspace/Artifact 元数据（P0-S3）独立实施审查报告

## 首屏摘要（面向人）

- **一句话结论**：按设计 V4 核对源码后，迁移 `000033`、E2E schema 摘要、`internal/workspace`、`internal/db/workspace_artifacts.go` 与 Server 影子埋点整体实现正确，未发现 BLOCKING 功能/迁移/安全/兼容缺陷；独立复跑全量测试、`-race`、`go build`、`go vet` 及 schema 摘要/迁移基线测试全部 PASS。主要剩余问题是**测试证据与测试报告覆盖说明不完全一致**（部分 T2/T4/T5/T7 断言缺失或未真正走目标路径）及少量 NON-BLOCKING 边界/可观测性细节，属于验收前建议补强的条件。**整体结论 CONDITIONAL PASS（0 个 BLOCKING）**；建议补齐下述测试与轻微边界处理后再做用户验收，审查结论不代表用户验收/批准。
- **当前状态**：`DEL-143` 独立实施审查完成（仅静态源码核对与只读测试复跑；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；`DEL-141`/`DEL-142` 已提交，未 commit/push/deploy。
- **用户需要做什么**：等待验收决定；建议要求实施者先补 N-01 所列测试断言/用例（尤其是级联删除、真实 `handleAIChat` 路径、禁用/failing Store 对 upload/rename/delete 的隔离、`sha` 读失败与真正并发 `EnsureDefaultWorkspace`），再执行最终验收；是否直接接受为验收决定，由用户自行判断。
- **关键要点**：
  1. **迁移与 E2E 摘要一致且通过**：`000033_workspace_artifacts.up.sql` 与 V4 §3 一致（`workspaces`/`artifacts`、唯一约束、partial unique、级联 FK），down 顺序正确；实际文件 1590 字节，`ExpectedMigrationSchemaEntries=66`、`UpFiles=33`、`Bytes=32055`、SHA=`14de0527...c9137`、Manifest=`ea66a914...0908`、Confusable=`2eae2a3a...735c`、`E2EMigrationsFinalVersion=33`、`e2eExpectedMigrationNames` 含 000033、`migration_baseline_test.go` 已加表/列；独立复跑相关测试 PASS。
  2. **核心实现符合 V4**：`NormalizeFilePath` 先按段拒绝 `.`/`..`、控制字符/盘符/反斜杠；`NormalizeWorkspaceRoot` 仅空串/`/` 为默认并拒 procdata/隐藏；`EnsureDefaultWorkspace` 是 `root_path=""` 唯一入口且冲突重读；`CreateWorkspace` 拒空 root/固定 `is_default=false`/冲突 `ErrWorkspaceConflict`；`RecordWrite` 计算 size/sha/version、最长 root 前缀选择、默认懒创建；`MovePath` 先确保默认；`ListByTask` 前导 `/` 归一去重/空契约；`RenameTaskRefs` 唯一出口；DB `MoveArtifact`/`DeleteArtifact` 使用 `length()/substr()` 大小写敏感精确前缀，跨工作区重绑与冲突回滚；`RenameTaskFileRefs` 事务内更新 `tasks.files`、保留前导 `/`、跳过非法 JSON 并经真实 `bumpUserRevision` 更新 `users.revision`。
  3. **Server 接线与安全核对**：`Server.workspaces` 经 `newWithDeps` 按 `workspace_artifacts.enabled` 装配；`withExecutionStep` 在 `runPipeline` exec 入口注入并沿 `pipelineStepContext`→`withToolContext`→`execTool`/`aiToolRunCtx` 传播；`aichat.go` 无条件 `withExecutionSource` 并写 `aiRunCtxKey`；`aitools.go`/`upload.go`/`fsops.go` 均在磁盘操作成功后调用 helper，全部 best-effort 3s/ nil-safe，未改变原 HTTP 响应/磁盘/权限边界；SQL 全部参数化并带 owner 过滤；未触碰 `internal/pipeline`/`internal/events`/前端/旧表/路由/`go.mod`。
  4. **测试证据缺口（NON-BLOCKING，但应补强）**：`TestWorkspaceStoreAndArtifactStore` 未真正断言删除工作区级联（artifact 建在 `ws-default`，删除的是 `ws-proj`）；`TestWorkspaceArtifactChatProducedBy` 手工构造 `runCtx` 直接调 `execWriteFile`，未走真实 `handleAIChat`；`TestWorkspaceArtifactDisabledAndFailureIsolation` 仅对 pipeline `write_file` 测禁用/failing Store，未覆盖 upload/rename/delete 及禁用时 `tasks.files`/`users.revision` 不变；Service 测试缺 `RecordWrite` 读文件失败写 `sha=""` 不增版本与真正并发 `EnsureDefaultWorkspace` 用例；`TestWorkspaceArtifactPipelineWriteFile` 的 procdata 断言查询从未写入的路径，属空断言。
  5. **NON-BLOCKING 代码细节**：`workspaceRecordToolWrite` 在无 `execID`（如 `execution_log.enabled=false` 而 workspace 开关开）时把有 source 的写入记为 `produced_by=unknown`，且有 execution 无 source 时受 `executionSourceFromContext` 缺省 `api` 影响；`RecordWrite` 用 `Lstat` 而非 V4 文案的 `Stat`，且不做 realpath 根内复验（默认 AllowSymlink=false 下上游路径操作已做校验，元数据仅读 hash）；`RecordWrite`/`ListByTask` 对跳过路径未 warn；`handleUpload` 用原始 `relPath` 拼元数据路径（含 `.`/`..` 的接口路径会被上游 clean 但 `NormalizeFilePath` 拒绝）。
- **未决问题 / 风险**：`Manifest` V6 第 33 行仍有重复 `DEL-138` 行（治理清理）；`TEST_REPORT` 对 T2/T5/T7 的覆盖描述略强于实际；`workspaceRecordToolWrite` 的 source 推导边界；`RecordWrite` symlink/realpath 硬化；`ListArtifactsByPaths` 极大任务文件数的 SQLite 变量数上限（假设性风险）。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-143` |
| Stage | `2026-12-25_workspace-artifact` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-25 |
| 文档类型 | `IMPLEMENTATION_REVIEW` |
| 审查对象 | `DEL-141` 实施结果与 `DEL-142` 测试证据（对照 `DEL-136` V4） |
| 前序 | `DEL-139` 设计第 3 轮 CONDITIONAL PASS；`DEL-140` / `DEC-20261225-012` 设计批准与实施/测试授权 |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer，未参与 P0-S3 设计、实施或决策；仅依据只读设计/治理文档、实施/测试报告、`git diff`/源码静态核对与只读测试命令独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或实施授权。 |
| 本轮结论 | **CONDITIONAL PASS**（0 个 BLOCKING；N-01~N-05 为 NON-BLOCKING/验收前补强条件） |

---

## 审查对象 / 证据

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-25_workspace-artifact/MANIFEST.md` | V6（`DEL-141`/`DEL-142` SUBMITTED、`DEL-143` NOT_CREATED；第 33 行重复 `DEL-138` 行） |
| 设计（基准） | `/data/workspace/workbench/.project-execution/stages/2026-12-25_workspace-artifact/design/DESIGN_WORKSPACE_ARTIFACT.md` | `DEL-136` V4 |
| 实施授权 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_workspace-artifact/decisions/DECISION_RECORD_WORKSPACE_ARTIFACT_IMPL_AUTH.md` | `DEL-140` / `DEC-20261225-012` |
| 实施报告 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_workspace-artifact/implementation-reports/IMPLEMENTATION_REPORT_WORKSPACE_ARTIFACT.md` | `DEL-141` |
| 测试报告 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_workspace-artifact/test-reports/TEST_REPORT_WORKSPACE_ARTIFACT.md` | `DEL-142` |
| 源码基线 | git `HEAD` = `6df97c8`；工作区有 S3 未提交改动（新增/修改文件见下） | 只读 |
| 新增实现文件 | `internal/db/migrations/000033_workspace_artifacts.{up,down}.sql`、`internal/db/workspace_artifacts.go`、`internal/db/workspace_artifacts_test.go`、`internal/workspace/{workspace.go,service.go,workspace_test.go,service_test.go}`、`internal/server/workspace_artifacts.go`、`internal/server/workspace_artifacts_test.go` | 已读 |
| 修改实现/测试/配置 | `internal/config/{config.go,config_test.go}`、`config.yaml`、`internal/db/{e2e_schema_digest.go,e2e_bootstrap.go,e2e_schema_digest_test.go,migration_baseline_test.go}`、`internal/server/{server.go,app.go,execution_shadow.go,pipeline.go,aichat.go,aitools.go,upload.go,fsops.go}`、`CHANGELOG.md` | 已读 diff |
| 治理文件 | `.project-execution/**/MANIFEST.md`、`STAGES.md` 等有既有未提交修改/新增目录（非本次 Reviewer 修改） | 只读 |

---

## 方法与限制

1. **静态对照**：逐文件阅读新增实现与修改 diff，对照 V4 §3~§9 的 DDL/接口/行为/埋点/边界/测试设计；核对真实 call chain（`execWriteFile`→`workspaceRecordToolWrite`、`runPipeline`→`execPipelineTool`→`withToolContext`→`execAITool`、`aichat.go`→`aiRunCtxKey`、`handleUpload`/`handleRename`/`handleMove`/`handleDeleteFile` hooks）。
2. **只读命令**：`git status --short`、`git diff --stat`/`git diff`、`ls`、`wc -c`、`grep`、`go test`/`go build`/`go vet`（详见下节）；测试会使用系统临时目录与临时 SQLite 数据库（由 Go 测试自动清理），未修改仓库源码/配置。T10 临时二进制启动烟测未由 Reviewer 独立复跑，仅核对 `DEL-142` 记录。
3. **限制**：未对真实浏览器/前端 UI（S3 无前端变更）执行 E2E；未在生产环境验证外部并发/慢盘；未独立测试 `run_code` 等设计明确不覆盖路径。

---

## 设计与实现对照

### 1. 迁移 `000033` 与 E2E Schema 摘要

| 设计 V4 要求 | 实现核对 | 结论 |
|---|---|---|
| `workspaces`/`artifacts` 两表、字段/默认值/唯一约束/默认 partial unique/FK 级联/down 顺序（V4 §3 `:60-100`） | `internal/db/migrations/000033_workspace_artifacts.up.sql:3-39` 与设计一致（`UNIQUE(org_id,user_id,name)` `:13`、`UNIQUE(org_id,user_id,root_path)` `:14`、`idx_workspaces_default` `:17`、`artifacts` `UNIQUE(workspace_id,path)` `:34`、`FOREIGN KEY ... ON DELETE CASCADE` `:35`）；`down` 先 `DROP artifacts` 后 `DROP workspaces`（`down.sql:2-3`）；`db.go:148-152` DSN `_foreign_keys=on` 且单连接；文件字节数 `wc -c`=1590 | 通过 |
| `e2e_schema_digest.go` Entries 66/UpFiles 33/Bytes 32055/三个 SHA/清单/注释（V4 §7 `:269-275`） | `e2e_schema_digest.go:16-21` 值为 66/33/32055、SHA `14de0527...c9137`、Manifest `ea66a914...0908`、Confusable `2eae2a3a...735c`；`:71` 追加 `000033...1590`；`e2e_schema_digest_test.go:19` 注释更新为 66/33/33 | 通过（测试复跑 PASS） |
| `e2e_bootstrap.go` 名称清单/FinalVersion=33/SHA、`migration_baseline_test.go` 表/列断言 | `e2e_bootstrap.go:29-30` `E2EMigrationsFinalVersion=33`、相同 SHA；`:66` 追加 000033；`migration_baseline_test.go:19,37` 增加 `workspaces`/`artifacts` 及 `version`/`execution_id`/`root_path` 列；实际测试 PASS | 通过 |
| 全量 E2E/schema 测试必跑（V4 §7.4） | 复跑全量 `./internal/db`、`./internal/server` 及定向 schema 摘要/基线测试均 PASS（见命令记录） | 通过 |

### 2. `internal/workspace`

| 设计 V4 要求 | 实现核对 | 结论 |
|---|---|---|
| `NormalizeFilePath` 先拒 `.`/`..` 段、空/控制字符/盘符/反斜杠（V4 §4.2 `:176-179`） | `workspace.go:81-110`：反斜杠→`/`，逐 rune 拒控制字符（`:83-87`）、盘符（`:88-90`）、分段拒 `.`/`..`（`:91-101`）、空拒绝（`:102-104`）、再 `path.Clean`/边界复验（`:105-108`）；`workspace_test.go:10-29` 覆盖 `/notes/a.md`、`notes//a.md`、反斜杠与全部拒例包括 `a/../b`/`a/./b`/控制字符/盘符 | 通过 |
| `NormalizeWorkspaceRoot` 空串/`/`/`\` 仅默认、非空按文件规则、拒 procdata/隐藏（V4 §4.2 `:178`） | `workspace.go:114-132` 与测试 `workspace_test.go:31-47`；`procdata.InPayload("/"+clean+"/")` + `clean=="workbench"`/`"runs/_pipeline"`（`:123-124`）；隐藏段 `:126-130` | 通过 |
| 排除 procdata/隐藏/非普通文件（V4 §4.2 `:180-183`） | `workspace.go:134-144`；`service.go:102-109` 先 `NormalizeFilePath` 再 `isExcludedArtifactPath`、`os.Lstat` 非 regular 跳过；`workspace_test.go:49-58`、`service_test.go:358-363` 覆盖 | 通过（无警告见 N-03） |
| 禁用/未装配/nil-safe、零 DB 调用（V4 §4.2 `:175`） | `service.go:36-40` `enabled && store != nil`，`Enabled` nil-safe；各写方法 `!s.Enabled()` 返回 nil，读方法返回 `ErrDisabled`；`service_test.go:208-235` 覆盖 nil/disabled；`workspace_artifacts_test.go:263-308` 覆盖服务端禁用/`&Server{}` | 通过 |
| `EnsureDefaultWorkspace` 唯一默认入口、冲突重读（V4 §4.1 `:169`、§4.2 `:202`） | `service.go:42-65` 先 `GetDefaultWorkspace`，未找到创建 `{Name:"Personal",RootPath:"",IsDefault:true,Template:"personal"}`，`ErrWorkspaceConflict` 时重读；`service_test.go:237-263` 与 `conflictStore:292-309` 测试（冲突为模拟，非真正并发 goroutine） | 通过（测试见 N-01） |
| `CreateWorkspace` 非空 rootPath/固定 `is_default=false`/冲突 `ErrWorkspaceConflict`（V4 §4.2 `:203`） | `service.go:192-222`：空/`/`/`\` 与归一后空返回 `ErrInvalidPath`；`name` trim 非空且 `len<=128`（字节计，见 N-03）；`IsDefault:false`；template 缺省 `custom`；`service_test.go:265-282` 覆盖空/根/冲突/is_default；Store 唯一冲突 `db/workspace_artifacts.go:77-89` 映射 `ErrWorkspaceConflict` | 通过（字节计数 minor） |
| `RecordWrite` 规范化/排除/Lstat/hash/size/默认与最长前缀/version（V4 §4.2 `:184-188`） | `service.go:90-137`：owner/root 校验、归一、排除、`os.Lstat`+regular 判断、`sha256` 流式读取（`:110-118`）、`selectWorkspaceForPath`（`:67-88`，最长 `RootPath` 目录前缀，无则 `EnsureDefaultWorkspace`）、`UpsertArtifact`；调用方上下文外另建 3s 超时（`:127-129`）；`service_test.go:311-383` 覆盖 sha/size/version/排除/最长前缀；读失败路径设计行为见 V4 `:185`/`db:191`，实现 `sha` 留空仍写入，测试未覆盖（N-01） | 通过（测试/细节见 N-01/N-03） |
| `MovePath` 规范化+先确保默认+跨工作区重绑/冲突回滚（V4 §4.2 `:189-199`） | `service.go:139-158` 归一 old/new、mctx、`EnsureDefaultWorkspace`、`store.MoveArtifact`；`service_test.go:385-403,434-440`；DB `MoveArtifact` 见下 | 通过 |
| `DeletePath`、`ListByTask`（前导 `/` 归一/去重/空契约/禁用 `ErrDisabled`）（V4 §4.2 `:200-201`） | `service.go:160-172,260-289`；`ListByTask` 对非法条目跳过（未 warn，见 N-03）、去重、空返回 `(nil,nil)`、`tasks==nil` 返回 nil；`service_test.go:385-432` 覆盖 | 通过 |
| `RenameTaskRefs` 唯一 Service 出口、归一/禁用/nil/tasks==nil 直接返回 nil（V4 §4.2 `:204`） | `service.go:174-190` 完整实现；`service_test.go:405-414` 覆盖禁用；Server `workspaceRenameTaskRefs` 调 `s.workspaces.RenameTaskRefs`（`server/workspace_artifacts.go:82-91`），无 server 直调 db | 通过 |

### 3. `internal/db/workspace_artifacts.go`

| 设计 V4 要求 | 实现核对 | 结论 |
|---|---|---|
| `*db.DB` 实现 `workspace.Store` 与 `TaskFiles` | `workspace_artifacts.go:16-19` 编译期断言；Store 12 个方法（含 `FindWorkspaceByRoot`）均实现：`:45-119` 工作区、`:139-274` 产物读取/写入、`:278-381` 移动/删除；`TaskFiles` `:384-393` 调 `GetTaskByID`，不存在返回 nil | 通过 |
| `UpsertArtifact` 单事务版本规则、sha 相同保留、变化+1、`sha=""` 不增、唯一冲突重试（V4 §4.3 `:213`） | `:139-218`：ID/owner/workspace/path 校验；单事务 SELECT→INSERT/UPDATE；`sha` 非空且与 existing 不同才 `version++`（`:194-200`）；空 sha 保留原 sha/version；`UNIQUE` 冲突最多重试一次（`:152-163`）；`db/workspace_artifacts_test.go:67-89` 覆盖新建/相同/变化/空 sha | 通过 |
| `MoveArtifact` `length()/substr` 精确/目录前缀、大小写敏感、跨工作区重绑、目标冲突回滚（V4 §4.3 `:214`） | `:278-371`：SQL `length(path) > ? AND substr(path,1,?) = ?`（`:286-290`，前缀长度按 rune 计），`newP` rune 切片（`:349-351`），事务内选目标工作区（`:310-348`，最长非默认 root，回落默认），冲突检查 `id<>`（`:356-364`），全部操作在 `tx` 内，错误触发 defer rollback；`db/workspace_artifacts_test.go:105-155` 覆盖大小写、目录前缀、跨工作区、冲突；`DeleteArtifact` `:373-381` 同精确前缀；无 `LIKE`/`len()` | 通过 |
| `RenameTaskFileRefs` 事务、扫描 owner tasks、解析 JSON/非法跳、前导 `/` 保留、目录边界、`bumpUserRevision`、affected 任务数（V4 §4.2 `:206`、§4.3 `:212`） | `:397-476`：`tx` 内 `SELECT id, files FROM tasks WHERE org_id=? AND user_id=?`（`:408`），`json.Unmarshal` 失败/空数组跳过（`:429-431`），反斜杠→`/`、`TrimPrefix("/")`、精确/`oldPath+"/"` 前缀（`:433-451`），有变化才 `UPDATE tasks SET files=?, updated_at=datetime('now')`（`:460-464`），按原条目 `hadLeading` 补 `/`（`:439-441,446-448`），affected>0 调 `bumpUserRevision`（`:467-471`，真实函数见 `internal/db/tasks.go:181-192`，并核对 `tasks.go:194-199` `GetRevision`；`users.go` 无该函数）；`db/workspace_artifacts_test.go:157-200` 覆盖精确/目录前缀/前导 `/`/非法 JSON/TaskFiles；server `workspace_artifacts_test.go:177-202` 验证 `users.revision` 递增 | 通过（细节见 N-05） |
| owner 隔离/SQL 参数化/路径注入安全 | 所有 SQL 使用 `?` 参数；工作区/产物查询按 `org_id,user_id` 过滤（`ListArtifacts/ByPaths/MoveArtifact/DeleteArtifact` 等）；`TaskFiles`/`RenameTaskFileRefs` 经 owner 过滤；`ListArtifactsByPaths` 的 `IN` 占位符按路径数量生成、值全部参数化（`:248-259`）；无字符串拼接用户值；`GetWorkspace`/`GetArtifactByPath` 为内部 Store 方法（Service `GetWorkspace` 另做 owner 校验，`:224-236`） | 通过（见 N-04 边缘说明） |

### 4. Server 装配与影子埋点

| 设计 V4 要求 | 实现核对 | 结论 |
|---|---|---|
| 配置 `workspace_artifacts.enabled` 默认 true、`mergeConfig` 非 nil 覆盖、yaml 段（V4 §5.1 `:221-223`） | `config.go:29,40-46,717-719`；`config.yaml:147-149`；`config_test.go:411-423` 测试默认/关闭/空覆盖；`server.go:43-44` 字段；`app.go:92-94` `newWithDeps` 仅在 `cfg != nil && db != nil && IsEnabled()` 时 `workspace.NewService(deps.DB,deps.DB,true)` | 通过 |
| Server helpers best-effort/3s bg ctx/nil-safe（V4 §5.1 `:224`） | `server/workspace_artifacts.go:16-106`：全部先 `s==nil || s.workspaces==nil` 短路，内部 `context.WithTimeout(context.Background(), 3*time.Second)`，失败 `slog.Warn("workspace artifact shadow failed",...)`；`workspaceRecordToolWrite` 另取 `s.userRoot`/exec/step/source；`workspace_artifacts_test.go:263-308` 覆盖禁用/失败 Store/`&Server{}` 不 panic | 通过（source 条件见 N-02） |
| `executionStepIDFromContext`/`withExecutionStep` 传播；`aichat.go` source 无条件写 `aiRunCtxKey`（V4 §5.2 `:236-237`） | `execution_shadow.go:16,49-67` 新增 key/helper；`pipeline.go:379-380` 在 `exec` 回调入口 `stepCtx = withExecutionStep(stepCtx, stepID)`，早于 `pipelineStepContext`（`:382`）；`pipeline.go:48-75` 用 `http.NewRequestWithContext(ctx,...)`，`ai.go:127-134` `aiToolRunCtx` 取 `Request().Context()` 或 `aiRunCtxKey`；`aichat.go:88-89` 在 `startExecution` 前无条件 `withExecutionSource` 并更新 `aiRunCtxKey`，`:95-97` 有 recorder 时再次更新；`workspace_artifacts_test.go:86-142` 验证 stepID=`s1`、execution/source | 通过 |
| `write_file`、上传、rename/move、delete 埋点成功点（V4 §5.2 `:228-234`） | `aitools.go:2249-2250` `execWriteFile` 在 `fsWriteUnder` 返回成功后调用 `workspaceRecordToolWrite`；`upload.go:107-110` 每个 `saveUploadFile` 成功（`:96-101`）后调用 `workspaceRecordUpload`（`userRoot` 非空）；`fsops.go:175` `handleDeleteFile` 在 `os.RemoveAll`/RAG 后 `workspaceDeletePath(cleanRel)`；`:227-228` `handleRename`、`:297-298` `handleMove` 在 `os.Rename`/RAG 后先 `workspaceMovePath` 再 `workspaceRenameTaskRefs`；`handleMkdir` 未触碰；`workspace_artifacts_test.go:154-236` 覆盖 upload/rename/move/目录 move/delete；`:238-261` 覆盖写文件 chat produced_by | 通过（测试缺口见 N-01） |
| best-effort 不改变文件操作/响应/权限边界；任务引用同步与 Move 顺序/失败隔离（V4 §5.4、§4.2 `:205-207`） | diff 仅增加 hook 调用；helpers 吞错 warn；`handleRename`/`handleMove` 两 helper 独立调用，任一失败不影响另一或原响应；`handleDeleteFile` 不修改 `tasks.files`（`RenameTaskRefs` 仅 rename/move）；`fsops.go` 原逻辑/返回值未改；`aitools.go`/`upload.go` 原逻辑未改；`git status` 未改 `internal/pipeline`/`internal/events`/前端/路由/`go.mod`/旧迁移 | 通过 |

### 5. 行为等价与安全

- **metadata 不参与路径解析/授权**：所有磁盘读写仍走既有 `resolveUserPathSafe`/`userRoot`/`fsWriteUnder`/`fsops`；`workspace.Service.RecordWrite` 仅用 `RootAbs+rel` 读取 `size/sha256`，不改文件/响应。
- **路径安全**：`NormalizeFilePath` 先按段拒绝 `.`/`..`、控制字符、盘符、反斜杠；`NormalizeWorkspaceRoot` 拒 procdata/隐藏；`MoveArtifact`/`DeleteArtifact` 用参数化 `length()/substr()` 二进制前缀，无 LIKE/注入；`RenameTaskFileRefs` Go 字符串精确/边界匹配，无 SQL 拼接。
- **owner 隔离**：工作区列表/产物列表/路径匹配/移动/删除/任务文件均带 `(org_id,user_id)` 条件；Service `GetWorkspace` 额外校验归属；SQLite DSN 单连接 `_foreign_keys=on`（`db.go:148-152`）。
- **安全注意（NON-BLOCKING）**：`RecordWrite` `os.Lstat(abs)` 后 `os.Open(abs)` 未在服务内做 realpath 根内复验（默认 `AllowSymlink=false` 下上游 `fsWriteUnder`/`resolveUserPathSafe` 已做逐级/真实路径校验，`AllowSymlink=true` 为用户显式放开；metadata 仅计算 hash）；详见 N-04。

---

## 测试证据 / 命令记录

### 独立复跑（只读，测试临时目录由测试清理）

| # | 命令 | 结果 |
|---|---|---|
| 1 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/workspace ./internal/db ./internal/server/ ./internal/events ./internal/config/... ./internal/pipeline/... ./cmd/workbench -count=1` | PASS：workspace 0.006s、db 5.674s、server 29.007s、events 0.007s、config 0.011s、pipeline 1.215s、cmd/workbench 0.209s |
| 2 | `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/workspace ./internal/db ./internal/server -run 'TestWorkspace\|TestArtifact\|TestMoveArtifact\|TestRenameTask\|TestEnsure\|TestRecordWrite\|TestServiceMove' -count=1` | PASS：workspace 1.025s、db 1.434s、server 6.655s |
| 3 | `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...` | PASS（`BUILD_OK`） |
| 4 | `CGO_ENABLED=1 go vet -tags sqlite_fts5 ./...` | PASS（`VET_OK`） |
| 5 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/db -run 'TestMigrationSchemaDigest\|TestOpenE2EFreshBootstrap\|TestMigrationsBaselineSchema' -count=1 -v` | PASS（digest/baseline 定向验证通过；测试报告 #1 已覆盖全量 E2E/db） |
| — | 未复跑：临时二进制启动烟测（`DEL-142` #5） | 未由 Reviewer 独立复跑；仅记录报告声称 `/` 200、`/api/userinfo` 401、表存在、schema version=33；不伪造结果 |

### T1~T10 兑现与覆盖核对

| ID | 实际测试/核对结论 | 证据/缺口 |
|---|---|---|
| T1 | **基本兑现** | `db/workspace_artifacts_test.go:14-37` 表/索引检查（`idx_workspaces_default`/`idx_artifacts_owner_path`/`idx_artifacts_execution`）、独立库执行 down 删表；`migration_baseline_test.go:16-38` 新表/列；复跑 PASS。 |
| T2 | **主路径兑现，cascade 断言缺失** | `db/workspace_artifacts_test.go:39-103` 覆盖默认唯一/重名/Get/List/Upsert 版本/空 sha/路径查询/DeleteWorkspace 不存在；`:105-155` 覆盖大小写敏感目录前缀、跨工作区重绑、冲突、DeleteArtifact 前缀。**缺口**：删除的是 `ws-proj`，但唯一 artifact 在 `ws-default`（`:68,100`），没有向 `ws-proj` 插入 artifact 并断言级联删除；`TEST_REPORT:27`“级联删 artifact 元数据”未由该断言证明。另 duplicate root_path 冲突未单独测。 |
| T3 | **基本兑现** | `workspace_test.go:10-66` 路径/工作区根/排除/前缀边界；`service_test.go:208-235` disabled/nil 各方法；`TestRecordWrite...:354-363` 非法/排除/非普通跳过。**小缺口**：禁用时未用计数 Store 断言零 DB 调用；`service_test.go` 对控制字符/盘符覆盖在 `workspace_test.go`，可接受。 |
| T4 | **主路径兑现，部分关键断言缺失** | `service_test.go:237-290` 默认懒创建/冲突重读模拟（conflictStore）、CreateWorkspace 拒空/控件/隐藏/is_default=false/冲突、GetWorkspace owner；`:311-383` sha/size/version、同内容不增、变化+1、默认/自定义最长前缀；`:385-432` Move/Delete/RenameTaskRefs/ListByTask 去重/非法/空；`:434-440` MovePath 先建默认。**缺口**：无 `RecordWrite` 读文件失败（sha=""/version 不增）测试（`service.go:110-118` 实现存在但未被测）；`EnsureDefaultWorkspace` 冲突使用顺序 `conflictStore` 而非真正并发 goroutine（V4 T4 标 `-race`）；`DeleteWorkspace` 不删磁盘文件未用真实文件断言；`MovePath`/`DeletePath` 目录前缀在 Service 层仅经 DB 测试间接覆盖。 |
| T5 | **主路径兑现，chat 真实路径未测** | `server/workspace_artifacts_test.go:86-142` pipeline `tool/write_file` 验证路径/大小/sha/version/`produced_by=api`/execution/step；`:122-138` 同内容/变化 version；`:154-236` upload（`produced_by=upload`）/rename/move/目录 move/delete 元数据与磁盘行为；`:238-261` `produced_by=chat` 但**手工构建 `runCtx` 直接调用 `execWriteFile`**，未调 `handleAIChat`/stub 网关，也未验证 `aichat.go:88-89` 的实际接线；`:141` procdata 断言查询从未写入的 `workbench/jobs/x.json`，本身不构成排除验证（真正的排除在 `workspace_test.go:49-58`/`service_test.go:358-363`）。未覆盖 pet/tool/job `produced_by`。 |
| T6 | **基本兑现** | `server/workspace_artifacts_test.go:154-202` 建任务 `files:["/a.md"]`、ListByTask、rename 后 `/b.md`、move 后 `/notes/b.md`、revision 递增；`:204-236` 目录 move 更新嵌套 artifact、delete 后 ListByTask 空且文件删除；`db/workspace_artifacts_test.go:157-200` 覆盖精确/目录前缀、前导 `/` 风格、非法 JSON 跳过、TaskFiles；`service_test.go:385-432` 去重/非法/空。**小缺口**：server 测试目录 move 未同时建引用目录内文件的任务以在 server 层断言 `tasks.files` 目录前缀替换（DB 层已测）。 |
| T7 | **部分兑现** | `server/workspace_artifacts_test.go:263-308`：`srvOff.workspaces==nil`、pipeline `write_file` 后磁盘成功且 `workspaces`/`artifacts` 表 0 行；failing Store 仅测 pipeline `write_file` 仍成功；`&Server{}` helpers 不 panic。**缺口**：未测禁用/failing Store 下的 upload/rename/move/delete 成功与零写入/失败隔离，也未测禁用时 `tasks.files`/`users.revision` 不变（`TEST_REPORT:29` 的覆盖描述强于实际）。 |
| T8 | **兑现** | 全量 `./internal/db`（含 `TestMigrationSchemaDigest_*`、`TestOpenE2EFreshBootstrap`、`TestMigrationsBaselineSchema`）与 `./internal/server` 复跑 PASS；未跳过；摘要常量与 `e2e_bootstrap.go` 一致。 |
| T9 | **兑现（Reviewer 独立复跑）** | 命令 1~4 均 PASS，耗时见上表；与 `TEST_REPORT:19-22` 结果一致。 |
| T10 | **未独立复现** | `DEL-142:23` 记载临时二进制端口 18083 烟测通过；Reviewer 未重新启动二进制，故仅作为报告证据记录，不背书独立验证。 |

---

## 范围核对

- **符合 V4 §6 文件边界**：新增文件为 `internal/db/migrations/000033_workspace_artifacts.{up,down}.sql`、`internal/db/workspace_artifacts.go`、`internal/db/workspace_artifacts_test.go`、`internal/workspace/{workspace.go,service.go,workspace_test.go,service_test.go}`、`internal/server/workspace_artifacts.go`、`internal/server/workspace_artifacts_test.go`；修改为 `internal/config/{config.go,config_test.go}`、`config.yaml`、`internal/db/{e2e_schema_digest.go,e2e_bootstrap.go,e2e_schema_digest_test.go,migration_baseline_test.go}`、`internal/server/{server.go,app.go,execution_shadow.go,pipeline.go,aichat.go,aitools.go,upload.go,fsops.go}`、`CHANGELOG.md` 及治理文件；`git status --short` 未见其他源码/前端/`go.mod`/`internal/pipeline`/`internal/events`/旧迁移改动。
- **未改旧表/路由/前端/依赖**：diff 无旧表 DDL、无路由注册变更、无前端文件、无 `go.mod`；`server.go` 仅新增字段，`app.go` 仅新增装配分支；`aichat.go`/`pipeline.go`/`execution_shadow.go`/`aitools.go`/`upload.go`/`fsops.go` 仅增加钩子/context helper，不改变原响应/文件操作逻辑。
- **配置与 CHANGELOG**：`config.yaml:147-149` 与 `config.go` 新增 `workspace_artifacts.enabled` 默认 true；`CHANGELOG.md` 已补 `[Unreleased]` 条目。
- **治理观察（NON-BLOCKING）**：`MANIFEST.md` V6 第 33 行仍有重复的 `DEL-138`（`NOT_CREATED`）旧行，且 `DEL-136` 仍标 `SUBMITTED` 而设计 V4 已被 `DEL-140` 批准；`DESIGN_WORKSPACE_ARTIFACT.md` 首屏 `:6-7`/`:21` 仍残留“待用户批准/实施未授权/等待第 2 轮”旧状态文字。不影响代码，但建议 Maintainer 按治理流程清理。

---

## 发现清单

### BLOCKING

- **无**。未发现导致迁移/数据正确性/安全/兼容性失败或原行为回归的缺陷；核心命令、`-race`、构建与 `go vet` 均通过。

### NON-BLOCKING

#### N-01 — 测试证据与 `TEST_REPORT` 覆盖声明不完全一致，验收前建议补强

- **证据**：
  - `internal/db/workspace_artifacts_test.go:68,100-102`：`DeleteWorkspace("ws-proj")` 时唯一的 artifact 在 `ws-default`，未验证 `artifacts` 级联删除；`TEST_REPORT_WORKSPACE_ARTIFACT.md:27` 声明覆盖级联。
  - `internal/server/workspace_artifacts_test.go:238-261`：`TestWorkspaceArtifactChatProducedBy` 手工构造 `runCtx := withExecutionSource(withExecutionRecorder(...), SourceChat,...)` 后直接调用 `execWriteFile`，未调用 `handleAIChat`/stub 网关；若 `internal/server/aichat.go:88-89` 的接线缺失，该测试仍可通过；`TEST_REPORT:29` 声称覆盖 chat produced_by 但未证明实际 chat 路径。
  - `internal/server/workspace_artifacts_test.go:263-308`：T7 禁用分支只跑 pipeline `write_file` 并检查表计数，未跑 upload/rename/move/delete，也未断禁用时 `tasks.files`/`users.revision` 不变；failing Store 分支也只跑 pipeline `write_file`；`TEST_REPORT:29` 声明覆盖“禁用零写入、failing Store 仍成功”偏宽。
  - `internal/workspace/service_test.go:311-383` 没有 `RecordWrite` 文件读失败（应记录 `sha=""` 不增版本）用例（V4 T4 明确）；`TestEnsureDefaultWorkspaceAndCreateWorkspace:253-263` 使用顺序 `conflictStore` 模拟冲突重读，没有真正并发 goroutine（V4 T4 标 `-race`）；race 命令的 `-run` 规则也未包含 `TestNormalize*`/`TestExcludedArtifactPath`/`TestMatchWorkspaceRoot`/`TestServiceDisabledAndNilSafe`/`TestMovePathEnsuresDefaultWorkspace`（全量非 race 已跑过）。
  - `internal/server/workspace_artifacts_test.go:140-141` 断言 `workbench/jobs/x.json` 计数为 0，但测试从未写入该路径，属空断言；procdata 排除实际由 `workspace_test.go:49-58`/`service_test.go:358-363` 覆盖。
  - `internal/server/workspace_artifacts_test.go:204-216` 目录 move 测了嵌套 artifact，但未在 server 层同时建引用目录内文件的任务并断言 `tasks.files` 目录前缀替换（DB 层 `workspace_artifacts_test.go:176-184` 已覆盖）。
- **影响**：当前实现静态核对正确，但若未来回归破坏级联、chat source 接线或 upload/rename/delete 的禁用隔离，现有测试集可能无法发现；验收证据不足以逐项证明 V4 T2/T4/T5/T7 的所有断言。
- **建议**：验收前补齐上述用例/断言（尤其级联删除真实插入 ws-proj artifact 并断言删除；增加真实 `handleAIChat` + stub gateway 写文件或至少验证 `aichat.go` source 接线；对 disabled/failing Store 覆盖 upload/rename/move/delete 并断言 `tasks.files`/`users.revision` 不变；Service 增加读失败 sha="" 与真正并发 `EnsureDefaultWorkspace` 测试；移除或修正空 procdata 断言）。

#### N-02 — `workspaceRecordToolWrite` 的 `produced_by` 在无 execution/无 source 边界偏离设计语义

- **证据**：`internal/server/workspace_artifacts.go:40-48`：
  ```go
  execID := executionIDFromContext(runCtx)
  producedBy := "unknown"
  if execID != "" {
      if src, _ := executionSourceFromContext(runCtx); src != "" {
          producedBy = src
      }
  }
  ```
  V4 §5.2 `:230,237` 要求 `ProducedBy` 取 `executionSourceFromContext` 的 source，无 source 时 `unknown`。实现只有在 `execID != ""` 时才读 source：当 `execution_log.enabled=false`（受支持配置）而 `workspace_artifacts.enabled=true` 时，`aichat.go:88-89` 已写入 `chat/pet` source，但 `execID` 为空，artifact 记录为 `produced_by=unknown`；当有 execution 但 source context 缺失时，`executionSourceFromContext`（`execution_shadow.go:61-68`）缺省返回 `"api"`，`src != ""` 为真，于是记录为 `api` 而不是 `unknown`。
- **影响**：影子元数据 `produced_by` 在边界配置/上下文缺失时可能不准确；不影响文件操作，但影响来源统计与测试预期；T5 未测 `execution_log` 关闭、无 source、pet/tool/job 情形。
- **建议**：在 server helper 用 presence 判定实现独立推导（例如检查 `executionSourceCtxKey` 值；有 source 用 source，无 source 用 `unknown`；决定无 execution 是否保留 source），并增加对应单测（含 `execution_log.enabled=false`、pet/tool/job）；若设计意图是“无 execution 即 unknown”，在 V4/README 明确并补测试。

#### N-03 — Service 细节与 V4 语义的小偏差（不阻断主流程）

- **证据**：
  - `internal/workspace/service.go:106` 用 `os.Lstat`，V4 §4.2 `:185` 写 `os.Stat`；行为差异为最终符号链接被跳过记录（更保守，且 `AllowSymlink=false` 默认策略下安全），但文档/测试未说明；`RecordWrite` 对 stat 失败/非 regular 直接 `return nil`（`:107-109`），V4 `:183` 要求 `stat 失败 → 跳过（warn）`，实际无日志；`ListByTask` 对非法文件条目 `continue`（`:277-281`），V4 `:201` 写“跳过并 warn”，实际无日志。
  - `internal/workspace/service.go:198` 用 `len(name) > 128` 按字节而非字符计数，V4 `:203` 写“≤128 字符”，中文长名称边界不同。
  - `internal/server/upload.go:107-110` 元数据路径用原始 `relPath` 拼 `strings.TrimSuffix(relPath,"/")+"/"+name`；`resolveUserPathSafe`（`:72`）允许含 `.`/`..`/重复斜杠的目录并被 `safeJoin` 清理，但 `NormalizeFilePath` 会在 `RecordWrite` 拒绝 `.`/`..`，此边界请求文件会成功上传而 artifact 漏记。可改用 `resolveUserPathSafe` 返回的 `cleanRel`（当前 `_` 丢弃）拼路径。
- **影响**：主流程（正常清理路径、默认配置）行为正确；仅异常路径、日志可观测性、中文长度边界存在差异。
- **建议**：按 V4 文案补齐 warn 与 `Stat`/`Lstat` 说明；名称长度按 rune 或明确文档；upload 使用 `cleanRel`；补相应边界测试。

#### N-04 — `RecordWrite` 的 hash 读取未在 Service 内二次验证 realpath 位于 `RootAbs` 下（安全硬化建议）

- **证据**：`internal/workspace/service.go:105-118` 仅对 `filepath.Join(obs.RootAbs, FromSlash(rel))` 做 `Lstat` 后 `Open`/`io.Copy`，未 `EvalSymlinks`/检查真实路径前缀。默认 `AllowSymlink=false` 时上游 `fsWriteUnder` 的 `ensureDirUnder`（`fsx.go`/`pathfs.go:194-246`）和 `resolveUserPathSafe` 已阻止中间目录链接逃逸，且 `Lstat` 会跳过最终符号链接；但 `AllowSymlink=true` 或直接调用 `Service.RecordWrite` 时可经中间目录链接读取用户根外文件计算 hash（只存 hash/size，不返回内容，但仍是一次越界读）。`RecordWrite` 的 `RootAbs` 被明确标为“仅 hash/size 不用于授权”，因此该防线依赖调用方。
- **影响**：正常默认配置下无越权；属于防御纵深/假设性边界风险，非本轮阻断。
- **建议**：在 `RecordWrite` 内对 `abs` 做 `EvalSymlinks`（或 `filepath.Rel` 前缀）确认仍在 `RootAbs` 真实路径下后再读；或明确在接口注释/T3 测试中声明依赖上游沙箱并在 `AllowSymlink=true` 下评估；同时补签名的 symlink/路径测试。

#### N-05 — DB 细节与治理/报告一致性（非阻断）

- **证据**：
  - `internal/db/workspace_artifacts.go:434-445` `RenameTaskFileRefs` 只 `strings.TrimPrefix(raw,"/")` 一次，不清理多前导 `/` / `./` / `//`；真实前端路径为单前导 `/`（`FilePickerModal.vue:75-79`），Service 已归一 old/new，主流程正常；可补规范化或注释边界。`RenameTaskFileRefs` 更新 `users.revision` 不更新 `users.updated_at`（区别于 `UpdateTask` `tasks.go:247`），不影响现有 revision 轮询但可作为一致性说明。
  - `internal/db/workspace_artifacts.go:248-259` `ListArtifactsByPaths` 为每个 path 建 `?` 占位符；任务引用文件极多时可能触 SQLite 变量上限（假设性风险，常规任务规模无影响）。
  - `MANIFEST.md` V6 第 33 行重复 `DEL-138` 行且未登记 `DEL-143`；`DESIGN_WORKSPACE_ARTIFACT.md` 首屏 `:6-7`/`:21` 仍写实施未授权/等待第 2 轮（文档治理滞后，非实现缺陷）。
- **建议**：按需补充多斜杠/大任务边界说明与测试；维护者更新 Manifest/设计状态文字。

---

## 核对通过项汇总（源码证据）

1. **迁移/摘要**：`000033_workspace_artifacts.up.sql:3-39`/`down.sql:2-3` 与 V4 §3 一致；`e2e_schema_digest.go:16-21,71`（66/33/32055/三 SHA/000033 1590）、`e2e_bootstrap.go:29-30,66`（FinalVersion 33/同名 SHA/000033）、`migration_baseline_test.go:19,37` 全部一致；独立定向测试与全量 `./internal/db` PASS。
2. **`internal/workspace`**：`workspace.go:81-152` 规范化/排除/前缀边界；`service.go:36-65` 禁用/默认工作区冲突重读；`:90-137` `RecordWrite`；`:139-190` Move/Delete/RenameTaskRefs；`:192-222` CreateWorkspace；`:224-289` 读取/ListByTask；与 V4 §4 一致（细节偏差见 N-02/N-03）。
3. **`internal/db/workspace_artifacts.go`**：`:16-19` 编译断言；`:45-119` 工作区 Store；`:139-218` Upsert 事务/版本/sha/重试；`:220-274` 列表 owner 过滤与排序；`:278-381` `length()/substr()` Move/Delete/跨工作区/冲突回滚；`:384-393` TaskFiles；`:397-476` RenameTaskFileRefs 事务/前导 `/`/非法 JSON/`bumpUserRevision`（`internal/db/tasks.go:181-192` 已核对存在，`users.go` 无该函数；`GetRevision` `tasks.go:195-199`）。
4. **Server**：`internal/server/app.go:92-94` 按开关装配 `workspaces`；`server.go:43-44` 字段；`config.go:29,40-46,717-719`+`config.yaml:147-149`；`execution_shadow.go:16,49-67` step helper；`pipeline.go:379-380` exec 注入；`aichat.go:88-89,95-97` source/aiRunCtx；`aitools.go:2249-2250`、`upload.go:107-110`、`fsops.go:175,227-228,297-298` hook；`workspace_artifacts.go:16-106` helper 全部 nil-safe/3s/ warn。
5. **边界/安全**：SQL 全部参数化且 owner 过滤；`db.go:148-152` 单连接 + `_foreign_keys=on`；`NormalizeFilePath` 先段拒绝；`NormalizeWorkspaceRoot` 拒 procdata/隐藏；不以 metadata 做路径授权；默认 `AllowSymlink=false` 下既有 `fsWriteUnder`/`resolveUserPathSafe` 保持沙箱；无旧表/路由/前端/`internal/pipeline`/`internal/events`/`go.mod` 改动。

---

## 结论与验收建议

- **整体结论**：**CONDITIONAL PASS**（**0 个 BLOCKING**；N-01~N-05 为 NON-BLOCKING 条件/建议）。
  - 实现代码与设计 V4 的核心迁移、Service、Store、Server 接线、任务引用同步与行为等价要求一致；独立复跑全量测试、`-race`、`go build`、`go vet` 及 schema 摘要/迁移基线测试均 PASS。
  - 主要不足是测试证据覆盖与 `DEL-142` 文字声明有差距（N-01），以及 `produced_by` 边界、Service 小偏差、`RecordWrite` realpath 硬化与 DB/报告细节（N-02~N-05）；未发现应阻断实现验收的功能/迁移/安全/兼容缺陷。
- **是否可进入用户验收**：**可进入，但建议附带条件**——在最终验收前要求实施者补齐 N-01 所列测试断言/用例（尤其 T2 级联、T5 真实 `handleAIChat` 路径/禁用/failing Store 的 upload/rename/delete 隔离、T4 `sha=""` 与真正并发 `EnsureDefaultWorkspace`），并视需要处理 N-02/N-03/N-04；这些属于非阻断补强，不影响当前实现主体可接受性。**本审查结论不代表用户批准、验收或实施授权**。
- **声明**：本次仅静态审查与只读命令/测试复跑，未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件 `IMPLEMENTATION_REVIEW_WORKSPACE_ARTIFACT.md`。未独立复跑 T10 启动烟测；`git status` 中的 `.project-execution` 治理改动非本 Reviewer 修改。
