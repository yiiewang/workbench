# STAGE10-1 实施报告：F-01 IPv6 监听地址修复

> 文档类型：`IMPLEMENTATION_REPORT`
> 日期：2026-12-23
> Stage ID：`stage10-1`
> Task ID：`TASK-002`
> Deliverable ID：`DEL-016`（V1）
> 授权依据：`DEC-20261223-009`（仅 F-01 整改）
> 设计基准：`DEL-010` V3 §3.1；审查依据：`DEL-013` F-01（MEDIUM）
> 执行者：Maintainer 兼任 Implementer（单实例会话；不构成独立实施/复审）

## 1. 修改清单

| 文件 | 变更 | 说明 |
|---|---|---|
| `cmd/workbench/main.go` | 修改 | 新增 `listenAddr(host string, port int) string`（第 45–48 行），统一用 `net.JoinHostPort(host, strconv.Itoa(port))` 拼接；E2E identity 上下文（第 165 行）与最终 `app.Run` 地址（第 195 行）均改用 `listenAddr`，消除 `fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)` 在 `server.host="::1"` 时生成非法地址 `::1:<port>` 的问题 |
| `cmd/workbench/main_test.go` | 新增 | 43 行；`TestListenAddr` 表驱动校验空 host → `:8080`、`127.0.0.1:18080`、`::1` → `[::1]:18080`；`TestListenAddrIPv6LoopbackBind` 用 `net.Listen("tcp", listenAddr("::1", 0))` 实测 IPv6 loopback 绑定并校验绑定 IP 为 loopback；断言使用项目已有 `testify` 的 `require`/`assert` |
| `CHANGELOG.md` | 修改 | `[Unreleased]` / `### Fixed` 顶部补 F-01 修复条目（含技术细节与校验结果） |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/decisions/STAGE10-1_DECISION_RECORD_REMEDIATION_F01_V1.md` | 新增 | `DEL-015`，F-01 整改授权决策记录 |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/implementation-reports/STAGE10-1_IMPLEMENTATION_REPORT_F01_LISTEN_V1.md` | 新增 | 本实施报告（`DEL-016`） |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/test-reports/STAGE10-1_TEST_REPORT_F01_LISTEN_V1.md` | 新增 | 测试报告（`DEL-017`） |
| `.project-execution/project-management/DELIVERABLE_MANIFEST.md` | 修改 | 登记 `DEL-015`～`DEL-017`、状态/哈希锚点与阶段摘要 |

未修改：除上述文件外的业务代码、测试资产、配置、依赖（`go.mod`/`go.sum` 未改动）、遗留 `docs/` 与 `frontend/src/pet2d/docs/`、其他治理产物原文；未执行 Commit/Push/部署。F-02～F-07 及设计已披露偏差均未处理。

## 2. Diff 摘要（相对整改前工作树）

- `cmd/workbench/main.go`：
  - 新增 `listenAddr` 辅助函数，使用 `net.JoinHostPort`（保留空 host 行为 `:port`，IPv6 输出 `[::1]:port`）；
  - E2E `ConfigureE2EIdentityContext` 的 listenAddress 从内联 `net.JoinHostPort` 改为 `listenAddr(...)`，保证与监听地址同一来源；
  - 监听地址从 `fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)` 改为 `listenAddr(cfg.Server.Host, cfg.Server.Port)`。
- `cmd/workbench/main_test.go`：新增 `TestListenAddr`（3 个子用例）与 `TestListenAddrIPv6LoopbackBind`。
- 文件哈希（整改后）：
  - `cmd/workbench/main.go`：200 行 / 6583 字节 / SHA-256 `a0c79dbd4f4918458e44faed6a63821d6410e91e78c17da7d3f1b3682b8cae70`
  - `cmd/workbench/main_test.go`：43 行 / 1086 字节 / SHA-256 `6fb59b2fd22f002784b70a170b107009a7b47bf3b9fa4cf502ba1748b0008b9f`

## 3. 验证结果（详见 `DEL-017`）

- `go test ./cmd/workbench/ ./internal/config/ -count=1 -v`：`PASS`（退出码 0）；`TestListenAddr` 3 个子用例与 `TestListenAddrIPv6LoopbackBind` 通过，`internal/config` 全部通过。
- `go test -tags sqlite_fts5 ./... -count=1`：`PASS`（退出码 0，11 个包 `ok`）。
- `go build -tags sqlite_fts5 -o /tmp/wb-f01-verify ./cmd/workbench/`：`PASS`（退出码 0）。
- `gofmt -l cmd/workbench/main.go cmd/workbench/main_test.go`：无输出（已格式化）。

## 4. 范围与约束核对

- 只修改了授权范围内文件；F-02～F-07 未触碰。
- Harness E2E 场景未复跑（本次仅改监听地址拼接，由新增 IPv6 单元/绑定测试直接覆盖；历史 E2E 记录见 `DEL-005`）。
- 本次整改为 Maintainer 自实施，未经过独立复审/实施审查再次复核；后续是否授权独立复审/验收由用户决定。
- 未执行 Commit/Push/部署。
