# Core 骨架（P0-S1）详细设计独立审查报告

## 首屏摘要（面向人）

- **一句话结论**：设计方向与范围控制合理，但存在 **4 个阻断项（BLOCKING）**，核心集中在失败清理/关闭生命周期语义、`Provides` 与实际 `Provide` 不一致行为未定义、错误链与失败语义丢失、以及 E2E/`main` 启动路径的保真与可验证性不足；**当前不建议进入 S1 实施授权**，应修订 `DEL-104` 并复审。
- **当前状态**：`DEL-106` 独立设计审查已完成（仅静态审查、仅新增本报告）；`DEL-104` 已获用户认可（`DEC-20261225-003`），但实施与测试尚未授权；审查结论不等于用户批准或实施授权。
- **用户需要做什么**：决定是否要求设计者按本报告修订 `DEL-104`（重点 F-01~F-04）后重新提交审查；在阻断项关闭前不要授权 S1 实施与测试。
- **关键要点**：
  1. 启动主干顺序（配置校验 → E2E 文件校验/SHA → 目录 → `db.Open`/`OpenE2EVerified` → token secret → Server 装配/恢复 → E2E 配置 → `srv.App()` → `app.Run`）大部分被忠实保留，`database.Close` 仍由 `main` defer、无双重接管的设计方向正确；
  2. **F-01**：`Start` 失败时只逆序 Close 已成功 Init 的模块，未运行 `OnClose`；且 `Close` 声明“启动失败后仍可调用”，但未定义已清理模块列表如何清除，存在双重 Close 与 `OnClose` 泄漏风险；
  3. **F-02**：§9 声称校验 `Provides` 声明与实际 `Provide` 一致，但接口、顺序、错误哨兵、失败模块是否关闭均未定义，T1~T9 无覆盖；
  4. **F-03**：`Start` 用 `%v` 包装模块错误丢失 `errors.Is/As` 原因链，并使 `main` 原有 `assemble server:` / `e2e startup recovery:` / `create server:` 失败文案发生变化；
  5. **F-04**：新流程遗漏 `main.go:181-185` 的 `VerifyExplicitE2EFileUnchanged` 监听前复验；T7 只测 `NewFromApp`、T9 对 E2E 仅条件性执行且现有 `cmd/workbench` 测试不覆盖 `run()`，E2E 与失败路径等价性当前不可验证。
- **未决问题 / 风险**：`AddValidator`/`OnClose` API 边界、状态机并发边角、拓扑层内顺序算法、`newWithDeps` 抽取细节、`Server.core` 字段命名与 legacy 路径 nil 不变量；另 Manifest 尚未登记 `DEL-106`（维护者后续更新，本次不改）。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-106` |
| Stage | `2026-12-25_core-foundation` |
| Task ID（若适用） | `TASK-001`（对应 `DEL-104` 设计交付物） |
| 日期 | 2026-12-25 |
| 文档类型 | `DESIGN_REVIEW` |
| 审查对象 | `DEL-104` Core 骨架详细设计（V1） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer，未参与本阶段目标/架构/详细设计及任何实施；仅依据只读源码与受审文档独立评审；未修改任何源码、测试、配置、既有文档或既有报告，仅创建本报告文件。用户已认可设计（`DEC-20261225-003`）不降低审查标准，不视为实施授权。 |
| 审查结论 | **FAIL**（存在 BLOCKING 项；暂不建议进入 S1 实施授权，需修订设计并复审） |

---

## 审查对象、版本与基线

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-25_core-foundation/MANIFEST.md` | V2 |
| 详细设计（受审主体） | `/data/workspace/workbench/.project-execution/stages/2026-12-25_core-foundation/design/DESIGN_CORE_FOUNDATION.md` | `DEL-104` V1 / SUBMITTED |
| 用户认可记录 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_core-foundation/decisions/DECISION_RECORD_CORE_FOUNDATION_APPROVAL.md` | `DEL-105` V1 / `DEC-20261225-003` / ACCEPTED |
| 上游目标架构 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_dsh-architecture-design/design/DESIGN_WORKBENCH_TARGET_ARCHITECTURE.md` | `DEL-102`（重点 §6.1/6.2、P0/S1 相关约束） |
| 源码基线 | git `HEAD` = `b5d9029d0bb406104a9616633b7a8a0689e43ddd` (`2026-12-25`)；工作区存在其他阶段的未提交文件，本审查未改动 | 只读核对 |
| 重点核对源码 | `cmd/workbench/main.go`、`cmd/workbench/main_test.go`、`internal/server/server.go`、`internal/server/routes.go`、`internal/server/aijob_save_test.go`（测试 helper）、`internal/server/e2e_init_guard.go`、`internal/config/config.go`、`internal/db/db.go`、`internal/db/e2e_init_guard.go`、`go.mod` | 只读 |

> 说明：审查时仓库中不存在 `internal/core` 目录；本次是对详细设计（尚未实施的蓝图）做设计审查，不是对实现的验收。

---

## 方法与限制

1. **静态核对**：逐段对照 `DEL-104` 与当前源码，核对启动顺序、构造签名、defer 归属、E2E guard 路径、测试 helper 可用性、依赖与范围声明。
2. **只读命令**：仅执行只读检查（`ls`、`grep`/`head`、`git rev-parse`/`git log`/`git status`），未运行测试/build/vet，未修改任何既有文件；未执行任何会产生构建缓存外副作用的验证。
3. **限制**：
   - `DEL-104` 尚未实施，部分结论针对设计文本的明确性与可实现性，而非运行结果；
   - 未验证 E2E Harness 外部脚本对日志文案/时序的依赖（仓库内仅检索到 `cmd/workbench/main.go` 含相关错误前缀）；
   - 审查结论不替代用户批准与实施授权，也不替代实施后的代码评审/测试验收。

---

## 发现清单

### 汇总表

| 编号 | 级别 | 主题 | 主要证据 |
|---|---|---|---|
| F-01 | **BLOCKING** | `Start` 失败后的模块/`OnClose` 清理与后续 `Close` 语义冲突，存在双重 Close 与回调泄漏 | `DESIGN_CORE_FOUNDATION.md:140-143,214,223,282-283`；`cmd/workbench/main.go:212-215` |
| F-02 | **BLOCKING** | `Provides` 声明与实际 `Init` 中 `Provide` 不一致的行为未定义，§9 声明无契约/无测试支撑 | `DESIGN_CORE_FOUNDATION.md:150,166-171,303`；T1~T9 `:279-287` |
| F-03 | **BLOCKING** | `Start` 使用 `%v` 包装错误破坏 `errors.Is/As` 原因链，并改变 `main` 既有失败文案 | `DESIGN_CORE_FOUNDATION.md:140,295`；`cmd/workbench/main.go:144,147,152,168` |
| F-04 | **BLOCKING** | E2E/`main` 启动路径保真不足且验收不可验证（遗漏监听前配置复验、无 `run()`/E2E 集成测试、关键失败路径缺失） | `DESIGN_CORE_FOUNDATION.md:206-216,220-223,285-287,294-295`；`cmd/workbench/main.go:155-185`；`cmd/workbench/main_test.go:14-87` |
| N-01 | NON-BLOCKING | 拓扑“同层按注册顺序”不是普通 Kahn FIFO 的自然结果，T3 断言不足以验证 | `DESIGN_CORE_FOUNDATION.md:166-171,281` |
| N-02 | NON-BLOCKING | 状态机/并发边界未完整定义（`Starting` 期间 `Close`、`Running/Closed` 后 `Provide`、`Validate` 并发、无并发测试） | `DESIGN_CORE_FOUNDATION.md:140-143,286` |
| N-03 | NON-BLOCKING | `AddValidator` 无返回值但要求名字唯一/非 nil；`OnClose` 注销语义表述矛盾、关闭后注册静默丢弃 | `DESIGN_CORE_FOUNDATION.md:114,117-118,142,181` |
| N-04 | NON-BLOCKING | `NewFromApp`/`newWithDeps` 接口细节、`Provide("server")` 冲突策略、`InitState` 优先级、legacy `core` 字段 nil 不变量不明确 | `DESIGN_CORE_FOUNDATION.md:236-256,266`；`internal/server/server.go:71-109` |
| N-05 | NON-BLOCKING | `Server` 新增字段 `core *core.App` 与包名 `core` 同名增加阅读歧义；legacy 构造路径该字段为 nil 未声明 | `DESIGN_CORE_FOUNDATION.md:254`；`internal/server/server.go:35` |
| N-06 | NON-BLOCKING | 测试计划精度问题：T6 断言自相矛盾、T7 不能直接复用 helper、T8 遗漏 `./cmd/workbench`、T4 缺负向断言 | `DESIGN_CORE_FOUNDATION.md:282-289`；`internal/server/aijob_save_test.go:21-45` |
| N-07 | NON-BLOCKING | 上游 `DEL-102` §6.2 的 `Registry` 接口在 S1 被省略且未显式说明延期 | `DESIGN_WORKBENCH_TARGET_ARCHITECTURE.md:291-307`；`DESIGN_CORE_FOUNDATION.md:65-68,111` |

---

### BLOCKING 发现详情

#### F-01 — `Start` 失败清理与后续 `Close`/`OnClose` 语义冲突（生命周期）

- **级别**：BLOCKING
- **证据**：
  - `DESIGN_CORE_FOUNDATION.md:140`：`Start` 失败时“对已成功 Init 的模块按逆序 `Close`”，随后 `StateFailed`；未说明是否调用 `OnClose`，也未说明是否将已关闭模块从“已 Init 模块”列表移除。
  - `DESIGN_CORE_FOUNDATION.md:141`：`Close` 声明“`sync.Once` 幂等……运行中或**启动失败后均可调用**；按‘已 Init 模块逆序 → OnClose 逆序’执行”。若 `Start` 失败清理已经把模块 A Close 过、而关闭记录仍保留，随后调用 `Close` 会再次遍历 A → **双重 Close**；`sync.Once` 只保证 `App.Close` 整体执行一次，无法防止 `Start` 清理 + `Close` 这两条路径重复关闭。
  - `DESIGN_CORE_FOUNDATION.md:214`：`main` 在 `app.Start(ctx)` 成功后才注册 `defer app.Close(...)`；`Start` 失败直接 `return err`（`:212`）。因此若模块在 `Init` 中或此前注册了 `OnClose` 回调，`Start` 失败路径不会执行这些回调 → **资源泄漏**（S1 虽暂未用 `OnClose`，但这是 `internal/core` 的公开生命周期契约，后续阶段依赖）。
  - **测试缺口**：`T4` 只断言第 1 个模块 Close 被调用一次与状态 `failed`（`:282`），没有“失败后再调用 `Close`”及“`Start` 失败时 `OnClose` 执行”的断言；`T5` 只测运行中 Close（`:283`）。
- **影响**：实现者可能按字面实现出双重 Close（可能重复释放 DB/监听/后台任务）或 `OnClose` 泄漏；与设计声明的“幂等/无泄漏/启动失败后也可 Close”直接矛盾。
- **建议**：
  1. 明确 `Start` 失败清理范围：逆序 Close 已成功 Init 的模块，**同时逆序执行已注册的 `OnClose`**（或明确约定 `OnClose` 仅由 `Close` 执行，并要求调用方在 `Start` 前就 `defer app.Close`），并在清理完成后清空/标记已关闭模块集合；
  2. 定义 `Close` 在 `StateFailed` 下只执行尚未执行过的 `OnClose`、不重复关闭已关闭模块；明确 `Start` 失败后自动进入 `Closed` 还是 `Failed` 可转 `Closed`；
  3. 增加测试：模块 1 `Init` 注册 `OnClose`、模块 2 `Init` 失败 → 模块 1 `Close` 调用一次 + `OnClose` 调用一次；随后再调 `Close` 不重复调用任何 Close/OnClose，且 `errors.Is(err, ...)` 行为符合约定。

#### F-02 — `Provides` 声明与实际 `Provide` 不一致时的行为未定义（Core 契约/验收）

- **级别**：BLOCKING
- **证据**：
  - `DESIGN_CORE_FOUNDATION.md:150`：`Provides()` 注释称用于“拓扑排序与重复检查”，但拓扑检查仅发生在 `Init` 前（`:166-171`）；
  - `DESIGN_CORE_FOUNDATION.md:303`（§9 风险缓解）声称：“Start 时校验模块声明的 Provides 确实在 Init 后存在（缺失返回明确错误）；测试覆盖”。但：
    - §4.1/§4.2 的接口与错误哨兵（`:128-138`、`:166-171`）没有对应错误类型（复用 `ErrMissingService` 还是新增？），也没有定义校验发生在**每个模块 Init 后立即检查**还是全部 Init 后统一检查。若全部结束后才检查，依赖该服务的下游模块会先执行，`MustGet` 可能直接 panic（`:108`），而不是返回可捕获错误；
    - 未定义“声明的 Provides 缺失”时，该模块（其 `Init` 已返回 nil，可能已有副作用）是否算“已成功 Init”并需要 Close；
    - 未定义 `Init` 提供了未在 `Provides` 声明的服务、或 `Provide` 返回 `ErrDuplicateService` 被模块忽略时如何处理；
  - **测试矛盾**：§9 称“测试覆盖”（`:303`），但 `T1~T9`（`:279-287`）没有任何 `Provides` 与实际 `Provide` 不一致的用例。
- **影响**：拓扑排序与实际服务可用性之间缺少确定性契约；实现者可能按不同理解实现（panic、延迟失败、忽略），验收无法证明 §9 的缓解措施成立。
- **建议**：在 `DEL-104` 中补充明确契约：每个模块 `Init` 成功返回后**立即**校验其声明的 `Provides` 均已出现在服务表（缺失返回专用哨兵错误或明确复用哪个哨兵）；若校验失败，该模块也纳入清理；明确是否拒绝未声明服务的 `Provide`（或规定 `Init` 必须检查 `Provide` 返回值）；在 T3 增加缺失/多余 `Provides` 与重复声明用例。

#### F-03 — `Start` 错误包装使用 `%v` 破坏 `errors.Is/As` 并改变既有失败文案（错误语义/兼容性）

- **级别**：BLOCKING
- **证据**：
  - `DESIGN_CORE_FOUNDATION.md:140`：`fmt.Errorf("%w: %s: %v", ErrModuleFailed, name, err)` —— 仅 `ErrModuleFailed` 用 `%w`，原始 `err` 用 `%v`；`errors.Is(err, 原始哨兵)` 与 `errors.As` 均失效，与 `:126` “导出哨兵，便于 `errors.Is` 与测试”的目标冲突。
  - 现有 `main` 对三类 Server 失败有明确包装：`assemble server: %w`（`cmd/workbench/main.go:144`）、`e2e startup recovery: %w`（`main.go:147`）、`create server: %w`（`main.go:152`）、`configure e2e init guard: %w`（`main.go:168`）。新流程全部收敛到 `serverModule.Init` 返回，`Start` 统一包装为 `core: module init failed: server: ...`；设计 §5.1 `:207-212` 未定义如何保留这些前缀/原因链，§8 `:295` 却要求“失败路径不变”。
  - 设计自身在 §4.3 `:186` 只对 E2E 配置校验声明“错误信息前缀不变（`invalid e2e config: ...`）”，未覆盖上述 Server 错误前缀。
- **影响**：上层或测试若用 `errors.Is` 判断原因（如 `db.Err...`、`context.Canceled`、E2E 哨兵）会失败；外部日志/验收若按既有错误文案检查会出现不兼容；与“错误语义导出哨兵”设计矛盾。
- **建议**：改用 `fmt.Errorf("%w: %s: %w", ErrModuleFailed, name, err)`（Go 1.20+ 支持多 `%w`）；在 `serverModule`/`NewFromApp` 层保留原 `assemble server:` / `e2e startup recovery:` / `create server:` / `configure e2e init guard:` 包装（或明确列出允许变更并同步更新验收与日志断言）；补充 `errors.Is` 原因链测试。

#### F-04 — E2E/`main` 启动路径保真与验收可验证性不足（证据不足/验收不可验证）

- **级别**：BLOCKING
- **证据**：
  - **流程遗漏**：`DESIGN_CORE_FOUNDATION.md:210-216` 的 `run()` 新流程列出了配置校验→DB→Server 模块→`Start`→`srv.App()`/`SetE2EShutdown`→日志/监听，但没有提及 `main.go:181-185` 的监听前安全复验 `config.VerifyExplicitE2EFileUnchanged(*configPath, e2eConfigSHA256)`（错误文案 `e2e config replaced before listen`），该检查位于 `SetE2EShutdown` 之后、`slog.Info("server started")`/`app.Run` 之前。§5.1 仅在 `:203`（步骤 5）提到初始“E2E 文件校验/SHA-256”，未说明第二次复验及相对位置；按设计蓝图实施有遗漏/错位风险。
  - **`AfterInit` 细节不足**：`main.go:155-170` 除三个 `Configure*` 调用外，还包含 `filepath.Abs(dbPath)`、`filepath.EvalSymlinks`、`dbSum` 的 SHA-256、`listenAddr` 计算与各自错误包装；设计 `:209` 只列三个方法名，未给出闭包签名/数据来源/错误包装，且 `FromAppOptions.AfterInit` `:239` 只描述“在恢复之后、返回之前”。
  - **测试无法证明 E2E/main 等价**：
    - `T7`（`:285`）仅测试 `NewFromApp` 单元级行为，不覆盖 `cmd/workbench.run()` 是否传对 `AssembleOnly`/`InitState`/`AfterInit`、是否保留 `VerifyExplicitE2EFileUnchanged`、是否先 `AfterInit` 再 `srv.App()`/`SetE2EShutdown`；
    - `T9`（`:287`）仅验证非 E2E 启动烟测，E2E 仅“若环境允许”执行既有测试；现有 `internal/server/e2e_*.go` 测试是包内直接构造 `Server`/调用 `Configure*`，不经过 `main.go`；`cmd/workbench/main_test.go:14-87` 只有 `listenAddr`/`serverLogURL` 单测，没有 `run()` 测试；`T8`（`:286`）也未包含 `./cmd/workbench` 包测试；
    - 关键失败路径无测试：`RunStartupRecovery` 返回错误时模块/资源清理、`AfterInit` 返回错误（含已创建 `Server` 未注册 `"server"`）、E2E `OPEN` 状态 `AssembleOnly` 下不写业务表（openGuard）的断言；`T9` 将 E2E 标为“若环境允许”，使 §8 验收 3（“E2E guard 流程与失败路径不变”）可在未验证 E2E 的情况下通过。
- **影响**：S1 的核心价值是“零行为变化 + E2E guard 时序不变”，但目前设计与测试都不能证明 `main` 新装配与现流程等价；遗漏监听前复验还会引入实际 E2E 安全/一致性回归。
- **建议**：
  1. 在 §5.1 逐步列出当前 `main.go:139-200` 的全部检查与顺序（尤其 `VerifyExplicitE2EFileUnchanged`、`SetE2EShutdown`、`srv.App()`、日志与 `app.Run`），并明确 `AfterInit` 闭包搬移 `main.go:156-169` 的完整逻辑与错误前缀；
  2. 增加 `cmd/workbench/main_test.go` 的 `run()` 级/装配级测试（或可注入的 `runWith` 辅助）覆盖非 E2E 启动、E2E OPEN（无业务写）、`AfterInit`/`RunStartupRecovery` 失败；至少将 T7 明确扩展为 `AssembleOnly=true, InitState="OPEN"` 的无写入断言与 `AfterInit` 失败断言，并把 E2E 既有测试改为验收必跑项（或明确环境替代方案）；
  3. `T8` 增加 `go test -tags sqlite_fts5 ./cmd/workbench`，验收标准明确“E2E 不被条件跳过”。

---

### NON-BLOCKING 发现详情

#### N-01 — 拓扑排序“同层按注册顺序”实现算法未精确化（确定性/测试）

- **级别**：NON-BLOCKING
- **证据**：`DESIGN_CORE_FOUNDATION.md:166-171` 规定“Kahn 算法，同层按注册顺序稳定输出”；`T3`（`:281`）只验证 `A Provides x、B Requires x、C Requires x → A→B→C`。
- **影响**：普通 Kahn + FIFO 队列并不保证“同层按注册顺序”：例如注册顺序 `A(无依赖), C(无依赖), D(Requires C), B(Requires A)`，FIFO 可能输出 `A,C,B,D`，而按同层注册顺序应为 `A,C,D,B`。只按 T3 实现会通过测试但违背文字承诺，后续模块顺序可能出现非预期差异。
- **建议**：明确算法为按层（depth）分批、每层按注册索引排序，或改为按 `(depth, registration index)` 的优先队列；T3 增加非对称注册顺序用例固定该语义。

#### N-02 — 状态机/并发边界与 `Close` 并发语义不完整（假设性风险）

- **级别**：NON-BLOCKING
- **证据**：`DESIGN_CORE_FOUNDATION.md:140-143` 只说明 `Start/Close/Provide` 用锁、`Get` 读锁、`Init` 期间不能持写锁调用模块，但没有定义：(a) `StateStarting` 期间并发 `Close` 的行为（阻塞等待、返回 `ErrInvalidState` 还是允许中断 Init）；(b) `StateRunning`/`Closing`/`Closed` 后 `Provide` 是否允许；(c) `Validate` 执行期间 `AddValidator`/`Start` 的互斥与返回值；(d) `StateClosing` 时 `Close` 第二次调用是否阻塞于 `sync.Once`。`T5/T6` 无并发场景，`T8` 的 `-race` 只跑现有测试，未新增并发用例。
- **影响**：S1 的 `main` 是顺序调用，短期风险低；但作为底座，后续阶段并发调用可能产生数据竞争、死锁或状态歧义。
- **建议**：补充状态迁移表与各方法允许状态（如 `Provide` 仅 `StateNew|StateStarting`，`Close` 在 `Starting` 明确拒绝或等待），并增加并发 `Provide`（Init 期间）与 `Close` 的 `-race` 用例。

#### N-03 — `AddValidator`/`OnClose` API 边界不明确

- **级别**：NON-BLOCKING
- **证据**：`DESIGN_CORE_FOUNDATION.md:114` `AddValidator(name string, fn func() error)` 无返回值，但 `:181` 要求“name 唯一、fn 非 nil”，重复名/nil 是 panic、忽略还是覆盖未定义；`:118` 注释说 `OnClose` 返回“注销函数”，`:142` 又说“注销……返回 `true/false`（设计返回 `func()` 即可，内部标记停用）”，表述互相混杂；`:117-118` 对 App 已关闭后再注册 `OnClose` 只说“立即不执行并返回 no-op”，意味着回调被静默丢弃（资源可能泄漏）。
- **影响**：调用方无法通过统一错误路径处理非法参数；关闭后注册的行为不确定。
- **建议**：让 `AddValidator` 返回 `error`（或明确 panic 语义）；统一 `OnClose` 返回 `func()` 并明确“关闭后注册”是立即执行、返回错误还是文档化为禁止；增加相应测试。

#### N-04 — `NewFromApp` / `newWithDeps` 改造点细节不足

- **级别**：NON-BLOCKING
- **证据**：`DESIGN_CORE_FOUNDATION.md:255` 对 `app.Provide(ServiceServer, srv)` 已存在时写“若已存在则忽略/返回错误按实现约定：首次注册成功，重入返回 `ErrDuplicateService` 包装”，前后矛盾；同段未说明 `AfterInit` 成功但 `Provide("server")` 失败时已创建的 `Server`（以及可能已启动的 scheduler/bus）由谁清理；`:255` 说“可抽 `newWithDeps`”，`:266` 说“`New`/`NewAssembleOnly` 内部复用 `newWithDeps`”，具体签名、是否接受 `coreApp`、如何保留现有错误文案（`resolve static dir`/`create static dir`/`create admin dir`，见 `internal/server/server.go:84-95`）未定义；`FromAppOptions:236-240` 未定义 `AssembleOnly` 与 `InitState` 的优先级/合法值（非 E2E 传入零值 `""` 依赖 `RunStartupRecovery` 的默认分支碰巧等价 `legacy`）。
- **影响**：行为分叉与错误文案回归风险；测试编写者需要自行猜测契约。
- **建议**：明确 `newWithDeps(deps appDeps) (*Server, error)` 签名与错误文案保持；明确 `Provide("server")` 冲突固定返回错误、`AfterInit` 失败时不注册；明确 `AssembleOnly=true` 时 `InitState` 允许 `OPEN/CLOSED`（其余报错），`AssembleOnly=false` 固定走 `legacy`；文档声明 legacy 构造出的 `Server.core == nil`。

#### N-05 — `Server` 新增字段命名与 legacy nil 不变量

- **级别**：NON-BLOCKING
- **证据**：`internal/server/server.go:35` 已有 `app *iris.Application`；设计 `:254` 新增 `core *core.App`。字段名与导入包名 `core` 相同在 Go 语义上不冲突（编译可通过），但可读性差且易与包名混淆；同时 `New`/`NewAssembleOnly` 创建的 `Server` 不经过 `NewFromApp`，`s.core` 为 nil，设计未声明“S1 允许 nil、所有使用点需判空”。
- **影响**：后续阶段若直接假设 `s.core != nil` 会 nil panic；阅读成本上升。
- **建议**：字段改名为 `coreApp *core.App`（或 `appCore`），并在 `Server` 字段注释中声明 legacy 路径为 nil 及访问约定。

#### N-06 — 测试计划表述精度与 helper 可行性

- **级别**：NON-BLOCKING
- **证据**：
  - `T6`（`DESIGN_CORE_FOUNDATION.md:284`）写“Close 后 Get 仍可读（只读快照）或按设计返回（以设计为准：Get 不因关闭失效）”，同一断言列出两个互斥预期，属于“测试目的超出/不明确于断言”；
  - `T7`（`:285`）称“复用测试库 helper”，但现有 `newAIJobSaveTestServer`（`internal/server/aijob_save_test.go:23-45`）已内部调用 `New` 并只返回 `(*Server, *db.DB)`，不返回 `cfg`/`tokenSecret`/`logFile`，无法直接用于构造 `core.App` 测试 `NewFromApp`，需要新增 helper 或重构；
  - `T8`（`:286`）命令 `go test -tags sqlite_fts5 ./internal/core ./internal/server/ ./internal/...` 有重复路径且未包含 `./cmd/workbench`；`go vet` 未标 build tags（与测试命令不一致）；
  - `T4`（`:282`）未断言失败模块自身 `Close` 不被调用（若约定为“仅已成功 Init 模块”）。
- **影响**：测试实现可能偏离意图或遗漏编译验证；T6 断言无法直接落地。
- **建议**：T6 删除“或按设计返回”，先在设计 §4.1 明确 `Get` 在 `Closed` 后行为再写断言；T7 明确新建 helper（返回 deps 或 `core.App`）；T8 统一命令并加入 `./cmd/workbench`；T4 补负向断言。

#### N-07 — 上游 `Registry` 接口未体现/未声明延期

- **级别**：NON-BLOCKING
- **证据**：上游 `DEL-102` §6.2（`DESIGN_WORKBENCH_TARGET_ARCHITECTURE.md:291-307`）定义 `Registry` 接口与 `GetAs[T any](r Registry, name string)`；`DEL-104` §3/§4.1（`:65-68,111`）直接使用 `GetAs[T any](a *App, name string)`，未定义 `Registry`，也未声明“S1 先不抽 Registry，后续阶段再引入”。
- **影响**：与上游目标架构存在可见偏差，下游 P1/P4 可能预期 `Registry` 抽象；不阻碍 S1 内部功能。
- **建议**：在非目标/后续计划中明确 `Registry` 接口延期及迁移时机，或增加兼容的空接口 `type Registry interface { Provide/Get/OnClose }` 让 `GetAs` 面向接口，避免后续破坏性改签名。

---

## 核对通过项（供参考，不替代发现清单）

1. **启动主干顺序**：`cmd/workbench/main.go:52-201` 实际为“默认 logger → 解析 `-config` → `LoadWithRaw` → `E2E.Validate`（64-66）→ E2E 文件校验/SHA（68-75）→ 重建 logger（78）→ 目录创建（86-94）→ `OpenE2EVerified`/`Open`（97-119）→ `defer database.Close()`（120）→ token secret/首次告警（122-135）→ `NewAssembleOnly`+`RunStartupRecovery` 或 `New`（140-154）→ E2E 三个 Configure（155-170）→ `srv.App()`/`SetE2EShutdown`（172-179）→ `VerifyExplicitE2EFileUnchanged`（181-185）→ 启动日志/`app.Run`（187-200）”。设计 §5.1 对该主干的映射基本忠实（F-04 指出的遗漏除外）。
2. **`database.Close` 归属与 defer 顺序**：现有 `defer database.Close()` 在 `main.go:120`，设计将 `defer app.Close` 放在 `Start` 成功后的步骤 10（`DESIGN_CORE_FOUNDATION.md:214`），LIFO 为 `app.Close` 先于 `database.Close`；`core` 不接管 DB 关闭，可避免双重关闭（前提是 F-01 的模块/`OnClose` 清理语义修正）。
3. **`New`/`NewAssembleOnly` 兼容性**：`internal/server/server.go:71-109` 当前签名与行为（`New` 调 `NewAssembleOnly` + `RunStartupRecovery("legacy")`；E2E 走 `NewAssembleOnly` + `RunStartupRecovery(e2eInit.State)`）与设计 §5.2 `:242-256` 方向一致；现有测试大量通过 `newAIJobSaveTestServer` 调用 `New`（如 `internal/server/aijob_save_test.go:40`），保留签名可避免大面积测试改动。
4. **范围/依赖**：设计 §6（`:258-273`）限定在 `internal/core`、`internal/server/app.go`、`server.go` 小改、`main.go`、`CHANGELOG.md`；未引入 DB 迁移、HTTP 路由、前端或 `go.mod` 变更；`internal/core` 仅标准库（测试使用 testify，`go.mod:58` 已作为 indirect 存在）；Go 版本 `go 1.25.0` 支持 `errors.Join` 与泛型。
5. **`Server` 字段无编译级冲突**：`server.go:35` 已有 `app *iris.Application`，新增 `core *core.App`（设计 `:254`）在 Go 中不冲突（字段名不与包标识符同作用域）；命名问题见 N-05。
6. **E2E 路径覆盖手段**：`FromAppOptions{AssembleOnly, InitState, AfterInit}` 在接口层面能表达 `NewAssembleOnly` + `RunStartupRecovery(state)` 与 legacy 两条路径，且 `RunStartupRecovery`（`server.go:115-229`）本身未要求改动，方向可行；但落地契约与验证需按 F-02/F-04/N-04 补齐。

---

## 结论与实施授权建议

- **整体结论**：**FAIL**（4 项 BLOCKING：`F-01`、`F-02`、`F-03`、`F-04`；另有 7 项 NON-BLOCKING 改进项）。
- **原因概述**：设计在范围控制、启动主干和兼容构造思路方面总体成立，但核心生命周期/错误/一致性契约存在可实现性歧义与矛盾，且 E2E 主启动路径的保真与验收验证不足；在当前文本下直接实施容易产生双重 Close/回调泄漏、错误链与失败文案回归、`Provides` 校验落空以及 E2E 路径回归且无法被 T1~T9 检出。
- **是否可进入 S1 实施授权**：**否（当前不可进入）**。建议先由设计者修订 `DEL-104`（关闭 `F-01`~`F-04`，并酌情处理 `N-01`~`N-07`）后重新提交独立设计审查；复审通过且用户另行给出实施授权（`L2-PROD`/`L2-TEST`/`L2-TEST-EXEC`）后，方可进入实施阶段。
- **声明**：本报告仅代表独立设计审查结论，**不构成用户批准或实施授权**；本次未修改任何源码、测试、配置、既有文档或既有报告，仅写入本审查报告文件。
