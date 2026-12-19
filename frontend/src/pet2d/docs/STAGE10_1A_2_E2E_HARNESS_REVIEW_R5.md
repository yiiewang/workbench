# 阶段 10.1A-2：E2E Harness 设计第五轮独立审查报告（R5）

> 审查日期：2026-12-18。
> 项目路径：`/data/workspace/tmp/workbench`。
> 被审查设计：`frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_DESIGN.md`（1335 行，SHA-256 `a34779ef19525db51db65043adb6968d289beb5128181735b0f9e98244de3c1c`）。
> 前轮报告：`frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW_R4.md`（359 行，SHA-256 `9b3c3414a56c14f57b013c096faa10f79bb8b7123c0d06488f1f18cdecdc28d4`）。
> 审查方式：只读核对设计正文、接口/伪代码、状态机、AC、Mermaid、当前源码与本地 Go module 缓存中的 SQLite 驱动源码；未修改设计或任何既有报告，未修改源码/测试/配置/依赖/CI，未启动/停止服务，未访问/修改数据库，未安装依赖，未执行 Git add/commit/push，未部署，未进入 Stage 10.1A-3。仅新增本 R5 报告。
> 判定规则：`PASS` = 设计在该审查项上逻辑完整且证据充分；`FAIL` = 存在 BLOCKER/HIGH 或明确的设计缺口；`UNKNOWN` = 实现/运行环境无法由当前源码/文档验证。实现能力不因设计文本而记为 PASS。

---

## 1. 审查范围与方法

- 逐段阅读设计：§0～§5（L1-785）、§6～§8（L787-927）、§9（L929-941）、§10 全部 7 个 Mermaid 块（L943-1141）、§11～§14（L1143-1243）、§15～§16.4（L1247-1335）。
- 只读核对关键源码：
  - `internal/db/db.go:136-202`（`Open` 的 DSN、迁移、`markInterruptedRuns` 及其 SQL）；
  - `internal/db/users.go:117-134,170-212,255-290,495-540`（`EnsureOrg`/`UpsertUserWithEmail`/`CreateUser` 等现有方法使用 `d.conn`）；
  - `internal/server/server.go:55-120,321-420`、`internal/server/routes.go:29-46`、`internal/server/middleware.go:98-105`；
  - `cmd/workbench/main.go:45-115`、`internal/config/config.go:324-398,488-530,618-635`；
  - `frontend/vite.config.ts:1-100`、`go.mod:1-14`；
  - 本地 Go module 缓存 `github.com/mattn/go-sqlite3@v1.14.53/sqlite3.go` 的 DSN/flags/PRAGMA 实现（见 §3.1 证据）。
- 静态检查：7 个 Mermaid 块、20 条围栏全部闭合，块内 `alt/opt/loop/subgraph/end` 深度均为 0，全文替换字符 0，AC-01～AC-30 顺序完整；表格列数检查 0 异常。`mmdc` 未安装，渲染验证为 `UNKNOWN`。
- 未根据 R5 修订报告自述作结论；设计中的实现前置均按当前源码事实标 `UNKNOWN`。

---

## 2. 总体结论

### 2.1 最终结论

**FAIL（0 BLOCKER、3 HIGH、8 MEDIUM、3 LOW）。不批准进入 Stage 10.1A-3；不授权实施。**

R5 在 `BROKEN` 状态、禁止 `INITIALIZING→CLOSED`、DBTX 事务 API、隔离环境/稳定双扫、Vite 冻结配置/实例 token、取消状态机/`OUTCOME_UNKNOWN` 等方向有实质改进，但仍有以下阻断性设计缺口：

1. **R5-H01（HIGH，R5-01）**：`OpenVerified` 的“以 `mode=rw` 无创建打开 SQLite、身份复核前不写入”与当前实际 `mattn/go-sqlite3` 驱动/落库 DSN 不匹配：驱动始终向 SQLite 传入 `SQLITE_OPEN_CREATE`，非 `file:` DSN 会剥离查询参数；当前 DSN 的 `_journal_mode=WAL` 在连接建立时即执行 PRAGMA，可能在开库后身份复核前创建 WAL/SHM 或修改/切换错误文件的日志模式。
2. **R5-H02（HIGH，R5-01）**：Harness 的独立 DB fd 复核只要求 Go `/proc/<pid>/fd`“至少一个” fd 匹配预期 dev/ino/路径；Go 本身长期保留预打开 watchdog fd，因此即使 SQLite 实际 fd 未正确打开/已替换，独立复核也可能被 watchdog fd 满足；`/proc/self/fd`“额外 fd”无法独立证明归属 SQLite 连接。
3. **R5-H03（HIGH，R5-01/R5-02）**：设计的启动顺序是先开库/身份验证 → **迁移** → 状态验证，但当前 `db.Open` 还在迁移后执行 `markInterruptedRuns()`，对 `job_runs`/`pipeline_runs`/`ai_runs`/`schedule_triggers` 做业务表 UPDATE；设计未把该写入移到状态验证之后，导致状态缺失/损坏/旧库/BROKEN 的 fail-closed 判定前可能已修改数据库。

### 2.2 分级汇总

| 级别 | 数量 | 编号 |
|---|---|---|
| **BLOCKER** | **0** | — |
| **HIGH** | **3** | R5-H01、R5-H02、R5-H03 |
| **MEDIUM** | **8** | R5-M01～R5-M08 |
| **LOW** | **3** | R5-L01～R5-L03 |

### 2.3 分项结论表

| 审查项 | 结论 | 关键依据 |
|---|---|---|
| R5-01 Fresh DB 创建与身份绑定 | **FAIL** | R5-H01/H02/H03、R5-M01/M02、§0.1 L58 与 §5.1.2.2 既有 OPEN/CLOSED 语义不一致 |
| R5-02 初始化状态机与崩溃恢复 | **FAIL** | 状态机/BROKEN 方向基本正确，但 R5-H03 启动顺序、R5-M03 CLOSED 完整性契约未闭环；R5-M08 |
| R5-03 事务感知 DB API | **PASS（设计主体；实现 UNKNOWN）** | `_txlock=immediate` 经本地驱动源码验证支持；DBTX/唯一所有者/Step A/B/CAS/提交未知设计成立；附 R5-M04 API 声明一致性 |
| R5-04 Linux socket 归属证明 | **PASS（设计边界；实现/环境证明 UNKNOWN）** | 已明确隔离环境与可见 PID namespace 范围、稳定双扫、全部端口、残余风险；附 R5-M05 隐藏 PID namespace/Chrome CDP 多进程可执行性 |
| R5-05 Vite 配置与代理身份验证 | **FAIL** | 设计与发现依赖/冻结配置/路由/实例 token/watcher 框架，但 R5-M06 的静态追踪不可检测动态/插件副作用、watcher 活性无心跳、路由覆盖非闭合清单、`/vite-identity` nonce 校验未定义；与 §0.1 L44 fallback 冲突（R5-M08） |
| R5-06 取消状态机与 OUTCOME_UNKNOWN | **PASS（设计主体；实现 UNKNOWN）** | 不可逆状态机、epoch 拒绝、阻塞 HTTP/页面 JS/CDP 断开、强制 Chrome、OUTCOME_UNKNOWN 禁用重试/复用、严格清理边界基本覆盖；附 R5-M07 PGID/清理失败残余 |
| R4-M01～M07、R4-L01 | 部分关闭（见 §5） | M03/M07 未完全关闭；其余设计主体关闭、实现 UNKNOWN |

---

## 3. BLOCKER / HIGH / MEDIUM / LOW 详细发现

### 3.1 R5-H01（HIGH）：`mode=rw` 无创建与“身份复核前不写库”无法由当前驱动/DSN 保证

**证据（设计）**：
- §5.1.2.1 L630-631 要求 Go 以无创建方式 `open(O_RDWR, O_NOFOLLOW)` 打开 Harness 创建的空 `test.db`，再“以 `mode=rw`（**不创建**）DSN 打开 SQLite”，并称“完成身份复核前不得执行迁移/业务写入”。
- §5.1.2.3 L720 把迁移放在开库/身份验证之后；§0.1 L58 也宣称“以无创建方式打开并要求实际 SQLite 连接 fd 一致”。

**证据（源码/依赖，只读）**：
- 当前 `internal/db/db.go:146` 的 DSN 是：`fmt.Sprintf("%s?_journal_mode=WAL&_busy_timeout=%d&_foreign_keys=on", dbPath, ...)`；不是 `file:` URI，且包含 `_journal_mode=WAL`。
- `go.mod:9` 使用 `github.com/mattn/go-sqlite3 v1.14.53`；本地 module 源码 `.../go-sqlite3@v1.14.53/sqlite3.go`：
  - `:1762-1764`：若 DSN 不以 `file:` 开头，驱动直接 `dsn = dsn[:pos]` 剥离 `?` 后查询参数。因此按当前 DSN 风格追加 `mode=rw` **不会传给 SQLite**。
  - `:1775-1776`：驱动调用 `_sqlite3_open_v2` 时始终 OR 上 `SQLITE_OPEN_READWRITE|SQLITE_OPEN_CREATE`；不通过 `file:` URI + 驱动/ SQLite 行为验证，不能以 `mode=rw` 字面证明“禁止创建”。
  - `:2029`：连接初始化时若配置 `_journal_mode`，驱动执行 `PRAGMA journal_mode = <mode>;`；该操作发生在 SQLite 连接建立过程中，即设计进行 `PRAGMA database_list`/`/proc/self/fd` 身份复核**之前**，可能创建/切换 WAL/SHM 并修改数据库头。
  - `:1459-1469`：`_txlock=immediate` 确实被驱动支持（该点与 R5-03 相符；与本节 `mode=rw`/`_journal_mode` 问题不同）。

**影响**：若实现按当前 DSN 追加 `mode=rw`（无 `file:`），SQLite 仍带 CREATE 且执行 WAL pragma；若路径在预打开与 SQLite 打开之间被替换/消失，SQLite 可能先创建/修改错误文件或 WAL/SHM，之后才被身份复核拒绝。设计“完成身份复核前不得执行迁移/业务写入”不能覆盖 SQLite 自身 open 阶段的 PRAGMA 写入，放宽了 R5-01 的“先验证后写入”目标。

**建议**：
1. 在设计中明确 OpenVerified 使用 `file:` URI（对规范路径做百分号编码）+ `mode=rw` + `_txlock=immediate`，或改用支持无创建标志/可控 fd 的打开路径；Phase 0 必须验证缺失路径不会创建文件、替换路径会失败，并记录测试证据。
2. 身份验证阶段禁止 `_journal_mode=WAL`/`_foreign_keys` 等可能写入的 PRAGMA；先以最小只读/无副作用方式验证实际 fd 与 `PRAGMA database_list`，验证通过后才切换 WAL/SHM；明确禁止在验证前任何迁移、`markInterruptedRuns`、业务写入或 WAL 写入。
3. 将 WAL/SHM 生成时点移到“已验证连接”之后并在 AC 中增加对应故障注入（缺失/替换/只读/预存在 WAL）。

### 3.2 R5-H02（HIGH）：Harness 独立 DB fd 复核可被预打开 watchdog fd 满足，未证明 SQLite 实际 fd

**证据（设计）**：
- §5.1.2.1 L630：Go 以 `open(O_RDWR, O_NOFOLLOW)` 打开后“**持有该已验证 fd 并加独占 advisory 锁（进程生命周期内保持）**”。
- L631：Go 自检通过 `/proc/self/fd` 检查“存在额外打开 fd 指向同一 `(st_dev,st_ino)` 且路径规范一致（仅 watchdog fd 不算；SQLite 连接实际 fd 必须匹配）”。
- L633：Harness 独立复核仅要求读取 Go `/proc/<goPid>/fd`，“要求**至少一个**打开 fd 的 `st_dev/st_ino` 等于 Harness 创建记录且 link 指向规范 `<runRoot>/data/test.db`”。

**影响**：
- Go 预打开 watchdog fd 始终指向正确 inode；即使 SQLite 实际连接因驱动/实现错误打开了其他文件（或未打开），Harness 的“至少一个 fd”独立检查仍会通过。该独立证据与服务器自检不是独立的两条链。
- Go 侧 `/proc/self/fd` 的“额外 fd”仅按 inode 匹配，无法从操作系统接口证明该额外 fd 属于 `*sql.DB`/`*sql.Tx` 连接；也没有定义 SQLite 连接空闲回收/重连/FD 复用时的检查窗口与归属验证。`PRAGMA database_list` 只返回路径字符串，不返回 inode。
- R5-01 要求“通过 `/proc/self/fd`、`PRAGMA database_list` 和 Harness 独立复核实际 DB fd 的方案是否真实可行”。

**建议**：
- 明确 Harness 独立检查要求：识别 Go 进程打开的 DB fd 数量/角色，至少验证 SQLite 连接 fd 与 watchdog fd 同时存在且唯一归属（或 Go 在 SQLite 打开后关闭 watchdog fd、保留可验证的 SQLite fd/连接句柄），拒绝仅 watchdog fd 满足。
- Go 侧通过驱动可控接口（如 `sql.Conn.Raw`/专用打开封装/受控 `sqlite3` fd 获取）或关闭预打开 fd 后重新按 fd 身份扫描，明确如何将额外 fd 与 SQLite 连接关联、连接池重连后的复核时机；增加“SQLite 实际打开错误文件但 watchdog fd 正确”故障注入，Harness 必须失败。
- 避免仅以“至少一个 fd”作为独立判据；更新 §4.3.2 R2、§5.1.2.1 与 AC-01/03/10/22。

### 3.3 R5-H03（HIGH）：启动迁移与当前 `markInterruptedRuns()` 业务写入发生在状态验证之前

**证据（设计）**：
- §5.1.2.3 L720 的启动顺序：Harness 创建 DB/config → Go 读 config → 校验/打开 DB fd 身份（SQLite 打开后、**迁移前**）→ **执行迁移（bootstrap 空库表创建）** → 在 secret/`server.New`/“任何写业务/secret”之前执行状态判定/OPEN/BROKEN/CLOSED 校验。
- §5.1.2.2 L650 要求状态未知/损坏/读取失败/表缺失等 fail closed 且“不静默修复”；L645-648 要求 INITIALIZING/数据不一致转 BROKEN/fail closed。
- 设计 L720 只提“迁移”，没有提到当前 `db.Open` 内的 `markInterruptedRuns()`；§1 L112 仅列它作为现状事实。

**证据（源码）**：
- `internal/db/db.go:153-160`：`Open` 在 `migrate()` 后立即调用 `d.markInterruptedRuns()`。
- `internal/db/db.go:168-198`：该方法执行 `UPDATE job_runs SET status='error: interrupted'...`、`UPDATE pipeline_runs SET status='failed'...`、`UPDATE ai_runs SET status='failed'...`、`UPDATE schedule_triggers SET last_status='error: interrupted'...`，是业务表写入，并非迁移/元数据。
- `migrate()` 自身也会在状态验证前改变 schema/迁移表；对“状态缺失/损坏/旧库/BROKEN/部分数据”的 guard 启用 DB，设计尚未证明这些写入不会先发生。

**影响**：状态验证/ fail closed 之前已对数据库执行业务表 UPDATE 或 schema 迁移；若 DB 状态损坏、部分初始化或不应接受的旧库，仍会先修改数据，削弱“状态未知/损坏不静默修复”和 fail-closed 启动要求；若 `markInterruptedRuns` 在 BROKEN/CLOSED 不完整 DB 上执行，还可能掩盖部分数据判定。

**建议**：
- 拆分并明确 `OpenVerified` → 只读/无写入状态探测（或必要时仅对 Harness-created 空库做受控迁移）→ 状态判定 → 仅合法 OPEN/CLOSED 后再执行 `migrate` 业务 schema？/`markInterruptedRuns`/secret/业务初始化；若迁移必须先于状态表读取，必须保证迁移仅创建元数据/状态表且不修改业务数据，并将 `markInterruptedRuns` 明确移动到状态验证通过之后。
- 明确禁止 `db.Open` 现有组合路径在 guard 启用启动中被直接调用；增加故障注入：状态缺失/损坏/INITIALIZING/BROKEN + 预置 `job_runs.running` → 断言业务表未被修改。
- 更新 §5.1.2.3、§5.1.3、§9 安全证明 6、AC-22 与启动 Mermaid。

### 3.4 MEDIUM 发现

| ID | 级别 | 位置/证据 | 问题与影响 | 建议 |
|---|---|---|---|---|
| **R5-M01** | MEDIUM | 设计 L629-631；§4.7 | Go 开库只做规范字符串检查 + `open(O_RDWR, O_NOFOLLOW)`（`O_NOFOLLOW` 仅保护最后一段路径），未绑定父目录 dirfd/`openat2`/`RESOLVE_NO_SYMLINKS` 等；父目录在路径检查与 open 间被替换的 TOCTOU 未由 fd 层消除（恶意同 UID 虽不在威胁模型，但“父目录/路径替换”是 R5-01 明确要求）。WAL/SHM 路径校验同样只基于字符串/目录。 | 给出父目录 fd 建立/传递与不跟随符号链接的打开方式（如 `openat` 逐级/`openat2`），验证父目录身份；将未被 fd 绑定消除的父目录 TOCTOU 列入残余风险并加测试。 |
| **R5-M02** | MEDIUM | 设计 L632 | WAL/SHM 绑定仅检查“常规文件、nlink=1、同 UID、非 symlink、同目录”；没有记录/复核 WAL/SHM 的 `(dev,ino)`、文件权限（如 0600）、`PRAGMA journal_mode=wal` 实际生效及与已验证 DB 连接/实例的绑定；有效既有 OPEN/CLOSED 重启时允许 WAL/SHM 已存在，未定义与 DB 身份的交叉验证。 | 明确 WAL/SHM 生成/删除生命周期、权限、dev/ino 记录或验证、`PRAGMA journal_mode`/连接归属校验；fresh 启动前不存在与既有 DB 重启区分；增加预存在/替换/硬链接 WAL/SHM 故障注入。 |
| **R5-M03** | MEDIUM | 设计 L644、L648、L676、L561、L987、L991、L754 | CLOSED 完整性验证只有高层文字与 `ValidateClosedInitTx` 注释（“至少一个 admin + 初始 org/成员关系完整”）；状态表不保存初始组织/管理员标识，未定义“初始组织/有效成员/平台管理员/无部分残留”的精确 SQL 与不变量。Harness identity JSON 不含管理员/组织字段，但 §10.1 guard L987 与 §5.1.4 L754 要求验证管理员/组织/状态完整，未给出实际接口或只读检查契约。 | 明确 CLOSED 完整性的可执行 SQL/不变量（管理员角色/有效性/初始组织归属/成员关系/无部分数据），说明初始组织如何识别；补充服务端只读验证接口或明确由哪一侧只读核验、失败关闭；同步 AC-10/22。 |
| **R5-M04** | MEDIUM | 设计 L663-677、L680、L685、L707 | `DBTX` 接口声明列表没有 `EmailTakenTx`/`FindUserIDByNameTx`，但 `CreateUserTx` 注释声明依赖它们（`:673`）；伪代码 Step A/B 使用 `tx.Commit()`（`:692/707`），而设计允许通过 `*sql.Conn` 手工事务（`:680`），两种事务所有者的 API/错误语义未完全统一；`EnsureOrgTx`/`CreateUserTx` 之间链式调用需逐项列出。 | 明确完整方法清单（包含 EmailTakenTx/FindUserIDByNameTx 或直接内联实现）、统一事务所有者接口与 Commit/Rollback 错误语义，禁止未声明 helper 使用 `d.conn`。 |
| **R5-M05** | MEDIUM | 设计 L493-495、L507-509、L522；§4.6 | 设计承认“其他 PID namespace/隐藏进程不能证明”，但没有可执行检测手段证明不存在其他 PID namespace 共享同一 netns；仅能扫描自身 PID namespace 的 `/proc`，专用 VM/容器独占前提依赖环境假设而非 Harness 可验证证据。Chrome CDP 多进程“显式记录允许的 Chrome 同 runId 进程关系并通过完整验证”没有定义允许集合的推导/校验规则（父子关系、UID/namespace/environ/命令行/启动时间、哪些 child PID 可持有 CDP 端口）。 | 明确环境前提的验证责任（VM/容器 runner/外部断言）与无法验证时的 UNSUPPORTED；为 Chrome CDP 允许多进程定义可执行白名单推导与校验规则，无法证明时强制仅主 PID/fail closed；将残余不可见 namespace 标记 UNKNOWN 并保留测试。 |
| **R5-M06** | MEDIUM | 设计 L569-580、L574、L576；源码 `internal/server/middleware.go:98-105` | Q1：依赖清单通过 esbuild/Node loader 启动前静态追踪；运行时惰性 `fs` 读取/动态 import/插件请求期副作用可能未在清单中，设计仅“出现动态不确定读取→UNKNOWN/UNSUPPORTED”，缺乏运行时强制/检测机制。Q2：watcher 仅监控线程/进程存活、溢出/错误，没有事件处理心跳/延迟上限/一次处理确认；线程挂起但存活时无法证明可靠。Q3：`/vite-identity` 要求 `X-E2E-Nonce` 头，但设计未定义 Vite 插件如何校验其值（nonce 不应泄露到浏览器/普通环境，设计只给 Harness 内存/Go 临时 config）；若仅检查头存在，非绑定请求可满足。Q4：路由清单写“按 Go 路由表/测试场景列出……等前缀”，没有权威/自动完备枚举；“无副作用 OPTIONS”对任意 `/api/` 路径会被 `middleware.go:98-105` 的 CORS 中间件直接返回 204，不能证明具体路由映射。Q5：冻结配置文件在 L572 记录 SHA-256，但 L578 watcher 清单未明确包含冻结文件（依赖 guard L579 重算）。 | 为动态/插件副作用定义运行时约束或拒绝不可静态证明的插件；watcher 增加心跳/处理截止与父目录清单含冻结文件；明确 Vite 如何验证 `X-E2E-Nonce`（或仅声明存在性校验并调整要求）；以 Go 路由元数据/自动路由清单生成覆盖全部 E2E `/api/*` 方法与路径，增加无副作用 route-probe 契约与测试。 |
| **R5-M07** | MEDIUM | 设计 L368-375、L441-443、L591、L599、L1121 | `killpg(pgid)` 前严格判据只验证直接子进程/leader 的 PID/starttime/runId/role/cmdline；未逐成员验证 PGID 内全部进程（非恶意情形下通常只有同一 session/Chrome 子进程，但“只终止经过验证的进程”的字面要求未闭合）。`DESTROYED` 标为“CLEANUP 完成/不可恢复失败”，并会删除 runRoot；若残留进程/服务端仍在执行，删除 runRoot 后仍可能运行，报告必须明确 CLEANUP_FAILED/残余而非安全终止。 | 明确 PGID 成员枚举与逐成员验证，或改为按已验证 PID 逐个终止；将“清理不可恢复失败”与 `DESTROYED` 成功终止区分，输出 CLEANUP_FAILED/suspect，禁止声称服务端/页面已停止；补测试。 |
| **R5-M08** | MEDIUM | 设计 §0.1 L44 vs §4.8.1 L580、AC-28 L1224；§0.1 L58 vs §5.1.2.2 L643-644 | Q1：§0.1 仍写 Vite 监控“（事件驱动文件监控**或关键阶段+写前校验**）”，与 §4.8.1/AC-28“watcher 不可靠则 preflight fail closed/运行期取消、不得 PASS”冲突（R4-M07 未完全关闭）。Q2：§0.1 L58 写 Go 开库前校验“**大小 0**”未限定 fresh 候选，与 §5.1.2.2 接受有效既有 OPEN/CLOSED（迁移后大小>0）矛盾。 | 统一 fallback 口径为“watcher 不可靠不得 PASS/Mode A preflight fail closed”；将“大小 0”限定为 fresh bootstrap 候选，既有合法 DB 允许非零 size 并仅以身份/状态/数据一致性判定；同步 AC。 |

### 3.5 LOW 发现

| ID | 证据 | 问题 | 建议 |
|---|---|---|---|
| **R5-L01** | 设计 L554 引用“取消状态机（§4.8.3）”；实际仅存在 §4.8.1（L566）、§4.8.2（L583） | 章节引用悬空；`§4.8.3` 不存在。 | 改引用为 §4.8.2；全文交叉引用检查。 |
| **R5-L02** | 设计 L1233-1234 声称 9 个未跟踪文件含 `?? frontend/src/pet2d/docs/1.md`；实际审查前 `git status --porcelain=v1` 仅 8 个未跟踪文件且 `frontend/src/pet2d/docs/1.md` 不存在（`ls` 失败）；L1308 R3-M11 也写“8 个（含 1.md）” | §14 工作区描述与实际不符，文档维护问题；不影响设计安全结论。 | 下一轮设计修订按真实工作区更新 §14 及历史表；本 R5 报告仅记录实际状态，不修改设计。 |
| **R5-L03** | 设计 L433 “不宣称nonce/自报字段”、L1296 “UNKNOWN TOCTOU TOCTOU”；L1217 AC-21 `initEndpointState(OPEN/INITIALIZING/CLOSED)` 与 L413 HTTP 值包含 `DISABLED` 不完全一致；L1332 §16.4 将 R4 各项标“设计已修订”但本报告仍有 H01-H03/M 缺口 | 文档笔误/验收枚举与闭环状态表述不够精确；不影响实现前置标记总体方向，但会降低可审计性。 | 清理笔误；AC-21 若 guard 启用端点不暴露 DISABLED 则明确写“启用态仅 OPEN/INITIALIZING/CLOSED”，否则列出 DISABLED；下一轮修订后更新 §16.4 状态。 |

---

## 4. R5-01～R5-06 逐项结论及证据

### 4.1 R5-01：Fresh DB 创建与身份绑定 — **FAIL**

| 核对点 | 结论 | 证据 |
|---|---|---|
| 1. `mkdtemp` / 独占 O_CREAT/O_EXCL/O_NOFOLLOW / 目录与文件权限 / dev+ino | 设计覆盖 | L202-207、L629；runRoot/data 0700、DB 0600、`fstat` nlink/UID/dev/ino；Phase 1/test 未实现，实现 UNKNOWN |
| 2. 父目录、硬链接、符号链接、路径替换、TOCTOU | 部分覆盖；**FAIL（M01）** | L629-631；Harness 创建处用 `openat`，Go 仅规范路径字符串 + `open(O_RDWR, O_NOFOLLOW)`；父目录 fd/openat2 未绑定；预期 dev/ino 可捕获最终文件替换，但非全部路径 TOCTOU |
| 3. SQLite 打开前后 `/proc/self/fd`/`PRAGMA database_list`/Harness 独立复核真实可行 | **FAIL（H01/H02）** | L631-633；当前驱动 `_journal_mode=WAL` 在开库连接时写入；`mode=rw` 非 `file:` DSN 不传给 SQLite、驱动始终 CREATE；Harness 只要求“至少一个 fd”可被 watchdog fd 满足 |
| 4. WAL/SHM 创建、身份绑定、权限、生命周期 | 部分覆盖；**M02/H01** | L632；仅常规/nlink/UID/同目录/非 symlink；未定义 dev/ino/权限 0600/`PRAGMA journal_mode`/与连接实例关联；H01 使 WAL/SHM 可能在身份复核前生成 |
| 5. `fresh_bootstrap` 仅受控 bootstrap 建立，防配置/旧库/迁移伪造继承 | 设计覆盖（实现 UNKNOWN） | L638-655；schema CHECK、状态表单行、expected dev/ino、仅 bootstrap 插入；旧库/身份不符 fail closed；但迁移/启动顺序 H03、实现测试未执行 |
| 6. 身份失败发生在 HTTP 监听/identity/secret/可写 API 之前 | 设计覆盖（实现 UNKNOWN；但 H03 存在前置 DB 写入） | L634、L720-721、L749；“不监听/无 identity/无 API”方向明确；当前源码 `main.go:71-95` 仍在 `db.Open` 后写 secret/server.New，需 Phase 0 改造；H03 指出迁移/业务更新早于状态判定 |

**特别检查**：文件路径身份（Harness 记录 dev/ino）、SQLite 实际打开文件身份、Harness 独立指纹三者未在每个启动阶段同一对象上形成可执行闭环：H01（无创建/WAL 写入时序）、H02（watchdog fd 与 SQLite fd 不可区分）、H03（业务更新先于状态校验）、M01/M02。当前结论为 **FAIL**。

### 4.2 R5-02：初始化状态机与崩溃恢复 — **FAIL**

| 核对点 | 结论 | 证据 |
|---|---|---|
| 1. 彻底消除 `INITIALIZING→CLOSED` 不安全恢复 | **PASS（设计）** | L645-646、L654；STARTUP 将 INITIALIZING 持久化/尽力转 BROKEN 并 fail closed；§10.3 状态图/流程图已删除自动恢复 |
| 2. Step A/Step B/Commit 前后崩溃、Commit 成功响应丢失 | **部分 FAIL（H03/M03/M08）** | L642-648、L720；状态矩阵明确；但启动迁移/markInterruptedRuns 先写（H03）；CLOSED 验证契约未定义（M03）；§0.1 L58 与既有 DB 冲突（M08） |
| 3. CLOSED 始终要求管理员、组织、状态记录、DB 身份一致 | **部分 FAIL（M03）** | L644、L648、L676、L561/L987/L991；高层要求存在，但无精确初始组织/管理员/成员不变量和 Harness 可核验接口 |
| 4. BROKEN 不可自动恢复/不开放初始化/不提供正常 identity | **PASS（设计）** | L625、L645-651、L723；BROKEN 不暴露 HTTP/identity；只允许离线取证/销毁 runRoot；实现 UNKNOWN |
| 5. 状态表缺失/重复/未知版本/损坏/部分数据/读取错误 fail closed | **PASS（设计）** | L638、L649-650；单行 CHECK、未知值/版本/架构/重复行/表缺失/读取失败 fail closed；实现测试 UNKNOWN |
| 6. BROKEN 持久化失败当前进程仍不监听/无 identity/不继续初始化 | **PASS（设计）** | L645“若更新失败仍 fail closed 并保留现场”；L710-712 关闭 listener/退出；实现 UNKNOWN |

**特别检查**：启动路径是否可能在初始化不完整时提供正常 identity？设计 **不会**（BROKEN/FAILED 不监听、不提供 identity；CLOSED 需完整验证）；但由于 H03 在状态验证前有 DB 写入、M03 CLOSED 验证不可执行核验，本项设计整体不能判 PASS。

### 4.3 R5-03：事务感知 DB API — **PASS（设计主体；实现 UNKNOWN）**

| 核对点 | 结论 | 证据 |
|---|---|---|
| 1. `DBTX` 接口/新增 Tx 方法覆盖 Step A/B 所有 DB 操作 | 主体覆盖；**M04** | L663-677 列出主要 Tx 方法；`CreateUserTx` 注释引用未声明的 `EmailTakenTx`/`FindUserIDByNameTx`（M04） |
| 2. 防绕过事务、`d.conn`、内部 Commit、隐式第二连接/旧方法混用 | **PASS（设计）** | L679-680：禁止事务内 `d.conn`/内部 Begin/Commit/Rollback/独立连接写；禁止 Step B 调用旧非事务函数/Upsert 激活；实现测试 UNKNOWN |
| 3. `EnsureOrgTx`/`CreateUserTx`/`EnsureUserOrgTx` 同一 `*sql.Tx` | **PASS（设计）** | L671-674、L701-703；全部只使用传入 `q`；`ValidateClosedInitTx` 同事务 |
| 4. `_txlock=immediate` 或显式 BEGIN IMMEDIATE 与实际驱动匹配 | **PASS（已核实驱动支持）** | 设计 L681；本地驱动源码 `.../go-sqlite3@v1.14.53/sqlite3.go:1459-1469` 确认 `_txlock=immediate` 映射为 `BEGIN IMMEDIATE`；README 支持；但 Phase 0 仍需验证实际调用路径与 `mode=rw`/WAL 问题（H01 属 R5-01） |
| 5. `database/sql` 连接、SQLITE_BUSY、Rollback、Commit 未知处理 | **PASS（设计）** | L680、L715-717；busy/锁失败 fail closed 不重试；Commit 错误/超时/连接异常 OUTCOME_UNKNOWN，不假定提交/回滚；当前源码无实现 |
| 6. 跨进程 CAS，不依赖进程内 mutex/`MaxOpenConns(1)` | **PASS（设计）** | L681、L690-692、L704-707、L715；明确不把 MaxOpenConns(1) 当事务/跨进程锁；实现测试 UNKNOWN |
| 7. Step B 管理员、组织、关联关系、CLOSED 同一事务原子提交且无连接池死锁 | **PASS（设计）** | L696-709、L679；单事务、禁止 d.conn/第二连接；L739 验收；实现 UNKNOWN |

**特别检查**：事务连接被占用时调用需另一连接的 DB 方法 → 设计明确禁止（L679-680、L739）；`DBTX` 方法声明存在 M04 缺口但方向正确。R5-03 设计主体 **PASS**，实现/驱动 `mode=rw` 验证为 UNKNOWN（H01 另计）。

### 4.4 R5-04：Linux socket 归属证明 — **PASS（设计边界；实现/环境证明 UNKNOWN）**

| 核对点 | 结论 | 证据 |
|---|---|---|
| 1. 独立 VM/容器；Harness/Go/Vite/AI stub/Chrome namespace 关系明确 | **PASS（设计）** | L493；独立临时 VM/独占容器，记录 net/pid/user namespace，默认同 PID+net namespace；Chrome 例外需显式验证；实现 UNKNOWN |
| 2. `/proc`、hidepid、FD 可读性、PID/net namespace 检查充分 | **部分 M05** | L493-496、L507、L529-541；检查 mount/visible/namespace/UID/ENOENT；无法从自有 `/proc` 检测其他 PID namespace 共享 netns（M05） |
| 3. 双扫覆盖 fork/dup/继承/关闭/exec/PID 复用/扫描竞态 | **PASS（设计，残余 UNKNOWN）** | L508-511、L545-548；稳定双扫 PID/starttime/FD/持有者集合，ENOENT/新 PID/集合变化 fail closed/重扫；扫描后到请求间残余 TOCTOU 标 UNKNOWN；实现 UNKNOWN |
| 4. 仍存在无法发现的共享监听 FD/不可见进程 | **部分 M05 / 残余 UNKNOWN** | 设计明确承认其他 PID namespace/隐藏进程不可证明，要求 dedicated VM/container；没有可执行检测证明不存在其他 PID namespace；不能声称系统全进程；符合诚实声明但需补环境验证/UNSUPPORTED |
| 5. Go/Vite/AI stub/Chrome CDP 端口分别验证 | **PASS（设计）** | L518-523；分别要求 LISTEN inode 持有者集合恰好对应 PID；AI stub/CDP 纳入；实现 UNKNOWN |
| 6. Chrome CDP 多进程允许持有关系可实施 | **部分 M05** | L522 “显式记录允许的 Chrome 同 runId 进程关系并通过完整验证”无具体白名单/核对算法；实现可行性 UNKNOWN |
| 7. UNSUPPORTED/UNKNOWN 确实阻止执行，不降级 PASS | **PASS（设计）** | L494-496、L529-541、AC-03/27；不可见/不支持不运行、不得降级自报字段；AC-28 另见 M06/M08 |

**特别检查**：设计没有再使用“扫描当前可见 PID 即系统全部进程”的绝对表述；L32/L495 明确可见范围与不可见 namespace 残余；L509 明确不得将可见 PID 集合当系统全部。R5-04 设计主体 PASS，隐藏 PID namespace 检测/Chrome CDP 多进程允许关系为 M05。

### 4.5 R5-05：Vite 配置与代理身份验证 — **FAIL**

| 核对点 | 结论 | 证据 |
|---|---|---|
| 1. 配置依赖清单覆盖递归 import/插件/代理配置/env/运行时环境变量 | 主体覆盖；**M06** | L568-572；主 config、递归本地依赖、`.env`/mode env、env 白名单、插件/版本；manifest 生成方式为 esbuild/Node loader，未展开实现细节 |
| 2. 动态 import/动态配置/插件副作用/无法解析依赖 fail closed | **部分 M06** | L569“无法递归解析/出现动态不确定读取…UNKNOWN/UNSUPPORTED，Mode A 不得 PASS”；但仅启动前静态追踪，无法检测运行时惰性读取/请求期插件副作用，也没有检测机制/沙箱约束 |
| 3. 冻结配置确实绑定 Vite 实际加载字节 | **PASS（设计）** | L572 `/vite-identity` 之外：冻结配置在 runRoot、记录 SHA-256、以 `--config <冻结配置>` 启动；冻结配置打包/模块解析/插件可执行性未细化（实现 UNKNOWN） |
| 4. 代理守卫阻止额外 `/api/*`、rewrite、路径特例、目标替换 | **PASS（设计）** | L573-576；只允许 `/api`→本次 Go，拒绝其他 target/rewrite/特例，插件对未声明/缺 token 返回 503/fail closed；解析代理规则校验；实现 UNKNOWN |
| 5. 实例 token/`/vite-identity`/响应头证明边界与威胁模型一致 | 主体有边界声明；**M06** | L574-575 明确 token 证明插件处理请求，不能证明保留同插件行为的内存重启；但 `/vite-identity` 要求 `X-E2E-Nonce` 未定义 Vite 插件如何校验 nonce（设计 L331/393 仅 Harness 内存/Go config；Vite 侧来源/校验未说明） |
| 6. 路由探针无副作用且覆盖全部受保护 API 路由 | **FAIL/M06** | L576 清单“按 Go 路由表/测试场景列出 `/api/login`…`等前缀`”，无权威完备枚举/自动覆盖；无副作用 OPTIONS 会被 `middleware.go:98-105` CORS 中间件对任意 `/api/` 直接 204，不能证明具体路由到达 Go；`route-probe` 端点契约未定义 |
| 7. watcher 处理 rename/原子替换/删除重建/丢失/队列溢出/自身失效 | 主体覆盖；**M06** | L578-580 父目录 inotify、重新 arm、完整重算、溢出/EPOLLERR/读取失败监测；无心跳/处理截止/挂起检测；事件延迟无监控指标；冻结配置是否在父目录 watch 清单未明确 |
| 8. AC-28 watcher 不可靠时不能误标 PASS | **PASS（AC-28 本身）但 M08 矛盾** | L580、AC-28 L1224 明确不可靠/fallback 不得 PASS；但 §0.1 L44 仍允许“关键阶段+写前校验” fallback，文档冲突 |

**特别检查**：不能把配置摘要、实例 token 或 watcher 当运行时内存状态绝对证明——设计 L575 已明确承认该边界，这一点符合要求；但 M06 的静态依赖/动态副作用、watcher 活性、路由完整性和 `/vite-identity` nonce 校验使本项设计仍不完整，结论 **FAIL**。

### 4.6 R5-06：取消状态机与 OUTCOME_UNKNOWN — **PASS（设计主体；实现 UNKNOWN）**

| 核对点 | 结论 | 证据 |
|---|---|---|
| 1. `RUNNING→ABORT_REQUESTED→ABORTED→CLEANUP→DESTROYED` 不可逆 | **PASS（设计）** | L554、L583-591、§10.5 L1129-1137；禁止返回 RUNNING；M08 不影响状态机主体 |
| 2. abort 后底层拒绝所有未发送 HTTP/CDP 写请求 | **PASS（设计）** | L588-594；epoch/取消状态底层发送前检查；CDP 写操作禁止；实现 UNKNOWN |
| 3. 异步任务/页面回调/timer/fetch/XHR/重试/延迟步骤受 epoch 约束 | **PASS（设计）** | L589、L594、L596；统一 `send_with_epoch`、异步回调/重试/延迟检查；实现 UNKNOWN |
| 4. CDP 断开后页面 JS/服务端请求可能继续执行 | **PASS（设计）** | L596 明确 CDP 断开只停止 CDP 等待，页面 JS/timer/fetch/XHR/回调仍可能执行；要求确认页面停止或强制终止 Chrome；实现 UNKNOWN |
| 5. Chrome 强制终止严格限定本轮 runId 已验证进程 | **部分 M07** | L596/§4.2 L370-375/§4.4 L441；只验直接 leader，未验 PGID 全成员；诚实标注 PGID 边界 |
| 6. 已发未回请求一律 OUTCOME_UNKNOWN | **PASS（设计）** | L589、L597；任何已发送未收到可信完整响应写请求均标记；实现 UNKNOWN |
| 7. OUTCOME_UNKNOWN 禁止初始化重试/继续测试/复用 DB/runRoot | **PASS（设计）** | L597、L751、L754；销毁 runRoot/新实例；禁止复用；实现 UNKNOWN |
| 8. 清理失败/服务端仍在执行不误报安全终止 | **部分 M07** | L590-591、L598-599、L1121；区分客户端停等与服务端执行、残余 UNKNOWN；但 `DESTROYED` 含“不可恢复失败”并删除 runRoot，PGID 成员/残余报告需细化 |

**特别检查**：客户端停止等待、socket 关闭、CDP 断开均未被等同于服务端写操作停止/回滚（L598 明示）；R5-06 设计主体 PASS，清理细节 M07。

---

## 5. R4-M01～M07、R4-L01 关闭情况

| 原问题 | R5 结论 | 证据/残余 |
|---|---|---|
| **R4-M01** 状态表 schema/单行/重复/表缺失/损坏/fresh_bootstrap | **已关闭（设计）；实现 UNKNOWN** | L638-655 固定 schema/CHECK/单行计数/重复/额外行/表缺失/未知/版本/损坏 fail closed；`fresh_bootstrap=1` 仅 bootstrap 事务写并与 dev/ino 绑定；旧库/身份不符 fail closed |
| **R4-M02** 创建管理员 vs 激活管理员术语冲突 | **已关闭（设计）；实现 UNKNOWN** | L722、L741、L1325；仅“创建全新管理员/初始组织”，禁用 `UpsertUserWithEmail` 激活/更新；全文无正向“创建或激活管理员”要求（仅否定/历史说明） |
| **R4-M03** 启动流程接入点 | **部分关闭（FAIL）** | 设计 L718-721 固定了 config→身份→迁移→状态→secret/server/监听顺序，但 R5-H03 仍存在迁移/`markInterruptedRuns` 业务写入早于状态判定；需按 H03 修订 |
| **R4-M04** 提交结果未知 | **已关闭（设计）；实现 UNKNOWN** | L693、L708、L717、L740：Commit 错误/超时/连接异常 → OUTCOME_UNKNOWN，不假定提交/回滚、不返回成功、BROKEN/关闭正常服务、销毁 runRoot；独立启动按实际状态 |
| **R4-M05** PID namespace/ENOENT 规则 | **已关闭（设计）；实现 UNKNOWN** | L493-495、L507-517、L545-548：ns/net、ns/pid、ns/user、NSpid/UID、稳定双扫、ENOENT/PID 复用/exec/zombie 规则；不可见 namespace 残余见 M05 |
| **R4-M06** configSha 与实际加载字节绑定 | **已关闭（设计）；实现 UNKNOWN** | L413-414、L324；同一原始字节读/校验/哈希/解析、配置替换/回退 fail closed；当前 `config.Load` 无字节接口，Phase 0 前置 UNKNOWN |
| **R4-M07** AC-28 fallback 与验收 | **部分关闭（FAIL）** | AC-28/§4.8.1 已明确 watcher 不可靠/fallback 不得 PASS、Mode A preflight fail closed/取消；但 §0.1 L44 仍允许“关键阶段+写前校验” fallback（R5-M08），watcher 活性无心跳（R5-M06） |
| **R4-L01** CDP/stub 等监听端口归属 | **设计主体已覆盖；实现 UNKNOWN** | L518-523、AC-27/30 纳入 AI stub、Chrome CDP 端口验证；但 Chrome CDP 多进程允许关系未具体定义（R5-M05） |

**R4-B/H 关联状态**：R4-B01/H01/H02 仍未完全关闭（H01/H02/H03/M05/M06）；R4-H03 事务 API 设计主体基本关闭（实现 UNKNOWN）；R4-H04 设计主体部分关闭（M06）；R4-H05 设计主体覆盖、清理 M07 残余。所有未实现服务端/Harness 能力仍为 `UNKNOWN（IMPLEMENTATION PREREQUISITE）`。

---

## 6. AC-01～AC-30 一致性矩阵

> 设计实际包含 AC-01～AC-30 共 30 项、无缺失/重复，编号顺序正确（脚本验证）。下表检查“AC 与正文/状态机/实现前置一致性”及 R5 风险，**不代表实现已 PASS**。

| AC | 与正文/接口/状态机一致性 | R5 结论/关联发现 |
|---|---|---|
| AC-01 | 临时 DB/身份绑定/配置字节判据与 §5.1.2.1 基本一致 | **FAIL（设计缺口）**：R5-H01/H02/H03、M01/M02；实现 UNKNOWN |
| AC-02 | AI/邮件/定时关闭判据一致；off 源码事实 PASS | **PASS（设计；实现 UNKNOWN）** |
| AC-03 | 隔离环境/稳定双扫/全端口/DB 身份/冻结 Vite 规则一致 | **FAIL（设计缺口）**：H01/H02/M05；实现 UNKNOWN |
| AC-04 | 严格归属清理/不误杀/边界声明一致 | **PASS（设计）；M07 PGID 细节；实现 UNKNOWN** |
| AC-05 | 不污染长期 Workbench 判据完整 | **FAIL（受 H01 DB 写入/身份链影响；其余覆盖）** |
| AC-06 | Phase R 只读/Phase I 分离判据完整；但启动迁移/业务更新顺序见 H03 | **FAIL（H03 启动顺序缺口）** |
| AC-07 | pids.json/TERM→KILL→wait/严格归属与 §4.2/§4.4 一致 | **PASS（设计）；M07；实现 UNKNOWN** |
| AC-08 | 失败产物/脱敏/`preview.log` 与 §7 一致 | **PASS（设计）；实现 UNKNOWN** |
| AC-09 | 成功清理/无诊断产物与 §4.4/§7 一致 | **PASS（设计）；实现 UNKNOWN** |
| AC-10 | 初始化门控/状态机/事务/DB 身份/OUTCOME_UNKNOWN 判据与 §5 方向一致 | **FAIL（H01/H02/H03、M03/M04/M08）**；实现 UNKNOWN |
| AC-11 | 禁 mock/假 token/真实 API 与 §0.1/§6 一致 | **PASS（设计）；实现/测试适配 UNKNOWN** |
| AC-12 | 真实 API 造数/清理与 §5.2 一致 | **PASS（设计）；实现 UNKNOWN** |
| AC-13 | 真实 `/api`/AI off 503 与 §5.3/§6 一致 | **PASS（设计；off 源码事实 PASS；stub UNKNOWN）** |
| AC-14 | AI 边界与 §5.3 一致 | **PASS（设计）；实现 UNKNOWN** |
| AC-15 | 真实业务事件场景与 §6.4 一致 | **UNKNOWN（实现/验证未执行）** |
| AC-16 | 生命周期/CDP 可见性与 §6.4 边界一致 | **UNKNOWN（CDP 能力/实现未验证）** |
| AC-17 | 不改桌宠架构约束一致 | **PASS（设计约束）** |
| AC-18 | CI 三 job/构建/缓存/清理与 §8 一致；当前无 CI | **FAIL（当前无 CI）/设计覆盖；实施 UNKNOWN** |
| AC-19 | 不引入新浏览器框架/外部服务一致 | **PASS（设计约束）** |
| AC-20 | 可重复运行未实施 | **UNKNOWN** |
| AC-21 | identity v2 精确字段、同字节 configSha、规范 dbPathHash 一致；`initEndpointState` 枚举与 L413 `DISABLED` 轻微不一致（L03）；BROKEN 不暴露一致 | **PASS（设计）；实现 UNKNOWN；L03 文档修正** |
| AC-22 | 状态机/BROKEN/DBTX/CAS/提交未知/全分支判据与 §5.1.2 基本一致 | **FAIL（H01/H02/H03、M03/M04）**；实现 UNKNOWN |
| AC-23 | Mode A 路径/冻结配置/实例 token/路由/watcher 判据与 §4.8.1 方向一致 | **FAIL/M06**：路由完整覆盖、watcher 活性、动态插件验证未闭合；实现 UNKNOWN |
| AC-24 | Mode B DB/socket/CDP/同源 smoke 判据一致 | **FAIL（受 H01/H02/M05 影响）**；实现 UNKNOWN |
| AC-25 | HOME/config/DB 身份/显式配置判据一致；§0.1 L58 “大小 0”与 §5.1.2.2 既有 DB 矛盾（M08） | **FAIL（M08/H01）；实现 UNKNOWN** |
| AC-26 | PGID/SIGKILL/脱离会话边界如实声明 | **PASS（设计）；M07；实现 UNKNOWN** |
| AC-27 | 隔离环境/稳定双扫/Go/Vite/AI stub/CDP/可见范围判据与 §4.7 一致 | **PASS（设计边界）；M05；实现 UNKNOWN** |
| AC-28 | watcher fallback/取消状态机/OUTCOME_UNKNOWN 判据本身明确“不可靠不得 PASS”；但 §0.1 L44 矛盾（M08）且 watcher 活性/路由见 M06 | **FAIL（设计文本/验证缺口）**；实现 UNKNOWN |
| AC-29 | 威胁模型/nonce/runId/残余边界与 §4.6/§4.7.0/§4.8 一致 | **PASS（设计）；实现 UNKNOWN** |
| AC-30 | Mode A 冻结配置/路由/token 与 Mode B origin/DB 判据一致 | **FAIL/M06**：Vite 路由覆盖与动态验证未闭合；实现 UNKNOWN |

**AC 一致性结论**：数量/顺序 **PASS**；当前实现现状无任何一项被错误标为当前 PASS（设计约束 AC-17/19 除外）；AC 目标中受 R5-H01/H02/H03/M03/M04/M06/M08 影响的项无法达到有效验收，需随设计修订同步更新。

---

## 7. §4～§14 跨章节一致性检查

| 范围 | 检查结果 | 证据/问题 |
|---|---|---|
| §4 | 进程/清理、socket、IdentityGuard/Vite/取消状态机结构完整；**缺陷**：§4.8 L554 引用不存在的 §4.8.3（R5-L01）；§4.2 L368-375/§4.4 L441 的 PGID 严格归属仅限 leader（R5-M07）；§4.8.1 watcher/路由/动态依赖 M06 | L368-375、L441-443、L554、L566-600 |
| §5 | §5.1.1/§5.1.2.2/§5.1.2.3 状态机与事务 API 方向一致；**缺陷**：L720 迁移先于状态验证而源码 `db.Open` 还执行 `markInterruptedRuns`（R5-H03）；L630-631 的 `mode=rw`/WAL 时序与驱动不符（H01）；L633 独立 fd 检查仅“至少一个”（H02）；L676 CLOSED 验证仅注释（M03）；§0.1 L58 与 §5.1.2.2 L643 既有 DB 尺寸矛盾（M08） | L623-723、源码 `db.go:146-198`、驱动源码 |
| §7 | 成功/失败清理、诊断脱敏、`preview.log` 与 §4.4 主体一致；**轻度**：§7.2 L861 顺序“采集→停进程→复制→删”与 §4.4 L440-443 的 ABORT 状态机/采集顺序未完全统一；`DESTROYED` 失败态见 M07 | L439-443、L859-878 |
| §9 | 安全证明表方向与 §4/§5 对应；**过度声明**：安全证明 1/3/6/7 把 H01/H02/H03/M03/M06/M07 未解决项概括为已覆盖；需随修订更新 | L929-940 |
| §10 | 7 个 Mermaid 块结构闭合、与正文主体同步；**语义问题**：§10.1 L987/L991 要求 guard 核验“管理员/组织/状态约束”，但 identity JSON 无管理员/组织字段且 M03 未定义只读接口；§10.3 L1057 `INITIALIZING→BROKEN` 将“Step B 失败/回滚”与“重启”合并，运行期 latch 与持久化 BROKEN 需区分；§10.4 L1110-1112 关闭顺序 Chrome/AI stub→Vite→Go 与 §4.4 Chrome→Vite→AI stub→Go 轻微不一致；§10.1/§10.2/§10.4 未展示 Vite 冻结配置父目录/动态失败细节 | L949-1141；静态检查 7 块/20 围栏闭合、深度 0 |
| §11 | 风险表覆盖 R4/R5 问题且保留残余 UNKNOWN；但 R5 新发现 H01-H03/M06 尚未反映；`隔离环境全可见 PID` 措辞可由上下文限定，无根本矛盾 | L1145-1167 |
| §12 | Phase 0/1/2 把服务端/Harness 前置列入并标 UNKNOWN，方向正确；**缺口**：Phase 0 未明确 SQLite `mode=rw`/禁用 WAL pragma 验证、独立 fd 归属、迁移/`markInterruptedRuns` 延后；Phase 1 未明确 watcher 心跳/路由清单/Chrome 多进程规则 | L1170-1182 |
| §13 | AC-01～AC-30 完整、编号正确、无当前实现被误标当前 PASS；**缺陷**：AC-21 枚举遗漏 `DISABLED`（L03）；AC-23/28/30 受 M06/M08 影响；AC-10/22 受 H01-H03/M03/M04 影响 | L1193-1226 |
| §14 | **FAIL（LOW/MEDIUM 文档一致性）**：L1233 声称 9 个未跟踪文件且 L1234 列 `1.md`，实际工作区 `git status` 为 8 个且 `1.md` 不存在；L1308 R3-M11 也写“8 个含 1.md”与当前不符；仅设计文档此前被修改，需下一轮修订修正 | L1230-1243；审查前 `git status` |
| §0.1 / §16 | §0.1 L44 Vite watcher fallback 与 §4.8.1/AC-28 冲突（M08）；§0.1 L58 “大小 0”与 §5.1.2.2 既有 DB 矛盾（M08）；§16.3/§16.4 闭环表对 R4/R5 状态过度概括（L03）；R5-M01/M02 等未在 §16.4 体现 | L44、L58、L1291-1332 |

---

## 8. Mermaid 静态结构与渲染验证状态

- 机械检查（设计未修改，审查时）：
  - Mermaid 块：**7 个**（架构 §2.4、启动时序 §10.1、执行时序 §10.2、初始化状态机 §10.3、初始化事务/失败 flowchart §10.3、清理时序 §10.4、取消状态机 §10.5）；
  - 代码围栏：**20 条（10 对）**，全部成对闭合；替换字符 0；
  - 各 Mermaid 块 `subgraph/alt/opt/loop/end` 嵌套深度均为 **0**，无负深度；表格列数检查无异常。
- **静态检查结论：PASS（仅围栏闭合与结构深度）**。
- **渲染检查**：本机未安装 `mmdc`/Mermaid 渲染器，**渲染级验证：UNKNOWN（不得标 PASS）**。
- 图语义问题：见 §7（§10.1 L987/L991 admin/org 核验接口缺失；§10.3 L1057 运行期 latch 与持久化 BROKEN 合并；§10.4 与 §4.4 关闭顺序轻微差异）；图示未体现 H01/H03 的 SQLite/WAL 时序与独立 fd 归属细节。

---

## 9. 残余风险与实施前置条件

### 9.1 残余风险（设计已声明或本报告识别，均不得标 PASS）

- 隔离环境外/其他 PID namespace 共享 netns 的不可见任务、hidepid/不可读进程、恶意同 UID/root（威胁模型非目标）；由专用 VM/容器前提和无法证明时 UNSUPPORTED 处理，但 Harness 自身不能从 `/proc` 证明不存在隐藏 PID namespace。
- 稳定双扫完成后到请求发送、fork/dup 继承监听 FD/进程生命周期变化的残余 TOCTOU；设计标 UNKNOWN。
- Vite 运行期内存状态/惰性配置读取/插件副作用；配置摘要/实例 token 只证明冻结插件实例/声明路由，不能证明保留同插件行为的内存重启；设计标 UNKNOWN，但检测机制 M06 未闭环。
- 已到达服务端/内核的写请求不可撤回、客户端停止等待≠服务端停止执行；依赖单次临时 DB/私有 runRoot/销毁环境。
- 清理边界：Harness SIGKILL/CI 强杀、子进程 setsid/daemonize、机器崩溃无法保证；清理失败/PGID 成员验证见 M07；R5-H03 状态验证前写入风险需修订。
- 平台仅 Linux `/proc`/稳定 dev+ino/FD 可见性基线；macOS/Windows 当前 UNKNOWN/fail-closed。

### 9.2 阻断性实施前置（当前源码均不存在，UNKNOWN）

- Phase 0：`server.host` loopback、`server.e2e`/identity v2、显式 config 原始字节读取/解析/哈希、`OpenVerified`（修正 H01 的 `file:` URI/无创建/WAL 时序与 H02 的 fd 归属）、拆分初始化和迁移/`markInterruptedRuns` 顺序（H03）、状态表/`BROKEN`/`CLOSED` 精确验证（M03）、DBTX/唯一事务所有者/`_txlock=immediate`/Step A/B/CAS/提交未知、全分支 `/api/set-password` 门禁且仅创建全新管理员/组织。
- Phase 1：Harness 创建 DB/身份绑定、独立 DB fd 复核、隔离环境稳定性扫描（Go/Vite/AI stub/Chrome CDP）、Vite 依赖清单/冻结配置/代理路由/实例 token/watcher 可靠性修复、取消状态机/OUTCOME_UNKNOWN/清理。
- 当前源码事实：`internal/server/server.go:347-375` 空密码激活分支仍存在；`internal/db/users.go:117-134,177-188,501-535` 仍使用独立 `d.conn`；`internal/db/db.go:146` DSN 仍为当前非 `file:`/WAL 形式且在 `Open` 中执行迁移与 `markInterruptedRuns`；这些必须在 Phase 0/1 完成并验收，未完成前禁止实际 E2E 初始化/浏览器验收。

---

## 10. 是否批准进入 Stage 10.1A-3

**不批准。** 当前总体结论为 **FAIL**，存在 3 项 HIGH（R5-H01/H02/H03）及 8 项 MEDIUM；设计应先修订以关闭这些问题，并重新独立审查，之后才可以评估 Stage 10.1A-3 准入。R5 设计中的新能力仍全部标记为 `IMPLEMENTATION PREREQUISITE`/UNKNOWN，未实施；本审查不授权实施或开始 Stage 10.1A-3。

---

## 11. 文件修改清单、行数、SHA-256 与 Git 状态

### 11.1 审查前状态

- 分支：`main`；HEAD：`9bb61b3`（`feat(pet): 完成阶段 9.2B 2D 桌宠与按需快照刷新验收`，2026-12-17 17:56:06 +0800）。
- 已跟踪修改：无。
- 未跟踪文件：**8 个**（与设计 §14 的 9 个不符，且 `1.md` 不存在）：
  - `?? frontend/src/pet2d/docs/STAGE10_1A_1_TEST_INFRASTRUCTURE_INVESTIGATION.md`
  - `?? frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_DESIGN.md`
  - `?? frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW.md`
  - `?? frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW_R2.md`
  - `?? frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW_R3.md`
  - `?? frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW_R4.md`
  - `?? frontend/src/pet2d/docs/STAGE10_PRODUCT_AND_ARCHITECTURE_ROADMAP.md`
  - `?? frontend/src/pet2d/docs/STAGE10_ROADMAP_FINAL_REVIEW_REPORT.md`
- 设计文档：1335 行，SHA-256 `a34779ef19525db51db65043adb6968d289beb5128181735b0f9e98244de3c1c`，mtime `2026-12-17 20:41:38 +0800`。
- R4 报告：359 行，SHA-256 `9b3c3414a56c14f57b013c096faa10f79bb8b7123c0d06488f1f18cdecdc28d4`，mtime `2026-12-17 20:20:29 +0800`。

### 11.2 审查后状态

- 仅新增本文件：`frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW_R5.md`；行数/最终 SHA-256 见写入后交付摘要（本文件无法内嵌自身哈希）。
- 工作区：原 8 个未跟踪文件 + 本 R5 报告 = **9 个未跟踪文件**；无已跟踪修改。
- 设计文档、R1/R2/R3/R4 报告、源码、测试、配置、依赖、CI 均未修改；`1.md` 在审查前即不存在（未由本审查删除）。
- 未新增 Harness 脚本/测试；未启动/停止服务；未访问/修改数据库；未安装依赖；未执行 Git add/commit/push；未部署；未开始 Stage 10.1A-3。

---

## 12. 声明

本次为只读独立审查；**仅新增 `frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW_R5.md`**。未修复任何问题，未实施 Harness，未进入 Stage 10.1A-3；完成后停止，等待人工审核。
