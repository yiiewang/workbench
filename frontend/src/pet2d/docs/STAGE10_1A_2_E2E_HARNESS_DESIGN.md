# 阶段 10.1A-2：真实后端 E2E Harness 设计报告

> 文档类型：只读调查与设计报告（仅修改本文件，不实施 Harness）。
> 日期：2026-12-18（初稿 2026-12-17）。
> 项目路径：`/data/workspace/tmp/workbench`。
> 依据：`frontend/src/pet2d/docs/STAGE10_1A_1_TEST_INFRASTRUCTURE_INVESTIGATION.md`、`frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW.md`、`frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW_R2.md`、`frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW_R3.md`、`frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW_R4.md`、`frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW_R5.md`、`frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW_R6.md`、`frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW_R7.md`，并复核当前源码。
> 修订记录：2026-12-17 按独立审查报告 B-01～B-06 修订（只读探针、初始化分离、runId/HOME/路径、Mode A/B、CI、闭环表）；同日按 R2 审查进一步修订（第三版）；同日按 R3 审查进行第四轮定点修订；同日按 R4 审查进行第五轮定点修订（R5，详见历史）；**2026-12-18 按 R5 独立审查报告进行第六轮定点修订（R6）**：按 `mattn/go-sqlite3 v1.14.53` 源码重设计 OpenVerified（`file:` URI `mode=rw` + `_query_only=1` + `_txlock=immediate`，禁止普通路径 DSN/`_journal_mode` DSN；设计缺失路径无创建/预检零写入验证及 `UNSUPPORTED` 边界）；取消 DB watchdog fd，改用边车锁 `e2e-open.lock` + pinned 唯一 `*sql.Conn` + 开库前后 `/proc/self/fd` 差集唯一 main DB fd 归属；新增 WAL/SHM 精确身份/权限/生命周期；重设启动顺序（文件/目录 dirfd→SQLite 只读预检→只读分类→仅 fresh 单事务 migration/bootstrap→状态验证→服务注册→仅 CLOSED `markInterruptedRuns`→最后 HTTP listener），禁止 `db.Open` 在状态判定前迁移/业务恢复；补齐 CLOSED 初始管理员/组织/成员不变量与 Tx 查询、DBTX 完整声明、Chrome CDP 多进程允许规则/环境边界、Vite 运行时守卫/watcher 活性/权威路由覆盖、PGID 逐成员验证与 `CLEANUP_FAILED` 报告语义；同步 R5-H01～H03、R5-M01～M08、R5-L01～L03、AC-01～AC-30、§0/§3/§4/§5/§7/§9/§10/§11/§12/§13/§14 与全部相关 Mermaid。
> R7 修订记录（2026-12-18，按 R6 独立审查报告）：修复全库 pinned 连接与业务 DB 访问模型冲突（采用 singleOpenConnector + S2-S5 启动期 pinned 连接，S5 后归还 `MaxOpenConns(1)` 单开池）；改为 guard 专用 fresh bootstrap 执行器（直接执行 embed SQL 的单事务、单独保存 schema_sha256，不调用会自行建表/提交的 `golang-migrate`）；修正 Step B 校验顺序与 CHECK 约束；补充 Vite 自身 esbuild/Worker 允许清单；修正 S2 WAL/SHM 预检、fd→连接归属、运行期管理员不变量守卫、`server.New` 拆分与 route-probe 契约；同步 R6-H01～H03、R6-M01～M06、R6-L01～L03、AC-01～AC-30、§0/§3/§4/§5/§7/§9/§10/§11/§12/§13/§14 与 Mermaid。
> R8 修订记录（2026-12-18，按 R7 独立审查报告）：补齐 SQLite 连接级 PRAGMA 生命周期（S4 写前 `PRAGMA query_only=0` 读回 0、migration 前 `PRAGMA foreign_keys=OFF`、提交后 `PRAGMA foreign_keys=ON` 并 `foreign_key_check`、S5.5 复位后归还单开池）；把 `schema_sha256` 纳入元数据白名单并修正 `BootstrapFresh` 不重复写 roles；补 `sqlitevec.Auto()` 首个 Open 前调用一次/返回值检查；把 `EnsureVecIndex`/`EnsureFTS` 移入仅 CLOSED 后的 `RunStartupRecovery`；更新 §5.1.3 验收 16-20、Mermaid、§14 与 §16.7 闭环表。
> R9 修订记录（2026-12-18，按 R8 独立审查报告 R8-L01/R8-L02）：按 §5.1.2.8 新增 `schema_sha256` 字节级拼接规范与确定性测试向量（31 个文件名顺序、无分隔符、原样字节、注释/末尾换行保留、期望十六进制摘要及反例）；同步 §5.1.3 18、§16.1 与 §16.8；按 §14 固化 R8 交付实测 1560 行 / 363817 字节 / SHA-256 `1e69d23b56bca6a4f71a40e872aebc27aa6b2b311cd0f2e8a889e563cb4c9034`，并明确 R9 修订后哈希仍以交付复核为准、不内嵌自引用 SHA。
> 约束遵守：本次（第九轮设计修订）仅修改本文件；未修改 R1～R8 审查报告或任何其他文件；未修改任何源码、测试、配置、依赖或 CI 文件；未新增 Harness 脚本/测试用例；未启动/停止服务；未访问或修改数据库；未运行测试；未安装依赖；未执行 Git add/commit/push；未部署；未开始 10.1A-3。
> 标记约定：`PASS` = 当前源码/环境已证明的能力或设计目标已明确覆盖；`FAIL` = 当前源码缺失/不满足，或设计存在明确缺口；`UNKNOWN` = 未实现/未执行/无法由当前源码证明；`UNKNOWN（IMPLEMENTATION PREREQUISITE）` = 本设计依赖、但当前源码尚不存在、必须在实施前新增并验收的最小能力。依据类型区分 `源码事实` / `实际执行` / `设计决策` / `实施假设`。

---

## 0. 设计结论摘要

### 0.1 核心决策（修订版）

1. **不新增浏览器测试框架**：继续复用现有 **Chrome CDP + Python `websockets` + `run_pet_tests.py`**；不引入 Playwright/Selenium 或其他浏览器自动化框架。
2. **两种模式（边界明确）**：
   - **Mode A（主模式，复用现有 UI 测试）**：
     - 请求路径固定为 **Browser → Vite dev (`127.0.0.1:<vitePort>`) → `/api` proxy → Go 后端 (`127.0.0.1:<backendPort>`)**。
     - Vite 提供真实前端源码与 DEV 调试钩子；`VITE_API_TARGET` 仅内部设置为本次后端。
     - **Go 二进制仍通过 `//go:embed frontend/dist` 编译**（`embed.go:10`），所以 Mode A 也必须先构建 `frontend/dist` 再 `go build`；不能声称 Mode A 无需构建 dist。
     - 使用真实登录态、真实 Go `/api`；禁止 `test-token`、假用户与 `Page.addScriptToEvaluateOnNewDocument` fetch mock。
   - **Mode B（嵌入式同源 smoke）**：
     - 请求路径为 **Browser → Go 后端同源 (`127.0.0.1:<backendPort>`) 提供 embed `frontend/dist` 静态资源与 `/api`**；**不启动 Vite**。
     - 仅做少量生产构建 smoke（真实登录、embed 静态资源、同源真实 API、桌宠渲染/关闭、Console 无错误、无 DEV 调试钩子）；不重复 Mode A 的完整 UI 测试。
3. **实例归属（B-01/R2-01 修订，替代原 `setupToken` 归属证明；详见 §4.3、§4.6、§4.7、§4.8）**：
   - **Phase R 仅 HTTP 探测只读**：Harness 在 Phase R 只发送 `GET`；禁止调用 `/api/set-password` 或任何写/初始化 API。后端启动自身写入不属于 HTTP 探测，且严格受 §5.1.2.6 启动顺序约束：只有 Harness-created 空 DB 身份/只读分类通过后的 fresh bootstrap 单事务 migration 可写 schema/OPEN；既有 DB 只读验证（仅 INITIALIZING/CLOSED 不完整按规则条件写 BROKEN）；`markInterruptedRuns` 仅在验证有效 CLOSED 后执行；迁移/业务恢复失败不得启动 listener/identity/secret。
   - **信任边界（必须明确）**：Harness 仅保证在**受信任的本机测试环境**（单用户/临时 CI VM，无同权限恶意进程）中防止误连、端口竞争和非恶意实例混淆；**不提供抵御恶意同 UID 本地进程或 root/管理员权限进程的安全隔离**。本文不声称 nonce、PID 自报字段、配置哈希或仅 `/proc` 检查可以抵御恶意同权限进程/root。
   - **独立 socket↔PID 归属验证（R2-01/R3-H01 核心）**：在身份探针之前/同时，必须用 Linux OS 信息独立验证监听 `127.0.0.1:<port>` 的 socket 实际属于本次目标 PID：
     - `/proc/net/tcp`（及 `/proc/net/tcp6` 检查）中 `st=0A`（LISTEN）、`local_address=0100007F:<hexPort>` 的唯一 LISTEN 项 → 取 `inode`；同一端口任何其他 LISTEN 条目（含 IPv6/其他地址/多 inode）均 fail closed；
     - **在已证明完整的隔离环境内扫描当前同一 PID namespace/network namespace 的全部可见 PID 的 `/proc/<pid>/fd/*`**：精确识别 `socket:[<inode>]` 的全部持有者；**当前可验证隔离环境内的允许集合仅包含目标 PID**（目标 PID 自身多 fd/dup 允许，但其他 PID 持有同一监听 inode 一律 fail closed `socket_ownership_shared`）；fork/dup/FD 继承/多进程共享监听 FD 均必须被检出；不得将可见 PID 集合表述为系统全部进程，其他 PID namespace/hidepid/不可见进程无法证明时按 `UNSUPPORTED/UNKNOWN` fail closed；
     - `/proc/<pid>/stat` starttime（按 Linux `proc_pid_stat(5)` 整体第 22 字段/comm 后 index 19，不再使用“`)` 后第 22 字段”的歧义表述）与记录一致；`/proc/<pid>/cmdline`、`/proc/<pid>/cwd`、`/proc/<pid>/environ`（`WB_E2E_RUN_ID`/`WB_E2E_ROLE`）与记录一致；
     - Vite、Go、AI stub、Chrome CDP 监听端口分别按同样方式验证（不能相互替代/不得宽泛放行非目标 PID）；Mode A 还必须验证 Vite 监听归 Vite PID、Vite **冻结配置**（含递归本地依赖/代理配置/环境清单）摘要未变、代理路由/实例 token 与直连 Go identity 一致；Mode B 验证 Go 监听归属及浏览器实际访问地址为 `http://127.0.0.1:<backendPort>`。
     - PID namespace 一致性以 `/proc/self/ns/net` 与 `/proc/<pid>/ns/net`（以及 PID namespace）标识比对；`/proc` 进程枚举或 FD 检查权限不足/信息不完整/读取失败/无法排除其他持有者/输出格式解析失败/存在多监听者 → **fail closed**（`socket_ownership_unverifiable`/`socket_ownership_ambiguous`/`socket_ownership_shared`，中止），绝不降级为只信任 HTTP 自报字段或只检查目标 PID。平台基线为 Linux `/proc`；macOS/Windows 适配列为 UNKNOWN/需平台原生接口，缺失时 fail closed（详见 §4.7）。
   - **只读身份探针** `GET /api/__e2e/identity`（`IMPLEMENTATION PREREQUISITE`，详见 §4.3.1/§5.1）：配置开启（`server.e2e.enabled: true`）且仅 loopback；**必须携带 `X-E2E-Nonce` 请求头**（仅循环回环直连/经 Vite 代理转发；缺失/错误返回 404/403，不返回 token/密码/setupToken/nonce）；响应不包含 nonce；**`BROKEN` 终止失败状态不提供 HTTP/identity**（启动 fail closed）。响应字段（运行时计算，非静态写死）：
     - `identityProtocolVersion`（要求 `2`）、`initGuardProtocolVersion`（要求 `1`）、`initGuardEnabled`（必须 `true`）、`initEndpointState`（启用 guard 的端点仅暴露 `OPEN|INITIALIZING|CLOSED`；`DISABLED` 仅 guard 未启用且不注册端点；`BROKEN` 不提供 HTTP/identity）、`initStatePersisted`（必须为实际持久化状态的布尔证明）；
     - `runId`（非秘密关联 ID；允许出现在临时 config、子进程环境 `WB_E2E_RUN_ID`、pids.json、artifactsRoot 名称与摘要中）；
     - `pid`、`listenAddress`、`configSha256`、`dbPathHash`、`startedAt`。
     - 字段由目标服务返回；Harness 侧独立复算 `configSha256`/`dbPathHash`、用 OS 校验进程/监听归属；**自报字段不单独构成证明**。`listenAddress`/`pid` 必须与 OS listener/PID 验证交叉成立。
   - **nonce 正确职责**：由 Harness 用密码学安全随机数（建议 `secrets.token_hex(32)`）生成；**每次 run、每次实例启动/重启/端口重试都重新生成**并重写临时 config（Harness 控制的重启/重试下旧 nonce 不再使用；非受控进程以旧 config 重启时服务端仍可能接受旧 nonce，必须由 IdentityGuard 检测 PID/starttime/socket/identity 变化后立即 fail closed/销毁实例，见 §3.3/§4.8）；仅作为**实例请求绑定与新鲜度校验**（`X-E2E-Nonce` 请求头），**不作为独立进程认证或 socket 归属证明**；不写入普通环境变量、命令行、pids.json、日志、artifacts、浏览器内容；不在响应中回显。临时 config 0600/pids 0600/runRoot 0700 对**同一 UID 进程可读**，非安全秘密；仅通过回环 HTTP 请求头发送；服务器不记录请求头。
   - **不得**把普通 TCP 成功、`GET /` 200、`/api/userinfo` 401、任意 API 状态码、或仅自报 `pid/listenAddress/configSha256` 单独作为归属证明；TCP/`GET /`/`401` 只能在 socket↔PID+身份探针全部通过后作为服务级就绪检查。
   - **“服务就绪”与“允许初始化”分离为两个阶段**：Phase R 只读就绪全部通过 → Phase I 再次只读核验身份+初始化能力/状态后才允许单发初始化（详见 §4.3/§5.1）。
   - **运行期身份守卫（Harness-only，不新增 PetRuntime/PetLayer 模块）**：子进程退出事件监控（统一 watcher：pidfd/阻塞 wait/SIGCHLD，无高频轮询；不可用时标 UNKNOWN/不得以阶段检查冒充即时事件）+ 关键阶段/每次写请求前后 进程存活/PID/starttime/runId/角色/所有 socket 持有者/namespace/identity/配置摘要/origin/DB fd 精确集合重验；**Mode A 必须建立覆盖依赖清单父目录与冻结配置文件的可靠事件 watcher（含独立低频率看门狗心跳/事件处理截止；不可用/失效/溢出/事件丢失则 preflight fail closed 或运行期 abort，不得用“关键阶段+写前校验”fallback 冒充 watcher，也不得让此类 fallback 通过 AC-28）**；Vite 以冻结配置 + 运行时守卫启动（拒绝/阻断动态 import、运行时惰性配置读取、请求期插件副作用、额外 `/api` 路由/目标替换；无法证明则 Mode A UNSUPPORTED/fail closed；不得高频轮询/rAF）；服务重启、端口变化、PID 变化、代理目标/配置变化、持有者集合变化、身份不匹配立即置 abort 并**取消阻塞请求/关闭连接/中止后续测试**（详见 §4.8）；禁止复用旧端口/旧身份继续。
4. **最小前置能力（`UNKNOWN（IMPLEMENTATION PREREQUISITE）`，当前源码均不存在；未完成不得进入 E2E 初始化/浏览器验收）**：
   - `server.host` loopback 绑定（默认空兼容），E2E 临时配置 `host: 127.0.0.1`；
   - `server.e2e` 配置 + 测试专用只读 `GET /api/__e2e/identity`：`X-E2E-Nonce` 请求头校验、响应不回显 nonce、`identityProtocolVersion:2`、`initGuardProtocolVersion:1`、`initGuardEnabled/initEndpointState/initStatePersisted` 等运行时字段；生产默认关闭/不注册；启用时 `host` 非 loopback 即启动失败；**`BROKEN` 不暴露 HTTP/identity**；
   - **测试守卫式初始化（R4/R5/R6 强制 fail closed）**：`/api/set-password` 在 E2E 初始化守卫启用时实现持久化状态机 `DISABLED→OPEN→INITIALIZING→CLOSED` + 终止失败态 `BROKEN`；**Harness 在本轮新 runRoot 中以 dirfd + `O_CREAT`/`O_EXCL`/`O_NOFOLLOW` 创建空 `data/test.db` 并记录 DB 与 `data/` 的 `(dev, ino)`**；Go 以 `openat2`/逐级 dirfd 验证父目录/文件身份，HTTP/API/identity/secret 前在 S2-S5 启动验证窗口内用唯一 SQLite 连接通过 `file:` URI `mode=rw&_query_only=1&_txlock=immediate` 做无写入只读预检（禁止普通路径 DSN/`_journal_mode`；无 DB watchdog fd，边车锁独立）；仅 Harness 创建且身份匹配、只读空库分类通过的 fresh DB 才可在**单个事务**内执行 schema migration 并持久化 `OPEN/fresh_bootstrap=1/db_dev/db_ino`；**既有 DB/旧库/状态缺失/损坏/迁移版本不符不得先迁移后判断，只读 fail closed；禁止 `INITIALIZING→CLOSED` 自动恢复，残留 INITIALIZING/部分数据/CLOSED 数据不完整一律 `BROKEN` fail-closed**；**CLOSED 初始管理员/初始组织/成员关系/状态表 schema/单行/重复/表缺失/未知版本严格校验**；启动期 pinned `*sql.Conn` 上的 SQLite `BEGIN IMMEDIATE` + 条件状态转换 + **事务感知 DB API/唯一事务所有者**（S5 后该连接归还 `MaxOpenConns(1)` 单开池；普通业务代码继续经 `*sql.DB` 访问同一物理连接，不再永久持有 `*sql.Conn`）；**守卫启用时 `/api/set-password` 全部路径（含 `server.go:347-375` 空密码激活）统一门禁，初始化只创建全新管理员/初始组织（不激活已有用户）**；**`db.Open`/`markInterruptedRuns` 不得在状态验证前执行，业务恢复只对有效 CLOSED 且在所有 fail-closed 判定之后、HTTP listener 之前运行**；当前源码不具备这些能力（setupToken 仅配置非空时校验、无一次性/限时/限流、check-then-act 非原子、`EnsureOrg`/`UpsertUserWithEmail`/`CreateUser` 使用独立 `d.conn`、成功/重启后无 CLOSED 持久化、`db.Open` 内直接 migrate+markInterruptedRuns；见 §1、§5.1）。当前实现仅作为源码事实记录，不得描述为已具备；在完成最小服务端实现并通过驱动语义/无创建/只读预检/fd 归属/WAL/SHM/迁移启动顺序/CLOSED 完整性/并发/多进程/重启/提交未知验收前，**禁止进入实际 E2E 初始化流程**；
   - **R8 连接状态与启动副作用前置（`UNKNOWN（IMPLEMENTATION PREREQUISITE）`）**：`OpenVerified` 使用 `file:` URI + `_query_only=1` 建立唯一物理连接后，S2/S3 只读预检读回 `PRAGMA query_only=1`；S4 任何授权写分支先 `PRAGMA query_only=0` 并读回 0，FRESH bootstrap 在 `BEGIN IMMEDIATE` 前 `PRAGMA foreign_keys=OFF`，提交后同一 pinned conn 执行 `PRAGMA foreign_keys=ON` 并读回 1、`PRAGMA foreign_key_check` 无违反；S5.5 归还 pinned conn 前读回 `query_only=0`/`foreign_keys=1`/`journal_mode=wal`；首个 `SQLiteDriver.Open` 前 `sqlitevec.Auto()` 只调用一次并检查 `sqlite3_auto_extension` 返回值（失败 `sqlite_open_unsupported`）；`EnsureVecIndex`/`EnsureFTS` 只允许有效 CLOSED 后的 `RunStartupRecovery` 调用，`NewAssembleOnly`/OPEN 不调用。
   - **强制预检字段校验**：Harness 预检必须校验临时 config 中 `server.host=="127.0.0.1"`、`server.e2e.enabled==true`、`server.e2e.run_id`/`instance_nonce` 非空、`expected_db_dev`/`expected_db_ino` 与 Harness 创建的 DB 文件身份一致、`database.path` 为 runRoot 内规范绝对路径、所有路径位于 runRoot 等；记录 config 原始字节 SHA-256 且服务端必须用同一份字节解析/加载；**guard 启用路径禁止 `config.Load` 回退/相对路径/未验证路径**；`HOME` 隔离；`configSha256` 探针兜底；
   - **可选最小加固**：`main` 在显式 `-config` 路径缺失/不可读时 fail-fast（作为建议加固；但 **E2E guard 启用时配置文件必须显式存在且可读，依赖 `config.Load` 回退/DefaultConfig 的启动直接拒绝**，不得以“可选”规避 E2E 路径绑定）。
5. **临时环境与路径隔离（B-02 修订）**：
   - 每次运行独占 `runRoot`（默认 `$TMPDIR/wb-e2e-<runId>`，权限 0700）：包含临时 config(0600)、`data/test.db` 及 WAL/SHM、`static/`、`logs/backend.stdout.log`、`logs/preview.log`、`profiles/`、`home-*`、`bin/`、`ai-stub.py`、`pids.json`、`artifacts/`；具体表见 §3.1。
   - 为**所有**子进程设置 `WB_E2E_RUN_ID=<runId>` 归属标记，并隔离 `HOME`/`XDG_*` 到 `runRoot/home-<role>`；Go 后端 `cwd=runRoot`，Vite `cwd=<repo>/frontend`，AI stub/Chrome `cwd=runRoot`；启动参数/环境/配置路径逐项见 §4.1。
   - 修正日志文件名：源码 `cmd/workbench/main.go:92` 实际使用 `logging.dir/preview.log`，**不是 `access.log`**；本报告及图示/产物采集均改为 `preview.log`。
   - 绝不读取/写入仓库 `data/workbench.db`、`logs/`、`preview/`、`.env`；不使用固定业务端口（8001/8080/18099/4000/9500-9533 等）。
6. **初始化与真实认证（B-04/R2-02/R4/R5 修订，详见 §5）**：
   - 初始化单独成阶段，不能复用 readiness；只能对已通过 Phase R（DB 文件身份+socket 归属+身份+能力门控）的本次临时 DB 执行；只发**一次** `POST /api/set-password`，直连后端（不经 Vite），不在超时/连接异常/结果不明确时自动重试；异常/歧义/`OUTCOME_UNKNOWN` 即失败清理并销毁整个 runRoot，换新实例继续（如需要）；**不得复用不确定状态数据库/runRoot**。
   - **Harness 创建 DB + 服务端身份绑定（`IMPLEMENTATION PREREQUISITE`，当前源码不存在；R6-01/02）**：Harness 在全新不可复用 runRoot（0700）内以 dirfd + `openat`/`O_CREAT`/`O_EXCL`/`O_NOFOLLOW` 创建空 `data/test.db`（0600，父目录 0700），记录 `(st_dev, st_ino)` 与 `data/` 目录 `(st_dev, st_ino)` 并写入临时 config `server.e2e.expected_db_dev/expected_db_ino/expected_db_dir_dev/expected_db_dir_ino`；确认 `test.db-wal`/`test.db-shm`/`test.db-journal` 不存在；Go 以 `openat2`/逐级 dirfd 校验显式/规范绝对路径、父目录与文件身份（非 symlink/硬链接/nlink=1/UID/0600；fresh 候选 size=0，既有合法 OPEN/CLOSED 允许非零但只读验证），随后关闭探测 fd（无 DB watchdog fd），仅持有独立边车锁 `data/e2e-open.lock`。SQLite 仅用 `file:` URI `mode=rw&_query_only=1&_txlock=immediate&_busy_timeout=5000`（无 `_journal_mode`；普通路径 DSN 禁止），在启动窗口获取唯一 `*sql.Conn` 做只读预检（该 conn 在 S5 后归还单开池，不永久持有）；开库前后 `/proc/self/fd` 差集必须恰好 1 个 main DB fd 且与 Harness 记录 dev/ino/路径/`PRAGMA database_list` 一致；Harness 独立以 `/proc/<goPid>/fd` 精确集合复核（main 恰好 1、WAL/SHM 精确、边车锁 inode 不同、无其他 DB 类 fd；禁止“至少一个 fd”）。WAL/SHM 仅由身份验证授权后的同一 SQLite 物理连接创建/绑定（0600/nlink=1/UID/同 data 目录/dev+ino/fd 精确记录）；身份失败/平台或驱动无创建语义不满足 → 不启动 HTTP/identity/可写 API/初始化。`fresh_bootstrap=1` 只能由 fresh 单事务 bootstrap/migration 写入，不能从普通配置/旧数据库继承。
   - **服务端初始化守卫（`IMPLEMENTATION PREREQUISITE`，当前源码不存在；R5-02/03/R6-03）**：状态机 `DISABLED → OPEN → INITIALIZING → CLOSED` + 终止失败态 `BROKEN`；**只有管理员、初始组织、初始成员关系、状态记录、schema 版本与 DB 身份全部通过 `ValidateClosedInitTx`/只读分类才提供 `CLOSED` identity**；初始化残留/部分数据/状态不一致在重启时一律转 `BROKEN` 并启动 fail closed（不提供 HTTP/identity/不开放初始化），绝不 `INITIALIZING→CLOSED` 自动推断；`CLOSED` 持久化重启保持；状态表 schema 严格单行/唯一/初始 ID 检查约束，缺失/重复/未知版本/损坏/读取失败/迁移版本不符/旧库缺状态 fail closed，**禁止先在旧库/损坏库上迁移再判断**；guard 启用旧库无可信状态 fail closed，不自动 OPEN；`db.Open` 不得用于 guard 启用启动，`markInterruptedRuns` 拆出且仅对有效 CLOSED 在 fail-closed 判定之后、HTTP listener 之前执行。守卫启用时 `/api/set-password` 所有分支（含 `server.go:347-375` 空密码激活分支）统一 handler 前门禁，非 OPEN 一律拒绝；Open 初始化**只创建**全新管理员/初始组织，不激活/更新已有用户。
   - **事务与并发（R5-03/R6-M04）**：S2-S5 启动期 pinned `*sql.Conn` 上的 `BeginTx`（`_txlock=immediate` 映射 `BEGIN IMMEDIATE`）是唯一初始化事务 API（S5 后归还 `MaxOpenConns(1)` 单开池；普通业务访问继续经 `*sql.DB`，不永久持有 `*sql.Conn`）；Step A 在唯一所有者事务内读取/校验 `OPEN`、条件更新 `WHERE state='OPEN'` + `RowsAffected==1` 提交；Step B 在**单个 `BEGIN IMMEDIATE` 事务**内通过完整 `DBTX` API（含 `FindUserByEmailTx`/`HasAnyUserTx`/`EmailTakenTx`/`FindUserIDByNameTx`/`EnsureOrgTx`/`FindOrgIDTx`/`CreateUserTx`/`EnsureUserOrgTx`/`SeedUserOrgFeaturesTx`/`InitDataCountsTx`/`CountBusinessRowsTx`/`ValidateClosedInitTx`/`GetClosedInitSummaryTx`；禁止 `d.conn`/内部 commit/旧非事务函数/第二连接）完成检查 INITIALIZING/数据约束、创建全新管理员、创建初始组织、写入 `initial_org_id`/`initial_admin_user_id` 与 `CLOSED` 并提交；任何失败/行数≠1/DB 错误/提交结果未知 → 不返回成功、回滚（若可）/runtime 进入 BROKEN/关闭正常服务、Harness 销毁 runRoot；不依赖进程内 mutex 跨进程、不把 `MaxOpenConns(1)` 当事务/跨进程锁；Step B 中不得调用需要另连接的方法。
   - Harness Phase I 进入前必须从 identity 运行时响应验证：`identityProtocolVersion==2`、`initGuardProtocolVersion==1`、`initGuardEnabled===true`、`initEndpointState==="OPEN"`、`initStatePersisted===true`、DB 文件/目录/连接 fd/WAL/SHM 精确身份通过、配置身份/socket 全部持有者/namespace 归属通过、DB 路径属于本次 runRoot、Mode A 代理配置/路由/实例身份与直连 identity 一致；任一不满足禁止 POST。初始化请求前/后执行 IdentityGuard/取消 epoch；成功后再次只读 identity 核验 `CLOSED` 且持久化、身份/PID/socket/配置/DB fd/WAL/SHM 未变，并用真实 `/api/userinfo` 验证初始管理员/组织/角色（管理员/组织完整性由服务端 `ValidateClosedInitTx` 保证；Harness 不读 DB、不依赖 identity 不存在的字段）；随后标记 `INIT_CLOSED`，清除 setupToken 内存，永不再调用 `/api/set-password`。
   - `setupToken` 使用密码学随机（`secrets.token_hex(32)`，64 hex），只存内存+临时 config 0600；仅发送一次；**不假设其一次性/限时/并发安全**；不写入日志/artifacts/浏览器；同 UID 可读 config 属于信任边界声明范围。
   - 真实登录 `/api/login` 获取服务端签发真实 token；禁止 `test-token`/假用户；禁止 fetch mock；测试数据仅存临时 DB 并随 runRoot 删除。
7. **AI 与外部副作用边界（保持并强化）**：
   - 默认 `AI_MODE=off`：临时配置无可用 chat gateway，`/api/pet/think` 返回 503/50301，源码层面不发起上游请求（`aipet.go:196-200`）；前端回退本地规则。
   - 可选 `AI_MODE=local-stub`：仅 loopback stub，Harness preflight 必须显式解析并断言有效 gateway `base_url` 精确为 `http://127.0.0.1:<stubPort>/...`，stub 仅绑定 `127.0.0.1` 且由本次 Harness 启动/归属验证；只替代外部 LLM。
   - 禁止 `AI_MODE=real`；拒绝/清洗真实 AI、SMTP 等变量；临时配置关闭 schedule/email/MCP/code/embedding；不加载仓库 `config.yaml`/`.env`。
8. **进程清理与边界（B-02/R6-M07 修订）**：
   - 所有子进程 `start_new_session=True`，注入 `WB_E2E_RUN_ID` 与 `WB_E2E_ROLE`，记录 PID/PGID/starttime/角色/端口/配置路径/exe/cmdlineHash/runId 到 `pids.json`(0600)；`finally` + `EXIT/INT/TERM` trap；清理按**逐 PID/逐成员严格验证**（不凭 leader 宽杀 PGID；优先 `pidfd_send_signal`）→ 已验证 PID `SIGTERM` → 等待 → 重新验证后 `SIGKILL` → `wait` 回收 → 残留检查；清理失败/未验证成员/残留 → `CLEANUP_FAILED`（保留现场/不报告安全终止）。
   - 任何终止/残留处理必须通过**多重归属校验**：已记录 PID + `/proc/<pid>/stat` starttime + `WB_E2E_RUN_ID` + `WB_E2E_ROLE` + 命令行/exe/配置路径/UID/namespace/角色匹配（Chrome helper 属允许树规则）；任一项不匹配/不可读**不得 kill**，只报告为 suspect/unverified。禁止 `pkill workbench/vite/chrome`、禁止按端口杀进程。
   - 如实声明能力边界：PGID/逐成员清理不能保证覆盖脱离会话/daemonize 的孙进程；Harness 被 SIGKILL、CI 强杀、机器异常退出时不能保证自动清理；这些场景依赖临时 CI VM 销毁或人工按 §4.5 的只读核验流程处理，状态 `UNKNOWN`（见 §4.4/§4.5）；清理失败进入 `CLEANUP_FAILED` 不报告安全终止。
9. **失败诊断与清理（B-06 修订）**：
   - 失败时先采集（截图/Console/异常/脱敏请求失败）→ 停止并回收全部已归属进程 → 脱敏复制到 `artifactsRoot/<runId>` → 删除 `runRoot`；成功时停止进程/校验残留/删除 `runRoot`，不保留诊断产物。
   - 失败产物包含后端 stdout、实际访问日志 `preview.log`（脱敏）、浏览器 Console/异常、脱敏请求失败、截图、进程退出状态、`cleanup.json`、身份校验摘要（脱敏，不记录 nonce 明文）；不包含 token/密码/setupToken/Authorization/真实数据。
10. **数据库身份与 Fresh DB（R4-B01/R5-01/R6-01/02，详见 §5.1.2）**：Harness 创建全新不可复用 runRoot（0700）并**独占创建**空 `data/test.db`（dirfd + `O_CREAT`/`O_EXCL`/`O_NOFOLLOW`，0600，记录 DB 与 data dir `dev/ino`），生成含 `expected_db_dev/ino/expected_db_dir_dev/ino` 的临时 config；Go 以 dirfd/openat2 校验父目录/文件身份（fresh 候选 size=0；既有合法 OPEN/CLOSED 可非零但只读验证），关闭探测 fd（无 DB watchdog fd），仅保留边车锁 `e2e-open.lock`。SQLite 使用 `file:` URI `mode=rw&_query_only=1&_txlock=immediate`（禁止普通路径 DSN/`_journal_mode`；驱动事实见 §5.1.2.1），S2-S5 启动窗口唯一 `*sql.Conn` 只读预检，S5 后归还 `MaxOpenConns(1)` 单开池；开库前后 `/proc/self/fd` 差集恰好 1 个 main DB fd，与 `PRAGMA database_list`/预期 dev+ino/规范路径一致；Harness 独立以 `/proc/<goPid>/fd` 精确集合复核（main/WAL/SHM/边车锁，禁止“至少一个 fd”）。WAL/SHM 仅由授权后的同一连接创建并绑定 0600/nlink=1/UID/dev+ino/fd；`fresh_bootstrap=1` 仅由 fresh 单事务 migration/bootstrap 写入；旧库/状态缺失/损坏/迁移版本不符/替换文件/身份不一致均 fail closed（UNKNOWN/UNSUPPORTED，不以大小/目录权限降级）。
11. **统一取消/abort 状态机（R4-H05/R5-06/R6-M07，详见 §4.8/§4.4）**：`RUNNING → ABORT_REQUESTED → ABORTED → CLEANUP → DESTROYED`，另设终止失败报告态 `CLEANUP_FAILED`；abort 不可逆；所有写请求/异步回调/重试/延迟步骤检查 epoch 并拒绝；阻塞 HTTP 有超时与可取消 transport（shutdown+close）；CDP 断开不视为页面停止，必须确认页面停止或强制终止严格归属的 Chrome 进程组；已发未回请求标 `OUTCOME_UNKNOWN`，禁止重试初始化/继续测试/复用数据库；清理前逐成员验证 PGID/进程身份/runId，只终止经过验证的本轮进程；清理失败/残留/服务端仍可能执行时进入 `CLEANUP_FAILED`，不得报告“已安全终止/已清理”，明确区分“客户端停止等待”和“服务端实际停止执行”。

### 0.2 当前现状与本设计覆盖速览

| 维度 | 当前源码/环境现状 | 本设计覆盖 | 依据类型 |
|---|---|---|---|
| 现有 CDP runner | 有（18 测试/612 断言，Vite+Chrome） | 复用；扩展真实后端模式（需后续测试适配） | 源码事实 |
| UI 测试真实后端 | 全部硬编码 fetch mock + 假 token（FAIL） | 设计禁用 mock、真实登录态 | 源码事实 |
| loopback 绑定 | `main.go` 绑定 `:port`（FAIL） | 需新增 `server.host`（`IMPLEMENTATION PREREQUISITE`） | 源码事实 |
| 实例归属与 socket 归属 | 无 `/api/__e2e/identity`；当前无 socket↔PID 自动校验；原 `setupToken`/自报字段证明不可靠（FAIL） | 只读探针 + Linux `/proc` socket↔PID 独立验证（**隔离环境可见 PID 稳定双扫/持有者校验/namespace/stat 精确字段**，R3-H01）+ Harness 运行期身份守卫（R3-H02）；探针/验证实现为 `IMPLEMENTATION PREREQUISITE` | 源码事实 + 设计审查 |
| 威胁模型/信任边界 | 原设计缺六类威胁模型与同 UID/root 边界（FAIL） | 明确仅防误连/端口竞争/非恶意混淆，不抵御恶意同 UID/root（§4.6）；nonce 仅请求绑定/新鲜度；不宣称消除全部 TOCTOU | 设计审查 |
| 初始化原子性与状态机 | `/api/set-password` 非一次性/无限时/非原子、无 CLOSED 持久化、无能力门控、已有空密码用户可无旧密码激活（`server.go:347-375`）、`EnsureOrg`/`UpsertUserWithEmail`/`CreateUser` 使用独立 `d.conn`、`db.Open` 内直接 migrate+markInterruptedRuns（FAIL） | R6：按 `go-sqlite3 v1.14.53` 语义的 `file:` URI/只读预检/无 watchdog/唯一 main fd/WAL+SHM + S0-S8 启动顺序（仅 fresh 单事务 migration/bootstrap；旧库/损坏只读 fail closed；仅 CLOSED `markInterruptedRuns`）+ 状态机 `DISABLED→OPEN→INITIALIZING→CLOSED`+`BROKEN` + CLOSED 初始 ID/不变量/完整 DBTX + Step A/B CAS/提交未知 + 全分支仅创建（R4/R5/R6，§5.1） | 源码事实 + 设计审查 |
| R8 连接级 PRAGMA/进程级扩展约束 | 当前 `db.Open` 用 `_foreign_keys=on` 且先 `sqlitevec.Auto()`；`server.New` 的 `EnsureVecIndex`/`EnsureFTS` 是启动写副作用（FAIL：guard 路径需隔离） | 设计已补齐 S4/S5.5 PRAGMA 转换、`sqlitevec.Auto` 首个 Open 前一次调用、RAG 副作用后移；实现/Phase 0 实测 UNKNOWN | 源码事实 + 设计审查 |
| 运行期身份守卫 | 无（FAIL/UNKNOWN） | Harness-only 退出事件 watcher + Vite 运行时守卫/可靠 watcher（无 fallback）+ 权威路由 + 关键阶段/写前后进程/DB main+WAL+SHM fd/隔离环境 socket/namespace/identity/origin 重验 + `RUNNING→ABORT_REQUESTED→ABORTED→CLEANUP→DESTROYED/CLEANUP_FAILED` 不可逆取消/`OUTCOME_UNKNOWN`/逐成员清理（R4/R5/R6，§4.8）；不新增 PetRuntime/PetLayer | 设计审查 |
| 访问日志文件名 | 实际为 `logs/preview.log`（`main.go:92`） | 本报告修正为 `preview.log` | 源码事实 |
| Go embed dist | `go:embed frontend/dist`；fresh clone 无 dist（需先构建） | Mode A/B 均先构建 dist；明确责任方 | 源码事实 |
| CI | 无 CI 文件（FAIL） | 三 job 设计方案；未新增 CI 文件 | 源码事实 |
| 真实 E2E 实测 | 尚未实现/未执行（UNKNOWN） | 给出实施与验收方案 | 实施假设 |

---

## 1. 现状依据（源码事实核对）

| 事实 | 状态 | 依据类型 | 位置/说明 |
|---|---|---|---|
| 桌宠测试 runner：Python + `websockets` + Chrome CDP + Vite；随机 Vite/Chrome 端口；Chrome 临时 profile；进程组清理 | PASS | 源码事实 | `frontend/tests/pet/run_pet_tests.py:119-122,195-210,272-317,374-376,435-471` |
| 当前桌宠测试 18 个/612 断言（9 core + 9 UI）；UI 全部注入 `MOCK` 覆盖 fetch 并写 `test-token`/假用户 | PASS（mock 依赖确认）/ FAIL（真实认证） | 源码事实 | `run_pet_tests.py:45-82`；`stage9_2/test_stage9_2_ui.py:10-67,365`；`stage9_2_r4/test_stage9_2_r4_ui.py:10-133,214`；`r5_ui_common.py:5-64` |
| 现有 UI 测试依赖 DEV 调试钩子（`window.__petRuntime`/`__petWorldMove` 等）；源码仅 `import.meta.env.DEV` 暴露 | PASS | 源码事实 | `App.vue:31-61`；`PetLayer.vue:410-414,823,1862`；既有 `frontend/dist` 未检索到这些 hook 字符串（实际执行；实施时仍需重新构建验证） |
| Vite 支持 `/api` 代理到 `VITE_API_TARGET`（默认 `http://localhost:8001`） | PASS | 源码事实 | `frontend/vite.config.ts:56,69-78` |
| 现有测试脚本含固定默认端口（Chrome 9500-9533、Base 4020/4022；如 `stage9_2/test_stage9_2_ui.py:5-6`、`r5_ui_common.py:259-261`） | FAIL（真实 E2E 需改为缺参 fail-closed） | 源码事实 | `frontend/tests/pet/**` |
| Go 入口 `-config`；`config.Load` 文件不存在时返回 `DefaultConfig()`；`ResolvePath` 仅展开 `~`；`DefaultConfig` 默认 port 8080、DB `./data/workbench.db`、log `~/.local/state/workbench`、schedule/email 关闭 | PASS（事实）/ FAIL（隔离风险） | 源码事实 | `cmd/workbench/main.go:46-50,58-61,70-75`；`internal/config/config.go:324-377,383-389,624-631` |
| 仓库 `config.yaml` 默认 port 8001；schedule/email 经 `${VAR:-true}` 默认开启；`mergeConfig` 对布尔值只在源为 true 时覆盖（无法把默认 true 降回 false） | FAIL（隔离风险；当前 DefaultConfig 为 false） | 源码事实 | `config.yaml:8,26,70,129,136`；`config.go:494-496,521-523` |
| `main.go` 绑定 `:<port>` 全部接口，无 host/loopback 配置；`server started` 日志在 `app.Run` 之前打印（日志本身不证明 bind 成功） | FAIL（测试隔离缺口） | 源码事实 | `cmd/workbench/main.go:102-113` |
| 实际访问日志文件路径为 `logging.dir/preview.log`（不是 `access.log`） | PASS（修正前设计文档不一致） | 源码事实 | `cmd/workbench/main.go:92,95,107` |
| 无 `/health` 等端点；`/` 为公开入口（embed `frontend/dist/index.html`）；无 token 的 `GET /api/userinfo` 返回 401/40102 | PASS（只读可用）/ FAIL（无专用探针） | 源码事实 | `routes.go:29-46`；`static.go:75-99,143-181`；`codes.go:16` |
| `embed.go` 使用 `//go:embed frontend/dist`；`.gitignore` 忽略 `frontend/dist` | FAIL（fresh clone 必须先构建 dist 才能 Go build/test） | 源码事实 | `embed.go:10`；`.gitignore:39` |
| `server.New` 启动副作用：legacy 规范化、清审计/过程数据（作用于 static/temp）、MCP 拉取（若配置）、code sandbox 探测（若开启）、Email 订阅（disabled 直接 `return nil`）、schedule cron（若 enabled）、RAG（若 embedding 完整） | PASS（事实）/ FAIL（须隔离） | 源码事实 | `internal/server/server.go:58-187`；`internal/notify/email.go:68-84` |
| `server.New` RAG 分支：`Embedding.Enabled()` 时 `EnsureVecIndex` 可 DROP/CREATE `file_chunk_vec`、清 `file_index_state`、写 `rag_meta`；`EnsureFTS` 可创建 `file_chunk_fts` 并回填 | PASS（源码事实）/ FAIL（须隔离到有效 CLOSED 后） | 源码事实 | `internal/server/server.go:171-184`；`internal/db/rag.go:33-100` |
| SQLite：WAL、busy_timeout、foreign_keys、MaxOpenConns(1)、内嵌迁移、启动标记 interrupted；`Close()` | PASS（DB 层隔离基础） | 源码事实 | `internal/db/db.go:136-168,200-203`；`migrate.go:13-70` |
| `db.Open` 先 `sqlitevec.Auto()`（进程级 `sqlite3_auto_extension`），再打开带 `_foreign_keys=on` 的 SQLite；普通 build 的 `GO_TAGS` 仅 `sqlite_fts5`，默认 FK OFF | PASS（源码事实）/ FAIL（guard 路径须显式 PRAGMA 与 Auto） | 源码事实 | `internal/db/db.go:142-150`；`internal/sqlitevec/vec.go:25-29`；`internal/db/migrate.go:48-50`；`Makefile:15` |
| 认证：HMAC Bearer token + `X-Org-Id`；`/api/login`、`/api/set-password`、`/api/admin/users` | PASS（API 存在） | 源码事实 | `auth.go:71-121,135-170`；`server.go:250-315,321-420`；`admin.go:94-190` |
| `/api/set-password` 首次初始化：`setupToken` **仅当 `cfg.Auth.AdminSetupToken != ""` 时校验**（恒定时间比较）；无过期/一次性/限流；`FindUserByEmail`/`HasAnyUser`/`EnsureOrg`/`UpsertUserWithEmail` 非同一事务（MaxOpenConns(1) 只串行单条 SQL）；成功后无 CLOSED 状态持久化/初始化入口关闭；已存在且 `pwdHash==""` 的用户有免旧密码激活分支 | FAIL（不能作为归属证明/不能假设并发安全/不具备初始化守卫状态机；须服务端前置保护） | 源码事实 | `server.go:321-420`（347-419）；`db/users.go:176-188,326-331,501-535`；`db/db.go:146-150` |
| 当前测试环境 OS | Linux amd64（10.1A-1 实际执行 `go env GOOS/GOARCH`）；Linux `/proc` 可用于 socket↔PID 校验 | PASS（事实）/ macOS/Windows 适配 UNKNOWN | 实际执行（历史）；10.1A-1 环境探测；设计 §4.7 |
| 前端 localStorage 键 `workbench_auth_token`/`workbench-current-user`/`workbench-current-org`；Bearer + `X-Org-Id`；无 Cookie | PASS | 源码事实 | `frontend/src/lib/common.ts:13-16,59-67`；`stores/auth.ts:29-30,88-96` |
| `/api/pet/think` 需 `ChatGateway.Enabled()`（APIKey+BaseURL 均非空）；未配置返回 503 `CodeAINotConfigured=50301` 且不请求上游 | PASS（AI off 源码回退安全） | 源码事实 | `aipet.go:177-247`（196-200）；`config.go:214-217,250-267`；`codes.go:42` |
| 当前无 CI 文件（仅 `.golangci.yml`）；无 Playwright 项目依赖 | FAIL（CI）/ FAIL（Playwright 非项目依赖） | 源码事实 + 实际执行 | 10.1A-1 已核；本轮复核 `git status` 与目录 |
| 调查时存在长期运行 `./build/workbench` 与残留 Vite 进程；`data/workbench.db` 存在 | PASS（观察事实，风险证据） | 实际执行 | 10.1A-1 实测；本次未连接/未停止 |
| 真实后端 E2E 现有脚本/harness | FAIL（不存在） | 源码事实 | 现有测试仅 Go `httptest` + 浏览器 mock |
| `cmd/probeui`（固定 `127.0.0.1:18099`、临时 DB/static、无清理） | FAIL（不可复用为可重复 harness） | 源码事实 | `cmd/probeui/main.go:17-59` |

---

## 2. 目标架构

### 2.1 总体原则

- **单次运行 = 一个独占临时 runRoot**：配置、SQLite+WAL/SHM、static、日志、HOME、Chrome profile、stub、二进制、临时 artifacts 全部隔离；退出后清理。
- **真实后端/真实认证/真实 API**：不得用浏览器 fetch mock 代替 `/api/*`；不得注入假 token。
- **不修改桌宠架构**：不改 PetLayer/Pet2D/RuntimeHost/Behavior/AI 边界；仅新增/扩展测试 harness 与测试接入模式。
- **Phase R HTTP 探测只读、与写初始化严格分离**；实例归属由 OS socket↔PID 独立验证 + 请求绑定 nonce 只读探针 + 进程/配置/DB 校验共同证明；不依赖 TCP/HTTP 200/自报字段/setupToken。**信任边界**：只在受信任本机测试环境防误连/端口竞争/非恶意实例混淆，不抵御恶意同 UID/root 进程（§4.6）。
- **前置能力显式化**：凡当前源码不存在的支持（loopback、e2e identity 探针、socket 归属验证实现、初始化守卫状态机/原子保护、运行期身份守卫），一律标注 `UNKNOWN（IMPLEMENTATION PREREQUISITE）`，不得在验收表中记 PASS。
- **故障安全**：身份/socket 归属/就绪/初始化任何阶段失败或不可验证都中止并清理（fail closed，不降级信任 HTTP 自报字段）；不向未证实实例发送任何写请求；失败也必须清理已归属进程。

### 2.2 当前已有能力 / 本次设计要求 / 未来最小新增能力

| 能力 | 类别 | 状态 | 说明 |
|---|---|---|---|
| Chrome CDP + Python `websockets` + `run_pet_tests.py` 框架 | 当前源码已有 | PASS（源码事实） | 复用，不引入新框架 |
| Vite `/api` 代理（`VITE_API_TARGET`） | 当前源码已有 | PASS（源码事实） | Mode A 使用 |
| Go embed `frontend/dist` 同源静态 + `/api` | 当前源码已有 | PASS（源码事实） | Mode B 使用；需先构建 dist 才能编译 |
| `server.host` loopback 绑定 | 未来最小新增 | UNKNOWN（IMPLEMENTATION PREREQUISITE） | 默认保持兼容；E2E 配置 `host: 127.0.0.1` |
| `GET /api/__e2e/identity` 只读身份/能力探针 + `server.e2e` 配置（`X-E2E-Nonce` 请求头、不回显 nonce、protocol v2/initGuard 能力字段/持久化状态）+ 只读 `/api/__e2e/routes`/`route-probe`（nonce、不执行 handler/无副作用） | 未来最小新增 | UNKNOWN（IMPLEMENTATION PREREQUISITE） | 生产默认关闭/不注册；仅临时配置开启且强制 loopback，详见 §4.3.1/§4.8.1/§5.1 |
| `/api/set-password` 初始化守卫（状态机 `DISABLED→OPEN→INITIALIZING→CLOSED`+`BROKEN`、Harness 创建 DB/dev-ino 身份绑定、严格 fresh/缺失损坏状态 fail closed、事务感知 DB API + SQLite `BEGIN IMMEDIATE`/CAS + Step A/B 原子事务、CLOSED 完整数据校验、全分支入口拦截、仅创建全新管理员/组织、并发/多进程/重启/提交未知安全） | 未来最小新增 | UNKNOWN（IMPLEMENTATION PREREQUISITE） | 当前 check-then-act 非原子、无持久化状态机/能力门控、无事务感知用户/组织 API，已有空密码用户激活路径 `server.go:347-375` 无状态门禁；详见 §5.1、R4-B01/H02/H03 |
| Harness IdentityGuard + Linux `/proc` 隔离环境 socket 全持有者验证（Go/Vite/AI stub/CDP）+ Vite 冻结配置/依赖清单/代理路由/实例 token + `ABORT` 状态机/`OUTCOME_UNKNOWN` | 本次设计要求（Harness 实现） | UNKNOWN（未来实施；平台 Linux 基线，其他 OS UNKNOWN） | Harness-only，不新增 PetRuntime/PetLayer 模块；详见 §4.7/§4.8、R4-H01/H04/H05 |
| Harness/测试脚本（runRoot、HOME、runId/role 标记、清理、诊断） | 本次设计要求 | UNKNOWN（未来实施） | 仅设计；不实现 |
| Mode A 测试脚本禁用 mock + 真实登录适配 | 未来测试修改 | UNKNOWN（未来实施） | 只改测试接入，不改桌宠架构/业务 |
| Mode B smoke 测试 | 未来测试新增 | UNKNOWN（未来实施） | 独立少量 smoke |
| CI 三个 job | 未来 CI 配置 | FAIL（当前无 CI）/ UNKNOWN（规划） | 本任务不新增 CI 文件 |

### 2.3 运行模式（修订）

| 模式 | 浏览器请求路径 | 前端提供 | 后端 | 用途/范围 | 关键依赖/限制 |
|---|---|---|---|---|---|
| **Mode A（主模式）** | Browser → Vite `127.0.0.1:<vitePort>`（页面 `/`、`/src`）→ `/api` proxy → Go `127.0.0.1:<backendPort>` | Vite dev server（保留 DEV 钩子） | 临时 Go 二进制（必须 embed dist 编译） | 复用选定现有 UI 测试进行真实后端/真实认证/桌宠深度场景 | 需先 `pnpm build` 生成 `frontend/dist` 供 Go 编译；后端与 Vite **分别验证监听 socket↔PID**；Vite 独立 readiness + 代理身份（`X-E2E-Nonce` 请求头）与后端一致；测试脚本需禁用 `MOCK` 并用真实登录态 |
| **Mode B（嵌入式 smoke）** | Browser → Go `127.0.0.1:<backendPort>` 同源页面与 `/api`（无 Vite） | Go embed `frontend/dist` | 同一临时 Go 后端 | 生产构建形态 smoke：登录、embed 资源、同源 API、桌宠渲染/关闭、Console、无 DEV 钩子 | 必须最新构建 `frontend/dist`；验证 Go 监听 socket↔PID 及浏览器实际访问地址 `http://127.0.0.1:<backendPort>`；无 DEV 钩子，仅 DOM/网络/Console/截图；不重复完整测试套件 |
| **AI local-stub（A/B 可选）** | 同所选模式（请求仍经真实 Go `/api/pet/think`） | 同所选模式 | 同后端配置本地 gateway | 验证真实 `/api/pet/think` → 前端执行链路，不访问外网 | stub 仅绑定 `127.0.0.1:<stubPort>`；preflight 必须断言有效 gateway URL 为 loopback 精确匹配 stub 端口 |

### 2.4 目标架构图（Mermaid）

> 说明：实线为设计目标流程；标注“【新增前置】”的节点/能力是当前源码尚未实现、实施前必须新增的最小能力，不是现状。

```mermaid
flowchart TB
  subgraph Host["受信任本机测试环境（随机 loopback 端口；不抵御恶意同 UID/root 进程）"]
    H["E2E Harness（Python）+ IdentityGuard<br/>预检/构建/runId+role 标记<br/>Linux /proc socket↔PID 校验/非轮询退出监控/清理/汇总"]
    R["runRoot 临时目录<br/>config(0600) / data(test.db+WAL+SHM)<br/>static / logs(backend.stdout.log, preview.log)<br/>home-* / profiles / bin / pids.json / artifacts"]
    B["真实 Go 后端（临时二进制）<br/>127.0.0.1:backendPort<br/>【新增前置】server.host + GET /api/__e2e/identity 探针 v2<br/>【新增前置】OpenVerified（file: URI/只读预检/启动期单连接/单开池/无 watchdog/边车锁/WAL+SHM）<br/>【新增前置】init guard 状态机/完整 DBTX/启动顺序/CLOSED 完整性"]
    V["Vite dev（仅 Mode A）<br/>127.0.0.1:vitePort<br/>VITE_API_TARGET=本次后端<br/>【新增前置】冻结配置 + 运行时守卫 + watcher/权威路由"]
    C["Chrome headless（CDP）<br/>独立 profile / 随机 CDP 端口"]
    S["本地 AI stub（仅 local-stub）<br/>runRoot/ai-stub.py<br/>127.0.0.1:stubPort"]
  end
  subgraph Art["失败诊断产物（仅失败保留，脱敏）"]
    A["artifactsRoot/runId<br/>backend.stdout.log / preview.log / Console / 异常<br/>请求失败 / 截图 / 退出状态 / cleanup.json"]
  end
  DIST["frontend/dist（gitignored）<br/>Mode A/B 的 Go build 前置产物<br/>由 Harness/CI 构建并加锁"]
  H --> R
  DIST --> B
  H --> B
  H --> V
  H --> C
  H --> S
  C -->|"Mode A: 页面 /、/src 与 /api/* 经 Vite"| V
  V -->|"Mode A: /api 代理到本次后端"| B
  C -->|"Mode B: 同源页面 /、/assets、/api/* 直连 Go"| B
  H -->|"OS 校验 socket↔PID<br/>只读 GET /api/__e2e/identity + X-E2E-Nonce（直连后端）"| B
  H -->|"OS 校验 Vite socket↔PID<br/>GET /（Vite 页面）；GET /api/__e2e/identity + X-E2E-Nonce（经代理核对同一后端）"| V
  B -->|"仅 local-stub: loopback OpenAI 兼容请求"| S
  B --> R
  H -->|"失败脱敏复制"| A
  C -->|"失败截图/诊断采集"| A
```

---

## 3. 环境变量、目录与配置约定

### 3.1 目录结构（每次运行独占）

```text
<runRoot>/                         # Harness mkdtemp 新目录，权限 0700，不复用旧目录；realpath 不得在仓库 data/logs/preview 下
├── config.yaml                    # Harness 在独占创建 DB 后生成；0600；含 random nonce/runId/setupToken/expected_db_dev/ino/expected_db_dir_dev/ino；仅本次运行
├── data/                          # 权限 0700（由 Harness 以 dirfd/openat 创建并打开）
│   ├── test.db                    # Harness 以 dirfd + O_CREAT/O_EXCL/O_NOFOLLOW 创建空文件(0600)，记录 DB 与 data 目录 (st_dev,st_ino)
│   ├── test.db-wal                # 必须启动前不存在；仅在身份验证/只读分类授权后由 pinned 同一 SQLite 连接生成/绑定（0600）
│   ├── test.db-shm                # 必须启动前不存在；与 test.db 同目录、同一 pinned 连接生成/绑定（0600）
│   ├── test.db-journal            # 必须启动前/预检阶段不存在（回滚日志不得预存在；异常出现即 fail closed）
│   └── e2e-open.lock              # Go 在关闭探测 fd 后用 dirfd O_CREAT/O_EXCL 创建(0600)并 flock；独立于 DB 身份，不参与 DB fd 证明
├── static/                        # server.static_dir（用户文件根；_admin、过程数据均位于此 temp 树）
├── logs/
│   ├── backend.stdout.log         # Go 后端 stdout/stderr 合并（Popen 重定向）
│   ├── preview.log                # 实际访问日志：main.go:92 使用 logging.dir/preview.log
│   ├── vite.stdout.log            # Mode A Vite stdout/stderr
│   └── ai-stub.log                # local-stub 日志（若启用）
├── profiles/
│   └── chrome-<test-id>/          # 每个测试独立 Chrome --user-data-dir
├── home-harness/                  # Harness 自身隔离 HOME（避免默认路径）
├── home-backend/                  # Go 后端 HOME/XDG_*（默认 ~/.local/state/workbench 落到此处）
├── home-vite/                     # Vite HOME/XDG_*（Mode A）
├── home-chrome/                   # Chrome HOME/XDG_*（每测试可独立子目录）
├── home-stub/                     # AI stub HOME（local-stub）
├── bin/
│   └── workbench                  # 临时构建的 Go 二进制（含 embed dist）
├── ai-stub.py                     # local-stub 最小服务脚本（路径在命令行中可识别）
├── artifacts/
│   └── <test-id>/                 # 运行期临时采集（截图/console/请求失败）
└── pids.json                      # 权限 0600；记录每个子进程 role/pid/pgid/starttime/cmdlineHash/port/runId/configPath/cwd（不含密钥）
```

已知的**非 runRoot 路径**（明确说明，不混淆）：

| 路径 | 归属/用途 | 隔离说明 |
|---|---|---|
| `frontend/dist` | Vite 构建产物（gitignored；`embed.go:10` 编译时嵌入 Go 二进制） | 由 Harness/CI 在 Go build 前构建；不纳入运行时临时数据；共享检查并发时加构建锁（见 §4.1）；不会改动 Git 跟踪文件 |
| `frontend/node_modules/.vite` | Vite dev 缓存（现有配置默认位置） | 既有 gitignored 构建缓存，不是测试业务数据；本设计暂不删除/隔离（状态 UNKNOWN/已知限制）；如后续要求完全隔离需给 Vite 配置 `cacheDir` 到 runRoot（另行评审） |
| 仓库 `data/`、`logs/`、`preview/`、`.env` | 真实/长期运行数据与配置 | **禁止读写**；Harness 预检断言 runRoot/artifacts 路径不在此树，且后端子进程 `HOME` 隔离防止默认 `~` 落回；运行前后可 stat 校验默认 DB 未变 |

失败持久化目录（不在 runRoot 内，避免被清理）：

```text
<artifactsRoot>/<runId>/           # 默认 $TMPDIR/workbench-e2e-artifacts/<runId>；权限 0700；脱敏
├── summary.json                   # 结果/断言/退出码/端口/清理与残留检测摘要
├── backend.stdout.log             # 后端 stdout/stderr（脱敏）
├── preview.log                    # 实际访问日志（脱敏 Authorization/邮箱/分享 token 等）
├── <test-id>/
│   ├── result.json
│   ├── console.log                # console error/warning
│   ├── exceptions.log             # unhandled exceptions
│   ├── requests-failed.json       # method/路径/状态/耗时/错误（无 headers/token/body）
│   └── failure.png                # 失败截图（不截登录密码输入状态；见 §7.2）
└── cleanup.json                   # 各进程终止方式/退出状态/归属校验/残留检查结果
```

### 3.2 环境变量约定（修订）

| 变量 | 方向 | 默认/取值 | 说明 |
|---|---|---|---|
| `WB_E2E_RUN_ID` | Harness 内部生成 | 随机不可预测（例如 `secrets.token_hex(16)`） | **所有子进程（Go/Vite/Chrome/AI stub）必须设置**；非秘密关联 ID，用于 `/proc/<pid>/environ` 归属校验与清理；允许出现在 pids.json/artifacts 摘要；不由外部输入覆盖 |
| `WB_E2E_ROLE` | Harness 内部设置 | `backend` / `vite` / `chrome` / `ai-stub` / `harness` | 所有子进程注入，作为严格归属/角色校验的显式运行时标记 |
| `WB_E2E_ARTIFACT_ROOT` | 可选输入 | `$TMPDIR/workbench-e2e-artifacts` | 失败持久化根；不得在仓库跟踪目录/`data`/`logs`/`preview` 下；权限 0700 |
| `WB_E2E_TIMEOUT` | 可选输入 | `180` 秒 | 单个 UI/CDP 场景超时（兼容 `PET_TEST_TIMEOUT`） |
| `WB_E2E_STARTUP_TIMEOUT` | 可选输入 | `30` 秒 | 单组件（后端/Vite/stub）启动与只读就绪超时 |
| `WB_E2E_CHROME` | 可选输入 | 自动发现 `/usr/bin/google-chrome` 等 | Chrome 可执行路径（兼容 `PET_TEST_CHROME`） |
| `WB_E2E_MODE` | 可选输入 | `vite`（Mode A）/`built`（Mode B） | 模式选择 |
| `WB_E2E_AI_MODE` | 可选输入 | `off` / `local-stub` | `real` 或未知值 preflight FAIL |
| `HOME` / `XDG_CONFIG_HOME` / `XDG_DATA_HOME` / `XDG_CACHE_HOME` | Harness 对每个子进程设置 | `<runRoot>/home-<role>`（及对应 `xdg-*`） | 隔离默认 `~/.local/state/workbench`、浏览器/Vite 用户级写入；Harness 自身也使用 `home-harness` |
| `VITE_API_TARGET` | Harness 仅对 Vite 子进程设置 | `http://127.0.0.1:<backendPort>` | 启动前从环境副本**删除外部继承值**后再显式写入；不接受外部覆盖 |
| `TMPDIR` | 继承/可隔离 | 系统临时目录 | runRoot/artifactRoot 基目录；预检校验其不位于仓库敏感目录 |
| `PORT` / `DB_PATH` / `STATIC_DIR` / `LOG_DIR` / `SCHEDULE_ENABLED` / `EMAIL_ENABLED` / `ADMIN_SETUP_TOKEN` / `AI_*` / `SMTP_*` / `EMAIL_*` / `MCP_*` / `EXA_API_KEY` / `TVLY_API_KEY` / `HTTP_PROXY` / `HTTPS_PROXY` / `ALL_PROXY` / `NO_PROXY` | 子进程清洗 | 从子进程环境显式移除（必要时代理设为空/`NO_PROXY=127.0.0.1,localhost`） | 防止环境变量意外覆盖/外泄；临时 config 使用字面值，不包含 `${VAR}` 展开 |
| `WB_E2E_BACKEND_PORT` / `WB_E2E_VITE_PORT` | **不提供固定端口** | 仅内部随机端口 | 禁止外部指定 8001/8080/18099/4000/9500-9533 等固定业务/测试端口 |

> 端口约定：后端、Vite、AI stub、Chrome CDP 端口全部通过 OS 随机分配（在 `127.0.0.1` 上绑定 0 取得空闲端口后释放/启动；实际竞态见 §4.1）。**任何端点都不使用固定业务端口；端口被占用时失败/重试，绝不复用现有监听者。**

### 3.3 临时配置模板（设计示意，`IMPLEMENTATION PREREQUISITE` 字段标注）

```yaml
# <runRoot>/config.yaml —— 独立生成，禁止复制仓库 config.yaml；权限 0600
site_url: "http://127.0.0.1:__BACKEND_PORT__"
server:
  host: "127.0.0.1"              # 【IMPLEMENTATION PREREQUISITE】当前 ServerConfig 无此字段，见 §4.1
  port: __BACKEND_PORT__           # OS 随机端口
  static_dir: "__RUN_ROOT__/static"
  allow_symlink: false
  process_data:
    keep_runs: 1
    max_age_days: 1
  e2e:                             # 【IMPLEMENTATION PREREQUISITE】测试专用只读身份/初始化守卫配置
    enabled: true                  # 生产默认 false/不注册；enabled=true 时 host 必须为 loopback
    run_id: "__RUN_ID__"           # 非秘密关联 ID
    instance_nonce: "__RANDOM_64_HEX_NONCE__"  # 仅请求头绑定/新鲜度；非安全秘密；每次实例启动新生成
    init_guard: true               # 初始化守卫启用；服务端必须真实初始化并运行时响应能力字段，而非仅回显配置
    expected_db_dev: __DB_DEV__    # 【IMPLEMENTATION PREREQUISITE】Harness 独占创建 test.db 的 st_dev
    expected_db_ino: __DB_INO__    # 【IMPLEMENTATION PREREQUISITE】Harness 独占创建 test.db 的 st_ino
    expected_db_dir_dev: __DB_DIR_DEV__  # 【IMPLEMENTATION PREREQUISITE】Harness dirfd 创建 data/ 的 st_dev
    expected_db_dir_ino: __DB_DIR_INO__  # 【IMPLEMENTATION PREREQUISITE】Harness dirfd 创建 data/ 的 st_ino
database:
  path: "__RUN_ROOT__/data/test.db"
logging:
  dir: "__RUN_ROOT__/logs"         # 实际访问日志为 logs/preview.log（main.go:92）
  level: info
auth:
  token_expiry_days: 1
  admin_setup_token: "__RANDOM_64_HEX_SETUP_TOKEN__"  # 仅用于首次创建；不假设一次性/限时/并发安全
schedule:
  enabled: false
notify:
  email:
    enabled: false
ai:
  chat:
    gateways: []                   # AI off；local-stub 仅配置 loopback stub gateway
    memory_extract: false
    tools: false
    thinking: false
  embedding: {}
  mcp:
    servers: []
  code:
    enabled: false
```

**配置加载与默认值风险处理（源码事实 + 设计要求）**：

- 源码事实：`config.Load(path)` 在文件不存在时返回 `DefaultConfig()`（`config.go:383-389`）；`DefaultConfig` 的 `logging.dir` 为 `~/.local/state/workbench`，`ResolvePath` 将 `~` 展开到真实 HOME；`mergeConfig` 对部分布尔字段只在值为 true 时覆盖（`config.go:494-496,521-523`），无法把默认 true 降回 false。
- 设计要求（**预检字段校验为必选**；**E2E guard 启用路径禁止配置回退/相对路径/未验证路径**；`-config` 全局 fail-fast 仍为建议加固，但 E2E 路径强制显式有效配置）：
  1. **必选**：Harness 先创建全新 runRoot/data（0700，以 dirfd/openat 创建并打开校验 fstat）并以 dirfd + `openat(dataFd, "test.db", O_CREAT/O_EXCL/O_NOFOLLOW, 0600)` 创建空 `data/test.db`（0600），记录 DB 与 data 目录的 `(st_dev, st_ino)`，确认 `test.db-wal`/`test.db-shm`/`test.db-journal` 不存在；再生成 `<runRoot>/config.yaml`（0600）并断言：`server.host == "127.0.0.1"`、`server.port == <预留端口>`、`server.e2e.enabled == true`、`server.e2e.run_id == <runId>`、`server.e2e.instance_nonce == <本次 64 hex nonce>`、`server.e2e.init_guard == true`、`expected_db_dev`/`expected_db_ino` 与 `expected_db_dir_dev`/`expected_db_dir_ino` 等于 Harness 创建身份、`database.path` 为 runRoot 内规范绝对路径（无 `..`/symlink/硬链接，`realpath` 在 runRoot 内）、`static_dir`/`logging.dir` 同样为 runRoot 内规范绝对路径；记录 **config 原始字节** SHA-256；**字段缺失/畸形/身份不符一律 preflight FAIL，不启动子进程**（防止畸形/空配置触发 DefaultConfig 回退并短暂绑定全接口）；
  2. **必选**：后端子进程 `HOME=<runRoot>/home-backend`、`cwd=<runRoot>`；**服务端启动（guard 启用）必须一次性读取 config 原始字节、校验为常规文件/0600/规范路径后在**同一字节**上完成解析与 SHA-256（禁止 `config.Load` 回退/另行读文件导致哈希与有效配置不一致）；E2E guard 启用路径禁止调用会把 `_journal_mode=WAL` 放进 DSN 的旧 `db.Open`，必须使用 §5.1.2 的 `OpenVerified`/只读分类/启动顺序；若配置在监听前被替换/读取不一致 → 启动 fail closed；identity 探针 `configSha256` 必须等于该原始字节哈希（不一致/探针缺失 → FAIL，不进入初始化）；
  3. **配置文件显式性**：E2E guard 启用时 `-config` 必须指向存在、可读、常规、非 symlink、绝对（或经 Harness 解析为 runRoot 内规范路径）的配置文件；缺失/不可读/相对路径/仅依赖 `config.Load` 的 `DefaultConfig` 回退 → 服务端启动 fail closed；全局非 E2E 场景的 `-config` fail-fast 仍为建议加固，E2E 路径不得绕过；
  4. 启动日志断言无 `scheduler started`/`email notifier subscribed`；临时配置显式关闭 schedule/email/AI/MCP/code/embedding（当前 `DefaultConfig` 为关闭，不能仅依赖 YAML false 覆盖未来默认值变化）；
  5. Harness 不加载仓库 `.env`，不读取仓库 `config.yaml`；子进程环境按 §3.2 清洗并隔离 HOME/XDG。

**nonce/runId/config/pids 可见性约定（R2-06 修正）**：

- `nonce`：Harness CSPRNG（建议 `secrets.token_hex(32)`）生成，**每次 run 以及每次实例启动/重启/端口重试重新生成**并重写临时 config（Harness 控制下旧 nonce/旧 config 不再使用）；仅保存在 Harness 内存 + 临时 config(0600)；**仅通过 `X-E2E-Nonce` 请求头发送**；不写入普通环境变量、命令行、pids.json、日志、artifacts、浏览器可见内容，identity 响应**不回显**。临时 config/pids/runRoot 对同 UID 可读，属于信任边界（§4.6）；nonce 不是安全认证凭证，只是请求绑定/新鲜度校验。**边界说明（R3-L01）**：若外部进程不重写临时 config 而以旧 config 重启服务，旧 nonce 仍会被该服务接受；Harness 必须由 IdentityGuard 在 PID/starttime/socket/identity 变化时检测并立即中止/销毁 runRoot（见 §4.8），不发送后续请求；不宣称非受控重启前旧 nonce 在服务端立刻失效。
- `runId`：非秘密关联 ID；允许出现在临时 config、所有子进程环境 `WB_E2E_RUN_ID`、`pids.json`、`artifactsRoot/<runId>`、summary/cleanup 与必要日志中以供关联；**不得声称 runId 不出现在环境/日志/artifacts**。
- `setupToken`：密码学随机 64 hex；仅写临时 config(0600) + Harness 内存；仅作为单次 POST body 发送一次；不写日志/artifacts/浏览器；初始化成功后清理内存；同 UID 可读 config 属信任边界。

---

## 4. 进程生命周期、构建与只读就绪

### 4.1 构建责任、启动参数、工作目录与环境

#### 4.1.1 构建顺序与责任方（B-03 修订）

1. **`frontend/dist` 是 Go 编译的前置产物**：`embed.go:10` 使用 `//go:embed frontend/dist`；`frontend/dist` 被 `.gitignore:39` 忽略，fresh clone/CI 不存在。**Mode A 与 Mode B 的 Go 二进制编译都需要先构建 `frontend/dist`**（`cmd/workbench` 无法绕过 embed）。
2. **构建责任方**：E2E 入口（Harness build 阶段）或 CI job 的显式 build step 负责执行：
   - `cd frontend && pnpm install --frozen-lockfile && pnpm build` → 生成 `frontend/dist`；
   - 记录 `frontend/dist/index.html` 与关键 asset 列表/哈希、构建时间/CI revision；
   - 共享工作区并发保护：本地并发运行 Harness 时获取 `<tmp>/wb-e2e-frontend-build.lock`（或 CI 使用独立干净 workspace），避免多个进程同时 `vite build` 写 `frontend/dist`；
   - 若调用方声明“已由 CI 构建”，Harness 仍需校验 `frontend/dist` 存在且非空，并记录哈希；无 dist 时直接 FAIL（提示构建命令），不得回退使用过期 dist。
3. **Go 后端构建**：
   - `CGO_ENABLED=1 go build -tags sqlite_fts5 -o <runRoot>/bin/workbench ./cmd/workbench/`，在仓库根执行，输出到 runRoot（不污染仓库 `build/`）；
   - 构建失败立即中止、保留 stderr（不启动任何服务）。
4. **Mode A/B 构建关系**：`pet-test`（现有桌宠测试）只用 Vite dev 读前端源码，无需 dist；但 `go-test`、`pet-real-e2e` 以及任何编译 Go 二进制的场景均需先构建 dist。CI 设计与此一致（§8）。

#### 4.1.2 子进程启动参数、cwd、环境、配置路径（B-02 修订）

| 子进程 | 启动 argv/参数 | cwd | 环境（在清洗基础上） | 关键路径/角色标记 | 备注 |
|---|---|---|---|---|---|
| Go 后端 | `[<runRoot>/bin/workbench, "-config", <runRoot>/config.yaml]` | `<runRoot>` | `HOME=<runRoot>/home-backend`、`XDG_*=...`、`PATH`、`TMPDIR`、`WB_E2E_RUN_ID=<runId>`、`WB_E2E_ROLE=backend`；移除敏感/覆盖变量 | stdout/stderr→`logs/backend.stdout.log`；访问日志 `logs/preview.log`；`-config` 在 cmdline 含 runRoot；监听 socket/DB fd 必须归该 PID（§4.7/§5.1.2） | `start_new_session=True`；stderr 合并到 stdout；`server.host=127.0.0.1`（前置）；身份 v2/初始化守卫/DB 身份验证为前置；DB 为 Harness 创建，Go 禁止 `O_CREAT`/覆盖 |
| Vite（Mode A） | `[<repo>/frontend/node_modules/.bin/vite, "--config", "<runRoot>/vite.config.frozen.mjs", "--host", "127.0.0.1", "--port", <vitePort>, "--strictPort"]`（通过受控 `NODE_OPTIONS=--import=<runRoot>/vite-runtime-guard.mjs` 加载运行时守卫；Node/Vite 不支持则 UNSUPPORTED） | `<repo>/frontend` | `HOME=<runRoot>/home-vite`、`XDG_*=...`、`WB_E2E_RUN_ID=<runId>`、`WB_E2E_ROLE=vite`、`VITE_API_TARGET=http://127.0.0.1:<backendPort>`（先移除外部继承值）；白名单环境（含受控守卫参数）；移除敏感/覆盖变量 | cwd 在 repo/frontend（不写业务数据；Vite 缓存见 §3.1）；端口随机；cmdline 含冻结配置 runRoot 路径，**以 `WB_E2E_RUN_ID`/`WB_E2E_ROLE` + `/proc/<pid>/environ` + PID/starttime/cwd + 监听 socket 全持有者归属（§4.7）+ 冻结配置/guard 摘要/运行时守卫状态/权威路由/实例 token** | 不使用已有 Vite；`--strictPort` 端口冲突即退出；独立 readiness；冻结配置/运行时守卫/watcher/权威路由/实例 token 验证见 §4.3/§4.7/§4.8.1；不设置 shell=True |
| AI stub（local-stub） | `[sys.executable, "<runRoot>/ai-stub.py", "--host", "127.0.0.1", "--port", <stubPort>]` | `<runRoot>` | `HOME=<runRoot>/home-stub`、`WB_E2E_RUN_ID=<runId>`、`WB_E2E_ROLE=ai-stub`、最小 `PATH` | 脚本位于 runRoot（cmdline 含 runRoot）；仅监听 127.0.0.1；输出 `logs/ai-stub.log` | 启动前/运行期按 §4.7 校验 stubPort LISTEN inode 全持有者恰好 stub PID；不访问外网；无真实 AI 密钥 |
| Chrome | `[chrome, "--headless=new", "--no-sandbox", "--disable-gpu", "--disable-dev-shm-usage", "--no-first-run", "--no-default-browser-check", "--disable-background-networking", "--disable-component-update", "--disable-sync", "--remote-debugging-address=127.0.0.1", "--remote-debugging-port=<cdpPort>", "--user-data-dir=<runRoot>/profiles/chrome-<test-id>", ...]` | `<runRoot>` | `HOME=<runRoot>/home-chrome`、`XDG_*`、`WB_E2E_RUN_ID=<runId>`、`WB_E2E_ROLE=chrome`、最小 `PATH` | `--user-data-dir` 在 runRoot（cmdline 可识别）；每个测试独立 profile；CDP 端口监听归属校验见 §4.7 | 每测试独立启动/清理；随机 CDP 端口；**校验 cdpPort LISTEN inode 持有者恰好 Chrome 目标 PID**（多进程架构需显式验证允许关系，不能证明则 fail closed/UNSUPPORTED）；不注入 fetch mock |
| Harness 自身 | Python 入口；不 daemon 化 | `<runRoot>` | `HOME=<runRoot>/home-harness`、`WB_E2E_ROLE=harness`；自身环境清洗（不读取 `.env`） | 记录自身 `pid/runId` 于 `pids.json`；信号处理器清理子进程；IdentityGuard 见 §4.8 | 清理不能依赖 Harness 被 SIGKILL 后仍运行（见 §4.4/§4.5）；运行期守卫由 Harness 负责，不新增 PetRuntime/PetLayer |

**进程归属标记**：所有子进程（含 Chrome/Vite/AI stub/Go）统一注入 `WB_E2E_RUN_ID=<runId>` 与 `WB_E2E_ROLE=<role>`；同时记录 `role/pid/pgid/starttime/cmdlineHash/port/configPath/cwd` 到 `<runRoot>/pids.json`（权限 0600，不包含密钥/config 内容；同 UID 可读，属信任边界）。Vite/AI stub 的命令行不含 `runRoot` 时，必须通过 `/proc/<pid>/environ` 的精确 `WB_E2E_RUN_ID` + `WB_E2E_ROLE` 匹配（Linux）；非 Linux 或 `/proc` 不可读时身份/socket 归属验证 fail closed（§4.7），残留检测仅报告/人工处理，不得猜测性 kill。

### 4.2 PID/进程组管理与严格归属校验

- 所有子进程 `start_new_session=True`（PGID == 直接子进程 PID）；`wait()` 回收退出码。**不再仅凭 leader 验证就 `killpg`**：信号对象必须是逐个通过严格判据的 PID；仅在**枚举并验证 PGID 内全部成员**均属于本轮且无未验证成员时，才允许对完整验证的 PID 集合/组发信号（优先 `pidfd_open`+`pidfd_send_signal` 防 PID 复用；不可用则信号前立即重读 starttime/身份并记录残余风险）。leader 已退出/身份不匹配/存在任意未验证成员时绝不按旧 PGID 杀组，仅终止已验证 PID 并报告 `CLEANUP_FAILED`/suspect。
- 启动后立即写 `pids.json`（启动前先写入 plan，启动后补齐 PID/PGID/starttime）；Harness 注册 `try/finally`、`atexit`、`SIGINT/SIGTERM/SIGHUP` 处理器调用统一 `cleanup()`。
- **严格终止判据（全部满足才允许向该 PID 发信号；PGID 成员同样逐项满足）**：
  1. PID 等于 `pids.json` 记录的直接子进程 PID（或经 `/proc` 证明为已验证直接子进程的后代且属于允许的 Chrome 进程树/本轮角色；否则 `unverified`）；
  2. `/proc/<pid>/stat` 的 starttime 与记录/首次枚举值完全一致（防 PID 复用）、PGID 等于记录（防进程组复用）、有效 UID 与 Harness 相同、非 zombie；
  3. `/proc/<pid>/environ` 含精确 `WB_E2E_RUN_ID=<runId>` 与 `WB_E2E_ROLE=<role>`（Chrome helper 亦须继承/验证；不可读/缺失 → 不视为已验证）；
  4. 角色/路径匹配：Go 的 cmdline 含 `-config <runRoot>/config.yaml`，Chrome 主进程含 `--user-data-dir=<runRoot>/profiles/...` 且 helper 的 exe/cmdline/祖先链属于已验证 Chrome 树，Vite 通过 `WB_E2E_ROLE=vite` + runId + 记录端口/cwd/starttime + 监听 socket 归属校验（§4.7），AI stub cmdline 含 `<runRoot>/ai-stub.py` 且 `WB_E2E_ROLE=ai-stub`；进程 PID/PID namespace 与 Harness 约定一致；
  5. 任一项缺失/不匹配、`/proc` 不可读/无法验证、发现 PGID 内有未验证成员 → **不向该 PID/PGID kill**，标记 `suspect/unverified/CLEANUP_FAILED`，仅报告证据并进入人工/VM 清理流程。
- 禁止 `pkill workbench`、`pkill vite`、`pkill chrome`、禁止按端口/进程名/模糊 cmdline 宽匹配杀进程；绝不能误杀现有 `./build/workbench` 或开发 Vite。

### 4.3 只读 Readiness 与实例归属验证（B-01/R2-01 修订）

**原则**：
- **Phase R 的 HTTP 探测请求只读**：Harness 仅发送 `GET`（identity 探针携带 `X-E2E-Nonce` 请求头）；禁止调用 `/api/set-password` 或任何写/初始化 API。
- 后端启动自身写入受 §5.1.2.6 启动顺序约束：**只有 Harness-created 空库身份与只读分类通过后的 fresh bootstrap 单事务 migration/OPEN 可写 schema/状态；既有 DB 只读验证（仅 INITIALIZING/CLOSED 不完整按规则条件写 BROKEN）；`markInterruptedRuns` 仅在状态验证有效 CLOSED 之后、HTTP listener 之前执行**；不得在旧库/状态缺失/损坏/身份不符/迁移版本不符时先迁移/业务更新再判断；所有 fail-closed 判定早于 secret 注册、正常 API/identity、业务恢复和 HTTP listener；任何真实 `data/`/`logs/`/`preview/` 访问仍被禁止（§3/§7）。
- **Phase R（READY_READONLY）**：OS socket↔PID 归属验证（§4.7）+ 进程/配置/DB 文件+连接/WAL/SHM 精确 fd 身份 + 只读 identity 探针 + 服务级只读检查；不调用初始化 API。
- **Phase I（INIT_ALLOWED）**：仅在 Phase R 全部通过后，再次只读核验身份/socket/初始化能力与状态后才允许单发初始化（§5.1）。
- 实例归属证据链 = **Linux OS 独立验证监听 socket↔PID（§4.7）+ `/proc` 进程/配置/DB 连接与 WAL/SHM 精确 fd 集合 + `X-E2E-Nonce` 请求绑定探针**；信任边界见 §4.6；运行期守卫见 §4.8。

#### 4.3.1 实例身份与能力探针（`IMPLEMENTATION PREREQUISITE`）

- **端点**：`GET /api/__e2e/identity`（置于 `/api` 下，便于 Vite 代理转发；仅 GET；仅测试 config 开启；生产默认不注册/404；不读写业务 DB、不创建数据、不返回 token/密码/setupToken/nonce）。
- **请求绑定**：请求必须携带 `X-E2E-Nonce: <nonce>` 请求头；服务端恒定时间比较配置 nonce，缺失/错误返回 404/403 且不泄露 nonce；**响应不回显 nonce**。该端点非鉴权 API，不承担对同 UID/root 恶意进程的安全认证（§4.6）。
- **nonce 生命周期与可见性（R2-01/R2-06）**：
  - Harness 使用密码学安全随机数生成器（建议 `secrets.token_hex(32)`，64 hex）；**每次 run、每次实例启动/重启/端口重试都重新生成**，并同步重写临时 config（`configSha256` 变化）；Harness 控制的旧实例/旧 nonce 不再复用；外部进程以旧 config 重启的旧 nonce 窗口由 IdentityGuard 检测并 fail closed（§3.3/§4.8）；
  - 仅存 Harness 内存 + 临时 `config.yaml`（0600）；仅通过回环 HTTP `X-E2E-Nonce` 请求头发送（不通过 query/body/普通环境变量/命令行/pids.json/日志/artifacts/浏览器内容）；服务器/代理不得记录请求头；诊断/artifacts scrubber 若遇到 nonce 片段一律掩码；
  - 临时 config/pids.json/runRoot 对**同 UID 进程可读**；nonce 仅用于实例请求绑定和新鲜度校验，**不是独立进程认证、不是 socket 归属证明，也不是对恶意本地的安全秘密**；不得声称仅 Harness 和目标持有。
- **配置开关**：仅当临时 config `server.e2e.enabled: true`、`run_id`/`instance_nonce` 非空且 `init_guard: true` 时注册；若 `e2e.enabled=true` 而 `server.host` 非 loopback/为空则服务端启动 fail-fast；生产默认 `DISABLED`/不注册。上述能力均为 `IMPLEMENTATION PREREQUISITE`。
- **响应字段（运行时计算；服务端不得仅回显配置预期值）**：
  ```json
  {
    "identityProtocolVersion": 2,
    "service": "workbench-e2e-identity",
    "runId": "<server.e2e.run_id>",
    "pid": 12345,
    "listenAddress": "127.0.0.1:<backendPort>",
    "configSha256": "<sha256(临时 config 文件内容)>",
    "dbPathHash": "<sha256(nonce + '\n' + 临时 DB 绝对路径)>",
    "startedAt": "<RFC3339Nano>",
    "initGuardProtocolVersion": 1,
    "initGuardEnabled": true,
    "initEndpointState": "OPEN",
    "initStatePersisted": true
  }
  ```
  - `identityProtocolVersion` 必须为 `2`（不匹配即 fail closed）；`initGuardProtocolVersion` 必须为 `1`；`initGuardEnabled` 必须来自实际已初始化并生效的守卫对象/处理器，而非读取 YAML 布尔值；`initEndpointState` 来自服务端运行时权威状态（由已提交持久化 DB 状态驱动；启用 guard 的端点仅暴露合法值 `OPEN|INITIALIZING|CLOSED`，`DISABLED` 仅 guard 未启用且不注册端点；`BROKEN` 为持久化终止失败态但服务端不提供 HTTP/identity；无状态/损坏/不一致时不得以 OPEN 响应）；`initStatePersisted` 仅在对应状态记录已成功持久化并读回后为 `true`（无状态记录/启动初始化失败/BROKEN 时不启动 HTTP/identity）；**上述字段名固定，不提供 `capabilities`/`initState` 等别名/嵌套字段**；
  - `configSha256` 必须由 `main` **一次性读取同一份 config 原始字节**，校验常规文件/0600/显式路径后用该字节完成 HTTP 展示哈希与配置解析（禁止 `config.Load` 回退/另读）；任一读取/解析/哈希不一致、配置发生替换或回退默认值 → 启动 fail closed；`dbPathHash` 基于 nonce 与规范绝对 `database.path` 计算（规范路径无 symlink/`..`、位于 runRoot）；`expected_db_dev/ino`、`expected_db_dir_dev/ino` 必须与 Go 的 dirfd 打开/只读预检/pinned SQLite 连接唯一 main DB fd/WAL/SHM fd 身份交叉验证；Harness 侧独立复算并以 `/proc/<goPid>/fd` 精确集合（main 恰好 1、WAL/SHM 精确、边车锁 inode 不同、无额外 DB 类 fd）核对；不能仅凭服务自报；
  - `runId` 为非秘密关联 ID；允许出现在 config、子进程环境 `WB_E2E_RUN_ID`、pids.json、artifactsRoot 与日志中；`nonce` 不出现在响应中；
  - 若未来不允许新增上述探针/能力字段/状态机，则本 E2E 设计**不得实施**（不能用 setupToken/HTTP 状态码/自报字段替代）；状态为 `UNKNOWN（IMPLEMENTATION PREREQUISITE）`。

#### 4.3.2 Phase R：只读校验步骤

| 步骤 | 检查 | 成功判据 | 失败处理 |
|---|---|---|---|
| R1 | Harness 创建 DB/配置/预检与子进程启动 | Harness 新建 runRoot(0700) 与 data/(0700)（dirfd/`openat` 创建并校验），以 `openat(dataFd,"test.db", O_CREAT/O_EXCL/O_NOFOLLOW,0600)` 独占创建空 DB，记录 `expected_db_dev/ino` 与 `expected_db_dir_dev/ino`，确认 `test.db-wal`/`test.db-shm`/`test.db-journal` 不存在；生成 runRoot 内规范绝对路径临时 config(0600) 并校验 host/port/e2e/run_id/nonce/init_guard/expected DB+dir dev/ino/DB/static/log 路径（无 symlink/硬链接/相对路径）；记录同一原始 config 字节 SHA-256；端口随机未占用；启动 Go（带 `WB_E2E_RUN_ID`/`WB_E2E_ROLE`） | preflight FAIL：不启动后续服务；不接管既有 DB/配置回退（详见 §3.3/§5.1.2） |
| R2 | 进程存活 + DB 文件/连接 fd/WAL/SHM 身份 + **隔离环境 OS socket↔PID 全持有者归属**（§4.7/§5.1.2） | `proc.poll() is None`；PID/starttime/cmdline(`-config <abs>` + 二进制在 runRoot)/cwd/environ(runId/role)/UID 匹配；**Harness 审计 Go `/proc/<goPid>/fd`：指向预期 DB dev/ino 的 fd 恰好 1 个且 link 指向规范 `<runRoot>/data/test.db`（普通/0600/nlink=1）；边车锁 `data/e2e-open.lock` 存在且 inode 与 DB 不同；WAL/SHM 运行期存在时 fd 数量/inode/路径/0600/nlink=1/UID 与 Go 运行期快照逐一匹配；不存在任何其他指向 DB/WAL/SHM/journal 或白名单外常规文件的 fd（禁止“至少一个 fd”/watchdog 满足）**；**隔离环境验证：环境最外层 PID/user/net namespace 与 Harness/目标进程关系明确、`/proc` 可完整枚举且无 hidepid 隐藏、同一可见 PID namespace 内 LISTEN inode 持有者集合恰好为 Go PID**（详见 §4.7.1 环境边界/稳定扫描） | FAIL（含 `db_identity_mismatch`/`db_wal_identity_mismatch`/`socket_ownership_unverifiable`/`ambiguous`/`shared`/权限/解析/环境不支持）：fail closed，不发送身份/写请求；记录脱敏诊断；停止清理 |
| R3 | **只读身份探针直连后端**（带 `X-E2E-Nonce` 头） | `GET http://127.0.0.1:<backendPort>/api/__e2e/identity`（直连数字 IP/端口、禁用代理、带 `X-E2E-Nonce`）返回 HTTP 200 且：<br/>- `identityProtocolVersion==2`、`service=="workbench-e2e-identity"`；<br/>- `runId==本次 runId`、`pid==proc.pid`、`listenAddress=="127.0.0.1:<backendPort>"`；<br/>- `configSha256==SHA256(Harness 生成/服务端解析的同一 config 原始字节)`、`dbPathHash==SHA256(nonce+"\n"+规范 `<runRoot>/data/test.db` 路径)`；<br/>- `startedAt` 合理；响应无 `nonce` 字段；`initGuardProtocolVersion/initGuardEnabled/initEndpointState/initStatePersisted` 合法（OPEN 前要求 OPEN/true；`BROKEN` 不返回 identity）；<br/>- R2 的 DB 文件身份/socket 持有者/进程检查在请求前后各复核一次；**若服务端启动时状态为 BROKEN/数据不一致，必须无法通过 R3（连接失败/拒绝/无 identity）** | FAIL（`identity_mismatch`/`identity_unavailable`/含 nonce/版本字段不符/解析失败）：**不发送任何写请求**；终止清理；仅只读阶段可换新端口 + 新 nonce/config/新 DB 文件重试（最多 3 次） |
| R4 | 服务级只读就绪（仅 identity/socket/DB 身份通过后） | 直连后端 `GET /` 期望 HTTP 200 且 HTML 含 `id="app"`（embed dist）；`GET /api/userinfo` 无 token 期望 HTTP 401 且 JSON `code=40102` | FAIL：服务级异常，不进入初始化 |
| R5 | Mode A Vite 冻结配置/依赖/代理身份 readiness（独立于后端 R1-R4） | 启动前生成 Vite **配置依赖清单**（canonical `vite.config.ts`、递归本地 import、插件、`.env`/mode-specific env、环境变量白名单、node_modules 版本/内容哈希、冻结配置文件本身）并冻结为 runRoot 内只读哈希绑定配置；按 §4.8.1 审计/打包（动态 import/无法解析或运行时惰性读取/插件副作用无法证明 → `UNSUPPORTED` fail closed）；启动 Vite 时加载运行时守卫并验证 Vite LISTEN inode 持有者集合、PID/starttime/cmdline/cwd/environ、冻结配置摘要、代理实例 token、**父目录 watcher 覆盖与心跳/处理截止**；`GET http://127.0.0.1:<vitePort>/` 200 HTML；经 Vite 代理 identity 与直连 R3 完全一致（无 nonce、无别名）；**权威路由清单（Go 实际路由注册表/测试专用只读 route-probe，禁止用通用 OPTIONS 204 充当路由证明）覆盖全部 E2E 使用的 `/api/*` 方法与路径；解析已加载代理规则仅允许 `/api` 前缀→本次 Go；经 Vite 与直连 Go 的 route-probe 元数据/响应签名一致且带当前实例 token** | `vite_readiness_failed`/`vite_dependency_unresolved`/`vite_runtime_guard_unavailable`/`watcher_unreliable`/`vite_socket_ownership_unverifiable`/`vite_config_changed`/`proxy_route_mismatch`/`proxy_identity_mismatch`：不启动浏览器；清理；只读阶段换新端口/新 nonce/config/新 DB 重试最多 3 次（Mode A 关键依赖必须可证明，不得降级） |
| R6 | Mode B | 不启动 Vite；后端 R1-R4（含 DB 文件/连接 fd/WAL/SHM 精确身份）通过；记录期望浏览器访问地址 `http://127.0.0.1:<backendPort>`（每个阶段守卫校验实际 origin 精确等于该地址，不允许 Vite/其他端口） | 地址不符/出现 Vite ⇒ FAIL |
| R7 | 标记 `READY_READONLY` | 不可变快照：role=PID/PGID/starttime/cmdlineHash、Go/Vite/AI stub/Chrome CDP 监听 inode 及持有者集合、network/PID namespace 标识、runId、Harness DB 身份（DB/data dir dev+ino/path）与 Go 唯一 SQLite 物理连接 main fd/WAL fd/SHM fd 证据及边车锁 inode、config 原始字节 SHA-256、Vite 依赖清单/冻结配置摘要/实例 token/已加载代理路由表/权威路由清单/watcher 心跳与代号、`VITE_API_TARGET`、dbPathHash、`identityProtocolVersion/initGuardProtocolVersion/initGuardEnabled/initEndpointState/initStatePersisted`（脱敏无 nonce） | — |

**归属证明要求明确**：
- **独立证据**：监听 socket 持有者由 Linux `/proc/net/tcp`+`tcp6` + 隔离环境全可见 PID `/proc/<pid>/fd` 验证（§4.7）；进程身份由 `/proc` 验证；DB 文件身份由 Harness 独占创建 dev/ino + Go 开库前/后 `/proc/self/fd` 自检 + Harness `/proc/<goPid>/fd` 复核（§5.1.2/§5.1.4）；config 由 Harness/服务端同一原始字节哈希交叉核对；`X-E2E-Nonce` 仅作请求绑定与新鲜度；不得把 `pid/listenAddress/configSha256/dbPathHash` 等自报字段整体描述为独立证明。
- **失败关闭**：DB 文件身份不一致、`/proc` 不可读/格式不符/隔离环境无法保证枚举完整/多监听者/inode 无法映射/工具不可用一律 fail closed/UNSUPPORTED，禁止降级为只信 HTTP 字段或按文件大小猜测。
- **外来/非恶意混淆**：普通端口竞争、其他 Workbench、旧 Harness、错误配置服务在非恶意场景下由 DB 文件/连接 fd 身份+socket 归属+nonce/runId/config/DB 哈希+进程检查拒绝；**恶意同 UID/root 进程不在防御范围**（§4.6），不宣称 nonce/自报字段能抵御。
- **服务重启/端口易主/配置变化**：Harness 不自动重启后端/Vite；任何 PID/starttime/DB fd/socket 持有者/Vite 依赖/实例 token/代理路由/identity 变化立即按 §4.8 退出 RUNNING 进入取消/清理；禁止复用旧端口/旧身份/旧 DB；运行期守卫见 §4.8。

### 4.4 启动超时、失败诊断与 SIGTERM/SIGKILL 清理

- **启动/就绪超时**：`WB_E2E_STARTUP_TIMEOUT` 默认 30s（后端每个阶段独立计时；Vite 独立计时）；若进程提前退出立即失败；失败诊断包含：退出码/信号、`backend.stdout.log`/Vite 日志末尾（脱敏）、`pids.json` 摘要、端口监听归属（只读检查）、`runRoot` 路径、身份校验失败原因（不回显 nonce/setupToken/密码完整值，可掩码）。
- **清理顺序（成功/失败/超时/可捕获信号；R5-06/R6-M07 取消状态机）**：
  1. 任何身份/DB/socket/Vite 配置/路由/identity/子进程退出/watcher 异常触发 → 先进入不可逆 `ABORT_REQUESTED→ABORTED`（失效 epoch/拒绝新写/取消在途 HTTP 与异步回调/重试；CDP 断开不视为页面停止，确认页面停止或强制终止严格归属 Chrome 树），已发未回写请求标 `OUTCOME_UNKNOWN`；不得重试初始化/继续测试/复用 DB/runRoot；仅在取消/清理前安全采集浏览器诊断与后端日志尾部；
  2. 清理对象按 **PID 逐成员验证**（§4.2；优先 `pidfd_send_signal`）：Chrome 主进程及 Chrome 进程组/树内每个成员、Vite、AI stub、Go 后端必须分别满足 runId/role/PID/starttime/cmdline/路径/UID/socket/DB fd/WAL/SHM/namespace 判据；**仅对已验证 PID 发信号**；仅当 PGID 内全部成员逐一验证且 leader 仍存活/starttime 匹配时才允许对完整验证集合/组发信号；发现未验证成员/leader 已死/身份不符时**不 killpg**，只终止已验证 PID 并进入 `CLEANUP_FAILED`。顺序：Chrome（页面未确认停止时强制终止已验证 Chrome 树/组成员；无法确认或存在未验证成员 → CLEANUP_FAILED）→ Vite（Mode A）→ AI stub（若启用）→ Go 后端；每个目标 `SIGTERM` → 等待退出（各 3–5s，总超时可控）→ 仍存活且**重新验证归属仍匹配**才 `SIGKILL` → `wait()` 回收并记录退出码/信号；
  3. 残留验证与结果分流：检查已验证 PID 不存在、已验证 PGID 无残留（不再仅靠 `killpg(pgid,0)` 推断）、本次监听端口/DB fd/WAL/SHM fd 已释放；逐项判断残留/suspect（匹配才清理，不匹配只报告）。**只有所有已验证目标确认退出且无未验证成员/残留/suspect、端口与 DB fd 全部释放**，才判定清理成功 `CLEANUP`→`DESTROYED`；否则进入终止失败报告态 `CLEANUP_FAILED`（不可逆、不可复用），**不得报告“已安全终止/已清理”**，不得进入 DESTROYED 成功摘要；`CLEANUP_FAILED` 保留 runRoot/现场证据（不删除 runRoot）并报告残留 PID/PGID/PID namespace/证据，要求人工或临时 VM 销毁处理；`cleanup.json` 明确 `terminationVerified=false`、`residual`、`outcomeUnknown`、`cleanupStatus=FAILED`；若所有已验证目标已停止/无残留则 `cleanupStatus=CLEAN`；
  4. **仅清理成功（`CLEANUP→DESTROYED`）**：复制脱敏诊断产物（仅失败/取消/OUTCOME_UNKNOWN）到 `artifactsRoot/<runId>`；删除 `runRoot`（DB/WAL/SHM/journal、static、logs、profiles、home、bin、stub、config、pids.json、`e2e-open.lock`）；成功时不保留诊断产物（仅摘要）；已销毁 runRoot/DB 永不复用；写明客户端停止等待≠服务端实际停止执行/在途写不可撤回为残余 UNKNOWN。
- **PGID 清理能力边界（如实声明，不得承诺过度）**：

| 场景 | 能否保证自动清理 | 处理与状态 |
|---|---|---|
| 正常成功/断言失败/超时/可捕获 SIGINT/SIGTERM | 尽力清理并验证；`finally`/trap 覆盖 | 设计目标：清理已归属子进程并校验；若校验失败则 FAIL 并报告；状态 UNKNOWN（待实施验证） |
| 子进程脱离进程组（内部调用 setsid/daemonize） | **不能保证**（PGID 信号覆盖不到） | 约束 Harness 不 daemon 化；通过 `WB_E2E_RUN_ID` + PID/starttime/cmdline 扫描本次残留并报告；需要人工核验；状态 UNKNOWN |
| Harness 被 SIGKILL / CI 强杀/超时 SIGKILL | **不能保证**（Harness 无机会运行清理） | 依赖 CI 临时 VM 销毁或人工按 §4.5 处理；不得宣称自动清理；状态 UNKNOWN |
| 机器崩溃/断电 | **不能保证** | 重启后残留可能仍在；按 §4.5 只读核验流程人工处理；状态 UNKNOWN |
| 清理时匹配到非本次进程 | 校验不通过即**不 kill** | 防止误杀长期工作台/Vite；报告 `suspect` 并保留证据 |

### 4.5 无法自动清理时的安全残留检测与人工处理流程（B-02 修订）

1. **只读检测（不杀进程）**：列出 `artifactsRoot`/`TMPDIR` 下可能残留的 `wb-e2e-*` 目录与 `pids.json`/`cleanup.json`；读取记录：`runId`、role、PID/PGID、starttime、port、configPath、cwd。
2. **逐项核验**（全部满足才可判定属于某次 E2E 残留；任一不满足→不动）：
   - `ps -o pid,ppid,pgid,lstart,args -p <pid>` / `/proc/<pid>/stat` starttime 与记录一致；
   - `/proc/<pid>/environ` 含精确 `WB_E2E_RUN_ID=<runId>`（及 role 标记如适用）；
   - `/proc/<pid>/cmdline` 含对应 `<runRoot>` 路径（Go `-config`、Chrome `--user-data-dir`、AI stub `<runRoot>/ai-stub.py`）；Vite 以 runId 环境 + 记录的端口/cwd/starttime 匹配；
   - 端口归属：若声称需要清理端口，确认监听者 PID 与上述匹配；仅按端口不能判定归属。
3. **人工确认后终止**：只对通过上述核验的具体 PID（如涉及 PGID，必须逐成员核验且无未验证成员）执行 `SIGTERM`→等待→`SIGKILL`；**禁止** `pkill workbench/vite/chrome`、禁止按端口杀、禁止对匹配不确定的进程/PGID 操作；记录操作日志；清理失败/残留保留现场并按 CLEANUP_FAILED 报告。
4. **Suspect 处理**：匹配失败但疑似 E2E 残留（如 cmdline 不符合、environ 不可读）→ 不杀，输出 PID/PGID/证据/可能的 runRoot，等待人工/管理员处理；任何自动 stale 清理器（若未来提供）必须默认**仅报告**，显式 `--confirm <runId>` 才允许按严格判据清理。

### 4.6 威胁模型与信任边界（R2-01）

**安全目标**：在**受信任的本机测试环境**（单一可信用户或 CI 临时 VM/容器，无同权限恶意进程）中，保证 Harness 只连接本次启动的临时 Go 后端/Vite，防止普通端口竞争、陈旧实例、非恶意错误配置服务导致误连或误写真实数据库；所有 HTTP readiness 探测只读，初始化仅对已验证临时 DB、满足运行时能力门控后执行一次。

**明确非目标（不在本 Harness 防御范围）**：
- **恶意同 UID 本地进程**：同 UID 可读取 0700 runRoot 下 0600 config/pids、读取进程环境/cmdline（同 UID 权限）/ptrace 注入/修改文件，可获知 nonce/runId/setupToken 并伪造/劫持服务或代理；本文**不声称** nonce、PID 自报字段、配置哈希或 `/proc` 检查可抵御此类进程。
- **root/管理员权限进程**：可绕过文件权限、ptrace、修改 `/proc`/内核状态、替换二进制，无法在无隔离环境内防御。
- 内核/OS 被攻破、恶意浏览器扩展、同机网络 MITM/iptables 劫持等。

**运行环境要求**：真实 E2E 只能在受信任本机或 **CI 临时（一次性）VM/容器**运行，不部署到共享多用户主机；不得与不可信同 UID 进程共同运行。

| 威胁类别 | 设计立场/结果 | 依据与边界 |
|---|---|---|
| **1. 普通端口竞争** | 防御误连（非恶意） | 随机 loopback 端口 + OS socket↔PID 归属（§4.7）+ `X-E2E-Nonce` 绑定探针 + config/DB 哈希/进程校验；若端口被抢占或 bind 失败，R2/R3 fail closed；只读阶段可换新端口+新 nonce/config 重试，绝不发 POST |
| **2. 同机其他 Workbench 实例** | 防御非恶意混淆 | 现有源码无 `/api/__e2e/identity`（`routes.go:29-46`）→探针失败；即使其他实例有同端点，nonce/runId/configSha/dbPathHash/pid/socket inode 不同 → 拒绝；无进程/socket 归属即中止 |
| **3. 残留旧 Harness 实例** | 防御非恶意误连 | 每 run/每次实例启动新 CSPRNG nonce 且重写 config；旧实例 PID/starttime/socket inode/nonce/configHash/dbPathHash 不匹配 → 拒绝；旧响应/旧 nonce 不复用；运行期守卫检测端口/PID 变化 |
| **4. 非恶意错误配置服务** | 防御非恶意错配 | 配置不同 → configSha/dbPathHash/nonce/socket 全持有者归属不匹配；畸形 config 被预检字段校验拦截不启动；错误的 Vite 代理目标/配置被 Vite 全持有者 socket 归属 + env `VITE_API_TARGET` + `vite.config.ts`/代理配置摘要 + 经代理 identity 比对拒绝 |
| **5. 恶意同 UID 本地进程** | **不防御（明确边界）** | 可读 config/pids（同 UID）、可读进程环境、可 ptrace/伪造本地服务/代理/修改文件；nonce 非安全秘密；Harness 只做 fail closed 证据校验，不承诺隔离；不得共享主机运行不可信进程 |
| **6. root/管理员权限进程** | **不防御（明确边界）** | 可绕过权限与内核观测/注入；需要 OS 隔离（独立容器/VM/独立用户）而非软件 nonce/PID 校验 |

---

### 4.7 监听 socket ↔ PID 独立归属验证方案（R2-01）

**平台基线**：当前测试环境为 Linux（10.1A-1 实测 `linux/amd64`）；使用 Linux `/proc` 接口。macOS/Windows 基线为 `UNKNOWN`（未实现，见下）。

#### 4.7.0 部署边界与可见性前提（R4-H01/R5-04，强制）

- **优先环境与外部前提**：真实 E2E 必须在**独立、临时、一次性的 VM**，或具备**明确 PID/user/net namespace 隔离且不共享 host PID/network namespace 的容器**中运行；环境必须由 CI/runner 独占创建并明确销毁（Harness 内部 `/proc` 无法证明不存在 host/其他 PID namespace 共享 netns 的任务，此前提由 VM/容器运行器/宿主隔离保证，Harness 不能以内部扫描替代）。Harness、Go、Vite、AI stub、Chrome 必须在该隔离环境的约定 namespace 关系内启动并记录：Harness 与 Go/Vite/Chrome 的 `/proc/self/ns/net`、`/proc/self/ns/pid`、`/proc/self/ns/user` 标识以及每个子进程对应 namespace；默认要求**同一 PID namespace + 同一 network namespace**。
- **Harness 可见范围检查（隐藏 PID namespace 边界）**：要求 Harness 位于隔离环境的**最外层 PID namespace**（`/proc/self/ns/pid` 与 `/proc/1/ns/pid` 相同，或 Harness 自身为 PID 1；`/proc/self/ns/net`/`/proc/1/ns/net` 与所有目标一致；不存在 Harness 不可见但共享 netns 的嵌套/兄弟 PID namespace）。对隔离环境内所有可能共享 netns 的进程，Harness 所在 PID namespace 必须能看到其 `/proc/<pid>/fd`；若 Harness 处在嵌套 PID namespace、无法读取 `/proc/1`、`NSpid`/namespace 关系不一致、`/proc` 挂载选项不是 `hidepid=0`、存在不可读候选 PID、或运行器未提供“独占 VM/容器且不共享 host PID/net namespace”的明确保证 → **`UNSUPPORTED`/`UNKNOWN` fail closed**，不运行 E2E；不得将容器内 `/proc` 可见集合当作宿主/其他 namespace 全部进程，也不得降级为只检查目标 PID。
- **证明范围（必须诚实）**：本方案最多证明“**在运行器已保证独占且完整可见的隔离环境内**，目标监听 inode 的所有可见持有者集合恰为目标 PID”；**不能证明**宿主/其他隔离外 PID namespace 中共享同一 netns 的任务、隐藏进程、恶意同 UID/root 进程或内核/root 篡改；无法确认环境能力时不宣称 PASS。§4.6 的信任边界仍适用。
- **平台能力**：仅支持能提供稳定文件身份（dev/ino）、`openat2`/dirfd 不跟随与 `/proc` FD/namespace 可验证性的 Linux 环境；平台/内核不支持这些能力时标 UNSUPPORTED/UNKNOWN，不降低为文件大小/可见 PID 数量检查。

#### 4.7.1 Linux 主方案：`/proc` 直接读取（不依赖外部工具）

1. **监听 socket 识别**（`/proc/net/tcp`，必要时 `/proc/net/tcp6`）：
   - 读取 `/proc/net/tcp`/`tcp6` 行，按 Linux `/proc` 表头字段解析（`local_address` = 第 2 列、`st` = 第 4 列、`inode` = 第 10 列；实际列数以表头为准）：`st=0A` 即 `TCP_LISTEN`；端口按十六进制数值解析（大小写不敏感，不依赖字面大小写）；IPv4 loopback 地址为 `0100007F:<hexPort>`。
   - 扫描两个族中所有 `st=0A` 且端口等于目标的条目：
     - 目标 `127.0.0.1:<port>` 必须存在**且仅存在一个** LISTEN 条目，记录其 `inode`（必须非 0）；
     - 若同一端口还存在其他本地地址/其他族的 LISTEN 条目（含 `::`/IPv6/其他 IPv4）、多个 LISTEN inode 或同一 inode 多条 LISTEN 条目/端口复用 → **fail closed**（`socket_ownership_ambiguous`）；
     - 字段缺失/解析失败/端口未监听/inode 为 0 → fail closed。
2. **socket inode ↔ PID namespace 与全部持有者扫描（R5-04 核心）**：
   - 先按 §4.7.0 校验环境/可见性：比较 Harness、Go、Vite、AI stub、Chrome 的 `/proc/<pid>/ns/net`、`/proc/<pid>/ns/pid`、`/proc/<pid>/ns/user` 的 `stat` device/inode 与 `/proc/<pid>/status` 的 `NSpid`/UID；检查 `/proc` 挂载选项无 hidepid 隐藏；要求同一 network namespace 且所有候选进程都在完整可见的 PID namespace 内；不一致/隐藏/无法确认 → **`socket_ownership_unverifiable`/UNSUPPORTED fail closed**。
   - **稳定快照扫描**（不能宣称单次遍历原子）：枚举当前可见 PID namespace 的全部 `/proc/[0-9]+` PID，固定 PID 集合与每个 PID 的 starttime，遍历所有 `/proc/<pid>/fd/*` 识别 `socket:[<inode>]` 全部持有者；扫描结束后再次枚举同一 PID 集合/starttime/每个进程 FD 持有集合与目标 `/proc/net/tcp`/`tcp6` LISTEN 条目，要求**两次扫描的 PID 集合、进程身份、目标 inode、持有者集合完全一致**；若出现任何 PID 消失（ENOENT）、新 PID 出现、PID 复用/starttime 变化、FD 表不可读、链接无法解析或集合变化 → **重扫（有界）或 fail closed**，不得静默跳过/只检查目标 PID。
   - **允许的持有者集合**：在当前可验证隔离环境内必须恰好是目标 PID（目标自身同一 inode 的多个 fd/dup 允许）；任何其他 PID（子进程、父 Harness、其他服务、fork/dup/FD 继承、共享监听 FD、AI stub/Chrome 非预期进程）持有同一 inode → fail closed（`socket_ownership_shared`）；**不得把“当前可见 PID 集合”当作系统全部进程**；任何不可见 namespace/隐藏进程/无法完整枚举 → fail closed/UNSUPPORTED。
   - `/proc/net/tcp`/`tcp6` 的 inode 与 FD 持有者必须来自同一网络 namespace；记录 `ppid`/cwd/cmdline/UID 辅助确认；监听 socket 与已 accept 连接 socket 的 inode 不同，仅允许 LISTEN inode 持有者集合为 `{目标 PID}`。
   - **检查前后一致性**：在 identity 请求前后、Phase I 前后与关键阶段重新执行稳定快照；若 inode、持有者集合、PID/starttime/namespace、监听地址发生变化 → fail closed；FD 关闭/端口释放后重新绑定表现为 LISTEN 条目/inode/持有者变化，同样 fail closed。
3. **PID/进程身份独立校验**：
   - `/proc/<pid>/stat`：按 Linux `proc_pid_stat(5)` 解析 `comm` 后字段，**starttime 是整体第 22 字段（comm 后第 20 字段，0-based index 19）**，必须与 spawn 后立即记录的值一致；不能再写成“`)` 后第 22 字段”；PID 不存在/字段不足/starttime 不一致 → 视为不存在/被复用，不得复用/终止；
   - `/proc/<pid>/cmdline`（NUL 分隔）：Go 必须含精确 `-config <runRoot>/config.yaml` 且二进制位于 `<runRoot>/bin/workbench`；Chrome 必须含 `--user-data-dir=<runRoot>/profiles/chrome-<test-id>`；AI stub 含 `<runRoot>/ai-stub.py`；Vite 包含 vite 可执行文件路径；
   - `/proc/<pid>/cwd` 真实路径：Go/AI stub/Chrome 为 `<runRoot>`，Vite 为 `<repo>/frontend`；
   - `/proc/<pid>/environ`（NUL 分隔）：必须含精确 `WB_E2E_RUN_ID=<runId>` 与 `WB_E2E_ROLE=<预期角色>`；Vite 还必须含精确 `VITE_API_TARGET=http://127.0.0.1:<backendPort>`（确认代理目标为本次后端，不接受外部继承值）；
   - 校验 `/proc/<pid>/fd` 权限/目标进程有效 UID 与 Harness 运行用户一致（不匹配按不可验证 fail closed）；PID 退出/僵尸/starttime 变化立即判定实例失效；`exec` 后 cmdline/exe 变化但 starttime 保留时必须按角色/路径/身份重新校验，失败 fail closed。
4. **Go / Vite / AI stub / Chrome CDP 分别验证（不得相互替代/不得宽泛放行）**：
   - Go 后端：验证 `127.0.0.1:<backendPort>` LISTEN inode 全持有者集合恰好为 Go PID；同时按 §5.1.2/§5.1.4 校验 Harness 创建 DB/data 目录身份、Go `/proc/<goPid>/fd` 中**预期 DB dev/ino 的 fd 恰好 1 个**（无 watchdog；边车锁 inode 独立）、WAL/SHM fd 与运行期快照精确一致、`PRAGMA database_list`/规范路径一致；Go 未打开正确 DB 文件、extra DB fd、WAL/SHM 身份不符 → `db_identity_mismatch`/`db_wal_identity_mismatch` fail closed；
   - Vite（Mode A）：验证 `127.0.0.1:<vitePort>` LISTEN inode 全持有者集合恰好为 Vite PID；校验进程 cmdline/cwd/environ、**冻结配置依赖清单/摘要（含冻结文件本身）**、运行时守卫可用/无违规、代理路由清单仅允许 `/api`→本次 Go、实例 token、父目录 watcher 健康/心跳与权威路由清单（§4.8.1）；Mode A 经 Vite 代理 identity/路由探针与直连后端完全一致且不包含 nonce；Vite 即使 PID 不变，只要内部 server 重启导致代理中间件/实例 token/路由规则/监听 inode/持有者集合变化，或配置依赖/环境摘要变化、动态 import/惰性读取/插件副作用/绕过守卫、`VITE_API_TARGET` 变化、代理响应不一致 → fail closed/UNSUPPORTED；不能仅依赖 identity 单端点；
   - AI stub（local-stub）：验证 `127.0.0.1:<stubPort>` LISTEN inode 全持有者集合恰好为 AI stub PID；校验 cmdline/env/cwd；禁止其他 PID 持有；
   - Chrome CDP（多进程允许规则必须明确，不能假设单 PID）：验证 `127.0.0.1:<cdpPort>`（`--remote-debugging-port`）LISTEN inode 持有者集合必须非空且**恰好等于 Harness 在 CDP 连接前记录的 `cdpAllowedHolders`**（记录每项 `{pid,starttime,role,uid,pidNs,netNs,exe路径/哈希,cmdlineHash,parentChain}`）。默认 `cdpAllowedHolders={Chrome 主 PID}`；仅当实际持有者不是主 PID 时，才允许把持有者加入允许集合，但必须同时满足：是已验证 Chrome 主 PID 的后代（`/proc/<pid>/stat` PPID 链逐级可验证且中间进程均存活/同一 runId）、同一 UID/PID+net namespace、`/proc/<pid>/exe` 为本次记录的 Chrome 二进制、cmdline 为 Chrome helper（含 `--type=...`）、`/proc/<pid>/environ` 含精确 `WB_E2E_RUN_ID=<runId>` 与 `WB_E2E_ROLE=chrome`、cwd=runRoot、非 zombie；任一条件缺失/无法读取或持有者含非 Chrome 树 PID → **`UNSUPPORTED`/`cdp_ownership_unverifiable` fail closed，不连接 CDP**。CDP 连接前/后及每次 guard 重验持有者集合与 `cdpAllowedHolders` 完全一致、PID/starttime/exe/树关系未变；任何新增/消失/替换/多持有者不匹配 → fail closed；校验 Chrome 主 cmdline `--user-data-dir`/env/cwd；
   - Mode B：不启动 Vite；验证 Go 后端 LISTEN inode 持有者集合恰好为 Go PID、DB 文件身份；记录期望浏览器 origin `http://127.0.0.1:<backendPort>`，在浏览器启动后及每个关键阶段校验实际页面 origin/URL 精确为该地址（不得为其他端口/Vite）；若出现 Vite/其他 origin → fail closed。
5. **`ss` 的角色**：Linux `ss -ltnp 'sport = :<port>'` 只能作为**辅助交叉核对**，**不得作为唯一权威或 `/proc` 不可用时的降级替代**；主证据仍为隔离环境校验 + `/proc/net/tcp`/`tcp6` + 隔离环境可见 PID FD 稳定双扫 + `/proc/<pid>`/DB fd 校验；若 `ss` 不可用/输出格式不同/与主证据冲突 → 主证据缺失或任何分歧一律 fail closed。

#### 4.7.2 权限不足、工具不可用、输出格式/平台不支持（全部 fail closed）

| 情况 | 处理 |
|---|---|
| `/proc` 未挂载/不可读、`/proc/net/tcp`/`tcp6` 读取失败/格式变化/解析异常 | `socket_ownership_unverifiable`：**fail closed**，不发送身份/初始化请求，中止并清理 |
| 隔离环境不满足：`hidepid`/`/proc` 隐藏、非独立 namespace、Harness/Go/Vite/Chrome namespace 不一致、无法完整枚举同 netns 全部可见进程 | `UNSUPPORTED`/`socket_ownership_unverifiable` **fail closed**；不运行依赖该证明的 E2E，不得以“当前可见集合即全部”放行 |
| 全 PID 枚举/`/proc/<pid>/fd` 权限不足、读取失败、信息不完整、候选进程不可判定；扫描期间 PID 消失/新增/starttime 变化/稳定快照不一致 | fail closed（`socket_ownership_unverifiable`）或幂等有界重扫后仍不一致则终止；绝不退化为只检查目标 PID；不降级信任 HTTP 自报 `pid/listenAddress`；不使用 `sudo` 提权 |
| 任一非目标 PID（含子进程/父进程/fork/dup/FD 继承/共享监听 FD/非预期 AI stub 或 CDP 持有者）持有同一 LISTEN inode | fail closed（`socket_ownership_shared`）；目标 PID 自身多个 fd/dup 可接受，但不允许出现其他 PID 持有者；AI stub/Go/Vite/CDP 各自独立验证 |
| 同端口存在多个 LISTEN 条目/多个 inode/其他地址或 IPv6 监听者 | fail closed（`socket_ownership_ambiguous`） |
| `/proc/<pid>/environ` 不可读或缺少 runId/role/`VITE_API_TARGET`，或 UID 不匹配 | fail closed |
| `/proc/<pid>/stat`/cmdline/cwd 读取失败或 PID/starttime 不匹配、字段不足/comm 解析失败；exec 后身份不匹配 | fail closed，不重试旧 PID，不按旧 PGID kill |
| network/PID namespace 无法确认或与 Harness 不一致；PID namespace 与进程可见性不一致 | fail closed（`socket_ownership_unverifiable`） |
| Go 进程 FD 中不存在 Harness 创建的 DB 文件身份（dev/ino）、预期 DB fd 数量不是恰好 1 个、出现 DB watchdog/额外 DB 类 fd、或 WAL/SHM 身份/权限/fd 不一致 | `db_identity_mismatch`/`db_wal_identity_mismatch` fail closed；不发送初始化请求 |
| Chrome CDP 持有者集合与 `cdpAllowedHolders` 不一致、非 Chrome 树/缺少 runId/role/exe/ns 验证或无法枚举 | `UNSUPPORTED`/`cdp_ownership_unverifiable` fail closed；不连接 CDP |
| `ss` 不可用/格式不兼容/与 `/proc` 主证据冲突 | 主证据 `/proc` 缺失或任何分歧 → fail closed；`ss` 永不作为唯一依据 |
| macOS / Windows 当前无 `/proc`/稳定 dev+ino+FD 可见性能力 | **UNKNOWN/不支持当前基线**：不能提供同等独立 DB/socket↔PID 验证；未来需以原生 API 实现并同样 fail closed；在实现前 Harness 在这些平台应直接报 UNKNOWN/fail closed，不得降级为自报字段/大小检查 |

#### 4.7.3 端口竞争、PID 重用、重启与检查时序竞态

- **端口竞争/释放窗口**：随机端口由 OS 分配后存在释放→子进程 bind 的 TOCTOU；因此启动后必须等 R2 进程存活 + 隔离环境稳定快照（LISTEN inode 全持有者恰好 Go PID）+ DB 文件身份通过才允许发送 identity 探测；若子进程 bind 失败退出、监听不属于目标 PID、出现其他持有者/inode 变化或端口被重新绑定 → fail closed；只读阶段允许以新端口 + 新 nonce/config（新 configSha）+ 新 Harness-created DB 重试，最多 3 次；进入 Phase I/浏览器后不再换端口重试。
- **PID 重用/进程消失/exec**：记录 PID + starttime（精确字段）并每次重验；进程已死、zombie、starttime 变化、PID 不存在（ENOENT）、cmdline/cwd/environ/UID/持有者集合不匹配即判定非本次进程；不按旧 PID/PGID 杀、不发送请求。`exec` 保留 PID/starttime 但改变 cmdline/可执行文件，必须校验角色/路径/二进制身份。starttime 为 clock ticks，理论上同一 tick 内 PID 重用极小概率；辅以 cmdline/cwd/environ runId/role、PID/network namespace、UID 与 LISTEN inode 全持有者集合降低风险，极端同 tick 重用/不可读进程列入 UNKNOWN/残余风险。
- **FD 关闭/继承/共享/非原子扫描**：fork/dup/FD 继承/共享监听 FD/新 PID 在扫描期间创建或在读取某 PID 目录后出现、FD 关闭/进程消失，均可能使单次遍历遗漏持有者；按 §4.7.1 使用稳定双扫（PID 集合/starttime/持有者集合一致）并在任何 ENOENT/新 PID/不可读/集合变化时有界重扫或 fail closed，不得静默跳过。任何时刻目标 LISTEN inode 消失、出现非目标 PID 持有者或同端口新 LISTEN 条目 → 立即 fail closed；运行期在 guard/请求前后重新执行稳定快照；不宣称能撤销已进入内核/服务端的连接。
- **服务重启/端口变化**：Harness 不自动重启；PID/starttime/DB 文件身份/打开 fd/socket inode/持有者集合/config 字节摘要/Vite 依赖/实例 token/代理路由/identity 任一变化 → 立即按 §4.8 取消状态机中止并清理；旧 nonce/config/DB 不再使用；下一轮为全新 runRoot/新 Harness 创建 DB 实例（外部进程以旧 config 重启的旧 nonce 窗口由 guard 检测后 fail closed，见 §3.3/§4.8 与 R3-L01）。
- **检查时序与残余 TOCTOU**：在发送 identity 请求前后、Phase I 前后、每个关键测试阶段前/写请求前后执行稳定快照并校验 LISTEN inode 持有者集合、namespace、进程/DB 文件身份；若响应前后 inode/持有者集合/PID/starttime/DB fd/config 摘要发生任何变化 → fail closed。**残余 TOCTOU**：即使采用稳定双扫，OS 检查与 HTTP/CDP 请求真正发送之间、请求已发出在途、以及进程可在扫描完成后瞬间 fork/dup/继承 FD，仍存在无法原子消除的窗口（无原子全局 freeze/无 FD 传递协议）；在受信任隔离临时 VM/容器且恶意同 UID/root 不在威胁模型内的前提下，由稳定扫描 + 事件 watcher + 写前后 guard + 取消状态机 + fail closed 缓解；该残余风险及“可见 PID namespace 之外不可证明”均标 `UNKNOWN`，不声称绝对无竞态。

---

### 4.8 运行期身份守卫、Vite 冻结验证与统一取消状态机（R2-01/R3-H02/R4-H04/H05/R5-05/06）

- **归属**：由 Harness 内部 `IdentityGuard` 实现；不新增 PetRuntime/PetLayer 或第二套业务调度循环；不引入高频轮询/持续 rAF。IdentityGuard 负责触发不可逆取消状态机（§4.8.2），不直接修改业务模块。
- **子进程退出 watcher（事件驱动）**：为 Go、Vite、AI stub、Chrome 注册退出监控；唯一所有者管理每子进程 `Popen`/wait，避免多 wait/SIGCHLD 消费者竞争；优先 `pidfd_open`+`select/poll`，否则每子进程阻塞 wait 线程或统一 `SIGCHLD`/`waitpid` 事件唤醒 control pipe 触发取消；若事件机制不可用，标 `UNKNOWN（无即时退出事件）` 且 Mode A/要求即时监控的验收不得 PASS，不得用阶段轮询冒充。watcher 触发进入 `ABORT_REQUESTED`/`ABORTED`。Mode A 另必须有覆盖依赖清单父目录/冻结配置的可靠文件 watcher（含心跳/处理截止/看门狗；不可用则 preflight UNSUPPORTED，见 §4.8.1）。
- **`guard()` 核验内容**（任一失败进入取消状态机，先核验再允许下一写请求）：
  1. **进程/namespace 身份**：子进程存活（非 zombie）、PID/starttime（整体第 22 字段/comm 后 index 19）、cmdline/cwd/environ（runId/role/UID/Vite `VITE_API_TARGET`）与快照一致；按 §4.7.0 校验隔离环境/最外层 PID+net+user namespace/`/proc` 可见性并重验稳定快照；PID/进程消失/exec 后不匹配 fail closed；
  2. **DB 文件/连接 fd/WAL/SHM 精确身份**：Harness `/proc/<goPid>/fd` 中指向 `expected_db_dev/ino` 的 main DB fd **恰好 1 个**且 link 指向规范 `<runRoot>/data/test.db`（普通/0600/nlink=1），无 DB watchdog/额外 DB 类 fd；边车锁 `data/e2e-open.lock` fd 存在且 inode 与 DB 不同；WAL/SHM 运行期 fd 数量/路径/`(dev,ino)`/0600/nlink=1/UID 与 Go 运行期快照及 §5.1.2.3 精确一致；任何额外/缺失/替换/inode 或 fd 变化 → `db_identity_mismatch`/`db_wal_identity_mismatch` fail closed；
  3. **socket 全持有者归属（分别独立）**：Go、Vite、AI stub、Chrome CDP 的 LISTEN inode 在隔离环境稳定快照中持有者集合分别满足 §4.7.1 明确规则（Chrome CDP 必须等于 `cdpAllowedHolders`；不得相互替代/不能仅查 identity）；出现其他可见 PID/隐藏环境/namespace 不一致/inode/地址变化即 fail closed；
  4. **配置与 Vite 运行期守卫**：Go 临时 config 原始字节 SHA-256 与快照一致（同一字节解析/加载）；Mode A 校验 §4.8.1 依赖清单/冻结配置摘要/运行时守卫状态与无违规/watcher 覆盖与心跳/实例 token/权威路由探针/经代理与直连 identity 一致，动态 import/惰性读取/插件副作用/额外路由/守卫失效 → fail closed/UNSUPPORTED；Mode B 校验 Go 归属、DB 身份与浏览器 origin；
  5. **identity 运行时状态与 CLOSED 完整性契约**：直连 identity 核验协议/守卫版本、`initGuardEnabled/initEndpointState/initStatePersisted` 与运行时快照一致；Phase I 前必须 `OPEN/persisted=true`；成功后必须 `CLOSED/persisted=true`；`BROKEN` 不提供 identity；任何状态倒退/字段不符/无法读取即取消。**管理员/初始组织/成员/状态完整性由服务端 `ValidateClosedInitTx` 与运行时快照保证；Harness 不从 identity 读取不存在的 admin/org 字段，初始化后用真实 `/api/userinfo` 核对初始管理员/组织/角色（只读，不直接访问 DB）**；
  6. **浏览器 origin**：Mode A `http://127.0.0.1:<vitePort>`；Mode B `http://127.0.0.1:<backendPort>`；不得出现非预期 origin/端口/Vite；
  7. **写入前后**：任何 Harness 写 API/造数/初始化请求发送前执行完整 guard 并携带当前 epoch；响应后再次 guard；guard/epoch 失败不得发送后续写请求；底层 HTTP/CDP 发送函数必须自行检查取消状态与 epoch（防绕过）。
- **触发点**：spawn 后/Phase R 前；Phase I 发送前/响应后；Vite 启动/ready 前；每个测试/关键阶段前；任何写 API 前后；子进程退出/Vite watcher 事件/异常信号；浏览器测试 CDP 等待循环检查取消状态并响应连接关闭；不做高频 identity 轮询/rAF（Vite watcher 独立看门狗为低频率，用于活性而非身份轮询）。

#### 4.8.1 Vite 配置依赖清单、冻结配置、运行时守卫、路由覆盖与 watcher 活性（R4-H04/R5-M06/R6-M06）

- **依赖清单生成（启动前、确定性、不可解析即拒绝）**：
  1. Harness 以规范路径定位 `frontend/vite.config.ts`，计算原始字节 SHA-256；通过确定性 bundler/loader 追踪（esbuild metafile/Node loader 等，Phase 0 验证）生成闭合依赖图，递归包含所有静态本地/绝对 import、被执行的本地配置/插件/代理配置文件、node_modules 包名+版本+lockfile/内容哈希；任何动态 `import()`/`require()`、运行时未知文件/网络读取、无法静态解析的插件副作用、无法纳入清单的配置来源 → **Mode A `UNSUPPORTED`/fail closed**（preflight 不启动浏览器/不运行测试），不得仅记作可运行的诊断模式。
  2. 覆盖 Vite 默认环境文件：实际 `envDir`（默认 `<repo>/frontend`）的 `.env`、`.env.local`、`.env.<mode>`、`.env.<mode>.local`（不存在也记 absent）；记录配置/插件读取的环境变量白名单（至少 `VITE_API_TARGET` 与所有 proxy/路由变量），Vite 子进程只获清洗白名单环境；禁止未列入环境变量/外部 `.env` 注入。
  3. 生成 `viteConfigManifest`：有序规范路径/类型/哈希或 absent、解析依赖图、mode/envDir、环境变量摘要、Vite/Node 版本、代理路由规则摘要、**冻结配置文件本身路径/哈希**；清单哈希写入快照/脱敏日志。
- **冻结配置与运行时守卫（R6-M06）**：
  - Harness 将解析后的实际配置（原配置+本地依赖+Harness 注入的**测试专用代理守卫插件**+**运行时守卫 preload**）打包为 runRoot 内只读冻结配置/guard 文件并记录 SHA-256；Vite 以 `--config <冻结配置>` 启动；运行期读取的配置字节即哈希绑定字节。冻结配置/guard 文件本身纳入 manifest、guard 重算与父目录 watcher 覆盖。
  - **运行时守卫（Phase 0 实现，不可用则 Mode A UNSUPPORTED/fail closed）**：Vite 子进程通过 Node `--import`/等价受支持 preload 加载 `vite-runtime-guard.mjs`；守卫在配置加载后冻结/保护 `server.proxy`/目标/rewrite 与已加载路由配置，阻止并记录任何运行时动态 import（含 worker 内）、清单外文件读取、子进程/外部网络访问、代理/路由配置改写，违规时向 Harness 控制通道发送 sentinel/终止 Vite；Harness 监测 sentinel/退出/日志违规并立即 `ABORT_REQUESTED→ABORTED`。Phase 0 必须验证所用 Node/Vite 版本能强制覆盖 ESM/CJS/插件路径；无法证明/守卫失效 → `UNSUPPORTED` fail closed（不得以“阶段检查代替运行时守卫”放行）。**Vite 自身必需子进程/Worker 允许清单（R7-H03）**：当前 Vite 5.4.21 `dep-BK3b2jBa.js:19,29,36,19520,19684` 与 esbuild 0.21.5 `esbuild/lib/main.js:1975,2097-2101` 会 `child_process.spawn` 启动 esbuild service 并使用 `node:worker_threads` Worker。必须显式允许且逐项验证该 esbuild 子进程（可执行 realpath 在 `frontend/node_modules/.pnpm/esbuild@0.21.5/node_modules/esbuild/bin/esbuild` 或 `@esbuild/linux-x64/.../bin/esbuild`、PPID=Vite PID、同 `WB_E2E_RUN_ID`/`WB_E2E_ROLE`/UID/cwd、argv 含 `--service=0.21.5 --ping`、exe hash）和 Worker（创建源为 esbuild `main.js`、workerData.esbuildVersion=0.21.5、同进程树/UID/runId/role）；任何其他 `spawn/exec/execSync/fork/Worker` 或动态 import 记录并 abort。Worker 必须继承同一 guard sentinel 和收窄 fs/import allowlist（Node `module.register`/Worker `execArgv` 或等价机制），worker 内不能读取清单外文件或再创建子进程。Phase 0 若不能证明 Worker/子进程覆盖与允许清单身份 → Mode A `UNSUPPORTED`，不得关闭守卫；Vite Windows-only `exec(net use)`/macOS-only `execSync(ps ...)` 在 Linux 基线前置断言不触发。恶意同 UID 篡改不在威胁模型内；本守卫检测非恶意配置/插件漂移，不宣称绝对内存不可变。
  - 代理守卫插件：仅允许 `/api` 前缀代理到精确 `http://127.0.0.1:<backendPort>`，禁止其他 target/rewrite/路径特例/自定义 proxy bypass；记录解析后的完整代理路由表（前缀/目标/rewrite/changeOrigin 等）供 Harness 核对；任何不在声明表内的 `/api/*` 请求直接 503/fail closed（不得落到 Vite HTML/其他 target）；为所有经 Vite 代理的 `/api/*` 响应注入 `X-Workbench-E2E-Vite-Instance: <instanceToken>`。
  - `GET /__e2e/vite-identity`：**明确只做 `X-E2E-Nonce` 存在性/格式（64 hex）校验，不校验 nonce 值**（Vite 未获知 nonce，保持 nonce 可见性边界）；响应 `{instanceToken, configDigest, proxyRoutes, guardStatus, watcherHeartbeat, startedAt}` 不含 nonce；该端点仅辅助就绪/快照，**不单独作为实例或身份证明**；Harness 实际依赖 OS socket/PID/冻结配置摘要/响应头 token/权威路由探针与 guard/watcher 状态。
  - **能/不能证明**：token/摘要/守卫能证明经本次冻结插件实例处理、代理目标/路由符合声明、守卫未报告违规；**不能证明** Vite 在保留同一插件/token/路由行为下的任意内存变化或同 token 内部重启；若内部重启替换插件/中间件/监听身份/token/路由则探针/响应头/OS 校验必须失败；无法区分的同行为内部重启标 `UNKNOWN`，不得假设内部重启必改 PID/inode。
- **全 `/api/*` 路由覆盖（权威清单 + 只读探针；禁止通用 OPTIONS 冒充）**：
  - Phase 0 在 Go 增加 nonce 保护的只读端点 `GET /api/__e2e/routes`（返回实际注册的 `/api` 路由 `{method, pathPattern, handlerID}` 与 `routeSetHash`；不读业务 DB/不写）及 `GET /api/__e2e/route-probe?method=&path=`（按 Iris 实际路由表做**只匹配不执行 handler/不访问 DB/无副作用**的匹配，返回 `{matchedPattern,routeID,method,probeSignature}`）；两者均需 `X-E2E-Nonce` 常量时间校验、响应不回显 nonce。 **R7-M06 可执行契约**：routeID = 规范化排序后的 `(method, pathPattern, routeName/MainHandlerName)` 的 SHA-256 前 16 十六进制；routeSetHash = 对所有 `GetRoutesReadOnly()` 中 `Path` 以 `/api` 开头且 `IsOnline()` 的路由按 `(method,pathPattern,routeID)` 字典序序列化 JSON 后的 SHA-256；`route-probe` 必须基于 `ctx.Application().GetRoutesReadOnly()`（Iris `context.Application` 暴露 `GetRouteReadOnly/GetRoutesReadOnly`；`core/router/api_builder.go:1106-1115`）按 `method+concrete path` 做模式匹配并返回 `matchedPattern/routeID`，**禁止执行 handler 或访问 DB**；参数化 pattern 的 concrete path 由 Harness 内置规则生成（`{id:uint64}`→`1`、`{id:int}`→`1`、`{token}`→`e2e-probe-token`，string/path param 用非空常量），并固定测试向量（如 `GET /api/tasks/1` 对应 `/api/tasks/{id}`）。Iris `RouteExists(ctx,method,path)`（`core/router/handler.go:697`）仅返回 bool，不够返回 matchedPattern/routeID；Phase 0 必须对 Go 自身列表/探测结果做交叉校验，排序缺失/字段缺失/路由列表变化立即 fail closed。
  - Harness 交叉校验 `/api/__e2e/routes` 与源码级路由清单/Phase0 测试常量，得到完整 E2E 路由清单；对清单中每个 method/pattern 生成 concrete path 探针，分别经 Vite 与直连 Go 比较 routeID/matchedPattern/状态/响应签名与实例 token 响应头；全部一致才通过。**禁止仅用无副作用 OPTIONS/无 token 无效请求充当路由覆盖证明**：当前 Go CORS 中间件对任意 `/api/` 前缀 OPTIONS 直接返回 204（`internal/server/middleware.go:98-105`），不能证明具体路由映射到 Go；Phase R 不发送业务写请求。清单缺失/探针不一致/出现清单外 `/api/*` 处理/落到 Vite 页面/无实例 token → fail closed/UNSUPPORTED。
- **运行期 watcher 与活性证明（不得 fallback 通过 AC-28）**：
  - 事件驱动 watcher 监听**依赖清单中所有文件（含冻结配置/guard 文件、.env）的父目录**，维护目录 watch 覆盖集合（启动时与清单父目录逐项核对）；覆盖原子替换（rename）、重命名、删除、重建、目录变更；事件后重新 arm watch/重建 coverage 并完整重算清单哈希；每次 guard/写请求前后仍完整重算冻结配置/清单/环境摘要并执行路由探针，不把 watcher 当唯一证明。
  - **活性/可靠性**：watcher 必须有单调事件序号、最近处理时间/心跳与独立低频率看门狗（独立线程/进程 + timerfd/条件变量/受控心跳，非高频 identity 轮询）；Harness 监控 watcher 线程/进程存活、inotify 队列溢出/IN_IGNORED/EPOLLERR/读取失败/事件处理超时/心跳缺失/覆盖集合缺失；任何丢失/溢出/超时/挂起/失效 → 立即 `ABORT_REQUESTED→ABORTED`；启动时无法建立覆盖完整且可证明活性的 watcher → Mode A preflight `UNSUPPORTED`/fail closed（不得仅在诊断模式运行/不得标 AC-28 PASS）。事件处理期间/之后任何摘要/路由/token/覆盖变化立即进入取消状态机。
- `guard()` 在写请求前、Phase I 前后与关键阶段重新验证冻结配置/依赖清单/运行时守卫状态/watcher 心跳与覆盖/实例 token/权威路由探针/经代理 identity 与直连 identity；不能在身份不确定时继续使用旧端口/旧代理/旧 token。

#### 4.8.2 统一取消/abort 状态机与 `OUTCOME_UNKNOWN`（R5-06/R6-M07）

| 状态 | 进入条件 | 必须行为 | 允许的后续操作 |
|---|---|---|---|
| **RUNNING** | 启动/就绪通过且无 abort 触发 | 正常执行；每项操作持有当前 `epoch`；底层发送前校验 `RUNNING`+epoch | 按阶段/guard 执行测试；写请求需 guard+epoch |
| **ABORT_REQUESTED** | 任一身份/DB fd/WAL 或 SHM/socket/Vite 配置/路由/守卫/watcher/identity/origin/子进程退出/超时/用户取消触发；同步设置，**不可逆** | 立即失效当前 epoch/禁止新写请求和 CDP 写操作；取消/中断在途 HTTP、CDP 等待、异步任务/重试/延迟步骤；标记取消原因；进入 ABORTED 流程 | 仅允许取消动作与进入 ABORTED；禁止启动新步骤/重试/写请求 |
| **ABORTED** | ABORT_REQUESTED 完成取消动作（或超时强制） | 所有尚未发送 HTTP/CDP 写请求（含异步回调/重试/timer）被拒绝；阻塞请求以显式超时+`shutdown(SHUT_RDWR)`+close/可取消 transport 中断；CDP 断开不停止页面 JS/timer/fetch/后续回调，必须确认页面停止或**强制终止严格归属本轮 runId 的 Chrome 进程树/验证成员**（不能仅关闭 WebSocket 声称停止）；已发未回写请求标记 `OUTCOME_UNKNOWN`；不自动恢复 RUNNING | 仅允许进入 CLEANUP |
| **CLEANUP** | ABORTED 或正常/失败测试结束进入 | 按 §4.2/§4.4 **逐 PID 逐成员验证**后终止已验证的本轮进程与端口；禁止终止任何未验证进程/PGID 成员；采集脱敏诊断；确认所有目标退出、无残留/suspect、端口/DB fd/WAL/SHM 释放 | 全部验证清理完成进入 `DESTROYED`（clean）；任一目标未停止/残留/未验证/无法确认 → 进入 `CLEANUP_FAILED` |
| **DESTROYED** | CLEANUP 已完整验证所有目标退出且无残留/suspect | 删除 runRoot/DB/WAL/SHM/journal/边车锁/配置/profile；本轮不可复用；输出真实终止摘要（区分测试 FAIL 与清理 CLEAN） | 终止进程/流程；不得回到 RUNNING 或复用 DB |
| **CLEANUP_FAILED** | CLEANUP 任一步失败、存在未验证成员/残留/suspect、无法确认页面/Chrome/服务端停止、OUTCOME_UNKNOWN 对应的服务端仍在执行未被排除 | **终止失败态（不可逆）**：不得报告“已安全终止/已清理”；不得声称服务端写已停止/回滚；保留 runRoot/现场证据（不删除 runRoot），报告 `cleanupStatus=FAILED`、`terminationVerified=false`、residual/suspect PID/PGID/namespace/证据与尚未终止的 OUTCOME_UNKNOWN；不自动返回 RUNNING/不重试/不复用；要求人工或一次性 VM 销毁环境 | 仅允许人工核验/VM 销毁；不得进入 DESTROYED 成功摘要、不得继续测试 |

- **底层取消强制**：
  1. 所有 HTTP 客户端/写请求（初始化、造数、测试 API）通过统一 `send_with_epoch()`：发送前与响应后检查不可逆状态+epoch；`ABORT_REQUESTED/ABORTED` 后直接拒绝且不发包；异步任务/回调/重试/延迟步骤必须捕获/校验 epoch，禁止 fire-and-forget 绕过；
  2. HTTP 阻塞请求必须有明确 timeout 并登记可取消句柄；取消时对 socket `shutdown(SHUT_RDWR)` 再 close（或使用可取消 async 客户端），等待工作线程/任务退出；不能用“关闭连接池”一般性声称阻塞 read 必醒；
  3. CDP/页面：关闭 WebSocket/连接只表示停止 CDP 等待；**不能视为页面停止**，页面内 JS、timer、fetch/XHR 与后续回调仍可能继续执行/发请求；abort 时必须通过 CDP 尝试停止/关闭页面并在限定时间内验证目标页面/Chrome 是否停止；无法确认页面已停止（含 JS/timer/fetch/回调仍活动）→ 必须强制终止本轮严格归属的 Chrome 树/验证成员（逐成员按 §4.2 验证 runId/role/PID/starttime/exe/UID/namespace；无法验证或无有效目标 → CLEANUP_FAILED）；未确认页面停止/未终止全部已验证 Chrome 目标前不得进入清理完成；
  4. **`OUTCOME_UNKNOWN`**：任何已发送但未收到可信完整响应的写请求（尤其 `/api/set-password`、`POST /api/admin/users`、任务/业务写、初始化）必须记录为 `OUTCOME_UNKNOWN`（method/路径/请求 ID，脱敏）；**不得重试初始化、不得继续当前/后续测试、不得复用该数据库/runRoot**；必须进入 ABORT/CLEANUP；即使稍后收到响应也不能继续使用该实例。若清理验证所有已验证服务端进程已停止/无残留 → 可 CLEANUP→DESTROYED（报告测试失败/OUTCOME_UNKNOWN + 清理 CLEAN）；若仍有任何服务端可能执行/残留/未验证 → CLEANUP_FAILED（保留 runRoot，报告未终止/残余 UNKNOWN）；
  5. **客户端停止等待≠服务端停止执行**：关闭客户端连接/取消等待/关闭 CDP 不保证服务端或页面停止工作；已到达服务端/内核的写请求可能继续执行/已提交；本设计通过单次临时 DB/私有 runRoot/不重试/销毁环境限制影响，此窗口标 `UNKNOWN` 残余风险；不得声称服务端已取消或回滚。
- **严格归属清理**：CLEANUP 只终止经本轮 runId+WB_E2E_ROLE+PID/starttime+cmdline/exe/path/UID/socket/DB fd/WAL+SHM/namespace 逐项验证的 PID；PGID 成员同样逐项验证，禁止仅凭 leader 宽杀；不匹配/无法验证/残留者进入 `CLEANUP_FAILED`，绝不按端口/名称/旧 PGID 宽杀。
- **剩余风险**：OS/DB/socket 检查与请求发送间 TOCTOU、Vite watcher 事件延迟/不可检测的同 token 内部重启、已入服务端/浏览器在途写、清理失败时残余进程/服务端仍可能运行、恶意同 UID/root 均不可完全消除；标 `UNKNOWN`，不宣称绝对安全；`CLEANUP_FAILED` 不报告安全终止。

---

## 5. 认证与数据准备方案（B-04 / R2-02 修订）

### 5.1 初始化阶段（与 readiness 严格分离；R2-02 修订）

**初始化前置状态**：只有 Phase R 全部通过并标记 `READY_READONLY`，且 Phase I 入口通过以下全部运行时能力门控（§5.1.1）后，才允许执行初始化；初始化不是 readiness 的一部分，不出现在只读探针或 GET 检查中。

#### 5.1.1 服务端运行时能力门控（`IMPLEMENTATION PREREQUISITE`；R3-B01/H01/H02/R5-01/R6）

Harness 在调用 `/api/set-password` **之前**必须读取身份运行时响应并逐项验证（任一不满足**禁止调用**，fail closed）：
1. `identityProtocolVersion == 2`、`service == "workbench-e2e-identity"`；响应不含 nonce/未定义别名；
2. `initGuardProtocolVersion == 1`（满足要求版本）；
3. `initGuardEnabled === true`（由服务端实际已初始化并生效的守卫处理器返回，**不得仅依据 config 中 `init_guard: true` 判断**）；
4. `initEndpointState === "OPEN"` 且 `initStatePersisted === true`（服务端只有在 Harness 创建并身份验证的 DB 已通过受控 bootstrap 事务持久化 `OPEN/fresh_bootstrap=1` 时才可报告；缺失/损坏/不一致/BROKEN 状态必须拒绝启动/不提供 identity，不得报告 OPEN）；
5. **DB 文件/连接 fd/WAL/SHM 精确身份通过**：Harness 创建记录 `(expected_db_dev,expected_db_ino)`、`expected_db_dir_dev/ino`、规范路径；Go 以 dirfd/`openat2` + 启动窗口唯一 SQLite 连接只读预检，实际 main DB fd 恰好 1 个且 `st_dev/st_ino`/规范路径匹配，WAL/SHM 由授权后的同一 SQLite 物理连接生成并具有精确 `(dev,ino)`/路径/0600/nlink=1/UID/fd 记录；Harness 独立 `/proc/<goPid>/fd` 精确集合核对（无 DB watchdog/额外 DB 类 fd，边车锁 inode 独立；禁止“至少一个 fd”）；`dbPathHash`（规范路径）复算一致且位于本次 runRoot；任何不一致/无法验证 fail closed；
6. 服务端监听 socket 的 LISTEN inode 在隔离环境稳定快照中持有者集合恰好为本次 Go PID（§4.7 验证通过，含环境/最外层 namespace/可见性/稳定双扫/stat 精确字段）、PID/starttime/runId/role/UID 与快照一致；
7. Mode A 若启用：Vite 冻结配置依赖清单/摘要/运行时守卫状态/watcher 覆盖与心跳/实例 token/权威路由清单与 route-probe 通过 §4.8.1（动态 import/惰性读取/插件副作用/额外路由/守卫或 watcher 失效 → UNSUPPORTED/fail closed），经 Vite 代理 identity 与直连后端完全一致（含 `identityProtocolVersion/service/runId/pid/listenAddress/configSha256/dbPathHash/startedAt/initGuardProtocolVersion/initGuardEnabled/initEndpointState/initStatePersisted`，无 nonce，无未定义别名），Vite LISTEN 持有者恰好 Vite PID；Mode B 校验 Go 归属/DB 身份及浏览器实际 origin。

**现有源码不具备上述能力**（`routes.go` 无 identity/route probe、`server.go:321-420` 无初始化守卫/状态机/CLOSED 持久化、setupToken 仅配置非空时校验、无事务感知 DB API/无文件身份验证、`db.Open` 直接 migrate+`markInterruptedRuns`；已有空密码激活分支 `server.go:347-375`；见 §1）。这些必须作为服务端实施前置在 Phase 0 新增并验收；**未完成前 Harness 必须拒绝进入任何实际 E2E 初始化流程**（状态 `UNKNOWN（IMPLEMENTATION PREREQUISITE）`），不得以“文档已声明”替代运行时门控。

#### 5.1.2 初始化状态机、Verified DB 打开/身份、启动顺序与事务 API（服务端实施前置；R4/R5/R6）

**状态机（含终止失败态 `BROKEN`）**：`DISABLED → OPEN → INITIALIZING → CLOSED`，另有不可恢复终止失败态 **`BROKEN`**；`DISABLED` 仅在 guard 未启用时存在（生产默认不注册 identity/guard）；`OPEN/INITIALIZING/CLOSED/BROKEN` 由持久化记录驱动，禁止“无状态记录→OPEN”。**`BROKEN` 语义**：本轮初始化/恢复无法证明完整（INITIALIZING 遗留、部分数据、CLOSED 数据不一致、状态损坏但可记录等）时进入的终止失败态；持久化后仅用于离线取证，**不提供 HTTP/identity/初始化/正常 API**，不得被自动修复为 OPEN/CLOSED、不得复用该 DB/runRoot；只能销毁 runRoot 新建实例。`CLOSED` 仅表示**管理员、初始组织及初始化状态均完整验证通过**，不等于“流程停止”。本节所有新能力均为 **未来服务端实施前置（`UNKNOWN（IMPLEMENTATION PREREQUISITE）`）**；当前源码 `internal/db/db.go:136-160` 的 `db.Open` 同时执行 `migrate()` 与 `markInterruptedRuns()`，**guard 启用路径禁止直接调用它**。

**身份层次（必须分别验证，禁止互相替代）**：

| 层次 | 对象 | 验证方式 | 失败处理 |
|---|---|---|---|
| 路径/目录身份 | runRoot、`data/`、`test.db` 路径 | Harness 创建 + Go `openat2`/逐级 dirfd `openat` 不跟随符号链接，fstat 目录/文件 dev+ino/nlink/UID/0600/类型 | fail closed/UNSUPPORTED，不打开 SQLite |
| SQLite 打开对象 | 实际被 SQLite 打开的数据库文件 | `file:` URI + `mode=rw`（禁止普通路径 DSN）；打开前文件已存在；实际 fd 身份 + `PRAGMA database_list` 路径 | `db_identity_mismatch`/`sqlite_open_unsupported`，不监听/无 identity |
| SQLite connection fd | S2-S5 启动窗口或运行期唯一物理连接实际使用的底层 fd | 开库前/后 `/proc/self/fd` 快照差集 + 预期 dev/ino + 规范路径；启动窗口期间恰好 1 个；运行期 `singleOpenConnector` 强制 `MaxOpenConns(1)` 单开池，同一物理连接 fd 保持稳定且 fstat/dev+ino/path 与启动快照一致 | 0/>1/不匹配/额外 DB fd → fail closed/UNSUPPORTED；运行期 fd 变化/重连 → `db_connection_lost` fail closed |
| WAL/SHM 文件与 fd | `test.db-wal`/`test.db-shm` | 仅在身份验证授权后由同一连接生成；dirfd fstatat 无跟随 + `/proc/self/fd` 精确 inode/路径/0600/nlink/UID + `PRAGMA journal_mode` | 预存在/缺失/替换/inode 变化/多 fd → fail closed/UNSUPPORTED |
| 身份复核前写入 | DB/WAL/SHM/journal/header | 初始 DSN 无 `_journal_mode` + `_query_only=1`；预检前后 stat/目录项不变；任何变化立即拒绝 | `db_preflight_wrote` fail closed；无 HTTP/identity/API |

**5.1.2.1 SQLite 实际打开语义、无创建证明与连接 fd 归属（R5-H01/H02；R6-01/02）**

**驱动事实（`github.com/mattn/go-sqlite3 v1.14.53`，`go.mod:9`，本地 module 源码只读核对）**：
- **普通路径 DSN**（当前 `internal/db/db.go:146` 的 `dbPath?_journal_mode=...` 风格）：`SQLiteDriver.Open` 在 `sqlite3.go:1762-1764` 对非 `file:` 前缀 DSN 直接 `dsn = dsn[:pos]` **剥离全部 `?` 后查询参数**；随后 `:1775-1776` 调用 `_sqlite3_open_v2` 时**始终 OR 上 `SQLITE_OPEN_READWRITE|SQLITE_OPEN_CREATE`**。因此普通路径追加 `mode=rw` 不会传给 SQLite，仍会创建缺失文件，**禁止用于 OpenVerified**。
- **`file:` URI DSN**：以 `file:` 开头时驱动保留查询参数并传入 `SQLITE_OPEN_URI`（`sqlite3.go:63-67` 在可用时加 URI 标志）；SQLite URI 规范（`sqlite3-binding.c:4254-4260`）规定 `mode=rw` 为“read-write (but not create)”；但驱动仍传 `SQLITE_OPEN_CREATE` 标志，设计**不得只凭规范假设**，必须由 Phase 0 的缺失路径/替换路径实测证明“不创建”；若实际驱动/平台/SQLite 版本不能保证缺失路径失败且不创建新文件 → 标 `UNSUPPORTED` 并 fail closed，不得降级普通路径 DSN。
- **`_journal_mode=WAL` 时序**：`SQLiteDriver.Open` 解析 `_journal_mode` 后在连接初始化中执行 `PRAGMA journal_mode = <mode>;`（`sqlite3.go:2029`），发生在 Go 执行任何查询/身份复核**之前**；它可创建 WAL/SHM 并写数据库头/日志模式。**OpenVerified DSN 禁止包含 `_journal_mode`**；当前 `db.Open` 的 DSN 不得用于 guard 启用启动。
- **`_txlock=immediate`**：驱动 `sqlite3.go:1459-1469` 将 `_txlock=immediate` 映射为 `BEGIN IMMEDIATE`，R5-03 与 R6 的事务 API 使用该参数；Phase 0 仍需验证 `BeginTx` 实际语句和锁行为。
- **实际处理顺序（Phase 0 必须按此核对/测试）**：`SQLiteDriver.Open` 先 `url.ParseQuery` 解析 DSN 参数（含 `_txlock`/`_journal_mode`/`_query_only` 等）→ 对非 `file:` DSN 剥离查询参数 → 调用 `_sqlite3_open_v2`（始终带 `SQLITE_OPEN_READWRITE|SQLITE_OPEN_CREATE`）→ SQLite URI 处理 `mode=rw` → 驱动在连接初始化阶段执行配置的 PRAGMA（`sqlite3.go:2013-2018` 的 `_foreign_keys` → `PRAGMA foreign_keys=1`；`:2027-2032` 的 `_journal_mode` 会写库/建 WAL/SHM；`:2041-2046` 的 `_query_only=1` 仅设置连接级只读）→ 返回 `driver.Conn`。因此 OpenVerified 必须使用 `file:` URI、**省略所有有写副作用的 PRAGMA 参数（尤其 `_journal_mode`）**、以 `_query_only=1` 建立只读连接，并在任何数据写入前完成下文 fd/文件身份复核。

**OpenVerified DSN 与连接约束（Phase 0 实现）**：
1. 仅使用绝对 `/` 规范路径的百分号编码 `file:` URI：
   `file:<encoded /<runRoot>/data/test.db>?mode=rw&_query_only=1&_txlock=immediate&_busy_timeout=5000`
   不得包含 `_journal_mode`、`_foreign_keys`、`mode=rwc`、相对路径或未编码 `?`/`#`/`%`；不得使用 `os.Open`/`sql.Open` 之外的路径打开 SQLite。`file:` URI 的缺失路径行为、已有文件身份行为、`mode=rw` 与驱动 `SQLITE_OPEN_CREATE` 的组合行为都必须有自动化测试；不满足则 `UNSUPPORTED` fail closed。
2. **单一物理连接与受控连接生命周期（R7-H01 修订）**：guard 模式用 `singleOpenConnector`/同等的受控 `driver.Driver` 包装建立 `*sql.DB`（`SetMaxOpenConns(1)`、`SetMaxIdleConns(1)`、`SetConnMaxLifetime(0)`、`SetConnMaxIdleTime(0)`）；该 wrapper 只把 DSN 交给一次底层 `SQLiteDriver.Open`，对第二次连接请求返回 `db_second_connection_forbidden`，不自动重连。**S2-S5 启动验证窗口**：`db.Conn(ctx)` 取出唯一 `*sql.Conn` 并保留为启动期 pinned conn（S2 只读预检、S3 分类、S4 bootstrap/条件写 BROKEN 均经它）；**S5 全部通过后必须 `pinnedConn.Close()` 将该连接归还单开池**，随后正常服务期的所有 DB 方法继续经 `db.DB`（不再永久持有 `*sql.Conn`；`db.DB` 只持有一个物理连接，因 `MaxOpenConns(1)` 且 wrapper 拒绝第二连接）。若 S5 失败则保持打开用于诊断/回滚后退出。整个启动窗口与运行期禁止第二物理连接、`sql.DB` 池取新连接、驱动重建 fd、额外 DB/WAL/SHM/journal fd；连接关闭/返回坏连接/被驱动重建 → `db_connection_lost`，当前进程不可逆 fail closed/abort，不得静默重连。`SetMaxOpenConns(1)` **不是**跨进程锁/事务保证；跨进程仍由 SQLite `BEGIN IMMEDIATE` + 条件 CAS 保证。
3. **只读预检与连接级 PRAGMA 生命周期（R8-H01/H02 修订）**：
   - **S2/S3 只读阶段**：建立 pinned 连接后只执行 `PRAGMA database_list`、`PRAGMA query_only`、`PRAGMA foreign_keys`、`PRAGMA journal_mode`、`SELECT 1`（不得建表/写入）；要求 `query_only=1`、`foreign_keys=0`（普通 build 默认）、`journal_mode` 与已记录/已授权状态一致、`database_list` main 路径规范等于 `<runRoot>/data/test.db`。预检前后比较 DB 文件 `size/mtime/ctime` 与目录项集合（含 `-wal`/`-shm`/`-journal`）；任何变化 → `db_preflight_wrote` fail closed。
   - **S4 授权写前的共同复位**：所有启动期允许写 DB 的分支（FRESH bootstrap、INITIALIZING/CLOSED 不完整条件写 BROKEN）必须先在同一 pinned `*sql.Conn` 上执行 `PRAGMA query_only=0` 并读回 0，再执行任何 DDL/`PRAGMA journal_mode`/状态 UPDATE；否则 SQLite 的 `SQLITE_QueryOnly` 标志会让写语句返回 `SQLITE_READONLY`（`sqlite3-binding.c:100545-100554`）。连接级 `PRAGMA query_only` 不因 `*sql.Conn.Close()` 归还池而复位（go-sqlite3 无 `SessionResetter`），故 S5.5 前必须再次读回 0。
   - **FRESH migration 的 FK 开关**：`BootstrapFresh` 在 `BEGIN IMMEDIATE` **之前**（自动提交状态）执行 `PRAGMA foreign_keys=OFF` 并读回 0；SQLite `PRAGMA foreign_keys` 在事务内是 no-op（`sqlite3-binding.c:146481-146485`，`internal/db/migrate.go:48-50` 注释），事务内不得再切 FK；提交成功后（仍同一 pinned conn）执行 `PRAGMA foreign_keys=ON` 读回 1，再执行 `PRAGMA foreign_key_check`（无返回行）与所有 `ValidateClosedInitTx` 类完整性校验。此后运行期 FK 必须保持 1。
   - **S5.5 复位与归还**：`pinnedConn.Close()` 前读回 `query_only=0`、`foreign_keys=1`、`journal_mode=wal`；记录到启动诊断，任一不符 fail closed；`conn.Close()` 只把同一物理连接归还单开池，不关闭 `*sql.DB`，也不重置 PRAGMA。
4. **连接 fd 归属（R6-02）**：
   - **不保留 DB watchdog fd**：Go 在完成 `openat2/dirfd` 路径文件身份探测后**立即关闭**探测 DB fd，只保留 `data/e2e-open.lock` 边车锁 fd；边车锁由 Go 以 `openat(dataFd, "e2e-open.lock", O_CREAT|O_EXCL|O_NOFOLLOW|O_CLOEXEC, 0600)` 创建并 `flock(LOCK_EX|LOCK_NB)`，路径/身份固定独立于 DB，其 dev/ino 必须不等于 `expected_db_dev/ino`，**不参与 DB fd 归属证明**。若无法创建/加锁/验证 → fail closed/UNSUPPORTED。
   - **打开前后快照与直接归属证据**：在 `sql.Open`/建立 pinned 连接前读取 `/proc/self/fd` 基线（确认无任何 fd 指向预期 DB dev/ino，也无 WAL/SHM/journal fd）；建立连接并执行只读预检后再次读取 `/proc/self/fd`，收集所有目标为常规文件且 `(st_dev, st_ino)==expected_db_dev/ino` 的 fd：必须**恰好 1 个**、为新出现 fd、link 指向规范 DB 路径、fstat 为常规 nlink=1 UID=0600；同时要求无任何 WAL/SHM/journal fd（此阶段尚未授权 WAL）；记录 `{sqliteMainFd, st_dev, st_ino, canonicalPath}`。除 `/proc` 差集外，Phase 0 必须通过 `sql.Conn.Raw` 取得底层 `*sqlite3.SQLiteConn` 并做 **`GetFilename("main")` 路径校验 + fd 直读/`VFS` 实测**；若驱动 API 不能提供可核验的物理 fd，必须实现 `xOpen` 记录 `(fd,path,dev,ino,flags)` 的受控 VFS。**验收以 `(sqlite3*, fd, dev, ino, path)` 实测为准**；仅有 `/proc` 差集/路径时明确判 `PARTIAL`，不得声称“已证明唯一 SQLite 连接”。0 个 / >1 个 / 目标不一致 / 额外 DB 类 fd / 无法读取 `/proc/self/fd` / 无法取到连接 fd → `db_identity_mismatch` 或 `UNSUPPORTED` fail closed，不得声称 PASS。
   - **绑定关系**：pinned 连接建立后，guard 模式禁止任何其他代码打开 DB/WAL/SHM/journal 或创建 SQLite 连接；连接 fd 必须持续存在且每次 guard 重验（fd 关闭/变化/新增/重建 → abort）。Go 自检使用“基线差集 + 唯一 pinned 连接 + `PRAGMA database_list` + dev/ino/路径”关联；Harness 独立复核不依赖 Go 自报 fd 号：读取 `/proc/<goPid>/fd`，要求预期 DB dev/ino 的 fd 恰好 1 个、WAL/SHM 集合与运行期快照精确一致、边车锁 fd 独立且 inode 不同、任何其他常规文件 fd 不在 Phase 0 白名单（stdio 日志、边车锁、SQLite main/WAL/SHM）内 → `db_identity_mismatch` fail closed/UNSUPPORTED。**任何 watchdog/边车 fd 若与 DB dev/ino 相同或导致“至少一个 fd 匹配”歧义，必须拒绝**；禁止再使用 R5 的“至少一个打开 fd”判据。

**专用连接打开流程与全库访问模型（R7-H01 修订）**：
- 本设计采用 **启动期专用连接流程 + 运行期 singleOpenConnector 单开池**：`OpenVerified` 是 guard 模式下唯一允许打开 SQLite 的入口，返回 `VerifiedDB{db *sql.DB, conn *sql.Conn, mainFd RecordedFd, walShm Snapshot, queryOnly bool}`；S2-S5 启动验证/分类/bootstrap 使用 pinned `conn`/DBTX；S5.5 归还后 Phase I 的 Step A/B 由 `DB.conn.BeginTx` 得到同一物理连接上的唯一 `*sql.Tx`。**S5 完成后按 R7-H01 归还 pinned `*sql.Conn`**：调用 `conn.Close()`，`db.DB` 仍持有唯一物理连接（`MaxOpenConns(1)`/`MaxIdleConns(1)`、`SetConnMaxLifetime(0)`、`singleOpenConnector` 拒绝第二连接）；所有既有 `*db.DB` 方法继续经 `d.conn *sql.DB` 使用该同一物理连接，无需把 181 个 DB 方法全部改成 DBTX，也不产生“MaxOpenConns(1) 被 pinned conn 占满导致业务阻塞”的死锁。`OpenVerified` 同时把 `DB.conn` 指向该同一个 `*sql.DB`，不暴露旧 `db.Open`。任何违反单开池的第二次底层 `Open`、连接池取新连接、`db.Close`/重连、驱动重建 fd、额外 DB/WAL/SHM/journal fd 一律 `db_connection_lost`/`db_identity_mismatch` fail closed（不可自动重连/降级）。
- **全库 DB 访问合同（Phase 0 必须逐项验收）**：① `*db.DB` 保留既有导出方法签名和 `d.conn` 用法，不要求 181 个方法改为 DBTX；② `db.DB` 的 `conn` 必须是 guard 模式 `OpenVerified` 返回的 `singleOpenConnector` `*sql.DB`，禁止任何包内重新 `sql.Open`/`db.Close`；③ `LoadOrCreateSecret` 等正常业务方法继续使用 `d.conn`（运行期唯一物理连接）；④ `server.New` 拆分后先 `NewAssembleOnly` 只装配，所有写库/清理操作统一归 `RunStartupRecovery`/`RunPostInitRecovery`，在 S5 之后经同一 `DB` 执行；⑤ Phase 0 用 `go list`/AST grep 审计所有 `sql.Open` 与 `OpenVerified` 入口，确认生产路径只有一次底层 `SQLiteDriver.Open`；⑥ 并发请求经 `database/sql` 的 `MaxOpenConns(1)` 串行排队，不承诺多 reader 并发；需要并发读必须另行设计，不在本阶段。
- **若现有驱动 API 无法满足无创建/只读预检/fd 归属**：必须实现 Phase 0 受控 **专用 SQLite VFS/驱动封装**（不改变生产默认路径，仅 guard 启用）：通过 `sqlite3_vfs`/CGO 或受控 driver 封装仅允许 `xOpen` 打开 Harness 记录/Go 预打开的同私有目录单一 DB/WAL/SHM，记录实际 `(fd, path, dev, ino, flags)` 并拒绝任何未知 `xOpen`/`xDelete`/`xAccess`/journal/WAL 创建路径；接口为 `VerifiedOpen(req VerifiedOpenRequest) (mk, identity, error)`，其中请求含 CanonicalPath/ExpectedDBDevIno/ExpectedDirDevIno/QueryOnly/ExpectedWALSHM，身份结果必须与 `PRAGMA database_list`/Harness `/proc` 精确集合交叉一致；VFS/driver 无法实现或无法由 Harness 独立复核 → `sqlite_open_unsupported`/`UNSUPPORTED` fail closed。**禁止仅以 0700 目录、0 字节、`mode=rw` 文案替代打开语义证明**。
- **R8-M02：`sqlitevec.Auto()` / FTS5 的进程级前置**：`OpenVerified` 的 `sql.Open`/任何 `SQLiteDriver.Open` 之前必须 `sqlitevec.Auto()` 只调用一次（`internal/db/db.go:144`、`internal/sqlitevec/vec.go:25-29`），并检查 `sqlite3_auto_extension` 的返回值（当前 `Auto()` 无返回值，Phase 0 需改为返回 error 或提供 `AutoChecked()`；失败 → `sqlite_open_unsupported`）；断言进程内 `Auto` 调用计数==1、禁止 `db.Open` 或额外 `sql.Open` 再次注册。`-tags sqlite_fts5`（`Makefile:15`）编译期启用 FTS5，`sqlitevec` 的 `vec0` 是 CGO 静态 auto-extension；两者都必须在同一物理连接首个 open 前可用。

**5.1.2.2 文件/目录路径绑定、父目录 dirfd 与 TOCTOU（R5-M01；R6-01）**

1. **Harness 创建（Python dirfd）**：`mkdtemp` 得到 runRoot 后 `realpath` 校验不在仓库 `data/logs/preview`；以 `O_DIRECTORY|O_NOFOLLOW|O_CLOEXEC` 打开 runRoot、`openat`/`mkdirat` 创建并打开 `data/`（0700，验证 fstat UID/0700/dev/ino）；以 `openat(dataFd, "test.db", O_CREAT|O_EXCL|O_NOFOLLOW|O_CLOEXEC, 0600)` 创建空 DB；`fstat` 确认普通/nlink=1/UID、0600、size=0，记录 `expected_db_dev/ino`、`expected_db_dir_dev/ino`；确认 `test.db-wal/-shm/-journal` 不存在；将 `expected_db_dev/ino`、`expected_db_dir_dev/ino` 与规范绝对 `database.path` 写入临时 config(0600)，记录 config 原始字节 SHA-256。预存在/非空/符号链接/硬链接/目录不可验证 → preflight FAIL。
2. **Go 文件路径绑定**：显式 config 同一字节解析；校验路径位于 runRoot、无相对/`..`；从可信根使用 `openat2(..., {O_PATH|O_DIRECTORY|O_NOFOLLOW, RESOLVE_NO_SYMLINKS|RESOLVE_BENEATH})` 逐级打开 runRoot/data，或逐级 `openat(O_PATH|O_DIRECTORY|O_NOFOLLOW)` 并 fstat 每一级目录；要求 data 目录 fstat `(dev,ino)==expected_db_dir_dev/ino`、UID=当前、mode 0700；以 `openat(dataFd, "test.db", O_RDWR|O_NOFOLLOW|O_CLOEXEC)` 打开探测 fd，fstat 校验 DB `(dev,ino)==expected_db_dev/ino`、普通/nlink=1/UID/0600/大小（fresh 候选必须 0；既有 OPEN/CLOSED 可非零，但必须进入只读分类验证）、无 WAL/SHM/journal；校验后立即关闭探测 fd（不持有 DB watchdog fd）。`openat2`/目录 fd 不可用/不满足 → `UNSUPPORTED`/fail closed，不退回仅字符串/`O_NOFOLLOW` 最终组件按路径打开。
3. **替换/竞争边界**：路径探测与 SQLite `file:` URI 打开之间仍存在非原子窗口；SQLite 连接建立后的 fd 差集+dev/ino+规范路径+父目录 dev/ino 校验会拒绝任何替换结果；预检只读（`_query_only=1`、无 WAL/journal PRAGMA）确保在身份验证完成前不写入。恶意同 UID 替换/内核 TOCTOU 不在防御范围（§4.6），残余窗口标 `UNKNOWN`；单靠“位于 0700 目录/大小 0/`mode=rw`”不构成证明。

**5.1.2.3 WAL/SHM 身份、权限、创建者与生命周期（R5-M02；R6-01/R7-M01）**

- **预检分类（R7-M01 修订）**：Harness 创建后确认 `test.db-wal`、`test.db-shm`、`test.db-journal` 不存在；但打开既有合法 `OPEN/CLOSED` 时 S2 必须先记录（不是拒绝）已存在的 WAL/SHM/Journal 目录项与 `(dev,ino,nlink,UID,mode)`。**S2 对 fresh 候选要求三者不存在；对既有 DB 只做只读记录并要求后续 S3 分类后采用的值与记录一致**。若 fresh 候选/身份不符出现预存 WAL/SHM/journal 或已授权 WAL 前创建 → `db_preflight_wrote` fail closed。不能用 S2 的“无 WAL/SHM”一条适用于所有 DB。
- **`query_only=1` 的真实边界**：`PRAGMA query_only=1` 只禁止 SQL 写入，不阻止 SQLite VFS 在打开 WAL 库时通过 `O_RDWR|O_CREAT|O_NOFOLLOW` 打开/创建 `-shm`（`sqlite3-binding.c:45686-45699`）。因此 S2 需通过前后目录项/stat 差分确认“未创建/修改”；若 `query_only`/普通 VFS 无法保证既有 DB 读取不创建 shm，则必须在 Phase 0 使用 `readonly_shm=1`/受控 VFS 或将该路径标 `UNSUPPORTED`；本设计不假设 `query_only` 等于内核级只读。
- **禁止预创建/预存在**：fresh 路径 Harness 创建后确认 `test.db-wal`、`test.db-shm`、`test.db-journal` 不存在；OpenVerified 预检阶段也不得创建它们（预检后目录项/stat 检查）。
- **授权后创建（R8-H01/H02 修订）**：仅在文件/连接身份验证通过且分类授权写后，先在 pinned 连接上 `PRAGMA query_only=0` 读回 0；FRESH 分支再在自动提交状态执行 `PRAGMA foreign_keys=OFF` 读回 0、`PRAGMA journal_mode=WAL` 读回 `'wal'`（验证 WAL/SHM 身份）；提交 bootstrap 后恢复 `PRAGMA foreign_keys=ON` 读回 1，`PRAGMA foreign_key_check` 无返回行。既有合法 DB 读取 `PRAGMA journal_mode` 必须为 `'wal'`（否则 fail closed/UNSUPPORTED，不自动改日志模式），S5.5 统一恢复 `query_only=0`/`foreign_keys=ON`。`PRAGMA foreign_keys` 在事务内是 no-op，WAL 切换与 FK 开关键必须在事务外执行，**绝不通过 DSN `_journal_mode`/`_foreign_keys` 在验证前执行**。
- **权限**：Go 在打开 SQLite 前设置进程 `umask 0077`（或等价受控机制），使 SQLite 创建 WAL/SHM 为 0600；创建后用 `dataFd` 的 `fstatat(..., AT_SYMLINK_NOFOLLOW)` 验证 `test.db-wal`/`test.db-shm` 为常规文件、nlink=1、UID=当前、mode=0600、位于 expected data 目录；模式不符/无法确保 → `UNSUPPORTED` fail closed。
- **绑定与运行期复核**：在 WAL 启用并执行一次授权读写后，记录 `/proc/self/fd` 中恰好 1 个 main DB fd、1 个 WAL fd、1 个 SHM fd 各自 `(fd, dev, ino, canonicalPath)`，并与 `PRAGMA database_list`/`PRAGMA journal_mode='wal'`/目录 stat 交叉一致；无多余 journal/WAL/SHM/DB fd。Harness 独立用 `/proc/<goPid>/fd` 验证 `{mainDev/Ino}` 恰好 1 个、WAL/SHM fd 与运行期记录精确一致、路径在 data 目录、无其他 DB 类常规 fd；不一致/无法读取 → `db_wal_identity_mismatch`/`db_identity_mismatch` fail closed。
- **生命周期与异常**：WAL/SHM 只属于该唯一物理连接与当前 runRoot（S2-S5 经 pinned conn，S5 后经同一 singleOpenConnector 单开池 `*sql.DB`）；运行期任何 WAL/SHM 消失/新出现/被替换/inode 变化/fd 数量变化/额外 DB 文件打开 → 立即 `ABORT_REQUESTED→ABORTED`（§4.8），不自动重新接受；若 SQLite 在正常 checkpoint/事务过程中会合法关闭/重建 WAL/SHM fd，Phase 0 必须实测：无法保持稳定身份则标 `UNSUPPORTED` fail closed（不得放宽为只查目录/大小）。既有 DB 若 WAL/SHM 缺失或预检需创建 SHM 才能读取 → fail closed/`UNSUPPORTED`，不自动新建；清理/关闭后由 runRoot 销毁删除（不单独保留 WAL/SHM）。

**5.1.2.4 状态表 schema、只读分类/崩溃恢复矩阵与 CLOSED 完整性（R5-M03；R6-03）**

**状态表 schema（Phase 0 固定，建议名 `e2e_init_state`）**：单行 `id INTEGER PRIMARY KEY CHECK(id=1)`；`state TEXT NOT NULL CHECK(state IN ('OPEN','INITIALIZING','CLOSED','BROKEN'))`；`protocol_version INTEGER NOT NULL CHECK(protocol_version=1)`；`fresh_bootstrap INTEGER NOT NULL CHECK(fresh_bootstrap=1)`；`db_dev INTEGER NOT NULL`、`db_ino INTEGER NOT NULL`（等于 Harness 创建/预期身份）；`initial_org_id INTEGER`、`initial_admin_user_id INTEGER`（仅 CLOSED 必须非空正数；**修正约束**：`CHECK(state IN ('OPEN','INITIALIZING','BROKEN') OR (initial_org_id IS NOT NULL AND initial_org_id>0 AND initial_admin_user_id IS NOT NULL AND initial_admin_user_id>0))` 与 `CHECK(state IN ('CLOSED','BROKEN') OR (initial_org_id IS NULL AND initial_admin_user_id IS NULL))`；CLOSED→BROKEN 的条件 UPDATE 必须同时把两个 initial ID 置 NULL 或按该收紧约束执行，不能让旧 IDs 阻止 BROKEN）**；`updated_at TEXT NOT NULL`；运行时合法计数：`SELECT COUNT(*) FROM e2e_init_state` 必须等于 1（0 行仅允许 fresh bootstrap 路径；>1、额外列/架构不符、未知值/版本/乱码/读取失败 → fail closed，不静默修复）。业务表清单覆盖所有非元数据表且逐表记录；**白名单/种子规则**：元数据白名单仅 `schema_migrations`/`schema_sha256`/`app_secrets`/`e2e_init_state`（以及 SQLite 内部 `sqlite_*`/FTS5 shadow 表，按前缀和显式清单排除），**`roles` 是迁移种子表，fresh bootstrap 后允许恰好 3 行 (1,'admin'), (2,'user'), (3,'org_admin')**；其余业务表（除 `roles`/白名单）`COUNT(*)==0`；`schema_migrations` 只保存 `version/dirty`，**checksum 由独立的 `schema_sha256(version INTEGER, sha256 TEXT)` 表保存，白名单表允许其单行且不算业务数据；`schema_sha256` 值必须等于 §5.1.2.8 定义的 31 个 `*.up.sql` 无分隔符原样字节拼接的 SHA-256，不得声称 golang-migrate 原生表有 checksum**；`schema_migrations.version` 必须为最终版本 31、`dirty=0`、无部分 migration 记录；`schema_sha256` 表在 `BootstrapFresh` 单事务内创建并写入，`roles` 3 行来自 000001 的 `INSERT INTO roles`，`BootstrapFresh` 不再重复写 roles。

**CLOSED 完整性不变量与 Tx 查询接口（R6-M03）**：
- **校验分两段（R6-H02 修正）**：`ValidateClosedInitDataTx(ctx, q DBTX) error` 在 Step B 写 CLOSED 之前运行，允许 state 为 `INITIALIZING` 并检查初始管理员/初始组织/成员关系/状态字段（此时不要求 state='CLOSED'）；`ValidateClosedInitTx(ctx, q DBTX) error` 仅在 UPDATE state='CLOSED' 之后运行，要求 state='CLOSED' 并做最终完整校验；两个函数均必须使用传入 `q`（禁止 `d.conn`），同一只读事务/连接，任一不满足返回明确错误（不修复、不降级）：
  1. `e2e_init_state` 恰好 1 行，`id=1`、`state='CLOSED'`、`protocol_version=1`、`fresh_bootstrap=1`、`db_dev/db_ino` 等于预期/实际 fd；`initial_org_id>0`、`initial_admin_user_id>0`；
  2. `users` 中 `id=initial_admin_user_id` 存在，`is_platform_admin=1`、`COALESCE(password_hash,'')<>''`、`trim(name)<>''`、`trim(email)<>''`；
  3. `orgs` 中 `id=initial_org_id` 存在且 `trim(name)<>''`；
  4. `user_orgs` 中存在 `user_id=initial_admin_user_id AND org_id=initial_org_id AND status='active' AND role IN ('owner','admin')`（初始管理员由 Step B 以 `RoleIDAdmin`/`roleToOrgRole` 创建为 owner；后续人为降级/删除会触发 BROKEN/fail closed，不自动修复）；
  5. 状态表单行/字段/身份/schema_migrations 版本校验通过；业务表允许正常测试后续新增数据，不要求只有初始管理员/组织一条。
- 对应 Tx 查询接口：`GetClosedInitSummaryTx(ctx, q) (initialOrgID, initialAdminUserID int64, orgName, adminName, adminEmail string, err error)`（只读、脱敏摘要、禁止返回 password_hash）、`InitDataCountsTx`、`CountBusinessRowsTx`、`ValidateClosedInitTx`；全部仅通过传入 `q` 执行。
- **Harness 校验契约（修订 §4.8/§10.1）**：identity 响应不新增管理员/组织字段；管理员/组织/成员/状态/DB 身份完整由服务端启动与 Step B 的 `ValidateClosedInitTx` 保证，并写入运行时能力快照/日志（脱敏摘要）；Harness 初始化成功后用真实 `/api/userinfo`（返回的 token）核对 admin 用户/邮箱、组织、`isPlatformAdmin`/org 角色，并只读调用 identity 验证 `CLOSED/persisted` 与 DB fd/main/WAL/SHM 身份；Harness **不直接读 DB、不依赖 identity 中不存在的 admin/org 字段**；若需额外只读摘要由服务端受 nonce 保护的只读查询接口提供（不得写 DB），否则标 `UNKNOWN（IMPLEMENTATION PREREQUISITE）`。

**状态矩阵（所有判定先只读，身份/状态验证前禁止 migration/业务写入；R7 更新）**：

| 情形（区分） | 只读判定条件 | 启动动作 / HTTP/identity 行为 |
|---|---|---|
| **Harness 创建的全新空 DB（唯一允许 fresh bootstrap/migration）** | Harness 独占创建记录 `(db_dev,db_ino)`、`(data_dir_dev,data_dir_ino)`；Go 文件/dirfd/连接 fd 身份与只读预检通过；`pre_open_size==0`、WAL/SHM/journal 不存在；只读查询 `sqlite_master` 无用户表/无 `schema_migrations`/无状态表 | 授权进入 **`BootstrapFresh` guard 专用执行器**：在 S2-S5 的同一 pinned conn 上依次 `PRAGMA query_only=0` 读回 0 → `PRAGMA foreign_keys=OFF` 读回 0 → `PRAGMA journal_mode=WAL` 读回 `'wal'` 并验证 WAL/SHM 身份（§5.1.2.3）；再在**单个 `BEGIN IMMEDIATE` 事务**内按文件名顺序直接执行 31 个 `internal/db/migrations` 内嵌 SQL（不调用会自行建表/提交的 golang-migrate `WithInstance`/`Run`/`SetVersion`），创建 `schema_migrations(version,dirty)`/`schema_sha256(version,sha256)`/业务 schema/`e2e_init_state` 单行 `OPEN/fresh_bootstrap=1/db_dev/db_ino`；000001 的 `INSERT INTO roles` 自然产生 3 行种子，`BootstrapFresh` 不重复写 roles；事务内写最终版本 31 与全量 SQL SHA-256 后提交；提交后同连接执行 `PRAGMA foreign_keys=ON` 读回 1、`PRAGMA foreign_key_check` 无返回行，再验证状态/业务表（除 roles/白名单）；成功才报告 OPEN/`initStatePersisted=true`；任何失败/commit 未知 → fail closed，不监听/无 identity，不自动重试/复用 |
| **本轮已打开并验证身份的有效 `OPEN`** | 连接/DB/WAL/SHM 身份通过；只读查询 `schema_migrations` 最终版本 + `schema_sha256` 校验且无 dirty/部分记录；状态表单行合法 `OPEN/fresh=1/db_dev/ino=expected`；业务表（除 roles/白名单）全空、无部分数据；**已有 WAL/SHM 预检记录/身份/权限通过（不得因 R6-M01 的“无 WAL/SHM”拒绝）** | **不执行 migration/不写业务**；验证通过后 `PRAGMA query_only=0` 读回 0（无必要不写）保持 OPEN；S5.5 统一复位 `foreign_keys=ON`/读回 1、`PRAGMA foreign_key_check` 无返回行后归还 pinned conn 到单开池；任何 schema/数据/身份/WAL/状态不符 → `BROKEN` 可安全写时/fail closed，不得迁移后继续 OPEN |
| **有效 `CLOSED`（完整成功）** | 同上身份/WAL/SHM/schema_migrations 最终版本 + `schema_sha256` 校验；状态行 `CLOSED` + initial IDs；在 `PRAGMA foreign_keys=1` 读回后的连接上执行 `ValidateClosedInitTx`、`PRAGMA foreign_key_check` 全部通过；无部分初始化残留/无状态矛盾 | 不执行 migration（schema 已当前版本；若需迁移/版本不符 → fail closed `schema_migration_required_untrusted`，不得先迁移后判断）；S5.5 统一复位 `query_only=0`/`foreign_keys=ON`/`journal_mode=wal` 后归还 pinned conn，再进入服务注册；identity 报告 CLOSED/persisted；所有 `/api/set-password` 分支拒绝 |
| **残留 `INITIALIZING`（Step A 已提交、Step B 未完成/崩溃）** | 连接/DB/WAL/SHM 身份与状态表 schema/单行/版本合法；state=INITIALIZING（无论是否存在管理员/组织/部分数据） | 不可推断成功；允许在已证明身份/schema 后以单事务条件 `UPDATE e2e_init_state SET state='BROKEN', initial_org_id=NULL, initial_admin_user_id=NULL, updated_at=? WHERE id=1 AND state='INITIALIZING' AND db_dev=? AND db_ino=?` 持久化 `BROKEN`；**启动 fail closed（不监听/无 identity/无初始化）**；绝不转 CLOSED/OPEN；更新失败仍 fail closed 保留现场；不执行 migration/业务恢复 |
| **Step B 执行中崩溃/部分初始化数据** | state=INITIALIZING 或状态与管理员/组织/业务数据不一致（users/orgs/user_orgs 部分存在、缺管理员/组织等） | 只读分类为不一致；若状态行/schema/身份合法可条件持久化 BROKEN 后退出；无 HTTP/identity；不视为 CLOSED；不迁移/不重试/不复用；仅销毁 runRoot |
| **Step B 已提交但响应丢失/超时** | 持久化 CLOSED 且管理员/组织/状态/DB 身份完整验证通过 | 独立启动可见有效 CLOSED（不得仅凭 response/流程停止宣称）；**Harness 收到超时/歧义/OUTCOME_UNKNOWN 仍必须销毁 runRoot、不重试/不复用** |
| **CLOSED 数据不完整/状态矛盾** | CLOSED 但缺初始管理员/初始组织/成员关系/identity/schema 版本不符/状态与数据矛盾（`ValidateClosedInitTx` 失败） | 若状态行/schema/身份合法可单事务条件 `UPDATE ... SET state='BROKEN', initial_org_id=NULL, initial_admin_user_id=NULL WHERE id=1 AND state='CLOSED'` 后退出（满足 CHECK）；**fail closed（不监听/无 identity）**；绝不降级 OPEN/提供 CLOSED identity；不自动修复；运行期发现同一不变量破坏 → 进程立即 fail closed/退出（见 §5.1.2.4） |
| **已有 DB：旧库/状态表缺失/状态记录缺失/迁移版本未知或非最终/部分 migration/dirty** | 非 fresh 路径（非零 DB、已有 schema、旧库、`schema_migrations` 缺失/版本不符/dirty、state 表/行缺失） | **只读 fail closed，禁止执行 migration/任何写入**（错误 `init_state_missing`/`schema_migration_required_untrusted`/`init_state_untrusted`）；不监听/无 identity/无自动 OPEN/不把旧库当首次初始化；guard 未启用 legacy 行为不变 |
| **状态未知/损坏/读取失败/重复或额外行/表缺失/架构不符** | 未知枚举、版本不符、字段损坏、重复/额外行、缺表、SQLite 读取/事务错误、额外列/CHECK 不符 | fail closed（`init_state_corrupt`/`init_state_unverifiable`）；**不静默修复/不迁移/不写业务**；保留现场诊断 |
| **`BROKEN` 持久化态** | 状态行 state=BROKEN | fail closed（不监听/无 identity/不开放初始化）；只允许离线取证；禁止自动恢复/重置/转 OPEN/CLOSED；只能销毁 runRoot |
| **`DISABLED` / 旧库兼容** | guard 未启用（生产/legacy） | 保持 legacy 行为，不注册 identity/guard；一旦 guard 启用且旧库/身份不符/状态不可信 → fail closed，不自动 OPEN；离线补状态不属于自动 E2E 流程 |

- **状态转换不可逆规则**：`DISABLED` 仅 guard 未启用；`DISABLED→OPEN` 仅 fresh 路径（Harness 创建空 DB 身份/只读分类/单事务 migration+bootstrap 成功）；`OPEN→INITIALIZING` 仅 Step A CAS；`INITIALIZING→CLOSED` 仅 Step B 成功提交且 `ValidateClosedInitTx` 通过；`OPEN/INITIALIZING/CLOSED` 任一不一致/失败/无法证明 → `BROKEN`（或 fail closed 不持久化）且永不回 OPEN/CLOSED；**禁止 `INITIALIZING + 无管理员/组织 → CLOSED`**；`CLOSED` 不能由“流程停止/CRASH 恢复/响应丢失”推断。
- **`fresh_bootstrap=1` 可信创建**：仅在 fresh 路径（Harness 创建身份 + 只读空库分类 + 单事务 bootstrap/migration）写入并与 `db_dev/db_ino` 同事务绑定；普通启动/配置/旧库/迁移不能设置或继承；`OPEN/CLOSED` 声明 `fresh_bootstrap=1` 但身份/数据/约束不符 → fail closed；旧 DB 拷贝无法匹配本轮独立 dev/ino（信任边界内）。

**5.1.2.5 事务感知 DB API、Step A/Step B 伪代码与提交未知（R5-M04；R6-03/04）**

> 以下均为**未来服务端实施前置规格**，当前源码没有这些 API/事务语义（当前 `EnsureOrg`/`UpsertUserWithEmail`/`CreateUser` 使用独立 `d.conn`，见 §1/§9；不得写成已实现）。S2-S5 使用 §5.1.2.1 的启动期 pinned `*sql.Conn`；S5.5 归还后，Phase I/运行期由 `d.conn`（`singleOpenConnector` 单开池）创建唯一 `*sql.Tx`，不新开连接。

- **完整接口定义（Go 伪代码，Phase 0 必须实现并测试）**：

```go
type DBTX interface {
    ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
    QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
    QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}
// *sql.Conn 与 *sql.Tx 均实现 DBTX；所有初始化/校验辅助函数只接受 q，不使用 d.conn/内部连接。
func (d *DB) FindUserByEmailTx(ctx context.Context, q DBTX, email string) (orgID, userID int64, pwdHash string, isPlatformAdmin bool, role string, exists bool, err error)
func (d *DB) HasAnyUserTx(ctx context.Context, q DBTX) (bool, error)
func (d *DB) EmailTakenTx(ctx context.Context, q DBTX, email string, excludeUserID int64) (bool, error)
func (d *DB) FindUserIDByNameTx(ctx context.Context, q DBTX, name string) (int64, error)
func (d *DB) EnsureOrgTx(ctx context.Context, q DBTX, name string) (int64, error) // INSERT + FindOrgIDTx 都使用 q
func (d *DB) FindOrgIDTx(ctx context.Context, q DBTX, name string) (int64, error)
func (d *DB) CreateUserTx(ctx context.Context, q DBTX, orgID int64, name, email, passwordHash string, roleID int64) (int64, error) // 仅 INSERT 新用户；EmailTakenTx/FindUserIDByNameTx/EnsureUserOrgTx 全部用 q；禁止激活/更新已有用户
func (d *DB) EnsureUserOrgTx(ctx context.Context, q DBTX, userID, orgID int64, role string) error // INSERT OR IGNORE + SeedUserOrgFeaturesTx 均用 q
func (d *DB) SeedUserOrgFeaturesTx(ctx context.Context, q DBTX, userID, orgID int64) error
func (d *DB) InitDataCountsTx(ctx context.Context, q DBTX) (users, orgs, userOrgs, admins int64, err error)
func (d *DB) CountBusinessRowsTx(ctx context.Context, q DBTX) (map[string]int64, error)
func (d *DB) ValidateClosedInitTx(ctx context.Context, q DBTX) error
func (d *DB) GetClosedInitSummaryTx(ctx context.Context, q DBTX) (initialOrgID, initialAdminUserID int64, orgName, adminName, adminEmail string, err error)
func (d *DB) ValidateClosedInitDataTx(ctx context.Context, q DBTX) error // Step B 写 CLOSED 前：允许 state=INITIALIZING，校验即将写入的 admin/org/member 数据
```

- **唯一事务所有者（R8-H01 修订，启动期与运行期分开）**：S2-S5 启动期用 pinned `*sql.Conn` 做 `BootstrapFresh`/分类/状态写；**S5.5 归还后**，Phase I 的 Step A/Step B 由 `d.conn`（`singleOpenConnector` 的 `*sql.DB`）调用 `BeginTx(ctx, &sql.TxOptions{})` 获得唯一 `*sql.Tx`，这是同一物理连接上的唯一事务所有者，负责 Commit/Rollback，**`DBTX` 方法只执行 SQL**。`_txlock=immediate` 由已核对驱动映射为 `BEGIN IMMEDIATE`（`sqlite3.go:1459-1469`/`:1260-1264`）；Phase 0 必须验证 `d.conn.BeginTx` 实际发出 `BEGIN IMMEDIATE`，若驱动/平台不能验证 → fail closed/UNSUPPORTED，不得回退 deferred 或手工 BEGIN。事务内禁止任何函数/辅助函数另行访问 `d.conn`、自行 Begin/Commit/Rollback、启动 goroutine 用独立连接写入、调用旧非事务函数（`EnsureOrg`/`UpsertUserWithEmail`/`CreateUser`）或 `UpsertUserWithEmail` 激活/更新语义；`EnsureUserOrgTx` 内 `SeedUserOrgFeaturesTx` 全部通过 q。
- **Step A / Step B 伪代码（事务所有者，均 `BEGIN IMMEDIATE`）**：

```text
Step A（状态 OPEN→INITIALIZING，独立事务提交）:
  tx = d.conn.BeginTx(ctx, &sql.TxOptions{})   // Phase I 运行期唯一 *sql.Tx 所有者；singleOpenConnector 同一物理连接；_txlock=immediate
  row = SELECT state,protocol_version,fresh_bootstrap,db_dev,db_ino FROM e2e_init_state WHERE id=1
        + SELECT COUNT(*) == 1；要求 state=OPEN、version=1、fresh_bootstrap=1、db_dev/ino==expected/实际 fd
        + InitDataCountsTx(tx) 全 0 + CountBusinessRowsTx(tx) 除白名单/roles 种子规则外全 0
  if 任一校验失败: rollback(); runtime.latchBROKEN(); return ErrInitStateInvalid
  res = UPDATE e2e_init_state SET state='INITIALIZING', updated_at=? WHERE id=1 AND state='OPEN' AND db_dev=? AND db_ino=?
  if res.RowsAffected != 1: rollback(); runtime.latchBROKEN(); return ErrInitConflict
  err = tx.Commit()
  if err != nil: outcomeUnknown=true; runtime.latchBROKEN(); process.failClosedNoNormalIdentity(); return ErrCommitOutcomeUnknown
  commitSucceeded=true; runtime.snapshot=INITIALIZING

Step B（状态 INITIALIZING→CLOSED，单个事务完成全部初始化数据 + 状态 + 初始 ID）:
  tx = d.conn.BeginTx(ctx, &sql.TxOptions{})   // 与 Step A 同一物理连接/单开池，唯一 *sql.Tx 所有者；禁止另开连接
  row = SELECT ... WHERE id=1；要求行数==1、state=INITIALIZING、version=1、fresh_bootstrap=1、db_dev/ino 匹配
        + InitDataCountsTx(tx) users/orgs/user_orgs/admins==0 + CountBusinessRowsTx(tx) 除白名单/roles 种子规则外全 0
  if 任一校验失败: rollback(); runtime.latchBROKEN(); return ErrInitStateInvalid
  orgID = EnsureOrgTx(tx, orgName)                 // 仅插入初始组织
  userID = CreateUserTx(tx, orgID, name, email, adminHash, RoleIDAdmin) // 仅 INSERT 全新管理员；禁止激活/更新已有用户
  ValidateClosedInitDataTx(tx)                     // R6-H02 修正：此时 state 仍为 INITIALIZING，校验数据不变量（允许 INITIALIZING）
  res = UPDATE e2e_init_state SET state='CLOSED', initial_org_id=?, initial_admin_user_id=?, updated_at=?
        WHERE id=1 AND state='INITIALIZING' AND db_dev=? AND db_ino=?
  if res.RowsAffected != 1: rollback(); runtime.latchBROKEN(); return ErrInitConflict
  ValidateClosedInitTx(tx)                         // 提交前最终校验：要求 state='CLOSED' 且完整一致
  err = tx.Commit()
  if err != nil: outcomeUnknown=true; runtime.latchBROKEN(); process.failClosedNoNormalIdentity(); return ErrCommitOutcomeUnknown
  commitSucceeded=true; runtime.snapshot=CLOSED; return success
// 任一错误路径：defer rollback（若 commit 未成功/未知）；当前进程设不可逆 BROKEN latch，
// 拒绝所有后续 /api/set-password 及正常 API/identity（关闭 listener 或进程退出 fail closed）；
// 持久化若保持 INITIALIZING，下次启动按 §5.1.2.4 条件转 BROKEN 且 fail closed；不自动重试/不复用 runRoot。
```

- **跨进程 CAS/锁冲突/提交未知**：
  - 两个独立进程/连接同时 Step A：`BEGIN IMMEDIATE` 串行化写锁，条件 `UPDATE ... WHERE state='OPEN'` + `RowsAffected==1` 仅一个成功；另一个 0 行或 busy 错误 → 回滚、latch、拒绝；不依赖进程内 mutex/`MaxOpenConns(1)`。
  - `SQLITE_BUSY`/锁等待超时/写失败：作为失败 fail closed，不自动重试/不延长等待；错误脱敏诊断；Harness 销毁 runRoot。
  - **提交结果未知**：`Commit()` 返回错误/超时/连接异常均视为 `OUTCOME_UNKNOWN`，不假定已提交或回滚、不向客户端返回成功/不允许继续初始化/继续测试；当前进程进入不可逆 BROKEN 并关闭正常 HTTP/identity（或退出）；Harness 标记 OUTCOME_UNKNOWN 并销毁 runRoot，永不复用同一 DB/runRoot；若独立启动读取 DB，按 §5.1.2.4 只接受完整验证的 CLOSED，INITIALIZING/部分数据/不一致转 BROKEN 并 fail closed。
- **初始化入口统一关闭与术语**：当 `init_guard=true` 时 `/api/set-password` 所有分支（含已有用户改密、`pwdHash==""` 免旧密码激活 `server.go:347-375`、`SetUserPassword`/`respondLogin`、首管理员分支）在进入任何业务逻辑前统一门禁：仅 `OPEN` 且无任何用户/组织可放行首次初始化；OPEN 下命中已有用户/email 一律拒绝；`INITIALIZING`/`CLOSED`/`BROKEN`/状态异常一律 403/409 拒绝（无 DB 写入/token）；守卫在 `FindUserByEmail`/`HasAnyUser` 分支之前。**Step B 只创建全新管理员/初始组织，不执行激活/更新已有用户**；当前公开入口仅 `/api/set-password`（`routes.go:29-30`）；`/api/login` 拒绝空密码用户（`server.go:280-283`）；未来公开初始化/激活入口必须注册同一门禁。
- **R7 运行期 CLOSED 不变量守卫（R6-M04）**：上述 `ValidateClosedInitTx` 不只在启动/Step B 调用；guard 模式 `CLOSED` 运行期在任何可改变初始管理员/初始组织/成员关系的成功写操作后（至少 `PATCH /api/admin/users/{id}` 改 role/name/email、`DELETE /api/admin/users/{id}`、`POST /api/admin/users` 若命中初始 ID）同步执行同一不变量检查；任一失败 → 当前进程立即关闭正常 HTTP/identity（fail closed）、记录 `closed_invariant_violated`，不得继续以 CLOSED 状态提供 API。该执行必须复用同一条唯一物理连接（不新建连接），其失败不得被请求层忽略。仅启动时检查但运行期未检查的旧表述作废。

**5.1.2.6 完整启动顺序、迁移/恢复授权与 fail-closed 时序（R5-H03；R6-03）**

**核心规则**：`db.Open()` 不得在状态判定前调用；guard 启用路径必须使用拆分后的 `OpenVerified`、`BootstrapFresh`、`ValidateExisting`、`RegisterService`、`RunStartupRecovery`，任何 fail-closed 路径发生在 HTTP listener、identity、正常 API、secret 注册和业务恢复任务之前。**R7/R8 补充约束**：① S2-S5 使用 pinned `*sql.Conn`；S5.5 必须读回 `query_only=0`/`foreign_keys=1`/`journal_mode=wal` 后 `pinnedConn.Close()` 归还 `MaxOpenConns(1)` 单开池，S6/S7 及运行期经 `DB.conn`（同一物理连接）访问；② `BootstrapFresh` 不调用会自行建表/提交的 `golang-migrate`，使用 guard 专用直接 embed SQL 的单事务执行器（见 §5.1.2.4/§5.1.2.7）；③ `sqlitevec.Auto()` 在首个 `SQLiteDriver.Open` 前只调一次且检查返回值；④ `EnsureVecIndex`/`EnsureFTS` 仅有效 CLOSED 后执行。

| 阶段 | 执行内容 | 允许写入？ | 失败处理 |
|---|---|---|---|
| **S0 Harness 预检/创建** | mkdtemp runRoot/data/test.db（独占空 0600）/WAL+SHM+journal 不存在/记录 db 与 dir dev+ino/生成临时 config 原始字节哈希 | 仅创建空文件/config（runRoot） | 不启动 Go |
| **S1 Go 配置与路径身份** | 同一 config 字节解析/哈希/显式路径/目录 dirfd（openat2/openat）/文件探测 fd 身份/关闭探测 fd/边车锁 `e2e-open.lock`（flock） | 仅边车锁文件创建（非 DB） | 不监听/无 identity/无 API/无 secret |
| **S2 SQLite 只读预检** | `file:` URI `mode=rw&_query_only=1&_txlock=immediate`；pinned 唯一 `*sql.Conn`；`PRAGMA database_list/query_only`；fd 差集恰好 1 个 main DB fd；**fresh 候选无 WAL/SHM/journal；既有 DB 读取时允许既有 WAL/SHM 预存在，但记录目录项/`(dev,ino,nlink,UID,mode)` 且要求前后无变化（R7-M01）**；文件/目录 stat 无变化；无 watchdog DB fd | **禁止任何 DB/WAL/SHM/journal 写入**（既有 WAL/SHM 只读） | `db_preflight_wrote`/`db_identity_mismatch` fail closed；关闭连接退出 |
| **S3 只读分类** | 只读查询 `sqlite_master`/`schema_migrations`/`e2e_init_state`/业务表；分类 `FRESH_EMPTY`、有效 `OPEN`、有效 `CLOSED`、`INITIALIZING`/部分、旧库/状态缺失/损坏/迁移版本不符/BROKEN/身份不符 | **禁止写入/migration** | 旧库/缺失/损坏/迁移版本不符/BROKEN → fail closed，不监听/无 identity；不自动迁移 |
| **S4 分支处理** | **Fresh**（仅 `FRESH_EMPTY`）：先 `PRAGMA query_only=0` 读回 0 → `PRAGMA foreign_keys=OFF` 读回 0 → `PRAGMA journal_mode=WAL` 读回 `'wal'` → **`BootstrapFresh` guard 专用执行器**在单 `BEGIN IMMEDIATE` 事务内按序执行 31 个 embed SQL（不调用 golang-migrate driver）、创建 `schema_migrations(version,dirty)`/`schema_sha256(version,sha256)`/`e2e_init_state`/业务 schema，000001 自带 roles 3 行，事务内写最终版本/全量 SQL SHA-256 → 提交；提交后同连接 `PRAGMA foreign_keys=ON` 读回 1、`PRAGMA foreign_key_check` 无返回行。<br/>**Existing OPEN/CLOSED**：不执行任何 migration；若 `schema_migrations` 非最终版本/dirty/缺失或 `schema_sha256` 不符 → fail closed；有效状态 S5.5 统一复位后进入 S6。<br/>**INITIALIZING/CLOSED 不完整**：仅当状态表 schema/身份合法时先 `PRAGMA query_only=0` 读回 0，再单事务条件 `UPDATE ... SET state='BROKEN', initial_org_id=NULL, initial_admin_user_id=NULL`；不 migration/不业务 | Fresh 授权 schema/state 写入；既有仅允许条件 BROKEN 状态写入；其他禁止 | migration/bootstrap 失败/回滚/commit 未知/部分 migration/PRAGMA 读回不符/`SQLITE_READONLY` → `BROKEN`/fail closed；不重试/不复用；旧库/状态缺失/迁移版本不符拒绝任何迁移 |
| **S5 状态验证** | Fresh 后校验 OPEN/empty；Existing 校验 OPEN/CLOSED（`ValidateClosedInitTx`/业务表/状态/schema/WAL/SHM/fd 身份）；`INITIALIZING`/不一致已 fail closed | 只读（条件 BROKEN 仅按 S4） | 任一不符 → fail closed（不监听/无 identity） |
| **S5.5 连接状态复位与 pinned conn 归还** | 对所有合法 OPEN/CLOSED 状态，先在同一 pinned conn 上读回 `PRAGMA query_only=0`、`PRAGMA foreign_keys=1`、`PRAGMA journal_mode=wal`；FRESH 提交后已恢复 FK，既有路径若保留 `foreign_keys=0` 则在事务外 `PRAGMA foreign_keys=ON` 读回 1 并 `PRAGMA foreign_key_check` 无返回行；然后 `pinnedConn.Close()` 只归还到单开池（不关闭 `*sql.DB`），`DB.conn` 仍是 `singleOpenConnector` 的唯一 `*sql.DB`；验证 `DB.Stats().OpenConnections==1` 且物理 fd/dev+ino 与快照一致，接着 S6 | 只改变 `*sql.Conn` 持有权（物理连接不关闭）；连接级 PRAGMA 状态必须已在归还前复位 | 归还失败/打开第二连接/fd 变化/query_only 未读回 0/foreign_keys 未读回 1/journal_mode 不为 wal → fail closed |
| **S6 服务注册** | 仅在 S5.5 连接状态已复位且 pinned conn 已归还后：`LoadOrCreateSecret`（走 `d.conn` 的同一物理连接，写入/查询 `app_secrets`）、static、`server.NewAssembleOnly`（只装配；禁止调用 normalizeLegacyTargets/purgeAuditLogs/purgeProcessData/MCP/code/schedule/email/EnsureVecIndex/EnsureFTS 启动副作用）；不调用 `markInterruptedRuns` | 允许 secret/static 必要配置写入（在验证后，经同一 `DB` 单开池） | 失败 fail closed（不监听/无 identity）；不得提前启动 listener/API；不得因 d.conn 查询产生第二连接（singleOpenConnector 会拒绝） |
| **S7 业务恢复** | 拆分 `RunStartupRecovery`：**仅当 S5 已验证有效 CLOSED** 时，S6 之后执行 `markInterruptedRuns()` + `normalizeLegacyTargets`/`purgeAuditLogs`/`purgeProcessData` + `EnsureVecIndex`/`EnsureFTS`（原 `db.go:168-198`、`server.go:84-90,171-184` 与 `internal/db/rag.go:33-100` 的业务副作用；经同一 `DB` 单开池）；**OPEN 跳过**；绝不在 `db.Open`/状态判定前执行 | 仅 CLOSED 业务恢复写入（经同一单开池 `*sql.DB`） | 失败 fail closed（不监听/无 identity）；记录错误；不继续服务 |
| **S8 HTTP listener** | 最后绑定 `127.0.0.1:<port>`，注册 identity/正常 API；进入 Phase R；业务恢复/secret/state 均已成功 | 仅正常服务 | 启动失败 stop/close，不提供正常 API/identity |

**迁移/崩溃/重复启动语义**：
- **guard 专用 fresh bootstrap 执行器（R8-H01/H02/M01 修订）**：`BootstrapFresh(ctx, q DBTX)` **不得调用** `sqlite3.WithInstance`/`golang-migrate.Migrate.Up`（它们会 `ensureVersionTable()` 自建 `schema_migrations`、`NoTxWrap` 直接 `Exec`、`SetVersion` 自己 `Begin/Commit`，与外层单事务冲突）。执行顺序必须是：① S4 授权后在自动提交状态 `PRAGMA query_only=0` 读回 0、`PRAGMA foreign_keys=OFF` 读回 0、`PRAGMA journal_mode=WAL` 读回 `'wal'`；② `BEGIN IMMEDIATE`；③ 按文件名排序读取 31 个内嵌 `*.up.sql` 并在同一 `*sql.Tx` 上逐条执行（含 FTS5/ALTER TABLE DROP COLUMN/索引名冲突），000001 自带 roles 3 行种子，`BootstrapFresh` 不重复写 roles；④ 建 `schema_migrations(version INTEGER, dirty BOOLEAN)` / `schema_sha256(version INTEGER, sha256 TEXT)` / `e2e_init_state`，写最终版本 31、全量 SQL 的 SHA-256、`OPEN/fresh_bootstrap=1/db_dev/db_ino`；⑤ 提交；⑥ 同一 pinned conn 执行 `PRAGMA foreign_keys=ON` 读回 1，`PRAGMA foreign_key_check` 无返回行，再做状态/业务表（除 `roles`/白名单）校验。任一 PRAGMA 读回不符、SQL 错误/回滚/commit 未知 → 事务失败、不监听/无 identity，不自动重试/不续跑；Phase 0 先跑现有 31 个 migration 在单事务内的可用性测试；若 SQLite 3.54.1 某迁移在事务内不可执行，标 `UNSUPPORTED`/重新审查，不能回退 `NoTxWrap`。
- **migration 中断/部分 migration**：fresh bootstrap 必须单事务执行全部 schema migration+状态表+OPEN 写入；任一错误/回滚/commit 未知 → 关闭连接退出、不监听/无 identity；下次启动只读分类见状态表缺失/schema 版本不符/非空非 fresh → fail closed，不自动恢复/不重试/不继续迁移；Harness 销毁 runRoot 新建实例。
- **重复启动**：同一 runRoot 不允许两个 Go 进程同时服务；边车锁/文件身份/状态/DB fd 验证失败或 Harness 检测到 PID/身份变化 → fail closed/取消；不自动重启/复用。
- **`markInterruptedRuns` 与 `main.go` guard 分支（R8-M02）**：当前 `cmd/workbench/main.go:71` 直接 `db.Open(dbPath)`（内部先 `sqlitevec.Auto` 再 `sql.Open`，`db.go:136-160` 在 `migrate()` 后立即调用 `markInterruptedRuns`）。guard 启用路径必须分支为 `sqlitevec.Auto()`（一次且检查返回值）→ 同一 config 字节验证 → `OpenVerified` → S1-S8；`db.Open` 仅在 guard 未启用（legacy）走。必须拆出 `RunStartupRecovery`，仅在 S5 验证有效 CLOSED 且 S6 之后、S8 之前执行；对旧库/BROKEN/INITIALIZING/状态缺失/损坏/OPEN/身份不符路径严禁执行。Phase 0 用单测/启动日志/AST 断言 `db.Open` 未在 guard 路径调用。**禁止以“迁移只是初始化”或“打开数据库时顺便恢复任务”绕过状态验证**。
- **`server.New` 启动副作用边界（R7-M05 明确；R8-M02 补全）**：当前 `server.New` 内含 `normalizeLegacyTargets`（`aijob_target.go:412-433` 会写 AI job）、`purgeAuditLogs`（`audit.go:256-272`）、`purgeProcessData`（`process_data.go:33-84`）、`initMCPTools`/`initCodeSandbox`/`schedule`/`notify`（`server.go:84-187`），以及 `cfg.AI.Embedding.Enabled()` 时 `EnsureVecIndex`/`EnsureFTS`（`server.go:171-184`；`internal/db/rag.go:33-100` 可 DROP/CREATE `file_chunk_vec`、清 `file_index_state`、建 `file_chunk_fts`、回填）。Phase 0 必须拆出 **`NewAssembleOnly(database, cfg, tokenSecret, logFile)`**（仅创建 struct/静态目录/不写 DB、不启 schedule/email/MCP/code/embedding/RAG DDL），以及 **`RunStartupRecovery(ctx, q DBTX, initState)`**；后者只在 S6 之后、按状态分流：`OPEN` 只执行不写业务的启动装配，`CLOSED` 才执行 markInterruptedRuns/normalizeLegacyTargets/purgeAuditLogs/purgeProcessData/EnsureVecIndex/EnsureFTS。`Embedding.Enabled()==false`（E2E 默认）时零调用；`server.New` 普通 legacy 路径不在 guard 启用时被调用。任何 business-table UPDATE/清理/DDL 不得在 S5 验证前执行；失败则不监听/无 identity。Phase 0 用 AST/grep 断言 `server.New` 与 RAG 分支不在 guard 装配路径被调用。
- **部分 migration/状态表缺失判定**：既有 DB 若 `schema_migrations` 非空但版本非最终/有 dirty/迁移脚本部分存在、或存在业务表但状态表缺失/不完整，均归入旧库/损坏类只读 fail closed（不自动 force/不续跑/不回滚/不迁移）；不得用 `detectBaseVersion` 的存量库 force 路径在 guard 启用时继续（当前 `migrate.go:30-105` 的 legacy baseline 逻辑禁止用于 guard 启用 DB）。
- **fail-closed 前置**：所有身份/预检/分类/迁移授权/状态/完整性失败都必须在 S6 secret 注册、S7 业务恢复、S8 listener/identity/正常 API 之前发生并退出；不存在任何部分失败后仍开放 identity/可写 API 的路径。**完整启动时序与失败分支图见 §10.6**；既有 DB 先只读校验绝不先 migration，fresh DB 的 schema migration 与 OPEN 状态初始化在同一授权事务内，不存在“迁移后再判定可信”的路径。

**5.1.2.7 R7 关键架构闭环：singleOpenConnector 与 guard 专用 bootstrap（R7-H01/H02）**

- **singleOpenConnector（守护全进程唯一物理连接）**：在 `internal/db` 增加仅 guard 模式使用的 driver 包装 `singleOpenConnector{base: SQLiteDriver, opened atomic.Bool}`：第一次 `Open(dsn)` 调底层 `SQLiteDriver.Open` 并置 `opened=true`；后续任何 `Open` 立即返回 `db_second_connection_forbidden`（不重试）。`OpenVerified` 用该包装创建 `*sql.DB` 并 `SetMaxOpenConns(1)/SetMaxIdleConns(1)/SetConnMaxLifetime(0)/SetConnMaxIdleTime(0)`；`DB.conn` 指向这个同一个 `*sql.DB`（`DB` 结构不改字段类型/方法签名）。S2-S5：`db.Conn(ctx)` 取唯一 `*sql.Conn` 并 pin（heldConn）；S5 全部通过后 `heldConn.Close()` 归还单开池；`BD.Stats().OpenConnections`/`InUse` 断言；此后 S6 `LoadOrCreateSecret`、S7 recovery、正常 HTTP 请求均经 `DB.conn` 用同一物理连接。`db.Open()` 在 guard 启用路径被禁止调用，`sql.Open` 只允许 `OpenVerified` 内调用。
- **BootstrapFresh 直接执行器**：不调用 `golang-migrate` driver（其 `ensureVersionTable` 会建表、`NoTxWrap` 直接 Exec、`SetVersion` 自己 begin/commit）；在单一 `BEGIN IMMEDIATE` 事务中按文件名排序执行 `internal/db/migrations/*.up.sql` 的完整内容（原 SQL 原样，不重写/不拆半；用 `Exec` 允许一条 SQL 文件多语句），随后创建 `e2e_init_state`、`schema_migrations(version INTEGER, dirty BOOLEAN)`、`schema_sha256(version INTEGER, sha256 TEXT)`，写入最终版本、全量迁移 SQL 的 SHA-256、`OPEN/fresh_bootstrap=1/db_dev/db_ino`、roles 3 行种子；提交前/后做一致性检查。`schema_migrations` 的 `version/dirty` 与 `schema_sha256` 均需校验；不把不存在的 checksum 列硬说成 golang-migrate 原生字段。
- **与 §5.1.2.1 的连接关系**：`OpenVerified` 返回 `VerifiedDB{db *sql.DB, conn *sql.Conn, ...}` 的 `conn` 即 S2-S5 heldConn；`conn.Close()` 仅归还 connection 回 `*sql.DB` 单开池，不关闭 `*sql.DB`；`*sql.DB` 的 `MaxOpenConns(1)` 加 `singleOpenConnector.opened` 双重保证后续不会开第二连接。若 runtime `DB.Stats().OpenConnections != 1` 或 fd/dev+ino 变化 → `db_connection_lost` fail closed。

**5.1.2.8 R8 关键契约：连接状态、sqlite-vec、RAG 启动副作用与验收（R8-H01/H02/M01/M02/M03）**

- **R8-H01/R8-H02：连接级 PRAGMA 状态机**：`PRAGMA query_only`（`sqlite3-binding.c:100545-100554`）、`PRAGMA foreign_keys`（`:146481-146485` 自动提交外才生效）与 `PRAGMA journal_mode` 都属于同一物理连接的生命周期，不随 `*sql.Conn.Close()` 归还池而复位。S2 读回 `query_only=1`/`foreign_keys=0`；S4 授权写前 `PRAGMA query_only=0` 读回 0；FRESH 前 `PRAGMA foreign_keys=OFF`、提交后 `PRAGMA foreign_keys=ON` 读回 1 并 `PRAGMA foreign_key_check`；S5.5 读回 `query_only=0`/`foreign_keys=1`/`journal_mode=wal` 后归还 pinned conn。既有 OPEN/CLOSED 路径若只读阶段 FK=0，S5.5 事务外恢复 `PRAGMA foreign_keys=ON` 并做 `foreign_key_check`；所有 `ValidateClosedInitTx` 仅在 FK=1 的连接上执行。
- **R8-M01：`schema_sha256` 与种子表白名单**：`schema_sha256(version INTEGER, sha256 TEXT)` 是独立元数据表，加入 §5.1.2.4 的元数据白名单；写入值等于按文件名排序后 31 个 embed `*.up.sql` 拼接字节的 SHA-256。`BootstrapFresh` 不重复写 `roles`，000001 的 `INSERT INTO roles` 产生恰好 3 行；`CountBusinessRowsTx` 对白名单/`roles` 按种子规则跳过，其他业务表仍 `COUNT(*)==0`。
- **R8-M02：进程级 auto-extension 与 RAG 副作用**：`sqlitevec.Auto()` 在首个 `SQLiteDriver.Open` 前只调用一次且检查 `sqlite3_auto_extension` 返回值（失败 `sqlite_open_unsupported`）；`-tags sqlite_fts5` 编译期启用 FTS5，`vec0` 是 CGO 静态 auto-extension。`NewAssembleOnly` 不执行 `EnsureVecIndex`/`EnsureFTS`；仅有效 CLOSED 后的 `RunStartupRecovery` 调用二者，`Embedding.Enabled()==false` 时零调用。`main.go` guard 分支禁 `db.Open`，legacy 分支保留。
- **R8-M03：对应验收项见 §5.1.3 16-20**；Mermaid §10.1/§10.6 与 §14/§16.7 同步。
- **R9-L01：规范引用**：本节 R8-M01 所述“拼接字节”严格按 §5.1.2.8.1 的字节级定义与固定测试向量计算/校验；§5.1.2.4、§5.1.2.6、§5.1.2.7、§5.1.3 12/18、§16.1 中的“全量 SQL SHA-256”均指同一个规范值，不得另用文件名清单摘要、hex 字符串摘要或带分隔符的拼接结果。

**5.1.2.8.1 `schema_sha256` 字节级拼接规范与确定性测试向量（R9-L01，按 R8-L01 定点修订）**

1. **输入集合与顺序（固定）**：只取 `internal/db/migrations` 下由 `//go:embed migrations/*.sql`（`internal/db/migrate.go:15-16`）嵌入、文件名匹配 `*.up.sql` 的 31 个文件；用 `embed.FS` 的 basename 字典序排列（同目录内与 `LC_ALL=C sort` 一致），不含目录名、`.down.sql`、文件元数据或运行时磁盘重新枚举结果；`fs.ReadDir(migrationsFS,"migrations")` 按 `embed.FS` 的编译期 `files` 列表返回排序目录项（Go 1.25 `embed/embed.go:155-172,304-314`）；当前目录共 62 项，`.up.sql`/`.down.sql` 各 31 项。Phase 0 必须断言总项数为 62、过滤后的 31 个 `*.up.sql` 名称序列与下述固定清单逐项一致；不满足即 `schema_digest_order_mismatch` fail closed。顺序与每个文件字节数为：`000001_core.up.sql` 3418；`000002_tasks.up.sql` 947；`000003_files_rag.up.sql` 1179；`000004_ai_sessions.up.sql` 1632；`000005_pipeline_runs.up.sql` 608；`000006_jobs.up.sql` 2210；`000007_session_summary.up.sql` 462；`000008_task_tags.up.sql` 287；`000009_task_reminders.up.sql` 396；`000010_inbox_audit.up.sql` 2169；`000011_task_repeat.up.sql` 361；`000012_audit_scope.up.sql` 708；`000013_audit_target_label.up.sql` 461；`000014_task_parent.up.sql` 473；`000015_research.up.sql` 1345；`000016_state.up.sql` 1453；`000017_drop_research.up.sql` 794；`000018_global_daily_summary_email.up.sql` 1207；`000019_task_completed_at.up.sql` 820；`000020_restore_session_messages.up.sql` 782；`000021_memories.up.sql` 1230；`000022_drop_job_state_content.up.sql` 318；`000023_users_email_key.up.sql` 521；`000024_task_cc.up.sql` 273；`000025_users_nickname.up.sql` 225；`000026_contact_nickname_prefix.up.sql` 335；`000027_mail_logs.up.sql` 1051；`000028_inbox_archive.up.sql` 786；`000029_inbox_outcome.up.sql` 1358；`000030_ai_runs_session.up.sql` 457；`000031_user_org_feature_task_email.up.sql` 421。该顺序/字节数清单的逐行 `<basename> <bytes>\n` 文本 SHA-256 为 `c0fbbc2a4773acba9ba31eb3d13f270d19eda51fffa055e12a729409fb6a6004`，仅用于核对清单，**不得写入 `schema_sha256.sha256`**。
2. **拼接算法（固定）**：按上述顺序对每个文件取 `migrationsFS.ReadFile("migrations/"+name)` 的原始字节，直接依次追加到同一个字节流；**无分隔符、无额外换行、无文件名/长度头、无 padding**；不 trim、不做行尾/编码/大小写规范化，不删除 SQL 注释，不改写 BOM（当前 31 个文件均无 BOM），不改文件原有末尾换行（当前 31 个文件均以单个 `0x0a` 结尾，仍原样保留），不做文本解码再编码。实质上等价于 `SHA256(bytes(file[1]) || bytes(file[2]) || … || bytes(file[31]))`，其中 `||` 仅表示字节串拼接而不是插入字节。文件数、顺序、集合或任一字节变化都必须产生不同摘要并 fail closed；禁止以 `golang-migrate` 的 `checksum`/`version` 或运行时目录扫描替代该 embed 输入。
3. **确定性测试向量（本轮只读核对值，非 Phase 0 测试执行结果）**：拼接总字节数 **28687**；期望 `schema_sha256` 单行 `version=31`、`sha256` 为小写 64 位十六进制 **`cc3ac983b43ec8d4ec22ae29a337577e8a503b0861f0a119f982e162d0659e50`**；列值必须精确等于该字符串（大小写敏感、无前后空白/引号、不 trim/不规范化），`schema_migrations.version=31`、`dirty=0`。`BootstrapFresh` 在同一事务内用同样算法写入该值；有效 OPEN/CLOSED 启动时从同一个 embed FS 重算并做精确字符串比较，不一致即 `schema_sha256_mismatch` fail closed。
4. **反例向量（覆盖易混淆实现）**：把期望摘要的 64 字符 ASCII hex 文本（无结尾换行）直接作为 SHA-256 输入，其摘要为 `db7ae406ecb42bb7ae95fe12e07464c7158ccf866000d213b11724117d55b49e`，与规范值不同；把清单摘要 `c0fbbc…` 当作拼接字节摘要、在文件间插入分隔符/额外换行、去掉注释或末尾换行、纳入 `.down.sql`、换序、使用运行时磁盘内容或重命名后重复计数，均属 `schema_sha256_mismatch`，不得通过启动校验。Phase 0 必须用固定向量和这些反例覆盖实现与校验器；本设计不把只读核对写成实现验收 PASS。

#### 5.1.3 并发/失败/状态损坏/DB 身份/驱动语义验收（服务端 + Harness，实施后强制；R4/R5/R6/R7/R8）

必须覆盖并 PASS（全部为 Phase 0/后续实现验收要求，当前未实现/UNKNOWN；不得只靠文档宣称）：

1. **驱动语义/无创建（R6-01）**：验证普通路径 DSN 会剥离查询参数且带 `SQLITE_OPEN_CREATE`，故被禁止；`file:` URI `mode=rw` + 缺失路径必须失败且不创建新文件；已有 Harness-created 文件必须打开同一 dev/ino；`_journal_mode=WAL` 不存在于 OpenVerified DSN；禁用 DSN 在预检阶段不执行 WAL PRAGMA；若驱动/平台不满足无创建/只读预检测试 → `UNSUPPORTED` fail closed。
2. **Harness 创建/路径 dirfd/父目录（R6-M01）**：Harness 独占创建空 test.db、data 目录、测试锁；Go `openat2`/dirfd 不跟随符号链接、父目录 dev/ino 校验、预存在/非空/零字节非本轮/符号链接/硬链接/父目录替换/路径竞争/探测 fd 关闭后 SQLite 打开替换文件均被拒绝；无 DB watchdog fd。
3. **连接 fd 归属与独立复核（R6-02/R7-M02）**：S2-S5 启动窗口 pinned 单连接建立前后 fd 快照差异恰好 1 个 main DB fd，`PRAGMA database_list`/dev/ino/规范路径一致，且必须用 `sql.Conn.Raw`+`GetFilename("main")`/受控 VFS 取得 `(sqlite3*,fd,dev,ino,path)` 直接证据（仅 `/proc` 差集为 PARTIAL）；边车锁 fd inode 与 DB 不同；**故意注入“SQLite 打开错误文件但存在合法边车 fd/临时 fd”** → Go 与 Harness 均失败（禁止“至少一个 fd”通过）；多余 DB/WAL/SHM fd、第二连接、连接关闭/重建/重连、池取新连接均 fail closed/abort；Harness `/proc/<goPid>/fd` 独立集合校验与 fd 白名单审计通过。
4. **WAL/SHM（R6-M02/R7-M01）**：fresh 预检 WAL/SHM/journal 不存在且无写入；既有 DB 允许既有 WAL/SHM 存在（S2 只读记录并向 S3 分类核对）；授权后由同一 SQLite 物理连接生成，路径/范围/0600 权限/nlink=1/UID/dev+ino/fd 精确记录并双重校验；普通 VFS 下 `query_only` 不能阻止读路径创建 shm，需 `readonly_shm=1`/受控 VFS 或标 `UNSUPPORTED`；预存在/替换/硬链接/权限不符/缺失/额外 WAL/SHM/运行期 inode 或 fd 变化均 fail closed；合法 checkpoint/重连若导致身份变化需 Phase 0 验证，无法稳定则 `UNSUPPORTED`。
5. **只读预检无写入与启动顺序（R6-03）**：预检前后 DB size/mtime/ctime/目录项不变；旧库/状态缺失/状态损坏/身份不符/BROKEN/部分 migration 在**任何 migration/业务 UPDATE 前**被只读识别并 fail closed；`db.Open`/`markInterruptedRuns` 不在 guard 启用路径被调用；预置 `job_runs.running` 的旧库/损坏/OPEN/INITIALIZING 用例断言未被标记 interrupted；有效 CLOSED 才执行 `markInterruptedRuns`，且失败不监听/无 identity。
6. **fresh bootstrap/migration 原子性（R6-03/R7-H02）**：仅 Harness-created 空库身份 + 只读空库分类通过后才授权 migration；`BootstrapFresh` 在单个 `BEGIN IMMEDIATE` 事务内直接执行全部 embed SQL（不调用 golang-migrate driver），生成 schema/`schema_migrations`/`schema_sha256`/`e2e_init_state`/`roles` 3 行种子并写 OPEN/初始 ID NULL；另断言所有 31 个 migration 在该单事务内可执行；事务失败/回滚/中断/提交未知/部分 migration/重复启动 → fail closed、无 HTTP/identity/secret/业务恢复；下一实例新 runRoot；不重试/不恢复。
7. **状态表/CLOSED 完整性（R6-M03）**：状态表 schema 单行/CHECK/初始 ID 约束/缺失/重复/额外行/未知/版本/损坏/读取失败 fail closed；`ValidateClosedInitTx` 覆盖 admin/初始 org/user_orgs active owner-or-admin/password 非空/schema 版本/身份，任一缺失/降级/删除 → BROKEN/fail closed；`GetClosedInitSummaryTx` 只读且不返回密码；Harness 初始化后用真实 `/api/userinfo` 验证管理员/组织，不依赖不存在的 identity 字段。
8. **事务 API/Step A/Step B（R6-M04/R7-H02/R8-H01）**：`DBTX` 方法（含 `EmailTakenTx`/`FindUserIDByNameTx`/`EnsureUserOrgTx`/`SeedUserOrgFeaturesTx`/摘要/校验）在启动期使用同一 pinned `*sql.Conn`，在 Phase I/运行期只使用 `DB.conn.BeginTx` 得到的同一物理连接上的唯一 `*sql.Tx`；禁止事务外另开 `d.conn` 调用、内部 commit/goroutine 独立写/旧函数；`_txlock=immediate` 经驱动测试发出 `BEGIN IMMEDIATE`；Step B 在 UPDATE 前调用 `ValidateClosedInitDataTx(tx)`（允许 state=INITIALIZING），UPDATE state=CLOSED 后调用 `ValidateClosedInitTx(tx)`；失败回滚无部分数据/latch；提交未知 OUTCOME_UNKNOWN；跨进程仅一个成功、锁冲突 fail closed、死锁/第二连接注入被拒绝。
9. **INITIALIZING/BROKEN 恢复**：Step A 后/Step B 中崩溃、部分数据、状态不一致、Step B commit 成功响应丢失、BROKEN 重启等与 §5.1.2.4 矩阵逐项一致；禁止 `INITIALIZING→CLOSED` 自动推断；BROKEN 无常驻/无 identity/不可恢复；Harness 任何超时/歧义销毁 runRoot。
10. **全分支门禁/超时/setupToken/旧库**：OPEN 只创建全新管理员/组织；OPEN 命中已有用户/空密码激活分支全部拒绝（无 DB 变更/token）；CLOSED/INITIALIZING/BROKEN/状态异常所有 `/api/set-password` 分支拒绝；当前源码 `server.go:347-375` 分支需测试覆盖；setupToken 不假设一次性/限时；CLOSED 持久化重启保持；旧库/状态损坏不自动 OPEN/不迁移。

11. **singleOpenConnector/全库 DB 访问合同（R7-H01）**：guard 模式底层 `SQLiteDriver.Open` 全进程只调用 1 次；`SetMaxOpenConns(1)`/`SetMaxIdleConns(1)`/`SetConnMaxLifetime(0)`/`SetConnMaxIdleTime(0)`；第二次底层 `Open` 返回 `db_second_connection_forbidden`；S2-S5 `*sql.Conn` 被 pin，S5 后 `Close()` 归还单开池；S6/S7 通过同一 `DB.conn` 的 `*sql.DB` 运行，`LoadOrCreateSecret`/181 个现有方法不需重写 DBTX；`DB.Stats().OpenConnections==1` 且物理 fd/dev+ino 不变；任何 `sql.Open`/`db.Close`/连接池扩池/重连失败必须 fail closed；并发请求在 `MaxOpenConns(1)` 下串行（不承诺并发读）。
12. **BootstrapFresh 直接执行器（R7-H02；R9-L01）**：31 个现有 `*.up.sql` 依次在同一 `*sql.Tx` 内 `Exec`（含 FTS5/ALTER TABLE DROP COLUMN/索引名冲突）；生成 `schema_migrations(version,dirty)`、`schema_sha256(version,sha256)`（§5.1.2.8.1 固定测试向量的全量 SQL SHA-256）、`e2e_init_state`、roles 3 行；不得调用 `sqlite3.WithInstance`/`migrate.NewWithInstance`/`m.Up`/`SetVersion`；失败/回滚/commit 未知不重试。
13. **Vite 自身 esbuild/Worker 守卫（R7-H03）**：允许清单仅 `esbuild` 0.21.5 service 子进程（`--service=0.21.5 --ping`，PPID=Vite PID，同 runId/role/UID/cwd）与 Vite/esbuild worker（workerData.esbuildVersion=0.21.5，继承 guard sentinel）；维护 worker 内 `import()`/fs/spawn 的阻断/记录；其他 spawn/exec/Worker 即 abort；无法证明 Worker 覆盖 → Mode A `UNSUPPORTED`；验证 Vite 5.4.21 `dep-BK3b2jBa.js:19,29,36,19520,19684` 与 esbuild `main.js:1975,2097-2101` 的实测路径。
14. **运行期 CLOSED 不变量（R7-M04）**：`PATCH/DELETE /api/admin/users/{id}` 等改变初始管理员/初始组织/成员关系的成功写操作后，在同一单开池连接执行 `ValidateClosedInitTx`；失败立即关闭 HTTP/identity、记录 `closed_invariant_violated`，不得继续 CLOSED API。
15. **Vite route-probe 契约（R7-M06）**：`/api/__e2e/routes` 的 `routeID` 与 `routeSetHash` 按 §4.8.1 的规范排序/哈希定义；`route-probe` 基于 `GetRoutesReadOnly()` 只匹配不执行 handler；提供 concrete path 规则与固定测试向量；所有 method/path 经 Vite/直连 Go 的 routeID/matchedPattern/响应签名/实例 token 一致。

16. **连接级 PRAGMA 生命周期（R8-H01/H02）**：S2 读回 `query_only=1`/`foreign_keys=0`；S4 写前 `query_only=0` 读回 0；`query_only=1` 下执行 DDL/UPDATE 返回 `SQLITE_READONLY` 反例；FRESH 在 `BEGIN IMMEDIATE` 前 `foreign_keys=OFF` 读回 0，提交后 `foreign_keys=ON` 读回 1，`PRAGMA foreign_key_check` 无返回行；S5.5 读回 `query_only=0`/`foreign_keys=1`/`journal_mode=wal`；S6 `LoadOrCreateSecret` 写与 S7 `markInterruptedRuns` UPDATE 成功。
17. **FK 级联反例（R8-H02）**：FK=1 时 `DELETE FROM users` 级联删除 `user_orgs`/`user_org_feature`/`tasks`；FK=0 时该反例不得被 `ValidateClosedInitTx` 判为 CLOSED 完整（防止 FK OFF 掩盖初始管理员被删/降级）；所有 CLOSED 完整性校验在读回 FK=1 的连接上执行。
18. **`schema_sha256`/白名单（R8-M01；R9-L01）**：`BootstrapFresh` 后 `schema_migrations.version==31` 且 `dirty=0`；`schema_sha256` 单行值精确等于 §5.1.2.8.1 的 `cc3ac983b43ec8d4ec22ae29a337577e8a503b0861f0a119f982e162d0659e50`（28687 字节无分隔符拼接、31 文件固定顺序、注释和末尾换行原样保留）；`roles` 恰好 3 行且无重复插入；`schema_sha256` 作为元数据白名单不触发 `CountBusinessRowsTx` 非空拒绝；固定向量/清单 hash/hex 文本 hash/分隔符/换序/注释剥离/末尾换行变动/`.down.sql` 纳入/运行时磁盘内容等反例均 `schema_sha256_mismatch` fail closed；表缺失/版本不符/SHA 不符/额外表 → fail closed。
19. **sqlite-vec/FTS5/Auto（R8-M02）**：`sqlitevec.Auto()` 首个 Open 前调用计数==1 且 `sqlite3_auto_extension` 返回值检查失败时 `sqlite_open_unsupported`；`-tags sqlite_fts5` 与 CGO 静态 `vec0` 下 `file_chunk_fts`/`file_chunk_vec` 可创建和查询；禁止额外 `sql.Open`/第二连接（第二次 `Open` 返回 `db_second_connection_forbidden`）。
20. **RAG 启动副作用与 main.go 分支（R8-M02）**：`NewAssembleOnly`/S6/OPEN 不调用 `EnsureVecIndex`/`EnsureFTS`；`Embedding.Enabled()==false` 零调用；`RunStartupRecovery` 仅有效 CLOSED 后调用两者；guard 启动未进入 `db.Open`，legacy 仍走 `db.Open`；单测/AST/启动日志断言。

#### 5.1.4 Harness 端初始化与真实认证协议

1. **setupToken 的真实语义（源码事实，不假设）**：
   - 当前源码 `/api/set-password` 仅在 `cfg.Auth.AdminSetupToken != ""` 时校验 `setupToken`（恒定时间比较）；**不一次性、不限时、无限流**；`FindUserByEmail`/`HasAnyUser`/`EnsureOrg`/`UpsertUserWithEmail` 非同一事务；已存在且 `pwdHash==""` 的用户有免旧密码激活分支（`server.go:347-375`），`/api/login` 拒绝空密码用户（`server.go:280-283`）。这些不能作为安全保证；守卫状态机/原子保护/全分支门禁/CLOSED 拒绝是必须新增的服务端前置。
   - Harness 生成的 `admin_setup_token` 使用密码学随机（`secrets.token_hex(32)`，64 hex），只写临时 config(0600) + 内存；不出现在日志/artifacts/浏览器；同 UID 可读 config 属信任边界；初始化成功后清除内存。
2. **Phase I 入口门控（R5-01/02/03/R6）**：Harness 已在全新 runRoot 以 dirfd/独占创建空 `data/test.db`（记录 expected DB/data dir dev/ino，无 WAL/SHM/journal）并生成含身份字段的临时 config；Phase R 已通过 R2 的 Go `/proc/<pid>/fd` 精确 DB/WAL/SHM fd 身份复核与 §5.1.1 全部检查 + §4.8 guard（隔离环境 socket 全持有者/DB fd/Vite 冻结配置/运行时守卫/watcher/权威路由/实例 token/identity）；不满足直接 fail closed；**只发一次** `POST http://127.0.0.1:<backendPort>/api/set-password`（直连后端、禁用代理、不经 Vite）：
   `{orgId: "e2e-<runId>", name: "e2e-admin", email: "e2e-admin-<runId>@example.invalid", newPassword: <32+字节随机>, setupToken: <64 hex>}`；
   发送前再次 guard 并携带当前 epoch；响应后立即 guard + 后置 identity 核验。**禁止自动重试**：若响应超时/连接中断/读取被中断/结果不明确，记录 `OUTCOME_UNKNOWN`（不得当作失败后重试或成功继续）；若身份守卫失败按 §4.8 进入取消状态机/关闭连接/强制处理页面；立即进入 CLEANUP/CLEANUP_FAILED/DESTROYED 销毁整个 runRoot（若未能验证服务端停止则 CLEANUP_FAILED 保留现场报告）；需要时以全新 runRoot/新 Harness-created DB/port/nonce/config 新建实例（旧实例/旧 DB 永不重用）。
3. **初始化响应与后置只读核验**：
   - 期望 HTTP 200、`code=0`，返回真实 `token` 与 `user`；任一步失败/非预期字段/`OUTCOME_UNKNOWN`/`BROKEN` 迹象 → FAIL 清理；
   - **成功后（或收到 200 后）再次只读调用 identity（直连后端+Phase R 相同验证，含 DB 文件/连接 fd/WAL/SHM 身份、socket 持有者、namespace、Vite 冻结配置/运行时守卫/watcher/权威路由/实例 token/代理 identity）**，确认：`initEndpointState === "CLOSED"`、`initStatePersisted === true`、`identityProtocolVersion/initGuardProtocolVersion/initGuardEnabled` 不变、PID/starttime/监听 socket/runId/configSha256/dbPathHash/config 摘要/DB main+WAL+SHM fd 身份未变；**管理员/初始组织/成员关系/状态完整性由服务端 `ValidateClosedInitTx` 在 Step B 与启动校验保证**；Harness 额外用返回 token 调用真实 `GET /api/userinfo` 核对 admin 用户/邮箱、组织、`isPlatformAdmin`/org 角色并与初始化参数/状态摘要一致；Harness 不直接读 DB、不依赖 identity 不存在的 admin/org 字段；若不符 → fail closed（清理，不重试）；
   - 成功后 Harness 状态机切到 `INIT_CLOSED`，清除 setupToken 内存，**本轮永不再调用 `/api/set-password`**；后续仅允许 `/api/login`、`/api/userinfo` 及业务 API；
   - 用返回 token 调 `GET /api/userinfo` 确认真实用户/组织/features；记录脱敏摘要；绝不记录密码/setupToken/token 到日志/artifacts。
4. **初始化后的真实登录与数据准备**：
   - `POST /api/login` `{account: email/name, password}` 获取另一枚服务端签发真实 token；校验 user/org 与初始化一致；生产式登录用例通过真实 `/login` 页面完成 UI 登录（Mode A/B 各自路径）；
   - 禁止 `test-token`/手写假 user JSON/跳过 `/api/userinfo`；禁止 `Page.addScriptToEvaluateOnNewDocument` fetch mock；
   - 允许对桌宠聚焦用例在真实登录后，将**服务端真实签发 token + 真实 user** 写入 localStorage（同源页面 `Runtime.evaluate` 或导航到同源后设置），不得伪造用户字段；
   - 额外用户/业务数据通过真实 API 创建（`POST /api/admin/users`、`POST /api/tasks/{id}`、创建 job 等），字段带 `e2e-<runId>` 前缀；仅存临时 DB；任一步失败立即进入统一清理；
   - 登录失败测试注意 `/api/login` 每 IP 每分钟 5 次失败限流（`middleware.go:114-137`），避免误触发影响后续用例。

### 5.2 测试数据创建与清理矩阵（修订）

| 数据 | 创建方式 | 清理方式 | 备注 |
|---|---|---|---|
| 组织 + 首个 admin | Phase I 单发 `POST /api/set-password`（随机 setupToken/密码/邮箱，直连后端；前置运行时能力门控 INIT_GUARD/OPEN/persisted） | 删除临时 DB（runRoot 清理） | 仅对已通过 socket/身份/DB 验证的 temp DB；成功后 identity 必须显示 CLOSED/persisted；不依赖 setupToken 一次性/并发安全；初始化守卫/状态机/原子保护为服务端前置 |
| 普通测试用户 | admin token → `POST /api/admin/users` | 删除临时 DB | 用户名/邮箱带 runId |
| 任务/文件/Job 等业务数据 | 真实 API（带 runId 唯一前缀） | 删除临时 DB；必要时 API 清理非必需 | 不直接写 DB；只操作临时实例 |
| 认证 token | `/api/set-password` 或 `/api/login` 响应 | 随进程/浏览器 profile/临时文件清理 | 真实 HMAC token，绝不落入 artifacts 日志 |
| 浏览器 profile/localStorage | 每测试独立 Chrome profile；真实 token 写入 | 删除 profile 目录 | 不跨测试共享 localStorage |
| 失败时半初始化数据 | 仅在临时 DB 中产生 | 进程清理后删除整个 runRoot（含 DB/WAL/SHM） | 不重试初始化；不遗留到下次运行 |

### 5.3 AI Mock 与真实服务边界（修订）

| 模式 | 配置/行为 | 用途 | 状态/安全结论 |
|---|---|---|---|
| `AI_MODE=off`（默认） | 临时配置 `ai.chat.gateways: []`（或无可用 gateway）；前端 `aiEnabled` 默认 false（`PetLayer.vue:121-124`）；若测试显式开启 `aiEnabled`，`POST /api/pet/think` 返回 503 `CodeAINotConfigured`，**不发起上游请求**；前端回退本地规则 | 验证真实后端未配置 AI 的失败回退；无费用 | PASS（源码事实：`aipet.go:196-200`；`config.go:214-217`）；仍需配置/日志断言 |
| `AI_MODE=local-stub`（可选） | Harness 启动 `<runRoot>/ai-stub.py`，仅绑定 `127.0.0.1:<stubPort>`（runId 归属校验）；临时配置 gateway `base_url` 精确为 `http://127.0.0.1:<stubPort>/...`、`api_key=e2e-local-key`；**preflight 必须解析有效配置并断言 host/port 精确匹配 stub 且仅 loopback**；stub 返回固定严格 JSON intent；记录脱敏请求计数 | 验证真实 Go `/api/pet/think` → 前端 `PetIntent` 校验/执行链路，不访问外网 | UNKNOWN（实施后验证）；设计边界：仅替代外部 LLM，不替代 Go 后端/认证/业务 API；无真实凭据/费用 |
| `AI_MODE=real`（禁止） | Harness preflight 拒绝；子进程移除 `AI_*`/`*_API_KEY`；临时配置永不写真实网关 | — | 明确不提供 |

**边界声明**：AI local-stub 只是**外部模型上游**的本地替代品；真实认证、Go 路由、SQLite、前端/桌宠代码全部执行。测试中不得用浏览器 fetch mock 替代 `/api/pet/think` 或任何业务 API。

---

## 6. 桌宠测试接入与 Mode A/B 执行边界（B-05 修订）

### 6.1 Mode A（主模式，复用现有 UI 测试）

- **浏览器请求路径**：`Browser → Vite(127.0.0.1:<vitePort>) → /api proxy → Go backend(127.0.0.1:<backendPort>)`；页面 `/` 与 `/src/*` 由 Vite 提供，`/api/*` 由 Vite 代理到本次后端。
- **构建**：Go 后端 embed 需要 `frontend/dist`，因此启动前仍由 Harness/CI 构建 dist 并编译 Go（见 §4.1.1）；Vite 本身使用 `frontend/src` 源码。
- **Vite readiness**：独立于后端 readiness（§4.3 R5、§4.8.1）：按 §4.7 验证 Vite 监听 socket 在隔离环境稳定快照中全持有者恰好为 Vite PID、PID/starttime/cmdline/cwd/`WB_E2E_RUN_ID`/`WB_E2E_ROLE`/`VITE_API_TARGET` 精确值；启动前生成完整配置依赖清单（主 config/递归静态依赖/插件/`.env`+mode env/环境变量白名单/冻结配置与 guard 文件），不可解析/动态 import/运行时惰性读取/插件副作用无法证明 → Mode A UNSUPPORTED/fail closed；启动**冻结配置 + `vite-runtime-guard.mjs`**（哈希绑定、只读），校验代理实例 token/运行时守卫无违规/父目录 watcher 覆盖与心跳/权威路由清单与 `/api/__e2e/route-probe` 经 Vite 与直连 Go 一致（不只 identity 端点；禁止通用 OPTIONS 204 充当路由证明）；`GET Vite /` 200；`GET Vite /api/__e2e/identity` 带 `X-E2E-Nonce` 与直连 identity 精确字段一致且无 nonce 回显；不放宽匹配；运行期由 §4.8 guard/取消状态机在关键阶段/写前后及 watcher 事件中复核（watcher 不可靠/动态/配置/路由/token/守卫违规即取消/UNSUPPORTED，不能假设同 PID 内部重启必改 inode，token/hash 不证明保留同插件行为的内存重启）。
- **适配现有 UI 测试**（未来测试修改，不改变桌宠架构/业务）：
  - 禁用/移除 `MOCK`（不注入 fetch mock）；不写 `test-token`/假用户；使用真实登录后 token/user（或真实登录页面流程）；
  - 保留 Vite DEV 下的现有调试钩子供测试断言；
  - 后端真实请求验证方式：不能仅凭浏览器 Network 事件（Mode A 下浏览器看到的都是 Vite origin）；必须结合：① Vite 代理身份自检（R5）；② 后端实际访问日志 `preview.log`（脱敏）中对应 `/api/*` 记录；③ 测试场景无 fetch mock/无假 token；
  - 现有 mock 期望（如 `/api/userinfo` 固定 features、空 tasks/tree）在 10.1A-3 对照真实空 DB 首次 admin 响应校准；只改测试期望；
  - 现有测试脚本固定默认端口需改为**缺参 fail-closed**（真实 E2E 必须由 Harness 显式传 Chrome 端口/Base URL；禁止回退到 9500-9533/4020/4022）。
- **Mode A 范围**：优先接入 `stage9_2` UI（应用就绪、开关/关闭、路由/隐藏、生命周期）与 `stage9_2_r4` UI（世界移动/双开关/按需刷新）中不依赖 mock 数据语义的子集；完整 18 项是否全部跑真实模式由 10.1A-3 逐项评估，未确认标 `UNKNOWN`。

### 6.2 Mode B（Go embedded dist 同源 smoke）

- **目的**：验证生产构建形态下 Go 二进制同源提供 embed 静态资源与 `/api`，不经过 Vite 代理；与 Mode A 的深度 UI 测试区分，避免重复。
- **启动方式**：
  1. 构建最新 `frontend/dist`（见 §4.1.1）；
  2. 编译 Go 二进制 embed dist；
  3. 用 Harness 本轮独占创建的临时 DB/config/static/log/HOME/runId 启动 Go 后端；Phase R 只读身份/就绪校验（含 §4.7 Go socket 全持有者/CDP 允许规则、§5.1.2 DB/data dir 身份、pinned main fd 恰好 1、WAL/SHM 精确 fd）通过；**不启动 Vite**；
  4. 浏览器直接访问 `http://127.0.0.1:<backendPort>/`（同源页面与 `/api`）；启动后及每个关键阶段按 §4.8 校验浏览器实际 origin/URL 精确等于该地址、Go 监听 socket/main+WAL+SHM fd 身份未变、Chrome CDP 持有者等于 `cdpAllowedHolders`；真实登录；
  5. 失败/清理路径与 Mode A 一致；无 DEV 钩子，仅使用公开 DOM/网络/Console/截图。
- **测试范围（最小 smoke 清单，实施后验证）**：
  - `B-01` 同源页面与静态资源：`GET /` 200 HTML（embed index）；`/assets/*` JS/CSS 200 且源自 Go 后端；响应中无 `/src/main.ts` 开发入口；
  - `B-02` 无 DEV 调试钩子：页面加载后 `window.__petRuntime`、`window.__petWorldMove`、`window.__petAI` 均为 undefined（或不存在）；若存在则 FAIL（构建污染）；
  - `B-03` 真实登录：通过 `/login` UI 提交真实账号密码 → 跳转首页，同源 `GET /api/userinfo` 200，真实 token 写入 localStorage；无假 token/无 fetch mock；
  - `B-04` 桌宠基础可用：启用桌面宠物设置后 `.pet`/canvas 渲染出现；通过设置面板关闭后 `.pet-launcher` 状态正确；无 Console error/未处理异常；
  - `B-05` 真实 API 同源：至少 `/api/userinfo`、`/api/tree`、`/api/tasks` 等请求由 Go 后端处理（后端 `preview.log` 证实同源请求，不是 Vite 代理）。
- **退出条件**：以上 smoke 全部 PASS；所有页面/静态/API 请求均由 Go 同源提供（无 Vite 进程/无 Vite origin）；Console 无 error、无异常；进程清理/端口释放验证通过；失败时保留脱敏 artifacts 且清理进程。

### 6.3 Mode A/B 验收边界对照（避免重复测试）

| 测试类别 | Mode A | Mode B |
|---|---|---|
| 真实认证页面/登录流程 | 是（Vite 页面 → 代理 → Go） | 是（Go 同源页面） |
| 桌宠深层 UI/行为/生命周期/业务事件 | 主覆盖（复用选定 UI 测试，DEV 钩子 + 真实后端） | 不做深层（无 DEV 钩子）；仅基础渲染/关闭 smoke |
| UIWorld 移动/世界几何 | 主覆盖（现有 UI 测试） | 不做（仅生产 embed/同源 smoke） |
| 静态资源/embed 同源 | 不作为主验证（页面由 Vite 提供） | **核心覆盖** |
| 无 DEV 调试钩子泄漏 | 不验证（DEV 模式固有存在） | **核心覆盖** |
| 请求路径 | Browser→Vite→代理→Go | Browser→Go 同源 |
| AI 边界（off/local-stub） | 可选（按场景） | 可选或仅 off 验证，不重复全量 |

### 6.4 真实业务事件与生命周期验证场景（保持设计，不修改架构）

| 场景 | 真实链路 | 断言（不修改架构） | 状态/限制 |
|---|---|---|---|
| 真实登录与业务请求 | 真实 `/login` 页面或 API → 真实 token → `/api/userinfo`、`/api/tree`、`/api/tasks` | 真实后端日志 `preview.log` + 无 fetch mock + 无 console error/exception；localStorage 为真实 token；Mode A 需 R6 冻结配置/运行时守卫/权威路由/代理实例身份证明 | PASS（设计）；实现 UNKNOWN |
| 业务 UI 信号影响桌宠 | 打开真实 AI 面板触发 `workbench:ai-open` → BusinessBridge `business:ui-signal(ai-panel-opened)` → `behaviorPolicy` 开启时 BehaviorPolicy 产出 `look` 提案 → PetLayer 消费 | DEV 钩子（Mode A）或 DOM `data-state` 观察到 `look`；真实后端无关联请求伪造；无 mock token | 需确认真实 AI 面板可打开（不接真实 AI 服务）；状态 UNKNOWN（待验证） |
| 真实业务动作事件 | 在前端触发 `POST /api/jobs/:id/run`（真实 job 由临时 DB/API 创建）→ `platform/events/business.ts` 包装的真实 fetch 产生 `business:action-started/succeeded` → 桌宠事件/行为预算 | 后端 `preview.log`/DB 记录真实请求；桌宠收到对应白名单事件（DEV 钩子/诊断查询）；无文本/敏感内容进入事件 | 需按 BusinessBridge 白名单确认 job.run 路径；状态 UNKNOWN |
| 关闭桌宠 | 设置面板关闭 `启用桌面宠物` | Runtime/观察器停止、无后续 `/api` 触发、`.pet-launcher` 状态正确、无残留 timer/rAF（Mode A DEV 探针）；Mode B 看 DOM/console | 可复用现有 UI 逻辑（真实后端数据） |
| 页面隐藏/恢复 | CDP 生命周期/可见性模拟（如支持的 CDP 方法）或真实切换 tab/窗口 | PetLayer 取消世界移动/挂起 AI/停位置循环；后端日志无泄漏请求；恢复后正确重建 | CDP 能力 UNKNOWN；不得用 fetch mock 代替 |
| 路由切换/卸载 | 真实路由跳转与 `Page.navigate` 离开再返回/卸载 | 路由切换事件脱敏、观察器重建/释放、无残留 timer/rAF/listener、无未处理异常；首页重新加载真实 `/api/userinfo` | 可复用现有 UI 逻辑；真实 token 保持 |
| AI 边界 | `AI_MODE=off`：验证 `/api/pet/think` 503 回退本地规则且无外网请求；`local-stub`：验证真实请求到本地 stub 并执行 intent | 后端/stub 请求计数、响应校验、无真实 AI 凭据/费用；前端不读 UIWorldSnapshot/不越权 | off PASS（源码事实）；stub UNKNOWN（待实现/验证） |

### 6.5 不修改桌宠架构的边界

- 不改变 `PetLayer` 位置/物理/交互唯一权威、`Pet2D` 受控渲染、单一 `scheduleNext()` 行为调度、FeatureFlags 默认关闭、AI 不读 `UIWorldSnapshot`/不控坐标、Overlay 不修改真实 DOM 等既有边界。
- 不新增生产调试接口用于测试；仅允许上述**测试专用只读身份/能力探针**（默认关闭、`X-E2E-Nonce` 请求头、不回显 nonce）、`server.host`、初始化守卫状态机/原子保护等在 Phase 0 最小新增并验收，均属于 10.1A-3 前置评审范围，不触碰桌宠架构。
- Harness 不直接修改前端业务模块内部状态来模拟事件；测试事件必须由真实 UI 交互/真实 API 请求触发。

---

## 7. 失败诊断与清理（修订）

### 7.1 成功路径

1. 所有测试 PASS；采集轻量汇总（用例名/断言数/耗时/关键状态）。
2. 按 §4.4 顺序停止所有已归属进程组、`wait()` 回收、残留验证（已归属 PID/PGID 不存在、端口已释放；未匹配进程不处理）。
3. 删除 `runRoot`（DB/WAL/SHM/static/logs/profiles/home/bin/stub/config/pids.json）；不保留诊断产物；仅输出摘要与退出码 0。

### 7.2 失败路径（B-06 修订）

1. **采集 → 逐验证停进程 → CLEAN 时复制脱敏产物并删 runRoot / CLEANUP_FAILED 时保留现场**（清理进程优先于最终报告输出）：
   - 收集每测试：result JSON、Console error/warning、未处理异常、网络请求失败（method/路径/状态/耗时；**脱敏 headers/body/token/password/setupToken**）、失败截图（仅非登录/非敏感页面，或不含密码输入状态；登录步骤失败不截图输入框）；
   - 收集后端：`backend.stdout.log`、**`preview.log`**（实际访问日志；脱敏 `Authorization`/邮箱/查询中的分享 token 等）、进程退出码/信号；
   - 收集身份/清理摘要：身份校验结果（脱敏 nonce 掩码）、各 PID/PGID 的 TERM/KILL/wait 结果、归属校验证据、残留检查 `cleanup.json`。
2. 按 §4.2/§4.4 **逐 PID/逐成员验证**后停止并回收已验证子进程（取消/身份失败先执行 §4.8.2 ABORT 状态机）；任何已发未回或结果不明确写请求标 `OUTCOME_UNKNOWN`，不得重试初始化/继续测试/复用 DB 或 runRoot；**只有所有已验证目标确认退出、无未验证成员/残留/suspect、端口/DB fd/WAL/SHM 全部释放才判定清理成功 `CLEANUP→DESTROYED`**；若清理失败/存在残余或无法验证服务端停止 → 进入 `CLEANUP_FAILED`：不得报告安全终止、保留 runRoot 现场证据、报告 residual/suspect/outcomeUnknown，并要求人工或临时 VM 销毁。
3. 清理成功路径：将脱敏诊断产物复制到 `artifactsRoot/<runId>`（权限 0700）；保留 runId/端口/模式/临时 config 摘要（不含 setupToken/密码/token/nonce 明文）；删除 `runRoot`（含 DB/WAL/SHM/journal/static/logs/profiles/home/config/边车锁等，避免测试数据残留）。`CLEANUP_FAILED` 路径仅在不破坏取证/不掩盖残余的前提下采集脱敏摘要，不删除 runRoot。
4. 输出 artifacts 路径、失败摘要、清理状态（`CLEAN`/`FAILED`）、未终止/OUTCOME_UNKNOWN 残余说明，退出非零；CI 仅失败时上传脱敏目录（见 §8.3）；若 `CLEANUP_FAILED` 则报告需人工/VM 销毁。

### 7.3 成功/失败清理对照

| 项目 | 成功 | 失败/取消 |
|---|---|---|
| 已验证进程（Go/Vite/Chrome 树/AI stub） | 逐个验证后停止并回收 | **逐 PID/逐成员验证后停止回收**；归属不符/未验证成员不 kill；残留/失败进入 `CLEANUP_FAILED` |
| 残留检测 | 已验证 PID/PGID 无残留、端口/DB fd 释放为 0 | 清理 CLEAN 时无残余；否则 `CLEANUP_FAILED` 报告 residual/suspect/terminationVerified=false |
| runRoot（DB/WAL/SHM/journal/static/logs/profiles/home/config/边车锁） | 删除 | 清理 CLEAN 时先脱敏复制诊断再删除；`CLEANUP_FAILED` 保留现场不删除 |
| 诊断产物 | 不保留 | 保留到 `artifactsRoot/<runId>`（CLEANUP_FAILED 额外保留 runRoot 证据） |
| 退出码/报告 | 0；清理 CLEAN | 非零（FAIL/UNKNOWN）；清理 CLEAN 或 `CLEANUP_FAILED` 明确区分，不得误报安全终止 |

---

## 8. CI Job 设计（仅建议，未配置，当前 FAIL/UNKNOWN）

> 当前仓库无 CI（FAIL，源码事实）；以下全部为未来实施建议（UNKNOWN），本任务不新增 CI 文件。不引入新浏览器测试框架/外部服务。

### 8.1 Job 设计表（B-06 修订）

| Job | 依赖/并行关系 | 工具/依赖 | 构建顺序 | 主要步骤 | 缓存 | 失败产物 |
|---|---|---|---|---|---|---|
| `go-test` | 独立；每个 PR/push；不依赖其他 job | Go 1.25、gcc（CGO）、Node + pnpm | 先 `pnpm install --frozen-lockfile && pnpm build` 生成 `frontend/dist`（Go embed 必需）→ `CGO_ENABLED=1 go test -tags sqlite_fts5 -count=1 ./...` | checkout → setup-go/node/gcc → frontend build → go test | pnpm store（key 含 lockfile/Node）；Go module/build cache（key 含 go.mod/go.sum/Go 版本/tag）；**不缓存 frontend/dist** | 失败保留 go test 输出/可选 artifact（无 DB） |
| `pet-test` | 独立；每个 PR/push；不依赖其他 job | Node 22 + pnpm、Python 3.11 + `websockets`、Chrome（runner 预装或显式安装；**不用 Playwright**） | `cd frontend && pnpm install --frozen-lockfile`（Vite dev 读取源码，无需 build dist）→ `make test-pet` | checkout → setup-node/pnpm → setup-python + pin websockets → verify/install Chrome → `make test-pet` | pnpm store；不缓存临时 profile/日志/产物 | **需先扩展现有 runner 保留失败产物**，再上传脱敏 artifacts（当前 runner 临时产物会删除） |
| `pet-real-e2e` | **独立 job**：不设置 `needs` 依赖基础 job（基础 job 无论 E2E 成败都运行/报告）；初期设为非阻断/advisory，稳定后再评估是否升级门禁 | 同 `pet-test` + Go 1.25/gcc + Node/pnpm（构建 dist/Go）；无外部数据库/邮件/AI | 1) `pnpm install --frozen-lockfile && pnpm build` → `frontend/dist`；2) 临时 `go build -tags sqlite_fts5 -o <runRoot>/bin/workbench ./cmd/workbench`；3) 运行 Harness（Mode A 选定 UI + Mode B smoke，按 §6） | checkout → setup-go/node/python/Chrome → frontend build + Go build → Harness（`AI_MODE=off` 默认，`local-stub` 可选）→ 清理校验 → 仅失败上传 artifacts | pnpm/Go cache；**不缓存 runRoot/DB/profiles/artifacts/frontend/dist** | 上传 `artifactsRoot/<runId>`（脱敏后端日志+`preview.log`+Console/异常/请求失败/截图/退出状态/cleanup.json） |

### 8.2 构建顺序与缓存键（B-06 修订）

1. **frontend/dist 生成时机**：
   - `go-test` 与 `pet-real-e2e` 在 Go test/build **之前**由 CI build step 执行 `pnpm install --frozen-lockfile && pnpm build`；这是 `embed.go:10` 的强依赖；`frontend/dist` 为 gitignored 构建产物，不作为缓存输入。
   - `pet-test` 仅运行 Vite dev，不需要 dist；不得误加构建步骤导致冗余，也不能因此假设 Go 构建不需要 dist。
   - `pet-real-e2e` 中 Harness 记录 `frontend/dist/index.html` 与 asset 哈希/构建日志；若调用方选择预先构建，必须由 CI 在同 job 内先构建，Harness 再校验存在/非空/哈希，不使用跨 job 过期 dist。
2. **缓存键定义（若未来启用缓存）**：
   - pnpm store：`key = <os>-node<major>-pnpm-<hashFiles('frontend/pnpm-lock.yaml','frontend/package.json')>`；只缓存依赖包，不缓存 `node_modules/.vite`。
   - Go module/build cache：`key` 包含 Go 版本、`go.mod`/`go.sum` 哈希与 build tags（`sqlite_fts5`）；Go build cache 自身对嵌入文件内容敏感，但 CI 仍每次重建 dist。
   - **禁止缓存** `frontend/dist`（最小方案每次重建，避免 stale embed）；若未来确有缓存需求，其 key 必须覆盖 `frontend/pnpm-lock.yaml`、`frontend/package.json`、`frontend/vite.config.ts`、`frontend/tsconfig*.json`、`frontend/index.html`、`frontend/src/**`、构建脚本与 Node/pnpm 版本（任一变化必须失效）。
   - **禁止缓存** `data/`、`logs/`、`preview/`、临时 DB、`runRoot`、Chrome profiles、失败 artifacts。
3. **Job 依赖策略**：
   - `go-test` 与 `pet-test` 可并行；`pet-real-e2e` 作为**独立 job**，不对基础 job 设置阻塞性 `needs`，确保基础测试在任何情况下都执行并回报；E2E 失败不取消/阻断基础 job 运行（若 CI 平台支持 `fail-fast`/并行取消策略，应显式关闭对基础 job 的连带取消）。
   - E2E rollout：初始设为 non-blocking/advisory（可见失败但不阻塞合并），待 10.1A-3 验收与重复运行稳定后再评估是否升级为必需检查（待审核决策）。
   - 若 E2E harness 尚未合入/未闭环前置，不创建/不启用 `pet-real-e2e` job（当前保持无 CI 文件）。

### 8.3 失败产物策略（收集/脱敏/保留/清理）

- **收集（仅失败）**：`artifactsRoot/<runId>` 由 Harness 在失败清理阶段生成；内容限 §7.2 清单；必须包含 `cleanup.json`、`summary.json`、后端 stdout、实际 `preview.log`、per-test result/Console/exception/失败请求/截图。
- **脱敏**：统一 scrubber 在复制前处理：删除/掩码 `Authorization`/`Cookie`/`X-Org-Id`、token、密码、`setupToken`、`nonce` 完整值、邮箱（脱敏/掩码）、路径中的分享 token、请求/响应 body；网络失败只记录方法/路径模板/状态/耗时/错误类别；不收集 localStorage 全文；截图不包含登录密码输入状态；无法保证脱敏时宁可不保留该文件。
- **保留/清理**：成功时删除 runRoot 且不上传；失败时上传脱敏 artifact，CI artifact retention 由 job 配置（建议短期如 7 天，实施时确定）；本地产物默认 `$TMPDIR/workbench-e2e-artifacts/<runId>`，需定期清理策略（避免堆积）；不将 artifacts 写入 Git 跟踪目录；`CLEANUP_FAILED` 时保留 runRoot 现场并另行上传脱敏摘要，由人工/临时 VM 销毁，不得按成功清理删除现场或上传敏感未脱敏数据。
- **CI 失败/超时/取消清理边界**：
  - Harness 自身 `finally`/signal trap 处理测试失败、超时（job 发 SIGTERM 有宽限时）、SIGINT/SIGTERM；超时/取消后的清理**不能保证**在 SIGKILL 后运行；
  - CI 建议使用 GitHub-hosted 临时 VM（job 结束 VM 销毁天然清理进程/临时目录）并配置 `timeout-minutes`；`if: always()` 清理/诊断步骤仅作为尽力而为，不保证取消时执行；
  - self-hosted runner 不保证 VM 销毁，必须保留人工核验残留流程（§4.5）；不得宣称 CI 绝对自动清理；
  - 状态：所有 CI 行为为 `UNKNOWN`（未实施），当前无 CI 事实为 FAIL。

### 8.4 其他 CI 要点

- CI 不注入真实 `AI_API_KEY`/`SMTP_*`/`.env`；变量清洗；临时配置关闭外部副作用（AI off 默认；local-stub 仅 loopback）。
- Python 仅依赖 `websockets`（显式版本锁定，具体版本实施时确定），不引入 Playwright/Selenium；Chrome 版本记录到日志；不引入新浏览器测试框架。
- `pet-test` 需要先扩展现有 runner 的失败产物保留（否则 CI 无法上传诊断）；该扩展列入 Phase 4/5 前置。

---

## 9. 关键安全审查证明（修订，区分现状/设计/前置；R7）

| 安全要求 | 设计机制 | 当前状态/前置条件 | 验证方式（实施后） |
|---|---|---|---|
| **1. 测试绝不访问默认 `data/workbench.db`（R5-01/R6-01/02）** | ① Harness 以 dirfd/`openat` 创建唯一 runRoot/data、独占空 `data/test.db`(0600) 并记录 DB 与 data 目录 dev/ino；WAL/SHM/journal 启动前不存在；② config 含 expected DB/data dir 身份、规范绝对 `database.path`；显式有效 config 同一原始字节读/校验/哈希/解析，禁 `config.Load` 回退/相对/未验证路径；③ Go `openat2`/逐级 dirfd 不跟随符号链接验证父目录/文件身份后关闭探测 fd（无 DB watchdog）；仅持有独立边车锁 `e2e-open.lock`；④ SQLite 仅用 `file:` URI `mode=rw&_query_only=1&_txlock=immediate`（禁止普通路径 DSN/`_journal_mode`；驱动事实 §5.1.2.1），S2-S5 启动窗口唯一 `*sql.Conn` 只读预检零写入，S5 后归还单开池；开库前后 `/proc/self/fd` 差集要求 main DB fd 恰好 1 个且匹配预期 dev/ino/规范路径/`PRAGMA database_list`；Harness 独立以 `/proc/<goPid>/fd` 精确集合核对（main/WAL/SHM/边车锁/无额外 DB 类 fd；禁止“至少一个 fd”）；⑤ WAL/SHM 仅由授权后的同一连接创建/绑定（0600/nlink=1/UID/dev+ino/fd 精确记录）；⑥ 任何身份/预检/驱动语义/WAL/平台失败发生在前，不监听/无 identity/无 secret/无可写 API，并退出；旧 `db.Open` 禁止用于 guard 启用路径 | 现状 FAIL（无 harness/默认路径/DB 身份验证，main 直接 db.Open 且 DSN 带 `_journal_mode=WAL`、`config.Load` 可回退）；设计覆盖；**前置**：Harness 创建/身份、Go `OpenVerified`/pinned 连接/配置字节绑定、边车锁、`server.host`/identity；测试 UNKNOWN | 驱动语义/缺失路径无创建/只读预检零写入；Harness dirfd/父目录/文件身份；Go/Harness `/proc/fd` 精确集合（含注入 watchdog/额外 fd/错文件必败）；symlink/硬链接/替换/竞争/预存在/非零/失败注入；WAL/SHM 身份/权限/预存在/替换；前后 stat 仓库 DB、runRoot 外无 DB/WAL/SHM |
| **2. 不触发邮件/定时任务/真实 AI 费用** | ① 临时配置关闭 schedule/email/MCP/code/embedding、AI off 默认；② 清洗 `AI_*`/`SMTP_*`/`EMAIL_*`/`MCP_*`/密钥；③ 启动日志断言无 `scheduler started`/`email notifier subscribed`；④ off 模式 `/api/pet/think` 503/50301 无上游（源码 `aipet.go:196-200`）；⑤ local-stub 仅 loopback 且 preflight 强校验有效 gateway URL/端口/stub 归属；⑥ 拒绝 `AI_MODE=real`；不加载 `.env` | 现状 FAIL（仓库 config.yaml 默认开启 schedule/email）；off 源码事实 PASS；local-stub 实现 UNKNOWN；注意 `mergeConfig` 布尔默认限制（当前 DefaultConfig false） | 临时配置内容断言；启动日志；`/api/pet/think` off 503；stub 仅 loopback 请求计数；CI 无密钥/外网依赖 |
| **3. 端口冲突不误连/不误写其他服务（R4-H01/R5-04/R6-M05）** | ① 仅 loopback 绑定（前置 `server.host=127.0.0.1`）+ 随机端口（只读阶段可重试最多 3 次，每次新 nonce/config/新 Harness-created DB）；② Phase R HTTP 仅 GET、不写 DB；③ **隔离环境前提**：独立临时 VM/容器独占且不共享 host PID/network namespace；Harness 位于隔离环境最外层 PID namespace（`/proc/self/ns/pid == /proc/1/ns/pid` 或自身 PID 1），同一 net namespace、`/proc` 无 hidepid、全候选 PID FD 可完整枚举；无法证明/嵌套/隐藏 → UNSUPPORTED/fail closed；④ **稳定双扫快照**：`/proc/net/tcp`+`tcp6` 唯一 LISTEN inode，隔离环境可见 PID `/proc/<pid>/fd` 持有者集合满足各服务规则（Go/Vite/AI stub 恰好目标 PID；Chrome CDP 必须等于显式记录且逐项验证的 `cdpAllowedHolders` Chrome 树成员，否则 UNSUPPORTED）；非原子扫描/PID 消失/新 PID/exec/starttime 变化稳定双扫不一致 fail closed；⑤ **DB 身份**：Harness 创建 DB/data dir dev+ino + Go pinned 连接唯一 main fd/WAL/SHM fd + Harness `/proc/goPid/fd` 精确集合复核；⑥ identity 带 `X-E2E-Nonce` 请求头、不回显；config 原始字节哈希/规范 dbPathHash 独立复算；⑦ Mode A 冻结配置/运行时守卫/authoritative 路由探针/watcher 活性/实例 token 与直连 identity 一致；Mode B origin/DB/socket；⑧ 非恶意边界：不抵御恶意同 UID/root；不证明宿主/其他隔离外 PID namespace；残余 TOCTOU/扫描竞态标 UNKNOWN，不声称绝对消除；运行期按 §4.8 取消状态机处理 | 现状 FAIL（无 host/identity/DB 身份/隔离 socket 验证实现）；设计覆盖；**前置**：Phase 0/1 实现；恶意同 UID/root/宿主隐藏 namespace 不在范围；平台不支持 → UNSUPPORTED/UNKNOWN | 占用端口/外来服务/错 nonce/配置 hash/错 PID/多持有者/fork 继承/dup 共享/权限不可读/hidepid/嵌套 PID namespace/扫描竞态/多监听者/DB 文件或连接 fd 替换/WAL/SHM 替换/代理错指/Mode B 错 origin/CDP 非 Chrome 树持有者故障注入：fail closed 且无 POST/无写入；验证不误杀 |
| **4. 异常退出不遗留/不误杀（R6-M07）** | ① 所有子进程 `WB_E2E_RUN_ID` + `start_new_session` + pids.json(starttime/cmdline/PGID/role)；② `finally`+trap；逐个 PID/逐成员验证（PID+starttime+runId+role+cmdline/exe/路径/UID/namespace，Chrome 树/helper 明确）；优先 pidfd_send_signal；不凭 leader 宽杀 PGID；③ 禁止 pkill/按端口杀；④ PGID/SIGKILL/脱离会话边界明确声明；⑤ 清理失败/未验证成员/残留/服务端未确认停止 → `CLEANUP_FAILED`：不报告安全终止、保留 runRoot/证据、要求人工/VM 销毁；⑥ 人工只读核验流程；CI 临时 VM/timeout 策略 | 现状 FAIL（现有 runner 有残留案例；main 无信号优雅退出）；设计覆盖自动路径；SIGKILL/脱离进程组/机器崩溃状态 UNKNOWN（无保证）；清理实现 UNKNOWN | 故障注入：失败/超时/SIGTERM/SIGKILL/子进程 setsid/PGID 含未验证成员/leader 退出/服务端仍执行/残留 suspect；断言已验证 PID 清理、未验证不 kill、`CLEANUP_FAILED` 报告准确、不误杀现有 workbench PID |
| **5. 测试数据不污染长期 Workbench 实例** | ① 独立临时 runRoot/DB/static/log/home/profile；② 不连接现有端口/DB；③ 测试数据带 runId 且仅临时 DB；④ 清理成功删除 runRoot（含 DB/WAL/SHM/journal/边车锁）；清理失败保留现场并 FAIL；⑤ artifacts 仅失败保留且脱敏；⑥ 不接触真实/开发账号，不 pkill；⑦ 预检+严格身份防误连（B-01） | 现状 FAIL（无 harness；默认路径风险）；设计覆盖且依赖 B-01/前置实现；实现 UNKNOWN | 运行前后仓库 data/logs stat/内容检查；确认仅 runRoot 创建 DB；清理后 runRoot 消失；现有 workbench PID/连接未变 |
| **6. 初始化安全/原子性/关闭入口（R4/R5/R6-01/02/03；R7-H01/H02）** | ① Harness 创建 DB/data dir 身份绑定，Go 以 `file:` URI `mode=rw&_query_only=1&_txlock=immediate` 只读预检（无 `_journal_mode`/普通路径 DSN），S2-S5 启动窗口 pinned 连接 fd 归属，S5 后归还 MaxOpenConns(1) 单开池/singleOpenConnector + Harness 精确 `/proc` 集合；失败不监听/无 identity/无 secret/无 API；② 状态机 `DISABLED→OPEN→INITIALIZING→CLOSED`+`BROKEN`；只有 Harness-created 空 DB 身份/只读分类通过后才由 guard 专用 BootstrapFresh 单事务直接执行 embed SQL（不调用 golang-migrate driver）并写 schema_migrations/schema_sha256/roles 3 行 + 写 `OPEN/fresh_bootstrap=1/db_dev/db_ino`；旧库/状态缺失/损坏/迁移版本不符/BROKEN 只读 fail closed，禁止先迁移；`INITIALIZING/部分数据/CLOSED 不完整` 条件转 BROKEN/fail closed，绝不自动 CLOSED/OPEN；③ 状态表加初始 org/admin ID/CHECK/单行；`ValidateClosedInitDataTx`（UPDATE 前）+ `ValidateClosedInitTx`（UPDATE 后）明确 SQL 不变量（admin/初始 org/active owner-or-admin/初始 ID/密码/schema 版本/DB 身份）；Harness 后置用真实 `/api/userinfo` 核验，不读 DB/不发明 identity 字段；④ 完整 DBTX API（含 EmailTakenTx/FindUserIDByNameTx/EnsureUserOrgTx/SeedUserOrgFeaturesTx/Validate/GetSummary）、pinned `*sql.Conn` 唯一事务所有者 `BeginTx`（`_txlock=immediate` 已验证）、无 d.conn/内部 commit/第二连接/旧函数；Step A CAS OPEN→INITIALIZING；Step B 单事务检查 INITIALIZING/空数据/创建全新 admin+org/写 initial IDs+CLOSED/校验并提交；失败回滚/latch；提交未知 OUTCOME_UNKNOWN；不依赖 mutex/MaxOpenConns(1)；⑤ 启动顺序 S0-S8（含 S5.5 pinned 归还）：文件/目录 dirfd→SQLite 只读预检零写入→只读分类→仅 fresh BootstrapFresh 单事务或 existing 只读校验（无迁移）→状态验证→S5.5 pinnedConn.Close→secret/NewAssembleOnly→仅有效 CLOSED `markInterruptedRuns`→最后 listener；`db.Open`/`markInterruptedRuns` 不在状态判定前；所有 fail-closed 早于 secret/业务恢复/listener/identity；⑥ `/api/set-password` 全分支（含 `server.go:347-375` 空密码激活）handler 前统一门禁，仅创建不激活 | 现状 FAIL（源码无守卫/状态机/事务 API/DB 身份/能力字段/路由探针，`db.Open` 内 migrate+markInterruptedRuns，空密码分支存在，EnsureOrg/Upsert/CreateUser 用 d.conn）；设计覆盖；**前置**：Phase 0 实现并验收；未完成前禁止初始化；R7：singleOpenConnector 单次 Open、S5.5 归还后 OpenConnections==1、BootstrapFresh 31 migration 单事务、Vite esbuild/Worker 允许清单/route-probe 契约 | 驱动语义/无创建/预检零写入；DB/data dir/文件替换/连接 fd 唯一/WAL+SHM 精确；只读旧库/状态缺失/损坏/迁移版本不符绝不迁移、业务表不被 markInterrupted 更新；fresh 单事务 migration/bootstrap 失败/回滚/中断/commit 未知/部分状态；`markInterruptedRuns` 仅有效 CLOSED；状态 schema/CLOSED 完整性/Tx API/跨进程 CAS/锁冲突/全分支空密码激活/仅创建/超时成功/OUTCOME_UNKNOWN 全部通过 |
| **7. 运行期身份守卫、Vite 运行时验证与取消状态机（R4/R5/R6-M06/M07；R7-H03/M06）** | ① IdentityGuard 事件 watcher（唯一所有者、pidfd/阻塞 wait/SIGCHLD、无高频轮询；不可用标 UNKNOWN/不得 PASS）+ 关键阶段/写前后重验进程/DB main+WAL+SHM fd 精确集合/隔离环境最外层稳定 socket 全持有者/namespace/identity/origin；② **Vite 严格模式**：完整依赖清单（含冻结配置/guard 文件/环境/插件）；动态 import/未知运行时读取/无法证明插件副作用 → UNSUPPORTED/fail closed；冻结配置 + Node 运行时守卫 preload 阻止/记录配置/代理/动态读取漂移，不可用则 UNSUPPORTED；仅 `/api`→本次 Go，权威路由清单 `/api/__e2e/routes` + 无副作用 `route-probe`（GetRoutesReadOnly 静态匹配，routeID/routeSetHash 规范）经 Vite/直连一致（禁止 OPTIONS 204 冒充）；`/__e2e/vite-identity` 仅 nonce 头存在性/格式校验，不是身份证明；父目录 watcher 覆盖清单/冻结文件/原子替换/删除重建/溢出/失效 + 独立低频率心跳/处理截止看门狗，不可靠 preflight fail closed/运行期 abort，不得 fallback 通过 AC-28；token/hash 不证明保留同插件行为的内存重启（UNKNOWN）；③ **取消状态机** `RUNNING→ABORT_REQUESTED→ABORTED→CLEANUP→DESTROYED/CLEANUP_FAILED` 不可逆；所有写/异步回调/重试/延迟步骤 epoch 检查；阻塞 HTTP timeout+shutdown/close；CDP 断开不视为页面停止，确认或强制终止严格归属 Chrome 树；已发未回 `OUTCOME_UNKNOWN` 禁止重试/继续测试/复用 DB/runRoot；清理逐 PID/逐成员验证，清理失败/残留/服务端未确认停止 → `CLEANUP_FAILED` 不报告安全终止、保留现场；④ nonce 可见性/边界与 runId 非秘密统一；恶意同 UID/root/TOCTOU/隐藏 namespace/宿主隔离前提标 UNKNOWN；不改 PetRuntime/PetLayer；**R7-H03**：Vite 5.4.21/esbuild 0.21.5 的 esbuild service 子进程与 Worker 为唯一允许清单，逐项验证 realpath/PPID/runId/role/UID/cwd/argv/workerData；Worker 继承 guard sentinel+fs/import allowlist；其他 spawn/exec/Worker 即 abort，无法证明则 Mode A UNSUPPORTED | 现状 FAIL（无 IdentityGuard/Vite 运行时守卫/权威路由/CLEANUP_FAILED）；设计覆盖；实现 UNKNOWN；平台 Linux 基线，其他 OS UNKNOWN；R7 Worker/esbuild 允许清单与 route-probe 实现 UNKNOWN | 退出 watcher 不可用/子进程退出/端口易主/PID 复用/权限不足/hidepid/嵌套 PID namespace/稳定扫描竞态/DB fd/WAL/SHM 变化/Vite 动态 import/惰性读取/插件副作用/运行时守卫不可用或违规/watcher 心跳缺失/溢出/原子替换删除重建/冻结文件变更/额外路由/权威 route-probe 不一致/token 或路由变化/同 PID 重启/阻塞 HTTP/CDP/页面异步回调重试/OUTCOME_UNKNOWN/清理失败与未验证 PGID 成员/CLEANUP_FAILED 故障注入 + 源码架构边界审查 |

---

## 10. Mermaid：架构、启动/执行/清理、初始化、取消状态机与失败路径（与正文同步；R8 修订）

> 说明：图中标注“【新增前置】”的组件/步骤是当前源码尚未实现、实施前必须新增的最小能力；不是现状。所有架构图、流程图、时序图、状态图均使用 Mermaid。**本机无 mermaid/mmdc 渲染器，以下仅做围栏闭合与 `loop/alt/opt/subgraph/end` 静态结构检查；渲染器级验证为 `UNKNOWN`**（见 §16.5 与交付检查；渲染验证不得标 PASS）。R8 图已同步：S4 的 `PRAGMA query_only=0`/`foreign_keys=OFF`/`journal_mode=WAL` 读回、FRESH 提交后 `foreign_keys=ON`+`foreign_key_check`、S5.5 连接状态读回与 pinned conn 归还、S6 RAG 副作用禁止、S7 仅 CLOSED 后恢复；`schema_sha256`/`sqlitevec.Auto` 的验收见 §5.1.2.8/§5.1.3 16-20。

### 10.1 启动/只读就绪/初始化/清理总览（时序）

```mermaid
sequenceDiagram
  participant H as Harness
  participant FS as 临时 runRoot/artifacts
  participant B as Go 后端
  participant V as Vite（Mode A）
  participant OS as Linux /proc/ns
  participant API as 只读/初始化 HTTP

  H->>FS: mkdtemp 唯一 runRoot(0700)；dirfd/openat 创建 data(0700) 与空 test.db(0600，O_CREAT/O_EXCL/O_NOFOLLOW)；记录 DB+data dir dev/ino；确认无 WAL/SHM/journal
  H->>H: 生成 config(0600，expected_db_dev/ino + expected_db_dir_dev/ino + runId/role/nonce/setupToken)；记录同一原始字节 SHA-256；清洗 env
  H->>B: 启动 Go（cwd=runRoot, HOME=home-backend, WB_E2E_RUN_ID/ROLE=backend, -config <abs>）
  H->>FS: 写 pids.json（pid/pgid/starttime/cmdlineHash/runId/role/configPath；不存 nonce/secret）
  Note over H,B: S1-S5：所有身份/驱动/预检/分类/状态 fail-closed 均早于 secret/server.New/业务恢复/listener/identity
  H->>B: S1 显式 config 同字节解析；openat2/逐级 dirfd 校验父目录/文件身份；关闭探测 fd（无 DB watchdog）；创建边车锁 e2e-open.lock + flock
  H->>B: S2 pinned 唯一 SQLite 连接：file: URI mode=rw&_query_only=1&_txlock=immediate（禁止普通 DSN/_journal_mode）；只读 PRAGMA database_list/query_only + SELECT 1
  H->>OS: 预检前后 fd 快照：预期 DB dev/ino 的 main fd 恰好 1 个；无 WAL/SHM/journal fd；文件/目录 stat 无变化；Harness 独立审计 /proc/goPid/fd（含边车锁 inode 不同、无额外 DB 类 fd）
  alt S3 只读分类为 FRESH_EMPTY（唯一允许 migration/bootstrap）
    B->>B: S4 授权：PRAGMA query_only=0 读回0 → PRAGMA foreign_keys=OFF 读回0 → PRAGMA journal_mode=WAL 并验证 WAL/SHM（0600/nlink/UID/dev+ino/fd 精确绑定）
    B->>B: 单 BEGIN IMMEDIATE 事务：全部 schema migration + schema_migrations 最终版本 + e2e_init_state + OPEN/fresh_bootstrap=1/db_dev/db_ino；提交并校验空业务表/状态
  else S3 有效 OPEN/CLOSED（既有 DB）
    B->>B: S4 禁止 migration；只读校验 schema_migrations 最终版本/无 dirty（不符 fail closed）、状态表/数据/校验和/WAL+SHM；CLOSED 必须 ValidateClosedInitTx 全部通过
  else S3 INITIALIZING/CLOSED 不完整但 schema/身份合法
    B->>B: S4 仅单事务条件 UPDATE->BROKEN；fail closed（不监听/无 identity/无初始化）
  else S3 旧库/状态缺失/损坏/迁移版本不符/部分 migration/BROKEN/身份不符
    B->>B: S4 只读 fail closed；不执行任何 migration/写入；无 listener/secret/identity/API
  end
  alt S5 状态/身份/DB/WAL/SHM/平台验证通过（仅 OPEN/CLOSED）
    B->>B: S5.5 读回 query_only=0/foreign_keys=1/journal_mode=wal 后 pinned *sql.Conn.Close() 归还单开池（MaxOpenConns(1)）；S6 加载/创建 token secret、static、NewAssembleOnly（不调用 markInterruptedRuns/EnsureVecIndex/EnsureFTS）
    B->>B: S7 仅有效 CLOSED 执行 RunStartupRecovery/markInterruptedRuns（OPEN 跳过；失败 fail closed）
    B->>OS: S8 最后绑定 127.0.0.1:backendPort；进入 Phase R
    H->>OS: 隔离环境最外层 PID/user/net namespace、/proc 无 hidepid、稳定双扫 /proc/net/tcp+tcp6 与可见 PID /proc/pid/fd；Go LISTEN 持有者={Go PID}
    H->>OS: Go /proc/goPid/fd 精确集合：main DB fd=1（dev/ino/规范路径匹配）+WAL/SHM fd 与运行期快照一致+边车锁 inode 不同；无 watchdog/额外 DB 类 fd
    H->>API: GET /api/__e2e/identity（带 X-E2E-Nonce，直连后端）
    API-->>H: 200 identityProtocolVersion=2 + initGuardProtocolVersion/initGuardEnabled/initEndpointState(OPEN|CLOSED；无BROKEN)/initStatePersisted + pid/listen/configSha/dbPathHash/startedAt（无 nonce/别名）
    H->>H: 复算 configHash(同一字节)/dbHash；核对版本字段/无 nonce/DB fd 精确集合/请求前后稳定扫描
    alt Mode A
      H->>FS: 生成完整 Vite 依赖清单（主配置/静态依赖/插件/.env+mode env/环境/冻结配置+guard 文件）；不可解析/动态副作用无法证明则 UNSUPPORTED
      H->>V: 启动 Vite（--config 冻结配置 + vite-runtime-guard.mjs，随机端口，白名单 VITE_API_TARGET）
      H->>OS: 验证 Vite LISTEN 持有者={Vite PID}+cmdline/cwd/environ；冻结配置摘要/实例 token/运行时守卫无违规/权威路由/watcher 覆盖与心跳；AI stub/CDP 端口按 §4.7 规则（CDP=cdpAllowedHolders）
      H->>API: GET Vite / 200 HTML；GET /api/__e2e/routes 与 /api/__e2e/route-probe（全部 method/path，经 Vite 与直连 Go 一致，响应头实例 token；禁止 OPTIONS 204 冒充）
    end
    H->>H: 标记 READY_READONLY（记录 DB/data dir dev+ino、main+WAL+SHM fd、边车锁、PID/starttime/socket 全持有者、namespace、config 原始字节、Vite 清单/冻结摘要/token/守卫/watcher心跳/权威路由、能力/状态快照）
    Note over H,B: Phase I：初始化（与 readiness 分离；运行时能力门控 + 精确 IdentityGuard + 取消 epoch）
    H->>H: guard：重验 DB main+WAL+SHM 精确 fd/隔离环境稳定 socket 全持有者/config 字节/Vite 冻结配置/运行时守卫/watcher/权威路由/token/identity；要求 OPEN/persisted=true
    alt Phase I 能力门控通过
      H->>B: 单发 POST /api/set-password（携带当前 epoch；直连后端，随机 setupToken，仅一次不重试）
      B-->>H: 200 真实 token/user（超时/中断/歧义：OUTCOME_UNKNOWN，不重发，ABORT/CLEANUP/CLEANUP_FAILED/DESTROYED）
      H->>API: 只读 identity + DB fd 复核：CLOSED/persisted=true、身份/socket/DB fd/WAL+SHM 未变；再用真实 token GET /api/userinfo 核对初始管理员/组织/角色（ValidateClosedInitTx 服务端保证完整性；Harness 不读 DB）
      H->>FS: 标记 INIT_CLOSED；清除 setupToken 内存；记录脱敏摘要；后续登录/造数/执行（每次写前 guard+epoch）
    else 能力/状态/身份/DB/环境/守卫/watcher 不满足
      H-->>H: 进入 ABORT_REQUESTED/ABORTED fail closed，不调用 /api/set-password；CLEANUP/CLEANUP_FAILED/DESTROYED
    end
  else 身份/DB/环境/归属/驱动/状态/迁移不匹配/启动失败/外来服务/超时
    H->>B: 逐 PID/逐成员验证（runId/role/PID/starttime/exe/cmdline/UID/namespace/DB fd/socket）后停止已验证进程并回收；未验证/残余→CLEANUP_FAILED
    H-->>H: FAIL；清理 CLEAN 时脱敏复制诊断并删除 runRoot；CLEANUP_FAILED 保留现场；DESTROYED 仅 CLEAN 后
  end
```

### 10.2 执行时序（Mode A 与 Mode B 路径分开）

```mermaid
sequenceDiagram
  participant H as Harness（IdentityGuard）
  participant B as Go 后端
  participant V as Vite（仅 Mode A）
  participant C as Chrome CDP
  participant AI as 本地 AI stub（仅 local-stub）

  Note over C,V,B: Mode A 真实路径：Browser -> Vite -> /api proxy -> Go
  Note over C,B: Mode B 真实路径：Browser -> Go 同源 embed 页面与 /api（无 Vite）
  H->>C: 启动无头 Chrome（独立 profile/home-chrome, 随机 CDP 端口, WB_E2E_RUN_ID/ROLE）；建立并逐项验证 cdpAllowedHolders
  H->>H: guard（每测试/关键阶段前/写前后）：取消状态 RUNNING+epoch；DB main fd=1+WAL/SHM 精确集合；隔离最外层稳定 socket 全持有者；namespace；config 字节；Vite 冻结配置/运行时守卫/watcher 心跳/权威路由/token；identity（X-E2E-Nonce）+ 浏览器 origin
  H->>C: 启用 Network/Runtime/Log 监听（只读采集，不注入 fetch mock）
  H->>C: 打开真实 /login（Mode A: 仅 http://127.0.0.1:vitePort；Mode B: 仅 http://127.0.0.1:backendPort）
  alt Mode A
    C->>V: 页面/源码请求与 POST /api/login、GET /api/userinfo 等 /api/*
    V->>B: /api 代理到本次后端（冻结配置/守卫插件/实例 token/权威路由自检通过）
    B-->>V: 真实响应与真实 token
    V-->>C: 经 Vite 代理返回真实响应与真实 token
  else Mode B
    C->>B: 同源 GET /、/assets/*、/api/*（验证实际 origin 精确为后端地址）
    B-->>C: 同源真实响应与真实 token
  end
  H->>H: guard 通过后真实 API 造数（admin/users/业务对象，带 runId 前缀；写操作前后复核）
  H->>C: 执行桌宠/业务事件/生命周期场景（Mode A 可用 DEV 钩子；Mode B 仅 DOM/Console/截图）
  alt Mode A
    C->>V: /api/pet/think 或业务 /api/*
    V->>B: 代理到本次后端
  else Mode B
    C->>B: 同源 /api/pet/think 或业务 /api/*
  end
  opt AI_MODE=local-stub（仅 loopback）
    B->>AI: 仅 127.0.0.1:stubPort OpenAI 兼容请求
    AI-->>B: 固定 JSON intent
  end
  H->>H: 退出事件/Vite watcher(依赖清单父目录/冻结文件/原子替换/健康/心跳)/运行时守卫违规/阶段结束 guard；失败 RUNNING→ABORT_REQUESTED→ABORTED：拒绝新写/取消阻塞 HTTP(shutdown+close)/异步 epoch；CDP 断开不视为页面停止，确认停止或强制终止严格归属 Chrome 树；已发未回标 OUTCOME_UNKNOWN→CLEANUP→DESTROYED(clean) 或 CLEANUP_FAILED
  C->>H: 采集 Console/异常/网络失败/截图/断言结果（仅 ABORT/CLEANUP 前安全采集）
  H->>B: 采集 preview.log（实际访问日志）/stdout/退出状态（脱敏）
```

### 10.3 初始化状态机、事务边界与失败路径（R5-02/03/R6-03/R7/R8）

```mermaid
stateDiagram-v2
    [*] --> STARTUP
    STARTUP --> DISABLED: guard 未启用（无 identity/guard）
    STARTUP --> CLASSIFY: guard 启用；S1/S2 文件+dirfd+只读预检+pinned fd 通过；S3 只读分类
    CLASSIFY --> OPEN: 有效 OPEN（schema_migrations/schema_sha256 最终版本/身份/WAL+SHM/空业务表通过；无 migration）
    CLASSIFY --> CLOSED: 有效 CLOSED（FK=1 时 ValidateClosedInitTx+foreign_key_check/身份/WAL+SHM/schema 版本全部通过；无 migration）
    CLASSIFY --> BROKEN: INITIALIZING/部分数据/CLOSED 不完整（schema/身份合法时条件持久化后 fail closed）
    CLASSIFY --> FAILED: 旧库/状态缺失/损坏/迁移版本不符/部分 migration/BROKEN/身份不符（只读 fail closed，不迁移不写）
    CLASSIFY --> BOOTSTRAP: 仅 FRESH_EMPTY（Harness 创建空 DB 身份+只读空库分类通过）
    BOOTSTRAP --> OPEN: query_only=0/foreign_keys=OFF/WAL 读回后 BootstrapFresh 单事务执行31 embed SQL、schema_migrations+schema_sha256+状态表+OPEN/fresh_bootstrap=1/db_dev/db_ino+初始 ID NULL（roles 来自000001）；提交后 foreign_keys=ON+foreign_key_check
    BOOTSTRAP --> BROKEN: migration/bootstrap 失败/回滚/部分 migration/提交结果未知（无 listener/identity）
    OPEN --> INITIALIZING: Step A DB.conn.BeginTx(immediate) 校验空数据；CAS OPEN→INITIALIZING RowsAffected=1；Commit
    INITIALIZING --> CLOSED: Step B 单事务校验 INITIALIZING/空数据；创建全新 admin/org；ValidateClosedInitDataTx；写 initial IDs+CLOSED；ValidateClosedInitTx；CAS RowsAffected=1；Commit
    INITIALIZING --> BROKEN: Step B 失败/回滚/行数0/部分数据/提交未知；重启发现 INITIALIZING 条件持久化 BROKEN
    CLOSED --> BROKEN: 重启/运行期初始 admin/org/成员/状态/兼容性校验失败（运行期立即 fail closed）
    CLOSED --> CLOSED: 拒绝所有 /api/set-password 分支（含空密码激活）
    BROKEN --> [*]: 终止失败（不监听/无 identity/无初始化/不可恢复）
    FAILED --> [*]: 启动 fail closed（不监听/无 identity/无 secret/无业务恢复）
    DISABLED --> [*]
    CLOSED --> [*]
```

```mermaid
flowchart TD
    P["POST /api/set-password"] --> G{"init_guard 启用?"}
    G -->|"否"| LEGACY["legacy 行为，不提供 identity/guard，Harness 拒绝"]
    G -->|"是"| ENTRY["统一门禁+epoch检查：先于 FindUserByEmail/空密码激活/首管理员分支；仅 OPEN 且无用户组织数据可放行"]
    ENTRY -->|"非 OPEN/BROKEN/状态异常/已有用户/取消状态"| REJECT["403/409 拒绝，无 DB 变更/无 token"]
    ENTRY -->|"通过"| STEP_A["Step A: DB.conn.BeginTx(immediate，唯一 *sql.Tx 所有者)；DBTX校验 OPEN/身份/空数据；CAS UPDATE state=INITIALIZING WHERE OPEN+dev/ino RowsAffected=1；Commit"]
    STEP_A -->|"0/校验失败"| FAIL_A["Rollback 无数据；runtime BROKEN/latch；当前进程拒绝后续；关闭正常服务"]
    STEP_A -->|"Commit失败/未知"| UNKNOWN_A["OUTCOME_UNKNOWN；不假定回滚/成功；latch BROKEN；关闭正常服务"]
    STEP_A -->|"1/Commit成功"| SNAP_A["runtime=INITIALIZING；Step B 单事务"]
    SNAP_A --> CHECK["Step B：DB.conn.BeginTx(immediate)；DBTX校验 INITIALIZING/空数据/admin不存在；EnsureOrgTx+CreateUserTx(仅新建)+EnsureUserOrgTx 同一tx；ValidateClosedInitDataTx；UPDATE state=CLOSED, initial_org_id=?, initial_admin_user_id=? WHERE INITIALIZING RowsAffected=1；ValidateClosedInitTx；Commit"]
    CHECK -->|"失败/行数0/DB错误"| FAIL_B["Rollback 无部分数据；latch BROKEN；当前进程拒绝后续；关闭正常服务"]
    CHECK -->|"Commit失败/未知"| UNKNOWN_B["OUTCOME_UNKNOWN；不假定结果；latch BROKEN；关闭正常服务"]
    CHECK -->|"Commit成功且 ValidateClosedInitTx 通过"| OK["runtime=CLOSED；返回成功；重启保持 CLOSED"]
    FAIL_B -->|"重启发现 INITIALIZING/部分数据"| BROKEN["条件更新 INITIALIZING→BROKEN 持久化；启动 fail closed（无 HTTP/identity/无初始化）"]
    FAIL_A -->|"Harness失败/歧义"| DESTROY["OUTCOME_UNKNOWN/CLEANUP→DESTROYED(clean) 或 CLEANUP_FAILED；销毁 runRoot，新实例不重试/不复用"]
    FAIL_B -->|"Harness失败/歧义/超时"| DESTROY
    UNKNOWN_A --> DESTROY
    UNKNOWN_B --> DESTROY
    BROKEN --> DESTROY
    OK --> CLOSED_STATE["CLOSED：ValidateClosedInitTx 完整；拒绝所有 /api/set-password 分支"]
    REJECT --> END["结束"]
    DESTROY --> END
```

- **图语义说明**：`STARTUP/CLASSIFY/BOOTSTRAP/FAILED` 是启动期判定/失败节点；`FAILED`/`BROKEN` 不提供 HTTP/identity/secret/业务恢复；只有 `FRESH_EMPTY` 可由 guard 专用 `BootstrapFresh` 执行单事务 migration/bootstrap（不调用 golang-migrate 自身事务），且 FRESH 提交后同连接恢复 FK；既有 DB 不得先 migration 后判断，schema 版本不符只读 fail closed；`INITIALIZING` 重启只转 `BROKEN`，无 `INITIALIZING→CLOSED` 自动恢复；只有 Step B 单事务提交成功且 `ValidateClosedInitTx` 通过才进入 CLOSED；所有 `/api/set-password` 分支（含空密码激活）在 ENTRY 门禁；提交结果未知一律 OUTCOME_UNKNOWN；S5.5 读回 query_only=0/foreign_keys=1/journal_mode=wal 后 pinned conn 归还 `MaxOpenConns(1)` 单开池，S6/S7 经同一物理连接。
- **静态检查**：本图与其余 Mermaid 块均需围栏闭合、`END/end` 结构平衡；无渲染器时渲染验证为 `UNKNOWN`，不将静态检查当渲染通过。

### 10.4 清理时序（严格归属与边界；R6-M07）

```mermaid
sequenceDiagram
  participant H as Harness（IdentityGuard）
  participant B as Go 后端
  participant V as Vite（Mode A）
  participant C as Chrome树/AI stub
  participant FS as runRoot / artifactsRoot

  H->>H: finally / trap（EXIT/INT/TERM）或 guard/子进程退出/watcher/守卫违规/请求失败 → RUNNING→ABORT_REQUESTED→ABORTED
  opt 测试失败/取消
    H->>C: 仅在取消/清理前安全采集 Console/异常/请求失败/非敏感截图
    H->>FS: 收集脱敏诊断到 runRoot/artifacts（临时；掩码 nonce/token/密码）
  end
  H->>H: ABORTED：拒绝未发写请求/异步回调/重试/延迟步骤(epoch)；阻塞 HTTP shutdown+close；CDP 断开≠页面停止；确认停止或强制终止严格归属 Chrome 树；已发未回标 OUTCOME_UNKNOWN
  H->>C: 逐 PID/逐成员严格验证（本轮 runId/role/PID/starttime/exe/cmdline/路径/UID/namespace/Chrome树；pidfd优先）后停止已验证 Chrome/AI stub；未验证成员/残留→不 killpg/不 kill
  H->>V: 逐项验证（冻结身份/监听 socket/进程身份）后停止 Vite（Mode A）
  H->>B: 逐项验证（进程/DB main+WAL+SHM fd/监听 socket/-config）后停止 Go 后端
  H->>B: pidfd/wait 回收；重验已验证 PID/valid PGID/端口/DB fd/WAL+SHM 全部释放
  alt CLEAN：所有已验证目标退出，无未验证成员/残留/suspect
    H->>FS: 复制脱敏诊断（失败/取消时）到 artifactsRoot/runId；CLEANUP→DESTROYED：删除 runRoot（含 DB/WAL/SHM/journal/边车锁等），不可复用
    H-->>H: 汇总测试结果与清理 CLEAN；说明客户端停等≠服务端停止/残余 UNKNOWN
  else CLEANUP_FAILED：清理失败/未验证成员/残留/suspect/无法确认服务端或页面停止
    H->>FS: 保留 runRoot 现场与脱敏摘要；不删除 runRoot；不报告“已安全终止/已清理”
    H-->>H: 输出 CLEANUP_FAILED、residual/suspect、terminationVerified=false、OUTCOME_UNKNOWN 未终止说明；要求人工或临时 VM 销毁
  end
```

### 10.5 取消状态机与 `OUTCOME_UNKNOWN`（R5-06/R6-M07）

```mermaid
stateDiagram-v2
    [*] --> RUNNING
    RUNNING --> ABORT_REQUESTED: identity/DB fd/WAL+SHM/socket/Vite配置或守卫或路由/watcher失败/子进程退出/超时/用户取消
    ABORT_REQUESTED --> ABORTED: epoch失效；拒绝新写；取消在途HTTP/CDP/异步回调/重试；确认页面停止或强制终止Chrome树
    ABORTED --> CLEANUP: 逐PID/逐成员严格验证后停止已验证Vite/AI stub/Go并回收；记录OUTCOME_UNKNOWN请求
    CLEANUP --> DESTROYED: 全部已验证目标退出；无残留/suspect；端口与DB fd/WAL+SHM释放；删除runRoot
    CLEANUP --> CLEANUP_FAILED: 清理失败/未验证PGID成员/残留/suspect/无法确认服务端或页面停止
    DESTROYED --> [*]
    CLEANUP_FAILED --> [*]: 终止失败；保留现场；不报告安全终止；人工/VM销毁
    RUNNING --> CLEANUP: 测试正常完成（无ABORT）
    ABORTED --> ABORTED: OUTCOME_UNKNOWN持久化标记；禁止重试/继续测试
```

- **图语义**：abort 触发不可逆；`ABORT_REQUESTED/ABORTED` 不得回到 `RUNNING`；已发出但未收到可信响应的写请求标 `OUTCOME_UNKNOWN`，不得重试初始化/继续测试/复用 DB/runRoot；CDP 断开不等于页面/服务端停止；清理只终止逐项验证的本轮 runId/进程身份/成员；`DESTROYED` 仅表示清理 CLEAN 且 runRoot 删除；`CLEANUP_FAILED` 表示清理/终止未验证，保留现场且不得报告安全终止。

### 10.6 完整启动阶段与失败路径（R6-03/R7/R8）

```mermaid
flowchart TD
    S0["S0 Harness: runRoot/data dir/openat 创建空 test.db(0600)+记录 DB/data dir dev/ino；无 WAL/SHM/journal"] --> S1["S1 Go: 同一 config 字节解析；openat2/dirfd 父目录+文件身份；关闭探测 fd；创建并 flock 边车锁 e2e-open.lock（非 DB fd）"]
    S1 -->|"身份/路径/平台/openat2/锁失败"| FAIL["Fail closed：不监听/无 secret/无 identity/无可写 API/无业务恢复；Harness 销毁 runRoot（或若写入已发生则隔离保留报告）"]
    S1 --> S2["S2 SQLite: pinned 唯一 *sql.Conn；file: URI mode=rw&_query_only=1&_txlock=immediate；无 _journal_mode/普通路径 DSN；只读 PRAGMA database_list/query_only；fd 差集 main 恰好 1；既有 DB 记录可存在 WAL/SHM；预检前后文件/目录无变化；fresh 无 WAL/SHM"]
    S2 -->|"驱动无创建语义不满足/非零写入/多 DB fd/WAL预存/只读预检失败"| FAIL
    S2 --> S3["S3 只读分类：FRESH_EMPTY / valid OPEN / valid CLOSED / INITIALIZING/部分 / 旧库·状态缺失·损坏·迁移版本不符·部分 migration·BROKEN / 身份不符"]
    S3 -->|"FRESH_EMPTY 仅此"| FRESH["S4 Fresh 授权：query_only=0 读回0 → foreign_keys=OFF → PRAGMA journal_mode=WAL 读回 wal；BootstrapFresh 直接执行 31 embed SQL 的单 BEGIN IMMEDIATE 事务（schema_migrations/schema_sha256/状态表/OPEN/fresh_bootstrap=1/db_dev/ino；roles 来自 000001）；提交后 foreign_keys=ON 读回1+foreign_key_check"]
    FRESH -->|"失败/回滚/commit未知/部分migration"| FAIL
    FRESH --> S5
    S3 -->|"valid OPEN/CLOSED"| EXIST["S4 Existing 只读校验：无 migration；schema_migrations/schema_sha256 最终版本/无dirty；状态/数据/WAL+SHM/身份；CLOSED 执行 ValidateClosedInitTx"]
    EXIST -->|"schema版本不符/dirty/状态数据不符/身份不符"| FAIL
    S3 -->|"INITIALIZING/CLOSED 不完整但 schema/身份合法"| BRK["单事务条件 UPDATE→BROKEN（initial_org_id=NULL/initial_admin_user_id=NULL）；启动 fail closed"]
    EXIST -->|"valid"| S5
    S3 -->|"旧库/缺失/损坏/迁移版本不符/部分migration/BROKEN/身份不符"| FAIL
    BRK --> FAIL
    S5["S5 状态验证通过（OPEN/CLOSED）"] -->|"失败"| FAIL
    S5 --> S55["S5.5 读回 query_only=0/foreign_keys=1/journal_mode=wal → pinnedConn.Close() 归还 MaxOpenConns(1) 单开池；验证 OpenConnections==1/fd 不变"]
    S55 -->|"失败"| FAIL
    S55 --> S6["S6 仅在有效 OPEN/CLOSED 后：LoadOrCreateSecret/static/NewAssembleOnly（不调用 markInterruptedRuns/EnsureVecIndex/EnsureFTS）"]
    S6 -->|"失败"| FAIL
    S6 --> S7["S7 仅有效 CLOSED：RunStartupRecovery/markInterruptedRuns()+normalize/purge+EnsureVecIndex/EnsureFTS；OPEN 仅安全装配"]
    S7 -->|"失败"| FAIL
    S7 --> S8["S8 最后 HTTP listener 127.0.0.1:backendPort；注册 identity/API；进入 Phase R"]
    S8 --> RUN["RUNNING：Phase R 只读就绪/Phase I 能力门控"]
    FAIL --> END["终止/清理：不提供正常服务；CLEANUP/CLEANUP_FAILED/DESTROYED 按 §4.4/§4.8.2"]
```

---

## 11. 风险分析（修订；R7）

| 风险 | 状态 | 依据类型 | 影响 | 缓解设计/边界 |
|---|---|---|---|---|
| 当前无 loopback 绑定与只读身份/能力探针/路由探针 | FAIL（现状） | 源码事实 | 无法安全证明本次实例；可能暴露非全 loopback | Phase 0 最小新增 `server.host` + `/api/__e2e/identity` v2 + 只读 `/api/__e2e/routes`/`route-probe`；未完成不进入初始化/浏览器 |
| 恶意同 UID/root 本地进程 | 非目标（明确边界） | 设计决策 | 可读 config/pids、ptrace、伪造服务/代理；nonce/PID 自报/哈希不足以抵御 | §4.6 明示信任边界：仅受信任隔离环境；不宣称防御同 UID/root；需要隔离用独立用户/容器/VM；fail closed 检查仍保留 |
| 身份响应来源/多 PID 共享监听 socket/隐藏 PID namespace（R4-H01/R5-04/R6-M05） | 设计覆盖（需前置实现）；当前无实现；隐藏 namespace 证明依赖外部隔离前提 | 源码事实 + 设计审查 | 端口竞争/错误服务/共享监听 inode/不可见 namespace 可能使响应来源不可独立证明 | 独立临时 VM/容器独占且不共享 host PID/net ns；Harness 必须位于隔离环境最外层 PID namespace（`/proc/self/ns/pid == /proc/1/ns/pid` 或 PID 1）、同 net ns、无 hidepid、候选 FD 完整枚举，否则 UNSUPPORTED/fail closed；稳定双扫 `/proc/net/tcp`+`tcp6`+全部可见 PID FD 持有者；Go/Vite/AI stub 持有者恰好目标 PID；Chrome CDP 必须等于逐项验证的 `cdpAllowedHolders` Chrome 树；`ss` 仅辅助；不宣称证明宿主/隔离外 namespace/不抵御恶意同 UID-root；残余 UNKNOWN |
| SQLite 驱动打开语义/无创建/预检前写入/WAL 时序（R5-H01/R6-01） | FAIL（现状/设计已修订，实现 UNKNOWN） | 源码事实（`go-sqlite3 v1.14.53` `sqlite3.go:1762-1776,2029`） | 普通 DSN 剥离参数且始终 CREATE；`_journal_mode=WAL` 在连接初始化时写库/建 WAL/SHM；可能在身份复核前创建/修改文件 | 禁止旧 `db.Open`/普通路径 DSN；仅 `file:` URI `mode=rw&_query_only=1&_txlock=immediate`（无 `_journal_mode`）；驱动语义/缺失路径不创建/预检零写入实测，不满足 `UNSUPPORTED` fail closed；身份验证后授权才 WAL；pinned 唯一 `*sql.Conn`；详见 §5.1.2.1/5.1.2.3 |
| DB watchdog fd 冒充/连接 fd 归属/WAL+SHM 身份（R5-H02/R5-M01/M02/R6-02） | FAIL（现状/设计已修订，实现 UNKNOWN） | 源码事实 + 设计审查 | 预打开 watchdog fd 可掩盖 SQLite 打开错误文件；额外连接/文件替换/WAL/SHM 替换不可发现 | 关闭探测 DB fd，无 DB watchdog；仅独立边车锁 `e2e-open.lock`（inode != DB）；pinned 单连接；打开前后 `/proc/self/fd` 差集 main fd 恰好 1 + dev/ino/规范路径/`PRAGMA database_list`；Harness `/proc/<goPid>/fd` 精确集合与白名单（禁止“至少一个 fd”）；WAL/SHM 0600/nlink=1/UID/dev+ino/fd 精确记录并双重校验；任何额外/重连/变化 fail closed/UNSUPPORTED；详见 §5.1.2.1-5.1.2.3 |
| 迁移/`markInterruptedRuns` 启动顺序与旧库/损坏状态写入（R5-H03/R6-03） | FAIL（现状/设计已修订，实现 UNKNOWN） | 源码事实 `internal/db/db.go:136-198` | 当前 `db.Open` 在状态判定前 migrate+markInterruptedRuns，可能对旧库/损坏/BROKEN DB 写入/掩盖部分数据 | 拆分 `OpenVerified`/只读预检/只读分类/仅 fresh 单事务 migration+bootstrap/状态验证/服务注册/仅有效 CLOSED `RunStartupRecovery`/最后 listener；旧库/状态缺失/损坏/迁移版本不符/部分 migration 只读 fail closed 不迁移；`db.Open` 禁止 guard 启用路径；所有 fail-closed 早于 secret/业务恢复/listener/identity；详见 §5.1.2.6 与 §10.6 |
| 初始化非原子/无 CLOSED/空密码激活旁路/CLOSED 完整性/DBTX 声明（R4 `/` R5-M03/M04/R6） | FAIL（源码事实） | 源码事实 | 并发重复初始化、部分写入、空密码激活、CLOSED 数据不完整、未声明方法/连接池混用 | §5.1.2：`e2e_init_state` 单行/初始 ID/CHECK；`ValidateClosedInitTx` 精确 SQL 不变量（initial admin/platform admin/password/initial org/active owner-or-admin/schema 版本/身份）；完整 DBTX 接口（EmailTakenTx/FindUserIDByNameTx/EnsureUserOrgTx/SeedUserOrgFeaturesTx/GetSummary 等）+ 唯一 pinned `*sql.Conn` BeginTx 所有者 + 无 d.conn/内部 commit/旧函数；Step A/B CAS/RowsAffected/初始 ID/提交未知 OUTCOME_UNKNOWN；`/api/set-password` 全分支 handler 前门禁且仅创建不激活；Harness 后置用真实 `/api/userinfo` 验证 admin/org，不读 DB |
| 运行期身份守卫/Vite 动态插件/惰性读取/运行时守卫/watcher 活性/全路由覆盖（R4-H04/R5-M06/R6-M06） | FAIL（原设计无完整机制；设计已修订，实现 UNKNOWN） | 设计审查 + 源码 `middleware.go:98-105` | 配置/插件运行时变化、watcher 挂起/事件丢失、通用 OPTIONS 204 误作路由证明、token/摘要被当绝对证明 | §4.8.1：完整静态依赖清单（含冻结文件/guard/环境/插件），动态 import/未知运行时读取/无法证明副作用 → UNSUPPORTED/fail closed；冻结配置 + Node 运行时守卫 preload（阻止/记录动态读取/proxy/路由改写，违规 abort；不可用 UNSUPPORTED）；代理仅 `/api`→本次 Go + 实例 token 响应头；权威 `/api/__e2e/routes` + 无副作用 route-probe 经 Vite/直连一致（禁止 OPTIONS 204 冒充）；父目录 watcher 覆盖清单/冻结文件/原子替换/删除重建/溢出/失效 + 独立低频率心跳/处理截止看门狗，不可靠 preflight fail closed/运行期 abort（无 fallback PASS）；token/hash 不证明保留同插件行为内存重启（UNKNOWN） |
| 取消状态机/阻塞请求/页面异步/清理失败/PGID 成员（R4-H05/R5-M07/R6-M07） | FAIL（原设计无机制；设计已修订，实现 UNKNOWN） | 设计审查 | 阻塞请求/页面 JS/重试继续发写请求；清理误杀未验证成员；清理失败误报安全终止 | §4.8.2：`RUNNING→ABORT_REQUESTED→ABORTED→CLEANUP→DESTROYED/CLEANUP_FAILED` 不可逆；epoch 拒绝所有未发 HTTP/CDP 写；阻塞 HTTP timeout+shutdown/close；CDP 断开≠页面停止，确认或强制终止 Chrome 树；已发未回 OUTCOME_UNKNOWN 不重试/不复用 DB；逐 PID/逐成员验证后终止（不凭 leader killpg）；清理失败/残留/未验证/服务端未确认停止 → CLEANUP_FAILED 保留现场、不报告安全终止；明确客户端停等≠服务端停止/在途写不可撤回；详见 §4.2/§4.4/§4.8.2 |
| nonce/runId 泄露或职责混淆 | 设计覆盖 | 设计审查 | 误把 nonce 当安全秘密；日志/artifacts 暴露矛盾 | nonce：Harness CSPRNG 每实例新生成、仅内存+Go config(0600)+`X-E2E-Nonce` 请求头、响应不回显、不进环境/命令行/pids/日志/artifacts/浏览器；仅请求绑定/新鲜度，非认证秘密；Vite `/vite-identity` 仅存在性/格式校验不校验值；runId 非秘密关联 ID；外部旧 config 重启旧 nonce 窗口由 guard 检测/中止（R3-L01） |
| 仓库 `config.yaml`/`.env`/默认配置回退 | FAIL（风险） | 源码事实 | schedule/email 默认开启；`config.Load` 缺失回退默认；配置读/解析时点不一致 | 临时 config 由 Harness 在独占创建 DB 后生成（含 DB/data dir 身份），必选预检字段 + 存在/0600/规范路径/同字节读哈希解析；E2E guard 禁 DefaultConfig 回退/相对路径/未验证路径；HOME 隔离；identity configSha 复算；全局 `-config` fail-fast 可选加固 |
| 平台/工具/权限限制（`/proc`/macOS/Windows/openat2） | UNKNOWN（平台基线 Linux） | 源码事实 + 设计审查 | 非 Linux 或 `/proc`/dirfd/openat2 不可用时无法独立验证 | Linux `/proc`/openat2 或逐级 dirfd 为基线；不满足/权限不足/格式/多监听者 fail closed/UNSUPPORTED（不降级自报/大小检查）；macOS/Windows UNKNOWN |
| 端口 TOCTOU/检查竞态/PID 重用 | FAIL（现状）/ UNKNOWN（残余） | 源码事实 + 设计审查 | 释放→bind 被抢占；OS 检查与请求发送非原子；PID 复用 | 随机 loopback + 只读阶段最多 3 次重试（每次新端口+新 nonce/config+新 DB）；socket/DB fd 通过后才发 identity；请求前后/阶段前稳定快照；PID+starttime+cmdline/cwd/environ/UID/inode；残余 TOCTOU UNKNOWN |
| 现有 UI 测试依赖 mock 数据语义 | UNKNOWN | 源码事实/推测 | 切真实后端后断言可能失败 | 10.1A-3 逐项校准测试期望（只改测试，不改业务/桌宠）；选定子集先行 |
| DEV 调试钩子在 Mode B 不存在 | PASS（源码事实）/ UNKNOWN（适配） | 源码事实 + 实际执行 | Mode B 无法使用 `__petRuntime` 断言 | Mode A 复用 DEV 钩子；Mode B 仅 DOM/网络/Console/截图 smoke（§6.2） |
| Mode A 未构建 dist / 请求路径混淆 | FAIL（原设计缺陷，已修订） | 源码事实 | Go 编译失败/误判代理路径 | Mode A/B 均先构建 dist（Harness/CI，加锁）；Browser→Vite→proxy→Go；Vite socket 归属/运行时守卫/代理 identity 独立检查；图已修正 |
| 子进程脱离进程组 / Harness SIGKILL / 机器崩溃 / 清理失败 | UNKNOWN（无保证） | 源码事实 + 设计审查 | 残留进程/端口；清理失败误报终止 | 逐 PID/逐成员验证 + pidfd + runId/role/starttime/exe/cmdline；trap/finally/TERM→KILL→wait；清理失败/残留进 CLEANUP_FAILED 保留现场；CI 临时 VM/timeout；人工只读核验；绝不误杀 |
| Vite 进程无 runRoot 命令行标识 | FAIL（原设计缺口，已修订） | 源码事实 | stale 清理无法安全匹配或放宽误杀 | 所有子进程注入 `WB_E2E_RUN_ID`+`WB_E2E_ROLE`，严格校验 `/proc/pid/environ`+PID/starttime/exe/cwd/端口+socket 归属；不匹配不杀；非 Linux fail closed/仅报告 |
| 失败产物泄露/缺失/文件名误写 | FAIL（现状）/ UNKNOWN（实现） | 源码事实 | 无法诊断或泄露 token/密码 | 实际 `preview.log`；失败/取消脱敏复制到 artifactsRoot；统一 scrubber；截图禁登录密码页；成功不保留；CLEANUP_FAILED 保留现场并报告 |
| local-stub 误指外部/调用真实 AI | PASS（off 源码证明）/ UNKNOWN（stub 实现） | 源码事实 + 设计审查 | 产生费用/数据出境 | 默认 off；stub 仅 loopback；preflight 强校验 gateway URL/端口/stub 归属；禁止 real；env 清洗；无外部服务 |
| 真实浏览器时序不稳定 / CDP 可见性能力 | UNKNOWN | 推测 | E2E flake / 生命周期无法真实模拟 | 条件轮询、超时明确、重复运行 2 次验证；失败截图/日志；10.1A-3 实测 CDP 能力，不用 mock 伪造 |
| CI 硬杀/取消清理边界、dist 缓存、E2E 门禁 | FAIL（无 CI）/ UNKNOWN（规划） | 源码事实 + 设计审查 | 残留进程/过期 dist/阻塞基础测试 | E2E 独立 job 不阻塞基础 job；dist 每次构建不缓存；失败 artifacts 脱敏上传；临时 VM+timeout；明确硬杀不保证；初期限 advisory |
| 无 CI 现状被误写成已有能力 | FAIL（现状） | 源码事实 | 误导实施/验收 | 本报告所有 CI 项标 FAIL/UNKNOWN；不新增 CI 文件 |

---

## 12. 分阶段实施计划（后续阶段建议，非本任务实施；R7）

> 本计划状态均为 UNKNOWN（未实施）；每阶段独立验收；不改变桌宠架构；不开始 10.1A-3。

| 阶段 | 目标 | 范围/产出（实施前置与内容） | 验收/退出条件 |
|---|---|---|---|
| **Phase 0（前置能力/评审）** | 补齐最小后端安全能力，清零阻断（R4/R5/R6 服务端前置） | ① `server.host` loopback；② `server.e2e` + identity v2 + 只读 `/api/__e2e/routes`/`route-probe`（nonce 恒时、无回显、固定字段、`BROKEN` 不暴露）；显式 config 原始字节一次读取/哈希/解析同字节/禁回退；③ **OpenVerified/启动顺序（R6-01/02/03）**：`file:` URI `mode=rw&_query_only=1&_txlock=immediate`（禁止普通 DSN/`_journal_mode`）驱动语义/缺失路径无创建/只读预检零写入实测；pinned 唯一 `*sql.Conn`、无 DB watchdog、边车锁、`/proc/self/fd` 差集 main 恰好 1、Harness 精确 `/proc` 复核；WAL/SHM 授权后创建与 0600/dev+ino/fd 精确绑定；拆分 `db.Open`，S0-S8 启动顺序（文件 dirfd→只读预检→只读分类→仅 fresh 单事务 migration/bootstrap→状态验证→secret/server.New→仅有效 CLOSED `markInterruptedRuns`→最后 listener）；旧库/状态缺失/损坏/迁移版本不符/BROKEN 只读 fail closed 不迁移/不写业务；④ **初始化守卫/表/API（R6-M03/M04）**：`e2e_init_state` 单行/state/protocol/fresh/db_dev+ino/initial_org_id/initial_admin_user_id/CHECK；`ValidateClosedInitTx`/`GetClosedInitSummaryTx` 精确 SQL；完整 DBTX 方法（EmailTakenTx/FindUserIDByNameTx/EnsureUserOrgTx/SeedUserOrgFeaturesTx 等）；pinned `*sql.Conn` BeginTx（`_txlock=immediate` 已验证）唯一所有者；Step A/B 单事务 CAS/RowsAffected/CLOSED+初始 ID/提交未知 OUTCOME_UNKNOWN；全分支 `/api/set-password` 门禁且仅创建全新管理员/组织；⑤ 预检字段/显式配置/可选 fail-fast；⑥ 隔离环境/最外层 PID namespace/Chrome CDP 允许规则/Vite 运行时守卫/watcher 活性/权威路由/取消与 CLEANUP_FAILED 方案评审 | 现有 `make test`/`make test-pet` 不回归；测试后端仅监听 127.0.0.1；identity v2 正确 nonce 才响应/无回显；驱动语义/无创建/只读预检/fd 精确归属（注入 watchdog/错文件必败）/WAL+SHM/启动顺序（旧库/损坏不迁移、markInterruptedRuns 仅 CLOSED）/状态/初始 ID/CLOSED 完整性/Tx API/CAS/并发/提交未知/全分支空密码激活/仅创建/旧库测试全部通过；否则 E2E 验收保持 FAIL/UNKNOWN，不进入实施 |
| **Phase 1（Harness 骨架与隔离清理）** | 独立隔离环境/新 runRoot/DB 身份/严格进程与只读就绪闭环 | 实现测试侧 Harness（后续审批）：**独立临时 VM/容器环境检查（最外层 PID/user/net namespace、/proc 无 hidepid/完整可见）**；dirfd 创建 runRoot/data/独占空 test.db（0600）记录 DB+data dir dev/ino + 生成含身份 config(0600)/原始字节哈希；Go/Vite/AI stub/Chrome 启动参数与 runId/role；pids.json；**稳定双扫 `/proc/net/tcp`+`tcp6` 全可见 PID FD 持有者（Go/Vite/AI stub 恰好目标 PID；Chrome CDP=逐项验证 `cdpAllowedHolders`）+ namespace/starttime/ENOENT + Go `/proc` 精确 main/WAL/SHM/边车锁 fd 校验**；**Vite 完整依赖清单/冻结配置/Node 运行时守卫/父目录 watcher 覆盖+心跳/权威路由 `/api/__e2e/routes`+route-probe/实例 token**；Phase R/I 门控；**取消状态机 + epoch + HTTP shutdown/close + CDP/页面确认或强制终止 Chrome 树 + 逐 PID/逐成员验证清理 + CLEANUP_FAILED 报告语义 + OUTCOME_UNKNOWN**；严格清理/残留检测/人工流程/失败 artifacts | DB 身份/dirfd/只读预检/唯一 pinned fd/无 watchdog/WAL+SHM/配置字节/隔离环境稳定扫描/namespace/Chrome CDP 允许规则/AI stub/CDP/冻结配置/运行时守卫/watcher 心跳与覆盖/权威路由/token/Phase R 只读自检 PASS；驱动语义/缺失路径创建/预检写入/DB 替换/额外 fd/watchdog 注入/WAL+SHM 替换/旧库迁移注入/未验证 PGID 成员/清理失败/动态插件/惰性读取/路由绕过/watcher 失效/阻塞 HTTP/CDP/页面异步/OUTCOME_UNKNOWN 故障注入均 fail closed 且零未授权写请求；清理严格归属不误杀；SIGKILL/脱离会话/平台/隐藏 namespace/TOCTOU 边界诚实记录 |
| **Phase 2（真实认证与基础真实 API）** | 真实登录、真实 API、无 mock/假 token | Harness-created DB 身份/显式 config 字节/隔离环境稳定 socket/DB main+WAL+SHM fd/Phase R → Phase I 能力门控（OPEN/persisted/DB 身份/socket/冻结 Vite 路由/token）→单发初始化（epoch+前后 guard）→后置 identity CLOSED/persisted+DB fd 未变 + 真实 `/api/userinfo` 验证初始管理员/组织/角色（服务端 `ValidateClosedInitTx` 保证完整性；Harness 不读 DB）→清除 setupToken/INIT_CLOSED→admin→`/api/admin/users`→`/api/login`/`/api/userinfo`；真实登录页 UI 测试（CDP，无 fetch mock）；真实 token 存储策略；日志仅 `preview.log` 脱敏 | 初始化仅一次且经 DB 身份/能力/全持有者/代理验证；CLOSED 仅数据完整校验通过；任何超时/中断/OUTCOME_UNKNOWN/BROKEN 不重试/销毁 runRoot；空密码激活/所有 set-password 分支非 OPEN 拒绝；DBTX 单事务无部分数据；真实登录/API 200；无 `test-token`/MOCK；无外部服务调用 |
| **Phase 3（Mode A 复用桌宠 UI 测试）** | 现有 UI 测试在真实后端运行 | 构建 dist+Go；Harness 增加 Mode A；Vite 冻结配置/运行时守卫/watcher 活性/权威路由/代理身份自检；测试脚本禁用 mock/真实认证/fail-closed 端口参数；接入基础场景并校准测试期望（不改桌宠/业务代码） | 选定 UI 测试真实后端 PASS；运行时守卫/watcher/路由/代理身份一致；`preview.log` 证明真实 `/api/*`；Console 无 error/异常；重复运行 2 次一致 |
| **Phase 4（Mode B smoke、业务事件/生命周期/AI 边界与诊断）** | 嵌入式 smoke + 真实业务/生命周期/AI 边界与完整诊断 | Mode B 最小 smoke（§6.2 清单）；真实 AI 面板 UI 事件、真实 job run 动作、页面隐藏/恢复、路由切换/卸载；AI off 与 local-stub（强校验 loopback）；失败截图/Console/请求失败/退出状态/cleanup 完整脱敏；CLEANUP_FAILED 保留现场/人工流程 | §6.2/§6.4 可用项 PASS；Mode B 无 DEV hook、同源 embed/API；AI off 无上游、stub 仅 loopback；失败产物完整脱敏；失败后逐验证清理/CLEANUP_FAILED 语义；PGID/SIGKILL 限制记录 |
| **Phase 5（CI 与可重复性）** | CI 三 job 及清理/产物闭环 | 新增（后续审批）CI 文件：`go-test`、`pet-test`、`pet-real-e2e`；先构建 dist 再 Go；E2E 独立 job 不阻塞基础 job（初 advisory）；缓存键/失败 artifacts/临时 VM+timeout 清理边界；`pet-test` runner 失败产物扩展 | CI 实施后运行记录全绿/可追溯；基础 job 不被 E2E 阻塞；失败 artifacts 脱敏上传；Go embed dist 每次重建；重复运行稳定；无默认 DB/外部服务访问证据 |

---

## 13. PASS / FAIL / UNKNOWN 验收标准（修订）

### 13.1 判定规则

- **PASS**：全部硬性判据已实际验证通过（有执行结果/可重复证据）。
- **FAIL**：任一硬性判据未满足或存在反例。
- **UNKNOWN**：尚未实现/未执行验证、依赖环境缺失或能力待确认；**不得将 UNKNOWN 视为 PASS**。`UNKNOWN（IMPLEMENTATION PREREQUISITE）` 表示本设计已覆盖但必须先完成源码最小新增能力。

### 13.2 验收标准表

> R7 增补的验收点已并入 AC-01/03/06/10/21/22/23/25/28/30；下列 AC-01/06/10/22/23/28/30 的 PASS 判据只按 R7 描述执行。

| ID | 验收项 | 当前现状 | 本设计覆盖/前置 | 目标 PASS 判据（实施后验收） | 验证方法 |
|---|---|---|---|---|---|
| AC-01 | 只访问临时 DB，不访问默认 `data/workbench.db` | FAIL（无 harness/DB 身份验证） | 设计 + **UNKNOWN（IMPLEMENTATION PREREQUISITE）** Harness 创建 DB/data dir、OpenVerified、pinned fd、WAL/SHM、启动顺序 | Harness 以 dirfd/openat 创建唯一 runRoot/data/空 `test.db`(0600) 并记录 DB 与 data dir 的 dev/ino；确认 `test.db-wal/-shm/-journal` 不存在；config 含 expected DB/data dir 身份、规范绝对 path、原始字节 SHA-256 同一份解析；E2E guard 禁 config 回退/相对路径；Go 以 openat2/dirfd 验证父目录/文件身份后关闭探测 fd（无 DB watchdog），仅持有独立边车锁 `e2e-open.lock`；SQLite 仅用 `file:` URI `mode=rw&_query_only=1&_txlock=immediate`（禁普通路径 DSN/`_journal_mode`），S2-S5 启动窗口唯一 `*sql.Conn` 只读预检零写入，S5 后归还单开池（预检前后文件/目录 stat 不变）；开库前后 `/proc/self/fd` 差集 main DB fd 恰好 1 个、dev/ino/规范路径/`PRAGMA database_list` 一致；Harness 独立 `/proc/<goPid>/fd` 精确集合核对（main=1、WAL/SHM 精确、边车锁 inode 不同、无额外 DB 类 fd，禁止“至少一个 fd”）；WAL/SHM 仅授权后同一连接创建/绑定；`db.Open`/`markInterruptedRuns` 不在状态验证前调用；失败不监听/无 identity/无 API/无 secret；HOME 隔离；probe configSha/dbPathHash 复算；仓库 DB 未变 | Harness dirfd/父目录/文件身份/独占创建 + 同字节哈希 + 驱动语义/缺失路径无创建/只读预检零写入 + Go/Harness 精确 `/proc/fd` 复核（注入 watchdog/错文件/额外 fd 必败）+ symlink/硬链接/父目录替换/竞争/预存在/非零/失败注入 + WAL/SHM 身份/替换 + 前后仓库 DB/WAL/SHM stat 扫描 |
| AC-02 | 不触发邮件/定时任务/真实 AI 费用 | FAIL（仓库默认 config 开启） | 设计；off 源码 PASS；local-stub 前置 | 临时 config 显式关闭；子进程无 AI/SMTP 变量；日志无 scheduler/email；AI off `/api/pet/think`=503/50301 无上游；stub 仅 loopback 且 gateway URL/端口强校验；禁止 real | 配置/日志/请求/stub 计数/环境检查 |
| AC-03 | 随机 loopback + 隔离环境 socket↔PID 全持有者独立归属 + 实例/DB/WAL+SHM 身份、不误连/不误写 | FAIL（当前无 host/identity/DB/隔离 socket 验证实现） | 设计 + **UNKNOWN（IMPLEMENTATION PREREQUISITE）** 隔离环境/DB 身份/identity/socket/Vite 运行时守卫实现 | 独立临时 VM/容器独占不共享 host PID/net；Harness 位于隔离环境最外层 PID namespace（`/proc/1/ns/pid` 相同或 PID 1）、同 net namespace、`/proc` 无 hidepid/完整可见（否则 UNSUPPORTED）；稳定双扫 `/proc/net/tcp`+`tcp6` 唯一 LISTEN inode 与当前可见 PID FD 持有者集合：Go/Vite/AI stub 恰好目标 PID、Chrome CDP 必须等于逐项验证的 `cdpAllowedHolders`（Chrome 树/runId/role/exe/UID/ns/starttime）；PID/starttime/cmdline/cwd/environ/UID/namespace 匹配；Go `/proc` 精确 main DB fd=1+WAL+SHM fd 与快照一致+边车锁 inode 不同、无 watchdog/额外 DB 类 fd；identity 精确字段/带 nonce 不回显；Mode A 冻结配置/运行时守卫/权威路由/代理 token 与直连 identity 一致；Mode B Go/DB/origin；非恶意/不抵御同 UID-root/宿主隐藏 namespace；失败均 fail closed 无 POST/无写入 | 隔离环境/嵌套 PID namespace/hidepid/fork-dup/扫描竞态/多持有者/CDP 非 Chrome 持有者/错 PID/权限/多监听者/DB 文件替换/额外 DB fd/WAL+SHM 替换/代理错指/运行时守卫违规/错误 origin 故障注入 + OS/日志/route-probe 校验 |
| AC-04 | 异常退出清理与不误杀（逐成员验证/CLEANUP_FAILED） | FAIL（现有 runner 残留案例） | 设计覆盖自动路径；SIGKILL/脱离会话/机器崩溃 UNKNOWN（明确无保证） | 正常/失败/可捕获信号超时后逐 PID/逐成员验证（PID/starttime/runId/role/cmdline/exe/UID/namespace；Chrome 树）并停止已验证进程、释放端口/DB fd；不凭 leader 宽杀 PGID；不匹配/未验证成员不 kill；清理失败/残留/suspect/服务端未确认停止进入 `CLEANUP_FAILED`（保留现场、不报告安全终止）；不触碰现有 workbench/Vite；人工/VM 销毁流程可执行 | 故障注入（失败/超时/SIGTERM/SIGKILL/setsid/PGID 未验证成员/leader 退出/服务端仍执行/残留 suspect）+ 进程/端口/PID/CLEANUP_FAILED 报告检查 |
| AC-05 | 不污染长期运行 Workbench 实例 | FAIL（默认路径风险） | 设计 + 前置（身份/路径/清理隔离） | 现有 `./build/workbench` PID 未变/未连接；仓库 `data/`、`logs/`、`preview/` 无写入；测试数据仅临时 DB；清理 CLEAN 后 runRoot/DB/WAL/SHM/journal/边车锁消失；CLEANUP_FAILED 保留现场但不复用且明确报告；无跨实例写入 | 前后 stat/进程监控 + 路径断言 + 清理状态/CLEANUP_FAILED 检查 |
| AC-06 | Phase R HTTP 只读 readiness 与 Phase I 初始化分离（启动顺序含 S0-S8） | FAIL（无 harness） | 设计 + **UNKNOWN（IMPLEMENTATION PREREQUISITE）** identity v2/initGuard/OpenVerified/route-probe | Phase R 期间 Harness 仅发送 GET（identity/routes/route-probe 带 X-E2E-Nonce；route-probe 不执行 handler/不访问 DB）、不调用 set-password/不写 DB；后端启动仅在 Harness-created 空 DB 身份/只读分类通过后执行 fresh 单事务 migration/bootstrap，既有 DB 只读校验且不迁移；`markInterruptedRuns` 仅有效 CLOSED 且在状态验证/secret/server.New 之后、最后 HTTP listener 之前执行；所有 fail-closed 早于 secret/业务恢复/listener/identity/API；R1-R7 全部通过才 READY_READONLY；Phase I 需再次核验能力/状态；普通 TCP/200/401/自报字段不作为归属证明 | 网络/服务日志审计（Phase R 无 POST/无业务写）+ 启动顺序/旧库不迁移/markInterruptedRuns 仅 CLOSED 故障注入 + socket/DB fd/身份/路由校验 |
| AC-07 | PID/PGID 逐成员与严格清理顺序 | FAIL（无 harness） | 设计；实现 UNKNOWN | 记录 pids.json(role/pid/pgid/starttime/runId/configPath/cmdlineHash)；清理逐 PID/逐成员验证（runId/role/PID/starttime/cmdline/exe/UID/namespace；Chrome 树/helper）；优先 pidfd；仅验证成员可发信号；不凭 leader killpg；TERM→等待→KILL→wait；残留/未验证→CLEANUP_FAILED；结果写 cleanup.json（terminationVerified/cleanupStatus/residual） | 管理逻辑测试 + 模拟不响应 TERM/PGID 含未验证成员/leader 退出/归属不匹配/CLEANUP_FAILED 用例 |
| AC-08 | 失败产物完整且脱敏 | FAIL（现有临时产物被删） | 设计；实现 UNKNOWN | 失败保留 stdout/`preview.log`/Console/异常/请求失败/截图/退出状态/cleanup；不含 token/密码/setupToken/明文 nonce/Authorization；成功不保留诊断 | 失败注入 + artifacts 内容/脱敏扫描 + 文件名 `preview.log` 校验 |
| AC-09 | 成功自动清理 | FAIL（无 harness） | 设计 | 成功后逐验证进程/端口/DB fd/WAL+SHM 为 0/释放；CLEANUP→DESTROYED（clean）；runRoot（含 journal/边车锁）删除；无 artifacts 复制（仅摘要）；若清理不成立进入 CLEANUP_FAILED 而非成功 | 成功路径检查 + 清理失败反例（必须 CLEANUP_FAILED） |
| AC-10 | 真实管理员初始化 + 登录 + 真实 token（Harness-created DB/驱动语义/CLOSED 完整性/事务安全） | FAIL（无 harness；源码无守卫/状态机/事务 API/DB 身份/CLOSED 持久化，`db.Open` 内 migrate+markInterruptedRuns，`server.go:347-375` 空密码激活存在） | 设计 + **UNKNOWN（IMPLEMENTATION PREREQUISITE）** 服务端 OpenVerified/守卫/状态机/DBTX/CLOSED 完整性/路由探针 | Harness 以 dirfd 创建 DB/data dir/身份/config；Phase R 通过驱动语义（仅 `file:` URI mode=rw `_query_only=1`、无 `_journal_mode`/普通 DSN、缺失路径不创建、预检零写入）、S2-S5 启动窗口 pinned 连接 main fd 恰好 1，S5 后归还单开池、WAL/SHM 精确身份、隔离 socket 全持有者、identity、冻结 Vite 运行时守卫/权威路由；Phase I 验证 OPEN/persisted/字段/身份/DB main+WAL+SHM 后单发 POST（epoch+前后 guard）；Step A/B 用 pinned `*sql.Conn` BeginTx(immediate)+完整 DBTX 单事务 CAS/RowsAffected、创建全新管理员+初始组织、写 initial_org_id/initial_admin_user_id+CLOSED、提交前 ValidateClosedInitTx；成功只读 identity 核验 CLOSED/persisted、身份/socket/main+WAL+SHM fd 未变，并用真实 `/api/userinfo` 验证初始管理员/组织/角色（服务端 ValidateClosedInitTx 保证完整性，Harness 不读 DB）；OPEN 只创建不激活；空密码/所有 set-password 分支非 OPEN 拒绝无 DB/token 副作用；INITIALIZING/部分数据/CLOSED 不完整/旧库/迁移版本不符/BROKEN 启动 fail closed；超时/中断/OUTCOME_UNKNOWN/commit 未知不重试、清理 CLEAN 销毁或 CLEANUP_FAILED 保留现场；登录 200/真实账号；不依赖 setupToken 一次性/限时 | 驱动语义/无创建/预检零写入；DB/data dir/文件/连接 fd/WAL+SHM 身份；旧库/状态缺失/损坏/迁移版本不符不迁移/不被 markInterrupted 更新；状态 schema/初始 ID/CLOSED 完整性/BROKEN/INITIALIZING 崩溃/部分数据；DBTX 无 d.conn/单事务/跨进程 CAS/锁冲突/提交未知/全分支空密码激活/仅创建/超时成功故障注入 + 后置 CLOSED/identity/真实 userinfo 核验 |
| AC-11 | 禁止假 token 与 fetch mock | FAIL（现有 UI mock） | 设计；测试适配 UNKNOWN | Mode A/B 测试脚本无 `MOCK` 注入、无 `test-token`；所有 `/api/*` 真实到达 Go 后端（Mode A 经 Vite proxy + preview.log/identity；Mode B 同源） | 源码检查 + CDP/后端 preview.log/proxy identity 验证 |
| AC-12 | 测试数据创建/清理 | FAIL（无 harness） | 设计 | 测试用户/业务对象经真实 API 创建且带 runId；仅临时 DB；失败/成功清理后无数据残留（DB/WAL/SHM 删除） | 数据流断言 + runRoot 清理后检查 |
| AC-13 | 真实 `/api` 请求（含 `/api/pet/think` 边界） | FAIL（UI mock） | 设计；off 源码 PASS；stub UNKNOWN | 基础 UI/API 真实命中后端；off 返回 503 回退本地规则且无上游；stub 仅 loopback；无浏览器 fetch mock | preview.log/后端日志/网络/ stub 计数 |
| AC-14 | AI Mock 与真实服务边界清楚 | FAIL（无 E2E 边界方案） | 设计；local-stub 实现 UNKNOWN | 默认 off 无外部请求；local-stub 仅 127.0.0.1 且 preflight 断言 gateway URL/端口/stub 归属；禁止 real；无真实 AI 凭据/费用 | 配置/环境/网络/日志检查 |
| AC-15 | 真实业务事件影响桌宠 | UNKNOWN（无真实后端测试） | 设计 | 真实 UI 事件/真实 job API 请求触发白名单事件并影响桌宠（Mode A DEV 钩子或 DOM）；无 mock/敏感内容 | 场景执行 + preview.log + DOM/DEV 断言 |
| AC-16 | 生命周期验证（关闭/隐藏/路由/卸载） | UNKNOWN（未验证） | 设计；CDP 可见性 UNKNOWN | 关闭/隐藏恢复/路由/卸载无残留 timer/rAF/listener/异常，真实 API 无泄漏；页面隐藏模拟方法实测（否则 UNKNOWN） | CDP 场景 + Console/异常 + DEV 探针（Mode A） |
| AC-17 | 不修改桌宠架构 | PASS（设计约束） | 设计 | 不改 PetLayer/Pet2D/RuntimeHost/Behavior/AI 边界、FeatureFlags 默认、隐私/坐标边界；只新增最小后端测试前置与测试接入 | 代码审核 + 红线检查 |
| AC-18 | CI 三 job 可实施（独立、缓存、产物、清理边界） | FAIL（当前无 CI） | 设计；实施 UNKNOWN | `go-test`/`pet-test`/`pet-real-e2e` 独立可并行；E2E 不阻塞基础 job；Go embed 先构建 dist；缓存键含 lockfile/构建配置/源码且不缓存 dist/runRoot/DB；失败 artifacts 脱敏上传；成功/失败清理与 CI 取消边界明确 | CI 实施后运行记录 + 失败 artifacts/清理故障注入 |
| AC-19 | 不引入新浏览器框架/外部服务 | PASS（设计约束） | 设计 | 复用 Chrome CDP + Python websockets；无 Playwright/Selenium 新依赖；无外部 DB/邮件/AI 服务 | 依赖清单审核 |
| AC-20 | 可重复运行结果一致 | UNKNOWN（未实现/未验证） | 设计 | 连续 2 次运行结果一致、无状态残留、无端口冲突、无残留进程；两轮 artifact 无差异 | 重复运行 2 次对比 + 清理检查 |
| AC-21 | 实例身份/能力探针实现与请求绑定（identity v2；启用态状态枚举） | UNKNOWN（IMPLEMENTATION PREREQUISITE） | 前置 + 设计 | `/api/__e2e/identity` 默认关闭；启用 loopback-only；`X-E2E-Nonce` 恒时比较，缺失/错误 404/403，响应不回显 nonce；字段固定 `identityProtocolVersion:2/service/runId/pid/listenAddress/configSha256/dbPathHash/startedAt/initGuardProtocolVersion/initGuardEnabled/initEndpointState(启用态仅 OPEN/INITIALIZING/CLOSED；DISABLED 不注册端点)/initStatePersisted`（无别名；BROKEN 不暴露 HTTP/identity）；`configSha256` 使用同一 config 原始字节（读/解析/哈希不一致即启动 fail closed）；`dbPathHash` 规范路径；Harness 独立复算 + `/proc` 精确 DB/WAL/SHM fd 集合；运行时状态来自实际守卫/持久化；不新增 admin/org identity 字段；无 token/密码/setupToken/nonce 泄露 | 源码/构建测试 + 请求头/版本/状态枚举/默认关闭验证 + 同字节篡改/配置替换测试 + 响应/日志无 nonce 扫描 + 精确字段/无别名断言 + 不依赖 admin/org identity 字段 |
| AC-22 | 初始化状态机、Verified DB/启动顺序、事务 API/CAS、CLOSED 完整性与并发/提交未知安全 | UNKNOWN（IMPLEMENTATION PREREQUISITE） | 前置 + 设计（R7：singleOpenConnector/BootstrapFresh） | R7：`singleOpenConnector` 全进程只允许一次 SQLiteDriver.Open，`MaxOpenConns(1)/MaxIdleConns(1)/ConnMaxLifetime(0)/ConnMaxIdleTime(0)`，S2-S5 pinned `*sql.Conn`，S5 后归还单开池；`BootstrapFresh` 直接执行 31 个 embed SQL 于单 `BEGIN IMMEDIATE` 事务、生成 `schema_migrations`/`schema_sha256`/`e2e_init_state`/roles 3 行（不调用 golang-migrate driver）；Step B 先 `ValidateClosedInitDataTx(tx)` 后 state=CLOSED 再 `ValidateClosedInitTx(tx)`；运行期改初始 admin/org/member 后重新 ValidateClosedInitTx，失败 close HTTP/identity；状态机 `DISABLED→OPEN→INITIALIZING→CLOSED`+`BROKEN`；仅 Harness 以 dirfd 独占创建空 DB（DB/data dir dev+ino）经只读预检/只读空库分类通过后单事务 migration+bootstrap 写 OPEN/fresh_bootstrap=1；旧库/状态缺失/损坏/迁移版本不符/部分 migration/BROKEN 只读 fail closed、不迁移不写业务；禁止 `INITIALIZING→CLOSED` 自动恢复；CLOSED 仅 `ValidateClosedInitTx`（初始 admin/org/active owner-or-admin ID/密码/状态/身份/schema 版本）通过才提供 identity；状态表单行/初始 ID CHECK/重复/缺失/表缺失/未知/损坏/额外行 fail closed；`/api/set-password` 全分支（含 `server.go:347-375` 空密码激活）handler 前门禁，仅创建全新管理员+组织；完整 DBTX API（EmailTakenTx/FindUserIDByNameTx/EnsureUserOrgTx/SeedUserOrgFeaturesTx/Validate/GetSummary）仅用 pinned `*sql.Conn`/`*sql.Tx`，无 d.conn/内部 commit/第二连接/旧函数；`_txlock=immediate` 驱动验证；Step A/B 单事务 CAS+RowsAffected+初始 ID+CLOSED；Step B 失败回滚无部分数据/latch；提交未知 OUTCOME_UNKNOWN 不成功/不继续/关闭正常服务；`db.Open`/`markInterruptedRuns` 不在状态判定前，`markInterruptedRuns` 仅有效 CLOSED 后执行；同进程/跨进程仅一个成功；超时 Harness 不重试销毁 runRoot | DB 身份/dirfd/驱动无创建/预检零写入/fd 精确集合（无 watchdog）/WAL+SHM；旧库不迁移、业务表不被 markInterrupted 更新；状态 schema/初始 ID/重复/缺失/未知/损坏/旧库/BROKEN/INITIALIZING 崩溃/部分数据/CLOSED 不完整；DBTX 接口无遗漏/注入 d.conn/双连接/旧函数/内部 commit；BEGIN IMMEDIATE 驱动验证；跨进程 CAS/锁冲突/Step A-B 失败/提交未知/全分支空密码激活/仅创建/超时成功故障注入 + 后置 CLOSED/userinfo 完整性核验 |
| AC-23 | Mode A 构建/代理/冻结配置/运行时守卫/watcher/权威路由/就绪准确 | FAIL（当前无实现；Vite 验证设计需 R7 Worker/esbuild 允许清单实现） | 设计；实施 UNKNOWN | Mode A 先构建 dist 再 Go build；Browser→Vite→/api proxy→Go；Vite 独立 readiness/超时/隔离环境稳定全持有者 socket↔PID/`VITE_API_TARGET` 精确匹配；**完整静态依赖清单（主配置/递归静态依赖/插件/.env+mode env/环境/冻结配置+guard 文件）+ 冻结配置哈希绑定 + Node 运行时守卫 preload（阻止/记录动态 import、清单外读取、插件副作用、proxy/路由改写；不可用/违规失败）+ 代理实例 token + 权威 `/api/__e2e/routes` 与无副作用 `/api/__e2e/route-probe` 经 Vite 与直连 Go 全部一致（禁止 OPTIONS 204 冒充）+ 父目录 watcher 覆盖/心跳/处理截止/原子替换**；经代理 identity 与后端一致（nonce 无回显/精确字段）；后端 `/` 归属 Go embed；执行时序图与实际路径一致（含响应经 Vite） | 构建/启动日志 + Vite 依赖/冻结配置/运行时守卫（动态/惰性/插件副作用故障注入）/实例 token/权威路由/watcher 原子替换/心跳缺失/溢出/socket 故障注入 + preview.log 验证；R7：esbuild service（--service=0.21.5 --ping）与 Worker wildcard 身份验证、Worker 内 import/fs/spawn 阻断记录、非允许 spawn 即 abort、无法证明 Worker 覆盖 UNSUPPORTED |
| AC-24 | Mode B 同源 embed smoke 边界 | FAIL（未实现） | 设计；实施 UNKNOWN | Harness 创建 DB/data dir 身份/显式 config/隔离环境稳定 Go socket 全持有者/DB main+WAL+SHM 精确 fd/Chrome CDP `cdpAllowedHolders` 通过；Go embed 同源页面/assets/api；无 Vite；无 DEV hooks；真实登录；smoke 清单（§6.2）逐项 PASS；退出条件满足；失败/取消进入 ABORT/CLEANUP→DESTROYED(clean) 或 CLEANUP_FAILED | Mode B smoke 运行 + DB main+WAL+SHM fd/socket/CDP 允许规则验证 + DOM/network/preview.log 断言 + CLEANUP/CLEANUP_FAILED 检查 |
| AC-25 | HOME/配置回退/路径/目录 fd 隔离（Harness 创建 DB/data dir；fresh/既有区分） | FAIL（当前无实现） | 设计；实施 UNKNOWN | 所有子进程 HOME/XDG 在 runRoot；Harness 以 dirfd 新建唯一 runRoot/data、独占创建空 `test.db`（0600、记录 DB 与 data dir dev/ino、无 WAL/SHM/journal），生成含 expected DB/data dir 身份的 config(0600)；Go 以 openat2/dirfd 校验父目录/文件/无符号链接/硬链接，关闭探测 fd、边车锁独立；config 规范绝对路径/同一原始字节读哈希解析、E2E guard 禁 `config.Load` 回退/相对路径/未验证路径；**fresh 候选 size=0；既有合法 OPEN/CLOSED 允许非零 size 但必须通过只读分类/状态/schema 校验（不得以大小直接放行/拒绝）**；DB/WAL/SHM/journal/static/log/preview.log/profile/artifacts 隔离；不落回 `~/.local/state/workbench`/仓库 data/logs；全局 `-config` fail-fast 可选不替代 E2E 显式配置前置 | 路径断言/文件/目录身份审计 + config 缺失/畸形/相对路径/回退/字段缺失/预创建 DB/替换/父目录替换/既有非零 DB 合法与非法故障注入 |
| AC-26 | PGID 逐成员/SIGKILL/脱离会话残留与 CLEANUP_FAILED 边界如实管理 | FAIL（现状无保障）/ UNKNOWN（无保证） | 设计：自动路径覆盖 + 逐成员验证 + 无保证声明 + CLEANUP_FAILED/人工流程 | 自动清理路径逐 PID/逐成员按 runId/role/PID/starttime/cmdline/exe/UID/namespace 验证；未验证成员/leader 退出不 killpg；不误杀；SIGKILL/脱离进程组/机器崩溃不宣称自动清理；清理失败/残留/服务端未确认停止进入 CLEANUP_FAILED 保留现场、不报告安全终止；提供人工/VM 销毁与只读核验流程；CI 使用临时 VM/timeout | 故障注入（未验证 PGID 成员/leader 退出/setsid/残留/CLEANUP_FAILED）+ 人工流程演练 + 产物/清理记录审核 |
| AC-27 | 隔离环境 Linux `/proc` 监听 socket 全持有者验证（Go/Vite/AI stub/Chrome CDP 允许规则） | FAIL（当前无实现） | 设计前置（Harness 实现）；Linux 基线/独立隔离环境 | 独立临时 VM/容器独占不共享 host PID/net；Harness 位于环境最外层 PID namespace（`/proc/self/ns/pid == /proc/1/ns/pid` 或 PID 1）、同 net ns、`/proc` 无 hidepid、全候选 PID FD 可完整枚举；不可见/嵌套/隐藏/无法确认运行器隔离保证 → UNSUPPORTED/fail closed；稳定双扫 `/proc/net/tcp`+`tcp6` 唯一 LISTEN 127.0.0.1:port inode 与当前可见 PID `/proc/<pid>/fd/*` 持有者：Go/Vite/AI stub 恰好目标 PID；Chrome CDP 必须等于 CDP 连接前记录的 `cdpAllowedHolders`（默认主 PID；多进程仅允许逐项验证的 Chrome 树后代：PPID 链/同 UID+ns/同 Chrome exe/helper cmdline/runId+role environ/cwd/non-zombie；否则 UNSUPPORTED），连接前/后/guard 重验不变；PID/starttime 整体第22字段/comm后index19、namespace、UID/cmdline/cwd/environ 匹配；`ss` 仅辅助；不宣称证明宿主/隔离外 namespace/不防同 UID-root/不消除扫描后 TOCTOU；macOS/Windows UNKNOWN/fail closed | 隔离环境/嵌套 PID namespace/hidepid/跨 PID namespace/稳定扫描竞态/fork-dup 继承/进程消失/多监听者/Go/Vite/AI stub/CDP 持有者/Chrome helper 允许规则/CDP 非 Chrome 树/平台不可用故障注入 |
| AC-28 | 运行期身份守卫（Harness-only；DB/WAL+SHM 精确 fd、Vite 运行时守卫/watcher 活性/权威路由、取消状态机/CLEANUP_FAILED/OUTCOME_UNKNOWN） | FAIL（当前无实现；R7 Vite Worker/esbuild 允许清单） | 设计前置（Harness 实现） | 唯一所有者退出事件 watcher（pidfd/阻塞 wait/SIGCHLD，无高频轮询/rAF）；不可用/不可靠或 fallback 仅阶段检查 → UNKNOWN/不得 PASS；guard 在关键阶段/写前后重验 DB main fd=1+WAL/SHM 精确集合、隔离环境稳定 socket 持有者、namespace、config 原始字节、Vite 依赖清单/冻结配置/运行时守卫（动态/惰性/插件副作用失败）/实例 token/权威 `/api/__e2e/routes`+`route-probe`、identity、浏览器 origin、Chrome CDP `cdpAllowedHolders`；Vite watcher 监听清单+冻结文件父目录覆盖原子替换/重命名/删除/重建/溢出，独立低频率心跳/处理截止看门狗监测活性/失效/挂起；不可靠 preflight fail closed/运行期 abort，禁止 fallback 通过；不假设同 PID 内部重启改 PID/inode，token/hash 不证明保留同插件行为内存重启（UNKNOWN）；**`RUNNING→ABORT_REQUESTED→ABORTED→CLEANUP→DESTROYED/CLEANUP_FAILED` 不可逆**；所有写/异步回调/重试/延迟步骤 epoch 拒绝；阻塞 HTTP timeout+shutdown/close；CDP 断开≠页面停止，确认或强制终止严格归属 Chrome 树；已发未回 `OUTCOME_UNKNOWN` 禁止重试/继续/复用 DB/runRoot；清理逐成员验证，清理失败/残留/服务端未确认停止 → CLEANUP_FAILED 不报告安全终止、保留现场；客户端停等≠服务端停止执行；不自动返回 RUNNING/不复用旧身份；不改 PetRuntime/PetLayer | watcher 失效/心跳缺失/溢出/原子替换删除重建/冻结文件变更/运行时守卫不可用或违规/动态 import/惰性读取/插件副作用/额外路由/权威 route-probe 不一致/同 PID 重启/token 或路由变化/DB fd 或 WAL+SHM 变化/稳定扫描竞态/阻塞 HTTP/CDP 命令/页面异步回调重试/OUTCOME_UNKNOWN/清理失败/未验证 PGID 成员/CLEANUP_FAILED 故障注入 + 源码架构边界审查；R7：esbuild 子进程与 Worker 允许清单/身份/worker 内 import/fs/spawn 阻断测试 |
| AC-29 | 威胁模型/信任边界与 nonce/runId 可见性 | UNKNOWN（当前无实现；设计已修订） | 设计；实现 UNKNOWN | §4.6/§4.7.0/§4.8 覆盖普通端口竞争/其他 Workbench/旧 Harness/错误配置/恶意同 UID/root/不可见或嵌套 PID namespace-hidepid（UNSUPPORTED/UNKNOWN）；明确不防御恶意同 UID/root、不宣称可见扫描证明宿主/全部 namespace/消除 TOCTOU；独立临时 VM/容器不共享 host PID-net namespace 为外部前提；Vite 运行时守卫/冻结摘要/实例 token 不证明保留同插件行为的内存重启；客户端停等≠服务端停止执行、在途写不可撤回；nonce CSPRNG 每实例新生成+Go config0600+内存+`X-E2E-Nonce` 请求头、不写普通环境/命令行/pids/日志/artifacts/浏览器、响应不回显；Vite `/vite-identity` 仅 nonce 头存在性/格式校验不校验值；runId 非秘密关联 ID；外部旧 config 重启旧 nonce 边界由 IdentityGuard 检测/中止（R3-L01）；ABORT 不可逆/OUTCOME_UNKNOWN 禁止复用 DB/runRoot/CLEANUP_FAILED 不报告安全终止（R5/R6） | 文档审查 + nonce 扫描（响应/日志/artifacts/env/cmdline）+ 随机性/重试新 nonce 验证 + 外部重启边界/嵌套隐藏 namespace/客户端停等/CLEANUP_FAILED 边界测试 |
| AC-30 | Mode A 代理目标/路由/运行时守卫与 Mode B 浏览器 origin 验证 | UNKNOWN（前置实现） | 设计；实施 UNKNOWN | Mode A：隔离环境稳定 Vite LISTEN inode 持有者等于目标/允许规则、`VITE_API_TARGET` env 精确等于本次后端、完整依赖清单（主配置/递归静态依赖/插件/.env+mode env/环境/冻结配置+guard 文件）与冻结配置哈希绑定、运行时守卫 preload 阻止/记录动态 import/清单外读取/插件副作用/proxy 或路由改写（不可用/违规失败）、代理实例 token/响应头、解析路由仅 `/api`→本次 Go、权威 `/api/__e2e/routes`+无副作用 `route-probe` 全部经 Vite 与直连 Go 一致、经代理 identity 与直连一致无 nonce；watcher 覆盖清单+冻结文件父目录/原子替换/删除重建/溢出/失效+心跳/处理截止，不可靠/不可证明即 fail closed/UNSUPPORTED；不假设同 PID 重启改 inode，明确内部重启/摘要证明边界（UNKNOWN）；Mode B：Go/DB 身份+main/WAL/SHM fd+全持有者、浏览器 origin/URL 每阶段精确 `http://127.0.0.1:<backendPort>`、无 Vite、Chrome CDP 允许规则；失败进入取消状态机/OUTCOME_UNKNOWN/CLEANUP_FAILED | Vite/Go 全持有者/继承 FD/DB 身份/WAL+SHM；动态 import/惰性读取/插件副作用/运行时守卫缺失或违规/配置依赖变更/原子替换删除重建/watcher 心跳缺失或溢出/冻结文件修改/同 PID 重启/权威路由探针/代理错指/env 篡改/Mode B 错 origin/取消状态机/CLEANUP_FAILED 测试；R7：esbuild/Worker 允许子进程与 Worker 覆盖、routeID/routeSetHash/GetRoutesReadOnly/route-probe 全量一致 |

---

## 14. Git 工作区状态

- 本轮（第九轮定点修订 R9）开始时：`HEAD = 9bb61b303d2faeb636e6115ebbd3e22480e29d65`（`feat(pet): 完成阶段 9.2B 2D 桌宠与按需快照刷新验收`），分支 `main`；0 个 tracked 文件修改。
- R8 设计交付并新增 R8 独立审查报告后，工作区未跟踪文件共 **12** 个（均为既有文档/审查报告；本轮仅修改设计报告，不改变 Git 未跟踪状态；其他文件均未修改；`1.md` 已不存在，不再列出）：
  - `?? frontend/src/pet2d/docs/STAGE10_1A_1_TEST_INFRASTRUCTURE_INVESTIGATION.md`
  - `?? frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_DESIGN.md`（本轮唯一修改文件）
  - `?? frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW.md`（未修改）
  - `?? frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW_R2.md`（未修改）
  - `?? frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW_R3.md`（未修改）
  - `?? frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW_R4.md`（未修改）
  - `?? frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW_R5.md`（未修改）
  - `?? frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW_R6.md`（未修改）
  - `?? frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW_R7.md`（未修改）
  - `?? frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW_R8.md`（未修改）
  - `?? frontend/src/pet2d/docs/STAGE10_PRODUCT_AND_ARCHITECTURE_ROADMAP.md`
  - `?? frontend/src/pet2d/docs/STAGE10_ROADMAP_FINAL_REVIEW_REPORT.md`
- R7 修订前设计 1521 行/347547 字节，SHA-256 `c999162f03a987729521ba3e799a6e3efbf878450ae93ec3f1e85678790afc62`；**R8 修订交付实测 1560 行 / 363817 字节 / SHA-256 `1e69d23b56bca6a4f71a40e872aebc27aa6b2b311cd0f2e8a889e563cb4c9034`**（R8 独立审查报告记录值，审查基线）；R9 修订后行数/字节数/哈希以交付时 `wc -lc`/`sha256sum` 复核（自引用 SHA-256 不内嵌，避免写入后自相矛盾）。
- 未修改任何源码/测试/配置/依赖/CI 文件；未新增 Harness 脚本/测试；未新增/修改任何审查报告；未运行测试；未启动/停止服务；未访问数据库；未安装依赖；未执行 Git add/commit/push；未部署；未开始 10.1A-3。

---

## 15. 待审查决策点

1. 是否批准 Phase 0 的最小后端新增能力：`server.host` loopback、`server.e2e` + 只读 `GET /api/__e2e/identity` v2（`X-E2E-Nonce`、不回显 nonce、固定字段、`BROKEN` 不暴露）+ 只读 `/api/__e2e/routes`/`route-probe`（nonce、不执行 handler/无副作用）、显式 config 原始字节哈希/解析、**R7 OpenVerified/身份/启动顺序**（`file:` URI `mode=rw&_query_only=1&_txlock=immediate`、禁止普通路径 DSN/`_journal_mode`、驱动无创建/预检零写入实测、pinned 唯一 `*sql.Conn`、无 DB watchdog、边车锁、main DB fd 恰好 1、WAL/SHM 授权后精确绑定、Harness 精确 `/proc` 复核、S0-S8 启动顺序、仅 fresh 单事务 migration/bootstrap、旧库/损坏/迁移版本不符只读 fail closed 不迁移、仅有效 CLOSED `markInterruptedRuns`）、初始化守卫（`DISABLED→OPEN→INITIALIZING→CLOSED`+`BROKEN`、状态表初始 ID/CHECK、`ValidateClosedInitTx`/`GetClosedInitSummaryTx` 精确不变量、完整 DBTX API/pinned BeginTx 唯一事务所有者/Step A-B 单事务 CAS/初始 ID/提交未知 OUTCOME_UNKNOWN、`/api/set-password` 全分支门禁且仅创建全新管理员/组织）。未批准/未完成前禁止实际 E2E 初始化，实例归属/初始化安全验收保持 `UNKNOWN（IMPLEMENTATION PREREQUISITE）`。
2. 是否接受 Harness-only IdentityGuard 与独立临时 VM/容器隔离基线（独占不共享 host PID/net；Harness 位于最外层 PID namespace、同 net ns、无 hidepid/完整可见，否则 UNSUPPORTED；Go/Vite/AI stub 恰好目标 PID、Chrome CDP 必须等于逐项验证 `cdpAllowedHolders`；DB main+WAL+SHM fd 精确集合；Vite 完整依赖清单/冻结配置/Node 运行时守卫/权威路由/watcher 覆盖+心跳/实例 token；`RUNNING→ABORT_REQUESTED→ABORTED→CLEANUP→DESTROYED/CLEANUP_FAILED` 不可逆/OUTCOME_UNKNOWN/逐成员验证清理/CLEANUP_FAILED 不报告安全终止）；确认信任边界为“仅受信任隔离环境防误连/端口竞争/非恶意混淆，不抵御恶意同 UID/root/宿主或隔离外隐藏 namespace 进程，依赖 VM/runner 外部隔离前提”，以及 macOS/Windows/不支持驱动语义时 UNSUPPORTED/UNKNOWN/fail closed；已入服务端在途请求不可撤回/客户端停等≠服务端停止/残余 TOCTOU 标 UNKNOWN。
3. 是否接受 `-config` 全局显式路径缺失 fail-fast 为**可选加固**，但 **E2E guard 启用路径强制显式有效配置、禁止 `config.Load` 回退/相对路径/未验证路径**；必选项为预检字段校验 + 原始字节绑定 + HOME 隔离 + `configSha256` 校验。
4. 是否接受 Mode A（Vite dev + 真实后端，保留 DEV 钩子，需先构建 dist，必须部署运行时守卫/可靠 watcher/权威路由）作为桌宠深度 UI 真实 E2E 主模式；Mode B（embedded 同源）仅做 §6.2 最小 smoke。
5. 是否接受默认 `AI_MODE=off` 与可选 `local-stub`（仅 loopback、preflight 强校验）边界；不接真实 AI。
6. 失败 artifacts 保留位置/保留期与 CI 上传策略；`pet-real-e2e` 初期 advisory/non-blocking、稳定后再评估门禁的意见。
7. Chrome/CDP 页面可见性/生命周期模拟能力与 Chrome CDP 多进程持有者架构需在 10.1A-3 实测确认；无法满足 `cdpAllowedHolders` 规则时 UNSUPPORTED，不用 mock 伪造。

---

## 16. 独立审查问题闭环表（B-01～B-06）

| ID | 原审查问题摘要 | 修订位置 | 解决方式 | 仍未解决的前置条件/状态 |
|---|---|---|---|---|
| **B-01** | `setupToken` 调用 `/api/set-password` 不能可靠证明实例归属；普通 TCP/HTTP 200/API 状态码不足；存在端口竞态、误连空用户外来 Workbench 写入真实 DB、探测创建业务数据风险；需只读探针、nonce 与进程/配置/监听/runId 绑定，readiness 与初始化分离 | §0.1 第 3 项；§0.2；§2.2/§2.4；§3.3；§4.3（R1-R7）；§5.1；§9 安全证明 3；§10.1 时序；§11；§12 Phase 0/1；§13 AC-03/AC-06/AC-21 | 删除 `setupToken` 归属证明；readiness 全只读 GET；新增只读 `GET /api/__e2e/identity` 设计（nonce/runId/pid/starttime/cmdline/cwd/listen/configSha256/dbPathHash + OS 校验 + Mode A 代理一致性）；不得以 TCP/200/401/状态码作为归属证明；端口只读阶段可重试、服务重启即失败；`READY_READONLY` 与 `INIT_ALLOWED` 两个独立阶段，初始化前再次校验身份 | **`UNKNOWN（IMPLEMENTATION PREREQUISITE）`**：`server.host` + `server.e2e` + `/api/__e2e/identity` 探针当前源码不存在，需 Phase 0 新增并验收；探针配置哈希/DB 哈希字段需 main/server 最小实现 |
| **B-02** | 进程/资源隔离缺口：Vite/AI stub 无归属标记；缺 HOME 隔离与 `config.Load` 缺失回退处理；路径/日志文件名 `access.log` 错误；清理需多重归属校验；PGID 对脱离进程组/SIGKILL/机器异常无保证；需安全残留检测与人工处理、禁误杀 | §0.1 第 5/8 项；§3.1/§3.2/§3.3；§4.1.2；§4.2；§4.4/§4.5；§7.2；§9 安全证明 1/4/5；§11；§12 Phase 0/1；§13 AC-01/AC-04/AC-07/AC-25/AC-26 | 所有子进程统一 `WB_E2E_RUN_ID` + HOME/XDG 隔离到 runRoot；逐子进程定义 argv/cwd/env/config/路径；`preview.log` 全部修正；预检 config 存在/0600/哈希 + probe 验证配置加载；严格终止判据（PID+starttime+runId+cmdline/路径/角色，全匹配才 kill）；明确 PGID 边界（setsid/SIGKILL/崩溃不保证）；新增只读人工残留核验与处置流程；禁止 pkill/按端口杀；成功/失败清理与诊断顺序统一 | **`UNKNOWN（IMPLEMENTATION PREREQUISITE）`**：Harness 的 runId/HOME/严格清理/人工流程/失败产物实现尚未存在；`config.Load` 缺失回退仍为源码行为（由预检+HOME+probe 哈希防护；`-config` fail-fast 为可选加固（非必选；预检字段校验为必选））；Vite cache `node_modules/.vite` 暂未隔离（已声明限制）；SIGKILL/脱离进程组/机器崩溃**不承诺**自动清理（UNKNOWN） |
| **B-03** | Mode A/B 启动边界错误：Go embed 需要 `frontend/dist`，原设计称 Mode A 无需 dist；Mode A 请求路径应明确 Browser→Vite→proxy→Go；不得把后端 `/` 说成 Mode A 由 Vite 提供；需明确 Vite readiness/超时/端口归属与独立 Go readiness | §0.1 第 2 项；§2.2/§2.3/§2.4；§3.1；§4.1.1/§4.1.2；§4.3 R5/R6；§5.1 初始化直连后端；§6.1/§6.3；§10.1/§10.2；§11；§13 AC-23 | 明确 Mode A/B Go 编译都先构建 `frontend/dist`（Harness/CI 责任，加构建锁，记录哈希）；Mode A 路径 Browser→Vite→`/api` proxy→Go；Mode B 同源 Go；后端 readiness 与 Vite readiness 分开：后端直连 identity/`/`/userinfo；Vite 独立端口/PID/runId/cwd/超时 + `GET /` 200 + 经 Vite 代理 GET identity 必须与后端一致；修正架构与执行时序图 | **`UNKNOWN`**：dist 构建脚本/锁/校验与 Vite readiness 尚未实现；依赖 B-01 身份探针与 `server.host` 前置；现有 UI 测试 mock/固定端口适配尚未实施 |
| **B-04** | 初始化安全与原子性：不得复用 readiness；`setupToken` 源码无一次性/限时/限流与失败保证，不得假设；只能对已验证临时 DB 初始化；需要并发保护避免 check-then-act 竞态；现有 API 不足须标实施前置缺口 | §0.1 第 4/6 项；§1（`server.go` 事实）；§4.3 R7；§5.1（初始化阶段/单发/歧义处理）；§5.2；§9 安全证明 1/3；§12 Phase 0/1/2；§13 AC-06/AC-10/AC-22 | 独立 Phase I（仅 `READY_READONLY` 后），初始化前再次 identity 复核，直连后端单发一次 POST，不自动重试；明确源码 setupToken 非一次性/无限时/无并发原子性；设计并发保护：服务端最小互斥/事务或测试专用门禁 + Harness 单发协议；失败/歧义清理重开不重复初始化；token/密码/setupToken 不入日志/artifacts | **`UNKNOWN（IMPLEMENTATION PREREQUISITE）`**：`/api/set-password` 首次初始化原子/并发保护当前源码不存在，必须在 Phase 0 新增并并发测试验收；未完成前 AC-10/AC-22 不得 PASS（该项为阻断前置） |
| **B-05** | Mode B 目的/启动/范围/退出条件不明确，易与 Mode A 混淆；需明确 Mode A 浏览器访问/代理/真实认证链路；修订 Mermaid 准确反映两模式实际路径；不得把未实现画成现有能力 | §0.1 第 2 项；§2.2/§2.3/§2.4；§6.1/§6.2/§6.3/§6.4；§10.2；§11；§12 Phase 3/4；§13 AC-23/AC-24 | Mode B 明确定义为 Go embed 同源 smoke：目的、启动（构建 dist+Go、无 Vite、直接后端 URL）、最小 smoke 清单 B-01~B-05、退出条件；Mode A 明确 Browser→Vite→proxy→Go 与真实登录链路；新增 Mode A/B 验收边界对照表避免重复；执行时序图区分 Mode A 经 Vite 代理与 Mode B 同源；架构图/启动图/清理图同步；所有未实现能力均标注前置/UNKNOWN | **`UNKNOWN`**：Mode A 测试适配与 Mode B smoke 用例尚未实现；Mode B 无 DEV 钩子需实测；依赖 B-01/B-03 前置 |
| **B-06** | CI 与构建依赖不完整：未明确 dist 生成时机/责任与 job 依赖；缓存键需考虑锁文件/构建配置/源码；失败 artifacts 收集/脱敏/保留/清理；成功/失败临时目录清理；CI 失败/超时/取消清理边界；不得把未配置 CI 写成现状 | §0.1 第 9 项；§0.2；§3.1；§4.1.1；§7；§8.1/§8.2/§8.3/§8.4；§9 安全证明 4；§11；§12 Phase 5；§13 AC-08/AC-18 | 明确 `go-test`/`pet-real-e2e` 先构建 dist 再 Go，`pet-test` 无需 dist；`pet-real-e2e` 独立 job 不阻塞基础 job（初 advisory）；缓存键含 pnpm lockfile/package.json/Node 与 go.mod/go.sum/Go 版本/tag；明确 `frontend/dist` 不缓存（若缓存需覆盖配置/源码/锁文件等全量 key）；失败 artifacts 仅失败脱敏保留、成功不保留、清理流程（先采集→停进程→复制→删 runRoot）；明确 CI 超时/取消/SIGKILL 不保证自动清理，依赖临时 VM/人工流程；CI 未配置现状标 FAIL/UNKNOWN | **`FAIL（当前无 CI）` / `UNKNOWN（实施）`**：CI 文件、`pet-test` runner 失败产物扩展、缓存/上传/临时 VM 配置均未实施；需 Phase 5 验收；CI 取消硬杀场景自动清理无保证（已声明） |

### 16.1 本报告修订后的剩余前置/UNKNOWN 汇总（R9）

1. **阻断性实施前置（Phase 0/1 必须完成，否则不得实施 10.1A-3 E2E 初始化/浏览器验收）**：
   - **R8 新增/修订前置**：S2 读回 `query_only=1`/`foreign_keys=0`；S4 写前 `query_only=0` 读回 0，FRESH 事务前 `foreign_keys=OFF`、提交后 `foreign_keys=ON` 读回 1 并 `PRAGMA foreign_key_check`；S5.5 读回 `query_only=0`/`foreign_keys=1`/`journal_mode=wal` 后归还单开池；`schema_sha256` 纳入元数据白名单且 `BootstrapFresh` 不重复写 roles；`sqlitevec.Auto()` 首个 Open 前只调一次并检查返回值；`EnsureVecIndex`/`EnsureFTS` 仅有效 CLOSED 后 `RunStartupRecovery` 调用；验收见 §5.1.2.8/§5.1.3 16-20。
   - **R9 补定前置（R8-L01）**：`schema_sha256` 必须按 §5.1.2.8.1 从 `embed.FS` 的 31 个 `*.up.sql` 固定顺序、原样字节、无分隔符拼接，写入/重算固定测试向量 `cc3ac983b43ec8d4ec22ae29a337577e8a503b0861f0a119f982e162d0659e50`；Phase 0 以固定向量、清单 hash 混淆、hex 文本 hash 混淆、分隔符/换序/注释剥离/末尾换行变动/`.down.sql` 纳入/运行时磁盘内容等反例验收，见 §5.1.3 12/18。
   - **R7 新增/修订前置**：`singleOpenConnector` 全进程唯一底层 Open + S2-S5 pinned conn + S5.5 `conn.Close()` 归还 `MaxOpenConns(1)` 单开池；`BootstrapFresh` 直接执行 31 个 embed SQL 的单 `BEGIN IMMEDIATE` 事务（不调用 golang-migrate driver）并维护 `schema_migrations(version,dirty)`/`schema_sha256`/roles 3 行种子；Step B 先 `ValidateClosedInitDataTx` 后 `ValidateClosedInitTx`；Vite 5.4.21/esbuild 0.21.5 子进程/Worker 允许清单与 Worker 继承 guard；`GetRoutesReadOnly` routeID/routeSetHash/route-probe 契约；运行期 CLOSED 不变量检查；
   - `server.host` loopback；`server.e2e` + 只读 `GET /api/__e2e/identity` v2（`X-E2E-Nonce` 恒时比较/不回显 nonce/固定字段/`BROKEN` 不暴露）+ 只读 `/api/__e2e/routes` 与 `/api/__e2e/route-probe`（nonce、不执行 handler/不访问 DB/无副作用）；显式有效 config 同一原始字节读/哈希/解析，E2E guard 禁回退/相对路径/未验证路径；
   - **Harness 创建 DB + 驱动/OpenVerified/连接 fd/启动顺序（R6-01/02/03）**：Harness dirfd 创建唯一 runRoot/data、独占空 `data/test.db`(0600) 并记录 DB 与 data 目录 dev/ino，WAL/SHM/journal 不存在，生成含 expected 身份 config；Go 以 `openat2`/逐级 dirfd 校验父目录/文件身份，关闭探测 fd（无 DB watchdog），仅持有独立边车锁；SQLite 仅用 `file:` URI `mode=rw&_query_only=1&_txlock=immediate`（禁止普通路径 DSN/`_journal_mode`）；驱动语义/缺失路径无创建/只读预检零写入必须实测，不满足 UNSUPPORTED/fail closed；pinned 唯一 `*sql.Conn`、开库前后 `/proc/self/fd` 差集 main fd 恰好 1 且匹配 dev/ino/规范路径/`PRAGMA database_list`，Harness `/proc` 精确集合复核（main/WAL/SHM/边车锁，无额外 DB 类 fd）；WAL/SHM 仅在授权后由同一连接创建并绑定 0600/nlink=1/UID/dev+ino/fd；S0-S8 启动顺序：只读预检→只读分类→仅 fresh 单事务 migration/bootstrap→状态验证→secret/server.New→仅有效 CLOSED `RunStartupRecovery/markInterruptedRuns`→最后 HTTP listener；旧库/状态缺失/损坏/迁移版本不符/部分 migration/BROKEN 只读 fail closed、不迁移不写业务；`db.Open` 不得用于 guard 启用路径；所有 fail-closed 早于 secret/业务恢复/listener/identity/API；
   - **服务端初始化守卫（R5-02/03/R6-M03/M04）**：状态机 `DISABLED→OPEN→INITIALIZING→CLOSED`+`BROKEN`；状态表 schema 单行/state/protocol/fresh/db_dev+ino/`initial_org_id`/`initial_admin_user_id`/CHECK；仅 fresh 单事务 bootstrap 写 OPEN；`ValidateClosedInitTx` 精确 SQL 不变量（初始管理员 platform admin/password 非空、初始组织、active owner-or-admin 成员、初始 ID、schema 版本、DB 身份）+ `GetClosedInitSummaryTx`；完整 DBTX API（含 `EmailTakenTx`/`FindUserIDByNameTx`/`EnsureUserOrgTx`/`SeedUserOrgFeaturesTx`/摘要/校验）；pinned `*sql.Conn.BeginTx`（`_txlock=immediate` 已验证）唯一事务所有者，无 d.conn/内部 commit/第二连接/旧函数；Step A/B 单事务 CAS/RowsAffected/初始 ID/CLOSED，失败回滚/latch，提交未知 OUTCOME_UNKNOWN；全分支 `/api/set-password` handler 前门禁且仅创建全新管理员/组织；
   - **Harness 实施前置（设计已定义，代码尚未存在）**：独立临时 VM/容器（独占不共享 host PID/net；Harness 最外层 PID namespace、`/proc` 无 hidepid/完整可见，否则 UNSUPPORTED）；稳定双扫 `/proc/net/tcp`+`tcp6` 与可见 PID FD；Go/Vite/AI stub 恰好目标 PID，Chrome CDP 必须等于逐项验证 `cdpAllowedHolders`；DB 精确 fd 集合核对；Vite 完整依赖清单/冻结配置/Node 运行时守卫 preload/权威路由清单+route-probe/父目录 watcher 覆盖+独立低频率心跳/处理截止看门狗（无 fallback 通过）；取消状态机 `RUNNING→ABORT_REQUESTED→ABORTED→CLEANUP→DESTROYED/CLEANUP_FAILED`+epoch+HTTP timeout/shutdown-close+CDP 页面确认或强制终止 Chrome 树+逐 PID/逐成员验证清理+CLEANUP_FAILED 保留现场/不报告安全终止+OUTCOME_UNKNOWN；必选预检字段校验；macOS/Windows/不支持驱动语义 UNKNOWN/fail closed；全局 `-config` fail-fast 可选（不替代 E2E guard 显式配置前置）。
2. **实施阶段需补齐但非额外架构决策**：Harness 脚本、runId+role/HOME/严格清理、Phase R/Phase I 能力门控与后置 CLOSED/UserInfo 完整性核验、Mode A 运行时守卫/watcher/路由适配、Mode B smoke、失败 artifacts 脱敏、CI 三 job。
3. **明确无保证/UNKNOWN 的边界（不得验收为 PASS）**：恶意同 UID/root 进程不在防御范围（§4.6）；宿主/隔离外 PID namespace、嵌套/隐藏 PID namespace、hidepid/无法完整枚举环境为 UNSUPPORTED/UNKNOWN，不宣称可见 PID 即系统全部持有者；Harness 被 SIGKILL/CI 强杀/取消、子进程脱离会话、机器崩溃无法保证自动清理；PGID/SIGKILL 场景依赖临时 VM/人工只读核验；清理失败/残留/服务端未确认停止为 CLEANUP_FAILED，不报告安全终止；OS/DB/socket 检查与请求发送间残余 TOCTOU、扫描非原子竞态、Vite watcher 延迟/事件丢失/不可检测的同 token 内部重启、已进入服务端写请求不可撤回、客户端停等≠服务端停止执行均标 UNKNOWN；macOS/Windows 与不支持 `file:` URI 无创建/openat2/稳定 dev+ino/FD 可见性基线均 UNKNOWN/fail closed；pidfd/wait fallback 仅阶段检查退出事件 UNKNOWN（AC-28 不得 PASS）。
4. **其他 UNKNOWN**：CDP 可见性/生命周期模拟方法可用性、Chrome CDP 多进程实际持有者架构（不满足允许规则则 UNSUPPORTED）、真实浏览器时序稳定性、Mode B 无 DEV 钩子适配、local-stub 实际行为、CI 实施后运行通过率、Vite cache 是否需隔离。

### 16.2 R2 独立审查问题闭环表（R2-01～R2-06）

| ID | 原审查问题摘要 | 修订位置 | 解决方式 | 仍未解决的前置条件/状态 |
|---|---|---|---|---|
| **R2-01** | 自报字段不足以证明实例/请求归属；缺六类威胁模型与恶意同 UID/root 边界；缺监听 socket↔PID 独立验证、平台/权限失败处理、检查竞态/PID 重用/重启处理；nonce 暴露/职责混淆；缺运行期身份守卫；Vite/Mode A 与 Mode B 等强验证 | 文档头修订记录；§0.1 第 3/8 项；§0.2；§2.1-§2.4；§3.2/§3.3；§4.1.2/§4.2；§4.3；**§4.6、§4.7、§4.8（新增）**；§5.1.1；§6.1/§6.2；§9 安全证明 3/7；§10.1/§10.2；§11；§12 Phase 0/1；§13 AC-03/AC-21/AC-27/AC-28/AC-29/AC-30 | 新增六类威胁模型与明确非目标/信任边界（不宣称抵御恶意同 UID/root）；定义 Linux `/proc/net/tcp`(`st=0A`,`local_address=0100007F:<port>`,inode) ↔ `/proc/<pid>/fd` `socket:[inode]` 独立验证，PID/starttime/cmdline/cwd/environ(runId+role) 校验，Go/Vite 分别验证，权限/工具/格式/多监听者一律 fail closed（不降级自报字段）；Mode A 验证 Vite socket+`VITE_API_TARGET`+经 Vite 代理 identity；Mode B 验证 Go socket+浏览器实际 origin；nonce 改为 Harness CSPRNG 每 run/每实例启动新生成、仅 config0600+内存+`X-E2E-Nonce` 请求头、响应不回显、非安全秘密；新增 Harness-only IdentityGuard（子进程退出事件+关键阶段 PID/starttime/role/socket/identity/origin 重验，无高频轮询），失败 fail closed 不重启/不换端口/不复用旧身份；平台 macOS/Windows 标 UNKNOWN/fail closed；残余 TOCTOU 明示 UNKNOWN | **`UNKNOWN（IMPLEMENTATION PREREQUISITE）`**：`server.host` + identity/能力探针 v2 + Harness `/proc` 验证/IdentityGuard/role 标记均未实现；Linux 平台基线已声明，macOS/Windows 适配 UNKNOWN；恶意同 UID/root 不在防御范围（需隔离环境而非本 Harness）；残余 TOCTOU 无法绝对消除（标 UNKNOWN） |
| **R2-02** | 初始化缺运行时能力门控（仅靠文档前置无法阻止不安全执行）；缺成功后关闭初始化入口；需完整原子临界区覆盖所有步骤与并发/重启/失败/超时验收；需运行时状态证明 | §0.1 第 4/6 项；§0.2；§2.2；§3.3（`e2e.init_guard`）；§4.3.1（initGuard*/initEndpointState/initStatePersisted 字段）；§4.3.2 R7；§4.8（guard 状态核验）；**§5.1.1（运行时能力门控）**；**§5.1.2（状态机+原子临界区+持久化）**；**§5.1.3（并发/失败验收）**；§5.1.4（Harness 单发/后置 CLOSED/INIT_CLOSED）；§9 安全证明 6；§10.1；§11；§12 Phase 0/1/2；§13 AC-06/AC-10/AC-21/AC-22 | 定义 identity 响应 `identityProtocolVersion:2`、`initGuardProtocolVersion:1`、`initGuardEnabled`（来自实际已初始化守卫而非配置）、`initEndpointState`、`initStatePersisted`（事务提交后 true）；Harness Phase I 前必须验证协议版本、守卫版本/启用、OPEN/persisted、DB 身份与路径、socket 归属与配置字节匹配，任一失败禁止 POST；状态机 `DISABLED→OPEN→INITIALIZING→CLOSED` 持久化临时 DB（重启保持 CLOSED；残留 INITIALIZING 启动 fail-closed 转 BROKEN（不自动 CLOSED））；Step A 锁+写事务持久化 INITIALIZING，Step B 单事务覆盖检查已有用户/查找初始管理员/检查组织/创建全新管理员（不激活已有用户）/创建初始组织/持久化 CLOSED（不依赖 MaxOpenConns(1)）；CLOSED 拒绝后续初始化/激活并失效凭证；身份状态运行时快照原子更新；Harness 成功后只读 identity 验证 CLOSED/persisted/身份/socket 未变，标记 INIT_CLOSED、清除 setupToken、永不再生效调用 set-password；超时/歧义不重试销毁 runRoot 换新实例；补齐 6 类并发/失败/重启/DB 失败/超时成功验收 | **`UNKNOWN（IMPLEMENTATION PREREQUISITE）`**：服务端初始化守卫/状态机/持久化/原子临界区/identity 能力字段当前源码全部不存在，必须在 Phase 0 实现并通过 §5.1.3 全项验收；状态持久化载体/事务改造需 Phase 0 设计评审；未完成前 Harness 必须拒绝初始化（AC-10/AC-21/AC-22 不得 PASS） |
| **R2-06** | 执行时序图 Mode A API 直连错误；runId/nonce 可见性声明矛盾；config.Load fail-fast 必选/可选口径矛盾；Phase R "完全只读"措辞需限定；架构图 `/` 与代理 identity 标签混淆；验收表现状口径/旧表述 | 文档头修订记录；§0.1 第 4 项；§3.3（可见性约定+必选/可选口径）；§4.3（Phase R 限定 HTTP 只读+临时 DB 启动写入说明）；§4.3.1（身份探针/不回显 nonce）；§4.4/§4.5；§9 安全证明；§10.1/§10.2（执行图 Mode A 经 Vite 代理分支+guard）；§10.3；§11；§13 AC-03/06/21/23/25/27-30；§14；§15；§16 | 修正执行时序图：Mode A 所有 `/api/*` 经 `C->>V->>B`，Mode B 才 `C->>B`；修正可见性：nonce 仅内存/config/请求头、不写 env/命令行/pids/日志/artifacts/浏览器/响应，runId 明示非秘密关联 ID 可出现在 env/pids/artifacts；统一 `config.Load` fail-fast 为可选加固，必选改为预检字段校验 + HOME + configSha；Phase R 明确仅 HTTP 探测只读（后端启动迁移/清理仅写临时 DB/static）；架构图拆清 Vite `GET /` 页面与经代理 identity（带请求头）；验收表“现状”不再混入设计修订状态；旧 `access.log`/setupToken 归属等仅在历史问题说明中出现 | **文档问题已修订（设计层面）；实现验证 UNKNOWN**：Mermaid 仅静态语法/围栏检查，未渲染器验证；文档与代码实现一致性需在 Phase 0/1 实际实现后验证；`frontend/dist`/`pet-test` runner/CI 等既有实施前置仍为 UNKNOWN |

### 16.3 R3 独立审查问题闭环表（R3-B01/R3-H01/R3-H02/R3-M/L）

| 问题 | 严重级别 | 修订位置 | 修复内容 | 状态 |
|---|---|---|---|---|
| **R3-B01** | BLOCKER | 文档头；§0.1 第 3/4/6 项；§0.2；§2.2；§4.3.1/§4.3.2；§4.8；§5.1.1-§5.1.4；§9 安全证明 6；§10.3；§11；§12 Phase 0/1/2；§13 AC-06/10/21/22/29；§16.1 | 删除“无状态→OPEN”；增加严格 fresh-DB 判定（仅可靠全新空库事务持久化 OPEN）；已有数据但状态缺失/未知/损坏/不一致/旧库缺状态启动 fail closed；CLOSED 持久化重启保持；残留 INITIALIZING/部分数据一律转 BROKEN fail closed（绝不转 CLOSED）；状态记录创建/读取/更新/校验时机与一致性约束；`/api/set-password` 全分支（含 `server.go:347-375` 空密码激活）统一门禁；OPEN 持久化与 `initStatePersisted` 语义；补充旧库兼容禁止自动开放初始化 | **R5 已修订（待第五轮独立审查）**；Phase 0 服务端实现/并发/损坏/旧库验收 `UNKNOWN（IMPLEMENTATION PREREQUISITE）` |
| **R3-H01** | HIGH | §0.1 第 3 项；§0.2；§2.2；§4.3.2 R2/R5/R7；§4.7.0-§4.7.3；§9 安全证明 3；§10.1/§10.2；§11；§12 Phase 1；§13 AC-03/27/30 | `/proc/net/tcp`+`tcp6` 唯一 LISTEN inode + 隔离环境可见 PID `/proc/<pid>/fd` 稳定双扫；Go/Vite/AI stub 恰好目标 PID、Chrome CDP 等于逐项验证 `cdpAllowedHolders`；fork/dup/FD 继承/共享/多监听者/不可读/枚举不完整/嵌套隐藏 namespace/外部隔离前提不足一律 fail closed/UNSUPPORTED；stat starttime 精确字段；`ss` 仅辅助；明确不防御恶意同 UID/root、不证明宿主/隔离外 namespace、残余 TOCTOU UNKNOWN | **R6 设计已修订（待第六轮独立复核）**；Harness 实现 `UNKNOWN` |
| **R3-H02** | HIGH | §0.1 第 3 项；§0.2；§2.2；§3.3；§4.3.2 R5/R7；§4.7.1/§4.7.3；§4.8；§5.1.1-§5.1.4；§9 安全证明 7；§10.1-§10.3；§11；§12 Phase 0/1/2；§13 AC-28/30；§16.1 | Vite 配置/代理摘要事件监控 + 同 PID 内部 server 重启/监听 inode 变化/代理目标变化检测；guard 关键阶段/写前后核验全持有者/namespace/config 摘要/identity/origin；明确所有者退出 watcher 与 fallback/UNKNOWN（AC-28 不得 PASS）；abort 后关闭活跃 HTTP 连接/CDP WebSocket/中断等待/必要时终止 Chrome 进程组、拒绝未发写请求、中止后续测试并销毁 runRoot；已入服务端在途请求不可撤回列残余 UNKNOWN | **设计已修复（待复核）**；Harness 实现 `UNKNOWN` |
| **R3-M01** | MEDIUM | §4.7.1 L 第 3 条；§0.1/§4.3.2 | 修正 `/proc/<pid>/stat` starttime 为整体第 22 字段/comm 后 index 19，并增加字段/格式校验 | 已修复（设计） |
| **R3-M02** | MEDIUM | §4.7.1/§4.8 | 增加 `vite.config.ts` 及被引用代理配置摘要记录/监控、同 PID 内部重启/代理变化检测与 fail closed | 已修复（设计）；实现 UNKNOWN |
| **R3-M03** | LOW | §4.7.1/§4.7.2 | 明确 network/PID namespace 标识比对（`/proc/self/ns/net` 与 `/proc/<pid>/ns/net`）与不可确认 fail closed | 已修复（设计） |
| **R3-M04** | MEDIUM | §5.1.2/§5.1.3；§0.1 第 6 项 | 明确 SQLite `BEGIN IMMEDIATE` + 条件状态转换（WHERE state + RowsAffected）+ 事务感知 DB 方法覆盖 Step A/B，不把 MaxOpenConns(1) 当事务/跨进程锁；增加跨进程/连接并发验收 | 已修复（设计）；实现/验收 UNKNOWN |
| **R3-M05** | MEDIUM | §5.1.2；§10.3 | 新增状态记录创建/读取/更新/校验时机；OPEN 必须持久化后才可报告 `initStatePersisted=true`；INITIALIZING 恢复条件更新/幂等/异常 fail closed 明确化 | 已修复（设计） |
| **R3-M06** | LOW/MEDIUM | §5.1.2；§5.1.3；§5.1.4 | `/api/set-password` 全分支（含空密码激活 `server.go:347-375`）在 handler 前统一门禁；非 OPEN 一律拒绝无 DB/token 副作用 | 已修复（设计）；服务端实现 UNKNOWN |
| **R3-M07** | MEDIUM | §4.8；AC-28/§0.1/§9 安全证明 7 | 明确单一 watcher/wait 所有权与 pidfd/wait/SIGCHLD/fallback 边界；fallback 阶段检查标 UNKNOWN、AC-28 不得 PASS；删除“阻塞退出事件必 PASS”矛盾 | 已修复（设计）；实现 UNKNOWN |
| **R3-M08** | MEDIUM | §4.3.1/§4.3.2 R5/§5.1.1/§13 AC-21 | 删除未定义 `capabilities/initState` 别名，统一 identity JSON 精确字段（`initGuardProtocolVersion/initGuardEnabled/initEndpointState/initStatePersisted`） | 已修复（设计） |
| **R3-M09** | LOW/MEDIUM | §10.3 | 增加初始化状态机 `stateDiagram-v2` 与事务/失败路径 `flowchart`，覆盖 fresh/缺失/损坏/INITIALIZING 恢复/Step A/B/失败回滚 | 已修复（设计）；渲染验证 UNKNOWN |
| **R3-M10** | LOW | §13.2 | AC-01～AC-30 按编号重排，无重复/缺失 | 已修复（设计） |
| **R3-M11** | LOW | §14 | 按 R6 实际工作区更新未跟踪清单（9 个，不含已不存在的 `1.md`，含 R1～R5 报告；仅设计文档被修改） | 已修复（设计，R6 更新） |
| **R3-M12** | LOW | §4.3.2 R2/R5；§4.7.1；§13 | R2/R5/AC-03/AC-27 明确 `/proc/net/tcp6`、其他 IPv6 监听者、全持有者检查 fail closed | 已修复（设计） |
| **R3-L01** | LOW | §3.3；§4.7.3；§4.8；§13 AC-29 | 限定“旧 nonce 立即失效”为 Harness 控制重启/重试；外部旧 config 重启由 IdentityGuard 检测/中止，残余窗口标 UNKNOWN | 已修复（设计/边界说明） |

---

### 16.4 R4 独立审查问题闭环表（R5 修订；R6 复核见 §16.5）

| 问题 | 原级别 | 修订位置 | 修订内容 | 状态 |
|---|---|---|---|---|
| **R4-B01** | BLOCKER | §0.1 第 4/6/10 项；§3.1/§3.3；§4.3.1/§4.3.2；§4.7；§4.8；§5.1.1-§5.1.4；§9/§10/§11/§12；§13 AC-01/03/10/21/22/25/27/30 | R5 历史基线；R6 已按 §16.5 修订：Harness dirfd 创建 DB/data dir+身份、`file:` URI/只读预检/pinned 唯一连接/无 watchdog/边车锁/WAL+SHM/S0-S8 启动顺序；实现 `UNKNOWN（IMPLEMENTATION PREREQUISITE）` | R5 历史已修订；R6 复核见 §16.5；实现 UNKNOWN |
| **R4-H01** | HIGH | §4.7.0/§4.7.1-§4.7.3；§4.8；§9 3；§10；§11；§12；§13 AC-03/27 | 承认仅可见 PID namespace 不能证明系统全部；强制独立临时 VM/容器、PID/user/net namespace 明确、`/proc` 无 hidepid/完整 FD 可读，否则 UNSUPPORTED/fail closed；稳定双扫固定 PID 集合/starttime/持有者/FD 集合，ENOENT/新 PID/集合变化 fail closed 或有界重扫；不宣称绝对覆盖不可见 namespace/恶意同 UID-root；残余 TOCTOU 标 UNKNOWN；Go/Vite/AI stub/Chrome CDP 分别验证 | 设计已修订；实现/隔离环境 `UNKNOWN` |
| **R4-H02** | HIGH | §0.1 第 6 项；§4.3.1；§4.8；§5.1.1/§5.1.2/§5.1.3；§9 6；§10.1/§10.3；§11；§12；§13 AC-10/22 | 引入持久化 `BROKEN` 终止失败态；删除 `INITIALIZING→CLOSED` 自动恢复；INITIALIZING（无论是否有管理员/组织）重启一律 `BROKEN` + fail closed（无 HTTP/identity/初始化）；CLOSED 仅在管理员/初始组织/状态/身份完整校验通过后提供；部分数据/CLOSED 不完整/状态损坏 fail closed；BROKEN 不可自动恢复/复用；Harness 销毁失败 runRoot；同步状态图/流程图/AC | 设计已修订；实现/恢复测试 `UNKNOWN` |
| **R4-H03** | HIGH | §0.1 第 6 项；§5.1.2.3；§5.1.3；§9 6；§12；§13 AC-10/22 | 定义 DBTX/Querier 事务感知 API（FindUserByEmailTx/HasAnyUserTx/EnsureOrgTx/FindOrgIDTx/CreateUserTx/EnsureUserOrgTx/InitDataCountsTx/ValidateClosedInitTx/CountBusinessRowsTx）；禁止 d.conn/内部 commit/Step B 调用 upsert/激活路径；唯一事务所有者持有 `*sql.Tx`/BEGIN IMMEDIATE/Commit/Rollback；明确 `_txlock=immediate` 或显式 BEGIN IMMEDIATE 的驱动验证；给出 Step A/Step B 伪代码、RowsAffected/CAS、SQLITE_BUSY/lock/连接池死锁规则、提交结果未知 OUTCOME_UNKNOWN | 设计已修订；服务端实现/驱动验证 `UNKNOWN` |
| **R4-H04** | HIGH | §0.1 第 3 项；§4.1.2；§4.3.2 R5；§4.7.1；§4.8.1；§6.1；§9 7；§10；§11；§12；§13 AC-23/28/30 | 定义 Vite 配置依赖清单（主 config/递归本地 import/代理配置/`.env`+mode env/受影响环境变量/插件）、冻结配置文件哈希绑定及实际加载字节；代理守卫插件只允许 `/api`→本次 Go、实例 token/响应头、`/vite-identity`；全部 `/api/*` 路由无副作用探针经 Vite vs 直连 Go/代理 identity 一致；父目录 watcher 覆盖原子替换/重命名/删除/重建/重 arm、健康/队列溢出/失效；watcher 不可靠终止当前测试/UNSUPPORTED；不假设内部重启改 PID/inode，明确 token/摘要能/不能证明什么，残余 UNKNOWN | 设计已修订；Harness 实现 `UNKNOWN` |
| **R4-H05** | HIGH | §0.1 第 11 项；§4.8.2；§5.1.3/§5.1.4；§9 7；§10.1/§10.2/§10.4/§10.5；§11；§12；§13 AC-10/28/30 | 统一取消状态机 `RUNNING→ABORT_REQUESTED→ABORTED→CLEANUP→DESTROYED` 不可逆；所有写请求/异步任务/回调/重试/延迟步骤检查 epoch；阻塞 HTTP 明确 timeout+`shutdown(SHUT_RDWR)`+close/可取消 transport；CDP 断开不等于页面停止，必须确认或强制终止严格归属 Chrome 进程组；已发未回请求标 `OUTCOME_UNKNOWN`，禁止重试初始化/继续测试/复用 DB/runRoot；清理仅验证本轮 runId/role/PID/starttime 的进程；写明客户端停等≠服务端停止执行/不可撤回在途写为残余 UNKNOWN | 设计已修订；Harness 实现/故障注入 `UNKNOWN` |
| R4-M01 | MEDIUM | §5.1.2.2 | 固定 `e2e_init_state` schema/单行 CHECK/状态枚举含 BROKEN/版本/fresh_bootstrap=1/db_dev/db_ino；表缺失、重复/额外行、未知值/版本、损坏、读取失败 fail closed；明确业务表清单校验（迁移测试维护）；fresh_bootstrap 仅受控 bootstrap 写入并与 dev/ino 同事务绑定 | 设计已修订；实现测试 UNKNOWN |
| R4-M02 | MEDIUM | §5.1.2.2/3；§4.8；§9 6；§13 AC-10/22 | 删除“激活管理员/可激活状态”措辞；OPEN 初始化只创建全新管理员/初始组织；禁止 UpsertUserWithEmail 激活/更新已有用户；已有空密码用户/已有用户请求在 OPEN/非 OPEN 均拒绝 | 设计已修订；服务端实现 UNKNOWN |
| R4-M03 | MEDIUM | §5.1.2.1/§5.1.2.3/§5.1.2.6 | R5 历史记录；R6 已按 §16.5 拆分为 S0-S8 启动顺序，旧库/状态缺失/损坏/迁移版本不符只读 fail closed、仅 fresh 单事务 migration/bootstrap、仅有效 CLOSED 执行 markInterruptedRuns、全部 fail-closed 早于 secret/业务恢复/listener | R6 已修订；实现 UNKNOWN |
| R4-M04 | MEDIUM | §5.1.2.3；§5.1.3；§4.8.2 | Commit 错误/超时/连接中断按 OUTCOME_UNKNOWN 处理，不假定提交/回滚、不成功继续；runtime BROKEN/关闭正常服务；Harness 销毁 runRoot；独立启动按持久化实际状态（INITIALIZING/部分→BROKEN/fail closed；CLOSED 仅完整才正常）；禁止同 runRoot 重试 | 设计已修订；实现/测试 UNKNOWN |
| R4-M05 | MEDIUM | §4.7.0/§4.7.1/§4.7.3；§9 3；§11；§13 AC-27 | 明确比较 `/proc/self/ns/net`+`/proc/<pid>/ns/net`、`ns/pid`/NSpid/user namespace；PIN/starttime/exec/PID 消失（ENOENT）/zombie/空 fd/链接不可解析规则；稳定双扫有界重扫或 fail closed | 设计已修订；实现 UNKNOWN |
| R4-M06 | MEDIUM | §3.3；§4.3.1；§4.3.2 R1/R3；§5.1.2.1；§5.1.4；§9 1；§13 AC-01/21/25 | config 由 Harness 生成后一次读取原始字节，Go/服务端同一字节完成 SHA-256 与 `config.Load` 解析（或解析前后重读一致）；E2E guard 禁 DefaultConfig 回退/相对路径/未验证路径；替换/不一致启动 fail closed；`dbPathHash` 规范路径；`expected_db_dev/ino` 与实际 fd 绑定 | 设计已修订；实现 UNKNOWN |
| R4-M07 | MEDIUM | §4.8/§4.8.1；§13 AC-28/27/30；§10.5 | watcher 不可靠/不可检测 fallback 只能 UNKNOWN 且不得 PASS（Mode A preflight fail closed/运行期取消）；AC-28 分完整 watcher PASS 与 fallback UNKNOWN；补齐路径/DB 身份/隔离扫描/watcher 原子替换失效/同 PID inode 不变/HTTP-CDP 取消/异步回调/OUTCOME_UNKNOWN 测试 | 设计已修订；测试实施 UNKNOWN |
| R4-L01 | LOW | §4.1.2；§4.7.1/§4.7.2；§4.8；§6.2；§9 3/7；§13 AC-03/27/30 | 将 AI stub 监听端口与 Chrome CDP `--remote-debugging-port` 纳入隔离环境 socket 全持有者验证（分别目标 PID；CDP 多进程需显式验证允许关系，否则 fail closed/UNSUPPORTED）；启动/阶段/connect 前后校验归属 | 设计已修订；实现 UNKNOWN |

---

### 16.5 R5 独立审查问题闭环表（R6 修订）

| 问题 | 原级别 | 修订位置 | 修订内容 | 状态 |
|---|---|---|---|---|
| **R5-H01** | HIGH | 文档头；§0.1；§3.1/§3.3；§4.3；§5.1.1/§5.1.2.1/5.1.2.3/5.1.2.6；§9 1/6；§10.1/§10.6；§11；§12；§13 AC-01/10/22/25 | 按 `mattn/go-sqlite3 v1.14.53` 源码明确普通 DSN 剥离参数/始终 CREATE、`_journal_mode=WAL` 在 Open 中执行等事实；禁止旧 `db.Open`/普通 DSN/`_journal_mode`；改用 `file:` URI `mode=rw&_query_only=1&_txlock=immediate` + pinned 唯一 `*sql.Conn`；只读预检零写入/驱动语义缺失路径无创建实测，不满足 UNSUPPORTED；身份/分类授权后才启用 WAL 并绑定 WAL/SHM | **设计已修订**；Phase 0 实现/驱动实测 `UNKNOWN（IMPLEMENTATION PREREQUISITE）` |
| **R5-H02** | HIGH | §0.1；§3.1；§4.3.1/4.3.2；§4.8 guard；§5.1.1/5.1.2.1/5.1.2.3；§9 1/6；§10.1/10.2；§11；§13 AC-01/03/10/22/28 | 取消 DB watchdog fd，关闭探测 fd；仅 Go 创建独立边车锁 `e2e-open.lock`（inode != DB，不参与 DB 证明）；pinned 单连接 + 开库前后 `/proc/self/fd` 差集 main fd 恰好 1 + `PRAGMA database_list`/dev+ino/规范路径；Harness `/proc/<goPid>/fd` 精确集合/WAL+SHM/白名单审计（禁止“至少一个 fd”）；连接关闭/额外连接/重连 fail closed | **设计已修订**；Harness/服务端实现 `UNKNOWN` |
| **R5-H03** | HIGH | §0.1；§4.3；§5.1.2.4/5.1.2.6/5.1.3；§9 6；§10.1/10.3/10.6；§11；§12；§13 AC-06/10/22 | 拆分 `db.Open` 为 `OpenVerified`/只读预检/只读分类/`BootstrapFresh`/`ValidateExisting`/`RegisterService`/`RunStartupRecovery`；S0-S8 顺序；仅 fresh 单事务 migration/bootstrap；旧库/状态缺失/损坏/迁移版本不符/部分 migration/BROKEN 只读 fail closed 不迁移不写业务；`markInterruptedRuns` 仅有效 CLOSED 且在所有 fail-closed 之后、listener 之前；新增 §10.6 启动阶段失败路径图 | **设计已修订**；实现/测试 `UNKNOWN` |
| **R5-M01** | MEDIUM | §3.1/§3.3；§5.1.2.2；§5.1.3；§9 1；§13 AC-01/25 | Harness dirfd/openat 创建 data/test.db 记录 DB+data dir dev/ino；Go `openat2`/逐级 dirfd 不跟随 symlink 校验父目录/文件身份并关闭探测 fd；config 增加 expected_db_dir_dev/ino；残余同 UID/TOCTOU 明示 UNKNOWN | 设计已修订；实现 UNKNOWN |
| **R5-M02** | MEDIUM | §3.1；§5.1.2.3/5.1.2.6；§5.1.3；§9 1/6；§13 AC-01/03/10/22 | WAL/SHM 授权后创建；umask 0077/0600、nlink=1、UID、同 data 目录、dev+ino、main+WAL+SHM fd 精确记录/双重校验；预存在/缺失/替换/额外/运行期变化 fail closed；合法 checkpoint 导致身份变化无法稳定则 UNSUPPORTED；清理随 runRoot 销毁 | 设计已修订；实现/驱动行为测试 UNKNOWN |
| **R5-M03** | MEDIUM | §5.1.2.4/5.1.2.5；§4.8 guard；§5.1.4；§10.1/10.3；§13 AC-10/21/22 | 状态表新增 initial_org_id/initial_admin_user_id 及 CHECK；`ValidateClosedInitTx` 精确 SQL 不变量（admin/platform admin/password 非空/初始 org/active owner-or-admin/初始 ID/schema 版本/DB 身份）；`GetClosedInitSummaryTx` 只读脱敏；Harness 后置用真实 `/api/userinfo` 验证管理员/组织，不读 DB/不依赖 identity 不存在字段 | 设计已修订；实现 UNKNOWN |
| **R5-M04** | MEDIUM | §5.1.2.5/5.1.2.6；§5.1.3；§13 AC-22 | DBTX 声明补齐 `EmailTakenTx`/`FindUserIDByNameTx`/`EnsureUserOrgTx`/`SeedUserOrgFeaturesTx`/`GetClosedInitSummaryTx`；统一 pinned `*sql.Conn.BeginTx` 为唯一事务 API（删除手工 *sql.Conn 双路径）；Step B 写 initial IDs；无 d.conn/内部 commit/旧函数/第二连接 | 设计已修订；实现 UNKNOWN |
| **R5-M05** | MEDIUM | §4.7.0/4.7.1/4.7.2；§9 3/6；§11；§13 AC-27/03 | 明确 Harness 必须位于隔离环境最外层 PID namespace/同 net ns、/proc 无 hidepid、候选完整可见，VM/runner 外部隔离前提无法证明则 UNSUPPORTED；Chrome CDP 明确 `cdpAllowedHolders` 逐项验证（Chrome 树/PPID/UID/ns/exe/helper cmdline/runId+role/cwd/non-zombie），不满足 UNSUPPORTED，不假设单 PID | 设计已修订；环境/实现 UNKNOWN |
| **R5-M06** | MEDIUM | §0.1；§4.3.2 R5/R7；§4.8.1；§6.1；§9 3/7；§10.1/10.2；§11；§12；§13 AC-03/23/28/30 | 完整依赖清单（含冻结配置/guard 文件/静态依赖/插件/.env/环境）；动态 import/未知运行时读取/无法证明插件副作用 → Mode A UNSUPPORTED/fail closed；新增 Node 运行时守卫 preload 契约（阻止/记录配置/代理/懒读取漂移，不可用 UNSUPPORTED）；`/vite-identity` 明确仅 nonce 存在性/格式校验并调整要求；权威 `/api/__e2e/routes` + 无副作用 route-probe（禁止 OPTIONS 204 冒充）；父目录 watcher 覆盖清单+冻结文件/原子替换/删除重建/溢出/失效 + 独立低频率心跳/处理截止看门狗；无 fallback PASS | 设计已修订；实现 UNKNOWN |
| **R5-M07** | MEDIUM | §0.1；§4.2；§4.4；§4.8.2；§7.2/7.3；§9 4/7；§10.4/10.5；§11；§13 AC-04/07/09/24/26/28 | 清理改为逐 PID/逐成员验证（Chrome 树/helper、runId/role/PID/starttime/exe/cmdline/UID/ns），优先 pidfd；不凭 leader killpg；未验证/残留不 kill；新增终止态 `CLEANUP_FAILED`：保留 runRoot/现场、不报告安全终止、保留 OUTCOME_UNKNOWN 未终止说明；仅清理 CLEAN 进 DESTROYED 删除 runRoot | 设计已修订；实现/测试 UNKNOWN |
| **R5-M08** | MEDIUM | §0.1；§5.1.2.2/5.1.2.4；§13 AC-25/28；§9/§10/§12 | 删除 §0.1 watcher fallback 措辞，统一可靠 watcher/无 fallback PASS；删除“大小 0”通用要求，改为 fresh 候选 size=0、既有合法 OPEN/CLOSED 允许非零但只读分类/状态/schema 校验；同步 AC 与图 | 设计已修订 |
| **R5-L01** | LOW | §4.8 | `§4.8.3` 悬空引用改为 `§4.8.2` | 已修复 |
| **R5-L02** | LOW | §14；§16.3 R3-M11 | 更新实际工作区为 9 个未跟踪文件（不含已不存在的 `1.md`，含 R5 报告）；历史 R3-M11 表同步纠正 | 已修复（设计） |
| **R5-L03** | LOW | §4.3；§4.3.1/AC-21；§13；§16.4/16.5 | 修正 `不宣称 nonce` 笔误、`UNKNOWN TOCTOU` 重复；AC-21 明确启用态仅 OPEN/INITIALIZING/CLOSED（DISABLED 不注册端点）；§16.4 标注 R6 复核见 §16.5 | 已修复（设计） |

---

### 16.6 R6 独立审查问题闭环表（R7 修订）

| 问题 | 原级别 | R7 修订位置 | 修订内容 | 状态 |
|---|---|---|---|---|
| **R6-H01** | HIGH | 文档头；§0.1 第 4/6 项；§5.1.2.1 L660-669；§5.1.2.6；§10.1；§10.6；§13 AC-22 | `singleOpenConnector` 全进程只允许一次 `SQLiteDriver.Open`、`MaxOpenConns(1)/MaxIdleConns(1)/ConnMaxLifetime(0)/ConnMaxIdleTime(0)`；S2-S5 启动期 pinned `*sql.Conn`；S5 后 `conn.Close()` 归还单开池，S6/S7/运行期 181 个 DB 方法沿用 `DB.conn`/同一个物理连接（不永久占满、不重写 DBTX）；新增 §5.1.2.7 和 §5.1.3 验收 11 | **设计已修订**；实现/驱动实测 `UNKNOWN` |
| **R6-H02** | HIGH | §5.1.2.4 状态表 schema/校验分两段；§5.1.2.6；§5.1.2.7；§10.3/10.6；§13 AC-22 | 明确 fresh bootstrap 不使用 golang-migrate driver，改 `BootstrapFresh` 直接在同一 `BEGIN IMMEDIATE` 事务执行 31 个 embed SQL；新增 `schema_sha256(version,sha256)` 表/字段（不声称 golang-migrate 原生 checksum）；明列 roles 3 行种子与 FTS shadow/白名单；Step B 先 `ValidateClosedInitDataTx(tx)`（允许 INITIALIZING），UPDATE CLOSED 后再 `ValidateClosedInitTx(tx)`；新增 31 migration 单事务可用性 Phase 0 测试 | **设计已修订**；phase0 实测 `UNKNOWN` |
| **R6-H03** | HIGH | §4.8.1 运行时守卫；§6.1；§13 AC-23/28/30 | 定义 Vite 5.4.21/esbuild 0.21.5 必需子进程与 Worker 允许清单、逐项身份验证（realpath/PPID/runId/role/UID/cwd/argv/workerData）；Worker 继承 guard sentinel + fs/import 收窄；其余 spawn/exec/Worker 即 abort；无法证明 Worker 覆盖则 Mode A UNSUPPORTED；§5.1.3 新增验收 13 | **设计已修订**；实现/Worker 实测 `UNKNOWN` |
| **R6-M01** | MEDIUM | §5.1.2.3 预检分类；§5.1.2.6 S2；§5.1.3 验收 4；§10.1/10.6 | S2 改为 fresh 候选无 WAL/SHM；既有 DB 允许已存在 WAL/SHM 并只读记录 `(dev,ino,nlink,UID,mode)` 后 S3 分类核对；明确 `query_only` 仅 SQL 级、VFS `O_RDWR|O_CREAT` shm 路径需 readonly_shm/VFS 或 UNSUPPORTED | **设计已修订** |
| **R6-M02** | MEDIUM | §5.1.2.1 L664 直接归属；§5.1.3 验收 3 | 增加 `sql.Conn.Raw`→`*sqlite3.SQLiteConn.GetFilename("main")` + 受控 VFS `(sqlite3*,fd,dev,ino,path)` 实测；仅有 `/proc` 差集判 PARTIAL，不得声称已证明唯一连接 | **设计已修订**；实现 `UNKNOWN` |
| **R6-M03** | MEDIUM | §5.1.2.4 状态表 schema；§10.3/10.6 | 修正 CHECK 为允许 BROKEN 并与 CLOSED 初始 ID 双条件；CLOSED/INITIALIZING→BROKEN UPDATE 同时置 `initial_org_id=NULL,initial_admin_user_id=NULL`；`SELECT COUNT(*) FROM e2e_init_state` 合法化 | **设计已修订** |
| **R6-M04** | MEDIUM | §5.1.2.5；§4.8；§5.1.3 验收 14 | 运行期 `PATCH/DELETE /api/admin/users/{id}` 等改初始 admin/org/member 后执行 `ValidateClosedInitTx`；失败立即关闭 HTTP/identity 并记 `closed_invariant_violated`；不再仅启动时检查 | **设计已修订**；实现 `UNKNOWN` |
| **R6-M05** | MEDIUM | §5.1.2.6 S6/S7；§10.6；§5.1.3 验收 11 | 拆分 `NewAssembleOnly` 与 `RunStartupRecovery(ctx,q,state)`；normalizeLegacyTargets/purgeAuditLogs/purgeProcessData/MCP/code/schedule/email 只在 S7 或非 guard 路径；S6 只 LoadOrCreateSecret/static/NewAssembleOnly；AST/grep 断言 server.New 不在 guard 路径 | **设计已修订**；实现 `UNKNOWN` |
| **R6-M06** | MEDIUM | §4.8.1 route-probe；§5.1.3 验收 15 | 定义 routeID=规范化排序 `(method,pathPattern,routeName/MainHandlerName)` SHA-256 前16；routeSetHash=GetRoutesReadOnly 的 /api 在线路由排序序列化 SHA-256；route-probe 用 `ctx.Application().GetRoutesReadOnly()` 静态匹配，concrete path 规则/测试向量固定；`RouteExists` 只 bool 不足 | **设计已修订**；实现 `UNKNOWN` |
| **R6-L01** | LOW | §0.1 L37 | `initEndpointState` 统一为启用态仅 `OPEN|INITIALIZING|CLOSED`；DISABLED 不注册端点；BROKEN 不提供 HTTP/identity | 已修复 |
| **R6-L02** | LOW | §10.6 | `INITIALIZING/CLOSED 不完整` 分支从 S3 直接到 BRK（不再挂在 EXIST 后）；BRK UPDATE 增 initial IDs=NULL | 已修复 |
| **R6-L03** | LOW | 文档头日期；§14；全文 | 日期改 2026-12-18（初稿 2026-12-17）；§14 更新为 10 个未跟踪文件/R7 行数；R6 元数据保留历史 | 已修复 |

---

### 16.7 R7 独立审查问题闭环表（R8 修订）

| 问题 | 原级别 | R8 修订位置 | 修订内容 | 状态 |
|---|---|---|---|---|
| **R7-H01** | HIGH | §5.1.2.1 L666-670；§5.1.2.6 S4/S5.5；§5.1.2.8；§5.1.3 16；§10.1/10.6 | 明确 `_query_only=1` 是连接级状态，S4 所有写分支先 `PRAGMA query_only=0` 读回 0，S5.5 读回 0 后归还单开池；S6 `LoadOrCreateSecret`/S7 UPDATE 成功与 `SQLITE_READONLY` 反例纳入验收 | **设计已修订**；实现 UNKNOWN |
| **R7-H02** | HIGH | §5.1.2.1 L666-670；§5.1.2.6；§5.1.2.8；§5.1.3 16-17；§10.1/10.6 | FRESH 在 `BEGIN IMMEDIATE` 前 `PRAGMA foreign_keys=OFF` 读回 0、提交后 `PRAGMA foreign_keys=ON` 读回 1；既有路径 S5.5 事务外恢复 FK=1；`PRAGMA foreign_key_check` 与 FK 级联反例、`ValidateClosedInitTx` 连接条件 | **设计已修订**；实现 UNKNOWN |
| **R7-M01** | MEDIUM | §5.1.2.4 状态表 schema；§5.1.2.8；§5.1.3 18 | `schema_sha256` 加入元数据白名单并固定独立表 DDL/SHA 算法；`BootstrapFresh` 不重复写 roles，000001 自带 3 行；`CountBusinessRowsTx` 按白名单/种子规则跳过 | **设计已修订**；实现 UNKNOWN |
| **R7-M02** | MEDIUM | §1 现状；§5.1.2.1 L680；§5.1.2.6 S6/S7/启动副作用；§5.1.2.8；§5.1.3 19-20 | `sqlitevec.Auto()` 首个 Open 前一次调用并检查返回值；`-tags sqlite_fts5`/`vec0` 前置；`EnsureVecIndex`/`EnsureFTS` 移入仅 CLOSED 后 `RunStartupRecovery`；`main.go` guard 分支禁 `db.Open` | **设计已修订**；实现 UNKNOWN |
| **R7-M03** | MEDIUM | §5.1.2.8；§5.1.3 16-20；§10.1/10.6；§16.1 | 新增 PRAGMA 读回、`SQLITE_READONLY`、FK 级联、`schema_sha256`、`sqlitevec.Auto`、RAG 零调用、`main.go` guard 分支等 5 项验收并同步图 | **设计已修订**；实现 UNKNOWN |
| **R7-L01** | LOW | 文档头；§14；§16.7 | 更新 R8 修订记录、工作区 11 个未跟踪文件、当前行数/字节/哈希由交付复核 | **设计已修订**；最终哈希见交付报告 |
| **R7-L02** | LOW | §10.1/10.3/10.6 图语义说明与节点 | S4 PRAGMA 读回、提交后 FK 恢复、S5.5 连接状态复位、S6 RAG 禁止、S7 仅 CLOSED 恢复同步到 Mermaid | **设计已修订**；渲染器验证 UNKNOWN |

---

### 16.8 R8 独立审查问题闭环表（R9 修订）

| 问题 | 原级别 | R9 修订位置 | 修订内容 | 状态 |
|---|---|---|---|---|
| **R8-L01** | LOW | 文档头；§5.1.2.4；§5.1.2.8/§5.1.2.8.1；§5.1.3 12/18；§16.1 | 固定 `schema_sha256` 输入（31 个 embed `*.up.sql` 的 basename 字典序与字节数）、无分隔符/无额外换行/原样注释与末尾换行、总字节 28687、期望 hex 摘要及清单 hash/hex 文本 hash/分隔符/换序等反例，并把规范引用统一到 BootstrapFresh/校验/验收 | **设计已修订**；Phase 0 实现测试 UNKNOWN |
| **R8-L02** | LOW | 文档头；§14；§16.8 | §14 固化 R8 交付实测 1560 行/363817 字节/SHA-256 `1e69…`、R9 开始时 12 个未跟踪文件与 0 个 tracked 修改；R9 最终自引用哈希仍由交付复核且不内嵌 | **设计已修订**；R9 最终值见交付报告 |

---

（第九轮设计修订完成，等待第九轮独立审查；本次仅修改本设计文档，不实施 Harness，不开始 10.1A-3。）
