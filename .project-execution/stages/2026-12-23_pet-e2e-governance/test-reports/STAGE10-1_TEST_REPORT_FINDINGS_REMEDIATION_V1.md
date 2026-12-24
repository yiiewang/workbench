# STAGE10-1 验证报告：已审查发现整改（TASK-005 R1）

> 文档类型：`TEST_REPORT`
> 日期：2026-12-24
> Stage ID：`stage10-1`
> Task ID：`TASK-005`
> Deliverable ID：`DEL-024`（V1）
> 授权依据：`TA-001`（`DEL-022`）
> 执行者：Maintainer（核心会话内直接执行；非独立审查）

## 1. 环境与基线

| 项 | 值 |
|---|---|
| 工作目录 | `/data/workspace/workbench` |
| 分支 / HEAD | `main` / `92608f0a7022cbcf42a007358d3241fa03601e35` |
| 工作树 | 既有脏工作树 + `TASK-005` R1 整改（含此前未提交实现与 F-01 整改） |
| Go | `go1.25.0 linux/amd64` |
| Python | `Python 3.11.13` |
| Node | `v22.18.0` |
| Chrome | `Google Chrome 146.0.7680.80` |
| 约束 | 未修改授权外文件；未执行 Commit/Push/部署 |

## 2. 执行结果

| 编号 | 目标 | 实际命令 | 结果 | 关键证据 |
|---|---|---|---|---|
| T1 | 定向 Go 测试（F-01 复审 / F-02 / F-05 / F-07 覆盖） | `go test -tags sqlite_fts5 ./cmd/workbench/ ./internal/db/ ./internal/server/ -run 'TestListenAddr\|TestServerLogURL\|TestE2E\|TestOpenE2E\|TestHTTPSAudit\|TestPurgeAudit' -count=1 -v` | `PASS` | 退出码 0；3 个包 `ok`；日志 `/tmp/wb-task005-targeted-clean.log`（27 个 `--- PASS`） |
| T2 | Go 全量回归 | `go test -tags sqlite_fts5 ./... -count=1` | `PASS` | 退出码 0；11 个包 `ok`（`cmd/workbench`、`internal/config`、`internal/db`、`internal/mcpclient`、`internal/notify`、`internal/pipeline`、`internal/procdata`、`internal/rag`、`internal/schedule`、`internal/server` 等）；无 `FAIL`；日志 `/tmp/wb-task005-full.log` |
| T3 | 构建验证 | `go build -tags sqlite_fts5 -o /tmp/wb-task005-verify ./cmd/workbench/` | `PASS` | 退出码 0；生成 37,993,248 字节二进制 |
| T4 | 代码格式化检查 | `gofmt -l cmd/workbench/main.go cmd/workbench/main_test.go internal/server/e2e_init_guard.go internal/server/audit.go internal/server/e2e_init_guard_test.go internal/db/e2e_bootstrap.go internal/db/e2e_bootstrap_test.go` | `PASS` | 无输出（退出码 0） |
| T5 | Stage 10.1 Python 单元测试 | `python3 -m unittest test_ai_local_stub.py test_harness_state_machine.py test_vite_guard_contract.py -v` | `PASS` | 退出码 0；Ran 24 tests，OK；日志 `/tmp/wb-task005-py.log` |
| T6 | Harness Mode B / AI off | `python3 frontend/tests/pet/stage10_1a/e2e_harness.py --binary /tmp/wb-task005-verify --mode b --ai-mode off` | `PASS` | 退出码 0；`success=True`、`cleanupStatus=CLEAN`、`state=DESTROYED`、`phase=UI_LOGIN_PASSED`、checks 13/13 PASS；日志 `/tmp/wb-task005-e2e-b-off.log` |
| T7 | Harness Mode B / local-stub | `... --mode b --ai-mode local-stub` | `PASS` | 退出码 0；`success=True`、`cleanupStatus=CLEAN`、`phase=UI_LOGIN_AI_STUB`、checks 14/14 PASS；日志 `/tmp/wb-task005-e2e-b-local-stub.log` |
| T8 | Harness Mode A / AI off | `... --mode a --ai-mode off` | `PASS` | 退出码 0；`success=True`、`cleanupStatus=CLEAN`、`phase=UI_LOGIN_MODE_A`、checks 17/17 PASS；日志 `/tmp/wb-task005-e2e-a-off.log` |
| T9 | Harness Mode A / local-stub | `... --mode a --ai-mode local-stub` | `PASS` | 退出码 0；`success=True`、`cleanupStatus=CLEAN`、`phase=UI_LOGIN_AI_STUB_MODE_A`、checks 18/18 PASS；日志 `/tmp/wb-task005-e2e-a-local-stub.log` |

## 3. 覆盖说明

- **F-02**：`TestE2EInitGuardOpenRejectsNonInitWritesBeforeAudit` 覆盖 OPEN 下 `POST /api/login` 403 拒绝、`audit_logs` 为空、`rate_limits` 为空、探针 200、`/api/userinfo` 401、随后 `POST /api/set-password` 200 且状态转 `CLOSED`（间接证明 Step A 空业务表检查未被破坏）；`TestE2EInitGuardInitializingRejectsNonInitWrites` 覆盖 INITIALIZING 拒绝与无审计写入。
- **F-03**：覆盖 `read_control_token` 正常读取、短文件 `SystemExit`、缺失文件 `FileNotFoundError`；真实 HTTP 服务下 `GET /__stub/state` 与 `POST /__stub/scenario` 缺失/错误 token 返回 403、正确 token 返回 200。
- **F-05**：`TestE2EValidateOpenDataWhitelist` 覆盖 fresh OPEN 通过、写入业务表后返回 `init_state_inconsistent`。
- **F-07**：`TestOpenE2EFreshRejectsInvalid` 断言 `db_identity_mismatch`/`e2e_existing_db_unsupported`/`db_preflight_wrote` 错误码。
- **F-01 LOW-1/LOW-2、INFO-1 / F-06**：`TestListenAddr` 表驱动空 host/IPv4/IPv6 拼接；`TestListenAddrIPv6LoopbackBind` 实测 `::1` 绑定（本次未跳过）并断言 IPv6 loopback/端口；`TestServerLogURL` 覆盖空 host/IPv4/IPv6 日志 URL。
- **F-04**：`e2e_harness.py` 文件头修改为注释文本，不改变运行逻辑；Python 单测与 Harness 运行验证导入/执行正常。
- **F-06 其余项**：`BROKEN` 进程退出码按 `DEL-010` §6.4 设计声明保持不变，未在本次修改。

## 4. 未覆盖 / UNKNOWN

| 项 | 状态 | 说明 |
|---|---|---|
| Harness 故障注入（`vite-config`、`runtime-abort`、超时、`--ai-mode real` 拒绝） | `NOT RE-RUN` | 本轮仅改服务端守卫/审计、测试与注释，未改 Vite 守卫/取消状态机/清理状态机；既有 `DEL-005` 记录保留，不表述为本轮复跑 |
| Harness Mode A 其他场景 | `NOT RE-RUN` | 已跑 Mode A off 与 Mode A local-stub；未跑故障注入组合 |
| SIGTERM 注入、runRoot 保留细节、独立 VM 长跑、人工桌面验收、CI | `NOT COVERED` | 与既有 `DEL-005` 缺口一致 |
| 独立实施复审 | `NOT COMPLETED` | 本报告为 Maintainer 自验证记录，非独立验证；独立 Reviewer 审查待执行 |
| 设计已披露偏差 11 项、`DEL-020` LOW-3/INFO-2 | `NOT COVERED`（授权排除） | 未修改、未测试，待用户另行决定 |
| 用户验收、基线、Commit/Push/部署 | `NOT AUTHORIZED` | 不在 `TA-001` 范围 |

## 5. 结论

- `TASK-005` R1 整改在当前工作树通过定向测试、Go 全量回归、构建、格式检查、Python 单元测试（24 项）及 Harness Mode B/A 正常与 local-stub 场景（全部 `cleanupStatus=CLEAN`）；未发现本次修改引入的失败项。
- 本报告为 Maintainer 自验证执行记录，不代表独立审查、用户验收或允许 Commit/Push/部署。
