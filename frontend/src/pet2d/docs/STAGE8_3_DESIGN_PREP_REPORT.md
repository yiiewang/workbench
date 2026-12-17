# 阶段 8.3 设计准备报告（含阶段 8.2 正式验收归档）

> 日期：2026-12-17  
> 仓库根目录：`/data/workspace/tmp/workbench`  
> 状态：阶段 8.2 正式验收归档完成；**阶段 8.3 正式决策为方案 C：`DEFERRED / NOT IMPLEMENTED`（暂缓 / 未实施），不得标记为开发完成**。本报告为决策前的设计准备历史记录，其中原“推荐方案 A”等候选目标已被 2026-12-17 正式决策取代，不得据此实施；正式决策见 `frontend/src/pet2d/docs/STAGE8_3_ARCHITECTURE_DECISION.md`。本次未修改业务代码、测试代码、配置、依赖；未接入真实 AI/几何消费者；未修改 PetLayer 物理/位置/边界/动画、Pet2D、FeatureFlag、采集范围或架构文档；未执行 Git commit、push、部署。  
> 依据：`docs/LIVING_PET_ARCHITECTURE_V2.md`（§6、§9、§13、§17、§18 ADR-06/07/08/09/10）、`frontend/src/pet2d/docs/STAGE8_1_DESIGN_REPORT.md`、`STAGE8_2_IMPLEMENTATION_REPORT.md`、`STAGE8_2_GATE_AUDIT_REPORT.md`、`STAGE8_2_R1_FIX_REPORT.md` 及当前实际源码。  
> 结论标记：**PASS** = 已有代码/报告证据充分；**FAIL** = 存在问题；**UNKNOWN** = 现有文档/测试无法确认或尚未验证。

---

## 1. 阶段 8.2 验收归档结果

### 1.1 归档结论

**阶段 8.2（含阶段 8.2-R1）于 2026-12-17 标记为正式验收通过（PASS）。**

| 依据项 | 结果 | 证据 |
|---|---|---|
| R1 独立验收审查 | **PASS**，未发现 FAIL 项 | `STAGE8_2_R1_FIX_REPORT.md` §12.7 |
| R1 核心测试 | **84/84 通过** | `/tmp/pet8_2_r1_core_test.js` / `/tmp/pet8_2_r1_core_result.json` |
| 无头 Chrome 前端 App UI 测试（业务 API mock） | **23/23 通过** | `/tmp/test_pet8_2_r1_ui.py` / `/tmp/pet8_2_r1_ui_result.json` |
| 阶段 7.1 回归 | 核心 50/50、UI 14/14 通过 | 阶段 7.1 既有测试 |
| 阶段 7.2 回归 | 核心 83/83、UI 29/29 通过 | 阶段 7.2 既有测试 |
| 阶段 7.3 回归 | 核心 91/91、UI 20/20 通过 | 阶段 7.3 既有测试 |
| 阶段 8.2 回归 | 核心 58/58、UI 18/18 通过 | 阶段 8.2 既有测试 |
| TypeScript 检查 | 通过（exit 0） | `npx vue-tsc --noEmit` |
| 生产构建 | 通过（exit 0） | `pnpm build`（含 UI Token、`vue-tsc --noEmit`、`vite build`） |

验收状态已同步标记于：
- `frontend/src/pet2d/docs/STAGE8_2_IMPLEMENTATION_REPORT.md` 顶部状态与归档说明
- `frontend/src/pet2d/docs/STAGE8_2_GATE_AUDIT_REPORT.md` 顶部归档说明（保留修复前历史审查内容）
- `frontend/src/pet2d/docs/STAGE8_2_R1_FIX_REPORT.md` 顶部状态与 §13“阶段 8.2 正式验收归档”

### 1.2 保留的 UNKNOWN / 风险（不得删除或隐藏）

| # | 保留项 | 影响 | 状态 |
|---|---|---|---|
| 1 | 真实后端端到端与人工桌面浏览器验收未执行 | UI 测试业务 API 为 mock，不能证明真实 Go/SQLite 后端或人工桌面浏览器全链路 | **UNKNOWN** |
| 2 | EventBus/visibility 旧回调缺少重开后直接调用测试 | 这两类旧回调隔离由源码 `gateEpoch` 包装与事件发射测试间接验证，未像 RO/IO/timer 一样保存旧闭包在重开后直接调用 | **PASS（源码）/ 测试覆盖边界** |
| 3 | R1 测试脚本暂存在 `/tmp`，CI 尚不可复现 | 回归依赖本机 Vite/Chrome 环境，仓库/CI 不能直接执行 | **工程风险** |
| 4 | Observer 可选 enabled getter 的默认值及 observe 异常分支风险 | `getPetEnabled` 缺省 true（生产唯一构造点已传）；`setupDomObservation()` 的 `observe()` 异常分支未显式 disconnect 局部观察器（既有防御分支） | **低风险** |

> 阶段 8.2 验收通过不代表上述 UNKNOWN/风险已关闭，后续阶段 8.3/9 仍必须保留并处理或显式接受。

---

## 2. 现有架构与能力边界【代码事实】

### 2.1 UIWorldObserver 当前已提供的快照能力

| 能力 | 当前实现 | 源码位置 |
|---|---|---|
| 只读快照端口 | `UIWorldGeometryReadPort { getSnapshot(): UIWorldSnapshot \| null }`；`UIWorldObserver implements PetRuntimeCapability, UIWorldGeometryReadPort` | `frontend/src/living-pet/world/UIWorldSnapshot.ts:25-28`、`UIWorldObserver.ts:85,202-207` |
| 快照字段 | `schemaVersion(1)`、`revision`、`pageEpoch`、`capturedAt`、`viewport {width,height}`、`contentArea: UIWorldRect \| null`、`contentScrollMoved: boolean`、`regions: UIWorldRegion[]` | `UIWorldSnapshot.ts:14-23` |
| 区域字段 | `regionId`、`kind`（`surface/card/panel/container`）、`rect {x,y,width,height}`、`clipState`（`visible/partial`） | `UIWorldRegion.ts:5-26`、`UIWorldSnapshot.ts:14-23` |
| 数据约束 | 深冻结纯数据、最新一份（无历史/队列）；8px 向下量化、裁剪到布局根可见矩形/视口；最多 32 个区域；无 DOM/Element/DOMRect/文本/业务属性/URL/params/滚动量 | `UIWorldSnapshot.ts:30-63`、`UIWorldRegion.ts:28-35`、`UIWorldPolicy.ts:222-254`、`UIWorldObserver.ts:947-959` |
| 诊断只读接口 | `getRevision(): number`、`getDiagnostics(): UIWorldObserverDiagnostics`（仅布尔/计数，无几何/DOM） | `UIWorldObserver.ts:210-237,52-72` |
| 路由策略 | `/` → `whitelist`；`/file`、`/todo` → `layout-only`；`/login`、`/s/*`、`/m*`、`/__unmatched__`、`/inbox`、`/admin`、`/jobs`、`/runs`、`/runs/:id` 及未知路由 → `disabled` | `UIWorldPolicy.ts:170-186`、`awareness/routeEligibility.ts:9-16` |
| 显式白名单标记 | 仅 2 处页面标记：`DefaultLayout.vue:279` `.main` (`layout-main-content`/`container`，仅布局根)、`HomeView.vue:308` `.orb` (`home-hero-orb`/`surface`)；其余标记渐进添加未实施 | `DefaultLayout.vue:279`、`HomeView.vue:308`、`UIWorldPolicy.ts:16-21` |
| 采集机制 | EventBus 仅订阅 `route:changed/page:activated/page:deactivated`；RO/IO + 限域 passive scroll/resize/visibilitychange；100ms 单次 trailing 合并；无全局 MutationObserver/持续 rAF/轮询 | `UIWorldObserver.ts:79-83,349-393,523-712,782-846` |
| 门控 | `uiWorldGeometry===true` && Runtime `running` && Adapter `enabled`（R1）&& 路由允许 && 页面激活 && 文档可见；关闭/暂停/隐藏/flag 关闭/Runtime dispose 全清理 | `UIWorldObserver.ts:148-197,241-269,397-519,585-639,690-705,849-960`；`PetRuntimeHost.ts:87-93,113-119,148-201` |
| 持久化/网络/AI | 无存储/无网络/无 console/无遥测；不接入 AI/PetContext/Behavior/PetLayer/Pet2D；无几何 EventBus 事件 | `UIWorldObserver.ts`、`STAGE8_2_IMPLEMENTATION_REPORT.md` §9/§14 |

### 2.2 当前消费者与未接入能力

| 项 | 现状 | 源码证据 |
|---|---|---|
| 真实几何快照消费者 | **无**。无任何生产模块读取 `world.getSnapshot()`；仅 `App.vue` 的 DEV 探针 `getWorld/getWorldSnapshot`（生产构建剥离）与测试使用 | `App.vue:58-59`（DEV 块）；`STAGE8_2_IMPLEMENTATION_REPORT.md` §2/§14；全仓搜索 `getWorldSnapshot`/`UIWorldGeometryReadPort` 仅命中实现与文档/DEV |
| Host 暴露 | `PetRuntimeHost.world` 通过 Host 实例暴露，但当前没有消费者调用 | `PetRuntimeHost.ts:28,113-119` |
| 环境摘要/World Engine | 未实现：无 `SurfaceGraph`/`PathPlanner`/`CollisionDetector`/`WorldEnvironment` 等；V2.1 §13 将 SurfaceGraph/PathPlanner/移动接入划入**阶段 9** | `docs/LIVING_PET_ARCHITECTURE_V2.md:1280-1289`、`docs/LIVING_PET_ARCHITECTURE_V2.md:988-992` |
| Behavior/Awareness/AI | Behavior 仅基于 EventBus/Awareness/Flags/Route；`PetContext` 无几何字段；`UIWorldObserver` 不调用 AI/Behavior/IntentExecutor；无 `/api/pet/think` 几何输入 | `STAGE8_2_IMPLEMENTATION_REPORT.md` §9；`PetContext` 维度测试 `ai_context_has_no_geometry_fields`；`UIWorldObserver.ts` import 仅 world/runtime/events |
| PetLayer 物理/位置权威 | `PetLayer.vue` 仍是位置/物理/边界/拖拽/交互/动画唯一控制者；`PetLayerAdapterSnapshot` 只有 `mounted/hostVisible/enabled/pageVisible`，不暴露坐标/物理 | `PetLayer.vue:351-366`；`adapter/types.ts:9-15`；`docs/LIVING_PET_ARCHITECTURE_V2.md:1595-1605` ADR-08 |
| Pet2D 渲染边界 | `Pet2D.vue` 与 calico-cat 素材保留，不接 Runtime；无新引擎/3D | `docs/LIVING_PET_ARCHITECTURE_V2.md:397-423`、`ADR-10` |

### 2.3 现有架构文档对“阶段 8.3”的检查结论

- `docs/LIVING_PET_ARCHITECTURE_V2.md` §13 路线只定义**阶段 8“只读 UI 世界几何”**（`1269-1278`）与**阶段 9“接入几何的桌宠物理行为”**（`1280-1289`），没有定义“阶段 8.3”的名称、目标、接口或验收标准。
- 文档中出现的“8.3 Provider 扩展设计”（`docs/LIVING_PET_ARCHITECTURE_V2.md:749`）是 AI Brain 章节的内部小节编号，不是阶段 8.3。
- 阶段 8.1/8.2/8.2-R1 报告均声明“未进入阶段 8.3/阶段 9”，未给出阶段 8.3 范围。
- **结论：现有文档未明确阶段 8.3 范围 ⇒ 不得自行猜测或直接实施。** 2026-12-17 已由 `STAGE8_3_ARCHITECTURE_DECISION.md` 正式采纳方案 C：阶段 8.3 状态 = `DEFERRED / NOT IMPLEMENTED`，不新增几何消费者桥接层、不扩展采集范围、保留现有 `UIWorldObserver` 与 `world.getSnapshot()`；下面第 3 节及后续候选目标/边界/数据流仅作为决策前历史记录，不得视为待实施桥接层或路线图待办。

---

## 3. 阶段 8.3 设计准备历史候选（已被正式决策取代：方案 C / DEFERRED / NOT IMPLEMENTED）

> 正式决策（2026-12-17）：方案 C 已正式采纳；阶段 8.3 暂不实施，不新增几何消费者桥接层；不进入阶段 9（阶段 9 是未来可能消费几何快照的阶段，但不代表已授权实施）；重新开启条件见 `STAGE8_3_ARCHITECTURE_DECISION.md` §3.1/§10。以下 3.1-3.2 为决策前历史建议，禁止据此实施。

### 3.1 历史候选目标（未批准、已被方案 C 取代）

**历史候选方案（仅保留为决策前记录，不实施）**：曾考虑阶段 8.3 定位为“只读几何消费者边界与桌宠环境感知桥”；经 `STAGE8_3_ARCHITECTURE_DECISION.md` 论证未证明当前存在明确用户价值与真实消费者，**正式决策为方案 C（暂不实施），不新增任何桥接层**：

- 不实施原候选：新增只读消费者边界/摘要/订阅/缓存等（无真实消费者、无当前用户价值，属过度设计）；
- 不实施原备选 B：用户可见 `uiWorldGeometry` 开关/隐私说明 UX、受控白名单标记扩展/区域管理（待真实需求与人工批准）；
- 不实施原备选 C：提前把 V2.1 原属阶段 9 的 `SurfaceGraph/PathPlanner/CollisionDetector` 只读算法放入 8.3（需先重定路线并人工批准）。

### 3.2 历史边界约束（仍适用于未来任何重新开启的评审）

| 边界 | 约束 |
|---|---|
| PetLayer 权威 | PetLayer 保留唯一位置/物理/边界/拖拽/交互/动画状态控制权；8.3 不修改 PetLayer 物理/位置/边界/拖拽/动画语义；World 不直接写 `pos`；未来阶段 9 也必须经 Adapter 受控命令并由 PetLayer 最终校验（ADR-08） |
| Pet2D / 渲染 | 不改 `Pet2D.vue`、素材、动画；不新增 3D/新渲染引擎；不实现 Overlay/copy 标记/renderer（阶段 13） |
| 采集范围 | 不扩大 `UIWorldObserver` 采集范围/路由白名单/标记/字段；继续只用已批准的 `data-living-pet-world-*` 两处安全标记（或经单独隐私评审的新标记） |
| 隐私 | 不读文本/aria/title/输入值/密码/聊天/文件/收件箱/管理/业务内容；永久排除优先于 opt-in；不输出排除区 bbox；不持久化/不网络/不日志/不 AI；不处理 Modal/Drawer/Popover/iframe 内部 |
| 开关 | 不改变 `uiWorldGeometry` 默认 false 与 `wb-pet-feature-flags` v1 结构；任何新消费者/行为开关必须独立默认关闭（ADR-09）；关闭桌宠必须立即停止采集与通知并按 R1 门控生效；真实用户启用前补齐用户可见说明/consent（待决策） |
| AI/行为 | 不接入真实 AI；不把几何快照/环境摘要隐式塞入 `PetContext`/`/api/pet/think`；若未来 AI 需要几何，必须独立架构/隐私/接口评审（阶段 8.1 §10.2 约束） |
| 后端 | 不改 Go、SQLite、`/api/pet/*`、`/api/ai/*`；8.3 如需任何后端字段必须单独审批（不建议本阶段涉及） |
| 测试 | 不删除/弱化既有 65+7.1/7.2/7.3/8.2/8.2-R1 回归；新增能力默认关闭时零开销、零消费者回调/资源 |

---

## 4. 数据流和模块边界历史建议（原候选未批准，已被正式方案 C 取代）

### 4.1 历史候选数据流（原方案 A，未批准且已被正式方案 C 取代；仅历史记录）

```text
PetLayer.vue settings.enabled 变化（R1 已有）
  → PetLayerAdapter.notifyEnabledChange(boolean)
  → PetRuntimeHost.applyAdapter 订阅 → syncWorldForPetState()
  → UIWorldObserver.sync()
      ├─ 门控：uiWorldGeometry && Runtime running && Adapter.enabled
      │        && 路由允许 && 页面激活 && !document.hidden
      ├─ 采集：仅显式白名单安全区域 + .main 布局壳（现有，不扩大）
      └─ 输出：冻结 UIWorldSnapshot（仅内存最新一份）
  → 只读端口：PetRuntimeHost.world（UIWorldGeometryReadPort，现有）
  → 【8.3 建议新增】窄只读消费者/环境桥（待决策 D1-D4）
       UIWorldEnvironmentReadPort / derive 纯函数
       只输出纯数据摘要或只读冻结快照引用
       不接触 DOM、不暴露 Element/DOMRect、不写 PetLayer/Pet2D/AI
  → 【阶段 9 才允许】World Engine/SurfaceGraph/PathPlanner 只读建议
       → Adapter.submitCommand 受控建议 → PetLayer 校验/执行（仍唯一权威）
```

### 4.2 模块边界建议（尚未创建，禁止提前落空文件）

| 模块/边界 | 建议职责 | 禁止事项 |
|---|---|---|
| `frontend/src/living-pet/world/`（现有） | 唯一 DOM 几何读取与安全策略；保持 `UIWorldSnapshot`/`UIWorldRegion`/`UIWorldPolicy`/`UIWorldObserver` 边界；如需派生摘要仅做纯函数转换 | 不读文本/业务属性；不新增轮询/全局 MO/全局 scroll capture；不接入 AI/Behavior/PetLayer 物理 |
| 新的只读消费边界（方案 A 候选，名称待定如 `UIWorldEnvironment.ts`/`UIWorldConsumer`） | 接收 `UIWorldSnapshot`（或只读端口）生成纯数据摘要；订阅/退订生命周期；默认关闭时零工作 | 不得直接访问 `document`/DOM；不得持有 DOM 引用；不得修改快照；不得绕过 Observer 门控自行采集；不得作为第二套状态源 |
| `PetRuntimeHost.ts` | 持有 World 能力与只读端口；负责能力生命周期、注册/注销消费者边界；不直接测 DOM | 不在 Host 中新增 DOM 读取或几何算法 |
| `PetLayer.vue` / `Adapter` | 保持唯一物理/位置权威；继续只暴露 `mounted/hostVisible/enabled/pageVisible` 布尔快照；R1 窄 enabled 通知保持有效 | 不暴露内部 ref/坐标/物理；不让 World 直接写 `pos`；不绕过用户交互优先权 |
| `PetBehaviorCoordinator`/`PetContext`/AI | 8.3 不接几何；Behavior 现有事件/规则语义不变；AI 隔离不变 | 不让几何隐式进入 AI/Behavior 上下文；不新增 `/api/pet/think` 字段 |
| `FeatureFlags.ts` / `platform/events/types.ts` | 保持 `uiWorldGeometry` 默认 false、v1 存储、独立开关；若新增消费者开关须单独评审并保持默认 false | 不改变现有 defaults/持久化结构；不因开启桌宠/阶段升级自动开启 flag；不向 EventBus 发几何大载荷 |
| 业务页面标记 | 8.2 仅 `DefaultLayout .main` 与 `HomeView .orb`；8.3 不自行扩大标记 | 未逐个组件隐私/无障碍/视觉回归评审前不加标记 |

---

## 5. 隐私与生命周期约束

### 5.1 隐私约束（沿用已固化决策，不得放宽）

- 永久排除优先：输入/编辑/交互控件、密码、聊天正文/输入、文件内容/预览/iframe、收件箱/审计、管理/账号、Pipeline 内部、敏感业务区域、弹层/抽屉/Popover/Toast/Pet 浮层等；`data-living-pet-*` 标记不能覆盖永久排除；标记元素若含排除后代整块 taint 排除。
- 快照/摘要仅纯数据：无 Element/Node/DOMRect/DOM 路径/文本/aria/title/输入值/业务属性/URL/query/params/滚动历史/截图；不持久化、不写日志/console/遥测、不请求网络、不进 AI。
- 采集范围保持现有策略：仅 `/` whitelist（当前仅 `home-hero-orb`），`/file`/`/todo` layout-only；`/login`、`/s/*`、`/m*`、`/inbox`、`/admin`、`/jobs`、`/runs`、`/runs/:id`、未知路由 disabled；不扫 iframe/富文本/弹层内部。
- 用户可控：`uiWorldGeometry` 独立默认 false；若未来向真实用户开放读取/消费者能力，需按 ADR-09 提供明确数据范围的开关/说明/可撤销 UI；任何新标记/字段/路由/消费者涉及隐私边界变化必须单独隐私评审与敏感 fixture 测试。

### 5.2 生命周期约束（沿用 R1 门控，不得退化）

- 关闭桌宠：`PetLayer.vue:1324-1328` 同步通知 Adapter（仅布尔）→ Host `syncWorldForPetState()` → `UIWorldObserver.sync()` 门控失败 → `teardownAll()` 立即取消 timer、断开 RO/IO、移除 scroll/resize/visibility/EventBus 订阅、清空快照/DOM 引用、重置 `eventRoutePath`，`getSnapshot()` 返回 null。
- 隐藏页面/路由 disabled/页面停用/Runtime pause/FeatureFlag 关闭/Runtime dispose：均不得保留采集或通知消费者；消费者在 `getSnapshot()===null`/inactive 时必须停止读取且不得缓存旧快照/旧 DOM。
- 旧回调隔离：`gateEpoch`（EventBus/visibility）与 `observationGeneration`（RO/IO/scroll/resize/timer）保证关闭/重开/快速切换后旧回调不写快照、不重启采集；任何 8.3 新订阅/回调必须同样带生命周期门控与注销。
- 无轮询/无持续扫描：继续事件驱动 100ms 合并；若消费者需要变化感知，优先读取现有快照或在 Observer 发布点做窄通知，不允许 `setInterval`/持续 rAF/全树 MutationObserver。
- 销毁清理：Host 销毁、App unmount、Adapter dispose 时清理全部消费者订阅/Host 状态订阅/World 资源；无 DOM/回调/定时器残留。
- 性能边界：不新增全量扫描或改变 32 区域/100ms 合并约束；如引入消费者摘要计算，需测量不增加 layout thrash/主线程阻塞（参考 V2.1 §9.5 预算目标，实施前标定）。

---

## 6. 历史候选测试与验收门槛（阶段 8.3 当前 `DEFERRED / NOT IMPLEMENTED`；仅供未来满足触发条件并获人工批准后参考）

### 6.1 历史实施前门槛（设计审批即门槛）

1. 人工确认第 7 节设计决策（尤其 D1 范围、D2 消费者、D3 数据暴露、D4 通知机制、D5 开关/consent）。
2. 若涉及新增消费者/字段/标记/路由/UI 说明：完成独立隐私审查与架构文档修订评审（同步 8.1 严格最小模型与 V2.1 §9 草案差异）。
3. 明确是否把 `/tmp` 测试脚本纳入仓库/CI（D10）；未完成前不得宣称 CI 自动覆盖。
4. 明确阶段 9 边界不越界：8.3 不实现物理/路径执行，不改 PetLayer 物理/Pet2D/AI（除非重新调整 V2.1 §13 并单独批准）。

### 6.2 历史实施后最低自动化门槛（当前未实施；仅供未来获批后参考）

| 类别 | 必须覆盖 |
|---|---|
| 默认关闭/零开销 | `uiWorldGeometry=false` 或消费者开关=false：0 消费者回调、0 订阅、0 Observer/监听/timer/快照；不自动开任何 flag |
| 双开关/门控 | `settings.enabled` × `uiWorldGeometry` 四组合；关闭桌宠立即停止采集与消费者读取；重新开启不自动开启 flag；路由 disabled/页面隐藏/Runtime pause/Flag off/on 全部不采集 |
| 资源与泄漏 | 新增消费者订阅/退订/重复订阅/销毁/重装；Host/App unmount 后 0 订阅/回调/监听/观察器/timer/快照；`teardownAll`/dispose 幂等 |
| 旧回调隔离 | 关闭/即时重开/快速多次开关/路由+pause+flag+enabled 同时变化；旧 RO/IO/timer/新订阅回调无法写快照/恢复采集（并尽量补 EventBus/visibility 旧闭包直接调用测试） |
| 快照/摘要正确性 | 快照仍冻结不可变、字段白名单、无 DOM/文本/敏感数据；派生摘要纯数据、字段最小、null/empty 边界、不可变 |
| 隐私隔离 | 永久排除/taint 零读取/零测量/零输出；无 DOM 修改；无 localStorage/网络/console/telemetry/AI 请求/几何进入 PetContext；敏感哨兵断言 |
| 既有回归 | 65 项桌宠、阶段 7.1/7.2/7.3、8.2、8.2-R1 核心 84/UI 23 全部通过；不得删除/弱化断言 |
| TS/构建 | `npx vue-tsc --noEmit`、UI Token 门禁、`pnpm build` 通过；生产构建无 DEV 探针/测试代码/新 3D 素材 |
| 浏览器 UI 边界 | 无头 Chrome 加载真实前端 App 验证真实 DOM 交互/路由/localStorage；业务 API mock 需明确标注，不等同于真实后端端到端/人工浏览器验收 |
| 性能 | 如涉及消费者/摘要计算，记录 benchmark：不增加 layout thrash/长任务；保留 100ms 合并、32 区域上限；实施前确定具体预算阈值（待决策） |

### 6.3 验收形式

- 设计阶段：设计报告经人工批准，决策项 D1-D10 有明确结论后才允许进入 8.3 实施。
- 实施阶段：独立测试报告 + 全量回归 + TS/build + 独立审查（无 FAIL）；真实后端/人工浏览器如未执行必须显式保留 UNKNOWN。

---

## 7. 决策前待决事项（历史记录；D1 已确定为方案 C，其余随 8.3 暂缓）

> 2026-12-17 正式决策：D1 已确定为方案 C（阶段 8.3 `DEFERRED / NOT IMPLEMENTED`，不新增桥接层/不实施）；其余决策项随阶段 8.3 暂缓，若未来满足正式决策报告的四个触发条件并获人工批准后再评审。以下表格仅保留设计准备历史，不得作为当前待实施事项。

| 编号 | 待决策事项（历史） | 备选/建议（历史） | 未决影响（历史） |
|---|---|---|---|
| D1 | 阶段 8.3 的正式目标（已决） | 历史曾考虑原方案 A；**正式决策：方案 C（阶段 8.3 `DEFERRED / NOT IMPLEMENTED`，不新增几何消费者桥接层/不实施）**，见 `STAGE8_3_ARCHITECTURE_DECISION.md` | 已确定：不实施 8.3；后续重开须满足正式决策的四个触发条件并获人工批准 |
| D2 | 谁可以成为几何/环境消费者 | 建议仅未来 World Engine/只读环境适配器；本次不接 Behavior/AI/PetLayer；Behavior/AI 消费需独立评审 | 决定权限/数据边界与是否触及 AI/Behavior 语义 |
| D3 | 对外暴露数据级别 | 选项：仅冻结 `UIWorldSnapshot` / 仅粗粒度环境摘要 / 两者兼有；若摘要，字段建议最小集合（revision/pageEpoch/hasContentArea/contentScrollMoved/regionCount），是否允许 `regions` 精确 rect/regionId 待定 | 决定隐私审查范围、快照 schema 是否扩展、性能与滥用风险 |
| D4 | 消费者如何感知快照变化 | 选项：纯拉取（消费者按已有事件/生命周期读取）/ 新增窄只读订阅回调（非 EventBus、无 DOM、无轮询）/ 新增 EventBus 轻量元数据；建议纯拉取或窄回调，不新增 EventBus 几何载荷 | 决定是否修改 EventBus 事件类型（当前 15 类）、生命周期与测试门槛 |
| D5 | 新开关与 consent/UI | 选项：仅继续用 `uiWorldGeometry`（默认 false）/ 新增独立消费者 flag（默认 false，沿用 v1 flags 存储并更新 `PET_FEATURE_KEYS`）/ 增加用户可见数据范围说明与撤销入口；ADR-09 要求新能力独立默认关闭+明确说明 | 决定 `FeatureFlags`/事件 key/设置 UI/持久化兼容与隐私评审 |
| D6 | 是否扩展采集标记/路由/字段 | 建议 8.3 保持现有 2 个安全标记与路由策略不扩张；如要扩展需逐组件评审、隐私审查、敏感哨兵与回归；`occludedBy`/滚动量/文本/aria/父子树是否永不做需确认 | 决定 UIWorldObserver 采集范围与白名单边界（本任务禁止扩大） |
| D7 | 阶段 8.3 与阶段 9 边界 | 建议 SurfaceGraph/PathPlanner/CollisionDetector/`PetHostCommand world.moveTo` 仍归阶段 9；8.3 只做只读边界/摘要；若要求 8.3 做算法需先修订 V2.1 §13 路线 | 决定是否允许物理建议/路径算法、是否需 PetLayer/Adapter 改动 |
| D8 | 是否向 AI/Behavior 提供任何几何/摘要 | 建议 8.3 明确禁止：不加 `PetContext`/`/api/pet/think` 字段、不接 `PetAIController`/IntentExecutor；未来需独立架构/隐私/Go schema/Prompt/测试评审 | 决定 AI 隔离与合规风险 |
| D9 | 架构文档收敛与更新范围 | 阶段 8.2/8.1 已指出实际实现与 V2.1 §9 原草案存在差异（严格白名单/最小快照/无全局 MO/无全局 scroll capture）；建议在 8.3 设计批准时同步更新架构文档与阶段路线（明确 8.3 条目） | 避免后续按旧草案扩大采集/实现冲突 |
| D10 | 测试基建/CI 与性能预算 | 是否将 `/tmp` 核心/UI 测试迁入仓库并接入 CI、是否允许引入测试依赖、浏览器测试运行方式；以及 8.3 性能预算具体数值 | 决定 CI 可复现性、依赖变更审批与性能验收标准 |
| D11 | 遥测/诊断范围 | 是否继续仅保留 DEV 诊断（无存储/console/网络）/是否允许无敏感计数指标；建议保持零持久化零遥测，诊断仅 DEV 内存 | 决定隐私边界与运行时观测能力 |

---

## 8. 当前结论

- **阶段 8.2（含 8.2-R1）：正式验收通过（PASS）**；上述 4 项 UNKNOWN/风险保留不隐藏。
- **阶段 8.3：正式状态 = `DEFERRED / NOT IMPLEMENTED`（正式采纳方案 C）**。不新增几何消费者桥接层，不实施任何 8.3 代码/模块/事件/FeatureFlag；现有 `UIWorldObserver` 与 `world.getSnapshot()`（`UIWorldGeometryReadPort`）保留，不删除、不扩大能力；阶段 9 是未来可能消费几何快照的阶段，但不代表已授权实施；重新开启需同时满足 `STAGE8_3_ARCHITECTURE_DECISION.md` §3.1 四个触发条件并获人工批准。本报告候选目标（含原方案 A）仅为历史记录，不得据此实施。
- 本次未修改业务代码、测试代码、配置、依赖、FeatureFlag、PetLayer/Pet2D、AI/行为语义或 `LIVING_PET_ARCHITECTURE_V2.md` 既有架构决策；未提交、未推送、未部署；未进入阶段 8.3 实施或阶段 9，等待审核。
