# STAGE10-1 RETROSPECTIVE DESIGN REVIEW / 桌宠 E2E Harness 与 AI Local-Stub 事后设计审查报告

## 1. 报告元数据

- **文档类型**：`RETROSPECTIVE DESIGN REVIEW`（事后设计审查报告；Deliverable `DEL-004`，V1）
- **审查日期**：2026-12-23
- **项目 / 分支 / HEAD**：`/data/workspace/workbench` / `main` / `92608f0a7022cbcf42a007358d3241fa03601e35`
- **实际执行者**：独立 Reviewer（独立 Agent 实例）
- **执行方式**：由调用方通过独立 Agent 调用启动；本 Reviewer 仅执行只读核对，并仅新建本审查报告文件。
- **独立性说明**：本 Reviewer 与 `DEL-003`（追溯设计）作者非同一 Agent 实例/会话上下文，未参与 `DEL-003` 撰写；但本审查仍受“不得代表用户批准设计或作验收决定”的限制。
- **审查范围**：
  - 审查对象：`DEL-003` `.project-execution/stages/2026-12-23_pet-e2e-governance/design/STAGE10-1_DESIGN_PET_E2E_HARNESS_V1.md`（V1）。
  - 对照输入：`DEL-001` 现状调查、`.project-execution/project-management/DELIVERABLE_MANIFEST.md`、阶段 Decision Record、遗留设计与报告、当前未提交 Go 实现/测试、`frontend/tests/pet/stage10_1a/` Harness 与 AI stub 实现/测试。
  - 审查维度：完整性、正确性与一致性、流程合规、风险与证据、分级结论。
- **操作约束遵守**：未修改被审查设计/调查/Manifest/决策记录/遗留文档/配置/业务代码/测试；未执行 `git add/commit/push/stash/checkout/reset`；未运行测试、未启动/停止服务、未初始化/访问数据库、未安装依赖、未部署；未读取/输出 `.env`、真实密钥、SMTP/AI 凭据值；除本报告外未创建任何文件或目录。

## 2. 输入文件核对

### 2.1 审查与治理输入（实测 SHA-256）

| 文档 | 版本/类型 | 行数/字节 | 实测 SHA-256 | 核对结果 |
|---|---|---|---|---|
| `.project-execution/stages/2026-12-23_pet-e2e-governance/design/STAGE10-1_DESIGN_PET_E2E_HARNESS_V1.md` | V1 / `DESIGN` | 121 行 / 13789 字节 | `9ffde36e1f67a9777c5df0b9fa40a41ede32024ef5f96a1b9b852d76690dcc5a` | 与任务给定期望值一致；同时与 Manifest 第 185 行一致 |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/discovery/STAGE10-1_DISCOVERY_PET_E2E_HARNESS_V1.md` | V1 / `DISCOVERY` | 91 行 / 8922 字节 | `5305f311c5bdaa8e49b27c9c777995a413d90b7ee3d2df8b75ec8f50ed77c11a` | 与任务给定期望值一致；同时与 Manifest 第 183 行一致 |
| `.project-execution/project-management/DELIVERABLE_MANIFEST.md` | V1 / Manifest | 192 行 / 11674 字节 | `9ad216fe06635f66f10aca55c65d577ee472631eba435a588df55e9f9edd1e3b` | 任务未给期望哈希；记录实测值，内容与相关发现见 F-07 |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/decisions/STAGE10-1_DECISION_RECORD_RETROSPECTIVE_SCOPE_V1.md` | V1 / `DEL-002` | 52 行 / 4605 字节 | `fe7e9e8a9600a7b9c40ad000d9639e440a033a5bfda4279e3117e1d704a22a4f` | 与 Manifest 第 184 行一致 |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/decisions/STAGE10-1_DECISION_RECORD_REVIEW_AND_VERIFICATION_V1.md` | V1 / `DEL-006` 文件 | 52 行 / 4334 字节 | `f6f5a4f30abcae85fad4ed38a60e29b19c13c054ce9bf378d89c29a555eb4600` | 文件存在，含 `DEC-20261223-003`（本审查授权）与 `DEC-20261223-004`；但 Manifest 仍标 `NOT_CREATED`（见 F-07） |

### 2.2 遗留输入文档（只读核对，实测 SHA-256）

| 遗留文档 | 跟踪状态 | 实测 SHA-256 |
|---|---|---|
| `frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_DESIGN.md` | 已跟踪（HEAD） | `75d861439bad8930ce1844a2c2e257b88d0bdd71ff83c70b65a87d5ffe146729`；与 R9 报告第 6 行记录一致 |
| `frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW_R9.md` | 已跟踪（HEAD） | `3ff4f304265e7cc340dbff139e14b1fa95bc462ae4dfe73400b4b5148708366d` |
| `frontend/src/pet2d/docs/STAGE10_1A_1_TEST_INFRASTRUCTURE_INVESTIGATION.md` | 已跟踪（HEAD） | `bf3e32ec9027c5a65a7f0a99463eee1615a90517981a1c88a2d24db8e7d20760` |
| `frontend/src/pet2d/docs/STAGE10_1A_2_PHASE0_SERVER_IMPLEMENTATION_REPORT.md` | 未跟踪 | `9358c876121406043a22effbde632fc7d9d30f03ca29b8ada063709ecbf45ea3` |
| `frontend/src/pet2d/docs/STAGE10_1A_2_PHASE1_STRICT_GUARD_AND_CANCELLATION_REPORT.md` | 未跟踪 | `02eb20714f12eae3fa9e09c8301451a334a85aa7680355e030819b75de08f946` |
| `frontend/src/pet2d/docs/STAGE10_1B_AI_LOCAL_STUB_DESIGN.md` | 未跟踪 | `d9dbf4e4fb9daa30439f266bb966ce4343b8b6dee0ea65c2a1e17a9fa0d54453` |
| `frontend/src/pet2d/docs/STAGE10_1B_AI_LOCAL_STUB_IMPLEMENTATION_REPORT.md` | 未跟踪 | `fea7f8467701e5248c64a6457acfd08cc7cd9c095995c96a3938d0a96f852ebe` |

### 2.3 未提交实现范围核对

- `git diff --stat`：10 个已跟踪文件修改，`+578/-51`，与 `DEL-001` §1.2 一致。
- 未跟踪实现/测试：`internal/db/e2e_bootstrap.go`（918 行）、`e2e_bootstrap_test.go`（342）、`e2e_init_guard.go`（488）、`e2e_init_guard_test.go`（143）；`internal/server/e2e_init_guard.go`（149）、`e2e_init_guard_test.go`（189）、`e2e_probe.go`（325）、`e2e_probe_test.go`（160）；`frontend/tests/pet/stage10_1a/` 8 个文件（`e2e_harness.py` 3075 行、`ai_stub.py` 447 行、`vite-runtime-guard.mjs` 744 行等）。
- 迁移摘要复算：`internal/db/migrations` 共 62 个 `*.sql`、31 个 `*.up.sql`；按字典序原样拼接的 SHA-256 为 `cc3ac983b43ec8d4ec22ae29a337577e8a503b0861f0a119f982e162d0659e50`，与 `internal/db/e2e_bootstrap.go:30` 及设计第 60 行一致。

## 3. 审查方法与本轮实际执行的只读操作

本报告为**纯静态只读核对**：未运行任何 Go/Python/Node 测试、未构建、未启动服务/浏览器、未访问数据库。因此，遗留报告中的全部测试结论仅作为“**遗留报告主张，本 Reviewer 未执行测试**”记录，不表述为已验证 PASS。

实际执行命令及关键输出摘要：

| 命令 | 关键输出 |
|---|---|
| `git rev-parse --abbrev-ref HEAD`、`git rev-parse HEAD` | `main` / `92608f0a7022cbcf42a007358d3241fa03601e35` |
| `git status --short`、`git status --porcelain=v1`、`git diff --name-status`、`git diff --stat` | 10 个 `M` 文件（`CHANGELOG.md`、`cmd/workbench/main.go`、`internal/config/config.go`、`config_test.go`、`internal/db/db.go`、`internal/server/{admin,audit,routes,server}.go`、`internal/sqlitevec/vec.go`）；未跟踪 `.project-execution/project-management/`、`.project-execution/stages/`、4 个遗留报告、`frontend/tests/pet/stage10_1a/`、8 个 `internal/db` 与 `internal/server` E2E 文件；无删除/重命名/已暂存改动 |
| `git log --oneline -5` | HEAD `92608f0`（stage 10.2-10.6），上一提交 `9bb61b3`（与 R9 记录基线 HEAD 一致） |
| `sha256sum`（全部输入文档） | 见 §2 表格；`DEL-003`、`DEL-001`、`DEL-002` 与 Manifest 记录一致；`DEL-006` 文件存在但 Manifest 标 `NOT_CREATED` |
| `wc -l`（设计/实现/遗留报告/测试） | 见 §2.1、§2.3；`test_*.py` 测试数静态核对为 7+8+6=21，与设计 §5 的“21 项”一致 |
| `find internal/db/migrations -maxdepth 1 -name '*.up.sql' \| LC_ALL=C sort \| xargs cat \| sha256sum`；`ls *.sql \| wc -l` | 62 / 31 / `cc3ac983…9e50` |
| `grep -n "^func Test" internal/config/config_test.go ...` | 列出 5 个 Go 测试文件全部测试函数；用于测试设计覆盖核对（F-12） |
| `git ls-files --error-unmatch internal/db/inbox_audit.go internal/server/mail_test.go`；`git status --short` 两文件；`git log -1 --` | 两文件均被 Git 跟踪且工作树干净，最近提交 `f02cc7c`（F-10） |
| `sed`/`nl`/`grep` 读取设计、调查、Manifest、决策记录、遗留报告、Go/Python/Node 实现与测试 | 逐项对照设计描述与源码行号；证据见 §5 |

未执行（明确）：
- 未运行 `go test`、`go build`、`unittest`、Harness、Chrome/CDP、Vite 或 stub 进程；
- 未运行 `gofmt`、lint、静态分析器（除上述只读文本检索）；
- 未验证 Mermaid 渲染、遗留报告测试结果、外部依赖版本/Chrome/Node 实际可用性；
- 未修改任何输入文件。

## 4. 审查结果概览

### 4.1 完整性检查

| 审查要求 | 设计覆盖位置 | 结论 |
|---|---|---|
| RETROSPECTIVE DESIGN 显著标记、补写原因与缺失流程 | 标题、头部引用块、§1、§7、§8 | 通过；明确非事前批准、不具追溯授权；缺口流程按 `NOT_CREATED`/遗留流程之外说明 |
| 目标/非目标/范围/禁止事项 | §2 | 通过；但 §2.3 对 `CHANGELOG.md` 的范围内内容矛盾未披露（F-09） |
| 架构与状态转换 | §3.1–§3.3 | 基本覆盖；存在多项与源码不一致/未披露项（F-01、F-03、F-04、F-05、F-06） |
| 并发/一致性/持久化/恢复 | §4 | 有覆盖；但清理残留/runRoot 契约与实现矛盾（F-02），连接级 PRAGMA 持久性未披露（F-05） |
| 测试设计 | §5 | 有测试类别表；但仅为遗留测试摘要，缺少用例级映射与显式覆盖缺口（F-12），所有结果标 `UNKNOWN` 诚实 |
| 验收标准 | §5 末段 | 通过；要求后续实际执行并记录命令/环境/输出，`UNKNOWN`/`NOT COVERED` 不得表述为通过 |
| 已知偏差/风险/UNKNOWN | §6 | 覆盖遗留已报偏差；遗漏 F-01/F-04/F-05/F-06/F-09 等实际偏差，§6.8 的 `UNKNOWN` 可由只读命令消解（F-10） |
| 回滚方案与未决问题 | §7、§8 | 通过；保留/整改/回退均要求用户明确决定与单独授权，未决问题列出用户决策点 |
| 遗留审查与本 Skill 流程区分 | 头部、§1、§5、§7、§8 | 基本通过；明确 R9 为遗留流程、独立审查未完成、10.1B 审批记录 `UNKNOWN`；对照材料中 R9 路径/HEAD 实际值与当前不一致（见 F-11 与 §4.2） |

### 4.2 正确性与一致性检查摘要

- **已验证一致的部分**：
  - 设计 §3.1 对 `server.host`/`server.e2e` 校验（loopback、64 位 hex nonce、`run_id`、`init_guard`、DB dev/ino）、显式配置规范绝对路径/0600/监听前 SHA-256 复核、只读探针（`routes`/`route-probe`/`identity` 12 字段、常量时间 nonce、不回显、不访问 DB）与源码一致（`internal/config/config.go:114-142, 463-494`、`cmd/workbench/main.go:55-72, 159-178`、`internal/server/e2e_probe.go:26-35, 124-177, 180-253`）。
  - `OpenE2EFresh`/`OpenE2EVerified` 状态机、31 个 up 迁移摘要、`umask 0077`、边车锁、fresh WAL/SHM fd 唯一性、旧库 fail closed 不迁移、`INITIALIZING→BROKEN` 条件持久化、Step A/B 事务 CAS 等主要机制与源码一致（`internal/db/e2e_bootstrap.go:90-138, 255-525, 530-918`、`internal/db/e2e_init_guard.go:334-488`）。
  - `NewAssembleOnly`/`RunStartupRecovery`、`OPEN` 跳过清理/RAG/调度、`CLOSED` 执行 `MarkInterruptedRuns`、管理员用户写后 `CLOSED` 不变量、`BROKEN` 503 中间件与单次 Shutdown 回调与源码一致（`internal/server/server.go:67-225, 380-390`、`internal/server/e2e_init_guard.go:39-70, 127-149`、`internal/server/admin.go:184, 352, 406`）。
  - Harness 状态机、`OUTCOME_UNKNOWN`/`NOT_SENT`/epoch、abort 拒绝新 GET/POST、连接打断、`cleanupStatus`/`artifacts/cleanup.json`、`ai_stub.py` 场景与脱敏统计、preflight 配置校验等主要描述与源码一致（`frontend/tests/pet/stage10_1a/e2e_harness.py:83-249, 500-920, 2509-3028`、`ai_stub.py:39-160, 199-360, 414-442`）。
- **已验证不一致或未披露的部分**：见 §5 分级发现。
- **遗留报告主张（本 Reviewer 未执行测试）**：Phase 0/Phase 1/10.1B 报告中的 `go test`、21 项 Python 单测、Mode A/B 检查项、Go 全量回归等结果均为遗留报告主张；本 Reviewer 仅静态核对测试文件存在性与用例名称，不确认其当前工作树实际通过情况。
- **R9 基线事实核对**：R9 报告第 5/14 行记录项目路径 `/data/workspace/tmp/workbench`、HEAD `9bb61b303d2faeb636e6115ebbd3e22480e29d65`、12 个未跟踪文档/0 个 tracked 修改；当前为 `/data/workspace/workbench`、HEAD `92608f0…`、10 个 tracked 修改与多组未跟踪文件。设计 §6.9 已声明“不一致”，但未记录两侧实际值。
- **10.1B 审批事实核对**：`STAGE10_1B_AI_LOCAL_STUB_DESIGN.md:13,329` 要求人工批准后实施；`STAGE10_1B_AI_LOCAL_STUB_IMPLEMENTATION_REPORT.md:4` 称“已批准实施”；只读输入中未找到实际审批记录，状态为 `UNKNOWN`。设计 §1 已如实标为 `UNKNOWN`。

## 5. 分级发现

### 5.1 汇总

| 级别 | 数量 | 编号 |
|---|---:|---|
| BLOCKER | 0 | — |
| HIGH | 1 | F-01 |
| MEDIUM | 6 | F-02～F-07 |
| LOW | 5 | F-08～F-12 |
| INFO | 1 | F-13 |

### 5.2 详细发现

#### F-01（HIGH）既有 DB 的 WAL/SHM 行为描述与实现不一致，未披露崩溃后重启失败路径

- **证据**：
  - 设计 §3.1 第 57–60 行称 `OPEN` 空库、初始化前业务表为空，并笼统写“WAL/SHM 身份与 fd 唯一性校验”；§6.1 第 99 行称“既有 DB 缺失 WAL/SHM：实现暂按可选处理，仅存在但身份/权限不符 fail closed”。
  - 实现：`internal/db/e2e_bootstrap.go:224-228` 的 `e2eCheckFileIdentity` 对所有 `-wal`/`-shm`/`-journal` 只要存在（含合法 0600 文件）即返回 `db_preflight_wrote: unexpected ... before open`；该函数在 `OpenE2EVerified` 第 531 行以 `requireEmpty=false` 被调用，因此**既有合法 DB 只要残留任意 WAL/SHM，都会在开库前失败**，不会进入第 860–897 行的状态分类/`e2eOptionalWALSHMIdentity` 逻辑。
  - 测试 `internal/db/e2e_bootstrap_test.go:302-317` 只覆盖“0600 以外的畸形 WAL 被拒绝”，未覆盖合法残留 WAL/SHM 的既有库；`e2e_bootstrap.go:906-918` 的“可选 WAL/SHM 身份”仅发生在已成功通过预检并授权服务之后。
  - 影响：若守卫进程异常退出（如被 SIGKILL）留下 `-wal`/`-shm`，下次同一 CLOSED/OPEN 库启动会以 `db_preflight_wrote` 失败，而不是设计所暗示的“缺失可选、仅坏身份失败”。设计未披露该恢复/重启语义，可能让用户误判可恢复性。
- **说明**：遗留设计 `STAGE10_1A_2_E2E_HARNESS_DESIGN.md:650` 本身要求“WAL/SHM 预存在/缺失/替换/inode 变化/多 fd → fail closed”，因此实现拒绝预存 WAL/SHM 并非必然错误；但 `DEL-003` 作为对当前实现的追溯描述，必须准确区分“fresh 禁止预存”“既有库任何预存 WAL/SHM 都被预检拒绝”“缺失被实现放宽为可选”三件事，并说明异常退出后的恢复限制。
- **建议**：修正设计 §3.1/§6.1 描述，明确三态行为与崩溃重启影响；补充“合法 0600 WAL/SHM 预存的既有库”测试与恢复策略（或列为待用户决定整改项），并同步 §4 恢复要求。

#### F-02（MEDIUM）清理残留/runRoot/DB fd 契约与实现不一致，清理保障存在遗漏

- **证据**：
  - 设计 §4 第 81 行称“进程清理仅针对已校验 PID+starttime 的成员；残留进程/端口/runRoot 核验结果必须为 `CLEAN`，否则即使主流程通过也判失败”；§3.2 第 70 行又称“失败保留 runRoot 与 `artifacts/cleanup.json`”。
  - 实现：`frontend/tests/pet/stage10_1a/e2e_harness.py:2529-2544` 的 `verify_cleanup_residual` 只检查 `WB_E2E_RUN_ID` 环境变量命中的进程与 backend/CDP/ai-stub/Vite 端口，`clean = not residual_procs and not residual_ports`，**不检查 runRoot 是否存在，也不检查 DB/WAL/SHM fd 是否已释放**；第 2958 行 `cleanup_ok` 未纳入 runRoot，第 2970 行 `cleanupStatus = CLEAN if cleanup_ok else CLEANUP_FAILED`，第 3022–3024 行在失败时保留 runRoot 而 `cleanupStatus` 仍可为 `CLEAN`。
  - 遗留设计 `STAGE10_1A_2_E2E_HARNESS_DESIGN.md:453` 要求残留验证包含“本次监听端口/DB fd/WAL/SHM fd 已释放”；设计 §5/§4 未记录该检查缺失。
  - 额外实现逻辑：`cleanup_process_tree` 第 2395–2397 行在 root 进程已不存活时直接返回 `terminated=True`，不遍历/核验其子进程；而残留扫描 `find_procs_with_env` 依赖 `WB_E2E_RUN_ID` 环境变量，但 `verify_chrome_member`（第 2316–2340 行）与遗留 Phase 1 报告均指出 Chrome 子进程会重写 environ。因此 root 已退出但仍有改写过 environ 的 Chrome 子进程被重新挂靠时，清理与残留扫描可能同时漏检，却报告 `CLEAN`。
- **说明**：设计同时存在两条相互冲突的“残留/CLEAN”表述；实现层面也未满足遗留设计的 DB/WAL/SHM fd 释放核验要求。
- **建议**：统一设计 §3.2/§4 对 `CLEAN` 的定义（明确 runRoot 在失败时保留不视为残留失败、或要求另行状态）；在残留核验中补充 DB/WAL/SHM/边车锁 fd 与 Chrome 子进程树（含 root 已死场景）检查；设计 §6 如实记录当前缺口及是否需要整改。

#### F-03（MEDIUM）`/api/set-password` 引导码门禁与“失败 latch BROKEN”描述不准确，空引导码可绕过

- **证据**：
  - 设计 §3.1 第 61 行称“仅 `OPEN` + 正确引导码放行，失败 latch `BROKEN`”；§4 第 79 行称“任一失败路径 latch `BROKEN` 并 fail closed（503 + Shutdown 回调）”。
  - 实现：`internal/server/e2e_init_guard.go:88-94` 仅在 `s.cfg.Auth.AdminSetupToken != ""` 时校验引导码；`internal/config/config.go:119-142` 的 `E2EConfig.Validate` 不要求 `Auth.AdminSetupToken` 非空；主程序在 `ADMIN_SETUP_TOKEN` 未配置时仅打印告警（`cmd/workbench/main.go:118-126`）。当 `server.e2e.enabled=true` 且未提供 `auth.admin_setup_token`/环境变量时，`OPEN` 状态下任意本地调用者可不带正确引导码触发 Step A/B 创建初始管理员。
  - 实现 latch 路径：仅 Step A 失败（`e2e_init_guard.go:111-115`）与 Step B 失败（第 117–121 行）调用 `latchE2EGuardBroken()`；错误引导码、`orgId` 为空、密码哈希失败等校验失败直接返回（第 88–108 行），不 latch；测试 `internal/server/e2e_init_guard_test.go:91-101` 与 Harness `e2e_harness.py:1228-1244` 也明确断言错误引导码后保持 `OPEN` 且可继续初始化。
- **说明**：实现行为与遗留流程中“setupToken 仅配置非空时校验”的说法一致，但追溯设计将其表述为“正确引导码放行、失败 latch”，与当前实现不符，也会掩盖“E2E 配置未强制要求引导码”的安全边界。
- **建议**：设计应明确：① E2E 模式下是否强制要求非空引导码（若要求，应在配置校验或启动阶段 fail-fast，并补测试；否则在设计 §6 记录该本地初始化窗口）；② “latch BROKEN”仅适用于 Step A/B 事务/状态失败，校验类失败不 latch，并补充对应测试用例描述。

#### F-04（MEDIUM）`OPEN` 状态并非“无业务写入”：`app_secrets` 预写与白名单未在设计说明

- **证据**：
  - 设计 §3.1 第 57 行称“`OPEN`：空库，初始化前业务表为空”；第 62 行仅称 `OPEN` 跳过“写库清理/RAG DDL/调度”，第 63 行仅提到跳过 `/api/set-password` 审计写入。
  - 实际启动顺序：`cmd/workbench/main.go:118` 在 `OpenE2EVerified` 之后、`server.NewAssembleOnly` 之前调用 `database.LoadOrCreateSecret(context.Background(), "token", filepath.Join(staticDir, ".token_secret"))`；`internal/db/secrets.go:13-41` 在 `app_secrets` 无记录时生成随机密钥并 `INSERT INTO app_secrets`（或迁移既有 `.token_secret` 文件后删除旧文件）。
  - 守卫为容纳该写入，在 `internal/db/e2e_bootstrap.go:604-620`（`e2eValidateOpenData`）与 `internal/db/e2e_init_guard.go:26-32`（`e2eIsMetaTable`）将 `app_secrets` 列入元数据白名单；Step A 的 `e2eCheckAllEmptyTx` 因此不把它算作“业务表”。
- **说明**：`OPEN` 初始化前实际存在 `app_secrets` 写入与 `static_dir`/`_admin` 目录创建等副作用；设计“初始化前业务表为空”的表述依赖未明说的白名单，且未说明 `.token_secret` 迁移删除行为对 Harness 隔离目录的潜在影响。
- **建议**：在设计 §3.1 明确列出 `OPEN` 状态允许的启动期写入（`app_secrets` token secret、目录创建等）及白名单定义（含 `roles`/FTS/vec shadow 表），并要求除白名单外任何预初始化写入 fail closed；补充相应测试覆盖。

#### F-05（MEDIUM）SQLite 守卫连接级 PRAGMA 的持久性依赖与重连风险未披露

- **证据**：
  - 设计 §3.1/§4 只写 `BEGIN IMMEDIATE`、事务 CAS、fail closed，未说明运行期连接的 `query_only`/`foreign_keys` 状态如何保持。
  - 实现：`internal/db/e2e_bootstrap.go:286, 737` 使用 DSN `file:<path>?mode=rw&_query_only=1&_txlock=immediate&_busy_timeout=5000`，不包含 `_foreign_keys=on`；`OpenE2EFresh` 第 345–367、449–456 行与 `openE2EExisting` 第 669–681 行只在启动时的 pinned `*sql.Conn` 上执行 `PRAGMA query_only=0`/`PRAGMA foreign_keys=ON`；随后 `conn.Close()`（第 508、898 行）将连接归还 `sqlDB`（`MaxOpenConns=1`）并返回给业务使用。
- **说明**：该实现依赖 `database/sql` 单连接池不重建底层连接以保留连接级 PRAGMA。一旦底层连接因驱动错误/重连被替换，新连接会回到 DSN 的 `_query_only=1`、`foreign_keys` 默认关闭状态，导致运行期写入失败（fail-closed 但服务不可写）或依赖单连接隐含语义；该风险与 legacy `db.Open` 的 DSN `_foreign_keys=on`（`internal/db/db.go:143`）不同，设计未记录，也未在测试设计中要求重连/连接替换场景。
- **建议**：在设计 §3.1/§4 补充连接初始化契约（明确采用连接级 PRAGMA 或 `_foreign_keys=on`/driver connector 配置），记录当前实现的单连接假设与失效模式；增加“连接重建后 query_only/foreign_keys 读回与写入行为”测试，或将实现整改列为用户决策项。

#### F-06（MEDIUM）与遗留设计的若干实现偏差未在设计中如实记录（Chrome 启动参数、stub 地址/控制面保护）

- **证据**：
  - **Chrome**：遗留设计 `STAGE10_1A_2_E2E_HARNESS_DESIGN.md:372` 的启动参数表包含 `--disable-background-networking`、`--disable-component-update`、`--disable-sync`、`--remote-debugging-address=127.0.0.1`；实现 `frontend/tests/pet/stage10_1a/e2e_harness.py:1408-1420` 只传入 `--headless=new`、`--no-sandbox`、`--disable-gpu`、`--disable-dev-shm-usage`、`--no-first-run`、`--no-default-browser-check`、`--remote-debugging-port`、`--user-data-dir`、`--window-size`，未包含上述禁用后台网络/组件更新/同步与显式 loopback 绑定参数；设计 §3.2 仅笼统描述“无头 Chrome、runRoot 隔离”，§6 未列此偏差。
  - **AI stub 地址**：设计 §3.3 第 74 行称“仅 `127.0.0.1`”；实现 `frontend/tests/pet/stage10_1a/ai_stub.py:419` 允许 `127.0.0.1` 或 `::1`（Harness `start_ai_stub` 传 `--host 127.0.0.1`，但脚本自身不拒绝 `::1`）。
  - **stub 控制面保护**：设计 §3.3 第 74 行将 `/__stub/healthz`、`/__stub/scenario`、`/__stub/state` 一并描述为受控制 token 文件保护；实现 `ai_stub.py:219-220` 的 `/__stub/healthz` 不校验 token（仅 `/__stub/state` 第 222 行与 `/__stub/scenario` 第 230 行调用 `_check_control`）；遗留 10.1B 设计第 127 行本身也写 healthz 为只读、控制 token 为可选。
- **说明**：设计任务要求“与遗留设计/R9 审查结论的差异是否如实记录”；上述偏差既未在 §6 列出，也未在 §3 准确描述当前实现，可能使读者误以为 Chrome 已显式禁用后台联网且 stub 所有控制端点均强制 token。
- **建议**：设计 §6 补充与遗留设计的逐项偏差（Chrome 参数差异、`--no-sandbox` 沿革、stub 允许 `::1`、healthz 无 token、legacy 10.1B 控制 token 可选 vs 实现的强制路径差异）；同时明确这些偏差是否需要整改或用户接受。

#### F-07（MEDIUM）Manifest 与实际决策记录不一致，治理追溯状态未更新

- **证据**：
  - `.project-execution/stages/2026-12-23_pet-e2e-governance/decisions/STAGE10-1_DECISION_RECORD_REVIEW_AND_VERIFICATION_V1.md` 实际存在（52 行 / 4334 字节 / SHA-256 `f6f5a4f30abcae85fad4ed38a60e29b19c13c054ce9bf378d89c29a555eb4600`），记录 `DEC-20261223-003`（独立审查并写报告）与 `DEC-20261223-004`（验证补跑并写报告）。
  - `.project-execution/project-management/DELIVERABLE_MANIFEST.md:22` 的产物摘要仍将 `DEL-006` 标为 `NOT_CREATED`；第 146–168 行的 `DEL-006` 详情也写 `Status: NOT_CREATED`、`Created At/Updated At: UNKNOWN`；第 176–186 行“阶段结束更新”只列 DEL-001/2/3，未反映 DEL-006 已创建。
- **说明**：本 Reviewer 未被授权修改 Manifest；此为治理产物一致性问题，会导致审查授权来源在 Manifest 中不可追溯（尽管决策记录文件本身存在）。
- **建议**：由 Maintainer 在授权范围内更新 `DELIVERABLE_MANIFEST.md`：登记 DEL-006 实际路径/状态/哈希与创建时间，并更新阶段结束摘要；后续新增 `DEL-004` 本报告时同步登记状态与 SHA-256（由有权限的 Maintainer 执行，不由本 Reviewer 执行）。

#### F-08（LOW）Mode B 的 `route-probe` 实际只探测单条路由，设计表述覆盖过宽

- **证据**：
  - 设计 §3.2 第 68 行表述 Harness 总体“全量 `/api` 路由逐条 `route-probe` 对比”；§5 测试表“Harness 清理与守卫”类别含“Mode A/B off/local-stub、路由探针”。
  - 实现：全量路由循环位于 `frontend/tests/pet/stage10_1a/e2e_harness.py:2217-2255` 的 `verify_vite_proxy_identity`（仅 Mode A 调用）；Mode B 使用的 `verify_route_probe`（第 800–824 行）只调用 `/api/__e2e/routes` 并对 `/api/__e2e/identity` 做一次 probe。
- **说明**：完整逐条对比仅发生在 Mode A 代理就绪校验；Mode B 只验证单路由和 routeSetHash 非空。遗留报告也分别称 Mode A “103 条路由探针”、Mode B 无此描述。
- **建议**：设计 §3.2/§5 明确注明“全量路由逐条对比仅在 Mode A 执行；Mode B 仅单路由探针”，或补充 Mode B 全量路由对比要求与测试。

#### F-09（LOW）范围内 `CHANGELOG.md` 与 Harness 文件头存在过期/矛盾描述，设计未披露

- **证据**：
  - `CHANGELOG.md:82` 写“已知边界（UNKNOWN）：Vite guard 未实现完整递归 node_modules 内容哈希、动态 import 与 FS 读取白名单、Worker 内 fs/import 隔离……”，但当前实现已包含 `hash_tree` 包树哈希、`vite-guard-loader.mjs` 动态导入拦截、`vite-runtime-guard.mjs` FS 白名单与 Worker guard（`frontend/tests/pet/stage10_1a/e2e_harness.py:1739-1770`、`vite-runtime-guard.mjs`、`vite-guard-loader.mjs`），且同文件后续条目也描述了这些能力。
  - `frontend/tests/pet/stage10_1a/e2e_harness.py:12` 文件头仍写“失败保留现场（尚未实现完整取消状态机与 Vite/AI stub）”，与当前实现及 Phase 1 报告矛盾。
  - 设计 §2.3 将 `CHANGELOG.md` 未提交条目纳入范围，但 §6 未列出上述文档内部矛盾。
- **说明**：这些属于当前未提交改动范围内的过时文本，不影响运行时行为，但会误导审查/复核阅读者。
- **建议**：设计 §6 记录已知文档不一致，并在后续获授权整改时修正 `CHANGELOG.md`、`e2e_harness.py` 文件头注释（本 Reviewer 未修改任何文件）。

#### F-10（LOW）§6.8 的 `UNKNOWN` 可通过只读事实消解：两文件存在且在 HEAD 中已跟踪、工作树干净

- **证据**：
  - 设计 §6.8 第 106 行称 `internal/db/inbox_audit.go`、`internal/server/mail_test.go` “为既有未跟踪改动，当前 `git status` 未见，原因 `UNKNOWN`”；`DEL-001` §3 同样记为 `UNKNOWN`；遗留 Phase 1 报告第 69 行称其为“既有未跟踪改动”。
  - 实测：`git ls-files --error-unmatch internal/db/inbox_audit.go internal/server/mail_test.go` 两者均成功（已跟踪）；`git status --short` 两文件均为空（无改动）；`git log -1 --` 显示最近提交 `f02cc7c feat(inbox): ...`；文件确实存在（`ls` 可见）。
- **说明**：实际原因是两文件已包含在 HEAD 中且无工作树修改，并非“文件缺失/原因未知”，遗留报告将其误称为未跟踪改动。设计应如实记录可核实事实，而非留为 `UNKNOWN`。
- **建议**：修正设计 §6.8 与（如需）`DEL-001` 的说明：两文件已跟踪、干净、位于 `f02cc7c`；遗留报告表述有误。

#### F-11（LOW）遗留输入缺少版本哈希/基线锚点，R9 不一致未给出双方实际值

- **证据**：
  - 设计头部仅列输入文件名/角色，未记录遗留设计/R9/报告的具体 SHA-256 或行/字节数；§6.9 第 107 行仅称“遗留 R9 报告记录的项目路径与 HEAD 与当前工作区不一致”，未写实际值。
  - 实测 R9 `STAGE10_1A_2_E2E_HARNESS_REVIEW_R9.md:5,14` 记录路径 `/data/workspace/tmp/workbench`、HEAD `9bb61b303d2faeb636e6115ebbd3e22480e29d65`；当前路径 `/data/workspace/workbench`、HEAD `92608f0a7022cbcf42a007358d3241fa03601e35`；遗留设计哈希 `75d86143…` 与 R9 记录一致。
- **说明**：设计已披露“不一致”且 `DEL-001` 记录了部分实际值，但设计本身缺少不可变锚点，不便于后续独立复核追溯设计所依据的遗留版本。
- **建议**：在 `DEL-003` 的输入清单中补充遗留文档版本/大小/SHA-256 及 R9 路径/HEAD 双方实际值；不要求内嵌自身哈希。

#### F-12（LOW）测试设计缺少用例级追溯与显式覆盖缺口清单

- **证据**：
  - 设计 §5 表仅按类别列测试名称/场景摘要，并将所有当前证据状态标为“遗留报告称通过；本会话未复跑（`UNKNOWN`）”，未列出现有测试文件中的具体用例与未覆盖边界。
  - `grep` 结果列出 Go 测试函数（如 `TestOpenE2EFreshRejectsInvalid`、`TestOpenE2EVerifiedRejectsMalformedWALSHM`、`TestE2EInitGuardSetPasswordFlow`、`TestE2EProxy...` 等）以及 Python 21 个 `test_*` 方法；静态核对发现以下未覆盖/弱覆盖项未被 §5 明确列出：合法预存 WAL/SHM 的既有库重启（F-01）、空 `AdminSetupToken` 的 E2E 初始化（F-03）、`OPEN` 状态 `app_secrets` 写入边界（F-04）、连接重建后的 PRAGMA 状态（F-05）、清理后 DB/WAL/SHM fd 释放与 root 已死残留子进程（F-02）、Chrome 偏差参数验证（F-06）。
- **说明**：这不影响 §5 对测试结果 `UNKNOWN` 的诚实标注，但测试设计作为后续 `TEST_REPORT` 依据时，缺少明确的覆盖/未覆盖矩阵，容易漏测关键边界。
- **建议**：在 §5 增加“设计契约/验收项 → 测试文件/用例 → 当前状态（未执行 `UNKNOWN`/缺口 `NOT COVERED`）”矩阵；将上述缺口显式标为待补测试或待用户决定是否覆盖。

#### F-13（INFO）架构摘要中若干已纳入范围的实现细节未展开

- **证据**：
  - 设计 §3.1 未描述 `internal/sqlitevec/vec.go` 的 `AutoChecked()`（`sync.Once` 注册并检查返回值，`internal/sqlitevec/vec.go:27-46`）、`internal/db/db.go` 的 `Close()` 释放边车锁与 `MarkInterruptedRuns` 导出（`internal/db/db.go:165-169, 207-216`）、`NewAssembleOnly` 创建 static/`_admin` 目录（`internal/server/server.go:83-92`），以及 `RunStartupRecovery` 的 `OPEN` 分支仍会执行 `initMCPTools`/`initCodeSandbox`/`notify.SubscribeEmailNotifier`（`internal/server/server.go:130-150`）。
  - `e2eEnsureUmask` 是进程级 `sync.Once` + `syscall.Umask(0077)`（`internal/db/e2e_bootstrap.go:90-96`），设置后对同进程后续所有文件创建持续生效；设计仅写“umask 0077”，未说明其进程级副作用。
  - `e2eGuardMiddleware` 在每次 `App()` 调用时 `app.Use`（`internal/server/routes.go:12`）；`e2ePathMatches` 只按段处理 `{...}` 参数（`internal/server/e2e_probe.go:307-325`）。
- **说明**：这些细节多属于实现/边界说明，不单独构成设计缺陷，但补充后可使追溯设计更完整可审计。
- **建议**：在 §3/§4 补充上述行为与副作用说明，尤其是 `umask` 影响范围和 `OPEN` 启动恢复仍调用的外部装配步骤。

## 6. 总体结论

**总体结论：`CONDITIONAL PASS`（有条件通过）。**

### 6.1 理由

1. **通过的核心方面**：`DEL-003` 已显著标记 `RETROSPECTIVE DESIGN`，说明补写原因、依据的既有实现与缺失的本 Skill 流程；覆盖目标/非目标、范围/禁止事项、主要架构与状态转换、并发/一致性/持久化/恢复、测试设计、验收标准、已知偏差/风险/UNKNOWN、回滚规则与未决问题；对遗留 R9 路径/HEAD 不一致、10.1B 审批记录 `UNKNOWN` 有披露；未把遗留报告测试结果写成本会话已验证 PASS（§5 均标 `UNKNOWN`），符合“事后设计不具追溯授权”的治理定位。
2. **需修正的问题**：存在 1 项 HIGH（F-01：既有 DB 预存 WAL/SHM 行为与崩溃恢复影响描述错误/遗漏）与 6 项 MEDIUM（F-02 清理残留/runRoot/DB fd 核验不一致；F-03 `/api/set-password` 引导码与 latch 语义不准确；F-04 `OPEN` 状态 `app_secrets` 写入未披露；F-05 连接级 PRAGMA 持久性风险未披露；F-06 与遗留设计偏差未记录；F-07 Manifest 与 DEL-006 状态不一致）。这些问题会直接影响用户据此判断“保留/整改/回退”的准确性，需修正后方可作为可靠审查基线。
3. **未决与证据边界**：本报告为静态只读核对，未运行任何测试/服务/数据库操作；遗留报告中的所有通过声明均仅为遗留报告主张，本 Reviewer 未验证。设计 §5 的 `UNKNOWN` 状态合理，后续 `DEL-005 TEST_REPORT` 应由具备授权者实际执行并记录命令/环境/退出码/输出。

### 6.2 通过条件（建议由 Maintainer/Designer 在另行授权范围内完成）

1. 修正 `DEL-003`：至少关闭 F-01～F-05 的事实性/一致性问题，并将 F-06/F-08/F-09/F-10/F-11/F-12/F-13 的偏差、缺口与补充说明写入（版本号建议升为 V2 以保留审计轨迹）。
2. 更新 `DELIVERABLE_MANIFEST.md` 中 `DEL-006`（及本报告登记后的 `DEL-004`）实际状态、路径、哈希与阶段摘要（由 Maintainer 执行，本 Reviewer 不修改 Manifest）。
3. 将修正后的设计重新送交独立 Reviewer 复核 F-01 等关键项；在设计修正完成前，不建议将 `DEL-003` V1 作为已确认基线。

### 6.3 强制声明

- **事后设计审查通过（含 `CONDITIONAL PASS`）不等于原实施行为获得追溯性授权，不构成对现有未提交实现的设计批准、实施接受或用户验收，也不替代用户对现有实现保留/整改/回退的决定与验收。**
- 本 Reviewer 未执行测试；遗留报告中所有测试结果均为“**遗留报告主张，本 Reviewer 未执行测试**”，不得表述为已验证 PASS。
- 无法核实或缺失的输入保持 `UNKNOWN` / `INSUFFICIENT EVIDENCE`；本报告未猜测或编造事实。

（报告结束；本 Reviewer 仅新建本文件，未修改任何其他文件。）
