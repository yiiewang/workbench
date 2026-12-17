# 阶段 9.2B 最终独立代码审计报告

> 审计日期：2026-12-17  
> 仓库根目录：`/data/workspace/tmp/workbench`  
> 审计性质：**只读代码审计**。本次仅新增本报告文件；未修改业务代码、测试代码、配置、依赖或其他文档；未提交、推送或部署。  
> 审计依据：`frontend/src/pet2d/docs/STAGE9_1_DESIGN_REPORT.md`、`frontend/src/pet2d/docs/STAGE9_2_IMPLEMENTATION_ADMISSION_CHECKLIST.md`、`frontend/src/pet2d/docs/STAGE9_2_IMPLEMENTATION_REPORT.md`。  
> 证据边界：为避免只读审计写入仓库/构建缓存，本审计初版**未重新执行** `make test-pet`、`vue-tsc`、`pnpm build` 或测试脚本；运行时测试结果证据来自源码审查与已保存执行日志 `/tmp/stage9_2b_final_run.log`（2026-12-17 13:34，12/12 PASS、529/529 assertions），并对已有 `frontend/dist`（构建时间 13:51，晚于源码修改 13:29）做只读检查。独立重跑验证在本报告中标记为 **NOT RUN / UNKNOWN**，不等同于本次审计重新实测。  
> **2026-12-17 阶段 9.2B-R1 更新**：F-02 已按独立授权完成修复并完成回归测试/全量验证，详见 **§9 阶段 9.2B-R1 修复复审更新**；F-01、F-03、F-05、F-04 仍保持原状态未解决，不得宣称已解决。

---

## 0. 审计结论摘要

**总体结论：CONDITIONAL PASS（有条件通过；F-02 已于 9.2B-R1 修复关闭；不建议在 F-01/F-03/F-05 等未处理项前宣称无条件验收通过）。**

- 目标控制权、floor/world 互斥、取消路径、Provider/Consumer/Consent 契约、主校验算法、测试真实性、DEV 诊断隔离、隐私/生产资源边界的主体实现符合 9.1 方案 B 与 9.2B 准入要求，相关代码项为 **PASS**。
- 初版发现 **1 项 P2 生命周期竞态问题（FAIL）**：`PetLayer.vue` 的 `onMounted` 异步初始化以及 `settings.enabled`/`hostVisible` 异步 watcher 在 `await` 之后没有卸载保护；PetLayer 卸载时若这些异步操作仍在等待，组件卸载后仍可能重新创建 `nextTimer`/重启 rAF（组件内 floor/loop 残留）。该模式是既有代码延续，不是 9.2B 新引入的 world Provider 调用（Consumer 已 dispose，不会调用 Provider/重启 world 移动），但违反“卸载后无定时器/RAF/旧回调残留”的验收目标。**阶段 9.2B-R1 已修复并验证通过（见 §9）；以下 §1–§8 保留初版审计历史证据，F-02 最终状态以 §9 为准。**
- **1 项必须保留为 UNKNOWN 的安全/性能依据**：`UIWORLD_MAX_SNAPSHOT_AGE_MS=5000`、`UIWORLD_SUGGESTION_TTL_MS=4000` 相对 9.1 初始 3000/2000 被调整，但没有真实浏览器测量/标定数据证明其安全性和性能合理；确定性测试仅验证合成时间戳逻辑，不能替代实测依据。**不得仅凭测试通过认定 5000/4000 合理。**
- **低风险/边界项**：Host 在 PetLayer 仍挂载时被独立销毁/替换时，Consent 订阅与 UI refs 未迁移且旧 FeatureFlags listener 会保留至 PetLayer 卸载（Provider 注销确保不会重启 world 移动，正常 App 卸载顺序安全）；`lastWorldMoveEvent` 的 `invalid` 会被 `cancel` 覆盖（仅 DEV 诊断，无功能影响）；UI 测试未断言真实 DOM transform 位移/到达，且 `pageEpoch` 仅通过 Provider 单测 + 路由场景覆盖；测试侧对 `run_pet_tests.py` 与 6 个 legacy 测试的键集合同步属于任务白名单外的必要测试改动，已披露且断言仅为增量。

| 审计域 | 结论 | 关键原因 |
|---|---|---|
| 一、目标控制权 | **PASS** | 所有 `pos.target` 写/清、`startWalk`、`scheduleNext`、`targetOwner` 路径集中；floor/world 单目标不变量成立；同步拖动/关闭/异常路径清理正确 |
| 二、生命周期并发 | **PASS（F-02 已在 9.2B-R1 修复；F-03 仍 UNKNOWN 低风险）** | Provider/Consumer/Host 生命周期与取消钩子正确；初版发现既有异步回调卸载后竞争（F-02）已修复关闭（§9）；Host 独立替换低风险边界（F-03）保留 |
| 三、快照与目标校验 | **PASS（算法/边界）；UNKNOWN（5000/4000 安全与性能实测）** | 校验逻辑覆盖全部要求；标定参数缺少实测依据（F-01）；pinch/CSS transform 仍 UNKNOWN |
| 四、测试真实性 | **PASS（源码/已有日志）；本次独立重跑 NOT RUN** | 35 项核心真实模块/Host，24 项 UI 真实 App；无位置控制绕过；旧断言同步仅增量；DEV 诊断生产剥离 |
| 五、隐私与生产环境 | **PASS（静态/边界）；UNKNOWN（量化性能、异步卸载泄漏）** | 无新增采集/几何外传/第二调度器/Observer/轮询；生产 dist 无 DEV hook；卸载异步竞争见 F-02 |

---

## 1. 目标控制权审计

### 1.1 源码事实与路径清单

源码文件：`frontend/src/components/pet/PetLayer.vue`（2164 行）。

| 检查点 | 源码位置与事实 | 结论 |
|---|---|---|
| `pos.target` 写入 | 仅 3 处业务写入：`executePetIntent` 的 floor 目标（341-343）；`startWalk`（939-951，943 行清 active 视 owner、944 行设 owner、945 行写 target）；`clampPosition` 的 470-472 行仅当 `targetOwner !== 'world'` 时修改 floor 目标坐标。全仓库 `grep` 确认 `PetLayer.vue` 之外无其他模块写 `pos.target`/调用 `startWalk`。 | **PASS** |
| `pos.target` 清理 | 集中到 `clearPosTarget()`（588-592）和 `cancelWorldMove()`（594-606）；所有既有清理点（reset/restore/`nudgeOutOfObstacles`/`resetInteractionState`/`arrived`/`goSleep`/`touch`/`playAction`/`happyJump`/`onPointerDown`/character/roam 等）均已替换为 helper。`cancelWorldMove` 仅在 `activeWorldMove !== null || targetOwner === 'world'` 时清理，不会误清 floor 目标。 | **PASS** |
| `startWalk` 调用 | 仅 2 个调用点：world 启动 `tryStartWorldMoveSuggestion`（714，传 `owner='world'`）；floor 回退 `scheduleNext` 本地 walk 分支（928，默认 `owner='floor'`）。`startWalk` 入口做 `enabled/roam/!reduceMotion` 门卫（940）。 | **PASS** |
| `scheduleNext` 调用 | 全部调用 `clearNextTimer()` 后单槽设置 `nextTimer`（870-936）；回调只允许 `state==='idle'` 进入行为决策（877），唯一 world 尝试在本地 walk 分支 923-926；world 成功则早返回，不落入 `safeTarget()`/floor `startWalk()`。其余调用点（580/887/899/1035/1048/1432/1442/1460/1495/1504/1577/1626/1667/1697/1740）均为既有自然调度/回退路径，无第二 timer。 | **PASS** |
| `targetOwner` 更新 | 仅 `PetLayer.vue:236` 初始 none、`342` floor、`591` clear none、`599` cancel none、`944` startWalk 写 owner；其余为读取（669/729/1436）。`targetOwner !== 'none'` 与 `pos.target !== null`、`targetOwner === 'world'` 与 `activeWorldMove !== null` 在所有路径保持一致。 | **PASS** |
| floor/world 目标竞争 | world 启动要求 `state==='idle' && !pos.target && targetOwner==='none'`（658-672）；`executePetIntent` 经 `canExecutePetIntent` 要求 `state==='idle' && !pos.target`（317-324）；world 移动期间 `loop` 只有 `pos.target` 分支执行移动（1435-1458），不会走本地随机 walk；Provider/Consumer/Host 无位置写入接口。core `registry_*`/UI 双开关矩阵与 `ui_dual_switch_both_on_real_world_move_inside_contentarea`（`test_stage9_2_ui.py:358`）提供运行证据。 | **PASS** |
| 用户拖动/抛掷抢占 | `onPointerDown`（1075-1101）在 1079 行先 `cancelWorldMove('user-drag')`，1089 行 `clearPosTarget()`，然后进入拖动；`onPointerUp`（1136-1172）仅设置 thrown/idle，不恢复旧目标；loop 的 thrown 分支（1402-1434）与拖动分支（1400）不消费 world 目标。UI `ui_user_drag_immediately_preempts_world_target`（`test_stage9_2_ui.py:425`）验证 pointerdown 后立即 `targetOwner==='none'`/`hasActiveWorldMove===false`/`lastEvent.reason==='user-drag'`。 | **PASS** |
| 关闭桌宠 | `closePet()`（1227-1236）先 `cancelWorldMove('pet-disabled')`；同步 `watch(settings.enabled)`（1610-1613）再次取消并通知 Adapter；异步 watcher（1629-1638）清 timer/menu/speech/loop；`resetInteractionState`（827-843）清目标；Observer 由 Host R1 同步 teardown。UI 两处关闭测试（`test_stage9_2_ui.py:305`、`:525`）验证目标清空、Observer 资源 0、快照 null、flags 不变。 | **PASS** |
| 异常/Provider 失效 | Consumer 捕获 Provider 异常返回 `provider-error`/`null`（`UIWorldMoveSuggestion.ts:445-471`），loop 在 `validateActiveWorldMove` 返回原因时先 `cancelWorldMove` 清目标再允许既有 `scheduleNext` 回退（1435-1443）；tryStart 异常/失败不调用 `startWalk`（680-725）。 | **PASS** |
| 卸载清理目标 | `onUnmounted`（1748-1782）依次 `cancelWorldMove('unmounted')`、`clearPosTarget()`、`disposeWorldFeatureConsent()`（取消 Consent 订阅并 dispose 两个 Consumer）、移除 reducedMotion 监听、清理 timer/loop/事件监听、删除 DEV hook。旧目标/Provider 不会被旧回调重启 world 移动（Consumer 已 dispose）。**初版发现既有异步回调 post-unmount 竞争（F-02）；9.2B-R1 已修复并验证（§9）。** | **PASS（目标清理）/ F-02 已修复（初版 FAIL → §9 FIXED）** |

---

## 2. 生命周期并发审计

| 生命周期项 | 源码证据 | 结论 |
|---|---|---|
| Provider 注册/替换/注销 | `UIWorldMoveSuggestion.ts:411-443` 单槽 + `moveProviderGeneration`；非法 Provider 返回 `ok:false` 且不覆盖当前；旧 registration 注销检查 `currentMoveProvider===owner && generation===ownerGeneration`。Host `PetRuntimeHost.ts:141-152` 创建、`:195-208` 注册并登记 WeakMap，`:45-54` 清理；旧 Host 替换/销毁先清理（`:94-99`、`:272-280`）。core `registry_invalid_provider_no_override`/`registry_identity_generation_stale_unregister_noop`/`host_destroy_unregisters_provider_and_consent` 覆盖。 | **PASS** |
| Consumer 创建/dispose | `createUIWorldMoveConsumer`（445-471）按调用解析当前 Provider，`dispose` 后 take 返回 null、validate 返回 no-provider；Consent Consumer（512-560）同样按调用解析，dispose 后 isAvailable=false/no-op。PetLayer setup 创建一次（240-241），卸载 `disposeWorldFeatureConsent`（645-656）取消订阅并 dispose。UI `ui_petlayer_unmount_provider_not_called_and_host_cleaned`（`:647`）验证卸载后 spy Provider 调用数不增加且 hook 删除；core `consumer_dispose_stops_provider_calls` 覆盖 dispose 后零调用。 | **PASS** |
| Host 销毁 | `destroyPetRuntimeHost`（272-280）顺序：`disposeHostWorldMoveResources`（先 Provider 后 Consent，`:197-208`）→ feature/behavior/petState 清理 → `host.runtime.destroy()`；`ensurePetRuntimeHost` 替换旧 Host 同序（94-100）。core Host 集成验证销毁后新 Consumer 返回 `no-provider`、Consent 不可用、FeatureFlags listener 0、`getPetRuntimeHost()===null`。 | **PASS（正常销毁顺序）** |
| Host 销毁/替换但 PetLayer 仍挂载（异常生命周期边界） | Host 注销 Provider/Consent 后，PetLayer 的 `worldMovePort` 调用会安全返回 no-provider/feature-disabled；但 Consent Consumer 的订阅（`PetLayer.vue:636-643`）绑定的是旧 Host 的 `features`，Host 销毁不会通知/清理该订阅；`worldGeometryEnabled`/`worldMoveEnabled`/`worldFeatureConsentAvailable` refs 可保持旧值直到卸载或用户点击开关触发 `refreshWorldFeatureConsentState()`（608-614），旧 features 对象与 listener 也会保留至 PetLayer 卸载。**不会重启 world 移动/重调 Provider**，因 Provider 已注销且 Consumer 会安全失败。正常 App 卸载顺序（子 PetLayer 先卸载、父 App 再 `destroyPetRuntimeHost`）不会触发此边界；测试未覆盖此组合。 | **UNKNOWN / 低风险边界（F-03）** |
| PetLayer 卸载（同步路径） | `onUnmounted`（1748-1782）清目标、dispose Port、移除 reducedMotion 监听、清 `nextTimer`/click/action/wake/speech/posSave timer、停 loop、移除 window/document 监听并删除 DEV hooks；`ui_petlayer_unmount...` 验证 reducedMotion listener 0、Provider 不调用、Host null、Consent 不可用、无 DOM 残留。 | **PASS（稳定态卸载）** |
| PetLayer 卸载（异步回调竞争） | **初版发现 F-02（P2）**；根因：`onMounted` 异步 IIFE（旧 1726-1745）、`settings.enabled`/`hostVisible` watcher 异步分支在 `await` 后无卸载检查，`scheduleNext`/`shouldLoop` 无挂载门控；挂起异步在卸载后恢复可新建 timer/rAF/恢复 floor 目标（Consumer 已 dispose 故不调用 Provider）。**9.2B-R1 已按守卫修复并新增真实挂起/卸载回归测试，验证通过（详见 §9）。** | **初版 FAIL（P2）→ 9.2B-R1 FIXED / 复审 PASS（§9）** |
| 页面隐藏/恢复 | `onVisibilityChange`（1525-1552）隐藏时先 `cancelWorldMove('document-hidden')`、suspend AI、stopLoop、clearNextTimer、收尾 dragging、savePosition；PetLayer Observer R1 同步清理快照。恢复时重置 `lastT`、syncLoop，仅 idle/no nextTimer/no target 才 `scheduleNext()`。UI `ui_page_hidden_cancels_world_target_and_stops_observer`/`ui_page_visible_restores_observer_collection`（`:472`、`:481`）通过。 | **PASS** |
| 路由切换 | `watch(() => route.fullPath)`（1703-1705）立即 `cancelWorldMove('route-change')`；`hostVisible` watcher（1685-1701）对隐藏路由 `suspendForHostHidden()`（845-856）取消目标、停 loop/timer、清交互。UI `ui_route_change_cancels_world_target_and_keeps_flags`（`:398`）通过。 | **PASS** |
| resize / 滚动 | `onWindowResize`（1516-1523）先 `cancelWorldMove('resize')`，刷新 obstacles/clamp/避让/保存；Observer 既有 resize/scroll 刷新新快照。Loop 每帧 `validateActiveWorldMove` 重新读取快照并验证 revision/contentArea；UI resize（`:442`）和滚动 revision（`:378`）通过。 | **PASS** |
| reducedMotion 动态 | `reducedMotionMedia` 在 setup 创建（约 161-164），`onMounted` 添加 change 监听（1711），`onUnmounted` 移除（1752）；`handleReducedMotionChange`（1560-1579）切换到 true 时取消 world/清移动目标/置 idle/清 timer，切回 false 在满足条件下 `scheduleNext`；`getAIHostSnapshot`/门卫/startWalk 使用 `reduceMotion.value`。UI `ui_reduced_motion_dynamic_on_cancels_world_and_off_recovers_gate`（`:498`）及卸载后 listener=0 通过。 | **PASS** |
| 两个 FeatureFlag 独立开关 | `FeatureFlags.ts:18-27,50-58` 两开关均默认 false；`platform/events/types.ts:122-125` 增 `uiWorldMove`；Host Provider `isSourceEnabled` 要求 `uiWorldGeometry && uiWorldMove`（`PetRuntimeHost.ts:143-149`）；Consent Port 分别映射两键（`:153-166`）；PetLayer `setWorldGeometryEnabled`/`setWorldMoveEnabled`（624-634）仅操作各自 setter，任一关闭 `handleWorldFeatureConsentChange`（616-622）/setter 调用 `cancelWorldMove`（不误清 floor）。UI 四组合与持久化检查通过（`:211-341`、`:358`）。 | **PASS** |
| 旧回调/旧订阅/旧 Provider 是否可能在新生命周期重启移动 | 旧 Provider 注销经 identity+generation 保护，旧清理不误删新 Provider；旧 Consumer dispose 后 no-op；PetLayer 卸载移除 media 监听/Consent 订阅/事件监听；Host 销毁清理自身订阅。**结论：旧回调/旧 Provider 不会重启新生命周期的 world 移动。** 保留两点限定：F-02 的旧组件异步回调可能残留 detached floor timer/rAF（不调用 Provider/不产生 world 目标）；F-03 的 Host 独立替换边界可能留下旧 Consent 订阅/UI refs（不产生移动）。 | **PASS（不重启 world）/ 限定见 F-02/F-03** |

---

## 3. 快照与目标校验审计

源码：`frontend/src/living-pet/world/UIWorldMoveSuggestion.ts`（`takeSuggestion` 239-287、`validateSuggestion` 289-334、helper 143-216）与 `frontend/src/components/pet/PetLayer.vue`（`tryStartWorldMoveSuggestion` 680-725、`validateActiveWorldMove` 728-752、loop 1435-1458）。

| 校验项 | 源码行为 | 结论 |
|---|---|---|
| `pageEpoch` 硬取消 | `validateSuggestion` 310 行 `snapshot.pageEpoch !== suggestion.sourcePageEpoch` → `page-epoch-changed`；PetLayer `validateActiveWorldMove` 745 行失败即取消；路由 watcher 同时立即取消。core `provider_validate_page_epoch_change_cancels`（`start` 与 `move` 两 mode）验证。 | **PASS** |
| `revision` 重校验并继续 | 每次 `validateSuggestion` 都调用 `getSnapshotSafe()`（305）；321-326 计算 revision 变化/revalidated，无 `revision` 变化即取消的逻辑；PetLayer 749-750 更新 `validatedRevision/validatedCapturedAt`，保持同一目标继续。core `provider_validate_revision_change_valid_target_continues` 与 UI `ui_revision_refresh_revalidates_and_continues_target`（滚动触发 revision 后 `validatedRevision` 增加）通过。 | **PASS** |
| `contentArea` 变化 | `isTargetInsideContentArea`（170-190）用当前快照 `contentArea` 与有效 padding 验证完整宠物矩形；`provider_validate_revision_change_contentarea_invalid_cancels` 和 UI resize 场景通过。 | **PASS** |
| `capturedAt` 新鲜度 | `takeSuggestion` 249 行检查 `now < capturedAt || now-capturedAt > maxAgeMs`；`validateSuggestion` 313-316 对所有 mode 检查当前快照 `capturedAt` 新鲜度；core `provider_validate_stale_capturedat_rejected_all_modes` 覆盖。 | **PASS（逻辑）** |
| TTL 与快照有效期 | `takeSuggestion` 274 行 `expiresAt = min(now+ttlMs, capturedAt+maxAgeMs)`，275 行拒绝非正期限；`validateSuggestion` 303 行拒绝 `expiresAt > sourceCapturedAt + maxAgeMs + EPS`，311 行拒绝 `now > expiresAt`；core `provider_ttl_not_exceed_snapshot_validity`/`provider_validate_rejects_ttl_beyond_snapshot_validity`/`provider_validate_expired_suggestion_rejected` 覆盖。 | **PASS（逻辑）** |
| 完整宠物矩形与 padding | `effectivePadding`（155-158）= `max(requested, 8+2)` 即至少 10px；`isTargetInsideContentArea` 检查 `target.x + petWidth <= area.x+width-pad` 等完整矩形边界，仅允许 `EPS=1e-6` 浮点误差；PetLayer 传 `PET_W=176/PET_H=182/padding=EDGE_PAD=10`。core 生成边界与边界拒绝测试通过（`provider_take_respects_contentarea_quantize_padding`、`provider_validate_effective_quantize_padding_boundary`：x=area.x+9 拒绝、+10 通过）。 | **PASS** |
| 8px 量化误差 | `UIWORLD_EFFECTIVE_QUANTIZE_PADDING = UIWORLD_QUANTIZE_STEP + 2`（`UIWorldMoveSuggestion.ts:11`，`UIWorldRegion.ts` 量化步长 8）；生成和校验收敛于量化后 contentArea + 10px 保守内缩；未读取原始 DOM 矩形、未放宽 8px。 | **PASS** |
| 当前 bounds 与障碍复检 | `tryStartWorldMoveSuggestion` 700-703 行用 `isTargetWithinBounds`（674-678）与 `refreshObstacles(..., true)`+`intersects`；执行中 `validateActiveWorldMove` 746-748 行检查 bounds/`intersects(target)`；`loop` 1398 行沿用既有 200ms obstacles 刷新；`nudgeOutOfObstacles` 577 行通过 `clearPosTarget` 清目标并回退。无新增选择器/高频查询；障碍缓存最长约 200ms 与既有 loop 一致，宠物实际碰撞仍每帧 `nudge`。 | **PASS** |
| 执行中持续校验 | `loop` 1435-1443 行每帧对 active world 调用 `validateActiveWorldMove`；任一失效先 `cancelWorldMove` 清 `activeWorldMove`/`pos.target`/owner/状态，再由 `scheduleNext` 自然回退 floor/idle（不在同 tick 重试）。UI 路由/resize/hidden/reducedMotion/Provider 异常/关闭桌宠场景验证取消；core 验证各 reason。 | **PASS** |
| 5000ms 最大快照年龄 / 4000ms TTL 安全依据 | **UNKNOWN（F-01，必须实测）**。`UIWorldMoveSuggestion.ts:9-10` 将 9.1 初始建议 3000/2000 调整为 5000/4000；实现报告 §6.1 解释为“允许典型内容区单目标步行/奔跑到达”，并承认无独立微基准（§6.2 UNKNOWN）。本次审计检查全部 35+24 测试：时间戳均为测试注入/合成，UI 测试用 `Math.random()=0.5` 与受控事件，不测量真实布局静默变化、真实滚动/revision 频率、TTL 到期取消率、到达时间分布或 CPU/长任务；现有日志只证明断言运行通过。**结论：逻辑约束（TTL≤快照有效期、过期取消）PASS，但 5000/4000 本身的安全/性能充分性无实测证据，标记 UNKNOWN，不能仅凭测试通过认定为合理。** 风险：最多 5s 陈旧布局快照上可发起最长 4s 的目标移动；若 Observer 未观察到布局变化，可能向已失效区域移动/被到达预算拒绝或中途过期回退；同时更长窗口可能影响取消频率与移动饥饿。最小建议：保留设计批准初值或补充真实浏览器测量/遥测数据后再批准标定值（见 §6）。 | **UNKNOWN** |
| 坐标一致性边界 | 常规布局 viewport/client CSS px、左上锚点 + 完整矩形在源码中一致；pinch zoom / `visualViewport` / 祖先 CSS transform 未处理、设计 §14.3 明确排除；本次未改坐标模块（`UIWorldObserver`/`UIWorldRegion` 哈希未变）。相关场景仍为 **UNKNOWN**，不在 T2 宣称范围。 | **UNKNOWN（设计排除）** |

---

## 4. 测试真实性审计

| 审计点 | 证据 | 结论 |
|---|---|---|
| 35 项核心测试是否真正测试生产模块 | `frontend/tests/pet/stage9_2/stage9_2_core_test.js` 通过动态 import 加载生产文件 `/src/platform/events/types.ts`、`/src/living-pet/runtime/FeatureFlags.ts`、`/src/living-pet/world/UIWorldMoveSuggestion.ts`、`/src/living-pet/runtime/PetRuntimeHost.ts`、`/src/living-pet/adapter/PetLayerAdapter.ts`、`/src/living-pet/adapter/registry.ts`（11-16 行）。前 28 项使用真实 FeatureFlags/真实 Provider 工厂/单槽注册/Consumer/Consent 工厂，仅注入合成快照、固定时间、fake provider 用于注册失败/异常/替换场景；最后 7 项（515-658 行）使用真实 `ensurePetRuntimeHost` + 真实 `UIWorldObserver` + 真实 Adapter + 真实 fixture（`.d-shell/.main`）并检查真实诊断/快照/资源清理。共 35 个实际执行 check 名，脚本返回 `{ok,total,failed,checks}`；runner 期望 35（`run_pet_tests.py:66-67`）且校验 total/checks/failed。 | **PASS（真实模块集成）** |
| 24 项 UI 测试是否通过真实 App 行为验证 | `frontend/tests/pet/stage9_2/test_stage9_2_ui.py` 通过 `Page.navigate` 加载 Vite 真实 App（`/`），使用真实 `PetRuntimeHost`/`UIWorldObserver`/`PetLayer`/设置面板 DOM；API 通过 `MOCK` 拦截 `/api/*`，`matchMedia` 注入可控 reducedMotion，`Math.random=()=>0.5` 固定随机分支（19 行）；测试点击真实 `role=switch`、派发真实 PointerEvent/visibilitychange/resize/contextmenu、调用真实 router.push、执行真实 `app.unmount()`；24 个 check 名与 runner 期望 24（68-69 行）一致。仅 Provider 替换测试（571-600 行）使用生产模块注册 fake provider 验证异常/注销安全路径，正常 world 流程使用真实 Host Provider。 | **PASS（真实 App 集成；边界见下）** |
| DEV 诊断接口是否仅在开发环境 | `PetLayer.vue:754-772` `__petWorldMove` 包在 `if (import.meta.env.DEV && typeof window !== 'undefined')`；现有 `__petAI`（402-408）同样 DEV 守卫；`App.vue:31-61` `__petRuntime` 同样 DEV 守卫。只读检查现有 `frontend/dist`（构建时间 13:51 晚于源码 13:29）`grep -RIl "__petWorldMove\|__petAI\|__petRuntime" frontend/dist` 无匹配（exit 1）。无测试控制方法（仅 `getState` 只读返回）。 | **PASS** |
| 测试是否可能绕过 PetLayer 实际位置控制逻辑 | 全文检查 UI 测试访问 `__petWorldMove` 仅调用 `getState()`（如 `:128`、`:180`、`:421` 等），无写入 `pos`/`pos.target`/`targetOwner`；core 测试不加载 PetLayer，仅测 Provider/Consumer/Host/Adapter；fake provider 仅返回数据/错误，不写位置。生产代码 `pos`/`pos.target` 仅存在于 `PetLayer.vue`（全仓库 grep 无其他写入者）。**无位置控制绕过**。覆盖限制：UI 测试未直接断言 DOM `style.transform` 或实际像素位移/到达，只断言 `__petWorldMove` 内部状态（`targetOwner`、`hasActiveWorldMove`、`target`、`pos`）与 `.pet[data-state]`；源码审查确认 world 目标复用真实 `startWalk`/`loop`，但真实像素运动/到达缺少独立 UI 断言（见 F-05，UNKNOWN 覆盖缺口）。 | **PASS（无绕过）/ UNKNOWN（位移断言覆盖缺口）** |
| 失败传播是否可靠 | 三个脚本均以非零退出处理失败：`run_stage9_2_core_test.py:43-60`（异常/`passed=false`/console error/exception → exit 1）；`test_stage9_2_ui.py:666-688`（result/console_errors/exceptions → exit 1）；`run_pet_tests.py:201-257` 校验 `total===expected_total`、`len(checks)===total`、`ok===true`、`failed===0`（UI failed 非空/console/exceptions/退出码非零均 FAIL），`evaluate_test_output` 对非零 exit/缺失/非法 JSON 判 FAIL，main 在 472-473 行遇 FAIL/UNKNOWN 返回 1、`make` 非零。9.2A 已留失败探针记录；本次只读审计未重新执行，运行时重验证为 NOT RUN。 | **PASS（源码/既有证据）/ 重跑 NOT RUN** |
| 旧测试断言同步是否只增加新 flag 预期、未弱化旧断言 | 对 6 个被改 legacy 测试与 `/tmp` 原文件做只读 unified diff：`stage7_2/pet7_2_core_test.js`、`stage7_3/pet7_3_core_test.js`、`stage8_2/pet8_2_core_test.js` 各仅 3 处字符串/对象精确匹配增加 `uiWorldMove`（无删除、无跳过、无比较弱化）；`stage7_2/test_pet7_2_ui.py`、`stage7_3/test_pet7_3_ui.py`、`stage8_2/test_pet8_2_ui.py` 各仅存储 flags 期望对象增加 `'uiWorldMove': False`（以及 9.2A 已存在的 `/tmp` 路径/`PET_TEST_RESULT_DIR` 与非零退出适配，非 9.2B 弱化）。所有原 check 名/数量/语义保持不变。 | **PASS（纯增量同步）** |
| 测试范围/文件侧偏差 | `frontend/tests/pet/run_pet_tests.py` 增加 9.2:core/9.2:ui 注册（66-69）及 6 个 legacy 测试键集合更新，属于 9.2B 准入清单白名单之外的**测试侧必要改动**；实现报告 §2.2/§6.1 已披露原因（新 flag key 必然改变精确键断言；不注册新测试无法复用 `make test-pet`），无生产业务代码越界。需人工审核确认测试侧白名单。 | **CONDITIONAL（已披露，待人工确认）** |
| 既有测试运行结果证据 | `/tmp/stage9_2b_final_run.log` 记录 12/12 PASS、529/529 assertions（含 9.2 core 35/35、UI 24/24 及 legacy 470/470）。本审计未重跑；该日志作为既有运行证据，不等同于本次审计重新执行。 | **PASS（既有日志）/ 本次重跑 NOT RUN** |

---

## 5. 隐私与生产环境审计

| 审计点 | 源码/产物证据 | 结论 |
|---|---|---|
| 没有新增页面文本或业务内容采集 | `UIWorldObserver.ts`（sha256 `e2251008…`）、`UIWorldSnapshot.ts`（`400614f4…`）、`UIWorldPolicy.ts`（`ea4d46fb…`）、`UIWorldRegion.ts`（`3c4a84dd…`）均未修改；Provider 仅类型导入 `UIWorldSnapshot` 并读取 `schemaVersion/revision/pageEpoch/capturedAt/contentArea` 及数值参数；未读取 `regions`、文本、aria、表单、业务内容；未新增 DOM 选择器。 | **PASS** |
| 没有向 AI、Behavior、日志、持久化传递几何快照 | `UIWorldMoveSuggestion.ts` 全文件 grep 无 `document/window/querySelector/MutationObserver/setInterval/setTimeout/requestAnimationFrame/localStorage/fetch/console/EventBus/emit/aiController/behavior/pet2d` 命中；Host Provider 只将 `world.getSnapshot()` 供 Provider 校验，不 emit 几何事件；FeatureFlags 仅持久化布尔值；PetLayer 世界路径不写几何到 localStorage/console/EventBus/AI/Behavior；`lastWorldMoveEvent` 仅 reason 且仅 DEV 诊断读取。测试 result JSON 在临时目录包含测试诊断字段（snapshot/target 等，仅测试产物，非生产持久化/日志链路）。 | **PASS（生产路径）** |
| 没有第二调度器 | 新模块无 timer/rAF；PetLayer 新增代码未创建 `setTimeout/setInterval/requestAnimationFrame`，world 启动/执行/回退全部复用既有 `scheduleNext`/`loop`/`startWalk`/`arrived`；新增的 consent 订阅与 reducedMotion `change` 监听在 `disposeWorldFeatureConsent`/`removeReducedMotionListener` 中清理；core/UI 测试验证 Host FeatureFlags listener 0、Observer 订阅/RO/IO 0、reducedMotion listener 0。 | **PASS（机制）** |
| 没有额外全局 Observer 或轮询 | `UIWorldMoveSuggestion.ts` 无任何 Observer/轮询/DOM；`UIWorldObserver.ts` 未修改（既有观察器仅按原 R1/白名单工作）；PetLayer 新增仅 `onContextMenu` 取消、`cancelWorldMove`、`refreshObstacles` 复用既有 `.ai-panel,#fab-dock`（启动 force 一次 + loop 既有 200ms 刷新），无新选择器/扫描。 | **PASS** |
| 生产构建中没有不必要的 DEV 诊断能力 | PetLayer `__petWorldMove`、`__petAI` 与 App `__petRuntime` 均包在 `import.meta.env.DEV`；现有 `frontend/dist`（13:51 构建）搜索无 `__petWorldMove/__petAI/__petRuntime` 命中；`UIWorldMoveSuggestion.ts` 不导出任何 DEV 调试接口。 | **PASS** |
| 依赖/范围/3D/后端边界 | 9.2A 业务基线 200 文件 sha256 校验仅 `PetLayer.vue`、`FeatureFlags.ts`、`PetRuntimeHost.ts`、`platform/events/types.ts` 变化（均白名单）且新增 `UIWorldMoveSuggestion.ts`；`package.json`/`pnpm-lock.yaml`/`internal/server` 未变；3D 文件 `pet.glb`/`petEngine.ts`/`gen-pet-glb.py` 仍为删除状态；V2.1 与 8.3 文档未改；无 CI workflow/新依赖。 | **PASS** |
| 性能/资源泄漏 | 静态复杂度：Provider take/validate O(1) 纯内存，无 DOM；双开关关闭时 Provider 在源门控短路（core `provider_source_disabled_no_snapshot_read` 验证 getSnapshot 0 调用）。未新增 benchmark；性能量化结果 **UNKNOWN**（实现报告 §6.2 亦承认）。初版 F-02 异步 post-unmount 泄漏风险已在 9.2B-R1 修复并验证（§9）；性能量化仍 UNKNOWN。 | **PASS（静态/门控）/ UNKNOWN（性能实测）/ F-02 已修复（原 FAIL；§9）** |

---

## 6. 发现的问题（只报告，未修复）

### F-01（严重程度：中；状态：UNKNOWN）——5000ms 快照年龄 / 4000ms TTL 缺少实测安全与性能依据

- **证据**：`frontend/src/living-pet/world/UIWorldMoveSuggestion.ts:9-10`（`5000`/`4000`）；实现报告 §6.1（第 230 行）自述由设计初值 3000/2000 调整为 5000/4000；报告 §6.2（第 239 行）明确“独立性能微基准/长时稳定性 UNKNOWN”；测试中所有时间基于合成/固定时间戳，UI 测试固定 `Math.random()=0.5`，无真实布局静默变化/真实滚动频率/TTL 取消率/帧率/长任务测量；既有 `/tmp/stage9_2b_final_run.log` 仅证明断言通过。
- **影响**：最多 5s 的布局快照仍可用于生成目标，建议可在最长 4s 有效期内执行；无实测无法证明不会在真实布局变化下造成目标过期、到达预算拒绝、取消/回退频繁或移动饥饿，也无法证明性能/长时资源预算合理。
- **最小修复建议**：不要基于合成测试批准 5000/4000；补充真实浏览器（含真实滚动/resize/动态内容、120Hz/低帧率等）测量与取消/到达/fallback 统计，或恢复设计批准初值 3000/2000 并记录阈值决策；将实测阈值写入验收记录后再关闭本 UNKNOWN。

### F-02（严重程度：P2 / 中低；初版状态：FAIL；**9.2B-R1 后状态：FIXED / 复审 PASS**）——PetLayer 异步初始化和 watcher 续体缺少卸载保护，卸载后可能残留定时器/RAF（既有模式）

- **证据**：`frontend/src/components/pet/PetLayer.vue`：
  - `onMounted` 异步 IIFE（1726-1745）：`await fetchLocalCharacters()`（DEV）、`await nextTick()`、`await loadSelectedCharacter()` 之后无 `petLayerMounted` 检查，仍调用 `restorePosition()`、`scheduleNext()`、`syncLoop()`。
  - `watch(settings.enabled)` 异步分支（1615-1628）：`await nextTick()` + `await loadSelectedCharacter()` 后无卸载检查，仍调用 `scheduleNext()`/`syncLoop()`。
  - `watch(hostVisible)` 异步分支（1685-1700）：`await nextTick()`/`await loadSelectedCharacter()` 后无卸载检查，仍调用 `scheduleNext()`/`syncLoop()`。
  - `scheduleNext`（870-936）与 `shouldLoop`/`syncLoop`（1362-1383）不检查 `petLayerMounted`；`onUnmounted`（1748-1782）虽清理当前 timer/loop，但无法阻止上述已挂起 Promise 在之后续体重新创建 `nextTimer`/rAF。
- **影响**：若 PetLayer 在角色加载/local fetch/nextTick 挂起期间卸载，旧组件实例可在卸载后重新设置 `nextTimer` 并启动 rAF，产生 detached floor 调度/定时器/RAF 泄漏。9.2B 的 `worldMovePort.dispose()` 已使旧实例无法调用 Provider/无法重启 world 移动，因此**不造成旧 Provider 重启 world 移动**；但违反“无定时器/RAF/旧回调泄漏”的验收要求并可能影响测试/嵌入式卸载场景。
- **最小修复建议**：引入统一的 `let active = true` / 使用 `petLayerMounted` 作为卸载 token，在 `onUnmounted` 首先置 false；在 `onMounted`/两个 watcher 的每个 `await` 后、`scheduleNext`、`syncLoop`、`startLoop` 及 timer/rAF 回调入口检查 token 并直接返回/清理；或使用带 generation 的 `cleanup`；补充“在角色加载挂起时卸载 PetLayer，等待 Promise 完成后无新增 timer/rAF/Provider 调用”的回归测试。本审计未修复。

### F-03（严重程度：低；状态：UNKNOWN/边界）——Host 独立销毁/替换而 PetLayer 保持挂载时 Consent 订阅/UI 引用不迁移

- **证据**：`PetRuntimeHost.ts:195-208,272-280` 注销 Provider/Consent 并清理 Host 自身 FeatureFlags 订阅，但不通知已存在的 Consent Consumer；`PetLayer.vue:608-643` 的 `unsubscribeWorldFeatureConsent` 订阅的是 onMounted 时旧 Consent Provider → 旧 `features`。Provider 注销后，PetLayer 的 Consumer 调用按调用解析当前 Provider 会安全返回 `no-provider`/`feature-disabled`（不会重启 world 移动）；但 `worldGeometryEnabled`/`worldMoveEnabled`/`worldFeatureConsentAvailable` 可保持旧值，旧 features listener 直到 PetLayer 卸载/用户点击触发刷新才释放。正常 App 卸载顺序下不会发生（PetLayer 先卸载、App 后销毁 Host）；core Host 测试未挂载 PetLayer。
- **影响**：异常/独立替换生命周期下 UI 开关可能显示旧状态、旧 features 订阅短暂滞留；不产生 world 移动/Provider 调用，属低风险边界。
- **最小修复建议**：若支持 Host 独立替换，给 Consent registry 增加替换/注销通知或让 Consumer 在 Provider 变化时重新解析/重订阅；或明确约束 Host 必须在 PetLayer 卸载后销毁并增加断言/测试。当前无需阻塞 T2 主路径，但应记录为 UNKNOWN 生命周期边界。

### F-04（严重程度：信息性；状态：PASS 功能/低风险观察）——`lastWorldMoveEvent` 的 `invalid` 记录被 `cancel` 覆盖

- **证据**：`PetLayer.vue:1438-1439` 先写 `lastWorldMoveEvent = { type: 'invalid', reason: worldInvalidReason }`，紧接 `cancelWorldMove(worldInvalidReason)`（594-605）又覆盖为 `{ type: 'cancel', reason }`。仅影响 DEV 诊断 `__petWorldMove.getState().lastEvent` 的 `type` 字段；`reason` 保留，取消/回退功能不受影响；测试已按 `('cancel','invalid')` 接受。
- **最小修复建议**：将 invalid 记录放在 `cancelWorldMove` 之后或让 `cancelWorldMove` 接受可选 eventType；非必要可不改。

### F-05（严重程度：低/测试覆盖缺口；状态：UNKNOWN）——部分真实运行/性能断言覆盖有限

- **证据**：UI 测试对 world 移动主要断言 `__petWorldMove` 内部状态/目标/`.pet[data-state]`，未直接断言 DOM `transform` 变化或真实像素到达（`test_stage9_2_ui.py:358-389` 等）；`pageEpoch` 的真实端到端测试是路由切换（会先被 route watcher 取消），直接“仅 pageEpoch 变化”由 core Provider `start+move` 单测覆盖；初版未覆盖 F-02 挂起加载卸载竞态（**9.2B-R1 已补齐三场景回归测试，见 §9**）；F-03 Host 独立替换、真实后端/人工浏览器/pinch/CSS transform、5000/4000 真实测量仍未覆盖/UNKNOWN。实现报告 §6.2 已列出部分 UNKNOWN（性能、真实后端、pinch、无事件快照老化、用户价值）。
- **影响**：不否定当前确定条件下的集成验证，但真实用户体验/边界性能/某些生命周期竞态缺乏端到端证据；不得把现有测试通过扩大解释为这些场景已验证。
- **最小修复建议**：补充真实像素位移/到达断言、F-02 回归测试、Host 独立替换测试、真实浏览器性能/布局变化遥测；在实测数据前保持 F-01 UNKNOWN。

**未发现以下问题**：未发现 Provider/Consumer/Host 直接写 `pos`/`pos.target`；未发现第二调度器/rAF/timer；未发现新增全局 Observer/轮询；未发现新增几何采集字段/文本读取；未发现将几何快照传给 AI/Behavior/EventBus/日志/持久化；未发现生产构建保留 DEV 诊断；未发现旧测试断言被删除或弱化。

---

## 7. UNKNOWN 与 NOT RUN 清单

| 项 | 状态 | 说明/关闭条件 |
|---|---|---|
| 5000ms 最大快照年龄 / 4000ms TTL 的安全性/性能充分性 | **UNKNOWN（F-01）** | 无真实浏览器/布局变化/性能实测；需实测或恢复设计批准值并记录决策 |
| 本次只读审计的独立测试/构建重跑 | **NOT RUN / UNKNOWN** | 为遵守只读边界未执行 `make test-pet`/`pnpm build`；既有日志显示 12/12、529/529，源码审查通过；如需独立复跑，由人工在非只读步骤执行 |
| F-02 异步卸载竞态 | **FIXED（9.2B-R1 修复并验证通过，原 FAIL）** | 详见 §9：三处异步入口 + scheduleNext/shouldLoop 卸载门控 + 真实挂起卸载回归测试，全量验证通过；保留历史初版审计记录（§6） |
| Host 独立替换/PetLayer 挂载组合（F-03） | **UNKNOWN（低风险边界）** | 正常 App 卸载顺序安全；如支持独立 Host 替换需补通知/测试 |
| UI 测试实际 DOM 位移/到达、真实性能/标定、真实 pageEpoch-only 端到端 | **UNKNOWN（覆盖缺口 F-05）** | 需补充测试/实测，不建议宣称已验证 |
| 真实 Go/SQLite 后端端到端、人工桌面浏览器、pinch zoom/CSS transform/visualViewport | **UNKNOWN（沿用设计/报告）** | 设计范围排除/无头 Chrome+API mock 边界；需独立设计/验收 |
| 真实用户价值、隐私文案最终人工批准、CI workflow 接入 | **UNKNOWN（沿用报告）** | 按 9.2B 报告 §6.2 仍需人工验收/审批；CI 未创建 |
| 生产 dist 之外的未来重新构建验证 | **UNKNOWN** | 本次只读检查现有 dist 无 DEV hooks；后续修改后需重新 `pnpm build` 并复查 |

---

## 8. 最终审计建议

- **主体代码质量结论**：目标所有权、单调度器、Provider/Consumer 隔离、revision/pageEpoch/TTL/量化/边界/障碍校验、取消与 floor 回退、双开关/consent、DEV 诊断隔离与隐私边界均达到 9.2B 设计要求，源码与已有测试证据支持 **PASS**。
- **建议验收状态**：**CONDITIONAL PASS（有条件通过/待关闭项）**，而非无条件通过。建议在人工验收前至少完成或明确接受：
  1. 对 **F-01**：补充真实浏览器实测/标定证据或恢复设计批准常量；在无实测证据前保持 UNKNOWN，不以测试通过替代安全/性能结论。
  2. 对 **F-02**：**已于 9.2B-R1 修复并验证通过（§9）**；保留原始问题代码与修复前证据供追溯。
  3. 对 **F-03/F-05**：确认是否支持 Host 独立替换生命周期、补充像素位移/Host 替换测试或接受覆盖边界；F-01/F-03/F-04/F-05 仍保持原状态，未宣称解决；由人工确认测试侧白名单外必要同步（`run_pet_tests.py` + 6 legacy 断言键集合增量更新）。
- 本审计报告初版仅新增自己；9.2B-R1 更新同时修改了本审计报告与实施报告（按 R1 任务书授权），并仅修改 `PetLayer.vue`、`test_stage9_2_ui.py` 作为生产/测试修复；未修改其他文件；未提交、推送或部署。已停止，等待人工验收与决策。

---

## §9 阶段 9.2B-R1 修复复审更新（2026-12-17）

> 授权范围：仅修复 F-02；不扩大到 F-01/F-03/F-04/F-05。  
> 修改文件：`frontend/src/components/pet/PetLayer.vue`、`frontend/tests/pet/stage9_2/test_stage9_2_ui.py`、`STAGE9_2_IMPLEMENTATION_REPORT.md`、本审计报告。未修改 `UIWorldMoveSuggestion.ts`、`PetRuntimeHost.ts`、`FeatureFlags.ts`、`platform/events/types.ts`、`run_pet_tests.py` 或其他测试/配置/依赖。

### 9.1 F-02 修复内容

- **根因**：三个异步入口（`onMounted` 异步 IIFE、`settings.enabled` watcher、`hostVisible` watcher）在每个 `await` 恢复后没有卸载检查；`scheduleNext`/`shouldLoop` 也没有挂载门控；`onUnmounted` 的 `petLayerMounted=false` 设置在清理中段。挂起 Promise 在卸载后恢复会再次调用 `restorePosition`/`scheduleNext`/`syncLoop`，导致新建 timer/rAF 并恢复旧组件 floor 移动（Consumer 已 dispose，Provider 调用仍为 0，不重启 world 移动）。
- **修复**（`frontend/src/components/pet/PetLayer.vue`）：
  - `onUnmounted` 第一行（1755-1756）置 `petLayerMounted = false`，卸载标记先于任何清理；
  - `settings.enabled` watcher：`await nextTick()` 后（1620）与 `await loadSelectedCharacter()` 后（1626）立即 `if (!petLayerMounted) return`；
  - `hostVisible` watcher：`await nextTick()` 后（1694）与 `await loadSelectedCharacter()` 后（1699）检查；
  - `onMounted` 异步 IIFE：`await fetchLocalCharacters()` 后（1733）、`await nextTick()` 后（1740）、`await loadSelectedCharacter()` 后（1745）检查；
  - 防御门控：`scheduleNext` 入口（872）、timer 回调（875）、idle 子 timer（887）检查 `petLayerMounted`；`shouldLoop()`（1362-1364）增加 `petLayerMounted &&`，阻止 `startLoop`/`syncLoop`/`loop` 在卸载后运行。
  - 正常挂载期间 `petLayerMounted=true`（1712），未改变既有行为、优先级或其他生命周期逻辑。

### 9.2 回归测试与证据

- 在 `frontend/tests/pet/stage9_2/test_stage9_2_ui.py` 中新增真实可控挂起测试（`R1_LIFECYCLE_SCRIPT` 70 行起、辅助函数 262-345 行、场景 783-833 行）：
  - 包装 `HTMLImageElement.prototype.src` 仅挂起宠物素材图片加载，从而真实控制 `loadSelectedCharacter()` Promise 完成时机（每个场景 pending=11 张宠物图片）；
  - 包装 `setTimeout`/`requestAnimationFrame` 统计卸载后新创建资源；卸载前捕获旧 `__petWorldMove.getState` 闭包并注册 spy Provider；卸载后释放挂起图片并等待，检查新 timer=0、新 rAF=0、Provider 调用=0、旧组件 `targetOwner='none'`/`target=null`/`state` 非 `walk|run`，同时检查原有 Host/Consent/监听器/DOM 清理。
  - 三场景：`onMounted_async_pending`、`settings_enabled_watcher_pending`、`host_visible_watcher_pending`（真实 `auth.clearAuth()`/`setAuth()` 触发 hostVisible 隐藏→可见）。
  - 因 `run_pet_tests.py` 不在 R1 允许修改文件内且 expected_total=24，R1 三场景结果合并入现有 `ui_petlayer_unmount_provider_not_called_and_host_cleaned` 检查；原有 24 项 check 与原断言全部保留，无删除/跳过/放宽。
- **修复前实测**：`--only 9.2:ui` 退出码 1（日志 `/tmp/stage9_2b_r1_prefix_ui2.log`）；首场景实际捕获 `pending=11/released=11`、卸载后 `timers=3/rafs=109`、旧组件 `targetOwner='floor'/hasTarget=true/state='walk'/target=(552,504)`，确认测试真实覆盖 F-02。
- **修复后实测**：`--only 9.2:ui` 退出码 0、24/24 PASS（日志 `/tmp/stage9_2b_r1_ui_after.log`），三个场景全部通过上述断言。

### 9.3 本阶段验证结果（本次实际执行）

| 命令 | 退出码/结果 | 关键统计/日志 |
|---|---|---|
| `make test-pet` | **0 / PASS** | 12/12 测试 PASS，529/529 assertions；9.2:ui 24/24 PASS（含 R1 三场景合并断言）；`/tmp/stage9_2b_r1_full_test.log` |
| `npx vue-tsc --noEmit` | **0 / PASS** | 无类型错误；`/tmp/stage9_2b_r1_tsc.log` |
| `node scripts/check-ui-tokens.mjs` | **0 / PASS** | “UI 设计系统门禁通过：无硬编码颜色、无业务侧 Element Plus 直引、无 legacy 控件类”；`/tmp/stage9_2b_r1_tokens.log` |
| `pnpm build` | **0 / PASS** | 构建成功 `✓ built in 14.20s`，仅有既有 chunk >500kB 提示；`/tmp/stage9_2b_r1_build.log` |

### 9.4 修复前后行为差异与剩余事项

- **差异**：修复前，挂起 Promise 在 PetLayer 卸载后恢复会新建 timer/rAF 并恢复旧组件 `pos.target`/floor walk；修复后，恢复执行的续体立即因 `!petLayerMounted` 返回，无新 timer/rAF/Provider 调用/目标/自主漫游，原卸载清理仍正常。正常挂载行为与既有回归测试不变。
- **仍未解决（不得宣称已解决）**：
  - **F-01**：5000ms / 4000ms 缺少真实浏览器实测依据，**UNKNOWN**（本阶段未改常量）。
  - **F-03**：Host 独立替换边界，**UNKNOWN**（本阶段未扩大范围）。
  - **F-05**：真实 DOM 位移断言、人工浏览器验收、pinch zoom / CSS transform 等，**UNKNOWN**（本阶段未处理）。
  - **F-04**：DEV 诊断事件被覆盖，仅影响调试信息，**未处理**。
  - 真实后端端到端、CI workflow 接入、独立长时性能基准等沿用原报告 UNKNOWN，未改变。
- **复审结论**：**F-02 修复通过，可关闭 F-02；9.2B 整体仍为 CONDITIONAL PASS（原因仅为 F-01/F-03/F-05 等未关闭 UNKNOWN 与 F-04 不处理，需人工验收确认），不建议宣称无条件验收通过。**
