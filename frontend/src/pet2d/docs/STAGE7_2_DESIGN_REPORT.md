# Living Pet 阶段 7.2 设计调查报告：事件桥接与活动状态

> 日期：2026-12-16（评审修订版）  
> 状态：仅技术调查、架构设计与实施规划，**未修改任何业务代码**；未实现用户活动感知、业务事件桥接或功能开关代码；未修改 `PetLayer.vue` / `Pet2D.vue` 核心行为；未修改 Go / SQLite / AI API；未引入依赖或 3D；未提交 Git / 推送 / 部署。  
> 基线：阶段 7.1 已正式通过；V2.1 架构基线为 `docs/LIVING_PET_ARCHITECTURE_V2.md`；本报告路径为 `frontend/src/pet2d/docs/STAGE7_2_DESIGN_REPORT.md`。  
> 修订说明：本版按 Stage 7.2 设计评审意见完成修订——明确 `inactive/active/idle` 三态定义、转换条件与页面隐藏恢复规则；首批业务事件白名单仅保留 `job.run`，`task.create/update/skip/delete` 全部暂缓；列明全部新增事件字段白名单及禁止内容；锁定 7.1 事件兼容、colon 命名与扁平载荷；锁定独立功能开关存储键 `wb-pet-feature-flags`（version 1，`activity`/`businessEvents` 默认 `false`）；补齐 Runtime 销毁、路由切换、页面隐藏、开关关闭、重复初始化时的监听器/定时器/订阅清理矩阵；仅桥接两个无 detail 的安全 CustomEvent；补充业务事件关联 ID、耗时与错误分类约束；按评审要求补充测试覆盖矩阵。**最后修订**：统一时间口径——`timestamp` 使用 Unix 毫秒墙钟，`idleMs`/`durationMs` 仅使用单调时钟；`user:returned.idleMs` 明确为“最后一次有效用户活动 → 恢复时刻”的总空闲时长，禁止用隐藏时长 `awayMs` 或 `now - idleSince` 代替；页面隐藏期间保留最后有效活动时间基准；补充 4 个页面隐藏边界测试场景。  
> 说明：本文中“建议/规划/拟新增”的文件与接口均为设计草案，尚未创建或修改。

---

## 0. 结论摘要

1. **用户活动与空闲**：建议新增独立 `ActivityObserver`（Runtime 级单实例，非组件级），只使用少量 passive 全局事件更新时间戳，不读取键值/输入框/坐标/目标内容；不监听 `pointermove`/`mousemove`/`keyup`/`keypress`，不轮询；用**单个一次性空闲计时器**实现 `inactive / active / idle` 三态状态机（三态定义、转换条件、页面隐藏与恢复规则见 §4），新增 `user:activity`、`user:idle`、`user:returned` 三个事件。
2. **业务事件桥接**：现有统一入口是 `frontend/src/lib/common.ts` 的 `authFetch` + `apiCall`；**第一批业务事件白名单仅保留 `job.run`（`POST /api/jobs/:id/run`）**，`task.create/update/skip/delete` 全部暂缓（不在类型、白名单、API 包装或测试中启用）；建议只在 `apiCall` 接入中性白名单桥，**不 monkeypatch `window.fetch`/XHR、不全量监听网络、不读取请求/响应正文**；仅输出白名单动作元数据，新增 `business:action-started/succeeded/failed` 三个事件。现有 `window.CustomEvent` 中**仅确认桥接两个无 detail 的安全信号** `workbench:ai-open`、`aijobs:changed` 为 `business:ui-signal`，其余含聊天/输入/会话/任务 ID 的事件永久排除且**永远不注册监听器**。
3. **功能开关**：独立类型化 `PetFeatureFlags`，存储键固定为 **`wb-pet-feature-flags`**，**版本 `1`**，`activity` 与 `businessEvents` 默认均为 `false`（不改现有 `wb-pet-settings` 字段语义/回归断言）；后续能力按阶段评审追加 key；Runtime 按“运行中 + 开关开启 + 路由资格满足”懒挂载模块，关闭某项只清理该模块自身监听器/定时器/订阅，不影响核心桌宠、Runtime 生命周期或其他独立功能；本阶段不新增复杂设置页面、不接入任何真实 AI 新能力。
4. **EventBus 扩展**：**保留 7.1 已稳定 7 个事件的名称/载荷完全兼容**（不引入全局信封破坏 7.1 测试）；新增 8 个类型事件，**继续采用 colon 命名与扁平载荷**，所有新增事件字段精确白名单见 §3.1/§3.4，绝对禁止请求正文、响应正文、原始错误、凭据、文件路径、用户输入及敏感业务数据。
5. **生命周期与清理**：明确 Runtime 销毁、路由切换、页面隐藏、功能开关关闭、Runtime 暂停/恢复、重复初始化/重复挂载时的监听器（AbortController）、定时器（单 idle timer）、EventBus 订阅、CustomEvent 监听、业务 observer 与等待表清理规则及幂等防护（§7）。
6. **业务事件关联/耗时/错误分类**：`requestId` 仅进程内单调生成并只用于 `started → succeeded/failed` 关联；`timestamp` 统一 Unix 毫秒墙钟；`idleMs`/`durationMs` 仅使用单调时钟差值取整非负毫秒；`user:returned.idleMs` 为最后一次有效用户活动到恢复时刻的总空闲时长（非隐藏时长）；错误仅按状态码/数值码/错误类型名归类为固定枚举，不读取或传递原始错误文本（§3.2、§4、§5.5）。
7. **合规边界**：遵循 V2.1 ADR-02（无敏感内容）、ADR-06（渐进 opt-in/永久排除）、ADR-09（新增能力默认关闭、独立开关）、ADR-10（V1 仅 PC 已登录桌面页，`/login`、`/s/`、`/m` 不运行感知）。本设计不涉及 UI DOM 几何、元素感知、物理交互、情绪/聊天/建议/恶作剧/邮件/Action Gateway/长期记忆。

---

## 1. 当前代码调查结果及真实事件来源

### 1.1 阶段 7.1 现有基础设施实况

| 文件 | 已实现能力 | 对 7.2 的约束 |
|---|---|---|
| `frontend/src/platform/events/types.ts` | 定义 `PET_EVENT_TYPES`、`PetEventPayloadMap`、`PetEventType`、`PetEventHandler` 等；当前 7 个事件：`runtime:started/paused/resumed/destroyed`、`route:changed`、`page:activated/deactivated` | 7.2 新事件必须扩展此类型并保持 7.1 事件名/载荷兼容；现有载荷是扁平对象，无统一 `id/source/privacy` 信封 |
| `frontend/src/platform/events/bus.ts` | `PetEventBus`：`on/off/emit/clear/listenerCount`；Set 去重；监听器异常隔离；`PAYLOAD_KEYS` 精确白名单校验（禁止额外字段/敏感扩展）；无全局监听/无持久化/无依赖 | 新事件需同步加入 `PAYLOAD_KEYS` 和运行时校验函数，否则会被现有守卫拒绝；必须继续禁止额外字段、限制类型/长度 |
| `frontend/src/platform/events/index.ts` | 统一导出 events | 7.2 可在平台层新增业务事件桥模块，业务模块只依赖平台层 |
| `frontend/src/living-pet/runtime/PetRuntime.ts` | 状态 `created/running/paused/destroyed`；`start/pause/resume/destroy` 幂等；单活跃实例守卫；`routeObserver.start/stop`；通过窄 `getAdapter` 转接 pause/resume；`destroy()` 停止观察器、发 `runtime:destroyed`、`events.clear()` | 7.2 模块需接入 Runtime 生命周期：pause 暂停活跃模块，resume 按开关恢复，destroy 彻底清理并清空事件监听；不得新增第二个调度器/状态机 |
| `frontend/src/living-pet/runtime/PetRuntimeHost.ts` | App 级单例：`ensurePetRuntimeHost(router)` 创建 `PetEventBus` + `RouteObserver` + `PetRuntime`；`destroyPetRuntimeHost` 释放并销毁 | 7.2 的 FeatureFlags/ActivityObserver/BusinessBridge 应由该 Host 统一创建/协调，避免组件各自初始化 |
| `frontend/src/living-pet/awareness/RouteObserver.ts` | 使用 `router.afterEach`；`start/stop` 幂等；`sanitizeRouteDescriptor` 只输出路由名称与匹配模板（如 `/file`、`/runs/:id`、`/s/:token`、`/__unmatched__`），不读 query/params/actual path/DOM；相同安全模板不重复发 `route:changed`；提供 `getCurrentRoute()`/`isStarted()`/页面通知方法 | 7.2 活动观察器可直接订阅已有 `route:changed`/`page:*` 事件并读取安全路由模板做 V1 路由资格判断；不应再加第二个 `router.afterEach`（除非有明确评审） |
| `frontend/src/living-pet/awareness/KeepAlivePageBoundary.ts` | DefaultLayout `.main` KeepAlive 内透明边界组件；`onMounted/onActivated/onDeactivated/onBeforeUnmount` 去重发页面事件；不增加 DOM 包裹节点；WeakMap 缓存 key | 7.2 页面激活/停用沿用现有事件，不修改页面组件或 KeepAlive 逻辑 |
| `frontend/src/living-pet/adapter/types.ts` + `PetLayerAdapter.ts` + `registry.ts` | 窄 Adapter：`id/getSnapshot():{adapterVersion,mounted,hostVisible,enabled,pageVisible}`、`pause/resume/dispose`；单实例注册表；PetLayer `onMounted` 注册、`onUnmounted` 释放；Pause/Resume 转接既有 `aiController.suspend/resume` | 7.2 活动观察可读取 Adapter 快照 `hostVisible/pageVisible` 作为资格参考；**不要**借此暴露 PetLayer ref/坐标/交互明细；不要改 PetLayer 核心行为 |
| `frontend/src/App.vue` | 根 setup 创建唯一 RuntimeHost、`provide(ROUTE_OBSERVER_INJECTION_KEY)`、`runtime.start()`；onUnmounted 删除 DEV `__petRuntime` 并销毁 Host；DEV 探针仅开发环境存在，生产已裁剪 | 7.2 初始化/销毁入口应继续走 App 根/RuntimeHost，不在页面组件里加宠物监听 |
| `docs/LIVING_PET_ARCHITECTURE_V2.md` §6.4/§7/§13/§18 | 硬规则：只有 `PetLayer.scheduleNext()` 调度行为；状态源唯一；意图执行唯一；监听/定时器集中登记并在 dispose 注销；V2.1 ADR-02/06/09/10 约束 | 7.2 只提供事件与活动状态输入，不触发动作、不写 PetLayer 状态、不改变 AI/物理/交互 |

7.1 报告确认最近已通过的测试基线：核心 50/50、UI 14/14；Mock 纯逻辑 55/55、Mock UI 31/31、真实 Provider 33/33、真实 Provider UI 7/7、原有 65 项 65/65；UI Token、`vue-tsc`、`pnpm build`、生产 dist 隔离通过（见 `frontend/src/pet2d/docs/STAGE7_RUNTIME_REPORT.md`）。

### 1.2 路由、页面与可见性真实来源

- **路由切换**：`frontend/src/router/index.ts` 使用 `createRouter` + `createWebHistory`；`RouteObserver` 通过 `router.afterEach` 发 `route:changed`（`RouteObserver.ts:89-118`）。路由 `meta.public` / `meta.hideSidebar` 等只用于导航/布局，不应直接塞进新事件。
- **V1 路由范围**：`DefaultLayout.vue` 仅用于 PC 已登录桌面页；`/login` 无布局、`/s/:token` 为公共分享路由、`/m` 为移动端路由（当前桌面端会被守卫重定向）；`PetLayer.vue` 以 `route.path` 推导 `hostVisible`，排除 `/login`、`/s/`、`/m`，且要求 `loggedIn && settings.enabled`（详见 `PetLayer.vue:120-150` 附近、`hostVisible` 计算，及 `docs/LIVING_PET_ARCHITECTURE_V2.md:634` ADR-10）。
- **页面激活/停用**：`DefaultLayout.vue:277-283` 的 `RouterView` + `KeepAlive` 由 `KeepAlivePageBoundary` 包装；页面切换发 `page:activated/deactivated`；`DefaultLayout` 卸载（如进入 `/login` 或无布局路由）会触发边界 `onBeforeUnmount` 发页停用。阶段 7.1 真实 App 测试已验证 `/file → /todo → /file` 与 `/login` 布局卸载/恢复序列。
- **可见性**：`document.visibilityState` / `document.hidden` 已被现有模块使用：
  - `Pet2D.vue:756/763/817`：监听 `visibilitychange` 控制动画/文档隐藏状态，并在卸载移除；
  - `PetLayer.vue:1238-1246`、`:1382`、`:1426` 附近：监听 `visibilitychange`，隐藏时清理 AI/行为；onUnmounted 移除；
  - `useInboxCenter.ts:39-48`：30 秒 `setInterval` 轮询 + `visibilitychange` 立即补拉，`start/stop` 清理；
  - `todoSync.ts:243-274`：30 秒 `setInterval` 轮询 `/api/tasks/revision` + `visibilitychange` 立即对账；
  - `PipelineRunView.vue:415/448`、`ModalShell.vue`、`DrawerShell.vue`、`Popover.vue`、`FileContextMenu.vue`、`MarkdownToc.vue` 等有各自局部监听（菜单/弹窗/拖拽/滚动），不是统一活动状态来源。

**调查结论**：当前没有统一的用户活动/空闲状态机；现有可见性监听分散在各功能模块，不能把这些组件级监听直接当作 Living Pet 活动源，也不应在业务组件中新增宠物专用监听。

### 1.3 现有用户交互与活动相关代码

- **PetLayer 交互/全局监听**（`PetLayer.vue`）：
  - 组件内已注册 7 个全局监听：`window.addEventListener('pointerdown', onGlobalPointerDown, true)`、`pointermove`（capture）、`pointerleave`、`keydown`、`resize`、`pagehide`；`document.addEventListener('visibilitychange', onVisibilityChange)`（约 `:1379-1383`）；`onUnmounted` 逐一移除（约 `:1420-1435`）。
  - 交互事件（点击/双击/拖拽/抛掷/唤醒/触摸/菜单等）直接调用 `aiController.notifyInteraction/invalidateContext/suspend/resume/setEnabled`；`PetAIController` 现有配置：`regularIntervalMinMs=180_000`、`minRequestIntervalMs=60_000`、`interactionDebounceMs=3_000`、`requestTimeoutMs=4_000`、`cacheTtlMs=120_000`、`failureBackoffMs=[30s,60s,120s,300s]`（`PetAIController.ts:34-41`）。
  - `PetLayer` 内部 `scheduleNext()` 仍是唯一自主行为调度器；`settings.enabled/roam/muted/aiEnabled` 影响行为/AI；`state/mood/pos` 为 PetLayer 自身状态。
- **`PetInteractionController`**（`frontend/src/pet2d/interaction/PetInteractionController.ts:83-93`）：
  - 仅针对桌宠 DOM 元素的 `pointerenter/leave/down` 监听，以及 `window pointermove/up/cancel/blur`、`document pointerleave`、`scroll/resize` 用于悬停/拖拽/看向指针计算；捕获 pointer cancel、计算坐标只发生在 `PetInteractionController` 内部，服务于现有拖拽/悬停逻辑。
  - **隐私边界**：这些坐标/移动轨迹属于 PetInteractionController 现有功能，7.2 活动观察器不得复用/导出其坐标轨迹，不得把 `clientX/clientY/key/code/target` 写入事件或存储。
- **现有 AI 交互通知**：`PetLayer` 中 `wake/touch/happyJump/onPointerDown/drag-start/onPointerUp/onPointerCancel/onContextMenu` 等直接调用现有 controller；7.2 不改变这一节奏，也不新增动作调度。

### 1.4 业务 API 与真实事件来源

#### 1.4.1 统一请求层现状（`frontend/src/lib/common.ts`）

- `authFetch(url, opts)`（`:65-69`）：
  - 复制并补充 `Authorization`、`X-Org-Id` 请求头（`authHeaders()` `:55-62`），调用原生 `fetch`；
  - **没有事件上报、没有取消/生命周期封装**；
  - 直接调用方包括 `api/files.ts:11`（getFile）、`api/mail.ts:70`（exportMail）、`api/audit.ts:47`（exportAudit）、`api/ai.ts:287`（ai status）、`api/tasks.ts:115/125/136/146`（update/add/skip/delete task）、`lib/sse.ts:24`（SSE 底层）、`pet2d/ai/HttpPetAIProvider.ts:72`（`/api/think`）等。
- `apiCall(url, opts)`（`:132-159`）：
  - 对 `opts.json` 自动 POST + JSON 序列化；调用 `authFetch`；401 除 `/api/login`、`/api/me`、`/api/share` 外执行 `handleUnauthorized()` 并硬跳转 `/login`；解析 JSON 信封 `{code,msg,data}`，非 `resp.ok` 或 `code !== 0` 抛 `Error`（附带 `code/msg/status/data`）；成功返回 `data`。
  - **没有事件上报**；URL 可能携带查询参数（如 `/api/tree?path=...`、`/api/tasks/by-file?path=...`、`/api/mail?...`）；`opts.json`/`body`/响应 `data` 可能包含用户/业务敏感内容；异常 `msg/data` 可能包含业务信息——因此桥接层绝不能读取/透传这些字段。
- **调用分布**（调查统计）：全前端 `apiCall(` / `authFetch(` / `openSSE(` 文本匹配约 79 处，集中在 `frontend/src/api/*.ts`；其中 `apiCall` 是 JSON 业务 API 主要入口，`authFetch` 用于原始下载/导出/任务增量写入/SSE 底层/状态接口，另有少量原始 `fetch`：
  - `frontend/src/stores/auth.ts:123` 直接 `fetch('/api/userinfo')`；
  - `frontend/src/pet2d/core/SpriteLoader.ts:283` 请求素材 manifest（非业务 API）；
  - `PetLayer.vue:1064` / `LabApp.vue:339` 请求 DEV 本地角色索引（非业务 API）；
  - `frontend/src/api/ai.ts:344` `openSSE`（AI 对话流）；`frontend/src/api/pipelines.ts:111` `openSSE`（流水线流）。
- **API 模块清单与端点**（调查自 `frontend/src/api/*.ts`）：

| 模块 | 真实端点类型 | 是否适合 7.2 自动业务事件 |
|---|---|---|
| `api/admin.ts` | `/api/admin/users*`、`/api/admin/roles`、`/api/admin/users/:id/features*` | **永久排除**（管理/敏感业务区域） |
| `api/ai.ts` | `/api/ai/runs/:id`、`/api/ai/sessions*`、`/api/ai/approval`、`/api/ai/status`、`/api/ai/index-status`、`openSSE /api/ai/chat` | **永久排除**（AI 对话/审批/会话，绝不能桥接给桌宠 Runtime） |
| `api/aiJobs.ts` | `/api/users/directory`、`/api/users/contacts`、`/api/jobs`、`/api/jobs/:id`、`/api/jobs/:id/runs`、`/api/jobs/:id/run` | 仅 `POST /api/jobs/:id/run` 作为 `job.run` 候选白名单；列表/联系人/目录/配置读写排除 |
| `api/audit.ts` | `/api/audit`、`/api/audit/export` | **永久排除**（审计数据/导出） |
| `api/auth.ts` | `/api/login`、`/api/userinfo`、`/api/profile/nickname`、`/api/profile/email`、`/api/org/switch`、`/api/org/features` | **永久排除**（认证/身份/邮箱/组织） |
| `api/files.ts` | `/api/tree`、`/api/file`（读/删）、`/api/media/ticket`、`/api/upload`、`/api/mkdir`、`/api/rename`、`/api/move` | **永久排除**（文件路径/内容/媒体票据） |
| `api/inbox.ts` | `/api/inbox*`（列表/已读/回复/归档/重跑） | **永久排除**（收件箱内容与业务消息；文件/聊天/收件箱为 ADR-06 永久敏感区域） |
| `api/mail.ts` | `/api/mail`、`/api/mail/:id`、`/api/mail/export` | **永久排除**（邮件正文/导出） |
| `api/pipelines.ts` | `/api/pipeline/run`、`/api/pipeline/runs*`、`openSSE .../stream` | **永久排除**（提示词/执行结果/流） |
| `api/share.ts` | `/api/share`、`/api/share/:id`、`/api/share/:id/access`（分享读取/密码） | **永久排除**（分享文件/密码/令牌/内容） |
| `api/tasks.ts` | `GET /api/tasks*`、`/api/tasks/revision`、`PATCH/POST/DELETE /api/tasks/:id*`、`/api/org-members` | 7.2 全部排除：`task.create/update/skip/delete` 评审暂缓，不定义 actionKey、不包装、不监听；列表/轮询/详情/成员排除 |
| 其他直接 `authFetch`/SSE | 文件读、邮件导出、审计导出、AI 状态、任务增量写、SSE 流、`/api/me` | 7.2 不自动接入，也不修改任务写入代码 |

#### 1.4.2 现有 `window.CustomEvent` 真实来源（精确清单）

| 事件名 | 产生位置 | `detail` 实际内容 | 现有监听者 | 7.2 处理建议 |
|---|---|---|---|---|
| `workbench:ai-open` | `HomeView.vue:223`、`DefaultLayout.vue:91` | 无 detail | `AiChat.vue:232` 打开 AI 面板 | **允许桥接**为 `business:ui-signal` `signal:'ai-panel-opened'`（不读 detail） |
| `aijobs:changed` | `AiJobsView.vue:257`（`new Event`，无 detail） | 无 detail | `AiJobsSidebar.vue:109/114` 刷新侧栏 | **允许桥接**为 `business:ui-signal` `signal:'ai-jobs-changed'` |
| `workbench:ai-ask` | `TabBar.vue:49-51` | `{ files: [当前文件路径], question: '请总结这份文档的核心内容，按要点列出' }` | `AiChat.vue:230` 外部提问 | **永久排除**：含文件路径与用户/聊天语义，不注册监听、不读取 detail |
| `workbench:ai-prefill` | `useInboxList.ts:112` | `{ text: res.prefill }`（来自收件箱回复预填文本，可能含消息时间/标题/内容） | `AiChat.vue:231` | **永久排除**：含收件箱/聊天预填正文 |
| `workbench:ai-open-session` | `QuickSearchModal.vue:92` | `{ id: 会话 id }` | `AiChat.vue:233` | **永久排除**：会话标识/聊天关联 |
| `aijobs:select` | `AiJobsView.vue:148`、`AiJobsSidebar.vue:72` | `{ id }` | `AiJobsSidebar.vue` 高亮 | **永久排除**：任务标识/选中状态，7.2 宠物不需要 |
| `workbench:ai-*` 其他监听 | `AiChat.vue:230-239` 等 | 既有 AI 面板内部使用 | 现有 AI UI | 不改名、不移除、不转发 detail；7.2 桥只新增独立监听且仅注册上述 2 个安全事件 |

> 结论：现有 ad-hoc 事件没有 type/payload 校验、没有生命周期，不能整体接入桌宠；桥接层只允许显式白名单中的 2 个无 detail 事件，其他事件连 `addEventListener` 都不注册（避免误读 detail/触发额外监听）。

#### 1.4.3 现有轮询与通知机制（性能背景）

- `useInboxCenter.ts`: 全局 `setInterval(sync, 30_000)` + `visibilitychange` 立即 sync，`start/stop` 清 timer 与 listener（`useInboxCenter.ts:29-48`）。
- `todoSync.ts`: 全局 `setInterval(pollRevision, 30_000)` + `visibilitychange` 触发可见时补拉，`stop` 清 timer 与 listener（`todoSync.ts:243-274`）。
- `useToast.ts`: 单次 `setTimeout` 提示自动隐藏（`:17-24`）；`NotificationCenter.vue` 用现有 inbox 轮询数据。
- 目前没有 WebSocket、BroadcastChannel、统一业务事件总线或服务器推送事件流；7.2 **不得增加新的高频轮询**，也不得假设实时后端事件。

### 1.5 现有设置与开关现状

- `PetLayer.vue` 现有设置（`PetLayer.vue:36-132`、`:1270-1325`、`:1500-1585`）：
  - localStorage key：`wb-pet-settings`，字段 `{ enabled, roam, muted, character, aiEnabled }`；
  - 默认值：`enabled: false, roam: true, muted: false, character: DEFAULT_CHARACTER, aiEnabled: false`；
  - 旧设置兼容处理：读取时缺省/非法值回落；`aiEnabled` 默认 false；现有 65/31 测试依赖这些默认值与文案/DOM；
  - `PetLayer` 设置弹窗目前有“启用桌面宠物/角色/允许自由漫游/AI 自主思考/静音”5 行，使用现有 `ModalShell/Switch/Segmented`。
- `usePetUi.ts` 仅提供 `petSettingsOpen` ref + `openPetSettings/closePetSettings`，无其它设置/开关基础设施。
- `stores/auth.ts` 维护 `loggedIn/currentUser/currentOrgId/features`，`features` 是组织级业务功能（如 file/share/todo/admin/task_email），**不是**桌宠行为开关；不能用它替代新能力开关。
- `resetIdentityScopedState()`（`stores/identityReset.ts`）由 `DefaultLayout.vue:150-164` 登出/切组织调用，清理树缓存/tab/todo；当前不清理 `wb-pet-settings` 等桌宠本地设置。
- 结论：**当前不存在 Living Pet 独立功能开关服务**；7.2 需新增最小 FeatureFlags 抽象，但不能修改/破坏 `wb-pet-settings` 现有字段与 65 回归约定。

### 1.6 与 V2.1 ADR 的对齐 / 规划偏差

- 无 ADR 冲突：本设计仅提供感知/活动/开关基础设施，不执行动作、不接 AI、不读 UI 几何/元素；活动与业务事件默认关闭；不修改 PetLayer/Pet2D 核心行为。
- 与规划文档的非 ADR 差异（评审已锁定）：
  1. 文档 §7.3 使用 dot 命名（`route.changed`、`user.activity`、`business.action.*`）和统一信封设想；7.1 已验收实现使用 colon 命名与**扁平载荷 + 精确字段白名单**。为保持 7.1 兼容性，**评审确认**：保留 7.1 现有 7 个事件名称/载荷不变，7.2 新增事件继续 colon 命名、扁平载荷（如 `user:activity`、`business:action-started`），不引入全局信封、不迁移 7.1 事件；隐私等级在静态注册表中登记。
  2. 文档 §7.3 规划 `pet.interaction`、`world.geometry.updated` 等更广事件表；7.2 不创建这些事件/模块，只设计最小活动与业务白名单事件，后续阶段按需追加。
  3. 文档 §7.2 提到 Runtime 全局单一节流监听“pointer/key/scroll/visibility/focus”；本设计进一步最小化为 **不监听 pointermove/mousemove/keyup/keypress**，活动信号只取离散事件时间戳。

---

## 2. 阶段 7.2 推荐架构

### 2.1 总体数据流

```text
                          ┌──────────────────────────────┐
业务/UI/系统输入            │      App.vue / RuntimeHost     │
  ├─ apiCall (job.run)    ─▶│  FeatureFlags（默认全 false）  │
  ├─ 现有2个安全CustomEvent─▶│  PetRuntime（7.1 生命周期）    │
  ├─ window/document 离散事件│        │                      │
  │  (pointerdown/keydown/  │        ├─ 按开关+路由资格懒挂载/卸载
  │   wheel/touch/focus/    │        ▼                      │
  │   visibilitychange)     │  ActivityObserver（单实例）    │
  └─ RouteObserver 7.1 ────▶│  BusinessBridge（白名单元数据） │
    route:changed/page:*     └──────────────┬───────────────┘
                                             ▼
                                   PetEventBus（7.1 + 8 新事件）
                                             │
                              ┌──────────────┴──────────────┐
                              │ 仅内存、非敏感元数据、无网络   │
                              ▼                             ▼
                  Runtime/未来 Awareness/Advisor   诊断/测试订阅（DEV only）
                  （阶段 7.2 不消费动作/AI，不写业务数据）
```

### 2.2 平台层切口与目录规划（仅设计，本阶段不创建）

| 拟新增/扩展位置 | 角色 | 依赖边界 |
|---|---|---|
| `frontend/src/platform/events/types.ts`（扩展） | 新增事件常量/载荷/枚举/业务动作 key 类型 | 纯类型/常量，无 Vue/pet 依赖 |
| `frontend/src/platform/events/bus.ts`（扩展） | 扩展 `PAYLOAD_KEYS` 与校验函数，复用现有监听器语义与异常隔离 | 纯 TS，无全局监听 |
| `frontend/src/platform/events/businessBridge.ts`（拟新增） | 安全 URL 模板匹配、动作白名单（首批仅 `job.run`）、单调 requestId、`started/succeeded/failed` 桥接、现有 2 个 safe CustomEvent 桥接；向业务层暴露窄 observer 注册点 | 只依赖 `types`/`bus` 类型约定；无 Vue/PetLayer/业务 store 依赖；不 monkeypatch fetch |
| `frontend/src/living-pet/runtime/FeatureFlags.ts`（拟新增） | `PetFeatureFlags` 默认值/读取/校验/订阅/变更事件；独立键 `wb-pet-feature-flags` version 1；不涉及具体能力实现 | 依赖 `platform/events`；可注入 storage 便于测试 |
| `frontend/src/living-pet/awareness/ActivityObserver.ts`（拟新增） | 单实例三态活动状态机/被动监听/单 idle timer/生命周期清理；只发 3 个 user 事件 | 依赖 `FeatureFlags`/`PetEventBus`/可选 `RouteObserver`；不依赖 PetLayer/Pet2D/业务 API/DOM 内容 |
| `frontend/src/living-pet/runtime/PetRuntimeHost.ts` / `PetRuntime.ts`（扩展） | 创建 flags/activity/business 模块；Runtime pause/resume/destroy 联动；FeatureFlag 变更时懒挂载/卸载；重复初始化幂等；不改变 7.1 公共接口 | Runtime 不直接导入 PetLayer.vue；只经窄接口/事件 |
| `frontend/src/lib/common.ts`（未来最小接入） | `apiCall` 内仅在启用 `businessEvents` 且调用安全 observer 时对白名单 `job.run` 上报元数据；不改变返回值/异常/跳转语义 | 只 import 平台 `reportBusinessApiCall` 之类轻函数；不 import living-pet |
| `frontend/src/api/tasks.ts` | **本阶段不修改**；`task.create/update/skip/delete` 暂缓，不定义 actionKey、不包装 `authFetch`、不发事件（后续阶段单独评审） | 无 |

**明确不新建**：不创建 DOM 几何/World/Emotion/Chat/Advisor/Prank/Care/Action/Memory 模块；不建复杂设置页面；不改 PetLayer/Pet2D；不新增依赖。

### 2.3 核心原则

1. **默认关闭、零开销**：`activity`、`businessEvents` 默认 false；关闭时不注册任何全局监听、不创建 idle timer、不安装 apiCall observer、不订阅无关 CustomEvent；仅保留 7.1 原有 Runtime/RouteObserver/EventBus 基础开销。
2. **单一观察者**：同一功能全应用只有一个实例（由 RuntimeHost 持有），不在页面/业务组件/KeepAlive 页面内部重复注册；所有 listener/timer/subscription 集中在 Runtime 模块 dispose 中注销。
3. **无全量网络监听**：不重写 `window.fetch`/`XMLHttpRequest`、不使用 PerformanceObserver；只在项目自有 `apiCall` 的调用边界做白名单 `job.run` 元数据桥接；`authFetch`、`openSSE`、下载、原始 fetch、导出、任务写入均不纳入。
4. **隐私最小化**：事件只含时间戳、白名单枚举/模板/方法/状态类别/持续时间/requestId；不读取/不传递请求正文、响应正文、原始错误、headers、token/cookie/凭据、文件路径、用户输入、query、hash、键值、坐标、DOM 内容及任何敏感业务数据。
5. **业务不依赖桌宠**：业务模块若需上报只调用 `platform/events` 的中性 helper；`living-pet` 订阅平台事件；不允许业务层 import `living-pet`，也不允许桌宠直接调用业务 API。
6. **不改核心行为**：不修改 PetLayer 的行为/物理/交互/AI 调度；ActivityObserver 不是行为 AI 输入，不调用 `aiController.notifyInteraction`；7.2 只把事件作为未来 Awareness 的公共基础。

---

## 3. EventBus 是否需要新增事件及具体类型

**结论：需要新增 8 个事件；保留现有 7 个事件名称/载荷不变。** 新事件同样使用扁平对象 + 精确字段守卫、只含安全元数据。

### 3.1 新增事件清单

| 事件类型 | 生产者 | 载荷字段（精确键） | 隐私/说明 |
|---|---|---|---|
| `user:activity` | ActivityObserver | `{ activityKind: UserActivityKind, timestamp: number }` | personal；离散活动节流样本，不含键值/坐标/目标 |
| `user:idle` | ActivityObserver | `{ idleMs: number, timestamp: number }` | personal；`active → idle` 边沿触发一次 |
| `user:returned` | ActivityObserver | `{ activityKind: UserActivityKind, idleMs: number, timestamp: number }` | personal；`idle/inactive(曾活跃) → active` 返回事件 |
| `business:action-started` | BusinessBridge / apiCall | `{ requestId: string, actionKey: BusinessActionKey, method: BusinessHttpMethod, routeTemplate: string, timestamp: number }` | sensitive→最小化；首批仅 `job.run`；无 URL/query/body/headers |
| `business:action-succeeded` | BusinessBridge / apiCall | `{ requestId: string, actionKey: BusinessActionKey, status: number, durationMs: number, timestamp: number }` | sensitive→最小化；无响应正文/原始数据/落盘 |
| `business:action-failed` | BusinessBridge / apiCall | `{ requestId: string, actionKey: BusinessActionKey, status: number, errorCategory: BusinessErrorCategory, durationMs: number, timestamp: number }` | sensitive→最小化；无原始错误文本/stack/data/response body |
| `business:ui-signal` | ExistingSafeEventBridge | `{ signalKey: BusinessUiSignalKey, timestamp: number }` | personal；仅来自 2 个无 detail 现有 CustomEvent |
| `runtime:feature-changed` | FeatureFlags / PetRuntime | `{ feature: PetFeatureKey, enabled: boolean, timestamp: number }` | public/personal；布尔开关变更，无敏感值 |

已有 7 个事件**名称与载荷形状全部保持 7.1 原样，不做任何修改/迁移/包装**：`runtime:started`、`runtime:paused`、`runtime:resumed`、`runtime:destroyed`、`route:changed`、`page:activated`、`page:deactivated`；活动/业务观察器可订阅 `route:changed`/`page:*`，但不会修改其载荷。新增 8 个事件全部沿用 colon 命名与扁平对象载荷，无全局 `id/source/privacy` 信封。

### 3.2 类型枚举与 TypeScript 草案（设计稿）

```ts
// 拟扩展 platform/events/types.ts（非本次实际代码）
export type UserActivityKind =
  | 'pointer'
  | 'key'
  | 'wheel'
  | 'scroll'
  | 'touch'
  | 'focus'
  | 'visibility'
  | 'page'

export interface UserActivityEventPayload {
  readonly activityKind: UserActivityKind
  readonly timestamp: number
}
export interface UserIdleEventPayload {
  readonly idleMs: number
  readonly timestamp: number
}
export interface UserReturnedEventPayload {
  readonly activityKind: UserActivityKind
  readonly idleMs: number
  readonly timestamp: number
}

export type BusinessHttpMethod = 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE'
export type BusinessErrorCategory =
  | 'auth' | 'validation' | 'network' | 'server' | 'cancelled' | 'unknown'

// 评审锁定：7.2 首批业务事件仅保留 job.run；
// task.create / task.update / task.skip / task.delete 全部暂缓，7.2 不定义、不匹配、不上报。
export type BusinessActionKey = 'job.run'

export type BusinessUiSignalKey = 'ai-panel-opened' | 'ai-jobs-changed'

export interface BusinessActionStartedPayload {
  readonly requestId: string
  readonly actionKey: BusinessActionKey
  readonly method: BusinessHttpMethod
  readonly routeTemplate: string // 只来自静态白名单模板，如 /api/jobs/:id/run
  readonly timestamp: number
}
export interface BusinessActionSucceededPayload {
  readonly requestId: string
  readonly actionKey: BusinessActionKey
  readonly status: number
  readonly durationMs: number
  readonly timestamp: number
}
export interface BusinessActionFailedPayload {
  readonly requestId: string
  readonly actionKey: BusinessActionKey
  readonly status: number
  readonly errorCategory: BusinessErrorCategory
  readonly durationMs: number
  readonly timestamp: number
}
export interface BusinessUiSignalPayload {
  readonly signalKey: BusinessUiSignalKey
  readonly timestamp: number
}

export type PetFeatureKey = 'activity' | 'businessEvents' // 后续能力经评审逐个追加
export interface RuntimeFeatureChangedPayload {
  readonly feature: PetFeatureKey
  readonly enabled: boolean
  readonly timestamp: number
}
```

- `routeTemplate` 只会是白名单表中固定字符串（7.2 仅 `/api/jobs/:id/run`），绝不拼接实际 job id/path/query/hash。
- `requestId` 由 `BusinessBridge` 进程内单调计数生成（格式 `biz-<正整数>`，如 `biz-1`、`biz-2`，最长 32 字符），只用于同一次白名单动作的 `started → succeeded/failed` 关联；不含用户/请求内容/URL id，不随机、不跨标签、不持久化；完整约束见 §5.5。
- **统一时间口径（强制）**：
  - 事件 `timestamp` 使用 **Unix 毫秒时间戳**（`wallNow() = Math.trunc(Date.now())`，有限非负整数），仅表示墙钟时刻；系统时间变化只影响 `timestamp` 数值，**不参与任何时长计算**。
  - `idleMs` 与 `durationMs` **只能使用单调时钟差值**（`monoNow() = performance.now()`，测试注入 fake monotonic clock；与墙钟独立），四舍五入为 `>= 0` 的有限安全整数；**禁止使用 `Date.now()` 差值或任何墙钟降级计算**。
  - `ActivityObserver` 内部所有活动时间基准（`lastActivityAt`、`idleSince`、`lastActivityEmitAt`、`inactiveSince`）均为单调时钟毫秒读数；页面隐藏期间保留最后一次有效用户活动时间基准 `lastActivityAt` 不重置。
  - `user:returned.idleMs` 必须表示“**最后一次有效用户活动 → 恢复时刻**”的总空闲时长：`Math.max(0, Math.round(monoNow() - lastActivityAt))`；**禁止**使用隐藏时长 `awayMs` 或 `monoNow() - idleSince` 作为 `idleMs`。完整约束见 §4.4、§5.5。

### 3.3 EventBus 扩展要求（后续实施）

1. 扩展 `PET_EVENT_TYPES`、`PetEventPayloadMap`、`PetEventHandler`；`on/off/emit` 等 API 与监听器异常隔离机制不变。
2. 扩展 `PAYLOAD_KEYS` 精确键表：
   - `user:activity`: `['activityKind','timestamp']`
   - `user:idle`: `['idleMs','timestamp']`
   - `user:returned`: `['activityKind','idleMs','timestamp']`
   - `business:action-started`: `['requestId','actionKey','method','routeTemplate','timestamp']`
   - `business:action-succeeded`: `['requestId','actionKey','status','durationMs','timestamp']`
   - `business:action-failed`: `['requestId','actionKey','status','errorCategory','durationMs','timestamp']`
   - `business:ui-signal`: `['signalKey','timestamp']`
   - `runtime:feature-changed`: `['feature','enabled','timestamp']`
3. 校验函数补充：所有键值必须属于枚举/静态白名单；字符串长度上限（`requestId` 必须匹配 `^biz-[1-9][0-9]*$` 且 `≤ 32`；`routeTemplate` 必须等于静态表 `'/api/jobs/:id/run'`）；`method` 必须等于白名单固定值 `'POST'`；`status` 为 0–599 整数；`durationMs/idleMs` 为单调时钟派生的非负有限安全整数；`timestamp` 为 Unix 毫秒时间戳（有限非负整数，`Math.trunc(Date.now())`）；**任何额外字段一律拒绝整条事件且不派发**（包括但不限于 `body`、`response`、`error`、`message`、`stack`、`token`、`cookie`、`credential`、`path`、`fileName`、`content`、`input`、`value`、`key`、`code`、`x`、`y`、`target`）。
4. 隐私等级采用**静态登记**（可在 `types.ts` 导出 `PET_EVENT_PRIVACY` 常量映射，不写入每个事件载荷）；不改变 7.1 payload 形状；不给事件附加 DOM/Ref/回调/Error 对象。
5. 不新增持久化、ring buffer 或全局 `window` 监听；未来若需要短期事件 ring，应由后续阶段单独评审容量上限、清理与隐私，不在 7.2 默认引入。

### 3.4 全部新增事件字段白名单（强制）

> 下表是 8 个新增事件的**完整且唯一允许的字段集合**（全部字段必填、字段总数固定、禁止未知/额外字段）。字段值只能是枚举常量、静态白名单模板、受约束数值或单调关联 ID；任何未列字段即使为空/假值也拒绝派发。

| 事件 | 唯一允许字段（精确集合） | 字段类型/取值约束 | 明确禁止携带（字段级） |
|---|---|---|---|
| `user:activity` | `activityKind`, `timestamp` | `activityKind` ∈ §3.2 8 个枚举值；`timestamp` Unix 毫秒时间戳（`wallNow()`，有限非负整数） | 键值/键码/输入内容、坐标/轨迹、目标元素、页面文本、文件路径、用户身份 |
| `user:idle` | `idleMs`, `timestamp` | `idleMs` 单调时钟派生，`max(0, round(monoNow()-lastActivityAt))` 非负有限安全整数；`timestamp` Unix 毫秒时间戳 | 同上；不得附带最后一次活动详情/输入内容/页面内容 |
| `user:returned` | `activityKind`, `idleMs`, `timestamp` | 同 `user:activity`；**`idleMs` 必须为最后一次有效用户活动到恢复时刻的总空闲时长** `max(0, round(monoNow()-lastActivityAt))`，禁止用隐藏时长 `awayMs` 或 `monoNow()-idleSince` | 同上 |
| `business:action-started` | `requestId`, `actionKey`, `method`, `routeTemplate`, `timestamp` | `requestId` 匹配 `^biz-[1-9][0-9]*$` 且 ≤32；`actionKey` 仅 `'job.run'`；`method` 仅 `'POST'`；`routeTemplate` 仅 `'/api/jobs/:id/run'`；`timestamp` Unix 毫秒时间戳 | 请求正文/`opts.json`/body/FormData、响应正文、URL/query/hash、真实 job ID/名称/路径、headers/Authorization/Cookie/X-Org-Id/凭据/token、原始错误 |
| `business:action-succeeded` | `requestId`, `actionKey`, `status`, `durationMs`, `timestamp` | `requestId` 同前；`actionKey` 仅 `'job.run'`；`status` 0–599 整数；`durationMs` 单调时钟差值非负有限安全整数；`timestamp` Unix 毫秒时间戳 | 响应正文/`data`/`msg`、结果文本、错误对象、URL/路径/job 信息、凭据、文件路径、用户输入 |
| `business:action-failed` | `requestId`, `actionKey`, `status`, `errorCategory`, `durationMs`, `timestamp` | `requestId` 同前；`actionKey` 仅 `'job.run'`；`status` 0–599 整数；`errorCategory` 仅 §3.2 6 个枚举值；`durationMs` 单调时钟差值非负有限安全整数；`timestamp` Unix 毫秒时间戳 | 原始错误 `message/stack/data/cause`、服务端 `msg`、响应正文、URL/query/headers、job 信息、凭据、文件路径、用户输入、任何哨兵内容 |
| `business:ui-signal` | `signalKey`, `timestamp` | `signalKey` 仅 `'ai-panel-opened'`/`'ai-jobs-changed'`；`timestamp` Unix 毫秒时间戳 | 来源 CustomEvent 的 `detail`、会话 ID、job ID、文件路径、问题/预填文本、任务内容 |
| `runtime:feature-changed` | `feature`, `enabled`, `timestamp` | `feature` 仅 `'activity'`/`'businessEvents'`；`enabled` boolean；`timestamp` Unix 毫秒时间戳 | 任何设置值/用户信息/业务数据 |

**统一绝对禁止内容（任何新增事件、事件校验失败拒绝对象、日志/存储中均不得出现）：**

- 请求正文、响应正文、`opts.json`/`body`/FormData/原始响应对象；原始错误对象/`message`/`stack`/`data`/`cause`；
- 凭据：Token/JWT/API Key/密码/cookie/session/Authorization/X-Org-Id 等 headers；
- 文件路径/文件名/文件内容/媒体票据；URL、query、hash、动态路由 `params` 实际值；
- 用户输入：键值、键码、输入框/textarea/contenteditable 值、选区、剪贴板、输入法/组合内容；
- 敏感业务数据：聊天正文/提示词/收件箱/邮件/审计/AI 会话、run/approval、任务标题/描述/ID、用户身份/邮箱/昵称/组织、分享令牌等；
- 坐标/轨迹/DOM 文本/属性/布局/截图；任何可作为业务数据侧信道的字段。

---

## 4. 用户活动状态机设计

### 4.1 职责与边界

`ActivityObserver` 仅回答“用户当前活跃/空闲/离开”，不记录具体操作、不形成键鼠轨迹、不驱动桌宠动作/情绪/聊天、不调用 AI。它由 RuntimeHost 单例持有；只有 `activity` 功能开关开启且 Runtime 处于 `running` 时工作。

### 4.2 配置默认值（可由 Runtime 注入，供测试缩短阈值）

```ts
export interface ActivityObserverConfig {
  idleAfterMs: number              // 默认 60_000（60s）
  activityEmitIntervalMs: number   // 默认 5_000（5s），活跃样本节流
  deepIdleAfterMs?: number         // 预留，7.2 不实现/不使用
}
export const DEFAULT_ACTIVITY_CONFIG: ActivityObserverConfig = {
  idleAfterMs: 60_000,
  activityEmitIntervalMs: 5_000,
}
```

> `idleAfterMs` 使用配置测试值（如 100ms）验证状态机；生产默认 60s；不设高频轮询/检查间隔。
> **测试时钟注入**：Runtime 向 `ActivityObserver` 注入两个独立时钟——`wallNow(): number`（生产 `Date.now()`，Unix 毫秒）与 `monoNow(): number`（生产 `performance.now()`）；单测注入 fake wall clock 与 fake monotonic clock。`wallNow` 只用于事件 `timestamp`，`monoNow` 用于状态计时/阈值/`idleMs`/`durationMs`，两者不得混用。

### 4.3 三态定义（`inactive` / `active` / `idle`）

对外公开状态只包含三种：`inactive`、`active`、`idle`。内部另维护 `inactiveReason`（仅诊断用，不写入任何事件）、`wasIdle` 与时间字段 `lastActivityAt`、`idleSince`、`inactiveSince`、`lastActivityEmitAt`；**所有时间字段均为单调时钟 `monoNow()` 的毫秒读数**（不是 Unix 墙钟时间戳）。`lastActivityAt` 表示**最后一次有效用户活动**的单调节点；`idleSince` 仅表示进入 `idle` 的单调时刻（仅状态记录，**不得作为 `user:returned.idleMs` 的计算基准**）。

| 状态 | 精确定义（进入条件） | 允许的监听器 | 定时器 |
|---|---|---|---|
| `inactive` | **不处于可观察的运行态**：模块未启动、Runtime 非 `running`（`paused/destroyed`）、`activity` 开关为 `false`、路由不合格（`/login`、`/s/`、`/m`、`/__unmatched__`）、Adapter `hostVisible=false`、或 `document.visibilityState !== 'visible'`（页面隐藏） | 按原因分级：① 停止级（未启动/paused/flag off/destroyed）：**0 个 DOM 监听**；② 路由不合格（`route-ineligible`/`host-hidden`）：**0 个 DOM 监听**，仅保留 EventBus `route:changed`/`page:*` 订阅用于恢复判定；③ 页面隐藏（`page-hidden`，其余合格）：**仅保留 1 个 `document visibilitychange` 恢复监听**，移除 6 个活动输入监听 | **0 个 idle timer** |
| `active` | 满足全部资格：`runtime === 'running'` && `flags.activity === true` && 合格 V1 路由（含 Adapter `hostVisible !== false`）&& `document.visibilityState === 'visible'`，且最近有有效活动（`monoNow() - lastActivityAt < idleAfterMs`）或刚从 `inactive` 恢复进入 | 6 个活动输入监听（pointerdown/keydown/wheel/scroll/touchstart/focusin）+ 1 个 visibilitychange（共 7 个，分两组 AbortController） | **至多 1 个**一次性 `setTimeout`，按单调节点安排到 `lastActivityAt + idleAfterMs`（延迟使用单调差值，不用墙钟） |
| `idle` | 满足与 `active` 相同的资格条件，但连续无有效活动达到阈值：`monoNow() - lastActivityAt >= idleAfterMs`，已发且仅发过一条 `user:idle` 边沿事件；`idleSince = 进入 idle 时的 monoNow()` | 与 `active` 相同（保留监听以捕获返回信号） | **0 个 idle timer**（不轮询；仅等待下一次离散输入） |

**状态不变量**：

- 有效用户活动仅指离散 `signal` 输入（`pointerdown`/`keydown`/`wheel`/`scroll`/`touchstart`/`focusin` 映射的 `pointer|key|wheel|scroll|touch|focus`）；`visibility`/`page` 恢复事件不是有效用户活动，仅用于资格恢复判定。有效活动将 `lastActivityAt` 更新为当时的 `monoNow()`。
- `inactive` 进入与离开都**不发布 `user:idle`**；`user:idle` 只在 `active → idle` 的计时器到期边沿发布一次，其 `idleMs = max(0, round(monoNow() - lastActivityAt))`（单调时钟）。
- `user:returned` 只在 `idle → active` 或资格中断后恢复且满足返回条件时发布一次；其 **`idleMs` 必须是从最后一次有效用户活动到恢复时刻的总空闲时长**：`max(0, round(monoNow() - lastActivityAt))`，**禁止**使用隐藏时长 `awayMs` 或 `monoNow() - idleSince`。`idle → active` 不重复补发 `user:activity`。
- 页面隐藏、路由不合格、Adapter host-hidden 期间**保留 `lastActivityAt` 基准不被重置或清除**；只有恢复后成功发布事件时才将其重置为恢复时刻（`monoNow()`）。
- 所有事件载荷 `timestamp` 使用 Unix 毫秒墙钟 `Math.trunc(wallNow())`；系统时间在隐藏/请求期间跳变只改变 `timestamp` 数值，不影响 `idleMs`、`durationMs`、阈值判断、timer 延迟或状态转换。
- `page:deactivated`（KeepAlive 页内切换）**不**直接导致 `inactive`/`idle`；只有离开 V1 合格路由集合或布局卸载才触发 `inactive`。
- 正常 PC 页内切换（`/file → /todo`）不人为制造 `user:idle`。

### 4.4 资格判定、页面隐藏定义与恢复规则（ADR-10）

**路由资格**：使用 `RouteObserver.getCurrentRoute().routePath` 或 `route:changed` 的安全模板（不含实际参数）：
- 不合格：`routePath === '/login'`、`routePath === '/m'`、`routePath.startsWith('/m/')`、`routePath.startsWith('/s/')`、`routePath === '/s'`、未匹配模板 `/__unmatched__`；若 Adapter 已注册且 `getSnapshot().hostVisible === false`，也视为不合格（不读取 Adapter 其他字段）。
- 合格：其余 PC 桌面路由模板（如 `/`、`/file`、`/todo`、`/inbox`、`/jobs`、`/runs/:id` 等）。

**页面隐藏定义**：`document.visibilityState !== 'visible'`（含 `hidden`）。页面隐藏只暂停活动观察，不清除 `activity` 开关、不销毁 Runtime、不影响 `businessEvents`（业务桥不因页面隐藏卸载，除非路由同时变为不合格）。

**资格中断时的最小保留状态**：因 `page-hidden`、`route-ineligible`、`host-hidden` 进入 `inactive` 时，保留 `lastActivityAt`（最后一次有效用户活动的单调时钟基准）、`idleSince`、`wasIdle` 与 `inactiveSince = monoNow()` 供恢复判定；**不发布任何事件**；若离开前是 `idle`，保持 `wasIdle = true` 与 `idleSince`。因停止级原因（`flag-off`/`runtime-paused`/`destroyed`/`not-started`）进入 `inactive` 时，清空上述跟踪字段，下次启动视为全新会话。**页面隐藏期间 `lastActivityAt` 必须原样保留，不得重置为隐藏时刻或恢复时刻。**

**统一空闲时长计算口径（强制）**：

```text
totalIdleMs = max(0, Math.round(monoNow() - lastActivityAt))   // 最后一次有效用户活动 → 当前/恢复时刻
timestamp   = Math.trunc(wallNow())                            // 仅事件时间戳使用 Unix 毫秒墙钟
```

- `user:returned.idleMs` 一律取 `totalIdleMs`，**不得**取 `awayMs`（隐藏时长）、`monoNow() - idleSince`（进入 idle 后的时长）或 `inactiveSince` 差值。
- 返回判定条件：`wasIdle === true || totalIdleMs >= idleAfterMs`；只要不是 `wasIdle` 且总空闲尚未达到 `idleAfterMs`，恢复时发 `user:activity`。
- 隐藏前已 `idle` 时，`lastActivityAt` 早于 `idleSince`，恢复时 `totalIdleMs` 必然大于 `idleSince` 之后经过的时间；即使隐藏时间很短，也必须输出从最后有效活动起算的总空闲时长。

**页面隐藏后的恢复规则（逐条确定性）**：

1. **隐藏瞬间（`active` 或 `idle` → `inactive`，reason=`page-hidden`）**：
   - 立即记录 `inactiveSince = monoNow()`；**保留 `lastActivityAt` 不变**（`active` 保留 `wasIdle=false`；`idle` 保留 `idleSince`、`wasIdle=true`）；不得重置 `lastActivityAt`；
   - `abort` 6 个活动输入监听；`clearTimeout` 并将 idle timer 置 `null`；
   - **仅保留** `document` 的 `visibilitychange` 监听（用于检测恢复）与 EventBus `route:changed`/`page:*` 订阅；
   - 不发布 `user:activity`/`user:idle`/`user:returned` 中任何事件。
2. **隐藏期间**：不产生任何 `user:*` 事件、不启动计时器、不轮询；若期间发生功能开关关闭、Runtime pause/destroy 或路由变为不合格，则按 §7 清理矩阵执行更高优先级的清理（停止级原因移除包括 `visibilitychange` 在内的全部监听/订阅并清空跟踪字段；路由不合格原因移除 `visibilitychange`，仅保留 EventBus 路由订阅并保留 `lastActivityAt`）。系统时间跳变不影响 `lastActivityAt` 与任何单调计时。
3. **恢复可见（`visibilitychange` 且 `document.visibilityState === 'visible'`）时**：
   - 若此时不满足运行/开关/路由/Adapter 资格（如仍在不合格路由或 flag 已关、Runtime 已暂停）：保持 `inactive`，不注册活动输入监听、不发布事件、**不清空保留的 `lastActivityAt` 基准**（资格恢复时可继续按总空闲时长判定）；若路由合格但曾因其他原因 inactive 且条件已具备，按相应原因恢复。
   - 若满足全部资格：`inactive → active`（reason 清空），恢复类型 `restoreKind = 'visibility'`；
     - 计算总空闲时长：`totalIdleMs = max(0, Math.round(monoNow() - lastActivityAt))`（从最后一次有效用户活动到恢复时刻；**不是** `awayMs`，**不是** `monoNow() - idleSince`）；
     - **若 `wasIdle === true` 或 `totalIdleMs >= idleAfterMs`**：发布 `user:returned { activityKind: 'visibility', idleMs: totalIdleMs, timestamp: Math.trunc(wallNow()) }`；
     - **否则**（最后活动后总空闲仍不足阈值）：发布 `user:activity { activityKind: 'visibility', timestamp: Math.trunc(wallNow()) }`；
     - 统一更新 `lastActivityAt = monoNow()`、`idleSince = null`、`wasIdle = false`、`lastActivityEmitAt = monoNow()`、`inactiveSince = null`；
     - 重新挂载 6 个活动输入监听（`visibilitychange` 已在，幂等不重复注册），按单调节点安排唯一一次 `setTimeout`（延迟 `idleAfterMs`）。
4. **路由不合格/Adapter host-hidden 恢复（`route:changed` 回到合格模板且文档可见）**：与页面隐藏恢复规则相同，唯一区别 `restoreKind = 'page'`（`user:returned`/`user:activity` 的 `activityKind` 为 `'page'`；`idleMs` 统一使用 `totalIdleMs = max(0, Math.round(monoNow() - lastActivityAt))`，判定与阈值仍为 `idleAfterMs`）。若返回时文档处于隐藏状态，则 stay `inactive`（reason=`page-hidden`），仅注册 `visibilitychange` 监听等待可见并保留 `lastActivityAt`。
5. **首次启动/恢复 Runtime/开关从 false→true（停止级 → 可运行）**：无历史基线，视为全新会话：`inactive → active`，发布首条 `user:activity { activityKind: 'page', timestamp: Math.trunc(wallNow()) }`（若由 `visibilitychange` 可见事件触发则用 `'visibility'`），设置 `lastActivityAt = monoNow()`，挂载 7 个监听并按单调时钟安排单次 idle timer。
6. **重复通知**：隐藏期间多次收到 `hidden`、可见期间重复收到 `visible`/重复 `route:changed` 均不重复注册监听、不重复发 `user:*` 事件（幂等）。
7. **系统时间调整**：墙钟向前/向后跳变期间，`lastActivityAt`、`inactiveSince`、`idleSince`、`lastActivityEmitAt` 均为单调读数不受影响；恢复时 `totalIdleMs` 仍由 `monoNow() - lastActivityAt` 得出，`timestamp` 取恢复当时的 `wallNow()`（即使其数值早于隐藏前/上次事件）。

### 4.5 事件输入与状态迁移表

> **时间口径**：下表中 `now` 均指单调时钟 `monoNow()`；任何事件载荷中的 `timestamp` 一律取 `Math.trunc(wallNow())`（Unix 毫秒）；`idleMs` 一律按单调差 `max(0, Math.round(now - lastActivityAt))` 计算。`lastActivityAt`/`idleSince`/`lastActivityEmitAt` 均为单调读数。

输入集合：
- `signal(activityKind, now)`：来自全局离散事件（`pointerdown`→`pointer`、`keydown`→`key`、`wheel`→`wheel`、`scroll`→`scroll`、`touchstart`→`touch`、`focusin`→`focus`）；
- `visibilityHidden(now)` / `visibilityVisible(now)`：`document.visibilityState` 变化；
- `routeEligibility(eligible, restoreKind, now)`：路由变化 / Adapter `hostVisible` 变化；
- `moduleStart` / `moduleStop` / `runtimePause` / `runtimeResume` / `featureChanged` / `destroy`；
- `timerFired(now)`：单个 idle timer 到期。

| # | 当前状态 | 输入 | 条件/守卫 | 新状态 | 发布事件 | timer/listener 动作 |
|---|---|---|---|---|---|---|
| T1 | `inactive` | 资格恢复（可见 + 路由合格 + Runtime running + flag on） | 来源为 `page-hidden`/`route-ineligible`/`host-hidden`（保留 `lastActivityAt` 基线） | `active` | 计算 `totalIdleMs = max(0, round(now - lastActivityAt))`；若 `wasIdle` 或 `totalIdleMs >= idleAfterMs`：`user:returned { activityKind: 'visibility'/'page', idleMs: totalIdleMs, timestamp: wallNow() }`；否则 `user:activity { activityKind: 'visibility'/'page', timestamp: wallNow() }` | 重置 `lastActivityAt=now`；挂载 6 个活动输入监听（页面隐藏时 visibility 已保留）；安排唯一 idle timer（延迟 `idleAfterMs`） |
| T2 | `inactive` | 资格恢复（停止级 → 可运行：`start`/`resume`/flag false→true） | 合格且可见，无历史基线 | `active` | 首条 `user:activity { activityKind: 'page' 或 'visibility', timestamp: wallNow() }` | 重置基线 `lastActivityAt=now`；挂载 7 个监听；安排唯一 idle timer（延迟 `idleAfterMs`） |
| T3 | `active`/`idle` | `visibilityHidden(now)` | 路由仍合格 | `inactive`（reason=`page-hidden`） | 无 | **保留 `lastActivityAt`（最后有效活动单调基准不变）**、`idleSince`、`wasIdle`；`abort` 6 个输入监听；清 idle timer；**保留** `visibilitychange` 与路由订阅 |
| T4 | `inactive`(page-hidden) | `visibilityVisible(now)` | 资格仍满足 | `active` | 按 T1 处理（`restoreKind='visibility'`；`idleMs=totalIdleMs`） | 恢复 6 个输入监听；安排唯一 idle timer |
| T5 | `inactive`(page-hidden) | `visibilityVisible(now)` | 资格不满足（flag off/paused/路由不合格） | `inactive` | 无 | 按实际原因清理（见 §7）；路由不合格时移除 `visibilitychange`，只留路由订阅；**保留 `lastActivityAt`**（停止级除外） |
| T6 | `active`/`idle` | `routeEligibility(false)`（进入 `/login`、`/s/`、`/m`、`/__unmatched__`、host-hide） | — | `inactive`（reason=`route-ineligible`/`host-hidden`） | 无（不伪造 `user:idle`） | 保留 `lastActivityAt` 基线；`abort` 全部 DOM 监听（含 `visibilitychange`）；清 idle timer；保留 EventBus 路由订阅用于将来恢复 |
| T7 | `inactive`(route) | `routeEligibility(true)` 且文档可见 | 资格满足 | `active` | 按 T1 处理（`restoreKind='page'`；`idleMs=totalIdleMs`） | 挂载 7 个监听；安排唯一 idle timer |
| T8 | `inactive`(route) | `routeEligibility(true)` 但文档隐藏 | 路由合格但 `visibility !== visible` | `inactive`（reason=`page-hidden`） | 无 | 只注册 `visibilitychange` 监听等待可见；无输入监听/timer；保留 `lastActivityAt` |
| T9 | `active`/`idle` | 合格路由内切换（如 `/file→/todo`） | 资格始终满足 | 状态不变 | 不强制发事件；仅当当前为 `active` 且距上次 emit ≥ `activityEmitIntervalMs` 时，可按节流补发一条 `user:activity { activityKind:'page', timestamp: wallNow() }` 并刷新 `lastActivityAt=now`/单 timer；`idle` 下保持 `idle` | 不重建监听、不重复订阅；timer 已有则按 T11/T12 规则维护 |
| T10 | `active` | `signal(kind, now)` | kind 属于离散集合；不读取事件其它字段 | `active` | 更新 `lastActivityAt=now`；若 `now - lastActivityEmitAt >= activityEmitIntervalMs` 发节流 `user:activity { activityKind: kind, timestamp: wallNow() }` 并更新 `lastActivityEmitAt=now`，否则不发；**不**为每次输入重设定时器 | 若当前无 timer 则按单调节点安排到 `lastActivityAt+idleAfterMs`；已有 timer 不重排（到期由 T12 重算） |
| T11 | `active` | `timerFired(now)` | `now - lastActivityAt >= idleAfterMs` | `idle` | `user:idle { idleMs: max(0, round(now - lastActivityAt)), timestamp: wallNow() }`；`idleSince=now`、`wasIdle=true` | timer 置 `null`；保留全部监听；不轮询 |
| T12 | `active` | `timerFired(now)` | `now - lastActivityAt < idleAfterMs`（期间有新活动） | `active` | 无 | 重新安排一个一次性 timer（延迟 = `lastActivityAt + idleAfterMs - now`，最小 0；不轮询） |
| T13 | `idle` | `signal(kind, now)` | 资格满足且可见 | `active` | `user:returned { activityKind: kind, idleMs: max(0, round(now - lastActivityAt)), timestamp: wallNow() }`（从最后有效活动起算，不是 `now-idleSince`）；`lastActivityAt=now`、`idleSince=null`、`wasIdle=false`、`lastActivityEmitAt=now`（不重复补发 `user:activity`） | 安排新的唯一 idle timer（延迟 `idleAfterMs`）；监听保持不重建 |
| T14 | `idle` | `timerFired` | 不应存在（idle 后 timer 已清） | `idle` | 无 | 防御性忽略；清可能残留 timer 引用为 null |
| T15 | `inactive` | `timerFired` | 不应存在 | `inactive` | 无 | 防御性清 timer 引用为 null；不安排 |
| T16 | 任意 | `runtimePause`/`featureChanged(false)`/`moduleStop` | — | `inactive`（停止级） | 无（已有 `runtime:paused`/`runtime:feature-changed` 由 Runtime/Flags 发布） | `abort` 全部 DOM 监听；清 idle timer；取消全部 EventBus 订阅；注销业务 observer/移除 CustomEvent 监听（如启用）；清空节流/空闲跟踪字段（含 `lastActivityAt`/`idleSince`/`wasIdle`） |
| T17 | `paused`/inactive | `runtimeResume`/`featureChanged(true)` | 资格满足则按 T2；否则保持 `inactive` | `active` 或 `inactive` | 见 T2；不重复发 `runtime:resumed`（7.1） | 按资格挂载；幂等不重复监听/订阅 |
| T18 | 任意 | `destroy()` | — | 内部 `destroyed`（inactive） | 不额外发用户事件；由 Runtime.destroy 发 `runtime:destroyed` | `dispose()` 幂等：`abort` 所有 controller、`clearTimeout`、退订全部 EventBus、注销 observer、移 CustomEvent 监听、清空所有引用；不可再 start |

**恢复语义总结**：`page-hidden`/`route-ineligible`/`host-hidden` 三类资格中断后恢复时，一律以总空闲时长 `totalIdleMs = max(0, round(monoNow() - lastActivityAt))`（从最后一次有效用户活动起算）判定：若 `wasIdle` 或 `totalIdleMs >= idleAfterMs`，发 `user:returned { idleMs: totalIdleMs }`；否则发 `user:activity`；停止级重启一律发首条 `user:activity`。`idleMs` **禁止**使用隐藏时长 `awayMs` 或 `monoNow() - idleSince` 计算。任何 `inactive` 进入/恢复都不补发 `user:idle`。墙钟变化不影响状态/计时，只影响事件 `timestamp`。

### 4.6 监听事件表（最小集合，无轨迹/无输入内容）

| 事件 | 目标/选项 | 读取的数据 | 映射 `activityKind` | 说明 |
|---|---|---|---|---|
| `pointerdown` | `window`, `{ passive: true, capture: true }` | 不读事件字段；实际取 `now()` | `pointer` | 不读 `clientX/Y/button/target`；不监听 `pointermove`/`mousemove` |
| `keydown` | `window`, `{ passive: true }` | 不读取 `key/code/keyCode/target/repeat` 等任何字段 | `key` | 不监听 `keyup/keypress`；不接触输入框/表单 |
| `wheel` | `window`, `{ passive: true }` | 不读 `deltaX/Y/deltaMode/clientX/Y/target` | `wheel` | 离散滚轮/触控板事件；无坐标 |
| `scroll` | `document`, `{ passive: true, capture: true }` | 不读 `scrollTop/scrollLeft/target` | `scroll` | 仅更新时间戳，O(1)；不读 DOM/布局 |
| `touchstart` | `window`, `{ passive: true }` | 不读 `touches/target` | `touch` | 桌面触屏设备可用；不读触点坐标 |
| `focusin` | `window`, `{ passive: true }` | 不读 `target` | `focus` | 窗口/控件聚焦信号；不读聚焦内容 |
| `visibilitychange` | `document` | 只读 `document.visibilityState` | `visibility` | 状态机资格/恢复输入；隐藏→inactive 保留本监听，可见→按 T4/T5 恢复；不读任何其他字段 |
| `route:changed`（已有 EventBus） | 事件订阅（非 DOM） | 仅安全 `routePath`/`routeName` | `page` | 资格判定与恢复参考；不新增 router.afterEach |
| `page:activated` / `page:deactivated`（已有 EventBus） | 事件订阅（非 DOM） | 仅安全 `pageId/routePath` | `page` | 页面进入/停用参考；不读 DOM/页面组件 |
| Adapter 快照（已有接口） | 仅在需要时读取 `getSnapshot().hostVisible` | 布尔字段 | — | 仅在路由已有资格时作为额外 V1 门卫；不订阅 ref/坐标/内部状态 |

- **不监听**：`pointermove`、`mousemove`、`mouseover/out`、`keyup`、`keypress`、`beforeinput`、`input`、`composition*`、`copy/paste`、`selectionchange`、`beforeunload`（除既有 PetLayer pagehide 外）、`MutationObserver`、`ResizeObserver`（本阶段不采集几何）。
- **不读取**：`event.key/keyCode/code/target/currentTarget/clientX/Y/screenX/Y/offsetX/Y/touches`、输入框值、选区、坐标、DOM 文本、剪贴板、路由 query/params/token。
- **无高频轮询**：仅一个 `setTimeout` 管理 idle 阈值；活动事件只做 O(1) 时间戳赋值/可选节流 emit；无 `setInterval`、无 rAF、无周期检查；事件处理器内不调用 DOM 查询/布局读取。
- **单一 timer 细节**：在 `active` 状态下若已有 timer 不因每次输入重排；timer 到期时若发现期间有新活动（`now - lastActivityAt < idleAfterMs`），按 `lastActivityAt + idleAfterMs` 重新安排一个 timer；`idle`/`inactive`/`destroy` 必须清 timer 并置空。
- **监听注册方式（分组 AbortController）**：
  - `inputController` 管理 6 个活动输入监听（pointerdown/keydown/wheel/scroll/touchstart/focusin），仅在 `active`/`idle` 挂载；进入 `idle` 保留，进入 `inactive`（页面隐藏/路由不合格/停止）时 `abort()` 并置 `null`；
  - `visibilityController` 管理唯一 `document visibilitychange` 监听，在运行时且路由合格期间保留（含 `page-hidden` 的 `inactive` 恢复阶段）；仅当路由不合格、Runtime pause、flag off、destroy 时移除；
  - 两组 controller 每次 `attach` 前先 `detach`/判空，避免重复注册；默认关闭（flag false）时完全不 attach，DOM 监听为 0。

### 4.7 典型时序示例

1. 进入 `/file`（合格、可见）→ `inactive→active`，发 `user:activity(activityKind:'page', timestamp=wallNow())`，按单调时钟设 60s timer；连续点击（间隔 <5s）只刷新 `lastActivityAt=monoNow()`，不重复发活动事件；最后一次有效活动后 60s 无输入 → `user:idle(idleMs=max(0,round(monoNow()-lastActivityAt))≈60000, timestamp=wallNow())`。
2. `idle` 状态用户按任意键（单调时钟 t）：`user:returned(activityKind:'key', idleMs=max(0,round(t-lastActivityAt)), timestamp=wallNow())`，`idleMs` 为从最后一次有效活动起算的总空闲时长（不是 `t-idleSince`），随后 `lastActivityAt=t` 重新进入 active/计时。
3. 标签页隐藏（`active` 或 `idle` 时）→ `inactive(page-hidden)`：仅保留 `visibilitychange` 监听、卸载 6 个输入监听、清 timer、**保留 `lastActivityAt` 最后有效活动基准**、不发事件；恢复时统一按 `totalIdleMs = max(0, round(monoNow()-lastActivityAt))` 判定：
   - 最后有效活动 t=0，t=10s 隐藏，t=50s 恢复（总空闲 50s<60s，隐藏 40s）：`user:activity(activityKind:'visibility')`；
   - 最后有效活动 t=0，t=10s 隐藏，t=80s 恢复（隐藏 70s，**总空闲 80s**）：`user:returned(activityKind:'visibility', idleMs≈80000)`，不是隐藏时长 70000；
   - **隐藏前已 idle**：最后有效活动 t=0，t=60s 进入 idle，t=70s 隐藏，t=75s 恢复（隐藏仅 5s<60s）：`wasIdle=true`，`user:returned(activityKind:'visibility', idleMs≈75000)`（总空闲 75s，不是 5s，也不是 15s）；
   - **系统时间跳变**：单调时钟推进 80s 期间墙钟向前/向后跳变任意值，`idleMs` 仍≈80000；`timestamp` 为恢复时刻当前墙钟 Unix 毫秒；
   - **恢复时资格已不满足**（flag 关闭/Runtime paused/路由不合格）：保持 `inactive`，不发 `user:returned`/`user:activity`，按对应原因清理资源（非停止级保留 `lastActivityAt`）。
4. 路由切换 `/file→/todo`（二者均合格）：`route:changed` + `page:deactivated`/`page:activated` 由 7.1 发；ActivityObserver 状态不因页面切换强制改变、不重建监听/定时器、不产生虚假 idle。
5. 路由跳 `/login` 或 `/s/:token` 或 `/m`：`active/idle→inactive(route-ineligible)`，移除全部 DOM 监听（含 `visibilitychange`）、清 timer、保留 EventBus 路由订阅与 `lastActivityAt`；不发布 `user:idle`；不采集这些页面上的输入/内容；回到合格路由且可见时按 T1/T7 恢复（`totalIdleMs` 超阈值发 `user:returned(activityKind:'page', idleMs=totalIdleMs)`，否则 `user:activity(activityKind:'page')`）。
6. Runtime.pause()/关闭 `activity` 开关 → `inactive`（停止级）：移除全部 DOM 监听、清 timer、退订模块 EventBus 订阅、清空跟踪字段（含 `lastActivityAt`/`idleSince`/`wasIdle`）；resume/开启时按当前开关/资格重新评估（T2）；destroy() → `dispose()` 全部清理（ActivityObserver 本身不触发 prompt/模型调用）。

---

## 5. 业务事件白名单与永久排除清单

### 5.1 采集策略（不监听全量网络，首批仅 job.run）

- **A. `apiCall` JSON 信封桥（唯一自动入口）**
  - 未来在 `common.ts` 的 `apiCall` 内接入一个中性轻量 helper（例如 `businessBridge.reportApiCall(...)`），仅在 `businessEvents` 开启、Runtime `running`、V1 路由合格且 observer 已注册时工作；关闭时立即返回、零网络/事件开销。
  - 只从 `url` 提取 **pathname**（丢弃 search/hash/协议/域名），用静态模板精确匹配白名单；丢弃 `init`、`opts.json`、`body`、`headers`；**不读取/不改写** `fetch` 请求正文和响应正文；返回值和抛出的 Error 对象保持原样，不延迟、不改写，事件桥自身异常全部吞掉（仅内部隔离，不影响 API 行为）。
  - 记录 `started`（await 前）与 `succeeded`/`failed`（Promise 结束/抛错后），通过 `requestId` 关联；首批唯一匹配动作 `job.run`（`POST /api/jobs/:id/run`）。
- **B. 首批明确暂缓（不纳入 7.2 白名单/不实现包装）**
  - `task.create`、`task.update`、`task.skip`、`task.delete` 全部暂缓：不在 `BusinessActionKey` 中定义、不进入路径模板表、不包装 `api/tasks.ts`、不修改其 `authFetch` 调用、不产生任何事件；待后续阶段单独评审。`api/tasks.ts` 本阶段不修改。
  - 其余直接 `authFetch` 的写操作、导出/下载、状态接口同样不自动纳入。
- **C. 现有安全 CustomEvent 桥（仅 2 个）**
  - **只** `window.addEventListener` 订阅 `workbench:ai-open` 与 `aijobs:changed` 两个事件类型；确认二者均无 `detail`（`workbench:ai-open` 为默认事件、`aijobs:changed` 为 `new Event`）。回调不读取 `event`/`event.detail` 任何字段，仅转换为固定 `business:ui-signal`。
  - 其他现有 `workbench:ai-*`/`aijobs:*` 事件**永远不注册监听器**（含 `workbench:ai-ask`、`workbench:ai-prefill`、`workbench:ai-open-session`、`aijobs:select`），也不修改原组件派发/监听逻辑。
- **D. 明确不接入**
  - `authFetch` 原始下载/导出/状态、`openSSE` 流（AI 对话/流水线）、`stores/auth.ts` 原始 `fetch('/api/userinfo')`、素材/本地角色 fetch、所有其他原始 fetch 均不自动上报；未来如需某个动作必须单独过白名单评审。

### 5.2 业务 API 白名单（评审修订：首批仅 `job.run`）

> 匹配规则：`method + normalized pathname template` 完全匹配才产生事件；URL 中实际 ID/参数/查询不进入事件；未匹配则**静默不产生任何事件**（不发送 fallback/other 事件，避免泄露未知端点存在性）。每次白名单调用最多 1 条 `started` + 1 条终态 `succeeded/failed`，同一调用不重试/不重放；并发调用各自独立 requestId。

| `actionKey` | 方法 + 路由模板 | 真实来源 | 约束/说明 |
|---|---|---|---|
| `job.run` | `POST /api/jobs/:id/run` | `api/aiJobs.ts:104` 的 `apiCall`（唯一 7.2 首批白名单动作） | 不传 job id/名称/提示词/结果/响应正文/错误原文；`routeTemplate` 固定字符串 `'/api/jobs/:id/run'` |

> **暂缓清单（不属于 7.2 首批，不进入上表、不定义 actionKey、不产生事件）**：`task.create`、`task.update`、`task.skip`、`task.delete`。全部 `/api/tasks*`（包括写操作与 `GET /api/tasks*`、`/api/tasks/revision` 轮询）在 7.2 均不产生业务事件；组织成员、目录、联系人等身份/元数据接口同样排除。

### 5.3 现有安全 UI 信号白名单

| 现有事件 | 来源条件 | 映射 `signalKey` | 说明 |
|---|---|---|---|
| `workbench:ai-open` | 仅事件类型，无 detail；Home/DefaultLayout | `ai-panel-opened` | 不携带会话/内容；只表示用户打开 AI 面板的 UI 信号 |
| `aijobs:changed` | 无 detail；AiJobsView | `ai-jobs-changed` | 不携带 job id/config；只表示任务列表变更 |

事件载荷示例：`{ signalKey: 'ai-panel-opened', timestamp: 123 }`；**不注册** `workbench:ai-ask`、`workbench:ai-prefill`、`workbench:ai-open-session`、`aijobs:select` 的监听器（无论 `businessEvents` 是否开启、无论路由/生命周期状态如何都永不注册）。确认仅桥接两个事件：`workbench:ai-open` 与 `aijobs:changed`。

### 5.4 永久排除清单（字段级 + 来源级）

**来源级永久排除（这些路径/事件即使开启 `businessEvents` 也绝不产生桌宠事件）：**

| 类别 | 具体来源（调查实况） | 理由 |
|---|---|---|
| 认证/身份/组织 | `/api/login`、`/api/userinfo`、`/api/profile/*`、`/api/org/*`、`/api/me`、`/api/org-members`、`/api/users/directory`、`/api/users/contacts` | 账号、邮箱、组织、联系人、密码/Token/权限敏感 |
| AI 对话/审批/会话/状态 | `/api/ai/*`（含 `/api/ai/chat` SSE、sessions、messages、approval、runs、status、index-status）、`/api/pet/think` | 聊天正文/提示词/工具审批/模型结果/行为 AI，不属于业务事件且按 ADR 隔离 |
| 文件/媒体/分享 | `/api/tree`、`/api/file*`、`/api/upload`、`/api/mkdir`、`/api/rename`、`/api/move`、`/api/media/*`、`/api/share*`（含密码/访问） | 文件路径/内容/图片票据/分享令牌/密码 |
| 收件箱/邮件/审计 | `/api/inbox*`、`/api/mail*`、`/api/audit*` | 收件箱/邮件正文/审计记录；ADR-06 敏感业务区域 |
| 管理 | `/api/admin/*` | 用户管理/角色/功能配置 |
| 流水线/提示词/结果流 | `/api/pipeline*`（run/GET/stream SSE） | 提示词、执行日志、结果文本 |
| 轮询/列表/配置读写 | `/api/tasks` GET、`/api/tasks/revision`、`/api/tasks/:id` GET、`/api/tasks/open`、`/api/tasks/by-file`、`/api/tasks/user/*`、`/api/jobs` GET、`/api/jobs/:id/runs`、`/api/jobs/:id` GET/PUT/DELETE、`/api/jobs` POST、`/api/share` GET | 轮询/列表/配置含用户业务内容，7.2 不接触；仅保留 §5.2 中 `job.run` |
| 任务写入（7.2 暂缓） | `POST /api/tasks/:id`、`PATCH /api/tasks/:id`、`POST /api/tasks/:id/skip`、`DELETE /api/tasks/:id` | `task.create/update/skip/delete` 评审决定暂缓；7.2 不定义、不匹配、不包装、不上报 |
| 现有 CustomEvent | `workbench:ai-ask`（files+question）、`workbench:ai-prefill`（text）、`workbench:ai-open-session`（id）、`aijobs:select`（id） | 含当前文件/聊天/收件箱正文/会话/任务标识；不注册监听 |

**字段/内容级永久排除（任何新事件/桥接/存储都禁止）：**

- 请求正文、响应正文、`opts.json`/`body`/FormData、GraphQL/JSON 任意业务字段、错误 `message`/`stack`/`data`、HTTP headers（`Authorization`、`Cookie`、`X-Org-Id` 等）；
- 输入框/textarea/contenteditable 的值、选区、剪贴板；键盘字符/键码/是否输入；输入法/组合事件；鼠标/指针轨迹、坐标、速度、按钮；
- 聊天正文、提示词、文件内容/路径/名称、收件箱主题/正文/摘要、邮件正文/收件人、审计内容、AI 会话/run/approval、任务标题/描述/ID 明文、分享 token/密码、用户邮箱/昵称/账号/组织名；
- Token/JWT/API Key/密码/cookie/session、`route.query`/`hash`/动态 `params` 实际值、DOM 文本/属性/布局/几何、截图/canvas 数据；
- 上述敏感内容也不得写入 localStorage/IndexedDB、日志、事件 ring 或本报告/测试输出。

### 5.5 桥接行为细节：关联 ID、耗时、错误分类与重复触发

- **started / succeeded / failed 时序**：
  - `started`：仅在白名单匹配（7.2 仅 `POST /api/jobs/:id/run`）且 observer 处于 active 时、调用实际 API 前同步发出；未匹配直接 return（不创建 requestId、不订阅、不包装）；
  - `succeeded`：与现有 `apiCall` 成功判定一致（`resp.ok` 且 JSON 信封 `body.code === 0`），不二次消费响应正文；`status` 为真实 HTTP 状态码（无法获取时为 `0`）；
  - `failed`：捕获既有异常后分类、发出 `failed` 并**原样重抛同一 Error 对象**（不修改 `err`、不吞掉、不改变 401 跳转语义）。
- **关联 ID（`requestId`）约束**：
  - 仅对白名单动作创建；非白名单调用不生成 ID、不发事件、不进入等待表。
  - 格式固定 `^biz-[1-9][0-9]*$`，内容 `biz-<n>`，`n` 由 `BusinessBridge` 模块实例内单调计数器从 1 递增（`uint64` 安全整数范围，超界不复位，最长 32 字符）；**禁止**使用时间戳、随机数、job ID、URL/path、用户 ID、会话 ID、数据库 ID 或任何业务数据。
  - 只用于同一次包装调用的 `started → succeeded/failed` 关联；同一调用的 started 与 terminal **必须携带完全相同的 requestId**；一次白名单调用最多 1 条 started、最多 1 条 terminal；不同调用（包括同一 API 连续/并发重复触发）必须使用不同 requestId，不合并、不重试、不跨调用复用；不持久化、不跨标签、不写入 localStorage/日志。
  - 不保留请求/响应/错误对象：包装函数局部只持有 `requestId`、`actionKey`、静态 `method/routeTemplate`、单调起始时间（`monoNow()`）、observer generation；不持有 body/headers/Response/Error；若实现内部需要 pending 记录，只允许存原始标量并保证 stop/dispose 清空，禁止缓存任何业务内容。
  - 终态发送前校验 `observer` 仍为同一代且 active；若期间功能开关关闭、Runtime pause/destroy、路由变为不合格或 observer 被注销：**静默丢弃 terminal，不补发、不缓存**；丢弃不影响原 Promise 的返回值/错误与业务时序。
- **耗时（`durationMs`）约束**：
  - 起始点：`started` 发出/实际 API 调用前立刻取单调时钟 `monoNow()`（生产 `performance.now()`，测试注入 fake monotonic clock；**禁止降级为 `Date.now()` 或用墙钟差值**）；
  - 结束点：Promise settle（成功校验完成或异常进入 failed 分类）后立刻取 `monoNow()`；同步抛错同样计算；
  - 计算：`Math.max(0, Math.round(endMono - startMono))`，结果必须是 `Number.isSafeInteger` 的有限非负整数；若采样不可用/NaN/Infinity/负数则归一化为 `0`；禁止用秒/浮点/字符串/墙钟时间戳；
  - 系统时间在请求期间向前/向后跳变不影响 `durationMs`；`timestamp` 仍分别取 started/failed 事件发出时刻的 Unix 毫秒墙钟 `Math.trunc(wallNow())`。
  - 仅用于同一调用 started 到 terminal，无统计聚合、不持久化。
- **错误分类（`errorCategory`）确定性规则**：
  - 只允许枚举：`auth | validation | network | server | cancelled | unknown`；分类仅可读取 `error.name`（仅用于识别 `AbortError`/`TypeError`）与数值型 `status`/`code`；**绝不读取** `error.message`、`stack`、`data`、`cause`、响应正文或服务端 `msg`。
  - 判定优先级固定（先命中先返回）：
    1. `cancelled`：`error.name === 'AbortError'` 或调用 signal 已 `aborted`（主动取消优先于一切）；
    2. 有 HTTP 状态码时：`401/403` → `auth`；`400/409/422`（及其他明确 4xx 业务校验状态）→ `validation`；`>=500` → `server`；其余 4xx 未明确映射 → `validation`；
    3. 无有效 HTTP 状态码（`status` 缺失或 `0`）且 `error.name === 'TypeError'` → `network`；
    4. 无 HTTP 状态码但存在数值型业务 `code`（仅当数值可判定）：`401/403` 或 `401xx/403xx` → `auth`；`400xx/409xx/422xx` 等 4xx 业务校验码 → `validation`；`5xx/5xxxx` → `server`；无法分类 → `unknown`；
    5. 其他 → `unknown`。
  - `status` 最终写入载荷前必须落在 `0–599` 整数范围，否则归一化为 `0`；任何读取属性抛错/未知结构统一归为 `unknown`，分类逻辑异常不得影响原错误重抛。
- **重复触发与事件关联**：
  - 一次 API 调用只发出 1 对 started/terminal；调用方重试视为新的调用、使用新的 requestId；桥接自身不重试、不补发、不去重合并。
  - 每次触发两个安全 CustomEvent 各产生 1 条 `business:ui-signal`（无 requestId、不去重/不节流合并；连续两次派发产生两条独立事件，但监听器只注册一次，不能因重复初始化/重复 start 导致一次派发产生多条事件）。
  - `business:ui-signal` 与 `business:action-*` 无关联关系，不互相推断/补全；禁止把 CustomEvent 触发映射为 `job.run` 或反之。
- **并发/异常隔离**：每次调用独立 requestId；`emit` 及 observer 调用包裹 try/catch，桥接异常不影响业务返回值/错误/时序；若 `businessEvents` 在执行中关闭，已开始调用静默结束（不发 terminal），不缓存敏感数据。
- **无全量监听**：不修改 `window.fetch`、`XMLHttpRequest.prototype.open/send`、`navigator.sendBeacon`；不使用 `PerformanceObserver`/DevTools；7.2 只改平台 `apiCall` 与新增 `businessBridge`，不修改 `api/tasks.ts`。

---

## 6. 功能开关的数据结构与默认值

### 6.1 设计目标

- 所有新增能力默认关闭；现有桌宠基础功能（显示/漫游/拖拽/菜单/本地规则/`aiEnabled` 行为 AI）不被新开关影响；关闭一个开关不破坏/暂停其他独立功能或 Runtime 基础。
- 开关状态与 Runtime 生命周期绑定但**不等同于** Runtime 运行状态：Runtime `running` 是基础前提；开关决定某能力模块是否挂载/运行；Runtime `paused/destroyed` 时不论开关如何都不工作。
- 不新增复杂设置页面；不接入真实 AI 新能力；不修改现有 `wb-pet-settings` 字段默认/语义/测试约定。

### 6.2 数据结构与默认值（设计稿）

```ts
// 拟新增 frontend/src/living-pet/runtime/FeatureFlags.ts（设计稿，本阶段未创建）
export const PET_FEATURE_STORAGE_KEY = 'wb-pet-feature-flags'
export const PET_FEATURE_FLAGS_VERSION = 1 as const

export const PET_FEATURE_KEYS = ['activity', 'businessEvents'] as const
export type PetFeatureKey = (typeof PET_FEATURE_KEYS)[number]

export type PetFeatureFlagMap = Record<PetFeatureKey, boolean>

export interface PetFeatureFlagsState {
  readonly version: typeof PET_FEATURE_FLAGS_VERSION
  readonly flags: PetFeatureFlagMap
}

export const DEFAULT_PET_FEATURE_FLAGS: Readonly<PetFeatureFlagsState> = Object.freeze({
  version: PET_FEATURE_FLAGS_VERSION,
  flags: Object.freeze({
    activity: false,        // 用户活跃/空闲感知（阶段 7.2）
    businessEvents: false,  // 白名单业务事件桥（阶段 7.2）
  }),
})
```

- **扩展规则**：后续阶段（世界几何、情绪、聊天、建议、恶作剧、Care、Action Gateway、长期记忆）每引入一项能力时，经评审在 `PET_FEATURE_KEYS` 追加独立 key 并默认 `false`；本阶段不提前创建对应模块、设置 UI 或运行逻辑。
- **独立持久化键**：拟使用 `wb-pet-feature-flags`，与 `wb-pet-settings` 分离：
  - 现有 `PetLayer.vue` 设置解析/保存/65 回归无需修改 `PetSettings` 类型（只读取 `wb-pet-settings` 的 5 个旧字段）；避免把大量实验开关塞入现有设置结构导致旧测试/旧备份迁移风险。
  - 文件写入内容仅形如 `{"version":1,"flags":{"activity":true,"businessEvents":false}}`；只保存布尔偏好，不含任何用户/业务/活动内容；不写 IndexedDB/网络。
  - 读取校验：缺失/JSON 异常/版本不符/字段非布尔/未知 key → 对应值回落 `false`；只接受顶层白名单 key；写入捕获 localStorage 异常（隐私模式/配额）并退回内存默认 false。
- 现有 `wb-pet-settings.aiEnabled` 继续作为行为 AI 开关默认 false，不被新 flags 替代或覆盖；`wb-pet-settings.enabled` 继续只控制桌宠宿主显示/基础开关。
- 跨标签/多设备：开关是单标签内存 + 本机 localStorage 偏好（如现有桌宠设置），不实现 BroadcastChannel 同步（阶段 17）；其他标签重载后读取；不涉及用户业务数据同步。

### 6.3 开关状态与 Runtime 生命周期关系

| 场景 | Runtime 状态 | flags 读取/模块状态 | 事件/清理 |
|---|---|---|---|
| 应用首次加载 | Host 创建，`created→running` | 读取 flags（默认全 false）；`activity/businessEvents` 不挂载监听/timer/observer | 不产生新事件；只保留 7.1 基础 Runtime/RouteObserver |
| 开关从 false→true | `running` 且路由合格（`activity` 还要求文档可见/Adapter 资格；`businessEvents` 要求 V1 路由合格） | `FeatureFlags.setFlag` 持久化 → 发 `runtime:feature-changed`；Runtime 幂等调用对应模块 start/attach，按资格懒挂载 | 仅该模块开始监听/上报；其他模块不受影响；重复设置相同值不重复发事件 |
| 开关从 true→false | 任意 | 发 `runtime:feature-changed`；对应模块立即走停止级清理（`abort` 全部 DOM 监听、清 timer、退订全部模块 EventBus 订阅、注销 observer、移除 CustomEvent 监听、清除节流/空闲/等待状态） | 其他模块继续；Runtime/RouteObserver/EventBus 仍在 running；不再产生对应事件 |
| Runtime `pause()` | `paused` | 所有已挂载能力模块暂停并卸载全部 DOM 监听/timer/observer/模块订阅；保留 flags 值 | 发 `runtime:paused`（已有 7.1）；不丢用户设置；恢复后按 flags 重新评估挂载 |
| Runtime `resume()` | `paused→running` | 重新读取/评估当前资格与 flags；合格则重新订阅并懒挂载/恢复模块；否则保持 inactive | 发 `runtime:resumed`（已有 7.1）；不重复创建 Runtime/模块/监听器 |
| Runtime `destroy()` | `destroyed` | 销毁所有模块（监听/timer/observer/订阅/等待表全清，幂等 dispose）；清空事件监听；Host 释放并置空 | 发 `runtime:destroyed`（已有）；无残留 timer/listener/observer/subscription；旧回调 generation 失效 |
| 路由变为 `/login`、`/s/`、`/m` | 仍 `running`（被动基础设施） | `activity` 模块进入 `inactive(route-ineligible)`：移除全部 DOM 监听（含 `visibilitychange`）/timer，仅保留路由订阅等待恢复；`businessEvents` 注销 API observer、移除 2 个 CustomEvent 监听，仅保留路由订阅等待恢复；不发起业务/几何/AI 请求 | 符合 ADR-10；已发 `route:changed`；离开后无 DOM 监听/无新业务事件 |
| 文档隐藏 | 仍 `running` | `activity` 模块进入 `inactive(page-hidden)`：仅保留 `visibilitychange` 监听与路由订阅，移除 6 个输入监听并清 timer，不补发 `user:idle`；`businessEvents` 不因页面隐藏卸载（只跟 API 调用自身生命周期与路由资格） | 无高频 timer；恢复可见按 §4.4 规则发 `user:activity`/`user:returned` |
| 登出 / 切组织 | 视路由/Runtime 状态 | flags 作为本机布尔偏好像现有 `wb-pet-settings` 保留或按评审清空；活动的 Activity/Business 临时状态清空；不存任何身份/业务数据 | 路由 `/login` 会 inactive/清监听；切组织不保留任何用户级事件内容（本设计不持久化事件/ring） |
| 关闭 `activity` 时开启 `businessEvents` | `running` | `businessEvents` 独立工作；仅 Activity 模块零开销 | 不因关闭活动感知破坏业务桥；反之亦然；关闭任一不暂停核心桌宠/Runtime |

**生效条件定义**：`effectiveEnabled(feature) = runtime.state === 'running' && flags[feature] === true && V1 路由合格（含 Adapter hostVisible !== false）`。
- `activity` 额外要求 `document.visibilityState === 'visible'` 才处于 `active/idle`；隐藏时进入 `inactive(page-hidden)` 并按 §4.4 恢复；
- `businessEvents` 不依赖活动状态/文档可见性，但依赖 Runtime `running` + V1 路由合格 + 开关开启；非合格路由下 observer 注销、CustomEvent 监听移除、`apiCall` 内零开销；白名单仅 `job.run`，不包含登录/分享/AI/收件箱/文件/管理/流水线等接口。
- 关闭一个功能不会触发其他功能失效：FeatureFlags 使用独立存储键 `wb-pet-feature-flags`（version 1，默认全 false）、独立模块生命周期；任何模块挂载失败/异常只影响自身并记录 DEV 诊断（不打印敏感内容），不拖垮 Runtime/其他模块。

### 6.4 设置入口策略

- 本阶段规划**不新增设置页面、不新增复杂 UI**；开关默认关闭。
- 未来实施 7.2 时，为可用性可仅在现有 `PetLayer` 设置弹窗（`ModalShell` 内已有 `.pet-settings` 列表）增加极简“扩展能力（默认关闭）”区域，最多放 `activity`/`businessEvents` 两个 `Switch` 行（复用现有 `Switch`/UI tokens），不新增路由/页面/弹窗；若评审要求完全无 UI，则先只提供 FeatureFlags 服务与 DEV 测试注入（仅 DEV 探针/测试 helper，生产裁剪），UI 开关留待评审。不得擅自做复杂设置中心。
- 测试可通过 FeatureFlags 构造注入/DEV 探针开关（仅 DEV，生产构建必须无 hook）或 mock localStorage 进行；不改变既有 `wb-pet-settings` 测试设置行为。

---

## 7. 组件生命周期、订阅和销毁方案

### 7.1 Runtime 模块协调与重复初始化约束（拟在 7.2 实现的契约）

```ts
// 设计稿：不新增行为调度器，仅管理可选能力模块生命周期
export interface RuntimeCapabilityModule {
  readonly key: PetFeatureKey
  start(): void      // 幂等；按资格决定 attach 或保持 inactive；重复调用不得重复注册监听/订阅
  pause(): void      // 幂等；卸下全部监听/订阅/timer，保留配置与 flags
  resume(): void     // 幂等；按资格重新评估/attach
  dispose(): void    // 幂等且不可逆；彻底移除监听/timer/订阅/observer/引用
}
```

- `PetRuntimeHost` 创建（或 App 根 setup 注入）`FeatureFlags`、`ActivityObserver`、`BusinessBridge` 模块，把它们注册为 Runtime 的可选能力模块；**默认 flags 全 false 时不启动任何监听/定时器/订阅**（可实现为实例存在但 start 为 no-op 且不 attach）。
- `PetRuntime` 扩展：`start()` 后对已启用模块 start；`pause()` 调模块 pause；`resume()` 调模块 resume；`destroy()` 调模块 dispose 后发 `runtime:destroyed` 再 `events.clear()`（保持 7.1 事件顺序/幂等测试：模块 dispose 不抛错且不额外发事件）；新增 `setFeatureFlag` 通路由 FeatureFlags/Runtime 协调（先持久化 flags 并 emit `runtime:feature-changed`，再幂等调用模块 start/stop；异常隔离，模块失败不影响 Runtime/其他模块）。
- **重复初始化规则**：
  - `ensurePetRuntimeHost(router)` 是幂等单例入口：Host 已存在（`running/paused`）时直接返回同一实例，不重复创建 EventBus/RouteObserver/PetRuntime/模块，不重复订阅路由；`destroyPetRuntimeHost` 销毁后置空，之后再次 ensure 才创建全新实例（新 generation/新计数器）。
  - PetRuntime 的 `start/pause/resume/destroy` 各自幂等：已 `running` 再次 `start()` 不重复调用模块 start 使其重复挂载；模块内部还需检查 controller/timer/subscription 是否已存在，重复 start 只重新评估资格，不叠加资源。
  - 每个模块拥有 `lifecycle: 'created' | 'started' | 'paused' | 'disposed'` 与 `generation` 单调编号；每次 start/stop/pause 增加 generation；所有异步回调（Timer 回调、EventBus 回调、await 后 terminal 发送）必须先检查 `lifecycle`/`generation` 是否仍匹配，不匹配直接丢弃，防止旧实例回调污染新实例。
  - `dispose()` 后不可再 `start/resume`；只能由 Host 重建新实例。dispose 需幂等，多次调用只执行一次清理。
- Runtime 仍不控制 DOM/坐标/物理/动画，不调用 AI 模型，不处理业务权限；`PetLayer.vue` / `Pet2D.vue` / `PetAIController` 核心行为不做改动；7.2 活动观察不依赖新增 PetLayer 暴露。

### 7.2 ActivityObserver 清理机制（监听器/定时器/订阅）

- **创建**：RuntimeHost 单例创建（依赖注入 `{ events, config, now?, storage? }`；浏览器环境用 `window`/`document` 受控访问，测试可注入 fake EventTarget/假时钟）。不在组件 setup 中创建。
- **资源清单与释放方式**：
  1. `inputController: AbortController | null`：管理 6 个活动输入窗口监听（pointerdown/keydown/wheel/scroll/touchstart/focusin）；仅 `active/idle` 存在；`detachInput()` 执行 `abort()` + 置 `null`，可重复调用。
  2. `visibilityController: AbortController | null`：管理唯一 `document visibilitychange`；运行时 + 路由合格（含 `page-hidden` 恢复阶段）存在；`detachVisibility()` 同样幂等；路由不合格/停止级清理时移除。
  3. `idleTimer: ReturnType<typeof setTimeout> | null`：唯一计时器；`clearIdleTimer()` 执行 `clearTimeout` + 置 `null`；任何状态转换/停止/销毁前调用；`scheduleIdleTimer(delay)` 先 clear 再设，保证最多 1 个。
  4. `subscriptions: Set<() => void>`：EventBus `route:changed`/`page:activated`/`page:deactivated` 订阅的取消函数；`subscribeOnce(channel, handler)` 保证同 channel 不重复加入；`unsubscribeAll()` 逐个调用并清空；停止级（Runtime pause/flag off/destroy）必须清空；路由不合格时保留用于恢复。
  5. 内部标量状态：`state`、`inactiveReason`、`lastActivityAt`、`idleSince`、`lastActivityEmitAt`、`wasIdle`、`inactiveSince`、`generation`；dispose 时全部重置为初始值并置 `disposed`。
- **各场景行为（与 §4/§7.4 对齐）**：
  - **重复 start/attach**：`start()` 检查 `lifecycle`；若已 started 只调用 `evaluateEligibility()`，不重新 addEventListener；`attachInput`/`attachVisibility` 内各自检查已有 controller 则先 detach 或直接返回，确保 listener 数不增长。
  - **路由切换**：合格路由内切换不重建任何资源；进入不合格路由 `T6`：`detachInput` + `detachVisibility` + `clearIdleTimer`，保留 `subscriptions`；恢复合格路由 `T7/T8`：按文档可见性决定 attach 7 个（可见 active）或仅 visibility（隐藏 inactive），不重复订阅。
  - **页面隐藏/恢复**：隐藏 `T3`：`detachInput` + `clearIdleTimer`，**保留** `visibilityController` 与 `subscriptions`；可见 `T4`：按 §4.4 决定事件类型，`attachInput`（visibility 已在，幂等）+ 安排唯一 timer；不重复订阅/不重复注册 visibility。
  - **功能开关关闭（`activity false`）/Runtime pause**：走停止级 `T16`：`detachInput` + `detachVisibility` + `clearIdleTimer` + `unsubscribeAll()` + 清空跟踪标量 + 置 stopped/paused；保留 module 实例与 `generation` 防旧 timer 回调；重新开启/resume 时重新订阅并走 T2。
  - **Runtime destroy/模块 dispose**：`T18`：执行上述全部清理 + `disposed` 标志 + 清空所有对象引用 + 增加 generation；幂等；无 `window`/`document` 引用保留；EventBus 随后由 Runtime `clear()` 清空监听。
  - **登出/组织切换**：登出经 7.1 路由模板 `/login` 触发 T6 清理；切组织不保存任何身份/业务内容，活动状态非敏感，不需要业务 store 回调；不新增监听。
  - **错误隔离**：事件回调整体 `try/catch`，异常不影响业务/浏览器/其他监听者，不记录含事件数据的日志。
- **泄漏防线**：所有 window/document 监听只经两个 AbortController 管理；所有订阅只经 `subscriptions` Set 管理；timer 只经 `idleTimer` 单点管理；任何回调入口校验 generation；`dispose()` 后断言 DOM 监听 0、timer 0、EventBus 本模块新增订阅 0。

### 7.3 BusinessBridge / CustomEventBridge 清理机制

- **API 边界观察者**：
  - 中性模块提供极窄注册点，例如 `platform/events/businessBridge.ts` 导出 `registerBusinessActionObserver(observer | null)`；内部保存单一 observer 与 token；重复注册先替换旧 observer 并递增 generation，旧回调因 generation 不匹配自动失效；`unregisterBusinessActionObserver(token)` 只清除匹配 token 的 observer，避免误清新实例。
  - `apiCall` 只在本地检查当前是否注册 observer（null 时立即返回、零分配/零 requestId/零包装）；BusinessBridge 仅满足 `runtime running + flags.businessEvents true + V1 路由合格` 时注册 observer。
  - **路由切换**：合格→合格保持 observer 与 2 个 CustomEvent 监听，不重建；合格→不合格（`/login`、`/s/`、`/m`、`__unmatched__`、host-hidden）时注销 observer、移除 2 个 CustomEvent 监听、递增 generation（在途请求 settle 后不再发 terminal），但保留 1 个 EventBus `route:changed` 订阅等待恢复；不合格→合格时重新注册 observer 与 2 个 CustomEvent 监听（幂等一次）。
  - **页面隐藏**：不影响 `businessEvents`（业务调用本身不因页面隐藏中止/卸载）；仍只随 API 调用生命周期发出 started/terminal。
  - **功能开关关闭（`businessEvents false`）/Runtime pause**：走停止级清理：注销 observer、移除 2 个 CustomEvent 监听、退订 EventBus 路由订阅、清空计数/等待状态、generation 递增；之后不再产生任何 business 事件；再次开启/resume 时重新订阅/注册。
  - **Runtime destroy/dispose**：执行上述全部清理 + 幂等 dispose + 清空 observer/回调/引用；不保留请求/响应/错误对象；Runtime 随后 `events.clear()`。
  - **重复初始化/重复 start**：模块以 `observerRegistered`/`customListenersController` 判空保证 observer 只注册一次、CustomEvent 监听只 2 个不叠加；重复 route 事件不重复注册。
  - **等待/关联状态**：不建立包含业务对象的长生命表；包装闭包只持标量（requestId、actionKey、method/routeTemplate、起始单调时间、generation），可被 GC 随 Promise 结束回收；停止/销毁后通过 generation 丢弃 in-flight terminal；不缓存任何正文/错误/凭据。`requestId` 计数器仅保存整数，随模块实例销毁重置（仅进程内关联，不持久化）。
  - BusinessBridge 本身不订阅任何 window/document 键盘/输入事件；不修改 components/views；不直接调用业务 API；不修改 `apiCall` 返回值/抛错/401 跳转；**7.2 不实现任务写 helper，不修改 `api/tasks.ts`**。
- **现有 CustomEvent 桥（仅 2 个，且永不注册敏感事件）**：
  - 仅在 `businessEvents` 开启且 Runtime running + V1 路由合格时，通过独立 `AbortController` 或精确引用注册且仅注册：
    - `window.addEventListener('workbench:ai-open', onOpen)`
    - `window.addEventListener('aijobs:changed', onChanged)`
  - 回调不读取 `event`/`event.detail` 任何字段，仅发固定 `signalKey`（`ai-panel-opened`/`ai-jobs-changed`）+ `timestamp = Math.trunc(wallNow())`（生产 `Date.now()`，Unix 毫秒）；重复派发每次各发 1 条，不合并；事件监听异常 try/catch 吞掉不影响原监听者。
  - 关闭/暂停/路由不合格/销毁时通过 `removeEventListener`（保存同一 handler 引用）或 `AbortController.abort()` 精确移除；移除后 listener 计数为 0；恢复时重新注册一次。
  - **永不注册**：`workbench:ai-ask`、`workbench:ai-prefill`、`workbench:ai-open-session`、`aijobs:select` 及其他任何 `workbench:ai-*`/`aijobs:*` 不在白名单的事件；不读取其 detail、不改变原组件派发/监听。
- **销毁汇总与测试可观测性**：BusinessBridge dispose 注销 observer、移除 CustomEvent 监听、退订全部 EventBus、清空计数/等待标量、generation 递增；Runtime.destroy 清 EventBus；App unmount 测试断言 pointer/键盘/可见性/CustomEvent listener 0、timer 0、observer null、registry/host 单例释放；无 `window.__*` 生产残留（仅 DEV 测试钩子且卸载删除/构建裁剪）。

### 7.4 生命周期清理矩阵（要求 6 的逐场景对照）

| 场景 | Activity DOM 监听 | Activity idle timer | Activity EventBus 订阅 | Business API observer | Business CustomEvent 监听 | Business EventBus 订阅 | 幂等/状态处理 |
|---|---|---|---|---|---|---|---|
| **Runtime `destroy()` / 模块 dispose** | `input`+`visibility` 全 abort，归 0 | `clearTimeout`，置 null | 全部 `unsubscribeAll` | 注销 observer，generation++ | 移除 2 个，归 0 | 全部退订 | 模块置 `disposed`，清空引用/标量；不可再 start；Host 置空；后续 ensure 新建实例 |
| **Runtime `pause()`** | 全 abort，归 0 | 清 null | 全部退订 | 注销 observer，generation++ | 移除 2 个 | 全部退订 | 保留 flags 值；`resume()` 幂等重新订阅/挂载 |
| **路由合格→合格**（`/file→/todo`） | 不重建（active/idle 保持 7 个） | active 保持 1 个，idle 保持 0 | 保持，不重复订阅 | 保持 | 保持 2 个 | 保持 | 状态按 T9；重复 route 事件不叠加资源 |
| **进入不合格路由**（`/login` `/s/` `/m` `__unmatched__` host-hidden） | 全 abort，归 0（含 visibility） | 清 null | **保留**路由/page 订阅等待恢复（≤3） | 注销，generation++ | 移除 2 个 | **保留** route 订阅等待恢复（1） | Activity→`inactive(route-ineligible)` 保留基线、不发 `user:idle`；Business 在途 terminal 丢弃 |
| **离开不合格路由→合格** | 可见：attach 7 个；隐藏：仅 visibility 1 个 | 可见→安排 1 个；隐藏→无 | 复用已有订阅，不重复 | 重新注册一次 | 重新注册 2 个 | 复用已有订阅，不重复 | 按 T7/T8 发 `returned/activity`；不重复监听 |
| **页面隐藏** | `input` abort，**仅保留 visibility 1 个** | 清 null | 保留 | 保持（不受页面隐藏影响） | 保持 2 个 | 保持 | Activity→`inactive(page-hidden)`，保留基线，不发 `user:idle`/activity/returned |
| **页面可见恢复** | 重新 attach input，共 7 个（visibility 不重复加） | 安排唯一 1 个 | 保持，不重复 | 保持 | 保持 | 保持 | 按 §4.4/T4 发一次 `user:activity` 或 `user:returned`；重复 visible 事件幂等无重复事件 |
| **`activity` 开关 true→false** | input+visibility 全 abort，归 0 | 清 null | 全部退订 | **不受影响** | **不受影响** | **不受影响** | 清空跟踪标量；模块 stopped；重新开启走 T2，不重复订阅 |
| **`businessEvents` 开关 true→false** | **不受影响** | **不受影响** | **不受影响** | 注销，generation++ | 移除 2 个，归 0 | 全部退订 | 清空计数/等待标量；在途 terminal 静默丢弃；重新开启幂等注册 |
| **重复初始化/重复 `ensure`/重复 start/resume/set 同值** | controller 判空，不新增（上限 7） | 先 clear 再设，最多 1 | `subscribeOnce` 去重 | 单 observer + token 替换，不叠加 | controller 判空，固定 2 个 | `subscribeOnce` 去重 | Host 返回同一单例；相同 flag 值不重复发 `runtime:feature-changed`；generation 递增使旧回调失效 |
| **快速 100 次开关/路由切换/隐藏恢复** | 每个稳定态后计数 ≤7 或对应原因 0/1 | ≤1 或 0 | 每个模块订阅数不超过声明上界 | 0 或 1 | 0 或 2 | 0 或 1 | 无 timer/listener/subscription 累积增长；console error 0 |
| **destroy 后重新初始化** | 旧实例 0；新实例按资格挂载 | 旧 0；新按需 | 旧全退订；新订阅 | 旧注销；新注册 | 旧移除；新 2 个 | 旧退订；新订阅 | 旧 generation 回调全部丢弃；新 Host/模块干净创建 |

---

## 8. 隐私、安全、性能风险分析

### 8.1 风险矩阵

| 风险 | 触发面 | 严重度 | 设计缓解 | 验证方式 |
|---|---|---|---|---|
| 键盘输入/密码/表单内容泄露 | `keydown` 监听、事件参数、输入框 DOM | 高 | 回调绝不读取 `key/code/keyCode/target/repeat/input`；不监听 `input/beforeinput/keypress/keyup`；不调用 `querySelector`/不访问 input/textarea/contenteditable；只更新时间戳 | 单测在合成事件 `key`/`code`/`target`/`value` 放置 getter 陷阱，触发即失败；审查代码无 DOM 内容访问；集成测试发送含哨兵按键/输入值，断言事件/存储/诊断无哨兵 |
| 鼠标轨迹/坐标采集 | `pointermove/mousemove`、事件坐标 | 高 | 不注册 `pointermove/mousemove`；不读 `clientX/Y/screenX/Y`；不保留坐标/速度；仅离散 `pointerdown/wheel/scroll/touchstart` 时间戳 | 单测断言监听列表不含 move；事件 getter 陷阱；payload 白名单键校验拒绝 `x/y` 等额外字段 |
| 业务请求/响应内容泄露 | `apiCall`/`authFetch` 的 URL query、body、headers、响应、error | 高 | 只取 `pathname` 做白名单模板匹配；不读 `opts/json/body/headers/response.json/msg/data`；不读 `err.message/stack/data`；事件字段仅白名单枚举/数值；EventBus 精确字段守卫拒绝额外字段 | 集成测试注入唯一哨兵到 query/body/header/响应/错误对象，逐项断言任何事件 JSON、DEV 记录与 localStorage 无哨兵；检查桥代码无这些字段读取 |
| 全局网络监听/影响业务 | monkeypatch fetch/XHR/DevTools | 高 | 明确禁止；只在项目自有 `apiCall` 上对白名单 `job.run` 调中性函数；桥内异常全吞且不改返回值/抛错/401 跳转 | 测试对 `window.fetch`/`XMLHttpRequest.prototype` 打桩计数不变；API 成功 data/失败 Error/401 跳转行为与未开启桥时逐项对比 |
| 现有 CustomEvent 敏感 detail 泄露 | `workbench:ai-ask/prefill/open-session`、`aijobs:select` | 高 | 不注册这些事件；只桥 2 个无 detail 事件且回调不接触 event 对象；原事件/监听器保持不动 | 单测发送带哨兵 detail 的排除事件，断言 0 新事件且 handler 未被调用/detail getter 未触发；源码检查监听列表仅 2 个 |
| 身份/组织/管理/收件箱/文件/聊天/审计/邮件/分享/流水线数据进入桌宠 | 白名单遗漏或宽泛前缀匹配 | 高 | 白名单精确 method+静态模板、默认无 fallback 事件；永久排除清单覆盖全部敏感前缀/API；不读取列表/详情/导出/SSE；V1 不合格路由不启用 observer | 逐模块非白名单调用测试（尤其 `/api/ai/chat`、`/api/inbox/...`、`/api/file...`、`/api/admin/...`、`/api/audit...`、`/api/mail...`、`/api/share...`、`/api/pipeline...`）断言 0 事件 |
| 高频性能/内存/耗电 | 每输入 emit/timer churn、监听过多、每页监听 | 中 | 仅功能开启且合格时一个 observer 单例；≤7 个离散 passive 监听（无 move/keyup）；活动 emit 节流 5s 且无定时器；仅 1 个 idle setTimeout；无轮询/rAF/observer；无事件缓存/ring；关闭→监听 0/timer 0 | 单测 fake timers 断言 timer 数 ≤1、每事件无 timer 重建、emit 次数受限；浏览器测试监听器计数、toggle/route 快速切换后稳定、销毁后 listener/timer 0 |
| 事件总线循环引用/监听泄漏 | observer/模块互持、重复 start/toggle | 中 | 模块只持有 events 引用与取消函数；EventBus 不反向引用模块；单例 host；start/stop 幂等；destroy abort/cleanup + events.clear | 复跑 7.1 泄漏断言 + 7.2 toggle 100 次/路由快速切换/App unmount 后 listener/timer 0、host/registry null；无未清理闭包 |
| 业务桥影响 API 错误/时序 | try/catch 改写、await 包装挂起 | 中 | 原 Promise 行为保持；started 同步发出但 emit 被异常隔离；terminal 在 finally 风格却重新抛原错误；不消费 Response body；不重试 | 回归单元测试成功/失败/网络/取消返回值与错误引用同一对象/时序；加载延迟用桩验证不额外 await body |
| 路由/privacy 脱敏遗漏 | query/params/实际路径进入 payload | 高 | 复用 7.1 `sanitizeRouteDescriptor` 与安全模板；新事件 routeTemplate 只取静态表；`requestId` 单调编号；不把原始 `url`/`err` 放入 payload；EventBus 校验白名单/长度 | 单测 + 真实 App UI 探针含 token/query 哨兵；payload key/长度断言；EventBus 拒绝额外字段测试 |
| V1 范围越界（`/login`、`/s/`、`/m`） | Runtime/Activity/Business 在非登录/公共分享/移动页运行 | 中 | Activity 资格检查安全模板并 detach；Business observer 仅在合格路由注册；默认 flags false；不产生网络/几何/AI/Overlay；不改 PetLayer hostVisible | 真实 App 路由测试 `/login`、`/s/TOKEN?password=...`、`/m`（或直接路由资格单测）断言 activity 监听 0、无 user/business 事件、无新请求；7.1 范围回归 |
| 开关失效/互相破坏/默认开启 | 解析错误、默认 true、关闭某模块暂停 Runtime | 高 | 独立存储键 + 缺省/非法回退 false；严格只接受布尔白名单；Runtime/模块生命周期分离；开关只控制自己的模块；现有 `wb-pet-settings` 不改 | 单测缺失/损坏/未知字段/默认加载全 false；toggle 关闭 A 断言 B 继续正常；关闭 A 后核心 65/31 回归；生产构建无默认 true |
| DEV 测试探针泄漏/构建污染 | 新 hook/测试代码进入生产 | 中 | 沿用 `import.meta.env.DEV` 门控、App 卸载删除；不持久化敏感数据；测试只 /tmp；新增源码不引用测试产物 | `pnpm build` 后 dist 搜索新 DEV hook/枚举/测试字符串命中 0；生产隔离检查；源码检查仅有 DEV 门控 |

### 8.2 性能预算（建议后续验收指标）

- 默认（flags 全 false）：新增活动/业务模块监听 0、timer 0、observer 0、网络请求 0、DOM 读取 0；Runtime 原有 7.1 基础不变。
- 开启 `activity` 且合格 PC 路由：window/document 监听 ≤ 7（6 个活动输入监听归 `inputController`，1 个 visibilitychange 归 `visibilityController`；`active/idle` 时 7，`page-hidden` 时仅 1，路由不合格/停止级时 0）；idle `setTimeout` ≤ 1；无 `setInterval`/`requestAnimationFrame`/`MutationObserver`；活动回调 O(1)，`user:activity` 最多 1 条/5s；事件对象 ≤ 数十字节；无数组/ring 增长。
- 开启 `businessEvents`：每次白名单请求最多 2 条事件（started + terminal），非白名单 0 条；事件路径 O(1) 正则表匹配（可预编译静态表）；无 observer 时 `apiCall` 只做一次布尔/函数空判断；无网络额外开销，不读响应正文。
- 快速 100 次 switch/route 切换后：监听器计数回到预期上限、timer ≤1、事件监听不增长；App unmount 后全部归 0、Host/Registry null；无未处理异常/Console Error。

---

## 9. 完整测试计划

> 本节为阶段 7.2 后续实施时的测试计划（本次仅设计，不编写测试/不修改业务代码）。

### 9.1 评审必测项覆盖矩阵

| # | 评审必测项 | 覆盖用例 | 必须断言的关键点 |
|---|---|---|---|
| 1 | **页面隐藏和恢复** | ActivityObserver visibility 单测（双 fake 时钟：wall+mono）+ 真实 UI 集成 | `active`/`idle` 隐藏→`inactive(page-hidden)`：6 个输入监听移除、idle timer 清空、**仅保留 1 个 `visibilitychange`**、路由订阅保留、**`lastActivityAt` 最后有效活动单调基准原样保留**、不发 `user:idle`/`user:activity`/`user:returned`；恢复时统一 `totalIdleMs = max(0, round(monoNow()-lastActivityAt))`，若 `wasIdle` 或 `totalIdleMs >= idleAfterMs` 发 `user:returned(activityKind:'visibility', idleMs=totalIdleMs, timestamp=wallNow())`，否则发 `user:activity(timestamp=wallNow())`；**必测四场景**：① **隐藏前已 idle、隐藏短于阈值**：最后活动 t=0、t=60s 进入 idle、t=70s 隐藏、t=75s 恢复（隐藏 5s<60s）→ `user:returned.idleMs≈75000`（总空闲 75s，明确断言 ≠5000 隐藏时长、≠15000 `now-idleSince`）；② **隐藏前 active、隐藏超过阈值**：最后活动 t=0、t=10s 隐藏、t=80s 恢复（隐藏 70s>60s）→ `user:returned.idleMs≈80000`（总空闲 80s，≠70000 `awayMs`）；③ **隐藏期间系统时间变化**：单调时钟推进 80s，墙钟向前/向后跳变任意值 → `idleMs≈80000` 不受影响，`timestamp` 为恢复时刻当前 Unix 毫秒墙钟；④ **恢复时资格已不满足**（flag off/Runtime paused/路由不合格）→ 保持 `inactive` 不发任何 user 事件，按原因清理并保留/清除基线符合 §7；另测 active 隐藏总空闲仍不足阈值时发 `user:activity(visibility)`；重复 hidden/visible 不重复注册/发事件 |
| 2 | **不合格路由进入与离开** | ActivityObserver 路由单测 + BusinessBridge 路由单测 + UI 集成 | 进入 `/login`、`/s/:token`、`/m`、`/__unmatched__`、Adapter `hostVisible=false`：`active/idle→inactive` 且 0 个 DOM 监听、timer=0、Activity 保留路由订阅与 `lastActivityAt`、不发 `user:idle`；Business observer 注销、2 个 CustomEvent 监听移除、保留 route 订阅；在途 terminal 丢弃；离开回到合格路由且可见：Activity 以 `totalIdleMs = round(monoNow()-lastActivityAt)`（最后有效活动起算）判定并保留/重置基线，按阈值发 `user:activity/page` 或 `user:returned/page(idleMs=totalIdleMs)`，Business 重新注册 1 次且 CustomEvent 仍仅 2 个；路由离开再进入不重复订阅；`page:deactivated` 合格页切换不误判 inactive；恢复时文档隐藏则 stay inactive(page-hidden) 仅保留 visibility 监听 |
| 3 | **active / idle / inactive 状态转换** | ActivityObserver fake clock 状态机单测（双 fake 时钟 wall+mono，T1–T18 全表） | 初始 inactive；T2 首次 active 发 `user:activity('page', timestamp=wallNow())`；T10 活动节流 5s（`monoNow` 差值）；T11 timer 到期仅一次 `user:idle(idleMs=round(monoNow()-lastActivityAt), timestamp=wallNow())`；T12 期间活动后到期重排单 timer；T13 idle 接收信号→`user:returned(idleMs=round(monoNow()-lastActivityAt), timestamp=wallNow())`（从最后一次有效活动起算，不是 `now-idleSince`）且不重复补发 activity；T3/T4/T6/T7/T8 隐藏/路由转换保留最后活动基准；T16/T18 stop/pause/toggle off/destroy 清空跟踪；每状态 DOM 监听数、timer 数、`inactive` 不发 `user:idle`、`idleMs` 单调派生、`timestamp` Unix 毫秒等不变量 |
| 4 | **功能开关独立启停** | FeatureFlags 单测 + Runtime 模块整合单测 + UI 集成 | 存储键固定 `wb-pet-feature-flags`、version=1、默认 `activity=false`、`businessEvents=false`；仅开 A 只挂 A 资源；关闭 A 只清理 A（DOM/timer/订阅/observer 归 0 或对应清理）且 B 继续正常产生事件/保持监听；再开 A 恢复且不重复资源；互不改写对方 flag、不影响 `wb-pet-settings`/核心桌宠/Runtime；`runtime:feature-changed` 仅在值变化时发 |
| 5 | **Runtime 重复初始化与销毁** | RuntimeHost/PetRuntime 整合单测 + UI 集成 | 连续调用 `ensurePetRuntimeHost`/`ensure` 多次返回同一实例，DOM 监听、timer、EventBus listenerCount、CustomEvent 监听、observer 数量不增长；重复 `start/resume`、重复设置同值 flag 幂等；`destroyPetRuntimeHost`/`destroy()` 幂等，销毁后 DOM 监听 0、timer 0、模块 EventBus 订阅 0、observer null、host/registry null；销毁后再次 ensure 创建干净新实例可正常工作；旧实例 timer/回调/generation 不污染新实例 |
| 6 | **业务事件重复触发和事件关联** | BusinessBridge 单测（双 fake 时钟：wall+mono）+ CustomEvent 桥单测 + UI 集成 | 一次 `POST /api/jobs/:id/run` 产生 1 条 started + 1 条 succeeded/failed，两者 `requestId` 相同且匹配 `^biz-[1-9][0-9]*$`；同一接口连续/并发重复调用产生不同 `requestId` 且各自成对；每次调用不重试、不重复 terminal；关闭 observer/feature off/路由不合格/销毁后在途调用不再发 terminal；重复派发 `workbench:ai-open`/`aijobs:changed` 各次各产生 1 条独立 `business:ui-signal`，且重复初始化不会导致单次派发产生多条；`timestamp` 为 Unix 毫秒墙钟；`durationMs` 由 `monoNow()` 差值派生非负整数，**请求期间墙钟向前/向后跳变不影响 `durationMs`**；错误分类 6 枚举全覆盖且优先级确定 |
| 7 | **敏感字段哨兵测试** | EventBus/FeatureFlags/Activity/Business/UI 全链路哨兵测试 | 在 URL query/hash、真实 job ID、请求 body/FormData、headers（Authorization/Cookie/X-Org-Id）、响应 `data/msg`、错误 `message/stack/data/cause`、键值/输入框 value、坐标/touches、文件路径/名称、任务/聊天/收件箱文本、路由 query/params 注入唯一哨兵；断言所有新增事件 payload JSON/序列化字符串、DEV 诊断、localStorage、console、错误日志中哨兵命中 0；EventBus 拒绝含敏感/额外字段（`body/response/error/message/token/path/fileName/content/input/value/key/x/y`）的事件且不派发；任何 payload 不引用原始 Error/Response/Request 对象 |
| 8 | **敏感 CustomEvent 永远不被注册监听** | CustomEvent 桥单测 + Runtime 生命周期集成 | 对 `window.addEventListener`/`removeEventListener` 打探针，遍历默认、开启 `businessEvents`、路由切换、页面隐藏/恢复、开关切换、重复初始化、销毁全周期：断言从未以 `workbench:ai-ask`、`workbench:ai-prefill`、`workbench:ai-open-session`、`aijobs:select` 或其他非白名单事件名调用 `addEventListener`；只允许且最多注册 `workbench:ai-open` 与 `aijobs:changed`；用带 getter 陷阱的 detail 派发这 4 个排除事件，断言 0 条新事件且 detail getter 从未触发、原 AI 面板/侧栏原有监听行为不受影响 |
| 9 | **监听器、定时器、订阅泄漏检测** | 全模块泄漏单测 + UI 集成 | 基准计数后执行 100 次开关/路由切换/隐藏恢复/pause-resume/重复 init：稳定态 DOM 监听 ≤7（active/idle）、page-hidden 为 1、route-ineligible/flag-off/paused/destroyed 为 0；idle timer ≤1 或 0；EventBus `listenerCount` 与各模块订阅数不增长；Business observer 0 或 1；CustomEvent 监听 0 或 2；`dispose` 后全部归 0/空、host/registry null、listener/subscription 集合为空；无未处理异常/console error；无 timer 累积（setTimeout 创建数约等于 clearTimeout+到期数） |

### 9.2 新增独立测试（拟用现有 Vite/CDP 浏览器测试方式，不新增测试依赖）

| 测试集 | 覆盖点（断言） | 关键负向/隐私测试 |
|---|---|---|
| EventBus 扩展单测 | 新 8 事件类型常量/泛型；`on/off/emit/unsubscribe`；重复订阅防护；监听器异常隔离；clear；**7.1 旧 7 事件名称/载荷完全不变**；新事件 colon 命名 + 扁平载荷 + 精确键校验通过；`requestId` 正则、`routeTemplate` 静态白名单、`durationMs/idleMs` 非负整数、`status` 0–599、非法枚举拒绝 | 额外字段/敏感键（`body/response/error/message/token/credential/path/fileName/content/input/value/key/code/x/y`）被拒绝不派发；非法枚举/长度/负时间/NaN/Infinity 被拒绝；旧载荷形状回归 |
| FeatureFlags 单测 | 独立键 `wb-pet-feature-flags`、`version=1`、默认 `activity=false`/`businessEvents=false`；缺失/损坏/错误版本/未知 key/非布尔值回落 false；legacy `wb-pet-settings` 未改动；setFlag 持久化内容仅 `{version:1,flags:{activity,businessEvents}}` 与 `runtime:feature-changed` 精确载荷；重复设置相同值不重复发事件；storage 异常安全回落 | 写入内容仅布尔；无 token/业务/事件内容；未知 key 不接受；独立开关互不影响；关闭不修改其他 flag/核心设置 |
| ActivityObserver 单测（双 fake 时钟 wall+mono + fake EventTarget/DOM stub + fake timers） | 覆盖 §9.1 第 1、3 项全部状态转换与不变量：三态定义/转换、隐藏与恢复（`visibilitychange` 保留/事件类型/`idleMs` **从最后一次有效活动起算的总空闲时长**）、**四个边界场景（隐藏前 idle + 隐藏短于阈值；隐藏前 active + 隐藏超阈值；隐藏期间墙钟跳变；恢复时资格不满足）**、隐藏期间保留 `lastActivityAt` 基准、不合格路由进入/离开（含文档隐藏恢复）、KeepAlive 正常页切换、活动节流、单 timer、双 start 幂等、pause/resume/toggle off/destroy 清理与 generation 防旧回调；`timestamp` 取自 fake wall Unix ms，`idleMs` 取自 fake mono 差值，改 wall 不影响 mono 结果 | 事件回调不读取 `event.key/code/keyCode/target/clientX/Y/touches`（getter 陷阱）；不监听 pointermove/mousemove/keyup/keypress；不调用 DOM 查询/输入读取；payload 精确键且无哨兵；无 `setInterval`/rAF；监听/timer 计数按 §7.4 矩阵；关闭后监听=0/timer=0/订阅=0；断言未使用 `Date.now()` 直接计算 `idleMs` |
| BusinessBridge 单测（fake apiCall + 双 fake 时钟 wall+mono） | 唯一白名单 `POST /api/jobs/:id/run` → `job.run`（pathname 精确匹配，不匹配 query/ID 实际值）；started/succeeded/failed 成对且 requestId 单调唯一匹配 `biz-n`；`status/durationMs/errorCategory` 约束与 6 类优先级；success 返回 data 原样、failure 重抛原 Error 对象且 401 跳转语义不变；事件桥抛错不影响 API；非白名单（含全部 `/api/tasks*`、AI/收件箱/文件/管理/审计/邮件/分享/流水线/认证）0 事件；关闭 observer/路由不合格在途 terminal 丢弃；关闭 observer 后 0 开销/0 事件；duration 取整/负值/NaN 归一化 0；**`durationMs` 仅用 fake mono 差值，请求期间 fake wall 前跳/回拨不影响 durationMs，事件 timestamp 反映当时 wall Unix ms** | 哨兵置于 URL query/hash、job id、JSON body/FormData、headers（Authorization/Cookie/X-Org-Id）、response JSON `data/msg`、error `message/data/stack/cause`；断言事件 JSON/内部状态无任何哨兵；不读取响应正文/错误文本；不修改 window.fetch/XHR；SSE/下载/auth 原始 fetch 不上报；反复触发同 API 每次独立 requestId 不串关联；断言未使用 `Date.now()` 计算 durationMs |
| Existing CustomEvent 桥单测/集成 | 仅 `workbench:ai-open`/`aijobs:changed` 开启桥后各发 1 条 `business:ui-signal`（事件无 detail）；回调不读取 event/detail（getter 陷阱）；重复派发每次各 1 条；关闭/暂停/路由不合格/销毁后不再响应；恢复后重新注册仍仅 2 个监听；不修改原派发/监听 | 发送 `workbench:ai-ask`（含 files/question 哨兵）、`workbench:ai-prefill`（text 哨兵）、`workbench:ai-open-session`（id 哨兵）、`aijobs:select`（id 哨兵）：断言 `addEventListener` 从未注册这些事件名、0 新事件、detail 未读取、原 AI 面板/侧栏行为不受影响 |
| Runtime 模块整合单测 | 覆盖 §9.1 第 4、5 项：flags 默认关闭模块无监听；开启 A 只挂 A；关闭 A 不影响 B 与 Runtime/RouteObserver/7.1 事件；Runtime pause 卸载模块全部监听/timer/订阅/observer，resume 按 flag/资格重建；destroy 清空全部并幂等；重复 ensure/start/pause/resume/toggle/set 同值幂等且资源不增长；Host 单例不重复；destroy 后重建新实例干净、旧回调失效 | listener/timer/subscription 计数；事件监听器异常不影响其他监听者；异常模块不影响其他模块；所有清理后无残留引用 |
| 真实 App UI 集成测试（Vite+CDP，mock 业务 API） | 默认加载 flags 全 false：无新事件/无活动监听/无新增 timer/无 Console Error；通过 DEV/测试开关打开 activity：合成 pointerdown/keydown/wheel/focus 产生安全 `user:activity`（无键值/坐标）；隐藏/恢复（短/长/隐藏前 idle）、路由 `/file→/todo→/file`、`/login`、`/s/TOKEN?password=`、`/m` 进入与离开；打开 businessEvents：真实 `apiCall` 调 mock `/api/jobs/123/run` 产生 started/succeeded/failed（无任务写 helper）；调用 `/api/tasks/*` 与排除前缀 API 0 事件；派发 2 个安全/4 个排除 CustomEvent 验证；开关独立启停、Runtime 重复初始化与销毁、快速 toggle 后稳定、App unmount 后监听/timer/observer/subscription/dev hook 清理 | 控制台/异常 0；事件 payload JSON 不含 URL query/token/密码/输入/响应哨兵；无全局 fetch/XHR 篡改；无新网络请求；无 DOM 读取；DEV hook 生产构建裁剪 |
| 回归测试套件 | 原有 65 项桌宠回归；Mock 纯逻辑 55；Mock UI 31；真实 Provider 33；Provider UI 7；UI Token；`vue-tsc --noEmit`；`pnpm build`；生产 dist 隔离检查（无 `__petRuntime`/新 DEV feature hook/Mock/测试页/3D/外部素材，`/api/pet/think` 保留） | 所有回归必须真实执行并记录；生产隔离搜索新增 DEV hook 字符串命中 0；`wb-pet-settings` 旧字段/默认值/`aiEnabled` 行为不变；7.1 现有 7 事件兼容测试不退化 |

### 9.3 测试方法与边界

- 所有新事件构造使用唯一哨兵字符串（如 `SENTINEL_QUERY_...`、`SENTINEL_BODY_...`）贯穿请求/响应/异常/输入/路由 query/headers/文件名，断言事件 JSON、DEV 诊断、localStorage 与 Console 输出均不出现；同时验证 EventBus 拒绝额外字段。
- 使用注入双 fake clock（`wallNow` Unix 毫秒 + `monoNow` 单调毫秒）与 fake EventTarget 单测避免真实等待 60s；真实 UI 测试可缩短配置（仅测试注入，不改生产默认）或验证初始/活动/隐藏状态而不等待 60s；空闲阈值核心逻辑由 fake timer 精确验证。每个涉及时间的用例都需分别断言事件 `timestamp`（wall Unix ms）与 `idleMs`/`durationMs`（mono 差值），并通过单独拨动 wall 时钟验证后者不变、前者变化。
- `window.fetch`/`XMLHttpRequest` 打桩计数断言未被替换/调用额外；API 行为对比测试（开启 vs 关闭桥）：返回值、错误对象引用、错误信息、状态码、401 跳转调用次数一致。
- 监听泄漏测试：记录 `window.addEventListener/removeEventListener` 与 `document` 计数、EventBus `listenerCount`、timer 计数、observer 注册数、CustomEvent 名称记录；运行 100 次开关/路由/pause-resume/隐藏恢复/重复初始化后不增长；销毁后归零；同时验证排除的 4 个敏感 CustomEvent 名称从未出现在 `addEventListener` 调用记录中。
- 不引入新测试依赖；测试脚本沿用 `/tmp` CDP 方式（与 7.1/6 一致），新模块的独立单测通过 Vite 动态导入纯 TS 执行；本阶段不实际执行上述新测试（仅设计）。

### 9.4 验收前必须执行命令（规划）

```bash
# 后续实施时（示意）
go test -tags sqlite_fts5 ./internal/server ...   # 若未改 Go，可不重复或仅回归（本阶段禁止改 Go）
# 浏览器中执行阶段 7.2 独立单测/UI 测试 + 既有 65/55/31/33/7 回归脚本
cd frontend && node scripts/check-ui-tokens.mjs
cd frontend && ./node_modules/.bin/vue-tsc --noEmit
cd frontend && pnpm build
# dist 隔离检查 + 新 DEV hook 搜索
```

---

## 10. 分步骤实施计划和验收标准

### 10.1 评审已锁定决策与实施前确认项

**评审已锁定（本版已按此修订，不再变更）：**

1. 7.1 现有 7 个事件名称/载荷完全保留；新增事件继续 colon 命名 + 扁平载荷，不引入全局信封。
2. 三态定义为 `inactive / active / idle`；页面隐藏进入 `inactive(page-hidden)` 且仅保留 `visibilitychange`，恢复按离开/空闲阈值发 `user:activity` 或 `user:returned`；不合格路由进入 `inactive(route-ineligible)` 清理 DOM 监听但保留路由订阅（详见 §4、§7.4）。
3. 第一批业务事件白名单只保留 `job.run`；`task.create/update/skip/delete` 全部暂缓，不定义、不包装、不上报。
4. 功能开关独立存储键 `wb-pet-feature-flags`、版本 1、`activity` 与 `businessEvents` 默认 `false`。
5. CustomEvent 桥仅允许两个无 detail 事件 `workbench:ai-open` 与 `aijobs:changed`；敏感事件永不注册监听。
6. 全部新增事件采用 §3.4 精确字段白名单；禁止请求/响应正文、原始错误、凭据、文件路径、用户输入及敏感业务数据。
7. 统一时间口径：`timestamp` 使用 Unix 毫秒墙钟；`idleMs`/`durationMs` 仅使用单调时钟；`user:returned.idleMs` 必须为最后一次有效用户活动到恢复时刻的总空闲时长（禁止 `awayMs`/`now-idleSince`）；页面隐藏保留最后有效活动基准；按 §9.1 第 1 项覆盖 4 个隐藏边界测试场景。

**实施前仍需确认（仅非阻断的交付选择）：**

1. 活动阈值保持设计默认 `idleAfterMs=60_000`、`activityEmitIntervalMs=5_000`（测试可注入缩短）。
2. 开关设置入口：7.2 首批仅 DEV/测试注入，或在现有 settings 弹窗增加最多 2 个极简 Switch（不新增设置页面/路由；若评审要求完全无 UI 则仅保留服务与 DEV 注入）。
3. 验收测试脚本的最终路径与命名（沿用现有 `/tmp` CDP 方式）。

### 10.2 分步骤实施计划（本阶段不执行，仅为后续规划）

| 步骤 | 内容（后续实施） | 预计文件（仅设计） | 前置/禁止 | 独立验收 |
|---|---|---|---|---|
| **Step 1：类型与 EventBus 扩展 + FeatureFlags** | 扩展 `types.ts`/`bus.ts` 新 8 事件类型/枚举/精确字段校验（含 §3.4 白名单）；新增 `FeatureFlags`（`wb-pet-feature-flags`、version 1、默认全 false、订阅/变更事件）；更新 RuntimeHost 创建 flags；不改 PetLayer/RouteObserver 核心 | `platform/events/types.ts`、`bus.ts`（扩展）；`living-pet/runtime/FeatureFlags.ts`（新增）；`PetRuntimeHost.ts`（最小接入） | 不引入依赖；不改旧 7 事件形状；默认 flags false 时零行为变化；`BusinessActionKey` 仅 `job.run` | 单测 EventBus 扩展（含 7.1 兼容）/FeatureFlags 全通过；7.1 core 测试 50/50 不退化；默认无新事件/监听 |
| **Step 2：ActivityObserver + 模块生命周期** | 新增 ActivityObserver 三态状态机/分组 AbortController/单 idle timer/路由与隐藏恢复/完整清理；Runtime 能力模块懒挂载/pause/resume/toggle/destroy 与重复初始化幂等；`activity` flag 控制 | `living-pet/awareness/ActivityObserver.ts`（新增）；`PetRuntime.ts`/`PetRuntimeHost.ts`/`types.ts`（扩展模块协调，保持 7.1 API） | 不改 PetLayer/Pet2D；不读 DOM/输入/坐标；不监听 move/keyup；不新增轮询；默认关监听 0；不实现 WAL/业务逻辑 | §9.1 第 1/2/3/4/5/9 项测试通过；监听/timer/订阅泄漏测试；真实 UI 活动/隐藏恢复/路由/登录页测试；7.1 UI 14 项不退化 |
| **Step 3：BusinessBridge（job.run API 白名单 + 2 个安全 CustomEvent）** | 新增中性 businessBridge；`apiCall` 最小 observer 接入（仅 `job.run`）；严格 requestId/duration/errorCategory 约束；仅桥 2 个无 detail CustomEvent；`businessEvents` flag 独立控制；事件字段白名单守卫；**不修改 `api/tasks.ts`，不实现 task.* 包装** | `platform/events/businessBridge.ts`（新增）；`platform/events/types.ts`/`bus.ts`（若 Step1 未含全）；`lib/common.ts`（最小中性接入） | 禁止全局 fetch/XHR hook；禁止 SSE/下载/导出/认证/收件箱/文件/管理/审计/邮件/分享/流水线/任务写自动上报；不改 API 返回值/错误/401 逻辑；不读取正文/原始错误 | §9.1 第 6/7/8 项通过；BusinessBridge 单测（白名单/排除/哨兵/错误分类/不读 body/关联约束）；真实 API mock 集成；`apiCall` 行为对比与 65 回归 |
| **Step 4：开关联动、清理与集成收口** | 开关独立启停与 Runtime 状态联动；登出/切组织/KeepAlive/页面隐藏/App unmount 清理；DEV 探针与生产裁剪；重复初始化与销毁验证；性能/内存计数断言 | RuntimeHost/PetRuntime 收口；DEV 仅开发；报告更新 | 不新增设置页面/复杂 UI（除非 10.1 确认 UI 方案）；不接 AI/邮件/Action/Memory/Overlay/几何；不引入依赖/3D | 独立开关互不影响、快速 toggle/route/hide 100 次无泄漏；Runtime 重复初始化/销毁幂等；App unmount 清理；生产隔离/构建/全量回归 |
| **Step 5：交付报告与评审** | 汇总实际测试命令/结果/未解决问题；逐项对照 §9.1 必测项记录结果；更新 `frontend/src/pet2d/docs/STAGE7_2_REPORT.md`（后续报告） | 报告文件 | 不提交/推送/部署；等待审核 | 所有验收项真实验证通过；停止等待审核 |

### 10.3 阶段 7.2 实施验收标准（建议）

1. **功能边界**：仅实现 ActivityObserver、BusinessBridge/CustomEventBridge、FeatureFlags 及其最小 Runtime 接入；未实现 UI DOM 几何/元素感知/物理交互/情绪/聊天/建议/恶作剧/邮件/Action Gateway/长期记忆/真实 AI 新能力；未改 `PetLayer.vue`/`Pet2D.vue`、`api/tasks.ts` 核心行为、Go/SQLite/AI API/素材/依赖/3D；未提交/推送/部署。
2. **默认关闭与零开销**：所有新增 flags 默认 false；默认页面无新增 window/document 监听、无新增 timer、无新事件、无新网络请求、无 DOM 内容读取；现有桌宠基础功能、`wb-pet-settings`/`aiEnabled` 行为与 65/55/31/33/7 测试全部通过。
3. **活动状态**：三态定义/转换/页面隐藏恢复/不合格路由进入与离开按 §4 实现；`timestamp` 为 Unix 毫秒、`idleMs`/`durationMs` 仅由单调时钟计算、`user:returned.idleMs` 为最后有效活动起算的总空闲时长（4 个隐藏边界场景含墙钟跳变/资格失效全通过）；通过 §9.1 第 1/2/3 项双 fake clock 与真实 UI 集成测试；活动节流、单 idle timer、无高频轮询、无 pointermove/mousemove/keyup/keypress/输入读取/轨迹；暂停/恢复/开关/销毁清理与幂等通过。
4. **业务事件**：仅白名单 `job.run` 与两个安全 UI 信号产生事件；`task.*` 暂缓且无任何相关定义/包装/事件；所有永久排除来源/字段不产生事件且哨兵不泄漏；无全局 fetch/XHR 监控；API 返回值/错误对象/401 跳转/时序保持；事件载荷精确键白名单校验通过；关联 ID/耗时/错误分类约束符合 §5.5。
5. **开关独立与生命周期**：存储键 `wb-pet-feature-flags`/version 1/默认 false 符合 §6.2；关闭一个功能不影响其他功能/Runtime/核心桌宠；Runtime start/pause/resume/destroy 与开关关系符合 §6.3；重复初始化/销毁幂等且监听器/定时器/订阅无泄漏。
6. **测试与报告**：§9.1 评审必测 9 项全部有真实执行结果且通过；新增独立单测/集成测试全部通过；既有全量回归与 UI Token/`vue-tsc`/`pnpm build`/生产隔离真实执行通过；测试结果与未解决问题如实写入后续实施报告；完成后停止等待审核。

---

**本阶段交付完成（评审修订版）：仅修改本设计报告文件，未修改任何业务代码，等待再次审核；不自行开始阶段 7.2 代码实施。**
