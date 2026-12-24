# RETROSPECTIVE DESIGN — 桌宠 E2E Harness 与 AI Local-Stub

> **文档标记：`RETROSPECTIVE DESIGN`（事后设计）**
> 说明：本设计在实现已经发生之后，依据遗留设计、遗留报告与当前未提交代码/测试反向整理；它不是事前批准的设计，不具有追溯性授权效力，也不能使既有未授权实施变为已授权实施。后续仅用于指导独立设计审查、整改范围确定与用户决定。
>
> 日期：2026-12-23
> Stage ID：`stage10-1`
> Task ID：`TASK-001`
> Deliverable ID：`DEL-003`（V1）
> 依赖：`DEL-001`（现状调查 V1）

## 1. 补写原因、依据与缺失流程

- **补写原因**：当前工作树存在未提交实现（遗留阶段 10.1A-2 Phase 0/Phase 1、10.1B），早于 Project Execution Skill 在本项目启用，未经过本 Skill 的设计审查、用户批准、实施授权等门禁。按 `references/retrospective-governance.md` 建立事后设计供审查。
- **依据的既有实现**：
  - 已跟踪遗留设计：`frontend/src/pet2d/docs/STAGE10_1A_2_E2E_HARNESS_DESIGN.md`；遗留审查报告 `STAGE10_1A_2_E2E_HARNESS_REVIEW.md`～`_R9.md`。
  - 未跟踪遗留文档：`STAGE10_1A_2_PHASE0_SERVER_IMPLEMENTATION_REPORT.md`、`STAGE10_1A_2_PHASE1_STRICT_GUARD_AND_CANCELLATION_REPORT.md`、`STAGE10_1B_AI_LOCAL_STUB_DESIGN.md`、`STAGE10_1B_AI_LOCAL_STUB_IMPLEMENTATION_REPORT.md`。
  - 当前未提交代码与测试：见 `DEL-001` §1.2 清单。
- **缺失流程**：本 Skill 下的事前设计批准、用户实施授权、Deliverable Manifest、独立设计审查、标准测试执行记录、独立实施审查、用户验收、基线记录（均 `NOT_CREATED` 或发生在遗留流程之外）。
- **设计批准来源**：10.1A-2 遗留 R9 记录设计 PASS，但所有实现验收仍标 `UNKNOWN（IMPLEMENTATION PREREQUISITE）`；10.1B 遗留设计文本要求人工批准，实施报告称“已批准实施”，但实际审批记录 `UNKNOWN`。

## 2. 目标、非目标、范围与禁止事项

### 2.1 目标

- 为桌宠（Living Pet）建立可复现、隔离、失败关闭的 E2E 测试前置与 Harness：
  1. 服务端 E2E 配置、只读身份/路由探针、受控 DB 初始化守卫；
  2. 测试 Harness 的进程/环境/端口/文件描述符隔离、Vite 冻结配置与运行时守卫、Chrome CDP 真实登录 UI 验收、统一取消/清理状态机；
  3. 仅替代外部 LLM 上游的本地 loopback AI Local-Stub 及 Harness 集成。
- 保持生产默认路径行为兼容：未启用 E2E 配置时 legacy 启动、迁移、调度与 AI 行为不变。

### 2.2 非目标

- 不提供浏览器/OS 级绝对隔离；不把本地 Harness 当作生产安全边界。
- 未定：是否接入 CI job、是否实现独立 VM/容器长跑与人工桌面验收。
- 不修改生产 `config.yaml`、真实 `.env`、外部 AI 凭据与 CI 配置（当前无 CI 文件）。

### 2.3 范围

- 服务端：`cmd/workbench/main.go`、`internal/config/**`、`internal/db/**`、`internal/server/**`、`internal/sqlitevec/vec.go`（未提交部分）。
- 测试与 Harness：`frontend/tests/pet/stage10_1a/**`（未跟踪）。
- 文档与记录：`CHANGELOG.md` 未提交条目；遗留阶段报告（不迁移、不改写）。
- 本追溯治理产物：`.project-execution/project-management/DELIVERABLE_MANIFEST.md`、`.project-execution/stages/2026-12-23_pet-e2e-governance/**`。

### 2.4 禁止事项（当前）

- 未经用户明确范围和授权：不得修改/删除/回滚现有未提交实现，不得新增功能代码或测试，不得迁移/重命名遗留文档。
- 始终需要单独授权：Git Commit、Git Push、部署。

## 3. 现有实现架构与数据/状态契约

### 3.1 服务端 E2E 前置（Phase 0）

- **配置**：`server.host`（监听地址，空保持全接口兼容）；`server.e2e` 启用时要求 loopback host（`127.0.0.1`/`::1`）、64 位 hex nonce、`run_id`/`init_guard`/预期 DB 身份等字段，否则启动 fail-fast；显式配置文件需为规范绝对路径常规文件 0600，并在监听前复核 SHA-256 未变。
- **只读探针**：仅 `server.e2e.enabled=true` 时注册 `/api/__e2e/routes`、`/api/__e2e/route-probe`、`/api/__e2e/identity`（identity v2 固定 12 字段）；`X-E2E-Nonce` 常量时间校验、不回显 nonce；基于只读路由表，不执行 handler、不读写业务 DB。
- **DB 初始化守卫**：`OpenE2EFresh`/`OpenE2EVerified` 管理 `e2e_init_state`：
  - `OPEN`：空库，初始化前业务表为空；
  - `OPEN → INITIALIZING`（Step A 事务 CAS）→ `CLOSED`（Step B 单事务写入初始组织/管理员/成员/功能种子）；
  - `INITIALIZING` 条件持久化 `BROKEN` 后拒绝启动；`BROKEN`/缺失/损坏/旧库 fail closed 且不迁移；
  - `umask 0077`、边车锁 `e2e-open.lock`（`O_NOFOLLOW`、0600、nlink=1、同 UID、`flock LOCK_EX|LOCK_NB`）、WAL/SHM 身份与 fd 唯一性校验、31 个 up 迁移的固定摘要向量 `cc3ac983…`。
- **初始化门禁**：`/api/set-password` 在既有用户分支前统一门禁，仅 `OPEN` + 正确引导码放行，失败 latch `BROKEN`；`BROKEN` 禁止业务接口并触发 Shutdown 回调。
- **启动恢复拆分**：`New` 拆为 `NewAssembleOnly` + `RunStartupRecovery`；`OPEN` 跳过写库清理/RAG DDL/调度，`CLOSED` 执行恢复清理，legacy 不变。
- **运行期不变量**：`POST/PATCH/DELETE /api/admin/users*` 复验 `CLOSED` 组织/管理员不变量，违反即 latch `BROKEN` 并返回 503；E2E 守卫启用时跳过 `/api/set-password` 审计写入以避免初始化前写业务表。

### 3.2 测试 Harness（Phase 1）

- **Mode A / Mode B**：随机端口、最小环境变量、`runRoot(0700)` 隔离目录、PID+starttime/UID/cmdline/cwd/environ/socket 全持有者校验；Mode A 生成只读冻结 `vite.config.frozen.mjs`，以 Node `--import` preload 加载 `vite-runtime-guard.mjs` 与 ESM loader `vite-guard-loader.mjs`，测试专用插件 `vite_e2e_plugin.mjs` 只允许 `/api` 代理到本次 Go 后端。
- **守卫与身份**：清单/配置/包树/清单文件 SHA-256 校验；FS 白名单、未授权子进程/Worker/非 loopback 网络拦截；`fs.watch` + inotify fdinfo 覆盖核验 + 看门狗/心跳/延迟/周期全量哈希；`/__e2e/vite-identity` 字段/摘要/心跳/nonce 格式校验；经 Vite 代理的 identity 与直连 Go 一致并带代理 token 头；全量 `/api` 路由逐条 `route-probe` 对比。
- **Chrome CDP**：无头 Chrome、runRoot 内独立 profile/HOME/XDG，CDP socket 持有者全部为 Chrome 进程树成员；加载真实登录页、原生 setter 输入并真实点击提交、断言 token 写入 `localStorage` 与请求/无 Console error。
- **取消/清理状态机**：`RunState = RUNNING → ABORT_REQUESTED → ABORTED → CLEANUP → DESTROYED`，失败终态 `CLEANUP_FAILED`；abort 不可逆并递增 epoch；在途写请求标 `OUTCOME_UNKNOWN`（按 method/path/epoch 去重），未发送写标 `NOT_SENT`；abort 后拒绝新写请求与 GET 探测；连接 shutdown 中断阻塞请求；信号首次触发 abort、清理阶段忽略重复信号；清理后残留扫描写入 `cleanupStatus`（`CLEAN`/`CLEANUP_FAILED`）与 `residual`，失败保留 runRoot 与 `artifacts/cleanup.json`。

### 3.3 AI Local-Stub（10.1B）

- `ai_stub.py`：仅 `127.0.0.1` 的 OpenAI 兼容 `/v1/chat/completions`；支持 `stream=true` SSE 与 `stream=false` JSON；场景队列 `normal/empty-stream/empty-content/error/timeout/slow/cancel-ready`；控制面 `/__stub/healthz`、`/__stub/scenario`、`/__stub/state`（控制 token 文件 `<runRoot>/ai-stub.control` 0600 保护）；统计 `totalRequests/invalidRequests/activeRequests/maxConcurrent/canceledRequests/statusCounts/scenarioCounts/lastRequest`；日志仅记录脱敏元数据。
- Harness 集成：`--ai-mode` / `WB_E2E_AI_MODE` 仅允许 `off`/`local-stub`（`real`/未知拒绝）；临时配置显式关闭 tools/thinking/memory_extract/embedding/mcp/code；`preflight_ai_config` 拒绝 `${AI_*}`、`https://`、非 loopback/非唯一 gateway；stub 作为受管进程复制到 `<runRoot>/ai-stub.py`、最小 env、`WB_E2E_ROLE=ai-stub`，校验健康/PID/UID/cmdline/cwd/environ/socket 归属并纳入清理与残留扫描。

## 4. 并发、一致性、持久化与恢复要求

- SQLite 守卫事务使用 `BEGIN IMMEDIATE`；Step A/B 通过单事务 CAS 保证状态迁移原子性；任一失败路径 latch `BROKEN` 并 fail closed（503 + Shutdown 回调）。
- 清理状态机保证 abort 不可逆、过期 epoch 写请求被拒、在途结果不确定标记 `OUTCOME_UNKNOWN` 且不自动重试初始化、不复用 DB/runRoot。
- 进程清理仅针对已校验 PID+starttime 的成员；残留进程/端口/runRoot 核验结果必须为 `CLEAN`，否则即使主流程通过也判失败。
- 遗留限制：既有 DB 缺失 WAL/SHM 的实现策略与设计口径不一致；`dirfd/openat2` 未采用；CLOSED 不变量未覆盖所有可能入口；`BROKEN` 未强制退出进程（详见 §6）。

## 5. 测试设计（现有测试规范摘要）

| 类别 | 场景/用例 | 预期判据 | 当前证据状态 |
|---|---|---|---|
| 配置 | `TestE2EConfigValidate`、`TestLoad_E2EMerge`、`TestVerifyExplicitE2EFileUnchanged` | 合法 loopback/nonce/身份配置通过；非法/非 loopback/文件权限或内容变化拒绝 | 遗留报告称通过；本会话未复跑（`UNKNOWN`） |
| DB 守卫 | fresh 初始化、既有库 `OPEN`/`CLOSED`/`INITIALIZING`/`BROKEN` 分类、旧库 fail closed、WAL/SHM 身份、边车锁、`BEGIN IMMEDIATE`、DBTX 事务辅助 | 状态迁移与 fail closed 契约成立，不迁移/不创建守卫表 | 遗留报告称通过；本会话未复跑（`UNKNOWN`） |
| 服务端探针/门禁 | identity v2、routes/route-probe、`/api/set-password` 门禁、BROKEN Shutdown 回调、CLOSED 不变量 | nonce 不回显、未授权拒绝、BROKEN 只触发一次 Shutdown | 遗留报告称通过；本会话未复跑（`UNKNOWN`） |
| Harness 清理与守卫 | Python 单测 21 项、Mode A/B off/local-stub、路由探针、fault-inject（vite-config/runtime-abort）、SIGTERM、`--timeout` | checks 全 PASS、`cleanupStatus=CLEAN`、无残留进程/端口/runRoot | 遗留报告称通过；本会话未复跑（`UNKNOWN`） |
| AI Local-Stub | 7 项 Python 单测、preflight 正反例、normal/empty-stream/empty-content/error/timeout/slow/cancel-ready、并发/取消/脱敏、`real` 拒绝 | 错误码与脱敏符合约定，stub 状态计数正确，无密钥泄漏 | 遗留报告称通过；本会话未复跑（`UNKNOWN`） |
| Go 全量回归 | `go test -tags sqlite_fts5 ./... -count=1` | 全通过 | 遗留报告称通过；本会话未复跑（`UNKNOWN`） |

**验收标准（后续独立验证时）**：上表所有适用场景在当前工作树实际执行并记录命令/环境/输出；任何 `UNKNOWN`/`NOT COVERED` 不得表述为通过；独立实施审查确认实现与批准设计/本追溯设计一致后，再由用户决定验收。

## 6. 已知偏差、限制与 UNKNOWN

1. 既有 DB 缺失 WAL/SHM：实现暂按可选处理，仅存在但身份/权限不符 fail closed；与遗留设计“缺失即 fail closed”不一致，需用户决定是否整改。
2. 目录预检未使用 `dirfd`/`openat2` 逐级句柄校验（存在 TOCTOU 残余边界）。
3. 运行期 CLOSED 不变量仅接入管理员用户写操作，其他可能改变初始组织/成员关系的入口未逐一接入。
4. `BROKEN` 通过 503 中间件 + Shutdown 回调 fail closed，未强制进程退出语义。
5. Mode A Vite 守卫为失败关闭型缓解而非绝对隔离：FS 按根目录白名单、Worker 通过继承 preload、同 UID/root 恶意主体不在威胁模型；watcher 无法直接接入内核 inotify 溢出事件，依赖周期全量校验兜底；same-PID 内部重启与 OS 检查到请求发送的 TOCTOU 无法原子消除。
6. 无 CI 文件/未启用 CI job；独立临时 VM/容器长跑与人工桌面验收未执行（`UNKNOWN`）。
7. 10.1B stub 未实现固定线程池上限；非流式仅返回基础 JSON；`/api/ai/chat` 客户端断开不取消后台 run 的源码语义未改动。
8. 遗留 Phase 1 报告提及 `internal/db/inbox_audit.go`、`internal/server/mail_test.go` 为既有未跟踪改动，当前 `git status` 未见，原因 `UNKNOWN`。
9. 遗留 R9 报告记录的项目路径与 HEAD 与当前工作区不一致；审批记录缺失/不可核实。

## 7. 实施 / 整改 / 回滚规则

- **保留**：在用户明确决定前不改变任何未提交实现与遗留文档，仅新增本追溯治理文档。
- **整改**：需在独立设计审查与用户决定后，另行给出整改范围、文件清单、授权与测试要求；不得沿用本追溯设计作为实施授权。
- **回退**：属破坏性操作，需用户明确决定回退范围并单独授权；本会话不执行 `git checkout`/`reset`/`stash`/删除文件等操作。
- **Commit / Push / 部署**：均需分别明确授权；当前均未授权。

## 8. 未决问题与所需用户决策

1. 是否接受本 `RETROSPECTIVE DESIGN`（V1）作为后续独立设计审查对象；独立审查尚未完成（`INDEPENDENT REVIEW NOT COMPLETED`）。
2. 独立设计审查完成后，对现有未提交实现的处理策略：保留并进入后续审查 / 有条件保留并先整改低层问题 / 回退现有实现（各自需要明确范围与后续授权）。
3. 是否、以及由谁/何种方式执行独立设计审查与独立实施审查；是否需要补做当前工作树的实际测试验证并形成标准 `TEST_REPORT`。
4. 是否需要另行授权建立 `.project-execution/project-management/PROJECT_ROADMAP.md`、`BASELINE.md` 及遗留文档迁移任务。
