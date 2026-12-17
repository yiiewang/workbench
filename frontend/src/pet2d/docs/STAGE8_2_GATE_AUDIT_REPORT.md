# 阶段 8.2 补充审查报告：UIWorldObserver 桌宠启用状态门控审计

> 日期：2026-12-16  
> 审查性质：针对性源码审查，仅检查 `settings.enabled` 与 `UIWorldObserver` 的采集门控问题。  
> 审查方式：静态阅读实际源码并沿调用链追踪；**未修改任何业务代码、测试代码、FeatureFlag 默认值/持久化结构、PetLayer/Pet2D、PetRuntime、UIWorldObserver 或架构文档；未新增依赖；未执行 Git commit/push/部署；未运行新的浏览器测试**。  
> 结论标记约定：**PASS** = 代码证据充分，行为符合预期；**FAIL** = 代码证据表明存在问题；**UNKNOWN** = 当前无法从代码确认（未实测/仓库外因素）。  
> 归档说明（2026-12-17）：本报告为阶段 8.2-R1 修复前的历史审查记录，所列 FAIL 项已由 8.2-R1 修复并通过独立验收；阶段 8.2 已于 2026-12-17 正式验收通过。原始审查内容保留不变，最终状态见 `frontend/src/pet2d/docs/STAGE8_2_R1_FIX_REPORT.md` 与 `frontend/src/pet2d/docs/STAGE8_3_DESIGN_PREP_REPORT.md`；阶段 8.3 已正式决策为方案 C（`DEFERRED / NOT IMPLEMENTED`），见 `frontend/src/pet2d/docs/STAGE8_3_ARCHITECTURE_DECISION.md`。

---

## 审查结论摘要

| # | 审查问题 | 结论 | 核心依据 |
|---|---|---|---|
| 1 | `settings.enabled=true→false` 时是否停止采集 | **FAIL** | `PetLayer` 仅本地 watcher 处理；状态未传到 RuntimeHost/Observer；Observer 只检查 `uiWorldGeometry` + Runtime `running` |
| 2 | 桌宠关闭时 `ResizeObserver` 是否断开 | **FAIL** | `disconnectResizeObserver()` 只在 `detachDomObservation()` 中被调用，桌宠关闭不会触发 |
| 3 | 桌宠关闭时 `IntersectionObserver` 是否断开 | **FAIL** | 同上，Observer 未被停用 |
| 4 | scroll/resize/visibilitychange 监听如何处理 | **FAIL** | 全部保留，未移除 |
| 5 | 待执行 100ms 定时器是否清理 | **FAIL** | `cancelRefresh()` 未触发；定时器到期后 `flush()` 仍会测量 DOM 并写入快照 |
| 6 | 已生成快照是否立即清空 | **FAIL** | 保留并继续更新；`getSnapshot()` 仍返回 |
| 7 | DOM 引用是否释放 | **FAIL** | `layoutRoot/regionElements/regionMarkers/ioRatios` 仅在 `detachDomObservation()` 清空，关闭桌宠不调用 |
| 8 | 关闭桌宠后是否有继续采集路径 | **FAIL** | 只要 `uiWorldGeometry=true`、Runtime running、路由允许、页面可见，所有事件/定时器路径继续工作 |
| 9 | 桌宠关闭时调用链属于哪类停止 | **FAIL** | **完全没有停止**（不是立即停止，也不是等待下一次事件才停止） |
| 10 | 桌宠重新开启时是否通知 Runtime/Observer | **FAIL** | `settings.enabled` watcher 仅恢复 PetLayer 本地逻辑；无任何通知；Adapter 无订阅；RuntimeHost 只订阅 FeatureFlags |
| 11 | `uiWorldGeometry=false` 时重新开启桌宠是否保持停止 | **PASS** | 重新开启不会开启 `uiWorldGeometry`；Observer 仍因开关关闭而停止 |
| 12 | `uiWorldGeometry=true` 时重新开启是否按路由恢复 | **FAIL** | 关闭期间本来就未停止；若因其他原因停止，重新开启不会触发 `sync/resume`；重新开启不强制刷新/清理旧快照 |
| 13 | 是否可能重复创建 Observer 实例 | **PASS** | Host 单例 + 仅一处 `new UIWorldObserver`；桌宠开关不重建 Host/Runtime/PetLayer 组件 |
| 14 | 重新开启是否重复注册监听器/泄漏资源 | **PASS（无新增）/ FAIL（总体）** | 开关切换没有调用 Observer，因此不会重复注册；但关闭期间未清理的资源一直存在 |
| 15 | `settings.enabled` 与 `uiWorldGeometry` 持久化是否互相修改 | **PASS** | 两套独立 storage key；`PetLayer` 只写 `wb-pet-settings`，关闭/开启桌宠不调用 `FeatureFlags.setFlag` |
| 16 | 两个开关的行为独立性（关闭桌宠+开启几何应停止） | **FAIL** | 见上：桌宠关闭无法阻止几何采集；其他三行符合预期 |
| 17 | 现有测试是否覆盖关闭桌宠门控 | **FAIL** | 8.2 核心测试无 Adapter/settings；8.2 UI 测试固定写入 `enabled:true`；无关闭桌宠相关断言 |
| 18 | 是否需要修复 | **FAIL（需要修复）** | 需补齐 Observer 侧 enabled 门控、RuntimeHost 的 Adapter 连接，以及桌宠状态变化的即时窄通知 |

---

## 1. 审查范围与文件清单

**范围确认【PASS】**：本次严格按任务书只检查桌宠启用状态门控与实际调用链，未修改代码/测试/配置/文档（本报告为唯一新增文件）；未进行浏览器运行时实验，以下代码路径结论均来自当前源码，运行时实测项在 §7/§8 中明确标注 `UNKNOWN`。

| 文件 | 审查相关职责/关键位置 | 状态/说明 |
|---|---|---|
| `frontend/src/living-pet/world/UIWorldObserver.ts` | 选项 `33-47`、构造函数 `119-131`、`sync()` `136-172`、`pause()` `175-178`、`dispose()` `181-185`、`getSnapshot()` `190-195`、门控 `228-247`、订阅 `327-340`、事件处理 `370-431`、页面激活/停用 `433-470`、监听器管理 `474-605`、调度 `604-623`、观察器绑定 `702-743`、`flush()`/快照写入 `748-854` | **FAIL**：无任何 `settings.enabled`/Adapter `enabled` 判断或依赖 |
| `frontend/src/living-pet/world/UIWorldPolicy.ts` | 路由/白名单/排除/量化策略纯函数 | **PASS（范围确认）**：无 settings/Adapter 引用，不承担桌宠启用门控 |
| `frontend/src/living-pet/world/UIWorldSnapshot.ts` | `UIWorldGeometryReadPort` `20-28` | **PASS（范围确认）**：只暴露 `getSnapshot()`，无门控逻辑；`getSnapshot()` 的实际门控在 Observer `190-195` |
| `frontend/src/living-pet/world/UIWorldRegion.ts` | 区域/量化常量 | **PASS（范围确认）**：无门控相关代码 |
| `frontend/src/living-pet/runtime/PetRuntimeHost.ts` | Host 单例 `57-60`；`getAdapterSnapshot` 定义 `72`；能力构造 `73-97`；capabilities `98-103`；FeatureFlags 订阅 `114-122`；销毁 `134-141` | **FAIL**：只把 `getAdapterSnapshot` 传给 `ActivityObserver`（`84`），未传给 `UIWorldObserver`（`92-97`）；只订阅 FeatureFlags，不订阅 Adapter/桌宠状态 |
| `frontend/src/living-pet/runtime/PetRuntime.ts` | `start()` `49-65`、`syncCapabilities()` `68-77`、`pause()` `80-86`、`resume()` `88-95`、`destroy()` `101-119`、adapter 调用 `121-135` | **FAIL（关联）**：Runtime 只有能力层 sync/pause/resume，没有桌宠 `settings.enabled` 输入源；`pause/resume` 仅由外部显式调用 |
| `frontend/src/living-pet/runtime/FeatureFlags.ts` | storage key `7`、默认 flags `18-26`（`uiWorldGeometry:false` `24`）、`setFlag` `93-108`、`subscribe` `111-120`、`readFlags` `127-146`、`persist` `148-159` | **PASS（开关隔离）**：`uiWorldGeometry` 独立存储/独立布尔；无桌宠 enabled 联动 |
| `frontend/src/platform/events/types.ts` | `PET_FEATURE_KEYS` 包含 `uiWorldGeometry` | **PASS（范围确认）**：与桌宠设置无关 |
| `frontend/src/living-pet/adapter/types.ts` | `PetLayerAdapterSnapshot` `9-15`（`enabled` `13`）、Hooks `17-30`、Adapter 接口 `32-41` | **FAIL（通知缺口）**：只有 `getSnapshot()` 和 pause/resume/dispose，无状态变化订阅/通知 |
| `frontend/src/living-pet/adapter/PetLayerAdapter.ts` | `getSnapshot()` `28-38`（`enabled` `35`）、`pause()` `40-48`、`resume()` `50-58`、`dispose()` `60-70` | **FAIL（通知缺口）**：只在被调用时读取 hook 布尔值；无 watcher/订阅/emit；`pause/resume` 是 Runtime→Adapter 方向 |
| `frontend/src/living-pet/adapter/registry.ts` | 单适配器注册 `7-30` | **PASS（单实例）**：无重复适配器；无状态订阅能力 |
| `frontend/src/components/pet/PetLayer.vue` | `PetSettings` `37-45`、`loadSettings` `110-132`、`settings` reactive `135`、Adapter hooks `350-366`、设置持久化 watcher `1317-1322`、`enabled` watcher `1324-1348`、`closePet` `996-1004`、模板 `1482-1499`、Switch `1573`、`onMounted` `1410-1412`、`onUnmounted` `1449-1452` | **FAIL**：`settings.enabled` 变化只被 PetLayer 本地 watcher 消费；不通知 RuntimeHost/Observer；模板仅切换 launcher/pet-layer，组件不卸载，Adapter 仍注册 |
| `frontend/src/App.vue` | Host 创建 `20`、Runtime 启动 `25-26`、DEV pause/resume `50-51`、卸载 `63-69` | **FAIL（调用链）**：Runtime 启动不依赖桌宠 `settings.enabled`；没有把桌宠状态变化连接到 Runtime/Observer |
| `frontend/src/pet2d/docs/STAGE8_1_DESIGN_REPORT.md` | 设计门控要求 `520`、`540-541`、`551`、`558`、待确认通知缺口 `624` | **FAIL（设计未落地）**：8.1 已明确提出 AdapterSnapshot.enabled 门控与窄通知待评审，但 8.2 实现未落实 |
| `frontend/src/pet2d/docs/STAGE8_2_IMPLEMENTATION_REPORT.md` | 门控实现说明 `152`；与 8.1 差异 `315`；遗留风险 `325` | **FAIL（已知风险未修复）**：报告已承认“未依赖 settings.enabled/AdapterSnapshot，关闭桌宠不会即时停止采集” |
| `/tmp/pet8_2_core_test.js`、`/tmp/test_pet8_2_ui.py` | 阶段 8.2 现有测试脚本 | **FAIL（覆盖缺口）**：核心测试无 Adapter/enabled；UI 测试固定 `enabled:true`，无关闭/重开桌宠门控断言 |

---

## 2. `settings.enabled` 状态变化的真实调用链

### 2.1 关闭桌宠（`true → false`）的实际链路

```text
用户点击“关闭宠物”菜单 (PetLayer.vue:1557) 或设置 Switch v-model (PetLayer.vue:1573)
        │
        ▼
PetLayer 本地响应式 settings.enabled 变为 false
  - closePet(): settings.enabled = false (PetLayer.vue:996-1004)
  - 设置对象为组件内 reactive(loadSettings()) (PetLayer.vue:110-135)
        │
        ├─▶ deep watcher: localStorage.setItem('wb-pet-settings', ...) (PetLayer.vue:1317-1322)
        │   【PASS】仅持久化 wb-pet-settings
        │
        └─▶ watch(() => settings.enabled) (PetLayer.vue:1324-1348)
              false 分支 (1338-1347):
                aiController.suspend()
                clearNextTimer()
                closeMenu()
                hideSpeech()
                stopMeow()
                suspendPetState()
                pet2dLabel.value = ''
                stopLoop()
        │
        ✗ 没有调用 RuntimeHost / Runtime.pause / Runtime.syncCapabilities
        ✗ 没有调用 UIWorldObserver.pause / sync / dispose / teardownAll
        ✗ 没有通知 PetLayerAdapter 或 RuntimeHost
        ▼
PetLayer 模板 v-if/v-else 切换为 launcher (PetLayer.vue:1482-1499)
  - 组件仍挂载；onMounted 注册的 Adapter 仍在 registry (1410-1412)
  - Adapter getSnapshot() 下次被读取时才会返回 enabled:false (353-356)
        ▼
PetRuntimeHost / UIWorldObserver 保持原状，无任何调用
```

**逐项结论：**

- **【FAIL】最先感知状态变化的模块**：`PetLayer.vue` 本地 Vue `reactive` + `watch(() => settings.enabled)`（`1324-1348`）；`settings` 是组件局部对象（`135`），不是全局 store/EventBus 状态。
- **【FAIL】状态是否传递到 `PetRuntimeHost`**：否。`PetRuntimeHost` 只订阅 `features.subscribe(...)`（`PetRuntimeHost.ts:114-122`），没有 settings/enabled 监听；其 `getAdapterSnapshot`（`72`）仅传给 `ActivityObserver`（`84`），未传给 `UIWorldObserver`（`92-97`）；没有从 `settings.enabled` 到 Host 的 EventBus 事件或函数调用。
- **【FAIL】是否立即调用 `UIWorldObserver` 停止/暂停**：否。`UIWorldObserver.pause()`（`175-178`）只由 `PetRuntime.pause()`（`PetRuntime.ts:80-86`，`pauseCapabilities()` `137-145`）调用；`sync()`（`136-172`）只在 Runtime start/resume/FeatureFlags 变化时由 Host 调用（`App.vue:25-26`、`PetRuntime.ts:63-64, 89-95`、`PetRuntimeHost.ts:114-122`）；桌宠关闭不触发其中任何调用。
- **【FAIL】`PetLayerAdapter` 是否通知**：否。Adapter 只有 `getSnapshot()`（`PetLayerAdapter.ts:28-38`）与 `pause/resume/dispose`（`40-70`），没有状态订阅/回调；Adapter 的 `getSnapshot()` 内部 `enabled` 来自 `PetLayer.vue:355`，但只在被读取时计算。
- **【PASS】localStorage 持久化隔离**：`settings.enabled` 只写入 `wb-pet-settings`（`PetLayer.vue:1317-1322`）；FeatureFlags 使用独立 `wb-pet-feature-flags`（`FeatureFlags.ts:7,148-155`），关闭桌宠不写 FeatureFlags。
- **【FAIL】结论分类**：桌宠关闭时 Observer 属于**完全没有停止**（既非立即停止，也非等待下一次事件才停止；关闭动作对 Observer 没有任何可观察影响）。

### 2.2 重新开启桌宠（`false → true`）的实际链路

```text
用户开启设置 Switch (PetLayer.vue:1573) 或写回 settings.enabled=true
        │
        ▼
PetLayer 本地 reactive settings.enabled = true
        ├─▶ deep watcher 持久化 wb-pet-settings (1317-1322)
        └─▶ watch(() => settings.enabled) true 分支 (1326-1337):
              nextTick → restorePosition / loadSelectedCharacter /
              aiController.resume (若 aiEnabled) / scheduleNext / syncLoop
        │
        ✗ 没有调用 Runtime.syncCapabilities / world.sync / world.resume
        ✗ 没有通知 Adapter/Host 桌宠状态变化
        ✗ 没有修改 FeatureFlags.uiWorldGeometry
        ▼
UIWorldObserver 保持关闭期间原有状态（若此前从未停止，则继续采集）
```

- **【FAIL】Runtime 是否能感知重新开启**：不能。`PetRuntimeHost`/`PetRuntime`/`UIWorldObserver` 均无 `settings.enabled` 或 Adapter 变化回调；`Adapter.getSnapshot()` 的 `enabled:true` 不会自动触发任何 Runtime 逻辑。
- **【PASS】`uiWorldGeometry=false` 时是否保持停止**：是。重新开启不调用 `FeatureFlags.setFlag('uiWorldGeometry', true)`；Observer 的 `isRuntimeAndFeatureActive()`（`UIWorldObserver.ts:244-247`）仍因 `safeFlag()===false` 而为 false；`getSnapshot()` 返回 null（`190-195`）。
- **【FAIL】`uiWorldGeometry=true` 时按路由恢复**：如果 Observer 从未因桌宠关闭而停止，它本来就处于采集状态（允许路由下），不存在“重新恢复”；如果它因独立原因（route disabled、页面隐藏、Runtime pause、flag 关闭、Runtime destroy）停止，桌宠重新开启**不会**触发重解析/恢复；可见性、路由、开关、运行时的恢复仍由各自事件决定。
- **【FAIL】是否读取过期快照**：关闭期间并没有清空/冻结快照；如果关闭期间无事件触发刷新，`capturedAt` 可能是关闭前时间；重新开启不会触发 Observer 刷新，快照会继续以旧内容/旧时间戳保留到下一次 resize/scroll/route/page 事件。若因页面隐藏/路由禁用/pause/flag 关闭清空则返回 null，不会复用旧对象，但这不是桌宠门控的功劳。
- **【PASS】是否会重复创建 Observer/监听器**：桌宠开关不重建 `PetLayer`（模板仅切换节点 `1482-1499`）、不重建 Host（`ensurePetRuntimeHost` 复用现有实例 `PetRuntimeHost.ts:57-60`）且仅一处 `new UIWorldObserver`（`92-97`）；开关动作不调用 Observer，因此不会产生多个实例或重复注册。`ensureSubscription` 也有 Map 去重（`UIWorldObserver.ts:342-349`）。
- **【FAIL】总体资源泄漏**：重新开启本身不会新增泄漏，但因为关闭时根本未清理，关闭期间资源一直存在；若未来只补 getter 而不补即时通知，会出现“关闭后下次事件才停、重开后下次事件才恢复”的不满足“立即停止/恢复”的窗口。

---

## 3. 桌宠关闭时 Observer 的实际行为

**总判定【FAIL】**：`settings.enabled` 从 `true` 变为 `false` 时，Observer **完全没有停止**。源码中没有 `settings`、`AdapterSnapshot`、`enabled` 门控引用（对 `frontend/src/living-pet/world/*.ts` 的搜索仅命中 `getSnapshot` 方法名/端口名，无 `enabled`/Adapter/settings 字段）。

| 资源/行为 | 关闭桌宠时实际行为 | 证据 | 结论 |
|---|---|---|---|
| EventBus 订阅 | 保留（合格路由活跃页 3 个：`route:changed`、`page:activated`、`page:deactivated`；disabled 路由 1 个） | `UIWorldObserver.ts:327-340`；只由 `teardownAll()` `460-470`/`syncEventSubscriptions` 清理，关闭桌宠不触发 | **FAIL** |
| `ResizeObserver` | 保持连接（观察布局根 + 白名单区域） | 创建/observe `UIWorldObserver.ts:702-705`（实际创建自 `setupDomObservation`，见 `702-705`）；仅 `disconnectResizeObserver()` `558-567` 经 `detachDomObservation()` `593-602` 断开；桌宠关闭不调用 | **FAIL** |
| `IntersectionObserver` | 保持连接（观察白名单区域） | 创建/observe `UIWorldObserver.ts:708-722`；仅 `disconnectIntersectionObserver()` `569-578` 经 `detachDomObservation()` 断开 | **FAIL** |
| 限域 `scroll` 监听 | 保留（布局根 + 授权区域祖先链） | 绑定 `UIWorldObserver.ts:724-743`；移除仅 `removeScrollListeners()` `580-590` 经 `detachDomObservation()`；桌宠关闭不触发 | **FAIL** |
| `window resize` 监听 | 保留（passive，单实例） | `ensureResizeListener()` `496-505`；移除 `removeResizeListener()` `507-516` 仅 `detachDomObservation()` 调用 | **FAIL** |
| `visibilitychange` 监听 | 保留 | `ensureVisibilityListener()` `474-483`；移除 `removeVisibilityListener()` `485-494` 仅 `deactivatePage`/`teardownAll` 调用 | **FAIL** |
| 待执行 100ms 合并定时器 | 不取消；到期 `flush()` 继续读取 DOM、计算并写入快照 | `scheduleRefresh()` `604-616` 只判断 disposed/pageActive/hidden/`isRuntimeAndFeatureActive()`；`flush()` `748-854` 写入 `this.snapshot = nextSnapshot`（`853`）；关闭桌宠不改这些条件/不调用 `cancelRefresh()`（`618-623`） | **FAIL** |
| 已生成快照 | 不清空；`getSnapshot()` 继续返回；后续刷新增加 `revision` | `getSnapshot()` `190-195` 只检查 disposed/feature+runtime/pageActive/hidden；`snapshot` 清空只在 `deactivatePage()` `455`/`teardownAll()` `465`/隐藏分支 `413,780`/disabled `flush` 分支；桌宠关闭不触发 | **FAIL** |
| DOM 引用 | 不释放；`layoutRoot/regionElements/regionMarkers/ioRatios` 保留 | 字段（`UIWorldObserver.ts` 实例字段区 `107-117`），清空仅在 `detachDomObservation()` `598-601`；桌宠关闭不调用 | **FAIL** |
| `pageEpoch` | 不递增，旧页/旧回调失效机制不因桌宠关闭触发 | `activatePage()` `437` 递增；关闭桌宠不调用 | **FAIL** |
| `flush()`/监听器回调门控 | 只检查 `disposed/pageActive/hidden/isRuntimeAndFeatureActive()`，全部与桌宠启用无关 | `isRuntimeAndFeatureActive()` `244-247` = `safeFlag() && safeRuntimeRunning()`；`scheduleRefresh()` `605-609`；`flush()` `749-753`；`handleWindowResize` `518-521`、`handleScroll` `523-526`、`handleResizeObserver` `528-535`、`handleIntersection` `537-556`、`handleVisibilityChange` `406-431` 均无 enabled 检查 | **FAIL** |

### 3.1 关闭桌宠后仍继续采集的具体路径【FAIL】

1. **关闭时正好有待执行 100ms timer**：`scheduleRefresh()` 已在 `604-616` 注册的 timer 到期后直接执行 `flush()`；`flush()` 通过 `isRuntimeAndFeatureActive()`（flag=true、Runtime running）与页面检查（pageActive、!hidden），继续 `collectApprovedRegions`（`643-666`）、`getBoundingClientRect`/`getComputedStyle`（`805-820`）、写新快照（`842-853`）。
2. **RO/IO/scroll/resize 触发**：`handleResizeObserver`/`handleIntersection`/`handleScroll`/`handleWindowResize` 均只检查 `pageActive/hidden` 及 Runtime/flag，随后 `scheduleRefresh()`；关闭桌宠后这些监听和观察器仍存在，事件继续产生新快照。
3. **页面/路由事件**：`handlePageActivated`（`383-398`）对允许路由调用 `activatePage()`；`handleVisibilityChange` visible 分支（`416-430`）重新 `scheduleRefresh()`；`route:changed` 仍会清理旧页并等待新页激活，允许路由继续采集。
4. **初始启动即为关闭状态**：`PetLayer.vue:110-117` 默认 `enabled:false`（无存储时）；`PetLayer` 仍于 `onMounted` 注册 Adapter（`1410-1412`），`App.vue:25-26` 仍启动 Runtime；若 `uiWorldGeometry=true`，`UIWorldObserver.sync()`（`136-172`）不读取 Adapter，直接在允许路由激活页面并采集。**即使用户从未启用桌宠，只要 flag 为 true 就会采集**（代码路径可证）。
5. **没有找到任何“关闭桌宠时停止”的路径**：`PetLayer` watcher（`1324-1348`）只清理本地 AI/菜单/定时/动画/loop；`PetRuntimeHost`（`57-141`）只管理 FeatureFlags/Behavior provider/Runtime destroy；`PetRuntime`（`49-155`）只响应显式 `start/pause/resume/destroy`；全仓搜索未发现 `settings.enabled` 到 Runtime/Observer 的调用或事件。

---

## 4. 桌宠重新开启时 Observer 的实际行为

| 检查项 | 实际行为/证据 | 结论 |
|---|---|---|
| Runtime 感知重新开启 | `PetLayer` watcher true 分支（`1324-1337`）只做本地恢复（`restorePosition`、`loadSelectedCharacter`、AI resume、`scheduleNext`、`syncLoop`）；无 RuntimeHost/Observer 调用；Host 只订阅 FeatureFlags（`PetRuntimeHost.ts:114-122`） | **FAIL** |
| `uiWorldGeometry=false` 保持停止 | 重新开启不写 `uiWorldGeometry`（`PetLayer` watcher 无 FeatureFlags 调用；storage key 独立 `FeatureFlags.ts:7`）；Observer `isRuntimeAndFeatureActive()`（`244-247`）因 flag=false 保持 false，`getSnapshot()` 返回 null（`190-195`） | **PASS** |
| `uiWorldGeometry=true` 按当前路由策略恢复 | 没有恢复调用；关闭期间 Observer 未停止（继续采集）；若之前因路由/隐藏/pause/flag 关闭被清理，重新开启不会调用 `world.sync()`；只有各自独立事件（route/page/visibility/flag/runtime resume）才会恢复 | **FAIL** |
| 是否重复注册监听器/Observer | 桌宠开关不重建 PetLayer 组件（模板 `v-if/v-else` `1482-1499` 仅切换子节点，onMounted/onUnmounted `1410-1412/1449-1452` 不触发）、不重建 Host（`PetRuntimeHost.ts:57-60` 单例、`92-97` 单例 world），开关不调用 Observer，因此不会重复注册/产生多实例 | **PASS** |
| 是否读取过期快照 | 关闭期间快照被保留且可能持续更新；若关闭后无任何事件，快照停留于关闭前 `capturedAt`；重新开启不强制刷新、不递增 `pageEpoch`、不清空旧快照；重新开启后第一次 `getSnapshot()` 可直接读到旧快照，直到下一次事件刷新 | **FAIL** |
| 是否存在资源泄漏 | 开关切换不创建新资源；但关闭期间 RO/IO/scroll/resize/visibility 监听、EventBus 订阅、DOM 引用/快照/定时器全部未清理（应为关闭即释放） | **FAIL** |

---

## 5. 两个开关的独立性检查结果

**逻辑预期 vs 实际对照表：**

| 桌宠开关 `settings.enabled` | 几何开关 `uiWorldGeometry` | 预期行为 | 实际行为 | 结论 |
|---|---|---|---|---|
| 关闭 | 关闭 | 停止采集 | flag=false → `isRuntimeAndFeatureActive()` false（`244-247`）→ `teardownAll()`（`138-140`），无 DOM 观察/快照 | **PASS** |
| 关闭 | 开启 | 停止采集 | 桌宠关闭无状态传递；flag=true + Runtime running + 允许路由 → Observer 继续激活/采集，快照保留 | **FAIL** |
| 开启 | 关闭 | 停止采集 | 同上，flag=false 阻止采集；桌宠开启不会改 flag | **PASS** |
| 开启 | 开启 | 根据路由策略决定 | `resolveUIWorldRouteMode` 决定 `/` whitelist、`/file`/`/todo` layout-only、敏感/未知 disabled；现有 8.2 测试通过 | **PASS** |

**持久化与开关值独立性：**

- **【PASS】不因关闭桌宠改 `uiWorldGeometry` 持久化值**：`settings.enabled=false` 只写 `wb-pet-settings`（`PetLayer.vue:1317-1322`）；`uiWorldGeometry` 位于 `wb-pet-feature-flags`（`FeatureFlags.ts:7,148-155`）；`PetLayer` watcher 未调用 `FeatureFlags.setFlag`。
- **【PASS】不因开启桌宠自动开启几何采集开关**：`PetLayer` true 分支（`1326-1337`）没有修改 FeatureFlags；`uiWorldGeometry` 只能通过显式 `PetFeatureFlags.setFlag`（`FeatureFlags.ts:93-108`）或 DEV `__petRuntime.setFeatureFlag`（`App.vue:53`）改变。
- **【FAIL】行为独立性的关键一行失败**：`关闭 + 开启` 时没有停止采集，说明“桌宠启用状态”不是 Observer 的独立有效门控条件。持久化隔离正确，但采集门控不独立/缺失。

---

## 6. 监听器、观察器、定时器、快照清理情况

**清理路径代码事实**：Observer 的完整清理函数为 `teardownAll()`（`UIWorldObserver.ts:460-470`）与页面级 `deactivatePage()`（`451-458`）→ `detachDomObservation()`（`593-602`）；`pause()`（`175-178`）/`dispose()`（`181-185`）及 `sync()` 在 `isRuntimeAndFeatureActive()` 为 false 时（`138-140`）调用 `teardownAll()`。**这些路径没有任何一条由 `settings.enabled` 变化触发**。

| 清理目标 | 现有清理触发条件（代码事实） | 桌宠关闭时是否清理 | 结论 |
|---|---|---|---|
| EventBus：`route:changed/page:activated/page:deactivated` | `removeAllEventSubscriptions()`（`363-366`）仅在 `teardownAll()`；route disabled 时移除 page 订阅（`332-339`） | 否，保留（活跃页 3 / disabled 1） | **FAIL** |
| `ResizeObserver` | `disconnectResizeObserver()`（`558-567`）仅在 `detachDomObservation()`（`594`） | 否 | **FAIL** |
| `IntersectionObserver` | `disconnectIntersectionObserver()`（`569-578`）仅在 `detachDomObservation()`（`595`） | 否 | **FAIL** |
| `scroll` 监听器 | `removeScrollListeners()`（`580-590`）仅 `detachDomObservation()`（`596`） | 否 | **FAIL** |
| `window resize` 监听 | `removeResizeListener()`（`507-516`）仅 `detachDomObservation()`（`597`） | 否 | **FAIL** |
| `visibilitychange` 监听 | `removeVisibilityListener()`（`485-494`）仅 `deactivatePage()`（`454`）/`teardownAll()`（`463`） | 否 | **FAIL** |
| 100ms 待执行 timer | `cancelRefresh()`（`618-623`）由 `deactivatePage`/`teardownAll`/`handleVisibilityChange` hidden/`flush` hidden 调用 | 否；到期后 `flush()` 仍可执行并写快照 | **FAIL** |
| 已生成快照 | `this.snapshot = null` 在 `deactivatePage()`（`455`）、`teardownAll()`（`465`）、隐藏（`413`、`780`）、`getSnapshot` 仅读取 | 否；`getSnapshot()` 仍返回（`190-195`） | **FAIL** |
| DOM 引用（layoutRoot/regionElements/regionMarkers/ioRatios） | `detachDomObservation()` 置 null/clear（`598-601`） | 否 | **FAIL** |
| `revision/pageEpoch` | revision 每次 flush 递增（`842`）；pageEpoch 仅 activatePage 递增（`437`） | 否；旧页/旧回调不会被关闭桌宠隔离 | **FAIL** |

**关闭桌宠不会影响的现有清理路径【PASS】**：`FeatureFlags` 改为 false 时 Host `features.subscribe`（`PetRuntimeHost.ts:114-122`）调用 `runtime.syncCapabilities()`（`PetRuntime.ts:68-77`）→ `world.sync()`（`136-140`）→ `teardownAll()`；`Runtime.pause()`（`80-86`）→ `pauseCapabilities()` → `world.pause()`（`175-178`）；`Runtime.destroy()`（`101-119`）→ `disposeCapabilities()` → `world.dispose()`（`181-185`）；路由 disabled/页面停用/隐藏也会清理。这些路径本身有效，只是不由桌宠启用状态触发。

---

## 7. 生命周期与竞态检查结果

| 场景 | 实际分析/代码路径 | 结论 |
|---|---|---|
| 桌宠关闭时恰好有待执行 100ms timer | 关闭动作不调用 `cancelRefresh()`（`618-623`）且 `scheduleRefresh`/`flush` 不检查 enabled；timer 到期 `flush()` 通过 `disposed/pageActive/hidden/isRuntimeAndFeatureActive` 检查（`748-753`）后继续测量 DOM、递增 revision、写入 `this.snapshot`（`842-853`）。**存在关闭后异步定时器写快照路径** | **FAIL** |
| 桌宠关闭时恰好发生路由切换 | `handleRouteChanged`（`370-381`）仍正常清理旧页；随后新页 `page:activated` → `handlePageActivated`（`383-398`）按允许路由 `activatePage`（`433-449`）并延迟采集；桌宠关闭不影响该链路，因此允许路由下仍采集 | **FAIL**（路由切换清理 **PASS**，但关闭桌宠门控失败） |
| 桌宠关闭后页面进入后台 | `visibilitychange` hidden（`406-415`）仍会 `cancelRefresh`、`detachDomObservation`、`snapshot=null`；恢复 visible（`416-430`）调用 `scheduleRefresh()` 并继续采集，此时桌宠仍关闭也没有阻止逻辑。隐藏瞬间清理是页面隐藏机制，不是桌宠门控 | **FAIL**（隐藏清理 **PASS**，恢复采集门控失败） |
| 桌宠关闭后又立即重新开启 | 两次 `settings.enabled` 变化仅触发 PetLayer 本地 watcher；Observer 未收到任何通知；期间已存在/待执行的 timer 仍运行，关闭间隔内快照未清空、无 pageEpoch 变化；重新开启无 Observer 恢复/刷新动作。无重复实例 | **FAIL** |
| Runtime pause 与桌宠关闭同时发生 | `runtime.pause()` → `world.pause()` → `teardownAll()`（`PetRuntime.ts:80-86, 137-145`；`UIWorldObserver.ts:175-178, 460-470`）可独立清理全部；顺序为关闭→pause 最终仍会被 pause 清理，pause→关闭则已经清理。**但 Runtime resume 不检查桌宠关闭**（`PetRuntime.ts:88-95` 仅 syncCapabilities），恢复 running 时即使桌宠仍 disabled，Observer `sync()` 仍会激活采集 | **FAIL**（pause 清理 **PASS**，resume 门控 **FAIL**） |
| FeatureFlag 关闭与桌宠关闭同时发生 | `features.subscribe`（`PetRuntimeHost.ts:114-122`）→ `syncCapabilities()` → `world.sync()` 见 flag=false → `teardownAll()`（`138-140`）；cleanup 不依赖桌宠关闭，正确清理。**但之后若桌宠仍关闭再开启 `uiWorldGeometry`**，Host 只调用 `syncCapabilities()`，`world.sync()` 仅检查 flag+runtime+route，不检查桌宠 enabled，重新开始采集 | **FAIL**（flag 关闭清理 **PASS**，flag 重开+桌宠关闭 **FAIL**） |
| 桌宠关闭后旧异步回调是否可能重新写入快照 | 关闭不增加 `pageEpoch`、不取消 timer、不断开 RO/IO、不清理 `refreshTimer`；已排队的 timer 到期调用 `flush()` 仍会写入快照（`604-616`, `748-753`, `842-853`）；RO/IO/scroll/resize 回调（`518-556`）在关闭后仍可调用 `scheduleRefresh()`。只有先发生 route disabled/pageActive=false/hidden/runtime pause/flag off 才会被相应检查拦截；仅关闭桌宠不会拦截 | **FAIL** |
| 是否可能出现多个 Observer 实例/重复注册 | `ensurePetRuntimeHost`（`PetRuntimeHost.ts:57-60`）复用未销毁 Host；单次 `new UIWorldObserver`（`92-97`）；PetLayer 开关仅切换模板子节点（`1482-1499`），不卸载/重挂 PetLayer；开关不调用 Observer。`ensureSubscription`（`UIWorldObserver.ts:342-349`）有 Map 去重；未发现重复注册路径 | **PASS** |
| 桌宠关闭期间是否有外部/其他模块代为清理 | 全仓搜索 Runtime `pause/resume/destroy` 调用：`App.vue:50-51`（DEV hook）、`App.vue:68`（卸载）；`PetLayer` 中仅 `aiController.resume/suspend`，无 Runtime/World 调用；未发现 settings.enabled 触发 Runtime/World 清理的调用链 | **FAIL**（无代偿路径） |
| 运行时实际发生次数/时序（如关闭后 100ms 内触发几次刷新） | 本次未运行新的浏览器实验；具体次数取决于外部事件；但“关闭后仍可继续刷新并写入快照”由源码路径确定。未实测部分 | **UNKNOWN**（具体运行时计数/时序；不将推测当已验证事实） |

---

## 8. 现有测试覆盖情况及缺失场景

### 8.1 现有测试实际检查

- **【FAIL】阶段 8.2 核心测试 `/tmp/pet8_2_core_test.js`**：测试直接用 `events`、`flags`、`getRoute`、`getRuntimeState`、`now`、可注入 DOM/观察器构造器构造 `UIWorldObserver`（对应 Observer options `UIWorldObserver.ts:33-47`）；没有 `settings.enabled` 或 `PetLayerAdapterSnapshot` 输入；测试覆盖默认 flag 关闭、启用采集、白名单/排除、路由策略、RO/IO/scroll/resize/visibility、pause/resume/destroy、flag 关闭清理等（已有结果文件 `/tmp/pet8_2_core_result.json` 记录 58/58 通过），**没有任何关闭桌宠 / Adapter enabled=false 的测试断言**。`enabled: true`（`/tmp/pet8_2_core_test.js:647`）属于 `PetContext` 示例数据，不是 Adapter/settings 门控测试。
- **【FAIL】阶段 8.2 真实 App UI 测试 `/tmp/test_pet8_2_ui.py`**：Mock 在页面加载前固定设置 `wb-pet-settings` 为 `enabled:true`（`/tmp/test_pet8_2_ui.py:13`），后续未将 `settings.enabled` 改为 false，也未读取 `Adaptor.enabled` 变化后的 Observer 行为；测试覆盖默认 flag 关闭、开启采集、`/file`、`/todo`、`/inbox`、`/login`、可见性隐藏/恢复、Runtime pause/resume、flag 开关、App unmount、AI 隔离（已有结果文件 `/tmp/pet8_2_ui_result.json` 记录 18/18 通过），**没有覆盖桌宠关闭/重新开启场景**。
- **【FAIL】仓库内持久化测试**：`frontend` 下未发现 `living-pet/world` 的单元/集成测试文件（仅历史文档），阶段 8.2 测试脚本位于 `/tmp/`，未入库；因此当前测试无法捕获该问题。
- **【FAIL】设计/报告已明确但测试未补**：`STAGE8_1_DESIGN_REPORT.md:520, 540-541, 551, 558, 624` 要求 AdapterSnapshot.enabled 门控并记录通知缺口；`STAGE8_2_IMPLEMENTATION_REPORT.md:315, 325` 已明确承认 8.2 未依赖 `settings.enabled`，并将其列为遗留风险。本次审查确认该风险仍是实际的未修复行为，而非仅文档差异。

### 8.2 缺失的必测场景（全部 **FAIL**：无对应用例）

| 缺失测试场景 | 应验证内容 | 当前覆盖 |
|---|---|---|
| 初始加载 `settings.enabled=false` + `uiWorldGeometry=true` + 允许路由 | 不允许创建 DO/OB 观察器、监听器、timer、快照；`getSnapshot()=null` | **FAIL**（无测试） |
| 运行中关闭桌宠（`true→false`）且 flag=true | 立即 teardown：RO/IO disconnect、scroll/resize/visibility/EventBus 清理、timer 取消、快照 null、DOM 引用清空 | **FAIL**（无测试） |
| 运行中关闭桌宠后重新开启（flag=true，允许路由） | 按路由策略恢复采集、旧快照不泄露/不重复监听、新 `pageEpoch`/revision 合理 | **FAIL**（无测试） |
| 关闭桌宠 + 待执行 100ms timer | 关闭后到期 timer 不得写入快照/读取 DOM | **FAIL**（无测试） |
| 关闭桌宠 + 路由切换 / 页面隐藏恢复 / Runtime pause+resume / flag off+on | 关闭状态期间所有独立恢复路径均不得重新采集，直到桌宠重新开启且 flag/route/runtime 均允许 | **FAIL**（无测试） |
| 关闭/重开桌宠不修改两个开关持久化值 | `wb-pet-settings.enabled` 改变不写 `wb-pet-feature-flags.uiWorldGeometry`，反之亦然 | **FAIL**（无直接测试；代码事实支持持久化隔离 PASS） |
| 关闭桌宠期间无监听器泄漏/无旧回调写快照/无多实例 | spy RO/IO/listener/timer 计数为 0（保留必要恢复监听时单独断言）；旧回调被 epoch/门控丢弃 | **FAIL**（无测试） |

---

## 9. 问题清单（按严重程度排序）

| 级别 | 问题 | 代码证据 | 结论 |
|---|---|---|---|
| **High** | **Observer 完全未以桌宠启用状态为门控，桌宠关闭时仍继续采集**：`UIWorldObserver` 选项、构造、`sync/getSnapshot/activatePage/visibility/refresh/flush` 全部只依赖 `uiWorldGeometry` + Runtime `running` + 路由/页面/文档可见性；“关闭桌宠+开启几何”仍持续采集（包括初始默认 disabled 场景） | `UIWorldObserver.ts:33-47, 119-131, 136-172, 190-195, 228-247, 406-431, 604-616, 748-853`；world 全文件无 enabled/Adapter/settings 引用 | **FAIL** |
| **High** | **缺少桌宠状态变化到 RuntimeHost/Observer 的传递与即时通知链路**：`PetLayer` 仅本地 watcher 写 `wb-pet-settings`/恢复本地 loop/AI，不调用 Runtime/World；Adapter 只有被拉取快照，无 state 订阅；RuntimeHost 只订阅 FeatureFlags，且 `getAdapterSnapshot` 未传给世界观察器；重新开启同样无恢复触发 | `PetLayer.vue:350-366, 1317-1348`；`PetLayerAdapter.ts:13-70`；`adapter/types.ts:9-41`；`PetRuntimeHost.ts:57-122`；`PetRuntime.ts:49-155`；`App.vue:20-26, 50-51, 63-69` | **FAIL** |
| **Medium** | **关闭桌宠不清理任何 Observer 资源，待执行 timer/异步回调可在关闭后写入快照**：RO/IO/scroll/resize/visibility/EventBus 订阅、100ms timer、快照、DOM 引用全部保留；无 `pageEpoch`/enabled 失效隔离；`getSnapshot()` 继续返回旧/新快照 | `UIWorldObserver.ts:451-470, 474-602, 604-623, 748-854`（清理函数存在但无桌宠触发）；`getSnapshot()` `190-195` | **FAIL** |
| **Medium** | **测试覆盖缺失且现有绿色结果不能证明该行为正确**：8.2 核心测试无 Adapter/enabled 输入；UI 测试固定 `enabled:true`；无关闭/重开桌宠用测试；无仓库内持久化测试 | `/tmp/pet8_2_core_test.js`（无 gate 用例）；`/tmp/test_pet8_2_ui.py:13`；无 repo world 测试文件 | **FAIL** |
| **Low/Medium** | **实现与阶段 8.1 安全设计不一致**：8.1 明确要求 `AdapterSnapshot.enabled` 门控与即时清理/恢复通知，8.2 实现未落实并在报告中列为遗留风险；当前表现为用户关闭桌宠后仍进行页面几何观察 | `STAGE8_1_DESIGN_REPORT.md:520, 540-541, 551, 558, 624`；`STAGE8_2_IMPLEMENTATION_REPORT.md:152, 315, 325` | **FAIL** |
| **UNKNOWN** | 关闭桌宠后 100ms/异步回调在实际浏览器中产生的精确刷新次数/时序 | 本次未运行新的浏览器实验；源码已确认存在可继续执行路径；不把未实测数值当已验证 | **UNKNOWN** |
| **UNKNOWN** | 仓库外是否存在外部脚本/浏览器扩展或其他分支主动调用 Runtime.pause/resume 覆盖本问题 | 仓库内搜索无调用；仓库外不可从当前代码确认 | **UNKNOWN** |


---

## 10. 是否需要修复，以及建议的最小修复位置

### 10.1 结论

- **【FAIL】需要修复**：当前代码不满足任务书要求的核心预期（`settings.enabled=false` + `uiWorldGeometry=true` 应停止采集；开启且 flag=true 时按路由恢复；关闭桌宠不得继续采集/保留快照/DOM/监听；两个开关持久化独立）。即使 8.2 旧测试全部通过，也不能证明该门控正确。
- **【PASS（仅持久化独立）】**：`uiWorldGeometry` 与 `settings.enabled` 当前存储/写入相互独立；修复时必须保持这一独立性，不得因关闭桌宠改写 `wb-pet-feature-flags`，不得因重新开启桌宠自动设置 `uiWorldGeometry=true`。
- **本次未实施修复**：按任务要求只调查并输出报告，等待人工审核。

### 10.2 建议的最小修复位置（仅设计建议，尚未实施）

> 修复目标：让 Observer 在桌宠关闭时**立即停止**并在重新开启时按现有 flag/路由规则恢复；不要改变物理/位置/AI/Behavior 语义，不通过轮询检测，不改 FeatureFlag 持久化结构。

1. **`frontend/src/living-pet/world/UIWorldObserver.ts`（核心门控）**
   - 在 `UIWorldObserverOptions`（`33-47`）增加窄布尔快照 getter（如 `getAdapterSnapshot?: () => Pick<PetLayerAdapterSnapshot, 'mounted' | 'hostVisible' | 'enabled' | 'pageVisible'> | null`，或仅 `isPetEnabled?: () => boolean`）；构造函数（`119-131`）保存；不新增 DOM/坐标/AI 依赖。
   - 门控集中到一个方法（扩展现有 `isRuntimeAndFeatureActive()` `244-247` 或新增 `isCollectionAllowed()`）：同时要求 `uiWorldGeometry===true`、Runtime `running`、桌宠 `enabled===true`（按 8.1 设计可同时要求 mounted/hostVisible/pageVisible，需与任务审核确认语义），并保持路由策略、文档可见性判断不变。
   - 在 `sync()`（`136-172`）、`getSnapshot()`（`190-195`）、`scheduleRefresh()`（`604-616`）、`flush()`（`748-753`）、`handlePageActivated`（`383-398`）、`handleVisibilityChange`（`406-431`）及 `handleRouteChanged` 等入口统一检查；当桌宠 disabled 时调用 `teardownAll()`/等效清理并令快照返回 null，确保已存在 100ms timer 到期时 `flush()` 不读取 DOM/不写快照、旧 RO/IO/scroll/resize/visibility 回调不写快照、旧 `pageEpoch`/回调失效。
   - 保持 `teardownAll()`/`deactivatePage()`（`451-470`）现有清理逻辑，确保关闭时断开 RO/IO、移除 scroll/resize/visibility/EventBus 订阅、取消 timer、清空快照与 DOM 引用（遵循 8.2 现有清理路径，不重写架构）。

2. **`frontend/src/living-pet/runtime/PetRuntimeHost.ts`（接线）**
   - 第 `72` 行已有 `getAdapterSnapshot = () => getPetLayerAdapter()?.getSnapshot() ?? null`；在构造 `UIWorldObserver`（当前 `92-97`）时传入该 getter（或其他窄布尔 getter）。
   - Host 销毁/重建时清理任何新增的状态订阅（现有 `disposeHostFeatureSubscription`/`disposeHostBehaviorProvider` `34-54, 134-141` 模式），防止监听器泄漏/多实例。

3. **即时的桌宠启用状态通知（关键，不能只靠下个事件）**
   - 当前 `PetLayer` 的 `watch(() => settings.enabled, ...)`（`PetLayer.vue:1324-1348`）是状态变化的第一落点，且模板切换不会卸载组件；需要在 false/true 分支（`1338-1347`/`1326-1337`）增加极窄通知（只传布尔或 `enabled` 状态），通知 RuntimeHost → `world.sync()`（或在 Host 中调用 `world` 的门控刷新方法）；**不得调用整个 `runtime.pause()` 改变其他能力/AI 语义，也不要轮询或读取 DOM/坐标**。
   - 通知通道最小选项：扩展 `adapter/types.ts`/`PetLayerAdapter.ts` 的窄 Adapter 接口增加只传递布尔状态的可选订阅/回调（如 `onHostEnabledChange`/`subscribe`，或将当前 `getSnapshot` + 状态通知收口到 registry），由 `PetLayer` watcher 触发；`RuntimeHost` 注册该回调并转发 `world.sync()`，在 Host 销毁/Adapter dispose 时取消订阅。也可由 `PetLayer` 通过既有 Host 单例的窄方法通知；无论哪种，**必须保留 PetLayer/AI/物理控制边界，不修改 UIWorldObserver 的只读/安全策略**。
   - 若审核希望不在 `PetLayer.vue` 增加调用，则必须提供等价的全局窄订阅源（例如 Adapter 注册表暴露状态订阅并由 `PetLayer.vue` 的 settings watcher 更新），否则无法满足“立即停止/恢复”；仅在 Observer 内加 getter 而不增加变化通知，只能做到下一次 `sync`/事件时清理，属于“等待下一次事件才停止”，仍不满足任务要求。

4. **不改动的边界**
   - 不修改 `FeatureFlags` 默认值/持久化（`uiWorldGeometry` 仍独立、默认 false、`wb-pet-feature-flags` 格式不变）；不修改 `PetAIController`/`PetIntentExecutor`/`Pet2D.vue`；不改变 `PetLayer` 位置/物理/交互/AI 规则；不修改 `/api/pet/think`、Go/SQLite/AI API 或架构文档（本报告仅记录建议）。
   - 修复后需补充 §8.2 全部缺失测试（初始 disabled、关闭立即清理、关闭+100ms timer/路由/隐藏/pause/flag-off 竞态、重开恢复、持久化独立、无泄漏/多实例、旧回调丢弃），并重跑既有 7.1/7.2/7.3/8.2 全量回归。

---

**审查完成，仅新增本报告；未修改任何业务代码、测试代码、FeatureFlag、PetLayer/Pet2D、PetRuntime、UIWorldObserver 或架构文档；未新增依赖；未执行 Git commit/push/部署。停止并等待人工审核，不实施修复，不进入阶段 8.3。**
