# 阶段 10.1A-1：Living Pet 测试基础设施与真实后端 E2E 只读盘点报告

> 文档类型：只读调查与设计报告（仅新增本文件）。
> 日期：2026-12-17。
> 项目路径：`/data/workspace/tmp/workbench`。
> 约束遵守：未修改业务代码、测试代码、配置、依赖、数据库结构或现有文档；未新增测试框架或 CI 文件；未启动生产服务、未连接任何数据库、未运行完整测试套件；未执行 Git add/commit/push；未部署；未开始 10.1A-2。

---

## 0. 调查方法、证据口径与限制

### 0.1 实际检查方法

1. **入口与脚本阅读**：`Makefile`、`frontend/package.json`、`frontend/vite.config.ts`、`frontend/tests/pet/run_pet_tests.py`、`frontend/tests/pet/README.md` 及全部测试脚本目录盘点。
2. **源码检索与阅读**：`cmd/workbench/main.go`、`cmd/probeui/main.go`、`cmd/probedb/main.go`、`internal/config/config.go`、`internal/db/db.go`、`internal/db/migrate.go`、`internal/server/*.go`、`frontend/src/api`、`frontend/src/stores/auth.ts`、`frontend/src/lib/common.ts`、`embed.go`、`.gitignore`、`go.mod` 等。
3. **本地环境实际探测**：执行只读命令查看版本、浏览器路径、Python 模块、全局 Node 包、进程列表、端口/数据目录状态、`git status`、`git log`。执行 `python3 frontend/tests/pet/run_pet_tests.py --list` 与 `make -n test-pet` / `make -n test`（仅列举，不启动服务）。
4. **静态校验**：检索测试中的 mock、浏览器自动化、真实后端/登录依赖、CI 文件；计数 Go 测试与测试文件。
5. **未执行项**：**没有运行完整 `make test`、`make test-pet`、任何 Vite/Chrome 测试、任何 Go 后端进程、任何数据库查询或生产服务探测**。因此"当前测试全部通过/可重复"一律标为 `UNKNOWN`，仅按源码事实记录其结构与隔离设计。

### 0.2 标记约定

- **状态**：`PASS` = 已确认存在/可用/满足；`FAIL` = 已确认缺失/不满足/存在明确缺口；`UNKNOWN` = 未实际执行验证、依赖外部环境或尚不能确认。
- **依据类型**：
  - `源码事实`：来自仓库文件阅读/检索；
  - `实际执行`：来自本次只读命令的实测输出；
  - `推测`：基于源码但未经执行验证的推断。
- 报告中每个结论均附带状态与依据类型；设计建议统一标注为"建议（未实施，UNKNOWN）"，不与已实现事实混淆。

---

## 1. 项目与环境现状

### 1.1 仓库与工作区

| 项目 | 结论 | 状态 | 依据类型 | 证据 |
|---|---|---|---|---|
| 仓库路径 / 分支 | `/data/workspace/tmp/workbench` / `main` | PASS | 实际执行 | `git branch --show-current` |
| 当前 HEAD | `9bb61b3 feat(pet): 完成阶段 9.2B 2D 桌宠与按需快照刷新验收`（2026-12-17 17:56:06 +0800） | PASS | 实际执行 | `git log -1` |
| 工作区（调查开始时） | 仅 2 个未跟踪文档：`STAGE10_PRODUCT_AND_ARCHITECTURE_ROADMAP.md`、`STAGE10_ROADMAP_FINAL_REVIEW_REPORT.md`；无已跟踪文件修改 | PASS | 实际执行 | `git status --porcelain=v1` |
| 本报告新增后 | 变为 3 个未跟踪文件（额外为本文档）；其余不变 | PASS | 推测（写入后复核见 §9） | 仅新增本文档，无其他改动 |

### 1.2 工具链实际可用性

| 工具 / 依赖 | 实测值/状态 | 结论 | 依据类型 |
|---|---|---|---|
| Go | `go1.25.0 linux/amd64`，`CGO_ENABLED=1` | PASS | 实际执行 |
| C 编译器 | `gcc (GCC) 8.5.0`（CGO/sqlite3 需要） | PASS | 实际执行 |
| Node | `v22.18.0` | PASS | 实际执行 |
| pnpm | `10.32.1` | PASS | 实际执行 |
| 仓库内 Vite | `frontend/node_modules/.bin/vite` 存在 | PASS | 实际执行（列目录） |
| Python | `3.11.13` | PASS | 实际执行 |
| Python `websockets` | `16.0`（测试 CDP 必需） | PASS | 实际执行 |
| Python `playwright` | 未安装（`ModuleNotFoundError`） | FAIL | 实际执行 |
| Chrome / Chromium | `/usr/bin/google-chrome`（软链 `google-chrome-stable`），`Google Chrome 146.0.7680.80` | PASS | 实际执行 |
| 项目 Playwright 依赖 | `frontend/package.json` 与 `pnpm-lock.yaml` 均无 `playwright`/`@playwright` | FAIL | 源码事实 |
| 全局 Playwright CLI | 全局 npm 有 `@playwright/cli 0.1.22`；`/root/.cache/ms-playwright` 存在 chromium/firefox/webkit 浏览器缓存 | PASS（但非仓库声明，不可移植） | 实际执行 |
| golangci-lint | `v1.64.8` | PASS | 实际执行 |
| 前端构建产物 | `frontend/dist/index.html` 存在；但 `git ls-files frontend/dist` 为 0（被 `.gitignore` 忽略） | PASS（本地存在）/ FAIL（仓库不携带） | 实际执行 + 源码事实 |
| `.env` | 文件存在（2450 bytes），被 `.gitignore:18` 忽略；Go `config.Load` 仅通过 `os.Getenv` 展开 YAML 占位符，未发现自动加载 `.env` 的依赖/逻辑 | PASS（源码事实；未读取其内容） | 源码事实 + 实际执行（`ls`/`git check-ignore`） |

### 1.3 本地运行状态与生产状数据（风险观察，未触碰）

| 观察 | 结论 | 状态 | 依据类型 |
|---|---|---|---|
| 已存在运行中的 `./build/workbench` 进程（调查时 PID `775344`，运行约 4h43m） | 存在长期运行后端进程；本次**未连接、未读取数据库、未终止** | PASS（观察事实） | 实际执行（`ps`） |
| 已存在 2 个 Vite 进程：`vite.js --host 127.0.0.1 --port 54563 --strictPort`（运行约 5h15m，疑为残留测试进程）与默认 Vite（运行约 1d+） | 存在残留 Vite/端口占用证据，说明测试 runner 被异常终止时可能遗留进程 | PASS（观察事实） | 实际执行（`ps`） |
| `data/workbench.db`（约 320MB）、`workbench.db-wal`/`-shm`、`logs/preview.log`（约 9.4MB）存在 | 本地存在真实/长期数据与日志；**本次未连接/未修改**，后续测试必须显式隔离路径 | PASS（观察事实） | 实际执行（`ls -la`） |
| `.env` 存在且被忽略 | 本地敏感配置不应进入 CI/测试输出 | PASS（观察事实） | 实际执行 + 源码事实 |

---

## 2. 测试入口与覆盖范围

### 2.1 测试入口清单

| 入口 | 实际命令/实现 | 覆盖范围 | 状态 | 依据类型 |
|---|---|---|---|---|
| `make test` | `CGO_ENABLED=1 go test -tags "sqlite_fts5" ./...`（`Makefile:62-64`） | 全部 Go 包单元/HTTP 处理器测试（见 2.2）；无浏览器 | PASS（入口存在） | 源码事实 + 实际执行（`make -n test`） |
| `make test-pet` | `python3 frontend/tests/pet/run_pet_tests.py $(PET_TEST_ARGS)`（`Makefile:67-69`） | 18 个桌宠 core/UI 测试（612 断言）；启动 Vite + 无头 Chrome（见 §4） | PASS（入口存在） | 源码事实 + 实际执行（`--list`） |
| `make vet` / `make lint` / `make check` | `go vet` / `golangci-lint` / `vet+lint+test`（`Makefile:54-72`） | 静态检查与 Go 测试；`check` 不包含 `test-pet` | PASS（入口存在） | 源码事实 |
| 前端 `pnpm build` | `node scripts/check-ui-tokens.mjs && vue-tsc --noEmit && vite build`（`frontend/package.json:9`） | UI token 检查、类型检查、Vite 构建；**无前端单元测试入口** | PASS（构建检查）/ FAIL（无 test 脚本） | 源码事实 |
| 其他测试入口 | 未发现 Vitest/Jest/Cypress/Playwright 配置文件或 npm test 脚本；仅 `frontend/tests/pet` Python/JS 资产 | 无其他已配置测试框架 | FAIL（其他框架缺失） | 源码事实 + 实际执行检索 |

### 2.2 测试资产规模（源码与实际计数）

| 指标 | 实测结果 | 状态 | 依据类型 |
|---|---|---|---|
| Go 测试文件 | 101 个 `*_test.go`，全部位于 `internal/`；`cmd/` 下无 `*_test.go` | PASS | 实际执行 `find` |
| Go 顶层测试函数 | 432 个 `func Test...`：`server` 268、`db` 67、`notify` 29、`pipeline` 27、`rag` 14、`config` 11、`schedule` 11、`procdata` 3、`mcpclient` 2 | PASS | 实际执行 `grep` 计数 |
| 桌宠测试 runner | 18 个测试、612 个预期断言：9 个 core + 9 个 UI（7.1/7.2/7.3/8.2/8.2-R1/9.2/9.2-R4/9.2-R5） | PASS | 实际执行 `--list` + 源码 `TESTS` |
| 桌宠测试资产 | `frontend/tests/pet/` 共 31 个文件（含 README、legacy、9.2/R4/R5）；已全部被 Git 跟踪（`git ls-files` = 31） | PASS | 实际执行 |
| 桌宠 UI 测试 | 9 个 UI 测试全部使用 Chrome CDP + Vite 前端 + **浏览器内 fetch mock**（`Page.addScriptToEvaluateOnNewDocument` 注入 `MOCK`；R5 通过 `r5_ui_common.py` 共用） | PASS（mock 依赖事实）/ FAIL（真实后端能力，见 §2.4） | 源码事实 |
| 桌宠 core 测试 | 在无头 Chrome 加载 `pet2d-lab.html` 夹具与前端真实源码，使用假时钟/假观察器/fixture 验证契约；不访问 Go 后端 | PASS（源码事实） | 源码事实 |

### 2.3 测试性质与入口实现细节

1. **Go 测试（`make test`）**：
   - 源码事实：`setupTestServerWith`（`internal/server/handler_test.go:24-61`）创建独立临时 DB 目录（`os.MkdirTemp("", "wbdb")`），调用 `db.Open` 后通过 `t.Cleanup` 关闭并延时 10ms 删除；静态目录用 `t.TempDir()`；使用 Iris `httptest.New` 在进程内发请求。
   - 源码事实：`aipet_test.go:34-82` 用独立临时 DB + `httptest.NewServer` 启动真实 HTTP 处理器，使用 `createUser` 直接写库/签发 HMAC token，不使用浏览器。
   - 各包测试主要是纯函数/DB/HTTP handler 单测；**无浏览器 E2E，无跨进程真实后端**。
2. **桌宠测试（`make test-pet`）**：
   - 源码事实：`run_pet_tests.py` 先检查 `websockets`、`node`、仓库内 `vite`、Chrome 可执行文件；缺失时全部标 `UNKNOWN` 并返回非零（`preflight`，`:195-210`）。
   - 源码事实：runner 随机获取本机空闲端口（`free_port`，`:119-122`），以 `vite --host 127.0.0.1 --port <随机> --strictPort` 启动 Vite（`:272-287`）；每个测试启动独立无头 Chrome（`--headless=new --no-sandbox --disable-gpu --disable-dev-shm-usage --user-data-dir=<临时profile>`，`:290-317`），随机 CDP 端口；结束后终止进程组并删除 profile（`:374-376`）；整体用 `tempfile.TemporaryDirectory` 包裹，退出时清理（`:435-471`）。
   - 源码事实：UI 测试通过 `MOCK` 脚本覆盖 `window.fetch`：`/api/userinfo`、`/api/tree`、`/api/tasks`、`/api/share/*`、其余 `/api/*` 返回 `{}`；并预置 `workbench_auth_token='test-token'`、`workbench-current-user=...`、`workbench-current-org='1'`（`stage9_2/test_stage9_2_ui.py:10-67`、`stage9_2_r4/test_stage9_2_r4_ui.py:10-133` 等）。
   - 源码事实：Vite 配置有 `/api` 代理到 `VITE_API_TARGET || http://localhost:8001`（`frontend/vite.config.ts:56, 69-78`），但 UI 测试的 fetch mock 在浏览器内先拦截 `/api/*`，当前未实际走代理。
3. **文档与入口描述的轻微不一致**：`Makefile:66` 与 `frontend/tests/pet/README.md:1,92-108` 描述为 Stage 9.2A 迁移的 legacy 10 测试/470 断言；实际 `run_pet_tests.py:45-82` 已包含 18 测试/612 断言（含 9.2/9.2-R4/9.2-R5）。状态：`FAIL`（文档/注释陈旧，非功能故障，源码事实）。

### 2.4 关键结论（复用/Mock/真实后端）

| 结论 | 状态 | 依据类型 | 说明 |
|---|---|---|---|
| 可直接复用：Go 单元/HTTP 测试（`make test`） | PASS | 源码事实 | 已有完整隔离模式（临时 DB/static/httptest）；但本次未实际运行验证通过率 |
| 可直接复用：桌宠 core 测试（`pet2d-lab.html` + Chrome CDP） | PASS | 源码事实 | 不依赖后端/网络；runner 已管理 Vite/Chrome 生命周期 |
| 可直接复用：桌宠 UI 测试的 runner/浏览器/CDP/结果校验框架 | PASS | 源码事实 | `run_pet_tests.py` 已实现随机端口、临时 profile、进程组清理、PASS/FAIL/UNKNOWN 汇总 |
| 当前依赖 Mock：全部 9 个桌宠 UI 测试的 `/api/*` 与登录态 | PASS（确认依赖 Mock） | 源码事实 | `MOCK` 注入 fetch mock + fake localStorage token；未触达真实 Go 后端 |
| 当前依赖 Mock：桌宠 UI 测试中 AI `/api/pet/think` 等请求 | PASS（确认依赖 Mock） | 源码事实 | mock 返回 `/api/* -> {}` 或提前断言无请求；无真实响应 |
| 当前具备"真实 Go 后端 E2E 条件"：**现成可运行脚本** | FAIL | 源码事实 | 仓库内未发现任何启动 Go 后端并驱动浏览器的测试脚本；`frontend/tests` 中无 `go run`/`workbench` 启动真实服务的代码 |
| 当前具备"真实 Go 后端 E2E 条件"：**基础设施零件** | PASS | 源码事实 | 已有 Vite `/api` 代理配置、embedded dist、Go API+临时 DB 模式、Chrome CDP 测试框架、API 登录/建用户接口（需组合，见 §7） |
| 当前 Go 测试用 `httptest` 验证真实 HTTP handler（非浏览器） | PASS | 源码事实 | `aipet_test.go` 等以进程内 `httptest.NewServer` 覆盖真实后端路由逻辑；不等于浏览器 E2E |
| 当前实际执行结果（完整测试通过率/重复性） | UNKNOWN | 推测（未执行） | 本次只读盘点未运行完整测试；需 10.1A-2 实测确认 |
| 缺失必须补齐：无 CI、无真实后端浏览器 E2E、无持久化失败产物、无独立测试数据准备/清理 harness | FAIL | 源码事实（详见 §5、§6） | 见下文章节 |

### 2.5 本次实际执行与未执行

- **实际执行**：版本检查、`ps`/`ls`/`git`/`grep`/`find` 只读检查、`run_pet_tests.py --list`、`make -n test` / `make -n test-pet`。
- **未执行**：`make test`、`make test-pet`、`go test`、Chrome/Vite 启动、任何服务启动、任何数据库连接。因此除上述入口/计数外，运行通过率、耗时、稳定性均标 `UNKNOWN`。

---

## 3. 后端与数据库隔离能力

### 3.1 后端启动方式与配置来源

| 项 | 事实 | 状态 | 依据类型 |
|---|---|---|---|
| 入口 | `cmd/workbench/main.go`，`-config` flag（默认 `config.yaml`） | PASS | 源码事实 |
| 配置加载 | `config.Load(path)`：文件不存在时返回 `DefaultConfig()`；存在时先展开 `${VAR}` / `${VAR:-默认值}` 再 YAML 解析并合并默认值 | PASS | 源码事实（`config.go:380-400, 548-583`） |
| 环境变量 | 仅通过配置文本中的 `${VAR}` 占位符展开（`os.Getenv`）；无自动 `.env` 加载器 | PASS | 源码事实（`config.go`、`go.mod` 无 dotenv） |
| 默认配置 | `DefaultConfig()`：Port `8080`、StaticDir `./static`、DB `./data/workbench.db`、Log `~/.local/state/workbench`、Schedule 关闭、Email 关闭 | PASS | 源码事实（`config.go:324-377`） |
| 仓库 `config.yaml` 默认 | `server.port: ${PORT:-8001}`、`database.path: ${DB_PATH:-./data/workbench.db}`、`logging.dir: ${LOG_DIR:-logs}`、`schedule.enabled: ${SCHEDULE_ENABLED:-true}`、`notify.email.enabled: ${EMAIL_ENABLED:-true}` | PASS | 源码事实（`config.yaml:7-21,54-56,128-137`） |
| 路径解析 | `config.ResolvePath` 仅展开 `~`；相对路径相对**进程 cwd** 解析（非相对 config 文件目录） | PASS | 源码事实（`config.go:624-631`、`main.go:58-61`） |
| 绑定地址 | `main.go` 以 `fmt.Sprintf(":%d", cfg.Server.Port)` 调用 `app.Run(iris.Addr(addr))`，绑定所有网卡；无 host/loopback 配置项 | FAIL（测试隔离角度） | 源码事实（`main.go:110-113`） |
| 启动日志 | `slog` JSON 输出到 stdout，含 `server started`、`url`、`port`、`db`、`log_file` | PASS | 源码事实（`main.go:44,102-108`） |
| 启动副作用 | `server.New` 内执行：`normalizeLegacyTargets`、清理审计/过程数据、`initMCPTools`（配置了外部 MCP 会启动拉取）、`initCodeSandbox`、`SubscribeEmailNotifier`、`schedule.enabled` 时启动 cron 调度器、embedding 配置齐全时初始化 RAG | PASS（事实）/ FAIL（隔离风险） | 源码事实（`server.go:58-187`） |

**结论**：后端配置可完全通过独立临时 config 文件/环境变量隔离（`-config` + 临时 `DB_PATH`/`STATIC_DIR`/`LOG_DIR` + 关掉 `schedule`/`notify`/`ai`），但当前 `main.go` 不支持只绑定 loopback，且使用仓库 `config.yaml` 会默认启用调度与邮件通知（源码事实，`FAIL` 作为测试隔离缺口；`建议` 在 10.1A-2 评估增加 host 配置或用隔离网络运行）。

### 3.2 端口与健康检查

| 项 | 事实 | 状态 | 依据类型 |
|---|---|---|---|
| 专用健康检查端点（`/health`、`/healthz`、`/readyz`） | 未发现（`internal/server/routes.go` 与全量检索均无） | FAIL（缺失） | 源码事实 |
| 可用就绪探针 | `/` 是公开入口（`isPublicEntry` 放行 `/`），`handleStatic` 从 embed `frontend/dist/index.html` 返回页面；`/api/userinfo` 未登录返回 401；TCP 连接可用 | PASS（可作间接探针） | 源码事实（`static.go:143-181, 75-99`；`routes.go:44-45`） |
| 端口冲突风险 | `config.yaml` 默认 8001；`DefaultConfig` 8080；`cmd/probeui` 固定 `127.0.0.1:18099`；`frontend/vite.config.ts` dev 默认 4000 且代理 8001；本地当前已存在运行中的 workbench 与多个 Vite 进程 | PASS（风险事实） | 源码事实 + 实际执行 `ps` |
| 测试用健康等待实现 | `run_pet_tests.py` 的 `wait_http` 只对 Vite 使用，且接受 `200 <= status < 500`；无后端就绪等待实现 | PASS（仅 Vite 侧） | 源码事实（`run_pet_tests.py:133-146`） |

**结论**：没有专用健康检查端点；真实后端 E2E 的最小就绪方案可复用 TCP + `GET /` 期望 200（需显式校验状态码和页面内容，而不是宽松 `<500`），或后续评估增加 `/health`（本任务不实施）。状态：`FAIL`（无专用端点）/ `PASS`（存在可用间接探针）。

### 3.3 SQLite 初始化、迁移与隔离机制

| 项 | 事实 | 状态 | 依据类型 |
|---|---|---|---|
| 打开方式 | `db.Open(dbPath)`：自动 `MkdirAll(dir)`；`sql.Open("sqlite3", "...?_journal_mode=WAL&_busy_timeout=5000&_foreign_keys=on")`；`SetMaxOpenConns(1)` | PASS（可配置隔离） | 源码事实（`db.go:136-161`） |
| 迁移 | 内嵌 `internal/db/migrations/*.sql`（62 个 SQL 文件），`golang-migrate` 执行 `m.Up()`；存量库基线 `baselineVersion=6`；启动时 `markInterruptedRuns()` 回收中断状态 | PASS（源码事实） | 源码事实（`migrate.go:13-70`、`db.go:152-168`；`internal` 下 62 个 SQL 文件） |
| 关闭 | `DB.Close()` 关闭连接；`main.go` `defer database.Close()` | PASS（正常退出）/ FAIL（无信号优雅退出，SIGTERM 可能跳过 defer，残留 WAL/SHM） | 源码事实（`main.go:70-75`、`db.go:200-203`） |
| Go 测试隔离 | `setupTestServerWith` 使用 `os.MkdirTemp("", "wbdb")`（非 `t.TempDir`，注释说明避免异步日志 goroutine 占用 WAL 导致清理失败），`t.Cleanup` 关闭 DB + `time.Sleep(10ms)` + `RemoveAll`；静态目录 `t.TempDir()`；HTTP 用 `httptest` | PASS（源码事实；清理为尽力而为） | 源码事实（`handler_test.go:24-61`） |
| 后端 API 测试隔离 | `aipet_test.go` 使用独立临时 DB + `httptest.NewServer`，`t.Cleanup` 关闭并删除；测试用户通过 `createUser` 直接写库 + HMAC token | PASS（源码事实） | 源码事实（`aipet_test.go:34-82`、`handler_test.go:64-99`） |
| 共享/默认 DB 污染风险 | 若测试或脚本未覆盖配置，默认使用 `./data/workbench.db` / `./data` / `./logs`；当前仓库已有 320MB 真实数据与日志 | FAIL（隔离风险） | 源码事实 + 实际执行 |
| 临时诊断工具 | `cmd/probeui` 使用 `os.MkdirTemp("", "probeui")` 创建临时 DB/static、创建 `agent/pass123` 测试账号、`config.DefaultConfig()`，但固定监听 `127.0.0.1:18099` 且**无 defer 清理/无退出清理**；`cmd/probedb` 仅临时读取指定 DB（注释称生产库） | FAIL（不可作为可重复测试基础设施） | 源码事实（`cmd/probeui/main.go:17-59`、`cmd/probedb/main.go:3-43`） |

**结论**：SQLite 层本身具备良好隔离基础（任意路径、WAL、单连接、内嵌迁移、临时 DB 测试模式）；缺口是**启动进程层的生命周期/清理**（无优雅退出、固定/全接口绑定、诊断工具无清理）以及**仓库默认路径/外部副作用**需要 harness 强制覆盖。整体状态：`PASS`（DB 层可隔离）/ `FAIL`（缺少统一测试 harness 与进程清理）。

### 3.4 测试用户、认证与数据准备

| 项 | 事实 | 状态 | 依据类型 |
|---|---|---|---|
| 认证机制 | HMAC token（payload `userID:expiry`，`GenerateToken`/`ValidateToken`）；API 读取 `Authorization: Bearer <token>`；组织通过 `X-Org-Id` 头，缺省取默认组织（`AuthMiddleware`） | PASS | 源码事实（`auth.go:71-121, 135-170`） |
| 登录 API | `POST /api/login`，`{account,password}`；`account` 支持邮箱/手机号/用户名；返回 `{token,user{userId,orgId,userName,orgName,role}}`；有 IP 失败限流 | PASS | 源码事实（`server.go:250-315`） |
| 首次初始化 | `POST /api/set-password`：系统无任何用户时允许创建首个 admin（需 `orgId`，返回登录响应）；配置 `auth.admin_setup_token` 时需传 `setupToken`；未配置时首个调用者成为超管（启动日志有警告） | PASS（API 存在）/ FAIL（无引导码时存在初始化窗口，测试须隔离临时 DB） | 源码事实（`server.go:321-420`、`main.go:83-90`） |
| 创建额外用户 | `POST /api/admin/users`（需管理权限）支持 `org/name/email/password/roleId/...`；角色白名单 user/org_admin/admin | PASS | 源码事实（`admin.go:94-190`） |
| 前端登录态存储 | localStorage：`workbench_auth_token`、`workbench-current-user`、`workbench-current-org`、`workbench-current-features`；`authFetch` 附带 `Authorization` 与 `X-Org-Id`（`common.ts:13-16,59-67`）；401 的 `apiCall` 可能触发跳转 `/login` | PASS | 源码事实 |
| Go 测试用户准备 | `createUser`/`createAdminUser`/`createOrgAdminUser` 直接在测试内写库 + `GenerateToken`（包内未导出 helper，不能直接被外部脚本复用） | PASS（测试内可用）/ FAIL（无可复用外部 harness API） | 源码事实（`handler_test.go:64-117`） |
| UI 测试登录态 | 测试脚本通过 `MOCK` 写入伪造 token `'test-token'` 与假 user JSON，并 mock `/api/userinfo`；**不经过真实认证** | PASS（确认 mock 事实）/ FAIL（真实认证 E2E 缺失） | 源码事实 |
| 真实 E2E 数据准备路径 | 可用真实 API 流程：临时空 DB → `POST /api/set-password`（带 setupToken）取 admin token → `POST /api/admin/users` 建用户 → `POST /api/login` 取 token → 注入 localStorage 或驱动登录页；或直接在临时 DB 上做隔离写库（仅测试环境） | PASS（基于 API 可行）/ UNKNOWN（未实际执行） | 源码事实 + 推测 |

---

## 4. 浏览器自动化能力

### 4.1 现有方案：Chrome CDP + Python `websockets`（非 Playwright）

| 项 | 事实 | 状态 | 依据类型 |
|---|---|---|---|
| 浏览器 | 本地 Google Chrome `146.0.7680.80`（`/usr/bin/google-chrome`） | PASS | 实际执行 |
| 自动化方式 | Python 脚本用 `websockets` 连接 Chrome CDP（`--remote-debugging-port`），通过 `Runtime.evaluate`/`Page.navigate`/`Page.addScriptToEvaluateOnNewDocument` 驱动与断言；无 Playwright/Selenium 依赖 | PASS | 源码事实（`test_stage9_2_ui.py`、`r5_ui_common.py`） |
| 浏览器启动/清理 | `run_pet_tests.py` 每测试启动独立 Chrome（无头、`--no-sandbox`、临时 `--user-data-dir`），随机 CDP 端口；结束 `stop_process` 杀进程组（TERM→4s→KILL）并删 profile | PASS | 源码事实（`run_pet_tests.py:290-317, 374-376`） |
| 前端服务 | runner 启动仓库内 Vite，`--host 127.0.0.1 --port <随机> --strictPort`；测试 URL 基于该 Vite 地址 | PASS | 源码事实（`run_pet_tests.py:272-287, 439-445`） |
| 浏览器测试内容 | 9 个 UI 测试驱动真实 Vue App + PetLayer/RuntimeHost，但 `/api/*` 全部由浏览器内 fetch mock 响应；core 测试加载 `pet2d-lab.html` 夹具 | PASS（事实）/ FAIL（非真实后端 E2E） | 源码事实 |
| 结果校验 | 每个测试输出 result JSON（断言总数/失败/console errors/exceptions），runner 对照基线断言数并输出 PASS/FAIL/UNKNOWN/NOT RUN | PASS | 源码事实（`run_pet_tests.py:213-269`） |
| 失败诊断产物 | runner 将 result JSON、Vite log、Chrome log 写入 `tempfile.TemporaryDirectory` 下的临时目录，**正常/异常结束都会随 `with` 块删除**；仅把 stdout/stderr 末尾 20 行拼入失败详情 | FAIL（产物不持久化） | 源码事实（`run_pet_tests.py:435-471, 360-369`） |
| 实际运行验证 | 未运行 `make test-pet`；本机有 `websockets`/Vite/Chrome 满足 README 所列条件 | UNKNOWN（运行结果未验证） | 推测 + 实际执行（版本/依赖检查） |

### 4.2 Playwright / Chromium 现状

| 项 | 事实 | 状态 | 依据类型 |
|---|---|---|---|
| 项目内 Playwright 依赖/配置 | `frontend/package.json`、`pnpm-lock.yaml` 无 `playwright`；未发现 `playwright.config.*`；无 `@playwright/test` | FAIL（项目未采用） | 源码事实 |
| Python Playwright | 未安装（`import playwright` 失败） | FAIL | 实际执行 |
| 全局 Playwright | 全局 npm 存在 `@playwright/cli 0.1.22`；`/root/.cache/ms-playwright` 有 chromium/firefox/webkit 缓存（约 1.7GB） | PASS（本机存在）/ FAIL（非仓库声明、CI 不可移植） | 实际执行 |
| 结论 | 现有浏览器自动化是 **Chrome CDP + Python websockets**，不是 Playwright；本轮不应/未新增测试框架。若未来引入 Playwright 需单独审批依赖与配置，最小方案优先复用现有 CDP runner | PASS（现状结论） | 源码事实 + 实际执行 |

### 4.3 真实后端对接的技术条件

| 条件 | 事实 | 状态 | 依据类型 |
|---|---|---|---|
| 浏览器前端能访问真实后端 | 存在两种可行路径：(1) 构建 `frontend/dist` 后用 Go 二进制同源提供页面 + `/api`（`embed.go`/`static.go`）；(2) Vite dev server 通过 `/api` 代理到 `VITE_API_TARGET`（默认 `http://localhost:8001`） | PASS（条件存在） | 源码事实（`vite.config.ts:56,69-78`、`embed.go`、`static.go`） |
| 现有 UI 测试可不经修改直连真实后端 | **不能**：所有 UI 测试通过 `Page.addScriptToEvaluateOnNewDocument` 强制注入 `MOCK`，拦截 `/api/*` 并写假登录态；没有"禁用 mock"开关 | FAIL | 源码事实（见 §2.3） |
| 需要重新构建前端 | Go 二进制 embed `frontend/dist`（`embed.go:7-10`），而 `frontend/dist` 被 `.gitignore:39` 忽略（`git ls-files` = 0）；fresh clone 必须先构建前端才能编译 Go/运行二进制 | FAIL（流程前置条件必须补齐） | 源码事实 |
| 需要真实认证数据 | UI 测试假 token 无法通过真实 `AuthMiddleware`；真实后端需要先初始化用户并取得真实 token（见 §3.4） | FAIL（当前缺失） | 源码事实 |

---

## 5. CI 现状

### 5.1 现状检查

| 检查项 | 结果 | 状态 | 依据类型 |
|---|---|---|---|
| `.github/workflows` | 不存在 | FAIL | 实际执行 `find` |
| `.gitlab-ci.yml` / `.circleci` / `Jenkinsfile` / `.drone.yml` / `azure-pipelines.yml` / `.travis.yml` | 均不存在 | FAIL | 实际执行 `find` |
| 仓库跟踪的 CI 相关配置 | 仅 `.golangci.yml`（lint 配置），无任何 CI 工作流 | FAIL | 实际执行 `git ls-files` |
| 文档中的 CI/发布 | `docs/04-build-and-release.md` 描述构建与 GitHub Release 发布流程，未发现 CI workflow；`README.md:382` 指向发布文档 | FAIL（无 CI 证据） | 源码事实 |
| 结论 | **当前没有任何 CI 基础设施**；本地测试依赖单机环境（Go/CGO/gcc/Node/pnpm/Python websockets/Chrome） | FAIL | 源码事实 + 实际执行 |

### 5.2 本地测试与 CI 测试环境差异

| 维度 | 本地现状 | CI 现状 | 状态 | 依据类型 |
|---|---|---|---|---|
| CI 运行环境 | 无 CI | 无 CI | FAIL（不存在） | 实际执行 |
| Go/CGO | Go 1.25.0 + gcc 8.5.0 + `CGO_ENABLED=1` 可用；`make test` 需 `sqlite_fts5` tag | 无 CI；若建立 CI，需显式安装 Go 1.25 与 C 编译器并带 tag | UNKNOWN（无对照） | 实际执行 + 源码事实 |
| Node/pnpm/Vite | Node 22.18.0、pnpm 10.32.1、仓库 `node_modules/.bin/vite` 存在 | 无 CI；需安装对应版本并执行 `pnpm install` | UNKNOWN | 实际执行 |
| Python 测试依赖 | Python 3.11.13、`websockets 16.0` 已装；Playwright Python 未装 | 无 CI；`websockets` 非标准库，需显式安装 | UNKNOWN | 实际执行 + 源码事实 |
| 浏览器 | Chrome 146 已装（`/usr/bin/google-chrome`） | 无 CI；README 声明依赖 Chrome/Chromium，无固定版本管理 | UNKNOWN | 源码事实 + 实际执行 |
| 前端 embed | 本地已有 `frontend/dist`（未跟踪） | fresh clone 无 dist，需先 `pnpm build` 才能编译 Go/embed | FAIL（若 CI 未先构建会失败） | 源码事实 |
| 外部配置/密钥 | 本地有 `.env`（被忽略）与真实 `data/`、`logs/`；测试若未隔离可能误触 | CI 应完全不依赖 `.env`/生产数据，用临时配置/DB | FAIL（当前无 CI 隔离配置） | 源码事实 + 实际执行 |

### 5.3 最小化 CI 建设方案（仅建议，未实施，UNKNOWN）

> 本节是建议，不在本任务中新增任何 CI 文件或修改配置。

最小化建议（GitHub Actions 为例，2 个基础 job，后续再加真实 E2E job）：

1. **`go-test` job**
   - 检出代码 → 安装 Go 1.25 → 安装 pnpm/Node（用于构建 `frontend/dist`）→ `cd frontend && pnpm install --frozen-lockfile && pnpm build`（因为 `embed.go` 嵌入 `frontend/dist`，fresh clone 没有构建产物）→ `CGO_ENABLED=1 go test -tags sqlite_fts5 -count=1 ./...`。
   - 需要 runner 具备 gcc/CGO（ubuntu 默认有 gcc；如使用精简镜像需安装）。
2. **`pet-test` job**
   - 安装 Node 22/pnpm、Python 3.11 + `websockets`、Chrome/Chromium；`cd frontend && pnpm install --frozen-lockfile`；运行 `make test-pet`（使用 Vite 开发服务器，不需要预先构建 dist）；失败时上传保留的测试产物（当前 runner 临时产物会被删除，需先做 §7 的产物保留，否则 CI 无法诊断）。
3. **后续 `pet-real-e2e` job（依赖 §7 harness）**
   - 构建 `frontend/dist` + Go 二进制；启动临时配置/临时 DB/随机 loopback 端口后端；运行禁用 fetch mock 的浏览器 E2E；上传失败日志/JSON。
4. 不引入外部数据库/邮件/真实 AI 密钥；测试只使用临时 SQLite、禁用调度/邮件/外部 AI；不缓存 `.env`；可选缓存 pnpm store 以加速。

状态：`UNKNOWN`（方案未实施、未在 CI 环境验证）。

---

## 6. 缺口与风险

> 以下每项均给出状态与依据类型；"源码事实"指由代码结构直接确认，"实际执行"指本次命令观测。

| ID | 缺口 / 风险 | 状态 | 依据类型 | 影响 / 说明 |
|---|---|---|---|---|
| G-01 | 无任何 CI 工作流 | FAIL | 源码事实 + 实际执行 | 无自动回归；本地通过不可证明跨环境可重复 |
| G-02 | 无真实后端浏览器 E2E | FAIL | 源码事实 | 现有 UI 测试全 mock `/api/*`；真实 Go/SQLite 行为仅 Go `httptest` 覆盖，非浏览器端到端 |
| G-03 | UI 测试硬编码 fetch mock 与假登录态（`test-token`） | FAIL | 源码事实 | 无法直接切真实后端；登录/401/真实业务数据路径未端到端验证 |
| G-04 | 缺乏可复用的真实后端测试数据/生命周期 harness | FAIL | 源码事实 | `cmd/probeui` 为固定端口、无清理的临时诊断工具；Go 测试 helper 包内不可复用 |
| G-05 | 无专用健康检查端点 | FAIL | 源码事实 | 只能依赖 `GET /` 200（需 dist）或 TCP；`wait_http` 宽松（<500）不足以保证后端业务就绪 |
| G-06 | `main.go` 绑定 `:port` 全接口，无 loopback 配置 | FAIL | 源码事实 | 测试启动的真实后端暴露非 loopback；需隔离网络/后续最小改动（如 host 配置） |
| G-07 | 默认路径/外部副作用可能污染真实数据 | FAIL | 源码事实 + 实际执行 | 默认 `./data/workbench.db`、`./logs`、`./preview`；仓库 `config.yaml` 默认开启 schedule/email；注意已有真实 `data/`/`logs/` 与运行中进程 |
| G-08 | 进程清理/端口冲突风险 | PASS（风险事实） | 源码事实 + 实际执行 | `free_port` 存在 TOCTOU 窗口；直接调用测试脚本有默认固定 Chrome 端口（9531/9532/9533）；runner 被 SIGKILL/超时强杀时子进程组可能遗留（本机实测残留 Vite 进程 2 个、端口 54563）；`cmd/probeui` 固定 18099 且无清理 |
| G-09 | 失败诊断产物不持久化 | FAIL | 源码事实 | `run_pet_tests.py` 将 result JSON/Vite/Chrome 日志写入临时目录并退出删除；只打印尾部 20 行，长日志/上下文丢失 |
| G-10 | 无优雅信号退出 | FAIL | 源码事实 | `main.go` 无 SIGTERM/SIGINT 处理；数据库 `Close` 依赖 defer 正常返回；强杀可能残留 WAL/SHM（测试临时目录需等待进程退出后清理） |
| G-11 | fresh clone 需先构建 `frontend/dist` | FAIL | 源码事实 | `embed.go` 要求 `frontend/dist`；`.gitignore` 忽略该目录；`go test`/`go build` 前必须 `pnpm build` |
| G-12 | 无前端单元测试框架/脚本 | FAIL | 源码事实 | 仅 `pnpm build` 的 token/type 检查；前端业务逻辑依赖 Python/Chrome 集成测试 |
| G-13 | Playwright 非项目依赖 | FAIL | 源码事实 + 实际执行 | 项目不可移植地依赖全局 Playwright CLI/缓存；现有 infra 实际为 Chrome CDP + Python websockets |
| G-14 | Makefile/README 测试描述陈旧 | FAIL（轻微） | 源码事实 | 注释仍称 legacy 10 测试/470 断言，实际 18 测试/612 断言 |
| G-15 | WAL/临时目录清理为尽力而为 | UNKNOWN | 源码事实 | `setupTestServerWith` 手动 `MkdirTemp` + 10ms 延后删除；测试进程异常终止可能残留 `/tmp/wbdb*`/WAL；未实际验证泄漏 |
| G-16 | 重复运行一致性未实测 | UNKNOWN | 推测 | 测试有 `Math.random` 固定与独立 profile/db 设计，但含 `asyncio.sleep`/固定等待、真实时间逻辑与未运行验证；需 10.1A-2 重复运行确认 |
| G-17 | 完整测试通过率未实测 | UNKNOWN | 推测 | 本次只读盘点未运行 `make test`/`make test-pet`；只验证了入口、环境依赖与 `--list` |
| G-18 | 测试数据准备与鉴权耦合真实 API 签名/初始化窗口 | PASS（API 能力） | 源码事实 | `/api/set-password` 首次初始化在无 `ADMIN_SETUP_TOKEN` 时首个调用者成为超管；隔离临时 DB 下可接受，但 harness 必须设置随机 setupToken/隔离端口避免外部访问 |

### 6.1 数据污染 / 端口冲突 / 遗留进程专项结论

| 风险类别 | 具体来源 | 风险等级/状态 | 依据类型 | 缓解建议（未实施） |
|---|---|---|---|---|
| 数据污染 | 默认 `DB_PATH=./data/workbench.db`、默认 `LOG_DIR=logs`、`STATIC_DIR=./preview`（`config.yaml`/`DefaultConfig`）；若测试直接运行 `./build/workbench` 或 `cmd/workbench` 未覆盖配置，会读写仓库真实数据/日志 | FAIL | 源码事实 + 实际执行（目录存在） | 所有测试必须用临时 config + 临时 DB/static/log 路径，禁止使用默认 `config.yaml` 指向的路径；启动前断言路径位于临时目录 |
| 端口冲突 | 默认 8001/8080、Vite 4000、`cmd/probeui` 18099、直接运行测试脚本默认 Chrome 端口 9531/9532/9533；当前已有残留 Vite（54563）和 workbench 进程 | PASS（风险事实） | 源码事实 + 实际执行 `ps` | 随机空闲端口 + `--strictPort`；进程启动前检查占用；每测试独立端口；异常退出 trap 清理 |
| 遗留进程 | `run_pet_tests.py` 以 `start_new_session=True` 启动子进程并按进程组清理，但依赖正常退出/finally；SIGKILL/CI 超时无 finally；本机观察残留 Vite | PASS（风险事实） | 源码事实 + 实际执行 | 外层 trap 记录 PID/进程组并在 EXIT/INT/TERM 清理；启动后记录子进程 PID 文件；CI 设置 timeout 时保留日志并清理；每轮结束校验无监听进程 |
| 端口 TOCTOU | `free_port()` 先绑定 0 取端口后关闭，再交给 Vite/Chrome 使用，存在极小窗口被抢占 | UNKNOWN（低概率） | 源码事实 | 失败重试或由 runner 持有 socket 直到子进程绑定（或使用可重试启动） |
| 临时文件残留 | `TemporaryDirectory` 正常清理；runner 被强杀时 `pet-tests-*` 目录可能残留；Go 测试手动临时目录异常退出残留；`cmd/probeui` 无清理 | UNKNOWN | 源码事实 + 实际执行（本机存在 `/tmp`? 未验证；存在 `/tmp` 临时目录可能） | 使用固定 artifact 目录策略与启动前/后清理；CI 缓存不包含临时目录 |
| 外部副作用 | 仓库 `config.yaml` 默认 `${SCHEDULE_ENABLED:-true}` 启动 cron，`${EMAIL_ENABLED:-true}` 订阅邮件，`ai.code`/MCP/embedding 按配置可能探测外部；`config.DefaultConfig()` 默认关闭这些但若用仓库配置会开启 | FAIL（隔离注意） | 源码事实 | 测试配置显式 `schedule.enabled=false`、`notify.email.enabled=false`、清空 AI/MCP/embedding 或使用 `config.DefaultConfig()` 并覆盖临时路径；禁止连接生产 SMTP/AI |
| 真实数据泄露 | `.env` 存在、`data/workbench.db` 存在、`logs/preview.log` 存在；测试脚本若读取默认配置/日志可能输出敏感信息 | FAIL（风险） | 实际执行 + 源码事实 | 测试产物不打包真实日志/DB；使用临时目录；不将 `.env` 带入 CI |

---

## 7. 推荐的最小实施方案（仅设计建议，未实施）

> 状态均为 `UNKNOWN`（未实施、未验证）。不新增任何文件、依赖或 CI 配置；以下供 10.1A-2 决策/实施参考，可能涉及最小测试代码/启动参数变更，需另行批准。

### 7.1 核心原则：独立环境、自动清理、失败可诊断、结果可重复

1. **完全临时运行根**：每次运行创建唯一临时根目录（含 `<tmp>/config.yaml`、`<tmp>/data/test.db`、`<tmp>/static`、`<tmp>/logs`、`<tmp>/artifacts`、`<tmp>/profile-*`），所有路径显式写入临时配置；启动前断言没有任何路径指向仓库 `data/`、`logs/`、`preview/`、`.env`。
2. **随机 loopback 端口 + 显式就绪检查**：用临时配置指定随机空闲端口（避免 8001/8080/18099/4000 及残留进程）；启动后轮询 `GET /` 期望 HTTP 200（或未来最小 `server.host` 改动后绑定 `127.0.0.1`）；失败立即 dump 服务端 stdout/stderr 日志。当前 `main.go` 绑定 `:port`，建议 10.1A-2 评估增加 `server.host`（默认保持兼容）或至少只在已隔离的测试容器/主机上运行，并在验收中记录该约束。
3. **强制关闭外部副作用**：使用 `config.DefaultConfig()` 等价的最小配置（或显式配置 `schedule.enabled=false`、`notify.email.enabled=false`、无 MCP、无 AI embedding/chat 外部调用、`server.process_data` 用临时目录）；不加载仓库 `.env` 与 `config.yaml` 的非测试配置。
4. **自动清理（含异常）**：外层测试脚本注册 `try/finally` + `SIGINT`/`SIGTERM`/`EXIT` trap；以进程组启动 Go server/Vite/Chrome；先 TERM 等待退出、超时再 KILL；确认进程结束后再删除临时根目录；记录启动 PID/端口到 artifact 目录供排障；结束后断言目标端口无监听。
5. **失败可诊断**：保留失败运行的 `artifacts`（Go server stdout/stderr、Vite log、Chrome stderr、每个测试 result JSON、CDP/console 错误、失败断言详情）；成功时可清理或按策略保留摘要；失败时打印 artifacts 路径，不依赖 stdout 尾部 20 行。
6. **结果可重复**：每个测试使用独立浏览器 profile/localStorage 与独立 DB；时间/随机使用确定性测试钩子（沿用现有 `Math.random` 固定与 fake clock 思路）；等待使用条件轮询+超时而非长 `sleep`；CI 中 `go test -count=1`；至少重复运行 2 次验证无状态污染/端口残留。

### 7.2 真实后端 E2E 最小 harness 建议（未实施）

1. **构建**：CI/脚本先执行 `pnpm --dir frontend install --frozen-lockfile && pnpm --dir frontend build`（产物写 `frontend/dist`，或构建后复制到临时目录；注意 `embed` 编译时嵌入）；再 `CGO_ENABLED=1 go build -tags sqlite_fts5 -o <tmp>/workbench ./cmd/workbench`。构建产物不落仓库跟踪路径或清理临时产物。
2. **启动**：用临时 config（随机 loopback/端口（若支持 host 则 `127.0.0.1`；否则记录当前全接口限制并依赖隔离）、临时 DB/static/log、`schedule`/`email` 关闭、AI/MCP 关闭）启动 Go 二进制；记录 PID/端口/日志；等待 `GET /` 200。
3. **认证/造数**：在空临时 DB 上：
   - `POST /api/set-password`（携带随机 `setupToken`，配置 `auth.admin_setup_token` 一致）创建首个 admin 并取得 token/user；
   - 如需普通用户，用 admin token 调 `POST /api/admin/users` 创建，再 `POST /api/login` 验证登录并取真实 token；
   - 将真实 token/user 通过 CDP `Page.addScriptToEvaluateOnNewDocument` 在页面加载前写入 `workbench_auth_token`/`workbench-current-user`/`workbench-current-org`，或驱动真实登录页；**不使用 `test-token`**。
4. **浏览器测试**：复用现有 `run_pet_tests.py` 的 Chrome CDP/Python websockets 模式与结果校验；新增/改造测试模式允许**禁用 `MOCK`**（不注入 fetch mock、不覆盖 `/api/*`），页面加载真实 Go 后端页面（同源二进制）或 Vite + `VITE_API_TARGET` 指向临时后端；测试断言真实 `/api/pet/think`、`/api/userinfo` 等响应并验证无 console error/异常。
5. **清理**：测试结束/失败/超时后按 §7.1 清理；删除临时 DB/static/log/profile；保留失败 artifacts。
6. **不引入新框架**：优先复用现有 Python+Chrome CDP+websockets 与现有 `run_pet_tests.py` 结构；如未来确有需求再评估 Playwright，但必须作为项目依赖与 CI 明确管理，不能依赖本机全局 CLI/缓存。

### 7.3 最小 CI 方案（未实施，见 §5.3）

- 先建 2 个基础 job（Go 测试 + 桌宠现有测试），再在 harness 完成后加真实后端 E2E job；所有 job 使用临时 DB、无真实密钥/外网依赖；失败上传 artifacts；Go job 先构建 `frontend/dist`。
- 状态：`UNKNOWN`（建议，未新增 CI 文件，未验证）。

### 7.4 补齐优先级

| 优先级 | 补齐项 | 状态（当前） | 说明 |
|---|---|---|---|
| P0 | 真实后端 E2E harness（临时配置/DB/部署启动/清理） | FAIL（缺失） | 10.1A 目标核心 |
| P0 | 禁用 UI 测试 mock 的真实后端模式 + 真实认证/造数 | FAIL（缺失） | 现有 UI 测试无法直连真实后端 |
| P0 | 失败 artifacts 持久化 + 进程组/信号清理 | FAIL（部分） | 当前运行失败难诊断且可能残留进程 |
| P1 | 最小 CI（Go + 桌宠测试，后加 E2E） | FAIL（缺失） | 无 CI 无法自动回归 |
| P1 | 测试隔离防误触真实数据/外部副作用 | FAIL（需 harness 强制） | 使用临时配置、关闭 schedule/email/AI |
| P2 | 最小 `server.host` loopback 绑定/专用健康端点 | FAIL（缺失） | 可在 10.1A-2 评估最小改动；本轮不实施 |
| P2 | 文档/注释与测试清单同步（Makefile/README） | FAIL（轻微） | 18 测试/612 断言与旧描述不一致 |

---

## 8. Mermaid 测试架构图

```mermaid
flowchart TB
  subgraph CI["CI 现状与最小规划（当前无 CI 文件，UNKNOWN）"]
    J1["go-test<br/>Go 1.25 + CGO + sqlite_fts5"]
    J2["pet-suite<br/>Chrome CDP + Python websockets"]
    J3["pet-real-e2e（规划）<br/>真实 Go 后端浏览器 E2E"]
  end
  subgraph CURRENT["当前已实现（源码事实）"]
    GO["Go 测试 101 文件 / 432 Test 函数<br/>httptest + 临时 SQLite"]
    RUN["run_pet_tests.py<br/>18 测试 / 612 断言"]
    VITE["Vite 127.0.0.1 随机端口<br/>--strictPort"]
    CHROME["Chrome headless CDP<br/>每测试独立临时 profile"]
    MOCK["浏览器内 fetch mock<br/>fake localStorage token"]
    LAB["pet2d-lab.html<br/>core 夹具"]
    PROBE["cmd/probeui<br/>临时 DB/static/测试账号<br/>固定 18099 无清理（诊断用）"]
  end
  subgraph PLANNED["10.1A-2 建议补齐（未实施，UNKNOWN）"]
    HARNESS["真实后端 E2E harness<br/>临时目录 + 随机端口 + 信号清理"]
    CFG["临时 config.yaml<br/>临时 DB/static/log<br/>schedule/email/AI 关闭"]
    BIN["Go 二进制<br/>embed frontend/dist<br/>GET / 200 就绪"]
    SEED["API 造数<br/>set-password -> admin/users -> login"]
    E2E["真实后端浏览器测试<br/>禁用 fetch mock<br/>真实 token"]
    ART["失败诊断产物保留<br/>日志/result JSON"]
  end

  CI --> J1
  CI --> J2
  CI --> J3
  J1 --> GO
  J2 --> RUN
  RUN --> VITE
  RUN --> CHROME
  CHROME --> MOCK
  CHROME --> LAB
  J3 --> HARNESS
  HARNESS --> CFG
  HARNESS --> BIN
  HARNESS --> SEED
  HARNESS --> E2E
  HARNESS --> ART
  E2E --> CHROME
  E2E --> BIN
```

图示区分：`CURRENT` 为当前源码事实；`CI` 为当前缺失、§5.3 为建议；`PLANNED` 为未实施建议。当前 UI 测试路径经过 `VITE -> CHROME -> MOCK`，不经过 `BIN/GO`；真实 E2E 建议路径将 `CHROME` 指向真实 `BIN` 并通过 `SEED` 获得真实登录态。

---

## 9. Git 工作区状态

检查命令：`git status --porcelain=v1`、`git log -1`、`git branch --show-current`。

- `HEAD`：`9bb61b3`（`feat(pet): 完成阶段 9.2B 2D 桌宠与按需快照刷新验收`，2026-12-17 17:56:06 +0800），分支 `main`。
- 调查开始时工作区仅 2 个未跟踪文件：
  - `?? frontend/src/pet2d/docs/STAGE10_PRODUCT_AND_ARCHITECTURE_ROADMAP.md`
  - `?? frontend/src/pet2d/docs/STAGE10_ROADMAP_FINAL_REVIEW_REPORT.md`
- 本次仅新增本报告：`frontend/src/pet2d/docs/STAGE10_1A_1_TEST_INFRASTRUCTURE_INVESTIGATION.md`（未跟踪）。
- 无已跟踪文件修改；未修改任何源码/测试/配置/依赖/其他文档/数据库；未执行 `git add`、`git commit`、`git push`；未部署；未开始 10.1A-2。
- 说明：上述检查基于本次只读命令；未对运行中的 `./build/workbench` 或数据库进行任何操作。完整测试通过率与长期重复性仍为 `UNKNOWN`，需后续 10.1A-2 在获得授权后实测。
