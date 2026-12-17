# 阶段 9.2B-R4：B-lite 按需快照刷新实施报告

> 日期：2026-12-17  \
> 项目路径：`/data/workspace/tmp/workbench`  \
> 分支 / HEAD：`main` / `43011a0`  \
> 唯一实施依据：`frontend/src/pet2d/docs/STAGE9_2B_R3_DESIGN_REPORT.md`（未修改）  \
> 结论：**R4 实施完成；`make test-pet`、`vue-tsc --noEmit`、UI Token 门禁、`pnpm build` 全部通过；未提交、未推送、未部署。**

---

## 1. 实施摘要

本阶段按 R3 最终设计实现 B-lite 按需快照刷新闭环，修复 O-1（静态页面无事件时快照 5s 过期后 World 移动无法恢复）：

- `UIWorldObserver` 增加受控 `requestRefresh()`：复用现有 100ms 单一定时器/单飞 flight，支持已有事件刷新合并、并发合并、1000ms 最小启动间隔、2000ms 失败冷却、所有 flush 提前出口/异常/teardown 的 settle-once 结算；成功返回实际发布的 `revision/pageEpoch/capturedAt`；失败/取消通过 `settled` 守卫保证每张票据恰好 resolve 一次。
- `PetRuntimeHost` 增加窄 Refresh Proxy：自己持有 Deferred 与 `pendingProxyTickets`，Host 清理/销毁/替换时同步结算所有旧票据为 `cancelled(host-disposed)`，不等待底层 Observer Promise；Host 代理映射为最小 `UIWorldMoveRefreshOutcome`（不向 PetLayer 传几何/快照元数据）。
- `UIWorldMoveSuggestion.ts` 增加按需刷新契约：Provider 先做 `isSourceEnabled` 短路与快照新鲜度判断（fresh 绝不刷新），仅 stale/missing 调 Host 代理；Consumer 自建独立 `pendingTickets` Deferred（对应 R3 概念 `pendingConsumerTickets`），`dispose()` 立即结算，校验 provider 对象身份 + generation，completion 永不 reject。
- `PetLayer.vue` 仅在现有 `scheduleNext()` 本地 walk 分支且 `isWorldMoveEligible()` 满足时调用 `requestRefreshIfStale`；实现单槽 `pendingWorldRefresh` + token、现有唯一 `loop()` 消费续体、P-LOOP 安全门禁不变量、`cancelWorldMove` 早退前无条件失效 pending、`scheduleNext`/idle 分支 pending guard、`stopLoop` 同步失效 pending 等；未新增 rAF/timer/调度器或快照字段。
- 新增 R4 专项核心/UI 测试并接入 `make test-pet`；全量测试 14/14 PASS、575/575 assertions。
- 未修改 `UIWorldSnapshot` 字段/隐私白名单、未增加 scroll 监听（O-2 不做）、未改双开关默认值与 v1 存储、未改 floor 物理/概率规则、未改 AI/Behavior/Pet2D/后端/3D/依赖。

---

## 2. 实际修改文件清单与内容

本阶段修改/新增的**唯一**符合授权范围文件如下（未修改架构文档、R3 报告或其他既有报告/配置/依赖/后端；`frontend/dist` 为构建产物且已被 `.gitignore` 忽略，不计入源码修改）：

| 文件 | 动作 | 主要修改内容 |
|---|---|---|
| `frontend/src/living-pet/world/UIWorldObserver.ts` | 修改（原未跟踪文件） | 新增 `UIWORLD_ON_DEMAND_REFRESH_MIN_INTERVAL_MS=1000`、`UIWORLD_ON_DEMAND_REFRESH_FAILURE_COOLDOWN_MS=2000`、`UIWorldRefreshRejectReason/CancelReason/Outcome/Ticket`；新增 `DemandRefreshFlight`、`demandFlight/refreshRequestSequence/lastDemandStartedAt/demandCooldownUntil`；新增 `requestRefresh()`、`createDemandFlight/ticketForFlight/settleDemandFlight/cancelDemandFlight`；`scheduleRefresh()` 改为返回 boolean、timer 回调校验 handle/generation 并在异常/失效时 settle waiter；`cancelRefresh(reason)` 同时结算 demandFlight；`deactivatePage/teardownAll/hidden` 等调用传 reason；`flush()` 拆为 `flush()` wrapper（try/catch + `settleFlightAfterFlush`）与 `flushInternal()`，覆盖全部提前 return；`revision` 仅在冻结快照成功后赋值，避免失败 flush 提前递增 revision |
| `frontend/src/living-pet/world/UIWorldMoveSuggestion.ts` | 修改（原未跟踪文件） | 新增 `UIWorldMoveRefreshOutcome`、`UIWorldHostRefreshRejectReason`、`UIWorldHostRefreshTicket`、`UIWorldMoveRefreshUnavailableReason`、`UIWorldMoveRefreshDecision`；Provider options 增加 `requestSnapshotRefresh`，Provider/Port 增加 `requestRefreshIfStale`；新增 outcome/ticket 规范化校验（保留最小状态/requestId，不泄露几何元数据）；Provider 实现源开关零快照读取短路、fresh 判断、Host 代理调用与永不 reject completion；Consumer 实现 `pendingTickets` Deferred、dispose 立即结算、Provider identity+generation 校验、异常/无效结果转 unavailable/failed/cancelled |
| `frontend/src/living-pet/runtime/PetRuntimeHost.ts` | 修改（原未跟踪文件） | 引入 Host ticket/outcome 类型与 `hostGenerationSequence`；新增 per-Host `worldRefreshProxy`：`pendingProxyTickets`、`settleProxyTicket`、`mapObserverRefreshOutcome`、`requestRefresh()`（校验 host 身份/generation/disposed、创建独立 Deferred ProxyTicket、桥接 Observer 原始 completion 且剥离元数据）、`dispose()`（同步结算全部旧票据 `cancelled(host-disposed)`）；Provider 注入 `requestSnapshotRefresh`；Host cleanup 增加 `worldRefreshProxy.dispose()`；未向 PetLayer 暴露 Host/Observer 对象 |
| `frontend/src/components/pet/PetLayer.vue` | 修改（原已跟踪且前序阶段有未提交变更） | 引入 `UIWorldMoveRefreshOutcome` 类型；新增 `PendingWorldRefresh`、`pendingWorldRefresh`、`worldRefreshToken`、`invalidateWorldRefreshPending()`；`cancelWorldMove` 在 `hadWorld` 早退前无条件 invalidate；`isWorldMoveEligible` 增加 `petLayerMounted`；新增 `fallbackFloorWalk`、`beginWorldRefreshPending`（单槽 pending + token + completion 仅写 outcome + 调用现有 `syncLoop()`）、`startLocalWalkDecision`（仅 walk 分支，fresh/unavailable/refresh 分流）；`scheduleNext` 入口与 timer 回调增加 pending/挂载守卫，walk 分支改调 `startLocalWalkDecision`；`stopLoop` 首行 invalidate；`loop` 顶部 `!shouldLoop()` 调 `stopLoop()`，pending 消费分支在动作前清 pending、一次性消费、`skipIdleSchedule` 防止 cancelled/superseded 同帧调度、`idle` 分支增加 pending/skip 条件、hover→look 时 invalidate；`touch/playAction/goSleep/onUnmounted` 增加 invalidate；`stopLoop` 保持 `shouldLoop` 安全门禁不变；DEV `__petWorldMove.getState` 增加只读 pending 诊断字段（仅 DEV） |
| `frontend/tests/pet/run_pet_tests.py` | 修改 | 注册 `9.2R4:core`（expected_total=27）与 `9.2R4:ui`（expected_total=19）两个 TestCase，接入 `make test-pet`；未修改既有测试条目/期望 |
| `frontend/tests/pet/stage9_2_r4/run_stage9_2_r4_core_test.py` | 新增 | R4 核心测试 CDP runner（参考既有 stage9_2 core runner，加载 `pet2d-lab.html`，输出 `stage9_2_r4_core_result.json`） |
| `frontend/tests/pet/stage9_2_r4/stage9_2_r4_core_test.js` | 新增 | R4 核心测试 27 项：Observer/Host/Provider/Consumer 单飞、合并、冷却、频率限制、settle-once 全部出口/异常/取消、Host 立即 dispose、Host 替换、旧 timer 回调、Provider/Consumer 代际隔离、源门控等 |
| `frontend/tests/pet/stage9_2_r4/test_stage9_2_r4_ui.py` | 新增 | R4 真实 App UI 测试 19 项（无 API 模拟业务、真实本地 Vite+Chromium；仅 `/api/*` mock 与既有测试一致）：静态页面真实等待 >5s 恢复、fresh 不刷新、单次恢复、高频 resize、hidden/关闭桌面宠物/hostVisible/unmount 四类 P-LOOP 安全门禁、拖动/pointerdown S6、geometry/move 关闭、路由切换、reducedMotion、floor 漫游、健康检查 |
| `frontend/src/pet2d/docs/STAGE9_2B_R4_IMPLEMENTATION_REPORT.md` | 新增 | 本实施报告 |

未修改（明确）：`UIWorldSnapshot.ts`、`UIWorldPolicy.ts`、`UIWorldRegion.ts`、`FeatureFlags.ts`、`platform/events/types.ts`、`PetRuntime.ts`、`PetLayerAdapter*`、`Pet2D*`、AI/Behavior/Awareness 源码、`App.vue`、`package.json`/`pnpm-lock.yaml`、Makefile、后端/Go/SQLite、依赖、既有报告/架构文档。

---

## 3. Observer / Host / Consumer 三层 settle-once 实施说明

### 3.1 Observer（`UIWorldObserver.ts`）

- `requestRefresh()` 仅做受控按需入口：依次检查 `disposed` → `!isRuntimeAndFeatureActive()` → `!pageActive` → `hidden/isDocumentHidden()` → route mode disabled；已存在 `demandFlight` 或已有 `refreshTimer` pending 时合并返回同一 flight 的 `{accepted:true, coalesced:true, requestId, completion}`，不新建 timer。
- 新请求校验 `demandCooldownUntil`（失败冷却）与 `lastDemandStartedAt + 1000ms`（最小启动间隔）；通过后创建唯一 `DemandRefreshFlight` 并复用现有 `scheduleRefresh()` 的 100ms `setTimeout`，`lastDemandStartedAt = safeNow()`。
- **timer 回调早退不遗留 waiter**：`scheduleRefresh()` 回调先校验 `this.refreshTimer !== handle`（旧/被替换 timer 直接 no-op，不触碰新 flight）；若 `disposed` 或 `observationGeneration` 不匹配则调用 `cancelDemandFlight(disposed/teardown)`，不会裸 return 遗留永久 pending。
- **flush 全部出口**：`flush()` 拆成 wrapper（捕获 flight、baseRevision，try/catch 调 `flushInternal()`，之后 `settleFlightAfterFlush`）：
  - `flushInternal()` 保留原有全部逻辑与提前 return（disposed/inactive、`!pageActive||hidden`、`!doc||!win`、route mode disabled、`mode !== activeMode`、`isDocumentHidden()`、尾部 `disposed || !active`）；
  - 内部 `teardownAll/deactivatePage/cancelRefresh` 会先结算（cancelled 对应 reason）；未结算的提前 return 由 `settleFlightAfterFlush` 按 `disposed/!pageActive/hidden/无新 revision` 统一结算；
  - 正常发布快照后按新 snapshot 的 `revision/pageEpoch/capturedAt` resolve `refreshed`；异常/无新 revision 等 resolve `failed` 并设置失败冷却；
  - **revision 赋值顺序**：改为先构造并冻结新快照（`nextRevision = this.revision + 1`、`capturedAt: this.now()`），成功后再同时写入 `this.revision`/`this.snapshot`，避免 flush 异常时 revision 提前递增。
- `cancelRefresh(reason)` 取消 timer 后统一 `cancelDemandFlight(reason)`；`deactivatePage→page-change`、`teardownAll→disposed/teardown`、hidden 分支→`hidden`；所有路径 `settleDemandFlight` 使用 `flight.settled` 守卫且仅 resolve 不 reject。
- 成功 outcome 返回 Observer 内部 `revision/pageEpoch/capturedAt`；Host 层映射时剥离，PetLayer 最终只收到最小状态。

### 3.2 Host Refresh Proxy（`PetRuntimeHost.ts`）

- 每个 Host 创建独立 `worldRefreshProxy`，持有 `hostGeneration`/`hostRef`/`runtimeRef`/`proxyDisposed` 与 `pendingProxyTickets: Set`。
- `requestRefresh()`：
  - 若 `proxyDisposed`、Host generation 已变化、`hostRef` 为空、`currentHost !== hostRef` 或 runtime 已 destroyed，返回 `{accepted:false, reason:'disposed'}`；
  - 调用 Observer；若拒绝直接映射 rejected reason；若 accepted，创建**自己的 Deferred/ProxyTicket**并登记 `pendingProxyTickets`，返回 `UIWorldHostRefreshTicket`；`Promise.resolve(observerTicket.completion).then(...)` 做映射（`refreshed` 只保留 requestId，`failed` 保留原因，`cancelled` 保留原因），若票据已 settled 直接 no-op；原始 Promise rejection 也映射 failed error，不产生未处理 reject。
- `dispose()`：幂等置 `proxyDisposed=true`，同步遍历 `pendingProxyTickets` 结算 `cancelled(host-disposed)` 并清空；不等待 Observer 底层 Promise。
- Host cleanup（`disposeHostWorldMoveResources` 的 cleanup）先注销 Provider/Consent，再调用 `worldRefreshProxy.dispose()`；`destroyPetRuntimeHost`/旧 Host 替换均走同一路径。旧 Host 底层 Promise 即使晚到，只能命中已 settled ProxyTicket → no-op；新 Host 创建独立 proxy/pending 集合与 generation。

### 3.3 Consumer Wrapper（`UIWorldMoveSuggestion.ts`）

- `createUIWorldMoveConsumer()` 维护 `pendingTickets: Set`（每张含 requestId/resolve/settled）；`requestRefreshIfStale`：
  - `disposed`/无 Provider → `unavailable(no-provider)`；请求非法 → `unavailable(invalid-request)`；Provider 无方法 → `unavailable(refresh-unsupported)`；
  - Provider 抛异常/返回非法结构/无效 reason → `unavailable(provider-error)`；
  - fresh/unavailable 直接映射（disposed 映射保留）；
  - accepted refresh 时创建 Consumer 自己的 Deferred 与 ticket 并登记，桥接 provider completion：若已 settled no-op；若已 `dispose()` 或完成时 `currentMoveProvider !== capturedProvider || moveProviderGeneration !== capturedGeneration` → 分别为 `cancelled(consumer-disposed/provider-replaced)`；否则规范化输出最小 `status/requestId/reason`；
  - Provider completion reject/异常均映射 `failed(error)`；Consumer completion 永不 reject，不向上抛异常。
- `dispose()`：置 disposed，立即遍历 `pendingTickets` 结算 `cancelled(consumer-disposed)` 并清空，幂等；不等待 Provider/Observer 底层 Promise。

---

## 4. 单飞、冷却和频率限制实现说明

| 机制 | 实现位置/行为 | 验证 |
|---|---|---|
| 单飞 | Observer 仅一个 `refreshTimer`/`demandFlight`；新请求在 pending 时合并返回同一 `requestId/completion`，不新建 timer | `r4_03_concurrent_requests_single_flight` |
| 已有事件刷新合并 | `requestRefresh()` 发现 `refreshTimer !== null` 时创建 demandFlight 挂到现有事件 timer，返回 `coalesced:true`；事件 flush 成功/取消时结算该 flight | `r4_03_request_coalesces_existing_event_refresh` |
| 最小启动间隔 1000ms | `UIWORLD_ON_DEMAND_REFRESH_MIN_INTERVAL_MS=1000`，仅对新起 timer 的按需请求检查，冷却期内返回 rejected `rate-limited`；无任何额外 timer | `r4_14_singleflight_rate_limit_no_storm` |
| 失败冷却 2000ms | `UIWORLD_ON_DEMAND_REFRESH_FAILURE_COOLDOWN_MS=2000`，flush 异常/失败结算 `failed` 时记录 `demandCooldownUntil = safeNow() + 2000`；后续请求在冷却期内 rejected `cooldown`；惰性时间戳检查，无冷却 timer；`cancelled` 不设冷却 | `r4_04_failure_cooldown_effective`、`r4_s1_*` 取消用例 |
| 高频布局变化 | 按需请求不参与刷新计时器创建；事件刷新仍复用原有 100ms 合并；成功刷新后 snapshot fresh 使 Provider 返回 `fresh`；无刷新循环 | `r4_14_high_frequency_layout_events_coalesce`、`ui_r4_14_high_frequency_layout_events_no_refresh_storm` |
| 参数说明 | 严格按 R3 实现 1000/2000ms 初值，未无依据调整；未改动既有 5000/4000 常量；参数真实性能标定仍为后续事项（F-01 UNKNOWN） | — |

---

## 5. P-LOOP 实施说明

`shouldLoop()` 定义保持不变：`petLayerMounted && !document.hidden && hostVisible.value && settings.enabled`，未加入或放宽 pending 条件。

- **创建 pending 即保证 loop**：`beginWorldRefreshPending` 仅在 `shouldLoop()` 为真且无 pending 时建立单槽 `{token, requestId, outcome:null}`，注册 completion 回调（**只写 outcome**，不调用 scheduleNext/startWalk/take/validate），随后调用现有 `syncLoop()`；`syncLoop()` 真则 `startLoop()`（仅当 `rafId` 为空启动同一 rAF），假则 `stopLoop()`（`stopLoop()` 首行 invalidate pending）。
- **不提前 return**：`loop()` 顶部 `if (!shouldLoop()) { stopLoop(); return }`；等待/消费分支位于主循环前部但不 return，后续仍执行原有移动/避让/鼠标/渲染逻辑并到达底部现有 `if (shouldLoop()) rafId = requestAnimationFrame(loop)`；全程只有现有唯一 rAF，无新增 rAF。
- **等待期间不产生调度 timer**：`scheduleNext()` 入口检查 `!petLayerMounted || pendingWorldRefresh || ...`；timer 回调同样检查 `pendingWorldRefresh`；`loop()` idle 分支条件增加 `!pendingWorldRefresh && !skipIdleSchedule`；look 退出等调用 `scheduleNext()` 的路径也受入口 guard 保护。
- **消费一次**：pending 完成时先 `pendingWorldRefresh = null` 再执行；校验 `petLayerMounted && token === worldRefreshToken`；`refreshed` 仅 when `isWorldMoveEligible()` 为真尝试一次 `tryStartWorldMoveSuggestion()`（不刷新）/失败回退 floor；`failed` 若仍 eligible 回退 floor 一次；`cancelled/superseded` 只清 pending，不调用任何 Provider 方法/startWalk/scheduleNext，并设置 `skipIdleSchedule` 跳过同帧 idle 自动调度（下一帧由既有 idle 规则正常恢复）。
- **同步取消**：`invalidateWorldRefreshPending()` 递增 `worldRefreshToken` 并清 pending，调用点包括：`cancelWorldMove`（**在 `if (!hadWorld) return` 之前无条件执行**）、`stopLoop`、`onUnmounted` 首行、`touch`/`playAction`/`goSleep`、hover 进入 look、以及所有通过 `cancelWorldMove` 的生命周期/交互路径（route、visibility、settings.enabled、hostVisible/suspend、reducedMotion、geometry/move flags、menu、drag/throw、character/resize 等）；安全门禁失效（`stopLoop`/visibility/close/auth/unmount）同步清 pending 并停止 loop，不为消费 pending 重启 loop。
- **不可递归/循环**：completion 回调与 loop 续体不调用 `scheduleNext()`；成功后 snapshot fresh 阻止下一次按需刷新；当前 token 一次性消费。
- **验证**：UI 测试 `ui_s3_hidden_gate_no_loop_timer_restart`、`ui_s3_pet_close_gate_no_loop_timer_restart`、`ui_s3_host_visible_false_clears_pending_and_stops_loop`、`ui_s3_unmount_clears_pending_and_stops_loop` 覆盖四类安全门禁（同步清 pending/no 重启 loop/`rafAfterGate=0`/`timerAfterGate=0`/无目标恢复、不绕过 shouldLoop）；静态恢复测试 `ui_r4_05_single_resume_no_refresh_storm` 断言 pending 期间 `rafWhilePending >= 1`（现有 loop 至少持续运行一帧；并非直接统计多帧次数）且完成后无刷新风暴；`ui_s4_completion_no_recursive_refresh` 覆盖可观测的无递归刷新/单次恢复（未直接 hook `scheduleNext` 调用栈，见 §8/§13）。

---

## 6. 生命周期取消与 generation 隔离说明

| 生命周期/事件 | 取消/失效层 | 被 settle 的票据 | generation/token 变化与旧结果处理 |
|---|---|---|---|
| 桌宠关闭 `settings.enabled=false` | PetLayer sync watcher `cancelWorldMove` 首行 invalidate；Host `syncWorldForPetState → world.sync` teardown；`stopLoop` | Observer flight `cancelled(teardown)`；Host Proxy pending `host-disposed`；Consumer `provider-replaced`/`consumer-disposed`；PetLayer pending 清空 | Observer `gateEpoch++`；Host proxy disposed；PetLayer token++/pending=null；旧 completion token 不匹配 no-op；UI：`ui_r4_07_pet_close_gate...` PASS |
| `uiWorldGeometry=false` | PetLayer consent `cancelWorldMove` 清 pending；FeatureFlags→Host sync→Observer teardown | Observer `cancelled(teardown)`，Host/Consumer 同步；不再产生新请求 | `gateEpoch++`；Observer snapshot=null/active=false；UI：`ui_r4_08_geometry_off...` PASS |
| `uiWorldMove=false` | Provider `isSourceEnabled` 在 `getSnapshot` 前短路；PetLayer consent `cancelWorldMove` 清 pending；后续请求 unavailable(feature-disabled) | 旧 flight 若已发可能完成几何刷新，但 Consumer/PetLayer token 失效；不产生 World 建议/World 目标；Observer 可继续几何（独立） | 旧 completion no-op；几何独立保持；UI：`ui_r4_09_move_off...` PASS |
| `document.hidden` | PetLayer `onVisibilityChange` `cancelWorldMove` + `stopLoop` 同步 invalidate；Observer hidden 分支 `cancelRefresh('hidden')` | Observer `cancelled(hidden)`；Host/Consumer 同步；旧结果不回传有效 | Observer hidden=true/snapshot=null；保留 visibility 监听恢复；PetLayer token++/pending=null；`rafAfterGate=0/timerAfterGate=0`；UI：`ui_r4_06...`/`ui_s3_hidden...` PASS |
| 路由切换 / `pageEpoch` | PetLayer route watcher `cancelWorldMove` 清 pending；Observer `route:changed→deactivatePage()` 取消 timer/flight；新页 `activatePage pageEpoch++` | 旧 Observer flight `cancelled(page-change)`；旧 Host/Consumer 票据同步/按代际取消 | 新页新 pageEpoch/新 requestId；旧建议 validate 也会 `page-epoch-changed`；UI：`ui_r4_10...`、core `r4_10...` PASS |
| reducedMotion 开启 | `handleReducedMotionChange` `cancelWorldMove` 清 pending；`isWorldMoveEligible` false 不请求 | 旧 completion 被 token/pending 丢弃；不产生 world/floor 移动 | 不发起新刷新；UI：`ui_r4_12_reduced_motion_no_refresh` PASS |
| 用户拖动/抛掷 | `onPointerDown` / drag 分支 `cancelWorldMove('user-drag')` 首行 invalidate + clearNextTimer；`isWorldMoveEligible` false | 旧 completion token 失效；不调 Provider/不启动移动/不恢复 floor | 即使 `hadWorld=false` 也清 pending；UI：`ui_r4_13_drag...`、`ui_s6_cancel_world_move...` PASS |
| 右键菜单/其他交互 | `onContextMenu` 等 `cancelWorldMove` 首行 invalidate；hover→look 显式 invalidate；`touch/playAction/goSleep` invalidate | 同上 | 不产生无资格请求；既有菜单/拖动交互回归通过 |
| Host 销毁/替换 | Host cleanup `disposeHostWorldMoveResources` 注销 Provider/Consent + `worldRefreshProxy.dispose()`；`runtime.destroy → world.dispose` | Host Proxy 所有 `pendingProxyTickets` 同步 `cancelled(host-disposed)`；Observer flight `cancelled(disposed)`；Consumer 映射 `provider-replaced` | 旧 ProxyTicket settled 后旧底层 Promise no-op；新 Host 独立 generation/proxy/Observer；core：`r4_s2...`、`r4_11...` PASS |
| Consumer dispose / PetLayer 卸载 | `disposeWorldFeatureConsent` → `worldMovePort.dispose()`；`onUnmounted` 首行 `petLayerMounted=false`+invalidate+cancel | Consumer `pendingTickets` 立即 `cancelled(consumer-disposed)`；Observer 经 Host adapter teardown 取消 | token/pending 已清；R1 挂起异步卸载保护保留；UI：`ui_s3_unmount...` PASS |
| Observer teardown (`pause/dispose/teardownAll/deactivatePage`) | `cancelRefresh(reason)` 取消 timer + settle flight；`gateEpoch`/`observationGeneration` 失效旧回调 | 当前 flight 恰好 settle 一次；所有 waiters resolve | 旧 timer 回调即使晚到只能命中已 settled 或 flight 不匹配 → no-op；core `r4_s1_*`/`r4_s5_old_timer...` PASS |

---

## 7. 原测试矩阵 #1–#15 逐项结果（本轮实际执行）

> 说明：所有下列结果均来自本轮 `make test-pet`（日志 `/tmp/r4_full_test_final.log`）及本轮 R4 专项测试；测试中 #1/#5/#14/S3/S4 等 UI 项使用运行中真实 App 页面与真实 Chromium；#1 静态恢复使用真实等待 >5s（非加速时钟）；其余门禁用例使用真实 UI 事件/运行时切换与必要的可控时钟/visibility 模拟，未把模拟替代真实浏览器验证混写。

| # | 场景 | 对应本轮测试（实际检查项） | 结果 |
|---|---|---|---|
| 1 | 静态页面快照超过 5 秒后，下次需要 World 建议时能恢复 | core `r4_01_observer_request_refresh_success_stale`、`r4_01_provider_refresh_outcome_strips_geometry_metadata`；UI `ui_r4_01_static_stale_refresh_recovers_world`（真实等待，snapshot age≥5000ms，outcome refreshed，revision/capturedAt 更新，outcome 后 worldStarts≥1，refreshCalls 1–3 且 550ms 无增长，pendingSeen） | **PASS** |
| 2 | 快照有效时不触发刷新 | core `r4_02_provider_fresh_no_refresh_stale_requests`（新鲜/边界 fresh 不调用刷新代理；超 5000ms 触发一次代理请求，fake 代理返回 inactive→unavailable）；UI `ui_r4_02_fresh_snapshot_no_refresh`（fresh 期 world 目标启动而 probe.refreshCalls/outcomes 为空） | **PASS** |
| 3 | 多个并发请求只触发一次刷新 | core `r4_03_concurrent_requests_single_flight`（3 请求同一 requestId/Completion，仅 1 timer/1 flush/1 revision）、`r4_03_request_coalesces_existing_event_refresh`（加入已有 resize 事件 timer 不新增 timer） | **PASS** |
| 4 | 刷新失败后冷却生效 | core `r4_04_failure_cooldown_effective`（注入 flush 异常→failed(error)，cooldown 内 rejected cooldown，推进 2000ms 后可重试成功，冷却期无额外 timer） | **PASS** |
| 5 | 刷新成功后只恢复一次调度 | UI `ui_r4_05_single_resume_no_refresh_storm`（`rafWhilePending>=1`、outcome 后 pending=false、refreshCalls 不再增长、worldStarts 近 outcome ≤1、snapAge<5000） | **PASS** |
| 6 | 页面隐藏期间不刷新 | core `r4_s1_observer_visibility_hidden_cancels_pending`、`r4_s1_flush_hidden_early_return_settles_hidden`；UI `ui_r4_06_hidden_gate_clears_pending_and_no_refresh_resume`、`ui_s3_hidden_gate_no_loop_timer_restart`（snapshot null/world inactive/无新 refresh/旧结果不恢复目标/rafAfterGate=0/timerAfterGate=0） | **PASS** |
| 7 | 桌宠关闭后不刷新 | core `r4_t07_pet_disabled_teardown_rejects_refresh`；UI `ui_r4_07_pet_close_gate_clears_pending_no_refresh`、`ui_s3_pet_close_gate_no_loop_timer_restart`（真实右键→关闭宠物；pending 清空、Observer teardown、无新 timer/rAF、旧结果不唤醒） | **PASS** |
| 8 | geometry 关闭后不刷新 | core `r4_s1_observer_geometry_off_cancels_teardown`；UI `ui_r4_08_geometry_off_clears_pending_and_observer`（flags geometry=false、move 保持 true、Observer active=false/snapshot=null/subscriptions=0、无新刷新/目标） | **PASS** |
| 9 | move 关闭后不产生 World 建议 | core `r4_09_provider_source_disabled_no_snapshot_read`（源关闭零 getSnapshot 读取）；UI `ui_r4_09_move_off_no_world_suggestion`（真实 consent 关闭 move；pending 清空、geometry 保持、无 worldStarts、无新按需刷新） | **PASS** |
| 10 | 路由切换后旧请求不能复活旧目标 | core `r4_10_route_change_cancels_old_request_and_new_epoch`；UI `ui_r4_10_route_switch_old_request_no_revive`（真实 router.push('/file')；旧票据 cancelled(page-change)、pending=false、新 snapshot pageEpoch 增长、无旧目标/新 worldStarts） | **PASS** |
| 11 | Host 替换后旧请求不能唤醒新实例 | core `r4_s2_host_dispose_immediately_settles_pending_proxy_tickets`、`r4_11_host_replace_old_request_cannot_wake_new_instance`（Host A pending→destroy→Host B；旧票据 cancelled/provider-replaced、then 次数=1、B revision 不受旧完成影响、B 状态 running/snapshot 正常） | **PASS** |
| 12 | reducedMotion 开启后不刷新 | UI `ui_r4_12_reduced_motion_no_refresh`（真实 `__setReducedMotion(true)`；stale 推进 2.4s 后 refreshCalls/outcomes/pendingSeen/worldStarts 为空、targetOwner none） | **PASS** |
| 13 | 拖动期间不刷新 | UI `ui_r4_13_drag_clears_pending_no_refresh`（真实 pointerdown 抢占；pending 清空、无 new refreshCalls、无 worldStarts、targetOwner none） | **PASS** |
| 14 | 高频布局变化不会形成刷新风暴 | core `r4_14_singleflight_rate_limit_no_storm`（20 并发合并+rate-limit 边界+每次仅 1 timer）、`r4_14_high_frequency_layout_events_coalesce`（30 次 resize 仅 1 个 100ms timer）；UI `ui_r4_14_high_frequency_layout_events_no_refresh_storm`（50 次 resize 后按需 refreshCalls 0、pending false、revision 增量≤3） | **PASS** |
| 15 | 原有 floor 漫游不受影响 | UI `ui_r4_15_floor_roaming_unaffected`（双开关关闭、真实 floor 目标启动并实际 DOM 位置移动、refreshCalls=0）；全量既有回归含 floor/动作/拖拽/睡眠/路由等全部通过 | **PASS** |

---

## 8. S1–S6 逐项结果（本轮实际执行）

| 用例 | 对应本轮检查项 | 结果 |
|---|---|---|
| **S1 `settle-matrix`** | core：`r4_01_observer_request_refresh_success_stale`（refreshed）、`r4_04_failure_cooldown_effective`（failed/异常）、`r4_s1_observer_visibility_hidden_cancels_pending`、`r4_s1_flush_hidden_early_return_settles_hidden`、`r4_s1_observer_pause_cancels_teardown_once_and_stale_callback_noop`、`r4_s1_observer_dispose_cancels_disposed_once`、`r4_s1_observer_geometry_off_cancels_teardown`、`r4_10_route_change_cancels_old_request_and_new_epoch`、`r4_s1_flush_mode_change_settles_old_page_change`、`r4_s1_flush_no_win_early_return_settles_once`、`r4_s1_flush_no_doc_early_return_settles_once`、`r4_s1_flush_route_disabled_early_return_settles`（S1 复核补充）、`r4_s1_request_reject_gates_no_promise`、`r4_s1_consumer_dispose_settles_immediately_once`、`r4_s1_provider_error_and_missing_method_map_unavailable`、`r4_s5_old_timer_callback_after_dispose_noop`；每项统计 `.then` 次数、pending/timer 状态 | **PASS（已执行路径）；UNKNOWN（`flushInternal` 内部防御性早退分支 `disposed`/`!active`/字段 `hidden`/尾部早退未逐一直接注入，由 wrapper 结构与取消路径覆盖）** |
| **S2 `host-immediate-dispose`** | core `r4_s2_host_dispose_immediately_settles_pending_proxy_tickets`：Host A stale 请求 accepted（coalesced false/true）后立即 `destroyPetRuntimeHost`；旧 tickets 同步 settle cancelled（host-disposed/provider-replaced）、then=1、耗时 <100ms、Host 状态 destroyed/snapshot=null | **PASS（已执行检查）；UNKNOWN（未注入永不 resolve 的底层 Observer Promise 做纯隔离证明；ProxyTicket Deferred/同步 dispose 契约由源码核对确认）** |
| **S3 `loop-no-deadlock`** | UI：`ui_r4_01_static...` + `ui_r4_05...`（真实静态 pending 等待期间 `rafWhilePending >= 1`（至少一帧）、单次消费、无重复刷新/无刷新风暴；无额外 rAF/timer 由门禁计数与源码核对支持）；四类安全门禁：`ui_r4_06...`+`ui_s3_hidden...`、`ui_r4_07...`+`ui_s3_pet_close...`、`ui_s3_host_visible_false...`、`ui_s3_unmount...`（各验证同步清 pending、loop 停止/无新 timer/rAF、无目标恢复、不绕过 shouldLoop；hostVisible 场景仅清除 PetLayer pending，在途 Observer 几何刷新可完成但不被消费） | **PASS** |
| **S4 `no-recursive-schedule`** | UI `ui_s4_completion_no_recursive_refresh`（静态恢复后无额外 refreshCalls、snapshot fresh、单次恢复/无刷新风暴）+ UI `ui_r4_05...`（pending 消费一次/无 pending 残留）；核心 contract 确保 Provider/Consumer 不创建 timer | **PASS（已执行检查）；UNKNOWN（R3 §15.4 要求的 `scheduleNext/startWalk/takeSuggestion/validateSuggestion/requestRefreshIfStale` 直接调用计数/调用栈 hook 未实现，当前仅通过可观测刷新/目标结果与源码核对覆盖）** |
| **S5 `old-request-late-arrival`** | 四层覆盖：Observer `r4_s5_old_timer_callback_after_dispose_noop`、`r4_10_route_change_cancels_old_request_and_new_epoch`；Host `r4_s2_host_dispose_immediately_settles_pending_proxy_tickets`、`r4_11_host_replace_old_request_cannot_wake_new_instance`；Consumer `r4_s5_consumer_provider_replaced_old_completion_cancelled`、`r4_s1_consumer_dispose_settles_immediately_once`；PetLayer UI `ui_r4_10...`（路由切换）、`ui_r4_13...`（拖动）、`ui_r4_07...`/`ui_r4_06...`（关闭/隐藏 gate）、`ui_s3_unmount...`（卸载） | **PASS（已执行检查）；UNKNOWN（未直接覆盖“关闭后重新开启/隐藏后恢复”后旧 completion 晚到的新实例场景；现有检查覆盖旧 ticket 取消、无目标恢复及四层取消/代际路径）** |
| **S6 `invalidations-before-return`** | UI `ui_s6_cancel_world_move_invalidates_pending_before_early_return`：pending 存在且 `targetOwner='none'`/`hasActiveWorldMove=false`（`hadWorld=false`）时 pointerdown 触发 `cancelWorldMove('user-drag')`，断言 before pending=true→after pending=false、targetOwner none；同类路径（hidden/close/hostVisible/auth/geometry/move/unmount）均在门禁用例中验证 | **PASS** |

---

## 9. `make test-pet` 完整结果和断言数量

执行命令：`cd /data/workspace/tmp/workbench && make test-pet`（退出码 **0**；日志 `/tmp/r4_full_test_final.log`）：

```
Tests: 14 | expected assertions: 575
[PASS] 7.1:core   Stage 7.1 Runtime core — 50/50 assertions
[PASS] 7.1:ui     Stage 7.1 Runtime UI — 14/14 assertions
[PASS] 7.2:core   Stage 7.2 core — 83/83 assertions
[PASS] 7.2:ui     Stage 7.2 UI — 29/29 assertions
[PASS] 7.3:core   Stage 7.3 core — 91/91 assertions
[PASS] 7.3:ui     Stage 7.3 UI — 20/20 assertions
[PASS] 8.2:core   Stage 8.2 core — 58/58 assertions
[PASS] 8.2:ui     Stage 8.2 UI — 18/18 assertions
[PASS] 8.2R1:core Stage 8.2-R1 core — 84/84 assertions
[PASS] 8.2R1:ui   Stage 8.2-R1 UI — 23/23 assertions
[PASS] 9.2:core   Stage 9.2B T2 core — 35/35 assertions
[PASS] 9.2:ui     Stage 9.2B T2 UI — 24/24 assertions
[PASS] 9.2R4:core Stage 9.2B-R4 B-lite core — 27/27 assertions
[PASS] 9.2R4:ui   Stage 9.2B-R4 B-lite UI — 19/19 assertions
Summary: PASS=14 FAIL=0 UNKNOWN=0 NOT_RUN=0 | assertions=575/575
```

- 既有 12 个测试套件全部保留且通过，断言总数由 529 增至 **575**（R4 新增 27+19=46 项），未删除/跳过/弱化任何既有断言。
- R4 专项单跑亦通过：`9.2R4:core` 27/27，`9.2R4:ui` 19/19（`/tmp/r4_both_run.log`、`/tmp/r4_ui_run5.log`）。

### 9.1 统计口径与 core 26→27 差异说明

- R4 core 初版实现为 **26** 项，`/tmp/r4_core_run2.log` 记录 `9.2R4:core Stage 9.2B-R4 B-lite core — 26/26 assertions`（当时 runner expected_total=26）。
- 在 S1 flush 出口复核中补充了独立检查 `r4_s1_flush_route_disabled_early_return_settles`：覆盖 `flushInternal()` 的 route mode disabled 提前 return 分支（`cancelled(page-change)`、snapshot=null、仅保留 route 订阅、无残留 timer），随后将 `run_pet_tests.py` 的 `9.2R4:core` expected_total 由 26 更新为 **27**；最终 `/tmp/r4_both_run.log` 为 `27/27`，全量 `/tmp/r4_full_test_final.log` 为 `27/27`、575/575。
- 统计口径：`stage9_2_r4_core_test.js` 源文件含 28 处 `check(` 文本，其中 `stage9_2_r4_core_test_script_exception` 仅在脚本异常时追加；正常成功执行断言为 **27** 项；UI 为 **19** 项；既有 12 套件 529 项；合计 `529 + 27 + 19 = 575` 项 / 14 套件。本轮未执行测试（仅核对既有日志）；26/26 是实施过程记录，最终结论以 27/27 与全量 575/575 为准。

---

## 10. TypeScript、UI Token、构建结果

| 命令 | 退出码 | 结果/日志 |
|---|---|---|
| `cd frontend && node_modules/.bin/vue-tsc --noEmit` | **0** | 无类型错误（日志 `/tmp/r4_tsc_final.log`） |
| `cd frontend && node scripts/check-ui-tokens.mjs` | **0** | `UI 设计系统门禁通过：无硬编码颜色、无业务侧 Element Plus 直引、无 legacy 控件类`（`/tmp/r4_tokens_final.log`） |
| `cd frontend && pnpm build` | **0** | 构建成功 `✓ built in 14.31s`；仅有既有 chunk >500kB 提示（`element-plus` 等），无新增错误（`/tmp/r4_build_final.log`） |

> R4 最终验证后另有一次按用户要求进行的桌宠尺寸 1/4 调整（非 R4 实施内容）：`PetLayer.vue`/`CHANGELOG.md` 变更后，`/tmp/pet_quarter_test.log` 为 14/14、575/575，`/tmp/pet_quarter_tsc.log` 退出码 0，`/tmp/pet_quarter_build.log` 构建退出码 0；`check-ui-tokens.mjs` 未在该尺寸变更后重跑（其 R4 最终验证日志 `/tmp/r4_tokens_final.log` 为退出码 0），因此当前含尺寸变更工作树的 UI Token 重跑状态为 UNKNOWN（见 §14）。

---

## 11. 静态页面快照过期恢复专项验证结果

本轮 UI 测试 `ui_r4_01_static_stale_refresh_recovers_world` + `ui_r4_05_single_resume_no_refresh_storm` 在真实 App 页面（真实 Chromium、当前 Vite 源码、真实本地资产、未使用 Date.now 加速、无任何 scroll/resize/route 事件；仅 `/api/*` mock 与既有测试一致，`Math.random=0.5` 仅用于确定性本地 walk 规则）验证：

1. 初始新快照期：PetLayer 本地 walk 决策启动 World 目标，`probe.refreshCalls === []`、`probe.outcomes === []`（快照有效不刷新）。
2. 静态页面无任何布局事件，真实等待快照自然超过 5000ms：`first_outcome.at - initial.capturedAt >= 5000` **PASS**；下一次 walk 决策触发恰好按需刷新（`refreshCalls.length 1..3`），Observer 返回 `status=refreshed`。
3. 刷新后：`snapshot.capturedAt` 增大、`snapshot.revision` 增长、age <5000ms；`probe.pendingSeen === true`，`probe.rafWhilePending >= 1`（pending 期间现有唯一 loop 至少继续运行一帧，测试未直接断言“多帧次数”）；outcome 之后出现 `worldStarts`（World 移动恢复），当前目标重新建立。
4. 刷新后 550–750ms 内：`refreshCalls.length` 不再变化、`hasPendingRefresh === false`、近 outcome 的 worldStarts ≤1（仅恢复一次调度）；`ui_r4_14` 再以 50 次高频 resize 验证按需刷新风暴为 0；无 unhandled/console error/exceptions。

结论：**静态页面快照自然过期后，无需任何页面事件即可在下一次真实 World 移动决策按需刷新并恢复，且无刷新风暴/重复目标；专项验证 PASS**（自动化无头 Chromium；人工桌面浏览器目视验收仍未执行，见 §13）。

---

## 12. 性能、隐私和兼容性边界

- **性能**：只复用 Observer 已有 100ms 单 timer；新增请求路径纯内存 O(1)，仅当本地 walk 分支且双开关/eligibility 满足且 snapshot 缺失/过期时触发；已有事件 pending 时合并，不新建第二 timer/rAF/Observer/周期任务；冷却/频率限制使用时间戳惰性比较，无冷却 timer；pending 期间现有唯一 loop 持续运行（无额外 rAF）。未新增性能 microbenchmark/长时基准，真实延迟/性能数值仍待标定。
- **隐私/安全**：`UIWorldSnapshot` 8 字段未变，未增加 DOM 标记/白名单/文本/aria/表单/业务读取；Provider/Consumer 不读 DOM；Host Proxy/Consumer outcome 只传 `status/requestId/reason`（Observer 内部 revision/capturedAt 元数据在 Host 映射时剥离，不进入 PetLayer）；不写入 EventBus/日志/存储/网络/AI/Behavior/Pet2D；`uiWorldGeometry`/`uiWorldMove` 独立默认 false、v1 存储不变；未增加 document/window scroll 监听（O-2 不处理）；未引入依赖/3D/后端/CI。
- **兼容性**：既有 `takeSuggestion/validateSuggestion/Consent` 签名与失败原因不变；Provider 新方法为可选，旧自定义 Provider 缺省时 Consumer 返回 `unavailable(refresh-unsupported)`（既有 9.2/custom provider 回归测试通过）；`UIWorldObserver` 现有 public 方法/诊断字段/构造 options 未破坏；PetLayer 仍只 import `UIWorldMoveSuggestion`，不依赖 Host/Observer/FeatureFlags；全局既有 12 测试套件 529 断言全部通过。PetLayer 额外 DEV 诊断字段仅位于既有 `import.meta.env.DEV` 分支；本轮仅验证 `pnpm build` 成功，**未重新做 dist DEV hook 字符串审计**，生产构建隔离状态为既有结论/未在本轮复核（UNKNOWN）。
- **floor 语义**：本地 walk 逻辑/概率、sit/groom/stretch 时长、sleep、`safeTarget`/bounds/obstacles/物理/到达/持久化未改；仅在 stale 且 accepted refresh 时该已选 walk 决策等待单次 100ms flight（fresh/rejected/cooldown/cancelled 路径立即 floor/丢弃）；`ui_r4_15` 与全量回归通过。

---

## 13. 未解决问题及 UNKNOWN

- **O-2 未处理**：未增加 document/window scroll 监听、未扩大 `.main` 限域监听、未扫描嵌套滚动容器；C1 页面滚动真实场景仍 UNKNOWN。
- **F-01**：5000ms/4000ms 最大快照年龄/TTL 未调整、未做真实浏览器性能标定，仍 **UNKNOWN**；本阶段新增的 1000ms 最小启动间隔/2000ms 失败冷却亦按 R3 初值实现，尚未做真实长时/高频性能标定（自动化测试仅验证逻辑与行为边界）。
- **F-03**：Host 独立替换边界：本阶段增加了 Host Refresh Proxy 的旧票据立即结算/generation 隔离并通过 `r4_11`/`r4_s2`，但 F-03 更广义的 Host 独立替换且 PetLayer 保持挂载时 Consent/UI 迁移边界仍 **UNKNOWN**，不在本阶段范围，不宣称关闭 F-03。
- **F-04**：DEV `lastWorldMoveEvent` 被 cancel 覆盖的调试信息问题未处理（仅 DEV 诊断，不影响生产语义）。
- **F-05**：未进行人工桌面浏览器目视验收/pinch zoom/CSS transform/逐帧视觉闪烁验证，仍 **UNKNOWN**；本阶段自动化 UI 测试为无头 Chromium + 自动化事件/时钟辅助（`document.hidden`、路由跳转、auth 清除、window close 真实 DOM 事件等），不等同于人工桌面验收或真实后端端到端。
- 真实 Go/SQLite 后端端到端、CI workflow 接入、独立长时性能基准/内存长跑仍 UNKNOWN/未做；生产构建资源隔离（DEV hooks 剥离）未在本轮重新做 dist 字符串审计（仅验证 `pnpm build` 成功），状态为既有结论/UNKNOWN；未额外做人工生产浏览器验收。
- `UIWorldObserver` 的 `flushInternal()` 极端防御分支（如 flush 执行过程中同步变为 disposed）通过 wrapper/settle 结构保证，测试通过公开生命周期入口（pause/dispose/geometry/route/hidden/no-doc/no-win/mode-change/异常）覆盖主要路径；未对不可通过公共 API 同步触发的内部竞态做额外私有注入快照测试（已在 core S1 中对 `docOverride` 做一处白盒分支覆盖，见测试代码）。
- **R3 §15.4 专项测试严格覆盖缺口（UNKNOWN，不是已执行测试 FAIL）**：S1 的部分 `flushInternal()` 内部防御性早退分支未直接注入；S2 未注入永不 resolve 的底层 Observer Promise 做纯隔离证明（Host ProxyTicket Deferred/同步 dispose 契约由源码核对）；S4 未直接 hook `scheduleNext/startWalk/takeSuggestion/validateSuggestion/requestRefreshIfStale` 调用计数/调用栈，仅验证可观测无递归刷新/单次恢复；S5 未直接覆盖“关闭后重新开启/隐藏后恢复”后旧 completion 晚到的新实例场景（四层旧请求取消/代际路径已覆盖）。所有已执行的 27+19 项检查均通过，无 FAIL；上述严格断言缺口按 UNKNOWN/未完全覆盖记录，未以未执行测试冒充 PASS。
- **本次一致性审查**：仅修订本实施报告（26→27 口径、覆盖边界与 UNKNOWN、命名/措辞、当前工作区），未修改源码/测试/配置/依赖或运行测试/构建。

---

## 14. Git 分支、HEAD、工作区状态

- 项目路径：`/data/workspace/tmp/workbench`
- 分支：`main`
- HEAD：`43011a0`
- 工作区 `git status --short` 仍为 **42 项既有前序阶段遗留修改/未跟踪条目**（R4 前即为 42 项，未新增额外 unrelated 修改）；R4 涉及的允许文件位于既有未跟踪 `frontend/src/living-pet/`、`frontend/tests/`、`frontend/src/pet2d/` 目录或既有已修改的 `frontend/src/components/pet/PetLayer.vue` 中；R4 实施期间未修改任何范围外文件、架构文档、R3 报告或既有阶段报告。
- 本阶段修改/新增文件（完整见 §2）：4 个允许源码文件 + `run_pet_tests.py` + `stage9_2_r4/` 3 个测试/runner 文件 + 本报告；`frontend/dist` 为构建生成且被 `.gitignore` 忽略（`*/dist/`），不属于 Git 变更；无 `__pycache__` 残留。

### 14.1 R4 完成后工作区补充与本次审查修订

- R4 完成后用户另行要求将桌宠尺寸缩小到原来的 1/4：`frontend/src/components/pet/PetLayer.vue` 调整为 `PET_W=44`、`PET_H=45.5`、`.pet 44px×45.5px`、`.pet-canvas`/`:size=44`、阴影/投影同步缩小，并在 `CHANGELOG.md` 增加了变更条目。该变更**不属于 R4 实施内容**、不改变 R4 契约；上述两文件均处于原有跟踪修改状态，`git status --short` 仍为 42 项，无新增工作区条目。
- 该尺寸调整后已有运行记录：`make test-pet` 14/14、575/575（`/tmp/pet_quarter_test.log`）、`vue-tsc --noEmit` 退出码 0（`/tmp/pet_quarter_tsc.log`）、`pnpm build` 退出码 0（`/tmp/pet_quarter_build.log`）；`node scripts/check-ui-tokens.mjs` 未在尺寸调整后重跑（最新为 R4 最终验证 `/tmp/r4_tokens_final.log`，退出码 0），当前含尺寸调整工作树的 UI Token 重跑状态为 **UNKNOWN**。
- 本次 R4 报告一致性审查仅编辑本报告，未修改任何源码、测试、配置、依赖或其他文档；未运行测试或构建，未提交、未推送、未部署。

---

## 15. 声明

**本阶段已完成实施、测试、构建和报告，并经本次一致性审查仅修订本报告；未提交 Git、未推送、未部署，未进入 R4 修复/真实浏览器人工验收或下一阶段；R4 完成后的桌宠尺寸调整不属于 R4，当前状态见 §14.1；等待人工验收与下一步授权。**
