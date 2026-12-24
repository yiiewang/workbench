# STAGE10-1 ANALYSIS：已接受已知项整改方案与授权范围草案

> **DRAFT FOR USER DECISION** — 本文档仅为整改方案与授权范围草案，**不是已批准设计、不是实施授权，也不构成任何代码/测试/配置/既有产物修改权限**。
> 文档类型：`ANALYSIS`
> 日期：2026-12-24
> Stage ID：`stage10-1`
> Task ID：`TASK-007`
> Deliverable ID：`DEL-031`（V1）
> 授权依据：`DEC-20261224-003`（`DEL-028`，“先起草整改方案”，仅 `L2-DOC`）

## 1. 草案范围与前置约束

- 覆盖用户验收记录 `DEL-027` 中接受为已知限制的全部未整改项：`DEL-010` V3 §6 设计已披露偏差 11 项（D-01～D-11）、`DEL-020` LOW-3/INFO-2、`DEL-025` LOW-1 与 INFO-1～INFO-5。
- 本草案不改业务代码、测试、配置、依赖或任何既有治理产物原文；不修改已冻结基线 `BASELINE-STAGE10-1-V1`。
- 任何后续整改实施前须另行完成：用户确认具体整改项与文件范围；涉及已批准设计边界/持久化/恢复/并发/安全边界者须先创建新版本设计（如 `DEL-010` V4）并取得独立设计审查与用户设计批准；建立新的任务授权/授权层级；整改后测试、独立实施审查、用户重新验收；必要时形成新基线（`BASELINE-STAGE10-1-V2`）；Commit/Push 仍需单独授权。

## 2. `DEL-010` V3 §6 设计已披露偏差（11 项）

| 编号 | 偏差摘要 | 建议处置 | 涉及范围（文件/操作）与层级 | 风险与前置 |
|---|---|---|---|---|
| D-01 | 既有库缺失 WAL/SHM 按可选处理（与遗留设计 fail closed 不一致）；异常退出遗留 WAL/SHM 重启 `db_preflight_wrote` 且无自动恢复 | 需设计决策（二选一：改为 fail closed 或保留可选并明确崩溃恢复边界） | `internal/db/e2e_bootstrap.go`、`internal/db/e2e_bootstrap_test.go`；持久化/恢复边界 → 设计新版本 + 用户批准 + L3 例外评估 | 高：恢复语义/持久化契约；E2E-only 但影响启动失败闭锁 |
| D-02 | 目录/配置预检未用 `dirfd`/`openat2` 逐级句柄校验，存在 TOCTOU 残余 | 可整改（Linux `openat2`/逐级 dirfd）或接受为 E2E 缓解 | `internal/db/e2e_bootstrap.go`、相关测试；安全边界 → 设计新版本 + L2-PROD/L2-TEST | 中高：平台/内核兼容与 errno 分支；需安全边界设计批准 |
| D-03 | `CLOSED` 不变量仅接入 create/update/delete，`POST .../activate` 与 `PATCH .../features/{code}` 未接入 `e2ePostMutationGuard` | 建议整改（与设计意图一致） | `internal/server/admin.go`（及路由对应 handler）、`internal/server/e2e_init_guard_test.go`；行为/安全不变量 → 设计更新确认 + L2-PROD/L2-TEST | 中：需设计确认这是补齐设计不变量还是修改已批准边界；补充端点后置复验测试 |
| D-04 | `BROKEN` 仅 503 + Shutdown，未强制进程退出（退出码可能 0） | 可接受（设计 §6.4 已声明）或整改（显式退出码） | `cmd/workbench/main.go`、可能的集成/子进程测试；设计 §6.4 变更 → 设计新版本 + L2-PROD/L2-TEST | 中：影响运维监控/退出码契约，需设计批准 |
| D-05 | 空 `AdminSetupToken` 时 OPEN 本地窗口可无引导码初始化；校验失败不 latch | 需安全设计决策（是否强制非空 token、失败计数/latch 策略） | `internal/server/e2e_init_guard.go`、`internal/server/audit.go`、`internal/config/config.go`（如涉及启动校验）、`internal/server/e2e_init_guard_test.go`；安全边界 → 设计新版本 + 用户批准 + L2-PROD/L2-TEST | 高：初始化安全边界；不能由预授权自动覆盖 |
| D-06 | 连接级 PRAGMA 依赖单连接不重建；重建后写 fail closed 且外键默认关闭；无重连测试 | 建议补测试并评估连接重建策略 | `internal/db/db.go`、`internal/db/e2e_bootstrap.go`、`internal/db/e2e_init_guard_test.go`；持久化/连接边界 → 设计更新 + L2-PROD/L2-TEST | 中高：可能改变单连接/PRAGMA 契约 |
| D-07 | 清理残留仅扫描 `WB_E2E_RUN_ID` 进程与端口，不检查 runRoot 存在/DB fd；失败保留 runRoot 不单独使 `cleanupStatus` 失败；root 已退出不遍历子进程；Chrome 重写 environ 漏检 | 可整改（增强残留核验/runRoot/fd/进程树）或接受 | `frontend/tests/pet/stage10_1a/e2e_harness.py`、`test_harness_state_machine.py`（如涉及）；测试 Harness 行为 → 设计确认 + L2-TEST-EXEC/L2-TEST-REMEDIATE | 中：涉及清理状态机语义与失败判定，需更新测试意图/语义时属 L3 |
| D-08 | Mode A Vite 守卫为失败关闭型缓解而非绝对隔离；watcher 不接内核 inotify 溢出；same-PID 重启/TOCTOU 残余；复用现有 `frontend/dist` | 建议接受为已知限制或单独立项加固 | `frontend/tests/pet/stage10_1a/vite-runtime-guard.mjs`、`vite_e2e_plugin.mjs`、`e2e_harness.py`；Node 守卫/安全边界 → 独立设计 + L2-TEST | 高复杂度；可能超出本阶段合理范围 |
| D-09 | Chrome 缺 `--disable-background-networking` 等参数（含 `--no-sandbox` 沿革）；`ai_stub.py` `/__stub/healthz` 无控制 token、`ThreadingHTTPServer` 无线程池、host 允许 `::1` | 可分批整改（Chrome 参数、stub 健康端/线程池/host 约束） | `frontend/tests/pet/stage10_1a/e2e_harness.py`、`ai_stub.py`、`test_ai_local_stub.py`；测试/桩行为 → 设计确认 + L2-TEST/L2-TEST-REMEDIATE | 中低：stub 控制面协议/Chrome 沙箱参数需回归 Harness；`--no-sandbox` 安全说明需谨慎 |
| D-10 | 过时文档矛盾：`CHANGELOG.md` 已知边界与实现矛盾；`e2e_harness.py` 文件头状态过时 | **建议优先整改**（仅文档/注释） | `CHANGELOG.md`、`frontend/tests/pet/stage10_1a/e2e_harness.py`（文件头注释）；L2-DOC/L2-TEST | 低：不影响运行代码，但需避免与已基线验证报告哈希冲突（作为新版本/新记录处理） |
| D-11 | 无 CI、独立 VM/容器长跑与人工桌面验收；`DEL-005` 中 SIGTERM 注入、runRoot 保留细节、`cleanup.json` 等 `NOT COVERED` | 建议部分接受/部分立项（CI 文件属新范围；人工/VM 验收需环境） | 新 CI 配置文件（需明确允许路径）、Harness 场景扩展 `e2e_harness.py`、独立 VM/人工验收流程文档；操作层级视具体授权 | 中：CI/基础设施与资源不在现有授权，需单独任务与范围 |

## 3. `DEL-020` 未处理项

| 编号 | 摘要 | 建议方案与范围 |
|---|---|---|
| DEL-020 LOW-3 | `cmd/workbench/main_test.go` 直接导入 `// indirect` 的 `testify`；`DEL-016` “项目已有 testify” 表述不准确 | 方案 A：保留 testify 并在新授权下允许 `go.mod`/`go.sum` 执行 `go mod tidy` 使其成为直接依赖（同时以新记录澄清 `DEL-016` 历史表述，不改写已基线原文）；方案 B：改用标准库断言以贴合仓库既有测试风格。两者均需显式授权文件范围（方案 A 涉及 `go.mod`/`go.sum`） |
| DEL-020 INFO-2 | 非 E2E `server.host` 无格式校验；`net.JoinHostPort` 假定裸 host（`[::1]` 会双括号） | 建议整改：`internal/config/config.go` 增加非空 host 校验（拒绝方括号/IP 解析约束）并在 `internal/config/config_test.go` 补正反例；`cmd/workbench/main.go`/`main_test.go` 回归；L2-PROD/L2-TEST；需确认是否属于设计边界扩展 |

## 4. `DEL-025` 非阻塞发现

| 编号 | 摘要 | 建议方案与范围 |
|---|---|---|
| DEL-025 LOW-1 | 并发重复 `POST /api/set-password` 时，第二请求在 Step A 读到 `INITIALIZING` 会触发 `latchE2EGuardBroken()`，可能中断有效初始化 | **需先设计决策**：区分“竞争导致的暂态 INITIALIZING（拒绝但不 latch）”与“不变量/异常状态（latch）”；涉及 `internal/server/e2e_init_guard.go`、`internal/db/e2e_init_guard.go`、`internal/server/e2e_init_guard_test.go`、`internal/db/e2e_init_guard_test.go`；并发/持久化状态机边界 → 设计新版本 + 用户批准 + 独立审查 + L2-PROD/L2-TEST |
| DEL-025 INFO-1 | `CHANGELOG.md` F-02 放行集合 `OPTIONS` 措辞歧义 | 仅文档澄清 `CHANGELOG.md`；L2-DOC；可作为 Batch 1 低风险项（注意已冻结基线需新版本记录/新基线） |
| DEL-025 INFO-2 | `server started` 日志仍早于实际绑定；`BROKEN` 退出码 0（符合设计） | 日志位置可微调；退出码同 D-04 需设计决策；`cmd/workbench/main.go`、`main_test.go`；L2-PROD/L2-TEST |
| DEL-025 INFO-3 | INITIALIZING 守卫测试覆盖较窄且使用内存态注入 | 可在 `internal/server/e2e_init_guard_test.go` 增补 rate_limits/set-password 403 断言及持久化态验证；L2-TEST（若改变测试意图/语义需 L3 单独授权） |
| DEL-025 INFO-4 | 整改增量无 Git 前态快照（未跟踪文件） | 流程改进建议：后续整改前记录目标文件行数/SHA-256 清单作为报告附件（`L2-DOC`），无需业务代码；本次不追溯修改历史记录 |
| DEL-025 INFO-5 | Manifest 完整性验证时间未同步 | 已完成（Manifest 完整性验证时间更新至 2026-12-24），无需进一步整改 |

## 5. 建议分批与授权需求（供用户选择）

- **Batch 1（低风险文档/注释/测试覆盖，不改运行语义）**：DEL-025 INFO-1、DEL-025 INFO-3、D-10、DEL-025 INFO-4（流程记录）；操作层级 `L2-DOC`/`L2-TEST`；无需新设计版本（若涉及冻结基线文档则产生新版本与新基线 V2）。
- **Batch 2（小范围行为/配置/测试与依赖决策）**：D-03、D-07、D-09（可拆分）、DEL-020 LOW-3、DEL-020 INFO-2；视项涉及 `L2-PROD`/`L2-TEST`/`L2-DOC`；D-03/D-09 需设计确认或新设计版本；`LOW-3` 若选方案 A 需明确授权 `go.mod`/`go.sum`。
- **Batch 3（设计/安全/持久化/并发边界，需新设计版本 V4 与独立审查）**：D-01、D-02、D-04、D-05、D-06、DEL-025 LOW-1、D-08、D-11；须先设计、独立设计审查、用户设计批准、新任务授权，再实施/测试/独立实施审查/重新验收/新基线；可能涉及 L3 例外（安全/恢复/并发边界）。

## 6. 待用户决定

1. 选择要进入整改的批次或具体项（可自定义），并明确每项允许修改的文件范围与操作层级；
2. 对需设计变更的项，是否授权创建新设计版本（如 `DEL-010` V4）并走独立审查与设计批准流程；
3. 是否接受部分偏差继续作为永久已知限制（不整改）；
4. 任何实施前仍需新的授权记录；本草案不产生实施权限。
