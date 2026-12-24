# STAGE10-1 验证执行报告：Go / Python 单元测试与 E2E Harness

> 文档类型：`TEST_REPORT`（验证执行报告，非独立审查）
> 日期：2026-12-23
> Stage ID：`stage10-1`
> Task ID：`TASK-001`
> Deliverable ID：`DEL-005`（V1）
> 授权依据：`DEC-20261223-004`（用户授权在当前工作树补跑验证并生成标准 `TEST_REPORT`）
> 执行者：Maintainer（核心会话内直接执行；与设计作者为同一 AI 实例，不构成独立审查）

## 1. 验证基线与环境

| 项 | 值 |
|---|---|
| 工作目录 | `/data/workspace/workbench` |
| 分支 / HEAD | `main` / `92608f0a7022cbcf42a007358d3241fa03601e35` |
| 工作树状态 | 脏工作树（含被验证的未提交实现）：10 个已跟踪文件修改（+578/-51）+ 既有未跟踪 Go/测试/Harness/遗留报告文件 + 本追溯治理新增文档 |
| Go | `go1.25.0 linux/amd64` |
| Python | `Python 3.11.13` |
| Node | `v22.18.0`；`frontend/node_modules/.bin/vite` 存在 |
| Chrome | `Google Chrome 146.0.7680.80`（`/usr/bin/google-chrome`） |
| 构建产物 | `/tmp/wb-e2e-verify`（37,988,536 字节） |
| 约束遵守 | 未修改业务代码、测试资产、配置、依赖或遗留文档；未执行 Git Commit/Push/部署；未 source `.env` 或读取真实凭据 |

说明：本次测试在执行前、后核对 `git diff --stat` 均为 10 个已跟踪文件 / +578 -51，未产生仓库内额外文件；测试日志保存于 `/tmp`（未纳入仓库产物登记）。

## 2. 执行结果

| 编号 | 测试目标 | 实际命令（工作目录 `/data/workspace/workbench`） | 结果 | 关键证据 |
|---|---|---|---|---|
| T-01 | Go 全量回归（含 E2E 配置/DB 守卫/服务端探针与门禁） | `go test -tags sqlite_fts5 ./... -count=1` | `PASS` | 退出码 0；9 个包 `ok`：`internal/config` 0.007s、`internal/db` 5.068s、`internal/mcpclient` 0.014s、`internal/notify` 0.172s、`internal/pipeline` 1.215s、`internal/procdata` 0.003s、`internal/rag` 0.269s、`internal/schedule` 1.417s、`internal/server` 23.712s；无 `FAIL`（5 个包 no test files） |
| T-02 | Harness / 状态机 / AI stub / Vite 守卫 Python 单测 | `cd frontend/tests/pet/stage10_1a && python3 -m unittest test_ai_local_stub.py test_harness_state_machine.py test_vite_guard_contract.py -v` | `PASS` | 退出码 0；`Ran 21 tests in 1.454s` / `OK`（21 项全部 ok） |
| T-03 | 构建验证用二进制 | `go build -tags sqlite_fts5 -o /tmp/wb-e2e-verify ./cmd/workbench/` | `PASS` | 退出码 0；生成 37,988,536 字节可执行文件 |
| T-04 | Harness Mode B / AI off | `python3 frontend/tests/pet/stage10_1a/e2e_harness.py --binary /tmp/wb-e2e-verify --mode b --ai-mode off` | `PASS` | 退出码 0；`success=true`、`checks=13`（13 项均 `PASS`）、`phase=UI_LOGIN_PASSED`、`cleanupStatus=CLEAN`、`state=DESTROYED` |
| T-05 | Harness Mode B / AI local-stub | `python3 frontend/tests/pet/stage10_1a/e2e_harness.py --binary /tmp/wb-e2e-verify --mode b --ai-mode local-stub` | `PASS` | 退出码 0；`success=true`、`checks=14`（14 项均 `PASS`）、`phase=UI_LOGIN_AI_STUB`、`cleanupStatus=CLEAN`、`state=DESTROYED` |
| T-06 | Harness Mode A（Vite 代理/守卫）/ AI off | `python3 frontend/tests/pet/stage10_1a/e2e_harness.py --binary /tmp/wb-e2e-verify --mode a --ai-mode off` | `PASS` | 退出码 0；`success=true`、`checks=17`（17 项均 `PASS`）、`phase=UI_LOGIN_MODE_A`、`cleanupStatus=CLEAN`、`state=DESTROYED` |
| T-07 | Harness Mode A / AI local-stub | `python3 frontend/tests/pet/stage10_1a/e2e_harness.py --binary /tmp/wb-e2e-verify --mode a --ai-mode local-stub` | `PASS` | 退出码 0；`success=true`、`checks=18`（18 项均 `PASS`）、`phase=UI_LOGIN_AI_STUB_MODE_A`、`cleanupStatus=CLEAN`、`state=DESTROYED` |
| T-08 | Mode A 故障注入：篡改冻结 Vite 配置 | `python3 frontend/tests/pet/stage10_1a/e2e_harness.py --binary /tmp/wb-e2e-verify --mode a --ai-mode off --fault-inject vite-config` | `PASS`（按设计检出故障） | 退出码 0；`checks=18` 均 `PASS`；`abortReason=vite config tamper detected (fault injection)`；`faultInjection={kind: vite-config, detected: true, viteExited: true, guardStatus: violation, violations: [{kind: config_changed, ...}]}`；`cleanupStatus=CLEAN`、`state=DESTROYED` |
| T-09 | Mode A 故障注入：运行期 abort | `python3 frontend/tests/pet/stage10_1a/e2e_harness.py --binary /tmp/wb-e2e-verify --mode a --ai-mode off --fault-inject runtime-abort` | `PASS`（预期失败退出） | 退出码 1；`success=false`、`abortReason=fault injection: runtime-abort`、`statesVisited=[RUNNING, ABORT_REQUESTED, ABORTED, CLEANUP, DESTROYED]`、`outcomeUnknown=[]`、`cleanupStatus=CLEAN`、`state=DESTROYED` |
| T-10 | 启动超时失败注入与清理 | `python3 frontend/tests/pet/stage10_1a/e2e_harness.py --binary /tmp/wb-e2e-verify --mode a --ai-mode local-stub --timeout 0.001` | `PASS`（预期超时失败并清理） | 退出码 1；`success=false`、`cleanupStatus=CLEAN`、`state=DESTROYED`、`residual={clean: true, residualProcs: [], residualPorts: {}}`；runRoot 保留与 `artifacts/cleanup.json` 细节本会话未单独核对 |
| T-11 | AI 模式白名单拒绝 `real` | `python3 frontend/tests/pet/stage10_1a/e2e_harness.py --binary /tmp/wb-e2e-verify --mode b --ai-mode real` | `PASS`（按设计拒绝） | 退出码 1；输出 `{"success": false, "error": "unsupported ai_mode: 'real' (allowed: off, local-stub)"}` |

## 3. 遗留报告主张的核对结论

- 本次实际复跑覆盖：Go 全量测试、21 项 Python 单测、Mode B off/local-stub、Mode A off/local-stub、Mode A `vite-config` 篡改注入、Mode A `runtime-abort` 注入、Mode A 启动超时注入、`--ai-mode real` 拒绝。
- 上述结果与遗留报告的对应主张一致；**但本报告仅证明上述命令在 2026-12-23 当前脏工作树中的实际结果**，不代表遗留报告中未复跑的场景或子断言已由本会话验证。

## 4. 未覆盖 / UNKNOWN

| 项 | 状态 | 说明 |
|---|---|---|
| SIGTERM 注入清理场景 | `NOT COVERED` | 本次未执行信号注入；遗留报告称曾通过，未在本会话复核 |
| `--timeout` 失败后 runRoot 保留与 `artifacts/cleanup.json` 内容 | `NOT COVERED` | 仅观察到 `cleanupStatus=CLEAN`、`state=DESTROYED`、`residual.clean=true` |
| 独立临时 VM/容器长跑与人工桌面验收 | `NOT COVERED` / `UNKNOWN` | 遗留报告亦标 UNKNOWN；本会话未执行 |
| CI 三 job | `NOT COVERED` | 仓库当前无 CI 文件 |
| 独立设计审查发现的具体缺陷（如既有 DB 残留 WAL/SHM、清理/runRoot/DB fd 核验差异等） | `UNKNOWN` | 已由独立审查报告列出；本次复跑未针对每条发现设计专项回归验证 |
| 遗留报告中的精确耗时/全部子断言细节 | `UNKNOWN` | 只核对 harness 顶层 checks 状态与关键字段，未逐条复算全部历史数字 |

## 5. 结论

- 在本报告所述环境与脏工作树基线上，T-01～T-11 均达到预期结果；所有实际执行结果为 `PASS`，但该结果不等同于独立实施审查、用户验收或对现有未提交实现的接受。
- 当前仍存在未解决的独立设计审查发现（`DEL-004` 结论 `CONDITIONAL PASS`：1 HIGH / 6 MEDIUM / 5 LOW / 1 INFO）与未覆盖项；在用户作出保留/整改/回退决定前，不执行任何代码或测试修改，也不执行 Commit/Push/部署。

## 6. 日志与证据位置（临时路径）

- `/tmp/wb-go-test.log`（T-01）、`/tmp/wb-py-unittest.log`（T-02）
- `/tmp/wb-e2e-b-off.log`（T-04）、`/tmp/wb-e2e-b-stub.log`（T-05）、`/tmp/wb-e2e-a-off.log`（T-06）、`/tmp/wb-e2e-a-stub.log`（T-07）
- `/tmp/wb-e2e-a-viteconfig.log`（T-08）、`/tmp/wb-e2e-a-runtimeabort.log`（T-09）、`/tmp/wb-e2e-a-timeout.log`（T-10）、`/tmp/wb-e2e-real.log`（T-11）
