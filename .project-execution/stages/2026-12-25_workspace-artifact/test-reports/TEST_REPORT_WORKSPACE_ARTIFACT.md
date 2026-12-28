# Workspace/Artifact 元数据（P0-S3）测试报告

## 首屏摘要（面向人）

- **一句话结论**：S3 相关全量测试、`-race`、构建、`go vet` 与临时二进制启动烟测均通过；E2E 既有测试与 schema 摘要校验在 `./internal/db`/`./internal/server` 全量中无条件执行通过。
- **当前状态**：测试完成；未 commit/push/deploy。
- **关键要点**：覆盖迁移/表/索引/down、Store 版本/前缀 Move/Delete/跨工作区重绑/冲突、任务引用同步与 revision、Service 规范化/排除/禁用/nil-safe、pipeline `write_file` 埋点（execution/step/source）、chat produced_by、上传/rename/move/delete 埋点、目录前缀 move、开关关闭零写入与 failing Store 隔离、E2E schema。
- **未决问题 / 风险**：未执行真实浏览器端到端（S3 无前端变化）。

> 文档类型：`TEST_REPORT`
> Deliverable ID：`DEL-142`
> Stage：`2026-12-25_workspace-artifact` / Task ID：`TASK-001`
> 日期：2026-12-25

## 执行记录

| # | 命令 | 结果 |
|---|---|---|
| 1 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/workspace ./internal/db ./internal/server/ ./internal/events ./internal/config/... ./internal/pipeline/... ./cmd/workbench -count=1` | PASS：workspace 0.011s、db 5.840s、server 28.601s、events 0.021s、config 0.012s、pipeline 1.217s、cmd/workbench 0.287s |
| 2 | `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/workspace ./internal/db ./internal/server -run 'TestWorkspace|TestArtifact|TestMoveArtifact|TestRenameTask|TestEnsure|TestRecordWrite|TestServiceMove' -count=1` | PASS：workspace 1.026s、db 1.426s、server 6.634s |
| 3 | `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...` | PASS |
| 4 | `CGO_ENABLED=1 go vet -tags sqlite_fts5 ./...` | PASS |
| 5 | 临时二进制启动烟测（port 18083，临时 DB） | `/` 200；`/api/userinfo` 401；表 `workspaces`/`artifacts` 存在；`schema_migrations` 最新 version=33；随后停止并清理 |

## 覆盖说明

- T1/T2：`internal/db/workspace_artifacts_test.go`（迁移/索引/down；默认唯一、重名/root 冲突、List 排序、Upsert 版本规则含 sha=""、Move 前缀大小写敏感/跨工作区重绑/冲突回滚、Delete 前缀、`RenameTaskFileRefs` 精确/前缀/前导 `/` 保留/非法 JSON 跳过、`TaskFiles`）。
- T3/T4：`internal/workspace/{workspace,service}_test.go`（规范化拒绝 `..`/控制字符/盘符/空；`NormalizeWorkspaceRoot` 空默认与 procdata/隐藏拒绝；排除规则；工作区最长前缀；`EnsureDefaultWorkspace` 懒创建/冲突重读；`CreateWorkspace` 拒绝空 root、`is_default=false`、冲突；RecordWrite sha/size/version；禁用/nil；Move/Delete/RenameTaskRefs；ListByTask 去重/非法跳过/空）。
- T5/T6/T7：`internal/server/workspace_artifacts_test.go`（pipeline write_file 产 artifact 关联 execution/step/source、version 递增；chat produced_by=chat 与 execution 关联；上传；rename/move 同步 artifact 与 `tasks.files`、`users.revision` 递增；目录 move 更新嵌套 artifact；delete 清元数据且磁盘删除行为不变；任务关联 ListByTask；禁用零写入、failing Store 仍成功、`&Server{}` nil-safe）。
- T8：E2E schema 摘要与 `TestE2E*` 在 #1 全量通过；未跳过。
- 未覆盖：真实浏览器/文件树 UI（S3 无前端变更）；存量文件回填；`run_code` 等其他写路径。

## 实施审查 N-01 补强后复测

| 命令 | 结果 |
|---|---|
| `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/workspace ./internal/db ./internal/server/ ./internal/events ./internal/config/... ./internal/pipeline/... ./cmd/workbench -count=1` | PASS：workspace 0.007s、db 5.864s、server 28.776s、events 0.006s、config 0.009s、pipeline 1.215s、cmd/workbench 0.238s |
| `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/workspace ./internal/db ./internal/server -run 'TestWorkspace|TestArtifact|TestMoveArtifact|TestRenameTask|TestEnsure|TestRecordWrite|TestServiceMove' -count=1` | PASS：workspace 1.030s、db 1.500s、server 6.668s |
| `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...` / `go vet -tags sqlite_fts5 ./...` | PASS |

- 新增覆盖：符号链接越界跳过、删除工作区级联删 artifacts、真实 DB 并发 `EnsureDefaultWorkspace`、禁用与 failing Store 下 upload/rename/delete 隔离（tasks.files 与 users.revision 不变）。
