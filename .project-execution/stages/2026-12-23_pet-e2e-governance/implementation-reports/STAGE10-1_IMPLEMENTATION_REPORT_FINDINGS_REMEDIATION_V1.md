# STAGE10-1 实施报告：已审查发现整改（TASK-005 R1）

> 文档类型：`IMPLEMENTATION_REPORT`
> 日期：2026-12-24
> Stage ID：`stage10-1`
> Task ID：`TASK-005`
> Deliverable ID：`DEL-023`（V1）
> 授权依据：`TA-001`（`DEL-022`，范围确认 `DEC-20261223-014`）
> 设计基准：`DEL-010` V3（用户批准 `DEC-20261223-013`）
> 执行者：Maintainer 兼任 Implementer（单实例会话；非独立实施/非独立审查）

## 1. 整改项与实现说明

| 编号 | 来源 | 实现说明 | 涉及文件 |
|---|---|---|---|
| F-02 | `DEL-013` LOW | 守卫中间件在 `OPEN`/`INITIALIZING` 状态仅放行 `OPTIONS`、非 `/api` 的 `GET`/`HEAD`、`/api/__e2e/*` 与 `/api/userinfo` 的只读请求，以及唯一初始化入口 `POST /api/set-password`；其余请求在审计/限流/业务 handler 前以 403 拒绝（`initialization guard rejects non-init request in state ...`）。审计中间件在守卫启用且未进入 `CLOSED` 前跳过全部审计写入，`/api/set-password` 路径始终跳过审计；避免初始化前写入 `audit_logs`/`rate_limits` 导致 Step A 空表校验失败并 latch `BROKEN` | `internal/server/e2e_init_guard.go`、`internal/server/audit.go` |
| F-02 测试 | `DEL-013` LOW | 新增 `TestE2EInitGuardOpenRejectsNonInitWritesBeforeAudit`：OPEN 下 `POST /api/login` 返回 403、`audit_logs`/`rate_limits` 无写入；只读探针 200、`GET /api/userinfo` 401 仍可用；随后合法 `set-password` 成功进入 CLOSED。新增 `TestE2EInitGuardInitializingRejectsNonInitWrites` 验证 INITIALIZING 同样拒绝且不写审计 | `internal/server/e2e_init_guard_test.go` |
| F-01 LOW-1/LOW-2 | `DEL-020` LOW | `TestListenAddr` 增加 `// TestXxx` 测试意图注释，子测试名改为描述行为（`empty_host_binds_all_interfaces`/`ipv4_loopback`/`ipv6_loopback_bracketed`）；`TestListenAddrIPv6LoopbackBind` 先校验 `listenAddr("::1", 0)` 可拆分且端口为数字，仅在 `EAFNOSUPPORT`/`EADDRNOTAVAIL`/`EPROTONOSUPPORT` 时跳过，并断言绑定主机为 IPv6 loopback（`To4()==nil`、`To16()!=nil`）与端口为正数 | `cmd/workbench/main_test.go` |
| F-01 INFO-1 / F-06 | `DEL-020` INFO / `DEL-013` INFO | 新增 `serverLogURL(host, port)` 生成启动日志 URL（空 host 回退 `localhost`，IPv4/IPv6 按 `net.JoinHostPort` 规则）；将 `server started` 日志移至监听前配置复核（`VerifyExplicitE2EFileUnchanged`）之后。`BROKEN` 退出码语义维持 `DEL-010` §6.4 设计声明不变 | `cmd/workbench/main.go`、`cmd/workbench/main_test.go` |
| F-03 | `DEL-013` LOW | `test_control_token_configured` 改为验证 `read_control_token` 读取文件与注入 token 一致；新增短文件 `SystemExit`、缺失文件 `FileNotFoundError` 测试；新增真实 HTTP 控制面测试：`/__stub/state` 与 `/__stub/scenario` 缺失/错误 `X-Stub-Control` 返回 403，正确 token 返回 200 | `frontend/tests/pet/stage10_1a/test_ai_local_stub.py` |
| F-04 | `DEL-013` LOW | 修正 Harness 文件头依赖说明：明确 Chrome CDP 登录路径复用既有第三方 `websockets`（缺失时显式抛 `unsupported_dependency`），其余仅使用 Python 标准库、不自动安装依赖 | `frontend/tests/pet/stage10_1a/e2e_harness.py` |
| F-05 | `DEL-013` INFO | `e2eValidateOpenData` 改为复用 `e2eIsMetaTable` 元数据白名单，与 `internal/db/e2e_init_guard.go` 单一定义保持一致；新增 `TestE2EValidateOpenDataWhitelist` 验证 fresh OPEN 通过、插入业务表 `orgs` 行后返回 `init_state_inconsistent` | `internal/db/e2e_bootstrap.go`、`internal/db/e2e_bootstrap_test.go` |
| F-07 | `DEL-013` INFO | `TestOpenE2EFreshRejectsInvalid` 为各拒绝分支增加错误码断言：`db_identity_mismatch`（dev/ino 与 0644 模式）、`e2e_existing_db_unsupported`（非空 DB）、`db_preflight_wrote`（预存 WAL）；补充测试意图注释。`::1` 监听测试由 `cmd/workbench/main_test.go` 覆盖 | `internal/db/e2e_bootstrap_test.go` |

未处理（`TA-001` 明确排除）：
- `DEL-020` LOW-3（需修改 `go.mod` 或历史报告 `DEL-016`）；
- `DEL-020` INFO-2（非 E2E `server.host` 校验，涉及 `internal/config/config.go` 与配置行为）；
- 设计已披露偏差 11 项（`DEL-010` §6，含 `e2e_harness.py:12` 过时状态表述与 `CHANGELOG.md:82` 已知边界矛盾）；
- F-06 中 `BROKEN` 后进程退出码 0 的设计声明行为未改变（仅改进启动日志 URL/顺序）。

## 2. 修改文件与当前哈希（相对 HEAD 工作树实测）

| 文件 | 行数 | 字节 | SHA-256 |
|---|---:|---:|---|
| `cmd/workbench/main.go` | 209 | 6833 | `36b02432767388964b88e598aec2fb56586648bb7875968494fe9c0c54e6001a` |
| `cmd/workbench/main_test.go` | 87 | 3367 | `cbb55f6b7ccdb7409d2720823057be33d8078afbfa0b0acec3b758fbef53de3e` |
| `internal/server/e2e_init_guard.go` | 172 | 5762 | `50ee21750fcf19b7c95a7e10a0535ef653e274170d9e6ec4abcf75d866863fe3` |
| `internal/server/audit.go` | 302 | 10337 | `51580ed3fe43721c66634c30f8891bd088ea3a0d59b49c56447f7e7e878a9025` |
| `internal/server/e2e_init_guard_test.go` | 276 | 10140 | `4733d3febe4847cf580b54cd6d637e1630ddab26e7bd254021938ecee1974c47` |
| `internal/db/e2e_bootstrap.go` | 914 | 31723 | `29d426c8f61eb03f5153366e12342b233c54464275ecaee98776de69f0017af4` |
| `internal/db/e2e_bootstrap_test.go` | 391 | 12051 | `11308a329da6ac2e04685aef97812543e7b1dc620214a7838a69098c5059c0bf` |
| `frontend/tests/pet/stage10_1a/test_ai_local_stub.py` | 173 | 7640 | `778a0666416e0ea9fd0e53629baa978857f094dc0e934abbbca3d31e475507d5` |
| `frontend/tests/pet/stage10_1a/e2e_harness.py` | 3076 | 128004 | `1b703de1b935f9f12a5012d58ee580a19457b89b521608037873278e10525f3c` |
| `CHANGELOG.md` | 5953 | 1063893 | `218b1e65ee9fc16548d3f5db05c8a51e38b25ab67350097ea5091cccfb60275b` |

## 3. 授权范围核对

- 所有修改文件均在 `TA-001` 明确列出的 `L2-PROD`/`L2-TEST`/`L2-TEST-REMEDIATE`/`L2-DOC` 范围内；验证命令在 `L2-TEST-EXEC` 范围内。
- 未修改：`go.mod`/`go.sum`、`internal/config/config.go` 与配置行为、`DEL-010` V3 及既有治理产物原文、遗留 `docs/` 与 `frontend/src/pet2d/docs/`、`internal/server/{admin.go,routes.go,server.go,middleware.go}`、`internal/db/e2e_init_guard.go`；未删除/合并任何测试，未改变既有测试意图/语义（仅补充断言、测试意图注释及针对已确认缺陷的测试修复）。
- 未执行：用户验收、基线冻结、Git Commit、Git Push、部署；`TA-001` 范围内独立审查尚未完成。
- 本次实现为 Maintainer 自实施，非独立实施；独立验证由 `DEL-024` 记录，独立审查须另行由独立 Reviewer 执行。

## 4. 验证摘要（详见 `DEL-024`）

- `go test -tags sqlite_fts5 ./... -count=1`：PASS（11 个包 `ok`，退出码 0）
- 定向 Go 测试（`cmd/workbench`、`internal/db`、`internal/server` 相关用例）：PASS（退出码 0）
- `go build -tags sqlite_fts5 -o /tmp/wb-task005-verify ./cmd/workbench/`：PASS（退出码 0）
- `gofmt -l <修改的 Go 文件>`：无输出（已格式化）
- `python3 -m unittest test_ai_local_stub.py test_harness_state_machine.py test_vite_guard_contract.py -v`：24 tests OK（退出码 0）
- Harness：Mode B off 13/13 PASS、Mode B local-stub 14/14 PASS、Mode A off 17/17 PASS、Mode A local-stub 18/18 PASS，全部 `success=True`、`cleanupStatus=CLEAN`、`state=DESTROYED`
- `CHANGELOG.md` `[Unreleased] / Fixed` 已补充本次整改条目

## 5. 未覆盖与遗留

- 独立复审/实施审查：`NOT COMPLETED`（待独立 Reviewer 按 `TA-001` 执行）
- 设计已披露偏差 11 项、`DEL-020` LOW-3/INFO-2：`NOT COVERED`（`TA-001` 排除，待用户决定）
- Harness 故障注入场景（`vite-config`、`runtime-abort`、超时注入、`--ai-mode real` 拒绝）本轮未复跑；`DEL-005` 已记录且本次未改 Vite 守卫/清理/取消状态机逻辑，仅修正文件头注释与 E2E 服务端守卫行为，正常/本地桩流程已覆盖。
- 用户验收、基线冻结、Commit/Push/部署：`NOT AUTHORIZED`
