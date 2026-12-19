# 阶段 10.1A-2：E2E Harness 设计第九轮独立审查报告（R9）

> 文档类型：只读独立审查报告（仅新增本文件）。  
> 审查日期：2026-12-18。  
> 项目路径：`/data/workspace/tmp/workbench`。  
> 被审查设计：`frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_DESIGN.md`（1580 行 / 371278 字节，SHA-256 `75d861439bad8930ce1844a2c2e257b88d0bdd71ff83c70b65a87d5ffe146729`）。  
> 前轮报告：`frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW_R8.md`（104 行 / 10410 字节，SHA-256 `382cabe46c4094059deace8eea40d81fc4680aed5f9d770637a4417216764748`）。  
> 约束遵守：仅新增本审查报告；R9 定点修订仅修改设计文档，未修改 R1-R8 报告、源码、测试、配置、依赖或 CI；未运行测试；未启动/停止服务；未访问/修改数据库；未安装依赖；未执行 Git add/commit/push；未部署；未开始 Stage 10.1A-3。

---

## 1. 基线与审查范围

审查前实测：`main` / HEAD `9bb61b303d2faeb636e6115ebbd3e22480e29d65`；12 个未跟踪文档、0 个 tracked 修改；R9 修订后设计 1580 行 / 371278 字节 / SHA-256 `75d861439bad8930ce1844a2c2e257b88d0bdd71ff83c70b65a87d5ffe146729`；R8 基线 1560 行 / 363817 字节 / `1e69d23b56bca6a4f71a40e872aebc27aa6b2b311cd0f2e8a889e563cb4c9034`；R8 报告 SHA-256 `382cabe…` 与 R7 报告 `bf558b8f…` 均未变化。

本轮只复核两项 R8 LOW 是否真正闭合，并检查 R9 定点修订是否影响 R8 已通过的安全合同：`schema_sha256` 字节级输入、拼接算法、测试向量/反例、§14 交付元数据，以及文档头、§5.1.2.4、§5.1.2.8/§5.1.2.8.1、§5.1.3 12/18、§16.1、§16.8 的跨章节引用。未重新审查 R8 已闭合的 HIGH/MEDIUM 机制，仅核对其关键字符串未回退。

## 2. 审查方法与证据来源

只读核对命令：`git status --short --branch`、`git rev-parse HEAD`、`git diff --name-only`、`wc -lc`、`sha256sum`、`rg`、`sed`、`find … | LC_ALL=C sort | xargs cat | sha256sum`、`printf … | sha256sum`、文件末尾字节 `od`。这些是只读哈希/结构检查，不是测试执行或服务/数据库操作。

对照源码与依赖：

- `internal/db/migrate.go:15-16`：`//go:embed migrations/*.sql` 与 `migrationsFS embed.FS`。
- Go 1.25 `src/embed/embed.go:155-172`（`files` 按 dir/base 排序）、`:304-314`（`FS.ReadDir` 返回该列表）、`:317-328`（`FS.ReadFile` 返回原始字节）；`src/io/fs/readdir.go:19-24`（目录项按文件名排序的 API 约定）。
- `internal/db/migrations`：62 个 `*.sql`，31 个 `*.up.sql`、31 个 `*.down.sql`；31 个 up 文件均无 BOM/CR，且以单个 `0x0a` 结尾。
- R8 报告 §4 的 R8-L01/R8-L02 原文、R8 报告 §2/§5/§6 结论与源码清单。
- 静态结构：8 个 `mermaid` 块、13 对代码围栏（26 条围栏行）、30 个连续 AC 行、无 U+FFFD；本机无 mermaid/mmdc，渲染器验证 `UNKNOWN`。

## 3. 总体结论

**总体结论：PASS（设计）。0 BLOCKER、0 HIGH、0 MEDIUM、0 LOW；无新增设计缺陷。R8-L01、R8-L02 已按可独立复算的证据闭合，R9 修订未回退 R8 的安全合同；所有实现验收仍为 `UNKNOWN（IMPLEMENTATION PREREQUISITE）`。**

§5.1.2.8.1 把摘要输入固定为 31 个 embed `*.up.sql` 的 basename 字典序、原样字节、无分隔符拼接：28687 字节，期望小写 hex `cc3ac983b43ec8d4ec22ae29a337577e8a503b0861f0a119f982e162d0659e50`。审查用 `find | LC_ALL=C sort | xargs cat | sha256sum` 得到相同值；31 个文件名/字节数清单的逐行文本摘要为 `c0fbbc2a4773acba9ba31eb3d13f270d19eda51fffa055e12a729409fb6a6004`，与 §5.1.2.8.1 中逐项清单经 `rg -o` 提取后复算一致；把期望 hex 文本作为 SHA 输入得到 `db7ae406ecb42bb7ae95fe12e07464c7158ccf866000d213b11724117d55b49e`，与规范值不同，反例区分成立。三个摘要分别代表拼接内容、清单文本和 hex 文本，文档明确只有第一个可写入 `schema_sha256.sha256`。

§14 固化 R8 交付实测 1560 行 / 363817 字节 / `1e69…`，列出 R8 报告后的 12 个未跟踪文件与 0 个 tracked 修改；§16.8 给出 R8-L01/L02 闭环，§16.1 增加 R9 补定前置，§5.1.3 12/18 引用统一。R9 交付实测值由本报告记录为 1580 行 / 371278 字节 / `75d861…`；自引用 SHA 不内嵌设计文档的做法与 R8 报告 §4 的意见一致。

### 3.1 分级汇总

| 级别 | 数量 | 编号 |
|---|---:|---|
| BLOCKER | 0 | — |
| HIGH | 0 | — |
| MEDIUM | 0 | — |
| LOW | 0 | — |

## 4. R8 问题闭环矩阵

| 原问题 | 原级别 | R9 修订位置 | 复核证据 | 结论 |
|---|---|---|---|---|
| R8-L01：`schema_sha256` 的字节级输入未固定，实现与校验器可能按不同拼接规则算出不同摘要 | LOW | §5.1.2.4 L701、§5.1.2.8 L842、§5.1.2.8.1 L844-849、§5.1.3 12/18、§16.1 L1455、§16.8 | 31 个文件名及字节数、字典序与 `embed.FS`/`io/fs` 源码一致；无分隔符/不 trim/注释与末尾换行原样；28687 字节与 `cc3ac983…` 经只读拼接复算；清单摘要 `c0fbbc…` 与 hex 文本摘要 `db7ae406…` 被明确列为不得写入的反例；Phase 0 需断言 62 个目录项并过滤出 31 个 up 文件 | **PASS（设计）**；Phase 0 固定向量/反例测试仍 `UNKNOWN` |
| R8-L02：§14 行数/文件数/哈希以交付复核表述，未记录最终值 | LOW | 文档头 R9 记录、§14 L1409-1424、§16.8 | §14 明确 R8 交付 1560/363817/`1e69…`、12 个未跟踪文件、0 tracked 修改；R9 最终值 1580/371278/`75d861…` 由本报告记录；未内嵌自引用 SHA 避免写入后自相矛盾 | **PASS（设计/交付记录）** |

## 5. R9 修订一致性与回归检查

| 检查项 | 结果 | 依据 |
|---|---|---|
| R8 连接级 PRAGMA 合同 | 未回退 | `query_only=0` 读回、FRESH 事务外 `foreign_keys=OFF/ON`、`foreign_key_check`、S5.5 读回仍在 §5.1.2.8/§5.1.3 16-17/§10.6 |
| sqlite-vec/RAG/启动顺序 | 未回退 | `sqlitevec.Auto()` 一次、`EnsureVecIndex`/`EnsureFTS` 仅有效 CLOSED 后、S0-S8、guard 分支禁 `db.Open` 均保留 |
| 事务与 AC 结构 | 未回退 | `singleOpenConnector`/`BootstrapFresh`/`DBTX` 文字保留；AC-01～AC-30 连续 30 行；R9 只细化 §5.1.3 12/18 的摘要判据 |
| 摘要规范单一来源 | 一致 | §5.1.2.8 L842 明确 §5.1.2.4/§5.1.2.6/§5.1.2.7/§5.1.3 12/18/§16.1 的“全量 SQL SHA-256”统一指向 §5.1.2.8.1；未发现第二个冲突算法或列名 |
| Mermaid/代码围栏 | 未变化 | R9 新增内容为列表与表格，不含新围栏；8 个 mermaid 块、13 对围栏、图节点仍描述 R8 状态；无渲染器验证 |
| §14 与工作区 | 一致 | 12 个未跟踪文档、0 tracked 修改、HEAD 与实测相符 |

## 6. 仍存 UNKNOWN 与实施前提

1. Phase 0 尚未实现/运行固定向量与反例测试：从编译后的 `embed.FS` 读取 31 个文件、断言 62 个目录项与过滤顺序、写入并重算 `cc3ac983…`，以及分隔符/换序/注释剥离/末尾换行/`.down.sql`/hex 文本混淆等失败注入，均为 `UNKNOWN（IMPLEMENTATION PREREQUISITE）`。
2. `schema_sha256` 写入 `BootstrapFresh` 单事务、合法 OPEN/CLOSED 启动时重算并 fail closed 的服务端代码仍不存在；本报告的只读哈希复算不是实现验收。
3. 固定向量绑定当前 31 个 `*.up.sql` 的字节；若未来新增/修改 migration，必须重新计算摘要并重新审查该设计合同，不能静默沿用 `cc3ac983…`。这是版本演进约束，不是当前设计缺陷。
4. Mermaid 渲染器级验证、R8 报告 §5 所列 AC/驱动/浏览器/进程能力、§16.1 全部 Phase 0/1 前置保持原有 `UNKNOWN` 状态。

## 7. 处置意见与下一阶段

1. R9 定点修订通过独立审查；当前可核对的设计基线为 1580 行 / 371278 字节 / SHA-256 `75d861439bad8930ce1844a2c2e257b88d0bdd71ff83c70b65a87d5ffe146729`。
2. 本报告是设计 PASS，不是实现 PASS；不批准实施 Stage 10.1A-3，也不把任何 `UNKNOWN（IMPLEMENTATION PREREQUISITE）` 写成 PASS。
3. 完成后停止，等待项目负责人审核；若进入 Phase 0 能力评审/实现，需另行明确唯一允许修改的文件清单、可运行测试、服务与数据库操作范围、依赖安装和 Git/部署权限。

### 7.1 给项目负责人的学习要点（本轮）

- 摘要合同的难点不在选 SHA-256，而在固定“输入字节是什么”。文件顺序、分隔符、注释、末尾换行、是否包含 `.down.sql`、是否从 embed FS 而非运行时磁盘读取，任一项不同都会让同一个 schema 得到不同摘要，进而触发误判 fail closed。
- 区分三种对象：28687 字节拼接内容的 `cc3ac983…` 写进 `schema_sha256`；文件名/字节数清单文本的 `c0fbbc…` 只用于核对清单；hex 文本再哈希的 `db7ae406…` 是反例。固定测试向量加上明确反例，才能让实现者与校验器证明它们使用同一算法。
- 文档不能内嵌自身的 SHA-256：写入哈希这个动作会改变哈希。交付元数据应记录上一版审查基线与本次实测值，由独立报告给出最终锚点。

---

（第九轮独立审查结束：总体 PASS（设计），0 BLOCKER、0 HIGH、0 MEDIUM、0 LOW。未运行测试、未修改设计、未进入 Stage 10.1A-3。）
