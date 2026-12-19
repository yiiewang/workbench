# 阶段 10.1A-2：E2E Harness 设计第四轮独立审查报告（R4）

> 审查日期：2026-12-17。
> 项目路径：`/data/workspace/tmp/workbench`。
> 审查对象：`frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_DESIGN.md`（当前 1195 行，SHA-256 `a5140ba9762ab183a330e2551c51b0e04690bb23815df4d2c56f6dbcf07cff81`）。
> 参考历史报告：`STAGE10_1A_2_E2E_HARNESS_REVIEW.md`、`STAGE10_1A_2_E2E_HARNESS_REVIEW_R2.md`、`STAGE10_1A_2_E2E_HARNESS_REVIEW_R3.md`。
> 审查方式：只读核对设计、历史报告与关键源码；仅新增本 R4 报告。未修改设计文档、R1/R2/R3 报告、源码、测试、配置、依赖或 CI；未新增 Harness 脚本/测试；未启动/停止服务；未访问/修改数据库；未安装依赖；未执行 Git add/commit/push；未部署；未开始 Stage 10.1A-3。
> 判定规则：`PASS` = 设计逻辑完整且证据充分；`FAIL` = 存在 BLOCKER/HIGH 设计缺口或关键结论与源码/自身约束矛盾；`UNKNOWN` = 当前源码未实现/无法验证，不将设计目标当作已实现。当前设计中的服务端初始化守卫、identity、Harness socket 验证/IdentityGuard 全部仍为 `UNKNOWN（IMPLEMENTATION PREREQUISITE）`。

---

## 0. 总体结论

**总体结论：FAIL（存在 1 项 BLOCKER、5 项 HIGH；不满足进入下一阶段的条件，不建议进入 Stage 10.1A-3）。**

| 领域 | 结论 | 核心依据 |
|---|---|---|
| **R4-01 Fresh DB 判定与初始化状态可信性** | **FAIL** | Fresh-DB 判定只依赖预打开路径存在性/零字节检查，缺少 canonical/fd 级路径与文件身份绑定、symlink/硬链接/父目录替换防护、预检查与 SQLite open 的 TOCTOU 处理；启动接入顺序未定义；INITIALIZING 恢复为 CLOSED 与 CLOSED“至少已有初始管理员/组织”不变量直接矛盾；状态表/重复行/fresh_bootstrap 约束不完整（R4-B01、R4-H02、R4-M01/M02/M03）。 |
| **R4-02 Step A/B 事务、CAS 与跨进程并发** | **FAIL** | 设计文本提出 `BEGIN IMMEDIATE`、CAS 与事务感知方法，但当前 DB 层没有事务感知 `EnsureOrg`/`UpsertUserWithEmail`/`CreateUser`；DSN 未配置 immediate 锁语义，设计未定义可验证的事务接口/连接归属、commit 结果未知处理；当前源码不能证明 Step B 同一事务（R4-H03、R4-M04）。 |
| **R4-03 Linux socket 全持有者验证** | **FAIL** | 已加入全 PID FD 扫描与 fail closed，但“当前 PID namespace 全部可见 PID”并不能证明系统全部持有者（其他 PID namespace、hidepid/不可见进程）；逐 PID 扫描非原子，存在 fork/exec/dup/close/进程消失竞态；PID namespace 精确比对方法未定义（R4-H01、R4-M05）。 |
| **R4-04 IdentityGuard、Vite 同 PID 变化与请求取消** | **FAIL** | Vite 配置摘要与 watcher 未覆盖原子替换/重命名/删除重建、watcher 运行期失效/事件丢失、全部配置依赖；同 PID 内部重启不保证监听 inode 变化，缺少独立实例信号；关闭 HTTP socket/CDP WebSocket 不保证中断阻塞请求/停止页面异步请求，异步回调/重试缺少取消纪元（R4-H04、R4-H05）。 |
| **R4-05 nonce、identity、资源隔离、Mode A/B 与 CI** | **PASS（设计保持；实现 UNKNOWN）** | nonce/runId/identity 字段与可见性总体一致；resource/Mode A/B/AI/CI 设计保留；`configSha256` 与有效配置读取时点存在低/中风险缺口（R4-M06、R4-L01）；不否定 R2-03/04/05 原设计 PASS。 |
| **R4-06 文档一致性与验收矩阵** | **FAIL** | R3-B01/H01/H02 未真正关闭；AC-01～AC-30 完整且编号顺序正确，但 AC-03/10/22/27/28/30 缺少本报告新发现的路径/重复状态/scan race/watcher 替换与失效/取消测试；AC-28 fallback 口径与目标 PASS 写法冲突；Mermaid 静态结构闭合但渲染 UNKNOWN，且状态图继承 CLOSED 恢复矛盾；R3-M02/M03/M04/M05/M07/M09 仅部分修复。 |

**R3 问题是否真正关闭**：

| 问题 | 关闭结论 | 说明 |
|---|---|---|
| **R3-B01** | **未关闭（FAIL）** | 仍存在 R4-B01（fresh DB 路径/文件身份/TOCTOU）与 R4-H02（INITIALIZING→CLOSED 与 CLOSED 管理员/组织不变量矛盾）、R4-M01（状态表重复/缺失/fresh_bootstrap 约束）；空密码激活路径的统一门禁设计要求本身已补全，但整体初始化可信性未闭环。 |
| **R3-H01** | **部分关闭（FAIL）** | 全持有者扫描、fork/dup 继承、权限 fail closed 已写入设计；但可见 PID 集合≠全部系统持有者、扫描非原子/进程消失/跨 PID namespace 与 hidepid 边界未解决（R4-H01/M05）。 |
| **R3-H02** | **部分关闭（FAIL）** | 已加入 Vite 配置/代理变化、退出 watcher、取消步骤；但 watcher 原子替换/运行期失效/同 PID inode 不保证、HTTP/CDP 取消可靠性及异步回调/重试阻止不足（R4-H04/H05）。 |

**R2 保持性**：R2-03（资源隔离）、R2-04（Mode A/B 路径/构建/边界）、R2-05（CI 设计）**仍保持 PASS（设计层面；实现 UNKNOWN）**；R2-04 的运行期代理/身份保证依赖 R4-H04/H05，但原 R2-04 路径设计未被本修订破坏。

---

## 1. 审查范围、环境与只读证据

- 审查开始时：分支 `main`；HEAD `9bb61b3`（`feat(pet): 完成阶段 9.2B 2D 桌宠与按需快照刷新验收`，2026-12-17 17:56:06 +0800）；无已跟踪修改；8 个未跟踪文件（`1.md`、STAGE10_1A_1 调查、本设计、R1/R2/R3 报告、两份 Stage10 roadmap/report）。
- 设计文档：1195 行，SHA-256 `a5140ba9762ab183a330e2551c51b0e04690bb23815df4d2c56f6dbcf07cff81`；mtime `2026-12-17 20:12:14 +0800`。
- 历史报告未修改：R1 SHA-256 `5b0811eb55f3ea946455b4a3ae837e4b2447bedb66df14c56cbde10c1ca262ca`；R2 `0dbcb7da783ce80cd624e606f87e5ff3a6c6a2ae6eee89c4e3e13742b895cbc5`；R3 `d13aaea1f1305e8d6fb46b20eae79a83cdec9cf05ed4b9d59b8a72ef0d66f464`。
- 已只读核对源码：
  - `internal/server/server.go:321-420`：`/api/set-password` 分支；`:347-375` 已有用户（含 `pwdHash==""` 免旧密码激活，经 `SetUserPassword` + `respondLogin` 返回登录态）；`:378-419` 首管理员创建（`HasAnyUser`、可选 setupToken、`EnsureOrg` 后 `UpsertUserWithEmail`，非同一事务）；`:280-283` `/api/login` 拒绝空密码用户。
  - `internal/server/routes.go:24-40`：公开 API 仅 `/api/login`、`/api/set-password` 与 share endpoint；其余含 admin 路由均注册 `auth` 中间件（`:157+`）。未发现第二公开管理员创建/激活入口；但公开 `/api/set-password` 的所有分支必须由守卫前置拦截（设计要求，当前源码无守卫）。
  - `internal/db/users.go:117-123` `EnsureOrg`（`d.conn.ExecContext` + `FindOrgID` 两次独立调用）；`:177-188` `UpsertUserWithEmail`（`EmailTaken` + `CreateUser`）；`:501-534` `CreateUser`（`EmailTaken`、`d.conn.ExecContext`、`FindUserIDByName`、`EnsureUserOrg` 全部独立 `d.conn` 调用，无事务感知变体）；`:327` `HasAnyUser`；`:260` `FindUserByEmail`。
  - `internal/db/db.go:136-160`：`Open` 内 `MkdirAll`、`sql.Open("sqlite3", …_journal_mode=WAL&_busy_timeout=5000&_foreign_keys=on…)`（DSN 无 `_txlock=immediate`）、`SetMaxOpenConns(1)`、`migrate()`、`markInterruptedRuns()`；无初始化状态表/守卫。
  - `cmd/workbench/main.go:58-71`：`config.ResolvePath`（仅路径解析）后 `MkdirAll` static/log/db 父目录，再 `db.Open(dbPath)`；`:78` `LoadOrCreateSecret` 写 DB/static；`:95` `server.New`；`:102-113` 在 `app.Run` 前打印 `server started` 并绑定 `:<port>`；无 fresh-DB 预证明/守卫初始化。
  - `internal/config/config.go`：文件缺失回退 `DefaultConfig()`、`ResolvePath` 仅展开 `~`（设计 §1/§3.3 已引）；config 布尔合并限制见设计引用。
  - `frontend/vite.config.ts:1-4,56,69-78`：`API_TARGET = process.env.VITE_API_TARGET || 'http://localhost:8001'`；`/api` 代理 `target: API_TARGET`；本地 import 仅 `vite`/`@vitejs/plugin-vue`/node 标准模块（当前无本地代理配置文件）；`server.host: '0.0.0.0'` 默认（Harness 以 `--host 127.0.0.1` 覆盖）。
  - `internal/server/server.go:83-95`/`db.go:152-160` 启动副作用（临时 DB/static 迁移/清理）及 `embed.go:10`、`.gitignore:39`、`frontend/src/App.vue:31-61`（dist/DEV 钩子）已核对，与设计 Phase R/构建/Mode B 声明一致。
  - `go.mod:3` Go `1.25.0`、`mattn/go-sqlite3`（说明当前 SQLite 驱动/DSN 事实）；`frontend/package.json:6-11` `build` 含 token check + `vue-tsc --noEmit` + `vite build`。
- 本机无 `mmdc`/Mermaid 渲染器；仅执行静态围栏/嵌套检查，渲染验证为 UNKNOWN。

---

## 2. R4-01～R4-06 逐项结论

### 2.1 R4-01 Fresh DB 判定与初始化状态可信性【FAIL】

**已确认的改进**：

- §5.1.2 L593-605 重建启动判定表，覆盖全新空库、有效 CLOSED、有效 OPEN、遗留 INITIALIZING、已有 DB 状态缺失、未知/损坏/读取失败/不一致；明确禁止“无状态→OPEN”，旧库 guard 启用 fail closed，guard 未启用保持 legacy 不提供 identity/guard。
- §5.1.2 L607-610 声明状态判定/OPEN 持久化/INITIALIZING 恢复需在 DB 迁移完成后、HTTP 监听/identity 注册前完成；失败退出不监听；identity 读运行时快照而非配置回显。
- §5.1.2 L625-632 明确守卫启用时 `/api/set-password` 所有分支（含 `server.go:347-375` 空密码激活）在 handler 前统一门禁；非 OPEN 拒绝；`/api/login` 源码已拒绝空密码（`server.go:280-283`）；routes 仅公开 login/set-password/share，未发现其他公开管理员创建入口（`routes.go:24-40`；admin 路由走 auth）。旧库兼容策略明确不自动开放初始化。

**主要问题**：

| ID | 级别 | 位置 | 问题与影响 | 建议 |
|---|---|---|---|---|
| **R4-B01** | **BLOCKER** | §5.1.2 L597、L606-610；§4.3.1 L399/L408；R1 L416；源码 `main.go:58-71,78,95`、`db.go:136-160` | Fresh-DB 判定仍不是可验证的 OS 文件身份证明：设计只要求 `database.path` 不存在或为普通零字节非 symlink 文件且 WAL/SHM 不存在（L597），未定义 canonical/realpath、父目录/路径组件 symlink、硬链接（nlink）、路径替换、文件竞争及“判定→SQLite open→迁移”的 TOCTOU 防护；SQLite `db.Open` 当前自动创建文件/迁移/WAL/SHM，`main.go` 先 `ResolvePath`/`MkdirAll` 后直接调用 `db.Open`，没有任何 pre-open 证明捕获/fd 绑定/绑定后 fstat 复核；`dbPathHash` 仅对字符串/解析路径哈希（L399/L408），不能证明实际写入的 DB 文件身份；设计也未规定 fresh proof 与 `LoadOrCreateSecret`（main.go:78 先写 DB/static）及 `server.New`（:95）的精确先后。**零字节既有文件也不可靠证明“本次新建”**（可为失败/截断/遗留或竞态产物）。影响：可能在非 fresh DB/被替换路径上错误建立 OPEN 并初始化，或写入非预期数据库，绕开初始化 fail-closed 前提。 | 将 fresh 证明绑定到文件描述符/文件身份：启动在 `db.Open` 前以 `openat/O_NOFOLLOW` 配合 `O_CREAT` + `O_EXCL` 等方式确定目标路径（规范 realpath，要求位于 runRoot，拒绝路径组件 symlink/硬链接/非普通文件，记录 dev+ino；对既有零字节文件也拒绝作为 fresh），把同一 fd/路径身份传入 SQLite 打开并在迁移前 `fstat` 复核；任何 open/路径/fstat 不一致 fail closed；明确 main 启动顺序：pre-open 证明 → open/migrate → guard 状态初始化（OPEN/恢复校验）→ token secret/其他写 → server/listener；`dbPathHash` 使用规范/fd 绑定路径；补充 symlink/硬链接/父目录替换/文件竞态/预存在零字节/预存在 DB 测试。 |
| **R4-H02** | **HIGH** | §5.1.2 L598、L600、L611、L624；§10.3 Mermaid L956-958/L982 | **INITIALIZING 启动恢复与 CLOSED 定义自相矛盾**：L598 规定有效 CLOSED 至少要有初始管理员/组织，L611 写 `CLOSED ⇔ 初始化事务已完成且核心初始化数据一致`；但 L600/L624 明确 Step A 后、Step B 前崩溃会产生“无管理员/组织”的 INITIALIZING，并原子持久化转 `CLOSED` 后报告 `CLOSED/initStatePersisted=true`。该恢复结果违反 L598/L611 的 CLOSED 不变量；后续重启可能按“CLOSED 缺少初始化数据” fail closed，而当前启动却提供 identity/HTTP CLOSED，状态语义不稳定。另“无本次初始化产生/遗留的部分数据”难以按来源判定；INITIALIZING 下任何用户/组织数据都应视为不一致而非来源猜测。 | 明确分离“初始化完成 CLOSED”与“中断恢复后永久关闭（无管理员）”语义：或为后者定义独立状态/身份结果（仍绝不 OPEN），或明确 INITIALIZING 恢复只用于 fail closed 持久化而不开放 HTTP/identity；统一 CLOSED 数据一致性判据与 Mermaid 状态图/恢复测试；禁止通过“无部分数据”措辞降低 CLOSED 数据不变量。 |
| **R4-M01** | **MEDIUM** | §5.1.2 L591、L597-602、L611 | 状态表只“建议 `e2e_init_state` 单行 id=1”，未规定表 schema 约束（`id=1 CHECK`、状态值 CHECK、唯一行、`COUNT(*)=1`）、状态表不存在/重复记录/多行/额外损坏行的明确拒绝规则；业务数据交叉校验仅列“users/orgs/user_orgs 及任务/文件/会话/分享/Job/AI 等”，未给出权威表清单/检测方式；`fresh_bootstrap=1` 仅作为标志，未约束只能由 bootstrap 事务在已验证 fresh proof 后设置，亦未与 DB 文件身份绑定。要求 R4-01 #6/#7/#8 未被完整覆盖。 | 在 Phase 0 设计评审固定 schema/迁移/初始化事务与约束（单行、CHECK、版本）；失败判定显式覆盖表缺失、重复行、额外行、未知列/版本；列出/从 schema 枚举全部非元数据业务表并要求空；`fresh_bootstrap` 仅由 bootstrap 事务写入并校验与 pre-open proof/状态一致，普通路径不可设置；增加对应测试。 |
| **R4-M02** | **MEDIUM** | §5.1.2 L614、L616、L626-628 | 临界区 checklist 仍写“验证不存在或可激活状态”“创建或激活管理员”，与 L627“OPEN 下无已有用户、命中已有用户/email 拒绝（不激活）”及统一门禁冲突；若实现按“激活”路径处理已有空密码用户，会重新打开 `server.go:347-375` 旁路。 | Step B 明确只能创建**全新**管理员/组织，禁止调用任何“激活/更新已有空密码用户”路径；校验 OPEN 状态用户/组织数为 0；`UpsertUserWithEmail` 不得在已有用户时更新/激活；增加已有空密码用户场景拒绝测试。 |
| **R4-M03** | **MEDIUM** | §5.1.2 L606-607；源码 `main.go:78,95`；`db.go:152-160` | 设计的启动时序只写“DB 迁移完成后、HTTP 监听与 identity 注册前”；未精确说明 fresh proof 在 `db.Open` 前捕获、状态 bootstrap 在 `LoadOrCreateSecret`（当前会写 DB/static）与其他写操作之前、`server.New`（有 MCP/清理/订阅等副作用，server.go:58-187）之前还是之后执行；当前源码没有任何接入点，无法证明失败时不会先产生 DB/static 写入或提前注册可写 API。 | 在 Phase 0 明确逐步骤启动序列与失败退出点：config 有效路径/哈希 → pre-open fresh 证明 → DB open/migrate → guard 状态判定/OPEN/恢复（提交前不写业务数据/不启服务）→ secret/static 等初始化 → `server.New`/注册 → listener；失败路径不得监听/注册 identity/可写 API；补充启动失败注入测试。 |

**R4-01 归因**：当前源码 `server.go:347-375` 空密码激活确实存在，设计已声明统一门禁但尚未实现；路由核对未发现其他公开管理员激活入口；旧库兼容策略在 guard 启用时 fail closed 的方向正确；但 fresh DB 证明/路径 TOCTOU/恢复状态矛盾使其无法判定 PASS。

### 2.2 R4-02 Step A / Step B 事务、CAS 与跨进程并发【FAIL】

**已确认的改进**：§5.1.2 L619-624 明确不依赖进程内 mutex 跨进程、不把 `MaxOpenConns(1)` 当事务/跨进程锁；Step A 规定 `BEGIN IMMEDIATE` 内读取 OPEN、条件 `UPDATE ... WHERE state='OPEN'`、`RowsAffected==1`、提交与 runtime 快照；Step B 要求单事务完成 checklist 1–6 与 `WHERE state='INITIALIZING'` 更新；Step B 失败后当前进程立即拒绝后续；§5.1.3 L634-648 列入同进程/跨进程并发、Step A/B 失败、DB 写失败、崩溃/超时成功验收。

**主要问题**：

| ID | 级别 | 位置 | 问题与影响 | 建议 |
|---|---|---|---|---|
| **R4-H03** | **HIGH** | §5.1.2 L620-623；源码 `internal/db/users.go:117-123,177-188,501-534`、`db.go:146`、`main.go:58-78` | 设计只声明“Phase 0 必须改为事务感知 DB 方法或在专用初始化事务内执行”，但**没有给出事务接口契约**（如何把 `tx *sql.Tx`/`sqlQuerier` 传入 `FindUserByEmail`/`HasAnyUser`/`EnsureOrg`/`UpsertUserWithEmail`/`CreateUser`/`EnsureUserOrg`、禁止内部 `d.conn`/内部提交），当前源码所有相关函数确实独立使用 `d.conn`；在 `MaxOpenConns(1)` 下若 Step B 持有事务连接并调用这些函数，会造成等待单连接阻塞/死锁或事务外写入风险。当前 `db.Open` DSN（`db.go:146`）未设置 `_txlock=immediate`，`database/sql` 默认 `BeginTx` 是 deferred；设计仅文字要求 `BEGIN IMMEDIATE`，未规定如何强制（DSN `_txlock=immediate` 或专用连接显式 `BEGIN IMMEDIATE`），无法保证 Step A 读状态与条件更新在真实 immediate 写事务内。 | 定义明确的事务边界 API/接口（`initTx` 或 `sqlQuerier` 注入全部用户/组织/状态方法），保证 Step B 全程使用同一 `tx`、无内部 commit、无 `d.conn` 旁路；规定 SQLite immediate 锁的实现方式（DSN/专用连接）与 busy/lock 失败处理；在 Phase 0 代码中先完成 DB 层改造再验收；增加两独立进程/连接并发、锁超时、内部 SQL 注入故障测试。 |
| **R4-M04** | **MEDIUM** | §5.1.2 L622-624；§5.1.3 L643-648 | `Commit()` 本身失败/结果未知（非“提交成功但响应丢失”）未被明确区分：设计对 Step B 失败称“整体回滚、状态保持 INITIALIZING”，但 SQLite commit I/O 错误可能提交结果未知；若错误回滚失败，持久化状态可能是 CLOSED 或 INITIALIZING；当前进程 latch 与下一实例读取需按实际 DB 状态处理，不能假定回滚。Step A 失败后持久化 OPEN + 进程 latch：当前进程拒绝，但若同一进程重启/复用旧 DB（设计依赖 Harness 销毁）持久化 OPEN 仍可再次初始化；应明确不允许同一 runRoot 重新启动。 | 明确 commit/rollback 失败的不确定结果处理：保守保持 latch/不返回成功/停机；重启只按 DB 实读状态走 CLOSED/INITIALIZING fail-closed；禁止同一 runRoot 重启重试；补充 commit error/模糊提交故障注入测试。 |

### 2.3 R4-03 Linux socket 全持有者验证完整性【FAIL】

**已确认的改进**：§4.7.1 L487-510 已正确区分 `/proc/net/tcp`/`tcp6` LISTEN inode、目标 PID 多 FD 允许、其他 PID 同 inode fail closed、权限/读取失败/namespace 不一致 fail closed；Go/Vite 分别验证、`ss` 仅辅助、非 Linux UNKNOWN、残余 TOCTOU 明确；§4.7.3 说明 PID 重用/重启/FD 继承竞态。

**主要问题**：

| ID | 级别 | 位置 | 问题与影响 | 建议 |
|---|---|---|---|---|
| **R4-H01** | **HIGH** | §4.7.1 L494-499、L508；§0.1 L32；§4.3.2 R2 L417；AC-03 L1082；AC-27 L1106 | **“当前 PID namespace 内全部可见 PID”不等于系统全部持有者**：若目标 Go/Vite 监听 socket 被通过 FD 传递/继承给另一个 PID namespace（但同网络 namespace）的进程持有，Harness 在其 PID namespace 的 `/proc` 中看不到该 PID；`/proc` 以 `hidepid=2` 或类似挂载选项时枚举会静默缺少其他 PID 而看似“全枚举成功”；设计没有检查 `/proc` mount 选项/PID namespace 可见性、没有要求扫描所有共享 netns 的 PID namespace，也没有交叉核对（如 netlink diag/socket dump 所有权）。此外逐 `/proc/<pid>` 扫描**不是原子快照**：进程可在枚举其目录后 fork/dup/继承 inode、在扫描中退出/关闭 FD，或在目标请求前瞬间创建持有者；设计只写“检查前后一致性”，未定义扫描一致性算法、稳定快照/重复扫描或对进程消失（ENOENT）的处理，故“持有者集合恰好为目标 PID”无法作为确定证明。影响：在跨 namespace/hidepid/快速 fork 场景下可能漏检非预期持有者，违背多持有者 fail closed 的设计承诺（恶意同 UID/root 虽不在威胁模型，但可见性假设应诚实标注）。 | 明确限定并要求受控环境（独立 PID+user namespace/临时 VM，检查 `/proc` 挂载 hidepid/proc 可见性及 Harness/Go/Vite PID namespace ID）；若无法枚举全部同 netns PID 或存在不可见 PID namespace，标 UNKNOWN/fail closed；对扫描定义稳定快照：固定 PID 集合+重复枚举/顺序双读+确认 inode/持有者集合在稳定窗口一致，任何 ENOENT/不可读/新增 PID/集合变化 re-scan 或 fail closed；在 §4.6/AC 中明确“可见 PID 集合”的边界并增加 hidepid、跨 PID namespace、fork/dup/close/exit 中途扫描测试；不要声称仅凭该扫描能抵御恶意同 UID/root 或覆盖不可见 namespace。 |
| **R4-M05** | **MEDIUM** | §4.7.1 L494-495、L501、L517-522 | namespace 比对未给出明确实现：只笼统写“PID namespace 标识”，未定义 `/proc/self/ns/pid` vs `/proc/<pid>/ns/pid`、`/proc/<pid>/status` 的 `NSpid`/初始 namespace、PID 相对可见性检查；未明确 `/proc/<pid>` 在枚举后消失（ENOENT）是跳过还是 fail closed；`/proc/net/tcp` 读取者 netns 与目标 netns 的关联也未写明具体比较对象。 | 明确比对 `/proc/self/ns/net`、`/proc/<pid>/ns/net` 与 PID namespace（`ns/pid` + `NSpid`/pidfd）device/inode；规定 `/proc` 目录/链接消失、PID 复用、空 fd 表、zombie 的 fail-closed 规则；在验收中覆盖 namespace 不一致、hidepid、进程中途退出。 |

### 2.4 R4-04 IdentityGuard、Vite 同 PID 变化与请求取消【FAIL】

**已确认的改进**：§4.8 已明确唯一所有者退出 watcher/fallback UNKNOWN、写请求前后 guard、不可逆 abort、关闭活跃 HTTP/CDP 连接、跳过后续步骤、严格归属清理、已入服务端请求不可撤回与残余风险；Mode A 配置摘要/代理 identity、Mode B origin 校验方向正确。

**主要问题**：

| ID | 级别 | 位置 | 问题与影响 | 建议 |
|---|---|---|---|---|
| **R4-H04** | **HIGH** | §4.8 L544、L549-551、L565；§4.7.1 L508；AC-28 L1107；AC-30 L1109；源码 `frontend/vite.config.ts:1-4,56,69-78` | ① **配置摘要覆盖范围不闭合**：设计只写 `vite.config.ts`“及被引用的本地代理配置”，未定义如何发现传递 import、插件/本地模块、Vite 自动加载的 `frontend/.env*` 及运行时环境；当前 `vite.config.ts` 仅从 node/plugin import，但通过 `process.env.VITE_API_TARGET` 决定代理 target（L56），未来本地 import/插件变化或 `.env` 影响未被证明纳入哈希/监控。② **watcher 不保证捕获原子替换/重命名/删除/重建**：设计未规定监听父目录、追踪 inode 替换、重建后重新挂 watch；直接 watch 文件路径可能丢失编辑器临时文件 rename 覆盖事件。③ **watcher 运行期失效/事件丢失**：只在启动不可用时 fallback，未规定 inotify 队列溢出、watcher 进程/线程死亡、事件丢失后的检测与重新校验/降级 UNKNOWN。④ **同 PID 内部 server 重启不保证改变 LISTEN inode**：设计把检测写成“重启导致 inode/持有者变化”才触发，缺少不依赖 inode 变化的独立 Vite 实例/代理代际信号；若内部重启复用/保持 inode 且配置摘要未变，无法按设计识别。⑤ Mode A 只证明 `/api/__e2e/identity` 经代理到后端，未证明实际 `/api/*` 路由表/其他代理行为在运行期未变化（配置摘要覆盖不足时）。 | 定义可枚举、可复现的配置依赖/环境快照（canonical config + 本地递归依赖 + Vite-loaded env 文件 + 实际生效 proxy target/route 规则），至少启动与每次 guard 重新计算；监听配置目录并处理 rename/delete/recreate/重新 arm；监控 watcher 健康/事件溢出/运行期死亡，失败标 UNKNOWN/fail closed 并强制关键阶段复核；增加不依赖 inode 的 Vite 实例标识/代理路由自检（如每次写前经代理请求受保护 identity/路由指纹）；强制配置摘要/代理响应不一致即 abort；增加原子替换/删除重建/watcher 杀死/队列溢出/同 PID 重启 inode 不变测试。 |
| **R4-H05** | **HIGH** | §4.8 L552-557、L558-564；§5.1.4 L655-657；AC-28 L1107 | 取消机制仍不足以保证“中止当前测试/阻止后续写请求”：① 关闭 Harness 侧 HTTP socket/连接池“使阻塞 read 立即返回”并非通用保证（跨线程 `close()` 在阻塞 `recv` 上可能不唤醒，需 `shutdown(SHUT_RDWR)`/可取消 transport/明确超时/异步取消）；② 关闭 CDP WebSocket 只中断 CDP 请求/等待循环，**不能停止浏览器页面已发起的 JS/network 请求或异步定时器/回调**；设计仅“需要时”关闭页面/终止 Chrome，未要求 abort 时强制终止页面/浏览器；③ 未定义写请求最低层取消纪元（generation/epoch）或异步任务/重试/回调的统一检查，无法保证 abort 后已在运行的测试回调/重试逻辑不再发送请求；④ 对已发出但未响应的请求，设计虽禁止自动重试和声明不可撤回，但未规定请求状态机如何避免把“读取被中断”误当成“请求未发生/已取消”继续步骤（应视为结果未知并终止）；⑤ 因此“中止测试并销毁 runRoot”的执行顺序/阻塞超时/失败兜底不完整。 | 明确可取消 transport 实现（HTTP 层 `shutdown+close`/可取消 async 客户端/显式超时），所有请求登记可中断句柄；abort 置不可逆全局 epoch，所有发送路径最底层检查 epoch，异步任务/回调/重试必须绑定该 epoch 并取消；abort 时强制关闭/终止当前页面或 Chrome 进程组（不仅“需要时”），关闭 CDP 后确认无页面请求/事件继续，必要时直接终止 Chrome 后再清理；已发未回请求一律标记结果未知并阻止后续步骤；增加阻塞 read、CDP 命令等待、页面异步 fetch/timer、重试回调在 abort 时故障注入测试。 |

### 2.5 R4-05 nonce、identity、资源隔离、Mode A/B 与 CI【PASS（设计保持；实现 UNKNOWN）】

- **nonce/runId/identity**：§0.1/§3.3/§4.3.1/§4.3.2/§5.1.1/§13 AC-21 的字段名一致（`identityProtocolVersion/service/runId/pid/listenAddress/configSha256/dbPathHash/startedAt/initGuardProtocolVersion/initGuardEnabled/initEndpointState/initStatePersisted`），`capabilities`/`initState` 仅作为“禁止别名”的否定说明出现（L407/418/1100/1156/1186）；nonce 仅 CSPRNG/config 内存/请求头/不回显；runId 明示非秘密关联 ID；运行时 capability 来自实际守卫/已提交状态而非配置回显（设计要求，源码实现 UNKNOWN）。
- **资源隔离**：HOME/XDG/config/DB/WAL/SHM/static/log/preview.log/profiles/artifacts/进程组/PGID 清理与人工流程保持；Vite cache 未隔离已声明；当前源码 `main.go:92` 的 `preview.log` 与设计一致；`dbPath`/fresh-DB 路径绑定缺口见 R4-B01。
- **Mode A/B**：Mode A `Browser→Vite→/api proxy→Go`、Mode B `Browser→Go` 同源、先构建 `frontend/dist` 供 Go embed（`embed.go:10`、`.gitignore:39`）、Vite/Go 独立 readiness、Mode B 无 DEV 钩子（`App.vue:31-61`）均保持；运行期代理保证受 R4-H04/H05 限制；R2-04 原设计 PASS 保持。
- **AI/schedule/email**：临时配置显式关闭、日志断言、`AI_MODE=off` 源码回退（设计引 `aipet.go:196-200`）、`local-stub` loopback 强校验、禁止 real、不加载仓库 `.env`/`config.yaml`；`config.Load`/`mergeConfig` 布尔限制已声明（设计源码事实），R2-03/05 保持。
- **CI**：§8 设计保持（独立三 job、dist 构建顺序、不缓存 dist/runDB/profiles/artifacts、失败脱敏/清理边界、临时 VM/timeout、当前无 CI 仍 FAIL/UNKNOWN）；对照 `go.mod:3` Go `1.25.0`、`package.json:6-11` `pnpm build` 与设计一致；CI 文件/运行结果仍 UNKNOWN。
- **R4-05 小缺口**：**R4-M06（MEDIUM/LOW）** §4.3.1 L408 `configSha256` 由 main 读取 config 文件字节计算，但当前 `config.Load` 独立读文件（`main.go:50`）；设计未要求解析与哈希使用同一份读取字节/确保文件在加载后未被替换，可能出现“identity 哈希对应新文件、运行时配置来自旧文件”的窗口；建议一次读取原始字节、校验权限/哈希后从同一字节解析或加载后重读比对，不一致拒绝启动（也需与 R4-B01 的 canonical 路径绑定统一）。**R4-L01（LOW）** 设计验证 Go/Vite 监听 socket 全持有者，但 Chrome `--remote-debugging-port` 与 AI stub 监听端口的 socket 全持有者归属校验未纳入同一验证链（Chrome CDP 连接存在端口竞态风险）；建议补充对 CDP/stub 端口的归属验证或明确信任边界/失败关闭。上述不改变 R4-05 设计主体 PASS，但实现前需修订。

### 2.6 R4-06 文档一致性与验收矩阵【FAIL】

- **R3 问题复核**：R3-B01/H01/H02 未真正关闭（见 §0/§5）；R3-M01～M12、R3-L01 均有修订文本对应（§16.3 表存在），但 M02/M03/M04/M05/M07/M09 仅部分修复：M02 Vite 配置监控覆盖/watcher 完整性问题（R4-H04）；M03 namespace 精确比对未定义（R4-M05）；M04 事务接口/`BEGIN IMMEDIATE` 实现未落地（R4-H03）；M05 OPEN 持久化时序已写但 fresh 路径/恢复不变量仍有缺陷（R4-B01/H02）；M07 watcher fallback/健康监控不完整（R4-H04/H05）；M09 状态图已加但与 CLOSED 数据不变量矛盾且渲染 UNKNOWN（R4-H02）。M01/M06/M08/M10/M11/M12/L01 设计已对应修订（M06 服务端实现 UNKNOWN）。
- **AC-01～AC-30**：完整 30 项、无重复、编号顺序正确（脚本验证 `1..30`）；AC-03/10/22/27/28/30 判据包含新要求但**缺少本报告新发现的路径绑定/symlink/hardlink/TOCTOU/零字节/状态重复表缺失/INITIALIZING 恢复无管理员/扫描竞态/hidepid/跨 PID namespace/watcher 原子替换与失效/同 PID inode 不变/HTTP-CDP 取消/异步回调**测试项；AC-28 目标 PASS 列仍内嵌“fallback 不可用……AC-28 不得 PASS”自指表述，需拆分为事件 watcher 完整 PASS 与 fallback UNKNOWN 两档（R4-M07）。完整逐项矩阵见 §6。
- **术语/字段与图文**：§4/§5/§9/§10/§13 的 identity 字段、nonce/runId 可见性、Phase R/Phase I、Mode A/B 路径、`config.Load` 可选口径总体一致；`§14` 在工作区审查开始前列出的 8 个未跟踪文件与实际一致（本审查新增 R4 报告后为 9 个，见 §10；设计文档不得由本审查修改）。
- **Mermaid**：6 个 Mermaid 块、18 条围栏全部配对，静态嵌套深度 0（详见 §7）；`mmdc` 未安装，渲染验证 UNKNOWN，不能标 PASS；§10.3 状态图/Flowchart 与正文存在 R4-H02 的 CLOSED 恢复不变量矛盾，且图中未覆盖隐藏 PID namespace/扫描竞态/watcher 失效/异步取消除正文缺失外的图示边界。
- **未来能力标记**：设计总体仍将新增能力标为 `UNKNOWN（IMPLEMENTATION PREREQUISITE）`/设计要求；未发现把初始化守卫、identity、socket/IdentityGuard 写成当前源码已有。`§16.3` 把 R3-B01/H01/H02 标为“设计已修复（待复核）”，本轮复核应改为未闭环/部分闭环（不修改设计，仅报告）。
- **R4-M07（MEDIUM）** AC-28 fallback/验收表达与测试覆盖不充分；AC-10/22/27/30 需要新增具体故障注入条目（见 §6），否则验收表无法证明 R4-01/03/04 新边界。

---

## 3. BLOCKER / HIGH 问题详述

### 3.1 R4-B01（BLOCKER）：Fresh DB 判定缺少 fd/canonical 路径绑定与 pre-open TOCTOU 防护

- **证据**：
  - 设计 §5.1.2 L597：“启动打开 DB 前：`database.path` 不存在，或为可验证的普通零字节文件（无 SQLite header、非 symlink），且 `-wal`/`-shm` 文件均不存在；完成迁移后……状态表无记录、业务表无数据”。该规则没有 canonical realpath/父目录 symlink/硬链接/文件身份（dev+ino）/`O_NOFOLLOW`/原子独占创建要求，也没有在 SQLite 打开后复核实际打开文件与预检查文件为同一 inode；接受预存在零字节文件不能证明“本次新建空库”（可能是上次失败/截断/外部创建遗留）。
  - 设计 §5.1.2 L606-610 仅规定“DB 迁移完成后、HTTP 监听与 identity 注册之前”执行启动判定；未规定 pre-open 证明的捕获点/传递接口、与 `db.Open`/迁移/WAL/SHM/token secret 写入/`server.New` 的精确顺序，也未给出路径 canonical 校验由服务器执行（仅 Harness preflight 检查配置字符串/绝对路径）。
  - 源码 `cmd/workbench/main.go:58-71`：`config.ResolvePath`（仅展开 `~`）→ `MkdirAll(staticDir/logDir/db parent)` → `db.Open(dbPath)`；`internal/db/db.go:136-160`：`Open` 内部 `MkdirAll`、`sql.Open("sqlite3", DSN)`（自动创建 DB/WAL/SHM）、`migrate()`、`markInterruptedRuns()`；`main.go:78` `LoadOrCreateSecret` 紧接着写 DB/static；`main.go:95` `server.New`。当前代码没有任何 pre-open 文件身份证明、guard 状态 bootstrap 或失败前端口保护。
  - 设计 §4.3.1 L399/L408：`dbPathHash` 只是 `sha256(nonce + '\n' + 解析后的 database.path)`；字符串哈希不能证明 SQLite 实际打开的路径/文件身份，路径中 symlink/父目录替换/硬链接仍产生同一字符串。
- **影响**：非 fresh 或非预期位置的数据库可能被当成 fresh 并持久化 OPEN；预检查与 SQLite 打开间的文件/路径替换可导致写入错误数据库或绕过“仅全新空库可初始化”的 fail-closed 安全前提；启动顺序若把 token secret/其他写入或 API 注册放在 guard 之前，还会破坏状态判定/失败关闭语义。
- **建议**：
  1. 在 `main` 调用 `db.Open` **之前**完成 fresh proof：以规范绝对路径/`realpath` 校验位于 runRoot、路径组件无 symlink、非硬链接（nlink==1）、普通文件/不存在；采用 `openat`/`O_NOFOLLOW`/`O_CREAT` + `O_EXCL`（或等价的独占创建/文件锁）取得/创建文件并记录 `(st_dev, st_ino)` 与所有权；对已存在零字节/非空文件一律不作为 fresh（要求严格“本次新建”）；将该 fd/路径身份传递给 SQLite 打开或在迁移前对实际打开的 DB 做 fd/inode 复核，任何不一致立即退出；
  2. 明确完整启动序列（config 解析与原始字节哈希 → pre-open proof → SQLite open/migrate → guard 状态判定/OPEN/恢复（提交后才继续）→ secret/static 初始化 → server 构建/注册 → 最后监听）；失败在任何阶段不得监听/注册 identity/可写 API；
  3. `dbPathHash` 使用经规范/文件身份验证的路径，必要时同时返回 dev/ino 绑定校验；
  4. 补充 symlink/父目录替换/硬链接/预存在零字节/预存在不同 DB/文件竞态/open→migrate 失败注入等测试（AC-03/AC-10/AC-22/AC-25）。

### 3.2 R4-H01（HIGH）：全持有者枚举仅覆盖“可见 PID namespace/PID 集合”，且扫描非原子

- **证据**：设计 §4.7.1 L494-499 写“当前 PID namespace 内全部可见 PID `/proc/[0-9]+` 的所有 `/proc/<pid>/fd/*`”，并据此要求“持有者集合恰好为目标 PID”（L496/L499、AC-27 L1106）；L498 只要求 Harness 在可信单用户/独立 namespace/临时 VM运行，但没有检查 `/proc` 挂载选项（hidepid）、目标与 Harness 是否在同一 PID namespace、或同网络 namespace 中其他 PID namespace 的任务。逐 `/proc/<pid>` 遍历没有原子快照/稳定窗口定义；L499/L532 只做“前后重新枚举”，未规定扫描期间 PID/进程消失、新 fork/dup/继承、目录读取顺序变化时如何处理。
- **影响**：在 `hidepid`、嵌套/相邻 PID namespace、容器/服务管理器共享 netns 或快速 fork 场景下，可见集合可能漏掉持有同一监听 inode 的非目标进程，导致错误放行“恰好目标 PID”；尽管恶意同 UID/root 不在威胁模型内，当前“全持有者”表述超出可证明范围。
- **建议**：明确信任边界与可见性要求：检查 `/proc` mount 选项、PID namespace 全链路一致；对不可见 PID namespace/无法枚举全部同 netns 任务的情况 UNKNOWN/fail closed（或要求真正隔离的临时 VM/独立 PID+net namespace 并在报告中声明）；实现稳定扫描（固定 PID 集合 + 顺序双扫/重复确认 inode 与持有者集合一致；任何 ENOENT/不可读/新增候选 PID → fail closed/重扫）；增加 hidepid、跨 namespace、fork/dup/close/exit 竞态测试。

### 3.3 R4-H02（HIGH）：INITIALIZING 恢复 CLOSED 与 CLOSED 有效性约束矛盾

- **证据**：§5.1.2 L598 要求有效 CLOSED“至少初始管理员/组织存在”；L611 写 `CLOSED ⇔ 初始化事务已完成且核心初始化数据一致`；但 L600 规定遗留 INITIALIZING（仅要求无部分管理员/组织/用户数据）启动时条件更新为 CLOSED 并提交后“开放 HTTP/identity 报告 CLOSED/initStatePersisted=true”；L624 明确 Step A 后、Step B 前崩溃留下“无管理员/组织”的 INITIALIZING。Mermaid §10.3 L956-958/L982 复述同一转换。恢复结果在无管理员/组织时被标为 CLOSED，违反自身 CLOSED 一致性约束；再次启动按 L598 可能 fail closed，而同一次启动却提供 identity/HTTP，行为不一致。
- **影响**：初始化中断后的状态语义不可预测、重启行为不一致；测试/验收无法同时满足“无管理员/组织时恢复 CLOSED 可服务”和“CLOSED 必须有管理员/组织”，可能掩盖状态损坏或产生错误初始化可用性判断。
- **建议**：明确中断恢复状态模型：要么引入/明确“恢复后永久关闭、无管理员”的专门状态/identity 说明并永不开放初始化/永不视为正常 CLOSED；要么 INITIALIZING 恢复为 CLOSED 时若数据不满足 CLOSED 不变量则 fail closed（不提供 HTTP/identity），统一 §5.1.2/L598/L611/L624/Mermaid 与测试；INITIALIZING 下任何用户/组织/业务数据（不按来源猜“部分”）都按不一致 fail closed。

### 3.4 R4-H03（HIGH）：Step B 事务一致仅文字声明，当前 DB 函数无法参与同一事务且 `BEGIN IMMEDIATE` 未落地

- **证据**：设计 §5.1.2 L620-623 要求 Step B 单事务完成 checklist 1–6，并注现有 `FindUserByEmail`/`HasAnyUser`/`EnsureOrg`/`UpsertUserWithEmail` 使用 `d.conn`，“Phase 0 必须改为事务感知 DB 方法或在专用初始化事务内执行”，但未定义事务接口/方法签名/连接与提交所有权/禁止内部提交与事务外调用，也未规定性能/死锁/错误传播边界。当前源码 `internal/db/users.go:117-123` `EnsureOrg` 使用 `d.conn.ExecContext` + `FindOrgID`（再 `d.conn`）；`:177-188` `UpsertUserWithEmail` 调 `EmailTaken` + `CreateUser`；`:501-534` `CreateUser` 连续 `EmailTaken`/`d.conn.ExecContext`/`FindUserIDByName`/`EnsureUserOrg`（均独立 `d.conn`）；当前 DB 无任何 `*sql.Tx`/querier 版本。`internal/db/db.go:146` DSN 未含 `_txlock=immediate`，`database/sql` 的默认 `BeginTx` 使用 deferred 事务；设计未说明如何强制 `BEGIN IMMEDIATE`。`MaxOpenConns(1)` 下事务占用唯一连接时调用上述 `d.conn` 函数有阻塞/超时/死锁风险，更无法保证单事务。
- **影响**：按当前设计与源码直接实现可能出现 Step B 非原子、部分管理员/组织写入或死锁；Step A/B 的“SQLite 条件事务/多进程并发”仅停留在文字要求，不能证明提交边界真正一致，不满足 R4-02 #1/#3/#4/#5。
- **建议**：在设计中明确事务 API（例如 `initStore`/`Querier` 接口或把 `*sql.Tx` 传入所有读/写辅助函数，禁止 `d.conn` 与内部 commit；列表逐项列函数）；明确 SQLite immediate 事务实现（DSN `_txlock=immediate` 或专用连接 `BEGIN IMMEDIATE`）与 busy/lock 失败处理；要求 Phase 0 先实现事务感知 DB 层并用两独立进程/连接、连接池/死锁、错误注入测试验收；禁止在 Step B 中调用任何 `d.conn` 路径。

### 3.5 R4-H04（HIGH）：Vite 配置摘要/watcher/同 PID 重启检测不完整

- **证据**：设计 §4.8 L544/L549-551 只规定摘要/监控 `vite.config.ts`“及被引用的本地代理配置”，未定义如何递归发现本地 import/插件、Vite 自动加载的 `frontend/.env*` 与运行时环境；当前 `frontend/vite.config.ts:1-4,56,69-78` 从 `process.env.VITE_API_TARGET` 计算代理 target，当前无本地代理配置文件，但本地文件和环境属于实际生效来源。设计未规定 watcher 监听目录/处理 rename-over 原子替换/delete-recreate/重新 arm，未处理运行期 watcher 死亡/事件队列溢出/事件丢失（仅启动不可用 fallback）；L550 将同 PID 内部重启检测写成“若……导致 LISTEN inode/持有者集合变化”，未证明或保证 Vite 内部重启一定改变 inode，也无独立于 inode 的 Vite 实例代际/代理路由校验（仅 `/api/__e2e/identity` 经代理校验，不能证明全部 `/api/*` 路由）。
- **影响**：配置被原子替换/通过未覆盖依赖/环境改变代理行为，或 Vite 同 PID 内部重启但 inode 未变时，IdentityGuard 可能漏检，继续使用已变化代理。
- **建议**：启动快照覆盖 canonical 配置、递归本地依赖/插件清单、Vite 加载的 env 文件与有效 `VITE_API_TARGET`；以目录 watcher/事件重读 + 每次 guard 重新哈希保证 rename/delete/recreate；监控 watcher 健康/溢出并在异常时 fail closed/标 UNKNOWN（强制阶段复核）；增加独立 Vite 实例代际/受保护代理路由自检；测试原子替换、删除重建、watcher 被杀/溢出、同 PID 重启 inode 不变、配置/代理变化。

### 3.6 R4-H05（HIGH）：阻塞请求/页面异步/重试取消机制仍不可靠

- **证据**：设计 §4.8 L554 称“关闭 Harness 持有的 HTTP 连接池/活跃 socket……使阻塞 read 立即返回”，未指定 `shutdown(SHUT_RDWR)`/可取消 transport/超时/异步取消等实现；L555 称关闭 CDP WebSocket/连接并中断等待循环，但 CDP WebSocket 关闭不停止浏览器页面已发起的 fetch/XHR/timer/回调；页面终止仅“需要时”通过 `Page.stopLoading`/关闭页面或终止 Chrome（L555），不是强制；L553 仅规定后续写请求在发送前 guard 拒绝、后续测试步骤不再启动，未定义所有异步测试回调/重试任务的 generation/epoch 取消协议；L557 承认已到达服务端请求无法撤回，但未规定已发未回请求读取中断时如何避免继续执行（应视为结果未知并终止流程）。L564 仅 CDP 等待循环检查 `abort_event`。
- **影响**：abort 后浏览器异步请求/回调或 Harness 侧重试/回调可能继续发送写请求；阻塞 socket/CDP 等待可能继续挂起并延迟清理；存在身份失败后继续写临时/错误目标的窗口，不能满足“立即阻止尚未发出/中止当前测试”。
- **建议**：规定可取消 HTTP/Cdp 实现（`shutdown`+`close`/asyncio 可取消任务/明确超时），所有发送前检查不可逆 abort epoch；abort 时强制终止当前页面或浏览器（不能“需要时”）；关闭 CDP 后确认无页面网络/定时活动或直接终止 Chrome；已发未回请求一律记录 UNKNOWN/结果未知、不继续步骤；测试阻塞 read、CDP 等待、页面异步 fetch/timer、重试回调在 abort 下的行为。

---

## 4. MEDIUM / LOW 问题汇总

| ID | 级别 | 位置 | 摘要 | 建议 |
|---|---|---|---|---|
| R4-M01 | MEDIUM | §5.1.2 L591、L597-602、L611 | 状态表 schema/单行约束/表缺失/重复行/额外行/业务表完整清单未明确；`fresh_bootstrap=1` 仅标志，无 DB 约束/与 DB 文件身份绑定，可能由非 bootstrap 路径设置。 | 固定 schema（单行/CHECK/版本/迁移），显式检测表缺失、重复/额外行、未知列；明确权威业务表清单为空；`fresh_bootstrap` 仅 bootstrap 事务写入并绑定 fresh proof；补测试。 |
| R4-M02 | MEDIUM | §5.1.2 L614、L616、L626-628 | 临界区 checklist 写“验证不存在或可激活状态”“创建或激活管理员”，与 OPEN 无已有用户/拒绝激活/统一门禁冲突，可能重新引入 `server.go:347-375` 空密码激活路径。 | Step B 只创建全新管理员/组织；禁止激活/更新已有用户；校验 OPEN 时用户/组织数为 0；测试已有空密码用户无法经初始化路径激活。 |
| R4-M03 | MEDIUM | §5.1.2 L606-607；源码 `main.go:78,95`、`db.go:152-160` | 启动时序未精确给出 pre-open 证明、状态 bootstrap、token secret（写 DB/static）、`server.New` 副作用与就绪/identity/listener 的先后；当前源码无接入点，失败前不写 DB/static/不注册 API 无法证明。 | 定义逐步启动状态机与失败退出点；state 判定/OPEN 持久化完成前禁止 secret/服务注册/listener；补启动失败注入测试。 |
| R4-M04 | MEDIUM | §5.1.2 L622-624；§5.1.3 L643-648 | `Commit()` 错误/提交结果未知与“响应丢失”未区分；Step A 失败后持久化保持 OPEN 仅靠进程 latch/Harness 销毁，若同一 runRoot 重启可能再次允许初始化；需明确禁止同 runRoot 重试与 commit 失败后的状态处理。 | 规定 commit/rollback 失败保守处理（latch/停机、不返回成功）；重启只读实际持久化状态；禁止同一 runRoot 重启；增加 commit error/模糊提交故障注入。 |
| R4-M05 | MEDIUM | §4.7.1 L494-495、L501、L517-522 | PID/network namespace 比对没有给出具体接口/字段（`ns/pid`、`NSpid`、`/proc/self/ns/net` 关联）；枚举中进程消失 ENOENT 是跳过还是 fail closed 未定义。 | 明确 namespace 比对接口与可见性检查；规定 ENOENT/PID 复用/zombie/空 fd 处理为 fail closed/re-scan；补测试。 |
| R4-M06 | MEDIUM/LOW | §4.3.1 L408；源码 `main.go:50` | `configSha256` 由 main 读取 config 文件字节，未保证与 `config.Load` 解析使用同一份原始字节/同一时刻；加载后被替换可能产生“哈希对应新文件、运行时配置为旧文件”的窗口。 | 一次读取 config 原始字节，校验权限/哈希后从同一字节解析或重读比对；文件变化则拒绝启动；与 R4-B01 canonical 路径/哈希统一。 |
| R4-M07 | MEDIUM | §13.2 AC-03/10/22/27/28/30；§4.8 L540 | AC-28 目标 PASS 列仍内嵌“fallback 不可用……AC-28 不得 PASS”自指表述；验收缺少路径 symlink/硬链接/TOCTOU/预存在零字节/状态重复行/INITIALIZING 无管理员恢复/扫描竞态 hidepid/跨 PID namespace/watcher 原子替换与失效/同 PID inode 不变/阻塞 HTTP-CDP 与异步回调取消的测试项。 | 将 AC-28 拆为事件 watcher 完整 PASS / fallback 仅阶段检查 UNKNOWN 两档；为 AC-03/10/22/25/27/28/30 增补上述具体可执行测试方法与预期 fail closed 结果。 |
| R4-L01 | LOW | §4.1.2、§4.8、§4.7.1；AC-03/27 | Chrome `--remote-debugging-port` 与 AI stub 监听端口未纳入同等级 socket 全持有者归属验证（Go/Vite 有，CDP/stub 仅 process/env 或启动前校验描述）；CDP 连接存在端口竞态。 | 对 CDP/stub 端口补充监听 inode 全持有者/Chrome PID 校验或明确信任边界与失败关闭；增加故障注入。 |
| R4-L02 | LOW | §14 L1113-1125 | 审查开始时设计 §14 所列 8 个未跟踪文件与工作区一致；本审查仅新增 R4 报告后工作区变 9 个未跟踪（设计未修改，按要求不更新 §14）。 | 记录现状即可；本报告 §10 给出前后状态。 |
| R4-L03 | LOW | §16.3 L1172-1191 | R3-B01/H01/H02 仍标“设计已修复（待复核）”，本轮复核证明未真正关闭/M 项部分修复；属闭环状态表述过时（不得修改设计，仅报告）。 | 下一轮设计修订时更新 R3 闭环状态并补对应测试/设计。 |

---

## 5. R3 问题关闭情况与 R2-03/04/05 保持性

### 5.1 R3-B01 / R3-H01 / R3-H02

| 原问题 | R4 判断 | 仍需满足的关闭条件 |
|---|---|---|
| **R3-B01** | **未关闭（FAIL）** | 修复 R4-B01（fresh DB fd/canonical 证明/pre-open TOCTOU/零字节/路径绑定）、R4-H02（恢复 CLOSED 一致性）、R4-M01/M02/M03（状态 schema/重复行/表缺失/fresh_bootstrap、禁止初始化激活、启动顺序）。空密码激活路径 `server.go:347-375` 的设计门禁已覆盖、旧库不自动 OPEN 已写，但整体仍依赖上述缺口修复；服务端实现仍 UNKNOWN。 |
| **R3-H01** | **部分关闭（FAIL）** | 已补全目标 PID 多 fd/全 PID FD 扫描/fork-dup 继承/权限 fail closed；仍需修复 R4-H01（可见 PID namespace 范围、hidepid/跨 namespace、扫描原子性与进程消失竞态）和 R4-M05（namespace 精确比对）。 |
| **R3-H02** | **部分关闭（FAIL）** | 已补 Vite 配置摘要/代理 identity/取消步骤；仍需修复 R4-H04（配置依赖/原子替换/watcher 健康/同 PID inode 保证）与 R4-H05（HTTP/CDP/页面异步/重试取消语义）。 |

### 5.2 R3-M01～M12、L01 对应关系

| 项 | R4 状态 | 说明 |
|---|---|---|
| R3-M01 | 已修复（设计） | §4.7.1 L501 stat starttime 整体第22字段/comm后 index 19 表述正确；实现测试 UNKNOWN。 |
| R3-M02 | **部分修复** | §4.7.1/§4.8 已加 Vite config/proxy 摘要与事件监控；覆盖范围/watcher 原子替换/失效/同 PID inode 保证仍缺陷（R4-H04）。 |
| R3-M03 | **部分修复** | §4.7.1 L494 已要求 namespace 比对；具体 PID namespace 接口/可见性/hidepid/ENOENT 规则未定义（R4-H01/M05）。 |
| R3-M04 | **部分修复** | §5.1.2 L620-623 明确 SQLite CAS/RowsAffected/不依赖 MaxOpenConns(1)；事务感知 DB 方法/DSN immediate/commit 未知未落地（R4-H03/M04）。 |
| R3-M05 | **部分修复** | OPEN 持久化后报告/状态时机已写；fresh path/零字节/TOCTOU 与 INITIALIZING 恢复 CLOSED 矛盾仍存在（R4-B01/H02）。 |
| R3-M06 | 已修复（设计）；实现 UNKNOWN | §5.1.2 L625-632 全分支（含空密码激活）前置门禁已写；但 Step B checklist“激活”措辞冲突（R4-M02），服务端实现仍 UNKNOWN。 |
| R3-M07 | **部分修复** | §4.8 L539-540 明确 watcher 所有权/fallback UNKNOWN；watcher 运行期死亡/事件丢失/同 PID 不保证仍缺（R4-H04/H05）。 |
| R3-M08 | 已修复（设计） | identity 精确字段统一，`capabilities`/`initState` 仅作为禁止别名出现；实现 UNKNOWN。 |
| R3-M09 | **部分修复** | §10.3 增加状态图/事务 failure flowchart、静态结构闭合；CLOSED 恢复语义矛盾（R4-H02），渲染器验证 UNKNOWN。 |
| R3-M10 | 已修复（设计） | AC-01～AC-30 顺序正确、无重复/缺失（脚本验证）。 |
| R3-M11 | 已修复（设计） | §14 在审查开始时 8 个未跟踪文件与工作区一致（R4 新增报告后为 9，设计未修改）。 |
| R3-M12 | 已修复（设计） | `/proc/net/tcp6` 及其他 IPv6 监听者 fail closed 已写入 §4.7/AC-03/AC-27；实现 UNKNOWN。 |
| R3-L01 | 已修复（设计） | 外部旧 config 重启旧 nonce 窗口已声明由 guard 检测/中止，残余 UNKNOWN。 |

### 5.3 R2-03 / R2-04 / R2-05 保持性

| 领域 | 结论 | 说明 |
|---|---|---|
| R2-03 资源隔离 | **保持 PASS（设计）** | §0.1/§3/§4.1/§4.2/§4.4/§4.5/§7 保留 runRoot/HOME/XDG/环境/进程组/严格清理/人工流程；Vite `node_modules/.vite` 未隔离已声明；当前实现 UNKNOWN。fresh-DB 路径安全缺口归 R4-01，不改写 R2-03 隔离设计结论。 |
| R2-04 Mode A/B | **保持 PASS（设计）** | Mode A Browser→Vite→proxy→Go（请求/响应经 Vite）、Mode B 同源 Go、先构建 dist（`embed.go:10`、`.gitignore:39`）、Vite/Go 独立 readiness、Mode B 无 DEV hooks（`App.vue:31-61`）均保留；运行期 Vite 配置/取消保证受 R4-H04/H05 影响，R2-04 原路径设计未被破坏；实现 UNKNOWN。 |
| R2-05 CI | **保持 PASS（设计）** | §8 独立三 job/构建顺序/缓存/失败产物脱敏/清理边界/无 CI 现状保持；对照 `go.mod` Go 1.25、frontend `pnpm build` 无冲突；当前无 CI 文件/实施 UNKNOWN。 |

---

## 6. AC-01～AC-30 逐项结论

> 以下逐项对应设计 §13.2 目标验收项；所有实施项当前均未实现/未执行（除源码事实/设计约束），结论区分设计覆盖与缺口。**当前源码状态为 FAIL/UNKNOWN，不得把设计目标写成 PASS。**

| ID | 验收摘要 | R4 结论 | 主要依据/缺口 |
|---|---|---|---|
| AC-01 | 仅访问临时 DB、不访问默认 `data/workbench.db` | **FAIL（设计受 R4-B01 路径绑定影响；实现 UNKNOWN）** | 设计有 config/preflight/HOME/dbPathHash；但 canonical 路径/fd 绑定/TOCTOU/零字节证明缺失，无法证明 DB 身份。 |
| AC-02 | 不触发邮件/定时任务/真实 AI 费用 | **PASS（设计覆盖）；实现 UNKNOWN** | 临时配置/环境清洗/日志断言/AI off 源码事实保留；local-stub 实现 UNKNOWN。 |
| AC-03 | 随机 loopback + socket↔PID 全持有者独立归属 + 实例身份 | **FAIL（设计缺口 R4-B01/H01/M05/M06；实现 UNKNOWN）** | 全搜索已写但可见 PID namespace/scan 竞态未解决；DB 路径/配置 hash 绑定不完整。 |
| AC-04 | 异常退出清理与不误杀 | **PASS（设计覆盖自动路径）；SIGKILL/脱离会话/崩机 UNKNOWN** | 严格归属/清理/人工流程保持；实现 UNKNOWN。 |
| AC-05 | 不污染长期运行 Workbench | **设计覆盖；受 R4-B01 路径/启动顺序缺口影响；实现 UNKNOWN** | HOME/runRoot 隔离保持；fresh DB/路径 canonical 未闭环。 |
| AC-06 | Phase R HTTP 只读 readiness 与 Phase I 初始化分离 | **设计覆盖；实现 UNKNOWN** | 阶段分离/R1-R7/门控保持；R4-M03 启动时序接入点未明确。 |
| AC-07 | PID/PGID 与严格清理顺序 | **设计覆盖；实现 UNKNOWN** | 严格多因子/TERM→KILL→wait/不误杀保持。 |
| AC-08 | 失败产物完整且脱敏 | **设计覆盖；实现 UNKNOWN** | preview.log/统一 scrubber/成功不保留保持。 |
| AC-09 | 成功自动清理 | **设计覆盖；实现 UNKNOWN** | runRoot 删除/无 artifacts 复制保持。 |
| AC-10 | 真实管理员初始化 + 登录 + 真实 token（含 fail-closed 状态） | **FAIL（设计缺口 R4-B01/H02/H03/M01/M02；实现 UNKNOWN）** | fresh proof/恢复不变量/事务感知 DB/激活措辞缺口；当前源码无守卫/状态机；空密码分支设计有门禁但未实现。 |
| AC-11 | 禁止假 token 与 fetch mock | **设计覆盖；实现/测试适配 UNKNOWN** | Mode A/B 真实请求与 DEV 钩子边界保持。 |
| AC-12 | 测试数据创建/清理 | **设计覆盖；实现 UNKNOWN** | 真实 API/runId/临时 DB 删除保持。 |
| AC-13 | 真实 `/api` 请求（含 `/api/pet/think` 边界） | **设计覆盖；off 源码 PASS；stub 实现 UNKNOWN** | 真实请求路径/off 回退保持。 |
| AC-14 | AI Mock 与真实服务边界清楚 | **设计覆盖；实现 UNKNOWN** | off 源码事实；local-stub loopback 强校验未实现。 |
| AC-15 | 真实业务事件影响桌宠 | **UNKNOWN（未实现/未验证）** | 场景设计存在；无真实后端测试。 |
| AC-16 | 生命周期验证（关闭/隐藏/路由/卸载） | **UNKNOWN（CDP 能力未验证）** | 设计场景/DOM/DEV 探针；页面可见性方法待实测。 |
| AC-17 | 不修改桌宠架构 | **PASS（设计约束）** | 不改变 PetLayer/Pet2D/RuntimeHost/Behavior/AI/FeatureFlags 边界。 |
| AC-18 | CI 三 job 可实施 | **FAIL（当前无 CI）/设计覆盖；实施 UNKNOWN** | 方案与 Go 1.25/pnpm build 一致；无 CI 文件。 |
| AC-19 | 不引入新浏览器框架/外部服务 | **PASS（设计约束）** | Chrome CDP + Python websockets；无 Playwright/Selenium/外部服务。 |
| AC-20 | 可重复运行结果一致 | **UNKNOWN（未实现/未验证）** | 需连续 2 次运行对比。 |
| AC-21 | identity v2 字段/请求绑定 | **设计字段一致（PASS 设计）；实现 UNKNOWN** | 字段列表精确无别名；R4-M06 configSha 时点待修；无实现。 |
| AC-22 | 初始化状态机、原子临界区与并发安全 | **FAIL（设计缺口 R4-B01/H02/H03/M01/M02/M04；实现 UNKNOWN）** | fresh 证明/恢复 CLOSED/事务接口/CAS immediate/状态表约束未闭环。 |
| AC-23 | Mode A 构建/代理/就绪准确 | **FAIL（设计缺口 R4-H04；当前无实现）** | 路径/构建/独立 readiness 设计保持；Vite 配置 watcher/同 PID 代理运行期检测不足。 |
| AC-24 | Mode B 同源 embed smoke 边界 | **FAIL（当前无实现）/设计覆盖；实施 UNKNOWN** | Go embed 同源、无 Vite、无 DEV hooks、smoke 清单完整；未实现。 |
| AC-25 | HOME/配置回退/路径/日志隔离 | **FAIL（设计缺口 R4-B01/M03/M06；当前无实现）** | 隔离/预检保持；fresh pre-open/规范路径/配置读取时点未闭环。 |
| AC-26 | PGID/SIGKILL/脱离会话边界如实管理 | **FAIL（现状无保障）/设计边界诚实；实现 UNKNOWN** | 明确无保证与人工流程；未实现验证。 |
| AC-27 | Linux `/proc` socket↔PID 全持有者验证 | **FAIL（设计缺口 R4-H01/M05；当前无实现）** | 扫描可见 PID 集合/非原子竞态/namespace 比对不完整；实现 UNKNOWN。 |
| AC-28 | 运行期身份守卫（Vite 配置/内部重启/阻塞取消） | **FAIL（设计缺口 R4-H04/H05/M07；当前无实现）** | watcher 覆盖/原子替换/健康/同 PID inode 保证与 HTTP/CDP/异步取消不足；fallback 验收口径待拆分。 |
| AC-29 | 威胁模型/信任边界与 nonce/runId 可见性 | **设计覆盖（PASS 设计）；实现 UNKNOWN** | 六类威胁/同 UID-root 边界/nonce/runId 说明统一；外部旧 config 重启窗口已声明。 |
| AC-30 | Mode A 代理目标与 Mode B origin 验证 | **FAIL（运行期 Vite 配置/重启保证不足 R4-H04；实现 UNKNOWN）** | Mode A env/代理 identity 与 Mode B origin 设计保持；运行期配置/watcher/inode 独立证明不足。 |

**验收矩阵完整性**：AC-01～AC-30 共 30 项、无重复/缺失、顺序正确；R4 新增风险对应的具体测试缺口见 R4-M07。

---

## 7. Mermaid 静态检查与渲染检查

### 7.1 静态检查

- 审查脚本核对设计文档：**6 个 Mermaid 代码块**，围栏总数 **18 条（9 对）**，全部成对闭合；无替换字符；6 个 Mermaid 块（L160-189 架构、L855-905 启动/就绪/初始化、L909-947 执行、L951-967 状态机、L969-989 事务/失败 flowchart、L996-1022 清理）的 `subgraph/alt/opt/loop/end` 嵌套深度均为 **0**。
- **静态结构检查结果：PASS（仅围栏闭合与结构深度）**；正文关键路径与图基本同步：Mode A 请求/响应经 Vite、Mode B 同源 Go、Phase R/I 分离、socket 全持有者/namespace/IdentityGuard/状态门控/清理步骤/依赖与严格归属均已出现；身份字段名为精确字段，无 `capabilities`/`initState` 正向别名。
- **静态检查发现的图示语义问题**：§10.3 `stateDiagram-v2`/`flowchart` 与 §5.1.2 一样，把无管理员/组织的 INITIALIZING 恢复为 CLOSED 后继续提供 CLOSED identity（R4-H02），与 L598/L611 CLOSED 数据不变量冲突；Vite watcher 原子替换/失效、可见 PID namespace 边界、扫描竞态及取消 epoch 未在图中/正文完整表达（R4-H01/H04/H05）。

### 7.2 渲染检查

- 本机**未安装 `mmdc`/Mermaid 渲染器**；未进行渲染级语法验证。**渲染验证结论：UNKNOWN（不得标 PASS）**。设计要求已声明渲染验证 UNKNOWN，符合静态/渲染区分要求。

---

## 8. 总体结论与下一阶段准入

### 8.1 最终结论

**总体结论：FAIL。** 存在 1 项 BLOCKER（R4-B01）与 5 项 HIGH（R4-H01～H05），且 R3-B01/R3-H01/R3-H02 未真正关闭；原因如下：

1. **Fresh DB 判定/路径绑定不可信**：预打开路径存在性/零字节检查未绑定 canonical/fd 文件身份与 TOCTOU 防护，不能可靠证明 fresh 空库，可能写错 DB/绕过 fail-closed 初始化前提（R4-B01）。
2. **初始化恢复状态自相矛盾**：INITIALIZING 无管理员恢复 CLOSED 与 CLOSED 必须有管理员/组织不变量冲突（R4-H02）。
3. **Step B 事务不可验证**：当前 DB 用户/组织函数独立使用 `d.conn`，DSN 未配置 immediate 事务，设计未定义事务 API/commit 未知处理（R4-H03/M04）。
4. **socket 全持有者证明范围不完整**：可见 PID namespace/PID 集合不等于全部系统持有者，hidepid/跨 namespace 与非原子扫描竞态未解决（R4-H01/M05）。
5. **IdentityGuard Vite watcher/同 PID/取消不足**：配置依赖与 watcher 原子替换/失效/同 PID inode 不保证；HTTP/CDP/页面异步请求与重试取消缺少强制机制与 epoch（R4-H04/H05）。

### 8.2 逐项结论汇总

| 项目 | 结论 |
|---|---|
| R4-01 | **FAIL** |
| R4-02 | **FAIL** |
| R4-03 | **FAIL** |
| R4-04 | **FAIL** |
| R4-05 | **PASS（设计保持；实现 UNKNOWN；附 M06/L01）** |
| R4-06 | **FAIL** |
| R3-B01 | **未关闭（FAIL）** |
| R3-H01 | **部分关闭（FAIL）** |
| R3-H02 | **部分关闭（FAIL）** |
| R2-03 / R2-04 / R2-05 | **保持 PASS（设计层面；实现 UNKNOWN）** |
| 总体 | **FAIL** |

### 8.3 准入条件（当前均未满足，本轮不授权实施）

- 必须先修订设计并重新独立审查，满足：关闭 R4-B01/H01/H02/H03/H04/H05 及 R4-M01～M07；使 R3-B01/H01/H02 真正关闭；R4-01～R4-06 无 BLOCKER/HIGH、关键安全边界证据充分；AC-01～AC-30 判据可实际执行且覆盖新边界测试；Mermaid 渲染（或明确标注 UNKNOWN 但不作为 PASS）与正文一致。
- **当前不得进入 Stage 10.1A-3，也不得直接进入实现**；先完成设计修订、独立复审及 Phase 0 服务端最小能力实现/验收（server.host、identity v2、初始化 fail-closed 状态机/事务、全持有者/IdentityGuard 等）。所有实现状态仍标 UNKNOWN，不得用本报告替代实现/测试证据。

---

## 9. 关键源码证据与文档定位

| 证据 | 文件与位置 | 观察/用途 |
|---|---|---|
| `/api/set-password` 空密码激活/首管理员分支 | `internal/server/server.go:321-420`（`:347-375` 激活/改密 + `respondLogin`；`:378-419` 首管理员 `HasAnyUser`/可选 `setupToken`/`EnsureOrg` + `UpsertUserWithEmail`） | 证明当前源码存在免旧密码激活分支且初始化步骤非事务；R4-M02/R4-H03/R3-B01 事实依据。 |
| 公开路由与鉴权 | `internal/server/routes.go:24-40`、`:157+`；`server.go:280-283` | 公开仅 login/set-password/share；admin 路由走 `auth`；登录拒绝空密码；未发现其他公开管理员创建入口（设计门禁需实现）。 |
| 用户/组织创建非事务 | `internal/db/users.go:117-123`（EnsureOrg）、`:177-188`（UpsertUserWithEmail）、`:501-534`（CreateUser）、`:327`（HasAnyUser）、`:260`（FindUserByEmail） | 全部使用 `d.conn`/多个独立调用，无 `*sql.Tx`/querier 变体；Step B 当前源码不能参与同一事务。 |
| DB open/migrate/连接 | `internal/db/db.go:136-160` | `sql.Open("sqlite3", DSN)` 无 `_txlock=immediate`；`SetMaxOpenConns(1)`；`migrate`/`markInterruptedRuns` 在 `Open` 内执行；无 init 状态表/守卫。 |
| 启动顺序/绑定 | `cmd/workbench/main.go:50,58-78,95,102-113` | config.Load → ResolvePath → MkdirAll → db.Open → LoadOrCreateSecret（写 DB/static）→ server.New → 日志/`app.Run` 绑定 `:<port>`；无 pre-open fresh 证明/guard bootstrap；与 R4-B01/M03 相关。 |
| Vite 代理配置 | `frontend/vite.config.ts:1-4,56,69-78` | `API_TARGET = process.env.VITE_API_TARGET \|\| 'http://localhost:8001'`；`/api` proxy target API_TARGET；当前仅标准/插件 import，无本地代理配置文件；配置依赖/env 覆盖与 watcher 设计缺口见 R4-H04。 |
| 构建/embed/DEV | `embed.go:10`、`.gitignore:39`、`frontend/src/App.vue:31-61`、`go.mod:3`、`frontend/package.json:6-11` | Mode A/B 均需 dist；Go 1.25 与设计 CI 一致；Mode B 无 DEV 钩子；构建/pnpm build 与设计一致。 |
| 设计关键行 | `STAGE10_1A_2_E2E_HARNESS_DESIGN.md` L407-408、L417-422、L487-510、L536-566、L584-632、L949-1022、L1078-1109、L1113-1125、L1172-1191 | 对应字段/全持有者/guard/状态机/恢复/AC/Mermaid/§14/§16.3 的引用依据。 |

---

## 10. Git 分支、HEAD 与工作区状态（审查前后）

- 分支：`main`；HEAD：`9bb61b3`（`feat(pet): 完成阶段 9.2B 2D 桌宠与按需快照刷新验收`，2026-12-17 17:56:06 +0800）。
- 审查前工作区（无已跟踪修改，8 个未跟踪文件；与设计 §14 所列一致）：
  - `?? frontend/src/pet2d/docs/1.md`
  - `?? frontend/src/pet2d/docs/STAGE10_1A_1_TEST_INFRASTRUCTURE_INVESTIGATION.md`
  - `?? frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_DESIGN.md`（未修改）
  - `?? frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW.md`
  - `?? frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW_R2.md`
  - `?? frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW_R3.md`
  - `?? frontend/src/pet2d/docs/STAGE10_PRODUCT_AND_ARCHITECTURE_ROADMAP.md`
  - `?? frontend/src/pet2d/docs/STAGE10_ROADMAP_FINAL_REVIEW_REPORT.md`
- 审查后工作区（仅新增本 R4 报告；无已跟踪修改，9 个未跟踪文件）：
  - 上述 8 个文件保持未修改 + `?? frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW_R4.md`（本审查唯一新增）。
- 设计文档/历史报告未被本审查修改：设计 1195 行/SHA-256 `a5140ba9762ab183a330e2551c51b0e04690bb23815df4d2c56f6dbcf07cff81`；R1/R2/R3 哈希见 §1；仅新增 R4 文件。未修改源码、测试、配置、依赖或 CI；未新增 Harness 脚本/测试；未启动/停止服务；未访问/修改数据库；未安装依赖；未执行 Git add/commit/push；未部署；未开始 Stage 10.1A-3。

---

## 11. 声明

本次为第四轮独立只读设计审查；**仅新增 `frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW_R4.md`**，未修改设计文档、R1/R2/R3 报告、源码、测试、配置、依赖或 CI。未修复任何问题，未实施 Harness，未进入 Stage 10.1A-3；完成后停止，等待验收。
