# Living Pet 阶段 8.1 设计报告：UI World Geometry Awareness 架构调查与设计

> 日期：2026-12-16  
> 状态：**仅代码调查、架构分析与设计建议，未实施任何代码**；本阶段仅新增本报告。未新增 `UIWorldObserver` 或任何业务模块，未修改 `PetLayer.vue` / `Pet2D.vue`、Runtime、EventBus、RouteObserver、Adapter、`PetBehaviorCoordinator`、页面组件、DOM 标记、FeatureFlag、Go/SQLite/AI API、依赖或素材；未实际创建 Observer 或采集几何数据；未执行 Git commit、push、部署。  
> 依据基线：
> - `docs/LIVING_PET_ARCHITECTURE_V2.md`（V2.1 架构决策，尤其 §2、§6.4、§9、§13 阶段 8/9、§18 ADR-06/07/08/09/10）
> - 阶段 6（AI 自主思考）、阶段 7.1（Runtime/EventBus/RouteObserver/Adapter）、阶段 7.2（ActivityObserver/BusinessBridge/FeatureFlags）、阶段 7.3（PetBehaviorPolicy/Coordinator）实现与报告
> - 本次实际调查的 Vue 路由/布局/页面/样式/组件与 Runtime/AI/环境代码
>
> **标注约定**：
> - **【代码事实】**：仅描述当前工作区代码/已固化架构文档可验证的事实，不等于已经实现新能力。
> - **【设计建议】**：阶段 8.1 提出的新架构/模型/规则/接口草案，尚未批准、尚未实现。
> - **【未验证假设】**：设计推导但尚未通过实现/测试/浏览器实测验证的假设，必须在后续实施阶段验证。
> - **【冲突/待确认】**：与现有文档草案或任务要求存在差异，需要审核确认的问题。
>
> **重要前提**：V2.1 架构 §9 中 `WorldGeometry`、`ElementScanner`、`WorldElement`、`data-living-pet-world-*` 等均为【规划】而**非现有代码**；当前仓库没有任何 `data-living-pet-*` 标记、没有 `living-pet/world/` 模块、没有 UI 世界几何服务。本报告严格遵守任务书“本阶段不实现真实几何采集、不改任何业务代码”。

---

## 1. 页面结构调查【代码事实】

### 1.1 路由与全局布局

| 路由/布局 | 代码事实与位置 | 对几何感知的意义 |
|---|---|---|
| `/login` | `frontend/src/router/index.ts:20-25` 独立页面 `LoginView`，`meta.public`，不经过 `DefaultLayout` | 永久排除；ADR-10 与 `isEligibleLivingPetRoute` 均排除；表单/密码区域不可采集 |
| `/m` 移动端 | `router/index.ts:26-42` 使用 `MobileLayout.vue`，子路由 `MHome/MFiles/MFileView/MAI/MTodo/MInbox/MProfile/MShareView`；`MobileLayout.vue:27-70` 使用 `visualViewport` 固定布局与 rAF 同步；`:131-150` `.m-app` 为 `position:fixed` 视觉视口壳 | V1 不接入；移动端布局/可见性/安全模型不同，永久排除整个 `/m/*` |
| `/` 应用界面 | `router/index.ts:43-134` `DefaultLayout.vue` 作为父路由；`DefaultLayout.vue:168-170` 根为 `.d-shell > .d-body` | PC 已登录桌面页统一外壳；几何感知仅在此类已登录 PC 页面考虑 |
| `/` 首页 | `router/index.ts:48-53` `HomeView`，`meta.hideSidebar: true`；`HomeView.vue:268-408` 根 `.home`；`:412-421` `.home { height:100%; overflow:hidden; display:flex; flex-direction:column }`；`:489-492` `.home-content` flex 列 | 页面根非统一包裹；首页含 AI 入口、最近文件/任务敏感信息，不能整页扫描或默认采集 |
| `/file` 文件页 | `router/index.ts:54-58` 命名视图 `default: IndexView` + `sidebar: FileSidebar`；`IndexView.vue:52-82` **多根模板**（可选 `share-hero/share-banner` + `TabBar` + `EditorArea`） | 没有单一页面根 DOM；文件页含文件树/路径/文件正文/预览，必须敏感排除；仅布局壳可被视为安全边界候选 |
| `/todo` | `router/index.ts:64-71` `TodoView` + `TodoSidebar`；`TodoView.vue:825-828` 根 `#todo-app > .main-panel`；`todo.css:7-27`；`desktop.css:1141-1154` `.tab-content` 内部滚动；`:1550-1561` `.col-body { overflow-y:auto }`；`todo.css:140` `.calendar-scroll-wrapper` 滚动；`TodoView.vue:723` 使用 `ResizeObserver` 测日历 | 页面自身的滚动容器不止一个；Todo 卡片含任务/备注/分配人/附件等业务信息，不能默认采集任务卡 |
| `/inbox` | `router/index.ts:74-80` `InboxView` + `InboxSidebar`；`InboxView.vue:68-89` `.rec-page/.rec-tabs/.rec-body`；`InboxPane.vue:142-234` 列表/详情，`:193` 使用 `DrawerShell` 看正文 | 收件箱/审计/邮件三页签与正文属永久排除敏感区域 |
| `/jobs` | `router/index.ts:82-88` `AiJobsView` + `AiJobsSidebar`；`AiJobsView.vue:828-870` `.aijobs-page`；`:1048-1064` 任务详情 `.jw-page`；`:1008-1010` 任务 prompt 文本 | 定时任务 prompt/编排/运行配置属敏感业务；整页禁用采集候选 |
| `/runs`、`/runs/:id` | `router/index.ts:90-109` 分别是 `PipelineRunsView`、`RunView` + 共用 `AiJobsSidebar`；`PipelineRunsView.vue:268-269` `.runs-page`，`:334` `.rw-panel-body` 滚动，`:433`；`RunView.vue:54-67` `.run-page/.run-scroll` 包裹 `PipelineRunView`；`PipelineRunView.vue:453-479` `.run-view/.pipe-main/.pipe-inspector`、`:579` `.pipe-console` | Pipeline 内部敏感数据/日志/输出/回放证据；整页禁用采集候选 |
| `/admin` | `router/index.ts:116-122` `AdminView`，`meta.requiresAdmin`；`AdminView.vue:367-368` `.admin-board`；`:492-507` 账号/权限信息；`desktop.css:2629-2635` `.admin-board` 高度 100%、内部 `.board` overflow-y auto | 用户/权限/组织/邮箱/账号管理永久排除；整页禁用采集候选 |
| `/shares`、`/audit` | `router/index.ts:60-63`、`:111-114` 重定向到 `/file?tab=shares`、`/inbox?tab=logs` | 实际落在文件/收件箱页面，由对应页面策略覆盖 |
| `/s/:token`、`/s/:token/:path(.*)*` | `router/index.ts:123-132` 也挂在 `DefaultLayout` 下（`IndexView` + `ExplorerSidebar`，`meta.public`）；`DefaultLayout.vue:37-45` 依据 `dsMode==='share'` 改侧栏标题 | 虽然共用 IndexView/DefaultLayout，但 `PetLayer.hostVisible` 与 `isEligibleLivingPetRoute` 明确排除 `/s/`；分享页不可采集 |
| `/__unmatched__` | `RouteObserver.sanitizeRouteDescriptor` 对无匹配路由返回占位模板（`RouteObserver.ts:31-59`）；`routeEligibility.ts:9-15` 排除 | 未匹配/异常路由默认排除 |
| 设备分流与登录守卫 | `router/index.ts:143-171` 移动端断点 900px 与 PC↔移动路径映射；`:175-200` 未登录跳 `/login`，`requiresAdmin` 无权限跳 `/` | 路由模板是安全边界来源；禁止读取 query/params 实际值/完整 URL |

**布局外壳与全局挂载【代码事实】**：

- `App.vue:70-80`：根模板顺序为 `<Toast/>`、`<RouterView/>`、全局弹窗、`<NotificationCenter/>`、`<PetLayer/>`。`PetLayer` 在 App 根且固定定位，不在 `DefaultLayout` 页面容器内。
- `App.vue:19-29`：`ensurePetRuntimeHost(router)` 后等 `router.isReady()` 再 `runtime.start()`；`App.vue:61-67` 卸载时销毁 Host。
- `DefaultLayout.vue:168-170`：`.d-shell` 内 `.d-body` 包含左侧 `activity-bar`（`:172-222`）、移动端抽屉遮罩（`:224-229`）、`.sidebar`（`:231-251`）、resizer（`:252-257`）、悬浮折叠按钮（`:260-271`）、`#fab-dock`（`:273-276`）和 `.main`（`:278-289`）。
- `DefaultLayout.vue:278-289`：`.main` 内 `<RouterView v-slot="{ Component, route: pageRoute }">` → `<KeepAlive>` → `<KeepAlivePageBoundary :key="getPageComponentCacheKey(Component)" :component="Component" :route="pageRoute"/>`。
- 样式事实：
  - `style.css:14-30`：`body { height:100vh; display:flex }`，`#app { display:flex; flex:1; min-width:0; position:relative }`。
  - `style.css:82-99`：`.sidebar { display:flex; flex-direction:column; overflow:hidden; transition:width }`。
  - `style.css:161-171`：`.main { flex:1; display:flex; flex-direction:column; overflow-y:auto; overflow-x:hidden; min-width:0; min-height:0; position:relative }`。
  - `desktop.css:10-27`：`.d-shell { flex:1; min-width:0; min-height:0; display:flex; flex-direction:column }`，`.d-body { flex:1; min-height:0; display:flex; position:relative }`。
  - `desktop.css` 内对应页面大量使用 `height:100%` + 内部 `overflow-y:auto`（如 `aijobs-page` `:2361`、`.aj-list-card` `:2370`、`.rp-body` `:2460`、`.aijobs-page .aijobs-scroll` `:2505-2520`、`.admin-board` `:2629-2635`），说明**页面滚动不一定发生在 `.main`**，不少页面在 `.main` 内部有独立滚动容器。
  - `DefaultLayout.vue:419-433`：`.fab-dock` 为固定定位悬浮层（z-index `--z-fab-dock`，由 `scales.css:62-71` 定义），AI 助手经 `Teleport to="#fab-dock"` 挂载（`DefaultLayout.vue:101-103, 350`；`AiChat.vue:285-299`）。
- `App.vue:31-58` DEV 探针暴露 Runtime/Activity/Business/Behavior 诊断，生产构建剥离（阶段 7 已验收）；阶段 8.1 不扩展。

### 1.2 页面容器、滚动结构与组件组织汇总

| 页面/区域 | 页面根/主容器 | 实际滚动/结构特征 | 几何采集初步判断【设计建议】 |
|---|---|---|---|
| 全局外壳 | `.d-shell/.d-body/.main`；`DefaultLayout.vue:168-170, 278-289` | `.main` `overflow-y:auto`；侧栏固定宽度可拖拽；固定 `.fab-dock` | `.main` 是唯一全局内容布局边界候选（固定布局壳，非内容派生）；不把它当任意内容采集入口 |
| 首页 `/` | `.home > .home-top + .home-content`（`HomeView.vue:269-288`）；`.home-content` 有 `.hero`、`.feature-grid`（`:314-328`）、`.home-bottom` 两个 `.card.panel`（`:335-380`） | `.home` `height:100%; overflow:hidden`（`:412-421`）；`HomeView` 首页有最近文件/进行中任务/个人资料弹窗（`:384-405`）；`.feature-grid` 卡片为入口跳转 | 整页默认排除；仅未来明确审核的非敏感普通容器可标记；最近文件/任务面板含业务数据，不采集 |
| 文件页 `/file` | `IndexView.vue:52-82` 多根：分享 hero/banner（可选）+ `TabBar` + `EditorArea` | `.editor-area { flex:1; min-height:0; overflow:auto }`（`style.css:282-287`）；`TabBar.vue:123-146` `.tab-bar-row/.tab-bar`，tab 有 `:data-path`（`:131`，文件路径敏感）；`FileViewer.vue:215, 260-286` 含媒体/HTML `iframe srcdoc sandbox="allow-scripts allow-popups"` / Markdown / `CodePreview`；`.file-viewer { width:100%; height:100%; overflow:auto }`（`:291`）；`.md-panel-body { overflow:auto }`（`:307`）；`EditorArea.vue:159-190` | 布局壳可考虑 layout-only；文件树（`.sidebar`/ExplorerSidebar/FileSidebar）、TabBar 路径、文件预览/编辑器/iframe/代码/文本/媒体全部永久排除，不采集内部或名称 |
| Todo `/todo` | `#todo-app > .main-panel`（`TodoView.vue:825-828`）；含 `PageTopbar`、`.td-summary`、`.tab-content`（看板/四象限/日历/列表） | `desktop.css:1141-1154` `#todo-app` 高度 100%，`.tab-content overflow:hidden`，内部各列表自身滚动（`.col-body { overflow-y:auto }` `:1550-1561`）；`.calendar-scroll-wrapper` `overflow:hidden auto`（`todo.css:140`）；`TodoView.vue:723` `new ResizeObserver` 测日历；列表/卡片含任务正文、备注、附件、分配人（如 `:1079-1091`） | 整页默认 layout-only；任务卡/备注/分配人/附件等业务数据永久不标记；能否标记纯布局非任务面板需后续单独评审 |
| 收件箱 `/inbox` | `.rec-page`（`InboxView.vue:68-69, 95`），`.rec-body` flex（`:108`）；`InboxPane.vue:142-234` | `DataTable` 渲染列表（`:156-166`），`DrawerShell` 打开消息正文（`:193-234`），`.inb-body` `v-html` 渲染正文（`:223`） | 整页禁用采集；列表行/正文/审计/邮件/详情抽屉均永久排除 |
| AI Jobs `/jobs`、运行 `/runs`/`/runs/:id` | `.aijobs-page`（`AiJobsView.vue:829`）；工作台相关样式 `.aijobs-scroll`（`desktop.css:2505-2520`；`AiJobsView.vue:1365-1366`）；`.runs-page > .rw-work + .rw-panel`（`PipelineRunsView.vue:269, 304, 323, 334`）；`RunView.vue:55-63` `.run-page/.run-scroll` → `PipelineRunView.vue:453-479, 579` `.run-view/.pipe-board/.pipe-inspector/.pipe-console` | 多内部滚动：`.aj-list-card`/`.aijobs-sidebar`/`.rp-body`/`.detail-form .aijob-form`/`.job-side .aijobs-card-body`（`desktop.css:2370, 2460, 2516-2520, 2597`）；`.rw-panel-body`（`PipelineRunsView.vue:433`）；`PipelineGraph.vue:479-526` 自身使用 `ResizeObserver` 并含 SVG 节点/连线（`:585, 637, 663`）；Pipeline 运行输出/日志/prompt 敏感（`AiJobsView.vue:1008-1010`） | `/jobs`、`/runs`、`/runs/:id` 整页禁用采集；Pipeline/任务内部数据与图形均不采集 |
| 用户管理 `/admin` | `.admin-board > .board + .board-aside`（`AdminView.vue:367-368, 492`） | `.admin-board { height:100%; overflow:hidden }`，`.board { overflow-y:auto }`（`desktop.css:2629-2635`）；含账号/邮箱/权限/功能开关/表单（`:403-586`） | 整页禁用采集；所有账号/权限/表单敏感 |
| 登录 `/login` | `.login-page > .login-app > .login-grid > .login-left/.login-right`（`LoginView.vue:54-108`） | 独立无布局页面；含品牌宣传和登录表单（输入框/密码提交） | 永久排除；不创建任何观察器 |
| 移动共享 `/m/*` | `.m-app > .m-main` + `.m-tabbar` + `#fab-dock`（`MobileLayout.vue:94-127`）；各 `m-page` 根 | `position:fixed` 壳 + VisualViewport 监听（`:27-70`）；移动端无桌面壳 | V1 整体排除，不扫描 |
| 弹层/浮层 | `ModalShell.vue:62-70`、`DrawerShell.vue:122-138`、`Popover.vue:90`、`FileContextMenu`、`NotificationCenter`、`Toast`、`AiChat` 剧场背景 `AiChat.vue:274` 等均 `Teleport to="body"`；`AiChat.vue:286-299` 挂到 `#fab-dock`；`PetLayer.vue:1481-1499, 1661-1678` `.pet-host/.pet-layer/.pet` 固定层 | 无单一 Overlay root；层级见 `scales.css:62-71`（`--z-pet:890`、`--z-fab-dock:898`、`--z-modal:1000`、`--z-toast:9999`） | 阶段 8.1/初版几何仅聚焦活动页面普通层；Modal/Drawer/Popover/Menu/Toast/Notification/FAB/AI 面板/PetLayer 全部默认排除；不扫描 Teleport 浮层 |

**辅助事实**：

- `Card.vue` 通用卡片壳为 `.ui-card`（`frontend/src/components/ui/Card.vue:15-33`）；`PageTopbar.vue:10-17` `.page-head`；`DataTable.vue:69-111` `.ui-data-card/.ui-data-table`；`DataTable` 直接 `v-for` 渲染行（无虚拟滚动库证据；架构 §1.2 亦记录无虚拟滚动组件）。这些**共享组件名称/class 不能作为内容安全授权**，因为同一组件可能填充业务敏感内容。
- `HomeView.vue:384-405` 个人资料 `ModalShell` 含昵称/邮箱输入；`DefaultLayout.vue:293-327` Account Modal 含账号/组织/切换；`InboxPane.vue:193-234` Drawer 正文与回复；`PipelineRunView.vue:531-555` 输出/日志 tab；均为敏感内容示例。

### 1.3 KeepAlive 页面切换、路由事件与页面边界问题回答

**代码事实**：

- `DefaultLayout.vue:280-287` 使用 `<KeepAlive>` 包裹 `<KeepAlivePageBoundary>`，`:key="getPageComponentCacheKey(Component)"`。
- `KeepAlivePageBoundary.ts:21-40` 用 `WeakMap<object, number>` 为**页面组件定义对象**分配稳定 key；`:43-84` 是无 DOM 包装节点的 `defineComponent`，`render` 直接 `h(toRaw(props.component))`；`onMounted/onActivated` 去重后调用 `RouteObserver.notifyPageActivated`，`onDeactivated/onBeforeUnmount` 去重后调用 `notifyPageDeactivated`。
- `RouteObserver.ts:95-115` 仅在安全 `routeName/routePath` 模板变化时发 `route:changed`；`:31-59` 只保留脱敏路由模板（不保留 query/params 实际值）；`:141-161` 发 `page:activated/page:deactivated`，载荷仅 `pageId/routeName/routePath/timestamp`。
- `routeEligibility.ts:9-15` 排除 `/__unmatched__`、`/login`、`/m`/`/m/`、`/s`/`/s/`；`:18-25` 还检查 Adapter 快照 `hostVisible`。
- **页面事件覆盖的边界（代码事实）**：`/runs/:id` 路由模板均为 `/runs/:id`，`getPageComponentCacheKey(RunView)` 相同；同一组件不同参数之间跳转不会产生新的 `route:changed`（RouteObserver 按脱敏模板比较）也不会必然产生 `page:deactivated/activated`（KeepAlive 按组件类型 key 复用）。同理 `/s/:token/:path` 同模板动态段变化无新安全路由事件。该行为对几何感知意味着：**不能假设每次 URL/参数变化都有页面事件；页面级切换清理主要依赖现有 `route:changed` 与 `page:deactivated/activated`，同组件内容变化需由已授权区域的 ResizeObserver/受限 MutationObserver 或显式失效机制处理**（本页敏感路由 `/runs/:id` 已建议整页禁用）。

**重点回答【设计建议】**：

1. **哪些组件适合作为未来几何感知边界？**
   - 全局唯一安全布局边界：`DefaultLayout` 的 `.main`（活动页面内容视口；其矩形由窗口和外壳布局决定，不由页面敏感子内容决定）。`.d-shell/.d-body` 可作为窗口/外壳边界验证；`.sidebar` 含文件/收件箱等列表，不作为内容采集范围。
   - 未来可采集的普通内容区域：只能来自**显式 opt-in 标记**的普通非敏感容器/卡片/面板（标记加在具体使用位置，而非给 `Card.vue`/`DataTable.vue`/`.ui-card` 全局加标记）；在业务组件尚未逐一评审/标记前，无可采集内容区域。
   - 明确不适合作为边界/不在初版采集的组件：`FileViewer`/`CodePreview`/`MarkdownPreview`/`EditorArea`/`MarkdownEditor`、`AiChat`/`AiMessage`/`AiComposer`/`AiRailPanel`、`InboxPane`/`InboxView`/`AuditPane`、`AdminView`、`PipelineGraph`/`PipelineRunView`/`PipelineRunsView`/`RunView`、Todo 任务卡/弹窗、Home 最近文件/任务面板、所有 Modal/Drawer/Popover/Menu/Toast/Notification/FAB/PetLayer、登录/分享/移动页面、iframe/富文本编辑器。
2. **页面容器如何识别？**
   - 现有代码没有统一页面包裹容器（`KeepAlivePageBoundary` 透明渲染，`IndexView` 还是多根模板）。不能用页面根 class 假设或启发式解析。
   - 布局根使用受控固定结构选择器 `.d-shell > .d-body > .main`（仅用于 `contentArea` 布局边界），并要求契约测试；或未来在 `DefaultLayout` 布局根增加经评审的非敏感标记（推荐在 8.2 实现前确认，见 §12）。页面内区域只能通过显式标记 + 当前活动页面路由策略解析，查询范围严格限定在 `.main` 当前活动页子树内，禁止 `document.querySelectorAll` 全局扫描。
3. **KeepAlive 切换如何避免采集旧页面？**
   - 监听现有 `page:deactivated` 与 `route:changed`（页面失活/模板变化先清理）；立即断开旧页所有 ResizeObserver/IntersectionObserver/MutationObserver（若启用）、移除旧滚动/尺寸监听、取消失效的合并刷新、清空快照与所有 Element 引用，并递增 `pageEpoch`。
   - `page:activated`（或首次激活事件）后只允许在**单次延迟任务**（如 `nextTick`/一个微任务后）重新解析当前活动页子树并绑定观察器；任何异步回调携带创建时 `pageEpoch`，与当前 epoch 不一致立即丢弃，禁止把旧页回调/旧坐标写回快照。
   - KeepAlive 缓存页面的组件实例仍在内存，失活时不能依赖“旧 DOM 不存在”的假设去安全访问；观察器必须在失活事件即解除引用和观察，不等待下一次激活。旧页 DOM 是否完全移出文档属于【未验证假设】，需实施阶段用测试确认。
4. **如何避免跨页面引用失效 DOM？**
   - 对外只输出纯数据快照（number/string/boolean/数组），不输出 `Element/Node/DOMRect/Range/Map<Element,...>`。
   - 观察器内部的 Element 引用仅存活于当前活动页面生命周期，失活/暂停/关闭/销毁时清空；不得在 `WeakMap`/闭包/待执行 timer 中跨页保留 DOM 节点；异步回调以 `pageEpoch` 防陈旧；不让 PetLayer/AI/Behavior/Executor 持有 DOM 引用。
5. **如何避免页面组件卸载后留下观察器？**
   - 页面失活/卸载由现有 `page:deactivated` 驱动清理；Runtime `pause()/dispose()` 再兜底清理；FeatureFlag 关闭、页面隐藏、Route 不合格也清理。清理必须幂等：`disconnect()` 所有 Observer、`removeEventListener` 所有 scroll/resize/visibilitychange、清除合并 timer、清空快照与引用；测试以监听器/Observer 计数及卸载后 spy 确认零残留。具体清理协议见 §8、§11。

---

## 2. Runtime 架构调查【代码事实 + 设计建议】

### 2.1 现有 Runtime/事件/AI/宿主实际结构【代码事实】

| 模块 | 实际职责与关键事实 | 文件/行号 |
|---|---|---|
| `PetRuntime` | 状态 `created/running/paused/destroyed`；`start` 启动 RouteObserver → 发 `runtime:started` → `syncCapabilities()`；`pause` 设置 paused → Adapter pause → `pauseCapabilities()` → 发 `runtime:paused`；`resume` → Adapter resume → 发 `runtime:resumed` → `syncCapabilities()`；`destroy` 停 RouteObserver/必要时 Adapter resume → `disposeCapabilities()` → 发 `runtime:destroyed` → `events.clear()`；能力异常隔离；不控制 DOM/坐标/物理/动画/AI | `living-pet/runtime/PetRuntime.ts:49-118, 123-156`；`runtime/types.ts:7-30` |
| `PetRuntimeHost` | 单例创建 `events/features/routeObserver/behavior/activity/business/runtime`；`capabilities: [behavior, activity, business]`；FeatureFlags 变化时先发 `runtime:feature-changed` 再 `runtime.syncCapabilities()`；注册/清理 behavior provider；销毁时清理 feature/provider 订阅并 `runtime.destroy()` | `living-pet/runtime/PetRuntimeHost.ts:18-25, 55-118, 126-131` |
| `RouteObserver` | `router.afterEach` 安全路由模板变化发布 `route:changed`；KeepAlive 桥调用 `notifyPageActivated/Deactivated` 发布 `page:*`；不读取 DOM/query/params 实际值；`start/stop/getCurrentRoute` | `living-pet/awareness/RouteObserver.ts:66-161` |
| `PetLayerAdapter` | 窄接口仅 `getSnapshot()`（`adapterVersion/mounted/hostVisible/enabled/pageVisible`）、`pause/resume/dispose`；不暴露 ref/坐标/物理/DOM；PetLayer 提供 hooks，onPause/onResume 仅转接 AI suspend/resume | `living-pet/adapter/types.ts:10-40`；`PetLayerAdapter.ts:13-74`；`PetLayer.vue:348-365` |
| `PetBehaviorCoordinator` | Runtime 能力；订阅 EventBus、维护内存固定槽位上下文/单 pending/冷却；`takeProposal(snapshot)` 仅在 `PetLayer.scheduleNext()` 拉取；模块级窄 provider `registerPetBehaviorProposalProvider/takePetBehaviorProposal`；不读 DOM、不操作物理、不执行动作、不触发 AI | `living-pet/behavior/PetBehaviorCoordinator.ts:1-3, 139-165, 229-430` 等 |
| `PetEventBus` | 同步内存事件总线；15 类事件（runtime 4、route 1、page 2、user 3、business action 3 + ui 1、feature 1）；精确载荷白名单；无历史/队列/持久化；无几何/世界事件 | `platform/events/types.ts:134-150`；`platform/events/bus.ts`（阶段 7.1/7.2 已验收） |
| `FeatureFlags` | 独立键 `wb-pet-feature-flags` v1；默认 `activity/businessEvents/behaviorPolicy:false`；严格布尔读、损坏/版本不兼容全关；同值不通知；订阅异常隔离；只保存布尔偏好 | `living-pet/runtime/FeatureFlags.ts:7-24, 64-157`；`platform/events/types.ts` `PET_FEATURE_KEYS` |
| `PetLayer.vue` / `Pet2D.vue` | `PetLayer` 全部位置/物理/边界/交互/菜单/睡眠/AI 调度最终控制；`hostVisible` 排除 `/login`、`/s/`、`/m`（`PetLayer.vue:137-140`）；全局 `bounds()` 基于 `window.innerWidth/innerHeight` CSS px（`:376-383`）；`.pet-host/.pet-layer` fixed 全屏浮层（`:1623-1667`）；已有 `refreshObstacles` 每 200ms 查询 `.ai-panel, #fab-dock` 并 `getBoundingClientRect` 做避障（`:480-494`）；`Pet2D` Canvas 2D 受控渲染，不承载业务 DOM | `PetLayer.vue:137-140, 348-365, 376-383, 480-494, 1481-1510, 1623-1678`；`Pet2D.vue:843-900` |
| `PetAIController` / `PetIntentExecutor` | AI 仅通过 PetLayer 的交互通知与 `scheduleNext` 工作；上下文 `PetContext` 固定字段，不包含 DOM/几何；不直接读取 DOM；执行白名单/宿主门禁在 PetLayer/IntentExecutor | 阶段 7.3 报告与代码实际；本阶段未改动 |
| 现有几何/观察器代码 | 仓库没有 `living-pet/world/`、`UIWorldObserver`、`ElementScanner`、`WorldGeometry`；`PetLayer.refreshObstacles` 是现有局部障碍读取；`TodoView.vue:723` 有日历 `ResizeObserver`；`PipelineGraph.vue:479-526` 有 `ResizeObserver`；`MobileLayout.vue:51-70` 有 visualViewport rAF；`DrawerShell/Popover/AiChat/PetLayer` 有各自 resize/scroll/几何读取 | `grep` 调查结果；`Living Pet` 阶段 7.3 报告 |

### 2.2 几何感知应放在哪一层【设计建议】

- **放在 Runtime 能力层**：新增独立 `UIWorldObserver`（建议目录 `frontend/src/living-pet/world/`，符合 V2.1 §4.2/§9 规划；本阶段不创建目录/文件），实现现有 `PetRuntimeCapability`（`sync/pause/dispose`），由 `PetRuntimeHost` 创建、注册、销毁，与 `behavior/activity/business` 并列。
- **不放入 PetLayer**：PetLayer 已有物理/交互/位置/Adapter/AI 调度职责，直接放入会耦合 DOM 与物理、扩大 `PetLayer.vue` 改动面，违背 ADR-08 与“不重写 PetLayer”。UIWorldObserver 只读并输出快照，不碰 `pos`/Canvas/Pet2D。
- **不放入 PetBehaviorCoordinator / PetAIController / PetIntentExecutor**：三者均不得直接读 DOM；阶段 8.1 不将几何接入行为策略或 AI。未来阶段 9 物理接入只能经受控 Adapter 建议/命令，最终仍由 PetLayer 校验执行。
- **不放入业务组件内部做统一扫描**：避免跨页面/组件耦合与 DOM 标记扩散；页面侧只需未来按评审渐进添加 `data-living-pet-world-*` 标记（本阶段不添加）。

### 2.3 是否需要独立 `UIWorldObserver`【设计建议】

**需要。理由**：

1. 几何感知涉及 DOM Observer/滚动/resize/可见性/页面生命周期/路径策略/隐私白名单，独立能力便于单独开关、单测、Mock、诊断和默认关闭时零开销；
2. 与现有 EventBus/RouteObserver/Adapter 保持单向依赖：Observer 订阅既有安全事件（`route:changed/page:activated/page:deactivated` 等），不改变已有事件语义；
3. 独立于行为策略与 AI，防止几何数据未经评审进入 AI/聊天/行为；
4. 未来 V2.1 `living-pet/world/` 可拆 `types.ts / privacy.ts / policy.ts / observer.ts`（及阶段 9 的 surface/path），但本阶段不创建空文件，不扩大职责。

### 2.4 如何向 Runtime 提供只读几何快照【设计建议】

- `UIWorldObserver` 内部维护**最新单个不可变快照**（`UIWorldGeometrySnapshot | null`）和单调 `revision`；快照只含纯数据（§6），不持有 DOM 节点/`Element`/`DOMRect`/`NodeList`/`Map<Element,...>`。
- RuntimeHost 参照阶段 7.3 `registerPetBehaviorProposalProvider/takePetBehaviorProposal` 模式，提供一个**独立窄只读端口**（建议名 `UIWorldGeometryReadPort`）：
  ```ts
  // 【设计建议】未来放在 frontend/src/living-pet/world/types.ts；本阶段仅草案
  export interface UIWorldGeometryReadPort {
    /** 返回当前最新只读快照；未启用/无活动页/不可用时为 null */
    getSnapshot(): UIWorldGeometrySnapshot | null
    /** 当前最新快照版本号（无快照为 0）；O(1)，不读取 DOM */
    getRevision(): number
  }
  ```
  RuntimeHost 创建 Observer 后注册该只读端口，使未来 PetLayer/World Engine 可在自身自然边界读取缓存快照；Host 销毁时注销并清空快照。也可以由 Adapter 提供一个同样只读的极窄方法（见 §12 待确认），但无论哪种方式都不得暴露 DOM 节点或写入命令。
- **不建议**把完整快照通过 EventBus 广播（避免大数组事件载荷/订阅复制/历史问题）；8.1 不新增 EventBus 事件类型。未来若需要“更新通知”，可仅提供 revision 读取/轻量订阅，且不携带区域数组；是否新增事件另行评审。
- PetLayer 只在未来阶段 9 受控接入中按自身调度/物理边界读取快照；阶段 8.1 不消费、不接入、不创建第二调度器。

### 2.5 如何避免 DOM 引用暴露给 PetLayer / 防止几何控制物理与位置【设计建议】

- PetLayer 永远不接收 `Element/Node/DOMRect` 或 Observer 实例；只读端口返回的 `UIWorldGeometrySnapshot` 是纯数据冻结对象/数组，坐标均为数字。
- `UIWorldObserver` 不导出具写权限的 DOM 方法给 PetLayer；PetLayer 不 import 扫描器/隐私策略内部函数。
- 阶段 8.1 的 Observer 只读；无移动命令、无目标注入、无物理回调。未来阶段 9 若需要世界行为，按 ADR-08 经 Adapter 提交只读几何/路径建议，PetLayer 保留最终位置/物理/边界/交互/用户优先权；本阶段不实现。
- `PetBehaviorCoordinator` / `PetAIController` / `PetIntentExecutor` 均不直接读 DOM，也不直接把几何快照接入行为/AI；AI/行为与几何的隔离见 §10。

---

## 3. DOM 标记和布局调查【代码事实 + 设计建议】

### 3.1 现有 `data-*` 标记调查（代码事实）

对 `frontend/src/**/*.{vue,ts}` 全量检索 `data-*` 的结果：**项目中不存在任何 `data-living-pet-*` 标记**；现有 `data-*` 均为业务/渲染/主题/测试用途：

| 现有属性 | 位置/用途 | 能否用于几何白名单 |
|---|---|---|
| `data-theme`、`data-color-scheme` | `<html>` 主题/明暗（`styles/themes/registry.ts:46`；`index.html` 默认） | 否；仅主题状态，不是区域/安全标记 |
| `data-state`、`data-mood`、`data-character`、`data-ready` | `PetLayer.vue:1502-1506` `.pet` 根；`Pet2D.vue:843-848` `data-behavior/character/dragging/ready/fallback/controlled` | 否；属于桌宠浮层自身，几何观察应排除 `.pet-host/.pet-layer/.pet` |
| `data-processed` | `lib/mermaid.ts:32-35`、`AiMessage.vue` mermaid 渲染去重 | 否；内部渲染缓存，非安全授权 |
| `data-overflow` | `lib/markdownBlocks.ts:6, 45-47` 横向溢出提示状态 | 否；富文本内容内部状态 |
| `data-path` | `components/tab/TabBar.vue:131` 文件 tab 路径 | **否且敏感**：属性值可能是文件路径；观察器不得读取 |
| `data-line` | `components/editor/CodePreview.vue:144, 186` 代码行定位 | 否；文件内容区域，永久排除 |
| `data-idx` | `components/ai/AiMessage.vue:206` 消息目录滚动定位 | 否；AI 聊天内容区域，永久排除 |
| `data-edge` | `components/pipeline/PipelineGraph.vue:605` 流程图边 SVG | 否；Pipeline 敏感图形 |
| `role`/`aria-*` | 少量组件存在（按 `vue` 文件统计约 43 处 `role=`、77 处 `aria-`，覆盖不完整；`Pet2D`/PetMenu 有 `aria-label` 等） | 默认**不能**作为几何采集授权；现有覆盖不足且含业务语义文本，读取 aria/title/text 违反任务书“不读取文字/属性内容” |

**结论（代码事实）**：当前没有可直接复用的页面容器/卡片/面板几何标记；现有 class/id（`.ui-card`、`.page-head`、`.feature-grid`、`#todo-app` 等）都是样式/结构实现，**不能作为安全授权**。布局结构 `.d-shell > .d-body > .main` 是现有可用结构边界，但只是外壳容器，不代表内部内容可采集。

### 3.2 现有标记分类【设计建议】

**A. 已经存在、可直接复用的结构/排除钩子（仅限布局与安全排除，不是内容 opt-in）**

- `.d-shell/.d-body/.main`（DefaultLayout 外壳；`.main` 作为布局内容边界候选）；
- 固定敏感结构选择器：`.modal-mask`、`.drawer-host`（`ModalShell/DrawerShell`）、`.pet-host/.pet-layer/.pet`、`.fab-dock`、`.sidebar-body`、`.editor-area`、`.file-viewer`、`.ai-panel/.ai-dock-item`、`.rec-page`、`.admin-board`、`.run-view/.pipe-board` 等，可用于硬编码永久排除/边界验证，但不能读取其内部文本/属性。
- 现有 `data-*` 均不用于几何白名单；`data-path/data-line/data-idx/data-edge/data-overflow` 等业务/内容标记禁止读取。

**B. 未来可能需要新增的非敏感标记（仅设计草案，本阶段不添加任何标记）**

遵循 V2.1 ADR-06 已固化的 `data-living-pet-world-*` 渐进前缀；具体属性/role 枚举按 ADR-06 要求在阶段 8 前评审【待确认】：

| 未来标记（草案） | 语义/用途 | 安全约束 |
|---|---|---|
| `data-living-pet-world-id="<stable-id>"` | 显式 opt-in 区域的稳定安全 ID（仅静态 slug，如 `home-feature-grid` / `panel-a`；不是 DOM 文本/业务 ID） | 必填；格式 `[a-z0-9][a-z0-9-]{0,31}`；缺省/重复/非法 → 区域排除；禁止从 route/文本/class/DOM path 生成 |
| `data-living-pet-role`（待评审，V2.1 原名 `data-living-pet-role`，ADR-06 原枚举为 `surface / interactive / ignore / opaque / private`；本报告建议扩展安全区域类别或单独确认，见 §12） | 声明安全普通区域类别或排除属性 | `surface/card/panel/container` 为采集候选；`ignore/opaque/private` 永不输出；`interactive` 初始不采集/按排除或仅边界待评审；任何未知值默认排除 |
| `data-living-pet-surface="true"`（V2.1 已列可选） | 与 `role="surface"` 等价的兼容/简写（只读布尔属性） | `opt-in` 同样不能覆盖任何永久排除/`ignore/private`；建议未来明确是否保留该别名避免双写 |
| `data-living-pet-ignore`、`data-living-pet-private` | 显式忽略/永久私密标记（只读属性） | 优先级高于所有 opt-in；`private` 永久，`ignore` 不可被覆盖；其自身不产生几何/bbox |
| （可选）layout 根标记 | 如未来在 `DefaultLayout` `.main` 加 `data-living-pet-world-id="layout-main-content"` + `role="container"`，替代硬编码结构选择器 | 属于布局标记，不携带业务内容；需评审是使用固定结构选择器还是显式标记（§12） |
| `data-living-pet-copy`（阶段 13） | 仅阶段 13 Overlay 视觉副本，不属于阶段 8 | **本阶段及阶段 8/9 不创建/不使用**；不得混用 |

**C. 不适合标记或采集的页面/区域（默认排除/永久排除）**

- 登录页、分享页 `/s/*`、移动端 `/m/*`、未匹配路由；
- 收件箱、邮件、审计、Account/Profile/组织切换、用户管理/权限/管理员页面；
- AI 聊天面板/输入/消息/工具/trace/索引/会话、所有 AI 侧栏；
- 文件树、TabBar 文件路径、文件预览/编辑器/Markdown/代码/文本/JSON/XML/媒体/HTML sandbox iframe；
- Pipeline 编辑器/运行回放/节点检查器/日志/控制台/任务 prompt/表单；
- Todo 任务正文/备注/附件/分配人卡片、Home 最近文件/任务面板；
- 所有输入框/textarea/select/contenteditable 及其内容/选项；
- 所有 Modal/Drawer/Popover/Menu/Toast/Notification/FAB/PetLayer/Pet2D 浮层及 iframe/富文本内部；
- 任何未带显式安全标记的普通元素（默认排除）。

### 3.3 页面布局/滚动约定总结【代码事实】

- 桌面外壳为 flex 全高固定布局；`.main` 支持纵向滚动（`style.css:162-171`），但具体页面大量使用 `height:100%` + 内部滚动（Todo 列/日历、文件 `.editor-area`/`.file-viewer`、AiJobs 多面板、Inbox Drawer、Pipeline/RunView、Admin `.board`）；**不存在单一全局页面滚动容器**。
- 无虚拟滚动库证据；表格/树/看板/日历/Pipeline SVG 均完整 DOM 渲染（`DataTable.vue:69-111`、`PipelineGraph.vue:585-663`）；大 DOM 页面性能风险高，不能全量扫描/遍历。
- 浮层普遍 `Teleport to="body"` 或 `#fab-dock`，没有统一 Overlay root；V1 几何不处理 Modal/Drawer/Popover；`PetLayer` 自身已有 200ms 障碍轮询读取 `.ai-panel/#fab-dock`（`PetLayer.vue:480-494`），属于既有实现，8.1 不修改；新几何观察器不得扩展读取这些敏感浮层内容。

---

## 4. 几何感知架构方案【设计建议】

### 4.1 总体架构与数据流

```text
Vue Router / DefaultLayout / KeepAlivePageBoundary
        │ 现有安全元数据（route:changed / page:activated / page:deactivated）
        ▼
RouteObserver ──> PetEventBus（现有 15 类事件，不新增几何事件载荷）
        │
FeatureFlags(uiWorldGeometry) ──> PetRuntimeHost ──> UIWorldObserver（Runtime capability，stage 8 新增规划）
        │                               │                    │ 只读 DOM 采集（仅安全活动页面 + 显式白名单）
        │                               │                    ├─ 布局壳：.main 只读 layout/contentArea
        │                               │                    ├─ 无/极少量白名单区域：data-living-pet-world-*（未来渐进）
        │                               │                    └─ 硬编码永久排除 + 隐私策略（不读文本/属性/输入）
        │                               ▼                    ▼
        │                        只读端口 UIWorldGeometryReadPort（最新不可变纯数据快照 + revision）
        │                               │
        │                               ▼
        │                  未来阶段 9：PetLayer 在自身自然边界读取，经 Adapter 受控建议；
        │                  阶段 8.1 不接入任何消费者、不控制物理/位置/动画
        │
        └─ PetBehaviorCoordinator / PetAIController / PetIntentExecutor：不读 DOM、不接几何
```

### 4.2 模块职责与边界

| 模块 | 阶段 8 作用/边界 |
|---|---|
| `PetRuntimeHost` | 创建/注册/销毁 `UIWorldObserver`，注册/注销只读端口；FeatureFlags 变化调用 `runtime.syncCapabilities()`；不读取 DOM 内容/几何 |
| `UIWorldObserver` | 订阅现有 route/page 安全事件与必要的 DOM 可见性/滚动/resize；仅对当前活动页面 `.main` 布局壳与显式白名单安全区域做只读几何测量；维护最新不可变快照、生命周期/隐私策略、清理；不输出 DOM 节点，不产生行为意图/动画 |
| `RouteObserver` | 现有页面激活/停用/安全路由模板来源；不改 API/语义 |
| `PetLayerAdapter` | 窄接口保持；未来仅暴露只读快照端口或最小布尔生命周期通知（待评审），不暴露 DOM/坐标/物理；`getSnapshot()` 提供 `enabled/hostVisible/pageVisible` 供采集门控 |
| `PetLayer` | 8.1 不读取几何、不改物理/位置；未来阶段 9 才在 Adapter 受控建议下使用几何，保持最终物理/边界/交互权威 |
| `PetBehaviorCoordinator` | 不读取 DOM、不接入几何；继续基于 7.2 事件/7.3 策略运行 |
| `PetAIController` / `PetIntentExecutor` / `PetLocalRules` | 不读取 DOM；不变更既有行为/执行/频率契约；不接几何快照 |
| 业务组件 | 阶段 8.1 不修改；未来阶段 8.2 起仅经评审渐进添加只读 `data-living-pet-world-*` 标记；不得修改外观/行为/DOM 结构 |

### 4.3 页面策略（路由级采集模式）【设计建议】

根据任务书永久排除范围与页面调查，建议未来 8.2 采用路由策略表（由安全路由模板/RouteObserver 判定，不读完整 URL/query/params 实际值）：

| 路由模板 | 模式 | 说明 |
|---|---|---|
| `/login`、`/s/*`、`/m*`、`/__unmatched__` | **disabled** | 沿用 ADR-10/V1 范围与 `isEligibleLivingPetRoute`；不创建任何 DOM 观察器/快照；可沿用既有 EventBus `route:changed` 监听在返回合格 PC 页面时恢复；login/share/mobile 上零几何扫描 |
| `/inbox`（含 `/audit` 重定向实际落点） | **disabled** | 收件箱/审计/邮件永久排除；整页不采集 |
| `/admin` | **disabled** | 账户/权限/组织/邮箱/用户管理永久排除；整页不采集 |
| `/jobs`、`/runs`、`/runs/:id` | **disabled** | Pipeline/定时任务 prompt、编排、运行证据/日志/输出敏感；整页不采集 |
| `/file` | **layout-only** | 只读 `viewport` + `.main` 布局 `contentArea`；不采集任何元素区域（文件树/TabBar/文件预览/iframe/编辑器全部排除），不因文件内容变化更新区域 |
| `/todo` | **layout-only** | 只读 `viewport` + `.main` `contentArea`；任务卡片/备注/详情/附件等业务信息默认不采集；未来若能标记明确非内容控件/面板需单独评审 |
| `/` 首页 | **whitelist** | 布局壳 + 未来经评审显式标记的非敏感普通区域；当前无任何标记 → 实际仅 layout；Home 最近文件/任务卡、个人资料弹窗不采集 |
| 其他未来新增 PC 已登录路由 | **默认禁用/白名单审核** | 默认不采集；必须补充页面策略评审后开放；未知路由默认 disabled |

> 说明：是否允许 `/file`、`/todo` 仅 layout-only，或把 `/jobs` 等允许 layout-only，是待确认决策（§12）；本报告建议优先安全、敏感页面整页禁用。

### 4.4 未来只读接口边界草案

```ts
// 【设计建议，本阶段不创建文件；放 living-pet/world/types.ts（规划）】
export interface UIWorldGeometryReadPort {
  getSnapshot(): UIWorldGeometrySnapshot | null
  getRevision(): number
}

// RuntimeHost 提供注册/清理（模式与 7.3 行为建议 provider 类似，但只含只读快照，无命令）
export interface UIWorldGeometryProvider {
  readonly readPort: UIWorldGeometryReadPort
}
```

- 观察器绝不提供 `moveTo/write/control` 类接口；无 DOM 节点字段；无 `ElementScanner.scan(root: ParentNode)` 暴露给 PetLayer。
- 不把 Phase 8.1 的 Observer 接入 `PetBehaviorCoordinator`、`PetAIController`、`PetIntentExecutor`；未来阶段 9 消费几何必须走单独阶段设计与 Adapter 受控管道，PetLayer 最终决定是否执行/如何约束物理（ADR-08）。

---

## 5. 安全白名单和永久排除规则【设计建议 + 代码事实依据】

### 5.1 永久排除范围（硬编码、不可被 opt-in 覆盖）

| 类别 | 具体范围/代码依据【代码事实】 | 8.1 设计规则【设计建议】 |
|---|---|---|
| 密码、认证、Token、Cookie | `LoginView.vue:54-108` 登录表单；`SharePasswordModal`；`MShareView.vue:168-181` 分享密码；认证/Token 存储不在 DOM，禁止读取任何 DOM 属性/值 | 永久排除；对应路由 `/login`、`/m/s/*`、`/s/*` 等 disabled；不监听/不测量/不返回 bbox |
| 邮箱及其他个人敏感信息 | `DefaultLayout.vue:301-326` Account Modal；`HomeView.vue:384-405` Profile Modal（邮箱输入）；`AdminView.vue:403-435, 503-507` 账号/邮箱/Mobile；`MProfile.vue:102-113` 用户资料 | 整页/弹层排除；不读取文本/属性/输入值；不采集任何个人资料容器 |
| AI 聊天正文与用户输入 | `AiChat.vue:272-299` `.ai-panel/.ai-list/.ai-composer-area`；`AiComposer.vue:27-45` textarea；`AiMessage.vue:206-244` `.ai-msg/.ai-md` + `v-html`；`AiRailPanel.vue` 会话列表/索引；`RagCitations`/ToolCallList 等 | 整个 AI 面板/输入/消息/工具/会话/侧栏永久排除；不得读取 `.ai-*` 文本/属性/结构；不把 AI 面板作为几何采集目标（`PetLayer.refreshObstacles` 既有逻辑不变但本观察器不扩展读取） |
| 输入框、文本域、编辑器内容 | `Input.vue:37-41`、`Textarea.vue:27-30`、`AiComposer.vue:38`、`MarkdownEditor.vue`、Login/Admin/Todo/Share 表单；HTML `input/textarea/select/contenteditable` | 永久排除其值、选项、编辑内容；观察器遇到输入控件/编辑区按硬排除处理，不读取/不测量/不输出几何；父级若包含它们则 taint 排除（布局壳除外） |
| 文件预览、文件正文、文件内容 | `FileViewer.vue:215-286` 媒体/HTML `iframe srcdoc sandbox`（`:260-262`）/Markdown/`CodePreview`；`EditorArea.vue:159-190`；`TabBar.vue:131 data-path`；`ExplorerSidebar/FileSidebar/ExplorerSidebar` 文件树；`CodePreview.vue`/`MarkdownPreview.vue`/`MarkdownEditor.vue` | `/file` layout-only；文件树/路径/Tab/预览/iframe/代码/Markdown/媒体/文本永久排除；不扫描 iframe 内容，不读取 `data-path`/文件文本/属性；不返回文件区域 bbox |
| 收件箱、账户管理、权限管理 | `InboxView.vue:68-108` `.rec-page/.rec-body`；`InboxPane.vue:142-234` `.inbox-pane/.inb-body` + DrawerShell；`AdminView.vue:367-368, 403-586`；`Authority/AdminSidebar/AuditPane` | `/inbox`、`/admin` 整页 disabled；列表/正文/抽屉/表单均不读取、不返回几何；`Account/Profile` 弹窗也排除 |
| Pipeline 内部敏感数据 | `PipelineRunsView.vue:268-368`；`RunView.vue:54-67`；`PipelineRunView.vue:453-599` `.pipe-board/.pipe-inspector/.pipe-console/.pi-out-scroll`；`PipelineGraph.vue:479-663` 节点/边/SVG；`AiJobsView.vue:1008-1119` 任务 prompt/编辑/运行表单 | `/runs`、`/runs/:id`、`/jobs` 整页 disabled；不采集 Pipeline 图形/日志/输出/任务提示词/表单/文本/属性 |
| 其他无法确定安全性的区域 | Todo 任务卡/备注/附件/分配人（`TodoView.vue:1079-1091`）；Home 最近文件/任务（`HomeView.vue:335-380`）；查询输入、菜单、Popover/Drawer/Modal/Toast/Notification/FAB/AI Dock/PetLayer；未标记普通元素 | 默认排除；opt-in 不可覆盖；敏感子元素污染父容器（见 §5.3）；固定布局壳 `.main` 只输出布局边界，不输出其内部内容 |

### 5.2 明确白名单机制（opt-in）

未来 8.2 白名单仅由两部分组成：

1. **布局壳信任清单（内部固定）**：`.d-shell > .d-body > .main`（仅 `contentArea` 布局边界；可后续改为 `DefaultLayout` 上的显式标记，见 §12）。只读取 `.main` 自身 `getBoundingClientRect()`/视口尺寸，不遍历其内部内容。
2. **内容区域显式 opt-in 标记**：只有同时满足以下条件的元素才可成为 `regions`：
   - 当前活动页面策略为 `whitelist`（默认其他页面不允许）；
   - 带有经评审允许的 `data-living-pet-world-id`（合法安全 slug）与允许的 `data-living-pet-role`（`surface/card/panel/container` 等，最终枚举待确认）；
   - 不处于任何排除路由/排除祖先/排除选择器/排除标记；其自身及后代不含永久排除项（taint 检查，§5.3）；
   - 不是 `script/style/noscript/template/iframe` 等禁止节点，不是隐藏/零尺寸节点；
   - 不是动态稳定性不足或未在安全清单中的通用类名/元素（无启发式猜测）。

**不采用 V2.1 §9.4 的“未标记普通元素安全启发式”和 `accessibleName` 文本解析**：任务书明确要求“明确白名单确定可采集元素”“对无法确定安全性的元素默认排除”“不得读取文字、属性值中的业务内容或内部数据”。因此本报告建议 8.1/8.2 采用**比 V2.1 §9.2/§9.4 更严格的白名单模型**；详见 §5.5 冲突说明与 §12 决策。

**扫描发现方式**：在活动页面 `.main` 内仅查找未来显式标记属性（如 `[data-living-pet-world-id][data-living-pet-role]`）并校验其静态标记值；不遍历/不读取文本/不读取 `aria/title/class/id/data-path` 等业务属性，不解析未标记元素。候选列表再做硬排除/taint 检查；初始加载/激活时一次解析，动态增加依赖受限机制（§7）。

### 5.3 嵌套敏感区域与父容器采集规则

**规则优先级（硬顺序，前项失败即排除，后续 opt-in 无法覆盖）**：

1. 路由策略 `disabled` → 整页不建立 DOM Observer；`layout-only` → 只允许布局壳，不解析区域标记；
2. 元素自身/祖先命中永久排除路由/选择器/标记（`data-living-pet-ignore`/`data-living-pet-private`、硬编码 deny 列表）→ 排除；
3. 元素后代存在永久排除项/排除标记/`iframe`/输入/编辑区/富文本等 → **父容器 taint 排除**（不采集父容器区域；不做部分裁剪/脱敏 bbox 输出）；
4. 缺少合法 `world-id`/role、ID 非法/重复、role 不在允许集合 → 排除；
5. 自身或祖先/后代同时出现 opt-in 与排除标记 → 冲突一律排除（opt-in **不能覆盖**永久排除）；
6. 元素不可见/完全裁剪/尺寸为零/超出安全视口/超出数量预算 → 不进入快照；
7. 以上全部通过，才允许读取几何（`getBoundingClientRect`/IntersectionObserver 交集）并输出区域。

**敏感子元素是否影响父容器采集？**

- **会影响**：如果父容器内部存在任何永久排除/敏感/未知不允许子元素，父容器不进入快照（taint 排除），避免父容器尺寸/滚动范围/可见性间接反映敏感子内容长度、数量或布局。仅有的例外是**固定布局壳 `.main` 的 `contentArea`**：其几何由窗口尺寸、侧栏宽度和外壳 CSS flex 决定，不由子元素文本/数量/内容撑开；且它不报告任何子区域/子数量/文本，故可独立作为安全布局边界。
- 如果未来产品希望采集一个包含敏感子元素的普通父容器，必须将敏感子元素移出该标记容器、或重新评审；不得用“只裁剪敏感子区域”方式对父容器做部分测量（区域尺寸仍可能泄漏子内容）。

**如何防止通过父容器尺寸、文本长度、元素数量间接推断敏感内容？**

- **不读取任何文本指标**：不读 `textContent/innerText/value/placeholder/title/aria-label/aria-labelledby/options`，不计算文本长度，不读 `childElementCount/children.length/DOM 节点数量`。
- **不输出 DOM 结构/父子关系/计数/滚动总量**：最小模型不含 `parentId/childIds/DOM path/accessibleName/role 文本/scrollHeight/scrollWidth/节点总数`；`regions` 仅含已明确授权且通过 taint 检查的安全区域，`regions.length` 只代表安全白名单区域数量（非敏感内容数量），上限 32 截断且不发总数。
- **父容器 taint 排除**：含敏感子元素的容器完全不输出，因此敏感子元素显隐、增删、内容长度变化不会造成父容器区域或快照出现/消失/尺寸变化被观察者输出。
- **布局壳固定独立测量**：`.main`/viewport 尺寸只依赖窗口和外壳布局，不测量其内部内容；隐藏/滚动其内部敏感内容不改变 `contentArea`/viewport，仅 `contentScrollMoved` boolean 可能变化（且敏感路由 disabled）。
- **坐标量化与裁剪**：区域矩形按 8px 网格量化、裁剪到安全视口；`clipState` 仅 visible/partial，完全不可见/裁剪区域不输出；避免微小几何差异成为指纹。
- **不持久、不日志、不 AI**：快照只在内存当前单份，不写 localStorage/SQLite/ai_runs/audit/遥测，不传给 AI；无法通过观察器日志/存储推断。
- **默认排除 + 不解析未标记元素**：无法判断安全性的元素根本不测量；不依赖 `elementsFromPoint`/命中测试读取被遮挡 DOM 信息；遮挡状态初版不实现（裁剪由安全区域自身与视口交集判定）。

### 5.4 `opt-in` 与永久排除冲突

- **opt-in 不能覆盖永久排除**：硬编码 deny 路由/选择器/标记永远优先于 `data-living-pet-world-*`；任何冲突（同元素、祖先、后代）→ 排除。
- 不允许通过 `data-living-pet-role="surface"` 等标记把 `input/textarea/contenteditable`、`.ai-panel`、`.file-viewer`、`.inbox-pane`、`.admin-board`、Pipeline 区域重新纳入；永久排除清单变更必须走架构/隐私评审更新 V2.1 §18。
- `data-living-pet-ignore`/`data-living-pet-private` 自身不产生几何输出（**不返回 opaque bbox**，与 V2.1 §9.2 `privacyBlocked` 草案有差异，见 §5.5）。

### 5.5 与 V2.1 §9 草案的冲突/需评审项【冲突/待确认】

V2.1 §9 是规划草案，本次实际调查发现其部分设想**与阶段 8.1 任务书更严格的安全/性能要求存在冲突**；本阶段不修改架构文档，仅记录并建议采用更严格版本：

| V2.1 §9 草案（规划，未实现） | 任务书 8.1 更严格要求 | 本报告建议 |
|---|---|---|
| `WorldElement.accessibleName` 从 aria-label/title/文本提取；`role` 字符串解析；未标记普通元素安全启发式扫描（§9.2/§9.4） | 只能读取安全区域空间信息，不得读取文字、属性值中的业务内容或内部数据；明确白名单；无法确定默认排除 | **初版不读取任何文本/aria/title/业务属性，不做未标记启发式扫描**；仅显式 `data-living-pet-world-*` 安全标记 + 固定布局壳；若未来需要可访问名/角色，另行隐私/架构评审 |
| `privacyBlocked: true` 仍保留“极简 bbox+opaque”（§9.2/§9.4） | 永久排除区域不得读取/采集空间信息；敏感子元素不得影响父容器/间接推断 | **永久排除区域不测量、不返回 bbox/opaque 区域**；仅布局壳 `.main` 独立安全边界例外；敏感子元素 taint 排除父内容区域 |
| 扫描器默认扫描未排除普通元素（200-400 元素、父子树、`byId Map`、`rectPage`、`scrollHeight/Width`、`layer/activeModalIds`、`stableForMs`） | 最小化字段；只保留必要字段；不保存 DOM 文本/业务属性/完整 URL；固定槽位/快照上限；默认排除 | 采用 §6 最小快照：只含 `schemaVersion/revision/pageEpoch/capturedAt/viewport/contentArea/contentScrollMoved/regions`；不含 `accessibleName/parentId/childIds/rectPage/full scroll metrics/layer/Map/activeModalIds`；区域上限 32、仅最新快照 |
| 全局 `MutationObserver` 监听应用根 subtree（§9.5）；全局捕获 `scroll` 每帧 rAF 合并（§9.5） | 不新增高频轮询/持续 rAF 扫描 DOM；只观察白名单容器；事件驱动/节流/页面隐藏暂停/Runtime destroy 释放 | 默认**不使用全局 MutationObserver/全局 scroll capture**；scroll 只绑定 `.main` 与白名单区域的安全滚动祖先；合并节流 100ms、单次延后刷新、无持续 rAF/定时器；MutationObserver 仅在经批准时作用于显式安全容器 host（默认不用） |
| `world.geometry.updated` 事件携带/通知快照、订阅回调 | 不暴露 DOM、不扩大事件/快照历史；只读快照；低开销 | 8.1/8.2 初版不新增 EventBus 几何事件；仅内存最新快照 + 只读端口按需读取；如需变更通知另行评审轻量 revision |
| 稳定 ID 可由路由+role+name hash+DOM path 生成（§9.4） | 不保存业务属性/文字；避免推断；安全标识 | 只接受显式静态 `data-living-pet-world-id` 安全 slug；无标记/重复/非法一律排除，不做 DOM path/文本哈希 |

---

## 6. 几何数据模型草案【设计建议】

### 6.1 TypeScript 接口草案（本阶段不创建文件）

```ts
// 【设计建议】未来 frontend/src/living-pet/world/types.ts；本阶段仅草案
export type UIWorldGeometrySchemaVersion = 1

/** 已授权区域类别：仅安全普通区域；无 interactive/文本/敏感类别输出 */
export type UIWorldRegionKind = 'surface' | 'card' | 'panel' | 'container'

/** visible=完全在安全视口内；partial=被视口/裁剪祖先部分裁剪；完全不可见/被裁掉则不入数组 */
export type UIWorldClipState = 'visible' | 'partial'

/** 视口坐标系（client CSS px）矩形；x/y 为左上角；8px 量化，裁剪到安全视口 */
export interface UIWorldRect {
  readonly x: number
  readonly y: number
  readonly width: number
  readonly height: number
}

export interface UIWorldRegion {
  /** 来自静态安全标记 data-living-pet-world-id 的 slug；非文本/非 DOM path/非业务 ID */
  readonly regionId: string
  readonly kind: UIWorldRegionKind
  readonly rect: UIWorldRect
  readonly clipState: UIWorldClipState
}

export interface UIWorldGeometrySnapshot {
  readonly schemaVersion: 1
  /** 仅进程内单调递增；每次发布新快照 +1；无历史队列 */
  readonly revision: number
  /** 活动页面纪元；页面激活/停用递增，用于丢弃旧页回调与旧快照 */
  readonly pageEpoch: number
  /** 采集时间（毫秒时间戳）；用于新鲜度/排序，不持久化/不上报 */
  readonly capturedAt: number
  /** 与 PetLayer fixed 层一致的视口 client CSS px 尺寸（取 window.innerWidth/innerHeight） */
  readonly viewport: { readonly width: number; readonly height: number }
  /** 主安全布局边界 .main 的可见矩形（裁剪到视口）；布局壳，不由内容撑开；不可用时 null */
  readonly contentArea: UIWorldRect | null
  /** 主安全内容滚动容器是否已离开顶部/左端；不暴露 scrollTop/scrollHeight/内容长度 */
  readonly contentScrollMoved: boolean
  /** 仅允许的安全可见/部分可见区域，最多 32 个；仅最新快照保留在内存 */
  readonly regions: readonly UIWorldRegion[]
}

export interface UIWorldGeometryReadPort {
  getSnapshot(): UIWorldGeometrySnapshot | null
  getRevision(): number
}
```

### 6.2 字段来源、用途与隐私风险证明

| 字段 | 来源【代码事实/设计】 | 未来行为用途【设计建议】 | 隐私风险与约束 |
|---|---|---|---|
| `schemaVersion: 1` | 常量 | 消费者校验契约版本，避免旧新结构误读 | 无敏感；常量 |
| `revision: number` | 观察器内部每次原子发布 +1（不持久化） | 消费者判断快照是否更新、避免重复处理；无事件风暴 | 低；仅进程内计数 |
| `pageEpoch: number` | 每次页面激活/停用/模式切换内部递增 | 丢弃旧页迟到回调/旧快照；避免跨页误用 | 低；不含路由/URL/页面标识 |
| `capturedAt: number` | 采集时的时钟（`now()`/Date.now） | 判断新鲜度/过期；与行为上下文时间轴对齐 | 低；时间戳，不持久化/不 AI/不日志；仅在内存 |
| `viewport {width,height}` | `window.innerWidth/innerHeight`（与 `PetLayer.bounds()` `:376-383` 一致的 CSS px；也可用 `document.documentElement.clientWidth/Height` 但需统一并测试） | 桌宠坐标/边界换算、裁剪区域；窗口 resize 环境变化 | 暴露窗口尺寸/设备分类的低敏元数据；不涉及页面内容；不持久化/不 AI |
| `contentArea: UIWorldRect \| null` | `.main` `getBoundingClientRect()` 裁剪到 viewport、8px 量化；布局壳固定结构 | 未来物理边界/安全活动内容区；避免越出主内容区 | 布局尺寸由窗口+侧栏宽度决定，不由敏感子内容撑开；不输出内部元素数量/文本；`.main` 在 disabled 路由不发布 |
| `contentScrollMoved: boolean` | 仅判断安全 `.main`（及获准布局滚动根）是否 `scrollTop > 0` 或 `scrollLeft > 0`；不读取/不输出 `scrollHeight/scrollWidth/scrollTop` 数值 | 未来感知“页面发生滚动/不在顶部”的环境变化；区域 `rect` 随滚动更新 | 不暴露滚动总量/内容长度；敏感路由 disabled；不保存历史滚动轨迹 |
| `regions[].regionId` | 仅未来静态 `data-living-pet-world-id` 安全 slug（`[a-z0-9][a-z0-9-]{0,31}`）；缺省/重复/非法排除；不从文本/class/DOM path/业务 ID 生成 | 消费者跨快照追踪同一安全区域（region 增删/移动） | 低；必须由人工评审标记赋予无语义业务内容的稳定别名 |
| `regions[].kind` | 标记 role/kind 对应固定枚举（`surface/card/panel/container`，最终待确认） | 未来区分可落脚表面/容器/面板，决定避让/表面图策略（阶段 9） | 低；仅静态类别，不描述内容，不解析 role/aria/text |
| `regions[].rect {x,y,width,height}` | 仅对通过白名单+taint 的安全区域 `getBoundingClientRect()`，与视口/安全内容区交集裁剪，8px 量化 | 未来避让/落脚/攀爬候选区域；坐标统一 client CSS px 与 PetLayer fixed 层一致 | 仅已评审非敏感区域可见几何（用户屏幕本就可见）；量化降低指纹；敏感区域绝不测量/输出；父容器含敏感子元素则整体排除；无文本长度/元素计数 |
| `regions[].clipState` | IntersectionObserver 交集比例（`0<ratio<1` 为 partial，1 为 visible；0 不入数组） | 避免未来物理把部分被裁剪/滚动出的区域当作完整表面 | 仅安全区域自身裁剪状态；不含遮挡元素身份/文本；完全不可见区域不输出 |
| （不包含）`accessibleName/role/text/parentId/childIds/scrollHeight/scrollWidth/byId Map/activeModalIds/layer/DOMRect/URL/params/input/file/business data` | — | 对当前 8.1 只读几何无必要；未来若需要必须单独立项评审 | **永久不进入快照**；避免文本/业务属性/内容长度/元素数量/结构侧信道；无 DOM 节点引用 |

### 6.3 坐标、量化与快照约束【设计建议】

- **坐标系统一**：viewport/client CSS px，原点视口左上角；与 `PetLayer` fixed 层 `pos.x/pos.y` 及 `bounds()` 使用的 `window.innerWidth/innerHeight` 一致（`PetLayer.vue:376-383, 1668-1672`）；不存 `rectPage`/document 坐标/滚动偏移，避免页面滚动状态扩大泄漏面。
- **量化**：`viewport` 整数 CSS px；`contentArea`/`regions[].rect` 坐标/尺寸按 8px 网格四舍五入并裁剪到 viewport；`contentArea` 为空/不可见时 `null`；零宽高区域排除。
- **可见性/裁剪**：仅输出 `clipState: 'visible' | 'partial'` 的区域；完全不可见、被裁剪掉、display:none/visibility:hidden/opacity:0 的元素不进入数组；**初版不实现遮挡（occlusion）字段**——遮挡判定需要 `elementsFromPoint`/z-index/读取被遮挡 DOM，可能接触敏感层且开销高；未来若需遮挡，只在安全区域之间做几何交集/独立评审，不读取敏感 DOM（见 §12）。
- **快照上限**：最多 **32** 个 `regions`/快照；仅保留**最新 1 份**快照在内存（无历史 ring/队列/持久化）；`revision` 单调递增；超过 32 时按文档顺序保留前 32（不输出总数/不标记敏感截断信息）；无 pending 区域队列。
- **销毁/冻结**：快照对象发布时冻结/复制为纯数据；消费者只能读；无 DOM 引用；`dispose`/页面失活时设置 null 并释放内部引用。

---

## 7. 采集机制及性能设计【设计建议】

### 7.1 候选机制对比

| 机制 | 成本/特点 | 适用场景 | 风险 | 本设计建议 |
|---|---|---|---|---|
| `ResizeObserver` | 浏览器原生批量回调，观察少量白名单节点成本低；不提供绝对位置，需配合一次 `getBoundingClientRect` 读取；过多节点/动画元素会导致频繁回调 | 白名单安全区域尺寸变化、布局根 `.main`/内容区尺寸变化、窗口/侧栏调整后重新量测 | 回调风暴/未 disconnect 泄漏/layout thrash；在隐藏/停用时需断开 | **使用**，仅观察布局根与当前白名单区域（≤32），disconnect 彻底；回调内只标记 dirty 不直接批量读布局 |
| `IntersectionObserver` | 异步、开销低；给交集比例/裁剪信息，不替代精确 rect；需设 root/threshold | 安全区域 `clipState`（visible/partial/out）；页面隐藏/滚动导致进出视口；无需逐元素命中测试 | 初始回调异步可能晚于首次快照；需连接初始状态；root/滚动容器裁剪行为需测试；泄漏 | **使用**，观察白名单区域，root=viewport（null），threshold 稀疏（如 `[0, 0.01, 1]`）；与 dirty 合并；不用于未标记/敏感元素 |
| `MutationObserver` | 高灵活但回调可极频繁；若监听 `.main`/应用根 subtree 会观察到所有敏感 DOM 变更和大量列表更新，成本与隐私风险高 | 仅在确有授权区域动态增删需求且能限定到显式安全 host 时 | 监听全局/敏感子树违背最小化；characterData/属性读取泄漏；回调风暴；清理遗漏 | **默认不使用**；不监听 `.main`/`.d-body`/`body`/document；如评审批准动态标记，仅对显式安全的区域 host 容器 `subtree:false, childList:true` + 必要时 `attributes:true, attributeFilter:['data-living-pet-world-id','data-living-pet-world-kind','data-living-pet-role','data-living-pet-surface','data-living-pet-ignore','data-living-pet-private']`；绝不监听 `characterData`；不读新增节点文本/属性；合并刷新+清理 |
| `scroll` 事件 | 高频触发；全局 capture 会收到所有内部滚动（含敏感编辑器/AI 列表）；passive 监听本身低成本 | 白名单区域或 `.main` 滚动后更新 rect/`contentScrollMoved`/revision | 高频布局读取/layout thrash；全局监听越界/泄漏；忘记 removeEventListener | **使用但限域**：仅给 `.main` 与当前白名单区域的获准滚动祖先绑定 passive listener；不绑定全局 `document/window capture`；scroll 只 markDirty；节流发布 |
| `window.resize` / visualViewport | 窗口尺寸变化低频；resize 拖动时可短时高频；需清理；移动端 visualViewport 不纳入 V1 | 视口宽高/`contentArea`/区域 rect 重算 | 多个模块重复监听；忘记清理；不同浏览器差异 | **使用单个** window `resize`（或 documentElement ResizeObserver）passive；节流合并；V1 PC 桌面不需要移动端 visualViewport；仅 active 时绑定 |
| 页面激活/停用、路由变化 | 已有安全 EventBus 事件（`page:activated/page:deactivated/route:changed`），无 DOM 成本 | 绑定/解绑当前活动页面、清理旧页、重解析白名单、强制新快照 | KeepAlive 复用/同组件参数不触发事件；晚到回调；页面未挂载完成 | **作为主生命周期触发**；复用现有事件不改语义；页面激活后单次延迟解析；同组件变化靠白名单 RO/IO/受限 MO |
| `visibilitychange` | 单个 passive 事件，低成本 | 页面隐藏暂停/清空、恢复重建 | 必须保留监听才能恢复；隐藏时未断开 DOM 观察器会浪费/泄漏 | active 期间保留 **1 个** document `visibilitychange`；hidden 时断开所有 DOM 观察器/滚动/resize、清空快照/DOM 引用；visible 时重新解析/绑定 |
| 轮询/持续 rAF | 固定高频、全页扫描成本高、耗电、可能通过频率泄漏/影响性能 | 不推荐 | 违反任务书“不使用高频轮询/不使用持续 rAF 扫描 DOM” | **禁止**；合并刷新使用**单次延迟定时器**（100ms trailing），不启动持续 rAF/interval |

### 7.2 建议的更新策略与频率/上限

- **事件驱动 + dirty 合并**：RO/IO/scroll/resize/受限 MO/page 激活都可调用 `scheduleUpdate(reason)` → 设 dirty/原因集合 → 若未排队则安排**单次 trailing 定时器 100ms**（或另评审单次 rAF；本设计建议 `setTimeout(100)`，不持续 rAF）；到期执行一次 flush：批量读取白名单节点 `getBoundingClientRect`/`contentArea` → 一次生成不可变快照 → `revision+1`；同一 burst 只产生一次快照。
- **节流/最小间隔**：连续滚动/resize/RO 变化时最多每 **100ms** 发布 1 次快照；trailing flush 保证停止后最终快照准确；若 `rect` 量化后无变化且 `clipState`/`contentScrollMoved` 未变，可跳过发布（去重）。
- **页面激活/停用**：`page:activated` 后单次 `nextTick`/微任务解析布局并发布初始快照（与普通合并分开，最多 1 次立即 + 1 次 trailing）；`page:deactivated`/`route:changed` 立即取消待执行定时器、清理并清空快照，不等待 100ms。
- **页面隐藏**：`visibilitychange` hidden 立即取消定时器/断开观察器/清空快照；visible 恢复 active 页面重新解析发布一次。
- **快照/容量上限**：内存只保留最新 1 份快照；最多 32 个 regions；观察节点最多布局根 + 32 区域（加必要安全滚动祖先，去重 ≤ 约 80）；无快照历史/无事件队列/无持久化；无无限缓存；`revision` 仅整数。
- **性能预算目标**（【未验证假设】需 8.2 测试验证）：初始页面解析/非滚动更新目标 ≤8ms；滚动更新（仅量化/可见白名单更新）目标 ≤2ms/次发布；连续事件下最多 10 次快照/秒；大 DOM（5000-10000 节点）中仅查询显式标记（不遍历文本、不读业务属性），若预算超限则降低发布频率/退回仅 layout shell，禁止全量扫描。

### 7.3 动态元素与 MutationObserver 必要性分析

- 当前核心页面大多是 Vue 组件按路由激活渲染；异步数据加载（Home 卡片/文件列表/Todo/AiJobs 等）可能在 `page:activated` 后更新 DOM。但绝大多数敏感页面建议整页禁用/布局-only，无需追踪其内容增删。
- 对 `/` 等未来标记安全区域的异步出现，若仅靠 `page:activated` 单次解析可能漏掉延迟渲染的标记节点。**初版建议**：页面激活后单次 `nextTick` + 一次 trailing 100ms 刷新（共两次事件驱动解析，非轮询）即可覆盖微任务/首屏异步；若后续评审需要动态新增/删除安全区域，再引入**仅限显式安全 host 容器**的受限 `MutationObserver`（`childList:true, subtree:false`，不监听 characterData，不监听 `.main`/`body`/document）；或由组件显式调用失效接口（未来接口评审）。
- 不采用 V2.1 §9.5 的“应用根 subtree MutationObserver + 200ms 防抖”草案，原因：会观察所有业务 DOM 变更（含 AI 聊天流/文件预览/收件箱/列表），既产生高频性能损耗又扩大隐私接触面，违反“只观察白名单容器/默认排除”原则。

---

## 8. Runtime 生命周期设计【设计建议】

### 8.1 `UIWorldObserver` 生命周期（建议接口）

```ts
// 【设计建议】未来 frontend/src/living-pet/world/ 实现；本阶段不创建
export interface UIWorldObserverOptions {
  readonly events: PetEventBus               // 仅订阅既有 route/page 安全事件
  readonly flags: Pick<PetFeatureFlags, 'getFlag'>
  readonly getRoute: () => RouteDescriptor
  readonly getRuntimeState: () => PetRuntimeState
  readonly getAdapterSnapshot: () => PetLayerAdapterSnapshot | null
  readonly now?: () => number
}
// 实现 PetRuntimeCapability：sync() / pause() / dispose() + 只读快照方法
```

### 8.2 状态与清理矩阵

| 触发条件/状态 | 观察器/监听器行为 | 快照/DOM 引用/DOM 观察器 |
|---|---|---|
| `uiWorldGeometry=false`（默认） | 不创建任何 DOM Observer/scroll/resize/visibilitychange 监听；不订阅/或零成本；不执行查询 | 无快照、无 DOM 引用；Host 只保留既有 FeatureFlags 订阅（阶段 7 既有） |
| FeatureFlag 关闭（true→false） | Host 发 `runtime:feature-changed` 后 `syncCapabilities()` → Observer `sync()` 发现关闭 → 幂等 teardown（断开 RO/IO/MO、移除 scroll/resize/visibility 监听、取消定时器/合并任务、注销 pending） | 立即清空最新快照、reset `revision`/`pageEpoch`(或递增)、释放所有 Element 引用；零活跃 Observer |
| Runtime `running` + flag=true + 路由 `disabled`（login/share/mobile/unmatched/敏感页） | 不建立 DOM Observer/查询；仅可保留既有 EventBus `route:changed` 安全事件订阅用于返回合格页恢复（与阶段 7.2 模式一致；无 window/document/DOM 监听） | 无快照/DOM 引用 |
| Runtime `running` + flag=true + 合格路由 + 允许模式 | 订阅 `route:changed/page:activated/page:deactivated`（仅安全元数据）；建立页面级 DOM 观察（见下）；1 个 document `visibilitychange` listener；按权限绑定 scroll/resize/RO/IO | 页面激活后单次解析并发布初始快照；最新快照内存单份 |
| 页面隐藏（`document.hidden=true`/visibilityState hidden） | 保留 1 个 visibilitychange listener 与安全路由/page EventBus；断开/暂停全部 DOM Observer、scroll/resize、取消合并定时器；不读取几何 | 清空快照与 Element 引用（推荐清空；恢复时全量重建，避免陈旧）；visible 恢复后按条件重建发布 |
| 用户关闭桌宠（`settings.enabled=false`，AdapterSnapshot.enabled=false） | 门控 `getAdapterSnapshot().enabled === true`；不采集/不发布；理想情况立即 teardown 所有 DOM 观察器并清空；恢复启用重新解析 | 清空快照/DOM 引用；见 §8.4 通知缺口与待确认项 |
| 页面模板切换（`route:changed`） | 先清理旧页（增量 `pageEpoch`、取消定时器、断开所有旧页观察器、移除旧页 scroll 监听、清空引用/快照），再按新路由策略决定是否等待 `page:activated` 解析 | 旧页/旧快照丢弃；新页仅在允许时重新解析 |
| KeepAlive 页面停用（`page:deactivated`） | 立即 teardown 当前页所有 DOM 观察器/监听器/合并任务，清空当前页 DOM 引用与快照，递增 `pageEpoch`；不扫描缓存旧页 | 旧页零 Observer/零引用；缓存组件自身状态不受影响 |
| KeepAlive 页面激活（`page:activated`） | 若条件满足（flag/runtime/running/route 策略/可见/pet enabled）在单次 `nextTick`/微任务后解析当前 `.main` 活动子树与白名单；绑定新 Observer；发布新 `pageEpoch` 快照 | 仅当前活动页 DOM 引用；旧页回调 epoch 不符忽略 |
| `runtime.pause()` | 能力 `pause()`：断开全部 DOM Observer/监听器、取消失效任务、清空快照/DOM 引用；不操作 AI/其他能力 | 零 Observer、无快照；Runtime 原有 AI suspend/其他生命周期不受影响 |
| `runtime.resume()` | Host 自动 `syncCapabilities()` → Observer `sync()`：若 flag=true、路由允许、可见、pet enabled 重新绑定；否则保持空闲 | 重新建立并发布初始快照或不启动 |
| `runtime.destroy()` / App 卸载 | Host 注销只读几何端口 provider；`dispose()` 幂等清理订阅/所有 Observer/监听器/timer/快照/引用；`disposed=true`；之后调用返回 null | 零 Observer/监听器/timer/DOM 引用；无 Provider 泄漏 |
| 属性/模式切换（route template 改变到 disabled/layout-only） | 路由事件同步清理旧页/禁用采集；layout-only 只保留 `.main` 布局壳，不解析区域 | 清空 regions；仅 contentArea 可发布 |
| 同一组件内动态 DOM 变化 | 默认通过页面激活/RO/IO（及评审后受限 MO）更新；无全局轮询；敏感路由 disabled 不观察 | 只重新测量已授权安全区域；无旧节点引用 |

### 8.3 KeepAlive 切换时序（设计建议）

1. 路由切换 → `RouteObserver.afterEach` 发 `route:changed`（模板变化时）；KeepAlive 边界发旧页 `page:deactivated`；
2. `UIWorldObserver` 在 `route:changed`/`page:deactivated` **同步**执行 `teardownActivePage()`：`pageEpoch++`；取消待合并定时器；断开 RO/IO/MO；移除当前页 scroll 监听；清空快照与 Element 引用；不读旧页；
3. 新页组件挂载/激活 → `page:activated`；Observer 校验路由策略/可见性/pet enabled 后，`nextTick` 后单次解析 `.main` 内布局与安全标记；建立 RO/IO/scroll/resize/visibility 监听；发布新 `pageEpoch` 的初始快照；
4. 任何旧页异步回调（IO/RO/scroll/MO 回调排队）携带旧 `pageEpoch` → 直接丢弃，不写快照；
5. 对同组件不同参数（`/runs/:id` 等）无 route/page 事件的情况：该页若为 disabled 则不建观察；未来若出现非敏感动态参数页，需要页面级显式重新解析/受限标记 host MO 或组件触发失效（不在 8.1 实施）。

### 8.4 用户关闭桌宠的控制/通知缺口【代码事实 + 待确认】

- 【代码事实】`PetLayerAdapterSnapshot` 有 `enabled`（`PetLayer.vue:352-357` 来自 `settings.enabled`）、`hostVisible`、`pageVisible`，但 Adapter 只提供 `getSnapshot()`，**没有 enabled/pageVisible 变化订阅回调**；`PetLayer` 设置切换时 Runtime 不会自动收到通知；现有 `FeatureFlags` 变化只触发 Observer `sync()`（与 `settings.enabled` 无关）。
- 【设计建议】Observer 在每次 `sync`/页面激活/可见性恢复/受限刷新前检查 `getAdapterSnapshot()`：`mounted && hostVisible && pageVisible && enabled` 为 false → 不采集/teardown/清空快照；同时建议未来 8.2 实现前评审一个极窄的布尔生命周期通知接口（例如 Adapter 可选 `onHostStateChange?: (state: { enabled: boolean; pageVisible: boolean; hostVisible: boolean }) => void` 或 Host 通过窄 provider 转发），只传布尔，不暴露 DOM/坐标/物理；或者在 `PetLayer` 关闭桌宠/页面隐藏时通过既有 Adapter resume/pause 转接触发 `runtime.syncCapabilities()`？现有 Adapter `pause` 仅由 Runtime 调用控制，不能反向触发；因此需新增窄回调或接受“下一次页面/可见性/权限触发时清理”，不能轮询。此项列为 §12 待确认。

---

## 9. FeatureFlag 设计【设计建议】

- **是否需要新增独立开关**：需要。建议新增独立 FeatureFlag key：**`uiWorldGeometry`**（按任务书建议名），默认 **`false`**；本阶段**不实际新增**该 key、不修改 `PET_FEATURE_KEYS`/`FeatureFlags`/测试。
- **独立性**：
  - 不依赖 `activity`、`businessEvents`、`behaviorPolicy`；开启/关闭 `uiWorldGeometry` 不自动开启/关闭其他任何开关；开启其他开关也不自动开启几何；
  - 不依赖 `settings.aiEnabled`；不因几何开启而启用 AI/行为策略/业务桥/活动监听；
  - 同时需要 `runtime running`、`pet AdapterSnapshot.enabled/hostVisible/pageVisible`、路由策略允许、页面可见；条件任一不满足即不采集/清理；
  - 不视为业务操作授权/权限；几何快照不进入 AI/API。
- **存储与兼容**：沿用现有独立键 `wb-pet-feature-flags`、version 1；`uiWorldGeometry` 作为新增布尔 key；严格 `=== true` 读取；旧版本数据缺少该 key 时默认 false；JSON 损坏/版本不兼容/flags 非对象 → 全部关闭（沿用 `FeatureFlags.ts:125-157`）；不修改 `wb-pet-settings`；不保存任何几何快照/区域内容/历史。未来添加该 key 时需同步更新 `PET_FEATURE_KEYS` 与现有 FeatureFlags 测试（同阶段 7.3 增加 `behaviorPolicy` 的做法）。
- **开关关闭清理**：见 §8.2 矩阵：断开 RO/IO/MO（若启用）、移除 scroll/resize/visibilitychange 监听、取消 pending 合并定时器/微任务、清空快照/DOM 引用/`revision`/`pageEpoch`、无后台 Observer/无几何读取；开关从关到开时仅在满足路由/可见/pet 启用条件后重新解析，不提前读取 DOM。
- **页面/用户操作**：
  - 切换页面：现有 `route:changed/page:deactivated/activated` 清理旧页并重新解析；不合格/敏感路由不建立 DOM Observer；`/login`、`/s/*`、`/m*` 不扫描（ADR-10）。
  - 页面隐藏：visibilitychange hidden 断开/清空；恢复重建。
  - 用户关闭桌宠（`settings.enabled=false`）：AdapterSnapshot 门控；需要窄生命周期通知以实现即时清理（§8.4 待确认）；不通过轮询检测。
  - Runtime pause/destroy：能力生命周期清理；destroy 后零 Observer/监听器/快照/引用。
  - 用户可见 UI/consent：ADR-09 要求新能力开关/consent 在 UI 明确说明数据范围；本阶段不新增 UI；未来启用真实采集前建议在设置入口提供独立开关及隐私说明（非复杂页面），是否先仅本地存储/DEV 控制由 §12 确认。

---

## 10. AI 与隐私隔离【代码事实 + 设计建议】

### 10.1 现有 AI 隔离事实【代码事实】

- `PetAIController` 只通过 `PetLayer` 的交互通知与 `scheduleNext()` 工作，不读取 DOM；`PetContext` 固定 `character/state/environment/interaction` 字段，无 DOM/几何/页面结构；`/api/pet/think` 严格 JSON/4KB/无工具/RAG/记忆/ai_runs/业务审计（阶段 6 已验收）；`PetLayer` 无 AI 几何输入。
- `PetBehaviorCoordinator`/`PetBehaviorPolicy` 纯事件/内存上下文，无 DOM；`PetIntentExecutor` 仅动作白名单/宿主端口。
- 现有 `PetLayer.refreshObstacles` 读取 `.ai-panel/#fab-dock` 是 PetLayer 既有避障逻辑（200ms 轮询），不属于新几何采集；8.1 不修改也不扩展其读取。

### 10.2 阶段 8.1 明确隔离规则【设计建议】

- 不修改 `/api/pet/think`、`PetContext`、`PetAIProvider`、`PetAIController`、`PetIntent`、Prompt、AI API；不新增 AI API；不复用 `/api/ai/chat`。
- **不把几何快照传给 AI**：`UIWorldGeometrySnapshot` 不进入 `PetContext`、不进入 `PetAIController`/Provider/请求、不进入 `PetBehaviorContext` 或行为建议；阶段 8.1/8.2 无任何几何→AI 通路。
- **不记录/不持久化/不上报**：不写 `localStorage/sessionStorage/IndexedDB`、SQLite、`ai_runs`、`audit_logs`、长期记忆、遥测/外部数据上报、日志/Console（除 DEV 诊断计数不包含几何内容且生产剥离）；快照仅内存最新一份，页面切换/关闭/销毁清空。
- **不修改业务 DOM**：Observer 只读；不写 `style/class/属性/文本/滚动`；不截图/cloneNode/创建 Overlay/Canvas；`Pet2D`/素材不动。
- **未来若 AI 需要使用几何信息**：必须作为**独立后续阶段/架构评审**，不得在阶段 8 隐式接入。评审至少包含：
  1. 独立能力/开关/用户 consent（默认关，明确说明数据范围，可随时关闭/撤销）；
  2. 数据最小化：优先使用粗粒度派生摘要（如“存在可用内容区域/布局模式”布尔/枚举），默认不暴露原始 `regions` 数组、精确 rect、regionId、滚动数据；明确禁止永久排除区/文本/业务属性/输入/文件/聊天/Inbox/Admin/Pipeline 数据；
  3. 若确需扩展 `PetContext`/`/api/pet/think`，需同步评审前端上下文 Schema、`PetContext` 缓存/隐私边界、Go 严格 JSON 校验/4KB 限制/Prompt/无副作用（不写 ai_runs/audit/SQLite）、时间/频率预算与回退；
  4. AI 仍只输出既有 `PetIntent` 白名单，不能直接控制物理/位置/几何扫描，PetLayer 保留最终权威（ADR-08）；不新增工具/动作/外部副作用；
  5. 补隐私哨兵测试、契约/回归/构建隔离测试后才可实施。

---

## 11. 测试和验收方案【设计建议】

> 以下为未来阶段 8.2 实施前/实施时必须覆盖的测试计划与验收标准；本阶段不实现代码、不运行新测试。所有网络/AI 调用、真实等待应通过 fake clock / Mock DOM fixture / spy 替代。

| # | 测试项 | 必须覆盖的用例 | 验收标准 |
|---|---|---|---|
| 1 | 安全白名单元素采集 | 创建带未来 opt-in 标记的安全容器/卡片/面板；含合法/重复/非法 ID、未知 role、动态增删；校验 `regions`、`regionId/kind/rect` 与 8px 量化、裁剪；无标记普通元素 | 仅合法标记+通过策略的安全区域进入 `regions`；ID/role 合法；坐标在视口内且量化一致；未标记/重复/非法不进入；快照纯数据无 DOM 引用；无文本/业务属性读取（getter spy） |
| 2 | 永久排除区域 | fixture 覆盖 `input/textarea/select/contenteditable`、密码/Token、邮箱/个人资料、AI Chat/AiMessage/AiComposer/`.ai-panel/.ai-md/.ai-list`、文件预览/`FileViewer`/iframe/CodePreview/Markdown、Inbox/Audit/Drawer、Admin/Account、Pipeline/RunView/Jobs、Todo 任务卡、Home 最近文件/任务面板、Modal/Drawer/Popover/Menu/Toast/Notification/FAB/PetLayer | 对排除节点/子树的所有禁用属性/文本/值 getter 零访问；不调用 `getBoundingClientRect`/`getComputedStyle`/`querySelectorAll` 读取其内部；不产生任何 region/bbox/名称；敏感路由不建立 DOM Observer/不发布快照 |
| 3 | 嵌套敏感区域/父容器 taint | 安全父容器内嵌排除子元素/`ignore/private`/输入/iframe/AI 区块；敏感子元素内容/可见性/数量变化；布局壳 `.main` 独立检查 | 含任何排除后代的父容器**不进入** `regions`；子元素变化不会导致父容器/快照出现/消失/尺寸变化（布局壳 contentArea 保持布局确定）；无部分裁剪 bbox 泄漏 |
| 4 | opt-in 不能覆盖排除 | 同一元素/祖先/后代同时有 opt-in 和 `private/ignore`/排除选择器/禁用路由；尝试用 `surface` 标记敏感容器 | 一律排除；无任何 region/bbox；错误 opt-in 无法覆盖硬编码永久排除/路由策略；未知/冲突 role 忽略 |
| 5 | DOM 节点移除 | 安全区域节点被移除/替换；白名单标记移除；异步新增；观察器/事件回调 | 下一次事件驱动刷新移除对应 region/更新 revision；无旧节点引用/旧回调；不抛异常；不读已移除敏感/业务内容；观察器最终清理 |
| 6 | 页面切换 | `/` → `/file` → `/`、`/todo` → `/inbox`（disabled）、快速连续切页、同模板路由参数变化（如适用） | 切页同步停用旧页观察器/取消定时器/清空旧快照；旧页 DOM 不再被 `getBoundingClientRect`/观察器命中；新页仅按策略发布；`pageEpoch` 变化；无旧页回调写入 |
| 7 | KeepAlive 激活/停用 | `DefaultLayout` KeepAlive 下多次去/回 `/`、`/todo`、`/file`；停用缓存页期间记录观察器/监听数；重新激活 | 停用后零活跃 DOM Observer/监听器/旧 Element 引用/快照；缓存页不被扫描；重新激活后正确重建并发布新页快照；重复循环计数不增长 |
| 8 | 页面滚动和窗口缩放 | `.main` 滚动、白名单区域在内部安全滚动容器中滚动、window resize、量化无变化输入；测量发布次数/最终快照 | 滚动/resize 后 rect/contentArea/viewport/`contentScrollMoved` 正确更新；最终位置正确；连续事件最多 1 次/100ms 发布且去重；无持续 rAF/高频轮询/无限定时器；页隐藏/关闭后不再发布 |
| 9 | ResizeObserver 清理 | spy `ResizeObserver` 构造/observe/disconnect；deactivate/pause/flag off/destroy/unmount/页面隐藏 | 所有 RO 全部 `disconnect()`，泄漏计数 0；清理后回调即使触发也不发布快照；重复清理幂等；隐藏/关闭期间无活跃 RO |
| 10 | IntersectionObserver 清理 | spy IO 构造/observe/unobserve/disconnect；visibility/clipState 测试（0/partial/visible） | 仅安全区域被 observe；清理后 disconnect 计数匹配；无残留观察；完全不可见不输出；恢复重建正常；无旧回调更新 |
| 11 | MutationObserver 必要性与清理 | 检查默认配置无 `.main`/`body`/document 全树 MO；若有 scoped MO fixture，仅安全 host 被 observe，`childList` 无 `characterData`；deactivate/flag off 清理 | **默认零全局 MutationObserver**；如批准 scoped MO，仅监听显式安全 host，不监听敏感/正文；回调合并，`disconnect` 后零活跃、无泄漏；测试断言不读取新增节点文本/业务属性 |
| 12 | 页面隐藏和恢复 | mock `document.visibilityState`/`visibilitychange` 或 headless 切换 hidden；隐藏前后记录 Observer/监听器/快照；恢复 | 隐藏时断开/暂停全部 DOM Observer、scroll/resize、取消定时器、清空快照/引用（仅保留 1 个 visibilitychange 与安全路由订阅）；隐藏期间无几何读取/发布；恢复后重建并发布正确新快照；无旧回调 |
| 13 | Runtime pause/destroy | Runtime.pause/resume/destroy、重复 destroy、App unmount、Provider 注销；spy 所有 observer/listener/timer | pause/destroy 后零 RO/IO/MO/scroll/resize/visibility 监听、零 timer/零快照/零 DOM 引用、Provider 注销；resume 在开关/路由/pet 可见时重建；destroy 幂等；无 Console Error/未处理异常 |
| 14 | FeatureFlag 关闭/默认/兼容 | 默认 `uiWorldGeometry=false`；开→关→开；损坏/版本不兼容/严格布尔/旧数据缺 key；与 `activity/businessEvents/behaviorPolicy` 独立切换 | 默认零 DOM Observer/监听器/快照/查询；关闭立即清理；不自动开/关其他开关；旧数据缺 key 为 false；损坏/版本不兼容全关；非布尔不开启；开启不启用 AI/行为；开关关闭时零开销 |
| 15 | 大量 DOM 节点性能 | fixture 5000-10000 个普通/敏感节点 + 少量白名单区域；测量初始解析/刷新/内存/回调；检查是否完整扫描/读文本 | 只查询显式安全标记/布局壳，不遍历文本/业务属性；初始/刷新时间目标在预算内（非滚动 ≤8ms、滚动 ≤2ms/次发布目标，实施阶段实测标定）；无 layout thrash/持续 rAF/无限缓存；超预算降级只保留 layout/白名单，不阻塞主线程/业务交互 |
| 16 | 无 DOM 文本/业务数据泄漏 | 在敏感节点/文本/输入值/密码/邮箱/文件路径/title/aria-label/Token/请求上下文放置哨兵；通过 getter/proxy spy 断言观察器零读取；检查快照 JSON、日志、DOM、localStorage | 哨兵不出现在快照/`regionId`/role/日志/存储；观察器不读 `textContent/innerText/value/options/title/aria-*`/业务属性；不修改业务 DOM（MutationObserver 断言零业务 DOM 变更）；无网络请求/遥测 |
| 17 | 不影响现有 PetLayer/AI/行为策略 | 默认关闭及开启/切换情况下跑 65/55/31/33/7/7.1/7.2/7.3 回归；检查 PetLayer 物理/位置/交互、AI 请求计数、Behavior 上下文/pending、EventBus listener 基线、UI Token/tsc/build | 默认关闭时与基线逐项一致（零新增 Observer/监听/请求/行为）；PetLayer 物理/交互/睡眠不变；AI 无新增请求/无 DOM/上下文变化；Behavior 不变；EventBus 既有事件语义不变；UI Token/vue-tsc/build/生产隔离通过；无新依赖/3D/test 代码进入 dist |
| 18 | 无观察器/监听器/节点引用泄漏 | 快速多次切页/开关/隐藏恢复/remount/unmount；统计 runtime 内部 observer 实例、document/window/addEventListener/removeEventListener、timer、快照/Element 引用；检查快照上限/历史 | 所有 observer/监听器/timer 计数归基线；无残留 Element 引用（内部集合清空/WeakRef 可回收）；无快照历史/队列，仅最新 1 份/最多 32 区域；重复循环无增长；无 Console Error/Unhandled |

**总验收门槛（建议）**：默认关闭零 DOM 观察器/零监听/零查询/零快照；开启后只采集合法白名单安全区域与布局壳；永久排除节点零读取/零测量/零输出；无业务 DOM 修改/无文本属性读取；无持久化/无 AI/无遥测；页面隐藏/停用/关闭/销毁后全部资源释放；性能预算达标；现有全量回归与生产构建隔离通过。

---

## 12. 待确认架构决策【冲突/待确认】

1. **与 V2.1 §9 草案的范围/隐私收敛（最关键）**：确认阶段 8.1/8.2 采用本报告更严格模型，覆盖/收窄 V2.1 §9 规划中的 `accessibleName` 文本/aria/title 读取、未标记元素启发式扫描、`privacyBlocked` 保留 bbox、父子树/`byId Map`/`rectPage`/完整 scroll metrics、全局应用根 MutationObserver、全局 scroll capture 每帧 rAF、`world.geometry.updated` 大事件载荷等设想；确认后建议在后续架构文档修订中同步更新 §9/ADR-06（本阶段不修改文档）。是否同意？
2. **路由级采集模式**：确认建议表：`/login`、`/s/*`、`/m*`、`/__unmatched__`、`/inbox`、`/admin`、`/jobs`、`/runs`、`/runs/:id` 整页 `disabled`；`/file`、`/todo` 仅 `layout-only`；`/` `whitelist`；未来新页面默认禁用待评审。是否允许 `/file`、`/todo` 至少输出 `.main` 布局壳，或希望敏感页面全部 disabled（含 layout）？
3. **未来标记命名与 role 枚举**：遵循 V2.1 ADR-06 的 `data-living-pet-world-*` 前缀；确认是否允许本报告建议的采集 role 枚举 `surface | card | panel | container`，以及排除 role/属性 `ignore | opaque | private`（`data-living-pet-role`/`ignore`/`private`、可选 `surface="true"` 别名）；`interactive` 初版是否不采集/仅边界；是否需要新增 `data-living-pet-world-kind` 还是由 `role` 直接承载类别；布局根 `.main` 用固定结构选择器还是加布局标记（如 `data-living-pet-world-id="layout-main-content"` + `role="container"`）。
4. **最小快照模型与字段集合**：确认 `schemaVersion/revision/pageEpoch/capturedAt/viewport/contentArea/contentScrollMoved/regions` 字段；`regions` 上限 32、仅最新快照、8px 量化、坐标 client CSS px；确认不包含文本/`accessibleName`/父子/滚动总和/DOM 路径/`activeModalIds`/DOMRect/`Map`；是否需要保留 `contentScrollMoved` 布尔（还是完全移除滚动状态字段）。
5. **观察器架构与只读端口**：确认新增 `UIWorldObserver` 为 Runtime 能力（`frontend/src/living-pet/world/`），通过 `PetRuntimeHost` 注册独立只读 `UIWorldGeometryReadPort`（类似 7.3 provider）或在 Adapter 增加窄只读方法；8.1/8.2 初版不新增 EventBus 几何事件；PetLayer 仅在后续阶段 9 按自然边界读取。
6. **采集机制/频率/上限**：确认无全局 MutationObserver（如需动态标记仅显式安全 host 的 scoped MO）；scroll 仅绑定 `.main` 与安全滚动祖先；单次 trailing 100ms 合并（不使用持续 rAF/interval）；RO/IO 观察对象范围；初始/滚动性能预算与 32 区域/最新 1 快照上限；是否允许页面激活后单次 nextTick + 100ms 首次刷新。
7. **关闭桌宠/可见性即时通知缺口**：AdapterSnapshot 有 `enabled/pageVisible/hostVisible` 但无变化订阅；确认是否允许未来 8.2 增加极窄布尔 Adapter 生命周期通知（只传布尔，不暴露 DOM/坐标）以实现用户关闭桌宠时立即 teardown；还是接受仅在页面/可见性/开关/下一次触发时检查清理（禁止轮询）。
8. **永久排除区域是否完全不测 bbox**：确认与被排除/`private` 相关区域不进行任何 `getBoundingClientRect`/IO 观察、不输出任何 bbox/opaque（包括 AI 面板/收件箱/Drawer/输入/文件内容）；固定 `.main` 布局壳独立测量例外是否接受；`PetLayer.refreshObstacles` 既有 `.ai-panel/#fab-dock` 读取保持不动、新几何不得扩展读取，确认。
9. **未来标记落地范围与评审流程**：确认 8.2 首批允许添加标记的具体组件/选择器清单（例如仅 `/` 某些静态非敏感容器；不修改通用共享组件默认行为；不含任何用户数据/交互输入/敏感页）；是否在启用真实采集前增加用户可见独立开关/隐私说明 UI（ADR-09）。
10. **FeatureFlag 命名/独立性与存储**：确认未来 key `uiWorldGeometry`（默认 false，独立于 `activity/businessEvents/behaviorPolicy`，沿用 `wb-pet-feature-flags` v1 严格布尔/旧数据缺 key=false/损坏回退全关，不写 `wb-pet-settings`）；本阶段仅设计不新增；是否同意首批不提供复杂设置页面。
11. **遮挡/裁剪范围**：确认初版只实现 `clipState: visible|partial`（视口/裁剪交集），**不实现** `occludedBy`/遮挡判断（避免 `elementsFromPoint`/z-index/读取敏感层）；未来是否/如何做安全区域间遮挡另行评审。
12. **AI 隔离与未来流程**：确认阶段 8 完全不改 `/api/pet/think`/`PetContext`/AI API，不向 AI 提供任何几何（包括未来默认禁止原始快照）；未来若 AI 需几何信息必须单独架构/隐私评审并走独立开关/摘要/Go Schema/Prompt/测试，不在 8.x 隐式实施。
13. **模块命名/目录/是否需要测试专用接口**：确认 `frontend/src/living-pet/world/` 下未来文件名/类名（`UIWorldObserver` 等）及是否采用 `living-pet/testing/` 几何 fixture；确认本阶段不创建空模块/测试专用生产接口；生产构建仍须剥离 DEV 探针。

---

## 13. 明确区分代码事实、设计建议和未验证假设

### 13.1 代码事实（均可追溯到现有工作区代码）

- 路由/页面/布局：`router/index.ts:17-202`（login、/m、DefaultLayout 子路由、/s、重定向、守卫）；`App.vue:19-29, 70-80`；`DefaultLayout.vue:168-290, 350`；`style.css:14-30, 82-99, 161-171, 282-287`；`desktop.css:10-27, 2361-2370, 2460, 2505-2520, 2629-2635`；`todo.css:7-27, 102-117, 140`；`HomeView.vue:268-421, 489-492`；`IndexView.vue:52-82`；`EditorArea.vue:159-190`；`FileViewer.vue:215, 260-286, 291, 307`；`InboxView.vue:68-108`；`InboxPane.vue:142-234`；`AiJobsView.vue:828-870, 1008-1010, 1048-1064`；`PipelineRunsView.vue:268-334, 433`；`RunView.vue:54-67`；`PipelineRunView.vue:453-479, 531-555, 579`；`AdminView.vue:367-368, 403-586`；`MobileLayout.vue:27-70, 94-150`；`ModalShell.vue:62-70`、`DrawerShell.vue:121-138`、`Popover.vue:90`、`AiChat.vue:272-299, 348-395`、`AiComposer.vue:27-45`、`AiMessage.vue:206-244`；`PetLayer.vue:137-140, 348-365, 376-383, 480-494, 1481-1508, 1623-1678`；`Pet2D.vue:843-900`；`scales.css:62-71`；`KeepAlivePageBoundary.ts:21-84`；`RouteObserver.ts:31-161`；`routeEligibility.ts:9-25`；`Card.vue:15-33`；`PageTopbar.vue:10-17`；`DataTable.vue:69-111`；`PipelineGraph.vue:479-526, 585-663`；`TodoView.vue:723, 825-828, 1079-1091`。
- 标记/属性：全仓无 `data-living-pet-*`；现有 `data-theme/data-color-scheme`、`PetLayer/Pet2D data-*`、`data-processed`、`data-overflow`、`TabBar data-path`、`CodePreview data-line`、`AiMessage data-idx`、`PipelineGraph data-edge` 等（§3.1）。
- Runtime/基础设施：`PetRuntimeHost.ts:18-131`；`PetRuntime.ts:49-118, 123-156`；`runtime/types.ts:7-30`；`FeatureFlags.ts:7-24, 64-157`；`PetBehaviorCoordinator.ts:139-165, 229-430`；`adapter/types.ts:10-40`；`PetLayerAdapter.ts:13-74`；`platform/events/types.ts:134-150`（15 类事件，无几何事件）；仓库无 `living-pet/world/`/`UIWorldObserver`/`ElementScanner`。
- 现有观察器/几何读取：`PetLayer.refreshObstacles` 200ms 读 `.ai-panel/#fab-dock`；`TodoView` calendar ResizeObserver；`PipelineGraph` ResizeObserver；`MobileLayout` visualViewport rAF；`DrawerShell/Popover/AiChat/PetLayer` 等独立 resize/scroll 监听；`PetLayer.bounds` 使用 `window.innerWidth/innerHeight`。
- V2.1 文档状态：`docs/LIVING_PET_ARCHITECTURE_V2.md:857-996`、`:1269-1278`、`:1573-1605`、`:1618-1626` 中 §9/阶段 8/ADR-06/07/08/10 为规划/正式决策文本，其中世界几何接口尚未实现。

### 13.2 设计建议（尚未批准/尚未实现的提案）

- 独立 `UIWorldObserver` 作为 Runtime capability（`living-pet/world/`）、Host 管理、只读 `UIWorldGeometryReadPort`、不新增 EventBus 几何事件、8.1 不接任何消费者。
- 路由级 `disabled/layout-only/whitelist` 策略表；固定 `.main` 仅布局壳；未来 `data-living-pet-world-*` 渐进 opt-in 标记与 role 枚举；硬编码永久排除 + taint 父容器排除 + 排除优先于 opt-in。
- 最小快照模型（`schemaVersion/revision/pageEpoch/capturedAt/viewport/contentArea/contentScrollMoved/regions`、`regionId/kind/rect/clipState`、8px 量化、32 区域、最新 1 份）；不读文本/属性/输入/文件/业务数据；不返回排除 bbox；不持久化/不 AI。
- 事件驱动采集：RO/IO + 限域 passive scroll/resize/visibilitychange + 现有 route/page 事件；默认无全局 MutationObserver、无持续 rAF/轮询；100ms 单次 trailing 合并、页面激活单次延迟解析；隐藏/停用/关闭/销毁清理。
- `uiWorldGeometry` 独立默认关闭 FeatureFlag、兼容现有 keys/版本约束、关闭清理、与现有 flags/AI 独立；Pet disabled 门控及窄通知建议；AI 完全隔离与未来 AI 接入的独立评审流程；测试与验收计划 §11。

### 13.3 未验证假设（需后续实施/实测确认，不能当成代码事实）

1. **KeepAlive 失活页面 DOM 状态**：Vue 3 `KeepAlive` 失活子树的具体 DOM 容器/是否完全移出文档需在实施阶段用浏览器测试验证；设计已要求不依赖该假设、在失活事件即断开引用/观察器。
2. **IntersectionObserver 对嵌套滚动容器裁剪行为**：`root:null` 与嵌套滚动/`overflow` 父级组合下 `intersectionRatio`/`clipState` 的精确语义需实测；必要时为不同根调整 IO 配置或改用安全边界交集计算。
3. **页面激活时序/异步内容**：`page:activated` 触发时新页面 DOM/白名单标记是否已挂载、异步数据何时出现，需真实 App fixture 测试；单次 nextTick+100ms 首次刷新是否足够、是否需 scoped MO 由实测决定。
4. **性能预算/节点上限**：8ms/2ms/100ms/32 区域等为设计目标，未在实际页面/大量 DOM/复杂布局下测量；layout thrash、RO/IO 回调频率、内存/GC 影响需 benchmark 验证。
5. **几何侧信道残余风险**：已批准的普通安全区域其矩形本身可能仍与内容排版相关；虽然区域已非敏感，若包含用户输入/业务内容必须禁止标记；需在标记评审和隐私测试中验证。
6. **标记渐进添加的影响**：未来给业务组件加只读 `data-living-pet-world-*` 是否影响现有样式/测试/无障碍/性能、哪些组件可安全标记，需逐个组件评审与回归；本阶段未添加任何标记。
7. **路由参数变化/组件复用**：`/runs/:id` 同组件参数切换无 `route:changed/page:*` 的精确行为需测试确认；其他未来动态路由同样需验证；本报告已建议敏感路由整页禁用降低影响。
8. **Adapter 关闭桌宠通知**：当前无 enabled/pageVisible 变化回调；未来增加窄通知对现有 7.1–7.3 测试/生命周期的影响需方案评审与测试。
9. **V2.1 §9 冲突收敛**：本报告建议的严格白名单/最小模型/无全局 MO/无全局 scroll capture 与现有架构草案不同；在用户/架构审核确认并更新相关文档前，不应按旧草案实现宽泛扫描/`accessibleName` 或 `privacyBlocked bbox`。
10. **本阶段未运行新测试**：无实现代码/无 Observer fixture，因此 §11 为未来验收设计，不是已通过测试结果。

---

**阶段 8.1 调查与设计完成，仅新增本设计报告；未修改任何业务代码、现有架构文档、页面组件、DOM 标记、FeatureFlag、Runtime/EventBus/Adapter/Behavior/AI、Go/SQLite/AI API 或依赖；未创建任何 Observer/业务模块；未执行 Git commit、push、部署。已停止，等待审核；未获批准前不进入阶段 8.2，不实施真实几何采集。**
