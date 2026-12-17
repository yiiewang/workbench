# 第七阶段第一步报告：Runtime + EventBus + RouteObserver + PetLayerAdapter

> 日期：2026-12-16
> 状态：阶段 7.1 最小运行时基础设施已完成，代码、独立测试、全量回归与构建检查均已实际执行并通过，等待 ChatGPT 审核。
> 本次仅实施基础设施，未新增用户可见能力，未进入阶段 7.2 或后续阶段，未重写 `PetLayer.vue` / `Pet2D.vue`，未修改素材、Go 后端、SQLite、`/api/pet/think` 或第三方依赖，未提交 Git/推送/部署。

## 1. 架构设计

### 1.1 实施前检查与 V2.1 决策核对

实施前已核对：

- `docs/LIVING_PET_ARCHITECTURE_V2.md`：§4 目录规划、§5 模块职责/接口、§6 PetLayer Adapter、§7 事件总线与 KeepAlive、§13 阶段 7 约束、§18 ADR-01～ADR-10。
- `frontend/src/pet2d/` 现有目录与第六阶段 AI 实现（`PetAIController` / `PetIntent` / `PetIntentExecutor` / Provider / LocalRules）。
- `PetLayer.vue` 挂载与生命周期：`App.vue` 根部常驻 `<PetLayer />`；内部通过 `useRoute` + `loggedIn` 计算 `hostVisible`，只显示于 PC 已登录桌面页，`/login`、`/s/`、`/m` 隐藏；AI 控制器现有 `suspend/resume/dispose/notifyInteraction` 接口与 `onUnmounted` 清理保持不变。
- `DefaultLayout.vue`：`.main` 内 `<RouterView v-slot="{ Component }"><KeepAlive><component :is="Component" /></KeepAlive></RouterView>`（第 277–283 行）；页面进入/离开不能用普通 mounted/unmounted 简单表达。
- Vue `3.5.x` / Vue Router `5.2.x`：`router.afterEach` 返回取消监听函数；无 Pinia/Vuex/第三方事件总线；现有 `workbench:ai-*` / `aijobs:*` 为 ad-hoc `window.CustomEvent`。

未发现需要停止汇报的 V2.1 架构冲突：本次仅实现阶段 7.1 任务要求的四项基础设施，未越界到 World/Awareness DOM 采集、聊天、建议、动作、记忆、关怀、Overlay；ADR-09 新增用户能力默认关闭约束不受影响（本阶段无新增用户能力/功能开关入口）；ADR-10 的 V1 页面范围保持现状（`PetLayer.hostVisible` 未改，不发起任何网络/几何/AI/Overlay/Care）。

### 1.2 分层与依赖方向

```text
App.vue（根组件）
  ├─ ensurePetRuntimeHost(router)  ← 单例 PetRuntimeHost
  │    ├─ PetEventBus（frontend/src/platform/events/，纯 TS，无 Vue/DOM/pet 依赖）
  │    ├─ RouteObserver（living-pet/awareness/，仅 Vue Router API + 类型）
  │    └─ PetRuntime（living-pet/runtime/，纯 TS，仅协调生命周期/基础设施）
  ├─ provide(ROUTE_OBSERVER_INJECTION_KEY, routeObserver)
  └─ <PetLayer />（现有宿主，仅最小 Adapter 生命周期钩子）
        └─ createPetLayerAdapter → registerPetLayerAdapter / dispose
              └─ 窄接口：只读生命周期快照 + pause/resume/dispose（不暴露 ref/pos/物理/AI）

DefaultLayout.vue（仅 .main KeepAlive 处最小改动）
  └─ <RouterView v-slot="{ Component, route }">
        └─ <KeepAlive>
              └─ <KeepAlivePageBoundary :component :route />（透明渲染，不新增 DOM 节点）
                    └─ inject(RouteObserver) -> page:activated / page:deactivated
```

职责边界：

- **PetRuntime**：仅管理自身运行状态、基础设施启停、事件发布、Adapter 生命周期转接；不控制 DOM/坐标/物理/动画，不调用 AI 模型，不处理业务权限，不替代 PetLayer。
- **PetEventBus**：中性平台事件总线，仅内存、同步派发、类型安全、载荷白名单校验；无 Vue/DOM/pet 依赖、无新的第三方依赖。
- **RouteObserver**：只感知 Vue Router 路由模板与 KeepAlive 页面激活/停用；不读 DOM/输入框/query 值/动态参数值/token；只输出安全元数据事件。
- **PetLayerAdapter**：Runtime 与 `PetLayer.vue` 之间唯一通道；仅注册/注销、只读生命周期快照、pause/resume 生命周期转接；位置/物理/交互/行为执行最终控制权仍在 PetLayer。
- **KeepAlivePageBoundary**：DefaultLayout 内透明包装层，仅转接 Vue KeepAlive 生命周期；不创建包裹 DOM、不修改页面组件、不读取业务数据。

### 1.3 事件名说明

按阶段 7.1 任务书规定的最小事件集合实现：`runtime:started`、`runtime:paused`、`runtime:resumed`、`runtime:destroyed`、`route:changed`、`page:activated`、`page:deactivated`。事件载荷仅包含时间戳、路由安全模板/名称、安全 pageId；不包含 query、params、token、输入值、认证信息、聊天/文件内容或敏感业务数据。

## 2. 新增和修改文件清单

### 新增（11 个文件，758 行）

| 文件 | 行数 | 职责 |
|---|---:|---|
| `frontend/src/platform/events/types.ts` | 57 | 事件类型常量、7 类事件载荷类型、handler/unsubscribe/RouteDescriptor 类型 |
| `frontend/src/platform/events/bus.ts` | 128 | `PetEventBus`：on/off/emit/取消订阅/重复订阅防护/异常隔离/载荷元数据守卫/clear/listenerCount |
| `frontend/src/platform/events/index.ts` | 2 | 统一导出 events 模块 |
| `frontend/src/living-pet/runtime/types.ts` | 19 | `PetRuntimeState`、依赖接口（events/routeObserver/getAdapter/now） |
| `frontend/src/living-pet/runtime/PetRuntime.ts` | 113 | `PetRuntime` 生命周期、幂等、单活跃实例守卫、事件发布、adapter 转接、销毁清理 |
| `frontend/src/living-pet/runtime/PetRuntimeHost.ts` | 43 | App 级 Runtime Host 单例：`ensurePetRuntimeHost` / `getPetRuntimeHost` / `destroyPetRuntimeHost` |
| `frontend/src/living-pet/awareness/RouteObserver.ts` | 162 | 路由观察、安全路径模板脱敏、page 激活/停用事件、幂等启停、注入 Key |
| `frontend/src/living-pet/awareness/KeepAlivePageBoundary.ts` | 85 | KeepAlive 透明页面生命周期边界组件 + 页面组件缓存 key（WeakMap） |
| `frontend/src/living-pet/adapter/types.ts` | 41 | `PetLayerAdapter` 窄接口、只读快照类型、hooks 类型 |
| `frontend/src/living-pet/adapter/registry.ts` | 34 | 模块级单适配器注册表（注册/替换释放/幂等注销/查询） |
| `frontend/src/living-pet/adapter/PetLayerAdapter.ts` | 74 | Adapter 工厂：幂等 pause/resume/dispose、异常隔离、只读快照 |

### 修改（3 个业务/壳文件 + 本报告）

| 文件 | 修改内容 | 侵入程度 |
|---|---|---|
| `frontend/src/App.vue` | 根 setup 创建/启动唯一 RuntimeHost、provide RouteObserver、onUnmounted 销毁并删除 DEV 测试探针；保留原有全部全局组件不变 | 仅新增 `<script setup>` 初始化逻辑，模板未增删 DOM |
| `frontend/src/layouts/DefaultLayout.vue` | 导入 `KeepAlivePageBoundary`/`getPageComponentCacheKey`；`.main` 的 KeepAlive 子组件替换为边界包装；命名侧栏 RouterView 不动 | 仅 import 1 行 + template 主页面 1 处包装 |
| `frontend/src/components/pet/PetLayer.vue` | 导入 Adapter 工厂/注册表；创建窄 Adapter；onMounted 注册、onUnmounted 释放。现有位置/物理/交互/状态/AI/设置/菜单/DOM 约定与 DEV `__petAI` 逻辑未改 | 约 26 行增量，无重构 |
| `frontend/src/pet2d/docs/STAGE7_RUNTIME_REPORT.md` | 本报告 | 新增文档 |

### 确认未修改

- 未重写/未拆解 `PetLayer.vue`、`Pet2D.vue`；未修改 `frontend/src/pet2d/core/*`、`assets/*`、`config/*`、`PetAIController.ts`、`PetIntent.ts`、`PetIntentExecutor.ts`、`PetLocalRules.ts`、`MockPetAIProvider.ts`、`HttpPetAIProvider.ts` 等第六阶段实现。
- 未修改 Go 后端、`/api/pet/think`、SQLite schema/migrations、`.env`、`frontend/package.json` / `pnpm-lock.yaml`。
- 未创建 World/Renderer/Overlay/Chat/Advisor/Action/Memory/Care 等阶段 8+ 模块；未新增任何第三方依赖；未引入 3D/Three.js/GLB。
- 未提交 Git、未推送、未部署；未触碰用户当前运行的 8001 后端服务。

## 3. Runtime 生命周期说明

### 3.1 状态机

```text
created --start()--> running --pause()--> paused --resume()--> running
   |                    |                   |
   +------- destroy() --+--- destroy() -----+---> destroyed
```

- `start()`：仅 `created` 状态有效；重复 `start()` 无操作（不重复启动 RouteObserver、不重复发 `runtime:started`）；若已有另一活跃 Runtime 实例（module-level activeRuntime 守卫）则抛出错误，保证同一时刻只有一个活跃 Runtime；Host 单例层保证 App/KeepAlive 重复挂载不会创建第二个实例。
- `pause()`：仅 `running -> paused` 生效；首次调用通过已注册 Adapter 转接 `pause(reason)`（PetLayer 映射到既有 `aiController.suspend()`）并发布一次 `runtime:paused`；重复 `pause()` 无副作用（不重复调用 Adapter、不重复事件）。
- `resume()`：仅 `paused -> running` 生效；首次调用转接 Adapter `resume()`（映射到 `aiController.resume()`）并发布一次 `runtime:resumed`；重复 `resume()` 无副作用。
- `destroy()`：幂等；停止 RouteObserver；若处于 paused 先通过 Adapter 恢复生命周期（不销毁 PetLayer/AI 控制器本身）；若曾启动则发布一次 `runtime:destroyed`，随后 `events.clear()` 清空全部监听器（防止引用/监听器残留）；释放单活跃实例守卫；不控制位置/物理/动画，不直接调用 AI 模型或业务接口。
- 状态可由 `getState()`、`getStartedAt()` 读取；`PetRuntimeHost` 保证 App 级单例，`destroyPetRuntimeHost` 释放单例引用，后续再次挂载可重新创建新实例。

### 3.2 App/PetLayer 接入顺序

1. `App.vue` setup：`useRouter()` -> `ensurePetRuntimeHost(router)`（首次创建 PetEventBus + RouteObserver + PetRuntime）-> `provide(ROUTE_OBSERVER_INJECTION_KEY, routeObserver)` -> `runtime.start()`。
2. 子组件挂载：`DefaultLayout` / `KeepAlivePageBoundary` 注入 RouteObserver，首次页面挂载/激活发 `page:activated`；`PetLayer.onMounted` 创建并注册 Adapter、设置 mounted=true。
3. 运行期间：路由变化由 `router.afterEach` 发 `route:changed`；KeepAlive 页面切换由边界发 `page:activated` / `page:deactivated`；旧页面无额外 window 监听需要释放。
4. `App.onUnmounted`（实际页面卸载/测试显式 unmount）：删除 DEV 测试探针 -> `destroyPetRuntimeHost` -> `runtime.destroy()` -> 停止 RouteObserver、发 `runtime:destroyed`、清空事件监听器；子组件先卸载：KeepAlivePageBoundary 触发 `page:deactivated`，`PetLayer.onUnmounted` 先 `petLayerAdapter.dispose()` 注销注册表，再保持原逻辑 `aiController.dispose()` 与既有监听/定时器清理。

## 4. EventBus 事件定义

### 4.1 事件与载荷（类型安全）

| 事件类型 | 载荷字段（精确白名单） | 生产者 | 说明 |
|---|---|---|---|
| `runtime:started` | `{ timestamp }` | PetRuntime.start | 仅时间戳 |
| `runtime:paused` | `{ timestamp }` | PetRuntime.pause | 仅时间戳 |
| `runtime:resumed` | `{ timestamp }` | PetRuntime.resume | 仅时间戳 |
| `runtime:destroyed` | `{ timestamp }` | PetRuntime.destroy | 发布后清空监听器 |
| `route:changed` | `{ fromRouteName, fromRoutePath, routeName, routePath, timestamp }` | RouteObserver.router.afterEach | 路由名称可为 null；路径为匹配路由模板（如 `/file`、`/runs/:id`、`/s/:token`），不含 query/params/token；相同安全模板不重复发 |
| `page:activated` | `{ pageId, routeName, routePath, timestamp }` | KeepAlivePageBoundary -> RouteObserver | pageId 默认 routeName ?? routePath 安全模板 |
| `page:deactivated` | `{ pageId, routeName, routePath, timestamp }` | KeepAlivePageBoundary -> RouteObserver | 覆盖 KeepAlive 停用与真正卸载去重 |

### 4.2 EventBus 能力与约束

- `on(type, handler): unsubscribe`：类型安全泛型；同一事件同一 handler 重复订阅只保留一份；取消函数幂等。
- `off(type, handler): boolean`：手动取消订阅，返回是否移除；空 bucket 自动删除。
- `emit(type, payload)`：同步派发；先执行轻量运行时载荷守卫（字段名/数量/类型/长度/有限时间戳；额外字段与敏感扩展直接拒绝不派发）；遍历监听器快照，单个监听器抛错被隔离，不影响其他监听器，emit 不抛错；监听器回调中取消订阅安全。
- `clear()` / `listenerCount(type?)`：Runtime 销毁时全量清理；用于泄漏断言与 DEV 诊断。
- 无 `window.addEventListener` / `document` / `localStorage` / `BroadcastChannel` / `IndexedDB`；无第三方事件库；无事件环/引用环；不持久化任何事件；事件对象只含标量元数据。
- 类型与隐私边界：事件类型在 `platform/events/types.ts` 固定 7 类；异步数据禁止进入总线（输入框内容、密码/认证信息、聊天正文、文件内容、用户敏感业务数据）；RouteObserver 侧脱敏 + EventBus 载荷白名单双重防护。

## 5. RouteObserver 与 KeepAlive 实现

### 5.1 RouteObserver

- 构造参数：`{ router, events, now? }`；使用项目已有 Vue Router 实例；仅 `import type` 引用 Vue/Router 类型（运行时纯 TS，无 Vue 依赖）。
- `start()`：幂等；重复调用只注册 1 次 `router.afterEach`；记录当前路由安全模板；`stop()` 幂等调用 afterEach 返回的取消函数移除监听；停止后不再发路由/页面事件。
- 路由切换：`afterEach(to, from)` 对两者调用 `sanitizeRouteDescriptor` 生成安全描述；只有安全模板变化时才发 `route:changed`（避免初始重复/纯 query 变化噪声；query 与动态参数实际值从不进入事件）。
- 安全脱敏规则：
  - 只读取 `route.name`（字符串/长度截断）与 `route.matched[].path` 模板并规范化拼接；
  - 不读取/不输出 `route.path` 实际动态值（唯一例外：字面根路径 `/`）、`route.params`、`route.query`、`route.hash`、`route.fullPath`；
  - 无匹配记录统一输出 `/__unmatched__`，避免任意 URL 敏感内容泄漏；
  - 路由名称/模板仅用于内部状态识别，输出长度上限 80/160。
- 页面激活/停用：`notifyPageActivated(route)` / `notifyPageDeactivated(route)` 同样经过安全脱敏，仅输出 `pageId/routeName/routePath/timestamp`；未 start 时忽略。
- `isStarted()`、`getCurrentRoute()` 提供只读内部状态；测试使用 fake router 验证 `document.querySelector` 调用次数为 0，不读取页面 DOM/输入框。
- 注入：`ROUTE_OBSERVER_INJECTION_KEY` 在 App 根 `provide`，`KeepAlivePageBoundary` 可选 `inject`（无 provider 时安全降级不报错）。

### 5.2 KeepAlive 生命周期适配

- 在 `DefaultLayout.vue` 的 `<KeepAlive>` 内用 `KeepAlivePageBoundary` 包装主页面 `Component`；边界 `render: () => h(toRaw(props.component))` 透明输出页面 VNode，不增加包裹 DOM 节点，不改变布局/样式/页面组件职责。
- 缓存语义保持：`getPageComponentCacheKey(Component)` 使用 `WeakMap<组件对象, number>` 分配稳定 key，等价于原先按组件类型缓存；同一组件跨路由重用保持原语义，不同页面组件各自缓存；WeakMap 不会因路由切换无限增长（键随组件定义固定）。
- 生命周期转接：
  - `onMounted` / `onActivated` 均尝试激活，内部 `active` 去重：首次挂载只发一次 `page:activated`；KeepAlive 重新激活发一次。
  - `onDeactivated` 与 `onBeforeUnmount` 共用去重：KeepAlive 失活发 `page:deactivated`（缓存仍在）；真正卸载若当前仍活跃发一次 `page:deactivated`，已失活缓存卸载不重复发。
  - 激活时记录当时 `route` 作为活动页面上下文，停用时用同一 route 发事件，避免路由切换 props 更新导致 pageId 错位。
- 与普通 mounted/unmounted 的区别：DefaultLayout 主页面被 KeepAlive 缓存时普通 unmounted 不触发；边界通过 `onDeactivated/onActivated` 正确表达停用/恢复，真实 App 测试已验证 `/file -> /todo -> /file` 序列。

## 6. PetLayerAdapter 接口设计

新文件 `frontend/src/living-pet/adapter/types.ts`（窄接口）：

```ts
export interface PetLayerAdapterSnapshot {
  adapterVersion: 1
  mounted: boolean
  hostVisible: boolean
  enabled: boolean
  pageVisible: boolean
}

export interface PetLayerAdapterHooks {
  getSnapshot(): { mounted: boolean; hostVisible: boolean; enabled: boolean; pageVisible: boolean }
  onPause?(reason: string): void
  onResume?(): void
  onDispose?(): void
}

export interface PetLayerAdapter {
  readonly id: string
  getSnapshot(): PetLayerAdapterSnapshot
  pause(reason: string): void
  resume(): void
  dispose(): void
}
```

- 工厂 `createPetLayerAdapter(hooks)`：
  - `getSnapshot()` 只返回生命周期/可见性布尔值 + `adapterVersion=1`；不含坐标、物理、DOM、AI 内部状态；dispose 后返回全 false 快照；
  - `pause`/`resume` 内部 paused 标志 + hooks 异常隔离、幂等（重复调用不重复触发 hook）；
  - `dispose` 幂等，调用 `onDispose` 并 `unregisterPetLayerAdapter(adapter)`；不销毁 PetLayer/AI 控制器本身。
- 注册表 `registry.ts`：模块级单当前适配器；重复注册同一实例无操作；替换旧适配器时尝试释放旧实例；`unregister` 按身份幂等解除；无 window/全局状态。
- PetLayer 最小接入：
  - setup 中创建 Adapter，hooks 仅回调 `hostVisible.value/settings.enabled/mounted/document.hidden` 布尔快照，以及 `onPause -> aiController.suspend()`、`onResume -> aiController.resume()`（转接第六阶段既有生命周期方法，不控制位置/物理/动画）；
  - `onMounted` 注册 Adapter，`onUnmounted` 先 `petLayerAdapter.dispose()`，再按原逻辑 `aiController.dispose()` 与清理所有既有 window/document 监听/定时器/音效/位置保存；
  - 未暴露任何 ref/组件内部变量；Runtime 不 import `PetLayer.vue`；PetLayer 位置/物理/交互/拖拽/菜单/行为执行/AI 白名单门卫完全保持原实现。

## 7. 测试命令与实际结果

> 所有结果均为最终代码实际执行输出；浏览器测试使用项目既有 Vite dev + Headless Chrome CDP 方式，未新增测试依赖。

### 7.1 阶段 7.1 核心基础设施独立测试（新增，实际通过）

脚本：`/tmp/pet7_runtime_test.js`（Vite 动态导入纯 TS 模块，无 Vue 挂载）。

命令：

```bash
python3 /tmp/run_pet7_runtime_test.py 9499 http://127.0.0.1:4020
```

实际结果：

- `STAGE7_RUNTIME ok= True total= 50 failed= 0`
- `ERRS [] EXCS []`
- 覆盖：
  - EventBus：on/emit、类型隔离、重复订阅防护、取消订阅幂等、off、监听器异常隔离、emit 中取消订阅快照、载荷白名单/敏感扩展拒绝、非法 type/handler 拒绝、clear/listenerCount、无 window 监听器注册、事件集合精确 7 类；
  - PetRuntime：初始状态、start 只生效一次与 `runtime:started` 载荷、start 幂等、重复活跃 Runtime 实例守卫、pause/resume 幂等与 Adapter 转接一次、pause/resume 事件、destroy 清理观察器/恢复 Adapter/发一次 destroyed/清空全部监听器、destroy 幂等、destroy 后不可 restart、释放后可启动新实例、无 Adapter 时安全；
  - Adapter：只读快照契约、快照随 hooks 更新、注册幂等、pause/resume 幂等、dispose 注销/幂等/释放后无副作用、替换旧 Adapter 释放、陈旧 unregister 不误清新实例、hook 异常隔离；
  - RouteObserver（fake router）：初始安全路由、start 幂等（afterEach 仅注册 1 次）、停止幂等与移除监听、路由事件脱敏、query/params 不入事件、动态 `/runs/:id` 与 `/s/:token` 脱敏、未匹配路由 `/__unmatched__`、嵌套模板拼接、相同安全模板不重复发、page 激活/停用载荷契约、停止后抑制事件/重启有效、DOM 读取次数 0；
  - RuntimeHost 单例：ensure 两次返回同一实例、启动后 ensure 仍同一 Runtime、destroy 清理（observer 停止、事件 0、afterEach hook 0、host null）、销毁后重新创建新 Runtime；
  - 全模块无 `window.addEventListener` 调用。

### 7.2 真实 App Runtime / KeepAlive / Adapter UI 集成测试（新增，实际通过）

脚本：`/tmp/test_pet7_runtime_ui.py`（真实 `App.vue`/`DefaultLayout.vue`/`PetLayer.vue` + 真实 Vue Router；仅 mock 业务 API）。

命令：

```bash
python3 /tmp/test_pet7_runtime_ui.py 9501 http://127.0.0.1:4020
```

实际结果：

- `DONE ok= True total= 14 failed= []`
- `ERRS [] EXCS []`
- 覆盖与关键输出：
  1. `runtime_app_initial_single_instance`：首次进入桌面页 Runtime 状态 `running`，唯一实例 `pet-runtime-1`、`startedAt` 固定；RouteObserver 活跃；Adapter `{adapterVersion:1, mounted:true, hostVisible:true, enabled:false, pageVisible:true}`；`__petAI` 存在；
  2. `runtime_pause_resume_adapter_ai_lifecycle`：初始 `suspended=false`；`pause()` -> `paused` + `suspended=true` + paused 事件 1 次；重复 pause 事件仍 1 次；`resume()` -> `running` + `suspended=false` + resumed 事件 1 次；重复 resume 事件仍 1 次；桌宠仍显示；
  3. `keepalive_route_changed_sequence`：真实 `/file -> /todo -> /file` 产生 `[('/', '/file'), ('/file', '/todo'), ('/todo', '/file')]`；
  4. `keepalive_page_activated_sequence`：`['/file', '/todo', '/file']`（含 KeepAlive 恢复激活，无重复）；
  5. `keepalive_page_deactivated_sequence`：`['/', '/file', '/todo']`（初始 HomeView 停用 + KeepAlive 失活，无重复）；
  6. `keepalive_payloads_only_safe_metadata`：page 事件仅 4 个允许字段，route 事件仅 5 个允许字段；
  7. `keepalive_runtime_not_recreated`：路由循环后 Runtime ID/startedAt 不变，listenerCount 保持 7，observer 活跃，route 更新为 `/file`；
  8. `route_query_redacted_in_app`：`/file?tab=shares&secret=QUERY_SECRET_VALUE` 事件仅 `/file`，事件 JSON 不含 query 名称/值；
  9. `share_token_password_redacted_in_app`：`/s/TOPSECRETSHARE123?password=SHARE_PASSWORD_XYZ` 路由/页面事件仅 `/s/:token`，JSON 不含 token/密码；
  10. `rapid_route_switch_no_duplicates_or_recreation`：快速 5 次 `/todo,/file,/todo,/file,/todo`：route 事件 5 次，激活/停用无连续重复，Runtime ID 不变，listenerCount 不变，最终 route `/todo`；
  11. `layout_unmount_page_deactivated_and_host_hidden`：clearAuth 跳 `/login`：布局卸载触发当前页 `/todo` `page:deactivated`，route `/login`，Runtime 仍 running/同一实例，Adapter `hostVisible:false,pageVisible:false`，observer 活跃；
  12. `layout_remount_reactivates_without_new_runtime`：恢复登录回 `/file`：页面 `/file` 重新激活，Adapter 可见性恢复 true，Runtime ID/监听器数不变，无新 Runtime 创建；
  13. `app_unmount_petlayer_adapter_runtime_cleanup`：真实 `document.querySelector('#app').__vue_app__.unmount()` 后：`window.__petRuntime` 删除；捕获的 Runtime 状态 `destroyed`；Adapter `getAdapter()===null`；事件 listenerCount 0；observer inactive；注册表 `getPetLayerAdapter()===null`；`getPetRuntimeHost()===null`；`aiDisposedAfter===true`；`window.__petAI===undefined`；卸载事件包含 `page:deactivated:'/file'` 与 1 次 `runtime:destroyed`；无 unhandled；
  14. `runtime_ui_no_console_errors_or_js_exceptions`：全程 0 Console Error / 0 JS Exception（Vue 警告也为 0）。

### 7.3 既有第六阶段专项测试回归

- **Mock 纯逻辑测试 55 项**（`/tmp/pet_ai_pure_test.js`）：
  - `MOCK_PURE ok= True total= 55 failed= []`
  - `ERRS [] EXCS []`
- **Mock UI 测试 31 项**（`/tmp/test_pet2d_s6_ai_ui.py`）：
  - `DONE ok= True checks= 31 failed= []`
  - `no_console_errors []`、`no_js_exceptions []`
- **真实 Provider 专项测试 33 项**（`/tmp/run_http_provider_test.py 9499 http://127.0.0.1:4020`）：
  - `HTTP_PROVIDER ok= True total= 33 failed= 0`
  - `ERRS [] EXCS []`
- **默认真实 Provider UI 集成测试 7 项**（`/tmp/test_pet2d_s6_real_ui.py`）：
  - `DONE ok= True total= 7 failed= []`
  - `ERRS [] EXCS []`
  - 默认 Http Provider 请求 `/api/pet/think`、执行 `look`、网络失败回退本地 `stretch/idle` 均保持正常。

### 7.4 原有 65 项桌宠回归

- 命令：Vite dev + Headless Chrome 运行 `/tmp/test_pet2d_s6_formal.py`。
- 最终重跑结果：
  - `DONE ok= True checks= 65 failed= []`
  - `RECORD console {"errors": [], "warnings": [], "exceptions": []}`
  - `no_console_errors []`、`no_js_exceptions []`
- 透明记录：该既有脚本首轮重跑时，初始快照恰逢 PetLayer 既有 800–1800ms 随机本地行为触发，捕获到 `walk` 导致 2 项初始 `idle` 断言（`pet_displayed`、`pet_uses_pet2d_controlled`）失败，其余 63 项通过；同代码重跑 65/65 全部通过，无功能回归。该波动为既有 65 脚本初始快照时序与本地随机行为竞态，未修改既有测试脚本。

### 7.5 构建与门禁

| 检查 | 实际结果 |
|---|---|
| UI Token 检查 `node scripts/check-ui-tokens.mjs` | 通过（exit 0）：`UI 设计系统门禁通过：无硬编码颜色、无业务侧 Element Plus 直引、无 legacy 控件类` |
| `vue-tsc --noEmit` | 通过（exit 0） |
| `pnpm build` | 通过（exit 0）；`✓ built in 15.83s` |
| 生产 dist 隔离 | 仅 11 张 `calico-cat` WebP；禁止 `.glb`/测试页/`usagi`/`trump`/`character-design`/`sprite-pet` 文件 0；`__petRuntime`:0、`__petAI`:0、`MockPetAIProvider`:0、`mock network error`:0、`UnavailablePetAIProvider`:0、`pet2d-lab`:0、`pet2d-local`:0、`GLTFLoader`:0、`three.module`:0；`/api/pet/think`:1、`pet AI request timeout`:1、`pet AI request failed`:1（与阶段 6 结论一致，新增 Runtime 基础设施已进入生产包但 DEV 探针已裁剪） |

## 8. 回归结果汇总

| 测试 | 实际结果 |
|---|---|
| 阶段 7.1 核心基础设施独立测试 | 通过：50/50，0 Console Error / 0 Exception |
| 阶段 7.1 真实 App Runtime/KeepAlive/Adapter UI 测试 | 通过：14/14，0 Console Error / 0 Exception |
| Mock 纯逻辑 | 通过：55/55 |
| Mock UI | 通过：31/31，0 Console Error / 0 JS Exception |
| 真实 Provider 专项 | 通过：33/33 |
| 真实 Provider UI | 通过：7/7 |
| 原有 65 项桌宠回归 | 最终通过：65/65，0 Console Error / 0 JS Exception（首轮有一次既有初始随机 walk 时序波动，见 §7.4） |
| UI Token / vue-tsc / pnpm build | 全部通过 |
| 生产构建隔离检查 | 通过（无 DEV hook/Mock/测试页/第三方素材/3D；真实接口字符串保留） |

未修改 Go/SQLite/第六阶段 AI 文件/角色素材；第六阶段 AI 默认关闭、失败回退本地规则、单请求/节流/缓存/退避、暂停/恢复/销毁逻辑在回归中均保持正常。

## 9. 性能与内存检查

实际检查/测试结果：

- **新增代码体积**：11 个模块共 758 行 TS；无新增依赖、无额外打包器/总线库。
- **无定时器/全局监听/持久化**：静态 grep 检查新增 `platform/events/`、`living-pet/{runtime,awareness,adapter}/` 无 `setInterval` / `setTimeout` / `requestAnimationFrame` / `window.addEventListener` / `document.addEventListener` / `localStorage` / `sessionStorage` / `indexedDB` / `BroadcastChannel` / `document.querySelector*` / `innerText` / `textContent` 读取；唯一匹配为读取 `router.currentRoute.value`（Vue Router API）。
- **无 window 额外监听**：核心测试对 `window.addEventListener` 打桩计数，EventBus/Runtime/RouteObserver/Adapter 全套操作期间新增 0 次；App 根 DEV 探针仅 1 个 `window.__petRuntime` 属性且 App 卸载删除、生产构建已裁剪。
- **监听器/观察器计数**：
  - RouteObserver `start()` 幂等，afterEach 注册数 1；stop 后 0；App 卸载后 `isStarted()===false`、afterEach hook 0；
  - 测试订阅的 7 个事件监听在 KeepAlive 路由循环、快速 5 次切页、登录布局卸载/恢复中始终为 7；App 卸载 `destroy()` 后 listenerCount=0；
  - Adapter 注册表单活跃实例，App 卸载后 `getPetLayerAdapter()===null`、RuntimeHost 单例释放为 null。
- **事件/缓存规模**：
  - 每次路由切换最多 1 条 `route:changed` + 1 条 `page:deactivated` + 1 条 `page:activated`（本次 `/file→/todo→/file` 共 9 条，载荷仅标量/短字符串，无大对象、无快照引用、无持久化 ring）；
  - EventBus `emit` 遍历监听器快照，`on`/`off`/`clear` 为 Set/Map 操作；无全局循环订阅；
  - KeepAlive 缓存 key 使用 `WeakMap<页面组件对象, number>`，键数量受组件类型数量限制，不随路由切换增长；边界组件透明渲染不增加 DOM 节点；
  - Runtime 实例数始终 1（同一页面生命周期），快速切页/KeepAlive 恢复不递增；App 卸载后实例/监听器/注册表全部释放。
- **运行时行为回归**：65 项回归中的 rAF/定时器探针（loop_baseline/visibility_cycles）无异常增长；KeepAlive 页面切换无重复激活/停用事件；无 Console Error/Unhandled Rejection。
- 未做 heap snapshot 级别的内存基准（无测试依赖；阶段 7.1 模块无数据缓存/定时器/订阅堆积，已通过监听器与实例计数检查）。

## 10. 未解决问题

1. **范围限制（阶段 7.1 任务书范围）**：文档 §13 阶段 7 中提到的用户活动/空闲感知、`apiCall` 业务事件桥、最小功能开关设置入口未在本次 7.1 实现；本次严格只交付任务书要求的 Runtime / EventBus / RouteObserver / KeepAlive / PetLayerAdapter 基础设施，无新增用户可见能力。后续阶段按评审继续。
2. **事件命名与后续阶段对齐**：本次按任务书最小事件集合使用 `runtime:*`、`route:changed`、`page:activated/deactivated`；架构报告 §7.3 规划了更完整事件表（如 `pet.interaction`、`world.geometry.updated` 等），后续阶段新增事件时应统一评审补全类型与载荷白名单，不修改本阶段已稳定契约。
3. **KeepAlive 覆盖范围**：仅 `DefaultLayout` `.main` 的主页面 `RouterView` 使用 KeepAlive 边界；命名侧栏 `RouterView name="sidebar"` 原本无 KeepAlive，未改动；页面激活/停用事件针对主页面。
4. **页面生命周期路由边界**：RouteObserver 只为安全路由模板变化发 `route:changed`（保护隐私不暴露 query/动态参数实际值）；纯 query 变化/同模板动态参数切换不会重复发事件，若后续业务需要参数驱动能力需走独立安全通道/评审，不得把 params/query 注入事件。
5. **Runtime 路由资格（ADR-10 V1 范围）**：`PetLayer.hostVisible` 原有 V1 范围保持不变；阶段 7.1 新基础设施不发起任何网络/几何/AI/Overlay/Care；在 `/login`、`/s/`、`/m` 下不挂载 DefaultLayout 页面边界，KeepAlive 边界卸载会发 page 停用、Adapter 快照反映 `hostVisible:false`。当前 App 根仍持有被动 Runtime 基础设施实例并发布安全路由元数据；若评审进一步要求在 `/login` 直接入口完全不初始化 Runtime 对象，需要后续 App 挂载资格门控评审（不影响当前无功能请求/无感知数据/无用户可见行为）。
6. **单标签内存与跨标签**：EventBus 为单标签内存总线；多标签 leader/BroadcastChannel 属阶段 17，不在本阶段。
7. **既有 65 项脚本初始快照时序波动**：首轮重跑出现一次既有本地随机行为（800–1800ms）抢先于初始 idle 快照的测试时序波动，重跑 65/65 通过；未修改既有回归脚本。
8. **前端独立测试脚本位置**：新增阶段 7.1 核心测试/UI 测试脚本位于 `/tmp/`（与项目既有 CDP 测试方式一致），未新增测试依赖或仓库内测试目录；命令与结果已完整记录，后续如需 CI 可评审固化。

## 11. 是否满足阶段验收标准

**满足阶段 7.1 验收标准**：

- ✅ `PetRuntime` 独立存在，start/pause/resume/destroy 幂等，单活跃实例守卫 + Host 单例防重复，不控制 DOM/坐标/物理/动画，不调用 AI 模型，不处理业务权限，不替代 PetLayer；
- ✅ `PetEventBus` 类型安全 on/off/emit/取消订阅/重复订阅防护/Runtime 销毁清理/监听器异常隔离/无循环引用/无全局 window 监听/无新依赖；载荷仅安全元数据且总线侧白名单校验；
- ✅ `RouteObserver` 使用现有 Vue Router，识别路由变化与 KeepAlive activated/deactivated，支持页面卸载，监听器幂等注册/取消，安全路径脱敏不泄漏 token/query/params，不读 DOM/输入框；
- ✅ `PetLayerAdapter` 窄接口、生命周期转接、默认兼容 PetLayer 原有逻辑与最终控制权；未暴露大量 ref/内部变量；未重写 PetLayer；
- ✅ 首次进入 Runtime 单实例；KeepAlive 失活/恢复与布局卸载/恢复正确；App 卸载时 Adapter/注册表/Runtime/RouteObserver/事件总线全部清理，AI 控制器原销毁逻辑正常；重复 pause/resume 无重复副作用；快速切换无重复订阅/事件泄漏；
- ✅ 新增独立测试 50 + UI 14 项全部通过；既有 Mock 55/UI 31/真实 Provider 33/真实 UI 7/原有 65/UI Token/vue-tsc/pnpm build/生产隔离全部通过；
- ✅ 未新增用户可见能力，未越界开发阶段 8+、未改 Go/SQLite/素材/依赖/现有 AI 接口，未提交/推送/部署。

已停止，等待 ChatGPT 审核；不自行开展阶段 7.2 或其他后续功能。
