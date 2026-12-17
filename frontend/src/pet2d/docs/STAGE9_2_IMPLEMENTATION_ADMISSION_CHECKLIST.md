# 阶段 9.2 实施准入清单（T2 / B-lite 最小自主移动）

> 日期：2026-12-17  
> 仓库根目录：`/data/workspace/tmp/workbench`  
> 文档性质：**实施前准入审查清单，仅梳理范围/契约/开关/测试/回滚/验收；不修改任何代码、测试、配置、依赖、FeatureFlag 或建表/建模块**。  
> 依据：`frontend/src/pet2d/docs/STAGE9_1_DESIGN_REPORT.md`（含 §14 补充审查）、`STAGE9_FEASIBILITY_REPORT.md`、`STAGE8_3_ARCHITECTURE_DECISION.md`、`docs/LIVING_PET_ARCHITECTURE_V2.md`（ADR-06/07/08/09/10）及当前实际源码。  
> **本清单不是实施授权。** 在所有准入项获人工审批并明确授权前，阶段 9.2 保持“可进入实施审批、尚未授权实施”状态。**最终准入决策补充见 §10，最后一次补充审查及 9.2A / 9.2B 分阶段准入见 §11（以 §11 为准）**。

---

## 1. 当前正式状态与准入结论

| 阶段/事项 | 正式状态 | 本次处理 |
|---|---|---|
| 阶段 8.3（只读几何消费者桥接） | **DEFERRED / NOT IMPLEMENTED**（正式方案 C） | 维持不变；不新增通用桥接层，不修改 8.3 正式决策 |
| 阶段 9.1（T2 / B-lite 详细设计） | **设计审查通过** | 作为唯一实施设计依据；范围/契约以 `STAGE9_1_DESIGN_REPORT.md`（含 §14）为准 |
| 阶段 9.2（T2 最小自主移动实施） | **可以进入实施审批，尚未授权实施** | 本清单默认 **NO-GO（未准入）**；仅完成梳理，不写代码 |
| 3D 桌宠 | 已删除，继续保持删除状态 | 不恢复 `frontend/src/assets/pet/pet.glb`、旧引擎/脚本或任何 3D 依赖/渲染 |
| 本任务实际改动 | 仅新增本准入清单文档 | 未修改业务代码、测试、配置、依赖、已有设计/架构文档 |

**准入总闸门**：下列 A–G 项全部勾选并经人工签署后，才可书面授权阶段 9.2 实施；任一项未通过即保持 NO-GO，不得“边设计边改代码”。

| 闸门 | 内容 | 当前状态 |
|---|---|---|
| A | 范围锁定（仅 T2/B-lite，排除 §2.3 非目标） | `[ ]` 待确认 |
| B | 实施文件范围锁定（§3） | `[ ]` 待确认 |
| C | 接口契约锁定（§4） | `[ ]` 待确认 |
| D | FeatureFlag / consent 批准（§5） | `[ ]` 待确认（关键阻塞项） |
| E | 测试方案与测试基建/CI 决策（§6） | `[ ]` 待确认 |
| F | 回滚条件与操作预案（§7） | `[ ]` 待确认 |
| G | 验收标准与人工授权签署（§8） | `[ ]` 待确认 |

---

## 2. 实施目标与范围锁定

### 2.1 实施目标（仅 T2 / B-lite）

只在阶段 9.2 实施以下最小闭环：

```text
现有 UIWorldSnapshot.contentArea
  → Provider 生成单个受限目标移动建议
  → PetLayer 独立只读 Consumer Port（Host 单槽 Provider）
  → PetLayer 最终校验（用户门卫/bounds/obstacles/contentArea/版本/时间）
  → 复用现有 startWalk()/loop()/arrived()
  → 到达/失效后回退现有 floor（safeTarget/本地调度）
```

必须保持：

- PetLayer 仍是唯一位置/物理/交互/动画权威；Pet2D 仅渲染。
- 单一调度器（PetLayer 现有 `scheduleNext()`/`loop()`），不新增 rAF/timer/轮询。
- 仅替换现有本地 walk 分支的目标选择；不改变现有 AI/Behavior 意图优先级、概率和语义。
- 用户交互（拖动/菜单/睡眠/关闭漫游/隐藏/关闭桌宠）优先级不变。
- `worldMode='floor'` 现有行为作为无条件回退基线。
- 只在常规 viewport CSS px 布局下工作；显式排除无法由当前源码证明一致的 zoom/transform 场景。

### 2.2 用户可见范围

- 仅在现有 FeatureFlag/设置允许且页面 `UIWorldObserver` R1 条件满足时，桌宠在一次本地随机 walk 决策中选择一个位于当前 `contentArea` 内的安全目标点并移动到达；用户可随时打断。
- **不新增** 用户界面以外的页面标记、文案区域、菜单、3D 元素、Overlay、后端调用或网络请求。
- 若获批新增 consent/开关 UI，仅限现有设置面板内一个独立开关与必要说明（见 §5）。

### 2.3 明确非目标 / 禁止扩大范围

- 不做 `SurfaceGraph`、`PathPlanner`、`CollisionDetector`、多表面连接、攀爬/跳跃/跨表面移动。
- 不做复杂页面语义识别、卡片/业务内容识别、滚动元素表面锚定。
- 不做 Modal/Drawer/Popover/Toast/iframe 避让；不读取/不输出敏感内容或排除区 bbox。
- 不接入 AI/`PetBehaviorCoordinator`/`Pet2D` 的几何输入或世界决策；不扩展 `PetIntent` 坐标；不新增 `PetHostCommand`/命令总线/多消费者接口。
- 不新增/修改 `UIWorldObserver` 白名单、路由策略、采集字段、快照 schema、DOM 标记、`MutationObserver`、`visualViewport` 或轮询/持续 rAF。
- 不修改 `Pet2D`、素材、物理/重力/拖拽算法、PetLayer 边界/位置记忆语义。
- 不接 Go/SQLite/AI API/后端审计/数据库；不新增依赖；不恢复 3D；不改 `docs/LIVING_PET_ARCHITECTURE_V2.md` 或阶段 8.3 决策。
- 不支持 pinch zoom / CSS transform / 祖先变换 / 跨路由复杂布局；这些为 UNKNOWN 并排除出 T2。

---

## 3. 实施文件范围（仅准入后允许；当前不得修改）

> 以下为“若 9.2 获批实施”时的**允许文件白名单**；当前任务不修改任何代码。任何未列入白名单的业务文件改动均视为越界，需停止并重新审批。

### 3.1 允许新增/修改的实现文件

| 文件 | 动作 | 允许修改内容 | 限制 |
|---|---|---|---|
| `frontend/src/living-pet/world/UIWorldMoveSuggestion.ts` | **新增**（唯一新增业务文件；位于现有目录，不新目录） | 纯类型/单槽 Provider 注册、Provider 工厂（只读 `getSnapshot` + `isSourceEnabled` 注入、纯目标生成与 `validateSuggestion`）、只读 `createUIWorldMoveConsumer()` Port | 不依赖 `PetRuntimeHost`/`PetLayer`/`UIWorldObserver` 运行时/DOM/Vue；不新增 timer/rAF/缓存/存储/EventBus；不扩为命令总线/多消费者 |
| `frontend/src/living-pet/runtime/PetRuntimeHost.ts` | 修改 | 创建并注册唯一 `UIWorldMoveSuggestionProvider`（注入 `world.getSnapshot()` 只读闭包与 feature 开关只读检查）、Host 替换/销毁时 identity-safe 注销/清理（WeakMap cleanup） | 不改变 PetRuntime 生命周期语义；不向 PetLayer 传递 Host/World；不新增调度/轮询 |
| `frontend/src/components/pet/PetLayer.vue` | 修改（范围受限） | 创建/销毁只读 Consumer Port；在现有 `scheduleNext()` 本地 walk 分支消费建议；`activeWorldMove` 单槽/`targetOwner` 不变量；执行前/执行中重校验；按 §9.1 §14 的取消/回退/用户优先权钩子；`reducedMotion` 动态变化监听/清理；若获批，现有设置面板内增加独立开关/说明 UI | 不改物理/位置/拖拽/边界/交互动画算法；不引入第二调度器/第二位置控制者；不 import `PetRuntimeHost`/`UIWorldObserver` 直接读快照；不改 Pet2D/素材/AI/Behavior 语义；所有写/清 `pos.target` 路径维护唯一目标所有者 |
| `frontend/src/living-pet/runtime/FeatureFlags.ts` | **条件允许**（仅当新独立开关获批） | 增加新移动开关 key 的默认 false 映射/读取/持久化兼容（保持 v1 结构或按审批迁移方案）；不改变既有 4 个 flag 默认值与语义 | 未获批新 flag 时**禁止修改**；不自动开启 `uiWorldGeometry`；不改存储 key/结构；关闭/开启桌宠不得修改 flag |
| `frontend/src/platform/events/types.ts` | **条件允许**（仅当新独立开关获批） | 在 `PET_FEATURE_KEYS`/类型联合中增加新移动开关 key | 不新增 EventBus 事件类型/载荷；不改既有事件语义；未获批时禁止修改 |

> 说明：如果审批决定**不新增独立 FeatureFlag**，则 §5 不通过，阶段 9.2 不得实施（不得复用 `uiWorldGeometry` 隐式开启移动）。因此 `FeatureFlags.ts`/`platform/events/types.ts` 的“条件允许”是硬约束，不是可选项。

### 3.2 文档与测试文件范围

| 文件 | 动作 | 限制 |
|---|---|---|
| `frontend/src/pet2d/docs/STAGE9_2_IMPLEMENTATION_REPORT.md` | 新增（实施阶段交付报告） | 记录改动文件、测试结果、构建结果、隐私/回退/UNKNOWN，不夸大 mock/浏览器测试边界 |
| `CHANGELOG.md` | 可选文档更新（按项目惯例，实施完成后追加条目） | 不改版本号/依赖；不清理其他条目；如准入要求最小改动可后置 |
| 测试文件（位置与是否入仓需 §6 先决定） | 新增 9.2 专项测试脚本 | 默认沿用现有本机测试方式时使用 `/tmp/pet9_2_core_test.js`、`/tmp/run_pet9_2_core_test.py`、`/tmp/test_pet9_2_ui.py`（仅本机，CI 不可复现）；若要求测试入仓/CI，须先批准测试目录、脚本与依赖方案，不得自行新增依赖/目录。既有 7.x/8.x 测试不得删除或弱化；如新增 FeatureFlag 导致既有 flags 断言必须同步，需保留原语义并单独评审 |

### 3.3 明确禁止修改的文件/范围

- `frontend/src/living-pet/world/UIWorldObserver.ts`、`UIWorldSnapshot.ts`、`UIWorldPolicy.ts`、`UIWorldRegion.ts`（不扩采集/字段/策略/快照 schema）。
- `frontend/src/living-pet/adapter/`（方案 B 不修改 `PetLayerAdapter`/`types.ts`/`registry.ts`）。
- `Pet2D.vue`、`frontend/src/pet2d/assets/**`、`frontend/src/pet2d/behavior/**`、`frontend/src/pet2d/ai/**`、`frontend/src/pet2d/core/**`。
- `frontend/src/living-pet/awareness/**`、`behavior/**`（Route/Activity/Business/Behavior 语义与接口不变）。
- Go 后端、`internal/server/**`、SQLite/数据库/API、`frontend/package.json`、`pnpm-lock.yaml`、构建/Token 配置。
- `docs/LIVING_PET_ARCHITECTURE_V2.md`、`frontend/src/pet2d/docs/STAGE8_3_ARCHITECTURE_DECISION.md`、`STAGE9_1_DESIGN_REPORT.md`（若需修订设计另走评审）。
- 3D/GLB/旧引擎：`frontend/src/assets/pet/pet.glb` 保持删除，不恢复、不引入 3D 依赖或渲染器。

---

## 4. 接口契约锁定（实现前必须冻结）

以 `STAGE9_1_DESIGN_REPORT.md` §14 为准；9.2 实现不得自行加宽/改变语义。关键契约：

### 4.1 已有边界（不得修改）

- `UIWorldGeometryReadPort.getSnapshot(): UIWorldSnapshot | null`（`UIWorldSnapshot.ts:25-28`）是唯一几何只读入口；Provider 由 Host 注入 `getSnapshot: () => world.getSnapshot()`。
- `UIWorldSnapshot` 字段/语义不变（`schemaVersion/revision/pageEpoch/capturedAt/viewport/contentArea/contentScrollMoved/regions`；T2 不使用 `regions`、不扩字段）。
- `PetLayer.bounds()`、`startWalk()`、`loop()`、`arrived()`、`obstacles/intersects/nudgeOutOfObstacles` 现有语义不变；PetLayer 仍是唯一写 `pos` 的模块。
- `PetLayerAdapter` 与 EventBus 既有接口不变；不新增 Adapter 命令方法、不新增 EventBus 几何事件。

### 4.2 极窄新增契约（建议名前缀可随审批确认，但语义必须一致）

| 契约 | 必须包含 | 禁止/约束 |
|---|---|---|
| `UIWorldMoveSuggestion` | `schemaVersion:1`、`kind:'single-target'`、`target {x,y}`（宠物左上角，viewport CSS px）、`sourcePageEpoch`、`sourceRevision`、`sourceCapturedAt`、`createdAt`、`expiresAt` | 无 DOM/Element/DOMRect/文本/业务属性/脚本/路径段/多目标；深冻结纯数据；不持久化/不日志/不进 EventBus/AI/Behavior/Pet2D |
| `UIWorldMoveValidationRequest` / `Result` | `mode:'start'\|'move'\|'revalidate'`、`now`、`petWidth`、`petHeight`、`padding`、`acceptedRevision?`；成功返回 `{ok:true, revision, pageEpoch, capturedAt, revalidated}`；失败返回 `reason`（`no-provider/provider-error/feature-disabled/invalid-suggestion/page-epoch-changed/suggestion-expired/snapshot-unavailable/snapshot-stale/target-outside-content-area/invalid-request`） | 不返回值对象/DOM/文本；不写位置；版本/时间/内容区规则按 §9.1 §14.2：`pageEpoch` 变化硬取消；`revision` 变化重新校验，目标仍有效可继续并更新基线；`capturedAt` 每次校验均须在有效期；建议不得存活超过快照有效期 |
| `UIWorldMoveSuggestionProvider` | 工厂注入 `getSnapshot` 只读闭包、`isSourceEnabled` 只读检查、`maxSnapshotAgeMs`、`suggestionTtlMs`、可选 `random`；暴露 `takeSuggestion`、`validateSuggestion` | 无状态/无 timer/rAF/无 DOM/无位置写；source 开关关闭时不得读取快照/生成目标；异常隔离 |
| 单槽注册 | `registerUIWorldMoveSuggestionProvider(provider)` 返回 `{ok, reason?, unregister}`；identity+generation 保护；无效注册不覆盖已有有效 Provider；旧 Host 清理不误删新 Provider | 禁止多 Provider/订阅列表/通用命令总线/`PetHostCommand`；注册失败不抛 UI、不重试 timer |
| 只读 Consumer Port | `createUIWorldMoveConsumer()` 返回 `{takeSuggestion, validateSuggestion, dispose}`；调用时解析当前 Provider；异常转 `null`/`provider-error`；`dispose` 后永久 no-op | PetLayer 不得 import `PetRuntimeHost`/`UIWorldObserver`/FeatureFlags/Host；不持有 Provider 引用；Port 不提供写/订阅/调度；不注销 Host Provider |
| Host 生命周期 | Host 创建/注册 Provider；替换旧 Host/`destroyPetRuntimeHost` 时注销并清理 WeakMap；清理先于/同序列于 runtime/world dispose；注册失败降级为无 Provider（floor 行为） | 不改变 PetRuntime 既有生命周期语义；不重建 Runtime；不新增 EventBus 事件 |

### 4.3 行为与坐标合同

- **单一目标所有者**：`targetOwner: 'none'|'floor'|'world'`；`pos.target !== null` 当且仅当 owner != none；`activeWorldMove` 仅在 world moving 存在；任何失效先 `cancelWorldMove` 清旧目标再回退 floor/idle；用户拖动最高优先。
- **坐标**：viewport/client CSS px、宠物左上角锚点、完整矩形 `[x,x+PET_W]×[y,y+PET_H]`；`contentArea` 只使用 8px 量化矩形；有效 padding ≥ `max(request.padding, UIWORLD_QUANTIZE_STEP+2)`（≥10px）；不读原始未量化 DOM；pinch zoom/CSS transform 不支持并显式回退/UNKNOWN。
- **目标校验**：当前 contentArea 完整包含、PetLayer bounds、不与现有 `.ai-panel/#fab-dock` obstacles 相交、快照新鲜/`pageEpoch`/`revision` 重校验/未过期、用户门卫 `enabled/roam/!reducedMotion/hostVisible/!hidden/!dragging/!menuOpen/!busy/state=idle/!pos.target`；失败不调用 `startWalk`、不写 `pos`、不强制移动。
- **无第二调度器/位置控制者**：Provider/Host/Port 不建 rAF/timer、不写 `pos`、不调 `startWalk`；PetLayer 唯一调度与执行。

---

## 5. FeatureFlag / consent 准入（关键阻塞项）

### 5.1 必须获得的决策（当前未批准）

| 决策项 | 建议/要求 | 未批准后果 |
|---|---|---|
| 新独立移动开关 key | 建议新 key（候选：`uiWorldMove`，最终名称审批确认）；默认 `false`；与 `uiWorldGeometry` 独立 | 不批准则阶段 9.2 **不得实施**（不得复用 `uiWorldGeometry` 隐式驱动移动） |
| 持久化结构 | 保持既有 `wb-pet-feature-flags` v1 兼容（`FeatureFlags.ts:7-26`）；新增 key 读取默认 false；既有 4 flag 默认值与存储语义不变；旧数据缺新 key 必须回退 false；版本/结构若需变更必须另行审批 | 无兼容方案则不得改持久化结构/不得实施 |
| 双重开关条件 | 移动建议生效需同时满足：`settings.enabled=true`、`settings.roam=true`、`!reducedMotion`、`uiWorldGeometry=true`、**新移动开关=true**、当前路由/页面/Runtime/Gate 满足；任一关闭立即停止建议/取消当前世界目标并回退 floor | 任一开关语义混用导致默认开启风险 |
| 用户可见 consent/说明 | 需产品/隐私确认是否在现有设置面板提供独立开关 + 简短说明（范围：仅在当前页面内容区域内选择单目标，不读文本/表单/业务数据，不新增采集/不联网/不进 AI；默认关闭、可随时关闭；关闭立即取消世界目标）；说明文案/入口需审批 | 若要求用户可见但未批准文案/入口，准入不通过；若仅内部测试开关也须明确审批默认关闭与不可默认启用 |
| 关闭桌宠/开启桌宠对开关影响 | **不得修改任何 FeatureFlag**；关闭桌宠只停观察/移动；重新开启不自动开启新开关/不自动开启 `uiWorldGeometry`；两开关持久化值各自独立 | 违反则直接回滚/验收 FAIL |
| 开关关闭时资源/隐私 | Provider 先检查 `isSourceEnabled`（新开关 && `uiWorldGeometry`）；关闭时不调用 `getSnapshot`/不生成建议/不建 timer/rAF/DOM/监听/网络/存储；已有世界目标在校验失败 `feature-disabled` 时立即取消回退 floor；`Consumer Port` 可做无副作用 no-op/flag 查询（验收要求零敏感访问/零资源，而非以无意义计数替代） | 关闭状态仍有采集/移动/残留资源则 FAIL |
| 测试/验证方式 | 可用测试注入 FeatureFlags 存储/设置状态；不得为测试在 UI 默认开启或写入生产存储；浏览器 UI 测试业务 API 为 mock 需明确标注边界；不得新增依赖/目录未经批准 | 测试不可复现或污染用户设置则不可验收 |

### 5.2 现有实现事实（供审批核对）

- 现有 flags：`activity/businessEvents/behaviorPolicy/uiWorldGeometry` 均默认 `false`（`FeatureFlags.ts:18-26`）；`wb-pet-feature-flags` v1 独立于 `wb-pet-settings`（`:7-8,127-159`）。
- 当前 `PetLayer` 设置面板仅有 `enabled/roam/aiEnabled/muted`（`PetLayer.vue:1579-1612`），尚无移动开关/consent UI；若新增 UI 仅限此设置面板/已批准入口，不新建页面或菜单。
- 新开关的 `isSourceEnabled` 只读闭包由 Host 注入 Provider（读取 `features.getFlag('uiWorldGeometry') && features.getFlag(newFlag)`），PetLayer 不直接依赖 FeatureFlags/Host；关闭 flag 后在下一帧 `validateSuggestion` 返回 `feature-disabled` 取消世界目标（无新订阅/无第二调度器）。

---

## 6. 测试方案与准入要求

### 6.1 测试基建先决决策（实施前必须明确）

当前测试脚本主要存于 `/tmp`（如阶段 8.2-R1 核心/UI 脚本），CI 不可复现（阶段 8.2 保留风险）。阶段 9.2 准入需明确：

| 选项 | 说明 | 准入要求 |
|---|---|---|
| 方案 T-A：沿用 `/tmp` 本机脚本 | 新增 `/tmp/pet9_2_core_test.js`、`/tmp/run_pet9_2_core_test.py`、`/tmp/test_pet9_2_ui.py`；沿用现有 Vite/Chrome 方式 | 需人工明确接受“CI 不可复现”风险；报告不得声称 CI 已覆盖；不得新增仓库目录/依赖 |
| 方案 T-B：入仓/接入 CI（推荐若可批准） | 先审批测试目录、脚本、运行方式与是否需要新依赖；再把 9.2 核心/UI/性能测试放入仓库并接入 CI | 未批准目录/依赖前不得实施 T-B；若选择 T-B 作为准入条件，则未完成不可进入实施 |

**无论选哪个方案，既有测试不得删除/弱化**；新增 FeatureFlag key 若影响既有 `PET_FEATURE_KEYS` 断言，仅允许最小同步且不得弱化原有断言语义。

### 6.2 必须运行的既有回归基线

- 阶段 7.1 核心 50/50、UI 14/14；7.2 核心 83/83、UI 29/29；7.3 核心 91/91、UI 20/20；8.2 核心 58/58、UI 18/18；8.2-R1 核心 84/84、UI 23/23（无头 Chrome 前端 App + 业务 API mock，不宣称真实后端/人工浏览器）。
- `vue-tsc --noEmit`、UI Token 门禁、`pnpm build` 全部通过；无新增依赖/3D/Go/SQLite/配置改动。
- 构建后确认 `pet.glb` 仍为删除状态，无 3D 资源/旧引擎恢复。

### 6.3 阶段 9.2 新增测试要求（实施后必须交付并执行）

1. **§9.1 §14.5 的 12 项场景全部覆盖并给出 PASS/FAIL**（Provider 注册失败；PetLayer 销毁后 Provider 不再被调用；pageEpoch 变化；revision 变化目标仍有效；revision 导致 contentArea 变化；快照过期；页面滚动；窗口 resize；坐标边界量化误差；world 失效后 floor 恢复；floor/world 竞争；用户拖动立即抢占）。当前均 UNKNOWN，未执行不得写 PASS。
2. **FeatureFlag/consent 专项**：默认全关（新开关 false/geometry false/任意组合）无新移动/无快照读取/无 DOM/监听/timer/存储/网络；双开且路由/Runtime/pet/roam/!reducedMotion 满足才工作；关闭桌宠/开启不改 flags 持久化；关闭新开关或 geometry 时下一帧取消世界目标回退 floor；在设置面板（若批准）切换开关/关闭桌宠保持值一致；无自动开启/无默认值改变；与旧 flags v1 兼容（缺 key 回读 false、损坏回退全 false）。
3. **Provider/Consumer 契约**：注册非法/抛异常/重复/替换/旧 Host cleanup 不误删新 Provider；Host destroy 清理；Consumer dispose 后无调用；Provider 方法抛异常返回 null/provider-error；依赖方向静态检查（`UIWorldMoveSuggestion.ts` 不依赖 Host/PetLayer/World/DOM；PetLayer 不 import Host/UIWorldObserver/FeatureFlags）。
4. **执行与不变式**：仅现有 `scheduleNext` 本地 walk 分支替换目标；AI/Behavior 优先级/概率不变；`targetOwner` 唯一、无两个目标/无两个 timer/rAF；用户拖动/关闭桌宠/隐藏/路由/过期/障碍先清理后回退；关闭桌宠 Observer R1 teardown 与 PetLayer 取消同一同步路径；reducedMotion 动态变化监听并可取消；PetLayer 仍是唯一写 `pos`/Pet2D 无行为改动。
5. **测试真实性**：不能仅统计方法调用次数，必须断言快照字段/引用、资源计数（RO/IO/timer/listener/EventBus/consumer disposed）、位置/目标状态、flags/localStorage 原始值、真实浏览器 DOM/事件；必须真实调用旧回调/旧 suggestion/旧 timer 验证不复活；Mock 与真实浏览器 UI（无头 Chrome + API mock）边界清晰；禁止 skip、放宽断言、固定 mock 假通过；异常路径必须真实进入并断言安全回退。
6. **性能/泄漏验收**：基准测量 `takeSuggestion`/`validateSuggestion`、每帧校验、无新增 DOM 读取（Provider 零 DOM；仅复用既有 `.ai-panel/#fab-dock` 查询）、无新增 rAF/timer/listener/observer、无长任务/布局抖动；阈值按设计初值实测标定并记录（建议目标：Provider take ≤1ms/次、validate ≤0.2ms/次、无新增持续资源）；未达阈值或泄漏即 FAIL。

---

## 7. 回滚条件与预案

### 7.1 触发回滚的条件（任一发生）

- 任一既有回归（7.1/7.2/7.3/8.2/8.2-R1）或新增测试出现 **FAIL** 且未在本次范围内修复。
- 触发任何禁止项：修改 `UIWorldObserver`/快照/白名单/采集范围、修改 Adapter、Pet2D/物理/动画、AI/Behavior 语义、Go/SQLite/API、依赖、恢复 3D、修改 8.3 决策/V2.1 架构文档。
- 出现第二位置控制者/第二调度器、强制移动、越界/穿越 `contentArea`、无视用户拖动/关闭桌宠/隐藏、旧目标/过期建议继续执行、floor 回退失败或目标竞争。
- 关闭桌宠后 Observer 未立即停止/残留监听/定时器/观察器/快照，或关闭新开关/geometry 后仍采集/移动。
- 隐私/安全边界破坏：读取文本/表单/业务数据、新 DOM 标记/选择器/全局 MutationObserver/visualViewport/轮询、快照/建议进入 AI/Behavior/Pet2D/EventBus/日志/localStorage/网络；或新增依赖/目录未经批准。
- 性能预算未达标、资源泄漏、真实浏览器/UI 行为与设计严重不符。
- FeatureFlag/consent 未获批准、默认值/持久化兼容被破坏、开关相互影响或自动开启。

### 7.2 回滚执行方案（实施阶段审批时确认）

1. **运行期止损（优先）**：关闭新移动开关/consent 开关（若已实现）→ 不读快照/不生成建议/取消当前世界目标 → 现有 floor 行为继续；`uiWorldGeometry` 及既有 flags 保持原值不受影响；不删除/重置用户位置记忆与非本次数据。
2. **代码回滚**：按本次 9.2 文件白名单逐项回退：删除 `UIWorldMoveSuggestion.ts`、恢复 `PetRuntimeHost.ts`/`PetLayer.vue`（及条件文件 `FeatureFlags.ts`/`platform/events/types.ts` 若曾改）至 9.2 前基线；不触碰 Go/SQLite/配置/依赖；不恢复 3D 删除文件；保留既有报告/文档审计记录。
3. **回滚后验证**：重跑阶段 8.2-R1 核心 84/84、UI 23/23，7.1/7.2/7.3/8.2 回归，`vue-tsc --noEmit`/UI Token/`pnpm build`；确认 Observer/Adapter/Behavior/AI/Pet2D 基线不变、桌宠默认关闭、无残留世界目标/Provider/Consumer/timer/监听。
4. **回滚报告**：在阶段 9.2 报告或专项回滚记录中写明触发条件、回滚文件/验证结果、是否留下 UNKNOWN/风险；不掩盖失败。
5. **不擅自改默认/持久化结构作为回滚手段**：不得通过改既有 flag 默认值、修改 v1 flags 存储结构或删除用户设置来规避问题；只允许关闭新开关或代码回退。

---

## 8. 验收标准（阶段 9.2 交付时必须逐项证明）

### 8.1 准入/范围/文件验收

- `[ ]` A–G 闸门全部签署，阶段 9.2 获得**明确书面实施授权**（本清单本身不授权）。
- `[ ]` 实际改动仅限 §3.1/§3.2 允许文件；无禁用文件/依赖/目录/3D/Go/SQLite 改动；`pet.glb` 仍删除。
- `[ ]` 方案 B 契约冻结：单槽 Provider + 只读 Consumer Port；无 Adapter 修改、无命令总线/多消费者、无第二位置控制者/第二调度器。
- `[ ]` FeatureFlag/consent：新独立开关默认 false、持久化兼容 v1、uiWorldGeometry 独立、无自动开启；关闭桌宠/开启桌宠不改 flags；关闭/撤销开关立即取消移动并回退 floor；若新增 consent UI 文案/入口经审批且无默认开启。

### 8.2 功能/行为验收

- `[ ]` 最小闭环在真实 App 可行：现有 `contentArea` → 单目标建议 → PetLayer 校验 → 复用 `startWalk/loop/arrived` 自然到达；仅替换本地 walk 分支目标；AI/Behavior 优先级与概率不变。
- `[ ]` 目标校验全部规则落地：contentArea 完整包含（量化 padding 规则）、bounds、obstacles、capturedAt 新鲜度、pageEpoch/revision 重校验、expiresAt、用户门卫；失败不调用 `startWalk`/不写 `pos`/不强制移动。
- `[ ]` 生命周期/取消全部通过：用户拖动立即抢占；关闭桌宠同步停止 Observer/移动并清目标；路由/隐藏/resize/contentArea 变化/过期/障碍/新建议单槽/reducedMotion 动态变化正确取消或回退；无旧目标/旧建议复活。
- `[ ]` floor/world 状态机不变量通过：`targetOwner` 唯一、任意时刻最多一个 `pos.target`、floor 与 world 不竞争、失效先清旧目标再回退、现有 floor 正常恢复。
- `[ ]` 坐标系与量化边界测试通过：常规 viewport CSS px 一致；8px 量化误差按保守 padding 处理；pinch zoom/CSS transform 等 UNKNOWN 场景明确排除且不进入 T2 实现。

### 8.3 测试/构建/隐私/性能验收

- `[ ]` 既有回归全通过：7.1/7.2/7.3/8.2 核心+UI、8.2-R1 84/84 核心 + 23/23 UI；`vue-tsc --noEmit`、UI Token、`pnpm build` 通过。
- `[ ]` §6.3 全部新增测试通过且真实覆盖（含 12 项场景、FeatureFlag/consent 矩阵、Provider/Consumer 契约、生命周期/资源/泄漏、竞争/回退、隐私静态断言、性能基准）；未执行不得标 PASS；明确 mock vs 无头 Chrome UI 边界，不宣称真实后端/人工桌面浏览器。
- `[ ]` 隐私零越界：无新增 DOM 标记/字段/选择器/MutationObserver/visualViewport/轮询/持续 rAF/网络/存储日志；快照/建议不进 AI/Behavior/Pet2D/EventBus；永久排除/路由/白名单不变。
- `[ ]` 性能达标：实现测试记录实际阈值/结果（设计目标：take ≤1ms、validate ≤0.2ms、零新增持续资源/DOM 读取）；无长任务/泄漏；未达标须记录并重新审批，不得带病通过。
- `[ ]` 回滚预案验证：新开关关闭/代码回退路径经确认；回滚后基线回归/构建通过；无残留资源/持久化污染。
- `[ ]` 交付报告完成：`STAGE9_2_IMPLEMENTATION_REPORT.md` 记录实际改动、调用链/契约、测试与构建真实结果、隐私/性能、回滚条件、UNKNOWN 与最终结论；所有 PASS/FAIL/UNKNOWN 有证据，不隐藏风险。

### 8.4 当前未关闭 UNKNOWN（实施审批前需明确接受/关闭方式）

- 阶段 9.1 §14.6.1 所列 UNKNOWN：真实用户价值；FeatureFlag/consent 具体 key/文案/入口；pinch zoom / CSS transform / visualViewport 一致性；真实滚动/resize/视觉边界；Provider 注册失败/异常/清理实现验证；revision 重校验实测性能/体验；快照新鲜度/TTL/padding/到达预算阈值；无事件页面快照老化后的 T2 可用性；`reducedMotion` 动态监听；双调度器/位置控制实现验证；测试基建/CI 与真实后端/人工浏览器验收。
- 上述 UNKNOWN 在实施审批时可选择“接受并作为 9.2 验证项关闭”或“缩小/暂缓相关范围”；未明确前不得默认视为已解决。

---

## 9. 准入审批签署（待填）

| 审批项 | 审批人/角色 | 结论 | 日期/备注 |
|---|---|---|---|
| 范围锁定（仅 T2/B-lite、排除项） | 架构/产品 | `[ ] 通过 / [ ] 拒绝` | |
| 文件范围白名单（§3） | 架构/代码评审 | `[ ] 通过 / [ ] 拒绝` | |
| 接口契约（§4，含 §9.1 §14 修订） | 架构/代码评审 | `[ ] 通过 / [ ] 拒绝` | |
| FeatureFlag/consent（§5，含 key/默认/持久化/文案） | 产品/隐私/架构 | `[ ] 通过 / [ ] 拒绝` | 未通过则 NO-GO |
| 测试方案与基建/CI（§6） | 测试/工程 | `[ ] 通过 / [ ] 拒绝` | |
| 回滚预案（§7） | 工程/评审 | `[ ] 通过 / [ ] 拒绝` | |
| 性能预算/阈值确认 | 工程/评审 | `[ ] 通过 / [ ] 拒绝` | |
| 阶段 9.2 实施授权 | 人工负责人 | `[ ] 已授权 / [ ] 未授权` | **默认未授权；本清单不构成授权** |

**初始准入结论：NO-GO（待审批）**。仅完成准入清单编制；未修改业务代码、测试、配置、依赖、FeatureFlag、SQLite/Go/后端、3D 资源或架构文档；未提交、推送、部署。等待人工审核与审批；阶段 9.2 在明确授权前不得开始实施。**最终决策补充见 §10：CONDITIONAL GO（待白名单/CI/consent 审批与人工最终授权）**。

---

## §10 最终准入决策补充（2026-12-17）

> 章节性质：基于本准入清单与当前源码/工具链调查的**最终准入决策补充**；仅修改本文件，不修改代码/测试/配置/依赖，不创建测试文件或模块，不开始阶段 9.2 实施。  
> 生效关系：本节覆盖前文 §1/§6/§9 中关于测试方案、FeatureFlag/consent、文件白名单及准入结论的待定/旧表述；正式状态维持：**阶段 8.3 = DEFERRED / NOT IMPLEMENTED；阶段 9.1 = 设计审查通过；阶段 9.2 = 可进入实施审批、尚未授权实施；3D 桌宠保持删除**。

### 10.1 T-B 测试方案最终调查与决定

#### 10.1.1 现有测试工具链调查报告

| 项 | 实际现状（源码/配置事实） |
|---|---|
| 前端脚本 | `frontend/package.json` scripts 仅有 `dev/check:ui/build/build:nocheck/preview`；**无 `test` 脚本、无前端测试框架（devDependencies 无 vitest/jest/playwright/cypress/mocha/puppeteer）**；devDependencies 仅 `@types/node/@types/spark-md5/@vitejs/plugin-vue/typescript/vite/vue-tsc` |
| 前端目录 | `frontend/` 无 `tests/test/__tests__/e2e` 目录；`frontend/scripts/` 仅有 `check-ui-tokens.mjs` 与 `pet2d/gen-calico-cat-2d.py`；现有桌宠测试仅在 `/tmp`（核心 JS + Python CDP runner + 无头 Chrome UI 脚本） |
| 根测试流程 | 根 `Makefile`：`test` = `CGO_ENABLED=1 go test -tags "sqlite_fts5" ./...`（仅 Go）；`check` = `vet + lint + test`；`frontend` = `cd frontend && pnpm build`；无前端测试 target |
| Go 测试 | `internal/**/**_test.go` 为现有仓库内测试；与前端桌宠无关，不改动 |
| CI | **仓库当前没有 CI 配置文件**：未发现 `.github/workflows`、`.gitlab-ci.yml`、`.gongfeng*`、Jenkinsfile、`.circleci`、`.woodpecker` 等；git remote 为 `github.com:yiiewang/workbench.git`；当前“现有测试流程”只能由 `Makefile` 本机执行 |
| 前端构建 | `frontend/package.json` `build` = `node scripts/check-ui-tokens.mjs && vue-tsc --noEmit && vite build`；另有 `check:ui` |
| 现有桌宠测试运行依赖 | `/tmp` 脚本依赖外部环境：Node 22.18.0、pnpm 10.32.1、Python 3.11.13、Python `websockets` 16.0、Google Chrome 146（无头 CDP）；这些不是 `package.json` 声明依赖；关键测试文件/结果均在 `/tmp`，CI 不可复现（阶段 8.2 保留风险） |
| 结论 | T-B **必须新增仓库测试目录、测试文件及 Makefile/CI 接入**；现有流程没有前端测试入口；不能声称“仓库测试已就绪/CI 已覆盖” |

#### 10.1.2 T-B 最终方案

**正式采用 T-B：测试文件进入仓库，接入项目现有测试流程（根 Makefile），不再将阶段 9.2 关键测试仅保存在 `/tmp`。**

1. **测试目录（新增，需白名单批准）**：`frontend/tests/pet/stage9_2/`
   - `stage9_2_core_test.js`：在真实浏览器/`pet2d-lab.html` 夹具中执行的核心断言（Provider/Consumer/校验/状态机/FeatureFlag/生命周期/隐私静态断言/12 项场景）。
   - `run_stage9_2_core_test.py`：CDP runner，加载仓库内 core JS 并输出结果/失败断言，非零退出。
   - `test_stage9_2_ui.py`：无头 Chrome 加载真实前端 App（业务 API mock）的 UI 集成测试：设置面板 `uiWorldMove` 说明/用户主动开启、关闭/刷新不自动改开关、`feature-disabled`/关闭桌宠/拖动/路由/隐藏等真实 DOM/事件路径。
   - `run_stage9_2_pet_tests.py`：统一编排入口（管理 Vite/Chrome 启动与 finally 清理、执行 core + UI、汇总结果与退出码；不把关键断言静默保存到 `/tmp` 作为唯一副本；输出结果只含断言/诊断，不含几何/用户敏感内容）。
   - 现有 `/tmp` 中阶段 7.1/7.2/7.3/8.2/8.2-R1 关键回归脚本：**按 T-B“关键测试不再仅保存在 `/tmp`”要求，需在实施前盘点并迁入仓库 `frontend/tests/pet/legacy/`**（不修改/弱化原断言；新增测试文件，不新增依赖）。该迁移是**额外白名单项**，见 §10.3；若未获批准，T-B 合规性存在 UNKNOWN，不能宣称已完成。
2. **接入现有测试流程**：
   - 修改根 `Makefile`（新增白名单项）：保留现有 `test` 的 Go 语义不变；新增 `test-pet` target，调用仓库内 `frontend/tests/pet/stage9_2/run_stage9_2_pet_tests.py`（或经批准的等价入口），自动启动/清理 Vite 与无头 Chrome，core/UI 任一失败即非零退出；可另设 `test-pet-core`/`test-pet-ui`。
   - `frontend/package.json`（可选新增白名单项）：仅允许增加 `"test:pet"` script 指向同一入口，**不得新增/修改 dependencies/devDependencies**；如为控制改动面可不改 package.json，由 Makefile 直接调用 runner（两者择一/同时需审批确认）。
   - 既有 `make test`/`make check` 不改 Go 语义；CI/验收命令明确为：`make test`（Go 基线）→ `make test-pet`（仓库内桌宠核心+UI；后续含迁移 legacy）→ `cd frontend && pnpm build`（含 UI Token 门禁 + `vue-tsc --noEmit` + Vite build）。
3. **运行命令（实施后目标）**：
   - `make test`：现有 Go 测试，保持不变。
   - `make test-pet`：从仓库测试目录启动 Vite（固定/可配置端口）与无头 Chrome，执行 `stage9_2_core_test.js` 与 `test_stage9_2_ui.py`，输出逐项 PASS/FAIL 并以退出码结束；失败时仍清理 Chrome/Vite 进程与临时 profile。
   - `make test-pet-legacy`（或纳入 `test-pet`，按迁移审批）：执行迁入仓库的 7.1/7.2/7.3/8.2/8.2-R1 关键测试。
   - `cd frontend && pnpm build`：既有构建门禁。
4. **CI 接入方式**：
   - 当前仓库**无 CI 配置**，无既有 CI 可修改；T-B 需新增 CI 配置（建议按 GitHub remote 采用 `.github/workflows/pet-tests.yml`，或按组织实际 CI 平台等价配置），**属于原白名单之外的新文件，需单独批准**。
   - 建议 CI 步骤（待批准后实现）：checkout → 准备 Node/pnpm（按现有环境/版本方案）+ Python（现有 UI/core CDP runner 依赖 Python `websockets`）+ 无头 Chrome/Chromium（若 runner 镜像无 Chrome 需批准安装/使用镜像）→ `pnpm install --frozen-lockfile`（依赖/lock 不变）→ `make test` → `make test-pet` → `cd frontend && pnpm build`；失败上传日志/断言摘要（不含敏感数据）；始终清理服务进程。
   - **CI 环境依赖说明**：Python3 + Python `websockets` 与 Chrome/Chromium 不是当前 `package.json` 声明的依赖，属于外部测试运行环境；CI 接入必须明确批准 runner 预装/安装方式。**不自行安装**；当前本机已有这些环境仅用于现状调查，不代表 CI 已有。
5. **新增依赖清单**：
   - **未提出新增 npm/pnpm 依赖**；`frontend/package.json` dependencies/devDependencies 与 `frontend/pnpm-lock.yaml` 应保持不变（除经批准仅新增 script 外）。
   - 外部测试运行依赖：Python3、Python `websockets`、Chrome/Chromium 无头浏览器、现有 Vite/Node/pnpm；这些在 CI 中如未预装，需要审批 provisioning/安装方式，**本任务不安装**。
   - 若组织要求 Node-only 或禁止 Python/系统 Chrome，则需要另行批准新的 npm 测试依赖（如 Playwright/Puppeteer/Vitest 等）；本方案不默认引入、不自行安装，列为待批准替代路径。

### 10.2 FeatureFlag 与 consent 最终契约

| 契约项 | 最终决定 |
|---|---|
| 开关名称与独立性 | 新增独立开关 **`uiWorldMove`**（`PET_FEATURE_KEYS`/`PetFeatureFlagMap`），与现有 `uiWorldGeometry` **相互独立**；两者均不是新采集开关 |
| 默认值 | `uiWorldMove=false`、`uiWorldGeometry=false`（两个默认值均为 `false`）；不改变既有 `activity/businessEvents/behaviorPolicy/uiWorldGeometry` 默认值与语义 |
| 存储兼容性 | 继续使用 `wb-pet-feature-flags` **v1** 结构/版本，不改变 `version:1`、不改 key、不新建存储；旧数据缺 `uiWorldMove` 时读取默认 `false`；读取失败/损坏/版本不符仍全部关闭；写回仍为 v1 flags；不自动迁移/不改变既有用户已存的其他 flag 值 |
| 生效条件 | `uiWorldMove=true` **且** `uiWorldGeometry=true` **且** `settings.enabled=true`、`settings.roam=true`、`!reducedMotion`、Runtime/page/routes/Adapter 等既有门控通过，才允许 Provider 读取快照并生成移动建议；任一条件不满足即不启动/立即取消世界目标并走 floor |
| 桌宠开关/刷新/生命周期 | 桌宠启用、关闭、菜单操作、路由切换、Runtime 暂停/恢复、页面刷新**均不得自动修改 `uiWorldMove` 或 `uiWorldGeometry`**；不自动开启、不自动关闭用户已选择的开关（仅用户主动操作设置面板/显式测试设置才改变）；两个开关持久化值各自独立 |
| 移动开关关闭行为 | `uiWorldMove=false`：Provider 在 `isSourceEnabled` 阶段返回关闭，**不调用 `getSnapshot()`、不生成移动建议**；`takeSuggestion` 返回 null，`validateSuggestion` 返回 `feature-disabled`；已有 `activeWorldMove` 在下一帧校验/同一现有 loop 内被取消清目标并回退现有 floor（不新增监听/调度器）；`uiWorldGeometry` 本身由既有 R1 语义控制，不被 `uiWorldMove` 改写 |
| 几何开关关闭行为 | `uiWorldGeometry=false`：Observer 按既有 R1 门控停止采集/清空快照；即使 `uiWorldMove=true`，Provider 的 `isSourceEnabled` 也为 false，不读快照/不生成建议；两开关不得互相覆盖 |
| 设置面板说明与用户主动开启入口 | 在现有 `PetLayer` 设置面板（`PetLayer.vue:1568-1624`）增加独立 `uiWorldMove` 开关与明确文案，必须说明：① 仅在当前页面内容区域内为桌宠选择单个移动目标；② 不读取文本/表单/业务数据，不新增 DOM 标记或扩大页面几何采集范围，不联网、不进 AI/Behavior、不持久化几何/目标；③ 默认关闭，用户主动开启才生效，可随时关闭，关闭后当前世界移动立即取消并回退现有漫游；④ 需要页面几何感知 `uiWorldGeometry` 作为独立前置条件（若未开启则不会移动），**不得把开启 `uiWorldMove` 解释为自动扩大采集范围或自动开启 `uiWorldGeometry`**；文案/入口需人工审批。 |
| 设置 UI 与 FeatureFlags 解耦 | PetLayer 不直接 import `PetRuntimeHost`/`UIWorldObserver`，也不直接读写全局 FeatureFlags；由 Host 创建/注册一个极窄只读/单开关 **`UIWorldMoveConsentPort`**（在同一新增文件 `UIWorldMoveSuggestion.ts` 中定义接口/单槽注册/Consumer）供 PetLayer 设置面板读取/主动切换/订阅 `uiWorldMove` 并注销；该 Port 仅暴露 `uiWorldMove` 单开关，不能读改其他 FeatureFlag。Host 注入 `features.getFlag('uiWorldMove')`/`setFlag('uiWorldMove', bool)` 并清理；开关失败/无 Port 时 UI 显示关闭但不自动开启。 |
| 既有 `uiWorldGeometry` 用户入口 | **当前源码事实**：设置面板仅有 `enabled/roam/aiEnabled/muted`，没有 `uiWorldGeometry` 的用户可见开关/说明（`uiWorldGeometry` 目前仅存在于 FeatureFlags/localStorage/DEV 机制）。阶段 9.2 若面向真实用户开放移动，必须解决用户如何主动启用独立 `uiWorldGeometry` 的问题（另行批准在设置面板提供独立说明/开关，或明确 9.2 仅在受控/内部测试环境启用几何）；**禁止**用 `uiWorldMove` 开关隐式开启 `uiWorldGeometry`。该事项列为 UNKNOWN/审批项（§10.6）。 |
| 开关关闭不扩大采集 | 开启 `uiWorldMove` 本身不改变 `UIWorldObserver` 白名单/路由/快照字段/白名单标记/采集监听；`uiWorldMove` 不是采集授权，采集范围仍仅由 `uiWorldGeometry`+既有 Observer 策略决定；关闭 `uiWorldMove` 不应停止 `uiWorldGeometry` 既有采集（独立开关语义），但不得触发任何额外采集/移动/网络/存储 |
| 开关/consent 测试要求 | 四组合矩阵 `uiWorldGeometry × uiWorldMove`（均关/仅 one 开/双开）+ `settings.enabled`/`roam`/reducedMotion/路由门控；刷新/关闭/开启桌宠后 flags 原始存储值不变；缺 key v1 读取默认 false/损坏回退全 false；关闭 `uiWorldMove` 断言零 `getSnapshot` 调用/零建议/取消目标/floor 恢复；设置面板用户主动点击才写入 v1 flags；依赖方向断言 PetLayer 不依赖 Host/UIWorldObserver/FeatureFlags 实现 |

### 10.3 文件范围复核与最终实施文件清单

#### 10.3.1 复核结论：原白名单不足以完整满足 T-B 与 consent UI

原 §3.1 白名单（`UIWorldMoveSuggestion.ts`、`PetRuntimeHost.ts`、`PetLayer.vue`，条件 `FeatureFlags.ts`/`platform/events/types.ts`）在 T-B + 用户 consent 契约下需要补充以下**白名单之外文件**。均**需明确批准**，不得自行扩大；未批准项保持 `[ ]` 待审批。

| 新增/扩展文件 | 是否必需 | 原因/影响 | 替代方案 |
|---|---|---|---|
| `frontend/tests/pet/stage9_2/stage9_2_core_test.js`、`run_stage9_2_core_test.py`、`test_stage9_2_ui.py`、`run_stage9_2_pet_tests.py`（新增目录/测试文件） | **必需（T-B）** | T-B 要求测试文件入仓、不再仅存 `/tmp`；仅测试资产，不改业务代码 | 无（T-B 已正式选定；不得继续仅 `/tmp`） |
| `frontend/tests/pet/legacy/**`（迁移现有 7.1/7.2/7.3/8.2/8.2-R1 关键测试脚本，具体清单实施前盘点） | **T-B 完整性所需（待批准）** | 若关键基线测试仍仅存 `/tmp`，不满足“关键测试不再仅保存在 `/tmp`”；仅新增/迁移测试文件，不修改断言/不弱化 | 仅迁移 9.2 新测试、legacy 暂留 `/tmp`：**T-B 仅部分满足（UNKNOWN，需人工接受）**，不推荐作为完整 T-B |
| `Makefile`（新增 `test-pet` 等 target，保留既有 `test` Go 语义） | **必需（T-B 接入现有流程）** | 现有项目测试入口是根 Makefile；需新增前端桌宠测试 target/编排调用；属配置/工具链修改 | 独立仓库脚本手动运行但不接入现有流程（不满足 T-B“接入现有测试流程”）；或仅 CI workflow 直调（但本机流程不完整） |
| `frontend/package.json`（可选仅新增 `test:pet` script） | **可选** | 提供前端脚本入口；若仅 `Makefile` 直调 Python runner 可不需要；不新增依赖、不改 lock | 不加 script，仅 Makefile 调用；推荐按改动最小原则评估（需审批确认是否列入） |
| `.github/workflows/pet-tests.yml`（或组织实际 CI 平台等价配置文件） | **CI 接入需要（待批准）**；否则 CI 接入为 UNKNOWN | 仓库当前无任何 CI 配置；T-B 要求明确 CI 接入方式，需新增 CI workflow 并配置 Node/pnpm/Python `websockets`/无头 Chrome 环境；新增文件属白名单外 | 不新增 CI 配置，仅在文档给出本地命令与待接入说明：**CI 接入未完成（UNKNOWN）**，需人工接受或后续单独批准；当前不自行创建/修改 CI |
| `frontend/src/living-pet/runtime/FeatureFlags.ts`、`frontend/src/platform/events/types.ts` | **必需（由原“条件允许”转为 T-B/consent 必需）** | 新增 `uiWorldMove` key、类型、默认 false、v1 兼容需修改此二文件；不改既有 flag 默认/版本 | 无（否则无法实现独立开关）；若拒绝则 `uiWorldMove`/consent 契约无法落地，9.2 不得实施 |
| `frontend/src/living-pet/world/UIWorldMoveSuggestion.ts` | **必需（新增唯一业务文件）** | 除 9.1 契约外，新增极窄 `UIWorldMoveConsentPort` 接口/单槽注册/Consumer，使设置面板能读写 `uiWorldMove` 而不让 PetLayer 依赖 Host/FeatureFlags；不新增第二个业务文件 | 若允许 PetLayer 直接依赖 FeatureFlags 实现（不推荐，违反依赖方向）或新增独立 consent 文件（需额外白名单批准）；当前推荐合并定义在同一新文件 |
| `PetRuntimeHost.ts`、`PetLayer.vue` | **必需（已有白名单）** | Host 注册/清理 Provider 与 Consent Port；PetLayer 创建 Consumer Port/Consent Consumer、设置面板 Switch/说明、执行/取消/状态机/`reducedMotion` 动态监听 | 无 |
| `STAGE9_2_IMPLEMENTATION_REPORT.md`、可选 `CHANGELOG.md` | 文档 | 实施报告必需；CHANGELOG 按惯例可选 | 报告必需；CHANGELOG 可由评审决定后置 |

**明确不在阶段 9.2 修改/创建**：`UIWorldObserver.ts`/`UIWorldSnapshot.ts`/`UIWorldPolicy.ts`/`UIWorldRegion.ts`、Adapter 文件、Pet2D/素材/AI/Behavior/Awareness、Go/SQLite/API、依赖/lockfile（除批准 script 外）、`docs/LIVING_PET_ARCHITECTURE_V2.md`、8.3 决策、3D/`pet.glb`（保持删除）；不创建除上述获批测试文件与 `UIWorldMoveSuggestion.ts` 之外的业务模块/目录。

#### 10.3.2 最终实施文件清单（汇总，待闸门批准后生效）

**业务代码（5 个文件，其中 1 新增 + 4 修改）**

1. `frontend/src/living-pet/world/UIWorldMoveSuggestion.ts`（新增，含建议/校验/单槽 Provider/只读 Consumer Port/极窄 Consent Port）
2. `frontend/src/living-pet/runtime/PetRuntimeHost.ts`
3. `frontend/src/components/pet/PetLayer.vue`
4. `frontend/src/living-pet/runtime/FeatureFlags.ts`
5. `frontend/src/platform/events/types.ts`

**测试与工具链（T-B，需批准白名单）**

6. `frontend/tests/pet/stage9_2/stage9_2_core_test.js`（新）
7. `frontend/tests/pet/stage9_2/run_stage9_2_core_test.py`（新）
8. `frontend/tests/pet/stage9_2/test_stage9_2_ui.py`（新）
9. `frontend/tests/pet/stage9_2/run_stage9_2_pet_tests.py`（新）
10. `frontend/tests/pet/legacy/**`（新，迁移 7.1/7.2/7.3/8.2/8.2-R1 关键测试脚本，具体清单待盘点批准）
11. `Makefile`（修改：新增 `test-pet`/可选 `test-pet-legacy`，不改既有 Go test 语义）
12. `frontend/package.json`（可选：仅新增 `test:pet` script；不增依赖/不改 lock）
13. `.github/workflows/pet-tests.yml` 或组织 CI 平台等价配置（新，待批准；否者 CI 接入 UNKNOWN）

**文档**

14. `frontend/src/pet2d/docs/STAGE9_2_IMPLEMENTATION_REPORT.md`（新，实施后交付报告）
15. `CHANGELOG.md`（可选，按项目惯例）

### 10.4 回滚与验收补充（最终明确）

#### 10.4.1 新功能关闭后的 floor 回退路径

- 触发源：`uiWorldMove=false` / `uiWorldGeometry=false` / `settings.enabled=false` / `roam=false` / `reducedMotion=true` / `hostVisible=false` / `document.hidden` / `pageEpoch` 变化 / `contentArea` 越界或变化 / 建议过期或快照过期 / Provider 不可用/异常 / obstacles 阻挡 / nudge / 到达。
- **唯一处理顺序**：先 `cancelWorldMove(reason)`（清 `activeWorldMove=null`、`pos.target=null`、`targetOwner='none'`、若处于 `walk/run` 置 `idle`；清除当前失败建议，不保留旧建议）→ **只有清理完成后**才允许进入现有 floor 逻辑（`scheduleNext()` 既有 800–1800ms 自然节奏 → `safeTarget()`/`startWalk()`；若 `roam=false`/`reducedMotion`/隐藏/关闭则保持 idle/停止）。取消后不在同一 tick 立即重试/重新取建议；不新增 timer/rAF/第二调度器；到达自然结束同样清 `activeWorldMove` 后回退 floor。`floor` 的现有随机漫游不得与 world 目标并存。
- **关闭桌宠**：`settings.enabled=false` 同步 watcher 仅布尔通知 Adapter → Host `world.sync()` → `UIWorldObserver` R1 `teardownAll()`（同步断资源/清快照）；同一同步生命周期取消世界目标/`activeWorldMove`、清 `nextTimer`/`stopLoop`（既有 watcher/`shouldLoop` 门控）；Observer 不得残留运行（0 监听/RO/IO/timer/快照/EventBus 残留）；重新开启不恢复旧目标，只按当前 flags/R1 条件重新获取新建议。
- **用户拖动**：`onPointerDown` 最高优先，同步 `cancelWorldMove` 清世界目标与 nextTimer 后进入现有 drag；拖动期间/结束后不恢复旧世界目标。

#### 10.4.2 Provider / Consumer 创建、注销和销毁顺序

| 阶段 | 顺序 | 约束 |
|---|---|---|
| 启动/创建（Host） | `UIWorldObserver` 创建 → 创建 Providers（`UIWorldMoveSuggestionProvider`，注入只读 `world.getSnapshot()` + `isSourceEnabled`；创建 Consent Port 注入 `uiWorldMove` getter/setter/subscribe）→ 单槽注册 Provider/Consent → 登记 Host WeakMap 清理函数 → Host 完成 | 注册失败/异常不覆盖已有 Provider、不抛 UI；无 Provider 时 Consumer no-provider→floor；不创建 timer/rAF/DOM/额外 EventBus |
| PetLayer setup | 创建只读 `UIWorldMoveSuggestionPort` 与 Consent Consumer（按调用时解析 Host 注册项，不 import Host/World/FeatureFlags）；未解析到 Provider 时不报错 | 不持有 Host/World/Provider 引用；不注册全局 listener；初始状态通过调用时读取；关闭/未启用不读取快照 |
| 桌宠关闭（运行期） | 同步 R1 通知 → Observer teardown；PetLayer 清 `activeWorldMove`/`pos.target`/nextTimer/loop；不注销 Host Provider | 保留最小通知能力；Provider 未被调用时无任何采集/移动；恢复需新建议 |
| PetLayer 卸载/销毁 | 先 `cancelWorldMove('unmounted')` 清目标/定时器 → `consumer.dispose()` + consent consumer dispose（之后调用 no-op）→ 既有 onUnmounted 清理 | 只解除 PetLayer 本地引用，**不得注销 Host Provider/Consent**；Host 仍存活时可服务新 PetLayer Consumer；无泄漏 |
| Host 替换/销毁 | 先注销 Provider（identity+generation，旧清理不误删新 Host）→ 注销 Consent Port → 清理 feature/behavior/petState subscriptions → `runtime.destroy()`（内部 world.dispose） | 注销后 Consumer 调用 no-provider/默认关闭；世界 `getSnapshot()`=null；清理异常隔离、幂等；不改变 PetRuntime 生命周期语义 |

#### 10.4.3 唯一位置控制者与 Observer 清理验收

- **所有移动目标只有 PetLayer 一个控制者**：Provider/Consent Port/Consumer Port/Host 不写 `pos`、不调 `startWalk`、不建调度器；`targetOwner` 唯一且 `activeWorldMove` 仅 world moving 时存在；任意时刻最多一个 `pos.target`；Pet2D 不变。
- **关闭桌宠后 Observer 不得残留运行**：验收以实际诊断/资源为准（非仅调用次数）：`active=false`、`disposed`（如适用）、事件订阅 0、RO/IO inactive/disconnected、scroll/resize/visibility listener 0、pending timer 0、snapshot null、DOM 引用清空、无事件/回调再唤醒；新增 Provider/Consumer 不增加 Observer 监听/定时器。
- **测试失败时恢复原有行为**：实施期间任一测试 FAIL/回归 FAIL/构建 FAIL/隐私或性能不达标时，**不保留失败实现**；在本机/分支内回退本次白名单内业务改动至 9.2 前基线（或先用 `uiWorldMove=false` 使功能关闭，仅作为运行期止损，最终仍需代码回退以清除失败代码）；清理测试浏览器 profile/临时存储（不得修改用户真实设置/既有 flags）；重新运行阶段 8.2-R1 84/84 核心 + 23/23 UI、7.1/7.2/7.3/8.2 回归、`vue-tsc --noEmit`、UI Token、`pnpm build` 确认恢复；在报告如实记录失败原因与回滚验证，不掩盖/不将失败标 PASS。

#### 10.4.4 验收补充（与 §8 合并执行）

- 除 §8 全部条目外，新增 T-B/consent 验收：
  - `[ ]` `frontend/tests/pet/stage9_2/` 与迁移 legacy 脚本在仓库内存在，`make test-pet` 仅通过仓库内脚本执行并可重复从干净环境运行；关键测试不依赖 `/tmp` 唯一副本；无新增 npm 依赖或新增依赖均经单独批准并更新锁文件（如批准）。
  - `[ ]` 现有 `make test` Go 语义未被破坏；CI workflow/命令（若获批）可复现运行 `make test` + `make test-pet` + `pnpm build`；若 CI workflow 未获批，需书面接受“CI 接入未完成”否则不通过 T-B。
  - `[ ]` `uiWorldMove` 独立默认 false；`uiWorldGeometry` 默认 false 不变；v1 存储兼容；关闭/开启/刷新不改 flag；设置在面板中提供说明与用户主动开启入口；开启开关不扩大采集；关闭时零快照读取/零建议/取消现有 world 目标/floor 恢复；`uiWorldGeometry` 用户入口问题（§10.6）已解决或范围获批准。
  - `[ ]` Provider/Consumer 创建/注销/销毁顺序测试通过；无循环依赖；`UIWorldMoveSuggestion.ts` 不依赖 Host/PetLayer/World/DOM/FeatureFlags；PetLayer 不 import Host/World/FeatureFlags。
  - `[ ]` 测试失败/回滚演练有记录；失败后基线与构建恢复。

### 10.5 准入闸门 A–G 最终状态

| 闸门 | 最终状态 | 说明 |
|---|---|---|
| **A 范围锁定** | **PASS（待人工签署）** | T2/B-lite 范围、排除项（SurfaceGraph/PathPlanner/跨表面/Modal/AI/3D/pinch/CSS transform 等）锁定；8.3 维持 DEFERRED；3D 保持删除 |
| **B 实施文件范围锁定** | **CONDITIONAL（待批准白名单扩展）** | 业务文件清单（5 个）已收敛；T-B 必须新增测试文件/legacy 迁移/`Makefile`（可选 package script/CI workflow）等原白名单外文件，已列原因/影响/替代方案，**未自行扩围，需审批后生效** |
| **C 接口契约锁定** | **PASS（待人工签署）** | §9.1 §14 + 本 §10：Provider/Consumer/Consent Port、`feature-disabled`、revision 重校验、坐标/量化、floor/world 状态机、单控制者/单调度器冻结 |
| **D FeatureFlag / consent** | **CONDITIONAL（契约 PASS；用户 UI/风险审批待关闭）** | `uiWorldMove` 独立默认 false、与 `uiWorldGeometry` 双开、v1 兼容、无自动修改、关闭不读快照/不生成建议/取消目标、设置面板说明与主动入口为硬契约；但 `uiWorldGeometry` 当前无用户可见开关/文案隐私审批、`uiWorldMove` UI 文案/入口仍需人工批准 |
| **E 测试方案与接入** | **CONDITIONAL（T-B 方案选定；接入待实施/审批）** | T-B 正式确定；工具链调查完成；测试文件入仓、Makefile 接入、legacy `/tmp` 迁移、CI workflow 及 CI 外部环境（Python `websockets`/Chrome）待批准；未新增/安装依赖 |
| **F 回滚预案** | **PASS（待人工签署）** | floor 回退顺序、Provider/Consumer 创建注销销毁顺序、单人位置控制者、Observer 关闭不残留、测试失败恢复流程已明确 |
| **G 验收与人工授权** | **PENDING** | 验收标准已补齐；等待人工最终签署/授权；**本清单不授予实施权限** |

### 10.6 尚存 UNKNOWN（阶段 9.2 最终决策范围）

| # | UNKNOWN | 影响/关闭条件 |
|---|---|---|
| 1 | `uiWorldGeometry` 用户可见开启入口缺失 | 当前设置面板无 `uiWorldGeometry` 开关/说明；若 9.2 面向真实用户，需批准在设置面板补独立说明/开关（需隐私文案审批）或限定 9.2 仅内部/受控验证环境；**禁止用 `uiWorldMove` 隐式开启几何** |
| 2 | `uiWorldMove` 设置面板文案/隐私审批 | 需产品/隐私确认文案（不扩大采集、不读文本/业务数据、本地单目标、可撤销）；未批准前设置 UI 不能作为已完成 consent |
| 3 | T-B 测试文件白名单/Makefile/可选 package script/CI workflow 批准 | 原白名单外文件扩展未批则 B/E 不通过；不能自行创建测试目录/改配置/改 package |
| 4 | T-B legacy `/tmp` 关键测试迁移范围与目录清点 | 7.1/7.2/7.3/8.2/8.2-R1 脚本全部迁入且不弱化断言需人工确认工作范围；仅迁 9.2 新测试则 T-B 部分满足 UNKNOWN |
| 5 | CI 平台/运行环境与外部依赖 | 当前无 CI 配置；GitHub Actions/其他平台审批、Python `websockets`/Chrome/Node/pnpm provisioning 方式未定；若 CI 环境不装浏览器/Python 需批准安装/镜像方式；不自行安装 |
| 6 | 是否有意引入新 npm 依赖 | 本方案零新增 npm 依赖；若组织禁止 Python/系统 Chrome 而要求 Node 测试框架/Playwright 等，需单独审批依赖与 lock 变更；当前未安装 |
| 7 | 真实用户价值与真实环境效果 | 无用户研究数据；真实滚动/resize/截图视觉边界、revision 重校验、快照老化/TTL/性能需 9.2 实测；pinch zoom/CSS transform/visualViewport 仍排除且 UNKNOWN |
| 8 | Provider/Consent 实现与测试 | 设计已冻结，无实现代码；注册失败/异常/旧清理竞争/Consumer dispose/依赖方向/rounds 等须 9.2 实现与测试证明 |
| 9 | reducedMotion 动态变化监听 | 当前 PetLayer 只初始化读一次 `matchMedia`；9.2 需新增 change 监听/清理并测试；未实现前 UNKNOWN |
| 10 | 真实后端/人工桌面浏览器验收 | UI 测试业务 API 为 mock；真实后端端到端与人工桌面浏览器验收仍未执行（沿用 8.2 保留项，不阻塞代码级但不得宣称已验证） |

### 10.7 最终 GO 条件判定

**判定：当前为 `CONDITIONAL GO（待批准/待人工授权）`，不满足“无条件 GO”，也尚未获得实施授权。**

- **已满足（可进入最终人工授权审查）**：范围锁定（A）、接口契约冻结（C）、FeatureFlag/consent 最终契约（D 契约部分）、回滚预案（F）、验收标准与 T-B 方案选择；设计/回滚/双开关/单控制者/关闭 Observer 清理原则清晰。
- **转 GO 前必须完成的事项**：
  1. 批准 §10.3 文件白名单扩展（测试目录/legacy 迁移/`Makefile`；可选 `package.json` script；CI workflow 及 CI 环境依赖），或书面明确替代/豁免方案；未批准前保持 B/E 条件未满足。
  2. 批准或明确关闭 UNKNOWN #1/#2（`uiWorldGeometry` 用户入口与 `uiWorldMove` 设置面板文案/隐私），以及 #3/#4/#5/#6 的测试/CI/依赖选择；不自行安装依赖/不自行扩围。
  3. 人工最终签署 §8 验收与 §9 审批表并**明确书面授权阶段 9.2 实施**。
- **任一项不满足时**：保持 **NO-GO（不得开始阶段 9.2 实施）**；仅允许继续文档/审批讨论，不得边审批边改代码。本任务仅修改本准入清单文件，未修改业务代码、测试、配置、依赖、FeatureFlag，未创建测试文件/模块，未修改阶段 8.3 决策或 V2.1 架构文档，未提交、推送、部署；已停止，等待人工最终授权。

---

## §11 最终补充审查：双开关完整流程、设置面板源码核实与 9.2A / 9.2B 分阶段准入

> 审查日期：2026-12-17  
> 性质：仅修改本准入清单文档；不实施 9.2A / 9.2B，不修改代码、测试、配置、依赖、FeatureFlag、设置面板、8.3 决策或 V2.1 架构文档；不创建测试文件或模块；不提交/推送/部署。  
> 生效关系：本节为最后一次补充审查，**覆盖 §10 中关于单开关/consent 入口、阶段划分、白名单及 GO 结论的旧表述**。正式状态维持：阶段 8.3 = `DEFERRED / NOT IMPLEMENTED`；阶段 9.1 = 设计审查通过；阶段 9.2 = 可进入实施审批、尚未授权实施；3D 桌宠保持删除。

### 11.1 双开关与 consent 完整流程（最终契约）

#### 11.1.1 原则

- `uiWorldGeometry` 与 `uiWorldMove` **完全独立**：两开关各自持久化、各自用户主动控制、默认值均为 `false`。
- 开启 `uiWorldMove` **不得隐式开启 `uiWorldGeometry`**；关闭/开启桌宠、刷新页面、路由/Runtime 生命周期也不得自动修改任一开关。
- 用户必须能够**分别理解并主动控制**“页面几何感知”和“内容区自主移动”：设置面板必须同时提供两个独立开关及各自说明，不能只提供一个组合开关或隐藏依赖。
- `uiWorldGeometry=false` 时移动功能**必须不可用**（即使 `uiWorldMove=true`）。
- `uiWorldMove=false` 时**不得影响原有 floor 漫游**（原有 `settings.roam`/本地 `safeTarget`/`startWalk`/`loop` 继续按原逻辑工作），但移动链路不得读取几何快照、不得生成建议、必须取消已有 world 目标。
- 任一开关关闭时按职责停止并清理对应资源：
  - `uiWorldGeometry` 关闭 → Observer 按既有 R1 门控停止采集并清理全部页面资源（`teardownAll`），快照清空；`uiWorldMove` 即使为 true 也无法获得快照。
  - `uiWorldMove` 关闭 → T2 Provider/Consumer 不调用 `getSnapshot()`、不生成建议、`validateSuggestion` 返回 `feature-disabled`，PetLayer 取消已有 world 目标并回退 floor；**不因 move 关闭而修改/清除 geometry 开关或破坏其既有采集语义**（几何感知是用户独立开启的功能）。
- 不扩大 `UIWorldSnapshot` 数据白名单：不改 `UIWorldGeometryReadPort` 字段/schema、不增白名单标记/区域/路由/监听/观察器、不读取文本/表单/业务内容、不增加 DOM 扫描；`uiWorldMove` 仅使用既有 `contentArea/revision/pageEpoch/capturedAt/viewport`（T2 不使用 `regions`，不新增字段）。
- 开关值持久化位置仍为 `wb-pet-feature-flags` v1（`FeatureFlags.ts:7-26,127-159`），与 `wb-pet-settings`（`PetLayer.vue:59,1317-1322`）分离；新增 key 不修改既有 4 个 flag 默认值/语义，旧数据缺 `uiWorldMove` 读取 `false`，损坏/版本不符仍全部关闭。

#### 11.1.2 双开关状态矩阵（必须覆盖四种组合）

> 前提说明：无论开关如何，`settings.enabled=false` 或页面隐藏/Runtime 不可用时均按既有 R1 门控停止；下矩阵默认桌宠启用且页面/Runtime 基础条件满足，聚焦两个 FeatureFlag 的行为。  
> `Observer` 只受 `uiWorldGeometry` + 既有 R1/路由/可见性/桌宠门控控制；T2 `Provider/Consumer` 受 `isSourceEnabled = uiWorldGeometry && uiWorldMove` 控制。

| 组合 | `uiWorldGeometry` | `uiWorldMove` | Observer 行为 | Provider 行为 | Consumer Port 行为 | PetLayer 行为 | Floor/用户行为 |
|---|---|---|---|---|---|---|---|
| **1. 两者都关闭** | `false` | `false` | R1 门控为 false → `teardownAll()`：断开 RO/IO、移除 scroll/resize/visibility/EventBus、取消 timer、清空快照/DOM 引用；`getSnapshot()=null`；无残留监听 | `isSourceEnabled=false`（**在读快照前短路**）：`takeSuggestion` 不调用 `getSnapshot` 返回 `null`；`validateSuggestion` 返回 `feature-disabled`，不生成建议 | 端口可用但无数据/安全 no-op；`take` 返回 `null`、`validate` 返回 `feature-disabled`；不读取快照/不创建 timer/不订阅 | 不调用/不接受世界目标；若存在 `activeWorldMove` 立即取消清 `targetOwner`/`pos.target` 回退 floor；不新增监听/调度器 | 原有 floor 漫游（`settings.roam`、`reduceMotion`、`safeTarget`、原有障碍避让）完全不变；无 Observer 采集 |
| **2. 仅几何感知开启** | `true` | `false` | 按既有 8.2-R1 独立运行：仅现有白名单/路由采集 `contentArea`/白名单区域，R1/路由/页面/可见性/桌宠门控生效；不新增字段/标记/接口 | `isSourceEnabled=false`（move false）：**不调用 `getSnapshot()`、不生成移动建议**；`takeSuggestion=null`，`validateSuggestion=feature-disabled` | `take` 返回 `null`、`validate` 返回 `feature-disabled`；不读取快照/不生成建议/不建立资源 | 取消已有 world 目标（若有）并按 floor 运行；不消费几何；不因 move 关闭影响 Observer/floor；设置面板显示“几何感知开、自主移动关” | Floor 正常（用户主动开启的几何采集按既有独立开关工作）；不产生任何移动建议；用户拖动/关闭/隐藏优先权不变 |
| **3. 仅移动开启** | `false` | `true` | R1 门控为 false（geometry false）→ `teardownAll()`；无采集/无快照/无监听残留；`getSnapshot()=null`；**`uiWorldMove=true` 不会隐式开启 Observer/geometry** | `isSourceEnabled=false`（geometry false）：**不调用 `getSnapshot()`、不生成建议**；`take=null`，`validate=feature-disabled` | `take=null`、`validate=feature-disabled`；不读取快照/无资源；Consent 状态显示 move 开但 geometry 关（功能不可用，不自动改 geometry） | 无 world 移动；若已有 world 目标取消并回退 floor；floor 正常；设置面板明确提示需用户主动开启几何感知才可用；不得自动置 geometry=true | Floor 完全保持既有行为；`uiWorldMove` 值独立持久化，不触发 Observer/不得扩大采集 |
| **4. 两者都开启** | `true` | `true` | 按既有 8.2-R1 + 路由策略运行：只输出既有最小快照字段/白名单；不扩大数据/采集；`pageEpoch/revision/capturedAt` 更新照旧 | `isSourceEnabled=true`：读取 `world.getSnapshot()`，按 §9.1 §14 校验新鲜度/pageEpoch/revision/contentArea/过期；生成单个 `UIWorldMoveSuggestion` 或 null；无 DOM/timer/rAF/持久化 | `takeSuggestion`/`validateSuggestion` 按自然调度/每帧调用；异常隔离返回 null/`provider-error`；不直接读 DOM、不写位置、不暴露 Provider 给 AI/Behavior/Pet2D | 在现有 `scheduleNext()` 本地 walk 分支尝试消费建议；执行前/执行中最终校验（用户门卫/bounds/obstacles/时间/版本/量化边界），通过后复用 `startWalk/loop/arrived`；失效先 `cancelWorldMove` 再回退 floor；用户拖动最高优先 | 原有 floor 保留为无条件回退；无建议/失败/过期/开关关闭取消 world 目标后 floor 正常继续；到达自然结束；不存在第二调度器/第二位置控制者 |

**补充说明**：

- 组合 2 中 Observer 继续工作是用户主动开启 `uiWorldGeometry` 的独立职责；**移动路径（Provider/Consumer/PetLayer 的 world 分支）不得读取/消费快照**。若产品希望“关闭移动同时停止几何采集”，那应由用户同时关闭几何开关或进入独立 8.x 需求评审，不得改变双开关独立性。
- 组合 3 中 `uiWorldMove` 可持久化为 true，但功能必须显示不可用且不产生移动/不读快照；用户随后主动开启 `uiWorldGeometry` 后，组合 4 才在自然调度边界开始工作；反之关闭 `uiWorldGeometry` 即回组合 3 并取消 world 目标/清理 Observer。
- 从组合 4 切到任意其他组合：`uiWorldGeometry` 关闭必须同时触发 Observer R1 清理与 world 目标取消（Provider 返回 feature-disabled/snapshot-unavailable）；`uiWorldMove` 关闭只触发移动链路取消/不读快照，不清理 Observer（除非 geometry 也被关闭）；所有切换不得修改另一开关值。
- **不得扩大 `UIWorldSnapshot` 数据白名单**：T2 只读既有 `contentArea/viewport/revision/pageEpoch/capturedAt`（以及 schemaVersion 校验）；不新增 scan/查询/标记/字段/observer/region 语义；Observer 原永久排除/路由策略/白名单完全不变。

### 11.2 设置面板源码核实与修改影响

#### 11.2.1 源码事实（已逐文件核实，不猜测）

| 项 | 实际位置/事实 | 是否需要修改 |
|---|---|---|
| 设置面板实际组件 | **`frontend/src/components/pet/PetLayer.vue` 内嵌 `<ModalShell>`**（`:1567-1624`）；模板内 `Switch` 来自 `../ui/Switch.vue`（`:15`），`ModalShell` 来自 `../ui/ModalShell.vue`（`:14`）；`petSettingsOpen` 来自 `frontend/src/composables/usePetUi.ts:1-12`（仅共享打开状态，无设置逻辑） | **需要修改 `PetLayer.vue`** 内嵌设置模板增加两行独立开关/说明；**不需要修改** `ModalShell.vue`、`Switch.vue`、`usePetUi.ts`（共享组件已支持现有 `Switch v-model + label` 用法与 `ModalShell` 内容插槽） |
| 现有设置字段与持久化 | `PetLayer.vue:37-46,59,110-135` 的 `settings`：`enabled/roam/muted/character/aiEnabled`；settings watcher `:1317-1322` 只写 `localStorage['wb-pet-settings']` | 不改动其结构/默认值/保存逻辑；新增开关不得写入 `wb-pet-settings`，避免破坏既有设置行为 |
| FeatureFlag 读取/默认 | `frontend/src/living-pet/runtime/FeatureFlags.ts:7-26` `wb-pet-feature-flags` v1 默认 `activity/businessEvents/behaviorPolicy/uiWorldGeometry=false`；`:76-79` `getFlag`；`:127-146` `readFlags`（未知/缺 key 不赋值→默认 false；损坏/版本≠1 全关） | **需要修改** 增加 `uiWorldMove` 默认 false/`createDefaultFlags`/key 列表；不改既有 key 默认/版本/存储 key |
| FeatureFlag 更新/通知 | `FeatureFlags.ts:93-108` `setFlag`（写内存+`persist`+通知订阅者）；`:148-159` `persist` 写 `wb-pet-feature-flags`；`PetRuntimeHost.ts:81,130` 创建并暴露 `features`；`:136-145` 订阅 feature 变化 → `runtime:feature-changed` + `runtime.syncCapabilities()`；`platform/events/types.ts:122-125` `PET_FEATURE_KEYS`；`App.vue:53` DEV 窗口 `setFeatureFlag` 调试入口 | **需要修改** `platform/events/types.ts` 增 `uiWorldMove` 到 `PET_FEATURE_KEYS`；`FeatureFlags.ts` 增对应默认；`PetRuntimeHost.ts` 注入两个开关的只读/单开关 Consent Port；不改 EventBus 事件类型/载荷；`App.vue` 无需修改（DEV hook 自动覆盖新 key） |
| 现有 UI 开关现状 | `PetLayer.vue:1579-1612` 只有 `enabled/roam/aiEnabled/muted` 四个 Switch；**当前设置面板没有 `uiWorldGeometry` 开关/说明，也没有 `uiWorldMove`**；生产 UI 无 `setFlag/getFlag` 调用，仅 `App.vue:53` DEV hook | 按本次要求，**两个独立开关都在现有设置面板中新增**；需要修改 `PetLayer.vue`；不新建设置组件/不新建业务文件（Consent Port 放在已新增白名单文件 `UIWorldMoveSuggestion.ts` 中） |
| 两开关 UI 与 FeatureFlags 解耦入口 | PetLayer 不 import Host/FeatureFlags；由 Host 创建/注册极窄 **`UIWorldFeatureConsentPort`**（在 `UIWorldMoveSuggestion.ts` 内定义接口与单槽注册/Consumer）：仅暴露 `getGeometryEnabled/setGeometryEnabled/getMoveEnabled/setMoveEnabled/subscribe`；Host 注入 `features.getFlag/setFlag/subscribe` 对 `uiWorldGeometry`、`uiWorldMove` 的映射；PetLayer 设置面板通过该 Port 读取/用户主动切换/清理订阅；Port 不可用时开关显示关闭且禁用，不自动开启/不直接改 localStorage | **不新增业务文件**；扩展新文件 `UIWorldMoveSuggestion.ts` 与 `PetRuntimeHost.ts`；无需修改 `usePetUi.ts`/`Switch.vue`/`ModalShell.vue` |

#### 11.2.2 新增两个开关对既有设置行为的影响评估

- **不破坏既有设置字段/存储**：两开关走 `wb-pet-feature-flags` v1，不改 `settings` reactive、不写 `wb-pet-settings`、不改 `enabled/roam/aiEnabled/muted/character` 含义/默认值/保存时机。
- **既有用户默认行为不变**：两个新 UI 开关初始均 false；老用户升级后两个开关读取为 false，原有 floor 漫游/设置行为/默认关闭不变；旧 `wb-pet-feature-flags` 内容中既有 4 个 flag 值保持不变（`readFlags`/`persist` 只增 key 不改旧值，版本仍 v1）。
- **`uiWorldGeometry` 首次进入用户设置面板**：这是按本任务“用户必须分别理解并主动控制几何感知和自主移动”的必要新增；不改变 `uiWorldGeometry` 默认 false/既有 R1 采集策略/永久排除/路由白名单/快照字段；用户关闭时按既有 `setFlag` → Host 订阅 → `runtime.syncCapabilities()` → Observer R1 `teardownAll()` 停止采集；开启时仍需满足既有 R1/路由/页面/桌宠门控。
- **新增开关 DOM 对设置面板/测试的影响**：在 `pet-settings` 内追加两行说明+Switch，不改原四行控件绑定/顺序语义；既有设置面板相关 UI 测试需补充选择器/断言（不能弱化原断言）；`ModalShell`/`Switch` 不修改；新增 `uiWorldMove` 键会改变 `PET_FEATURE_KEYS`/FeatureFlags map，涉及既有 flags 断言需最小同步并保留原语义，需在 9.2B 测试与审批中确认。
- **Consent Port 生命周期**：Host 创建/注册（与 Provider 一起）→ PetLayer setup 创建只读 Consumer；PetLayer 卸载时仅 `dispose` consumer（不注销 Host port）；Host 销毁/替换时注销 Port + Provider；Port 仅操作 `uiWorldGeometry`/`uiWorldMove` 两键，不暴露其他 flags、不接触业务数据/DOM/存储直接读写；写入一律经 `features.setFlag` 保证 v1 持久化/通知/兼容。

#### 11.2.3 白名单外文件核实结论

- 设置面板真实组件是已在白名单中的 `PetLayer.vue`，**无需新增额外设置组件文件**；Consent Port 放入已计划新增的 `UIWorldMoveSuggestion.ts`，**不新增第二个业务模块文件**。
- 仍需原白名单之外的文件（与 §10.3 一致，按阶段归属见 §11.3）：T-B 测试目录/legacy 迁移文件、`Makefile`（新增 `test-pet`）、可选 `frontend/package.json`（仅 script）、CI workflow（单独审批）；无其他隐藏修改需求。

### 11.3 分阶段实施：9.2A 测试基础设施 / 9.2B T2 世界移动功能

> **正式拆分**：阶段 9.2A 与 9.2B 独立审批、独立验收；**9.2A 验收不通过，不得进入 9.2B**。9.2A 授权不等于 9.2B 授权。

#### 11.3.1 阶段 9.2A：测试基础设施（无任何业务功能修改）

**目标**：建立仓库内桌宠测试目录，迁移并验证既有桌宠测试，接入 `make test-pet`，明确 Python/`websockets`/Chrome CDP 运行环境依赖；CI workflow 单独列审批。**不修改任何业务功能、FeatureFlag、设置面板、Observer、PetLayer、PetRuntimeHost。**

**9.2A 文件白名单（精确）**

| 文件/路径 | 动作 | 允许内容 | 限制 |
|---|---|---|---|
| `frontend/tests/pet/legacy/**` | 新增（迁移测试文件） | 将 `/tmp` 中阶段 7.1/7.2/7.3/8.2/8.2-R1 关键测试脚本/runner/fixture 盘点后迁入仓库（原断言不得弱化/删除；具体原文件名在 9.2A 开始前盘点确认） | 仅测试资产；不改业务代码；不把关键测试唯一副本留在 `/tmp`；不引入业务依赖 |
| `frontend/tests/pet/run_pet_tests.py`（或等价 9.2A 统一编排脚本） | 新增（测试工具） | 启动/清理 Vite/无头 Chrome；执行仓库内 legacy 测试；汇总结果、失败非零退出；管理临时 profile | 仅测试工具，无业务/FeatureFlag/DOM 业务逻辑；不装依赖 |
| `Makefile` | 修改 | 新增 `test-pet` target（调用仓库 9.2A runner；可预留 9.2B stage9_2 发现）；保留现有 `test`（Go）语义不变 | 不改变既有 `test/check` 的 Go 语义；如需改 `check` 需额外批准 |
| `frontend/package.json` | **可选**（需批准） | 仅可新增 `test:pet` script 指向仓库 runner | 不新增/修改 dependencies/devDependencies；不修改 lockfile |
| `.github/workflows/pet-tests.yml`（或组织现有 CI 平台等价配置） | **CI workflow 单独审批，不默认包含在 9.2A 授权内** | 如批准：CI checkout/setup Node+pnpm+Python+Chrome、`pnpm install --frozen-lockfile`、`make test`、`make test-pet`、`pnpm build` | 新文件/平台待批准；未批准前不得声称 CI 已接入；不自行安装外部环境/依赖 |

**9.2A 明确禁止**：不修改 `frontend/src/living-pet/**`、`frontend/src/components/pet/PetLayer.vue`、`frontend/src/platform/events/types.ts`、FeatureFlags、设置面板、任何业务文件/配置依赖（除批准 script/Makefile 测试接入）；不新增 FeatureFlag；不开始 9.2B 测试/业务代码；不恢复 3D。

**9.2A 运行命令/环境要求**：
- 命令：`make test`（Go 回归不变）；`make test-pet`（仓库内 legacy 测试，启动/清理 Vite + 无头 Chrome，失败非零退出）；`cd frontend && pnpm build`（UI Token + vue-tsc + vite build）。
- 显式运行环境：Node/pnpm（现有 Vite 环境）、Python3 + Python `websockets`、Chrome/Chromium 无头浏览器（CDP）；这些外部工具依赖需写入 9.2A 测试文档/README 并作为验收环境前提；不新增 npm 依赖，不安装；CI 环境若缺这些需另行审批。
- CI：workflow 单独审批；未获批时 9.2A 仅在仓库 + 本机流程可复现，CI 接入为 UNKNOWN/未完成，不得谎称已接入。

**9.2A 测试与验收标准**：
1. `frontend/tests/pet/legacy/**` 仓库内包含 7.1/7.2/7.3/8.2/8.2-R1 关键测试，内容/断言与原脚本等价、不弱化；关键测试不再仅存在 `/tmp`。
2. `make test-pet` 从干净环境仅使用仓库内测试文件执行全部 legacy 测试并通过：7.1 核心 50/50、UI 14/14；7.2 83/83、29/29；7.3 91/91、20/20；8.2 58/58、18/18；8.2-R1 84/84、23/23（沿用既有测试口径；无头 Chrome UI 的业务 API 仍为 mock，明确不宣称真实后端/人工浏览器）。
3. 失败时 `make test-pet` 非零退出，自动清理 Vite/Chrome 进程及临时 profile；重复运行通过；无 `/tmp` 关键测试唯一依赖。
4. `make test` Go 语义/结果不变；`cd frontend && pnpm build` 通过；无业务代码/FeatureFlag/设置面板/依赖/lock 变化（除批准 `Makefile`/可选 script）。
5. 9.2A 验收报告/记录（可放实施报告）列明环境依赖、命令、测试结果、CI workflow 是否获批/未完成状态；**9.2A 任一验收项未通过，禁止进入 9.2B**。

**9.2A 单独授权**：**可以且建议单独获得实施授权**（前提：批准 9.2A 文件白名单/可选 script 与外部测试环境 Python/websockets/Chrome 要求；CI workflow 可单独审批，不阻塞 9.2A 本地验收但必须记录 CI 状态）。9.2A 不触碰业务功能/开关/设置 UI，风险限于测试代码与 Makefile。

#### 11.3.2 阶段 9.2B：T2 世界移动功能（严格遵循 9.1 设计）

**目标**：在 9.2A 通过后实施 T2/B-lite 最小自主移动闭环：现有快照 → 单目标建议 → 独立 Provider + 只读 Consumer Port → PetLayer 最终校验 → 复用现有 `startWalk/loop/arrived` → floor 回退；同时按 §11.1/§11.2 实现双开关/consent（两个独立设置面板开关，默认 false、v1 兼容、无自动开启/无采集扩大）。**不引入 SurfaceGraph/PathPlanner/跨表面移动/AI 几何决策/第二调度器/第二位置控制者；不改 Observer/白名单/字段。**

**9.2B 文件白名单（精确）**

| 文件 | 动作 | 允许内容 | 限制 |
|---|---|---|---|
| `frontend/src/living-pet/world/UIWorldMoveSuggestion.ts` | 新增（唯一新增业务文件） | 建议/校验类型、单槽 Provider 工厂/注册、只读 Consumer Port、`UIWorldFeatureConsentPort` 接口/单槽注册/Consumer；Provider 注入只读 `getSnapshot` 与 `isSourceEnabled = uiWorldGeometry && uiWorldMove`；无状态/无 timer/rAF/DOM/存储/网络 | 不 import Host/PetLayer/UIWorldObserver 运行时/Vue/DOM/FeatureFlags；不做多消费者/命令总线；不扩大快照字段/白名单 |
| `frontend/src/living-pet/runtime/PetRuntimeHost.ts` | 修改 | 创建/注册 Provider 与 Consent Port（注入 `features` 的 `uiWorldGeometry`/`uiWorldMove` getter/setter/subscribe 映射）；Host 替换/销毁 cleanup（identity+generation、WeakMap，清理先于/同序 runtime.destroy） | 不改 PetRuntime 生命周期语义；不向 PetLayer 传 Host/World；不新增调度/轮询/DOM |
| `frontend/src/components/pet/PetLayer.vue` | 修改（范围受限） | 创建/销毁 Consumer Port 与 Consent Consumer；按 §11.2 在现有 `ModalShell` 设置面板 `:1567-1624` 新增两个独立开关/说明（几何感知 `uiWorldGeometry`、自主移动 `uiWorldMove`，均默认关闭/用户主动开启/显示依赖关系）；仅在现有 `scheduleNext()` 本地 walk 分支消费建议；`activeWorldMove`/`targetOwner` 不变量、校验/取消/floor 回退/用户优先权/reducedMotion 动态监听 | 不直接 import/读写 FeatureFlags/Host/UIWorldObserver；不修改物理/位置/拖拽/边界/动画规则；不改原四行设置绑定与 `wb-pet-settings` 结构/保存；不新增第二调度器/位置写者；不改 Pet2D/AI/Behavior |
| `frontend/src/living-pet/runtime/FeatureFlags.ts` | 修改 | 增加 `uiWorldMove` 默认 false 映射/读取/持久化（v1 兼容）；保持既有 4 flag 默认值/语义/存储 key/version；不改旧用户 flag 值 | 不改 `wb-pet-feature-flags` 结构/版本；不自动修改 flags；不写 `wb-pet-settings` |
| `frontend/src/platform/events/types.ts` | 修改 | `PET_FEATURE_KEYS`/类型联合增加 `uiWorldMove`（注释更新） | 不新增/修改任何 EventBus 事件类型/载荷；不改其他键/事件语义 |
| `frontend/tests/pet/stage9_2/**` | 新增（测试文件） | 9.2B 核心/UI 测试及 runner：§9.1 §14.5 12 项、双开关四组合矩阵、设置面板两开关/说明/不自动开启/flags 持久化、Provider/Consumer/Consent 生命周期/异常/依赖方向、单控制者/floor 回退/关闭 Observer 无残留/隐私/性能 | 不弱化 9.2A legacy 测试；测试文件入仓、`/tmp` 不作唯一副本；明确 mock/真实浏览器边界；不默认启用用户 flag |
| `frontend/tests/pet/run_pet_tests.py`、`Makefile` | 修改（9.2A 已批准文件） | 将 `stage9_2` 测试加入 `make test-pet` 执行范围（保持 legacy 回归同跑） | 不改 `make test` Go 语义；不新增依赖/目录白名单外文件 |
| `frontend/package.json` | 可选（仅当 9.2A 已批准 script 白名单） | 如已批准 `test:pet`，可保持/扩展指向 runner | 不新增依赖/不改 lock |
| `frontend/src/pet2d/docs/STAGE9_2_IMPLEMENTATION_REPORT.md` | 新增（文档） | 实施报告：文件/契约/双开关矩阵/测试/构建/隐私/性能/回滚/UNKNOWN | 不夸大 mock/浏览器边界 |
| `CHANGELOG.md` | 可选（文档） | 按项目惯例追加条目 | 不改版本/依赖 |

**9.2B 明确禁止**：`UIWorldObserver.ts/UIWorldSnapshot.ts/UIWorldPolicy.ts/UIWorldRegion.ts`、Adapter、Pet2D/素材/AI/Behavior/Awareness、Go/SQLite/API/后端、配置/依赖/lock（除已批准 script）、V2.1 架构文档、8.3 决策、3D/`pet.glb`；不引入 SurfaceGraph/PathPlanner/CollisionDetector/跨表面/攀爬/Modal 避让/AI 几何输入/第二调度器/第二位置控制者/额外 EventBus 事件/新 DOM 标记或采集字段。

**9.2B 测试与验收标准**（全部通过才算阶段完成）：
1. 前置：9.2A 已验收通过且其仓库测试基线可运行；fail → 不得开始/继续 9.2B。
2. 既有回归：7.1/7.2/7.3/8.2/8.2-R1 全部通过（从仓库 `make test-pet` 执行，含 9.2B 新测试同跑）；`make test`、`vue-tsc --noEmit`、UI Token、`pnpm build` 通过。
3. §9.1 §14.5 全部 12 项场景通过并标记 PASS/FAIL（未执行不得 PASS）；双开关 §11.1.2 四组合矩阵所有 Observer/Provider/Consumer/PetLayer/floor 断言通过；`uiWorldGeometry`/`uiWorldMove` 默认 false、独立、持久化 v1 兼容、缺 key/损坏回退 false；关闭/开启/刷新桌宠不改任一开关；开启 `uiWorldMove` 不隐式开启 geometry；geometry=false 时 move 不可用、无快照读取/建议/移动；move=false 时无 getSnapshot/无建议/取消已有 world 目标、floor 完全不受影响；两开关关闭时 Observer 无残留（`teardownAll` 资源断言）。
4. 设置面板：两开关均在现有 `PetLayer.vue` 设置面板显示独立说明与用户主动开启入口，初始关闭；Consent Port 仅映射这两键、不写 `wb-pet-settings`、不改旧 flags；开关切换后 flags 存储 v1 保持、关闭/刷新/桌宠关闭不自动改；界面提示组合 3 移动不可用；无 Port/异常时不自动开启。旧设置字段/行为/默认值不破坏。
5. 单控制者/生命周期：仅 PetLayer 写 `pos`/控制目标（`targetOwner` 唯一、最多一个 `pos.target`、无 floor/world 竞争、无第二调度器/rAF/timer）；Provider/Consumer/Consent 创建、注销、销毁顺序与异常/旧 Host cleanup 测试通过；关闭桌宠同步 R1 Observer 清理 + PetLayer 取消目标，Observer 无残留；测试失败时回滚按 §10.4.3 恢复基线。
6. 隐私/安全/性能：不扩大 `UIWorldSnapshot` 白名单/采集字段/标记/路由；无文本/表单/业务数据/DOM 新扫描/网络/AI/Behavior/Pet2D/EventBus/持久化几何；Provider/Consumer 不直接读 DOM；性能基准满足标定阈值（take≤1ms、validate≤0.2ms 目标、零新增持续资源/DOM 读取；未达标记录并重新审批，不得带病通过）；不新增 npm 依赖/lock 改动（除非另获批）；不恢复 3D。
7. 报告：`STAGE9_2_IMPLEMENTATION_REPORT.md` 记录所有改动/测试/构建结果/双开关矩阵/回滚/UNKNOWN，真实区分核心 browser fixture、无头 Chrome UI（业务 API mock）与未执行的真实后端/人工浏览器。

### 11.4 更新后的准入闸门 A–G 与最终建议

| 闸门 | 最终状态 | 9.2A 状态 | 9.2B 状态 |
|---|---|---|---|
| A 范围锁定 | **PASS（待人工签署）** | 仅测试基础设施；无业务功能/开关/设置改动 | 严格 T2/B-lite + 双开关/consent UI；排除 SurfaceGraph/PathPlanner/跨表面/AI/3D/pinch/CSS transform；8.3 维持 DEFERRED；3D 删除保持 |
| B 文件范围 | **CONDITIONAL（分阶段授权）** | 白名单见 §11.3.1（`frontend/tests/pet/legacy/**`、runner、`Makefile`；可选 package script 待批；CI workflow 单独审批）；**无业务文件** | 白名单见 §11.3.2（5 业务文件 + `frontend/tests/pet/stage9_2/**` 等）；未批准不得扩围 |
| C 接口契约 | **PASS（设计冻结，待人工签署）** | 无接口契约变更（仅迁移测试） | §9.1 §14 + §11.1/§11.2：Provider/Consumer/Consent Port、双开关独立、feature-disabled、revision 重校验、坐标/量化、floor/world 状态机、单控制者/单调度器 |
| D FeatureFlag / consent | **PASS（最终契约与源码核实）/ PENDING（文案隐私人工签署）** | 9.2A 不修改任何 FeatureFlag/设置面板 | `uiWorldGeometry` + `uiWorldMove` 独立默认 false、v1 兼容；设置面板两开关+说明+用户主动控制；开启 move 不隐式开 geometry；关闭/刷新/桌宠不改 flags；geometry 关移动不可用；move 关无快照读取/无建议/取消目标且 floor 不受影响；不扩大快照白名单；旧设置行为不破坏（源码见 §11.2） |
| E 测试方案/T-B | **9.2A CONDITIONAL/PENDING 审批；9.2B 待 9.2A 验收** | T-B 选定：仓库 legacy 测试 + `make test-pet`；环境依赖 Python/`websockets`/Chrome CDP 需接受；CI workflow 单独审批；无新增 npm 依赖 | 复用 9.2A 仓库测试流程 + 新增 `stage9_2` 核心/UI；CI 状态以已批准 workflow 为准；测试真实性/不弱化 legacy 基线 |
| F 回滚预案 | **PASS（待人工签署）** | 仅回退测试/Makefile 改动；不影响业务/基线 | 双开关运行期止损+业务文件回退；按 §11.1 清理对应资源；测试失败恢复基线；floor 回退与调用清理顺序按 §10.4 |
| G 验收与人工授权 | **PENDING** | **可单独进入实施授权**（建议批准；待白名单/环境人工签署） | **不可自动获得授权**；必须满足下方额外条件并另行人工授权 |

**9.2A 是否可以单独获得实施授权？**  
**可以，且建议单独授权实施 9.2A。** 9.2A 仅涉及仓库测试目录/迁移测试/runner/`Makefile`（可选 package script），不修改任何业务代码、FeatureFlag、设置面板或运行逻辑；前提是人工批准 9.2A 文件白名单并接受 Python/`websockets`/Chrome CDP 外部测试环境；CI workflow 可单独审批（不阻塞 9.2A 本地仓库流程验收，但 CI 未批准前不得声称 CI 已接入）。本任务不授予实施权限。

**9.2B 必须满足的额外授权条件**：
1. **9.2A 已验收通过**（仓库内 legacy 测试全部通过、`make test-pet` 可用；9.2A 未通过严禁进入 9.2B）。
2. 人工批准 9.2B 文件白名单（§11.3.2）与 T2 范围；不扩大 SurfaceGraph/PathPlanner/跨表面/Modal/AI/采集/白名单/快照字段。
3. 人工批准双开关/consent 最终实现与设置面板**两开关说明文案/用户主动入口/隐私评审**（包括 `uiWorldGeometry` 首次用户可见、`uiWorldMove` 不扩大采集声明、旧设置行为不破坏）。
4. 明确测试/CI/运行环境方案（9.2A 基线；若 CI workflow 需作为 9.2B 验收条件需先批准/可用；不新增依赖，如必需新依赖另行审批）。
5. 接受并关闭/验证剩余 UNKNOWN（§11.5）：真实性能/新鲜度/TTL/padding 阈值、reducedMotion 动态、真实浏览器/真实后端边界等；性能阈值和验收方式确认。
6. 人工最终书面授权阶段 9.2B 实施（9.2A 授权不视为 9.2B 授权）；当前**不满足**上述全部条件，**阶段 9.2B 未获授权**。

### 11.5 剩余 UNKNOWN（最终补充范围）

| # | UNKNOWN | 说明/关闭条件 |
|---|---|---|
| 1 | 9.2A legacy 测试迁移清单/工作量 | `/tmp` 中 7.1/7.2/7.3/8.2/8.2-R1 脚本精确清单/版本需 9.2A 开始时逐一盘点并迁入 `frontend/tests/pet/legacy/`；不弱化断言；完成前 9.2A 不能验收 |
| 2 | 9.2A 测试环境/CI workflow 审批 | Python3 + `websockets` + Chrome CDP 外部依赖的 CI provisioning/镜像方式；`.github/workflows/pet-tests.yml` 或其他平台配置是否批准；未批准时 CI 接入 UNKNOWN；不自行安装 |
| 3 | 是否有意引入新 npm 依赖 | 当前零新增 npm 依赖方案；若 CI/组织禁止 Python/系统 Chrome 而要求 Node 测试框架/Playwright 等，需单独审批依赖与 lock 变更；当前未安装 |
| 4 | 设置面板双开关文案/隐私审批 | 两个开关说明需明确“几何感知现有白名单不变/不扩大采集”“自主移动仅在内容区选单目标、不读文本/业务数据、默认关闭、可撤回”；`uiWorldGeometry` 首次用户可见的文案/影响需产品/隐私确认；源码路径已核实（§11.2），实现/测试仍需 9.2B 验证 |
| 5 | `uiWorldGeometry` UI 变更回归影响 | 现有 8.2 测试/用户设置无该 UI，新增 UI 后需 9.2B 测试确保默认 false/既有 flags 值不变/关闭后 Observer 清理/无新采集；未实施前为 UNKNOWN |
| 6 | `UIWorldMoveSuggestion`/Consent/Provider 实现与测试 | 注册失败/异常/旧 Host cleanup/Consumer dispose/依赖方向/无循环依赖均设计，但无实现代码可验证；9.2B 测试关闭 |
| 7 | 性能/新鲜度/体验阈值 | MAX_SNAPSHOT_AGE_MS/TTL/padding/到达预算实际数值、真实滚动/resize/视觉边界、revision 重校验性能、无事件页面快照老化可用性均需 9.2B 实测标定；未测前 UNKNOWN |
| 8 | 真实用户价值与真实环境 | 无用户研究证明内容区移动价值；真实后端/人工桌面浏览器未验收（沿用 8.2）；pinch zoom/CSS transform/visualViewport 排除且 UNKNOWN；不得将无头 Chrome+API mock 当真实后端端到端 |
| 9 | reducedMotion 动态监听 | 当前仅初始化读 `matchMedia`；9.2B 需新增 change 监听/清理并测试；未实现前 UNKNOWN |

**最终准入建议**：**建议先单独批准并实施阶段 9.2A（测试基础设施，不涉业务/开关/设置 UI），9.2B 暂不批准/不授权**；待 9.2A 全部验收通过、并满足 §11.4 的 9.2B 额外批准条件（9.2B 白名单、双开关/consent 文案与隐私、测试/环境方案、UNKNOWN 接受与人工书面授权）后，再批准 9.2B 实施。当前仍是“可进入审批、未授权实施”状态；本任务仅修改本 checklist 文档，未修改代码/测试/配置/依赖/FeatureFlag/设置面板，未创建测试文件或模块，未修改 8.3 决策或 V2.1 架构文档，未开始 9.2A/9.2B 实施，未提交、推送、部署。已停止，等待人工审批。
