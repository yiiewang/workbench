# 阶段 10.1A-2：E2E Harness 设计第六轮独立审查报告（R6）

> 文档类型：只读独立审查报告（仅新增本文件）。  
> 审查日期：2026-12-18。  
> 项目路径：`/data/workspace/tmp/workbench`。  
> 被审查设计：`frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_DESIGN.md`（1477 行，SHA-256 `ec04b0dba5b77fe80bcead5092e7334f78ac0c9d4a9a89a976de02cf1ed3dc1b`）。  
> 前轮报告：`frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW_R5.md`（373 行，SHA-256 `391592c9d0dbcfc259b46be0e7d59a1f7d090c3a8e4118e48d658328c46cbbe0`）。  
> 约束遵守：仅新增本审查报告；未修改设计文档、R1-R5 报告、源码、测试、配置、依赖或 CI；未启动/停止服务；未访问/修改数据库；未运行测试；未安装依赖；未执行 Git add/commit/push；未部署；未开始 Stage 10.1A-3。

---

## 1. 审查范围、基线与材料

### 1.1 当前基线核对

| 项目 | 实测值 | 判定 |
|---|---|---|
| 项目根目录 | `/data/workspace/tmp/workbench` | 一致 |
| 分支 / HEAD | `main` / `9bb61b303d2faeb636e6115ebbd3e22480e29d65` | 一致 |
| 设计文档 | 1477 行，SHA-256 `ec04b0dba5b77fe80bcead5092e7334f78ac0c9d4a9a89a976de02cf1ed3dc1b` | 与 R6 交接基线一致 |
| 审查前工作区 | 9 个未跟踪文档，0 个 tracked 修改 | 与设计 §14 一致 |
| R6 报告 | 审查前不存在 | 本报告为唯一新增文件 |

### 1.2 审查范围

逐段审阅设计 §0-§16，重点核对：R5 的 3 HIGH、8 MEDIUM、3 LOW；SQLite 打开语义与 fd 归属；S0-S8 启动顺序；DBTX/Step A/Step B/CLOSED 完整性；PID/net namespace 与 Chrome 多进程归属；取消/清理状态机；Vite 运行时守卫、route-probe 与 watcher；AC-01～AC-30 与 Mermaid 一致性。

### 1.3 实际对照的源码与依赖（只读）

- `go.mod:9`：`github.com/mattn/go-sqlite3 v1.14.53`。
- 本地 module cache：`github.com/mattn/go-sqlite3@v1.14.53/sqlite3.go`（DSN 解析、opener flags、PRAGMA 初始化、事务 lock 模式）、`sqlite3-binding.c`（SQLite 3.54.1 的 URI mode 处理与 WAL/SHM VFS 行为）。
- 本地 module cache：`github.com/golang-migrate/migrate/v4@v4.19.0/database/sqlite3/sqlite3.go`（`schema_migrations` 表结构、`NoTxWrap`、`ensureVersionTable`、`Run`、`SetVersion`）与 `migrate.go`。
- `internal/db/db.go:57-60,136-198`（当前 `DB` 结构与 `db.Open`）；`internal/db/migrate.go:34-70`（当前迁移入口）；`internal/db/secrets.go:13-41`；`internal/db/users.go`（`EnsureOrg`/`HasAnyUser`/`CreateUser` 等）；`internal/db/migrations/*.up.sql`（含 000001 的 roles 种子）。
- `internal/server/server.go:58-187`（`server.New` 启动副作用）；`internal/server/admin.go`；`internal/server/middleware.go:98-105`；`internal/server/routes.go:24-40`。
- `frontend/package.json`、`frontend/node_modules/.pnpm/vite@5.4.21.../vite/dist/node/chunks/dep-BK3b2jBa.js`、`frontend/node_modules/.pnpm/esbuild@0.21.5/node_modules/esbuild/lib/main.js:1975`（Vite/esbuild 实际子进程与 worker 使用）。
- Iris 源码 `core/router/api_builder.go:1074-1115`、`context/route.go:12-76`、`core/router/handler.go:697`（`GetRoutes`/`GetRoutesReadOnly`/`RouteExists` 可行性）。

### 1.4 方法与限制

采用只读文件审阅、哈希/行数核对、源码对照、词法/结构静态检查。未执行任何服务、浏览器、迁移、数据库或网络请求；未运行 `make test`/`make test-pet`。本机无 `mermaid`/`mmdc`，Mermaid 只做围栏与结构静态检查，渲染器级验证为 `UNKNOWN`。

---

## 2. 总体结论

**总体结论：FAIL。存在 0 BLOCKER、3 HIGH、6 MEDIUM、3 LOW。不批准进入 Stage 10.1A-3；不授权实施。**

R6 对 R5-H01（`file:` URI、禁用 `_journal_mode`、`mode=rw` 与 `SQLITE_OPEN_CREATE` 的组合）做了有实际源码依据的修订：本地 SQLite 3.54.1 的 `sqlite3ParseUri()` 在 `mode=rw` 时会把 `SQLITE_OPEN_CREATE` 从 flags 中清掉；但这是设计层面成立、实现仍为 `UNKNOWN`，且 `mode=rw` 的组合测试被明确列为 Phase 0 前置。

R6 对 R5-H02 的 watchdog 移除和主 fd 唯一计数有改进，但仍缺少把 `/proc` 中那个 fd 关联到唯一 `*sql.Conn` 的直接证明；对 R5-H03 的 S0-S8 方向也明显更完整，但“单事务执行全部 migration + bootstrap”与现有 `golang-migrate` 的 `NoTxWrap`/建表/版本事务行为冲突，且“全库单 pinned 连接”与当前 181 个 DB 方法和 `server.New`/`LoadOrCreateSecret` 的 `d.conn` 访问模型没有可行的衔接设计。

### 2.1 分级汇总

| 级别 | 数量 | 编号 |
|---|---:|---|
| BLOCKER | 0 | — |
| HIGH | 3 | R6-H01、R6-H02、R6-H03 |
| MEDIUM | 6 | R6-M01～R6-M06 |
| LOW | 3 | R6-L01～R6-L03 |

---

## 3. BLOCKER / HIGH / MEDIUM / LOW 清单

### 3.1 BLOCKER

无。未发现可直接判定为“必然造成真实数据库污染、身份伪造或关键安全边界失效”的独立 BLOCKER；但下述 HIGH 均阻止批准进入实施。

### 3.2 HIGH

#### R6-H01（HIGH）：全库单一 pinned 连接与当前 `database/sql`/业务 DB API/`server.New` 的访问模型冲突，设计没有可行闭环

**证据**：
- 设计 L659/L667 要求 `OpenVerified` 持有唯一 pinned `*sql.Conn`，`SetMaxOpenConns(1)`，guard 模式“所有 DB 操作只经该 conn”，禁止第二连接、连接池取用和自动重建。
- 当前 `internal/db/db.go:57-60` 的 `DB` 只有 `conn *sql.DB`；生产代码共有 181 个 `func (d *DB)` 方法，`d.conn.` 调用命中约 200 处，`internal/server` 有约 223 处 `s.db.` 调用。例如 `internal/db/users.go:117-123` 的 `EnsureOrg`、`internal/db/secrets.go:13-41` 的 `LoadOrCreateSecret`、`internal/db/users.go:326-330` 的 `HasAnyUser` 都直接使用 `d.conn`。
- `database/sql` 在 `SetMaxOpenConns(1)` 且 pinned `*sql.Conn` 已从池中取出时，任何通过 `*sql.DB` 的后续操作会进入 `db.conn` 等待唯一连接（Go 源码 `database/sql/sql.go:1356-1364`）；此时不是“自动用同一连接”，而是阻塞/超时，除非全量改造调用链。
- 设计只定义了 `DBTX` 的初始化/校验方法（L725-744），没有定义 `LoadOrCreateSecret`、`RespondLogin`、普通业务 API、`ResolveUserOrgIdentity`、所有 181 个方法的连接获取/改写契约；L800 S6 仍直接写“加载/创建 token secret（`LoadOrCreateSecret`）”。

**影响**：按字面实现会出现两类结果之一：① 启动在 `LoadOrCreateSecret`/`server.New` 阻塞或失败，Phase R 无法完成；② 实现者为了跑通而悄悄从 `*sql.DB` 池再取第二连接，立即破坏“唯一 main DB fd、无第二连接”的核心归属证明。设计未给出可接受方案（例如全局 pinned-connection facade、把全部 DB 方法改为 DBTX、或明确“初始化阶段独占、运行期切换但重新验 fd”的受控协议）。

**建议**：在 Phase 0 设计前补一份“全库 DB 访问迁移方案”：列出所有会访问 SQLite 的 method（至少数据库层所有导出方法、`LoadOrCreateSecret`、`server.New` 的启动查询、认证/用户/任务/队列常用路径），规定统一 `DBTX` 接口、连接获取规则、并发/超时策略，以及 pinned 连接与请求生命周期关系；把 `*sql.DB` 改为只读装配期对象或禁用其池查询。若无法完整改造，必须将“单 pinned 连接”限定在 Phase R/I 初始化窗口，并对运行期放宽条件给出新的独立 FD 证明和安全边界，不能保留当前自相矛盾的全局声明。

#### R6-H02（HIGH）：Fresh bootstrap 的“单事务全部 migration + schema_migrations 校验和”与现有 `golang-migrate` 实现自相矛盾，且状态校验时序存在必然失败路径

**证据**：
- 设计 L703/L798 要求 fresh bootstrap 在一个 `BEGIN IMMEDIATE` 事务内执行全部 schema migration、写 `schema_migrations` 最终版本/校验和、插入 `e2e_init_state` 并写 `OPEN`。
- 当前 `internal/db/migrate.go:48-50` 明确使用 `golang-migrate` 的 `sqlite3.WithInstance(d.conn, &sqlite3.Config{NoTxWrap: true})`。本地库源码显示：`WithInstance` 会先调用 `ensureVersionTable()`，在构造 driver 时就执行 `CREATE TABLE IF NOT EXISTS schema_migrations ...`（`.../database/sqlite3/sqlite3.go:68-90`），该写入在调用者的所谓统一事务之外；`Run()` 在 `NoTxWrap: true` 时调用 `executeQueryNoTx`（`:193-228`），直接 `m.db.Exec`，不包事务；`SetVersion()` 自己 `m.db.Begin()`/`Commit()`（`:230-258`）；`Migrate.Up()` 对每个 migration 先 `SetVersion(..., true)`，再 `Run`，再 `SetVersion(..., false)`（`migrate.go:739-753`）。因此**不可能**在保持当前 library 调用方式的同时实现设计声称的“单 BEGIN IMMEDIATE 事务”。
- `schema_migrations` 的 golang-migrate SQLite 表结构只有 `version uint64, dirty bool`（`.../sqlite3.go:83-86`），**没有 checksum 列**；设计 L687/L703 反复要求“版本/校验和等于最终版本”，没有定义 checksum 的载体、算法或写入方。
- 设计 L687 说“元数据白名单仅 `schema_migrations`/`app_secrets`；OPEN/fresh 判定要求清单全部 `COUNT(*)==0`。” 但当前 `internal/db/migrations/000001_core.up.sql:99-102` 会在迁移时插入 3 行 `roles`（admin/user/org_admin）；`roles` 不是上述两个白名单表。按字面执行 fresh bootstrap 后“业务表全部 0 行”的校验会失败；此外迁移 000003 创建 FTS5 虚拟表，会派生 `sqlite_master` 内部/shadow 表，设计未定义如何处理。
- 设计 L769 在 Step B 更新 `state='CLOSED'` **之前**调用 `ValidateClosedInitTx(tx)`，但 L690-695 的 `ValidateClosedInitTx` 又要求 `state='CLOSED'`。按字面，第一次调用必然返回错误，Step B 永远无法提交。

**影响**：fresh bootstrap 核心语义（“只有 Harness-created 空库通过一次原子事务变为 OPEN”）不能被现有实现执行；实现者会被迫自行改写迁移引擎或放宽校验，二者都超出当前设计契约。若先调用 `ValidateClosedInitTx` 再改 CLOSED，还会使所有合法初始化失败。

**建议**：在设计中明确二选一：① 放弃“单事务全部 migration”，改为“先以只读/身份验证确认后执行受控 bootstrap；每步失败均 fail closed，且 partial migration 在重启只读分类拒绝”，并定义与 `NoTxWrap` 的对应契约；② 若坚持单事务，必须设计替代的 migration 执行器（直接执行 embed SQL/维护独立迁移表），不使用会自行 `Begin`/`Commit`/建表的 `golang-migrate` driver。与此同时：移除所有不存在的 checksum 字段，或定义独立 `schema_migrations` schema/checksum 写入；列出 `roles`、SQLite internal/FTS shadow tables 的分类白名单；把 Step B 的 `ValidateClosedInitTx` 拆成“更新前数据不变量校验（允许 INITIALIZING）”与“更新后完整 CLOSED 校验”两个明确函数/阶段。

#### R6-H03（HIGH）：Vite 运行时守卫“阻断所有子进程/外部读取”与 Vite 自身必需行为冲突，且 Worker 覆盖未定义

**证据**：
- 设计 L579 要求 preload “阻止并记录任何运行时动态 import、清单外文件读取、子进程/外部网络访问、代理/路由配置改写”，L574 还把动态 import/未知读取一律判 Mode A `UNSUPPORTED`。
- 当前依赖实际版本为 Vite 5.4.21（`frontend/node_modules/.../vite/package.json`），其 node bundle 明确 import `node:child_process` 与 `node:worker_threads`（`dep-BK3b2jBa.js:19,29,36`），并使用 Worker（`:19520,19684` 等）；Vite 的依赖优化/转译依赖 esbuild，`frontend/node_modules/.pnpm/esbuild@0.21.5/node_modules/esbuild/lib/main.js:1975` 明确 `child_process.spawn(...)` 启动 esbuild service。
- 设计没有给 Vite 自身必需的 esbuild service / worker_threads 建立“允许且逐项验证身份”的例外清单，也没有说明 `NODE_OPTIONS=--import` 如何传播到 worker_threads、worker 内动态 import、worker 文件访问和 worker 创建子进程的检测；只写“Phase 0 验证 ESM/CJS/插件路径”不够。

**影响**：若按字面阻断所有子进程，Vite 起不来，Mode A 永远 `UNSUPPORTED`；若为了避免误伤而放宽子进程检查但未定义允许清单和逐进程身份校验，则守卫不再证明“代理目标/路由未被运行时改写”，形成安全空洞。Worker 同样可以绕过主线程的 fs/import hook。

**建议**：建立“Vite 自身允许子进程/worker 白名单”：对 esbuild service 规定可执行路径、父进程关系、命令行、UID、starttime、runId/role 环境和 fd/端口（如有）验证；允许 Worker 时绑定 Worker 的创建源、路径和同一 guard sentinel，并验证 worker 内的 `import()`/fs 读取；对不允许的 spawn/worker 一律 abort。把 Worker 覆盖列入 Phase 0 必测项和 AC-30；验证不通过必须 Mode A `UNSUPPORTED`，不得默默关闭守卫。

### 3.3 MEDIUM

#### R6-M01（MEDIUM）：S2 要求“无 WAL/SHM”与既有 OPEN/CLOSED 要求 WAL/SHM 预存在互相冲突；SQLite 的 `query_only` 不能阻止 VFS 创建 SHM

- 设计 L796 的 S2 表写“无 WAL/SHM；文件/目录 stat 无变化；无 watchdog DB fd”，但 S2 发生在 S3 分类之前，无法知道是 fresh 还是既有 DB；L704 又要求“既有 `OPEN` 的 WAL/SHM 预存在且身份/权限通过”，L683 还要求既有 DB 若 WAL/SHM 缺失则 fail closed。结果是 valid existing OPEN/CLOSED 会在 S2 被拒，与 R5-M08 的“既有非零 DB 可合法重启”相矛盾。
- 本地 SQLite 3.54.1 `sqlite3-binding.c:45686-45699` 的 `unixOpenSharedMemory()` 在 WAL 读路径中可用 `O_RDWR|O_CREAT|O_NOFOLLOW` 打开/创建 shm；`PRAGMA query_only=1` 是 SQL 语句级限制（`sqlite3.go:2041-2045` 设置），不是 VFS 层只读标志，也不能保证打开一个 WAL 数据库时绝不创建 shm。设计虽在 L683 要求预检后检查目录项，但 S2 的“无 WAL/SHM”措辞使既有 DB 路径无法进入 S3。
- 风险：若实现者为了走既有 DB 分支去掉 S2 的 WAL/SHM 检查，可能让预检阶段在身份验证前创建 shm；若坚持检查，则合法 `CLOSED` 重启永远失败。

**建议**：把 S2 拆为“所有 DB：允许预存在 WAL/SHM 的只读识别，但不得修改；fresh 候选：必须不存在”；在 S3 后按分类校验已有 WAL/SHM 的 dev/ino/0600/nlink/UID；将“预检不创建/修改任何文件”明确为对目录项做前后差异，并在打开前用 stat 记录既有 WAL/SHM 身份；若 `query_only` 不能阻止 SHM 创建，明确采用 `readonly_shm`/VFS override 或把该路径标 `UNSUPPORTED`。

#### R6-M02（MEDIUM）：`/proc` 唯一 main fd 计数仍未直接证明该 fd 就是唯一 `*sql.Conn` 的 SQLite 主连接

- R6 已删除 watchdog fd（这是实质改进）并要求基线差集恰好 1 个 expected dev/ino fd、无 WAL/SHM、无其他 DB 类 fd；但 `/proc/self/fd` 只能读出“存在一个指向该 inode 的 fd”，无法从操作系统接口证明该 fd 由哪个 CGO `sqlite3*`/`*sql.Conn` 持有。`PRAGMA database_list` 返回路径字符串，不返回 fd number；`/proc` link 也不标注“SQLite main”。
- 设计把“基线差集 + 唯一 pinned 连接 + 路径 + dev/ino”作为关联（L663-664），但没有规定 `sql.Conn.Raw` 或受控 VFS/驱动接口来给出真实 fd；又仅在“现有驱动 API 无法满足”时要求自研 VFS（L669），未说明何种测试能证明当前 API 可行。
- 影响：在不恶意但存在实现 bug 的场景下——例如预检的另一个 fd 未关闭而 SQLite 实际打开错误文件——单看 expected inode 的唯一 fd 仍可能不足以证明连接对象直接使用它；这削弱了 R5-H02 要求的“SQLite connection fd 归属”。

**建议**：把 VFS/driver 或 `sql.Conn.Raw` 打通的 fd 身份接口提升为默认方案，并给出 `(sqlite3*, fd, dev, ino, path)` 的实测证据；若只能使用 `/proc` 差集，就在设计中明确它只是“相关性证据（PARTIAL）”，不能写成“已证明唯一 SQLite 连接”；补充“错误文件 + 无 watchdog + 伪造临时 fd 被清理后”的故障注入。

#### R6-M03（MEDIUM）：状态表 CHECK 约束会阻断 CLOSED→BROKEN 的条件更新；伪 SQL 有语法笔误

- 设计 L687 的约束① `CHECK(state='CLOSED' OR (initial_org_id IS NULL AND initial_admin_user_id IS NULL))`；当 CLOSED 行已有 initial IDs，按 L709/L710 执行 `UPDATE ... SET state='BROKEN'` 时若保留 IDs，约束①失败。设计没有规定 BROKEN 更新必须同时把 initial IDs 置 NULL（或为 BROKEN 状态单独放宽约束）。
- 同段写 `SELECT COUNT(*) FROM e2e_init_state==1` 不是合法 SQL 计数写法（应写 `SELECT COUNT(*) FROM e2e_init_state` 再与 1 比较），实现者照抄会得到语法错误。

**建议**：明确 CLOSED→BROKEN 的条件更新 SQL（将初始 ID 置 NULL，或拆分 CHECK 为允许 BROKEN/CLOSED 有 ID），并把计数伪 SQL 改为合法语句；把该 UPDATE 纳入 CLOSED 不完整故障注入测试。

#### R6-M04（MEDIUM）：管理员被删除或降级时的 fail closed 只在启动校验体现，运行期无明确即时处理

- 设计 L694 声称“后续人为降级/删除会触发 BROKEN/fail closed，不自动修复”，但 `ValidateClosedInitTx` 只在 Step B 与启动校验中出现（L690-697、L705），没有定义运行期管理员 API（`/api/admin/users/{id}` PATCH/DELETE）后的重验、冻结或停机规则。当前源码 `internal/server/admin.go:239-263` 允许其他超级管理员降级/删除非最后管理员（不是自己）；`admin.go:358-400` 只保护当前用户与最后一个 admin，初始管理员可被另一个 admin 删除。
- 影响：一次运行中，CLOSED 初始管理员可被删除/降级而服务继续以 CLOSED identity 提供 API；直到下次启动才可能 fail closed。这与“CLOSED 始终要求管理员、初始组织、成员关系完整”的表述不一致。

**建议**：明确运行期哪些写操作必须重新执行 `ValidateClosedInitTx`；若产品上接受“仅启动时校验”，把文字改为“重启时 fail closed”，并将运行期策略列入 AC；若要求即时 fail closed，规定 admin 删除/降级事务的条件与状态迁移策略。

#### R6-M05（MEDIUM）：`server.New` 的启动副作用拆分仍只是原则性要求，未给出可执行的接口边界

- 设计 L800/L808 承认 `server.New` 当前会执行 `normalizeLegacyTargets`、`purgeAuditLogs`、`purgeProcessData`、MCP/code/schedule/email 等启动操作（源码 `internal/server/server.go:84-98`），要求拆为无业务写入的装配与 `RunStartupRecovery`，或 E2E 临时配置 no-op 并测试证明。
- 设计没有列出拆分后的函数签名、哪些调用属于 `OPEN`（尚无用户）与 `CLOSED`、`normalizeLegacyTargets`（`aijob_target.go:412-433` 会 `ListAllAIJobs`/`UpdateAIJobTarget`）和审计/邮件清理（`audit.go:256-272`）在 `server.New` 中的精确去向。`LoadOrCreateSecret` 本身就是写 `app_secrets` 的 `d.conn` 路径，也未纳入 DBTX 列表。
- 风险：只需漏掉任一 `server.New` 中未被配置开关关闭的写路径，就会出现 S5 已验证 OPEN 之后的启动写入或 pinned connection 阻塞，违背 S0-S8/fail closed 语义。

**建议**：给出 `NewAssembleOnly`/`RunStartupRecovery` 的接口与调用清单，逐项标注 OPEN/CLOSED 是否执行、是否使用 DBTX、是否允许写 `app_secrets`；在 Phase 0 加源码级 grep/测试断言，禁止 `server.New` 在 guard 启用路径执行任何业务写。

#### R6-M06（MEDIUM）：route-probe 的 Iris API、routeID 与 routeSetHash 规范未落到可验证契约

- 设计 L584-585 要求 `/api/__e2e/routes` 返回 `{method,pathPattern,handlerID}` 与 `routeSetHash`，`route-probe` “按 Iris 实际路由表做只匹配不执行 handler/不访问 DB/无副作用”。Iris 确提供 `APIBuilder.GetRoutes()`、`GetRoutesReadOnly()` 和 `RouteExists(ctx, method, path)`（`core/router/api_builder.go:1074-1115`、`core/router/handler.go:697`），但设计没有定义：如何生成稳定 `handlerID`、`routeSetHash` 是否按排序后的 method+pattern+handlerID 计算、`RouteExists` 仅返回 bool 时如何取得 `matchedPattern/routeID`、带参数路径的 concrete path 如何生成。
- 缺少这些规范会导致 Harness 与 Go 两侧对同一路由集合算出不同 hash，或把 pattern 顺序差异误判为路由变更；也可能让 route-probe 依赖执行 handler。

**建议**：固定 `routeID` 为规范排序后的 `(method, pathPattern, routeName/handlerName)` 摘要；固定 routeSetHash 的 JSON/排序规则；明确 route-probe 使用 `GetRoutesReadOnly()` 静态匹配或专门只匹配 API，不得调用 handler；为参数化路由提供 deterministic concrete path 构造函数和测试向量。

### 3.4 LOW

#### R6-L01（LOW）：§0.1 的 identity 状态枚举仍包含 `DISABLED`，与 §4.3.1/AC-21 的“启用态端点仅 OPEN/INITIALIZING/CLOSED”不完全一致

L37 仍写 `initEndpointState` 为 `DISABLED|OPEN|INITIALIZING|CLOSED`，L417 与 AC-21 已改为启用 guard 时仅暴露 `OPEN|INITIALIZING|CLOSED`（DISABLED 不注册端点）。建议统一 §0.1 措辞。

#### R6-L02（LOW）：§10.6 Mermaid 的 `EXIST --> INITIALIZING/CLOSED不完整` 分支在流程图结构中挂在 valid OPEN/CLOSED 之后，语义不可达

§10.6 中 `S3 --> valid OPEN/CLOSED --> EXIST`，之后从 `EXIST` 分出 `INITIALIZING/CLOSED不完整` 的 `BRK`；但 `INITIALIZING/CLOSED 不完整` 是 S3 的分类结果，不是 valid OPEN/CLOSED 后的结果。建议从 `S3` 增加独立分支到 `BRK`，并同步 §10.3/§5.1.2.4。

#### R6-L03（LOW）：文档头日期/元数据与少量措辞未同步

首部 `日期：2026-12-17` 与 R6 修订记录 `2026-12-18` 未统一；`R5-L03` 声称修正的 `initEndpointState` 枚举只在部分段落一致；这些不影响技术边界，但降低审计可读性。

---

## 4. R5 问题闭环矩阵

> 结论口径：`PASS` = R6 设计文本和可核对源码证据已覆盖该原问题；`PARTIAL` = 关键部分已改但仍有明确缺口；`FAIL` = 未解决或修订制造了新的自相矛盾；`UNKNOWN` = 只能由未来实现/运行时证明。所有实现项仍为 `UNKNOWN（IMPLEMENTATION PREREQUISITE）`。

| 原问题 | 级别 | R6 修订位置 | 是否真正解决 | 剩余风险/结论 |
|---|---|---|---|---|
| R5-H01：`mode=rw` 无创建与预检前不写库无法由驱动/DSN 保证 | HIGH | 文档头；§0.1；§5.1.2.1 L646-660；§5.1.2.3；§5.1.2.6；AC-01/10/22/25 | **PARTIAL**：本地 SQLite 3.54.1 `sqlite3ParseUri()` 在 `mode=rw` 时把 flags 的 CREATE 清掉（`sqlite3-binding.c:191647-191684`）；DSN 禁 `_journal_mode`、`_query_only=1`、禁普通路径、Phase 0 缺失路径实测均有明确设计。但 S2 的“无 WAL/SHM”与既有 DB 冲突（R6-M01），`query_only` 也不是 VFS 只读；真实 Phase 0 尚未执行。 | 设计方向成立，实施证明 `UNKNOWN`；必须覆盖 phase0 + R6-M01 |
| R5-H02：watchdog fd 满足“至少一个 fd”复核 | HIGH | §0.1；§3.1；§4.3.2；§4.8；§5.1.2.1 L661-669；§5.1.2.3；AC-01/03/10/22/28 | **PARTIAL**：watchdog 已删除，要求基线差集恰好 1、无其他 DB 类 fd、Harness 独立计数；但这仍不能从 OS 直接证明该 fd 属于唯一 `*sql.Conn`（R6-M02）。VFS/driver 只是“若无法满足”的后备，未定强制验收。 | 核心谎报风险下降，但证明链仍为相关性；实现 UNKNOWN |
| R5-H03：迁移/`markInterruptedRuns` 在状态验证前执行 | HIGH | §0.1；§4.3；§5.1.2.4/5.1.2.6/5.1.3；§10.6；AC-06/10/22 | **FAIL**：S0-S8 顺序和 `db.Open` 禁用明显改善；但单事务 migration 与 golang-migrate `NoTxWrap`/ensureVersionTable/SetVersion 冲突，Step B 先 `ValidateClosedInitTx` 再置 CLOSED 必失败，且全库 pinned connection 与 `server.New`/LoadOrCreateSecret 冲突（R6-H01/H02）。 | 不可按当前设计实现；需 R7 修订 |
| R5-M01：父目录/路径 TOCTOU 与 dirfd | MEDIUM | §5.1.2.2 L671-675；§5.1.2.3；AC-01/25 | **PASS（设计）**：dirfd/openat2、父目录 dev/ino、关闭探测 fd、路径替换测试均已写明；具体 openat2/逐级 openat 能力仍由 Phase 0 证明。 | 残余内核 TOCTOU/同 UID 不在威胁模型，UNKNOWN |
| R5-M02：WAL/SHM 身份/权限/生命周期 | MEDIUM | §5.1.2.3 L677-683；§5.1.2.6；AC-01/03/10/22 | **PARTIAL**：dev/ino、0600、nlink、UID、fd 记录、umask 和 checkpoint 稳定性验证均加入；但 S2 的“无 WAL/SHM”使既有 DB 预存 WAL/SHM 无法通过（R6-M01），且 `query_only` 不阻止 shm 创建。 | 需要拆 fresh/existing 预检；实现 UNKNOWN |
| R5-M03：CLOSED 完整性与只读接口 | MEDIUM | §5.1.2.4 L685-697；§5.1.2.5；§4.8；§5.1.4；AC-10/21/22 | **PARTIAL**：`ValidateClosedInitTx` 精确 SQL、initial IDs、org/user_orgs active、`GetClosedInitSummaryTx` 和 userinfo 后置均已补；但 Step B 的调用顺序和状态 CHECK 冲突（R6-H02/R6-M03），运行期管理员删除/降级只在下次启动检验（R6-M04）。 | 总体契约成立但不可按字面执行；实现 UNKNOWN |
| R5-M04：DBTX 接口缺口与事务所有者 | MEDIUM | §5.1.2.5 L718-786；§5.1.3；AC-22 | **PASS（初始化范围内）**：接口补齐 `EmailTakenTx`/`FindUserIDByNameTx`/`EnsureUserOrgTx`/`SeedUserOrgFeaturesTx` 等，统一 `*sql.Conn.BeginTx` 与 `tx`；但该范围没有覆盖全库 181 个业务方法和 `LoadOrCreateSecret`（R6-H01）。 | 初始化 DBTX 合同成立；全局运行期问题另列 HIGH |
| R5-M05：PID/net namespace 与 Chrome CDP 允许规则 | MEDIUM | §4.7.0-§4.7.3；§4.8；AC-27/03 | **PASS（设计）**：明确最外层 PID namespace、同 netns、`/proc` hidepid、稳定双扫、`cdpAllowedHolders` 逐成员/PPID/UID/exe/helper 验证，不能证明即 UNSUPPORTED；环境依赖仍是 UNKNOWN。 | 需在真实隔离 VM 验证，不能以文档当实现 |
| R5-M06：Vite 依赖/运行时守卫/watcher/route-probe | MEDIUM | §4.8.1 L571-589；§6.1；AC-23/28/30 | **PARTIAL**：依赖清单、冻结配置、watcher 心跳/overflow、权威路由和 OPTIONS 204 禁止均有覆盖；但守卫对 Vite 自身 esbuild/worker 的冲突与新风险未处理（R6-H03），route-probe 契约未完全定义（R6-M06）。 | 需 R7 明确 Vite 允许子进程/worker 模型与 route 规范 |
| R5-M07：PGID 逐成员/取消/CLEANUP_FAILED | MEDIUM | §4.2/§4.4/§4.8.2；§7.2/7.3；§10.4/10.5；AC-04/07/09/24/26/28 | **PASS（设计）**：逐 PID/逐成员验证、pidfd、不 killpg、OUTCOME_UNKNOWN、CLEANUP_FAILED 保留现场与 DESTROYED 条件均已明确；实现/故障注入 UNKNOWN。 | 自动清理对 SIGKILL/脱离会话/崩溃的边界保留 UNKNOWN |
| R5-M08：watcher fallback 与 size=0 口径 | MEDIUM | §0.1；§5.1.2.2/5.1.2.4；AC-25/28 | **PARTIAL**：watcher fallback 措辞基本删除，fresh size=0/既有非零口径已改；但 S2 仍写无 WAL/SHM，与既有 OPEN/CLOSED 的 WAL/SHM 预存要求冲突（R6-M01）。 | 需做最后的一致性修订 |
| R5-L01：§4.8.3 悬空引用 | LOW | §4.8 | **PASS**：正文不再引用 §4.8.3（仅闭环表保留历史字样）。 | — |
| R5-L02：§14 `1.md`/8 vs 9 文件错误 | LOW | §14；§16.3 R3-M11 | **PASS**：§14 与审查前 9 个未跟踪文件一致，`1.md` 不存在；本报告新增后将变为 10 个。 | 审查后状态需记录 |
| R5-L03：`不宣称 nonce`/TOCTOU/AC-21 枚举 | LOW | §4.3；§4.3.1；§13；§16.4/16.5 | **PARTIAL**：AC-21 与 §4.3.1 已改正，笔误基本消失；§0.1 L37 仍保留 `DISABLED|...` 枚举（R6-L01）。 | 文档一致性问题，非阻断 |

---

## 5. R6-01～R6-03 重点审查结果

### R6-01：SQLite 打开语义、无创建与 `query_only` — **PARTIAL（设计方向正确；实现 UNKNOWN）**

- `go-sqlite3 v1.14.53` 的普通路径会剥离 `?` 后面的参数（`sqlite3.go:1762-1764`），并始终向 `_sqlite3_open_v2` 传 `SQLITE_OPEN_READWRITE|SQLITE_OPEN_CREATE`（`:1775-1776`）；`_sqlite3_open_v2` 在有 `SQLITE_OPEN_URI` 时让 SQLite 解析 `file:`（`:62-68`）。
- SQLite 3.54.1 的 `sqlite3ParseUri()`（`sqlite3-binding.c:191647-191684`）在 `mode=rw` 时把 `flags` 改为 `SQLITE_OPEN_READWRITE` 并去掉 `SQLITE_OPEN_CREATE`；因此在当前 bundle 源码语义下，`file:` URI + `mode=rw` 的“缺失路径不创建”是有依据的，但仍必须以 Phase 0 实测为准（设计本身也标 `UNSUPPORTED` 边界）。
- `_query_only=1` 由驱动在连接初始化调用 `PRAGMA query_only = 1`（`sqlite3.go:2041-2045`），只限制 SQL 写入，不等同于 OS 级只读 fd；WAL/SHM 的 VFS 打开/创建路径仍可能发生（`sqlite3-binding.c:45686-45699`）。设计需在 R6-M01 中把 existing WAL/SHM 的预检与 `query_only` 的边界写清。

**判定**：`mode=rw` 和禁 `_journal_mode` 的修订有源码证据，R5-H01 的核心驱动语义可判 PASS（设计）；但整个“打开前零写入”叙述仍受 R6-M01 的 S2 冲突影响，**整体 PARTIAL**。

### R6-02：pinned `*sql.Conn`、FD/dev+ino/路径/`PRAGMA database_list` 与 WAL+SHM — **PARTIAL**

- 取消 watchdog fd、关闭探测 fd、基线差集恰好 1 个 main DB fd、再次记录 dev/ino/规范路径是相对 R5 的实质改进；Harness 独立 `/proc/<goPid>/fd` 也要求同样计数。
- 但 `PRAGMA database_list` 只给 path，不给 fd；`/proc` 仅给 inode/path；它不能从操作系统层证明那个 fd 属于哪个 `*sql.Conn`（R6-M02）。另外 `OpenVerified` 没有定义通过 `sql.Conn.Raw` 或受控 VFS 取到真实 fd 的实现；VFS 方案被放在“若 API 无法满足”的条件里而非强制验收。
- WAL/SHM 的 0600/nlink/UID/dev+ino/fd 记录与 checkpoint 稳定性验证方向正确，但既有 DB 的预存 WAL/SHM 与 S2 无 WAL/SHM 冲突（R6-M01）；`query_only` 不在 VFS 层阻止 shm 创建。

**判定**：PARTIAL。没有 R5-H02 的 watchdog 漏洞了，但“从 OS 证明 SQLite 实际连接 fd”仍未闭合，且 WAL/SHM 预检契约需修正。

### R6-03：S0-S8、只读分类、fresh bootstrap 与 `markInterruptedRuns` — **FAIL**

- S0-S8 的方向正确：先 config/路径/只读预检/分类，再 fresh 单事务 bootstrap 或 existing 只读校验，最后 secret/server/恢复/listener；`db.Open` 被禁用，`markInterruptedRuns` 只在有效 CLOSED 后调用。
- 但执行链路按当前源码与设计文字不可同时成立：单事务全部 migration 与 golang-migrate `NoTxWrap`/`ensureVersionTable`/`SetVersion` 冲突；`ValidateClosedInitTx` 在 CLOSED 更新前调用，且它要求 state=CLOSED；`roles` 种子与“所有非元数据表为 0”冲突；全库 pinned connection 与 `server.New` 的 `d.conn`/181 个方法冲突。
- 因而 R5-H03 的核心问题（状态验证前写入）虽已从顺序上修复，**新的执行契约在字面上会导致 fresh bootstrap 必失败或实现者绕过关键检查**，不能批准。

---

## 6. R5-M01～R5-M08 审查结果（对应 §5.1.2 的 R6 修订）

| 编号 | 原问题摘要 | R6 修订 | 结论 | 仍需处理 |
|---|---|---|---|---|
| M01 | 父目录/路径 TOCTOU、dirfd | `openat2`/逐级 dirfd、父目录 dev/ino、探测 fd 关闭 | **PASS（设计）** | Phase 0 openat2 可用性、同 UID 残余 UNKNOWN |
| M02 | WAL/SHM 身份/权限/生命周期 | dev/ino、0600、nlink、UID、fd、umask、checkpoint 检查 | **PARTIAL** | S2“无 WAL/SHM”与 existing 冲突（R6-M01） |
| M03 | CLOSED 完整性精确 SQL/接口 | `ValidateClosedInitTx`、initial IDs、`GetClosedInitSummaryTx`、userinfo | **PARTIAL** | Step B 调用顺序/CHECK 冲突；运行期删除/降级未重验（R6-M03/M04） |
| M04 | DBTX 方法缺口/事务所有者 | 完整方法声明、`*sql.Conn.BeginTx` 唯一所有者 | **PASS（初始化范围）** | 全库 181 方法和 LoadOrCreateSecret 的 pinned connection 未设计（R6-H01） |
| M05 | PID/net namespace、Chrome CDP 允许多进程 | 最外层 PID ns、hidepid、稳定双扫、`cdpAllowedHolders` | **PASS（设计）** | 隔离 VM/真实 Chrome helper 架构 UNKNOWN |
| M06 | Vite 依赖清单/运行时守卫/watcher/route-probe | 完整清单、冻结配置、preload、父目录 watcher、权威路由 | **PARTIAL** | 阻断所有子进程与 Vite esbuild/Worker 冲突（R6-H03），route-probe 规范不足（R6-M06） |
| M07 | PGID 逐成员/CLEANUP_FAILED | 逐 PID 验证、pidfd、OUTCOME_UNKNOWN、保留现场 | **PASS（设计）** | 实现/故障注入 UNKNOWN |
| M08 | watcher fallback/size=0 口径 | fallback 删除、fresh 0/既有非零区分 | **PARTIAL** | S2 WAL/SHM 仍与 existing 矛盾 |

---

## 7. AC-01～AC-30 审查矩阵

> 本矩阵判定“设计文本是否足以支持该验收项”；所有实现验收仍为 `UNKNOWN（IMPLEMENTATION PREREQUISITE）`，不得把本表 PASS 当作实现 PASS。

| AC | 设计审查判定 | 主要缺口/理由 |
|---|---|---|
| AC-01 | **PARTIAL** | 临时 DB 流程设计完整；受 R6-M01 S2 WAL/SHM 冲突与 R6-M02 fd 归属证明限制 |
| AC-02 | **PASS** | AI off、schedule/email/schedule 关闭、env 清洗、无上游请求有源码依据 |
| AC-03 | **PARTIAL** | socket 全持有者/命名空间规则完整；pinned fd 归属仍为相关性证据；S2/WAL 矛盾 |
| AC-04 | **PASS** | 逐成员验证、pidfd、CLEANUP_FAILED、人工流程完整 |
| AC-05 | **PASS** | 临时 runRoot/DB、真实默认 DB 保护、前后 stat 要求完整 |
| AC-06 | **FAIL** | S0-S8 顺序文字已写，但 migration 单事务/golang-migrate 及 Step B Validate 时序冲突 |
| AC-07 | **PASS** | pids.json、逐成员验证、TERM→KILL→wait、cleanup.json 完整 |
| AC-08 | **PASS** | 失败产物、脱敏、preview.log 收集完整 |
| AC-09 | **PASS** | 成功清理、CLEANUP→DESTROYED 条件完整 |
| AC-10 | **FAIL** | Phase R/I 身份/DB 流程完整，但 fresh bootstrap/单 pinned/Validate 顺序不可实现 |
| AC-11 | **PASS** | 禁 fetch mock、禁 test-token、真实 API 要求明确 |
| AC-12 | **PASS** | 真实 API 造数、runId 前缀、临时 DB 清理明确 |
| AC-13 | **PASS** | 真实 /api、AI off 503、local-stub loopback 明确 |
| AC-14 | **PASS** | AI_MODE=real 拒绝、stub 强校验、无真实凭据明确 |
| AC-15 | **UNKNOWN** | 真实事件场景尚未实现/验证 |
| AC-16 | **UNKNOWN** | CDP 可见性/生命周期模拟能力未验证 |
| AC-17 | **PASS** | 不修改 PetLayer/Pet2D/FeatureFlags/UIWorld 边界明确 |
| AC-18 | **PASS（设计）** | CI 三 job 设计完整；实际无 CI 的文件仍 FAIL/UNKNOWN |
| AC-19 | **PASS** | Chrome CDP + Python websockets，无 Playwright/Selenium |
| AC-20 | **UNKNOWN** | 两次重复运行未执行 |
| AC-21 | **PARTIAL** | identity 字段/协议/无回显完整；§0.1 与 §4.3.1 的 DISABLED 枚举仍有轻微不一致 |
| AC-22 | **FAIL** | 状态机/DBTX/CAS/提交未知文本完整，但 migration 单事务、checksum、roles 计数、Step B Validate 顺序冲突 |
| AC-23 | **PARTIAL** | Mode A 构建/代理/冻结配置完整；Vite 守卫阻断子进程与自身 esbuild 冲突，Worker 未覆盖 |
| AC-24 | **PARTIAL** | Mode B smoke 明确；但同一 Linux Go 后端仍受全局 pinned connection/启动链缺口影响 |
| AC-25 | **PARTIAL** | DIRFD/路径/配置绑定明确；S2 无 WAL/SHM 与既有 OPEN/CLOSED 冲突 |
| AC-26 | **PASS** | PGID/SIGKILL/脱离会话/CLEANUP_FAILED 边界如实记录 |
| AC-27 | **PASS（设计）** | 隔离环境/可见性/Chrome CDP 允许规则完整；实际环境 UNKNOWN |
| AC-28 | **PARTIAL** | 退出 watcher/guard/取消状态机明确；Vite 子进程/Worker 守卫与 route-probe 规范仍有缺口 |
| AC-29 | **PASS** | 信任边界、nonce/runId 可见性、OUTCOME_UNKNOWN/CLEANUP_FAILED 说明清楚 |
| AC-30 | **PARTIAL** | Mode A 冻结/路由/实例 token/代理路径完整；Vite 守卫可行性与 route-probe 契约不足 |

---

## 8. S0-S8 启动顺序审查

| 阶段 | 设计内容 | 审查 | 关键理由 |
|---|---|---|---|
| S0 Harness 创建 | runRoot/data/test.db、记录 dev/ino、确认无 WAL/SHM/journal | **PASS（设计）** | 路径/权限/独占创建均有明确步骤；具体 Python dirfd 实现 UNKNOWN |
| S1 Go 配置与路径身份 | 同字节 config、openat2/dirfd、关闭探测 fd、边车锁 | **PASS（设计）** | 同字节哈希解析/父目录身份/边车锁合理；openat2 可用性 UNKNOWN |
| S2 SQLite 只读预检 | file: URI mode=rw query_only、pinned Conn、fd 差集、无 WAL/SHM、stat 不变 | **FAIL/PARTIAL** | “无 WAL/SHM”与 existing OPEN/CLOSED 预存 WAL/SHM 冲突；query_only 不阻止 VFS 打开/创建 shm（R6-M01） |
| S3 只读分类 | sqlite_master/schema_migrations/e2e_init_state/业务表 | **FAIL/PARTIAL** | 业务表全空规则与迁移种子 roles/ FTS shadow 表冲突；schema_migrations 无 checksum；分类逻辑不可直接执行（R6-H02） |
| S4 分支处理 | Fresh 授权 WAL→单 BEGIN IMMEDIATE migration/bootstrap；existing 只读；INITIALIZING 目标 BROKEN | **FAIL** | golang-migrate `NoTxWrap`/ensureVersionTable/SetVersion 不能在一个外层事务内运行；Step B Validate 时序冲突（R6-H02） |
| S5 状态验证 | Fresh OPEN/empty；existing OPEN/CLOSED 的 ValidateClosedInitTx/身份/WAL/SHM | **PARTIAL** | Read-only validation 方向正确；依赖 S4 可执行且 ValidateClosedInitTx 在状态已为 CLOSED 后调用；当前伪代码不满足 |
| S6 服务注册 | 有效 OPEN/CLOSED 后 LoadOrCreateSecret/static/server.New；不调用 markInterruptedRuns | **FAIL/PARTIAL** | `LoadOrCreateSecret` 与 `server.New`/181 DB methods 均走 `d.conn` 池，与 pinned conn/MaxOpenConns(1) 冲突；server.New 副作用拆分仅原则（R6-H01/M05） |
| S7 业务恢复 | 仅有效 CLOSED 执行 RunStartupRecovery/markInterruptedRuns；OPEN 跳过 | **PASS（设计）** | 条件与顺序正确；需完整纳入 `normalizeLegacyTargets`/audit/mail purge 的归属 |
| S8 HTTP listener | 最后绑定 127.0.0.1、注册 identity/正常 API | **PASS（设计）** | fail-closed 后才 listen 的方向正确；启动失败仍须关闭 |

---

## 9. 新发现问题与修订建议汇总

1. **R6-H01（HIGH）**：全库 pinned `*sql.Conn` 与现有 `DB.conn *sql.DB`/181 个 DB 方法/223 处 server 调用/`LoadOrCreateSecret`/`server.New` 不兼容；`MaxOpenConns(1)` 会阻塞池查询。需定义全局 DBTX/per-request connection 契约或明确初始化窗口方案，并在 Phase 0 改造。
2. **R6-H02（HIGH）**：`golang-migrate` 的 `NoTxWrap`/`ensureVersionTable`/`SetVersion` 与“单 BEGIN IMMEDIATE 全部 migration”冲突；`schema_migrations` 无 checksum；migration 种子 `roles` 与“所有业务表 0 行”冲突；Step B 在 state=CLOSED 前调用 `ValidateClosedInitTx` 必失败。需重写 bootstrap 合同或替换迁移执行器。
3. **R6-H03（HIGH）**：Vite preload 阻断所有子进程会阻断 Vite/esbuild 必需的 `child_process.spawn`，且 Worker_threads 未被定义覆盖。需定义 esbuild/Worker 允许清单与逐项验证，或 Mode A UNSUPPORTED。
4. **R6-M01**：S2 的“无 WAL/SHM”与 existing OPEN/CLOSED 预存 WAL/SHM 冲突；`query_only` 仅 SQL 级，不阻止 VFS shm 打开。
5. **R6-M02**：`/proc` 唯一 main fd 计数不能直接证明 fd 属于唯一 `*sql.Conn`；需 VFS/`sql.Conn.Raw` 取得 fd 或把声明降级为相关性。
6. **R6-M03**：`e2e_init_state` CHECK 会在 CLOSED→BROKEN 时失败；`SELECT COUNT(*) FROM e2e_init_state==1` 伪 SQL 语法错。
7. **R6-M04**：管理员删除/降级仅在启动 `ValidateClosedInitTx` 时可见，运行期无即时 fail closed 规则。
8. **R6-M05**：`server.New` 的 normalize/purge/secret 写入与 DBTX 改造未细化，无法验证“S5 前无业务写入”。
9. **R6-M06**：route-probe 的 routeID/routeSetHash/matchedPattern 生成规则未定义；Iris 有 `GetRoutesReadOnly`/`RouteExists` 可复用，但设计未点名接口。
10. **R6-L01～L03**：§0.1 DISABLED 枚举、§10.6 分支、文档日期与 SQL 笔误需同步。

---

## 10. Mermaid 与跨章节一致性

- **代码围栏**：设计文档 26 条 ``` 围栏（13 对），8 个 `mermaid` 块全部闭合；无替换字符 `U+FFFD`；AC-01～AC-30 连续无缺号。
- **静态结构**：flowchart 的 `subgraph/end` 与 sequence 的 `alt/opt/loop/end` 计数平衡；stateDiagram 没有孤立 end 结构。
- **渲染验证**：本机无 `mermaid`/`mmdc`，未执行渲染器解析/渲染，`UNKNOWN`；不能把静态检查写成渲染 PASS。
- **语义一致性**：仍存在 §0.1 与 §4.3.1 的 `DISABLED` 端点枚举不一致（R6-L01）；§10.6 的 INITIALIZING/CLOSED 不完整分支挂在 EXIST 之后，与 S3 分类语义不符（R6-L02）；§10.1/§10.6 的“单 BEGIN IMMEDIATE 全 migration”无法从 §5.1.2.6 的当前迁移实现推导（R6-H02）。
- **章节覆盖**：§0–§16 齐全；§16.4 标注 R6 复核见 §16.5；§14 的“审查前 9 个未跟踪文件”与实测一致；本报告新增后审查后为 10 个未跟踪文件。

---

## 11. Stage 10.1A-3 设计准入结论

**不具备设计准入条件；不批准进入 Stage 10.1A-3。** 原因：存在 3 项 HIGH（R6-H01/H02/H03）及 6 项 MEDIUM。必须先进行 R7 定点修订并重新独立审查；在完成治理前不得实施 Harness、不得启动真实 E2E、不得修改生产代码。

R6 中可以保留的设计改进：
- 删除 watchdog fd、改用边车锁与单 pinned connection 的方向正确，但必须补全全库 DB 访问改造契约。
- `file:` URI + `mode=rw` 与禁 `_journal_mode` 的 SQLite 打开语义有源码依据，应保留并做 Phase 0 缺失路径/替换路径实测。
- S0-S8 的先验证后启动方向正确，应保留；但必须修正 migration 执行器与 Step B 状态校验顺序。
- 逐 PID/逐成员清理、CLEANUP_FAILED 现场保留、OUTCOME_UNKNOWN 不重试/不复用 DB 的方向应保留。

---

## 12. 给项目负责人的学习要点（本场景关键概念）

1. **`mode=rw` 不是“不加 CREATE”文字**：`go-sqlite3` 默认给 C 层传 `SQLITE_OPEN_READWRITE|SQLITE_OPEN_CREATE`；只有 `file:` URI 且 SQLite 的 URI 解析器看到 `mode=rw` 时，才会把 CREATE 从 flags 清掉。因此必须用真实驱动做“缺失路径不创建文件”的实测；只用普通路径 DSN 加 `mode=rw` 会被驱动剥掉查询参数，仍然创建文件。
2. **`PRAGMA query_only=1` 是 SQL 级栅栏，不是内核只读 fd**：它阻止 SQL 写入事务，但 SQLite 的 VFS 仍可能打开/创建 `-wal`、`-shm` 等辅助文件；`query_only` 也不能替代 `/proc`/stat/文件身份检查。
3. **`*sql.Conn` 和 `*sql.DB` 池不是同一个概念**：`SetMaxOpenConns(1)` 后把唯一的 `*sql.Conn` 取出来长期持有，任何仍走 `d.conn`（`*sql.DB`）的方法都会等待这个唯一连接。所谓“单一 pinned 连接”如果扩展到整个服务，必须把全部数据库访问改成同一 pin/DBTX 通道，否则会阻塞或暗中再开连接。
4. **Step A 和 Step B 有意分为两个事务**：Step A 把 OPEN 提交成 INITIALIZING，Step B 再把 INITIALIZING 提交成 CLOSED；中间崩溃会在下一次启动被识别为 INITIALIZING 并 fail closed。这不是“两个步骤必须在同一事务”，关键是每个事务的 CAS、RowsAffected、崩溃后不自动 CLOSED。
5. **`golang-migrate` 的版本表没有 checksum**：其 SQLite 表只有 `version` 和 `dirty`；`NoTxWrap` 会让单条 migration 直接 `db.Exec`，`SetVersion` 自己开事务。设计想要“一个外层事务覆盖全部 migration”，就必须不用这套执行方式，或明确接受每一步单独提交并设计 partial-migration 恢复/拒绝规则。
6. **`/proc` 能证明进程/文件描述符的可见事实，不能自动证明对象归属**：`/proc/<pid>/fd` 显示 inode/path，`/proc/net/tcp` 显示 socket inode；但要证明某个 fd 属于 SQLite 的 `sqlite3*` 连接，需要驱动/VFS 暴露实际 fd，或把“唯一 fd 计数”明确降级为相关性证据。
7. **`starttime` 与 pidfd 是防 PID 重用的一对**：读 `/proc/<pid>/stat` 的 starttime 确认是同一进程；向已验证 pidfd 发信号避免验证后 PID 被复用。只凭 PID 或只凭 PGID 都不是安全归属证明。
8. **`CLEANUP_FAILED` 不是普通失败**：它表示无法证明进程/端口/DB fd 全部释放，必须保留 runRoot 现场、不能报“已安全终止”。`OUTCOME_UNKNOWN` 表示写请求已发出但结果未知，绝不能重试初始化、继续测试或复用该 DB/runRoot。

---

## 13. 审查后文件与 Git 状态声明

- 审查前：`main`，HEAD `9bb61b303d2faeb636e6115ebbd3e22480e29d65`；9 个未跟踪文档，0 个已跟踪修改。
- 本报告唯一新增：`frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW_R6.md`。
- 未修改设计报告、R1-R5 报告、源码、测试、配置、依赖、CI 或数据库；未运行测试；未启动/停止服务；未安装依赖；未执行 Git add/commit/push；未部署；未开始 Stage 10.1A-3。
- 本报告完成后停止，等待项目负责人审核；不自行修复上述问题。

（第六轮独立审查结束：总体 FAIL，0 BLOCKER、3 HIGH、6 MEDIUM、3 LOW。）
