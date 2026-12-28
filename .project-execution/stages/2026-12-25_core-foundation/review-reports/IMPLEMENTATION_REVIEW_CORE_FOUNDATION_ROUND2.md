# Core 骨架（P0-S1）实施结果独立复审报告（第 2 轮，I-01 整改）

## 首屏摘要（面向人）

- **一句话结论**：第 1 轮实施审查的唯一阻断项 **I-01 已关闭**：`Close` 在 `StateFailed→StateClosed` 分支现在于状态迁移时关闭 `closeDone`，Start 失败后的重复/并发 `Close` 立即返回同一 `closeErr`、不重复执行模块 `Close`/`OnClose` 且不再阻塞；新增回归测试真实覆盖该场景，复跑 `internal/core` 单测与 `-race` 均 PASS。整体结论 **PASS（0 BLOCKING）**，第 1 轮非阻断项 I-02~I-06 保持记录，可提请用户验收（本审查不代表用户验收）。
- **当前状态**：`DEL-114` 第 2 轮实施复审完成；整改文件与实施/测试报告补充章节已读；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。
- **用户需要做什么**：可进入用户验收决策；第 1 轮非阻断项（I-02~I-06）按既定记录保留，可选在后续迭代收敛；commit/push/deploy 仍需另行授权。
- **关键要点**：
  1. **I-01 关闭证据**：`internal/core/app.go:304-309` 在 `StateFailed` 分支设置 `state=StateClosed` 后执行 `close(a.closeDone)`（持 `a.mu`），首次 `Close` 即释放等待者；后续/并发 `Close` 命中 `StateClosing/StateClosed`（`:297-303`）读取已关闭通道并立即返回 `closeErr`；正常 `StateNew/StateRunning` 分支（`:310-318`）仍只关闭一次，`Starting` 仍返回 `ErrInvalidState`（`:294-296`）；
  2. **回归测试**：`internal/core/module_test.go:124-141` 在 Start 失败（Init 返回错误）后并发启动两个 `Close` goroutine（2s 超时保护），随后再次 `Close`；断言两次并发均 no error 不阻塞、`m1Close`/`onClose` 各 1 次、状态 `StateClosed`；
  3. **复跑结果**：`CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/core -count=1` PASS（0.017s）；`CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/core -count=1` PASS（1.033s）；
  4. **路径覆盖**：Validate/拓扑/Init/Provides 失败均走同一 `fail → cleanup → StateFailed`（`app.go:242-251,253-283`），首次 `Close` 统一命中 `StateFailed` 分支关闭通道；cleanup 错误时 `closeErr` 仍被保存并返回；ctx 取消时 `cleanup` 回退 `context.Background()`（`:342-344`）后仍会关闭通道，无新阻塞路径；
  5. **前序非阻断项**：I-02（`Starting` 非 Init 的 `Provide` 与设计预提供差异）、I-03（T2/T4/T6/T7/T8/T10 断言/可复现证据缺口，仍可补强）、I-04（`server.go` 依赖图表述）、I-05（`slog` 初始化时序）、I-06（AfterInit 失败不回滚 Server）均保持 NON-BLOCKING；无新增阻断。
- **未决问题 / 风险**：非阻断项 I-02~I-06 仍在案；T10 启动烟测仍为报告自述（本次未启动真实服务复核）；建议用户验收时视需要补充记录。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-114` |
| Stage | `2026-12-25_core-foundation` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-25 |
| 文档类型 | `IMPLEMENTATION_REVIEW`（第 2 轮，I-01 整改复审） |
| 审查对象 | `DEL-113` I-01 整改（`DEL-111` 实施结果修订） |
| 前序审查 | `DEL-113`（第 1 轮实施审查，FAIL：I-01 + I-02~I-06） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer，未参与本阶段设计、实施、整改或测试报告编写；仅依据只读设计/治理文档、整改代码与测试及只读复跑结果独立复审；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户验收、批准或 commit/push 授权。 |
| 本轮结论 | **PASS**（0 BLOCKING；I-01 关闭；I-02~I-06 为既有 NON-BLOCKING） |

---

## 审查对象与命令记录

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| 设计 V4（参照） | `/data/workspace/workbench/.project-execution/stages/2026-12-25_core-foundation/design/DESIGN_CORE_FOUNDATION.md` | `DEL-104` V4（`DEL-109` PASS） |
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-25_core-foundation/MANIFEST.md` | V8（`DEL-114` 登记 NOT_CREATED） |
| 第 1 轮实施审查 | `.../review-reports/IMPLEMENTATION_REVIEW_CORE_FOUNDATION.md` | `DEL-113` V1 / VERIFIED |
| 实施报告 | `.../implementation-reports/IMPLEMENTATION_REPORT_CORE_FOUNDATION.md` | `DEL-111` V1 / SUBMITTED（含 §3 I-01 整改补充） |
| 测试报告 | `.../test-reports/TEST_REPORT_CORE_FOUNDATION.md` | `DEL-112` V1 / SUBMITTED（含 I-01 整改后复测） |
| 整改代码 | `internal/core/app.go`、`internal/core/module_test.go` | 当前工作区文件（只读核对） |
| 源码基线 | git `HEAD` = `b5d9029d0bb406104a9616633b7a8a0689e43ddd`；工作区未 commit/push | 只读核对 |

### 本次只读复跑记录（2026-12-25）

| # | 命令 | 结果 |
|---|---|---|
| 1 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/core -count=1` | **PASS**（`ok github.com/yiiewang/workbench/internal/core 0.017s`） |
| 2 | `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/core -count=1` | **PASS**（`ok github.com/yiiewang/workbench/internal/core 1.033s`） |

> 本次仅复跑用户要求的 `internal/core` 单测与 `-race`（未修改文件）；第 1 轮全量测试/构建/vet 已记录于 `DEL-113`，本轮整改仅涉及 `internal/core/app.go` 与 `internal/core/module_test.go`，未复跑 `internal/server`/`cmd/workbench` 全量（非必需；实施/测试报告补充章节称修复后复测 core PASS）。

---

## I-01 关闭核对

### 3.1 代码修复核对

- 第 1 轮缺陷：`Start` 失败 `fail`（`internal/core/app.go:242-251`）清理后置 `StateFailed`，`Close` 在 `StateFailed` 分支转 `StateClosed` 时未关闭 `closeDone`；随后 `Close` 命中 `StateClosing, StateClosed` 分支等待 `<-done` 永久阻塞。
- 当前实现（`internal/core/app.go:291-324`）：
  - `StateFailed`（`:304-309`）：
    ```text
    a.state = StateClosed
    err := a.closeErr
    close(a.closeDone)
    a.mu.Unlock()
    return err
    ```
    在持有 `a.mu` 的状态迁移中设置 `Closed` 并关闭通道，首次 `Close` 即唤醒所有等待者；
  - `StateClosing, StateClosed`（`:297-303`）：等待 `a.closeDone` 关闭后读取 `a.closeErr` 返回；因通道已关闭，后续/并发调用立即返回；
  - `StateNew, StateRunning`（`:310-318`）：仍为正常清理后关闭通道；`close(a.closeDone)` 仅在 `StateFailed` 分支（`:307`）与正常分支（`:317`）发生，且状态迁移互斥，保证最多关闭一次；
  - `StateStarting`（`:294-296`）仍返回 `ErrInvalidState`；
  - 并发安全性：`StateFailed` 分支的 `state=Closed` 与 `close` 在同一 `a.mu` 临界区完成；并发 `Close` 要么在锁前看到 `Failed`（同一路径，串行后第一个完成关闭）、要么在锁后看到 `Closed`（读取已关闭通道），不会重复关闭或阻塞。

### 3.2 其他失败/边界路径核对

| 路径 | 证据 | 结果 |
|---|---|---|
| `Validate` 失败 | `Start` 调用 `fail(err)`（`app.go:253-255`）→ `cleanup` → `StateFailed`（`fail` `:242-251`） | 同走 `StateFailed` 分支，首次/后续 Close 不阻塞 |
| 拓扑排序失败（缺依赖/环/重复 Provide） | `app.go:256-259` → `fail(err)` → `StateFailed` | 同上；`cleanup` 会执行 `StateNew` 注册的 OnClose |
| 模块 `Init` 失败 | `app.go:269-270` → `fail(&ModuleError{...})` | 同上；`ModuleError` 保原文/`errors.Is` 链不受影响 |
| `Provides` 缺失 | `app.go:275-281` → `fail(&ModuleError{ErrProvideMismatch})` | 同上；模块已加入 `started`，cleanup 会 Close 该模块 |
| cleanup 自身返回错误 | `cleanup` `errors.Join` 存入 `a.closeErr`（`:345-368`）；`fail` 返回 `errors.Join(err, closeErr)`（`:242-251`） | `StateFailed` 分支返回已记录 `closeErr`；不阻塞；重复 Close 返回同一 `closeErr` |
| `Close` 时 ctx 已取消/nil | `cleanup` `:342-344` 回退 `context.Background()`；单步 5s 超时（`:348,359`） | 清理仍执行，完成后关闭通道；不会因取消跳过 `close(closeDone)` |
| 正常 `StateNew/StateRunning` Close 并发 | `:310-318` 状态 `Closing` 单飞等待；完成后 `close(closeDone)` | 既有并发单飞测试 `app_test.go:123-170` 仍通过；无重复关闭（仅首调用进入分支） |
| `Starting` 时 Close | `:294-296` 返回 `ErrInvalidState` | 与设计 V4 `:165` 一致；不触碰通道 |

### 3.3 回归测试核对

- `internal/core/module_test.go:91-142`（`TestModuleInitFailureCleanupAndIdempotentClose`）：
  - 模块 1 Init 成功并注册 OnClose，模块 2 Init 返回 `boom`；`app.Start` 失败后状态 `StateFailed`；
  - `:124-135`：启动两个 goroutine 并发调用 `app.Close(context.Background())`，每个用 `select + time.After(2*time.Second)` 超时保护，断言无阻塞且返回 `nil`；
  - `:136-138`：断言 `m1Close == 1`、`onCloseCount == 1`（无重复关闭）、状态 `StateClosed`；
  - `:140-141`：已 Closed 后再次 `Close` 立即返回 `nil`。
- 复跑 `go test ./internal/core -count=1` 与 `-race` 均 PASS（见命令记录 #1/#2），测试真实可执行，直接覆盖 I-01 回归点；`module_test.go:6` 已导入 `time`，无外部服务依赖。
- 说明：新增测试聚焦 Init 失败路径；Validate/拓扑失败与 cleanup 错误复用同一 `fail → cleanup → StateFailed` 代码路径，静态核对共享 `StateClosed` 分支可覆盖；如需更完整证据，可后续追加对应断言（属 I-03 非阻断项，不影响本轮 I-01 关闭结论）。

---

## 第 1 轮非阻断项复核

| 编号 | 第 1 轮问题 | 本轮状态 | 说明 |
|---|---|---|---|
| I-02 | `Provide` 在 `Starting` 且非模块 `Init` 时返回 `ErrInvalidState`，与设计 V4 `:158`“测试预提供允许”不一致 | **仍为 NON-BLOCKING** | `app.go:124-135` 未变；`IMPLEMENTATION_REPORT:37` 已记录；S1 主路径在 New 预提供，无外部行为影响 |
| I-03 | 测试证据缺口（cleanup 错误 join、Start 失败后重复/并发 Close 之外的其他断言、T7 E2E 前缀、T8 DB 关闭、T10 烟测可复现记录等） | **部分改善，仍为 NON-BLOCKING** | 本次新增了 Start 失败后并发/重复 Close 回归（`module_test.go:124-141`）；其余 T2/T4/T7/T8/T10 的证据缺口未变（见第 1 轮报告）；不影响 I-01 关闭，建议后续补强 |
| I-04 | `server.go:21,37-38` 引入 `internal/core` import，与设计 V4 §3“仅 app.go 依赖”表述不一致；`App` 用单一 `mu` 而非设计 `stateMu` | **仍为 NON-BLOCKING** | 本轮未改动这些文件；无循环依赖，测试/`-race` 通过；属文档/结构表述项 |
| I-05 | `runWith` 中 `slog.SetDefault` 位于 flag 解析后（原 `main.go:54` 在 flag 解析前） | **仍为 NON-BLOCKING** | 极小时序差异；flag 错误不依赖 slog，无外部可观察影响 |
| I-06 | `NewFromApp` `AfterInit` 失败时不回收已创建的 `Server`/可能启动的后台 | **仍为 NON-BLOCKING** | 设计/实施报告已声明调用方契约；S1 测试使用 OPEN/schedule disabled，保持既有行为 |

- **新增问题**：未发现新的阻断问题；本轮整改仅改动 `internal/core/app.go` 的 `StateFailed` 分支关闭 `closeDone` 与 `internal/core/module_test.go` 回归断言，未扩大范围，未修改 `internal/server`、`cmd/workbench`、设计/其它文件（工作区无新增非授权改动；本次审查仅新增本报告）。

---

## 结论与验收建议

- **整体结论**：**PASS**（0 BLOCKING）。
  - **I-01 已关闭**：`StateFailed→StateClosed` 时在 `a.mu` 保护下关闭 `closeDone`（`internal/core/app.go:304-309`），Start 失败后首次/并发/已 Closed 后的 `Close` 均立即返回 `closeErr` 且不重复调用模块 `Close`/`OnClose`；Validate/拓扑/Init/Provides/cleanup 错误与 ctx 取消路径均经共享状态迁移覆盖；新增回归测试 `internal/core/module_test.go:124-141` 真实覆盖该场景，`go test` 与 `-race` 复跑 PASS。
  - **非阻断项**：I-02~I-06 仍记录在案，保持 NON-BLOCKING；I-03 部分改善，其余测试证据缺口建议后续补强；无新增阻断。
- **验收建议**：**建议提请用户验收**；本报告为独立实施复审结论，**不代表用户验收、批准或 commit/push 授权**。可选：在实施文档中同步记录 I-03 残余测试补强计划；T10 烟测如用户验收需要可要求执行者补充可复现命令/日志记录。
- **声明**：本次仅静态审查 + 只读复跑 `internal/core` 单测与 `-race`，未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件；`MANIFEST.md` V8 中 `DEL-114` 状态仍为 `NOT_CREATED`，由 Maintainer 后续按治理流程更新（本次不修改）。
