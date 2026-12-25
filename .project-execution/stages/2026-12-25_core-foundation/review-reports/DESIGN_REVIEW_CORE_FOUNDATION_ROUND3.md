# Core 骨架（P0-S1）详细设计 V3 独立复审报告（第 3 轮）

## 首屏摘要（面向人）

- **一句话结论**：V3 已关闭第 2 轮的 **F-01、F-05、F-06**，并保持 **F-02/F-04** 关闭；但 **F-03 仍未完全关闭（BLOCKING 残留）**：`ModuleError` 本身已正确保持原始错误文案与 `errors.Is/As` 链，但 `runWith`/`main.go` 对 `serve` 的 `"server run: %w"` 包装以及 `"load config: %w"` 的包装职责存在直接矛盾，按代码片段实现会丢失 `server run:` 前缀。整体结论为 **FAIL（仅剩 1 项阻断，修复后可复审）**，当前仍不建议进入 S1 实施授权。
- **当前状态**：`DEL-108` 第 3 轮独立复审完成；`DEL-104` V3、`MANIFEST` V4 已读；实施与测试尚未授权；本次仅创建本报告文件。
- **用户需要做什么**：要求设计者修正 **F-03 残留**（统一 `serve` 错误包装位置并补 T8 断言，清理 `load config` 归属矛盾）并复审；其余非阻断项（N-11~N-13）可一并澄清。修订关闭前不要授权 S1 实施与测试。
- **关键要点**：
  1. **F-01 已关闭**：`Start` 的 `Validate`/拓扑失败分支现在也调用 `cleanup(ctx)` 执行 `StateNew` 预注册 `OnClose`；`cleaned`/`closeErr` 与 `Failed→Close` 语义自洽；T4 已覆盖（`DESIGN_CORE_FOUNDATION.md:174-175,186-204,375`）；
  2. **F-03 部分关闭（阻断残留）**：`ModuleError` 的 `Error()`/`Unwrap`/`Is` 语义成立，`errors.Join(moduleErr, nil)` 的 `Error()` 仍等于原模块错误文本，原前缀经 `Start` 不再被改写；但 `runWith` 步骤 11 的 `return serve(irisApp, addr)`（`:302`）与 `run()` 闭包（`:305`）均未包装 `"server run: %w"`，而 `:305` 又声称 `run()` 包装 `"load config: %w"`（与 `:261`、`:309` 矛盾），T8 也没有 `serve` 返错用例；
  3. **F-05 已关闭**：§4.4 示例改为 `A, C, D, B`，T3 期望同步为 `A,C,D,B`（`:235,374`）；
  4. **F-06 已关闭**：`serverModule` 现完整声明 `Name="server"`、`Provides=["server"]`、`Requires=["config","db","tokenSecret","logFile"]`、`Close=nil`，与 `NewFromApp` 内 `Provide("server")` 及 App 预提供四服务一致（`:270-277,346`）；`db.E2EInitStateOpen/Closed` 常量确实存在且取值 `"OPEN"/"CLOSED"`（`internal/db/e2e_bootstrap.go:23-25`）；
  5. 前序 N-01 随 F-05 关闭；N-05/N-07 已关闭；N-02/N-03/N-04/N-06/N-08~N-10 仍为 **NON-BLOCKING** 残余（详见 N-11~N-13）。
- **未决问题 / 风险**：`runWith` 各步骤错误包装的“唯一权威清单”与代码片段需一致；`errors.Join` 单元素行为的说明精度；E2E 预打开 `filepath.Abs` 细节；测试 T8 的 `serve` 失败断言与 `verifyE2EConfigUnchanged` 注入参数断言。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-108` |
| Stage | `2026-12-25_core-foundation` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-25 |
| 文档类型 | `DESIGN_REVIEW`（第 3 轮复审） |
| 审查对象 | `DEL-104` Core 骨架详细设计（V3） |
| 前序报告 | `DEL-106`（第 1 轮）、`DEL-107`（第 2 轮，FAIL：F-01/F-03 残留 + F-05/F-06） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer，未参与本阶段设计、实施或任何一轮修订；仅依据只读文档与源码独立复审；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不等于用户批准或实施授权，用户已认可 `DEC-20261225-003` 不降低审查标准。 |
| 本轮结论 | **FAIL**（1 项 BLOCKING：F-03 残留；当前不建议进入 S1 实施授权） |

---

## 审查对象与版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-25_core-foundation/MANIFEST.md` | V4 |
| 受审详细设计 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_core-foundation/design/DESIGN_CORE_FOUNDATION.md` | `DEL-104` V3 / SUBMITTED |
| 第 2 轮审查报告 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_core-foundation/review-reports/DESIGN_REVIEW_CORE_FOUNDATION_ROUND2.md` | `DEL-107` V1 / VERIFIED |
| 第 1 轮审查报告 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_core-foundation/review-reports/DESIGN_REVIEW_CORE_FOUNDATION.md` | `DEL-106` V1 / VERIFIED |
| 上游架构 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_dsh-architecture-design/design/DESIGN_WORKBENCH_TARGET_ARCHITECTURE.md` | `DEL-102` |
| 源码基线 | git `HEAD` = `b5d9029d0bb406104a9616633b7a8a0689e43ddd`；只读核对 | 只读 |
| 重点核对源码 | `cmd/workbench/main.go`（`:52-201`）、`internal/server/server.go`、`internal/server/routes.go`、`internal/server/e2e_probe.go`、`internal/server/e2e_init_guard.go`、`internal/db/e2e_bootstrap.go`（`:23-28,530+`）、`internal/db/e2e_init_guard.go`、`internal/config/config.go`（`:445-520,775-781`）、`internal/server/e2e_*_test.go`、`internal/db/e2e_*_test.go` | 只读 |

> 仓库仍不存在 `internal/core`；本报告为设计文本静态复审，不是实现验收。

---

## 方法与限制

1. **逐条核对**：将 V3 的设计章节/行号与 `DEL-106`/`DEL-107` 问题清单、`cmd/workbench/main.go` 现有代码逐项比对；特别核对错误包装职责、`ModuleError` 语义、E2E 常量与现有测试。
2. **只读命令**：仅使用 Read/Grep 及只读 shell（`grep`、`sed`、`ls`、`git rev-parse` 等）；未运行测试/构建/vet，未修改任何既有文件。
3. **限制**：设计尚未实施；`ModuleError`、`errors.Join` 与并发锁行为基于 Go 语言/标准库语义分析；未执行 E2E Harness 外部脚本；不验证实现结果。

---

## 一、第 2 轮问题关闭核对

### 汇总

| 编号 | 第 2 轮问题 | V3 结论 | 关键证据（V3 设计 / 源码） |
|---|---|---|---|
| F-01 | `Start` 失败清理跳过 `StateNew` 注册的 `OnClose` | **已关闭** | V3 `:174-175,186-204,375` |
| F-03 | `ModuleError` 与原错误前缀 / `runWith` 包装职责 | **未完全关闭（BLOCKING 残留）** | V3 `:191-203,261,302,305,309-312`；`main.go:60-198` |
| F-05 | 拓扑算法与示例/T3 期望矛盾 | **已关闭** | V3 `:233-235,374` |
| F-06 | `serverModule` 契约缺失导致 `Provide("server")` 受限 | **已关闭** | V3 `:270-277,346`；`db/e2e_bootstrap.go:23-28` |
| F-02 | `Provides` 契约（前轮已关闭） | **保持关闭** | V3 `:146,148,158,179-180,188,191,234,374` |
| F-04 | `main/E2E` 流程与测试（前轮已关闭） | **保持关闭** | V3 `:261-303,309,374-381`；`main.go:139-200` |

### F-01 核对：已关闭

- V3 `Start` 步骤 2（`:174`）：`Validate()` 失败 → 先调用 `cleanup(ctx)`（明确“此时 `started` 为空，但会执行 `StateNew` 阶段已注册的 `OnClose` 回调”）→ 状态 `StateFailed` → 返回 `errors.Join(validateErr, closeErr)`；
- 步骤 3（`:175`）：拓扑失败同样先 `cleanup(ctx)` → `StateFailed` → `errors.Join(topoErr, closeErr)`；
- `cleanup`（`:184-189`）幂等（`cleaned` 提前返回 `closeErr`）、逆序 Close `started`、逆序执行 `closers`、清空列表、设置 `cleaned=true`、`errors.Join` 聚合；
- 步骤 4（`:178-180`）：`Init` 返回错误不加入 `started`（模块自行清理部分副作用）；`Init` 成功但 `Provides` 校验失败则已在 `started` 中并被 Close；
- `StateFailed→Close`（`:165,204`）：仅转 `StateClosed` 返回 `closeErr`，不重复 Close/OnClose；
- T4（`:375`）已补充 “Validate/拓扑失败分支也执行 StateNew 注册的 OnClose、模块错误/cleanup 错误被 join” 的断言。
- **结论**：第 2 轮 F-01 残留已关闭，状态与清理语义自洽。

### F-03 核对：未完全关闭（BLOCKING 残留）

**已关闭部分（确认）**：
- `ModuleError`（V3 `:193-203`）：`Error()` 返回 `e.Err.Error()`，`Unwrap()` 返回 `e.Err`，`Is(target)` 对 `ErrModuleFailed` 返回 true。按 Go `errors` 语义：
  - `errors.Is(err, ErrModuleFailed)` 成立（命中 `Is`）；
  - `errors.Is(err, 原哨兵)`、`errors.As(err, &原类型)` 成立（经 `Unwrap` 递归）；
  - `err.Error()` 与原模块错误文本完全一致（无 `core: module init failed:` 外层改写）；`Start` 使用 `&ModuleError{Module: m.Name(), Err: err}`（V3 `:191,311`）；
- `runWith` 现列出大部分现有包装文案（V3 `:309`），逐项核对当前 `cmd/workbench/main.go`：

| 现有文案 | 当前 `main.go` 行号 | V3 对应位置 | 核对结果 |
|---|---|---|---|
| `"load config: %w"` | `main.go:60-62` | V3 `:261`（runWith 步骤 1）、`:309`；但 `:305` 又称 `run()` 包装 | **职责表述矛盾**（`:305` vs `:261/:309`） |
| `"invalid e2e config: %w"` | `main.go:64-66` | V3 `:263`（validator 内） | 一致 |
| `"invalid e2e config file: %w"` | `main.go:70-72` | V3 `:309` 列出（步骤 3 `:265` 未内联） | 清单有；步骤实现细节需按清单执行 |
| `"create directory %s: %w"` | `main.go:90-93` | V3 `:309` 列出（步骤 4 `:266` 未内联） | 清单有；步骤实现细节需按清单执行 |
| `"open e2e database: %w"` | `main.go:104-113` | V3 `:267,309` | 一致 |
| `"open database: %w"` | `main.go:115-118` | V3 `:267,309` | 一致 |
| `"load token secret: %w"` | `main.go:123-126` | V3 `:309` 列出（步骤 6 `:269` 未内联） | 清单有 |
| `"resolve e2e db path: %w"` | `main.go:100-103`（打开前）与 `main.go:157-160`（AfterInit） | V3 `:309` 列出、`:284`（AfterInit）；但步骤 5 `:267` 未显式展示打开前 `filepath.Abs(dbPath)`/`db.E2EOptions` | **打开前 Abs/选项未展开**（列为 N-11 非阻断，但建议补） |
| `"canonicalize e2e db path: %w"` | `main.go:161-163` | V3 `:285,309` | 一致 |
| `"configure e2e init guard: %w"` | `main.go:167-169` | V3 `:289,309` | 一致 |
| `"e2e config replaced before listen: %w"` | `main.go:181-184` | V3 `:301,309` | 一致 |
| `"server run: %w"` | `main.go:197-199` | V3 `:309` 声称 `run()` 包装；但 `:302` 是 `return serve(irisApp, addr)`，`:305` 的 `serve` 闭包直接 `return app.Run(...)` 未包装 | **未实现/自相矛盾（阻断）** |

**阻断残留详情**：
1. **`server run: %w` 包装位置矛盾且不可按片段实现**：V3 步骤 11（`:302`）`runWith` 直接 `return serve(irisApp, addr)`；`main.go` 的 `run()`（`:305`）给出的闭包是 `func(app, addr) error { return app.Run(...) }`，没有 `fmt.Errorf("server run: %w", err)`。V3 `:309` 称“`run()` 仅负责 `"server run: %w"`（`serve` 返回错误时包装）”，但 `runWith` 同时返回配置/DB/装配等错误，`run()` 无法区分错误是否来自 `serve`（除非引入专用错误类型）；按片段实现会丢失 `server run:` 前缀，按 `:309` 在 `run()` 包装所有 `runWith` 错误则会把 `load config:` 等错误错误地加上 `server run:` 前缀。T8（`:379`）只传 `serve` 返回 nil 的 fake，**没有 `serve` 返回错误的断言**。
2. **`load config: %w` 归属仍矛盾**：V3 步骤 1（`:261`）已把 `LoadWithRaw` 放在 `runWith` 并由 `runWith` 包装 `load config:`，`:309` 也列在 `runWith` 职责内；但 V3 `:305` 仍写“`run()` 内错误包装保持 `"load config: %w"`/`"server run: %w"` 等原样”。该段是实施者最直接复制的 `main.go` 调用片段，按字面在 `run()` 包装 `load config:` 会改变错误层级或误包装后续错误。
- **影响**：F-03 的核心要求是“原有错误文案与 `errors.Is/As` 链不变”；`ModuleError` 已解决模块错误文本，但 `server run:` 路径按 V3 片段会回归，且没有测试捕获；`load config:` 归属不清会导致 `runWith` 测试与生产 `main.run()` 错误文本不一致。
- **建议**：
  1. 二选一明确 `serve` 错误包装位置：**(a)** 在 `main.go` 传入的 `serve` 闭包内写 `if err := app.Run(...); err != nil { return fmt.Errorf("server run: %w", err) }`，`runWith` 原样返回 `serve` 错误；或 **(b)** 在 `runWith` 步骤 11 写 `if err := serve(irisApp, addr); err != nil { return fmt.Errorf("server run: %w", err) }`；同时修正 `:309` 的职责描述，删除 `:305` 中 `run()` 包装 `load config:` 的表述，改为 `runWith` 负责 `load config:`；
  2. T8 增加 `serve` 返回哨兵错误时 `runWith` 返回 `errors.Is(err, sentinel)` 且 `err.Error()` 以 `server run: ` 开头、`serve` 被调用一次的断言；同时断言非法配置错误以 `load config:` / `invalid e2e config:` 开头（与设计清单一致）；
  3. 将 `:309` 清单中的 `invalid e2e config file`/`create directory`/`load token secret`/打开前 `resolve e2e db path` 在步骤 1~6 内联标注，避免实施遗漏（步骤 5 明确 `absDBPath` 与 `db.E2EOptions` 字段）。

### F-05 核对：已关闭

- V3 §4.4 规则 5（`:235`）：注册顺序 `A(无依赖), C(无依赖), D(Requires C), B(Requires A)` → 注册索引 A=0, C=1, D=2, B=3，depth A=0,C=0,B=1,D=1 → 按 `(depth, 注册索引)` 输出 `A, C, D, B`；
- T3（`:374`）期望同步为 `A,C,D,B`；算法描述（`:233`）与示例/T3 一致。**关闭。**

### F-06 核对：已关闭

- V3 `:272-277` 明确 `serverModule` 完整实现 `core.Module`：`Name()="server"`、`Provides()=[]string{"server"}`、`Requires()=[]string{"config","db","tokenSecret","logFile"}`、`Close(ctx)=nil`；
- V3 `:270` App 预提供四个服务名与服务常量匹配（建议改用 `server.Service*` 常量，见 N-12）；拓扑规则下 `Requires` 由外部服务覆盖合法（`:231-232`）；
- `serverModule.Init` 内 `NewFromApp` 执行 `app.Provide("server", srv)` 时，`Provides` 已声明 `"server"`，不触发 `ErrUndeclaredProvide`；V3 `:346` 也明确调用模块必须声明该项；
- `db.E2EInitStateOpen = "OPEN"`、`db.E2EInitStateClosed = "CLOSED"`、`E2EInitGuardProtocolVersion = 1` 确实存在于 `internal/db/e2e_bootstrap.go:23-28`；`OpenE2EVerified` 成功返回的 `E2EInitInfo.State` 仅可能为 `OPEN`/`CLOSED`（`e2e_bootstrap.go:857-880`，`INITIALIZING`/`BROKEN` 直接返回错误），V3 `:327,345` 的 `InitState` 校验与常量/取值匹配。**关闭。**
- **附注（非阻断）**：`runWith` 的 `app.Register(serverModule{...})`（`:272`）与 `app.Provide(...)`（`:270`）仍未展示返回值检查；S1 新 App 下不会失败，但建议实现时检查并返回错误（N-12）。

### F-02 / F-04 及前序 N-01~N-07 复核

| 项目 | 状态 | 说明 |
|---|---|---|
| F-02 | 保持关闭 | `Provides` 立即校验、`ErrProvideMismatch`/`ErrUndeclaredProvide`、失败纳入清理、T3 覆盖（V3 `:146,148,158,179-180,222,374`）；建议 T3 同时断言 `errors.Is(err, ErrModuleFailed)` 与 `ErrProvideMismatch`（非阻断） |
| F-04 | 保持关闭 | `VerifyExplicitE2EFileUnchanged` 监听前复验（`:301`）、AfterInit 完整闭包（`:281-291`）、`runWith`/T8（`:255-303,379`）、E2E 必跑（`:388`）；E2E 既有测试无 `t.Skip` |
| N-01 | 已关闭（随 F-05） | 排序算法/示例/T3 一致（`:233-235,374`） |
| N-02 | 仍为非阻断 | 状态表已补（`:152-167`），但 `stateMu` 是否跨 `Init` 持有、`cleanup` 回调期间释放 `mu`、并发 `Close` 第二调用者返回 `ErrInvalidState` 的口径仍未钉死（N-13） |
| N-03 | 仍为非阻断 | `AddValidator` 返回 error、`ErrDuplicateValidator`；`OnClose` 清理后注册文案“不执行、返回 no-op/实现不静默执行”仍矛盾；validator nil/空名复用 `ErrInvalidService`（N-13） |
| N-04 | 基本关闭（附 F-06） | `FromAppOptions`/`newWithDeps`/`coreApp` 契约明确（`:325-349`）；`NewFromApp` 对 `Provide` 返回 `ErrUndeclaredProvide` 的通用处理仍仅由调用方声明约束（`:346`） |
| N-05 | 已关闭 | `Server` 字段改为 `coreApp *core.App`，legacy 为 nil 已声明（`:32,347,349`） |
| N-06 | 基本关闭 | T1/T2/T4/T6/T7/T8/T9 明显增强；T3 已修正（F-05）；T5 并发 Close 断言口径与 T9 `-race` 测试命名依赖仍未完全精确（N-13） |
| N-07 | 已关闭 | `Registry` 接口由 `*App` 实现、`GetAs` 面向 `ServiceGetter`（`:44,87-100`） |

---

## 二、新发现问题（均为 NON-BLOCKING）

### 汇总

| 编号 | 级别 | 主题 | 主要证据 |
|---|---|---|---|
| N-11 | NON-BLOCKING | `errors.Join(moduleErr, nil)` 并非返回 `moduleErr` 本身；`runWith` 步骤 5 未展开 E2E 打开前 `filepath.Abs`/`E2EOptions`；`listenURL` 函数名与源码不符 | V3 `:191,203,267,284`；`main.go:100-112,159,204` |
| N-12 | NON-BLOCKING | `runWith` 伪代码忽略 `app.Register`/`app.Provide` 返回错误；`serverModule` 用字面量而非 `server.Service*` 常量 | V3 `:270,272-277`；`internal/server/app.go` 常量规划 `:317-323` |
| N-13 | NON-BLOCKING | 前序 N-02/N-03/N-06/N-10 的测试与并发/文档精度残余（StateMu 持锁范围、cleanup 释放 `mu`、`OnClose` 文案、T5 并发 Close 口径、T9 `-race` 命名、`verifyE2EConfigUnchanged` 测试隔离） | V3 `:163,165-167,186-193,375,376,380` |

#### N-11 — `errors.Join` 语义说明与 runWith 细节精度

- **级别**：NON-BLOCKING
- **证据**：
  - V3 `:191,203` 称“`closeErr` 为 nil 时 `errors.Join` 返回 `moduleErr` 本身”；按 Go 标准库 `errors.Join` 会返回一个 `joinError` 包装（仅一个元素时 `Error()` 仍等于 `moduleErr.Error()`，`errors.Is/As` 正常），但 `err == moduleErr` 不成立且类型为 `*joinError`；若测试/代码依赖身份比较会误判。建议改为“`errors.Join(moduleErr, nil)` 的 `Error()` 与 `moduleErr.Error()` 一致（go 1.20+ 单元素 join 文本等价）”，或实现时 `if closeErr == nil { return moduleErr }`（更直观，行为等价，tests 的 `err.Error()` 一致）。
  - V3 步骤 5（`:267`）只写 `db.OpenE2EVerified / db.Open`，未显式写出打开前的 `absDBPath, aerr := filepath.Abs(dbPath)`（错误 `"resolve e2e db path: %w"`）及 `db.E2EOptions` 的四个预期 dev/ino 字段（`main.go:99-112`）；步骤 4（`:266`）也未内联 `create directory %s: %w`。虽然 `:309` 总清单与“逐步对齐 main.go”可补足，但按“完整步骤”实现易漏，建议将打开前 Abs/Options 与 `create directory` 包装内联到步骤 4/5。
  - V3 `:247` 写保留函数 `parseLogLevel`/`listenAddr`/`listenURL`；实际 `cmd/workbench/main.go:204` 函数名为 `serverLogURL`，不存在 `listenURL`（应为笔误），实施时不要重命名已有函数/测试（`main_test.go:71-87` 测试 `serverLogURL`）。
- **影响**：文档精度/实施提示；不改变已确认的主流程结论，但可能让测试/实现走弯路。
- **建议**：按上述修正文案；步骤 5 明确 `absDBPath` + `db.E2EOptions` 字段；保留 `serverLogURL` 原名。

#### N-12 — `runWith` 忽略错误返回与常量一致性

- **级别**：NON-BLOCKING
- **证据**：V3 `:270` 连续 `app.Provide(...)`、`:272` `app.Register(serverModule{...})` 均未写返回值检查；`:276` `Requires` 使用字面量 `"config"` 等，而 `:317-323` 规划使用 `server.Service*` 常量。
- **影响**：新 App 上 `Provide/Register` 预期不会失败，S1 风险低；后续模块增加时若重名会静默丢失错误。
- **建议**：伪代码写明 `if err := app.Provide(...); err != nil { return err }` / `if err := app.Register(...); err != nil { return err }`；`serverModule` 使用 `server.ServiceConfig` 等常量避免拼写漂移。

#### N-13 — 前序非阻断残余（状态机/测试精度）

- **级别**：NON-BLOCKING
- **证据**：
  - `V3 :163` `OnClose` 清理后注册“不执行、返回 no-op（文档注明：清理后禁止再注册；实现不静默执行）”仍自相矛盾；`:160` validator nil/空名复用 `ErrInvalidService`；建议统一表述/错误哨兵；
  - `V3 :167` 未说明 `Start` 是否在整个 `Init` 期间持有 `stateMu`（若持有，并发 `Close` 会阻塞而不是返回 `ErrInvalidState`，见 `:165`），`cleanup` 调用模块 `Close`/`OnClose` 时是否释放 `mu` 未写明；T5 `:376` “并发 Close 只执行一次”与状态表 `closing` 返回 `ErrInvalidState` 的口径需区分（并发第二调用应断言 `ErrInvalidState`，顺序重调才返回同一 `closeErr`）；
  - `V3 :380` T9 `-race` 使用 `-run 'TestCore|TestApp|TestModule|TestNewFromApp|TestE2E'`，但 §7 未规定新增测试函数命名；建议明确命名或去掉 `-run` 对 core 全包运行；
  - `V3 :253,379` `verifyE2EConfigUnchanged` 为包级可变变量，T8 须用 `t.Cleanup` 恢复并禁止并行；另记录/断言传入 `configPath` 与 `e2eConfigSHA256` 更完整。
- **影响**：属于实现/测试精度与并发假设性风险，不构成 S1 功能阻断，但建议在实施时随手收敛。

---

## 三、结论与实施授权建议

- **整体结论**：**FAIL**。
  - **已关闭**：F-01（Validate/拓扑失败也执行 `OnClose` 清理，T4 覆盖）、F-05（排序/示例/T3 统一为 `A,C,D,B`）、F-06（`serverModule` 声明完整且与 `Provide("server")`/App 预提供四服务/`db` 常量匹配）；F-02、F-04、N-01、N-05、N-07 保持关闭。
  - **唯一剩余阻断（F-03 残留）**：`ModuleError` 错误链/文案已正确；但 `runWith` 的 `serve` 错误包装与 `main.go` 片段不一致（`:302`/`:305` 未包装 `"server run: %w"`，`:309` 却称 `run()` 包装，且 `run()` 无法区分错误来源），`:305` 仍称 `run()` 包装 `"load config: %w"` 与 `:261/:309` 矛盾；T8 缺少 `serve` 返错断言。按现状实施会丢失/错置既有错误前缀，违反 F-03 与 §8.3 验收标准。
  - **非阻断**：N-11~N-13（`errors.Join` 说明精度、步骤 5 打开前 Abs/Options 内联、`listenURL` 笔误、`Register/Provide` 返回值、常量一致性、并发/测试命名/测试隔离残余）。
- **是否可进入 S1 实施授权**：**否（当前不可进入）**。建议设计者仅需修正 **F-03 残留**（二选一确定 `serve` 包装位置、修正 `:305/:309` 文案、补 T8 的 `serve` 错误与 `load config`/`invalid e2e config` 断言，并顺手处理 N-11~N-13）后提交一次轻量复审；复审通过且用户另行给出实施授权（`L2-PROD`/`L2-TEST`/`L2-TEST-EXEC`）后，方可进入实施。
- **声明**：本报告仅为第 3 轮独立设计审查结论，**不构成用户批准或实施授权**；本次未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。`MANIFEST.md` V4 尚未登记 `DEL-108`，由 Maintainer 后续按治理流程更新（本次不修改）。
