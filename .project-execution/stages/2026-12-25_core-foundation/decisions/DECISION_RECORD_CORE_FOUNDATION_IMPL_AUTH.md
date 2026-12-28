# 决策记录：Core 骨架（P0-S1）实施与测试授权

## 首屏摘要（面向人）

- **一句话结论**：用户明确“S1 实施与测试 授权”，授权按 `DEL-104` V4 实施 P0-S1（`internal/core`、`internal/server/app.go`、`server.go` 小改、`cmd/workbench/{main,run}.go`、测试、`CHANGELOG.md`）并执行测试/构建/启动烟测；不含 commit/push/部署。
- **当前状态**：已记录（`DEC-20261225-004`），实施与测试已完成，待独立实施审查与用户验收。
- **需要你做什么**：等待独立实施审查结果后验收；如需 commit/push/deploy 另行授权。
- **关键要点**：范围含新增文件、修改 `cmd/workbench/main.go`（拆 `run.go`）与 `internal/server/server.go`（`coreApp` 字段 + `newWithDeps` 抽取）；不新增 DB/HTTP/前端/依赖；测试含 `-race` 与 E2E 既有必跑。
- **未决问题 / 风险**：见实施/测试报告；E2E 既有测试在命令中无条件执行。

> 文档类型：`DECISION_RECORD`
> Deliverable ID：`DEL-110`
> Stage：`2026-12-25_core-foundation` / Task ID：`TASK-001`
> Decision ID：`DEC-20261225-004`
> 日期：2026-12-25
