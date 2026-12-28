# Core 骨架（P0-S1）实施结果独立审查报告

## 首屏摘要（面向人）

- **一句话结论**：实施整体遵循 `DEL-104` V4 设计，`internal/core`、`internal/server/app.go`、`cmd/workbench/run.go` 与既有启动流程基本等价，测试/构建/`-race`/`go vet` 复跑通过；但发现 **1 个 BLOCKING 生命周期/并发缺陷（I-01）**：`Start` 失败清理后进入 `StateFailed`，首次 `Close` 转入 `StateClosed` 时未关闭 `closeDone`，**再次或并发调用 `Close` 会永久阻塞**；另有若干 NON-BLOCKING 测试证据/偏差/文档项。整体结论 **FAIL**，需修复 I-01 并补回归测试后再提请用户验收。
- **当前状态**：`DEL-113` 独立实施审查完成（仅静态审查与只读复跑测试）；实施/测试报告已读；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。
- **用户需要做什么**：等待实施者修复 I-01（`core.App.Close` 在 `StateFailed→StateClosed` 路径关闭单飞通道/避免等待未关闭通道），补齐 `Start` 失败后重复/并发 `Close` 与 cleanup 错误 join 的回归测试，重新跑全量测试/`-race` 后复审，再进行用户验收。
- **关键要点**：
  1. **I-01（BLOCKING）**：`internal/core/app.go:242-251` 的 `fail` 调用 `cleanup` 后置 `StateFailed`；`internal/core/app.go:304-307` 的 `Close` 在 `StateFailed` 分支把状态置 `StateClosed` 并直接返回 `closeErr`，但 `closeDone` 仅在正常 `StateNew/StateRunning` 分支（`:315`）关闭；随后任何 `Close` 命中 `:297-303` 的 `StateClosing/StateClosed` 分支执行 `<-done` 将永久阻塞（顺序第二次调用及并发调用均复现）。现有测试只调用一次 `Close`（`internal/core/module_test.go:124-128`、`app_test.go:234-236`），未覆盖；
  2. **设计/实现主路径核对通过**：`ModuleError` 保留原错误文本与 `errors.Is/ErrModuleFailed`/原哨兵链；启动失败均走 `cleanup`（逆序 Close → 逆序 OnClose）；`Provides`/`ErrUndeclaredProvide`/`ErrProvideMismatch`、`(depth, 注册索引)` 排序、`AddValidator/Validate` 缓存/失效均与 V4 一致；`NewFromApp` 的路径/错误前缀与 `newWithDeps` 保持既有 `New`/`NewAssembleOnly` 行为；
  3. **`runWith` 与 `main.go` 对齐**：E2E 文件校验/SHA、`OpenE2EVerified`（abs path/字段）、目录/secret/告警、`AfterInit` 三项 `Configure*` 及错误前缀、`srv.App()`/`SetE2EShutdown`、监听前 `verifyE2EConfigUnchanged`、日志、`serve` 错误 `"server run: %w"`、`run()` 不包装、`defer database.Close` 后注册 `defer app.Close`（LIFO）、退出码均保持；`serverModule` `Name/Provides/Requires/Close` 完整；
  4. **范围**：`git status` 仅见授权范围内源码/测试/CHANGELOG/治理文档改动，无 DB 迁移、HTTP 路由、前端、`go.mod/go.sum` 修改；`server.go` 因 `coreApp *core.App` 字段引入 `internal/core` import（与设计依赖图“仅 app.go 依赖”表述不一致，但无循环，属文档/架构说明项）；
  5. **复跑证据**：全量命令、`-race` 命令、`go build`、`go vet` 全部 PASS（命令输出见下）；T10 启动烟测为报告自述，本次未独立启动二进制复核；测试存在若干设计 T1~T10 未完全兑现的断言缺口（见 I-03）。
- **未决问题 / 风险**：I-01 需修复；`Provide` 在 `Starting` 且非模块 `Init` 的行为偏离 V4 设计（实现返回 `ErrInvalidState`，实施报告已注明）；部分测试断言未覆盖设计条目（cleanup 错误 join、E2E 装配/恢复前缀、Validate 失败时模块 Init 未执行等）。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-113` |
| Stage | `2026-12-25_core-foundation` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-25 |
| 文档类型 | `IMPLEMENTATION_REVIEW` |
| 审查对象 | `DEL-111` 实施结果（`DEL-104` V4 实现） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer，未参与本阶段设计、实施或测试报告编写；仅依据只读设计/治理文档、源码与工作区改动独立审查，并只读复跑测试/构建/vet；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户验收/批准。 |
| 本轮结论 | **FAIL**（1 项 BLOCKING：I-01；另有 NON-BLOCKING 项 I-02~I-06） |

---

## 审查对象与证据

| 类别 | 路径/提交 | 说明 |
|---|---|---|
| 设计 V4（参照） | `/data/workspace/workbench/.project-execution/stages/2026-12-25_core-foundation/design/DESIGN_CORE_FOUNDATION.md` | `DEL-104` V4（`DEL-109` PASS） |
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-25_core-foundation/MANIFEST.md` | V7（`DEL-113` 登记 NOT_CREATED） |
| 授权记录 | `.../decisions/DECISION_RECORD_CORE_FOUNDATION_IMPL_AUTH.md` | `DEL-110` / `DEC-20261225-004`（不含 commit/push/deploy） |
| 实施报告 | `.../implementation-reports/IMPLEMENTATION_REPORT_CORE_FOUNDATION.md` | `DEL-111` V1 / SUBMITTED |
| 测试报告 | `.../test-reports/TEST_REPORT_CORE_FOUNDATION.md` | `DEL-112` V1 / SUBMITTED |
| 源码基线 | git `HEAD` = `b5d9029d0bb406104a9616633b7a8a0689e43ddd`；工作区改动见下文 | 只读核对 |
| 新增/修改文件 | `internal/core/{app.go,module.go,config.go,app_test.go,module_test.go,config_test.go}`、`internal/server/{app.go,app_test.go,server.go}`、`cmd/workbench/{main.go,run.go,run_test.go}`、`CHANGELOG.md`、治理文档 | `git status --short` 见“范围核对” |

---

## 方法与限制

1. **静态对照**：逐项核对 `DEL-104` V4 的 §1/§4/§5/§6/§7/§8 与实现文件；重点检查状态机/并发/清理、错误链与文案、`runWith` 与原 `main.go` 的逐步等价性。
2. **只读复跑**：执行用户指定全量测试、`-race`、`go build`、`go vet`（命令与结果见下）；未运行 T10 真实端口启动烟测（报告自述，启动服务非必须）。
3. **限制**：本次仅做静态代码/测试审查与只读命令复跑；未修改任何文件；不验证外部 E2E Harness、不替代用户验收；`DEL-113` 在 Manifest 中的状态更新由 Maintainer 后续处理。

---

## 设计与实现对照

### 1. `internal/core`

| 设计 V4 要求 | 实现证据 | 核对结果 |
|---|---|---|
| 状态机 `new→starting→running→closing→closed`、启动失败 `failed`；`Starting` 中 `Close` 返回 `ErrInvalidState`；`Closed` 后 `Get` 可读 | `app.go:15-22,82-108,232-288,291-322`；`TestAppCloseDuringStartingReturnsInvalidState`、`TestAppStateAndProvideAfterStart`（`app_test.go:172-197,45-77`） | 基本符合；但 `StateFailed→StateClosed` 后 `Close` 死锁（I-01） |
| `Close` 幂等、并发单飞等待返回同一 `closeErr` | `app.go:297-303,308-316`；`TestAppCloseErrorsAndConcurrentSingleFlight`（`app_test.go:123-170`） | 正常 `New/Running` 路径通过；**`Failed→Closed` 路径未关闭 `closeDone`，后续/并发 `Close` 阻塞（I-01）** |
| `Provide` 仅 `New`/`Starting`；`Starting` 在模块 `Init` 内仅允许该模块 `Provides` 服务，未声明 `ErrUndeclaredProvide`；`Running/Closing/Closed/Failed` 返回 `ErrInvalidState` | `app.go:116-141`；`TestProvidesMismatchAndUndeclaredProvide`（`module_test.go:131-165`） | 基本符合；**偏离点 I-02**：`Starting` 且 `curModule==nil`（`Init` 外）返回 `ErrInvalidState`，而 V4 `:158` 写“测试预提供”允许（实施报告 `:37` 已注明） |
| `cleanup` 幂等、顺序“模块逆序 Close → OnClose 逆序”、5s 单步超时、错误聚合 | `app.go:324-368`（快照后释放 `mu`，逆序执行，`errors.Join(errs...)`） | 符合；`TestAppCloseOrderIdempotentAndCancel` 验证顺序（`app_test.go:79-121`） |
| `Start` 失败（Validate/拓扑/Init/Provides/未声明 Provide）均走 `cleanup`；模块 Init 失败自身不 Close | `app.go:242-283`；`TestAppStartValidateFailureRunsOnClose`（`app_test.go:218-237`）、`TestModuleInitFailureCleanupAndIdempotentClose`（`module_test.go:90-129`）、`TestSortModulesErrors`/`TestProvidesMismatch...` | `Init`/Provides/Validate/拓扑路径均覆盖；**Validate/拓扑失败 cleanup 后同样遗留 I-01 死锁**（首次 Close 后无法再次/并发关闭） |
| `ModuleError` 保留原 `Error()`、`Unwrap`、`Is(ErrModuleFailed)`；错误链 `errors.Is` 原哨兵 | `module.go:45-60`；`app.go:269-281`；`module_test.go:113-117,141-146` | 符合；`Error()` 原文、`errors.Is(ErrModuleFailed)`/`boom` 均验证 |
| 分层排序 `(depth, 注册索引)`；缺依赖/环/重复提供/重复模块名/空名校验 | `module.go:62-157`；`module_test.go:12-88`（`A,C,D,B` 断言） | 符合；排序算法与测试一致 |
| `AddValidator/Validate`：仅 `StateNew`、name 非空唯一、fn 非 nil、按注册顺序、成功/失败缓存、新增置脏 | `config.go:8-71`；`config_test.go:12-65` | 符合；失败缓存/重名/nil/空名/Running 后注册均覆盖 |
| `OnClose` 逆序执行、注销后不执行、清理后注册不执行 | `app.go:166-190,352-362`；`app_test.go:199-216` | 符合 |
| `Registry`/`GetAs`/`Get`/`Has`/`MustGet` | `app.go:40-66,143-164`；`app_test.go:15-43` | 符合 |

**`internal/core` 主要问题**：I-01（`Close` 在 `StateFailed→StateClosed` 后死锁）与 I-02（`Starting` 非 Init 预提供行为偏离设计）详见发现清单。

### 2. `internal/server` 接入

| 设计 V4 要求 | 实现证据 | 核对结果 |
|---|---|---|
| `NewFromApp` 从 App 解析 `config/db/tokenSecret/logFile`，缺失报错 | `server/app.go:15-61,90-95`；`server/app_test.go:45-68` | 符合；`missing core service "db"` 等测试通过 |
| `AssembleOnly=false` 走 legacy（等价 `New`）→ `"create server: %w"`；`AssembleOnly=true` 校验 `InitState` 为 OPEN/CLOSED，装配 `"assemble server:"`、恢复 `"e2e startup recovery:"` | `server/app.go:96-134`；`server/app_test.go:87-159` | 代码路径符合（`newWithDeps` 错误包裹 `create/assemble server`，`RunStartupRecovery` 错误包裹对应前缀）；**测试仅覆盖 legacy 前缀与 E2E OPEN 成功，未覆盖 E2E 装配/恢复错误前缀（I-03）** |
| `AfterInit` 在恢复成功后、`Provide("server")` 前执行；AfterInit 失败不注册 `"server"` | `server/app.go:104-113,125-134`；`server/app_test.go:70-85` | 符合；`AfterInit` 失败测试通过 |
| `Provide("server")` 在模块 `Init` 中需 `serverModule` 声明，重复固定 `ErrDuplicateService` | `server/app.go:110-113,131-134`；`core/app.go:126-137`；`cmd/workbench/run.go:39-49`；`server/app_test.go:62-68` | 符合；`serverModule.Provides` 含 `"server"`，重复测试通过 |
| `newWithDeps` 抽取保持 `New`/`NewAssembleOnly` 行为与错误文案 | `server/server.go:74-90`；`server/app.go:63-88` | 符合；`New`/`NewAssembleOnly` 签名不变、原有 server 全量测试通过；`coreApp` legacy 为 nil 已注释（`server.go:37-38`） |
| `Server.coreApp` 字段（legacy nil） | `server/server.go:37-38`；`server/app_test.go:53-60` | 符合（注：`server.go` 新增 `internal/core` import，依赖图表述见 I-04） |

### 3. `cmd/workbench` 启动装配

| 设计 V4 / 现 `main.go` 要求 | 实现证据（`cmd/workbench/run.go`） | 核对结果 |
|---|---|---|
| 默认 JSON slog、`LoadWithRaw` + `"load config: %w"` | `run.go:86-94`；`main.go:19-26` | 符合（`run()` 先解析 flag 后进入 `runWith`，极小的日志初始化顺序差异，无外部可观察影响；见 I-05） |
| `E2E.Validate` 注册 validator + `app.Validate()` 在目录/DB 前失败，`"invalid e2e config: %w"` | `run.go:96-107`；`run_test.go:77-105` | 符合；测试验证 DB 未创建、`serve` 未调用 |
| E2E 文件校验/SHA-256（原始字节）、`"invalid e2e config file: %w"` | `run.go:109-117` | 符合 |
| logger 重建、路径解析、目录创建（`"create directory %s: %w"`）、E2E 不建 DB 目录 | `run.go:119-136` | 与现 `main.go:77-94` 一致 |
| E2E 打开前 `filepath.Abs(dbPath)`（`resolve e2e db path`）、`db.OpenE2EVerified(E2EOpenOptions{...})`（`open e2e database`）、非 E2E `db.Open`（`open database`） | `run.go:138-161` | 与现 `main.go:96-120` 一致 |
| `defer database.Close()`；`LoadOrCreateSecret`（`load token secret`）；首次告警；logFile | `run.go:162-179` | 与现 `main.go:120-137` 一致 |
| Provider 四个服务；`serverModule` `Name="server"`、`Provides=["server"]`、`Requires=[config,db,tokenSecret,logFile]`、`Close=nil` | `run.go:181-205,30-52` | 符合 |
| `serverModule.Init`：`NewFromApp` 封装，E2E `AfterInit` 完整复刻 `ConfigureE2EReadyProbe`/`Abs`（`resolve`）/`EvalSymlinks`（`canonicalize`）/`dbSum`/`listenAddr`/`ConfigureE2EIdentityContext`/`ConfigureE2EInitGuard`（`configure e2e init guard`） | `run.go:54-82`；对照现 `main.go:155-170` | 逐项一致 |
| `app.Start` 成功后的 defer `app.Close` 在 `database.Close` 之后注册（LIFO app 先于 DB）；失败路径 Start 内部 cleanup | `run.go:206-215`（`database.Close` 在 `:162`） | 符合；但 `Close` 死锁见 I-01（`runWith` 成功路径只调用一次 Close，不直接触发，但核心 API 缺陷存在） |
| `srv.App()` → `SetE2EShutdown` → 监听前 `verifyE2EConfigUnchanged`（`e2e config replaced before listen`）→ 启动日志 → `serve` | `run.go:216-241`；`run_test.go:128-189` | 顺序、字段、错误文案一致；测试验证注入复验在 `serve` 前 |
| `serve` 错误 `"server run: %w"`；`run()` 不做包装；`main()` `slog.Error("fatal",...)` + `os.Exit(1)` | `run.go:238-240`；`main.go:11-26`；`run_test.go:107-114` | 符合 |
| T10 启动烟测（`/` 200、`/api/userinfo` 401、`server started`） | `TEST_REPORT_CORE_FOUNDATION.md:23` 自述；本次未独立启动二进制复核 | 无法独立确认，见 I-03（NON-BLOCKING 证据项） |

---

## 测试证据与命令记录

### 本次只读复跑结果（2026-12-25，工作区未修改）

| # | 命令 | 结果 |
|---|---|---|
| 1 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/core ./internal/server/ ./internal/config/... ./internal/db/... ./internal/pipeline/... ./cmd/workbench -count=1` | **PASS**（core 0.015s、server 25.631s、config 0.013s、db 5.088s、pipeline 1.217s、cmd/workbench 0.200s） |
| 2 | `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/core ./internal/server -run 'TestApp|TestModule|TestSort|TestProvides|TestValidate|TestNewFromApp|TestE2E|TestRegister' -count=1` | **PASS**（core 1.037s、server 4.291s） |
| 3 | `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...` | **PASS**（`BUILD_OK`） |
| 4 | `CGO_ENABLED=1 go vet -tags sqlite_fts5 ./...` | **PASS**（`VET_OK`） |
| 5 | 临时二进制启动烟测 | 未复跑（报告自述 `/` 200、`/api/userinfo` 401；需独立执行才能确认） |

### T1~T10 覆盖核对

- **T1**：`app_test.go:15-43,45-77` 覆盖 Provide/Get/GetAs/MustGet、空名/重复、Running 后 Provide、Closed 后 Get；**未覆盖 `Starting` 非 Init 预提供**（实现也偏离，I-02）。
- **T2**：`config_test.go:12-65` 覆盖顺序/缓存/失效/失败缓存/重名/nil/空名/Running 后 Add；**未直接验证“Validate 失败阻止 Start 且模块 Init 未执行”**（`TestAppStartValidateFailureRunsOnClose` 未注册模块，I-03）。
- **T3**：`module_test.go:12-183` 覆盖 `A,C,D,B`、缺依赖/环/重复模块/重复 Provides、Provides 缺失/未声明 Provide、清理；较好。
- **T4**：`module_test.go:90-129` 覆盖 Init 失败 → 模块 1 Close 一次/模块 2 不 Close/OnClose 一次/状态 failed/一次 Close；**未覆盖 cleanup 自身返回错误与原错误 join**、**未覆盖 Start 失败后第二次/并发 Close**（后者遗漏直接掩盖 I-01，I-03）。
- **T5**：`app_test.go:79-121,123-170,172-197,199-216` 覆盖逆序、重复/并发 Close 单飞（正常路径）、错误 join、注销、StateNew Close、Starting Close；**未覆盖 Failed→Closed 后的重复/并发 Close（I-01）**。
- **T6**：`app_test.go:45-77`、`module_test.go` 覆盖 Start 两次、Running 后 Register、Validate 缓存、Running 后 Provide；**未覆盖 `Starting` 非 Init Provide 与 `Provide` 在 Init 内并发 Get**（实现报告/T6 声明未完整落地，I-03）。
- **T7**：`internal/server/app_test.go:45-159` 覆盖缺服务、成功注册、`coreApp`、重入、AfterInit 失败、非法 InitState、legacy 前缀、OPEN 无 scheduler/无用户；**未覆盖 E2E 装配/恢复错误前缀 `assemble server:`/`e2e startup recovery:`**（I-03）。
- **T8**：`cmd/workbench/run_test.go` 覆盖非 E2E、非法 E2E 配置先失败、`serve` 错误 `server run:`、`load config:`、E2E 监听前复验注入（并断言路径/SHA 长度/serve 未调用）；**非 E2E 用例只 `os.Stat` DB 文件，未验证 DB 已关闭**（文案声明“DB 文件创建且已关闭”，I-03）。
- **T9**：本次已复跑命令 #1~#4 全部 PASS；命令包含 `./cmd/workbench` 与 `-count=1`，E2E 既有测试在 `./internal/server` 全量中无 skip（源码核对 `internal/server/e2e_*_test.go`、`internal/db/e2e_*_test.go` 无 `t.Skip`）。
- **T10**：报告自述临时二进制启动烟测通过；本次未独立启动复核，报告未附命令输出/配置/日志片段；属于自述证据，建议在验收时由执行者补充可复现记录（I-03，非阻断代码问题）。

### 测试质量/真实性

- 新增测试均为本地临时目录/临时 SQLite 与 fake `serve`，未发现访问真实外部服务或绑定固定端口的测试行为；`run_test.go` 的 `verifyE2EConfigUnchanged` 注入有 `t.Cleanup` 恢复（`run_test.go:168-176`），无并行污染；测试真实执行并通过。
- 但上述 T2/T4/T6/T7/T8/T10 断言缺口使“T1~T10 全部兑现”的测试报告结论不能完全成立；建议补齐（详见 I-03）。

---

## 范围核对

- `git status --short`（审查时）：
  - 修改：`.project-execution/project-management/STAGES.md`、`.project-execution/stages/2026-12-25_core-foundation/MANIFEST.md`、`CHANGELOG.md`、`cmd/workbench/main.go`、`internal/server/server.go`；
  - 新增：`.project-execution/stages/2026-12-25_core-foundation/{decisions/DECISION_RECORD_CORE_FOUNDATION_IMPL_AUTH.md,implementation-reports/,test-reports/}`、`cmd/workbench/run.go`、`cmd/workbench/run_test.go`、`internal/core/`（6 个文件）、`internal/server/app.go`、`internal/server/app_test.go`。
- 与用户审查要求列出的实际变更一致（治理文档未改动源码语义）；**未发现 DB 迁移、HTTP 路由、前端、`go.mod`/`go.sum` 或其它 `internal/*` 包改动**；未发现修改既有测试（`cmd/workbench/main_test.go` 保留 `listenAddr`/`serverLogURL` 测试，未修改；现有 server 测试未改且全部通过）。
- 依赖/架构：`internal/core` 仅标准库（测试用 testify，既有依赖），`internal/server/app.go` 与 `server.go` 引入 `internal/core`；设计 V4 §3 `:63` 写“internal/core（仅 app.go 依赖）”，实际 `server.go:21,37-38` 因 `coreApp *core.App` 字段也必须 import core，属文档/依赖图表述偏差（无循环，见 I-04）。
- 未见 commit/push/deploy 操作（工作区有未提交改动，符合授权范围“不含 commit/push/部署”）。

---

## 发现清单

| 编号 | 级别 | 主题 | 证据 |
|---|---|---|---|
| I-01 | **BLOCKING** | `Start` 失败清理后 `Close` 单飞通道未关闭：首次 `Close` 转 `Closed` 后，再次/并发 `Close` 永久阻塞 | `internal/core/app.go:96,106,242-251,291-322`（尤其 `:297-303,304-307,315`）；测试仅单次 Close `module_test.go:124-128`、`app_test.go:234-236` |
| I-02 | NON-BLOCKING | `Provide` 在 `Starting` 且非模块 `Init` 时实现返回 `ErrInvalidState`，与设计 V4 `:158`“测试预提供允许”不一致 | `internal/core/app.go:124-135`；`IMPLEMENTATION_REPORT_CORE_FOUNDATION.md:37`；`DESIGN_CORE_FOUNDATION.md:158` |
| I-03 | NON-BLOCKING | 测试证据缺口：cleanup 错误 join、Start 失败后重复/并发 Close、E2E 装配/恢复前缀、Validate 失败时模块 Init 未执行、Provided Starting 预提供、T8 DB 关闭断言、T10 烟测可复现记录 | `internal/core/module_test.go:90-129,131-165`；`internal/server/app_test.go:87-159`；`cmd/workbench/run_test.go:43-75,128-189`；`TEST_REPORT_CORE_FOUNDATION.md:19-30` |
| I-04 | NON-BLOCKING | `server.go` 新增 `internal/core` import，与设计 V4 §3“仅 app.go 依赖”表述不一致（字段类型必要，无循环）；`App` 采用单一 `mu` 而非设计 `stateMu`（行为/race 通过） | `internal/server/server.go:21,37-38`；`DESIGN_CORE_FOUNDATION.md:63`；`internal/core/app.go:82-98,167` |
| I-05 | NON-BLOCKING | `runWith` 中 `slog.SetDefault` 在 `run()` 解析 flag 之后（原 `main.go:54` 在 flag.Parse 前）；T10 启动日志初始化时序理论差异，实际 flag 错误不依赖 slog | `cmd/workbench/main.go:11-26`；`cmd/workbench/run.go:86-94`；原基线 `main.go` diff |
| I-06 | NON-BLOCKING | `NewFromApp` `AfterInit` 失败时已创建 `Server`/可能启动的后台（如 CLOSED/legacy scheduler）不回收关闭；按设计属调用方契约、测试使用 OPEN/schedule disabled；建议文档明示或后续阶段处理 | `internal/server/app.go:96-134`；`IMPLEMENTATION_REPORT_CORE_FOUNDATION.md:38` |

### I-01（BLOCKING）详细说明

- **位置与机制**：
  - `NewApp()` 初始化 `closeDone: make(chan struct{})`（`internal/core/app.go:101-108`）；
  - `Start` 的失败处理闭包 `fail`（`:242-251`）执行 `a.cleanup(ctx)` 后将 `a.state = StateFailed`，**不关闭 `closeDone`**；
  - `Close`（`:291-322`）：
    - `StateFailed` 分支（`:304-307`）：`a.state = StateClosed; a.mu.Unlock(); return a.closeErr` —— 不关闭 `closeDone`；
    - `StateClosing, StateClosed` 分支（`:297-303`）：取得 `done := a.closeDone`，`a.mu.Unlock(); <-done` —— 在 `closeDone` 未关闭时永久等待；
    - 只有 `StateNew, StateRunning` 正常分支（`:308-316`）在 `cleanup` 后 `close(a.closeDone)`。
  - 全仓库 `close(a.closeDone)` 仅出现在 `app.go:315`（已 grep 确认）。
- **复现推演**：
  1. `app := NewApp()`；注册模块，其 `Init` 返回错误（或解析/Validate/拓扑失败）；
  2. `app.Start(ctx)` → `fail` 清理 → `StateFailed`（`closeDone` 保持打开）；
  3. 第一次 `app.Close(ctx)` → 命中 `StateFailed` → 置 `StateClosed` 返回 `closeErr`；
  4. 第二次 `app.Close(ctx)`（或任意后续/并发调用）→ 命中 `StateClosed` → 阻塞在 `<-a.closeDone` 永不返回；若两个 goroutine 并发在失败后调用 `Close`，后到者同样在 `StateClosed` 分支永久阻塞。
- **违反契约**：设计 V4 §4.2 `:165` 与 §4.3 `:204` 明确 `Close` 幂等、`closed` 返回 `closeErr`；T4（设计 `:376`）要求 Start 失败后再次 `Close` 不重复执行并返回同一 `closeErr`；实现测试 `TestModuleInitFailureCleanupAndIdempotentClose`（`internal/core/module_test.go:124-128`）只调用一次 `Close`，未覆盖第二次；`TestAppStartValidateFailureRunsOnClose`（`app_test.go:234-236`）同样只调用一次。
- **影响**：导出 `core.App` 生命周期 API 在失败路径不可重入，任何 defer/并发关闭场景（例如接入优雅关闭、后续模块注册 OnClose、测试清理）会永久挂起 goroutine；属具体生命周期/并发正确性缺陷。
- **建议**：在 `StateFailed` 分支转入 `StateClosed` 时同步关闭 `closeDone`（确保仅关闭一次，例如用 `sync.Once` 或在状态迁移下唯一执行 `close(a.closeDone)`），或在 `StateClosed` 分支先检查清理完成/通道已关闭后直接返回 `closeErr`，避免等待永不关闭的通道；增加回归测试：
  1. `Start` 失败后连续两次 `Close` 返回同一 `closeErr`（含 nil 与 cleanup 错误两种情况）且不阻塞；
  2. `Start` 失败后多 goroutine 并发 `Close` 均返回同一结果且只执行一次 cleanup；
  3. 补测 Start 失败 + 模块 `Close`/`OnClose` 返回错误时 `errors.Join` 保留模块原错误与 cleanup 错误。

---

## 结论与验收建议

- **整体结论**：**FAIL**（1 项 BLOCKING：I-01；I-02~I-06 为 NON-BLOCKING）。
  - **实现与设计一致性**：`internal/core` 主路径（状态机、Provide、排序、Provides 校验、ModuleError 错误链、validator 缓存、OnClose 顺序与清理）、`internal/server/app.go`（`NewFromApp`/`fromAppOptions`/`newWithDeps`/错误前缀/AfterInit 顺序）、`cmd/workbench/{main.go,run.go}`（`runWith` 全流程、E2E 复验、`serverModule` 声明、错误文案、defer、退出码）大部分符合 V4，范围控制良好，现有测试/构建/`-race`/`go vet` 复跑通过。
  - **阻断点**：`App.Close` 在 `Start` 失败进入 `StateFailed` 后，首次 `Close` 转 `StateClosed` 未关闭 `closeDone`，导致后续/并发 `Close` 永久阻塞（I-01）。该问题未被现有测试捕获。
- **是否可提请用户验收**：**否（当前不可）**。建议实施者修复 I-01，并补齐 I-03 中与失败清理/并发关闭/错误链/错误前缀相关的回归测试与报告证据（T10 补充可复现命令记录），重新执行全量与 `-race` 后提交复审；复审通过后再由用户做验收决定。
- **声明**：本报告仅代表独立实施审查结论，**不代表用户验收或批准**；本次未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。`MANIFEST.md` V7 中 `DEL-113` 状态仍为 `NOT_CREATED`，由 Maintainer 后续按治理流程更新（本次不修改）。
