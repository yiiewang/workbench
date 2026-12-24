# STAGE10-1 现状调查：桌宠 E2E Harness 与 AI Local-Stub 未提交实现

> 文档类型：`DISCOVERY`（追溯治理现状调查，只读调查记录）
> 日期：2026-12-23
> Stage ID：`stage10-1`
> Task ID：`TASK-001`
> Deliverable ID：`DEL-001`（V1）
> 调查方式：Maintainer 在单实例会话内执行只读命令与文档阅读；本次仅新增治理文档，未修改任何业务代码、测试、配置或遗留文档。

## 1. 项目与工作区现状

### 1.1 基本事实

| 项 | 实际值 | 证据 |
|---|---|---|
| 项目路径 | `/data/workspace/workbench` | 当前工作目录 |
| 仓库 | Workbench（Go + SQLite + Vue 个人开发平台） | `README.md`、`go.mod` |
| 分支 / HEAD | `main` / `92608f0`（`feat(pet): 完成阶段 10.2-10.6 能力开发`） | `git status --short --branch`、`git log --oneline -15` |
| 当前阶段（Project Execution） | 追溯治理启动（既有实现早于本 Skill 流程产生，按 `references/retrospective-governance.md` 处理） | 本会话触发记录 |
| 现有 Project Execution 产物 | 本会话前不存在（无 Deliverable Manifest、无 `.project-execution/stages/`、无 `.project-execution/project-management/`、无 Decision Record） | `grep -RIl` 搜索 `DELIVERABLE MANIFEST`/`Deliverable Manifest`/`.project-execution/stages`/`USER_DECISION_PENDING` 无结果；`find docs -maxdepth 4` |

### 1.2 Git 未提交状态

`git diff --stat`（已跟踪文件修改共 10 个，+578 / -51）：

| 文件 | 变更量 |
|---|---|
| `CHANGELOG.md` | +112 |
| `cmd/workbench/main.go` | +102 |
| `internal/config/config.go` | +110 |
| `internal/config/config_test.go` | +138 |
| `internal/db/db.go` | +23 |
| `internal/server/admin.go` | +9 |
| `internal/server/audit.go` | +5 |
| `internal/server/routes.go` | +10 |
| `internal/server/server.go` | +101 / -部分 |
| `internal/sqlitevec/vec.go` | +19 |

未跟踪文件（`git status --porcelain=v1`）：

- Go 实现与测试（8 个）：`internal/db/e2e_bootstrap.go`、`internal/db/e2e_bootstrap_test.go`、`internal/db/e2e_init_guard.go`、`internal/db/e2e_init_guard_test.go`、`internal/server/e2e_init_guard.go`、`internal/server/e2e_init_guard_test.go`、`internal/server/e2e_probe.go`、`internal/server/e2e_probe_test.go`。
- 测试 Harness 与 stub（`frontend/tests/pet/stage10_1a/`，8 个）：`ai_stub.py`、`e2e_harness.py`、`test_ai_local_stub.py`、`test_harness_state_machine.py`、`test_vite_guard_contract.py`、`vite_e2e_plugin.mjs`、`vite-guard-loader.mjs`、`vite-runtime-guard.mjs`。
- 遗留阶段报告（`frontend/src/pet2d/docs/`，4 个）：`STAGE10_1A_2_PHASE0_SERVER_IMPLEMENTATION_REPORT.md`、`STAGE10_1A_2_PHASE1_STRICT_GUARD_AND_CANCELLATION_REPORT.md`、`STAGE10_1B_AI_LOCAL_STUB_DESIGN.md`、`STAGE10_1B_AI_LOCAL_STUB_IMPLEMENTATION_REPORT.md`。

已跟踪且位于 HEAD 的关联遗留文档：`frontend/src/pet2d/docs/STAGE10_1A_1_TEST_INFRASTRUCTURE_INVESTIGATION.md`、`STAGE10_1A_2_E2E_HARNESS_DESIGN.md`、`STAGE10_1A_2_E2E_HARNESS_REVIEW.md` 至 `STAGE10_1A_2_E2E_HARNESS_REVIEW_R9.md`。

### 1.3 现有实现与报告主张

- Phase 0 报告（2026-12-21）：声称实现服务端 E2E 前置能力 12 个切片（`server.host`/`server.e2e` 配置、只读探针 `/api/__e2e/routes|route-probe|identity`、`OpenE2EFresh`/`OpenE2EVerified`、初始化守卫状态机、启动恢复拆分、WAL/SHM 身份校验与边车锁、配置监听前复核等），并声称 `go test -tags sqlite_fts5 ./internal/db/`、`./internal/server/`、`go test ./internal/config/`、`go build ./cmd/workbench/` 通过。
- Phase 1 报告（2026-12-22）：声称实现 Mode A Vite 冻结配置与运行时守卫、统一取消/清理状态机、Chrome CDP 登录 UI 验收；声称 21 项 Python 单测 OK，Mode B off/local-stub 13/14 项 PASS，Mode A off/local-stub 17/18 项 PASS，故障注入/SIGTERM 场景通过，`go test -tags sqlite_fts5 ./... -count=1` 通过。
- 10.1B 设计（2026-12-22）：为 AI Local-Stub 调查与设计，明确写有“需人工批准后才能进入实施”（§0）及“等待人工批准后再…进入实施”（§结论）。10.1B 实施报告（2026-12-22）抬头称对应设计“已批准实施”，声称 `ai_stub.py` 与 Harness 集成完成，off 模式 13 项 PASS、local-stub 模式 14 项 PASS、7 项 Python 单测 OK。
- 上述测试结论均来自遗留报告文本；本会话**未复跑任何测试**，当前验证状态按 `UNKNOWN / 未独立验证` 处理。

### 1.4 目录现状与标准目录差异

- 本会话前 `docs/` 仅存在遗留编号文档：`docs/README.md`、`01-getting-started.md` 至 `12-pet-design.md`、`LIVING_PET_ARCHITECTURE_V2.md`；不存在 `.project-execution/project-management/`、`.project-execution/stages/`、`docs/architecture/`、`docs/templates/`。
- 桌宠相关遗留文档集中在 `frontend/src/pet2d/docs/`（50 个文件），命名（如 `STAGE10_1A_2_PHASE0_SERVER_IMPLEMENTATION_REPORT.md`）与标准阶段产物命名规范不一致。
- 处置原则：不得迁移、重命名、删除或修改既有 `docs/` 与 `frontend/src/pet2d/docs/` 文件；如需迁移，应作为独立任务重新设计、审查并取得用户授权。

## 2. 流程偏离事实

1. 本次未提交实现（Phase 0 / Phase 1 / 10.1B）早于 Project Execution Skill 在本项目启用，文件修改时间与报告日期均为 2026-12-21/22；本会话于 2026-12-23 启动。
2. 该实现未经过本 Skill 规定的完整门禁：无本 Skill 下的 `DESIGN` 批准记录、无用户实施授权、无 Deliverable Manifest、无独立设计审查、无标准测试报告、无独立实施审查、无用户验收、无基线记录；仅有遗留流程下的设计/多轮审查/实施报告（位于 `frontend/src/pet2d/docs/`）。
3. 遗留 R9 审查报告记录被审查设计为 PASS（0 BLOCKER/HIGH/MEDIUM/LOW），但明确“所有实现验收仍为 `UNKNOWN（IMPLEMENTATION PREREQUISITE）`”；且该报告记录的项目路径为 `/data/workspace/tmp/workbench`、基线 HEAD 为 `9bb61b3`，与当前 `/data/workspace/workbench`、HEAD `92608f0` 不一致。
4. 10.1B 设计的“需人工批准后才能进入实施”与实施报告“已批准实施”之间存在审批声明差异；实际人工批准/授权记录在只读调查中未找到，状态 `UNKNOWN`。
5. 按 `references/retrospective-governance.md`，现有未提交实现与遗留文档均作为**待审查对象**保留；本会话不执行删除、重写、回滚或重置，不默认标记为 `ACCEPTED` 或 `BASELINED`。

## 3. 事实 / 假设 / UNKNOWN

- **已核实事实**：上述 Git 状态、文件清单与报告文本；遗留目录与标准目录差异；本会话前无 Project Execution 标准产物。
- **假设**：未提交改动对应当前阶段 10.1A-2 / 10.1B 的延续工作（依据报告内容与修改文件对应关系，属推断，需人工确认）。
- **UNKNOWN**：遗留报告中测试结果在当前工作树的真实复现情况；10.1B 人工批准记录；`internal/db/inbox_audit.go`、`internal/server/mail_test.go` 在 Phase 1 报告中被提及为既有未跟踪改动，但本会话 `git status` 中未出现，原因 `UNKNOWN`；遗留流程与用户原始授权范围的对应关系。

## 4. 缺失产物与风险

- 缺失的 Project Execution 阶段产物：独立 `DESIGN_REVIEW`、独立 `IMPLEMENTATION_REVIEW`、标准 `TEST_REPORT`、用户 `ACCEPTANCE`、`BASELINE`（均为 `NOT_CREATED`）。
- 已知实现偏差/限制（摘自遗留报告）：
  - 既有 DB 缺失 WAL/SHM 时实现与设计口径不一致（暂按可选处理，仅对存在但身份/权限不符 fail closed）；
  - 目录预检未采用 `dirfd`/`openat2` 逐级句柄校验；
  - 运行期 CLOSED 不变量仅接入管理员用户写操作，其他入口未逐一接入；
  - `BROKEN` 通过 503 中间件 + Shutdown 回调 fail closed，未强制退出进程；
  - Mode A Vite 守卫为失败关闭型缓解而非绝对隔离；watcher 无法直接接入内核 inotify 溢出事件；same-PID 内部重启与 TOCTOU 为残余风险；
  - 未创建/启用 CI job；未执行独立临时 VM/容器长跑与人工桌面验收；
  - 10.1B stub 未实现固定线程池上限；`/api/ai/chat` 客户端断开的后台 run 取消语义未改动。
- 风险：遗留报告测试结论未在当前工作树复核；未提交改动分散在 Go 生产代码、测试与文档中，任何清理/提交/回滚都需要明确范围与授权。

## 5. 建议下一步

1. 基于本次调查形成 `RETROSPECTIVE DESIGN`（`DEL-003`），明确现有实现的契约、偏差、测试设计与验收标准。
2. 由独立 Reviewer 进行事后设计审查（本会话单实例，不能构成独立审查）；审查通过后由用户决定现有实现保留 / 整改 / 回退。
3. 在用户明确决定并另行授权整改范围前，不新增功能、不改动现有实现、不执行 Commit/Push/部署。
