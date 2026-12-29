# 决策记录：P3-2 设计批准与实施/测试授权

## 首屏摘要（面向人）

- **一句话结论**：用户对「是否批准设计 V1.1 并授权实施与测试」答复「批准」，据此批准 `DEL-270` V1.1，并授权按设计实施与测试；不含 commit/push/deploy。
- **当前状态**：已记录（`DEC-20261229-021`）；按用户「一点一点来」偏好分两步实施：步骤 1 `internal/builder`，步骤 2 server 适配。
- **关键要点**：无迁移（E2E schema 保持 38）、无 HTTP/UI/依赖。

> 文档类型：`DECISION_RECORD`
> Deliverable ID：`DEL-272`
> Stage：`2026-12-29_ai-builder` / Task ID：`TASK-001`
> Decision ID：`DEC-20261229-021`
> 日期：2026-12-29

| 项 | 值 |
|---|---|
| 用户原文 | 「批准」（答复「是否批准设计 V1.1，并授权实施与测试」） |
| 设计批准 | `DEL-270` V1.1（审查依据 `DEL-271` CONDITIONAL PASS） |
| 运行模式 | `STRICT` |
| L2-PROD | 新增 `internal/builder/{builder,prompt}.go`、`internal/server/builder_adapter.go`；修改 `internal/server/{app,server}.go`、`CHANGELOG.md` |
| L2-TEST | 新增 `internal/builder/{builder,prompt}_test.go`、`internal/server/builder_adapter_test.go` |
| L2-TEST-EXEC | `go test -tags sqlite_fts5`、`-race`、`go build`、`go vet` |
| L2-DOC | 本阶段目录与 `STAGES.md` |
| 不授权 | 其他文件/包、迁移、`go.mod`、Commit/Push/部署 |
