# Core 骨架（P0-S1）详细设计 V4 独立复审报告（第 4 轮）

## 首屏摘要（面向人）

- **一句话结论**：V4 已关闭第 3 轮唯一的阻断项 **F-03 残留**（`runWith` 统一包装 `"load config: %w"`/`"server run: %w"`，`run()` 不再包装，错误清单与 `cmd/workbench/main.go` 逐项对应，T8 已补 `serve` 返错断言），并合理处理 **N-11/N-12/N-13**；前序 F-01/F-02/F-04/F-05/F-06 均保持关闭，**无 BLOCKING 项**。整体结论 **PASS**，可进入 S1 实施授权流程（仍需用户另行批准实施授权，审查结论≠授权）。
- **当前状态**：`DEL-109` 第 4 轮独立复审完成；`DEL-104` V4、`MANIFEST` V5 已读；实施与测试尚未授权；本次仅创建本报告文件。
- **用户需要做什么**：如认可本复审结论，可按治理流程另行给出 S1 实施与测试授权（`L2-PROD`/`L2-TEST`/`L2-TEST-EXEC`）；实施时顺手修正 N-14/N-15 的文档精度项（不影响本次通过）。
- **关键要点**：
  1. **F-03 已关闭**：V4 步骤 11（`:303`）`if err := serve(...); err != nil { return fmt.Errorf("server run: %w", err) }`；`main.go` 的 `run()` 仅解析 `-config` 并直接返回 `runWith` 结果、不做包装（`:306`）；`:310` 文案清单覆盖 `load config`、`invalid e2e config`、`invalid e2e config file`、`create directory`、打开前/AfterInit 两处 `resolve e2e db path`、`open e2e database`、`open database`、`load token secret`、`canonicalize e2e db path`、`configure e2e init guard`、`e2e config replaced before listen`、`server run`；
  2. **T8 覆盖**：`:380` 明确新增 `serve` 返回错误 → `runWith` 返回 `server run: ...` 且 `errors.Is` 可追踪；保留替换 `verifyE2EConfigUnchanged` 返回错误 → `e2e config replaced before listen`、`serve` 未调用；
  3. **N-11/N-12 已关闭**：`errors.Join` 显式判 `closeErr == nil`（`:191`）；打开前 `filepath.Abs(dbPath)` 与 `E2EOpenOptions` 内联（`:267`）；`serverLogURL` 命名保持（`:247,306`，源码 `main.go:204`）；`Provide`/`Register` 返回值检查（`:270,272`）；`Requires`/`Provides` 使用 `server.Service*` 常量（`:273,276-277`）；
  4. **N-13 主要关闭**：`Close` 并发单飞通过 `closeDone` 等待并返回同一 `closeErr`（`:165,167`），T4（`:376`）增加并发单飞断言；残余 `OnClose` 文案/测试命名等为 NON-BLOCKING；
  5. **非阻断勘误（N-14/N-15）**：`App` 结构体字段表未列出 `closeDone chan struct{}`；步骤 5 伪代码写了不存在的 `db.E2EOptions`（实际为 `db.E2EOpenOptions`）及字段简写；步骤 2 `app.Validate()` 返回值检查未展示；`OnClose` 清理后注册措辞、T9 `-race` 命名/测试隔离仍待实施时注意。
- **未决问题 / 风险**：仅剩文档精度/测试细节的 NON-BLOCKING 项；无新增阻断性正确性、生命周期、兼容性或验收问题。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-109` |
| Stage | `2026-12-25_core-foundation` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-25 |
| 文档类型 | `DESIGN_REVIEW`（第 4 轮复审） |
| 审查对象 | `DEL-104` Core 骨架详细设计（V4） |
| 前序报告 | `DEL-106`（第 1 轮）、`DEL-107`（第 2 轮）、`DEL-108`（第 3 轮） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer，未参与本阶段设计、实施或任何一轮修订；仅依据只读文档与源码独立复审；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不等于用户批准或实施授权，用户已认可 `DEC-20261225-003` 不降低审查标准。 |
| 本轮结论 | **PASS**（无 BLOCKING；可进入 S1 实施授权流程，授权仍由用户决定） |

---

## 审查对象与版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-25_core-foundation/MANIFEST.md` | V5 |
| 受审详细设计 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_core-foundation/design/DESIGN_CORE_FOUNDATION.md` | `DEL-104` V4 / SUBMITTED |
| 第 3 轮审查报告 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_core-foundation/review-reports/DESIGN_REVIEW_CORE_FOUNDATION_ROUND3.md` | `DEL-108` V1 / VERIFIED |
| 第 2 轮审查报告 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_core-foundation/review-reports/DESIGN_REVIEW_CORE_FOUNDATION_ROUND2.md` | `DEL-107` V1 / VERIFIED |
| 第 1 轮审查报告 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_core-foundation/review-reports/DESIGN_REVIEW_CORE_FOUNDATION.md` | `DEL-106` V1 / VERIFIED |
| 上游架构 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_dsh-architecture-design/design/DESIGN_WORKBENCH_TARGET_ARCHITECTURE.md` | `DEL-102` |
| 源码基线 | git `HEAD` = `b5d9029d0bb406104a9616633b7a8a0689e43ddd`；只读核对 | 只读 |
| 重点核对源码 | `cmd/workbench/main.go`（`:52-209`）、`cmd/workbench/main_test.go`、`internal/server/server.go`、`internal/db/e2e_bootstrap.go`（`:23-28,68-74,857-880`）、`internal/config/config.go`（`:107-116,445-520,775-781`）、`internal/server/e2e_*.go`、`internal/db/e2e_*.go` | 只读 |

> 仓库中仍不存在 `internal/core`；本报告为 V4 设计文本的静态复审，不是实现验收。

---

## 方法与限制

1. **逐项复核**：对照 V4 章节/行号、第 3 轮 `DEL-108`（F-03 残留 + N-11~N-13）及 `cmd/workbench/main.go` 现有代码，逐项核对错误文案、包装职责、测试断言与前序结论未回归。
2. **只读命令**：仅使用 Read/Grep 及只读 shell（`grep`/`sed`/`ls`/`git rev-parse` 等）；未运行测试/构建/vet，未修改任何既有文件。
3. **限制**：设计尚未实施；测试可执行性、并发锁实现等为静态判断；未运行 E2E Harness 外部脚本；不验证实现结果。

---

## 一、第 3 轮 F-03 残留关闭核对

### 结论：**已关闭**

### 1. `serve` 错误包装与 `run()` 职责

- V4 步骤 11（`:303`）：`if err := serve(irisApp, addr); err != nil { return fmt.Errorf("server run: %w", err) }` —— 与现 `cmd/workbench/main.go:197-199` 的 `"server run: %w"` 一致；
- V4 `main.go` 调用（`:306`）：`run()` 解析 `-config` 后直接返回 `runWith(*configPath, func(app *iris.Application, addr string) error { return app.Run(iris.Addr(addr), iris.WithoutServerError(iris.ErrServerClosed)) })`；**所有错误包装（含 `"load config: %w"`、`"server run: %w"`）统一由 `runWith` 完成，`run()` 不做包装**；
- 已消除 V3 的 `:305`“run() 包装 load config”与 `:309` 矛盾，且 `run()` 不再存在无法区分 `serve` 错误的包装问题；
- `main()` 仍为 `slog.Error("fatal", "err", err)` + `os.Exit(1)`（`:310,313`），与 `cmd/workbench/main.go:24-29` 一致。

### 2. 错误文案清单逐项核对（V4 `:310` vs `cmd/workbench/main.go`）

| # | 现 `cmd/workbench/main.go` 包装 | 现源码行号 | V4 对应位置 | 核对结果 |
|---|---|---|---|---|
| 1 | `"load config: %w"` | `main.go:60-62` | V4 `:261`（runWith 步骤 1）、`:310` | 一致 |
| 2 | `"invalid e2e config: %w"` | `main.go:64-66` | V4 `:263`（validator 内）、`:310` | 一致 |
| 3 | `"invalid e2e config file: %w"` | `main.go:70-72` | V4 `:310` 列出（步骤 3 `:265` 未内联，按清单执行） | 一致 |
| 4 | `"create directory %s: %w"` | `main.go:90-93` | V4 `:266`（内联）、`:310` | 一致 |
| 5 | 打开前 `"resolve e2e db path: %w"` | `main.go:100-103` | V4 `:267`（内联 `filepath.Abs`）、`:310` | 一致 |
| 6 | `"open e2e database: %w"` | `main.go:104-113` | V4 `:267`、`:310` | 一致 |
| 7 | `"open database: %w"` | `main.go:115-118` | V4 `:267`、`:310` | 一致 |
| 8 | `"load token secret: %w"` | `main.go:123-126` | V4 `:310` 列出（步骤 6 `:269` 未内联，按清单执行） | 一致 |
| 9 | AfterInit `"resolve e2e db path: %w"` | `main.go:157-160` | V4 `:285`、`:310` | 一致（两处均覆盖） |
| 10 | `"canonicalize e2e db path: %w"` | `main.go:161-163` | V4 `:286`、`:310` | 一致 |
| 11 | `"configure e2e init guard: %w"` | `main.go:167-169` | V4 `:290`、`:310` | 一致 |
| 12 | `"e2e config replaced before listen: %w"` | `main.go:181-184` | V4 `:302`、`:310` | 一致 |
| 13 | `"server run: %w"` | `main.go:197-199` | V4 `:303`（步骤 11 内联）、`:306,310` | 一致 |

- `NewFromApp` 的原有前缀保留仍成立：`create server: %w`（legacy）/`assemble server: %w`/`e2e startup recovery: %w`/`AfterInit` 内 `configure e2e init guard: %w` 等（V4 `:293,310-311`），`Start` 的 `ModuleError` 不改写 `Error()`（`:191-203,312`），`errors.Join` 在 `closeErr == nil` 时显式返回 `moduleErr`（`:191`）；T4/T7 已有对应断言（`:376,379`）。

### 3. T8 覆盖核对

- V4 T8（`:380`）已包含：
  - 非 E2E：`runWith` 返回 nil、`serve` 调用一次、DB 创建并关闭；
  - 非法配置在打开 DB 前失败、`serve` 未调用；
  - 替换 `verifyE2EConfigUnchanged` 记录调用并返回错误 → `runWith` 返回含 `e2e config replaced before listen`、`serve` 未调用（覆盖监听前复验）；
  - **新增** `serve` 返回错误 → `runWith` 返回 `server run: ...` 且 `errors.Is` 可追踪（覆盖 `"server run: %w"`）。
- E2E 既有测试（`internal/server/e2e_*`、`internal/db/e2e_*`）仍在 §8.2/T9 验收命令中必跑且不得条件跳过（`:380,389`）；核对现有 E2E 测试无 `t.Skip` 条件跳过。
- **结论**：F-03 残留关闭，无回归。

---

## 二、第 3 轮 N-11~N-13 处理核对

| 编号 | 第 3 轮问题 | V4 处理 | 结论 |
|---|---|---|---|
| N-11 | `errors.Join(moduleErr, nil)` 说明不精确；打开前 `filepath.Abs`/`E2EOptions` 未内联；`listenURL` 命名笔误 | `:191` 显式 `if closeErr == nil { return moduleErr }`；`:267` 内联 `absDBPath` + `E2EOpenOptions`（有类型名笔误见 N-14）；`:247,306` 改为 `serverLogURL`（源码 `main.go:204`） | **已关闭**（N-14 仅剩笔误/简写） |
| N-12 | `runWith` 忽略 `Provide`/`Register` 错误；`Requires` 用字面量 | `:270` 依次 `if err := app.Provide(server.ServiceConfig, cfg)` 失败返回；`:272` `if err := app.Register(serverModule{...}); err != nil { return err }`；`:273,276-277` 使用 `server.ServiceConfig/ServiceDB/ServiceTokenSecret/ServiceLogFile/ServiceServer` 常量 | **已关闭** |
| N-13 | `StateMu` 持锁范围/`cleanup` 释放 `mu`/并发 Close 口径/`OnClose` 文案/`Validate` 哨兵/T9 测试命名/全局变量隔离 | `:165,167` 明确 `stateMu` 仅用于状态迁移且不跨 `Init`/`cleanup` 持有、`cleanup` 前释放 `mu`、`closeDone` 并发单飞等待返回同一 `closeErr`；T4 `:376` 增加并发单飞断言；`OnClose` 文案、`ErrInvalidService`、T9 命名/全局变量隔离残余 | **主要项已关闭**；残余见 N-15（NON-BLOCKING） |

---

## 三、前序关闭项回归核对

| 编号 | 状态 | V4 证据/说明 |
|---|---|---|
| F-01 | **保持关闭** | V4 `:174-175,186-204` 未改动：Validate/拓扑失败也调用 `cleanup(ctx)` 执行 `StateNew` 注册的 `OnClose`；T4 `:376` 覆盖 |
| F-02 | **保持关闭** | V4 `:146,148,158,179-180,188,191,234,375`：`Provides` 立即校验、`ErrProvideMismatch`/`ErrUndeclaredProvide`、失败纳入清理、T3 覆盖 |
| F-04 | **保持关闭** | V4 `:261-303,310,379-380`：监听前 `VerifyExplicitE2EFileUnchanged`（`:302`）、AfterInit 完整闭包（`:282-292`）、`runWith`/T8、E2E 必跑（`:389`） |
| F-05 | **保持关闭** | V4 `:233-235,375`：算法 `(depth, 注册索引)` 与示例/T3 均为 `A, C, D, B` |
| F-06 | **保持关闭** | V4 `:270-278,347`：`serverModule` 完整声明 `Name="server"`、`Provides=[server.ServiceServer]`、`Requires=[config,db,tokenSecret,logFile]`、`Close=nil`；`Provide("server")` 在模块声明下合法 |
| F-03 | **本轮新关闭** | 见上文第 1 节 |
| N-01/N-05/N-07 | **保持关闭** | 排序/`coreApp`/`Registry` 未改动（`:87-100,347-350,233-235`） |

---

## 四、新发现问题（均为 NON-BLOCKING）

### N-14 — V4 文档/伪代码事实精度（NON-BLOCKING）

- **级别**：NON-BLOCKING
- **证据**：
  1. **`closeDone` 字段未列入 `App` 结构体**：V4 状态表/并发说明（`:165,167`）明确使用 `closeDone chan struct{}`，但 `App` 字段表（`:102-116`）仍只有原字段；建议补 `closeDone chan struct{}`（`NewApp` 初始化、首个 Close 关闭）。
  2. **步骤 5 类型/字段名笔误**：V4 `:267` 写 `db.OpenE2EVerified(db.E2EOptions{DBPath: absDBPath, ExpectedDBDev/ExpectedDBIno/ExpectedDirDev/ExpectedDirIno: cfg.Server.E2E.*})`；源码实际类型为 `db.E2EOpenOptions`（`internal/db/e2e_bootstrap.go:68-74`），字段映射为 `ExpectedDirDev: cfg.Server.E2E.ExpectedDBDirDev`、`ExpectedDirIno: cfg.Server.E2E.ExpectedDBDirIno`（`cmd/workbench/main.go:104-110`；`internal/config/config.go:114-115`），其余为 `ExpectedDBDev`/`ExpectedDBIno`。应按 `main.go` 原样展开。
  3. **步骤 2 `app.Validate()` 返回值检查未展示**：`:263-264` 添加 validator 后调用 `app.Validate()`，但未写 `if err := app.Validate(); err != nil { return err }`（“仍在建目录/开 DB 之前失败”语义正确，T8 也会覆盖，但伪代码应显式）；步骤 8 的 `serverModule{...}` 字段省略号较 V3 `:272` 简化，建议保留字段清单（`holder/cfg/db/e2e/dbPath`）。
  4. **步骤 3/6 未内联包装**：`:265` 未内联 `"invalid e2e config file: %w"`、`:269` 未内联 `"load token secret: %w"`，虽 `:310` 清单已完整列出，建议在步骤中同步标注以防实施遗漏。
- **影响**：均为文档/伪代码精度问题，不改变已验证的设计语义；实现时若不修正会出现编译错误（类型/字段名）或需自行补字段。
- **建议**：实施前按上述 4 点做小修（属勘误，不需要改变设计结论）。

### N-15 — 前序非阻断残余（NON-BLOCKING）

- **级别**：NON-BLOCKING
- **证据**：
  1. V4 `:163` `OnClose` “清理之后注册：不执行、返回 no-op（文档注明：清理后禁止再注册；实现不静默执行）”措辞仍自相矛盾；`:160` validator nil/空名复用 `ErrInvalidService`；建议统一表述/独立错误哨兵（若保持现状需在实施文档中明确）；
  2. V4 `:381` T9 `-race` 使用 `-run 'TestCore|TestApp|TestModule|TestNewFromApp|TestE2E'`，§7 仍未规定新增测试函数命名（建议明确命名或对 `./internal/core` 去掉 `-run` 全跑）；`:253,380` `verifyE2EConfigUnchanged` 为包级可变变量，T8 需 `t.Cleanup` 恢复且不得并行，并建议断言传入的 `configPath`/`e2eConfigSHA256`；
  3. V4 `:379` T8 的非法配置用例未明确断言 `load config:` / `invalid e2e config:` 文本（当前 F-03 已由清单与 `runWith` 职责保证，属于测试加强建议）；T3 `:375` 可同时断言 `errors.Is(err, ErrModuleFailed)` 与 `ErrProvideMismatch`（多 `%w`/`ModuleError` 链）。
- **影响**：测试/文档精度与假设性风险，不构成 S1 阻断。
- **建议**：实施时随手收敛；不要求再次修改设计文档。

---

## 五、结论与实施授权建议

- **整体结论**：**PASS**（无 BLOCKING 项；N-14/N-15 为 NON-BLOCKING 文档/测试精度项）。
  - **第 3 轮 F-03 残留已关闭**：`runWith` 步骤 11 包装 `serve` 错误为 `"server run: %w"`，`run()` 不再包装且不再与 `load config:` 职责矛盾；`:310` 清单与 `cmd/workbench/main.go:60-198` 全部包装逐项一致；T8 已覆盖 `serve` 返错断言与监听前复验断言。
  - **N-11/N-12 已关闭**，**N-13 主要项已关闭**（并发 Close 单飞等待语义已定义并增加 T4 断言）；前序 F-01/F-02/F-04/F-05/F-06 均保持关闭，未见 V4 引入新的阻断问题。
- **是否可进入 S1 实施授权**：**可以进入 S1 实施授权流程**。本审查结论为 `PASS`，但**审查结论不等于用户批准或实施授权**；仍需用户按治理流程另行给出实施与测试授权（`L2-PROD`/`L2-TEST`/`L2-TEST-EXEC`）。建议在实施开始时一并修正 N-14/N-15 的非阻断勘误（不改设计语义）。
- **声明**：本报告仅为第 4 轮独立设计审查结论，**不构成用户批准或实施授权**；本次未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。`MANIFEST.md` V5 尚未登记 `DEL-109`，由 Maintainer 后续按治理流程更新（本次不修改）。
