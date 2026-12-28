# Workspace/Artifact 元数据（P0-S3）实施报告

## 首屏摘要（面向人）

- **一句话结论**：按 `DEL-136` V4 完成迁移 `000033`、`internal/workspace`、`*db.DB` Store/TaskFiles 实现、配置 `workspace_artifacts.enabled` 与 Server 影子埋点（write_file/upload/rename/move/delete，含任务引用同步）；文件系统/HTTP/旧表语义保持不变。
- **当前状态**：实施与测试完成，待独立实施审查；未 commit/push/deploy。
- **关键要点**：
  1. 新迁移 `000033_workspace_artifacts.{up,down}.sql`（`workspaces`/`artifacts` + 索引）与 E2E schema 摘要重算（Entries 66、UpFiles 33、Bytes 32055、SHA=`14de0527...c9137`、Manifest=`ea66a914...0908`、Confusable=`2eae2a3a...735c`、FinalVersion=33）；
  2. `internal/workspace`：`NormalizeFilePath`/`NormalizeWorkspaceRoot`、`Service`（禁用/nil-safe、默认工作区懒创建、最长 root 前缀工作区选择、procdata/隐藏路径排除、sha256 流式计算、version 变化递增、任务关联派生、`RenameTaskRefs` 唯一出口）；
  3. `internal/db/workspace_artifacts.go`：Store 实现（Upsert 版本规则、`length()/substr()` 大小写敏感前缀 Move/Delete、跨工作区重绑与冲突回滚、`RenameTaskFileRefs` 同步 `tasks.files` + `bumpUserRevision`）；
  4. Server：`Server.workspaces` 经 `newWithDeps` 按开关构造；`execution_shadow.go` 增加 `withExecutionStep`/`executionStepIDFromContext`；`aichat.go` 补 `withExecutionSource`；`pipeline.go` exec 注入 stepCtx；`aitools.go`/`upload.go`/`fsops.go` 埋点（全部 best-effort warn，不改原响应/磁盘结果）；新增 `internal/server/workspace_artifacts.go` helper；
  5. 测试：`internal/workspace/{workspace,service}_test.go`、`internal/db/workspace_artifacts_test.go`、`internal/server/workspace_artifacts_test.go`、config 用例；CHANGELOG 已补。
- **未决问题 / 风险**：`RecordWrite` 读文件失败仍记录 `sha=""`（不增版本）；目录/隐藏排除按设计；存量文件无回填；未覆盖 `run_code` 等路径。

> 文档类型：`IMPLEMENTATION_REPORT`
> Deliverable ID：`DEL-141`
> Stage：`2026-12-25_workspace-artifact` / Task ID：`TASK-001`
> 日期：2026-12-25

## 实施审查 N-01~N-05 补强（0 阻断，自查）

- `internal/workspace/service.go`：`RecordWrite` 增加 `EvalSymlinks` realpath 根内复验（防中间目录符号链接逃逸，越界/解析失败跳过，仅索引读取）；`ListByTask` 非法路径条目现在 `slog.Warn` 后跳过。
- `internal/server/execution_shadow.go`/`workspace_artifacts.go`：新增 `executionSourceValueFromContext`；`workspaceRecordToolWrite` 仅在 ctx 真实写入 source 时采用（无 source 记 `unknown`，不再误用默认 `api`）。
- 新增测试：`TestRecordWriteSkipsSymlinkEscape`、`TestDeleteWorkspaceCascadesArtifacts`、`TestEnsureDefaultWorkspaceConcurrentWithRealDB`（8 goroutine 收敛唯一默认工作区）、禁用/failing Store 下 upload/rename/delete 成功且 `tasks.files`/`users.revision` 不变。
- 复测：全量相关测试、`-race`、`go build`、`go vet` 全部 PASS。
