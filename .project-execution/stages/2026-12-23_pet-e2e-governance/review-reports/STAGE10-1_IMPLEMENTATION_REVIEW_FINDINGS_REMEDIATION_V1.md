# INDEPENDENT IMPLEMENTATION REVIEW / 独立实施审查报告（TASK-005 R1 整改审查）

## 1. 报告元数据

- **文档类型**：`INDEPENDENT IMPLEMENTATION REVIEW`（独立实施审查报告；对应 `DEL-025` V1）
- **审查日期**：2026-12-24
- **项目 / 分支 / HEAD**：`/data/workspace/workbench` / `main` / `92608f0a7022cbcf42a007358d3241fa03601e35`（脏工作树）
- **实际执行者**：独立 Reviewer（独立 Agent 实例）
- **执行方式**：由调用方通过独立 Agent 调用启动；本 Reviewer 仅执行静态只读核对（文件读取与只读 Git/哈希/文本检索命令），并仅新建本审查报告文件（唯一写操作）。
- **独立性说明**：本 Reviewer 与 `TASK-005` R1 整改实施者/自验证者（Maintainer 兼任 Implementer，`DEL-023`/`DEL-024`）、`TA-001`/`DEL-021` 决策记录作者、前轮 Reviewer（`DEL-013`/`DEL-020`）、`DEL-010` V3 设计作者均非同一 Agent 实例/会话上下文；未参与本次整改代码、测试、CHANGELOG 或任何治理产物撰写。本审查不构成用户验收、整改批准、设计边界变更、基线冻结或 Commit/Push/部署授权。
- **审查范围**：
  1. `DEL-013` F-02～F-07、`DEL-020` LOW-1/LOW-2/INFO-1 逐项整改正确性与测试有效性；
  2. 测试资产是否删除/合并/弱化既有测试或改变测试意图/语义；
  3. 实际改动与有效授权 `TA-001`（`DEL-022`，`DEC-20261223-012/013/014`）允许文件/操作/排除项的一致性；
  4. `DEL-023`/`DEL-024` 描述、`CHANGELOG.md` 条目与 Manifest（`DEL-021`～`DEL-025`）只读一致性；
  5. 新发现分级与总体结论。
- **证据边界与约束遵守**：仅执行允许的只读命令（`git status`/`rev-parse`/`diff`、`wc`、`sha256sum`、`stat`、`nl`、`sed`、`grep`）；仅创建本报告文件；未修改任何业务代码、测试、配置、依赖、遗留文档或既有治理产物（含 Manifest、设计、审查、测试、决策记录）；未执行 `git add/commit/push/stash/checkout/reset`；未运行测试、构建、格式检查、服务、Chrome/Vite/AI stub 或数据库操作；未安装依赖、未部署；未读取或输出 `.env`、真实密钥或凭据值。**`DEL-024` 的 PASS 及命令结果均为 Maintainer 自验证记录，非本 Reviewer 执行或独立验证。**

## 2. 输入实测核对（行数 / 字节 / SHA-256）

### 2.1 设计与治理输入

| 文件 | 角色 | 实测行数 / 字节 | 实测 SHA-256 | 核对结果 |
|---|---|---|---|---|
| `.project-execution/stages/2026-12-23_pet-e2e-governance/design/STAGE10-1_DESIGN_PET_E2E_HARNESS_V3.md` | `DEL-010` V3 设计基准 | 243 / 40516 | `3e28c2684d7cf2dc57c79d4e567d16d0de355f2215a8ae32daadf7141c28a4da` | 与任务给定值一致 |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/review-reports/STAGE10-1_IMPLEMENTATION_REVIEW_PET_E2E_HARNESS_V1.md` | `DEL-013` 既有实现审查 | 201 / 36577 | `ad2814d1a14805b1a124c1d6c75aa732ada3ccef71e943e9828dbecca65e082e` | 与任务给定值一致 |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/review-reports/STAGE10-1_IMPLEMENTATION_REVIEW_F01_LISTEN_V1.md` | `DEL-020` F-01 复审 | 162 / 24515 | `71f403790d6991dfeb0bb1ccbfe5b397b516e1c8fa8ffd0a16abdb0293c34cce` | 与任务给定值一致 |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/decisions/STAGE10-1_DECISION_RECORD_FLEXIBLE_AUTHORIZATION_V1.md` | `DEL-021` 模式/设计批准/预授权 | 78 / 8414 | `f2f8a818a539654bbd4a612afdb24153960cb5a038578a5da0e2dfb7ac885a72` | 与任务给定值一致 |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/decisions/STAGE10-1_DECISION_RECORD_TASK_AUTHORIZATION_TA001_V1.md` | `DEL-022` `TA-001` | 123 / 9906 | `7945a6a3b6fdea97df8a10ccbe7b5d8c61f9a59ac1739596e42ccf4c652f6e8b` | 与任务给定值一致 |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/implementation-reports/STAGE10-1_IMPLEMENTATION_REPORT_FINDINGS_REMEDIATION_V1.md` | `DEL-023` 实施报告 | 68 / 8057 | `9d501bbc0973eb1878e3d42f9d569c26b1bd47d59b8720a6d0a1cce3f03bc84d` | 与任务给定值一致 |
| `.project-execution/stages/2026-12-23_pet-e2e-governance/test-reports/STAGE10-1_TEST_REPORT_FINDINGS_REMEDIATION_V1.md` | `DEL-024` 测试报告 | 62 / 6128 | `038d42fd744caf7d1f1f2f5e280eebad28b386ee1e031674471f1218eb7c8777` | 与任务给定值一致 |
| `.project-execution/project-management/DELIVERABLE_MANIFEST.md` | Manifest | 690 / 52432 | `a39fd91894bc53eb3dc9005ebe1bacfa772726fe98be5e23f79990f1f035014b` | 只读核对，见 §6 |

### 2.2 整改涉及文件

| 文件 | 实测行数 / 字节 | 实测 SHA-256 | 核对结果 |
|---|---|---|---|
| `cmd/workbench/main.go` | 209 / 6833 | `36b02432767388964b88e598aec2fb56586648bb7875968494fe9c0c54e6001a` | 一致 |
| `cmd/workbench/main_test.go` | 87 / 3367 | `cbb55f6b7ccdb7409d2720823057be33d8078afbfa0b0acec3b758fbef53de3e` | 一致 |
| `internal/server/e2e_init_guard.go` | 172 / 5762 | `50ee21750fcf19b7c95a7e10a0535ef653e274170d9e6ec4abcf75d866863fe3` | 一致 |
| `internal/server/audit.go` | 302 / 10337 | `51580ed3fe43721c66634c30f8891bd088ea3a0d59b49c56447f7e7e878a9025` | 一致 |
| `internal/server/e2e_init_guard_test.go` | 276 / 10140 | `4733d3febe4847cf580b54cd6d637e1630ddab26e7bd254021938ecee1974c47` | 一致 |
| `internal/db/e2e_bootstrap.go` | 914 / 31723 | `29d426c8f61eb03f5153366e12342b233c54464275ecaee98776de69f0017af4` | 一致 |
| `internal/db/e2e_bootstrap_test.go` | 391 / 12051 | `11308a329da6ac2e04685aef97812543e7b1dc620214a7838a69098c5059c0bf` | 一致 |
| `frontend/tests/pet/stage10_1a/test_ai_local_stub.py` | 173 / 7640 | `778a0666416e0ea9fd0e53629baa978857f094dc0e934abbbca3d31e475507d5` | 一致 |
| `frontend/tests/pet/stage10_1a/e2e_harness.py` | 3076 / 128004 | `1b703de1b935f9f12a5012d58ee580a19457b89b521608037873278e10525f3c` | 一致 |
| `CHANGELOG.md` | 5953 / 1063893 | `218b1e65ee9fc16548d3f5db05c8a51e38b25ab67350097ea5091cccfb60275b` | 一致 |

全部输入与任务给定值逐项一致；`DEL-023` §2 与 Manifest 完整性锚点中 `DEL-021`～`DEL-024` 的行数/字节/SHA-256 亦与实测一致。

## 3. 本轮实际执行的只读命令与关键输出摘要

| 只读命令/操作 | 关键输出摘要 |
|---|---|
| `git status --porcelain=v1 -uall`、`git rev-parse --abbrev-ref HEAD`、`git rev-parse HEAD` | `main` / `92608f0a7022cbcf42a007358d3241fa03601e35`；10 个已跟踪 `M`（无 `D`）＋既有未跟踪实现/治理产物；`DEL-025` 报告文件审查前不存在 |
| `wc -l`/`wc -c`/`sha256sum`（§2 全部 18 个文件） | 均与任务给定值一致 |
| `git diff --stat` / `--numstat`、`git diff -- cmd/workbench/main.go CHANGELOG.md internal/server/audit.go` | `10 files changed, 613 insertions(+), 52 deletions(-)`；`CHANGELOG.md` +127/-0（顶部新增 F-01 与 TASK-005 整改条目）；`audit.go` 相对 HEAD +10 行（守卫启用未 CLOSED 跳过审计＋set-password 跳过）；`main.go` 相对 HEAD 含既有 Stage 10.1A/B＋F-01＋`serverLogURL`/日志位置 |
| `git diff --numstat -- '*_test.go' '*_test.py'` | 仅 `internal/config/config_test.go` +138/-0（既有未提交实现）；其余既有跟踪测试未改；整改测试文件均为未跟踪新增/修改 |
| `stat -c '%y %n'`（全部整改文件、既有未提交实现、禁止项文件） | 10 个整改文件 mtime 为 `2026-12-24 09:54~09:57`；`internal/config/config.go`、`internal/db/e2e_init_guard.go`、`internal/db/e2e_init_guard_test.go`、`internal/server/server.go`/`routes.go`/`admin.go`/`middleware.go`、`internal/sqlitevec/vec.go`、`go.mod`/`go.sum`、其余 Harness 文件 mtime 均为 2026-11-13/11-27/12-21/12-22，早于本次整改 |
| `Read`/`nl`/`sed`/`grep` 读取 `main.go`、`main_test.go`、`server/e2e_init_guard.go`、`server/audit.go`、`server/e2e_init_guard_test.go`、`db/e2e_bootstrap.go`、`db/e2e_bootstrap_test.go`、`db/e2e_init_guard.go`、`test_ai_local_stub.py`、`ai_stub.py`、`e2e_harness.py` 文件头与关键调用点、`server.go`/`routes.go`/`auth.go`/`static.go`/`share.go`/`middleware.go` | 逐项核对 F-02/F-05/F-07/LOW-1/LOW-2/INFO-1/F-06/F-03/F-04 实现与测试 |
| `grep -n 'func Test'`、`grep -c 'def test_'` | `internal/db/e2e_bootstrap_test.go` 10 项、`internal/server/e2e_init_guard_test.go` 6 项、`cmd/workbench/main_test.go` 3 项；Python `test_ai_local_stub.py` 10、`test_harness_state_machine.py` 8、`test_vite_guard_contract.py` 6，合计 24 项（与 `DEL-024` 一致） |
| `grep` 核对 `e2eIsMetaTable`、`db_identity_mismatch`/`e2e_existing_db_unsupported`/`db_preflight_wrote`、`unsupported_dependency`、`ListAuditLogs`/`RateLimitCheck`/`handleLogin` 实现 | 确认白名单唯一实现、错误码来源与测试断言对应、stub 异常类型、审计/限流断言有效性 |
| `grep`/`sed` 读取 `DEL-010` V3 §3/§4/§6 相关条款、`DEL-013`/`DEL-020` 发现原文、`TA-001`、`DEL-023`/`DEL-024`、Manifest 第 37–41、525–690 行 | 核对设计契约、授权边界、报告描述与 Manifest 状态/路径/哈希 |

**未执行（明确）**：未运行 `go test`、`go build`、`gofmt`、`python3 -m unittest`、Harness、Chrome CDP、Vite、AI stub 或任何 HTTP/DB 探测；未运行格式化或 lint；未读取 `.env` 或真实密钥/凭据。

## 4. 逐项整改核对

### 4.1 `DEL-013` F-02（LOW）：OPEN/INITIALIZING 非初始化请求拒绝与审计隔离

**结论：修复正确且测试有效（附并发残余 LOW，见 §5）。**

- **中间件顺序**：`internal/server/routes.go:12-17` 中 `e2eGuardMiddleware()` 为最外层（先于 compression/logging/securityHeaders/`auditHTTPMiddleware`），守卫拒绝时不会进入审计、限流或业务 handler。
- **拒绝逻辑**：`internal/server/e2e_init_guard.go:77-93`：BROKEN 时优先返回 503 并 `StopExecution`；`enabled && state != CLOSED && !e2eInitGuardAllowsOpenRequest(method, path)` 时以 `writeFailMsg(403, CodeForbidden, "initialization guard rejects non-init request in state "+state)` 拒绝并 `StopExecution`。
- **允许集合**：`internal/server/e2e_init_guard.go:62-73`：`OPTIONS` 恒允许；`GET`/`HEAD` 仅非 `/api/`、`/api/__e2e/*`、`/api/userinfo`；`POST` 仅精确 `/api/set-password`。
  - 覆盖 Harness 需求：Phase R 的 `GET /`、`GET /api/__e2e/identity`、`/api/__e2e/routes`、`GET /api/__e2e/route-probe`、`GET /api/userinfo`（`e2e_harness.py:749,803,811,832`）；Phase I 的错误/正确 `POST /api/set-password`（`:1228,1247`）与 CLOSED 后登录 `POST /api/login`（`:1281`，位于 set-password 成功后）均符合。
  - 未过度放行：所有写类方法（POST/PATCH/PUT/DELETE）仅精确放行 `/api/set-password`；`GET`/`HEAD` 的 `/api/*` 仅放行只读探针与 `/api/userinfo`。非 `/api` GET/HEAD 路由经核对仅 `/s/{token}`（`share.go:280-300` 仅 `GetShareByToken` 读取/SELECT）、`handleStaticWithAuth`/`handleStatic`（`static.go:167-246` 仅读）及静态资源，无业务表写入；`/api/userinfo` 的 `AuthMiddleware`（`auth.go:135-171`）仅校验与读取；探针 handler 使用 `GetRoutesReadOnly()`（`e2e_probe.go:205-241`），不执行 handler、不读写业务 DB。`OPTIONS /api/*` 由 `securityHeadersMiddleware`（`middleware.go:103-106`）直接返回 204，不进入后续 handler；非 `/api` 无写类 OPTIONS 路由。未发现其他可经 GET/HEAD/OPTIONS 触发的业务表写路径。
- **审计隔离**：`internal/server/audit.go:40-49`：守卫启用且 `broken || state != CLOSED` 时跳过全部审计；守卫启用时 `/api/set-password` 始终跳过（含 CLOSED），与 `DEL-010` V3 第 141 行及 `DEL-023` 一致；非 E2E（`hasE2EInitGuard()` 为假）保持原审计行为，无生产路径回归。
- **状态转换/错误码**：`handleSetPasswordE2E`（`e2e_init_guard.go:97-148`）保持 enabled/非 BROKEN/OPEN 门禁，校验失败不 latch，仅 Step A/B 失败 latch；CLOSED 转换仅在 Step B 成功后；BROKEN 503 行为未变。非初始化请求 403 为明确 fail-closed 语义，与设计无冲突。
- **新增测试有效性**：
  - `internal/server/e2e_init_guard_test.go:131-190` `TestE2EInitGuardOpenRejectsNonInitWritesBeforeAudit`：OPEN 下 `POST /api/login` 断言 403；`ListAuditLogs(ctx,0,0,true,...)`（`inbox_audit.go:360-386` 以 `org_id=0` 过滤，可捕获该请求会产生的 org_id=0 审计行）断言为空；`RateLimitCheck(ctx,"login:192.0.2.1",time.Minute)`（`httptest.NewRequest` 默认 RemoteAddr 为 `192.0.2.1:1234`，与 `handleLogin` 的 `clientIP` 键一致）断言为 0，证明 handler/限流未执行；随后探针 200、`/api/userinfo` 401 为正控；合法 `set-password` 200 且状态 `CLOSED`/非 broken，间接证明空表 Step A 未被破坏。断言非空转/恒真。
  - `internal/server/e2e_init_guard_test.go:192-216` `TestE2EInitGuardInitializingRejectsNonInitWrites`：INITIALIZING 下 `POST /api/login` 403 且 audit_logs 为空；有效但较 OPEN 用例窄（未断言 rate_limits 与 `set-password` 403，且测试脚手架在 DB 持久化 OPEN 时仅在内存设置 INITIALIZING，见 §5 INFO-3）。
  - 既有 `TestE2EInitGuardSetPasswordFlow`（`:88-129`）、`TestE2EInitGuardBrokenBlocksRequests`（`:218-232`）、`TestE2EValidateClosedInitDetectsViolation`（`:234-258`）、`TestE2EInitGuardBrokenInvokesShutdownOnce`（`:260-276`）均保留未削弱。

### 4.2 `DEL-020` LOW-1/LOW-2：测试意图注释、子测试名、IPv6 跳过条件与断言

**结论：已正确整改。**

- `cmd/workbench/main_test.go:14-33`：`TestListenAddr` 增加 `// TestXxx` 意图注释，明确空 host/IPv4/IPv6 契约及旧 `fmt.Sprintf("%s:%d", ...)` 回归；子测试名改为 `empty_host_binds_all_interfaces`/`ipv4_loopback`/`ipv6_loopback_bracketed`；`assert.Equal` 精确断言 `":8080"`/`"127.0.0.1:18080"`/`"[::1]:18080"`。旧实现在 `::1` 下输出 `::1:18080`，该用例必然失败，直接覆盖 F-01 回归。
- `cmd/workbench/main_test.go:35-67`：`TestListenAddrIPv6LoopbackBind` 增加意图注释；在 `net.Listen` 前先 `net.SplitHostPort(listenAddr("::1", 0))` 并断言 host `::1`、端口数字，旧非法拼接会在该步直接失败而不会被 Skip 掩盖；`net.Listen` 失败仅在 `syscall.EAFNOSUPPORT`/`EADDRNOTAVAIL`/`EPROTONOSUPPORT`（经 `errors.Is`）时 `t.Skipf`，其他错误 `require.NoError` 失败；断言 `ip.IsLoopback()`、`ip.To4()==nil`、`ip.To16()!=nil`、绑定端口 `>0`。地址族与端口断言强度满足 LOW-2 建议。
- 既有 F-01 断言与 3 个子测试均保留，无删除/弱化。

### 4.3 `DEL-020` INFO-1 / `DEL-013` F-06：启动日志 URL/顺序与 BROKEN 退出码

**结论：已按授权最小改动正确整改；BROKEN 退出码语义符合设计（保留 INFO）。**

- `cmd/workbench/main.go:203-209` 新增 `serverLogURL(host, port)`：空 host 回退 `localhost`，非空使用 `listenAddr`（`net.JoinHostPort`），IPv6 输出 `http://[::1]:<port>`；`main.go:187-194` 将该 URL 写入 `server started` 日志。
- 日志位置：`main.go:181-185` 先执行 `config.VerifyExplicitE2EFileUnchanged`，`:187-194` 再输出 `server started`，原“监听前配置复核之前打印 started”问题已修正；配置复核逻辑本身未改变。
- `main_test.go:69-87` `TestServerLogURL` 覆盖空 host/IPv4/IPv6 三种 URL 输出，断言精确。
- **BROKEN 退出码**：`main.go:197` 仍以 `iris.WithoutServerError(iris.ErrServerClosed)` 运行，`app.Shutdown` 后 `run()` 返回 nil、进程退出码 0；与 `DEL-010` V3 第 169/218 行“BROKEN 不强制退出进程（503 中间件 + Shutdown 回调 fail closed）”一致，`DEL-023`/`DEL-024` 明确声明保持该设计语义未改，符合授权边界（非缺陷，仅监控需依赖日志）。
- 残余观察（INFO-5）：`server started` 仍位于实际 `app.Run` 绑定之前，绑定失败时仍会先输出该日志；日志位置改善不改变此顺序限制。

### 4.4 `DEL-013` F-03：AI stub 控制 token 单测真实性与 HTTP 鉴权

**结论：已正确整改，测试真实有效。**

- `test_ai_local_stub.py:93-99`：`test_control_token_configured` 改为写入 token 文件（含换行）并断言 `ai_stub.read_control_token(path)` 返回值与注入 token 一致，摆脱原“仅长度断言”的近恒真缺陷（该测试缺陷修复属 `TA-001` L2-TEST-REMEDIATE 与 F-03 明确范围）。
- `test_ai_local_stub.py:102-116`：短 token 文件触发 `SystemExit`、缺失文件触发 `FileNotFoundError`，与 `ai_stub.py:57-61` 实现一致。
- `test_ai_local_stub.py:119-169`：`StubControlPlaneAuthTest` 真实启动 `StubHTTPServer(("127.0.0.1", 0), StubHandler)` 与后台线程；`setUp` 保存/覆盖/在 `addCleanup` 中恢复 `StubHandler.state` 类属性（cleanup LIFO：先 `_stop_server` 再恢复）；`_stop_server` 执行 `shutdown()`、`server_close()`、`thread.join(timeout=5)`；`_request` 使用 `HTTPConnection` 并在 finally 关闭；`ai_stub.py:176-177` 响应带 `Connection: close`，`StubHTTPServer` 绑定端口 0 且 `daemon_threads=True`。无固定端口冲突/线程泄漏/跨用例状态污染（unittest 默认串行）。
- 断言：`GET /__stub/state` 与 `POST /__stub/scenario` 在缺失 header 与错误 token 下均断言 403；正确 token 分别断言 200 及 `totalRequests`/`queued >= 1`（对应 `ai_stub.py:199-243` 的 `hmac.compare_digest` 鉴权），非空转。
- Python 用例计数：本文件 10 项（原 7 项中 `test_control_token_configured` 保留并增强 + 新增 3 项），其余两文件 8+6，共 24 项，与 `DEL-023`/`DEL-024` 一致；未删除既有用例。

### 4.5 `DEL-013` F-04：Harness 文件头依赖说明

**结论：已按授权仅修改文件头注释，说明准确（附证据边界 INFO / 既有偏差说明）。**

- `e2e_harness.py:14-15` 改为“除 Chrome CDP 登录路径复用既有第三方 `websockets` 包（缺失时显式抛出 `unsupported_dependency`）外，仅使用 Python 标准库；不自动安装依赖”。
- 与实现一致：`e2e_harness.py:1504-1506` 在运行时 `import websockets`，失败抛 `HarnessError("unsupported_dependency", ...)`；`ai_stub.py` 与单测仅标准库。
- 未发现语义改动迹象：`e2e_harness.py` 为未跟踪文件，无 Git 前态可 diff；相对 `DEL-013` 记录的 3075 行，现为 3076 行（+1 行，与文件头单行说明扩为两行吻合），mtime `2026-12-24 09:55:19` 为本次整改时间；除第 14–15 行外未修改其他内容的结论结合行数差、mtime 与 `DEL-024` 记录（非本 Reviewer 复跑）判断。
- 第 12 行“尚未实现完整取消状态机与 Vite/AI stub”仍为过时表述，但属 `DEL-010` §6.11 已披露偏差，`TA-001` 明确排除其整改；`DEL-023` §1 亦在“未处理”中如实列明，非本次越权/遗漏。

### 4.6 `DEL-013` F-05：OPEN 白名单复用 `e2eIsMetaTable`

**结论：语义等价、测试有效。**

- `internal/db/e2e_bootstrap.go:604-607`：`e2eValidateOpenData` 改为 `if e2eIsMetaTable(name) { continue }`，引用同包 `internal/db/e2e_init_guard.go:26-32` 的统一定义（`schema_migrations`、`schema_sha256`、`app_secrets`、`e2e_init_state`、`roles`、`file_chunk_fts_*`/`file_chunk_vec_*`）。与 `DEL-013:143-146` 描述的原两处白名单一致，与 `DEL-010` V3 第 132 行白名单一致；`e2eRolesExact` 精确种子校验仍在（`e2e_bootstrap.go:616`）。`grep` 确认无其他重复白名单实现。
- 相对 `DEL-013` 记录 918 行，现为 914 行（-4 行），与复用 helper 删除重复分支相符。
- 新测试 `internal/db/e2e_bootstrap_test.go:161-187` `TestE2EValidateOpenDataWhitelist`：fresh OPEN 下 `e2eValidateOpenData(conn, ctx)` 通过；执行 `INSERT INTO orgs(id, name)`（`000001_core.up.sql` 定义 `orgs(id,name)`，`created_at` 有默认值）后断言错误包含 `init_state_inconsistent`。`DB.conn` 为 `*sql.DB`（`db.go:58-62`），`Conn(ctx)`/`defer conn.Close` 与 `defer d.Close` 释放顺序正确，断言真实有效。

### 4.7 `DEL-013` F-07：拒绝类测试错误码断言与测试意图

**结论：已正确整改，既有测试保留。**

- `internal/db/e2e_bootstrap_test.go:108-159` `TestOpenE2EFreshRejectsInvalid` 补充意图注释，并为 4 个子测试保留原场景且增加错误码断言：
  - `wrong dev ino`：`ExpectedDBIno++` → `e2eCheckFileIdentity` dev/ino 校验（`e2e_bootstrap.go:205-207`）返回 `db_identity_mismatch`；
  - `non-empty db`：16 字节文件 → 身份通过后 `requireEmpty && info.Size()!=0`（`:209-210`）返回 `e2e_existing_db_unsupported`；
  - `preexisting wal`：预存 `-wal` → 后缀循环（`:224-227`）返回 `db_preflight_wrote`；
  - `bad mode`：`chmod 0644` → 模式校验（`:195-196`，先于 dev/ino/size）返回 `db_identity_mismatch`。
  - 均先断言 `err != nil` 再断言错误码子串，与源码错误构造顺序一致；断言真实有效，未删除/弱化原有子测试。
- 其余既有测试函数（`TestOpenE2EFreshBootstrap`、`ReopenOpen`、`Closed`、`InitializingPersistsBroken`、`BrokenRefused`、`FreshWALSHMLockIdentity`、`RejectsMalformedWALSHM`、`LegacyDBFailsClosedWithoutMigration`）均完整保留；文件行数 342→391（+49）与新增断言/意图注释/`TestE2EValidateOpenDataWhitelist` 相符。

## 5. 分级发现（本轮新发现/残余，均非阻塞）

统计：**0 BLOCKER / 0 HIGH / 0 MEDIUM / 1 LOW / 5 INFO**（未发现本次整改引入的功能缺陷、越权改动或既有测试删除/弱化；上述整改项均已正确闭合）。

### LOW-1 并发重复 `POST /api/set-password` 在 Step A 竞争窗口内可能将有效初始化 latch 为 `BROKEN`（既有实现，E2E-only，fail-closed）

- **位置**：`internal/server/e2e_init_guard.go:62-73,97-110,134-146`；`internal/db/e2e_init_guard.go:334-366`；`internal/server/server.go:383-386`。
- **证据/机制**：守卫在 OPEN 与 INITIALIZING 均放行 `POST /api/set-password`；`handleSetPasswordE2E` 先读取内存快照要求 `state == OPEN`（`:107`），通过后调用 `E2EInitStepA`。两个并发请求可在第一个 Step A 提交前都看到内存 `OPEN`；SQLite 单连接与 `BEGIN IMMEDIATE` 序列化后，第一个 Step A 提交 `INITIALIZING`，第二个 Step A `e2eReadInitStateRow` 读到 `state=INITIALIZING != OPEN` 返回 `ErrE2EInitStateInvalid`（`internal/db/e2e_init_guard.go:342-348`），`handleSetPasswordE2E` 对任意 Step A 错误均调用 `latchE2EGuardBroken()`（`:134-137`），从而在第一个有效初始化进行中设置 `BROKEN` 并触发 Shutdown；若 Step B 被中断，下次启动还会把持久化 `INITIALIZING` 转 `BROKEN`。
- **影响**：仅 E2E loopback 初始化窗口；结果为 fail closed（不构成安全绕过），但客户端短时重试/双击并发可能破坏本可成功的初始化并需重建 fresh DB。属既有实现/设计“Step A 状态失败即 latch”规则的并发边界，非本次整改引入，`DEL-010` §4 未单列并发重复请求语义。
- **建议（不在本次授权范围，未整改）**：在内存侧以锁保护的 CAS 将 `OPEN→INITIALIZING`（或对非 `OPEN` 的 Step A 拒绝映射为 409 且不 latch），或在 `E2EInitStepA` 中区分“已有其他初始化在进行（冲突）”与真实状态损坏；并补充并发重复 set-password 测试。后续是否纳入设计/授权由用户决定。

### INFO-1 `CHANGELOG.md:16` F-02 放行集合表述略有歧义

- **位置**：`CHANGELOG.md:16` vs `internal/server/e2e_init_guard.go:63-73`。
- **说明**：条目写“仅放行 `GET`/`HEAD`/`OPTIONS`（非 `/api`、`/api/__e2e/*`、`/api/userinfo`）与 `POST /api/set-password`”，可能被理解为 `OPTIONS` 也受括号内路径限制；实际 `OPTIONS` 对所有路径恒放行（`OPTIONS /api/*` 由 `securityHeadersMiddleware:103-106` 返回 204，不写 DB，无安全影响），`DEL-023` 第 16 行表述准确。建议后续文档措辞明确区分 `OPTIONS` 与其他方法。

### INFO-2 F-06 日志位置与退出码残余可观测性

- **位置**：`cmd/workbench/main.go:187-199`；`DEL-010` V3 第 169/218 行。
- **说明**：日志已移至配置复核之后，但仍位于实际 `app.Run` 监听之前，绑定失败时仍会先输出 `server started`；BROKEN 触发 Shutdown 后 `run()` 返回 nil、退出码仍为 0（设计明确不强制退出）。均为设计已声明/可接受的监控事项，不构成整改缺陷；运行时监控需以 `e2e init guard latched BROKEN` 日志/503 为准。

### INFO-3 INITIALIZING 守卫测试范围较窄且使用内存态注入

- **位置**：`internal/server/e2e_init_guard_test.go:192-216`；`internal/server/e2e_probe.go:99-122`。
- **说明**：该测试在 DB 实际为 OPEN 时通过 `ConfigureE2EInitGuard(..., E2EInitStateInitializing, ...)` 仅设置内存状态（配置函数不核对 DB 持久化状态），且仅断言 `POST /api/login` 403 与 `audit_logs` 为空，未像 OPEN 用例那样断言 `rate_limits` 为空、探针/`userinfo` 可用及 `POST /api/set-password` 在 INITIALIZING 返回 403。对中间件分支的验证仍有效，但覆盖完整性可后续加强；不影响 F-02 本次结论。

### INFO-4 未跟踪文件的整改增量缺少 Git 前态快照

- **位置**：`internal/server/e2e_init_guard.go`、`internal/server/e2e_init_guard_test.go`、`internal/db/e2e_bootstrap.go`、`internal/db/e2e_bootstrap_test.go`、`frontend/tests/pet/stage10_1a/test_ai_local_stub.py`、`e2e_harness.py`（均为未跟踪或新增）。
- **说明**：这些文件相对 HEAD 无历史 diff，本次整改增量的识别依据为 `DEL-013`/`DEL-020` 记录的前态行数/内容、当前行数差（-4/+49/+23/+87/+78/+1）、mtime（`2026-12-24 09:54~09:57` 与其余文件 12-21/22 分离）及源码逻辑交叉核对，未发现范围外改动迹象；但无法像已跟踪文件那样直接 diff 审查。建议后续类似整改可保留前态哈希/差异快照（不越权提交）。

### INFO-5 Manifest 完整性验证时间未同步至 2026-12-24

- **位置**：`.project-execution/project-management/DELIVERABLE_MANIFEST.md:657`（完整性验证时间 `2026-12-23`）与第 573–690 行 `DEL-021`～`DEL-024`（Created/Updated `2026-12-23`/`2026-12-24`，本轮已登记）。
- **说明**：Manifest 中 `DEL-021`～`DEL-024` 状态（`VERIFIED`）、路径与哈希锚点与实测文件完全一致，`DEL-025` 为 `NOT_CREATED` 且路径与本报告目标一致；仅“完整性验证时间”仍为 `2026-12-23`，与本轮 2026-12-24 追加登记的时间线不一致，属治理时间戳精细度问题，不影响状态/锚点一致性。本 Reviewer 未修改 Manifest，后续更新由 Maintainer 处理。

## 6. 测试资产有效性与范围/授权合规核对

### 6.1 测试资产

- **删除/合并/弱化核对**：`git diff --numstat -- '*_test.go' '*_test.py'` 仅 `internal/config/config_test.go` +138/-0（既有未提交实现）；其余既有测试未改。逐文件核对：
  - `internal/db/e2e_bootstrap_test.go`：原 9 个测试函数全部保留，`TestOpenE2EFreshRejectsInvalid` 仅增强断言/注释，新增 1 个 `TestE2EValidateOpenDataWhitelist`（10 项）。
  - `internal/server/e2e_init_guard_test.go`：原 4 个测试与 helper 全部保留，新增 2 个 F-02 测试（6 项）。
  - `cmd/workbench/main_test.go`：原 2 个测试保留并增强，新增 `TestServerLogURL`（3 项）。
  - `test_ai_local_stub.py`：原 7 项全部保留，其中 `test_control_token_configured` 按已确认 F-03 测试缺陷增强（原仅长度断言→文件读取一致性断言，仍验证“控制 token 已配置”同一意图），新增 3 项（10 项）；与 `TA-001` `L2-TEST-REMEDIATE` “已确认测试缺陷修复、保留原意图/语义”相符。
  - `test_harness_state_machine.py`（8 项）、`test_vite_guard_contract.py`（6 项）未修改（mtime 12-22）；合计 24 项，与 `DEL-024` T5 计数一致。
- **注释与断言一致性**：新增测试注释均说明验证行为/场景/预期/回归点；实现断言与证明范围一致。未发现恒真/空转断言（`TestE2EInitGuardOpenRejectsNonInitWritesBeforeAudit` 的 audit/rate_limit 断言经源码核对可真实捕获写入；`TestStubControlPlaneAuthTest` 真实 HTTP 403/200；`TestListenAddr` 精确字符串可直接捕获旧拼接；`TestE2EValidateOpenDataWhitelist` 正反例齐全）。
- **执行边界**：`DEL-024` 的 Go/Python/Harness PASS 与命令/日志摘要均为 Maintainer 执行记录；本 Reviewer 未运行任何测试，故不对其通过结果作独立背书；静态核对未发现与 `DEL-024` 描述矛盾之处（命令参数、测试计数、gofmt 文件清单、`go1.25.0`/`Python 3.11.13` 环境记录均不冲突）。

### 6.2 授权范围与排除项合规（`TA-001` / `DEL-022`）

- **允许文件**：本次实际改动（按 mtime 与内容核对）为 `cmd/workbench/main.go`、`cmd/workbench/main_test.go`、`internal/server/e2e_init_guard.go`、`internal/server/audit.go`、`internal/server/e2e_init_guard_test.go`、`internal/db/e2e_bootstrap.go`、`internal/db/e2e_bootstrap_test.go`、`frontend/tests/pet/stage10_1a/test_ai_local_stub.py`、`frontend/tests/pet/stage10_1a/e2e_harness.py`、`CHANGELOG.md`，全部在 `TA-001` `L2-PROD`/`L2-TEST`/`L2-TEST-REMEDIATE`/`L2-DOC` 列表内；治理产物（`DEL-021`～`DEL-024`、Manifest）在允许目录/范围内。
- **未触碰排除项**：`go.mod`/`go.sum`（mtime 11-13）、`internal/config/config.go` 与 `config_test.go`（12-22）、`internal/server/middleware.go`（11-27）、`internal/server/{server,routes,admin}.go`（12-21）、`internal/db/e2e_init_guard.go`/`_test.go`（12-22）、`internal/server/e2e_probe*.go`（12-21）、`internal/sqlitevec/vec.go`（12-21）、`DEL-010` V3（哈希仍 `3e28c268…`）、既有 `DEL-013`/`DEL-020`/`DEL-021`/`DEL-022` 原文（哈希与任务给定/Manifest 一致）、遗留 `docs/` 与 `frontend/src/pet2d/docs/`（无本轮修改，`git status` 仅显示 12-21/22 既有未跟踪遗留报告）。未见越权修改、测试删除/语义改变、文档迁移或 Commit/Push/部署。
- **F-01/F-02 历史基线辨别**：基线工作树本身含既有未提交 Stage 10.1A-2/10.1B 实现（`routes.go` 等的守卫中间件接入、`database/sql` 守卫生效等来自前序阶段，mtime 12-21/22）；本次 `TASK-005` 增量集中于上述 10 个文件的 2026-12-24 mtime 内容，与 `DEL-023` §1/§3 描述一致。

## 7. 文档与治理一致性核对

- **`DEL-023`**：§1 逐项修复描述与源码一致（F-02 守卫/审计、F-01 LOW-1/LOW-2、INFO-1/F-06、F-03、F-04、F-05、F-07）；§2 10 个文件行数/字节/SHA-256 与实测全部一致；§3 未修改文件清单经 mtime 核对一致；§4 验证摘要与 `DEL-024` 对应；§5 未处理项（`DEL-020` LOW-3/INFO-2、设计已披露偏差 11 项、BROKEN 退出码）与 `TA-001` 排除项一致。
- **`DEL-024`**：环境/基线、T1～T9 命令与结果、§3 覆盖说明与源码测试名/断言一致（T1 正则覆盖 `TestListenAddr*`/`TestServerLogURL`/`TestE2E*`/`TestOpenE2E*` 等；T4 覆盖全部 7 个修改 Go 文件；T5 计数 24 与静态计数一致）；§4 未覆盖项诚实申明。所有 PASS/退出码/日志/二进制大小均为 Maintainer 执行记录，**非本 Reviewer 独立验证**。
- **`CHANGELOG.md`**：顶部新增 F-01 与 TASK-005 整改条目（第 10–23 行），均为相对 HEAD 的 `+127/-0` 净新增，未修改既有条目；技术内容与实现一致（仅 INFO-1 的 `OPTIONS` 措辞歧义）。
- **Manifest（只读）**：摘要表第 37–41 行与详情第 525–645 行：`DEL-021`/`DEL-022`/`DEL-023`/`DEL-024` 状态 `VERIFIED`、路径一致、哈希锚点（第 679–682 行）与实测逐项一致；`DEL-025` 状态 `NOT_CREATED`、路径 `.project-execution/stages/2026-12-23_pet-e2e-governance/review-reports/STAGE10-1_IMPLEMENTATION_REVIEW_FINDINGS_REMEDIATION_V1.md` 与本报告目标一致（审查前文件不存在）。阶段摘要数量 `VERIFIED 19 / ACCEPTED 1 / ARCHIVED 4 / NOT_CREATED 1` 自洽；仅完整性验证时间未更新（INFO-5）。本 Reviewer 未修改 Manifest；本报告创建后的 `DEL-025` 登记/哈希/状态更新由 Maintainer 另行执行。

## 8. 总体结论与理由

**总体结论：`PASS`**（附 0 BLOCKER / 0 HIGH / 0 MEDIUM / 1 LOW / 5 INFO 非阻塞发现）。

理由：
1. **逐项整改闭合且正确**：`DEL-013` F-02 的 OPEN/INITIALIZING 非初始化请求前置 403 拒绝与审计隔离、允许集合覆盖 Harness Phase R/I 且无过宽放行/可被 GET/HEAD/OPTIONS 触发的业务表写路径；F-03 真实 HTTP 403/200 与 token 文件测试有效且无资源泄漏；F-04 文件头依赖说明准确且无语义改动；F-05 白名单复用语义等价并有正反例测试；F-07 错误码断言与源码一致且未弱化既有测试；`DEL-020` LOW-1/LOW-2 测试意图注释/子测试名/跳过条件/地址族断言均已落实；INFO-1/F-06 日志 URL 与位置调整正确，BROKEN 退出码语义符合设计。
2. **测试资产与范围合规**：未删除/合并/弱化既有测试，未改变既有测试意图/语义（仅按 F-03 授权修复已确认缺陷测试并增强断言）；实际改动严格位于 `TA-001` 允许文件与操作类别，未见触碰 `go.mod`/`go.sum`、`internal/config/config.go`、`DEL-010` V3、既有治理产物原文或遗留文档，未见 Commit/Push/部署。
3. **文档治理一致**：`DEL-023`/`DEL-024` 对文件哈希、覆盖与命令的描述与静态核对一致（执行结果为 Maintainer 记录）；`CHANGELOG` 条目准确；Manifest 中 `DEL-021`～`DEL-025` 状态/路径/哈希锚点符合要求。
4. **非阻塞残余**：LOW-1 并发重复 `POST /api/set-password` 竞争触发 latch 属既有实现/设计边界、E2E-only 且 fail-closed，未由本次整改引入且不在已批准设计边界变更范围内；INFO-1～INFO-5 为文档精确性、可观测性、测试覆盖深度、无前态快照与治理时间戳提示，均不推翻本次整改通过结论。

## 9. 强制声明

- 本审查为**静态只读核对**，**未执行任何测试、构建、格式检查、服务、Chrome/Vite/AI stub、HTTP 或数据库操作**。
- `DEL-024`（及 `DEL-023` §4）中的 `PASS`、命令输出与 Harness 结果均为 **Maintainer 自验证记录**，**不是本 Reviewer 的执行结果或独立验证**；本报告不对其通过结果作背书。
- 本报告（含 `PASS` 结论）**不构成用户验收、不批准整改、不构成设计边界变更、不构成基线冻结或任何 Commit/Push/部署授权**；LOW-1 与 INFO 项及设计已披露偏差的处置由用户决定。
- 本 Reviewer 仅新建本报告文件 `.project-execution/stages/2026-12-23_pet-e2e-governance/review-reports/STAGE10-1_IMPLEMENTATION_REVIEW_FINDINGS_REMEDIATION_V1.md`（唯一写操作），未修改任何业务代码、测试、配置、依赖、遗留文档或既有治理产物（含 Manifest、设计、审查、测试、决策记录）；未执行 Git 写操作；未读取或输出 `.env`、真实密钥或凭据值。

（报告结束。）
