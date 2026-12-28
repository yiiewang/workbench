# Capability 首批 seam（P1-S4）测试报告

## 首屏摘要（面向人）

- **一句话结论**：S4 相关全量测试、新增 capability 测试、`-race`（新增用例与 S3 workspace 用例）、`go build`、`go vet`、临时二进制启动烟测均通过；无新迁移（schema 最新 33）。
- **当前状态**：测试完成；未 commit/push。
- **关键要点**：新增 `internal/capability/registry_test.go`、`internal/server/capability_providers_test.go`、config 用例；覆盖 Registry（重复/未知/非法/typed-nil/零值/并发）、FS 默认与 fake 替换/错误/零值 Server、MCP 默认配置校验（缺 name/url/重复）与 fake 替换/审批、Notify UserName 事件与 fake 注入、LLM `_thinking` 优先级/克隆/错误文案/fake 替换、Store 动态 disabled/fake 替换与字段、装配默认/懒构建/非法 provider 错误前缀。
- **未决问题 / 风险**：既有 `TestSendEmailCC*` 在 `-race` 下因 `captureNotify` 既有竞态失败（本次未改其代码，非 S4 引入；普通测试全部通过）；LLM 主 SSE/web 未迁移。

> 文档类型：`TEST_REPORT`
> Deliverable ID：`DEL-154`
> Stage：`2026-12-28_capability-seams` / Task ID：`TASK-001`
> 日期：2026-12-28

## 执行记录

| # | 命令 | 结果 |
|---|---|---|
| 1 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/capability ./internal/server ./internal/config/... ./internal/events/... ./internal/workspace ./internal/db/... ./internal/pipeline/... ./cmd/workbench -count=1` | PASS：capability 0.005s、server 33.325s、config 0.030s、events 0.021s、workspace 0.029s、db 7.610s、pipeline 1.219s、cmd 0.344s |
| 2 | `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/capability ./internal/server -run 'TestRegistry|TestFS|TestLocalFS|TestMCP|TestNotify|TestLLM|TestStore|TestCapabilityWiring|TestNewWithDeps|TestWorkspaceArtifact' -count=1` | PASS：capability 1.021s、server 12.321s |
| 3 | `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...` / `CGO_ENABLED=1 go vet -tags sqlite_fts5 ./...` | PASS |
| 4 | 临时二进制启动烟测（port 18084，临时 DB，含 capabilities 配置） | `/` 200；`/api/userinfo` 401；schema_migrations 最新 version=33；随后停止并清理 |
| 5 | 既有 `TestSendEmailCC`（-race） | FAIL：`captureNotify` 既有测试 helper 数据竞争（非 S4 引入） |
