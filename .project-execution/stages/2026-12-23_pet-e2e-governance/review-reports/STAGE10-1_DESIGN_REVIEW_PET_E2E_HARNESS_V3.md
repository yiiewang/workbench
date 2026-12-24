# STAGE10-1 RETROSPECTIVE DESIGN REVIEW / 事后设计审查（V3 复审）：桌宠 E2E Harness 与 AI Local-Stub

## 1. 报告元数据

- **文档类型**：`RETROSPECTIVE DESIGN REVIEW`（事后设计审查报告；V3 复审；Deliverable `DEL-011`，V3）
- **审查日期**：2026-12-23
- **项目 / 分支 / HEAD**：`/data/workspace/workbench` / `main` / `92608f0a7022cbcf42a007358d3241fa03601e35`
- **实际执行者**：独立 Reviewer（独立 Agent 实例）
- **执行方式**：由调用方通过独立 Agent 调用启动；本 Reviewer 仅执行只读核对（文件读取与只读 Git/哈希/文本检索命令），并仅新建本审查报告文件。
- **独立性说明**：本 Reviewer 与 `DEL-010` V3 追溯设计作者（Designer，由 Maintainer 兼任）、`DEL-008` V2 复审报告作者及 `DEL-004` V1 审查报告作者非同一 Agent 实例/会话上下文；本 Reviewer 未参与 V3 的撰写或修改，也未修改任何既有设计、调查、审查、测试、决策记录、Manifest、遗留文档、配置、业务代码或测试。审查仍受“不得代表用户批准设计、作验收决定或追溯授权既有实现”的限制。
- **审查对象**：`DEL-010` V3 `.project-execution/stages/2026-12-23_pet-e2e-governance/design/STAGE10-1_DESIGN_PET_E2E_HARNESS_V3.md`（实测 243 行 / 40362 字节 / SHA-256 `d31bbc349b5297a951130758ad6a90d58616d537b4b9f0f5b514f4eb440ac37c`，与任务给定期望值及 Manifest 第 344 行一致）。
- **审查范围**：
  - `DEL-008` V2 复审发现 N-01～N-05 的修正/披露是否准确、是否与源码/测试一致；
  - V1 发现 F-01～F-13 是否保持闭合；
  - V3 是否引入新的与源码/测试不符的事实、遗漏或治理不一致；
  - 重点：N-02（`CLOSED` 不变量实际接入端点）、N-03（缺失 WAL/SHM 与遗留设计偏差）、N-04（`OPEN` 跳过 RAG DDL）、N-05（错误码/目录权限/`--no-sandbox` 沿革/CHANGELOG 行号）、N-01/Manifest 状态/替代关系/哈希锚点/阶段摘要一致性。
- **对照输入**：
  - `DEL-008` V2 复审：`.project-execution/stages/2026-12-23_pet-e2e-governance/review-reports/STAGE10-1_DESIGN_REVIEW_PET_E2E_HARNESS_V2.md`；
  - `.project-execution/project-management/DELIVERABLE_MANIFEST.md`、`DEL-012` 决策记录；
  - `DEL-007` V2 设计（历史）、`DEL-004` V1 审查、`DEL-001` 现状调查、`DEL-005` 验证执行报告、`DEL-002`/`DEL-006`/`DEL-009` 决策记录；
  - 遗留设计/报告：`frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_DESIGN.md`、`STAGE10_1A_2_E2E_HARNESS_REVIEW_R9.md`、`STAGE10_1A_1_TEST_INFRASTRUCTURE_INVESTIGATION.md`、`STAGE10_1A_2_PHASE0_SERVER_IMPLEMENTATION_REPORT.md`、`STAGE10_1A_2_PHASE1_STRICT_GUARD_AND_CANCELLATION_REPORT.md`、`STAGE10_1B_AI_LOCAL_STUB_DESIGN.md`、`STAGE10_1B_AI_LOCAL_STUB_IMPLEMENTATION_REPORT.md`；
  - 当前未提交实现：`internal/config/**`、`internal/db/**`、`internal/server/**`、`cmd/workbench/main.go`、`internal/sqlitevec/vec.go`、`CHANGELOG.md` 中未提交改动；`frontend/tests/pet/stage10_1a/` 8 个文件。
- **操作约束遵守**：仅执行只读命令与文件阅读；仅创建本报告文件；未修改被审查设计/调查/审查/测试/决策记录/Manifest/遗留文档/配置/业务代码/测试；未执行 `git add/commit/push/stash/checkout/reset`；未运行测试、构建、服务、Chrome/Vite/stub 或数据库操作；未安装依赖、未部署；未读取或输出 `.env`、真实密钥或凭据值。

## 2. 输入文件核对（实测行数 / 字节 / SHA-256）

### 2.1 审查与治理输入

| 文档 | 角色/版本 | 实测行数 / 字节 | 实测 SHA-256 | 核对结果 |
|---|---|---|---|---|
| `.project-execution/stages/2026-12-23_pet-e2e-governance/design/STAGE10-1_DESIGN_PET_E2E_HARNESS_V3.md` | 审查对象 / `DEL-010` V3 | 243 行 / 40362 字节 | `d31bbc349b5297a951130758ad6a90d58616d537b4b9f0f5b514f4eb440ac37c` | 与任务给定期望值及 Manifest 第 344 行一致 |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/review-reports/STAGE10-1_DESIGN_REVIEW_PET_E2E_HARNESS_V2.md` | 前轮复审 / `DEL-008` V2 | 189 行 / 36889 字节 | `9641fb42206c0ea2b299ac6cd9da52dcaa1868eaf9f2610a67b9757024ec9843` | 与任务给定期望值及 Manifest 第 342 行一致 |
| `.project-execution/project-management/DELIVERABLE_MANIFEST.md` | Manifest（V1） | 352 行 / 25208 字节 | `1841a1324281ddae863ae572e98e8f3164d962caea8ba10a385a560f96d1d13d` | 实测记录；治理一致性核对见 §4.5 |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/decisions/STAGE10-1_DECISION_RECORD_DESIGN_V3_AND_DISPOSITION_V1.md` | `DEL-012` V1 / DEC-006、DEC-007 | 58 行 / 5059 字节 | `4c5caf8f301f52dab0539d6214cbf94c987dc9b815c6310bb3cc49898436c668` | 与 Manifest 第 345 行一致 |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/design/STAGE10-1_DESIGN_PET_E2E_HARNESS_V2.md` | `DEL-007` V2（历史） | 223 行 / 34780 字节 | `577add326f54d13fbdce9ba529d50c757d67d7cfeee0373425284843e077075c` | 与 Manifest 第 341 行一致 |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/review-reports/STAGE10-1_DESIGN_REVIEW_PET_E2E_HARNESS_V1.md` | `DEL-004` V1 | 248 行 / 35135 字节 | `f8d795a0d1e49f8d85e7ae70b927db95690bbf876f9250519a4f34e9954de5af` | 与 Manifest 第 338 行一致 |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/design/STAGE10-1_DESIGN_PET_E2E_HARNESS_V1.md` | `DEL-003` V1 | 121 行 / 13789 字节 | `9ffde36e1f67a9777c5df0b9fa40a41ede32024ef5f96a1b9b852d76690dcc5a` | 与 Manifest 第 337 行一致 |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/discovery/STAGE10-1_DISCOVERY_PET_E2E_HARNESS_V1.md` | `DEL-001` V1 | 91 行 / 8922 字节 | `5305f311c5bdaa8e49b27c9c777995a413d90b7ee3d2df8b75ec8f50ed77c11a` | 与 Manifest 第 335 行一致 |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/test-reports/STAGE10-1_TEST_REPORT_PET_E2E_HARNESS_V1.md` | `DEL-005` V1 | 68 行 / 7841 字节 | `c6ac9d4421c927dc868866b6bdf1075d3ba0c02e8dec52e6d828d4851fcd3785` | 与 Manifest 第 339 行一致 |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/decisions/STAGE10-1_DECISION_RECORD_RETROSPECTIVE_SCOPE_V1.md` | `DEL-002` V1 | 52 行 / 4605 字节 | `fe7e9e8a9600a7b9c40ad000d9639e440a033a5bfda4279e3117e1d704a22a4f` | 与 Manifest 第 336 行一致 |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/decisions/STAGE10-1_DECISION_RECORD_REVIEW_AND_VERIFICATION_V1.md` | `DEL-006` V1 | 52 行 / 4334 字节 | `f6f5a4f30abcae85fad4ed38a60e29b19c13c054ce9bf378d89c29a555eb4600` | 与 Manifest 第 340 行一致 |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/decisions/STAGE10-1_DECISION_RECORD_DESIGN_V2_AND_REREVIEW_V1.md` | `DEL-009` V1 | 37 行 / 3328 字节 | `d0dda6734a4152656d38a9a5c55443590ada1b3e428d04dedad646dbd97a7e76` | 与 Manifest 第 343 行一致 |

### 2.2 遗留输入文档（只读实测）

| 遗留文档 | 跟踪状态 | 实测行数 / 字节 | 实测 SHA-256 | 核对结果 |
|---|---|---|---|---|
| `frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_DESIGN.md` | 已跟踪（HEAD） | 1580 行 / 371278 字节 | `75d861439bad8930ce1844a2c2e257b88d0bdd71ff83c70b65a87d5ffe146729` | 与 V3 §1.2、R9 第 6 行一致 |
| `frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW_R9.md` | 已跟踪（HEAD） | 86 行 / 9374 字节 | `3ff4f304265e7cc340dbff139e14b1fa95bc462ae4dfe73400b4b5148708366d` | 与 V3 §1.2 一致；第 5/14 行路径/HEAD/状态记录核对一致 |
| `frontend/src/pet2d/docs/STAGE10_1A_1_TEST_INFRASTRUCTURE_INVESTIGATION.md` | 已跟踪（HEAD） | 409 行 / 46429 字节 | `bf3e32ec9027c5a65a7f0a99463eee1615a90517981a1c88a2d24db8e7d20760` | 与 V3 §1.2 一致 |
| `frontend/src/pet2d/docs/STAGE10_1A_2_PHASE0_SERVER_IMPLEMENTATION_REPORT.md` | 未跟踪 | 38 行 / 5609 字节 | `9358c876121406043a22effbde632fc7d9d30f03ca29b8ada063709ecbf45ea3` | 与 V3 §1.2 一致 |
| `frontend/src/pet2d/docs/STAGE10_1A_2_PHASE1_STRICT_GUARD_AND_CANCELLATION_REPORT.md` | 未跟踪 | 82 行 / 11191 字节 | `02eb20714f12eae3fa9e09c8301451a334a85aa7680355e030819b75de08f946` | 与 V3 §1.2 一致 |
| `frontend/src/pet2d/docs/STAGE10_1B_AI_LOCAL_STUB_DESIGN.md` | 未跟踪 | 338 行 / 47915 字节 | `d9dbf4e4fb9daa30439f266bb966ce4343b8b6dee0ea65c2a1e17a9fa0d54453` | 与 V3 §1.2 一致；第 125/127 行线程池上限/可选控制 token 核对一致 |
| `frontend/src/pet2d/docs/STAGE10_1B_AI_LOCAL_STUB_IMPLEMENTATION_REPORT.md` | 未跟踪 | 42 行 / 4629 字节 | `fea7f8467701e5248c64a6457acfd08cc7cd9c095995c96a3938d0a96f852ebe` | 与 V3 §1.2 一致 |

### 2.3 实现与工作区规模核对

- `git status --porcelain=v1 -b`：分支 `main`；10 个已跟踪文件修改（`M`：`CHANGELOG.md`、`cmd/workbench/main.go`、`internal/config/config.go`、`internal/config/config_test.go`、`internal/db/db.go`、`internal/server/{admin,audit,routes,server}.go`、`internal/sqlitevec/vec.go`）；未跟踪包含 `.project-execution/project-management/`、`.project-execution/stages/`、4 个遗留报告、`frontend/tests/pet/stage10_1a/`（8 文件）以及 8 个 `internal/{db,server}/e2e_*.go` 文件。
- `git diff --stat` / `--numstat`：10 files changed, 578 insertions(+), 51 deletions(-)，与 V3 §1.2 一致。
- 行数实测：`internal/db/e2e_bootstrap.go` 918、`e2e_bootstrap_test.go` 342、`e2e_init_guard.go` 488、`e2e_init_guard_test.go` 143；`internal/server/e2e_init_guard.go` 149、`e2e_init_guard_test.go` 189、`e2e_probe.go` 325、`e2e_probe_test.go` 160；`frontend/tests/pet/stage10_1a/` 共 8 文件（`e2e_harness.py` 3075、`ai_stub.py` 447、`vite-runtime-guard.mjs` 744 等）。另核实 `internal/db/e2e_schema_digest.go`（203 行）与 `e2e_schema_digest_test.go`（352 行）为 HEAD 已跟踪文件（提交 `92608f0`，工作树干净），不属于 V3 §1.2 的未提交实现清单。
- 迁移摘要：`internal/db/migrations` 共 62 个 `*.sql`、31 个 `*.up.sql`；按字典序原样拼接复算 SHA-256 为 `cc3ac983b43ec8d4ec22ae29a337577e8a503b0861f0a119f982e162d0659e50`，与 `internal/db/e2e_bootstrap.go:30` 常量及 V3 §1.2 一致。
- `DEL-011` 目标路径审查开始前不存在：`.project-execution/stages/2026-12-23_pet-e2e-governance/review-reports/` 仅含 `STAGE10-1_DESIGN_REVIEW_PET_E2E_HARNESS_V1.md` 与 `..._V2.md`，与 Manifest 第 27/286 行 `NOT_CREATED` 一致。

## 3. 本轮实际执行的只读命令与关键输出摘要

本报告为**纯静态只读核对**；未运行任何 Go/Python/Node 测试、构建、服务、Chrome/Vite/stub 或数据库操作。`DEL-005` 中的测试结果仅为 Maintainer 执行记录，本 Reviewer 未验证。

| 只读命令/操作 | 关键输出摘要 |
|---|---|
| `git status --porcelain=v1 -b`、`git log -1 --format='%H %s'`、`date -u` | `main`；HEAD `92608f0a7022cbcf42a007358d3241fa03601e35`；10 个 `M` 文件 + 多组未跟踪文件；2026-12-23 |
| `wc -lc`、`sha256sum`（V3、DEL-008、Manifest、DEL-012、DEL-001～DEL-009、7 个遗留文档） | 见 §2；全部输入行数/字节/SHA-256 实测与 V3 §1.2、Manifest 锚点一致 |
| `git diff --stat`、`git diff --numstat` | 10 files changed, 578 insertions(+), 51 deletions(-) |
| `git diff -- CHANGELOG.md`、`nl -ba CHANGELOG.md \| sed -n '65,95p'` | 第 75 行为 Mode A 条目头，第 76–77 行为 Vite 插件/运行时守卫实现描述，第 82 行为“已知边界（UNKNOWN）”；V3 §6.11 行号关系正确 |
| `nl -ba frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_DESIGN.md`（365–380、640–660） | 第 372 行 Chrome 参数同时包含 `--no-sandbox` 与另外 4 个参数；第 650 行 WAL/SHM 失败条件为“预存在/缺失/替换/inode 变化/多 fd → fail closed/UNSUPPORTED” |
| `nl -ba internal/db/e2e_bootstrap.go`（80–145、180–235、235–275、265–375、440–515、525–550、595–625、655–750、850–918） | `e2eCheckFileIdentity` 错误码与预存 WAL/SHM 拒绝（`:184-230`）；`e2eExisting` 预检 `:531`、fresh `:259`；fresh 提交后 WAL/SHM fd 校验 `:481-506`；`openE2EExisting` 状态校验/授权/`e2eOptionalWALSHMIdentity` `:860-897`；缺失返回 `(0,0,nil)` `:906-918`；umask `:90-96,272,725`；边车锁 `:98-123`；白名单 `:604-620` |
| `nl -ba internal/server/server.go`（55–230）、`routes.go`（1–30、150–200） | `NewAssembleOnly` 创建 `static_dir`/`_admin` 请求模式 0755（`:85,89`）；`RunStartupRecovery` `openGuard` 时跳过 `EnsureVecIndex`/`EnsureFTS`（`:210-222`）；`App()` 注册 `e2eGuardMiddleware`（`routes.go:12`）；`activate` 路由 `routes.go:180`，`features` 路由 `routes.go:178` |
| `nl -ba internal/server/admin.go`（150–220、320–430、450–520）、`contacts.go`（40–135）、`grep -rn e2ePostMutationGuard` | `e2ePostMutationGuard` 仅出现在 `admin.go:184`、`:352`、`:406`；`handleAdminActivateUser`（`contacts.go:46-128`）更新密码 `:108` 与 `ActivateUserOrg` `:118`；`handleAdminUpdateUserFeature`（`admin.go:470-503`）调用 `UpsertUserOrgFeature` `:498`，均未调用守卫 |
| `nl -ba cmd/workbench/main.go`、`internal/config/config.go`（100–230、420–515） | 目录创建 `:80-89` 在 `OpenE2EVerified` `:99` 之前；`LoadOrCreateSecret` `:118`；E2E 配置校验/显式文件校验/监听前复核与 V3 描述一致 |
| `nl -ba internal/server/e2e_init_guard.go`、`internal/server/e2e_probe.go`、`git diff internal/server/audit.go internal/db/db.go internal/sqlitevec/vec.go` | latch 语义、Step A/B 失败 latch、校验错误不 latch、`e2ePostMutationGuard`、`/api/set-password` 审计跳过、`MarkInterruptedRuns`/`DB.Close` 释放边车锁、`AutoChecked` 与 V3 描述一致；`db.go:148` legacy DSN 含 `_foreign_keys=on` |
| `nl -ba frontend/tests/pet/stage10_1a/e2e_harness.py`（1–60、1400–1430、2375–2405、2510–2550、2905–3030）、`ai_stub.py`（150–240）、`grep` 关键实现 | Chrome 实际参数与 V3 §3.2 所列完全一致；残留扫描与 `CLEAN` 条件、root 已死不遍历子进程、`cleanup.json`/runRoot 保留逻辑、`ai_stub.py` healthz 无 token/`scenario` 与 `state` 校验控制 token/`ThreadingHTTPServer` 均与 V3 一致 |
| `grep -n '^func Test'`（Go 测试文件）、`grep -n 'def test_'`（3 个 Python 测试文件）、`wc -l` | V3 §5.1 所列 Go 用例名存在；Python 用例数 7+8+6=21 实测一致；`e2e_schema_digest_test.go` 的 4 个用例属 HEAD 已跟踪基线文件，非未提交实现 |
| `find internal/db/migrations -maxdepth 1 -name '*.up.sql' \| LC_ALL=C sort \| xargs cat \| sha256sum`；`ls .../*.sql \| wc -l` | 62 个 SQL / 31 个 up；摘要 `cc3ac983…9e50`，与 `e2e_bootstrap.go:30` 一致 |
| `git ls-files --error-unmatch internal/db/inbox_audit.go internal/server/mail_test.go`；`git status --short`；`git log -1 --format='%h %s'` | 两文件均被跟踪、工作树干净；最近提交 `f02cc7c feat(inbox): standalone inbox and run evidence page`（F-10 核实） |
| `ls -la .project-execution/stages/2026-12-23_pet-e2e-governance/review-reports/`；`git status --porcelain=v1 docs/` | 审查开始前仅 V1/V2 审查报告，`DEL-011` 目标文件不存在；既有治理文档未被修改（仅未跟踪） |
| `diff -u`（V2 设计 vs V3 设计）；`nl`/`sed` 读取 V2/V3 审查、Manifest、DEL-012、V1 审查、DEL-001/005、遗留设计/报告 | 逐项核对 V3 相对 V2 的全部修订仅围绕 N-01～N-05 及版本/治理状态更新；无其他正文改动 |

未执行（明确）：未运行 `go test`、`go build`、`python3 -m unittest`、Harness、Chrome/CDP、Vite、AI stub 或任何数据库访问；未运行 `gofmt`/lint；未验证 Mermaid 渲染、Chrome/Node/Go 版本可用性；未读取 `.env` 或真实密钥/凭据。

## 4. N-01～N-05 逐项核对表

| 发现 | V2 级别 | V3 对应位置 | 核对结论 | 证据与说明 |
|---|---|---|---|---|
| N-01 Manifest 阶段摘要/替代关系/新产物哈希锚点不一致 | MEDIUM | §0.2 第 37 行；§1.3 第 81 行；Manifest 第 17–28、99/123/195/219/266/290、328–346 行 | **已闭合** | Manifest 摘要表已登记 12 项；`DEL-003`/`DEL-004`/`DEL-007` 为 `ARCHIVED`，`DEL-008` 为 `VERIFIED` 且 `Superseded By DEL-011 V3（已登记，待创建）`，`DEL-010` 为 `VERIFIED` 且 `Supersedes DEL-007 V2`，`DEL-011` 为 `NOT_CREATED` 且 `Supersedes DEL-008 V2`；阶段摘要数量/状态与摘要表及文件实测一致；第 335–345 行已为 DEL-001～DEL-010、DEL-012 登记行数/字节/SHA-256，与实测逐一一致。DEL-011 审查前不存在，与 `NOT_CREATED` 一致。 |
| N-02 `CLOSED` 不变量接入接口表述过宽 | LOW | §0.2 第 38 行；§3.1 第 141 行；§4 第 164 行；§5.2 第 10 项；§6.3 第 217 行；§7 第 234 行；§8 第 242 行 | **已闭合** | V3 明确仅 `handleAdminCreateUser`（`internal/server/admin.go:184`）、`handleAdminUpdateUser`（`:352`）、`handleAdminDeleteUser`（`:406`）调用 `e2ePostMutationGuard`；`POST /api/admin/users/{id}/activate`（`internal/server/routes.go:180`、`internal/server/contacts.go:46-128`，会更新密码 `:108` 与 `ActivateUserOrg` `:118`）和 `PATCH /api/admin/users/{id}/features/{code}`（`routes.go:178`、`internal/server/admin.go:470-503`，调用 `UpsertUserOrgFeature` `:498`）未接入，并已列入覆盖缺口与用户决策项。 |
| N-03 “既有库缺失 WAL/SHM 按可选处理”未标注为与遗留设计偏差 | LOW | §0.2 第 39 行；§3.1 表格第 129 行及第 131 行；§4 第 165 行；§5.2 第 12 项；§6.1 第 215 行；§7 第 234 行；§8 第 242 行 | **已闭合** | 遗留设计 `STAGE10_1A_2_E2E_HARNESS_DESIGN.md:650` 实际要求“预存在/缺失/替换/inode 变化/多 fd → fail closed/UNSUPPORTED”；实现 `e2eOptionalWALSHMIdentity` 在缺失时返回 `(0,0,nil)`（`internal/db/e2e_bootstrap.go:906-918`），预存则在 `e2eCheckFileIdentity` 拒绝（`:224-228`）。V3 已在表格、§6.1、§8 明确标为与遗留设计不一致的偏差，并要求用户决定整改或接受。 |
| N-04 `OPEN` 跳过项遗漏 RAG DDL（`EnsureVecIndex`/`EnsureFTS`） | LOW | §0.2 第 40 行；§3.1 第 140 行；§4 第 169 行；§5.2 第 11 项 | **已闭合** | `internal/server/server.go:210-222` 明确 `if cfg.AI.Embedding.Enabled() && !openGuard { EnsureVecIndex...; EnsureFTS... }`，注释为避免 OPEN 态 DDL/回填写入；V3 §3.1/§4 已补充该跳过项，并在 §5.2 记录直接测试缺口。 |
| N-05 精度/措辞（错误码、目录权限、`--no-sandbox` 沿革、CHANGELOG 行号） | INFO | §0.2 第 41 行；§3.1 表格第 124/126 行及第 132 行；§6.9 第 223 行；§6.11 第 225 行 | **已闭合** | ① 错误码已拆分：`e2eCheckFileIdentity` 对路径/类型/0600/nlink/dev-ino/父目录不符返回 `db_identity_mismatch`（`internal/db/e2e_bootstrap.go:185-222`），预存 WAL/SHM/journal 返回 `db_preflight_wrote`（`:224-228`），非 0 大小返回 `e2e_existing_db_unsupported`（`:209-210`）；② `NewAssembleOnly` 的 `os.MkdirAll(..., 0755)`（`server.go:85,89`）发生在 `e2eEnsureUmask`（`e2e_bootstrap.go:94-96,272,725`）将进程 umask 设为 0077 之后，故新建 `_admin` 有效模式为 0700，`static_dir` 通常由 `main.go:85-89` 在 umask 前创建；③ 遗留设计 `:372` 确含 `--no-sandbox`，当前实现亦包含，缺失的是另外 4 个参数（`e2e_harness.py:1407-1420`）；④ `CHANGELOG.md:82` 位于 Mode A 条目内，第 76–77 行为第 82 行之前的 Vite 插件/运行时守卫实现描述，行号关系已修正。 |

**N-01～N-05 核对统计**：**已闭合 5 项 / 部分闭合 0 项 / 未闭合 0 项**。

### 4.5 Manifest 与治理记录专项核对

- **状态与替代关系**（`.project-execution/project-management/DELIVERABLE_MANIFEST.md:17-28, 80-318`）：
  - `DEL-003` V1 `ARCHIVED` / `Superseded By DEL-007 V2`（第 94、99 行），与 `DEL-007` `Supersedes DEL-003 V1`（第 194 行）对称；
  - `DEL-004` V1 `ARCHIVED` / `Superseded By DEL-008 V2`（第 118、123 行），与 `DEL-008` `Supersedes DEL-004 V1`（第 218 行）对称；
  - `DEL-007` V2 `ARCHIVED` / `Superseded By DEL-010 V3`（第 190、195 行），与 `DEL-010` `Supersedes DEL-007 V2`（第 266 行）对称；
  - `DEL-008` V2 `VERIFIED` / `Superseded By DEL-011 V3（已登记，待创建；创建后归档）`（第 214、219 行），与 `DEL-011` `NOT_CREATED` / `Supersedes DEL-008 V2`（第 286、290 行）对称；与任务给定关系一致；
  - `DEL-010` V3 `VERIFIED` / `Review Reference UNKNOWN（待 DEL-011）`（第 262、264 行）；`DEL-011` 路径指向本报告文件，审查前不存在（第 27、281、286 行）。
- **阶段结束更新**（第 328–346 行）：已登记 12 项（DEL-001～DEL-012）；`VERIFIED` 8 项（DEL-001/002/005/006/008/009/010/012）、`ARCHIVED` 3 项（DEL-003/004/007）、`NOT_CREATED` 1 项（DEL-011）、`UNDER_REVIEW` 0 项、`ACCEPTED` 0 项，与摘要表逐项一致；第 335–345 行哈希锚点与 §2 实测一致；第 346 行说明 V3 待审、独立实施审查/验收/基线未创建，符合实际。
- **结论**：N-01 已解决，Manifest 阶段结束摘要、双向替代关系、新产物哈希锚点与文件实测一致。

## 5. V1 发现 F-01～F-13 状态确认

| 发现 | V2 复审状态（`DEL-008`） | V3 状态确认 | 核对说明与证据 |
|---|---|---|---|
| F-01 既有 DB WAL/SHM 行为、崩溃重启路径 | 部分闭合 | **已闭合** | 原残余 N-03 已处理：V3 §3.1 表格/第 131 行、§6.1 第 215 行明确缺失容忍与遗留设计 `:650` 不一致；源码 `e2e_bootstrap.go:224-228,860-897,906-918` 与描述一致 |
| F-02 清理残留/runRoot/DB fd 契约 | 已闭合 | **保持闭合** | 未改动该部分；`e2e_harness.py:2379-2396,2513-2544,2911-3024` 与 V3 §3.2/§4/§6.7 一致 |
| F-03 引导码与 latch 语义 | 已闭合 | **保持闭合** | 未改动；`e2e_init_guard.go:74-125`、`config.go:119-142`、`main.go:125-130` 与 V3 §3.1/§6.5 一致 |
| F-04 `OPEN` 预写 `app_secrets`/白名单/目录 | 已闭合 | **保持闭合** | V3 更新目录模式精度；`main.go:118`、`secrets.go:13-41`、`server.go:85,89`、`e2e_bootstrap.go:604-620`、`e2e_init_guard.go:26-32` 与 V3 §3.1 一致 |
| F-05 连接级 PRAGMA 持久性与重连风险 | 已闭合 | **保持闭合** | 未改动；`e2e_bootstrap.go:286,291-294,345-367,449-467,508,668-687,737,742-745,898`、`db.go:148` 与 V3 §3.1/§4/§6.6 一致 |
| F-06 与遗留设计偏差（Chrome/stub/healthz） | 已闭合 | **保持闭合** | V3 修正 `--no-sandbox` 沿革；`legacy:372`、`e2e_harness.py:1407-1420`、`ai_stub.py:219-232,419`、10.1B 设计 `:125,127` 与 V3 §3.2/§3.3/§6.9 一致 |
| F-07 Manifest 与 DEL-006 不一致 | 部分闭合 | **已闭合** | 原残余 N-01 已处理；Manifest 状态/摘要/关系/锚点核对见 §4.5 |
| F-08 Mode B 路由探针覆盖范围 | 已闭合 | **保持闭合** | 未改动；V3 §3.2/§5.1/§5.2 仍明确仅 Mode A 全量、Mode B 单路由 |
| F-09 CHANGELOG/Harness 文件头过时矛盾 | 已闭合 | **保持闭合** | V3 §6.11 修正行号关系；`CHANGELOG.md:82`、`e2e_harness.py:12` 实测存在矛盾描述，V3 未修改文件 |
| F-10 `inbox_audit.go`/`mail_test.go` 跟踪状态 | 已闭合 | **保持闭合** | 实测两文件已跟踪、工作树干净、`f02cc7c`，与 V3 §6.12 一致 |
| F-11 缺少输入哈希、R9 实际值 | 已闭合 | **保持闭合** | V3 §1.2 所有输入行/字节/SHA-256 与实测一致；R9 第 5/14 行实际值一致 |
| F-12 用例级追溯与覆盖缺口 | 已闭合 | **保持闭合** | Go 用例名与 Python 21 项实测一致；V3 §5.2 缺口清单已补充 N-02/N-03/N-04 |
| F-13 架构细节未展开 | 已闭合 | **保持闭合** | V3 §3.1 补充 `EnsureVecIndex`/`EnsureFTS` 跳过（N-04）；`AutoChecked`、`NewAssembleOnly`、`DB.Close`、umask、中间件/路径匹配与源码一致 |

**V1 发现核对统计**：**13 项全部处于已闭合状态（13 已闭合 / 0 部分闭合 / 0 未闭合）**，其中 F-01、F-07 由 V2 的“部分闭合”转为已闭合，其余 11 项保持闭合；无 CRITICAL/BLOCKER/HIGH/MEDIUM 未闭合问题。

## 6. 新发现（分级、证据与建议）

### R3-01（INFO，非阻塞）§3.1 表格行标签 `Fresh 与既有库预检（requireEmpty=false）` 对 Fresh 分支不准确

- **位置**：`DEL-010` V3 §3.1 第 126 行（WAL/SHM 表格第 3 行）。
- **证据**：`OpenE2EFresh` 以 `requireEmpty=true` 调用 `e2eCheckFileIdentity`（`internal/db/e2e_bootstrap.go:259`），`OpenE2EVerified` 以 `requireEmpty=false` 调用（`:531`）；预存 `-wal`/`-shm`/`-journal` 的拒绝逻辑与 `requireEmpty` 无关（`:224-228`）。V3 上一行已正确写明 `e2eCheckFileIdentity(..., true)`，本行括号中的 `requireEmpty=false` 与上一行冲突，实际仅适用于既有库预检。
- **影响**：仅措辞精度问题，不改变“Fresh 与既有库均拒绝预存 WAL/SHM/journal”的实质描述（该行为与源码一致）。
- **建议**：后续修订可将标签改为“Fresh 与既有库预检（WAL/SHM/journal 检查与 `requireEmpty` 无关）”或拆回两行。

### R3-02（INFO，非阻塞；DEL-012 文本）决策记录选项文字将 V3 误写为 `DEL-007`

- **位置**：`.project-execution/stages/2026-12-23_pet-e2e-governance/decisions/STAGE10-1_DECISION_RECORD_DESIGN_V3_AND_DISPOSITION_V1.md:18`（DEC-20261223-006 Available Options 1）。
- **证据**：该行写“新建 DEL-007 追溯设计 V3（修正 N-02～N-05）”；但 Manifest 将 V3 登记为 `DEL-010`、`DEL-007` 为 V2（Manifest 第 23、26 行），且 DEL-012 自身 `Authorization Scope` 第 25 行使用 `STAGE10-1_DESIGN_PET_E2E_HARNESS_V3.md` 路径、`Related Deliverables` 第 31 行正确列 `DEL-010 V3`。
- **影响**：决策记录选项文字与产物编号不一致，可能影响人工追溯阅读；授权范围与路径本身无歧义，不影响 V3 有效性。
- **建议**：后续维护时更正为“新建追溯设计 V3（DEL-010）”或等价表述；本 Reviewer 未修改该文件。

## 7. 总体结论

**总体结论：`PASS`（通过，附非阻塞说明）。**

### 7.1 理由

1. **N-01～N-05 全部闭合（5/5）**：N-01 Manifest 治理记录已与文件实测一致；N-02 明确限定 `CLOSED` 不变量接入接口并列明 `activate`/`features` 未接入端点；N-03 明确披露缺失 WAL/SHM 处理与遗留设计 `:650` fail closed 要求的偏差并列入用户决策项；N-04 补充 `OPEN` 跳过 `EnsureVecIndex`/`EnsureFTS`；N-05 错误码、目录有效权限、`--no-sandbox` 沿革与 CHANGELOG 行号关系均已按源码/文档实测修正。
2. **V1 发现 F-01～F-13 全部处于闭合状态（13 已闭合 / 0 部分闭合 / 0 未闭合）**：原 V2 部分闭合的 F-01、F-07 已分别随 N-03、N-01 闭合，其余 11 项保持闭合。
3. **V3 未引入实质性新事实错误或高风险遗漏**：仅存在 2 项 INFO（R3-01 §3.1 表格标签措辞、R3-02 DEL-012 选项文字将 V3 误写为 DEL-007）；无 CRITICAL/BLOCKER/HIGH/MEDIUM/LOW 新发现，均不阻塞本复审结论。
4. **证据边界**：本报告为纯静态只读审查；未运行测试、构建、服务、Chrome/Vite/stub 或数据库操作。`DEL-005` 的 T-01～T-11 结果只是 Maintainer 执行记录，本 Reviewer 未验证；遗留报告中的测试结论亦仅为报告主张，本 Reviewer 未复跑。本报告不构成独立实施审查或用户验收依据。

### 7.2 强制声明

- **事后设计复审（含 `PASS`/`CONDITIONAL PASS`）不等于原实施行为获得追溯性授权，不构成现有未提交实现的设计批准、实施接受或用户验收，也不替代用户对现有实现保留/整改/回退的决定与验收。**
- 本 Reviewer 未执行测试；`DEL-005` 测试结果仅为 Maintainer 执行记录，非本 Reviewer 验证。
- 用户处置策略选择（`DEC-20261223-007`，“保留并继续审查”）不自动授权独立实施审查或代码修改；独立实施审查、整改范围、用户验收、基线冻结及 Commit/Push/部署仍需用户另行明确授权或决定。
- 本报告仅新建 `.project-execution/stages/2026-12-23_pet-e2e-governance/review-reports/STAGE10-1_DESIGN_REVIEW_PET_E2E_HARNESS_V3.md`，未修改任何其他文件；未读取或输出 `.env`、真实密钥或凭据值。
- 截至本报告写入前，`DELIVERABLE_MANIFEST.md` 中 `DEL-011` 仍为 `NOT_CREATED`、`DEL-010` 的 `Review Reference` 为待复审；本报告创建后的 Manifest 登记与状态更新需由 Maintainer 在授权范围内执行，本 Reviewer 未修改 Manifest。

（报告结束；本 Reviewer 仅新建本文件，未修改任何其他文件。）
