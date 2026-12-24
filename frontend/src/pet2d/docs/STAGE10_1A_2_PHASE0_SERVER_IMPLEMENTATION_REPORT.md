# 阶段 10.1A-2 Phase 0：服务端前置能力实现报告

> 日期：2026-12-21
> 对应设计：`STAGE10_1A_2_E2E_HARNESS_DESIGN.md`（R9 设计 PASS）
> 范围：仅服务端 Phase 0 前置能力（server.host/server.e2e、只读探针、OpenVerified、初始化守卫、启动恢复拆分）；不含 Harness 脚本（Phase 1/2）。

## 1. 实现清单

| 切片 | 文件 | 内容 |
|---|---|---|
| 1 | `internal/config/config.go`、`cmd/workbench/main.go`、`internal/server/e2e_probe.go`、`routes.go` | `server.host`（空保持全接口兼容）；`server.e2e` 配置及校验（loopback、64 位 hex nonce、run_id/init_guard/预期 DB 身份）；`/api/__e2e/routes`、`/api/__e2e/route-probe` 基于 `ctx.Application().GetRoutesReadOnly()`，nonce 常量时间校验、不回显 |
| 2 | `internal/config/config.go`、`internal/server/e2e_probe.go`、`cmd/workbench/main.go` | `LoadWithRaw` 单次读取原始字节；`ValidateExplicitE2EFile`（显式存在/规范绝对路径/常规文件/0600）；`configSha256`/`dbPathHash`/`listenAddress`/`pid`/`startedAt` 上下文；`GET /api/__e2e/identity` v2 固定 12 字段；守卫未配置时不注册端点 |
| 3 | `internal/db/e2e_bootstrap.go`、`internal/sqlitevec/vec.go`、`cmd/workbench/main.go` | `OpenE2EFresh`：DB/父目录 dev+ino、常规/0600/nlink=1、无预存 WAL/SHM/journal、空库无用户表、只读预检与 fd 唯一；单事务执行 31 个 `*.up.sql`（名称序列/摘要固定向量 `cc3ac983…`），写 `schema_migrations(31,0)`、`schema_sha256`、`e2e_init_state(OPEN,1,dev,ino)`；`AutoChecked()` 检查扩展注册返回值 |
| 4 | `internal/db/e2e_bootstrap.go`、`cmd/workbench/main.go` | `OpenE2EVerified`：空库走 fresh，既有库只读分类；`OPEN` 业务表必须为空 + roles 种子精确；`CLOSED` 校验初始管理员/组织/成员；`INITIALIZING` 条件持久化 `BROKEN` 后拒绝启动；`BROKEN`/缺失/损坏/旧库 fail closed 不迁移 |
| 5 | `internal/db/e2e_init_guard.go`、`internal/server/e2e_init_guard.go`、`server.go`、`e2e_probe.go` | Step A（`OPEN→INITIALIZING` 事务 CAS）；Step B（`INITIALIZING→CLOSED` 单事务插入初始组织/管理员/成员/功能种子，写前后校验）；`/api/set-password` 在既有用户分支前统一门禁，仅 `OPEN` + 正确引导码放行；失败 latch `BROKEN` |
| 6 | `internal/server/server.go`、`internal/db/db.go`、`cmd/workbench/main.go` | `New` 拆为 `NewAssembleOnly` + `RunStartupRecovery(ctx, state)`；`OPEN` 跳过写库清理/RAG DDL/调度；`CLOSED` 执行 `MarkInterruptedRuns` 与清理；legacy 行为不变 |
| 7 | `internal/server/e2e_init_guard.go`、`admin.go` | 运行期 CLOSED 不变量复验接入 `POST/PATCH/DELETE /api/admin/users*`；违反即 `closed_invariant_violated` 并 latch `BROKEN`（当前请求 503） |
| 8 | `internal/db/e2e_bootstrap.go`、`internal/db/db.go` | guard 路径 `umask 0077`；边车锁 `e2e-open.lock`（`O_NOFOLLOW`、0600、nlink=1、同 UID、inode 独立、`flock LOCK_EX\|LOCK_NB`）；fresh 提交后校验 WAL/SHM 身份与 main/WAL/SHM 各自恰好 1 个 fd |
| 9 | `internal/server/e2e_init_guard.go`、`cmd/workbench/main.go`、`internal/db/e2e_bootstrap.go` | `BROKEN` 幂等触发 `SetE2EShutdown`（main 注册 `iris.Application.Shutdown`，2s 超时）；既有 DB 的 `-wal`/`-shm` 存在但身份/权限不符时 fail closed |
| 10 | `internal/config/config.go`、`cmd/workbench/main.go` | `VerifyExplicitE2EFileUnchanged`：监听前复核配置文件仍为常规 0600 且 SHA-256 未变 |
| 11 | `internal/db/e2e_init_guard.go` | 补齐导出的 DBTX 事务 API：`FindUserByEmailTx`、`HasAnyUserTx`、`EmailTakenTx`、`FindUserIDByNameTx`、`FindOrgIDTx`、`EnsureOrgTx`、`EnsureUserOrgTx`、`SeedUserOrgFeaturesTx`、`CreateUserTx` |
| 12 | `internal/db/*_test.go` | `BEGIN IMMEDIATE` 生效验证；旧库 guard 启动 fail closed 且不迁移/不建守卫表 |

## 2. 验证结果

- `go test -tags sqlite_fts5 ./internal/db/` 全量通过（含新增 fresh/bootstrap/既有库分类/Step A-B/边车锁/WAL-SHM/事务锁/旧库拒绝等用例）
- `go test -tags sqlite_fts5 ./internal/server/` 全量通过（含 identity、route-probe、set-password 门禁、BROKEN 关闭回调、CLOSED 不变量等）
- `go test ./internal/config/` 全量通过（E2E 配置校验、显式文件、未变更复核、合并加载）
- `go build ./cmd/workbench/` 通过

## 3. 与设计口径的偏差 / 已知未完成

1. **既有 DB 缺失 WAL/SHM**：设计写缺失即 fail closed/UNSUPPORTED；实现因 SQLite 干净关闭会删除 `-wal`/`-shm`，为保持 CLOSED 重启可用暂按可选记录处理，仅对存在但身份/权限不符 fail closed。若严格执行设计需另行决定持久 WAL 或 Harness 侧保持连接。
2. **目录预检**：使用规范路径 `Lstat` + 父目录 dev/ino 校验，未采用 `dirfd`/`openat2` 逐级句柄打开；权限/归属/身份校验已覆盖，句柄级 TOCTOU 仍为边界。
3. **运行期 CLOSED 不变量**：已接入管理员用户写操作；其余可能改变初始组织/成员关系的入口未逐一接入。
4. **BROKEN 处理**：已通过全局 503 中间件 + 监听关闭回调 fail closed；未做进程强制退出语义。
5. **Phase 1/2**：Harness 进程/环境隔离、`/proc` socket↔PID 全持有者验证、Vite 冻结配置与运行时守卫、Chrome CDP 允许清单、清理状态机等均未实现，仍为 `UNKNOWN（IMPLEMENTATION PREREQUISITE）`。
6. **设计文档状态**：原设计/审查报告未修改；本报告仅记录当前实现与偏差。
