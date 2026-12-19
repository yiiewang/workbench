# 阶段 10.1A-2：E2E Harness 设计第八轮独立审查报告（R8）

> 文档类型：只读独立审查报告（仅新增本文件）。  
> 审查日期：2026-12-18。  
> 项目路径：`/data/workspace/tmp/workbench`。  
> 被审查设计：`frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_DESIGN.md`（1560 行 / 363817 字节，SHA-256 `1e69d23b56bca6a4f71a40e872aebc27aa6b2b311cd0f2e8a889e563cb4c9034`）。  
> 前轮报告：`frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW_R7.md`（192 行 / 22109 字节，SHA-256 `bf558b8fd87e5f8b51c13c715c6cd6e1026503728c79f3178fd597f9439c3c0b`）。  
> 约束遵守：仅新增本审查报告；未修改设计文档、R1-R7 报告、源码、测试、配置、依赖或 CI；未启动/停止服务；未访问/修改数据库；未运行测试；未安装依赖；未执行 Git add/commit/push；未部署；未开始 Stage 10.1A-3。

---

## 1. 基线与审查范围

审查前实测：`main` / HEAD `9bb61b303d2faeb636e6115ebbd3e22480e29d65`；设计 1560 行 / 363817 字节 / SHA-256 `1e69d23b56bca6a4f71a40e872aebc27aa6b2b311cd0f2e8a889e563cb4c9034`；R7 报告 192 行 / SHA-256 `bf558b8fd87e5f8b51c13c715c6cd6e1026503728c79f3178fd597f9439c3c0b`；Git 工作区 11 个未跟踪文档、0 个 tracked 修改。

本轮逐项复核 R7-H01/H02/M01/M02/M03/L01/L02 是否闭合，并核对 R8 新增的 §5.1.2.8、§5.1.3 16-20、§16.7、§10 Mermaid 与源码事实。审查依据为只读源码/设计哈希、静态结构统计、前轮报告及下列源码：

- `internal/db/db.go:136-161`、`internal/db/secrets.go:13-42`、`internal/db/rag.go:33-100`。
- `internal/server/server.go:171-184`、`cmd/workbench/main.go:71-78`、`internal/sqlitevec/vec.go:25-29`。
- `internal/db/migrate.go:48-50`、`internal/db/migrations/000001_core.up.sql:36-50,98-102`、`000022_drop_job_state_content.up.sql`、`000031_user_org_feature_task_email.up.sql`。
- `github.com/mattn/go-sqlite3@v1.14.53/sqlite3.go:1260-1264,1643-1656,2013-2046,1138-1210`；`sqlite3-binding.c:100545-100554,146475-146495`；`Makefile:15`。

方法限制：只读审查；未运行服务/测试/迁移/浏览器；本机无 mermaid/mmdc，Mermaid 仅作围栏与结构检查，渲染验证 `UNKNOWN`。

---

## 2. 总体结论

**总体结论：PASS（设计）。0 BLOCKER、0 HIGH、0 MEDIUM、2 LOW。R8 已闭合 R7 的全部设计与文档一致性问题，可进入下一阶段设计评审；所有实现验收仍为 `UNKNOWN（IMPLEMENTATION PREREQUISITE）`。**

R8 把 R7 的两个 HIGH 缺口拆成了可核对的连接级 PRAGMA 状态机：S2 读回 `query_only=1`/`foreign_keys=0`，S4 写前 `PRAGMA query_only=0` 读回 0，FRESH 在 `BEGIN IMMEDIATE` 前 `PRAGMA foreign_keys=OFF`、提交后 `PRAGMA foreign_keys=ON` 读回 1 并 `PRAGMA foreign_key_check`，S5.5 读回 `query_only=0`/`foreign_keys=1`/`journal_mode=wal` 后归还单开池。合法 CLOSED 分支和 S5.5 现在都显式复位，不再把 `_query_only=1` 带给 S6 的 `LoadOrCreateSecret` 或 S7 的 `markInterruptedRuns`。FK 级联反例和 `ValidateClosedInitTx` 的 FK=1 连接条件也写入 §5.1.3 17。

R8 同时把 `schema_sha256` 纳入元数据白名单并明确独立表 DDL、SHA 计算方式与 `roles` 由 000001 自带；补齐 `sqlitevec.Auto()` 首个 Open 前调用一次/返回值检查；把 `EnsureVecIndex`/`EnsureFTS` 移出 `NewAssembleOnly`/S6、归入仅有效 CLOSED 后的 `RunStartupRecovery`；补上 `main.go` guard 分支、§5.1.3 16-20、§10 Mermaid、§14 与 §16.7。R8 还进一步把 Step A/Step B 从启动期 pinned conn 的伪代码改为 S5.5 归还后的 `DB.conn.BeginTx`，与 `singleOpenConnector` 运行期访问模型一致。

仍存 2 项 LOW 文档/验收口径事项，不构成阻断：

- `schema_sha256` 的 SHA 输入定义已写为“按文件名排序后 31 个 embed `*.up.sql` 拼接字节”，但没有给出拼接分隔符/末尾换行/注释是否包含等字节级规范；Phase 0 实现可按两种等价顺序算出不同摘要，需固定并给测试向量。
- §14 写“R8 修订后行数/字节数/哈希以交付时复核”，当前实测为 1560 行 / 363817 字节 / SHA-256 `1e69...`；R8 报告新增后未跟踪文件为 12 个。§16.7 的行号引用为 R8 修订后位置，可在交付报告记录最终值。

### 2.1 分级汇总

| 级别 | 数量 | 编号 |
|---|---:|---|
| BLOCKER | 0 | — |
| HIGH | 0 | — |
| MEDIUM | 0 | — |
| LOW | 2 | R8-L01、R8-L02 |

---

## 3. R7 问题闭环复核

| 原问题 | 原级别 | R8 修订位置 | 复核结论 | 依据 |
|---|---|---|---|---|
| R7-H01 `query_only=1` 未复位、S6/S7 必 `SQLITE_READONLY` | HIGH | §5.1.2.1 L666-670；§5.1.2.6 S4/S5.5；§5.1.2.8；§5.1.3 16；§10.1/10.6；§16.7 | **PASS（设计）** | S4 全部启动期写分支先 `PRAGMA query_only=0` 读回 0；合法 OPEN/CLOSED 矩阵行显式复位；S5.5 读回 0 后 `pinnedConn.Close()`；S6 写/S7 UPDATE 与 `SQLITE_READONLY` 反例验收。源码 `sqlite3-binding.c:100545-100554` 支持必现反例 |
| R7-H02 FK 消失、迁移事务内 PRAGMA no-op | HIGH | §5.1.2.1 L666-670；§5.1.2.6；§5.1.2.8；§5.1.3 16-17；§10.1/10.6；§16.7 | **PASS（设计）** | FRESH 在自动提交状态 `PRAGMA foreign_keys=OFF` 读回 0，`BEGIN IMMEDIATE` 内不切 PRAGMA，提交后同连接 `PRAGMA foreign_keys=ON` 读回 1 + `foreign_key_check`；既有路径 S5.5 事务外恢复 FK=1；`ValidateClosedInitTx` 只在 FK=1 连接。`sqlite3-binding.c:146481-146485`/`migrate.go:48-50` 支持 no-op 依据 |
| R7-M01 `schema_sha256` 不在白名单、bootstrap 产物被拒绝 | MEDIUM | §5.1.2.4 L700；§5.1.2.8；§5.1.3 18；§16.7 | **PASS（设计）** | 元数据白名单改为 `schema_migrations`/`schema_sha256`/`app_secrets`/`e2e_init_state`；独立表 DDL/最终版本 31/SHA 值、`CountBusinessRowsTx` 跳过规则、000001 自带 roles 3 行、BootstrapFresh 不重复写均明确 |
| R7-M02 `sqlitevec.Auto`/RAG 副作用缺失 | MEDIUM | §1 L116,118；§5.1.2.1 L680；§5.1.2.6 S6/S7/L824-825；§5.1.2.8；§5.1.3 19-20；§16.7 | **PASS（设计）** | 首个 `SQLiteDriver.Open` 前一次 `sqlitevec.Auto()` 且检查 `sqlite3_auto_extension` 返回值；`-tags sqlite_fts5`/`vec0` 前置；`NewAssembleOnly`/OPEN 不调用 `EnsureVecIndex`/`EnsureFTS`，仅有效 CLOSED 后 `RunStartupRecovery`；`main.go` guard 分支禁 `db.Open`；`Embedding.Enabled()==false` 零调用断言 |
| R7-M03 §5.1.3 验收未覆盖新状态 | MEDIUM | §5.1.2.8；§5.1.3 16-20；§10.1/10.6；§16.7 | **PASS（设计）** | PRAGMA 读回、`SQLITE_READONLY`、FK 级联、`schema_sha256`、sqlitevec、RAG 零调用/main.go guard 共 5 项独立验收；图节点/语义说明同步 |
| R7-L01 §14 行数占位 | LOW | 文档头；§14；§16.7 | **PASS（部分）** | R8 已记 11 个未跟踪文件并说明最终哈希交付复核；当前实测 1560 行/363817 字节/`1e69...`，见 R8-L02 |
| R7-L02 Mermaid 未同步连接状态 | LOW | §10.1 L1091,1101；§10.3 L1186；§10.6 L1283,1293；图语义说明 | **PASS（设计）** | S4 PRAGMA 读回/提交后 FK 恢复、S5.5 状态读回、S6 RAG 禁止、S7 仅 CLOSED 恢复均已画；渲染器验证仍 UNKNOWN |

---

## 4. R8 新增 LOW 发现

#### R8-L01（LOW）：`schema_sha256` 的字节级 SHA 输入尚未固定

§5.1.2.4 L700、§5.1.2.8、§5.1.3 18 都写“按文件名排序后 31 个 embed `*.up.sql` 拼接字节的 SHA-256”，但没有定义拼接分隔符、文件末尾换行、注释是否包含、每个文件内容是否原样拼接。若 Phase 0 实现与校验器使用不同拼接规则，会得到不同摘要并使同一版本库启动 fail closed。建议在实施前补一个确定性测试向量（31 个文件名顺序 + 拼接算法 + 期望十六进制摘要），并把该摘要写入 `schema_sha256` 校验合同。该项不改变当前设计准入结论。

#### R8-L02（LOW）：§14 行数/文件数/哈希仍以交付复核表述

§14 L1413 写“R8 修订后行数/字节数/哈希以交付时 `wc -c`/`sha256sum` 复核”，审查实测为 1560 行/363817 字节/SHA-256 `1e69d23b56bca6a4f71a40e872aebc27aa6b2b311cd0f2e8a889e563cb4c9034`。R8 报告新增后工作区未跟踪文件为 12 个。交付报告记录最终值即可；设计文档自引用 SHA 不内嵌的做法合理。

---

## 5. AC 影响与结构检查

| AC | R8 复核 | 理由 |
|---|---|---|
| AC-01 | PASS（设计） | 打开/身份/只读预检 + query_only/FK 状态复位均覆盖；实现 UNKNOWN |
| AC-06 | PASS（设计） | S0-S8 顺序、S5.5 连接状态复位、S6/S7 经同一物理连接均有明确文字/图；阶段验收 16-20 |
| AC-10 | PASS（设计） | 合法 CLOSED 的 S6/S7 写路径不再受 `query_only=1` 阻断，FK=1 时 ValidateClosedInitTx；实现 UNKNOWN |
| AC-22 | PASS（设计） | DBTX/BootstrapFresh/schema_sha256/roles/FK/PRAGMA 状态验收齐备；实现 UNKNOWN |
| AC-23/28/30 | PASS（设计） | R7 的 Vite/route-probe 契约未回退；R8 补 RAG 副作用隔离 |

结构检查：代码围栏 28 条（14 对），8 个 mermaid 块，`alt/opt/loop/subgraph` 与 `end` 计数平衡；AC 30 个连续；无 U+FFFD；未执行渲染器解析，渲染验证 `UNKNOWN`。

---

## 6. 处置意见

1. R8 设计修订通过独立审查，可作为下一阶段设计评审基线。
2. R8-L01 的 SHA 拼接规则建议在 Phase 0 实现前用测试向量固定；R8-L02 由交付记录最终哈希/文件计数。
3. 所有实现验收仍为 `UNKNOWN（IMPLEMENTATION PREREQUISITE）`；本报告不证明任何服务端能力已实现。

### 6.1 给项目负责人的学习要点（本轮）

- 连接级 PRAGMA 的正确顺序由 SQLite 自身决定：`query_only` 在 DDL/UPDATE 前复位，`foreign_keys` 在事务外切换，提交后恢复 FK 并做 `foreign_key_check`。同一个 `*sql.Conn` 归还池时这些状态仍在，因此启动期与运行期必须共用一条明确的状态机。
- 把 `schema_sha256` 当元数据白名单后，fresh bootstrap 自身的产物不会再被“业务表全空”规则拒绝；校验值还需字节级拼接规范与固定测试向量，否则同一份 SQL 也可能算出不同摘要。

---

（第八轮独立审查结束：总体 PASS（设计），0 BLOCKER、0 HIGH、0 MEDIUM、2 LOW。未修改设计、未运行测试、未进入 Stage 10.1A-3。）
