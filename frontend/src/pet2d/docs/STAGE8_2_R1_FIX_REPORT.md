# 阶段 8.2-R1 修复报告：UIWorldObserver 桌宠启用状态门控

> 日期：2026-12-16 实施；2026-12-17 最终自审与报告补全  
> 状态：阶段 8.2-R1 修复、最终自审、补充测试、全量回归、TypeScript 检查与生产构建完成；已完成独立验收审查（无 FAIL）；**阶段 8.2 于 2026-12-17 正式验收通过（含 8.2-R1）**。未进入阶段 8.3 实施；未执行 Git commit、push 或部署。  
> 依据：`frontend/src/pet2d/docs/STAGE8_2_GATE_AUDIT_REPORT.md`、`STAGE8_2_IMPLEMENTATION_REPORT.md`、`STAGE8_1_DESIGN_REPORT.md` 及当前实际源码。  
> 结论标记：**PASS** = 源码/实际执行可验证通过；**FAIL** = 发现不符合项；**UNKNOWN** = 当前测试范围内无法确认（如真实后端/人工浏览器验收）。  
> 说明：核心测试使用可注入假观察器/假定时器/DOM fixture（浏览器 JS 环境），不是真实浏览器行为验证；UI 测试使用无头 Chrome 加载真实前端 App 页面与真实 DOM/UI/路由/桌面宠物逻辑，但业务后端 API 由 fetch mock 替代，不等同于连接真实后端的端到端测试或人工浏览器验收。

---

## 1. 最终修改文件清单

### 1.1 源码修改（均在 R1 允许范围内）

| 文件 | 修改内容与关键行号 |
|---|---|
| `frontend/src/living-pet/adapter/types.ts` | 第 32 行新增 `PetLayerEnabledListener`；第 38 行 `subscribeEnabled(listener)`、第 40 行 `notifyEnabledChange(enabled)`（只传布尔，不传 DOM/坐标/页面内容） |
| `frontend/src/living-pet/adapter/PetLayerAdapter.ts` | 第 17-18 行监听集合与 `lastBroadcastEnabled` 初始值；第 43-57 行 `subscribeEnabled`（订阅即回调当前值、去重、幂等退订、异常隔离）；第 59-71 行 `notifyEnabledChange`（归一化布尔、仅值变化通知、逐监听器异常隔离）；第 93-104 行 `dispose` 清空监听并注销 |
| `frontend/src/living-pet/adapter/registry.ts` | 第 7-20 行注册表监听集合与通知（异常隔离）；第 23-35 行 `registerPetLayerAdapter`；第 38-42 行 `unregisterPetLayerAdapter`；第 53-65 行 `subscribePetLayerAdapter`（订阅时立即回调当前适配器/null，去重，返回注销函数） |
| `frontend/src/living-pet/runtime/PetRuntimeHost.ts` | 第 34-45 行 `hostPetStateCleanups` 与 `disposeHostPetStateSubscription`；第 74-78 行销毁/替换旧 Host 时清理状态订阅；第 87-93 行窄布尔 `getPetEnabled`（读取 Adapter `getSnapshot().enabled`）；第 113-119 行注入 `UIWorldObserver`；第 136-144 行既有 FeatureFlags 订阅不变；第 148-202 行 Adapter 注册表/启用状态订阅接线与 `world.sync()` 转发、共同 cleanup；第 211-218 行 `destroyPetRuntimeHost` 注销订阅 |
| `frontend/src/living-pet/world/UIWorldObserver.ts` | 第 33-49 行选项 `getPetEnabled?`；第 57 行诊断 `petEnabled`；第 85-143 行字段与构造（`gateEpoch` 第 108 行、`observationGeneration` 第 110 行）；第 148-197 行 `sync/pause/dispose`；第 202-269 行 `getSnapshot/getDiagnostics/safePetEnabled/isRuntimeAndFeatureActive`；第 349-393 行 EventBus 订阅 epoch 包装与移除；第 397-519 行路由/页面/可见性回调、`activatePage/deactivatePage/teardownAll`（`teardownAll` 第 507-519 行，含本次自审补充第 514 行 `eventRoutePath = null`）；第 523-639 行 visibility/resize/scroll 监听保存引用与引用移除、回调门控；第 641-712 行 RO/IO 断开、scroll/resize 移除、`detachDomObservation`、`scheduleRefresh`（generation 捕获第 698-700 行）、`cancelRefresh`；第 757-845 行观察目标更新与 `setupDomObservation`（RO/IO/scroll 回调 generation 捕获）；第 849-959 行 `flush`（入口/结尾门控，第 944-946 行） |
| `frontend/src/components/pet/PetLayer.vue` | 第 351-366 行 Adapter 创建（`getSnapshot().enabled = settings.enabled` 第 355 行）；第 1324-1328 行新增同步 watcher（`notifyEnabledChange(enabled)`，`flush:'sync'`）；第 1330-1354 行既有 enabled 生命周期 watcher 未改；第 1416-1418 行 onMounted 注册 Adapter；第 1455-1457 行 onUnmounted dispose Adapter；未改物理/位置/边界/拖拽/AI/模板/渲染逻辑 |
| `CHANGELOG.md` | `[Unreleased] / Fixed` 新增阶段 8.2-R1 修复条目 |
| `frontend/src/pet2d/docs/STAGE8_2_R1_FIX_REPORT.md` | 本报告（最终自审补全） |

### 1.2 测试文件（仓库外 `/tmp`，沿用阶段 8.2 既有组织方式）

| 文件 | 说明 |
|---|---|
| `/tmp/pet8_2_r1_core_test.js` | R1 专项核心/集成测试（84 项断言；假观察器/假定时器/DOM fixture + 真实 Adapter/Registry/Host 模块） |
| `/tmp/run_pet8_2_r1_core_test.py` | R1 核心测试运行器 |
| `/tmp/test_pet8_2_r1_ui.py` | R1 UI 集成测试（23 项；无头 Chrome + 真实前端 App，业务 API 为 fetch mock） |

### 1.3 自审期间额外修复

| 编号 | 自审发现 | 处理 | 结论 |
|---|---|---|---|
| 1 | `teardownAll()` 未重置内部字段 `eventRoutePath`，完整清理时保留上一次路由事件路径（虽下一次 `sync()` 会清空、不影响当前测试，但属于残留状态） | 在 `UIWorldObserver.ts` 第 514 行增加 `this.eventRoutePath = null` | **PASS（已修复）** |
| 2 | 测试缺口：连续快速交替开关仅覆盖了多次关闭后单次开启；Runtime dispose 后资源状态缺少 R1 专项综合断言；路由+pause+Flag+关闭同时发生缺少组合用例；未通知 sync 时 getter/回调兜底未测试；UI 测试未断言 Runtime 实例 id 不变 | 在 `/tmp/pet8_2_r1_core_test.js` 增补 4 组 16 项断言，在 `/tmp/test_pet8_2_r1_ui.py` 增加 Runtime id 不变断言 | **PASS（已补测）** |

---

## 2. enabled 状态通知完整调用链与自审结论

### 2.1 运行中启停调用链【代码事实】

```text
PetLayer.vue:996-1004 closePet()（或设置 Switch v-model）
  └─ settings.enabled 变化
      ├─ PetLayer.vue:1324-1328 同步 watcher（flush:'sync'）
      │    └─ petLayerAdapter.notifyEnabledChange(boolean)
      │         └─ PetLayerAdapter.ts:59-71
      │              仅传 boolean；与 lastBroadcastEnabled 相等则跳过（第 62 行）
      │              遍历监听器快照，异常隔离（第 64-69 行）
      │              └─ RuntimeHost.ts:148-202 applyAdapter 订阅的 listener
      │                    └─ syncWorldForPetState()（第 150-153 行）
      │                        └─ runtime 未 destroyed → world.sync()
      │                             └─ UIWorldObserver.ts:148-184 sync()
      │                                  └─ isRuntimeAndFeatureActive()（第 266-269 行）
      │                                     = safeFlag()（第 241-247 行）
      │                                       && safeRuntimeRunning()（第 249-255 行）
      │                                       && safePetEnabled()（第 257-264 行）
      │                                          └─ getPetEnabled()（Host.ts:87-93）
      │                                             └─ getPetLayerAdapter()?.getSnapshot().enabled === true
      │                                   ├─ false → teardownAll()（第 507-519 行）立即清理
      │                                   └─ true  → 按路由/可见性/开关恢复
      └─ PetLayer.vue:1330-1354 既有 enabled watcher（AI/菜单/状态/循环）与持久化 watcher 保持原样
```

### 2.2 自审检查表【代码事实 + 测试结果】

| 检查项 | 结论 | 源码/方法/行号与验证 |
|---|---|---|
| PetLayer 初始 enabled 是否可靠同步到 Adapter | **PASS** | `PetLayer.vue:351-366` 创建 Adapter，`getSnapshot` 第 355 行直接读 `settings.enabled`；`PetLayerAdapter.ts:43-56` 订阅时立即回调 `adapter.getSnapshot().enabled`；`registry.ts:53-59` 订阅时立即回调当前适配器；`PetRuntimeHost.ts:154-176` 订阅后立即触发 `world.sync()`；UI 场景 A（初始 enabled=true 后启用 flag 可采集）与场景 B（初始 enabled=false + flag=true 不采集、开启后采集）均 **PASS** |
| 同步 watcher 是否存在初始化竞态 | **PASS** | `PetLayer.vue:1326-1328` watcher 在 setup 阶段创建，早于 `onMounted` 注册 Adapter（第 1416-1418 行）；`settings.enabled` 在 PetLayer 中仅有 `closePet()` 第 1003 行一处赋值（其余来自设置弹窗 v-model），setup 同步阶段无赋值，且 Adapter 订阅时读取实时快照而非依赖首次 watch 回调；无丢失初始值窗口 |
| enabled 变化是否及时通知 RuntimeHost | **PASS** | `PetLayer.vue:1326-1328` `flush:'sync'` 同步通知；`PetLayerAdapter.ts:59-71` 同步逐监听器分发；`PetRuntimeHost.ts:150-153` 同步 `world.sync()`；UI 测试 `r1_ui_close_immediate_stops_and_clears` 在 `btn.click()` 后同一 JS 调用栈内读取到 `petEnabled=false/active=false/快照=null/资源全清` |
| Adapter 订阅与注销生命周期完整 | **PASS** | `PetLayerAdapter.ts:43-57` 订阅/退订（Set + cleanup）；第 93-104 行 `dispose()` `enabledListeners.clear()` 并 `unregisterPetLayerAdapter`；测试 `r1_adapter_subscribe_initial_and_dedupe / r1_adapter_unsubscribe_stops_notification / r1_adapter_disposed_ignores_notify` **PASS** |
| Registry 订阅与注销生命周期完整 | **PASS** | `registry.ts:12-20` 通知；第 23-35 行注册/替换通知；第 38-42 行注销通知；第 53-65 行订阅与 cleanups；测试 `r1_registry_subscription_lifecycle / r1_registry_subscribe_initial_sync` **PASS** |
| Host 订阅与注销生命周期完整，是否存在订阅泄漏 | **PASS** | `PetRuntimeHost.ts:154-176` 每次 Adapter 切换先清理旧 `unsubscribeAdapterEnabled` 再订阅新 Adapter；第 179 行只订阅一次注册表；第 183-201 行统一 cleanup 清理注册表订阅+Adapter 订阅并置 null；第 74-78 行替换销毁旧 Host、第 214-217 行 `destroyPetRuntimeHost` 调用 `disposeHostPetStateSubscription`；测试 `r1_host_destroy_cleans_adapter_subscription / r1_host_destroy_registry_clean / r1_host_adapter_dispose_stops_immediately` **PASS** |
| 是否可能重复通知 | **PASS** | `PetLayerAdapter.ts:18,47-48,61-63` `lastBroadcastEnabled` 去重，重复相同值不通知；`PetLayer.vue` 只有一个通知 watcher；`registry.ts:24` 同适配器重复注册返回；`PetRuntimeHost.ts:155` 同 Adapter 早退；`UIWorldObserver.ts:364-377` `ensureSubscription` Map 去重；测试 `r1_adapter_notify_only_on_change / r1_immediate_reopen_no_duplicate_observers / r1_repeated_toggle_no_listener_or_timer_leak` **PASS** |
| 是否可能丢失通知 | **PASS** | 初始值通过 `subscribeEnabled` 立即回调补齐（第 47-50 行）；`subscribePetLayerAdapter` 立即回调当前适配器（第 57-58 行）；watcher 同步触发；Adapter 在 `disposed` 后拒绝通知（第 60 行）符合生命周期；Host `runtime.getState()==='destroyed'` 时不再处理（第 151 行）符合销毁语义；无事件队列滞后 |
| 重复订阅同一监听器语义 | **PASS** | `PetLayerAdapter.ts:45` 与 `registry.ts:55` 已存在监听器时返回 no-op cleanup，不重复调用；不会造成重复通知或 Set 增长（重复订阅不会移除首个订阅者） |
| 仅传递最小状态、不传 DOM/坐标/页面内容、不依赖轮询/不重建 Runtime | **PASS** | `types.ts:32-40` 仅 `boolean`；`PetLayerAdapter.ts:59-71` 仅布尔分发；`PetRuntimeHost.ts:150-153` 仅 `world.sync()`，未调用 `runtime.pause()` 未重建 Runtime；UI 测试 `r1_ui_*` 断言 `getInstanceId()` 关闭/重开前后保持一致（`r1_ui_close_immediate_stops_and_clears`、`r1_ui_reopen_restores_by_route_and_flag`） |

---

## 3. 初始状态同步机制【代码事实】

1. **PetLayer 创建 Adapter**：`PetLayer.vue:351-366` 以 `getSnapshot()` 暴露 `enabled: settings.enabled`（第 355 行）；`PetLayerAdapter.ts:18` 用 `!!hooks.getSnapshot().enabled` 初始化 `lastBroadcastEnabled`。
2. **PetLayer 挂载注册**：`PetLayer.vue:1416-1418` `onMounted` 调用 `registerPetLayerAdapter(petLayerAdapter)`；`registry.ts:23-35` 设置 `currentAdapter` 并通知注册表监听者。
3. **Host 订阅注册表**：`PetRuntimeHost.ts:179` 调用 `subscribePetLayerAdapter`；`registry.ts:53-59` 订阅时立即以当前适配器（或 null）回调；若 Host 晚于 Adapter 注册，订阅即收到当前适配器。
4. **Host 订阅 Adapter 启用状态**：`PetRuntimeHost.ts:154-176` `applyAdapter(adapter)` 调用 `adapter.subscribeEnabled(...)`；`PetLayerAdapter.ts:43-56` 订阅后立即以当前 `getSnapshot().enabled` 回调一次。回调进入 `syncWorldForPetState()` → `world.sync()`。
5. **Host 早于 Adapter 创建的时序**：`registry.ts:57-58` 立即回调 null；`PetRuntimeHost.ts:155` `currentAdapter === adapter`（null===null）早退；Runtime 启动时 `PetRuntime.syncCapabilities()` → `world.sync()` 通过 `getPetEnabled()`（`PetRuntimeHost.ts:87-93`）读取到无 Adapter/未启用为 false，不会采集；后续 Adapter 注册时经第 3-4 步立即重新同步。
6. **初始状态验证**：核心 `r1_initial_disabled_no_collection`（初始 false 不采集）、`r1_host_initial_enabled_false_not_collect`、`r1_host_adapter_registered_initial_enabled_true_collects`；UI 场景 B 重载页面（`wb-pet-settings.enabled=false` + `wb-pet-feature-flags.uiWorldGeometry=true`）验证真实 App 初始零采集，点击设置 Switch 启用后按 flag 恢复采集。
7. **初始化竞态结论**：**PASS**。`settings.enabled` 在 setup 期间无写入路径；同步 watcher 在 setup 注册（`PetLayer.vue:1326-1328`），Adapter 获取实时快照且订阅立即回调；不存在“首次 watch 不触发导致初始状态丢失”的窗口。

---

## 4. `teardownAll()` 资源清理清单【代码事实 + 测试结果】

`UIWorldObserver.ts:507-519` `teardownAll()` 及被调用方法：

| 清理目标 | 实现路径与行号 | 结果 |
|---|---|---|
| 旧回调隔离纪元 | 第 508 行 `gateEpoch += 1`；`detachDomObservation()` 第 679 行 `observationGeneration += 1` | **PASS** |
| 待执行 100ms 合并定时器 | 第 509 行 `cancelRefresh()` → 第 707-712 行 `clearTimeout(handle)`、`refreshTimer = null` | **PASS** |
| EventBus 订阅（route/page） | 第 510 行 `removeAllEventSubscriptions()`（第 379-393 行逐个退订并删除 Map） | **PASS** |
| visibilitychange 监听 | 第 511 行 `removeVisibilityListener()`（第 541-552 行按保存的 listener 引用移除并置空 doc/listener） | **PASS** |
| ResizeObserver | 第 512 行 → 第 678 行 `detachDomObservation()` → 第 680 行 `disconnectResizeObserver()`（第 641-650 行 `disconnect()` 并置 null） | **PASS** |
| IntersectionObserver | 第 512 行 → 第 681 行 `disconnectIntersectionObserver()`（第 652-661 行 `disconnect()` 并置 null） | **PASS** |
| scroll 采集监听 | 第 512 行 → 第 682 行 `removeScrollListeners()`（第 663-675 行按 `scrollListeners` 保存引用逐个移除，清空 `scrollTargets`/`scrollListeners`） | **PASS** |
| window resize 监听 | 第 512 行 → 第 683 行 `removeResizeListener()`（第 572-583 行按保存引用移除并置空 `resizeWindow`/`resizeListener`） | **PASS** |
| DOM 引用释放 | 第 684-687 行：`layoutRoot=null`、`regionElements=[]`、`regionMarkers.clear()`、`ioRatios.clear()` | **PASS** |
| 最新快照清空 | 第 513 行 `snapshot = null`；`getSnapshot()` 第 202-207 行同时做门控与 pageActive/hidden 校验 | **PASS** |
| 路由事件临时状态 | 第 514 行 `eventRoutePath = null`（最终自审补充） | **PASS** |
| 页面/模式状态 | 第 515-518 行 `pageActive=false`、`activeMode='disabled'`、`routeMode='disabled'`、`hidden=false` | **PASS** |
| 必要状态通知能力保留位置 | Observer 关闭后 EventBus/visibility/resize/scroll 全部为 0；桌宠启用状态通知由 Adapter（`PetLayerAdapter.ts:43-71`）与 Registry/Host（`registry.ts:53-65`、`PetRuntimeHost.ts:148-201`）保留，不依赖页面采集监听 | **PASS** |
| Runtime dispose 残留资源 | `UIWorldObserver.dispose()` 第 193-197 行置 `disposed=true` 后 `teardownAll()`；核心 `r1_dispose_full_cleanup` 验证 0 订阅/0 RO/0 IO/0 scroll/0 resize/0 visibility/0 timer/无快照/regionCount=0/监听器真实基线归零/RO-IO 全部 disconnect；`r1_dispose_idempotent_no_resurrection` 验证重复 dispose/pause/sync 及旧回调不能复活 | **PASS** |

---

## 5. `gateEpoch` 与 `observationGeneration` 隔离机制【代码事实 + 测试结果】

| 机制 | 字段/递增位置 | 保护回调与捕获位置 | 验证 |
|---|---|---|---|
| `gateEpoch` | `UIWorldObserver.ts:108`；仅 `teardownAll()` 第 508 行递增 | EventBus 订阅包装器（`ensureSubscription` 第 364-370 行捕获/比较）、visibility 监听器（`ensureVisibilityListener` 第 523-530 行） | 关闭桌宠/暂停/Flag 关闭后旧 route/page/visibility 回调被丢弃；重开后新订阅使用新 epoch；核心 `r1_old_*`、`r1_combined_*` **PASS** |
| `observationGeneration` | `UIWorldObserver.ts:110`；`detachDomObservation()` 第 679 行递增（被 `teardownAll`/`deactivatePage`/页面隐藏/布局重建调用） | RO 回调（`setupDomObservation` 第 788-790 行）、IO 回调（第 804-807 行）、scroll 监听（第 832-834 行）、resize 监听（`ensureResizeListener` 第 554-560 行）、100ms timer 回调（`scheduleRefresh` 第 698-702 行） | 关闭/路由切页/隐藏/重建观察器后旧回调被丢弃；重开后旧回调即使晚到也返回；核心 `r1_old_ro_callback_after_reopen_ignored`、`r1_old_io_callback_after_reopen_ignored`、`r1_old_timer_callback_after_reopen_ignored / does_not_overwrite`、`r1_rapid_alternating_*` **PASS** |

### 5.1 重点竞态验证结论

| 场景 | 结论 | 机制与测试 |
|---|---|---|
| 关闭前已进入任务队列的 RO/IO 回调 | **PASS** | RO/IO 回调捕获 `observationGeneration`（第 788-790、804-807 行）；`detachDomObservation` 递增（第 679 行）；关闭后/重开后调用旧回调均被丢弃，最终快照引用与 revision 不变；`r1_old_ro_callback_after_reopen_ignored`、`r1_old_io_callback_after_reopen_ignored`、`r1_old_ro_io_callbacks_after_close_no_snapshot` |
| 关闭前已排队 timer | **PASS** | timer 回调先查 generation（第 699-701 行）；关闭时已 `clearTimeout`（第 707-712 行）且 generation 递增；旧回调执行不写快照、不改新 timer；`r1_pending_timer_cancelled_and_invalidated`、`r1_old_timer_callback_after_close_no_snapshot`、`r1_old_timer_callback_after_reopen_does_not_overwrite` |
| 关闭后立即重新开启 | **PASS** | 关闭 `teardownAll` 递增 `gateEpoch` + `detachDomObservation` 递增 `observationGeneration`；立即重开 `sync()` → `activatePage()` 递增 `pageEpoch`（第 484 行）并创建新监听/定时器；不产生多个 Observer/重复监听；`r1_immediate_reopen_pending_single_activation`、`r1_immediate_reopen_no_duplicate_observers`、`r1_reopen_creates_new_snapshot_epoch`；UI `r1_ui_reopen_restores_by_route_and_flag` |
| 旧回调在重新开启后才执行 | **PASS** | 旧回调 epoch/generation 与新一代不匹配直接返回；不修改 `ioRatios`、不调度 timer、不写快照；`r1_old_ro_callback_after_reopen_ignored`、`r1_old_io_callback_after_reopen_ignored`、`r1_old_timer_callback_after_reopen_ignored`、`r1_rapid_alternating_old_callbacks_after_final_no_overwrite` |
| 连续快速关闭和开启 | **PASS** | 同一轮 6 次 `close → open` 不执行中间 flush：旧 timer 回调全部丢弃，仅最终 timer 生效，最终快照 `pageEpoch = 初始 + 6`、revision 递增、regions 为当前安全区域、RO/IO 仅 1 个活动副本且旧实例全部 disconnect、事件订阅 3 个、监听器计数与初次激活一致；`r1_rapid_alternating_close_open_old_timers_ignored`、`r1_rapid_alternating_final_snapshot_valid`、`r1_rapid_alternating_dispose_clean` |
| 路由切换、Runtime pause、FeatureFlag 变化同时发生 | **PASS** | 顺序触发 `route:changed → pause → flag off → pet off → page:activated`：全部资源清理且无快照；部分恢复（flag=false 或 runtime=paused）仍不采集；旧回调调用不复活；全部条件恢复后仅启动一次并生成新 `pageEpoch` 快照；`r1_combined_route_pause_flag_close_stopped`、`r1_combined_restore_flag_false_stays_stopped`、`r1_combined_restore_paused_stays_stopped`、`r1_combined_stale_callbacks_no_resurrection`、`r1_combined_final_restore_starts_once`、`r1_combined_final_snapshot_new_epoch`、`r1_combined_stale_after_restore_no_overwrite` |
| 未收到 sync 通知时的兜底门控 | **PASS** | `getSnapshot()` 直接做门控（第 202-207 行）；RO/resize/scroll/visibility/route/timer 回调入口检查门控（如第 585-618、690-695、849-855、944-946 行），发现门控失败自行 `teardownAll()`；`r1_get_snapshot_and_ro_callback_gate_without_sync`、`r1_timer_callback_gate_without_sync` |
| 真实 App 关闭与路由切换同时发生 | **PASS** | UI 测试 `r1_ui_route_switch_with_close_stays_stopped`：点击关闭后立即 `router.push('/file')`，关闭期间及 `/file` 保持无快照/零订阅；`/file` 重新开启按 layout-only 恢复，返回 `/` 恢复 whitelist |
| 真实 App Runtime pause 期间关/开桌宠 | **PASS** | UI `r1_ui_close_during_pause_then_resume_stays_stopped`（暂停中关闭→resume 仍停止）、`r1_ui_reopen_during_pause_waits_for_resume`（暂停中重开→resume 后恢复） |

---

## 6. 双开关最终验证结果【代码事实 + 测试结果】

| `settings.enabled` | `uiWorldGeometry` | 预期 | 实际验证结论 | 测试证据 |
|---|---|---|---|---|
| false | false | 停止 | **PASS**（无订阅/观察器/监听/定时器/快照） | 核心 `r1_dual_switch_matrix` 第 1 组合、`r1_initial_disabled_no_collection` |
| false | true | 停止 | **PASS**（初始 / 重开 / 暂态均不采集） | 核心 `r1_dual_switch_matrix` 第 2 组合、`r1_reopen_flag_false_stays_stopped`、`r1_host_initial_enabled_false_not_collect`；UI 场景 B `r1_ui_initial_disabled_flag_on_no_collection`、`r1_ui_enable_pet_initial_disabled_collects` |
| true | false | 停止 | **PASS**（不采集；重开桌宠不自动开启 flag） | 核心 `r1_dual_switch_matrix` 第 3 组合、`r1_flag_off_pet_toggle_no_collection`、`r1_host_pet_enabled_flag_off_no_collect`、`r1_host_pet_reenable_does_not_auto_enable_flag`；UI `r1_ui_reopen_flag_false_no_collection_no_auto_enable` |
| true | true | 按路由策略运行 | **PASS**（`/` whitelist 采集安全区域，`/file` layout-only，disabled 路由无采集） | 核心 `r1_dual_switch_matrix` 第 4 组合、`r1_reopen_flag_true_restores_new_snapshot`、`r1_reopen_follows_current_route_layout_only`、`r1_reopen_disabled_route_no_collection`、`r1_route_back_to_allowed_resumes_collection`；UI `r1_ui_enabled_true_flag_true_collects`、`r1_ui_reopen_file_layout_only_current_route`、`r1_ui_back_root_whitelist_restores` |

持久化独立性结论：**PASS**。

- 桌宠开关仍只持久化在 `wb-pet-settings`（`PetLayer.vue:110-135,1317-1322`），`settings.enabled` 变化不调用 `FeatureFlags.setFlag`；关闭/重开桌宠后 `wb-pet-feature-flags` 原始字符串在 UI 测试与核心 Host 测试中逐次比对保持一致（`r1_ui_close_immediate_stops_and_clears`、`r1_ui_reopen_restores_by_route_and_flag`、`r1_host_pet_toggle_does_not_modify_flags_storage`）。
- `uiWorldGeometry` 仍位于 `wb-pet-feature-flags`（`FeatureFlags.ts:7,18-26,127-159`），默认 false、严格布尔、版本/损坏回退逻辑未改；`PET_FEATURE_KEYS` 未改（`platform/events/types.ts:123`）。
- 重新开启桌宠不自动开启 `uiWorldGeometry`（UI `r1_ui_reopen_flag_false_no_collection_no_auto_enable` 与核心 `r1_host_pet_reenable_does_not_auto_enable_flag` 验证）。
- 其他 FeatureFlag `activity/businessEvents/behaviorPolicy` 默认值和语义未动，7.2/7.3 回归通过。

---

## 7. 新增测试及真实覆盖内容

### 7.1 新增/补强测试清单（相对首版 R1 报告新增 16 项核心断言 + UI 实例 id 断言）

| 测试/断言 | 覆盖内容与最终状态断言 | 结果 |
|---|---|---|
| `r1_rapid_alternating_close_open_old_timers_ignored` | 同一同步轮 6 次 close→open，中间不 flush；每次开启后仅最新 timer 挂起；旧 timer/RO/IO 回调调用后快照仍为 null、Resources 状态无额外 Observer | **PASS** |
| `r1_rapid_alternating_final_snapshot_valid` | 最终 timer 触发后快照 `pageEpoch=初始+6`、revision 递增、regions 为当前安全区域；RO/IO 仅 1 个活动实例；EventBus 3 订阅；真实监听器计数与初次激活一致 | **PASS** |
| `r1_rapid_alternating_old_callbacks_after_final_no_overwrite` | 最终快照生成后再调用第一批旧 timer/RO/IO 回调，快照对象引用、revision、JSON 均不变且无新 pending timer | **PASS** |
| `r1_rapid_alternating_dispose_clean` | 连续交替后 dispose：监听器真实基线归零、EventBus 0、无 pending timer、快照 null | **PASS** |
| `r1_dispose_precondition` / `r1_dispose_full_cleanup` | Runtime dispose 前存在 pending timer + 快照；dispose 后诊断为 disposed=true、active=false、事件订阅 0、RO/IO/scroll/resize/visibility 全 0、pending=false、hasSnapshot=false、regionCount=0、pageActive=false、routeMode=disabled；实际 timer 已清除、RO/IO 均已 disconnect、监听器基线归零 | **PASS** |
| `r1_dispose_idempotent_no_resurrection` | dispose 后调用旧 timer/RO/IO 回调、再次 dispose/pause/sync：仍无快照/无 timer/无事件监听/无活动 RO/IO | **PASS** |
| `r1_combined_route_pause_flag_close_stopped` | 路由切换到 `/file` + Runtime pause + uiWorldGeometry=false + 桌宠关闭 + page:activated 连续发生：全资源清理、快照 null、事件 0、真实监听器基线归零 | **PASS** |
| `r1_combined_restore_flag_false_stays_stopped` / `r1_combined_restore_paused_stays_stopped` | 部分条件恢复（仅 flag=false 或仅 runtime=paused）均保持停止 | **PASS** |
| `r1_combined_stale_callbacks_no_resurrection` | 条件不满足时调用旧 timer/RO/IO 回调仍不产生采集/快照/订阅 | **PASS** |
| `r1_combined_final_restore_starts_once` / `r1_combined_final_snapshot_new_epoch` | 全部条件恢复后仅启动一次（pending timer 1、尚未重复创建 Observer），flush 后生成新 `pageEpoch` 快照 | **PASS** |
| `r1_combined_stale_after_restore_no_overwrite` | 最终恢复后旧回调调用不改变最终快照引用/revision | **PASS** |
| `r1_get_snapshot_and_ro_callback_gate_without_sync` | 未通知 sync 仅 live getter 变 false 时 `getSnapshot()` 立即 null；旧 RO 回调触发门控 `teardownAll()`，资源状态清零 | **PASS** |
| `r1_timer_callback_gate_without_sync` | 未通知 sync 时 pending timer 回调经门控自行 teardown，无快照/无事件订阅 | **PASS** |
| UI 断言 `getInstanceId()` | 关闭、重新开启前后 Runtime 实例 id 保持不变，验证不重建 PetRuntime | **PASS** |

原有 R1 核心断言（68 项）与 UI 断言（23 项中的其余项）未删除/未弱化：持续覆盖初始关闭、关闭即时清理、RO/IO/pending timer 旧回调隔离、路由/暂停/开关双独立性、Adapter/Registry/Host 接线与生命周期。全部断言均验证最终快照、诊断状态、真实监听器基线、Observer disconnect 状态与 timer pending 状态，不仅统计调用次数。

### 7.2 测试脚本性质说明（避免混淆）

- `/tmp/pet8_2_r1_core_test.js`：**浏览器 JS 环境单元/集成测试**，使用假 ResizeObserver/IntersectionObserver、假定时器、DOM fixture 和 mock 存储；其结果不代表真实浏览器 DOM 观察器实测。结论用 **PASS** 针对逻辑断言。
- `/tmp/test_pet8_2_r1_ui.py`：**无头 Chrome 浏览器环境中的真实前端 App UI 集成测试**，加载真实 `App.vue`/`PetLayer.vue`/Router/RuntimeHost/Adapter/FeatureFlags 与真实页面 DOM（点击真实菜单、设置 Switch、路由跳转、localStorage），但 `/api/*` 业务请求由 mock fetch 返回固定数据；**不是**连接真实后端的端到端测试，也**不是**人工桌面浏览器验收。后端/真实环境端到端结论标记为 **UNKNOWN**。
- 既有阶段 7.1/7.2/7.3/8.2 测试脚本保持原样，未删除/弱化断言。

---

## 8. 全部测试与构建结果【测试结果】

> 最终一轮均在干净进程上执行：Vite 开发服务器 `4022` 在最终源码修改后重启；每个 UI 测试使用全新无头 Chrome user-data-dir 与端口。

| 测试/检查 | 实际结果 |
|---|---|
| 阶段 8.2-R1 核心测试 `/tmp/run_pet8_2_r1_core_test.py` | **通过：84/84**，`STAGE8_2_R1_CORE ok= True total= 84 failed= 0`，`ERRS [] EXCS []` |
| 阶段 8.2-R1 UI 测试 `/tmp/test_pet8_2_r1_ui.py`（无头 Chrome + 真实前端 App，业务 API mock） | **通过：23/23**，`DONE ok= True total= 23 failed= []`，`ERRS [] EXCS []` |
| 阶段 7.1 核心测试 `/tmp/run_pet7_runtime_test.py` | **通过：50/50**，`ERRS [] EXCS []` |
| 阶段 7.1 UI 测试 `/tmp/test_pet7_runtime_ui.py`（无头 Chrome，业务 API mock） | **通过：14/14**，`ERRS [] EXCS []` |
| 阶段 7.2 核心测试 `/tmp/run_pet7_2_core_test.py` | **通过：83/83**，`ERRS [] EXCS []` |
| 阶段 7.2 UI 测试 `/tmp/test_pet7_2_ui.py`（无头 Chrome，业务 API mock） | **通过：29/29**，`ERRS [] EXCS []` |
| 阶段 7.3 核心测试 `/tmp/run_pet7_3_core_test.py` | **通过：91/91**，`ERRS [] EXCS []` |
| 阶段 7.3 UI 测试 `/tmp/test_pet7_3_ui.py`（无头 Chrome，业务 API mock） | **通过：20/20**，`ERRS [] EXCS []` |
| 阶段 8.2 核心测试 `/tmp/run_pet8_2_core_test.py` | **通过：58/58**，`ERRS [] EXCS []` |
| 阶段 8.2 UI 测试 `/tmp/test_pet8_2_ui.py`（无头 Chrome，业务 API mock） | **通过：18/18**，`ERRS [] EXCS []` |
| `npx vue-tsc --noEmit` | **通过**（exit 0） |
| `node scripts/check-ui-tokens.mjs` | **通过**（exit 0）：UI 设计系统门禁通过 |
| `pnpm build`（含 UI Token + vue-tsc + vite build） | **通过**（exit 0）：`✓ built in 14.24s` |

构建仅输出既有第三方 `@vueuse/core` Rollup 纯注释提示、空 `spark-md5` chunk 提示和体积 >500kB 提示；未新增依赖，未引入新的构建错误。

---

## 9. 最终自审结论【结论汇总】

| 自审范围 | 结论 | 依据摘要 |
|---|---|---|
| 状态通知时序（初始同步/同步 watcher 竞态/通知及时性/订阅注销/重复丢失泄漏） | **PASS** | 源码 `PetLayer.vue:351-366,1324-1328,1416-1418,1455-1457`、`PetLayerAdapter.ts:17-18,43-71,93-104`、`registry.ts:12-65`、`PetRuntimeHost.ts:34-45,74-78,87-93,113-119,148-202,211-218`；核心与 UI 断言通过 |
| 资源清理完整性（RO/IO/scroll/resize/visibility/timer/快照/DOM 引用/Runtime dispose/保留状态通知） | **PASS** | `UIWorldObserver.ts:196,507-519,541-552,572-583,641-688,707-712`；核心 `r1_dispose_full_cleanup`、关闭即时清理及 UI 关闭即时断言通过；自审补充 `eventRoutePath` 清理 |
| 旧回调隔离（RO/IO/timer/关闭后即时重开/连续快速关闭开启/路由+pause+Flag 同时） | **PASS** | `UIWorldObserver.ts:108-110,364-370,523-530,554-560,585-639,678-704,782-835,849-946`；核心新增交替/组合/旧回调断言通过 |
| 双开关矩阵与持久化独立性 | **PASS** | 核心 `r1_dual_switch_matrix` 四组合及 `r1_host_*` 持久化断言；UI `r1_ui_*` 真实 localStorage 字符串比对；`FeatureFlags.ts:7,18-26,127-159`、`platform/events/types.ts:123` 未改 |
| 测试真实性与不弱化既有测试 | **PASS** | 既有测试脚本未修改；R1 核心 84/84、R1 UI 23/23、7.1/7.2/7.3/8.2 核心与 UI 全量回归通过；报告明确区分 mock 单元测试 / 无头浏览器+API mock UI 测试 |
| 真实后端端到端 / 人工桌面浏览器验收 | **UNKNOWN** | 当前仅在无头 Chrome 中加载真实前端 App 并 mock 业务 API；未连接真实 Go 后端，未做人工桌面浏览器验收；本阶段未要求且禁止扩展范围 |

**最终结论：阶段 8.2-R1 自审通过（PASS）。** 自审发现并修复 1 处清理残留（`eventRoutePath`），补充 16 项核心断言与 UI Runtime id 不变断言；未发现残留 FAIL 项；既有回归、TypeScript 与生产构建全部通过。未进行 Git commit、push 或部署，未进入阶段 8.3，停止等待人工审核。

---

## 10. 未解决风险【说明】

1. **测试脚本位于仓库外 `/tmp`**：沿用阶段 8.2 组织方式，未在仓库内建立测试脚手架，以避免引入新依赖；后续如需入仓测试需评审测试基础设施。
2. **`getPetEnabled` 为可选参数，缺省视为 enabled=true**：仅兼容未接入 Adapter 的独立 Observer 实例/既有核心测试；生产构造点仅 `PetRuntimeHost.ts:113-119` 且始终传入 Adapter getter。若未来新增直接 `new UIWorldObserver` 调用方，必须显式传入该 getter。
3. **门控仅接入 AdapterSnapshot.enabled**：未额外用 `hostVisible/pageVisible/mounted` 门控 Observer；路由策略与文档可见性继续由既有逻辑负责，符合本任务要求的最小布尔状态边界；UI/Pet 可见性与路由页面隐藏仍按既有逻辑处理。
4. **未收到同步通知的直接状态变更兜底**：若外部绕过 Adapter/Host 直接改 live getter，`getSnapshot()` 会立即返回 null、任一回调触发时会自行 teardown，但资源清理要等到下一次回调/sync；当前仓库内只有 `PetLayer` 设置变更路径，均经同步 watcher 通知，不存在绕过。
5. **真实环境验证边界**：无头 Chrome UI 测试业务 API 为 mock，不覆盖真实 Go/SQLite/后端网络延迟或人工桌面浏览器交互；相关端到端验收标记 UNKNOWN。
6. **重复订阅 cleanup 语义**：对同一监听器重复订阅时返回 no-op 退订函数（避免重复通知且不误删首次订阅）；当前唯一 Host 订阅路径不会重复订阅同一监听器，风险低。

---

## 11. 明确未修改的关键模块【代码事实】

- 未修改 `frontend/src/living-pet/runtime/PetRuntime.ts`（Runtime 生命周期语义保持原样；未使用 `runtime.pause()` 替代 Observer 门控）
- 未修改 `frontend/src/living-pet/runtime/FeatureFlags.ts`、`frontend/src/living-pet/runtime/types.ts`（`uiWorldGeometry` 默认 false、key/版本/严格布尔语义不变）
- 未修改 `frontend/src/living-pet/world/UIWorldPolicy.ts`、`UIWorldRegion.ts`、`UIWorldSnapshot.ts`
- 未修改 `frontend/src/living-pet/awareness/*`（ActivityObserver、BusinessBridge、RouteObserver 等）、`frontend/src/living-pet/behavior/*`
- 未修改 `frontend/src/platform/events/*`（15 类事件与载荷守卫、`PET_FEATURE_KEYS` 不变）
- 未修改 `frontend/src/pet2d/ai/*`、`frontend/src/pet2d/components/Pet2D.vue` 及 Pet2D 渲染/动画/素材逻辑
- 未修改 PetLayer 物理、位置、边界、拖拽、动画、交互、AI、模板、设置弹窗与既有生命周期/持久化 watcher；仅新增启用状态同步通知 watcher（`PetLayer.vue:1324-1328`）
- 未修改 `frontend/src/App.vue`、`DefaultLayout.vue`、`HomeView.vue` 或其他业务页面
- 未修改 Go 后端、SQLite、AI API、`/api/pet/think`、`package.json`/`pnpm-lock.yaml`（无新依赖）
- 未修改 `docs/LIVING_PET_ARCHITECTURE_V2.md` 或其他架构文档；未新增 3D/GLB/生产测试代码
- 未执行 Git commit、push 或部署

最终修改完成并停止，等待人工审核，不进入阶段 8.3。

---

## 12. 最终独立验收审查（2026-12-17，只读复核）

> 审查性质：只读独立验收审查；未修改任何源码/测试/配置，仅在本报告追加本节。  
> 仓库根目录确认：任务路径 `/data/workspace/tmp/Workbench` 不存在（Linux 大小写敏感）；实际仓库根目录为 `/data/workspace/tmp/workbench`（`git rev-parse --show-toplevel` = `/data/workspace/tmp/workbench`），以下源码路径均相对该根目录。  
> 复核方式：逐文件阅读实际源码与测试脚本；独立重启 Vite（`4022`）与全新无头 Chrome，重跑 `/tmp/pet8_2_r1_core_test.js` 与 `/tmp/test_pet8_2_r1_ui.py`。  
> 复核结果：核心 `ok=true total=84 failed=0`，UI `DONE ok=True total=23 failed=[]`（结果文件 `/tmp/pet8_2_r1_core_result.json`、`/tmp/pet8_2_r1_ui_result.json` 于 2026-12-17 10:01/10:02 更新）。

### 12.1 enabled 状态通知链核验

| 核验项 | 结论 | 源码/方法/行号与测试证据 |
|---|---|---|
| 初始 `settings.enabled` 同步到 Adapter | **PASS** | `frontend/src/components/pet/PetLayer.vue:110-135` 载入 `settings`；`:351-366` 创建 Adapter，`:355` `enabled: settings.enabled`；`:1416-1418` `onMounted` 注册 Adapter。`PetLayerAdapter.ts:43-56` `subscribeEnabled` 订阅时立即回调 `adapter.getSnapshot().enabled`；`PetLayerAdapter.ts:18` 初始化 `lastBroadcastEnabled`；`registry.ts:53-59` `subscribePetLayerAdapter` 订阅时立即回调当前适配器。测试 `r1_adapter_subscribe_initial_and_dedupe`、`r1_registry_subscribe_initial_sync`、`r1_host_initial_enabled_false_not_collect`、`r1_host_adapter_registered_initial_enabled_true_collects`；UI `r1_ui_enable_pet_initial_disabled_collects` |
| watcher 初始化时序漏洞 | **PASS** | `PetLayer.vue:1324-1328` 同步通知 watcher 在 setup 阶段注册，早于 `onMounted` 注册 Adapter（`:1416-1418`）；`settings.enabled` 在 PetLayer 中仅 `closePet()` `:1003` 一处赋值（其余为设置弹窗 v-model），setup 同步阶段无赋值；初始状态由订阅时读取实时快照同步，不依赖 watch 首次触发 |
| 关闭/重新开启可靠通知 Observer | **PASS** | `PetLayer.vue:1326-1328`（`flush:'sync'`）→ `PetLayerAdapter.ts:59-71` `notifyEnabledChange` → `PetRuntimeHost.ts:150-153` `syncWorldForPetState` → `UIWorldObserver.ts:148-184` `sync()`；真实点击 `btn.click()` 同步栈内读取到 `petEnabled=false/active=false/快照=null`（UI `r1_ui_close_immediate_stops_and_clears`）；重开恢复见 `r1_ui_reopen_restores_by_route_and_flag`、核心 `r1_reopen_creates_new_snapshot_epoch` |
| Adapter 订阅/注销完整 | **PASS** | `PetLayerAdapter.ts:43-57` `subscribeEnabled`（Set 去重 + cleanup）；`:59-71` `notifyEnabledChange`（值变化去重 + 异常隔离）；`:93-104` `dispose()` 清空监听并 `unregisterPetLayerAdapter`。测试 `r1_adapter_subscribe_initial_and_dedupe`、`r1_adapter_notify_only_on_change`、`r1_adapter_unsubscribe_stops_notification`、`r1_adapter_listener_exception_isolated_and_dispose`、`r1_adapter_disposed_ignores_notify` |
| Registry 订阅/注销完整 | **PASS** | `registry.ts:12-20` 通知封装；`:23-35` 注册/替换（替换前释放旧适配器）；`:38-42` 注销；`:53-65` 订阅即回调当前值并返退订。测试 `r1_registry_subscription_lifecycle`、`r1_registry_subscribe_initial_sync` |
| RuntimeHost 订阅/注销完整 | **PASS** | `PetRuntimeHost.ts:34-45` WeakMap cleanup；`:74-78` 替换旧 Host 清理；`:148-176` `applyAdapter` 先清旧 Adapter 订阅再订阅新 Adapter（同 Adapter 早退防重复）；`:179` 唯一注册表订阅；`:183-201` cleanup 同时清理注册表订阅与 Adapter 订阅；`:211-218` `destroyPetRuntimeHost` 调用 `disposeHostPetStateSubscription`。测试 `r1_host_destroy_cleans_adapter_subscription`、`r1_host_destroy_registry_clean`、`r1_host_adapter_dispose_stops_immediately` |
| 重复通知/快速切换/销毁后残留 | **PASS** | 去重：`PetLayerAdapter.ts:18,48,62`；注册表 `registry.ts:24,55`；Host `PetRuntimeHost.ts:155`；Observer `ensureSubscription` `UIWorldObserver.ts:364-377`。快速切换/反复开关：`r1_repeated_close_open_*`、`r1_rapid_alternating_*`、`r1_repeated_toggle_no_listener_or_timer_leak`；销毁后通知不复活：`r1_host_destroy_cleans_adapter_subscription`、`r1_adapter_disposed_ignores_notify` |
| 未收到通知时的 getter/回调兜底 | **PASS** | `UIWorldObserver.ts:202-207` `getSnapshot` 门控；`:241-269` `safeFlag/safeRuntimeRunning/safePetEnabled/isRuntimeAndFeatureActive`；`:585-639` resize/scroll/RO/IO 回调和 `:690-705` timer 回调入口均检查门控并 `teardownAll()`；`:849-855,944-946` `flush` 入口/写入前再校验。测试 `r1_get_snapshot_and_ro_callback_gate_without_sync`、`r1_timer_callback_gate_without_sync` |

补充说明（非 FAIL）：若外部绕过通知仅改 live getter，`getSnapshot()` 立即返回 null，资源清理发生在下一次回调/sync；当前仓库内 `settings.enabled` 变更均经同步 watcher 通知，无绕过路径。

### 12.2 `teardownAll()` 清理完整性核验

`UIWorldObserver.ts:507-519` `teardownAll()` 实际调用链逐项核实：

| 资源/状态 | 结论 | 实际实现/行号与测试证据 |
|---|---|---|
| ResizeObserver 断开 | **PASS** | `teardownAll():512` → `detachDomObservation():678-680` → `disconnectResizeObserver():641-650`（置 null + `disconnect()`）；`r1_close_disconnects_resize_observer`、`r1_dispose_full_cleanup`、`r1_immediate_reopen_no_duplicate_observers` |
| IntersectionObserver 断开 | **PASS** | `detachDomObservation():681` → `disconnectIntersectionObserver():652-661`；`r1_close_disconnects_intersection_observer`、`r1_dispose_full_cleanup` |
| scroll 采集监听移除 | **PASS** | `detachDomObservation():682` → `removeScrollListeners():663-675` 按 `scrollListeners` 保存的闭包引用移除并清空 `scrollTargets/scrollListeners`；`r1_close_removes_scroll_resize_visibility_listeners`（监听器 tracker 实际 add/remove 计数） |
| window resize 监听移除 | **PASS** | `detachDomObservation():683` → `removeResizeListener():572-583` 按 `resizeListener` 引用移除并置空；同上与 `r1_dispose_full_cleanup` |
| visibilitychange 监听移除 | **PASS** | `teardownAll():511` → `removeVisibilityListener():541-552` 按保存引用移除；保留的最少通知能力在 Adapter/Registry/Host（`PetLayerAdapter.ts:43-71`、`PetRuntimeHost.ts:148-201`），Observer 关闭后 0 页面监听 |
| pending timer 取消 | **PASS** | `teardownAll():509` → `cancelRefresh():707-712` `clearTimeout` + 置 null；`r1_close_cancels_pending_timer`、`r1_pending_timer_cancelled_and_invalidated`、`r1_dispose_full_cleanup` |
| EventBus 订阅移除 | **PASS** | `teardownAll():510` → `removeAllEventSubscriptions():390-393`（逐项 `removeSubscription():379-388`）；`r1_close_clears_event_subscriptions`、`r1_dispose_full_cleanup` |
| 最新快照清空 | **PASS** | `teardownAll():513` `snapshot = null`；`getSnapshot():202-207` 门控返回 null；`r1_close_clears_snapshot_immediately`、`r1_dispose_full_cleanup` |
| DOM 引用释放 | **PASS** | `detachDomObservation():684-687`：`layoutRoot=null`、`regionElements=[]`、`regionMarkers.clear()`、`ioRatios.clear()`；`r1_dispose_full_cleanup` 检查 `regionCount=0` 及 RO/IO/监听资源 |
| `eventRoutePath` 重置 | **PASS** | `teardownAll():514` `eventRoutePath = null`（自审修复项，本轮确认在位） |
| Runtime dispose 无残留 | **PASS** | `UIWorldObserver.ts:193-197` `dispose()` 置 `disposed=true` 后 `teardownAll()`；`r1_dispose_full_cleanup` 检查 disposed/active/订阅/RO/IO/scroll/resize/visibility/pending/快照/regionCount/实际 timer cleared/RO&IO disconnect/真实监听器基线与 EventBus 0；`r1_dispose_idempotent_no_resurrection`；UI `r1_ui_app_unmount_full_cleanup`（Host/Adapter/Registry null、EventBus 0、World disposed） |
| 重复调用 teardown/dispose 安全 | **PASS** | `pause():187-190`、`dispose():193-197`、`teardownAll` 下各清理函数均先判空或置空引用；`r1_dispose_idempotent_no_resurrection` 在 dispose 后再次 dispose/pause/sync 并调用旧回调仍保持零资源；`r1_repeated_toggle_no_listener_or_timer_leak`（12 次循环） |

补充说明（非 FAIL）：`setupDomObservation()` `:786-798` / `:802-816` 在 `observe()` 抛异常时只置空字段、未显式 `disconnect()` 局部刚构造的观察器；属既有防御性异常分支，正常浏览器 API 不触发，不影响正常关闭/dispose 清理结论，但可列入后续低风险改进。

### 12.3 `gateEpoch` / `observationGeneration` 隔离核验

| 回调/场景 | 结论 | 校验位置/源码行号与测试证据 |
|---|---|---|
| `gateEpoch` 递增与校验 | **PASS** | 字段 `UIWorldObserver.ts:108`；唯一递增 `teardownAll():508`；EventBus 包装器捕获/比较 `ensureSubscription():364-370`；visibility 监听包装器 `ensureVisibilityListener():523-530` |
| `observationGeneration` 递增与校验 | **PASS** | 字段 `:110`；递增 `detachDomObservation():679`；RO 回调 `setupDomObservation():788-791`；IO 回调 `:805-808`；scroll 监听 `:832-835`；resize 监听 `ensureResizeListener():554-560`；timer 回调 `scheduleRefresh():698-702` |
| 已排队 RO 回调 | **PASS** | 旧回调捕获 generation 与当前不一致直接 return；测试 `r1_stale_callbacks_after_close_noop`、`r1_old_ro_callback_after_reopen_ignored`（真实调用 `roOld.cb()` 后快照引用/revision 不变）、`r1_old_ro_io_callbacks_after_close_no_snapshot`、`r1_rapid_alternating_*` |
| 已排队 IO 回调 | **PASS** | 同上；测试 `r1_old_io_callback_after_reopen_ignored`（传入真实 `IntersectionObserverEntry` 形状并断言快照 JSON/引用不变）、`r1_combined_stale_callbacks_no_resurrection` |
| 已排队 timer 回调 | **PASS** | timer 回调先查 `disposed || generation !== observationGeneration`（`:700`）；测试 `r1_pending_timer_cancelled_and_invalidated`、`r1_old_timer_callback_after_close_no_snapshot`、`r1_old_timer_callback_after_reopen_ignored`、`r1_old_timer_callback_after_reopen_does_not_overwrite` |
| 关闭后立即重新开启 | **PASS** | 关闭 `teardownAll` 递增 `gateEpoch` + `detach` 递增 generation；立即 `sync()`→`activatePage()` 递增 `pageEpoch`（`:484`）并重建新监听/timer；测试 `r1_immediate_reopen_pending_single_activation`、`r1_immediate_reopen_no_duplicate_observers`、`r1_reopen_creates_new_snapshot_epoch` |
| 旧回调在重新开启后才执行 | **PASS** | 旧 epoch/generation 不匹配直接 return，不写 `ioRatios`/快照/不调度 timer；测试见上 `r1_old_*_after_reopen_*` 与 `r1_rapid_alternating_old_callbacks_after_final_no_overwrite` |
| 多次快速开关 | **PASS** | 同一同步轮 6 次 `close→open`：旧 5 个 timer 回调与旧 RO/IO 回调实际调用后均被丢弃，仅最终 timer 生成快照，`pageEpoch=初始+6`、RO/IO 仅 1 活动实例、事件订阅 3、真实监听器计数与首次激活一致；测试 `r1_rapid_alternating_close_open_old_timers_ignored`、`r1_rapid_alternating_final_snapshot_valid`、`r1_rapid_alternating_dispose_clean` |
| 路由/暂停/Flag/enabled 同时变化 | **PASS** | 同一轮执行 `route:changed(/file) → pause → flag off → pet off → page:activated`，随后部分条件恢复均停止；旧回调调用不复活；全部恢复后仅启动一次并生成新 epoch 快照；测试 `r1_combined_route_pause_flag_close_stopped`、`r1_combined_restore_flag_false_stays_stopped`、`r1_combined_restore_paused_stays_stopped`、`r1_combined_stale_callbacks_no_resurrection`、`r1_combined_final_restore_starts_once`、`r1_combined_final_snapshot_new_epoch`、`r1_combined_stale_after_restore_no_overwrite` |
| 旧回调不能写新快照/重启旧观察器/覆盖新状态 | **PASS** | 所有旧回调调用后断言 `getSnapshot()===最终快照引用`、revision 不变、pending timer 不变；无新 RO/IO 实例且旧实例 inactive；源码见上述 wrapper/校验位置 |
| 旧 EventBus/visibility 监听器闭包测试覆盖边界 | **PASS（源码）/ 测试间接** | `ensureSubscription:364-370` 与 `ensureVisibilityListener:523-530` 均捕获并校验 `gateEpoch`；测试通过 teardown 后发射 `route:changed/page:activated` 不复活验证（`r1_route_change_and_close_simultaneous_stopped`、`r1_combined...`），但未像 RO/IO/timer 一样保存旧 EventBus/visibility 闭包在重开后手工调用（见 §12.6 测试边界，非 FAIL） |

### 12.4 双开关矩阵与持久化独立性核验

| settings.enabled | uiWorldGeometry | 预期 | 结论 | 证据 |
|---|---|---|---|---|
| false | false | 停止 | **PASS** | 核心 `r1_dual_switch_matrix` 组合 1、`r1_initial_disabled_no_collection`（`UIWorldObserver.ts:257-268`） |
| false | true | 停止 | **PASS** | 核心 `r1_dual_switch_matrix` 组合 2、`r1_host_initial_enabled_false_not_collect`、`r1_reopen_flag_false_stays_stopped`；UI `r1_ui_initial_disabled_flag_on_no_collection`、`r1_ui_enable_pet_initial_disabled_collects` |
| true | false | 停止 | **PASS** | 核心 `r1_dual_switch_matrix` 组合 3、`r1_flag_off_pet_toggle_no_collection`、`r1_host_pet_enabled_flag_off_no_collect`、`r1_host_pet_reenable_does_not_auto_enable_flag`；UI `r1_ui_reopen_flag_false_no_collection_no_auto_enable` |
| true | true | 按路由策略 | **PASS** | 核心 `r1_dual_switch_matrix` 组合 4、`r1_reopen_follows_current_route_layout_only`、`r1_reopen_disabled_route_no_collection`、`r1_route_back_to_allowed_resumes_collection`；UI `r1_ui_enabled_true_flag_true_collects`、`r1_ui_reopen_file_layout_only_current_route`、`r1_ui_back_root_whitelist_restores` |

持久化独立：**PASS**。

- `PetLayer.vue:1317-1322` 只写 `wb-pet-settings`；无 `setFlag`/`wb-pet-feature-flags` 写入（对 `adapter/`、`world/`、`PetRuntimeHost.ts`、`PetLayer.vue` 搜索 `setFlag|wb-pet-feature-flags` 仅命中 PetLayer 的 settings 存储）。
- `FeatureFlags.ts:7,18-26,127-159` 未改；`platform/events/types.ts:123` 未改；关闭/开启桌宠前后 UI 测试比对 `localStorage['wb-pet-feature-flags']` 原始字符串一致（`r1_ui_close_immediate_stops_and_clears`、`r1_ui_close_dom_and_settings_state`、`r1_ui_reopen_restores_by_route_and_flag`），核心 Host 测试 `r1_host_pet_toggle_does_not_modify_flags_storage` 一致。

### 12.5 测试真实性核验

| 核验项 | 结论 | 实际检查证据 |
|---|---|---|
| 84 项核心断言检查最终快照/资源状态而非仅调用次数 | **PASS** | 检查 `/tmp/pet8_2_r1_core_test.js`：`emptyDiag` 校验 active/eventSubscriptions/RO/IO/scroll/resize/visibility/pending/hasSnapshot；关闭用例同时断言 `getSnapshot()===null`、`listenerTracker.stats()` 真实 EventTarget add/remove 归基线、RO/IO spy 的 `disconnectCount/active`、timer pending/`cleared`、EventBus `listenerCount`；恢复用例断言 `snapshot.pageEpoch/revision/regions` 与实例计数。测试名 `r1_close_*`、`r1_reopen_*`、`r1_repeated_toggle_no_listener_or_timer_leak`、`r1_dispose_full_cleanup` |
| 关闭后立即重开确实执行旧回调 | **PASS** | `r1_old_ro_callback_after_reopen_ignored`（先 `h.close(); h.open(); h.timer.runAll()` 后真实调用 `roOld.cb()`）、`r1_old_io_callback_after_reopen_ignored`（真实调用 `ioOld.cb(entries)`）、`r1_old_timer_callback_after_reopen_ignored` / `..._does_not_overwrite`（真实调用旧 timer `record.fn()`），断言快照引用/revision/JSON 不变与 pending timer 状态；`r1_rapid_alternating_close_open_old_timers_ignored` 同轮 6 次开关后调用 5 个旧 timer + 旧 RO/IO |
| dispose 后检查监听器/观察器/timer/快照/订阅残留 | **PASS** | `r1_dispose_full_cleanup` 检查 diag 全字段、真实 `listenerTracker.stats()` 基线、`events.listenerCount()===0`、`timer.pending.size===0` 且 `pendingRec.cleared===true`、RO/IO 全部 inactive + disconnectCount=1、`getSnapshot()===null`；`r1_dispose_idempotent_no_resurrection` 再次调用旧回调/dispose/pause/sync 后仍无残留 |
| 组合竞态测试覆盖多个状态同时变化 | **PASS** | `r1_combined_route_pause_flag_close_stopped` 同一同步段顺序改变 route `/file`、runtime `paused`、flag `false`、pet `false` 并发射 `page:activated`，再分阶段恢复 flag/runtime/pet 验证停止/恢复与最终快照；断言旧 timer/RO/IO 调用不复活；UI `r1_ui_route_switch_with_close_stays_stopped` 真实点击关闭后立即 `router.push('/file')` |
| 23 项 UI 测试确实运行在浏览器环境 | **PASS** | `/tmp/test_pet8_2_r1_ui.py:1-6,45-145` 通过 websockets/CDP 控制真实无头 Chrome，`Page.navigate` 加载 Vite 真实前端入口 `/`，实际 DOM 派发 contextmenu、点击 `.pet-menu` 关闭按钮、点击设置弹窗 `role=switch`、导入真实 `/src/router/index.ts` 并读取真实 `window.__petRuntime`；仅 `/api/*` fetch 被 mock（`MOCK` 第 7-43 行），没有固定返回 world 结果；断言覆盖 DOM/launcher/settings/localStorage/路由/World 快照 |
| Runtime 实例 ID 断言有实际意义 | **PASS** | UI 脚本 `wait_app_ready`（第 92-101 行）返回 `id: h.getInstanceId()`；`close_pet_via_menu`（第 115-124 行）与 `reopen_state`（第 245 行）读取同一 id；断言 `r1_ui_close_immediate_stops_and_clears`（第 191-204 行）`closed['id']==initial['id']`、`r1_ui_reopen_restores_by_route_and_flag`（第 248-262 行）`reopen_state['id']==initial['id']`；`PetRuntime` 构造时 `id = pet-runtime-${++runtimeSequence}`，若重建则 id 变化，能真实捕获 Runtime 重建 |
| Mock 与真实浏览器 UI 边界清楚 | **PASS** | 报告及脚本均明确核心测试使用假观察器/假定时器/DOM fixture；UI 测试为无头 Chrome 真实前端 App DOM/UI/路由/localStorage，但业务 API 为 fetch mock；未把 mock 结果描述为真实后端端到端或人工浏览器验收 |
| 是否存在跳过/放宽断言/固定 mock 导致假通过 | **PASS** | 逐段检查 `/tmp/pet8_2_r1_core_test.js` 与 `/tmp/test_pet8_2_r1_ui.py`：无 `skip`/`if (false)` 跳过分支；每项 `check(name, ok, detail)` 汇总 `ok=checks.every(...)`；核心异常走 `check('test_script_exception', false, ...)`，UI 异常直接使脚本非正常结束/结果文件不更新；本轮独立重跑结果文件实际为 84/84、23/23 且 `failed=0/[]`、`errs=[]/excs=[]`。既有 7.1/7.2/7.3/8.2 测试脚本未被本次审计改动或删除 |
| 真实后端端到端 / 人工桌面浏览器验收 | **UNKNOWN** | UI 测试业务 API 为 mock，未连接真实 Go/SQLite 后端，无人工桌面浏览器验收记录；不阻塞本 R1 代码级验收，但不能据此宣称真实后端/生产环境端到端已验证 |

### 12.6 尚存风险及其影响

| 风险 | 影响 | 评估 |
|---|---|---|
| 核心/UI 测试脚本位于 `/tmp` 且依赖本机 Vite/Chrome 环境（未入仓、未纳入 CI） | 回归测试不可由仓库直接复现；环境变化可能导致后续无法执行 | 低（不影响当前实现正确性，需后续测试基建评审） |
| `UIWorldObserverOptions.getPetEnabled` 可选且缺省 true（`UIWorldObserver.ts:38-39,257-258`） | 未来若出现非 Host 的直接构造调用且未传 getter，会失去桌宠门控 | 低（当前仓库唯一构造点 `PetRuntimeHost.ts:113-119` 已传入；建议后续保持约束） |
| 门控仅接 AdapterSnapshot.enabled，不含 `hostVisible/pageVisible/mounted` | 这些可见性由既有路由与 `document.hidden` 策略负责；若未来期望 Observer 独立受 hostVisible 门控需扩展 | 低（符合 R1 任务范围“最小布尔状态”） |
| 绕过通知仅改 live getter 时资源清理延后到下一次回调/sync | `getSnapshot()` 仍立即 null；资源可能短暂保留到下一次事件 | 低（当前所有 `settings.enabled` 变更均走同步 watcher 通知，无绕过路径） |
| 重复订阅同一监听器返回 no-op 退订（`PetLayerAdapter.ts:45`、`registry.ts:55`） | 调用方误用第二次退订函数不能移除首次订阅；当前 Host 仅订阅一次，无实际泄漏 | 低 |
| `setupDomObservation()` `observe()` 异常分支未 disconnect 局部观察器（`UIWorldObserver.ts:786-798,802-816`） | 浏览器 API 异常场景下理论上可能残留局部观察器对象直到 GC；正常路径不受影响 | 低（既有防御分支，未在本 R1 修改） |
| 未保存旧 EventBus/visibility 监听器闭包在重开后手工调用测试 | 这两类旧回调隔离主要靠源码 `gateEpoch` 包装 + teardown 移除及事件发射验证，未像 RO/IO/timer 一样有直接旧闭包重调用断言 | 低（源码校验明确，测试间接覆盖） |
| 真实后端/人工桌面浏览器未验证 | 无法确认真实后端网络延迟、真实用户环境布局/可见性差异 | UNKNOWN（按本阶段 mock 测试边界如实记录） |

### 12.7 独立验收结论

| 验收域 | 结论 |
|---|---|
| enabled 状态通知链（初始同步/时序/订阅注销/重复与销毁/兜底门控） | **PASS** |
| `teardownAll()` 资源清理与重复调用/Runtime dispose | **PASS** |
| 旧回调隔离（RO/IO/timer/快速开关/组合竞态） | **PASS** |
| 双开关矩阵与持久化独立性 | **PASS** |
| 核心测试 84 项真实性与无假通过检查 | **PASS** |
| 浏览器环境 23 项 UI 测试真实性与 Runtime ID 断言 | **PASS** |
| 真实后端端到端 / 人工桌面浏览器验收 | **UNKNOWN** |
| 是否发现 FAIL 项 | **无** |
| 是否具备阶段 8.2 正式验收条件（R1 范围） | **具备**（代码、清理、隔离、双开关、类型检查、生产构建与自动化测试范围内 PASS；真实后端/人工浏览器验收为 UNKNOWN，需按实际验收流程另行确认） |

**独立审查最终结论：PASS（未发现 FAIL 项；真实后端端到端/人工桌面浏览器验收为 UNKNOWN）。**  
本次审查未修改任何源码、测试或配置，仅更新本报告新增本章节；未提交、未推送、未部署；已停止，等待人工审核，不进入阶段 8.3。

---

## 13. 阶段 8.2 正式验收归档（2026-12-17）

| 归档项 | 结果 |
|---|---|
| 阶段状态 | **正式验收通过（含 8.2-R1）** |
| R1 独立审查 | **PASS**，未发现 FAIL 项（`STAGE8_2_R1_FIX_REPORT.md` §12.7） |
| R1 核心测试 | **84/84 通过**（`/tmp/pet8_2_r1_core_test.js`） |
| 无头 Chrome 前端 App UI 测试（业务 API mock） | **23/23 通过**（`/tmp/test_pet8_2_r1_ui.py`） |
| 既有回归 | 阶段 7.1 核心/UI 50/50、14/14；7.2 83/83、29/29；7.3 91/91、20/20；8.2 58/58、18/18，全部通过 |
| TypeScript 与生产构建 | `vue-tsc --noEmit`、UI Token 门禁、`pnpm build` 全部通过 |

### 13.1 保留的 UNKNOWN / 风险（不删除、不隐藏）

1. **真实后端端到端与人工桌面浏览器验收未执行（UNKNOWN）**：UI 测试为无头 Chrome 加载真实前端 App，但 `/api/*` 业务请求使用 mock；未连接真实 Go/SQLite 后端，未做人工桌面浏览器验收。
2. **EventBus/visibility 旧回调缺少重开后直接调用测试（测试覆盖边界）**：RO/IO/timer 已有旧闭包重开后直接调用断言；`gateEpoch` 对 EventBus/visibility 的隔离由源码（`UIWorldObserver.ts:364-370,523-530`）与事件发射测试间接验证。
3. **R1 测试脚本暂存在 `/tmp`，CI 尚不可复现（工程风险）**：脚本依赖本机 Vite/Chrome 环境且未入仓；不影响当前实现正确性，但后续回归需人工环境或另立测试基建决策。
4. **Observer 可选 enabled getter 的默认值及 observe 异常分支风险（低风险代码隐患）**：`getPetEnabled` 缺省视为 true（`UIWorldObserver.ts:38-39,257-258`），当前仅 `PetRuntimeHost.ts:113-119` 构造且始终传入；`setupDomObservation()` 的 `observe()` 异常分支（`:786-798,802-816`）未显式 disconnect 局部观察器，属既有防御分支。

上述 UNKNOWN/风险均原样保留；阶段 8.2 验收通过不表示这些项已关闭。阶段 8.3 已正式决策为方案 C（`DEFERRED / NOT IMPLEMENTED`，不新增几何消费者桥接层，保留现有 UIWorldObserver），见 `frontend/src/pet2d/docs/STAGE8_3_ARCHITECTURE_DECISION.md`；设计准备历史记录见 `frontend/src/pet2d/docs/STAGE8_3_DESIGN_PREP_REPORT.md`。
