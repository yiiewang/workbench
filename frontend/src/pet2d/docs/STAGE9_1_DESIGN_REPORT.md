# 阶段 9.1 详细设计报告：T2 / B-lite 最小自主移动闭环

> 日期：2026-12-17  
> 仓库根目录：`/data/workspace/tmp/workbench`  
> 阶段状态：**阶段 9.1 详细设计（仅文档设计，未实施阶段 9.2，未获阶段 9.2 实施授权）**。  
> 本次仅新增本设计报告；未修改业务代码、测试代码、配置、依赖、SQLite、Go 后端、现有架构文档或阶段 8.3 正式决策；未创建业务模块、未新增 FeatureFlag；未提交、推送、部署。  
> 依据：`frontend/src/pet2d/docs/STAGE9_FEASIBILITY_REPORT.md`（含 §13 补充审查）、`frontend/src/pet2d/docs/STAGE8_3_ARCHITECTURE_DECISION.md`、`docs/LIVING_PET_ARCHITECTURE_V2.md`（ADR-06/07/08/09/10、§9、§13）及当前实际源码。  
> 范围限定：仅设计 **T2 / B-lite**（现有 `contentArea` → 单目标移动建议 → 极窄建议接口 → PetLayer 最终校验 → 复用现有移动执行）；不设计完整 SurfaceGraph/PathPlanner/跨表面/爬跳/Modal 避让/AI 世界决策。  
> **补充修订说明（2026-12-17）**：本报告已依据《阶段 9.1 设计补充审查任务书》追加 **`§14 补充审查与设计收敛`**。§14 细化 Provider 接入为独立只读 Consumer Port、将 `revision` 语义修订为“重新读取快照并重校验，仍有效则继续”（不再一律取消）、明确坐标系边界与量化误差、补齐 floor/world 竞争状态机与 12 项测试场景；**§14 与前文不一致处，以 §14 为准**。

---

## 1. 设计目标与非目标

### 1.1 设计目标

1. 验证一个最小、可控、可测试的闭环：**现有 `UIWorldSnapshot` → 单目标移动建议 → 极窄只读建议接口 → PetLayer 最终校验 → 复用现有 `startWalk()`/`loop()`/`arrived()` 执行**。
2. 让桌宠在一次自然漫游决策中，选择一个位于当前 `contentArea` 内的安全目标点，而不是全视口随机点。
3. 保持 **PetLayer 唯一位置/物理权威**、**Pet2D 仅渲染**、现有用户交互优先级、`roam`/`reducedMotion` 语义与 `worldMode='floor'` 本地回退。
4. 不新增第二套调度器、不新增定时器/rAF、不扩大 DOM 采集范围、不向 AI/Behavior/Pet2D/EventBus/存储暴露几何快照。
5. 在任何失效/取消/失败条件下只停止或回退，不强制移动。

### 1.2 非目标（明确不做）

- 不建立 SurfaceGraph、元素连接关系、PathPlanner、CollisionDetector、攀爬/跳跃/跨表面移动。
- 不识别复杂页面语义/卡片/业务重要内容；不新增业务 DOM 标记；不扩大到 `/inbox`、`/admin` 等现有 disabled 路由。
- 不做 Modal/Drawer/Popover/Toast/iframe 躲避，不读取敏感内容或排除区 bbox。
- 不接入 AI/Behavior 世界决策，不扩展 `PetIntent` 坐标，不把几何快照/目标提供给 `PetAIController`、`PetBehaviorCoordinator` 或 `Pet2D`。
- 不实现 EventBus 几何事件、通用命令总线、通用 `PetHostCommand`、多消费者接口、World Engine 完整环境模型/行为调度。
- 不改写 PetLayer 物理/重力/拖拽/抛掷/边界/交互动画规则，不修改 Pet2D/素材/3D，不改 Go/SQLite/依赖。
- 不新增或修改 FeatureFlag（阶段 9.2 实施前如需独立开关/consent 必须另行审批；本设计只提出要求，不落地）。

---

## 2. 现有架构复用分析【代码事实】

| 现有模块/能力 | 可复用事实 | 本设计的职责边界 |
|---|---|---|
| `UIWorldObserver` / `UIWorldGeometryReadPort` | `UIWorldSnapshot` 含 `schemaVersion/revision/pageEpoch/capturedAt/viewport/contentArea/contentScrollMoved/regions`（`UIWorldSnapshot.ts:14-28`）；`getSnapshot()` 受 R1 门控（`UIWorldObserver.ts:202-207,257-269`）；`contentArea` 从 `.main` 布局根裁剪/8px 量化（`UIWorldObserver.ts:886-897`）；快照冻结（`:944-959`）；R1 关闭立即 `teardownAll()` | **只读几何来源**。本设计不修改 Observer、不扩大采集、不新增字段/标记/监听；建议提供者只读取 `contentArea` 相关最小字段（不使用 `regions` 语义） |
| `PetRuntimeHost` | 单例 Host 持有 `world`（`PetRuntimeHost.ts:28,113-119`），已有能力注册/清理模式（Behavior provider 注册、WeakMap cleanup） | Host 创建并注册唯一的 T2 移动建议提供者（持有 `world.getSnapshot` 只读闭包）；Host 销毁/替换时注销清理；不新增调度器 |
| `PetLayer` 调度/运动 | 唯一自主调度器 `scheduleNext()`（`:645-710`）与唯一 rAF `loop()`（`:1129-1271`）；`bounds()`（`:376-383`）；`startWalk(tx,ty)`（`:713-722`）；`arrived()`（`:724-730`）；位置/物理/拖拽/抛掷/障碍避让 | **唯一位置/物理权威**与最终校验/执行者；T2 仅在现有 `scheduleNext()` 自然 walk 决策分支尝试读取建议，校验通过后复用 `startWalk()`/`loop()`/`arrived()`；不改 Pet2D/物理规则 |
| `safeTarget()` / `refreshObstacles()` / `intersects()` / `nudgeOutOfObstacles()` | `safeTarget()` 零参数随机地面点（`PetLayer.vue:502-514`），受 `bounds()` 与 `.ai-panel/#fab-dock` obstacles 约束（`:480-500`）；`nudgeOutOfObstacles()` 每帧避让（`:516-549`）；`clampPosition()` 边界 clamp（`:432-440`） | 作为 **floor 回退** 和现有障碍查询/推到空白点原语复用；不新增 DOM 查询范围（仅继续使用 `.ai-panel,#fab-dock`） |
| `PetAIController`/`PetIntentExecutor`/`PetBehaviorCoordinator` | `PetBehaviorProposal` 仅 `look` 且无坐标（`PetBehaviorProposal.ts:4-6,17-27`）；`PetIntent` 禁止坐标（`PetIntent.ts:1-4,31-38,127-133`）；`executePetIntent` 的 walk/run 只调用 `safeTarget()`（`PetLayer.vue:296-315`）；`scheduleNext()` 先消费 AI/Behavior 再走本地规则（`:668-710`） | **不接入 T2 世界建议**；现有 AI/Behavior 优先级/规则不变；不向它们提供快照；T2 仅在本地 walk 分支增强目标点选择 |
| `Pet2D.vue` | 正式 `controlled` 模式仅渲染/动画，不控制位置、不建行为机（`Pet2D.vue:31-83,409-437,636-650`） | 完全不变；T2 不改 Pet2D/素材/动画 |
| FeatureFlags / R1 生命周期 | `uiWorldGeometry` 默认 false（`FeatureFlags.ts:18-26`）；R1 enabled 同步通知与 Observer 清理（`PetLayer.vue:1324-1328`、`PetRuntimeHost.ts:148-201`、`UIWorldObserver.ts:507-519`） | T2 必须同时受 `uiWorldGeometry` 与桌宠/页面/Runtime 门控；阶段 9.2 若新增独立移动开关必须另行审批且默认关闭；本 9.1 不新增 flag |

**关键缺口（源码事实）**：当前 `PetLayerAdapter` 无目标/命令接口（`adapter/types.ts:34-46`）；`PetBehaviorCoordinator` 仅 `look` 无坐标；`PetIntent` 禁止坐标；`PetLayer` 当前不读取 `world.getSnapshot()` 也没有外部目标入口；因此 T2 需要设计一个极窄建议契约与提供者（见 §4/§5），不能假装现有通道可直接传目标。

---

## 3. 完整数据流（Mermaid）

```mermaid
flowchart TD
  subgraph R1["现有 8.2-R1 只读层（不修改）"]
    PL["PetLayer.vue<br/>settings.enabled 同步 watcher"]
    AD["PetLayerAdapter<br/>enabled 窄通知"]
    HOST["PetRuntimeHost<br/>Runtime 生命周期与能力管理"]
    WO["UIWorldObserver<br/>R1 门控 + 冻结快照"]
    PL -->|"notifyEnabledChange 布尔"| AD
    AD --> HOST
    HOST -->|"sync / pause / dispose"| WO
  end

  subgraph T2["9.2 候选 T2 / B-lite 闭环（本报告仅设计，未实施）"]
    REG["单槽注册<br/>registerUIWorldMoveSuggestionProvider"]
    PR["UIWorldMoveSuggestionProvider<br/>只读 getSnapshot + 纯目标生成<br/>无 DOM / 无定时器 / 无缓存"]
    TAKE["takeUIWorldMoveSuggestion(request)<br/>PetLayer 自然调度边界主动拉取"]
    VAL["PetLayer 最终校验<br/>门卫 + 建议资格 + bounds + obstacles"]
    EXEC["复用现有执行<br/>startWalk / pos.target / loop / arrived"]
    FLOOR["现有 floor 回退<br/>safeTarget 本地随机规则"]
    CANCEL["cancelWorldMove(reason)<br/>清目标/不强制/不续跑旧建议"]
  end

  FORBIDDEN["禁止：AI / PetBehaviorCoordinator / Pet2D<br/>不获得几何快照、不控制位置"]

  HOST -->|"注册唯一 Provider（getSnapshot 只读闭包）"| REG
  REG --> PR
  WO -->|"getSnapshot() 仅此路径读取"| PR
  PL -->|"自然 walk 分支且 T2 开关开启"| TAKE
  TAKE --> PR
  PR -->|"单目标建议或 null（纯数据）"| PL
  PL -->|"执行前再次 isStillCurrent + 本地校验"| PR
  PL -->|"校验通过"| VAL
  VAL -->|"通过"| EXEC
  VAL -->|"失败/无建议/过期"| FLOOR
  EXEC -->|"到达/结束"| FLOOR
  EXEC -.->|"用户拖动/关闭桌宠/页面变化/隐藏/reducedMotion/内容区或版本变化/过期"| CANCEL
  CANCEL -.-> FLOOR
  PR -.->|禁止传递快照或位置控制| FORBIDDEN
  PL -.->|唯一写 pos| EXEC
```

**数据流责任表**

| 问题 | 本设计结论 |
|---|---|
| 谁读取 `world.getSnapshot()` | **只有 `UIWorldMoveSuggestionProvider`**（通过 Host 注册时注入的 `getSnapshot: () => world.getSnapshot()` 只读闭包）。PetLayer 不接收原始快照，只接收建议纯数据和调用 `isStillCurrent` 布尔校验；AI、`PetBehaviorCoordinator`、`Pet2D` 永不读取快照/建议 |
| 谁生成目标点 | **Provider**：在一次 `takeSuggestion(request)` 中读取当前快照，基于 `contentArea`、`viewport`、`revision/pageEpoch/capturedAt` 与请求中的 `petWidth/petHeight/padding` 生成至多一个 `UIWorldMoveSuggestion`（或 null）；无状态、无定时器、无 DOM |
| 谁负责目标有效性校验 | **双层**：Provider 做“来源候选/快照相关预检”（生成时 + `isStillCurrent` 重新读取当前快照校验 `contentArea` 包含/`pageEpoch`/`revision`/`expiresAt`/新鲜度）；**PetLayer 做最终校验与否决**（重新调用 `isStillCurrent` 并检查用户/状态门卫、`bounds()`、`obstacles` 相交、时间/版本、`roam`/`reducedMotion`）。任何一层失败都不移动 |
| 谁负责实际移动 | **PetLayer** 唯一负责；复用现有 `startWalk(tx,ty)` 设置目标、现有 `loop()` 每帧移动、`arrived()` 到达清理；Provider/Host 不写 `pos`/不调用执行函数、无第二位置控制者 |
| 如何处理快照过期 | **修订以 §14.2 为准**：任何获取/校验（含 `revision` 变化与执行中每帧）都检查当前快照 `capturedAt` 新鲜度（`now - capturedAt <= MAX_SNAPSHOT_AGE_MS`，初值 3000ms、9.2 标定）及建议绝对 `expiresAt`（建议过期时间取 `min(now+TTL, capturedAt+MAX_SNAPSHOT_AGE_MS)`）；超出则拒绝使用/立即取消并回退 floor，不强制移动；无事件页面快照老化会回退 floor，此限制见 §14.2/§14.6 |
| 如何处理 `pageEpoch` 变化 | 建议绑定 `sourcePageEpoch`；`validateSuggestion` 要求当前快照 `pageEpoch === sourcePageEpoch`；页面/路由切换后 Observer `deactivatePage` 清空快照并递增 `pageEpoch`（`UIWorldObserver.ts:397-443,498-505`），PetLayer 校验失败**必须立即取消**当前世界目标；重新激活后须在自然调度边界重新取建议，不复用旧建议 |
| 如何处理 `revision` 变化 | **修订以 §14.2 为准**：`revision` 变化不必然取消；重新读取当前快照并重新校验 `pageEpoch`/新鲜度/`contentArea` 包含/`expiresAt`；目标仍在当前 `contentArea` 且有效则继续移动（更新已验证 revision 基线，不清目标、不重启）、避免无意义重复取消导致移动饥饿；仅当目标失效/`contentArea` 不再包含/快照过期/不可用时取消并回退 floor |

> 时钟约定：`UIWorldSnapshot.capturedAt` 来源于 `UIWorldObserver.now()`（默认 `Date.now()`，`UIWorldSnapshot` 捕获时间；`UIWorldObserver.ts:136,948-953`）。T2 的 `createdAt/expiresAt/now` 统一使用 **`Date.now()`**（与 `PetBehaviorHostSnapshot.now` 一致的墙钟；**禁止**与 PetLayer 的 `performance.now()` 计时混用）；测试注入同一时钟。PetLayer 现有 `loop()` 的运动 `dt`/障碍节流继续使用 `performance.now()`，仅不可用于快照 TTL 比较。

---

## 4. 极窄接口方案比较（A vs B）与选择

任务要求的两种方案：

- **方案 A**：在现有 `PetLayerAdapter` 增加单一移动建议提交接口（Host/提供者 push 给 Adapter，由 Adapter hook 调用 PetLayer 内部入口）。
- **方案 B**：建立**独立的只读移动建议提供者**，由 PetLayer 在自然调度边界主动消费。

| 维度 | A. Adapter 增加单一提交接口 | B. 独立只读建议提供者 + PetLayer 主动消费（推荐） |
|---|---|---|
| **接口耦合** | 高：需修改 `PetLayerAdapter`/`PetLayerAdapterHooks` 共享生命周期契约（当前仅布尔生命周期，`adapter/types.ts:9-47`），把世界移动领域塞入所有阶段共用的 Adapter；Host/生产方需找到当前 Adapter 并 push；Adapter 扩展后未来世界能力易继续堆方法 | 低：`PetLayerAdapter` 保持不动；新增极小独立只读接口（仅 `takeSuggestion`/`isStillCurrent`），Provider 不接触 PetLayer 内部，不进入 Adapter 生命周期契约；不污染 7.1–8.2 回归边界 |
| **生命周期** | 中高：Adapter `dispose()` 需同时处理未消费移动建议/清理挂起状态；Host push 可能在 PetLayer 正在拖动/睡眠/隐藏时到达，必须额外做待处理队列/拒绝/取消；Adapter 注销时可能存在“已提交未消费”清理语义 | 低：Provider 由 Host 单槽注册并在 Host 销毁/替换时清理（与现有 Provider 清理模式一致）；Provider 无状态、无 timer/rAF、无待处理队列；PetLayer 只在自身自然空闲/调度窗口拉取；关闭桌宠/隐藏/路由/销毁时无挂起建议需要协调，PetLayer 只需清当前目标 |
| **测试难度** | 中高：需为 Adapter 接口扩展示例、Host push 时序、忙碌/拖动时挂起/拒绝、dispose 清理写新测试；现有 7.1–7.3 Adapter 测试也需要新增字段/接口桩；测试 push 触发与 PetLayer 自然调度时序较复杂 | 低：Provider 纯函数易单测（注入 fake snapshot/clock/random，断言无 DOM/无 timer/无 storage）；PetLayer 校验可注入 fake provider 独立测；不改变现有 Adapter/行为测试契约；仅新增极少的 Provider 注册/注销与 PetLayer 校验测试 |
| **数据流** | 逆向 push：生产方/Host 主动提交 → Adapter hook → PetLayer；需要 Host 决定何时生产（可能引入额外触发/调度）或缓存待消费建议；容易偏离 PetLayer 的 `scheduleNext()` 自然决策边界 | 正向 pull：PetLayer 在现有 `scheduleNext()` 的自然 walk 分支主动 `take` → Provider 读快照生成建议 → PetLayer 校验执行；完全嵌入现有调度点，无异步队列、无第二调度器；数据流单向、可追踪 |
| **扩展风险** | 高：单一 Adapter 方法可能演变为通用命令/多能力入口（违反本次禁止通用命令总线方向）；PetLayer 外部方法可被其他模块误用调用；未来若增加世界动作将不断扩 Adapter | 低：独立单槽 Provider 仅面向单目标移动建议，未来 B 的 SurfaceGraph/PathPlanner 可在 Provider 内部演进，不扩成多消费者/命令总线；仍须防止 Provider 变成第二调度器（约束：无 timer/rAF/只做按需纯计算） |
| **结论** | 不推荐 | **唯一推荐方案 B** |

**推荐 B 的关键约束（不是通用框架）**

- 只允许**单个** Provider 注册槽；不设计多 Provider、订阅列表、EventBus 几何事件或通用 `PetHostCommand`。
- Provider 只提供“读取当前快照 + 返回单个建议/当前性校验”的只读能力；不提供写入、调度、队列、持久化或直接执行；PetLayer 是唯一控制点。
- Provider 注册/注销由 `PetRuntimeHost` 独占管理；PetLayer 只调用模块导出的 `takeUIWorldMoveSuggestion`/`isUIWorldMoveSuggestionStillCurrent`；若 Provider 未注册或返回 null，按无建议处理，不抛错、不影响现有行为。
- 与现有 `PetBehaviorCoordinator` 的 Provider 模式相似但不共用数据结构/入口；**禁止**把世界建议塞进 `PetBehaviorCoordinator` 或 `PetIntent`。

---

## 5. 推荐接口的 TypeScript 伪代码（方案 B；补充修订见 §14）

> 以下为基础设计伪代码，**本次不创建文件/不实现代码**；建议未来放在现有 `frontend/src/living-pet/world/` 下（不新增目录）。接口只含最小字段；不出现 DOM/Element/文本/业务数据/脚本/命令总线。  
> **补充审查修订（以 §14 为准）**：接入形态细化为**独立只读 Consumer Port**（`createUIWorldMoveConsumer`）；`isStillCurrent` 升级为 `validateSuggestion`（返回含当前 revision 的验证结果，`revision` 变化可重新校验并继续）；`Provider` 工厂/注册/清理及错误隔离以 §14.1 伪代码为准。

```ts
// 设计伪代码：仅展示接口与流程，未落地代码
export const UIWORLD_MOVE_SCHEMA_VERSION = 1 as const

export interface UIWorldMoveTarget {
  readonly x: number
  readonly y: number
}

/** 短生命周期、纯数据、与当前快照版本绑定的单目标移动建议。 */
export interface UIWorldMoveSuggestion {
  readonly schemaVersion: typeof UIWORLD_MOVE_SCHEMA_VERSION
  readonly kind: 'single-target'
  readonly target: UIWorldMoveTarget
  /** 建议生成的来源快照身份 */
  readonly sourcePageEpoch: number
  readonly sourceRevision: number
  readonly sourceCapturedAt: number
  /** 建议自身有效期（使用 Date.now 墙钟） */
  readonly createdAt: number
  readonly expiresAt: number
}

export interface UIWorldMoveSuggestionRequest {
  readonly now: number
  readonly petWidth: number
  readonly petHeight: number
  readonly padding: number
  /** 仅测试可确定性注入；生产由 Provider 内部默认 Math.random */
  readonly random?: () => number
}

export interface UIWorldMoveValidationRequest {
  readonly now: number
  readonly petWidth: number
  readonly petHeight: number
  readonly padding: number
  /** true：执行前强制快照新鲜度校验；false：执行中逐帧身份/过期校验 */
  readonly requireFreshSnapshot: boolean
}

/** 唯一只读建议提供者：只读快照 + 纯目标生成 + 当前性校验；无 DOM/无定时/无位置写入。 */
export interface UIWorldMoveSuggestionProvider {
  takeSuggestion(request: UIWorldMoveSuggestionRequest): UIWorldMoveSuggestion | null
  isStillCurrent(suggestion: UIWorldMoveSuggestion, request: UIWorldMoveValidationRequest): boolean
}

// 单槽模块注册（由 PetRuntimeHost 创建/注册/清理；不是多消费者框架）
export function registerUIWorldMoveSuggestionProvider(
  provider: UIWorldMoveSuggestionProvider | null,
): () => void

export function takeUIWorldMoveSuggestion(
  request: UIWorldMoveSuggestionRequest,
): UIWorldMoveSuggestion | null

export function isUIWorldMoveSuggestionStillCurrent(
  suggestion: UIWorldMoveSuggestion,
  request: UIWorldMoveValidationRequest,
): boolean

/** Host 侧创建 Provider（设计伪代码）：注入只读 getSnapshot，无任何写接口。 */
export function createUIWorldMoveSuggestionProvider(options: {
  getSnapshot: () => import('./UIWorldSnapshot').UIWorldSnapshot | null
  maxSnapshotAgeMs: number   // 设计初值 500ms，9.2 标定
  suggestionTtlMs: number    // 设计初值 2000ms，9.2 标定
  random?: () => number
}): UIWorldMoveSuggestionProvider
```

Provider 内部生成校验（伪代码）：

```ts
// 设计伪代码
function takeSuggestion(req: UIWorldMoveSuggestionRequest): UIWorldMoveSuggestion | null {
  const snapshot = getSnapshot()
  if (!snapshot || snapshot.schemaVersion !== 1) return null
  if (!isFiniteNumber(req.now) || !isFiniteNumber(req.petWidth) || !isFiniteNumber(req.petHeight)) return null
  if (req.petWidth <= 0 || req.petHeight <= 0) return null
  if (!isFiniteNumber(snapshot.capturedAt) || !isFiniteNumber(snapshot.revision) || !isFiniteNumber(snapshot.pageEpoch)) return null
  if (snapshot.contentArea === null) return null
  if (req.now < snapshot.capturedAt || req.now - snapshot.capturedAt > maxSnapshotAgeMs) return null

  const area = snapshot.contentArea
  const pad = Math.max(0, Number.isFinite(req.padding) ? req.padding : 0)
  const minX = area.x + pad
  const maxX = area.x + area.width - req.petWidth - pad
  const minY = area.y + pad
  const maxY = area.y + area.height - req.petHeight - pad
  if (maxX < minX || maxY < minY) return null // contentArea 放不下完整桌宠，不生成

  const rand = req.random ?? random
  const target = {
    x: round2(minX + rand() * (maxX - minX)),
    y: round2(minY + rand() * (maxY - minY)),
  }
  const now = req.now
  return Object.freeze({
    schemaVersion: 1,
    kind: 'single-target',
    target: Object.freeze(target),
    sourcePageEpoch: snapshot.pageEpoch,
    sourceRevision: snapshot.revision,
    sourceCapturedAt: snapshot.capturedAt,
    createdAt: now,
    expiresAt: now + suggestionTtlMs,
  })
}

function isStillCurrent(suggestion: UIWorldMoveSuggestion, req: UIWorldMoveValidationRequest): boolean {
  if (!suggestion || suggestion.schemaVersion !== 1 || suggestion.kind !== 'single-target') return false
  if (!isFiniteNumber(req.now) || !isFiniteNumber(suggestion.createdAt) || !isFiniteNumber(suggestion.expiresAt)) return false
  if (req.now < suggestion.createdAt || req.now > suggestion.expiresAt) return false

  const snapshot = getSnapshot()
  if (!snapshot || snapshot.schemaVersion !== 1) return false
  if (snapshot.pageEpoch !== suggestion.sourcePageEpoch) return false
  if (snapshot.revision !== suggestion.sourceRevision) return false
  if (snapshot.contentArea === null) return false

  if (req.requireFreshSnapshot) {
    if (!isFiniteNumber(snapshot.capturedAt)) return false
    if (req.now < snapshot.capturedAt || req.now - snapshot.capturedAt > maxSnapshotAgeMs) return false
  }

  const area = snapshot.contentArea
  const tx = suggestion.target.x
  const ty = suggestion.target.y
  const pad = Math.max(0, req.padding)
  return tx >= area.x + pad
    && tx + req.petWidth <= area.x + area.width - pad
    && ty >= area.y + pad
    && ty + req.petHeight <= area.y + area.height - pad
}
```

> 说明：本伪代码仅表达接口和校验逻辑；`round2`/类型守卫/冻结工具等实现细节留待 9.2；不引入第三方依赖、不改 EventBus/FeatureFlags/Adapter。

---

## 6. 目标校验算法及失败处理

### 6.1 校验顺序与规则（PetLayer 最终校验，强制重新读取）

在 `PetLayer` 的**自然调度窗口**（现有 `scheduleNext()` 本地 walk 分支，见 §8）获得建议后，按以下顺序校验；任何一步失败立即丢弃建议、不移动、不进入 walk/run：

| 顺序 | 规则 | 失败结果 |
|---|---|---|
| 1 | 基础形态：`suggestion` 非空、`schemaVersion===1`、`kind==='single-target'`、`target.x/y`、`createdAt/expiresAt/sourceRevision/sourcePageEpoch/sourceCapturedAt` 均为有限数；`now >= createdAt && now <= expiresAt` | 丢弃建议，回退现有 floor 本地规则（`safeTarget` 或 idle） |
| 2 | 用户/生命周期门卫：`settings.enabled===true`、`settings.roam===true`、`!reduceMotion`、`hostVisible.value===true`、`!document.hidden`、`!pos.dragging`、`!menuOpen.value`、`!busy`、`state.value==='idle'`、`!pos.target`、无活动一次性动作/睡眠 | 丢弃建议；不改变当前状态；不强制移动 |
| 3 | **重新评估当前快照**：调用 `validateSuggestion(suggestion, { mode:'start', now: Date.now(), petWidth: PET_W, petHeight: PET_H, padding: EDGE_PAD })`（§14.1/§14.2）；要求当前快照非空、`pageEpoch === sourcePageEpoch`、`capturedAt` 在新鲜窗口内、`contentArea` 非空且宠物完整矩形位于当前 `contentArea`（有效 padding≥量化安全内缩）内；`revision` 可因刷新变化，但目标须在新 `contentArea` 内且版本有效 | 丢弃建议；不启动移动；旧目标按取消路径清理；回退 floor |
| 4 | **PetLayer bounds**：`target` 位于 `bounds()` 的 `[minX,maxX] × [minY,maxY]` 内（`PetLayer.vue:376-383`；`PET_W=176/PET_H=182/EDGE_PAD=10/TOP_SAFE=84`），坐标为有限数 | 丢弃建议；不 clamp 后强行执行，不强制移动 |
| 5 | **现有 obstacles 不相交**：执行前用现有 `refreshObstacles(performance.now(), true)` 刷新 `.ai-panel/#fab-dock`（不新增选择器/查询范围），并 `intersects(target.x, target.y)===false`（`PetLayer.vue:480-500`） | 丢弃建议；回退 floor |
| 6 | **执行前再次校验（不信任生成时结果）**：即使第 3 步已通过，仍以当前 `now`/当前快照再次调用 `validateSuggestion(mode:'start')`，并重查 bounds/obstacles/门卫后才允许调用执行；转换校验结果见 §14.2 | 失败不启动移动；已存在旧目标若相关则按取消路径清理，不覆盖新状态 |
| 7 | **全部通过后执行**：设置 `activeWorldMove = suggestion`，复用现有 `startWalk(target.x, target.y)`（`:713-722`）设置 `pos.target/speed/facing/state`，进入现有 `loop()` 直线移动；`startWalk` 自身仍保留 `enabled/roam/!reduceMotion` 门卫；若执行状态未进入 `walk/run`，清空 `activeWorldMove` 并返回 false | 失败则不改位置/不强制移动 |

### 6.2 执行中重新校验与取消（解决“版本一致不等于永远有效”）

- 在现有 `loop()` 的移动分支（`PetLayer.vue:1203-1216`）之前，若存在 `activeWorldMove`：
  1. 使用当前 `Date.now()` 调用 `validateSuggestion(activeWorldMove, { mode:'move', acceptedRevision: validatedRevision, now, petWidth: PET_W, petHeight: PET_H, padding: EDGE_PAD })`（§14.2）；检查当前快照仍存在、`pageEpoch` 不变、`now <= expiresAt`、`contentArea` 仍包含完整宠物目标矩形；若 `revision` 变化则重新验证当前快照新鲜度与目标包含，**目标仍有效则继续并更新 `validatedRevision` 基线，不取消/不重启**；
  2. 检查 `reduceMotion`、`roam`、`settings.enabled`、`hostVisible`、`!document.hidden`、`!pos.dragging` 等状态（执行中若变化则取消）；
  3. 检查当前位置若被现有障碍避让逻辑 `nudgeOutOfObstacles()` 移动或 `pos.target` 被其他路径清空，则同步清空 `activeWorldMove`（不复活旧建议）。
- 任何一项失败：`cancelWorldMove(reason)`（清空 `activeWorldMove`、`pos.target=null`、若处于 `walk/run` 则 `setState('idle')`；在已停用/隐藏/拖动状态不重新调度）；随后如条件允许，由现有 `scheduleNext()` 自然继续 floor（不新开 timer/rAF）；无路径/失败/过期一律回退现有 `worldMode='floor'`。
- **执行前**校验失败：**不得调用 `startWalk`、不得修改 `pos.x/pos.y/pos.target`**，直接走现有本地规则（`safeTarget()`）或保持 idle；不强制移动。

---

## 7. 生命周期与取消机制（Mermaid 时序图）

```mermaid
sequenceDiagram
  autonumber
  participant HOST as PetRuntimeHost
  participant PR as UIWorldMoveSuggestionProvider
  participant WO as UIWorldObserver
  participant PL as PetLayer
  participant LOOP as PetLayer.loop

  HOST->>PR: 创建并注册唯一 Provider（注入只读 getSnapshot）
  Note over PL: 自然调度窗口 scheduleNext()，本地 walk 分支且 T2 开关开启
  PL->>PR: takeUIWorldMoveSuggestion(request)
  PR->>WO: getSnapshot()
  WO-->>PR: 冻结快照 或 null（R1 门控）
  PR-->>PL: suggestion 或 null（纯数据单目标）
  PL->>PR: isStillCurrent(suggestion, requireFreshSnapshot=true)
  PR->>WO: getSnapshot() 重新读取
  WO-->>PR: 当前快照
  PR-->>PL: true 或 false
  alt 所有校验通过
    PL->>PL: startWalk(target.x, target.y)（复用现有执行）
    PL->>PL: activeWorldMove = suggestion
    loop 现有 rAF loop 每帧
      PL->>PR: isStillCurrent(active, requireFreshSnapshot=false)
      PR->>WO: getSnapshot()
      WO-->>PR: current snapshot
      PR-->>PL: true 或 false
      alt 仍有效
        PL->>LOOP: 按现有 pos.target 移动
      else 过期 / revision / pageEpoch / contentArea 变化
        PL->>PL: cancelWorldMove(reason) 清空目标并回退 floor
      end
    end
    PL->>PL: arrived() 清空 activeWorldMove，复用 scheduleNext()
  else 无建议 / 校验失败
    PL->>PL: 不移动；回退现有 safeTarget()/本地 floor 规则
  end
  Note over PL: 用户拖动 / 关闭桌宠 / 路由切换 / 页面隐藏 / reducedMotion 进入 / 新建议
  PL->>PL: cancelWorldMove(reason) 同步清空 pos.target 与 activeWorldMove
  Note over WO,PL: 关闭桌宠时 R1 同步 watcher → Adapter → Host world.sync() → Observer teardownAll()
```

### 7.1 取消事件处理表

| 事件 | 检测/处理方式 | 取消效果 | 失败/后续 |
|---|---|---|---|
| **用户拖动桌宠** | 既有 `onPointerDown()` 置 `pos.dragging=true`、`clearNextTimer()`（`PetLayer.vue:846-860`），转 drag 状态（`:873-884`）；T2 在拖动开始时调用 `cancelWorldMove('user-drag')`；`loop` 拖动分支不移动 | 清空 `activeWorldMove` 与 `pos.target`，用户拖动优先；不恢复旧目标 | drag 结束后由既有逻辑回到 idle/自然调度；旧建议不重放 |
| **用户关闭桌宠** | `settings.enabled` 同步 watcher（`PetLayer.vue:1324-1328`）通知 Adapter→Host→Observer 立即 `teardownAll()`；T2 在同一同步生命周期路径调用 `cancelWorldMove('pet-disabled')`（并在既有 enabled watcher 停 `stopLoop()/clearNextTimer()/resetInteractionState()`，`:1330-1353,604-617`） | 立即停止观察（R1 已验证）、取消世界目标、停止 loop/nextTimer；无残留移动/目标 | 重新开启须重新建立快照并重新取新建议；不恢复旧目标/旧建议 |
| **页面切换** | 路由变更触发 Observer `handleRouteChanged`→`deactivatePage()`（快照清空、`pageEpoch` 递增，`UIWorldObserver.ts:397-443,498-505`）；PetLayer 现有 `useRoute`/`hostVisible` 处理可见性，T2 增加路由变化取消（或下一帧 `isStillCurrent` 检测快照 null/`pageEpoch` 变化） | 取消当前世界目标；不进入新页面继续旧目标 | 新页面允许且新快照就绪后，仅在自然调度边界重新取建议 |
| **页面隐藏** | 既有 `onVisibilityChange()` hidden 分支（`PetLayer.vue:1282-1308`）停 loop/nextTimer/暂停 AI；Observer hidden 清空快照/断开观察（`UIWorldObserver.ts:445-457`）；T2 在 hidden 分支 `cancelWorldMove('document-hidden')` | 清空世界目标，不移动，不重启旧建议 | 恢复可见后由既有 `syncLoop()`/`scheduleNext()` 恢复；需重新取新建议 |
| **`contentArea` 变化** | Observer 产生新 `revision`/`pageEpoch`（滚动/resize/布局/页面重建等）；Provider `validateSuggestion` 在 `pageEpoch` 变化时立即失败，`revision` 变化时重新读取当前快照并判断目标是否仍在当前 `contentArea`；仍在且快照新鲜/未过期则继续（§14.2）；窗口 resize 由 PetLayer 既有 `onWindowResize` 主动 `cancelWorldMove('resize')` 后回退 floor | `pageEpoch` 变化/目标越界/过期取消；仅 `revision` 刷新且目标仍有效则继续不重置移动；resize 取消并回退 floor | 取消后先清旧目标；自然调度可重新取建议；不保留过期/无效目标 |
| **桌宠进入 `reducedMotion` 模式** | 现有 `reduceMotion` 仅初始化时读取一次（`PetLayer.vue:161-163`），`startWalk()` `:714`/`scheduleNext()` `:658`/`canExecutePetIntent()` `:289` 门控；**设计缺口**：需在 9.2 增加对 `matchMedia('(prefers-reduced-motion: reduce)')` change 监听或实时读取，变化时 `cancelWorldMove('reduced-motion')` 并清理监听 | 取消当前世界移动，停止自主漫游，保留现有互动/渲染；不重新调度移动 | 监听需在 `onMounted`/`onUnmounted` 成对清理（避免残留）；9.2 测试必须覆盖动态切换 |
| **新建议替代旧建议** | T2 采用**单槽、不排队**：Provider 每次只返回一个建议；PetLayer 仅在自然调度边界且 idle/无目标时取建议，执行中的旧目标不会被新建议抢占（避免第二调度/强制移动）；若进入替换路径，必须先调用 `cancelWorldMove('replaced')` 清空旧建议/旧目标并恢复 idle，再校验新建议；若在尚未执行阶段取得新建议，直接丢弃未执行的旧建议（不保留队列） | 旧未执行建议丢弃；旧目标取消；不强制移动；无待处理队列 | 无多建议队列/无多消费者；执行中旧建议继续受每帧有效性/用户门卫约束 |
| **目标点过期** | Provider `expiresAt = createdAt + suggestionTtlMs`；执行前要求 `now <= expiresAt`；执行中每帧检查 `now > expiresAt` 即取消；不使用过期路径继续执行 | 取消世界目标，回退 floor | 自然调度重新取建议；若 flag/用户关闭则保持停止 |
| **障碍物出现/碰撞** | 既有 `nudgeOutOfObstacles()`（`PetLayer.vue:517-549`）在 land/移动中检测 intersects 并推到最近空白区、清 `pos.target`；T2 在 nudge/重置/隐藏清理路径同步 `cancelWorldMove('obstacle')` | 放弃原目标，不继续朝向已被阻挡目标 | 保持既有避让/floor 规则 |
| **Provider 不可用/无快照/无安全点/校验失败** | 注册表为 null、`takeSuggestion` 返回 null、快照 null、contentArea 过小/无效、校验失败 | 不移动、不改变位置/状态；回退现有 `safeTarget()`/本地规则；若 `roam=false`/reducedMotion 则保持静止 | 不抛错、不重试强制、不残留 timer |

**关闭桌宠立即停止**补充：`UIWorldObserver` 的同步清理已由 R1 保证（`PetLayer.vue:1324-1328` → `PetLayerAdapter.notifyEnabledChange` → `PetRuntimeHost.ts:150-153` → `world.sync()` → `teardownAll()`）；T2 必须在同一次 enabled 状态变化中同步取消 `activeWorldMove` 并阻止下一帧移动（`loop` 的 `shouldLoop()` 已包含 `settings.enabled`，`:1130-1132`）。**不得**仅在异步下一次调度或路由变化后才清理。

---

## 8. 与现有 PetLayer 的职责边界

| 能力 | PetLayer 职责（唯一权威） | 其他模块职责 |
|---|---|---|
| 位置/物理/边界/拖拽/抛掷/动画 | 保持唯一 `pos`、rAF `loop()`、`bounds()`、`clampPosition()`、重力/拖拽/抛掷、`PetState`、`startWalk()`/`arrived()`；T2 只增加“校验世界建议→复用 `startWalk`”入口与 `activeWorldMove` 单槽 | Provider/Host 不得写 `pos`、不得调用 `startWalk`、不得持有 PetLayer 内部状态/DOM；Pet2D 仅渲染 |
| 自主调度 | `scheduleNext()` 仍是唯一自主调度入口；**T2 仅在现有本地 walk 分支**（`PetLayer.vue:698-702`）尝试取世界建议，替换本次 `safeTarget()` 目标；未取到/失败则原样走本地 `safeTarget()`；不新增 timer/rAF/调度循环 | Provider 无定时器/rAF/轮询；Host 只注册 Provider，不调度移动；AI/Behavior 优先级（`:668-697`）保持不变，不获得几何 |
| 用户交互优先权 | `canExecutePetIntent()` 门卫（`:284-293`）、拖动/菜单/睡眠/一次性/busy 状态、reducedMotion、roam 均继续由 PetLayer 判定；拖动/关闭/菜单/隐藏/路由/pause 时取消世界目标 | Provider 不读取用户输入/不决定优先级；Host/World 只提供数据 |
| 目标生成/几何读取 | **不直接读取** `world.getSnapshot()`（保持 PetLayer 不持有几何快照/不做 DOM 几何解析）；只接收建议纯数据并调用只读 `isStillCurrent` 验证 | Provider 唯一读取 `getSnapshot()`，纯数据生成；Observer 仍唯一 DOM 采集与白名单/永久排除；不修改 Observer 策略 |
| 校验职责 | 最终否决/执行者：再次要求 Provider 重新读当前快照验证（`requireFreshSnapshot=true`）、校验所有用户门卫、`bounds()`、`intersects(obstacles)`、时间/版本；失败不移动 | Provider 负责来源预检与当前快照/`contentArea`/版本/过期校验；Host 负责注册/注销 Provider；二者无执行权 |
| Prompt/数据边界 | 不把建议/目标放入 `PetIntent`/`PetContext`；不持久化建议/目标（现有位置记忆 `wb-pet-position` 保持原样，仅保存实际位置） | 不向 AI/Behavior/Pet2D/EventBus/存储/日志暴露快照或建议；Provider 只使用 `contentArea/viewport/revision/pageEpoch/capturedAt`，不读取 `regions` 或 DOM |

**建议的 `scheduleNext()` 局部职责伪代码（设计，仅示意复用边界）**

```ts
// 设计伪代码：不实现；仅在既有 scheduleNext 的本地 walk 分支加入 T2 尝试
function scheduleNext() {
  // 既有 AI 意图、BehaviorProposal 消费、非 roam/reducedMotion 分支保持不变
  const localDecision = choosePetLocalDecision(Math.random())
  if (localDecision.type === 'walk') {
    if (tryStartWorldMoveSuggestion()) return // 仅校验通过后复用 startWalk；失败不强制
    refreshObstacles(performance.now())
    const target = safeTarget() // 现有 floor 回退，完全不变
    startWalk(target.x, target.y)
  } else {
    // 既有 sit / stretch / groom 分支不变
  }
}

function tryStartWorldMoveSuggestion(): boolean {
  const now = Date.now()
  const suggestion = takeUIWorldMoveSuggestion({ now, petWidth: PET_W, petHeight: PET_H, padding: EDGE_PAD })
  if (!suggestion || !validateWorldMoveSuggestion(suggestion, now)) return false
  activeWorldMove = suggestion
  startWalk(suggestion.target.x, suggestion.target.y)
  if (state.value !== 'walk' && state.value !== 'run') {
    activeWorldMove = null
    return false
  }
  return true
}
```

> 说明：`tryStartWorldMoveSuggestion()` 返回 false 时，调用方继续执行原 `safeTarget()`/`startWalk()` floor 路径；所有 AI/Behavior 语义、概率与输入均未改变。

---

## 9. 最小用户体验（可验证场景）

**目标场景：桌宠在页面可用 contentArea 内自然走到一个安全点，用户随时可打断。**

1. 页面存在 `contentArea`：例如 `/` 页面的 `.main` 布局壳，R1 条件满足（`uiWorldGeometry=true`、Runtime `running`、桌宠 `enabled=true`、页面激活且未隐藏），`world.getSnapshot()` 返回有效 `contentArea` 与当前 `revision/pageEpoch`。
2. 桌宠处于允许自主活动状态：`roam=true`、`!reduceMotion`、未拖动、无菜单、非 busy、`state==='idle'`、无现有目标；阶段 9.2 独立世界移动开关开启（本设计不新增 flag）。
3. 自然调度 `scheduleNext()` 的本地 walk 分支产生一次目标需求；Provider 读取当前快照，在 `contentArea` 内（按宠物完整尺寸和 padding）生成一个安全目标点，返回短生命周期建议（或 null）。
4. PetLayer 执行前重新读取当前快照/时间并完成全部校验（新鲜度、`pageEpoch`/`revision`、`contentArea` 包含、`bounds`、`intersects` obstacles、用户门卫）；通过后复用 `startWalk()`/`loop()` 开始 walk/run。
5. 桌宠沿现有直线移动逻辑自然到达目标：`loop()` 每帧检查建议仍有效；`arrived()` 清空 `activeWorldMove`、保存位置并调用 `scheduleNext()`；之后继续原有本地漫游节奏。
6. 任意用户交互优先打断：拖动开始即取消目标（用户控制位置）；关闭桌宠同步停止观察器和移动；页面切换/隐藏/路由变化/`contentArea` 或版本变化/`reducedMotion` 进入/过期/障碍出现均取消或回退；用户不会看到桌宠被强制移动、抢占拖动或沿过期路径继续走。

**不扩展到**：复杂页面语义识别、元素交互/内容理解、SurfaceGraph/跨表面/攀爬跳跃、Modal/Drawer/Popover 避让、多目标/队列、AI/Behavior 世界决策、Overlay/渲染器变更。

---

## 10. 测试矩阵及验收标准

### 10.1 测试矩阵（阶段 9.2 实施时必须补齐；当前不实施/不新增测试代码）

| 类别 | 用例/断言 | 期望结果 |
|---|---|---|
| **默认关闭/基线** | 新独立移动开关=false 或 `uiWorldGeometry=false`；`takeUIWorldMoveSuggestion` 调用计数=0；无新增观察器/监听/定时器；现有 65、7.1/7.2/7.3、8.2/8.2-R1（核心 84、UI 23）全量回归 | 零新增开销/回调/快照读取；行为与基线逐项一致；回归全通过 |
| **Provider 生成** | 快照 null；`contentArea=null`；contentArea 小于宠物尺寸；`capturedAt` 过期/时钟异常；`schemaVersion` 不合法；随机/边界注入；`take` 返回纯数据；无 DOM/存储/网络/timer | 仅合法快照生成 1 个 `single-target` 建议；目标完整位于 `contentArea` 内；失败返回 null；Provider 无 side effect、无 DOM/timer/storage/console |
| **Provider 当前性校验** | `pageEpoch` 变化；`revision` 变化且目标仍有效 vs `contentArea` 变化/目标不再包含；`expiresAt` 过期；`now` 越界；快照为 null；获取/执行前/`revision` 变化时 `capturedAt` 过期 | `pageEpoch` 变化/过期/越界/目标越界/快照不可用返回 invalid；**`revision` 变化但目标仍有效返回 valid 新 revision 并继续**；获取/执行前新鲜快照校验失败返回 invalid；Provider 每次重新读取当前快照；详细 12 项见 §14.5 |
| **PetLayer 最终校验** | 建议通过但目标在 `bounds` 外；目标与 `.ai-panel/#fab-dock` obstacles 相交；建议过期；`pageEpoch` 不一致；`revision` 变化目标仍有效应继续 vs `contentArea` 变化目标越界应取消；Provider 验证返回 invalid | 失败拒绝且不调用 `startWalk`、不改 `pos.x/pos.y/pos.target`、不进入 walk/run；回退现有 `safeTarget` 本地规则或 idle；`revision` 重校验通过时保持同一 `pos.target` 继续，不强制移动/不重启 |
| **门卫/用户优先级** | `enabled=false`、`hostVisible=false`、`document.hidden=true`、`roam=false`、`reducedMotion=true`、`pos.dragging=true`、`menuOpen=true`、`busy=true`、`state=sleep/非 idle`、`pos.target` 已存在 | 全部拒绝世界建议；`safeTarget`/loop 原有行为不变；reducedMotion 不自主移动 |
| **执行/到达** | 合法建议被接受后调用现有 `startWalk`/`loop`/`arrived`；到达后 `activeWorldMove=null`、`pos.target=null`、`scheduleNext()`；无第二 rAF/timer/调度器 | 位置移动/物理/动画由现有 PetLayer 执行；无新增调度器/目标残留/持久化残留；到达后自然进入既有 floor 节奏 |
| **取消生命周期** | 拖动中断；关闭桌宠（同步 R1 Observer teardown + PetLayer 取消）；路由切换；页面隐藏/恢复；`contentArea`/`revision`/`pageEpoch` 变化；`reducedMotion` 运行中切换；新建议不抢占/未执行旧建议丢弃；过期；障碍出现 `nudgeOutOfObstacles`；Provider 注销/Host destroy | 均立即停止世界移动并清空 `activeWorldMove`/`pos.target`；关闭后无 rAF/timer/观察器/建议残留；恢复后不恢复旧建议；无强制移动；用户拖动始终获胜 |
| **隐私/安全** | 断言 Provider/PetLayer 不读取文本/aria/表单/业务数据；无新增 DOM 标记/选择器/`MutationObserver`/`visualViewport`/`setInterval`；不向 AI/`PetContext`/Behavior/Pet2D/EventBus/`localStorage`/日志发送几何或建议；PetLayer 仍唯一写 `pos`；无通用命令/多 Provider | 全部通过；永久排除/白名单/路由策略不变；无网络/存储/console/AI 泄漏；Pet2D 无变更 |
| **真实 App UI（无头 Chrome + API mock）** | 真实页面开启测试条件后，`contentArea` 中有合法目标；真实点击拖动优先取消；关闭桌宠立即停止；页面切换/隐藏取消；默认关闭时无变化 | 真实 DOM/路由/生命周期行为符合；明确测试为浏览器环境 + 业务 API mock，不宣称真实后端端到端/人工浏览器验收 |
| **性能** | Provider `take`/`isStillCurrent` 耗时、per-frame `isStillCurrent`、无新增 layout reads/timer/rAF；benchmark | 满足 §11 设计预算（阈值在 9.2 实测标定）；无长任务/新增 rAF/定时器/layout thrash |

### 10.2 验收标准（阶段 9.2 若获批实施）

1. 所有强制测试场景通过；任何校验失败/过期/失效均**不强制移动**并安全回退 `floor`（现有 `safeTarget()`/本地规则）或 idle。
2. 现有回归全部通过（65 项桌宠、7.1/7.2/7.3、8.2、8.2-R1 核心 84/UI 23）；TS、UI Token、`pnpm build` 通过；生产无 DEV/测试代码。
3. 默认关闭零新增行为/零新增读取；仅独立开关开启且所有 R1/门卫满足时 Provider 被调用。
4. PetLayer 仍是唯一位置/物理权威；无第二调度器/位置控制者；Pet2D/素材/AI/Behavior/EventBus/后端/持久化无越界修改。
5. 取消/关闭/过期/版本变化测试证明无旧目标继续执行、无资源/监听器泄漏；用户拖动/关闭/隐藏优先于自主移动。
6. 隐私评审通过：无新增 DOM 标记/采集字段/敏感读取；无快照/目标进入 AI/日志/存储；`reducedMotion` 动态切换、独立开关/consent（若新增）与测试入仓/CI 方案经人工确认。

---

## 11. 性能预算和隐私评审

### 11.1 性能预算（设计建议，9.2 需实测标定）

| 项 | 设计预算/约束 | 说明 |
|---|---|---|
| 新调度器/定时器/rAF | **0 新增** | 复用 PetLayer 唯一 `scheduleNext()` 定时器与 `loop()` rAF；Provider/校验不创建 timer/rAF；无轮询 |
| DOM 读取 | **0 新增采集范围** | Provider 只读 `world.getSnapshot()` 内存冻结数据，不访问 DOM；PetLayer 仅复用现有 `.ai-panel/#fab-dock` 障碍查询（既有 200ms 节流，执行前可一次 forces refresh，不新增选择器） |
| Provider `takeSuggestion` | ≤ 1.0 ms/次（设计目标，纯计算 O(1)，最多简单随机采样；无 DOM/layout） | 仅在本地 walk 分支且 flag 开启时调用；可通过测试 benchmark 验证 |
| `isStillCurrent` 校验 | ≤ 0.2 ms/次（字段比较 + 矩形包含，O(1) 内存操作） | 执行前一次 + 执行中每帧一次（仅 activeWorldMove 存在时）；不调用 DOM/layout |
| PetLayer 最终校验 | 执行前 ≤ 1.0 ms（含既有 obstacle force refresh 的原有成本）；不新增每帧 DOM 读取 | 现有 `refreshObstacles(force)` 已知成本；不改变 200ms 节流/每帧 loop 物理 |
| 执行中每帧 | 仅在 `activeWorldMove` 存在时增加少量内存比较（建议 <0.1ms/帧）；不新增 rAF 回调 | 若 benchmark 超标，应降频验证或改为事件驱动取消（需重新评审，但不得引入第二调度器/轮询） |
| 状态/内存 | 无历史队列/缓存；单槽 `activeWorldMove` + 单 Provider；关闭/取消/到达清 null；Provider 无状态 | 无长生命周期几何副本；不持久化 |

> 上述 TTL/最大快照年龄/耗时阈值为设计初值，9.2 实施前需通过真实 App / 压力测试标定并在测试报告记录实测值；不得以未测数字宣称达标。

### 11.2 隐私评审要点

- **采集不变**：保留 `UIWorldObserver` 现有白名单/永久排除/路由策略（`/` whitelist、`/file` `/todo` layout-only、其他 disabled；永久排除 `UIWorldPolicy.ts:33-78,188-219`）；不新增 DOM 标记/字段/监听（无 MutationObserver/visualViewport/额外 scroll/全树查询）；不扫 Modal/Drawer/Popover/iframe。
- **最小数据使用**：T2 Provider 只读取 `UIWorldSnapshot` 的 `contentArea/viewport/revision/pageEpoch/capturedAt` 与必要 `schemaVersion`；**不使用 `regions`**、不读取任何文本/aria/title/输入值/业务属性/DOM 节点；收到的是深冻结纯数据（`UIWorldSnapshot.ts:30-63`）。
- **传播边界**：建议仅存在于 Provider → PetLayer 内存单槽；不写入 EventBus、日志/console、localStorage、IndexedDB、后端、AI/`PetContext`、Behavior/Pet2D、遥测；不新增网络请求；不把快照给任何其他模块。
- **用户控制**：T2 不可默认开启；阶段 9.2 若新增能力开关/consent，按 ADR-09 需独立默认关闭、明确数据范围与撤销入口，本设计不新增 FeatureFlag；当前 `uiWorldGeometry` 独立默认 false；关闭桌宠/关 flag/Runtime pause/页面隐藏/路由禁用立即停止观察与移动。
- **权限与安全**：Provider 只读、无执行权；PetLayer 最终校验/写位置；不暴露 `startWalk`/坐标写接口；不扩展 `PetIntent` 坐标；不开放多消费者；无通用命令总线/`PetHostCommand`；避免 AI/Behavior 伪造目标。
- **评测/测试**：不记录真实文本/业务内容；测试用 fixture/哨兵断言零读取/零输出/无 DOM 变更；浏览器 UI 测试用 API mock 需明确标注边界；隐私评审由人工批准后方可进入 9.2 实施。

---

## 12. 未决问题与 UNKNOWN

| # | 未决问题/UNKNOWN | 影响/需谁确认 |
|---|---|---|
| 1 | **独立移动 FeatureFlag/consent 名称与 UX**：9.2 是否新增独立 flag（建议默认 false，按 ADR-09 不自动开启）及用户可见说明/授权时机；本 9.1 禁止新增 flag | 需产品/隐私/架构人工确认；未确认前不将 T2 作为默认启用功能 |
| 2 | **真实用户价值/目标体验**：用户是否需要基于 `contentArea` 的目标限制；随机/确定性目标选择策略、walk 触发概率是否仍保持本地规则（本设计建议仅在本地 walk 分支替换目标，不改概率） | 需产品/UX 确认与可用性验证；当前无用户研究证据（UNKNOWN） |
| 3 | **Provider 注册/清理实现形态（已在 §14.1 收敛）**：确定采用 Host 单槽 Provider + PetLayer 独立只读 Consumer Port；具体工厂/注册代码仍待 9.2 实现；不扩 Adapter、不做多消费者/命令总线 | 影响测试/生命周期实现；实现验证仍为 UNKNOWN |
| 4 | **`reducedMotion` 动态变化检测**：当前 `PetLayer` 只初始化时读取 `matchMedia`（`:161-163`）；9.2 需新增 change 监听或实时读取以支持“进入 reducedMotion 取消移动”，并清理监听 | 属于 9.2 实施必要改动，需确认接受；否则该取消场景为 UNKNOWN |
| 5 | **时钟/阈值参数**：设计初值调整为 `MAX_SNAPSHOT_AGE_MS=3000`、`SUGGESTION_TTL_MS=2000`（见 §14.2），性能/新鲜度/到达时间阈值需 9.2 实测标定；`capturedAt`/`createdAt/expiresAt` 统一 `Date.now()` 墙钟 | 影响取消频率/无事件页面移动可用性；基准前不可宣称达标 |
| 6 | **`revision` 语义（已在 §14.2 修订）**：不再一律取消；`revision` 变化重新读取当前快照并校验，目标仍有效则继续并更新验证基线，无效则清理后回退；真实滚动/布局下的体验与性能表现仍待 9.2 验证 | 影响体验与旧状态风险；用户需求/实测效果仍为 UNKNOWN |
| 7 | **T2 覆盖路由范围**：`contentArea` 在当前 Observer 的 `/` 和 `/file` `/todo` layout-only 均可产生；T2 是否只允许 `/` 或所有现有允许路由？本设计不新增路由策略，遵循 Observer 当前返回 contentArea；如产品要求更窄需确认 | 影响用户可见范围；不得扩展到 disabled 路由 |
| 8 | **障碍物/避让边界**：T2 仅复用现有 `.ai-panel/#fab-dock` 障碍；Modal/Drawer/Popover/重要 UI 避让不在范围；未来是否扩展需独立设计与隐私评审 | 当前明确不做；若需求变化需新阶段/设计 |
| 9 | **测试基建/CI 与真实环境**：现有 `/tmp` 测试未入 CI；9.2 新测试是否入仓/引入浏览器测试依赖需审批；真实后端/人工桌面浏览器验收仍 UNKNOWN（8.2 保留项） | 影响验收可复现性；需人工确认测试基建方案 |
| 10 | **第二调度器/单位置控制者未来合规性**：当前无实现代码，仅设计约束；需 9.2 实现与测试证明无第二 timer/rAF/调度器、无第二位置写入；当前标 UNKNOWN | 阶段 9.2 实施验收硬门槛 |
| 11 | **过期/规划失败回退实现**：当前无世界建议/路径实现，设计仅规定规则；需 9.2 实现与测试证明回退 floor/idle 不强制移动 | 同 10，UNKNOWN 直至实现验证 |
| 12 | **阶段 9.2 授权/阶段 8.3 约束**：8.3 仍 `DEFERRED / NOT IMPLEMENTED`；阶段 9 实施未授权；T2 是否作为 9.2 唯一范围需人工确认 | 本次报告不构成实施授权 |

---

## 13. 是否建议进入阶段 9.2 实施

**建议：在人工审核通过本设计并明确下列最低条件后，有条件建议进入阶段 9.2 实施（仅限 T2 / B-lite 最小闭环）；当前 9.1 设计阶段不实施代码，也不代表 9.2 已获授权。**

进入 9.2 实施前需确认的最低事项：

1. 批准本设计的**方案 B**（独立只读 Provider、PetLayer 主动消费）与 **T2 范围**（现有 `contentArea` 单目标、复用 `startWalk`/`loop`、取消/过期/floor 回退）；不扩大到 SurfaceGraph/PathPlanner/跨表面/Modal/AI。
2. 明确并批准**独立移动开关/consent**（9.2 如需新增 FeatureFlag/用户说明；本 9.1 不新增）；若无该批准，T2 不得默认启用。
3. 接受 **`reducedMotion` 动态变化检测**（新增 `matchMedia` change 监听/清理）作为 9.2 必要实现项。
4. 接受本设计 §11 的**性能预算标定**与 §10 的**测试矩阵/基线回归门槛**，并明确 `/tmp` 测试入仓/CI 与测试依赖审批方式。
5. 接受 §12 中 UNKNOWN 项的验证职责与关闭条件；尤其不得把未验证的真实用户价值/真实环境性能描述为已成立。

**不建议**在 9.2 同时实施：B 的 SurfaceGraph/PathPlanner、C 的完整 World Engine/行为调度、新标记/采集字段/缩放/MutationObserver、Modal/Drawer 避让、AI/Behavior 几何输入、通用命令总线/多消费者接口、多目标队列、任何位置/物理权威迁移。

本次仅新增本设计报告；未修改业务代码、测试、配置、依赖、SQLite、Go 后端、现有架构文档或阶段 8.3 决策；未新增业务模块/FeatureFlag；未提交、推送、部署。已停止，等待人工审核；**阶段 9.1 设计完成不代表阶段 9.2 实施获得授权**。

---

## §14 补充审查与设计收敛

> 审查日期：2026-12-17  
> 性质：只修改本设计报告，**不实施代码、不修改测试/配置/依赖/FeatureFlag/阶段 8.3 决策/V2.1 架构文档**。  
> 说明：本节回应《阶段 9.1 设计补充审查任务书》，修订前文 Provider 接入、revision 语义、坐标系及 floor 回退竞争；与前文不一致处以本节为准。

### 14.0 补充审查结论摘要

| 审查域 | 结论 | 说明 |
|---|---|---|
| Provider 接入契约 | **PASS（设计收敛）/ UNKNOWN（未实现）** | 收敛为 Host 持有单槽 Provider + PetLayer 独立只读 Consumer Port；禁止 PetLayer 直接依赖完整 `PetRuntimeHost`/`UIWorldObserver`；注册失败/异常安全回退；Host 销毁与 PetLayer 销毁职责分离（§14.1） |
| revision 与快照有效性 | **PASS（设计决策）/ UNKNOWN（未实现验证）** | `pageEpoch` 变化必须立即取消；`revision` 变化重新读取快照并重校验，目标仍有效则继续并更新验证基线，失效才取消回退；避免无意义重复取消造成饥饿（§14.2） |
| 坐标系一致性 | **PASS（常规 viewport CSS px 源码一致）/ UNKNOWN（pinch zoom / CSS transform）** | 正常布局下 `viewport/contentArea/bounds/pos/obstacles` 均为 viewport/client CSS px；8px 量化通过保守 padding 处理；pinch/CSS transform 源码不足以证明一致，标记 UNKNOWN 并排除出 T2（§14.3） |
| floor 回退和目标竞争 | **PASS（设计不变量）/ UNKNOWN（未实现）** | 单一目标所有者、单一调度器；失效先清理旧目标再回退；用户拖动最高优先；状态图见 §14.4 |
| 12 项补充测试场景 | **UNKNOWN（未实施/未执行）** | 当前仅设计验证方式；标记为 UNKNOWN，待 9.2 实现后形成 PASS/FAIL（§14.5） |

### 14.1 Provider 接入契约（只读入参/只读 Port，禁止 PetLayer 依赖 Host）

#### 14.1.1 决策

- **不采用构造参数注入**：不向 `PetLayer` 传 `PetRuntimeHost`/`world`/Provider 实例，避免 App 挂载时序、props/组件耦合、测试需重建整棵组件树及循环依赖风险。
- **采用独立只读 Consumer Port**：`PetLayer` 只从独立世界建议模块导入 `createUIWorldMoveConsumer()` 并获得一个只读端口对象；端口内部只在调用时解析 Host 注册的**唯一 Provider**，不持有 Host/World 实现引用；`PetLayer` 不 import `PetRuntimeHost`/`UIWorldObserver`/DOM 几何模块。
- **Host 是唯一 Provider 创建/注册/清理所有者**：`PetRuntimeHost` 创建 Provider（注入 `getSnapshot: () => world.getSnapshot()` 只读闭包），注册到单槽；Host 替换/销毁时注销自身注册（身份+generation 校验，避免旧清理误删新 Host 的 Provider）。
- **单一 Provider、单消费者端口语义**：不新增命令总线、`PetHostCommand` 或多消费者接口；Provider 无状态、无 timer/rAF、无 DOM 读、无缓存。
- **注册失败处理**：Provider 结构非法/注册抛出异常时注册返回 `ok:false`，不覆盖已有有效 Provider，不抛出到 UI；无 Provider 时 Consumer 的 `takeSuggestion` 返回 `null`、`validateSuggestion` 返回 `invalid('no-provider')`，PetLayer 安全回退现有 floor，不重试、不建 timer。
- **PetLayer 销毁**：`PetLayer` `onUnmounted` 清空 `activeWorldMove`/`pos.target` 并调用本地 `consumer.dispose()`；此后该端口所有调用直接 no-op；**不注销 Host 的 Provider**（Provider 归 Host 所有）；不持有 Provider 闭包引用，无泄漏。
- **RuntimeHost dispose**：清理 WeakMap 中登记的 Provider 注销函数（与现有 feature/behavior/petState cleanup 同生命周期），先注销 Provider 再销毁 Runtime/World（或同一清理序列内幂等清理）；Provider 注销后现有 Consumer 调用返回 no-provider；World 销毁后 `getSnapshot()` 为 null。

#### 14.1.2 TypeScript 伪代码（设计，不落地）

```ts
// 独立模块：frontend/src/living-pet/world/UIWorldMoveSuggestion.ts（设计位置，未创建）
// 仅依赖 type UIWorldSnapshot；不依赖 PetLayer/PetRuntimeHost/UIWorldObserver/DOM
import type { UIWorldSnapshot } from './UIWorldSnapshot'

export type UIWorldMoveValidationReason =
  | 'no-provider'
  | 'provider-error'
  | 'invalid-suggestion'
  | 'page-epoch-changed'
  | 'suggestion-expired'
  | 'snapshot-unavailable'
  | 'snapshot-stale'
  | 'target-outside-content-area'
  | 'invalid-request'

export interface UIWorldMoveValidationRequest {
  readonly mode: 'start' | 'move' | 'revalidate'
  readonly now: number
  readonly petWidth: number
  readonly petHeight: number
  readonly padding: number
  /** move/revalidate 时由 PetLayer 持有的已接受 revision */
  readonly acceptedRevision?: number
}

export type UIWorldMoveValidationResult =
  | {
      readonly ok: true
      readonly revision: number
      readonly pageEpoch: number
      readonly capturedAt: number
      readonly revalidated: boolean
    }
  | { readonly ok: false; readonly reason: UIWorldMoveValidationReason }

export interface UIWorldMoveSuggestionProvider {
  takeSuggestion(request: {
    readonly now: number
    readonly petWidth: number
    readonly petHeight: number
    readonly padding: number
    readonly random?: () => number
  }): UIWorldMoveSuggestion | null
  validateSuggestion(
    suggestion: UIWorldMoveSuggestion,
    request: UIWorldMoveValidationRequest,
  ): UIWorldMoveValidationResult
}

/** 只读 Consumer Port：PetLayer 唯一依赖；解析失败/关闭后安全 no-op。 */
export interface UIWorldMoveSuggestionPort {
  takeSuggestion(request: {
    readonly now: number
    readonly petWidth: number
    readonly petHeight: number
    readonly padding: number
  }): UIWorldMoveSuggestion | null
  validateSuggestion(
    suggestion: UIWorldMoveSuggestion,
    request: UIWorldMoveValidationRequest,
  ): UIWorldMoveValidationResult
  dispose(): void
}

// 单槽注册（模块内部状态；非多消费者/命令总线）
export interface UIWorldMoveProviderRegistration {
  readonly ok: boolean
  readonly reason?: 'invalid-provider'
  unregister(): void
}

let currentProvider: UIWorldMoveSuggestionProvider | null = null
let providerGeneration = 0

export function registerUIWorldMoveSuggestionProvider(
  provider: UIWorldMoveSuggestionProvider | null,
): UIWorldMoveProviderRegistration {
  try {
    if (!provider
      || typeof provider.takeSuggestion !== 'function'
      || typeof provider.validateSuggestion !== 'function') {
      return { ok: false, reason: 'invalid-provider', unregister: () => {} }
    }
    if (currentProvider === provider) {
      return { ok: true, unregister: () => {} }
    }
    currentProvider = provider
    providerGeneration += 1
    const owner = provider
    const ownerGeneration = providerGeneration
    return {
      ok: true,
      unregister: () => {
        // 只清自己，旧 Host 的迟到清理不能清掉新 Host 的 Provider
        if (currentProvider === owner && providerGeneration === ownerGeneration) {
          currentProvider = null
          providerGeneration += 1
        }
      },
    }
  } catch {
    return { ok: false, reason: 'invalid-provider', unregister: () => {} }
  }
}

export function createUIWorldMoveConsumer(): UIWorldMoveSuggestionPort {
  let disposed = false
  return {
    takeSuggestion(request) {
      if (disposed || !currentProvider) return null
      try {
        return currentProvider.takeSuggestion(request)
      } catch {
        return null // Provider 异常隔离：不移动/回退 floor
      }
    },
    validateSuggestion(suggestion, request) {
      if (disposed || !currentProvider) return { ok: false, reason: 'no-provider' }
      try {
        return currentProvider.validateSuggestion(suggestion, request)
      } catch {
        return { ok: false, reason: 'provider-error' }
      }
    },
    dispose() {
      disposed = true
      // 不注销 Host Provider；仅使本 Consumer 失效并断开引用意图
    },
  }
}

// Host 侧 Provider 工厂（注入只读 getSnapshot 闭包）
export function createUIWorldMoveSuggestionProvider(options: {
  getSnapshot: () => UIWorldSnapshot | null
  maxSnapshotAgeMs: number   // 设计默认 3000ms（9.2 标定）
  suggestionTtlMs: number    // 设计默认 2000ms（9.2 标定）
  random?: () => number
}): UIWorldMoveSuggestionProvider { /* 见 §5/§14.2 校验逻辑 */ }
```

Host 接入/清理伪代码（设计）：

```ts
// PetRuntimeHost.ts（设计伪代码，不落地）
const hostWorldMoveCleanups = new WeakMap<PetRuntimeHost, () => void>()

function disposeHostWorldMoveProvider(host: PetRuntimeHost): void {
  const cleanup = hostWorldMoveCleanups.get(host)
  if (!cleanup) return
  hostWorldMoveCleanups.delete(host)
  try { cleanup() } catch { /* 清理异常隔离 */ }
}

// ensurePetRuntimeHost 内，world 创建之后：
const worldMoveProvider = createUIWorldMoveSuggestionProvider({
  getSnapshot: () => world.getSnapshot(), // 只读闭包；Host 为唯一创建者
  maxSnapshotAgeMs: 3000, // 设计初值，9.2 标定
  suggestionTtlMs: 2000,
})
const registration = registerUIWorldMoveSuggestionProvider(worldMoveProvider)
hostWorldMoveCleanups.set(host, () => registration.unregister())

// 替换旧 Host / destroyPetRuntimeHost 时均调用：
disposeHostWorldMoveProvider(currentHost) // 与 feature/behavior/petState cleanup 同序列
// 然后 runtime.destroy() -> world.dispose()
```

PetLayer 接入/销毁伪代码（设计）：

```ts
// PetLayer.vue（设计伪代码，不依赖 PetRuntimeHost/UIWorldObserver）
import { createUIWorldMoveConsumer } from '../../living-pet/world/UIWorldMoveSuggestion'

const worldMovePort = createUIWorldMoveConsumer() // setup 创建一次；按调用时解析当前 Provider
// onUnmounted:
cancelWorldMove('unmounted')
worldMovePort.dispose() // 之后 takeSuggestion=null / validate=no-provider；Host Provider 不受影响
// 不保存/不注销 Host Provider；不向 Pet2D/AI/Behavior 传递 port
```

**注册失败/异常/清理行为表**

| 场景 | 处理 | 结果 |
|---|---|---|
| Provider 结构非法（null/缺方法） | 注册返回 `{ok:false, reason:'invalid-provider'}`，不修改 `currentProvider` | 已有 Provider 继续可用；无 Provider 时 Consumer 返回 no-provider，PetLayer 走现有 floor，无强制移动 |
| 注册函数内部异常 | try/catch 返回 `ok:false`，不抛出 | UI/Host 正常运行；T2 不生效；无重试 timer |
| Provider 方法抛异常 | Consumer 捕获：`takeSuggestion` 返回 null；`validateSuggestion` 返回 `{ok:false, reason:'provider-error'}` | PetLayer 拒绝/取消世界目标并回退 floor，不崩溃 |
| 重复注册同一 Provider | 幂等返回 ok；不重复增加引用 | 无重复订阅/状态 |
| 新 Host 替换旧 Provider | 新 Provider 生效；旧注册 `unregister` 经 identity+generation 检查为 no-op | 旧清理不会误删新 Provider |
| Host 注册失败 | Host 不保留清理/或清理 no-op；PetLayer 无 Provider 可消费 | T2 自动降级为基线 floor；无用户报错/无轮询 |
| PetLayer 销毁 | `cancelWorldMove` + `worldMovePort.dispose()` | Provider 调用停止；无本地目标/定时器残留；Host Provider 由 Host 生命周期管理 |
| Host dispose | 注销唯一 Provider 清理函数 → runtime.destroy/world.dispose | Provider 不再被调用；Consumer 调用 no-provider；无监听/定时器/DOM 残留 |

#### 14.1.3 依赖关系（Mermaid）

```mermaid
flowchart LR
  subgraph W["living-pet/world/UIWorldMoveSuggestion.ts（纯类型/单槽注册/Consumer Port）"]
    TYPES["UIWorldMoveSuggestion / Validation 类型"]
    REG["单槽 Provider 注册表<br/>Provider 生命周期由 Host 管理"]
    PORT["createUIWorldMoveConsumer<br/>只读 Consumer Port"]
    FACTORY["createUIWorldMoveSuggestionProvider<br/>注入只读 getSnapshot"]
  end
  SNAP["UIWorldSnapshot.ts<br/>仅类型"]
  HOST["PetRuntimeHost.ts"]
  WOBS["UIWorldObserver.ts"]
  PET["PetLayer.vue"]
  FORBID["AI / PetBehaviorCoordinator / Pet2D"]

  SNAP -->|"type-only import"| TYPES
  HOST -->|"导入 factory/register"| W
  HOST -->|"创建并持有唯一 world"| WOBS
  HOST -->|"注入 getSnapshot 闭包"| FACTORY
  PET -->|"导入 createUIWorldMoveConsumer"| PORT
  PET -->|"只读 take/validate"| PORT
  PORT -->|"按调用解析唯一 Provider"| REG
  REG -->|"当前 Provider 实例"| FACTORY
  FACTORY -->|"getSnapshot 只读"| WOBS
  PET -.->|"禁止 import 完整 Host"| HOST
  FORBID -.->|"禁止获取快照/建议/控制位置"| W
  FORBID -.->|"不得写 pos"| PET
```

依赖说明：`UIWorldMoveSuggestion.ts` 只 type-only 引用 `UIWorldSnapshot`，不 import `PetRuntimeHost`、`UIWorldObserver` 运行时实现、`PetLayer` 或 Vue/DOM；`PetLayer` 只 import 纯建议模块的 Consumer Port 工厂，不 import Host/World；Host import world 模块与 Observer；形成 `Host → world-suggestion/UIWorldObserver`、`PetLayer → world-suggestion` 的单向依赖，无循环依赖。

### 14.2 revision 与快照有效性语义（避免移动饥饿）

#### 14.2.1 语义决策

| 条件 | 处理 | 是否取消当前移动 | 说明 |
|---|---|---|---|
| `pageEpoch` 改变 | `validateSuggestion` 返回 `{ok:false, reason:'page-epoch-changed'}` | **必须立即取消** | 页面身份已变，旧目标/旧快照绝不延续；清理后回退 floor；重开/切页后仅在自然调度边界取新建议 |
| `revision` 改变，目标仍有效 | 重新读取当前快照，验证 `pageEpoch` 相同、快照新鲜（`capturedAt`）、`contentArea` 有效且目标完整矩形仍在当前 `contentArea`、建议未过期；返回 `{ok:true, revision:新值, capturedAt:新值, revalidated:true}` | **不取消、不重启** | 仅更新 `validatedRevision/validatedCapturedAt` 验证基线；保持同一 `pos.target/state/speed`；不调用 `scheduleNext`、不重建 rAF/timer；解决无意义重复取消 |
| `revision` 改变且 `contentArea` 改变/目标不再包含 | 同一重校验失败，返回 `target-outside-content-area`（或非法/过期） | **取消** | 先清 `activeWorldMove` 与 `pos.target`，再回退 floor/idle；不执行越界目标 |
| `capturedAt` 超出有效期 | `takeSuggestion` 拒绝生成（返回 null）；`validateSuggestion` **所有 mode（start/move/revalidate）**都检查当前快照 `capturedAt` 有效且 `now - capturedAt <= MAX_SNAPSHOT_AGE_MS`，超期返回 `snapshot-stale`；`suggestion.expiresAt = min(now + suggestionTtlMs, snapshot.capturedAt + maxSnapshotAgeMs)` | 拒绝使用/取消并回退，不启动/不继续 | 设计初值 `MAX_SNAPSHOT_AGE_MS=3000ms`、`SUGGESTION_TTL_MS=2000ms`（9.2 标定）；快照是无事件事件驱动刷新，闲置页面快照自然老化后 T2 会拒绝并回退 floor；若未来要在无事件页面持续支持，需单独设计按需只读刷新（不在本阶段/T2 范围，UNKNOWN）；不新增轮询/高频扫描 |
| 快照不可用（null/关闭/隐藏/路由禁用/flag 关） | 返回 `snapshot-unavailable` 或 `no-provider` | **取消** | 清目标；R1 关闭桌宠立即停止观察；安全回退现有 floor（若允许）或 idle；不强制移动 |
| 建议过期（`now < createdAt || now > expiresAt`） | 返回 `suggestion-expired` | **取消/不启动** | 绝对 TTL（从 `createdAt` 起算，不因 revision 重校验延长）；不允许过期建议继续执行 |
| 目标无效/校验失败 | 返回具体 reason；PetLayer 不调用 `startWalk`/不写 `pos` | 不启动/取消旧目标 | 失败不强制移动、不 clamp 强推；回退现有 `safeTarget()`/idle |
| `revision` 无变化但目标被 obstacles 阻挡 | PetLayer 本地 `intersects`/`nudgeOutOfObstacles` 处理 | 取消 | 既有避让清 `pos.target` 时同步清 `activeWorldMove`；回退 floor |
| `contentArea` 改变但 `pageEpoch`/`revision` 未变（理论异常） | 每次 `validateSuggestion` 都基于当前快照 `contentArea` 检查目标完整矩形 | 目标不再包含则取消 | 不依赖 revision 变化作为唯一判据；仍以当前快照矩形为准 |

**关键判断答复**：`revision` 变化**不是必须立即取消**；`revision` 是快照刷新代际，不是页面身份。正确语义是**重新读取当前快照并重新校验**：只有 `pageEpoch` 变化/目标不再位于当前 `contentArea`/快照过期（`capturedAt` 超期）或不可用/建议过期/用户或本地校验失败才取消。若仅因 `revision` 刷新（如 Observer 的 IO/RO 初始化回调、滚动后布局重测、无关布局事件）就取消，会造成反复取消→重新等待调度→再取消的移动饥饿；因此采用“重校验通过则继续，更新验证基线但不重启移动”的策略。**饥饿缓解与快照新鲜度的边界**：`revision` 刷新且新快照新鲜/目标有效时继续，不因 revision 本身取消；`capturedAt` 老化属于真实快照有效期到期（按上文规则拒绝并回退 floor），不是无意义的重复取消；取消后不在同一 tick 立即重新取建议/重试，避免取消-重试风暴；若真实页面因无事件导致快照老化过频，9.2 需实测并评估单独的按需只读刷新设计（当前 UNKNOWN，不新增轮询）。

#### 14.2.2 修订后的校验接口伪代码

```ts
// 设计伪代码：Provider.validateSuggestion 核心逻辑（不落地）
function validateSuggestion(
  suggestion: UIWorldMoveSuggestion,
  request: UIWorldMoveValidationRequest,
): UIWorldMoveValidationResult {
  const now = request.now
  if (!isValidSuggestionShape(suggestion) || !isFiniteNumber(now)) {
    return { ok: false, reason: 'invalid-suggestion' }
  }
  if (now < suggestion.createdAt || now > suggestion.expiresAt) {
    return { ok: false, reason: 'suggestion-expired' }
  }
  const snapshot = getSnapshot()
  if (!snapshot) return { ok: false, reason: 'snapshot-unavailable' }
  if (snapshot.schemaVersion !== suggestion.schemaVersion) {
    return { ok: false, reason: 'invalid-suggestion' }
  }
  if (snapshot.pageEpoch !== suggestion.sourcePageEpoch) {
    return { ok: false, reason: 'page-epoch-changed' }
  }

  const revisionChanged = request.mode !== 'start'
    && request.acceptedRevision !== undefined
    && snapshot.revision !== request.acceptedRevision

  // 所有 mode 每次校验都检查当前快照 capturedAt 有效期（拒绝使用过期快照）
  if (!isFiniteNumber(snapshot.capturedAt)
    || now < snapshot.capturedAt
    || now - snapshot.capturedAt > options.maxSnapshotAgeMs) {
    return { ok: false, reason: 'snapshot-stale' }
  }
  // 建议过期期限不得超过快照有效期（Provider 生成时已取 min）
  if (now > Math.min(suggestion.expiresAt, snapshot.capturedAt + options.maxSnapshotAgeMs)) {
    return { ok: false, reason: 'suggestion-expired' }
  }

  if (!isTargetInsideContentArea(suggestion.target, request, snapshot.contentArea)) {
    return { ok: false, reason: 'target-outside-content-area' }
  }

  return {
    ok: true,
    revision: snapshot.revision,
    pageEpoch: snapshot.pageEpoch,
    capturedAt: snapshot.capturedAt,
    revalidated: revisionChanged,
  }
}
```

PetLayer 使用修订接口（伪代码）：

```ts
// 设计伪代码：执行前
const startResult = worldMovePort.validateSuggestion(suggestion, {
  mode: 'start', now: Date.now(), petWidth: PET_W, petHeight: PET_H, padding: EDGE_PAD,
})
if (!startResult.ok) return fallbackToFloor() // 不强制移动
// 同时做本地用户门卫/bounds/obstacles/预计到达时间检查（§6）

// 设计伪代码：执行中每帧（已有 loop 内，非新增 rAF）
const result = worldMovePort.validateSuggestion(activeWorldMove.suggestion, {
  mode: 'move',
  now: Date.now(),
  petWidth: PET_W, petHeight: PET_H, padding: EDGE_PAD,
  acceptedRevision: activeWorldMove.validatedRevision,
})
if (!result.ok) {
  cancelWorldMove(result.reason) // 先清旧目标（pos.target=null/active=null/state idle）
  maybeResumeFloor()             // 仅在允许时由现有 scheduleNext 自然恢复，不新建调度器
} else {
  // 无论 revision 是否变化，保持同一 pos.target/state；仅更新基线
  activeWorldMove.validatedRevision = result.revision
  activeWorldMove.validatedCapturedAt = result.capturedAt
  // revisionChanged=true 时继续按现有 loop 移动，不取消、不重置进度
}
```

**饥饿分析与附加约束**：
- 不因 `revision` 变化调用 `cancelWorldMove` 或重置 `pos.target`；验证通过只更新基线。
- 同一帧不反复重验/循环；每帧至多一次 `validateSuggestion`（纯内存 O(1)），无新 timer/rAF。
- `revision` 变化导致失败时只取消一次；取消后不立即在同一 tick 再取建议/重试，回到现有 `scheduleNext` 800–1800ms 自然节奏或 idle，避免取消-重试风暴。
- 建议 TTL 不因 revision 重校验而延长；避免无限续期导致“过期建议继续执行”。
- 若目标距离导致预计到达时间超过剩余 TTL，PetLayer 应在启动前拒绝（不在中途才发现必然过期）；具体等待时间预算在 9.2 标定。

### 14.3 坐标系一致性

#### 14.3.1 源码事实

| 项 | 源码事实 | 坐标定义/影响 |
|---|---|---|
| `UIWorldSnapshot.viewport` | `UIWorldObserver.ts:962-979` 读 `window.innerWidth/innerHeight`，`Math.round`，回退 `documentElement.clientWidth/Height` | viewport CSS pixels，原点为视口左上；非 `visualViewport` pinch 缩放后的 visual viewport |
| `contentArea` | `UIWorldObserver.ts:886-897`：`layoutRoot = .main` 布局壳，`measureElementRect()` 用 `getBoundingClientRect()` 得 `left/top/width/height`（`:983-996`）；先与 `viewportRect {0,0,width,height}` 求交（`UIWorldPolicy.ts:222-232`），再 `quantizeUIWorldRect()` 按 8px floor 量化（`:234-243`） | viewport/client CSS px（`UIWorldRegion.ts:12-18,32`）；经裁剪与 8px 向下量化 |
| `PetLayer.bounds()` / `pos` | `PetLayer.vue:376-383` `bounds()` 用 `window.innerWidth/innerHeight`、`PET_W=176`、`PET_H=182`、`EDGE_PAD=10`、`TOP_SAFE=84`；`:208-221` `pos.x/y` 为左上角坐标；`:385-389` `applyTransform` 用 `translate3d(pos.x,pos.y,0)`；`:1667-1685` `.pet-layer fixed inset:0`、`.pet` 绝对定位 left/top=0 宽高 176×182 | viewport CSS px，左上角为锚点；`bounds` 返回合法左上角范围 |
| `obstacles` / `intersects` | `PetLayer.vue:480-494` `.ai-panel,#fab-dock` 用 `getBoundingClientRect()` 得到视口坐标并四周外扩 8px；`:496-500` `intersects(x,y)` 以 `(x,y)` 左上角加 `PET_W/PET_H` 判断相交 | viewport CSS px；与 `pos` 同一坐标系 |
| 指针拖动 | `PetLayer.vue:888-904` 用 `e.clientX/clientY` 减去拖拽偏移，clamp 后写 `pos.x/pos.y` | client CSS px（常规视口坐标） |
| 滚动/resize 触发 | Observer 限域 scroll + window resize 触发 100ms 合并刷新（`UIWorldObserver.ts:523-583,679-688,690-705`）；PetLayer 有 `onWindowResize()`（`:1274-1280`）重算 obstacles/clamp | 滚动/尺寸变化后 `getBoundingClientRect` 与 `innerWidth/Height` 变化；快照刷新产生新 `revision`/`capturedAt` |
| zoom / CSS transform | 源码无 `visualViewport` 监听、无 CSS transform 祖先补偿；`getBoundingClientRect()` 返回变换后的视口矩形 | pinch zoom、visualViewport offset/scale、祖先 CSS transform 对固定层/布局层的影响**源码不足以证明一致 = UNKNOWN** |

#### 14.3.2 设计规则

1. **统一坐标单位**：T2 明确统一采用 **viewport/client CSS pixels**；`contentArea`、`viewport`、`bounds()`、`pos`、`obstacles`、目标点均在该坐标系；**不使用 document 坐标、不混合 canvas DPR/设备像素**。
2. **锚点与完整矩形**：目标点是宠物**左上角**（与 `pos.x/pos.y` 一致），不是中心点；宠物占据完整矩形 `[x, x+PET_W] × [y, y+PET_H]`；Provider 生成/校验以该完整矩形位于 `contentArea` 内（扣除 padding）且左上角位于 `bounds()` 内为准；**不进行中心点/半宽高隐式转换**。`Pet2D` 尺寸/DPR 只影响绘制，不参与坐标换算。
3. **量化误差**：`quantizeUIWorldRect` 对 `x/y/width/height` 分别 `Math.floor(.../8)*8` 并 `Math.max(0,...)`。因此：
   - `x/y` 向下对齐可能使 `contentArea` 左/上边界相对原始矩形向外扩最多 **7px**；
   - `width/height` 向下取整最多使右/下边界收缩 **7px**；
   - 量化后的 `contentArea` **不是原始矩形的严格子集**（左/上可能外扩）。
   - 处理：T2 **只信数量化后的 `contentArea`**，不读取原始未量化矩形，不按原始 DOM 重新猜测；对内容区完整包含采用保守有效 padding：`effectivePadding = max(request.padding, UIWORLD_QUANTIZE_STEP + 2)`（即至少 10px，与 `EDGE_PAD=10` 一致），确保宠物矩形不落在量化外扩边缘；比较使用严格不等式（仅允许浮点误差 `EPS=1e-6`，不允许额外放宽 8px）。
   - Provider 生成目标时在量化后的 `contentArea` 内按 `effectivePadding` 取合法范围，结果四舍五入到 2 位小数后再次校验；PetLayer 使用内部 `pos` 浮点数移动，`applyTransform` 的 `toFixed(2)` 只是显示取整（±0.005px），到达时 `loop()` 直接写入目标坐标；校验避免累计取整漂移。
4. **scroll**：`contentArea` 是**当前视口坐标**；页面滚动后 Observer 通过限域 scroll 事件触发 100ms 刷新快照（新一轮 revision/capturedAt），PetLayer 重新校验目标是否仍在当前 `contentArea`。T2 目标是 viewport 坐标（不是绑定滚动内容的表面锚点）；若滚动后目标仍在 contentArea 内且快照新鲜可按 revision 重校验继续，否则取消回退 floor；**滚动元素附着/表面锚定不在 T2 范围**（UNKNOWN/非目标）。
5. **resize**：窗口尺寸变化会改变 `window.innerWidth/Height`、`bounds()`、`contentArea`、`obstacles`；PetLayer `onWindowResize()` 已有 clamp/避让。T2 设计在 `onWindowResize` **主动取消当前世界目标并回退 floor**（避免 clamp/旧目标交叉），下一次自然调度才重新取建议；Observer window resize 触发新快照。
6. **zoom / CSS transform**：pinch zoom（`visualViewport` 偏移/缩放）与祖先 CSS transform 对固定 `.pet-layer` 与 `getBoundingClientRect` 的关系无源码证明；T2 **明确排除**这些场景，校验若发现无法保证一致则按 `snapshot-unavailable`/本地拒绝方式回退 floor；相关场景标记 **UNKNOWN**，需独立设计+真实浏览器验证后才可扩大范围，不得假设一致。
7. **判据结论**：常规无 pinch/CSS transform 桌面布局下，`viewport/contentArea` 与 `bounds()/pos/obstacles` 同为 viewport CSS px、左上锚点完整矩形，源码层面 **PASS**；8px 量化通过保守 10px padding 处理（设计 **PASS**，实际视觉边界 9.2 需浏览器验证）；pinch zoom/CSS transform **UNKNOWN**。

### 14.4 floor 回退与目标竞争（单一目标所有者和状态机）

#### 14.4.1 状态与转换

```mermaid
stateDiagram-v2
  [*] --> disabled
  disabled --> floor_idle: enabled 恢复且 R1 同步完成
  floor_idle --> world_suggestion: scheduleNext 本地 walk 分支且 T2 启用
  floor_idle --> floor_walk: 本地 walk 且无建议或 T2 关闭
  floor_walk --> floor_idle: arrived 或目标清空
  world_suggestion --> world_moving: PetLayer 全部校验通过并 startWalk
  world_suggestion --> floor_walk: 无建议或校验失败，不强制移动
  world_moving --> floor_idle: arrived 或失效取消后清空目标
  world_moving --> floor_walk: 失效取消后回退本地 floor 规则
  world_moving --> idle: reducedMotion 或 roam 关闭，停止移动
  world_moving --> user_drag: pointerdown 用户拖动最高优先
  floor_idle --> user_drag: pointerdown
  floor_walk --> user_drag: pointerdown
  user_drag --> floor_idle: pointerup 结束拖动，现有逻辑
  world_moving --> disabled: settings.enabled 变 false 同步取消
  floor_idle --> disabled: 关闭桌宠
  floor_walk --> disabled: 关闭桌宠
  user_drag --> disabled: 关闭桌宠
  idle --> floor_idle: 条件恢复且自然调度，不恢复旧目标
  idle --> disabled: 关闭桌宠
```

> 状态说明：`floor_idle` / `floor_walk` 统称现有 **floor** 状态（无目标或本地 `safeTarget` 目标）；`world_moving` 失效后进入 floor 前必须先清空旧世界目标（先 `cancelWorldMove` 再回退）。

| 转换 | 触发/守卫 | 目标所有权动作 |
|---|---|---|
| **floor → world suggestion** | 现有 `scheduleNext()` 本地 walk 分支；`enabled/roam/!reduceMotion/!hidden/!dragging/!menu/busy/state=idle/!pos.target`；T2 开关启用；Consumer Port 可用 | 调用 `worldMovePort.takeSuggestion`；此时仍无 `pos.target`；不创建额外 timer/rAF |
| **world suggestion → world moving** | `validateSuggestion(mode:'start')` + 本地 bounds/`intersects(obstacles)`/预计到达时间/用户门卫全部通过 | 设 `activeWorldMove`（记录 suggestion + validatedRevision）并调用现有 `startWalk(target.x,target.y)`；`pos.target` 唯一写入；`targetOwner='world'` |
| **world suggestion → floor** | 无建议/Provider no-op/校验失败 | **不调用 `startWalk`、不写 `pos`**；继续既有本地 `safeTarget()` floor 分支；不强制移动 |
| **world moving → floor** | 失效（pageEpoch/内容区越界/过期/快照不可用/obstacle/nudge/滚动或布局变化等） | 先 `cancelWorldMove(reason)`：清 `activeWorldMove`、`pos.target=null`、若 walk/run 置 idle，`targetOwner='none'`；之后再允许既有 floor 自然调度恢复（不新建调度器/不立即重试） |
| **world moving → idle** | `reducedMotion` 进入、`roam=false`、取消后不可继续、到达前中止 | 清目标/active；不移动；条件满足后由既有自然调度恢复；旧建议不恢复 |
| **world moving → user drag** | `onPointerDown`/`pos.dragging=true`（`PetLayer.vue:846-860,873-884`） | 先 `cancelWorldMove('user-drag')` 清世界目标；进入既有 drag；拖拽期间 loop 不移动非拖动分支；用户拖动最高优先 |
| **world moving → disabled** | `settings.enabled=false` 同步 watcher（`PetLayer.vue:1324-1328`）；R1 Observer 同步 teardown；既有 watcher 停 loop/清 timer | 同一同步路径清除 `activeWorldMove`/`pos.target`；禁止旧建议/旧目标在重新开启后恢复 |
| **world moving → arrival → floor** | 现有 `loop()` 到达 `pos.target` → `arrived()`（`:724-730`） | `arrived()` 清 `pos.target` 同时清 `activeWorldMove`（设计新增清理）；`scheduleNext()` 进入既有 floor 节奏 |

#### 14.4.2 不变量

1. **任意时刻只有一个有效目标**：`targetOwner: 'none' | 'floor' | 'world'` 唯一；`pos.target !== null` 当且仅当 `targetOwner !== 'none'`；`activeWorldMove !== null` 当且仅当 `targetOwner === 'world'`。所有写/清 `pos.target` 的路径统一经过 helper（设计建议 `setFloorTarget`/`setWorldTarget`/`clearTarget`），包括现有 `arrived/resetPosition/restorePosition/nudgeOutOfObstacles/resetInteractionState/goSleep/drag` 等 `pos.target=null` 点（现有 `PetLayer.vue:449,464,543,609,725,756,768,793,838,859,1362,1373`），避免清目标时 `activeWorldMove` 残留。
2. **floor 与 world 不竞争**：Provider 建议只在现有 `scheduleNext()` 本地 walk 分支、idle/无目标时拉取；`pos.target` 已存在/状态非 idle 时拒绝; `world_moving` 期间不进入本地随机 walk 分支；`scheduleNext` 仅在无目标/到达/取消后由既有路径调用。无需第二个调度器。
3. **无效先清理再回退**：任何 world 失效必须先执行 `cancelWorldMove`（`activeWorldMove=null`、`pos.target=null`、`state=idle`、`targetOwner='none'`），然后才决定进入 floor/idle；不得在旧 `pos.target` 未清理前调用 `safeTarget()`/`startWalk()`。
4. **用户拖动最高优先**：`onPointerDown` 在任何移动状态下先清世界目标与 nextTimer 再进入 drag；用户操作不受世界建议覆盖；拖动期间/结束后旧建议不恢复。
5. **关闭/隐藏立即停**：`settings.enabled=false` 同步取消世界目标；R1 Observer teardown；`document.hidden`/路由切换分别由既有隐藏/路由处理与 `cancelWorldMove` 取消；无目标残留。
6. **无第二调度器/位置控制者**：`scheduleNext()`/`loop()`/现有 timer 是唯一调度；Provider/Host/Consumer Port 不创建 timer/rAF、不调用 `startWalk`、不写 `pos`；Pet2D 仅渲染。

### 14.5 补充测试场景（12 项状态与未来验证方式）

> 当前阶段 9.1 **未实施代码/未新增或执行测试**；以下 12 项均标记 **UNKNOWN（未实施/未执行）**；表中“源码既有基础”仅表示已有实现可作为未来验证基础，不代表新功能已通过。阶段 9.2 若获批，需实现测试并更新为 PASS/FAIL。

| # | 场景 | 当前状态 | 未来实施时的验证方式 |
|---|---|---|---|
| 1 | **Provider 注册失败** | **UNKNOWN**（设计已覆盖；未实现） | 注册 null/缺方法 provider → 返回 `ok:false` 且不影响已有 Provider；注册函数/Provider 方法抛异常 → Consumer 返回 no-provider/null、PetLayer 不移动且 floor 正常；无 timer/console/未处理异常 |
| 2 | **PetLayer 销毁后 Provider 不再被调用** | **UNKNOWN**（未实现） | 用 spy Provider 记录 `takeSuggestion/validateSuggestion` 调用数；PetLayer 卸载/`consumer.dispose()` 后触发原定时器/事件/手动尝试，调用计数不增、无世界目标/监听/timer 残留；Host Provider 可被新 PetLayer Consumer 正常复用 |
| 3 | **`pageEpoch` 变化** | **UNKNOWN**（未实现；Observer pageEpoch 递增源码已存在） | 模拟/真实页面切换 `pageEpoch+1`，`validateSuggestion` 返回 `page-epoch-changed`；执行中目标立即清除、`activeWorldMove=null`、`pos.target=null`、无旧目标继续；回退 floor；旧建议不重放 |
| 4 | **`revision` 变化但目标仍有效** | **UNKNOWN**（未实现） | 新 revision 快照 contentArea 仍包含目标且 capturedAt 新鲜/未过期；`validateSuggestion(mode:'move', acceptedRevision:old)` 返回 `ok:true,revalidated:true`；断言同一 `pos.target`/状态/速度继续、无 `cancelWorldMove`、无新 rAF/timer/`scheduleNext`、验证基线更新；连续多次 revision 不反复取消 |
| 5 | **`revision` 变化导致 `contentArea` 变化** | **UNKNOWN**（未实现） | 新快照 contentArea 移动/缩小使目标不再包含或边界越界；`validateSuggestion` 返回 `target-outside-content-area`；先清旧目标再取消，回退 floor 或 idle，不强制移动/不执行旧目标 |
| 6 | **快照过期** | **UNKNOWN**（未实现） | `capturedAt` 超过 `maxSnapshotAgeMs` 时 `takeSuggestion` 返回 null、`validateSuggestion` 所有 mode 返回 `snapshot-stale`；执行中建议超过 `expiresAt`（且不超过 `capturedAt+maxSnapshotAgeMs`）返回 `suggestion-expired`；取消/回退 floor；无事件页面不反复同 tick 重试；revision 刷新时若新快照新鲜则重校验通过，不因 revision 本身取消 |
| 7 | **页面滚动** | **UNKNOWN**（未实现） | 真实/模拟限域滚动触发 Observer 刷新（100ms 合并）产生新 revision；目标仍在新 contentArea 则重验继续，目标出界则取消回退；断言无新增全局 scroll 监听/逐帧 DOM 读取；滚动元素表面锚定不在 T2 测试范围 |
| 8 | **窗口 resize** | **UNKNOWN**（未实现） | 触发 window resize/Observer 刷新；PetLayer `onWindowResize` 取消世界目标并按既有逻辑 clamp/nudge；无旧目标继续、floor 正常；bounds/obstacles 与新 viewport 一致；resize 后下一次自然调度可取新建议 |
| 9 | **坐标边界量化误差** | **UNKNOWN**（未实现） | fixture 使用 8px 量化 contentArea 边界、宠物 176×182；测试目标恰好边界、左/上外扩 7px、1px 越界、浮点舍入；断言仅在 `effectivePadding>=10` 的有效矩形内接受，越界拒绝无强制移动；PetLayer bounds/obstacles 使用相同 viewport CSS px 左上锚点 |
| 10 | **world 目标失效后 floor 正常恢复** | **UNKNOWN**（未实现；现有 floor 机制存在） | 世界移动中触发失效（过期/pageEpoch/内容区/快照 null/obstacle）；验证先清 `activeWorldMove`/`pos.target` 再恢复现有 floor（`safeTarget`/本地 `scheduleNext`/idle）；无旧目标复活、无双重目标、无新增调度器 |
| 11 | **floor 与 world 目标竞争** | **UNKNOWN**（未实现） | 设置 `pos.target` 已存在/状态非 idle 时请求/尝试接受建议 → 世界建议拒绝；world 移动期间不进入本地随机 walk；所有写/清目标路径维护 `targetOwner` 唯一；断言任意时刻最多一个目标、无两个 timer/rAF |
| 12 | **用户拖动立即抢占** | **UNKNOWN**（未实现；现有 onPointerDown/拖动优先源码存在） | world 移动中触发 pointerdown/pointermove：同一事件处理内 `cancelWorldMove('user-drag')` 清世界目标并进入 drag；拖动位置由指针控制、无自动移动覆盖；pointerup 后旧世界目标不恢复；关闭/隐藏/drag 组合优先权仍正确 |

### 14.6 UNKNOWN 与最终结论

#### 14.6.1 尚存 UNKNOWN

| UNKNOWN | 说明 |
|---|---|
| 坐标系 pinch zoom / `visualViewport` / CSS transform | 当前 `readViewport` 只用 `innerWidth/Height`，无 `visualViewport`/transform 补偿；常规布局源码一致 PASS，但动画缩放/浏览器 pinch/祖先 transform 为 UNKNOWN；T2 明确排除 |
| 真实浏览器滚动/resize/视觉边界 | 100ms Observer 合并 + 8px 量化 + 10px padding 在实际 App 布局下是否足够、是否出现视觉贴边/越界，需 9.2 真实浏览器测试 |
| Provider 注册/清理/异常分支 | 设计已定；实现与测试未做（包括旧 Host 清理竞争、Provider 抛错、Consumer dispose） |
| revision 重校验的真实体验/性能 | 设计避免饥饿；真实滚动/布局事件下 revision 频率、每帧内存校验预算、无长任务/无卡顿需 9.2 benchmark |
| 快照新鲜度阈值/TTL/预计到达时间 | 设计初值（如 500ms/2000ms/10px padding）需 9.2 标定；真实用户等待/取消频率未验证 |
| 真实用户价值与验收 | 无用户研究证明 contentArea 目标限制有足够可感知价值；FeatureFlag/consent/UX 未审批 |
| reducedMotion 动态监听 | 现有源码只读一次 `matchMedia`；9.2 需新增 change 监听/清理并测试（当前 UNKNOWN） |
| 第二调度器/单位置控制者实现合规 | 设计约束明确；无代码可验证，需 9.2 测试证明 |
| 测试基建/CI/真实后端/人工桌面浏览器 | `/tmp` 测试未入 CI、真实后端与人工桌面浏览器验收仍 UNKNOWN（沿用 8.2 保留项） |

#### 14.6.2 对四个最终问题的明确回答

1. **方案 B 是否仍然是唯一推荐方案？**  
   **是。** A（扩展现有 Adapter 提交接口）仍因共享生命周期契约耦合、push/挂起清理复杂、回归影响大而不推荐；本次将 B 收敛为“Host 单槽 Provider + PetLayer 独立只读 Consumer Port”，保持极窄接口、无第二位置控制者/第二调度器、无通用命令总线/多消费者。方案 C 仍不采纳；B-lite/T2 仍是推荐的最小验证范围。
2. **是否可以进入阶段 9.2 实施审批？**  
   **可以进入阶段 9.2 实施审批（仅提交审批，不代表已获实施授权）。** 补充审查已明确 Provider 接入/清理、revision 重校验语义、坐标边界、floor/world 状态竞争及 12 项测试设计；审批时需明确同意 §14 修订、§14.3 的 T2 适用边界、以及 §14.6.1 UNKNOWN 的关闭条件；本任务不授予阶段 9.2 实施权限。
3. **尚存哪些 UNKNOWN？**  
   见 §14.6.1：pinch zoom/CSS transform 坐标一致性、真实滚动/resize/视觉边界、Provider 实现/异常/清理测试、revision 重校验实测体验/性能、TTL/新鲜度/padding 阈值、真实用户价值/FeatureFlag/consent、reducedMotion 动态检测、双调度器实现合规、测试基建/真实环境。
4. **是否需要缩小 T2 验证范围？**  
   **核心闭环不需要进一步缩小**（已限定为现有 `contentArea` 单目标、无 SurfaceGraph/PathPlanner/跨表面/AI/Modal），但**必须明确排除并收窄适用边界**：仅正常 viewport CSS px 桌面布局（无 pinch zoom/CSS transform/祖先变换）、仅现有 Observer 允许路由返回的 `contentArea`、单目标/无队列、非滚动元素锚定；若审批要求覆盖 pinch/CSS transform/滚动表面锚定/多表面，则应进一步缩小 T2 或转入新设计阶段，不在 9.2 扩大范围。

本次补充审查仅修改 `frontend/src/pet2d/docs/STAGE9_1_DESIGN_REPORT.md`；未修改业务代码、测试、配置、依赖、FeatureFlag、阶段 8.3 决策或 `docs/LIVING_PET_ARCHITECTURE_V2.md`；未创建业务模块/目录；未提交、推送、部署。已停止，等待人工审核；**阶段 9.1 设计补充完成不代表阶段 9.2 实施获得授权**。
