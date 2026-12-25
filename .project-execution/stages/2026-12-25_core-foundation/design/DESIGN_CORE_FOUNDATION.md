# Core 骨架详细设计（P0-S1）V4

## 首屏摘要（面向人）

- **一句话结论**：新增 `internal/core`（`App` 服务注册 + 模块生命周期 + 启动前校验挂点），把 `cmd/workbench` 启动装配迁到 Core，并给 `internal/server` 增加 `NewFromApp` 适配；**不新增 HTTP API、不改 DB/前端/依赖、不改变现有启动与失败语义**。
- **当前状态**：详细设计 V4（`DEL-104` V4），第 3 轮独立复审 `DEL-108` FAIL（仅 F-03 残留）→ V4 由 Maintainer 修改关闭并自查；**待用户决定接受 V4 并授权实施，或追加第 4 轮复审；未改代码**。
- **需要你做什么**：决定接受 V4 并授权实施/测试，或要求追加第 4 轮独立复审。
- **关键要点**：
  1. Core 很轻：`Provide/Get/MustGet/GetAs` + `Register/Start/Close` + `AddValidator/Validate`；`App` 实现 `Registry` 接口（后续可拆独立对象）；
  2. `Module{Name/Provides/Requires/Init/Close}` 显式声明依赖与产出；`Start` 按 `(depth, 注册序)` 分层排序；`Init` 成功后立即校验声明的 `Provides` 均已 Provide；失败时统一清理（逆序 Close 已 Init 模块 → 逆序 OnClose 回调）；
  3. 生命周期契约完整：`Start` 失败清理一次后进入 `Failed`，后续 `Close` 不再重复关闭；`Close` 幂等；`Starting` 中并发 `Close` 返回 `ErrInvalidState`；`Provide` 仅允许 `New/Starting`（`Starting` 中仅限当前模块声明集合内）；
  4. `main.go` 用 `core.App` 组织启动，**逐步保留全部现有检查与错误前缀**（含 `VerifyExplicitE2EFileUnchanged` 监听前复验与 `AfterInit` 闭包搬移）；`Start` 错误用多 `%w` 保留原因链；
  5. 验证：`internal/core` 单测（契约/失败清理/错误链/并发 `-race`）、`internal/server/app_test.go`（`NewFromApp`、`AssembleOnly=true, InitState=OPEN` 无写入、`AfterInit` 失败）、`cmd/workbench/run_test.go`（`runWith` 非 E2E 启动、配置非法先失败、E2E 监听前复验错误），E2E 既有测试改为验收必跑项，`go test ./cmd/workbench` 纳入命令。
- **未决问题 / 风险**：`runWith` 抽取需保持日志/退出码完全一致；`InitState` 仅 E2E 路径使用；`runWith` 测试的 E2E 复验通过可注入校验函数验证，不替代 server/db E2E 既有测试。

> 文档类型：`DESIGN`
> Deliverable ID：`DEL-104`（V4）
> Stage：`2026-12-25_core-foundation` / Task ID：`TASK-001`
> 日期：2026-12-25
> 上游：`DEL-102` Part 6.1/6.2、Roadmap P0-S1
> 状态声明：**设计待复审与授权，未改代码。**
> 变更记录：V1（2026-12-25）初版；V2（2026-12-25）按 `DEL-106` 关闭 F-01（Start 失败清理语义/防双重 Close）、F-02（Provides 契约/校验时机/错误哨兵/测试）、F-03（多 `%w` 错误链与 main 错误前缀保持）、F-04（main 流程补齐监听前复验/AfterInit 迁移/runWith 与 E2E 必跑测试）；并处理 N-01~N-07（分层排序算法、状态/并发表、AddValidator 返回 error、OnClose 语义、NewFromApp 细节、字段命名 `coreApp`、测试精度、Registry 接口）。

---

## 1. 目标与非目标

### 1.1 目标

1. 引入 `internal/core`：服务注册表、模块生命周期、启动前配置校验挂点、可逆关闭回调。
2. `cmd/workbench` 改用 Core 组织启动：依赖注册为服务，Server 装配作为模块纳入 `Start`，E2E 校验通过 validator 保持“打开 DB 前失败”的语义，**保留现有全部 E2E 检查（含监听前复验）与错误文案**。
3. `internal/server` 新增 `NewFromApp(app, opt)`，从 App 读取依赖并复用现有装配/恢复逻辑；`Server` 新增 `coreApp *core.App` 字段（legacy 构造为 nil）。
4. 零外部行为变化：HTTP 路由/响应、DB 迁移、SSE、审批、桌宠、E2E guard 流程、退出码均保持现状。

### 1.2 非目标（S1 不做）

- 不做插件加载/卸载、插件市场、热重载；
- 不新增/修改数据表与迁移（`executions/execution_events/workspaces/artifacts` 留给 S2/S3）；
- 不新增或修改任何 HTTP 路由（含健康检查路由）；
- 不改 `schedule.EventBus`、不新建 `internal/events`（S2）；
- 不拆 `Server` 字段、不把各能力迁到 service 接口（S4/S5）；
- 不改 `database.Close` 归属与 `defer` 结构；不实现优雅 HTTP shutdown（保持现有 `E2EShutdown` 路径）；
- 不改前端、依赖（`go.mod` 不变）、`docs/` 既有文档。
- 上游 `DEL-102` §6.2 的 `Registry` 在 S1 以 `App` 实现同名接口提供（见 §4.1），不单独拆出 registry 对象；独立对象在 P1 需要时再抽取（不破坏签名）。

## 2. 现状与改造点（证据）

| 现状 | 证据 | S1 改造 |
|---|---|---|
| `main.run()` 顺序：加载配置 → `E2E.Validate` → E2E 文件校验/SHA → 重建 logger → 建目录 → `db.Open`/`OpenE2EVerified` → `defer database.Close` → token secret → `server.New`/`NewAssembleOnly`+`RunStartupRecovery` → E2E 三个 `Configure*` → `srv.App()`/`SetE2EShutdown` → **`VerifyExplicitE2EFileUnchanged`** → 启动日志/`app.Run` | `cmd/workbench/main.go:52-201`（重点 `:139-201`） | 用 `core.App` 承接校验挂点/服务注册/模块启动；顺序与失败点完全不变；抽 `runWith`（`cmd/workbench/run.go`）便于测试 |
| Server 构造直接接收参数并手工装配 | `internal/server/server.go:28-84` | 新增 `NewFromApp` 读取 App 服务；保留 `New`/`NewAssembleOnly` 签名，内部共享 `newWithDeps` |
| 无模块生命周期/关闭编排 | 全仓库无 `core`/`Module` | 新增 `internal/core`；`main` 用 `serverModule` 纳入生命周期 |
| 配置校验分散 | `main.go:66`、各 `Init*` | Core 提供 `AddValidator`；`main` 注册既有 E2E 校验并仍在打开 DB 前调用 |

## 3. 模块与依赖图

```text
cmd/workbench (main.go + run.go)
  ├─ internal/config（不变）
  ├─ internal/db（不变）
  ├─ internal/core （新增，仅标准库）
  └─ internal/server
        ├─ internal/core（仅 app.go 依赖；不反向依赖 main）
        └─ ...现有依赖不变

internal/core 不 import config/db/server；Server 侧字符串常量：config/db/tokenSecret/logFile/server。
```

## 4. Go 接口设计

### 4.1 服务注册与 App（`internal/core/app.go`）

```go
package core

type State string

const (
    StateNew      State = "new"
    StateStarting State = "starting"
    StateRunning  State = "running"
    StateClosing  State = "closing"
    StateClosed   State = "closed"
    StateFailed   State = "failed"
)

// Registry 对应上游 DEL-102 §6.2；S1 由 *App 实现，后续可拆独立对象。
type Registry interface {
    Provide(name string, svc any) error
    Get(name string) (any, bool)
    MustGet(name string) any
    Has(name string) bool
    OnClose(fn func(context.Context) error) func()
}

type ServiceGetter interface {
    Get(name string) (any, bool)
}

func GetAs[T any](g ServiceGetter, name string) (T, bool) // 不存在/类型不符返回 zero,false

type App struct {
    mu         sync.RWMutex
    stateMu    sync.Mutex
    state      State
    services   map[string]any
    modules    []Module
    started    []Module              // 已成功 Init（含 Provides 校验通过）的模块
    validators []validatorEntry
    validDirty bool
    validErr   error
    closers    []closerEntry         // LIFO
    cleaned    bool                  // 清理（模块 Close + OnClose）是否已执行
    closeErr   error
    closeDone  chan struct{}         // Close 并发单飞等待通道（首个 Close 结束时关闭）
    curModule  *Module               // 仅在 Start 执行某模块 Init 期间非 nil
}

func NewApp() *App
func (a *App) State() State

func (a *App) Provide(name string, svc any) error
func (a *App) Get(name string) (any, bool)   // 关闭后仍可读（返回已注册服务快照；不因关闭失效）
func (a *App) MustGet(name string) any       // 缺失 panic（启动期编程错误，fail loud）
func (a *App) Has(name string) bool

func (a *App) AddValidator(name string, fn func() error) error // name 空/重复、fn nil 返回错误；仅 StateNew 可加
func (a *App) Validate() error                                 // 按注册顺序执行；成功后缓存；AddValidator 置脏

func (a *App) OnClose(fn func(context.Context) error) func()  // 返回注销函数；已清理后注册不执行（文档化禁止，见下）
func (a *App) Register(m Module) error                        // Name 唯一非空；仅 StateNew
func (a *App) Start(ctx context.Context) error
func (a *App) Close(ctx context.Context) error
```

错误哨兵：

```go
var (
    ErrDuplicateService    = errors.New("core: duplicate service")
    ErrInvalidService      = errors.New("core: invalid service name")
    ErrDuplicateModule     = errors.New("core: duplicate module name")
    ErrMissingService      = errors.New("core: missing required service")
    ErrModuleCycle         = errors.New("core: module dependency cycle")
    ErrInvalidState        = errors.New("core: invalid state transition")
    ErrModuleFailed        = errors.New("core: module init failed")
    ErrProvideMismatch     = errors.New("core: module provides mismatch")
    ErrDuplicateValidator  = errors.New("core: duplicate validator")
    ErrUndeclaredProvide   = errors.New("core: service not declared by module")
)
```

### 4.2 生命周期状态表（对应 N-02/N-03）

状态：`new → starting → running → closing → closed`；启动失败 `starting → failed`（清理已执行）→ 之后 `Close` 转 `closed`（仅返回已记录结果，不重复清理）。

| 方法 | 允许状态 | 其它状态行为 |
|---|---|---|
| `Provide` | `new`；`starting` 且当前在模块 `Init` 内仅允许该模块 `Provides` 声明的服务名（未声明返回 `ErrUndeclaredProvide`）；`starting` 且在 `Init` 外（测试预提供）允许 | `running/closing/closed/failed` 返回 `ErrInvalidState` |
| `Get/Has/MustGet` | 任意状态 | 关闭后仍可读（服务表不清空）；`MustGet` 缺失 panic |
| `AddValidator` | `new` | 其它返回 `ErrInvalidState`；重名返回 `ErrDuplicateValidator`；nil/空名返回 `ErrInvalidService` |
| `Validate` | `new/starting`（幂等、缓存） | 其它状态返回缓存结果或 `ErrInvalidState`（仅 `Start` 内调用；`main` 在 `new` 时调用） |
| `Register` | `new` | 其它返回 `ErrInvalidState`；重名 `ErrDuplicateModule` |
| `OnClose` | `new/starting/running` | 清理之后注册：不执行、返回 no-op（文档注明：清理后禁止再注册；实现不静默执行） |
| `Start` | 仅 `new` | 其它返回 `ErrInvalidState` |
| `Close` | `new`（直接清理→closed）、`running`（清理→closed）、`failed`（仅转 `closed`，返回 `closeErr`）、`closed`（返回 `closeErr`）；`closing` 时并发调用 **等待 `closeDone` 通道关闭后返回同一 `closeErr`**（单飞不重复清理） | `starting` 返回 `ErrInvalidState`（调用方必须等 Start 返回） |

并发：`stateMu` 仅用于状态迁移（**不跨 `Init`/`cleanup` 回调持有**）；`mu` 保护 services/modules/validators/closers/started；`Init` 与 `cleanup` 执行回调前释放 `mu`（避免 `Provide`/回调死锁）；`curModule` 由 `stateMu` 保护；`Close` 通过 `closeDone chan struct{}` 实现并发单飞（首个 Close 执行清理并关闭通道，后续 Close 等待通道后返回 `closeErr`）；`Start` 与 `Close` 不可并发（`Starting` 中 `Close` 返回 `ErrInvalidState`）。

### 4.3 启动、失败清理与关闭（对应 F-01/F-02/F-03）

**`Start(ctx)` 步骤**：

1. `stateMu` 检查 `State==new`，置 `StateStarting`；
2. `Validate()` 失败 → 调用 `cleanup(ctx)`（此时 `started` 为空，但会执行 `StateNew` 阶段已注册的 `OnClose` 回调）→ 状态 `StateFailed` → 返回 `errors.Join(validateErr, closeErr)`；
3. 拓扑排序（见 4.4）失败（缺依赖/环/重复 Provides）→ 同样先 `cleanup(ctx)` → `StateFailed` → 返回 `errors.Join(topoErr, closeErr)`；
4. 对排序后的每个模块 `m`：
   - 设 `curModule = &m`；调用 `m.Init(ctx, a)`；
   - `Init` 返回错误 → 跳转“失败清理”，模块 `m` 自身**不加入** `started`（约定：Init 返回错误时模块应自行清理其部分副作用；已成功 Init 的模块才由 App 关闭）；
   - `Init` 返回 nil → 将 `m` 加入 `started`；**立即**校验 `m.Provides()` 全部存在于服务表：
     - 缺失 → 错误 `fmt.Errorf("%w: module %q declared %q but did not provide it", ErrProvideMismatch, m.Name(), svc)` → 跳转“失败清理”（`m` 已在 `started` 中，会被 Close）；
   - 清空 `curModule`；
5. 全部成功 → `StateRunning`，返回 nil。

**失败清理 `cleanup(ctx)`（唯一清理实现，Start 失败与 Close 共用）**：

- 幂等：`if a.cleaned { return a.closeErr }`；
- 使用调用方 ctx（若已取消则用 `context.Background()` + 每步 5s 超时兜底，防止死锁）；
- 步骤：`started` **逆序**调用 `Close(ctx)`（每个单步 5s 超时）→ `closers` **逆序**执行 `OnClose(ctx)`（单步 5s 超时）→ 清空 `started`/`closers`、`curModule=nil`、`cleaned=true`；
- 错误用 `errors.Join` 聚合存入 `closeErr` 并返回。

**Start 失败处理**：`cleanup` → 记录 `closeErr` → 状态 `StateFailed`；返回 `if closeErr == nil { return moduleErr }; return errors.Join(moduleErr, closeErr)`（显式判 nil，不依赖 `errors.Join` 单元素身份/类型）。`moduleErr` 使用自定义错误类型，**不改写原错误文本**且同时保留哨兵识别：

```go
type ModuleError struct {
    Module string
    Err    error
}
func (e *ModuleError) Error() string { return e.Err.Error() }       // 与原模块错误文案完全一致
func (e *ModuleError) Unwrap() error { return e.Err }               // errors.Is/As 可追踪原始原因
func (e *ModuleError) Is(target error) bool { return target == ErrModuleFailed }
```

因此：`errors.Is(err, ErrModuleFailed) == true`、`errors.Is(err, <原始哨兵>) == true`，且 `err.Error()` 保持既有前缀（如 `create server: ...`、`assemble server: ...`、`e2e startup recovery: ...`、`configure e2e init guard: ...`）。仅当 cleanup 也有错误时由 `errors.Join` 追加清理错误（新增故障信息，属预期）。
**后续 `Close`**：`StateFailed` 下若 `cleaned==true` → 状态转 `StateClosed`，直接返回 `closeErr`（**不重复 Close 模块、不重复 OnClose**）。
**`Close`（正常路径）**：`stateMu` 置 `StateClosing`，执行 `cleanup(ctx)`（同样逆序 Close 模块 → 逆序 OnClose），状态 `StateClosed`，返回聚合错误；`Close` 在 `StateNew` 也会执行已注册 cleansers（此时无模块）、幂等。

**`main` 的 defer**：`defer app.Close(ctx)` 在 `database.Open` 之后、`defer database.Close()` 之后注册（LIFO：`app.Close` 先于 `database.Close`）；若 `Start` 已在内部清理，`defer app.Close` 再调用不会重复执行清理。

### 4.4 模块与拓扑排序（`internal/core/module.go`，对应 N-01）

```go
type Module interface {
    Name() string
    Provides() []string
    Requires() []string
    Init(ctx context.Context, app *App) error
    Close(ctx context.Context) error
}

type ModuleFunc struct {
    ModuleName     string
    ModuleProvides []string
    ModuleRequires []string
    InitFn         func(ctx context.Context, app *App) error
    CloseFn        func(ctx context.Context) error
}
```

校验与排序规则（`Register` 时可做静态校验：Name 非空唯一、Provides 无空串/自身重复、Requires 无空串；`Start` 时做完整校验）：

1. 模块索引登记：`Provides` 中每个服务必须唯一（外部已 Provide 或其它模块已声明 → `ErrDuplicateService`）；
2. 外部已 Provide 或模块声明覆盖所有 `Requires`，否则 `ErrMissingService`（含模块名+服务名）；自依赖/环 → `ErrModuleCycle`；
3. **分层排序算法（确定性）**：计算每个模块深度 `depth(m) = 0`（无 Requires 或依赖均为外部服务）或 `1 + max(depth(dep))`（dep 为提供该服务的模块）；按 `(depth, 注册索引)` 升序排序；出现环时环上 depth 无法收敛 → 检测到无法覆盖全部模块 → `ErrModuleCycle`（附剩余模块名）；
4. `Init` 成功后立即校验 `Provides`（§4.3 步骤 4）——解决 F-02 的“声明与实际不一致”；`Init` 内 `Provide` 未声明服务返回 `ErrUndeclaredProvide`（模块须检查返回并使用已声明服务名）；
5. 同层按注册顺序输出（例：注册顺序 `A(无依赖), C(无依赖), D(Requires C), B(Requires A)` → 注册索引 A=0,C=1,D=2,B=3，depth A=0,C=0,B=1,D=1 → 按 `(depth, 注册索引)` 输出 `A, C, D, B`）。

### 4.5 配置校验挂点（`internal/core/config.go`）

- `AddValidator(name string, fn func() error) error`：name 非空唯一、fn 非 nil；置 `validDirty=true`；仅 `StateNew`；
- `Validate() error`：按注册顺序执行所有 validator；缓存成功；新增 validator 后再验证；失败返回首个错误并缓存失败（不缓存成功前的部分结果）；`Start` 调用 `Validate`。
- `main`：在 `core.NewApp()` 后立即注册 `server-e2e-config`（沿用 `cfg.Server.E2E.Validate(cfg.Server.Host)` 并包装 `"invalid e2e config: %w"`），随后调用 `app.Validate()`，保证仍在目录创建与 DB 打开前失败且错误文本一致。

## 5. 启动/关闭时序（对应 F-04）

### 5.1 `cmd/workbench` 改造（`main.go` + `run.go`）

抽取 `runWith`（`cmd/workbench/run.go`）便于测试；`main.go` 保留 `main()` 与保留函数（`parseLogLevel`/`listenAddr`/`serverLogURL` 等）：

```go
// cmd/workbench/run.go
type serveFunc func(app *iris.Application, addr string) error

var verifyE2EConfigUnchanged = config.VerifyExplicitE2EFileUnchanged // 测试可替换，生产不变

func runWith(configPath string, serve serveFunc) error
```

`runWith` 完整步骤（**逐步对齐现 `main.go:52-201`，含监听前复验**）：

```text
 1. 默认 JSON slog；LoadWithRaw(configPath)（错误包装 `"load config: %w"`，与现 main 一致）
 2. app := core.NewApp()
    if err := app.AddValidator("server-e2e-config", func() error { if err := cfg.Server.E2E.Validate(cfg.Server.Host); err != nil { return fmt.Errorf("invalid e2e config: %w", err) }; return nil }); err != nil { return err }
    if err := app.Validate(); err != nil { return err }  // 仍在建目录/开 DB 之前失败
 3. E2E enabled 时：config.ValidateExplicitE2EFile(configPath, rawCfg) → e2eConfigSHA256 = sha256(rawCfg)
 4. 按日志级别重建 slog；解析 staticDir/dbPath/logDir；`os.MkdirAll` 失败返回 `fmt.Errorf("create directory %s: %w", dir, err)`（E2E 不建 DB 目录）
 5. E2E：`absDBPath, aerr := filepath.Abs(dbPath)`（失败 `"resolve e2e db path: %w"`）→ `db.OpenE2EVerified(db.E2EOpenOptions{DBPath: absDBPath, ExpectedDBDev: cfg.Server.E2E.ExpectedDBDev, ExpectedDBIno: cfg.Server.E2E.ExpectedDBIno, ExpectedDirDev: cfg.Server.E2E.ExpectedDBDirDev, ExpectedDirIno: cfg.Server.E2E.ExpectedDBDirIno})`（错误 `"open e2e database: %w"`）；非 E2E：`db.Open(dbPath)`（错误 `"open database: %w"`）
    defer database.Close()
 6. LoadOrCreateSecret；首次无用户告警（不变）；logFile = filepath.Join(logDir, "preview.log")
 7. 依次 `if err := app.Provide(server.ServiceConfig, cfg)` 等 4 个服务（config/db/tokenSecret/logFile），失败直接返回该错误
 8. holder := &serverHolder{}
    若 `err := app.Register(serverModule{...}); err != nil { return err }`
    serverModule 使用 `server.ServiceConfig/ServiceDB/ServiceTokenSecret/ServiceLogFile` 常量声明 `Requires`
      serverModule 必须完整实现 core.Module：
        Name() string      -> "server"
        Provides() []string -> []string{server.ServiceServer}
        Requires() []string -> []string{server.ServiceConfig, server.ServiceDB, server.ServiceTokenSecret, server.ServiceLogFile}
        Close(ctx) error    -> nil（S1 HTTP 关闭保持现有 E2E 路径）
      serverModule.Init(ctx, app):
        opt := server.FromAppOptions{AssembleOnly: e2e}
        if e2e { opt.InitState = e2eInit.State }
        opt.AfterInit = func(srv *server.Server) error {
            if !e2e { return nil }
            srv.ConfigureE2EReadyProbe(cfg.Server.E2E.InstanceNonce, cfg.Server.E2E.RunID, "backend")
            canonicalDBPath, err := filepath.Abs(dbPath); if err != nil { return fmt.Errorf("resolve e2e db path: %w", err) }
            if canonicalDBPath, err = filepath.EvalSymlinks(canonicalDBPath); err != nil { return fmt.Errorf("canonicalize e2e db path: %w", err) }
            dbSum := sha256.Sum256([]byte(cfg.Server.E2E.InstanceNonce + "\n" + canonicalDBPath))
            listenAddress := listenAddr(cfg.Server.Host, cfg.Server.Port)
            srv.ConfigureE2EIdentityContext(e2eConfigSHA256, hex.EncodeToString(dbSum[:]), listenAddress)
            if err := srv.ConfigureE2EInitGuard(db.E2EInitGuardProtocolVersion, true, e2eInit.State, true); err != nil { return fmt.Errorf("configure e2e init guard: %w", err) }
            return nil
        }
        srv, err := server.NewFromApp(app, opt)  // 内部保留前缀："create server: %w"（legacy）/"assemble server: %w"/"e2e startup recovery: %w"（E2E）
        if err != nil { return err }
        holder.srv = srv
        return nil
    if err := app.Start(context.Background()); err != nil { return err }
    defer func() { if err := app.Close(context.Background()); err != nil { slog.Error("close core app", "err", err) } }()
    srv := holder.srv
 9. irisApp := srv.App()
    if e2e { srv.SetE2EShutdown(func(){ sctx, cancel := context.WithTimeout(context.Background(), 2*time.Second); defer cancel(); _ = irisApp.Shutdown(sctx) }) }
10. if e2e { if err := verifyE2EConfigUnchanged(configPath, e2eConfigSHA256); err != nil { return fmt.Errorf("e2e config replaced before listen: %w", err) } }  // 必须保留，位于监听前
11. slog.Info("server started", ...)；addr := listenAddr(...)；`if err := serve(irisApp, addr); err != nil { return fmt.Errorf("server run: %w", err) }`；return nil
```

`main.go`：`run()` 解析 `-config` 后调用并直接返回 `runWith(*configPath, func(app *iris.Application, addr string) error { return app.Run(iris.Addr(addr), iris.WithoutServerError(iris.ErrServerClosed)) })`；**所有错误包装（含 `"load config: %w"`、`"server run: %w"`）统一由 `runWith` 完成，`run()` 不做包装**。`main.go` 保留函数名为 `parseLogLevel`/`listenAddr`/`serverLogURL`（不重命名既有函数/测试）。

**错误链与文案（F-03）**：

- `runWith` 负责并保持现 `main.go` 全部错误包装文案：`"load config: %w"`、`"invalid e2e config: %w"`、`"invalid e2e config file: %w"`、`"create directory %s: %w"`、`"resolve e2e db path: %w"`、`"open e2e database: %w"`、`"open database: %w"`、`"load token secret: %w"`、`"canonicalize e2e db path: %w"`、`"configure e2e init guard: %w"`、`"e2e config replaced before listen: %w"`、`"server run: %w"`（`serve` 返回错误时）；`run()` 仅解析参数并返回 `runWith` 的结果、不做包装；`main()` 仍是 `slog.Error("fatal", "err", err)` + `os.Exit(1)`；
- `NewFromApp` 按路径保留原前缀：legacy 构造失败 `fmt.Errorf("create server: %w", err)`；E2E 装配失败 `fmt.Errorf("assemble server: %w", err)`；E2E 恢复失败 `fmt.Errorf("e2e startup recovery: %w", err)`；`AfterInit` 错误原样返回（闭包内已带 `configure e2e init guard: %w` 等）；
- `Start` 用 `&ModuleError{Module: m.Name(), Err: err}` 包装（见 §4.3）：`Error()` 文本与 `err` 完全一致、`errors.Is(err, ErrModuleFailed)` 与 `errors.Is(err, 原哨兵)` 均成立；不新增 `core: module init failed:` 外层文本；
- 清理错误与模块错误 `errors.Join`；`main` 返回时照旧 `slog.Error("fatal", "err", err)` + `os.Exit(1)`。

### 5.2 `internal/server` 接入（新增 `internal/server/app.go`）

```go
const (
    ServiceConfig      = "config"
    ServiceDB          = "db"
    ServiceTokenSecret = "tokenSecret"
    ServiceLogFile     = "logFile"
    ServiceServer      = "server"
)

type FromAppOptions struct {
    AssembleOnly bool
    InitState    string             // 仅 AssembleOnly=true 使用；允许 db.E2EInitStateOpen / db.E2EInitStateClosed，其它返回错误
    AfterInit    func(*Server) error // 在 RunStartupRecovery 之后、返回之前执行；非 nil 且返回错误则 NewFromApp 返回错误
}

// appDeps 内部依赖集合：New/NewAssembleOnly/NewFromApp 共用 newWithDeps。
type appDeps struct {
    DB          *db.DB
    Cfg         *config.Config
    TokenSecret []byte
    LogFile     string
}

func NewFromApp(app *core.App, opt FromAppOptions) (*Server, error)
```

- `NewFromApp` 契约：
  1. 解析服务：`core.GetAs[*db.DB](app, ServiceDB)` 等；缺失返回 `fmt.Errorf("missing core service %q", name)`；类型不符返回同类错误；
  2. `opt.AssembleOnly=false`：忽略 `InitState`，走 legacy（等价 `server.New`）→ 错误前缀 `"create server: %w"`；
  3. `opt.AssembleOnly=true`：`InitState` 必须是 `db.E2EInitStateOpen`/`db.E2EInitStateClosed`（空/非法返回明确错误）；走 `newWithDeps` + `RunStartupRecovery(ctx, opt.InitState)` → 装配错误 `"assemble server: %w"`，恢复错误 `"e2e startup recovery: %w"`；恢复成功后才调用 `AfterInit`；
  4. 成功构造后 `app.Provide(ServiceServer, srv)`；调用方模块（serverModule）必须声明 `Provides() []string{"server"}`（模块 Init 外直接调用不受此限）；若已存在 → 固定返回 `ErrDuplicateService` 包装（不清理已创建的 Server/scheduler，属调用方契约：同一 App 只组装一次；测试覆盖重入报错）；
  5. `Server.coreApp = app`；legacy `New`/`NewAssembleOnly` 路径 `Server.coreApp == nil`（字段注释声明）。
- `newWithDeps(deps appDeps) (*Server, error)`：抽取现 `NewAssembleOnly` 的静态目录创建/Server 字段初始化逻辑（保持错误文案 `resolve static dir` / `create static dir` / `create admin dir` 不变）；`New`/`NewAssembleOnly` 调用它保持原行为。
- `Server` 字段：新增 `coreApp *core.App`（避免与 `app *iris.Application`、包名 `core` 混淆，对应 N-05）；S1 不读取该字段（后续阶段使用），legacy 为 nil 已声明。

## 6. 实施文件边界

| 文件 | 类型 | 内容 |
|---|---|---|
| `internal/core/app.go` | 新增 | App 状态机、服务注册、Registry 接口、OnClose、Start/Close/cleanup、错误哨兵 |
| `internal/core/module.go` | 新增 | Module 接口、ModuleFunc、拓扑分层排序、Provides 校验、错误 |
| `internal/core/config.go` | 新增 | validator 注册与缓存 |
| `internal/core/app_test.go`、`module_test.go`、`config_test.go` | 新增 | testify 单测（见 §7） |
| `internal/server/app.go` | 新增 | 服务常量、`FromAppOptions`、`NewFromApp`、`appDeps`、`newWithDeps` |
| `internal/server/app_test.go` | 新增 | `NewFromApp` 正反例、OPEN 无写入、AfterInit 失败、legacy 兼容 |
| `internal/server/server.go` | 修改（小） | `Server` 加 `coreApp *core.App` 字段；`New`/`NewAssembleOnly` 复用 `newWithDeps` |
| `cmd/workbench/main.go`、`cmd/workbench/run.go` | 修改/新增 | `run()` 调 `runWith`；`runWith` 承载原 `run()` 全流程 + `verifyE2EConfigUnchanged` 可替换变量 |
| `cmd/workbench/run_test.go` | 新增 | `runWith` 非 E2E 启动/配置非法/E2E 监听前复验测试（`main_test.go` 保留既有 `listenAddr` 测试） |
| `CHANGELOG.md` | 修改 | `[Unreleased]` 内部重构条目（行为等价） |

不在范围：DB 迁移、HTTP 路由、前端、`internal/config`、`go.mod`/`go.sum`、其它 `internal/*` 包。

## 7. 测试设计（实施后执行，对应 N-06/F-04）

| ID | 场景 | 断言（testify） | 位置 |
|---|---|---|---|
| T1 | Provide/Get/GetAs/MustGet | 正常读写；`GetAs` 类型不符返回零值 false；`MustGet` 缺失 panic；空名 `ErrInvalidService`；重复 `ErrDuplicateService`；`Running` 后 `Provide` 返回 `ErrInvalidState`；`Closed` 后 `Get` 仍返回已注册值 | `internal/core/app_test.go` |
| T2 | 校验挂点 | 按注册顺序执行；失败阻止 Start 且模块 Init 未执行；成功后缓存（再次 Validate 不重跑）；`AddValidator` 置脏后重跑；重名 `ErrDuplicateValidator`、nil `ErrInvalidService`；`StateRunning` 后 Add 返回 `ErrInvalidState` | `internal/core/config_test.go` |
| T3 | 拓扑/依赖/Provides | 分层排序：注册顺序 `A(无), C(无), D(Requires C), B(Requires A)` → `A,C,D,B`；缺依赖 `ErrMissingService`；环 `ErrModuleCycle`；重复模块名 `ErrDuplicateModule`；重复 Provides `ErrDuplicateService`；`Init` 未提供声明服务 → `ErrProvideMismatch` 且该模块 `Close` 被调用；`Init` 内 Provide 未声明服务 → 返回 `ErrUndeclaredProvide` | `internal/core/module_test.go` |
| T4 | 失败清理与幂等（F-01） | 模块 1 Init 成功并注册 OnClose，模块 2 Init 失败 → 模块 1 Close 调用一次、模块 2 Close 不调用、OnClose 调用一次、状态 `failed`；再次 `Close` 不重复任何 Close/OnClose、返回同一 `closeErr`（状态 `closed`）；并发 `Close` 单飞等待返回同一结果；`err.Error()` 与模块 2 原始错误文本一致（cleanup 无错时）、`errors.Is(err, ErrModuleFailed)` 与 `errors.Is(err, 模块哨兵)` 均成立；另测 Validate/拓扑失败分支也执行 StateNew 注册的 OnClose、且模块错误/cleanup 错误被 join | `internal/core/module_test.go` |
| T5 | Close 语义与顺序 | 运行中 Close：模块逆序 Close、OnClose 逆序；Close 重复调用 / 并发调用只执行一次（`-race`）；错误 `errors.Join`；OnClose 注销后不执行；`Close` 在 `StateNew` 生效；`Starting` 中调用 `Close` 返回 `ErrInvalidState`（通过阻塞 Init 的测试钩子验证） | `internal/core/app_test.go` |
| T6 | 状态机/并发 | `Start` 两次第二次 `ErrInvalidState`；`Register` 在 Running 报错；`Validate` 缓存；`Provide` 仅在 `New/Starting`；并发 `Provide`（Init 内）+ `Get`（`-race` 无数据竞争） | `internal/core/app_test.go` |
| T7 | Server 接入 | 新建测试 helper（返回 `cfg/db/tokenSecret` 或已构造 `core.App`）测试 `NewFromApp`：4 个服务解析成功并注册 `"server"`；缺服务报错；重入 `Provide("server")` 报 `ErrDuplicateService`；`AssembleOnly=true, InitState=OPEN` 与 `NewAssembleOnly+RunStartupRecovery("OPEN")` 等价（不写业务表/不建业务数据，参照 `newE2EInitGuardTestServer` 思路）；`AfterInit` 返回错误时 `NewFromApp` 返回错误且未注册 `"server"`；非 E2E 走 legacy 且错误前缀 `create server:`；E2E 装配/恢复错误前缀 `assemble server:`/`e2e startup recovery:` | `internal/server/app_test.go` |
| T8 | main/run 层 | `runWith` 用临时配置+临时 DB、fake `serve` 捕获 `*iris.Application`/addr：非 E2E 返回 nil 且 serve 被调用一次、DB 文件创建且已关闭；非法配置（如非法 port/E2E 校验失败）在打开 DB 前失败、serve 未调用；替换 `verifyE2EConfigUnchanged` 记录调用并返回错误 → `runWith` 返回含 `e2e config replaced before listen`、serve 未调用（验证监听前复验仍在）；另测 `serve` 返回错误 → `runWith` 返回 `server run: ...` 且 `errors.Is` 可追踪；E2E 既有测试（`e2e_*.go`、`db/e2e_*`）作为验收必跑 | `cmd/workbench/run_test.go` |
| T9 | 回归与构建 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/core ./internal/server/ ./internal/config/... ./internal/db/... ./internal/pipeline/... ./cmd/workbench -count=1` 全部 PASS；`CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/core ./internal/server -run 'TestCore|TestApp|TestModule|TestNewFromApp|TestE2E' -count=1` PASS；`CGO_ENABLED=1 go build -tags sqlite_fts5 ./...`、`CGO_ENABLED=1 go vet -tags sqlite_fts5 ./...` 通过 | 命令记录 |
| T10 | 启动烟测 | 用临时配置/临时 DB 启动二进制：`/` 200、未登录 `/api/userinfo` 401、日志含 `server started`；退出正常 | 实施/测试报告 |

新增测试统一 testify（`require`/`assert`），文件名与被测文件对应（`app.go→app_test.go`、`module.go→module_test.go`、`config.go→config_test.go`、`run.go→run_test.go`）。

## 8. 验收标准

1. 代码改动严格限定在 §6 文件边界内；无 DB 迁移、无新 HTTP 路由、无前端/依赖变更；`CHANGELOG.md` 已补条目；
2. §7 T1~T10 有真实执行记录并通过；**E2E 既有测试（`internal/server/e2e_*`、`internal/db/e2e_*`）在验收命令中必跑且通过**，不得条件跳过；原有 server/config/db/pipeline 测试无回归；
3. 行为等价：启动参数/环境变量/E2E guard 流程、监听前配置复验、失败错误文案与退出码不变（`ModuleError` 不改写原始文本；cleanup 额外失败时的 join 信息除外）；配置非法仍在打开 DB 前失败；
4. 独立实施审查无阻断项；用户验收通过后冻结基线（`BASELINE-CORE-FOUNDATION-V1`）。

## 9. 风险与回滚

| 风险 | 影响 | 缓解 |
|---|---|---|
| `runWith` 抽取改变启动顺序/日志 | 启动或 E2E 回归 | 严格按 §5.1 步骤实现；T8 覆盖监听前复验与失败点；`e2e_*` 测试必跑 |
| 模块 Provides 声明与实际不一致 | 启动失败或依赖错序 | Init 成功后立即校验（`ErrProvideMismatch`），失败纳入清理并测试 |
| Start 失败清理重复关闭/OnClose 泄漏 | 资源错误释放 | 单一 `cleanup` + `cleaned` 标志；Start 失败后 `Close` 不重复执行；T4 覆盖 |
| Close 与 Start/Provide 并发 | 死锁/竞争 | 状态表限定方法允许状态；`Starting` 下 Close 返回错误；`-race` 并发用例 |
| 错误包装改变旧错误链/文案 | 上层判断/日志回归 | `ModuleError` 保持 `Error()` 文本与 `Unwrap`/`Is`；保留 `assemble server/create server/e2e startup recovery/configure e2e init guard` 前缀；T4/T7/T8 覆盖 |
| 引入未使用抽象 | 维护成本 | S1 仅 3 个 core 文件 + server 适配 + run 抽取；无插件/事件/DI 容器 |

**回滚**：S1 仅新增 `internal/core`/适配/run 抽取；回滚即 revert 本次提交（恢复 `main.go` 直接构造、移除 `Server.coreApp` 等），无数据/配置/接口迁移负担。

## 10. 待用户确认

1. 是否认可 V2 对 F-01~F-04 的关闭方案；
2. 是否批准 S1 实施与测试授权（`L2-PROD`/`L2-TEST`/`L2-TEST-EXEC`）。
