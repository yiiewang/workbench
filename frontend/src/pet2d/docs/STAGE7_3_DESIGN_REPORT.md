# Living Pet 阶段 7.3 设计报告：事件理解与行为决策架构

> 日期：2026-12-16  
> 状态：**仅代码调查、架构设计与实施规划，不实施代码**；本阶段仅新增本设计报告，未修改任何业务代码、现有架构文档、`PetLayer.vue` / `Pet2D.vue`、`PetAIController` / `PetIntentExecutor`、EventBus 已有事件定义、`ActivityObserver` / `BusinessBridge` / `FeatureFlags`、Go / SQLite / AI API、依赖或素材；未执行 Git commit、push、部署。  
> 基线：阶段 7.1、7.2 及阶段 6 均已正式通过；依据：
> - `docs/LIVING_PET_ARCHITECTURE_V2.md`
> - `frontend/src/pet2d/docs/STAGE7_RUNTIME_REPORT.md`
> - `frontend/src/pet2d/docs/STAGE7_2_DESIGN_REPORT.md`
> - `frontend/src/pet2d/docs/STAGE7_2_IMPLEMENTATION_REPORT.md`
> - 当前代码实际实现（本文所有 `文件:行号` 均来自本次调查）  
>  
> **标注约定**：
> - **【代码调查】**：仅描述当前代码已存在的事实、条件、局限或冲突，不代表建议。
> - **【设计建议】**：阶段 7.3 提出的新架构/新接口/新策略，尚未批准、尚未实现。
> - **【待确认】**：需要用户/ChatGPT 审核拍板的架构决策。
> - **【代码调查 + 设计建议】**：先陈述现状，再给出对应设计建议。

---

## 1. 现有代码和模块调查结果

### 1.1 运行时与事件总线【代码调查】

| 模块 | 实际实现事实 | 对行为决策层的直接约束 |
|---|---|---|
| `PetEventBus`（`frontend/src/platform/events/bus.ts:138-207`） | 同步、纯内存、类型化；`on/off/emit/clear/listenerCount`；同一事件同一 handler 去重；遍历快照；监听器异常被 catch 隔离；`emit` 前按 `PAYLOAD_KEYS` 精确字段白名单校验（`bus.ts:12-136`）；无事件 ID/信封、无历史 ring、无队列、无去重窗口、无行为订阅者 | 行为决策层不能假设总线提供历史回放、投递顺序保证、事件 ID 或自动去重；只能消费当前 15 类事件的同步回调；必须自行做语义去重/冷却与有界上下文 |
| `PetRuntime`（`frontend/src/living-pet/runtime/PetRuntime.ts`） | `start` 设置 running → 启动 RouteObserver → 发 `runtime:started` → `syncCapabilities()`（`:49-65`）；`pause` 设置 paused → Adapter `pause` → 能力 `pause` → 发 `runtime:paused`（`:80-86`）；`resume` 设置 running → Adapter `resume` → 发 `runtime:resumed` → `syncCapabilities()`（`:89-95`）；`destroy` 停止 RouteObserver → 必要时 Adapter `resume` → 能力 `dispose` → 条件发 `runtime:destroyed` → `events.clear()`（`:101-119`）；幂等 + 单活跃实例 | `runtime:started/resumed` 后能力模块可能立刻发 `user:activity` 等事件；`pause` 事件晚于能力清理；`destroyed` 后事件监听器会被清空；行为层必须把这四个事件当作生命周期/清理信号，不可误当用户行为 |
| `PetRuntimeHost`（`frontend/src/living-pet/runtime/PetRuntimeHost.ts:44-106`） | 单例创建 EventBus、FeatureFlags、RouteObserver、ActivityObserver、BusinessBridge；FeatureFlags 变更时**先**发 `runtime:feature-changed`（`:82-86`），**再** `syncCapabilities()`（`:87`）；销毁时取消 FeatureFlags 订阅、`runtime.destroy()` | 行为层作为新能力接入时应遵循同一生命周期/开关模式；`runtime:feature-changed` 与其引发的 `user:activity` 有固定先后关系，但不代表用户刚操作 |
| `FeatureFlags`（`frontend/src/living-pet/runtime/FeatureFlags.ts:7-24, 62-155`） | 独立键 `wb-pet-feature-flags` v1；当前仅 `activity=false`、`businessEvents=false`；同值不通知；读取失败/损坏/版本不兼容全关；仅布尔偏好 | 当前**没有** `behaviorPolicy` 或事件入 AI 上下文的开关；7.3 若新增行为能力必须新增独立默认关闭开关，不能自动打开 `activity/businessEvents`，也不能把开关作为业务授权 |
| `RouteObserver` + `KeepAlivePageBoundary`（`frontend/src/living-pet/awareness/RouteObserver.ts`、`KeepAlivePageBoundary.ts`） | 路由事件只在安全模板（`routeName/routePath`）变化时发布，同模板/纯 query 不重复（`RouteObserver.ts:95-115`）；不读取/输出 query、params 实际值（`:31-59`）；页面事件由 KeepAlive 边界 `onMounted/onActivated` 去重、`onDeactivated/onBeforeUnmount` 去重后转发（`KeepAlivePageBoundary.ts:57-82`）；`pageId = routeName ?? routePath`（`RouteObserver.ts:62-64`）；无 `page:unmounted`、无页面 title、无 `cached` 标记 | 路由/页面事件不能表达“页面真实首次加载 vs KeepAlive 激活 vs 布局卸载”的完整区别（正常 KeepAlive 切页为 deactivated/activated；真正卸载走 beforeUnmount）；动态参数/同模板切页不会产生新路由/页面事件；行为决策层不应假设每次切页都有成对且严格有序的事件 |
| `ActivityObserver`（`frontend/src/living-pet/awareness/ActivityObserver.ts`） | 三态 `inactive/active/idle`；默认 `idleAfterMs=60000`、`activityEmitIntervalMs=5000`；监听 `pointerdown/keydown/wheel/scroll/touchstart/focusin/visibilitychange`（`:341-369`），全 passive；不读键值/坐标/target/输入框；`user:activity` 在进入 active、5s 节流样本与 visibility 恢复时产生（`:189-217, 402-425, 472-478`）；`user:idle` 仅在 active→idle 边沿一次（`:427-445`）；`user:returned` 在 idle 后有效活动或隐藏前 idle/离开超阈值恢复时产生（`:401-423`）；功能关闭/Runtime pause/不合格路由（`/login`、`/s`、`/m`、`/__unmatched__`）或隐藏时进入 inactive，不产生“inactive 事件” | ① 不存在 `user:inactive` / 文档隐藏事件，行为层无法从事件流精确判断隐藏/失活，只能依赖合格路由/生命周期事件以及消费时宿主快照；② `user:activity` 可能由 runtime resume、开关开启、页面恢复等触发，不一定是用户刚输入；③ 60s `user:idle` 晚于 PetLayer 本地约 28s 睡眠，`user:idle` 到达时桌宠通常已在 sleep；④ 每次输入不会都发事件（5s 节流）；⑤ 不可把 `user:returned` 当强制唤醒信号 |
| `BusinessBridge` + 平台业务桥（`frontend/src/living-pet/awareness/BusinessBridge.ts`、`frontend/src/platform/events/business.ts`、`frontend/src/lib/common.ts`） | 仅 `job.run`：`POST /api/jobs/:id/run` 精确模板（`business.ts:37-75`）；每次白名单请求由 `apiCall` 发 `business:action-started`（调用开始前）与终态 `succeeded/failed`（`:97-124, 137-190`）；`requestId` 单调 `biz-<n>`；失败分类固定 `network/timeout/server/unknown`；不传 body/headers/query/URL/原始错误；UI 信号仅 `workbench:ai-open`/`aijobs:changed` 且必须无 detail，映射固定 `ai-panel-opened`/`ai-jobs-changed`（`BusinessBridge.ts:195-245`）；无生产者侧去重/合并；`businessEvents` 开启且合格路由/运行中才挂接 | 业务事件是低语义元数据：不知道任务名称/内容、文件、用户意图；`started` 与终态可能并发交错（多请求 requestId 不同）；`started` 不表示成功；失败只有粗分类；`business:ui-signal` 可被重复派发且无 detail；不能把业务事件直接映射为夸张动作/气泡/通知/工具调用/AI 问答 |
| `PetLayer.vue`（唯一行为/物理/交互/位置宿主） | `PetState` 16 状态、`PetMood` 5 值；唯一自主调度器 `scheduleNext()`（`:621-668`）：空闲窗口随机 800–1800ms，先检查启用/可见/拖拽/隐藏/睡眠/非 idle，`idleFor > 28000ms` 进入 `goSleep()`（`:629-632`）；`!roam || reduceMotion` 只原地待机循环；`settings.aiEnabled` 时先调用 `aiController.nextAutonomousIntent(getAIHostSnapshot())` 并经 `petAIExecutor.execute()` 执行，成功则 `notifyIntentExecuted` 并 return（`:642-654`）；否则原本地随机规则 62% walk / 16% sit / 11% stretch / 11% groom（`:655-666`）；直接交互（点击/双击/拖拽/抛掷/右键菜单/唤醒/一次性动作）在事件处理器内立即执行；`canExecutePetIntent` 门卫要求 `settings.enabled && settings.aiEnabled`、`isHostEligibleForPetAI`、`roam && !reduceMotion`、`!dragging && !menuOpen && !busy`、`state==='idle' && !pos.target`（`:238-308`）；`scheduleNext/playAction/touch/goSleep` 均检查 `busy/dragging`（`:708-765`） | ① 最终状态源/执行权在 PetLayer，行为层不得直接 `setState/playAction/startWalk`；② 现有本地睡眠 28s 是强约束，不能被 AI/事件建议覆盖或唤醒；③ 现有 AI 意图执行门卫依赖 `settings.aiEnabled`，事件驱动的本地建议若 AI 关闭时也要生效，未来需要经过评审的最小执行通道扩展，不能直接复用当前门禁而悄悄修改 AI 语义；④ 没有 `pet.interaction` 事件广播给 EventBus，行为层无法从事件流知道菜单/拖拽/忙碌，只能依赖消费时宿主只读快照门卫；⑤ 本地规则随机概率与睡眠节奏属于第六阶段已验收行为，不得改变 |
| `PetAIController`（`frontend/src/pet2d/ai/PetAIController.ts`） | `DEFAULT_PET_AI_CONFIG`：常规间隔 3–5min、最小请求间隔 60s、交互 debounce 3s、超时 4s、缓存 2min、显眼动作冷却 5min、失败退避 30/60/120/300s（`:33-45`）；`nextAutonomousIntent(snapshot)` 仅由 `scheduleNext()` 调用：先消费未消费且未过期的缓存意图（检查 conspicuous 冷却），否则 `maybeStartThink()` 异步发起单请求（`:204-236, 379-401`）；单 `inFlight`、4s 超时、上下文字典缓存 key、失败退避；`notifyInteraction(kind)` 会 bump contextVersion、取消在途、清缓存、设置交互 debounce 思考（`:239-250`）；`invalidateContext` 取消并丢弃意图且不安排新请求（`:252-261`）；`suspend/resume` 清缓存/取消并安排恢复 debounce（`:263-292`）；`notifyIntentExecuted` 仅在真正执行成功后更新情绪/显眼冷却/统计（`:294-302`）；`emotion`/`lastUserEvent`/`interactionCount` 为内部状态；通过 `PetContext` 生成严格上下文（`PetContext.ts:8-50, 77-105`） | ① 现有 AI 只响应 PetLayer 交互通知与 `scheduleNext()` 空闲窗口，**没有订阅 EventBus**；② 事件若调用 `notifyInteraction/invalidateContext` 会额外触发/取消 AI 请求、清缓存，必须禁止；③ AI 上下文当前只有 `character/state/environment/interaction` 固定字段，`interaction.lastEvent` 是 PetLayer 交互/打断原因，`state.idleBucket` 基于 PetLayer `pos.lastInteract` 而非 ActivityObserver 空闲；④ 避免事件频繁触发 AI 的天然机制已存在（60s 最小间隔/缓存/退避/单请求锁），事件层不得绕过 |
| `PetIntent` / `PetIntentExecutor` / `PetLocalRules`（`frontend/src/pet2d/ai/`） | AI 输出只允许 `idle/look/walk/run/sit/groom/stretch/paw/jump`；明确禁止 `drag/thrown/touch/puff/pounce/sleep`（`PetIntent.ts:5-27`）；要求固定 5 字段 `action/reason/priority/duration/interruptible`，未知字段拒绝，reason ≤120、duration 400–10000ms、响应 ≤2048 字符（`:31-45, 89-135`）；`PetIntentExecutor` 再次校验动作白名单，调用宿主端口 `canExecutePetIntent` → `executePetIntent`，异常隔离返回结构化结果（`PetIntentExecutor.ts:18-40`）；`PetLocalRules` 仅随机 walk/sit/stretch/groom，不产生 sleep，原概率 62/16/11/11 固定（`PetLocalRules.ts:1-21`） | 行为决策层如需输出可执行建议，应限制在安全动作子集并经由同一白名单/宿主门卫；不能输出 `sleep` 或直接改变本地随机概率；`PetLayer.vue` 的 `executePetIntent` 目前只处理 AI 的 9 个允许动作（`:272-308`），`sleep/walk` 等边界需保持现有逻辑；`PetBehaviorController.ts` / `PetInteractionController.ts` 仅实验室/独立测试使用，正式 PetLayer 未启用（架构文档 §1.1.3） |
| `/api/pet/think` 契约（`internal/server/aipet.go`、`HttpPetAIProvider.ts`、`PetContext.ts`） | 真实接口 `POST /api/pet/think` 只接收 `{context, personality}`；Go 侧 `DisallowUnknownFields()` 严格校验顶层/嵌套字段，只允许 `context.version=1` 的 `character/state/environment/interaction` 固定字段（`aipet.go:111-159`）；4KB 请求体上限；不写 `ai_runs`/业务审计/长期记忆/聊天；前端 `HttpPetAIProvider` 只发 `{context, personality}`（`:71-80`）；Provider 兜底 4s 超时；`/api/ai/chat` 明确不复用 | **当前事件摘要无法直接加入 `/api/pet/think` 请求**：增加字段会被 Go 严格校验拒绝并需要修改 AI API；7.3 v1 设计默认不改上下文 Schema/Go；未来若需 AI 获取事件摘要，必须单独立项评审并同步前端/Go/提示词/测试，不能在本阶段隐式发送 |

### 1.2 关键调查结论与现存缺口【代码调查】

1. **事件层已经具备基础，但尚无“事件→行为”消费者**：EventBus 的 15 个事件目前只有 ActivityObserver/BusinessBridge 订阅路由/页面用于自身挂接；没有 `PetBehaviorPolicy` / `PetBehaviorCoordinator` / 行为订阅者。
2. **没有行为决策层的功能开关或上下文**：`FeatureFlags` 只有 `activity/businessEvents` 两个 key，均默认关闭；没有 `behaviorPolicy`，也没有短期行为上下文/冷却/去重模块。
3. **事件语义有限且与行为调度存在天然时间错位**：`user:idle`（60s）晚于 PetLayer 本地睡眠（`idleFor > 28000ms`，约 29s），故 `user:idle` 到达时通常已 `sleep`；`user:activity` 可能由 Runtime 恢复/开关开启触发；`route:changed` 与 `page:activated/deactivated` 对一次导航有语义重叠；`business:ui-signal` 与 `business:action-*` 可能同时发生（例如任务页 job 变更与 job.run 完成）。
4. **现有 AI 与本地规则不可被新事件模块打乱**：`PetAIController` 的频率/缓存/退避/单请求锁、`PetIntent` 白名单、`PetLayer` 睡眠/交互门卫、`PetLocalRules` 原概率均已通过回归；行为决策层必须只作为**受限建议源**，不能成为第二调度器/第二状态机/第二个执行器。
5. **没有现成的 `user:inactive`/可见性事件、`pet.interaction` 事件或业务详情**：行为层不能假设隐藏/忙碌/拖拽状态在事件流里可观测；只在 PetLayer 空闲窗口消费建议时可获得只读宿主快照门卫；也不能从事件中读取 DOM、输入、文件、聊天、任务名或错误原文。
6. **文档规划与代码现状的差异（仅记录，不修改架构文档）**：V2.1 架构 §7.3 规划的 18 类事件目前落地为 15 类（已确认），其中 `pet.interaction`、`pet.intention` 等尚未落地；7.1/7.2 最终使用 colon 命名与扁平载荷，无全局信封；本设计遵循已验收实现，不要求修改旧事件。若未来需要额外事件/字段，按 §12 待确认项另行评审。

---

## 2. 全部事件语义表【代码调查】

### 2.1 15 类事件逐项语义

| # | 事件类型（精确载荷） | 真实含义与产生条件（代码依据） | 是否可能重复 / 事件冲突 | 是否适合触发桌宠行为（调查判断） | 是否需要行为侧冷却/去重 |
|---|---|---|---|---|---|
| 1 | `runtime:started {timestamp}` | `PetRuntime.start()` 首次从 `created→running` 时发布一次（`PetRuntime.ts:49-64`）；随后同步能力，可能立刻产生 `user:activity`（ActivityObserver sync） | Runtime 幂等，不会同一实例重复发布；销毁后新建 Runtime 会再次发布；与 `user:activity(page)`、`page:activated` 在启动瞬间语义重叠 | **不适合直接产生动作**；表示运行时可用/上下文重置 | 行为侧同实例重复忽略；不作为行为触发；无行为冷却 |
| 2 | `runtime:paused {timestamp}` | `PetRuntime.pause()` 从 running→paused 时发布；**发布前**已调用 Adapter pause 和全部能力 `pause()`（`PetRuntime.ts:80-86`） | 幂等；只有 running→paused 边沿；与 `runtime:resumed` 成对但不循环重复 | 不适合动作；表示暂停/清理待执行建议 | 收到即清空待消费建议/上下文；无需时间冷却 |
| 3 | `runtime:resumed {timestamp}` | `PetRuntime.resume()` 从 paused→running 后发布，随后 `syncCapabilities()` 可能触发 `user:activity(page)`（`PetRuntime.ts:89-95`） | 幂等；只有 paused→running 边沿；紧随其后的 `user:activity` 不是用户操作 | 不适合直接动作；不能当“用户回来” | 重置/保持上下文；不安排动作；不与 `user:returned` 混淆 |
| 4 | `runtime:destroyed {timestamp}` | `PetRuntime.destroy()` 仅当原状态 active（running/paused）时发布一次；发布前已 stop 观察器、resume adapter（如 paused）、dispose 能力；发布后立即 `events.clear()`（`PetRuntime.ts:101-119`） | 幂等且只发一次；事件后总线监听器被清空；新 Runtime 新上下文 | 不适合动作；终态清理信号 | 立即清空全部上下文/待建议/订阅并 dispose；无需冷却 |
| 5 | `route:changed {fromRouteName,fromRoutePath,routeName,routePath,timestamp}` | `router.afterEach` 后安全模板 `routeName/routePath` 有变化才发布（`RouteObserver.ts:95-115`）；同模板纯 query/动态参数实例变化不发布；无 query/params 实际值；初始导航从占位 `/` 到 `/file` 等可能发布一次 | 同安全模板重复被生产者抑制；与 `page:deactivated/activated` 在一次导航中语义重叠（同一次切换同时有路由+页面事件）；无对应 `page:*`（例如同模板参数变化/重定向？）时可能只有 route | **不适合每次切页都触发动作**；只更新页面上下文/清理旧页建议；页面切换频繁易打扰 | 行为侧按 route template 去重（如 1s 窗口）；不产生可见行为；路由变化清旧页 pending |
| 6 | `page:activated {pageId,routeName,routePath,timestamp}` | `KeepAlivePageBoundary` 在 `onMounted/onActivated` 去重后调用 `RouteObserver.notifyPageActivated`（`KeepAlivePageBoundary.ts:61-79`；`RouteObserver.ts:141-150`）；`pageId=routeName??routePath` | 边界内部去重首次挂载/激活；但一次导航通常与 `route:changed` 重复语义；离开再回 KeepAlive 页面再次 activated；无 page:unmounted 区分缓存失活与真卸载 | 不宜每次激活都反应；只更新当前页/清旧页瞬间；避免和 route:changed 双触发 | 与 route:changed 合并为一次页面上下文更新；同 pageId 短时间去重；不直接产生动作 |
| 7 | `page:deactivated {pageId,routeName,routePath,timestamp}` | 边界 `onDeactivated/onBeforeUnmount` 去重后调用（`KeepAlivePageBoundary.ts:69-81`；`RouteObserver.ts:152-161`）；正常 KeepAlive 切页、布局真正卸载（如去 `/login`）都会触发 | 边界内部去重；正常切页与 route:changed 同时出现；布局卸载时会与路由变化重叠；无“cached”字段 | 不直接产生动作；清理当前页/待建议/页面业务上下文 | 收到即清当前页等待建议；同事件短时间去重；不推导 `user:idle` |
| 8 | `user:activity {activityKind:pointer/key/wheel/scroll/touch/focus/visibility/page,timestamp}` | Actor `ActivityObserver`：进入 active 时发首条（`page`/`visibility`）；active 下输入按 5s 节流发样本；`visibility` 短隐藏恢复时发；Runtime resume/开关开启后 sync 进入 active 时也发（非必然用户操作）（`ActivityObserver.ts:189-217, 402-425, 472-474`） | 生产者已按 5s 节流，但同一次交互/页面恢复可能与 `user:returned` 或 route/page 事件相邻；同 kind/timestamp 极低概率重复；`visibility` 不代表真实按键 | **不应按每次活动做动作**（否则每次点击/输入都明显反应）；仅作活动上下文/忙碌判断；可参与 AI 摘要 presence（未来） | 不因 `user:activity` 直接生成明显动作；同 kind 短时间合并；不作为冷却重置的强制 wow 行为；避免业务事件在刚活跃时打扰 |
| 9 | `user:idle {idleMs,timestamp}` | Actor 仅在 `active→idle` 计时器到阈值（默认 60000ms）时发一次（`ActivityObserver.ts:427-445`）；到达时 PetLayer 通常已在 `idleFor > 28000ms` 时进入 sleep | 生产者为边沿一次；与 PetLayer 本地 `sleep` 状态时间错位（事件晚约 30s+）；功能开启/隐藏/Runtime pause 时可能没有对应 idle 事件 | **不适合直接触发动作**；此时桌宠大概率已睡眠，不能唤醒；仅更新空闲上下文/抑制策略 | 收到只更新上下文；若未来要生成静息建议需 5min+ 冷却且不得在 sleep/忙碌执行；默认 v1 不产生行为 |
| 10 | `user:returned {activityKind,idleMs,timestamp}` | Actor 在 idle 后有效输入或隐藏前曾 idle/离开 ≥阈值恢复可见时发（`ActivityObserver.ts:401-423, 476-478`）；`idleMs` 为 idle 后/离开基准时长（按 7.2 实现） | 生产者为边沿；快速隐藏/恢复可短时间多次触发（短隐藏是 `user:activity visibility`，只有离开前 idle 或超阈值才 `returned`）；与 `user:activity`/页面恢复语义相邻；若桌宠睡眠不会自动醒 | **适合作为低优先级、低显露提醒的唯一候选之一**（例如一次 `look`），但必须尊重 sleep/拖拽/busy/菜单/冷却；不能唤醒、不能跳跃/气泡 | 去重窗口 30s+；`return-look` 冷却 60s（建议）；同一返回事件最多消费一次；与 `ai-panel-opened` 共用全局冷却 |
| 11 | `business:action-started {requestId,actionKey:'job.run',method:'POST',routeTemplate:'/api/jobs/:id/run',timestamp}` | `apiCall` 在调用白名单 `POST /api/jobs/:id/run` 前由平台桥发出（`platform/events/business.ts:97-124`；`common.ts` 调用处）；`requestId=biz-<n>` 单调；不表示成功 | 每个请求一次；多并发请求不同 requestId 可交错；若观察者中途注册/注销可能只有终态无 started 或只有 started 无终态；与 `business:ui-signal ai-jobs-changed` 可能同时发生 | **不适合直接触发显眼行为**；仅作“动作进行中”上下文；不得据此显示任务名/通知/AI 请求 | 按 `requestId` 关联；同 requestId 去重；`started` 单独不产生行为；无终态 120s 懒过期；不排队 |
| 12 | `business:action-succeeded {requestId,actionKey,status,durationMs,timestamp}` | 白名单 `job.run` 成功返回前发出（`platform/events/business.ts:137-150`）；无响应正文 | 每请求一次；可能与其他请求终态交错；与 `ai-jobs-changed`/`user:activity` 同时发生；若重复投递/重放需按 requestId 去重 | **不适合直接触发夸张庆祝（jump/paw/气泡）**；默认 v1 不产生可见行为，仅上下文；如未来允许仅低显露动作且长冷却 | 按 requestId 去重；`job.run` 成功可见反应默认关闭；若开启冷却 300s+、全局动作上限；不与 `started` 重复反应 |
| 13 | `business:action-failed {requestId,actionKey,status,errorCategory:network/timeout/server/unknown,durationMs,timestamp}` | 白名单 `job.run` 异常时发出（`platform/events/business.ts:137-190`）；仅固定错误分类，无错误文本/Error 对象 | 同请求一次；并发交错；与成功互斥；与 `ai-jobs-changed`/网络波动可能同时；重放需去重 | **严禁由失败直接触发危险/夸张/负面情绪动作或气泡**；默认 v1 仅更新上下文，不产生动作/AI 请求/提示 | 按 requestId 去重；失败事件不触发可见行为；未来如做低显露 `look` 也需 5min+ 冷却且用户非活跃 |
| 14 | `business:ui-signal {signalKey:'ai-panel-opened'|'ai-jobs-changed',timestamp}` | `BusinessBridge` 监听无 detail 的 `workbench:ai-open`/`aijobs:changed` 后映射（`BusinessBridge.ts:195-245`）；对应 `ai-panel-opened`、`ai-jobs-changed`；没有额外明细 | 原 `window` 事件可多次派发，BusinessBridge 不去重；可能连续触发；`ai-jobs-changed` 可在 job.run 同时发生；`ai-panel-opened` 可能紧邻 `user:activity` | `ai-panel-opened` 可作为一次低显露关注候选（`look`）；`ai-jobs-changed` 默认只更新上下文，不直接反应；禁止气泡/聊天/跳转 | 按 `signalKey` 去重/合并（如 60s 窗口）；`ai-panel-opened` look 冷却 60s 且与 `return-look` 共用全局冷却；同一次打开最多一次 |
| 15 | `runtime:feature-changed {feature:'activity'|'businessEvents',enabled:boolean,timestamp}` | `FeatureFlags.setFlag` 实际变化后 Host 发事件再 `syncCapabilities()`（`PetRuntimeHost.ts:80-88`）；同值不重复触发 | 只会真实开/关变化；开启后紧接可能触发 `user:activity`；关闭后对应来源事件停止；未来新功能 key 会扩展事件类型 | 不适合产生可见行为；行为层用于响应开关启停、清理来源上下文 | 收到后按需清对应上下文/建议；不触发动作；无冷却 |

### 2.2 语义结论【代码调查】

- **可安全用于直接低显露行为建议的输入非常有限**：在 15 类事件中，只有 `user:returned` 和 `business:ui-signal(ai-panel-opened)` 具备“值得关注且适合极低频低显露回应”的语义；其余要么是生命周期/上下文清理（`runtime:*`、`feature-changed`）、要么是页面导航（`route/page`）、要么只适合更新内部活动/业务上下文，不适合产生可见动作。
- **事件不能作为“事实”推断用户意图/工作成果/情绪**：`job.run` 只含固定动作标识与状态/耗时/错误分类，无法证明用户完成了什么业务目标；`business:ui-signal` 只表示 UI 信号而非内容；因此业务事件不得直接驱动夸张行为、气泡评价、AI 提问或任何外部操作性行为。
- **时间错位与重复冲突必须在行为决策层消解**：`user:idle` 晚于本地 sleep；`route/page` 成对重叠；`business:action-*` 与 `ui-signal` 可能成对/并发；`user:activity` 可能来自运行时/开关/恢复而非真实输入；Bus 不同步去重/不保留历史，因此行为层必须做语义归一、去重、TTL 与冷却。

---

## 3. 行为决策层架构【设计建议】

### 3.1 是否需要独立层

**【设计建议】需要新增独立的纯逻辑行为决策层，建议命名：**

- **`PetBehaviorPolicy`**：纯函数/纯策略引擎（无 Vue、无 DOM、无 PetLayer 引用、无定时器、无网络、无随机副作用），负责把“已归一化事件 + 短期上下文 + 只读宿主快照”映射为至多一个受限行为建议（`PetBehaviorProposal`）。
- **`PetBehaviorCoordinator`**：Runtime 能力模块（与 `ActivityObserver` / `BusinessBridge` 同级的 `PetRuntimeCapability`；遵循 `sync/pause/dispose`），负责订阅 EventBus、维护**短期行为上下文**、去重/冷却/频率控制、管理单个待消费建议槽位、向 PetLayer 提供只读拉取接口；**不创建调度器/计时器/队列，不执行动作**。

> 不建议把该职责塞入 `PetAIController`（会改变第六阶段 AI 行为/频率/缓存语义）、`PetLayer`（会形成第二套策略逻辑并污染宿主）、`BusinessBridge`（会混合感知与决策、超出白名单桥职责）或 `PetLocalRules`（会改变原本地随机概率/规则职责）。独立的纯策略 + 协调器最符合 V2.1 “单一调度/单一状态源/边界清晰”的硬规则（架构文档 §2.1、§6.4）。

### 3.2 目标数据流与责任边界

```text
                EventBus（已有 15 类事件，不改定义）
                              │
                  ┌───────────▼────────────┐
                  │ PetBehaviorCoordinator │  [Runtime capability，默认开关 behaviorPolicy=false]
                  │  - 事件语义归一/去重    │
                  │  - 短期上下文（内存）   │
                  │  - 冷却/频率/有界状态   │
                  │  - 最多 1 个待消费建议  │
                  └───────────┬────────────┘
                              │ 仅在被调用时拉取（无推送执行/无定时器）
                              ▼
        ┌─────────────────────────────────────────────┐
        │ PetLayer.scheduleNext()（唯一行为调度器，既有）│
        │  P0 用户直接交互/拖拽/menu/busy/可见性/睡眠强门卫│
        │  P3 AI 就绪合法意图（PetAIController 既有路径）  │
        │  P4 事件建议（可选：低显露子集）                 │
        │  P5 原 PetLocalRules / playAction / startWalk   │
        └──────────────────┬──────────────────────────┘
                           ▼
           PetIntentExecutor/宿主门卫（既有）
           最终状态/物理/动画/交互由 PetLayer / Pet2D
```

**【设计建议】职责边界表：**

| 模块 | 本阶段/未来职责 | 明确不负责 |
|---|---|---|
| `PetRuntime` | 管理 Coordinator 的 `sync/pause/dispose` 生命周期、功能开关 gate（作为 `PetRuntimeCapability` 注册）；不参与事件语义或建议生成 | 不生成行为建议；不执行动作；不操作 DOM/PetLayer |
| `PetEventBus` | 同步传递已有 15 类安全事件；保持精确载荷守卫/异常隔离 | 不新增事件/不改旧事件；不持久化；不负责去重/冷却/优先级 |
| `ActivityObserver` | 产生活动/空闲/返回事实边沿（已有）；行为层仅订阅，不反向修改其状态 | 不产生行为；不触发 AI 请求 |
| `BusinessBridge` | 产生白名单业务动作/UI 信号事件（已有）；行为层仅订阅 | 不决定行为；不读取业务正文；不做展示/通知 |
| `PetBehaviorPolicy` | 纯函数式策略：事件→建议/无建议；安全动作子集、优先级、原因码（固定枚举）；可单测/可重放（输入输出纯函数） | 不订阅事件总线、不维护全局状态、不调用宿主/AI/计时器/DOM/存储 |
| `PetBehaviorCoordinator` | 事件订阅、上下文更新、去重/合并/冷却、单槽建议、生命周期清理；未来向 PetLayer 提供只读 pull；**不执行动作** | 不直接 `setState/playAction/startWalk`；不创建第二调度器/队列/定时器/轮询；不读 DOM/输入框/坐标；不修改 PetAIController 状态 |
| `PetAIController` | 保持第六阶段行为 AI 全部接口/默认参数/频率/缓存/退避/白名单/DEV 能力；继续只由 PetLayer `scheduleNext()` 消费/触发 | 不订阅 EventBus；不被事件层调用 `notifyInteraction/invalidateContext`；不接收未经批准的敏感上下文；不回退到 `/api/ai/chat` |
| `PetLocalRules` | 维持原概率 62/16/11/11 与原动作集（walk/sit/stretch/groom）；行为建议不可用/无建议时按原逻辑兜底 | 不改为事件策略引擎；不产生 sleep（sleep 仍由 PetLayer 本地 28s 规则） |
| `PetIntentExecutor` | 保持动作白名单二次校验 + 宿主 `canExecute/execute` 窄端口与异常隔离（阶段 6 既有机制）；行为建议若需执行必须经过同样的白名单和宿主门禁 | 不变成策略调度器；不执行事件原始数据/任意工具/坐标/脚本；不绕过 PetLayer |
| `PetLayer` | 唯一位置/物理/交互/最终状态/唯一自主调度器/睡眠/拖拽/抛掷/一次性动作/门卫/最终执行；未来仅增加极小的“拉取已就绪建议”入口 | 不被行为层直接写状态/坐标；不新增第二套 timer 调度；不因事件打断用户拖拽/菜单/抛掷/睡眠；不改核心行为 |

### 3.3 建议接口（设计稿，未创建）

```ts
// 【设计建议】拟新增 frontend/src/living-pet/behavior/ 下的纯类型/策略/协调器
export type PetBehaviorAction = 'idle' | 'look' | 'sit' | 'stretch' | 'groom'

export type PetBehaviorReasonCode =
  | 'user-returned'
  | 'ai-panel-opened'
  | 'user-idle'
  | 'page-activated'
  | 'business-succeeded'
  | 'business-failed'
  | 'ai-panel-jobs-changed'
  | 'ordinary' // 预留，不用于事件建议

export type PetBehaviorPriority =
  | 'user-direct'          // P0：仅 PetLayer 直接交互，不进入建议槽
  | 'local-constraint'     // P1：睡眠/busy/drag/menu/隐藏等门禁
  | 'context'              // P2：用户活动/页面状态（过滤/降权）
  | 'ai-intent'            // P3：现有 AI 已就绪意图
  | 'event-suggestion'     // P4：本层事件建议
  | 'local-rule'           // P5：既有本地随机规则

export interface PetBehaviorHostSnapshot {
  readonly enabled: boolean
  readonly hostVisible: boolean
  readonly documentHidden: boolean
  readonly roam: boolean
  readonly reducedMotion: boolean
  readonly menuOpen: boolean
  readonly dragging: boolean
  readonly busy: boolean
  readonly state: string // 只读行为态，如 'idle' | 'sleep' | 'drag' | ...
  readonly hasTarget: boolean
  readonly aiEnabled: boolean
  readonly aiInFlight: boolean // 仅用于只读优先级判断，不改变 AI 控制器
  readonly now: number
}

export interface PetBehaviorProposal {
  readonly proposalId: string          // 仅进程内单调计数，用于去重/诊断
  readonly action: PetBehaviorAction   // 仅安全低显露子集
  readonly reasonCode: PetBehaviorReasonCode
  readonly priority: 'event-suggestion'
  readonly durationMs: number          // 由 PetLayer 现有动作时长/边界约束最终裁剪
  readonly interruptible: true
  readonly createdAt: number
  readonly expiresAt: number           // 15s TTL，过期由读取方丢弃
  readonly sourceEventType: string     // 仅枚举/事件类型名，不含 payload 原文
}

export interface PetBehaviorProposalSink {
  // ·仅由 PetLayer.scheduleNext() 在空闲窗口同步调用；无回调执行、无定时器
  takeProposal(snapshot: PetBehaviorHostSnapshot): PetBehaviorProposal | null
}
```

- **输出不是任意 `PetIntent`**：`PetBehaviorProposal` 与第六阶段 `PetIntent` 分离，避免混淆 AI `reason` 自由文本、统计、缓存/冷却语义与 Context 契约；`action` 子集仅 `idle/look/sit/stretch/groom`（v1 不产生 `walk/run/jump/paw`，更不产生 `sleep/drag/thrown/touch/puff/pounce`）。
- **执行端口【设计建议】**：未来实现时，PetLayer 的 `scheduleNext()` 在 P3 现有 AI 意图路径之后、P5 `choosePetLocalDecision()` 之前，通过窄只读机制尝试 `takeProposal(snapshot)`；若取得有效建议并经宿主现有门卫/动作执行路径执行成功则 return；否则继续原本地规则。
  - 该“窄只读机制”建议由 `PetLayerAdapter` 增加可选只读拉取接口/或等价的 Runtime→Adapter 建议 provider 绑定；具体接口形态需评审（见 §12），但必须满足：不暴露 PetLayer ref/坐标/物理、不让 Runtime 写 PetLayer 状态、不新增计时器/队列/监听。
  - 当 `settings.aiEnabled=false` 时是否允许 `event-suggestion` 通过当前 `canExecutePetIntent`：当前门卫第 263 行要求 `aiEnabled`，**不修改则建议无法生效**。建议未来实现采用明确的 `source: 'ai' | 'policy'` 门禁区分：AI 意图继续受原 `aiEnabled`/所有门禁约束；policy 建议共用同一动作白名单与完全相同的位置/物理/睡眠/拖拽/忙碌/菜单/可见性/漫游/reducedMotion 门禁，仅把 `aiEnabled` 条件替换为 `behaviorPolicy` 开关。此变更必须在未来实施前由用户确认（不得在本阶段修改 `PetIntentExecutor` 或 `PetLayer`）。

### 3.4 为什么不让 Coordinator 直接调用 PetLayer / 不自己执行

- V2.1 硬规则：`PetState` 仅在 `PetLayer.state`；唯一自主调度器仅 `PetLayer.scheduleNext()`；意图执行唯一经 `PetIntentExecutor`/Adapter 门禁（架构 §6.4）。
- Coordinator 只在 PetLayer 空闲窗口被**拉取**，天然继承 PetLayer 对 `state==='idle'`、`busy`、`dragging`、`pos.target`、`menuOpen`、`document.hidden`、`hostVisible`、`settings.roam/reduceMotion` 的最终裁决；事件到达时不会立即改变宠物。
- 无推送执行还带来生命周期安全：用户拖拽/菜单/一次性动作/睡眠期间，建议不会被“塞进”宿主；过期即丢弃，不形成积压。

---

## 4. 事件到行为的映射表【设计建议】

> 原则：**默认克制，不要求每个事件产生行为；多数事件只更新内部短期上下文**。v1 行为建议动作子集暂定 `look`（低显露注意）/`sit`/`stretch`/`groom`/`idle`；`walk/run/jump/paw` 不用于事件建议（`paw/jump` 为现有显眼动作；`walk/run` 涉及位置/障碍/路径，留给 AI 与既有本地规则）；`sleep` 仅本地强约束，绝不由策略产生或唤醒。

| 事件 | 对短期上下文的更新 | 是否产生可见行为建议（v1 默认） | 允许的建议动作 / 条件 | 冷却/去重 | 未来 AI 摘要资格（默认不发送，见 §7） |
|---|---|---|---|---|---|
| `runtime:started` | 初始化上下文/清空旧 pending/cooldown；标记运行中 | **否** | 无 | 同实例忽略；不触发行为 | 否（生命周期） |
| `runtime:paused` | 清空 pending/上下文/业务 inFlight；标记暂停中 | **否** | 无 | 收到即清；无冷却 | 否 |
| `runtime:resumed` | 重置运行状态；清 pending；不伪设用户 active/returned | **否** | 无（后续若收到真实 `user:*` 再更新） | 无 | 否 |
| `runtime:destroyed` | 清空全部上下文/建议/冷却并 dispose 协调器 | **否** | 无 | 终端清理，不可再消费 | 否 |
| `route:changed` | 更新当前安全 `routePath/routeName`；**清除旧页相关 pending/业务/UI 上下文**；若新路由不合格（`/login`、`/s`、`/m`、`/__unmatched__`）标记不可用并清空上下文 | **否**（避免每次导航打扰；只做上下文/清理） | 无 | 同模板生产者已抑制；行为侧 1s 窗口合并；切页丢弃旧 pending | 否（不发送路由模板给 AI；AI 已通过 pageVisible 感知可见性） |
| `page:activated` | 更新 `pageId`/激活时间；与同时间 `route:changed` 合并，不重复生成建议 | **否** | 无 | 同 `pageId` 短窗口（建议 1s）去重/合并 | 否 |
| `page:deactivated` | 清当前页 pending/页级 UI/业务上下文；标记页未激活；不推导用户 idle | **否** | 无 | 收到即清；与 route 变化合并 | 否 |
| `user:activity` | `presence='active'`、`lastActivityAt`、`lastActivityKind`；若从 `returned` 状态则保持 active（不清 returnedAt 直到 TTL/新 idle） | **否**（每个点击/按键/滚动不产生动作；避免明显反应） | 无；但可作为忙碌/活跃抑制因子：业务建议/普通建议需静默窗口（建议 10s 无活动）才允许 | 生产已 5s 节流；行为侧只覆盖同一上下文槽，不做队列；同 kind 短时间合并 | 未来可选：粗粒度 `presence:'active'`（不发送 kind 细节/时间戳）；v1 不发 |
| `user:idle` | `presence='idle'`、`idleSince`、`idleMsBucket`；标记进入空闲；清 pending | **否（v1 默认）**；理由：PetLayer 约 28s 已本地 sleep，60s `idle` 到达时通常无法/不应唤醒；空闲表现由既有本地睡眠/规则负责 | 未来可选：若恰好在 awake idle 且未睡眠、宿主门卫全通过，可考虑极高概率 `idle` 或低显露 `sit/groom`，默认不启用 | 边沿一次；若未来启用 `idle` 建议：5min 冷却 + 禁止在 sleep/忙碌；v1 无行为 | 未来可选：`presence:'idle'`（粗粒度）；v1 不发 |
| `user:returned` | `presence='active'`、`returnedAt`、`lastReturnIdleMsBucket`；清 pending；记录全局最近建议 | **可选低显露 `look`（唯一主候选之一）**：仅当宿主 `state==='idle' && !busy && !dragging && !menuOpen && hostVisible && !documentHidden && roam && !reducedMotion && enabled`；不唤醒 sleep；sleep 时直接丢弃；无气泡/音效/跳跃 | `look`（duration 由 PetLayer 现有 `executePetIntent('look')` 裁剪到 800–5000ms）；不产生 `jump/paw/walk` | 事件按时间/kind 30s 去重；`return-look` 冷却 60s；与其他 policy 建议共用全局 20s 最小间隔、最多 3 次/10min；pending TTL 15s | 未来可选：`presence:'returned'` 短标记（60s 窗口，粗粒度）；v1 不发 |
| `business:action-started` | 按 `requestId` 记录 inFlight（有界最多 8 条，120s 懒过期）；`lastAction='job.run'`；不清返回/空闲上下文 | **否**（开始不等于成功，禁止庆祝/弹窗/通知/AI 请求） | 无 | 同 requestId 去重；无终态 120s 丢弃；不进入行为队列 | 否（不发送 inFlight/requestId/routeTemplate） |
| `business:action-succeeded` | 记录 `lastOutcome='succeeded'`、`statusClass`（如 2xx）、时间；移除对应 inFlight；若终态无匹配 started 也接受但去重；**不保存请求 ID 明文到长期，仅短期有界终态去重表** | **否（v1 默认）**；建议不因后台任务成功做可见庆祝/气泡/打扰，防止把业务结果误当用户成就或分散注意 | 无；未来若用户明确开启可选低显露 `look`/`sit`，冷却 300s 且需无用户活动静默窗口；v1 关闭且不提供 UI | 按 `requestId` 终态去重（有界 32 条/60s）；同 actionKey 合并；若未来启用可见冷却 300s+；不排队 | 未来可选：`lastActionKey:'job.run'`、`lastOutcome:'succeeded'`（粗粒度）；默认 v1 不发 |
| `business:action-failed` | 记录 `lastOutcome='failed'`、固定 `errorCategory`（`network/timeout/server/unknown`）、状态类别；移除 inFlight；**不存原始错误/状态文本** | **否（v1 默认，且建议不默认开启）**；严禁夸张负面动作/气泡/抖动/通知；失败不外显给桌宠行为 | 无；未来如授权低显露 `look` 也需 300s+ 冷却、静默窗口、不与用户忙碌冲突；绝不产生 `puff/pounce/jump` 或自由文本 | 按 requestId 终态去重；同 actionKey 合并；不排队 | 未来可选：`lastActionKey`、`lastOutcome:'failed'`、`errorCategory` 枚举（粗粒度）；默认 v1 不发 |
| `business:ui-signal {signalKey:'ai-panel-opened'}` | 记录 `aiPanelOpenedAt`；更新最近 UI 信号；合并重复打开 | **可选低显露 `look`（主候选之一）**：当宿主门卫通过且未在 `sleep/busy/drag/menu`；不弹气泡、不自动开/关 AI 面板、不读取 detail；不因 AI 面板打开触发 AI 请求/发消息 | `look`（低显露）；不产生 `paw/jump`/移动 | 同 signalKey 60s 去重；`ai-panel-look` 冷却 60s；与 `return-look` 共用全局冷却（20s/3 次每 10min）；pending TTL 15s；如果与 `returned/activity` 同时到，先到/合并只保留一次建议 | 未来可选：`aiPanelOpenedRecently: boolean`（120s 窗口）；v1 不发 |
| `business:ui-signal {signalKey:'ai-jobs-changed'}` | 更新 `jobsChangedAt`；**不产生可见行为**；与 `job.run` 同时发生时作为上下文合并而非独立行为 | **否** | 无 | 同 signalKey 60s 去重/合并；与 `job.run` 事件不叠加行为 | 否（不发送） |
| `runtime:feature-changed` | 维护策略可用性/来源开关快照：若 `behaviorPolicy` 未来新增并关闭 → 清空全部并停止订阅；`activity` 关闭 → 清用户活动上下文；`businessEvents` 关闭 → 清业务/UI 上下文；不自动开启其它开关 | **否** | 无 | 同值不重复（FeatureFlags 保证）；收到立即清理对应切片/旧 pending；不排队 | 否 |

### 4.1 用户关注点的明确回答【设计建议】

- **用户活跃时**：事件仅更新上下文，不针对每次点击/按键/滚动产生明显动作；PetLayer 直接交互（点击/双击/拖拽等）仍由其现有处理器立即响应，策略不介入；普通业务事件在用户刚活跃（建议 10s 静默窗）时被抑制。
- **用户空闲时**：不新增可见行为；PetLayer 既有 `idleFor > 28000ms` 本地睡眠先于 ActivityObserver 60s `user:idle` 生效，策略尊重 `sleep`，不唤醒、不弹提示；只在上下文中标记 idle 用于抑制后续打扰与 AI 摘要（未来可选）。
- **用户重新回来时**：允许一次低显露 `look` 建议（60s 冷却、仍需宿主空闲且未睡眠/忙碌/拖拽/菜单），不唤醒睡眠、不跳跃/不弹气泡；若用户直接操作宠物，PetLayer 直接交互优先且策略不执行。
- **页面切换时**：不产生可见行为；仅更新安全页面上下文，清除旧页待执行建议与页面级业务/UI 上下文，避免“切页后对上一页事件延迟反应”。
- **AI 面板打开时**：`ai-panel-opened` 作为一次低显露关注候选（可 `look`，60s 冷却、全局限频）；不读取/打开/发送 AI 面板内容，不触发 AI 请求。
- **任务开始/成功/失败时**：`job.run` 开始不产生动作；成功/失败默认只更新内部上下文（成功不庆祝、失败不负面化/不通知）；不产生气泡、移动、跳跃、情绪外显或 AI 请求；未来若要开启低显露成功反馈也需单独开关、5min 冷却与静默窗（默认仍关闭）。

---

## 5. 优先级与冲突解决机制【设计建议】

### 5.1 优先级阶梯（与既有 PetLayer/AI 真实流程对齐）

| 优先级 | 层级 | 内容 | 行为规则 |
|---|---|---|---|
| **P0** | 用户直接交互 | PetLayer 既有单击/双击/拖拽/抛掷/右键菜单/键盘触摸/唤醒/设置开关等处理器 | 立即执行；**策略不参与、不排队、不覆盖、不打断**；策略 pending 失效；拖拽/抛掷/菜单/一次性动作期间 `takeProposal` 不调用或返回 null |
| **P1** | 本地强约束/硬门卫 | `settings.enabled`、`hostVisible`、`document.hidden`、`roam`、`reducedMotion`、`menuOpen`、`dragging`、`busy`、`state !== 'idle'`、`pos.target`、**`sleep`（本地约 28s 空闲触发）**、以及 `runtime.paused/destroyed`、策略功能开关关闭 | 一票否决/清空 pending；**任何 AI 意图或事件建议不可覆盖睡眠/不唤醒**；不改变既有 sleep 本地规则 |
| **P2** | 当前页面与用户活动上下文 | 安全路由模板/页面激活、`user:activity/idle/returned` 形成的 presence/静默窗 | 决定放行/降权/抑制：路由不合格/页面未激活→无建议；睡眠/用户刚活跃（建议 10s 内）→抑制业务/普通建议；切页清旧 pending；不直接替代 P0/P1，不直接产生动作 |
| **P3** | AI 当前行为/就绪意图 | 现有 `PetAIController.nextAutonomousIntent()` 返回的已校验合法 `PetIntent`（只在 `settings.aiEnabled` 且既有间隔/缓存/退避/白名单/门卫满足时存在）；以及 PetLayer `busy` 中的当前 AI/一次性动作 | AI 就绪意图先由现有 `PetIntentExecutor` 执行；成功即 return；AI 失败/拒绝/关闭/不可用/无就绪意图时，不阻塞后续策略/本地回退；AI 永远不能绕过 `PetIntent` 白名单与宿主门卫 |
| **P4** | 事件驱动行为建议 | `PetBehaviorPolicy` 基于事件/上下文生成的 `PetBehaviorProposal`（仅低显露动作子集；默认仅 `returned-look`/`ai-panel-look`） | 仅在 P0/P1/P2 放行且 P3 无可执行 AI 意图时，由唯一调度器 `scheduleNext()` 拉取；每个空闲窗口最多消费 1 个；过期丢弃；失败/拒绝不重试；不调用 AI/不操作 DOM |
| **P5** | 普通自主行为 | 现有 `PetLocalRules` 62/16/11/11 随机本地行为（以及原 `playAction/startWalk` 调度） | 最低优先级；P3/P4 都未产生可执行行为时按原逻辑执行，**概率/动作/节奏保持不变**；策略默认关闭时流程与当前完全一致 |

> 与任务书优先级列表的对应：任务书 1 用户交互=P0；2 页面/活动状态=P2 上下文门；3 睡眠/本地强约束=P1；4 AI 当前行为=P3；5 业务事件建议=P4 的其中来源；6 普通自主=P5。业务事件建议与 P4 统一受 P1/P2 门禁及冷却约束。

### 5.2 同时到达/竞争时的处理策略

1. **同 tick 多事件**：EventBus 同步按订阅顺序投递，但策略**不依赖顺序**：
   - 遇到 `runtime:paused/destroyed`：立即清空 pending/上下文并设置不可用门；同 tick 后续任何事件不得再生成建议。
   - 页面事件与 `route:changed` 同来：合并为一次页面上下文更新，`route:changed` 变化时清旧页 pending，不重复反应。
   - `user:returned` 与 `user:activity(visibility)`/`ai-panel-opened` 同来：合并上下文；生成至多 1 个 pending（同动作 `look` 合并去重），只消费一次。
   - `business:action-started` 与 `succeeded/failed` 同 requestId：按 requestId 配对/去重；若终态先于 started（跨开关开启窗口）仅接受终态上下文一次，不生成可见行为；不产生重复上下文。
   - `business:ui-signal` 与 `job.run` 同时：`ai-jobs-changed` 只更新上下文且 `job.run` 默认无可见行为，合并为空。
   - `runtime:feature-changed` 后紧随 `user:activity`（ActivityObserver sync 触发）：把 `feature-changed` 当上下文重置/开关变更，不把随后的 `user:activity(page)` 当真实输入，不据此产生动作。
2. **用户直接交互与任何事件建议**：P0 永远胜出；PetLayer 直接处理交互，策略 pending 不被消费/可立即失效；不弹出覆盖气泡；不允许暂停/延后拖拽、抛掷或菜单。
3. **睡眠/休息 vs AI/事件**：P1 永远胜出；`state==='sleep'` 时 `canExecutePetIntent` 已返回 false；`PetBehaviorProposalSink` 也检查 snapshot；策略不产生 `sleep`、不发出唤醒；只有用户直接交互或 PetLayer 既有菜单/操作可唤醒。
4. **AI 与策略冲突**：P3 > P4；AI ready 且执行成功→return，不尝试策略；AI ready 但宿主拒绝/执行失败→可尝试策略；AI 禁用/暂停/超时/网络/非法/退避/无缓存→按 P4 策略→P5 本地。策略**绝不**调用 `aiController.notifyInteraction/invalidateContext`，不改 AI 缓存、统计、情绪、上下文版本或在途请求；策略动作是本地低显露动作，不触发 AI `notifyIntentExecuted`。
5. **AI 正在执行/不可中断行为**：PetLayer `busy=true`（AI 动作、一次性动作）阻止任何新建议消费；策略不尝试中断/抢占；等当前动作结束回 `idle` 后，若 pending 仍新鲜（≤15s）可在后续调度窗口消费，否则丢弃不排队。
6. **策略与本地规则冲突**：P4 成功执行则本次不再走本地随机；P4 被拒/过期/无建议则走原 P5 随机规则；策略不影响本地随机概率与计时频率，也不改变 sleep 判断。若 AI 路径被禁用（`aiEnabled=false`），策略若无合适执行门禁（见 §12 决策）则自动退回原本地规则，不破坏既有 65/55/31 行为。

---

## 6. 去重、冷却和频率控制设计【设计建议】

### 6.1 去重与合并

| 对象 | 去重/合并键 | 窗口/规则 | 目的 |
|---|---|---|---|
| 同事件瞬时重复 | `eventType + 关键枚举（如 activityKind/signalKey/actionKey/requestId/pageId）` | 同键在窗口内合并为一次上下文更新；不产生事件队列 | 防重复投递/页面恢复双事件/重复 CustomEvent 造成多次行为 |
| 用户活动 | presence 槽位（仅保留最新 `activityKind/lastActivityAt`） | `user:activity` 生产者已 5s 节流；行为侧窗口 5s 覆盖同 kind，不追加历史 | 避免按键/滚动进入队列或频繁评估 |
| 空返回 (`user:returned`) | `user:returned` + `activityKind`（或时间戳） | 30s 窗口内同一返回上下文只保留一个 pending；行为冷却 60s | 快速隐藏/恢复/输入不连发关注动作 |
| AI 面板打开 | `business:ui-signal:ai-panel-opened` | 60s 窗口去重；`look` 60s 冷却 | 重复派发 `workbench:ai-open` 不重复动作 |
| AI 任务列表变化 | `business:ui-signal:ai-jobs-changed` | 60s 合并；**不产生行为** | 与 job.run 同时不叠加 |
| 业务动作配对 | `requestId` | `started` 入有界 inFlight 表；终态移除并更新结果；同 requestId 终态重复丢弃（有界 32 条/60s）；100ms 同 action 合并 | 并发请求不误配；重复终态不重复上下文/行为 |
| 路由/页面切换 | `routePath + pageId` | 1s 窗口合并 route:changed/page:deactivated/page:activated 为一次页面上下文更新；清旧 pending | 一次导航不触发多次策略/残留旧页上下文 |
| FeatureFlags | `feature + enabled` | 同值不通知（已有）；行为侧仍幂等 | 避免重复清理/评估 |
| 滑动窗口限频 | 全局/同动作 | 决策时按时间戳判断（懒计算，不用 timer） | 无周期检查、无队列积压 |

### 6.2 冷却与频率默认值（建议，可配置）

| 参数 | 建议默认值 | 适用 |
|---|---:|---|
| `proposalTtlMs` | **15,000ms** | 待消费建议最长存活；过期由读取方丢弃，不排队 |
| `globalSuggestionCooldownMs` | **20,000ms** | 任意两个策略建议之间的最小间隔 |
| `sameActionCooldownMs` | **120,000ms** | 相同动作重复建议冷却（`look`/`sit`/`stretch`/`groom`） |
| `returnedLookCooldownMs` | **60,000ms** | `user:returned` 触发的 `look` |
| `aiPanelLookCooldownMs` | **60,000ms** | `ai-panel-opened` 触发的 `look`（与 returned 共用全局 20s 限制） |
| `maxPolicyActionsPer10Min` | **3 次** | 事件建议总频率硬上限（显眼动作 v1 禁用；`look` 仍计入上限） |
| `conspicuousPolicyActionCooldownMs` | **300,000ms** | 预留给未来若批准的显眼动作；v1 策略**不产生** `paw/jump` |
| `businessVisibleCooldownMs` | **300,000ms** | 预留给未来若批准的 `job.run` 成功低显露反馈；v1 默认关闭可见业务反应 |
| `userQuietWindowMs` | **10,000ms** | 用户刚有活动（`lastActivityAt` 在窗口内）时抑制业务/普通策略建议（`returned/ai-panel` look 仍受自身冷却/全局限频约束） |
| `routeCoalesceWindowMs` | **1,000ms** | route/page 合并 |
| `inFlightTtlMs` | **120,000ms** | 未收到终态的 `job.run` started 懒过期 |
| `outcomeTtlMs` | **600,000ms** | 业务结果上下文保留上限（仅内存） |

> 这些是**设计默认值**，不是代码现值；数值需在 §12 审核确认；所有冷却判断基于传入时间戳惰性计算，不需要 `setInterval/setTimeout/rAF`。

### 6.3 用户忙碌与长时间空闲策略

- **用户直接忙碌/交互**：PetLayer 快照 `busy/dragging/menuOpen/state!=='idle'/pos.target` 为硬门；不消费建议；`user:activity` 最近（建议 10s 内）作为软抑制因子抑制业务/普通建议；`returned`/`ai-panel-opened` 的 `look` 也需宿主门卫通过且自身冷却；不存在“排队等用户忙完再做”。
- **用户活跃**：只做上下文更新，不对每次输入反应；AI/本地现有节奏不变；策略不取消/重排 AI 请求。
- **长时间空闲**：`user:idle` 默认无可见行为；PetLayer 本地睡眠优先；长空闲期间不产生可见建议；不安排唤醒定时器；`user:returned` 后仍需宿主门卫（通常 sleep）与冷却，不自动唤醒；长时间空闲可触发 presence 上下文过期（见 §8）避免陈旧。
- **无高频轮询/无无限队列**：Coordinator 事件回调只做 O(1) 槽位更新；不创建事件队列/数组日志/定时器；pending 最多 1 个（覆盖式，优先级高者替换低者）；上下文固定槽位 + 有界小表（inFlight/终态去重 max 8/32，TTL 懒清理）；超过上限丢弃最旧/直接忽略，不阻塞事件总线。

---

## 7. AI 协同机制【代码调查 + 设计建议】

### 7.1 现状边界【代码调查】

- 第六阶段行为 AI 只通过 `PetLayer.scheduleNext()` → `PetAIController.nextAutonomousIntent(snapshot)` 工作；异步 `maybeStartThink` 在本地调度窗口触发；频率/间隔/缓存/单请求锁/4s 超时/失败退避/显眼冷却均固定（`PetAIController.ts:33-45, 204-236, 379-401`）。
- `PetAIController` 目前**完全不订阅 EventBus**；上下文 `PetContext` 只有 `character/state/environment/interaction` 固定字段（`PetContext.ts:26-50`）；`interaction.lastEvent` 来自 PetLayer 交互/打断事件，`idleBucket` 来自 PetLayer `pos.lastInteract` 的 30s 桶（`:77-105`），不是 ActivityObserver 的全局活动空闲。
- `/api/pet/think` 严格接受 `context.version=1` 的固定字段，Go 拒绝未知字段（`internal/server/aipet.go:111-159`；`STAGE6_REAL_AI_REPORT.md`）；请求体上限 4KB；不写 `ai_runs`/审计/长期记忆；禁止复用 `/api/ai/chat`。
- AI 禁用/超时/网络/非法 JSON/禁止动作时，`PetAIController` 退避/丢弃缓存，`scheduleNext` 继续走 `PetLocalRules`；`PetIntentExecutor` 始终二次校验白名单和宿主门卫。

### 7.2 7.3 事件理解与 AI 的推荐边界【设计建议】

1. **v1（推荐默认）事件不直接进入 `/api/pet/think` 上下文，也不修改 AI API/Go/Schema**：
   - 原因：Go 严格 `DisallowUnknownFields`；新增字段会改变 AI 接口契约、提示词、隐私边界和测试；任务明确禁止改变 `/api/pet/think` 隐私与副作用边界，且不能增加新 AI API。
   - 因此 v1 中事件仅供 `PetBehaviorCoordinator` 本地策略/短期上下文使用；`PetAIController` 继续保持既有上下文/频率/行为完全不变。AI 仍通过既有快照感知 `state/mood/emotion/idleBucket(宠物互动)/pageVisible/roam/reducedMotion` 和 `lastEvent`/`countBucket`（仅供 PetLayer 直接交互）工作。
   - 因此 **v1 中 AI 不能直接获知 EventBus 的 active/idle/returned 或 job.run 结果**（除非用户直接与桌宠交互触发既有 `notifyInteraction`）；这符合“事件层先本地克制、AI 车道独立”的最小权限原则。若评审要求 AI 直接获知事件摘要，需走 §7.3 的未来独立评审项，不属于 v1 自动行为。
2. **严禁事件触发/取消 AI 请求**：
   - Coordinator 事件处理器**不调用** `aiController.notifyInteraction/invalidateContext/suspend/resume/setEnabled/setProvider`，不修改 `contextVersion`、不取消在途请求、不清 AI 缓存、不设置 `eventThinkDueAt`。
   - 事件不会触发 AI 请求；AI 请求仍只在既有 `scheduleNext()` 空闲窗口、既有间隔/退避/并发锁下异步发生（常规 3–5min、最小间隔 60s、交互 debounce 3s、缓存 2min、失败退避 30/60/120/300s 全部不变）。
   - 一批事件到来不会改变 AI 统计/请求次数；策略只影响低显露本地建议，不改变 AI 预算。
3. **哪些事件只供本地规则/上下文**：
   - `runtime:*`、`runtime:feature-changed`、`route:changed`、`page:activated/deactivated`：只用于生命周期/上下文/清理，绝不进入 AI 摘要；不携带页面模板给 AI。
   - `user:activity`：仅本地上下文/忙碌抑制，不把 `activityKind`/时间戳/频率细化送 AI；不触发 AI。
   - `business:action-started`、`requestId`、`routeTemplate`、`status` 精确值、`durationMs`、`errorCategory` 明细：仅本地有界上下文；不直接作为 AI 输入。
   - `business:ui-signal`：仅本地上下文/低显露建议；`ai-jobs-changed` 不进入 AI；`ai-panel-opened` 仅本地候选。
4. **未来可选 AI 非敏感摘要（仅设计草案，默认不启用，需 §12 确认）**：
   - 约束：必须独立开关（默认 false）；必须在现有正常调度的 AI 请求上“搭车”，**不得因事件产生新 AI 请求**；必须同步评审前端 `PetContext`/上下文构建器、`PetContext` 缓存 key、Go `/api/pet/think` 严格 Schema/系统提示词/4KB 限制/隐私测试/阶段6回归；在评审通过前不得发送任何事件字段。
   - 建议最小 allowlist（仅粗粒度标量，不含原始事件）：
     - `eventSummary.presence: 'unknown' | 'active' | 'idle' | 'returned'`（仅总体在场状态，不带时间戳/活动类型/页面）
     - `eventSummary.aiPanelOpenedRecently: boolean`（120s 窗口，布尔）
     - `eventSummary.lastActionKey: 'job.run' | null`
     - `eventSummary.lastOutcome: 'succeeded' | 'failed' | null`
     - `eventSummary.lastErrorCategory: 'network' | 'timeout' | 'server' | 'unknown' | null`
     - 最多再有一个粗粒度 `presenceAgeBucket`/布尔 `userRecentlyActive`（若评审认为必要；默认不加）
   - **永久不允许进入 AI 摘要**：业务正文/响应/错误文本、文件/路径、任务名、requestId、status 精确码、duration 精确值、页面路由/URL/query/token、聊天/输入/邮件/收件箱/管理数据、键值/坐标/DOM、事件原文、reason 文本、原始日志。
   - 事件摘要只能作为普通 context 标量数据，不得作为 system prompt/工具指令/工具参数；AI 仍只能输出原 `PetIntent` 5 字段白名单 JSON，仍由前端严格校验 + PetIntentExecutor + PetLayer 门卫。
   - **AI 如何获知 active/idle/returned**：
     - v1：不直接获知（本地策略消费；PetLayer 现有直接交互仍按 `notifyInteraction` 更新既有 interaction 字段）；
     - 未来审批后：仅在正常计划内 AI 请求时附带上述粗粒度 `eventSummary.presence`，不因状态变化单独请求模型；`user:returned` 只是 presence 值，模型输出仍受白名单/冷却。
5. **AI 与本地规则冲突处理**：
   - 执行顺序保持现有：P3 先 `nextAutonomousIntent`；若返回合法 AI intent 且宿主门卫/执行成功 → 不进入策略/本地规则；若 AI 返回 null（禁用/暂停/无缓存/失败/超时/退避/不合法/冷却）或宿主拒绝/执行失败 → 尝试 P4 策略建议；无可用策略 → P5 原本地规则；**任何路径都不能跳过 `PetIntent` 白名单/宿主门禁/睡眠/交互门卫**。
   - AI 当前正在执行/`busy` 时策略不抢占；用户直接交互 P0 可正常打断既有 AI/本地动作（按 PetLayer 原逻辑），策略自身从不打断 AI/用户。
   - 策略只产生低显露动作子集，不产生 `paw/jump` 等 AI 显眼冷却统计；不修改 AI `emotion`/`lastAction`/统计。
6. **AI 不可用/超时回退**：
   - Provider 超时 4s/网络/非法 JSON/白名单禁动作/HTTP 错误 → 既有 `PetAIController.recordFailure` 退避 + 清缓存/丢弃无效结果；`scheduleNext()` 仍继续到策略/本地规则；不会卡死、不会弹错、不会重试；
   - 策略功能关闭/异常/无建议 → 原 `PetLocalRules` 完全兜底，概率/随机行为不变；AI 关闭时若未来策略未获准门禁（§12），直接退回原本地规则；
   - 所有回退路径无新增网络请求/无 `/api/ai/chat`/无新 AI API/无 SQLite/无长期记忆。

---

## 8. 短期上下文设计【设计建议】

### 8.1 是否需要独立短期上下文

**需要**，建议仅存在于 `PetBehaviorCoordinator` 实例内的内存对象（`PetBehaviorShortTermContext`），**不是** `PetState` 副本、也不是长期记忆。生命周期与 Coordinator/Runtime 绑定：

```ts
// 【设计建议】仅内存、无持久化、无历史事件数组
interface PetBehaviorShortTermContext {
  readonly schemaVersion: 1
  updatedAt: number
  // 仅安全路由模板/页面标识，不存 query/params 实际值/title/DOM
  page: {
    routeName: string | null
    routePath: string | null
    pageId: string | null
    pageActive: boolean
    pageChangedAt: number | null
  }
  // 来自 user:activity/idle/returned 的粗粒度 presence
  user: {
    presence: 'unknown' | 'active' | 'idle' | 'returned'
    lastActivityKind: string | null   // 固定枚举 UserActivityKind 之一或 null
    lastActivityAt: number | null
    idleSince: number | null
    returnedAt: number | null
    lastIdleMsBucket: 'none' | 'short' | '1m' | '5m' | 'long'
  }
  // 仅 job.run 白名单业务上下文；无正文/请求/响应/错误原文
  business: {
    lastActionKey: 'job.run' | null
    lastOutcome: 'succeeded' | 'failed' | null
    lastOutcomeAt: number | null
    lastStatusClass: '2xx' | '3xx' | '4xx' | '5xx' | 'none' | null
    lastErrorCategory: 'network' | 'timeout' | 'server' | 'unknown' | null
    inFlight: Array<{ requestId: string; startedAt: number }> // 有界 max 8，仅进程内关联
    recentTerminalIds: string[] // 有界 max 32，60s 去重
  }
  // UI 信号仅时间/固定 key 合并，无 detail
  ui: {
    aiPanelOpenedAt: number | null
    jobsChangedAt: number | null
  }
  // 冷却/限频状态（固定 key，无无限 map）
  cooldown: {
    lastProposalAt: number | null
    lastActionAt: Partial<Record<PetBehaviorAction, number>>
    lastReturnedLookAt: number | null
    lastAiPanelLookAt: number | null
    lastBusinessReactionAt: number | null
  }
}
```

### 8.2 保存内容、上限、保留时间与清理

| 项目 | 建议 |
|---|---|
| 保存内容 | 上表固定槽位；仅枚举、布尔、有限数值、安全路由模板/页面 id、有界 requestId 列表；**不保存**事件原文、body/headers/query/token/文件/任务名/错误文本/聊天/输入/坐标/DOM/自由文本 `reason` |
| 持久化 | **仅内存**；不写 `localStorage`/`sessionStorage`/`IndexedDB`/SQLite/后端/日志；刷新/重载/关闭即消失；不引入长期记忆/ring buffer 历史 |
| 最大保留时间（TTL，惰性清理） | 页面上下文：随 `route:changed`/`page:deactivated` 立即替换/清空，最长不死留；用户 presence：`active` 若 5min 无新事件→`unknown`；`returned` 标记保留 60s 后回落 `active`（若无后续事件仍按 active TTL 过期）；`idle` 30min 无事件→`unknown`；业务 outcome 10min；inFlight 120s；UI `aiPanelOpenedRecent` 120s、`jobsChangedAt` 5min；`recentTerminalIds/inFlight` 按 TTL 与容量上限裁剪 |
| 过期清理方式 | **无定时器/无轮询**：每次事件写入前与每次 `takeProposal()` 拉取时按 `now` 惰性清理过期条目；过期数据不再参与决策；不调度后台清理任务 |
| 容量上限 | pending proposal 最多 **1** 个（覆盖式/优先级替换）；inFlight 最多 8；recentTerminalIds 最多 32；待处理事件无队列（事件即时归一写入槽位）；无历史事件数组/无无限 Map；所有字符串长度上限固定（路由模板 ≤160 等，已有事件守卫保证） |
| 清理触发点 | ① `runtime:paused`/`runtime:destroyed`：清空全部上下文/pending/冷却、停止订阅；② `runtime:feature-changed`：`behaviorPolicy` 关闭→清空并停止；`activity` 关闭→清用户切片/pending；`businessEvents` 关闭→清业务/UI 切片/pending；③ `route:changed`：替换页面上下文，**清空旧页 pending/页级业务/UI 上下文**；若安全路由不满足 V1（`/login`、`/s`、`/m`、`/__unmatched__`），清空全部上下文/建议（不读取/不运行感知）；④ `page:deactivated`：清当前页 pending/页级 UI/业务上下文；⑤ 用户直接交互或宿主门卫失败：pending 丢弃（不补发）；⑥ `dispose`：幂等清空全部字段并解除全部 EventBus 订阅 |
| 防止页面切换残留 | `route:changed` 模板变化与 `page:deactivated` 均触发旧页 pending/页级业务/UI 清理；页面事件更新 `pageId/pageActive`；不把上一页的 `ai-panel-opened`/`job.run`/页面上下文带入新页面；不因旧页事件在新页生成动作 |
| 防止登出/组织切换残留 | 登出路由到 `/login` 触发安全路由不合格清理全部上下文/pending；切组织若路由模板不变，本设计不保存身份/业务标识/事件原文，且业务/UI 上下文仅短期无身份，风险极低；若未来需要显式身份重置，可在现有 `identityReset` 增加清理回调（待评审，不本阶段修改）；Runtime 销毁清空 |
| 禁止项 | 不存 SQLite/长期记忆/跨设备/跨标签；不存业务正文/聊天/文件/输入/任务内容/错误原文/requestId 长期；不建事件 replay/历史 ring（如需 Advisor 历史留待阶段 12 独立设计评审） |

---

## 9. 安全、隐私、性能风险【设计建议】

| 风险 | 触发点 | 严重度 | 设计缓解 | 验证要点 |
|---|---|---|---|---|
| 敏感内容进入行为上下文/日志/AI | 事件 payload 含业务元数据（`requestId/actionKey/status/errorCategory`）或未来错误处理不当 | 高 | Coordinator 只读取已定义枚举/标量字段，不展开/不 `JSON.stringify` 整个 payload 到日志；不存请求/响应/错误文本/路由 query；短期上下文固定 allowlist 字段；v1 不向 AI 发送任何事件摘要；未来 AI 摘要需 §7.3 评审并仅粗粒度 allowlist；无 Console/日志输出 | 单测在各事件注入哨兵文本（错误文本、query、token、文件路径、detail）断言上下文/建议/AI 请求/日志/localStorage 均无哨兵；EventBus 精确守卫已拒绝额外字段 |
| 事件被当作业务授权/工具调用 | 错误地把 `job.run`/UI signal 解释为用户命令 | 高 | 行为建议动作仅低显露展示性子集（`idle/look/sit/stretch/groom`）；不产生 Action Gateway/工具/操作/邮件/任务/网络请求；不读取业务数据；AI 输出仍严格白名单/执行器 | 测试事件组合不产生任何 API/工具/邮件调用、不改变业务状态；源码检查无业务 API/网络/工具依赖 |
| 打断用户拖拽/抛掷/菜单/一次性动作 | 事件建议直接执行或排队延迟执行 | 高 | P0/P1：PetLayer 直接交互与 `busy/dragging/menuOpen/state!=='idle'/pos.target` 硬门卫；策略只能被 `scheduleNext()` 在空闲窗口拉取；pending 过期丢弃；不创建推送执行/队列/定时器；不调用 `notifyInteraction/invalidateContext` | 单测/集成模拟拖拽/菜单/一次性动作/busy 期间事件到来→无 `takeProposal`/无动作/无状态变化；用户交互后旧 pending 不补发 |
| 睡眠被 AI/事件唤醒或覆盖 | `user:idle` 晚到、`user:returned`、`job.run` 成功、AI 意图 | 高 | `sleep` 为 P1 本地强约束；`PetBehaviorProposalSink` 与策略拒绝在 sleep 下返回 proposal；AI 白名单禁用 sleep 且宿主门卫要求 idle；策略绝不产生 sleep/唤醒；不调用 AI 控制方法 | 测试 sleep 状态下五类事件均不产生行为/不改变 state；本地 28s 睡眠规则与唤醒路径回归 65 项 |
| 事件风暴/重复触发/频率过高 | `user:activity`、重复 CustomEvent、并发 job.run、快速路由/暂停恢复 | 中 | EventBus 异常隔离 + 生产端节流；策略只更新固定上下文槽，不排队；pending 最多 1；去重键+TTL+全局限频（20s/同动作120s/3次每10min）+用户活跃/busy 抑制；长空闲不产生建议；过期惰性丢弃 | 单测 1000 次重复/突发事件后上下文大小固定、pending ≤1、建议次数 ≤上限、无内存增长；快速切换/暂停恢复测试通过 |
| 定时器/轮询/监听器泄漏或第二调度器 | 未来 Coordinator 实现中误加 timer/setInterval/回调执行 | 高 | 设计禁止 Coordinator 创建任何定时器/rAF/轮询/网络监听；只在 Runtime 能力生命周期内订阅 EventBus，`pause/dispose` 取消所有订阅；无执行回调；TTL 惰性计算；建议由 PetLayer 唯一调度器拉取 | 静态检查无 `setInterval/setTimeout/requestAnimationFrame/window.addEventListener/fetch/WebSocket`；单测 EventBus listenerCount 归零；无 timer 创建；App unmount 清理；窗口/文档监听计数不增加 |
| AI 请求频率/成本被事件放大 | 事件处理器调用 `notifyInteraction/invalidateContext` 或新 AI 接口 | 高 | 明确禁止 Coordinator 调用 AI 控制器任何方法；不订阅/不触发 AI；不新增/复用 `/api/ai/chat`；AI 上下文 v1 不变；未来摘要搭车不触发额外请求；保留现有 AI 间隔/缓存/退避/单请求锁 | 单测大量事件下 Provider `think` 调用次数不增加、AI stats 不变；AI 超时/不可用回退本地/策略测试；生产隔离无新 AI 端点 |
| 架构/状态源冲突 | 复制 `PetState`/第二调度器/直接写位置或 DOM | 高 | 政策层无 PetLayer/DOM/Canvas/Pet2D 引用；上下文是只读投影；执行仅经 PetLayer 唯一调度器 + `PetIntentExecutor`/宿主门卫；不改 `PetState`/物理/动画/坐标；不修改 PetLayer/PetAIController/PetIntentExecutor 既有行为（未来仅评审后极小接入） | 架构/静态依赖检查；spy PetLayer 状态/位置未直接被策略写；6 阶段/7.1/7.2 全量回归通过 |
| 隐私残留/跨页/登出/组织切换 | 旧页业务/UI 上下文、登出后残留 | 中 | 路由切换/页面停用清理页级/pending；不合格路由清空；runtime pause/destroy/flag off dispose 清空；不保存身份/原文；TTL 上限；仅内存 | 路由切换/登录页/分享页/卸载测试无残留建议/上下文；哨兵测试；localStorage/IndexedDB 无新增写 |
| 事件语义误判（缺 inactive/可见性/交互事件） | 把 `user:activity` 当输入、`runtime:resumed` 当返回、`business started` 当成功、`user:returned` 当唤醒 | 中 | §2/§4 明确映射；v1 仅 `returned`/`ai-panel-opened` 产生可选 `look`；生命周期/恢复不产生动作；业务 started 不产生行为；消费时配合宿主快照门卫（含 hidden/busy/state）；不基于缺失事件推断 | 事件语义表单测覆盖每个事件，特别 runtime resumed/feature-changed 引发的 user:activity、started-only、idle-after-sleep 场景 |
| 运行时行为回归/默认开关 | 默认开启或改动原 AI/本地概率/睡眠 | 高 | 新 `behaviorPolicy` 开关独立默认 false；关闭时零订阅/零上下文/零建议；不修改原 FeatureFlags 语义、`wb-pet-settings`、`PetLocalRules` 概率、AI 参数/缓存/退避；未来集成仅在开关开启且达标时生效 | 默认关闭下 65/55/31/33/7/7.1/7.2 全部回归；开关切换无泄漏；生产构建默认 false |

---

## 10. 测试计划与验收标准【设计建议】

> 以下为未来 7.3 实施时必须补齐的测试计划；本阶段不编写/不运行新测试，仅设计。要求全部使用 fake clock / 注入上下文 / 假宿主，不依赖真实等待与真实 AI 调用。

### 10.1 单元测试（纯 TS，无 Vue/DOM 依赖）

| 测试组 | 核心用例 | 验收标准（通过条件） |
|---|---|---|
| 事件语义归一 | 对 15 类事件逐一喂入；检查上下文字段与建议输出表 | 每个事件按 §2/§4 映射；不产生未定义字段；额外/未知字段/非法枚举不崩溃且忽略；哨兵文本不进入上下文/建议；`business:action-started` 不产生动作；`ai-jobs-changed` 不产生动作；`runtime:resumed`/`feature-changed` 后紧邻 `user:activity` 不误判为真实用户返回 |
| 单个事件→行为映射 | `user:returned`、`ai-panel-opened`、`user:idle`、route/page、job 三态、`runtime:*`、`feature-changed` | 仅 `user:returned`/`ai-panel-opened` 可在宿主门卫通过时生成 `look`；`user:idle`/route/page/job 三态默认无可见行为；动作仅来自 `look/sit/stretch/groom/idle`（v1 实际只 `look`）；不输出 `sleep/walk/run/jump/paw/puff`；不读/不改 `PetState`/坐标/DOM（宿主端口 spy 计数 0） |
| 优先级/冲突 | 直接交互/拖拽/菜单/busy/一次性动作/睡眠 vs 建议；AI ready vs 策略；AI 拒绝/失败 vs 策略；事件同 tick 顺序（paused/destroyed、route+page、started+terminal、returned+activity+ui） | 任一 P0/P1 条件都拦截建议（`takeProposal` 返回 null/不调用）；sleep 下所有事件无行为且不唤醒；AI ready+成功时策略不被消费；AI 无结果/拒绝后策略优先于本地；策略被拒/过期后本地规则恢复；同 tick 无重复行为/无顺序误判；策略从不调用 AI 控制方法（spy） |
| 去重/合并/冷却/频率 | 重复事件、同 requestId 重复终态、重复 UI signal、突发 1000 次、快速 returned、AI panel 重复、同动作重复、跨 10min 上限、长空闲/忙碌抑制 | 同键窗口内只更新一次上下文/只生成一个 pending；pending 始终 ≤1；全局 20s/同动作 120s/returned 60s/AI panel 60s/每 10min ≤3 次生效；TTL 15s 过期丢弃不补发；长空闲无建议；用户活跃静默窗抑制业务/普通建议；上下文大小/inFlight/终态去重表固定在设计上限，无队列/数组增长 |
| 短期上下文生命周期 | TTL 过期（active 5min/idle 30min/outcome 10min/inFlight 120s/UI 等）；route:changed/page:deactivated 清理旧页；`/login`、`/s/`、`/m`、`/__unmatched__` 清空；`runtime.paused/destroyed`、feature flag 关闭清理；`dispose` 幂等 | 过期字段惰性变 unknown/空；切页无旧页 pending/页级业务/UI 残留；不合格路由无建议/上下文；关闭/销毁后上下文为空、订阅为 0、重复 dispose 无异常；全程无 localStorage/sessionStorage/IndexedDB/网络/定时器调用（spy 断言 0） |
| FeatureFlags 集成 | `behaviorPolicy`（拟新增）默认 false；独立开关；关闭/损坏/版本不兼容；`activity/businessEvents` 关闭时对应来源上下文清空且不自动开启 | 默认 flag false 时 Coordinator 不注册 EventBus 订阅/不创建上下文/零建议；关闭只影响自身及来源切片，不暂停 Runtime/其他模块；flag 变化事件精确载荷；不把 flag 当授权 |
| AI 协同 | 大量事件突发、策略生成/执行；AI 禁用/超时/网络/非法 JSON/禁止动作/退避；策略开关关闭/异常；Provider spy | 事件突发不增加 `PetAIController` 请求次数/不调用 `notifyInteraction/invalidateContext/setEnabled`/不改 AI 缓存与 stats；AI 不可用/超时/非法时既有回退路径不卡死；策略异常被隔离并回退本地规则；AI 输出仍必须通过 `PetIntent` 白名单/宿主门卫；策略动作不进入 AI 显眼冷却统计；v1 `/api/pet/think` 请求体字段不变（如未来摘要批准则单独测试 allowlist/4KB/Go 校验） |
| 未来执行门禁（若批准实现） | `PetLayer.scheduleNext` 顺序 AI→策略→本地；AI disabled 时 policy 开关/`aiEnabled=false` 的来源门禁；宿主门卫搬运；`PetIntentExecutor` 白名单不变 | 现有 AI 路径和本地随机概率不变；门卫拒绝/策略过期时逻辑与旧实现一致；不产生第二调度器/第二 timer；`PetIntentExecutor` 原测试 55/55 不变；默认关闭时行为逐项等价旧版 |

### 10.2 App/集成测试与泄漏检查

| 测试 | 用例 | 验收标准 |
|---|---|---|
| 真实 App 生命周期集成 | 默认 flag 关闭启动；开启/关闭 `behaviorPolicy`（及来源 flags）；Runtime start/pause/resume/destroy；`/file→/todo→/file` KeepAlive、快速路由、`/login`、`/s/TOKEN?password=`、`/m`；App 真实 unmount | 默认关闭时事件监听基线不增加/无新行为；开启后仅低显露候选且受门卫/冷却；切页清除旧 pending 无跨页反应；不合格路由无建议/无残留；Runtime 销毁/卸载后订阅/上下文/pending 全部 0、无 Console Error/JS Exception/unhandled；不新增网络请求（AI/API 调用计数不变） |
| 监听器/计时器/队列泄漏 | 重复开启/关闭 100 次、快速路由/暂停恢复、1000 事件突发、重复挂载 | Coordinator EventBus 订阅数固定且 dispose/flag 关闭归 0；无新建 timer/rAF/interval（spy 断言）；window/document 监听数不增加；pending ≤1、上下文/数组固定上限；无无限队列/历史；无内存引用增长；App unmount 全清 |
| 隐私哨兵集成 | 事件 payload 注入哨兵（虽 EventBus 守卫拒绝额外字段，仍测试已有字段与未来详情）、session/query/token/file 路径/错误文本/任务 id/detail；检查上下文、建议、AI 请求体、日志、localStorage | 任何哨兵不出现在行为上下文/建议/AI 请求/Console/存储；v1 AI 请求体仅原 `context/personality` 字段无事件扩展；生产包不残留 DEV 行为调试钩子 |
| 回归套件（未来实施后） | 原有 65 项；Mock 纯逻辑 55；Mock UI 31；真实 Provider 33；真实 Provider UI 7；阶段 7.1 核心/UI；阶段 7.2 核心/UI；UI Token；`vue-tsc --noEmit`；`pnpm build`；生产 dist 隔离 | 全部通过；默认 flag 关闭下原行为逐项不退化；生产构建不含测试/DEV 探针/新 AI 接口/Mock/3D；新增行为能力默认关闭 |
| 未来执行集成（若批准） | 真实 PetLayer + 假 Provider/假事件构造：拖拽/菜单/睡眠/一次性动作期间事件到达；AI ready 与策略竞争；AI 超时回退；用户返回后 look 冷却；AI panel open 后 look 冷却 | 无打断用户交互；sleep 不被覆盖；AI 优先于策略/本地；无 AI 请求放大；动作仅低显露 `look` 且满足冷却/上限；原 65 项与 55/31 全过 |

### 10.3 验收总门槛【设计建议】

- **正确性/安全性**：满足 §4 映射与 §5 优先级；不读取/不传递敏感内容；不产生危险/夸张/未经批准动作；不改变 AI/本地/睡眠/交互既有语义；默认关闭下 100% 回归等价。
- **性能/资源**：Coordinator 0 定时器、0 轮询、0 rAF、0 DOM 监听/读取、0 网络请求、0 持久化；事件处理 O(1)；内存有界且随事件量不增长；EventBus 订阅/上下文/建议在关闭/销毁后归零。
- **可测试性**：Policy 为纯函数，可用 fake clock/宿主快照/事件 fixture 做确定性单测；所有阈值/默认值可注入配置；测试覆盖正常/边界/失败/隐私哨兵/泄漏。
- **文档/报告**：未来实施后生成 `STAGE7_3_IMPLEMENTATION_REPORT.md` 并保留本设计报告；不得直接进入阶段 8。

---

## 11. 分步骤实施计划【设计建议】

> 本阶段（7.3 设计）**不执行**以下步骤；仅作为审核通过后的实施路线。未获 §12 决策确认前不得进入代码实施，不得越过“仅报告”边界。

| 步骤 | 内容 | 拟新增/修改文件（仅规划） | 前置/禁止 | 出口验收 |
|---|---|---|---|---|
| **Step 0：设计评审与决策冻结** | 审核本报告；确认 §12 的开关命名、动作子集、执行门禁方式、AI 摘要是否延后、冷却/频率默认值、上下文清理规则、是否允许未来最小 PetLayer 接入 | 本报告（可追加评审记录；不修改业务代码） | 不自动开始实施；不修改架构文档（除非用户明确批准修正） | 用户确认 §12 关键项；明确 v1 范围 |
| **Step 1：纯策略与上下文模块** | 实现 `behavior/types.ts`、`PetBehaviorContext.ts`、`PetBehaviorPolicy.ts`（纯函数）及配置默认值；不接入 Runtime/EventBus/PetLayer；单元测试事件映射/优先级/去重/冷却/上下文 TTL/哨兵 | `frontend/src/living-pet/behavior/types.ts`、`PetBehaviorContext.ts`、`PetBehaviorPolicy.ts`（拟新增）；不修改业务/AI/PetLayer | 不引入依赖/Vue/DOM/网络/定时器/持久化；不复制 PetState | 纯逻辑单测全过（含 15 事件映射、边界、哨兵、无 timer/无 storage 断言）；不改变现有运行行为 |
| **Step 2：Coordinator + FeatureFlags 接入** | 新增 `behaviorPolicy` 独立开关默认 false（扩展 `PET_FEATURE_KEYS`/类型/守卫/FeatureFlags 默认值，注意同步调整 7.2 协议测试）；实现 `PetBehaviorCoordinator` 为 Runtime capability（事件订阅/上下文/去重冷却/单槽建议/清理）；接入 `PetRuntimeHost`/`PetRuntime` 最小生命周期；**此时不接入 PetLayer 执行，不产生可见行为** | `frontend/src/living-pet/behavior/PetBehaviorCoordinator.ts`、`runtime/FeatureFlags.ts`、`platform/events/types.ts`（新 feature key）、`runtime/PetRuntimeHost.ts`（可选能力装配）；未来 DEV 仅测试诊断 | 不修改 ActivityObserver/BusinessBridge/PetLayer/PetAIController/PetIntentExecutor；默认关闭零订阅；无 timer/轮询/队列 | Coordinator 生命周期/flag 关闭/清理/监听器泄漏测试通过；默认关闭下 7.2 测试与 65 回归不变；开关变化发精确 `runtime:feature-changed` |
| **Step 3：最小执行接入（需 §12 决策批准）** | 在 `PetLayer.scheduleNext()` 的空闲窗口按 P3→P4→P5 顺序接入只读拉取建议；只允许低显露动作子集；保持用户交互/睡眠/拖拽/菜单/门卫；若同意 `aiEnabled=false` 时可执行，评审并最小扩展宿主门禁（source 区分），保持 `PetIntentExecutor` 原机制/白名单与 AI 行为不变；不新增 timer/队列 | `adapter/types.ts` / `PetLayerAdapter.ts`（可选只读建议端口）、`components/pet/PetLayer.vue`（仅极小拉取钩子）、可能的宿主门禁窄扩展；不修改现有 `PetIntent` 外发/AI契约 | 未经 §12 确认不得修改 PetLayer/PetIntentExecutor 执行机制；禁止直接写 pos/state/DOM；禁止第二调度器；默认关闭时零行为差异；禁止修改 Go/AI API | AI/本地/睡眠/拖拽/冷却冲突单测；新 App 集成测试；65/55/31/33/7/7.1/7.2 全量回归；泄漏/生产隔离通过 |
| **Step 4（可选、默认不做）：安全 AI 事件摘要** | 仅当用户另行确认并批准修改 `/api/pet/think` 严格 Schema/前后端/提示词/测试时，增加粗粒度 `eventSummary` allowlist 并搭车正常计划请求；否则永久保持 AI 上下文不变 | 前端 `PetContext.ts`/`PetAIController` 上下文 key（如批准）、`HttpPetAIProvider` 无额外字段、Go `internal/server/aipet.go` 及测试、报告 | 必须单独立项评审；禁止敏感字段/新 AI API/`/api/ai/chat`/审计/记忆；禁止事件触发请求；不改现有 AI 预算默认值 | 隐私/Go schema/4KB/65+55+31+33+7 回归；哨兵测试；未批准则不实施 |
| **Step 5：收口报告与审核** | 汇总实际改动/测试/泄漏/隐私/回归结果；新增 `frontend/src/pet2d/docs/STAGE7_3_IMPLEMENTATION_REPORT.md`；停止等待审核 | 实施报告 | 不自动进入阶段 8；不提交/推送/部署；不改架构文档除非批准 | 全部验收项真实通过；报告透明记录未解决项 |

**每步通用禁止**：不改 Go/SQLite/AI API、不引入新依赖/3D、不改角色素材、不读 DOM/输入框/几何/页面文本、不做情绪/聊天/建议/恶作剧/邮件/Action Gateway/长期记忆、不新建第二调度器/状态机/执行器、不 Git commit/push/部署。

---

## 12. 待用户确认的架构决策【待确认】

请审核以下决策；确认前不得开始任何 7.3 代码实施。

1. **是否新增独立行为决策层与功能开关**：建议新增 `PetBehaviorPolicy`（纯函数）+ `PetBehaviorCoordinator`（Runtime capability），并新增独立 FeatureFlags key（建议名 `behaviorPolicy`，默认 false，与 `activity/businessEvents` 独立；不自动开启来源开关，不作为业务授权）。是否同意？
2. **建议输出类型与执行接入方式**：
   - 建议策略输出独立 `PetBehaviorProposal`（不是直接产出 AI `PetIntent`），动作 v1 仅 `idle/look/sit/stretch/groom`，实际默认仅使用 `look`；
   - 最终由 `PetLayer.scheduleNext()` 在空闲窗口拉取，顺序 AI(P3)→策略(P4)→本地规则(P5)；
   - **关键**：当 `settings.aiEnabled=false` 时，事件建议是否允许通过一个经评审的 source-aware 宿主门禁执行（保持 `PetIntentExecutor` 白名单/机制不变，仅区分 AI 与 local policy 的 `aiEnabled` 条件）？还是严格要求只有 AI 开启时才允许策略建议（更保守但事件理解在 AI 关闭时无效）？推荐前者（仅策略独立于 AI，但受所有安全门卫约束）；请确认。
3. **行为映射默认策略**：
   - `user:returned` → 可选一次低显露 `look`（60s 冷却、不唤醒）；
   - `business:ui-signal(ai-panel-opened)` → 可选一次低显露 `look`（60s 冷却）；
   - `user:idle`/`user:activity`/页面切换/`business:action-started/succeeded/failed`/`ai-jobs-changed` → **不产生可见行为**，仅更新上下文/抑制/供未来摘要；
   - 是否同意业务成功/失败默认完全不做可见反应（推荐；未来可另行 opt-in 低显露反应）；是否希望 `user:idle` 在清醒且空闲时允许仅 `sit`/`groom` 等静息建议，还是保持 v1 完全交给本地睡眠/规则？（推荐默认完全无事件可见行为，除两个 `look` 候选）
4. **去重/冷却/频率默认值**：是否接受 §6.2 的建议值（proposal TTL 15s、全局 20s、同动作 120s、returned/AI panel look 60s、最多 3 次/10min、业务可见反应默认关闭/预留 300s、用户活跃静默窗 10s、路由合并 1s、inFlight 120s、outcome 10min）；是否需要更保守（如全局 30s/最多 2 次每 10min）？
5. **AI 上下文与摘要**：
   - 推荐 v1 **事件不进入 `/api/pet/think`**、不改上下文 Schema/Go，AI 继续独立运行；是否同意先保持 v1 隔离，未来如需 AI 获知 active/idle/returned/业务摘要另行单独立项修改 Go + 前后端 Schema/提示词（报告 §7.3 仅提供 allowlist 草案）？
   - 还是希望作为 7.3 就批准修改 `/api/pet/think` 添加粗粒度 `eventSummary`（需你另行授权修改 Go/AI API/提示词并接受契约变更）？（推荐前者，最小权限、零 AI 契约风险）
6. **睡眠/空闲语义**：确认策略永不唤醒/覆盖本地 `sleep`；`user:idle` 到达时若已 sleep 则无行为；`user:returned` 不自动唤醒，仅在清醒 idle 且宿主门卫通过时允许 `look`；是否同意？
7. **缺失事件能力的处理**：当前没有 `user:inactive`/文档隐藏事件和 `pet.interaction` EventBus 事件；建议 7.3 v1 不新增事件/不改已有事件定义，策略仅依赖现有事件 + PetLayer 消费时只读宿主快照门卫（`busy/dragging/menuOpen/state/hostVisible/documentHidden`）；是否同意？若要求行为层精确响应隐藏/用户直接交互，是否允许在后续阶段评估新增 Adapter 快照字段或新事件（独立评审，不在本阶段）？
8. **上下文保留与清理**：确认仅内存无持久化/无历史 ring（固定槽位，TTL 见 §8.2）；路由变化清空旧页 pending/页级业务/UI 上下文，不合格路由（`/login`、`/s`、`/m`）清空全部；用户 presence 5min/30min 过期、业务结果 10min、inFlight 120s；是否接受？是否需要额外清空策略（如切组织/登出回调）？
9. **设置入口与默认体验**：建议 7.3 首批只提供 FeatureFlags 存储/DEV 测试开关，不新增复杂设置页面；未来如需要仅在现有 `pet-settings` 弹窗增加极简开关（默认关闭），是否同意？是否希望本阶段设计就包含“用户可见开关”的最小方案？
10. **模块命名/目录**：建议未来模块放 `frontend/src/living-pet/behavior/`（`PetBehaviorPolicy.ts` / `PetBehaviorCoordinator.ts` 等）；是否接受该命名/目录，或希望沿用 `brain/` / `pet2d/ai/` 命名？是否确认暂不复用/改造 `pet2d/behavior/PetBehaviorController.ts`（仅实验室，不用于正式桌宠）？

---

**阶段 7.3 设计调查完成；仅新增本报告，未修改任何业务代码或现有架构文档。已停止，等待审核；未获批准前不开始阶段 7.3 代码实施，也不进入阶段 8。**
