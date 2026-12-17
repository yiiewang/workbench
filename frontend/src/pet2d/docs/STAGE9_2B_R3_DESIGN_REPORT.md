# 阶段 9.2B-R3：B-lite 按需快照刷新设计报告

- 日期：2026-12-17
- 项目路径：`/data/workspace/tmp/workbench`
- 当前分支/HEAD：`main` / `43011a0`
- 阶段性质：**只读调查与设计**；本阶段仅新增本设计报告，未修改业务代码、测试、配置、依赖、Makefile 或任何既有报告/架构文档；未运行测试、构建、部署；未提交、推送 Git；未开始 9.2B-R4 或任何实施。
- 核心结论：**唯一推荐方案为 B（Host 代理按需刷新）驱动的 B-lite 机制**：PetLayer 仅在现有 `scheduleNext()` 的本地 walk 决策分支发现快照缺失或过期时，经独立 `UIWorldMoveSuggestion` Consumer/Provider 契约向 Host 的窄刷新代理请求一次刷新；Host 代理调用 `UIWorldObserver` 的受控按需刷新接口，完全复用现有 100ms 合并刷新定时器；刷新完成后由 PetLayer 现有 `loop()` 的单次续体 token 继续该次已选定的 walk 决策，不新增 rAF/定时器/第二调度器，不递归调用 `scheduleNext()`。快照结构、采集白名单、隐私边界、双开关默认关系、floor 回退语义保持不变。详细接口、状态机、生命周期、测试矩阵及待实测参数见下文。

> 标记约定：`【源码事实】` = 已在当前工作区源码中核实；`【既有记录】` = 既有报告/验收记录，本轮未重跑；`【设计建议】` = 本报告提出的设计；`【待实测/UNKNOWN】` = 尚未验证的参数、假设或风险。

---

## 1. 执行摘要和问题定义

### 1.1 问题定义（O-1）

阶段 9.2B 的真实浏览器验收（`STAGE9_2_BROWSER_ACCEPTANCE_REPORT.md`，`【既有记录】`）发现：

- 页面长时间静止、没有 scroll/resize/路由/可见性等事件时，`UIWorldObserver` 的 `UIWorldSnapshot` 在 `capturedAt` 超过 5 秒后自然过期；
- 此后 PetLayer 即使再次进入自主移动调度（自然 walk 分支），`UIWorldMoveSuggestionProvider` 因快照过期拒绝生成建议，PetLayer 回退 floor；
- PetLayer 现有调度链和流量路径中没有请求 Observer 刷新快照的入口，静态页面可能长期无法恢复 world 移动；
- 该问题编号为 **O-1**，与快照 5s/4s 参数缺少实测依据（F-01）及细微视觉/人工验收覆盖（F-05）相关，但本阶段只设计 O-1 的按需刷新机制，不处理 O-2/F-01/F-03/F-04/F-05，也不修改参数值。

### 1.2 设计目标与边界

**目标**：仅在“当前确实需要 World 移动建议”时检查快照新鲜度；快照缺失或过期时按需触发一次刷新；刷新完成后安全恢复一次自然调度检查；不新增周期 timer、轮询、rAF、第二调度器、第二观察者或快照字段。

**明确不做（O-2 排除）**：
- 不增加 `document`/`window` scroll 监听，不扩大 `.main` 现有限定 scroll 监听范围，不扫描任意嵌套滚动容器；
- 不修改现有快照隐私/字段白名单、DOM 标记、永久排除、路由策略；
- 不修改 `uiWorldGeometry`/`uiWorldMove` 默认值、独立关系、v1 持久化格式；
- 不改 Pet2D、AI、PetBehaviorCoordinator、floor 物理与概率/动作时长/边界/障碍规则；
- 不引入/恢复 3D、不新增依赖/后端/CI；
- 不实施 R3 设计，不进入 R4。

### 1.3 推荐方案摘要

- **触发点**：PetLayer `scheduleNext()` timer 回调进入本地 `walk` 分支且 `isWorldMoveEligible()` 满足时才检查/请求；非 walk 动作、忙碌、拖动、菜单打开、reducedMotion、页面隐藏、桌宠关闭、geometry/move 关闭均不请求。
- **接口位置**：采用 **方案 B（Host 代理）**。Observer 增加极窄受控刷新方法；Host 创建/拥有窄刷新代理并注入 Provider；PetLayer 仍只依赖独立 `UIWorldMoveSuggestion` Consumer Port，不 import Host/Observer/FeatureFlags；Provider 负责源开关短路与快照新鲜度判断（有效时绝不触发刷新）。
- **刷新复用**：Observer 复用现有 `scheduleRefresh()` 的 100ms 单次合并 `setTimeout`，不新建第二套定时器；并发请求/已有事件刷新 pending 时合并为同一完成 Promise。
- **控制机制**：单飞（同一时刻最多一个 refresh flight）、失败冷却与最小间隔（延迟检查，不设周期 timer）、成功受 5000ms 新鲜度自然约束；不产生刷新风暴。
- **调度恢复**：PetLayer 在收到刷新完成结果后不直接调用 `scheduleNext()`，而是由 Promise 完成回调仅设置单次续体 token/结果，现有唯一 `loop()` 下一帧消费 token，续完本次已选定的 walk 决策（尝试 world 或按原规则回退 floor）；pending 期间禁止 idle 自动再次 `scheduleNext()`；无递归、无新增 rAF/timer。
- **一致性**：快照仍为原 8 字段，`revision` 每次成功刷新单调递增、`capturedAt` 在 flush 发布时更新、`pageEpoch` 不变；旧请求结果通过 Observer 生命周期代际 + Host/Provider/Consumer generation + PetLayer 本地 token 多重隔离，不能复活旧目标或唤醒新 Host/新实例。

---

## 2. 当前源码核对结果及真实调用链

### 2.1 文件清单与路径核对

| 任务书/报告引用 | 实际路径 | 核对结果 |
|---|---|---|
| `STAGE9_2B_R2_INVESTIGATION_REPORT.md` | `frontend/src/pet2d/docs/STAGE9_2B_R2_INVESTIGATION_REPORT.md` | 存在，本轮重新阅读；O-1/O-2 调查结论作为设计输入 |
| `STAGE9_1_DESIGN_REPORT.md` | `frontend/src/pet2d/docs/STAGE9_1_DESIGN_REPORT.md` | 存在；核对 Provider/校验/revision 语义、无事件老化 UNKNOWN |
| `STAGE9_2_IMPLEMENTATION_REPORT.md` | `frontend/src/pet2d/docs/STAGE9_2_IMPLEMENTATION_REPORT.md` | 存在；核对 5000/4000 常量、§6.2 UNKNOWN |
| `STAGE9_2_FINAL_AUDIT_REPORT.md` | `frontend/src/pet2d/docs/STAGE9_2_FINAL_AUDIT_REPORT.md` | 存在；核对 F-01/F-05 等 |
| `STAGE9_2_BROWSER_ACCEPTANCE_REPORT.md` | `frontend/src/pet2d/docs/STAGE9_2_BROWSER_ACCEPTANCE_REPORT.md` | 存在；核对 O-1/O-2 真实浏览器观测 |
| `UIWorldMoveSuggestion.ts` | `frontend/src/living-pet/world/UIWorldMoveSuggestion.ts` | 存在；当前无刷新接口 |
| `UIWorldObserver` | `frontend/src/living-pet/world/UIWorldObserver.ts` | 存在；当前公开方法仅 `sync/pause/dispose/getSnapshot/getRevision/getDiagnostics`，`scheduleRefresh()` 为 private |
| `PetRuntimeHost.ts`（任务书路径 `frontend/src/living-pet/PetRuntimeHost.ts` 不同） | **`frontend/src/living-pet/runtime/PetRuntimeHost.ts`** | 实际在此路径；已核对完整接线/生命周期 |
| `PetLayer.vue` | `frontend/src/components/pet/PetLayer.vue` | 存在；已核对调度、动作、睡眠、loop、取消/卸载逻辑 |
| `LIVING_PET_ARCHITECTURE_V2.md`（任务书路径 `frontend/src/pet2d/docs/...` 不同） | **`docs/LIVING_PET_ARCHITECTURE_V2.md`** | 实际在仓库 `docs/`；已核对 §6.4、§9.5 等约束 |
| 额外辅助核对 | `frontend/src/living-pet/runtime/FeatureFlags.ts`、`frontend/src/living-pet/runtime/PetRuntime.ts`、`frontend/src/living-pet/world/UIWorldPolicy.ts`、`frontend/src/living-pet/world/UIWorldSnapshot.ts`、`frontend/src/pet2d/ai/PetLocalRules.ts`、`frontend/src/pet2d/components/Pet2D.vue`、`frontend/src/pet2d/assets/calico-cat/manifest.json` | 核对双开关、生命周期同步、100ms 常量、快照字段、动作概率/时长 |

### 2.2 当前源码事实（【源码事实】）

**A. `UIWorldObserver`**
- 公开方法：`sync()`（148-184）、`pause()`（187-190）、`dispose()`（193-197）、`getSnapshot()`（202-207）、`getRevision()`（210-212）、`getDiagnostics()`（215-237）；**无公开刷新方法**（`scheduleRefresh` 是 private，690-705）。
- 快照在 `flush()`（849-960）中生成：读取 viewport、layoutRoot（`.main`）、白名单区域、`contentScrollMoved`，通过门控后 `revision += 1`（948）、`capturedAt = this.now()`（953）并冻结发布；`pageEpoch` 只在 `activatePage()` 464/484 递增。
- `sync()` 仅在 `mode` 激活时 `scheduleRefresh()`（183），且在 `!this.snapshot` 时才安排；已有旧快照但过期时，单独调用 `sync()` 不刷新。
- 生命周期门控：`isRuntimeAndFeatureActive() = !disposed && flags.getFlag('uiWorldGeometry') && getRuntimeState()==='running' && getPetEnabled()`（266-269）；关闭 geometry/桌宠/runtime pause/dispose/路由 disabled/隐藏会走 `teardownAll()`（507-519）或 `deactivatePage()`（498-505），清理 timer/订阅/RO/IO/scroll/resize/visibility 并清快照；`gateEpoch`、`observationGeneration` 隔离旧回调（107-110、507-519、678-688）。
- `scheduleRefresh()` 仅单次 100ms `setTimeout`（`UIWorldPolicy.ts:14` `UIWORLD_UPDATE_DELAY_MS = 100`），同一时间最多一个 `refreshTimer`（690-705）；现有事件来源仅包括路由/页面事件、resize、RO、IO、限域 scroll、visibility 恢复、feature/runtime/pet adapter 状态 sync；无周期 timer/rAF/MutationObserver。

**B. `UIWorldMoveSuggestion.ts`**
- 常量：`UIWORLD_MAX_SNAPSHOT_AGE_MS = 5000`、`UIWORLD_SUGGESTION_TTL_MS = 4000`（9-10）；`UIWORLD_EFFECTIVE_QUANTIZE_PADDING = UIWORLD_QUANTIZE_STEP + 2 = 10`（11、155-158）。
- Provider 接口（70-76）：仅 `takeSuggestion`、`validateSuggestion`，无 refresh；工厂 options（116-122）仅 `getSnapshot`/`isSourceEnabled`/`maxSnapshotAgeMs`/`suggestionTtlMs`/`random`。
- `takeSuggestion`（239-287）：关闭任一源开关先短路、不读快照（241）；读 `getSnapshot()`；检查 `schema` 与 `now < capturedAt || now - capturedAt > maxAgeMs`（249）；生成目标；`expiresAt = Math.min(now + ttlMs, capturedAt + maxAgeMs)`（274）。过期快照返回 `null`，无原因。
- `validateSuggestion`（289-334）：检查 `isSourceEnabled`（290）、形状、建议自身有效期（311）、当前快照新鲜度（313-316）、`pageEpoch` 变化（310）、目标完整矩形包含在 `contentArea`（317-319）；revision 变化允许继续并返回 `revalidated`（321-333）。
- 单槽 Provider 注册/注销（411-443）带 `currentMoveProvider`/`moveProviderGeneration`；Consumer（445-472）仅解析当前 Provider 的 take/validate，dispose 后 no-op；无 timer/rAF/DOM/存储/网络。
- Consent Provider/Consumer（338-400、474-560）映射双开关读取/写入/订阅；不改变 FeatureFlags 默认值/v1 格式。

**C. `PetRuntimeHost.ts`（实际路径 `frontend/src/living-pet/runtime/PetRuntimeHost.ts`）**
- 单例 Host 创建 `UIWorldObserver`（134-140），创建并注册唯一 Provider（141-152、195-208）与 Consent Provider（153-166），Host 暴露 `world`（173-182）；`features.subscribe` 发 `runtime:feature-changed` 并 `runtime.syncCapabilities()`（183-191）；adapter enabled 订阅触发 `world.sync()`（211-237）；`destroyPetRuntimeHost` 先注销 WorldMove 资源/功能订阅/行为 Provider/状态订阅，再 `runtime.destroy()`（272-280）；旧 Host 清理通过 identity+generation 保护（Provider 注册/注销、Host cleanup）。
- Host 当前无刷新代理/方法；Provider 只注入只读 `getSnapshot` 闭包与双开关源检查，不直接操作 Observer 内部。

**D. `PetLayer.vue`**
- 独立 Consumer/Consent：`worldMovePort = createUIWorldMoveConsumer()`、`worldFeatureConsentPort = createUIWorldFeatureConsentConsumer()`（240-241）；未 import Host/Observer/FeatureFlags（符合 9.1 §14.1）。
- 唯一自主调度：`scheduleNext()`（870-937）用单 `setTimeout`（800-1800ms，936行）；回调在 idle 时检查 reducedMotion/roam，处理 AI/Behavior 后 `choosePetLocalDecision(Math.random())`（923）；`walk` 分支（62%，`PetLocalRules.ts`）调用 `tryStartWorldMoveSuggestion()`（925），失败则 `refreshObstacles/safeTarget/startWalk` 回退 floor（926-928）；非 walk 分支 sit（`rand(3200,4800)`）、stretch（`actionDurationFor('stretch',2333)`，calico 实际取 manifest clip 2300ms）、groom（`actionDurationFor('groom',2600)`，calico 实际 2770ms）不调用 Provider。
- `tryStartWorldMoveSuggestion()`（680-725）仅在进入后调用 `worldMovePort.takeSuggestion`（684）与 `validateSuggestion`（692），检查 bounds/obstacle/到达预算（708），成功 `startWalk(...,'world')`（714）；无刷新调用。
- 唯一 rAF：`loop()`（1392-1513），每帧处理拖拽/抛掷/目标移动/到达/idle 自动 `scheduleNext()`（1459-1461）；活动 world 目标每帧 `validateActiveWorldMove()`（1435-1458）。`arrived()`（953-959）清目标、state idle、调 `scheduleNext()`。
- 睡眠：`scheduleNext` timer 回调若 `idleFor > 28000` 调 `goSleep()`（878-881）；sleep 状态清 `nextTimer` 并停止调度（980-989），需用户交互/`wake()` 恢复。
- 用户/生命周期清理：`onPointerDown` `cancelWorldMove('user-drag')`（1078-1079）；右键 `menu-open`、关闭宠物 `pet-disabled`、`onWindowResize` `resize`、`onVisibilityChange` 隐藏、`route.fullPath` watcher `route-change`、geometry/move flags `feature-disabled/geometry-disabled/move-disabled`、`onUnmounted` `unmounted` + `petLayerMounted=false` 首行（1755+，R1 修复）；`reducedMotion` 动态监听及取消移动（1562-1597 等）。
- `isWorldMoveEligible()`（658-672）要求：settings.enabled、roam、!reduceMotion、hostVisible、!document.hidden、!pos.dragging、!menuOpen、!busy、state==='idle'、!pos.target、targetOwner==='none'、worldGeometryEnabled、worldMoveEnabled。

**E. `FeatureFlags.ts` / `PetRuntime.ts`**
- `uiWorldGeometry`、`uiWorldMove` 独立默认 false（18-27），同一 v1 `wb-pet-feature-flags` 存储严格布尔/损坏回退（129-161）；`FeatureFlags.setFlag` 同步通知监听器（95-110）。
- `PetRuntime.syncCapabilities()` 在 start/resume/feature changed/适配器状态变化时调用各能力 `sync()`（67-77、89-95）；pause 调 `pause()`，destroy 调 `dispose()`（79-155）。

**F. 架构文档约束（`docs/LIVING_PET_ARCHITECTURE_V2.md`）**
- §6.4（616-622）：只有 `PetLayer.scheduleNext()` 可以安排下一个自主行为；状态源/pet 行为执行唯一；定时器/监听唯一登记；禁止每帧/每组件新增 Observer。
- §9.5（973-992）：世界几何只读、事件驱动、无全量扫描/高频轮询约束；世界建议只读，由 PetLayer 最终校验/执行；World Engine 不得直接写 pos/控制物理/创建第二套调度器。
- 9.1 §14.1（539-549）：PetLayer 只依赖独立只读 Consumer Port，不依赖 Host/World；Host 是唯一 Provider 创建/注册/清理所有者，Provider 无状态/无 timer/rAF/DOM/缓存；无通用命令总线/多消费者。
- 9.1 §14.2（779-795）：`revision` 改变允许重校验继续；`capturedAt` 过期拒绝/回退；无事件老化需单独设计按需只读刷新（未被 T2 包含）。
- 8.2 报告 §7（159-183）：Observer 事件驱动、100ms 合并、限域 scroll、不绑 document/window capture、无 MutationObserver/rAF/interval/轮询。

### 2.3 当前真实调用链（无按需刷新入口）

```mermaid
flowchart LR
  subgraph PET["PetLayer（唯一位置/物理/调度权威）"]
    SN["scheduleNext() timer 800-1800ms"]
    LD["本地 walk 决策 62%"]
    TA["tryStartWorldMoveSuggestion()"]
    VAL["PetLayer 最终校验<br/>bounds/obstacles/到达预算"]
    LOOP["唯一 loop() rAF"]
    CANCEL["cancelWorldMove / 生命周期清理"]
  end
  subgraph PORT["独立 UIWorldMoveSuggestion"]
    CP["createUIWorldMoveConsumer()"]
    REG["单槽 Provider 注册<br/>identity + generation"]
    PR["Provider takeSuggestion / validateSuggestion"]
  end
  subgraph HOST["PetRuntimeHost（唯一生命周期所有者）"]
    H1["创建 world UIWorldObserver"]
    H2["创建 Provider（getSnapshot + flags）"]
    H3["注册/注销 Provider & Consent"]
  end
  subgraph OBS["UIWorldObserver（唯一几何采集者）"]
    SYNC["sync/pause/dispose"]
    EV["事件驱动入口<br/>route/visibility/resize/RO/IO/限域scroll"]
    SR["private scheduleRefresh()<br/>100ms 单 timer"]
    FL["flush()<br/>发布冻结快照 revision/capturedAt"]
  end
  FF["FeatureFlags<br/>uiWorldGeometry / uiWorldMove"]
  SN --> LD --> TA --> CP --> REG --> PR -->|"getSnapshot()"| OBS
  PR -->|"null / validation reason"| TA
  TA -->|"通过/不足"| VAL
  VAL -->|"成功 startWalk 或 floor 回退"| LOOP
  LOOP -->|"每帧 validateSuggestion"| CP
  LOOP -->|"到达/取消后 scheduleNext"| SN
  CANCEL --> CP
  H1 --> OBS
  H2 --> PR
  H3 --> REG
  FF -->|"flags 变化 → Host sync"| OBS
  EV --> SR --> FL
  FL -->|"getSnapshot()"| PR
  PR -.->|"当前无刷新请求入口"| OBS
```

**关键事实**：`scheduleNext` 自然 walk 分支在快照过期时调用 `takeSuggestion` 得到 `null` → 返回 false → 立即回退 floor（926-928）。`loop` 只对活动 world 目标调用 `validateSuggestion`；无活动目标时只做 idle 自动 `scheduleNext`。Observer 没有任何公开方法可触发 `scheduleRefresh()`，Host/Provider/Consumer 无刷新契约，所以静态页面只能等待外部 DOM/路由/可见性事件。

---

## 3. O-1 根因及已证实事实

### 3.1 已证实根因（【源码事实】+【既有记录】）

1. **快照刷新是纯事件驱动**：`UIWorldObserver.scheduleRefresh()` 仅由路由/页面/可见性/resize/RO/IO/限域 scroll/feature/runtime/pet 状态变化调用；静态无事件页面在上次 `flush()` 后没有 pending timer/rAF/DOM 读取。
2. **过期快照没有主动刷新路径**：`getSnapshot()` 不按时间重算；`capturedAt` 仅在 `flush()` 生成时写入；Provider 在 `takeSuggestion` 中 `now - capturedAt > 5000` 返回 null，`validateSuggestion` 对过期返回 `snapshot-stale`/`suggestion-expired`；`sync()` 在已有 snapshot 时不刷新（183）。
3. **PetLayer 调度无刷新入口**：`scheduleNext` 只在本地 walk 分支（62%）调用 `takeSuggestion`；sit/stretch/groom（38%）不调用 Provider；`arrived()`/动作结束/`wake()` 都不刷新快照；`loop` idle 只补 `scheduleNext`。
4. **时间线失配**：`scheduleNext` 等待 0.8-1.8s；sit 3.2-4.8s、stretch 2.3s（calico manifest）、groom 2.77s（calico manifest）；首次非 walk 动作后到下一次 walk 决策约 3.9-8.4s，常超过 5000ms；若第一次 stale 回退 floor，floor 步行耗时（可达数秒至十余秒）会继续拉大快照年龄，形成“stale→floor→更 stale”的循环，直到外部事件刷新。
5. **真实浏览器证据（【既有记录】）**：静态首页/`/file` 出现 6.5s 无 world 目标、快照 age 6299ms；恢复仅在事件刷新后；`reducedMotion`/sleep 等门控同样减少调度机会；此问题非 R1 生命周期修复范围。

### 3.2 与本设计直接相关的边界（【源码事实】）

- `UIWorldSnapshot` 字段精确为 `schemaVersion/revision/pageEpoch/capturedAt/viewport/contentArea/contentScrollMoved/regions`；Provider/T2 不使用 `regions`，不得新增字段（9.1 §11.2、准入清单）。
- `uiWorldGeometry` 与 `uiWorldMove` 独立：Observer 只受 geometry/runtime/pet enabled 门控，Provider source 同时检查两开关；关闭 move 不关闭 geometry；关闭 geometry teardown Observer。
- PetLayer 的 `worldMovePort` 只能在当前 Provider 注册存在时使用；Provider 注册/注销有 generation；Consumer dispose 后 no-op。
- 现有 100ms 合并 timer 是唯一允许复用的 Observer 刷新机制（`UIWORLD_UPDATE_DELAY_MS=100`）；现有测试断言无 document/window scroll、无持续 rAF/interval/MutationObserver（8.2 core；本轮不运行）。

---

## 4. 候选方案对比

### 4.1 方案 A：UIWorldObserver 直接暴露受控按需刷新接口

**形态**：Observer 增加 `requestRefresh()`，调用方（PetLayer 或通用调用方）直接调用；刷新单飞/合并由 Observer 负责。

| 维度 | 评估 |
|---|---|
| 优点 | 接口集中、无 Host 代理层代码；单飞/100ms 合并直接复用 Observer 内部；生命周期清理可在 Observer 内闭环 |
| 缺点/风险 | 1) 9.1 架构明确 PetLayer 只依赖独立 Consumer Port，不 import Host/Observer/DOM；让 PetLayer 直接持有/调用 Observer 会破坏依赖边界，App 挂载时序/组件测试耦合大（9.1 §14.1 已明确拒绝构造注入）；2) 若由 Host/Provider 调用，本质上仍是 Host 代理（即方案 B），同时暴露通用公共刷新可能被其他模块误用；3) 调用方容易绕过 Provider 的 `isSourceEnabled`/快照新鲜度判断，出现开关关闭或有效快照仍刷新；4) 自身不含 Provider 权限/隐私语义，需重复加门控 |
| 是否满足约束 | 若仅由 Host 调用可满足资源约束；但作为“Observer 公开直接接口”易破坏 PetLayer 只读 Port/依赖方向，不推荐 |

### 4.2 方案 B（推荐）：`PetRuntimeHost` 代理按需刷新

**形态**：
- `UIWorldObserver` 只增加一个极窄、受控的 internal-ish 方法（如 `requestRefresh(): UIWorldRefreshTicket`），仅 Host 创建的窄代理调用；不是通用命令总线。
- `PetRuntimeHost` 创建并持有 `UIWorldHostRefreshProxy`（闭包/实例），捕获 Host 实例身份/销毁状态，代理调用 `world.requestRefresh()`；Host cleanup 时 `dispose` 代理并注销 Provider/Consent，随后 `runtime.destroy()` → `world.dispose()`。
- `UIWorldMoveSuggestionProvider` 增加可选刷新前置判断方法（如 `requestRefreshIfStale({now})`），由 Host 注入刷新代理；Provider 先做 `isSourceEnabled` 短路 + 快照新鲜度判断，只有快照缺失/过期才调用代理。
- `UIWorldMoveSuggestionPort`（Consumer）暴露同名窄方法，包装当前 Provider 所有权/generation；旧 Host/旧 Provider 的 completion 经 Consumer wrapper 被判定 `superseded`，无法唤醒新实例。
- PetLayer 保持只依赖独立 Consumer Port；只在 `scheduleNext` 本地 walk 分支调用该方法；不持有 Host/Observer/FeatureFlags。

| 维度 | 评估 |
|---|---|
| 优点 | 1) 保持 PetLayer→独立只读/窄 Port→Provider 的既有依赖方向，不破坏 9.1 §14.1；2) Host 已是 Observer+Provider+注册生命周期唯一所有者，刷新代理与 Host 销毁/替换同一代际/cleanup 闭环；3) Provider 在读取快照前校验双开关与新鲜度，天然满足“有效快照不刷新/关闭不读快照”；4) 可在 Consumer/Provider 层做 Host/provider generation 隔离，旧 Host 请求不能启用新实例；5) Observer 仍只负责几何/刷新，不感知 PetLayer/Provider 语义 |
| 代价 | 1) 需新增 4 个很窄的文件内/跨模块契约点（Observer requestRefresh、Host proxy、Provider optional method、Consumer wrapper），实施时需同步类型/测试；2) 仍需设计 Observer 内部单飞/冷却/DOM flush 结果 settlement；3) 需要 PetLayer 增加 pending token 续体逻辑（§8）；4) 需以测试证明旧 Provider/旧 Host completion 不会唤醒新实例 |
| 是否满足约束 | **满足**：无新增 timer/rAF/Observer/轮询；无新快照字段/DOM 采集；PetLayer 仍唯一位置/物理权威；Provider 仍无 DOM/timer/rAF/缓存；Host 生命周期闭环；floor 回退规则不变（只增加已选 walk 决策的短暂刷新等待，见 §8.4） |

### 4.3 方案 C：其他更小耦合方案

| 子方案 | 说明 | 为什么不选 |
|---|---|---|
| C1：Provider 在 `takeSuggestion` 内部发现 stale 时直接触发刷新（无 PetLayer 新接口/续体） | Host 给 Provider 注入刷新回调，Provider 读 stale 时触发 Observer 刷新并返回 null；PetLayer 立即回退 floor；下一次自然调度再用新快照 | 代码改动看似最小，但：1) Provider 原有“无状态/只读/无副作用”契约被破坏，`takeSuggestion` 副作用需重新定义；2) 只有本地 walk 分支会触发刷新，非 walk 动作不触发（与 B 触发点相同），但刷新完成后无调度恢复机制，必须等 floor 走完+下一次自然调度，常再次过期（§3 时间线），可能持续出现“刷新→floor→再过期”的抖动；3) 无法满足“刷新成功后只恢复一次调度”的可观测语义，难以写确定性恢复测试；4) 仍需要 Observer 刷新接口与 Host 注入，复杂度并不比 B 少反而语义更弱 |
| C2：Observer 内部按快照过期时间自动刷新（定时/到期自动） | 增加一次性/周期过期 timer 自动 flush | 违反设计硬约束：新增周期/持续 timer，等价低频轮询；静态页面持续产生 DOM 读取与 revision 增长；与既有“无持续 timer/静态零资源”设计及测试冲突；不是 B-lite（不是按需） |
| C3：EventBus 新增刷新请求/完成事件或 Adapter 命令/组件 props 注入 | 通过新事件/适配器接口通知 Observer/PetLayer | 新增事件类型/载荷/订阅者或改变 Adapter/组件耦合，扩大架构面；违反“无通用命令总线/不新增 EventBus 事件”方向；生命周期/代际隔离及测试成本高于 B；`PetLayerAdapter` 现有契约不包含此命令，改造成本大 |
| C4：在 PetLayer 现有 loop rAF 中每帧或每次 idle 无条件检查并请求刷新 | 不新增 rAF 但把刷新挂在每帧/每 tick | 每帧/每自然 tick 无条件检查甚至刷新陈旧快照会变成高频轮询/忙循环；违背“只有确实需要建议且过期才刷新”；不可接受 |

### 4.4 结论

**唯一推荐：方案 B（Host 代理 B-lite）**。理由：在既有“PetLayer 独立 Port + Host 生命周期所有者 + Observer 只采集”的架构上增加最小必要接触点，同时把新鲜度门控放在 Provider、代际隔离放在 Consumer/Host、刷新合并放在 Observer、调度恢复留在 PetLayer，无单一层越权；A 会破坏依赖边界，C1 语义不足，C2/C4 违反无轮询/无高频约束，C3 扩大事件/适配器面。

---

## 5. 唯一推荐方案及接口契约

### 5.1 分层职责（设计建议）

1. **PetLayer（唯一位置/物理/交互/调度权威）**：
   - 自然调度 `scheduleNext` 本地 walk 分支 → 仅当 `isWorldMoveEligible()` 且双 flag 实际开启时调用 Consumer `requestRefreshIfStale({ now })`；
   - 若返回 `fresh` → 继续现有 `tryStartWorldMoveSuggestion()` / floor 回退；
   - 若返回 `refresh` → 保存单槽 pending token，等待完成；由现有 `loop()` 续体一次性重试世界建议/floor 回退；
   - 若 `unavailable/cooldown/rate-limited` → 立即按现有规则 floor 回退；
   - 不 import Host/Observer/FeatureFlags/DOM 几何模块。
2. **UIWorldMoveSuggestion.ts（独立契约）**：
   - 保留现有 `takeSuggestion`、`validateSuggestion`、Consent 完全兼容；
   - Provider 工厂 options 增加可选 `requestSnapshotRefresh?: () => UIWorldHostRefreshTicket`（由 Host 注入的代理回调；Host 自建 ProxyTicket Deferred 并登记 `pendingProxyTickets`）；
   - Provider 增加可选方法 `requestRefreshIfStale(request: {now:number}): UIWorldMoveRefreshDecision`；
   - Consumer Port 增加对应方法，负责 no-provider/异常保护与 Provider identity/generation 包装；
   - 统一刷新状态/结果类型（只含状态、原因、requestId，不返回几何）。
3. **PetRuntimeHost.ts**：
   - 创建窄 `hostRefreshProxy` 捕获 `currentHost`/`hostGeneration`/`destroyed`，仅代理 `world.requestRefresh()`；在 Host cleanup/销毁中先失效代理、注销 Provider/Consent，再 runtime.destroy；
   - 将 proxy 注入 `createUIWorldMoveSuggestionProvider` 的 `requestSnapshotRefresh` 选项；
   - 不向 PetLayer 传递 Host/world/Proxy 对象。
4. **UIWorldObserver.ts**：
   - 增加极窄 `requestRefresh(): UIWorldRefreshTicket`（无通用参数/命令），只允许 Host 代理调用；
   - 复用现有 `scheduleRefresh()` 100ms 单一定时器；增加 pending flight/completion 管理与取消 settlement；
   - 不改变 `getSnapshot()`/`flush()` 的数据结构、采集范围、隐私字段；不直接驱动 PetLayer。

### 5.2 接口契约（设计伪代码，不落地）

```ts
// ---------- UIWorldObserver（仅 Host 代理调用，非通用命令总线） ----------
type UIWorldRefreshRejectReason =
  | 'disposed'
  | 'inactive'
  | 'hidden'
  | 'route-disabled'
  | 'cooldown'
  | 'rate-limited'

type UIWorldRefreshOutcome =
  | {
      readonly status: 'refreshed'
      readonly requestId: number
      readonly revision: number
      readonly pageEpoch: number
      readonly capturedAt: number
    }
  | {
      readonly status: 'failed'
      readonly requestId: number
      readonly reason: 'inactive' | 'hidden' | 'route-disabled' | 'no-layout' | 'error'
    }
  | {
      readonly status: 'cancelled'
      readonly requestId: number
      readonly reason: 'teardown' | 'page-change' | 'hidden' | 'disposed'
    }

type UIWorldRefreshTicket =
  | { readonly accepted: false; readonly reason: UIWorldRefreshRejectReason }
  | {
      readonly accepted: true
      readonly coalesced: boolean // true: 加入已有 pending 事件刷新/并发请求
      readonly requestId: number
      readonly completion: Promise<UIWorldRefreshOutcome>
    }

class UIWorldObserver {
  // 现有 public 接口保持不变
  sync(): void
  pause(): void
  dispose(): void
  getSnapshot(): UIWorldSnapshot | null
  getRevision(): number
  getDiagnostics(): UIWorldObserverDiagnostics

  // 新增唯一受控接口（无 reason 参数，无几何返回；仅 Host 代理调用）
  requestRefresh(): UIWorldRefreshTicket
}
```

```ts
// ---------- UIWorldMoveSuggestion（独立契约，保持现有方法不变） ----------
type UIWorldMoveRefreshOutcome =
  | { readonly status: 'refreshed'; readonly requestId: number }
  | {
      readonly status: 'failed'
      readonly requestId: number
      readonly reason: 'inactive' | 'hidden' | 'route-disabled' | 'no-layout' | 'error'
    }
  | {
      readonly status: 'cancelled'
      readonly requestId: number
      readonly reason:
        | 'teardown'
        | 'page-change'
        | 'hidden'
        | 'disposed'
        | 'host-disposed'
        | 'provider-replaced'
        | 'consumer-disposed'
    }

// Host Refresh Proxy 边界票据：Host 自建 Deferred（登记 pendingProxyTickets），
// completion 仅返回最小 UIWorldMoveRefreshOutcome（不含 Observer 内部 revision/capturedAt 元数据）
type UIWorldHostRefreshTicket =
  | { readonly accepted: false; readonly reason: UIWorldRefreshRejectReason }
  | {
      readonly accepted: true
      readonly coalesced: boolean
      readonly requestId: number
      readonly completion: Promise<UIWorldMoveRefreshOutcome>
    }

type UIWorldMoveRefreshDecision =
  | { readonly status: 'fresh' } // 快照有效：绝不刷新
  | {
      readonly status: 'refresh'
      readonly coalesced: boolean
      readonly requestId: number
      readonly completion: Promise<UIWorldMoveRefreshOutcome>
    }
  | {
      readonly status: 'unavailable'
      readonly reason:
        | 'no-provider'
        | 'feature-disabled'
        | 'inactive'
        | 'hidden'
        | 'route-disabled'
        | 'cooldown'
        | 'rate-limited'
        | 'provider-error'
        | 'refresh-unsupported'
        | 'invalid-request'
    }

interface UIWorldMoveSuggestionProviderOptions {
  // 现有字段不变
  readonly getSnapshot: () => UIWorldSnapshot | null
  readonly isSourceEnabled: () => boolean
  readonly maxSnapshotAgeMs?: number
  readonly suggestionTtlMs?: number
  readonly random?: () => number
  // 新增（可选，保持旧测试自定义 Provider/工厂兼容；Host 注入的是带 pendingProxyTickets 包装的代理）
  readonly requestSnapshotRefresh?: () => UIWorldHostRefreshTicket
}

interface UIWorldMoveSuggestionProvider {
  takeSuggestion(request: UIWorldMoveSuggestionRequest): UIWorldMoveSuggestion | null
  validateSuggestion(
    suggestion: UIWorldMoveSuggestion,
    request: UIWorldMoveValidationRequest,
  ): UIWorldMoveValidationResult
  // 新增可选方法；缺失时 Consumer 返回 refresh-unsupported
  requestRefreshIfStale?(request: { readonly now: number }): UIWorldMoveRefreshDecision
}

interface UIWorldMoveSuggestionPort {
  takeSuggestion(request: UIWorldMoveSuggestionRequest): UIWorldMoveSuggestion | null
  validateSuggestion(
    suggestion: UIWorldMoveSuggestion,
    request: UIWorldMoveValidationRequest,
  ): UIWorldMoveValidationResult
  // 新增窄方法（Consumer wrapper 自建待结算票据、负责 provider generation/source/dispose 检查；
  // 内部维护 pendingConsumerTickets，dispose 立即 settle 全部 pending cancelled(consumer-disposed)）
  requestRefreshIfStale(request: { readonly now: number }): UIWorldMoveRefreshDecision
  dispose(): void
}
```

### 5.3 Host 代理与失败/合并语义（设计建议）

- **Host 代理**（内部对象，不挂到 `PetRuntimeHost` 公共 PetLayer 可见接口；内部契约见 §15.1）：
  - 捕获 `host` 身份、`hostGeneration`/`destroyed` 标志、`world` 与 `pendingProxyTickets: Set<ProxyTicket>`；
  - `requestRefresh()`：若 Host 已销毁/已替换/`runtime.getState()==='destroyed'` 或 `currentHost !== host`，返回 `{accepted:false, reason:'disposed'}`；否则调用 `world.requestRefresh()`，对 accepted ticket **创建 Host 自己的 Deferred/ProxyTicket**（登记 `pendingProxyTickets`、`settled` 守卫）并桥接 Observer completion（只映射为最小 `UIWorldMoveRefreshOutcome`，不外传 revision/capturedAt 元数据；底层晚到 `.then` 命中已 settled 则 no-op），返回 `UIWorldHostRefreshTicket`；
  - `dispose()`：置 destroyed、不再调用 world，并**同步遍历 `pendingProxyTickets` 将所有未结算票据结算 `cancelled(host-disposed/provider-replaced)`**、清空集合；Host cleanup 在现有 `disposeHostWorldMoveResources` 路径中先注销 Provider/Consent 并 dispose proxy，再 `runtime.destroy()`/`world.dispose()`。
- **Provider `requestRefreshIfStale`**：
  1. `request` 非法（`now` 非有限数/非对象）→ `unavailable(invalid-request)`；
  2. `isSourceEnabled()` 非 true → `unavailable(feature-disabled)`（**在 `getSnapshot()` 之前短路**，与 takeSuggestion 一致，关闭时零快照读取）；
  3. `snapshot = safe getSnapshot()`；检查 schemaVersion/字段与现有 Provider 相同的 `now >= capturedAt && now - capturedAt <= maxAgeMs`；
  4. 快照有效（fresh）→ `{status:'fresh'}`，**不调用刷新代理、不产生任何 timer/刷新**；`contentArea` 无效也属于 fresh（返回 fresh，后续 takeSuggestion 返回 null 并按原规则 floor 回退，不因内容区缺失反复刷新）；
  5. 快照缺失、schema/字段非法、`capturedAt` 过期/未来 → 若 `requestSnapshotRefresh` 未配置返回 `unavailable(refresh-unsupported)`；否则调用 Host 代理并映射 `UIWorldHostRefreshTicket`：
     - 代理/observer 拒绝（inactive/hidden/route-disabled/cooldown/rate-limited/disposed）→ `unavailable(reason)`；
     - accepted → 返回 `refresh`，completion 使用 Host ProxyTicket 的最小 `UIWorldMoveRefreshOutcome`（不含几何字段；Promise 永不 reject，异常捕获为 failed/provider-error）；
  6. 不访问 DOM，不创建 timer/rAF，不返回 snapshot/坐标/文本。
- **Consumer `requestRefreshIfStale`**：
  - disposed 或无 Provider → `unavailable(no-provider)`；
  - 捕获当前 `provider` 对象和 `moveProviderGeneration`，并维护 `pendingConsumerTickets: Set<ConsumerTicket>`；
  - 调用 provider 方法；缺失或抛异常 → `unavailable(refresh-unsupported/provider-error)`；
  - 对返回的 accepted ticket **创建 Consumer 自己的 Deferred/ConsumerTicket**（登记 `pendingConsumerTickets`、绑定捕获的 provider 与 generation、`settled` 守卫），桥接 provider completion：
    - `Consumer.dispose()` 时立即遍历 `pendingConsumerTickets` 将所有未结算票据结算 `cancelled(consumer-disposed)`，清空集合（不等待 provider/底层 Promise）；
    - 底层 completion 到达时：若已 settled 则 no-op；若 `currentMoveProvider !== provider || moveProviderGeneration !== capturedGeneration`（Host 替换/Provider 注销）→ 结算 `cancelled(provider-replaced)`；否则映射为 `refreshed/failed/cancelled`（只保留 status/reason/requestId，不传递几何/快照）；
  - 所有层均按 §15.1 的 settle-once 契约实现，不能只把底层 Promise 直接透传给 PetLayer。
- **Observer `requestRefresh` 拒绝/接受顺序**（详见 §6）：
  1. disposed → rejected `disposed`；
  2. `!isRuntimeAndFeatureActive()`（geometry 关闭/runtime 非 running/桌宠关闭）→ rejected `inactive`；
  3. `!pageActive` 或 hidden → rejected `inactive/hidden`；路由 mode disabled（或当前 route disabled）→ rejected `route-disabled`；
  4. 已有 pending refresh flight（包括 RO/IO/scroll/resize/visibility/事件触发的 100ms timer，或前一次按需请求）→ 加入同一 flight，返回 accepted `coalesced:true` + 同一 completion/requestId；**不新增 timer**；
  5. `now < demandCooldownUntil` → rejected `cooldown`（不设 timer）；
  6. `now - lastDemandStartedAt < minIntervalMs` → rejected `rate-limited`（不设 timer）；
  7. 否则复用现有 `scheduleRefresh()`（100ms 单 timer）创建 flight，记录 requestId/gateEpoch/pageEpoch/observer active 状态，返回 accepted `coalesced:false` + completion Promise。
- **异步完成语义**：
  - 返回 Promise 仅代表刷新 flight 结果，**不直接代表已有 World 建议/目标有效**；即使 `refreshed`，PetLayer 仍必须重新调用当前 `takeSuggestion`/`validateSuggestion`，按现有 pageEpoch/freshness/contentArea/TTL/bounds/obstacle/到达预算规则决定是否移动；
  - `refreshed` 仅当 `flush()` 完成并发布新冻结快照（revision 递增、capturedAt 更新）后 resolve；
  - `failed` 表示有效页面内刷新无法完成（flush 异常/无 layout/内部错误等），进入失败冷却；
  - `cancelled` 表示生命周期/路由/隐藏/销毁/请求被替代，不进入失败冷却（新激活会走正常事件刷新）；同步 rejected 不产生 Promise；
  - 所有 Promise 在 flush 成功、失败、隐藏、路由切换、teardown、pause、dispose、Host/Provider 替换、Consumer dispose 等路径必须由各层**自己的 Deferred**通过 `settled` 守卫 resolve 恰好一次（Host proxy 与 Consumer wrapper 在 dispose 时同步结算，不等待底层 Promise；详见 §15.1）；禁止 reject/未处理异常/悬空 Promise；
  - 同步异常由 Observer/Host/Provider/Consumer 各层 try/catch 隔离，映射 failed/unavailable。

---

## 6. 单飞、冷却和频率限制设计

### 6.1 单飞与合并（【设计建议】）

- **概念上统一的 refresh flight**：Observer 将现有 `refreshTimer`（100ms timer）与待结算 completion 关联为一个 flight（同一时刻最多一个 flight / 一个 timer）。无论是由现有事件（RO/IO/scroll/resize/visibility/路由等）先启动，还是 `requestRefresh()` 启动：
  - 在 flight pending 期间收到多个 `requestRefresh()` → 全部合并到同一 flight，返回相同 `requestId`/`completion`（`coalesced:true`）；不创建新 timer、不重复 flush；
  - 一个按需请求加入已有事件刷新时，事件刷新成功后同样结算该请求为 `refreshed`（因为快照已刷新）；若事件刷新因隐藏/teardown 被取消，则结算 `cancelled`；
  - `flush()` 执行过程中（JS 单线程内不会并发执行另一个 timer）不重入调度；`flush()` 之后若又有事件，按现有 100ms 合并机制重新安排下一 flight（不是同一个 demand 请求的额外 timer）；
  - `requestRefresh()` 在单飞期间返回 `coalesced:true`，**不创建任何新 timer/rAF/observer**。
- **需要修改 Observer 内部状态管理的点（设计，不实施）**：
  - `scheduleRefresh()` 创建/复用 timer 时要能关联 flight record（含 requestId、gateEpoch、pageEpoch、waiters/completion resolver）；
  - `flush()` 成功发布 snapshot 时结算 `refreshed`（带内部 revision/pageEpoch/capturedAt 给 Observer ticket；Consumer 层剥离）；
  - `flush()` 失败/异常/无法发布时结算 `failed` 并记录失败冷却；
  - `cancelRefresh()`/`deactivatePage()`/`teardownAll()`/`pause()`/`dispose()`/隐藏分支必须结算 `cancelled`，清空 flight 引用并取消 timer；不允许遗留未 resolve Promise；
  - `observationGeneration` 继续作为 timer/RO/IO/scroll 等回调的失效守卫；但按需请求自身的 `flush()` 内部 `updateDomObservation()` 可能重建 DOM 观察并递增 generation，**不能因自身的布局观察重建把同一 flight 误判取消**；请求取消判断使用 `disposed/gateEpoch/pageEpoch/active/route/hidden` + 显式 cancel/teardown 路径；timer 回调仍受 `observationGeneration` 守卫。

### 6.2 冷却与频率限制参数（【设计建议】+【待实测】）

| 参数 | 设计值 | 来源/依据 | 待实测/调整项 |
|---|---|---|---|
| 现有刷新合并延迟 | `100ms`（不变） | 源码 `UIWORLD_UPDATE_DELAY_MS = 100`（`UIWorldPolicy.ts:14`）；复用现有 single timer | 保持原值；若真实布局读取耗时高需测 |
| 快照有效期 / 建议 TTL | `5000ms / 4000ms`（不变） | 源码 `UIWorldMoveSuggestion.ts:9-10`；已有 F-01 UNKNOWN，本轮不调整 | 需 9.2B 后续 F-01 专项标定；本次只设计刷新机制，不借机改参数 |
| 按需刷新最小启动间隔 `UIWORLD_ON_DEMAND_REFRESH_MIN_INTERVAL_MS` | **1000ms（设计初值）** | 大于 10×100ms 合并窗口，避免请求风暴；远小于 5000ms 过期窗口，不阻碍静态恢复 | 需真实/模拟高频请求、长时静态恢复测量后确认；可调但必须记录依据 |
| 失败冷却 `UIWORLD_ON_DEMAND_REFRESH_FAILURE_COOLDOWN_MS` | **2000ms（设计初值）** | 覆盖 PetLayer `scheduleNext` 最大等待 1800ms + 100ms 合并 ≈1900ms，确保失败后不会在紧邻自然调度立即重试；仍允许后续自然调度重试，静态长运行最终可恢复 | 需注入失败 + 真实时间/假时钟测试；若实测自然恢复延迟过大可评估，但不得改为持续高频 |
| 单飞并发上限 | **1 flight / 1 timer**（结构不变量） | 复用 Observer 现有 `refreshTimer` 单飞机制 | 用 timer 计数断言验证 |
| 成功频率上界 | 由 Provider 快照新鲜度约束：同一快照 `capturedAt` 有效期内不请求；成功刷新后至少约 5000ms 内不会再因“stale”请求（除非快照缺失/生命周期重置） | maxAge 5000 源码事实 + Provider `requestRefreshIfStale` fresh 判断 | 真实高频布局变化需验证无风暴 |
| 失败次数限制 | 不做**周期/持续 timer** 的令牌桶；由“最小启动间隔 + 失败冷却”联合限制：失败后 2000ms 内拒绝；之后最快每 2000ms 一次，且仅有新的自然 walk 分支才会触发 | 拒绝持续轮询约束；静态页面每 2s 最多一次失败尝试，无后台定时器 | 需长时失败场景（如无 layout/注入错误）测试刷新次数上界与恢复能力 |

**补充规则**：
- **冷却延迟检查，不创建 timer**：`demandCooldownUntil`/`lastDemandStartedAt` 只是数值时间戳（使用 Observer 可注入 `now()`，默认 `Date.now`）；下次请求时比较时间，过期后自然允许，不需要任何“冷却到期 timer”；因此静态空闲/冷却期间 Observer 仍零 timer、零 rAF。
- **失败冷却仅针对 `failed`**：`failed` 记录 `demandCooldownUntil = now + 2000ms`；`cancelled`（隐藏/路由/teardown）不设置冷却（新激活/重新开启按正常生命周期刷新）；同步 rejected `inactive/hidden/route-disabled/disposed` 不设置冷却（条件不满足时不消耗冷却，重新激活后立即可用）；`cooldown` 期间再次请求直接 rejected，不重置冷却；`rate-limited` 不延长冷却，仅拒绝本次（下次满足最小间隔后允许）。
- **单飞优先于冷却/频率**：存在 pending flight 时，新的请求合并返回现有 completion（不产生新 timer/flush）；这样即使事件本身持续产生 100ms 合并刷新，按需请求也只跟随已有单飞，不叠加资源。冷却/频率只限制**新建按需 flight**。
- **防递归/防循环**：Observer 的 `flush()` 不因“刷新完成”自动再发起刷新；Provider 在 `refreshed` 后下一次 `requestRefreshIfStale` 读取当前快照应见 fresh 并返回 `fresh`；PetLayer 续体只尝试一次建议、不再请求刷新（§8）；若布局持续高频变化，已有 100ms 合并 + single flight 把事件刷新限制为最多每 100ms 一次，按需请求不会制造第二套周期/风暴。
- **静态页面长期恢复证明路径**：静态无事件 → 快照 age 超过 5000ms → 下一次自然 walk 分支（可能经过非 walk 动作/floor 周期）→ Provider `requestRefreshIfStale` 判定 stale → 若不在冷却/频率限制内则请求一次（复用 100ms timer）→ 成功后快照 capturedAt 刷新为当前时间 → PetLayer 续体下一次自然 attempt 取到新鲜快照（若页面仍符合门控/建议仍有效）→ 恢复 world 移动；失败则以 2000ms 冷却等待下一个自然 walk 机会重试，无后台持续轮询。

### 6.3 刷新状态机（详见 §10.3 图）

状态语义（设计）：
- `IDLE/ACTIVE`：无 pending flight；可接受请求（或由现有事件直接触发 100ms refresh）；
- `SCHEDULED`：存在唯一 100ms timer；可被并发请求/已有事件合并；
- `COOLDOWN`：逻辑时间态（`now < demandCooldownUntil`），无 timer；请求被拒绝；时间推进后自动允许；
- `INACTIVE/TEARDOWN`：geometry/runtime/pet/page/hidden 门控不满足；请求被拒绝，任何 pending flight 结算 cancelled，timer 取消；
- `FLUSHING -> SETTLED`：flush 成功/失败/异常/取消，结算 waiters，递增 revision/capturedAt（成功）或设置 failure cooldown（失败）。

---

## 7. 生命周期和取消机制

### 7.1 请求记录与代际字段（【设计建议】）

Observer 每次按需 flight 记录：`requestId`（Observer 内单调递增）、`gateEpoch`（teardown 递增）、`pageEpoch`（页面身份）、`startedAt`、`active`/`hidden` 门控引用、`completion` resolver/waiter 集合、`settled` 守卫。Host 代理记录 `host` 实例/`hostGeneration`/`destroyed`/`pendingProxyTickets`；Provider/Consumer 记录 `provider` 对象与 `moveProviderGeneration`/`pendingConsumerTickets`；PetLayer 记录本地单槽 pending `token`（单调递增）、`requestId` 与 `outcome`。任何异步完成返回时，必须依次通过：`petLayerMounted` + token 匹配 → Provider/Consumer 当前 generation 匹配 → Observer/PageEpoch/route/active/hidden 门控 → 当前 flags/eligibility；`cancelled/superseded` 结果按 §15.3 禁止调用 Provider/startWalk/scheduleNext，仅 `refreshed/failed` 在仍 eligible 时按 §15.2 L6 执行一次建议或 floor 动作；任一不符即丢弃，不启动任何移动。

### 7.2 生命周期事件处理表（全部覆盖任务书要求）

| 生命周期事件 | 请求发出前 | 请求已发出/刷新中 | 结果/后续 |
|---|---|---|---|
| **桌宠关闭** `settings.enabled=false` | `isWorldMoveEligible` false 不请求；Provider source/eligible 检查失败 | PetLayer `cancelWorldMove('pet-disabled')` + 清除 pending token；Adapter enabled=false → Host `syncWorldForPetState → world.sync → teardownAll`：`cancelRefresh`、取消 timer、结算 flight `cancelled(teardown)`、snapshot null | 旧 completion 被 token/Consumer 忽略；不刷新、不移动；重开桌宠会走新激活快照 event refresh，不复用旧请求 |
| **`uiWorldGeometry` 关闭** | PetLayer consent 处理 `geometry-disabled` 取消 world；Provider `isSourceEnabled` false；Observer request 会 rejected inactive | FeatureFlags 通知 Host → `runtime.syncCapabilities → world.sync` → `teardownAll`：`gateEpoch++`、取消 timer、移除所有监听/观察器、snapshot=null、结算 `cancelled(teardown)`；PetLayer 清 pending | 无快照/无后续刷新；旧 Promise ignored；重新开启后按正常激活/首次 100ms 刷新建立新快照 |
| **`uiWorldMove` 关闭** | PetLayer 清 pending/cancelWorldMove；Provider `requestRefreshIfStale` 在 `getSnapshot` 前短路返回 feature-disabled；不会调用代理 | PetLayer consent 监听同步清除 pending token；即使旧按需 flight 已完成/继续，Consumer wrapper 与 Provider 源门控保证无 World 建议；PetLayer token 失效，旧 completion 不唤醒移动；Observer 因 geometry 仍开启可能至多完成其已排队的单次几何刷新（无 World 消费、无新请求） | **丢弃过期结果**；不产生 World 建议/world 目标；后续请求被 Provider 源门控拒绝；floor 漫游保持（若桌宠启用且 roam）不受影响；不改变 geometry 独立语义 |
| **页面隐藏**（`document.hidden`/visibilitychange） | PetLayer 监听 cancels/stops loop；Observer request rejected `hidden`；Provider 不请求 | Observer `handleVisibilityChange` 隐藏分支：`cancelRefresh`（结算 cancelled）、`detachDomObservation`、snapshot=null；PetLayer `onVisibilityChange` 隐藏分支取消 world、停 loop、清 timer，pending token 失效 | 隐藏期间零刷新/零 timer/零 snapshot；旧结果不可能唤醒；恢复可见后 Observer 走原有事件刷新生成新快照，由正常自然调度产生新决策；旧 pending 不复活 |
| **路由切换/页面失活** | 路由 watcher `cancelWorldMove('route-change')`；Observer `mode` disabled 时 request rejected route-disabled | PetLayer route watcher 立即 invalidates pending；Observer `handleRouteChanged` → `deactivatePage()`（取消 timer、清快照/观察器、结算 `cancelled(page-change)`）；新页 `page:activated` → `activatePage` `pageEpoch++` + scheduleRefresh；旧 pageEpoch/requestId 失效 | 旧请求 completion ignored/被 Consumer/validation 视为旧 pageEpoch；旧目标/旧世界目标不复活；新页面按新快照从自然调度产生新建议（若有效） |
| **reducedMotion 开启** | PetLayer `isWorldMoveEligible` 要求 `!reduceMotion`，因此不请求；reducedMotion watcher 取消 world | 已在途 Observer 刷新可能完成几何快照，但 PetLayer watcher `cancelWorldMove('reduced-motion')` + invalidates pending token + 清 nextTimer；续体 eligibility 失败直接丢弃；不会启动 world 或 floor 移动 | 不产生任何移动；不请求新刷新；恢复 reducedMotion 关闭后由现有自然调度按新门控继续（不会复用旧请求/目标） |
| **用户拖动/抛掷** | `onPointerDown` 立即 `cancelWorldMove('user-drag')` + invalidates pending；`pos.dragging=true`/state drag/thrown；不请求 | 在途刷新完成不触发移动：pending token 已失效；`loop` 拖拽/抛掷分支正常运行；续体若晚到因 eligibility/state 不符丢弃 | 用户交互最高优先级；不恢复旧目标、不自动 floor 回退抢占拖动；抛出/落地沿用既有逻辑（落地后自然 scheduleNext） |
| **Host 销毁或替换** | Host 代理 disposed 返回 rejected disposed；Provider 注销后 Consumer 无 Provider 返回 unavailable | Host cleanup 在 `disposeHostWorldMoveResources` 中先注销 Provider/Consent（identity+generation）并调用 proxy.dispose：**proxy 同步结算全部旧 `pendingProxyTickets` 为 `cancelled(host-disposed/provider-replaced)`**；`runtime.destroy` → `world.dispose` 取消 timer/结算 flight cancelled；Consumer wrapper 自己的 `pendingConsumerTickets` 在代际不匹配/dispose 时立即结算 `cancelled(provider-replaced/consumer-disposed)` | 旧 Host 请求结果不触发任何新/旧实例移动；即使旧底层 Promise 晚到，仅命中已 settled ProxyTicket/ConsumerTicket 的 no-op；新 Host 创建独立 Observer/Provider/generation；新实例需经自己的正常调度/新刷新 |
| **PetLayer 卸载** | R1 `petLayerMounted=false` 首行；`invalidateWorldRefreshPending()` 立即清 pending；不再可能安排新调度/请求；`disposeWorldFeatureConsent` 调 `worldMovePort.dispose()` | Consumer dispose 立即结算全部 `pendingConsumerTickets` 为 `cancelled(consumer-disposed)`（不等待 Provider/Observer Promise）；PetLayer pending token 同步清空；`onUnmounted` 停 loop/清全部 timer、销毁 adapter/consent；Host adapter 解除触发 world teardown 清理 | 无回调唤醒已卸载组件；无 timer/rAF/订阅泄漏；R1 异步卸载保护继续有效 |
| **Observer teardown**（`pause/dispose/teardownAll/deactivatePage`） | Observer request rejected disposed/inactive；无 timer 新建 | `gateEpoch++`、`cancelRefresh` 清除 timer、按 §15.1 settleOnce 结算当前 flight `cancelled(teardown)`；`observationGeneration` 丢弃旧 RO/IO/scroll/resize/timer 回调；清 snapshot/订阅/DOM 引用 | 所有 waiters 都必须**恰好 resolve 一次**（Host/Consumer 各自 Deferred 亦同步结算）；无悬挂 Promise/旧 timer 回调写快照；重新激活从新 gate/pageEpoch/新刷新开始 |
| **页面快照或 `pageEpoch` 变化** | 请求前 Provider 检查 snapshot 新鲜度；pageEpoch 不同在 validate 拒绝 | 若事件刷新与按需 flight 合并，`flush()` 成功产生新 revision/capturedAt，旧请求 completion 返回 `refreshed` 但其中 pageEpoch 可能已是新值；PetLayer 续体重新执行 `takeSuggestion`/`validateSuggestion`（pageEpoch 不一致返回 `page-epoch-changed`），不会执行旧目标；若路由切换则旧请求 cancelled（见上）；若旧结果 pageEpoch 不匹配则丢弃 | 不复活旧 pageEpoch 目标；revision 变更仍按现有重校验语义处理；PetLayer 不使用旧 suggestion/旧 capturedAt 强行启动 |

### 7.3 取消/清理关键不变量（【设计建议】）

- 任何 `requestRefresh` 返回的 accepted Promise 在 Observer 取消/隐藏/路由停用/teardown/dispose/pause 时必须 resolve `cancelled`；Host/Consumer 层在所有销毁/替换路径必须**由自己的 Deferred 立即结算** `cancelled(host-disposed/provider-replaced/consumer-disposed)` 或让 wrapper 判定失效（详见 §15.1），不允许未决 Promise 长期挂起或等待底层旧 Promise。
- `scheduleRefresh()` 现有 `refreshTimer` 单飞与新增 flight waiter 必须共存：取消 timer 的地方必须同时结算 waiter；`flush()` 的每个提前 return 分支（disposed、inactive、hidden、route mode disabled/changed、no doc/win 等）都必须结算当前 flight（failed/cancelled）并清理状态；`try/catch/finally` 包裹 flush 内部，异常映射 `failed(error)` 并触发 cooldown。
- `refreshTimer` 回调仍受 `observationGeneration` 保护；`teardownAll/pause/dispose` 递增 `gateEpoch`；`deactivatePage` 清 pending flight/snapshot；任何旧回调不能写入新 flight/新 snapshot。
- PetLayer 生命周期处理中新增 `invalidateWorldRefreshPending()` 的调用点至少包括：`cancelWorldMove`（**必须在该函数 `if (!hadWorld) return` 早退判断之前无条件执行**；覆盖 user-drag/menu-open/pet-disabled/roam-off/character-change/host-hidden/route-change/page-hide/unmounted/feature-disabled/geometry-disabled/move-disabled/reduced-motion 等）、`settings.enabled`/`roam` 关闭、visibility 隐藏、reducedMotion 开启、`hostVisible` 隐藏、`onUnmounted`、菜单/拖动/抛掷/交互抢占、hover 进入 look；确保所有导致 `isWorldMoveEligible` 变为 false 的路径都能使 pending 失效并清 token。
- **P-LOOP 安全门禁不变量（§15.2）**：`shouldLoop()` 定义保持现状（`petLayerMounted && !document.hidden && hostVisible && settings.enabled`），**不得加入/放宽 pending 条件来绕过关闭、隐藏、卸载等安全门禁**；当 pending 存在且上述有效运行条件成立时，唯一现有 loop 必须保持运行直至 pending 被消费或同步取消；任一安全门禁变 false 时必须**同步 invalidate pending 并 stopLoop**。创建 pending 时调用现有 `syncLoop()` 保证唯一现有 rAF 活动。详见 §15.2 P-LOOP/L1/L2/L4。

---

## 8. 刷新完成后的调度恢复机制（本次设计重点）

### 8.1 回顾现有入口与风险

- 现有 `scheduleNext()` 的本地 walk 分支（`PetLayer.vue:923-928`）是唯一调用 `tryStartWorldMoveSuggestion()` 的入口；`loop()` 的 idle 分支（1459-1461）在没有 `nextTimer` 且无目标时会调用 `scheduleNext()`；`arrived()`/动作结束会调用 `scheduleNext()`；`scheduleNext` 自身使用单 `nextTimer`，没有递归调用自身的设计。
- 如果刷新完成回调直接调用 `scheduleNext()`：会新增/重置 800-1800ms timer（虽然仍是现有 scheduler，但延迟 0.8-1.8s 后还要重新随机决策；若选到 sit/groom 等又会让快照老化；且可能发生 `nextTimer` 竞争、重复调度/“递归唤醒”风险）。如果立即让 floor 回退并仅等 floor 走完再查建议，floor 行走可能耗时 >5s 导致快照再次过期，无法可靠恢复。

### 8.2 推荐续体机制：PetLayer 本地单槽 pending token + 现有 `loop()` 单次消费（【设计建议】）

**状态**：仅在 PetLayer 组件内新增本地单槽（不进入全局/EventBus/快照）：
- `pendingWorldRefresh = { token: number, requestId: number, outcome: UIWorldMoveRefreshOutcome | null } | null`；
- 递增本地 `worldRefreshToken` 用于失效旧 Promise 回调；`worldRefreshOutcomeReady` 仅由 Promise completion 回调设置（**不执行任何移动/不调用 scheduleNext**）。

**流程**：
1. 在 `scheduleNext()` timer 回调进入本地 `walk` 分支时：
   - 先执行现有门卫/eligibility 检查（`isWorldMoveEligible()` 等）；若不允许 world 或双开关任一关闭，保持现有 floor 回退路径（不请求刷新）。
   - 调 `worldMovePort.requestRefreshIfStale({ now: Date.now() })`：
     - `fresh`：继续 `tryStartWorldMoveSuggestion()`（只读当前有效快照）；成功 return；失败则执行现有 floor 回退（`refreshObstacles/safeTarget/startWalk`）。
     - `unavailable`（cooldown/rate-limited/inactive/no-provider/feature-disabled 等）：**立即**按现有 walk 失败路径回退 floor（与原行为一致），不等待。
     - `refresh`（accepted）：创建 `pendingWorldRefresh = { token, requestId, outcome: null }`；注册 `completion.then(outcome => { if (!petLayerMounted) return; if (!pending || pending.token !== token) return; pending.outcome = outcome; })`（只记录，不动作）；**创建 pending 后同步调用现有 `syncLoop()`**，确保唯一现有 loop 处于活动状态（`shouldLoop()` 为真时若 `rafId` 为空仅启动同一 rAF；不新增第二个 rAF）；**本次 scheduleNext 回调直接 return，不调用 `startWalk`、不调用 `scheduleNext()`**；保持状态 idle（等待期间无目标、无 nextTimer）。
2. **等待期间（最多一个 Observer 100ms 刷新 flight；无新增 timer/rAF）**：
   - **P-LOOP 不变量**：`shouldLoop()` 定义保持不变（安全门禁 `petLayerMounted && !document.hidden && hostVisible && settings.enabled`；不因 pending 放宽/绕过关闭、隐藏、卸载门禁）。当 `pendingWorldRefresh !== null` 且 `shouldLoop() === true` 时，现有唯一 `loop()` **必须保持运行（底部持续 rAF 续约）**，直到 pending 被消费或同步取消；任何使 `shouldLoop()` 为 false 的生命周期路径必须**同步 invalidate pending 并 stopLoop**，不允许“loop 已停但 pending 仍等待”。
   - 现有 `loop()` 每帧运行；**pending 等待/消费分支不得提前 `return`**，必须始终执行到函数尾部现有 `if (shouldLoop()) rafId = requestAnimationFrame(loop)`。`loop()` 增加 pending 分支：在 idle 自动 `scheduleNext` 分支之前检查：
     - 若 `pendingWorldRefresh` 存在且 `pending.outcome === null`：**不调用 `scheduleNext()`**（防止等待期间另起自然决策 timer），继续现有渲染/鼠标 hover 等逻辑并保持底部 rAF 续约；若用户交互/状态变化使 eligibility 失效（如 hover 进入 look/menu/drag/动作），由失效 helper 清 pending token（状态离开 idle 时立刻 invalidate）。
     - 若 `pendingWorldRefresh` 存在且 `pending.outcome !== null`：进入步骤3。
3. **完成消费（现有 loop 下一帧，单次）**：
   - 先取出并清空 `pendingWorldRefresh`（及 outcome）**在进行任何动作之前**，确保一次性、不可重入；验证 `petLayerMounted` 和当前 token 匹配。
   - 若 `!isWorldMoveEligible()`（包括桌宠关闭、geometry/move 关、reducedMotion 开、隐藏、拖动/抛掷、菜单、busy、非 idle、已有目标等）：直接丢弃，不启动任何移动；仅清 pending；同帧跳过 idle 自动 `scheduleNext()`；后续帧按现有生命周期/用户状态规则恢复。
   - 若仍 eligible：
     - `outcome.status === 'refreshed'`：调用一次 `tryStartWorldMoveSuggestion()`（**不再调用 requestRefreshIfStale**；因为是同一已选 walk 决策的续体，不重新掷本地随机数）；成功则按现有流程启动 world walk；失败则执行现有 floor 回退 `refreshObstacles(performance.now()); const target = safeTarget(); startWalk(target.x, target.y)`。之后清空 pending，交给现有 `loop/arrived/scheduleNext` 链路。
     - `outcome.status === 'failed'`（刷新失败/错误/无 layout）：若仍 eligible，按原 walk 分支回退 floor 一次（与原语义一致）；清空 pending。
     - `outcome.status === 'cancelled'`（teardown/page-change/hidden/route/provider-replaced/host-disposed/consumer-disposed/被生命周期失效）：**不调用任何 Provider 方法（takeSuggestion/validateSuggestion/requestRefreshIfStale）、不 startWalk、不调用 scheduleNext，并跳过同帧 idle 自动调度**；仅丢弃 pending（若因 Host 替换而仍 eligible，也不从旧结果直接启动 floor/world；后续正常自然调度由 PetLayer 既有规则独立恢复，不由旧请求唤醒）。
4. **后续自然恢复**：world/floor startWalk 后复用现有 `loop` 移动、`arrived()` 或取消逻辑调用 `scheduleNext()`；后续所有自主行为仍只由现有 `scheduleNext`/动作 timer/loop 驱动。

### 8.3 明确回答重点问题

| 问题 | 设计答案 |
|---|---|
| 刷新完成后如何让现有 PetLayer 调度链重新检查建议？ | completion Promise 只设置 pending outcome；现有唯一 `loop()` 下一帧消费单次 pending token，继续本次已在 `scheduleNext` 选定的 walk 决策，调用一次 `tryStartWorldMoveSuggestion()` 或 floor 回退；不重新随机决策、不新增 watcher/事件回调驱动移动。 |
| 如何保证不新增 rAF 或第二套调度器？ | 不创建任何新 rAF、timer、interval、Observer 或事件总线；Observer 仅复用现有 100ms `scheduleRefresh()` timer（一次 flight）；PetLayer 复用现有唯一 `loop()` rAF 和已选 walk 决策续体；创建 accepted pending 后调用现有 `syncLoop()` 仅确保同一 loop 活动；floor/动作/到达后续仍调用既有 `scheduleNext()`。 |
| pending 时现有 loop 是否一定持续运行？ | **P-LOOP 不变量**：`shouldLoop()` 定义完全保持现有安全门禁（`petLayerMounted && !document.hidden && hostVisible && settings.enabled`），不得为了让 pending 完成而绕过关闭/隐藏/卸载门禁；当 `pendingWorldRefresh != null` 且 `shouldLoop() === true` 时，现有唯一 `loop()` 必须保持运行（底部 rAF 续约）直到 pending 被消费或同步取消；任何安全门禁失效必须同步 invalidate pending 并 stopLoop。详见 §15.2。 |
| 如何避免 `scheduleNext` 递归调用？ | completion 回调与 loop 续体**从不调用 `scheduleNext()`**；pending 期间 `scheduleNext()` 入口与 `loop` idle 分支均被 pending guard 禁止创建新 timer；续体只调用一次 `startWalk`/floor fallback；`cancelled/superseded` 清 pending 并跳过同帧 idle 自动调度；后续 `scheduleNext()` 仅由既有 `arrived()`/动作结束/正常 idle 分支在后续时序调用；`scheduleNext` 内部仍只有单个 800-1800ms timer，无同步/异步递归链。 |
| 如何避免刷新完成后重复触发刷新？ | 续体使用 `allowRefresh=false` 的 `tryStartWorldMoveSuggestion()`，不再调用 `requestRefreshIfStale`；pending 先清空再执行；成功刷新后 snapshot 为 fresh，下一次自然 walk 的 `requestRefreshIfStale` 返回 `fresh`（不刷新）；即使刷新失败，也只在本次 walk 回退 floor，不立即重试；下次需刷新受失败冷却 2000ms/最小间隔 1000ms/单飞约束；当前 requestId/token 只消费一次。 |
| 如果刷新期间页面状态发生变化，如何阻止旧结果唤醒移动？ | ① Observer 在 hidden/路由/geometry 关闭/桌宠关闭/teardown 时取消 timer 并结算 `cancelled`；② Host proxy 与 Consumer wrapper 各自持有 Deferred 与 pending 集合，dispose 时立即结算 cancelled，completion 校验 provider generation/disposed，Host 替换返回 `host-disposed/provider-replaced`；③ PetLayer 在 pending 失效 helper（含 `cancelWorldMove` 早退前无条件执行）、所有 cancel/lifecycle 回调中递增 token 清 pending；④ 续体执行前重新检查 `petLayerMounted`、token、`isWorldMoveEligible()`、当前 flags；`cancelled/superseded` 禁止调用任何 Provider 方法/startWalk/scheduleNext；任何一项不满足仅丢弃结果，不启动任何移动。 |

### 8.4 对 floor 回退语义的影响说明（必须在评审中确认）

【设计建议】当快照 stale/missing 且刷新请求**被接受**时，当前 walk 决策会将原“立即回退 floor”延迟到单次 Observer 刷新 completion（复用现有 100ms timer + 下一现有 loop 帧；若 Observer 拒绝/cooldown/rate-limit 则不延迟，立即 floor；若生命周期/用户交互发生则丢弃）。若刷新成功则尝试一次 world suggestion，失败或刷新 `failed` 仍回退到原 floor `safeTarget/startWalk`；本地 walk 概率（62%）、sit/stretch/groom 概率/时长、floor 目标选择、bounds/obstacles/物理规则均不改。**没有新增 floor 模式或新调度器**，但等待最多一个刷新 flight 是时序上的微小变化；若架构评审不接受此延迟，则备选只能是“立即 floor 回退 + 下个自然 walk 再重试”，但该备选存在 floor 耗时 >5s 再次 stale 的恢复风险（§3/§4 C1），因此本报告推荐接受该受控短延迟并在测试中验证最坏延迟（100ms 刷新 + 下一 rAF ≤~16ms；真实调度延迟待实测）。

---

## 9. 快照一致性设计

### 9.1 字段语义矩阵（【源码事实】+【设计建议】）

| 字段 | 当前语义（源码） | 按需刷新后的语义（设计） |
|---|---|---|
| `schemaVersion` | 固定 1（`UIWORLD_SCHEMA_VERSION`） | 不变；Provider/refresh 校验 schemaVersion===1；不改变快照结构/字段 |
| `revision` | 每次 `flush()` 成功发布快照 `revision += 1`（948），单调；不因 teardown 归零；不要求 DOM 数值变化 | 按需刷新成功也走同一个 `flush()`，每次成功递增 1；单调性保持。请求 record 捕获起始 revision；completion 的 `refreshed` 必须对应发布新快照；Consumer 不把 revision/capturedAt 暴露给 PetLayer（只需状态/ID）；旧 revision 建议仍按现有 `validateSuggestion` 重校验规则处理（目标有效继续并更新基线，无效取消） |
| `pageEpoch` | 仅在 `activatePage()` 递增（484）；隐藏/teardown 不递增但清空页面状态；路由切换/新激活递增 | 按需刷新（同页）**不改变** `pageEpoch`；路由切换/页面重激活时旧请求 cancelled，新激活递增；任何旧请求/旧建议带旧 pageEpoch 会被 `validateSuggestion` 返回 `page-epoch-changed`，不能复活旧目标 |
| `capturedAt` | `flush()` 成功时 `this.now()`（953）；仅成功发布时更新；默认 `Date.now` | 按需刷新成功时在 flush 发布时刻更新为当前时钟（比请求时刻晚约 100ms 合并延迟，具体以 flush 完成时刻为准）；失败/取消不改 capturedAt；不伪造/不提前更新；测试使用可注入时钟对齐 |
| 快照新鲜度 | Provider：`now >= capturedAt && now - capturedAt <= maxAgeMs`（当前 5000ms）；`takeSuggestion` 过期返回 null；`validateSuggestion` 所有 mode 过期 fail | 完全沿用同一判断；`requestRefreshIfStale` 采用同一 predicate，快照合法且 fresh → 返回 `fresh`，**绝不请求刷新**；仅缺失/过期/非法 shape 才请求；不增加“临近过期提前刷新”阈值（避免有效期内额外刷新） |
| `expiresAt`（建议字段，非快照字段） | `takeSuggestion` 中 `expiresAt = min(now + 4000, capturedAt + 5000)`；validate 检查建议未过期且 `expiresAt <= sourceCapturedAt + maxAgeMs` | 不变；刷新不会延长已有建议的 expiresAt，也不会复用旧建议；刷新只产生新快照，之后的建议按新 `sourceCapturedAt/sourceRevision + min(now+4000, capturedAt+5000)` 重新生成；旧 suggestion 过期/旧 pageEpoch/旧 capturedAt 继续被拒绝；不改变 TTL≤快照有效期规则 |
| `contentArea` / `viewport` / `contentScrollMoved` / `regions` | 现有白名单几何；8px 量化；不扩字段 | 完全不变；按需刷新只调用现有 `flush()` 同一解析/读取/量化/裁剪逻辑；不增加字段/标记/文本/aria/业务读取；不改变 O-2 监听范围 |
| `sourceRevision`/`sourcePageEpoch`/`sourceCapturedAt`（建议元数据） | 建议生成时来自快照 | 刷新成功后新建议用新快照对应值；刷新前旧建议不得被重新解释为新快照；`validateSuggestion` 以当前 snapshot 重新校验，revision 变化允许继续（现有语义）但 pageEpoch/freshness/contentArea/TTL 必须通过 |

### 9.2 版本与结果校验链（【设计建议】）

1. **请求前**：Provider `requestRefreshIfStale` 校验 flags、snapshot schemaVersion/数值字段/新鲜度；fresh 不发请求；stale/missing 发代理请求。
2. **刷新中**：Observer flight 校验 gateEpoch/pageEpoch/active/hidden/disposed；Host 代理校验 Host 身份/销毁；Consumer 包装校验 Provider 身份/generation；PetLayer 本地 token。
3. **刷新后**：
   - Observer 只在 `flush()` 成功发布冻结快照（`revision` 递增、`capturedAt=now`）时 resolve `refreshed`；返回给 Observer 的内部结果携带 `requestId/revision/pageEpoch/capturedAt` 供 Host/tests 校验；Consumer 层仅暴露 status/reason/requestId，不把原始快照/几何交给 PetLayer；
   - PetLayer 续体重新调用当前 `takeSuggestion` + `validateSuggestion`，按现有规则检查 `schemaVersion/pageEpoch/capturedAt/contentArea/TTL`；不直接将 Observer completion 当作目标授权；
   - 任何旧 requestId、旧 provider generation、旧 Host、旧 pageEpoch、旧 token、hidden/closed 状态的结果均丢弃；`validateSuggestion` 继续拒绝过期/越界/旧页；旧目标取消与 floor 回退顺序保持“先清旧目标再决定回退”（现有 `cancelWorldMove`/`clearPosTarget` 语义不变）。
4. **不变性**：不新增 UIWorldSnapshot 字段、DOM 标记/采集范围、事件类型、FeatureFlags key；不改变 v1 持久化格式、默认开关和独立关系；不把几何写入日志/存储/EventBus/AI/Behavior/Pet2D。

---

## 10. Mermaid 架构图、时序图、状态机

### 10.1 模块关系图

```mermaid
flowchart LR
  subgraph PL["PetLayer（位置/物理/交互/唯一调度权威）"]
    SN["scheduleNext() 本地 walk 分支<br/>仅此时检查建议需求"]
    PEND["单槽 pendingWorldRefresh<br/>token + requestId<br/>P-LOOP: 有效运行条件成立时<br/>唯一 loop 必须持续续帧"]
    LOOP["现有唯一 loop() rAF<br/>续体消费一次"]
    EXEC["tryStartWorldMoveSuggestion<br/>bounds/obstacles/到达预算 / floor 回退"]
  end
  subgraph WM["UIWorldMoveSuggestion.ts（独立薄契约）"]
    CP["Consumer Port<br/>take/validate/requestRefreshIfStale/dispose"]
    PR["Provider<br/>flags 短路 + 新鲜度判断<br/>take/validate/requestRefreshIfStale"]
    REG["单槽注册 currentMoveProvider<br/>+ moveProviderGeneration"]
  end
  subgraph HOST["PetRuntimeHost（生命周期/刷新代理所有者）"]
    HPROXY["窄 Host Refresh Proxy<br/>hostGeneration / disposed 检查"]
    HREG["创建/注册/注销 Provider & Consent"]
  end
  subgraph OBS["UIWorldObserver（唯一几何采集者）"]
    REQ["requestRefresh() 受控接口<br/>单飞/冷却/频率/取消"]
    SR["现有 scheduleRefresh() 100ms 单 timer"]
    FL["flush()<br/>现有白名单字段采集 + 发布快照"]
    SNAP["UIWorldSnapshot<br/>revision/pageEpoch/capturedAt..."]
  end
  FF["FeatureFlags<br/>uiWorldGeometry / uiWorldMove"]
  CONSENT["UIWorldFeatureConsentPort"]
  PET2D["Pet2D（渲染）"]
  AIB["AI / Behavior（不接触几何）"]

  SN -->|"需要建议且 stale/missing"| CP
  CP --> PR
  PR -->|"fresh: 不刷新"| SN
  PR -->|"仅 stale/missing"| HPROXY
  HPROXY --> REQ
  REQ --> SR --> FL --> SNAP
  PR -->|"getSnapshot() 只读"| SNAP
  HPROXY -->|"ProxyTicket Deferred<br/>pendingProxyTickets/settleOnce"| CP
  CP -->|"ConsumerTicket Deferred<br/>pendingConsumerTickets/settleOnce"| PEND
  PEND -->|"P-LOOP 有效运行条件成立<br/>同步 syncLoop/唯一 loop 持续"| LOOP --> EXEC
  EXEC -->|"world/floor startWalk"| PET2D
  HREG --> REG --> CP
  HPROXY --> OBS
  HOST --> HPROXY
  FF -->|"Consent 映射/Feature 变更 sync"| CONSENT
  CONSENT -->|"flags 门控"| PL
  FF -->|"Host syncCapabilities → world.sync"| OBS
  PL -. "禁止直接依赖/调用" .-> HOST
  PL -. "禁止直接 import/ref" .-> OBS
  AIB -. "禁止获取快照" .-> SNAP
```

### 10.2 按需刷新时序图

```mermaid
sequenceDiagram
  participant S as PetLayer.scheduleNext timer
  participant C as UIWorldMoveConsumer/Port
  participant P as UIWorldMoveSuggestionProvider
  participant H as PetRuntimeHost Refresh Proxy
  participant O as UIWorldObserver
  participant L as PetLayer loop (现有唯一 rAF)

  Note over S: 自然调度到本地 walk 分支<br/>isWorldMoveEligible() 通过
  S->>C: requestRefreshIfStale(now)
  C->>P: requestRefreshIfStale(now)
  P->>P: isSourceEnabled() 先短路；不满足→unavailable
  P->>O: getSnapshot() 只读
  alt snapshot schema/新鲜度有效（now-capturedAt <= 5000）
    O-->>P: snapshot
    P-->>C: {status:'fresh'}
    C-->>S: fresh（不刷新）
    S->>S: 继续 tryStartWorldMoveSuggestion() → world/floor
  else snapshot 缺失/过期/非法
    P->>H: requestSnapshotRefresh()（仅 stale/missing）
    H->>O: requestRefresh()
    alt 拒绝：inactive/hidden/route/cooldown/rate-limited/disposed
      O-->>H: accepted:false(reason)
      H-->>P: rejected
      P-->>C: unavailable(reason)
      C-->>S: unavailable
      S->>S: 立即按现有规则回退 floor（不等待）
    else 接受或合并已有 pending 刷新
      O->>O: 复用现有 scheduleRefresh() 100ms 单 timer
      H->>H: 创建 ProxyTicket Deferred<br/>登记 pendingProxyTickets / settled 守卫
      H-->>P: UIWorldHostRefreshTicket（completion 为最小 outcome）
      P-->>C: refresh + completion（仅状态/ID，无几何）
      C->>C: 创建 ConsumerTicket Deferred<br/>登记 pendingConsumerTickets / 绑定 provider+generation
      C-->>S: {status:'refresh', requestId, completion}
      S->>S: 设置单槽 pendingWorldRefresh<br/>同步调用现有 syncLoop() 确保唯一 loop 活动<br/>不启动 floor，不调用 scheduleNext 递归
      par 等待单个 100ms flight（P-LOOP 有效条件下唯一 loop 持续）
        O->>O: timer 到期执行现有 flush()
        O->>O: 发布新冻结快照 revision+1,capturedAt=now<br/>settleRefreshFlight once
        O-->>H: raw completion（Host Proxy 桥接）
        H->>H: settle ProxyTicket once（已 dispose 则 no-op）
        H-->>C: 最小 completion
        C->>C: settle ConsumerTicket once<br/>校验 provider generation/disposed
        C-->>L: completion {status:'refreshed'}
        L->>L: 现有 loop 下一帧消费 pending token（一次性）
        L->>C: takeSuggestion/validateSuggestion（当前快照）
        alt 校验通过且边界/到达预算通过
          L->>L: startWalk(world) 复用既有 loop 移动
        else 无有效建议/校验失败/失败状态
          L->>L: 按现有 walk 分支回退 floor safeTarget/startWalk
        else 生命周期/交互失效或 cancelled/superseded
          L->>L: 仅清 pending 并跳过同帧 idle scheduleNext<br/>不调用 Provider/不启动任何移动
        end
      and 生命周期取消（见 10.5）
        H->>H: proxy.dispose 同步 settle 全部旧 ProxyTicket cancelled
        C->>C: consumer.dispose/代际不匹配同步 settle ConsumerTicket cancelled
        L->>L: token/generation 不符 → 丢弃
      end
    end
  end
```

### 10.3 Observer 刷新状态机

```mermaid
stateDiagram-v2
  [*] --> INACTIVE
  INACTIVE --> IDLE: sync/activate 条件满足，事件刷新创建快照
  IDLE --> SCHEDULED: requestRefresh() 通过门控/冷却/最小间隔<br/>复用 scheduleRefresh() 100ms 单 timer
  IDLE --> SCHEDULED: 现有事件触发 scheduleRefresh()<br/>（可被按需请求合并）
  SCHEDULED --> SCHEDULED: requestRefresh() 到来<br/>coalesced=true 同一 completion，不新增 timer
  SCHEDULED --> IDLE: flush 成功发布新快照<br/>settle refreshed (revision+1,capturedAt=now)
  SCHEDULED --> COOLDOWN: flush 失败/异常<br/>settle failed，设置 cooldownUntil=now+2000ms
  SCHEDULED --> INACTIVE: hidden/route/teardown/pause/dispose<br/>取消 timer，settle cancelled
  COOLDOWN --> IDLE: 仅下次请求时按 now 判断冷却已过<br/>无冷却 timer/wakeup
  COOLDOWN --> COOLDOWN: 冷却期间请求<br/>reject cooldown，不建 timer
  IDLE --> INACTIVE: geometry 关/桌宠关/runtime pause/dispose/路由 disabled/隐藏 teardown
  INACTIVE --> IDLE: 重新激活（新 pageEpoch/初始事件刷新）
  note right of COOLDOWN
    逻辑时间态：不创建 setTimeout/setInterval/rAF
    仅请求时比较 now；失败冷却 2000ms（设计初值待实测）
  end note
  note right of SCHEDULED
    单飞：同时最多一个 refreshTimer/flight
    100ms 合并；完成/取消必须 settle 全部 waiters 一次（settleOnce）
    所有 flush 提前出口/异常/cancel/teardown 均结算，不留永久 pending
  end note
```

### 10.4 PetLayer 刷新续体状态机

```mermaid
stateDiagram-v2
  [*] --> NORMAL_SCHEDULE
  NORMAL_SCHEDULE --> CHECK_FRESH: scheduleNext timer 本地 walk 分支<br/>isWorldMoveEligible 且双 flags 开
  CHECK_FRESH --> WORLD_OR_FLOOR: decision = fresh<br/>继续 take/validate
  CHECK_FRESH --> WORLD_OR_FLOOR: unavailable（含 cooldown/rate-limited/<br/>feature-disabled/no-provider）
  CHECK_FRESH --> AWAIT_REFRESH: decision = refresh accepted<br/>保存 token/requestId
  AWAIT_REFRESH --> AWAIT_REFRESH: completion 到达仅写 outcome<br/>不调用 scheduleNext/startWalk
  AWAIT_REFRESH --> CONSUME_ONCE: 现有 loop 下一帧 outcome 就绪<br/>先清空 pending（一次性）
  AWAIT_REFRESH --> DISCARDED: 交互/生命周期/安全门禁失效同步 invalidate<br/>（丢弃 pending，不移动、同帧不 scheduleNext）
  CONSUME_ONCE --> WORLD_OR_FLOOR: still eligible 且 refreshed/failed<br/>tryStart world 一次或 floor fallback
  CONSUME_ONCE --> DISCARDED: 不再 eligible 或 cancelled/superseded<br/>仅清 pending，禁调 Provider/startWalk/scheduleNext
  WORLD_OR_FLOOR --> NORMAL_SCHEDULE: 复用现有 loop/arrived/动作结束<br/>既有 scheduleNext 链路
  DISCARDED --> NORMAL_SCHEDULE: 仅后续帧按现有 idle/arrived 规则<br/>旧请求不唤醒移动
  note right of AWAIT_REFRESH
    P-LOOP: shouldLoop() 安全门禁不得被 pending 绕过；
    pending 存在且有效运行条件成立时唯一 loop 必须持续 rAF 续约（禁止提前 return）
    pending 期间 scheduleNext/loop idle 分支不得新建 timer
    安全门禁失效：同步 invalidate pending + stopLoop
    续体不请求第二次刷新 allowRefresh=false
  end note
```

### 10.5 取消与生命周期时序图

```mermaid
sequenceDiagram
  participant U as 生命周期/用户事件
  participant PL as PetLayer
  participant P as Provider/Consumer
  participant H as Host/Refresh Proxy
  participant O as UIWorldObserver

  Note over PL,O: 某按需刷新请求处于 pending（flight 已复用 100ms timer）
  alt 桌宠关闭 / uiWorldGeometry 关闭 / 页面隐藏 / 路由切换 / Host 销毁 / Observer teardown
    U->>PL: settings.enabled=false / geometry=false / hostVisible=false / route / unmount
    PL->>PL: cancelWorldMove(reason) + invalidateWorldRefreshPending<br/>清 pending token（必须在 cancelWorldMove 早退前；R1 petLayerMounted 守卫保留）
    Note over PL: P-LOOP：pending 存在且 shouldLoop() 安全门禁全部为真时<br/>唯一 loop 必须持续 rAF；门禁失效必须同步 invalidate + stopLoop
    alt 桌宠关闭 / Host 销毁 / geometry 关闭 / runtime pause/destroy
      PL->>H: Adapter enabled=false 或 FeatureFlags 变化 → Host sync
      H->>H: proxy.dispose() 同步 settle 全部旧 pendingProxyTickets<br/>cancelled(host-disposed/provider-replaced)
      H->>O: world.sync()/dispose()
      O->>O: teardownAll(): gateEpoch++ / cancelRefresh<br/>settle flight cancelled(teardown)、snapshot=null
      O-->>P: completion cancelled（被 token/generation/Host wrapper 丢弃）
    else 页面隐藏
      U->>O: visibilitychange hidden
      O->>O: cancelRefresh + settle cancelled + detachDomObservation<br/>snapshot=null；保留 visibility 监听
      U->>PL: onVisibilityChange: cancelWorldMove('document-hidden')<br/>invalidate pending + stopLoop/clearNextTimer
    else 路由切换/页面失活
      U->>O: route:changed → deactivatePage()
      O->>O: cancelRefresh + settle cancelled(page-change)<br/>清 snapshot/监听器；新页激活 pageEpoch++
      U->>PL: route watcher cancelWorldMove('route-change') + invalidate pending
    else Host 销毁/替换
      U->>H: disposeHostWorldMoveResources/host cleanup
      H->>P: unregister Provider/Consent（identity+generation）
      H->>H: proxy.dispose 立即 settle 旧 ProxyTicket cancelled → 旧底层 Promise 晚到 no-op
      H->>O: runtime.destroy → world.dispose()
      O->>O: dispose/teardownAll 取消 timer，settle cancelled(disposed)
      P-->>PL: Consumer wrapper settle ConsumerTicket cancelled(provider-replaced/consumer-disposed)
    end
  else uiWorldMove 关闭
    U->>PL: Consent move=false → cancelWorldMove('move-disabled') + invalidate pending
    PL->>P: Provider 源门控 isSourceEnabled=false；后续 requestRefreshIfStale 短路
    Note over O: 若该 flight 同时由已有事件 pending，可能完成一次几何快照刷新，<br/>但无 World 建议/无 PetLayer 续体唤醒；不产生新请求
  else reducedMotion 开启 / 用户拖动或抛掷 / 菜单 / 交互抢占
    U->>PL: reduceMotion change / pointerdown / drag / throw / menu
    PL->>PL: cancelWorldMove(reason) + invalidateWorldRefreshPending
    Note over PL: 状态脱离 idle/drag/thrown/菜单；续体后续到达时 eligibility=false 直接丢弃<br/>不刷新新请求、不启动 floor/world
  else 页面快照/pageEpoch 在刷新期间变化
    O->>O: 新事件刷新可能合并/产生新 revision/pageEpoch
    O-->>P: completion refreshed/cancelled
    PL->>P: 续体重新 take/validate；pageEpoch 不一致 → page-epoch-changed<br/>旧目标不执行/不复活
  end
  Note over PL,O: 所有取消路径：Observer/Host/Consumer 各层 Deferred 恰好 settle 一次；旧回调被 token/provider generation/gateEpoch/pageEpoch 丢弃；<br/>cancelled/superseded 禁调 Provider/startWalk/scheduleNext
```

---

## 11. 测试矩阵

> 说明：本轮只设计测试，不新增/修改/执行测试。测试层级：`Unit`（Observer/Provider/Consumer/Host 纯逻辑，可注入时钟/timer/RO/IO）、`PetLayer` 集成测试（真实 PetLayer 组件/harness）、`UI/Browser`（真实 App Chromium + 真实后端或明确边界）、`Regression`（既有全套）。测试需遵守 R1/R2 已有无泄漏/真实浏览器要求；不能用静态源码 grep 代替生命周期行为测试。

| # | 测试场景（任务书 15 项） | 层级 | 准备条件 | 操作 | 预期结果 |
|---|---|---|---|---|---|
| 1 | 静态页面快照超过 5 秒后，下一次需要 World 建议时能恢复 | Unit + PetLayer + UI/Browser | 双 flag=true、桌宠启用、静态页无事件；注入假时钟或真实等待使 snapshot.capturedAt 超过 5000ms；确保下一次自然 walk 决策/触发路径 | 让 PetLayer 进入本地 walk 调度并调用 `requestRefreshIfStale`；验证刷新完成与续体恢复；真实浏览器中可模拟/等待静态 5s+ | stale 时恰好发起 1 次按需 flight（复用 100ms timer），成功后 snapshot revision+1、capturedAt 更新；续体一次重查后可启动 world 目标（真实 DOM 矩形位移/在 contentArea 内）；无新增 timer/rAF/Observer；未产生忙循环/重复刷新；若目标不满足 bounds/预算则按规则 floor |
| 2 | 快照有效时不触发刷新 | Unit + PetLayer | snapshot 新鲜（age<=5000ms）、双 flag=true；记录 Observer request/flush/timer 计数 | 在自然 walk 分支调用 `requestRefreshIfStale` 并走 take/validate | 返回 `fresh`；Observer `requestRefresh`/scheduleRefresh/flush 调用数为 0、revision/capturedAt 不变；无新增 timer；正常从现有快照生成建议或按原规则 floor |
| 3 | 多个并发请求只触发一次刷新 | Unit（Observer/Provider/Consumer） | 双 flag=true、主动 stale snapshot；可 hook Observer timer 计数/延迟 | 在同一 tick/100ms 内连续多次调用 `requestRefresh()`/`requestRefreshIfStale()`（含事件刷新已 pending 的场景） | 仅 1 个 100ms timer/1 次 flush/1 次 revision 递增；并发请求返回同一 flight requestId/completion 且 `coalesced=true`；所有 waiter 得到一致 outcome；不新开第二 timer/flush |
| 4 | 刷新失败后冷却生效 | Unit + PetLayer | 注入 flush 失败/异常（或活跃页面内无 layout 等失败条件）；可控时钟；记录 timer/request 次数 | 触发第 1 次刷新并失败；立即再次请求；推进时钟超过 2000ms 后再次请求 | 第 1 次返回 `failed` 并设置 cooldown；冷却期内请求 rejected `cooldown`、不创建 timer；冷却到期后允许新请求；失败期间不会每 tick 重试/风暴；无冷却专用 timer；静态长运行在后续自然 walk 仍可重试恢复 |
| 5 | 刷新成功后只恢复一次调度 | PetLayer 集成 | stale snapshot、walk 决策已选定；记录 `tryStartWorldMoveSuggestion`、`requestRefreshIfStale`、`scheduleNext`、`startWalk`、timer/rAF 次数；hook completion | 触发 stale walk → accepted refresh → 观察 completion 后 loop 续体与后续 | 续体只消费一次 pending；只调用一次 take/validate 或 fallback；不再次调用 `requestRefreshIfStale`；不新增 `scheduleNext` 递归/额外 timer；world/floor 只启动一次；无重复目标、无重复 start 事件；后续调度只在 arrived/动作结束/正常 loop idle 发生 |
| 6 | 页面隐藏期间不刷新 | Unit + PetLayer + UI/Browser | 双 flag=true/桌宠启用；准备 pending 请求或可触发请求；监听 visibilitychange | hidden 前/期间触发请求、在 pending 时隐藏、隐藏期间发送 scroll/resize/请求、恢复可见 | 隐藏时 Observer 取消 timer、settle cancelled、detachDomObservation/snapshot=null；PetLayer 停 loop/清 pending；隐藏期间无刷新/revision/无新 snapshot；旧 completion 不唤醒；恢复可见按原有事件刷新生成新快照，不复用旧请求 |
| 7 | 桌宠关闭后不刷新 | Unit + PetLayer + UI/Browser | 桌宠启用、双 flag=true；先触发 pending 刷新，再通过真实 UI/设置关闭桌宠（或 adapter enabled=false） | 关闭桌宠后推进时间/触发 resize/scroll/请求；检查 Observer/Host/PetLayer | Host sync → world teardown：取消 timer、settle cancelled、snapshot=null、订阅/RO/IO/scroll/resize/visibility 归零；PetLayer pending 清空、loop 停止；关闭后不产生任何刷新/移动；不再调用 Provider |
| 8 | geometry 关闭后不刷新 | Unit + PetLayer + UI | 双 flag=true 或仅 geometry=true；刷新 pending/已 stale | 关闭 `uiWorldGeometry` 标志（真实设置面板/Host FeatureFlags）；触发请求/推进时间 | FeatureFlags→Host→world.sync teardown：gateEpoch++、取消 refresh timer、pending cancelled、snapshot=null/监听器清理；Provider `isSourceEnabled=false` 不读快照；之后请求 rejected inactive；无新快照/无刷新；旧结果不唤醒；floor 行为不受 geometry 关闭以外的 world gate 影响（现有规则） |
| 9 | move 关闭后不产生 World 建议 | Unit + PetLayer + UI | snapshot stale 或 pending；双 flag=true | 关闭 `uiWorldMove`（真实 UI/FeatureFlags）；尝试自然 walk/请求/等待旧 completion | PetLayer consent 清 pending/cancelWorldMove；Provider `requestRefreshIfStale` source 短路返回 feature-disabled 且 `getSnapshot` 调用不增加（优先于快照读取）；不产生 World 建议/world 目标/续体唤醒；不发起新按需刷新；几何开关独立保持；floor 漫游继续正常 |
| 10 | 路由切换后旧请求不能复活旧目标 | Unit + PetLayer + UI/Browser | 旧页 world pending refresh 或 active world 目标；记录旧 pageEpoch/requestId/target | 请求 pending 期间/结束后执行真实路由切换；新页激活后再等待/触发自然调度 | 旧请求 cancelled(page-change)/token 失效；pageEpoch 递增；旧 completion 即使到达也被 token/provider/Consumer/`validateSuggestion(page-epoch-changed)` 拒绝；旧目标不复活/不移动；新页仅按新 pageEpoch 与新快照产生正常新建议（若满足条件） |
| 11 | Host 替换后旧 Host 请求不能唤醒新实例 | Unit（Host/Provider/Consumer + fake Observer） + PetLayer | Host A 创建并进入 pending refresh；准备 Host B 创建/替换；记录 provider generation/instance | 在 A pending 时 destroy/replace Host A → 创建 Host B；让 A 的 completion（人为延迟）到达 | A 的 world.dispose/取消 timer 并 settle cancelled；A Provider 已注销；Consumer wrapper 对 A completion 返回 `provider-replaced`/旧 token 失效；PetLayer 不启动任何来自 A 的移动/不调用新 Host 的目标唤醒；B 拥有独立 generation/Observer，仅能由 B 自己的新调度/刷新启动；无泄漏/旧回调不触碰新实例 |
| 12 | reducedMotion 开启后不刷新 | Unit + PetLayer + UI/Browser | mock/真实 `matchMedia('(prefers-reduced-motion: reduce)')`；双 flag=true | 开启 reducedMotion 后触发/处于 pending；检查请求、Observer、PetLayer 状态与移动 | reduceMotion 开启后 `isWorldMoveEligible` false，不发起 `requestRefreshIfStale`；若开启发生在 pending，PetLayer watcher 取消移动/invalidates token/清 timer；旧 completion 被丢弃；不产生 world/floor 移动；Observer 即使完成已有几何刷新也不会唤醒；关闭 reducedMotion 后按正常门控恢复调度 |
| 13 | 拖动期间不刷新 | PetLayer + UI/Browser | 双 flag=true、桌宠启用；准备 idle stale 或 pending | 在 pending/自然调度前真实 pointerdown 拖动或抛掷；持续移动/释放；检查请求计数/移动 | pointerdown 立即 `cancelWorldMove('user-drag')` + invalidate pending；拖动/抛掷期间/之后不发起刷新请求；旧 completion 不启动任何移动/floor；状态 drag/thrown 与物理/轨迹正常；落地后仅由既有逻辑自然调度恢复 |
| 14 | 高频布局变化不会形成刷新风暴 | Unit + UI/Browser | 双 flag=true；记录 timer/flush/request/刷新次数；模拟/真实快速 resize/RO/IO/scroll 变化与重复请求 | 高频触发布局事件并叠加按需请求；推进数秒假时钟/真实时间 | 现有事件刷新仍最多每 100ms 一个 timer、单次 flush 合并；按需请求加入 pending flight 不新增 timer；同一时刻最多 1 flight/1 timer；成功受 5s freshness 自然限制，失败受 2000ms cooldown，新启动间隔 1000ms；无无限 flush/无递归刷新/无持续 rAF 新增；刷新次数有明确上界；静态停止变化后可在需要时恢复 |
| 15 | 原有 floor 漫游不受影响 | Regression + Unit + UI/Browser | 双 flag 关闭/geometry off/move off/refresh fresh/stale failure/cooldown 等组合；既有 floor 测试基线 | 执行既有 floor/动作/睡眠/拖拽/菜单/隐藏/路由与 7.1–9.2B-R1 回归；对比 floor 概率/目标/bounds/障碍/动画 | floor 本地规则概率（62/16/11/11）、动作时长（sit 3200-4800、stretch/groom manifest 时长）、`safeTarget`/bounds/obstacles/`arrived`/loop/位置持久化行为不变；仅接受刷新 deferred 的 walk 分支最多等待一个 100ms flight，拒绝/失败/取消时按原规则 floor；无旧目标复活、无双重目标、无新增 timer/rAF/DOM 采集；既有断言全部通过（实施阶段执行） |

**附加测试（建议纳入实施验收）**：
- Provider/Consumer 兼容旧自定义 Provider（无 `requestRefreshIfStale`）→ unavailable/refresh-unsupported，旧 9.2B 核心用例不坏；
- Host proxy 在 Host 已销毁/替换后调用、Provider 注册/注销并发、Provider 抛异常 → rejected/unavailable/failed，无未处理异常；
- Observer 在 `flush()` 成功后立刻 teardown/hide/route 切换、同时多个 waiter、已有 event refresh pending 时加入 → waiter 每个恰好 settle 一次；无悬空 Promise/timer；
- PetLayer 卸载时 pending Promise 晚到（R1 挂起场景）→ `petLayerMounted`/Consumer dispose/loop 停止后无调用/无 timer/rAF/Provider 调用；
- 隐私哨兵：刷新前后快照字段精确 8 个，无文本/aria/表单/业务哨兵进入快照/刷新结果 Promise/日志/localStorage；无 AI/Behavior/EventBus 几何传播；
- 性能基准：requestRefreshIfStale 纯内存耗时、100ms flush 既有读取耗时、静态空闲 0 新增 timer/rAF、长时静态（如 30 分钟模拟/真实）刷新次数上界与恢复延迟；F-01 的 5000/4000 仍需独立测量，不得由本设计测试替代；
- **§15.4 三问专项测试（与上表 15 项互补，全部纳入实施验收）**：
  - `S1-settle-matrix`：Observer 所有 flush 出口/异常/取消、Host/Consumer dispose 下每张票据恰好 settle 一次、无永久 pending；
  - `S2-host-immediate-dispose`：Host proxy dispose 不等待底层 Promise 立即结算旧 ProxyTicket，新 Provider 不被旧完成调用；
  - `S3-loop-no-deadlock`：必须显式覆盖 **P-LOOP 不变量**——`pendingWorldRefresh != null ∧ shouldLoop() === true` 时唯一现有 loop 持续 rAF 续约、无提前 return；**关闭/隐藏/卸载/桌宠关闭等安全门禁失效时同步 invalidate pending 并 stopLoop，不得绕过门禁**；outcome 到达下一帧单次消费，无死锁；
  - `S4-no-recursive-schedule`：completion/续体不调用 `scheduleNext`，续体至多一次 take/validate 或 floor fallback；
  - `S5-old-request-late-arrival`：Host 替换/路由切换/关闭重开/隐藏恢复后旧 Promise 延迟完成不影响新实例；
  - `S6-invalidations-before-return`：`cancelWorldMove` 在 `hadWorld=false` 早退前无条件清 pending，所有生命周期/交互/门禁路径同步失效。
  - 断言细节见 §15.4；其中 `S3` 的 P-LOOP/安全门禁断言与 `S1/S2/S5` 的 settle/代际断言为实施准入必过项。

---

## 12. 性能、隐私和兼容性评估

### 12.1 性能（【设计建议】+【待实测/UNKNOWN】）

- **新增调用开销**：仅当 PetLayer 进入本地 walk 分支（自然决策 62%）且 `isWorldMoveEligible` 成立时，多一次 Provider `requestRefreshIfStale` 纯内存检查（`isSourceEnabled` 布尔 + `getSnapshot()` 指针/字段读取 + 数值比较，O(1)，无 DOM/layout）；快照 fresh 时到此为止，不做任何刷新。
- **刷新开销**：仅 stale/missing 时复用 Observer 已存在的 `scheduleRefresh()` 100ms 单 timer；每次成功刷新执行一次现有 `flush()` 相同白名单 DOM 读取/计算（不扩大选择器/区域/字段）；不新增第二 timer/rAF/Observer；成功刷新受 5000ms 新鲜度约束自然低频；失败受 2000ms 冷却/1000ms min interval 限制；高并发请求合并到同一 flight。
- **PetLayer 续体开销**：Promise completion O(1) 置内存状态；现有 `loop()` 下一帧 O(1) 消费一次；不增加帧率/第二 rAF；pending 最多持续一个 100ms 合并 flight + 一帧。延迟影响：被接受的 stale walk 决策延后至多约 100ms 合并刷新 + 一帧；若 Observer 已拒绝/冷却则无延迟直接 floor；待实测真实帧/布局耗时与用户感知。
- **静态空闲**：无事件、无请求、快照 fresh 或冷却等待时均无新增定时器/rAF/轮询（冷却仅时间戳惰性比较）；不会在后台每秒刷新；满足“不新增持续资源”。
- **F-01 未解决**：5000ms/4000ms 仍未实测标定，本设计不改常量；新增 refresh 参数（1000/2000ms 等）同样仅为设计初值，需实施阶段/后续基准验证，不得宣称性能已达标。

### 12.2 隐私与安全（【设计建议】约束对齐）

- **快照白名单不变**：`UIWorldSnapshot` 仍精确 8 字段；不新增字段、DOM 标记、可访问性/文本/业务属性读取；不改变永久排除/taint/路由策略；不改变 `contentScrollMoved` 或 `regions` 语义。
- **数据流边界**：Observer 仍只向 Host-created Provider 的 `getSnapshot()` 提供冻结快照；Provider 不读 DOM；Consumer 只向 PetLayer 返回 suggestion/validation 与刷新状态/requestId/reason，**不返回快照/坐标/文本**；Observer completion 的 revision/pageEpoch/capturedAt 元数据仅用于内部/测试校验，Consumer 剥离后再给 PetLayer；PetLayer 不直接持有 Host/Observer/Provider。
- **禁止传播**：不写入 EventBus 几何、不写日志/console/localStorage/IndexedDB/后端/网络，不进入 AI/PetBehaviorCoordinator/Pet2D；不新增 EventBus 事件类型/载荷；无新存储/依赖。
- **开关/权限**：`uiWorldGeometry`/`uiWorldMove` 独立默认 false、v1 存储不变；Provider `isSourceEnabled` 在 `getSnapshot()` 前短路；geometry 关闭 teardown Observer；move 关闭无 World 建议且不再请求；不修改 `wb-pet-settings` 结构；不恢复 3D。
- **事件范围**：不处理 O-2（无新增 document/window scroll、无 capture、无 DOM 扫描、无嵌套容器识别）；不扩大现有事件监听范围；按需刷新只是复用已有 100ms 合并机制。

### 12.3 兼容性

- **现有契约**：`takeSuggestion`/`validateSuggestion` 签名、返回/失败原因、Consent Port、Provider 单槽注册/注销 identity+generation、Host 创建/销毁顺序、FeatureFlags v1 均保持兼容；新方法为可选/增补式，缺省时 Consumer 安全降级为 `unavailable/refresh-unsupported`，旧自定义 Provider/旧测试不立即破裂（实施时需补类型/测试确认）。
- **行为兼容性**：本地 walk 概率/动作时长/sit/groom/stretch/sleep 门卫、floor `safeTarget`/bounds/obstacles/物理、用户拖动/抛掷/菜单/关闭优先级、路由/隐藏/reducedMotion 取消语义、R1 卸载保护均不变；唯一受控时序差异为 accepted stale refresh 时该次 walk 决策等待一个刷新 flight 后再决定 world/floor（§8.4），需评审确认；rejected/fresh/cancelled 路径与现状 floor 语义一致。
- **测试兼容性**：既有 8.2/8.2-R1/9.2/9.2B-R1 回归全部保留；UI 测试当前 `Math.random=0.5` 及合成 `.main` scroll 辅助不会自动测试静态真实时间老化，实施阶段需新增可控时钟/真实浏览器专项（本设计 §11），不能以旧测试通过替代。

---

## 13. 风险、UNKNOWN 和实施准入条件

### 13.1 主要风险与缓解（【设计建议】）

| 风险 | 缓解 |
|---|---|
| 续体使用现有 `loop()` 继续已选 walk 决策，可能被架构评审认为偏离“只有 scheduleNext 安排行为”字面 | 在设计中明确它是 `scheduleNext` 同一次已选 walk 决策的同步续体（不重新随机/不新建调度器/不调用 scheduleNext），请求启动仍由 `scheduleNext`；提交架构评审批准；若否决则退回备选（completion 后 guarded one-shot `scheduleNext`），但需接受恢复延迟/重复刷新风险并重新评估 |
| accepted 刷新延迟 floor 回退（最多一个 100ms flight+帧）影响手感 | 只在 stale/missing 且请求被接受时延迟；fresh 不延迟、rejected/cooldown 不延迟、取消/交互立即丢弃；测试最坏延迟与用户优先级；必要时后续调参但不得引入轮询 |
| Promise/timer 取消路径遗漏导致 pending 永不 resolve/悬空 Promise | Observer 在 `flush` 所有出口、`cancelRefresh`、`deactivatePage`、`teardownAll`、`pause`、`dispose`、隐藏分支结算 waiter；try/catch/finally；测试每个取消路径恰好 settle 一次、无 timer/监听残留 |
| 刷新结果与页面/Provider 代际变化竞争 | Observer gateEpoch/pageEpoch/observationGeneration + Host proxy 销毁 + Consumer provider generation + PetLayer token + 续体资格/pageEpoch/validate 多重检查 |
| 高频布局变化/连续请求导致刷新风暴 | 现有 100ms 单飞 + 按需请求加入 pending flight + 单次续体不重请求 + 1000ms min interval/2000ms failure cooldown + Provider fresh 门控；测试 timer/flush 上界 |
| 刷新后仍是 stale/无内容区持续失败 | 失败进入 2000ms 冷却，不忙循环；回退 floor；后续自然 walk 冷却后重试；Provider fresh 门控避免新鲜时刷新；不改变 floor 规则 |
| 冷却/频率参数未经实测导致恢复过慢或过频 | 标注设计初值/待实测；实施前用单元假时钟 + 真实浏览器长时/高频场景测量调整并记录参数依据；不声称已验证 |
| Host 替换/旧请求唤醒新实例 | Host proxy 销毁、provider identity+generation、Consumer completion wrapper `provider-replaced`、PetLayer token；专项测试 #11 |
| 修改 Observer 超出 9.2B 原白名单/设计边界 | 本阶段只设计；后续实施需单独文件白名单与设计审批；不改 O-2/快照字段/隐私白名单；回归 R1/R2 与既有测试 |
| **pending 与 `shouldLoop()` 关系导致“有 pending 无 loop 消费”死锁或绕过安全门禁** | 明确 **P-LOOP 不变量**（§15.2）：`shouldLoop()` 保持原有安全门禁不变，不得因 pending 放宽关闭/隐藏/卸载；`pending != null ∧ shouldLoop() == true ⇒` 唯一现有 loop 必须保持运行直到 pending 消费或同步取消；创建 pending 调用现有 `syncLoop()`；任何安全门禁失效同步 invalidate pending 并 stopLoop；专项测试 S3 必过 |
| 参数/公式/常量改动影响 F-01 | 本设计**不修改** `5000/4000`；刷新参数单独命名并待实测；F-01 仍 UNKNOWN，不借本设计宣称标定完成 |

### 13.2 UNKNOWN 与待验证假设（【待实测/UNKNOWN】）

- 刷新参数 `MIN_INTERVAL=1000ms`、`FAILURE_COOLDOWN=2000ms` 的合理性与最佳值（需真实/模拟长时静态、失败注入、高频布局测量）。
- 现有 `loop()` 续体方案与 `scheduleNext` 递归/状态机语义的正式架构批准（见 §8/§13.1）。
- 真实浏览器下 deferred 100ms refresh 的端到端延迟/感知（`scheduleNext` 800-1800ms + 100ms + 下一帧；最坏网络/布局开销）；Floor 回退时序变化是否被接受。
- `UIWorldObserver.requestRefresh` 加入现有事件刷新 pending 时，flush 内部 `updateDomObservation` 重建 generation/观察器对 flight settlement 的具体实现正确性（需实施时严格测试；设计已说明不将自身重建误判取消）。
- 真实浏览器 `Promise`/微任务与 `requestAnimationFrame` 时序、后台标签页节流等对恢复时间的影响（需真实浏览器验收）。
- 现有自动测试适配（尤其 UI `Math.random=0.5`、合成 scroll、fake timers）及新增真实静态时间测试的稳定性/时长成本。
- F-01（5000/4000 参数安全/性能证据）、F-03（Host 独立替换边界—本设计提供刷新代际保护但不等同于解决 F-03 的消费/UI 迁移边界）、F-04（DEV 诊断覆盖）、F-05（人工浏览器/pinch/CSS transform/逐帧闪烁）均仍 UNKNOWN/未处理，不在本设计范围。
- 性能基准具体数值/长时稳定性/内存与清单泄漏量未在本只读阶段实测。
- 旧 Provider/Consumer 兼容性实际测试结果（本设计为可选方法降级方案，需实施验证）。

### 13.3 实施准入条件（后续阶段，必须全部满足后才可开始实施）

1. **设计批准**：人工/架构评审明确批准本 R3 设计，尤其是推荐方案 B、Host proxy/Provider optional/Consumer wrapper 契约、`loop()` 单次续体与“accepted stale refresh 延迟 floor”的语义；明确是否允许修改 `UIWorldObserver.ts`、`UIWorldMoveSuggestion.ts`、`PetRuntimeHost.ts`、`PetLayer.vue`（以及测试/文档白名单）。
2. **范围冻结**：限定仅 O-1 B-lite；明确不做 O-2（不新增 scroll 监听/不扩 `.main`/不扫嵌套）、不改字段/白名单/DOM 标记、不改 5000/4000 常量/F-01、不碰 F-03/F-04/F-05、不改 AI/Behavior/Pet2D/FeatureFlags 默认/v1/floor 物理/3D/依赖/后端/CI。
3. **契约与生命周期评审**：冻结 `requestRefresh` 返回值/异步结果/失败/拒绝枚举及各层 Deferred/settle-once 契约；确认单飞、100ms 合并复用、1000ms min interval、2000ms failure cooldown 参数初值及待实测调整机制；确认所有生命周期取消/resolve 路径、Host/Provider/Consumer generation 隔离、PetLayer token/R1 卸载保护/无 timer/无 rAF/无过期回调约束；确认 **P-LOOP 不变量**（`shouldLoop()` 安全门禁不得被 pending 绕过；有效条件下唯一 loop 必须持续运行；门禁失效同步清 pending 并停 loop）。
4. **测试方案批准**：批准 §11 测试矩阵 15 项 + 补充项及 §15.4 专项 S1–S6（尤其 `S3-loop-no-deadlock` 的 P-LOOP/安全门禁断言、`S1/S2/S5` 的 settle/旧请求隔离断言；单元假时钟、真实 PetLayer 集成、真实 Chromium 静态/生命周期/高频布局/取消/Host 替换/新测试不弱化旧断言）；明确性能/隐私/泄漏门禁与验收标准。
5. **性能与隐私评审**：确认无新增持续资源、静态空闲零新增 timer/rAF、按需时延/频率上界、无 DOM 采集/字段/文本/aria/业务数据扩大、无快照传给 AI/Behavior/日志/存储/EventBus/网络；F-01 仍按独立专项处理，不把刷新测试当性能标定。
6. **实施与验收隔离**：先完成本设计报告审核（人工签字/结论）再授权实施；实施后执行测试、构建、真实浏览器验收/审计并更新对应报告；本 R3 不进入 R4/不提交/不推送/不部署。

---

## 14. 明确列出本阶段没有实施的内容

本阶段**只新增本设计报告**，以下均**未实施**：

- 未修改任何业务源码：`UIWorldObserver.ts`、`UIWorldMoveSuggestion.ts`、`PetRuntimeHost.ts`、`PetLayer.vue`、`FeatureFlags.ts`、事件类型、Pet2D、AI/Behavior/PetLayerAdapter、后端/3D 均保持当前状态；
- 未修改任何测试代码、测试脚本、runner 或测试断言；未执行 `make test-pet`、`vue-tsc`、UI Token 门禁、`pnpm build` 或任何测试/构建/部署命令；
- 未修改配置、依赖、Makefile、package/lock、CI；
- 未修改任何既有设计文档、验收报告、审计报告、实施报告（包括 R2 报告）；未新增除本报告外的任何文件；
- 未处理 O-2（未增加 document/window scroll、未扩大 `.main` 监听、未扫描嵌套滚动容器）；
- 未处理 F-01（未调整/验证 5000/4000 参数）、F-03（Host 独立替换边界）、F-04（DEV 诊断覆盖）、F-05（真实 DOM/人工浏览器/pinch/CSS transform 等）；
- 未修改快照隐私白名单/字段/DOM 标记/路由策略/双开关默认值/v1 持久化格式/floor 回退规则；
- 未开始 9.2B-R4 或任何后续阶段；未实现本报告中的接口/状态机/测试；
- 未提交、推送或部署 Git。

### 工作区状态与文件清单确认

- 调查开始与结束后未执行任何写入业务/测试/配置的操作；`git status --short --branch` 中既有 42 项前序阶段遗留修改/未跟踪条目保持不变（工作区 `main` 分支、HEAD `43011a0`，无本阶段新增 tracked diff）；
- 本阶段唯一新增文件：`frontend/src/pet2d/docs/STAGE9_2B_R3_DESIGN_REPORT.md`（位于既有未跟踪 `frontend/src/pet2d/` 目录下）；
- 本阶段实际只读核对/引用的文件清单见 §2.1；实际源码路径差异已在 §2.1 明确（`frontend/src/living-pet/runtime/PetRuntimeHost.ts`、`docs/LIVING_PET_ARCHITECTURE_V2.md`）。

---

---

## 15. 高关注风险专项复核（Promise settle、loop 续体死锁/循环、旧请求隔离）

> 本节为针对人工复核三问对 §5.3、§7、§8 的补强与严格不变量说明；**若与上文细节存在冲突，以本节为准**。本节仍为设计，不实施代码。

### 15.1 问题 1：Promise 是否一定 settle（恰好一次、无永久 pending）

**结论（设计保证）**：按本设计，所有已接受的刷新请求从 Observer 到 Consumer 的每一层都使用**独立、带 `settled` 守卫的 Deferred/票据包装**，并强制在正常完成、失败/异常、同步拒绝（无 Promise）、生命周期取消、Host/Consumer 销毁替换时结算；**不存在只依赖最底层 Promise 永不 resolve 的裸等待**。每张已接受票据恰好结算一次，永不 reject，不产生未处理异常或永久 pending。

**关键补强（原 §5.3 的 `.then` 包装不够，必须按此实现）**：

| 层 | 待结算票据所有权 | 立即取消/兜底结算条件 | 单次结算守卫 |
|---|---|---|---|
| **UIWorldObserver refresh flight** | `activeRefreshFlight`（与现有 `refreshTimer` 一一关联；含 `requestId/requestEpoch/observationGeneration/waiters/resolve`） | `cancelRefresh()`/`deactivatePage()`/`teardownAll()`/`pause()`/`dispose()`/隐藏分支；flush 失败/所有提前 return/异常 | `flight.settled` 布尔；`settleRefreshFlight(outcome)` 只执行一次；`completion` 只 resolve 不 reject |
| **PetRuntimeHost Refresh Proxy** | `pendingProxyTickets: Set<ProxyTicket>`（Host proxy 自己创建的 Deferred，不是把 Observer Promise 直接交给 Consumer） | Host proxy `dispose()`（Host 销毁/替换/ensure 清理旧 Host）立即把全部 pending 结算 `cancelled(provider-replaced/host-disposed)`；Host cleanup 顺序在 runtime.destroy 前先 dispose proxy | 每张 ProxyTicket `settled` 守卫；Observer 原 Promise 晚到 `.then` 发现已 settled 直接 no-op |
| **UIWorldMove Consumer wrapper** | `pendingConsumerTickets: Set<ConsumerTicket>`（Consumer 自己创建的 Deferred，绑定捕获的 Provider/identity/generation） | Consumer `dispose()`（PetLayer 卸载/`disposeWorldFeatureConsent`/Consumer 释放）立即结算全部 pending `cancelled(consumer-disposed)`；Provider 完成回调到达时若 `currentMoveProvider !== capturedProvider || moveProviderGeneration !== capturedGeneration` 结算 `cancelled(provider-replaced)` | 每张 ConsumerTicket `settled` 守卫；Provider 原始 Promise 晚到发现已 settled no-op |
| **PetLayer pendingWorldRefresh** | 本地单槽 `{ token, requestId, outcome }`（不拥有外部 Promise resolver） | 所有取消/生命周期路径同步 `invalidateWorldRefreshPending()` 清空；Consumer completion 结算后下一 loop 帧单次消费清空 | 本地 `token` 单调递增；completion 回调只写入 token 匹配且仍存在的 pending；消费前先清空 |

**Observer 的 settle 覆盖证明（基于当前源码 `flush()` 所有出口）**：

当前 `UIWorldObserver.flush()` 存在多条提前 return，实施设计必须统一为 `runRefreshFlight()` + `try/catch/finally` + 显式 outcome，不能只在成功分支 resolve：

| 当前 flush 出口（源码位置） | 设计中的 flight 结算 |
|---|---|
| 入口 `disposed`（850）/ `!isRuntimeAndFeatureActive`（852） | `teardownAll()` → `cancelRefresh()` → 当前 flight `cancelled(teardown/disposed)`（若此前已 settled 则幂等 no-op） |
| `!pageActive || hidden`（855） | `cancelled(page-change/hidden)`；若同时调用 `cancelRefresh` 由 cancel 路径统一结算 |
| 无 `doc/win`（858） | `deactivatePage()` → `cancelRefresh()` → `cancelled(teardown/no-layout)`；明确 reason=`no-layout` 或 cancelled |
| route `mode==='disabled'`（866-870） | `deactivatePage()` → `cancelRefresh()` → `cancelled(page-change)` |
| `mode !== activeMode`（872-875） | 先结算旧 flight `cancelled(page-change)` 再 `activatePage()` 新 pageEpoch 刷新；禁止旧 flight 跨页面被复用 |
| 内部检测 `isDocumentHidden()`（878-883） | `cancelRefresh()` + 清快照 → `cancelled(hidden)` |
| 尾部 `disposed || !active`（944-946） | `teardownAll()` → `cancelRefresh()` → `cancelled(teardown)` |
| 正常发布快照（948-959） | `settleRefreshFlight({status:'refreshed', requestId, revision, pageEpoch, capturedAt})` |
| `flush()` 抛异常/未知错误 | 外层 `catch` → `settleRefreshFlight(failed('error'))` 并设置失败冷却；`finally` 确保 flight 不残留、timer 置空 |
| timer 回调 `disposed` 或 `generation !== observationGeneration`（现有 700 早退） | **禁止裸 return 遗留 waiter**：若该回调仍属于当前 active flight，先结算 `cancelled(teardown/generation-stale)`；若属于已被 cancel/settle 的旧 flight（flight 已 settled 或 token 不匹配）则 no-op，不触碰新 flight |
| `cancelRefresh()`（707-712） | 先标记 timer 取消，并对 `activeRefreshFlight` 调用 `settleRefreshFlight(cancelled(teardown/lifecycle))`；即使 timer handle 为空，只要 flight 存在也必须结算 |

**“恰好一次”证明要点**：

1. 每层 `settleOnce(ticket/outcome)` 用 `if (settled) return; settled = true; resolve(outcome)` 实现；Promise resolve 本身幂等但设计仍显式计数，便于测试断言回调只执行一次。
2. **不会 reject**：所有外部调用包装在 try/catch，异常转 `failed(error)`/`unavailable(provider-error)`；`completion` 永不 reject，避免未处理 rejection 挂死/污染。
3. **不等待旧底层 Promise**：Host proxy 与 Consumer 各自持有自己的 Deferred；在 Host 销毁/替换或 Consumer dispose 的同步清理中立即结算自身 pending。底层 Observer/Provider 的旧 Promise 即使由于异常/延迟很久以后才完成，其 `.then` 只能调用已 settled 的 wrapper（no-op），不会改变 PetLayer 结果或延迟清理。
4. **同步拒绝无 Promise**：`accepted:false` 直接返回 rejected reason，不创建 pending；Provider/Consumer 同步拒绝也不产生未结算 ticket。
5. **测试可判定性**：使用假时钟推进 100ms / 注入异常 / 模拟隐藏/路由/teardown/Host/Consumer 销毁，然后在若干微任务后断言：每个 accepted ticket `.then` 恰好调用 1 次；各层 `pending*Tickets.size === 0`；无活跃 timer/监听器；无永久 pending（通过显式 `flushed` 标志，而不是等待真实新 timer）。

```mermaid
flowchart TD
  O["UIWorldObserver flight<br/>settleOnce(refreshed/failed/cancelled)"]
  HP["Host Refresh Proxy Deferred<br/>settleOnce；dispose 同步取消全部 pending"]
  CW["Consumer Deferred<br/>settleOnce；dispose/生成代际不匹配取消"]
  PL["PetLayer pendingWorldRefresh<br/>token 匹配才接收，消费一次清空"]
  RAW["旧底层 Promise 延迟完成"]
  O -->|"先 settle 一次"| HP -->|"settle 一次"| CW -->|"settle 一次"| PL
  HP -->|"dispose 立即 cancelled"| CW
  CW -->|"dispose 立即 cancelled"| PL
  RAW -. "已 settled 后 .then no-op" .-> HP
  RAW -. "已 settled 后 .then no-op" .-> CW
```

### 15.2 问题 2：刷新完成后是否会形成调度死锁或循环

**结论（设计保证）**：按以下不变量，pending 期间不会停止到无法恢复；刷新完成后不会反复触发 `scheduleNext()`，也不会形成递归/忙循环。

#### 15.2.1 防死锁不变量（必须全部成立）

**关键不变量 P-LOOP（针对审核边界，必须实现并测试）**：

> 定义（保持不变，不因 pending 修改或放宽）：`shouldLoop() = petLayerMounted && !document.hidden && hostVisible.value && settings.enabled`（现有安全门禁，覆盖卸载、页面隐藏、路由/宿主不可见、桌宠关闭）。
>
> **不变量**：`pendingWorldRefresh !== null` 且 `shouldLoop() === true` ⇒ **现有唯一 `loop()` 必须保持运行（`rafId` 有效、底部持续请求下一帧 rAF）**，直到 `pendingWorldRefresh` 被消费或同步取消。
>
> **安全门禁边界**：`pendingWorldRefresh !== null` 且 `shouldLoop()` 任一条件为 false **不得持续存在**——安全门禁变化必须在同一同步路径 `invalidateWorldRefreshPending()` 并 `stopLoop()`；不得为了让 pending 完成而修改/绕过 `shouldLoop()` 的关闭、隐藏、卸载等门禁。若门禁失效后旧 Promise 才完成，因 pending 已同步清空，结果直接 no-op。

| 编号 | 不变量（设计） | 对应源码依据/补强 |
|---|---|---|
| **L1** | pending **仅**在 `scheduleNext()` timer 回调进入本地 walk 分支、且 `isWorldMoveEligible()` 为真（petLayerMounted、settings.enabled、hostVisible、!document.hidden、!pos.dragging、!menuOpen、!busy、state==='idle'、!pos.target、targetOwner==='none'、双 flags 开启、!reduceMotion）且刷新被接受时创建。此时 `shouldLoop()` 的四个条件（`petLayerMounted && !document.hidden && hostVisible && settings.enabled`，当前 1362-1364）均为真 | 创建 pending 后**必须调用现有 `syncLoop()`**（1366-1383）：shouldLoop 为真时仅当 `rafId` 为空才 `requestAnimationFrame(loop)`，已有 rAF 则 no-op；不创建第二个 rAF，只确保唯一现有 loop 处于活动状态；若此时不满足 shouldLoop（正常门卫不应发生）不得接受 pending，或同步取消并走原 floor 回退 |
| **L2** | 现有唯一 `loop()` 在 pending 等待/消费期间**不得任何提前 `return`**；必须始终执行到函数尾部现有 `if (shouldLoop()) rafId = requestAnimationFrame(loop)`（当前 1512） | 这是防死锁最关键约束：新增 pending 分支只能跳过 idle 自动 `scheduleNext()` 或处理 outcome，不能因 `return` 跳过底部 rAF 续帧；`applyTransform`/look/mouse 等原有逻辑保持；`rafId` 始终只存在一个 |
| **L3** | pending 期间阻止并发调度：`scheduleNext()` 入口增加 `if (!petLayerMounted || pendingWorldRefresh) return`；`loop()` 的 `state idle && !nextTimer && !pos.target` 分支增加 `&& !pendingWorldRefresh` 条件 | 防止 look 退出/其他现有调用点（当前 1495/1504/1549/1701 等）在 pending 期间再创建 `nextTimer`；也防止 loop 每帧在等待 outcome 时重复创建 timer；pending 清零后恢复原规则 |
| **L4** | 所有使 `shouldLoop()` 为假、状态离开 idle、或用户交互抢占的路径都必须**同步调用 `invalidateWorldRefreshPending()`**；且该 helper 必须在 `cancelWorldMove()` 的 `if (!hadWorld) return` **之前无条件执行**（现有 594-596 存在早退，pending 场景可能没有 activeWorldMove/owner，不能放在早退之后）；安全门禁失效时 clear pending 与 stopLoop 位于同一同步生命周期处理路径，不得保留“pending 在而无 loop”状态 | 覆盖：`onUnmounted` 首行、settings.enabled=false 同步 watcher、hostVisible=false watcher/suspend、visibility hidden/onPageHide、route watcher、reducedMotion 开启、pointerdown/drag/menu/关闭宠物、geometry/move flags 关闭、hover 进入 look（loop 1488-1491 的 idle→look 转移时）以及任何 `cancelWorldMove` 调用；即使 rAF 被 stopLoop（隐藏/关闭等），旧 pending 也已同步清空，不存在“loop 已停但 pending 仍在等待”的悬挂；`shouldLoop()` 本身不加入 pending 条件，不绕过安全门禁 |
| **L5** | completion Promise 回调**只允许写 pending.outcome**，禁止在其中调用 `scheduleNext/startWalk/setState/takeSuggestion/validateSuggestion/requestRefreshIfStale`；消费只在现有 `loop()` 下一帧发生，且消费前先取走并清空 pending（一次性，消费即失效） | 回调不产生任何调度副作用；即使 Promise 到达时 loop 已因生命周期停止，回调也因 token/pending 已被 L4 清空而直接 no-op |
| **L6** | 续体消费结果的动作严格受限：`refreshed` → 仅当 `isWorldMoveEligible()` 仍为真时尝试一次 `tryStartWorldMoveSuggestion()`（内部不请求刷新），成功则 world `startWalk`（state 变 walk/run，循环目标分支接管），失败则 floor `startWalk`；`failed` → 若仍 eligible，仅回退 floor 一次；`cancelled/superseded` → **只清 pending，不调用任何 Provider 方法、不 startWalk、不调用 scheduleNext，并跳过本帧 idle 自动 `scheduleNext()`**（防止旧结果在同一帧唤醒新调度）；消费后不重新请求刷新 | 保证“刷新成功后只恢复一次调度”；`refreshed`/`failed` 只要产生动作就离开 idle，不会进入 idle 的 scheduleNext 分支；`cancelled/superseded` 不在本帧产生任何动作/调度，下一帧若仍处于正常 idle/eligible，现有 loop idle 不变量可恢复一次常规 800-1800ms `scheduleNext`（这是 PetLayer 既有空闲保活行为，不是旧请求唤醒，也不调用旧 Provider，且无刷新循环） |
| **L7** | 无 `scheduleNext` 递归/循环：新代码任何路径（`requestRefreshIfStale` 调用、completion 回调、pending 消费续体）都不调用 `scheduleNext()`；`scheduleNext()` 本地 walk 分支获得 accepted refresh 后设置 pending 并**直接 return**，不再调用 `scheduleNext/startWalk`；`nextTimer` 在回调进入时已为 null；pending 期间 L3 禁止新 timer；成功后下一次 `scheduleNext` 只来自既有 `arrived()`/动作结束/正常 idle 保活 | `scheduleNext` 的 timer 回调（现有 873-936）→ 设置 pending 后返回，无自调用；续体不使用 `scheduleNext`；即使 `requestRefreshIfStale` 下次自然 walk 再被调用，`refreshed` 后快照 fresh 使其返回 `fresh`，不会重复刷新；失败受 2000ms cooldown/1000ms min interval 约束；不存在“刷新成功→scheduleNext→立即刷新”的边 |
| **L8** | 防死锁最终依赖 15.1 的 settle 保证：每个已接受请求必在成功 flush/失败/异常/teardown/隐藏/路由/Host/Consumer dispose 等路径恰好 settle 一次；同时 L4 在生命周期变化时同步清除 pending（不等待 Promise）；Host proxy 与 Consumer wrapper 各自 Deferred 在 dispose 时同步结算 | 归纳：pending 存在且有效门禁成立 ⇒ ① 唯一 loop 由 P-LOOP/L1 保证在运行且 L2 保证持续续帧；② 即使 outcome 暂未到，loop 仍每帧运行（不阻塞渲染/输入），仅等待单次 100ms flight；③ outcome 必由 15.1 在有限时间/生命周期内到达或 pending 被 L4 同步清空；④ 到达后由下一帧单次消费（L5/L6）；⑤ 无论走 world/floor/取消，状态与后续既有调度链均可继续，无永久空闲死锁 |


**审核场景逐步证明（pending → syncLoop → Observer 完成 → loop 消费闭环）**：

1. **pending 创建**：仅当 `isWorldMoveEligible()` 为真（隐含 `shouldLoop()` 四个安全门禁均为真）且刷新请求被接受时创建 pending；创建后同步调用现有 `syncLoop()`。`syncLoop()` 保持现有定义：`shouldLoop()` 真则 `startLoop()`（仅在 `rafId` 为空时创建同一 rAF；已有则 no-op），`shouldLoop()` 假则 `stopLoop()`。若极端竞态下 `shouldLoop()` 已为假，则**不得保留 pending**：同步 invalidate 并走原 floor 回退/停止；因此不存在“pending 已创建但 syncLoop() 检查不启动 rAF”的合法状态。
2. **等待期间**：P-LOOP + L2 要求唯一现有 loop 保持运行且不提前 return；每帧继续请求下一帧 rAF。若安全门禁保持为真，loop 持续存在；若任一安全门禁变 false（关闭/隐藏/卸载等），其同步处理器按 L4 **先/同时 invalidate pending 并 stopLoop**，不会保留 pending 等待一个已停止的 loop（不得用 pending 绕过门禁）。
3. **Observer 完成**：按 15.1，Observer 在成功 flush/失败/异常/取消/teardown 时必 settle；Host proxy/Consumer wrapper 各自 settle-once Deferred 将最小结果交给 PetLayer。completion 回调按 L5 只写 pending.outcome（token 匹配且 pending 仍在时），不调用任何调度/移动；因此 Observer 完成本身不要求 loop 重启。
4. **loop 消费**：因步骤1/2，若 pending 仍存在且安全门禁仍为真，唯一 loop 必已运行并在下一帧按 L5/L6 消费并清空 pending；
   - 若期间安全门禁失效/pending 已被 L4 同步清除，旧 completion 写不进去且不会有任何动作；
   - 若消费时 `cancelled/superseded`，按 L6 只清 pending、同帧不调度，下一帧由现有 idle 规则决定（不是旧请求唤醒）。
5. **无永久 pending/loop**：outcome 必达由 15.1 保证；pending 存在时 loop 在跑由 P-LOOP/L1/L2 保证；消费唯一由 L5 保证；不会出现“pending 创建→syncLoop 不启动→Observer 写 outcome→无 loop 消费→永久 pending”的链条。**该场景正是 P-LOOP 的直接反例，因此 P-LOOP 为强制不变量，`S3-loop-no-deadlock` 必测。**

**反证（不存在永久死锁）**：假设进入 pending 后永久无法恢复：
1. 若现有 loop 停止运行：P-LOOP/L1 保证 pending 创建时 `shouldLoop()` 为真且 `syncLoop()` 确保 rAF 存在；loop 停止只能因 `shouldLoop()` 变假/卸载/隐藏/关闭等，而这些路径按 L4 同步清除 pending；且 L2 禁止代码提前 return 导致底部 rAF 不续约。矛盾。
2. 若 loop 在跑但永远等不到 outcome：15.1 保证已接受请求在各结算路径（成功 100ms flush、失败/异常、所有取消/销毁）恰好 settle 一次；生命周期取消还会由 L4 同步清 pending；不存在永久 pending Promise。矛盾。
3. 若 outcome 到达但永远不被消费：现有 loop 每帧运行，L5 在下一帧消费；若期间 lifecycle 变化，L4 已清 pending，无需消费。矛盾。
4. 若消费后仍无法调度：eligible 时 `refreshed/failed` 会一次性 start world 或 floor，状态离开 idle；`cancelled/superseded` 只丢弃且下一帧正常 idle 保活调用既有 `scheduleNext`；不会无动作永久停在 idle 且无 timer。矛盾。
5. 若形成循环：L7 禁止 completion/续体调用 `scheduleNext` 或再次刷新；成功刷新后快照 fresh 阻止下一次按需刷新；pending token 消费即清；参数 cooldown/min interval 限制失败重试；不存在刷新完成→scheduleNext→刷新→…的闭环。矛盾。

**明确回答“刷新完成后是否反复触发 scheduleNext”**：**不会**。刷新完成回调不调用 `scheduleNext`；续体不调用 `scheduleNext`；成功/失败续体若启动动作，仅由既有 `arrived()`/动作结束/正常空闲保活在后续调用一次既有 `scheduleNext`；`cancelled/superseded` 在同帧被禁止 idle 自动调度，下一帧仅按现有空闲规则恢复一次常规 timer（不是刷新回调触发，也不是循环；测试用调用计数/调用栈断言）。

### 15.3 问题 3：旧请求能否唤醒新实例（Host 替换、页面切换、桌宠关闭、延迟 Promise）

**结论（设计保证）**：**不能**。旧请求结果被五层隔离，且新实例的唤醒动作被 outcome 白名单禁止；即使旧 Promise 在新 Host/新页面/重新开启桌宠之后很久才完成，也只能命中已 settled 的 wrapper/旧 token 而 no-op，不能调用新 Provider、启动新目标或复活旧目标。

**五层隔离矩阵**：

| 隔离层 | 绑定的身份/代际 | 变化或失效时行为 |
|---|---|---|
| Observer flight | `requestId` + `gateEpoch` + `pageEpoch` + `observationGeneration` + flight 引用 | teardown/pause/dispose/hide/deactivate/route 切换：取消 timer、settle cancelled、清 flight；旧 timer 回调按 flight 身份不匹配 no-op；新页面 `pageEpoch++`、新 flight 新 requestId |
| Host Refresh Proxy | `host` 实例身份、`hostGeneration`、`destroyed`、`pendingProxyTickets` | Host 清理/替换：dispose proxy **同步**将所有旧 pending 结算 `cancelled(provider-replaced/host-disposed)`；旧 Host `.then` 后续完成仅命中 settled no-op；Host B 创建新 proxy/pending 集，互不共享 resolver |
| Consumer wrapper | 捕获的 `provider` 对象引用、`moveProviderGeneration`、`pendingConsumerTickets`、`disposed` | consumer dispose 立即结算全部 pending `cancelled(consumer-disposed)`；完成时 provider 不同/generation 变化 → `cancelled(provider-replaced)`；不再把旧 Provider 结果映射为 refreshed |
| PetLayer pending token | 单调递增本地 `token` + `requestId` + `petLayerMounted` | 所有生命周期/交互取消和 Host 替换导致的旧 ticket 结算都会清 pending/递增 token；旧 completion 回调仅当 `petLayerMounted && pending && pending.token===token && pending.requestId===requestId` 才可写入 outcome；消费前先清 pending |
| 业务校验（既有 + 续体） | 当前 `pageEpoch`、`capturedAt`、schema、contentArea、suggestion TTL | 即便任何旧结果漏网，续体仍只能通过当前 `takeSuggestion/validateSuggestion` 校验；旧 pageEpoch 返回 `page-epoch-changed`，过期返回 stale/expired；但本设计在 `cancelled/superseded` 时根本不调用这些方法（见下表），双重保险 |

**按 outcome 限制动作（防旧请求唤醒的关键）**：

| outcome | 允许的动作（仅在 token 当前 + 续体 eligible 时） | 明确禁止 |
|---|---|---|
| `refreshed` | 一次 `tryStartWorldMoveSuggestion()`（不刷新），通过则 world walk；失败回退 floor 一次 | 不请求第二次刷新；不重复调度；不绕过 bounds/obstacles/到达预算 |
| `failed` | 若仍 eligible，回退 floor 一次（与原不稳定建议回退语义一致） | 不请求立即重试（走冷却）；不调用旧 suggestion |
| `cancelled`（含 `host-disposed`/`provider-replaced`/`consumer-disposed`/`teardown`/`page-change`/`hidden`/`disposed`） | **仅清除 pending/token**；同帧跳过 idle 自动 `scheduleNext()` | **禁止** `takeSuggestion`、`validateSuggestion`、`requestRefreshIfStale`、`startWalk`、`scheduleNext`、任何移动/目标修改；不调用新 Provider，不唤醒新实例 |
| 过期/无 token/非当前 pending | 无（直接 no-op） | 同上 |

**三类场景的时序论证**：

1. **Host 替换（A→B，PetLayer 保持挂载）**：Host A 清理（现有 `ensurePetRuntimeHost`/`destroyPetRuntimeHost` 先走 `disposeHostWorldMoveResources` 注销 Provider/Consent，再清理其它订阅，再 `runtime.destroy()`）时，A proxy dispose 同步把 A 的所有 pending ProxyTicket 结算 `cancelled(provider-replaced/host-disposed)`，A world.dispose 取消 timer/结算 Observer waiters。PetLayer 收到旧 ticket 的 cancelled：清 pending，按上表**不调用任何 Provider 方法、不 startWalk、不同帧 scheduleNext**。随后即使 A 的最底层 Promise 在更晚时刻 resolve，命中已 settled wrapper 无操作；Provider 注册已切换到 B（identity/generation 不同），Consumer wrapper 也不会让 A 结果触及 B。B 实例只有在 PetLayer 后续**独立**正常 idle 调度并进入 B 的新 walk 决策时才可能被调用，且该调度不是 A 旧结果直接触发（A 结果只清理 pending、无调度动作）；测试可断言 A 延迟完成时 B 的 `requestRefreshIfStale/takeSuggestion/validateSuggestion` 调用数不增加、无目标启动。
2. **页面切换**：route watcher 调用 `cancelWorldMove('route-change')`（其开头 L4 无条件 invalidate pending）+ Observer `handleRouteChanged → deactivatePage()` 取消 timer/settle cancelled、清旧快照；新页 `page:activated` → `activatePage()` 使 `pageEpoch++` 并建立新快照/新 flight。旧 Promise 晚到：旧 token 已清/不匹配，旧 Observer flight 已 settled，Consumer 映射 cancelled；即使偶然到达续体也先 token/eligible 拒绝，且 `cancelled` 禁调 Provider/startWalk；旧 pageEpoch 在 validate 中也会被拒绝；旧目标已被 route watcher 取消，无法复活。
3. **桌宠关闭（含关闭后重新开启）**：`watch(settings.enabled)` 同步先 `cancelWorldMove('pet-disabled')`（开头无条件 invalidate pending）→ Adapter enabled false → Host `syncWorldForPetState → world.sync → teardownAll` 取消 timer/settle cancelled/清快照；PetLayer 异步关闭分支 `stopLoop`、清 timer、`suspendPetState`。旧 Promise 若在关闭后完成：pending 已清/token 不匹配，loop 已停止（`shouldLoop` 中 `settings.enabled=false`），无任何路径执行续体；重新开启生成新状态/新 token/新快照，旧 token 不匹配，旧结果 no-op，不能恢复旧目标或触发新实例移动。

### 15.4 针对三问的补充验收测试（加入 §11，实施阶段执行）

| 用例 | 层级 | 场景/操作 | 必须断言 |
|---|---|---|---|
| **S1-settle-matrix** | Unit（Observer/Host/Consumer/Provider + fake clock） | 对每个出口分别构造 accepted request：flush 成功、flush 返回各提前分支（disposed/inactive/hidden/route-disabled/mode-change/no-doc）、flush 抛异常、cancelRefresh、teardown、pause、dispose、Host dispose、Consumer dispose；统计每张 ticket `.then` 次数与各层 pending 集合 | 所有 accepted ticket 恰好 settle 1 次（永不为永久 pending）；`pending*Tickets.size===0`；Promise 无 reject/无 unhandled；旧底层 Promise 在 wrapper 已 settled 后迟到仍不再触发回调/不重复 resolve；对应标签为 refreshed/failed/cancelled 正确；无残留 timer/ro/io/listener |
| **S2-host-immediate-dispose** | Unit（Host/Provider/Consumer） | Host A 请求 accepted pending，使 Observer flush 人为延迟/不主动 resolve；执行 Host cleanup/替换并立即 inspect | Host proxy dispose 在**不等待** Observer 原始 Promise 的情况下立即把 A ticket 结算 cancelled；Consumer/ PetLayer 的 pending 对应同步失效；随后再 resolve Observer 原始 Promise 无任何新回调/状态变化；B 新 Provider 的方法调用数保持 0 直到 B 自身正常调度 |
| **S3-loop-no-deadlock** | Unit/PetLayer 集成 | **P-LOOP 主场景**：stale walk → accepted pending（outcome 暂不 resolve，用可控 Promise）；全部门禁为真，观察现有 `loop` 多帧；再让 outcome resolve/cancel；另在各安全门禁失效条件下分别测试：`settings.enabled=false`、`hostVisible=false`、`document.hidden=true`、onUnmounted；再测 hover 进入 look/reducedMotion/route | pending 创建后既有 `syncLoop()` 确保 `rafId` 存在且仅一个 rAF；outcome 未 resolve 的多帧中 loop 持续执行（底部 rAF 持续续约、无提前 return）、无 `nextTimer`/额外 timer、无 `scheduleNext` 调用；outcome 到达后单次消费；cancelled/refreshed/failed 各路径无死锁，无连续重复 scheduleNext；**安全门禁失效四场景均断言同步清 pending + stopLoop、不会为了让 pending 完成而继续/重启 loop、不绕过关闭/隐藏/卸载门禁，旧 completion 晚到 no-op**；`cancelWorldMove` 在 `hadWorld=false` 时也清 pending |
| **S4-no-recursive-schedule** | PetLayer 集成 | stale walk 期间 hook/计数 `scheduleNext/startWalk/takeSuggestion/validateSuggestion/requestRefreshIfStale` 调用次数与调用栈 | `scheduleNext` 内获取 accepted refresh 后立即 return；completion 回调调用上述方法次数均 0；续体至多一次 take/validate 或 floor fallback；同一决策只启动一次 world/floor；`cancelled/superseded` 续体对 Provider 调用次数为 0、不 startWalk、同帧不调用 scheduleNext |
| **S5-old-request-late-arrival** | PetLayer + Host 集成/模拟延迟 Promise | 场景 A：Host A pending → Host B 替换后旧 A 原始 Promise 晚到；场景 B：路由切换后旧 Promise 晚到；场景 C：关闭桌宠/重新开启后旧 Promise 晚到；场景 D：页面隐藏/恢复后旧 Promise 晚到 | 旧 Promise 完成不改变新 Host/新页面/新开启实例的任何状态：新 Provider 的 `requestRefreshIfStale/takeSuggestion/validateSuggestion` 调用计数不因旧 Promise 增加；无旧目标复活/新 world 目标启动；token/pending 无错配；pageEpoch 变化时 validate 若被调用必须返回 `page-epoch-changed`（但 cancelled/superseded 路径应完全不调用）；重新开启后新 token 不被旧完成污染 |
| **S6-invalidations-before-return** | Unit/PetLayer | 在无 activeWorldMove/owner（`hadWorld=false`）时创建 pending，分别触发 `cancelWorldMove('route-change'/'document-hidden'/'menu-open'/'user-drag'/'pet-disabled')`、hover look、reducedMotion、watch hostVisible/settings、onUnmounted | 所有路径均在 `cancelWorldMove` 早退判断前清 pending/token（不依赖 activeWorldMove）；loop 停止或状态变化后不存在残留 pending，也不存在“loop 停止但 pending 等待”死锁；恢复正常后可按现有规则调度 |

**本节核对状态**：以上为设计契约与测试方案，未实施、未运行测试；本轮仅编辑本设计报告，其他源码/测试/配置/文档不变。

---

**设计阶段结束：仅提交本设计报告与结论摘要，停止执行，等待人工审核与下一步授权（本阶段不包含任何代码实施授权）。**
