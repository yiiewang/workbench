# STAGE10-1 RETROSPECTIVE DESIGN REVIEW / 事后设计审查（V2 复审）：桌宠 E2E Harness 与 AI Local-Stub

## 1. 报告元数据

- **文档类型**：`RETROSPECTIVE DESIGN REVIEW`（事后设计审查报告；V2 复审；Deliverable `DEL-008`，V2）
- **审查日期**：2026-12-23
- **项目 / 分支 / HEAD**：`/data/workspace/workbench` / `main` / `92608f0a7022cbcf42a007358d3241fa03601e35`
- **实际执行者**：独立 Reviewer（独立 Agent 实例）
- **执行方式**：由调用方通过独立 Agent 调用启动；本 Reviewer 仅执行只读核对（文件读取与只读 Git/哈希/文本检索命令），并仅新建本审查报告文件。
- **独立性说明**：本 Reviewer 与 `DEL-007` V2 追溯设计作者（Designer，由 Maintainer 兼任）及 `DEL-004` V1 审查报告作者非同一 Agent 实例/会话上下文；本 Reviewer 未参与 `DEL-007` V2 的撰写或修改，也未修改任何既有设计、调查、审查、测试、决策记录、Manifest、遗留文档、配置、业务代码或测试。审查仍受“不得代表用户批准设计、作验收决定或追溯授权既有实现”的限制。
- **审查对象**：`DEL-007` `.project-execution/stages/2026-12-23_pet-e2e-governance/design/STAGE10-1_DESIGN_PET_E2E_HARNESS_V2.md`（V2，223 行 / 34780 字节 / SHA-256 `577add326f54d13fbdce9ba529d50c757d67d7cfeee0373425284843e077075c`）。
- **对照输入**：
  - `DEL-004` V1 审查报告：`.project-execution/stages/2026-12-23_pet-e2e-governance/review-reports/STAGE10-1_DESIGN_REVIEW_PET_E2E_HARNESS_V1.md`；
  - `.project-execution/project-management/DELIVERABLE_MANIFEST.md`、`DEL-001` 现状调查、`DEL-005` 验证执行报告、`DEL-009` 决策记录；
  - 遗留设计/报告：`frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_DESIGN.md`、`STAGE10_1A_2_E2E_HARNESS_REVIEW_R9.md`、`STAGE10_1A_2_PHASE0_SERVER_IMPLEMENTATION_REPORT.md`、`STAGE10_1A_2_PHASE1_STRICT_GUARD_AND_CANCELLATION_REPORT.md`、`STAGE10_1B_AI_LOCAL_STUB_DESIGN.md`、`STAGE10_1B_AI_LOCAL_STUB_IMPLEMENTATION_REPORT.md`；
  - 当前未提交实现：`internal/config/**`、`internal/db/**`、`internal/server/**`、`cmd/workbench/main.go`、`internal/sqlitevec/vec.go`、`CHANGELOG.md` 中未提交改动；`frontend/tests/pet/stage10_1a/` 8 个文件。
- **审查维度**：V1 发现 F-01～F-13 的准确修正/披露、与当前源码/测试事实的一致性、测试设计与覆盖缺口、治理一致性、风险与证据边界、总体结论。
- **操作约束遵守**：仅执行只读命令与文件阅读；仅创建本报告文件；未修改被审查设计/调查/审查/测试/决策记录/Manifest/遗留文档/配置/业务代码/测试；未执行 `git add/commit/push/stash/checkout/reset`；未运行测试、构建、服务、Chrome/Vite/stub 或数据库操作；未安装依赖、未部署；未读取或输出 `.env`、真实密钥或凭据值。

## 2. 输入文件核对（实测行数 / 字节 / SHA-256）

### 2.1 审查与治理输入

| 文档 | 角色/版本 | 实测行数 / 字节 | 实测 SHA-256 | 核对结果 |
|---|---|---|---|---|
| `.project-execution/stages/2026-12-23_pet-e2e-governance/design/STAGE10-1_DESIGN_PET_E2E_HARNESS_V2.md` | 审查对象 / `DEL-007` V2 | 223 行 / 34780 字节 | `577add326f54d13fbdce9ba529d50c757d67d7cfeee0373425284843e077075c` | 与任务给定期望值一致 |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/review-reports/STAGE10-1_DESIGN_REVIEW_PET_E2E_HARNESS_V1.md` | 前轮审查 / `DEL-004` V1 | 248 行 / 35135 字节 | `f8d795a0d1e49f8d85e7ae70b927db95690bbf876f9250519a4f34e9954de5af` | 与任务给定期望值一致；与 Manifest 第 261 行一致 |
| `.project-execution/project-management/DELIVERABLE_MANIFEST.md` | Manifest | 270 行 / 17816 字节 | `65f4614f5aae0ab38333f4de0b94347e6b537f29a178f5efcc007a7b2a193863` | 实测记录；治理一致性问题见 §4 |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/discovery/STAGE10-1_DISCOVERY_PET_E2E_HARNESS_V1.md` | `DEL-001` V1 | 91 行 / 8922 字节 | `5305f311c5bdaa8e49b27c9c777995a413d90b7ee3d2df8b75ec8f50ed77c11a` | 与 V2 §1.2 及 Manifest 第 258 行一致 |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/test-reports/STAGE10-1_TEST_REPORT_PET_E2E_HARNESS_V1.md` | `DEL-005` V1 | 68 行 / 7841 字节 | `c6ac9d4421c927dc868866b6bdf1075d3ba0c02e8dec52e6d828d4851fcd3785` | 与 V2 §1.2 及 Manifest 第 262 行一致 |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/decisions/STAGE10-1_DECISION_RECORD_DESIGN_V2_AND_REREVIEW_V1.md` | `DEL-009` V1 / `DEC-20261223-005` | 37 行 / 3328 字节 | `d0dda6734a4152656d38a9a5c55443590ada1b3e428d04dedad646dbd97a7e76` | 文件存在；V2 复审授权来源 |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/decisions/STAGE10-1_DECISION_RECORD_RETROSPECTIVE_SCOPE_V1.md` | `DEL-002` V1 | 52 行 / 4605 字节 | `fe7e9e8a9600a7b9c40ad000d9639e440a033a5bfda4279e3117e1d704a22a4f` | 与 V2 §1.2 及 Manifest 第 259 行一致 |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/design/STAGE10-1_DESIGN_PET_E2E_HARNESS_V1.md` | `DEL-003` V1 | 121 行 / 13789 字节 | `9ffde36e1f67a9777c5df0b9fa40a41ede32024ef5f96a1b9b852d76690dcc5a` | 与 V2 §1.2 及 Manifest 第 260 行一致 |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/decisions/STAGE10-1_DECISION_RECORD_REVIEW_AND_VERIFICATION_V1.md` | `DEL-006` V1 | 52 行 / 4334 字节 | `f6f5a4f30abcae85fad4ed38a60e29b19c13c054ce9bf378d89c29a555eb4600` | 与 V2 §1.2 及 Manifest 第 263 行一致 |

### 2.2 遗留输入文档（只读实测）

| 遗留文档 | 跟踪状态 | 实测行数 / 字节 | 实测 SHA-256 | 核对结果 |
|---|---|---|---|---|
| `frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_DESIGN.md` | 已跟踪（HEAD） | 1580 行 / 371278 字节 | `75d861439bad8930ce1844a2c2e257b88d0bdd71ff83c70b65a87d5ffe146729` | 与 V2 §1.2、R9 第 6 行一致 |
| `frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW_R9.md` | 已跟踪（HEAD） | 86 行 / 9374 字节 | `3ff4f304265e7cc340dbff139e14b1fa95bc462ae4dfe73400b4b5148708366d` | 与 V2 §1.2 一致 |
| `frontend/src/pet2d/docs/STAGE10_1A_1_TEST_INFRASTRUCTURE_INVESTIGATION.md` | 已跟踪（HEAD） | 409 行 / 46429 字节 | `bf3e32ec9027c5a65a7f0a99463eee1615a90517981a1c88a2d24db8e7d20760` | 与 V2 §1.2 一致 |
| `frontend/src/pet2d/docs/STAGE10_1A_2_PHASE0_SERVER_IMPLEMENTATION_REPORT.md` | 未跟踪 | 38 行 / 5609 字节 | `9358c876121406043a22effbde632fc7d9d30f03ca29b8ada063709ecbf45ea3` | 与 V2 §1.2 一致 |
| `frontend/src/pet2d/docs/STAGE10_1A_2_PHASE1_STRICT_GUARD_AND_CANCELLATION_REPORT.md` | 未跟踪 | 82 行 / 11191 字节 | `02eb20714f12eae3fa9e09c8301451a334a85aa7680355e030819b75de08f946` | 与 V2 §1.2 一致 |
| `frontend/src/pet2d/docs/STAGE10_1B_AI_LOCAL_STUB_DESIGN.md` | 未跟踪 | 338 行 / 47915 字节 | `d9dbf4e4fb9daa30439f266bb966ce4343b8b6dee0ea65c2a1e17a9fa0d54453` | 与 V2 §1.2 一致 |
| `frontend/src/pet2d/docs/STAGE10_1B_AI_LOCAL_STUB_IMPLEMENTATION_REPORT.md` | 未跟踪 | 42 行 / 4629 字节 | `fea7f8467701e5248c64a6457acfd08cc7cd9c095995c96a3938d0a96f852ebe` | 与 V2 §1.2 一致 |

### 2.3 实现与工作区规模核对

- `git diff --stat` / `--numstat`：10 个已跟踪文件修改，合计 `+578/-51`，与 V2 §1.2 第 57 行一致。
- 未跟踪实现行数实测：`internal/db/e2e_bootstrap.go` 918、`e2e_bootstrap_test.go` 342、`e2e_init_guard.go` 488、`e2e_init_guard_test.go` 143；`internal/server/e2e_init_guard.go` 149、`e2e_init_guard_test.go` 189、`e2e_probe.go` 325、`e2e_probe_test.go` 160；`frontend/tests/pet/stage10_1a/` 8 个文件（`e2e_harness.py` 3075、`ai_stub.py` 447、`vite-runtime-guard.mjs` 744 等），与 V2 §1.2 第 59 行一致。
- 迁移摘要：`internal/db/migrations` 共 62 个 `*.sql`、31 个 `*.up.sql`；按字典序原样拼接复算 SHA-256 为 `cc3ac983b43ec8d4ec22ae29a337577e8a503b0861f0a119f982e162d0659e50`，与 `internal/db/e2e_bootstrap.go:30` 常量及 V2 §1.2 第 59 行一致。

## 3. 本轮实际执行的只读命令与关键输出摘要

本报告为**纯静态只读核对**；未运行任何 Go/Python/Node 测试、构建、服务、Chrome/Vite/stub 或数据库操作。`DEL-005` 中的测试结果仅为 Maintainer 执行记录，本 Reviewer 未验证。

| 只读命令/操作 | 关键输出摘要 |
|---|---|
| `git rev-parse HEAD`、`git branch --show-current`、`git status --short` | `92608f0a7022cbcf42a007358d3241fa03601e35` / `main`；10 个已跟踪文件 `M`（`CHANGELOG.md`、`cmd/workbench/main.go`、`internal/config/config.go`、`config_test.go`、`internal/db/db.go`、`internal/server/{admin,audit,routes,server}.go`、`internal/sqlitevec/vec.go`）；未跟踪 `.project-execution/project-management/`、`.project-execution/stages/`、4 个遗留报告、`frontend/tests/pet/stage10_1a/`、8 个 Go E2E 文件 |
| `git diff --stat`、`git diff --numstat` | 10 files changed, 578 insertions(+), 51 deletions(-)；逐文件数字与 `DEL-001` §1.2 一致 |
| `git diff internal/db/db.go`、`git diff internal/server/{admin,audit,routes,server}.go` | 核对 `MarkInterruptedRuns` 导出、`DB.Close` 释放边车锁、管理员写后 `e2ePostMutationGuard`、`/api/set-password` 跳过审计、`App()` 注册 `e2eGuardMiddleware`、`NewAssembleOnly`/`RunStartupRecovery` 拆分等 |
| `git log --oneline -3` | HEAD `92608f0`（stage 10.2-10.6），上一提交 `9bb61b3`（与 R9 基线 HEAD 一致） |
| `wc -l` / `wc -c` / `sha256sum`（全部审查与遗留输入、DEL-002/003/006/009） | 见 §2；V2 为 223 行 / 34780 字节 / `577add…075c`；V1 审查为 248 行 / 35135 字节 / `f8d795…e5af`；全部输入与 V2 §1.2 所载哈希一致 |
| `ls -la .project-execution/stages/2026-12-23_pet-e2e-governance/review-reports/` | 审查开始前仅有 `STAGE10-1_DESIGN_REVIEW_PET_E2E_HARNESS_V1.md`，`DEL-008` 目标文件不存在（与 Manifest `NOT_CREATED` 一致） |
| `ls -la frontend/tests/pet/stage10_1a/`；`wc -l internal/db/e2e_*.go internal/server/e2e_*.go frontend/tests/pet/stage10_1a/*` | 实测行数与 §2.3 一致 |
| `find internal/db/migrations -maxdepth 1 -name '*.up.sql' \| LC_ALL=C sort \| xargs cat \| sha256sum`；`ls .../*.sql \| wc -l` | 62 个 SQL / 31 个 up；摘要 `cc3ac983…9e50` |
| `git ls-files --error-unmatch internal/db/inbox_audit.go internal/server/mail_test.go`；`git status --short`（两文件）；`git log -1 --format='%h %s' --`（两文件） | 两文件均被跟踪、工作树干净；最近提交 `f02cc7c feat(inbox): standalone inbox and run evidence page`（F-10） |
| `git status --porcelain=v1 docs/ frontend/src/pet2d/docs/` | 仅显示治理目录与 4 个遗留报告为未跟踪；未修改既有文档 |
| `nl`/`sed`/`grep` 读取 `docs/...`、`internal/db/e2e_bootstrap.go`、`internal/db/e2e_init_guard.go`、`internal/db/db.go`、`internal/db/secrets.go`、`cmd/workbench/main.go`、`internal/config/config.go`、`internal/sqlitevec/vec.go`、`internal/server/{server,routes,admin,contacts,audit,e2e_init_guard,e2e_probe}.go`、`frontend/tests/pet/stage10_1a/{e2e_harness.py,ai_stub.py,test_*.py}`、`CHANGELOG.md`、遗留文档 | 逐项核对 V2 描述与源码/测试事实；证据见 §4–§6 |
| `grep -n '^func Test'`（5 个 Go 测试文件）；`grep -n 'def test_'`（3 个 Python 测试文件） | 确认 V2 §5.1 所列 Go 用例名存在；Python 用例数实测 7+8+6=21 |

未执行（明确）：未运行 `go test`、`go build`、`python3 -m unittest`、Harness、Chrome/CDP、Vite、AI stub 或任何数据库访问；未运行 `gofmt`/lint；未验证 Mermaid 渲染、Chrome/Node/Go 版本可用性；未读取 `.env` 或真实密钥/凭据。

## 4. 治理一致性核对（Manifest）

| Deliverable | Manifest 状态 / 路径 | Supersedes / Superseded By | 哈希与文件实际 | 核对结论 |
|---|---|---|---|---|
| `DEL-003` V1 | `ARCHIVED`（摘要第 19 行、详情第 91 行）；路径为 `.../design/STAGE10-1_DESIGN_PET_E2E_HARNESS_V1.md` | Supersedes：无（第 95 行）；Superseded By：`DEL-007` V2（第 96 行） | 第 260 行 121 行 / 13789 字节 / `9ffde36e…cc5a`，与实测一致 | 与 V2 第 10 行 `Supersedes DEL-003 V1` 一致 |
| `DEL-004` V1 | `VERIFIED`（摘要第 20 行、详情第 115 行）；路径存在 | Supersedes：无；**Superseded By：无（第 120 行）** | 第 261 行 248 行 / 35135 字节 / `f8d795a0…e5af`，与实测一致 | **不一致**：`DEL-008` 详情第 215 行写 `Supersedes: DEL-004 V1（同一逻辑审查对象系列的复审版本）`，但 `DEL-004` 未登记 `Superseded By`；见 N-01 |
| `DEL-007` V2 | `VERIFIED`（摘要第 23 行、详情第 187 行）；路径与审查对象一致 | Supersedes：`DEL-003` V1（第 191 行）；Superseded By：无（第 192 行） | Manifest 仅在第 258–263 行记录 `DEL-001`～`DEL-006` 的行数/字节/哈希，**未登记 DEL-007 的锚点** | 路径、状态、Supersedes 与 V2 一致；`Review Reference` 仍为 `UNKNOWN（待 DEL-008）`（第 189 行），与 Manifest 使用规则第 2 条（`VERIFIED` 仅表示存在/完整/路径一致）不矛盾；缺哈希锚点见 N-01 |
| `DEL-008` V2 | `NOT_CREATED`（摘要第 24 行、详情第 211 行）；目标路径 `.../review-reports/STAGE10-1_DESIGN_REVIEW_PET_E2E_HARNESS_V2.md` | Supersedes：`DEL-004` V1（第 215 行）；Superseded By：无 | `Created At/Updated At：UNKNOWN`；审查开始前目标文件不存在，与 `NOT_CREATED` 一致（本报告即该路径文件，登记需由 Maintainer 执行） | 路径正确；`NOT_CREATED` 与实际一致；与 `DEL-004` 的 `Superseded By` 不对称见 N-01 |
| `DEL-009` V1 | `VERIFIED`（摘要第 25 行、详情第 235 行）；路径存在且与实测 37 行 / 3328 字节 / `d0dda6…7e76` 一致 | Supersedes：无；Superseded By：无（第 239–240 行） | Manifest 未登记 DEL-009 哈希/行数/字节 | 路径与状态一致；缺哈希锚点见 N-01 |

**Manifest 阶段结束更新残留问题（证据）**：

- `.project-execution/project-management/DELIVERABLE_MANIFEST.md:253` 仍写“本次追溯阶段已登记 6 项产物（DEL-001～DEL-006）”，与摘要表第 17–25 行已登记 9 项（含 DEL-007/DEL-008/DEL-009）矛盾；
- 第 254 行仍写“`VERIFIED` 5 项（DEL-001、DEL-002、DEL-004、DEL-005、DEL-006）；`UNDER_REVIEW` 1 项（DEL-003…）”，而第 19 行/第 91 行已将 DEL-003 标为 `ARCHIVED`，且未反映 DEL-007/009 的 `VERIFIED`；
- 第 255 行/第 264 行仍写“设计审查 1 HIGH / 6 MEDIUM 等发现未闭合”“结论为 `CONDITIONAL PASS` 且发现未修正”，未反映 V2 已存在及本复审；
- 第 258–263 行的完整性验证证据只列 `DEL-001`～`DEL-006`，没有 `DEL-007` 与 `DEL-009` 的行数/字节/SHA-256。

## 5. V1 发现 F-01～F-13 逐项核对

### 5.1 重点条款复核摘要（源码/测试证据）

- **F-01**：`e2eCheckFileIdentity` 对 `-wal`/`-shm`/`-journal` 只在不存在时放行，否则直接返回 `db_preflight_wrote: unexpected ... before open`（`internal/db/e2e_bootstrap.go:184-230`，尤其 `:224-228`）；`OpenE2EVerified` 以 `requireEmpty=false` 调用它（`:530-542`），因此既有库任何预存 WAL/SHM/journal 均在开库前拒绝；fresh 只读预检期间出现也拒绝（`:338-343`）；fresh 提交后校验 WAL/SHM 的 0600/nlink=1/UID 与 main/WAL/SHM 各 1 个 fd（`:481-506`）；既有库状态校验与 `e2eAuthorizeServing` 后才调用 `e2eOptionalWALSHMIdentity`，缺失返回 `(0,0,nil)`、存在做身份校验（`:860-918`，`e2eStatWALSHM` `:125-138`）。异常退出遗留 WAL/SHM 后下次启动被预检拒绝，无自动清理/恢复。
- **F-02**：`verify_cleanup_residual` 只扫描 `/proc/*/environ` 中 `WB_E2E_RUN_ID=<runId>` 进程与 backend/CDP/ai-stub/Vite 监听端口，`clean = not residual_procs and not residual_ports`（`frontend/tests/pet/stage10_1a/e2e_harness.py:2513-2544`）；`cleanup_ok` 汇总各成员清理结果（`:2911-2966`），`cleanupStatus = CLEAN if cleanup_ok else CLEANUP_FAILED`（`:2970`）；`runRoot` 仅在 `exit_code==0 && !keep` 时删除，失败时保留并记录 `runRootPreserved`（`:2981-3024`），且写 `runRoot/artifacts/cleanup.json`；`cleanup_process_tree` 在 root 已不存活时直接返回 `terminated=True`/`terminationVerified=True`（`:2379-2396`）；`verify_chrome_member` 注释明确 Chrome 子进程重写 environ（`:2316-2340`），`find_procs_with_env` 仅看 environ（`:2513-2526`）。未实现 DB/WAL/SHM/边车锁 fd 释放核验。
- **F-03**：`handleSetPasswordE2E` 仅当 `cfg.Auth.AdminSetupToken != ""` 时做常量时间比较（`internal/server/e2e_init_guard.go:74-94`）；`E2EConfig.Validate` 无 `AdminSetupToken` 非空要求（`internal/config/config.go:119-142`）；`cmd/workbench/main.go:123-130` 仅在 token 为空且无用户时警告；仅 Step A 失败（`e2e_init_guard.go:111-115`）与 Step B 失败（`:117-121`）调用 `latchE2EGuardBroken()`，校验类错误（错误引导码/空 `orgId`/哈希失败）直接返回不 latch；`latchE2EGuardBroken` 设 `BROKEN` 且仅首次触发 shutdown（`:39-50`）；`e2eGuardMiddleware` 对 BROKEN 返回 503（`:59-70`）；Harness `phase_i_initialize` 验证错误 setupToken 后状态仍为 `OPEN`（`e2e_harness.py:1225-1243`）。
- **F-04**：`cmd/workbench/main.go:118` 在 `OpenE2EVerified` 之后、`NewAssembleOnly` 之前调用 `LoadOrCreateSecret("token", staticDir/.token_secret)`；`internal/db/secrets.go:13-41` 会读取旧 `.token_secret` 并 `INSERT INTO app_secrets` 后 `os.Remove`，或生成 32 字节随机值写入 `app_secrets`；`NewAssembleOnly` 创建 `static_dir` 与 `_admin`（`internal/server/server.go:80-105`，`os.MkdirAll(..., 0755)`）；`e2eValidateOpenData`/`e2eIsMetaTable` 白名单为 `schema_migrations`、`schema_sha256`、`app_secrets`、`e2e_init_state`、`roles`、`file_chunk_fts_*`/`file_chunk_vec_*`（`internal/db/e2e_bootstrap.go:604-620`、`internal/db/e2e_init_guard.go:26-32`），`roles` 精确匹配种子（`e2e_bootstrap.go:552-583`），其余业务表必须为空（`:612-619`）。
- **F-05**：守卫 DSN 为 `file:<path>?mode=rw&_query_only=1&_txlock=immediate&_busy_timeout=5000`（`internal/db/e2e_bootstrap.go:286,737`），不含 `_foreign_keys=on`；`MaxOpenConns=1`/`MaxIdleConns=1`/`ConnMaxLifetime=0`/`ConnMaxIdleTime=0`（`:291-294,742-745`）；pinned `*sql.Conn` 上执行 `PRAGMA query_only=0` 并读回、`PRAGMA foreign_keys=ON` 并读回、`PRAGMA foreign_key_check`（fresh `:345-367,449-467`；existing `:668-687`），随后 `conn.Close()` 归还池（`:508,898`）；legacy `db.Open` DSN 使用 `_foreign_keys=on`（`internal/db/db.go:143`）。
- **F-06**：Chrome 实际参数 `--headless=new --no-sandbox --disable-gpu --disable-dev-shm-usage --no-first-run --no-default-browser-check --remote-debugging-port=<port> --user-data-dir=<profile> --window-size=1280,900 about:blank`（`e2e_harness.py:1407-1420`），缺少遗留设计 `STAGE10_1A_2_E2E_HARNESS_DESIGN.md:372` 的 `--disable-background-networking`、`--disable-component-update`、`--disable-sync`、`--remote-debugging-address=127.0.0.1`（注：遗留设计第 372 行也包含 `--no-sandbox`）；`ai_stub.py:419` 允许 `127.0.0.1`/`::1`；`ai_stub.py:219-221` 的 `/__stub/healthz` 不校验控制 token，仅 `/__stub/state`（`:222-225`）与 `/__stub/scenario`（`:230-232`）调用 `_check_control`；10.1B 设计第 127 行写控制 token 可选、第 125 行要求线程池上限，而实现使用 `ThreadingHTTPServer`（`ai_stub.py:22,158`）无固定线程池上限。
- **F-08**：全量路由循环仅位于 Mode A 的 `verify_vite_proxy_identity`（`e2e_harness.py:2145-2254`，循环 `:2217-2242`），逐条对比直连与经 Vite 的 `route-probe` 响应、代理 token 头、未知 `/api` 不回落 HTML（`:2243-2247`）；Mode B 的 `verify_route_probe` 仅校验 `routeSetHash` 长度 64 且 `routes` 非空，并单条探测 `/api/__e2e/identity`（`:800-821`）。
- **F-09/F-10/F-11/F-12/F-13**：`CHANGELOG.md:82` 与 `e2e_harness.py:12` 原文均与 V2 `§6.11` 引用一致；两文件 Git 跟踪/干净/`f02cc7c` 经只读命令确认；V2 `§1.2` 全部输入哈希与行数实测一致，R9 第 5/14 行实际值核对一致；Go/Python 用例名与 21 项数量实测一致；`AutoChecked`（`internal/sqlitevec/vec.go:32-46`）、`NewAssembleOnly`/`RunStartupRecovery`（`internal/server/server.go:67-225`）、`DB.Close`（`internal/db/db.go:207-218`）、`e2eEnsureUmask`（`internal/db/e2e_bootstrap.go:90-96`）、`MarkInterruptedRuns`（`internal/db/db.go:166-169`）、`e2eGuardMiddleware`（`internal/server/routes.go:12`）、`e2ePathMatches`（`internal/server/e2e_probe.go:307-325`）均与 V2 描述相符。

### 5.2 逐项核对表

| 发现 | 级别 | V2 对应位置 | 核对结论 | 证据与说明 |
|---|---|---|---|---|
| F-01 既有 DB WAL/SHM 行为与崩溃重启路径 | HIGH | §3.1 第 105–114 行；§4 第 148 行；§5.2 第 172 行；§6.1 第 195 行 | **部分闭合** | 三态表与异常退出限制已按实现准确披露（源码见 §5.1）；合法 0600 预存拒绝、缺失按可选、崩溃后无恢复均已写明。残余：遗留设计 `STAGE10_1A_2_E2E_HARNESS_DESIGN.md:650` 的失败清单还含“缺失 → fail closed”，V2 §6.1 只称与“预存 fail closed”一致，未把“缺失容忍”标注为与遗留设计的偏差（V1 §6.1 第 99 行曾有该偏差说明）；另 §3.1 第 108 行表将身份/权限不符（实际 `db_identity_mismatch`）与预存文件（`db_preflight_wrote`）合并到同一错误码描述。见 N-03/N-05 |
| F-02 清理残留/runRoot/DB fd 契约 | MEDIUM | §3.2 第 134–137 行；§4 第 151 行；§5.2 第 176 行；§6.7 第 201 行 | **已闭合** | 已按实现准确写入残留扫描范围、`CLEAN` 充要条件、runRoot 保留不导致失败、`artifacts/cleanup.json`、root 已死返回 `terminated=true`、Chrome 重写 environ 漏检、DB/WAL/SHM/边车锁 fd 核验缺失；证据见 §5.1 与 `e2e_harness.py:2379-2396,2513-2544,2911-3024` |
| F-03 `/api/set-password` 引导码与 latch 语义 | MEDIUM | §3.1 第 119–121 行；§4 第 146 行；§5.2 第 173/179 行；§6.5 第 199 行 | **已闭合** | 空 `AdminSetupToken` 本地窗口、仅非空校验、Step A/B 失败 latch、校验失败不 latch、CLOSED 不变量 violation latch 均与源码一致；证据 `config.go:119-142`、`main.go:123-130`、`e2e_init_guard.go:39-50,59-70,88-121,138-148`；Harness 错误 setupToken 保持 OPEN（`e2e_harness.py:1225-1243`） |
| F-04 `OPEN` 预写 `app_secrets`/白名单/目录 | MEDIUM | §3.1 第 115 行；§4 第 147 行；§5.2 第 174 行 | **已闭合** | 旧 `.token_secret` 迁移删除与新 32 字节密钥写入 `app_secrets`、白名单表/前缀、`roles` 精确种子、其余业务表为空均准确；证据 `main.go:118`、`secrets.go:13-41`、`server.go:80-105`、`e2e_bootstrap.go:604-620`、`e2e_init_guard.go:26-32`（目录模式精度见 N-05） |
| F-05 连接级 PRAGMA 持久性与重连风险 | MEDIUM | §3.1 第 125 行；§4 第 149 行；§5.2 第 175 行；§6.6 第 200 行 | **已闭合** | DSN/单连接池/PRAGMA 顺序/连接归还与重连失效模式、legacy `_foreign_keys=on` 均准确；证据 `e2e_bootstrap.go:286,291-294,345-367,449-467,508,668-687,737,742-745,898`、`db.go:143`；缺口已列 §5.2 第 4 项 |
| F-06 与遗留设计偏差（Chrome/stub/healthz） | MEDIUM | §3.2 第 132 行；§3.3 第 141–142 行；§5.2 第 177 行；§6.9 第 203 行 | **已闭合** | Chrome 缺少的 4 个参数、`--no-sandbox`、stub 允许 `::1`、healthz 无 token、10.1B token 可选、线程池上限缺失等均如实记录；证据 `e2e_harness.py:1407-1420`、`ai_stub.py:22,158,219-232,419`、遗留设计 `:372`、10.1B 设计 `:125,127`。未说明遗留设计同样含 `--no-sandbox` 及“后续条目”措辞问题见 N-05 |
| F-07 Manifest 与 DEL-006 不一致 | MEDIUM | §0 第 23 行；§1.3 第 66 行；§6.14 第 208 行 | **部分闭合** | 原问题已修复：Manifest 第 20/115/163 行将 DEL-004/DEL-006 标为 `VERIFIED`，第 261/263 行记录哈希，且 DEL-004 历史快照保留不改。残余：Manifest“阶段结束更新”第 253–255/264 行仍停留在 V1（6 项产物、DEL-003 UNDER_REVIEW、发现未修正）；DEL-004 `Superseded By` 与 DEL-008 `Supersedes` 不对称；DEL-007/DEL-009 缺哈希锚点。见 N-01 |
| F-08 Mode B 路由探针覆盖范围 | LOW | §3.2 第 131 行；§5.1 第 167 行；§5.2 第 178 行 | **已闭合** | 已明确仅 Mode A 全量逐条对比、Mode B 仅单路由与 routeSetHash/routes 非空校验；源码证据见 §5.1（`e2e_harness.py:800-821,2145-2254`） |
| F-09 CHANGELOG/Harness 文件头过时矛盾 | LOW | §6.11 第 205 行 | **已闭合** | 准确引用 `CHANGELOG.md:82` 与 `e2e_harness.py:12` 原文并说明矛盾与未修改原因；仅“同文件后续条目”措辞方向不精确（实际矛盾描述在 `CHANGELOG.md:76-77`，位于第 82 行之前），不构成实质错误，见 N-05 |
| F-10 `inbox_audit.go`/`mail_test.go` 跟踪状态 | LOW | §6.12 第 206 行 | **已闭合** | 两文件经 `git ls-files`、`git status`、`git log -1` 确认为已跟踪/干净/`f02cc7c`；Phase 1 报告第 69 行误称“未跟踪改动”；DEL-001 历史 `UNKNOWN` 保留不改 |
| F-11 缺少输入哈希与 R9 实际值 | LOW | §1.2 第 39–59 行 | **已闭合** | 输入行数/字节/SHA-256 清单与实测完全一致；R9 第 5 行路径 `/data/workspace/tmp/workbench`、第 14 行 HEAD `9bb61b303d2faeb636e6115ebbd3e22480e29d65`、12 未跟踪/0 tracked 已给出；设计哈希 `75d86143…` 与 R9 一致 |
| F-12 用例级追溯与覆盖缺口 | LOW | §5.1 第 156–168 行；§5.2 第 170–180 行；§5.3 第 182–186 行 | **已闭合** | Go 用例名全部存在；Python 21 项 7+8+6 实测一致；覆盖缺口 9 项显式列出；`DEL-005` 结果以“Maintainer 执行、非独立审查”标注，未表述为本 Reviewer 验证 |
| F-13 架构细节未展开 | INFO | §3.1 第 115–125 行 | **已闭合** | `AutoChecked`、`NewAssembleOnly`、`RunStartupRecovery` OPEN 装配、`DB.Close`、umask 进程级副作用、`e2eGuardMiddleware`、`e2ePathMatches`、`MarkInterruptedRuns` 导出均已补充并与源码一致；`OPEN` 跳过 RAG `EnsureVecIndex`/`EnsureFTS` 的细节遗漏见 N-04 |

**核对统计**：13 项 V1 发现中 **已闭合 11 项**（F-02、F-03、F-04、F-05、F-06、F-08、F-09、F-10、F-11、F-12、F-13）、**部分闭合 2 项**（F-01、F-07）、**未闭合 0 项**；无 CRITICAL/BLOCKER/HIGH 未闭合问题。

## 6. 新发现（分级、证据与建议）

### N-01（MEDIUM）Manifest 治理记录仍存在版本关系与阶段摘要不一致，且新产物缺少哈希锚点

- **模块**：`.project-execution/project-management/DELIVERABLE_MANIFEST.md`（治理一致性）
- **问题与证据**：
  1. `DELIVERABLE_MANIFEST.md:253-255,264` 的“阶段结束更新”仍写“已登记 6 项产物（DEL-001～DEL-006）”“`VERIFIED` 5 项”“`UNDER_REVIEW` 1 项（DEL-003…）”“设计审查 1 HIGH / 6 MEDIUM 等发现未闭合”“结论为 `CONDITIONAL PASS` 且发现未修正”，与摘要表第 17–25 行（9 项产物）及详情第 19/91 行（DEL-003 为 `ARCHIVED`）、第 187/235 行（DEL-007/009 为 `VERIFIED`）矛盾。
  2. `DELIVERABLE_MANIFEST.md:120` 的 `DEL-004` 写 `Superseded By：无`，而 `DELIVERABLE_MANIFEST.md:215` 的 `DEL-008` 写 `Supersedes：DEL-004 V1（同一逻辑审查对象系列的复审版本）`，版本关系单向不一致。
  3. 第 258–263 行的完整性验证证据仅覆盖 `DEL-001`～`DEL-006`，`DEL-007` V2 与 `DEL-009` 没有行数/字节/SHA-256 锚点（审查对象 V2 实测 223 行 / 34780 字节 / `577add…075c`；DEL-009 实测 37 行 / 3328 字节 / `d0dda6…7e76`）。
- **影响**：追溯治理记录仍会让读者误以为本阶段只登记了 6 项、DEL-003 仍在审查、V1 发现均未处理，并导致 `DEL-004`/`DEL-008` 的替代关系无法双向追溯；削弱 Manifest 作为治理基线的可信度。
- **建议**：由 Maintainer 在现有授权范围内更新 Manifest：同步“阶段结束更新”的数量/状态/发现摘要；明确 `DEL-004` 与 `DEL-008` 的 `Superseded By`/`Supersedes` 对应关系（若 `DEL-008` 尚未创建，可标注待创建关系或暂不在 `DEL-004` 归档）；补登记 `DEL-007`、`DEL-009`（以及本报告创建后的 `DEL-008`）的行数/字节/SHA-256。本 Reviewer 未修改 Manifest。

### N-02（LOW）V2 对 `CLOSED` 不变量覆盖范围表述过宽（`POST/PATCH/DELETE /api/admin/users*`）

- **模块**：`DEL-007` V2 §3.1 第 124 行（运行期不变量）
- **问题与证据**：V2 第 124 行称“`POST/PATCH/DELETE /api/admin/users*` 复验 `CLOSED` 组织/管理员不变量”。实际仅 `handleAdminCreateUser`（`internal/server/admin.go:184`）、`handleAdminUpdateUser`（`:352`）、`handleAdminDeleteUser`（`:406`）调用 `e2ePostMutationGuard`；`POST /api/admin/users/{id}/activate`（路由 `internal/server/routes.go:180`，处理函数 `internal/server/contacts.go:46-128`，会更新密码与 `ActivateUserOrg`）以及 `PATCH /api/admin/users/{id}/features/{code}`（`internal/server/admin.go:470-503`）均未调用该守卫。V2 §4 第 152 行与 §6.3 第 197 行只笼统称“未覆盖所有可能修改初始组织/成员关系的入口”，未指出上述具体未接入的 `/api/admin/users*` 端点，与第 124 行的通配表述不一致。
- **影响**：读者可能误以为所有管理员用户写接口都执行 CLOSED 不变量复验，低估残余风险；对整改范围估计不准确。
- **建议**：将第 124 行限定为已接入的 create/update/delete 用户处理器，并在 §6.3 明列 `activate`（及 `features`）未调用 `e2ePostMutationGuard`，将其纳入用户整改决策项。

### N-03（LOW）F-01 残余：未将“既有库缺失 WAL/SHM 按可选处理”标注为与遗留设计的偏差

- **模块**：`DEL-007` V2 §3.1 第 112 行、§6.1 第 195 行（F-01 残余）
- **问题与证据**：遗留设计 `frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_DESIGN.md:650` 的失败条件为“预存在/缺失/替换/inode 变化/多 fd → fail closed/UNSUPPORTED”，即缺失 WAL/SHM 也要求 fail closed；实现 `e2eOptionalWALSHMIdentity` 对缺失返回 `(0,0,nil)`（`internal/db/e2e_bootstrap.go:906-918`）。V2 表格第 112 行已如实写“按可选处理（不失败）”，但 §6.1 第 195 行仅称“与遗留设计‘预存 fail closed’一致”，未像 V1 §6.1 第 99 行那样明确标注“缺失容忍与遗留设计不一致，需用户决定是否整改”，也未在 §8 第 3 项偏差决策清单中列入该偏差。
- **影响**：F-01 的主要事实已修正，但偏差披露不完整，可能使读者误以为 WAL/SHM 行为与遗留设计完全一致，影响用户对整改/接受范围的决定。
- **建议**：在 §6.1 与 §8 决策项中补充：遗留设计要求缺失 fail closed，当前实现按可选处理，需用户决定整改或接受为已知限制；§3.1 表可根据需要保留实际行为描述。

### N-04（LOW）`RunStartupRecovery` 的 `OPEN` 跳过项遗漏 RAG DDL（`EnsureVecIndex`/`EnsureFTS`）

- **模块**：`DEL-007` V2 §3.1 第 123 行（启动恢复拆分）
- **问题与证据**：`internal/server/server.go:210-222` 明确在 `openGuard`（`initState == "OPEN"`）时跳过 `EnsureVecIndex` 与 `EnsureFTS`，注释为“避免 OPEN 态 DDL/回填写入”；V2 第 123 行列出 OPEN 跳过 `MarkInterruptedRuns`、legacy 迁移、审计/过程数据清理、调度器启动，但未列 RAG DDL（V1 第 62 行曾写“OPEN 跳过写库清理/RAG DDL/调度”）。
- **影响**：§3.1 对 `OPEN` 状态“只做不写业务装配”的说明不完整；虽然 §4 第 147 行以白名单/目录创建概括，RAG 影子表本身在白名单前缀内，遗漏可能让读者误以为 RAG 初始化在 OPEN 状态仍会执行。
- **建议**：在 §3.1 第 123 行或 §4 补充“OPEN 跳过 `EnsureVecIndex`/`EnsureFTS`（RAG DDL/回填）”。

### N-05（INFO）若干非阻塞精度/措辞问题

- **模块**：`DEL-007` V2 §3.1 第 108/115 行、§6.9 第 203 行、§6.11 第 205 行
- **证据**：
  1. §3.1 第 108 行表将“DB 身份/权限不符”与“存在预存 `-wal`/`-shm`/`-journal`”合并写入 `db_preflight_wrote`；实际前者返回 `db_identity_mismatch`（`internal/db/e2e_bootstrap.go:185-223`），后者才返回 `db_preflight_wrote`（`:224-228`）。
  2. §3.1 第 115 行写 `NewAssembleOnly` 创建 `static_dir`（0755）与 `_admin`（0755）；代码参数确为 `0755`（`internal/server/server.go:85,89`），但 `e2eEnsureUmask` 已在此之前把进程 umask 设为 `0077`（`internal/db/e2e_bootstrap.go:90-96,272,725`），故新建 `_admin` 的有效权限为 `0700`（`static_dir` 通常已由 `cmd/workbench/main.go:80-89` 在设置 umask 前创建为合规模式）。建议注明“请求模式 0755 / 受进程 umask 影响”。
  3. §6.9 第 203 行提到 Chrome“并含 `--no-sandbox`”，但遗留设计 `STAGE10_1A_2_E2E_HARNESS_DESIGN.md:372` 也包含 `--no-sandbox`；该句不构成事实错误，但“与遗留设计偏差”的沿革说明不完整。
  4. §6.11 第 205 行称矛盾描述在 `CHANGELOG.md` 的“同文件后续条目”，实际描述 Vite guard 动态 import/FS 白名单/Worker 隔离的条目位于 `CHANGELOG.md:76-77`（同一 Mode A 条目内、第 82 行之前），并非第 82 行之后的条目。
- **影响**：均不影响主体结论，但会略微影响追溯设计的精确性。
- **建议**：在后续文档修订中一并澄清；无需为此重跑测试。

## 7. 总体结论

**总体结论：`CONDITIONAL PASS`（有条件通过）。**

### 7.1 理由

1. **核心修正已完成**：V2 对 V1 的 13 项发现中，11 项已闭合（F-02、F-03、F-04、F-05、F-06、F-08、F-09、F-10、F-11、F-12、F-13），2 项部分闭合（F-01、F-07），0 项未闭合；无 CRITICAL/BLOCKER/HIGH 问题。逐项核对源码与测试事实，V2 对现有未提交实现的多数描述准确，且如实区分了事后设计与事前授权、Maintainer 执行记录与独立审查、`UNKNOWN`/缺口与已验证项。
2. **需要作为通过条件处理的事项**：
   - **N-01（MEDIUM，治理）**：Manifest 阶段结束摘要仍停留在 V1、`DEL-004` 与 `DEL-008` 的 `Superseded By`/`Supersedes` 不对称、`DEL-007`/`DEL-009` 缺哈希锚点；需 Maintainer 修正后方可作为治理基线（原 F-07 的 DEL-006 未登记问题本身已修复）。
   - **N-02/N-03/N-04（LOW，设计精度/遗漏）**：`CLOSED` 不变量接入接口表述过宽、F-01 遗留“缺失 WAL/SHM fail closed”偏差未标注、`OPEN` 跳过 RAG DDL 未列；建议 Designer 在后续获授权修订中澄清，并将 N-03 纳入用户偏差决策项。
   - **N-05（INFO）**：错误码表、目录有效权限、`--no-sandbox` 沿革、“后续条目”措辞等非阻塞精度问题。
3. **证据边界**：本报告为纯静态只读审查；未运行测试、构建、服务、Chrome/Vite/stub 或数据库操作。`DEL-005` 中 T-01～T-11 的结果只是 Maintainer 执行记录，本 Reviewer 未验证；遗留 R9 与 10.1B 报告的通过声明亦未由本 Reviewer 复跑。
4. **后续流程建议**：`CONDITIONAL PASS` 仅表示 V2 可作为待用户决策的追溯审查输入，**不构成对现有未提交实现的设计批准、实施授权或验收**。建议在用户决策前：由 Maintainer 在授权范围内修正 Manifest（N-01），由 Designer 澄清 N-02～N-05（文档级修订，不需重跑测试）；随后提交用户决定现有实现的保留/整改/回退，以及是否接受各已知偏差与测试缺口。若用户选择按当前 V2 继续，应将上述残余问题作为用户明确知情的已知限制记录；本 Reviewer 不替用户作出该决定。是否建议进入用户设计批准环节：事后追溯场景下，建议进入**用户决策环节**（现有实现处置与是否接受 V2 作为追溯基线），而非补记为事前设计批准。

### 7.2 强制声明

- **事后设计审查（含 `PASS`/`CONDITIONAL PASS`）不等于原实施行为获得追溯性授权，不构成对现有未提交实现的设计批准、实施接受或用户验收，也不替代用户对现有实现保留/整改/回退的决定与验收。**
- 本 Reviewer 未执行测试；`DEL-005` 测试结果为 Maintainer 执行记录，非本 Reviewer 验证；遗留报告中的测试结论亦仅为报告主张，本 Reviewer 未复跑。
- 本报告仅新建 `.project-execution/stages/2026-12-23_pet-e2e-governance/review-reports/STAGE10-1_DESIGN_REVIEW_PET_E2E_HARNESS_V2.md`，未修改任何其他文件；未读取或输出 `.env`、真实密钥或凭据值。

（报告结束；本 Reviewer 仅新建本文件，未修改任何其他文件。）
