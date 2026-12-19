# 阶段 10.1A-2：E2E Harness 设计第七轮独立审查报告（R7）

> 文档类型：只读独立审查报告（仅新增本文件）。  
> 审查日期：2026-12-18。  
> 项目路径：`/data/workspace/tmp/workbench`。  
> 被审查设计：`frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_DESIGN.md`（1521 行 / 347547 字节，SHA-256 `c999162f03a987729521ba3e799a6e3efbf878450ae93ec3f1e85678790afc62`）。  
> 前轮报告：`frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW_R6.md`（346 行 / 45682 字节，SHA-256 `3fb702fbdea90bc01e9b196707b1f8409f0a8a28e9d927c776f690dfb6e65171`）。  
> 约束遵守：仅新增本审查报告；未修改设计文档、R1-R6 报告、源码、测试、配置、依赖或 CI；未启动/停止服务；未访问/修改数据库；未运行测试；未安装依赖；未执行 Git add/commit/push；未部署；未开始 Stage 10.1A-3。

---

## 1. 基线、范围与材料

### 1.1 审查前基线（实测）

| 项目 | 实测值 | 判定 |
|---|---|---|
| 项目根目录 | `/data/workspace/tmp/workbench` | 一致 |
| 分支 / HEAD | `main` / `9bb61b303d2faeb636e6115ebbd3e22480e29d65` | 一致 |
| 设计文档 | 1521 行 / 347547 字节，SHA-256 `c999162f03a987729521ba3e799a6e3efbf878450ae93ec3f1e85678790afc62` | R7 修订基线 |
| 前轮 R6 报告 | 346 行 / 45682 字节，SHA-256 `3fb702fbdea90bc01e9b196707b1f8409f0a8a28e9d927c776f690dfb6e65171` | 未修改 |
| Git 工作区 | 10 个未跟踪文档、0 个 tracked 修改（审查前） | 与 §14 一致 |
| R7 报告 | 审查前不存在 | 本报告为唯一新增 |

### 1.2 审查范围

逐段审阅设计 §0-§16，重点复核 R6 的 3 HIGH / 6 MEDIUM / 3 LOW 是否被 R7 真正解决，并核对 R7 新引入的 `singleOpenConnector`、`BootstrapFresh`、`ValidateClosedInitDataTx`、Vite esbuild/Worker 允许清单、route-probe 契约、运行期 CLOSED 不变量、`S5.5` 等改动与源码事实的一致性。另专门核对 R7 文档未覆盖的 SQLite 连接级 PRAGMA 状态（`query_only`、`foreign_keys`）、sqlite-vec 扩展（`sqlitevec.Auto`）、`server.New` 的 RAG 启动副作用。

### 1.3 实际对照的源码/依赖（只读）

- `internal/db/db.go:136-161`：`db.Open` 的 `sqlitevec.Auto()`（L144）与打开 DSN `?_journal_mode=WAL&_busy_timeout=...&_foreign_keys=on`（L146）；`SetMaxOpenConns(1)`（L150）；首次 `migrate()` 与 `markInterruptedRuns()`（L153-160）。
- `internal/db/migrate.go:48-50`：`NoTxWrap: true` 的注释（“SQLite 的 PRAGMA foreign_keys 在事务内是 no-op”）；`detectBaseVersion`（L89-106）。
- `internal/db/rag.go:33-76,81-100`：`EnsureVecIndex`（可 `DROP TABLE`/`DELETE`/`CREATE VIRTUAL TABLE ... USING vec0`/`INSERT rag_meta`）与 `EnsureFTS`（可 `CREATE VIRTUAL TABLE file_chunk_fts` + 回填）。
- `internal/server/server.go:171-184`：`server.New` 在 `cfg.AI.Embedding.Enabled()` 时调用 `database.EnsureVecIndex`/`EnsureFTS`。
- `cmd/workbench/main.go:71-78`：`main` 直接 `db.Open(dbPath)`，随后 `database.LoadOrCreateSecret`。
- `internal/sqlitevec/vec.go:25-29`：`Auto()` 调用 `sqlite3_auto_extension(sqlite3_vec_init)`，注释明确要求“应在打开首个连接前调用一次”。
- `github.com/mattn/go-sqlite3@v1.14.53/sqlite3.go:1643-1656`（`_query_only` 解析）、`:2041-2046`（`PRAGMA query_only = %d`）、`:1565-1578/2013-2018`（`_foreign_keys` 解析/执行）、`:1138-1210`（`Exec` 多语句）。
- `github.com/mattn/go-sqlite3@v1.14.53/sqlite3_opt_foreign_keys.go`：`SQLITE_DEFAULT_FOREIGN_KEYS` 需 `sqlite_foreign_keys` build tag；`Makefile:15` 的 `GO_TAGS := sqlite_fts5` 未包含该 tag → 普通构建的 SQLite 默认 `foreign_keys=OFF`。
- `internal/db/migrations/000001_core.up.sql:36-37,49-50`（`user_orgs`/`user_org_feature` 的 `ON DELETE CASCADE`）；`000003_files_rag.up.sql:35`（FTS5 虚拟表）；`000022_drop_job_state_content.up.sql:4-6`（`ALTER TABLE ... DROP COLUMN`）；`000031_user_org_feature_task_email.up.sql`。

### 1.4 方法与限制

只读文件审阅、哈希/行数列举、源码对照、静态结构检查。未运行服务/浏览器/数据库/迁移/测试；Mermaid 仅做围栏与关键字结构统计（本机无 mermaid/mmdc，`UNKNOWN`）。

---

## 2. 总体结论

**总体结论：FAIL。0 BLOCKER、2 HIGH、3 MEDIUM、2 LOW。不批准进入 Stage 10.1A-3；需 R8 定点修订并再次独立审查。**

R7 对 R6-H01/H02/H03 的主体设计修复方向成立：全库 pinned 连接改为 S2-S5 启动窗口 + S5.5 归还，`BootstrapFresh` 改为直接执行 embed SQL 的单事务，Vite esbuild/Worker 允许清单与 route-probe 契约已有可核对描述。R6 的 M01-M06/L01-L03 基本按预期修订。

但 R7 引入了两个影响启动可用性与数据完整性的 HIGH 缺口：

1. **R7-H01**：`_query_only=1` 写在 OpenVerified DSN 里且是**连接级状态**。R7 的“有效 CLOSED”分支（L708）和 S5.5（L805）都没有把它改回 0；S5.5 只是 `pinnedConn.Close()` 归还同一个 `*sql.DB` 单开池（`singleOpenConnector` 只允许这一个物理连接）。随后 S6 的 `LoadOrCreateSecret`（`internal/db/secrets.go:16,26,38`）与 S7 的 `markInterruptedRuns`（`internal/db/db.go:170-196`）都要写 `app_secrets`/业务表，在 `query_only=1` 的连接上会返回 `SQLITE_READONLY`。只有 Fresh 行（L803）和有效 OPEN 行（L707）写了 `query_only=0`，CLOSED/INITIALIZING 的写路径不成立。

2. **R7-H02**：`db.Open` 现有 DSN 带 `_foreign_keys=on`（`internal/db/db.go:146`），而 OpenVerified DSN 明确禁止 `_foreign_keys`（L659）；R7 全文只在 L113（现状）与 L659（禁止）出现 `foreign_keys`，没有任何 `PRAGMA foreign_keys=...` 设置。go-sqlite3 普通构建未定义 `SQLITE_DEFAULT_FOREIGN_KEYS`（`Makefile GO_TAGS` 只有 `sqlite_fts5`），因此 guard 运行期 `foreign_keys=OFF`：`ON DELETE CASCADE`（`000001_core.up.sql:36-37,49-50`）与所有 FK 检查静默消失，`ValidateClosedInitTx` 的 CLOSED 反例可能被掩盖；且 `BootstrapFresh` 在单 `BEGIN IMMEDIATE` 事务内做 31 个 migration 时，SQLite 文档规定 `PRAGMA foreign_keys` 在事务内是 no-op（`internal/db/migrate.go:48-50` 的注释也指出这一点），必须在事务外先 `PRAGMA foreign_keys=OFF`、提交后同一连接恢复 ON 并读回。

### 2.1 分级汇总

| 级别 | 数量 | 编号 |
|---|---:|---|
| BLOCKER | 0 | — |
| HIGH | 2 | R7-H01、R7-H02 |
| MEDIUM | 3 | R7-M01、R7-M02、R7-M03 |
| LOW | 2 | R7-L01、R7-L02 |

---

## 3. 新发现清单

### 3.1 HIGH

#### R7-H01（HIGH）：`_query_only=1` 是连接级状态，CLOSED 分支与 S5.5 未复位，S6/S7 必然 `SQLITE_READONLY`

**证据**：
- OpenVerified DSN：`file:<...>?mode=rw&_query_only=1&_txlock=immediate&_busy_timeout=5000`（L658）；只读预检要求 `PRAGMA query_only` 返回 `1`（L661）。
- 全文只有 Fresh 行（L803：`授权后 query_only=0 → PRAGMA journal_mode=WAL`）和有效 OPEN 行（L707：`验证通过后 PRAGMA query_only=0`）明确复位。有效 CLOSED 行（L708）只写“不执行 migration/校验通过后才进入服务注册”，未写 `PRAGMA query_only=0`。
- S5.5（L805）只执行 `pinnedConn.Close()` 并把连接归还单开池，不关闭 `*sql.DB`。`_query_only=1` 是连接级设置，`database/sql` 的 `Conn.Close()` 只是把同一 `driverConn` 放回池，go-sqlite3 无 `SessionResetter`（模块中无 `ResetSession`/`SessionResetter` 实现），所以同一物理连接的 `query_only` 仍为 1。
- S6（L806）随后走 `d.conn` 的同一物理连接调用 `LoadOrCreateSecret`；`internal/db/secrets.go:16` 先读，缺失时 `:26`/`:38` 对 `app_secrets` 执行 `INSERT`。S7（L807）的 `markInterruptedRuns` 执行 4 条 `UPDATE`（`internal/db/db.go:170-196`）。这些语句在 `query_only=1` 连接上返回 `SQLITE_READONLY`。
- 因此有效 CLOSED 启动（第一次重启）会在 S6/S7 失败；即使 `LoadOrCreateSecret` 因已有 secret 只做 SELECT 通过，S7 `markInterruptedRuns` 的 `UPDATE job_runs` 仍在 query_only=1 上失败，所有后续业务写也会失败。

**影响**：R7 声称“CLOSED 持久化重启保持”“S6/S7 经同一个物理连接运行”，但唯一未写 `query_only=0` 的分支恰好把连接留成只读；这是必现的启动失败路径，不是未测试的边角。

**建议**：在 S5.5（或 S4/S5 的“所有合法状态通过”共同路径）对所有合法状态显式执行 `PRAGMA query_only=0` 并读回 0 后再 `pinnedConn.Close()`；覆盖 Fresh/OPEN/CLOSED/INITIALIZING→BROKEN 条件写；把 `PRAGMA query_only` 读回值和 `SQLITE_READONLY` 反例加入 §5.1.3；在 S6 成功后加入 `LoadOrCreateSecret` 写成功断言。

#### R7-H02（HIGH）：`_foreign_keys=on` 在 OpenVerified 路径消失；guard 运行期 FK 强制全程 OFF，且迁移事务内无法恢复

**证据**：
- 现有 `db.Open`：`sql.Open("sqlite3", "%s?_journal_mode=WAL&_busy_timeout=%d&_foreign_keys=on")`（`internal/db/db.go:146`）；`sqlite3.go:1565-1578` 解析 `_foreign_keys`，`:2013-2018` 在连接初始化执行 `PRAGMA foreign_keys = 1`。
- R7 OpenVerified DSN 明确“不得包含 `_foreign_keys`”（L659），全文可直接检索到的 `foreign_keys` 仅 L113（现状记录）与 L659（禁止），无任何 `PRAGMA foreign_keys=...` 语句或计划。
- 本地驱动 `sqlite3_opt_foreign_keys.go:12` 的 `-DSQLITE_DEFAULT_FOREIGN_KEYS=1` 是 `sqlite_foreign_keys` build tag 的功能；`Makefile:15` 的 `GO_TAGS := sqlite_fts5` 不包含该项，普通 build 的 SQLite 默认 `foreign_keys=OFF`。因此 guard 路径运行期所有 FK 约束被静默关闭，与 legacy `db.Open` 行为不一致。
- `000001_core.up.sql:36-37,49-50` 等大量 `ON DELETE CASCADE` 依赖 `foreign_keys=ON`；`DELETE FROM users` 的级联删除在 FK OFF 下不生效，`user_orgs`/`user_org_feature`/`tasks` 可能残留；`ValidateClosedInitTx` 的“初始管理员被删/降级 → CLOSED 不完整”反例会被 FK OFF 掩盖（§5.1.2.4 依赖该约束）。
- `internal/db/migrate.go:48-50` 的注释明确：“SQLite 的 PRAGMA foreign_keys 在事务内是 no-op，删列等表重建迁移（000003）需要在事务外执行”。R7 的 `BootstrapFresh` 在单 `BEGIN IMMEDIATE` 事务里执行全部 31 个 migration（L811、L822），但没有任何 `PRAGMA foreign_keys=OFF` 前置与提交后恢复 ON 的步骤；如果运行期连接其实 FK ON，000022 等 `ALTER TABLE DROP COLUMN` 又要避开事务内 PRAGMA no-op；如果 FK OFF，则运行期永远无 FK。

**影响**：不能同时满足“与 legacy `db.Open` 的 FK 保护一致”和“31 migration 单事务”；R7 目前是两者都没写。数据完整性（级联、外键约束）在 guard 路径失效，可能使 CLOSED 不变量校验和业务语义出现假通过。

**建议**：把 `PRAGMA foreign_keys` 作为连接级生命周期明确写入 §5.1.2.1/§5.1.2.6：S2-S4 只读预检不依赖 FK 状态；`BootstrapFresh` 在 `BEGIN IMMEDIATE` **之前**执行 `PRAGMA foreign_keys=OFF`（事务内为 no-op），提交后在同一 pinned conn 执行 `PRAGMA foreign_keys=ON` 并读回 1，S5.5 前再断言 1；`ValidateClosedInitTx` 在 FK=1 的连接上执行；§5.1.3 加入 `PRAGMA foreign_key_check` 无违反、`DELETE FROM users` 级联 `user_orgs`/`tasks` 的验证，以及 `foreign_keys=ON` 下迁移反例。

### 3.2 MEDIUM

#### R7-M01（MEDIUM）：`schema_sha256` 未加入元数据白名单，`COUNT(*)==0` 校验会拒绝自己的 bootstrap 产物

- L690 的元数据白名单写“仅 `schema_migrations`/`app_secrets`/`e2e_init_state`（以及 SQLite 内部 `sqlite_*`/FTS5 shadow 表）”；`schema_sha256` 不在其中。
- 但 L811/L822 的 `BootstrapFresh` 明确创建 `schema_sha256(version INTEGER, sha256 TEXT)` 并写入最终版本/全量 SQL SHA-256（≥1 行）；L703/706/707 的“Fresh 提交后再次验证状态/业务表（除 roles/白名单）”又要求除白名单外所有业务表 `COUNT(*)==0`。`schema_sha256` 既非 `schema_migrations` 也非 `app_secrets`，会被当作非白名单表判非空 → Fresh 校验失败。
- 即使把 `schema_sha256` 理解为 `schema_migrations` 的字段（L690 的“表/字段”措辞），也需明确列名/列定义/与 checksum 写入事务；当前 §5.1.2.4 的 `schema_migrations` 仍只描述 `version/dirty`。
- **建议**：二选一并写死：① 如果是独立表，将其加入元数据白名单（`schema_migrations`/`schema_sha256`/`app_secrets`/`e2e_init_state`）；② 如果是 `schema_migrations` 的列，写清 `schema_sha256 TEXT NOT NULL` 的 DDL/迁移规则，不再造新表。

#### R7-M02（MEDIUM）：`sqlitevec.Auto()`/`vec0` 在 R7 全文缺失，`server.New` 的 `EnsureVecIndex`/`EnsureFTS` RAG 写副作用未纳入拆分

- 实测 R7 全文无 `sqlitevec`/`vec0`/`EnsureVecIndex`/`EnsureFTS` 任何出现。
- `internal/db/db.go:144` 的 legacy `db.Open` 在 `sql.Open` 前调用 `sqlitevec.Auto()`；`internal/sqlitevec/vec.go:25-29` 明确“`sqlite3_auto_extension` 是进程级，应在打开首个连接前调用一次”。R7 guard 路径禁止 `db.Open`（L795/821），且 OpenVerified 的流程（L656-670）未提 `sqlitevec.Auto()`：没有任何调用点。
- `internal/server/server.go:171-184` 在 `cfg.AI.Embedding.Enabled()` 时会调用 `database.EnsureVecIndex(dim)`（`internal/db/rag.go:33-76`：可 `DROP TABLE file_chunk_vec`、`DELETE FROM file_index_state`、`CREATE VIRTUAL TABLE ... USING vec0`、写 `rag_meta`）和 `database.EnsureFTS()`（`rag.go:81-100`：可建 FTS 表/回填）。R7 的 `server.New` 副作用清单（L815）与 S6 禁止清单（L806）没有这两项，`NewAssembleOnly`/`RunStartupRecovery` 也未安排它们。
- 默认 E2E 临时配置 `embedding: {}` 使 `Enabled()==false`，所以正常路径可能不触发；但：① 任何启用 embedding 的 guard 配置会在 `EnsureVecIndex` 处 `no such module: vec0`；② `NewAssembleOnly` 若仍沿用 `server.New` 的 RAG 分支，会在 S6 前/OPEN 状态对空库做 DDL 写，破坏“OPEN 空库/无业务写”。
- **建议**：把 `sqlitevec.Auto()`（返回值检查，失败→`sqlite_open_unsupported`）纳入 OpenVerified 的第一个前置步骤（首个 SQLiteDriver.Open 之前，仅一次）；把 `EnsureVecIndex`/`EnsureFTS` 从 `server.New` 拆入 `RunStartupRecovery`，仅有效 CLOSED 后执行；`NewAssembleOnly`/OPEN 绝不调用；在 §5.1.3 加 `vec0`/FTS5 创建与 `Embedding.Enabled()==false` 零调用断言。

#### R7-M03（MEDIUM）：R7 的 §5.1.3 验收清单没有覆盖新引入的 `query_only`/`foreign_keys`/`schema_sha256`/`sqlitevec` 状态，且 S5.5/CLOSED 分支缺对应断言

- R7 的 §5.1.3 第 1-15 项仍沿用 R6 的“驱动语义/无创建/路径 fd/WAL/SHM/启动顺序/状态/事务”内容，没有任何一项明确要求：`PRAGMA query_only` 的读回/复位（S4 前 0、S5.5 前 0）、`PRAGMA foreign_keys` 的开关与 `PRAGMA foreign_key_check`、`PRAGMA journal_mode` 的读回、`schema_sha256` 字节校验、`sqlitevec.Auto` 调用次数。
- S5.5（L805）只验证 `OpenConnections==1`/fd 不变，没有 `PRAGMA query_only`/`foreign_keys` 读回；S4 Fresh 行（L803）只写 `query_only=0`，没有 `PRAGMA query_only` 读回断言。
- **建议**：追加独立验收项（16+），明确上述 PRAGMA 读回、`SQLITE_READONLY` 反例、FK 级联/外键检查、`schema_sha256` 校验、`sqlitevec.Auto` 唯一调用与失败处理；否则实现者可按字面通过旧验收而不实现连接状态复位。

### 3.3 LOW

#### R7-L01（LOW）：§14 行数/文件计数仍是 R7 修订前占位说法

§14 写“R7 修订后行数/字节数/哈希以交付时 `wc -c`/`sha256sum` 复核”，实际当前文件 1521 行/347547 字节/SHA `c999...`；且 R7 新增 R7 报告后未跟踪文件为 11 个。建议在 R8 修订/交付时更新准确数字与清单。

#### R7-L02（LOW）：§10.1 Mermaid 与 §5.1.2.6 的 `query_only=0` 边界不同步；Mermaid 没画连接状态复位

§10.1 L1068 只写“S4 授权：query_only=0 → PRAGMA journal_mode=WAL”，未画 S5.5 的 `pinnedConn.Close()` 前置读回/状态复位；§10.6 也只写 S5.5 Close/OpenConnections。既然 R7-H01 指出 CLOSED 分支缺陷，图示与正文需在 R8 一并同步（同一份图的描述不能只表现 Fresh 分支）。

---

## 4. R6 问题闭环矩阵（R7 复核）

| 原问题 | 原级别 | R7 修订位置 | 复核结论 | 备注 |
|---|---|---|---|---|
| R6-H01 全库 pinned 连接冲突 | HIGH | §5.1.2.1 L660-669；§5.1.2.6 S4/S5.5；§5.1.2.7；§5.1.3 11 | **PASS（设计；新增 R7-H01/R7-H02 另列）** | `singleOpenConnector`+S2-S5 pinned conn+S5.5 `conn.Close()` 方向成立；但 CLOSED 分支 `query_only` 未复位（R7-H01）、FK 状态未恢复（R7-H02） |
| R6-H02 fresh bootstrap/校验顺序 | HIGH | §5.1.2.4；§5.1.2.6；§5.1.2.7；§5.1.3 6；§16.6 | **PARTIAL** | `BootstrapFresh` 直接 embed SQL 单事务、`schema_sha256`/roles 规则已写；但缺 `PRAGMA foreign_keys` 事务外开关（R7-H02），`schema_sha256` 不在白名单（R7-M01），31 migration 单事务可用性仍仅 Phase 0 UNKNOWN |
| R6-H03 Vite 子进程/Worker 冲突 | HIGH | §4.8.1 运行时守卫；§5.1.3 13 | **PASS（设计）** | esbuild 0.21.5 service + Worker 允许清单、realpath/PPID/runId/role/UID/cwd/argv/workerData、Worker guard 继承已写；Worker 覆盖仍实现 UNKNOWN |
| R6-M01 S2 WAL/SHM 冲突 | MEDIUM | §5.1.2.3 预检分类；S2 | **PASS（设计）** | fresh 无 WAL/SHM；既有 DB 记录 `(dev,ino,nlink,UID,mode)` 后 S3 核对；`query_only` 仅 SQL 级边界已写 |
| R6-M02 fd→连接归属 | MEDIUM | §5.1.2.1 L664；§5.1.3 3 | **PASS（设计）** | `sql.Conn.Raw`+`GetFilename("main")`/受控 VFS `(sqlite3*,fd,dev,ino,path)`；仅 `/proc` 差集 PARTIAL |
| R6-M03 CHECK/COUNT SQL | MEDIUM | §5.1.2.4 状态表 schema；§10.3/10.6 | **PASS（设计）** | CHECK 允许 BROKEN 且 CLOSED 需初始 ID；BROKEN UPDATE 置 NULL；`SELECT COUNT(*)` 合法化 |
| R6-M04 运行期 CLOSED 不变式 | MEDIUM | §5.1.2.5 L791；§5.1.3 14 | **PASS（设计）** | 运行期 admin 变更后 ValidateClosedInitTx，失败关闭 HTTP/identity |
| R6-M05 server.New 拆分 | MEDIUM | §5.1.2.6 S6/S7；§5.1.2.7 | **PARTIAL** | `NewAssembleOnly`/`RunStartupRecovery` 已写，但漏 `EnsureVecIndex`/`EnsureFTS`（R7-M02） |
| R6-M06 route-probe 契约 | MEDIUM | §4.8.1；§5.1.3 15 | **PASS（设计）** | routeID/routeSetHash/GetRoutesReadOnly/concrete path 已写 |
| R6-L01 DISABLED 枚举 | LOW | §0.1 L37 | **PASS** | 已统一启用态仅 OPEN/INITIALIZING/CLOSED |
| R6-L02 §10.6 分支 | LOW | §10.6 | **PASS** | `INITIALIZING/CLOSED 不完整` 从 S3 直连 BRK |
| R6-L03 日期/元数据 | LOW | 文档头；§14 | **PASS（部分）** | 日期已改；§14 行数仍是占位（R7-L01） |

---

## 5. AC 汇总影响（仅列受影响项）

| AC | R7 判定 | 理由 |
|---|---|---|
| AC-01 | PARTIAL | 打开/身份/只读预检成立；但 valid CLOSED 的 run 期 query_only/FK 状态未覆盖（R7-H01/H02） |
| AC-06 | PARTIAL | S0-S8 顺序有；S5.5 连接状态复位/foreign_keys 缺失；阶段验收未见 |
| AC-10 | FAIL | 成功 CLOSED 路径 S6/S7 在 query_only=1 连接上写失败（R7-H01）；FK 状态错误（R7-H02） |
| AC-22 | PARTIAL | DBTX/`BootstrapFresh` 主体成立；缺 query_only/foreign_keys/schema_sha256 状态验收 |
| AC-23 | PARTIAL | Vite 守卫 esbuild/Worker 已补；sqlitevec/RAG 不属于 Vite；无直接影响，但 R7-M02 启动副作用仍未纳入 |
| AC-28 | PASS（设计） | Vite 允许清单/Worker guard 继承已写；实现 UNKNOWN |
| AC-30 | PASS（设计） | route-probe/routeID/routeSetHash 已写；实现 UNKNOWN |

---

## 6. 结构检查

- 文档 1521 行 / 347547 字节；代码围栏 28 条（14 对）；mermaid 块 8 个；无 U+FFFD；AC 编号 30 个连续。
- Mermaid 静态 `alt/opt/loop/subgraph` 与 `end` 计数平衡（8 块）；未执行 mermaid/mmdc 渲染，渲染验证 `UNKNOWN`。
- 未发现新增的断链或未闭合围栏；§16.6 行号引用多为 R7 修改后位置（与当前行号一致处见上），R7-L01 仅影响数字说明。

---

## 7. 处置意见

1. **不批准进入 Stage 10.1A-3**。
2. 进行 R8 定点修订，至少解决 R7-H01、R7-H02、R7-M01、R7-M02、R7-M03；修订后重新独立审查。
3. R8 验收前必须补：`PRAGMA query_only` 复位读回、`PRAGMA foreign_keys=OFF/ON` 事务外顺序、`PRAGMA foreign_key_check`、`schema_sha256` 白名单/列定义、`sqlitevec.Auto` 调用时序/返回值、`server.New` RAG 副作用迁移至 `RunStartupRecovery`。
4. 本报告为唯一新增；未修改设计或任何 R1-R6 报告。历史 R6 报告保持原样。

### 7.1 给项目负责人的学习要点（本轮新增）

- `PRAGMA query_only` 是**连接级**状态：`sql.Conn.Close()` 只是把同一个驱动连接放回池，不是 reset。若 DSN 设了 `_query_only=1`，任何走同一 `*sql.DB` 的后续写都会 `SQLITE_READONLY`；必须在授权写前显式 `PRAGMA query_only=0` 并读回。
- `PRAGMA foreign_keys` 在事务内是 no-op（SQLite 文档与 `migrate.go:48-50` 都提示）；要在 `BEGIN IMMEDIATE` 之前设 OFF，提交后再设 ON 并读回，否则迁移/运行期 FK 状态不可定义。
- `go-sqlite3` 的 `_foreign_keys=on` 只存在于 legacy `db.Open` DSN 中；OpenVerified DSN 禁 `_foreign_keys` 后若不显式 PRAGMA，普通 build 默认 FK OFF，级联删除/外键约束全失效。
- `sqlitevec.Auto()`/`sqlite3_auto_extension` 是进程级初始化，必须在第一个 `SQLiteDriver.Open` 前调用一次；`server.New` 的 `EnsureVecIndex`/`EnsureFTS` 是业务 DDL 写，不能留在 S6 前的装配路径。

---

（第七轮独立审查结束：总体 FAIL，0 BLOCKER、2 HIGH、3 MEDIUM、2 LOW。未修改设计、未运行测试、未进入 Stage 10.1A-3。）
