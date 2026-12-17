# 阶段 9.2B 实施报告：T2 UI World 自主移动功能

> 日期：2026-12-17  
> 仓库根目录：`/data/workspace/tmp/workbench`  
> 授权范围：阶段 9.2B（T2 / B-lite 世界移动功能）；人工正式授权实施；未提交、未推送、未部署。  
> 依据：`frontend/src/pet2d/docs/STAGE9_1_DESIGN_REPORT.md`（含 §14）、`STAGE9_2_IMPLEMENTATION_ADMISSION_CHECKLIST.md`（含 §11）、`docs/LIVING_PET_ARCHITECTURE_V2.md`、`frontend/tests/pet/README.md`。  
> 阶段状态：阶段 8.3 保持 `DEFERRED / NOT IMPLEMENTED`；阶段 9.2A 测试基础设施已落地；阶段 9.2B 本报告交付待人工审核。3D 桌宠保持删除；未接 Go/SQLite/后端 API、SurfaceGraph/PathPlanner/跨表面/AI 世界决策/Modal 避让；未新增 npm/Python 项目依赖；未创建 CI workflow；未修改 V2.1 或 8.3 决策。

---

## 1. 实施结果摘要

已按阶段 9.1 方案 B / T2 B-lite 实现最小自主移动闭环：

```text
UIWorldObserver（既有快照，不改白名单/字段）
  → world.getSnapshot()（仅 Host 注入的 Provider 读取）
  → UIWorldMoveSuggestionProvider（单槽注册，纯数据单目标建议/校验）
  → PetLayer Consumer Port（只读）
  → PetLayer 最终校验（门卫/bounds/obstacles/时间/版本/量化边界）
  → 复用现有 startWalk() / loop() / arrived()
  → 任意失效/关闭/用户交互先清理旧目标，再回退现有 floor/idle
```

- PetLayer 仍是唯一位置、物理、边界、用户交互权威；Provider/Consumer/Host 不写 `pos`/`pos.target`、不调用 `startWalk`、不创建 timer/rAF/第二调度器。
- 双开关 `uiWorldGeometry` / `uiWorldMove` 独立、默认均 `false`，v1 存储兼容，用户可在现有设置面板分别主动控制。
- 关闭任一开关立即停止对应职责：`uiWorldMove=false` 不读快照/不生成建议/取消已有 world 目标；`uiWorldGeometry=false` 停止 Observer 并清资源；原有 floor 漫游在 `uiWorldMove=false` 时不受影响。
- 9.2B 核心 35/35、真实 App UI 24/24 通过；既有 7.1/7.2/7.3/8.2/8.2-R1 470/470 全部回归通过；`make test-pet` 共 **12/12 测试、529/529 断言通过**；`vue-tsc --noEmit`、UI Token 门禁、`pnpm build` 通过。

### 1.1 实际源码路径与任务书路径差异（以源码真实路径为准）

| 任务书列出的路径 | 实际实现路径 | 说明 |
|---|---|---|
| `frontend/src/living-pet/PetRuntimeHost.ts` | **`frontend/src/living-pet/runtime/PetRuntimeHost.ts`** | 源文件实际位于 `runtime/`，修改此文件；未在 `living-pet/` 根目录新建文件 |
| `frontend/src/living-pet/platform/FeatureFlags.ts` | **`frontend/src/living-pet/runtime/FeatureFlags.ts`** | FeatureFlags 实际在 `runtime/` |
| `frontend/src/living-pet/platform/events/types.ts` | **`frontend/src/platform/events/types.ts`** | 事件类型/`PET_FEATURE_KEYS` 实际在 `src/platform/events/` |
| `frontend/src/living-pet/world/UIWorldMoveSuggestion.ts` | 同路径（新增） | — |
| `frontend/src/components/pet/PetLayer.vue` | 同路径（修改） | — |

---

## 2. 修改文件清单

### 2.1 业务文件（严格按授权白名单，共 5 个）

| 文件 | 动作 | 实现内容 |
|---|---|---|
| `frontend/src/living-pet/world/UIWorldMoveSuggestion.ts` | **新增** | 建议/校验契约类型、`createUIWorldMoveSuggestionProvider`、单槽注册（identity+generation）、只读 `createUIWorldMoveConsumer`、双开关 `UIWorldFeatureConsentProvider`/`createUIWorldFeatureConsentConsumer`；纯数据、无 DOM/timer/rAF/存储/网络，不依赖 Host/PetLayer/FeatureFlags/UIWorldObserver 运行时 |
| `frontend/src/living-pet/runtime/PetRuntimeHost.ts` | 修改 | 创建唯一 Provider（注入 `world.getSnapshot()` 只读闭包与 `uiWorldGeometry && uiWorldMove` 源开关检查）与 Consent Provider（映射两开关 getter/setter/subscribe）；注册；WeakMap cleanup 在旧 Host 替换与 `destroyPetRuntimeHost` 中先注销 Provider/Consent，再清理其他订阅并销毁 Runtime；无新调度器/接口堆叠 |
| `frontend/src/components/pet/PetLayer.vue` | 修改 | 引入只读 Consumer/Consent Port；实现 `targetOwner`（none/floor/world）与单槽 `activeWorldMove`；执行前/执行中校验（pageEpoch/revision/contentArea/capturedAt/TTL/bounds/obstacles/用户门卫/到达预算）；复用现有 `startWalk`/`loop`/`arrived`；取消钩子（拖动/菜单/关闭/隐藏/路由/resize/reducedMotion/Provider 异常/卸载/障碍）；设置面板双开关+隐私说明；`reducedMotion` 动态监听；DEV 只读诊断 `window.__petWorldMove` |
| `frontend/src/living-pet/runtime/FeatureFlags.ts` | 修改 | 新增 `uiWorldMove` 默认 `false`/默认映射；保持 `wb-pet-feature-flags` v1 结构、版本、既有 4 个 flag 默认值与语义不变 |
| `frontend/src/platform/events/types.ts` | 修改 | `PET_FEATURE_KEYS`/类型联合增加 `uiWorldMove`；未新增 EventBus 事件/载荷类型 |

### 2.2 测试文件与测试基础设施改动（必要测试同步，需在审核中确认）

| 文件 | 动作 | 说明 |
|---|---|---|
| `frontend/tests/pet/stage9_2/stage9_2_core_test.js` | 新增 | 35 项核心模块/真实 Host 集成断言 |
| `frontend/tests/pet/stage9_2/run_stage9_2_core_test.py` | 新增 | 9.2B core CDP runner（仓库内 JS、`PET_TEST_RESULT_DIR`、非零退出码） |
| `frontend/tests/pet/stage9_2/test_stage9_2_ui.py` | 新增 | 24 项真实 App（无头 Chrome + 业务 API mock）集成断言 |
| `frontend/tests/pet/run_pet_tests.py` | 修改（必要接入） | 测试注册表增加 `9.2:core`（35）/`9.2:ui`（24），使 `make test-pet` 复用既有统一入口；未改测试执行/失败语义 |
| `frontend/tests/pet/legacy/stage7_2/pet7_2_core_test.js`、`stage7_2/test_pet7_2_ui.py`、`stage7_3/pet7_3_core_test.js`、`stage7_3/test_pet7_3_ui.py`、`stage8_2/pet8_2_core_test.js`、`stage8_2/test_pet8_2_ui.py` | 修改（必要测试契约同步） | 仅将原精确 4 键 `PET_FEATURE_KEYS`/持久化 flags 期望更新为包含新键 `uiWorldMove`（值 false）的 5 键；未删除/跳过/弱化任何断言；未修改 JS/Python 测试逻辑或业务代码（见 §6.3 说明） |

> 说明：`frontend/tests/pet/run_pet_tests.py` 与旧测试键集合预期属于任务书测试白名单之外的测试侧必要同步：若不注册新测试，`make test-pet` 无法执行 9.2B 测试；若不更新旧测试精确键集合，新增 `uiWorldMove` 必然使既有 7.2/7.3/8.2 精确键断言失败。已保持测试断言强度不变，特此如实报告，请审核确认；无生产业务代码越界。  
> 9.2A 已交付的 `Makefile` `test-pet` target 本阶段未再修改。

### 2.3 报告文件

- 新增：`frontend/src/pet2d/docs/STAGE9_2_IMPLEMENTATION_REPORT.md`（本文件）。

---

## 3. 关键实现说明

### 3.1 Provider / Consumer / Consent 接口

契约位于 `frontend/src/living-pet/world/UIWorldMoveSuggestion.ts`：

- `UIWorldMoveSuggestion`：`schemaVersion:1`、`kind:'single-target'`、`target {x,y}`（宠物左上角、viewport CSS px）、`sourcePageEpoch/sourceRevision/sourceCapturedAt/createdAt/expiresAt`；冻结纯数据，不持久化/不日志/不传 AI/Behavior/Pet2D/EventBus。
- `UIWorldMoveValidationRequest`：`mode:'start'|'move'|'revalidate'`、`now`、`petWidth/petHeight/padding`、`acceptedRevision?`；返回 `{ok:true, revision, pageEpoch, capturedAt, revalidated}` 或 `{ok:false, reason}`。
- `UIWorldMoveSuggestionProvider`：`takeSuggestion`、`validateSuggestion`；`createUIWorldMoveSuggestionProvider({ getSnapshot, isSourceEnabled, maxSnapshotAgeMs, suggestionTtlMs, random? })`。**source 开关关闭时在 `getSnapshot()` 之前短路**：`takeSuggestion=null`、`validateSuggestion=feature-disabled`，不读取快照。
- 单槽注册：`registerUIWorldMoveSuggestionProvider` / `registerUIWorldFeatureConsentProvider`，identity+generation 保证旧 Host cleanup 不会误删新 Provider；无效 Provider 返回 `ok:false` 且不覆盖现有有效 Provider；异常隔离，不抛到 UI。
- 只读 Consumer：`createUIWorldMoveConsumer()` 每次调用解析当前 Provider，Provider 异常返回 `null`/`provider-error`；`dispose()` 后永久 no-op（`no-provider`）；不提供位置/写接口。
- Consent Port：`createUIWorldFeatureConsentConsumer()` 仅暴露 `uiWorldGeometry`/`uiWorldMove` 读取、独立设置、订阅、`isAvailable`、`dispose`；PetLayer 不直接 import Host/World/FeatureFlags。
- Host 生命周期（`PetRuntimeHost.ts`）：
  - `ensurePetRuntimeHost` 中创建 Provider 与 Consent Provider，注册，登记 WeakMap cleanup；
  - 替换旧 Host / `destroyPetRuntimeHost` 先 `disposeHostWorldMoveResources(host)`（先注销 Provider、再注销 Consent），再清理 feature/behavior/petState 订阅，最后 `runtime.destroy()`；
  - 测试验证 Host 销毁后新 Consumer 返回 `no-provider`、Consent 不可用、FeatureFlags listener 归零。

### 3.2 双开关与 consent

- FeatureFlags：`uiWorldMove` 加入 `PET_FEATURE_KEYS`/默认 flags，默认 `false`；`wb-pet-feature-flags` 保持 v1，读取旧数据缺 key 默认 false，损坏/版本不符全部关闭，读取严格布尔；既有 4 个 flag 语义/默认值不变。
- 设置面板（`PetLayer.vue` 现有 `ModalShell` 内）：
  - 新增 **页面几何感知**（`uiWorldGeometry`）与 **内容区自主移动**（`uiWorldMove`）两个独立 Switch；文案明确说明：仅读取布局边界/沿用现有白名单/不读文本/表单/业务数据；移动仅在内容区域选择单个目标、不扩大几何采集、需同时开启几何感知；默认关闭。
  - 两开关分别绑定 Consent Port 的 getter/setter；`uiWorldMove` 开启不会自动开启 `uiWorldGeometry`；开关不可用（无 Consent Provider）时显示关闭且禁用、不自动写入。
  - `wb-pet-settings` 结构/保存逻辑未被本次功能开关改动；开关值仅存于 `wb-pet-feature-flags` v1；关闭/开启桌宠、刷新页面不改开关。
- 行为矩阵（测试均覆盖）：
  - 均关：Observer 停止/快照 null；Provider 不读快照；无建议/world 目标；floor 不受影响。
  - 仅几何：Observer 按既有 R1/路由运行；移动关闭不读快照、不生成建议、取消 world 目标、保留既有采集；floor 正常。
  - 仅移动：Observer 因 geometry=false 停止；Provider 源关闭不读快照/不生成建议；PetLayer 无 world 移动并回退 floor；不自动开启 geometry。
  - 双开：Observer 采集 → Provider 生成/校验 → Consumer → PetLayer 校验/复用现有执行；floor 保留回退；`uiWorldMove=false` 时不读快照/取消目标且不破坏 geometry 采集；`uiWorldGeometry=false` 时 Observer teardown 且移动不可用。

### 3.3 目标校验与修订语义

`PetLayer.tryStartWorldMoveSuggestion()` 与 `validateActiveWorldMove()`：

- 资格门卫：`enabled`、`roam`、`!reduceMotion`、`hostVisible`、`!document.hidden`、`!dragging`、`!menuOpen`、`!busy`、`state==='idle'`、无 `pos.target`、`targetOwner==='none'`、双开关均开。
- 执行前：`takeSuggestion` 后立即 `validateSuggestion(mode:'start')` 重新读取当前快照；校验完整宠物矩形位于当前 `contentArea`（Provider 使用 `effectivePadding = max(padding, 8+2)`，即至少 10px）；PetLayer 再用当前 `bounds()`、现有 `.ai-panel/#fab-dock` obstacles（force refresh 一次）与预计到达时间预算检查；任一失败不强制移动并走 fallback floor。
- 执行中每帧：`validateSuggestion(mode:'move', acceptedRevision=validatedRevision)` 始终重新 `getSnapshot()`：
  - `pageEpoch` 变化 → `page-epoch-changed` 立即取消；
  - `revision` 变化但目标仍有效/快照新鲜/仍在 contentArea → 返回 `{ok:true, revision:新值, revalidated:true}`，PetLayer 仅更新 `validatedRevision/validatedCapturedAt` 并继续原 `pos.target`/状态/速度，不取消/不重启/不新建调度；
  - `revision` 变化且目标越界/`contentArea` 变化 → 取消；
  - 所有 mode 均检查 `capturedAt` 有效期（`now >= capturedAt` 且 `now - capturedAt <= maxAge`），超期 `snapshot-stale`；
  - 建议 TTL：Provider `expiresAt = min(now + TTL, capturedAt + maxAge)`；校验拒绝 `now > expiresAt` 或 `expiresAt > sourceCapturedAt + maxAge`；过期 `suggestion-expired`；
  - 快照 null/不可用 → `snapshot-unavailable`；Provider 缺失/异常 → `no-provider`/`provider-error`。
  - 常量按 9.2 实施标定：**`UIWORLD_MAX_SNAPSHOT_AGE_MS = 5000`、`UIWORLD_SUGGESTION_TTL_MS = 4000`**（相对 9.1 初始建议 3000/2000 调整，使典型内容区单目标步行/奔跑可在快照有效期与 TTL 内到达，同时仍保持 TTL ≤ 快照有效期；非固定契约，后续可按实测再标定）。
- 执行过程中目标 intersects 当前障碍、bounds 失效、开关关闭、Provider 替换/异常、快照/建议过期等均先 `cancelWorldMove` 清 `activeWorldMove`/`pos.target`/`targetOwner`，再由现有 `scheduleNext` 自然恢复 floor/idle；无强制移动。

### 3.4 生命周期与移动状态竞争

- **目标所有权**：`targetOwner: 'none' | 'floor' | 'world'`；`activeWorldMove` 单槽；`pos.target` 非空唯一由 owner 表示；所有原有 `pos.target=null` 路径统一改为 `clearPosTarget()`/`cancelWorldMove()`；`startWalk(tx,ty,owner='floor')` 按来源设置 owner，世界移动仅在 `tryStartWorldMoveSuggestion` 通过全部门卫/校验后调用 `startWalk(..., 'world')`；`executePetIntent` 仍只设置 floor 目标且 `canExecutePetIntent` 拒绝已有目标/非 idle，避免 floor/world 竞争。
- **取消事件**：
  - 用户拖动/抛掷入口：`onPointerDown` 立即 `cancelWorldMove('user-drag')` + `clearPosTarget()`，随后进入既有 drag/throw；
  - 右键菜单：`onContextMenu` 立即 `cancelWorldMove('menu-open')`；
  - 关闭桌宠：`closePet()` 先 `cancelWorldMove('pet-disabled')`；`settings.enabled` 同步 watcher 再取消并通知 Adapter→Host→Observer R1 teardown；UI 测试验证关闭时 world 目标清除、Observer 0 订阅/RO/IO 停止/快照 null、flags 不变；
  - 页面隐藏：`onVisibilityChange` hidden 分支 `cancelWorldMove('document-hidden')` + 停 loop/清 timer；Observer R1 清快照/停采集；恢复可见后重新采集；
  - 路由变化：`watch(() => route.fullPath)` 立即 `cancelWorldMove('route-change')`；
  - 窗口 resize：`onWindowResize` 先 `cancelWorldMove('resize')`，再刷新障碍/clamp；
  - reducedMotion 动态变化：`matchMedia('(prefers-reduced-motion: reduce)')` change 监听（初始化注册，卸载移除），开启时取消 world 目标/清移动目标/停自主调度，关闭时在允许条件下恢复自然调度；`reduceMotion` 改为 ref 并贯穿现有门卫与 Pet2D prop；
  - 障碍变化：world 校验检查目标 intersects；`nudgeOutOfObstacles` 通过 `clearPosTarget` 清除 active/world 并回退既有逻辑；
  - Provider 替换/注销/异常：每帧 `validateActiveWorldMove` 检测；Provider 异常/缺失不崩溃，取消目标并回退 floor；
  - PetLayer 卸载：`cancelWorldMove('unmounted')`、`clearPosTarget()`、`disposeWorldFeatureConsent()`（取消订阅并 dispose Consumer/Consent Consumer）、移除 reducedMotion 监听、删除 DEV hook；不注销 Host Provider；
  - Runtime Host 销毁：按 §3.1 顺序注销 Provider/Consent，再清理其他资源。
- **无第二调度器/位置控制者**：未新增 `setInterval`/`setTimeout`/`requestAnimationFrame`/MutationObserver/轮询；仅新增一个 FeatureFlags 订阅（Consent Port）与一个 reducedMotion `change` 监听，均在卸载时清理；移动继续由 PetLayer 既有 `scheduleNext` timer、`loop` rAF 与 `startWalk/loop/arrived` 执行；Provider/Consumer/Host 不写 `pos`/`pos.target`。
- **DEV 诊断**：仅在 `import.meta.env.DEV` 暴露 `window.__petWorldMove.getState()`（只读状态，供 UI 测试检查目标所有权/事件；生产构建不会包含），无测试控制方法。

---

## 4. 测试覆盖与执行结果

### 4.1 新增 9.2B 测试文件与覆盖点

**核心测试 `stage9_2_core_test.js`（35 项断言，真实浏览器内模块/真实 Host 集成）**

- FeatureFlags：`uiWorldMove` key/default 两开关均 false、v1 旧数据缺 key 默认 false 且保留旧值、损坏/版本不符全关、严格布尔、`uiWorldMove`/`uiWorldGeometry` 独立切换与 v1 持久化。
- Provider 语义：source 关闭时不读取快照（`getSnapshot` 调用次数 0）、contentArea 完整矩形/量化 effectivePadding 边界、面积不足/null/过期快照拒绝、TTL ≤ 快照有效期、`pageEpoch` 变化在 `start`/`move` 均返回 `page-epoch-changed`、`revision` 变化目标仍有效继续并返回新 revision/revalidated、`revision` 变化 contentArea 失效取消、所有 mode 过期 `capturedAt` 拒绝、建议过期/超快照有效期拒绝、快照不可用/非法输入拒绝、10px 量化边界（x=area.x+9 拒绝、x=area.x+10 通过）。
- Registry/Consumer/Consent：非法 Provider 不覆盖现有有效 Provider、identity+generation 旧注销不误删新 Provider、无 Provider 安全返回、Provider 异常返回 `provider-error`/null、Consumer dispose 后不再调用 Provider、Consent 独立读写/订阅/dispose、Consent 非法注册/替换/旧注销/异常隔离。
- 真实 Host 集成（`ensurePetRuntimeHost` + 真实 `UIWorldObserver` + 真实 Provider/Consent + 真实 `PetFeatureFlags` + fixture `.main`）：注册双 Port、Consent `subscribe/unsubscribe` 使 FeatureFlags listener 增减并在 Host 销毁后归零；真实快照→Provider→Consumer 生成/校验目标位于 contentArea；关闭 move 开关后 take=null/validate=`feature-disabled` 且 geometry/Observer 仍保持采集；关闭 geometry 后 Observer teardown（RO/IO/scroll/resize/visibility/事件订阅/快照清理）且 validate=`feature-disabled`；Host destroy 后新 Consumer `no-provider`、Consent 不可用、FeatureFlags listener 0、`getPetRuntimeHost()===null`。

**UI 测试 `test_stage9_2_ui.py`（24 项断言，真实 App，无头 Chrome + API mock）**

- 设置面板两开关存在、默认 false、可用、隐私/依赖说明文案（不读文本/白名单/内容区域单个安全目标/不扩大采集/需同时开启）。
- 双开关四组合真实行为：均关 Observer 停止且无 world 目标；仅几何 Observer 采集/snapshot/floor 正常但无 world 目标；仅移动 geometry 关闭时 Observer 停止、移动不可用、提示需开启几何、不自动开启 geometry；双开后真实 Host/Provider/Observer/PetLayer 生成 world 目标且完整宠物矩形位于 contentArea 有效 padding 内、状态 walk/run。
- consent 持久化：移动/几何分别写入 `wb-pet-feature-flags` v1；关闭桌宠不改 flags 且 Observer 清理；关闭状态开启几何不采集；刷新页面后双开关持久化为 true、pet 关闭不自动采集；用户主动启用后恢复 world 移动。
- 真实运行路径：`revision` 刷新（页面滚动）后目标仍有效继续移动且 `validatedRevision` 更新；路由切换取消 world 目标并保留 flags；用户拖动 pointerdown 立即抢占并取消（`user-drag`）；窗口 resize 取消（`resize`）；页面隐藏取消并停止 Observer（`document-hidden`）、恢复可见后 Observer 恢复采集；`reducedMotion` 动态开启取消（`reduced-motion`）、关闭后恢复门卫且 Observer 仍独立工作；Provider 替换为异常实现后取消（`provider-error`）、注销后 `no-provider`；Provider 缺失/失效后现有 floor 规则恢复；world 目标激活时关闭桌宠先取消并清理 Observer，重开后恢复；PetLayer 卸载后 Provider 不再被调用（spy 调用数 0 增加）、DEV hook 删除、Host 为 null、Consent 不可用、reducedMotion 监听数为 0、无 DOM 残留、flags 持久化不变、无 console error/JS exception。
- 测试脚本不依赖 `/tmp` 输入；结果输出到 `PET_TEST_RESULT_DIR`；断言失败/异常/console errors 会使脚本非零退出并被统一步骤标记 FAIL。

### 4.2 既有测试回归与必要同步

- 迁移的 7.1/7.2/7.3/8.2/8.2-R1 核心/UI 全部通过（470/470）。
- 新增 `uiWorldMove` 后，旧测试中 6 处对 `PET_FEATURE_KEYS` 精确 4 键及持久化 flags 精确对象的断言最小同步为 5 键（新增 `uiWorldMove:false`），无断言删除/跳过/弱化；原因见 §2.2。
- 统一入口 `frontend/tests/pet/run_pet_tests.py` 注册 `9.2:core`/`9.2:ui`（在既有 `make test-pet` 下自动执行）；未新增 `Makefile` 改动（9.2A 已提供 `test-pet`）。

### 4.3 本次实际执行结果

**命令：`cd /data/workspace/tmp/workbench && make test-pet`（退出码 0）**

| 测试 | 结果 | 断言 |
|---|---|---|
| 7.1:core | PASS | 50/50 |
| 7.1:ui | PASS | 14/14 |
| 7.2:core | PASS | 83/83 |
| 7.2:ui | PASS | 29/29 |
| 7.3:core | PASS | 91/91 |
| 7.3:ui | PASS | 20/20 |
| 8.2:core | PASS | 58/58 |
| 8.2:ui | PASS | 18/18 |
| 8.2R1:core | PASS | 84/84 |
| 8.2R1:ui | PASS | 23/23 |
| 9.2:core | PASS | 35/35 |
| 9.2:ui | PASS | 24/24 |
| **汇总** | **PASS=12 FAIL=0 UNKNOWN=0 NOT_RUN=0** | **529/529** |

**类型检查/门禁/生产构建（`cd frontend`）**

| 命令 | 结果 |
|---|---|
| `npx vue-tsc --noEmit` | 通过（退出码 0） |
| `node scripts/check-ui-tokens.mjs` | 通过（UI Token 门禁：无硬编码颜色/无业务侧 Element Plus 直引/无 legacy 控件类） |
| `pnpm build` | 通过（退出码 0，`✓ built in 14.84s`；仅有既有 chunk >500kB 提示，无错误） |

**必测 12 场景映射（全部 PASS）**

| # | 场景 | 验证用例 |
|---|---|---|
| 1 | Provider 注册失败 | core `registry_invalid_provider_no_override`、`registry_identity_generation_stale_unregister_noop` |
| 2 | PetLayer 销毁后 Provider 不再被调用 | UI `ui_petlayer_unmount_provider_not_called_and_host_cleaned`；core `consumer_dispose_stops_provider_calls` |
| 3 | pageEpoch 变化立即取消 | core `provider_validate_page_epoch_change_cancels`（start+move）；UI 路由切换取消验证 pageEpoch/目标清理 |
| 4 | revision 变化但目标仍有效继续 | core `provider_validate_revision_change_valid_target_continues`；UI `ui_revision_refresh_revalidates_and_continues_target` |
| 5 | revision 变化导致 contentArea 变化取消 | core `provider_validate_revision_change_contentarea_invalid_cancels`；UI `ui_window_resize_safely_cancels_world_target` |
| 6 | 快照过期拒绝目标 | core `provider_validate_stale_capturedat_rejected_all_modes`、`provider_validate_expired_suggestion_rejected`、`provider_ttl_not_exceed_snapshot_validity`、`provider_validate_rejects_ttl_beyond_snapshot_validity` |
| 7 | 页面滚动后目标重新校验 | UI `ui_revision_refresh_revalidates_and_continues_target` |
| 8 | 窗口 resize 后安全回退 | UI `ui_window_resize_safely_cancels_world_target`（取消后由现有调度回退） |
| 9 | 8px 量化边界误差 | core `provider_take_respects_contentarea_quantize_padding`、`provider_validate_effective_quantize_padding_boundary` |
| 10 | world 失效后 floor 恢复 | UI `ui_world_invalid_or_provider_missing_floor_recovers`、`ui_dual_switch_geometry_only_collects_floor_no_world` |
| 11 | floor/world 目标竞争 | 代码 `targetOwner` 单目标不变量 + UI `ui_dual_switch_geometry_only...`/`ui_dual_switch_both_on_real_world_move_inside_contentarea`（互斥切换、仅一个目标） |
| 12 | 用户拖动立即抢占 | UI `ui_user_drag_immediately_preempts_world_target` |

**额外覆盖**：双开关四组合、consent 设置/持久化/v1 旧数据兼容、reducedMotion 动态、Provider/Consumer/Consent 注册销毁/异常、关闭桌宠 Observer 无残留（含 world 目标激活时关闭）、原有全部回归。

---

## 5. 性能、隐私与边界核查

- **不新增几何采集**：未修改 `UIWorldObserver.ts`/`UIWorldSnapshot.ts`/`UIWorldPolicy.ts`/`UIWorldRegion.ts`；快照字段/白名单/路由策略/永久排除不变；Provider 只读取既有 `schemaVersion/revision/pageEpoch/capturedAt/contentArea/viewport`，不读取 `regions` 内容/文本/aria/表单/业务数据。
- **无新 DOM/观察/轮询**：`UIWorldMoveSuggestion.ts` 静态检查无 `document`/`window`/`querySelector`/`MutationObserver`/`setInterval`/`setTimeout`/`requestAnimationFrame`/`localStorage`/`fetch`/`console`/EventBus/AI/Behavior/Pet2D 引用；PetLayer 执行前仅复用既有 `.ai-panel/#fab-dock` 障碍查询（force refresh 一次），执行中沿用既有 200ms obstacles 刷新，不新增选择器或高频 DOM 读取。
- **无新调度器/泄漏**：未新增 timer/rAF/setInterval；新增的 FeatureFlags 订阅（Consent）经 `disposeWorldFeatureConsent` 在 PetLayer 卸载时取消，reducedMotion `change` 监听在卸载时移除；核心测试断言 Host 销毁后 FeatureFlags listener=0、Observer 0 订阅/RO/IO、UI 卸载后 reducedMotion listener=0、Provider 不再调用、DEV hooks 清除；现有 legacy 7.x/8.2/R1 清理与 timer/RAF 测试全部通过。
- **位置权威**：`pos`/`pos.target` 仅由 PetLayer 写入；`targetOwner` 唯一且 `activeWorldMove` 单槽；Provider/Host/Consumer 无位置写入接口；Pet2D 无改动。
- **持久化/隐私**：仅 FeatureFlags 布尔值存入既有 `wb-pet-feature-flags` v1；未将几何快照/建议/坐标写入日志、localStorage、EventBus、AI、Behavior、Pet2D、网络或后端；未改 `wb-pet-settings` 结构。
- **性能观察**：Provider `takeSuggestion`/`validateSuggestion` 为纯内存 O(1)（小矩形/数值校验，无 DOM/layout），仅在双开关均开启且 PetLayer 本地 walk 分支/active world 校验时调用；双开关关闭时在 `tryStartWorldMoveSuggestion`/Provider 源门控处短路。本次未新增独立量化 microbenchmark 工具或长时基准（见 §6 UNKNOWN）；既有测试运行与构建未出现性能异常。
- **禁止项核对**：`git status` 确认 3D 文件仍为删除状态（`pet.glb`、`petEngine.ts`、`gen-pet-glb.py` 未恢复）；未改 `docs/LIVING_PET_ARCHITECTURE_V2.md`、`STAGE8_3_ARCHITECTURE_DECISION.md`、`package.json`/`pnpm-lock.yaml`、Go/内部后端；未创建 CI workflow；未提交/推送/部署。
- **既有基线核对**：以 9.2A 前 200 个业务/配置/依赖/后端文件 SHA-256 基线对比，9.2B 仅预期 4 个白名单业务文件发生变化（`PetLayer.vue`、`PetRuntimeHost.ts`、`FeatureFlags.ts`、`platform/events/types.ts`）+ 新增 `UIWorldMoveSuggestion.ts`；`UIWorldObserver.ts`/`UIWorldSnapshot.ts`/`UIWorldPolicy.ts`/`PetLayerAdapter*`/Package/Lock/Go 后端均未变化。

---

## 6. 偏差、UNKNOWN 与残余风险

### 6.1 实施中的必要调整（如实报告）

1. **常量标定**：将 9.1 初始建议 `MAX_SNAPSHOT_AGE_MS=3000`/`SUGGESTION_TTL_MS=2000` 调整为 **5000/4000**（9.2 实施标定），原因是典型内容区目标从当前宠物位置步行可达距离常超过 2 秒，2 秒 TTL 会使大量合法单目标被到达预算拒绝；调整后仍保持 TTL≤快照有效期、capturedAt 有效期校验、过期取消与 floor 回退。若后续实测需要其他值，可仅调整 Provider 注入参数并复测。
2. **旧测试键集合最小同步**：新增 `uiWorldMove` 必然改变旧测试精确 4 键预期；同步 6 个 legacy 测试文件的键集合/持久化对象期望（仅增 `uiWorldMove:false`），未弱化断言；并在 `run_pet_tests.py` 注册新测试以复用 `make test-pet`。这些是测试侧必要修改，超出 9.2B 业务白名单但未触碰生产业务逻辑，请审核确认。
3. **用户菜单/关闭优先级增强**：右键菜单打开（`onContextMenu`）立即 `cancelWorldMove('menu-open')`；关闭桌宠时 `closePet()` 先 `cancelWorldMove('pet-disabled')`；均为落实“失效先清理旧目标、用户交互优先”的必要行为，不改变既有菜单/关闭语义。
4. **到达预算拒绝**：PetLayer 在启动世界移动前估算到达时间（现有 100/235 speed）若超过建议剩余 TTL 则拒绝并回退 floor；该策略结合 5000/4000 常量运行；如未来长距离目标需求需重新标定。

### 6.2 UNKNOWN / NOT RUN

| 项 | 状态/说明 |
|---|---|
| 独立性能微基准/长时稳定性 | **UNKNOWN**：本次未建立独立 provider 微基准/30 分钟长跑；只完成静态复杂度/无新资源检查与全量功能回归。后续可在 9.2B 验收/CI 中补充基准（需阈值审批）。 |
| CI workflow 接入 | **UNKNOWN/未实施**：按禁止项未创建 CI workflow；`make test-pet` 本地/可调用入口可用，CI 侧仍需单独审批。 |
| 真实 Go/SQLite 后端端到端与人工桌面浏览器验收 | **UNKNOWN**：UI 测试为无头 Chrome 真实前端 App + `/api/*` fetch mock；未连接真实后端、未人工桌面浏览器验收（沿用 8.2 保留项）。 |
| pinch zoom / CSS transform / visualViewport 场景 | 仍按 9.1 §14.3 排除且 **UNKNOWN**；当前 UI/测试仅覆盖常规 viewport CSS px 布局。 |
| 无事件页面快照自然老化后的 T2 可用性 | **UNKNOWN/设计限制**：Observer 为事件驱动；快照超过 5s 有效期后 Provider 按 capturedAt 拒绝目标并回退 floor；通过滚动/resize 等页面事件可刷新。是否需要按需刷新机制需后续独立评估，不新增轮询。 |
| 真实用户价值与 UX 评估 | **UNKNOWN**：未做真实用户研究；设置面板文案/隐私说明已按准入清单实现并通过测试，最终产品文案/隐私验收仍建议人工确认。 |
| `uiWorldGeometry` 首次用户可见影响 | 已在设置面板提供独立开关并默认关闭；旧 8.2 R1 行为测试同步后全部通过；真实用户行为影响为 **UNKNOWN**。 |
| 失败/未执行测试 | 本次全量 12/12 执行均为 PASS；无 FAIL/UNKNOWN/NOT RUN 测试项（上述 UNKNOWN 为环境/范围项，非未执行测试）。 |

---

## 7. 回滚与停用路径

- 运行期止损：用户关闭 `uiWorldMove`（仅停止移动链路、读快照前短路、取消当前 world 目标，保留 floor 与 geometry 既有采集）；关闭 `uiWorldGeometry` 同时停止 Observer 采集；关闭桌宠停止观察与移动；无需改持久化/其他用户 flags。
- 代码回滚：按本报告 §2 白名单回退新增/修改文件；若回退 FeatureFlag key，需同步回退 legacy 测试键集合同步与 `run_pet_tests.py` 注册；`Makefile` 测试入口可保留或由 9.2A 范围决定；不触碰 Go/SQLite/依赖/3D/8.3/V2.1。
- 回滚验证：重跑 `make test-pet`（至少既有 7.1–8.2-R1 基线）、`vue-tsc --noEmit`、UI Token、`pnpm build`，并确认无残留 Vite/Chrome 进程与 pycache。

---

## 8. 最终结论与 9.2B 验收建议

- **功能实现完成**：T2/B-lite 闭环、双开关/consent、Provider/Consumer/Consent 生命周期、目标校验/revision 重校验/量化边界、取消与 floor 回退、单目标所有权与无第二调度器均已按 9.1/准入清单实现，自动化测试与构建全部通过。
- **验证结果**：`make test-pet` 12/12 PASS、529/529 assertions；`vue-tsc --noEmit`、UI Token 门禁、`pnpm build` 通过；原有 470 项回归全部通过。
- **建议**：人工审核本报告（尤其 §2.2 测试侧必要同步、§6.1 常量标定/到达预算策略、§6.2 UNKNOWN）并确认是否完成阶段 9.2B 验收；未获进一步授权前不进入后续阶段、不提交/推送/部署。

本次实施已停止，等待人工审核。

---

## 9. 阶段 9.2B-R1：PetLayer 异步生命周期竞态修复（F-02）

> 日期：2026-12-17  
> 授权范围：仅修复最终审计报告 F-02，不扩大到 F-01/F-03/F-04/F-05 或其他生命周期重构。  
> 本阶段修改文件仅 4 个：`frontend/src/components/pet/PetLayer.vue`、`frontend/tests/pet/stage9_2/test_stage9_2_ui.py`、本实施报告、`STAGE9_2_FINAL_AUDIT_REPORT.md`。未修改 `UIWorldMoveSuggestion.ts`、`PetRuntimeHost.ts`、`FeatureFlags.ts`、`platform/events/types.ts`、`run_pet_tests.py` 或其他测试/配置/依赖。

### 9.1 根因

`PetLayer.vue` 的三个异步入口在 `await` 恢复后未检查组件是否已卸载：

1. `onMounted` 异步 IIFE（旧代码约 1726-1745 行）：`await fetchLocalCharacters()`、`await nextTick()`、`await loadSelectedCharacter()` 后直接 `restorePosition()`/`scheduleNext()`/`syncLoop()`。
2. `settings.enabled` 异步 watcher（旧代码约 1615-1628 行）：`await nextTick()` / `await loadSelectedCharacter()` 后直接 `aiController.resume()`/`scheduleNext()`/`syncLoop()`。
3. `hostVisible` 异步 watcher（旧代码约 1685-1700 行）：同上。

同时 `onUnmounted` 旧代码直到清理中段才把 `petLayerMounted=false`，且 `scheduleNext()` / `shouldLoop()` 未检查挂载状态。若组件在这些 Promise 挂起期间卸载，旧组件可在卸载后重新创建 `nextTimer`、启动 rAF 并恢复 floor 自主漫游/位置目标（Consumer 已 dispose，因此不会调用 Provider 或重启 world 移动，但存在定时器/rAF/旧状态残留风险）。

### 9.2 修复方式（最小改动，位于 `frontend/src/components/pet/PetLayer.vue`）

1. **卸载标记及时生效**：`onUnmounted` 将 `petLayerMounted = false` 移到函数第一行（现 1755-1756 行），早于 `cancelWorldMove`/`clearPosTarget`/`disposeWorldFeatureConsent`/清理 timer 与事件监听。
2. **每个 `await` 恢复后立即检查卸载状态并终止**：
   - `settings.enabled` watcher（1615-1630）：`await nextTick()` 后（1620）及 `await loadSelectedCharacter()` 后（1626）检查 `if (!petLayerMounted) return`；
   - `hostVisible` watcher（1687-1703）：`await nextTick()` 后（1694）及 `await loadSelectedCharacter()` 后（1699）检查；
   - `onMounted` 异步 IIFE（1728-1750）：`await fetchLocalCharacters()` 后（1733）、`await nextTick()` 后（1740）、`await loadSelectedCharacter()` 后（1745）检查。
3. **防御性生命周期门控**：
   - `scheduleNext()` 入口（872）、主 timer 回调（875）、idle 子 timer 回调（887）检查 `petLayerMounted`；
   - `shouldLoop()`（1362-1364）要求 `petLayerMounted && !document.hidden && hostVisible.value && settings.enabled`，从而阻止 `startLoop()`/`syncLoop()`/`loop()` 在卸载后启动或续接 rAF。
4. **正常挂载行为不变**：`onMounted` 首行（1712）置 `petLayerMounted=true`，正常挂载期间所有门控与原有加载/恢复/调度/漫游行为、优先级一致；未重构其他生命周期逻辑。

### 9.3 回归测试与修复前后行为差异

测试改动：`frontend/tests/pet/stage9_2/test_stage9_2_ui.py`（现有 PetLayer 生命周期相关 UI 测试，未新增 runner/未改 `run_pet_tests.py`）。

- 新增 `R1_LIFECYCLE_SCRIPT`（70 行起）与辅助函数（262-345 行），在真实 App 页面中：
  - 包装 `HTMLImageElement.prototype.src` 仅拦截宠物素材图片加载，使真实 `Pet2D.setCharacter()`/`loadSelectedCharacter()` 的 Promise 保持挂起（三个场景各挂起 11 个图片加载，`released` 释放后继续）；
  - 包装 `window.setTimeout`/`window.requestAnimationFrame`，在卸载标记生效后统计新创建的 timer/rAF；
  - 卸载前捕获 `__petWorldMove.getState` 闭包引用、注册 spy Provider（仅统计卸载后的调用）；卸载后重置计数并释放挂起图片，等待 1.8s 读取计数器与旧组件闭包状态，同时验证原有 Host/Consent/监听器/DOM 清理。
- 三个真实场景（783-833 行）：
  1. `onMounted_async_pending`：启用桌宠、双开关开启下页面挂载，角色图片加载被挂起时卸载 App；释放图片后检查；
  2. `settings_enabled_watcher_pending`：桌宠初始关闭（`enabled=false`），用户点击设置面板“启用桌面宠物”进入 watcher 异步流程并挂起角色加载后卸载；
  3. `host_visible_watcher_pending`：桌宠初始启用、`roam=false`，通过真实 `auth.clearAuth()`/`auth.setAuth()` 触发 `hostVisible` 隐藏→恢复，watcher 异步流程挂起角色加载后卸载。
- 每个场景断言：卸载前 pending>0、释放数≥1；卸载后新 timer=0、新 rAF=0、Provider 调用=0；旧组件闭包状态 `targetOwner==='none'`、`hasActiveWorldMove===false`、`target===null`、`state` 不为 `walk/run`；`__petWorldMove`/`__petRuntime` 已删除、Host=null、Consent 不可用、reducedMotion listener=0、宠物 DOM 清除、无 unhandled promise。
- 为遵守本阶段允许修改文件范围（不可修改 `run_pet_tests.py` 的 expected_total=24），R1 断言合并入现有 `ui_petlayer_unmount_provider_not_called_and_host_cleaned` 检查（原有全部 24 项 check 及原断言均保留，无删除/跳过/放宽）。

**修复前实测证据**（对未修复源码执行 `--only 9.2:ui`，日志 `/tmp/stage9_2b_r1_prefix_ui2.log`）：退出码 1；`ui_petlayer_unmount_provider_not_called_and_host_cleaned` FAIL。首场景捕获 `pending=11`、`released=11`、卸载后 `timers=3`、`rafs=109`，旧组件闭包状态 `targetOwner='floor'`、`hasTarget=true`、`state='walk'`、`target={x:552,y:504}`（确认真实捕获 F-02）。

**修复后行为差异**：三个场景在挂起图片 Promise 释放后，异步续体均立即因 `!petLayerMounted` 返回；不再创建 `nextTimer`/rAF、不再恢复 `pos.target`/floor 漫游或自主行为，Provider 调用保持 0；原有卸载清理（Host/Consent/Listener/DEV hooks/DOM/timers）仍正常执行。正常挂载期间行为、优先级与既有测试结果不变。

### 9.4 本阶段实际验证结果

| 命令 | 结果/退出码 | 关键统计/证据 |
|---|---|---|
| `make test-pet` | **退出码 0 / PASS** | 12/12 测试 PASS、529/529 assertions；9.2:ui 24/24 PASS（含 R1 三场景合并校验）；日志 `/tmp/stage9_2b_r1_full_test.log` |
| `npx vue-tsc --noEmit` | **退出码 0 / PASS** | 无类型错误；日志 `/tmp/stage9_2b_r1_tsc.log` |
| `node scripts/check-ui-tokens.mjs` | **退出码 0 / PASS** | “UI 设计系统门禁通过：无硬编码颜色、无业务侧 Element Plus 直引、无 legacy 控件类”；日志 `/tmp/stage9_2b_r1_tokens.log` |
| `pnpm build` | **退出码 0 / PASS** | 构建成功 `✓ built in 14.20s`；仅有既有 chunk >500kB 提示；日志 `/tmp/stage9_2b_r1_build.log` |

### 9.5 未解决事项（状态保持）

- **F-01（5000ms / 4000ms 参数缺少真实浏览器实测依据）**：仍为 **UNKNOWN**；本阶段未修改常量/未做真实浏览器性能标定，后续专项验证。
- **F-03（Host 独立替换边界）**：仍为 **UNKNOWN**；正常 App 生命周期安全，本阶段未扩大范围处理。
- **F-05（真实 DOM 位移/人工浏览器/pinch zoom/CSS transform 等）**：仍为 **UNKNOWN**；本阶段未增加像素位移断言、人工浏览器验收或这些坐标场景验证。
- **F-04（DEV 诊断事件被覆盖）**：仍为 **未处理（仅影响 DEV 调试信息）**，本阶段不处理。
- 其余既有事项（真实后端端到端、CI workflow 未接入、无独立长时性能基准等）保持原报告 §6.2 状态，未被本阶段改变。
