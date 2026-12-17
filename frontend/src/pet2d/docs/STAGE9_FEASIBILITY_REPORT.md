# 阶段 9 前置可行性研究报告：环境感知与自主移动

> 日期：2026-12-17  
> 仓库根目录：`/data/workspace/tmp/workbench`  
> 性质：**前置可行性研究（只读调查与设计建议）**。本次未实施阶段 9，未修改任何业务代码、测试代码、配置、依赖、现有架构文档或 FeatureFlag；未提交、推送、部署。  
> 依据：`docs/LIVING_PET_ARCHITECTURE_V2.md`（§6、§9、§13 阶段 8/9、§18 ADR-06/07/08/09/10）、`STAGE8_1_DESIGN_REPORT.md`、`STAGE8_2_IMPLEMENTATION_REPORT.md`、`STAGE8_2_R1_FIX_REPORT.md`、`STAGE8_3_ARCHITECTURE_DECISION.md` 及当前实际源码。  
> 决策前提：阶段 8.2（含 R1）正式验收通过；阶段 8.3 正式决策为方案 C（`DEFERRED / NOT IMPLEMENTED`，不新增几何消费者桥接层）；阶段 9 **未授权、未实施**，本报告不代表进入阶段 9 实施。

---

## 1. 研究结论摘要

**核心回答：技术上可行，但当前是“条件性可行（Conditional Feasible），尚不具备直接进入阶段 9 实施的前置条件”。**

- **可行的部分**：现有 `PetLayer` 已具备完整的自主漫游、位置/物理/边界、拖动/抛掷、位置记忆、`.ai-panel/#fab-dock` 避障、用户交互优先权与 `prefers-reduced-motion` 降级；`UIWorldObserver` 已能在 R1 门控下提供最小只读几何快照（`UIWorldGeometryReadPort`）；按 V2.1 ADR-08 通过 Adapter 提交受控世界移动建议、由 PetLayer 最终校验/执行，架构上可以做到不破坏 PetLayer 权威。
- **不可直接实施的部分**：当前快照只有 `.main` `contentArea` 与装饰 `.orb` 一个显式区域（无真实业务表面、无表面连接、无滚动偏移/遮挡/缩放字段），`PetLayerAdapter` 没有世界命令接口，`PetBehaviorCoordinator` 只产出 `look` 建议且 `PetIntent` 明确拒绝坐标；`SurfaceGraph/PathPlanner/CollisionDetector` 全部未实现。
- **最小可行业务切片（若未来获批）**：先做“地面/内容区内的安全目标移动建议”（使用现有 `contentArea` + 现有地面边界/`.ai-panel/#fab-dock` 避让，World Engine 只给目标/路径建议，PetLayer 执行与最终否决）；它能在不扩标记/不扩快照字段下验证 Adapter→PetLayer 权威链路。
- **完整“表面/攀爬/业务区域自主移动”仍缺前置条件**：真实业务区域的显式安全标记、隐私评审、快照/观察更新能力（滚动/缩放/遮挡/动态 DOM 的明确边界）、SurfaceGraph/PathPlanner 的算法与预算、世界模式开关/用户授权、测试基建。
- **建议**：不进入阶段 9 实施；先完成阶段 9 设计评审与人工决策（尤其业务表面标记/快照边界/用户授权/验收门槛）。8.3 仍未实施，不补建独立几何消费者桥接层；阶段 9 若获批，作为明确消费者直接通过 `PetRuntimeHost.world.getSnapshot()` 接入。

---

## 2. 现有自主行为能力盘点【代码事实】

### 2.1 模块职责与关键源码位置

| 模块 | 现有职责/能力 | 是否负责自主移动/物理 | 关键源码位置 |
|---|---|---|---|
| `frontend/src/components/pet/PetLayer.vue` | 唯一位置/物理/行为状态协调者；`pos`、rAF `loop()`、`bounds()`、`safeTarget()`、`startWalk/arrived`、`refreshObstacles/nudgeOutOfObstacles`、位置记忆、拖拽/抛掷/重力、交互、睡眠、AI/行为建议消费 | **是，唯一位置/物理/动画动作状态控制者** | `PetLayer.vue:1-8,207-236,376-549,645-730,1129-1271,1274-1313,1525-1539` |
| `frontend/src/pet2d/components/Pet2D.vue` | Canvas 2D 渲染、SpriteLoader、AnimationPlayer/交叉淡入、朝向/视线/按压表现；正式模式 `controlled=true`，不建内部行为机、不绑指针、不控制位置 | 否（受控渲染宿主） | `Pet2D.vue:31-83,409-437,594-650,841-852`；`PetLayer.vue:1525-1539` 传 `controlled` |
| `frontend/src/pet2d/behavior/PetBehaviorController.ts` | 独立模式行为状态机（hover/near/click/drag/sleep/autonomous）；**正式 `PetLayer` 不启用** | 否（仅测试台/独立 `Pet2D`） | `Pet2D.vue:409-437`（受控分支跳过 controller）；`PetBehaviorController.ts:1-8` |
| `frontend/src/pet2d/ai/PetAIController.ts` + `PetIntentExecutor.ts` + `PetIntent.ts` | 行为 AI 意图生成/校验/执行；白名单动作 `idle/look/walk/run/sit/groom/stretch/paw/jump`；`PetIntent` 明确禁止坐标/目标点/DOM；`executePetIntent` 对 `walk/run` 只调用本地 `safeTarget()` | 否（只能触发行为动作，不能指定世界坐标） | `PetIntent.ts:1-4,5-17,31-38,89-173`；`PetIntentExecutor.ts:1-40`；`PetLayer.vue:284-332`（`executePetIntent` 第 304-314 行用 `safeTarget()`） |
| `frontend/src/living-pet/behavior/PetBehaviorCoordinator.ts` + `PetBehaviorPolicy.ts` + `PetBehaviorProposal.ts` | 事件驱动受限行为建议；V1 仅 `look` 动作，来源仅 `user:returned` / `business:ui-signal(ai-panel-opened)`；只提供短生命周期建议，无坐标/路径/DOM | 否（不能支持坐标级自主移动） | `PetBehaviorProposal.ts:1-6,16-27`；`PetBehaviorPolicy.ts:228-250`；`PetBehaviorCoordinator.ts:240-292,343-375,765-771`；`PetLayer.vue:679-692` 消费建议 |
| `frontend/src/living-pet/awareness/ActivityObserver.ts` | 用户 `inactive/active/idle` 监听，发布 `user:activity/idle/returned`；不读输入值/坐标/DOM 文本 | 否（仅行为触发信号） | `ActivityObserver.ts:12-24,156-237,403-489` |
| `frontend/src/living-pet/awareness/BusinessBridge.ts` | 桥接业务动作成功/失败与 `ai-panel-opened`/`ai-jobs-changed` 等 UI 信号；无坐标/DOM 几何 | 否 | `BusinessBridge.ts:49,66-72,88-110,197-198,233-246` |
| `frontend/src/living-pet/awareness/RouteObserver.ts` + `routeEligibility.ts` | 路由/页面生命周期事件与脱敏路由模板；V1 仅 PC 登录页合格（排除 `/login`、`/s/*`、`/m*`、未匹配）；不提供几何 | 否 | `RouteObserver.ts:132-160`；`routeEligibility.ts:9-26`；`RouteObserver.ts:1-130` |
| `frontend/src/living-pet/runtime/PetRuntime.ts` + `PetRuntimeHost.ts` | 单例 Host、Runtime 状态机、能力 `sync/pause/dispose`、RouteObserver 生命周期、Adapter 注册/启用状态订阅；不控制 DOM/坐标/物理/AI | 否（生命周期与能力协调者） | `PetRuntime.ts:1-3,48-95`；`PetRuntimeHost.ts:20-29,70-125,136-218` |
| `frontend/src/living-pet/world/UIWorldObserver.ts` + `UIWorldSnapshot.ts` + `UIWorldRegion.ts` + `UIWorldPolicy.ts` | 只读几何观察器：显式白名单安全区域 + `.main` 布局壳；冻结最小快照；事件驱动/100ms 合并/R1 门控/清理；`UIWorldGeometryReadPort.getSnapshot()`；无 SurfaceGraph/PathPlanner/碰撞/移动能力 | 否（只读几何输出，无消费者/无命令） | `UIWorldSnapshot.ts:14-28`；`UIWorldObserver.ts:33-49,85-269,349-519,523-712,782-960`；`UIWorldPolicy.ts:16-219` |
| `frontend/src/living-pet/adapter/types.ts` + `PetLayerAdapter.ts` + `registry.ts` | 窄生命周期接口：快照仅 `mounted/hostVisible/enabled/pageVisible`；R1 增 `subscribeEnabled/notifyEnabledChange`；无坐标/位置/世界命令接口 | 否 | `adapter/types.ts:9-15,32-47`；`PetLayerAdapter.ts:14-108`；`registry.ts:7-65` |

### 2.2 具体回答

1. **目前桌宠能否主动移动？**  
   **能（有限地面自主漫游）**。`PetLayer` 在 `settings.enabled && settings.roam && !reduceMotion && hostVisible && !document.hidden` 时由 rAF `loop()` 驱动：`scheduleNext()` 在 0.8–1.8s 随机间隔按本地规则（62% 走动 / 16% 坐 / 11% 伸懒腰 / 11% 洗脸，见 `PetLocalRules.ts:1-22`）或 AI/行为建议决策；`startWalk(target)` 设置目标与速度（距离 >420px 用 `run` 235px/s，否则 `walk` 100px/s），`loop()` 每帧按目标方向线性移动，`arrived()` 到达后保存位置并调度下一次（`PetLayer.vue:645-730,1160-1216`）。  
   限制：目标仅来自 `safeTarget()` 的随机地面点/本地默认边界，由 `executePetIntent` 的 `walk/run` 也只能调用 `safeTarget()`，**不能指定世界坐标或合法表面**。

2. **是否已有移动、边界、碰撞、避障、位置记忆等能力？**  
   - 移动：`startWalk`/`loop` 目标行走（`PetLayer.vue:713-730,1203-1216`）。  
   - 边界：`bounds()` 基于视口与固定常量 `PET_W=176`、`PET_H=182`、`EDGE_PAD=10`、`TOP_SAFE=84`；`clampPosition()` 与 resize clamp（`:62-66,376-383,432-440,1274-1280`）。  
   - 物理/抛掷：拖动/抛掷速度、重力 `GRAVITY=2400`、落地反弹/回弹（`:66,1168-1202,888-940`）。  
   - 避障：`refreshObstacles()` 每 200ms 查询 `.ai-panel, #fab-dock` 生成带 8px 外扩的障碍矩形；`safeTarget()` 随机 28 次避开、`nudgeOutOfObstacles()` 把宠物推到最近空白点（`:480-549,1166`）；`--z-pet:890` 低于 FAB `--z-fab-dock:898` 与弹窗（`styles/tokens/scales.css:65-67`）。  
   - 位置记忆：`wb-pet-position` 读写/节流保存/恢复/clamp（`PetLayer.vue:59-60,391-472,1267-1269`）。  
   - 用户优先权：拖动/菜单/一次性/busy/睡眠/隐藏/关闭漫游/reducedMotion 均为门卫或状态优先（`canExecutePetIntent:284-293`、`loop:1168-1228`、`suspendForHostHidden:621-631`、`onVisibilityChange:1282-1308`）。

3. **哪些能力由 PetLayer 负责，哪些由 Pet2D 负责？**  
   - **PetLayer**：位置唯一控制者、物理/边界/重力/拖拽/抛掷、目标与 rAF 主循环、障碍查询与避让、位置记忆、行为状态机（`PetState`）、自主调度、交互与睡眠、AI/行为建议消费与最终权限门卫、模板/设置/气泡/音效（`PetLayer.vue:1-7,207-236,284-332,376-549,645-730,1129-1271`）。  
   - **Pet2D**：只做素材加载、Canvas 2D 渲染、Clip 动画/交叉淡入、朝向/视线/按压视觉表现；正式 `controlled` 模式**不创建内部行为机、不绑定指针、不控制位置**（`Pet2D.vue:31-83,409-437,511,555-556,636-650,1525-1539` 调用侧）。`Pet2DSnapshot` 只有渲染/动画/交互视觉字段，无世界坐标/目标/路径（`pet2d/core/types.ts:204-230`）。

4. **当前行为建议机制能否支持自主移动？**  
   **不能支持坐标级自主移动**。`PET_BEHAVIOR_ACTIONS = ['look']`，`PetBehaviorProposal` 无坐标/目标/路径字段；只有 `user:returned` 与 `business:ui-signal(ai-panel-opened)` 能产生 `look` 候选（`PetBehaviorProposal.ts:4-6,17-27`、`PetBehaviorPolicy.ts:228-250`）。`PetLayer.scheduleNext()` 消费建议时转换为 `PetIntent`，而 `PetIntent` 白名单与字段校验禁止坐标/目标点（`PetIntent.ts:1-4,31-38,127-133`），`executePetIntent()` 的 `walk/run` 仍只调用 `safeTarget()`（`PetLayer.vue:296-315`）。  
   因此现有建议链路只能触发低显露 `look`/已有动作，**不能把目标点/表面/路径交给 PetLayer**；想支持世界移动需要新的窄建议/命令契约（例如 V2.1 规划的 `PetHostCommand`/Adapter 世界建议通道），不能在 `PetIntent` 中任意扩坐标（V2.1 §14 风险 #15）。

5. **哪些能力可复用，哪些真正缺失？**

| 类别 | 可复用（现有） | 真正缺失（阶段 9 需新增/评审） |
|---|---|---|
| 运动与执行权威 | `PetLayer.loop()`、`startWalk/arrived`、`bounds/safeTarget/nudgeOutOfObstacles`、位置记忆、拖拽/抛掷/睡眠/用户优先权、`prefers-reduced-motion` 回退 | 接收受控世界移动建议/命令的窄接口、目标/路径校验与执行模式（如 `world.moveTo/climb`）、`worldMode='floor'\|surface` 状态与失败回退 |
| 几何感知 | `UIWorldObserver` 只读快照/`UIWorldGeometryReadPort`/`pageEpoch/revision`、R1 门控、白名单/永久排除/路由策略、RO/IO/scroll/resize/visibility 更新与 100ms 合并 | `SurfaceGraph`（表面节点/连接边）、`CollisionDetector`、`PathPlanner`、路径段/目标选择规则、表面稳定性/可达性/障碍语义、滚动后路径重算 |
| 内容与标记 | `.main` 布局壳和装饰 `home-hero-orb`；现有 `.ai-panel/#fab-dock` 避让与 z-index 隔离 | 真实业务安全表面/卡片的显式 `data-living-pet-world-*` 标记（需逐组件隐私/无障碍/视觉评审）；不可移动区/关键控件避让策略（不能读取敏感内容/排除区 bbox） |
| 感知信号 | `RouteObserver`（路由/页面）、`ActivityObserver`（用户 activity/idle/returned）、`BusinessBridge`（业务/UI 信号）、`PetBehaviorCoordinator`（低显露建议） | 世界模式相关事件/建议通道、跨路由移动策略、滚动/缩放/动态布局的几何新鲜度策略（Observer 当前无 visualViewport/MutationObserver） |
| 运行时生命周期 | `PetRuntimeHost` 能力注册/清理、`PetRuntime.start/resume/pause/destroy`、R1 enabled 通知、`gateEpoch/observationGeneration` 旧回调隔离、测试基线 | 新世界能力的生命周期接入与消费门控、世界模式独立 FeatureFlag/用户授权 UI、性能预算与可复现测试基建 |

---

## 3. 桌宠环境感知需求分析

### 3.1 逐项能力需求与现状

| 需求能力 | 必要性 | 当前状态 | 缺口/结论 |
|---|---|---|---|
| **页面可视区域识别** | **必要（基础）** | `UIWorldObserver` 输出 `viewport {width,height}` 与 `contentArea`（`.main` 布局壳裁剪/8px 量化）以及 `getSnapshot()` 门控；`PetLayer.bounds()` 另算全视口 bounds | **部分支持**。需要明确移动使用全视口还是 `.main` 内容区；当前 PetLayer 不消费 `contentArea`，且 `contentArea` 只覆盖 `.main` 布局壳（不含侧栏细节/安全区域语义） |
| **页面中的可活动表面识别** | **高（表面行走必需）** | 快照 `regions` 仅来自显式白名单标记：当前只有 `home-hero-orb` 装饰 `.orb`（surface）；其余只支持 `/file`、`/todo` layout-only（无 regions）；`UIWorldPolicy.ts:170-186` 与 `Region.ts:5-10` | **不足**。无真实业务卡片/面板安全表面标记，`region.kind` 仅 `surface/card/panel/container`，无稳定性/表面边界/可承载判定；需要标记评审和产品范围决定 |
| **可活动表面之间的连接关系** | **高（多表面移动必需）** | 完全缺失：无 `SurfaceGraph`、无节点/边/连通性/间隙/跳攀阈值；`UIWorldSnapshot` 只有区域矩形/裁剪状态（`UIWorldSnapshot.ts:14-23`） | **缺失**。需要阶段 9 设计 `SurfaceGraph`/连通规则/阈值/算法预算；当前无法从快照推导连接关系 |
| **滚动/缩放/窗口尺寸变化后的环境更新** | **高（新鲜度）** | Window `resize`、限域 passive `scroll`（layoutRoot + 已授权区域祖先链）、`IntersectionObserver`、`ResizeObserver`、`visibilitychange`，100ms 单次 trailing 合并（`UIWorldObserver.ts:523-712,782-845,849-960`）；快照有 `revision/pageEpoch/contentScrollMoved` | **部分支持**。`contentScrollMoved` 只是 layoutRoot 滚动布尔，无滚动偏移/元素相对坐标；**无 `visualViewport` 缩放/pinch 监听、无 `MutationObserver`、无持续 rAF**（源码未出现）；静态页面动态插入/移除标记不会即时刷新（需其他事件触发）；页面缩放常规改变 innerWidth 可能触发 resize，但 pinch/visualViewport 未覆盖；需定义阶段 9 可接受的新鲜度与补测 |
| **AI 面板、FAB、弹窗等区域避让** | **高（安全/不遮挡）** | `.ai-panel/#fab-dock` 由 `PetLayer.refreshObstacles` 现有 200ms 查询 + 避让/推出（`PetLayer.vue:480-549,1166`）；`--z-pet:890` 低于 FAB 898/弹窗（`scales.css:65-67`）；Observer 永久排除输入/按钮/链接/弹层等，不扫描 Modal/Drawer/Popover 内部 | **部分支持**。仅对 `.ai-panel/#fab-dock` 做位置避让，弹窗/抽屉依靠层级遮盖与 pointer-events；若阶段 9 要对 Modal/Drawer/Popover 避让，需要新层级/obstacle 语义与隐私评审（不能输出排除区 bbox，不能扫描内部） |
| **不同页面布局下的移动策略** | **中高（产品策略）** | 路由策略：`/` whitelist（仅 `home-hero-orb`）、`/file` `/todo` layout-only、`/login` `/s/*` `/m*` `/inbox` `/admin` `/jobs` `/runs` `/runs/:id` 及未知路由 disabled（`UIWorldPolicy.ts:170-186`）；PetLayer 自身仅通过 `hostVisible` 排除 login/share/mobile | **缺失**。无按路由的世界移动策略/表面集合；需明确各页面允许何种移动、是否需要新标记/世界模式、disabled 路由如何完全回退地面漫游 |

### 3.2 当前支持 vs 真正缺失

**当前已经支持**

- 地面自主漫游、位置记忆、窗口 resize clamp、拖拽/抛掷/重力、睡眠/交互优先权、`.ai-panel/#fab-dock` 避让、z-index 层级与 `pointer-events` 不阻塞。
- 只读几何基础：`viewport/contentArea`、显式白名单区域的 `rect/clipState`、`revision/pageEpoch`、事件驱动刷新与 R1 启停门控、冻结纯数据快照、永久排除/隐私标记。
- 感知与行为信号：路由/页面生命周期、用户活动/空闲/返回、业务动作与 `ai-panel-opened`/`ai-jobs-changed` UI 信号、低显露 `look` 行为建议。
- 生命周期基础：Host/Runtime 能力协调、enabled 窄通知与立即清理、旧回调 epoch/generation 隔离。

**真正缺失（按重要性）**

1. 世界移动建议/命令通道与 PetLayer 执行校验（Adapter 无世界接口；`PetIntent` 无坐标；`PetBehaviorProposal` 仅 `look`）。
2. `SurfaceGraph/PathPlanner/CollisionDetector` 与表面连接/可达性规则。
3. 真实业务表面的安全标记与隐私评审（当前仅装饰 `.orb`；不能扩大采集/读敏感内容）。
4. 快照/观察的新鲜度边界：无滚动偏移/缩放监听/动态 DOM 变化检测；`contentArea` 与 `viewport` 的语义需决策。
5. 弹窗/抽屉/Popover 避让语义（当前仅 z-index/pointer-events 与 `.ai-panel/#fab-dock` 避让）。
6. 世界模式独立开关/用户授权/说明 UI（ADR-09）与回退 `worldMode='floor'` 策略。
7. 阶段 9 性能预算与测试基建：现有测试脚本在 `/tmp` 未入 CI；无 World Engine/PathPlanner 性能基准。

---

## 4. 关键架构约束（不可突破）

| 约束 | 来源/要求 |
|---|---|
| **PetLayer 最终权威** | `docs/LIVING_PET_ARCHITECTURE_V2.md:1595-1605`（ADR-08）：World Engine 仅提供只读几何/表面/路径建议；Adapter 受控建议/命令经 PetLayer 最终校验并执行；PetLayer 保留唯一位置/物理/边界/用户交互优先权；不得创建第二套动作调度器/状态机；World 不直接写 `pos` |
| **Pet2D 边界** | 不改 `Pet2D.vue`/动画/素材；`controlled` 模式继续只渲染；不新增 3D/渲染引擎；Stage 9 只复用既有动作（walk/run/jump 等，不新增素材） |
| **只读几何/隐私** | ADR-06：永久排除输入/密码/聊天/文件/收件箱/管理/敏感业务；不读文本/aria/title/输入值；不输出排除区 bbox；不扫 Modal/Drawer/Popover/iframe 内部；`data-living-pet-*` 不能覆盖永久排除；采集范围由白名单与路由策略限制 |
| **独立开关默认关闭** | ADR-09：`uiWorldGeometry` 默认 false；未来世界模式/移动开关必须独立、默认 false、明确数据范围/撤销；无授权不启动；不因阶段升级自动开启 |
| **8.3 决策约束** | `STAGE8_3_ARCHITECTURE_DECISION.md`：阶段 8.3 `DEFERRED / NOT IMPLEMENTED`；不预建通用几何消费者桥接层；现有 `UIWorldObserver`/`world.getSnapshot()` 保留不删不扩；阶段 9 是未来可能消费者但未授权实施 |
| **AI/Behavior 隔离** | 不接入真实 AI；`PetIntent` 不得扩为坐标/脚本/任意工具；不把几何隐式塞入 `PetContext`/`/api/pet/think`；Behavior 现有语义不变（V2.1 §14 风险 #15；8.1 约束） |
| **降级与用户优先权** | 用户拖动/抛掷/菜单/隐藏/关闭漫游/睡眠随时抢占/取消世界移动；`prefers-reduced-motion` 不得自主移动；无路径/表面失败/World 不可用必须回退 `worldMode='floor'` 原始地面漫游；`worldMode='floor'` 保留现有 bounds/safeTarget/避障行为 |
| **路由/端范围** | V1 仅 PC 登录桌面页；`/login`、`/s/*`、`/m*`、`/__unmatched__` 不合格；现有 Observer 仅 `/` whitelist、`/file` `/todo` layout-only、其余 disabled；不得擅自扩大路由/采集范围 |
| **后端/依赖/3D** | 阶段 9 前置研究不涉及 Go/SQLite/AI API/依赖/3D；实现时如涉及任何后端/契约需单独评审批准 |

---

## 5. 技术方案比较

### 5.1 候选方案

| 方案 | 描述 | 对 PetLayer 权威 | 隐私/采集 | 复杂度 | 用户价值 | 结论 |
|---|---|---|---|---|---|---|
| **T1（推荐架构方向）**：World Engine 只读建议 + Adapter 受控世界建议/命令 + PetLayer 最终执行 | 阶段 9 新增只读 `SurfaceGraph/PathPlanner/CollisionDetector`（纯数据，消费现有 `world.getSnapshot()`）；产出与当前 `pageEpoch/revision` 绑定的安全目标/路径建议；经新的窄 Adapter/建议通道提交给 PetLayer；PetLayer 在自己的 rAF/物理/边界/避障/用户优先权内校验并执行，失败/过期/无路径/降级时回退 floor | **保持**（完全符合 ADR-08：只建议、PetLayer 执行与否决） | 可保持现有永久排除/白名单/路由；若需业务表面标记/字段扩展必须单独隐私评审；不新增敏感读取 | 中高（需 World 算法、Adapter 命令、PetLayer 执行钩子、状态/降级/测试） | 高：在批准后可实现表面移动、页面内容区避让等真实可感知行为 | **推荐架构方向**，但需人工批准前置条件；可分阶段先做地面/contentArea 目标，再做表面图 |
| **T2（最小 MVP）**：仅安全目标点建议（无 SurfaceGraph/复杂路径） | World Engine 仅基于现有 `contentArea`/`viewport`（必要时后续扩展安全表面）计算目标点或局部直线可达目标；PetLayer 用现有地面移动/避障执行，不执行跨表面/攀爬 | **保持** | 最低（可不扩采集/标记；只读现有快照） | 中（无需完整图算法，但仍需建议通道/PetLayer 校验/生命周期/测试） | 中低：内容区边界内更合理落点/展示位置；用户感知有限但可验证完整链路 | **可批准的先行切片**（仅在阶段 9 设计批准后）；不等同完整阶段 9 表面移动 |
| **T3**：UIWorldObserver 直接驱动移动/写位置 | Observer 算目标并直接更新 PetLayer/位置或发送命令控制 | **破坏**（绕过 Adapter/PetLayer 权威，产生第二控制源，违反 ADR-08） | 风险高（感知与执行耦合，生命周期/隐私边界扩大） | 中 | 短期看似快，长期回归/不可控 | **拒绝** |
| **T4**：PetLayer 自行重新扫描 DOM/几何 | PetLayer 内部直接 `querySelectorAll`/测 rect/建表面图 | **部分保留但我源重复**（新增第二套 DOM 采集/隐私策略，违反几何单一来源与 8.1/8.2 最小模型） | 高（重复永久排除/过滤风险，可能绕过隐私，扩大采集面） | 中高（双套扫描/测试） | 无额外价值 | **拒绝**（可保留既有 `.ai-panel/#fab-dock` 避让作为 floor 回退内部实现） |
| **T5**：独立物理/渲染引擎替代 PetLayer/Pet2D | 新引擎接管物理/位置/渲染 | **破坏**（违反 ADR-08/ADR-10，PetLayer/Pet2D 回归风险大、禁止 3D/新引擎） | 可能扩大范围 | 极高 | 无必要 | **拒绝** |

### 5.2 推荐技术路线（若未来获批）

采用 **T1 架构方向、T2 作为最小先行验证切片**，严格分阶段：

1. **阶段 9A（建议最小切片，需单独批准）**：新增只读世界移动建议（目标点/直连路径建议），输入仅现有 `UIWorldSnapshot`（`contentArea`/`viewport`，不扩标记/字段），经极小 Adapter 世界建议通道给 PetLayer；PetLayer 仍用现有 `loop()` 物理/边界/`.ai-panel/#fab-dock` 避障校验执行；无路径/过期/关闭/不可用时回退 floor；可由独立默认关闭开关控制。
2. **阶段 9B（需更充分设计/隐私评审）**：在明确业务安全表面标记、`SurfaceGraph` 连接规则、`CollisionDetector`/`PathPlanner`、滚动/动态新鲜度策略、性能预算后，扩展表面行走/攀爬/页面布局移动。
3. **始终禁止**：任何方案接管 PetLayer 物理/位置权威、直接写 `pos`、第二套调度器、第二套 DOM 扫描/隐私绕过、向 AI 隐式传几何、修改 Pet2D/素材/新增 3D。

### 5.3 最小可行数据流与接口建议（设计草案，未实现）

```text
[现有 8.2-R1]
PetLayer settings.enabled → Adapter notify → Host sync → UIWorldObserver (R1 门控)
  → 冻结 UIWorldSnapshot（内存最新一份，无消费者）
  → PetRuntimeHost.world: UIWorldGeometryReadPort.getSnapshot()

[阶段 9 未来条件路径（仅设计建议，未授权）]
UIWorldObserver snapshot（revision/pageEpoch 标识）
  → 阶段 9 World Engine（只读消费，直接经 Host.world；不新增通用桥接层）
      检查 gate（uiWorldGeometry + Runtime running + pet enabled + 页面/路由）
      计算：CollisionDetector / SurfaceGraph（9B）/ PathPlanner（9B）
      生成短生命周期世界建议（目标/路径段/模式；绑定 revision/pageEpoch/过期时间）
  → 窄 Adapter 世界建议/命令通道（建议新增 `PetHostCommand`/等价最小契约；
       不把坐标加入 PetIntent / 不新增第二套状态机）
  → PetLayer（唯一物理/位置权威）：
      在自己的自然调度窗口/loop 校验：
        enabled/roam/!reduceMotion/pageVisible/!hidden/未拖动/非菜单/busy 等
        建议未过期、revision/pageEpoch 匹配、路径/目标在合法 bounds/避障范围
        用户交互随时抢占，失败/过期/不支持 → 回退 worldMode='floor'
      在现有 rAF loop 中沿目标/路径移动（复用 walk/run/jump 动作与物理/边界）
  → 新的 world 模式开关（独立 FeatureFlag，默认 false）+ 用户范围说明/授权（ADR-09）
```

- **不新增通用 8.3 桥接层**：阶段 9 若获批，World Engine 就是明确消费者，直接读取现有 `PetRuntimeHost.world.getSnapshot()`；不新增 EventBus 几何事件、不预建多消费者框架、不新增额外缓存（以 `pageEpoch/revision` 失效）。
- **PetLayer 执行合同**：不把坐标放入 `PetIntent`；世界建议独立、不可被 AI/Behavior 伪造/越权；PetLayer 负责最终校验与执行；无路径/失败/过期/用户交互/reducedMotion 回退 floor。

---

## 6. 风险、缺口与待决策事项

### 6.1 主要风险与限制

| 风险/缺口 | 影响 | 缓解建议 |
|---|---|---|
| 真实业务表面标记缺失（仅装饰 `.orb`） | 无法实现自然的多表面/卡片移动；扩标记涉及隐私与 UI 回归 | 仅对非交互、非敏感、明确 opt-in 的普通安全区域逐个评审加标记；不扩大永久排除/不读敏感内容；先做地面/contentArea 切片 |
| 快照无滚动偏移/缩放/DOM 动态更新 | 滚动/缩放/动态插入后路径可能过期/错位；当前无 visualViewport/MutationObserver | 世界建议绑定 `revision/pageEpoch` 并设置短过期；滚动/resize/页面隐藏/路由变化立即取消建议回退；阶段 9 评审是否需要增量字段（不默认扩采集） |
| 避让语义局限：仅 `.ai-panel/#fab-dock`；弹窗/抽屉/Popover 不扫描 | 宠物可能在弹窗后/抽屉下被遮挡；若扩展避让需要 obstacle 语义与隐私边界 | 保持 z-index 低于弹层 + pointer-events 不阻塞；明确弹层不作为表面/不读内部；是否避让需单独设计/隐私评审 |
| 路径规划/表面图复杂度与性能 | 长 DOM/复杂布局可能导致布局抖动/卡顿；100ms 观察合并与 rAF 运动需衔接 | 路径只基于快照纯数据计算，不在 rAF 中读 DOM；页面隐藏/禁用/暂停/路由切换即释放；设定路径节点/时间预算并补 benchmark |
| Adapter/执行钩子改造触及 PetLayer | 若直接改物理/状态机，回归风险高 | 仅在自然调度窗口/loop 增加受控世界建议执行分支；世界不直接写 `pos`；保留现有 floor、避障、用户交互、睡眠/reducedMotion 回退；全量回归 |
| 用户控制与默认关闭 | 用户未授权时自动移动会造成打扰/隐私担忧 | 新世界模式独立 FeatureFlag 默认 false；用户可见说明/开关/撤销；ADR-09 审批 |
| AI/Behavior 边界被误扩展 | 可能给 AI 输出坐标/任意移动、扩大攻击面 | 禁止扩展 `PetIntent` 坐标；世界建议独立窄契约；AI/Behavior 不直接读几何；未来 AI 若需几何另行评审 |
| 测试基建仍为 `/tmp`（阶段 8 保留风险） | 无法 CI 自动回归；阶段 9 复杂移动测试更难复现 | 阶段 9 实施前先决策核心/UI/性能测试入仓与 CI 方案；不得删除/弱化既有 84/23/7.x/8.2 回归 |
| 真实后端/人工浏览器验收仍 UNKNOWN（8.2 保留项） | 真实环境布局/性能/用户操作差异未验证 | 阶段 9 设计需补充真实 App 浏览器测试（业务 API mock 边界明确）与人工验收计划 |

### 6.2 尚需人工确认的设计决策

| 编号 | 待决策事项 | 建议/选项 |
|---|---|---|
| D1 | 阶段 9 是否获准进入设计/实施；范围是 9A（地面/contentArea 目标）还是 9B（表面/表面图/攀爬） | 建议先单独评审批准 9A 作为最小可验证切片；9B 需另行设计/隐私/性能批准；本报告不授权实施 |
| D2 | 是否允许新增真实业务区域的 `data-living-pet-world-*` 标记，具体组件/role 范围 | 仅逐组件隐私/无障碍/视觉评审通过的普通非交互非敏感区域；永久排除不缩小；默认不新增 |
| D3 | 世界移动所需快照字段是否扩展（滚动偏移、zoom/visualViewport、动态变化、表面稳定性等） | 默认不扩大采集；仅当 9B 需求证明必要且通过隐私评审；优先通过 `revision`/短有效期/事件重算处理新鲜度 |
| D4 | 世界建议/命令契约与执行方式（目标点 vs 路径段；Adapter 扩展方法；是否存在 `worldMode` 状态） | 独立窄契约（类似未来 `PetHostCommand`），不扩展 `PetIntent` 坐标；PetLayer 校验/执行；失败回退 floor |
| D5 | 世界模式独立开关/用户授权/说明 UI 与存储 | 新独立 FeatureFlag 默认 false，沿用 v1 flags 兼容评审；无授权不启动；不在 `uiWorldGeometry` 上隐式启用移动 |
| D6 | 避让范围：是否将 Modal/Drawer/Popover/其他重要控件纳入 obstacle 语义 | 当前保持 `.ai-panel/#fab-dock` + z-index/pointer-events；扩展需单独隐私/层级模型评审，不读取/不返回排除区 bbox |
| D7 | 不同页面路由的移动策略（`/`、`/file`、`/todo` 及其他 disabled 路由） | 保持现有 route mode 边界；不扩大路由/采集范围；每类页面是否允许 9A/9B 需产品/隐私确认 |
| D8 | 性能预算与测试门槛（路径节点/规划耗时/滚动更新延迟/100ms 合并） | 先定可测预算再实施；不凭架构草案数字直接当验收值；需 benchmark |
| D9 | 测试基建/CI 与真实 App 浏览器验证方式 | 先决策把核心/UI/性能测试入仓与 CI（可能涉及依赖审批）；继续明确 mock 与真实后端端到端边界 |
| D10 | `worldMode` 回退与用户优先权细则（拖动/抛掷/菜单/睡眠/隐藏/关闭漫游/reducedMotion/无路径） | 全部沿用现有 PetLayer 优先权；失败/无路径/过期/不支持统一回退 `worldMode='floor'` |

---

## 7. 测试与验收门槛（未来实施必须满足；当前未实施）

### 7.1 基线回归门槛

- 既有 65 项桌宠、阶段 7.1/7.2/7.3、8.2、8.2-R1（核心 84、UI 23）全量回归通过；不得删除/弱化断言。
- `npx vue-tsc --noEmit`、UI Token 门禁、`pnpm build` 通过；生产构建无 DEV 探针/测试代码/新 3D/新依赖。
- 默认关闭（`worldMode`/世界移动开关 false、`uiWorldGeometry=false` 或任一来源未授权）时：PetLayer 行为与基线完全一致，0 新观察器/监听/定时器/世界查询/请求。

### 7.2 阶段 9 新增功能最低测试要求（若获批）

| 类别 | 必须覆盖 |
|---|---|
| 权威/执行边界 | 世界建议只经 Adapter/窄契约进入 PetLayer；PetLayer 最终校验/执行；World 不写 `pos`；无第二套调度器/rAF/状态机；拖动/抛掷/菜单/睡眠/隐藏/关闭漫游/reducedMotion 抢占并取消移动 |
| 路径/表面/安全 | 目标/路径在合法内容区与安全表面内；不穿越永久排除/敏感/被裁剪区域；无路径/目标消失/滚动过期/页面切换立即取消并回退 floor；边界不越界不穿越不可达区 |
| 感知新鲜度/生命周期 | 滚动/resize/隐藏/路由/pause/flag 关闭/pet 关闭后立即清理与取消；旧建议/旧 snapshot revision/pageEpoch 不可执行；重开不重用旧建议；无监听器/定时器/rAF/World 残留 |
| 开关与隐私 | 世界移动独立开关默认 false；双开关/多来源授权矩阵；无授权零采集/零移动；不读文本/aria/输入/敏感内容；不输出排除区 bbox；无 DOM 修改/无 localStorage/无网络额外请求/不进 AI/Behavior 上下文 |
| 性能 | 路径规划节点/耗时预算、滚动响应、rAF 运动平滑无长任务/无 layout thrash；benchmark 需有具体阈值（先决策后实施） |
| 测试真实性 | 核心使用假观察器/假定时器需明确标注；UI 无头 Chrome 真实前端 App + 业务 API mock 边界需明确，不宣称真实后端端到端/人工浏览器已验证；建议补 EventBus/visibility 旧闭包直接调用测试并迁入 CI |
| 人工审查 | 设计/隐私/安全/架构评审与阶段 9 授权批准完成前不实施 |

---

## 8. 当前结论与建议

1. **可行性结论：Conditional Feasible（条件性可行，暂不具备直接实施条件）**。  
   在保持 PetLayer 唯一物理/位置权威、只读几何与隐私边界的前提下，阶段 9 的“环境感知与自主移动”在架构上可行，且 9A 最小切片（地面/内容区目标建议通道）具备较低风险验证路径；但当前快照/标记/执行通道/测试基建不足以直接支持完整的表面与页面布局自主移动。
2. **建议行动**：先进行阶段 9 设计评审，明确 D1–D10（尤其 9A/9B 范围、业务表面标记与隐私、快照扩展边界、Adapter 命令契约、独立开关/用户授权、性能预算、测试入仓）；**不进入阶段 9 实施**。
3. **与阶段 8.3 关系**：8.3 仍为 `DEFERRED / NOT IMPLEMENTED`；不新增通用桥接层；阶段 9 获批后直接以 `PetRuntimeHost.world.getSnapshot()` 作为只读几何入口，避免重复建设。
4. **本次范围声明**：仅完成前置可行性研究和文档记录；未新增/修改业务代码、测试、配置、依赖、DOM 标记、FeatureFlag、架构文档；未接入 AI/Behavior/PetLayer 世界移动；未提交、未推送、未部署；未进入阶段 9 实施。

---

## §13 补充审查与方案收敛

> 审查日期：2026-12-17  
> 审查性质：仅对《STAGE9_FEASIBILITY_REPORT.md》进行补充审查与修订，**不修改任何业务代码、测试、配置、依赖、模块/目录或 `docs/LIVING_PET_ARCHITECTURE_V2.md`，不修改阶段 8.3 正式决策，不进入阶段 9 实施**。  
> 审查方法：逐项复核当前实际源码（`PetLayer.vue`、`Pet2D.vue`、`PetLayerAdapter.ts`、`PetBehaviorCoordinator.ts`、`PetBehaviorPolicy.ts`、`PetBehaviorProposal.ts`、`PetIntent.ts`、`PetLocalRules.ts`、`UIWorldObserver.ts`、`UIWorldSnapshot.ts`、`UIWorldPolicy.ts`、`PetRuntime.ts`、`PetRuntimeHost.ts`、`PetLayerAdapter`、`RouteObserver.ts`、`ActivityObserver.ts`、`BusinessBridge.ts`）与 V2.1 架构约束。  
> 结论标记：**PASS** = 源码/架构可证明；**UNKNOWN** = 当前无实现/无需求证据/需后续验证；**FAIL** = 当前发现不符合项（本次未发现已实现功能 FAIL）。

### 13.1 方案口径澄清：A/B/C 与 T1–T5 的关系

原报告 §5 的 T1–T5 是**技术实现边界/反模式分类**，不是需求范围分类，不能替代任务书要求的 A/B/C 方案比较。关系映射如下：

| 任务书方案 | 定义 | 对应原报告 T 编号/位置 | 说明 |
|---|---|---|---|
| **A：不新增环境感知模块** | 继续使用现有 `PetLayer` 本地漫游/`safeTarget` 与现有行为建议机制（`PetBehaviorCoordinator`/`PetIntent`）；不新增 SurfaceGraph/World Engine/几何消费者 | **不属于 T1–T5 中任何新方案**（相当于“零新增模块”基线；原报告 §2/§5.1 的“现状”） | 无新模块/采集/通道成本；仅能维持现有地面漫游与 `look` 建议，不能读取 contentArea/表面/连接关系 |
| **B：最小 SurfaceGraph + PathPlanner 仅生成移动建议** | 在只读几何上新增**最小** SurfaceGraph 提供受限环境信息，PathPlanner **只生成移动建议**；不建立完整行为调度器/不接管 PetLayer | 采用 **T1 的执行边界模式**（只读建议 + Adapter 窄通道 + PetLayer 最终校验执行）；**T2 是 B 的最小先行验证切片（B-lite：暂不建 SurfaceGraph/PathPlanner，仅 contentArea 单目标建议）** | B 的“最小”限定为：只读数据、单消费者、无调度权、无位置写入；T1 的完整 World Engine 范围大于 B-lite |
| **C：完整 World Engine（环境模型+路径规划+行为调度）** | 建立完整 World Engine，包括环境模型、路径规划**和行为调度**；由 World Engine 决定/调度移动与行为 | T1 若只做“只读建议+PetLayer 执行”则不含行为调度；C 的“行为调度”部分接近 **T3/T5 的直接驱动/独立引擎方向**（违反当前 ADR-08 与 PetLayer 唯一权威） | C 会引入第二套行为调度/状态源风险；除非重新架构评审并修改 ADR-08/V2.1 路线，否则当前不可接受 |

#### 13.1.1 A/B/C 完整对比

| 维度 | A：维持现有 PetLayer+行为建议（无新环境模块） | B：最小 SurfaceGraph + PathPlanner 仅生成移动建议 | C：完整 World Engine + 行为调度 |
|---|---|---|---|
| **用户价值** | 低：保留现有地面随机漫游/位置记忆/`.ai-panel/#fab-dock` 避让/`look` 建议；不能感知 contentArea、安全表面或连接关系 | 中（有条件）：可在批准的业务安全表面上实现有限空间移动/避让；价值取决于真实用户需求、安全标记覆盖和体验质量，当前尚未验证 | 理论上高（环境模型+路径+行为调度），但当前无已验证用户需求/真实消费者；存在过度建设风险 |
| **PetLayer 权威** | **保持**（唯一位置/物理权威现状） | **保持**：PathPlanner 只产建议，PetLayer 最终校验/执行/否决 | **风险高**：行为调度与位置控制若落到 World Engine，违反 ADR-08；需架构重审 |
| **隐私/采集风险** | **最低**：无新增采集/字段/标记 | **中**：仅消费当前白名单/冻结快照；若需真实业务表面需逐个隐私/标记评审；只读纯数据 | **高**：环境模型/路径/调度可能扩大采集/字段/生命周期与隐私面 |
| **架构复杂度** | **最低**（零新增） | **中**：最小 SurfaceGraph/PathPlanner + 窄建议通道 + PetLayer 校验 + 生命周期/降级；范围可控 | **高**：完整世界模型、路径、行为调度、多状态源兼容 |
| **生命周期复杂度** | **最低**（沿用 R1） | **中**：建议过期/revision/pageEpoch、关闭/拖动/路由/隐藏取消、floor 回退；需测试 | **高**：新增调度器/长期状态/多模块协调，易与 PetLayer 定时器/rAF 冲突 |
| **测试成本** | **最低**：既有 84/23/7.x/8.2 基线 | **中高**：需新增 SurfaceGraph/路径/过期/取消/隐私/性能测试；T2 可先降成本 | **高**：全量世界模型+调度器+回归+性能，且测试基建尚未入 CI |
| **对未来阶段 9 帮助** | 基线/回退参考，不推进新能力 | **高**：按真实结果逐步验证 B；可行则扩展表面，失败可保留 A/floor | 潜在高但风险大；若调度权不解决则不可落地 |
| **是否过度设计** | **否**（现状），但**不满足阶段 9 新增价值目标** | **否（若限定最小范围）**；需先证真实需求与隐私边界 | **是（当前）**：无已验证需求却引入完整环境模型/调度，且与 ADR-08 冲突 |
| **结论** | 作为 floor 回退/基线保留，不作为阶段 9 目标交付 | **若进入阶段 9，建议作为目标方向；先以 T2 切片验证** | **当前不建议/不批准**；除非未来有明确需求并重新架构评审 |

#### 13.1.2 T1–T5 定位补充

- **T1**：是“只读建议 / Adapter 窄通道 / PetLayer 最终执行”的**执行边界模式**，可承载 B；但不代表必须建设完整 World Engine，也不包含 C 的行为调度权。
- **T2**：是 B 的**最小验证切片（B-lite）**，不是完整 B（不建 SurfaceGraph/PathPlanner），也不是 A（需要最小目标建议与窄通道，而 A 无新增通道）。
- **T3**：Observer 直接驱动/写位置——反模式（违反单一控制者/ADR-08）。
- **T4**：PetLayer 自行重新扫描 DOM——反模式（第二套几何采集/隐私风险）。
- **T5**：独立物理/渲染引擎替代——反模式（违反 ADR-08/ADR-10，破坏 PetLayer/Pet2D 边界）。
- 原报告 §1/§5 中“T1 推荐架构方向”的表述在本次收敛为：**T1 仅作为 B 若获批时的边界约束；T2 验证前不建设完整 T1/World Engine**。

### 13.2 T1 必要性重新审查（基于源码，不把架构偏好当技术必需）

| 问题 | 审查结论 | 源码证据与说明 |
|---|---|---|
| **为什么现有 `PetBehaviorCoordinator` 不足以承载移动建议？** | **PASS：不足以承载坐标级移动建议** | `PetBehaviorProposal.ts:4-6` 定义 `PET_BEHAVIOR_ACTIONS = ['look'] as const`，`PetBehaviorProposal`（`:17-27`）无目标坐标/路径段字段；`PetBehaviorPolicy.ts:228-250` 仅 `user:returned` / `business:ui-signal(ai-panel-opened)` 产生 `look` 候选；`PetBehaviorHostSnapshot`（`PetBehaviorProposal.ts:29-42`）无位置/几何；`PetLayer.vue:679-692` 把建议转成 `PetIntent`，而 `PetIntent.ts:1-4,31-38,127-133` 明确禁止坐标/目标点/未知字段；`PetLayer.executePetIntent()`（`:296-315`）即使 `walk/run` 也只调用本地 `safeTarget()`。现有机制语义是“事件驱动的低显露动作建议”，不是“世界目标/路径建议” |
| **为什么需要新增 World Engine？** | **UNKNOWN（完整 World Engine 非当前技术必需；仅 B/复杂表面需要新增图/规划逻辑）** | 当前仓库 `frontend/src/living-pet/world/` 只有 `UIWorldObserver/UIWorldPolicy/UIWorldRegion/UIWorldSnapshot`（源码目录实际核对），没有 `SurfaceGraph/PathPlanner/CollisionDetector` 实现，也无消费/建议计算模块。对 **T2（contentArea 单目标）**，现有快照 + 一个极小的纯函数/目标选择逻辑即可验证，无需完整 World Engine；对 **B（SurfaceGraph + PathPlanner 仅建议）**，因无现成图/规划实现，需要新增纯计算逻辑（可放在世界模块），但“必须是一个完整 World Engine”属于设计选择而非已被用户需求证明的技术必需；对 **C** 的行为调度则违反当前架构约束。 |
| **为什么需要 Adapter 新增世界移动建议或命令通道？** | **PASS（若要让非 PetLayer 产生目标/路径，当前无现成通道）** | `adapter/types.ts:34-47` 当前 `PetLayerAdapter` 只有 `getSnapshot/subscribeEnabled/notifyEnabledChange/pause/resume/dispose`，无坐标/目标/命令接口；`PetLayerAdapterSnapshot`（`:9-15`）仅布尔生命周期字段；`PetRuntimeHost.ts:28,113-119` 仅暴露 `world` 只读端口；`PetLayer` 没有从 Runtime 接收世界移动的入口；`PetIntent` 禁止坐标。因此传递最小目标建议**至少需要一个窄的新契约/入口**；但不需要为此建设大型框架，可以是极小的接口/方法（具体形态待设计决策） |
| **能否通过现有模块和最小接口完成验证？** | **PASS（设计上可行；当前无实现）** | T2 可复用：`UIWorldObserver.getSnapshot()`（`UIWorldSnapshot.ts:25-28`）→ 极小纯目标选择逻辑 → 极窄建议入口（新增最小接口/方法）→ 现有 `PetLayer` `scheduleNext()`/`startWalk()`/`bounds()`/`refreshObstacles()`/`intersects()`/`loop()`（`PetLayer.vue:645-730,1160-1271`）执行与校验；生命周期复用 R1 enabled 同步通知/清理（`PetLayer.vue:1324-1328`、`PetRuntimeHost.ts:148-201`）。**但“不新增任何接口/模块”不可行**，因为现有建议通道只支持 `look` 且无坐标 |
| **新增模块是否会产生第二套行为调度机制？** | **UNKNOWN（取决于未来实现；风险明确，不能先验保证）** | 当前唯一自主调度器是 `PetLayer.scheduleNext()`/rAF `loop()`/定时器（`PetLayer.vue:645-710,1129-1271`）；`PetBehaviorCoordinator.sync()` 注释及实现明确无定时器/轮询（`PetBehaviorCoordinator.ts:278-321`）；`UIWorldObserver` 的 100ms timer 仅合并快照（`UIWorldObserver.ts:690-705`），不是行为调度。若未来 World Engine 自带 `setInterval`/rAF/autonomous timer 或直接驱动移动，就会产生第二套调度；若严格做成纯按需计算且只由 PetLayer 自然调度窗口拉取/校验（或仅事件触发一次建议），则不会。由于当前无任何实现代码，**是否满足只能标记 UNKNOWN，必须在详细设计中强制约束并用测试验证** |

**T1 必要性结论**：
- **T1 的完整 World Engine 形态当前不是技术必需**，也不能基于现有源码证明“必须先建完整 World Engine”；将架构偏好描述为必需是错误的。
- 但 **B/T2 若要让外部模块传递目标/路径给 PetLayer，当前确实缺少接口**（源码无 Adapter 世界通道、无 Behavior 坐标、无 PetLayer 接收入口）；因此需要一个**最小窄契约**，并保持 PetLayer 最终执行权。
- 现有 `PetBehaviorCoordinator` 不能承载移动建议；不应为省接口把坐标塞进 `PetBehaviorProposal`/`PetIntent`（会污染行为语义并增加越权面）。

### 13.3 T2 最小验证范围（明确边界）

**T2 定位**：B-lite 最小验证切片（非完整 B、非 A、非完整 World Engine），用于在不新增表面标记/不扩大采集/不改 PetLayer 物理的前提下验证“只读几何 → 受限移动建议 → PetLayer 校验执行 → 取消/回退”的完整边界链路。**当前仅设计建议，不实施。**

#### 13.3.1 最小验证流程

1. **环境输入**：仅在现有 R1 门控全部满足时读取 `PetRuntimeHost.world.getSnapshot()`（`UIWorldGeometryReadPort`）：`uiWorldGeometry=true`、Runtime `running`、Adapter/桌宠 `enabled`、当前路由允许（`/` whitelist；T2 可限定 `/`，不扩路由）、页面激活且未隐藏；使用快照中现有的 `contentArea`（`.main` 布局壳，client CSS px、8px 量化、裁剪）与 `revision/pageEpoch`；**不新增 DOM 标记/不扩展采集字段/不读文本**。
2. **选择安全目标点**：纯函数在 `contentArea` 内选择单个目标 `{x,y}`（需按宠物 `PET_W=176`、`PET_H=182`、`EDGE_PAD=10`、`TOP_SAFE=84` 约束，目标为宠物左上角或明确换算；避开现有 `.ai-panel/#fab-dock` 区域/保持现有 `bounds` 合法范围）；若 `contentArea===null`/无安全点/目标越界/不可用则不生成建议。
3. **生成受限移动建议**：建议为短生命周期纯数据（仅目标坐标、绑定的 `revision`/`pageEpoch`、`createdAt/expiresAt`、可选原因码/动作类型 `walk`；不含 DOM/Element/文本/路径段脚本；无跨表面语义）；不缓存历史快照，不新增 EventBus 几何事件，不新增多消费者框架。
4. **提交与执行**：通过极小窄契约（具体是 Adapter 新方法还是独立只读建议入口，待详细设计决策 D4）交由 PetLayer 在其**自然调度窗口**校验并执行；PetLayer 验证所有现有门卫（`enabled/roam/!reduceMotion/hostVisible/!document.hidden/!dragging/!menuOpen/!busy/state==='idle'/无现有 target`）以及建议未过期、`revision/pageEpoch` 仍匹配、目标在 `contentArea`/bounds 合法、未撞现有障碍；通过后使用现有 `startWalk`/`pos.target`/`loop` 执行（复用现有动作与物理；不增加新 rAF/定时器/调度器）。
5. **取消与回退**：
   - 用户开始拖动（`onPointerDown`/`pos.dragging`）立即取消自主目标，用户优先级最高；
   - 关闭桌宠 `settings.enabled=false`：同步通知 Adapter/Observer 停止采集；PetLayer 既有 watcher/`shouldLoop` 停止移动与清理 target（`PetLayer.vue:1130-1151,1330-1354,604-617`）；T2 必须确保世界目标也同步清空；
   - 路由切换/页面停用/页面隐藏/Runtime pause/`uiWorldGeometry` 关闭/桌宠关闭：立即取消当前世界目标并清空建议，必要时回退现有 floor 行为；
   - 建议过期/到达目标/目标不再有效：结束本次移动，不继续执行过期路径；
   - 无快照/无路径/规划失败/不可用：安全回退到现有 `worldMode='floor'`（现有 `scheduleNext`/本地漫游；若 `roam=false`/`reducedMotion` 则静止待机）。

#### 13.3.2 T2 能验证的能力

- 只读 `UIWorldSnapshot.contentArea` 能否稳定驱动一次受限目标移动（含 `revision/pageEpoch` 失效校验）。
- 极窄建议通道与 PetLayer 校验/执行链路成立，且**位置/物理仍归 PetLayer**；无第二位置控制者。
- 桌宠关闭/页面变化/拖动/隐藏/pause/flag 关闭时立即取消世界移动与建议，不残留 timer/rAF/监听。
- 过期建议不会继续执行；无快照/失败能回到现有 floor 行为；`reducedMotion` 正确降级。
- 默认关闭（独立开关 false）时零世界建议/零新增计算/零 DOM 读取，与现有 84/23/7.x/8.2 回归完全一致。

#### 13.3.3 T2 不能验证的复杂场景

- 多表面/卡片/面板的 SurfaceGraph、节点/边/连通性、攀爬/跳跃阈值/跨表面移动。
- 任意重要业务 UI 避让（当前只有 `.ai-panel/#fab-dock`；无业务重要内容 obstacle 模型）。
- Modal/Drawer/Popover/Toast/iframe 内部避让；不扫描被永久排除区域。
- 滚动/缩放/pinch/动态 DOM 下的持续路径跟随与重算（当前快照无滚动偏移/无 visualViewport/MutationObserver；T2 只能按事件/过期回退，不能验证完整动态追踪）。
- 不同页面布局的复杂移动策略（`/file`、`/todo` 等无 regions；disabled 路由不采集）。
- 完整 `PathPlanner`/`CollisionDetector` 性能与复杂绕障；真实业务表面上的自然度/用户满意度；AI 参与世界决策。

### 13.4 安全与生命周期核查（当前源码 + 未来 T2 约束）

| 要求 | 当前源码结论 | 证据与说明 |
|---|---|---|
| 不存在第二个位置控制者 | **PASS（当前）** | `PetLayer.vue:207-221` `pos` 与唯一 rAF `loop():1129-1271`、`applyTransform():385-389`；`Pet2D.vue:409-437,511,555-556,636-650` 受控模式不控制位置/不建内部行为机；`PetLayerAdapter` 无坐标/位置写接口（`adapter/types.ts:9-47`）；无世界消费者。未来 T2 必须只经建议/窄入口，由 PetLayer 写位置；未实施，未来合规性 **UNKNOWN** 待实现验证 |
| 不存在第二个自主行为调度器 | **PASS（当前）** | `PetLayer.scheduleNext():645-710` 是唯一自主调度；`loop()` 唯一 rAF；`PetBehaviorCoordinator` 无定时器/轮询（`PetBehaviorCoordinator.ts:278-321`）；`UIWorldObserver` 100ms timer 仅快照合并。未来若 World Engine 自建 timer/rAF/行为调度将产生第二调度器，必须在详细设计中禁止并测试；当前未实现，未来合规性 **UNKNOWN** |
| 关闭桌宠立即停止观察与移动任务 | **PASS（当前观察器）/ PASS（当前移动停止机制）** | Observer：`PetLayer.vue:1324-1328` 同步通知 Adapter → Host `world.sync()` → `UIWorldObserver.teardownAll()`（R1）；PetLayer 移动：`shouldLoop()` 含 `settings.enabled`（`:1130-1132`）、enable watcher `clearNextTimer()/stopLoop()/suspendPetState()`（`:1330-1353`）且 `resetInteractionState()` 置 `pos.target=null`（`:604-617`）；`stopLoop` 取消 rAF（`:1140-1146`）。注：既有 enabled watcher 为默认异步刷新而非同栈同步，下一帧 `shouldLoop` 也门控；T2 世界目标须在关闭时明确取消（未来 **UNKNOWN** 待实现） |
| 用户拖动优先于自主移动 | **PASS（现有门卫/状态优先级）** | 拖动开始 `onPointerDown()`（`PetLayer.vue:846-860`）置 `pos.dragging=true` 并 `clearNextTimer()`；指针移动转 drag 状态（`:873-884`）；`canExecutePetIntent()`（`:284-293`）明确拒绝 dragging/menuOpen/busy/state!==idle/pos.target；`loop()`（`:1168-1169`）拖动分支不更新目标；`nudgeOutOfObstacles()` 在拖动/抛掷时跳过（`:1221-1222`）。T2 必须同样取消世界目标，未来 **UNKNOWN** 待实现测试 |
| 过期路径不会继续执行 | **UNKNOWN（当前无路径/建议实现）** | 当前仅本地 `safeTarget()` 随机目标，无带过期时间的建议/路径；`PetLayer` 目标 `pos.target` 无 TTL。T2 设计要求：建议携带 `expiresAt`/`revision/pageEpoch`，PetLayer 消费前及执行中过期/版本变化立即取消并回退 floor；需实现+测试证明，当前不能宣称已满足 |
| 路径规划失败安全回退 floor | **UNKNOWN（当前无规划器）** | 当前无 `PathPlanner`；现有 floor 能力可复用：`scheduleNext()`/`startWalk()`/`safeTarget()`/`bounds()`/`refreshObstacles()`（`PetLayer.vue:376-549,645-730`）。设计上要求失败/无快照/无路径/过期回退 `worldMode='floor'`，需 T2 实现与测试验证；当前无实现可验证 |
| `reducedMotion` 正确降级 | **PASS（现有）** | `reduceMotion` 在 `PetLayer.vue:161-163` 读取；`startWalk()` `:714` 直接 return；`scheduleNext()` `:658` 禁止漫游；`canExecutePetIntent()` `:289` 拒绝；T2 需沿用同一门卫并增加测试 |
| 建议/路径不重复 DOM 读取、不绕过 R1 | **PASS（现有架构约束）/ UNKNOWN（未来实现）** | 当前 Observer 是唯一几何 DOM 采集（8.2/8.1 静态约束）；T2 若只消费 `getSnapshot()`/纯函数则无新 DOM 读取；未来实现需测试断言零 DOM 读取、R1 关闭立即 teardown 与无残留 |

### 13.5 最终建议（明确回答四个问题；不实施）

1. **是否建议进入阶段 9 详细设计？**  
   **建议进入“阶段 9 有限范围详细设计”**（范围限定为 T2/B-lite 验证方案、窄建议接口形态、生命周期/隐私/测试门槛与人工决策），**不建议直接进入阶段 9 完整实施**；完整 B（SurfaceGraph/PathPlanner）和 C 需在 T2 结果与人工批准后再评审。

2. **是否建议先实施 T2 最小验证？**  
   **建议在人工批准阶段 9 详细设计与上述测试/隐私门槛后，先实施 T2 最小验证**（contentArea 单目标建议、PetLayer 校验执行、取消/过期/回退）；T2 通过前不实现 SurfaceGraph/PathPlanner/业务表面移动。当前任务仍为只读研究，不实施。

3. **T1 是否有必要，还是应当等待 T2 验证后再决定？**  
   **应等待 T2 验证后再决定是否引入完整 T1/World Engine**。T1 的完整 World Engine 当前无技术必需证据，带来额外复杂度；T2 验证前只需极小建议逻辑与窄入口（具体接口形态待详细设计）。若 T2 证明价值且 B 需要图/规划，再按 B 最小范围引入纯 `SurfaceGraph/PathPlanner`（沿用 T1 边界约束），不建设 C 的完整行为调度。

4. **哪些功能当前不值得开发？**  
   - **C：完整 World Engine（环境模型 + 路径规划 + 行为调度）** 及任何第二调度器/第二位置控制者；
   - 完整 **B 的 SurfaceGraph/PathPlanner/CollisionDetector/攀爬跳跃** 在当前无真实用户需求/无安全业务表面标记/无隐私批准前不提前开发；
   - 通用几何消费者桥接层（8.3 已正式 `DEFERRED / NOT IMPLEMENTED`）；
   - 扩大 DOM 采集范围/新增业务标记/`visualViewport` 缩放/`MutationObserver` 等字段能力（未经隐私/需求评审）；
   - Modal/Drawer/Popover 避让、跨路由复杂布局策略、AI/Behavior 几何输入与坐标化 `PetIntent`、新 3D/渲染/物理引擎、多消费者框架、真实 AI 接入；
   - 无明确消费者和测试门槛的通用缓存/事件总线几何载荷/通用框架。

### 13.6 UNKNOWN 项与需人工确认事项

| UNKNOWN/待决项 | 说明/影响 |
|---|---|
| 真实用户需求与可验证价值 | 未做用户研究/使用数据证明 contentArea 约束或表面移动是当前痛点；无法证明 B/C 投资回报 |
| 业务安全表面标记范围与隐私批准 | 当前仅装饰 `home-hero-orb`；哪些业务卡片/面板可作为安全表面、是否允许新标记均未评审；影响 B/9B 可行性 |
| 快照新鲜度是否足够 | 当前无滚动偏移/visualViewport 缩放/MutationObserver/DOM 动态刷新；T2 只验证单目标+过期回退，真实运动中的滚动/动态布局体验未验证 |
| T2 极窄接口形态（Adapter 方法 vs 独立只读建议入口） | 源码证明现有通道无坐标/路径，必须有最小新契约，但具体形态、字段与审批需详细设计决定；当前未实现 |
| 第二调度器/单控制者合规性 | 当前无新实现可验证；需设计强制纯按需/由 PetLayer 自然调度拉取，禁止自建 timer/rAF，并用测试证明 |
| 过期路径/规划失败/reducedMotion 的未来实现 | 当前无世界建议/路径实现，过期/回退仅设计建议，标记 UNKNOWN 直至 T2 实现与测试 |
| 持久化/隐私/性能/真实浏览器验收 | 阶段 8.2 保留的 `/tmp` 测试不可 CI 复现、真实后端/人工桌面浏览器未验证仍适用；阶段 9 新增性能预算与 benchmark 未标定 |

### 13.7 四个关键决策问题的最终结论与源码证据

> 以下四问作为阶段 9 是否进入实施的证据闸门；在源码证据与人工批准补齐前，**不批准阶段 9 进入实施**。结论只基于当前实际源码，不以架构偏好替代技术必需性。

| # | 关键问题 | 结论 | 关键源码证据 |
|---|---|---|---|
| 1 | **`PetBehaviorCoordinator` 为什么不能承载移动建议？** | **PASS（源码证明不能承载坐标级移动建议；非“绝对不可能扩写”，而是现有契约/语义不具备且不应硬塞）** | `PetBehaviorProposal.ts:4-6` 仅 `PET_BEHAVIOR_ACTIONS = ['look']`；`:17-27` `PetBehaviorProposal` 无坐标/目标/路径字段；`:29-42` `PetBehaviorHostSnapshot` 无位置/几何；`PetBehaviorPolicy.ts:228-250` 仅 `user:returned` / `business:ui-signal(ai-panel-opened)` 生成 `look` 候选；`PetLayer.vue:679-692` 将其转成 `PetIntent`，`PetIntent.ts:1-4,31-38,127-133` 明确禁止坐标/未知字段；`PetLayer.vue:296-315` `executePetIntent` 中 `walk/run` 只调用本地 `safeTarget()`。结论：现有机制只能表达“低显露 `look` 行为建议”，不能表达目标点/路径/过期世界建议；把坐标塞进 `PetBehaviorProposal`/`PetIntent` 会污染行为语义并破坏安全白名单 |
| 2 | **PetLayer 当前 `safeTarget()` 能否扩展为受限目标点入口？** | **PASS（可复用其校验原语并新增“受限目标校验入口”，但当前 `safeTarget()` 本身不是外部 API，不能直接当入口）** | `PetLayer.vue:376-383` `bounds()`、`:432-440` `clampPosition()`、`:480-494` `refreshObstacles()`、`:496-500` `intersects()`、`:502-514` `safeTarget()` 返回随机地面点（零参数、仅受 `bounds` + `.ai-panel/#fab-dock` 障碍约束，不读 `contentArea`、无过期/revision 校验）；`:713-722` `startWalk(tx,ty)` 只检查 `enabled/roam/!reduceMotion` 后设置 `pos.target/speed/state`（无边界/障碍/过期校验）；`:1203-1216` `loop()` 直线朝 `pos.target` 移动，`:724-730` `arrived()` 清目标并调度；`PetLayer.vue:18-30` 的 import 列表无 `PetRuntimeHost`/`UIWorldObserver`/`world.getSnapshot()`。结论：*原语可复用*，可在 PetLayer 增加一个极小的“校验后目标入口”（校验 `contentArea`/`bounds`/`intersects`/过期/`revision`/`pageEpoch`/用户优先级后复用 `startWalk`/`loop`/`arrived`），无需改 Pet2D/物理；但**不能直接把 `safeTarget()` 或未校验的 `startWalk()` 暴露为外部命令** |
| 3 | **现有 `world.getSnapshot()` 能否支持 T2？** | **PASS（数据字段足够支撑 T2 的 contentArea 单目标验证）；真实 UX/新鲜度仍为 UNKNOWN** | `UIWorldSnapshot.ts:14-23` 已包含 `revision/pageEpoch/capturedAt/viewport/contentArea/contentScrollMoved/regions`；`:25-28` `UIWorldGeometryReadPort.getSnapshot()`；`UIWorldObserver.ts:202-207` `getSnapshot()` 受 Runtime/flag/pet enabled/pageActive/!hidden 门控；`:886-897` 从 `.main` 布局根计算裁剪/8px 量化 `contentArea`；`:944-959` 冻结快照并递增 `revision`；`PetRuntimeHost.ts:28,113-119` 暴露 `world`；`UIWorldObserver.ts:257-269` 为 R1 门控。结论：T2 只需读取现有 `contentArea`/`revision`/`pageEpoch`，**无需新增 DOM 标记或快照字段**；但无滚动偏移/缩放/DOM 动态刷新/遮挡字段，不能支撑完整 9B/表面图，真实运动新鲜度与体验为 UNKNOWN |
| 4 | **是否真的需要新增 Adapter 命令？** | **PASS（当前现有接口无法传递目标，至少需要极小新契约/入口；但不需要大型 Adapter 命令子系统）** | `adapter/types.ts:9-15` Adapter 快照仅 `mounted/hostVisible/enabled/pageVisible`；`:34-46` Adapter 仅 `getSnapshot/subscribeEnabled/notifyEnabledChange/pause/resume/dispose`，无坐标/目标/命令；`PetRuntimeHost.ts:28,113-119` 仅暴露只读 `world`；`PetLayer.vue:18-30` 不 import Host/World、无外部目标入口；`PetIntent.ts` 禁坐标、`PetBehaviorProposal` 仅 `look`。结论：T2 若由非 PetLayer 模块生成目标，**必须有一个极窄的新建议/入口契约**（例如 Adapter 增加单个方法或独立最小只读建议入口，形态待设计决策 D4）；不需要通用 `PetHostCommand` 框架/多消费者桥接/第二调度器。若“完全不新增任何接口”则只能把目标计算塞进 PetLayer，会形成第二套几何采集/隐私风险，不推荐（T4） |

**四问汇总**：
- `PetBehaviorCoordinator` 不能承载坐标移动建议（源代码事实）。
- `safeTarget()` 的边界/障碍原语可复用，但需要一个校验后受限目标入口，不能直接暴露原函数。
- 现有 `world.getSnapshot()` 足够支撑 T2 的 `contentArea` 单目标验证，不足支撑 9B 表面图/复杂动态。
- 需要一个极小新接口/契约来传递目标；完整 Adapter 命令体系/World Engine 非 T2 技术必需。

**最终建议（不批准阶段 9 实施）**：
1. **暂不批准阶段 9 进入实施**；建议在人工批准后进入**有限范围详细设计**，首先只设计 T2 最小验证（contentArea 单目标 + 极窄校验入口 + 取消/过期/floor 回退），并保留 UNKNOWN 项（真实用户价值、隐私/标记、性能/新鲜度、接口形态、未来双调度器合规性）待验证。
2. **先做 T2 验证**，验证通过后再决定是否需要 B 的 SurfaceGraph/PathPlanner；**T1/完整 World Engine 当前非技术必需，等 T2 结果与人工批准后再决定**；C 的完整 World Engine/行为调度当前不采纳。
3. 当前不开发：C 完整 World Engine/第二调度器、完整 SurfaceGraph/PathPlanner/攀爬、8.3 通用桥接层、扩大采集/标记/缩放/MutationObserver、Modal/Drawer 避让、AI/Behavior 几何输入、新 3D/物理/渲染引擎、多消费者框架。

**§13 补充审查结论**：原报告 §5 的 T1–T5 不能替代 A/B/C；本次明确 A 作为零新增基线、B 作为最小 SurfaceGraph+PathPlanner 建议范围（T2 为 B-lite 先行验证）、C 作为完整 World Engine+行为调度当前不采纳；T1 完整 World Engine 当前非技术必需，需等 T2 验证后再决定。**建议进入有限范围详细设计并先规划 T2 最小验证（获人工批准后），当前不实施任何代码；保持阶段 8.3 `DEFERRED / NOT IMPLEMENTED`、阶段 9 未授权未实施。** 本次仅追加本报告章节，未修改业务代码、测试、配置、依赖、模块/目录、`docs/LIVING_PET_ARCHITECTURE_V2.md` 或阶段 8.3 正式决策；未提交、推送、部署。
