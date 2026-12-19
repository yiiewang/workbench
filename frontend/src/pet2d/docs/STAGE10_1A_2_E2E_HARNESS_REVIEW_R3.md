# 阶段 10.1A-2：E2E Harness 设计第三轮独立审查报告（R3）

> 审查日期：2026-12-17。
> 项目路径：`/data/workspace/tmp/workbench`。
> 审查对象：`frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_DESIGN.md`（当前 1083 行，SHA-256 `5e7092f34d343db6f9c711da81f36bb2a3d0b75d54d60a492fdabfb85c971a69`）。
> 参考：`frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW_R2.md`、`STAGE10_1A_2_E2E_HARNESS_REVIEW.md`、`STAGE10_1A_1_TEST_INFRASTRUCTURE_INVESTIGATION.md` 及当前源码（只读核对）。
> 审查方式：只读检查设计文档、既有审查报告和相关源码；新增本 R3 报告，不修改设计、既有报告、源码、测试、配置、依赖或 CI。未启动/停止任何服务，未访问或修改数据库，未安装依赖，未执行 `git add/commit/push`，未部署，未开始 Stage 10.1A-3。
> 判定规则：`PASS` = 设计逻辑完整、未发现阻断/高危缺口且源码依据一致；`FAIL` = 存在安全/逻辑矛盾、关键设计缺失或未闭环项；`UNKNOWN` = 现有证据不足以验证（尤其当前源码尚不存在的能力，不将设计目标当作现状）。

---

## 0. 总体结论

**总体结论：FAIL（存在 1 项 BLOCKER、2 项 HIGH 设计缺口；需再次修订设计后再评审，当前不满足进入 Stage 10.1A-3 的条件）。**

| 审查领域 | 结论 | 关键依据摘要 |
|---|---|---|
| **R3-01 Linux socket↔PID 归属** | **FAIL** | `/proc` 校验链、六类威胁模型、Go/Vite 分别验证、Mode A/B 等已加入，但未识别**同一 socket inode 被多个 PID 继承/持有**（仅检查目标 PID 持有 inode 与 `/proc/net/tcp` 唯一 LISTEN 条目，不能证明响应只来自目标 PID）；`/proc/<pid>/stat` starttime 字段计数表述有误/歧义（实际在 `)` 后第 20 个字段/总体第 22 字段）；Mode A 代理配置运行期变化仅间接检测。 |
| **R3-02 初始化状态机与持久化安全** | **FAIL** | 状态机、CLOSED 持久化、运行时能力字段、原子临界区方向正确，但“**无状态 → OPEN**”未区分全新 DB 与已有数据 DB，未定义状态记录缺失/损坏/不一致的 fail-closed 处理；`OPEN` 报告 `initStatePersisted=true` 却无 OPEN 行原子创建/持久化证明；已有空密码激活分支（`server.go:347-375`）在 state 丢失时可能被利用。Step A 条件更新/跨进程验收仍不够明确。 |
| **R3-03 IdentityGuard 生命周期与 TOCTOU** | **FAIL** | 子进程退出事件、关键阶段重验、abort、不新增 PetRuntime/PetLayer 方向正确；但缺少对 Vite **同 PID 内部重启/代理配置变化**的检测，guard 仅在关键阶段触发，运行中的阻塞 HTTP 不能真正取消；退出事件机制（pidfd/SIGCHLD/wait）与 AC-28 的 fallback/UNKNOWN 口径存在不一致。 |
| **R3-04 nonce、runId 与身份协议** | **PASS（附 LOW 边界）** | CSPRNG、每实例新生、`X-E2E-Nonce` 请求头、恒时比较、响应不回显、runId 明示非秘密、identity 运行时能力/状态字段方向正确；外部服务以旧 config 重启时旧 nonce 仍被服务接受，除非 Harness 在 guard 中检测并销毁，属于需补充说明的残余窗口。 |
| **R3-05 Mode A/B、资源隔离、CI** | **PASS（实现 UNKNOWN）** | Mode A/B 路径、dist 依赖、Go/Vite 独立验证与 readiness、runRoot/HOME/XDG/DB/日志/static/profile/artifacts、严格清理与 PGID 边界、AI/schedule/email、CI 设计均保留；R2-03/04/05 原有 PASS 结论未被破坏。 |
| **R3-06 全文一致性与 Mermaid** | **FAIL** | R2-06-1~5 原问题已修复，但仍有：R5 成功判据引用未定义字段 `capabilities/initState`（identity JSON 实际为 `initGuard*`/`initEndpointState`）；AC-28 出口事件要求与 fallback UNKNOWN 口径冲突；初始化状态机/Step A/Step B/失败恢复未在 Mermaid 中体现（无 `stateDiagram`）；AC-27~30 顺序插在 AC-23 前；§14 未跟踪文件数（6）与当前工作区（7，含 `1.md`）不一致。 |

**R2 修订复核状态**：

| 原审查项 | 状态 | 说明 |
|---|---|---|
| **R2-01** | **FAIL** | 原 R2-01-1~3（socket 归属、五类威胁模型、运行期守卫）已有对应设计；但 R3-01 发现 socket 持有者唯一性不足（R3-H01）及 stat/proxy 细节缺口，核心“独立归属证明”尚未完全闭环。 |
| **R2-02** | **FAIL** | 运行时能力门控、状态机、CLOSED 拒绝、单调单发、后置只读核验已加入；但“无状态→OPEN”与缺失/损坏状态处理为 BLOCKER（R3-B01），跨进程条件转换/验收仍不充分。 |
| **R2-06** | **FAIL** | R2-06-1~5（执行图 Mode A 路径、runId/nonce 可见性、`config.Load` fail-fast 口径、Phase R 限定、架构图拆分）均已修复；但 R3-06 新发现 R5 字段名、AC-28 口径、状态机图示缺失等一致性问题，仍需文字修订。 |
| **R2-03** | **PASS（保持）** | role 环境标记、字段级预检、PGID leader 防复用、fail-fast 可选口径已同步；隔离/清理/人工流程完整，无新破坏。 |
| **R2-04** | **PASS（保持）** | Mode A 请求与响应均经 Vite、Mode B 同源、dist 依赖、Vite/Go 独立 readiness、Mode B smoke 边界保持；socket 归属依赖继承 R3-01 发现。 |
| **R2-05** | **PASS（保持）** | CI job 依赖/构建/cache/脱敏/清理边界保持；新增 role/guard 设计未破坏 CI 方案；当前无 CI 仍为 FAIL/UNKNOWN。 |

---

## 1. 审查范围、环境与只读证据

- 分支：`main`；HEAD：`9bb61b3`（`feat(pet): 完成阶段 9.2B 2D 桌宠与按需快照刷新验收`，2026-12-17 17:56:06 +0800）。
- 审查开始时工作区：无已跟踪修改；7 个未跟踪文件：`frontend/src/pet2d/docs/1.md`（非本任务文件，未修改）、`STAGE10_1A_1_TEST_INFRASTRUCTURE_INVESTIGATION.md`、`STAGE10_1A_2_E2E_HARNESS_DESIGN.md`（审查对象，未修改）、`STAGE10_1A_2_E2E_HARNESS_REVIEW.md`、`STAGE10_1A_2_E2E_HARNESS_REVIEW_R2.md`、`STAGE10_PRODUCT_AND_ARCHITECTURE_ROADMAP.md`、`STAGE10_ROADMAP_FINAL_REVIEW_REPORT.md`。
- 设计文档 SHA-256：`5e7092f34d343db6f9c711da81f36bb2a3d0b75d54d60a492fdabfb85c971a69`；R2 报告 SHA-256：`0dbcb7da783ce80cd624e606f87e5ff3a6c6a2ae6eee89c4e3e13742b895cbc5`。
- 关键源码只读证据：
  - `internal/server/server.go:321-420`：`/api/set-password` 当前实现；已有用户空密码激活分支 `:347-375`；首管理员 `HasAnyUser` 检查与 `EnsureOrg`/`UpsertUserWithEmail` 分离 `:378-419`；`setupToken` 仅配置非空时校验 `:388-394`。
  - `internal/server/routes.go:29-30`：`/api/set-password` 为公开路由；`grep __e2e|health` 未发现现有 identity 探针；无 `/api/__e2e/identity`。
  - `internal/db/users.go:176-188,326-331,501-535`：`UpsertUserWithEmail`/`HasAnyUser`/`CreateUser` 使用 `d.conn` 独立 SQL，未处于同一事务；`db/db.go:146-160` 设置 `MaxOpenConns(1)`、执行 `migrate` 与 `markInterruptedRuns`。
  - `cmd/workbench/main.go:44-53,92,102-112`：`-config` 加载；实际访问日志为 `preview.log`；当前绑定 `:<port>` 全接口，`server started` 日志打印在 `app.Run` 之前。
  - `internal/config/config.go:380-389,494-496,521-523`：配置文件不存在时 `Load` 返回 `DefaultConfig()`；布尔字段仅 `true` 覆盖的合并限制。
  - `embed.go:10`、`.gitignore:39`、`frontend/vite.config.ts:56,69-78`、`frontend/src/App.vue:31-61`：Go embed 依赖 `frontend/dist`；Vite `/api` 代理读取 `VITE_API_TARGET`；DEV 钩子仅 `import.meta.env.DEV`。
  - `internal/server/server.go:83-95`、`internal/db/db.go:152-160`：启动时 SQLite 迁移/interrupted 标记、静态/过程数据清理等仅作用于临时 runRoot（支持设计对 Phase R 的限定）。
  - 本次只读 `/proc` 观察：`/proc/net/tcp` 表头列与设计解析列一致（`local_address` 第 2 列、`st` 第 4 列、`inode` 第 10 列；样例 `local_address=0100007F:B24B`、`st=0A`）；`/proc/<pid>/stat` 去掉 `)` 及之前后有 50 个字段，starttime 位于 `)` 后第 20 个字段（0-based index 19，整体第 22 字段），与设计 L498 的表述存在计数歧义。

---

## 2. R3-01～R3-06 逐项审查结论

### 2.1 R3-01 Linux socket 与 PID 归属证明【FAIL】

**已确认的有效改进**：

- §4.6（L459-477）逐项覆盖六类威胁：普通端口竞争、同机其他 Workbench、残留旧 Harness、非恶意错误配置、恶意同 UID、root/管理员；明确不防御恶意同 UID/root，不夸大 nonce/PID/哈希安全性。
- §4.7.1（L485-506）给出了具体字段：`/proc/net/tcp`（及 `tcp6`）中 `st=0A`、`local_address=0100007F:<hexPort>` 唯一 LISTEN 条目 → `inode`；目标 PID `/proc/<pid>/fd/*` 的 `socket:[inode]`；PID `/proc/<pid>/stat` starttime、cmdline、cwd、environ 中 `WB_E2E_RUN_ID`/`WB_E2E_ROLE`；Go 与 Vite 分别验证；`ss` 仅作可选交叉核对，不降级替代 `/proc`；权限不足/格式错误/多监听者/工具不可用 fail closed；macOS/Windows 标注 UNKNOWN/fail closed。
- Mode A 读取 Vite 进程环境 `VITE_API_TARGET` 精确值并核对经 Vite 代理的 identity 与直连后端一致；Mode B 校验 Go 监听归属及浏览器实际 origin（§4.3.2 R5/R6、§4.7.1、§6.1/§6.2）。
- `nonce` 定位已修正为请求绑定/新鲜度，不作为归属或安全认证证明（§4.3.1、§3.3、§4.6）。

**发现**：

| ID | 严重级别 | 位置 | 问题与影响 | 建议 |
|---|---|---|---|---|
| **R3-H01** | **HIGH** | §4.7.1 L487-505；§4.3.2 R2 L417；AC-27 L1013 | 仅验证目标 PID 的 fd 表中存在监听 inode，以及 `/proc/net/tcp` 中存在唯一 LISTEN 条目；**没有识别同一 inode 被其他 PID 继承/持有**（例如目标进程 fork 出子进程、dup 监听 fd、或外部进程共享监听 socket）。同一监听 inode 可被多个进程持有并竞争 `accept`，响应可能来自非目标 PID；当前检查仍通过。设计要求的“区分多个 LISTEN inode、多个监听进程和同一 FD 继承关系”未闭环；非恶意 wrapper/fork 场景也可能触发（恶意同 UID 不在威胁模型内，但不能把可见继承导致的歧义当作已验证归属）。 | 枚举可访问 PID 的 `/proc/<pid>/fd/*` 查找该 inode 的**所有持有者**；若除目标 PID 外仍有存活持有者（或无法完成所有者排除且无法确认隔离）→ fail closed/标记 `socket_ownership_ambiguous`；在报告/AC-27 中补充“多持有者/继承 fd”故障注入（fork 继承监听 fd、dup 共享）并明确不可访问 namespace/UID 的残余边界。 |
| **R3-M01** | **MEDIUM** | §4.7.1 L498；对照本次 `/proc/<pid>/stat` 观察 | 文案写“解析最后 `)` 之后字段，第 22 个字段 starttime”。Linux `/proc/<pid>/stat` 的 starttime 是**整体第 22 字段/comm 后第 20 字段（0-based index 19）**；若实现按“` )` 后第 22 个”读取会读错字段（本次观察 `after[19]` 为 starttime，`after[21]` 为其他字段）。会导致归属校验误判或不可预测地 fail closed。 | 明确固定解析规则（按 Linux `proc_pid_stat(5)` 字段序号 22，或 comm 后 index 19）并校验字段数/格式；用含空格/括号 comm 的测试 fixture 验证。 |
| **R3-M02** | **MEDIUM** | §4.7.1 L487-506、§4.8 L535；AC-30 L1016 | Mode A 只验证 Vite 进程/监听 socket/环境 `VITE_API_TARGET` 与 `/api/__e2e/identity` 经代理响应；**未验证 `vite.config.ts` 文件内容/代理路由表在运行期间是否变化**。Vite dev server 对配置文件变化可在同一 Node PID 内重启内部 server（不产生子进程退出事件）；guard 只在关键阶段检查，期间可能已发出经新代理的请求；无法直接证明所有 `/api/*` 路由仍指向同一后端。 | 计算并记录 `vite.config.ts` 及其引用构建配置的哈希（或至少在 guard 中复核代理目标/路由配置），将变化视为身份失效并 fail closed；明确 Vite 同 PID 重启的检测方式（监听 inode/配置哈希）及测试。 |
| **R3-M03** | **LOW** | §4.7.1 L496 | 要求 `/proc/net/tcp` 与 `/proc/<pid>/fd` 属于同一网络命名空间，并称无法确认即 fail closed，但未指定如何确认（没有给出 `/proc/<pid>/ns/net` 与 `/proc/self/ns/net` 的 device/inode 比较或其他机制）；实现者可能只检查“namespace 一致”文字而无独立证据。 | 明确比较 `/proc/self/ns/net` 与 `<pid>/ns/net` 的 `stat`/`readlink` 标识，或在已知同 namespace/容器边界时记录假设并 fail closed；测试 namespace 不一致场景。 |

**结论：FAIL**（R3-H01 属于归属证明核心缺口；R3-M01 是具体 OS 字段解析错误/歧义；R3-M02 影响 Mode A 代理配置变化检测）。

### 2.2 R3-02 初始化状态机与持久化安全【FAIL】

**已确认的有效改进**：

- §5.1.1（L556-567）引入运行时能力门控字段（`identityProtocolVersion:2`、`initGuardProtocolVersion:1`、`initGuardEnabled`、`initEndpointState`、`initStatePersisted`），Harness 在 POST 前逐项验证协议/守卫版本、启用、OPEN+persisted、socket 归属、DB 路径、Mode A 代理一致；不再仅凭 config 布尔判断。
- §5.1.2（L571-593）定义 `DISABLED → OPEN → INITIALIZING → CLOSED`；要求 CLOSED 持久化、重启保持、残留 INITIALIZING 启动 fail-closed 转 CLOSED、CLOSED 拒绝 `/api/set-password` 含空密码激活分支；临界区清单覆盖用户/管理员/组织/创建/状态；明确不依赖 `MaxOpenConns(1)`；Step B 将创建与 CLOSED 放同一事务；失败回滚、当前进程依赖状态非 OPEN 拒绝后续（符合 R3-02 #7 方向）。
- §5.1.3（L595-604）列出并发双请求、重复请求、中途/DB 失败、重启、超时成功等验收；§5.1.4（L606-624）Harness 单发、不重试、成功后只读 identity 核验 CLOSED、清除 setupToken、歧义销毁 runRoot。
- 明确全部服务端能力当前源码不存在，列为 `IMPLEMENTATION PREREQUISITE`；现有源码 `setupToken` 非一次性、非事务（`server.go:321-420`；`db/users.go:176-188,326-331,501-535`）未被描述为已具备。

**核心缺陷**：见 §3 的 **R3-B01（BLOCKER）**；另外：

| ID | 严重级别 | 位置 | 问题与影响 | 建议 |
|---|---|---|---|---|
| **R3-M04** | **MEDIUM** | §5.1.2 L588-593；§5.1.3 L595-604 | 跨进程并发：设计要求 `BEGIN IMMEDIATE` + 写事务内读取 `OPEN`，方向正确；但未明确要求条件更新（如 `UPDATE init_state SET state='INITIALIZING' WHERE state='OPEN'` 并校验 `RowsAffected==1`），且 §5.1.3 只写“两个初始化请求同时到达”，未明确跨**两个独立进程/数据库连接**验收；进程内互斥锁不能保障多实例场景。 | 明确规定数据库层条件状态转换/受影响行数检查（即使有写事务也强制 CAS），并增加两个独立 server 进程/连接同时初始化的测试、Step A 后/Step B 前崩溃测试。 |
| **R3-M05** | **MEDIUM** | §5.1.2 L573、577-579、588-593 | ① “无状态 → OPEN”同时 `OPEN` 报告 `initStatePersisted=true`，但没有规定**原子插入/持久化 OPEN 记录**的机制；无记录时“已持久化”不成立。② 残留 `INITIALIZING → CLOSED` 的“原子转为/视为”表述不够精确，需明确条件更新、受影响行数、幂等性与启动时先持久化再开放 HTTP/identity 的顺序，否则崩溃恢复可能状态不明。 | 定义启动状态初始化事务/表约束；OPEN 必须持久化后才报告 `initStatePersisted=true`；启动恢复显式执行条件 `WHERE state='INITIALIZING'` 的幂等 CLOSED 转换并验证后才开放 identity；状态缺失/损坏/未知一律 fail closed（详见 R3-B01）。 |
| **R3-M06** | **LOW/MEDIUM** | §5.1.2 L592；源码 `server.go:347-375` | 设计要求 CLOSED 拒绝空密码激活分支，但未明确说明守卫必须拦截 `/api/set-password` 的**所有分支**（现源码在存在用户且 `pwdHash==""` 分支无需旧密码即可设置密码并登录）。这是依赖实现的前置条件；若实现只拦“首管理员创建”分支，激活旁路仍在。 | 明确守卫在所有分支前统一检查状态（非 OPEN 一律拒绝），并增加“已有空密码用户 + CLOSED/INITIALIZING”拒绝测试及源码测试证据。 |

**结论：FAIL**（R3-B01 阻断；即使修复，跨进程 CAS/OPEN 持久化/全分支拦截仍需明确）。

### 2.3 R3-03 IdentityGuard 生命周期与 TOCTOU【FAIL】

**已确认的有效改进**：

- §4.8（L529-546）明确 Harness-only `IdentityGuard`，不新增 PetRuntime/PetLayer；子进程退出监控优先 `pidfd`/阻塞 wait/SIGCHLD（明确不引入固定高频轮询）；guard 在 spawn 后、Phase R/I 前后、Vite 启动/ready、关键测试/写操作前后触发；核验 PID/starttime/runId/role/socket inode/identity/origin/初始化状态；失败 fail closed、不换端口/不自动重启/不复用旧身份；文档承认残余 TOCTOU（§4.7.3 L525），未声称检查可消除全部竞态。

**发现**：

| ID | 严重级别 | 位置 | 问题与影响 | 建议 |
|---|---|---|---|---|
| **R3-H02** | **HIGH** | §4.8 L532-546；§4.7.1 L502-505；§4.3.2 R5 L420；AC-28 L1014 | 退出事件只覆盖**子进程退出**；Vite dev server 因 `vite.config.ts` 等配置变化可在**同一 PID** 内重启内部 HTTP server/重载代理配置，不触发子进程退出事件；设计没有检测 Vite 配置/内部 server 重启的独立机制。guard 仅关键阶段触发，正在执行的测试/请求窗口内无法及时发现代理目标变化；`abort_event` 只在 CDP 轮询循环检查，不能保证取消已阻塞的 HTTP/WebSocket/写请求；与“立即中止未完成测试、禁止后续写请求”的要求存在窗口。 | 补齐 Vite 配置/代理路由哈希监控与同 PID 重启检测；定义可中断的 HTTP 请求/等待取消机制（超时、连接中断、写请求前后 guard）；将“已发送但未完成请求”的残余风险明确为 UNKNOWN/边界并测试；AC-28 验收应要求配置变更/代理变化故障注入。 |
| **R3-M07** | **MEDIUM** | §4.8 L532；AC-28 L1014 | 退出监控机制边界未完全明确：`Popen.wait()`/`waitpid` 只能回收特定子进程，`SIGCHLD` 处理/回收可能与其他 wait 冲突，`pidfd_open` 可用性随内核/环境变化；设计只说“优先…退化…若仍不可用则标 UNKNOWN/只在阶段检查”，但 AC-28 仍把“子进程退出事件（阻塞 wait/pidfd/SIGCHLD，无高频轮询）”列为 PASS 判据，二者矛盾；fallback 降级时 AC-28 不应被判定 PASS。 | 指定每个子进程统一的退出监控抽象/所有权（避免多处 wait 竞争）；在 AC-28 中分层：pidfd/可靠事件缺失时状态为 UNKNOWN/partial，不得用阶段轮询冒充即时监控；增加 fallback 故障注入测试。 |

**结论：FAIL**（R3-H02 影响 Mode A 代理变化/运行期取消；R3-M07 使验收口径不一致）。

### 2.4 R3-04 nonce、runId 与身份协议【PASS（附 LOW 边界）】

- **已确认**：§3.3 L323-327、§4.3.1 L381-410：nonce 由 Harness CSPRNG（建议 `secrets.token_hex(32)`）生成；每 run、每实例启动/重启/端口重试重新生成并重写临时 config；只存内存+config(0600)；仅通过 `X-E2E-Nonce` 请求头发送、恒时比较、缺失/错误 404/403、响应不回显；不写入普通环境变量、命令行、pids、日志、artifacts、浏览器；同 UID 可读 config 的信任边界明确。`runId` 明示非秘密关联 ID，允许出现在 config/env/pids/artifacts/log。`identity` 运行时能力/状态字段要求来自实际守卫与已提交持久化状态，不读取配置回显；`identityProtocolVersion:2`/`initGuardProtocolVersion:1` 版本校验明确。
- **LOW 边界**（R3-04-L01）：§4.3.1 L386 / §3.3 L325 声称旧 nonce “立即失效”，但若外部进程以**同一旧 config**重启服务（非 Harness 触发的重启），服务仍会接受旧 nonce 直到 Harness 在 guard 检测到 PID/starttime/socket 变化并中止/销毁 runRoot；这是已承认的 TOCTOU/外部重启边界。建议明确措辞为“Harness 控制的实例重启/重试立即失效；未受控服务重启在 guard 检测后 fail closed”，并测试旧请求在检测前不被继续使用。
- **结论：PASS**（职责/可见性/头绑定/不回显已闭环；LOW 边界需说明，不阻断）。

### 2.5 R3-05 Mode A/B、资源隔离与 CI 兼容性【PASS（实现 UNKNOWN）】

- **Mode A**：§2.3、§6.1 与执行时序图（§10.2 L865-903）明确 `Browser → Vite → /api proxy → Go`；请求和响应均经 Vite（`C->>V`、`V->>B`、`B-->>V`、`V-->>C`）；Vite `/api` 代理源 `frontend/vite.config.ts:56,69-78` 已核对；Go embed 依赖 `frontend/dist`（`embed.go:10`、`.gitignore:39`），Mode A/B 均先构建 dist（§4.1.1）。
- **Mode B**：§6.2 不启动 Vite；浏览器直接访问 `http://127.0.0.1:<backendPort>` 同源 embed 页面与 `/api`；无 DEV hooks（源码 `App.vue:31-61` 仅 DEV）；smoke B-01~B-05 与退出条件明确；与 Mode A 验收边界表（§6.3）避免重复。
- **隔离/清理**：§3.1/3.2/3.3、§4.1/4.2、§4.4/4.5、§7 保留并补充 `WB_E2E_ROLE`、`WB_E2E_RUN_ID`、角色/socket 严格判据、PGID leader 不存在不杀组、人工只读核验流程；`preview.log` 与源码 `cmd/workbench/main.go:92` 一致；SQLite/WAL/SHM、static、logs、profiles、home、artifacts 位于 runRoot；明确 `frontend/node_modules/.vite` 未隔离限制。
- **副作用边界**：§5.3/§6.4、§9：AI off 源码回退（`aipet.go:196-200`）、local-stub 仅 loopback、preflight gateway URL/端口校验、禁止 real；schedule/email 关闭与启动日志断言；不加载仓库 `.env`/`config.yaml`。
- **CI**：§8 保留 `go-test`/`pet-test`/`pet-real-e2e` 独立 job、dist 构建顺序、缓存键不缓存 dist/runRoot/DB/profiles/artifacts、失败产物脱敏、成功/失败/超时/取消清理边界、当前无 CI 的 FAIL/UNKNOWN 事实；新增 role/guard 未破坏 CI 方案。
- **R2-03/04/05 结论保持 PASS**：R2-03 的 role/预检/PGID/fail-fast 建议已补强；R2-04 Mode A/B 边界未被 R2-01/02 修改破坏；R2-05 CI 设计未被破坏。遗留实现 UNKNOWN 与原有平台/缓存边界（Vite cache、`-config` fail-fast 可选、CDP 可见性等）继续保留。
- **注意**：R3-H02 / R3-M02 的 Vite 运行期配置变化和同 PID 重启问题属于 R3-01/03 新发现，不推翻 Mode A/B 路径设计本身；R2-04 结论仍 PASS，但依赖 R3-01/R3-03 修复。

### 2.6 R3-06 全文一致性与 Mermaid【FAIL】

- **R2-06 原 5 项已修复**：执行时序图 Mode A 路径正确；nonce/runId 可见性统一；`config.Load` fail-fast 统一为“预检字段校验必选 + fail-fast 可选加固”；Phase R 限定为“HTTP 探测只读、后端启动迁移只写临时 DB/static”；架构图拆清 Vite `GET /` 与经代理 identity；全文未把未实现能力写成现状。
- **新发现**：
  1. **R3-M08（MEDIUM）**：§4.3.2 R5 成功判据 L420 写“返回与 R3 完全一致的 `...startedAt/capabilities/initState`”；但 §4.3.1 identity JSON（L393-404）没有 `capabilities`/`initState` 字段，实际为 `initGuardProtocolVersion`/`initGuardEnabled`/`initEndpointState`/`initStatePersisted`。可能误导实现与断言；应逐字段列出实际 JSON 字段名。
  2. **R3-M09（MEDIUM）**：初始化状态机/Step A/Step B/失败恢复/缺失状态未在 Mermaid 中表达（全文 4 个 Mermaid 块无 `stateDiagram-v2`）；§10.1 启动时序只画 Phase I 的 OPEN 门控与 CLOSED 后置核验，未画 DISABLED/INITIALIZING/Step A/B 事务边界/失败回滚/重启恢复；与正文不直接矛盾但可执行性/可审查性不足。建议增加初始化状态机图及失败路径分支。
  3. **R3-M10（LOW）**：AC-27~30 行插在 AC-22 后、AC-23 前（文档顺序 `...21,22,27,28,29,30,23,24,25,26`）；30 项齐全、无重复，但序号不连续，自动化/审查定位不便。建议按 AC-01~AC-30 顺序重排。
  4. **R3-M11（LOW）**：§14 L1026 写工作区 6 个未跟踪文档；审查开始时实际为 7 个（含 `1.md`，非审查新增），文档状态快照已过期；建议改为不硬编码数量或按当前状态更新（不改其他文件）。
  5. **R3-M12（LOW）**：§4.3.2 R2 L417 只列 `/proc/net/tcp`，§4.7 同时要求检查 `tcp6`；R5 L420 也未列出 Vite 的 `tcp6` 检查；建议验收判据显式包含 `/proc/net/tcp6` 与 IPv6 其他监听者的 fail closed 测试（与 §4.7 一致）。

### 2.7 逐项结论汇总

| 项目 | 结论 |
|---|---|
| R3-01 | **FAIL** |
| R3-02 | **FAIL** |
| R3-03 | **FAIL** |
| R3-04 | **PASS（附 LOW 边界）** |
| R3-05 | **PASS（实现 UNKNOWN）** |
| R3-06 | **FAIL** |

---

## 3. BLOCKER / HIGH 问题详述（证据、影响、建议）

### 3.1 R3-B01（BLOCKER）：初始化状态记录缺失/损坏/不一致被当作 OPEN，导致已有数据库可重新开放初始化

- **证据**：
  - 设计 §5.1.2 L576-579 明确规定：`CLOSED → 保持 CLOSED`；`INITIALIZING → 启动时原子转为/视为 CLOSED`；**“无状态 → OPEN”**；`DISABLED` 不提供守卫。设计没有定义“无状态”与“全新数据库/已有数据库/状态记录缺失/损坏/不一致”的区分，也没有对未知状态值、读取错误、状态表缺失、状态记录与用户/组织数据不一致的 fail-closed 分支。
  - 设计 §5.1.2 L573 称 `OPEN` 时 identity 报告 `initStatePersisted=true`，但没有规定必须存在已原子持久化的 OPEN 记录；无记录时 `true` 无依据。
  - 当前源码 `/api/set-password`（`internal/server/server.go:347-375`）对**已存在且 `pwdHash==""` 的用户**存在无需旧密码直接设置新密码并 `respondLogin` 的分支；`:378-419` 的首管理员创建路径仅通过 `HasAnyUser`（`db/users.go:326-331`）保护；`setupToken` 仅当 `AdminSetupToken != ""` 时校验（`:388-394`）。
- **影响**：若已有 Workbench 数据库的用户/组织/业务数据仍在，但初始化状态记录因升级、迁移遗漏、误删、回滚、损坏/未知值而缺失，服务按设计把状态设为 `OPEN` 并可能向 Harness 报告 `OPEN/persisted=true`。Harness 会通过 Phase I 运行时门控，随后：
  - 可激活已有空密码账户（绕过旧密码），取得登录态；
  - 若库内无用户但存在组织/业务数据，可创建首个管理员；
  - 破坏“初始化状态记录缺失/不一致必须 fail closed”的安全目标，也不满足 R3-02 #2/#3/#4/#10。
- **建议**：
  1. 将“全新数据库”定义为可验证事实（刚完成 schema 迁移、无任何 users/orgs/业务数据、无初始化状态记录），且仅在此时以事务创建并持久化 `OPEN` 记录/marker；随后才允许 identity 报告 `OPEN`/`initStatePersisted=true`。
  2. 已有数据且状态记录缺失、状态值未知、表/键损坏、读取失败、状态与用户/组织数据不一致 → **fail closed**（启动拒绝或持久化为 `CLOSED` 并拒绝初始化，记录明确错误/诊断，不默认 OPEN）。
  3. 对 `CLOSED`/`INITIALIZING` 拦截必须在 `/api/set-password` 所有分支（包括已有用户改密/空密码激活）之前执行；增加状态删除/损坏/未知值/已有空密码用户/已有无用户组织数据等测试用例。

### 3.2 R3-H01（HIGH）：socket↔PID 归属未识别同一 socket inode 被多个 PID 持有/继承

- **证据**：设计 §4.7.1 L487-505 要求 `/proc/net/tcp` 中目标端口唯一 LISTEN 条目并取 inode，再检查目标 PID `/proc/<pid>/fd/*` 中存在 `socket:[inode]`；§4.3.2 R2 L417 同样只验证目标 PID 持有；AC-27 L1013 仅列“唯一 LISTEN inode 与目标 PID fd 匹配”。未要求遍历其他 `/proc/<pid>/fd/*` 检查同一 inode 的其他持有者；也未区分监听 socket 的 fd 被 fork/dup 继承或多个进程共享的情形（多个 LISTEN inode/多个 LISTEN 条目会 fail closed，但**同一 inode 多持有者**不会被发现）。
- **影响**：若目标进程的监听 socket 被另一个进程继承/持有（非恶意 wrapper/fork/dup 也可能发生，或恶意同 UID 虽不在威胁模型但也不应被误报为已验证），内核可在多个持有者间分配/接受连接，Harness 看到目标 PID 持有 inode 并不能证明实际 HTTP 响应由目标 PID 产生；与“独立归属验证/多持有者 fail closed”的目标不符。
- **建议**：
  - 在检查监听 inode 后，枚举当前可访问 PID 的 `/proc/<pid>/fd/*` 查找同一 `socket:[inode]`；除目标 PID 外存在其他持有者 → `socket_ownership_ambiguous` fail closed。对不可访问 namespace/UID 的进程无法排除时，明确这是残余边界（在受信任单一用户/CI VM 前提下的限定）或提供更强隔离（独立 PID/用户/容器）；在 R3 文档/AC-27 中补充 fork 继承监听 fd、dup 共享等故障注入测试。
  - 同时修正 R3-M01 的 stat 字段解析，避免归属检查错误。

### 3.3 R3-H02（HIGH）：IdentityGuard 无法覆盖 Vite 同 PID 内部重启/代理配置变化，且运行中请求取消有限

- **证据**：§4.8 L532 退出事件针对“子进程退出”；L542 仅在关键阶段前触发 guard；L545 `abort_event` 由“CDP 轮询循环检查”；§4.7.1 L502-505 的 Mode A 验证为启动 readiness 与关键阶段重验，验证 Vite socket/PID/env 和 `/api/__e2e/identity`，但未验证 `vite.config.ts` 内容/代理路由配置哈希或 Vite 同 PID 内部 HTTP server 重启；§4.3.2 R5 L420 仅要求启动 ready 时代理 identity 与后端一致。源码 `frontend/vite.config.ts:69-71` 中 `/api` 代理使用 `API_TARGET`；设计未记录/监控配置内容变化。
- **影响**：Vite 开发服务器在配置文件变化等情况下可在同一 Node PID 内重启内部服务/重新读取代理配置（不触发子进程退出事件）；guard 只在关键阶段检查，未受控窗口内可能已发出经变化代理的请求，无法满足“服务重启、代理目标变化立即中止未完成测试/阻止后续写请求”的强要求；也影响 R3-01 Mode A 代理目标一致性的持续证明。
- **建议**：
  - 记录 `vite.config.ts`（及被引用的构建/代理配置）哈希，配置变化/内部 server 重启（监听 inode 变化）立即判定身份失效并 fail closed；在关键写请求前复核代理 identity 与配置哈希。
  - 明确可中断的运行期取消机制（CDP 等待/HTTP 请求超时/连接中断、写请求前 guard、`abort_event` 在阻塞等待中的检查）；边界上承认无法撤销已发送请求的残余 TOCTOU（标 UNKNOWN），但不得宣称绝对即时取消。
  - 增加 Vite 配置修改/代理目标变化/同 PID 重启/守卫中止测试。

---

## 4. MEDIUM / LOW 问题汇总

| ID | 级别 | 位置 | 摘要 | 建议 |
|---|---|---|---|---|
| R3-M01 | MEDIUM | §4.7.1 L498 | `/proc/<pid>/stat` starttime 字段计数表述错误/歧义（` )` 后第 22 个 vs 实际 comm 后 index 19/整体第 22） | 明确解析索引/字段名并做 comm 含空格/括号测试 |
| R3-M02 | MEDIUM | §4.7.1、§4.8 | Mode A 未监控 Vite 配置内容/代理路由变化，仅 env/socket/代理 identity 间接检测 | 增加配置哈希/代理路由校验并把变化视为 fail closed |
| R3-M03 | LOW | §4.7.1 L496 | 网络 namespace 一致性检测无具体接口/字段 | 比较 `/proc/self/ns/net` 与 `/proc/<pid>/ns/net` inode/device；无法确认即 fail closed |
| R3-M04 | MEDIUM | §5.1.2 L588-591、§5.1.3 | Step A 未显式要求条件更新/`RowsAffected`；多进程并发与崩溃验收不充分 | 强制 SQL 条件状态转换；增加独立进程/连接测试、Step A/B 崩溃测试 |
| R3-M05 | MEDIUM | §5.1.2 L573、578-579 | OPEN 无状态却报告 `initStatePersisted=true`，无 OPEN 持久化建立；`INITIALIZING→CLOSED`“转为/视为”不精确 | 显式初始化 OPEN 记录与持久化证明；明确条件幂等转换并验证后再开放 identity |
| R3-M06 | LOW/MEDIUM | §5.1.2 L592；源码 `server.go:347-375` | 未明确守卫拦截 `/api/set-password` 所有分支（尤其空密码激活），仅文字承诺 CLOSED 拒绝 | 明确全分支前置拦截与测试；修复 R3-B01 缺失状态问题 |
| R3-M07 | MEDIUM | §4.8 L532；AC-28 L1014 | 退出监控机制 fallback/等待所有权不明确；AC-28 仍要求退出事件，与允许 UNKNOWN/阶段检查降级冲突 | 定义统一 watcher；AC-28 分层 fallback/UNKNOWN；增加 fallback 故障注入 |
| R3-M08 | MEDIUM | §4.3.2 R5 L420；§4.3.1 L393-404 | R5 要求比对 `capabilities/initState`，identity JSON 无这些字段名（实际 `initGuard*`/`initEndpointState`/`initStatePersisted`） | 统一为准确字段清单，避免实现/断言错配 |
| R3-M09 | LOW/MEDIUM | §10.1-§10.3；§5.1.2 | 无初始化状态机/Step A-B 事务/失败恢复 Mermaid；仅时序图展示 OPEN/CLOSED | 增加 Mermaid `stateDiagram-v2` 与失败分支，保持正文一致 |
| R3-M10 | LOW | §13.2 L1012-1016 | AC-27~30 顺序插入 AC-22 与 AC-23 之间（30 项齐全无重复） | 按 AC-01~AC-30 顺序重排 |
| R3-M11 | LOW | §14 L1026 | 文档称 6 个未跟踪文档，实际当前 7 个（含 `1.md`） | 更新/取消硬编码数量（勿修改其他文件） |
| R3-M12 | LOW | §4.3.2 R2/R5 | R2/R5 判据未明确列 `/proc/net/tcp6` 与其他 IPv6 地址监听者 fail closed | 与 §4.7.1 对齐并加 IPv6 监听者测试 |
| R3-L01 | LOW | §4.3.1 L386；§3.3 L325 | “旧 nonce 立即失效”对外部进程以旧 config 重启场景不成立；需 guard 检测后 fail closed | 限定措辞并明确残余窗口；见 §2.4 |

---

## 5. 初始化状态转换表与失败场景矩阵（R3-02 要求）

### 5.1 状态转换表（设计要求 vs 现有源码）

> 现有源码 `server.go:321-420` **没有** `DISABLED/OPEN/INITIALIZING/CLOSED` 持久化状态机或 `initGuard`；下表“设计要求”来自 §5.1.2 的目标，需在 Phase 0 实现；当前源码状态列仅用于说明现状。

| 当前状态 | 触发/条件 | 设计要求下一状态 | 设计要求是否明确 | 审查结论/缺口 |
|---|---|---|---|---|
| （无守卫/生产默认） | `server.e2e.enabled=false` 或 `init_guard=false` | `DISABLED`（不注册 identity/拒绝初始化） | 是（L572、576-579） | 通过；需确认 `DISABLED` 不暴露 identity 能力且 Harness 门控拒绝 |
| `DISABLED` | 临时配置启用守卫且服务端真实初始化守卫 | `OPEN`（持久化记录） | 部分（L572、576-579） | 未明确 OPEN 记录原子创建/持久化；与 B01/M05 关联 |
| 全新空库 | 合法首次初始化请求到达（Phase I） | `OPEN → INITIALIZING`（Step A） | 是（L589） | 方向正确；需明确 SQL 条件更新、RowsAffected、跨进程测试（M04） |
| 已有数据但状态记录缺失/损坏/未知/不一致 | 启动读取状态或初始化请求 | 应 fail closed（拒绝/CLOSED） | **否**（L579 写“无状态 → OPEN”） | **R3-B01 BLOCKER**；可能重新开放初始化/空密码激活 |
| `OPEN` | 首个合法请求通过互斥锁+写事务确定为 OPEN | `INITIALIZING`（Step A 提交） | 是（L588-590） | 需条件 CAS/多进程验收（M04） |
| `INITIALIZING` | Step B 单事务完成创建并持久化 CLOSED | `CLOSED` | 是（L590-591） | 要求事务边界正确；需验证事务感知 DB 方法覆盖所有步骤 |
| `INITIALIZING` | 并发/重复初始化请求 | 拒绝（409/403），保持 `INITIALIZING` | 是（L574、589-591） | 通过（需实现条件状态检查） |
| `INITIALIZING` | Step B 失败/DB 写入失败 | 回滚，保持 `INITIALIZING`，当前进程后续拒绝；不回到 OPEN | 是（L591） | 通过（需测试不依赖重启） |
| `INITIALIZING` | 服务重启/启动恢复 | `CLOSED`（fail-closed，幂等持久化） | 部分（L578“原子转为/视为”） | 需明确条件更新/幂等验证/先持久化再开放 HTTP（M05） |
| `CLOSED` | 任意初始化/空密码激活请求 | 拒绝（403/409）；凭证失效 | 是（L575、592） | 设计覆盖；必须拦截所有 `/api/set-password` 分支（M06） |
| `CLOSED` | 服务重启 | 保持 `CLOSED` | 是（L575、577） | 通过（需持久化测试） |
| 任意非 `OPEN` | Step A 检查/写入 | 拒绝，无创建/无状态变化 | 是（L589、591） | 通过（需跨进程/并发测试） |

### 5.2 失败/异常场景矩阵

| 场景 | 设计要求的行为 | 现有源码事实 | R3 审查结论 |
|---|---|---|---|
| 两个初始化请求同时到达（同进程） | 仅一个进入 INITIALIZING，另一个拒绝；无重复 admin/org | 当前无守卫/原子事务（`server.go:348-419`、`users.go` 分步 SQL） | 设计方向正确；需 M04 条件更新及测试 |
| 两个初始化请求同时到达（跨进程/多连接） | SQLite 写事务/条件状态转换保证仅一个成功 | 当前无守卫；`MaxOpenConns(1)` 不能保证跨进程/跨语句原子 | 设计需明确 CAS 与多进程验收（M04） |
| 重复初始化请求（成功后） | CLOSED 拒绝；无新用户/组织 | 当前首个初始化后仍挂载 `/api/set-password`；空密码激活分支仍存在（`server.go:347-375`） | 设计有 CLOSED 拒绝；需全分支拦截与测试（M06） |
| 初始化中途失败/DB 写失败 | Step B 单事务回滚无部分管理员/组织；状态保持 INITIALIZING；当前进程拒绝后续；不自动重试 | 当前 `EnsureOrg`/`UpsertUserWithEmail` 非事务（`:404-419`） | 设计方向正确；需真实事务化 DB 方法；见 M04/M05 |
| 服务重启（CLOSED 后） | 保持 CLOSED，拒绝初始化/激活 | 当前无持久化状态 | 设计明确；实现前置（UNKNOWN） |
| 崩溃残留 INITIALIZING | 启动 fail-closed 转 CLOSED 并持久化，不自动重跑 | 当前无状态机 | 设计明确但措辞需精确（M05） |
| 请求超时但服务端实际成功 | 服务端 CLOSED + 管理员已提交；Harness 标记歧义、不重试，销毁 runRoot 换新实例 | 当前无守卫；Harness 未实现 | 设计明确（§5.1.4）；需测试 |
| 状态记录缺失/损坏/未知/与用户组织不一致 | **应 fail closed**（不得 OPEN） | 当前无状态记录；设计写“无状态→OPEN” | **R3-B01 BLOCKER**；必须修订 |
| 已有空密码用户 + 状态异常/缺失 | 必须拒绝激活（守卫在所有分支前拒绝） | 当前 `server.go:347-375` 无旧密码直接激活 | 设计文本称 CLOSED 拒绝，但缺失状态缺陷会打开路径；见 B01/M06 |
| 已有组织/业务数据但无用户 + 状态缺失 | 应拒绝默认为全新库 | 当前 `HasAnyUser` 仅查用户；设计未区分 | 归入 B01；需 fresh-db 判定 |
| setupToken 配置为空/错误 | 当前源码仅在配置非空时校验；守卫要求不可依赖该语义 | `server.go:388-394` | 设计已明确前置依赖；需守卫统一处理 |
| 进程崩溃于 Step A 与 Step B 之间 | 重启后 INITIALIZING→CLOSED；无管理员/组织提交；不自动重试 | 当前无状态机 | 设计目标明确；需持久化幂等验证 |
| 进程崩溃于 Step B 提交后/响应前 | 状态 CLOSED + 数据提交；Harness 视为歧义销毁实例，不重试 | 当前无守卫 | 设计目标明确；需超时成功测试 |

---

## 6. AC-01～AC-30 完整验收矩阵

> 下表逐项覆盖设计 §13.2（L991-1020）的全部 30 个验收项。设计现状列依据当前工作树/设计文档；**所有“目标 PASS”均为实施后验收要求，不代表当前已实现或已通过**。R3 审查列只评价设计可执行性与是否存在已识别缺口；源码/测试未实现均标 UNKNOWN。

| ID | 验收项摘要 | 设计当前现状 | R3 评审结论/关联发现 |
|---|---|---|---|
| AC-01 | 仅访问临时 DB、不访问默认 `data/workbench.db` | FAIL（无 harness） | 设计覆盖（临时 config/HOME/identity 哈希交叉核对/日志）；实现 UNKNOWN；依赖 identity/预检前置。 |
| AC-02 | 不触发邮件/定时任务/真实 AI 费用 | FAIL（仓库默认 config 开启） | 设计覆盖；AI off 源码回退事实 PASS；local-stub 实现 UNKNOWN；无设计阻断。 |
| AC-03 | 随机 loopback 端口 + socket↔PID 独立归属 + 实例身份 | FAIL（当前无 host/identity/socket 实现） | **设计 FAIL/需补充**：R3-H01（同 inode 多持有者）、R3-M01（stat 字段）、R3-M02（Mode A 代理配置变化）；其余 `/proc` 链方向正确；实现 UNKNOWN。 |
| AC-04 | 异常退出清理与不误杀 | FAIL（现有 runner 残留案例） | 设计覆盖严格判据/人工流程；SIGKILL/脱离会话/机器崩溃 UNKNOWN；实现 UNKNOWN；无新增阻断。 |
| AC-05 | 不污染长期运行 Workbench 实例 | FAIL（默认路径风险） | 设计覆盖路径/HOME/预检；实现 UNKNOWN；无新增阻断。 |
| AC-06 | Phase R HTTP 只读 readiness 与 Phase I 初始化分离 | FAIL（无 harness；identity/initGuard 未实现） | 阶段分离与 HTTP 只读限定已一致；但 Phase I 依赖初始化状态门控，受 **R3-B01** 阻断；实现 UNKNOWN。 |
| AC-07 | PID/PGID 与严格清理顺序 | FAIL（无 harness） | 设计覆盖（含 role、leader 防 PGID 复用）；实现 UNKNOWN。 |
| AC-08 | 失败产物完整且脱敏 | FAIL（现有临时产物被删） | 设计覆盖（preview.log、统一 scrubber、nonce/token/密码掩码）；实现 UNKNOWN。 |
| AC-09 | 成功自动清理 | FAIL（无 harness） | 设计覆盖；实现 UNKNOWN。 |
| AC-10 | 真实管理员初始化 + 登录 + 真实 token（能力门控/守卫） | FAIL（无 harness；源码无守卫/状态机/CLOSED） | **设计 FAIL/阻断**：R3-B01（状态缺失/损坏→OPEN、空密码激活风险）、R3-M04（CAS/跨进程）、R3-M05（OPEN 持久化/INITIALIZING 恢复措辞）、R3-M06（全分支拦截）；目标实现 UNKNOWN。 |
| AC-11 | 禁止假 token 与 fetch mock | FAIL（现有 UI mock） | 设计覆盖；测试适配 UNKNOWN；无新增阻断。 |
| AC-12 | 测试数据创建/清理 | FAIL（无 harness） | 设计覆盖；实现 UNKNOWN。 |
| AC-13 | 真实 `/api` 请求（含 `/api/pet/think` 边界） | FAIL（UI mock） | 设计覆盖；AI off 源码反射 PASS；stub/真实 UI 适配 UNKNOWN。 |
| AC-14 | AI Mock 与真实服务边界清楚 | FAIL（无 E2E 边界方案） | 设计覆盖；local-stub 实现 UNKNOWN；无新增阻断。 |
| AC-15 | 真实业务事件影响桌宠 | UNKNOWN（无真实后端测试） | 设计覆盖；实现 UNKNOWN。 |
| AC-16 | 生命周期验证（关闭/隐藏/路由/卸载） | UNKNOWN（未验证） | 设计覆盖；CDP 可见性/生命周期模拟能力 UNKNOWN。 |
| AC-17 | 不修改桌宠架构 | PASS（设计约束） | 设计约束明确；本项非实现能力 PASS；无新增破坏。 |
| AC-18 | CI 三 job 可实施（独立、缓存、产物、清理边界） | FAIL（当前无 CI） | 设计覆盖且 R2-05 保持 PASS；CI 配置/实现 UNKNOWN。 |
| AC-19 | 不引入新浏览器框架/外部服务 | PASS（设计约束） | 设计约束明确；无新增依赖；无新增破坏。 |
| AC-20 | 可重复运行结果一致 | UNKNOWN（未实现/未验证） | 设计覆盖；实现 UNKNOWN。 |
| AC-21 | 实例身份/能力探针实现与请求绑定（identity v2） | UNKNOWN（IMPLEMENTATION PREREQUISITE） | 设计覆盖协议/头/不回显/运行时字段方向正确；但 **R3-M08** R5 判据字段名与 identity JSON 不一致；实现 UNKNOWN。 |
| AC-22 | 初始化状态机、原子临界区与并发安全 | UNKNOWN（IMPLEMENTATION PREREQUISITE） | **设计 FAIL/阻断**：R3-B01、R3-M04、R3-M05、R3-M06；需补充缺失/损坏状态 fail closed、条件状态更新、多进程验收、OPEN 持久化证明与全分支拦截。 |
| AC-23 | Mode A 构建/代理/就绪准确 | FAIL（当前无实现；设计已修订） | 请求/响应经 Vite 路径已修复；dist/readiness 保持；但运行期代理配置变化见 **R3-H02/R3-M02**；实现 UNKNOWN。 |
| AC-24 | Mode B 同源 embed smoke 边界 | FAIL（未实现） | 设计覆盖；无 Vite、无 DEV hook、smoke 清单/退出条件明确；实现 UNKNOWN。 |
| AC-25 | HOME/配置回退/路径/日志隔离 | FAIL（当前无实现；设计已修订） | 设计覆盖必选字段级预检/HOME/configSha；`-config` fail-fast 口径统一为可选；实现 UNKNOWN。 |
| AC-26 | PGID/SIGKILL/脱离会话残留边界如实管理 | FAIL（现状无保障）/UNKNOWN（实现） | 设计如实声明不保证自动清理并提供人工流程；实现/验证 UNKNOWN。 |
| AC-27 | Linux `/proc` 监听 socket↔PID 独立验证 | FAIL（当前无实现） | **设计 FAIL/需补充**：R3-H01（同一 inode 多 PID 持有/继承未检测）、R3-M01（stat 字段）、R3-M03（namespace 检测）、R3-M12（tcp6 判据）；实现 UNKNOWN。 |
| AC-28 | 运行期身份守卫（Harness-only） | FAIL（当前无实现） | **设计 FAIL/需补充**：R3-H02（Vite 同 PID 重启/代理配置变化、阻塞请求取消）、R3-M07（exit watcher fallback 与 AC-28 判据冲突）；实现 UNKNOWN。 |
| AC-29 | 威胁模型/信任边界与 nonce/runId 可见性 | UNKNOWN（当前无实现；设计已修订） | 设计覆盖六类威胁模型/同 UID-root 边界/nonce 请求头与不回显/runId 非秘密；R3-L01 外部重启旧 nonce 边界需澄清；实现 UNKNOWN。 |
| AC-30 | Mode A 代理目标与 Mode B 浏览器 origin 验证 | UNKNOWN（前置实现） | Mode A env/socket/代理 identity 与 Mode B origin 设计覆盖；但 **R3-H02/R3-M02** 说明运行期配置变化监测不足，严格验收前需补齐；实现 UNKNOWN。 |

**验收矩阵完整性**：设计文档实际包含 AC-01～AC-30 共 30 项，无缺失、无重复 ID；但文档顺序为 `AC-01..22, AC-27..30, AC-23..26`（见 R3-M10）。

---

## 7. Mermaid 与正文一致性检查

### 7.1 机械检查结果

- 代码块围栏：全文 7 对（14 条围栏线），全部成对闭合；4 个 `mermaid` 块分别位于：
  - 架构图：`STAGE10_1A_2_E2E_HARNESS_DESIGN.md:160-189`
  - 启动/只读就绪/初始化总览时序：`:811-861`
  - 执行时序：`:865-903`
  - 清理时序：`:907-933`
- 静态结构：4 个 Mermaid 块的 `subgraph/alt/opt/loop/end` 嵌套深度均为 0；未发现未闭合围栏或未匹配 `end`。**本机无 mermaid/mmdc 渲染器，渲染器级语法验证为 UNKNOWN**；静态结构检查不等于渲染验证通过。
- 本次未发现 R2-06 旧矛盾残留：执行图 Mode A 请求/响应均经 Vite；nonce 不出现在响应/日志/artifacts/环境/命令行；Phase R 限定为 HTTP 探测只读；架构图区分 Vite `/` 与经代理 identity；fail-fast 口径统一为可选加固。

### 7.2 图文一致性与缺口

- **已同步**：架构图含 IdentityGuard、`/proc` socket 校验、Vite `GET /` 与代理 identity 拆分、Mode A/B 路径；启动时序含 Phase R 只读、socket 校验、`X-E2E-Nonce`、Phase I 能力门控与后置 CLOSED 核验；执行时序含 guard、Mode A 经 Vite 请求/响应、Mode B 同源；清理时序含严格归属/role/socket 与边界说明。
- **缺口 R3-M09（LOW/MEDIUM）**：正文定义初始化状态机 `DISABLED→OPEN→INITIALIZING→CLOSED`、Step A/Step B 事务边界、失败回滚、残留 INITIALIZING 重启恢复，但 Mermaid 中没有 `stateDiagram-v2` 或等价失败分支；启动时序仅出现 `OPEN` 门控与 `CLOSED` 后置核验。未发现与正文直接矛盾，但无法从图验证完整状态机/事务/失败恢复。
- **缺口 R3-M08（MEDIUM）**：启动时序只写 `identityProtocolVersion=2/initGuard 能力/状态`，而 §4.3.2 R5 判据写 `capabilities/initState`；正文 identity JSON 又无这两个键名，需统一图示/验收/JSON 字段名。
- **缺口 R3-H02/R3-M02 的图示缺失**：Mode A 图未体现 Vite 配置变化/同 PID 内部重启或代理配置哈希检测；guard 节点只写关键阶段重验，不体现阻塞请求如何被 `abort_event` 中断。
- **结论：FAIL**（机械闭合/静态结构通过，R2-06 旧问题已修；但初始化状态机/事务/失败路径未入图，且字段名不一致，需补充；渲染级 UNKNOWN）。

---

## 8. R2-03 / R2-04 / R2-05 是否仍然成立

| 原领域 | R2 结论 | R3 复核 | 说明/边界 |
|---|---|---|---|
| R2-03 进程与资源隔离 | PASS（附建议） | **保持 PASS** | §3/§4.1/§4.2/§4.4/§4.5/§7 保留；新增 `WB_E2E_ROLE`、字段级预检、leader PGID 防复用、fail-fast 统一口径；隔离/清理/人工流程未破坏。遗留：Vite `node_modules/.vite` 未隔离（已声明）、`-config` fail-fast 可选、实现 UNKNOWN。 |
| R2-04 Mode A/B | PASS（继承端口归属缺口） | **保持 PASS** | Mode A 请求/响应经 Vite（含响应路径修正）；Mode B 同源无 Vite；dist 构建依赖、Vite/Go 独立 readiness、Mode B smoke 范围/退出条件保持。依赖 R3-01 的 socket 归属缺口（H01/M01/M02）与 R3-03 的 H02；路径设计本身未被破坏。 |
| R2-05 CI 与失败清理 | PASS（实施 UNKNOWN） | **保持 PASS** | §8 的 job 依赖/构建顺序/cache 键/失败 artifacts 脱敏/成功失败超时取消清理边界/独立 E2E job/当前无 CI 事实保持；新增 R2-01/02 设计未引入对 CI 的破坏；实现/CI 文件仍 UNKNOWN。 |

---

## 9. 总体结论、进入 Stage 10.1A-3 的准入条件

### 9.1 总体结论

**最终结论：FAIL**（不是 CONDITIONAL PASS）。

阻断原因：
1. **R3-B01（BLOCKER）**：初始化状态“无状态 → OPEN”与缺少 fresh/缺失/损坏/不一致区分，存在已有数据库重新开放初始化/空密码激活旁路；不满足 fail closed。
2. **R3-H01（HIGH）**：socket↔PID 归属仅验证目标 PID 持有 inode，不检测同一 inode 的其他持有者/继承 fd，独立归属证明不完整。
3. **R3-H02（HIGH）**：IdentityGuard 未覆盖 Vite 同 PID 内部重启/代理配置变化，关键阶段轮询与 CDP 轮询无法保证立即取消阻塞请求；与运行期代理目标一致性/“立即中止”要求有窗口。

同时，R3-06 存在若干文档一致性缺口（R5 未定义字段 `capabilities/initState`、AC-28 fallback 口径、状态机/事务 Mermaid 缺失、AC 顺序等）；R2-01/R2-02/R2-06 分别因上述问题判定为 **FAIL**；R2-03/R2-04/R2-05 保持 PASS，但整体仍受 R3 阻断。

### 9.2 进入 Stage 10.1A-3 的准入条件（当前均未满足）

1. **设计修订与复审**：修复 R3-B01、R3-H01、R3-H02 及所有 MEDIUM/LOW 一致性问题；明确状态记录缺失/损坏/未知/已有数据 DB 的 fail closed 规则、OPEN 持久化证明、全分支空密码激活拦截；明确多 PID 持有同一监听 inode 的检测/边界；补充 Vite 配置/代理运行期变更与可中断请求机制；统一 R5 字段名/AC-28 口径/初始化状态机 Mermaid。修订后需再次独立审查，R2-01、R2-02、R2-06 均需通过（R2-03/04/05 保持）。
2. **Phase 0 服务端前置能力实现并验收（当前源码不存在，UNKNOWN）**：
   - `server.host` loopback 绑定（默认兼容，E2E 强制 `127.0.0.1`）；
   - `server.e2e` 配置 + 只读 `GET /api/__e2e/identity` v2（`X-E2E-Nonce` 恒时比较、响应不回显、`identityProtocolVersion:2`、运行时 `initGuardProtocolVersion:1/initGuardEnabled/initEndpointState/initStatePersisted`、默认关闭）；
   - 初始化守卫状态机 `DISABLED→OPEN→INITIALIZING→CLOSED`：fresh DB 判定与 OPEN 原子持久化、状态缺失/损坏/不一致 fail closed、SQLite 条件状态转换/事务覆盖全部步骤、CLOSED 持久化与重启保持、INITIALIZING 残留 fail-closed 持久化恢复、所有 `/api/set-password` 分支（含已有空密码激活）在非 OPEN 时拒绝、运行时权威状态证明；
   - 并发/故障验收：跨进程双请求仅一个成功、重复请求拒绝、Step B/DB 写失败回滚无部分数据且当前进程立即拒绝、重启 CLOSED/INITIALIZING 恢复、超时但服务端实际成功、状态删除/损坏/未知值、已有空密码用户/空库区分等全项通过。
3. **Harness 前置实现与验收（当前不存在，UNKNOWN）**：Linux `/proc` 字段正确解析、同名 socket 多持有者/继承 fd 检测或明确限定边界、namespace 验证、Vite/Go 分别 socket 归属、Vite 配置/代理变化监测、可靠子进程退出监控与可中断请求/abort 语义、非 Linux fail closed/UNKNOWN、失败/清理/脱敏/人工流程。
4. **Stage 10.1A-3 尚未开始**：当前只有只读审查报告；不得以本报告或设计文档中的目标替代实现/测试证据。满足上述准入条件并获后续批准前，不进入 Stage 10.1A-3。

---

## 10. 关键源码证据及文件位置

| 证据 | 文件与位置 | 观察/结论 |
|---|---|---|
| `/api/set-password` 当前实现：已有用户分支（含 `pwdHash==""` 无需旧密码激活/改密）、首管理员分支（`HasAnyUser`、`setupToken`、`EnsureOrg`/`UpsertUserWithEmail` 分离） | `internal/server/server.go:321-420`（重点 `:347-375`、`:378-419`、`:388-394`） | 当前源码没有状态机/CLOSED/原子临界区；`setupToken` 仅在 `AdminSetupToken != ""` 时校验；空密码激活分支存在；与设计“守卫拒绝激活分支”前置要求形成依赖；R3-B01/M06 证据。 |
| `/api/set-password` 为公开路由；无 `__e2e`/`health` 路由 | `internal/server/routes.go:29-30`；搜索 `__e2e`/`health` 无命中 | 当前无 identity 探针；设计列为 `IMPLEMENTATION PREREQUISITE` 与源码事实一致；不能把设计目标当作现状。 |
| DB 用户/组织操作非单事务、每方法使用 `d.conn`；`HasAnyUser` 单独查询 | `internal/db/users.go:176-188,326-331,501-535`；`internal/db/db.go:146-160` | `MaxOpenConns(1)` 仅串行单条 SQL，不自动保证多语句/跨进程原子；支撑 R3-02 Step A/Step B/CAS 设计与审核；当前源码不具备守卫事务。 |
| 启动迁移/interrupted/静态清理副作用 | `internal/db/db.go:152-160`；`internal/server/server.go:83-95` | 支持设计 Phase R 限定为“HTTP 探测只读、启动写入仅临时 DB/static”；不是 HTTP 写入。R2-06-4 已修。 |
| 当前绑定 `:<port>` 全接口；`server started` 日志先于 `app.Run`；访问日志实际为 `preview.log` | `cmd/workbench/main.go:92,95,102-112` | 当前无 loopback/host 配置；设计 `server.host` 为前置；日志不证明 bind 成功；支撑 §1/§4.3/§4.7。 |
| 配置缺失回退默认、布尔合并只 true 覆盖 | `internal/config/config.go:380-389,494-496,521-523`；`cmd/workbench/main.go:46-53` | 设计 §3.3 必选字段级预检 + HOME + configSha 兜底与 fail-fast 可选口径有源码事实支撑；当前无 `-config` fail-fast。 |
| 访问日志中间件只记录 time/visitor/path/status，不含 header/body | `internal/server/middleware.go:53-87` | 支持 nonce 不进后端访问日志的默认事实；仍需设计要求的代理/错误日志不入 nonce 与 scrubber。 |
| Go embed dist；gitignore dist；Vite `/api` 代理读取 `VITE_API_TARGET`；DEV 钩子仅 DEV | `embed.go:10`；`.gitignore:39`；`frontend/vite.config.ts:56,69-78`；`frontend/src/App.vue:31-68` | 支持 Mode A/B 均先构建 dist、Mode A 代理机制与 Mode B 无 DEV 钩子设计。 |
| 本次只读 `/proc` 格式观察 | `/proc/net/tcp` 表头/样例；`/proc/<pid>/stat` | 确认设计 `/proc/net/tcp` 列字段与 `local_address=0100007F:<hexPort>`/`st=0A` 解析依据；发现 starttime 实际为 comm 后第 20 字段/index 19（整体第 22 字段），设计 L498 计数表述存在歧义（R3-M01）。 |
| 当前无 Harness/identity/init guard/CI | 工作区状态；`internal/server` 路由搜索结果；`git status` | 所有设计目标在当前源码均未实现；本报告未执行任何运行/数据库操作。 |

---

## 11. Git 分支、HEAD 与工作区状态（审查前后对比）

- 分支：`main`
- HEAD：`9bb61b3`（`feat(pet): 完成阶段 9.2B 2D 桌宠与按需快照刷新验收`，2026-12-17 17:56:06 +0800）
- 设计文档 SHA-256（审查前后一致）：`5e7092f34d343db6f9c711da81f36bb2a3d0b75d54d60a492fdabfb85c971a69`；R2 报告 SHA-256（审查前后一致）：`0dbcb7da783ce80cd624e606f87e5ff3a6c6a2ae6eee89c4e3e13742b895cbc5`。
- 设计文档 mtime 未变（`2026-12-17 19:40:40 +0800`）；R2 报告 mtime 未变（`2026-12-17 19:05:01 +0800`）。

**审查前工作区状态**（无已跟踪修改，7 个未跟踪文件）：

```text
?? frontend/src/pet2d/docs/1.md
?? frontend/src/pet2d/docs/STAGE10_1A_1_TEST_INFRASTRUCTURE_INVESTIGATION.md
?? frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_DESIGN.md
?? frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW.md
?? frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW_R2.md
?? frontend/src/pet2d/docs/STAGE10_PRODUCT_AND_ARCHITECTURE_ROADMAP.md
?? frontend/src/pet2d/docs/STAGE10_ROADMAP_FINAL_REVIEW_REPORT.md
```

**审查后工作区状态**（仅新增本 R3 报告；无已跟踪修改，8 个未跟踪文件）：

```text
?? frontend/src/pet2d/docs/1.md
?? frontend/src/pet2d/docs/STAGE10_1A_1_TEST_INFRASTRUCTURE_INVESTIGATION.md
?? frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_DESIGN.md
?? frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW.md
?? frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW_R2.md
?? frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW_R3.md   # 本次唯一新增
?? frontend/src/pet2d/docs/STAGE10_PRODUCT_AND_ARCHITECTURE_ROADMAP.md
?? frontend/src/pet2d/docs/STAGE10_ROADMAP_FINAL_REVIEW_REPORT.md
```

- 未修改原设计文档、R1/R2 审查报告、源码、测试、配置、依赖或 CI；未新增 Harness 脚本；未启动/停止 Workbench、Vite、Go 服务；未访问或修改数据库；未安装依赖；未执行 `git add`/`commit`/`push`；未部署；未开始 Stage 10.1A-3。
- `1.md` 为审查开始时已存在的未跟踪文件，未修改，不属于本次审查产物。

---

## 12. 声明

本次为只读独立审查，仅新增 `frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_REVIEW_R3.md`；**未修复任何发现的问题，未实施 Harness，未进入 Stage 10.1A-3**。完成后停止，等待下一轮审核。


