# INDEPENDENT IMPLEMENTATION REVIEW / 独立实施审查报告：桌宠 E2E Harness 与 AI Local-Stub（V1）

## 1. 报告元数据

- **文档类型**：`INDEPENDENT IMPLEMENTATION REVIEW`（独立实施审查报告；Deliverable `DEL-013`，V1）
- **审查日期**：2026-12-23
- **项目 / 分支 / HEAD**：`/data/workspace/workbench` / `main` / `92608f0a7022cbcf42a007358d3241fa03601e35`（脏工作树）
- **实际执行者**：独立 Reviewer（独立 Agent 实例）
- **执行方式**：由调用方通过独立 Agent 调用启动；本 Reviewer 仅执行静态只读核对（文件读取与只读 Git/哈希/文本检索命令），并仅新建本审查报告文件（`STAGE10-1_IMPLEMENTATION_REVIEW_PET_E2E_HARNESS_V1.md`）。
- **独立性说明**：本 Reviewer 与 `DEL-010` V3 追溯设计作者（Designer，由 Maintainer 兼任）、`DEL-005` 验证执行报告执行者、`DEL-001` 调查执行者、前轮设计审查/复审（`DEL-004`/`DEL-008`/`DEL-011`）作者均非同一 Agent 实例/会话上下文；本 Reviewer 未参与现有未提交实现、设计、调查、测试或遗留文档的撰写/修改。**原实现作者 `UNKNOWN`**（遗留报告未记录可核实的 Agent 身份/会话关系，仅有 2026-12-21/22 文档时间与日期记录）。本审查不构成用户验收、设计批准、整改授权、基线冻结或 Commit/Push/部署授权。
- **审查对象**：`DEL-010` V3 `.project-execution/stages/2026-12-23_pet-e2e-governance/design/STAGE10-1_DESIGN_PET_E2E_HARNESS_V3.md`（实测 243 行 / 40362 字节 / SHA-256 `d31bbc349b5297a951130758ad6a90d58616d537b4b9f0f5b514f4eb440ac37c`，与任务给定期望值及 Manifest 第 394 行一致），当前未提交实现/测试资产/10 个已跟踪文件 Diff 及未跟踪文件。
- **审查范围**：
  1. `DEL-010` V3 §3/§4 设计契约与当前未提交实现的逐项符合性；
  2. Go/Python 测试资产的有效性（断言是否有效、是否删除/弱化既有测试、`DEL-010` §5.2 覆盖缺口核对）；
  3. 变更范围、回归风险、安全/并发/持久化/恢复一致性与潜在阻塞项；
  4. Manifest 治理一致性（`DEL-013` 审查前应为 `NOT_CREATED`、`DEL-014` 的 `VERIFIED` 与哈希、`DEL-010`/`DEL-011`/`DEL-005` 状态/路径/哈希）。
- **证据边界与约束遵守**：仅执行只读命令（`git status`/`diff`/`rev-parse`/`log`/`ls-files`、`wc`、`sha256sum`、`find`、`grep`、`nl`、`sed`、`head`、`ls`）；仅创建本报告文件；未修改任何业务代码、测试、配置、遗留文档或治理文档（含设计、审查、测试报告、决策记录、Manifest）；未执行 `git add/commit/push/stash/checkout/reset`；未运行测试、构建、服务、Chrome/Vite/AI stub 或数据库操作；未安装依赖、未部署；未读取或输出 `.env`、真实密钥或凭据值。`DEL-005` 结果仅作为 Maintainer 执行记录引用，非本 Reviewer 独立复跑或验证。

## 2. 输入文件核对（实测行数 / 字节 / SHA-256）

### 2.1 任务指定与治理输入

| 文档 | 角色 | 实测行数 / 字节 | 实测 SHA-256 | 核对结果 |
|---|---|---|---|---|
| `.project-execution/stages/2026-12-23_pet-e2e-governance/design/STAGE10-1_DESIGN_PET_E2E_HARNESS_V3.md` | 设计基准 / `DEL-010` V3 | 243 行 / 40362 字节 | `d31bbc349b5297a951130758ad6a90d58616d537b4b9f0f5b514f4eb440ac37c` | 与期望值、V3 §1.2、Manifest 第 394 行一致 |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/review-reports/STAGE10-1_DESIGN_REVIEW_PET_E2E_HARNESS_V3.md` | 设计复审 / `DEL-011` V3 | 167 行 / 28394 字节 | `230e8aed9c2e6bf6e6c91f18db41e682244473e8c60113d41dba4b19a6c8d940` | 与期望值、Manifest 第 395 行一致 |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/test-reports/STAGE10-1_TEST_REPORT_PET_E2E_HARNESS_V1.md` | 测试报告 / `DEL-005` V1 | 68 行 / 7841 字节 | `c6ac9d4421c927dc868866b6bdf1075d3ba0c02e8dec52e6d828d4851fcd3785` | 与期望值、V3 §1.2、Manifest 第 389 行一致 |
| `.project-execution/project-management/DELIVERABLE_MANIFEST.md` | Manifest V1 | 404 行 / 29642 字节 | `271ea46338345764f940ad02d22a69203fc3b581cca7fc91d38b36ac954c7700` | 本轮只读核对，详见 §8 |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/decisions/STAGE10-1_DECISION_RECORD_IMPLEMENTATION_REVIEW_V1.md` | 授权决策 / `DEL-014` V1 | 35 行 / 3185 字节 | `cd877990e8d3f5f2b12964b0ade7a1d99594afa1f0313f3a1c664f7110d74c8f` | Manifest 第 30/360/397 行状态/哈希一致 |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/discovery/STAGE10-1_DISCOVERY_PET_E2E_HARNESS_V1.md` | 现状调查 / `DEL-001` V1 | 91 行 / 8922 字节 | `5305f311c5bdaa8e49b27c9c777995a413d90b7ee3d2df8b75ec8f50ed77c11a` | 与 V3 §1.2、Manifest 第 385 行一致 |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/decisions/STAGE10-1_DECISION_RECORD_DESIGN_V3_AND_DISPOSITION_V1.md` | 决策记录 / `DEL-012` V1 | 58 行 / 5059 字节 | `4c5caf8f301f52dab0539d6214cbf94c987dc9b815c6310bb3cc49898436c668` | 与 V3 §1.2、Manifest 第 396 行一致 |

补充核对：Manifest 第 385–397 行登记的 `DEL-001`～`DEL-012`、`DEL-014` 共 13 项行数/字节/SHA-256 与本轮 `wc`/`sha256sum` 实测逐项一致（含 `DEL-003` `9ffde36e…`、`DEL-004` `f8d795a0…`、`DEL-006` `f6f5a4f3…`、`DEL-007` `577add32…`、`DEL-008` `9641fb42…`、`DEL-009` `d0dda673…`）。审查开始前 `.project-execution/stages/2026-12-23_pet-e2e-governance/review-reports/` 仅含 `DESIGN_REVIEW` V1/V2/V3 三个文件，`DEL-013` 报告文件不存在。

### 2.2 遗留输入文档（只读实测，与 V3 §1.2 核对）

| 遗留文档 | 跟踪状态 | 实测行数 / 字节 | 实测 SHA-256 | 核对 |
|---|---|---|---|---|
| `frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_DESIGN.md` | 已跟踪（HEAD） | 1580 行 / 371278 字节 | `75d861439bad8930ce1844a2c2e257b88d0bdd71ff83c70b65a87d5ffe146729` | 与 V3 §1.2 一致 |
| `frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW_R9.md` | 已跟踪（HEAD） | 86 行 / 9374 字节 | `3ff4f304265e7cc340dbff139e14b1fa95bc462ae4dfe73400b4b5148708366d` | 与 V3 §1.2 一致 |
| `frontend/src/pet2d/docs/STAGE10_1A_1_TEST_INFRASTRUCTURE_INVESTIGATION.md` | 已跟踪（HEAD） | 409 行 / 46429 字节 | `bf3e32ec9027c5a65a7f0a99463eee1615a90517981a1c88a2d24db8e7d20760` | 与 V3 §1.2 一致 |
| `frontend/src/pet2d/docs/STAGE10_1A_2_PHASE0_SERVER_IMPLEMENTATION_REPORT.md` | 未跟踪 | 38 行 / 5609 字节 | `9358c876121406043a22effbde632fc7d9d30f03ca29b8ada063709ecbf45ea3` | 与 V3 §1.2 一致 |
| `frontend/src/pet2d/docs/STAGE10_1A_2_PHASE1_STRICT_GUARD_AND_CANCELLATION_REPORT.md` | 未跟踪 | 82 行 / 11191 字节 | `02eb20714f12eae3fa9e09c8301451a334a85aa7680355e030819b75de08f946` | 与 V3 §1.2 一致 |
| `frontend/src/pet2d/docs/STAGE10_1B_AI_LOCAL_STUB_DESIGN.md` | 未跟踪 | 338 行 / 47915 字节 | `d9dbf4e4fb9daa30439f266bb966ce4343b8b6dee0ea65c2a1e17a9fa0d54453` | 与 V3 §1.2 一致；第 327 行注明 Chrome CDP 沿用既有 `websockets` |
| `frontend/src/pet2d/docs/STAGE10_1B_AI_LOCAL_STUB_IMPLEMENTATION_REPORT.md` | 未跟踪 | 42 行 / 4629 字节 | `fea7f8467701e5248c64a6457acfd08cc7cd9c095995c96a3938d0a96f852ebe` | 与 V3 §1.2 一致 |

### 2.3 实现与工作树规模（实测）

- `git status --porcelain=v1 -uall`：10 个已跟踪修改文件（`M`），无删除（`D`）文件；未跟踪包含 `.project-execution/project-management/`、`.project-execution/stages/`、4 个遗留报告、`frontend/tests/pet/stage10_1a/` 8 个文件、`internal/db/e2e_*.go` 4 个文件、`internal/server/e2e_*.go` 4 个文件。
- `git diff --stat` / `--numstat`：`10 files changed, 578 insertions(+), 51 deletions(-)`，与任务描述一致：`CHANGELOG.md` +112/0、`cmd/workbench/main.go` +91/-11、`internal/config/config.go` +105/-5、`internal/config/config_test.go` +138/0、`internal/db/db.go` +19/-4、`internal/server/admin.go` +9/0、`internal/server/audit.go` +5/0、`internal/server/routes.go` +10/0、`internal/server/server.go` +71/-30、`internal/sqlitevec/vec.go` +18/-1。
- 未跟踪实现/测试行数实测：`internal/db/e2e_bootstrap.go` 918、`e2e_bootstrap_test.go` 342、`e2e_init_guard.go` 488、`e2e_init_guard_test.go` 143；`internal/server/e2e_init_guard.go` 149、`e2e_init_guard_test.go` 189、`e2e_probe.go` 325、`e2e_probe_test.go` 160；`frontend/tests/pet/stage10_1a/`：`e2e_harness.py` 3075 行、`ai_stub.py` 447、`vite-runtime-guard.mjs` 744、`vite-guard-loader.mjs` 107、`vite_e2e_plugin.mjs` 91、`test_ai_local_stub.py` 95、`test_harness_state_machine.py` 163、`test_vite_guard_contract.py` 164。
- `internal/db/e2e_schema_digest.go`（203 行）、`e2e_schema_digest_test.go`（352 行）、`internal/db/inbox_audit.go`、`internal/server/mail_test.go` 由 `git ls-files` 确认为 HEAD 已跟踪，非本轮未提交实现。
- 迁移摘要复算：`internal/db/migrations` 共 62 个 `*.sql`、31 个 `*.up.sql`；按 `LC_ALL=C sort` 原样拼接 SHA-256 为 `cc3ac983b43ec8d4ec22ae29a337577e8a503b0861f0a119f982e162d0659e50`，与 `internal/db/e2e_bootstrap.go:30` 及 V3 §1.2 一致。

## 3. 本轮实际执行的只读命令与关键输出摘要

| 只读命令/操作 | 关键输出摘要 |
|---|---|
| `git status --porcelain=v1 -uall`、`git rev-parse --abbrev-ref HEAD`、`git rev-parse HEAD`、`git log -1 --oneline` | `main` / `92608f0a7022cbcf42a007358d3241fa03601e35`；仅 10 个 `M`、无 `D`；未跟踪文件清单见 §2.3 |
| `wc -l -c`、`sha256sum`（设计/复审/测试报告/Manifest/决策记录/调查/7 个遗留文档/实现文件） | 全部输入锚点与产物实际一致，见 §2.1/§2.2 |
| `git diff --stat`、`git diff --numstat`、`git diff`（逐文件）；`git diff \| grep -E '^-[^-]'` | 10 文件 +578/-51；删除行仅为重构替换/旧注释，无既有测试断言删除；`config_test.go` 仅新增 +138/-0 |
| `git diff -- internal/db/db.go internal/sqlitevec/vec.go internal/server/{admin,audit,routes,server}.go internal/config/config.go cmd/workbench/main.go CHANGELOG.md` | 逐行核对 E2E 守卫、锁、启动拆分、探针路由、审计跳过、CLOSED 不变量接入、CHANGELOG 条目 |
| `nl -ba`/`sed` 读取 `internal/db/e2e_bootstrap.go`（918 行）、`e2e_init_guard.go`（488 行）、`internal/server/e2e_init_guard.go`（149）、`e2e_probe.go`（325）、`server.go`、`routes.go`、`audit.go`、`admin.go`、`main.go`、`config.go`、`config_test.go` | 核对状态机、错误码、PRAGMA、白名单、latch、端点接入、配置校验与监听前复核 |
| `nl -ba`/`grep` 读取 `frontend/tests/pet/stage10_1a/e2e_harness.py`（RunState、配置渲染/预检、identity/route-probe、Chrome、Vite 代理、AI stub 流程、清理/残留、run_harness 主流程）与 `ai_stub.py`、3 个 Python 测试、3 个 `.mjs` 守卫文件 | 核对 Chrome 参数、路由探针覆盖范围、CLEAN 语义、状态机、AI stub 端点鉴权、Vite 守卫与插件 |
| `grep -n '^func Test'`（Go 测试）、`grep -n 'def test_'`/`grep -c assert`（Python 测试） | Go 用例名与 V3 §5.1 实测一致；Python 7+8+6=21 项一致；断言非空转情况见 §6 |
| `find internal/db/migrations -maxdepth 1 -name '*.up.sql' \| LC_ALL=C sort \| xargs cat \| sha256sum`；`find ... -name '*.sql' \| wc -l` | 摘要 `cc3ac983…9e50`；62 SQL / 31 up，均与常量一致 |
| `git ls-files`、`ls -la .project-execution/stages/2026-12-23_pet-e2e-governance/review-reports/`、`git status --porcelain=v1 -- docs/` | `e2e_schema_digest*.go` 等已跟踪；审查前 `DEL-013` 文件不存在；治理文档均为未跟踪新增，未被修改 |
| `grep` 核查 `e2ePostMutationGuard`、`handleAdminActivateUser`、`handleAdminUpdateUserFeature`、`audit_logs`/`rate_limits`、`websockets` 依赖等 | 接入点为 `admin.go:184,352,406`；`activate`/`features` 未接入；发现见 §7 |

**未执行（明确）**：未运行 `go test`、`go build`、`python3 -m unittest`、Harness、Chrome/CDP、Vite、AI stub 或任何数据库/HTTP 探测；未运行 `gofmt`/lint；未核验 Go/Python/Node/Chrome 版本可用性；未读取 `.env` 或真实密钥/凭据。`DEL-005` 的 T-01～T-11 结果仅作为 Maintainer 执行记录引用，**非本 Reviewer 独立验证**。

## 4. 基线、变更范围与回归判断

- 10 个已跟踪修改文件全部与 `DEL-010` V3 §2.3 范围相关：配置/启动（`config.go`、`config_test.go`、`main.go`）、DB 守卫（`db.go`、`sqlitevec/vec.go`）、服务端守卫/探针/审计/CLOSED 不变量（`server.go`、`routes.go`、`audit.go`、`admin.go`）、变更记录（`CHANGELOG.md`）。
- 未跟踪实现/测试均位于设计声明路径；4 个遗留报告按任务声明保留未改；治理文档为既有追溯产物；未发现范围外业务改动、依赖/配置/CI/数据库结构改动或无关重构。
- **生产默认路径回归核对**：`server.e2e.enabled=false` 时 `E2EConfig.Validate` 直接返回 nil（`internal/config/config.go:119-122`），`main.go` 仍走 `db.Open`/`server.New` 且建目录逻辑等价（`cmd/workbench/main.go:80-114,136-149`）；`server.New` 委托 `NewAssembleOnly` + `RunStartupRecovery(ctx,"legacy")`（`internal/server/server.go:61-75,111-125`），legacy 仍执行 normalize/purge/initMCPTools/initCodeSandbox/notify/调度/RAG，`MarkInterruptedRuns` 仅 `CLOSED` 额外调用、legacy 仍由 `db.Open` 内完成（`internal/db/db.go:159-169`）；`db.Open` DSN 保留 `_foreign_keys=on`（`internal/db/db.go:148`）；`sqlitevec.Auto()` 仍注册扩展且 now idempotent（`internal/sqlitevec/vec.go:27-44`）。未发现 legacy 行为回归。
- 既有测试未删除或弱化：`git diff --numstat -- '*_test.go' '*_test.py'` 仅 `internal/config/config_test.go` +138/-0。

## 5. 设计契约 → 实现核对表（`DEL-010` V3 §3/§4）

| 契约 / 验收项 | 核对结论 | 证据位置与说明 |
|---|---|---|
| 配置：`server.host` 兼容空；`server.e2e` 校验 loopback host、64 hex nonce、run_id、init_guard=true、DB/父目录 dev/ino；显式配置文件规范绝对路径常规文件 0600；监听前复核 SHA-256 | **符合**（`::1` 监听缺陷见 F-01） | `config.go:94-142`（`E2EConfig.Validate`）、`config.go:424-495`（`LoadWithRaw`/`ValidateExplicitE2EFile`/`VerifyExplicitE2EFileUnchanged`）、`main.go:55-70,185-189`、`config_test.go:254-388` |
| 只读探针：routes/route-probe/identity（v2 固定 12 字段）；`X-E2E-Nonce` 常量时间校验不回显；`GetRoutesReadOnly()` 不执行 handler/不读写业务 DB | **符合** | `routes.go:12,33-40`；`e2e_probe.go:26-153,155-203,205-325`；测试 `e2e_probe_test.go:15-160`（12 字段断言第 157 行）；生产顺序 `main.go:151-167` 先配置探针/守卫再 `App()`，故三端点均注册；identity 额外要求守卫已配置属更严格 fail-closed |
| DB Fresh/既有库状态机与错误码：`db_identity_mismatch`/`e2e_existing_db_unsupported`/`db_preflight_wrote`/`db_wal_identity_mismatch`；预存 WAL/SHM/journal 一律开库前拒绝；状态 OPEN/INITIALIZING/CLOSED/BROKEN；INITIALIZING 条件持久化 BROKEN 后拒绝；旧库/损坏统一 fail closed 不迁移 | **符合** | `internal/db/e2e_bootstrap.go:184-230,258-525,530-542,585-621,689-718,720-904`；单测 `e2e_bootstrap_test.go:51-342`、`e2e_init_guard_test.go:10-143` |
| 既有库 WAL/SHM 缺失按可选返回 `(0,0,nil)`（与遗留设计偏差，设计已披露） | **符合设计描述**（偏差仍待用户决定） | `e2e_bootstrap.go:886-918`（`e2eAuthorizeServing` 后调用 `e2eOptionalWALSHMIdentity`，缺失返回 `(0,0,nil)`）；见 §7 继承偏差 |
| OPEN 允许写入/白名单：`LoadOrCreateSecret` 在 `OpenE2EVerified` 后、`NewAssembleOnly` 前；白名单 `schema_migrations/schema_sha256/app_secrets/e2e_init_state/roles/file_chunk_fts_*/file_chunk_vec_*`；`roles` 精确种子；其余业务表为空；`_admin` 0755 请求 + umask 0077 有效 0700；e2eEnsureUmask 进程级 once | **符合**（跨端点 OPEN 写入边界见 F-02） | `main.go:80-89,99-118,136-143`；`server.go:80-91`；`e2e_bootstrap.go:90-96,272,585-621,725`；`e2e_init_guard.go:26-32,81-125`；`e2eValidateOpenData` 白名单实现与 `e2eIsMetaTable` 一致（重复见 F-05） |
| 边车锁 `e2e-open.lock`：`O_NOFOLLOW`、0600、nlink=1、同 UID、inode≠DB、`flock LOCK_EX|LOCK_NB`；`DB.Close()` 释放 flock/关锁 | **符合** | `e2e_bootstrap.go:98-123`；`db.go:56-61,207-218`；测试 `TestE2EFreshWALSHMLockIdentity`（`e2e_bootstrap_test.go:257-300`） |
| `sqlitevec.AutoChecked()`：`sync.Once` + 返回 `sqlite3_auto_extension` 错误；guard 路径用 checked，legacy `Auto()` 忽略 | **符合** | `internal/sqlitevec/vec.go:27-44`；`e2e_bootstrap.go:269-271,722-724`；`db.go:146` |
| `/api/set-password` 门禁与 latch：仅 guard enabled/非 BROKEN/OPEN；仅 `AdminSetupToken != ""` 时常量时间校验；校验错误不 latch；仅 Step A/B 失败 latch BROKEN 且 Shutdown 回调仅首次；空引导码窗口与告警 | **符合** | `internal/server/e2e_init_guard.go:39-125`；`server.go:358-386`；`main.go:123-130`；测试 `e2e_init_guard_test.go:88-189`；`audit.go:40-44` 跳过 set-password 审计 |
| 启动恢复拆分：`NewAssembleOnly` 不写 DB/不启动后台；`RunStartupRecovery` OPEN 跳过 `MarkInterruptedRuns`/normalize/purge/调度/RAG DDL（`EnsureVecIndex`/`EnsureFTS`），仍执行 `initMCPTools`/`initCodeSandbox`/`SubscribeEmailNotifier`；CLOSED 执行 MarkInterruptedRuns+清理；legacy 不变；`MarkInterruptedRuns` 导出 | **符合** | `server.go:61-125,111-224`；`db.go:166-169`；`main.go:134-149` |
| 运行期 CLOSED 不变量：仅 `handleAdminCreateUser`/`UpdateUser`/`DeleteUser` 调用 `e2ePostMutationGuard`；`activate`/`features` 未接入；违反 latch BROKEN + 503 | **符合（与设计一致）** | `grep` 仅 `admin.go:184,352,406`；`e2e_init_guard.go:127-149`；`routes.go:178,180`；`contacts.go:46-128`；`admin.go:470-503` 未接入（设计已披露为 N-02） |
| 连接级 PRAGMA：DSN `mode=rw&_query_only=1&_txlock=immediate&_busy_timeout=5000`，单连接池，pinned conn 上 `query_only=0`/`foreign_keys=ON`/读回/`foreign_key_check`；依赖不重建；legacy `_foreign_keys=on` | **符合** | `e2e_bootstrap.go:286-294,345-367,449-467,668-687,737-745,886-903`；`db.go:148`；测试 `TestE2EConnBeginTxIsImmediate`（`e2e_init_guard_test.go:114-143`） |
| Harness Mode A/B 隔离、进程/环境/端口/文件描述符校验、Mode A 冻结配置与 Vite 守卫/代理、identity/route-probe 范围（Mode A 全量逐条对比、Mode B 单路由）、Chrome CDP 参数与真实登录 UI、清理状态机与 CLEAN 语义、AI local-stub 与 Harness 集成 | **符合设计描述**（设计已披露偏差仍开放；依赖说明缺口见 F-04；测试弱点见 F-03） | `e2e_harness.py`：`RunState` 83-235、run root/fresh DB 318-368、配置/预检 369-547、identity/route-probe 746-821、Chrome 参数 1387-1426 与 CDP UI 1492-1637、Vite 代理全量探针 2145-2254、清理/残留 2379-2545 与 2908-3024、主流程 2547-2935、AI 集成 895-1208/1209-1330；`ai_stub.py:26-447`；Vite 守卫 `vite-runtime-guard.mjs`、`vite-guard-loader.mjs`、`vite_e2e_plugin.mjs`；测试 3 个 Python 文件 |
| 文档一致性：CHANGELOG、Harness 文件头与设计已披露矛盾（F-09/§6.11） | **符合设计描述（未修复）** | `CHANGELOG.md:75-82`（第 82 行已知边界与第 76–77 行矛盾）；`e2e_harness.py:12`（过时状态）；另外发现第 14 行“仅标准库”与 CDP 依赖矛盾（F-04） |

## 6. 测试资产有效性核对

- **Go 测试（未在本轮执行；静态核对）**：
  - `internal/config/config_test.go` 新增 4 个用例（`TestE2EConfigValidate`、`TestLoad_E2EMerge`、`TestLoadWithRawAndExplicitE2EFile`、`TestVerifyExplicitE2EFileUnchanged`，`config_test.go:254-388`），断言有效配置/非法 host/非 hex/缺字段、合并、原始字节、0644/符号链接/相对路径拒绝与监听前变更拒绝，包含正向和反向断言。
  - `internal/db/e2e_bootstrap_test.go`（342 行）与 `e2e_init_guard_test.go`（143 行）覆盖 fresh bootstrap、身份/模式/预存 WAL/非空库拒绝、WAL/SHM/锁身份、重复打开被锁、畸形 WAL、旧库 fail closed 不迁移、OPEN/CLOSED/INITIALIZING→BROKEN/BROKEN、Step A/B、DBTX 辅助、`BEGIN IMMEDIATE` 锁语义；断言检查状态值、行数、错误返回与锁冲突，非恒真。
  - `internal/server/e2e_probe_test.go`（160 行）实际发送 HTTP 请求，断言错误 nonce 404、routes 非空、probe 匹配、identity 12 字段与不回显 nonce；`e2e_init_guard_test.go`（189 行）覆盖 set-password 流程、BROKEN 503、CLOSED 不变量破坏检测与 latch、Shutdown 仅一次。
  - 有效性局限（INFO）：拒绝类断言多数只判 `err != nil`，未断言 `db_identity_mismatch`/`db_preflight_wrote`/`e2e_existing_db_unsupported` 区分；未覆盖 `::1` 实际监听（见 F-01/F-07）。`TestE2EInitGuardSetPasswordFlow` 注释称“不得写入 audit_logs”但未直接查询该表，不过后续合法请求 Step A 的 `e2eCheckAllEmptyTx` 要求所有业务表为空，错误引导码若写入 `audit_logs` 将导致 200 断言失败，故该契约有**间接覆盖**（非恒真）。
- **Python 单测（静态核对；DEL-005 记录 21 项 OK，非本轮复跑）**：
  - `test_ai_local_stub.py` 7 项：preflight 正反例/端口复用/外链与 `${AI_*}` 拒绝、场景参数校验；其中 `test_control_token_configured`（第 90–91 行）仅断言构造参数长度，近乎恒真且未覆盖控制面 403 拒绝路径（见 F-03）。
  - `test_harness_state_machine.py` 8 项：状态转换/epoch/不可逆、`CLEANUP_FAILED`、abort 后拒绝写、真实 socket 阻塞写被 abort 中断并标 `OUTCOME_UNKNOWN`、静态依赖扫描/递归/动态 import 拒绝、清单哈希稳定；断言具体状态集合与错误码，非空转。
  - `test_vite_guard_contract.py` 6 项：真实启动 Node `--import` preload，验证允许根内读、越界 FS 读/外网 HTTP/spawn/动态 import 被拦截并写 violation sentinel、冻结配置篡改报 `config_changed`；断言退出码与 sentinel kind，非空转。
- **Harness 集成测试**：`e2e_harness.py` 的 T-03～T-11 结果仅见 `DEL-005` Maintainer 记录（Mode B/A off/local-stub、故障注入、超时、`--ai-mode real` 拒绝），本 Reviewer 未复跑。设计 §5.2 列出的 12 项覆盖缺口（合法预存 WAL/SHM 重启、崩溃恢复、空引导码窗口、OPEN app_secrets 写入、PRAGMA 重连、清理 fd/子进程/Chrome environ、Chrome 缺失参数、Mode B 全量、校验失败不 latch 分支、activate/features 绕过、RAG DDL 跳过、缺失 WAL/SHM 断言）与当前实现一致；本轮新增发现 F-01/F-02/F-03/F-04 未在 §5.2 中列明。
- **删除/弱化既有测试核对**：无。`git diff --numstat` 仅 `config_test.go` +138/-0；其余既有测试文件未修改。

## 7. 发现（分级）

统计：**0 BLOCKER / 0 HIGH / 1 MEDIUM / 3 LOW / 3 INFO**。未发现设计重大缺陷或必须停止审查的阻塞项；以下发现均不构成用户验收或整改授权。

### F-01（MEDIUM）`server.host="::1"` 配置可通过校验，但监听地址拼接错误导致无法绑定

- **位置**：`cmd/workbench/main.go:190`（`addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)`）；对照 `internal/config/config.go:123`、`internal/config/config_test.go:269-271`、`DEL-010` V3 第 117 行（要求 loopback host `127.0.0.1`/`::1`）。
- **证据**：`E2EConfig.Validate` 明确接受 `::1`，测试亦断言其合法；但 `main.go:160` 对 identity 使用 `net.JoinHostPort`（生成 `[::1]:port`），`main.go:190` 却用 `%s:%d` 生成 `::1:<port>`（IPv6 字面量未加方括号），传入 `iris.Addr`/`net.Listen` 为非法地址，在绑定阶段失败。
- **影响**：仅影响 E2E 模式下显式配置 `::1` 的场景；Harness 固定 `127.0.0.1`，文档所述主路径不受影响；失败发生在监听阶段（fail closed，非安全绕过），但与被声明支持的允许配置不一致，且现有测试只校验配置字段未覆盖实际监听。
- **建议（未授权整改）**：统一使用 `net.JoinHostPort` 生成监听地址，并在测试中覆盖 `::1` 启动/绑定或明确限制 host 仅 `127.0.0.1`。

### F-02（LOW）OPEN 状态仅豁免 `/api/set-password` 审计，其他公开路由仍可写入业务表并触发后续初始化 latch

- **位置**：`internal/server/audit.go:40-44,58-72`；`internal/server/server.go:287-321`；`internal/server/middleware.go:133-137`；`internal/db/rate_limits.go:27-38`；`internal/db/e2e_init_guard.go:26-32,81-98,349-351`；`internal/server/e2e_init_guard.go:111-115`。
- **证据**：审计中间件仅当 `path == "/api/set-password"` 时跳过；`shouldAuditHTTP` 对 `POST /api/login` 等返回 true，会写 `audit_logs`。`handleLogin` 在无用户时调用 `recordLoginFailure` → `RateLimitRecord` 写入 `rate_limits`（均为非白名单业务表）。若 OPEN 窗口内出现此类请求，后续 `/api/set-password` 的 Step A `e2eCheckAllEmptyTx` 会因业务表非空失败并 `latchE2EGuardBroken()`（503 + Shutdown）。
- **影响**：仅 E2E loopback 窗口；结果 fail closed（锁死 BROKEN，需重建 fresh DB），不被利用为绕过；Harness 现有流程在 CLOSED 前只做只读 GET/probe 与 set-password，不触发该路径。`DEL-010` §4 称 OPEN 写入仅限白名单，但实现只对 set-password 审计做豁免，§5.2 未记录该跨端点边界。
- **建议（未授权）**：在 OPEN 状态对非探针/非 set-password 的路由统一拒绝或禁止审计/限流写入，或在设计中明确该限制并补充测试。

### F-03（LOW）AI stub 控制 token 单测断言近乎恒真，未覆盖控制面鉴权拒绝

- **位置**：`frontend/tests/pet/stage10_1a/test_ai_local_stub.py:66-67,90-91`；对照 `ai_stub.py:199-204,219-232`；`DEL-010` V3 §5.1 第 183 行（称 Python 7 项覆盖“控制 token”）。
- **证据**：`setUp` 向 `StubState` 传入固定 32 位十六进制字面量，`test_control_token_configured` 仅断言 `len(self.state.control_token) >= 16`；未调用 `read_control_token()` 验证短/缺失文件，也未通过 HTTP 验证 `/__stub/state`、`/__stub/scenario` 在缺少/错误 `X-Stub-Control` 时返回 403。
- **影响**：测试有效性/覆盖声明偏差；`ai_stub.py` 实现本身已有 `hmac.compare_digest` 校验，不构成功能缺陷，但该测试不能防止控制面鉴权回归。
- **建议（未授权）**：补充 HTTP 层 403 正反例与 `read_control_token` 长度拒绝测试，或调整设计中对覆盖的描述。

### F-04（LOW）Harness 文件头称“仅 Python 标准库”，但 Chrome CDP 路径依赖第三方 `websockets`，`DEL-010` V3 未记录该前提

- **位置**：`frontend/tests/pet/stage10_1a/e2e_harness.py:12-14,1500-1505`；遗留设计 `STAGE10_1B_AI_LOCAL_STUB_DESIGN.md:327`；`DEL-010` V3 §3.2 第 149 行、§6.11 第 225 行。
- **证据**：第 14 行声称“只使用 Python 标准库；不安装依赖”，但 `run_chrome_login_ui` 在运行时 `import websockets`（缺失则抛 `unsupported_dependency`）。遗留 10.1B 设计第 327 行已注明“Chrome CDP 沿用既有 `websockets`”；V3 §3.2 未记录该依赖，§6.11 仅引用文件头第 12 行的过时状态，未提及第 14 行矛盾。
- **影响**：不阻断当前环境（`DEL-005` T-04～T-07 已实际通过 CDP 流程，说明环境存在该包），但影响“可复现”说明与新环境部署前置条件；缺失时显式失败，非静默错误。
- **建议（未授权）**：在设计与文件头中记录 `websockets` 前置依赖并修正“仅标准库”表述（`ai_stub.py` 与单测本身确为 stdlib）。

### F-05（INFO）OPEN 白名单在 `e2eValidateOpenData` 与 `e2eIsMetaTable` 中重复实现

- **位置**：`internal/db/e2e_bootstrap.go:604-611` 与 `internal/db/e2e_init_guard.go:26-32`。
- **说明**：两处白名单/前缀当前完全一致（`schema_migrations`/`schema_sha256`/`app_secrets`/`e2e_init_state`/`roles`/`file_chunk_fts_*`/`file_chunk_vec_*`），但未复用同一 helper，后续若只改一处存在漂移风险；非当前功能缺陷。

### F-06（INFO）启动日志与 BROKEN 关闭路径的可观测性细节

- **位置**：`cmd/workbench/main.go:169-191`；`internal/server/e2e_init_guard.go:39-50`。
- **说明**：`slog.Info("server started", ...)` 位于监听前配置复核（185–189）与 `app.Run`（191）之前，且 `url` 固定为 `localhost` 未反映 `server.host`；另外 BROKEN 触发 `app.Shutdown` 后 `app.Run` 返回被 `iris.WithoutServerError(iris.ErrServerClosed)` 吞掉，`run()` 返回 nil（进程退出码 0）。设计与实现均声明“不强制进程退出语义”（§6.4），仅提示日志/退出码监控时需注意。

### F-07（INFO）Go 拒绝类测试未断言具体错误码，且无 `::1` 监听测试

- **位置**：`internal/db/e2e_bootstrap_test.go:106-138`；`internal/config/config_test.go:254-295`。
- **说明**：`TestOpenE2EFreshRejectsInvalid` 仅检查返回错误非 nil，无法区分 `db_identity_mismatch`、`e2e_existing_db_unsupported`、`db_preflight_wrote` 等错误码契约；`TestE2EConfigValidate` 校验 `::1` 合法但未覆盖实际监听，未能发现 F-01。

### 设计已披露偏差（继承自 `DEL-010` §6，不计为本轮新发现，仍待用户决定）

1. 既有库缺失 WAL/SHM 按可选处理（`e2e_bootstrap.go:906-918`）与遗留设计 `STAGE10_1A_2_E2E_HARNESS_DESIGN.md:650` fail closed 要求不一致；守卫异常退出遗留 WAL/SHM 时下次启动 `db_preflight_wrote` 失败且无自动恢复（§6.1/N-03）。
2. 目录/配置预检未采用 `dirfd`/`openat2` 逐级句柄校验，存在 TOCTOU 残余边界（§6.2）。
3. CLOSED 不变量仅接入 create/update/delete 用户 handler，`POST /api/admin/users/{id}/activate` 与 `PATCH /api/admin/users/{id}/features/{code}` 未接入（§6.3/N-02）。
4. BROKEN 通过 503 中间件 + Shutdown 回调 fail closed，未强制进程退出（§6.4）。
5. 空 `AdminSetupToken` 时 OPEN 本地窗口可无引导码初始化；校验失败不 latch（§6.5/F-03）。
6. 连接级 PRAGMA 依赖单连接不重建；重建后写 fail closed 且外键默认关闭；无重连测试（§6.6/F-05）。
7. 清理残留仅扫描 `WB_E2E_RUN_ID` 环境变量进程与端口，不检查 runRoot 存在与 DB/WAL/SHM/边车锁 fd；失败保留 runRoot 不单独使 `cleanupStatus` 失败；root 已退出不遍历子进程；Chrome 重写 environ 可漏检（§6.7/F-02）。
8. Mode A Vite 守卫为失败关闭型缓解而非绝对隔离；watcher 不接内核 inotify 溢出；same-PID 重启/TOCTOU 残余；复用现有 `frontend/dist`（§6.8）。
9. Chrome 缺少 `--disable-background-networking`/`--disable-component-update`/`--disable-sync`/`--remote-debugging-address=127.0.0.1`（含 `--no-sandbox`，§6.9）；`ai_stub.py` `/__stub/healthz` 无控制 token、`ThreadingHTTPServer` 无固定线程池、非流式仅基础 JSON（§6.9）；`ai_stub.py` host 允许 `::1`，Harness 固定 `127.0.0.1`。
10. 过时文档矛盾：`CHANGELOG.md:82` 已知边界与同条目第 76–77 行实现矛盾；`e2e_harness.py:12` 文件头仍称未实现完整状态机/Vite/AI stub（§6.11）。
11. 无 CI 文件/CI job；无独立 VM/容器长跑与人工桌面验收（§6.10）；`DEL-005` 中 SIGTERM 注入、runRoot 保留细节、cleanup.json 等为 `NOT COVERED`（无法由静态审查补齐）。

## 8. Manifest 治理一致性核对（只读，未修改 Manifest）

- `.project-execution/project-management/DELIVERABLE_MANIFEST.md` 实测 404 行 / 29642 字节 / SHA-256 `271ea46338345764f940ad02d22a69203fc3b581cca7fc91d38b36ac954c7700`。
- **`DEL-013`**：摘要表第 29 行状态 `NOT_CREATED`，详情第 336 行状态 `NOT_CREATED`，`Created At`/`Updated At` 为 `UNKNOWN`（第 342–343 行），路径 `.project-execution/stages/2026-12-23_pet-e2e-governance/review-reports/STAGE10-1_IMPLEMENTATION_REVIEW_PET_E2E_HARNESS_V1.md`；本轮审查开始前该文件不存在，与 `NOT_CREATED` 一致。
- **`DEL-014`**：第 30 行状态 `VERIFIED`，详情第 360 行 `VERIFIED`，第 397 行登记 35 行 / 3185 字节 / SHA-256 `cd877990e8d3f5f2b12964b0ade7a1d99594afa1f0313f3a1c664f7110d74c8f`，与实际文件实测完全一致。
- **`DEL-010`**：第 26 行与第 264 行状态 `ACCEPTED`（附注说明仅基于 `DEL-011` 设计复审 `PASS`，不代表用户验收），路径与第 394 行 243 行 / 40362 字节 / `d31bbc34…` 与实际一致；`Supersedes DEL-007 V2` 与 `DEL-007` 第 197 行 `Superseded By DEL-010 V3` 对称。
- **`DEL-011`**：第 27 行与第 288 行状态 `VERIFIED`，第 395 行 167 行 / 28394 字节 / `230e8aed…` 与实际一致；`Supersedes DEL-008 V2` 与 `DEL-008` 第 221 行对称。
- **`DEL-005`**：第 21 行与第 144 行状态 `VERIFIED`，第 389 行 68 行 / 7841 字节 / `c6ac9d44…` 与实际一致；注明为 Maintainer 执行记录、非独立审查。
- 阶段摘要数量/状态一致：`VERIFIED` 8 项（DEL-001/002/005/006/009/011/012/014）、`ACCEPTED` 1 项（DEL-010）、`ARCHIVED` 4 项（DEL-003/004/007/008）、`NOT_CREATED` 1 项（DEL-013），合计 14 项；第 385–397 行全部哈希锚点实测一致。
- 说明：本 Reviewer 未修改 Manifest；本报告创建后，`DEL-013` 的 `NOT_CREATED` 状态/登记/哈希更新需由 Maintainer 在授权范围内另行处理（本报告不代为更新）。

## 9. 总体结论与理由

**总体结论：`CONDITIONAL PASS`。**

### 9.1 理由

1. **设计契约总体符合**：`DEL-010` V3 §3/§4 所列的服务端 E2E 配置/显式文件复核、只读探针（v2 12 字段/nonce 常量时间/只读路由表）、DB 守卫状态机与 WAL/SHM/边车锁/umask/fd 契约、`OPEN` 白名单与 `app_secrets` 预写、`/api/set-password` 门禁与 latch 语义、启动恢复拆分（含 OPEN 跳过 RAG DDL）、CLOSED 不变量实际接入端点、连接级 PRAGMA、Harness 隔离/守卫/探针范围/清理状态机与 CLEAN 语义、Chrome 参数、AI local-stub 与集成，逐项核对与实现一致（含 V3 已披露偏差）；未发现 BLOCKER/HIGH、范围外改动或既有测试删除/弱化。
2. **存在需处理的条件/非阻塞发现**：1 项 MEDIUM（`::1` 允许配置但监听地址拼接非法，F-01）与 3 项 LOW（OPEN 其他公开路由写入审计/限流导致后续初始化 latch，F-02；控制 token 单测恒真，F-03；`websockets` 依赖与“仅标准库”表述矛盾未在 V3 记录，F-04）及 3 项 INFO（F-05～F-07）。这些不推翻主体符合性，但表明实现/测试/文档仍有需用户决定处理的缺口，故为有条件通过而非无条件 PASS。
3. **继承的设计偏差仍需用户逐项决定**：`DEL-010` §6/§8 列出的 WAL/SHM 缺失容忍与崩溃恢复、`activate`/`features` 未接入、空引导码窗口、PRAGMA 重连、清理残留 fd/子进程、Chrome/stub 偏差、过时文档与覆盖缺口等，本轮未整改，且无授权整改；其处置（整改或接受）属于用户决策。
4. **证据边界**：本审查为静态只读核对，**未运行任何测试/构建/服务/Chrome/Vite/stub 或数据库操作**；`DEL-005` 的 T-01～T-11 结果仅是 Maintainer 执行记录，**不是本 Reviewer 的独立验证**，本报告不对其通过结果作背书；遗留报告中的测试声明同理。

### 9.2 强制声明

- 本审查（含 `CONDITIONAL PASS` 结论）**不替代用户验收**，不构成对现有未提交实现的接受、设计批准、基线冻结、整改授权或任何追认；现有未提交实现的保留/整改/回退及验收由用户决定。
- 本审查**不授权整改、Commit、Push 或部署**；F-01～F-07 与继承偏差的整改需另行明确授权范围、文件清单与测试要求。
- `DEL-005` 测试结果非本 Reviewer 独立验证；本报告未复跑任何测试或服务。
- 本 Reviewer 仅新建本报告文件 `.project-execution/stages/2026-12-23_pet-e2e-governance/review-reports/STAGE10-1_IMPLEMENTATION_REVIEW_PET_E2E_HARNESS_V1.md`，未修改任何业务代码、测试、配置、遗留文档或治理文档（含 Manifest）；未执行 Git 写操作；未读取或输出 `.env`、真实密钥或凭据值。

（报告结束。）
