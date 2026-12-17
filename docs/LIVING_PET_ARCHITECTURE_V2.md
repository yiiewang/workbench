# Workbench Living Pet 总体架构规划 V2.1

> 文档性质：**总体架构设计 / 代码依赖检查 / 技术可行性分析 / 架构决策记录（ADR）**。
> 版本：**V2.1（2026-12-16 架构决策固化）**；文件名保持 `docs/LIVING_PET_ARCHITECTURE_V2.md`，正式决策与修正对照见 **§18**。
> 本次仅更新本架构报告：**不修改业务代码、不创建目录或模块、不修改 SQLite、不实施阶段 7、不接入真实 AI、不重写 PetLayer/Pet2D、不提交 Git、不推送、不部署**。
> 唯一修改文件：`docs/LIVING_PET_ARCHITECTURE_V2.md`。
> 日期：2026-12-16
>
> 标记约定：
> - **【现状】**：已在当前代码中实现，并给出实际代码路径与函数/位置依据。
> - **【规划】**：尚未实现的目标架构/接口/数据表/阶段能力，不得当作现有功能使用。
> - **【已固化决策】**：V2.1 正式决策，后续阶段必须遵守；详情与理由见 §18。
> - **【待评审细节】**：不重新打开已固化决策、但进入对应阶段前仍需提交具体接口/schema/迁移/参数评审的实现细节。

---

## 1. 项目现状与现有能力盘点

### 1.1 桌宠核心（已完成部分）

#### 1.1.1 总体分层与角色

- **【现状】** 当前桌宠为纯 2D Canvas 架构，正式默认角色为 `calico-cat`（三花小猫）：
  - 注册配置：`frontend/src/pet2d/config/manifest.json`（`defaultCharacter: "calico-cat"`），`frontend/src/pet2d/core/appConfig.ts`。
  - 正式素材：`frontend/src/pet2d/assets/calico-cat/`（11 张透明 WebP + `manifest.json`：`idle/walk/run/sleep/look/sit/jump/paw/groom/stretch/drag`）。
  - 无 3D 依赖；`frontend/package.json` 无 `three`；旧 3D/旧 2D 引擎已删除（`docs/12-pet-design.md`、`frontend/src/pet2d/docs/reports/`）。
- **【现状】** `App.vue` 根组件固定挂载全局浮层与 `PetLayer`：
  - `frontend/src/App.vue`：`<Toast />`、`<RouterView />`、`ShareModal`、`SharePasswordModal`、`ConfirmHost`、`NotificationCenter`、`<PetLayer />`。
  - `PetLayer` 在整个 SPA 生命周期常驻，不随路由卸载；可见性由内部 `hostVisible` 决定。

#### 1.1.2 `PetLayer.vue` 当前职责与内部状态（唯一控制者）

代码：`frontend/src/components/pet/PetLayer.vue`（单文件约 1800 行，`<script setup>` 逻辑从第 1 行至 1411 行）。

- **位置/物理/交互唯一控制者【现状】**：
  - 普通对象 `pos`（`x/y/vx/vy/target/speed/dragging/dragMoved/dragStart/dragOffset/lastPointer/lastInteract`），第 203–217 行；故意不放 Vue 响应式以避免每帧重渲染。
  - 位置写入仅通过 `applyTransform()`（`translate3d`，第 340–344 行）和 rAF `loop()`（第 1096 行起）；视口坐标：`bounds()` 使用 `window.innerWidth/innerHeight - PET_W/PET_H`，`minY` 固定 `TOP_SAFE = 84`（第 58–62、331–338 行）。
  - 重力 `GRAVITY=2400`、抛掷惯性、边界碰撞、拖动/释放（`onPointerDown/Move/Up/Cancel`，第 782–896 行）。
  - 位置持久化：`localStorage['wb-pet-position']`（`savePositionNow` / `readSavedPosition`，第 347–385 行）。
- **语义行为状态源【现状】**：
  - `PetState` 16 个状态：`idle/walk/run/jump/sit/sleep/stretch/groom/look/paw/think/drag/thrown/touch/puff/pounce`（第 30 行）；`PetMood` 5 值（第 31、64 行）。
  - 映射到 Pet2D：`STATE_TO_PET2D` / `toPet2DBehavior`（第 83–92 行）；`think` 仍映射 `look`。
  - 自主行为唯一调度器 `scheduleNext()`（第 600–647 行）：空闲窗口 `0.8–1.8s` 定时；空闲 `>28s` 进入 `goSleep()`；关闭漫游或 `prefers-reduced-motion` 时原地待机；否则消费 AI 就绪意图或本地规则。
  - 本地兜底概率保持原实现：`choosePetLocalDecision`（`frontend/src/pet2d/ai/PetLocalRules.ts`，阈值 `<0.62` 走、`<0.78` 坐、`<0.89` 伸懒腰、否则洗脸）；`PetLayer.vue` 第 634–645 行执行对应动作。
  - 一次性动作由 `busy` + `actionTimer` 管理（`playAction`，第 722–745 行；`touch/happyJump` 等）；`resetTransientAction` 抢占（第 552–556 行）。
  - 用户交互：单击延迟 220ms 判定单击/双击（`clickTimer`，第 842–857 行）；单击 `paw`、双击 `jump`、右键菜单、睡眠/唤醒（第 668–696 行）。
  - 优先级实现由状态门卫/早退组成：`pos.dragging`、`busy`、`state==='sleep'`、`document.hidden`、`!hostVisible`、`!settings.enabled`、`!settings.roam`、`reduceMotion` 等。
- **设置与 UI【现状】**：
  - `wb-pet-settings` localStorage，字段 `{ enabled, roam, muted, character, aiEnabled }`（第 33–41、55、106–128 行）；`aiEnabled` 默认 `false`，旧设置无该字段自动兼容。
  - 右键菜单、设置弹窗（复用 `ModalShell`、`Switch`、`Button`、`Segmented`）、气泡 `showSpeech/TOUCH_LINES/LAND_LINES/WAKE_LINES`、音效 `frontend/src/lib/petSound.ts`。
  - 设置弹窗可由 `frontend/src/composables/usePetUi.ts` 的 `petSettingsOpen/openPetSettings` 从 AI 面板头部打开（`AiChat.vue` 使用）。
  - 模板 DOM：`.pet-host`（`v-if="hostVisible"`）、`.pet-launcher`、`.pet-layer`、`.pet`（`data-state/data-mood/data-character/data-ready`、`role="button"`、`aria-label`、键盘 Enter/Space），第 1413–1455 行。
- **层级与避让【现状】**：
  - `.pet-launcher`（第 1560–1565 行）/ `.pet-layer`（第 1593–1596 行）固定定位，`z-index: var(--z-pet)`；当前 token `--z-pet: 890`，低于 `--z-fab-dock: 898`、`--z-modal: 1000`、`--z-notify: 950`、`--z-context-menu: 3000`、`--z-toast: 9999`（`frontend/src/styles/tokens/scales.css` 第 65–71 行）。
  - 避让 AI 面板与 FAB：`refreshObstacles()` 每 200ms `document.querySelectorAll('.ai-panel, #fab-dock')` 取 `getBoundingClientRect()`（第 435–449 行）；`intersects/safeTarget/nudgeOutOfObstacles`（第 451–504 行）；AI 面板挂载在 `#fab-dock` 内并通过 `Teleport`（`DefaultLayout.vue` 第 275 行、`AiChat.vue` 第 286/298 行）。
- **可见性与生命周期【现状】**：
  - `hostVisible = loggedIn && !route.path.startsWith('/login') && !route.path.startsWith('/s/') && !route.path.startsWith('/m')`（第 133–136 行）→ **当前桌宠仅在 PC 已登录应用页可见，移动端 `/m`、分享页 `/s/`、登录页均不显示**；`route` 来自 `useRoute()`（第 10、130 行）。**V2.1 固化（ADR-10）：Living Pet V1 沿用该范围，不接入 `/login`、`/s/`、`/m`。**
  - `onMounted` 注册 7 个全局监听：`window pointerdown/pointermove/pointerleave/keydown/resize/pagehide`、`document visibilitychange`（第 1346–1359 行）；`onUnmounted` 成对移除并清理全部定时器与 `aiController.dispose()`（第 1383–1410 行）。
  - 页面隐藏/`pagehide`：停 rAF、清 `nextTimer`、`aiController.suspend()`、收起拖动、保存位置；恢复可见且启用时重载角色、恢复循环（第 1218–1249 行）。
  - `watch(hostVisible)` 路由/登录态变化：隐藏时 `suspendForHostHidden()`（清菜单/气泡/计时器/音效/Pet2D DOM/设置弹窗，保留设置与位置）；恢复时 `clampPosition/loadSelectedCharacter/scheduleNext/syncLoop`（第 1328–1344 行）。
  - `watch(settings.enabled/character/roam/muted/aiEnabled)` 联动 AI 与行为（第 1260–1326 行）。
- **AI 行为层已接入方式【现状】**：
  - 直接 import 并构造 `PetAIController`、`PetIntentExecutor`、`MockPetAIProvider` / `UnavailablePetAIProvider`（第 19–26、236–329 行）。
  - `getAIHostSnapshot()` 只读快照（第 237–257 行）；`canExecutePetIntent()` 最终门卫（第 260–267 行）；`executePetIntent()` 映射到既有受保护方法（第 270–306 行）；`PetIntentExecutor` 经窄端口调用（第 308–311 行）。
  - Provider 选择：`import.meta.env.DEV ? new MockPetAIProvider() : new UnavailablePetAIProvider()`（第 312–315 行）→ **生产当前无真实 AI 调用**；DEV 注入 `window.__petAI` 测试钩子（第 323–329 行，生产构建已验证被 tree-shake）。
  - 交互/状态事件直接调用 `aiController.notifyInteraction/invalidateContext/suspend/resume/setEnabled`（`wake` 第 671 行、`touch` 第 700 行、`happyJump` 第 770 行、`onPointerDown` 第 786 行、`drag-start` 第 815 行、`onPointerUp` 第 876 行、`onPointerCancel` 第 887 行、`onContextMenu` 第 927 行、`goSleep` 第 689 行、可见性/监听 watcher 多处）。
- **测试状态【现状】**（来自 `frontend/src/pet2d/docs/STAGE6_MOCK_REPORT.md` 及当前代码）：
  - 第六阶段 Mock 纯逻辑 55/55、UI 集成 31/31、完整桌面回归 65/65 通过；Mock Provider 仅验证行为链路。

#### 1.1.3 `Pet2D` 与独立引擎能力（直接复用，不改）

- **【现状】** `frontend/src/pet2d/components/Pet2D.vue`：
  - `controlled` 受控模式 props：`behavior/facing/lookX/lookY/pressed` 等（第 32–80 行）；不绑定指针监听、不内部切状态机、不控制位置（文件头注释、`controlled` 分支）。
  - `defineExpose`（第 636–650 行）实际提供：`setCharacter/loadBuiltin/loadCodexFiles/loadCodexFromUrl/unload/reload/trigger/wake/setFacing/getLoadedMeta/getSnapshot/getDiagnostics/getBehaviorClipDurationMs`（`getSnapshot` 第 594 行，`getBehaviorClipDurationMs` 第 582 行）。
  - 负责 Sprite Sheet 加载、Canvas 绘制、AnimationPlayer 帧时间轴、交叉淡入、朝向/视线/按压、DPR/resize/reduced-motion（`frontend/src/pet2d/core/{SpriteLoader,SpriteRenderer,AnimationPlayer}.ts`）；`data-ready`、`aria-busy`、错误 `role="alert"`（第 846–857 行）。
- **【现状】** `frontend/src/pet2d/core/types.ts` 定义 `PetBehavior` 等类型；`frontend/src/pet2d/core/SpriteLoader.ts` 用 `import.meta.glob('../assets/*/manifest.json')` 扫描角色；`frontend/src/pet2d/behavior/PetBehaviorController.ts` 与 `frontend/src/pet2d/interaction/PetInteractionController.ts` 仅用于独立 `pet2d-lab`/素材测试，正式 `PetLayer` 不启用。
- **【现状】** `frontend/src/pet2d/lab/` 为独立测试台（`pet2d-lab.html`），生产构建不包含（见第六阶段报告/验证）。

#### 1.1.4 第六阶段 AI 行为层（`frontend/src/pet2d/ai/`，纯 TS）

| 模块/文件 | 当前职责【现状】 | 关键接口/约束 |
|---|---|---|
| `PetIntent.ts` | 行为意图 schema 校验 | `PET_AI_ALLOWED_ACTIONS = idle/look/walk/run/sit/groom/stretch/paw/jump`（第 5–17 行）；`PET_AI_FORBIDDEN_ACTIONS = drag/thrown/touch/puff/pounce/sleep`（第 20–27 行）；固定 5 字段 `action/reason/priority/duration/interruptible`；未知字段/非法 JSON/超长(默认 2048 字符)/非法时长(400–10000ms)/非法 reason 等拒绝（`parseAndValidatePetIntent`，第 89 行起）；`reason` 仅内部诊断。 |
| `PetContext.ts` | 只读宿主快照 → 精简上下文/缓存键/资格 | `PetAIHostSnapshot`（第 9–24 行：character/state/mood/enabled/hostVisible/documentHidden/roam/reducedMotion/menuOpen/dragging/busy/idleMs/zone）；`PetContext`（第 26–50 行）；`petContextKey`（第 112 行）；`isHostEligibleForPetAI`（第 130 行：要求 enabled/hostVisible/!hidden/roam/!reducedMotion/!menuOpen/!dragging/!busy/state==='idle'）。 |
| `PetPersonality.ts` | 静态三花小猫性格 | `CALICO_CAT_PERSONALITY`（第 21 行：traits curiosity/energy/affection/calmness；`conspicuousActions: ['paw','jump']`）；`getPetPersonality`（第 38 行）。 |
| `PetLocalRules.ts` | 本地概率兜底 | 阈值 0.62/0.78/0.89（第 5–9 行）；不产生 `sleep`；`choosePetLocalDecision`（第 16 行）。 |
| `PetIntentExecutor.ts` | 宿主端口执行器 | `PetIntentHostPort { canExecutePetIntent, executePetIntent }`（第 19 行）；白名单二次校验、异常收敛为 `host_error`（第 24 行）。 |
| `PetAIProvider.ts` | Provider 抽象 + 占位 + 未来接口注释 | `PetAIProvider.think({context, personality, signal}): Promise<unknown>`（第 20–26 行）；`UnavailablePetAIProvider`（第 29 行）；文件头注释规划 `POST /api/pet/think`（尚未实现）。 |
| `MockPetAIProvider.ts` | DEV Mock 场景 | 支持 `valid/invalid-action/forbidden-action/malformed-json/oversized/timeout/network-error/delayed/stale/custom`；`requests` 记录；`AbortSignal` 取消；不访问网络。 |
| `PetAIController.ts` | 行为 AI 决策编排 | 默认配置第 33–44 行：常规 180–300s、最小请求间隔 60s、交互 debounce 3s、超时 4s、相同上下文缓存 120s、显眼冷却 300s、失败退避 `[30s,60s,120s,300s]`；单请求锁/缓存/上下文版本/退避/暂停恢复由 `nextAutonomousIntent`(第209)、`notifyInteraction`(239)、`invalidateContext`(253)、`suspend`(264)、`resume`(275)、`notifyIntentExecuted`(295)、`dispose`(305)、`getStats`(316) 管理。内部持有 `emotion` 字段（第 128 行）并通过 `updateEmotionForEvent/Action`（第 570/586 行）自行更新。 |

**能力小结**：当前 `PetAIController` 是一个完整、经过 Mock 验证的 **“低频行为决策引擎”**，而不是通用 Living Pet AI Brain；它没有多车道（chat/task/advisor）、没有平台事件/Awareness 输入、没有世界坐标/元素目标、没有记忆/关系状态、没有真实网络 Provider、没有业务工具调用能力；这些是后续阶段要扩展的，不能误认为已存在。

### 1.2 Workbench 前端平台现状

#### 1.2.1 技术栈与全局状态

- **【现状】** `frontend/package.json`：
  - 依赖只有 `vue ^3.5.0`、`vue-router ^5.2.0`、`element-plus ^2.8.0`、`dompurify/marked/highlight.js/spark-md5`；**没有 Pinia/Vuex、没有事件总线库（mitt/eventemitter 等）、没有 html2canvas/dom-to-image/虚拟滚动库、没有 WebSocket 客户端库**。
  - `frontend/src/main.ts`：`createApp(App).use(ElementPlus).use(router).mount('#app')`，加载设计系统 tokens 与 `initTheme()`。
  - Element Plus 直接使用受限：`frontend/src/composables/useTodoApp.ts` 导入 `ElNotification`；`frontend/src/components/ui/DatePicker.vue` 封装 `el-date-picker`；`frontend/scripts/check-ui-tokens.mjs` 禁止在 `components/ui` 外使用 `<el-*>`（并禁止硬编码颜色/字号/间距/裸 z-index/`!important`/硬编码 `font-family`，浏览器端还有主题色令牌完整性校验）。
- **【现状】** 状态管理是**模块级单例 `ref/reactive/computed`**，无统一 store 容器：
  - `frontend/src/stores/auth.ts`：`authToken/currentUser/orgs/features/currentOrgId/loggedIn/...`；写入仅经 `setAuth/clearAuth/checkAuth`；auth token 与 user 存在 `localStorage`（`workbench_auth_token`、`workbench-current-user`、`workbench-current-org`、`workbench-current-features`，`frontend/src/lib/common.ts` 第 8–11 行）。
  - `frontend/src/stores/indexStore.ts`：文件 tab/路径/hash/分享模式（`openTabs` Map、`activeTabPath`、`dsMode`、`shareMeta` 等）。
  - `frontend/src/stores/todoStore.ts`：任务列表/当前任务/视图/冲突卡等；`adminStore.ts`：管理页状态。
  - `frontend/src/stores/identityReset.ts`：登出/切换组织时由 `DefaultLayout.vue` 调用 `resetIdentityScopedState()`，清理树缓存/tab/todo 等内存单例（第 148–163 行）；**没有清理 `wb-pet-settings/wb-pet-position` 这类桌宠 localStorage**。
- **【现状】** 无多标签同步基础：全仓库未发现 `BroadcastChannel`、`storage` 事件监听或 `navigator.locks`；`localStorage` 被多个标签共享，但内存 `auth/currentUser` 与 `features` 不跨标签更新；`checkAuth()` 只在初始化调用（`auth.ts` 第 118 行起）。

#### 1.2.2 路由体系、布局与页面生命周期

- **【现状】** `frontend/src/router/index.ts`：
  - `createWebHistory()`；PC 路由：`/`（HomeView，`meta.hideSidebar`）、`/file`（IndexView + FileSidebar）、`/todo`（TodoView + TodoSidebar）、`/inbox`（InboxView + InboxSidebar）、`/jobs`、`/runs`、`/runs/:id`（RunView + AiJobsSidebar）、`/admin`（AdminView + AdminSidebar，`requiresAdmin`）、旧 `/shares`、`/audit` 重定向到 `/inbox?tab=...`；公开分享 `/s/:token*`。
  - 独立/移动路由：`/login`（`meta.public`）；`/m` 下移动端专属 `MHome/MFiles/MFileView/MAI/MTodo/MInbox/MProfile/MShareView`；`/m/s/*` 公开分享。
  - 设备分流守卫：`isMobileViewport()`（`max-width: 900px`）在各路由间映射 PC↔移动（第 143–195 行）；登录守卫 `beforeEach`（第 175–200 行）：`public` 放行、未登录 redirect `/login?redirect=...`、`requiresAdmin` 检查 `canManageUsers`。
  - 路由懒加载组件；`DefaultLayout.vue` 由 `path:'/'` 父路由包裹，`/login` 与 `/m` 独立。
- **【现状】** `frontend/src/layouts/DefaultLayout.vue`：
  - 结构：`.d-shell > .d-body > (.activity-bar + .sidebar + .resizer + #fab-dock + .main)`；`.main` 内：
    ```vue
    <RouterView v-slot="{ Component }">
      <KeepAlive>
        <component :is="Component" />
      </KeepAlive>
    </RouterView>
    ```
    （第 277–283 行）→ **PC 页面组件被 `<KeepAlive>` 缓存**，路由切换通常触发 `onDeactivated/onActivated` 而**不会重新 `onMounted/onUnmounted`**；`page.mounted/page.unmounted` 事件不能简单映射 Vue 组件生命周期。
  - `AiChat` 延迟到 `onMounted` 后挂载并通过 `<Teleport to="#fab-dock">`（`DefaultLayout.vue` 第 100–104、275、345 行；`AiChat.vue` 第 286 行）；`#fab-dock` 位于 `.main` 之前、`position: fixed; right:20px; bottom:20px; z-index: var(--z-fab-dock)`（`DefaultLayout.vue` 样式及 `scales.css`）。
  - `activity-bar`（桌面左侧 76px 导航、移动端底部导航）、`sidebar`（`RouterView name="sidebar"` 命名视图）、`resizer`、`FileContextMenu`、`PromptModal`、用户信息 `ModalShell`、全局 `AiChat`。
  - 全局 UI 组件挂载点：`App.vue` 的 `Toast`、`ConfirmHost`、`NotificationCenter`、`ShareModal/SharePasswordModal`、`PetLayer`；`DefaultLayout.vue` 的 `#fab-dock`、`FileContextMenu`、`PromptModal`、用户 `ModalShell`、`AiChat`。**没有单一统一 Overlay/Portal 根**，弹层分散 `Teleport to="body"`、`#fab-dock`、`#sidebar-head-actions`、`#editor-actions`。
- **【现状】** 路由与桌宠可见性：`PetLayer` 自行 `useRoute()` 推导 `hostVisible`（见 1.1.2），不在 `router.afterEach` 发事件；路由切换后的页面生命周期清理依赖各组件自行 watch/unmount + `KeepAlive` 激活行为。

#### 1.2.3 统一认证、API 客户端与业务模块

- **【现状】** `frontend/src/lib/common.ts`：
  - `authHeaders()` 自动加 `Authorization: Bearer <token>` 与 `X-Org-Id`（第 54–62 行）。
  - `authFetch(url, opts)` 包装 `fetch`（第 65–70 行），`opts` 可传 `signal`（标准 `RequestInit`）。
  - `apiCall(url, opts)` 统一解包 `{code,msg,data}`，`json` 自动 JSON 序列化；401（排除 `/api/login`、`/api/me`、`/api/share`）调用 `handleUnauthorized()` 清 token 并 `window.location.href = '/login?redirect=...'` 硬跳转（第 115–159 行）。
  - `showToast` 委托 `composables/useToast.ts` 单例。
- **【现状】** 业务 API 独立模块（均为 `apiCall`/`authFetch` 调后端 REST）：
  - `frontend/src/api/auth.ts`（登录/me/userinfo/orgs/switch/features）
  - `files.ts`（`/api/tree`、`/api/file`、`/api/media/ticket`、`/api/upload`、`/api/mkdir`、DELETE `/api/file`、`/api/rename`、`/api/move`）
  - `tasks.ts`（`/api/tasks*` 全量/详情/增量 patch/post/delete/skip/revision、冲突处理）
  - `share.ts`、`ai.ts`、`aiJobs.ts`、`inbox.ts`、`mail.ts`、`admin.ts`、`pipelines.ts`、`audit.ts`。
  - 业务调用点主要在 views/sidebar/editor/todo/pipeline/inbox/admin 等组件；API 层目前无统一事件上报/取消/幂等/权限描述。
- **【现状】** 轮询与同步：
  - `frontend/src/composables/useInboxCenter.ts` 单例：`setInterval(sync, 30_000)` + `visibilitychange` 可见时立即同步；`NotificationCenter.vue` 在 `App.vue` 常驻；无 SSE/WebSocket 站内信推送。
  - `todoSync.ts` 通过 API/内部状态同步任务与冲突卡（无全局事件总线）。
  - `AiChat` 在 `DefaultLayout` 内挂载并将面板 Teleport 到 `#fab-dock`；`useAIChat.ts` 使用 `localStorage['ai.chat.model-settings']`（`MODEL_SETTINGS_KEY`，第 79–95 行）与 `sessionStorage` 保存运行恢复信息（`RUN_ID_KEY`/`NEW_CHAT_FLAG`，第 218–242 行）。
- **【现状】** 全局自定义事件（仅 ad-hoc `window.dispatchEvent`，无类型定义/无事件日志/无 DOM 解耦）：
  - `workbench:ai-open`（`DefaultLayout.vue:90`、`HomeView.vue:223`）
  - `workbench:ai-ask`（`TabBar.vue:49` → `AiChat.vue:230`）
  - `workbench:ai-prefill`（`useInboxList.ts:112` → `AiChat.vue:231`）
  - `workbench:ai-open-session`（`QuickSearchModal.vue:92` → `AiChat.vue:233`）
  - `aijobs:select` / `aijobs:changed`（`AiJobsView.vue:148,257`、`AiJobsSidebar.vue:72`）
  - 另：`hashchange`/自定义 hash 路由在 `useHashRouting.ts`/`openByHash.ts` 中用于文件页面内锚点。

#### 1.2.4 UI 组件体系、弹层、滚动与可访问性

- **【现状】** 基础 UI 包装组件：`frontend/src/components/ui/`（`Button/Input/Textarea/Select/Switch/Segmented/Tag/Tooltip/Popover/ModalShell/DrawerShell/ConfirmHost/Toast/DataTable/DatePicker/...`）。
  - `ModalShell.vue`：`<Teleport to="body">`，加入 `escStack`（`lib/modalEsc.ts` `hasOpenModal`），关闭按钮/遮罩/ESC；`.modal-mask` z-index `var(--z-modal)`。
  - `DrawerShell.vue`：`<Teleport to="body">`，`.drawer-host { position: fixed; inset:0; z-index: var(--z-modal); pointer-events:none }`，抽屉本体可拖拽改宽，`window resize/mousemove/mouseup` 监听；非模态，不铺全屏遮罩。
  - `Popover.vue`：`Teleport to="body"` + fixed 定位，监听 document mousedown/keydown/window resize/scroll（捕获）。
  - `FileContextMenu.vue`：fixed、`--z-context-menu`，监听 document mousedown/keydown/window resize/scroll。
  - `Toast`：`--z-toast`; `NotificationCenter`：fixed top-right、`pointer-events:none` 容器、`--z-notify`；`ConfirmHost` 全局确认框由 `lib/confirm.ts` 单例实现（`confirmAction/confirmState/settleConfirm`），并发旧 Promise 自动取消、`danger` 红色样式。
  - `PromptModal.vue`/`FileContextMenu.vue`/`QuickSearchModal` 等模态/浮层。
- **【现状】** 滚动/长列表：
  - 无虚拟滚动实现；`DataTable.vue` 直接 `v-for rows` 渲染整表；`TreeNode.vue` 递归渲染整棵树（`ExplorerSidebar.vue` 树+收藏）；Todo 看板/日历/象限、`InboxPane`、`AuditPane`、`AiJobs` 等均为普通 DOM 列表；含大量 `overflow-y:auto` 滚动容器（`desktop.css`/`style.css`/`todo.css`，如 `.sidebar-body`、`.ai-list`、`.file-viewer`、`.md-panel-body`、`PipelineRunView`、`.aijobs-scroll` 等）。
  - 特殊复杂布局：
    - `PipelineGraph.vue`：SVG 节点/连线、绝对定位节点、`ResizeObserver` 监测容器（第 479–518 行），大量 `v-for` 节点/边与拖拽连线逻辑（窗口 pointermove/up/cancel 监听第 414–416 行）→ 动态节点、位置频繁变化。
    - `PipelineBoard/PipelineRunView/PipelineReplayInspector` 等大组件。
    - `FileViewer.vue`：文件内容展示在 `.file-viewer { overflow:auto }`；HTML 预览采用 `<iframe :srcdoc="htmlText" sandbox="allow-scripts allow-popups">`（第 261–263 行，sandbox 无 allow-same-origin），二进制/媒体/JSON/XML/Markdown 多种分支；Markdown 经 `MarkdownPreview`。
    - `AiMessage.vue`：`v-html="chat.renderTextMd(...)"`（第 229 行）经 `markdownRenderer.ts` + `marked` + DOMPurify 清洗；Mermaid 通过 CDN 懒加载渲染（`AiMessage.vue` 第 62 行注释，外部依赖需注意离线/隐私边界）。
  - 密码/敏感输入：
    - `SharePasswordModal.vue:42`、`AdminView.vue:532/560/600`、`MShareView.vue:173` 的 `input type="password"`；`CcTokenInput.vue`（抄送/邮箱/联系人 token 输入）；聊天正文/文件正文/AI 工具结果/收件箱正文等。
- **【现状】** 可访问名称/语义标记覆盖有限：
  - 全量统计：`<button>` 187 处、`<input>` 39 处、`<textarea>` 5 处、`<select>` 15 处；`aria-label` 仅 31 处、`role=` 43 处、`data-testid/data-*` 相关 11 处。
  - 仅有部分组件有稳定 role/aria（如 `Switch role="switch" :aria-label="label"`，`pet` 有 `role="button"`+`aria-label`+`data-state`，`Pet2D` 有 `data-ready`/错误 `role="alert"`）；大量业务按钮/列表项/树节点/表格行无统一语义标记或 `data-*` 标识。**不能假设所有 UI 元素都有稳定可访问名称**。
- **【现状】** 弹层分层关键 z-index：`--z-local-1..1600`、`--z-sidebar-mask:899`、`--z-sidebar:900`、`--z-pet:890`、`--z-fab-dock:898`、`--z-notify:950`、`--z-modal:1000`、`--z-modal-top:1001`、`--z-context-menu:3000`、`--z-toast:9999`（`frontend/src/styles/tokens/scales.css` 第 65–71 行及 `components.css`）。
- **【现状】** UI Token 门禁：`frontend/scripts/check-ui-tokens.mjs` 在 `pnpm build` 中执行（`package.json` `"build": "node scripts/check-ui-tokens.mjs && vue-tsc --noEmit && vite build"`），新增任何样式/overlay 必须遵守 token 约束，不得硬编码颜色/字号/间距/裸 z-index/`!important`。

### 1.3 Go 后端、AI 与通知/调度现有能力

#### 1.3.1 HTTP 路由、鉴权、信封与审计

- **【现状】** 框架：Iris（`go.mod`）；路由注册 `internal/server/routes.go`：
  - `AuthMiddleware(s.tokenSecret, s.db.ResolveUserOrgIdentity)`（第 26 行）；公开路由 `/api/login`、`/api/set-password`、`/api/share/{token}`；其余 API 均挂 `auth`。
  - 主要 API 组：
    - 个人信息/组织：`/api/me`、`/userinfo`、`/org/switch`、`/profile/email`、`/profile/nickname`、`/org/features`、`/map`、`/tree`、`/org-members`。
    - Todo：`/api/tasks*`（GET/POST/PATCH/DELETE、`/skip`、`/revision`、`/by-file`、`/open`、`/user/{id}`）。
    - 文件：`/api/file`（GET/DELETE）、`/api/upload`、`/api/mkdir`、`/api/rename`、`/api/move`、`/api/media/ticket`、`/api/media`。
    - 分享：`/api/share*`。
    - AI：`/api/ai/status`、`/api/ai/chat`、`/api/ai/approval`、`/api/ai/reindex`、`/api/ai/reindex/status`、`/api/ai/index-status`、`/api/ai/runs`、`/api/ai/runs/{id}`、`/api/ai/sessions*`、`/api/ai/sessions/{id}/messages`、`/compact`。**没有 `/api/pet/*` 路由。**
    - AI Jobs/定时：`/api/jobs*`、`/api/jobs/{id}/run`、`/api/jobs/{id}/runs`、`/api/schedule/triggers*`、`/api/pipeline/runs*`、`/api/pipeline/run`、`/api/users/directory`、`/api/users/contacts`。
    - 收件箱/审计/邮件记录：`/api/inbox*`、`/api/audit`、`/api/audit/export`、`/api/mail*`。
    - 管理：`/api/admin/users*`、`/roles`、`/users/{id}/features*`、`/users/{id}/activate`（`admin`/`org_admin`）。
  - 统一响应信封：`internal/server/response.go` `{code,msg,data}`；业务码 `internal/server/codes.go`（`0` OK、`40101/40103` 登录/token、`40301/40304/40305` 等）。
  - 审计中间件：`internal/server/routes.go:16` `auditHTTPMiddleware`；`internal/server/audit.go`。**【已固化决策 ADR-02】**：未来 `/api/pet/think` 必须排除在业务审计（`audit_logs`）之外；允许必要且无敏感内容的运行指标与安全元数据，具体协调方式见 §8.4/§18。现有 `/api/ai/chat` 等的审计策略不变。
    - `shouldAuditHTTP` 跳过 `/api/inbox`、`/api/inbox/read-all`、`/api/audit`、`/api/ai/approval`、`/api/ai/chat` 及 `/api/inbox/*/read`；GET 仅审计 `/export`；其余写请求自动留痕（第 52–76 行）。
    - `jsonBodyKeys` 只取 JSON 顶层字段名，不存字段值（64KB 探测上限，第 79–98 行）；`writeHTTPAudit` 记录 method/path/status/duration/IP mask/字段名（第 101 行起）；AI 工具调用审计只记工具名、参数键名、结果字节数与错误（`auditToolCall` 第 204 行）；审批审计（`auditApproval` 第 234 行）记录 `allow/allow-session/deny`。
  - 数据保留：`internal/server/server.go:145–161` 启动 `audit_retention`（每天 04:30 清理超过天数的 audit + mail_logs）与 process_data 保留任务；`internal/schedule/audit_retention.go`。

#### 1.3.2 现有 AI 能力（关键安全边界）

- **【现状】** 配置 `config.yaml` / `internal/config/config.go`：
  - `AI.Chat`：`tools: true`、`thinking: true`、`memory_extract: ${AI_MEMORY_EXTRACT:-true}`（第 61–70 行）；多个 `gateways`（`base_url/api_key/model` 后端持有，key 不下发前端）；`ChatGateway` 支持 `Tools/Thinking` 指针覆盖（`config.go` 第 203–218 行）；`Enabled()` 要求 `APIKey` 与 `BaseURL` 非空。
  - `AI.Embedding`（RAG 向量模型配置）；`AI.MCP.Servers`（外部 MCP 工具，`read_only: true` 免审批）；`AI.Code`（Docker 沙箱 `run_code`，默认关闭）；`Notify.Email` SMTP 配置（默认 `${EMAIL_ENABLED:-true}`）；`Schedule` cron 配置。
  - 现有非流式上游封装：`internal/server/aijob_agent.go` 的 `aiChatCompletionWith`/`aiChatCompletion`（读取上游 SSE 汇总文本/usage/tool_calls，支持 `_thinking:false` 内部覆盖；后文后`/api/pet/think` 可复用，但该端点尚未实现）。
- **【现状】** `POST /api/ai/chat`（`internal/server/aichat.go:36 handleAIChat`）是带 Agent 工具的完整对话入口：
  - 创建 `ai_runs` 记录（`CreateAIRun`，第 76 行）并写 AI 审计（`auditAIChat`，第 81 行）；
  - `prepareAIChat` 组装上游请求（第 96、320 行起），按 `toolsOn` 注入工具（全局 `AI.Chat.Tools` / 网关覆盖），注入长期记忆 `memoryPreamble`、RAG 检索命中、系统提示词，执行多轮工具循环（`maxRounds`，最后 `forceAnswer`；第 143–240 行）；
  - 工具调用走 `aiTools` 注册表（`internal/server/aitools.go`），读类工具无需审批、写类 `NeedApproval: true` 通过内存 `aiApprovalHub` + `/api/ai/approval` 等待用户决定（`internal/server/aiapproval.go`），**允许 `allow-session`（本会话内记住放行某工具，TTL 机制）**；
  - 结束后 `asyncExtractMemories` 后台抽取记忆（`aichat.go:248`）；
  - SSE 事件通过 `openSSE`（`frontend/src/lib/sse.ts`）读取，前端 `useAIChat.ts` 恢复 run/审批/会话；前端面板 `AiChat.vue` 不暴露 tools 开关给用户，仅显示状态/模型/网关。
  - **结论【现状】** `/api/ai/chat` 具有工具执行、RAG、长期记忆读写、`ai_runs`/审计落库等重副作用，**不能原样用于 Living Pet 的行为/聊天接口**（违反隐私/不写记录/不启用工具等约束）。
- **【现状】** AI 工具注册表（`internal/server/aitools.go` `aiTools`）实际工具名与审批标记（代码中 `NeedApproval`）：
  - 无需审批：`list_dir`、`read_file`、`search_files`、`list_tasks`、`list_contacts`、`create_task`、`list_events`、`list_jobs`、`reindex_status`。
  - 需要审批：`write_file`、`update_task`、`delete_task`、`create_job`、`update_job`、`delete_job`、`notify_user`、`send_email`、`reindex_files`、`run_pipeline`、`run_job`。
  - `create_task` 无审批；`write_file/update_task` 等支持 `allow-session`；`send_email` 走 `s.sendEmail`（`aitools.go:2025` 起）最终发布 `schedule.TopicUserNotify` 并由邮件通知器投递，落 `mail_logs`。
  - 另有记忆工具 `remember/update_memory/recall/forget`（`internal/server/aimemory.go`）注入工具集（读取/写入 `memories` 表），并每轮注入 `memoryPreamble`（`aimemory.go:25`）。**没有面向用户查看/删除/授权长期记忆的独立 REST 端点**（当前仅 AI 工具与 DB 方法，`memories` 表按 `org_id/user_id` 隔离，无 consent/source 版本/敏感度字段，表结构见 `internal/db/migrations/000021_memories.up.sql`；`internal/db/memories.go` 提供 List/Search/Delete/Count 方法但未暴露 HTTP 路由）。**V2.1 固化（ADR-04）：Living Pet 长期记忆使用独立 `pet_memories`，不复用 `memories`；现有 AI 对话自动记忆抽取保持独立、不改动。**
- **【现状】** 现有 `ai_sessions` / `ai_session_messages` / `ai_runs` 表（`000004_ai_sessions.up.sql`）保存对话/运行事件；`memories` 表注释明确“全系统唯一一套长期记忆：管家（定时任务）与人对话读写同一张表”；这与 Living Pet 要求的“聊天内容不得默认入库、长期记忆独立授权、可查看删除关闭清空”存在需要重新划界的冲突（见第 14 节）。

#### 1.3.3 调度器、事件总线、邮件与通知

- **【现状】** `internal/schedule/bus.go`：**Go 进程内** `EventBus`（topic→handlers，goroutine 异步分发、panic recover），非浏览器可见、单实例实现；`Scheduler` 为手写 5 段 cron 每分钟 tick（`internal/schedule/scheduler.go`）。
- **【现状】** `internal/schedule/jobs.go` 已知 topic：`TaskDue`、`TaskReminder`、`UserNotify`；定时扫描任务（Todo 到期每 5 分钟 cron，`config.yaml` `todo_due_cron`），发布事件。
- **【现状】** `internal/notify/email.go`：`EmailNotifier` 订阅上述三类事件，`config.Notify.Email` 全局开关 + SMTP；**发送前检查 `user_org_feature` 的 `task_email` 功能开关**（`taskEmailAllowed`，第 94–107 行；`internal/db/user_org_feature.go:16 FeatureTaskEmail = "task_email"`）；实际投递前先写入/关联 `mail_logs`（`000027_mail_logs.up.sql` 记录收件人/抄送/主题/正文/投递状态）；`notify_user` 也写站内信 `inbox_messages`。**没有 Care 专用的同意记录、静默时段、频率上限、暂停/退订接口**；现有 `task_email` 开关不能等同于“授权邮件关怀”。
- **【现状】** 站内信：`inbox_messages` 表（`000010_inbox_audit.up.sql`）、`/api/inbox*`；前端 `useInboxCenter` 30s 轮询 + `NotificationCenter` 悬浮提示；`sendEmail`/`notify_user` 也产生站内信/邮件记录。
- **【现状】** 认证是多用户/多组织（`users/orgs/user_orgs/user_org_feature`），token 为 HMAC 无状态（`internal/server/auth.go`），组织上下文通过 `X-Org-Id` 头传递；无独立设备/会话表；多设备可同时持有有效 token。
- **【现状】** 现有 SQLite 表（迁移 `internal/db/migrations/000001..000031`）：`orgs/users/roles/user_orgs/user_org_feature/shares/rate_limits/app_secrets/notify_log`、`tasks`、`file_index_state/file_chunks/rag_meta`、`ai_sessions/ai_session_messages/ai_runs`、`pipeline_runs`、`jobs/job_runs/schedule_triggers`、`inbox_messages/audit_logs`、`job_state`、`memories`、`mail_logs` 等；**没有 pet 相关表**（无偏好/同意/关系/记忆命名空间/动作确认表）。

### 1.4 关键依赖关系（真实依赖汇总）

```text
frontend/src/main.ts
 ├─ App.vue ── Toast / ConfirmHost / NotificationCenter / ShareModal* / PetLayer
 │     └─ PetLayer.vue
 │          ├─ stores/auth.ts (loggedIn) + router (useRoute)
 │          ├─ utils: usePetUi.ts / petSound.ts
 │          ├─ UI: ModalShell / Switch / Button / Segmented
 │          ├─ Pet2D.vue ── pet2d/core (SpriteLoader/Renderer/AnimationPlayer/types/appConfig)
 │          ├─ pet2d/ai/* (PetAIController / Executor / Provider / Intent / Context / LocalRules / Personality)
 │          └─ localStorage (wb-pet-settings / wb-pet-position)
 ├─ router/index.ts ── stores/auth.ts + lazy views/layouts
 ├─ DefaultLayout.vue ── stores/indexStore, auth, identityReset, useSidebarResize/Header, useInboxCenter
 │     ├─ views via KeepAlive + RouterView name=sidebar
 │     ├─ AiChat.vue (Teleport #fab-dock) ── useAIChat.ts
 │     │      ├─ api/ai.ts ── lib/common.ts apiCall/authFetch ── lib/sse.ts openSSE ── Go /api/ai/*
 │     │      └─ AiRailPanel / AiMessage / AiComposer / ToolCallList / AiApprovalBar
 │     └─ UI: ModalShell / FileContextMenu / PromptModal / User menu ModalShell
 └─ Go backend (internal/server/routes.go, internal/db, internal/config)
      ├─ AI endpoints ── config.AI.Chat gateways / aiTools / aiApprovalHub / memories / RAG / audit / ai_runs
      ├─ Todos / Files / Shares / Jobs / Pipeline / Inbox / Admin REST
      └─ schedule.EventBus (process-local) ── EmailNotifier ── SMTP + mail_logs + inbox_messages
```

- **【现状】** 业务模块之间主要靠模块级 store + 直接 `api/*` 调用 + 少量 `window` 自定义事件协作；**没有面向桌宠/平台的统一事件总线、没有统一页面注册表、没有统一 UI 几何服务、没有统一 Action 权限层**。
- **【现状】** `frontend/src/components/ai/AiChat.vue` 与 `PetLayer.vue` 仅通过 `usePetUi.ts`（打开宠物设置）和 `#fab-dock`/`.ai-panel` 几何避让发生弱耦合；两者没有共享对话状态；这是有利现状，未来 Living Pet 聊天应保持独立。

---

## 2. Living Pet 总体架构图

### 2.1 设计原则

1. **不改写现有引擎**：`Pet2D` 继续 Canvas/Sprite Sheet；`PetLayer` 继续唯一位置/物理/交互/语义行为宿主；角色 `calico-cat` 与 11 动作素材不变。
2. **宿主适配而非接管**：Living Pet Runtime 通过 `PetLayerAdapter/PetHostAdapter` 与 PetLayer 通信，不直接读写 `pos`、ref、DOM、Canvas。
3. **单一调度/单一状态源**：自主行为仍由 `PetLayer.scheduleNext()` 消费意图；Runtime 不创建第二套动作调度器，不复制 `PetState` 状态机；World Engine 只给几何/路径建议，最终物理与权限校验在 PetLayer。
4. **行为 AI / 对话 AI / 任务 AI 分车道**：各自上下文、预算、队列、接口与权限；共享底层 Provider 传输/网关与统一事件总线，不共享可变上下文与请求锁。
5. **事件驱动优先、DOM 最少化**：Awareness 优先订阅平台事件；仅 World Geometry 阶段读取只读几何（元素类型/边界/可访问名称），不读取输入框值、密码、聊天正文、文件内容、业务正文。
6. **最小权限与逐次确认**：所有 AI 输出先 schema 校验；平台操作一律经 Action Gateway，L3 每次确认，L4 每次明确确认且不得历史放行；AI 永不直接调用 REST 或修改 DOM。
7. **视觉模拟不碰真实 DOM**：World Renderer 只在独立 Canvas/Overlay 上绘制副本/遮罩/特效；不改真实元素样式、结构、数据、表单、滚动位置。
8. **本地优先与可退化**：行为 AI 依赖本地规则；世界感知/建议/聊天/动作/关怀均有独立开关与降级；失败不阻塞现有桌宠/工作台功能。
9. **存储最小化与明确授权**：前端只存低敏 UI 偏好；同意、长期记忆、邮件关怀、跨设备状态由后端权威保存；默认不保存聊天/文件/输入/business 正文。
10. **可审计、可测试、可回退**：每个阶段有 kill switch、回归基线（65 项回归 + 第六阶段 55 纯逻辑/31 UI + 新增专项）、构建隔离/隐私断言。

### 2.2 总体架构图

```text
                         ┌──────────────────────────────────────────────────────────────┐
                         │             Workbench Business Modules (不改造成依赖桌宠)       │
                         │ views/*, components/{file,todo,inbox,pipeline,ai,admin,...}    │
                         │ 通过现有 api/* → apiCall/authFetch → Go Backend REST            │
                         └───────────────┬──────────────────────────┬───────────────────┘
                                         │ 可选 typed 语义事件       │ 自动网络事件（apiCall hook，规划）
                                         ▼                          ▼
  ┌──────────────────────────────────────────────────────────────────────────────────────────────┐
  │                    frontend/src/platform/events/  （规划：中性平台事件总线）                    │
  │  EventBus (内存，类型化) + 隐私分级 + 节流/聚合 + 可选本地 ring buffer（仅非敏感短期事件）          │
  │  不依赖 Pet 组件；业务模块只依赖此中性模块，不依赖 living-pet runtime / PetLayer                  │
  └──────────────────────────────────────────────────────────────────────────────────────────────┘
                                         │ subscribe (runtime owner)
                                         ▼
  ┌─────────────────────────────── frontend/src/living-pet/ （规划） ─────────────────────────────┐
  │                                                                                               │
  │  ┌─────────────────┐     ┌───────────────────────┐     ┌──────────────────────────────┐      │
  │  │ Pet Runtime     │────▶│ Pet Awareness         │────▶│ Pet AI Brain                  │      │
  │  │ 生命周期/调度器/ │     │ 路由/页面/活动/业务事件 │     │  Behavior lane (复用第六阶段)   │      │
  │  │ 事件协调/状态/   │     │ 只读 UI 几何摘要/空闲    │     │   Chat lane (规划)             │      │
  │  │ 单标签 leader    │     │ 隐私脱敏/授权门控        │     │   Advisor/Task lane (规划)      │      │
  │  └──────┬──────────┘     └──────────┬────────────┘     └────────────┬──────────────────┘      │
  │         │                            │                               │                         │
  │         │                 ┌──────────▼────────────┐     ┌────────────▼──────────────┐          │
  │         │                 │ Pet World Engine      │     │ Pet Personality / Emotion  │          │
  │         │                 │ ElementScanner        │     │ 性格/情绪/亲密度/关系状态    │          │
  │         │                 │ WorldGeometry         │     │ (由前端权威;后续可选后端同步)  │          │
  │         │                 │ SurfaceGraph/Collision│     └────────────────────────────┘          │
  │         │                 │ PathPlanner/CoorConv  │                                             │
  │         │                 └──────────┬────────────┘                                             │
  │         │                            │ geometry/path suggestions                               │
  │         │                 ┌──────────▼────────────┐     ┌──────────────────────────────┐      │
  │         │                 │ Pet Interaction       │◀───│ Pet Memory                    │      │
  │         │                 │ 气泡/聊天窗/通知/反馈   │     │ 短期会话/临时事件/授权长期记忆  │      │
  │         │                 └──────────┬────────────┘     └──────────────┬───────────────┘      │
  │         │                            │                                 │                      │
  │         │                 ┌──────────▼────────────┐     ┌──────────────▼───────────────┐      │
  │         │                 │ Pet Advisor           │     │ Pet Care                      │      │
  │         │                 │ 证据化操作建议/低效识别 │     │ 工作时长/休息提醒/授权邮件     │      │
  │         │                 └──────────┬────────────┘     └──────────────┬───────────────┘      │
  │         │                            │ suggestions                     │ consent/jobs       │
  │         │                 ┌──────────▼─────────────────────────────────▼───────────────┐      │
  │         │                 │ Pet Action Gateway                                         │      │
  │         │                 │ ToolRegistry / Schema / Policy L0-L4 / Confirmation / Audit │      │
  │         │                 └──────────┬─────────────────────────────────┬───────────────┘      │
  │         │                            │ validated tool call             │                       │
  │         │                 ┌──────────▼────────────┐     ┌──────────────▼───────────────┐      │
  │         │                 │ existing REST APIs /   │     │ World Renderer Overlay        │      │
  │         │                 │ Go Action Gateway(规划) │     │ Canvas 视觉副本/遮罩/特效(规划) │      │
  │         │                 └────────────────────────┘     └──────────────┬───────────────┘      │
  │         │                                                               │ only visual copy      │
  │         ▼                                                               │ (never real DOM)      │
  │  ┌──────────────────────────────────────────────────────────────────────▼───────────────┐      │
  │  │ PetLayer Adapter / PetHostAdapter（规划，实现窄端口）                                  │      │
  │  │ getSnapshot / submitIntent / canAccept / notifyInteraction / setWorldMode / pause/dispose │      │
  │  └───────────────────────────────────┬──────────────────────────────────────────────────┘      │
  └──────────────────────────────────────┼─────────────────────────────────────────────────────────┘
                                         │ 只通过既有受保护入口/窄端口（不直接改 pos/ref/DOM）
  ┌──────────────────────────────────────▼─────────────────────────────────────────────────────────┐
  │ PetLayer.vue（现有，唯一位置/物理/交互/语义行为控制者）                                          │
  │  └─ Pet2D.vue（现有，唯一 Sprite Sheet/Canvas 渲染/动画播放）                                    │
  │        └─ pet2d/ai/*（Behavior lane 基础；Mock/真实 Provider；本地规则兜底）                      │
  └────────────────────────────────────────────────────────────────────────────────────────────────┘
                                         │
                    （规划、按阶段逐步引入的最小 Go 接口）
  ┌────────────────────────────────────────────────────────────────────────────────────────────────┐
  │ Go Backend（现有 + 未来受控扩展，本次不修改）                                                     │
  │ 现有：鉴权 / REST / config.AI.Chat 网关 / aiChatCompletionWith / schedule.EventBus / EmailNotifier │
  │ 未来（各自独立、尚未实现）：/api/pet/think（行为）、/api/pet/chat（聊天）、/api/pet/advisor（建议）、 │
  │       /api/pet/task（任务理解）、/api/pet/actions/*（后端强制权限+确认票据）、/api/pet/memories（独立 │
  │       pet_memories）、/api/pet/consents|preferences|care（授权/偏好/关怀；均需单独评审/迁移批准）    │
  └────────────────────────────────────────────────────────────────────────────────────────────────┘
```

### 2.3 数据流主链路（目标）

1. 用户操作/业务 API → 中性事件总线发布 `user.activity` / `business.action.*` / `route.changed` 等；
2. Runtime 调度：Awareness 维护精简上下文 →（按开关）World Engine 采集只读几何 → Brain 上下文构建器按车道选择允许切片；
3. Behavior lane：本地规则持续主导；AI 仅在节流/预算/授权内异步决策，输出严格 `PetIntent` → PetHostAdapter 最终门禁执行；
4. Chat lane：用户显式打开宠物聊天并发送消息才发起请求；流式回复在 Interaction UI；不默认写长期记忆；
5. Advisor lane：基于事件/规则证据生成建议（L1），只有用户接受才通过 Action Gateway 执行（若允许且权限满足）；
6. Task lane：自然语言命令 → 结构化 plan/tool proposal → Action Gateway schema/权限/确认/执行 → 结果回传；
7. Personality/Emotion：行为与聊天结果更新关系/情绪；情绪只影响表达与语气，不强迫互动、不作为发邮件理由；
8. World Renderer：仅在用户同意/启用恶作剧时绘制视觉副本；不改变任何业务 DOM；
9. Care：本地工作时长/休息提醒；邮件关怀仅在后端有独立同意+频率+静默时段+退订控制时由后端定时任务发送；
10. 全部事件/请求在路由隐藏、登出、组织切换、卸载、权限关闭时立即取消/清理/清缓存。

---

## 3. 现有系统与未来系统关系图

```text
现有且长期保持不变（底层/宿主）           过渡适配层（新增，薄）                   未来新系统（按阶段）
──────────────────────────────       ─────────────────────────   ────────────────────────────────────
Pet2D.vue / pet2d/core/*          ◀── 直接保留，不接 Runtime        （不新增渲染引擎）
Pet2D 素材/assets/calico-cat      ◀── 直接保留                      World Renderer 不修改素材
PetLayer.vue（位置/物理/行为状态）  ◀── PetHostAdapter（窄端口）      Runtime/Awareness/Brain/World/Action/Care
pet2d/ai/*（行为引擎基础）          ◀── Behavior lane 直接复用/委托   Brain 增加多车道与上下文，不改原契约
App.vue / router / DefaultLayout   ──▶ 只读：路由事件/页面可见性/容器  Runtime 注册与生命周期；不改布局结构
stores/auth + apiCall/authFetch    ──▶ 只读/事件钩子：认证、网络事件   Action Gateway 复用认证/REST/错误信封
现有业务视图/组件                  ──▶ 可选 emit 中性领域事件（不依赖pet）  Awareness/Advisor/World 订阅
ModalShell/DrawerShell/ConfirmHost ──▶ UI 复用（确认/弹窗/设置）      Action Gateway 确认、Interaction UI、同意面板
useInboxCenter/NotificationCenter   ─▶ 可桥接为平台通知/收件箱事件     Care/Interaction 复用通知面，不改现有轮询
Go routes/auth/AI gateway/helper   ◀── 受控新增 /api/pet/* 接口       AI Provider、Care 后端、Action 后端（分阶段）
Go schedule.EventBus/EmailNotifier ◀── 复用现有底层（SMTP/调度/记录）  Care 邮件需独立同意与任务，不复用 task_email 语义
SQLite migrations（现状到 000031）  ◀── 本次不改；未来分阶段新增迁移   偏好/同意/宠物记忆/关怀/动作确认（需批准）
platform/events/（新增中性事件总线）◀── 业务模块只依赖它               Runtime/Awareness 等订阅；Pet 不反向依赖业务视图
```

**关系约束**：
- 业务模块 **不得** 直接依赖 `PetLayer.vue`、`living-pet/*` 或桌宠组件；如需上报领域事件，只依赖中立的 `frontend/src/platform/events/`（【规划】）。
- PetLayer **不得** 依赖业务视图/后端 DB；只依赖 `Pet2D`、`pet2d/ai` 行为基础、UI 通用组件、中性事件/Adapter 接口。
- Living Pet Runtime **不得** import/ref 访问 `PetLayer` 内部响应式状态；所有命令走 Adapter。
- 旧 AI 对话面板（`AiChat.vue`/`useAIChat.ts`）与 Living Pet 聊天独立；共享仅限后端网关凭据/底层调用封装，不共享会话/上下文/审批自动放行。

---

## 4. 完整目标目录结构

> 本次**只创建本报告**；以下仅 4A 已存在，4B/4C 均未创建。路径 `frontend/src/living-pet/` 为高层系统目录；`frontend/src/pet2d/` 保留底层角色渲染与现有 AI 行为基础。不要为目录完整性一次性创建空文件。

### 4.1 目录规划表

| 目录/文件 | 类别 | 职责 | 主要依赖 | 创建时机 |
|---|---|---|---|---|
| `frontend/src/pet2d/core/*`、`components/Pet2D.vue` | **A 已存在可复用** | Sprite Sheet 加载/Canvas/动画/受控渲染 | 无业务依赖 | 不改 |
| `frontend/src/pet2d/assets/calico-cat/*`、`config/manifest.json` | **A** | 正式角色素材/manifest | Vite glob | 不改/不重制 |
| `frontend/src/pet2d/ai/{PetAIController,PetContext,PetIntent,PetIntentExecutor,PetPersonality,PetLocalRules,PetAIProvider,MockPetAIProvider}.ts` | **A** | 第六阶段行为 AI 引擎与本地规则 | 纯 TS | 保留；阶段 7/8 增加适配扩展，不复制 |
| `frontend/src/components/pet/PetLayer.vue` | **A（宿主）** | 唯一位置物理交互行为宿主 | Pet2D/AI/UI/auth/router | 阶段 7 起最小适配钩子 |
| `frontend/src/composables/usePetUi.ts`、`frontend/src/lib/petSound.ts` | **A** | 设置弹窗桥/音效 | — | 保留，阶段 18 前扩展设置/同意 UI 调用点 |
| `frontend/src/components/ui/*`、`lib/confirm.ts`、`lib/modalEsc.ts`、`composables/useToast.ts`、`components/shell/NotificationCenter.vue`、`composables/useInboxCenter.ts` | **A** | UI 基础/确认/Toast/站内信通知 | Vue/tokens | 复用；按需添加确认/设置扩展（不重设计） |
| `frontend/src/stores/{auth,identityReset,indexStore,todoStore,adminStore}.ts`、`lib/common.ts`、`api/*` | **A** | 认证、状态、API 客户端 | axios-free fetch | 复用；阶段 7 通过事件桥/包装接入，不重写业务 |
| `frontend/src/router/index.ts`、`layouts/DefaultLayout.vue`、`App.vue`、`views/mobile/*` | **A** | 路由/布局/页面容器 | Vue Router | 复用；阶段 7 可增加极少量事件桥/Overlay root |
| `frontend/src/platform/events/{types.ts,bus.ts,domain.ts,privacy.ts}`（**【规划】中性平台事件总线**） | **B 新增（阶段 7）** | 类型化事件总线/隐私分级/节流/短期 ring | 无 Vue/无 pet 依赖 | 阶段 7 |
| `frontend/src/views/*` / 业务组件的事件 emit 接入 | **B（渐进）** | 在关键业务操作发行领域事件；不在每个组件引入桌宠 | `platform/events` | 阶段 7 起按需选取关键操作，不一刀切 |
| `frontend/src/living-pet/runtime/` | **B（阶段 7）** | `PetRuntime` 生命周期、模块注册/销毁、调度器、运行状态、页面可见性、多标签 leader、全局预算协调、功能开关/诊断 | `platform/events`, `adapter`, `awareness`, `brain` 等接口 | 阶段 7 先建最小可用（不含后续空模块） |
| `frontend/src/living-pet/awareness/` | **B（阶段 7）** | 路由/页面/用户活动/空闲/业务事件归一化、上下文供给、只读几何请求门面、隐私脱敏 | `platform/events`, `router`, `DefaultLayout` 页面可见性桥 | 阶段 7 |
| `frontend/src/living-pet/adapter/` | **B（阶段 7）** | `PetLayerAdapter`/`PetHostAdapter` 接口、类型、连接注册、兼容现有 behavior AI 的桥 | `lib/common` 类型、无 PetLayer 实现（实现留在 PetLayer） | 阶段 7 |
| `frontend/src/living-pet/brain/` | **B（阶段 8+ 行为；11 聊天；12/15 任务）** | `PetAIBrain`、`lanes/{behavior,chat,task,advisor}`、上下文构建器、Provider 适配、预算与降级；行为 lane 包装现有 `PetAIController` | `pet2d/ai/*`, `awareness`, `memory`, `personality` | 阶段 7 仅定义接口/包装行为 lane；聊天/任务按阶段 |
| `frontend/src/living-pet/personality/` | **B（阶段 10）** | 性格/情绪/亲密度/关系状态；单一状态源与衰减/事件更新；导出给行为/聊天/UI | `platform/events`, `memory`（授权） | 阶段 10；此前继续现有静态性格/内部情绪 |
| `frontend/src/living-pet/memory/` | **B（阶段 11 短期；16 长期）** | 短期会话上下文、临时事件 ring、独立 `pet_memories` 长期记忆客户端/授权门控/查看删除清空（**ADR-04：不复用现有 `memories`**） | `platform/events`, `api/pet/memories`（规划）、未来 `pet_memories` | 阶段 11 短期（内存）；阶段 16 长期（需后端接口/独立迁移批准） |
| `frontend/src/living-pet/world/` | **B（阶段 8-9）** | `ElementScanner/WorldGeometry/BoundingBox/CollisionDetector/SurfaceGraph/PathPlanner/CoordinateSpace`、动画/滚动跟踪 | DOM `getBoundingClientRect`（只读）、`platform/events` | 阶段 8 只读；阶段 9 规划器 |
| `frontend/src/living-pet/interaction/` | **B（阶段 11；7 可加事件气泡）** | 短气泡、宠物聊天窗口、主动交流/通知/反馈；复用 UI tokens/ModalShell/Drawer/确认组件 | `ui/*`, `brain/chat`, `personality`, `memory` | 阶段 7 可先有事件驱动短提示（可选）；聊天阶段 11 |
| `frontend/src/living-pet/advisor/` | **B（阶段 12）** | 规则/事件证据分析、低效路径识别、建议生成与冷却/反馈 | `platform/events`, `awareness`, `brain/task`（可选） | 阶段 12 |
| `frontend/src/living-pet/action/` | **B（阶段 15）** | `ActionGateway/ToolRegistry/Permission/Confirmation/Result`；分级 L0-L4；**ADR-03：权限校验与确认票据必须在后端强制**，前端只负责提议/确认 UI/取消/结果展示 | `ui/*` confirm, `platform/events`, 未来后端 `/api/pet/actions/*` | 阶段 15；L3/L4 后端方案评审通过前不得提前执行 |
| `frontend/src/living-pet/renderer/` | **B（阶段 13；阶段 8/9 仅几何）** | `WorldRenderer`、Overlay 层管理、`data-living-pet-copy` 视觉描述符、遮罩、碎片/搬运特效；**ADR-07：仅 base 普通页面非交互非敏感 opt-in 元素，`pointer-events:none`，不处理 Modal/Drawer/Popover** | `world`, Canvas 2D, tokens | 阶段 13；阶段 7-9/12 不建，禁止提前建空 engine |
| `frontend/src/living-pet/care/` | **B（阶段 14）** | 工作会话计时、休息提醒、静默时段/频率本地控制、独立 opt-in 关怀邮件客户端（邮箱验证/暂停/退订；ADR-05） | `platform/events`, 未来 `api/pet/care`（规划）, `ui`/inbox | 阶段 14；邮件需后端独立同意/验证/服务端任务与迁移评审通过 |
| `frontend/src/living-pet/ui/` | **B（阶段 10/16 扩展）** | Living Pet 独立设置/同意管理/记忆管理/关怀设置面板；复用 `ModalShell`/tokens，不改现有设置视觉体系 | `ui/*`, stores/consent API, `runtime` | 阶段 10/16 按需；阶段 7 先扩展现有 pet settings 最小开关 |
| `frontend/src/living-pet/testing/` | **B（阶段 7 起）** | 类型化 Mock 事件/Provider、场景脚本、时钟/几何 fixture（不放生产 bundle） | dev-only | 阶段 7 起；与现有 `/tmp` CDP 回归并存 |
| `frontend/src/living-pet/debug/` | **C 暂不创建** | 调试面板/可视化几何/事件流 | — | 阶段 18 或调试需要时，不提前建空目录 |
| `frontend/src/living-pet/experiments/` | **C 暂不创建** | 未审核实验 | — | 禁止提前创建 |
| `frontend/src/components/pet/PetLayer.vue` 拆分多文件/重写 | **C 禁止** | — | — | 不进行；通过 Adapter 渐进 |
| `internal/server/aipet*.go`、`/api/pet/*` 真实 Go 改动 | **C（本阶段禁止；后续受控）** | 行为/聊天/网关/记忆/关怀接口 | Go 现状 | 阶段 6 真实接口需单独审核；其余按对应阶段批准 |
| `internal/db/migrations/000032+...` | **C（本阶段禁止；后续分阶段）** | 偏好/同意/长期记忆/关怀/动作确认表 | SQLite | 阶段 14/15/16 等逐阶段单独批准 |
| `frontend/scripts/gen-calico-cat-2d.py` → `frontend/scripts/pet2d/gen-calico-cat-2d.py` | **A（已存在）** | 角色离线生成脚本（不参与打包） | Python/PIL | 保留 |
| `frontend/src/pet2d/docs/*`、`docs/LIVING_PET_ARCHITECTURE_V2.md` | **A/B** | 架构/设计/阶段报告 | — | 本报告新增；后续阶段补报告 |

### 4.2 完整目标树（规划示意；未创建）

```text
frontend/src/
├── platform/                      # 【规划，阶段7】中性平台事件总线，业务模块唯一可依赖的事件 API
│   └── events/                    # types.ts / bus.ts / domain.ts / privacy.ts（暂不建空文件）
├── living-pet/                    # 【规划，阶段7起】高层 Living Pet 系统
│   ├── runtime/
│   ├── awareness/
│   ├── adapter/
│   ├── brain/                     # lanes/{behavior,chat,task,advisor}（按阶段创建）
│   ├── personality/
│   ├── memory/                    # short-term / long-term（按阶段创建）
│   ├── world/                     # scanner / geometry / surface / path（阶段8-9）
│   ├── interaction/
│   ├── advisor/
│   ├── action/
│   ├── renderer/                  # 阶段13才创建
│   ├── care/                      # 阶段14才创建
│   ├── ui/                        # 阶段10/16按需
│   └── testing/                   # dev-only
├── pet2d/                         # 现有：引擎 + 素材 + 行为AI基础 + docs（保留）
├── components/pet/PetLayer.vue    # 现有宿主（仅最小适配钩子）
├── components/ui/…                # 现有 UI 基础（复用/按需扩展，不重建）
├── stores/ api/ lib/ router/ layouts/ views/  # 现有工作台（只读/最小事件桥）
└── …
docs/
├── 12-pet-design.md               # 现有
├── LIVING_PET_ARCHITECTURE_V2.md  # 本次新增（唯一新增文件）
└── …                              # 后续阶段报告按需
internal/                          # 现有 Go 后端（本次不改；未来受控接口按阶段批准）
```

---

## 5. 各模块职责、输入、输出和依赖

### 5.1 模块总表

| 模块 | 职责 | 输入 | 输出 | 依赖 | 明确不负责 |
|---|---|---|---|---|---|
| **Pet Runtime**（规划） | 生命周期、模块初始化/销毁、事件协调、统一调度、运行状态、页面可见性、全局预算/限流、leader（多标签）、功能开关/诊断 | 中性事件总线事件、路由/可见性、配置/consent、Adapter 快照 | 模块生命周期、调度 tick/任务、`runtime.state.changed`、命令到 Brain/World/Interaction/Action/Renderer/Care、`pet.*` 协调事件 | `platform/events`, adapter 接口、各模块接口、router/auth（只读） | 不控制位置/物理/Canvas/DOM；不实现第二套动作调度器/状态机；不直接调用业务 API |
| **Pet Awareness**（规划） | 感知当前路由/页面/模块、用户活动/空闲、业务操作成功/失败、页面切换；维护已授权上下文；隐私脱敏/过滤；向 World 发起只读几何请求；向 Brain 提供上下文切片 | `route.changed`、`page.mounted/unmounted`、`user.activity/idle`、`business.action.*`、`pet.interaction`、`visibility`、窗口焦点；WorldGeometry 摘要 | `awareness.context.updated`（内部）、标准化活动/业务事件、`PetContext` 片段、空闲状态、页面注册信息 | `platform/events`, router, DefaultLayout 桥、api hook 事件、World 接口（只读） | 不读输入框值/密码/聊天正文/文件正文/无关业务文本；不持久化业务事件；不直接操作桌宠 |
| **Pet AI Brain**（规划） | 统一管理行为/聊天/建议/任务决策；多车道上下文构建、Provider 调度、schema 校验、预算/限流/取消/退避/降级；复用第六阶段行为基础 | Awareness 上下文、World 摘要（可选）、Memory（授权）、Personality/Emotion、用户输入（聊天/任务）、系统能力/工具 schema | 严格校验后的行为 `PetIntent`、聊天消息/流式文本、建议对象、任务计划/工具调用提议；`pet.intent.created/rejected` 等事件 | `pet2d/ai/*`（behavior）、Provider（计划 HTTP）、`memory`, `personality`, `awareness`, `platform/events` | 不直接改 PetLayer/DOM/坐标/Canvas/REST/工具执行；不跨车道共享可变上下文；不绕过 Action Gateway |
| **Pet Personality**（规划） | 基础性格、当前情绪、情绪变化/衰减、亲密度、用户关系状态；性格影响行为偏好权重（经审核）与聊天语气；情绪不作为强迫/邮件理由 | 用户交互、行为完成、聊天结果（非全文）、时间/孤立事件（经规则）、用户设置 | 性格快照/情绪状态/关系等级；`pet.emotion.changed`；供 Brain/Interaction 的提示与风格参数 | `platform/events`, `storage`/后端同步（阶段10/16），Memory 授权引用 | 不直接驱动 UI/DOM/AI 请求；不保存无授权内容；不制造焦虑/成瘾式提醒；不改变原始本地规则概率除非版本化验证 |
| **Pet Memory**（规划） | 短期会话上下文（内存/会话存储）、临时事件记忆（内存 ring）、用户授权长期记忆（**独立 `pet_memories`，ADR-04**，只增显式/可管理）；提供查看/删除/关闭/清空；按同意门控读写 | 聊天/任务显式事实、用户手动记忆、授权状态；短期事件/交互摘要 | 记忆检索结果（受限注入）、记忆变更事件；独立长期记忆 API（规划） | `storage`/未来后端 `/api/pet/memories`、`pet_memories`（独立表）、consent、`platform/events` | 不默认保存聊天正文/文件/输入/business 正文；不复用现有 `memories`/AI 自动抽取记忆；不跨用户/组织泄漏 |
| **Pet World Engine**（规划） | 只读理解 Workbench UI：元素扫描、几何、边界框、障碍、表面图、路径规划、坐标转换；处理滚动/缩放/resize/动态/遮挡/页面切换 | DOM 只读查询（选择器/可访问名/rect/computed style）、路由/页面变化、滚动/resize/DPR、隐私标记、允许扫描开关 | 不可变 `WorldGeometry` 快照、元素世界/Overlay 坐标、`SurfaceGraph`、`PathPlanner` 路径/可达点、`world.geometry.updated` | DOM API、`platform/events`, Awareness 路由/页面、consent/feature flag | 不修改 DOM；不控制 PetLayer 物理/位置；不读取敏感文本/值；不创建持续高频 Observer 无预算 |
| **Pet Interaction**（规划） | 短气泡、完整聊天界面、主动交流、通知、用户交互反馈；区分短气泡/聊天避免打断；输入/输出隐私边界；与现有 Toast/NotificationCenter/AiChat 并存不冲突 | Brain 输出（合法文本/意图）、PetLayerAdapter 交互事件、Awareness 上下文、通知/收件箱事件、确认流程 | 气泡/聊天消息 UI、用户输入事件、确认/拒绝事件、通知呈现 | `ui/*`, tokens, `brain/chat`, `personality`, `memory`, `platform/events` | 不直接发 AI 请求（经 Brain）；不直接执行工具（经 Action Gateway）；不修改现有 AI 面板状态 |
| **Pet Advisor**（规划） | 发现低效操作路径/可用功能/用户遇到的问题；基于可解释事件/规则/语义证据给建议；用户反馈/冷却 | `business.action.*`、route/page、user.activity/idle、用户明确偏好/目标、规则分析证据、可选 World 几何（与动作相关的 UI 元素） | 建议对象（含证据引用、置信度、适用动作/工具提议）、`pet.advisor.suggestion`、用户接受/忽略反馈 | `platform/events`, `awareness`, `brain/task`（可选）, `action`（若建议需执行） | 不仅凭点击次数猜测意图；不自动执行；不频繁打断；不保存敏感正文 |
| **Pet Action Gateway**（规划） | 平台能力注册/工具 schema/权限 L0-L4/确认/取消/幂等/执行结果/最小审计；**ADR-03：后端强制权限校验 + 服务端单次确认票据**；AI 工具提议唯一出口 | Brain 产出的结构化 tool proposal、用户确认/取消、用户权限/组织上下文、consent、当前路由/上下文 | 权限判定、确认请求/结果、由**后端 Action Gateway**执行并返回结果、标准化 `pet.action.*`、最小审计元数据 | `ui` confirm/modal, `platform/events`, `auth/RBAC`, 未来后端 `/api/pet/actions/*` 与现有业务执行函数（只在后端复用） | 不绕过服务端权限校验；前端确认 UI 不是安全边界；L3/L4 不得历史放行；不执行任意代码/未知工具；不把 AI 原始文本当参数执行 |
| **Pet World Renderer**（规划） | 独立 Overlay 视觉层：UI 元素视觉副本、拆解/搬运/推拉/碎片/遮挡动画；仅视觉模拟；不改真实 DOM/数据。**ADR-07：V1 仅普通页面上的非交互、非敏感、显式 opt-in 元素；Overlay 始终 `pointer-events:none`，不拦截点击；不处理 Modal/Drawer/Popover** | WorldGeometry 快照、`data-living-pet-copy` 视觉描述符（渐进 opt-in）、prank 指令/用户开关、pet 位置/事件 | Overlay Canvas 帧、`pet.prank.*` 视觉事件、停止绘制即恢复 | Canvas 2D、`world`, `runtime`, tokens、consent | 不修改真实 DOM/表单/样式/数据/业务状态；不截图/复制敏感区域；不拦截/吞掉点击；不覆盖交互元素；不处理 Modal/Drawer/Popover |
| **Pet Care**（规划） | 工作时长/休息提醒、长时间离开后的关怀逻辑、授权邮件关怀；**ADR-05：独立 opt-in（不复用 `task_email`），邮箱验证、频率限制、静默时段、暂停、退订、服务端授权校验**；情绪不作邮件理由 | `user.activity`/`user.idle`、工作会话（本地）、用户关怀设置/同意、后端调度/邮件结果（未来） | 本地提醒事件/气泡/通知；授权邮件请求（后端 future）；`care.reminder.triggered` | `platform/events`, `interaction`, future `/api/pet/care`, Go schedule/email（仅复用底层 SMTP/调度，独立同意/验证/任务） | 不绕过邮件同意/验证/退订/服务端校验；不使用情绪状态触发邮件；不把工作内容/聊天正文写邮件；不默认全局开启 |

### 5.2 关键接口草案（【规划】，不是现有代码）

```ts
// 【规划】Runtime 模块接口（frontend/src/living-pet/runtime/types.ts）
export interface PetRuntimeModule {
  readonly id: string
  init(ctx: PetRuntimeContext): void | Promise<void>
  start?(): void
  stop?(): void
  dispose(): void
}

export interface PetRuntimeContext {
  readonly events: PlatformEventBus
  readonly clock: PetClock
  readonly config: PetFeatureConfig
  readonly logger: PetDiagnostics
}

// 【规划】平台事件总线最小契约（frontend/src/platform/events/types.ts）
export interface PlatformEvent<T extends string = string, P = unknown> {
  id: string
  type: T
  ts: number
  source: string
  scope: { tabId: string; userId?: number; orgId?: number }
  privacy: 'public' | 'personal' | 'sensitive' | 'secret' // secret 不允许进入事件总线
  payload: P
  version: 1
}

export interface PlatformEventBus {
  emit<T extends string, P>(event: Omit<PlatformEvent<T, P>, 'id' | 'ts' | 'version'>): void
  on<T extends string, P>(type: T, handler: (ev: PlatformEvent<T, P>) => void): () => void
  onAny(handler: (ev: PlatformEvent) => void): () => void
}
```

**约束**：所有跨模块通信通过类型化接口；事件 handler 必须返回取消订阅函数；Runtime dispose 统一调用；禁止模块间直接持有可变内部对象。

---

## 6. `PetLayer.vue` 渐进式 Adapter 方案

### 6.1 当前架构（【现状】）

- `PetLayer.vue` 是唯一位置/物理/交互/语义状态源（见 1.1.2），内部直接持有：
  - 普通对象 `pos`、响应式 `state/mood/facing/pressed`、`busy`、各计时器、rAF `loop()`；
  - 设置 `settings` 与 `localStorage`；
  - `useRoute()`/`loggedIn` 的 `hostVisible`；
  - AI 控制器/执行器/Provider 实例（第 308–329 行）；
  - DOM 障碍查询 `.ai-panel,#fab-dock` 每 200ms；
  - 7 个 window/document 监听与 `onUnmounted` 清理；
  - UI 模板（launcher、pet、气泡、菜单、设置弹窗）与全部 CSS。
- 当前内部行为入口（后续 Adapter 映射目标）：
  - 允许/执行行为：`canExecutePetIntent`/`executePetIntent`（第 260–306 行）；
  - 状态/动作：`startWalk`、`arrived`、`playAction`、`goSleep`、`wake`、`touch`、`happyJump`、`resetTransientAction`、`scheduleNext`、`safeTarget`、`nudgeOutOfObstacles`、`bounds/applyTransform`；
  - 生命周期：`suspendForHostHidden`、`onVisibilityChange`、`onWindowResize`、`onUnmounted`；
  - 只读快照：`getAIHostSnapshot`、`pet2dRef.getSnapshot()/getBehaviorClipDurationMs()`。
- **现有兼容风险**：当前 `PetLayer` 直接 import/构造 AI provider，未来 Runtime 不应取代地再建一个 Provider/Controller；当前 `emotion` 在 `PetAIController` 内部、`mood` 在 `PetLayer`，未来人格/情绪服务需统一而不产生三套状态。

### 6.2 过渡期 Adapter 架构（【规划】，阶段 7 起）

```ts
// 【规划】frontend/src/living-pet/adapter/types.ts
export interface PetHostSnapshot {
  characterId: string
  position: { x: number; y: number }     // viewport CSS px（与 PetLayer pos 一致）
  facing: 'left' | 'right' | null
  behavior: string                       // PetState 文本（只读）
  mood: string
  busy: boolean
  dragging: boolean
  physics: 'ground' | 'walk' | 'run' | 'thrown' // 只读分类
  canAutonomous: boolean                 // 是否允许自主动作
  hostVisible: boolean
  pageVisible: boolean
  menuOpen: boolean
  reduceMotion: boolean
  worldMode: 'floor' | 'surface'         // 阶段9
  adapterVersion: number
}

export type PetHostCommand =
  | { type: 'behavior.intent'; intent: PetIntent }             // 复用现有 PetIntent 白名单
  | { type: 'world.moveTo'; targetViewport: { x: number; y: number }; path?: SurfacePathSegment[]; mode: 'walk' | 'run' }
  | { type: 'world.climb'; targetSurfaceId: string }
  | { type: 'world.resetFloor' }
  | { type: 'interaction.cancelAutonomous'; reason: string }

export interface PetHostCommandResult {
  accepted: boolean
  executed: boolean
  reason: string                         // host_blocked / invalid / busy / user_preempted / executed
}

export interface PetLayerAdapter {
  readonly id: 'calico-cat'
  getSnapshot(): PetHostSnapshot
  canAcceptAutonomousIntent(intent: PetIntent): boolean
  executeBehaviorIntent(intent: PetIntent): PetHostCommandResult
  submitCommand(command: PetHostCommand): PetHostCommandResult
  notifyInteraction(event: { kind: string; source: 'pet'|'world'|'user' }): void
  setWorldMode(mode: 'floor' | 'surface'): boolean
  pause(reason: string): void
  resume(): void
  subscribe(listener: (snapshot: PetHostSnapshot) => void): () => void
  dispose(): void
}
```

- **实现位置**：`PetLayer.vue` 内部在现有 setup 逻辑旁增加薄 `usePetHostAdapter()`（【规划】）；通过模块注册点 `registerPetHost(adapter)` 向 Runtime 暴露；`PetLayer` 仍是唯一写 `pos/state` 的地方。
- **注册/连接方式**：App 级（未来 `LivingPetRuntimeHost.vue` 或 `App.vue` 内 composable）初始化 Runtime；`PetLayer` `onMounted` 注册 Adapter，`onUnmounted` 调用 `unregister/dispose`。不通过深层 props/业务 store；避免 Runtime import `PetLayer.vue`。
- **现有行为 AI 的迁移策略**：
  - **阶段 7 保持现状**：`PetAIController` 仍由 `PetLayer` 内部持有并运行；Adapter 只将 `notifyInteraction` 等事件同步到 Runtime/Awareness，并允许 Runtime 只读快照；不改变行为 AI 请求节奏。要避免重复通知：由 Adapter 统一将 click/drag/wake 等归一化为一次事件，再决定是否调用现有 controller。
  - **阶段 8/9**：Runtime/Brain 不另建 behavior controller；Brain 的行为车道仍委托现有 `PetAIController`（或后续移入 `living-pet/brain/lanes/behavior` 的薄包装，复用同一配置/校验/本地规则）；出现新世界行为时优先通过 `adapter.submitCommand({type:'world.*'})`。
  - **阶段 10**：Personality 成为情绪/关系信息来源；`PetAIController` 的 `emotion` 迁移为注入读取（旧 `getEmotion()` 可保留为兼容快照），`PetLayer.mood` 仍为表现层映射（动作/视觉 mood），不混为同一业务状态。保留 `PetAIController` 公共 API 与已有测试。
  - **阶段 15**：Action Gateway 不通过 Adapter 改宠物状态；若动作产生宠物反馈（如开心）走 Brain/Personality 事件，不越权。

### 6.3 最终 Runtime 与 PetLayer 的关系（【规划】）

- **最终职责**：
  - `PetLayer` = **Embodiment Host（唯一呈现宿主）**：继续持有 Canvas 桌宠的视口位置、重力/边界/拖动/抛掷物理、`PetState` 语义状态、点击/菜单/气泡/音效/当前设置弹窗外壳；以及所有用户交互优先级。`Pet2D` 不变。
  - `Living Pet Runtime` = **外挂大脑与平台生命体系统**：感知、AI Brain、人格/情绪/记忆、世界引擎、互动文案/聊天、建议、动作网关、视觉渲染、关怀。
  - `PetLayerAdapter` = 二者之间唯一通道：快照只读、命令受控、交互事件通知、暂停/恢复/销毁；Runtime 不能 `ref` 访问 `pos`/`state`、不能直接 DOM 修改或新增循环。
- **世界移动（阶段 9）**：World Engine 计算 `SurfaceGraph/PathPlan`（只读几何 + 约束），PetHostAdapter 将经校验的目标/路径段提交给 `PetLayer`；`PetLayer` 在既有 rAF `loop()` 中沿路径移动（使用其既有位置/碰撞/边界/动画状态），用户拖动/抛掷/菜单/隐藏随时抢占并取消路径；若 World Engine 不可用/无路径/`reduceMotion`/大跨度，回退原 `bounds()+safeTarget()` 地面漫游。`PetLayer` 仍有最终否决权，World Engine 不直接改 `pos`。
- **Adapter 状态**：每个 Snapshot 带 `adapterVersion`；Runtime 仅在 `hostVisible`/`pageVisible` 时驱动；路由隐藏/卸载由 PetLayer 自己清理并通知 Adapter `subscribed` 监听者；Runtime 不会在 PetLayer 销毁后继续持有已释放对象的引用（dispose 解绑、清空缓存）。

### 6.4 避免重复调度器/重复状态机（硬规则）

1. **动作调度唯一**：只有 `PetLayer.scheduleNext()` 可以安排下一个自主行为；Runtime 调度器只调度 AI 请求、事件批处理、几何刷新、提醒、建议分析，**不得调用 `startWalk/playAction/setState` 或设置动作定时器**。
2. **状态源唯一**：`PetState` 只存在 `PetLayer.state`；Runtime/Awareness 只保留只读投影（如需快照缓存，需 `adapterVersion` 校验，不驱动 UI 状态机）。情感状态在阶段 10 前仍以 `PetAIController.emotion` + `PetLayer.mood` 现状为准；阶段 10 迁移为 Personality 单一源，PetLayer 只做呈现映射，避免三处各自更新。
3. **意图执行唯一**：行为意图只能经 `PetIntentExecutor`/Adapter 最终门禁进入 PetLayer；AI 不直接写 `pos`/DOM；Action Gateway 只执行平台业务操作，不控制宠物物理。
4. **定时器/监听唯一登记**：PetLayer 现有 7 个全局监听和 rAF 保持；Runtime/Awareness 新增监听集中登记并在 dispose 注销；不在业务组件内注册宠物专用全局监听；禁止每帧/每组件新增 Observer。
5. **回归门槛**：每个阶段运行 65 项桌面回归 + 第六阶段 55 纯逻辑/31 UI；关键断言包括：AI 关闭/失败仍本地规则、用户拖动/菜单/一次性动作优先、页面隐藏/路由切换清理、生产隔离。

### 6.5 必须保持兼容的现有接口/行为

- `Pet2D.vue` controlled props / emits / `defineExpose` 方法签名（`setCharacter/loadBuiltin/loadCodexFiles/loadCodexFromUrl/unload/reload/trigger/wake/setFacing/getLoadedMeta/getSnapshot/getDiagnostics/getBehaviorClipDurationMs`）。
- `PetLayer.vue` 对外交互/状态约定：
  - localStorage：`wb-pet-settings`（含 `aiEnabled` 向后兼容，未来版本号扩展不破坏旧字段）、`wb-pet-position`。
  - DOM 约定：`.pet-host`、`.pet-launcher`、`.pet-layer`、`.pet` 及 `data-state/data-mood/data-character/data-ready`、`role="button"`、`aria-label`；右键菜单 `.pet-menu`、设置 `.pet-settings`（现有回归测试依赖）。
  - 菜单动作、单击/双击/拖动/抛掷/重力/睡眠/唤醒/静音/漫游/AI 面板避让、位置恢复、路由/登录/可见性清理。
- `frontend/src/pet2d/ai/*` 公共导出与默认配置、白名单动作/禁用动作、Provider 抽象、现有测试与 DEV `window.__petAI`（仅 DEV，生产须继续被裁剪）。
- `usePetUi.ts`（`petSettingsOpen/openPetSettings/closePetSettings`）与 AI 面板头部入口。
- z-index/UI Token 契约；`App.vue` 中 PetLayer 位置（未来可加 Overlay root，但不移动/重写 PetLayer）。
- `hostVisible` 当前范围（桌面已登录页；`/m`、`/s/`、`/login` 不显示）作为 **V2.1 正式 V1 范围（ADR-10）**：不接入 `/login`、`/s/`、`/m`；移动端/分享页永不启动 Living Pet Runtime 的后台请求/几何扫描/Overlay。

---

## 7. 统一事件总线设计

### 7.1 现状与问题（【现状】依据）

- **没有统一前端事件总线**：只有 ad-hoc `window.dispatchEvent(new CustomEvent(...))`：`workbench:ai-open/ask/prefill/open-session`、`aijobs:select/changed`（见 1.2.3）；无类型、无隐私分级、无生命周期管理、无事件回放/诊断。
- **Go 侧已有进程内事件总线**：`internal/schedule/bus.go` `EventBus`（topic：`TaskDue` / `TaskReminder` / `UserNotify`）仅用于后端调度/邮件，不是浏览器总线，且单进程内存；不能直接当作前端事件总线。
- **现有通知**：`useInboxCenter` 30s 轮询（`useInboxCenter.ts`），`NotificationCenter` 只显示未读；无实时业务事件流；`AiChat` SSE 仅对话/任务流。
- **业务事件缺失**：`apiCall`（`lib/common.ts:132`）统一出口但没有 success/failure 语义事件上报；各业务组件/侧栏/编辑区多次直接调用 API；要感知业务操作需在平台层增事件桥，而不是让业务模块依赖 pet。

### 7.2 目标事件总线设计（【规划】，阶段 7 起）

- **位置**：`frontend/src/platform/events/`（中性基础设施，无 Vue/无 pet UI 依赖）；业务模块仅 import `emitPlatformEvent`/类型；`living-pet` 订阅。
- **事件结构**（见 5.2 代码草图）：`id/type/ts/source/scope/privacy/payload/version`；必须通过注册表校验 payload、限制字符串长度/对象深度/大小（建议 ≤4KB，`world.geometry.updated` 单独走快照引用而非大对象）。
- **隐私等级**：
  - `public`：仅非个人运行状态（如运行时启用）；可广播到同标签 Runtime 诊断。
  - `personal`：路由/页面/用户操作汇总/情绪；仅内存，默认不落盘，不写日志原文。
  - `sensitive`：业务操作元数据（如文件名/任务 ID 摘要）；需用户授权感知且最小化，不进入长期记忆/日志；按需脱敏。
  - `secret`：密码、Token、聊天正文、文件正文、表单值、邮件正文、身份邮箱等——**禁止进入事件总线**；总线层提供 payload 校验/拒绝并默认不记录。
- **持久化**：
  - 默认不持久化；仅允许非敏感短期事件进入内存 ring buffer（如最近 50 条，用于 Advisor/短期上下文，路由/登出清空）；不写 localStorage/IndexedDB/后端，除非对应阶段明确授权（如 Care 设置/consent 单独存储）。
- **生命周期**：
  - Runtime init 时订阅；模块 stop/dispose 时退订；页面隐藏可暂停非必要处理；登出/组织切换/权限关闭时清空 ring/上下文；避免在业务组件挂载期间永久注册多余监听。
- **来源**：
  - 路由/页面：`router.afterEach` + `DefaultLayout` 可见性/KeepAlive 桥 + 页面可选注册（见 7.4）；
  - 用户活动：Runtime 全局单一节流监听（pointer/key/scroll/visibility/focus）+ PetLayer 交互通知；不每组件监听；
  - 业务动作：`apiCall` 统一自动埋点（低层 HTTP 事件，仅模板化 URL/method/status/code/duration，不存请求体/响应体）+ 关键业务流可选 emit 语义事件（`business.action.*` 带 `actionKey`、目标类型/ID 摘要，不正文）；
  - 宠物：PetLayerAdapter / Brain / Action Gateway / World Engine / Care。
- **现有自定义事件桥接**：阶段 7 在 Runtime 适配层订阅并翻译现有 `workbench:ai-*`/`aijobs:*` 为内部事件（或只使用新增事件），不修改 `AiChat.vue`/`TabBar` 等组件的事件名，逐步迁移；避免命名冲突，统一新事件前缀 `platform.*` 或严格 domain 名（下表）。
- **跨标签/跨端**：前端 EventBus 是本标签内存；跨标签通信在阶段 17 引入 `BroadcastChannel` + leader election（当前不存在）；后端事件到前端未来需 SSE/轮询桥（当前不存在通用浏览器事件流，不能假设实时）。

### 7.3 必须覆盖的 18 类事件（来源 / 数据结构 / 订阅者 / 生命周期 / 持久化 / 隐私）

| 事件类型 | 来源【规划】 | 建议 payload（字段） | 订阅者 | 生命周期/触发 | 持久化 | 隐私等级 |
|---|---|---|---|---|---|---|
| `route.changed` | `router.afterEach`（现有 `router/index.ts`） | `{fromPath,toPath,name,meta:{public,hideSidebar,requiresAdmin},fullPath?}`（不含 query 敏感值可仅 key） | Runtime、Awareness、World Engine、Interaction | 每次导航完成；同路由 query 变化是否触发由策略决定 | 否 | personal |
| `page.mounted` | 页面可见性桥（`DefaultLayout` KeepAlive 激活/首次挂载 + 可选页面注册） | `{pageId,routeName,path,title,keepAlive:true}` | Awareness、World、Advisor | 页面首次激活/KeepAlive 重新激活；不能靠 `onMounted` 单一判断 | 否 | personal |
| `page.unmounted` | 同上（KeepAlive `onDeactivated` + 真正 unmount 区分 `cached`） | `{pageId,routeName,path,cached}` | Awareness、World、Advisor、Interaction | 页面失活/销毁；触发几何失效/上下文清理 | 否 | personal |
| `user.activity` | Runtime 单一节流全局监听 + PetLayerAdapter | `{kind:'pointer'|'key'|'scroll'|'focus'|'pet-interact', activeMs, routeName, tsBucket?}`（不含键值/坐标明细） | Awareness、Care、World（按需） | 活跃时聚合节流（如 1–2s）；不发送每个按键 | 否（仅内存空闲状态） | personal |
| `user.idle` | Awareness 基于活动时间阈值计算（可配置，如 60s/5min） | `{idleMsBucket, sinceTs, routeName}` | Care、Awareness、Personality、Brain（可选） | 进入/离开空闲阈值的边沿触发；隐藏/失焦策略区分 | 否 | personal |
| `business.action.started` | `apiCall` 完成前统一埋点 + 关键业务流语义 emit | `{actionKey?,method,routeTemplate,resourceType?,resourceIdHash?,requestId,startedAt}`（无 body/url 参数值） | Awareness、Advisor、Interaction（可选）、诊断 | API 发出时；同请求带 requestId 关联 | 否 | sensitive（去标识后可为 personal） |
| `business.action.succeeded` | `apiCall` 成功返回后 + 语义 emit | `{requestId,actionKey?,status,code,durationMs,resourceType?,resourceIdHash?}` | Awareness、Advisor、Brain（可选，脱敏）、Interaction、Care（仅活动摘要） | 请求成功；禁止含响应 payload | 否（最多内存摘要 ring） | sensitive |
| `business.action.failed` | `apiCall` 抛错/401/网络异常后 | `{requestId,actionKey?,status,code?,durationMs,errorCategory:'auth'|'network'|'server'|'validation'|'unknown'}`（不含报错原文/敏感响应） | Awareness、Advisor、Interaction（可用 Toast）、诊断 | 请求失败/取消（取消单独 category） | 否 | sensitive |
| `pet.interaction` | PetLayerAdapter（点击/双击/拖动/悬停/唤醒/菜单/气泡交互） | `{kind:'click'|'double-click'|'drag-start'|'drag-end'|'hover'|'wake'|'menu'|'chat', source, ts}` | Brain behavior/chat、Personality、Interaction、Awareness | 用户交互时（Adapter 去重聚合；不重复 wake/click） | 否 | personal |
| `pet.emotion.changed` | Personality/Emotion 服务（阶段 10；之前可先由 PetAIController 快照映射） | `{from,to,intensity,reasonCode,ts}`（reasonCode 枚举，不含自由敏感文本） | Interaction、Brain、Advisor（仅限非强迫策略）、诊断 | 情绪变化/衰减；高频合并节流 | 否（若跨设备同步仅存当前值，需同意） | personal |
| `pet.intent.created` | Brain behavior lane / 任务规划器 | `{lane:'behavior'|'chat'|'task'|'advisor', intentId, schemaVersion, action/kind, priority, summary}`（原始长文本不广播） | Runtime 诊断、Action Gateway（仅 task/tool 提议）、pet.intention 记录（内存） | 模型输出通过 schema 校验后 | 否（诊断内存可保留最近 N 条脱敏） | personal |
| `pet.intent.rejected` | Brain schema 校验/安全策略/权限拒绝 | `{lane,intentId?,reason:'schema'|'forbidden_action'|'host_blocked'|'cooldown'|'consent_denied'|'budget',detailCode?}` | Runtime 诊断、Personality（不更新）、UI（可选提示） | 拒绝时；不记录被拒原文 | 否 | personal |
| `pet.action.requested` | Action Gateway | `{actionId,toolId,riskLevel,argsSummary,origin:'user'|'ai'|'advisor',confirmationRequired:boolean}`（不含密钥/敏感正文） | UI 确认、Runtime、Audit 桥（仅审批结果） | 每次工具提议进入 Gateway 时 | 仅运行时内存；审计事件后续结构化最小记录 | sensitive |
| `pet.action.confirmed` | Action Gateway（用户确认结果） | `{actionId,toolId,decision:'approved'|'rejected',confirmedAt,expiresAt?}` | Gateway 执行器、UI、审计 | 每次明确确认/拒绝；L4 无记住 | 否（确认记录通过现有审计/未来审计表，不存正文） | sensitive |
| `pet.action.completed` | Action Gateway 执行结束 | `{actionId,toolId,status:'succeeded'|'failed'|'cancelled'|'timeout',durationMs,errorCategory?,resultSummary?}`（summary 白名单，不存敏感返回） | UI/Interaction、Advisor、Runtime、Care（若相关） | 执行结束/取消/超时 | 可选最小审计元数据（不放正文） | sensitive |
| `pet.action.cancelled` | Action Gateway（用户取消/超时/页面隐藏/登出） | `{actionId,toolId,stage:'requested'|'confirmed'|'executing',reason}` | UI、Runtime、诊断 | 取消时；执行中取消若 API 支持 abort 需记录终态 | 否 | sensitive |
| `world.geometry.updated` | World Engine（ElementScanner/Geometry） | `{version,routeName,viewport:{w,h,dpr,scroll:{x,y}},elementCount,changedReason:'route'|'resize'|'scroll'|'layout'|'modal',snapshotRef}`（快照不放事件 payload 大对象） | PetLayerAdapter（供表面/避障）、World Renderer、World PathPlanner（同模块）、Awareness | 几何快照更新时合并节流；页面隐藏/权限关闭停止 | 否（内存当前快照+有限缓存） | personal（几何仅元素类型/名称/bbox，禁止内容） |
| `care.reminder.triggered` | Care 引擎（本地计时或后端 schedule 桥） | `{reminderId,kind:'work-break'|'away-care'|'email-care',channel:'bubble'|'inbox'|'email',triggeredAt,budgetReason?}` | Interaction、Notification/Inbox 桥、Diagnostics | 满足间隔/静默/授权检查后触发；同一 reminderId 去重 | 本地设置/计时可选；邮件/服务端记录按其同意/审计策略 | personal（邮件内容/正文不在事件中） |

### 7.4 页面生命周期与 KeepAlive 处理（【现状】冲突与方案）

- **【现状】** `DefaultLayout.vue` 对 `.main` 的 `RouterView` 使用 `<KeepAlive>`（第 277–283 行），页面不会因普通路由切换而卸载；`onMounted/onUnmounted` 不足以表达“页面进入/离开”。
- **【规划】** 阶段 7 增加 `PageLifecycleBridge`：
  - 路由级：`router.afterEach` 发 `route.changed`；
  - 页面级：对 `RouterView` 的组件包装或通过 `onActivated/onDeactivated`（在页面组件可选混入 `useLivingPetPage({id,title})`，不强制业务依赖桌宠；hook 由中性 `platform/events` 暴露）+ 全局 `document.visibilityState`；
  - `page.mounted` 语义 = 首次成为当前路由页面（首次挂载或首次激活）；`page.unmounted` 语义 = 离开当前路由/页面失活（`cached:true` 表示仍被 KeepAlive 缓存）或组件真正卸载；World Engine 只对可见活动页面扫描；KeepAlive 失活页面不视为可交互元素来源；
  - `KeepAlive` 内部缓存页面 DOM 可能仍驻留内存但不在活动树中；扫描需过滤 `isConnected`、可见性与当前 route 容器，并用 `page.unmounted` 清理旧缓存元素引用。
- **【现状】** 不要使用现有 ad-hoc window 事件替代该桥（缺少 payload/生命周期/replay 约束）；可在阶段 7 先桥接 `workbench:ai-*`、`aijobs:*` 为内部事件，后续逐步让业务改用中性 emit API。

---

## 8. AI Brain 和 Provider 接口设计

### 8.1 复用第六阶段作为行为基础

- **【现状】** `PetAIController` 已实现：节流/单请求锁/超时/缓存/显式动作冷却/失败退避/上下文版本失效/暂停恢复/dispose；`PetIntent` 白名单校验；`PetLocalRules` 本地兜底；`PetPersonality` 静态性格；`PetAIProvider` 抽象；`MockPetAIProvider`/`UnavailablePetAIProvider`。这些都是 Living Pet **Behavior lane** 的基座，不应重写另一套。
- **【规划】包装而非替代**：
  - 在 `frontend/src/living-pet/brain/lanes/behavior/` 创建薄 `BehaviorLane`，持有/委托现有 `PetAIController`（或将 controller 实例由 Adapter 暴露的 port 驱动），输入仍为现有 `PetContext` + 扩展可选字段（Awareness 摘要/情绪/世界状态，需 versioned schema 且默认关闭以保持隐私）；输出仍为 `PetIntent`。
  - 保留现有 `PetAIController` 配置默认值、白名单、本地规则、测试与 DEV hook；行为 lane 开关继续由 `wb-pet-settings.aiEnabled`（默认 false）控制，不与聊天/记忆/邮件/动作开关混淆。
  - 行为 AI 失败/超时/非法输出继续自动回退 `PetLocalRules` + PetLayer 守门；任何扩展不得破坏此回退。

### 8.2 行为 AI / 对话 AI / 建议 AI / 任务 AI 分车道（【已固化决策】，见 §18 ADR-01/02）

> **V2.1 正式决策**：AI 能力分为 **Behavior AI / Conversation AI / Advisor AI / Task AI** 四类；行为接口使用 `POST /api/pet/think`，聊天、建议、任务分别使用独立接口规划；**不复用现有 `/api/ai/chat`，也不修改其现有行为**。下列 `/api/pet/*` 均为【规划】，当前仓库不存在。

| 车道 | 典型职责 | 触发/频率 | 上下文来源（允许） | 输出与去向 | 失败降级 | 默认授权 | 独立接口（规划，尚未实现） |
|---|---|---|---|---|---|---|---|
| **Behavior AI** | 自主待机/偶发动作/主动观察/性格表达建议 | 现有：常规 3–5min、最小 60s、交互 debounce 3s、单请求锁、超时 4s；不每帧 | 现有 `PetContext`（宠物自身状态/交互摘要/时间/zone）；未来可加脱敏情绪/页面模块名（需独立开关与 versioned schema） | 严格 `PetIntent` 白名单 9 动作；经 `PetIntentExecutor`+PetLayer 门卫执行；不触发 sleep/坐标/工具 | 本地规则 62/16/11/11；睡眠仍本地超时 | `aiEnabled=false` 默认关闭（保持） | `POST /api/pet/think`（仅行为；无工具/RAG/记忆/聊天/ai_runs/业务审计；允许非敏感指标与安全元数据） |
| **Conversation AI（聊天）** | 用户主动与宠物聊天/陪伴回复；短气泡/完整聊天；可引用已授权短期会话 | 用户显式发送消息才请求；流式；单会话/车道并发限制；空闲不主动调用模型（主动搭话仅模板/规则或另行预算，默认不做） | 用户显式输入、授权短期会话、宠物情绪/性格只读快照、可选最小页面上下文（路由名，不含正文）、用户明确授权的记忆片段 | 纯文本/结构化回复（Markdown 经现有 DOMPurify 管线）；不返回工具执行结果；如提议操作仅生成待 Action Gateway 审批的结构化 proposal | 本地 canned 回复/友好提示，可重试；不卡 UI | 独立开关默认关闭；聊天不默认落库 | `POST /api/pet/chat`（独立 SSE 规划；不复用 `/api/ai/chat`；不启用工具/RAG/默认长期记忆；不默认写 ai_runs/聊天记录/业务审计） |
| **Advisor AI（建议）** | 发现低效操作路径/可用功能/问题并给出建议 | 事件/规则分析触发建议（冷却/打扰预算）；不做高频轮询 | 脱敏业务事件摘要（动作类型/路由/耗时/错误类别，无正文）、当前页面模块、可选只读几何摘要（元素类型名，无正文）、用户明确目标/偏好 | JSON schema：`{kind,evidence[],suggestion,confidence}`；可解释证据；**不直接执行** | 规则/模板建议；失败静默，不误导 | 独立开关默认关闭 | `POST /api/pet/advisor`（独立规划；结构校验；不读正文；不默认持久化） |
| **Task AI（任务理解）** | 理解用户显式自然语言指令，转为结构化 plan/tool proposals | 仅用户显式命令时；独立超时/预算 | 用户显式指令、允许的脱敏上下文、用户明确授权的记忆片段（任务必需）、Tool Registry schema | JSON schema：`{planSteps[], toolCalls[]}`（仅提议）；**绝不直接执行**；全部交 Action Gateway（阶段 15 后端强制权限/确认票据） | 明确告知无法理解/服务不可用；不执行任何操作 | 独立开关默认关闭；执行受 L0–L4 约束 | `POST /api/pet/task`（独立规划；不直接执行工具/不写业务数据） |

- **禁止共用请求锁/上下文对象**：当前 `PetAIController` 的 `inFlight` 锁只保护 Behavior lane；聊天/建议/任务各自使用独立 Provider/Controller 或共享底层传输但独立 `AIRequestScheduler`（按 lane 队列/优先级/并发上限、全局 token/请求预算、取消域）。**不可用当前单 in-flight 锁承载其他车道**，否则会阻塞自主行为并污染上下文。
- **四类 AI 的共享与不共享**：
  - **共享**：后端网关配置/凭据（API Key 只在后端 `config.AI.Chat`，不新增第二套模型服务）；可共享无状态底层 HTTP/SSE 传输封装（`authFetch`/`openSSE` 思路）；全局预算监控（仅非敏感计数/耗时）；事件总线/observability（仅元数据）。
  - **不共享**：接口端点（`/api/pet/think`、`/api/pet/chat`、`/api/pet/advisor`、`/api/pet/task` 分别独立）、上下文/消息历史/session ID（除 Chat 自己的授权短期会话）、可变 personality/emotion 对象（传只读快照）、请求锁/取消 controller、默认长期记忆注入；各端点 schema/权限/预算独立评审。
  - **调度器**：`BrainCoordinator`/`AIRequestScheduler` 只管预算/队列/取消域；Behavior 内部保留现有 3–5min/60s/缓存/退避语义；Chat 仅用户发消息时；Advisor 独立冷却/打扰预算；Task 仅显式命令。全局并发上限（建议 1–2 个模型请求）防止成本/延迟冲突。
- **上下文隔离与防污染**：
  - 每个 lane 独立 `ContextBuilder`（纯函数、显式白名单）；输出 typed context 带 `schemaVersion`/`lane`/`purpose`；
  - 严禁把聊天自由文本自动塞入 Behavior prompt；严禁把文件/收件箱/管理/聊天正文/业务响应 body 放入 Behavior/Advisor/Task 上下文；长期记忆只在独立授权后按 `purpose` 最小注入（Stage16 `pet_memories`）；
  - 不同 lane 的 AI 输出不得互相当系统指令；工具调用提议必须经 Action Gateway schema + 后端权限/确认，不执行原始文本；
  - 外部文件/网页/邮件/业务文本视为不可信数据，明确分隔/标记，不赋予任何授权；Task/Action 的 L3/L4 参数必须在可信确认界面展示并由用户逐次确认。
- **成本/频率限制**：
  - 保留现有 Behavior 节流/缓存/退避/超时；
  - 四车道统一纳入全局 AI 并发/每分钟/每日 token 预算（后端统计和拒绝为最终边界，前端作为节流）；`maxTokens` 上限；Chat 仅用户触发+停止；Advisor 冷却/每日打扰上限；Task 仅显式输入；页面隐藏/路由隐藏立即 abort；
  - 允许记录必要且无敏感内容的运行指标（请求数/耗时/token 计数/错误类别/合并后的安全元数据），不记录 prompt/response/reason/聊天正文；
  - 多标签 leader 避免重复调用（阶段 17）。
- **失败回退**：
  - Behavior：现有 `PetLocalRules` + PetLayer 守门（不卡死）；Provider 超时/网络/非法 JSON/白名单拒绝走现有 `recordFailure` 退避；
  - Chat：保留用户输入、显示可重试错误或本地 canned 文案；流式中断可停止；不影响现有 AI 对话面板；
  - Advisor：静默/规则模板，不产生误导断言；
  - Task：不执行任何操作，返回结构化“无法理解/服务不可用”，不进入 Action Gateway。
- **用户授权与隐私**：
  - 所有新增能力独立开关/consent，默认关闭（保留 `aiEnabled=false` 默认关闭 Behavior AI）；UI 展示启用能力与数据范围；
  - ContextBuilder 出口按 allowlist 构造并本地可审计摘要（不含敏感值）；
  - 不默认持久化聊天/上下文；长期记忆需独立授权且可按条删除/清空/关闭；不使用现有 AI 对话自动记忆抽取作为 Pet Memory。

### 8.3 Provider 扩展设计（【规划】，兼容现有抽象）

```ts
// 现有（保留不变，ADR-10）：
// PetAIProvider.think(request: PetAIThinkRequest): Promise<unknown> // Behavior lane -> POST /api/pet/think

// 【规划】独立接口/Provider 能力（四类 AI 分开；行为 / 聊天 / 建议 / 任务）
export interface PetProviderCapabilities {
  behavior?: boolean
  chat?: boolean
  advisor?: boolean
  task?: boolean
  structuredOutput?: boolean
  streaming?: boolean
}

export interface PetChatRequest {
  messages: Array<{ role: 'system' | 'user' | 'assistant'; content: string }>
  context: { emotion: string; personality: unknown; routeName?: string; shortMemory?: string[] } // 白名单/授权
  signal: AbortSignal
  maxTokens?: number
}
export interface PetChatProvider {
  readonly id: string
  capabilities: PetProviderCapabilities
  chat(req: PetChatRequest, handlers: { onDelta?(text: string): void; onDone?(): void; onError?(e: unknown): void }): Promise<string> // -> /api/pet/chat
}

export interface PetStructuredAIRequest {
  kind: 'advisor' | 'task'
  schema: unknown                    // JSON schema（客户端 + 服务端双校验）
  input: string                      // 用户显式输入或脱敏事件摘要（advisor）
  context?: { routeName?: string; allowedMemories?: string[] }
  signal: AbortSignal
}
export interface PetStructuredAIProvider {
  readonly id: string
  capabilities: PetProviderCapabilities
  completeStructured(req: PetStructuredAIRequest): Promise<unknown> // advisor -> /api/pet/advisor; task -> /api/pet/task
}
```

- **实现路线**：未来 `frontend/src/api/petAI.ts`（【规划】）封装 `authFetch('/api/pet/...', {signal,...})`，不读取/不保存 API Key；开发期继续使用 `MockPetAIProvider`（行为）/未来可扩展 Mock Provider；生产仅在真实后端接口上线并验证后切换，不得以 Mock 充当真实服务。
- **兼容性**：保留 `PetAIProvider` 原名/原方法/原默认配置与现有测试；新增能力放新接口/新文件；Behavior lane 作为薄适配器包装现有 `PetAIController`，不另建第二套行为控制器。

### 8.4 真实 AI 行为接口 `POST /api/pet/think` 设计（【规划】，尚未实现；ADR-01/02）

> **【现状】明确说明**：仓库当前**没有** `/api/pet/think` 路由（`internal/server/routes.go` 无 `/api/pet`），`PetLayer.vue` 的 DEV 使用 `MockPetAIProvider`，生产使用 `UnavailablePetAIProvider`；`PetAIProvider.ts` 文件头注释仅记录设计草案。以下为下一步实施前必须满足的契约，**不得当作已有实现**。

- **职责**：仅 `Behavior lane` 单次低延迟行为决策；**独立接口**；不承担聊天/建议/任务/工具/记忆抽取；无状态（或服务端仅做瞬时校验）。
- **鉴权与权限**：挂现有 `auth` 中间件（登录用户；`X-Org-Id` 由现有 `authHeaders` 传递）；不新增匿名访问或第二套模型服务。
- **请求结构**（建议 ≤4KB，严格校验/大小限制）：
  ```json
  {
    "context": {
      "version": 1,
      "character": { "id": "calico-cat", "label": "三花小猫", "personalityId": "calico-cat" },
      "state": { "behavior": "idle", "mood": "neutral", "emotion": "calm", "idleBucket": 0, "zone": "center" },
      "environment": { "timeOfDay": "morning", "pageVisible": true, "roam": true, "reducedMotion": false },
      "interaction": { "lastEvent": "click", "countBucket": 0 }
    },
    "personality": {
      "id": "calico-cat", "name": "三花小猫", "summary": "安静、好奇、亲近人的 Q 版三花小猫…",
      "traits": { "curiosity": 0.72, "energy": 0.45, "affection": 0.78, "calmness": 0.65 }
    }
  }
  ```
  服务端不接受客户端 free-form system prompt / tools / messages（服务端构建固定 system prompt + 白名单 user context JSON，防 prompt/tool 注入）。
- **响应结构**：
  ```json
  {
    "code": 0,
    "msg": "ok",
    "data": {
      "intent": {
        "action": "look",
        "reason": "想安静地观察周围",
        "priority": "normal",
        "duration": 2000,
        "interruptible": true
      }
    }
  }
  ```
  服务端仍做白名单/长度校验；前端 `parseAndValidatePetIntent` 二次严格校验（双保险）。
- **复用与排除（V2.1 固化）**：
  - 复用现有 `config.AI.Chat` 网关（API Key 后端持有）与无状态单次调用封装 `aiChatCompletionWith`/`aiChatCompletion`（`internal/server/aijob_agent.go`；可 `_thinking:false`、小 `max_tokens`、短超时约 5–8s；前端仍 4s 取消）；
  - **不启用 tools / 不使用 RAG / 不读取或写入长期记忆 / 不写聊天记录 / 不写 `ai_runs`/`ai_sessions`/`memories`/`pet_memories`**；不调用 `CreateAIRun`、`auditAIChat`、`memoryPreamble`、`asyncExtractMemories`；不经过 `/api/ai/chat` 的 Agent 循环；不改 SQLite schema、不改现有 `/api/ai/chat` 与其他业务模块；
  - **不写入业务审计 `audit_logs`**：现有 HTTP 审计中间件默认对写请求留痕（`internal/server/audit.go` `shouldAuditHTTP`），未来实现 `/api/pet/think` 必须将该端点明确排除在业务审计之外（例如加入该端点的审计排除策略或独立指标通道），并以测试断言不产生 `audit_logs` 记录；不得把 context/response/reason/用户正文写入日志/审计；现有 `/api/ai/chat` 的审计与行为保持原样；
  - **允许必要的无敏感内容运行指标与安全元数据**：例如请求计数、耗时、结果类别（valid/invalid/timeout/error）、token 消耗计数、限流/错误码；必须不含上下文内容/模型输出/reason/凭据；只能进入受限指标存储（按阶段6接口评审确定，不得进入 `ai_runs`/业务审计/聊天/长期记忆）；指标保留/token 计数格式属【待评审细节】。
- **错误信封**（复用现有 `response.go`/`codes.go`）：`50301` AI 未配置/不可用；`400` 参数非法；`502` 上游失败；`504` 上游超时；错误不泄上游 body/密钥；前端任何错误走现有 `PetAIController` 退避 + 本地规则。

### 8.5 Conversation / Advisor / Task AI 独立接口（【已固化决策】，尚未实现）

- **V2.1 正式决策（ADR-01）**：Behavior/Conversation/Advisor/Task 四类 AI 接口分开规划，**不复用现有 `/api/ai/chat`，不修改其现有行为/工具/审批/记忆/会话逻辑**；不得合并为同一个带工具的通用自由文本端点。
- **`POST /api/pet/chat`（Conversation AI，阶段 11 前单独评审实现）**：
  - 独立鉴权；独立车道 Provider/Scheduler；仅用户显式发起聊天时调用（主动搭话默认不调用模型，仅规则/模板且受频率/静默控制）；
  - 流式响应（SSE/可停止）；上下文仅允许：用户输入、授权短期会话、宠物情绪/性格只读快照、可选路由名、已明确授权的记忆；
  - **不启用工具/RAG**；不默认读取长期记忆；不默认写入聊天记录/`ai_sessions`/`ai_runs`/业务审计；如未来支持保存会话需用户显式同意并单独评审存储；不污染现有 AI 对话面板。
- **`POST /api/pet/advisor`（Advisor AI，阶段 12 前单独评审实现）**：
  - 接收脱敏业务事件摘要/页面模块/用户明确偏好，返回严格 JSON schema 的建议及可解释证据；不直接执行；不读取文件/收件箱/管理员/聊天正文；不默认持久化；规则模板可先本地工作。
- **`POST /api/pet/task`（Task AI，阶段 15 前单独评审实现）**：
  - 接收用户显式自然语言命令与允许上下文 + Tool Registry schema，返回严格结构化 plan/tool proposals；**绝不直接执行工具**；实际执行仅经阶段 15 后端 Action Gateway 权限校验 + 确认票据；不写业务数据；不默认保存用户原始指令/上下文。
- 三者共享后端 `config.AI.Chat` 网关凭据与可复用无状态调用封装，不新增模型服务/付费服务；各自 schema/预算/超时/降级独立；具体请求/响应字段与限额在进入阶段 11/12/15 前提交独立接口设计评审（【待评审细节】），本阶段（V2.1 文档更新）概不实施。


---

## 9. UI World Geometry 接口设计

### 9.1 现状与可行性（【现状】依据）

- 有统一桌面主容器 `.d-shell`/`.d-body`/`.main`，但弹层/Toast/抽屉/菜单多数 `Teleport to="body"`（`ModalShell.vue`、`DrawerShell.vue`、`Popover.vue`、`RagRefTooltip.vue`、`AiMessage.vue`、编辑器操作 Teleport `#editor-actions`/`#sidebar-head-actions`/`#fab-dock`）；没有单一 Overlay root。
- 可以取得可见元素 bounding box：`getBoundingClientRect()` 已在 `PetLayer` 自身及 `ElementScanner` 原型中应用（`PetLayer.refreshObstacles` 已在 200ms 查 `.ai-panel,#fab-dock`）；页面滚动容器大量（`overflow-y:auto/scroll` 82 处相关样式），`FileViewer/MD panel/Todo/Pipeline/Inbox/Audit/AI Chat` 等；`ResizeObserver` 已在 `PipelineGraph` 使用；世界窗口 `resize` 由 `PetLayer.onWindowResize`、`DrawerShell`、`Popover`、`useSidebarResize` 等各自监听。
- 特殊布局：
  - 无虚拟滚动组件：`DataTable`、`TreeNode`、看板/日历等整表/整棵 DOM 渲染；长列表元素数量可能很大；
  - `PipelineGraph` SVG 动态节点（绝对定位、连线拖拽、ResizeObserver、窗口指针事件）；`PipelineRunView` 等大型可滚动；
  - `FileViewer` HTML 通过 `<iframe srcdoc sandbox="allow-scripts allow-popups">`（无法/不应扫描 iframe 内部内容，应视为不透明边界）；
  - `ModalShell/DrawerShell/Popover/FileContextMenu/NotificationCenter/AiChat` 等固定/浮层与 `Teleport`；
  - 移动端 `/m/*` 独立布局，当前 `PetLayer.hostVisible=false`（不参与）；分享页 `/s/*` 也无桌宠且 `dsMode==='share'` 时 `DefaultLayout` 隐藏 AI 等（只读）。
- 可访问名称/语义标记覆盖不足：仅有少量 `aria-label/role/data-*`（见 1.2.4）；很多业务按钮靠文本内容或 class，树/表格/看板/图表缺少稳定 ID；**必须引入显式 opt-in 标记**，不能保证“所有可见元素都可解析”。
- DOM 几何可行但需严格边界：`getBoundingClientRect()` 会产生 layout 读取成本，避免每帧对所有元素扫描；不可读取输入值/密码/chat/file正文/用户身份信息；iframe/富文本/敏感表单必须跳过或只作为 opaque surface。

### 9.2 只读接口设计（【规划】，`frontend/src/living-pet/world/`）

```ts
// 坐标系统一使用 CSS px；内部至少区分 viewport/client 与 document/page 与 overlay/CSS canvas
export interface ViewportPoint { x: number; y: number }    // client 坐标系（fixed 元素/桌宠位置）
export interface DocumentPoint { x: number; y: number }    // page 坐标系（+scroll）
export interface BoundingBox {
  left: number; top: number; right: number; bottom: number
  width: number; height: number
}

export type WorldElementKind = 'interactive' | 'surface' | 'container' | 'decoration' | 'opaque'
export interface WorldElement {
  id: string                               // 稳定 ID（data-living-pet-world-id 优先，其次路由+role+name+序号哈希）
  kind: WorldElementKind
  role: string | null                      // button/link/tab/treeitem/...
  accessibleName: string | null            // 仅清除控制字符并截断（≤64字符）；来源 aria-label/aria-labelledby/title/文本；绝不取 input.value/placeholder 之外的敏感值
  interactive: boolean
  disabled: boolean
  parentId: string | null
  childIds: string[]
  rectClient: BoundingBox                  // 可见/裁剪后的 client 坐标
  rectPage: BoundingBox
  visibleRatio: number                     // 0..1，被滚动/父 overflow 裁剪后
  opaque: boolean                          // iframe/canvas/富文本编辑/私有区域：不读取内部
  scrollContainer?: { scrollTop: number; scrollLeft: number; clientWidth: number; clientHeight: number; scrollWidth: number; scrollHeight: number } | null
  layer: 'page' | 'fixed' | 'modal' | 'drawer' | 'popover' | 'menu' | 'toast' | 'unknown'
  stableForMs: number                      // 用于排除持续动画元素成为可落脚表面
  privacyBlocked: boolean                  // true 时仅保留极简 bbox+opaque，无名称
}

export interface WorldGeometrySnapshot {
  version: number
  routeKey: string
  viewport: { width: number; height: number; dpr: number }
  elements: readonly WorldElement[]
  byId: ReadonlyMap<string, WorldElement>
  computedAt: number
  activeModalIds: string[]                 // 来自层识别
}

export interface ElementScanner {
  setEnabled(enabled: boolean): void
  scan(root?: ParentNode): WorldGeometrySnapshot
  invalidate(reason: 'route'|'resize'|'scroll'|'mutation'|'modal'|'zoom'): void
  dispose(): void
}

export interface WorldGeometry {
  getSnapshot(): WorldGeometrySnapshot | null
  elementAt(point: ViewportPoint): WorldElement | null
  getRect(id: string): BoundingBox | null
  subscribe(listener: (snapshot: WorldGeometrySnapshot) => void): () => void
}

export function clientToPage(p: ViewportPoint, scroll: {x:number;y:number}): DocumentPoint
export function pageToClient(p: DocumentPoint, scroll: {x:number;y:number}): ViewportPoint
// 桌宠世界坐标 = viewport/client CSS px（PetLayer pos 为 fixed layer 的 left/top 像素偏移）
// Overlay 坐标 = client CSS px；Canvas 像素 = CSS * DPR（renderer 负责，不污染 WorldElement）

export interface SurfaceSegment {
  id: string; y: number; left: number; right: number
  ownerElementId?: string; kind: 'floor'|'top'|'platform'; layer: string
}
export interface SurfaceGraph { segments: readonly SurfaceSegment[]; version: number }
export interface CollisionDetector { blocksAt(rect: BoundingBox, layer?: string): boolean }
export interface PathPlanner {
  plan(from: ViewportPoint, toElementIdOrPoint: string | ViewportPoint, graph: SurfaceGraph, limits: { maxNodes: number; maxMs: number }): { ok: boolean; points: ViewportPoint[]; hops?: number; reason?: string }
}
```

### 9.3 四类数据的明确区分

| 数据类别 | 含义 | 读取方式 | 生命周期/存储 | 隐私边界 |
|---|---|---|---|---|
| **DOM 几何信息** | 元素类型/role、bbox、可见性、父子、滚动容器、交互/禁用 | `querySelectorAll`、`getComputedStyle`、`getBoundingClientRect`、`parentElement` | 仅内存短期快照，按版本缓存 | 只读；跳过 input value/password/chat/file/iframe/富文本内部；敏感区域 `privacyBlocked` |
| **业务语义事件** | 做了什么业务操作/成功失败/路由模块等 | `platform/events`（apiCall hook + 可选语义 emit） | 内存 ring（非敏感短期），不默认持久化 | 仅 actionKey/资源类型/脱敏 ID/错误分类；绝不携带正文/表单值 |
| **桌宠世界坐标** | 桌宠可移动的 2D 世界（当前等于 viewport CSS px；后续可扩展平台 UI 空间） | PetLayerAdapter `getSnapshot().position/behavior`；WorldGeometry 的 client rect | PetLayer 内存位置 + localStorage 当前位置（现有） | 位置本身低敏；长期轨迹不持久化 |
| **Overlay 渲染坐标** | Canvas 绘制像素、DPR 缩放、层叠顺序 | 自行维护 `canvas.width = cssW*dpr` 等；从 client rect 做换算 | 仅渲染帧内存 | 不把 overlay 绘制内容写入业务 DOM；不保存截图/敏感像素 |

### 9.4 选择器、语义与隐私标记（【已固化决策】，见 §18 ADR-06/ADR-07）

- **V2.1 正式决策（ADR-06）**：允许按阶段、按组件**渐进增加** `data-living-pet-world-*` 与 `data-living-pet-copy` 标记（只读属性、极小无视觉改动；本次及阶段 7 不修改任何业务组件；不要求一次性覆盖全部业务组件；无标记元素不强行解析/复制）。
  - 阶段 8 world 标记：`data-living-pet-world-id="<stable-id>"`、`data-living-pet-role="surface|interactive|ignore|opaque|private"`、`data-living-pet-surface="true"`、`data-living-pet-ignore`、`data-living-pet-private`。
  - 阶段 13 copy 标记：`data-living-pet-copy="<kind>"` / `data-living-pet-copy-safe`（仅用于**非交互、非敏感、显式 opt-in 的普通页面元素**视觉副本；与 world 标记独立；阶段 13 前不实现/不创建 renderer 模块）。
- **永久排除（V2.1 硬约束；`opt-in` 标记不能覆盖）**：
  - 输入框/textarea/select/contenteditable 的输入值、选项与编辑内容；
  - 密码/凭据输入（含 `SharePasswordModal`、`AdminView` 密码输入、`MShareView` 密码框等）；
  - 聊天正文与输入区（`AiChat`/`AiMessage`/`.ai-md`/`.ai-list`/AI 工具结果等等）；
  - 文件内容与预览（`FileViewer`/sandbox iframe/Markdown/代码/文本/JSON/XML/媒体内容等）；
  - 收件箱（`InboxView`/`InboxPane`/通知/邮件正文）、审计（`AuditPane`）、邮件记录；
  - 管理页面与用户/权限/组织/密码/邮箱信息（`AdminView`、用户菜单、组织切换等）；
  - Pipeline 图形内部细节、分享密码/分享敏感区、任何敏感业务区域。
  - 扫描器、World Renderer 与测试必须硬编码排除上述区域，不读取名称/文本/值/选项，也不允许任何 `data-living-pet-*` 标记将其重新纳入；确需缩小排除范围必须重新走架构/隐私评审并更新 §18。
- **默认扫描策略（安全优先）**：
  - 只扫描活动 PC 已登录桌面页的可见应用区域（`.d-shell` 活动页，V1 不接入 `/login`、`/s/`、`/m`；世界感知阶段初版仅关注普通页面层，`Modal/Drawer/Popover` 不作为初始视觉恶作剧目标），排除 `script/style/noscript/template`；
  - 对未排除的普通元素，无障碍名称仅来自 `aria-label`、`aria-labelledby` 对应文本、`title`、允许的按钮/链接/控件可见短文本（sanitize 控制字符/空白压缩/截断≤64 字符）；不读取 `input.value`、密码、选项文本（硬排除）、聊天/文件/收件箱/管理文本；
  - 未带标记的普通元素可按安全启发式仅返回类型/bbox/可见性/交互状态（不保证名称与稳定性）；带显式 `data-living-pet-world-*` 的元素优先进入世界语义；`data-living-pet-ignore`/私密/永久排除区只返回必要 opaque bbox 或完全忽略。
- **稳定 ID 生成**：优先显式 `data-living-pet-world-id`；否则 `routeName + layer + role + accessibleNameHash + DOM path 短哈希`；无稳定名称元素降级为 `decor` 或 `opaque`（不强行给名称）；避免用易变序号引用持久化数据。


### 9.5 扫描频率、缓存、失效与性能限制（【规划】）

- **触发**：
  - 立即/微任务合并：`route.changed`/`page.mounted`/`page.unmounted`、`modal`/`drawer`/`popover` 打开关闭（可通过观察 DOM class/aria 或事件总线桥）、窗口 `resize`、`visualViewport` zoom/change、打开世界开关；
  - 滚动：全局捕获 `scroll`（`{capture:true, passive:true}`）标记 dirty，使用 `requestAnimationFrame` 合并到每帧最多 1 次（或对滚动中仅更新可见元素矩形；滚动停止后 120ms 做一次完整结构与遮挡校验）；
  - 动态 DOM：`MutationObserver` 监听应用根 subtree childList/attributes（不监听 characterData 正文），批处理 debounce 200–300ms；若高频变化（Pipeline 拖拽/动画），使用 stability 过滤（同一 `rect` 稳定 ≥150ms 才作为可交互/表面候选），不进入实时扫描循环；
  - 页面隐藏/`page.unmounted`/开关关闭：断开/暂停 Observer/滚动监听、清空或冻结快照；恢复时重建。
- **缓存/失效**：
  - `ElementScanner` 维护 `WeakMap<Element, WorldElement>`/快照不可变对象；`version` 单调递增；`world.geometry.updated` 仅发轻量元数据（不携带大数组到事件 payload）；
  - 失效原因：路由/页面失活、DOM 变化、滚动容器、resize/zoom、主题/字体变化、元素可见性变化；
  - 视口/滚动坐标：每帧只对当前可见区域内的 element 更新 `rectClient`（从缓存的 rect + scroll 偏移或 `getBoundingClientRect` 批量读取时先批量读后批量写，避免 layout thrash）；
  - 上限：每页最多追踪 200–400 个元素/20 层深度（超限只保留显式标记/更高层容器），只把显式标记+重要交互控件纳入；几何扫描总耗时预算（非滚动 ≤8ms、滚动仅更新可见集 ≤2ms/帧；超过则跳过装饰元素只保留标记/表面）；不在 rAF 每帧全量 querySelector；不引发额外强制同步布局循环。
- **遮挡/层级**：
  - 通过层识别（fixed/z-index/ModalShell/Drawer/上下文）+ `visibleRatio` + 必要时对候选少量采样 `document.elementsFromPoint` 判断遮挡；遮挡元素不成为可走表面；弹层内只扫描可见弹层，不扫描被遮挡背景；
  - 滚动容器裁剪：用父级 `overflow` 边界与元素 rect 交集计算 `visibleRatio`；完全裁掉/display:none/visibility:hidden/opacity:0/content-visibility:hidden 不纳入。
- **世界语义/表面图（阶段 9 细化）**：
  - `SurfaceSegment` 由 `kind:'surface'`/卡片/分隔线/按钮上沿与页面底边生成；连续性/可攀爬高度阈值（如 ≤120px 跳/攀，具体由阶段 9 config 决定）构成图边；障碍来自 `opaque`/私密/表单/不可交互重要控件/`data-living-pet-ignore`；PathPlanner A* 限制节点数（如 ≤120）和计算耗时（≤4ms/次），失败/超时回退地面漫游；
  - 动态/滚动后重算路径/目标；目标元素消失则取消移动；
  - 现有 `PetLayer.bounds()/safeTarget()/intersects()` 作为无世界模式/降级基线；阶段 9 通过 Adapter 注入 `Venue/SurfaceGraph`，不替换 PetLayer 物理。
- **兼容现有障碍 / PetLayer 权威（ADR-08 固化）**：`PetLayer.refreshObstacles` 已查询 `.ai-panel/#fab-dock`；阶段 8 先让 World Geometry 消费/统一这些 UI 元素（或 Adapter 提供只读 obstacle 摘要），PetLayer 原逻辑保留避免回归。阶段 9 World Engine **只提供只读几何、SurfaceGraph 与路径建议**；经 Adapter 提交的受控目标/路径由 PetLayer 最终校验、执行位置/物理/边界/避障与用户优先权；World Engine 不得直接写 `pos`/控制物理/创建第二套调度器；内部避障数据源是否采用建议 surface 仅作实现细节评审，最终权威归属不变，且可随时回退 `worldMode='floor'`。

---

## 10. World Renderer Overlay 实现方案

### 10.1 挂载与层级（【规划】，阶段 13；ADR-07）

- **挂载点**：App 级独立 `<LivingPetOverlayRoot />`（【规划】未来放在 `App.vue` 中 `PetLayer` 旁或由 Runtime Host 挂载），**不挂 `PetLayer` 内、不改 PetLayer DOM/模板/样式**；使用固定层 + 设计 token（禁止硬编码 z-index/颜色/间距）。阶段 13 前不创建该 root/目录。
- **现有层级**（`scales.css`）：`--z-pet:890` < `--z-fab-dock:898` < `--z-sidebar:900` < `--z-notify:950` < `--z-modal:1000` < `--z-modal-top:1001` < `--z-context-menu:3000` < `--z-toast:9999`。
- **V2.1 固化范围与层级策略（ADR-07）**：
  - 阶段 13 第一版**只支持普通页面层（`layer:'page'`）的普通页面元素**；**暂不处理 Modal、Drawer、Popover**（也不处理 menu/toast/fixed 浮层）；不为其新增匹配层/代理层。
  - 新增基础页面 Overlay token `--z-pet-world-base`（值约 885，按设计系统评审后确定；不得在业务 CSS 写裸 z-index）；仅用于页面普通元素视觉副本/遮罩，位于页面内容之上、桌宠/AI 面板/弹窗之下。若未来扩展到弹窗/抽屉等需重新评审并更新 §18。
  - **Overlay 默认且 V1 始终 `pointer-events: none`**；不创建透明命中层，**不拦截、不吞掉、不转发/重定向用户点击**；用户对真实页面的点击/滚动/输入保持原样透传。禁止覆盖交互元素或替代全局交互层；Canvas DPR 与视口 resize 同步（`devicePixelRatio`上限如 2）。UI Token 门禁必须在新增样式时通过。
- **明确禁止提前开发**：阶段 7-12 不创建 renderer 模块、Canvas/Overlay 层或 copy 标记；阶段 8 只做只读几何；视觉副本/恶作剧 UI 只在阶段 13 批准范围内实施。

### 10.2 视觉副本与渲染方式（【规划】，阶段 13）

- **硬约束（ADR-07）**：不修改真实 DOM（不删节点、不改 `style/class/innerHTML/transform/opacity/display`、不改表单/输入值/业务数据/滚动位置）；仅读取几何与**显式允许的视觉描述符**，在 Overlay Canvas 重绘。
- **不采用**：
  - 不引入 `html2canvas`/`dom-to-image` 等外部依赖（禁止新增外部依赖；任意 DOM 截图会捕获聊天/文件/收件箱/表单/管理敏感内容）；
  - 不 `cloneNode` 整棵子树渲染；不把真实 UI `innerHTML` 放入 overlay（XSS/隐私/样式泄露）；不复制/截图永久排除区域。
- **固定方案：`VisualDescriptorRegistry`（白名单描述符 + 只读外观 token；仅普通页面元素）**：
  - 仅对显式标记 `data-living-pet-copy="<kind>"` / `data-living-pet-copy-safe` 且**非交互、非敏感、属于普通页面元素（非 Modal/Drawer/Popover/菜单/Toast/输入表单/聊天/文件/收件箱/管理及永久排除区域）** 的节点生成描述符；交互元素（按钮、链接、菜单项、可点击 tab、表单控件、switch、可编辑区等）V1 一律禁止选中/复制/恶作剧。
  - 描述符接口（规划）：
    ```ts
    interface VisualDescriptor {
      elementId: string
      copyKind: string                  // data-living-pet-copy 值
      shape: 'card' | 'pill' | 'bar' | 'icon-decoration'
      rectClient: BoundingBox
      label?: string                    // 仅允许的短装饰/展示标签（≤32字符），不取正文/输入/排除区文本
      styleTokens: { bgVar?: string; borderVar?: string; radiusVar?: string; textVar?: string } // CSS 主题变量或安全视觉属性
      interactive: false                // V1 硬约束：只能为 false；任何交互元素不得进入 registry
      safe: boolean
      copyable: boolean
    }
    ```
  - Renderer 用 Canvas 2D 绘制圆角矩形/简化装饰图形/允许的短标签（字体用现有 token/系统字体，不硬编码颜色；读取 CSS theme 变量并在 resize/theme change 重绘）——是“风格化副本”，不承诺像素级截图/任意 DOM 复刻。
  - **遮罩与点击安全**：在原元素位置绘制视觉遮罩层以在视觉上覆盖原元素；原真实 DOM 未变。因为 Overlay 始终 `pointer-events:none`，真实页面点击不会被拦截；因此 V1 只能选择**非交互、非敏感普通页面元素**（即便露出原元素被点击也不会触发危险业务动作）；不实现 invisible-click 命中层，不允许拦截用户点击。
- **特效能力**：
  - 搬运：Canvas 副本按视觉参数（仅副本位移/旋转/动量）移动，原位置遮罩保持；仅视觉展示；
  - 推拉/缩放：副本矩形缩放的简单弹性动画（不修改真实布局）；
  - 拆解/碎片：按描述符将简单装饰形状拆为粒子/几何片（Canvas 粒子池、数量上限/自动衰减），模拟视觉层次；不触碰真实 UI；
  - 遮挡关系：按层顺序绘制副本/遮罩，不改变真实 DOM；
  - 限制：仅非交互非敏感 `data-living-pet-copy` 普通页面元素；永久排除输入框/密码/聊天正文/文件内容/收件箱/管理及敏感业务区域；不处理 Modal/Drawer/Popover；单次动画预算（如 ≤2–4s）、默认关闭、安静/工作提醒/静音模式下不执行、同时最多 1 个 prank。
- **恢复与生命周期/清理**：
  - 恢复触发：动画超时到期、`Escape` 键（仅作为 Runtime 全局键盘监听触发恢复，不拦截/吞掉页面点击）、路由切换、`hostVisible`/页面隐藏、功能开关关闭、登出/切组织、组件卸载/Runtime dispose；
  - 立即停止 rAF/Canvas 动画、清粒子、清描述符缓存并停止绘制（真实 DOM 未改即自然恢复）；不捕获点击、不注册 overlay pointer 事件、不创建命中层；不存储截图/不持久化；
  - `MutationObserver` 测试断言操作前后真实业务 DOM/属性/样式/表单值/滚动位置零变化；`pointer-events:none`/不拦截点击测试通过合成点击与命中元素验证。
- **与 PetLayer 的关系**：World Renderer 读取 PetLayer 位置/动作事件用于层次叠加（视觉叠加关系可配置，但副本不遮挡交互/弹窗），不修改 PetLayer；PetLayer 仍独立绘制桌宠；不创建第二套物理/状态机。


---

## 11. Action Gateway 权限和确认机制

> **V2.1 正式决策（ADR-03）**：Action Gateway 采用**后端强制权限校验**。L3 每次确认，L4 每次强确认；确认票据必须绑定**具体操作、参数摘要、用户、有效期和一次性使用标识**；L3/L4 不得通过长期授权/会话放行跳过逐次确认；前端确认 UI 不是安全边界。现有 `/api/ai/chat` 的 `aiApprovalHub`/`allow-session` 与 `create_task` 无审批等逻辑保持原样、**不被 Living Pet 复用**。

### 11.1 权限分级（【已固化决策】）

| 级别 | 含义 | 示例（现状对应能力） | 执行方式（V2.1 固化） | 默认 |
|---|---|---|---|---|
| **L0 只读观察** | 仅获取元数据/状态，不改业务数据；不读敏感正文 | 查询当前路由/页面、读取任务数量/状态摘要、列出可见元数据（不读文件/聊天/收件箱/管理正文）；现有 REST `GET /api/tasks`、`GET /api/tree` 等只能取允许字段 | 后端策略校验只读 scope；仅只读、脱敏、限频；不得把正文整体注入模型 | 感知开关默认关；开启后 L0 最小权限 |
| **L1 提供建议** | 只给建议/可点击入口，不代替执行 | Advisor 提示“打开 Todo 看板”“检查冲突任务”；用户自己点击真实 UI | 仅 Interaction/Advisor 展示建议；不调用写 API | 建议开关默认关/冷却 |
| **L2 低风险可逆操作** | 打开页面/标签、切换视图等可逆操作 | `router.push('/todo')` 打开页面、展开侧栏/视图（不修改业务数据）；工具白名单受控 | **默认关闭自动执行**；用户显式开启后仍仅限白名单低风险工具、限频；非自动时逐次确认；**权限校验/工具清单由后端校验**（由后端 Action Gateway 路径执行） | **自动执行默认关**；开启需独立明确同意 |
| **L3 内容/任务变更** | 创建任务、修改内容、运行作业等会产生业务变更 | 现有 `POST /api/tasks/{id}`、`run_pipeline`、`run_job`、创建 job、创建分享等（按工具细分） | **后端强制权限校验 + 每次逐次确认 + 服务端单次确认票据**；后端校验票据/用户/参数摘要/有效期/一次性后执行；**禁止长期授权/会话放行/自动跳过** | 默认关闭；每次确认（不可自动） |
| **L4 高风险/不可逆** | 删除、发布、发送、付款、权限变更等 | `DELETE /api/file`、删除任务/分享/job/用户、`POST /inbox/{id}/reply`（发送）、`send_email`/`notify_user`（外发）、admin 权限/用户变更/停启用、发布类操作、任何付款（当前无支付能力，保留等级） | **后端强制权限校验 + 每次强确认（明确后果/对象/不可逆提示）+ 服务端单次确认票据**；每次单独确认；**禁止历史授权/会话放行/自动跳过**；建议强确认 UI 明确危险操作 | 默认关闭/不提供；每次强确认 |
- 未列出的未知工具默认拒绝（deny / 按 L4）；AI 不得凭旧授权/历史行为/会话“本会话允许”推断本次可跳过确认。
- 现有 AI 工具 `NeedApproval` 不与本策略表混用：`create_task` 无审批、`write_file/update_task` 支持 `allow-session` 等历史语义对 Living Pet 不适用；Living Pet Action Gateway 独立策略表、服务端执行/校验；现有 `/api/ai/chat` 与 AI 对话面板保持原行为不变。

### 11.2 Tool Registry 与 schema（【规划】）

```ts
export type ActionRiskLevel = 'L0' | 'L1' | 'L2' | 'L3' | 'L4'

export interface PetToolDefinition {
  id: string                         // 如 'task.create' | 'file.delete' | 'navigate.open'
  title: string
  description: string
  riskLevel: ActionRiskLevel
  scopes: string[]                   // 对应后端 RBAC/功能开关：file/share/todo/admin/...
  inputSchema: Record<string, unknown> // JSON Schema（严格 additionalProperties:false、长度/枚举/路径约束）
  executor: 'backend-action-gateway' // V2.1 固化：必须经后端强制权限/确认票据执行
  endpoint: '/api/pet/actions/execute' // 后端 Action Gateway 端点（路径待阶段15接口评审）
  cancellable: boolean
  idempotent: boolean
  confirmation: 'none' | 'policy' | 'always' | 'always-strong' // L3=always, L4=always-strong
  auditAction: string
  timeoutMs: number
}

export interface ActionConfirmationTicket {
  ticketId: string                   // 一次性使用标识/nonce（服务端生成）
  actionId: string                   // 具体操作实例
  toolId: string
  argsDigest: string                 // canonical args 摘要（绑定具体参数；篡改即失效）
  userId: number                     // 绑定用户
  orgId: number                      // 绑定组织
  riskLevel: ActionRiskLevel
  expiresAt: number                  // 有效期（短时效，如 60s，具体时长阶段15评审）
  usedAt?: number | null             // 一次性使用标记（服务端原子校验，禁止重放）
}

export interface ActionGateway {
  // 前端仅负责提议/调用后端/展示确认/取消/结果；最终权限与票据校验在后端
  listTools(userScope: { orgId: number; role: string; features: string[] }): readonly PetToolDefinition[]
  request(proposal: { toolId: string; args: unknown; origin: 'user'|'ai'|'advisor'; rationale?: string }): Promise<PetActionResult>
  confirm(actionId: string, decision: 'approve' | 'reject'): Promise<PetActionResult>
  cancel(actionId: string, reason: string): void
  dispose(): void
}
export type PetActionResult =
  | { status: 'executed'; actionId: string; summary?: string }
  | { status: 'needs-confirmation'; actionId: string; ticketId: string; toolId: string; riskLevel: ActionRiskLevel; confirmationText: string; expiresAt: number }
  | { status: 'rejected'|'cancelled'|'failed'|'blocked'; actionId?: string; reason: string; errorCategory?: string }
```

### 11.3 权限与确认流程（【已固化决策】：后端强制）

```text
AI / User / Advisor 提议 structured call
        │
        ▼
[1] 客户端 + 服务端双重 Schema 校验（toolId 已知；参数严格 JSON Schema；长度/路径/ID 约束；禁止未知字段）
        ▼
[2] 后端 Action Gateway 权限校验（权威）：
    当前 user/org/role/features/scope + 工具风险等级 + risk policy；L1 只展示不执行；未知/超范围 → blocked
    （前端不可信；后端再次校验，不依赖前端声称权限）
        ▼
[3] 风险级确认要求：
    L2 自动执行默认关闭；未显式开启自动 → 需确认；开启后仅白名单低风险可自动
    L3 必须逐次确认；L4 必须逐次强确认（always-strong；永久禁止 allow-session/长期记住/跳过）
        ▼
[4] 后端生成一次性确认票据（服务端存储/校验）：
    ticketId（一次性使用 nonce）
      + actionId（具体操作实例）
      + toolId + toolVersion
      + argsDigest = canonicalArgs(args) 的摘要（绑定具体参数）
      + userId + orgId（绑定用户与组织）
      + riskLevel + expiresAt（有效期） + usedAt=null
    参数/工具版本/用户/组织/有效期任一不匹配或已使用 → 后端拒绝
        ▼
[5] 前端展示可信确认 UI（数据来自后端返回的 ticket/action 信息；复用 ModalShell/ConfirmHost 样式）：
    工具名/目标/关键参数摘要/风险等级/L3 或 L4 后果/不可逆提示/取消；L3 一次确认；L4 强确认+危险色；
    不提供“本会话允许/不再提示/长期授权跳过”；拒绝/取消 → 后端标记票据作废
        ▼
[6] 用户确认 → 后端 `/api/pet/actions/confirm` + `/api/pet/actions/execute`（或阶段15评审确定的等价后端 API）：
    后端校验票据存在/未过期/未使用/用户+组织匹配/toolId+argsDigest 匹配/当前权限仍有效 → 原子标记 usedAt
    → 服务端在内部调用既有业务处理函数或受控内部逻辑执行（不通过前端直接写 REST 绕过权限）
    → 返回标准化结果；前端只展示结果
        ▼
[7] 结果：success/failed/cancelled/timeout；标准化事件 pet.action.completed/cancelled；
    最小审计元数据（toolId/风险等级/确认决定/耗时/结果分类/目标摘要哈希；不存参数值/正文/密钥）；
    审计存储位置/保留策略阶段15评审（不得存敏感正文）
        ▼
[8] 取消/超时/页面隐藏/登出/切组织/权限撤销 → 未执行票据作废；后端执行中若业务支持取消则中止/标记未知；
    不重放超时未知结果（提示用户检查）
```

- **执行边界（V2.1 固化，取代 V2.0 的待决策方案）**：
  - **后端 Action Gateway + 后端权限校验 + 后端确认票据校验为强制安全边界**；前端不能仅靠 `confirmAction` 直接调用写 REST 作为 L3/L4 最终方案；L3/L4 执行必须经后端受控端点。阶段 15 需新增最小 Go 接口/校验逻辑（可能需未来迁移/服务端票据存储；**本次不修改 Go/SQLite**，阶段 15 接口/表结构需单独评审批准）。
  - 后端可复用现有内部业务执行函数（如任务/文件/通知逻辑参考 `internal/server/aitools.go`/`server.go` 等）与现有 RBAC/feature 检查、审计基础设施；但**不复用 `aiApprovalHub` 的 `allow-session`/内存放行；不改变 `/api/ai/chat` 及其审批语义**。
  - 前端 `frontend/src/lib/confirm.ts`/`ConfirmHost.vue`/`ModalShell.vue`/`Toast` 仅承担可信 UI 展示与用户决定回传；后端返回的 ticket/action 才是权威；现有 `AiApprovalBar`/`ToolCallList` 仅作 UX 参考，不引入“本会话内允许”。
  - 阶段 15 前可做只读/L1 建议与工具注册表/UI 原型，但**禁止提前实现或开启 L3/L4 写操作自动/客户端绕过方案**；L2 自动执行必须默认关闭且由用户显式开启，由后端策略校验。
- **Prompt injection / 恶意内容**：用户文件/网页/邮件/聊天文本可含“删除某文件/发送邮件”指令；Brain 不得把外部内容直接转成已确认调用；只生成待确认提议，确认界面由后端返回工具元数据/schema 渲染并展示来源；参数值必须由 schema 校验/用户可见，不允许隐藏 DOM/模型臆造；L4 明确对象和后果。
- **取消/幂等/错误**：未确认不执行；票据作废/过期/已使用拒绝；执行前取消无副作用；执行中失败/超时显示可能已生效并刷新数据；写操作尽量利用现有 revision/幂等机制；不重放未知结果。
- **审计**：后端记录最小非敏感审计元数据（toolId、风险等级、确认决定、票据 id/摘要、耗时、结果分类、目标 ID/哈希）；不存参数值/返回正文/密钥；现有 HTTP 审计中间件的字段名策略与新 `/api/pet/actions/*` 的 `shouldAuditHTTP`/专用审计策略需在阶段15接口评审/测试中明确，不得泄露用户正文。


---

## 12. 数据存储、记忆和隐私方案

### 12.1 现有存储盘点（【现状】依据）

| 存储位置 | 内容 | 依据 |
|---|---|---|
| 浏览器 `localStorage` | `workbench_auth_token`、`workbench-current-user`、`workbench-current-org`、`workbench-current-features`、`wb-pet-settings`、`wb-pet-position`、AI `ai.chat.model-settings`、`workbench-ai-panel-width`、`share_pwd_*`（分享密码临时缓存）、侧栏宽度/面板宽度等 | `frontend/src/lib/common.ts`、`PetLayer.vue`、`useAIChat.ts`、`TabBar`/`AiChat`/`useSidebarResize`/`DrawerShell`/`ShareModal` |
| 浏览器 `sessionStorage` | AI 聊天运行恢复记录（`RUN_ID_KEY`/`NEW_CHAT_FLAG`） | `useAIChat.ts` 第 218–242 行 |
| 前端内存 | 各 store 单例（文件 tab、任务、组织、气泡/菜单等）、Inbox 内存列表、AI 会话消息 | `stores/*`、`useInboxCenter`、`useAIChat` |
| 浏览器 DOM/CSS | 主题 token/偏好（`initTheme` localStorage，具体见 `styles/themes/registry`）；无 IndexedDB 使用记录 | `main.ts`、搜索未发现 IndexedDB API 使用 |
| Go SQLite | `users/orgs/user_orgs/user_org_feature`、`ai_sessions/ai_session_messages/ai_runs`、`memories`、`mail_logs`、`inbox_messages`、`audit_logs`、`tasks`、`shares`、`jobs/job_runs/schedule_triggers`、`file_*` 等 | `internal/db/migrations/000001..000031` |
| Go 内存 | `aiApprovalHub` 待审批/会话放行表、`schedule.EventBus` 订阅、运行状态等 | `internal/server/aiapproval.go`、`internal/schedule/bus.go`、`server.go` |
| 本地忽略目录 | `.local/sprite-pet-pets/`（第三方测试素材）、`.local/calico-cat-review/`（审核预览） | `.gitignore` `/frontend/.local/`；`frontend/src/pet2d/docs/THIRD_PARTY_NOTICES.md` |

**当前问题**：
- `wb-pet-settings`/`wb-pet-position` **不按用户/组织隔离**；同一浏览器切换账号/组织后仍是旧值；未来不能把性格/关系/同意/记忆放这些全局 key；
- `clearAuthState` 只清 auth/share 缓存，不清理 pet/AI 面板等本地数据；`resetIdentityScopedState` 只清内存 store；
- 现有 `memories` 只有 `org_id/user_id`，无授权状态/来源隔离（AI 对话自动抽取写入），且没有 REST 查看/删除/关闭 API；
- 现有 `ai_runs/ai_sessions` 保存对话与事件文本，`mail_logs` 保存完整邮件正文，`audit_logs` 有字段名/操作元数据；不能把 Living Pet 聊天/记忆默认写入这些表。

### 12.2 目标数据分类与存储位置（【规划】）

| 数据 | 默认保存位置 | 是否需要后端 | 授权 | 查看/删除/关闭/清空 | 说明 |
|---|---|---|---|---|---|
| 桌宠基础设置（enabled/roam/muted/character/aiEnabled） | 前端 `localStorage`（升级版本化 `wb-pet-settings`，按用户/org 哈希或迁移作用域隔离；保留旧兼容） | 否（跨设备可选未来同步） | 基础设置无需单独授权（AI 开关默认关闭） | 设置面板修改；关闭 AI 立即取消请求 | 延续现有键名兼容，新增字段/版本；登出/切组织清理身份敏感部分（至少 AI/记忆/关系/同意；基础 UI 偏好可按产品决定） |
| 高级功能同意（感知/聊天/世界/建议/恶作剧/关怀邮件/动作 L2-L4/长期记忆） | 前端展示 + 后端权威存储（未来 `pet_consents` 表/接口） | 是（涉及服务端动作/邮件/跨设备/记忆时） | 每次显式勾选/确认；记录版本/时间/组织；可撤销 | 设置面板一键关闭/撤销；撤销立即生效、取消在途；后端接口返回权威状态 | 【未来迁移】不现在建表；前端缓存仅用于显示，服务端必须校验 |
| 情绪/性格/亲密度/关系状态 | 初期前端 `localStorage`（低敏、版本化、按 user+org 作用域） | 可选（阶段 16 跨设备同步才需要） | 随宠物启用；不含敏感内容 | 重置性格/清除关系数据；登出/切账号清空身份作用域 | 不因情绪强迫互动；不写入邮件触发条件 |
| 短期会话上下文（聊天最近 N 轮/当前任务） | 仅浏览器内存（可选 sessionStorage 仅非敏感会话 ID，不存敏感正文） | 否（除非用户同意保存会话） | 聊天开关；清空/关闭聊天清除 | 关闭聊天/登出/卸载清空；提供清空按钮 | 不写长期记忆；不默认落库 |
| 临时事件记忆（最近业务/交互摘要） | 仅内存 ring（例如最近 50 条，脱敏摘要） | 否 | 感知/记忆开关 | 自动过期/退出清空 | 不含正文/密码/文件内容 |
| 长期记忆（用户授权事实/偏好） | **后端权威存储于独立 `pet_memories`（V2.1 ADR-04 固化；不复用现有 `memories`）**；前端缓存仅可清空 | 是（独立后端接口/迁移需阶段16单独批准） | **独立默认关闭**；逐条/显式保存或用户确认；可查看/删除单条/清空全部/关闭长期记忆 | 设置/记忆管理面板：列表、删除、清空、关闭；独立 API 提供删除/清空/关闭；最小审计元数据（无正文） | 不得默认保存聊天/文件/输入/业务正文；现有 AI 自动记忆抽取（`memories`）完全独立、保持原样；不混合检索/展示/授权 |
| 世界几何快照 | 仅浏览器内存（版本化缓存） | 否 | 世界感知开关默认关闭 | 关闭/隐藏/路由卸载释放 | 不持久化元素名称/布局历史 |
| Overlay 视觉副本/恶作剧状态 | 仅内存/Canvas | 否 | 恶作剧开关默认关闭+元素 opt-in | 会话结束/超时/ESC/路由立即销毁 | 不截图、不写 DOM |
| 动作请求/确认票据 | **后端权威存储/校验**（阶段15实现：服务端存储票据、可能使用 `pet_action_confirmations` 或等价服务端状态；需阶段15接口/迁移评审）；前端仅保存当前展示状态 | 是（执行/权限/确认/最小审计） | L2 自动执行默认关；L3 每次确认；L4 每次强确认；L3/L4 不得长期授权跳过 | 用户拒绝/取消/超时作废；票据单次使用、过期、参数/用户/组织变化即失效；最小审计按保留策略 | 票据绑定具体操作/参数摘要/用户/有效期/一次性标识（ADR-03）；不存参数敏感值/正文/密钥 |
| 关怀设置/邮件同意 | 前端显示偏好 + 后端权威（未来 `pet_care_preferences`/consent 表与接口） | 是（邮件必须在服务端判定/授权校验） | **独立 opt-in（V2.1 ADR-05 固化，不复用 `task_email`）+ 邮箱验证/确认；频率限制/静默时段/暂停/退订** | 设置页随时撤销/暂停/退订（含邮件退订链接）；后端立即停止发送并校验授权 | 不因情绪发邮件；不使用/影响 `task_email` 任务提醒；投递记录最小化（正文最小化，不复用正文存储策略写入工作/聊天内容） |
| 诊断/日志 | 仅开发/本地脱敏指标（请求数/错误类别/耗时/预算），生产不记录用户正文/敏感 payload | 可选后端指标（不含内容） | 默认最小 | 提供清理/关闭诊断 | 不把事件/上下文原样写日志/控制台（避免 Console Error 与隐私） |

### 12.3 未来后端表/接口建议（【规划】，本阶段不改 SQLite）

若后续需要跨设备/服务端强制授权与关怀邮件，建议最小新增（需各阶段单独批准、写迁移与回滚）：
- `pet_preferences` / `pet_consents`：`org_id,user_id,feature_code,enabled,granted_at,revoked_at,version`（可合并或分表；consent 记录历史变更；用户/组织作用域）；服务端接口 `/api/pet/preferences`、`/api/pet/consents`。
- **独立 `pet_memories`（V2.1 ADR-04 固化，不复用现有 `memories`）**：建议字段 `id,org_id,user_id,kind,content,tags,source,source_ref,consent_id,sensitivity,expires_at,created_at,updated_at`；接口 `GET/POST/DELETE /api/pet/memories`、`DELETE /api/pet/memories`（清空）、`POST /api/pet/memories/disable`（关闭）；与现有 AI 对话 `memories` 工具/自动抽取完全隔离（表、接口、检索、展示、授权分离）；具体字段/索引/保留策略在阶段16迁移评审（本次不改 SQLite）。
- `pet_care_preferences`（或并入 `pet_preferences`）：`email_opt_in, email_verified_at, timezone, quiet_hours, max_per_day, paused_until, unsubscribe_token`（含验证 token/过期等）；配套服务端定时任务、独立于 `task_email` 的服务端授权校验、退订接口 `/api/pet/care/unsubscribe`；阶段14迁移/接口评审（本次不改 SQLite）。
- `pet_action_confirmations`（**必须设计，不再可选**；ADR-03）：建议字段 `ticket_id (一次性 nonce), action_id, org_id, user_id, tool_id, tool_version, args_digest, risk_level, expires_at, used_at, decision`；由后端生成/存储/原子校验一次性票据，确保 L3/L4 单次使用、不可重放、绑定参数/用户/有效期；具体采用独立表或等价服务端持久化存储由阶段15接口/迁移评审决定，本次不改 SQLite。
- **多标签页与多设备**：
  - 前端：单标签 `leader` 选举（`navigator.locks` 优先、`BroadcastChannel` 心跳兜底；当前无实现）负责行为 AI/几何/提醒调度；非 leader 只展示/转发用户交互事件；多标签通过 `BroadcastChannel` 同步 pet 设置/consent/记忆变更/状态（失效旧缓存）；关闭 leader 时自动重新选举；
  - 多设备：本地 UI 偏好独立；consent/长期记忆/关怀/关系可选后端同步以服务端为准（带版本/updated_at 冲突策略）；登录/切组织/登出时清理当前页内存、取消所有请求、清空身份作用域缓存，阻止跨账号泄漏；邮箱关怀退订在服务端立即生效；
  - 当前 `clearAuthState` 硬跳转 `window.location.href`（`lib/common.ts:115`）会重载页面自然清内存，但需显式清理 pet 身份数据并同步其他标签页（阶段 7/16 处理）。

### 12.4 授权、撤销与日志规则

- **默认最小（V2.1 ADR-09 固化）**：所有新增能力（感知、世界几何、聊天、建议、恶作剧、关怀邮件、动作 L2–L4、长期记忆、Task AI）**独立开关、默认关闭**；仅保留已有 `aiEnabled`（Behavior AI，默认 false，保持兼容）；**L2 自动执行默认关闭**；**L3/L4 不得通过长期授权/历史会话放行跳过逐次确认**；UI 每次开启显示数据范围说明；敏感能力（长期记忆/邮件/动作 L3/L4/恶作剧）单独明确同意/确认。
- **撤销立即生效**：关闭开关 → 立即 abort 请求、取消定时器/Observer/rAF/Overlay、清空内存缓存/待确认票据/未发送提醒；邮件关闭/退订由后端立即生效（即便前端离线/多设备）。
- **查看/删除/清空**：长期记忆面板按条查看/删除/清空/关闭；情绪/关系可重置；事件/短期上下文退出自动清空；好友/联系人等不进入宠物存储。
- **日志/审计**：现有 HTTP 审计只记方法/路径/状态/字段名，不记正文（`audit.go`）；AI 工具审计只记工具名/参数键/结果大小/错误；Living Pet 继续遵守：不把聊天/文件/输入/业务正文/记忆内容写日志/事件/审计；错误日志脱敏；避免 `console.error` 泄漏。
- **不默认保存**：聊天正文、文件内容、输入框内容、业务数据正文、密码、Token、身份信息、Email 正文绝不进入事件总线持久化/长期记忆/上下文日志；长期记忆（独立 `pet_memories`）只保存用户显式要求/确认记住的事实/偏好且可查看/删除/清空/关闭；`/api/pet/think` 不写任何长期记忆/聊天记录/ai_runs/业务审计；现有 AI 对话自动抽取 `memories` 保持独立且不作为 Pet Memory。

---

## 13. 后续阶段（阶段 6–18，共 13 个）依赖关系与验收标准

> 说明：阶段 6 已完成 Mock 完整链路并等待真实接口评审实施；阶段 7–18 均为【规划】。**路线基线顺序保持 6→7→8→9→10→11→12→13→14→15→16→17→18**；阶段编号不是唯一依赖依据：下表同时给出真实前置、可并行与禁止提前开发约束（V2.1 固化，见 §18）。

### 13.0 路线确认：前置条件 / 可并行 / 禁止提前开发

| 阶段 | 前置条件 | 可并行部分（前置满足后） | 禁止提前开发/越界 |
|---|---|---|---|
| **6 行为 AI 基础（当前 Mock 基线；真实 `/api/pet/think` 待实施）** | 现有 PetLayer/Pet2D/calico-cat/65 项回归；V2.1 决策评审通过 | 无主线并行（基础）；仅可准备接口契约/测试计划文档 | 不得把 Mock 当生产 AI；真实 `/api/pet/think` 与 Go 改动须单独评审；不得写 `ai_runs`/业务审计/长期记忆/聊天/工具/RAG；不得改 `PetAIController` 公共接口、默认参数、本地概率、DEV 测试能力 |
| **7 Runtime / 事件总线 / 路由感知 / PetLayer Adapter** | 阶段 6 基线；V2.1 决策；无需真实 AI 即可实施 | 无（所有后续阶段共同前置） | 不创建 World Geometry/Overlay/聊天/建议/任务 AI/Action Gateway/长期记忆/关怀邮件功能；不重写 PetLayer/Pet2D；业务模块不得依赖 pet 组件；事件不得含输入值/密码/聊天/文件/收件箱/管理/业务正文；V1 不接入 `/login`、`/s/`、`/m` |
| **8 只读 UI 世界几何** | 阶段 7 完成；世界感知开关默认关；`data-living-pet-world-*` 渐进标记允许 | 阶段 10 情绪/性格、阶段 12 规则建议原型、阶段 14 本地提醒（各自前置满足时）可并行；8 完成后解锁 9 与 13 | 不做物理移动/路径执行（阶段 9）；不创建 Overlay/视觉副本/copy 标记/renderer（阶段 13）；不读输入值/密码/聊天正文/文件内容/收件箱/管理及敏感业务区；不处理 Modal/Drawer/Popover 恶作剧；不改 PetLayer 物理 |
| **9 接入几何的桌宠物理行为** | 6 + 7 + 8 完成；SurfaceGraph/PathPlanner 只读基础；世界模式开关默认关 | 与 10–14（前置满足时）并行；13 不依赖 9 | 不创建第二套动作调度器/状态源；World Engine 不直接写 `pos`/DOM/物理；不改 Pet2D/素材；不做跨页任务/多任务（阶段 17）；无 AI 真实接口也可先用本地/规则验证 |
| **10 情绪与性格** | 7 事件/Awareness/Adapter；6 行为基础；独立开关默认关 | 与 8、9、12 规则原型、14 本地提醒并行 | 不提前做聊天/动作/长期记忆；不改本地规则概率默认（如调整须版本化、默认保持旧行为、对比验证并单独评审）；不让情绪触发邮件/强迫互动/自动发消息；不建 `pet_memories` |
| **11 聊天与陪伴（Conversation AI）** | 7 + 10；独立 `/api/pet/chat` 接口设计评审/实施批准；Conversation Provider 独立 lane；聊天开关默认关 | 与 8、9、12、14（前置满足时）并行 | 不复用/不修改 `/api/ai/chat`；不启用工具/RAG/默认长期记忆；不默认落库聊天记录/ai_runs/业务审计；不默认主动模型搭话；不做 Action 执行；不改现有 AiChat 面板；不做跨页任务 |
| **12 智能建议（Advisor AI）** | 7（业务事件/用户活动/页面）+ 10（性格/情绪可选影响语气，路线在 10 后）；独立 `/api/pet/advisor` 接口设计/审批；Advisor 结构化 Provider；建议开关默认关 | 与 8、9、11、14 并行（规则建议可在 7 后本地原型；AI 建议需接口评审） | 不自动执行任何平台操作（L2+ 执行依赖阶段 15 后端 Action Gateway）；不只凭点击次数猜意图；不读敏感正文/收件箱/管理/文件/聊天；不写长期记忆；不依赖 8/9 才能出本地业务规则建议，但世界几何增强需等 8 |
| **13 视觉副本 Overlay** | 7 + 8（元素/层/bbox/普通页面）；阶段 13 `data-living-pet-copy` 标记渐进评审；prank 开关默认关；ADR-07 范围 | 与 9、10、11、12、14 并行（不依赖 9/15） | 阶段 7–12 不得提前创建 renderer/Overlay root/Canvas/copy 标记；V1 不处理 Modal/Drawer/Popover；不做交互元素、不改真实 DOM/样式/表单/数据、不截图/不 cloneNode；Overlay 始终 `pointer-events:none`，不创建命中层/不拦截点击；不做业务动作；不做跨页联动 |
| **14 休息提醒和独立授权邮件关怀** | 7（用户活动/空闲/Runtime）；本地提醒可直接实施；邮件另需独立 opt-in/邮箱验证/频率限制/静默时段/暂停/退订/服务端授权校验设计评审 + 后端接口/任务 + 迁移批准（ADR-05）；默认关 | 本地提醒可在 7 后与 8–13 并行；邮件后端（设计/迁移批准后）可与主线并行 | 不复用/不修改 `task_email` 及其现有任务邮件；未完成独立 opt-in/验证/服务端授权校验前不得发送关怀邮件；不得仅前端校验授权；不因情绪发邮件；不把工作/聊天正文写入邮件；不提前建表/后端任务 |
| **15 Action Gateway 与后端强制确认票据** | 7 + 11/12（尤其 Task AI lane `/api/pet/task` 接口设计）；后端 Action Gateway/权限校验/单次票据端点/存储设计评审与实现；工具风险清单/scopes 评审；Action 开关默认关 | 与 13、14、16 并行（各自前置满足后；不依赖 8/9）；设计评审可与 11/12 同步，但 L3/L4 实现不得提前 | 不得将前端确认 UI 作为 L3/L4 安全边界；不复用 `aiApprovalHub`/`allow-session`/历史授权；L3/L4 无后端权限校验+单次确认票据不得执行；不提前开放业务写工具；不默认开启 L2 自动；不改现有 `/api/ai/chat`/AiChat；未批准不改 SQLite |
| **16 独立授权长期记忆** | 7 + 10 + 11；独立 `pet_memories` 表/API/consent/保留策略设计评审与迁移批准（ADR-04）；长期记忆开关默认关 | 与 8、9、12、13、14、15（前置满足时）并行 | 不复用现有 `memories`/不修改现有 AI 自动记忆抽取及工具；不默认保存聊天/文件/输入/业务正文；无显式授权不写入/不检索/不注入；不提前建表/前端 memory 模块；不改 SQLite（未批准） |
| **17 跨页面与多任务协同** | 7 + 9 + 11 + 15 + 16（建议 12/14 主线也稳定）；多标签 leader/BroadcastChannel 设计与评审；后端确认票据可用 | 与 18 的性能基准/监控准备并行；功能实现不早于上述前置 | 不提前跨页自动执行/多标签并发动作；未通过阶段 15 后端票据不执行写操作；未通过阶段 16 consent 不注入跨页记忆；不绕过 8/9 的只读几何与 PetLayer 物理权威；多设备云同步若需另评审 |
| **18 性能、安全和产品化** | 阶段 6–18 主线完成；性能/资源/隐私指标自阶段 7 起持续记录；安全和隐私评审 | 基准、泄漏、安全/隐私与可访问性检查可与最后阶段收尾并行；不新开功能 | 不新开功能范围；不改已固化默认开关/安全边界/只读限制；不重写 PetLayer/Pet2D；不删除权限/确认票据/隐私校验；未清理 `.local` 第三方素材/审核预览/测试页/Mock/dev hook/3D 资源不得发布；未审核不提交/不推送/不部署 |

### 13.1 阶段逐项说明

#### 阶段 6：AI 自主思考基础（当前基线；真实接口待实施）
- **前置条件**：现有 `PetLayer`/`Pet2D`/`calico-cat`/65 项回归基线。
- **可并行**：无主线并行；接口契约与测试计划文档可准备。
- **禁止提前开发**：不得把 Mock 视为生产 AI；真实 Go/SQLite 改动须单独评审；不得写 `ai_runs`/业务审计/长期记忆/聊天/工具/RAG；不得破坏现有 `PetAIController` 公共接口/默认参数/本地概率/DEV 测试能力。
- **实际新增能力（已完成 Mock 部分）**：`frontend/src/pet2d/ai/` 行为意图/上下文/控制器/执行器/性格/本地规则/Mock Provider；`aiEnabled` 默认关闭；异步节流/缓存/超时/退避/生命周期清理；`PetLocalRules` 保持概率；Mock 55/UI 31/回归 65 通过。
- **复用**：`PetLayer.scheduleNext()`、`PetIntentExecutor` 端口、UI tokens/ModalShell/Switch、既有设置/事件钩子。
- **待完成（阶段 6 真实接口）**：最小 Go `POST /api/pet/think`（ADR-01/02：鉴权、复用现有网关与 `aiChatCompletionWith`、无工具/RAG/记忆/聊天/`ai_runs`/业务审计/SQLite；允许无敏感运行指标与安全元数据；实现时须排除 `auditHTTPMiddleware` 并测试不写 `audit_logs`），新增 `HttpPetAIProvider` 并替换生产 Provider；补充错误/超时/指标/审计隔离测试。
- **目录**：已有 `frontend/src/pet2d/ai/`；未来按评审新增 `frontend/src/api/petAI.ts` 与 `internal/server/aipet*.go`（不现在创建）。
- **测试**：纯逻辑 55、UI 31、65 回归、Mock 场景、真实接口契约/无敏感写入测试（断言 `ai_runs`/`audit_logs`/`memories`/`pet_memories`/`ai_sessions` 无新增）、构建隔离/无 Console Error/Unhandled。
- **验收**：全部现有回归不退化；AI 默认关闭；失败/超时/非法输出本地兜底；生产无 Mock；`/api/pet/think` 满足 ADR-01/02。
- **风险与回退**：接口副作用严格测试；回退 `aiEnabled=false` → 纯本地规则；Provider 失败自动降级。

#### 阶段 7：全平台感知（Runtime + 事件总线 + 路由感知 + PetLayer Adapter）
- **前置条件**：阶段 6 基线；V2.1 决策；不依赖真实 AI。
- **可并行**：无主线并行（后续共同底座）。
- **禁止提前开发**：不创建 World/Overlay/聊天/建议/任务 AI/Action Gateway/长期记忆/关怀邮件；不重写 PetLayer/Pet2D；不修改业务视图依赖关系；事件不携带敏感内容；V1 不接入 `/login`、`/s/`、`/m`。
- **新增能力**：`platform/events` 中性类型化事件总线；`PetRuntime` 生命周期/调度/状态/单标签；`Awareness` 路由/页面（KeepAlive 兼容）/用户活动空闲/业务事件（`apiCall` 轻量 hook + 关键动作语义 emit）；`PetLayerAdapter` 连接现有 PetLayer；独立功能开关（感知默认关）与最小设置入口（复用现有设置体系）。
- **复用**：`router/index.ts`、`DefaultLayout.vue`（KeepAlive/布局）、`App.vue`、`PetLayer` 最小钩子、`apiCall`/`stores/auth`、`useToast`/`NotificationCenter`。
- **目录**：`platform/events/`、`living-pet/runtime/`、`living-pet/awareness/`、`living-pet/adapter/`；业务关键点可选 emit。
- **测试**：路由/KeepAlive 页面事件、登录/登出/切组织、隐藏/恢复、空闲阈值、apiCall 成功/失败/401/取消事件、payload 隐私/体积/节流、Adapter 单调度/无重复通知、原 65 回归、无 Console Error/Unhandled、构建隔离。
- **验收**：业务组件不依赖 pet 组件；不读输入值/敏感正文；事件不含敏感数据；页面隐藏/卸载停止感知；Runtime dispose 后无监听/定时器/事件订阅残留；AI/世界/聊天关闭时功能行为不变。
- **风险与回退**：事件噪声/性能/隐私泄漏、KeepAlive 语义错、apiCall 埋点影响错误处理（401 硬跳转）；回退关闭 `awareness` 开关 → Runtime 空闲/仅保留 PetLayer 现状。

#### 阶段 8：只读 UI 世界几何
- **前置条件**：阶段 7 完成；世界感知开关默认关；`data-living-pet-world-*` 渐进标记允许。
- **可并行**：与阶段 10 情绪/性格、阶段 12 规则建议原型、阶段 14 本地提醒（阶段 7 后均可）并行；8 完成后解锁 9/13。
- **禁止提前开发**：不做物理/路径执行（阶段 9）；不创建 Overlay/视觉副本/copy 标记（阶段 13）；不读取/不命名永久排除区域（输入框/密码/聊天正文/文件内容/收件箱/管理及敏感业务）；不扫描 iframe/富文本编辑/输入值；不修改业务 DOM 与 PetLayer 物理。
- **新增能力**：`ElementScanner/WorldGeometry/BoundingBox/CoordinateSpace`、只读可见元素/类型/可访问名/父子/交互状态/滚动容器/遮挡/裁剪、`world.geometry.updated` 节流、渐进 `data-living-pet-world-*` 标记、隐私硬排除与忽略规则、resize/scroll/zoom/动态稳定性、与 `.ai-panel/#fab-dock` 只读兼容。
- **复用**：`DefaultLayout` `.d-shell/.main/#fab-dock`、`ModalShell/DrawerShell/Popover/FileContextMenu` 层识别、现有 `PetLayer.refreshObstacles` 原型（只读兼容）、Vue 视图（按需渐进加标记）。
- **目录**：`living-pet/world/{scanner,geometry,types,coords,privacy}.ts`（阶段 8 只读部分）；不建空文件。
- **测试**：滚动容器/页面滚动/窗口 resize/缩放/KeepAlive 失活/弹窗抽屉 Portal/遮挡/动态列表/敏感区域零读取断言/大量元素性能预算/隐藏关闭释放 Observer/无 DOM 修改断言（MutationObserver 业务 DOM 不变）、65+55+31 回归。
- **验收**：只返回允许字段，永久排除区绝不读取名称/文本/值；滚动/resize 后 rect 正确转换；扫描 ≤预算（非滚动 ≤8ms、滚动 ≤2ms/帧、元素/深度上限）；隐藏/关闭零活跃 Observer/rAF；插件/无权限时禁用零开销。
- **风险与回退**：layout thrash、长 DOM/图表性能、Portal/KeepAlive/iframe；关闭 `worldSensor`/降级为只扫描显式 `data-living-pet-world-*` 元素 → PetLayer 原地面漫游/避障不受影响。

#### 阶段 9：接入几何的桌宠物理行为
- **前置条件**：6 + 7 + 8 完成；SurfaceGraph/PathPlanner 只读基础；世界模式开关默认关。
- **可并行**：与 10–14（前置满足时）并行；13 不依赖 9。
- **禁止提前开发**：不创建第二套动作调度器/状态源；World Engine 不直接写位置/物理/DOM；不改 Pet2D/素材；不做跨页任务/多任务（阶段 17）；真实 AI 非必需，先用本地/规则验证。
- **新增能力**：`CollisionDetector/SurfaceGraph/PathPlanner`、元素间行走/绕行/攀爬/跳跃建议（基于现有 11 动作 `walk/run/jump` 等，无新素材）、`PetHostCommand world.moveTo/climb`、滚动目标更新/元素消失取消、动态布局退避、保留用户优先级与 `reduceMotion` 限制。
- **复用**：PetLayer `loop()` 物理/边界/位置/动作状态、`PetHostAdapter`、Pet2D 动作；WorldGeometry 只读。
- **目录**：`living-pet/world/{surface,collision,pathplan}.ts` + `adapter` 命令扩展 + `PetLayer` 薄路径执行钩子（仍唯一物理者）；不提前创建。
- **测试**：路径绕障碍、表面切换/跳跃/攀爬、目标消失/滚动重算、弹窗覆盖/页面切换取消、拖动/抛掷/菜单抢占、reduceMotion/无路径回退地面、性能（planning ≤4ms/路径节点上限）、65 回归无退化、无 DOM 修改/无新 Console Error。
- **验收**：路径合理且不穿越不可达/敏感/被遮挡区域；**World Engine 只提供只读几何、表面与路径建议；PetLayer 始终拥有最终位置、物理、边界和用户交互优先权**；世界关闭时完全回退现有漫游；不改 Pet2D/素材。
- **风险与回退**：世界坐标/弹层/滚动/动态布局导致卡住或抖动；回退 `worldMode='floor'`（Adapter 命令拒绝、PetLayer 走原 bounds/safeTarget）；禁用表面/攀爬子开关；保持旧姿态 fallback。

#### 阶段 10：情绪与性格
- **前置条件**：7 事件/Awareness/Adapter、6 行为基础；独立开关默认关。
- **可并行**：与 8、9、12 规则原型、14 本地提醒并行。
- **禁止提前开发**：不提前做聊天（11）/动作（15）/长期记忆（16）；不改本地规则概率默认（需版本化、对比验证、默认保持旧行为并单独评审）；不让情绪触发邮件/强迫互动/自动发消息；不建 `pet_memories`。
- **新增能力**：`Personality` 单一状态源（基础性格/情绪/亲密度/关系）、事件→情绪规则/衰减、性格对行为偏好权重（**版本化、默认保持原有概率；建议先只影响 AI 提示/聊天语气/表现映射**）、情绪→现有动作/表现映射（无新美术）、`pet.emotion.changed`、持久化（身份隔离、可重置）。
- **复用**：`PetPersonality.ts` 三花小猫配置、`PetAIController.emotion`（迁移/委托避免重复）、`PetLayer.mood` 表现映射、Awareness 事件、现有 `PetState` 动作。
- **目录**：`living-pet/personality/`；`pet2d/ai/PetPersonality.ts` 作为性格定义来源保留（未来接入 service 快照）。
- **测试**：事件→情绪/衰减/关系边界、性格影响仅在开关开启且可回退、不因情绪催促互动/不发邮件、身份作用域清理、日志无敏感内容、65 回归。
- **验收**：只一处情绪/性格状态源；用户可重置/关闭；默认关闭或保持原行为；不新增美术/强迫提示/Console Error。
- **风险与回退**：沉溺式设计/情绪勒索、误改动作概率；严格安全文案/频率上限；回退 `personalityEnabled=false` 使用静态 `CALICO_CAT_PERSONALITY` 与原概率；保留旧测试。

#### 阶段 11：主动聊天与陪伴（Conversation AI）
- **前置条件**：7 + 10；**独立 `/api/pet/chat` 接口设计评审/实施批准（ADR-01）**；Conversation Provider 独立 lane；短期上下文基础；聊天开关默认关。
- **可并行**：与 8、9、12、14（前置满足时）并行。
- **禁止提前开发**：不复用/不修改 `/api/ai/chat`；不启用工具/RAG/默认长期记忆；不默认写聊天记录/`ai_sessions`/`ai_runs`/业务审计；不默认主动模型搭话；不做 Action 执行；不改现有 AiChat；不做跨页任务。
- **新增能力**：独立 Conversation lane（专用 Provider/Scheduler，不共用行为锁/上下文）、宠物聊天 UI（Interaction 层，复用 Modal/Drawer/UI tokens 但不改现有 AiChat）、用户显式聊天与受控规则/模板主动搭话（默认不调用模型）、流式显示/停止/重试、本地失败文案、短期会话上下文清空、可发简短气泡。
- **复用**：SSE 读取思路（`lib/sse.ts` 仅参考，不共享状态/历史）；`ui` 组件/`ModalShell`/`DrawerShell`；`PetAIController` 的预算/超时/退避思想；`PetLayer.showSpeech` 气泡能力（经 Adapter/Interaction 文案）；现有 AI 面板不受影响。
- **目录**：`living-pet/brain/lanes/chat/`、`living-pet/interaction/{chat,bubble}/`、`frontend/src/api/petAI.ts`（计划）、未来 Go `/api/pet/chat`、`living-pet/memory/shortTerm.ts`；均阶段 11 按评审创建。
- **测试**：关闭聊天零请求；显式发送流式正常/中断/失败/超时/空响应；不默认写长期记忆/`ai_runs`；不读未授权上下文；隐藏/路由/卸载取消；不与现有 AiChat 状态/会话冲突；65 回归（含 AI 面板避让/原对话功能）；无 Console Error/Unhandled；性能/成本预算。
- **验收**：聊天不依赖未修改 `/api/ai/chat` 的工具/RAG/记忆/run 行为；权限门控/取消/清理通过；现有 AI 面板功能零回归；聊天上下文不污染行为车道；用户可关闭/清空。
- **风险与回退**：误复用 `/api/ai/chat` 副作用；打扰/成本/隐私；回退 `chatEnabled=false` 隐藏入口/不请求；Provider 失败保留输入并显示可重试提示；本地 canned 问候可选。

#### 阶段 12：智能建议（Advisor AI）
- **前置条件**：7 业务事件/Awareness；10 人格/情绪（建议语气可选，路线在 10 后）；独立 `/api/pet/advisor` 接口设计/审批；Advisor 结构化 Provider；建议开关默认关。
- **可并行**：与 8、9、11、14 并行；规则建议可在 7 后本地原型（不交付未评审 AI 接口）；涉及自动打开页面/执行需等阶段 15（L1 建议本身不需 15）。
- **禁止提前开发**：不自动执行（L2+ 执行依赖阶段 15 后端 Action Gateway）；不只凭点击次数猜意图；不读敏感正文/收件箱/管理/文件/聊天；不写长期记忆；世界几何增强需等阶段 8。
- **新增能力**：规则/事件证据分析器（可解释低效路径、未用功能、错误/冲突/任务逾期提示等）、建议对象含证据引用/置信度/冷却/用户忽略或采纳反馈、建议 UI（短气泡/建议卡，不频繁打断）、按建议生成结构化的 Action Gateway 提议（不自动执行）。
- **复用**：`platform/events`（`business.action.*`、route/page/user idle）、`InboxCenter`/`Toast`/必要时 interaction 面板、Agent/结构化 Provider、`ActionGateway`（仅提议，阶段 15 后端执行）。
- **目录**：`living-pet/advisor/`、`living-pet/brain/lanes/advisor/`（规则先本地，AI 接口评审后创建）；不提前建空文件。
- **测试**：构造真实事件序列验证证据链/不凭空猜意图（如仅点击次数高不直接断言意图）；冷却/打扰预算/免打扰；用户采纳/忽略记录（仅在记忆权限允许才持久化偏好）；不读取业务正文；无 AI 时规则建议可用；失败静默。
- **验收**：每条建议展示依据（事件/规则）且不夸大；无证据时不出建议；关闭开关零影响；跨用户/组织隔离；不影响 65 回归。
- **风险与回退**：误判/烦人、隐私/偏见；高置信阈值+用户反馈+冷却；回退 `advisorEnabled=false` 只保留本地任务提醒/不请求不提示。

#### 阶段 13：视觉副本 Overlay（V1 视觉恶作剧）
- **前置条件**：7 + 8 完成；`data-living-pet-copy` 标记渐进评审；prank 开关默认关；ADR-07 范围。
- **可并行**：与 9、10、11、12、14 并行（不依赖 9/15）。
- **禁止提前开发**：阶段 7–12 不创建 renderer/Overlay root/Canvas/copy 标记；V1 不支持 Modal/Drawer/Popover（也不处理 menu/toast/fixed）；禁止交互元素、真实 DOM 修改、截图/cloneNode、永久排除区；Overlay 始终 `pointer-events:none`，**不创建命中层、不拦截/吞掉点击**；不执行任何业务动作；不做跨页联动。
- **新增能力**：独立 Overlay root/Canvas、`VisualDescriptorRegistry`（仅 `data-living-pet-copy` 普通页面非交互非敏感元素）、视觉遮罩/视觉副本、搬运/推拉/碎片/遮挡视觉动画、超时/Esc/路由/可见性/关闭功能恢复、`MutationObserver` 验证真实 DOM 未改、严格禁选清单。
- **复用**：WorldGeometry 快照/坐标、Canvas 2D、tokens、事件总线/Interaction；不改 Pet2D/PetLayer/业务组件 DOM；少量 `data-living-pet-copy` 标记按阶段渐进审核添加。
- **目录**：`living-pet/renderer/`；App 级 Overlay root 挂载点（阶段 13 才创建）；严禁提前创建空 engine。
- **测试**：MutationObserver 断言操作期间真实 DOM/属性/样式/表单值/滚动零变化；永久排除区域（输入框/密码/聊天/文件/收件箱/管理/敏感业务）不被选中/复制/读取；仅普通页面非交互元素；Overlay `pointer-events:none` 且合成点击验证不拦截/不吞点击；自动恢复/Esc/路由/隐藏/关闭清理；Canvas/rAF/粒子释放无泄漏；不处理 Modal/Drawer/Popover；UI Token 门禁；65 回归/性能。
- **验收**：只作用于非交互、非敏感、显式 opt-in 的普通页面元素；不修改真实业务 DOM/数据/表单；Overlay 默认且 V1 始终 pointer-events:none、不拦截用户点击；用户可随时停止；关闭功能零 Canvas/监听开销；不影响正常使用和 65 回归。
- **风险与回退**：风格化副本非像素级、误选敏感/交互元素、可访问性/性能；仅描述符高度可控的非交互普通元素、短时、自动恢复；回退 `prankEnabled=false` 不挂载 overlay/不创建 Canvas/rAF；任何 DOM 变更/点击拦截测试失败立即回退。

#### 阶段 14：休息提醒和独立授权邮件关怀
- **前置条件**：7 `user.activity/user.idle`、Runtime/Care 本地计时、Interaction 通知；**邮件另需独立 opt-in/邮箱验证/频率限制/静默时段/暂停/退订/服务端授权校验设计评审 + 后端接口/任务 + 迁移批准（ADR-05）**；默认关闭。
- **可并行**：本地提醒可在阶段 7 后与 8–13 并行；邮件后端（设计/迁移批准后）可与主线并行；不依赖 8/9/11/12/13/15/16。
- **禁止提前开发**：不复用/不修改 `task_email` 与现有任务提醒；未完成服务端独立同意/验证/校验前不发关怀邮件；不得仅前端校验授权；不因情绪发邮件；不提前建表/后端任务；不把工作/聊天正文写入邮件。
- **新增能力**：
  - 本地工作会话/连续活跃/离开计时、休息提醒/长时间离开关怀（气泡/静默提示/可选站内信）；免打扰/工作专注/频率设置；
  - 授权邮件关怀：独立 opt-in（不复用 `task_email`，服务端记录同意）、邮箱验证/确认流程、频率上限、静默时段/时区、暂停、退订（邮件内链接/设置页）、发送日志最小化、服务端授权校验；**绝不因情绪状态触发邮件**；服务端权威执行，防多端/前端绕过。
- **复用**：`platform/events`、Interaction/Toast/`NotificationCenter`；后端现有 `schedule.Scheduler/EventBus`、SMTP `notify/email.go` 底层发送能力（仅作投递基础设施，独立任务/topic/模板/同意/验证/退订逻辑；不改变现有任务邮件行为）；未来 `/api/pet/care` 接口与表（需批准）。
- **目录**：`living-pet/care/`；未来 Go `internal/notify` 扩展/care job、`internal/server/petcare*.go` 接口（规划文件名）、migrations（受控）。
- **测试**：本地计时准确/空闲恢复/免打扰/冷却/重启恢复策略；关闭/撤销立即停止；邮件 consent 默认关、未验证邮箱不发、未授权/撤销不发、退订立即生效、静默时段/频率/多端/多设备去重、服务端防绕过、模板不含工作内容/聊天正文、无情绪触发；不破坏现有 `task_email` 任务提醒与 65 回归。
- **验收**：通知不频繁不扰民；邮件必须独立明示同意/邮箱验证/可随时退订/服务端授权校验；不泄露敏感数据；关闭功能零请求/零后台任务；现有邮件/任务提醒不退化。
- **风险与回退**：邮件骚扰/合规、SMTP 配额/隐私；服务端强限制+退订链接+重试上限；回退关闭 `careEmail` 停止新任务/退订全部；本地关怀关闭保留原 PetLayer 无提醒行为。

#### 阶段 15：Action Gateway 与后端强制确认票据
- **前置条件**：7；11/12（尤其 Task AI lane 与 `/api/pet/task` 接口设计/批准）；**后端 Action Gateway/权限校验/服务端单次确认票据端点/存储设计评审与实现（ADR-03）**；工具风险清单/scopes 评审；Action 开关默认关。
- **可并行**：在满足前置后可与 13、14、16 并行（不依赖 8/9）；接口设计评审可与 11/12 同步，但 L3/L4 实现不得提前；阶段 15 是阶段 17 前置。
- **禁止提前开发**：不得以仅前端确认/前端直接调用写 REST 作为 L3/L4 最终安全方案；不复用 `aiApprovalHub`/`allow-session`/历史授权；L3/L4 无后端权限校验+一次性票据不得执行；不提前开放业务写工具；不默认开启 L2 自动；不改现有 `/api/ai/chat`/AiChat；未批准不改 SQLite。
- **新增能力**：前端 Action Gateway 提议/确认 UI/取消/结果展示 + **后端强制 Action Gateway**（ToolRegistry/Schema/服务端权限 L0–L4/后端单次确认票据生成校验/原子一次性使用/取消/结果/最小审计）、Task AI lane（`/api/pet/task` 自然语言 → 结构化 plan/tool proposals，仅提议不执行）、首批工具映射现有 Workbench 能力（打开页面 L2，任务创建/更新 L3，删除/发送/权限 L4 等，按角色/功能启用；L2 自动默认关闭）。
- **复用**：前端 `confirm.ts`/`ConfirmHost.vue`/`ModalShell` 交互样式、`ToolCallList` 模式参考；后端 RBAC/feature/信封/审计基础设施与现有内部业务处理函数（后端内部复用；不复用旧审批放行语义）；中性事件总线；Task Provider 结构化校验。
- **目录**：`living-pet/action/`、`living-pet/brain/lanes/task/`；未来 Go 后端 Action Gateway/确认票据接口/存储（阶段15接口评审；可能需 `pet_action_confirmations` 未来迁移，未批准不改）。
- **测试**：每个工具 L0–L4 策略表；AI/用户提议→schema→后端 policy→后端票据→确认 UI→后端校验执行全流程；L3 每次确认、L4 每次强确认、无本会话放行/长期授权跳过；票据绑定具体操作/参数摘要/用户/有效期/一次性、篡改参数/用户/过期/重放全部拒绝；取消/超时/重复提交/幂等；无权限/未登录/切组织/登出拒绝；prompt injection 不绕过确认；不读敏感正文；现有 65 回归 + 现有 AiChat 审批/对话零退化；审计无正文；无 Console Error/Unhandled。
- **验收**：任何 Living Pet 业务写操作只经 Action Gateway；**权限校验与票据校验在后端强制执行**；L3 每次确认、L4 每次强确认；AI 不能直接发写 REST/伪造确认；取消/失败可恢复；工具 schema/权限/审计可解释；关闭功能只读/无操作。
- **风险与回退**：不可逆误操作/权限提升/prompt injection/前端绕过；最小工具集+默认关闭+后端强制权限+单次票据+最小审计；回退 `actionEnabled=false` 或降级为 L1 建议只展示不执行；逐工具 kill switch。

#### 阶段 16：独立授权长期记忆与个性成长
- **前置条件**：10 Personality、11 Chat、7 Awareness、明确 consent UI；**独立 `pet_memories` 表/API/consent/保留策略设计评审与迁移批准（ADR-04；不复用现有 `memories`）**；长期记忆开关默认关。
- **可并行**：与 8、9、12、13、14、15（前置满足时）并行。
- **禁止提前开发**：不复用现有 `memories`/不修改现有 AI 对话自动记忆抽取与工具；不默认保存聊天/文件/输入/业务正文；无显式授权不写入/不检索/不注入；不提前创建表/前端 memory 模块；未批准不改 SQLite。
- **新增能力**：独立 `pet_memories` 的用户授权长期记忆（显式保存/确认、事实/偏好条目、查看/删除/清空/关闭、来源与敏感度）、记忆检索注入门控（仅按 purpose/lane 注入最小片段）、情绪/亲密度/关系成长（阶段 10 扩展持久化与成长曲线/上限/安全边界）、多标签/多设备同步策略（本地缓存+后端版本/冲突；跨设备同步具体范围阶段16评审）。
- **复用**：**不复用 `memories` 表/工具**；仅参考 `internal/db/memories.go` 的 CRUD 模式；独立 `internal/db/pet_memories*` + 未来 Go `/api/pet/memories` 与迁移；Awareness/Interaction/Chat/Brain、`apiCall`/信封、事件总线。
- **目录**：`living-pet/memory/{shortTerm,longTerm,manager}.ts`、`living-pet/personality/` 扩展、`living-pet/ui/memory`；未来 Go 接口与迁移（阶段16评审，不现在创建）。
- **测试**：默认关闭不写入；显式保存/删除/清空/关闭生效；不默认保存聊天/文件/输入/业务正文；按 org/user 隔离与切换清理；无 consent 不检索/不注入；记忆内容不进入日志/事件；跨标签/设备冲突与撤销；注入长度/数量上限；现有 AI 对话 `memories`/RAG 不受影响；65 回归/构建隔离。
- **验收**：用户完全控制独立长期记忆生命周期；默认无敏感入库；现有 AI 对话记忆与 `memories` 表/自动抽取完全独立不受影响；身份/组织切换不泄漏；关闭后无记忆请求/存储；无 Console Error/Unhandled。
- **风险与回退**：隐私/记忆投毒/错误人格成长/多端冲突；显式确认、来源标记、可删除、默认关闭、上限/过期；回退清空当前用户 `pet_memories` 并关闭同步，保留阶段 10 性格本地数据。

#### 阶段 17：跨页面与多任务协同
- **前置条件**：7 + 9 + 11 + 15 + 16（建议 12/14 主线稳定）；多标签 leader/BroadcastChannel 设计评审；阶段 15 后端确认票据可用；跨页面任务队列/状态持久化与取消/幂等设计评审。
- **可并行**：与阶段 18 的性能基准/监控准备并行；功能实现不早于上述前置。
- **禁止提前开发**：不提前跨页自动执行/多标签并发动作；未通过阶段 15 后端票据不执行写操作；未通过阶段 16 consent 不注入跨页记忆；不绕过阶段 8/9 的只读几何与 PetLayer 物理权威；多设备云同步若需另行评审。
- **新增能力**：跨页面任务编排（例如“打开某页→定位→建议→确认操作→返回”）、跨路由切换保留/恢复上下文与安全取消、KeepAlive 页面激活同步、多标签页协作（单 leader 调度、BroadcastChannel 非敏感事件/设置同步、冲突取消/防重复动作）、多任务队列/优先级/暂停/恢复/取消、跨页面世界目标重新采集（目标消失时安全中止）。
- **复用**：Runtime 调度器/AIRequestScheduler、Action Gateway 状态机/后端确认票据、WorldGeometry/PathPlanner（目标失效处理）、KeepAlive 页面生命周期桥、EventBus、Memory 短期上下文；`PlatformEventBus` 扩展跨标签桥（仅非敏感）。
- **目录**：`living-pet/runtime/{scheduler,taskQueue,leader}.ts`、`platform/events/broadcast.ts`（阶段 17）；跨页面任务模块按需，不提前建。
- **测试**：多步任务跨路由执行/中止/恢复；页面切换/隐藏/登出/权限撤销取消；多标签 leader 唯一、无重复行为 AI/提醒/动作；多任务并发限制与优先级；目标元素消失/滚动/弹窗变化取消路径；确认票据在任务中途仍需有效且不跨操作/任务复用；65/专项回归/无泄漏。
- **验收**：跨页面操作安全可解释、用户随时取消/接管；不会重复执行付费/写操作/提醒；页面/标签关闭清理完整；不修改业务页面结构（仍通过现有导航/Adapter/后端 Gateway）。
- **风险与回退**：状态跨页面残留、多标签竞态/重复执行、复杂任务失败；任务状态机显式取消/超时、单 leader/单次票据/幂等；回退 `multiPageTasksEnabled=false` 仅允许当前页任务/单标签运行，保留既有页面功能。

#### 阶段 18：性能、安全和产品化
- **前置条件**：全部主线阶段完成；性能/资源/隐私指标自阶段 7 起持续埋点；安全/隐私/合规审查。
- **可并行**：性能基准、泄漏测试、安全/隐私与可访问性检查可与最后阶段收尾并行；不新开功能。
- **禁止提前开发**：不借优化新增功能范围/改已固化默认开关/安全边界；不重写 PetLayer/Pet2D；不删除权限/确认票据/隐私校验；未清理 `.local` 第三方素材/审核预览/测试页/Mock/dev hook/3D 资源不得发布；未获审核不提交/推送/部署。
- **新增能力**：统一性能预算与采集（事件延迟、几何扫描耗时/layout thrash、rAF/FPS、内存、监听器/定时器/Observer 数量、AI 请求/成本/失败率、Canvas DPR 上限）、降级策略（低端设备/隐藏/高负载下关闭世界/恶作剧/自动建议）、发布配置与功能开关矩阵、隐私/授权审计面板、文档与迁移/回滚手册、清理 `.local` 第三方素材与审核预览、生产构建隔离确认、长期运行/泄漏/压力测试、可访问性与用户体验打磨、版本化设置迁移。
- **复用**：全系统模块、现有构建/UI Token 检查、65+55+31 回归、CDP 自动化测试脚本、`.gitignore` 隔离策略。
- **目录**：`living-pet/testing/`、`debug/`（如需要）、`docs/` 报告；不新增不必要的运行时模块。
- **测试**：冷启动/长时间运行内存/定时器/监听器/Observer/AbortController 泄漏；事件突发/大量 DOM/滚动/Canvas 压力；网络慢/断网/超时/403/401；多标签/多设备/身份切换；构建产物不含 `.local`/测试页/Mock/dev hook/3D；UI Token/vue-tsc/pnpm build；完整回归与全部阶段验收。
- **验收**：全部阶段功能可开关/可降级/无严重性能回归；无 Console Error/Unhandled；生产默认最小权限关闭；监控不含敏感数据；文档/运维/回滚路径完整；用户审核通过。
- **风险与回退**：优化引入回归/隐藏行为变化；以基准测试与 canary 开关逐步启用，任何阶段可回退到本地规则/仅现有 PetLayer；保留旧设置/兼容迁移。


---

## 14. 第六阶段现有实现需要调整的事项（均未修改，仅建议）

| # | 现有实现（代码依据） | 与 Living Pet 目标的冲突/限制 | 建议调整（阶段/方式） |
|---|---|---|---|
| 1 | `PetLayer.vue` 直接 new `MockPetAIProvider`/`UnavailablePetAIProvider`（第 312–329 行）；无 `HttpPetAIProvider`；`PetAIProvider.ts` 头注释仅规划 `/api/pet/think`；routes 无 `/api/pet/think` | 生产无真实 AI 能力；Mock 阶段不可当真实接入 | 先完成阶段 6 真实最小 `POST /api/pet/think` + `HttpPetAIProvider` + `frontend/src/api/petAI.ts`（需单独评审 Go 改动）；**ADR-01/02：仅独立行为接口，不写 `ai_runs`/业务审计/长期记忆/聊天/工具/RAG，允许无敏感运行指标与安全元数据；实现时须排除 `auditHTTPMiddleware` 并测试不写 `audit_logs`**；Provider 选择从 PetLayer 构造逻辑抽成注入工厂；保留 `Unavailable` 作为离线降级之一 |
| 2 | `PetLayer.vue` 的 `wb-pet-settings`/`wb-pet-position`（第 55–56、106–128、346–358 行）是全局 local key，不按 user/org 隔离；`identityReset.ts` 不清理宠物数据 | 未来性格/情绪/consent/记忆/关系存入会跨账号/组织泄漏，且不符合隐私要求 | 在存放任何身份敏感宠物数据前（最迟阶段 10/16，最好阶段 7 一并）：为本地存储增加 schema version + `userId/orgId` 作用域/迁移策略；登出/切组织清理身份作用域宠物数据（保留基础 UI 偏好按决策）；不要复用旧 key 存敏感数据 |
| 3 | `PetAIController` 内部持有 `emotion`（第 128、570、586 行，`getEmotion` 暴露），`PetLayer` 又有 `mood`（第 143、528 行）；`PetPersonality.ts` 静态配置 | 未来 Personality/Emotion 会有第三套状态；行为/聊天/UI 不一致 | 阶段 10 建立 Personality 单一状态源；`PetAIController` 改为注入只读 Emotion/Pronunciation snapshot + `notifyIntentExecuted` 回调更新服务；保留旧 `getEmotion()` 兼容/测试；明确 `mood` 为表现层映射而非业务情绪源 |
| 4 | `PetAIController` 单 `inFlight` 锁/单一 `eventThinkDueAt`/`nextRegularAt`（`PetAIController.ts` 全类） | 不能直接承担 Chat/Task/Advisor 请求，否则互相阻塞/上下文/预算污染 | 保留为 Behavior lane 专用；Brain 增加 `AIRequestScheduler`/独立 lane provider/controller；不得复用此锁做全局锁；共享仅传输/预算/事件 |
| 5 | `PetAIProvider.think` 仅接收 `{context, personality, signal}` 返回 unknown（`PetAIProvider.ts:20–26`）；`PetContext` 仅宠物自身状态（`PetContext.ts`） | 无法表达聊天/任务/建议/世界目标/记忆/权限上下文 | 新增并行 Provider 接口（见 8.3），行为接口保持兼容；上下文构建器按 lane 注入 `PetAwareness/Memory/World` 的精简切片，不把平台/业务正文塞入现有 `PetContext` |
| 6 | `PetLayer.vue` 直接 `useRoute`/`loggedIn` 计算 `hostVisible`（133–136 行）并直接连接 AI 事件（多处）；无 Adapter 注册 | Runtime/Awareness 若另起路由/交互监听会重复/不一致；PetLayer 与高层耦合加深 | 阶段 7 引入 `PetLayerAdapter` 并被 Runtime 注册；保留 PetLayer 既有 `hostVisible` 实现；交互事件由 Adapter 归一化，避免 `wake/touch/pointerdown` 多次 `notifyInteraction` 重复计数；Runtime 从 Adapter/中性事件读取路由/活动 |
| 7 | `PetLayer.vue` 直接 `document.querySelectorAll('.ai-panel,#fab-dock')` + 固定 `TOP_SAFE=84` + 视口 bounds（第 58–62、331–338、435–449 行） | World Engine 阶段需要统一只读几何，避免两套 DOM 查询；但物理权威不可迁移 | 阶段 8 保持 PetLayer 现有避障（回归安全），WorldGeometry 只读兼容 `.ai-panel/#fab-dock`；阶段 9 通过 Adapter 传入**只读几何/表面/路径建议**，PetLayer 最终拥有并决定位置/物理/边界/用户优先权，固定 bounds 保持 fallback；不要直接改 PetLayer 物理（ADR-08） |
| 8 | `PetLayer.vue` 仅 `.pet`/设置弹窗/菜单基本语义，`PetLayer` 设置面板无 consent/记忆/邮箱管理；`wb-pet-settings` 单 `aiEnabled` | 后续多能力授权不能全部塞进一个开关；用户需要查看/撤销/清空/邮件频控；L3/L4 不能用长期授权跳过 | `aiEnabled` 保持只控制 Behavior AI；**ADR-09：所有新增能力独立开关、默认关闭，L2 自动默认关；L3/L4 逐次确认，不能长期授权跳过**；阶段 10/16 扩展设置面板（复用 ModalShell/tokens，不重做 UI）；后端权威保存独立邮件同意/验证/退订、`pet_memories` 与后端动作票据/同意（详见 §12/§18） |
| 9 | `PetAIController` 的 `notifyInteraction` 调用点分散（`wake/touch/happyJump/onPointer...`），一次点击可能触发多次 contextVersion++/debounce 重置 | 未来事件总线/AI 预算/情绪记录会收到重复事件，影响节流/统计/Advisor | 阶段 7 Adapter 统一归一事件（如 pointerdown 仅 barrier 失效、touch/click 一次 `pet.interaction`），保留行为 AI 现有语义（测试 55/31 更新需保持通过） |
| 10 | `PetAIController` 默认参数与本地规则概率已验证；`PetPersonality` 的 `conspicuousActions=['paw','jump']` 固定 | 阶段 10 若让性格影响概率/动作权重，会破坏第六阶段“不得改变原概率除非验证并报告”的约束 | 性格先只影响 AI 提示/聊天语气/表现映射；若阶段 10 要调整本地概率权重，必须版本化配置、默认保持中性/旧概率、提供对比验证与回退开关 |
| 11 | `PetLayer.vue` DEV `window.__petAI` 测试钩子（第 323–329 行，生产已剥离） | 阶段 7+ 测试/诊断需要扩展但生产不能泄调试入口 | 保留 DEV-only 钩子并迁移到 `living-pet/testing`/DEV 适配层；增加断言生产 dist 无 `__petAI`/测试页/`.local`（沿用现有构建检验）；不要让业务模块依赖该钩子 |
| 12 | `PetLayer` 当前 `onVisibilityChange/onPageHide/watch(hostVisible)` 各自处理 AI 暂停/恢复；`hostVisible` 排除 `/m`、`/s/`、`/login` | Runtime 若再各自订阅 visibility/route，可能重复取消/恢复；移动端无桌宠 | Stage 7：Runtime 通过 Adapter 接收可见性/页面状态，不重复运行 PetLayer 的循环；**ADR-10 固化：Living Pet V1 限定 PC 已登录桌面页面，不接入 `/login`、`/s/`、`/m`；移动端/分享页/登录页永不启动 Runtime 后台请求/几何扫描/Overlay**（未来支持需另行评审） |
| 13 | `PetAIController` 失败退避/缓存与 `PetLayer` 持久化目前不跨页面/重载（缓存仅内存、失败计数内存） | 刷新/切路由后重复请求/预算重置可能增加成本 | 保持行为缓存内存（避免敏感持久化）；阶段 7/18 由 Runtime 全局预算/多标签 leader 避免重复；不要持久化原始上下文/AI 输出 |
| 14 | 现有测试（`/tmp` CDP 脚本）依赖 `window.__petAI.getStats()/setProvider` 和 DOM 选择器 | 阶段 7+ 架构变化容易破坏回归 | 保留现有测试 API/选择器/默认关闭/本地规则行为；新增测试覆盖 Adapter/事件/Runtime 清理；每阶段跑 65+55+31 并更新/补充报告 |
| 15 | `PetIntentExecutor` 当前仅接受行为 `PetIntent`；宿主端口只 `canExecute/execute` | 无法承载世界导航/动作网关任务指令 | 保持行为 `PetIntent` 独立；阶段 9/15 新增 `PetHostCommand`（Adapter）与 `PetToolDefinition`/`ActionGateway`，不要扩展 `PetIntent.action` 为任意工具/坐标/脚本 |
| 16 | 现有 `/api/ai/chat` 与前端 `useAIChat/AiChat` 仍保留工具/记忆/RAG/run 写入；`aiApprovalHub` 支持 `allow-session`；`create_task` 无审批 | 若 Living Pet 直接复用会违反隐私/确认/审计边界；现有审批语义与 L3/L4 要求冲突 | **ADR-01/03/04：Living Pet 不复用 `/api/ai/chat`、`aiApprovalHub`/`allow-session`、`memories` 自动抽取；四类 AI 使用独立 `/api/pet/*` 接口；Action Gateway 必须后端强制权限校验/单次确认票据；长期记忆独立 `pet_memories`（不复用 `memories`）；现有 AI 面板功能与自动记忆抽取保持独立且不改** |

---

## 15. 现有代码可能存在的架构风险

| 风险 | 代码依据 | 影响 | 缓解建议 |
|---|---|---|---|
| `PetLayer.vue` 单文件超大（55KB+，1700 行，位置/物理/菜单/设置/音效/AI/避障/生命周期全在一起） | `frontend/src/components/pet/PetLayer.vue` | 修改易回归、测试耦合、后续接入 Adapter/World/Interaction 风险高 | 不重写；用 Adapter 建立边界；仅把新增逻辑放 `living-pet/`；必要时阶段 18 才进行保守辅助模块抽取；保持 65 回归 |
| 无统一前端事件总线，ad-hoc `window` CustomEvents | `TabBar.vue:49`、`HomeView.vue:223`、`DefaultLayout.vue:90`、`useInboxList.ts:112`、`QuickSearchModal.vue:92`、`AiChat.vue:230–233`、`AiJobsView/Sidebar` | 事件无类型/无来源验证/无清理；全局命名污染；易重复监听或漏清理 | 阶段 7 新建中性 `platform/events` 类型总线 + 桥接旧事件；业务模块逐步迁移，不依赖 pet；限制 payload/隐私；统一退订 |
| `DefaultLayout` `<KeepAlive>` 缓存全部页面 | `DefaultLayout.vue:277–283` | `page.mounted/unmounted` 语义错、WW DOM/几何缓存失效漏、内存驻留、隐藏页面事件泄漏 | 阶段 7 `PageLifecycleBridge` 用 `route.changed` + `onActivated/onDeactivated` + `page.*` 语义；World Engine 只扫描活动页；清理缓存元素引用；阶段 18 评估 KeepAlive include 优化 |
| 无全局 Overlay root，弹层分散 `Teleport to="body"`/`#fab-dock`；层级复杂 | `ModalShell.vue:62`、`DrawerShell.vue:122`、`Popover.vue:90`、`AiChat.vue:286`、`DefaultLayout.vue:275`、`scales.css:65–71` | 跨层 UI 副本/确认/聊天 UI 定位困难；覆盖真实弹窗需匹配层级；易被遮挡或挡操作 | 阶段 7 建集中 `OverlayRoot`（独立于 PetLayer）；阶段 8 识别层；阶段 10/11 复用 ModalShell/DrawerShell 或新层；阶段 13 先仅 base page 元素；新增 z token 走 UI Token 门禁 |
| 无虚拟滚动，大列表整 DOM；页面复杂图表动态 DOM | `DataTable.vue` 全量 `v-for`；`TreeNode.vue` 递归；`PipelineGraph.vue` SVG/ResizeObserver/pointer 监听；滚动样式 82 处 | 全量扫描/DOM 操作性能差、layout thrash、动态元素干扰路径/表面 | 阶段 8 显式 opt-in/数量深度上限/可见性裁剪/稳定性过滤/节流；不每帧全扫；大动态图默认 opaque/ignore；实际性能预算测试 |
| 可访问名称/语义标记覆盖低 | 187 button vs 31 aria-label/43 role/11 data-*；`ExplorerSidebar`/`TreeNode`/`DataTable`/看板无统一语义 | World Engine 无法可靠命名/选择元素；视觉恶作剧无法安全识别 | 阶段 8 引入 `data-living-pet-world-*` 显式标记并按需渐进添加；无标记元素降级 opaque/decor；不靠纯 class 文本猜测；灰度验收 |
| `localStorage` 全局非身份作用域、无多标签同步 | `PetLayer.vue` STORAGE_KEY/POSITION_KEY；`auth.ts` localStorage；`common.ts` clearAuthState；无 storage/BroadcastChannel 监听 | 跨账号/组织泄漏宠物设置/未来记忆/consent；多标签重复 AI/提醒/动作 | 阶段 7 清理/事件桥；敏感状态阶段 10/16 迁移身份作用域/后端权威；阶段 17 leader+BroadcastChannel；登出/切换组织清理并取消请求 |
| 401 全局硬跳转页面 | `lib/common.ts:115–120` `handleUnauthorized` `window.location.href` | Runtime/AI/几何/动作在登出瞬间突然页面重载；事件/确认流被中断 | 依赖卸载清理 + 401 事件桥；Action Gateway/聊天请求显式处理 401 错误不悬挂；阶段 7 在跳转前清理 Runtime；不在 `apiCall` hook 中做阻塞副作用 |
| `PetLayer` 与现有 `PetAIController` 直接耦合、有 DEV 测试钩子 | `PetLayer.vue:19–26,308–329` | 未来换 Runtime/provider、或多标签/多车道时改造易破坏测试/行为 | 保留兼容接口+测试；阶段 7 Adapter 注入，Provider 工厂替换为真实 HTTP；保持 DEV-only hook 与生产剥离验证 |
| 现有前端 AI 面板与 Living Pet 若误共享状态/接口 | `useAIChat.ts`（localStorage/sessionStorage/session/run/approval）、`AiChat.vue`、`api/ai.ts`；后端 `/api/ai/chat` 副作用 | Living Pet 聊天会写 ai_runs/会话/记忆、工具自动执行干扰 AI 面板；上下文/审批冲突 | 严格独立 Chat lane/接口/存储/审批/取消；不复用 `/api/ai/chat`；不修改 AiChat；若未来共享底层 gateway/helper 仅后端复用无状态部分 |
| 后端事件/审批仅进程内内存 | `internal/schedule/bus.go`、`internal/server/aiapproval.go`（内存 hub/allow TTL） | 多实例部署时事件/确认/放行不一致；重启丢失；不适用于 L4 安全确认 | Living Pet 确认票据/邮件/跨端状态以服务端 DB/单次票据为准（未来阶段批准）；不依赖内存审批做 L4；单实例部署说明/能力降级 |
| 数据库现有 `memories` 无同意/来源隔离且由 AI 对话自动抽取 | `000021_memories.up.sql`、`aimemory_extract.go`、`aimemory.go`、`aichat.go:248` | 若混用会导致未授权记忆/隐私/跨功能污染；删除/关闭机制缺失 | Living Pet 不默认写入/不自动抽取；长期记忆阶段 16 独立来源/consent/CRUD API 与迁移（需批准）；现有 AI 对话记忆保持原功能 |
| 现有邮件通知与 `task_email` 耦合、全局 SMTP 开启、mail_logs 存正文 | `internal/notify/email.go`、`user_org_feature.go`、`000027_mail_logs.up.sql`、`config.yaml` `notify.email` | 误用 `task_email` 授权发关怀邮件会违反独立授权/退订/频控要求；正文落库隐私风险 | 阶段 14 独立 consent/偏好/退订/服务端检查/最小模板；不复用 task_email 语义；评估 mail_logs 最小化/保留策略；不因情绪发信 |
| 动作安全语义冲突：`create_task` 无审批、写工具 `allow-session`、`tools: true` 全局、MCP read_only 自动等 | `aitools.go` 工具表、`aiapproval.go`、`ToolCallList/AiApprovalBar`、`config.yaml:66` | 直接复用会绕过 Living Pet L3/L4 逐次确认；AI 可能误调用工具 | **ADR-03：后端强制权限校验 + 单次确认票据；L3 每次确认、L4 每次强确认；不复用 allow-session/长期授权；前端确认仅为 UI；默认关闭；现有 AI 面板策略不改** |
| 依赖外部 CDN Mermaid 渲染（AI 消息） | `AiMessage.vue:62` 注释 | Living Pet/聊天若复用 Markdown 渲染可能引入外部网络/隐私/离线失败；安全清洗已有 DOMPurify | Living Pet 聊天气泡渲染避免自动加载外部 Mermaid CDN 或明确禁用/延迟同意；继续 sanitize；不把 HTML 注入视觉副本/DOM |
| 世界几何/视觉恶作剧的安全与可访问性 | 当前大量敏感输入/文件 iframe/聊天正文/收件箱/管理区/无虚拟滚动/复杂浮层 | 误读敏感文本或覆盖可点击控件造成误操作；性能差；恶意脚本/事件 | 见 9/10（ADR-06/07）：永久排除输入框/密码/聊天/文件/收件箱/管理/敏感业务；视觉副本仅普通页面非交互非敏感显式 opt-in；Overlay 始终 `pointer-events:none` 不拦截点击；不处理 Modal/Drawer/Popover；自动恢复；DOM 零变更/零敏感读取测试；默认关闭 |

---

## 16. 性能和安全风险

### 16.1 性能风险与预算

| 风险点 | 说明/现状依据 | 预算/缓解 |
|---|---|---|
| 主线程布局抖动/长任务 | `getBoundingClientRect`/`getComputedStyle`、`PetLayer.refreshObstacles` 已有 200ms 查询；若 World 全量扫描 DOM | 批量读后批量写；只扫显式标记/关键元素/活动页；数量/深度上限；滚动时仅更新可见子集；非滚动 ≤8ms、滚动 ≤2ms/帧；rAF 合并；MutationObserver 批处理 + 稳定性过滤；大图/iframe 标 opaque |
| rAF/Canvas/粒子开销 | PetLayer 已有 60fps loop；Overlay 若叠全屏 Canvas/大量粒子 | Overlay 仅在 prank/显式特效开启时创建 Canvas/rAF；单画布 DPR 上限（如 2）；粒子池上限/自动衰减；页面隐藏/失焦暂停；不与 PetLayer 循环重复调度 |
| 事件总线/业务埋点噪声 | 187 buttons + 大量 API 调用；若每次 pointer/key/响应都发事件 | 事件节流/聚合（`user.activity` 1–2s 桶；几何独立节流）；事件体积上限；不记录每键/每输入；提供开关；`apiCall` hook 仅轻量模板化元数据（不 clone body/response） |
| 多标签/多身份重复调度 | 无 leader/BroadcastChannel 现状 | 阶段 17 leader 选举；仅 leader 运行行为 AI/几何/提醒/动作；非 leader 只转发用户输入；AI 全局预算/单标签缓存 |
| AI 成本/延迟失控 | `/api/ai/chat` 工具多轮+RAG+记忆抽取可产生多次模型调用；Living Pet 多 lane 若无预算会叠加 | Behavior 沿用 3–5min/60s/4s/退避/缓存；Chat 仅用户触发、流式可停止、并发上限；Advisor/Task 结构化短请求/超时/每日预算/token 上限；服务端/前端双限流（未来）；超限清晰降级 |
| 内存/监听器泄漏 | PetLayer 7 全局监听+定时器；组件若新增 Observer/定时器未清 | 统一 Runtime/Adapter dispose；所有订阅/Observer/timer/rAF/AbortController 成对清理；页面隐藏/卸载/登出测试；仅 DEV hook；构建验证无测试代码 |

### 16.2 安全与隐私风险

| 风险 | 说明/现状依据 | 缓解 |
|---|---|---|
| 任意 AI/事件读取敏感内容 | World Scanner 可能接触 input value/密码/聊天/文件正文/管理员邮箱；DOM 文本丰富 | 严格 allowlist/隐私标记 `data-living-pet-private`；不读 value/textarea/contenteditable/iframe/聊天/文件/正文；只返回类型/清洗短名/bbox；默认扫描禁敏感区；测试包含敏感 fixture 断言 |
| Prompt/Tool 注入 | 业务文本/文件/网页/邮件可能含恶意指令；现有 AI 工具存在工具执行能力 | Living Pet AI 不自动读业务正文；外部内容标记不可信；工具提议仅 schema 提议→Action Gateway 确认；L3/L4 绝不自动；服务端校验/最小权限；不把模型输出当系统指令/HTML |
| 越权/绕过确认/跨用户跨组织 | localStorage 全局、当前 401 跳转、现有审批内存/allow-session、`create_task` 无审批 | 身份作用域存储/清理；consent 服务端权威；**ADR-03：后端强制 Action Gateway 权限校验 + 服务端单次确认票据（绑定操作/参数摘要/用户/有效期/一次性标识）；L3 每次确认、L4 每次强确认，禁止长期授权跳过；不复用 allow-session；组织切换/登出取消；最小审计元数据** |
| 误操作/不可逆破坏 | L4 操作（删除/发布/发送/付款/权限）由 AI 或视觉恶作剧触达 | 用户逐次明确确认+后果展示；视觉恶作剧禁止交互/危险元素；自动恢复；取消/超时；工具 kill switch；服务端二次校验；默认关闭高风险功能 |
| 聊天/记忆/邮件隐私 | 现有 `/api/ai/chat` 写 ai_runs/会话/auto memories；mail_logs 存正文 | 独立 `/api/pet/chat`/长期记忆 source+consent；聊天不默认落库；记忆可查看/删除/清空；邮件独立 opt-in/退订/静默/不含正文；日志/事件脱敏；不把 API Key/Token 放前端 |
| AI 幻觉/误导建议 | Advisor/Chat/建议解释错误或被当指令 | 建议必须带证据/置信度/规则来源；不凭点击次数猜意图；不确定时明确不确定；结构化 schema 校验；用户可忽略；失败静默/本地模板 |
| 视觉恶作剧滥用/无障碍/误触 | Overlay 遮住真实 UI 造成 invisible click/可访问性困扰 | 默认关闭；仅普通页面非交互、非敏感、显式 `data-living-pet-copy` opt-in 元素；Overlay 始终 `pointer-events:none`、不拦截/不吞点击、不创建命中层；不处理 Modal/Drawer/Popover；自动超时/Esc/路由/隐藏恢复；永久排除输入框/密码/聊天/文件/收件箱/管理及敏感业务；单次频率/时长预算；MutationObserver 零 DOM 修改与合成点击透传测试 |
| 外部网络/供应链 | 现有 Mermaid CDN 加载；新增 provider/接口 | 不新增外部依赖/付费服务；Living Pet 不自动加载 CDN（或明确 opt-in）；所有后端接口走现有鉴权/网关；前端 dist 隔离 `.local`/测试页/Mock/`__petAI`；依赖变更需评审 |
| 邮件滥用/合规 | SMTP 已启用（global config），缺关怀偏好 | **ADR-05：独立 opt-in（不复用 `task_email`）+ 邮箱验证 + 退订链接 + 静默时段 + 频率上限 + 暂停 + 服务端授权校验**；服务端强制；不因情绪发信；投递记录与保留策略最小化；用户可随时撤销 |

---

## 17. 分阶段实施建议与审核状态

### 17.1 建议推进顺序（V2.1 固化后的最小风险路径）

1. **先完成阶段 6 真实接口（独立评审后）**：实现最小独立 `POST /api/pet/think`（严格 ADR-01/02：复用现有网关/无状态单次调用、不启用工具/RAG、不读/写记忆/聊天/`ai_runs`、不写业务审计/SQLite；允许无敏感运行指标与安全元数据；实现时必须从 HTTP 业务审计排除并测试无 `audit_logs` 新增）+ `HttpPetAIProvider`；同步将 `PetLayer` 内 Provider 选择改为注入工厂，**保留 `PetAIController` 公共接口/默认参数/本地规则概率/DEV 测试能力**；复跑 65/55/31 + 真实接口契约/无敏感写入/构建隔离测试。
2. **阶段 7（先建平台底座）**：引入中性 `frontend/src/platform/events/`（类型/隐私分级/节流/退订）；最小 `PetRuntime`（生命周期/开关/诊断/清理）+ `PetLayerAdapter`（只读快照/行为命令/交互事件/暂停恢复/dispose）；`Awareness` 接 `router.afterEach` + `DefaultLayout` KeepAlive 页面桥 + 单一全局活动监听 + `apiCall` 轻量 hook（无请求体/响应体）；独立感知开关默认关闭；不创建后续空模块。**V1 仅 PC 已登录桌面页，不接入 `/login`、`/s/`、`/m`。**
3. **阶段 8 只读几何 → 阶段 9 再物理**：阶段 8 只交付普通页面/显式标记的只读几何、坐标转换、永久排除区、性能预算与测试；不得把全部 DOM/敏感区域扫入；阶段 9 只把 World Engine 的只读几何、表面与路径**建议**经 Adapter 交给 PetLayer；PetLayer 始终拥有最终位置/物理/边界/用户优先权，保留 `worldMode='floor'` 回退；不得创建第二套调度器/状态机。
4. **阶段 10 情绪/性格 → 阶段 11 聊天 → 阶段 12 建议**：阶段 10 先建立单一 Personality/Emotion 状态源并把 `PetAIController` 内部情绪迁移过去（保留旧 API/默认行为）；阶段 11 必须使用独立 `POST /api/pet/chat` 设计评审/实施（**不得复用/修改 `/api/ai/chat`**），先只做用户显式发起聊天，不做默认主动模型搭话/默认落库/工具/RAG/长期记忆；阶段 12 使用独立 `/api/pet/advisor` 规划，规则建议可先在阶段 7 后本地原型，AI 接口需评审；不自动执行任何操作（如需执行等阶段 15）。
5. **阶段 14 本地提醒可较早并行，邮件须独立后端方案**：本地休息/离开提醒可在阶段 7 后与 8–13 并行；关怀邮件必须等**独立 opt-in（不复用 `task_email`）+ 邮箱验证 + 频率限制 + 静默时段 + 暂停 + 退订 + 服务端授权校验**的后端接口/任务与迁移评审批准后再实施；绝不因情绪触发邮件。
6. **阶段 13 视觉副本单独灰度（V1 严格限制）**：阶段 7–12 不创建 renderer；阶段 13 只做普通页面上的非交互、非敏感、显式 `data-living-pet-copy` opt-in 元素的视觉模拟；**Overlay 默认且 V1 始终 `pointer-events:none`，不拦截用户点击、不创建命中层**；不处理 Modal/Drawer/Popover；强制 MutationObserver 零真实 DOM 修改、合成点击透传、自动恢复（超时/Esc/路由/隐藏/关闭功能）测试；默认关闭。
7. **阶段 15 Action Gateway 必须后端强制**：先完成 Tool Registry/schema/风险分级/权限 scopes/后端 Action Gateway/服务端单次确认票据的设计评审与后端实现，再接入操作；**L3 每次确认、L4 每次强确认；票据绑定具体操作、参数摘要、用户、有效期、一次性标识并由后端原子校验**；不得以纯前端确认或复用 `aiApprovalHub`/`allow-session` 作为 L3/L4 最终方案；L2 自动默认关闭；不复用现有 AI 面板审批语义；任何阶段不得让 AI 直接调用业务写 API。
8. **阶段 16 独立授权长期记忆 / 阶段 17 跨页面与多任务**：阶段 16 独立 `pet_memories`（不复用现有 `memories`，不改现有 AI 自动记忆抽取），等 Chat/Personality/AI 接口稳定后按独立后端接口/consent/迁移评审实施，默认关闭，不默认保存聊天/文件/输入/业务正文，支持查看/删除/清空/关闭；阶段 17 在 9+11+15+16 等前置完成后最后实施跨页面/多任务/多标签协同，始终依赖后端确认票据与单 leader/取消/幂等。
9. **阶段 18 性能、安全与产品化**：各阶段持续埋点性能/资源/清理指标，阶段 18 统一性能基准/泄漏测试/安全隐私审查/降级开关/文档/生产清理（`.local` 第三方/审核预览、开发 Mock/测试页/dev hook 移除确认、版本化设置迁移），最终用户审核后发布；不借优化新增功能或改变默认关闭/安全边界。

### 17.2 V2.1 已固化决策与后续重新评审清单

**已固化（不需要再次决策；详见 §18）**：
- ADR-01：四类 AI 分车道，行为 `/api/pet/think`、聊天/建议/任务分别独立接口规划，不复用 `/api/ai/chat`。
- ADR-02：`/api/pet/think` 不写 `ai_runs`/业务审计/长期记忆/聊天记录；允许必要且无敏感内容的运行指标与安全元数据。
- ADR-03：Action Gateway 后端强制权限校验；L3 每次确认、L4 每次强确认；确认票据绑定具体操作、参数摘要、用户、有效期、一次性标识。
- ADR-04：长期记忆采用独立 `pet_memories`，不复用现有 `memories`；现有 AI 自动记忆抽取保持独立。
- ADR-05：关怀邮件独立 opt-in（不复用 `task_email`），需邮箱验证、频率限制、静默时段、暂停、退订、服务端授权校验。
- ADR-06：允许渐进增加 `data-living-pet-world-*` 和 `data-living-pet-copy` 标记；输入框、密码、聊天正文、文件内容、收件箱、管理及敏感业务区域永久排除。
- ADR-07：V1 视觉恶作剧仅非交互、非敏感、显式 opt-in 普通页面元素；Overlay 默认且 V1 始终 `pointer-events:none`，不拦截点击；暂不处理 Modal/Drawer/Popover。
- ADR-08：World Engine 仅提供只读几何、表面和路径建议；PetLayer 拥有最终位置、物理、边界和用户交互优先权。
- ADR-09：所有新增能力独立开关、默认关闭；L2 自动执行默认关闭；L3/L4 不得长期授权跳过逐次确认。
- ADR-10：保留第六阶段 `PetAIController` 公共接口、默认参数、本地概率与 DEV 测试能力；Living Pet V1 限定 PC 已登录桌面页面，不接入 `/login`、`/s/`、`/m`。

**后续需重新评审的仅是已固化决策之外的实现细节（不重新打开上述决策）**：
1. `/api/pet/think` 的精确指标字段/保留方式（不含敏感内容、不写业务审计/ai_runs）及 HTTP 审计排除实现细节（阶段 6 接口评审）。
2. `/api/pet/chat`、`/api/pet/advisor`、`/api/pet/task` 的具体请求/响应 schema、版本化、流式事件格式、限额/预算/存储同意规则（分别在阶段 11/12/15 前独立接口评审）。
3. 阶段 15 后端 Action Gateway 端点形态、服务端确认票据存储方式（独立表 `pet_action_confirmations`/现有服务端存储）、TTL/一次性标识格式、工具风险清单与 scopes、审计字段；SQLite 迁移单独批准；不得改变后端强制/L3/L4 逐次确认约束。
4. 阶段 16 `pet_memories` 表字段/索引/迁移、保留/过期/加密/导出策略、多设备同步冲突、查看/删除/清空/关闭 API；不得复用现有 `memories` 或改动 AI 自动抽取。
5. 阶段 14 关怀邮件提供商/模板/邮箱验证流程/退订 token/验证有效期/服务端任务与迁移表设计；不得复用 `task_email` 或弱化服务端授权校验。
6. `data-living-pet-world-*` / `data-living-pet-copy` 在具体业务组件上的渐进标记清单、精确隐私 selector 清单与 copy 描述符映射；永久排除类别不得减小（缩减需重新架构/隐私评审）。
7. 阶段 13 Overlay token 具体数值/视觉描述符保真度/动画预算；V1 保持仅普通页面非交互非敏感 opt-in，Overlay `pointer-events:none` 不拦截点击，不处理 Modal/Drawer/Popover。
8. 阶段 9 路径算法/攀爬高度阈值/表面稳定性参数/可见元素预算，以及 Adapter 与 PetLayer 内部避障数据源的兼容细节（不得改变 PetLayer 最终物理/边界/用户优先权）。
9. 多标签 leader/BroadcastChannel 与多设备同步设计、身份作用域偏好迁移细节（阶段 7/16/17），以及未来（非 V1）是否支持移动端/分享页的另行评审。
10. 阶段实施排期与灰度节奏（路线基线顺序不变；并行需满足 §13 前置与禁止提前开发约束）；各阶段完成后运行 65+55+31 回归与新增专项，未经审核不进入下一阶段/不部署。

---

## 18. 架构决策记录（ADR，V2.1 正式固化）

> 本节为 2026-12-16 用户确认的 Living Pet V2.1 正式决策记录；优先级高于本报告 V2.0 旧表述。此前冲突表述已按本节修正（对照见 §18.4）。所有代码/接口/表仍为规划，除非明确标记【现状】；本任务未修改任何业务代码/未创建目录模块/SQLite/Go。

### 18.1 ADR-01：AI 四车道与独立接口

- **正式决策**：AI 能力分为 Behavior AI、Conversation AI、Advisor AI、Task AI。行为接口使用 `/api/pet/think`；聊天、建议、任务分别使用独立接口规划（`/api/pet/chat`、`/api/pet/advisor`、`/api/pet/task`）；**不复用现有 `/api/ai/chat`**。
- **理由**：现有 `/api/ai/chat` 具有工具循环/审批、RAG、长期记忆注入与自动抽取、`ai_runs`/会话/审计写入等重副作用（1.3.2）；四类 AI 的上下文、隐私等级、输出 schema、预算、失败回退和权限需求不同；分开端点与 Provider lane 可防止上下文/预算污染、避免误执行工具、保护现有 AI 对话面板零回归。
- **对已有模块影响**：
  - `frontend/src/pet2d/ai/PetAIController`、`PetContext`、`PetIntent`、`PetLocalRules`、`PetAIProvider` 继续只服务 Behavior lane（保留现有接口/默认参数/本地概率/测试/DEV hook）；
  - `PetLayer.vue` 仅最小改动/未来 Adapter 接线，不重写；
  - `frontend/src/components/ai/AiChat.vue`、`useAIChat.ts`、`api/ai.ts` 与 Go `/api/ai/chat` 及现有工具/审批/会话/记忆保持原样、不被 Living Pet 复用或修改；
  - 未来新增独立 `frontend/src/api/petAI.ts`、Provider lane 适配与 Go `/api/pet/*` 端点，均属规划。
- **后续阶段约束**：阶段 6 仅实现 `/api/pet/think`；阶段 11 独立 `/api/pet/chat`；阶段 12 独立 `/api/pet/advisor`；阶段 15 独立 `/api/pet/task`（执行经后端 Action Gateway）；各接口独立 schema/预算/超时/降级；禁止合并为通用自由文本+工具端点；未实现前不得宣称接口存在或将 Mock 当真实服务。
- **需重新评审的事项**：各端点具体请求/响应 schema、版本化、流式事件格式、上下文允许字段与限额（阶段 11/12/15 前分别评审）；四车道划分本身不再重新打开，除非产品范围重大变更。

### 18.2 ADR-02：`/api/pet/think` 无业务记录写入与允许指标

- **正式决策**：`/api/pet/think` 不写入 `ai_runs`、业务审计（`audit_logs`）、长期记忆、聊天记录（含 `ai_sessions`/`memories`/`pet_memories`）；允许必要且**无敏感内容**的运行指标及安全元数据（如计数/耗时/token 计数/错误类别/限流码）。
- **理由**：行为 AI 是高频低频判断（3–5min/交互），不应污染 AI 运行/会话/审计/长期记忆，降低隐私面与数据库写入/存储成本，避免依赖现有 Agent/记忆/RAG 副作用；无敏感指标足够支持稳定性/成本监控，不泄露 context/模型输出/`reason`/用户内容。
- **对已有模块影响**：
  - 未来 Go handler 不复用 `handleAIChat` 写路径：不调用 `CreateAIRun`、`auditAIChat`、`memoryPreamble`、`asyncExtractMemories`、`aiTools`/tools、RAG、`ai_runs`/`ai_sessions`/`memories` 写入；
  - 现有 `internal/server/audit.go` 的 `auditHTTPMiddleware` 默认审计写请求，必须在阶段 6 实现时明确排除该端点（或专用非敏感指标通道）并测试 `audit_logs` 无新增；不得改动其他现有路由审计策略；
  - 现有 AI 对话与记忆/RAG/run 行为保持不变；
  - 前端 `PetAIController` 失败/退避/缓存逻辑不变，仍不持久化上下文原文。
- **后续阶段约束**：阶段 6 真实接口验收必须包含：无 `ai_runs`/`audit_logs`/`ai_sessions`/`memories`/`pet_memories`/RAG 写入；无 tools/RAG；错误/日志/指标不包含 context/response/`reason`/凭据；如指标暂存仅白名单计数/耗时/结果类别/token 计数；不改现有 `/api/ai/chat` 与其他模块。
- **需重新评审的事项**：允许指标的具体字段清单、存储位置/保留/聚合方式（阶段 6 接口评审）；若合规要求保留请求级审计，需单独合规评审并说明最小元数据，但不得写入行为内容/长期记忆/聊天记录。

### 18.3 ADR-03：Action Gateway 后端强制权限与逐次确认票据

- **正式决策**：Action Gateway 采用**后端强制权限校验**。L3 每次确认，L4 每次强确认；确认票据必须绑定**具体操作、参数摘要、用户、有效期和一次性使用标识**；L3/L4 不得通过长期授权/会话放行跳过逐次确认。
- **理由**：客户端确认易被绕过/伪造/误操作，删除/发布/发送/付款/权限变更不可逆且风险高；后端是唯一可信权限边界；单次票据/参数摘要/用户/有效期防重放/篡改/冒用；现有 `aiApprovalHub` 的 `allow-session`、`create_task` 无审批等历史策略不能满足 Living Pet L3/L4 安全要求。
- **对已有模块影响**：
  - 前端 `lib/confirm.ts`/`ConfirmHost`/`ModalShell` 仅作为确认 UI 展示与用户决定回传，不直接调用写 REST 作为 L3/L4 安全边界；`AiApprovalBar/ToolCallList` 的“本会话允许”样式/语义不用于 Living Pet；
  - 后端新增独立 Action Gateway 路由/校验/票据逻辑（阶段 15 受控 Go 改动；可能需 `pet_action_confirmations` 或等价服务端存储，迁移单独审批）；可内部复用现有业务处理函数/RBAC/feature/审计基础设施，但不复用旧审批放行；
  - 现有 `/api/ai/chat`、`aiTools`、`aiapproval.go`、`AiChat.vue` 保持原样不被修改；不修改 SQLite（本任务及未批准阶段）。
- **后续阶段约束**：阶段 15 前置必须完成后端 Action Gateway/票据端点/权限校验；前端只提议/展示/确认/取消/结果；L2 自动默认关闭且用户显式同意后仍由后端策略校验；禁止任何前端-only L3/L4 最终执行方案；票据校验字段至少 `ticketId/actionId/toolId/argsDigest/userId/orgId/riskLevel/expiresAt/usedAt`，参数/用户/组织/有效期/重放任一不匹配需拒绝；L4 强确认 UI 不提供长期记住；取消/超时/隐藏/登出/权限变更使未执行票据作废；审计最小元数据不含敏感正文；禁止让 AI 直接调用业务写 API。
- **需重新评审的事项**：后端端点具体路径/合并方式（request/confirm/execute）、票据存储（DB 表/服务端状态，TTL/清理/多实例一致）、参数 canonical 序列化/摘要算法、工具风险清单/scopes、审计字段与保留；任何变化不得削弱后端强制与 L3/L4 逐次确认。

### 18.4 ADR-04：独立 `pet_memories` 长期记忆

- **正式决策**：Living Pet 长期记忆采用独立 `pet_memories` 设计，**不直接复用现有 `memories` 表/接口**；现有 AI 自动记忆抽取保持独立，不与 Pet Memory 混用。
- **理由**：现有 `memories` 供 AI 对话/定时任务使用并自动抽取，无 consent/独立生命周期/授权隔离；混用会导致隐私边界不清、用户无法完全控制宠物记忆、AI 对话自动写入污染 Living Pet、删除/关闭/迁移风险。独立表/接口/命名空间保证同意、来源、敏感度、保留、查看/删除/清空/关闭与现有 AI 功能各自独立可回归。
- **对已有模块影响**：
  - `internal/db/memories.go`、`internal/server/aimemory.go`、`aimemory_extract.go`、AI 对话 `memoryPreamble`/工具 `remember/update_memory/recall/forget` **保持原样**，不被 Living Pet 读写；
  - 未来新增独立 `pet_memories` 迁移/数据访问/`/api/pet/memories`（规划；本次不改 SQLite）；前端 `living-pet/memory` 分短期（内存）与长期（独立 API）实现；
  - 情绪/关系/性格默认不写入长期记忆；长期记忆仅用户显式确认/授权事实与偏好。
- **后续阶段约束**：阶段 16 前必须完成后端独立表/API/consent/保留/删除策略评审与迁移批准；所有长期记忆默认关闭；不默认保存聊天/文件/输入/业务正文；用户可查看/删除单条/清空/关闭；按 user/org 隔离；无 consent 不检索/注入；跨设备同步在阶段 16 评审（本地缓存以服务端权威）；现有 AI 对话记忆自动抽取与 RAG 零改动。
- **需重新评审的事项**：`pet_memories` 字段/索引/敏感度分级/过期与保留、加密/导出需求、查看/删除/清空/关闭 API、跨设备冲突策略、迁移编号/回滚；不得重新选择复用现有 `memories`（除非重新走隐私架构评审）。

### 18.5 ADR-05：关怀邮件独立 opt-in 与服务端约束

- **正式决策**：关怀邮件采用**独立 opt-in（不复用 `task_email`）**；需要邮箱验证、频率限制、静默时段、暂停、退订和服务端授权校验。
- **理由**：任务邮件提醒（`task_email`）功能语义/授权已存在且面向任务到期/结果；将关怀邮件绑定会误导用户、绕过独立许可、难以满足退订/频控/静默/验证合规；服务端权威校验是防止前端/多设备绕过的唯一可靠边界；情绪不能作为外发邮件理由。
- **对已有模块影响**：
  - 现有 `internal/notify/email.go`、`task_email` 功能、任务提醒/通知逻辑保持原样不被复用/修改；仅未来复用它底层 SMTP/调度基础设施（独立 job/topic/template/consent）；
  - 未来新增独立关怀偏好/consent/验证/退订表或接口、独立服务端定时任务（阶段 14，需评审/迁移批准）；前端 `living-pet/care` 仅本地计时+展示/请求；
  - `mail_logs` 现有策略不改；关怀邮件最小化正文/不写工作/聊天内容；不改现有任务邮件记录。
- **后续阶段约束**：阶段 14 邮件部分必须等后端独立 opt-in、邮箱验证、频率上限、静默时段、暂停、退订、服务端授权校验设计与迁移评审通过；本地提醒可先做但默认关闭；未验证/未同意/已暂停/已退订/静默时段内服务端必须拒绝发送；不得仅前端校验；不得使用/影响 `task_email`；不得因情绪触发邮件；不得提前建表/后端任务。
- **需重新评审的事项**：邮件提供商/模板/发件身份、邮箱验证流程/token 有效期、退订链接/token/接口、静默时区/频率默认值、表结构/迁移、投递日志保留；任何实现不得弱化服务端校验/独立同意/退订要求。

### 18.6 ADR-06：UI 感知渐进标记与永久隐私排除

- **正式决策**：允许按阶段渐进增加 `data-living-pet-world-*` 和 `data-living-pet-copy` 标记。**输入框、密码、聊天正文、文件内容、收件箱、管理及敏感业务区域永久排除**。
- **理由**：现有 UI 可访问语义/稳定 ID 覆盖不足（1.2.4），完全靠启发式无法可靠命名/定位元素；小而只读的显式标记不改变业务外观/行为，允许渐进接入并保持业务组件与桌宠解耦；永久排除清单保护用户隐私与安全，防止 `opt-in` 标记被误用绕过隐私。
- **对已有模块影响**：
  - 阶段 8 起可在关键业务组件渐进加 `data-living-pet-world-*`（world id/role/surface/ignore/private）；阶段 13 起可加 `data-living-pet-copy`（仅普通页面非交互非敏感元素）；本任务/阶段 7 前不修改任何业务组件；
  - `living-pet/world` 扫描器与 `living-pet/renderer` 必须硬编码永久排除区，且 `data-living-pet-private`/`ignore` 不能覆盖永久排除；测试以敏感 fixture/选择器断言零读取/零复制；
  - 无标记元素只能安全降级（opaque/decor/仅 bbox），不强行命名；不修改现有业务页面逻辑。
- **后续阶段约束**：标记统一命名/role 枚举在阶段 8 前评审；copy 标记仅阶段 13 评审后添加；永久排除输入框/textarea/select/contenteditable 输入值/选项、密码、聊天正文（AiChat/AiMessage/.ai-md/.ai-list 等）、文件内容/预览（FileViewer/iframe/markdown/code/text 等）、收件箱/邮件/审计正文、管理页面/用户/权限/邮箱/组织信息、分享密码、Pipeline 图形内部及敏感业务区；扫描器/渲染器/测试必须强制执行；缩减永久排除需重新走架构/隐私评审。
- **需重新评审的事项**：具体属性变体/命名、渐进标记组件清单、隐私 selector 精确清单与新增业务模块的排除项、copy 描述符映射；永久排除原则不重新打开。

### 18.7 ADR-07：V1 视觉恶作剧范围与 Overlay 点击透传

- **正式决策**：第一版视觉恶作剧仅允许**非交互、非敏感且显式 opt-in 的普通页面元素**。**Overlay 默认 pointer-events:none，不拦截用户点击**。暂不处理 Modal、Drawer、Popover。
- **理由**：视觉模拟必须不改真实 DOM/业务数据；若允许交互元素或 Overlay 拦截点击，会导致不可见点击陷阱、误触危险操作、无障碍/信任风险及与真实业务交互冲突；限制为普通页面非交互元素并在 V1 始终点击透传，可确保用户操作不被阻断且原 DOM 真实状态不变；Modal/Drawer/Popover 层级/焦点管理复杂，初版排除以降低风险。
- **对已有模块影响**：
  - 阶段 13 前不创建 renderer/Overlay root/Canvas/copy 标记；`living-pet/renderer` 仅消费 `data-living-pet-copy` 描述符，不 clone/截图/写真实 DOM；
  - `PetLayer.vue`/`Pet2D.vue`/现有业务 UI 不改；Overlay 不拦截 pointer 事件、不创建命中层；不修改或替换全局交互层；
  - 恢复机制使用超时/Escape（Runtime 全局监听，不吞点击）/路由/可见性/关闭功能/unmount；不采用点击恢复/点击命中。
- **后续阶段约束**：阶段 13 仅 base 普通页面元素，不处理 Modal/Drawer/Popover/menu/toast/fixed 浮层；禁止交互元素（按钮/链接/菜单/tab/表单/switch/可编辑等）、禁止 Overlay `pointer-events` 非 none（V1 始终 none）、禁止点击拦截/命中层、禁止真实 DOM 修改/截图/cloneNode/复制永久排除区、禁止自动业务动作；仅显式 `data-living-pet-copy` opt-in 普通元素；默认关闭+动画预算/自动恢复/同步清理；测试断言真实 DOM 零变更、合成点击透传/不拦截、排除区零读取/复制、无 Canvas/rAF 泄漏。
- **需重新评审的事项**：Overlay token 数值/视觉描述符保真度/动画时长/频率；若未来想扩展到交互元素/Modal/Drawer/Popover/点击拦截，必须作为新决策重新评审安全/UX/无障碍与隐私，不能默认为 V1 能力。

### 18.8 ADR-08：World Engine 只读建议与 PetLayer 最终权威

- **正式决策**：World Engine 只提供只读几何、表面和路径建议；**PetLayer 仍然拥有最终位置、物理、边界和用户交互优先权**。
- **理由**：现有 `PetLayer` 承担全部位置/物理/拖拽/抛掷/重力/边界/优先级/生命周期，并已有 65 项回归保障；直接让 World Engine 控制物理会引入第二套状态/调度冲突、用户交互被覆盖、物理回归与不可控坐标风险；只读建议+Adapter 受控命令可在保留 PetLayer 可靠性的前提下逐步引入世界行为。
- **对已有模块影响**：
  - `PetLayer.vue` 继续唯一位置/物理/交互/语义状态控制者，保留 `loop()`/`bounds()/safeTarget()/nudgeOutOfObstacles()` 最终逻辑与用户优先权；未来仅通过 `PetHostAdapter` 接收受控行为/世界移动建议；
  - `Pet2D.vue`/角色素材完全不改；
  - World Engine 只读 DOM 几何并产出 `WorldGeometry/SurfaceGraph/PathPlan`，不直接改 `pos`/DOM/Canvas/PetLayer 内部状态；
  - 现有避障 `.ai-panel/#fab-dock` 先只读兼容，是否采纳建议 surface 不改变最终权威/回退。
- **后续阶段约束**：阶段 8 严格只读；阶段 9 经 Adapter 提交建议目标/路径、由 PetLayer 校验并执行；不得创建第二套动作调度器/状态机；不得让 AI/World Engine 直接写位置或绕过用户优先级（拖动/抛掷/一次性/菜单/隐藏/关闭漫游/睡眠）；路径/表面失败/无路径/reducedMotion 必须回退原地面漫游（`worldMode='floor'`）；阶段 17 跨页任务同样服从。
- **需重新评审的事项**：SurfaceGraph/PathPlanner 算法、攀爬高度/跳跃阈值、路径节点/耗时预算、动态元素/页面切换细节、Adapter 与现有 obstacle 数据源兼容；不得改变 PetLayer 最终权威/用户优先权（除非重新架构评审）。

### 18.9 ADR-09：所有新增能力独立开关默认关闭与严格授权

- **正式决策**：所有新增能力独立开关、默认关闭。L2 自动执行默认关闭；L3/L4 不得通过长期授权跳过逐次确认。
- **理由**：新能力涉及隐私感知、额外模型成本、主动交互/邮件/视觉覆盖和业务操作风险；独立开关/默认关闭提供最小权限、可回退、用户可控与成本可控；L2 自动即使低风险也应默认关闭；L3/L4 的风险不能通过历史/长期授权降低安全门槛。
- **对已有模块影响**：
  - `wb-pet-settings` 中 `aiEnabled` 保持 Bechavior AI 专用且默认 false（不扩成总开关）；未来新增独立开关/consent（感知、世界几何、聊天、建议、恶作剧、关怀邮件、Action 各等级/自动 L2、长期记忆、Task AI 等）均默认关闭；身份作用域迁移后保存；
  - 服务端对邮件/长期记忆/后端 Action 票据/consent 权威校验；不能只依赖前端开关；
  - 现有 `PetLayer` 默认关闭桌宠/未开启 AI 时行为保持不变；现有 tests/默认参数不变；L3/L4 不复用 `aiApprovalHub allow-session`/长期授权。
- **后续阶段约束**：每个阶段实现必须默认关闭且可独立禁用，不因阶段升级自动打开；所有新能力的开关/consent 在 UI 明确说明数据范围；L2 自动执行仅在用户显式开启对应白名单策略后生效且仍由后端校验；L3/L4 每次确认/强确认，禁止任何长期授权/会话记忆/自动跳过；无授权时所有相关请求、几何采集、Overlay、邮件、工具提议均不启动。
- **需重新评审的事项**：各能力开关/consent 文案与存储 schema、默认值变更只能经产品/隐私/安全显式评审（不得自动迁移开启）；L2 可自动执行的具体白名单/限额；consent 撤销/账号/组织切换清理 UX；多设备同步。

### 18.10 ADR-10：第六阶段兼容与 V1 范围

- **正式决策**：保留第六阶段现有 `PetAIController` 公共接口、默认参数、本地概率和 DEV 测试能力。**Living Pet V1 限定 PC 已登录桌面页面，不接入 `/login`、`/s/`、`/m`**。
- **理由**：第六阶段已通过 Mock 55/31 与 65 项回归，保留公共契约/默认值/本地规则/测试能力可防止兼容性回归并支持渐进 Adapter；V1 限定 PC 已登录桌面页面与现有现状 `hostVisible` 一致，移动端/分享/登录页面布局、权限、生命周期和隐私模型不同，提早接入会扩大范围和风险。
- **对已有模块影响**：
  - `PetAIController`/`PetContext`/`PetIntent`/`PetIntentExecutor`/`PetLocalRules`/`PetPersonality`/`PetAIProvider` 等现有公共导出、默认配置（3–5min/60s/3s/4s/2min/5min/退避数组）、本地概率 62/16/11/11、DEV `window.__petAI`（生产已 tree-shake）保留；后续 lane/Adapter 只包装/扩展，不破坏或复制行为控制器；
  - `PetLayer.hostVisible` 仍排除 `/login`、`/s/`、`/m`；Runtime/Awareness/World/Overlay/Care 在 V1 遵循相同范围，移动端/分享/登录不启动后台请求/几何扫描/Overlay；
  - 现有 65 项、55 纯逻辑、31 UI 回归作为每阶段基线；现有 `/api/ai/chat`/`AiChat` 等不被 Living Pet 修改。
- **后续阶段约束**：各阶段不得重写 `PetLayer/Pet2D`、不得改变现有默认概率/参数/公共接口；如需内部迁移（如阶段10情绪状态迁移到 Personality）必须保留薄兼容层/旧测试 API 并通过全部回归；V1 不得在 `/m`、`/s/`、`/login` 上初始化或运行 Runtime 感知/世界/AI/Overlay/Care；未来支持移动端/分享只读页需单独产品/架构/隐私评审并更新 §18；生产继续验证 dist 无 `__petAI`/测试页/`.local`/Mock 真实替代。
- **需重新评审的事项**：未来是否/何时支持移动端/分享页及安全布局；内部模块最终拆分迁移方案（需保持公共兼容/回归）；`PetAIController` 默认参数调整须明确版本与对比验证（不得静默修改）；DEV 测试能力在测试基建中的演进需保持生产隔离。

### 18.11 决策对后续开发阶段的约束速查

| 阶段 | 必须遵守的 ADR 约束 |
|---|---|
| 6 | ADR-01/02：`/api/pet/think` 独立、无 ai_runs/业务审计/长期记忆/聊天/工具/RAG；可无敏感指标；ADR-10 保留现有接口/默认值/概率/DEV hook |
| 7 | ADR-09 默认关闭；ADR-10 V1 PC 仅登录页；ADR-06 事件/扫描不含敏感内容；不提前做后续阶段 |
| 8 | ADR-06 渐进 `data-living-pet-world-*` + 永久排除；ADR-07 不做 copy/renderer/Modal 等；ADR-08 只读不改 PetLayer 物理 |
| 9 | ADR-08 World 仅建议/PetLayer 最终位置物理边界用户优先；ADR-10 不改 Pet2D/素材 |
| 10 | ADR-09 独立默认关；ADR-10 保留 PetAIController 公共接口/默认行为；不足以情绪触碰邮件/长期记忆 |
| 11 | ADR-01 独立 `/api/pet/chat`、不复用 `/api/ai/chat`；ADR-09 默认关；不默认落库/工具/RAG/记忆 |
| 12 | ADR-01 独立 `/api/pet/advisor`；ADR-09 默认关；不自动执行（L2+ 等 15）；证据可解释 |
| 13 | ADR-06 copy 标记仅普通非交互非敏感 opt-in；ADR-07 Overlay `pointer-events:none` 不拦截点击、不处理 Modal/Drawer/Popover、不改 DOM |
| 14 | ADR-05 独立 opt-in 不复用 task_email + 邮箱验证/限频/静默/暂停/退订/服务端校验；ADR-09 默认关；不因情绪发信 |
| 15 | ADR-01 独立 `/api/pet/task`；ADR-03 后端强制权限校验+服务端单次确认票据；L3 每次确认/L4 每次强确认；L2 自动默认关；不复用 allow-session |
| 16 | ADR-04 独立 `pet_memories` 不复用现有 `memories`；ADR-09 默认关/显式授权/可查删清关；不改现有 AI 自动记忆抽取 |
| 17 | ADR-03 后端确认票据/权限；ADR-08 物理边界；ADR-09 默认关；ADR-10 V1 范围；不提前跨页执行 |
| 18 | 全部 ADR 安全/隐私/默认关闭/范围约束；性能优化不改架构/默认/安全边界；发布前清理与隔离检查 |

### 18.12 与 V2.0 报告的冲突修正对照（本次修改摘要）

| V2.0 旧表述/待决策 | V2.1 修正（已应用于本报告） |
|---|---|
| §8.2 Chat/Advisor/Task 接口“或统一 `/api/pet/ai`（待决策）”、§8.5“建议/待决策” | 固定四车道独立接口 `/api/pet/think`、`/api/pet/chat`、`/api/pet/advisor`、`/api/pet/task`；不复用 `/api/ai/chat`（§8.2/8.5、ADR-01） |
| §8.4 `/api/pet/think` “是否记录最小元数据（不记正文/context），或经批准在审计白名单排除（待决策）” | 固定不写 `ai_runs`/业务审计/长期记忆/聊天记录；允许无敏感运行指标与安全元数据；必须排除业务审计并测试（§8.4、ADR-02） |
| §10.2 “若对可交互元素…命中层 `pointer-events:auto` 拦截点击/点击恢复” | 删除交互/命中层/点击拦截/点击恢复；V1 仅普通页面非交互非敏感显式 `data-living-pet-copy`；Overlay 始终 `pointer-events:none`；不处理 Modal/Drawer/Popover；恢复改为超时/Esc/路由/可见性/关闭/unmount（§10、ADR-07） |
| §11.3 “前端阶段方案/强化方案（待决策）” | 固定后端强制权限 + 后端单次确认票据；L3 每次确认、L4 每次强确认；票据绑定操作/参数摘要/用户/有效期/一次性标识；删除前端-only 安全方案（§11、ADR-03） |
| §12.2/12.3 “推荐独立 `pet_memories` 或复用 `memories` 扩展”；动作确认表“可选” | 固定独立 `pet_memories`（不复用现有 `memories`，AI 自动抽取独立不变）；`pet_action_confirmations`/等价服务端票据存储为必须设计；关怀邮件独立 opt-in 不复用 `task_email`（§12、ADR-03/04/05） |
| §9.4 隐私清单“评审后固化/是否批准标记” | 固定允许渐进 `data-living-pet-world-*`/`data-living-pet-copy`；输入框/密码/聊天正文/文件内容/收件箱/管理/敏感业务永久排除（§9.4、ADR-06） |
| §17.2 “需要用户与 ChatGPT 决策的问题” 13 条包含已决项/移动端/接口/审计/前端执行等 | 已固化为 §18 ADR-01..10；§17.2 仅保留已固化决策之外的重新评审细节清单；移动端 V1 固定排除；保留现有第六阶段接口/默认参数/概率/DEV 能力（§17.2、ADR-10） |
| §13 阶段依赖/并行/前置未显式禁止项、§14 #12 Open question 等 | §13.0 新增“前置条件/可并行/禁止提前开发”全阶段表；§14 #12 移除 Open question 并固定 V1 范围；§14 #1/#7/#8/#16 按 ADR 修正（§13/§14） |

### 18.13 不因本次决策改变的现状/约束

- 本次**仅修改本架构报告**；没有修改任何业务代码、没有创建目录/模块（`frontend/src/living-pet/`、`frontend/src/platform/events/` 等仍为规划未创建）、没有修改 Go/SQLite、没有接入真实 AI、没有实施阶段 7/没有重写 `PetLayer.vue`/`Pet2D.vue`、没有提交 Git/推送/部署。
- 现有 65 项桌面回归、第六阶段 55 纯逻辑/31 UI Mock 测试、`calico-cat` 11 动作素材、`PetAIController` 默认配置/白名单/本地概率/DEV `window.__petAI`（生产剥离）均保持为【现状】基线；报告 §1–§7 的现状代码依据仍有效。
- 后续任何阶段实现前需分别提交其接口/schema/迁移/UI 标记/密钥/测试评审；未获批准不得将规划写成现有能力或提前开发。


---

### 附录 A：本次检查过的主要代码路径（【现状】依据索引）

- 桌宠核心：`frontend/src/components/pet/PetLayer.vue`、`frontend/src/pet2d/components/Pet2D.vue`、`frontend/src/pet2d/core/{AnimationPlayer,SpriteLoader,SpriteRenderer,appConfig,types}.ts`、`frontend/src/pet2d/behavior/PetBehaviorController.ts`、`frontend/src/pet2d/interaction/PetInteractionController.ts`、`frontend/src/pet2d/config/manifest.json`、`frontend/src/pet2d/assets/calico-cat/*`、`frontend/src/pet2d/lab/*`。
- 第六阶段 AI：`frontend/src/pet2d/ai/{PetAIController,PetContext,PetIntent,PetIntentExecutor,PetPersonality,PetLocalRules,PetAIProvider,MockPetAIProvider}.ts`、`frontend/src/pet2d/docs/STAGE6_MOCK_REPORT.md`、`docs/12-pet-design.md`。
- 前端平台：`frontend/package.json`、`frontend/src/main.ts`、`App.vue`、`router/index.ts`、`layouts/DefaultLayout.vue`、`stores/{auth,identityReset,indexStore,todoStore,adminStore}.ts`、`lib/{common,confirm,modalEsc,promptModal,sse,petSound}.ts`、`composables/{usePetUi,useToast,useInboxCenter,useAIChat,todoSync,useSidebarResize}.ts`、`api/*.ts`、`components/{shell,ui,ai,modal,sidebar,editor,pipeline,todo,inbox}/*`、`styles/tokens/scales.css`、`styles/desktop.css`、`styles/style.css`、`styles/todo.css`、`frontend/scripts/check-ui-tokens.mjs`、`.gitignore`。
- Go 后端：`internal/server/{routes,server,auth,response,codes,audit,middleware,ai,aichat,aiapproval,aitools,aitools_mcp,aimemory,aimemory_extract,aijob_agent,aiactivity,aistate,...}.go`、`internal/db/{db,migrate,ai_runs,ai_sessions,memories,mail_logs,inbox_audit,tasks,rate_limits,...}.go`、`internal/config/config.go`、`config.yaml`、`internal/db/*.go`、`internal/db/migrations/*.up.sql`、`internal/schedule/{bus,scheduler,jobs,audit_retention}.go`、`internal/notify/{email,email_helper,email_template}.go`、`go.mod`。
- 文档：`docs/03-design.md`、`docs/12-pet-design.md`、`frontend/src/pet2d/docs/*`；未修改它们。
