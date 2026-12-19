# 阶段 10：Living Pet 产品能力规划与架构路线设计

> 文档类型：设计/规划报告（只修改本文档，不修改任何生产代码、测试、配置、依赖、既有架构文档或 9.2B 归档报告）。
> 编写日期：2026-12-17。
> 修订记录：2026-12-17 按阶段 10 审核意见修订（动作权限分层、Action Gateway 收紧、10.1 工作包拆分、发布/开发门禁区分）；同日按最终审查报告修订（第 9 节门禁口径统一、§4.3 生命周期图按源码修正、rAF/RouteObserver/CI 表述修正）。
> 授权范围：只读调研、产品能力分析、架构设计、阶段路线规划、新增/修订本报告。
> 停止条件：报告完成后停止，等待用户审核；不自行开始 10.1 或任何功能实施。

---

## 0. 证据口径与阅读说明

本报告的结论以**当前源码**为第一证据，文档为第二证据。旧设计文档（尤其是 `docs/LIVING_PET_ARCHITECTURE_V2.md`）中大量内容使用【规划】标记，描述的是 V2.1 目标态而非已实现态；**不得据此认定某能力已经落地**。

报告使用的状态词：

| 状态词 | 含义 |
|---|---|
| 【已实现】 | 当前源码中存在可直接指认的实现，并有 9.2B 验收/测试证据。 |
| 【部分实现】 | 源码存在骨架或受限版本，但能力不完整、无用户开关、或验收为有条件/缺实测。 |
| 【未实现】 | 源码中无实现，只在规划文档中作为目标出现。 |
| 【UNKNOWN】 | 源码/测试有实现或记录，但缺真实环境实测、人工验证或明确结论；不自动等于"新功能开发阻塞"。 |
| 【已固化边界/红线】 | 架构决策或 9.2B 验收明确禁止，路线图必须遵守。 |

主要证据来源：

- 源码：`frontend/src/components/pet/PetLayer.vue`、`frontend/src/pet2d/**`、`frontend/src/living-pet/**`、`frontend/src/platform/events/**`。
- 架构：`docs/LIVING_PET_ARCHITECTURE_V2.md`（V2.1，2026-12-16）。
- 验收：`frontend/src/pet2d/docs/STAGE9_2B_FINAL_ACCEPTANCE_REPORT.md`（2026-12-17，HEAD `43011a0`，结论为**有条件通过/有条件技术归档**）。
- 实现/测试：`STAGE9_2B_R1~R5`、`STAGE9_1_DESIGN_REPORT.md`、`STAGE9_FEASIBILITY_REPORT.md`、`STAGE9_2_FINAL_AUDIT_REPORT.md`。

---

## 1. 当前产品能力盘点

### 1.1 系统组成

当前系统已形成"**一个权威 + 一个渲染 + 三条建议输入 + 一组感知源**"的结构：

- 唯一控制权威：`PetLayer.vue`。
- 唯一渲染：`Pet2D.vue`（controlled 受控模式）。
- 三条建议输入：行为提案（`PetBehaviorCoordinator`）、AI 意图（`PetAIController`）、几何移动建议（`UIWorldMoveSuggestionProvider`）。
- 感知源：`RouteObserver`、`ActivityObserver`、`BusinessBridge`、`UIWorldObserver`，统一经 `PetEventBus` 或直接只读快照接入。
- 生命周期：`PetRuntime` / `PetRuntimeHost`，五个默认关闭的功能开关（`FeatureFlags`）。

### 1.2 位置、物理与交互（PetLayer）

【已实现】`PetLayer.vue` 是位置、物理、边界、交互的唯一权威：

- 物理常量：`PET_W=44`、`PET_H=45.5`、`EDGE_PAD=10`、`TOP_SAFE=84`、`GRAVITY=2400`。
- 自有定时器：`nextTimer`、`speechTimer`、`clickTimer`、`actionTimer`、`wakeSpeechTimer`、`posSaveTimer`；自有 rAF 循环（位置/物理循环）：`startLoop`/`stopLoop`/`loop`。
- 交互：单击/触摸（220ms `clickTimer`）、双击（`happyJump`）、拖拽（位移 >5px 起）、抛掷（释放速度 >260px/s）、`pointercancel` 清理、键盘 Enter/Space 触摸、右键菜单。**无长按检测**。
- 所有外部建议（AI 意图、行为提案、几何移动建议）都在 PetLayer 内做最终校验后消费，不存在第二个执行者。
- `onMounted` 注册 adapter、恢复位置/角色/AI；`onUnmounted` 释放 adapter/AI、取消 rAF 与全部定时器、移除全部监听。

### 1.3 渲染（Pet2D）

【已实现】`Pet2D.vue` 在生产路径为纯渲染：

- controlled 模式由 PetLayer 传入 `behavior/facing/lookX/lookY/pressed`；此模式下不创建内部 `PetBehaviorController`/`PetInteractionController`，不绑定指针，不控制位置。
- `AnimationPlayer` 负责逐帧时长、非均匀帧查找、crossfade、one-shot 完成通知与图层合成；`SpriteRenderer` 为 Canvas 2D，DPR 上限 2，带矢量回退。
- Pet2D 自带一个 rAF，但在受控模式下只推进 `AnimationPlayer.advance()` 并重绘——这是**动画渲染循环**，不是行为调度器。当前系统有两个既有 rAF 循环：PetLayer 位置/物理循环与 Pet2D 动画渲染循环；路线图禁止新增第三套循环或行为调度器（9.2B 门禁已确认"未引入第二套 rAF"仅指行为调度层）。

### 1.4 Runtime、FeatureFlags 与 EventBus

【已实现】：

- `PetRuntime` 状态：`created|running|paused|destroyed`，单活跃实例守卫；`pause()`/`resume()` 仅由显式调用触发（页面隐藏与 FeatureFlag 变化不改变 Runtime 状态，见 §4.3）；`destroy()` 停止 RouteObserver、释放能力、`events.clear()` 一次。明确不控制 DOM/坐标/物理/动画，不直接调用 AI 模型。
- `PetRuntimeHost` 单例 `ensurePetRuntimeHost` 创建 EventBus、FeatureFlags、RouteObserver，再创建 behavior/activity/business/world 能力，能力数组为 `[behavior, activity, business, world]`；开关变化发 `runtime:feature-changed` 并 `syncCapabilities()`；含 adapter registry 订阅与 `destroyPetRuntimeHost` 释放。
- `FeatureFlags`：存储键 `wb-pet-feature-flags`，v1，五个开关 `activity`、`businessEvents`、`behaviorPolicy`、`uiWorldGeometry`、`uiWorldMove`，**全部默认 false**；损坏数据一律回退全关。
- `PetEventBus`：`on/off/emit/clear/listenerCount`，处理器 `Set` 去重、快照迭代、异常隔离、严格载荷白名单校验。

### 1.5 感知层

【已实现；`RouteObserver` 随 Runtime 生命周期启动/停止，其余感知能力受各自 FeatureFlag（默认关闭）门控】：

- `RouteObserver`：随 `PetRuntime.start()` 启动、`stop()`/`destroy()` 停止（不受 FeatureFlags 门控）；`router.afterEach` → `route:changed`；page activated/deactivated；仅使用**匹配到的路由模板**，不含 query/params；`stop()` 移除 hook。
- `KeepAlivePageBoundary`：透明 VNode 包装，`onActivated/onDeactivated` 去重产生活跃/非活跃事件。
- `ActivityObserver`：只监听 `pointerdown`、`keydown`、`wheel`、`scroll`、`touchstart`、`focusin`（+ `visibilitychange`），回调**显式忽略事件字段**；无 pointermove、无 rAF、无轮询；单个 one-shot idle 定时器；产出 `user:activity`/`user:idle`/`user:returned`。
- `BusinessBridge`：无 fetch/XHR 猴子补丁；只传递两类白名单 UI CustomEvent（`workbench:ai-open → ai-panel-opened`、`aijobs:changed → ai-jobs-changed`）与 job-run 动作事件；`detail` 非空的事件被丢弃。
- 路由资格：排除 `/login`、`/s*`、`/m*`、`/__unmatched__`；挂载但隐藏的 adapter 也排除。

### 1.6 行为建议层

【已实现，但范围极窄】：

- `PetBehaviorProposal`：动作词表**只有 `look`**；来源只接受 `user:returned`、`business:ui-signal(ai-panel-opened)`；默认 TTL 15s、全局冷却 20s、同行动冷却 120s、look 冷却 60s、10 分钟最多 3 次、duration 1600ms。
- `PetBehaviorPolicy`：候选生成、来源鉴权、拒绝原因、消费门禁（必须 `state==='idle'`、无目标/拖拽/忙碌/菜单、roam 开、reducedMotion 关）。
- `PetBehaviorCoordinator`：10 个事件处理器，无自有定时器；`takeProposal()` 机会式消费至多一个待处理提案。
- **不能移动桌宠**：提案由 PetLayer 转成 `PetIntent` 后经 `PetIntentExecutor` 执行。

### 1.7 UIWorld 几何层

【已实现，受限，验收有条件】：

- `UIWorldObserver`：受 `uiWorldGeometry` + runtime running + pet enabled 门控；路由模式 `whitelist`（仅 `/`）、`layout-only`（`/file`、`/todo`）、`disabled`（`/inbox`、`/admin`、`/jobs`、`/runs`、`/runs/:id`）；仅通过 `data-living-pet-world-id`/`data-living-pet-role`/`data-living-pet-surface` 显式标记或 `.main` 布局壳识别。
- 快照字段严格有限：`schemaVersion`、`revision`、`pageEpoch`、`capturedAt`、`viewport{width,height}`、`contentArea`、`contentScrollMoved`、`regions[{regionId,kind,rect,clipState}]`；深冻结；坐标量化到 8px；只经 `getSnapshot()` 暴露。
- 监听器：`ResizeObserver` + `IntersectionObserver`、布局根/祖先 passive scroll、window resize、visibilitychange，100ms 防抖单定时器。**无 MutationObserver、无 rAF、无轮询**。
- `UIWorldMoveSuggestionProvider`：受 `uiWorldGeometry && uiWorldMove` 双开关门控；快照最大年龄 5000ms、建议 TTL 4000ms；只产出 `contentArea` 内单一 `{x,y}` 目标；PetLayer 再次校验边界/障碍后调用 `startWalk()`。R4 增加了按需刷新（`requestRefresh`），复用同一 100ms 定时器与代际隔离。

### 1.8 AI 层

【已实现，但仅"建议"】：

- 允许动作：`idle,look,walk,run,sit,groom,stretch,paw,jump`；禁止 `drag,thrown,touch,puff,pounce,sleep`。
- `PetAIController`：**不新建独立行为调度器**（无第二套行为调度器），由 PetLayer 的 `scheduleNext()` 驱动；3–5 分钟常规间隔、60s 最小请求间隔、3s 防抖、4s 超时、2 分钟缓存、5 分钟显眼动作冷却、30/60/120/300s 退避；单飞行锁 + abort + 超时 + 过期上下文失效。
- 默认生产 Provider 为 `HttpPetAIProvider`（`POST /api/pet/think`，4s 硬超时），后端 `internal/server/aipet.go` 与限流 `aipet_ratelimit.go` 已存在并有测试；失败/超时/未登录回退 `PetLocalRules`（walk<0.62、sit<0.78、stretch<0.89、否则 groom）。`MockPetAIProvider` 仅 DEV/测试注入。
- `CALICO_CAT_PERSONALITY` 已存在并接入 Controller：包含 `traits` 与 `conspicuousActions`，参与 AI prompt 与显眼动作冷却；**但尚未驱动本地行为选择，也未按时段/活动变化**。
- AI 不能控制位置：context 只有粗粒度状态桶；host gate 拒绝非 idle/拖拽/菜单等状态；walk/run 目标由 PetLayer 的 `safeTarget()` 本地选择。

### 1.9 设置面板

【已实现】PetLayer 弹窗暴露：`启用桌面宠物`、角色、`允许自由漫游`、`页面几何感知`（`uiWorldGeometry`）、`内容区自主移动`（`uiWorldMove`）、`AI 自主思考`、`静音`、重置位置。

设置默认值（`wb-pet-settings`）：`启用桌面宠物` false、`AI 自主思考` false、`允许自由漫游` true、`静音` false；与五个 FeatureFlags（默认 false）相互独立，不混淆。

【缺口】`activity`、`businessEvents`、`behaviorPolicy` 三个开关**无用户可见开关**，只能通过 DEV 调试钩子 `window.__petRuntime.setFeatureFlag()` 或 localStorage 设置。这是 P2/P6 必须补齐的用户控制缺口。

### 1.10 动画素材

【已实现】`calico-cat` 是唯一正式角色，11 个真实 clip：`idle`24f、`walk`12f、`run`10f、`sleep`12f、`look`12f、`sit`12f、`jump`14f、`paw`10f、`groom`16f、`stretch`14f、`drag`8f。别名：`click→paw`、`touch→paw`、`think→look`、`pounce→jump`、`puff→idle`、`thrown→jump`、`crouch→sleep`。one-shot（fallback idle）：jump/paw/stretch。帧尺寸 352×352，总计约 2.3MB。

### 1.11 后端

【已实现】`/api/pet/think` 在 Go 后端注册（`internal/server/routes.go`、`server.go`），含限流与测试；这是 AI"建议"通道，不写 `ai_runs`/审计/聊天/记忆/SQLite。

### 1.12 动作权限分层（以 sleep 为例）

`sleep` 必须区分**动画素材层、本地行为层、AI 意图层**三个层次，三者权限互不推导：

| 层次 | sleep 是否可用 | 源码证据 |
|---|---|---|
| 动画素材层 | 可用：`calico-cat` 有 `sleep` clip（12 帧）与 `crouch→sleep` 别名 | `assets/calico-cat/manifest.json` |
| 本地行为层（生产） | **可产生**：`PetLayer.scheduleNext()` 在 `idleFor > 28000ms` 时调用 `goSleep()`；右键菜单"让它休息"也调用 `goSleep()`。注意 `PetBehaviorPolicy` 行为提案层目前只产出 `look`，不产出 `sleep` | `PetLayer.vue` `scheduleNext()`/`goSleep()`；`PetBehaviorProposal.ts` `PET_BEHAVIOR_ACTIONS=['look']` |
| AI 意图层 | **禁止**：`PetIntent` 的 `PET_AI_FORBIDDEN_ACTIONS` 含 `sleep`，注释明确"sleep 仅允许本地超时触发" | `pet2d/ai/PetIntent.ts` |

**约束**：本地行为层扩展（例如 10.3 把 sleep 纳入策略/时段倾向）**不得**扩大 AI 白名单；AI `PetIntent` 继续禁止 `sleep`（及 `drag/thrown/touch/puff/pounce`）。三层权限分别评审、分别测试。

---

## 2. 已实现 / 部分实现 / 未实现能力矩阵

| 能力 | 状态 | 关键证据 / 说明 |
|---|---|---|
| 2D Canvas 桌宠、calico-cat 11 clip、唯一权威 PetLayer、受控 Pet2D | 已实现 | `PetLayer.vue`、`Pet2D.vue`、`manifest.json` |
| 单击/双击/拖拽/抛掷/键盘/右键菜单 | 已实现 | PetLayer 指针与键盘处理器；无长按 |
| Runtime/Host 生命周期、EventBus、5 个默认关闭开关 | 已实现 | `PetRuntime.ts`、`PetRuntimeHost.ts`、`FeatureFlags.ts` |
| Route/Activity/Business 感知与脱敏白名单 | 已实现 | `awareness/*`、`platform/events/bus.ts` |
| 行为提案（仅 `look`，来源仅 2 类） | 部分实现 | `PetBehaviorProposal.ts`、`PetBehaviorPolicy.ts` |
| sleep 动作三层权限（素材可用 / 本地可触发 / AI 禁止） | 已实现（分层） | `manifest.json` sleep clip；`PetLayer.scheduleNext()` idle≈28s→`goSleep()`；`PetIntent` 禁止 sleep |
| UIWorld 只读快照 + 单一目标移动建议 | 部分实现（有条件通过） | 双开关、8px 量化、TTL；R4 后缺人工复验 |
| AI think 端到端 + 本地规则回退 + 意图白名单 + 超时/退避 | 部分实现（能力在，缺建议治理与拒绝冷却） | `PetAIController.ts`、`HttpPetAIProvider.ts`、`internal/server/aipet.go` |
| `CALICO_CAT_PERSONALITY` traits | 部分实现 | 仅用于 AI prompt/显眼动作冷却，未驱动本地行为与时段差异 |
| 用户可见的感知开关 | 部分实现 | 仅 geometry/move 两个开关有 UI；另三个为 DEV-only |
| 长按、时段/情绪化行为、自然行为衔接 | 未实现 | 源码无长按检测、无 daypart/情绪调度 |
| Workbench 业务事件互动（任务完成/状态变化提醒） | 未实现 | BusinessBridge 仅 2 类 UI 信号 + job-run 动作 |
| AI 主动建议的白名单治理、拒绝后冷却、动作意图校验 | 未实现（规划于 10.5） | 现有 `PetIntent` 校验/执行器可复用；建议治理与拒绝冷却未建 |
| 重要业务操作确认闭环 | 未证明/未实现 | 当前源码无完整确认闭环；不在 10.5 范围，未来真实需求时单独设计 |
| Overlay 视觉恶作剧 / 与面板视觉互动 | 未实现 | V2.1【规划】，源码无 Overlay 渲染 |
| 3D、第二行为调度器、全局 MutationObserver、轮询、AI 读快照/控位置 | 未实现且为红线 | 9.2B 验收 §6 与 V2.1 ADR 明确禁止 |
| 真实后端 E2E、CI、长跑性能基准、人工桌面验收 | 部分实现/缺失 | 9.2B 遗留项，R4/R5 用 mock `/api/*` |

---

## 3. 六个产品方向的需求分析

### 3.1 P1：桌宠个性与生命感

**现状判断**：素材层已经齐全（11 个动作），但行为层只用到 `look` 提案 + AI 的 9 个允许动作，且 AI 由 `scheduleNext()` 稀疏触发。`PetBehaviorController` 的状态机在生产受控模式下不启用。因此"生命感不足"的根因不是缺动画，而是**缺行为组合策略与时间/活动维度**，不应通过堆动画解决。

**已有动作与适用场景**（均为素材已实现）：

| 动作 | 当前用途 | 可扩展场景 |
|---|---|---|
| idle | 默认待机 | 作为所有行为的回归态与衔接枢纽 |
| look | 行为提案唯一动作；hover/near | 回应用户返回、AI 面板打开、路由变化 |
| walk | 自主漫游、AI 意图 | 跨屏移动、跟随目标点 |
| run | 自主漫游、AI 意图 | 用户高活跃后的短时兴奋、返回欢迎 |
| sit | 自主行为、AI 意图 | 长时间静止、idle 后的稳定态 |
| groom | 自主行为、AI 意图 | 长时间无操作时的自我打理 |
| stretch | one-shot、AI 意图 | 从 sit/sleep 唤醒后的过渡 |
| paw | one-shot、AI 意图 | 对用户点击/双击的回应 |
| jump | 双击 happyJump、one-shot | 任务完成/积极反馈 |
| sleep | 本地 idle 超时（PetLayer 约 28s）触发；菜单可手动；AI 禁止 | 长空闲/离开倾向由本地调度或策略扩展；**不得纳入 AI 白名单** |
| drag/thrown | 拖拽/抛掷物理 | 用户主动交互，不可被 AI/策略占用 |

**动作权限分层（sleep 示例）**：动画素材（`sleep` clip 已存在）、本地行为（生产由 `PetLayer.scheduleNext()` idle 超时与菜单触发；`PetBehaviorPolicy` 提案层目前只产 `look`）、AI 意图（`PetIntent` 禁止 `sleep`）是**三个独立层次**。本地行为扩展不得扩大 AI 白名单；AI 仍禁止 `sleep`/`drag`/`thrown`/`touch`/`puff`/`pounce`。

**哪些只需动画层，哪些涉及策略/Runtime**：

| 能力 | 所需层次 |
|---|---|
| 新动作 clip、crossfade 参数、朝向/看向偏移 | 仅动画/渲染层（AnimationPlayer、SpriteRenderer、manifest） |
| 动作之间的自然衔接（idle↔sit↔groom↔stretch 过渡链） | 行为策略层（BehaviorPolicy/Proposal 扩展候选），仍由 PetLayer 消费 |
| 时段差异（上午活跃/午后安静/夜间睡眠倾向） | 行为策略层 + Runtime 提供粗粒度 daypart 信号；不读取业务数据；sleep 倾向仅由本地产生 |
| 用户活动差异（活跃时更倾向 look/run，空闲时 groom/sleep） | 感知层已有 `user:activity/idle/returned`，策略层消费；无需新 observer |
| 情绪/性格表现（traits 影响动作权重与冷却） | 复用 `PetPersonality.traits`，在**本地策略**中参与评分；AI prompt 已有，不需新模块 |
| 防重复/防过度活跃 | 策略层预算（冷却、每窗口次数、显眼动作上限）+ PetLayer 用户优先级；不需新调度器 |

**红线**：所有新行为必须落在既有 `PET_BEHAVIORS` 词表内并由 `PetLayer.scheduleNext()` 单一驱动；不得新增第三套循环、行为层 rAF 或第二套行为调度器（既有两套循环为 PetLayer 位置/物理循环与 Pet2D 动画渲染循环）；`drag/thrown/touch` 不得被策略/AI 自动占用；本地行为扩展（含 sleep）不得扩大 AI 意图白名单。

### 3.2 P2：用户活动感知

**现状**：`ActivityObserver` 已覆盖用户返回/离开/页面切换的**有限信号**（`user:activity/idle/returned` + `page:activated/deactivated` + `visibilitychange`），且严格忽略事件字段、受 `activity` 开关门控、单个 one-shot 定时器、有完整 cleanup。缺的是：(1) 三个感知开关无 UI；(2) 感知信号尚未被行为策略广泛消费（当前只有 `user:returned` 进 `look` 提案）；(3) 关闭后的资源释放缺少可验证断言。

**规划要点**：

- 用户返回/离开：复用 `user:returned`/`user:idle`；返回可触发短时欢迎（look/paw/jump），离开转入 sit/sleep。
- 页面切换：复用 `RouteObserver` 的脱敏路由模板 + `page:activated/deactivated`；只做"有/无活动"粗粒度判断，不读取页面内容。
- 长时间无操作：复用 `user:idle`（单次 one-shot），触发 groom/stretch/sleep 倾向；不得改为周期轮询。
- 与 AI 面板互动：复用 `BusinessBridge` 的 `ai-panel-opened` UI 信号；只传事件名，不传输入内容。
- 有限几何事件：复用 `UIWorldObserver` 的 passive scroll（仅 `.main` 与授权祖先链）、ResizeObserver、IntersectionObserver；**不扩展**到 document/window/嵌套滚动（O-2 保持已知限制，除非单独审批设计）。

**隐私与控制要求（硬约束）**：

- 不得采集页面文本、输入内容、`accessibleName`、业务敏感信息或任意 DOM 语义。
- 不得重新引入全局 `MutationObserver`、持续 rAF 或周期轮询。
- 感知开关关闭后必须彻底停止（移除监听、取消定时器、清空待处理事件、释放快照订阅），并有测试断言监听/timer/rAF 计数归零。

### 3.3 P3：Workbench 业务互动

**现状**：`BusinessBridge` 只做两件事——转发白名单 UI CustomEvent 元数据，以及 job-run 动作 `begin/complete` 信号；它**不调用业务 API、不写业务状态、不 patch fetch/XHR**。`detail` 非空的事件直接丢弃。

**规划要点**：

- 路由变化：`RouteObserver` 已提供脱敏路由模板；桌宠可在特定页面呈现不同"情绪姿态"（如文件页更安静、收件箱不感知）。只能消费"路由模板"这一元数据。
- 业务事件：在白名单内**逐项增加**元数据级事件（如任务完成、运行成功的**匿名结果枚举**），每项必须做隐私评审与独立开关；拒绝传递标题、正文、ID、用户名、文件路径等。
- 用户主动打开功能：复用 `ai-panel-opened` 模式，扩展为"功能入口被打开"的**事件名信号**；不得读取功能内部状态。
- 任务完成/状态变化：桌宠可做庆祝/提醒表达，但**不主动弹出业务操作**，提醒是否出现受用户开关与频率预算控制。
- 用户是否需要提醒：提供独立"业务提醒"开关与频率上限，默认关闭；用户可一键静音。

**BusinessBridge 职责边界**：

| 允许 | 禁止 |
|---|---|
| 转发白名单事件名 + 时间戳 + 匿名结果枚举 | 读取/转发事件 payload 内容、DOM 文本、aria、输入值 |
| 转发 job-run 生命周期信号 | 调用业务模块内部状态或 API |
| 受 `businessEvents` 开关门控并完整 cleanup | 作为桌宠的第二调度器或状态源 |

**红线**：不得让桌宠直接操作业务模块内部状态；不得因业务互动扩大 UIWorld 快照字段。

### 3.4 P4：AI 与主动建议

**现状**：AI think 已端到端可用，但定位是"被 `scheduleNext()` 偶尔调用的动作建议器"；输出是受严格 schema 校验的 `PetIntent`，且不含坐标、由 PetLayer 二次校验执行。缺的是建议级治理（建议去重/重复抑制、用户拒绝后的动作冷却）与动作意图校验；**当前源码未证明桌宠已拥有完整的重要业务操作确认闭环**。

**规划要点**（10.5 范围）：

- 触发时机：只从 PetLayer 既有 `scheduleNext()` 触发；保留 60s 最小间隔、3s 防抖、4s 超时、退避、单飞行锁；不新增定时器。
- 建议白名单：沿用 `PetIntent` 9 个允许动作；禁止动作保持禁止；**`sleep` 继续禁止**（见 1.12），不得因本地行为扩展而扩大 AI 白名单；新增任何动作需同步更新白名单、manifest/alias 与测试。
- 校验机制：Provider 返回后先做 JSON/schema 校验，再由 `PetIntentExecutor` 二次校验，最后由 PetLayer host gate（状态、边界、预算）把关；三层缺一不可。
- 超时/失败/重复：4s 超时 abort，失败回退本地规则，2 分钟缓存 + 5 分钟显眼动作冷却 + 退避；重复建议由冷却与去重键抑制。
- 用户拒绝后：被拒绝的动作进入更长的针对性冷却（建议 10–30 分钟，需实测标定），期间不再由 AI 或本地策略重复提出；用户可在设置中关闭 AI。
- 重要业务操作确认：**不在 10.5 范围**。当前没有真实业务需求，也未证明完整确认闭环；未来若出现真实业务操作需求，再单独设计确认机制与接口。**不得提前建设通用 Action Gateway、命令总线或新的执行框架。**

**必须维持的边界（红线）**：

- AI 只能提出建议，不能成为 PetLayer 的位置、物理或交互控制者；`PetIntent` 不得增加坐标字段。
- AI/Behavior 不得直接读取 `UIWorldSnapshot`；不得把几何信息写入 `PetContext`、`/api/pet/think`、EventBus、日志或存储。
- AI 不得直接执行重要业务操作（当前不开放此类建议）。

### 3.5 P5：桌宠交互与视觉表现

**现状**：点击/双击/拖拽/抛掷已实现；无长按；视觉表达只有气泡与动作；无 Overlay、无与面板/入口的视觉联动。

**规划要点**：

- 交互延伸：优先补**长按**（进入"思考/互动"菜单或 grooming）与拖拽落点反馈；不引入会与抛掷物理冲突的新手势。
- 与 AI 面板/功能入口视觉互动：通过 Overlay 画"视觉副本"（如猫趴在面板边缘、看向入口），**不修改真实 DOM**。
- Overlay 恶作剧：只用非交互覆盖层模拟，`pointer-events:none`，不拦截点击、不改 DOM/style/data、不截图/克隆真实内容；Modal/Drawer/Popover 继续延期。
- 角色与素材：仅扩展 `calico-cat` 的 clip/别名（如新增 one-shot），不新增第二角色、不重新引入 3D。
- 表现强度与关闭：提供"表现强度"三档（低/中/高）与总开关，默认低或关；严格遵守 `reducedMotion`（开启时不播放动态恶作剧）。

**红线**：只保留 2D 桌宠和 `calico-cat`；视觉恶作剧只能 Overlay 模拟；不修改真实 DOM；不引入 3D。

### 3.6 P6：稳定性与长期运行

**现状**：生命周期与资源释放的**机制**已具备（PetLayer/rAF/timer/listener 清理、Observer teardown、Runtime destroy + events.clear、代际隔离），但 9.2B 验收为**有条件通过**，多项缺实测或人工复验。

**规划要点**：

- 生命周期与资源释放：把"关闭开关后计数归零"变成可断言的测试；F-03（Host 独立替换而 PetLayer 保持挂载）需产品决策——要么文档约束不支持，要么补通知/重新订阅机制。
- Observer 开关门控：五个开关全部默认关闭；新增任何能力必须独立开关 + 默认关闭（ADR-09）。
- 异步取消与代际隔离：沿用 R4 的单飞票据、generation 隔离、settle-once；AI abort 与 stale-context 失效已具备，需补长跑下的泄漏测试。
- CPU/内存/定时器/rAF：建立长跑基准（如 2h/8h）记录内存、定时器数、rAF 存活数、快照刷新频率、电耗代理指标；F-01 的 5000/4000/1000/2000ms 参数必须用实测标定，不得凭感觉调整。
- 异常恢复：Provider 失败回退本地规则、Observer 失败回退 `worldMode='floor'`；需补异常注入测试。
- 无障碍/reducedMotion/用户控制：`reducedMotion` 已被行为消费门禁覆盖，但 Overlay 与新增表现必须补齐；所有新开关默认关闭、可在设置面板关闭。

**9.2B 遗留问题纳入路线图**（详见第 7 节）：按工作包处理——10.1A 测试环境/CI/真实后端 E2E；10.1B 真实浏览器/DOM transform/pinch zoom/人工验收；10.1C UIWorld 参数标定与长跑。F-01/F-05 等 UNKNOWN 的影响范围限于对应的 UIWorld/视觉/发布门禁，**不等同于阻塞所有新功能开发**；O-2 扩展、F-04、S1/S4、O-3 等可延期并记录。

---

## 4. 推荐目标架构与 Mermaid 图

### 4.1 总体架构（维持现有骨架，不新增模块）

```mermaid
flowchart TB
  subgraph S["感知源（事件驱动；Route 随 Runtime 生命周期，其余默认关闭）"]
    RA[RouteObserver]
    AA[ActivityObserver]
    BB[BusinessBridge]
    UW[UIWorldObserver]
  end
  subgraph B["PetEventBus（类型/载荷白名单）"]
    EB[emit / on / off / clear]
  end
  subgraph R["PetRuntime / PetRuntimeHost（生命周期与开关）"]
    RH[sync / pause / dispose<br/>能力: behavior, activity, business, world]
  end
  subgraph P["建议生产者（无位置权威）"]
    BC[PetBehaviorCoordinator<br/>+ BehaviorPolicy]
    AIC[PetAIController<br/>+ Provider + LocalRules]
    WMP[UIWorldMoveSuggestionProvider]
  end
  subgraph A["唯一控制权威：PetLayer"]
    GATE[最终门控：白名单 / 边界 / 障碍<br/>reducedMotion / 用户优先]
    PHYS[位置 / 物理 / 交互<br/>scheduleNext / loop]
    GATE --> PHYS
  end
  subgraph V["渲染"]
    P2D[Pet2D controlled<br/>+ AnimationPlayer]
  end

  RA --> EB
  AA --> EB
  BB --> EB
  EB --> RH
  RH --> BC
  RH --> AIC
  RH --> WMP
  UW -->|冻结 snapshot 只读| WMP
  BC -->|look / 新动作提案| GATE
  AIC -->|PetIntent 无坐标| GATE
  WMP -->|contentArea 内目标点| GATE
  PHYS -->|behavior / facing / look / pressed| P2D
```

### 4.2 三条建议通道的隔离

```mermaid
flowchart LR
  subgraph C1["行为建议"]
    A1[user:returned / ai-panel-opened / 活动与时段] --> B1[BehaviorPolicy 评分 + 预算] --> O1[动作提案]
  end
  subgraph C2["AI 建议"]
    A2[scheduleNext 触发] --> B2[Think → schema 校验 → 二次校验] --> O2[动作意图 无坐标]
  end
  subgraph C3["几何建议"]
    A3[Resize / Intersect / passive scroll] --> B3[UIWorldObserver 白名单快照] --> B4[MoveSuggestionProvider] --> O3[单一目标点]
  end
  O1 --> PL[PetLayer 门控]
  O2 --> PL
  O3 --> PL
  PL --> EX[本地安全目标 + 物理执行]
```

隔离约束：`UIWorldSnapshot` **只进入 C3**，不进入 C1/C2；C1/C2 不读快照、不含坐标；三条通道都只产出"建议"，只有 PetLayer 执行。

### 4.3 生命周期与门控

```mermaid
stateDiagram-v2
  [*] --> Created: ensurePetRuntimeHost
  Created --> Running: start() + routeObserver.start() + runtime:started + syncCapabilities()
  Running --> Paused: 显式 pause(reason)
  Paused --> Running: 显式 resume()
  Running --> Destroyed: destroy() + events.clear()
  Paused --> Destroyed: destroy() + events.clear()
  Destroyed --> [*]
  note right of Running
    页面隐藏：不调用 runtime.pause()；PetLayer 取消世界移动、suspend AI、停止位置循环并清理调度定时器（Runtime 状态仍为 Running）
    FeatureFlag 变化：不调用 runtime.pause()；Host 发 runtime:feature-changed 并 syncCapabilities()，各能力按 flag 启停自身监听（Runtime 状态仍为 Running）
  end note
```

对应源码事实：`PetRuntime.pause()`/`resume()` 只由显式调用触发（如 DEV 调试钩子）；页面隐藏由 `PetLayer.onVisibilityChange()` 处理（`cancelWorldMove('document-hidden')`、`aiController.suspend()`、`stopLoop()`、`clearNextTimer()`，恢复可见后再按设置恢复），**不**调用 `runtime.pause()`；FeatureFlag 变化由 `PetRuntimeHost` 订阅触发 `runtime:feature-changed` 并调用 `runtime.syncCapabilities()`，各能力（behavior/activity/business/world）按自身开关启停监听/定时器，**不**改变 Runtime 状态；`destroy()` 停止 `RouteObserver`、释放能力、发布一次 `runtime:destroyed` 后 `events.clear()`，App 卸载时由 `destroyPetRuntimeHost` 触发。

### 4.4 对"是否新增模块"的判断

**结论：阶段 10 不新增任何模块。** 六个方向的需求均可由现有模块承接：

- 自然行为/时段/性格 → 扩展 `BehaviorPolicy/Proposal` 的候选与评分，消费已有感知信号与 `PetPersonality.traits`。
- 活动感知开关 → 把已有 `FeatureFlags` 暴露到设置面板，补 cleanup 断言。
- 业务互动 → 在 `BusinessBridge` 内逐项扩白名单事件，不新建桥。
- AI 治理 → 增强 `PetAIController/PetIntentExecutor` 的校验与冷却，不新建调度器。
- Overlay 视觉 → 这是唯一可能需要新渲染路径的方向；但 10.6 之前先复用 Pet2D 的 Canvas 图层能力，只有在实际需要"与真实面板边缘对齐的视觉副本"且现有渲染无法承载时，才评估新增一个**纯渲染** Overlay 组件（输入：Overlay 描述，输出：Canvas/DOM 覆盖层，生命周期随 PetLayer，测试：DOM 零改动 + pointer-events 断言）。**现在不提前建立**该抽象。
- 重要业务操作确认 → **不在阶段 10 规划内**；当前无真实业务需求、也未证明完整确认闭环，不提前建设通用 Action Gateway、命令总线或新的执行框架；未来出现真实需求时再单独设计。

若未来确需新增模块，必须同时给出：真实需求、明确输入/输出、生命周期、测试方式；缺任一项则不建。

---

## 5. 模块职责与数据流

### 5.1 职责表（建议目标态 = 现有骨架的延续）

| 模块 | 职责 | 明确不负责 |
|---|---|---|
| `PetLayer.vue` | 位置/物理/交互/行为状态唯一权威；消费并二次校验一切建议；唯一 `scheduleNext()` 与位置 `loop()` | 不把位置决策权交给任何建议方 |
| `Pet2D.vue` | 仅渲染；controlled 模式接收 `behavior/facing/look/pressed`，推进 `AnimationPlayer` | 不建内部行为机、不绑指针、不控位置 |
| `PetRuntime`/`Host` | 生命周期、开关同步、能力 `sync/pause/dispose`、EventBus 持有与释放、代际隔离 | 不调度行为、不调 AI 模型、不控 DOM/坐标 |
| `EventBus` | 类型化、载荷白名单的进程内事件 | 不传几何、不做通用命令总线 |
| `RouteObserver`/`ActivityObserver`/`BusinessBridge` | 产出去标识化感知事件 | 不采文本/输入/aria、不做全局监听 |
| `PetBehaviorCoordinator`/`Policy` | 产生低打扰动作提案与预算 | 不移动桌宠、不读快照 |
| `PetAIController`/Provider | 产生受校验的动作意图，失败回退本地规则 | 不含坐标、不读快照、不执行重要业务操作（当前不开放） |
| `UIWorldObserver` | 只读、白名单、冻结的最小几何快照 | 不改 DOM、不做路径规划、不做碰撞 |
| `UIWorldMoveSuggestionProvider` | 唯一读取快照者，产出单一目标点 | 不写 `pos`、不调 `startWalk` |
| `FeatureFlags` | 五个默认关闭的独立开关 | 不保存敏感内容、损坏即全关 |

### 5.2 核心数据流

1. **感知流**：DOM/路由/业务 UI 事件 → 感知源脱敏 → `PetEventBus` 白名单校验 → Runtime 能力同步 → Coordinator/Consumer。
2. **行为流**：感知事件 → `BehaviorPolicy` 评分 + 预算 → `PetBehaviorProposal` → PetLayer 门控 → `PetIntentExecutor` → Pet2D。
3. **AI 流**：`PetLayer.scheduleNext()` → `PetAIController.think`（abort/timeout） → Provider → schema 校验 → host gate → PetLayer 本地选目标 → Pet2D。
4. **几何流**：Observer 事件 → 100ms 防抖 → 冻结快照 → `getSnapshot()` → MoveSuggestionProvider → PetLayer 再次校验边界/障碍 → `startWalk()` → Pet2D。

### 5.3 避免新增行为调度器或第三套循环的具体措施

- 所有自主动作只由 `PetLayer.scheduleNext()` 触发；AI 由其内部调用，不自建定时器。
- Observer 只用 one-shot 定时器与 100ms 防抖；无 `setInterval`、无轮询、无 pointermove 持续采样。
- 现有两个既有 rAF 循环职责分离：PetLayer 的 rAF 只服务位置/物理循环，Pet2D 的 rAF 只推进动画帧；不新增第三套循环，也不在行为层新增 rAF。
- 新行为一律进入既有提案/意图通道，由 PetLayer 统一门控；任何"新 tick 循环"方案直接否决。

---

## 6. 隐私、安全与用户控制边界

| 边界 | 规则 | 当前证据/规划动作 |
|---|---|---|
| 隐私白名单 | 当前键仅允许脱敏路由模板、活动类型枚举、两个 UI 信号名、`job.run` 动作元数据/状态枚举；匿名业务结果枚举属 3.3/10.4 规划项，须逐项隐私评审 | `platform/events/bus.ts` 键数与类型校验；新增事件逐项评审 |
| 禁止采集 | 页面文本、输入内容、`accessibleName`、业务敏感信息、任意 DOM 语义 | ActivityObserver 忽略事件字段；UIWorld 只量化几何 |
| DOM 变异 | 不改真实 DOM/style/data；Overlay 只画视觉副本，`pointer-events:none` | 规划新增时以 DOM 零改动测试把关 |
| 观察器 | 无全局 MutationObserver、无持续 rAF、无周期轮询 | 源码仅 Resize/Intersection + 100ms 防抖 |
| AI 控制 | 只建议动作、不含坐标、不读快照；不开放重要业务操作建议 | `PetIntent` 词表、host gate；当前未证明完整确认闭环，故收紧规划 |
| 动作权限 | sleep 分素材/本地/AI 三层；本地行为扩展不扩大 AI 白名单 | `manifest` sleep clip；`PetLayer.goSleep()`；`PetIntent` 禁止 sleep |
| 重要业务操作 | 不在 10.5 范围；未来真实需求时单独设计，不提前建 Action Gateway/命令总线/新执行框架 | 当前无真实业务需求、未证明完整确认闭环 |
| 用户控制 | 每个新增能力独立开关、默认关闭、设置面板可见、可一键关闭 | 当前三个开关缺 UI，10.2 补齐 |
| reducedMotion | 开启时行为消费门禁拒绝、Overlay 不播放 | 已部分实现，10.2/10.6 补测 |
| 持久化 | 开关只存布尔；损坏回退全关；不存敏感内容 | `FeatureFlags.ts` v1 |
| 3D | 不重新引入 | 源码无 three/babylon/pixi；旧文件已删 |

---

## 7. 9.2B 遗留问题处理建议

### 7.1 发布与开发门禁口径（技术归档 / 新功能开发 / 生产发布）

| 门禁 | 含义 | 当前状态 | 进入条件 |
|---|---|---|---|
| 技术归档 | 记录 9.2B 当前实现可追溯 | **已有条件归档**（9.2B 验收结论为有条件通过/有条件技术归档） | 现有归档结论有效；遗留项已记录并接受已知限制；不因新增阶段倒推改变 |
| 新功能开发 | 启动 10.x 中某个具体能力 | **可启动，按功能风险判断** | 不要求关闭全部 UNKNOWN；按功能触及面判断：涉及 UIWorld 移动/视觉 → 需 10.1B/10.1C 对应证据；纯本地行为/开关逻辑 → 单测/行为测试 + 单一调度器门禁即可；任何功能在进入"生产发布"前仍需满足发布门禁 |
| 生产发布 | 正式对外发布 | **未满足** | 真实浏览器验收、稳定性（长跑）、必要的端到端验收、CI 与人工签字（10.1A/B/C 相应证据） |

结论：

- **技术归档**已具备（9.2B 已有条件归档），不代表可以宣称生产就绪。
- **新功能开发**不被所有 UNKNOWN 阻塞；只按具体功能风险判断前置条件。
- **生产发布**需要 10.1A/B/C 提供真实浏览器、稳定性与必要 E2E 证据。
- **三类门禁相互独立**：技术归档已有条件归档；新功能开发按具体功能风险决定前置条件（不要求关闭全部历史 UNKNOWN）；生产发布必须满足真实浏览器验收、稳定性、必要 E2E 与人工签字，未满足前不得宣称生产就绪。

### 7.2 遗留项处理建议（按影响范围，不夸大阻塞）

| 项 | 状态 | 影响范围（不直接等同新功能开发阻塞） | 处理建议 | 归属/工作包 |
|---|---|---|---|---|
| O-2 页面滚动监听 | DEFERRED | 影响 UIWorld 滚动快照覆盖（仅 `.main`）；不阻塞本地行为/开关开发 | 接受"仅 `.main`"为已知限制并写明；若要求 document/window/嵌套滚动，需单独审批新设计 | 10.1C 范围决策 |
| F-01 参数真实标定（5000/4000/1000/2000） | UNKNOWN | 影响 UIWorld 移动建议阈值的安全/体验/性能上界与生产发布；不阻塞与 UIWorld 无关的 P1 本地行为/开关开发（涉及行为预算参数时需实测） | 真实浏览器/动态布局下标定并记录阈值依据；未标定前不调整数值 | 10.1C |
| F-03 Host 独立替换边界 | UNKNOWN | 影响异常 Host 独立替换下的 UI 状态；正常卸载顺序安全；低风险 | 产品决策：不支持则文档约束 + 测试正常卸载顺序；支持则补通知/重新订阅 | 独立产品决策（可与 10.1B 并行确认；不作 10.1B 硬性验收，10.2 可补） |
| F-04 DEV 诊断事件覆盖 | DEFERRED | 仅 DEV 诊断事件 `type` 字段，低风险 | 低优先级修（修正 `type` 覆盖顺序）或标注 debug-only | 可延期（10.1A 可选附带修复，不作硬性验收） |
| F-05 DOM transform 直接断言 | UNKNOWN | 影响 UIWorld 移动/视觉像素级回归信心与生产发布签字；不阻塞纯逻辑（开关/意图校验）测试 | 补像素/transform 断言 | 10.1B |
| S1 内部防御分支 | UNKNOWN | 仅测试可达性限制，正常路径 14/14 PASS；低风险 | 保持现状，不污染公开 API；以注释/测试探针记录 | 暂缓 |
| S4 闭包调用直接观察 | UNKNOWN | 测试方法限制，行为 8/8 PASS；低风险 | 保持可观察行为验证，不为测试改生产结构 | 暂缓 |
| 人工桌面/pinch zoom/CSS transform 验收 | DEFERRED | 影响真实桌面缩放/变换与生产发布签字；不阻塞纯逻辑开发 | 补人工桌面签字与缩放/变换检查 | 10.1B |
| 真实后端 E2E、CI、长跑性能 | DEFERRED | 影响生产发布与持续回归保障；不阻塞本地单测 | 接 CI、补真实后端 E2E 与长跑基准 | 10.1A（E2E/CI）+ 10.1C（长跑） |
| 历史 F-02 / O-1 | FIXED / 主路径修复 | 已修；O-1 缺 R4 后人工/真实后端复验 | 由 10.1A E2E 与 10.1B 人工验收覆盖 | 10.1A/10.1B |

**不建议做（红线复述）**：恢复 3D；新增行为调度器（第二套调度器）/第三套循环/额外 rAF/轮询/全局 MutationObserver；扩展快照字段/文本/aria/业务数据/visualViewport；给 AI/Behavior/Pet2D 几何；把 Provider/Consumer/Host 变成位置控制器或加通用命令总线；未实测就调整 5000/4000/1000/2000；未批准开 R6。

---

## 8. 后续阶段路线图

### 8.0 优先级与排序原则

优先顺序：**P0 基础体验与稳定性 → P1 个性化与自然行为 → P2 业务互动 → P3 AI 主动建议 → P4 高级视觉**。每阶段可独立验收，不允许合并成一次性大重构。每阶段产物：改动范围明确、测试可自动化或可人工签字、可单独回滚。

```mermaid
flowchart LR
  S1["10.1 · P0<br/>稳定性与验收基线"] --> S2["10.2 · P0<br/>开关与控制面"]
  S2 --> S3["10.3 · P1<br/>自然人际行为"]
  S3 --> S4["10.4 · P2<br/>业务互动"]
  S4 --> S5["10.5 · P3<br/>AI 建议治理与校验"]
  S5 --> S6["10.6 · P4<br/>视觉互动与 Overlay"]
```

> 图示为推荐排序，不是对所有后续新功能开发的硬门禁；三类门禁以 §7.1 为准：新功能开发按具体功能风险决定前置条件（不要求关闭全部历史 UNKNOWN），生产发布须满足真实浏览器验收、稳定性与必要 E2E 证据。

### 8.1 阶段 10.1 — 稳定性与验收基线收口（P0，工作包制）

> 10.1 不新增产品能力、不改架构、不改快照字段、不改开关默认值。拆为三个可独立验收的工作包（10.1A/10.1B/10.1C）；它们共同补齐**生产发布门禁**，但不作为所有新功能开发的统一前置（新功能开发按具体功能风险判断，见 7.1）。

**阶段共同目标**：为生产发布补齐测试环境、真实浏览器/人工验收、UIWorld 参数标定与长跑证据。
**用户可感知效果**：无新增视觉功能；长内容页面与真实桌面下移动建议更可靠可预测，异常恢复更稳。
**共同依赖**：现有 `UIWorldObserver`/`MoveSuggestionProvider`/`PetLayer`；CI 工作流、测试基础设施与真实 Go/SQLite 后端测试环境需在 10.1A 中盘点/确认/建设（当前未证明仓库已具备 CI）。
**风险与回滚**：参数调整引入行为回归 → 常量配置化 + 灰度；待 CI 接入后若不稳定 → 独立 job 不阻塞主干；回滚 = 恢复原常量与测试配置。

#### 10.1A 测试环境、CI 与真实后端 E2E 基线

- **目标**：把 R4/R5 的 mock `/api/*` 验证升级为可重复的真实后端 E2E 与 CI 基线。
- **范围**：CI workflow、真实 Go/SQLite 后端测试环境、B-lite 真实后端 E2E、mock→真实后端差异项；F-04 DEV 诊断事件为可选附带修复（不计入 10.1A 硬性验收）；不改产品逻辑。
- **证据**：CI 运行记录（全绿）、真实后端 E2E 报告（含历史 F-02/O-1 复验路径）、测试环境说明文档。
- **验收条件**：CI 接入并可重复全绿；真实后端 E2E 覆盖 B-lite 关键路径；O-1 历史修复得到真实后端复验；测试产物可追溯。

#### 10.1B 真实浏览器、DOM transform、pinch zoom 与人工验收

- **目标**：补齐真实浏览器/人工桌面验收与像素级证据，解除 F-05 与人工验收缺口。
- **范围**：真实浏览器（非 mock）测试、`.pet` DOM transform/像素到达断言、pinch zoom/visualViewport/CSS transform 检查、人工桌面验收清单与签字；F-03 约束确认为独立产品决策项（与 10.1B 并行记录，不计入本工作包浏览器验收硬性条件）。
- **证据**：DOM transform/像素断言测试结果、pinch zoom/CSS transform 检查记录、人工桌面验收签字记录（F-03 文档约束/补充设计结论如已产出可一并归档，非本工作包硬性证据）。
- **验收条件**：F-05 像素/transform 断言 PASS；真实桌面缩放/变换检查通过；人工验收签字完成；无新增 FAIL。

#### 10.1C UIWorld 参数标定与长时间运行测试

- **目标**：为 UIWorld 阈值与长跑稳定性提供实测数据，完成 F-01 标定与 O-2 范围决策。
- **范围**：真实浏览器/动态布局下 F-01 参数（5000/4000/1000/2000ms）标定与记录；2h/8h 长跑内存/定时器/rAF/快照刷新频率/电耗代理指标；O-2 是否接受 `.main` 限制的产品范围决策。
- **证据**：参数标定报告（含阈值依据与安全/体验/性能上界）、长跑基准报告、O-2 范围决策记录。
- **验收条件**：F-01 有实测标定记录且未标定前不改数值；长跑基准达标且无泄漏；O-2 有明确范围决策；如调整参数须配置化并可回滚。

### 8.2 阶段 10.2 — 感知开关与控制面补齐（P0）

- **阶段目标**：把 `activity`、`businessEvents`、`behaviorPolicy` 暴露到设置面板；验证关闭后彻底停止与资源释放；补 reducedMotion/无障碍审计。
- **用户可感知效果**：设置面板出现独立开关；关闭后桌宠立即停止对应感知，用户能明确控制。
- **具体改动范围**：PetLayer 设置弹窗与 `FeatureFlags` 消费映射；各 observer 的 stop/dispose 验证测试；reducedMotion 检查清单。
- **依赖模块**：`FeatureFlags`、`PetRuntimeHost`、`ActivityObserver`、`BusinessBridge`、`PetBehaviorCoordinator`。
- **设计决策**：遵循 ADR-09 默认关闭；不在五个 FeatureFlag 之上引入新的"总开关"层级（既有设置中的 `启用桌面宠物` 保持不变）；不新建 observer。
- **测试要求**：开关切换前后 listener/timer/rAF 计数快照；关闭后无事件投递；reducedMotion 下行为提案被拒；无障碍标签与键盘可达性。
- **验收标准**：五个开关均有 UI 且默认 off；关闭后资源计数归零且无残留订阅；reducedMotion 下无动态打扰；无新增依赖。
- **风险与回滚**：设置面板复杂度上升 → 分组但保留细粒度；回滚 = 隐藏新增开关并保持默认关闭。

### 8.3 阶段 10.3 — 性格驱动的自然人际行为（P1）

- **阶段目标**：用现有 `calico-cat` 的 11 个动作与 `PetPersonality.traits`，在行为策略层实现自然衔接、时段与活动差异，降低机械重复。
- **用户可感知效果**：猫会更自然地 idle→look→walk→sit→groom→stretch 循环；上午/午后/夜间表现不同；用户活跃时更活泼、空闲时安静。
- **具体改动范围**：`PetBehaviorPolicy`/`Proposal` 的候选与评分、预算（冷却/每窗口次数/显眼动作上限）；Runtime 提供粗粒度 daypart 信号；复用已有 `user:activity/idle/returned`。**不改 Pet2D、不改调度结构。**
- **依赖模块**：`PetPersonality`、`BehaviorPolicy/Coordinator`、`ActivityObserver`、`AnimationPlayer`、`behaviorPolicy` 开关。
- **设计决策**：所有新行为落在 `PET_BEHAVIORS` 词表；只由 `PetLayer.scheduleNext()` 驱动；`drag/thrown/touch` 不被自动占用；时段只用粗粒度桶，不读业务数据。
- **测试要求**：行为序列分布与重复率统计；冷却/预算边界；reducedMotion 降级；长跑无新增 timer/rAF。
- **验收标准**：单位时间动作多样性提升、无机械重复、无过度活跃；单一调度器门禁 PASS；不新增第三套循环或行为层 rAF。
- **风险与回滚**：行为过于活跃打扰用户 → 预算上限与默认关闭；回滚 = 恢复原候选/权重配置。

### 8.4 阶段 10.4 — Workbench 业务互动（P2）

- **阶段目标**：在白名单内扩展业务事件与路由驱动反应，让桌宠对任务完成/功能打开有表达，但不触碰业务内部状态。
- **用户可感知效果**：完成任务或打开 AI 面板时猫有庆祝/关注表达；用户可开关提醒并设频率上限。
- **具体改动范围**：`BusinessBridge` 白名单事件逐项扩展（每项含隐私评审记录）；`BehaviorPolicy` 消费新信号；新增"业务提醒"开关与频率预算。
- **依赖模块**：`BusinessBridge`、`RouteObserver`、`EventBus`、`BehaviorPolicy`、`businessEvents` 开关。
- **设计决策**：只传事件名/时间戳/匿名结果枚举；不传标题/正文/ID/路径/aria；不扩大 UIWorld 快照；不建通用命令总线。
- **测试要求**：白名单边界、非白名单 `detail` 丢弃、脱敏断言、开关关闭无事件、频率上限生效。
- **验收标准**：每个新事件有评审记录；无业务状态写入；无文本/aria 采集；用户可一键静音。
- **风险与回滚**：语义泄漏 → 只传枚举 + 评审门禁；回滚 = 关闭 `businessEvents` 或回退白名单。

### 8.5 阶段 10.5 — AI 建议治理与动作意图校验（P3）

- **阶段目标**：建立 AI 建议的白名单治理、重复抑制、拒绝冷却与动作意图校验。**不包含**重要业务操作确认。
- **用户可感知效果**：AI 建议更可控、不反复纠缠；越权/非法意图被拒绝；不涉及重要业务操作。
- **具体改动范围**：`PetAIController` 触发条件与去重/缓存/退避、`PetIntentExecutor` 校验增强、拒绝后针对性冷却、DEV 诊断记录。**不新增 Action Gateway、命令总线、执行框架或确认 UI。**
- **依赖模块**：`PetAIController`、`HttpPetAIProvider`、`PetIntentExecutor`、现有 `/api/pet/think`。
- **设计决策**：AI 只产意图、不含坐标、不读快照；意图白名单不扩大（`sleep` 等仍禁止，且不得因本地行为扩展而放宽）；重要业务操作确认不在本阶段，未来出现真实需求时单独设计。
- **测试要求**：超时/并发/代际隔离、重复抑制、拒绝后冷却、无坐标字段泄漏、越权动作拒绝、`sleep` 等禁止动作拒绝。
- **验收标准**：拒绝后冷却生效；越权/禁止动作被拒；超时/失败回退与代际隔离测试 PASS；未扩大 AI 白名单；未引入 Action Gateway/命令总线/新执行框架。
- **风险与回滚**：后端接口变更 → 版本化端点；回滚 = 关闭 `aiEnabled` 并保留本地规则。

### 8.6 阶段 10.6 — 视觉互动与 Overlay 恶作剧（P4）

- **阶段目标**：以非交互 Overlay 实现视觉恶作剧与面板/入口视觉互动；提供表现强度与关闭选项。
- **用户可感知效果**：猫会趴在 AI 面板边缘、看向功能入口、做轻量恶作剧；用户可调强度或一键关闭。
- **具体改动范围**：Overlay 纯视觉渲染（优先复用 Pet2D Canvas 图层）、强度设置、calico-cat clip/别名扩展（如需要）；不新增角色、不引入 3D。
- **依赖模块**：`Pet2D`/`AnimationPlayer`、`FeatureFlags`、`reducedMotion`、manifest。
- **设计决策**：Overlay 只画视觉副本，`pointer-events:none`，不改真实 DOM/style/data、不截图/克隆；Modal/Drawer/Popover 继续延期；只有实际需求超出 Pet2D 渲染能力才评估新增纯渲染组件。
- **测试要求**：DOM 零改动断言、pointer-events 断言、点击透传、reducedMotion 下不播放、性能与遮挡评估。
- **验收标准**：真实 DOM 零改动；可一键关闭；reducedMotion 下无动态恶作剧；默认强度为低/关；无 3D 依赖。
- **风险与回滚**：遮挡/干扰用户 → 默认关闭 + 强度上限；回滚 = 关闭对应开关。

---

## 9. 各阶段验收标准（汇总）

> **验收语义**：本表是各阶段/工作包自身的交付验收标准，不构成对所有后续新功能开发的统一硬门禁；三类门禁以 §7.1 为准：
> - **技术归档门禁**：9.2B 已有条件归档，既有遗留项已记录并接受已知限制；
> - **新功能开发准入门禁**：按具体功能风险决定前置条件，不要求关闭全部历史 UNKNOWN（涉及 UIWorld 移动/视觉的功能需 10.1B/10.1C 对应证据；纯本地行为/开关逻辑按单测/行为测试 + 单一调度器门禁）；
> - **生产发布门禁**：必须满足真实浏览器验收、稳定性（长跑）、必要 E2E、CI 与人工签字（10.1A/B/C 相应证据）。

| 阶段/工作包 | 自身交付验收标准 |
|---|---|
| 10.1A | CI 接入并可重复全绿；真实后端 E2E 覆盖 B-lite 关键路径；O-1 历史修复得到真实后端复验；测试产物可追溯。 |
| 10.1B | F-05 像素/transform 断言 PASS；真实桌面缩放/变换检查通过；人工验收签字完成；无新增 FAIL。 |
| 10.1C | F-01 有实测标定记录且未标定前不改数值；长跑基准达标且无泄漏；O-2 有明确范围决策；调参须配置化可回滚。 |
| 10.2 | 五个开关均有 UI 且默认 off；关闭后 listener/timer/rAF 计数归零、无残留订阅；reducedMotion 下无打扰；无新依赖。 |
| 10.3 | 行为多样性提升、重复率下降、无过度活跃；单一调度器门禁 PASS；无新 timer/rAF；不占用 drag/thrown；不扩大 AI 白名单。 |
| 10.4 | 每个新业务事件有隐私评审；无业务状态写入、无文本/aria 采集；频率上限生效；用户可静音。 |
| 10.5 | 越权/禁止动作被拒（含 sleep）；无坐标字段泄漏；拒绝后冷却生效；超时/失败回退与代际隔离测试 PASS；未引入 Action Gateway/命令总线/新执行框架。 |
| 10.6 | 真实 DOM 零改动；pointer-events:none；reducedMotion 下不播放；默认低/关；无 3D 依赖。 |

---

## 10. 风险、依赖和暂缓事项

### 10.1 主要风险

- **发布验收风险**：9.2B 为有条件通过；F-01/F-05/E2E/CI/人工验收是生产发布门禁缺口（见 7.1），不等同于阻塞所有新功能开发，但在未补齐前不得宣称生产就绪 → 10.1 工作包先行。
- **隐私风险**：业务互动与 Overlay 最容易越界 → 逐项评审 + 白名单 + 默认关闭。
- **性能风险**：长跑下快照刷新、AI 请求、行为预算可能累积资源 → 长跑基准 + 代际隔离 + 单飞。
- **打扰风险**：AI 与行为建议可能过度活跃 → 预算上限、拒绝冷却、用户开关与静音。
- **架构风险**：任何"新 scheduler/坐标进意图/快照给 AI/提前建通用 Action Gateway"的提案都会破坏单一权威与边界 → 以本报告红线门禁拒绝。

### 10.2 外部依赖

- CI/测试基础设施与真实后端（Go/SQLite）环境（待盘点/确认/建设，不得假设已具备），用于 10.1A 的 E2E 与 10.1C 的长跑。
- 后端 `/api/pet/think`（现有，用于 10.5）；重要业务操作确认不在 10.x 范围，如未来出现真实业务需求再单独评估接口，当前不列为依赖。
- 素材制作（calico-cat 新 clip），仅在 10.6/10.3 确有需求时投入。

### 10.3 暂缓事项（明确不在 10.x 默认范围）

- O-2 扩展到 document/window/嵌套滚动，以及真实长内容 C1 覆盖 —— 需单独审批新设计。
- 3D 桌宠、新增行为调度器（第二套调度器）/第三套循环/行为层 rAF、全局 MutationObserver、周期轮询。
- 扩大 UIWorld 快照字段/隐私采集范围（文本、aria、visualViewport、业务数据）。
- AI 直接控制 PetLayer 位置/物理、AI 读 `UIWorldSnapshot`。
- 重要业务操作确认闭环与通用 Action Gateway（当前无真实业务需求、未证明完整确认闭环；未来真实需求时单独设计）。
- 无实际需求的 World Engine、PathPlanner、通用插件体系、通用命令总线、新执行框架。
- 任何未经授权的业务代码实施。
- R6 及未经批准的阶段升级。

---

## 11. 最终推荐的下一阶段实施目标

**推荐：先实施阶段 10.1 的三个工作包（P0：10.1A 测试环境/CI/真实后端 E2E → 10.1B 真实浏览器/DOM transform/pinch zoom/人工验收 → 10.1C UIWorld 参数标定与长跑），作为阶段 10 结束后的唯一下一目标。** 三个工作包可独立验收，建议按 10.1A → 10.1B → 10.1C 排序；10.1C 参数标定不得凭感觉调整。

理由：

1. 9.2B 已有**有条件技术归档**，但**生产发布门禁**仍缺真实浏览器、稳定性与必要 E2E 证据（见 7.1）；10.1A/B/C 是补齐这三项的最小、低风险工作。
2. 10.1 以测试、CI、标定与文档为主，**不新增模块、不改架构、不改开关默认值、不改快照字段、不改 AI 白名单**，是六个方向中风险最低、最可验证的一步。
3. 10.1C 的实测标定是 UIWorld 相关参数与阈值决策的前置；涉及 UIWorld/视觉的新功能开发需先满足对应证据，纯本地行为/开关逻辑可按具体功能风险独立推进（见 7.1），不得被无关 UNKNOWN 阻塞。
4. 建议 10.2（开关控制面）紧随 10.1，作为 P0 的第二小阶段，补齐用户控制与资源释放的可验证性，再进入 P1 及以后（推荐排序，非硬门禁；具体准入以 §7.1 为准）。

**不推荐**跳过 10.1 直接宣称生产发布，也不推荐在未完成 10.1C 标定前调整 UIWorld 阈值参数；10.3/10.5 的新功能可按 7.1 的风险口径单独排期，但建议在 10.1 基线之后推进，以避免缺少验收基线时放大回归面。

本报告到此结束。等待用户审核；不自行开始 10.1 或任何功能实施。
