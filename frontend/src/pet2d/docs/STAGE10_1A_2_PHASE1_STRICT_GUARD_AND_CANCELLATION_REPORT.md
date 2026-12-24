# Stage 10.1A-2 Phase 1：Vite 强守卫与统一取消状态机实施/验收报告

日期：2026-12-22
范围：Living Pet 阶段 10.1A E2E Harness 的 Mode A Vite 运行时守卫补齐、统一取消/abort 状态机、进程归属清理与完整 E2E 验收。未修改生产 AI 配置、前端业务源码、依赖、CI 或数据库结构；未执行 Git 提交。

## 1. 本轮完成内容

### 1.1 Mode A Vite 冻结配置与运行时守卫（严格项补齐）

- 新增 `frontend/tests/pet/stage10_1a/vite-guard-loader.mjs`：通过 Node `module.register` 注册的 ESM loader，只允许 `node:` 内置与 allowlist 根目录（`frontend/` 与本次 `runRoot`）内的 `file:` 导入；越界路径、外部 URL、`data:` 导入写 violation sentinel 并拒绝。
- `frontend/tests/pet/stage10_1a/vite-runtime-guard.mjs`：
  - 清单升级 schemaVersion 2：校验 `files` 哈希、`trees` 递归内容哈希（vite 5.4.21、@vitejs/plugin-vue 5.2.4、vue 3.5.41、esbuild 0.21.5 包树）、清单文件自身 SHA-256（`WB_E2E_VITE_CONFIG_DIGEST`）。
  - FS 白名单：读取仅允许 `frontend` 与 `runRoot`（外加只读 `/dev/null`、`/dev/urandom`、`/etc/localtime`、`/proc/version|cpuinfo|meminfo`、`/proc/self`）；写入仅允许 `runRoot` 与 `frontend/node_modules`；对不存在的路径或目录的元数据探测放行（兼容 Node 包解析沿父目录探测可选依赖），已存在外部文件读写一律拒绝。补丁保留 `realpathSync.native` 等函数属性（修复 Vite `safeRealpathSync` 依赖）。
  - Worker（esbuild service）：继承 guard preload、安装 FS/子进程/网络补丁与 loader；Worker 违规写 sentinel 并退出，主 guard watchdog 检出 sentinel。
  - watcher 与活性证明：`fs.watch` 覆盖清单父目录（含包树目录）；解析 `/proc/self/fdinfo` 的 inotify watch inode 集合，确认覆盖全部父目录；250ms 看门狗检测事件循环停顿/事件处理延迟/全量校验耗时/sentinel；500ms/1s 周期哈希复验；违规写状态 + sentinel + 日志并退出。
- `frontend/tests/pet/stage10_1a/e2e_harness.py`：
  - `generate_vite_frozen`：静态扫描 canonical `vite.config.ts` 的本地静态依赖并拒绝动态 `import()/require/createRequire/eval/new Function`（无法证明即 `vite_dependency_unresolved` fail closed）；递归哈希 4 个 node_modules 包树；冻结配置使用绝对路径导入并将 `cacheDir` 隔离到 `runRoot/vite-cache`；manifest 记录 `allowedRoots`/`guardLoader`/`trees`。
  - Vite 启动改为直接 `node <vite realpath bin/vite.js>`（避免 `.bin/vite` shell 包装器向进程环境注入额外变量），严格校验 cmdline/cwd/最小 env 白名单（含 `NODE_OPTIONS`、`WB_E2E_GUARD_*`、`VITE_API_TARGET`），并校验 guard 状态/看门狗心跳/coverage/inotify 计数/校验耗时。
  - `verify_vite_manifest_unchanged` 追加包树哈希与 manifest 摘要复验；`read_vite_guard_state` 追加 sentinel 与 watchdog 检查。

### 1.2 统一取消/abort 状态机与严格清理

- `RunState`：`RUNNING → ABORT_REQUESTED → ABORTED → CLEANUP → DESTROYED`，终止失败态 `CLEANUP_FAILED`；abort 不可逆并递增 `epoch`；在途写请求标 `OUTCOME_UNKNOWN`（按 method/path/epoch 去重）；abort 时对已注册 HTTP 连接执行 `shutdown(SHUT_RDWR)` + close 中断阻塞请求；所有写请求发送前检查 epoch，未发送的写标 `NOT_SENT` 并拒绝；abort 后拒绝新的写请求与 GET 探测。
- 写请求追踪：`http_post_json` / `http_post_auth_raw` / `http_post_auth_json`（含 `/api/set-password`、`/api/login`、`/api/pet/think`）均为 tracked write；超时/连接中断/响应异常标记 `OUTCOME_UNKNOWN` 并进入 abort，不重试初始化、不复用 DB/runRoot。
- 信号处理：安装 `SIGINT`/`SIGTERM` handler，首次信号触发 abort 并进入清理；清理开始后忽略重复信号。
- 进程归属与清理：
  - 每次 spawn（AI stub/backend/Vite/Chrome）记录 PID/PGID/starttime/UID/exe/cmdline 哈希/端口/config 路径/runId 到 `runRoot/pids.json`（0600）。
  - `cleanup_process_tree` 逐成员验证（UID、PID starttime、`WB_E2E_RUN_ID`/`WB_E2E_ROLE`、exe）后发信号；优先 `os.pidfd_open` + `signal.pidfd_send_signal`，发送前二次校验；不凭 leader 宽杀；无法验证的成员记录 `unverified` 并使清理判定为 `CLEANUP_FAILED`。
  - Chrome 特殊校验：Chrome 子进程会重写 `/proc/pid/environ`，子成员按 `exe 含 chrome/chromium + cmdline 含本次 --user-data-dir=<profile>` 校验；`google-chrome` 包装器启动的 `cat` helper 按 `exe=cat + cmdline=[cat] + env runId/role` 校验；主进程仍按 env+starttime+exe 校验。CDP 断开不视为页面停止，清理时强制终止并确认整个已验证 Chrome 树退出。
  - 清理顺序 Chrome → Vite（含 esbuild 子进程）→ AI stub → Go 后端；残留扫描覆盖 `WB_E2E_RUN_ID` 进程与后端/CDP/stub/Vite 端口。
- 摘要与落盘：输出新增 `state`/`epoch`/`statesVisited`/`abortReason`/`outcomeUnknown`/`terminationVerified`/`pidsFile`；`artifacts/cleanup.json` 同步记录状态机轨迹、`terminationVerified`、`outcomeUnknown`、各组件清理结果与 PID 摘要。失败/取消时保留 runRoot 现场。
- 新增故障注入：`--fault-inject runtime-abort`（Phase R 后触发 abort，验证未发 Phase I 写、状态机走完、清理 CLEAN）；`--fault-inject vite-config` 检出篡改后也进入 abort 状态机。

## 2. 测试与验证结果

| 测试 | 结果 |
|---|---|
| `unittest test_ai_local_stub.py test_harness_state_machine.py test_vite_guard_contract.py` | 21 tests OK |
| Mode B `--ai-mode off` | 成功，13 checks PASS，`state=DESTROYED`，`cleanupStatus=CLEAN`，`terminationVerified=true` |
| Mode B `--ai-mode local-stub` | 成功，14 checks PASS，`DESTROYED`，`CLEAN` |
| Mode A `--ai-mode off` | 成功，17 checks PASS（103 条路由探针一致），`DESTROYED`，`CLEAN` |
| Mode A `--ai-mode local-stub`（连续 2 次） | 两次均成功，18 checks PASS，103 条路由探针，结果一致，`DESTROYED`，`CLEAN` |
| Mode A `--ai-mode off --fault-inject vite-config` | 成功检测篡改，18 checks PASS，状态机 `RUNNING→ABORT_REQUESTED→ABORTED→CLEANUP→DESTROYED`，`CLEAN` |
| Mode A `--ai-mode off --fault-inject runtime-abort` | 失败退出 1（预期），`RUNNING→ABORT_REQUESTED→ABORTED→CLEANUP→DESTROYED`，`outcomeUnknown=[]`，`CLEAN`，runRoot 保留现场 |
| Mode A `--ai-mode local-stub --timeout 0.001` | 失败退出 1（预期），启动超时，`DESTROYED`，`CLEAN`，保留 runRoot + `artifacts/cleanup.json` |
| SIGTERM 注入（2.5s 后发送） | 失败退出 1（预期），`abortReason=signal 15`，`RUNNING→ABORT_REQUESTED→ABORTED→CLEANUP→DESTROYED`，`CLEAN`，无残留 |
| 守卫契约单测 | 允许根内读；`spawn_blocked`、`fs_blocked`（/etc/passwd）、`outbound_http_blocked`、`import_blocked`（动态 import 越界）、`config_changed`（篡改冻结配置）全部检出 |
| `go test -tags sqlite_fts5 ./... -count=1` | 全部通过（`internal/server` 23.66s） |

所有 E2E 运行结束后无残留 `WB_E2E_RUN_ID` 进程、无残留监听端口、无临时 runRoot/二进制文件。

## 3. 安全与架构审查

- 生产路径无测试引用：`internal/`、`cmd/`、`frontend/src/`（文档除外）、`config.yaml`、`go.mod` 中无 `ai_stub`/`vite-runtime-guard`/`vite_e2e_plugin`/`vite-guard-loader`/`WB_E2E_*`/`__e2e/vite-identity` 引用。
- Vite 子进程：直接 `node` 启动 + 最小环境白名单，不继承真实 `AI_*`/`SMTP_*`/`OPENAI_*` 等变量；冻结配置只允许 `/api → 本次 Go` 代理。
- 守卫新增拦截矩阵：动态/越界 import（loader）、越界 FS 读/写、未授权子进程/Worker、非 loopback 网络访问、配置/包树/清单篡改、watcher 覆盖缺失/心跳/事件延迟/校验耗时/外部 sentinel；违规即退出并由 Harness 判定失败。
- 状态机：abort 不可逆、epoch 拒绝过期写、在途写标 `OUTCOME_UNKNOWN`、连接强制中断、初始化不重试、失败清理保留现场且区分 `DESTROYED` 与 `CLEANUP_FAILED`。
- 审查中修复的问题：`fs.realpathSync.native` 属性丢失导致 Vite 包解析失败；`/proc/version` 与父目录元数据探测误拦；`/tmp` 符号链接导致允许根 realpath 不一致；`.bin/vite` shell 包装器注入环境变量改为直接 node；Chrome 子进程 environ 重写导致成员校验误判；早期 `start_vite` 失败只清理 leader 导致 esbuild 子进程短暂残留。

## 4. 明确限制与 UNKNOWN

1. **Mode A 守卫为失败关闭型缓解，不是绝对隔离**：FS 白名单按根目录（`frontend`/`runRoot`）而非逐文件依赖清单；已存在目录的元数据探测与不存在路径探测放行；`/proc/version|cpuinfo|meminfo`、`/dev/null|urandom` 只读放行；Worker 内通过继承 preload 实现同等级拦截，但未证明独立隔离的内存级不可绕过；同 UID/root 恶意主体不在威胁模型。
2. **watcher 诊断**：通过 `fs.watch` 回调 + inotify fdinfo 覆盖核验 + 看门狗/心跳/事件延迟/全量哈希复验实现；未直接接入内核 inotify 溢出事件（`fs.watch` 不暴露），溢出导致的事件丢失由周期全量校验兜底，仍存在诊断粒度限制。
3. **same-PID 内部重启**：Vite 同 PID 内部重启且 proxy/routes/实例 token/摘要均未变化时无法证明保留同一插件行为，仍为 UNKNOWN/设计接受残余风险。
4. **TOCTOU**：OS 检查与请求发送之间、进程瞬间 fork/继承 FD 的窗口无法原子消除；依赖隔离临时环境 + 稳定复验 + 取消状态机缓解，标 UNKNOWN。
5. **CI 三 job**：按设计 §8.2「若 E2E harness 尚未合入/未闭环前置，不创建/不启用 pet-real-e2e job（当前保持无 CI 文件）」，本轮未新增 CI 文件；CI 现状仍为无 CI 文件（FAIL/UNKNOWN）。
6. **独立临时 VM/容器长跑与人工桌面验收**：本轮在本地完成了 Mode A 连续 2 次一致性与故障注入/信号清理验证；独立临时 VM/容器长跑与人工桌面人工验收未执行，标记 UNKNOWN。
7. **既有 Phase 0 限制**保持不变：既有 DB 缺失 WAL/SHM 兼容重启策略、`BROKEN` 以 503+Shutdown 回调终止、`dirfd/openat2` 逐级校验未扩展。
8. **Go 格式检查**：`gofmt -l cmd internal` 仅报告既有未跟踪改动的 `internal/db/inbox_audit.go` 与 `internal/server/mail_test.go`，本轮未修改这两个文件。

## 5. 本轮新增/修改文件

- 新增：
  - `frontend/tests/pet/stage10_1a/vite-guard-loader.mjs`
  - `frontend/tests/pet/stage10_1a/test_harness_state_machine.py`
  - `frontend/tests/pet/stage10_1a/test_vite_guard_contract.py`
  - `frontend/src/pet2d/docs/STAGE10_1A_2_PHASE1_STRICT_GUARD_AND_CANCELLATION_REPORT.md`
- 修改：
  - `frontend/tests/pet/stage10_1a/vite-runtime-guard.mjs`
  - `frontend/tests/pet/stage10_1a/e2e_harness.py`
  - `CHANGELOG.md`
- 未修改：生产 Go 代码、`frontend/src` 业务代码、`config.yaml`、依赖清单、CI、数据库结构。
