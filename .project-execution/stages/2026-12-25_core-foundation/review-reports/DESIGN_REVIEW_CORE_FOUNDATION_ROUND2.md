# Core 骨架（P0-S1）详细设计 V2 独立复审报告（第 2 轮）

## 首屏摘要（面向人）

- **一句话结论**：V2 已实质关闭第 1 轮的 **F-02（Provides 契约）** 与 **F-04（main/E2E 保真与必跑测试）**，但 **F-01、F-03 仍有阻断性残留**，并新发现 **F-05（拓扑示例/T3 断言与算法矛盾）**、**F-06（生产模块 `serverModule` 声明缺失，触发新 `Provide` 限制）**；整体结论为 **FAIL**，仍不建议进入 S1 实施授权，需修订为 V3 后复审。
- **当前状态**：`DEL-107` 第 2 轮独立复审完成；`DEL-104` V2 已提交、`MANIFEST` V3 登记 `DEL-107 NOT_CREATED`；实施与测试仍未授权；本次仅新增本报告文件。
- **用户需要做什么**：要求设计者按本报告修正 **F-01 残留、F-03 残留、F-05、F-06**（并处理 N-02/N-03/N-04/N-06/N-08 中的低风险项）后再复审；在阻断项关闭前不要授权 S1 实施与测试。
- **关键要点**：
  1. **F-01 未完全关闭**：`Init` 失败路径已正确逆序 Close 已启动模块 + `OnClose` 且防重复清理，但 `Start` 的 `Validate`/拓扑失败分支直接设 `cleaned=true` 跳过 `cleanup`，`StateNew` 预注册的 `OnClose` 永不执行（`DESIGN_CORE_FOUNDATION.md:174-175,186-188`）；
  2. **F-03 部分关闭**：多 `%w` 与 `errors.Is` 链已修复，但经 `Start` 包装后最终错误最外层变为 `core: module init failed: server: create server: ...`，与 §8.3“失败错误前缀不变”矛盾；且 `runWith` 中 `load config: %w` 的归属与源码不符（`DESIGN_CORE_FOUNDATION.md:191,288,371`）；
  3. **F-05 新阻断**：§4.4 规定按 `(depth, 注册索引)` 排序，但同节示例及 T3 期望 `A,C,B,D` 与注册序 `A,C,D,B` 矛盾（正确按注册序应为 `A,C,D,B`）；
  4. **F-06 新阻断**：V2 新增“模块 `Init` 内 `Provide` 仅允许声明服务”后，`serverModule` 必须声明 `Provides: ["server"]` 才能让 `NewFromApp` 内 `app.Provide("server", srv)` 成功；但 V2 全文未定义 `serverModule` 的 `Name/Provides/Requires/Close`，也未检查 `Register`/`Provide` 错误；
  5. **测试设计**：T4/T5/T7/T8/T9/T10 明显加强，E2E 既有测试已改为验收必跑；但 T3 断言错误（F-05）、T7 直接测 `NewFromApp` 不会暴露 `serverModule` 声明问题（F-06），且无 `runWith` 层 Server 失败文案断言（F-03）。
- **未决问题 / 风险**：`ONClose` 预注册与 `Start` 早失败语义；`runWith` 各中间错误包装逐项映射；`serverModule` 契约；`App` 在 `Init/cleanup` 期间锁释放细节；T5 并发 Close 与状态表“closing 返回 ErrInvalidState”的断言口径。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-107` |
| Stage | `2026-12-25_core-foundation` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-25 |
| 文档类型 | `DESIGN_REVIEW`（第 2 轮复审） |
| 审查对象 | `DEL-104` Core 骨架详细设计（V2） |
| 前序报告 | `DEL-106`（第 1 轮，FAIL：F-01~F-04 + N-01~N-07） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer，未参与本阶段设计、实施或第 1 轮修订；仅依据只读文档与源码独立复审；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不等于用户批准或实施授权，用户已认可 `DEC-20261225-003` 不降低审查标准。 |
| 本轮结论 | **FAIL**（4 项 BLOCKING：F-01 残留、F-03 残留、F-05、F-06；不建议进入 S1 实施授权） |

---

## 审查对象与版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-25_core-foundation/MANIFEST.md` | V3（`DEL-107` 登记为 NOT_CREATED） |
| 受审详细设计 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_core-foundation/design/DESIGN_CORE_FOUNDATION.md` | `DEL-104` V2 / SUBMITTED |
| 第 1 轮审查报告 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_core-foundation/review-reports/DESIGN_REVIEW_CORE_FOUNDATION.md` | `DEL-106` V1 / VERIFIED |
| 用户认可记录 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_core-foundation/decisions/DECISION_RECORD_CORE_FOUNDATION_APPROVAL.md` | `DEL-105` V1 / `DEC-20261225-003` / ACCEPTED |
| 上游架构 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_dsh-architecture-design/design/DESIGN_WORKBENCH_TARGET_ARCHITECTURE.md` | `DEL-102`（§6.1/6.2、P0/S1） |
| 源码基线 | git `HEAD` = `b5d9029d0bb406104a9616633b7a8a0689e43ddd`；只读核对 | 只读 |
| 重点核对源码 | `cmd/workbench/main.go`、`cmd/workbench/main_test.go`、`internal/server/server.go`、`internal/server/routes.go`、`internal/server/e2e_probe.go`、`internal/server/e2e_init_guard.go`、`internal/server/e2e_*_test.go`（含 `newE2EInitGuardTestServer`）、`internal/server/aijob_save_test.go`、`internal/config/config.go`、`internal/db/e2e_*.go`、`internal/db/e2e_*_test.go`、`internal/db/db.go` | 只读 |

> 仓库中仍不存在 `internal/core` 目录；本报告是对 V2 设计文本的静态复审，不是实施验收。

---

## 方法与限制

1. **逐条复核**：按 `DEL-106` 的 F-01~F-04 与 N-01~N-07 逐项对照 V2 章节/行号及现有源码，判断关闭/未关闭与是否引入新问题。
2. **只读检查**：仅使用 Read/Grep 与只读 shell（`grep`、`sed`、`ls`、`git rev-parse` 等）核对源码与测试 helper；未运行测试/构建/vet，未修改任何既有文件。
3. **限制**：设计尚未实施，锁实现、测试精度等只能基于文本判断；未执行 E2E Harness 外部脚本；不验证实现结果。

---

## 一、第 1 轮 F-01~F-04 关闭核对

### 汇总

| 编号 | 第 1 轮问题 | V2 结论 | 关键证据（V2 设计 / 源码） |
|---|---|---|---|
| F-01 | `Start` 失败清理与后续 `Close`/`OnClose` 语义冲突 | **未完全关闭（BLOCKING 残留）** | V2 `:174-175,178-188,191-193,357` vs `:129,158,163,165` |
| F-02 | `Provides` 声明与实际 `Provide` 不一致 | **关闭（设计契约层面）**；但生产模块声明缺失见 F-06 | V2 `:146,148,158,178-180,188,191,219-222,356` |
| F-03 | `%v` 破坏错误链、main 错误前缀变化 | **部分关闭（BLOCKING 残留）** | V2 `:191,275,292-294,357,360,361,371` vs `main.go:60-125,144,147,152,168,183,198` |
| F-04 | E2E/`main` 流程保真与测试不足 | **关闭（原 F-04 范围）**；附注：完整 E2E `runWith` happy path 仍靠拆分测试覆盖 | V2 `:241,246-288,360-362,370-371` vs `main.go:139-200` |

### F-01 详细核对：未完全关闭（BLOCKING 残留）

**已关闭部分（确认）**：
- `Init` 返回错误时不加入 `started`、模块自行清理部分副作用（V2 `:178`）；
- `Init` 成功但 `Provides` 校验失败时模块已在 `started` 中，会被清理（V2 `:179-180`）；
- 失败清理 `cleanup` 为唯一实现：幂等 `if a.cleaned`、逆序 Close `started`、逆序执行 `closers`（OnClose）、清空列表、`cleaned=true`、`errors.Join` 聚合（V2 `:184-189`）；
- `Start` 失败后状态 `Failed`，后续 `Close` 仅转 `Closed` 返回 `closeErr`，不重复 Close/OnClose（V2 `:191-193,165`）；
- `main` 在 `Start` 前/后 defer `app.Close`，LIFO 先于 `database.Close`（V2 `:195,280`）；
- T4 覆盖“模块 1 成功+注册 OnClose、模块 2 Init 失败→模块 1 Close 一次、模块 2 不 Close、OnClose 一次、再次 Close 不重复、错误链 `errors.Is(ErrModuleFailed)` 与模块哨兵、cleanup 错误 join”（V2 `:357`）。

**未关闭点（具体缺陷）**：
- V2 §4.3 步骤 2（`:174`）：`Validate()` 失败 → 直接 `StateFailed`，并写明“无模块启动，无清理需要，`cleaned=true`、`closeErr=nil`”；
- 步骤 3（`:175`）：拓扑失败（缺依赖/环/重复 Provides）→ 直接 `StateFailed`、`cleaned=true`；
- 但 `OnClose` 在状态表（`:163`）明确允许在 `new/starting/running` 注册，且 `cleanup`（`:188`）负责逆序执行 `closers`。若调用方在 `StateNew` 先 `app.OnClose(fn)` 再 `Start`，遇到 Validate 或拓扑失败时 `cleanup` 被跳过；随后 `Close` 在 `Failed` 状态仅把状态置为 `Closed` 并返回 `closeErr`，**`OnClose(fn)` 永远不会执行**。
- 这与“失败清理唯一实现，Start 失败与 Close 共用”（`:184`）及 F-01 的“Start 失败清理是否同时逆序 Close 已 Init 模块与 OnClose”要求不一致；T4（`:357`）只覆盖 `Init` 失败，T2（`:355`）只断言“模块 Init 未执行”，未测预注册 `OnClose` 在 Validate/拓扑失败的清理。

**影响**：`internal/core` 的 `OnClose` 契约在两类 `Start` 失败路径上泄漏资源；后续阶段依赖 `OnClose` 注册订阅/句柄时会产生确定性泄漏。
**建议**：Validate/拓扑失败分支也调用统一 `cleanup`（此时无 `started` 模块，但应执行已注册 `closers`），或在状态表中禁止 `StateNew/Starting` 注册 `OnClose` 并强制 `Start` 前不得有回调（当前 API 允许，建议前者）；T4 增补“StateNew 注册 OnClose → Validate 失败/环失败 → OnClose 恰好执行一次，后续 Close 不重复”。

### F-02 详细核对：关闭（但依赖 F-06 补齐生产模块声明）

**已关闭证据**：
- 新增专用哨兵 `ErrProvideMismatch`、`ErrUndeclaredProvide`（V2 `:146,148`）；
- `Init` 返回 nil 后**立即**校验 `m.Provides()` 全部存在于服务表，缺失返回 `ErrProvideMismatch: module %q declared %q but did not provide it` 并跳转失败清理（V2 `:179-180,222`）；模块在 `started` 中，确保被 Close；
- `Init` 内调用 `Provide` 未声明服务返回 `ErrUndeclaredProvide`（V2 `:158,222`）；
- `Init` 返回错误时模块自身不 Close、由模块自行清理部分副作用的约定明确（V2 `:178`）；
- T3 覆盖：重复 Provides `ErrDuplicateService`、Init 未提供声明服务 `ErrProvideMismatch` 且该模块 Close 被调用、Init 内未声明 Provide `ErrUndeclaredProvide`（V2 `:356`）。

**附注**：`ErrProvideMismatch` 经 `Start` 失败包装后同时满足 `errors.Is(err, ErrModuleFailed)` 与 `errors.Is(err, ErrProvideMismatch)`（多 `%w`，`:191`），T3 应同时断言两者（当前只提 `ErrProvideMismatch`，建议补齐，非阻断）。真正生产路径的 `serverModule.Provides` 未定义，见 **F-06**。

### F-03 详细核对：部分关闭（BLOCKING 残留）

**已关闭部分**：
- `Start` 改为 `fmt.Errorf("%w: %s: %w", ErrModuleFailed, m.Name(), err)`（V2 `:191`），原始错误保留，`errors.Is/As` 可追踪；
- `NewFromApp` 按路径保留原前缀：legacy `create server: %w`、E2E 装配 `assemble server: %w`、E2E 恢复 `e2e startup recovery: %w`、`AfterInit` 闭包内保留 `configure e2e init guard: %w`（V2 `:264-274,292,327`）；
- T4 覆盖 `errors.Is(ErrModuleFailed)` 与模块哨兵；T7 覆盖 `NewFromApp` 错误前缀 `create server:`/`assemble server:`/`e2e startup recovery:`（V2 `:357,360`）。

**未关闭/新发现（具体）**：
1. **最外层前缀仍变化**：经 `main` 实际路径 `runWith → App.Start → serverModule.Init → NewFromApp` 返回的错误为 `core: module init failed: server: create server: ...`（或 `...: assemble server: ...`）。原 `main.go:144/147/152/168` 的 `fatal err` 文本以 `assemble server:` / `e2e startup recovery:` / `create server:` / `configure e2e init guard:` 开头；V2 §5.1 `:292` 声称“保留原前缀”，§8.3 `:371` 声称“失败错误前缀……不变”，与实际包装层次不符。T7 只测 `NewFromApp` 直接返回值（其顶层确实是原前缀），**没有测试经 `App.Start`/`runWith` 后的最终错误**；T8 只测配置错误与监听前复验错误，未覆盖 Server 构造/恢复失败。
2. **`runWith` 错误包装归属写错且不完整**：
   - V2 `:249`（步骤 1）`LoadWithRaw` 已移入 `runWith`，但 `:288` 写“`run()` 内错误包装保持 `"load config: %w"` / `"server run: %w"` 等原样”。`run()` 不再执行配置加载，`load config: %w` 必须由 `runWith` 包装；若按字面让 `run()` 包装 `runWith` 的所有返回错误，会错误地把后续错误也标成 `load config:`；若不包装则丢失该前缀。T8 未断言 `runWith` 非法配置错误的 `load config:` 文本（当前 `main.go:60-62` 有该包装）。
   - 现 `main.go` 的以下包装在 V2 §5.1 步骤 1~6 未逐一列出：`invalid e2e config file: %w`（`main.go:71`）、`create directory %s: %w`（`:92`）、E2E 打开前 `resolve e2e db path: %w`（`:102`）、`load token secret: %w`（`:125`）。虽然 §1.1 `:31`/§5.1 `:246` 有“保留全部现有检查与错误前缀/逐步对齐”的总括，但具体映射缺失且 `:288` 已有错误归属，按字面实现有回归风险。
3. **T7/T4 覆盖评价**：T4 覆盖错误链 `errors.Is`（已满足）；T7 覆盖 `NewFromApp` 层前缀（部分满足）；缺 `runWith` 级 Server 失败错误断言（不满足“main 失败前缀不变”的验收可验证性）。

**建议**：明确“最终错误文本允许增加 `core: module init failed: server:` 外壳，但错误链/子串保留原前缀”，同步修正 §8.3 与 T7/T8 断言（对 `runWith` 的错误用 `errors.Is` 与 `strings.Contains` 验证）；或者由 `runWith`/`main` 针对 Server 模块错误恢复原有顶层前缀（若外部日志必须逐字兼容）。将 `load config: %w` 明确放回 `runWith` 的 `LoadWithRaw` 处，并在 §5.1 逐步列出上述所有包装文案。

### F-04 详细核对：关闭

**关闭证据**：
- §5.1 步骤 10（V2 `:284`）明确保留 `verifyE2EConfigUnchanged(configPath, e2eConfigSHA256)` 及错误 `e2e config replaced before listen: %w`，并位于监听（步骤 11 `serve`）之前，与现 `main.go:181-185` 顺序一致；
- `AfterInit` 闭包（V2 `:264-274`）完整搬移现 `main.go:156-169`：`ConfigureE2EReadyProbe` → `filepath.Abs`（`resolve e2e db path: %w`）→ `EvalSymlinks`（`canonicalize e2e db path: %w`）→ `dbSum` SHA-256 → `listenAddr` → `ConfigureE2EIdentityContext` → `ConfigureE2EInitGuard`（`configure e2e init guard: %w`），顺序与文案一致；`srv.App()` 后 `SetE2EShutdown`（V2 `:282-283`）与现 `main.go:172-179` 一致；
- `runWith` 抽取（V2 `:238-244,288`）使 `run()` 仅解析 `-config` 并注入真实 `serve`（`app.Run(...)`），便于测试（注：错误包装归属问题见 F-03 残留）；
- T8（V2 `:361`）覆盖 `runWith` 非 E2E 启动、非法配置在开 DB 前失败、替换 `verifyE2EConfigUnchanged` 后监听前复验错误且 `serve` 未调用；
- T7（V2 `:360`）明确 `AssembleOnly=true, InitState=OPEN` 无写入、`AfterInit` 失败返回错误且不注册 `"server"`、缺服务/重入/legacy/前缀用例；
- §8.2（V2 `:370`）与 T9（`:362`）将 `internal/server/e2e_*`、`internal/db/e2e_*` 既有 E2E 测试改为验收必跑且不得条件跳过；T9 命令包含 `./cmd/workbench` 与 `-count=1`；核对现有 E2E 测试无 `t.Skip` 条件跳过（`internal/server/e2e_*_test.go`、`internal/db/e2e_*_test.go` 仅普通断言）。

**附注（非阻断）**：T8 未覆盖 `runWith` 的 E2E 完整 happy path（OPEN/CLOSED 经 `runWith` 启动到 `serve` 被调用），当前由 T7（`NewFromApp` OPEN）+ T8（监听前复验错误）+ 既有 E2E 包测试组合覆盖；建议后续可考虑补一条 E2E `runWith` 成功路径，但非本轮阻断。

---

## 二、第 1 轮 N-01~N-07 处理复核

| 编号 | 第 1 轮问题 | V2 处理 | 结论 |
|---|---|---|---|
| N-01 | 拓扑“同层按注册顺序”与普通 Kahn 不一致 | V2 `:221-223` 改为 `(depth, 注册索引)` 并给例子；但示例/T3 期望与算法矛盾 | **未合理关闭 → 升级为 BLOCKING F-05** |
| N-02 | 状态机/并发边界不完整 | V2 `:152-167` 新增状态表与锁说明；但 `Validate`/拓扑失败跳过 cleanup（F-01）；`Start` 持 `stateMu` 期间外并发 `Close` 如何观察到 `Starting`、cleanup 调用 Close/OnClose 时是否释放 `mu` 未钉死 | 部分处理，细节列入 N-08（非阻断） |
| N-03 | `AddValidator`/`OnClose` 边界 | `AddValidator` 改为返回 `error`，新增 `ErrDuplicateValidator`，nil/空名报错（`:126,147,160,227`）；OnClose 清理后注册行为文档化（`:129,163`）；但“不执行、返回 no-op/实现不静默执行”措辞仍矛盾，且 validator nil/空名复用 `ErrInvalidService` | 基本解决，残余文档精度列为 N-09（非阻断） |
| N-04 | `NewFromApp`/`newWithDeps` 细节 | V2 `:324-330` 明确 `InitState` 限制、`AfterInit` 失败、重入 `Provide` 固定报错、`newWithDeps(deps appDeps) (*Server, error)` 及 legacy 错误文案；但 `serverModule` 声明缺失（F-06），且 `NewFromApp` 对 `Provide` 返回 `ErrUndeclaredProvide/ErrInvalidState` 的处理未写明 | 基本解决；关键缺口归入 F-06 |
| N-05 | `Server` 字段命名 | V2 `:32,331` 改为 `coreApp *core.App`，声明 legacy 为 nil | **已关闭** |
| N-06 | 测试精度/helper 可行性 | V2 `:354-365` 修正 T6（`Get` 关闭后可读）、T7 明确新建 helper、T8 纳入 `./cmd/workbench`、T9 统一 build tags/`CGO_ENABLED=1`、T4 增负向断言；但 T3 期望值错误（F-05），T5 并发 Close 断言与状态表有歧义，T9 `-race` 的 `-run` 依赖未定义的测试命名 | 基本解决；残余列为 N-10（非阻断） |
| N-07 | 上游 `Registry` 未体现/延期 | V2 `:44,87-100,337` 定义 `Registry` 接口由 `*App` 实现，`GetAs` 面向 `ServiceGetter`，后续可独立抽取；与 `DEL-102` §6.2 对齐 | **已关闭** |

---

## 三、新发现问题

### 汇总

| 编号 | 级别 | 主题 | 主要证据 |
|---|---|---|---|
| F-05 | **BLOCKING** | 拓扑排序算法与示例/T3 断言矛盾（`A,C,B,D` vs `(depth,注册序)` 应为 `A,C,D,B`） | `DESIGN_CORE_FOUNDATION.md:221-223,356` |
| F-06 | **BLOCKING** | 生产模块 `serverModule` 未定义 `Name/Provides/Requires/Close`，在新增 `Provide` 限制下 `Provide("server")` 将返回 `ErrUndeclaredProvide` | `DESIGN_CORE_FOUNDATION.md:158,178-180,259-278,328,360` |
| N-08 | NON-BLOCKING | `Start/Close/cleanup` 的锁释放与并发状态细节仍需钉死（`stateMu` 持有范围、`mu` 在回调期间释放、并发 Close 返回值） | `DESIGN_CORE_FOUNDATION.md:165-167,186-193,358` |
| N-09 | NON-BLOCKING | `AddValidator` 错误哨兵复用与 `OnClose` 文案自相矛盾 | `DESIGN_CORE_FOUNDATION.md:129,160,163,227` |
| N-10 | NON-BLOCKING | T5 并发 Close 断言、T9 `-race` 测试名正则、`verifyE2EConfigUnchanged` 全局变量测试隔离 | `DESIGN_CORE_FOUNDATION.md:241,358,362` |

### F-05 — 拓扑算法与示例/T3 断言矛盾（正确性/验收不可验证）

- **级别**：BLOCKING
- **证据**：
  - V2 §4.4 规则 3（`:221`）规定“计算每个模块深度……按 `(depth, 注册索引)` 升序排序”；规则 5（`:223`）给出示例：注册 `A(无依赖), C(无依赖), D(Requires C), B(Requires A)`，深度 `A=0,C=0,B=1,D=1`（注册索引 A=0,C=1,D=2,B=3）→ 按 `(depth, 注册索引)` 应为 `A, C, D, B`，但文中写“输出 `A, C, B, D`”；
  - T3（`:356`）同样断言注册 `A(无), C(无), D(Requires C), B(Requires A)` → `A,C,B,D`。
- **影响**：按规则 3 实现会得到 `A,C,D,B`，T3 必然失败；按 T3 实现则违背 `(depth, 注册索引)` 规范（实际更像是普通 FIFO Kahn 的依赖发现顺序）。该用例正是 N-01 要求“固定同层注册顺序语义”的用例，目前规范与测试互相矛盾，无法验收。
- **建议**：二选一并统一：若坚持“同层按注册顺序”，示例/T3 期望改为 `A,C,D,B`；若坚持 `A,C,B,D`，则算法描述应改为明确的 FIFO Kahn/其他顺序规则（并说明与注册序的关系）。补一条不含歧义的层内顺序测试，确保算法文字、示例与 T3 三者一致。

### F-06 — `serverModule` 契约缺失，触发新 `Provide` 限制（可实现性/生命周期）

- **级别**：BLOCKING
- **证据**：
  - V2 新增规则（`:158,222`）：`Provide` 在 `starting` 且当前处于某模块 `Init` 内时，仅允许该模块 `Provides` 声明的服务名，否则返回 `ErrUndeclaredProvide`；
  - V2 `:260` 仅写 `app.Register(serverModule{holder, cfg, database, cfg.Server.E2E.Enabled})`，全文没有给出 `serverModule` 的结构定义及 `Name()/Provides()/Requires()/Init()/Close()` 实现约定（也未说明 `Register` 返回值如何处理）；
  - `serverModule.Init` 内调用 `server.NewFromApp(app, opt)`（V2 `:275`），而 `NewFromApp` 成功构造后会执行 `app.Provide(ServiceServer, srv)`（V2 `:328`），此时正处于 `serverModule.Init` 的模块上下文：如果 `serverModule.Provides()` 未声明 `"server"`，该 `Provide` 将直接返回 `ErrUndeclaredProvide`，S1 主启动路径失败；同时 `NewFromApp` 契约（`:328`）只规定了已存在服务返回 `ErrDuplicateService`，未规定 `ErrUndeclaredProvide`/`ErrInvalidState` 的返回与清理。
  - T7（`:360`）直接构造 `App` 测试 `NewFromApp`，若 `App` 处于 `StateNew`（非模块 `Init` 内）则 `Provide("server")` 不受声明限制，**无法暴露** `serverModule.Provides` 缺失；只有 T8 `runWith` 会经过 `serverModule.Init`，但设计本身缺失该契约。
- **影响**：主启动路径按 V2 字面实现会失败（ErrUndeclaredProvide）或编译不完整（缺 `Close` 方法/字段定义）；`serverModule.Requires` 未声明也无法让拓扑层验证四个外部依赖；`Close` 是否为 no-op 未声明（S1 要求行为不变）。
- **建议**：在 §5.1 明确 `serverModule` 定义：字段与构造、`Name() = "server"`、`Provides() = []string{server.ServiceServer}`、`Requires() = []string{server.ServiceConfig, server.ServiceDB, server.ServiceTokenSecret, server.ServiceLogFile}`、`Init` 如现有伪代码并检查 `app.Register` 返回值、`Close(context.Context) error` 在 S1 明确为 no-op；`NewFromApp` 的 `app.Provide(ServiceServer, srv)` 必须检查并返回错误（含 `ErrUndeclaredProvide`/`ErrDuplicateService`），并说明失败后调用方清理策略；T7 增加“在 `StateStarting` + 模块 `Init` 上下文调用 `NewFromApp`/`Provide("server")` 成功”的测试，确保声明与上下文匹配。

### N-08 — `App` 锁释放与并发状态细节待钉死

- **级别**：NON-BLOCKING
- **证据**：V2 `:167` 称 `stateMu` 串行化 `Start/Close` 与状态迁移、`mu` 保护服务/模块等，但未明确：
  1. 若 `Start` 在整个模块 `Init` 期间持有 `stateMu`，并发 `Close` 会阻塞在锁上，无法满足状态表 `:165`“`starting` 返回 `ErrInvalidState`”；需明确 `Start` 在调用 `Init` 前释放 `stateMu`（仅借此标记状态/`curModule`），`Close` 获取 `stateMu` 后立即按状态拒绝；
  2. `cleanup` 逆序调用模块 `Close` / `OnClose` 时是否释放 `mu`；若持 `mu` 调用，模块内部调用 `Get/Has/MustGet` 会读锁死锁（`T6` 并发 `Get` 更明显）；应说明先快照再释放 `mu` 执行回调；
  3. 并发 `Close` 时第二调用者按状态表返回 `ErrInvalidState` 而非等待首调用结果（与 T5 `:358`“Close 重复调用 / 并发调用只执行一次”存在口径歧义，建议 T5 明确断言：一个成功/返回 closeErr，另一个返回 `ErrInvalidState`；顺序重调才返回同一 `closeErr`）。
- **建议**：在 §4.3/§4.2 补充上述锁顺序与释放点，并补一个模块 `Close`/`OnClose` 内调用 `Get` 不死锁的测试。

### N-09 — `AddValidator` 哨兵复用与 `OnClose` 文案

- **级别**：NON-BLOCKING
- **证据**：V2 `:160` 把 validator 空名/nil 归为 `ErrInvalidService`（语义为“服务名无效”，与服务注册错误混用，建议新增 `ErrInvalidValidator` 或在 §4.5 明确接受复用）；`:163` “清理之后注册：不执行、返回 no-op（文档注明：清理后禁止再注册；实现不静默执行）”自相矛盾——不执行本身即静默丢弃，建议改为明确返回 `ErrInvalidState` 或回调立即执行/明确记录日志，并统一表述。
- **建议**：独立错误哨兵（或明确理由），统一 `OnClose` 关闭后注册的契约与测试。

### N-10 — 测试名/全局变量测试隔离

- **级别**：NON-BLOCKING
- **证据**：V2 `:362` T9 的 `-race` 命令使用 `-run 'TestCore|TestApp|TestModule|TestNewFromApp|TestE2E'`，但 §7 未规定新增测试函数命名，若实现不按该前缀命名则并发用例不会被 `-race` 命中；V2 `:241` `verifyE2EConfigUnchanged` 为包级可变函数变量，T8 替换后须 `defer` 恢复且不可并行（防止污染其他测试）；T5 并发用例与 `StateClosing` 断言见 N-08。
- **建议**：在 §7 明确测试命名或改用包级 `-race` 全包运行；在 `run_test.go` 用 `t.Cleanup` 恢复 `verifyE2EConfigUnchanged` 并注明 `t.Parallel()` 禁用。

---

## 四、结论与实施授权建议

- **整体结论**：**FAIL**。
  - **已关闭**：F-02（Provides 契约与测试，设计层面）、F-04（main/E2E 流程保真与必跑测试）、N-05、N-07。
  - **未完全关闭/仍有阻断**：
    - **F-01 残留**：`Start` 在 Validate/拓扑失败路径跳过 `cleanup`，`StateNew` 预注册的 `OnClose` 永不执行（`DESIGN_CORE_FOUNDATION.md:174-175,184-192`）；
    - **F-03 残留**：经 `Start`/`runWith` 后最终错误最外层前缀变为 `core: module init failed: server: ...`，与 §8.3“失败错误前缀不变”矛盾；`runWith` 中 `load config: %w` 归属写错且遗漏若干现有错误文案（`:191,249,288,292,371`）；
    - **F-05（新）**：拓扑算法 `(depth, 注册索引)` 与示例/T3 的 `A,C,B,D` 断言矛盾（应为 `A,C,D,B` 或改算法/示例）（`:221-223,356`）；
    - **F-06（新）**：`serverModule` 未定义 `Name/Provides/Requires/Close`，在新增 `Provide` 声明限制下 `NewFromApp` 内 `Provide("server")` 需要 `Provides` 声明否则返回 `ErrUndeclaredProvide`（`:158,259-278,328,360`）。
- **是否可进入 S1 实施授权**：**否（当前不可进入）**。建议设计者修订为 V3，关闭上述 4 项阻断（并同步 N-08~N-10 的低风险澄清）后提交第 3 轮独立复审；复审通过且用户另行给出实施授权（`L2-PROD`/`L2-TEST`/`L2-TEST-EXEC`）后，方可实施。
- **声明**：本报告仅为第 2 轮独立设计审查结论，**不构成用户批准或实施授权**；本次未修改任何源码、测试、配置、既有文档或既有报告，仅创建本报告文件。`MANIFEST.md` V3 中 `DEL-107` 状态仍为 `NOT_CREATED`，由 Maintainer 后续按治理流程更新（本次不修改）。
