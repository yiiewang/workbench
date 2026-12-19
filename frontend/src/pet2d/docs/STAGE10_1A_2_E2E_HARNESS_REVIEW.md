# 阶段 10.1A-2：E2E Harness 设计独立审查报告

> 文档类型：只读独立审查报告（仅新增本文件）。
> 日期：2026-12-17。
> 项目路径：`/data/workspace/tmp/workbench`。
> 审查目标：`frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_DESIGN.md`（599 行）。
> 约束遵守：未修改设计报告、源码、测试、配置、依赖或 CI 文件；未启动/停止服务；未访问任何数据库；未安装依赖；未执行 Git add/commit/push；未部署；未开始 10.1A-3。
> 标记约定：`PASS` = 已确认存在/满足；`FAIL` = 已确认缺失/不满足/存在阻断或明确设计缺陷；`UNKNOWN` = 无法由当前源码证明、未实际执行或属实施假设。依据类型区分 `源码事实` / `实际执行` / `设计决策` / `实施假设（推测）`。

---

## 0. 审查方法、证据与限制

### 0.1 实际检查

1. 通读设计报告全文（§0–§15）。
2. 对照当前源码核对关键安全/行为声明：
   - 后端入口与配置：`cmd/workbench/main.go`、`internal/config/config.go`、`config.yaml`、`internal/server/server.go`、`routes.go`、`auth.go`、`static.go`、`codes.go`、`middleware.go`、`aipet.go`、`ai.go`、`internal/notify/email.go`、`internal/db/users.go`、`db.go`、`migrate.go`、`secrets.go`、`embed.go`、`.gitignore`。
   - 前端/测试：`frontend/vite.config.ts`、`frontend/src/App.vue`、`frontend/src/components/pet/PetLayer.vue`、`frontend/tests/pet/**`（含默认端口、Chrome/Vite 启停、mock 注入）、`frontend/dist` 中 DEV hook 静态检索。
3. 只读执行：`git status`、`git log`、文件检索与源码计数；**未运行任何服务/测试/数据库查询**。
4. Mermaid：静态检查设计报告围栏闭合与语法结构（环境无 `mermaid`/`mmdc`，未做渲染器解析，渲染级验证为 UNKNOWN）。

### 0.2 审查限制

- 本报告审查的是设计文档与当前源码一致性/安全性，不验证未来 10.1A-3 的实现。
- 设计中被标注"设计覆盖 PASS"的安全项，仅表示设计文本中已有对应机制；**是否已实现一律 UNKNOWN，不得视为已满足**。
- 未实际执行设计中的任何启动/清理/认证流程；所有运行时保证按设计内容与源码可能性判断。

---

## 1. 六个领域逐项审查结论

| # | 领域 | 结论 | 摘要 |
|---|---|---|---|
| 1 | 实例归属与健康探测 | **FAIL** | `setupToken` 不能可靠证明实例归属；`POST /api/set-password` 在归属未证明前作为探针可能写入其他空用户 Workbench 实例的真实 DB；存在端口 TOCTOU 与误连风险。需要独立 instance nonce/只读身份探针或可靠的 `GET` 身份验证，并把 read-only readiness 与 mutating 初始化分离（阻断项 B-01）。 |
| 2 | 初始化与认证安全 | **FAIL** | 真实登录/临时 DB 方向正确，但 `setupToken` 并非一次性/限时，且 `HasAnyUser` 检查与创建不是原子事务；设计"ADMIN_SETUP_TOKEN 防止并发抢先/强归属证明"的表述超出源码事实；初始化接口本身无速率限制（随机高熵可缓解但需明确）。需修正安全声明与调用顺序（B-01/B-04）。 |
| 3 | 进程与资源隔离 | **FAIL** | `cwd=runRoot`、环境清洗、PGID、TERM→KILL→wait 方向正确，但存在：Vite/其他子进程缺少可验证 runId 标记、`HOME`/临时配置缺失回退可写到 `~/.local/state/workbench`、实际访问日志名为 `preview.log` 而设计写 `access.log`、PGID 无法覆盖脱离会话子进程、Harness 被 SIGKILL 时清理依赖外部（B-02/B-03）。 |
| 4 | AI 与外部副作用隔离 | **PASS** | `AI_MODE=off` 在真实 `/api/pet/think` 路径有源码级短路（未配置 gateway 返回 503/50301，无上游请求）；临时配置可关闭 schedule/email/MCP/code/embedding，且源码 `DefaultConfig` 这些默认关闭、`SubscribeEmailNotifier` 在 disabled 时直接返回。需注意 config 合并/缺失回退与 local-stub loopback 强校验细节（见 §4）。 |
| 5 | Mode A / Mode B 边界 | **FAIL** | DEV 钩子仅 `import.meta.env.DEV` 且有现有 dist 检索证据（PASS）；但设计称"Mode A 无需先构建 dist"与 `embed.go` 要求矛盾（Go 二进制编译必须 `frontend/dist`），§4.3 将后端就绪检查 `GET /` 误注为 Mode A 由 Vite 提供；Mode B 仅说"少量 smoke"未给出明确用例/验收范围；执行时序图把 Mode A 浏览器请求画成直接 `C->>B` 而非经 Vite 代理（B-02/B-05）。 |
| 6 | CI 与构建依赖 | **PASS** | 三个独立 job、Go embed 先构建前端、无新浏览器框架、缓存不缓存 runRoot/DB 等方向正确；但 E2E job 依赖策略（"可并行或依赖成功/PR 可选主干必跑待定"）需明确为不阻塞基础 job；缓存 dist 的表述略含糊；失败产物脱敏/CI 退出清理仍是实施假设（非阻断，见 §6）。 |

---

## 2. 实例归属与认证安全分析

### 2.1 审查项逐条结论

| 审查问题 | 结论 | 依据类型 | 分析 |
|---|---|---|---|
| 随机端口能否可靠避免命中其他服务？ | **FAIL** | 源码事实 + 设计审查 | 设计采用"OS 分配随机端口"，但未给出端口释放后至 Go 子进程 bind 之间的竞争处理（TOCTOU）。更关键的是 `main.go` 当前绑定 `:port` 全接口且不支持 loopback（设计已标 FAIL）；若子进程 bind 失败但尚未退出，或端口被另一服务占用，`TCP`/`GET /`/`GET /api/userinfo` 可能命中已存在的服务。需 loopback 绑定 + 归属证明 + bind 失败重试。 |
| TCP + `GET /` 200 + `GET /api/userinfo` 401/40102 是否足以证明归属？ | **FAIL** | 源码事实 | 这些响应不是实例唯一身份：`/` 只是公开入口（`static.go:143-181`；Vite dev 也可返回 200），未登录 `GET /api/userinfo` 仅证明有一个符合鉴权中间件的服务（code 40102 可在任何 Workbench 返回）。且设计 §4.3 第 3 行把 Mode A 的 `GET /` 说明为"由 Vite 提供"，与正在探测后端端口相矛盾（见 B-02）。 |
| `setupToken` 能否作为强归属证明？ | **FAIL** | 源码事实 | **`POST /api/set-password` 只在 `cfg.Auth.AdminSetupToken != ""` 时校验 `setupToken`**（`internal/server/server.go:388-394`）。若端口命中另一台尚未配置 `admin_setup_token` 且 `users` 为空的 Workbench（如刚启动的本地/开发实例），服务端会忽略任意 `setupToken` 并把首个调用者创建为超管（`server.go:378-419`；`main.go:83-90` 警告该窗口）。因此"其他 Workbench 不会接受随机 token"的断言（设计 §4.3 第 264 行、§9 第 419 行、§13 AC-03）**不成立**，可能向真实实例写入管理员数据，属于阻断项。 |
| 是否存在端口释放/重新绑定竞争窗口？ | **FAIL** | 源码事实 + 设计审查 | 设计使用 OS 分配端口（`bind(0)` 后释放再交给子进程）但未定义竞态处理；子进程可能在端口被抢占时 bind 失败。虽然设计检查进程存活/退出码，但在子进程退出前存在短暂窗口，期间 HTTP 可能由外来服务响应；需要：①保留/重试机制（失败关闭并换端口重试，限定次数）；②先做**只读身份探针**（instance nonce）或 OS 监听者归属验证；③确认前绝不发送任何 POST。 |
| 是否需要独立 instance nonce 或其他最小身份标记？ | **PASS（结论：需要）** | 设计审查 + 源码事实 | 仅靠现有端点/`setupToken` 不足。建议在 Phase 0 的最小测试后门变更中一并增加**只读 instance nonce**（如测试专用配置字段 `server.test_instance_nonce`，仅当非空时在 `/` 响应头或只读 `/__e2e/identity` 返回 `{nonce, pid, port}`；生产默认关闭；或使用编译 tag 的测试开关）。设计 §4.3 第 266 行只是把它列为"可选/UNKNOWN"，应提升为**默认必需**（或改用 OS 级监听者归属验证并证明其可靠性）。 |
| 探测过程是否会意外创建真实业务数据？ | **FAIL** | 源码事实 | 设计把 `POST /api/set-password` 放在 readiness 步骤 5（设计 §4.3 第 261 行；启动时序图第 447 行），这是一次写操作。虽然在自有临时 DB 中创建测试 admin 是预期行为，但在归属未证明时（端口命中外来空用户实例）会向真实 DB 创建 admin/数据。必须把 **只读 readiness** 与**写初始化**严格分开，在 instance nonce/归属验证通过后才允许首次 `POST /api/set-password`。 |

### 2.2 初始化与登录安全

| 检查项 | 结论 | 依据类型 | 事实/风险 |
|---|---|---|---|
| `setupToken` 是否随机、一次性、限时？ | **FAIL（源码层面：非一次性/无限时）** | 源码事实 | 设计生成 32+ 字节随机 token（设计决策，方向正确）；但服务端无过期时间、无一次性消费语义，只靠"系统已有用户则拒绝新建首个 admin"（`server.go:378-387`）。在同一次运行中只调用一次即可；但设计不应声称服务端有一次/限时保障。建议使用密码学安全随机 hex、临时配置权限 0600 且绝不输出到日志/artifact。 |
| 初始化接口是否存在竞争/重放/未授权调用风险？ | **FAIL（存在 check-then-act 竞争）** | 源码事实 | `handleSetPassword` 依次执行 `FindUserByEmail` → `HasAnyUser` → `EnsureOrg` → `UpsertUserWithEmail`（`server.go:348-419`），这些是分开的数据库调用；`db.Open` 虽 `SetMaxOpenConns(1)` 只串行化单条 SQL，不构成跨语句事务。两个并发请求理论上都可读到"无用户"后分别创建管理员（不同 email/name）。`/api/set-password` 无应用层限流（仅 login 有 IP 限流，`middleware.go:114-137`）；虽随机高熵 token 且本地 loopback 降低风险，但设计 §5.2 第 311 行"ADMIN_SETUP_TOKEN 防止并发抢先"不准确。建议 harness 在归属证明后只发单次初始化请求并对其结果做终态断言；如需更强服务端保证，可在后续单独评审事务化初始化（本审查不实施）。 |
| 测试管理员和真实 token 是否严格限定在临时数据库？ | **PASS（设计方向）** | 源码事实 | 临时 DB + `LoadOrCreateSecret` 将 token secret 存入 `app_secrets`（临时 DB）或迁移 temp static 下 `.token_secret`（`secrets.go:13-42`；`main.go:78`），不触碰其他 DB；前提是路径/归属校验生效（B-01/B-02）。 |
| 登录、用户创建、测试数据清理是否具备完整失败处理？ | **UNKNOWN（实施假设）/ FAIL（设计未详述部分）** | 设计审查 | 设计整体要求失败清理，但 §5.1/§5.2 未逐项定义初始化/造数中途失败的精确清理顺序与残留检查；依赖 §7 通用清理。建议明确：任何造数步骤失败立即触发同一 `cleanup()`（杀进程、删除 runRoot），失败 artifacts 只保留脱敏摘要；禁止在部分失败后继续。 |
| 测试是否可能访问现有 Workbench 实例？ | **FAIL（阻断风险）** | 源码事实 | ①当前 `main.go` 全接口绑定；②端口归属证明依赖 `setupToken` 的假设在未配置 token 的外来空实例上失效；③现有测试脚本有固定默认 Chrome/Base 端口（`9531/9532/9533/4022`，如 `stage9_2/test_stage9_2_ui.py:5-6`、`r4` 同、`r5_ui_common.py:259-261`），设计未要求改造为缺参即失败关闭（fail-closed）；若误直接运行或参数缺失可能访问固定本地服务。需在实施前补齐 fail-closed 参数校验、instance nonce、loopback 绑定及显式拒绝已有服务。 |

---

## 3. 进程隔离和清理分析

| 检查项 | 结论 | 依据类型 | 分析 |
|---|---|---|---|
| `cwd=runRoot` 是否充分？ | **PASS（方向）/ FAIL（补充项）** | 源码事实 | `cwd=runRoot` 可防相对路径落入仓库根，但 `config.Load` 在配置文件缺失时返回 `DefaultConfig()`（`config.go:383-389`），其默认 `logging.dir` 为 `~/.local/state/workbench`（`config.go:342-345`），`config.ResolvePath` 会把 `~` 展开到真实 `$HOME`（`config.go:624-631`）；若临时 config 缺失/生成失败/未包含 log 字段，日志会写到 `~/...` 而非 runRoot。需：断言临时 config 存在且解析成功；为后端子进程设置 `HOME=<runRoot>/home`（或等价）并在启动后校验日志 `log_file`/`db` 位于 runRoot。 |
| 环境变量清洗是否充分？ | **UNKNOWN / 需补充** | 设计审查 | 设计 §3.2 列出移除 `AI_*`/`SMTP_*`/`EMAIL_*`/`MCP_*`/密钥/`PORT`/`DB_PATH`/`STATIC_DIR`/`LOG_DIR`/`SCHEDULE_ENABLED`/`EMAIL_ENABLED`/`ADMIN_SETUP_TOKEN`；未明确处理 `HOME`、`XDG_*`、`HTTP_PROXY/HTTPS_PROXY/ALL_PROXY/NO_PROXY`、`WB_E2E_*` 等。Go `aiClient` 使用自定义 `http.Transport`（未设置 Proxy，`internal/server/ai.go:193-200`），因此 AI 上游不会走代理环境变量（源码事实，降低风险）；但浏览器/Node/Vite 子进程及未来代码仍建议清洗代理与 HOME/XDG。 |
| 配置中的所有文件路径是否都被隔离？ | **FAIL（部分）** | 源码事实 | DB/static/log 主体被设计隔离；但存在：①默认 `logging.dir` 的 `~` 回退（上条）；②设计 §3.1/§7.2 期望 `logs/access.log`，实际 `main.go:92` 使用 `logs/preview.log` 作为 `server.New` 访问日志，诊断产物路径与实际不符；③`main.go` 依赖 `staticDir` 下 `.token_secret` 旧迁移路径（临时 static 下，安全）；④`server.New` 在 temp static 下创建 `_admin`、过程数据等（`process_data.go` 基于 `serDirAbs`），在 static 位于 runRoot 时安全。 |
| SQLite 主文件、WAL、SHM、日志和静态文件是否全部位于 runRoot？ | **PASS（设计）/ UNKNOWN（实现）** | 源码事实 + 设计审查 | `db.Open` 的 WAL/SHM 与 DB 同目录（`db.go:146-150`），临时 config 指向 `<runRoot>/data/test.db`；日志/static 由临时 config 指向 runRoot；但需修复上一条回退/文件名问题并在预检断言所有生成路径。 |
| 随机端口和进程组管理是否存在竞态？ | **FAIL（端口 TOCTOU）/ UNKNOWN（PGID）** | 源码事实 + 设计审查 | 端口选择存在 TOCTOU（见 §2）；PGID `start_new_session` 覆盖同组子进程，但若子进程调用 setsid 脱离会话/或被外部拉起则无法由 `killpg` 覆盖；Chrome/Vite 子进程通常同组但未证明。设计需记录直接子进程 PID/PGID、失败重试与残留检测，不宜承诺 100% 覆盖。 |
| TERM → KILL → wait 是否覆盖异常退出？ | **PASS（设计框架）/ UNKNOWN（真实覆盖）** | 设计审查 | 设计定义 `finally`+trap+TERM→等待→KILL→wait+残留检测，方向正确；但 `SIGKILL` Harness 自身无法执行任何 Python 清理；设计依赖 CI timeout/cancel 或下次启动 stale cleanup，存在时间窗口（期间残留进程占用资源/端口）。需明确标注"harness 被外部 SIGKILL 后立即残留保证 = UNKNOWN"，依赖 CI 平台销毁或外部 supervisor 清理。 |
| 子进程脱离进程组时是否存在残留风险？ | **UNKNOWN** | 设计审查 | 进程组无法自动捕获 daemonize/`setsid` 的孙进程；Go 后端当前未见 spawn 子进程逻辑，但 Chrome/Vite/未来 AI stub 可能派生 helper。建议记录并检查进程树（`/proc` 后代）、优先容器/临时 VM 级隔离；至少将"脱离进程组"列为残余风险并做残留扫描。 |
| 清理操作是否可能误杀长期运行的 Workbench/Vite？ | **PASS（规则方向）/ FAIL（标记缺口）** | 源码事实 + 设计审查 | 设计明确禁止 `pkill workbench/chrome/vite`、禁止按端口杀，要求匹配 runId/configPath（设计 §4.2 第 249 行、§4.5 第 282 行），规则方向 PASS。但存在实现缺口：**Vite 子进程的既有命令行仅包含 `vite --host --port --strictPort`（`run_pet_tests.py:274-281`），不含 runRoot/configPath**；Chrome 的命令行含 `--user-data-dir=<runRoot>`、Go 含 `-config <runRoot>/config.yaml`，但 Vite/AI stub 若未加标记，stale 清理无法安全识别（可能残留或需要放宽匹配导致误杀风险）。必须在所有子进程环境设置唯一 `WB_E2E_RUN_ID=<runId>`（并在 `/proc/<pid>/environ` 校验，或给进程加含 runRoot 的参数/脚本路径），且匹配 PID starttime 防复用；否则清理安全声明不成立。 |

---

## 4. AI 与外部副作用隔离分析

| 检查项 | 结论 | 依据类型 | 分析 |
|---|---|---|---|
| `AI_MODE=off` 是否从真实后端请求路径保证不访问上游？ | **PASS** | 源码事实 | `handlePetThink` 在调用上游前执行 `gw, configured := s.cfg.AI.Chat.DefaultGateway(); if !configured { 503 CodeAINotConfigured }`（`internal/server/aipet.go:196-200`）；`ChatGateway.Enabled()` 要求 `APIKey` 与 `BaseURL` 均非空（`config.go:214-217`）；`DefaultConfig` 的默认网关 `APIKey` 为空（`config.go:346-356`），且设计临时配置 `gateways: []`/无可用网关；因此默认/关闭模式下 `/api/pet/think` 返回 503/50301，不会发起上游请求（旁路 `aiClient` 见 `ai.go:193-200`，无 Proxy 环境变量放大风险）。前端 `aiEnabled` 默认 false（`PetLayer.vue:121-124`），即使测试开启 `aiEnabled`，请求也命中 503 后本地回退。 |
| schedule、email、AI、其他后台任务是否均有明确关闭依据？ | **PASS（源码事实）/ 需防默认合并** | 源码事实 | `DefaultConfig` 中 `Schedule.Enabled=false`、`Notify.Email.Enabled=false`、`AI.Code.Enabled=false`、Embedding 空、MCP 默认空；`server.New` 仅按配置启用：`SubscribeEmailNotifier` 在 `!cfg.Enabled` 直接 `return nil`（`notify/email.go:68-73`）；`schedule.Enabled` 关闭时不启动调度器（`server.go:108-169`）；`normalizeLegacyTargets`/`purgeAuditLogs`/`purgeProcessData` 只作用于临时 DB/temp static。注意 `mergeConfig` 对 `Schedule.Enabled`/`Notify.Email.Enabled` 只在源为 true 时覆盖（`config.go:494-496,521-523`），**无法把默认 true 降回 false**；当前 `DefaultConfig` 为 false 所以安全，但若未来默认值变化或误用仓库 `config.yaml`（其 `${SCHEDULE_ENABLED:-true}`/`${EMAIL_ENABLED:-true}`）会开启。设计的启动日志断言（无 scheduler/email 日志）是必要的兜底，建议在 Phase 0/1 固定该断言并防止读取仓库配置。 |
| local-stub 是否只能绑定 loopback？ | **UNKNOWN（设计意图明确，实施保障未定义）** | 设计审查 | 设计写"仅绑定 127.0.0.1:<randomPort>"且配置 gateway `base_url=http://127.0.0.1:<stubPort>/...`（§5.3 第 322 行），但未规定 harness 必须**解析并断言有效 gateway URL 的 host 精确为 127.0.0.1 且端口等于已启动 stub 端口**，也未定义 stub 启动失败/端口冲突/被抢占时的校验；应加入 preflight 强校验（拒绝任何非 127.0.0.1 gateway；stub 进程 PID/端口归属验证；禁止重定向跟随或外部 URL）。Go `aiClient` 无代理（源码事实）降低外泄风险，但配置错误仍可能指向外部地址；必须由 harness 断言而非仅文档约定。 |
| 是否能证明测试过程中不会产生真实 AI 费用或外部副作用？ | **PASS（off 模式）/ UNKNOWN（整体含 stub）** | 源码事实 + 设计审查 | off 模式由源码短路保证无 AI 上游；schedule/email 关闭由源码+配置保证；但整体证明还依赖 `HOME`/配置存在性、错误端口归属、local-stub URL 断言、Chrome 背景网络（headless 仍可能尝试后台网络，现有 Chrome flags 未禁用 background networking，建议添加 `--disable-background-networking --disable-component-update --disable-sync` 等或网络隔离）与 Vite 外部行为；在实现与验收完成前，整体外部副作用保证为 UNKNOWN。 |

---

## 5. Mode A / Mode B 边界分析

| 检查项 | 结论 | 依据类型 | 分析 |
|---|---|---|---|
| Mode A 的 DEV 钩子是否不会进入生产构建？ | **PASS** | 源码事实 + 实际执行 | `window.__petRuntime` 仅在 `App.vue:31-61` 的 `import.meta.env.DEV` 分支；`window.__petAI`/`__petWorldMove` 仅在 `PetLayer.vue:410,823,1862` 的 DEV 分支；对现有 `frontend/dist` 的静态检索未发现 `__petRuntime`/`__petWorldMove`/`__petAI` 字符串（实际执行；注：dist 可能对应某次构建，实施时仍应把"构建后 grep 无 DEV hook"纳入 Mode B 构建验收）。 |
| Vite 代理是否确实指向本次启动的 Go 后端？ | **PASS（机制）/ UNKNOWN（实现校验）** | 源码事实 + 设计审查 | `vite.config.ts:56` 读取 `process.env.VITE_API_TARGET || 'http://localhost:8001'`，代理 `/api` 到 target（`:69-78`）；设计 §3.2 明确内部设置 `VITE_API_TARGET=http://127.0.0.1:<backendPort>` 且不继承外部值——机制可行。但需确保：①启动前删除继承的 `VITE_API_TARGET`/`PORT`；②Vite 必须是本次新建子进程（现有残留 Vite 进程证明可能复用/端口占用；需校验 PID/随机端口/`--strictPort`）；③设计未定义 Vite 启动 readiness/超时/失败诊断（应复用 `run_pet_tests.py:start_vite` 的 `GET /` 等待逻辑并验证 Vite 进程 PID/端口）。 |
| Mode B 是否真正验证 Go embedded dist 的同源访问？ | **PASS（设计方向）/ UNKNOWN（用例范围）** | 源码事实 + 设计审查 | `embed.go:10` 嵌入 `frontend/dist`，`static.go:75-99,143-181` 同源服务 `/` 与 `/assets/*`，Go 二进制可同时服务页面与 `/api`；设计 Mode B 指向 `http://127.0.0.1:<backendPort>` 同源请求，方向正确。但未列出 Mode B 的具体 smoke 用例/断言（仅"少量 smoke"），无法判定"真正验证"了哪些路径；需要明确最小用例清单与验收标准（B-05）。 |
| 两种模式是否有明确、独立的验收范围？ | **FAIL（设计缺口）** | 设计审查 | §2.3/§6.1 仅描述 Mode A 为主复用 UI 测试、Mode B small smoke，但 §13 验收表没有区分 Mode A 与 Mode B 的独立用例集合/通过标准；也未说明哪些现有测试映射到哪个模式。需补充模式—测试映射与各自 PASS 判据，避免 Mode B 变成空泛 smoke 或与 Mode A 重复。 |
| 是否存在重复测试或不必要的环境复杂度？ | **UNKNOWN（需约束）** | 设计审查 | Mode A（Vite dev + proxy + real Go）与 Mode B（embedded Go）共享同一真实后端与临时环境，若两套都跑完整 18 项会重复且维护成本高；设计已说 Mode B 少量 smoke，方向可接受，但必须明确 Mode B 仅覆盖"生产 embed/同源/无 DEV hook"独有风险，其余由 Mode A 覆盖。此外 Mode A 仍必须构建 `frontend/dist` 才能 `go build`（**设计 §4.1 第 233 行"Mode A 无需先构建 dist"与 `embed.go:10` 冲突**，会导致 fresh clone/CI 构建失败）；需修正构建顺序为两种模式都先 `pnpm build`（或明确使用预先构建且可验证的 dist）。 |
| 后端 readiness 的 `GET /` 说明是否与模式一致？ | **FAIL** | 源码事实 | 设计 §4.3 第 259 行称 `GET /` 200"Mode B 由 embed index 提供，Mode A 由 Vite 提供"；但该表探测的是后端 `127.0.0.1:<port>`。Mode A 后端 Go 进程同样从 embed 提供 `/`（需要 `frontend/dist`），Vite 在另一个端口，需单独探测 Vite URL；此处表述混淆两端口，且掩盖了 Mode A 的 dist 构建依赖。 |

---

## 6. CI 依赖分析

| 检查项 | 结论 | 依据类型 | 分析 |
|---|---|---|---|
| Go embed 对 `frontend/dist` 的依赖顺序是否准确？ | **PASS（CI 表）/ FAIL（Mode A 文本矛盾）** | 源码事实 | `go-test` 与 `pet-real-e2e` 设计均先 `pnpm build` 再 Go test/build，正确；`pet-test` 仅 Vite dev 不需要 dist，正确。但 §4.1 第 233 行 Mode A "无需先构建 dist" 与 `embed.go:10` 冲突，需修正设计文本及 Phase 3 步骤（Mode A 的 Go 构建同样需要 dist）。 |
| CI job 之间是否有必要依赖？ | **UNKNOWN（设计未定）/ 建议独立** | 设计审查 | 设计将 `go-test`/`pet-test`/`pet-real-e2e` 列为三个 job，基础两 job 并行无依赖，方向正确（符合"不为 E2E 阻塞基础测试"的建议）；但 `pet-real-e2e` 行写"可与前两个 job 并行或依赖 `go-test`/`pet-test` 成功；默认 PR 可选/主干必跑（待定）"未确定。建议：`pet-real-e2e` 作为**独立 job**，不作为基础 job 的 `needs` 前置，基础 job 无论 E2E 成败都运行并报告；E2E 失败可在工作流层面标记失败/按 rollout 设为 non-blocking，待稳定后升级为必需检查；不要将其串在基础 job 之前/中间。 |
| 缓存是否可能使用过期 dist？ | **PASS（原则）/ 需收紧** | 设计审查 | §8.1 禁止把 `frontend/dist` 作为唯一缓存来源，§8.2 又写"可缓存但需与源 hash/构建步骤一致（最小方案每次构建）"；建议直接明确：Go embed 相关 job **每次重新 `pnpm build`**，只缓存 pnpm/Go module/build cache，不缓存 `frontend/dist` 作为构建输入；避免任何 stale embed。 |
| 失败产物是否脱敏？ | **UNKNOWN（实施未验证）/ 设计已提要求** | 设计审查 | 设计 §7.2 明确脱敏 `headers/body/token/password/setupToken` 并保留后端日志/Console/截图/退出状态；但当前无实现、无脱敏测试证据，且设计目录名 `access.log` 与源码实际 `preview.log`（`main.go:92`）不一致，会漏采或误判产物；截图在登录页可能包含输入密码（设计仅说"避免含登录密码页输入框截图"，需在实现中强制禁止登录步骤截图或先清理输入）。此外 `middleware.go:75` 写访问日志路径/状态/visitorID，通常无 body/header，但仍需统一脱敏扫描器并覆盖路径中的敏感 token（如分享 token）。 |
| CI 退出时是否能清理所有后台进程？ | **UNKNOWN（设计依赖假设）** | 设计审查 | 设计 §4.5/§8 提到 harness trap/finally、CI timeout/cancel cleanup 与下次 preflight stale 清理，但 §8 job 表未写明具体 CI 清理步骤、runner 类型或 job timeout；GitHub-hosted 临时 VM 销毁天然清理，self-hosted 不保证。建议明确使用临时 VM（GitHub-hosted）并配置 `timeout-minutes`、`if: always()` 清理/诊断上传步骤；不依赖"下次运行"作为唯一兜底。 |
| 是否默认引入新浏览器测试框架/外部服务？ | **PASS** | 设计审查 | 明确复用 Chrome CDP + Python websockets，不引入 Playwright/Selenium；CI 不依赖外部数据库/邮件/AI 服务。 |
| `pet-test` 失败产物当前缺失是否纳入依赖？ | **PASS（已识别）/ 需纳入实施计划** | 源码事实 + 设计审查 | 表内注明"需先扩展 runner 保留失败产物，再上传 artifacts"；但 §12 Phase 计划未把该 runner 扩展列为 pet-test CI 的前置任务，需补入 Phase 4/5 清单并验收。 |

---

## 7. 重大阻断项及修订建议

> 按用户要求：可能访问真实数据库、误杀进程、调用真实 AI 上游的风险按**阻断项**处理。以下 B-01、B-02 为阻断项；B-03~B-06 为高风险/必须修订项（不修订不得进入 10.1A-3）。

| ID | 级别 | 章节位置（设计报告） | 问题 | 风险 | 修订建议 |
|---|---|---|---|---|---|
| **B-01** | **阻断** | §0.1 第 3 项（L22）；§4.3 第 261/264 行；§5.1 L295；§9 第 419 行；§10.1 时序 L447-454；§13 AC-03 L558 | 把随机 `setupToken` 调用 `POST /api/set-password` 当作"强归属证明"，并在 readiness 阶段先发写请求；未考虑外来实例 `admin_setup_token` 为空时忽略任意 token 的逻辑 | 端口 TOCTOU/误连时向现有/外来空用户 Workbench **真实数据库创建管理员**，违反"测试绝不访问/污染真实 DB"阻断红线 | ①把只读 readiness 与写初始化分开：先 `GET` 只读身份探针通过后才允许 `POST /api/set-password`；②增加**只读 instance nonce**（测试专用 config 字段/构建开关返回随机 nonce+pid/port 的响应头或只读端点，生产默认关闭），或做 OS 级监听者 PID/端口归属验证，且要求 pid 存活、日志 db/port 匹配；③端口占用/bind 失败时失败关闭并换端口重试，禁止继续；④修改 §9 安全证明、AC-03 与 Mermaid 顺序图；⑤在外来实例场景增加故障注入验收（占用端口/非本实例服务）验证不会发送 POST |
| **B-02** | **阻断** | §4.2 L245-249；§4.3 L259；§4.4 L270-273；§4.5 L282；§9 第 420 行；§10.3 清理图 L492-505；§13 AC-04/AC-07 | 清理/隔离存在组合缺口：①Vite/AI stub 无 runId 环境标记，stale 清理无法安全匹配（放宽匹配有误杀风险，不匹配则残留）；②`HOME` 未隔离且 `config.Load` 缺失文件回退 `DefaultConfig` 会把默认日志写到 `~/.local/state/workbench`；③`access.log` 与源码实际 `preview.log` 不符；④进程组不覆盖脱离会话的孙进程；⑤Harness 被 SIGKILL 后无自身清理 | 可能写到 runRoot 外/与既有用户状态混合；残留进程/端口；错误清理可能误杀；无法证明"异常退出无残留" | ①所有子进程注入唯一 `WB_E2E_RUN_ID`/marker 环境变量，stale 清理必须校验 `/proc/<pid>/environ`（或参数包含 runRoot）及 PID starttime，默认绝不清理未匹配进程；②后端子进程设置 `HOME=<runRoot>/home`，断言临时 config 存在且生效，启动后核对日志 `log_file`/`db` 在 runRoot；③修正日志文件名/路径预期为 `preview.log`（或明确重定向/映射）；④明确"harness 被外部 SIGKILL 的残留保证 = UNKNOWN"，依赖 CI 临时 VM/timeout/cancel 清理并在验收中故障注入；⑤检查并记录脱离进程组子进程残留情况，必要时使用进程树检查/容器隔离 |
| **B-03** | 高（必须修订） | §4.1 L233/L235/L241；§4.3 L255-262（尤其 L259）；§2.3 L93-94；§6.1 L331-339；§10.1 L438/L444 | Mode A 声称"无需先构建 dist"，但 `embed.go:10` 要求 `frontend/dist`，`go build ./cmd/workbench` 在 fresh clone/CI 会失败；§4.3 将后端 `GET /` 说明为 Mode A 由 Vite 提供，混淆后端/Vite 两个端口；Mode A 未定义 Vite 启动 readiness/超时/端口占用检查（现有残留 Vite 风险） | 构建失败/误连旧 Vite/readiness 误判，导致测试不稳定或连错后端 | 统一构建前提：Mode A/B 的 Go 二进制都先 `pnpm build` 生成 `frontend/dist`（或明确可验证的预构建输入）；分开后端 readiness（Go `/` 200，需 embed dist）与 Vite readiness（Vite URL 200/代理自检至指定 backend port）；明确 Vite 子进程 PID/端口校验、不复用现有 Vite；修订时序图与 AC-06 |
| **B-04** | 高（必须修订） | §5.1 L293-298；§5.2 L311；§9 第 419 行；§13 AC-10 L565 | 设计暗示 `setupToken` 是一次性/并发防护；源码实际无过期、非原子 check-then-act、无 set-password 限流；token 在 temp config 权限未明确 | 并发初始化可创建多个管理员（低概率）；安全保证表述失实，审查误导 | 明确记录源码事实与残余风险；harness 只发单次初始化并断言终态；配置 token 文件权限 0600，生成用密码学随机 hex 且不写 artifact/日志；若需服务端原子初始化，作为单独安全变更另行评审（不混入 10.1A-3） |
| **B-05** | 中（必须补充） | §6.1 L338；§6.2；§13（AC 表无 Mode B 列）；§10.2 L470/L474 | Mode B smoke 仅概念描述，未列具体用例/验收标准；执行时序图将 Mode A 浏览器请求画为 `C->>B`，实际经 Vite `C->>V->>B`；Mode A/B 测试映射缺失 | 无法判定 Mode B 是否真正覆盖同源/embed/无 DEV hook；图示误导实现 | 补充 Mode B 最小用例清单（真实登录、embed `/` 与 `/assets`、`/api/userinfo`、桌宠渲染/关闭、Console 无 error、无 DEV hook）与独立验收；修正时序图分模式标注；补充模式—测试映射，避免重复测试 |
| **B-06** | 中（必须明确） | §8.1 L399-401；§8.2 L405-409 | E2E job 依赖策略（并行/依赖成功/PR 可选/主干必跑待定）不明确；缓存 dist 表述含糊；CI 退出清理/失败产物脱敏仅为原则，未明确 runner/ephemeral/timeout/always cleanup；`pet-test` 失败产物依赖 runner 扩展未入 Phase 清单 | E2E 可能阻断基础 job 或依赖过期 dist；CI 取消后残留；失败产物不完整/不脱敏 | 将 `pet-real-e2e` 设为**独立非前置 job**（基础 job 不依赖它；E2E 失败不阻止基础测试执行/结果上报；稳定后再评估必选门禁）；Go embed 相关 job 每次重建 dist，只缓存 pnpm/Go cache；指定 GitHub-hosted 临时 runner + job timeout + `if: always()` 清理/上传脱敏 artifacts；把 runner 失败产物扩展纳入 Phase 4/5 验收 |

### 7.1 其他非阻断修订建议

1. **日志文件名/路径**：§3.1 与 §7.2 的 `logs/access.log` 应改为实际 `preview.log`（`cmd/workbench/main.go:92`），或明确 harness 从启动日志 `log_file` 读取真实路径，避免诊断采集遗漏。
2. **失败采集顺序表述**：§7.2 第 371 行"先采集后清理，但清理进程必须在任何输出处理前完成"易产生歧义，建议改写为"先采集 runtime 诊断（截图/Console）→ 再停止/回收所有进程 → 再复制脱敏产物/输出摘要"。
3. **登录失败限流**：`/api/login` 每 IP 每分钟 5 次失败限流（`middleware.go:114-137`）；E2E 失败登录用例应避免触发限流影响后续用例，或明确在独立临时 DB/等待窗口处理。
4. **测试脚本 fail-closed**：现有测试脚本默认 Chrome 端口 9500–9533、Base `http://127.0.0.1:4020/4022`（如 `stage9_2/test_stage9_2_ui.py:5-6`、`r5_ui_common.py:259-261`）；真实后端模式必须强制显式传入 Chrome/Base 参数，缺参直接失败，不能回退到固定默认端口。
5. **local-stub 强校验**：在 §3/§5.3 增加 preflight：解析有效 gateway URL，必须 `scheme=http`、host 精确 `127.0.0.1`、port == 已启动 stub 端口；stub 绑定 `127.0.0.1` 并校验 PID/端口归属；否则拒绝运行。
6. **Chrome 背景网络**：建议给无头 Chrome 增加 `--disable-background-networking` 等 flag（现有 runner 未带），或至少在隔离网络/CI 中运行，降低外部副作用非预期请求。
7. **配置 `mergeConfig` 布尔默认限制**：当前 `DefaultConfig` 的 schedule/email/code 默认 false 是安全前提；设计应显式声明"安全依赖当前 DefaultConfig 默认值 + 启动日志断言"，并避免未来改为 true；不要仅依赖 YAML 中的 `enabled: false` 能覆盖默认 true（源码 `config.go:494-496,521-523`）。
8. **Vite 缓存写入 `node_modules/.vite`**：设计 §2.3 已提及 gitignored 缓存；确认不将其误判为数据隔离失败，但不应缓存/复用旧 Vite 进程。

---

## 8. Mermaid 图示检查

| 项目 | 结论 | 依据类型 | 说明 |
|---|---|---|---|
| 围栏与块数量 | PASS | 实际执行（静态） | 设计报告共 7 个代码块围栏对（14 条围栏线）：4 个 `mermaid` 块（目标架构 flowchart L99-124；启动时序 L429-455；执行时序 L459-481；清理时序 L485-506）全部闭合，无未闭合围栏。 |
| 语法结构 | PASS（静态）/ UNKNOWN（渲染器） | 静态检查 | `flowchart TB`、3 个 `sequenceDiagram` 声明与 `loop/alt/else/opt/end` 结构检查正常；本机无 `mermaid`/`mmdc`，未做渲染器级验证（与 10.1A-1 相同限制）。 |
| 图示与设计文本一致性 | **FAIL** | 设计审查 | ①启动时序 L438 写"构建前端 dist（Mode B 需要）"与 Mode A Go embed 构建要求矛盾（应为两种模式都需要 dist 或明确预构建）；②启动时序 L444-449 将 `POST /api/set-password` 作为归属/就绪证明，反映 B-01 阻断缺陷，需改为先只读 nonce/归属验证再写初始化；③执行时序 L470/L474 将 Mode A 请求画为 `C->>B` 直连后端，实际应经 Vite 代理 `C->>V->>B`（Mode B 才同源直连）；④清理时序 L492-505 依赖 runId 标记清理，但设计未定义 Vite 等子进程的该标记（B-02）；⑤启动时序未体现 Vite readiness/超时检查（B-03）。 |
| 与源码事实一致性 | FAIL（随上述问题） | 源码事实 | 时序图/流程图继承了设计中的错误假设（setupToken 归属、Mode A 无需 dist、GET `/` Vite/后端混淆、清理标记缺失）；需随正文修订同步更新图示，保持 Mermaid 格式。 |

---

## 9. Git 工作区状态

- 审查开始时：`HEAD = 9bb61b3`（`feat(pet): 完成阶段 9.2B 2D 桌宠与按需快照刷新验收`），分支 `main`。
- 审查开始时工作区未跟踪文件共 4 个：
  - `?? frontend/src/pet2d/docs/STAGE10_1A_1_TEST_INFRASTRUCTURE_INVESTIGATION.md`
  - `?? frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_DESIGN.md`
  - `?? frontend/src/pet2d/docs/STAGE10_PRODUCT_AND_ARCHITECTURE_ROADMAP.md`
  - `?? frontend/src/pet2d/docs/STAGE10_ROADMAP_FINAL_REVIEW_REPORT.md`
- 本次仅新增审查报告：`frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW.md`（未跟踪）；新增后预计共 5 个未跟踪文件。
- 未修改设计报告及任何源码/测试/配置/依赖/其他文档；未启动或停止服务；未访问任何数据库；未安装依赖；未执行 Git add/commit/push；未部署；未开始 10.1A-3。

---

## 10. 最终结论

**FAIL（设计需修订后重新审查，当前不满足进入 10.1A-3 的安全/可实施前提）**

- **通过项**：AI_MODE=off 与 schedule/email 默认关闭具备源码级依据（PASS）；DEV 钩子源码门控与现有 dist 检索结果一致（PASS）；不使用新浏览器框架/外部服务（PASS）；临时 DB/config/log 目录布局、PID/PGID 清理框架与 CI 三 job 方向合理。
- **阻断项**：
  1. **B-01**：以随机 `setupToken` + 写操作 `POST /api/set-password` 作为实例归属证明不安全；在端口竞争/误连且外来空用户 Workbench 未配置 `admin_setup_token` 时可能向真实数据库写入管理员，必须改为只读 instance nonce/可靠监听者归属验证，并将只读 readiness 与写初始化严格分离。
  2. **B-02**：清理/隔离标记缺口（Vite/AI stub 无 runId 标记、`HOME`/默认配置回退、`preview.log` 文件名不符、脱离会话子进程与 Harness SIGKILL 场景）需修订并补充验证，否则无法证明"不残留/不误杀/不越界写文件"。
- **高风险必改项**：B-03 Mode A 与 Go embed/dist 构建矛盾和 readiness 端口混淆；B-04 `setupToken` 非一次性/非原子竞争的表述修正；B-05 Mode B 验收范围与执行时序图修正；B-06 CI E2E 独立 job 依赖/缓存/清理/脱敏的明确化。
- **未验证（UNKNOWN）**：所有实现级安全保证（临时执行、脱敏产物、清理故障注入、真实浏览器 lifecycle/CDP 可见性模拟、CI 实际运行、重复运行一致性）；Mermaid 未做渲染级验证。

（本报告到此结束，等待审核；不开始 10.1A-3。）
