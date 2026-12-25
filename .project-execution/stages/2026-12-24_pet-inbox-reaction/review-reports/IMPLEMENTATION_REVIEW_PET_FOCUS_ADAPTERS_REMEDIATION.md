# STAGE12-1 桌宠主动感知/记忆/融合「补齐轮」实施审查（第 2 轮复审 / DEL-096）

## 首屏摘要（面向人）

- **一句话结论**：**FAIL（1 个阻断项）**。上一轮 B-02、B-03 已实质关闭；B-01 的 KeepAlive 生命周期整改方向正确、主体已修复（失活清理可执行、`/inbox` 等页面不再残留旧模块指针），但**仍存在残余串台竞态（记为 B-04）**：失活页面的 route watcher 在过渡帧仍会响应全局路由变化，导航到 `/file` 时会覆盖并清空本应写入的文件对象焦点。
- **当前状态**：第 2 轮独立复审完成；工作区仍为 HEAD `0570ac0` 上的 7 个未提交文件（与上一轮相同范围），本报告仅创建本文件，未修改任何源码、测试、配置、文档或既有报告，未 commit/push/deploy；结论不代表用户验收。
- **需要你做什么**：
  1. 退回 Implementer 修复 B-04（给失活页 watcher 增加当前路由守卫，或在失活前同步停止 watcher），并补做 `/todo?task=5 -> /file`、`/jobs?id=5 -> /file`（均含活动文件 tab）验证后再复审；
  2. 如用户坚持在当前状态验收，需在验收记录中逐项明确接受或拒绝 B-04 与 N-01~N-05 的残余风险，并安排后续补齐（本报告按分级规则给 FAIL，不代用户做验收决定）。
- **关键要点**：
  1. **B-02 已关闭**：`AiJobsView` 焦点改以 `selected`（`route.query.id`）为权威源；`/jobs?id=42` 深链与详情侧栏切换均正确上报 `job/<id>`；`?id=new` 与列表态（`selected=null`）上报 `jobs/none` 合法。
  2. **B-03 已关闭**：`TestPetAttentionHTTP` 关闭配置后使用不同 objectId，断言 200 + `"ignored":true` 且工作记忆仍为旧对象、不含新对象（handler 在禁用分支早退，断言非空转）；`TestPetChatModePayloadAndPetMindStub` 已断言工作记忆注入（`prep.msgs` 含 `docs/wm.md`、`42s`）、pet 工具表严格等于 `petTools()`、模型幻觉调用 `write_file` 在下一轮 tool result 中出现 `tool not allowed: write_file`，并验证 `suggest`/文本解析。
  3. **B-01 主体修复但未完全关闭（见 B-04）**：Run/Todo/AiJobs 均已改用 `onActivated`/`onDeactivated` 且保留 `onUnmounted`；TodoView Options API `setup()` 中注册组合式生命周期合法；但 `petFocusActive=false` 只在 `onDeactivated` 设置，而 Vue 3.5.41 的 `onDeactivated` 在 post-render flush 执行（晚于 watcher 的 pre-flush 队列）。由于 `PetLayer` 作为 `App.vue` 静态子组件早于懒加载页面挂载（uid 更小），其 `route.path` watcher 先写入 `file/<path>`，随后失活页 watcher 在 `petFocusActive` 仍为 true 时写入 `todo/none` 或 `jobs/none` 覆盖，最后 post flush 的 `onDeactivated` 把该模块清空为 `null` → `/file` 最终丢失文件对象指针，只能回退上报 `file/none`。
  4. **前序非阻断项**：N-01 部分改善（补充了工具表严格相等与工作记忆注入断言），仍缺 reactions 401/取出清空/组织隔离、429 HTTP、`web_search=false` 过滤等；N-02~N-04 未见改动，仍成立。
  5. **验证命令复跑通过**：`npm run build` 退出码 0（`✓ built in 14.43s`）；`go test -tags sqlite_fts5 ./internal/server -run 'TestPet|TestToolGrantAllowedTools' -count=1` PASS（`ok ... 6.912s`）；`go build -tags sqlite_fts5 ./...` 退出码 0；`gofmt -l internal/server/pet_attention_test.go` 无输出。
- **未决 / 风险**：未做真实浏览器手工复现（遵循不新增/运行前端集成测试约束，仅静态核对代码路径并对照本机 Vue 3.5.41 运行时源码确认调度顺序）；未运行全仓 Go 测试；未调用真实 LLM（测试使用本地 stub）；`frontend/dist` 由构建命令重新生成但被 `.gitignore:39`（`*/dist/`）忽略，未出现在 `git status`。B-04 为确定性调度时序可推导的行为缺陷，未录制浏览器复现。

> Deliverable ID：`DEL-096`
> Stage 目录：`.project-execution/stages/2026-12-24_pet-inbox-reaction/`（历史阶段命名沿用旧规则）
> 日期：`2026-12-24`
> 类型：`IMPLEMENTATION_REVIEW`（第 2 轮复审）
> 输出文件：`.project-execution/stages/2026-12-24_pet-inbox-reaction/review-reports/IMPLEMENTATION_REVIEW_PET_FOCUS_ADAPTERS_REMEDIATION.md`
> 审查结论：**FAIL**

## 元数据

| 字段 | 值 |
|---|---|
| Deliverable ID | `DEL-096` |
| Stage ID / Stage 目录 | `stage12-1` / `.project-execution/stages/2026-12-24_pet-inbox-reaction/` |
| 日期 | `2026-12-24` |
| Artifact Type | `IMPLEMENTATION_REVIEW`（第 2 轮复审） |
| 审查输入 | 第 1 轮报告 `DEL-095`（`IMPLEMENTATION_REVIEW_PET_FOCUS_ADAPTERS.md`，FAIL：B-01/B-02/B-03 + N-01~N-04）；HEAD `0570ac0` 上 7 个未提交文件 |
| 审查对象 | `frontend/src/composables/usePetFocus.ts`、`frontend/src/components/pet/PetLayer.vue`、`frontend/src/components/ai/AiChat.vue`、`frontend/src/views/RunView.vue`、`frontend/src/views/TodoView.vue`、`frontend/src/views/AiJobsView.vue`、`internal/server/pet_attention_test.go` |
| Reviewer | 独立 Reviewer（未参与本轮实施、测试或前序决策） |
| 报告自身状态 | 仅创建本报告；未修改任何源码、测试、配置、文档、既有报告或 `MANIFEST.md`；未 commit/push/deploy |

**Reviewer 独立性声明**：本人未参与 `stage12-1` 本轮补齐整改的设计、实施、测试或前序决策，亦未修改任何被审对象。审查基于只读阅读第 1 轮报告、设计 V7、测试计划、工作区源码/测试、`git diff` 与只读命令复跑完成。除创建本报告外未写入仓库任何文件；复跑 `npm run build` 仅重新生成被 `.gitignore` 忽略的 `frontend/dist` 构建产物。本报告不构成用户验收，不授权提交/推送/部署。

## 审查对象与命令记录

### 基线

- `git rev-parse --short HEAD`：`0570ac0`
- `git diff --stat`：7 files changed, 195 insertions(+), 13 deletions(-)（含前一轮改动 + 本轮整改）
- 第 1 轮报告：`.project-execution/stages/2026-12-24_pet-inbox-reaction/review-reports/IMPLEMENTATION_REVIEW_PET_FOCUS_ADAPTERS.md`（`DEL-095`，未修改）

### 本轮文件改动摘要

| # | 文件 | 本轮整改内容 |
|---|---|---|
| 1 | `frontend/src/composables/usePetFocus.ts` | 保持 `registerPetFocusSink` 补发初始焦点、`clearPetFocusIfModule` 模块级清理 |
| 2 | `frontend/src/components/pet/PetLayer.vue` | 保持 `watch([activeTabPath, () => route.path])` 文件焦点适配（仅在 `/file*` 写入/离开时按模块清理） |
| 3 | `frontend/src/components/ai/AiChat.vue` | 保持面板打开时上报 AI 会话、关闭/卸载按模块清理 |
| 4 | `frontend/src/views/RunView.vue` | 改用 `onActivated`/`onDeactivated` + `petFocusActive` 守卫；保留 `onUnmounted`；空 runId 改用 `clearPetFocusIfModule('runs')` |
| 5 | `frontend/src/views/TodoView.vue` | 改用 `onActivated`/`onDeactivated` + `petFocusActive` 守卫；保留 `onUnmounted` |
| 6 | `frontend/src/views/AiJobsView.vue` | 改用 `selected`（`route.query.id`）权威源 + `onActivated`/`onDeactivated` 守卫；保留 `onUnmounted` |
| 7 | `internal/server/pet_attention_test.go` | 补强 `TestPetAttentionHTTP` 关闭配置断言；补强 `TestPetChatModePayloadAndPetMindStub` 工作记忆注入、工具表严格相等、幻觉写工具拒绝与解析断言 |

### 命令记录（只读复跑，如实记录）

| # | 命令 | 实测结果 |
|---|---|---|
| 1 | `cd /data/workspace/workbench/frontend && set -o pipefail; npm run build 2>&1 \| tail -20; echo "NPM_BUILD_EXIT=$?"` | **通过**：`NPM_BUILD_EXIT=0`，`check-ui-tokens` + `vue-tsc --noEmit` + `vite build`，输出 `✓ built in 14.43s`。仅重写被忽略的 `frontend/dist`（`.gitignore:39`），`git status --short` 无新增构建产物。 |
| 2 | `cd /data/workspace/workbench && CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/server -run 'TestPet\|TestToolGrantAllowedTools' -count=1` | **通过**：`ok github.com/yiiewang/workbench/internal/server 6.912s`，`GO_TEST_EXIT=0`。另以 `-v` 复跑确认 `TestPetAttentionHTTP`、`TestPetChatModePayloadAndPetMindStub`、`TestPetToolsAndGrant`、`TestToolGrantAllowedToolsAndZeroGrant` 等均 PASS（`ok ... 6.930s`）。 |
| 3 | `cd /data/workspace/workbench && CGO_ENABLED=1 go build -tags sqlite_fts5 ./...` | **通过**：无输出，`GO_BUILD_EXIT=0`。 |
| 4 | `cd /data/workspace/workbench && gofmt -l internal/server/pet_attention_test.go` | 无输出（退出码 0）。 |
| 5 | `cd /data/workspace/workbench && git status --short`（写本报告前） | 仅 7 个 `M` 文件 + 既有未跟踪第 1 轮审查报告 `?? .../IMPLEMENTATION_REVIEW_PET_FOCUS_ADAPTERS.md`；无范围外改动。写本报告后仅新增本报告 `?? .../IMPLEMENTATION_REVIEW_PET_FOCUS_ADAPTERS_REMEDIATION.md`。 |

> 未运行的项：全仓 Go 测试（仅指定 `-run` 过滤）、前端集成/浏览器自动化测试（遵循不新增/运行前端集成测试的约束）、真实 LLM（stub 本地服务）。针对 B-04，只读检查了本机已安装的 `@vue/runtime-core@3.5.41` 运行时源码（路径见 B-04 证据）以确认调度时序。

## B-01/B-02/B-03 关闭核对

### B-01 — KeepAlive 下焦点清理与失活页 watcher 串台：**未完全关闭（主体修复，残余问题记为 B-04）**

| 核对子项 | 结果 | 证据 |
|---|---|---|
| Run/Todo/AiJobs 改为 `onActivated`/`onDeactivated` 上报/清理 | **通过** | `frontend/src/views/RunView.vue:26-28`；`frontend/src/views/TodoView.vue:58-60`；`frontend/src/views/AiJobsView.vue:138-140` |
| `onUnmounted` 清理保留 | **通过** | `RunView.vue:28`、`TodoView.vue:60`、`AiJobsView.vue:140` 均保留 `clearPetFocusIfModule(...)` |
| 运行页卸载清理 | **通过** | `RunView.vue:28` 保留；另 `RunView.vue:23` 空 runId 用 `clearPetFocusIfModule('runs')`，不会误清其它模块（如 `/runs/5 -> /file` 时不会清掉 `file`） |
| TodoView Options API `setup()` 中 hook 注册合法性 | **通过** | `TodoView.vue:43-61` 为 `export default { setup() { ... } }`，`useRoute()` 后同步调用 `watch`/`onActivated`/`onDeactivated`/`onUnmounted`（均在 `setup()` 同步执行、无 early return）；仓内既有 `frontend/src/composables/useTodoApp.ts:99-100` 亦在 TodoView setup 调用 `onActivated`/`onDeactivated`，且 `npm run build` 通过 |
| AiJobs `selected` 为 `'new'`/`null` 处理合法 | **通过** | `AiJobsView.vue:120-125`：`'new'`→`'new'`、无/非法 id→`null`、正数→number；`AiJobsView.vue:133-135` 仅 number 且 >0 上报 `job/<id>`，其余上报 `jobs/none`（`objectId:''`、`mode:'view'`），符合 `usePetFocus.ts:9` 的 `objectType==='none'` 合法性要求 |
| 失活后不再响应全局路由变化、无残余串台 | **未完全通过（B-04）** | `petFocusActive` 仅在 `onDeactivated` 置 false（`TodoView.vue:59`、`AiJobsView.vue:139`、`RunView.vue:27`），但 Vue 3.5.41 中 KeepAlive 的 `da`/`onDeactivated` 通过 `queuePostRenderEffect` 延后到 post flush（见 B-04）；失活页 watcher 在过渡帧仍以 `petFocusActive=true` 执行并写全局焦点，导致导航至 `/file` 时覆盖并清空文件对象焦点。`/inbox` 等非 `/file` 目标最终清为 `null`（由 observer 按路由回退），原“陈旧 `jobs/<id>`/`todo/none` 持续上报”问题已消除 |

### B-02 — AiJobsView 焦点以 `selected` 为准：**已关闭**

| 核对子项 | 结果 | 证据 |
|---|---|---|
| 以 `selected`（`route.query.id`）为权威源 | **通过** | `AiJobsView.vue:120-127` 从 `route.query.id` 计算 `selected`；`AiJobsView.vue:129-137` 的 `applyJobPetFocus` 读取 `selected.value`，不再读取 `aiJobsPreviewId` |
| 深链 `/jobs?id=N` | **通过** | 首次挂载在 KeepAlive 内触发 `onActivated`（Vue 对 KeepAlive 子组件挂载队列化 `a` 钩子；页面组合式 hook 经 `registerKeepAliveHook` 注入 boundary 的 `a`），`AiJobsView.vue:138` 置 `petFocusActive=true` 并调用 `applyJobPetFocus()`，`selected=N` 上报 `{module:'jobs',objectType:'job',objectId:'N',mode:'view'}`（`:134`） |
| 详情页切换任务 | **通过** | `frontend/src/components/sidebar/AiJobsSidebar.vue:75-81` 详情/运行模式下仅 `router.push({ query })` 改 `?id=`；`AiJobsView.vue:137` 的 `watch(selected, applyJobPetFocus)` 在激活态更新为新的 `job/<id>`；经列表模式点击侧栏仅改 `aiJobsPreviewId`（`:70-73`）不再干扰详情焦点 |
| `'new'`/`null` 行为 | **通过** | `/jobs?id=new`→`jobs/none`；`/jobs`（无 id）→`jobs/none`；均通过 `usePetFocus` 校验（`usePetFocus.ts:9`） |
| 附注（NON-BLOCKING） | **记录** | 列表模式下 `selected===null`，现实现固定上报 `jobs/none`，未使用 `aiJobsPreviewId` 上报列表预览 job id。本轮要求“以 selected 为准”，该行为可接受；若产品预期列表预览也报 job id，需另行在设计/验收中明确（第 1 轮建议曾提出“仅列表模式用预览 id”的备选方案） |

### B-03 — 后端新增测试真实证明声明目的：**已关闭**

| 核对子项 | 结果 | 证据 |
|---|---|---|
| 关闭配置“200 忽略且不写工作记忆” | **通过（非空转）** | `internal/server/pet_attention_test.go:121-129`：先写入 `docs/a.md` 并断言工作记忆含之（`:119-120`）；将 `srv.cfg.AI.PetAttention.Enabled=&false` 后改用**不同**对象 `docs/ignored.md`（`:122-125`），断言响应体含 `"ignored":true`（`:126`）、工作记忆仍含 `docs/a.md` 且不含 `docs/ignored.md`（`:127-129`）。对应实现 `internal/server/pet_attention.go:249-252` 在禁用分支解析请求/更新工作记忆/触发评估之前直接返回 `{"ok":true,"ignored":true}`；若移除门禁，则既无 `ignored:true` 又会把当前焦点写入 `docs/ignored.md`，两处断言都会失败。原先被丢弃的无关 GET 调用已移除 |
| 工作记忆注入（`prep.msgs` 内容） | **通过** | `pet_attention_test.go:135-139` 通过 `updateWorking(1,2,...)` 预置 `docs/wm.md`/`DwellMs=42000`；`:141-157` 以 `Pet:true` 调 `prepareAIChat` 并遍历 `prep.msgs`，断言包含 `docs/wm.md` 与 `42s`。实现 `internal/server/aichat.go:352-356` 仅在 `req.Pet` 时追加 `petWorkingMemoryPrompt(...)`（`pet_attention.go:122-159` 生成 `docs/wm.md`、`42s`）；测试 DB 无记忆，其他消息不含这两个值，断言有效 |
| pet 模式工具表严格等于 `petTools()` | **通过** | `pet_attention_test.go:151` 断言 `assert.Equal(t, toolNamesOf(srv.petTools()), petPayloadToolNames(t, payload))`；测试 `:134` 注入 `mcp_exa_web_search`（`normalizeTool` 为 mcp + `search` 补 `web.search` 能力，被 pet Profile 的 `web.search` 选中），证明 payload 走 `petTools()` 而非 `allTools()`；实现 `aichat.go:448-456` 在 `prep.petMode` 时取 `s.petTools()`，`pet_attention.go:71-84` 按其过滤 |
| stub 下模型幻觉调用写工具被拒绝（第 2 轮含 `tool not allowed: write_file`） | **通过** | `pet_attention_test.go:159-179` 本地 `httptest` stub 第 1 轮返回 `agentCall("c1","write_file",...)`，第 2 轮返回 `{"decision":"suggest","text":"hi"}`；`:185-195` 断言至少 2 轮、第 1 轮工具表等于 `petTools()` 且不含 `write_file`（`:186-187`），第 2 轮请求的 tool 消息内容含 `tool not allowed: write_file`（`:188-195`）。拒绝来自 `internal/server/aijob_agent.go:290-294` `execAgentTool` 白名单校验（`ToolNames` 为 `petTools()` 名单，`:302`），未执行写文件、未走审批 |
| 输出解析 | **通过** | `pet_attention_test.go:180-181` 断言 `decision=="suggest"` 且 `text` 含 `hi`，验证 `runPetMind`→`parsePetReaction`（`pet_reactor.go:286-317`）路径；`assert.True(strings.Contains(text,"hi"))` 略宽，见 N-05 |
| 是否访问真实 LLM | **通过** | 全测试使用 `httptest.NewServer` 本地 stub（`pet_attention_test.go:163-176`），`prepareAIChat` 段使用 `http://example.invalid/v1` 且不实际请求（`rag` 为 nil），无真实 LLM 调用 |

## 新发现

### B-04 — BLOCKING：失活页 route watcher 在过渡帧仍响应全局路由变化，导航至 `/file` 时覆盖并丢失文件对象焦点（B-01 残余）

- **证据（代码路径）**：
  - `frontend/src/views/TodoView.vue:49-59`：`petFocusActive` 初值 false，守卫 `if (!petFocusActive.value) return`；`watch(() => route.query.task, applyTodoPetFocus)`（`:57`）**无当前路由判断**；`applyTodoPetFocus` 在无 task 时仍写 `setPetFocus({module:'todo',objectType:'none',...})`（`:55`）。`petFocusActive=false` 仅在 `onDeactivated`（`:59`）设置。
  - `frontend/src/views/AiJobsView.vue:130-139`：同类实现；`watch(selected, applyJobPetFocus)`（`:137`）在 `selected` 变 `null` 时写 `jobs/none`（`:135`）；`petFocusActive=false` 仅在 `onDeactivated`（`:139`）设置。
  - `frontend/src/components/pet/PetLayer.vue:361-370`：`watch([activeTabPath, () => route.path])` 在路由进入 `/file*` 时写 `file/<path>`；离开时只按 `file` 模块清理，不负责重复断言文件焦点。
  - `frontend/src/App.vue:81` 将 `PetLayer` 作为静态子组件挂载；`frontend/src/router/index.ts:45-46` 的 `DefaultLayout` 与各页面为懒加载路由组件，首屏挂载时 `PetLayer` 的 uid 小于页面组件 uid。
- **时序证明**：
  - 本机 Vue `3.5.41`（`frontend/node_modules/.pnpm/@vue+runtime-core@3.5.41/node_modules/@vue/runtime-core/dist/runtime-core.cjs.js`）：watcher 的 pre job 以 `job.id = instance.uid` 入队（`:911-915`，组件更新 job 同见 `:6290`）；`flushJobs` 按 id 升序执行主队列，全部执行完后才 `flushPostFlushCbs`（`:394-428`）；KeepAlive 的 `sharedContext.deactivate` 将 `instance.da`（`onDeactivated`）放入 `queuePostRenderEffect`（`:2919-2932`）。
  - 因 `PetLayer` uid 小于懒加载页面 uid：路由变化时 `PetLayer` 的文件 watcher 先执行写入 `file/<path>`；随后失活页的 watcher（uid 更大、仍在主队列）执行时 `petFocusActive` 尚未被 post-flush 的 `onDeactivated` 置 false，于是写入 `todo/none` 或 `jobs/none` 覆盖；主队列结束后 post flush 执行 `onDeactivated`→`clearPetFocusIfModule('todo'|'jobs')` 命中当前模块清空为 `null`。
- **复现路径（静态推导，确定性）**：
  1. 打开 `/todo?task=5` 并停留（`getPetFocus()` 为 `todo/task/5`）；
  2. 点击已打开的文件 tab 进入 `/file`（或 `/todo?task=5 -> /file`，`activeTabPath` 非空）；
  3. 期望焦点为 `{module:'file',objectType:'file',objectId:<path>,mode:'view'}`；实际 `getPetFocus()` 最终为 `null`：`PetLayer` 写入的 `file/<path>` 被失活 TodoView 的 `todo/none` 覆盖，随后 `onDeactivated` 将 `todo` 清空。`AttentionObserver` 收到 `updateFocus(null)` 后 `clearFocus()`，下一次上报只能走无焦点路由回退 `file/none`（丢失文件对象指针与最近记录中的文件路径）。
  - 同理 `/jobs?id=5 -> /file`：AiJobs 失活 watcher 写 `jobs/none` 覆盖 `file/<path>`，`onDeactivated` 清空 `jobs`，最终仍为 `null`→上报 `file/none`。
  - 对照：`/runs/5 -> /file` 不触发该覆盖（`RunView.vue:23` 空 id 时调用 `clearPetFocusIfModule('runs')`，因当前模块已为 `file` 而不会清理）；`-> /inbox` 等目标最终为 `null`（observer 按路由回退 `inbox/none`，不残留旧模块错误），但“失活页 watcher 仍响应全局路由变化”这一 B-01 核对点本身未满足。
- **影响**：
  1. 违反 B-01 要求“失活页的 route watcher 不再响应全局路由变化”，在过渡帧发生全局焦点写串台（旧页面覆盖新页面焦点）；
  2. 从 Todo/Jobs 进入 `/file` 这一核心路径丢失文件对象指针，桌宠上下文退化为“当前页面：file”，直到用户再次切换文件 tab 或再次发生路由变化；第一轮建议的手工验证点 `/todo?task=5 -> /file`（含活动文件 tab）无法通过；
  3. 未构成隐私泄漏（仍只传指针），也未见陈旧旧模块长期残留（`onDeactivated` 会清空），但属于具体正确性缺口。
- **建议**：
  - 给所有依赖 `useRoute()` 且可能失活的焦点 watcher 增加当前路由守卫，例如 `TodoView.vue`：`watcher` 内 `if (!petFocusActive.value || route.path !== '/todo') return`（或 watch `[() => route.query.task, () => route.path]`）；`AiJobsView.vue`：`if (!petFocusActive.value || route.path !== '/jobs') return`；`RunView.vue` 同样可加 `route.path.startsWith('/runs/')` 防御（当前 else 分支安全）；
  - 或改为在 `onActivated` 中注册、`onDeactivated` 中停止加载在路由守卫/`watch` 的 stop 句柄，确保失活即不再监听全局路由；
  - 如保留现有监听，可让 `PetLayer`/文件适配在路由完成后的下一 tick 重新断言当前文件焦点，或为 `/file` 增加与其它视图一致的激活/失活上报逻辑（同时注意与 AiChat 面板的优先级，见 N-02）；
  - 回归验证至少覆盖：`/todo?task=5 -> /file`（活动 tab）、`/jobs?id=5 -> /file`（活动 tab）、`/todo?task=5 -> /inbox`、`/jobs?id=5 -> /inbox`、`/runs/5 -> /file`，核对最终 `getPetFocus()` 与上报 payload。

### N-05 — NON-BLOCKING：PetMind 测试拒绝路径命中白名单层而非 grant 层，个别断言可加强

- **证据**：
  - `pet_attention_test.go:170-172` 第 1 轮 stub 让模型调用 `write_file`，实际拒绝来自 `internal/server/aijob_agent.go:292-294`（`!containsString(names, name)` → `tool not allowed: write_file`），未执行到 `internal/server/tool_registry.go:329-331` 的 `authorizeTool` grant `AllowedTools` Deny 分支（该文案为 `tool "..." is not allowed in current profile`）。测试另以 `:186-187` 断言首轮 payload 工具表严格等于 `petTools()` 且不含 `write_file`，已证明模型看不到写工具且幻觉调用被拒绝，满足本轮 B-03 要求；但 grant 级拒绝文案未由该用例直接覆盖（既有 `TestPetToolsAndGrant`/`TestToolGrantAllowedToolsAndZeroGrant` 覆盖工具授权语义）。
  - `pet_attention_test.go:180-181` 用 `strings.Contains(text, "hi")` 而非精确等于 `hi`，若解析输出被拼接杂文本仍可能通过；`decision` 断言已能证明 JSON 解析路径。
- **影响**：不影响 B-03 关闭结论；属测试精确度/覆盖深度的非阻断改进项。
- **建议**：如需覆盖 grant Deny 文案，可在 stub 中让模型调用一个在 `petTools()` 内但被 grant 拒绝的工具（当前 `petGrant` 与 `petTools` 一致，较难构造），或在单元测试层直接验证 `authorizeTool`；文本断言可改为 `assert.Equal(t, "hi", text)`。

### 前序非阻断项 N-01 ~ N-04 复核

| 编号 | 当前状态 | 说明 / 证据 |
|---|---|---|
| N-01 | **仍为 NON-BLOCKING（部分改善）** | B-03 整改已补上工具表严格等于 `petTools()` 与工作记忆注入；仍缺：`/api/pet/reactions` 未登录 401、非空取出后二次为空、组织隔离；`POST /api/pet/attention` 429 限流 HTTP 路径；`web_search=false` 时 `petTools()` 过滤（当前测试默认 `UseWebSearch()==true`，见 `config/pet.go:15`）。见 `pet_attention_test.go:100-130,132-196` |
| N-02 | **仍为 NON-BLOCKING** | AiChat 关闭面板 `clearPetFocusIfModule('ai-chat')` 将当前焦点清成 `null`，不恢复底层文件/任务焦点（`AiChat.vue:112-117`）；面板打开期间 `/file` 下 `activeTabPath` 变化会由 `PetLayer.vue:361-370` 直接写 `file` 覆盖 `ai-chat`。另 B-04 修复时需避免文件焦点与面板优先级冲突 |
| N-03 | **仍为 NON-BLOCKING** | `usePetFocus.ts:10` 仍按 UTF-16 `.length > 200` 与非法字符校验，`:21` 校验失败静默 `return` 保留旧焦点；后端 `pet_attention.go:172-185` 用 `utf8.RuneCountInString` + trim 口径，边界仍不完全一致 |
| N-04 | **仍为 NON-BLOCKING** | `frontend/src/stores/identityReset.ts:26-36` 未清理 `usePetFocus` 模块级 `current` 与 `useAiJobsUi.ts:9` 的 `aiJobsPreviewId`；SPA 内换账号/切换组织后、适配器重新写入前可能短时残留旧指针 |

## 结论与验收建议

### 整体结论

**FAIL**（`BLOCKING`：B-04〔B-01 残余〕；`NON-BLOCKING`：N-01 ~ N-05）。

- **已关闭/通过项**：
  - **B-02 已关闭**：AiJobsView 以 `selected` 为权威源，深链与详情切换均正确上报；`'new'`/`null` 合法回退 `jobs/none`；
  - **B-03 已关闭**：关闭配置忽略/不写工作记忆、工作记忆注入、pet 工具表严格相等、幻觉写工具拒绝（含 `tool not allowed: write_file`）与输出解析均有真实断言且测试 PASS；无真实 LLM 访问；
  - **B-01 主体修复**：Run/Todo/AiJobs 已改用 `onActivated`/`onDeactivated`，`onUnmounted` 清理保留，TodoView Options API `setup()` 注册合法，`/inbox` 等页面不再残留旧模块指针；
  - 隐私边界仍符合（仅对象指针，不采集正文/输入值）；构建、定向 Go 测试、全量 Go build 均通过；改动文件在授权范围内（7 个已修改文件 + 第 1 轮既有报告 + 本报告，无范围外改动）。
- **阻断原因**：
  - **B-04（B-01 残余）**：失活页 route watcher 在 `onDeactivated` 的 post flush 前仍响应全局路由变化；`PetLayer` 先写 `file/<path>` 后被失活页 watcher 覆盖为 `todo/none` 或 `jobs/none`，再由 `onDeactivated` 清空，导致 `/todo?task=5 -> /file`、`/jobs?id=5 -> /file` 丢失文件对象指针（最终回退 `file/none`）。

### 是否可进入用户验收

**不建议在当前状态下进入用户验收**；建议按以下顺序处理：

1. Implementer 修复 B-04：为 Todo/Run/AiJobs 的 route/query watcher 增加当前路由守卫（或失活前停止 watcher），确保失活页不再响应全局路由变化，并验证导航至 `/file` 时文件焦点不被覆盖/清空；
2. 修复后重新做独立实施复审（B-04 关闭核对 + 手工验证清单：`/todo?task=5 -> /file`（活动 tab）、`/jobs?id=5 -> /file`（活动 tab）、`/todo?task=5 -> /inbox`、`/jobs?id=5 -> /inbox`、`/runs/5 -> /file`，检查最终 `getPetFocus()` 与上报 payload）；
3. N-01~N-05 可按需随修复一并处理，或在验收记录中明确接受/拒绝并安排后续补齐；
4. 用户如需在当前状态验收，应在验收记录中逐项明确接受或拒绝 B-04 与上述非阻断项风险（本报告不代用户做验收决定）。

> 本报告仅创建上述唯一文件 `IMPLEMENTATION_REVIEW_PET_FOCUS_ADAPTERS_REMEDIATION.md`；未修改任何源码、测试、配置、文档或既有报告，未执行 commit/push/deploy。上述结论仅代表独立 Reviewer 审查意见，不代表用户验收。
