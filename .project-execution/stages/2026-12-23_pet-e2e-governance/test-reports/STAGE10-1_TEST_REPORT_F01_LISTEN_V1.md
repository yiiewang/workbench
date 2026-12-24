# STAGE10-1 验证报告：F-01 IPv6 监听地址修复

> 文档类型：`TEST_REPORT`
> 日期：2026-12-23
> Stage ID：`stage10-1`
> Task ID：`TASK-002`
> Deliverable ID：`DEL-017`（V1）
> 授权依据：`DEC-20261223-009`
> 执行者：Maintainer（核心会话内直接执行；非独立审查）

## 1. 环境与基线

| 项 | 值 |
|---|---|
| 工作目录 | `/data/workspace/workbench` |
| 分支 / HEAD | `main` / `92608f0a7022cbcf42a007358d3241fa03601e35` |
| 工作树 | 既有脏工作树 + 本次 F-01 整改（`cmd/workbench/main.go`、`cmd/workbench/main_test.go`、`CHANGELOG.md`） |
| Go | `go1.25.0 linux/amd64` |
| 约束 | 未修改授权外代码/测试/配置/遗留文档；未 Commit/Push/部署 |

## 2. 执行结果

| 编号 | 目标 | 实际命令 | 结果 | 关键证据 |
|---|---|---|---|---|
| F01-T1 | F-01 专项单测 + 配置回归 | `go test ./cmd/workbench/ ./internal/config/ -count=1 -v` | `PASS` | 退出码 0；`TestListenAddr`（empty_host/ipv4_loopback/ipv6_loopback）PASS；`TestListenAddrIPv6LoopbackBind` PASS；`internal/config` 用例全部 PASS；日志 `/tmp/wb-f01-targeted.log` |
| F01-T2 | 代码格式化检查 | `gofmt -l cmd/workbench/main.go cmd/workbench/main_test.go` | `PASS` | 无输出（退出码 0） |
| F01-T3 | Go 全量回归 | `go test -tags sqlite_fts5 ./... -count=1` | `PASS` | 退出码 0；11 个包 `ok`（含 `cmd/workbench` 0.029s、`internal/config` 0.018s、`internal/db` 5.072s、`internal/server` 23.962s 等），无 `FAIL`；日志 `/tmp/wb-f01-full.log` |
| F01-T4 | 构建验证 | `go build -tags sqlite_fts5 -o /tmp/wb-f01-verify ./cmd/workbench/` | `PASS` | 退出码 0；生成 37,988,952 字节二进制 |

## 3. 覆盖说明

- `TestListenAddr` 覆盖：空 host（保持 `:port`）、IPv4 loopback（`127.0.0.1:port`）、IPv6 loopback（`[::1]:port`）。
- `TestListenAddrIPv6LoopbackBind` 覆盖：使用 `listenAddr("::1", 0)` 实际 `net.Listen("tcp", ...)` 并在 `::1` 环境可用时校验绑定 IP 为 loopback；本次运行 **PASS（未跳过）**。
- 全量回归覆盖本次仅修改的监听地址拼接无其它包回归。

## 4. 未覆盖 / UNKNOWN

| 项 | 状态 | 说明 |
|---|---|---|
| Harness E2E 场景（Mode A/B、Chrome、AI stub） | `NOT RE-RUN` | 本次仅改监听地址拼接；由 F01-T1 直接覆盖；历史 E2E 结果见 `DEL-005` |
| F-02～F-07 及设计已披露偏差 | `NOT COVERED`（本次范围外） | 未修改、未测试，待用户另行决定 |
| 整改后独立复审/实施审查 | `NOT COMPLETED` | 当前仅 Maintainer 自实施与自验证；后续需用户另行授权 |

## 5. 结论

- F-01 整改在当前环境与工作树中通过专项测试、IPv6 loopback 实际绑定测试、Go 全量回归与构建验证；未发现本次修改引入的失败项。
- 本报告不代表独立审查、用户验收或允许 Commit/Push/部署。
