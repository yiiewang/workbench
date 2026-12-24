# RETROSPECTIVE DESIGN — 桌宠 E2E Harness 与 AI Local-Stub（V2）

> **文档标记：`RETROSPECTIVE DESIGN`（事后设计）**
> 说明：本设计在实现已经发生之后，依据遗留设计、遗留报告、当前未提交代码/测试及独立审查/验证结果反向整理；它不是事前批准的设计，不具有追溯性授权效力，也不能使既有未授权实施变为已授权实施。
>
> 日期：2026-12-23
> Stage ID：`stage10-1`
> Task ID：`TASK-001`
> Deliverable ID：`DEL-007`（V2）
> 版本关系：**Supersedes `DEL-003` V1**（V1 保留作历史追溯）；本 V2 针对 `DEL-004` V1 独立审查发现的 F-01～F-13 修订，待 `DEL-008` 独立复审。
> 依赖：`DEL-001`（现状调查 V1）、`DEL-004`（V1 设计审查报告）、`DEL-005`（验证执行报告 V1）

## 0. V1 审查发现处理对照

| 发现 | 级别 | 在 V2 中的处理 |
|---|---|---|
| F-01 既有 DB WAL/SHM 行为描述错误、崩溃重启路径遗漏 | HIGH | §3.1 区分 fresh 预检/既有库预检/授权后 `e2eOptionalWALSHMIdentity`/异常退出恢复限制；§4、§5.2、§6.1 补充影响与测试缺口 |
| F-02 清理残留/runRoot/DB fd 契约不一致 | MEDIUM | §3.2、§4 按实现准确定义 `CLEAN`、残留检查范围、runRoot 保留语义与 root 已退出/Chrome environ 重写缺口；§5.2、§6.7 记录 |
| F-03 `/api/set-password` 引导码与 latch 语义不准确 | MEDIUM | §3.1 说明 `AdminSetupToken` 仅非空时校验及空 token 本地窗口；区分 Step A/B 失败 latch 与校验失败不 latch；§5.2、§6.5 记录 |
| F-04 `OPEN` 状态 `app_secrets` 预写与白名单未说明 | MEDIUM | §3.1 明确 `OPEN` 启动期允许写入（`app_secrets`/`.token_secret` 迁移删除/目录创建）与表/前缀白名单；§5.2、§6 记录 |
| F-05 SQLite 连接级 PRAGMA 持久性与重连风险 | MEDIUM | §3.1、§4、§5.2、§6.6 补充 DSN、单连接池假设、连接替换失效模式与测试缺口 |
| F-06 与遗留设计的实现偏差未记录 | MEDIUM | §3.2、§3.3 按实际实现描述；§6.9 列出 Chrome 参数、stub `::1`、healthz token 等偏差 |
| F-07 Manifest 与 DEL-006 不一致 | MEDIUM | Maintainer 在审查后将 `DEL-004`/`DEL-006` 状态、路径与哈希登记到 Manifest（§1.3 记录）；V2 自身继续按 Manifest 登记；原 `DEL-004` 报告保留历史快照表述 |
| F-08 Mode B `route-probe` 仅单路由却被写成全量 | LOW | §3.2、§5.1、§5.2 明确仅 Mode A 全量逐条对比，Mode B 仅单路由探针 |
| F-09 `CHANGELOG.md` 与 Harness 文件头过时/矛盾 | LOW | §6.11 记录具体位置与矛盾；V2 不修改这些文件（无授权） |
| F-10 `inbox_audit.go`/`mail_test.go` 被误记为未跟踪 | LOW | §6.12 给出只读核实事实（已跟踪、工作树干净、位于 `f02cc7c`）；`DEL-001` V1 历史 `UNKNOWN` 保留不改 |
| F-11 缺少输入版本哈希、R9 不一致未给实际值 | LOW | §1.2 补齐输入版本行数/字节/SHA-256 与 R9/当前路径、HEAD 实际值 |
| F-12 测试设计缺少用例级追溯与覆盖缺口 | LOW | §5.1 用例级矩阵、§5.2 显式覆盖缺口、§5.3 实际执行结果 |
| F-13 架构细节未展开 | INFO | §3.1 补充 `sqlitevec.AutoChecked`、`NewAssembleOnly`、`RunStartupRecovery` OPEN 仍执行装配、`DB.Close`、`umask` 进程级副作用、`e2eGuardMiddleware`/路径匹配等 |

## 1. 补写原因、依据、输入版本与缺失流程

### 1.1 补写原因与版本说明

- **补写原因**：当前工作树存在未提交实现（遗留阶段 10.1A-2 Phase 0/Phase 1、10.1B），早于 Project Execution Skill 在本项目启用，未经过本 Skill 的设计审查、用户批准、实施授权等门禁；按 `references/retrospective-governance.md` 建立事后设计供审查。
- **V2 修订原因**：`DEL-004` V1 独立审查（`RETROSPECTIVE DESIGN REVIEW`）对 `DEL-003` V1 给出 `CONDITIONAL PASS`（0 BLOCKER / 1 HIGH / 6 MEDIUM / 5 LOW / 1 INFO），要求在另行授权下修正设计并重新送审；本 V2 依据 `DEC-20261223-005` 编写。
- **未变更定位**：本设计仍为事后设计；测试通过、设计审查通过（含 CONDITIONAL PASS）均不构成对原未提交实现的追溯授权或用户验收。

### 1.2 输入版本锚点

| 输入文档 | 状态 | 大小 / 行数 | SHA-256 |
|---|---|---|---|
| `frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_DESIGN.md`（遗留设计） | 已跟踪（HEAD） | 371278 字节 / 1580 行 | `75d861439bad8930ce1844a2c2e257b88d0bdd71ff83c70b65a87d5ffe146729` |
| `frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW_R9.md` | 已跟踪（HEAD） | 9374 字节 | `3ff4f304265e7cc340dbff139e14b1fa95bc462ae4dfe73400b4b5148708366d` |
| `frontend/src/pet2d/docs/STAGE10_1A_1_TEST_INFRASTRUCTURE_INVESTIGATION.md` | 已跟踪（HEAD） | 46429 字节 / 409 行 | `bf3e32ec9027c5a65a7f0a99463eee1615a90517981a1c88a2d24db8e7d20760` |
| `frontend/src/pet2d/docs/STAGE10_1A_2_PHASE0_SERVER_IMPLEMENTATION_REPORT.md` | 未跟踪 | 5609 字节 | `9358c876121406043a22effbde632fc7d9d30f03ca29b8ada063709ecbf45ea3` |
| `frontend/src/pet2d/docs/STAGE10_1A_2_PHASE1_STRICT_GUARD_AND_CANCELLATION_REPORT.md` | 未跟踪 | 11191 字节 | `02eb20714f12eae3fa9e09c8301451a334a85aa7680355e030819b75de08f946` |
| `frontend/src/pet2d/docs/STAGE10_1B_AI_LOCAL_STUB_DESIGN.md` | 未跟踪 | 47915 字节 | `d9dbf4e4fb9daa30439f266bb966ce4343b8b6dee0ea65c2a1e17a9fa0d54453` |
| `frontend/src/pet2d/docs/STAGE10_1B_AI_LOCAL_STUB_IMPLEMENTATION_REPORT.md` | 未跟踪 | 4629 字节 | `fea7f8467701e5248c64a6457acfd08cc7cd9c095995c96a3938d0a96f852ebe` |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/discovery/STAGE10-1_DISCOVERY_PET_E2E_HARNESS_V1.md`（DEL-001） | 已创建（VERIFIED） | 8922 字节 / 91 行 | `5305f311c5bdaa8e49b27c9c777995a413d90b7ee3d2df8b75ec8f50ed77c11a` |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/decisions/STAGE10-1_DECISION_RECORD_RETROSPECTIVE_SCOPE_V1.md`（DEL-002） | 已创建（VERIFIED） | 4605 字节 / 52 行 | `fe7e9e8a9600a7b9c40ad000d9639e440a033a5bfda4279e3117e1d704a22a4f` |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/design/STAGE10-1_DESIGN_PET_E2E_HARNESS_V1.md`（DEL-003） | 已被本 V2 替代（历史） | 13789 字节 / 121 行 | `9ffde36e1f67a9777c5df0b9fa40a41ede32024ef5f96a1b9b852d76690dcc5a` |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/review-reports/STAGE10-1_DESIGN_REVIEW_PET_E2E_HARNESS_V1.md`（DEL-004） | 历史审查（CONDITIONAL PASS） | 35135 字节 / 248 行 | `f8d795a0d1e49f8d85e7ae70b927db95690bbf876f9250519a4f34e9954de5af` |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/test-reports/STAGE10-1_TEST_REPORT_PET_E2E_HARNESS_V1.md`（DEL-005） | 已创建（VERIFIED） | 7841 字节 / 68 行 | `c6ac9d4421c927dc868866b6bdf1075d3ba0c02e8dec52e6d828d4851fcd3785` |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/decisions/STAGE10-1_DECISION_RECORD_REVIEW_AND_VERIFICATION_V1.md`（DEL-006） | 已创建（VERIFIED） | 4334 字节 / 52 行 | `f6f5a4f30abcae85fad4ed38a60e29b19c13c054ce9bf378d89c29a555eb4600` |

- **当前基线**：路径 `/data/workspace/workbench`；分支 `main`；HEAD `92608f0a7022cbcf42a007358d3241fa03601e35`；工作树含 10 个已跟踪文件修改（+578/-51）及既有未跟踪实现/测试/遗留报告。
- **R9 基线差异**：`STAGE10_1A_2_E2E_HARNESS_REVIEW_R9.md:5,14` 记录路径 `/data/workspace/tmp/workbench`、HEAD `9bb61b303d2faeb636e6115ebbd3e22480e29d65`、12 个未跟踪文档 / 0 个 tracked 修改；与当前路径/HEAD/工作树不同，R9 所述设计哈希 `75d86143…` 与遗留设计文件一致。
- **未提交实现规模**（静态核对）：`internal/db/e2e_bootstrap.go`（918 行）、`e2e_bootstrap_test.go`（342）、`e2e_init_guard.go`（488）、`e2e_init_guard_test.go`（143）；`internal/server/e2e_init_guard.go`（149）、`e2e_init_guard_test.go`（189）、`e2e_probe.go`（325）、`e2e_probe_test.go`（160）；`frontend/tests/pet/stage10_1a/` 8 个文件（`e2e_harness.py` 3075 行、`ai_stub.py` 447 行、`vite-runtime-guard.mjs` 744 行等）；31 个 `*.up.sql` 按字典序原样拼接 SHA-256 复算为 `cc3ac983b43ec8d4ec22ae29a337577e8a503b0861f0a119f982e162d0659e50`（与 `internal/db/e2e_bootstrap.go` 常量一致）。

### 1.3 流程状态与缺失产物

- 本 Skill 下事前设计批准、用户实施授权、独立实施审查、用户验收、基线记录均不存在（`NOT_CREATED` 或发生在遗留流程之外）。
- 10.1A-2 遗留 R9 记录设计 PASS，但明确所有实现验收仍为 `UNKNOWN（IMPLEMENTATION PREREQUISITE）`。
- 10.1B 遗留设计要求人工批准后实施，实施报告称“已批准实施”，实际审批记录未找到，状态 `UNKNOWN`。
- 本阶段已发生：`DEL-004` 独立设计审查（V1，`CONDITIONAL PASS`）；`DEL-005` 验证执行（Maintainer 执行，非独立审查，T-01～T-11 见 §5.3）；`F-07` 所述 Manifest 状态已在审查后由 Maintainer 更新为 `DEL-004`/`DEL-006` 等 `VERIFIED` 并记录哈希。
- 仍未发生：本 V2 的独立复审（`DEL-008`）、独立实施审查、用户验收、基线冻结。

## 2. 目标、非目标、范围与禁止事项

### 2.1 目标

- 为桌宠（Living Pet）建立可复现、隔离、失败关闭的 E2E 测试前置与 Harness：
  1. 服务端 E2E 配置、只读身份/路由探针、受控 DB 初始化守卫；
  2. 测试 Harness 的进程/环境/端口/文件描述符隔离、Vite 冻结配置与运行时守卫、Chrome CDP 真实登录 UI 验收、统一取消/清理状态机；
  3. 仅替代外部 LLM 上游的本地 loopback AI Local-Stub 及 Harness 集成。
- 保持生产默认路径行为兼容：未启用 E2E 配置时 legacy 启动、迁移、调度与 AI 行为不变。

### 2.2 非目标

- 不提供浏览器/OS 级绝对隔离；不把本地 Harness 当作生产安全边界。
- 未定：是否接入 CI job、是否实现独立 VM/容器长跑与人工桌面验收。
- 不修改生产 `config.yaml`、真实 `.env`、外部 AI 凭据与 CI 配置（当前无 CI 文件）。

### 2.3 范围

- 服务端：`cmd/workbench/main.go`、`internal/config/**`、`internal/db/**`、`internal/server/**`、`internal/sqlitevec/vec.go`（未提交部分）。
- 测试与 Harness：`frontend/tests/pet/stage10_1a/**`（未跟踪）。
- 文档与记录：`CHANGELOG.md` 未提交条目；遗留阶段报告（不迁移、不改写）。
- 本追溯治理产物：`.project-execution/project-management/DELIVERABLE_MANIFEST.md`、`.project-execution/stages/2026-12-23_pet-e2e-governance/**`。

### 2.4 禁止事项（当前）

- 未经用户明确范围和授权：不得修改/删除/回滚现有未提交实现，不得新增功能代码或测试，不得迁移/重命名遗留文档。
- 始终需要单独授权：Git Commit、Git Push、部署。

## 3. 现有实现架构与数据/状态契约

### 3.1 服务端 E2E 前置（Phase 0）

- **配置**：`server.host`（监听地址，空保持全接口兼容）；`server.e2e` 启用时要求 loopback host（`127.0.0.1`/`::1`）、64 位 hex nonce、`run_id`、`init_guard=true`、预期 DB 与父目录 dev/ino，否则启动 fail-fast；显式配置文件需为规范绝对路径常规文件 0600，并在监听前复核 SHA-256 未变。
- **只读探针**：仅 `server.e2e.enabled=true` 时注册 `/api/__e2e/routes`、`/api/__e2e/route-probe`、`/api/__e2e/identity`（identity v2 固定 12 字段）；`X-E2E-Nonce` 常量时间校验、不回显 nonce；基于 `ctx.Application().GetRoutesReadOnly()` 只读路由表，不执行 handler、不读写业务 DB。
- **DB 初始化守卫**：`OpenE2EFresh` / `OpenE2EVerified` 管理 `e2e_init_state`：
  - 状态：`OPEN`（无用户/无业务数据，待初始化）→ Step A 事务 CAS `INITIALIZING` → Step B 单事务写入初始组织/管理员/成员/功能种子并转 `CLOSED`；`INITIALIZING` 启动时条件持久化 `BROKEN` 后拒绝启动；`BROKEN`/缺失/损坏/旧库 fail closed 且不迁移。
  - **WAL/SHM 三态行为（实现精确语义）**：
    | 阶段 | 条件 | 实际行为 |
    |---|---|---|
    | Fresh 预检（`e2eCheckFileIdentity(..., true)`） | DB 身份/权限不符；存在任何预存 `-wal`/`-shm`/`-journal` | fail closed（`db_preflight_wrote: unexpected ... before open`） |
    | Fresh 只读预检期间 | 预检过程中出现 `-wal`/`-shm`/`-journal`；存在非 `sqlite_%` 用户表 | fail closed（`db_preflight_wrote` / `db_preflight_failed`） |
    | Fresh 提交后 | `-wal`/`-shm` 非 regular 0600/nlink=1/同 UID，或 main/WAL/SHM 各自 fd 数不为 1 | fail closed（`db_wal_identity_mismatch`）；成功后记录 WAL/SHM dev/ino |
    | 既有库预检（`OpenE2EVerified` 调 `e2eCheckFileIdentity(..., false)`） | 存在**任何**预存 `-wal`/`-shm`/`-journal`（包括合法 0600 文件） | fail closed（`db_preflight_wrote: unexpected ... before open`） |
    | 既有库状态校验 + `e2eAuthorizeServing` 之后 | `e2eOptionalWALSHMIdentity`：WAL/SHM 缺失 | 返回 `(0,0,nil)`，按可选处理（不失败） |
    | 同上 | WAL/SHM 存在 | 要求 regular 0600/nlink=1/同 UID，否则 `db_wal_identity_mismatch` |
  - **异常退出恢复限制（F-01）**：守卫进程若被强杀/异常退出并遗留 `-wal`/`-shm`，下次同一既有库启动会在开库前被 `db_preflight_wrote` 拒绝，不会自动清理或恢复；仅无残留 WAL/SHM 的既有库可重启。遗留设计本身要求“预存 WAL/SHM fail closed”，但当前未提供崩溃后的恢复路径；是否需要恢复策略/测试列为待用户决定整改项。
  - **`OPEN` 状态允许的启动期写入与白名单（F-04）**：`cmd/workbench/main.go` 在 `OpenE2EVerified` 之后、`server.NewAssembleOnly` 之前调用 `LoadOrCreateSecret("token", staticDir/.token_secret)`：若 `app_secrets` 无记录，可能读取旧 `.token_secret` 并 `INSERT INTO app_secrets` 后删除旧文件，或无旧文件时生成 32 字节随机密钥并写入 `app_secrets`；`NewAssembleOnly` 创建 `static_dir`（0755）与 `_admin`（0755）目录。`e2eValidateOpenData` / `e2eIsMetaTable` 将 `schema_migrations`、`schema_sha256`、`app_secrets`、`e2e_init_state`、`roles` 及 `file_chunk_fts_*`/`file_chunk_vec_*` 影子表列白名单；`roles` 需精确匹配种子；其余业务表必须为空。
  - `umask 0077`：`e2eEnsureUmask` 是进程级 `sync.Once` + `syscall.Umask(0o077)`，设置后对该进程后续所有文件创建持续生效，不限于 DB 文件。
  - 边车锁：`e2e-open.lock`（`O_NOFOLLOW`、0600、nlink=1、同 UID、inode 不同于 DB、`flock LOCK_EX|LOCK_NB`）；`DB.Close()` 释放 flock 并关闭锁文件。
  - `sqlitevec.AutoChecked()`：`sync.Once` 进程级注册 sqlite-vec 扩展并返回 `sqlite3_auto_extension` 失败错误；`OpenE2EFresh`/`openE2EExisting` 使用 checked 版本（legacy `Open` 使用 `Auto()` 忽略返回值）。
- **初始化门禁（`/api/set-password`）**：
  - 启用 E2E guard 时进入 `handleSetPasswordE2E`：要求守卫 enabled、非 BROKEN、状态为 `OPEN`；仅在 `cfg.Auth.AdminSetupToken != ""` 时以常量时间比较校验引导码；`E2EConfig.Validate` 不要求 `AdminSetupToken` 非空，`cmd/workbench/main.go` 在 token 为空且无用户时仅打印告警。因此 E2E 启用且未配置引导码时，本地调用者在 `OPEN` 状态下可不带引导码触发初始化（本地窗口）；是否强制要求非空引导码列入待用户决定项。
  - latch 语义：仅 `E2EInitStepA` 失败或 `E2EInitStepB` 失败调用 `latchE2EGuardBroken()`（状态置 `BROKEN`、仅首次触发 `e2eShutdown` 回调、此后全局 503）；错误引导码、`orgId` 为空、密码哈希失败等校验错误直接返回，**不 latch**，状态保持 `OPEN`。
  - `BROKEN` 中间件在每次 `App()` 调用时 `app.Use(s.e2eGuardMiddleware())`；`e2ePathMatches` 只按段处理 `{...}` 参数。
- **启动恢复拆分**：`New` 拆为 `NewAssembleOnly`（创建 static/`_admin` 目录并构造 Server/app，不写 DB/不起后台任务）+ `RunStartupRecovery`；`OPEN` 跳过 `MarkInterruptedRuns`、legacy 迁移、审计/过程数据清理、调度器启动，但仍执行 `initMCPTools`、`initCodeSandbox`、`notify.SubscribeEmailNotifier`（调度仅在非 `openGuard` 时启动）；`CLOSED` 执行 `MarkInterruptedRuns` 与清理；legacy 行为不变。`MarkInterruptedRuns` 为导出包装。
- **运行期不变量**：`POST/PATCH/DELETE /api/admin/users*` 复验 `CLOSED` 组织/管理员不变量，违反即 latch `BROKEN` 并返回 503；E2E 守卫启用时跳过 `/api/set-password` 审计写入以避免初始化前写审计表。
- **连接级 PRAGMA 契约与风险（F-05）**：守卫 DSN 为 `file:<path>?mode=rw&_query_only=1&_txlock=immediate&_busy_timeout=5000`（不含 `_foreign_keys=on`），`sql.DB` 设置 `MaxOpenConns=1`、`MaxIdleConns=1`、`ConnMaxLifetime=0`、`ConnMaxIdleTime=0`；打开后在 pinned `*sql.Conn` 上执行 `PRAGMA query_only=0`、`PRAGMA foreign_keys=ON`、读回校验与 `PRAGMA foreign_key_check`，随后 `conn.Close()` 将连接归还池中。实现依赖底层连接不被 `database/sql` 重建：若连接因驱动错误重建，新连接回到 `_query_only=1`（写操作 fail closed）且 `foreign_keys` 默认关闭；legacy `db.Open` DSN 明确使用 `_foreign_keys=on`。

### 3.2 测试 Harness（Phase 1）

- **Mode A / Mode B**：随机端口、最小环境变量、`runRoot(0700)` 隔离目录、PID+starttime/UID/cmdline/cwd/environ/socket 全持有者校验；Mode A 生成只读冻结 `vite.config.frozen.mjs`，以 Node `--import` preload 加载 `vite-runtime-guard.mjs` 与 ESM loader `vite-guard-loader.mjs`，测试专用插件 `vite_e2e_plugin.mjs` 只允许 `/api` 代理到本次 Go 后端。
- **守卫与身份**：清单/配置/包树/清单文件 SHA-256 校验；FS 白名单、未授权子进程/Worker/非 loopback 网络拦截；`fs.watch` + inotify fdinfo 覆盖核验 + 看门狗/心跳/延迟/周期全量哈希；`/__e2e/vite-identity` 字段/摘要/心跳/nonce 格式校验；经 Vite 代理的 identity 与直连 Go 一致并带代理 token 头。
- **路由探针覆盖范围（F-08）**：全量 `/api` 路由逐条 `route-probe` 对比（direct 与经 Vite 代理比较 `matchedPattern/routeID/probeSignature`、代理 token 头、未知 `/api` 不回落 HTML）仅在 **Mode A** 的 `verify_vite_proxy_identity` 中执行（遗留报告记录 103 条路由，实际数量以当次路由表为准）；**Mode B** 的 `verify_route_probe` 仅校验 `/api/__e2e/routes` 的 `routeSetHash` 为 64 位且 `routes` 非空，并探测单条 `/api/__e2e/identity`，不执行全量对比。
- **Chrome CDP**：无头 Chrome、runRoot 内独立 profile/HOME/XDG；实际启动参数为 `--headless=new --no-sandbox --disable-gpu --disable-dev-shm-usage --no-first-run --no-default-browser-check --remote-debugging-port=<port> --user-data-dir=<profile> --window-size=1280,900 about:blank`（与遗留设计参数差异见 §6.9）；CDP socket 持有者全部为 Chrome 进程树成员；加载真实登录页、原生 setter 输入并真实点击提交、断言 token 写入 `localStorage` 与请求/无 Console error。
- **取消/清理状态机**：`RunState = RUNNING → ABORT_REQUESTED → ABORTED → CLEANUP → DESTROYED`，失败终态 `CLEANUP_FAILED`；abort 不可逆并递增 epoch；在途写请求标 `OUTCOME_UNKNOWN`（按 method/path/epoch 去重），未发送写标 `NOT_SENT`；abort 后拒绝新写请求与 GET 探测；连接 shutdown 中断阻塞请求；信号首次触发 abort、清理阶段忽略重复信号。
- **清理与 `CLEAN` 语义（F-02，按实现）**：
  - `verify_cleanup_residual` 仅扫描 `/proc/*/environ` 含 `WB_E2E_RUN_ID=<runId>` 的进程与 backend/CDP/ai-stub/Vite 监听端口；`residual.clean = 无残留进程且无残留端口`；**不检查 runRoot 是否存在、不检查 DB/WAL/SHM/边车锁 fd 是否释放**。
  - `cleanupStatus = CLEAN` 当且仅当 `residual.clean` 且 Chrome/Vite/AI stub/后端清理结果均为 `terminated` 且 `terminationVerified`；清理完成时（无论成功/失败）若 runRoot 仍存在则写入 `runRoot/artifacts/cleanup.json`。仅当 `exit_code==0 && !keep` 才删除 runRoot；失败时保留 runRoot 并记录 `runRootPreserved`，但**保留 runRoot 本身不使 `cleanupStatus` 变为失败**，因此可能出现“失败保留现场且 `cleanupStatus=CLEAN`”。
  - 已知缺口：`cleanup_process_tree` 在 root 进程已不存活时直接返回 `terminated=true`/`terminationVerified=true`，不遍历其子进程；Harness 已记录 Chrome 子进程会重写 `/proc/pid/environ`，故 `find_procs_with_env` 残留扫描可能漏检已被重新挂靠的 Chrome 子进程；DB/WAL/SHM/边车锁 fd 释放核验未实现（遗留设计要求该核验）。

### 3.3 AI Local-Stub（10.1B）

- `ai_stub.py`：`--host` 仅允许 `127.0.0.1` 或 `::1`（Harness 启动时固定传 `--host 127.0.0.1`）；OpenAI 兼容 `/v1/chat/completions`；支持 `stream=true` SSE 与 `stream=false` JSON；场景队列 `normal/empty-stream/empty-content/error/timeout/slow/cancel-ready`；控制面 `/__stub/healthz`（只读、**不校验控制 token**）、`/__stub/scenario` 与 `/__stub/state`（通过 `<runRoot>/ai-stub.control` 0600 文件校验控制 token）；统计 `totalRequests/invalidRequests/activeRequests/maxConcurrent/canceledRequests/statusCounts/scenarioCounts/lastRequest`；日志仅记录脱敏元数据；使用 `ThreadingHTTPServer`，未实现固定线程池上限。
- Harness 集成：`--ai-mode` / `WB_E2E_AI_MODE` 仅允许 `off`/`local-stub`（`real`/未知拒绝）；临时配置显式关闭 tools/thinking/memory_extract/embedding/mcp/code；`preflight_ai_config` 拒绝 `${AI_*}`、`https://`、非 loopback/非唯一 gateway；stub 作为受管进程复制到 `<runRoot>/ai-stub.py`、最小 env、`WB_E2E_ROLE=ai-stub`，校验健康/PID/UID/cmdline/cwd/environ/socket 归属并纳入清理与残留扫描。

## 4. 并发、一致性、持久化与恢复要求

- SQLite 守卫事务使用 `BEGIN IMMEDIATE`；Step A/B 通过单事务 CAS 保证状态迁移原子性；Step A/B 事务/状态失败与 CLOSED 不变量违反 latch `BROKEN` 并 fail closed（503 + Shutdown 回调一次）；引导码错误、参数校验失败、哈希失败不 latch，保持 `OPEN`。
- `OPEN` 允许的写入仅限 §3.1 白名单元表/影子表与目录创建（含 `app_secrets` token secret 生成或旧 `.token_secret` 迁移删除）；其余业务表为空校验失败即拒绝启动。
- WAL/SHM/边车锁/umask/fd 唯一性契约按 §3.1 表格执行；**异常退出遗留 WAL/SHM 时下次启动 fail closed，无自动恢复**；`dirfd/openat2` 逐级校验未采用。
- 连接级 `query_only`/`foreign_keys` PRAGMA 依赖单连接池不重建底层连接；若重建则回落到 DSN 默认值（写 fail closed、外键关闭），见 §3.1。
- 清理状态机保证 abort 不可逆、过期 epoch 写请求被拒、在途结果不确定标记 `OUTCOME_UNKNOWN` 且不自动重试初始化、不复用 DB/runRoot。
- 清理契约按 §3.2：残留检查仅覆盖带 `WB_E2E_RUN_ID` 的进程与监听端口，不含 runRoot/fd 核验；失败保留 runRoot 不单独导致 `cleanupStatus` 失败；root 已退出时不遍历子进程，Chrome 重写 environ 可被残留扫描漏检。
- 其他限制：CLOSED 不变量未覆盖所有可能修改初始组织/成员关系的入口；`BROKEN` 不强制退出进程（通过 503 中间件 + Shutdown 回调 fail closed）。

## 5. 测试设计（用例级追溯、覆盖缺口与执行结果）

### 5.1 设计契约 → 测试用例矩阵

| 契约 / 验收项 | 测试文件与用例 | 用例覆盖 | 执行状态（DEL-005） |
|---|---|---|---|
| E2E 配置校验、显式文件/未变更复核 | `internal/config/config_test.go`：`TestE2EConfigValidate`、`TestLoad_E2EMerge`、`TestLoadWithRawAndExplicitE2EFile`、`TestVerifyExplicitE2EFileUnchanged` | 覆盖 | `PASS`（T-01） |
| Fresh 初始化、非法输入拒绝、WAL/SHM/锁身份 | `internal/db/e2e_bootstrap_test.go`：`TestOpenE2EFreshBootstrap`、`TestOpenE2EFreshRejectsInvalid`、`TestE2EFreshWALSHMLockIdentity` | 覆盖 | `PASS`（T-01） |
| 既有库 OPEN/CLOSED/INITIALIZING/BROKEN/旧库拒绝/畸形 WAL-SHM | 同文件：`TestOpenE2EVerifiedReopenOpen`、`TestOpenE2EVerifiedClosed`、`TestOpenE2EVerifiedInitializingPersistsBroken`、`TestOpenE2EVerifiedBrokenRefused`、`TestOpenE2EVerifiedRejectsMalformedWALSHM`、`TestOpenE2EVerifiedLegacyDBFailsClosedWithoutMigration` | 覆盖；合法预存 WAL/SHM 重启缺口见 §5.2 | `PASS`（T-01） |
| 初始化 Step A/B 事务、DBTX、BEGIN IMMEDIATE | `internal/db/e2e_init_guard_test.go`：`TestE2EInitStepAB`、`TestE2EInitStepBRequiresInitializing`、`TestE2EInitTxHelpers`、`TestE2EConnBeginTxIsImmediate` | 覆盖 | `PASS`（T-01） |
| 只读探针 routes/identity | `internal/server/e2e_probe_test.go`：`TestE2ERouteDiscoveryAndProbe`、`TestE2EIdentityProbe` | 覆盖 | `PASS`（T-01） |
| set-password 门禁、BROKEN 请求拒绝/单次 Shutdown、CLOSED 不变量 | `internal/server/e2e_init_guard_test.go`：`TestE2EInitGuardSetPasswordFlow`、`TestE2EInitGuardBrokenBlocksRequests`、`TestE2EValidateClosedInitDetectsViolation`、`TestE2EInitGuardBrokenInvokesShutdownOnce` | 覆盖；空引导码/校验失败分支缺口见 §5.2 | `PASS`（T-01） |
| Harness 状态机/配置扫描/Vite 守卫/stub 预检 | Python 21 项：`test_ai_local_stub.py`（7：preflight 正反例/端口复用/控制 token/场景参数）、`test_harness_state_machine.py`（8：abort 转换与 epoch、`CLEANUP_FAILED` 终态、在途写 `OUTCOME_UNKNOWN`、abort 后拒绝写、配置静态扫描/动态 import/清单哈希/递归依赖）、`test_vite_guard_contract.py`（6：允许根内读、越界 import/FS 读拦截、冻结配置篡改、网络与 spawn 拦截） | 覆盖 | `PASS`（T-02） |
| Harness 集成场景 | `frontend/tests/pet/stage10_1a/e2e_harness.py`：Mode B off/local-stub、Mode A off/local-stub、`--fault-inject vite-config/runtime-abort`、`--timeout 0.001`、`--ai-mode real` 拒绝 | 覆盖主路径；SIGTERM 注入等见 §5.2 | `PASS`（T-03～T-11，见 §5.3） |
| Go 全量回归 | `go test -tags sqlite_fts5 ./... -count=1` | 覆盖 | `PASS`（T-01） |

### 5.2 覆盖缺口（显式 `NOT COVERED` / 待补测试）

1. 合法 0600 预存 WAL/SHM 的既有库重启，以及守卫进程被 SIGKILL/异常退出遗留 WAL/SHM 后的重启行为（F-01）。
2. E2E 启用且 `auth.admin_setup_token` 为空时 `/api/set-password` 初始化窗口、是否应配置校验 fail-fast（F-03）。
3. `OPEN` 状态下 `app_secrets` 写入、旧 `.token_secret` 迁移删除及除白名单外任意预初始化写入拒绝的直接测试（F-04）。
4. 连接池底层连接重建后 `PRAGMA query_only`/`foreign_keys` 读回与写入行为（F-05）。
5. 清理后 DB/WAL/SHM/边车锁 fd 释放核验、root 已不存活时 Chrome 子进程树清理、Chrome 重写 environ 后的残留扫描（F-02）。
6. Chrome 缺失的遗留设计参数（后台网络/组件更新/同步/`--remote-debugging-address`）验证（F-06）。
7. Mode B 全量路由对比（当前设计仅 Mode A 全量；Mode B 为单路由探针）（F-08）。
8. `/api/set-password` 各校验失败分支（空 `orgId`、哈希失败等）不 latch 的显式单测/集成断言；Harness `phase_i_initialize` 仅覆盖错误 setupToken 保持 `OPEN`。
9. SIGTERM 注入清理、runRoot 保留与 `artifacts/cleanup.json` 细项、独立临时 VM/容器长跑、人工桌面验收、CI 三 job；`DEL-005` 已标 `NOT COVERED/UNKNOWN`。

### 5.3 当前实际执行证据（`DEL-005`，非独立审查）

- 环境：`main` / `92608f0a7022cbcf42a007358d3241fa03601e35` 脏工作树（10 个修改文件 +578/-51 + 未跟踪实现/测试）；Go 1.25.0、Python 3.11.13、Node 22.18.0、Chrome 146.0.7680.80。
- 实际执行并达到预期：`go test -tags sqlite_fts5 ./... -count=1`（9 包 `ok`）；Python 单测 21 项 `OK`；`go build`；Harness Mode B off 13/13、B local-stub 14/14、Mode A off 17/17、Mode A local-stub 18/18、`vite-config` 故障注入检出并被清理、`runtime-abort` 与 `--timeout 0.001` 预期失败且清理 `CLEAN`、`--ai-mode real` 拒绝。
- 未覆盖项、日志路径与完整命令记录见 `DEL-005`（不被本设计替代）；本设计只引用其结果，不将 `DEL-005` 表述为独立实施审查或用户验收。

### 5.4 验收标准（后续独立验证/实施审查）

- 上表所有适用场景须在当前工作树实际执行并记录命令/环境/输出；§5.2 缺口须补测或由用户明确接受为已知限制；任何 `UNKNOWN`/`NOT COVERED` 不得表述为通过。
- 独立实施审查需确认实现与（经独立复审的）追溯设计一致、测试有效且无回归/越权/一致性风险；通过后仍由用户决定验收及现有未提交实现处置。

## 6. 已知偏差、限制与 UNKNOWN

1. **WAL/SHM 预存与崩溃恢复（F-01）**：fresh 与既有库预检均拒绝任何预存 `-wal`/`-shm`/`-journal`（含合法 0600）；实现仅在看库后 `e2eOptionalWALSHMIdentity` 对缺失容忍、对存在做身份校验；守卫异常退出遗留 WAL/SHM 会导致下次启动 `db_preflight_wrote` 失败，无自动恢复。与遗留设计“预存 fail closed”一致，但崩溃恢复路径未解决，需用户决定整改。
2. 目录预检未使用 `dirfd`/`openat2` 逐级句柄校验（TOCTOU 残余边界）。
3. 运行期 CLOSED 不变量仅接入管理员用户写操作，其他可能改变初始组织/成员关系的入口未逐一接入。
4. `BROKEN` 通过 503 中间件 + Shutdown 回调 fail closed，未强制进程退出语义。
5. **空 `AdminSetupToken` 窗口（F-03）**：E2E 配置校验不强制非空；仅 token 非空时校验；空 token 时 `OPEN` 本地初始化无需正确引导码；校验失败不 latch（仅 Step A/B 与 CLOSED 不变量违反 latch）。是否整改（配置 fail-fast 或记录接受）待用户决定。
6. **连接级 PRAGMA 持久性（F-05）**：DSN `_query_only=1`、无 `_foreign_keys=on`；依赖单连接池不重建底层连接；重建后写 fail closed 且外键关闭；无重连测试。
7. **清理契约缺口（F-02）**：残留扫描仅查 `WB_E2E_RUN_ID` 进程与端口，不查 runRoot 与 DB/WAL/SHM/边车锁 fd；失败保留 runRoot 不使 `cleanupStatus` 失败；root 已死不遍历子进程；Chrome 重写 environ 可被 env 扫描漏检。
8. Mode A Vite 守卫为失败关闭型缓解而非绝对隔离：FS 按根目录白名单、Worker 通过继承 preload、同 UID/root 恶意主体不在威胁模型；watcher 无法直接接入内核 inotify 溢出事件，依赖周期全量校验兜底；same-PID 内部重启与 OS 检查到请求发送的 TOCTOU 无法原子消除；Mode A 仍使用现有预构建 `frontend/dist` 构建 Go 二进制。
9. **Chrome/AI stub 偏差（F-06）**：Chrome 参数缺少遗留设计的 `--disable-background-networking`、`--disable-component-update`、`--disable-sync`、`--remote-debugging-address=127.0.0.1`，并含 `--no-sandbox`；`ai_stub.py` 自身允许 `::1`（Harness 固定 `127.0.0.1`）；`/__stub/healthz` 无控制 token（仅 `/__stub/state`、`/__stub/scenario` 校验）；遗留 10.1B 设计曾写控制 token 可选；stub 未实现固定线程池上限、非流式仅返回基础 JSON、`/api/ai/chat` 客户端断开不取消后台 run 的源码语义未改动。
10. 无 CI 文件/未启用 CI job；独立临时 VM/容器长跑与人工桌面验收未执行（`UNKNOWN`）。
11. **文档不一致（F-09）**：`CHANGELOG.md:82` 的“已知边界（UNKNOWN）”称 Vite guard 未实现递归 node_modules 内容哈希、动态 import 与 FS 读取白名单、Worker fs/import 隔离，与当前实现及同文件后续条目矛盾；`frontend/tests/pet/stage10_1a/e2e_harness.py:12` 文件头仍写“尚未实现完整取消状态机与 Vite/AI stub”。V2 设计未修改这些文件（无授权），列为待决定整改项。
12. **`inbox_audit.go` / `mail_test.go`（F-10）**：经只读核实两文件存在、已被 Git 跟踪且工作树干净，最近提交 `f02cc7c feat(inbox): standalone inbox and run evidence page`；遗留 Phase 1 报告称其为“既有未跟踪改动”不准确。`DEL-001` V1 中历史 `UNKNOWN` 记录保留不改（修改其它已提交产物无授权）。
13. 遗留 R9 路径/HEAD 不一致实际值见 §1.2；10.1B 审批记录缺失/不可核实（`UNKNOWN`）。
14. Manifest 在 `DEL-004` 审查时尚未反映 `DEL-006` 已创建（F-07）；Maintainer 已于审查后更新 Manifest（`DEL-004`/`DEL-006` 为 `VERIFIED` 并含哈希）；`DEL-004` 报告中的快照陈述作为历史证据保留不改。
15. 测试覆盖缺口见 §5.2；`DEL-005` 结果仅适用于当前脏工作树，不等同于独立实施审查或清洁提交验证。

## 7. 实施 / 整改 / 回滚规则

- **保留**：在用户明确决定前不改变任何未提交实现与遗留文档，仅按授权新增/维护追溯治理文档。
- **整改（尚未授权）**：需用户在独立复审后明确决定并另行授权范围、文件清单与测试要求；候选整改/决策项包括：§6.1 WAL/SHM 崩溃恢复策略与补测、§6.5 引导码强制策略、§6.6 连接初始化/重连测试、§6.7 清理残留 fd 核验与 Chrome 子进程清理、§6.9 Chrome/stub 偏差、§6.11 过时文档修正、§5.2 测试缺口。不得沿用本追溯设计作为实施授权。
- **回退**：属破坏性操作，需用户明确决定回退范围并单独授权；不执行 `git checkout`/`reset`/`stash`/删除文件等操作。
- **Commit / Push / 部署**：均需分别明确授权；当前均未授权。

## 8. 未决问题与所需用户决策

1. 本 V2 待独立 Reviewer 复审（`DEL-008`）确认 F-01～F-13 修正情况；复审结论不构成追溯授权或用户验收。
2. 对现有未提交实现的处理策略：保留并进入后续审查 / 有条件保留并先整改列明问题 / 回退现有实现；各选项需明确范围与后续授权。
3. 各项已知偏差逐项决定“整改”或“接受为已知限制”：WAL/SHM 崩溃恢复、空引导码策略、连接级 PRAGMA 策略、清理残留/子进程缺口、Chrome 参数与 stub 端点偏差、过时文档修正、测试缺口补测。
4. 是否安排独立实施审查（含当前工作树测试资产复核）、用户验收与基线冻结；是否授权创建 `DEL-001` V2 修正 F-10、建立 `PROJECT_ROADMAP.md`/`BASELINE.md` 或遗留文档迁移任务。
