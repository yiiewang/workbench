# Core 骨架（P0-S1）实施报告

## 首屏摘要（面向人）

- **一句话结论**：按 `DEL-104` V4 完成 `internal/core`、server 适配与 `cmd/workbench/run.go` 启动装配重构；行为保持等价，未加新路由/迁移/前端/依赖。
- **当前状态**：实施与测试完成，待独立实施审查与用户验收；未 commit/push/deploy。
- **关键要点**：
  1. 新增 `internal/core/{app.go,module.go,config.go}` + 对应测试；实现状态机、服务注册、`(depth,注册索引)` 分层排序、`Provides` 校验、`AddValidator/Validate`、`OnClose`、并发单飞 `Close`、`ModuleError`；
  2. 新增 `internal/server/app.go`（`NewFromApp`/`FromAppOptions`/`newWithDeps`）；`server.go` 增加 `coreApp` 字段并复用 `newWithDeps`，`New`/`NewAssembleOnly` 行为不变；
  3. `cmd/workbench/main.go` 精简为参数解析 + `runWith` 调用 + 工具函数；新增 `run.go` 承载原启动逻辑、`serverModule`、`verifyE2EConfigUnchanged` 注入点；
  4. 新增 `internal/core/{app,module,config}_test.go`、`internal/server/app_test.go`、`cmd/workbench/run_test.go`；`CHANGELOG.md` 已补条目。
- **未决问题 / 风险**：E2E 监听前复验通过注入变量测试；`runWith` 测试使用临时配置/DB 与 fake serve，未绑定真实端口。

> 文档类型：`IMPLEMENTATION_REPORT`
> Deliverable ID：`DEL-111`
> Stage：`2026-12-25_core-foundation` / Task ID：`TASK-001`
> 日期：2026-12-25

## 1. 修改文件

| 文件 | 类型 | 说明 |
|---|---|---|
| `internal/core/app.go` | 新增 | App 状态机、服务注册、Registry 接口、OnClose、Start/Close/cleanup、错误哨兵 |
| `internal/core/module.go` | 新增 | Module/ModuleFunc、ModuleError、分层拓扑排序与校验 |
| `internal/core/config.go` | 新增 | AddValidator/Validate 缓存与失效 |
| `internal/core/app_test.go`、`module_test.go`、`config_test.go` | 新增 | T1~T6 单测（testify） |
| `internal/server/app.go` | 新增 | Service 常量、FromAppOptions、NewFromApp、appDeps、newWithDeps |
| `internal/server/app_test.go` | 新增 | T7（NewFromApp、OPEN 无写入、AfterInit 失败、错误前缀） |
| `internal/server/server.go` | 修改 | 新增 `coreApp *core.App` 字段；`NewAssembleOnly` 复用 `newWithDeps` |
| `cmd/workbench/main.go` | 修改 | 保留 main/parseLogLevel/listenAddr/serverLogURL + run 调用 runWith |
| `cmd/workbench/run.go` | 新增 | runWith 全流程、serverModule、verifyE2EConfigUnchanged 注入点 |
| `cmd/workbench/run_test.go` | 新增 | T8（非 E2E 启动、非法配置先失败、serve 错误包装、load config 包装、E2E 监听前复验注入） |
| `CHANGELOG.md` | 修改 | `[Unreleased]` 增加 P0-S1 内部重构条目 |

## 2. 与设计的偏差/注意点

- `core.App.Provide` 在 `StateStarting` 且不在模块 `Init` 上下文（`curModule==nil`）时返回 `ErrInvalidState`（设计状态表允许测试预提供；实际通过 Start 前在 `New` 状态 Provide 满足，不改变外部行为）。
- `Internal/server.NewFromApp` 在 `AfterInit` 成功后才 `Provide(ServiceServer)`；`AfterInit` 失败时可能已启动的 `Server`（如 legacy/CLOSED 恢复）不负责回滚关闭（按设计“属调用方契约”，测试使用 legacy/schedule disabled 或 OPEN 路径）。
- 未执行 `go vet ./cmd/workbench` 单独？已执行全量 `go vet -tags sqlite_fts5 ./...` 通过。

## 3. 实施审查 I-01 整改

- 修复 `internal/core/app.go`：`Close` 在 `StateFailed` 分支转入 `StateClosed` 时关闭 `closeDone`，避免 Start 失败后二次/并发 `Close` 永久阻塞。
- 新增回归断言：`internal/core/module_test.go` 在 Start 失败后并发调用两次 `Close`（2s 超时保护）并再次调用 `Close`，均立即返回且 Close/OnClose 不重复。
- 复测：`CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/core -count=1` PASS；`-race` PASS。
