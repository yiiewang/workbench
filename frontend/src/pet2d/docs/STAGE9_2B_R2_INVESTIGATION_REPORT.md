# 阶段 9.2B-R2 静态快照老化与滚动感知专项调查报告

- 日期：2026-12-17
- 项目路径：`/data/workspace/tmp/workbench`
- 性质：**只读调查**。仅新增本报告；未修改源码、测试、配置、依赖、Makefile 或任何既有报告/架构文档；未运行会写入项目文件的测试或构建；未新增测试脚本；未提交、推送或部署。
- 证据口径：本轮仅进行源码/既有文档/既有测试文本的只读核查。源码引用行号基于当前工作区文件；既有真实浏览器观测引用 `STAGE9_2_BROWSER_ACCEPTANCE_REPORT.md`（记为“既有验收证据”，本轮未重新执行浏览器/测试）。

---

## 1. 调查范围与文件清单

### 1.1 源码文件（只读核查）

| 文件 | 本轮重点关注内容 | 关键行/符号 |
|---|---|---|
| `frontend/src/living-pet/world/UIWorldObserver.ts` | 生命周期、快照生成、事件订阅、Resize/IntersectionObserver、滚动监听、100ms 合并刷新、清理逻辑 | `sync()` 148-184；`getSnapshot()` 202-207；EventBus 349-393；路由/页面/可见性 397-474；`activatePage/deactivatePage/teardownAll` 476-519；resize/scroll/RO/IO 523-688；`scheduleRefresh/cancelRefresh` 690-712；`setupDomObservation` 782-845；`flush()` 849-960 |
| `frontend/src/living-pet/world/UIWorldPolicy.ts` | 100ms 合并常量、路由模式、白名单纯函数 | `UIWORLD_UPDATE_DELAY_MS = 100` 第14行；`resolveUIWorldRouteMode` 170-186 |
| `frontend/src/living-pet/world/UIWorldSnapshot.ts` | 严格快照字段与深冻结 | 快照字段 14-23；`freezeUIWorldSnapshot` 46-63 |
| `frontend/src/living-pet/world/UIWorldMoveSuggestion.ts` | 5000/4000 常量、Provider `take/validate`、TTL/新鲜度/过期原因、Consumer/Consent | 常量 9-10；effectivePadding 11/155-158；Provider 218-336；单槽注册 411-443；Consumer 445-472；Consent 474-560 |
| `frontend/src/living-pet/runtime/PetRuntimeHost.ts` | 世界 Observer/Provider/Consent 接线、功能开关/桌宠状态同步、销毁清理 | Observer 134-140；Provider/Consent 141-166；Runtime 167-172；feature 订阅 183-192；注册 195-208；adapter enabled 同步 211-237；destroy 272-280 |
| `frontend/src/living-pet/runtime/FeatureFlags.ts` | `uiWorldGeometry`/`uiWorldMove` 独立默认 false、v1 持久化、订阅通知 | 默认 flags 18-27；get/set/subscribe 78-127；readFlags/persist 129-161 |
| `frontend/src/living-pet/runtime/PetRuntime.ts` | capability `sync/pause/dispose` 调度 | `syncCapabilities` 67-77；`resume` 89-95；`destroy` 101-119 |
| `frontend/src/components/pet/PetLayer.vue` | 唯一调度器 `scheduleNext`、唯一 rAF `loop`、自然行为动作/睡眠、T2 消费/校验/取消/floor 回退、窗口/可见性/路由监听与清理 | world ports/状态 237-241；consent/cancel 588-656；eligible/tryStart/validate 658-752；`scheduleNext` 870-937；`startWalk/arrived/wake/goSleep/playAction` 939-1038；`loop` 1392-1513；`onWindowResize` 1516-1523；`onVisibilityChange` 1525-1547；启用/可见/路由 watcher 1615-1709；`onMounted/onUnmounted` 1711-1779 |

### 1.2 测试与文档（只读核查，未执行）

| 文件 | 核查用途 |
|---|---|
| `frontend/tests/pet/legacy/stage8_2/pet8_2_core_test.js` | Observer 核心测试：滚动节流/限域、`contentScrollMoved`、RO/IO、隐藏/恢复、清理、无全局 scroll 监听、无 MutationObserver/持续 rAF/interval。相关行 424-518、540-630、637 等 |
| `frontend/tests/pet/legacy/stage8_2_r1/test_pet8_2_r1_ui.py` | 真实 App UI 检查：关闭桌宠后 resize/scroll 不产生快照、geometry 关闭清理等（如 229-232、291、434、470-473） |
| `frontend/tests/pet/stage9_2/stage9_2_core_test.js` | 9.2B Provider 过期/TTL/校验/revision 测试；使用合成快照与注入时钟（如 199-204、209-222、228-268） |
| `frontend/tests/pet/stage9_2/test_stage9_2_ui.py` | 9.2B 真实 App UI 测试；`Math.random = () => 0.5`（19 行）；`refresh_world_snapshot()` 通过 `m.dispatchEvent(new Event('scroll'))`（187-194）；revision 刷新检查 535-552；多处依赖该合成 scroll 刷新（514、577、599、617、651、676、729） |
| `frontend/tests/pet/run_pet_tests.py` | 仅确认测试入口/覆盖范围；未执行 |
| `frontend/src/pet2d/docs/STAGE8_2_IMPLEMENTATION_REPORT.md` | 8.2 原设计/实现事实：事件驱动、100ms 合并、限域 passive scroll、无 document/window capture、无轮询/rAF；§7 159-183、测试清单 244、风险 324+ |
| `frontend/src/pet2d/docs/STAGE8_2_R1_FIX_REPORT.md` | R1 gateEpoch/observationGeneration 与资源清理实现事实 |
| `frontend/src/pet2d/docs/STAGE9_1_DESIGN_REPORT.md` | T2 范围、Provider/校验设计、快照有效性/revision 语义、无事件老化已列为 UNKNOWN；第39、477-479、779-795、993 行等 |
| `frontend/src/pet2d/docs/STAGE9_2_IMPLEMENTATION_ADMISSION_CHECKLIST.md` | 9.2B 白名单/禁止项：不修改 Observer/快照字段/监听；Provider/Consumer 只读契约；性能/新鲜度 UNKNOWN；562-573 行 |
| `frontend/src/pet2d/docs/STAGE9_2_IMPLEMENTATION_REPORT.md` | 5000/4000 常量调整说明与 §6.2 UNKNOWN（含“无事件页面快照自然老化后的 T2 可用性”第243行） |
| `frontend/src/pet2d/docs/STAGE9_2_FINAL_AUDIT_REPORT.md` | F-01 5000/4000 缺实测依据、F-05 覆盖缺口、UNKNOWN 清单 |
| `frontend/src/pet2d/docs/STAGE9_2_BROWSER_ACCEPTANCE_REPORT.md` | O-1/O-2 真实浏览器观测证据（147-154、C1 73、O-2 78 等） |

---

## 2. O-1：静态快照老化调查

### 2.1 `capturedAt` / `revision` / `pageEpoch` 更新条件（已证实：源码事实）

| 字段 | 更新位置 | 更新条件 | 语义 |
|---|---|---|---|
| `capturedAt` | `UIWorldObserver.flush()` 第953行 `capturedAt: this.now()`（默认 `Date.now`，构造可注入测试时钟） | 仅在一次成功 `flush()` 发布快照时写入当前时钟值 | 该份快照的生成时刻；**没有任何其他代码路径刷新它**（Provider/Consumer/PetLayer 都不改写快照）。`teardownAll`/`deactivatePage`/隐藏时快照置 null，下次重新激活再生成新 `capturedAt`。 |
| `revision` | `UIWorldObserver.flush()` 第948行 `this.revision += 1` | 每次成功 `flush()` 发布新快照时递增；即使 `contentArea`/`regions` 数值与上一份完全相同也递增 | 快照发布代际（单调递增）；不随 teardown/路由/隐藏归零。不是“DOM 变化次数”，也不是内容哈希。Provider 将 revision 变化用于重校验而非一律取消（`UIWorldMoveSuggestion.ts:321-333`；9.1 §14.2）。 |
| `pageEpoch` | `UIWorldObserver.activatePage()` 第484行 `this.pageEpoch += 1` | 每次新页面激活：`sync()`/`handlePageActivated()`/可见性恢复等进入 `activatePage(mode)`；`deactivatePage()`/`teardownAll()` 不归零 `pageEpoch` | 页面身份代际（路由切换/页面重新激活）；`pageEpoch` 变化会硬取消世界目标（`UIWorldMoveSuggestion.ts:310`）。 |

补充事实：
- `flush()` 中先读取 `layoutRoot`、白名单区域、`contentArea`、`contentScrollMoved`，再受 `disposed/runtime/flag/pageActive/hidden` 门控后发布（`UIWorldObserver.ts:849-960`）；`getSnapshot()` 返回当前快照（是否过期不在 `getSnapshot()` 判断，而在 Provider 校验，`UIWorldObserver.ts:202-207`、`UIWorldMoveSuggestion.ts:249/311-316`）。
- `sync()` 仅在 `!this.snapshot` 时调用 `scheduleRefresh()`（`UIWorldObserver.ts:183`）；若已有旧快照但已老化，单纯调用 `sync()`（例如仅切换 `uiWorldMove` 或仅 Host 同步）不会刷新旧快照。
- `updateDomObservation()` 在布局根/白名单区域集合变化时会 `detachDomObservation()` 并重建 RO/IO/scroll（`UIWorldObserver.ts:770-777`）；新创建的 `ResizeObserver`/`IntersectionObserver` 可能产生初始回调并再次 `scheduleRefresh()`，因此一次页面激活后可能看到 `revision` 连续跳 2（这与既有 UI 测试/验收中观测到的 rev 2/4 等一致；具体额外刷新时机属于**有源码依据的推断 + 既有观测**）。

### 2.2 当前能够触发新快照的事件（已证实：源码 + 既有测试）

`flush()` 不直接由事件调用，而是统一经 `scheduleRefresh()` 的 **100ms 单次 trailing 合并定时器**（`UIWORLD_UPDATE_DELAY_MS=100`，`UIWorldPolicy.ts:14`；`UIWorldObserver.ts:690-712`）。触发 `scheduleRefresh()` 的入口：

| 来源 | 具体入口/行 | 说明 |
|---|---|---|
| 首次/重新激活 | `activatePage()` 494；`sync()` 183；`handlePageActivated()` 432；`handleVisibilityChange()` 恢复 473 | 页面激活、Runtime start/resume、功能开关开启、桌宠重新启用等，无快照时安排首次解析 |
| EventBus 订阅 | `route:changed`、`page:activated`、`page:deactivated`（349-362、397-443；`KeepAlivePageBoundary.ts:66/75`、`RouteObserver.ts:108/144/155`） | 路由切换/KeepAlive 页面失活激活；`route:changed` 先清空旧快照，待 `page:activated` 再解析 |
| 功能开关/桌宠启用状态 | Host `features.subscribe → runtime.syncCapabilities() → world.sync()`（`PetRuntimeHost.ts:183-190`、`PetRuntime.ts:68-77`）；Adapter enabled 订阅 `syncWorldForPetState → world.sync()`（`PetRuntimeHost.ts:211-237`） | 几何开启时激活/重建；几何关闭/桌宠关闭时 teardown；**已有快照时普通 `sync()` 不再刷新** |
| 窗口 resize | `ensureResizeListener()` 554-570 → `handleWindowResize()` 585-593 | 被动 passive `resize`，页面可见活跃时 |
| ResizeObserver | 观察 `layoutRoot` 与白名单区域（`setupDomObservation` 783-799）→ `handleResizeObserver` 605-613 | 仅布局根/授权区域尺寸变化触发 |
| IntersectionObserver | 观察白名单区域，threshold `[0,0.01,1]`（801-817）→ `handleIntersection` 615-639 | 仅 `intersectionRatio` 变化时触发（不是连续滚动每帧） |
| 限域滚动监听 | `setupDomObservation` 820-844 | 仅 `layoutRoot` 及每个白名单区域到 `layoutRoot` 的祖先链；passive、无 capture；回调只 `scheduleRefresh()` |
| visibilitychange | `handleVisibilityChange` 445-474 | 隐藏时清空快照/断开 DOM 观察器/取消刷新；恢复可见重新注册并按需刷新 |
| 测试台 `refresh_world_snapshot` | `test_stage9_2_ui.py:187-194` | 这是**合成事件**：对 `.main` `dispatchEvent(new Event('scroll'))`，不是真实页面滚动 |

停止/清理路径：`teardownAll()` 507-519、`deactivatePage()` 498-505、隐藏/关闭桌宠/geometry 关闭会取消 100ms timer、断开 RO/IO、移除 scroll/resize/visibility 监听并清空快照。

```mermaid
flowchart LR
  A["页面激活 / 路由事件"] --> S["scheduleRefresh()<br/>单次 100ms 合并定时器"]
  B["Runtime resume / feature 变化<br/>桌宠 enabled 变化"] --> SY["world.sync()"]
  SY -->|"无快照且页面可见"| S
  C["window resize"] --> S
  D["ResizeObserver<br/>layoutRoot/白名单区域"] --> S
  E["IntersectionObserver<br/>白名单区域 ratio 变化"] --> S
  F["限域 scroll<br/>layoutRoot+区域祖先链"] --> S
  G["visibilitychange 恢复"] --> S
  S --> F1["flush()<br/>读取 viewport/layoutRoot/regions<br/>contentScrollMoved"]
  F1 -->|"激活/开关/隐藏门控通过"| P["发布冻结快照<br/>revision += 1; capturedAt = now()"]
  P --> G1["getSnapshot() 供 Provider 读取"]
  H["静态页面无事件"] -.->|"不触发任何入口"| I["无新 timer / 无新快照<br/>capturedAt 停留旧值"]
```

### 2.3 页面静止时为什么没有新快照（已证实）

1. Observer 是**纯事件驱动**：除 `scheduleRefresh()` 的 100ms 合并 `setTimeout` 外，无周期定时器、无 `requestAnimationFrame`、无 `setInterval`、无 `MutationObserver`（`UIWorldObserver.ts` 源码与 8.2 报告 §7.1；8.2 core `no_global_mutation_observer_raf_interval_in_sources`/`no_persistent_timer_after_flush`）。
2. 页面静止且无路由/visibility/resize/scroll/RO/IO 变化时，没有任何事件调用 `scheduleRefresh()`；上一次 `flush()` 结束后 `refreshTimer` 为 `null`，不再有 pending 工作。
3. `getSnapshot()` 不会因时间流逝重算或刷新 `capturedAt`；它只返回最后一次发布的冻结快照（直到被拒绝门控/清空）。
4. 因此 `capturedAt` 随墙钟推进自然超过 Provider 的 `MAX_SNAPSHOT_AGE_MS`，而 `revision` 保持不变；既有真实浏览器验收在静态首页观测到快照 age 增长到 6299ms 无新目标、`/file` 5 次新加载无 world 目标（验收报告 147-150 行）。

### 2.4 `MAX_SNAPSHOT_AGE_MS=5000` 与 `SUGGESTION_TTL_MS=4000` 的完整调用链（已证实）

常量与注入：
- `UIWorldMoveSuggestion.ts:9-10`：`UIWORLD_MAX_SNAPSHOT_AGE_MS = 5000`、`UIWORLD_SUGGESTION_TTL_MS = 4000`。
- `PetRuntimeHost.ts:141-152`：Host 创建 Provider，注入：
  - `getSnapshot: () => world.getSnapshot()`
  - `isSourceEnabled: () => features.getFlag('uiWorldGeometry') === true && features.getFlag('uiWorldMove') === true`
  - `maxSnapshotAgeMs: UIWORLD_MAX_SNAPSHOT_AGE_MS`（5000）
  - `suggestionTtlMs: UIWORLD_SUGGESTION_TTL_MS`（4000）
- `PetRuntimeHost.ts:195`：`registerUIWorldMoveSuggestionProvider(worldMoveProvider)` 单槽注册；`UIWorldMoveSuggestion.ts:445-472` 的 `createUIWorldMoveConsumer()` 提供只读端口给 PetLayer。
- 历史背景：9.1 设计初值曾为 `3000/2000`（9.1 §14.2/§12 第494行、788行），9.2B 实施改为 5000/4000（实施报告 §6.1），但无真实性能标定，F-01 仍为 UNKNOWN（审计报告 F-01）；9.2B 实施报告 §6.2 第243行已把“无事件页面快照自然老化后的 T2 可用性”标为 UNKNOWN/设计限制。

```mermaid
sequenceDiagram
  participant PL as PetLayer
  participant CP as UIWorldMoveConsumer
  participant PR as UIWorldMoveSuggestionProvider
  participant H as PetRuntimeHost
  participant WO as UIWorldObserver

  Note over H,WO: Host 注入 getSnapshot()/isSourceEnabled()<br/>maxSnapshotAgeMs=5000, suggestionTtlMs=4000
  PL->>PL: scheduleNext() 本地 walk 分支（62%）<br/>或活动世界目标每帧 loop()
  PL->>CP: tryStartWorldMoveSuggestion()<br/>takeSuggestion({now,...})
  CP->>PR: takeSuggestion(request)
  PR->>PR: isSourceEnabled()? 先短路，关闭时零快照读取
  PR->>WO: getSnapshot()
  WO-->>PR: 冻结快照（可能已过期）
  PR->>PR: schema/数值检查；
  alt request.now - capturedAt > maxSnapshotAgeMs(5000)
    PR-->>CP: null（不生成建议）
  else 快照未过期且 contentArea 合法
    PR->>PR: 选点；expiresAt = min(now+4000, capturedAt+5000)
    PR-->>CP: 单目标建议
  end
  PL->>CP: validateSuggestion(mode:'start', now=finalNow)
  CP->>PR: validateSuggestion(...)
  PR->>WO: getSnapshot() 重新读取
  PR->>PR: pageEpoch/capturedAt/expiresAt/contentArea 校验
  PR-->>PL: ok / reason（snapshot-stale、suggestion-expired 等）
  PL->>PL: bounds/障碍/到达时间预算检查后 startWalk(owner='world')
  loop 执行中每帧 loop()
    PL->>PR: validateActiveWorldMove() → validateSuggestion(mode:'move')
    PR->>WO: getSnapshot()
    alt 过期/无效
      PR-->>PL: fail(reason)
      PL->>PL: cancelWorldMove(reason) → 清旧目标 → 回退 floor/idle
    else 仍有效
      PR-->>PL: ok(revision,capturedAt,revalidated)
    end
  end
```

关键计算/规则（已证实源码）：
- `takeSuggestion`：开关关闭先返回 null（第241行）；`capturedAt` 新鲜度检查 `now < capturedAt || now - capturedAt > maxAgeMs` 返回 null（249行）；`expiresAt = Math.min(now + ttlMs, snapshot.capturedAt + maxAgeMs)` 且必须 `> now`（274-275行）。所以 TTL 绝不晚于快照有效期。
- `validateSuggestion`：所有 mode 都检查 `suggestion.expiresAt <= sourceCapturedAt + maxAgeMs`（303行）、当前 `snapshot.pageEpoch`（310行）、建议自身 `now` 范围（311行）、当前快照 `capturedAt` 有效期（313-316行），以及 target 完整宠物矩形在 `contentArea + effectivePadding(≥10px)` 内（155-190、317-319行）；revision 变化在 move/revalidate 模式下允许并返回 `revalidated:true`（321-333行）。
- PetLayer 启动前额外检查：`isTargetWithinBounds`、`refreshObstacles/intersects`、到达预算 `(dist / speed) * 1000 <= expiresAt - finalNow`（680-724行），`speed = dist > 420 ? 235 : 100`；执行中每帧 `validateActiveWorldMove()`（728-752、1435-1458行）。
- 过期/失效原因排序细节：对正常由旧快照生成的建议，`expiresAt` 已被夹到 `capturedAt+5000` 且通常 `createdAt+4000`，因此墙钟先超过 `expiresAt` 时 `validateSuggestion` 第311行会先返回 `suggestion-expired`；若当前快照已过期而传入建议形状仍显示未过期（如核心测试构造当前旧快照 + 新建议），第313-316行返回 `snapshot-stale`。`takeSuggestion` 对过期快照统一返回 null，不暴露原因。这是现有代码的真实行为/测试事实（`stage9_2_core_test.js:199-204`、`209-222`、`274-280` 等）。

### 2.5 快照过期后 Provider / Consumer / PetLayer 分别如何处理（已证实）

| 层 | 行为 | 关键位置 |
|---|---|---|
| `UIWorldObserver` | 不主动感知过期；仍保存并返回最后一次快照 `getSnapshot()` 直到 lifecycle/门控清空；不会自动刷新 | `UIWorldObserver.ts:202-207、849-960` |
| `UIWorldMoveSuggestionProvider` | `takeSuggestion`：flags 关闭先短路（不读快照）；无快照/不合法/`capturedAt` 过期(>5000)/`expiresAt<=now` 返回 `null`。`validateSuggestion`：`feature-disabled`、`invalid-suggestion`、`suggestion-expired`、`snapshot-unavailable`、`page-epoch-changed`、`snapshot-stale`、`target-outside-content-area` 等安全失败；不抛错、不创建目标/定时器/rAF | `UIWorldMoveSuggestion.ts:206-212、239-334` |
| `UIWorldMoveConsumer` | `disposed` 或无 Provider：`takeSuggestion` 返回 null、`validateSuggestion` 返回 `no-provider`；Provider 抛异常捕获为 `provider-error`；不重试、不触发刷新 | `UIWorldMoveSuggestion.ts:445-472` |
| `PetLayer` 启动前 | 本地 walk 分支先调用 `tryStartWorldMoveSuggestion()`；拿不到建议/校验失败/到达预算不足 → 返回 false → 立即走原有 floor `refreshObstacles/safeTarget/startWalk` 分支（未开启/关闭/睡眠/忙碌等门卫不满足则直接不走） | `PetLayer.vue:680-725、923-935` |
| `PetLayer` 执行中 | 每帧 `validateActiveWorldMove()` 失败 → 记录 DEV `lastWorldMoveEvent`（随后被 `cancelWorldMove` 覆盖为 cancel，F-04）→ `cancelWorldMove(reason)` 清 `activeWorldMove`/`pos.target`/`targetOwner='none'`、walk/run 置 idle；若允许且无 `nextTimer` 则 `scheduleNext()`；否则 loop idle 分支补 `scheduleNext()` | `PetLayer.vue:594-606、728-752、1435-1461` |

### 2.6 过期/取消后是否还有重新请求建议的机会（已证实）

**有结构性机会，但在无事件静态页面上不会成功恢复。**
- 取消后 `scheduleNext()` 在 800-1800ms 后触发（`PetLayer.vue:870-937`）；后续本地决策若为 walk（`choosePetLocalDecision` 62%，`PetLocalRules.ts`），会再次 `tryStartWorldMoveSuggestion()`。
- 但 `scheduleNext()`/`arrived()`/动作结束/`wake()` 都不请求 Observer 刷新；Observer 无事件不会刷新；下一次 `takeSuggestion` 读取的还是旧 `capturedAt` 快照，超过 5000ms 就再次返回 null，随后又回退 floor。
- 只有出现真实外部事件（路由/页面激活、visibility 恢复、window resize、RO/IO 变化、限流范围内 scroll、geometry 关闭再开启、桌宠关闭再开启等）才会刷新快照；之后的下一次自然 walk 决策才可能成功。
- 因此问题不是“没有调度机会”，而是**调度机会拿不到新鲜快照**，且 `floor` 漫游本身也不触发快照刷新，形成“过期 → 回退 floor → floor 移动耗时 → 仍过期 → 再回退 floor”的持续停滞（源码推断 + 既有验收观测一致）。

### 2.7 为什么进入 sit / groom / sleep / floor 等非 walk 后 World 可能长期无法恢复（已证实代码 + 时间线推断）

`PetLayer.vue:870-937` 的自然调度与动作耗时：
- 下一次决策等待 `rand(800, 1800)`ms（第936行）；每次动作结束 `playAction` 的 `actionTimer` 结束后才 `setState('idle')` 并再次 `scheduleNext()`（1015-1038行）。
- 本地决策概率（`frontend/src/pet2d/ai/PetLocalRules.ts`）：walk=0.62；sit=0.16；stretch=0.11；groom=0.11。
- 动作时长：
  - `sit`：`rand(3200, 4800)`ms（930行）；
  - `stretch`：`actionDurationFor('stretch', 2333)`（932行）→ 当前 calico-cat manifest `stretch` clip `totalDurationMs=2300`、speed=1（`frontend/src/pet2d/assets/calico-cat/manifest.json`，`Pet2D.vue:582-588`），实际 2300ms；fallback 2333ms；
  - `groom`：`actionDurationFor('groom', 2600)`（934行）→ calico-cat manifest `groom` clip `totalDurationMs=2770`，实际 2770ms；fallback 2600ms；
  - 非 walk 动作本身不查询 Provider（只有本地 walk 分支调用 `tryStartWorldMoveSuggestion`，924-925行）。
- 睡眠：`scheduleNext` 的 timer 回调在 idle 时检查 `idleFor = performance.now() - pos.lastInteract`，大于 28000ms 就 `goSleep()`（878-881行），清 nextTimer/目标，状态 `sleep`（980-989行）；后续 scheduleNext timer 回调直接 `if (state.value === 'sleep') return`（876行），loop 只对 `idle` 补 scheduleNext（1459-1461行），需用户交互/wake 才恢复（961-989行）。自主动作 `recordActivity=false`，不刷新 `lastInteract`（1015-1020行）。
- 最坏/常见时间线（以快照在 `t0` 生成、`maxAge=5000ms` 计）：
  - sit 后下一个可决策点：`0.8~1.8s + 3.2~4.8s + 0.8~1.8s = 4.8~8.4s` → 多数 >5s，快照已过期；
  - stretch：`0.8~1.8 + 2.3 + 0.8~1.8 = 3.9~5.9s` → 可能过期；
  - groom：`0.8~1.8 + 2.77 + 0.8~1.8 = 4.37~6.37s` → 可能过期；
  - 若第一次 walk 尝试遇到过期快照，`tryStartWorldMoveSuggestion` 返回 null 后立即回退 floor walk（distance 可达数百至千余像素，按 100/235 px/s 可耗时数秒至十余秒），`arrived()` 再等 0.8~1.8s；这期间没有刷新事件，下一次 walk 尝试仍然过期，因而循环回退 floor，直到外部事件刷新；若期间进入 sleep，则更需用户交互唤醒。
- 结论：**机制性根因是“快照 TTL 短（5s）+ 仅事件刷新 + 本地动作/睡眠/floor 耗时”的时间不匹配，而非 Provider 校验错误。** 5000/4000 只是缓解了部分距离预算（实施报告 §6.1），没有解决静态无事件刷新缺失。

### 2.8 是否存在被忽略的事件、订阅或调度机会（已证实）

| 现有机会 | 当前使用情况/为何未刷新 | 备注 |
|---|---|---|
| PetLayer 现有 `scheduleNext()` timer（800-1800ms）与动作结束/到达 timer | 已存在且是唯一自主调度器，但目前只在 walk 分支调用 `takeSuggestion`；**不调用任何 Observer 刷新**；非 walk 动作 38% 根本不查询 Provider | 候选方案 B 的天然挂载点；若每 tick 无条件刷新会成为持续周期刷新，需要陈旧按需/冷却约束 |
| PetLayer 唯一 rAF `loop()`（运行时每帧） | 只在活动目标时校验；空闲/floor 不刷新快照 | 不得新增第二 rAF；把刷新放入每帧 rAF 相当高频轮询，不应推荐 |
| `PetLayer.onWindowResize()` | 已 `cancelWorldMove('resize')`；Observer 自己独立监听 window resize 刷新 | 不走 PetLayer 刷新接口 |
| `Host.features.subscribe → runtime.syncCapabilities → world.sync()` | 仅在 `uiWorldGeometry` 状态变化/关闭重开时重建快照；仅切换 `uiWorldMove` 时因已有 `snapshot`，`sync()` 第183行不会刷新 | 即“移动开关关闭再开”本身也不刷新旧快照；geometry 重新开启会 |
| `Host` 的 adapter enabled 订阅 | 关闭桌宠时 `world.sync()` teardown；重开时激活新快照 | 桌宠关闭期间无快照/观察器 |
| `visibilitychange` / `page:activated` / `route:changed` | 恢复/切换时刷新或清空 | 静态页面无这些事件 |
| `ResizeObserver` / `IntersectionObserver` | 只在布局根/区域尺寸或比例阈值变化时触发；无 DOM 变化则无回调 | IO 非连续滚动每帧回调，静态无变化无回调 |
| 现有限域 `scroll` 监听 | 仅 layoutRoot + 授权区域祖先链；document/window/nested 容器未覆盖 | 见 O-2 |
| `runtime:feature-changed` EventBus 事件 | Host 发出，Observer 不订阅；订阅的是 lifecycle feature sync | 可被考虑作为刷新触发，但需设计，且仅 flag 变化无法解决长期静止 |
| `Host.world` 对象 / Observer 公共方法 | Observer 仅公开 `sync/pause/dispose/getSnapshot/getRevision/getDiagnostics`；**没有公开 `requestRefresh`**，`scheduleRefresh` 是 private | 任何按需刷新方案都需要新增/扩展端口或内部注入，不能直接绕过架构 |
| 测试用 `refresh_world_snapshot()` | 对 `.main` 派发合成 scroll 事件；真实页面未滚动时也能让 Observer 刷新（因为监听器在 `.main` 上），掩盖真实滚动/老化问题 | 9.2 UI 测试使用 `Math.random=0.5`、多处合成 scroll（187-194 等）；不能替代真实浏览器滚动/静态时间流逝验证 |

---

## 3. O-2：滚动感知调查

### 3.1 当前监听目标、事件方式、合并与清理（已证实）

- **监听目标构造**（`UIWorldObserver.ts:820-844`）：
  1. 始终加入 `layoutRoot`（`findLayoutRoot` 第716-725行：先查 `[data-living-pet-world-id="layout-main-content"]`，否则 `.d-shell > .d-body > .main` / `.main`；真实布局 `DefaultLayout.vue:279` 为 `<div class="main" data-living-pet-world-id="layout-main-content" ...>`）。
  2. 对每个通过白名单/排除检查的 `approved` 区域（`collectApprovedRegions` 732-755，最多 `UIWORLD_MAX_REGIONS`，真实 `/` 仅 `home-hero-orb`，`HomeView.vue:308`），沿 `parentElement` 向上直到 `layoutRoot`，将链上节点全部加入 `targets` 去重。
  3. 对每个 target 执行 `target.addEventListener('scroll', listener, { passive: true })`（**无 capture**），回调仅做 generation 检查后调用 `handleScroll()`（595-603行），`handleScroll` 只调用 `scheduleRefresh()`。
- **数量**：`scrollListenerCount` 即 `scrollTargets.size`（232行）。真实验收中 `/` 为 6（`.main` + `.home` + 若干 hero 后代容器 + `.orb` 等祖先链）、`/file` layout-only 无 regions 仅 1（`.main`）；这与验收报告记录一致（`/file` 是 layout-only，`/` 是 whitelist，`UIWorldPolicy.ts:170-186`）。
- **节流/合并**：`scheduleRefresh()` 在 `refreshTimer !== null` 时直接返回；否则 `setTimeout(..., 100)` 单次 pending（690-705行），所有 scroll/resize/RO/IO 共享同一刷新合并窗口；`flush()` 回调时先置空 timer 再执行（700-702行）。同一个 100ms 窗口内多次 scroll 只发一次快照；`cancelRefresh()` 清除待执行 timer（707-712行）。
- **清理**：
  - `removeScrollListeners()` 663-675：逐个按保存的 listener 引用 `removeEventListener('scroll', listener, { passive: true })`，清空 `scrollTargets`/`scrollListeners`；
  - 触发位置：`detachDomObservation()` 682（被 `deactivatePage` 500、`teardownAll` 512、隐藏/visibility 455、`updateDomObservation` 771 重建、dispose 调用）；
  - `teardownAll()` 507-519：递增 `gateEpoch`、`cancelRefresh()`、移除 EventBus 订阅、visibility/resize/DOM 观察器/scroll、清快照、`eventRoutePath`、`pageActive/activeMode/routeMode/hidden`；
  - 门控：`sync()` 在 `!isRuntimeAndFeatureActive()`（geometry=false / runtime 非 running / petEnabled=false）立即 teardown；`handleRouteChanged/PageDeactivated` deactivate；隐藏时 detach 但保留 1 个 visibility 监听以恢复；`observationGeneration` 递增使旧 RO/IO/scroll/resize/timer 回调失效（源码 109-110、679、788-790、804-807、833-835、698-700；R1 报告有核对）。

```mermaid
flowchart TD
  subgraph DOC["document / window（当前 Observer 不绑定 scroll）"]
    WIN["window / document 滚动<br/>如 1280×420 文档 scrollY 0→52"]
  end
  subgraph MAIN["layoutRoot: .main（当前绑定）"]
    M["main 自身滚动<br/>当前 list scrollTargets 包含 .main"]
    subgraph REG["白名单区域祖先链（当前绑定）"]
      R1[".home / hero 容器 / ... (祖先)"]
      ORB["home-hero-orb（approved region）"]
      R1 --> ORB
    end
    subgraph NEST["其他嵌套滚动容器（当前未绑定）"]
      LIST[".file-list / table / 其他内部滚动容器<br/>不在 approved region 祖先链且非 .main"]
    end
  end
  subgraph OUTSIDE["layoutRoot 之外（当前未绑定）"]
    SIDE[".sidebar / ai-panel / 其他"]
  end
  WIN -. "无 listener → 无 scheduleRefresh" .-> X["快照 revision 不变"]
  M -->|"scroll 事件"| H["handleScroll → scheduleRefresh<br/>100ms 合并"]
  R1 -->|"scroll 事件（若该节点滚动）"| H
  ORB -->|"scroll 事件"| H
  LIST -. "无 listener（事件不冒泡且未 capture）" .-> X
  SIDE -. "无 listener" .-> X
  H --> FL["flush() → revision += 1<br/>contentScrollMoved = layoutRoot.scrollTop/Left > 0"]
```

### 3.2 为什么真实浏览器 `scrollY` 变化但 revision 不变（已证实：源码 + 既有验收证据）

- 既有验收（`STAGE9_2_BROWSER_ACCEPTANCE_REPORT.md` C1，73行）在 1280×420 视口下，通过 activity-bar 上真实滚轮使 `window.scrollY: 0→52`；`revision` 保持 9 不变、`contentScrollMoved=false`。
- 原因链：
  1. 布局根 `.main` 高度等于视口（420）且自身 `scrollHeight === clientHeight`（420），文档滚动来自 `.d-shell/.d-body/activity-bar` 的最小高度 472 > 420；滚动目标实际是 document/viewport（或这些外层容器），**不是 `.main` 自身 scrollTop**。
  2. 当前 Observer 只绑定 `layoutRoot=.main` 与授权区域祖先链；**没有** `window`/`document` 的 scroll 监听，也没有 capture 监听，因此该滚动事件不进入 `handleScroll()`，不会调用 `scheduleRefresh()`，`revision` 不增加。
  3. 即使触发 `flush()`，`contentScrollMoved` 定义只是 `layoutRoot.scrollTop > 0 || layoutRoot.scrollLeft > 0`（935-941行），读取的是 `.main` 滚动位置，不是 `window.scrollY`，因此该文档滚动仍会得到 `false`。
- 正常桌面高度（1440×900/1280×720）下真实 App `.main` 在空数据首页 `scrollHeight===clientHeight`（验收 C1），因此真实滚轮在 `.main` 上也无法产生 `.main` 滚动；UI 测试的 `refresh_world_snapshot()` 是 `.main.dispatchEvent(new Event('scroll'))` 合成事件（`test_stage9_2_ui.py:187-194`），所以既有 9.2 自动化测试无法发现真实文档/嵌套滚动未覆盖的问题。

### 3.3 `contentScrollMoved` 当前表达的确切语义（已证实）

- 定义位置：`UIWorldObserver.flush()` 第935-942行：
  - 有 `layoutRoot` 时：`contentScrollMoved = layoutRoot.scrollTop > 0 || layoutRoot.scrollLeft > 0`；
  - 无 `layoutRoot` 或异常：`false`。
- 精确语义：**当前快照生成瞬间，布局根 `.main` 是否处于非原点滚动位置（scrollTop>0 或 scrollLeft>0）的布尔值**。
- 它**不表示**：是否发生过滚动事件；滚动方向/距离/速度；`window/document` 是否滚动；任何嵌套滚动容器的滚动状态；历史滚动是否发生过（滚回 0 后为 false）；`regions` 是否移动。
- 使用范围：只在 `UIWorldSnapshot.ts` 类型/冻结和 Observer 生成；`UIWorldMoveSuggestionProvider`、PetLayer、Consumer 当前**均未读取/使用**该字段（源码 grep 仅 Observer/Snapshot/测试/文档）。因此不能把 `contentScrollMoved=false` 当作“没有发生滚动”或“布局没动”的充要条件。
- 约束：不得擅自扩展现有快照字段白名单（9.2B 准入/9.1 §11.2）；如未来需要滚动偏移/方向/元素相对位置，必须另行设计/隐私评审，不属于本轮可默认扩展项。

### 3.4 四类滚动/布局变化的当前覆盖（已证实 + 推断/UNKNOWN）

| 场景 | 当前 Observer 行为 | 结论/证据等级 |
|---|---|---|
| `window` / `document` 滚动 | 无监听（不绑定 document/window/capture）；`handleScroll` 仅在已绑定的 `.main`/区域祖先链触发。文档滚动不改变 `.main.scrollTop`，`contentScrollMoved` 仍 false | **已证实源码 + 既有验收证据**；O-2 |
| `.main` 页面容器滚动 | 绑定 `.main` 非 capture passive scroll；真实 `.main.scrollTop` 改变会触发 `handleScroll → scheduleRefresh → 100ms 合并 → revision+1`；`contentScrollMoved=true`（scrollTop>0） | **源码事实 + 合成测试已验**（8.2 core 485-508 伪造 `layout.scrollTop=120` 并 dispatch scroll；断言 5 次只 1 timer、contentScrollMoved true、rev 增）；**真实浏览器 layoutRoot 溢出滚动未验**（验收 C1 UNKNOWN，因空数据 `.main` 不可滚动） |
| 嵌套滚动容器 | 仅当该容器是当前 approved 白名单区域本身或其祖先链到 `layoutRoot` 时被直接绑定（scroll 不冒泡）；其他嵌套滚动容器（不在链上、非 `.main`）没有监听，也不通过 capture 观察。若滚动仅改变内部内容而不改变 IO 阈值（[0,0.01,1]）或 RO 观察对象尺寸，无刷新；若影响白名单区域交集阈值变化则 IO 可能触发刷新 | **源码已证实监听范围**；具体 App 嵌套容器（文件列表、表格、侧栏等）是否实际移动 approved 区域/IO 触发，**未在真实浏览器逐一验证 → UNKNOWN** |
| 滚动条出现/消失引起布局变化 | 滚动条通常改变 `layoutRoot` 或白名单区域尺寸 → `ResizeObserver` 观察 layoutRoot/approved regions 会触发 `handleResizeObserver → scheduleRefresh`；若滚动条改变视口/布局根尺寸，可能同时有 window resize 或 RO 回调。若只是在未观察的嵌套容器内部出现滚动条，不触发 Observer；document 滚动条导致 `win.innerWidth/innerHeight` 与 CSS 布局视口关系在无头/不同平台行为未测 | **RO 观察 layoutRoot/区域是源码事实**；滚动条导致的具体浏览器事件序列与 `viewport` 取值 **UNKNOWN，需真实浏览器测试**；注意 Observer 不监听 visualViewport |

### 3.5 能否在不读取文本/accessibleName/业务内容/额外 DOM 语义下感知滚动（分析）

- **可以感知“发生了滚动事件”而无需读取事件目标内容**：scroll 事件回调只需要调用 `scheduleRefresh()`，不必读取 `event.target`、文本、`accessibleName`、业务属性或事件路径；随后 `flush()` 复用现有逻辑只读取已经允许的布局根/白名单区域几何（`getBoundingClientRect`、`getComputedStyle` 的 display/visibility、布局根 `scrollTop/scrollLeft`），不新增字段/文本/业务数据。
- **限制**：若无 capture/仅监听现有节点，无法感知未绑定节点上的滚动；若使用 document/window capture，会收到更大范围（侧栏、聊天面板等）的滚动事件，虽然不读取目标内容，但会增加 `flush` 刷新次数（每次只读取现有 layoutRoot + approved 白名单，不读取其他内容）。是否允许这种**事件范围扩大**是隐私/性能边界决策，不等同于扩大几何快照字段白名单。
- **是否应使用 document 级 capture scroll？**
  - 技术上可用 document `scroll` capture（或 window scroll + layoutRoot capture）实现“一次监听覆盖 doc + 嵌套容器”，避免扫描所有 DOM；但当前 8.2 设计与实现**明文禁止/不绑定 document/window capture**（`UIWorldObserver.ts:820` 注释、8.2 报告 §7.1 168行），既有 8.2 core 测试也显式断言 `docScrollAdds===0 && winScrollAdds===0`（`pet8_2_core_test.js:488-500`）。因此**不能在本阶段直接采用**；如产品需要，必须更新设计并按单独设计阶段审批。
  - 若必须覆盖文档与嵌套滚动，优先评估**最小范围替代**：`window.addEventListener('scroll', handler, {passive:true})` 覆盖文档滚动 + `layoutRoot.addEventListener('scroll', handler, {capture:true, passive:true})` 覆盖 `.main` 内嵌套容器；不绑定 document 全局 capture、不读事件目标/路径、不扫描 DOM。仍会改变既有“无 window/capture scroll”设计与测试，且对 `scroll` 非冒泡事件的 capture 传播需真实浏览器测试（DOM 标准大部分事件有 capture 阶段，但 scroll 行为需验证，标记为推断/待测）。
- **是否需要识别嵌套滚动容器？如何避免扫描整个 DOM？**
  - 不建议通过遍历 DOM/`querySelectorAll('*')` 识别所有 overflow/scrollHeight 容器（违反“无新增全树扫描/无额外 DOM 语义读取”的隐私/性能约束，且动态容器难以维护）。
  - 可选无扫描方案：
    1. **捕获阶段单点监听**（layoutRoot capture / document capture）——无需识别容器，事件冒泡/捕获覆盖，但需设计同意 capture 范围与频率；
    2. **有限白名单容器**——仅对显式声明的少量安全容器（如已有标记的布局根/经批准的新 security marker 或既有明确契约节点）绑定，不扫描 DOM；但会漏掉未列入/未来新增容器，且新增 DOM 标记需设计/隐私评审。
  - 若只关注 T2 使用的 `contentArea`（layoutRoot 矩形），内部列表滚动一般不改 `.main` 的外框；主要风险是文档滚动/布局根尺寸变化/白名单区域几何（`regions`）。`regions` 当前 T2 不使用，但 Observer 仍输出完整快照，需按 Observer 完整性目标决定是否覆盖嵌套滚动。

### 3.6 生命周期清理保证（已证实源码 + 需新增测试覆盖项）

- 必须在下列路径清理任何新增的 scroll/window/capture 监听（当前 `removeScrollListeners` 只清 `Element` target 列表；若新增 window/document/capture 监听，应新增保存引用与移除路径，或复用统一 `scrollTargets` 但注意 `document`/`window` 不是 `Element`）：
  - `geometry=false`：`sync()` 发现 `!isRuntimeAndFeatureActive()` → `teardownAll()`；
  - 桌宠关闭：Adapter enabled 变化 → Host `syncWorldForPetState()` → `world.sync()` → `teardownAll()`（PetLayer 同步 `cancelWorldMove('pet-disabled')`）；
  - 页面隐藏：`handleVisibilityChange()` 隐藏分支 `cancelRefresh + detachDomObservation + snapshot=null`，保留 visibility 监听；
  - 路由切换/页面失活/disabled：`handleRouteChanged`/`handlePageDeactivated` → `deactivatePage()` → `detachDomObservation()` + cancel refresh + remove visibility；`handleRouteChanged` 先清旧页 DOM 观察，等 `page:activated` 重建；
  - 路由/组件卸载 / Host destroy：Runtime `destroy()` → `capability.dispose()` → `UIWorldObserver.dispose()` → `teardownAll()`（`PetRuntime.ts:101-119`、`UIWorldObserver.ts:193-197`）；PetLayer 卸载另有 R1 修复的 `petLayerMounted` 守卫与 `disposeWorldFeatureConsent`；
  - 重建：`updateDomObservation()` 在 layoutRoot/approved 集合变化时先 `detachDomObservation()` 再 setup，旧 generation 回调被丢弃。
- 若新增监听未覆盖上述任一路径，可能造成泄漏、关闭后旧回调刷新快照（类似 8.2 Gate Audit 曾发现的桌宠关闭泄漏）。新增方案必须纳入 gateEpoch/observationGeneration 隔离并增加清理/旧回调测试。

---

## 4. 方案对比

### 4.1 O-1 候选方案（A / B / C / D）

| 评估项 | A：仅现有事件刷新 | B：在 PetLayer 现有调度器中按需请求快照刷新（推荐候选，需受限设计） | C：Observer 增加一次性/受控过期刷新 | D：保留现状，等待页面事件 |
|---|---|---|---|---|
| 是否解决 O-1 | **否**；静态无事件仍永久老化 | **可解决/显著缓解**：现有调度点检测到需要时触发单次刷新，随后可在下一自然调度使用新快照；首次触发当次通常仍回退 floor，恢复有 100ms+下一调度延迟 | 若每次快照后重新武装到期刷新，会形成每 ~4-5s 周期刷新；若仅一次性不重新武装则只恢复短暂窗口，仍会再次老化 | **否**；只作为接受现状 |
| 新增 timer / rAF | 0 新增 | 设计目标 **0 新增****：只复用 PetLayer 已有 `scheduleNext`/动作 timer 触发；Observer 复用已有 `scheduleRefresh` 100ms 单一合并 timer；**不得**在 rAF 每帧请求 | **新增刷新 timer/持续定时器**（若持续武装），或需额外调度；可能增加持久 timer | 0 新增 |
| 新增 Observer | 无 | 无新增 Observer；Observer 可能需新增内部单飞/冷却/公开窄请求方法（取决于端口设计） | 无新增第三方 Observer，但 Observer 内新增定时调度状态 | 无 |
| 改变单调 revision 语义 | 否 | 仍单调递增；每次按需刷新产生新 revision/capturedAt（即使布局未变），需明确 revision 语义为“刷新发布代际”，并非仅 DOM 改动；不得回退/复用旧 revision | 是（周期性递增，即使无 DOM 变化，revision 膨胀） | 否 |
| 循环刷新风险 | 无 | 若在 rAF/每次 `validate` 或每次 `scheduleNext` 无脑调用可能形成刷新循环或每帧刷新；必须**单飞 + 陈旧判定 + 冷却/上限 + 不对刷新产生的 revision 再触发刷新**，且仅按需触发 | 重新武装 + RO/IO 回调再次 scheduleRefresh 可能形成“到期刷新→RO 初始回调→再刷新”循环/额外次数；需严格 single-flight/防重入 | 无 |
| 静态页面资源消耗 | 0（无事件零 timer） | 仅在桌宠已启用且自然调度发生、且判定需要时触发一次 100ms 合并 flush；静态无请求时无新增 timer；若桌宠睡眠/关闭/roam off 不触发；**需保证不在每次 tick 对新鲜快照刷新** | 页面静止仍每约 4-5s 刷新/读 DOM，持续低但非零 CPU/布局读取；与现有“无持续扫描/静态零 timer”设计及测试冲突 | 0 |
| 用户交互优先级 | 不变 | 不变：刷新仅读取几何，不改 PetLayer 目标/位置；PetLayer 仍是唯一调度/目标/位置权威；用户拖动/关闭/菜单仍同步取消 | 不变（但刷新可能在交互期间运行，浪费资源） | 不变 |
| 隐私白名单 | 不变 | 不变：仍只读现有 layoutRoot/approved region 几何与固定字段；无文本/aria/业务/新字段/新标记；Provider/Consumer 不读 DOM | 不变字段但增加读取频率；无文本/业务 | 不变 |
| 实施复杂度/风险 | 0 | 中：需决定刷新触发端口/归属（见下），修改 Observer 公共或 Host/Provider 注入、测试与文档；需防刷新风暴/时序竞争 | 低-中代码量但架构违背大（周期性后台刷新）；影响既有“无持续 timer/无 global scroll/静态零资源”测试与设计承诺 | 0 |
| 对现有架构约束兼容性 | 完全兼容 | **可兼容但必须单独设计**：不得让 PetLayer 直接依赖 Host/Observer/FeatureFlags；需要极窄、非通用命令总线的刷新请求端口/注入；Provider 保持不产出位置命令；不改快照字段 | **不完全兼容**：9.1/8.2/9.2B 设计明确拒绝持续轮询/额外定时器/扫描；需架构/隐私重新批准 | 完全兼容 |

**方案 B 的具体形态与注意点（设计建议，不是本阶段实施）**：
- B1（更符合只读边界，优先评估）：Host 在构造 `createUIWorldMoveSuggestionProvider` 时注入一个**窄的、无返回几何数据的 `requestSnapshotRefresh?: () => void`**；当 Provider 在 `takeSuggestion`/`validateSuggestion` 读到 `snapshot === null` 或 `now - capturedAt > maxAgeMs`（或建议过期且需要恢复）时，通知 Host 回调触发 Observer 内部单次 `scheduleRefresh()`（复用现有 100ms timer，且有单飞/建议冷却）。PetLayer 完全不需要新增 Host/Observer 依赖，Consumer Port 仍用于取建议/校验；但需明确：Provider 原本无状态/只读，新增副作用可能被认为改变 Provider 契约（外部无目标/无位置，仍只触发 Observer 读取现有白名单几何），是否接受需设计评审。另：`takeSuggestion` 只在本地 walk 分支（62%）被调用；非 walk 动作不触发，因此恢复仍依赖下一次 walk 尝试（非 walk 动作结束后）；但可解决“一旦进入 stale 后永远无法恢复”的循环，因为 stale 的 walk 尝试会触发刷新，之后 floor 回退/下一次调度可恢复（如果下一次 walk 在刷新后的 5s 内；否则再次触发刷新）。
- B2（更直接对应任务书“PetLayer 现有调度器按需重新请求”）：在 PetLayer `scheduleNext` 的自然 idle 决策边界（仅当 settings.enabled && roam && hostVisible && !reducedMotion && geometry && move && !busy && idle && !targetOwner 等门卫）调用一个极窄的刷新请求；但 PetLayer 目前不依赖 Observer/Host/FeatureFlags，需要扩展 Consumer Port 或新增独立 Port（例如新增只读/控制无关的 `requestSnapshotRefresh()`），并严格限制“只刷新过期/缺失快照，不对新鲜快照重复刷新”，否则每 0.8-1.8s 都会触发 flush，形成持续周期刷新（违反“禁止持续轮询/固定高频刷新”）。同时若每次本地决策是 sit/groom，仍会在动作前刷新一次，之后动作耗时可能再次过期；可在动作结束后/下一次决策前按需请求，但需设计节流。
- 无论 B1/B2：
  - 刷新入口必须检查 `isRuntimeAndFeatureActive()`、`pageActive`、`!hidden`、当前路由 mode 非 disabled、`uiWorldGeometry`（Observer 自身已有）且在 `refreshTimer` pending 时合并（Observer 现有 `scheduleRefresh` 已具备）；
  - 要定义最小刷新间隔/单飞/冷却，防止 `validateActiveWorldMove` 每帧失败重复触发刷新；刷新后如果仍无 layoutRoot/页面切换/失败，不陷入每帧重试；
  - 刷新仅产生新快照（revision 单调递增、capturedAt 更新），不改变 PetLayer 目标；当次 stale 校验仍应失败并先取消旧目标/回退 floor，不得用刷新出的新快照强行继续旧目标（若设计选择刷新后重试当前 move，也要先清旧状态/重新校验，需单独设计）；
  - 不能在 `takeSuggestion` 中返回旧快照上的建议；刷新是异步 100ms，当前调用仍须用现有规则返回 null/失败并回退 floor；
  - 需明确 revision 语义增量（设计文档/测试注释更新），并补 `sync()` 对旧快照的处理。

**方案 C 细节**：若在 Observer 内为每个新快照安排 `capturedAt + maxAgeMs - margin` 的单次 `setTimeout`，每次 flush 后重新武装即成为固定低频周期刷新（约每 4-5s），即使页面静止/无布局变化也读 DOM、递增 revision；若只武装一次且不重新武装，只能解决一个 5s 窗口，不能解决 O-1 长期恢复。无论哪种都不满足“不新增持续定时器/不轮询/静态零资源”的既有设计与测试承诺，且增加刷新次数与与 RO/IO 交互循环风险；**不推荐**（除非产品明确接受并修改架构，且仍建议优先 B 的按需方案）。

**方案 A/D**：二者都保持现状不改代码；A 作为“只由现有事件驱动”的原则描述，D 作为“接受 O-1 作为已知限制”的决策。优点：完全合规、零新风险、无需改测试/设计；缺点：O-1 真实浏览器经验证会阻塞静态页面 T2；若产品接受“仅在页面事件后有新快照”的语义，可作为最小方案正式记录并由人工接受。

### 4.2 O-2 滚动监听方案对比

| 评估项 | 仅监听 window/document | 仅监听现有 `.main`（现状） | 有限白名单容器 | 全局 capture scroll（document 或 layoutRoot capture + window 混合） |
|---|---|---|---|---|
| 覆盖 document/window 滚动 | **是**（window/document scroll） | 否 | 仅列入白名单的容器；若列 document/window 则可覆盖但需特殊对象处理 | **是**（document capture 或 window 监听） |
| 覆盖 `.main` 自身滚动 | 需要另绑定 `.main`（仅 window 不够） | 是（已绑定 layoutRoot） | 是（白名单含 `.main`） | 是（capture/单独绑定） |
| 覆盖嵌套滚动容器 | **否**（不覆盖 `.main` 内嵌套 list；若 document capture 才覆盖） | 仅覆盖 approved 区域祖先链；其他嵌套容器否 | 仅显式白名单内；未知/未来容器否 | **是**（document capture 全页；layoutRoot capture 覆盖 `.main` 内嵌套 + window 覆盖文档滚动） |
| 是否需扫描整个 DOM | 否 | 否 | 否（但需维护白名单/标记） | 否（单点 capture，不查 DOM） |
| 是否读取事件目标/文本/业务内容 | 否（handler 不读 event） | 否 | 否 | 否（handler 不读 event/target，只 scheduleRefresh） |
| 隐私字段白名单影响 | 不新增字段；但事件范围扩至全页滚动，刷新频率增加 | 最小；不新增 | 最小化到白名单；但可能新增 DOM 标记（需隐私评审） | 事件范围最大（所有滚动）；不新增快照字段但刷新次数可能增加；需评估是否触碰现有“不绑定 document/window capture”隐私/架构承诺 |
| 与现有设计和测试兼容 | 与“只绑定 layoutRoot/区域祖先链、不绑定 document/window capture”冲突；8.2 core 断言 doc/win scroll adds==0；需设计/测试更新 | **完全兼容**（现状） | 需要新增白名单维护/可能新标记，改测试；与“无额外 DOM 标记/不扫描”原则需审批 | **明确冲突**：注释 820、8.2 报告 §7.1、8.2 core 测试 488-500 均禁止/断言无全局 scroll；需重新设计+隐私/性能审批 |
| 对 `.main`/嵌套/文档滚动语义 | 只覆盖文档；`.main` 内嵌套需额外监听；`window.scroll` 不接收内部容器 | 现状；真实空数据 `.main` 不可滚 -> 无法演练 | 取决于列出哪些容器；漏列即失效 | 覆盖最全；但侧栏/无关面板 scroll 也触发 refresh（revision 增加、flush 白名单读取） |
| 滚动条出现/消失 | 依赖 resize/RO；window 无 scroll 事件（除非布局变化） | 依赖 RO；若只是未观察嵌套容器滚动条出现，无事件 | 同 RO/白名单 | 如果滚动条改变容器滚动区域但无 scroll 事件、且无 RO 观察，仍可能漏；需配合 RO/测试（推断/UNKNOWN） |
| 清理复杂度 | 低（1-2 个 window/doc listener；注意保存引用、隐藏/关闭/路由/卸载移除） | 低（现有 `scrollTargets`） | 中（白名单动态变更需重新同步监听） | 中（document capture 全局 listener 必须确保所有生命周期移除；`Element` 列表与 `document` 类型区分；旧回调 generation/gate 隔离） |
| 建议 | 仅在明确只需文档滚动时作为最小扩展；不覆盖嵌套 | 当前隐私/架构最优；若接受 O-2 限制则保留 | 只有产品能明确有限容器且接受白名单维护时考虑 | 若必须全量覆盖且经隐私/性能审批，优先评估**layoutRoot capture + window passive** 的收窄版；document 级 capture 不默认推荐 |

补充：`contentScrollMoved` 的语义仅在 `flush()` 时基于 `layoutRoot.scrollTop/Left` 计算（935-942行）；即使新增 document/window 滚动监听触发刷新，文档滚动后它仍可能是 `false`（因为 `.main` scrollTop=0）。因此 **O-2 修复不应通过扩展/改变 `contentScrollMoved` 字段来解释文档滚动**（保持白名单/语义不变）；如果未来需要表达文档/嵌套滚动状态，需另行设计新字段并经过隐私/白名单审批，本轮不提出扩字段。

---

## 5. 资源生命周期与隐私风险分析

### 5.1 生命周期清理矩阵

| 触发 | 现有路径（源码事实） | 新增方案的强制要求/风险 |
|---|---|---|
| `uiWorldGeometry` 关闭 | `PetRuntimeHost` features 订阅 → `runtime.syncCapabilities()` → `world.sync()` 见 `!isRuntimeAndFeatureActive()` → `teardownAll()`（148-152、507-519；Host 183-190） | 新增刷新请求/滚动监听必须经 `teardownAll` 一并清理；请求回调必须检查 active，不得在关闭后安排 100ms timer 或 flush |
| 桌宠关闭 | `PetLayer` 同步 `cancelWorldMove('pet-disabled')` + Adapter notifyEnabledChange → Host `syncWorldForPetState → world.sync → teardownAll`（Host 211-237；PetLayer 1610-1613；R1/AC 已验证资源清空） | 同上；不能在关闭后因旧 timer/旧滚动事件重新创建快照 |
| 页面隐藏 | `UIWorldObserver.handleVisibilityChange` 隐藏分支：`cancelRefresh/detachDomObservation/snapshot=null`，保留 1 个 visibility 监听（445-458） | 新增 document/window scroll/capture 监听必须在 detach 移除；隐藏期间不得因滚动刷新；恢复只重新建立一次 |
| 路由切换/页面停用 | `handleRouteChanged → deactivatePage()`（397-412）；`handlePageDeactivated`（435-443）；`page:activated` 新页面 activate（414-433） | 旧页滚动监听必须随 detach 移除，旧监听由 `observationGeneration` 失效；新页按新 route mode/白名单重建，避免旧页 DOM/监听残留 |
| route mode disabled | `sync()/route events` → `deactivatePage` + 移除 page 订阅（162-164、355-360、424-426；flush 866-871） | 不得在 disabled 路由刷新/读 DOM；仅保留 route 订阅（不保留 scroll） |
| 组件卸载 / Host 销毁 | `PetRuntime.destroy()` → `disposeCapabilities()` → `observer.dispose()` → `teardownAll()`（PetRuntime 101-119；Observer 193-197）；PetLayer onUnmounted 释放 Consumer/Consent、stopLoop/clear timers（1755+） | 所有新增 listener/timer/请求回调必须释放；R1 已有异步卸载保护（`petLayerMounted` 门控）不能被新方案破坏 |
| 观察器/区域集合重建 | `updateDomObservation` 比较 layoutRoot/approved 节点；变化时 `detachDomObservation()` → `setupDomObservation()`（757-845） | 新增监听需随重建正确去重/重建，不能重复叠加导致 scroll 多次刷新；旧 generation 回调被丢弃 |
| 刷新 pending | `scheduleRefresh` 单 timer；`cancelRefresh` 清理（690-712） | 按需刷新必须保持 single-flight；清理/关闭/隐藏时 cancel；不能新增独立定时器残留 |
| R1 卸载竞态 | `PetLayer.vue:1755-1756` 首行 `petLayerMounted=false`；`onMounted`/watchers await 后检查（1619-1629、1692-1703、1730-1752） | 若刷新请求由 PetLayer 调度器触发，必须只在已挂载/已启用/可见/合法门卫下发；卸载后旧 Promise/timer 不得再触发 |

### 5.2 隐私与边界

- **不可扩大快照字段白名单**：`UIWorldSnapshot` 仍为 8 个顶层字段（`schemaVersion/revision/pageEpoch/capturedAt/viewport/contentArea/contentScrollMoved/regions`），不得新增 `scrollTop/scrollY/scrollHeight/scroll history/DOM path` 等；9.1 §11.2、9.2B 准入清单均明确 T2 不读 `regions`、不新增采集字段/DOM 标记。
- **不得读取文本/accessibleName/业务内容**：Observer 现有 `collectApprovedRegions` 只读取显式标记的固定属性（经永久排除/taint），`measureElementRect`/`getComputedStyle` 只读取几何/display/visibility；新增刷新/滚动方案必须保持：scroll handler 不读取 `event.target`、`textContent`、`aria-*`、表单值、业务 data 等；不扫描整个 DOM；不因 document capture 读取任何无关 DOM。
- **传播边界**：快照/建议仍只存在 Observer → Provider → Consumer → PetLayer 内存单槽；不写入 EventBus/日志/console/localStorage/IndexedDB/后端/AI/Behavior/Pet2D/遥测；不增加网络请求；UIWorldMoveSuggestion 不依赖 DOM；Observer 不直接驱动移动；PetLayer 仍是唯一位置/物理/用户交互权威。
- **不新增调度器**：PetLayer `scheduleNext`/`loop` 仍是唯一自主调度/位置循环；Schemes 不得新增第二 rAF/timer 调度器/observer；方案 B 必须明确只复用现有调度时机；方案 C 的周期 timer 与既有“静态无 timer/rAF”承诺冲突。
- **开关/默认值/v1 不变**：`uiWorldGeometry`/`uiWorldMove` 默认 false 且独立；`wb-pet-feature-flags` v1 格式不改；关闭任一开关立即停止对应能力与清理；不得隐式开启另一开关；不恢复 3D；不引入 SurfaceGraph/PathPlanner/AI 世界决策/跨表面/Modal 扩大/新依赖/CI/后端。
- **性能/频率风险**：
  - 现有静态页面无事件时 Observer 无 pending timer、无 rAF、无 DOM 读取（8.2 §7.2 183行）；
  - B 按需刷新若设计不当（每次 tick/每帧 validate 调用、无陈旧判定/冷却）会造成高频 flush/布局抖动/刷新风暴；必须做频率上限与 tests；
  - C 周期 timer 会造成持续低频率 DOM 测量和 revision 增长；既有 `no_persistent_timer_after_flush` 测试/设计承诺会受影响；
  - O-2 capture scroll 在连续滚动时经 100ms trailing coalesce 有界，但无关区域滚动会触发额外 flush；需要 benchmark/真实浏览器验证无长任务、无布局抖动；不读文本不等于无性能成本。
- **F-01 参数**：本调查不改变 5000/4000 结论；它们仍缺真实标定（UNKNOWN），且 O-1 证明 TTL/动作时长不匹配；不要在未设计/未测前单独调整常量或宣称解决。

---

## 6. 推荐的最小解决方案

### 6.1 结论性推荐（分两档，明确不实施）

**当前阶段（R2）不提出代码实施；仅给出决策建议：**

1. **若产品可接受“静态无事件页面 world 自主移动会自然停发，只在布局事件后恢复”**：
   - **推荐最小方案 = D/A（保留现状、零代码改动）**；
   - 将 O-1/O-2 明确记录为已知设计限制/后续专项，并在人工验收/归档文档中签署接受；这是当前唯一完全满足所有架构约束、零新增资源/隐私风险的最小方案。
2. **若产品要求解决 O-1（静态页面长时间可恢复 world 移动）**：
   - **推荐最小候选 = 方案 B 的受限按需刷新版本（B-lite）**，而不是 C 的定期刷新：
     - **复用** PetLayer 现有 `scheduleNext()`/动作/校验时机（不新增 timer/rAF/Observer 调度器）；
     - Observer 仅暴露/接收受控的**单次刷新请求**，内部仍复用现有 100ms `scheduleRefresh()` 合并、`refreshTimer` 单飞、`gateEpoch/observationGeneration` 守卫；
     - **仅当快照缺失或已超过阈值/失效时刷新**（不得每 tick/每帧刷新新鲜快照；必须有冷却/频率上限/防止 refresh → RO/IO → 再 refresh 的自循环）；
     - 刷新后仍按现行规则：当次过期/失效先取消旧目标并回退 floor/idle，下一次自然调度再取新建议；不得用刷新结果强行延续旧目标；
     - 接口保持极窄、无通用命令总线：优先采用 Host/Provider 内部注入窄回调（PetLayer 不直接依赖 Host/Observer/FeatureFlags，保持只读 Consumer Port），或如果任务书允许扩展 Consumer Port，再评估新增无几何返回的刷新请求方法；该选择必须经设计与依赖边界审批；
     - 不修改快照字段/白名单、不读文本/业务、不把快照交给 AI/Behavior/日志/持久化；revision 保持单调（注明按需刷新产生的 revision 也是发布代际）；更新 8.2/9.1 语义与测试期望。
   - **不推荐 C**（Observer 周期/定时过期刷新会演变为持续低频率轮询/新增定时器，违背既有设计约束；若只做一次不重武装又无法长期解决）；**不建议直接在 rAF 每帧刷新**（高频轮询/第二调度器风险）。
3. **O-2 的最小建议**：
   - 若 T2 只依赖 `.main` 的 `contentArea`，且产品接受短视口 document 滚动/嵌套容器为已知边界：**保持现状（仅 `.main` + approved 区域祖先链）**，把 O-2 列为 UNKNOWN/后续专项，避免扩大全局滚动事件范围。
   - 若必须补齐 O-2：**最小可接受候选为受限事件覆盖方案**：`window` 被动 scroll（覆盖 document 滚动）+ `layoutRoot` 被动 capture scroll（覆盖 `.main` 内嵌滚动容器），或经隐私/性能评审的 document capture；**不读取 event target/文本/业务，不新增 DOM 标记/字段，不扫描整个 DOM**。这**不是**默认推荐立即实施；因为与 8.2 明文“无 document/window capture、无全局 scroll”及既有测试冲突，须单独设计与审批。若只能接受现状，保留 D/A 的 `.main` 限域方案。
   - 不建议通过识别/遍历所有嵌套滚动容器实现；如必须有限白名单，仅使用明确批准的少量容器，且接受维护成本与漏检风险。

### 6.2 O-1 方案 B-lite 的最小接受形态（供后续设计参考，不实施）

```mermaid
flowchart LR
  T["PetLayer 现有自然调度/校验时机"] -->|"仅在需要时<br/>不新增 timer/rAF"| RQ["极窄刷新请求<br/>（单飞/陈旧判定/冷却）"]
  RQ --> O["UIWorldObserver 现有 scheduleRefresh<br/>复用 100ms 合并"]
  O --> F["flush() 现有白名单几何<br/>revision+=1,capturedAt=now"]
  F --> S["下一自然调度取新建议"]
  T -->|"当次仍是旧快照"| B["按现有规则取消/回退 floor"]
  N["静态页面无请求时无新增资源"] -.-> O
```

（上图为方案示意，不是本轮修改。）

---

## 7. 需要新增的测试场景（后续实施阶段，不属于本轮）

### 7.1 O-1 / 刷新语义测试

1. **静态无事件 aging 基线**：使用可控时钟/假定时器验证：`capturedAt` 超过 `maxSnapshotAgeMs` 后 `takeSuggestion` 返回 null、`validateSuggestion` 对 start/move/revalidate 返回对应过期原因（`snapshot-stale`/`suggestion-expired` 的准确顺序）；`revision` 不因时间流逝改变；无 pending timer/rAF/observer。
2. **非 walk 动作 aging 矩阵**：分别固定 `Math.random` 触发 sit / stretch / groom 以及 floor walk / sleep，推进假时钟验证当前 O-1 失败路径（动作耗时 + 定时器 >5s 后 stale），并验证若采用 B-lite：只在约定的按需时机触发单次刷新、刷新后下一次自然调度可成功、刷新后旧目标不复活、先清旧目标再回退 floor。
3. **刷新频率/单飞/冷却/防循环**：连续多个 stale `takeSuggestion`/`validateSuggestion`（含 rAF 每帧场景）、同时 RO/IO 回调，验证最多一个 pending refresh、刷新次数有上界、无同一 tick 重试/刷新风暴、刷新产生的新 revision 不会自触发循环。
4. **生命周期门控**：geometry 关闭、move 关闭、桌宠关闭、`settings.roam=false`、`document.hidden`、路由 disabled、路由切换、PetLayer 卸载/Host destroy 时按需刷新不得触发/清理 timer/listener/Provider 调用（含 R1 卸载竞态回归保留）。
5. **开关/权限**：仅开启 `uiWorldGeometry`（move=false）刷新流程不请求 world 建议；仅 move（geometry=false）Observer 不激活、不读快照（Provider source 短路）；move 标志 off/on 对旧快照的处理明确并测试（当前 `sync()` 不刷新已存在快照的行为需写成断言或按设计变更修正）。
6. **真实浏览器验收（不能用 mock scroll/time）**：真实静态首页双开、真实等待/动作后观察是否恢复；记录刷新次数、DOM 读取/长任务、无新增 listener/timer；真实用户拖动/菜单/关闭优先级不变。
7. **性能/资源**：对 B-lite 请求频率建立上限与基准（如无新增持续资源、Observer 仍单 timer、静态空闲无 timer）；C 方案如被选中也必须测试持续 timer/资源（但本报告不推荐 C）。

### 7.2 O-2 / 滚动测试

1. **真实 document/window 滚动**：制造真实文档溢出页面（或真实短视口），真实滚轮/滚动改变 `window.scrollY`；验证若启用扩展监听后 `revision` 增加、`contentArea` 更新（取现有字段）、world 目标重校验/取消/边界正确；不得只对 `.main` dispatch 合成 scroll。
2. **真实 `.main` 滚动**：在真实溢出内容/测试 fixture 上滚动 layoutRoot；验证 `contentScrollMoved` 仅在 layoutRoot.scrollTop/Left>0 时为 true、revision/regions 更新、100ms 合并计数；当前 core 仅合成 dispatch，需补真实布局溢出验证。
3. **嵌套滚动容器**：在 `.main` 内嵌套可滚动容器（含/不含 approved region 祖先链），验证当前未绑定行为与候选 capture/白名单方案的实际覆盖；确认不扫描 DOM、不读取文本/aria/业务属性；无关侧栏/面板滚动是否触发额外刷新及频率上限。
4. **滚动条出现/消失**：动态改变内容高度使 layoutRoot/容器出现/消失滚动条，验证 RO/window resize 是否触发刷新、viewport/contentArea 值、无新字段；document 滚动条场景验证。
5. **清理与旧回调**：geometry 关闭/桌宠关闭/隐藏/路由切换/disabled/unmount/Host destroy 后继续触发真实/合成 scroll/resize/RO/IO，断言 0 snapshot 变化、0 revision 增加、0 timer、0 listener、旧 generation 回调无效；若新增 window/document/capture 监听，逐一断言移除和重复启停无重复绑定。
6. **隐私/字段不变**：快照字段集合仍精确为 8 个；无文本/业务哨兵进入快照/日志/存储/AI/Behavior/EventBus；scroll handler 不读 `event.target`/文本；不新增 DOM 标记/白名单（除非另有设计批准）。
7. **真实 App 回归**：保留既有 8.2/8.2-R1/9.2/9.2B-R1 全部断言；如改变“无 document/window scroll”预期，必须显式更新设计/测试而非弱化；同步补真实浏览器验收报告更新。

---

## 8. 已证实 / 推断 / UNKNOWN 区分

### 8.1 已证实（源码事实或既有记录）

- `capturedAt`/`revision`/`pageEpoch` 更新条件与快照字段定义（`UIWorldObserver.ts`、`UIWorldSnapshot.ts`）。
- Observer 事件触发集合、100ms 合并、`refreshTimer` 单飞/清理、RO/IO/scroll/resize/visibility/EventBus 生命周期；当前仅绑定 `.main` 与 approved 区域祖先链，无 document/window/capture scroll、无 MutationObserver/rAF/持续轮询。
- `contentScrollMoved` 仅表示 `layoutRoot.scrollTop>0 || scrollLeft>0`，当前未被 Provider/PetLayer 使用。
- 5000/4000 常量来源、Host 注入链、Provider `takeSuggestion`/`validateSuggestion` 过期/TTL/到达预算/取消回退、PetLayer `scheduleNext` 800-1800ms、动作时长（sit 3200-4800；calico stretch clip 2300；groom clip 2770）、sleep 28000ms、非 walk 不调用 Provider、floor 回退不刷新快照（源码静态核查）。
- 既有真实浏览器验收：静态首页/`/file` 出现 O-1 现象；1280×420 document scrollY 0→52 而 revision 不变、`contentScrollMoved=false`；`.main` 不可滚动导致真实滚动场景 UNKNOWN（引用既有验收报告，本轮未复跑）。
- 既有自动化测试覆盖：8.2 core 合成 scroll/无全局 scroll/清理；9.2 UI 使用 `Math.random=0.5` 与 `dispatchEvent(new Event('scroll'))`；9.2 core 使用合成快照/注入时钟验证过期/TTL。
- 本轮未执行测试/构建，亦未修改源码/测试/配置/依赖/既有文档。

### 8.2 推断（基于源码/既有观测的合理结论，仍需后续实测/设计确认）

- 动作/floor walk/sleep 组合可使静态页面在首个快照过期后长期无法恢复（时间线计算与既有验收表现一致）。
- 当前无事件页面在最后一次事件后约 5s 内没有新快照，且 `revision` 保持不变；`sync()` 对已存在旧快照不刷新。
- 若采用 B-lite，只在 stale 时按需单次刷新可打破“永久 stale”循环，但首次 stale 尝试仍回退 floor，恢复有延迟且依赖下一次自然 walk 机会；非 walk/sleep 仍会延迟或阻止恢复。
- `ResizeObserver` 初始回调/布局重建可能使激活后 revision 连续增加（既有 UI 观测 rev 2/4 与源码 setup 行为一致）。
- layoutRoot/区域 capture 监听在浏览器中可捕获后代非冒泡 scroll 事件（需浏览器验证）；`window` scroll 可捕获文档滚动。
- 无障碍滚动条出现/消失通常引起 layoutRoot/区域尺寸变化并被 RO 捕获（需真实浏览器/跨平台验证）。

### 8.3 UNKNOWN（本轮无法证实/未执行）

- 现有 App 真实长内容/嵌套滚动容器（文件列表、表格、侧栏等）的具体滚动事件、是否移动 authorized regions、IO 阈值行为与性能；本轮未在浏览器重测。
- 浏览器对 `document`/`layoutRoot` capture scroll 的精确事件传播、触发频率、对无关滚动的事件开销、跨浏览器/无头差异（需真实浏览器测试）。
- `stretch`/`groom` 在其他角色 manifest 下的实际 clip 时长（本报告只读 calico-cat manifest；fallback 值见代码；不同角色可能不同）。
- 真实用户会话中动作/睡眠/交互分布、O-1 发生频率与 UX 严重性（既有验收仅合成/有限轮次；无真实用户统计）。
- B-lite 接口形态在现有“PetLayer 只依赖只读 Consumer/PetLayer 不依赖 Host/Observer/Provider 无状态”契约下的最终批准形式；任何实现前需设计评审。
- 新增刷新/滚动方案对真实浏览器布局性能/长任务/内存/耗电的量化预算（F-01 参数同样 UNKNOWN，未做微基准/长跑）。
- `contentScrollMoved` 在文档/嵌套滚动下是否需要独立语义（本轮不扩展；后续设计需确认是否接受仍只看 layoutRoot）。
- 实际人工桌面浏览器、pinch zoom/CSS transform/F-05 仍 UNKNOWN（沿用审计/验收报告）。

---

## 9. 是否需要单独设计阶段及其准入条件

### 9.1 结论

- **需要。** 如果后续决定处理 O-1（B-lite 刷新机制）或 O-2（document/window/嵌套滚动感知的监听扩展），都必须先进入**单独设计阶段（建议作为 9.2B-R3 或独立设计评审）**，不得以调查结论直接实施。
- 原因：
  1. O-1 涉及 Observer/Provider/Consumer 契约、刷新触发归属、revision/capturedAt 语义、生命周期清理与资源/性能边界；9.1/8.2 原设计明确要求无持续轮询/额外定时器、无事件页面老化属于 UNKNOWN，任何“按需刷新”需重新定契约；
  2. O-2 涉及现有 8.2 明文约束“不绑定 document/window scroll、无 capture/全局 scroll”，以及既有测试断言 `docScrollAdds=0/winScrollAdds=0`；新增 capture/window 监听属于架构/隐私边界变更；
  3. 两项都可能改变 `revision` 生成频率/能力语义、资源消耗与测试基线，且 F-01 参数尚未实测标定；
  4. 当前 9.2B 白名单禁止修改 `UIWorldObserver.ts`/`UIWorldSnapshot.ts`/`UIWorldPolicy.ts` 等（准入清单 573行），必须重新授权文件范围。
- 如果人工决定**接受现状（D/A）**，则**不需要**单独设计阶段/代码阶段；只需在验收/归档文档中明确记录 O-1/O-2 为已知限制/UNKNOWN，并维持开关默认关闭和用户知情；F-01 继续按后续专项验证处理。

### 9.2 单独设计阶段的准入条件（建议清单）

**A. 产品/范围决策（先决条件）**
1. 明确是否需要“静态无事件页面长时间持续 world 自主移动恢复”的产品需求（若否，选 D/A 并接受限制；若是，批准 B-lite 研究/设计范围）。
2. 明确 O-2 需要覆盖的范围：仅 `.main` 自身滚动、仅 document/window 滚动、还是包含 `.main` 内嵌套容器及滚动条变化；明确超出范围项与已知限制。
3. 明确不改快照字段白名单、不读取文本/accessibleName/业务内容、不新增 DOM 标记，且保持双开关默认/v1/无 3D/AI/依赖/CI/后端。

**B. 接口与生命周期契约**
4. 明确按需刷新的触发归属与接口边界：优先 Host/Provider 内部窄刷新回调或经批准的极窄 Port；禁止 PetLayer 直接 import/依赖 Host/Observer/FeatureFlags；禁止通用命令总线/多消费者/Provider 暴露位置控制；保证 PetLayer 仍是唯一调度/位置/交互权威。
5. 明确 single-flight、100ms 合并复用、陈旧判定阈值、冷却/最小刷新间隔、刷新次数上限、防 refresh↔RO/IO 自循环；禁止持续轮询/高频刷新/第二 rAF/second observer；明确静态无事件状态下的资源上界。
6. 明确 revision/capturedAt 语义更新（按需刷新导致 revision 单调递增；不改 `pageEpoch` 语义；capturedAt 仅在成功 flush 更新）、过期/取消/floor 回退顺序不变；更新 9.1 §14.2、8.2 设计/实施记录与测试预期。
7. 明确全部清理路径（geometry 关闭、桌宠关闭、页面隐藏、路由 disabled/切换、pageEpoch、PetLayer 卸载、Host destroy、观察器重建）及旧回调隔离（gateEpoch/observationGeneration），纳入准入测试。

**C. O-2 专项设计条件（若做）**
8. 选定并论证监听方案（保留 `.main` 限域 vs `window`+`layoutRoot` capture vs document capture vs 有限白名单）；未获隐私/性能批准前不得使用 document/全局 capture；不得 DOM 全树扫描/识别所有滚动容器；明确 `contentScrollMoved` 保持现有语义（或另立字段设计并重新审批，本轮不扩字段）。
9. 明确事件范围扩大带来的无关滚动刷新频率/性能评估；真实浏览器验证 capture 行为、滚动条/RO 交互、清理/重复绑定；更新 8.2 core 中“无 document/window scroll”断言与设计说明（经评审后），不得静默弱化旧断言。

**D. 测试/性能/隐私/验收证据**
10. 提交测试方案（覆盖本报告 §7 全部场景，含真实浏览器 document/nested 滚动、静态 aging/动作/睡眠、B-lite 单飞/冷却/清理、隐私哨兵、字段集合不变、频率上界、无 timer/rAF/observer 泄漏）。
11. 提交性能预算与实测：refresh 次数上限、每 flush 读取量、长任务/帧率/CPU/内存/静态空闲资源；F-01 的 5000/4000 需真实测量或恢复设计批准值并记录决策（不得仅凭合成测试关闭）。
12. 提交隐私/安全评审结论（无新字段/文本/业务读取，无几何进入 AI/Behavior/EventBus/日志/存储/遥测；无新增依赖/后端/AI/3D/跨表面；白名单文件授权更新）。
13. 明确验收/回滚与人工签署：独立设计报告审批通过后才能实施；实施后再走测试/真实浏览器验收/审计更新，未获批准前不修改任何源码/测试/配置。

---

## 10. 结论摘要

1. **O-1 根因已证实**：`UIWorldObserver` 是纯事件驱动，`scheduleRefresh()` 只有 100ms 合并 `setTimeout`，无周期刷新/rAF/轮询；快照仅在 `flush()` 成功时更新 `capturedAt` 和递增 `revision`；静态页面无事件后快照自然过期，`takeSuggestion` 读旧 `capturedAt`（>5000ms）永久返回 null，PetLayer 回退 floor；现有 `scheduleNext` 的非 walk 动作（sit/stretch/groom 耗时约 2.3-4.8s）叠加 0.8-1.8s 等待常跨越 5s 窗口，floor 漫游/sleep 进一步使恢复机会消失，且现有自然调度/Provider/Consumer 均没有刷新快照的入口。
2. **O-2 根因已证实**：当前 scroll 仅绑定 `layoutRoot`（`.main`）及 approved 区域祖先链，passive、非 capture、无 document/window 监听；document scroll 不改变 `.main.scrollTop` 且不触发监听；`contentScrollMoved` 仅表示 `layoutRoot.scrollTop/Left > 0` 的当前布尔值，不表达 document/nested 滚动事件；真实空数据下 `.main` 不可滚导致既有真实滚动场景无法演练，UI 测试依赖合成 `.main` scroll。
3. **方案建议**：O-1 若需解决，推荐 **B 的受限按需单次刷新（复用现有 PetLayer 调度与 Observer 100ms 合并，带单飞/陈旧判定/冷却，不新增 timer/rAF/Observer/轮询）**；若接受现状，**D/A 零改动**是当前最小合规方案；不推荐 C 周期刷新或 rAF 轮询。O-2 若 T2 只依赖 `.main` contentArea，维持现状是隐私/架构最小方案；若必须补齐，优先评估 `window` 被动 scroll + `layoutRoot` capture（或经审批的 document capture）而非 DOM 扫描，且不得扩字段。
4. **需要单独设计阶段**：任何 O-1 B-lite 或 O-2 监听扩展都必须走独立设计/审批，满足 §9.2 准入条件（契约/频率/生命周期/revision 语义/隐私/性能实测/测试与验收方案），本报告不实施、不修复、不新增测试、不运行测试/构建。

---

本报告为阶段 9.2B-R2 唯一新增文件；未修改任何源码、测试、配置、依赖、Makefile 或既有文档，未执行测试/构建，未提交/推送/部署。调查完成，等待人工审核与下一步授权。
