# Core 骨架（P0-S1）测试报告

## 首屏摘要（面向人）

- **一句话结论**：S1 相关 Go 单测、全量相关回归、`-race`、构建、`go vet` 与临时二进制启动烟测均通过。
- **当前状态**：测试执行完成；未 commit/push/deploy。
- **关键要点**：新增 `internal/core` 单测与 `internal/server`/`cmd/workbench` 测试；E2E 既有 `e2e_*` 测试在 `./internal/server` 全量运行中无条件执行通过；启动烟测 `/` 200、`/api/userinfo` 401。
- **未决问题 / 风险**：未验证真实浏览器/外部 E2E harness 完整链路（S1 只要求既有 Go E2E 测试通过）。

> 文档类型：`TEST_REPORT`
> Deliverable ID：`DEL-112`
> Stage：`2026-12-25_core-foundation` / Task ID：`TASK-001`
> 日期：2026-12-25

## 执行记录

| # | 命令 | 结果 |
|---|---|---|
| 1 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/core ./internal/server/ ./internal/config/... ./internal/db/... ./internal/pipeline/... ./cmd/workbench -count=1` | PASS：core 0.016s、server 26.244s、config 0.016s、db 5.117s、pipeline 1.215s、cmd/workbench 0.226s |
| 2 | `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/core ./internal/server -run 'TestApp|TestModule|TestSort|TestProvides|TestValidate|TestNewFromApp|TestE2E|TestRegister' -count=1` | PASS：core 1.038s、server 4.312s |
| 3 | `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...` | PASS |
| 4 | `CGO_ENABLED=1 go vet -tags sqlite_fts5 ./...` | PASS |
| 5 | 临时二进制启动烟测（`/tmp/workbench-s1 -config /tmp/wbs1/config.yaml`，port 18081，临时 DB） | `/` 200；`/api/userinfo` 401；随后停止并清理临时文件 |

## 覆盖说明

- T1~T6：`internal/core/{app,module,config}_test.go` 覆盖服务注册/类型辅助、状态机、分层排序 `A,C,D,B`、缺依赖/环/重复提供、`Provides` 缺失与未声明 `Provide`、启动失败清理与幂等 `Close`、并发 `Close` 单飞、`Close` during `Starting`、validator 顺序/缓存/失效、`ModuleError` 错误链与原文本。
- T7：`internal/server/app_test.go` 覆盖 `NewFromApp` legacy、缺服务、`Provide("server")` 重复、`AfterInit` 失败不注册、非法 `InitState`、`create server:` 错误前缀、`AssembleOnly=true + InitState=OPEN` 不启动 scheduler/不写业务数据。
- T8：`cmd/workbench/run_test.go` 覆盖 `runWith` 非 E2E 启动、配置非法在 DB 创建前失败、`serve` 错误 `server run:` 包装、`load config:` 包装、E2E 监听前复验注入变量调用且 `serve` 不启动。
- E2E 既有测试：`./internal/server` 全量包含 `TestE2E*`，通过（见 #1）。
- 未覆盖：真实端口监听与浏览器手工验证（由 fake serve 替代）；完整外部 E2E harness 流程。

## 实施审查 I-01 整改后复测

| 命令 | 结果 |
|---|---|
| `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/core -count=1` | PASS（含 Start 失败后并发/重复 Close 不阻塞回归用例） |
| `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/core -count=1` | PASS |
