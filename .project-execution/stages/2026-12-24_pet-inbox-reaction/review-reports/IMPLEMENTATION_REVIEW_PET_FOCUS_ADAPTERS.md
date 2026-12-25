# STAGE12-1 桌宠主动感知/记忆/融合「补齐轮」独立实施审查报告（DEL-095）

## 首屏摘要（面向人）

- **一句话结论**：**FAIL（3 个阻断项）**。本轮补齐的文件/AI Chat/AiJobs 焦点适配与 HTTP 级测试方向正确、构建与定向测试均通过，但存在 **KeepAlive 下清理失效导致的焦点串台/陈旧指针**、**AiJobsView 详情页焦点取错数据源（列表预览 id 而非当前详情 id）**，以及**新增后端测试的断言不足以证明其声明的目的（关闭配置“忽略”、工作记忆注入、PetMind petGrant/只读工具均未被真正断言）**。
- **当前状态**：独立实施审查完成；本轮工作区改动仍未提交（HEAD `0570ac0`，7 个未提交文件）；本报告仅创建审查文件，未修改任何源码、测试、配置、文档或既有报告，未 commit/push/deploy；结论不代表用户验收。
- **需要你做什么**：
  1. 退回 Implementer 修复 B-01/B-02/B-03 后重新提交审查（修复前不建议进入用户验收）；
  2. 用户如坚持先验收，需在验收记录中明确接受或拒绝上述风险，并安排补齐（但本报告按分级规则给 FAIL，不代用户做验收决定）。
- **关键要点**：
  1. **前端适配器只上报指针**：`AttentionFocus` 仅含 `module/objectType/objectId/mode`，未采集正文/输入值/DOM 文本，隐私边界设计符合；`usePetFocus` 的 sink 补发初始焦点、`clearPetFocusIfModule` 的模块级清理实现本身正确。
  2. **KeepAlive 使 `onUnmounted` 清理不执行，且失活组件 watcher 仍活跃**：`DefaultLayout.vue:281-288` 用 `<KeepAlive>` 包裹页面，切页触发 `deactivated` 而非 `unmounted`；`TodoView.vue:48-53` 的 `route.query.task` watcher 在组件失活后仍会响应全局路由变化并写入 `todo/none`，`AiJobsView.vue:41-46` 的卸载清理永不执行，导致在 `/inbox` 等未适配页面仍上报旧 `jobs/<id>` 或 `todo/none`。
  3. **AiJobsView 焦点源错误**：适配器只 watch `aiJobsPreviewId`（列表预览选中，`AiJobsView.vue:41-45`），未使用详情页权威的 `selected`（`route.query.id`，`:127-134`）；详情页切换任务或直接访问 `/jobs?id=N` 时会漏报或上报前一个预览任务 id。
  4. **后端新增测试“目标大于断言”**：`TestPetAttentionHTTP:103-107` 只断言关闭配置后返回 200（同 payload 无法区分“忽略”与“写入工作记忆”）；`TestPetChatModePayloadAndPetMindStub:113,129` 注释声称覆盖“注入工作记忆”“PetMind + petGrant + 只读工具”，实际未构造工作记忆、未断言 prompt 注入、stub 直接返回最终文本未触发工具调用，未验证 grant 拒绝/工具表下发给上游。
  5. **验证命令如实复跑通过**：`npm run build` 退出码 0（`vue-tsc` + `vite build`，`✓ built in 14.54s`）；`CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/server -run 'TestPet|TestToolGrantAllowedTools' -count=1` PASS（`ok ... 6.989s`）；`CGO_ENABLED=1 go build -tags sqlite_fts5 ./...` 退出码 0。
- **未决 / 风险**：未做真实浏览器手工验证（不改用自动化前端测试的约束下仅静态核对代码路径）；未运行全仓 Go 测试；未调用真实 LLM；`frontend/dist` 由构建命令重新生成但被 `.gitignore:39`（`*/dist/`）忽略，未出现在 git 状态；B-01/B-02 为静态代码路径可确定的行为缺陷，未做浏览器复现录制。

> Deliverable ID：`DEL-095`
> Stage 目录：`.project-execution/stages/2026-12-24_pet-inbox-reaction/`（历史阶段命名沿用旧规则）
> 日期：`2026-12-24`
> 类型：`IMPLEMENTATION_REVIEW`（补齐轮独立实施审查）
> 输出文件：`.project-execution/stages/2026-12-24_pet-inbox-reaction/review-reports/IMPLEMENTATION_REVIEW_PET_FOCUS_ADAPTERS.md`
> 审查结论：**FAIL**

## 元数据

| 字段 | 值 |
|---|---|
| Deliverable ID | `DEL-095` |
| Stage ID / Stage 目录 | `stage12-1` / `.project-execution/stages/2026-12-24_pet-inbox-reaction/` |
| 日期 | `2026-12-24` |
| Artifact Type | `IMPLEMENTATION_REVIEW` |
| 审查对象 | HEAD `0570ac0` 上「补齐轮」未提交工作区改动（7 个文件，见下） |
| Reviewer | 独立 Reviewer（未参与本轮实施、测试或前序决策） |
| 报告自身状态 | 仅创建本报告；未修改任何源码、测试、配置、文档、既有报告或 `MANIFEST.md`；未 commit/push/deploy

**Reviewer 独立性声明**：本人未参与 `stage12-1` 本轮补齐的设计、实施、测试或前序决策，亦未修改任何被审对象。审查基于只读阅读设计 V7、前序实施审查、测试计划、工作区源码/测试与只读命令复跑完成。除创建本报告外未写入仓库任何文件；复跑 `npm run build` 仅重新生成被 `.gitignore` 忽略的 `frontend/dist` 构建产物。本报告不构成用户验收，不授权提交/推送/部署。

## 审查对象与证据

### 基线

- `git log --oneline -3`：`0570ac0 (HEAD -> main, origin/main) docs(governance): record stage12-1 commit, push and local deployment`；前置 `508c2c5 feat: add pet proactive awareness, memory and fused reactions`。
- `git diff --stat`：7 files changed, 114 insertions(+), 7 deletions(-)。

### 本轮未提交文件（均在任务清单列出的范围内）

| # | 文件 | 变更摘要 |
|---|---|---|
| 1 | `frontend/src/composables/usePetFocus.ts` | `registerPetFocusSink` 注册时补发 `current`；新增 `clearPetFocusIfModule` |
| 2 | `frontend/src/components/pet/PetLayer.vue` | 新增 `watch([activeTabPath, () => route.path])` 文件焦点适配 |
| 3 | `frontend/src/components/ai/AiChat.vue` | 新增 `watch([dbSessionId, panelOpen])` 与 `onUnmounted` AI 会话焦点适配 |
| 4 | `frontend/src/views/AiJobsView.vue` | 新增 `watch(aiJobsPreviewId)` 与 `onUnmounted` 任务焦点适配 |
| 5 | `frontend/src/views/RunView.vue`、`frontend/src/views/TodoView.vue` | 卸载清理改用 `clearPetFocusIfModule` |
| 6 | `internal/server/pet_attention_test.go` | 新增 `TestPetAttentionHTTP`、`TestPetChatModePayloadAndPetMindStub` |

### 参考文档

- 设计 V7：`.project-execution/stages/2026-12-24_pet-inbox-reaction/design/STAGE12-1_DESIGN_PET_INBOX_REACTION.md`（§3.4/§3.7/§4）
- 前序实施审查：`.project-execution/stages/2026-12-24_pet-inbox-reaction/review-reports/STAGE12-1_IMPLEMENTATION_REVIEW_REMEDIATION_V2.md`（`DEL-089`）
- 测试计划：`.project-execution/stages/2026-12-24_pet-inbox-reaction/test-plans/STAGE12-1_TEST_PLAN_PET_INBOX_REACTION.md`

## 设计核对

| 核对项 | 结果 | 证据 / 说明 |
|---|---|---|
| 动态焦点适配器只上报对象指针（module/objectType/objectId/mode），不采正文/输入值 | **通过** | `usePetFocus.ts:1-12` 定义 `AttentionFocus` 仅四字段；`AttentionObserver.ts:5-10,114-122` payload 只含焦点指针/dwellMs/recent/activityState；`PetLayer.vue:367-369` 文件用路径；`AiChat.vue:114-115` 用会话 id；`AiJobsView.vue:43-44` 用数字 id；未发现读取输入框 DOM 文本/正文的代码。 |
| `usePetFocus` 注册 sink 时补发初始焦点 | **通过（注意时序）** | `usePetFocus.ts:14-18` 在 `fn && current` 时回放 `current` 副本；`PetLayer.vue:2399-2400` 先注册 sink 再 `attentionObserver.start()`；`AttentionObserver.updateFocus` 对相同对象去重（`:77-80`），2s debounce 到期时 `started` 已为 true，不会丢首屏焦点。 |
| `clearPetFocusIfModule` 模块级清理 | **通过（实现本身）/ 阻断在调用时机（B-01）** | `usePetFocus.ts:32-34` 仅当 `current.module === module` 才清空，避免不同模块互相误清；但 `TodoView.vue:53`、`RunView.vue:21`、`AiJobsView.vue:46` 均挂在 `onUnmounted`，而页面位于 `DefaultLayout.vue:281-288` 的 `<KeepAlive>` 内，切页只触发 `deactivated` 不触发 `unmounted`，清理不会执行。 |
| PetLayer 文件适配在离开 `/file` 路由时清理；`activeTabPath` 来源可靠 | **部分通过** | `PetLayer.vue:361-370`：`route.path` 不以 `/file` 开头时仅当当前焦点是 `file` 模块才清理，避免误清；`activeTabPath` 为 `indexStore.ts:11` 的响应式 ref，由 `useTabs.ts:9-11` / `TabBar.vue` / `FileContextMenu.vue` 的 `storeSetActiveTab` 更新，代表当前活动编辑器 tab 路径，来源基本可靠。局限：文件路径超过 200 或含控制字符时 `setPetFocus` 静默拒绝（`usePetFocus.ts:10,20-21`），会保留旧焦点；`route.path.startsWith('/file')` 为前缀匹配（当前路由表仅 `/file`，暂无冲突）。 |
| AiChat 面板常驻布局下只在面板打开时上报、关闭时清空 | **通过（附非阻断 N-02）** | `AiChat.vue:112-117`：`panelOpen` 为 false 时 `clearPetFocusIfModule('ai-chat')`，打开时按 `dbSessionId > 0` 上报 `ai-session` 否则 `none`；`AiChat` 挂载于 `DefaultLayout.vue:351`（不在 KeepAlive 内），`onUnmounted` 可执行。关闭时清空会把底下视图（文件/任务等）的焦点一并清成 null，不会恢复原模块焦点（N-02）。 |
| AiJobsView `aiJobsPreviewId` 是否可能为 0/字符串 | **类型安全通过 / 取数源阻断（B-02）** | `useAiJobsUi.ts:8` 定义为 `ref<number \| null>(null)`；`AiJobsView.vue:42` 用 `Number(id)` + `Number.isFinite(n) && n > 0` 处理了 0/字符串/NaN，不会把 0 上报为 job id。**但** watch 的数据源是列表预览 id 而非详情 `selected`（`AiJobsView.vue:127-134` 来自 `route.query.id`）：直接打开 `/jobs?id=42` 且 `aiJobsPreviewId` 为 null 时上报 `jobs/none`；详情页经侧栏切换任务（`AiJobsSidebar.vue:66-74` 详情模式只 `router.push({query:{id}})`，不改预览 id）时继续上报旧预览 id。 |
| Todo/Run/JOBS 卸载清理是否可能误清其它视图焦点 | **模块互清风险通过 / 清理失效与串台为阻断（B-01）** | `clearPetFocusIfModule` 保证不误清其它模块；但 KeepAlive 下 `onUnmounted` 不执行，且 `TodoView.vue:48-52` 的 `route.query.task` watcher 在 TodoView 失活后仍响应全局路由变化，例如 `/todo?task=5 -> /inbox` 时 `task` 变为 undefined，会 `setPetFocus({module:'todo',objectType:'none'})`；`/jobs?id=5 -> /inbox` 时 `AiJobsView` 无路由 watcher、卸载清理不执行，焦点保持 `jobs/5`。两者都会把陈旧模块/对象指针上报后端。 |
| 后端新增测试是否访问真实 LLM（须用 stub） | **通过** | `pet_attention_test.go:130-135` 使用本地 `httptest.NewServer` 返回固定 SSE 文本；第 1 段 `prepareAIChat` 只组装 payload，`BaseURL: http://example.invalid/v1` 未被实际请求（`srv.rag` 为空），未访问真实 LLM。 |
| `TestPetChatModePayloadAndPetMindStub` 是否确实覆盖 `pet` 模式工具表过滤与 PetMind 授权/解析 | **部分/过度声明（B-03）** | 断言了 `prep.petMode/toolsOn` 与 payload 含 `read_file`、不含 `write_file/create_task`；但未断言工具表等于 `petTools()`、未覆盖 `web_search=false` 过滤；注释声称“注入工作记忆”但未预置工作记忆也未断言 system 消息；stub 只返回最终 JSON 内容，没有工具调用轮次，未验证 PetMind 的 `petGrant` 拒绝/只读工具执行，仅验证了 `parsePetReaction` 路径能得出 `suggest`。 |
| `TestPetAttentionHTTP` 是否覆盖 401/200/400/关闭配置与 `/api/pet/reactions` | **部分通过 / 关闭配置为虚假证明（B-03）** | 覆盖：合法 payload 200、未带 token 401、未知字段 400、GET `/api/pet/reactions` 200 且 body 含 `"reactions":[]`、有效请求后工作记忆含 `docs/a.md`。未覆盖：`/api/pet/reactions` 未登录 401、非空取出后清空/跨组织。**关闭配置**（`:103-107`）：仅断言 POST 200，且重发的 payload 与首次完全相同，即使服务端未检查 `enabled` 也会通过；`:107` 的 GET 结果被丢弃未断言，无法证明“200 忽略、不写工作记忆”。 |

## 测试证据 / 命令记录

| # | 命令 | 实测结果 |
|---|---|---|
| 1 | `cd /data/workspace/workbench/frontend && set -o pipefail; npm run build 2>&1 \| tail -15` | **通过**：`check-ui-tokens` + `vue-tsc --noEmit` + `vite build`，输出 `✓ built in 14.54s`，`NPM_BUILD_EXIT=0`。仅重写被忽略的 `frontend/dist`（`.gitignore:39` `*/dist/`），`git status --short` 无新增改动。 |
| 2 | `cd /data/workspace/workbench && CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/server -run 'TestPet\|TestToolGrantAllowedTools' -count=1 -v` | **通过**：`PASS`，`ok github.com/yiiewang/workbench/internal/server 6.989s`，退出码 0。其中 `TestPetAttentionHTTP`、`TestPetChatModePayloadAndPetMindStub`、`TestPetToolsAndGrant`、`TestToolGrantAllowedToolsAndZeroGrant` 均 PASS。 |
| 3 | `cd /data/workspace/workbench && CGO_ENABLED=1 go build -tags sqlite_fts5 ./...` | **通过**：无输出，退出码 0。 |
| 4 | `cd /data/workspace/workbench && git status --short` | 仅 7 个已修改文件（与任务列出的 6 项改动对应，第 5 项含 `RunView.vue` 与 `TodoView.vue` 两个文件），无未跟踪/范围外文件。 |

> 说明：以上为只读复跑中实际执行的命令与如实记录。未运行的项：全仓 Go 测试（仅运行指定 `-run` 过滤）、前端集成/浏览器手工验证（遵循不新增/运行前端集成测试的约束，本轮仅静态核对代码路径）、真实 LLM 调用（测试使用本地 stub）。`npm run build` 的构建产物 `frontend/dist` 属既有 gitignore 范围，未影响跟踪文件。

## 范围核对

- `git status --short` 结果（7 行）：

```
 M frontend/src/components/ai/AiChat.vue
 M frontend/src/components/pet/PetLayer.vue
 M frontend/src/composables/usePetFocus.ts
 M frontend/src/views/AiJobsView.vue
 M frontend/src/views/RunView.vue
 M frontend/src/views/TodoView.vue
 M internal/server/pet_attention_test.go
```

- 与任务描述逐项对应：项 1 `usePetFocus.ts`、项 2 `PetLayer.vue`、项 3 `AiChat.vue`、项 4 `AiJobsView.vue`、项 5 `RunView.vue` + `TodoView.vue`、项 6 `pet_attention_test.go`。任务文字称“6 个文件”是按 6 条改动项计，实际对应 7 个文件，**全部在授权范围内**。
- 未发现任务范围外文件被修改；未发现新增未跟踪源码/配置/文档文件。`frontend/dist` 为构建重新生成的忽略目录产物，未纳入版本控制。

## 发现清单

### B-01 — BLOCKING：KeepAlive 下焦点清理失效，失活视图 watcher 回写全局焦点，造成焦点串台/陈旧对象指针

- **证据**：
  - `frontend/src/layouts/DefaultLayout.vue:281-288`：主页面路由视图被 `<KeepAlive>` 包裹（`<KeepAlive><KeepAlivePageBoundary .../></KeepAlive>`），正常切页走 `deactivated/activated`，只有真正卸载才触发 `beforeUnmount/unmounted`（与仓内 `frontend/src/pet2d/docs/STAGE7_RUNTIME_REPORT.md:121-122` 及 `KeepAlivePageBoundary.ts:66-75` 语义一致，该边界本身只转接生命周期，不停止页面内 watcher）。
  - `frontend/src/views/TodoView.vue:48-53`：`watch(() => route.query.task, ...)` 在失活后仍活跃；离开 `/todo?task=5` 到 `/inbox` 或 `/file` 时 `route.query.task` 变为 undefined，回调执行 `setPetFocus({ module: 'todo', objectType: 'none', objectId: '', mode: 'view' })`，覆盖当前页焦点；`onUnmounted`（`:53`）在切页时不会执行。
  - `frontend/src/views/AiJobsView.vue:41-46`：仅 watch `aiJobsPreviewId` 且卸载清理挂 `onUnmounted`；从 `/jobs?id=5` 切到 `/inbox`、`/runs` 等未适配页面时既不触发该 watch 也不执行 `onUnmounted`，`usePetFocus.getPetFocus()` 仍保持 `{module:'jobs', objectType:'job', objectId:'5'}`。
  - `frontend/src/components/pet/PetLayer.vue:361-365`：离开 `/file` 时只清理 `file` 模块，若当前焦点被陈旧 `jobs`/`todo` 占用则不会兜底；`AttentionObserver.ts:114-121` 优先使用 observer 内部 `current`（由陈旧焦点写入），只有在完全无焦点时才按路由回退。
- **影响**：
  1. 切到未适配套页面（`/inbox`、`/home`、`/runs` 列表等）时，后端工作记忆/气泡上下文仍显示旧任务/旧模块；对 `todo/none` 甚至会把当前页面显示成 `todo`（`pet_attention.go:142-146` 对 `objectType:none` 输出“当前页面：{Module}”）。
  2. 失活组件的全局 route watcher 可在新视图写入焦点之后覆盖它（PetLayer/视图 watcher 按创建顺序调度，TodoView 通常晚于 PetLayer），导致本应上报 `file/<path>` 时实际上报 `todo/none`。
  3. 与 `usePetFocus` 注释声称的“避免其它视图卸载时误清当前焦点”目标部分相反：`clearPetFocusIfModule` 防误清，但清理从未发生，旧模块残留。
- **建议**：
  - 路由视图适配器改用 `onActivated` 重新上报当前视图焦点、`onDeactivated` 调用 `clearPetFocusIfModule`（并对 KeepAlive 边界复用该生命周期）；
  - 所有依赖 `useRoute()` 的 watcher 增加活跃路由守卫（如 `if (route.path !== '/todo') return`）或仅在 `onActivated` 状态注册/注销；
  - 对未适配页面（`/inbox`、`/home`、`/runs` 列表等）在路由切换时由 `PetLayer` 或统一路由适配器清除非当前模块的陈旧焦点，必要时记录当前视图归属；
  - 补充手工验证清单：`/todo?task=5 -> /inbox`、`/jobs?id=5 -> /inbox`、`/todo?task=5 -> /file`（含活动文件 tab）逐项检查 `getPetFocus()` 与上报 payload。

### B-02 — BLOCKING：AiJobsView 焦点取自列表预览 id 而非详情当前任务 id，详情页上报错误/缺失 job 指针

- **证据**：
  - `frontend/src/views/AiJobsView.vue:41-45`：`watch(aiJobsPreviewId, ...)` 只看 `aiJobsPreviewId`；`frontend/src/composables/useAiJobsUi.ts:8` 该状态是列表页/侧栏共用预览选中（初值 `null`）。
  - `frontend/src/views/AiJobsView.vue:127-134`：详情页当前任务由 `selected`（`route.query.id`）与 `selectedJob` 计算；适配器未引用 `selected`/`selectedJob`。
  - `frontend/src/components/sidebar/AiJobsSidebar.vue:66-74`：非列表模式（详情页）点击任务仅 `router.push({ query: { id } })`，不更新 `aiJobsPreviewId`；因此 `/jobs?id=3` 详情中切到任务 5 后，焦点仍是 `job/3`。
  - 直接深链 `/jobs?id=42` 时 `aiJobsPreviewId` 为 `null`（或上次遗留的其他值），立即 watch 会写入 `jobs/none`（或旧 job id），不是 `job/42`。
- **影响**：详情编辑/查看 AI 任务时，后端工作记忆与 PetMind 上下文得到错误的任务 id（或没有任务指针）；这是本轮明确要补齐的 `AiJobsView（job + job id）` 适配目标的核心路径（`?id=` 详情），属于具体正确性缺陷。
- **建议**：
  - 以 `selected` 为权威源，`watch([selected, aiJobsPreviewId])`：当 `typeof selected === 'number'` 上报 `objectType:'job', objectId:String(selected)`；`selected === 'new'` 上报 `jobs/none`（或 `other` 设计允许的 none）；仅列表模式（`selected === null`）时用 `aiJobsPreviewId`；仅在 `route.path === '/jobs'` 且当前视图激活时写入；
  - 补充手工检查 `/jobs?id=42` 深链、详情页侧栏切换任务、列表预览切换任务三种路径。

### B-03 — BLOCKING：新增后端测试“测试目的超出断言”，多项声明未被实际验证（虚假证明）

- **证据**：
  1. `internal/server/pet_attention_test.go:103-107`：注释“关闭 attention 配置：200 忽略”，实现只执行 `POST` 并断言 `Status(http.StatusOK)`，随后 `:107` 的 `GET /api/pet/reactions` 结果被直接丢弃未断言；且 `:106` 重发与 `:93` 完全相同的 `payload`，即使 `petAttentionEnabled()` 被移除、服务端仍写入工作记忆，测试也会通过，无法证明“忽略不存储”（设计 §3.3/TC-14 明确要求关闭时 200 忽略、不更新工作记忆）。`TestPetAttentionHTTP` 也未断言关闭前/后工作记忆或另一不同对象的焦点未被写入。
  2. `internal/server/pet_attention_test.go:113`：注释“pet 模式工具表只含 petTools，且注入工作记忆”，但测试未预置任何工作记忆（`updateWorking` 未调用），也未检查 `payload["messages"]`/`prep.msgs` 是否包含 `petWorkingMemoryPrompt` 块；“注入工作记忆”完全没有断言覆盖。
  3. `internal/server/pet_attention_test.go:129-140`：注释“PetMind 用 stub 网关完整跑通 aiChatAgentWith + petGrant：只读工具、输出 JSON 解析”，但 stub（`:130-135`）忽略请求体并直接返回最终 `suggest` 文本，没有 `tool_calls` 轮次；`runPetMind` 虽传入 petGrant，但 `authorizeTool` 的 Deny/Allow 路径从未执行，stub 也未捕获/断言上行请求里的 `tools` 仅为 `petTools()`；实际只验证了 `aiChatAgentWith` 正常返回 + `parsePetReaction` 解析得到 `suggest`，未验证“只读工具/grant 拒绝”。
  4. 工具表过滤仅断言 payload 含 `"read_file"`、不含 `"write_file"`/`"create_task"`（`:124-127`），未断言集合等于 `petTools()`、未覆盖其他 Profile 外工具（`remember`/`update_memory`/`forget`/`run_pipeline`/`run_job`/`run_code`）与 `web_search=false` 过滤，也未回归 `pet=false` 普通对话工具表。
- **影响**：本报告要求“测试目的超出断言、虚假证据为阻断”；以上注释/测试名让读者误以为已证明关闭配置忽略、工作记忆注入与 PetMind petGrant 只读限制，实际若相关实现回归，新增测试不会失败，降低验收证据可信度。
- **建议**：
  - `TestPetAttentionHTTP`：关闭配置前写入一个可区分焦点（如 `objectId:"docs/before-off.md"`），关闭后提交不同 payload（如 `docs/after-off.md`）并断言仍返回 200 且工作记忆仍为关闭前内容/不含 `docs/after-off.md`；并断言关闭配置不触发评估/不产生新反应；对 `/api/pet/reactions` 增加未登录 401 与非空取出即清空断言，或删除无意义的 `:107` 调用；
  - `TestPetChatModePayloadAndPetMindStub`：预置工作记忆（`updateWorking` + `petNowFunc`）后断言 `prepareAIChat` 结果/`payload["messages"]` 含工作记忆块与 `pet_attention` 关键字段；对 `petMode` 断言 `toolNamesOf(payload tools) == toolNamesOf(srv.petTools())` 并覆盖 `web_search=false`；增加 `Pet:false` 对照；
  - PetMind stub：第一轮返回一个对 Profile 外工具（如 `create_task` 或 `write_file`）的 `tool_calls`，断言第二轮请求中工具结果为 `tool "..." is not allowed in current profile`、未执行/未生成审批，再返回最终 JSON；或在 stub 中捕获请求体断言 `tools` 仅含 `petTools()`；否则将测试改名为仅验证解析并修正注释，但本轮要求该路径真实覆盖，建议补齐断言。

### N-01 — NON-BLOCKING：新增测试覆盖范围仍偏窄，部分 HTTP/工具断言不完整

- **证据**：
  - `internal/server/pet_attention_test.go:124-127` 工具表仅 3 个名称断言，未断言与 `petTools()` 完全一致；
  - `TestPetAttentionHTTP` 未测试 `GET /api/pet/reactions` 未登录 401、非空反应取出后二次为空、组织隔离；
  - 未覆盖 `POST /api/pet/attention` 的 429 限流 HTTP 路径（限流目前仅有单元级 `TestPetAttentionRateLimit`）。
- **影响**：已有基础测试（`TestPetToolsAndGrant`、`TestToolGrantAllowedToolsAndZeroGrant`）覆盖部分工具/授权语义，但新增 HTTP 级证据不足以支撑完整验收口径；非阻断，可在 B-03 修复时一并补强。
- **建议**：补充上述断言，保持真实断言与测试目的匹配。

### N-02 — NON-BLOCKING：AiChat 关闭时清空焦点但不恢复底层视图焦点，且文件适配与面板打开无优先级

- **证据**：`AiChat.vue:112-117` 面板关闭 `clearPetFocusIfModule('ai-chat')` 将 `current` 置 null；`PetLayer.vue:361-370` 在 `/file` 页面且 AI 面板打开时若 `activeTabPath` 变化，会直接 `setPetFocus({module:'file'})` 覆盖 `ai-chat`，面板仍开启但后续上报变为文件模块；`AttentionObserver.ts:114-121` 无焦点时仅按路由回退到 `objectType:none`，不会恢复原文件/任务对象指针。
- **影响**：在 `/file` 打开再关闭 AI 面板后，文件对象指针丢失直到下一次 `activeTabPath`/路由变化；打开面板期间切换文件会把当前焦点从 `ai-chat` 改为 `file`，与“面板打开时上报 AI 会话”的设计描述存在轻微歧义。无隐私泄漏，属焦点语义/体验缺口。
- **建议**：明确焦点优先级（例如面板打开时 `ai-chat` 优先，或视图焦点栈），关闭面板时重新触发当前视图适配器或由路由适配器恢复模块/对象；在手工验收中记录预期行为。

### N-03 — NON-BLOCKING：`usePetFocus` 与后端 objectId 校验口径不完全一致，非法输入静默保留旧焦点

- **证据**：`usePetFocus.ts:10` 使用 JS `.length > 200`（UTF-16 code units）与空字符串判断，`usePetFocus.ts:20-21` 校验失败直接 `return` 不清理旧焦点；后端 `pet_attention.go:172-185` 使用 `utf8.RuneCountInString > 200` 且 `strings.TrimSpace(id) != ""`；`AttentionObserver.ts:31-37` 又额外要求 `trim().length > 0`。例如超长路径/纯空白对象会被前端丢弃并保留上一个焦点，而 emoji 等非 BMP 字符在 100~200 个 rune 时被前端误拒。
- **影响**：极端文件路径或输入下，焦点不会更新为当前对象而可能继续上报旧对象；属边界一致性风险，非阻断。
- **建议**：统一按 rune 计数（`Array.from(id).length`）并 trim/拒绝空白；校验失败时考虑显式清空或至少避免残留误导；前后端规则在测试/文档中写一致。

### N-04 — NON-BLOCKING：身份/组织切换未重置宠物焦点与 AiJobs 预览 id，SPA 内切账号/组织可能短时残留旧指针

- **证据**：`frontend/src/stores/identityReset.ts:22-32` 清理了文件 tab、`activeTabPath`、todo 缓存等，但未清理 `usePetFocus` 的模块级 `current` 与 `useAiJobsUi.ts:8` 的 `aiJobsPreviewId`；`usePetFocus.ts:3-4` 为模块单例。切组织/换账号不刷新页面时（登录身份为 SPA 内切换），在适配器重新写入前可能保留上一个身份的文件路径/任务 id/job id 并作为下一次上报指针。
- **影响**：范围有限（仅指针且需触发上报），但涉及跨身份上下文隔离，建议清理；非阻断。
- **建议**：`identityReset.ts` 增加清空 pet focus（导出 reset 函数）与 `aiJobsPreviewId`；`PetLayer` 监听身份重置清空 observer 本地 `recent/current`。

## 结论与验收建议

### 整体结论

**FAIL**（`BLOCKING`：B-01、B-02、B-03；`NON-BLOCKING`：N-01 ~ N-04）。

- **通过项**：动态焦点适配器的数据结构与隐私边界符合设计（仅指针，无正文/输入值）；`registerPetFocusSink` 初始焦点补发实现合理；`clearPetFocusIfModule` 模块守卫本身避免误清；AiChat 面板仅在打开时上报、关闭清空；`aiJobsPreviewId` 0/字符串防御正确；新增测试未访问真实 LLM；构建与定向 Go 测试、全量 `go build` 均通过；改动文件均在授权范围。
- **阻断原因**：
  1. **B-01**：KeepAlive 生命周期与 `onUnmounted` 不匹配，加上失活组件全局 route watcher 持续写焦点，已可确定产生焦点串台/陈旧对象指针（`/todo?task=5 -> /inbox`、`/jobs?id=5 -> /inbox` 等）；
  2. **B-02**：AiJobsView 只监听列表预览 id，详情页（`?id=` 核心入口）上报错误任务 id 或缺失任务指针；
  3. **B-03**：新增测试存在“目的超出断言/虚假证明”（关闭配置忽略、工作记忆注入、PetMind petGrant/只读工具均未被实际断言）。

### 是否可进入用户验收

**不建议在当前状态下进入用户验收**；建议按以下顺序处理：

1. Implementer 修复 B-01（路由视图改用 `onActivated/onDeactivated` 或路由守卫，清理陈旧焦点并在激活时重新断言当前对象）与 B-02（以 `selected`/`route.query.id` 为 AiJobs 详情权威源，区分列表预览与详情并覆盖深链/切换场景）；
2. Implementer 修正 B-03：使每个测试的注释/测试名与实际断言一致，真实覆盖关闭配置忽略不写工作记忆、工作记忆 prompt 注入、pet 模式工具集等于 `petTools()`（含 `web_search=false`）以及 PetMind stub 的 Profile 外工具 Deny/不执行/无审批；
3. 完成上述修复后重新做独立实施审查（可附带 N-01 ~ N-04 的改进；用户如需在修复前验收，应在验收记录逐项明确接受或拒绝并安排后续补齐）；
4. 复跑验证命令并补充真实浏览器手工验证（`/todo?task=5 -> /file|/inbox|/jobs`、`/jobs?id=N`、AI 面板开关、`/admin` 等敏感页不上报）。

> 本报告仅创建上述唯一文件 `IMPLEMENTATION_REVIEW_PET_FOCUS_ADAPTERS.md`；未修改任何源码、测试、配置、文档或既有报告，未执行 commit/push/deploy。上述结论仅代表独立 Reviewer 审查意见，不代表用户验收。
