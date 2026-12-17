# Living Pet 阶段 8.2 实施报告：UI 世界几何观察器最小实现

> 日期：2026-12-16  
> 状态：阶段 8.2 最小实现、独立测试、既有回归、TypeScript 检查与生产构建已完成；已完成 8.2-R1 修复、最终自审与独立验收审查；**阶段 8.2 于 2026-12-17 正式验收通过（含 8.2-R1）**。未自行进入阶段 8.3 实施或阶段 9；未执行 Git commit、push、部署。  
> 归档说明：本报告保留阶段 8.2 首次实现时的记录与当时遗留风险；其中“关闭桌宠门控未依赖 settings.enabled”已在 8.2-R1 修复，最终修复/自审/独立验收结论及保留 UNKNOWN/风险见 `frontend/src/pet2d/docs/STAGE8_2_R1_FIX_REPORT.md` 与 `frontend/src/pet2d/docs/STAGE8_3_DESIGN_PREP_REPORT.md`；阶段 8.3 已正式决策为方案 C（`DEFERRED / NOT IMPLEMENTED`，不新增几何消费者桥接层，保留现有 UIWorldObserver），见 `frontend/src/pet2d/docs/STAGE8_3_ARCHITECTURE_DECISION.md`。  
> 依据：`docs/LIVING_PET_ARCHITECTURE_V2.md`、`frontend/src/pet2d/docs/STAGE8_1_DESIGN_REPORT.md`、阶段 7.1/7.2/7.3 实现与报告。  
> 标注约定：**【代码事实】**=当前代码/实际执行可验证；**【测试结果】**=本次实际运行输出；**【设计说明】**=实现选择/解释/待评审事项。

---

## 1. 实际修改文件清单

### 1.1 实施前置检查结论【代码事实】

- 已阅读 `docs/LIVING_PET_ARCHITECTURE_V2.md`（§9、§13 阶段 8/9、§18 ADR-06/07/08/09/10）、`frontend/src/pet2d/docs/STAGE8_1_DESIGN_REPORT.md`（存在，667 行）、`FeatureFlags.ts`、`PetRuntimeHost.ts`、`PetRuntime.ts`、`RouteObserver.ts`、`DefaultLayout.vue`、`App.vue`。
- 核对结果：
  - 8.1 设计与当前代码一致：阶段 7.1–7.3 基础设施存在（EventBus 15 类事件、Runtime 能力接口、RouteObserver 安全路由模板、Adapter 窄接口、Behavior 能力）；没有 `living-pet/world/` 模块；仓库无 `data-living-pet-*` 标记。
  - `PetRuntime` 已有 `PetRuntimeCapability { sync/pause/dispose }` 及 `syncCapabilities/pauseCapabilities/disposeCapabilities`（`PetRuntime.ts`、`runtime/types.ts`），**无需修改 `PetRuntime`**；仅需在 `PetRuntimeHost` 创建并挂载新能力即可满足生命周期管理。
  - `RouteObserver.sanitizeRouteDescriptor` 输出脱敏路由模板（如 `/runs/:id`、`/s/:token`），不读取 query/params 实际值，可直接用于路由策略。
  - 现有 `FeatureFlags` 为 `wb-pet-feature-flags` v1、严格布尔/损坏回退全关逻辑，可增量追加独立 key。
- 实施前准备修改/新增的文件与最终一致：新增 `living-pet/world/` 4 个源码文件；最小修改 `FeatureFlags`、`platform/events/types.ts`（FeatureKey 联合类型/事件守卫用的 key 列表）、`PetRuntimeHost`、`DefaultLayout`/`HomeView` 少量安全标记、`App.vue` 既有 DEV 探针；新增测试脚本与本报告。

### 1.2 实际新增文件

| 文件 | 行数 | 说明 |
|---|---:|---|
| `frontend/src/living-pet/world/UIWorldObserver.ts` | 893 | `UIWorldObserver` 最小实现（Runtime capability + 只读端口 + 安全诊断） |
| `frontend/src/living-pet/world/UIWorldPolicy.ts` | 254 | 路由策略、白名单标记解析、永久排除/taint、量化/裁剪纯函数 |
| `frontend/src/living-pet/world/UIWorldRegion.ts` | 35 | 区域/矩形/裁剪状态类型、角色枚举、8px 步长与 32 区域上限常量 |
| `frontend/src/living-pet/world/UIWorldSnapshot.ts` | 64 | 严格最小快照类型、只读端口接口、深冻结纯数据工具 |
| `frontend/src/pet2d/docs/STAGE8_2_IMPLEMENTATION_REPORT.md` | — | 本实施报告 |

### 1.3 实际修改文件（最小修改）

| 文件 | 实际修改内容 |
|---|---|
| `frontend/src/platform/events/types.ts` | 仅在 `PET_FEATURE_KEYS` 追加 `uiWorldGeometry`（不改 15 类事件名称/载荷/语义；`runtime:feature-changed` 守卫通过 key 列表接受新开关） |
| `frontend/src/living-pet/runtime/FeatureFlags.ts` | `DEFAULT_PET_FEATURE_FLAGS.flags` 与 `createDefaultFlags()` 追加 `uiWorldGeometry: false`；沿用既有版本/严格布尔/损坏回退/持久化逻辑 |
| `frontend/src/living-pet/runtime/PetRuntimeHost.ts` | 创建 `UIWorldObserver` 并加入 Runtime capabilities（`[behavior, activity, business, world]`）；Host 暴露 `world`；销毁时随 `runtime.destroy()` 统一 dispose；未添加任何写入/控制接口 |
| `frontend/src/layouts/DefaultLayout.vue` | `.main` 增加 `<div class="main" data-living-pet-world-id="layout-main-content" data-living-pet-role="container">` 及中文说明注释（仅布局壳边界标记，视觉/行为/子内容不变） |
| `frontend/src/views/HomeView.vue` | `.orb` 增加 `data-living-pet-world-id="home-hero-orb" data-living-pet-role="surface"` 及中文说明注释（已核对该节点为空装饰 `<div class="orb"></div>`，无文本/子节点/交互） |
| `frontend/src/App.vue` | 仅在既有 `import.meta.env.DEV` 探针中增加 `getWorld`/`getWorldSnapshot` 诊断；生产构建已剥离 |

### 1.4 测试脚本（仓库外 `/tmp/`，未入库）

- 新增：`/tmp/pet8_2_core_test.js`、`/tmp/run_pet8_2_core_test.py`、`/tmp/test_pet8_2_ui.py`。
- 既有外部测试脚本最小兼容更新（仅因新增独立 `uiWorldGeometry` key 更新硬编码 key 列表/默认 flags/持久化 JSON 期望）：`/tmp/pet7_2_core_test.js`、`/tmp/test_pet7_2_ui.py`、`/tmp/pet7_3_core_test.js`、`/tmp/test_pet7_3_ui.py`；未删除/跳过/弱化任何既有行为断言，通过总数保持 83/29、91/20。

---

## 2. 模块结构与职责【设计说明 + 代码事实】

| 模块 | 职责 | 明确不负责 |
|---|---|---|
| `UIWorldRegion.ts` | 定义安全采集角色 `surface/card/panel/container`、`UIWorldRegion`/`UIWorldRect` 纯类型、布局 ID、8px 步长、32 区域上限 | 不包含 DOM/文本/业务属性/父子关系 |
| `UIWorldSnapshot.ts` | 定义严格最小 `UIWorldSnapshot` 字段、`UIWorldGeometryReadPort` 只读接口；`freezeUIWorldSnapshot` 深冻结纯数据快照 | 不保存 DOM 节点/DOMRect/Map/历史；不持久化 |
| `UIWorldPolicy.ts` | `resolveUIWorldRouteMode`（复用 `isEligibleLivingPetRoute`）、`parseUIWorldMarker`、`isPermanentlyExcludedElement` 永久排除/taint、8px 量化/裁剪工具 | 不测量 DOM 几何、不创建观察器/监听器、不写 DOM |
| `UIWorldObserver.ts` | Runtime capability：按开关/Runtime/路由/页面/可见性管理事件订阅、ResizeObserver/IntersectionObserver、限域 passive scroll/resize/visibilitychange、100ms 合并节流、解析布局根与白名单区域、输出最新冻结快照、安全诊断 | 不控制 PetLayer/Pet2D/坐标/物理/动画；不修改 DOM；不广播几何 EventBus 事件；不调用 AI/IntentExecutor；不接入任何消费者；不写日志/存储/遥测 |
| `PetRuntimeHost.ts` | 单例创建 `UIWorldObserver`、加入 capability 列表、Host 暴露只读世界能力；销毁通过现有 Runtime dispose 清理 | 不读取 DOM、不直接调度 Observer 刷新 |
| `FeatureFlags.ts` / `platform/events/types.ts` | 新增独立 `uiWorldGeometry` 默认 `false`，复用既有 v1 存储/严格布尔/损坏回退；扩展 FeatureKey 类型/校验列表 | 不改 `activity`/`businessEvents`/`behaviorPolicy` 语义；不改 EventBus 15 类事件语义 |
| `DefaultLayout.vue` / `HomeView.vue` | 仅增加两个经过人工核对的安全标记：布局壳 `.main`、首页纯装饰 `.orb` | 不新增 UI 布局/交互/业务数据标记，不改视觉与业务逻辑 |
| `App.vue` | 仅在既有 DEV 块追加 world 诊断读取（测试用） | 生产剥离；不向 AI/日志/存储暴露 |

**调用关系**：`PetRuntimeHost` 创建 `UIWorldObserver`（传 `events/flags/getRoute/getRuntimeState`）→ `PetRuntime` 在 start/resume/feature-changed 调用 `sync()`、pause 调用 `pause()`、destroy 调用 `dispose()`；Observer 订阅现有 `route:changed/page:activated/page:deactivated`，按策略直接操作当前活动安全 DOM；对外仅提供 `getSnapshot(): UIWorldSnapshot | null`（深冻结）与 `getRevision()`，RuntimeHost 暴露 `host.world`，**本阶段没有任何消费者调用快照**。

---

## 3. 快照数据结构【代码事实】

```ts
// frontend/src/living-pet/world/UIWorldSnapshot.ts / UIWorldRegion.ts
interface UIWorldSnapshot {
  schemaVersion: number // 1
  revision: number // 仅进程内单调递增
  pageEpoch: number // 页面激活纪元，切换页面/重新激活递增
  capturedAt: number // 采集时间戳（默认 now()/Date.now）
  viewport: { width: number; height: number } // client CSS px（window.innerWidth/innerHeight）
  contentArea: { x: number; y: number; width: number; height: number } | null // .main 布局边界，裁剪到视口并 8px 量化
  contentScrollMoved: boolean // 仅布局滚动根 scrollTop>0 或 scrollLeft>0 的布尔值
  regions: UIWorldRegion[] // 仅白名单安全可见/部分可见区域，最多 32
}
interface UIWorldRegion {
  regionId: string // 仅静态 data-living-pet-world-id safe slug；非 route/文本/业务 ID
  kind: string // surface | card | panel | container
  rect: { x: number; y: number; width: number; height: number } // 8px 向下量化、裁剪后纯数字
  clipState: string // visible | partial
}
```

实现约束【代码事实】：

- **字段精确最小**：快照顶层仅上述 8 个字段；区域仅 4 个字段；矩形仅 4 个数字；无 `accessibleName/aria/title/text/role 文本/DOM 节点/DOMRect/parentId/childIds/DOM path/URL/query/params/scrollTop/scrollHeight/历史队列`。
- **纯数据脱离 DOM**：所有值为 number/string/boolean/纯对象/纯数组；`freezeUIWorldSnapshot` 对快照、`viewport`、`contentArea`、`regions` 数组、每个 region/rect 深冻结；`getSnapshot()` 只返回当前快照；外部尝试修改冻结对象不会影响内部快照（测试验证）。
- **只保留最新一份**：仅 `snapshot: UIWorldSnapshot | null` 单字段；无快照数组/历史/事件队列；`revision` 每次发布递增；`getSnapshot()` 始终返回最新一份。
- **量化与裁剪**：`contentArea`/`regions[].rect` 使用 `floor(value / 8) * 8`；宽高不足 8px 不输出；区域原始矩形先与布局根可见矩形（裁剪到视口）求交，再量化；`visible` = 未越界且 IO 比例 ≥0.999，`partial` = 有裁剪/IO 部分可见；完全不可见或被裁剪掉不入数组。
- **坐标系统一**：viewport/client CSS px，与 `PetLayer.bounds()` 使用的 `window.innerWidth/innerHeight` 一致（`PetLayer.vue:376-383`）；无 page 坐标/DPR/视觉视口缩放（移动端 `/m/*` 禁用）。

---

## 4. 白名单及永久排除机制【代码事实 + 设计说明】

### 4.1 显式白名单

- **布局壳**：`DefaultLayout.vue:279` `.main` 带 `data-living-pet-world-id="layout-main-content"` + `data-living-pet-role="container"`；Observer 通过该标记定位布局根（回退兼容 `.d-shell > .d-body > .main` / `.main` 结构选择器），仅测量其自身矩形作为 `contentArea`，**不将它加入 `regions`**。
- **普通安全区域**：仅在活动页面布局根内查询 `[data-living-pet-world-id]`，只读取 `data-living-pet-world-id`、`data-living-pet-role`（及可选 `data-living-pet-surface="true"` 别名）固定安全标记属性；合法 ID 正则 `^[a-z0-9][a-z0-9-]{0,31}$`，保留 `layout-main-content` 不作为区域 ID；role 仅允许 `surface/card/panel/container`；缺失/非法/重复 ID/未知 role 一律排除；区域按文档顺序最多取 32 个。
- **当前仅新增两个标记**：
  - `.main` 布局壳（`layout-main-content`，布局边界，非内容）；
  - HomeView `.orb`（`home-hero-orb`，`surface`，已核对为空装饰 `<div class="orb"></div>`，无文本/子节点/交互；不包含任何用户/文件/任务/账号数据）。页面其余元素均未标记，因此默认不采集。

### 4.2 永久排除与 taint 规则（实现细节）

`UIWorldPolicy.ts` 中硬编码 `PERMANENT_EXCLUDE_SELECTOR`，顺序与优先级：

1. **排除优先于任何白名单标记**：`parseUIWorldMarker` 对每个标记元素**先**调用 `isPermanentlyExcludedElement`（检查自身/祖先/后代是否命中永久排除选择器）；命中即返回 `null`，**不读取其白名单属性，不调用 `getBoundingClientRect`/`getComputedStyle`，不读取文本/value**。
2. 永久排除覆盖：
   - 所有 `input/textarea/select/option/button/a/summary`、`[contenteditable]`、`[tabindex]`、`[onclick]/[onmousedown]/[onpointerdown]`、`[draggable="true"]`、交互 ARIA 角色（button/link/tab/menuitem/switch/checkbox/radio/textbox/combobox/listbox/option/slider/spinbutton/searchbox）；
   - 显式排除标记 `data-living-pet-ignore`、`data-living-pet-private`、`data-living-pet-role="ignore|opaque|private|interactive"`；
   - 业务/内部内容定位属性存在性 `[data-path]/[data-line]/[data-idx]/[data-edge]`（不读取属性值）；
   - AI 聊天/输入/面板 `.ai-panel/.ai-rail/.ai-list/.ai-msg/.ai-md/.ai-composer-area/.ai-input/.ai-dock-item/.ai-fab`；
   - 文件预览/编辑器/代码/Markdown/Tab/侧栏 `.editor-area/.file-viewer/.md-panel/.md-panel-body/.md-editor/.md-split/.sidebar/.sidebar-body/.tab-bar/.tab-bar-row`；
   - 收件箱/审计/Drawer `.rec-page/.rec-tabs/.rec-body/.inbox-pane/.inb-*/.drawer*`；
   - 弹层/浮层/通知/Pet `.modal-mask/.modal-shell/.pet-host/.pet-layer/.pet/.pet-menu/.pet-launcher/.fab-dock/.toast/.notification-center`；
   - 管理/任务/Pipeline/首页敏感区域 `.admin-board/.run-view/.run-page/.pipe-board/.pipe-inspector/.pipe-console/.aijobs-page/.runs-page/.jw-page/.ajl-page/.td-board/.td-col/.td-card/.home-bottom/.file-row/.todo-mini/.profile-form/.org-row/.float-pill`；
   - 已知可点击页面控件样式 `.activity-bar/.activity-item/.inbox-wrap/.home-top .search/.home-top .avatar/.hero .prompt/.feature-grid .feature/.home-bottom .more`。
3. **敏感父容器整体排除**：若标记的父容器自身/后代命中任意永久排除项（例如含 `<input>`、`<button>`、`.ai-list`、`.modal-mask` 等），整块父容器不进入快照（`element.querySelector(EXCLUDE_SELECTOR)` taint 检查），不做“只跳过敏感子元素继续测父容器”的部分采集；排除元素零几何读取、零 bbox 输出。
4. **永不命中/冲突默认排除**：选择器异常、未知 role、重复 ID、`data-living-pet-private` 与白名单共存、路由 disabled 等一律排除；`opt-in` 无法覆盖。
5. **布局壳例外**：`.main` 作为独立布局边界可输出 `contentArea`，其尺寸由窗口与布局 flex/侧栏决定，不由被排除子内容撑开；布局根不参与区域解析/taint 检查，也不暴露任何子区域数量/文本/bbox。

---

## 5. 路由策略实现【代码事实 + 测试结果】

`resolveUIWorldRouteMode(routePath)` 先复用现有 `isEligibleLivingPetRoute`，再按脱敏路由模板精确匹配：

| 路由模板 | 模式 | 实现结果/验证 |
|---|---|---|
| `/` | `whitelist` | resolver 返回 whitelist；真实 App 采集 `home-hero-orb` |
| `/file`、`/todo` | `layout-only` | resolver 返回 layout-only；Observer 不解析区域标记，`regions=[]`，保留 `contentArea`，不测量页面标记 |
| `/login`、`/s/*`、`/m*`、`/__unmatched__` | `disabled` | `isEligibleLivingPetRoute` + explicit disabled；不建 DOM 观察器/监听/快照，仅保留 1 个安全 `route:changed` EventBus 订阅用于恢复；真实 App `/login` 验证 |
| `/inbox`、`/admin`、`/jobs`、`/runs`、`/runs/:id` | `disabled` | resolver disabled；不读取 DOM/布局，`getSnapshot()=null`；真实 App `/inbox` 验证 |
| 未知路由/参数实际值（如 `/runs/123`、`/unknown`） | `disabled` | 默认禁用；不解析完整 URL/query/params；参数变化后即使没有页面事件，下一次事件驱动刷新也按 `getRoute()` 重新判定并清空旧快照，不复用 |

- 路由策略未读取完整 URL/query/params；仅使用 `RouteObserver` 提供的脱敏 `routePath`（事件载荷中也只取安全 `routePath` 字符串，不读其他字段），`regionId` 仅来自显式标记 slug，不由路由名称/页面文本生成。
- 页面切换/停用/不合格清理：`route:changed` 与 `page:deactivated` 同步执行 `deactivatePage()`（清空快照、断开 RO/IO、移除 scroll/resize/visibility 监听、取消待刷新定时器、清空 Element 引用）；等待 `page:activated` 后再按新路由延迟解析，避免在旧页 DOM 仍存在时测量；`pageEpoch` 每次激活递增。
- 参数变化不假设有页面激活事件：同组件参数变化不会触发 route/page 事件；允许路由 `/`、`/file`、`/todo` 均无动态参数；敏感 `/runs/:id` 整页禁用；无事件直接改路由时，下一次 resize/scroll 等刷新会重新从 `getRoute()` 判定并丢弃旧快照（核心测试验证）。

---

## 6. FeatureFlag 实现【代码事实 + 测试结果】

- `platform/events/types.ts`：`PET_FEATURE_KEYS = ['activity', 'businessEvents', 'behaviorPolicy', 'uiWorldGeometry']`；现有 15 类事件定义未改。
- `FeatureFlags.ts`：`DEFAULT_PET_FEATURE_FLAGS.flags.uiWorldGeometry = false`；`createDefaultFlags()` 包含该 key；严格 `=== true` 读取；缺失/`'true'`/`1`/损坏 JSON/version 2/flags 非对象均回退 `false`（或全关）；旧 v1 数据缺该 key 时仅该 key 为 false，不影响已有 key；持久化格式为 `wb-pet-feature-flags` version 1 新布尔 key；不修改 `wb-pet-settings`；不自动开启 `activity/businessEvents/behaviorPolicy` 或 AI。
- Observer 门控：`uiWorldGeometry === true` 且 `getRuntimeState()==='running'` 才激活；默认关闭时 Observer 不创建 EventBus 订阅、DOM Observer、scroll/resize/visibility 监听、定时器或快照（真实 App 默认诊断全零，EventBus 监听数量保持基线）。
- 开关关闭：Host 发 `runtime:feature-changed` 后 `runtime.syncCapabilities()` 调用 `observer.sync()` → `teardownAll()`：断开 RO/IO、移除全部 scroll/resize/visibility 监听、取消待刷新定时器、清空快照/Element 引用/订阅；重复关闭幂等；再次开启按当前路由/页面重新激活（测试验证）。
- 既有测试更新说明：7.2/7.3 临时测试脚本中硬编码的 FeatureFlags key/默认 JSON 期望追加 `uiWorldGeometry:false`，不涉及任何行为断言删改，7.2（83/29）与 7.3（91/20）仍全部通过。

---

## 7. 采集与节流机制【代码事实】

### 7.1 使用的机制与范围

| 机制 | 实际实现 | 清理位置 |
|---|---|---|
| 现有 EventBus | 仅订阅 `route:changed`、`page:activated`、`page:deactivated`（安全模板）；路由 disabled 时仅保留 `route:changed` 1 个；不新增/不广播几何事件 | flag 关闭、pause、dispose、路由 disabled（移除 page 订阅） |
| `ResizeObserver` | 观察布局根 `.main` 与当前所有通过白名单的安全区域（最多 32 个）；回调仅 `scheduleRefresh()` | `deactivatePage`/隐藏/pause/dispose/flag 关闭：`disconnect()` 并置 null |
| `IntersectionObserver` | 仅审计通过白名单的安全区域（`regions` 非空时创建）；`root:null, rootMargin:'0px', threshold:[0,0.01,1]`；回调仅记录安全区域的 `intersectionRatio` 并请求合并刷新；初始/无 IO 回调前用布局根矩形裁剪计算 `visible/partial`；比例 ≤0 跳过 | 同上：`disconnect()` 并置 null |
| 限域 passive `scroll` | 仅给布局根与每个安全区域到布局根之间的祖先链去重绑定 `addEventListener('scroll', handler, {passive:true})`，不绑定 `document`/`window` scroll，不使用 capture；回调仅 `scheduleRefresh()` | 页面停用/隐藏/pause/flag 关闭/dispose/布局或区域集合变化：`removeEventListener` 全部 |
| 窗口 `resize` | 单个 `window.addEventListener('resize', ..., {passive:true})`（页面活跃可见时）；回调 `scheduleRefresh()` | 页面停用/隐藏/pause/flag 关闭/dispose：remove |
| `visibilitychange` | 页面活跃期间绑定单个 `document.addEventListener('visibilitychange', ..., {passive:true})`；隐藏时断开 RO/IO/scroll/resize/取消定时器/清空快照与 DOM 引用（保留此 1 个监听和 route/page EventBus 以便恢复）；重新可见时重新解析 | 页面停用/路由 disabled/pause/flag 关闭/dispose：remove |
| 定时合并 | `scheduleRefresh()` 仅在无 pending timer 时用一次 `setTimeout(100ms)`；`flush()` 回调时先清空 timer 再生成快照；所有事件（scroll/resize/RO/IO）共享同一 dirty 合并；页面激活也延迟 100ms 执行首次解析 | 停用/隐藏/pause/flag 关闭/dispose：`clearTimeout` 并置 null |
| 未使用 | 无 `MutationObserver`（全局或局部）、无 `requestAnimationFrame`、无 `setInterval`/高频轮询、无轮询队列、无全局 scroll capture、无 DOM API monkeypatch | 源码静态检查与测试验证 |

### 7.2 更新流程

1. 激活/事件（RO/IO/scroll/resize/visibility 恢复）调用 `scheduleRefresh()`；同一 100ms 窗口内只存在 1 个 timer；连续多项事件只产生 1 次 flush。
2. `flush()` 校验 runtime/flag/页面/可见性/当前路由；若路由变化则按新策略禁用或重新激活；否则：
   - 在活动布局根内重新解析显式白名单（仅对非排除标记元素读取固定 marker 属性；校验重复 ID/role/taint）；
   - 仅对通过白名单的区域使用 `getComputedStyle` 检查 `display/visibility`、`getBoundingClientRect()` 读取纯数字矩形；将结果裁剪到布局根可见矩形并 8px 量化；IO ratio 参与 `clipState`；
   - 读取布局根 `.main` 的 `scrollTop/scrollLeft` 仅计算 `contentScrollMoved:boolean`；不输出滚动量/滚动历史；
   - 生成并深冻结最新快照，`revision += 1`；
   - 观察器/滚动监听目标未变化时复用；元素集合变化时先清理旧观察器/监听再重建（无泄漏）。
3. 不进行持续扫描：静止后无 timer、无 rAF、无 DOM 读写；仅在事件驱动下产生一次延迟刷新。

---

## 8. Runtime 生命周期接入【代码事实】

| 状态/触发 | 实际行为 | 测试结果 |
|---|---|---|
| Runtime start + 默认 flag=false | `PetRuntimeHost` 创建 `UIWorldObserver` 并加入 capabilities；`sync()` 发现关闭 → `teardownAll()`；0 EventBus 订阅/0 DOM Observer/0 window/document 监听/0 快照/0 timer | 核心与真实 App 均验证零观察器/零快照 |
| Runtime running + flag=true + 合格路由 | `sync()` 订阅 route/page 事件 + 激活页面（延迟 100ms 解析）；正常采集/刷新 | 通过 |
| Runtime pause | `PetRuntime.pause()` → `world.pause()` → `teardownAll()`：取消 timer、移除全部 EventBus/visibility/scroll/resize 监听、断开 RO/IO、清空快照/Element 引用；后续 resize 不产生快照 | 核心 `runtime_pause_cleans_all_and_stops` + UI 通过 |
| Runtime resume | `PetRuntime.resume()` → `runtime:resumed` → `syncCapabilities()` → `world.sync()` 按当前 flag/路由重新激活并延迟解析 | 核心/UI 通过 |
| Runtime destroy / App unmount | `disposeCapabilities()` → `world.dispose()` 幂等清理；Host 清理既有 subscriptions/provider；EventBus `events.clear()`；之后 `getSnapshot()=null`/诊断 `disposed:true` | 核心 `runtime_destroy_idempotent_full_cleanup` + UI `app_unmount_world_full_cleanup` 通过 |
| 路由切换 / KeepAlive 停用 | `route:changed`/`page:deactivated` 同步清空旧快照、观察器/监听/DOM 引用并取消 timer；`page:activated` 再按新页策略激活；旧页 DOM 不再测量 | 核心/UI 通过 |
| 页面隐藏 | visibilitychange hidden：断开 RO/IO、移除 scroll/resize、取消 timer、清空快照/DOM 引用；保留 1 个 visibility 监听 + route/page EventBus 以恢复；隐藏期间 resize 不产生快照；visible 后重新解析 | 核心/UI 通过 |
| 特性开关关闭 | `teardownAll()` 全清理，EventBus listener 归基线 | 核心/UI 通过 |
| 路由 disabled（login/share/mobile/unmatched/inbox/admin/jobs/runs/runs:id/unknown） | 无 DOM Observer/监听/快照/布局测量；仅保留 1 个安全 `route:changed` EventBus 订阅检测返回 | 核心/UI 通过 |
| `PetRuntime` 修改 | **未修改**：现有通用 capability 生命周期（`syncCapabilities/pauseCapabilities/disposeCapabilities`）已足够；仅在 Host 注入新能力 | 代码事实 |

---

## 9. 隐私隔离验证【测试结果 + 设计说明】

- **永久排除零读取/零 bbox**：核心测试为被排除的标记/未标记敏感节点安装 `getBoundingClientRect`、`getAttribute`、`textContent`、`value` getter/属性 spy，并包装 `window.getComputedStyle`；结果：所有排除节点 `rect/attr/text/value` 读取计数均为 0，`getComputedStyle` 对排除节点调用为 0；排除节点/敏感父容器不进入 `regions`、不输出 bbox。
- **快照无文本/业务数据**：fixture/真实 App 中插入 `SAFE_TEXT_SENTINEL`、`SENSITIVE_FILE_SENTINEL.txt`、`SECRET_DIR_SENTINEL`、`SENSITIVE_TASK_SENTINEL`、`SENSITIVE_NOTE_SENTINEL` 等哨兵；真实 App 页面文本确有 `SENSITIVE` 内容但快照 JSON 完全不含任何哨兵、属性名、DOM 引用或敏感业务字段；快照无 `accessibleName/aria/title/role 文本/input 值/文件内容/错误文本`。
- **快照纯数据/不可变**：`snapshot_no_dom_text_or_sensitive_sentinels`、`snapshot_frozen_immutable_and_latest_only` 验证顶层/嵌套对象 `Object.isFrozen`、外部改写不生效、无 `ownerDocument/nodeType/element` 字段、仅保留最新一份。
- **无 AI 交互**：Observer 源码无 `PetAIController/PetIntentExecutor/HttpPetAIProvider/MockPetAIProvider` 引用；`PetContext` 字段仍仅 `character/environment/interaction/state/version`，不含 `regions/contentArea/regionId`；真实 App 启用 world 后 `__petAI.stats.requests === 0`、`/api/pet/think` 请求为 0；`/api/pet/think`、`PetContext`、Provider、Go/SQLite/AI API 均未修改。
- **无持久化/日志/遥测**：实现无 `console`、无 `localStorage/sessionStorage/indexedDB/fetch`、无数据库/审计/遥测写入；真实 App 验证 `localStorage` 不含 `home-hero-orb`/`contentArea`/`layout-main-content` 等几何内容；仅 FeatureFlags 持久化 `uiWorldGeometry` 布尔开关。
- **DEV 测试探针**：`App.vue` 仅在既有 `import.meta.env.DEV` 块中加 `getWorld`/`getWorldSnapshot`；生产构建 `getWorld:`/`getWorldSnapshot` 均 0 次命中，`__petRuntime`/`__petAI` 0 次。
- **无 DOM 修改/无全局 API monkeypatch**：Observer 只读调用 `querySelectorAll/getAttribute/matches/closest/querySelector/getComputedStyle/getBoundingClientRect/addEventListener/removeEventListener` 及观察器；不写 DOM/属性/样式/滚动/表单；不覆盖/代理任何全局 DOM API。

---

## 10. 测试清单及实际结果【测试结果】

> 所有结果均来自本次实际运行；未执行的测试不列为通过。外部浏览器测试脚本位于 `/tmp/`，使用干净 Chrome + Vite 运行。

### 10.1 阶段 8.2 核心测试（`/tmp/pet8_2_core_test.js`）

运行：`python3 -u /tmp/run_pet8_2_core_test.py 9510 http://127.0.0.1:4022`  
实际结果：**`STAGE8_2_CORE ok= True total= 58 failed= 0`**，`ERRS [] EXCS []`（含末尾 1 项源码占位检查；外部静态扫描另行执行通过）。

覆盖并对应任务书测试项：

| 任务书测试项 | 对应核心测试断言（均通过） |
|---|---|
| 1 FeatureFlag 默认关闭 | `ff_default_uiWorldGeometry_false`、`default_off_zero_observers_subscriptions_snapshot` |
| 2 严格布尔校验 | `ff_uiWorldGeometry_strict_boolean`、`ff_old_v1_missing_uiWorldGeometry_false`、`ff_uiWorldGeometry_corrupt_version_and_independent` |
| 3 未标记元素不被采集 | `tagged_safe_regions_collected_unmarked_not`（未标记元素 rect 读取 0 次、不进入 regions） |
| 4 显式标记元素可采集 | `tagged_safe_regions_collected_unmarked_not`、`snapshot_8px_quantized_and_fields` |
| 5 永久排除优先于白名单 | `permanent_exclusion_priority_and_no_measurement`（`.ai-panel`/private/ignore 标记容器均不采集） |
| 6 敏感父容器整体排除 | `sensitive_parent_taint_excluded_entirely`（包含 input/ai-list/button/modal 的标记父容器不进入 regions） |
| 7 排除区域不读取/不返回 bbox | `permanent_exclusion_priority_and_no_measurement`（排除节点 rect/computed/getAttribute/text/value 全 0） |
| 8 `/` 白名单策略 | `policy_route_modes_exact`、`route_root_whitelist_collects_marked_region` |
| 9 `/file`、`/todo` layout-only | `policy_route_modes_exact`、`route_file_layout_only`、`route_todo_layout_only`（regions=[]、标记 rect 读取 0） |
| 10 敏感路由整页禁用 | `sensitive_and_unknown_routes_disabled_no_dom`（`/login`、`/s/:token`、`/m*`、`/__unmatched__`、`/inbox`、`/admin`、`/jobs`、`/runs`、`/runs/:id` 等） |
| 11 未知路由默认禁用 | `policy_route_modes_exact`、`sensitive_and_unknown_routes_disabled_no_dom`（`/unknown`、`/other/path`） |
| 12 页面切换清除旧快照 | `page_switch_route_changed_clears_old_snapshot_sync`、`page_switch_no_old_dom_measurement_while_waiting`、`page_switch_new_page_snapshot_new_epoch_layout_only` |
| 13 页面参数变化不错误复用旧快照 | `route_change_to_param_route_clears_snapshot_immediately`、`param_route_remains_null_no_reuse`、`route_param_without_event_not_reuse_old_snapshot` |
| 14 ResizeObserver 正确更新 | `resize_observer_updates_snapshot_rect_quantized`、`observers_created_only_for_approved_safe_regions` |
| 15 IntersectionObserver 正确裁剪/标记 | `intersection_partial_and_outside_clipped`、`observers_created_only_for_approved_safe_regions` |
| 16 滚动限域且节流 | `scroll_schedules_throttled_single_refresh_no_global_scroll`、`scroll_updates_content_scroll_moved_and_rects`（5 次连续 scroll 仅 1 个 timer、document/window scroll 监听 0） |
| 17 快照 8px 量化 | `snapshot_8px_quantized_and_fields`、`resize_observer_updates_snapshot_rect_quantized`（所有 rect/contentArea 为 8 的整数倍） |
| 18 区域数量不超过 32 | `regions_capped_at_32_and_duplicate_ids_excluded`（40 个标记 → 32 个；重复 ID 两处均排除） |
| 19 只保留最新快照 | `snapshot_frozen_immutable_and_latest_only`、`only_latest_snapshot_revision_increments`、`snapshot_no_internal_state_history_or_storage` |
| 20 Runtime pause 后停止采集 | `flag_close_full_cleanup`、`runtime_pause_cleans_all_and_stops`、`runtime_paused_sync_no_attach` |
| 21 Runtime resume 后恢复采集 | `runtime_resume_resync_restores_snapshot` |
| 22 Runtime destroy 后完全清理 | `runtime_destroy_idempotent_full_cleanup`、`dispose_disconnects_observers_and_listeners` |
| 23 FeatureFlag 关闭后完全清理 | `flag_close_getSnapshot_immediately_null`、`flag_close_full_cleanup`、`flag_reenable_restores_snapshot` |
| 24 无持续 rAF/全局 MutationObserver/高频轮询 | `no_global_mutation_observer_raf_interval_in_sources`、`no_persistent_timer_after_flush`、`scroll_schedules_throttled_single_refresh_no_global_scroll` |
| 25 几何快照不进入 AI Context | `ai_context_has_no_geometry_fields`、`no_ai_or_storage_imports_in_world_module`、`snapshot_no_dom_text_or_sensitive_sentinels` |
| 26 不影响 ActivityObserver/BusinessBridge/RouteObserver | `world_subscriptions_are_safe_route_page_only`、`existing_events_still_delivered_unchanged`、`world_dispose_zero_event_listener_leak` + §10.2 全量回归 |

其他核心覆盖：FeatureFlags key/persist no-auto-enable、事件类型仍为 15 类无几何事件、`getSnapshot` 初始延迟、冻结不可变、页面隐藏/恢复、仅标记白名单角色/ID 校验、布局根不进入 regions、`data-living-pet-world-*` 加载。

### 10.2 阶段 8.2 真实 App UI 集成测试（`/tmp/test_pet8_2_ui.py`）

运行：`python3 -u /tmp/test_pet8_2_ui.py 9511 http://127.0.0.1:4022`  
实际结果：**`DONE ok= True total= 18 failed= []`**，`ERRS [] EXCS []`（真实 `App.vue` + `DefaultLayout` + `HomeView` + `RuntimeHost` + `FeatureFlags`，仅 mock 业务 API）。

实际验证通过项：

- 默认 `uiWorldGeometry=false`：flags 四开关均 false、world 诊断全零、无快照；新标记 `layout-main-content`/`home-hero-orb` 已存在于真实 DOM。
- 启用 `uiWorldGeometry`：未自动开启 `activity/businessEvents/behaviorPolicy`；EventBus listener 基线 `15→18`（新增 route/page 3 个）；真实采集 `contentArea`（`.main` 8px 量化）与 `home-hero-orb`（`surface`，8px 量化）；快照无文件/任务/目录哨兵；无 AI 请求、无几何存储。
- `/file`、`/todo`：layout-only，`regions=[]`、保留 `contentArea`、`pageEpoch` 递增、旧首页快照清除。
- `/inbox`、`/login`：整页 disabled，无快照/DOM 观察器/监听，仅保留安全 route 事件订阅；返回 `/` 后恢复白名单快照与新 `pageEpoch`。
- 页面隐藏：清空快照并断开 RO/IO/scroll/resize；保留 1 个 visibility 监听；隐藏期间无新快照；恢复可见重新采集。
- Runtime pause/resume：pause 后 0 订阅/0 DOM 监听/0 快照；resume 后恢复 3 订阅与快照。
- FeatureFlag 关闭/再开启：关闭全清理、EventBus 回基线、存储四布尔正确；再开启恢复快照。
- 隐私/AI 隔离：AI `requests=0`、无 `/api/pet/think` 请求、快照无敏感哨兵、localStorage 无几何内容。
- 真实 App unmount：world `disposed=true`、0 订阅/0 观察器/0 监听/0 快照、Host/Adapter null、EventBus listener 0、AI disposed、无 unhandled、无 Console Error/JS Exception。

### 10.3 既有回归测试实际结果【测试结果】

| 测试 | 实际结果 |
|---|---|
| 阶段 7.1 核心测试 | **通过：50/50**，`ERRS [] EXCS []` |
| 阶段 7.1 真实 App UI 测试 | **通过：14/14**，`ERRS [] EXCS []` |
| 阶段 7.2 核心测试 | **通过：83/83**，`ERRS [] EXCS []`（仅 FeatureFlags key/JSON 断言追加 `uiWorldGeometry:false`） |
| 阶段 7.2 真实 App UI 测试 | **通过：29/29**，`ERRS [] EXCS []`（同类 key 断言更新） |
| 阶段 7.3 核心测试 | **通过：91/91**，`ERRS [] EXCS []`（同类 key 断言更新） |
| 阶段 7.3 真实 App UI 测试 | **通过：20/20**，`ERRS [] EXCS []`（同类 key 断言更新） |
| Mock 纯逻辑测试 | **通过：55/55**，`ERRS [] EXCS []` |
| Mock UI 测试 | **通过：31/31**，`no_console_errors []`、`no_js_exceptions []`（首次运行曾遇 Vite 临时动态模块加载失败；重启干净 Chrome 后原脚本复跑 31/31 通过，未修改测试内容） |
| 真实 Provider 专项测试 | **通过：33/33**，`ERRS [] EXCS []` |
| 真实 Provider UI 测试 | **通过：7/7**，`ERRS [] EXCS []` |
| 原有 65 项桌宠回归 | **通过：65/65**，`RECORD console {"errors":[],"warnings":[],"exceptions":[]}`，`no_console_errors []`、`no_js_exceptions []` |

---

## 11. TypeScript 检查与构建结果【测试结果】

| 检查 | 实际结果 |
|---|---|
| UI Token 检查 `node scripts/check-ui-tokens.mjs` | **通过**（exit 0）：`UI 设计系统门禁通过：无硬编码颜色、无业务侧 Element Plus 直引、无 legacy 控件类` |
| `vue-tsc --noEmit` | **通过**（exit 0） |
| `pnpm build` | **通过**（exit 0）：`✓ built in 16.64s` |
| 生产构建隔离 | 仅 11 张 `calico-cat` WebP；禁止文件（`.glb`/`pet2d-lab.html`/`*usagi*`/`*trump*`/`*character-design*`/`*sprite-pet*`）= 0；`__petRuntime`:0、`__petAI`:0、`__pet82`:0、`__pet73`:0、`__pet72`:0、`getWorldSnapshot`:0、`getWorld:`:0、`MockPetAIProvider`:0、`mock network error`:0、`pet2d-lab`:0、`pet2d-local`:0、`GLTFLoader`:0、`three.module`:0、`PET_WORLD_TEST`:0、`SENTINEL`:0；`/api/pet/think`:1（既有接口未改）；`uiWorldGeometry`:1、`data-living-pet-world-id`:3、`layout-main-content`:2、`home-hero-orb`:1、`contentScrollMoved`:1 存在（新功能/标记已进生产包）；无测试专用 hook/代码残留 |

外部静态检查：`UIWorldObserver.ts`/`UIWorldPolicy.ts`/`UIWorldSnapshot.ts`/`UIWorldRegion.ts` 无 `requestAnimationFrame`/`MutationObserver`/`setInterval`/全局 scroll 监听/`localStorage`/`fetch`/AI/PetLayer/Pet2D/文本读取调用；无纯英文注释；仅两处显式 `data-living-pet-world-id` 页面标记（DefaultLayout `.main`、HomeView `.orb`）。

---

## 12. 与阶段 8.1 设计的差异【设计说明】

| 项 | 8.1 设计 | 8.2 实际实现 | 原因/影响 |
|---|---|---|---|
| 标记落地 | 8.1 仅提出未来标记方案，不添加标记；建议 `.main` 固定选择器或标记待评审 | 按本阶段允许范围新增 2 个安全标记：`DefaultLayout .main`（`layout-main-content`/`container`）与 `HomeView .orb`（`home-hero-orb`/`surface`）；保留 `.main`/`.d-shell>.d-body>.main` 兜底 | `.orb` 经核对为空装饰节点，无文本/子节点/交互，供 `/` whitelist 真实采集；`.main` 仅布局壳不进入 regions；不改变页面视觉/交互 |
| role 枚举 | 建议 `surface/card/panel/container`，排除 `ignore/opaque/private/interactive` | 实现采集 role 仅允许 `surface/card/panel/container`；支持 `data-living-pet-ignore`/`private`、`data-living-pet-role=ignore/opaque/private/interactive` 排除及 `data-living-pet-surface="true"` 别名 | 覆盖 8.1 安全策略；未引入额外 `world-kind` 属性 |
| 快照字段/坐标 | 草案字段一致；坐标 client CSS px、8px 量化、32 区域、最新 1 份 | 严格按任务书字段实现；`contentArea`/`regions.rect` 裁剪到布局根可见矩形并向下 8px 量化；`viewport` 使用 `window.innerWidth/innerHeight` 整数；`contentScrollMoved` 仅布局根滚动布尔 | 与 PetLayer fixed 坐标一致；裁剪/量化保持最小、无滚动量泄漏 |
| 裁剪/遮挡 | 建议 `visible/partial`，遮挡延后 | 实现 IntersectionObserver `root:null` 比例 + 布局矩形交集计算 `visible/partial`；完全裁剪/比例≤0 不输出；未实现遮挡 `occludedBy` | 避免 `elementsFromPoint`/读取敏感覆盖层，符合 8.1 初版范围 |
| DOM 观察器 | 建议事件驱动合并 100ms、无全局 MO/持续 rAF；允许 scoped MO 条件 | 未实现任何 MutationObserver（含 scoped）；仅 RO/IO/限域 passive scroll/resize/visibility + 既有 page/route 事件 | 任务书允许使用机制未列 MO；降低敏感 DOM 接触面；动态标记变化由下一次事件驱动刷新发现（非即时，见 §13） |
| 页面隐藏监听保留 | 建议隐藏保留 1 个 visibilitychange 以恢复 | 实现隐藏保留 1 个 visibilitychange 与 route/page EventBus；断开 RO/IO/scroll/resize 并清空快照/DOM 引用 | 恢复需要监听；DOM 观察器与几何读取已全部停止 |
| 关闭桌宠门控 | 8.1 §8.2/§8.4 建议依据 AdapterSnapshot `enabled/pageVisible` 门控并考虑窄通知 | 8.2 **未依赖 `settings.enabled`/AdapterSnapshot**；仅由 Runtime running + `uiWorldGeometry` + 路由策略 + 文档可见性/页面生命周期门控 | 任务 8.2 未要求修改 PetLayer/Adapter 通知；避免新增非允许范围改动；列为遗留风险（用户关闭桌宠后 flag 仍开时采集继续，直至切换页面/隐藏/开关关闭/Runtime pause） |
| `PetRuntime` 修改 | 允许最小修改 PetRuntime/PetRuntimeHost | 只修改 `PetRuntimeHost`；`PetRuntime` 零改动 | 核对现有 `PetRuntimeCapability` 已满足 start/resume/feature-changed sync、pause、destroy dispose；避免多余改动 |
| 诊断接口 | 只读快照端口 | 除 `getSnapshot/getRevision` 外增加 `getDiagnostics()`（仅布尔/计数，无几何内容/DOM 引用）；App DEV 探针增 `getWorld/getWorldSnapshot` | 支撑测试/泄漏观察与既有调试模式；生产构建剥离，不改变生产快照只读边界 |
| 路由 disabled 的 EventBus 订阅 | 8.1 允许保留 route:changed 安全订阅 | disabled 路由保留 1 个 `route:changed` 订阅；page 订阅移除；DOM 监听/Observer/快照全清 | 与阶段 7.2/7.3 模式一致，用于返回合格页恢复；无 DOM/几何访问 |
| 既有测试 | 不得删减/弱化 | 仅外部测试脚本中 FeatureFlags key/JSON 期望追加新 key；通过数不变 | 新增独立 flag 的必要兼容，既有行为检查未减 |

---

## 13. 遗留风险与未解决问题【设计说明】

1. **用户关闭桌宠（settings.enabled=false）不会即时停止采集**：本阶段未修改 `PetLayer`/Adapter，未增加 `enabled/pageVisible` 变化通知；在 `uiWorldGeometry=true` 且 Runtime running、页面合格时，关闭桌宠仍会按事件驱动继续产生布局/安全区域快照（快照仍只含 `.main` 布局与已标记非敏感安全区域，不涉及隐私文本，但存在不必要采集/开销）。建议后续阶段评审一个只传布尔的窄 Adapter 生命周期通知并接入；当前可通过关闭 `uiWorldGeometry` 开关、隐藏页面、pause/destroy 停止。
2. **无 MutationObserver 导致动态标记增删不即时**：当前只在页面激活/停用、route/page、RO/IO、scroll、resize、visibility 事件后的 100ms 刷新中重新解析显式白名单；若外部代码在静止页面动态插入/移除带标记安全区域且无其他事件，快照不会立即更新。本阶段按任务“不使用全局 MutationObserver”实现；后续若需要动态白名单，建议评审显式安全 host 的 scoped MO 或组件显式失效回调。
3. **排除规则是硬编码选择器集合**：已覆盖本阶段列举的输入/编辑/交互控件、AI/文件/收件箱/管理/Pipeline/弹层/Pet/敏感业务区域及标记属性；若未来新增未带这些 class/tag/role 的敏感组件，需要同步更新 `PERMANENT_EXCLUDE_SELECTOR` 与测试。当前 `/` 仅 `.orb` 一个非敏感标记，`/file`/`/todo` layout-only 不解析区域，敏感路由整页 disabled，风险受控。
4. **Layout root 兜底选择器**：`findLayoutRoot` 优先显式 `data-living-pet-world-id="layout-main-content"`，找不到时回退 `.d-shell > .d-body > .main` / `.main`；这是为 8.1 布局壳约定/测试 fixture 保留的兜底。若其他未知 DOM 复用 `.main` 类且恰好处于允许路由/开启 flag，仍只输出其自身布局矩形，不解析未标记区域；后续可考虑移除兜底并要求显式标记。
5. **滚动监听目标随白名单祖先链扩展**：当前真实 Home `.orb` 产生 6 个限域 passive scroll 监听（`.orb` 至 `.main` 祖先链），无 document/window capture；未来若白名单区域大量嵌套，监听数量可能随区域×深度增加，应在后续扩展时增加总上限/按可滚动祖先裁剪。
6. **IO 初始回调引起的二次合并刷新**：首次解析创建 IO 后，异步 IO 回调可能再触发一次 100ms 合并刷新（revision 递增一次，随后静止、无持续 timer）；核心/真实 App 验证静止后 pendingRefresh 归 false，不构成持续轮询，但会产生一次额外快照，后续可优化为仅在 clipState/ratio 实际变化时刷新。
7. **参数化路由边界**：当前允许采集的路由 `/`、`/file`、`/todo` 均无动态参数；敏感 `/runs/:id` 采用脱敏模板 disabled。若未来新增带参数的允许路由，需要显式重新解析/页面标识机制；不能只依赖 `page:activated`（同组件参数变化无页面事件）。
8. **坐标系统仅覆盖 PC 桌面 CSS px**：使用 `window.innerWidth/innerHeight` 与 `getBoundingClientRect`，未处理 visualViewport/缩放/DPR；`/m/*`、`/s/*`、`/login` 全部 disabled，符合 V1 范围（ADR-10）；若未来支持移动端/缩放需另行评审。
9. **页面隐藏保留 1 个 visibilitychange 监听**：为满足“隐藏后停止采集、恢复时重建”，隐藏时仍保留 1 个 document 级 visibilitychange 与 route/page EventBus 订阅，断开所有几何观察器/scroll/resize；如审核要求隐藏时零 document 监听，需要新的恢复触发机制（例如 Runtime 外部可见性事件）。
10. **与 V2.1 §9 原草案的差异仍存在**：本实现遵循 8.1 更严格的最小模型（无 accessibleName/文本/aria/父子树/全量扫描/全局 MO/全局 scroll capture/`privacyBlocked bbox`），未修改架构文档；建议审核后将 8.1/8.2 收敛结论同步到后续架构修订。
11. **无用户可见设置入口**：`uiWorldGeometry` 默认关闭，目前仅通过 `wb-pet-feature-flags` 本地存储/既有 DEV 探针控制；真实用户启用前按 ADR-09 应补充明确数据范围的设置/说明 UI（后续阶段评审）。
12. **测试注意**：Mock UI 31 项首次运行出现一次临时 Vite 动态模块加载失败（`Failed to fetch dynamically imported module`），重启干净 Chrome 后原脚本复跑 31/31 通过，未见与代码相关的 Console/JS 异常；已如实记录。

---

## 14. 明确未修改的模块【代码事实】

- **未修改** `frontend/src/components/pet/PetLayer.vue`、`frontend/src/pet2d/components/Pet2D.vue`、`frontend/src/pet2d/ai/*`（`PetAIController`、`PetIntentExecutor`、`PetLocalRules`、`PetContext`、`PetIntent`、`HttpPetAIProvider`、`MockPetAIProvider`、`PetAIProvider` 等）。
- **未修改** `frontend/src/platform/events/bus.ts` 及 15 类事件类型/载荷/语义（`types.ts` 仅追加 FeatureKey `uiWorldGeometry`）；未新增 EventBus 几何事件。
- **未修改** `ActivityObserver`、`BusinessBridge`、`RouteObserver`、`KeepAlivePageBoundary`、`PetLayerAdapter`、`PetBehaviorCoordinator`/`PetBehaviorPolicy`、`PetRuntime.ts`。
- **未修改** `docs/LIVING_PET_ARCHITECTURE_V2.md` 及其他已有架构文档/历史报告；未修改 Go 后端、SQLite schema/migrations、`/api/pet/think`、`/api/ai/chat`、AI Prompt/API、`.env`。
- **未新增**依赖（`package.json`/`pnpm-lock.yaml` 未因本阶段改动）、3D/Three.js/GLB、角色素材、业务页面（只有 DefaultLayout/HomeView 两个安全标记及中文注释）、UI 物理/避障/桌宠自动移动、情绪/聊天/建议/恶作剧/邮件/Action Gateway/长期记忆。
- **未修改** `PetLayer`/`Pet2D` 坐标、物理、交互、动画或 Sprite；Observer 不接入任何消费者，不影响现有桌宠行为。

---

## 15. Git、部署状态

- 未执行 Git commit、push 或部署。
- 仅工作区代码/文档新增与上述最小修改；未提交任何临时测试脚本到仓库（测试脚本位于 `/tmp/`）。
- 阶段 8.2 已完成并停止，等待审核；不自行进入阶段 8.3 或阶段 9。
