# Living Pet 阶段 7.3 实施报告：PetBehaviorPolicy + PetBehaviorCoordinator

> 日期：2026-12-16  
> 状态：阶段 7.3 代码实施、独立测试、全量回归与生产构建检查已全部完成；等待审核。未自行进入阶段 7.4 或阶段 8；未执行 Git commit、push、部署。  
> 设计依据：`frontend/src/pet2d/docs/STAGE7_3_DESIGN_REPORT.md`；基线：阶段 7.1、7.2、6 已正式通过。

---

## 1. 修改和新增文件清单

### 1.1 新增文件

| 文件 | 行数 | 说明 |
|---|---:|---|
| `frontend/src/living-pet/behavior/PetBehaviorProposal.ts` | 86 | 受限行为建议类型/原因码/宿主快照/保守默认配置；V1 仅允许 `look` 动作 |
| `frontend/src/living-pet/behavior/PetBehaviorPolicy.ts` | 402 | 纯逻辑策略：事件安全归一、候选判断（仅两类事件）、来源授权、pending/冷却/频率评估、宿主消费门禁 |
| `frontend/src/living-pet/behavior/PetBehaviorCoordinator.ts` | 820 | Runtime 能力协调器：事件订阅、固定槽位短期上下文、单槽 pending、路由/页面/开关/生命周期清理、只读建议 provider 桥 |
| `frontend/src/pet2d/docs/STAGE7_3_IMPLEMENTATION_REPORT.md` | — | 本实施报告 |

### 1.2 修改文件

| 文件 | 修改内容 |
|---|---|
| `frontend/src/platform/events/types.ts` | 仅在 `PET_FEATURE_KEYS` 追加 `behaviorPolicy`（原 `activity/businessEvents` 语义/事件定义/载荷形状均未改） |
| `frontend/src/living-pet/runtime/FeatureFlags.ts` | `DEFAULT_PET_FEATURE_FLAGS` 与 `createDefaultFlags` 新增 `behaviorPolicy: false`；沿用现有版本/严格布尔/损坏回退/独立持久化逻辑 |
| `frontend/src/living-pet/runtime/PetRuntimeHost.ts` | 创建并注册 `PetBehaviorCoordinator` 为 Runtime capability（`[behavior, activity, business]`）；Host 暴露 `behavior`；注册/清理行为建议 provider；未改写 Runtime/EventBus/其他能力 |
| `frontend/src/components/pet/PetLayer.vue` | 最小接入：导入 `takePetBehaviorProposal` / 快照类型；新增 `allowLocalBehaviorIntent` 标记与 `getBehaviorHostSnapshot()`；`canExecutePetIntent` 仅增加 source-aware 的本地策略放行；`scheduleNext()` 在 AI 之后、本地随机规则之前消费事件建议；未改物理/位置/边界/交互/睡眠规则 |
| `frontend/src/App.vue` | 仅在既有 DEV 探针中增加 `getBehavior` / `getBehaviorContext` 诊断方法（生产构建剥离）；更新中文注释 |

### 1.3 明确未修改

- 未修改 `PetAIController.ts`、`PetIntentExecutor.ts`、`PetLocalRules.ts`、`PetIntent.ts`、`PetContext.ts`、`PetAIProvider.ts`、`HttpPetAIProvider.ts`、`MockPetAIProvider.ts`、`Pet2D.vue`、`PetBehaviorController.ts`。
- 未修改 `/api/pet/think`、Go 后端、SQLite schema/migrations、`/api/ai/chat`、AI Prompt、AI 请求频率/缓存/超时/退避策略。
- 未修改 `PetEventBus`（`bus.ts`）、`ActivityObserver`、`BusinessBridge`、`RouteObserver`、`KeepAlivePageBoundary`、`PetLayerAdapter`、`FeatureFlags` 既有版本/键行为（仅追加新 key 默认值）；未修改任何既有事件类型/字段/产生条件。
- 未修改角色素材、依赖清单（`package.json`/`pnpm-lock.yaml`）、`.env`；未引入 3D/Three.js/GLB；未接入 UI DOM/几何/元素/物理感知、情绪/聊天/建议/恶作剧/邮件/Action Gateway/长期记忆。
- 未执行 Git commit、push、部署。

---

## 2. 模块职责及调用关系

### 2.1 模块职责

- **`PetBehaviorProposal.ts`（纯类型/常量）**
  - `PET_BEHAVIOR_ACTIONS = ['look']`；`reasonCode` 仅 `user-returned` / `ai-panel-opened`；`priority='event-suggestion'`；无坐标/自由文本/业务正文字段。
  - `PetBehaviorHostSnapshot` 只含 `enabled/hostVisible/documentHidden/roam/reducedMotion/menuOpen/dragging/busy/state/hasTarget/now` 只读字段。
  - `DEFAULT_PET_BEHAVIOR_CONFIG`：`pendingTtlMs=15000`、`globalCooldownMs=20000`、`sameActionCooldownMs=120000`、`lookCooldownMs=60000`、`maxProposalsPer10Min=3`、`proposalFrequencyWindowMs=600000`、`lookDurationMs=1600`。
  - `normalizePetBehaviorConfig()` 对非法/缺失配置字段回退默认值。

- **`PetBehaviorPolicy.ts`（纯逻辑，无 Vue/DOM/PetLayer/AI/定时器/存储依赖）**
  - `normalizeBehaviorEvent(type,payload)`：白名单化提取 10 类订阅事件的固定安全标量字段；拒绝非法/未知载荷；不复制额外字段/哨兵/自由文本/错误原文。
  - `deriveBehaviorCandidate()`：V1 **仅** `user:returned` 与 `business:ui-signal(ai-panel-opened)` 产生 `look` 候选；`user:activity`、`user:idle`、`route/page`、`job.run` 三态、`ai-jobs-changed`、`runtime:*` 等一律返回 null。
  - `isBehaviorCandidateAuthorized()`：候选来源必须与 `activity` / `businessEvents` 授权状态匹配。
  - `evaluateBehaviorProposal()`：pending 有效时拒绝覆盖（`pending-exists`）；检查全局冷却、同动作冷却、look 冷却、每 10 分钟最多 3 次；接受时生成 `proposalId/duration/createdAt/expiresAt` 并记录冷却/频率状态（纯返回新状态，不修改入参）。
  - `canConsumeBehaviorProposal()`：宿主消费门禁（见 §6）；`isBehaviorProposalExpired()`、`toIdleMsBucket()`、`toStatusClass()` 纯辅助函数。

- **`PetBehaviorCoordinator.ts`（Runtime capability）**
  - 实现 `PetRuntimeCapability`（`sync/pause/dispose`）与 `PetBehaviorProposalProvider`（`takeProposal`）。
  - 事件订阅按开关/路由惰性管理：默认 `behaviorPolicy=false` 时 0 订阅；合格路由仅策略开启时 3 个（route+page2）；再按 `activity` 增加 3 个 user 事件、按 `businessEvents` 增加 4 个 business 事件（全部来源开启共 10 个）；不合格路由仅保留 1 个 `route:changed` 订阅用于返回检测，不订阅来源/页面事件。
  - 固定槽位短期上下文：page/user/business/ui + 有界 `inFlight`（max 8）/`recentTerminals`（max 32）+ 固定 key cooldown + 最多 1 个 `pending`；不含事件历史/队列/业务正文/错误文本。
  - 事件处理只更新上下文/生成候选；**不执行动作、不调用 AI 控制器、不创建定时器/轮询/队列、不读写 DOM/存储/网络**。
  - 提供模块级窄接口 `registerPetBehaviorProposalProvider()` / `takePetBehaviorProposal(snapshot)`；`dispose()` 时清理注册槽位。

- **`PetRuntimeHost.ts` 调用关系**
  - 创建顺序：`PetEventBus`、`PetFeatureFlags`、`RouteObserver`、`PetBehaviorCoordinator`、`ActivityObserver`、`BusinessBridge`、`PetRuntime({ capabilities: [behavior, activity, business] })`。
  - Host 暴露 `behavior`；`registerPetBehaviorProposalProvider(behavior)` 在 Host 创建时绑定；Host 销毁/替换或 App 卸载时先注销 provider、取消 FeatureFlags 订阅、再 `runtime.destroy()`（发起 `capability.dispose()`）。
  - FeatureFlags 变化：Host 先发 `runtime:feature-changed`，再 `runtime.syncCapabilities()` 依次 `sync()`；`behaviorPolicy`/来源开关变化会立即在 Coordinator 内清理/重建订阅与上下文。

- **`PetLayer.vue` 调用关系（最小接入）**
  - 唯一调度器 `scheduleNext()` 在自然空闲窗口调用 `takePetBehaviorProposal(getBehaviorHostSnapshot())`；不新增独立调度入口/定时器。
  - 取得建议后构造固定 5 字段 `PetIntent`：`action='look'`、`reason=reasonCode`、`priority='low'`、`duration=proposal.durationMs`、`interruptible=true`，短暂设置 `allowLocalBehaviorIntent=true` 后调用既有 `petAIExecutor.execute(behaviorIntent)`，`finally` 复位；成功即 `return`（由既有 `playAction('look')` 完成后 `scheduleNext()`），失败则继续原有本地随机规则。
  - `PetBehaviorCoordinator` 不导入 PetLayer/DOM；PetLayer 不导入 Coordinator 单例实现，只调用窄函数 `takePetBehaviorProposal`，无循环依赖。

---

## 3. FeatureFlag 行为

- 新增独立 key：`behaviorPolicy`，位于 `wb-pet-feature-flags` version 1 的 `flags` 中，默认 **`false`**；与 `activity`、`businessEvents` 互相独立；开启 `behaviorPolicy` 不会自动开启任何来源开关，也不会开启 `settings.aiEnabled`。
- 布尔/损坏/版本兼容：
  - 仅 `storedFlags[key] === true` 为开启；字符串/数字/缺省均 false；
  - 缺失、损坏 JSON、版本不兼容、`flags` 非对象 → 全部关闭（沿用 7.2 规则）；
  - 旧的 version 1 数据缺少 `behaviorPolicy` 字段时自动兼容为 `false`，不影响已有 `activity/businessEvents`；
  - 持久化仅布尔偏好，不写任何事件/上下文内容，不修改 `wb-pet-settings`。
- 独立启停与来源授权：
  - `behaviorPolicy=false`：Coordinator `deactivateAll()`：清理全部订阅、pending、上下文、冷却；EventBus 监听 0；无建议/无行为；不暂停 Runtime、不影响 ActivityObserver/BusinessBridge/PetAIController。
  - `behaviorPolicy=true` 但 `activity=false`：不订阅/不接收/忽略 `user:*`，清除 user 上下文与对应来源 pending；`user:returned` 即使被直接派发也不会生成建议。
  - `behaviorPolicy=true` 但 `businessEvents=false`：不订阅/不接收/忽略 `business:*`，清除 business/ui 上下文与对应来源 pending；`ai-panel-opened` 不会生成建议。
  - `behaviorPolicy` 与来源均可独立从 false→true/true→false 切换，互不自动开启/关闭；一次开关变更触发一次 `runtime:feature-changed`（FeatureFlags 同值不通知）。
- 与 AI 开关解耦：`behaviorPolicy` 消费本地建议**不依赖 `settings.aiEnabled`**；AI 关闭时 Coordinator/PetLayer 仍可执行符合全部门禁的 `look`；行为策略不会修改 AI 配置/启用状态。当前未新增用户可见设置页面，仍通过独立 `wb-pet-feature-flags` 存储/既有 DEV 测试探针控制。

---

## 4. 两类事件的完整处理流程

### 4.1 `user:returned`（来源：activity）

1. `ActivityObserver`（前置条件 `activity=true`、Runtime running、V1 合格路由/可见、idle 后有效活动或隐藏恢复满足条件）在 PetEventBus 发 `user:returned {activityKind, idleMs, timestamp}`。
2. Coordinator 仅在 `behaviorPolicy=true && runtime=running && 合格路由 && activity=true` 时订阅该事件；否则不注册监听/清理上下文/不接收。
3. `handleUserReturned` → `normalizeBehaviorEvent('user:returned', payload)` 校验固定字段；更新短期上下文：
   - `user.presence='returned'`、`lastActivityKind`、`lastActivityAt=timestamp`、`returnedAt=timestamp`、`idleSince=null`、`idleMsBucket`（`short/1m/5m/long`）。
4. `deriveBehaviorCandidate` 产出固定候选：`{action:'look', reasonCode:'user-returned', sourceEventType:'user:returned', source:'activity'}`。
5. `considerCandidate` → `evaluateBehaviorProposal`：
   - 已有有效 pending → 拒绝（`pending-exists`），不覆盖不更新冷却；
   - 否则依次检查来源授权、全局 20s、同动作 120s、look 60s、每 10 分钟 3 次窗口；
   - 接受后写入唯一 `pending`（ID `behavior-N`、TTL 15s、duration 1600ms、priority `event-suggestion`、interruptible true），记录冷却/频率时间戳。
6. 后续仅在 `PetLayer.scheduleNext()` 自然 idle 窗口调用 `takePetBehaviorProposal(getBehaviorHostSnapshot())`：
   - 若过期、来源被关闭、路由不合格或宿主门禁不满足（睡眠/拖拽/busy/菜单/隐藏/禁用/不可漫游/reducedMotion/有移动目标/非 idle）→ 直接清除 pending 并返回 null，**不补执行、不排队**；
   - 全部门禁通过 → 清空 pending 并返回该建议。
7. PetLayer 构造受限 `PetIntent`，短暂放行 `allowLocalBehaviorIntent`，经既有 `PetIntentExecutor.execute()` 二次白名单校验与宿主 `canExecutePetIntent/executePetIntent` 全部门禁；`executePetIntent('look')` 调用既有 `playAction('look', duration, undefined, false)`；执行成功 return，不再走本地随机；失败/拒绝则继续原 `choosePetLocalDecision()`。
8. 不调用 `aiController.notifyInteraction/invalidateContext/notifyIntentExecuted`；不触发 AI 请求，不写 AI 统计/缓存/情绪。

### 4.2 `business:ui-signal {signalKey:'ai-panel-opened'}`（来源：businessEvents）

1. `BusinessBridge`（前置 `businessEvents=true`、Runtime running、合格路由）监听无 detail 的 `workbench:ai-open` 并映射发 `business:ui-signal {signalKey:'ai-panel-opened', timestamp}`；不修改原 CustomEvent 行为。
2. Coordinator 仅在 `behaviorPolicy && running && 合格路由 && businessEvents=true` 时订阅；否则不接收/清理上下文/不产生建议。
3. `handleUiSignal` → 安全归一化；`signalKey='ai-panel-opened'` 时更新 `ui.aiPanelOpenedAt=timestamp`；`deriveBehaviorCandidate` 产出固定候选（reason `ai-panel-opened`、sourceEventType `business:ui-signal`、action `look`）。
4. 与 `user:returned` 共用同一 pending/授权/冷却评估与单槽约束；`ai-jobs-changed` 仅更新 `ui.jobsChangedAt`，**永不产生候选/pending/可见动作**；`job.run` 的 `started/succeeded/failed` 仅更新受限 business 上下文（status class/errorCategory/outcome/inFlight 计数），同样不产生候选/pending。
5. 消费/执行流程同 §4.1；AI 关闭时只要 `behaviorPolicy+businessEvents` 授权且宿主门禁通过即可执行本地 `look`，无需 AI 开关。

---

## 5. scheduleNext 接入位置和优先级证明

### 5.1 接入位置（`PetLayer.vue`）

`scheduleNext()` 回调现有顺序保持，仅在第 679–697 行（AI 之后、本地随机之前）插入策略消费：

```ts
// 现有：早退/本地强门卫
if (!settings.enabled || !hostVisible.value || pos.dragging || document.hidden) return
if (state.value === 'sleep') return
if (state.value !== 'idle') return
const idleFor = performance.now() - pos.lastInteract
if (idleFor > 28000) { goSleep(); return }
if (!settings.roam || reduceMotion) { /* 原地待机循环 */ return }

// P3：现有 AI 就绪意图（未修改）
if (settings.aiEnabled) {
  const aiIntent = aiController.nextAutonomousIntent(getAIHostSnapshot())
  if (aiIntent) {
    const result = petAIExecutor.execute(aiIntent)
    if (result.executed) {
      aiController.notifyIntentExecuted(aiIntent)
      if (aiIntent.action === 'idle') scheduleNext()
      return
    }
  }
}

// P4：阶段 7.3 事件建议（唯一新增消费点）
const behaviorProposal = takePetBehaviorProposal(getBehaviorHostSnapshot())
if (behaviorProposal) {
  const behaviorIntent: PetIntent = {
    action: behaviorProposal.action,
    reason: behaviorProposal.reasonCode,
    priority: 'low',
    duration: behaviorProposal.durationMs,
    interruptible: true,
  }
  allowLocalBehaviorIntent = true
  try {
    const result = petAIExecutor.execute(behaviorIntent)
    if (result.executed) return
  } finally {
    allowLocalBehaviorIntent = false
  }
}

// P5：原 PetLocalRules 随机规则（未修改）
const localDecision = choosePetLocalDecision(Math.random())
...
```

### 5.2 优先级证明

| 优先级 | 实现保护证明 |
|---|---|
| **P0 用户直接交互** | PetLayer 单击/双击/拖拽/抛掷/右键菜单/键盘触摸/睡眠切换处理器未改；事件处理只写 Coordinator 状态，不调用任何 PetLayer 状态/坐标/DOM 方法；用户拖拽/菜单/一次性动作过程中 `busy/dragging/menuOpen/check` 阻止消费或使 pending 被丢弃。 |
| **P1 本地强约束** | `scheduleNext` 顶部原有启用/隐藏/拖拽/sleep/非 idle/28s 睡眠/!roam/reduceMotion 判断全部保留在策略之前；`canConsumeBehaviorProposal()` 还检查 `enabled/hostVisible/!documentHidden/roam/!reducedMotion/!menuOpen/!dragging/!busy/state==='idle'/!hasTarget`；`canExecutePetIntent` 原有门禁全部保留。 |
| **P2 页面与活动状态** | Coordinator 仅合格路由（`/login`、`/s`、`/m`、`/__unmatched__` 排除）才订阅/接收来源事件；路由切换/页面停用清 old pending/business/ui；活动/上下文仅更新固定槽位，不直接生成动作。 |
| **P3 AI 就绪意图** | `settings.aiEnabled` 时先调用既有 `aiController.nextAutonomousIntent()`；若有合法/可执行 AI intent 并执行成功则 `return`，策略 `takePetBehaviorProposal` 不会调用；策略不会调用 `notifyInteraction/invalidateContext` 影响 AI。 |
| **P4 事件建议** | 仅在 P3 未产生可执行 AI intent 后调用 `takePet...`；建议动作固定 `look`；通过 `petAIExecutor.execute()`（`PetIntentExecutor` 既有动作白名单 `isAllowedPetIntentAction` + 宿主 `canExecutePetIntent/executePetIntent`）执行；执行成功 return 并跳过本地随机。 |
| **P5 本地随机规则** | 策略功能默认关闭/无建议/过期/被拒时直接继续原 `choosePetLocalDecision()`；`PetLocalRules` 阈值 62/16/11/11 未改。 |

- **`allowLocalBehaviorIntent` 的最小影响证明**：`canExecutePetIntent` 仅将 `if (!settings.enabled || !settings.aiEnabled) return false` 改为 `if (!settings.enabled) return false; if (!settings.aiEnabled && !allowLocalBehaviorIntent) return false`；变量除策略执行那一次同步 `petAIExecutor.execute` 期间为 true 外始终 false。AI 路径在 `allowLocalBehaviorIntent=false` 时行为与之前完全等价；`PetIntentExecutor.ts` 一字未改，仍在执行前独立校验动作白名单（`invalid_intent`）并调用同一宿主端口。
- 事件不能绕过白名单：策略类型只允许 `look`；`PetIntentExecutor` 既有白名单（`sleep` 等禁止动作拒绝）仍生效；核心测试断言无效意图 `sleep` 被 `PetIntentExecutor` 拒绝且宿主未被调用。

---

## 6. 睡眠、交互、AI 优先级保护

### 6.1 睡眠保护

- PetLayer 原有 `if (state.value === 'sleep') return`、`if (idleFor > 28000) goSleep()` 逻辑完全保留，并在 scheduleNext 策略分支之前。
- Coordinator `canConsumeBehaviorProposal` 要求 `state==='idle'`，`sleep` 快照直接返回 false 并丢弃 pending；策略不产生 `sleep`、不调用 `wake/goSleep`。
- 真实 App UI 测试：通过菜单让宠物进入 `sleep`，同步发 `user:returned` 产生 pending，等待 2.3s 后 `.pet[data-state]` 仍为 `sleep`、pending 未被消费、AI 请求 0；paused/resumed/sleep 下均无 `look`。
- 既有 65 项回归覆盖本地睡眠/唤醒/菜单/拖拽/抛掷，全部通过（睡眠规则未改）。

### 6.2 交互/拖拽/抛掷/busy 保护

- PetLayer 直接交互处理器未改；拖拽/抛掷状态机、边界/物理/`resetTransientAction` 未改。
- 调度入口顶部 `pos.dragging`/`state !== 'idle'`（含 `drag/thrown`）早退；策略消费前 `busy`/`menuOpen`/`hasTarget` 等快照门禁拒绝并丢弃 pending；`canExecutePetIntent` 的 `!dragging && !menuOpen && !busy && state==='idle' && !pos.target` 保持不变。
- 核心测试对每个门禁字段逐一验证 `canConsumeBehaviorProposal=false`；事件建议只能在自然调度边界被拉取，绝不直接中断/改写当前动作。
- 真实 App UI 测试：AI 优先场景中事件 pending 存在但 AI `sit` 执行期间未产生 `look`；睡眠场景无唤醒；其余拖拽/抛掷/菜单由 65 项回归覆盖通过。

### 6.3 AI 优先级与隔离

- `PetAIController` / `PetIntentExecutor` / `PetContext` / `/api/pet/think` / Go / Prompt / 缓存 / 超时 / 退避 / 频率均未修改；事件处理器不调用 AI 控制器任何方法（无 `notifyInteraction/invalidateContext/suspend/resume/setEnabled/setProvider`，不触发/取消请求、不清缓存、不 bump contextVersion）。
- 真实 App UI 优先场景（aiEnabled=true，注入 mock provider 返回合法 `sit` 意图）：AI 缓存就绪后发 `user:returned` 产生 pending，后续自然调度先执行 AI `sit`（状态序列 `['idle','sit']`，无 `look`），`ai.stats.requests=1`、`executed>=1`、`lastAction='sit'`、provider 调用 1 次；随后事件突发（`user:returned`/`ai-panel-opened`/`user:activity`/`job.run` started+succeeded）1.2s 后 AI `requests` 仍为 1、provider 仍为 1 次。
- AI 关闭/不可用/超时/非法/禁止动作/退避回退：沿用既有 `PetAIController` 逻辑；策略不产生 AI 请求；若策略关闭/异常/无建议则原 `PetLocalRules` 继续兜底。UI 场景中 aiEnabled=false 时 `user:returned` 经策略执行本地 `look`，AI `requests=0/executed=0`、无 `/api/pet/think` 请求，证明不依赖 AI 且不开启 AI。
- 策略执行后不调用 `aiController.notifyIntentExecuted`，不改 AI `stats/emotion/lastAction/cache`；不会占用 AI 显眼动作冷却统计。

---

## 7. 冷却、去重和 TTL 实现

### 7.1 冷却/频率参数与实现位置

- 默认值（`PetBehaviorProposal.ts:55-63`，支持配置注入测试）：`pendingTtlMs=15000`、`globalCooldownMs=20000`、`sameActionCooldownMs=120000`、`lookCooldownMs=60000`、`maxProposalsPer10Min=3`、`proposalFrequencyWindowMs=600000`、`lookDurationMs=1600`。
- 评估逻辑（`PetBehaviorPolicy.ts:282-357`）：
  1. `pending` 仍有效（`now < expiresAt`）且同优先级 → 拒绝 `pending-exists`，**不覆盖**旧 pending，不改冷却；
  2. 全局冷却：`now - lastProposalAt < 20000` → 拒绝；
  3. 同动作冷却：`now - lastActionAt[action] < 120000` → 拒绝；
  4. look 冷却：`action==='look' && now - lastLookAt < 60000` → 拒绝；
  5. 频率窗口：过滤 `now - at < 600000` 的有效记录，`length >= 3` → 拒绝；
  6. 接受后才写入 pending 与新的冷却/频率状态（`lastProposalAt/lastActionAt/lastLookAt`，`recentProposalTimes` 有界 ≤3）。
- **说明**：V1 仅 `look`，因此同动作 120s 与 look 60s 双重检查同时生效，实际两次建议最小间隔受同动作 120s 约束（60s 检查仍独立保留）；任务要求的两项默认值均已实现。冷却在建议**接受入 pending 时**记录（即使随后因宿主门禁被丢弃也保守计入，避免连续重建/突发）；核心测试已验证。
- 惰性时间戳：所有过期/窗口计算基于传入 `now` / 注入 `now()`，无任何 `setTimeout/setInterval/rAF`；核心测试对被监控协调器操作包裹 `window.setTimeout/setInterval/requestAnimationFrame` 计数均为 0。

### 7.2 去重/合并/有界状态

| 项目 | 实现 |
|---|---|
| 重复事件 | 有效 pending 期间新候选被 `pending-exists` 拒绝（不覆盖）；消费后 20s/60s/120s 冷却与 3 次/10 分钟窗口阻止重复事件再生成；核心/UI 测试验证重复 `user:returned` 不生成新 pending。 |
| UI 信号 | `ai-panel-opened` 与 `user:returned` 共用 pending/冷却；重复 signal 不覆盖有效 pending；`ai-jobs-changed` 只更新上下文，不产生候选。 |
| 业务动作 | `requestId` 关联：`action-started` 入有界 `inFlight`（max 8，120s TTL）；终态 `succeeded/failed` 移除 inFlight 并用有界 `recentTerminals`（max 32，60s TTL）去重同 requestId 重复终态；任何业务动作均不产生 pending/行为。 |
| 路由/页面 | `route:changed` 清除旧页 pending/页面业务/UI 上下文；`page:deactivated` 清除页级状态（带旧 pageId 迟到忽略）；事件本身永不产生 pending。 |
| 业务上下文 | 仅固定槽位；`inFlight`/`recentTerminals` 超限裁剪最旧；无事件历史数组/无队列；无业务正文/请求 ID 对外暴露（`getContextSnapshot` 仅暴露 `inFlightCount`）。 |

### 7.3 pending 与上下文 TTL（`PetBehaviorCoordinator.ts:38-48`, `pruneExpired`）

| 项 | 默认 TTL/上限 | 行为 |
|---|---|---|
| pending | 15000ms、最多 1 个 | `now >= expiresAt` 时由任意事件/`takeProposal`/诊断惰性清除；过期直接丢弃不补执行 |
| user active presence | 300000ms（5min） | 无新活动时 presence → `unknown` |
| user returned 标记 | 60000ms | `returnedAt` 清空、presence 回落 `active`（若未超 active TTL） |
| user idle presence | 1800000ms（30min） | 无新事件时 presence → `unknown` |
| inFlight requestId | 120000ms、max 8 | 超时/超限裁剪最旧 |
| recentTerminals | 60000ms、max 32 | 去重表惰性清理/有界 |
| business outcome | 600000ms（10min） | 到期清空 last outcome/status/errorCategory |
| ui.aiPanelOpenedAt | 120000ms | 到期清空 |
| ui.jobsChangedAt | 300000ms（5min） | 到期清空 |

所有 TTL 清理只发生在事件处理、`sync`、`takeProposal`、诊断/快照读取时；无周期定时器/轮询。

---

## 8. Runtime 生命周期和上下文清理

- **Runtime 启动**：`PetRuntime.start()` 发 `runtime:started` 后 `syncCapabilities()` 调用 Coordinator `sync()`；`behaviorPolicy=false`（默认）→ 不注册任何订阅；开启且合格路由 → 按来源订阅，初始上下文为空/无 pending（`user:activity` 初始不触发候选）。
- **Runtime pause**：`PetRuntime.pause()` 调用能力 `pause()`（Coordinator `pause()` 同步卸载全部订阅、清空上下文/pending/冷却），随后发 `runtime:paused`；不调用任何 AI 方法；PetLayerAdapter 原有 AI suspend 转接不受 Coordinator 影响。核心/UI 测试验证 pause 后订阅 0/pending0/context 空，resume 后按保留的 flags 重新订阅（订阅 10、listenerCount 恢复），无旧上下文残留；AI/Activity/Business 回到原状态。
- **Runtime resume**：`runtime:resumed` 后 `syncCapabilities()` 重新评估 flags/路由；若 `behaviorPolicy` 关闭则保持 0 订阅。
- **Runtime destroy / App unmount**：Host 先注销行为建议 provider，再清理 FeatureFlags 订阅并 `runtime.destroy()`；Coordinator `dispose()` 置 `disposed=true`、卸载全部订阅、清空全部上下文/pending/冷却并清理 provider 槽位；幂等；之后 `takeProposal` 返回 null。真实 App unmount 测试确认 `Host=null`、`Adapter=null`、`EventBus listenerCount=0`、`behavior {active:false,disposed:true,subscriptions.total:0,pendingCount:0}`、context 清空、provider take 返回 null、AI `disposed=true`、无 unhandled/Console Error。
- **功能开关关闭**：
  - `behaviorPolicy=false`：清空全部订阅/上下文/pending/冷却；
  - `activity=false`：移除 3 个 user 订阅、清空 user 上下文、清除来源为 `user:returned` 的 pending；保留 business 订阅与上下文；
  - `businessEvents=false`：移除 4 个 business 订阅、清空 business/ui 上下文、清除来源为 `business:ui-signal` 的 pending；保留 activity；
  - 开关变化同步在 Host 回调内完成，无异步延迟窗口。
- **路由/页面清理**：
  - `route:changed`（安全模板变化）：清除旧页 pending、页面上下文、business/ui 上下文（`inFlight/recentTerminals` 一并清理），保留全局 user presence 与冷却；新路由合格 → 重新确保页面/来源订阅并写入安全路由模板；不合格（`/login`、`/s`、`/m`、`/__unmatched__`）→ 清空全部上下文/pending/冷却，仅保留 1 个 `route:changed` 订阅以检测返回，来源/页面订阅为 0，不接收来源事件；
  - 不合格路由返回合格：`route:changed` handler 重新订阅页面/来源（总10），页面上下文由后续 `page:activated` 建立；
  - `page:deactivated`：清页级上下文/business/ui/pending，保留 user presence/冷却；若收到旧 `pageId` 迟到 deactivated 且当前页面 pageId 不匹配则忽略，避免清除新页状态；
  - 核心测试覆盖上述全部场景及 stale pageId；UI 测试覆盖 `/login` 清理与 `/file` 返回恢复。
- 不因清理行为上下文调用/影响 `PetAIController` 生命周期；AI 开关、suspend/resume/dispose 仍由既有 PetLayer/Adapter 管理。

---

## 9. 测试用例及实际结果

### 9.1 阶段 7.3 核心独立测试（`/tmp/pet7_3_core_test.js`）

命令：`python3 -u /tmp/run_pet7_3_core_test.py 9506 http://127.0.0.1:4020`  
实际结果：**`STAGE7_3_CORE ok= True total= 91 failed= 0`**，`ERRS [] EXCS []`。

覆盖与结果：

- 配置/默认值/actions only look/配置规范化/空闲桶/状态类（全部通过）。
- 15 类事件安全归一化（支持事件 10 类归一化成功；未知/非法/非关注事件 null；额外敏感字段不被复制；候选仅 `user:returned` 与 `ai-panel-opened`）。
- 来源授权：activity/business 来源关闭时 `isBehaviorCandidateAuthorized=false`。
- 纯策略评估：首次接受契约（ID/action/reason/priority/duration/interruptible/createdAt/expiresAt/source）；有效 pending 不覆盖；过期 pending 后全局冷却；全局 20s/同动作 120s/look 60s/频率 3 次每 10min 的边界前后；默认配置下有效 look 间隔 120s；自定义 duration；无候选/未授权/非法时间拒绝。
- 宿主门禁：有效快照通过；过期拒绝；`enabled/hostVisible/documentHidden/roam/reducedMotion/menuOpen/dragging/busy/hasTarget/state(sleep/drag/thrown/look/walk)` 全部门禁拒绝；快照无 `aiEnabled` 字段且消费通过（AI 独立）。
- `PetIntentExecutor` 白名单未被绕过：允许 look；禁止 sleep；宿主门禁调用计数；`PetLocalRules` 原阈值和 AI 默认参数（4s/60s）未改。
- FeatureFlags behaviorPolicy：key 列表、默认 false、旧 v1 缺字段兼容 false、严格布尔、独立不自动开启来源、持久化格式、`runtime:feature-changed` 接受 `behaviorPolicy` 拒绝未知 feature。
- Coordinator 完整流程：
  - 默认关闭零订阅/零事件/pending0；
  - 仅 policy（来源关闭）3 个路由/页面订阅，不接收来源事件；
  - 仅 activity（6 订阅）：activity 无行为、business 忽略、`user:returned` 生成 look pending 并消费、重复/冷却/120s 后/第三/第四次频率上限/10min 窗口、有效 pending 不被覆盖、`user:idle` 清 pending 且无行为；
  - 仅 business（7 订阅）：user 忽略、`ai-jobs-changed` 无行为、`started/succeeded/failed` 只更新上下文、重复终态忽略、`ai-panel-opened` 生成 look、inFlight max8/120s TTL；
  - 路由切换清理 page/business/ui/pending 保留 user/冷却，旧页迟到 deactivated 忽略，page deactivated 清理，`/login` 清空且仅 route1 订阅/忽略来源，回 `/file` 恢复10 订阅；
  - 来源开关独立关闭/behaviorPolicy 关闭清理；pause/destroy/重复 dispose 清理与幂等；上下文/TTL 全部边界；provider 注册/消费/注销；无 timers/interval/rAF/localStorage 写入。
- 源码注释静态检查在测试外执行；核心测试最后一项为占位检查，实际外部扫描显示新增/修改文件无纯英文注释。

### 9.2 阶段 7.3 真实 App UI 集成测试（`/tmp/test_pet7_3_ui.py`）

命令：`python3 -u /tmp/test_pet7_3_ui.py 9507 http://127.0.0.1:4020`  
实际结果：**`DONE ok= True total= 20 failed= []`**，`ERRS [] EXCS []`；真实 `App.vue` + `PetLayer` + `RuntimeHost` + 三模块，仅 mock 业务 API。

覆盖与结果：

1. 初始 pet ready、AI 关闭、三 flags 默认 false、behavior inactive/订阅0。
2. 启用 activity/businessEvents/behaviorPolicy：订阅账本 `route1+page2+user3+business4=10`，EventBus listenerCount=15(测试订阅)+3+1+10=29，存储格式精确三布尔，AI 仍 disabled/requests0。
3. **AI 关闭本地 look 端到端**：`user:returned` 产生 pending look（reason user-returned）→ 自然调度窗口执行，`.pet[data-state]` 出现 `look`，pending 清零，`__petAI.stats.requests=0/executed=0`，无 `/api/pet/think` 请求。
4. 重复 `user:returned` 在冷却内不生成 pending（0）。
5. Runtime pause/resume：pause 清空 behavior 订阅0/pending0/context，Activity/Business 清理；resume 恢复 behavior 10 订阅、总监听 29；runtime running；flags 保留。
6. 开关清理/独立：behaviorPolicy 关闭清空 pending/context/订阅且 Activity/Business/Runtime 正常；仅关 activity 清 user 上下文/pending 且 business 保留4订阅；仅关 business 清 business/ui/pending 且 activity 保留3订阅；恢复后订阅10。
7. `business:ui-signal(ai-panel-opened)` 产生 pending look 并执行，AI 请求0；`ai-jobs-changed` 只更新上下文无 pending。
8. `/login` 不合格路由：behavior inactive/routeEligible=false/仅 route1 订阅、pending0/context 清空、Activity 输入监听0/Business UI监听0、总监听 15+5=20；源事件不产生 pending；返回 `/file` 恢复 behavior10/Activity active/Business active/总监听29、Runtime 同 ID。
9. **睡眠保护**：通过菜单点击“让它休息”进入 `sleep`；发 `user:returned` 产生 pending 后等待 2.3s，宠物保持 `sleep`、未执行 look、AI 请求0。
10. **AI 合法意图优先**（reload 后 aiEnabled=true、flags 持久化 true、注入 mock provider）：AI 单请求缓存 `sit`；发 `user:returned` 产生 pending；自然调度先执行 AI `sit`（状态序列从 idle→`sit`，无 `look`），`stats.executed>=1/lastAction='sit'/requests=1`、provider 调用1；随后事件突发 5 个事件，1.2s 后 AI 请求仍为1、provider 调用仍为1，无 `/api/pet/think` 请求。
11. 真实 App unmount：behavior 清理（disposed true/active false/订阅0/pending0/context 清空）、Host/Adapter null、EventBus listenerCount0、provider take 返回 null、AI disposed、`__petRuntime`/`__petAI` 删除、无 unhandled、无 Console Error/JS Exception。

### 9.3 测试说明

- 测试脚本沿用项目既有 Vite dev + Headless Chrome CDP 方式（位于 `/tmp/`），未引入新依赖；未修改 7.1 测试；7.2 测试仅因新增 `behaviorPolicy` key 更新了硬编码 FeatureFlags key/默认状态/存储 JSON 断言（不删减任何行为检查），结果仍全部通过（见 §10）。
- 睡眠、拖拽/抛掷/busy、既有 65 项行为通过核心门禁单测 + 真实 UI 睡眠场景 + 65 项回归共同证明；未另加直接拖拽 UI 新用例，避免修改或重复旧测试。

---

## 10. 全量回归结果

| 测试 | 实际结果 |
|---|---|
| 阶段 7.3 核心独立测试 | **通过：91/91**，`ERRS [] EXCS []` |
| 阶段 7.3 真实 App UI 集成测试 | **通过：20/20**，`ERRS [] EXCS []` |
| 阶段 7.2 核心测试 | **通过：83/83**，`ERRS [] EXCS []`（仅 `feature_keys_exact`/FeatureFlags 默认/存储/回退等断言按新增 `behaviorPolicy` 更新，其余检查未改） |
| 阶段 7.2 真实 App UI 测试 | **通过：29/29**，`ERRS [] EXCS []`（仅默认 flags/存储 JSON 期望增加 `behaviorPolicy:false`，行为检查未删减） |
| 阶段 7.1 核心测试 | **通过：50/50**，`ERRS [] EXCS []`（原样） |
| 阶段 7.1 真实 App UI 测试 | **通过：14/14**，`ERRS [] EXCS []`（原样） |
| Mock 纯逻辑测试 | **通过：55/55**，`ERRS [] EXCS []` |
| Mock UI 测试 | **通过：31/31**，`no_console_errors []`、`no_js_exceptions []` |
| 真实 Provider 专项测试 | **通过：33/33**，`ERRS [] EXCS []` |
| 真实 Provider UI 测试 | **通过：7/7**，`ERRS [] EXCS []` |
| 原有 65 项桌宠回归 | **通过：65/65**，`RECORD console {"errors": [], "warnings": [], "exceptions": []}` |
| UI Token 检查 | **通过**（exit 0）：`UI 设计系统门禁通过：无硬编码颜色、无业务侧 Element Plus 直引、无 legacy 控件类` |
| `vue-tsc --noEmit` | **通过**（exit 0） |
| `pnpm build` | **通过**（exit 0）：`✓ built in 15.77s` |

### 生产构建隔离检查（最终构建 `frontend/dist`）

- 仅 11 张 `calico-cat` WebP；禁止文件（`.glb`/`pet2d-lab.html`/`*usagi*`/`*trump*`/`*character-design*`/`*sprite-pet*`）= **0**。
- 测试/DEV 探针：`__petRuntime`:0、`__petAI`:0、`__pet73`:0、`__pet72`:0、`getBehavior:`:0、`getBehaviorContext`:0、`MockPetAIProvider`:0、`mock network error`:0、`pet2d-lab`:0、`pet2d-local`:0、`GLTFLoader`:0、`three.module`:0、`ui-test-provider`:0、`ui-ai-priority`:0、`SENTINEL`:0。
- `getBehavior` 子串命中 1 仅来自既有 `Pet2D` 的 `getBehaviorClipDurationMs`（已确认上下文），非新增测试探针。
- 新功能生产代码存在：`behaviorPolicy`:1、`user-returned`:1、`ai-panel-opened`:1、`pendingTtlMs`:1、`user:activity`:1、`/api/pet/think`:1（既有真实接口，保持存在且未修改）；无测试专用代码/新 AI 接口。

---

## 11. 未完成事项和已知风险

1. **V1 行为范围严格受限**：仅 `user:returned` 与 `business:ui-signal(ai-panel-opened)` 会产生 `look` 建议；`user:activity`、`user:idle`、路由/页面、`job.run` 三态、`ai-jobs-changed` 只更新上下文/清理，不产生任何可见行为；未实现 `sit/stretch/groom/walk/run/paw/jump/sleep` 等建议（按任务书禁止）。
2. **冷却参数叠加语义**：`sameActionCooldownMs=120000` 与 `lookCooldownMs=60000` 同时检查；V1 仅 `look`，因此有效最小建议间隔为 120s（60s 检查仍独立保留）。这是按任务书“采用设计报告默认值”的保守实现；若后续意图是 `look` 使用 60s 覆盖同动作 120s，需要评审调整策略检查优先级/配置。
3. **无用户可视设置入口**：`behaviorPolicy` 默认 false；当前通过 `wb-pet-feature-flags` 本地存储/DEV 测试探针控制，未新增复杂设置页面；后续若需用户开关可在既有 pet settings 弹窗极简扩展（另行评审）。
4. **不合格路由内部路由订阅**：与 7.2 的 Activity/Business 模式一致，`behaviorPolicy` 开启且 Runtime running 时在 `/login`、`/s/`、`/m` 仅保留 1 个 `route:changed` 订阅用于恢复合格路由；来源/页面订阅 0、上下文/pending 空、无 window/document 监听、无定时器/请求；若要求连该内部路由订阅也为 0，需要 Host 级路由门控扩展评审。
5. **事件缺失边界**：仍无 `user:inactive`/文档隐藏 EventBus 事件与 `pet.interaction` 事件；Coordinator 接受事件时不知道宿主实时拖拽/睡眠状态，依赖 PetLayer 消费时只读快照门禁并在此情况下丢弃 pending（不补执行）；极端情况下睡眠/拖拽期间产生的 pending 会在宿主门禁失败时被丢弃，可能浪费冷却计数（保守、无安全/隐私风险）。
6. **AI 事件摘要未实现**：按任务书明确隔离，未修改 `/api/pet/think`、Go、`PetContext` Schema、Prompt、频率/缓存/超时/退避；事件不会直接进入 AI 上下文；AI 仍然只感知既有上下文/直接交互，按设计未来如需事件摘要另行立项评审。
7. **AI 在途请求与策略**：若 AI 已启用但当前无已就绪合法意图（例如请求在途或失败回退），策略建议可能在下一次自然空闲窗口被消费；策略不取消/不干扰 AI 请求与缓存；当 AI 有就绪缓存意图时已由真实 UI 测试验证 AI 优先。若未来要求“AI in-flight 时也抑制策略”，可在策略或宿主快照增加只读 `aiInFlight` 信号（当前未修改 AI 控制器）。
8. **测试脚本位置**：新增 7.3 核心/UI 脚本仍位于 `/tmp/`（与历史阶段一致），未纳入仓库/CI；7.2 测试为适配新 FeatureFlags key 做了最小断言更新；Go 未改动，未新增/重跑 Go 测试（原有 Go 测试不受影响，本阶段未运行）。
9. **已知正常行为**：路由切换/页面停用清空 page/business/ui/pending 但保留 user presence 与冷却；`behaviorPolicy`/来源关闭、pause、destroy 清空全部上下文/冷却；pending 接受即计入冷却与频率；这些均为保守设计决策，已由核心/UI 测试覆盖。

---

## 12. 明确确认没有修改禁止范围内的功能

- **未修改 PetLayer 既有物理、位置、边界、拖拽、抛掷、交互、菜单、睡眠/唤醒规则**：仅新增导入、只读快照辅助函数、`allowLocalBehaviorIntent` 临时门卫标志、`scheduleNext()` 中 AI 后/本地随机前的有限建议消费分支；`PetLayer.vue` 未被重写或大幅调整（相对 7.2 的增量仅上述几处）。
- **未修改 `PetAIController`、`PetIntentExecutor` 既有职责和行为规则**：两文件零改动；AI 频率/缓存/超时/退避/统计/情绪/白名单/宿主门禁在非策略放行期间与旧版完全一致；仍通过 `PetIntentExecutor.execute()` 白名单执行。
- **未修改 EventBus 既有事件语义**：`bus.ts` 零改动；15 类事件名称/载荷/触发条件/校验/去重/异常隔离未变；仅在 `platform/events/types.ts` 的 `PET_FEATURE_KEYS` 追加 `behaviorPolicy`（新功能开关必需），并保持 `runtime:feature-changed` 校验兼容旧 2 key。
- **未修改 `ActivityObserver`、`BusinessBridge` 既有事件语义**：两文件零改动；`FeatureFlags` 仅追加默认关闭的 `behaviorPolicy` 并沿用原版本/严格布尔/回退逻辑。
- **未修改 `/api/pet/think`、Go 后端、SQLite Schema/migrations、AI Prompt、`PetContext` Schema、AI API**：无相关文件改动；未复用 `/api/ai/chat`；未新增 AI 接口/请求。
- **未新增依赖、3D、素材、UI DOM/几何/元素/物理感知、情绪/聊天/建议/恶作剧/邮件/Action Gateway/长期记忆**：无相关文件改动；未创建未来阶段空模块；未新增用户可见设置页面。
- **未执行 Git commit / push / 部署**：仅工作区代码与文档变更。

---

**阶段 7.3 实施完成，已停止，等待审核；未自行进入阶段 7.4 或阶段 8。**
