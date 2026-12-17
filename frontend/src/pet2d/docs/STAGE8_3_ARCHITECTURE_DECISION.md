# 阶段 8.3 架构决策：方案必要性与架构价值论证

> 日期：2026-12-17  
> 仓库根目录：`/data/workspace/tmp/workbench`  
> 决策状态：**正式采纳方案 C；阶段 8.3 状态 = `DEFERRED / NOT IMPLEMENTED`（暂缓 / 未实施），不得标记为开发完成**。  
> 性质：架构论证与正式决策固化；**不实施任何代码**。本次未修改业务代码、测试代码、配置、依赖或 `docs/LIVING_PET_ARCHITECTURE_V2.md` 既有架构决策；仅更新本决策报告与必要的阶段路线状态文档；未提交、推送、部署。  
> 依据：`frontend/src/pet2d/docs/STAGE8_3_DESIGN_PREP_REPORT.md`、`docs/LIVING_PET_ARCHITECTURE_V2.md`、阶段 8.1/8.2/8.2-R1 报告与当前实际源码。  
> 正式决策摘要：  
> - **方案 C 正式采纳**：阶段 8.3 暂不实施；不新增几何消费者桥接层、模块、事件或 FeatureFlag。  
> - **保留现有能力**：`UIWorldObserver` 与 `world.getSnapshot()`（`UIWorldGeometryReadPort`）保留，不删除、不扩大能力。  
> - **阶段 9 定位**：阶段 9 是未来可能消费几何快照的阶段，但**不代表已经授权阶段 9 实施**；进入任何后续实施仍需另行人工批准。  
> - **重新开启条件**：重新开启几何消费者设计须同时满足 §3.1 的四个触发条件并获得人工批准。  
> 方案口径说明：本报告的 A/B/C 以本次任务定义为准（A 只读几何消费者桥接层；B 增强 UIWorldObserver 白名单/隐私授权/区域管理；C 暂不新增阶段 8.3）。`STAGE8_3_DESIGN_PREP_REPORT.md` 中曾按另一组口径把“只读消费者桥接”记为“推荐方案 A（待确认）”；该历史候选已被本次正式决策取代，**正式采纳方案 C，不实施桥接层**；准备报告已同步标注为历史记录。

---

## 1. 问题定义

当前阶段 8.2/8.2-R1 已完成并正式验收通过 `UIWorldObserver`（只读、事件驱动、显式白名单、最小冻结快照、R1 enabled 门控），但：

- 现有文档路线只定义**阶段 8（只读 UI 世界几何）**与**阶段 9（接入几何的桌宠物理行为）**（`docs/LIVING_PET_ARCHITECTURE_V2.md:1269-1289`）；“阶段 8.3”没有既定范围与验收标准。
- 当前没有任何生产消费者读取 `UIWorldSnapshot`：只有 `App.vue:58-59` 的 DEV 诊断探针；`PetRuntimeHost.ts:28,113-119` 暴露 `world`，`UIWorldSnapshot.ts:25-28` 已定义 `UIWorldGeometryReadPort.getSnapshot()`，但无调用方。
- 现有快照只覆盖 `contentArea`（`.main` 布局壳）与显式白名单 `regions`（当前仅 `HomeView.vue:308` 的装饰 `.orb`，`/file`、`/todo` 为 layout-only，`/` 为 whitelist，其余敏感/移动路由 disabled，`UIWorldPolicy.ts:170-186`）；不含文本、交互、遮挡、滚动量、父子关系或业务语义。

**决策问题与正式结论：阶段 8.3 是否值得新增“只读几何消费者桥接层”（方案 A），还是先增强白名单/隐私授权/区域管理（方案 B），或暂不新增阶段、待阶段 9 有明确物理行为需求时再接入（方案 C）？**  
**正式结论（2026-12-17）：正式采纳方案 C；阶段 8.3 状态为 `DEFERRED / NOT IMPLEMENTED`，不新增桥接层，不得标记为开发完成。**

---

## 2. 用户价值分析

### 2.1 桌宠为什么需要感知 UI 几何信息？

理论上，UI 几何让桌宠知道“宿主页面空间布局”：内容区域边界、安全表面/区域位置、哪些区域被裁剪或滚动、后续可站在/避让哪些 UI 区域，从而让移动、避让、展示位置与页面布局协调。  
但“理论上需要”不等于“现在值得新增桥接层”：当前已具备的输入（路由、用户活动、业务事件、PetLayer 自身 bounds/障碍避让）已经覆盖多数用户可感知行为；而 UI 几何当前只有极少白名单安全区域，且没有消费者。

### 2.2 具体可以实现的用户可感知功能（及是否必须依赖快照）

| 候选功能 | 用户可感知价值 | 是否必须依赖 `UIWorldSnapshot` | 当前可用替代/限制 |
|---|---|---|---|
| 桌宠识别当前页面可用活动空间（限制在 `.main` 内容区/避开侧栏） | 中低：桌宠更少跑到侧栏/边缘；但当前全视口漫游已可用且不遮挡主要操作 | **部分依赖**：需要 `contentArea`/`viewport`；但 `contentArea` 就是 `.main` 布局壳，且 8px 量化/裁剪，当前只有布局级信息 | 现有 `PetLayer.bounds()` 视口 bounds + 位置 clamp + 障碍避让已能约束；如要真正限制到 contentArea 还要改 PetLayer 位置/漫游策略（本阶段禁止，且需产品/行为设计） |
| 桌宠避免遮挡重要 UI 内容 | 中高（如果确实存在遮挡痛点） | **当前快照不足以完成**：永久排除交互控件/内容（`UIWorldPolicy.ts:33+`），白名单当前仅装饰 `.orb`；快照不含文本/交互/遮挡信息 | 现有 `PetLayer.refreshObstacles()` 每 200ms 读 `.ai-panel, #fab-dock` 避让（`PetLayer.vue:480-494`），且 `--z-pet:890` 低于 FAB 898/弹窗（`styles/tokens/scales.css:65-67`）；增加重要 UI 避让需要扩白名单标记/隐私评审 + Stage 9 位置执行，不是只读桥接层能解决 |
| 桌宠根据当前页面布局调整展示位置/初始位置 | 中低：避免初始位置落空；但用户拖动/位置记忆已存在 | **部分依赖**：需要 `contentArea`/`regions`；但当前无业务标记区域、布局基本单一 | 现有 `restorePosition/resetPosition/clampPosition`（`PetLayer.vue:432-472`）与 resize 处理已可用；自动按布局重定位会改变位置权威/用户预期，须产品与 Stage 9 执行规则 |
| 后续阶段 9：站在/攀爬安全区域、元素间移动、表面/路径图形 | 高（阶段 9 明确规划） | **强依赖**：需要真实安全表面/区域几何、SurfaceGraph/PathPlanner，且需要扩展标记/区域语义 | V2.1 将 `SurfaceGraph/PathPlanner/CollisionDetector` 与 `world.moveTo/climb` 归入阶段 9（`LIVING_PET_ARCHITECTURE_V2.md:988-992,1280-1289`）；届时才存在真实消费者与具体字段需求 |

### 2.3 仅凭当前能力已经能完成的能力

| 现有能力 | 可完成的用户可感知效果 | 源码/文档证据 |
|---|---|---|
| `RouteObserver` + 路由资格 | 按路由显示/隐藏/暂停桌宠，适配 `/login`、`/s/*`、`/m*` 等页面差异；行为可按路由模板区分 | `awareness/RouteObserver.ts`、`awareness/routeEligibility.ts:9-16`、`route:changed/page:*` 事件 |
| `ActivityObserver` | 用户 activity/idle/returned 驱动睡眠、唤醒、回应；无需几何即可感知用户是否在场 | `awareness/ActivityObserver.ts:12-24,410-481`（`user:activity/idle/returned`） |
| `BusinessBridge` | `ai-panel-opened`、`ai-jobs-changed`、任务执行成功/失败等事件驱动回应/低显露行为；已有 AI 面板事件信号 | `awareness/BusinessBridge.ts:49,66-72,197-198,242`；EventBus `platform/events/types.ts` |
| `PetBehaviorCoordinator`/`PetBehaviorPolicy` | 基于用户返回、AI 面板打开、任务事件生成受控低显露 `look` 等行为建议；已有冷却/频率/授权门禁 | `behavior/PetBehaviorPolicy.ts:3,228-242,279-362`、`PetBehaviorCoordinator.ts:240-292,343-375,767-771`、`PetLayer.vue:679-692` |
| `PetLayer` 自身 | 视口漫游、位置记忆、拖拽/抛掷、边界 clamp、避让 `.ai-panel/#fab-dock`、睡眠/互动/气泡边缘对齐 | `PetLayer.vue:376-549,679-705` |
| 既有 `Pet2D`/本地 AI 规则 | 动画、动作、气泡、本地行为与 AI 本地回退；默认关闭，不依赖几何 | `pet2d` 模块、`PetAIController` 现有链路（无几何字段） |

### 2.4 确实必须依赖 UIWorldSnapshot 的能力

只有“**真正的页面空间关系**”类能力必须依赖快照，例如：

- 知道实时内容区域/白名单安全区域的精确布局矩形与裁剪状态（目前仅 `.main` 与装饰 `.orb`）；
- 未来阶段 9 的 SurfaceGraph/PathPlanner/元素间移动；
- 未来如果产品批准“避让重要内容/按布局调整位置/站在安全表面”等行为，且需要跨越当前仅 `.ai-panel/#fab-dock` 的避让逻辑。

但上述能力目前**没有已批准的用户故事、消费者或执行通道**；阶段 9 才规划物理/路径执行（V2.1 §13），且其实现还需要 SurfaceGraph/PathPlanner/Adapter 命令与 PetLayer 执行权（ADR-08），不是单独加一个只读桥接层就能交付用户价值。

### 2.5 如果不实施阶段 8.3，当前产品缺少什么？

- **不会缺少任何当前已规划的用户可感知功能**：当前没有几何消费者；桌宠现有漫游、互动、避让 AI/FAB、路由/活动/业务事件驱动行为均不依赖快照。
- 只是不会提前建立“供未来消费者使用的桥/摘要/通知框架”；但这属于潜在基础设施，不是当前用户价值。阶段 9 真正需要时可以直接使用已有的 `PetRuntimeHost.world.getSnapshot()`/`UIWorldGeometryReadPort` 或按真实需求加最小接口，不会失去路径。

### 2.6 至少三个真实使用场景分析

| 场景 | 当前实现/替代 | 快照能否带来新增价值 | 结论 |
|---|---|---|---|
| **S1 识别当前页面可用活动空间** | `PetLayer.bounds()` 基于视口（`PetLayer.vue:376-383`）；`clampPosition`、resize 时 clamp；已有漫游与安全点选择（`:432-514`） | `contentArea` 可提供 `.main` 布局边界，但快照只有布局壳、8px 量化，且要改变 PetLayer 的移动策略/位置权威（本阶段禁止）；当前用户未反馈漫游越界痛点 | 当前已有近似能力；新增桥接层不改变用户可见行为，价值不成立 |
| **S2 避免遮挡重要 UI 内容** | `refreshObstacles` 每 200ms 查询 `.ai-panel, #fab-dock` 并绕开（`PetLayer.vue:480-549`）；`--z-pet:890` 低于 FAB/弹窗（`scales.css:65-67`）；`pointer-events:none` 不阻挡操作 | 当前快照白名单仅 `home-hero-orb` 装饰节点，且永久排除交互/敏感内容；无法识别“重要业务内容”并驱动避让；需扩标记/隐私评审 + Stage 9 位置执行 | 不是只读桥接层能实现的功能；当前已有 AI/FAB 避让与 z-index 兜底，暂无明确未满足痛点 |
| **S3 根据当前页面布局调整展示位置** | `restorePosition/resetPosition/clampPosition` 与 `storage wb-pet-position`（`PetLayer.vue:391-472`）；气泡按边缘切换对齐（`:554`） | `contentArea`/regions 可辅助选择位置，但需产品规则决定是否自动移动/是否覆盖用户拖动偏好，且须改 PetLayer 位置策略（ADR-08 要求最终权威仍属 PetLayer，阶段 9 才通过 Adapter 建议） | 只读桥接层本身不会改变展示位置；当前位置记忆/边界处理已满足基础需求 |
| **S4（未来阶段 9 预期）站在/移动于安全表面** | 尚未实现；当前只有本地地面漫游与 `.ai-panel/#fab-dock` 避让 | 强依赖快照与新增 SurfaceGraph/PathPlanner/Adapter 命令/PetLayer 执行钩子；需要真实业务安全区域标记与隐私评审 | 属于阶段 9 范围，当前 8.3 只读桥接层无法交付该能力，且提前建接口/缓存易与实际需求不匹配 |

---

## 3. A/B/C 对比

| 维度 | A. 只读几何消费者桥接层 | B. 增强 UIWorldObserver 白名单、隐私授权与区域管理 | C. 暂不新增阶段 8.3，保留现状待阶段 9 真实需求再接入 |
|---|---|---|---|
| **用户价值** | 低/间接：无现有消费者，当前仅装饰 `.orb` 可用；不改变任何用户可见行为；只是为未来预铺接口 | 中/潜在：可提供用户可见 `uiWorldGeometry` 说明/授权 UX、受控扩展白名单/区域管理；但当前 flag 默认关且仅 DEV 探针，无消费者，短期用户感知有限 | 中（保底）：不影响现有用户功能；保留阶段 9 按真实痛点直接接入的机会；避免无价值基础设施 |
| **架构复杂度** | 中：新增消费者端口/摘要/订阅/缓存/生命周期边界与文档契约；当前 Host 已暴露只读 `getSnapshot()`，再包一层无实际消费者 | 中高：涉及设置/consent 存储与 UI、标记治理/区域管理、权限/撤销与隐私审查流程；仍缺消费者闭环 | 最低：零新增代码/接口/模块；现有 8.2 能力保留 |
| **隐私风险** | 中：即使只读，新增摘要/通知/消费者仍扩大数据暴露面与需要审计的生命周期；若默认允许 `regions` 更增加敏感布局关联风险 | 中高：扩展白名单/区域管理/授权 UI 需重新验证永久排除、taint、排除优先级与敏感区域零读取；管理面本身可能产生信任与配置风险 | 最低：保持现有最小快照、2 个安全标记、默认关闭与严格排除，不增加采集/暴露面 |
| **生命周期复杂度** | 中高：消费者订阅/退订/缓存/通知必须与 R1 enabled 门控、路由/隐藏/pause/flag/dispose/旧回调隔离联动；无真实消费者难以验证价值与边界 | 中：现有 Observer 生命周期较完整；新增授权/区域管理与 UI 同步/清理、权限撤销/失效需要额外测试与状态治理 | 最低：沿用已验收的 R1 门控与清理，不新增生命周期面 |
| **测试成本** | 高：需新增 consumer 接口/摘要/订阅/泄漏/隐私/性能测试，且现有测试脚本仍在 `/tmp`、CI 不可复现；无真实消费者难以定义验收价值 | 高：consent UI/标记管理/权限/路由/隐私哨兵/性能/回归/UI 构建，需产品/隐私评审与测试基建支持 | 最低：现有 8.2-R1 84 核心 + 23 UI + 7.x/8.2 回归与 TS/build 继续作为基线，不增加新模块 |
| **对阶段 9 的帮助** | 低/不确定：阶段 9 真正需要的是 SurfaceGraph/PathPlanner/Adapter 命令/PetLayer 执行与真实区域语义；当前通用桥接接口很可能按假想需求设计，需返工；现有 `world.getSnapshot()` 已足够作为起点 | 中（条件性）：若阶段 9 确需更多业务标记/用户授权/区域管理，B 可为其铺路；但应由阶段 9 具体需求驱动，不在 8.3 预先展开 | 高（无阻塞）：阶段 9 可直接按具体 SurfaceGraph/PathPlanner 需求在现有 `UIWorldGeometryReadPort` 上做最小消费接入，避免抽象错配 |
| **是否存在过度设计** | **是**：没有真实消费者、没有已验证的用户场景需要桥接层；为不存在的需求建设通用框架 | **当前偏是**：在仅 `home-hero-orb` 装饰标记、flag 默认关闭且无消费者时，区域管理与授权 UX 缺业务闭环；除非产品明确要求先做用户透明/consent 才能开放 | **否**：保持最小架构，等真实阶段 9 需求出现再基于具体接口扩展 |

### 3.1 正式决策：方案 C（已采纳）

**正式采纳方案 C（2026-12-17）：阶段 8.3 暂不实施（`DEFERRED / NOT IMPLEMENTED`），不新增几何消费者桥接层，保留现有 `UIWorldObserver` 能力；等待阶段 9 出现明确需求后再接入（不代表已授权阶段 9 实施，需满足触发条件并获得人工批准）。**

理由：
1. **无法证明当前存在用户价值**：方案 A 没有消费者、没有当前产品功能依赖；现有 PetLayer/路由/ActivityObserver/BusinessBridge/Behavior 已覆盖上述三个真实场景的基础需求，新增桥接层不会带来可感知功能提升。
2. **快照当前不足以支撑有意义的消费者功能**：仅有 `.main` 布局壳与装饰 `.orb`、8px 量化、永久排除/白名单限制；真正的“避让重要 UI 内容/表面移动”需要扩展标记/区域语义及 Stage 9 执行机制，均超出 8.3 允许范围。
3. **最小架构原则**：Host 已暴露 `world: UIWorldObserver` 与 `UIWorldGeometryReadPort.getSnapshot()`；未来阶段 9 可在明确需求后直接使用/增补最小接口，现在新增桥接层是过度设计并增加生命周期/隐私/测试成本。
4. **阶段 9 边界不阻塞**：V2.1 §13 的阶段 9 本就负责 SurfaceGraph/PathPlanner/桌面物理行为接入；8.3 暂缓不会丢失架构能力，反而能让接口按真实场景收敛，避免先建通用框架再返工。
5. **方案 B 也不是当前必需**：若未来确实要让真实用户开启几何或供阶段 9 使用更多白名单区域，应先按 ADR-09 做产品/隐私评审，再把 consent/区域管理纳入对应阶段；无需求驱动时不提前建设。

**重新开启几何消费者设计的触发条件（须同时满足，并获得人工批准）**：
1. 出现无法由现有 `PetLayer`/`ActivityObserver`/`BusinessBridge` 解决的真实用户需求；
2. 有明确消费者和可验证用户价值；
3. 完成数据最小化、隐私和生命周期评审；
4. 获得人工批准。

> 说明：以上为重新开启设计评审的前置条件，不构成阶段 8.3 或阶段 9 的实施授权；满足条件后仍需另行提交设计/隐私/测试方案并获人工批准。

---

## 4. 数据流与职责边界（未来重新开启消费者设计时的最小约束；当前未授权）

> 当前正式采纳方案 C（DEFERRED / NOT IMPLEMENTED），以下内容仅作为未来满足 §3.1 触发条件并获人工批准时的约束，不预先实施。

| 问题 | 条件性约束（仅在真实消费者获批后适用） |
|---|---|
| 唯一消费者是谁 | **仅阶段 9 World Engine（只读几何/SurfaceGraph/PathPlanner 输入层）**；当前无消费者；不新增多消费者框架 |
| 为什么需要独立消费者 | 仅在阶段 9 需要把几何算法与 Observer 内部实现解耦、独立单测时；当前 Host 已有 `UIWorldGeometryReadPort.getSnapshot()`，不足以证明需要独立桥接模块 |
| 是否需要 EventBus | **否**：不新增几何 EventBus 事件/大载荷；保持既有 15 类事件；消费者按需读取快照或仅使用极窄内部只读回调（优先读取） |
| 是否需要缓存 | **否额外缓存**：Observer 已保存最新一份深冻结快照；消费者不得跨 `pageEpoch`/关闭/重开缓存旧快照或 DOM 引用；阶段 9 若需要规划缓存必须在阶段 9 设计内定义失效条件 |
| 是否需要新 FeatureFlag | 桥接层本身**否**；沿用 `uiWorldGeometry`（默认 false，`FeatureFlags.ts:18-26`）作为几何采集开关；若未来加入物理/world 行为，另建独立默认关闭开关（ADR-09），不自动开启、不改 v1 持久化结构 |
| 是否允许多个消费者 | **否**：先限制单消费者，避免接口泛化与权限扩散；如需多消费者另行架构/隐私评审 |
| 快照是否允许 AI/Behavior/PetLayer 读取 | **AI：否**（不得进 `PetContext`/`/api/pet/think`，需独立架构/隐私/Go 评审）；**Behavior：否**（保持现有纯事件/策略语义，不隐式接入几何）；**PetLayer：否直接读取**（阶段 9 也只能通过 Adapter 受控命令/建议，PetLayer 保留最终位置/物理权威，ADR-08） |

### 4.1 最小数据流（正式方案 C 下保持不变；未来阶段 9 仅作条件路径示例，当前未授权）

```text
当前（C，既有 8.2-R1，无消费）：
PetLayer settings.enabled 变化
  → PetLayerAdapter.notifyEnabledChange(boolean)
  → PetRuntimeHost.applyAdapter → world.sync()
  → UIWorldObserver（门控：uiWorldGeometry && Runtime running && Adapter.enabled
      && 路由允许 && pageActive && !hidden；100ms 事件驱动合并）
  → 仅内存最新冻结 UIWorldSnapshot
  → PetRuntimeHost.world（UIWorldGeometryReadPort.getSnapshot()）
  → （当前无生产消费者；仅 App.vue DEV probe 可读，生产剥离）

未来阶段 9（仅在明确需求 + 设计/隐私/测试批准后，不预先建设）：
UIWorldObserver 快照 → 阶段 9 World Engine 只读读取（按需拉取/revision 判断）
  → 纯数据 SurfaceGraph/PathPlan 建议
  → Adapter 受控命令（如 world.moveTo/climb，需单独设计批准）
  → PetLayer 最终校验/执行位置/物理/边界/用户优先权
不经过 EventBus 几何大载荷、不新增通用桥接框架、不直接写 pos
```

---

## 5. 隐私边界

- **采集范围不扩大**：保持 `/` whitelist（当前仅 `home-hero-orb`）、`/file` `/todo` layout-only、`/login`、`/s/*`、`/m*`、`/inbox`、`/admin`、`/jobs`、`/runs`、`/runs/:id` 及未知路由 disabled（`UIWorldPolicy.ts:170-186`）；仅两处安全标记（`DefaultLayout.vue:279`、`HomeView.vue:308`）。
- **永久排除优先**：输入/编辑/交互控件、密码、聊天正文/输入、文件内容/预览/iframe、收件箱/审计、管理/账号、Pipeline 内部、弹层/抽屉/Popover/Pet 浮层、敏感业务区域不读文本/aria/title/输入值/业务属性、不测几何；排除/taint 不能被白名单覆盖（`UIWorldPolicy.ts:32+,188-219`；ADR-06）。
- **快照纯数据最小化**：当前 `UIWorldSnapshot` 仅 `schemaVersion/revision/pageEpoch/capturedAt/viewport/contentArea/contentScrollMoved/regions`，深冻结、无 DOM/Element/DOMRect/文本/URL/params/滚动历史；不持久化、不写日志/console/遥测、不发网络请求、不进入 AI/Behavior（`UIWorldSnapshot.ts:14-63`、`UIWorldObserver.ts`）。
- **默认关闭与授权**：`uiWorldGeometry` 默认 false（`FeatureFlags.ts:18-26`）；当前仅 DEV 探针/local storage 控制，真实用户启用前按 ADR-09 需明确数据范围/开关说明/撤销入口（`LIVING_PET_ARCHITECTURE_V2.md:1609-1616`）。
- **不改业务 DOM/不截屏**：Observer 只读测量；不写 style/class/属性/文本/滚动；不复制敏感内容；不处理 iframe/富文本/弹层内部；不新增 DOM 标记（本阶段严格限制）。
- **事件/接口暴露最小**：不新增几何 EventBus 事件；未来若开消费者，优先只读端口拉取，避免大载荷/订阅扩散；不默认向 AI 提供任何几何摘要；任何摘要/新字段扩展必须重新隐私评审/敏感哨兵测试。

---

## 6. 生命周期边界

沿用阶段 8.2-R1 已验收门控，不退化：

- **关闭桌宠**：`PetLayer.vue:1324-1328` 同步 watcher → `PetLayerAdapter.notifyEnabledChange` → `PetRuntimeHost.ts:150-153` `world.sync()` → 门控失败 `UIWorldObserver.ts:507-519` `teardownAll()` 立即取消 timer、断 RO/IO、移除 scroll/resize/visibility/EventBus 订阅、清空快照/DOM 引用/`eventRoutePath`；`getSnapshot():202-207` 返回 null。
- **页面隐藏/路由 disabled/页面停用/Runtime pause/FeatureFlag 关闭/Runtime dispose**：不得保留采集或向消费者暴露旧快照；消费者必须响应 null/inactive 并丢弃旧状态。
- **旧回调隔离**：`gateEpoch`（EventBus/visibility，`UIWorldObserver.ts:364-370,523-530`）与 `observationGeneration`（RO/IO/scroll/resize/timer，`:554-560,678-679,698-702,782-835`）保证关闭/即时重开/快速切换/路由+pause+flag+enabled 同时变化后旧回调不能写快照或重启采集。
- **无轮询/无持续扫描**：保持事件驱动 100ms 合并与现有监听；不新增 setInterval/持续 rAF/全局 MutationObserver；若未来有消费者也不得绕过 Observer 自行采集 DOM。
- **销毁清理**：Host/App unmount/Adapter dispose 清理全部订阅/观察器/监听/timer/快照/DOM 引用；无残留；未来消费者若加入必须有显式注册/注销/幂等清理，并受 Host 销毁生命周期管理。
- **无新业务修改**：本次决策不改动上述代码/生命周期；8.3 若实施任何新节点，需重新跑全量生命周期/泄漏回归。

---

## 7. 测试门槛

### 7.1 当前正式方案 C 的门槛（已有，不新增）

保持阶段 8.2-R1 已验收基线并作为后续变更闸门：
- R1 核心 84/84、R1 无头 Chrome 前端 App UI 23/23（业务 API mock，明确非真实后端端到端）；
- 阶段 7.1（50/50、14/14）、7.2（83/83、29/29）、7.3（91/91、20/20）、8.2（58/58、18/18）回归全通过；
- `npx vue-tsc --noEmit`、UI Token 门禁、`pnpm build` 通过；
- 不删除/弱化既有测试；保留既有 4 项 UNKNOWN/风险（真实后端/人工浏览器未执行、EventBus/visibility 旧闭包直接调用测试缺口、`/tmp` 脚本 CI 不可复现、可选 enabled getter 默认值及 observe 异常分支）。

### 7.2 若未来重开方案 A/B，必须新增的最低门槛

| 类别 | 门槛 |
|---|---|
| 默认关闭/零开销 | 消费者/新授权关闭时 0 回调、0 订阅、0 观察器/监听/timer/快照、0 新 DOM 读取；不自动开启任何 flag |
| 双开关/门控 | `settings.enabled × uiWorldGeometry` 四组合；关闭桌宠立即停止采集与消费者读取；隐藏/路由禁用/pause/flag 关闭不采集；重开不自动开 flag |
| 生命周期/泄漏 | 消费者注册/注销/重复订阅/销毁/重装/App unmount 后 0 订阅/回调/监听/timer/快照；旧回调隔离（关闭即重开、快速多次开关、组合竞态）；建议补齐 EventBus/visibility 旧闭包重开后直接调用测试 |
| 快照/摘要正确性 | 快照深冻结不可变、字段白名单/纯数据；摘要纯数据、无共享可变引用、null/empty 边界、pageEpoch/revision 语义明确 |
| 隐私隔离 | 永久排除零读取/零测量/零输出；无 DOM 修改；无 localStorage/网络/console/telemetry/AI/Behavior/PetContext 几何；敏感哨兵断言；不扩大白名单/路由/标记（除非单独批准） |
| 性能 | 保持 100ms 合并/32 区域上限/无布局抖动；如加摘要/消费者需 benchmark 并标定预算（不凭感觉假设） |
| 测试真实性与基建 | 核心使用假观察器/定时器需明确标注；UI 测试必须注明真实浏览器+API mock 边界；不得把 mock 结果当真实后端端到端；如要求 CI 可复现，需先决策测试入仓/依赖批准 |
| 人工审查 | 设计/隐私/架构评审通过；任何 AI/Behavior/PetLayer 位置/物理接入需独立审查（不得隐式进入） |

---

## 8. 暂不实施的能力

以下能力在本次决策下**明确暂不实施/不建设**：

- 不新增阶段 8.3 只读几何消费者桥接层/消费者端口/环境摘要/订阅/缓存模块；
- 不接入任何真实几何消费者（World Engine/Behavior/AI/PetLayer 均不接入）；
- 不修改 `UIWorldObserver` 白名单/路由/标记/快照字段/采集范围，不新增 DOM 标记；
- 不实现用户可见 opt-in/consent UI、区域管理/授权后台（若未来产品需要按 D/方案 B 单独评审）；
- 不实现 Stage 9 的 `SurfaceGraph/PathPlanner/CollisionDetector`、`world.moveTo/climb`、PetLayer 世界移动/位置物理改动、Adapter 命令扩展；
- 不修改 `Pet2D`/素材、不新增 3D/Overlay/copy 标记/renderer；
- 不接入真实 AI/`/api/pet/think`/Go/SQLite/API；不改 FeatureFlag 默认值/持久化结构；不改现有 15 类 EventBus 事件。

---

## 9. 后续阶段依赖关系

| 阶段/事项 | 当前状态 | 依赖/衔接 |
|---|---|---|
| 阶段 6 行为 AI 基础 | Mock 基线完成；真实 `/api/pet/think` 未实施 | 与本次决策无关；保持现有 6 行为链路；不向 AI 输入几何 |
| 阶段 7 Runtime/EventBus/Route/Adapter | 已完成并回归通过 | 提供 Host/Adapter/EventBus 基础；本决策不改变 |
| 阶段 8 UI 世界几何（8.1 设计、8.2 实现、8.2-R1 门控） | **正式验收通过** | 当前只读 Observer/快照/只读端口保留；无消费者；保留 4 项 UNKNOWN/风险 |
| 阶段 8.3（本决策） | **DEFERRED / NOT IMPLEMENTED（正式采纳方案 C）** | 暂不实施，不得标记为开发完成；不新增几何消费者桥接层/模块/事件/FeatureFlag；现有 `UIWorldObserver` 与 `world.getSnapshot()`（`UIWorldGeometryReadPort`）保留、不删除、不扩大能力；重新开启须同时满足 §3.1 四个触发条件并获人工批准 |
| 阶段 9 接入几何的物理行为 | 未实施、未授权（V2.1 §13 规划） | 阶段 9 是未来可能消费几何快照的阶段，但**不代表已经授权阶段 9 实施**；进入阶段 9 需另行人工批准/设计评审；前置 6+7+8 完成、SurfaceGraph/PathPlanner 只读基础、独立世界模式开关默认关；届时按真实需求决定是否消费现有 `world.getSnapshot()`、是否扩展区域标记/字段、以及 Adapter 受控命令；PetLayer 仍唯一物理/位置权威、失败回退 `worldMode='floor'`（`LIVING_PET_ARCHITECTURE_V2.md:1280-1289,1595-1605`） |
| 阶段 10/11/12/13/14+ | 各自按 V2.1 路线独立前置 | 阶段 13 Overlay 使用世界几何须独立评审与 consent（ADR-07/09）；聊天/建议/任务/关怀不因本决策获得额外几何输入 |
| 测试基建/架构收敛 | `/tmp` 测试未入 CI；V2.1 §9 原草案与 8.1/8.2 最小模型存在差异 | 建议在下次涉及几何/阶段 9 时同步决议测试入仓与架构文档修订；不阻塞当前 C 决策 |

---

## 10. 正式决策（已固化）

1. **正式采纳方案 C**：阶段 8.3 状态 = `DEFERRED / NOT IMPLEMENTED`（暂缓 / 未实施），不得标记为开发完成；不创建只读几何消费者桥接层、不新增模块/事件/FeatureFlag、不扩展白名单/区域管理/授权 UI。
2. **保留现有能力**：已验收的 `UIWorldObserver`、冻结 `UIWorldSnapshot` 与 `world.getSnapshot()`（`UIWorldGeometryReadPort`）保留，不删除、不扩大能力。
3. **阶段 9 关系**：阶段 9 是未来可能消费几何快照的阶段，但**不代表已经授权阶段 9 实施**；不进入阶段 9，进入前需另行人工批准与设计/隐私/测试评审。
4. **重新开启几何消费者设计的触发条件（须同时满足并获人工批准）**：
   - 出现无法由现有 `PetLayer`/`ActivityObserver`/`BusinessBridge` 解决的真实用户需求；
   - 有明确消费者和可验证用户价值；
   - 完成数据最小化、隐私和生命周期评审；
   - 获得人工批准。
5. **方案 A/B 状态**：当前均不实施（A 缺乏真实消费者与用户价值，属过度设计；B 缺少业务闭环与真实用户启用需求）；若未来满足上述触发条件，必须按本报告第 7.2 节门槛先补齐设计、隐私、生命周期与测试审批，**本次不实施**。
6. **未来若重开方案 A 时的边界约束**（仅条件性约束，当前未授权）：唯一消费者仅阶段 9 World Engine；不新增 EventBus 几何事件；不额外缓存；不新增桥接专用 FeatureFlag（沿用 `uiWorldGeometry` 默认 false；未来物理行为开关另建且默认关闭）；不允许多消费者；AI/Behavior/PetLayer 均不直接读取快照（PetLayer 未来仅经 Adapter 受控命令，保留最终权威）。

本次仅更新文档：`frontend/src/pet2d/docs/STAGE8_3_ARCHITECTURE_DECISION.md`（正式决策固化）、`frontend/src/pet2d/docs/STAGE8_3_DESIGN_PREP_REPORT.md`（同步标注历史记录与阶段路线状态）以及阶段 8.2 报告中的阶段 8.3 状态引用（`STAGE8_2_IMPLEMENTATION_REPORT.md`、`STAGE8_2_GATE_AUDIT_REPORT.md`、`STAGE8_2_R1_FIX_REPORT.md`）；未修改业务代码、测试代码、配置、依赖、`LIVING_PET_ARCHITECTURE_V2.md` 既有架构决策或 UIWorldObserver；未提交、未推送、未部署；已停止，等待人工审核。
