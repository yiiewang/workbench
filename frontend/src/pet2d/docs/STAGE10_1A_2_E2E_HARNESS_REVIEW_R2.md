# 阶段 10.1A-2：E2E Harness 设计修订版第二轮独立审查报告（R2）

> 文档类型：只读独立审查报告（仅新增本文件）。
> 日期：2026-12-17。
> 项目路径：`/data/workspace/tmp/workbench`。
> 审查目标：`frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_DESIGN.md`（874 行）。
> 参考：`STAGE10_1A_2_E2E_HARNESS_REVIEW.md`、`STAGE10_1A_1_TEST_INFRASTRUCTURE_INVESTIGATION.md`、当前源码。
> 约束：未修改设计报告、上一轮审查报告、源码、测试、配置、依赖或 CI；未启动/停止服务；未访问/修改数据库；未安装依赖；未 git add/commit/push；未部署；未开始 10.1A-3。
> 标记：`PASS` = 设计逻辑完整且源码依据成立；`FAIL` = 存在安全问题、逻辑矛盾或关键设计缺失；`UNKNOWN` = 未实施/证据不足。依据类型：`源码事实` / `设计决策` / `实际执行` / `实施假设`。

---

## 0. 总体结论

**最终结论：FAIL（存在阻断性设计缺陷，必须再次修订后再评审）**

| 领域 | 结论 | 简要原因 |
|---|---|---|
| R2-01 实例身份探针 | **FAIL** | 响应字段（pid/listenAddress/configSha256/dbPathHash/startedAt）由目标服务自报；未验证监听 socket 实际属于目标 PID，无法证明 HTTP 响应来自本次进程；缺 5 类威胁模型/恶意本地进程边界；identity 端点未鉴权返回 nonce，同 UID 可读 0600 config；运行期无持续身份守卫；Mode A Vite 代理 socket 归属同样未验证。 |
| R2-02 初始化安全与原子性 | **FAIL** | 阶段拆分、单发不重试、歧义清理、setupToken 语义标注正确；但缺运行时能力门控（identity/config 无法证明服务端已实现原子初始化保护），缺成功后关闭初始化入口/消费初始化门禁的状态机与服务端机制；`/api/set-password` 仍保持挂载。 |
| R2-03 进程与资源隔离 | **PASS**（附加强建议） | runId/HOME/XDG/路径/`preview.log`/严格清理/人工流程/PGID 边界总体完整；遗留 role 未注入环境、预检未显式断言 `server.host/e2e` 字段、`config.Load` fail-fast 必选/可选项口径不一致（文档见 R2-06）。 |
| R2-04 Mode A/B | **PASS**（继承 R2-01 端口归属缺口） | 请求路径、dist 依赖、Vite/Go readiness 分离、超时/失败退出、Mode B smoke 范围与退出条件准确；Vite/后端监听 socket 归属与恶意本地边界未闭环（根因同 R2-01）。 |
| R2-05 CI 与失败清理 | **PASS**（实施 UNKNOWN） | dist 构建顺序、缓存键、失败 artifacts 脱敏、成功/失败/超时/取消清理边界、独立 E2E job、当前无 CI 的事实均明确；无过度承诺。 |
| R2-06 文档与 Mermaid 一致性 | **FAIL** | 执行时序图 L706 将 Mode A 业务/API 请求画成 `C->>B` 直连；L378 "runId 不出现在环境/日志/artifacts" 与 `WB_E2E_RUN_ID`/pids/artifactsRoot 矛盾；nonce 暴露模型描述失准；`config.Load` fail-fast 必选/可选口径矛盾；Phase R "完全只读"措辞需限定。 |

---

## 1. 审查范围与方法

1. 通读设计报告全文（874 行）并对照上一轮审查 B-01～B-06、本轮 R2-01～R2-06。
2. 核对源码：`cmd/workbench/main.go`（`:port`、`preview.log`、日志先于 bind、无 host）；`internal/config/config.go`（缺失文件回退 `DefaultConfig`、`DefaultConfig`、`ResolvePath`、`mergeConfig` 布尔行为）；`internal/server/server.go`、`internal/db/users.go`、`internal/db/db.go`（`/api/set-password` 校验/初始化流程、非原子 check-then-act、MaxOpenConns 语义）；`routes.go`、`static.go`、`middleware.go`、`aipet.go`、`notify/email.go`、`embed.go`、`.gitignore`；`frontend/vite.config.ts`、`App.vue`、`PetLayer.vue`、`frontend/tests/pet/**`。
3. 只读命令检查行号、围栏、Git；**未运行任何服务/测试，未访问数据库**。
4. Mermaid：4 个 mermaid 块、围栏闭合、关键字结构静态检查通过；本机无 mermaid/mmdc，未做渲染器验证（UNKNOWN）。
5. 限制：未实际实现/运行 `IMPLEMENTATION PREREQUISITE`，其能力一律按设计推断，不视为已具备。

---

## 2. 六个领域逐项审查结果

| 编号 | 领域 | 状态 | 关键结论 |
|---|---|---|---|
| R2-01 | 实例身份探针 | **FAIL** | 缺 listener socket↔PID 独立归属验证、缺 5 类威胁模型/恶意本地边界、nonce 暴露模型不准、运行期无持续守卫；自报字段被部分当作独立证明。 |
| R2-02 | 初始化安全与原子性 | **FAIL** | 阶段/单发/歧义策略正确，但缺运行时能力门控与成功后关闭初始化入口；前置实现是否落地无法由 Harness 运行时识别。 |
| R2-03 | 进程与资源隔离 | **PASS** | 隔离/清理/人工流程完整；遗留 role 环境标记与畸形 config 预检/必选 fail-fast 小缺口，非本轮阻断。 |
| R2-04 | Mode A/B | **PASS** | 路径、构建依赖、readiness、smoke 边界准确；端口 socket 归属缺口继承 R2-01。 |
| R2-05 | CI 与失败清理 | **PASS** | 依赖顺序/缓存/脱敏/清理边界/无 CI 事实明确，无过度承诺。 |
| R2-06 | 文档与 Mermaid 一致性 | **FAIL** | 执行时序图 Mode A 路径错误、runId 声明与环境/pids/artifacts 矛盾、fail-fast 口径矛盾、Phase R 只读措辞需限定。 |

---

## 3. R2-01 实例身份探针详细审查（最高优先级）

### 3.1 设计现有断言

- §4.3（L352-397）：`GET /api/__e2e/identity` 公开、仅测试配置开启、只读；返回 `protocol/service/runId/nonce/pid/listenAddress/configSha256/dbPathHash/startedAt`；R2 检查进程存活/PID/cmdline/cwd/starttime，R3 比对字段；R5 在 Mode A 经 Vite 代理再次比对；L378 声称 `nonce`/`runId` 只写入临时 config，不出现在命令行/环境/日志/artifacts，"其他服务无法给出正确组合"。

### 3.2 五类威胁模型审查（设计未提供，由审查补齐）

| 威胁类别 | 设计能否抵御 | 判定/边界 |
|---|---|---|
| **1. 普通端口竞争或误连** | 部分抵御 | 非恶意外来服务若无探针或字段不匹配（nonce/runId/pid/configSha/dbPathHash 随机/绑定）则 R3 失败且不发写请求；但**未验证监听 socket 属于目标 PID**，仍依赖自报字段；外来服务返回普通 HTML/401/404 可被发现，但缺少 socket 归属独立证据。 |
| **2. 同机其他 Workbench 实例** | 非恶意基本可以 | 当前源码无 `/api/__e2e/identity`（`routes.go:29-46`），R3 失败；其他 E2E 实例的 nonce/runId/pid/configSha/dbPathHash 不同则失败。前提：探针按设计实现且 nonce 用 CSPRNG 每轮新生成（§4.3.1 未明确算法/长度/生命周期，仅模板 64 hex）。 |
| **3. 残留旧 Harness 实例** | 启动阶段可以；运行期不可以 | 旧实例的 nonce/runId/configSha/dbPathHash/pid/starttime 不同，启动/Phase I 重验会拒绝旧响应；但若后端在**执行阶段**退出后端口被旧/其他进程占用，设计无持续 monitor/周期重验，浏览器后续 API 请求可能命中其他进程。 |
| **4. 非恶意但错误配置的服务** | 基本可以 | 配置不同则 configSha/dbPathHash/nonce 不匹配；若加载同一临时 config 且占用同一端口？端口仅一个监听者，pid/listenAddress/startTime 检查区分；该类别基本成立。 |
| **5. 恶意本地进程（同 UID/root）** | **不能抵御，且设计未声明边界** | 同 UID 可读 0700 runRoot 下 0600 config（权限对同 UID 不隔离），获知 nonce/runId；可读 `pids.json`/`/proc` 获知目标 PID；若在目标后端 bind 前抢占端口，可伪造 `/api/__e2e/identity`（返回目标 PID/预期 configSha/dbPathHash）通过 R3；还可冒充 Vite 监听 vitePort、将 identity 请求转发给真实后端通过 R5，再拦截/篡改浏览器流量。必须在设计中声明恶意同 UID/root 不在信任范围（或要求独立用户/容器/命名空间隔离），并增加 OS 级 socket 归属校验。 |

### 3.3 字段独立验证 vs 自报字段

| 字段 | 来源 | Harness 现有验证 | 是否独立 | 缺口 |
|---|---|---|---|---|
| `nonce` | Harness 生成并写临时 config | 与 Harness 预期比对 | 期望值独立；响应值仍是目标返回 | 端点未鉴权，任意本地进程可 GET 读取 nonce；同 UID 可读 config；L378"只由 Harness 和目标持有"不成立；危及恶意本地模型 |
| `runId` | 临时 config + 子进程环境 `WB_E2E_RUN_ID` | 与 Harness 比对 | 期望值独立 | 与 L378"不出现在环境/日志/artifacts"矛盾（另见 R2-06）；runId 非秘密 |
| `pid` | 服务端 `os.Getpid()` 自报 | 与 `proc.pid` 比对 + R2 OS 进程检查 | 进程存在/身份由 OS 验证；**但 HTTP 响应是否来自该 PID 未验证** | 未将监听 socket inode 映射到目标 PID（`/proc/net/tcp` ↔ `/proc/<pid>/fd` 或 `ss -ltnp` 只读核验） |
| `listenAddress` | 服务端自报字符串 | 仅字符串比对 | **非独立**：未读取内核监听表验证属主 PID 和实际绑定地址/端口 | 必须独立验证；不能用自报字符串替代 |
| `configSha256` | main/server 计算自报 | Harness 对同一临时 config 文件独立计算 SHA-256 比对 | 期望值独立；但无法证明服务端真的加载该内容（恶意可伪造） | 非恶意场景有效；同 UID 修改 config 风险需声明边界 |
| `dbPathHash` | main/server 用 nonce+路径计算自报 | Harness 复算比对 | 期望值独立；不验证 DB 实际被打开/使用 | 恶意本地可伪造；建议结合文件/日志核验；边界声明 |
| `startedAt` | 服务端自报 | 仅写"合理性校验"（未定义阈值） | 非独立证明 | 建议定义：必须晚于 Harness 启动、与进程启动/日志一致，用于 freshness |

### 3.4 Nonce 生命周期与泄露面

| 问题 | 审查结论 |
|---|---|
| 生成与随机性 | 设计称 Harness 生成、模板 64 hex，但 §4.3.1 未明确 CSPRNG/长度/每轮唯一/不复用；建议 `secrets.token_hex(32)`、每轮新生成；端口重试阶段应说明是否重新生成 config/nonce（当前未写） |
| 持有范围 | **并非仅 Harness 与目标持有**：同 UID 可读 0600 config；`GET /api/__e2e/identity` 未鉴权且在响应体返回 nonce，任何能访问回环端口的本地进程都可获取；应明确 nonce 是"防误连实例关联 token"而非抗恶意本地认证秘密 |
| 请求/日志泄露 | 设计无请求参数（不通过 query/header 传 nonce），PASS；preview.log 源码仅记录 path/status/visitorID（`middleware.go:75`），不记录响应体；但 Vite/代理日志、调试输出、抓包、异常 dump 需约束；设计称不写日志/artifacts 需实现验证（UNKNOWN） |
| 反射/伪造 | 恶意本地可读取 config/pids/identity 响应后伪造字段；设计未声明边界；需要 socket 归属校验 + 隔离假设/沙箱 |

### 3.5 请求来源证明与端口归属

设计 R2/R3 只验证目标**子进程**存活及 `/proc/<pid>/cmdline/cwd/starttime`，以及响应自报 `pid/listenAddress`；**未验证**：
1. `127.0.0.1:<backendPort>` 的监听 socket 实际属于 `proc.pid`（应读 `/proc/net/tcp` 获取 local_address:port 与 inode，并与 `/proc/<pid>/fd` 的 `socket:[inode]` 匹配；或等价只读核验）；
2. 是否存在其他监听者/SO_REUSEPORT/端口复用；
3. Harness 自身 HTTP 客户端应直连数字 IP+port、不被 `HTTP_PROXY` 等代理环境劫持（设计清洗子进程 env，但未明确 Harness 自身请求禁用代理）；
4. 响应来源连接对端核验（loopback 直连）。

**必须在任何写请求前（Phase R）完成 listener 归属验证**；否则恶意/误配服务可占用端口并自报目标 PID 通过 R3，随后 Phase I 的密码/setupToken 会被发给冒充者。

### 3.6 Mode A 经 Vite 代理的身份证明

- R5：`GET http://127.0.0.1:<vitePort>/` 200 + `GET /api/__e2e/identity` 经 Vite 返回与后端一致身份；非恶意错配（旧后端/其他后端）会 mismatch，基本有效。
- 缺口：①未验证 `vitePort` 监听 socket 属于 Vite 子进程 PID；恶意/错误进程占用 vitePort 可把 identity 转发给真实后端通过 R5，再拦截/修改浏览器 `/api/*`（含登录凭据/真实 token）；②仅启动时验证一次，Vite 重启/代理变化后无持续校验；③未验证 Vite 实际生效的代理目标（仅设 env + 行为校验，建议配合 socket 归属与运行期复核）。

### 3.7 Mode B 直连等价性

Mode B 不启动 Vite；后端身份验证使用同一 R1-R4；结论：与 Mode A 对后端的验证强度相同，但共同受限于缺少 listener socket↔PID 校验、恶意本地边界未声明、nonce 暴露面与运行期无持续守卫；不能说"已有 nonce 就足够安全"。

### 3.8 服务重启与旧响应拒绝

- 启动/Phase I 前：R3 与 Phase I 重验可拒绝旧 PID/nonce/旧响应（前提每轮 nonce 随机且不复用；需明示）。
- **执行阶段缺失**：设计声称"服务重启...立即 FAIL"（§4.3.2 附近），但未定义执行期间检测机制（子进程 poll 监控？周期 identity 校验？每个阶段前重验？）。若后端崩溃后端口被其他服务占用，浏览器后续请求可能命中它；Vite 重启同样未覆盖。建议增加 `READY_READONLY → INIT_ALLOWED → INIT_DONE → RUNNING` 状态机，每次相位转换/关键写操作前重验身份与子进程存活，异常立即失败清理，禁止自动重启后续跑。

### 3.9 R2-01 结论与修订建议

**FAIL。** 修订要求：
1. 增加五类威胁模型与信任边界（恶意同 UID/root 需明确不在范围或隔离运行）；
2. 增加监听 socket 归属独立验证（后端与 Vite 均需），否则 R3/R5 不能作为请求命中本次 PID 的证明；
3. 明确 nonce CSPRNG/每轮新生成/不复用/存储/响应暴露与日志脱敏约束；不要把自报 pid/listenAddress/configSha/dbPathHash 整体描述为独立证明；
4. 增加运行期身份守卫/重启检测；
5. 明确 Mode A/B 同等验证要求，更新 Mermaid/验收表（见 R2-06）。

---

## 4. R2-02 初始化安全与原子性详细审查

### 4.1 已有改进（确认有效）

- Phase R（只读）与 Phase I（允许初始化）严格分阶段，初始化前再次直连后端校验 identity，且初始化直连后端不走 Vite 代理（设计 §4.3/§5.1，L354-356、L437-449）。
- 明确 `setupToken` 源码事实：仅当 `AdminSetupToken != ""` 时校验；无一次性/限时/限流；`HasAnyUser` 等非原子（设计 L437-438；源码 `server.go:388-394,348-419`；`db/users.go:326-331,501-535`）。
- 单发一次 POST、禁止自动重试；超时/连接中断/结果不明确标 `initialization_ambiguous`，立即清理并换全新 runRoot/DB 重开（L447-450）；不重复执行初始化。
- 服务端原子性保护作为 `IMPLEMENTATION PREREQUISITE` 明示，且 AC-22 有并发测试验收要求。

### 4.2 仍存在的问题

| ID | 问题 | 设计位置/源码依据 | 风险 | 修订建议 |
|---|---|---|---|---|
| R2-02-1 | **缺少运行时能力门控**：identity 响应/protocol 1 未包含 `initGuard`/`atomicInit` 能力字段；config 也没有强制校验标记。若实现只完成 identity 探针但遗漏服务端原子保护，Harness 无法在运行时拒绝 Phase I；`IMPLEMENTATION PREREQUISITE` 仅靠文档纪律/验收，无法在运行时阻止不安全执行路径 | 设计 L361-379（protocol 1 字段无 initGuard）、L431-450；AC-22 L817 仅验收测试 | 部分实现/回归时可能在无原子保护下并发/重复初始化 | 在 identity 响应增加能力字段（如 `capabilities:["init-atomic-v1"]` 或 `initGuard:"atomic-v1"`），或 config 增加强制 `e2e.init_guard` 且服务启动校验存在；Harness 启动/Phase I 前断言能力存在，否则拒绝进入初始化并标 `UNKNOWN/FAIL` |
| R2-02-2 | **成功初始化后未关闭初始化入口**：设计没有 `INIT_DONE/INIT_CLOSED` 状态，也未要求消费/关闭测试初始化门禁；`/api/set-password` 成功后仍挂载。源码中该端点除首个 admin 分支外，还存在"已存在用户且 `pwdHash==""` 时无需旧密码直接激活"的分支（`server.go:347-364`）；临时 DB 若出现空密码用户，该入口仍可被调用 | 设计 §5.1 L431-457 未提关闭；源码 `server.go:347-375` | 成功后误调用/测试数据含空密码用户时可能被未授权激活；不满足"初始化成功后立即关闭入口" | 增加 `INIT_CLOSED` 状态：成功后清除内存 setupToken、Harness 永不再调用 `/api/set-password`，并断言后续调用被拒绝；服务端测试专用门禁消费 token/关闭初始化（列入前置） |
| R2-02-3 | **原子保护前置方案仍偏抽象**：选项 A（进程内互斥+事务）未明确 `EnsureOrg`/`UpsertUserWithEmail` 目前使用 `d.conn`、需要事务改造或串行化范围；选项 B 测试门禁未定义 header/一次性消费语义 | 设计 L440-443；源码 `db/users.go:176-188,501-535`；`db.go:150` MaxOpenConns(1) 非事务 | 实施时可能只加锁一部分或使用单连接误以为原子；并发测试需真正覆盖 | Phase 0 中固定最小实现规格（明确临界区覆盖 `FindUserByEmail/HasAnyUser/EnsureOrg/创建用户` 全部步骤、并发测试 N 并发仅 1 个 200 其余 403、无重复 admin/org）并纳入 identity 能力标记 |
| R2-02-4 | **初始化仅限临时 DB 依赖 R2-01**：`dbPathHash` 为自报、非独立证明且 listener 归属未校验；在 R2-01 修订前，恶意本地/错绑端口场景可将 POST 导向错误服务 | 设计 L371-378、L437-449；见 R2-01 | 初始化密码/token 可能发给冒充服务；无法证明写入临时 DB | 与 R2-01 一并修复：initialize 前 listener socket 归属+身份复核；仅向已独立确认的临时实例发送 |

**结论：FAIL**（小幅但关键修订：运行时能力门控 + 初始化入口关闭；R2-01 修复后重新审查）。

---

## 5. R2-03 进程与资源隔离详细审查

### 5.1 通过项

- **runId 覆盖所有子进程环境**：表 §4.1.2 为 Go/Vite/AI stub/Chrome 统一注入 `WB_E2E_RUN_ID`；Harness 自身 HOME 隔离并记录 pids.json（设计 L325-343）。`WB_E2E_RUN_ID` 随机示例为 `secrets.token_hex(16)`。
- **路径隔离完整**：runRoot 下 config(0600)、`data/test.db`+WAL/SHM、`static/`、`logs/backend.stdout.log`+`logs/preview.log`、profiles、home-*、bin、ai-stub.py、pids.json、artifacts；`preview.log` 已按源码 `main.go:92` 修正（L183-235）。
- **明确非 runRoot 路径**：`frontend/dist`（gitignored，Go 编译前构建并加锁）、`frontend/node_modules/.vite`（既有 gitignored 缓存，已声明 UNKNOWN 限制）；不写仓库 `data/`/`logs/`/`preview/`/`.env`。
- **config.Load 回退缓解**：预检断言 config 存在/常规文件/0600/含 nonce+runId/记录哈希（L303）；HOME 隔离使默认 `~/.local/state/workbench` 落入 runRoot；identity `configSha256` 比对；建议附加 `-config` fail-fast。
- **严格清理与人工流程**：终止判据要求 PID+starttime+runId+cmdline/路径/角色全部匹配，不匹配不 kill；禁止 pkill/按端口杀；人工核验只读先验证再人工终止；PGID 对 setsid、SIGKILL、CI 强杀、机器崩溃明确不承诺并标 UNKNOWN（L340-427）。
- **无误杀其他 Workbench/Vite 路径**：不按名称/端口杀；strict 校验；可疑仅报告；Vite 进程通过 runId 环境标记 + 记录端口/cwd/starttime 匹配（设计 L338、L345-350、L416-427）。

### 5.2 遗留小缺口（非本轮阻断，但建议纳入修订）

| ID | 问题 | 依据 | 建议 |
|---|---|---|---|
| R2-03-1 | 角色（role）仅记录在 pids.json，未注入子进程环境标记；Vite/AI stub 的严格校验依靠 runId+端口/cwd/starttime，角色匹配不是运行时显式判据 | 设计 L338、L345-350 | 为所有子进程增加 `WB_E2E_ROLE=<role>`（或明确 role 从 pids.json 期望 + cmdline/路径映射并写入判据），强化 stale/suspect 判定 |
| R2-03-2 | 预检未显式断言临时 config 的 `server.host=="127.0.0.1"`、`server.e2e.enabled==true`、nonce/runId 字段存在；若 config 文件存在但字段残缺/为空 YAML，服务可能按 `DefaultConfig` 回退（`server.host` 空 → 绑定 `:port` 全部接口），直到探针失败才被终止；数据仍受 cwd/HOME 限制但短暂违反 loopback | 设计 L303 仅断言存在/0600/含 nonce+runId；L361 fail-fast 仅当 `e2e.enabled=true` 且 host 非 loopback；源码 `main.go:110-113`、`config.go:383-389` | 预检增加 YAML 字段级校验（host/e2e.enabled/nonce/runId/paths）；将 `-config` 缺失/字段校验失败设为必选 fail-fast（或服务端在缺少 host/e2e 时禁止启动/强制 loopback 默认） |
| R2-03-3 | `config.Load` fail-fast 在文档中一会儿列为"最小前置能力/IMPLEMENTATION PREREQUISITE"，一会儿是"可选/建议附加"（见 R2-06）；需统一口径 | 设计 L43、L305、L776、L842、L867 | 明确：数据/日志隔离由预检+HOME+configSha 保证；若要求杜绝短暂全接口绑定，则 fail-fast/字段校验列为必选前置；统一表述 |
| R2-03-4 | 清理发送 PGID 信号需明确只在 leader PID/starttime/runId 严格匹配且仍存活时执行；若 leader 已退出而 PGID 可能被复用，不得仅按记录 PGID 杀组 | 设计 L345-350 已要求全部匹配；建议补充明确"leader 不存在→不 kill group，仅报告" | 文档补充该边界，避免实现误用 PGID 复用 |

**结论：PASS**（隔离与清理闭环完整；上述为加强建议/文档一致性问题，R2-03-3 归 R2-06 统一修订）。

---

## 6. R2-04 Mode A/B 详细审查

| 检查项 | 结论 | 依据/说明 |
|---|---|---|
| Mode A 路径 | PASS | 明确 `Browser → Vite(127.0.0.1:vitePort) → /api proxy → Go(127.0.0.1:backendPort)`（L140、L484-496）；后端 `/` 不再归 Vite；初始化直连后端（L447）。 |
| Mode B 完全不依赖 Vite | PASS | 明确不启动 Vite、浏览器直接访问 Go 后端同源 embed 页面与 `/api`（L141、L497-513） |
| 均依赖 `frontend/dist` 后 Go build | PASS | 明确 `embed.go:10` 强依赖，Mode A/B Go 编译都先构建 dist；Harness/CI 责任、构建锁、哈希记录（L314-323、L589-599） |
| Vite readiness 与 Go readiness 独立 | PASS | Go R1-R4 直连后端；Vite R5 独立 PID/runId/cwd/端口/`GET /` 200/代理 identity 自检（L381-396、L484-496） |
| 启动超时/端口归属/失败退出 | PASS（继承 R2-01 缺口） | 独立超时 `WB_E2E_STARTUP_TIMEOUT`；端口随机、占用失败/重试（只读阶段最多 3 次）；失败退出并清理；但 Vite/后端 listener socket 归属独立验证缺失（R2-01） |
| Mode B smoke 范围/退出条件 | PASS | 明确 B-01～B-05 清单（embed `/`、assets、无 `/src/main.ts`；无 DEV hooks；真实登录 UI；桌宠渲染/关闭；同源 API）及全部 PASS/无 Console error/无 Vite/进程清理退出条件（L497-513）；与 Mode A 边界对照避免重复（L514-525） |
| DEV 钩子边界 | PASS | 源码 `App.vue:31-61`、`PetLayer.vue:410,823,1862` 仅在 `import.meta.env.DEV`；既有 dist 未检索到 hook（实际执行历史）；Mode B 断言 undefined |

**结论：PASS**（Mode A/B 设计边界准确；socket 归属与恶意本地边界作为 R2-01 统一缺口修订）。

---

## 7. R2-05 CI 与失败清理详细审查

| 检查项 | 结论 | 依据/说明 |
|---|---|---|
| Go test/build 与 dist 依赖一致 | PASS | `go-test` 与 `pet-real-e2e` 先 `pnpm install --frozen-lockfile && pnpm build` 再 Go test/build；`pet-test` 仅 Vite dev 无需 dist（L585-594）；`embed.go:10`、`.gitignore:39` 一致 |
| 缓存键/过期构建产物 | PASS | pnpm store key 含 lockfile/package/Node；Go cache key 含 go.mod/go.sum/版本/tag；**禁止缓存 `frontend/dist`**，每次重建；若未来缓存需覆盖 lockfile/package/vite.config/tsconfig/index.html/frontend/src/构建脚本/Node/pnpm 版本（L595-599）；禁止缓存 runRoot/DB/profiles/artifacts |
| 失败 artifacts 脱敏后保留 | PASS | 仅失败保留到 `artifactsRoot/<runId>`（0700）；统一 scrubber 处理 headers/body/token/password/setupToken/nonce/邮箱/分享 token；网络失败仅方法/路径模板/状态/耗时/错误类别；不收集 localStorage 全文；截图不包含登录密码输入状态；无法保证脱敏则不保留（L605-615）；实现未验证 UNKNOWN |
| 成功/失败/超时/取消清理分别说明 | PASS | 成功 §7.1；失败 §7.2；超时/可捕获信号 §4.4；CI SIGKILL/取消/硬杀明确不保证，依赖临时 VM/timeout/cancel/人工（L398-427、L605-615）；无过度承诺 |
| 独立 E2E job 不阻塞基础 job | PASS | `pet-real-e2e` 独立 job 不设置 `needs` 依赖基础 job，基础 job 无论 E2E 成败都运行/报告；初期限定 advisory；禁用平台对基础 job 的连带取消（L587、L601-603） |
| CI 无配置事实明确 | PASS | 多处标识 FAIL/UNKNOWN，明确当前无 CI、未新增 CI 文件（L577-580、L0.2、L13-14） |

**结论：PASS**（设计完整且无过度承诺；实现/CI 配置仍为 UNKNOWN；`pet-test` runner 失败产物扩展列为前置）。

---

## 8. R2-06 文档与 Mermaid 一致性详细审查

### 8.1 Mermaid 静态检查

- 4 个 `mermaid` 块：架构图 L148-177；启动/只读就绪/初始/清理总览时序 L642-680；执行时序 L684-713；清理时序 L717-743；全部围栏闭合（全文 7 个代码块围栏对，14 条围栏线），关键字结构静态检查通过（未做渲染器验证，UNKNOWN）。
- Phase R/I 分离在正文与启动时序图中清晰体现；未实现能力多数在正文/表格标注前置/UNKNOWN；图中标注了【新增前置】/新能力说明。

### 8.2 发现的一致性问题

| ID | 问题 | 位置 | 影响 | 修订建议 |
|---|---|---|---|---|
| R2-06-1 | **执行时序图 Mode A API 路径错误**：登录分支正确画 `C->>V`、`V->>B`，但后续 `H->>C` 场景后的业务/API 行写成 `C->>B: 真实 /api/pet/think 或业务 /api/*（经 Vite 代理或同源）`，箭头直连 B，与 Mode A 必须经 Vite 代理矛盾 | 设计 L706（Mermaid 执行图）；对照 L692-702、L484-496 | 图示误导演示/实现，Mode A 路径不一致 | 改为分模式：`alt Mode A: C->>V -> V->>B; else Mode B: C->>B; end`（或类似分支） |
| R2-06-2 | **runId/nonce 声明矛盾**：L378 称 `nonce`/`runId` 只写入临时 config，不出现在命令行/环境/日志/artifacts；但 §3.2/§4.1.2 所有子进程注入 `WB_E2E_RUN_ID`（环境），`pids.json`/summary/artifactsRoot `<runId>` 均包含 runId；资产/清理依赖 env 中 runId | 设计 L378 vs L239-250、L210、L227、L31-35、L211；`WB_E2E_RUN_ID` 全链路 | 自相矛盾，且"nonce 只由 Harness/目标持有"不成立（identity 端点未鉴权返回 nonce；同 UID 可读 config） | 区分：`nonce` 为每轮秘密/关联令牌（明确暴露面与日志脱敏、不要夸大持有范围）；`runId` 为关联 ID（可/需出现在环境/pids/artifacts，不承诺不在 env/artifacts）；删除"其他服务无法给出正确组合"绝对表述或限定为非恶意场景 + socket 归属 |
| R2-06-3 | **`config.Load` fail-fast 必选/可选矛盾**：§0.1 第 4 项列出"最小前置能力"包含 `-config` 缺失 fail-fast，并说这些前置未完成前不得标 PASS；但 §3.3 L305 称"建议列为最小加固"、§12 Phase 0 第 4 项"可选"、§15 决策点 2 问是否接受"附加最小加固"、§16.1 写"建议附加" | 设计 L43、L305、L776、L842、L867 | 读者无法确定是否为阻断前置 | 统一口径：若为建议/可选则从 §0.1 强制性前置列表移出，并明示预检+HOME+configSha 的兜底效果；若为必选（防止畸形/缺失 config 短暂全接口绑定）则全部改为必选并在 Phase 0 验收 |
| R2-06-4 | **Phase R "完全只读"措辞**：设计 §4.3 L354 写 readiness 完全只读（只发 GET）；但 R1 启动 Go 后端时 `db.Open` 会执行迁移/标记 interrupted、`server.New` 会在临时 static 清理过程数据（源码事实），并非"系统零写操作" | 设计 L354 vs 源码 `db.go:152-160`、`server.go:84-90`；临时 DB/static | 若按字面理解会误以为期间无任何写入；实际只意味着 **HTTP 探测全程只读，且启动写入仅限临时 runRoot** | 澄清为"Phase R 期间 Harness 仅发送 GET，不调用任何写 API；后端启动自身对临时 DB/static 的迁移/清理不写真实数据，且发生于 HTTP readiness 之前" |
| R2-06-5 | **验收表"当前现状"列混入设计修订状态**：AC-23、AC-25 当前现状写"FAIL（原设计缺陷，已修订设计）"，容易混淆现状/设计状态；AC-17/AC-19 的 PASS 是设计约束而非实现能力 | 设计 L819-820、L812-813 等 | 口径不统一；未发现把未实现能力误写成当前 PASS 的实质错误 | 将"当前现状"限定为源码/环境实测状态（无 CI/无 harness/当前 main 全接口绑定等），设计修订信息放"本设计覆盖"列 |

### 8.3 未实现能力/旧方案残留检查

- 未实现能力（`server.host`、identity 探针、初始化原子保护、Harness 脚本、Mode A 测试适配、Mode B smoke、CI）均有 `IMPLEMENTATION PREREQUISITE`/UNKNOWN/FAIL 标注，未见写成当前已实现。
- 旧方案残留：`access.log` 仅出现在"实际为 preview.log/修正前不一致"说明与闭环表中（合理历史说明）；`setupToken` 归属旧方案已删除，仅保留事实/缺陷说明；`Mode A 无需 dist`/`Mode A 由 Vite 提供 /` 等仅出现在闭环"原问题"描述中（合理）。
- 其他：架构图 H→V 标签 "只读 GET / /api/__e2e/identity（经 Vite 验证代理）" 可拆清为 `GET /`（Vite 页面）与 `GET /api/__e2e/identity`（经 Vite 代理自检），避免误解 `/` 经代理。

**结论：FAIL**（R2-06-1/2/3/4 需文档修订；其中 L706、L378 与正文/环境直接矛盾，属于一致性缺陷）。

---

## 9. 关键源码证据及文件位置

| 证据 | 文件/位置 | 用途/结论 |
|---|---|---|
| 后端绑定 `:<port>` 全接口、无 host 配置；`server started` 日志在 `app.Run` 之前打印 | `cmd/workbench/main.go:102-113` | 现状 loopback 缺口；日志本身不证明 bind 成功；支持 `server.host`/listener 归属前置 |
| 实际访问日志路径 `logs/preview.log` | `cmd/workbench/main.go:92,95,107` | 设计已将 `access.log` 修正为 `preview.log`（PASS） |
| `config.Load` 文件不存在返回 `DefaultConfig`；默认 log 目录 `~/.local/state/workbench`；`ResolvePath` 展开 `~`；`mergeConfig` 布尔只对 true 覆盖 | `internal/config/config.go:324-345,383-389,494-496,521-523,624-631` | 支持 HOME 隔离/预检/`configSha256` 设计；`-config` fail-fast 仍是源码缺口；R2-06-3 口径需统一 |
| `/api/set-password` 首次初始化：`setupToken` 仅 `AdminSetupToken != ""` 时校验（常量时间）；无过期/一次性/限流；`FindUserByEmail/HasAnyUser/EnsureOrg/UpsertUserWithEmail` 非同一事务；空密码用户激活分支存在 | `internal/server/server.go:321-420`（尤其 347-419）；`internal/db/users.go:176-188,326-331,501-535`；`internal/db/db.go:146-150` | 支持 R2-02 事实；MaxOpenConns(1) 只串行单条 SQL 非跨语句事务；初始化后入口仍挂载 |
| `/api` 路由与鉴权中间件；无 `/api/__e2e/identity`、无 `/health` | `internal/server/routes.go:29-46` | 身份探针为未来新增前置；现有实例无该端点 |
| 访问日志中间件记录所有请求 path/status/visitorID（不含 body/header） | `internal/server/middleware.go:53-87` | 支持 Mode A 用 `preview.log` 佐证真实 API 请求；不泄露 token/body；非身份证明 |
| `//go:embed frontend/dist`；`.gitignore` 忽略 dist | `embed.go:10`；`.gitignore:39` | Mode A/B Go 编译均须先构建 dist（R2-04 PASS） |
| Vite `/api` 代理读取 `process.env.VITE_API_TARGET` | `frontend/vite.config.ts:56,69-78` | Mode A 代理机制存在；测试代理身份自检必要（R2-01） |
| DEV 调试钩子仅 `import.meta.env.DEV` 注入/删除 | `frontend/src/App.vue:31-61,63-68`；`frontend/src/components/pet/PetLayer.vue:410-414,823,1862` | Mode B 无 DEV hooks 依据；Mode A 保留 DEV 钩子 |
| `/api/pet/think` 未配置 gateway 返回 503/50301 不发上游 | `internal/server/aipet.go:196-200`；`internal/config/config.go:214-217,250-267`；`internal/server/codes.go:42` | `AI_MODE=off` 源码安全回退依据 |
| Email 通知 disabled 直接 return | `internal/notify/email.go:68-73` | 临时配置关闭 email 的安全依据 |
| 现有测试 mock/默认固定端口 | `frontend/tests/pet/**`（如 `stage9_2/test_stage9_2_ui.py:5-6,10-67,365`、`r5_ui_common.py:259-261`） | Mode A 适配需禁 mock/真实登录/fail-closed 端口，尚未实施（UNKNOWN） |

---

## 10. 仍未解决的问题与实施前置条件

### 10.1 本轮阻断项（需修订设计后再评审）

1. **R2-01-1**：增加监听 socket ↔ 目标 PID 的独立归属验证（后端与 Vite 均需），不能仅依赖自报 `pid/listenAddress`；
2. **R2-01-2**：补充五类威胁模型（普通端口竞争/其他 Workbench/旧 Harness/错误配置/恶意本地进程）与边界；明确 nonce 暴露面、同 UID 信任边界；不要把自报字段整体称为独立证明；
3. **R2-01-3**：增加运行期身份守卫/服务重启检测（当前只在启动/初始化前校验）；
4. **R2-02-1**：为原子初始化保护增加运行时能力门控（identity 能力字段/config 校验），Harness 在不满足时拒绝 Phase I；
5. **R2-02-2**：增加 `INIT_CLOSED` 状态与关闭初始化入口/消费门禁设计（服务端与 Harness 双方）；
6. **R2-06-1/2/3/4**：修正 Mermaid 执行图 L706 的 Mode A 路径、runId/nonce 声明矛盾、`config.Load` fail-fast 必选/可选口径、Phase R 只读措辞。

### 10.2 仍存在的实现前置条件（当前源码均不存在，UNKNOWN）

- `server.host` loopback 绑定（默认兼容）；
- `server.e2e` 配置 + 只读 `GET /api/__e2e/identity`（运行期计算 configSha256/dbPathHash，启用时强制 loopback，默认关闭；需补充 capability/initGuard 字段与监听归属校验配合）；
- `/api/set-password` 首次初始化原子/互斥保护或测试专用门禁 + 成功消费/关闭（目前不在源码中；当前行为不具备原子/一次性/限时保证）；
- 建议/需明确是否必选：`-config` 显式缺失 fail-fast；预检 YAML 字段级校验（server.host/e2e/nonce/runId/路径）及 role 环境标记；
- Harness 脚本、runId/HOME/严格清理/人工流程、失败 artifacts 脱敏；
- Mode A 测试脚本禁 mock/真实认证/fail-closed 端口适配；
- Mode B smoke 测试；
- CI 文件、`pet-test` runner 失败产物扩展、缓存/上传/临时 VM 配置（当前无 CI，FAIL）；
- SIGKILL / 脱离进程组 / 机器崩溃自动清理无保证（UNKNOWN）；Vite cache `node_modules/.vite` 未隔离（已声明限制）；CDP 可见性/生命周期模拟能力、local-stub 实际行为、真实浏览器时序稳定性均 UNKNOWN。

---

## 11. Mermaid 与正文一致性结论

- **格式/围栏**：4 个 `mermaid` 块、7 个代码块围栏对（14 条围栏线）全部闭合；`flowchart TB` 与 3 个 `sequenceDiagram` 的 `loop/alt/else/opt/end` 嵌套结构静态检查通过；本机无 mermaid/mmdc，渲染器级验证 UNKNOWN。
- **语义一致性**：**FAIL**（见 R2-06-1/2/3/4）：
  - 执行时序图 L706 对 Mode A 仍画 `C->>B` 直连，与 Mode A 经 Vite 代理路径矛盾；
  - `runId/nonce` 声明（L378）与 `WB_E2E_RUN_ID` 环境、pids/artifacts 使用矛盾；nonce 暴露模型描述失准（identity 端点未鉴权返回 nonce）；
  - `config.Load` fail-fast 必选/可选跨章节口径矛盾；
  - Phase R "完全只读"需限定为 HTTP 探测只读（启动迁移写临时 DB/static，非真实数据）；
  - 架构图 H→V 标签可进一步拆清 `/` 由 Vite 与 `/api/__e2e/identity` 经 Vite 代理。
- **已正确同步部分**：启动时序图体现 Phase R/I 分离与直连后端单发初始化；清理时序图体现严格归属校验与失败保留/成功清理；未实现能力在图/表中标注前置或 UNKNOWN；未见把未实现能力标为当前 PASS。

---

## 12. Git 分支、HEAD 与工作区状态

- 分支：`main`
- HEAD：`9bb61b3`（`feat(pet): 完成阶段 9.2B 2D 桌宠与按需快照刷新验收`，2026-12-17 17:56:06 +0800）
- 审查开始时工作区 5 个未跟踪文件；本次仅新增本 R2 审查报告后共 6 个未跟踪文件，无已跟踪文件修改：
  - `?? frontend/src/pet2d/docs/STAGE10_1A_1_TEST_INFRASTRUCTURE_INVESTIGATION.md`
  - `?? frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_DESIGN.md`（未修改）
  - `?? frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW.md`（未修改）
  - `?? frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW_R2.md`（本次唯一新增）
  - `?? frontend/src/pet2d/docs/STAGE10_PRODUCT_AND_ARCHITECTURE_ROADMAP.md`
  - `?? frontend/src/pet2d/docs/STAGE10_ROADMAP_FINAL_REVIEW_REPORT.md`
- 未修改设计报告或上一轮审查报告；未修改源码/测试/配置/依赖/CI；未启动/停止服务；未访问数据库；未安装依赖；未执行 git add/commit/push；未部署。

---

## 13. 声明

本次为只读独立审查，仅新增本报告；**未实施 Harness，未进入 Stage 10.1A-3**。等待审核。
