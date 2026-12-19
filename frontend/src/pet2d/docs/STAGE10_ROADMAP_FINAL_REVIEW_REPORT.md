# 阶段 10 路线图最终一致性审查报告

> 文档类型：只读审查报告（仅新增本文件；未修改目标报告、其他文档、源码、测试、配置或依赖）。
> 审查日期：2026-12-17。
> 目标文件：`frontend/src/pet2d/docs/STAGE10_PRODUCT_AND_ARCHITECTURE_ROADMAP.md`（修订版，630 行）。
> 审查性质：只读、静态审查；不执行 Git add/commit/push，不部署，不开始任何后续阶段实施。

---

## 1. 审查范围与实际检查方法

### 1.1 审查范围

- 目标报告全文：`STAGE10_PRODUCT_AND_ARCHITECTURE_ROADMAP.md` 第 0–11 章全部内容。
- 重点审查用户指定的 8 项：sleep 权限分层、10.5 AI 建议治理、10.1A/B/C 边界、三类门禁、调度器与 rAF、FeatureFlags 与 AI 设置、其他架构红线、Mermaid 与文档一致性。
- 交叉核对以下现有源码/文档（只读）：
  - `frontend/src/components/pet/PetLayer.vue`
  - `frontend/src/pet2d/ai/PetIntent.ts`
  - `frontend/src/living-pet/behavior/PetBehaviorProposal.ts`
  - `frontend/src/living-pet/runtime/PetRuntime.ts`
  - `frontend/src/living-pet/runtime/PetRuntimeHost.ts`
  - `frontend/src/App.vue`
  - `frontend/src/platform/events/bus.ts`
  - `frontend/src/pet2d/assets/calico-cat/manifest.json`
  - `frontend/src/pet2d/docs/STAGE9_2B_FINAL_ACCEPTANCE_REPORT.md`（既有验收结论）
  - `frontend/src/living-pet/runtime/FeatureFlags.ts`（既有开关定义）

### 1.2 实际检查方法

1. **全文阅读**：分段通读目标报告 630 行，记录章节、图示、表格与口号表述。
2. **关键词检索**：检索 `sleep`、`Action Gateway`、`确认`、`10.1A/B/C`、`必须解决`、`阻塞`、`rAF`、`调度器`、`FeatureFlags`、`aiEnabled`、`白名单`、`隐私` 等关键词，核对跨章节一致性。
3. **源码证据比对**：针对关键断言对照当前源码（`scheduleNext()`/`goSleep()`、`PET_AI_FORBIDDEN_ACTIONS`、`PET_BEHAVIOR_ACTIONS`、`PetRuntime.pause/resume` 调用点、`FeatureFlags` 默认值、`settings.aiEnabled` 默认值、`PetEventBus` 白名单等）。
4. **Mermaid 静态检查**：检查全部 ```mermaid 围栏起止、数量与块内结构；本机未安装 `mmdc`/`mermaid`（`node_modules` 无 mermaid 可解析），故未进行渲染器级语法验证，语法结论为**静态/人工核对**。
5. **Git 状态检查**：运行 `git log -1` 与 `git status --porcelain=v1`；未执行任何写 Git 操作。

---

## 2. 八项逐项审查结论

| # | 审查项 | 结论 | 简要依据 |
|---|---|---|---|
| 1 | sleep 权限分层 | **PASS** | 1.12 明确区分动画素材（`sleep` clip 存在）、本地行为（`PetLayer.scheduleNext()` `idleFor > 28000ms` → `goSleep()`；右键菜单"让它休息"→ `goSleep()`；`PetBehaviorPolicy` 只产 `look`）、AI 意图（`PET_AI_FORBIDDEN_ACTIONS` 含 `sleep`）。未将本地能力写成 AI 能力，AI 白名单明确禁止 `sleep`。存在 1 处常量名引用错误（见 §3 问题 1）。 |
| 2 | 10.5 AI 建议治理 | **PASS** | 10.5 仅规划白名单治理、重复抑制、拒绝冷却、动作意图校验；明确不新增 Action Gateway、命令总线、执行框架或确认 UI；能力矩阵与 3.4 现状均把建议治理/拒绝冷却标为未实现；未暗示 AI 能执行 Workbench 业务操作。附 1 处措辞精确化建议（见 §3 问题 6）。 |
| 3 | 10.1A/B/C 阶段边界 | **PASS** | A=测试环境/CI/真实后端 E2E，B=真实浏览器/DOM transform/pinch zoom/人工验收，C=UIWorld 参数标定/长跑；三者均有独立目标、范围、证据、验收条件，且与第 7、9 节映射一致。存在 1 处依赖措辞风险与 2 处可选附带项跨界备注（见 §3 问题 4、7）。 |
| 4 | 三类门禁 | **FAIL** | 7.1 的门禁口径（技术归档已有条件归档；新功能开发按功能风险判断；生产发布未满足）本身正确，且 10、11 节基本一致；但第 9 节表头"必须通过才可进入下一阶段"与 7.1「新功能开发不要求关闭全部 UNKNOWN」、8.1「不作为所有新功能开发的统一前置」、11 节「10.3/10.5 可按 7.1 风险口径单独排期」存在口径冲突（见 §3 问题 2）。 |
| 5 | 调度器与 rAF 表述 | **PASS** | 1.2/1.3 分别说明 PetLayer 位置/物理循环与 Pet2D 动画渲染循环；5.3 明确不新增第三个循环；未笼统声称整个系统只有一个 rAF；红线禁止新增行为循环/额外调度器。附 2 处"第二 rAF"简称的清晰度建议（见 §3 问题 5）。 |
| 6 | FeatureFlags 与 AI 设置 | **PASS** | 1.4 单列五个 FeatureFlags（`activity`、`businessEvents`、`behaviorPolicy`、`uiWorldGeometry`、`uiWorldMove`）默认 false；1.9 单列设置面板（含 `启用桌面宠物`、`AI 自主思考`），未把 AI 设置混入 FeatureFlags；10.2 验收明确指"五个开关"即 FeatureFlags。源码核对：`settings.enabled`/`settings.aiEnabled` 默认 false，`roam` 默认 true；报告未对设置默认值作错误陈述（仅未显式写明，见 §3 问题 8）。 |
| 7 | 其他架构红线 | **PASS** | 2D calico-cat/无 3D（1.10、2、3.5、6、7.2、10.3）；PetLayer 位置/物理/边界/交互唯一权威（1.2、4.1、5.1）；Pet2D 仅受控渲染（1.3、5.1）；Overlay 仅视觉模拟且不改真实 DOM（3.5、4.4、6、8.6）；AI 不读 `UIWorldSnapshot`、不控坐标（3.4、4.1、4.2、6、10.3）；未引入全局 MutationObserver/轮询/第二调度器（1.5、1.7、3.2、5.3、6、7.2）。10.4 对业务白名单仅作未来规划且要求逐项隐私评审，未声称已扩大。 |
| 8 | Mermaid 与文档一致性 | **FAIL** | 4 个 Mermaid 围栏全部闭合（8 条围栏线，4 开 4 闭），块类型与结构静态检查未见语法阻断；但 4.3 生命周期图将「页面隐藏」和「flag off」标为强运行时状态迁移 `Running --> Paused`、`Paused --> Running`，当前源码并无该迁移（页面隐藏只挂起 AI/停止循环，flag 变化只调用 `syncCapabilities()`；`runtime.pause()` 仅 DEV hook 等显式调用）；4.1 感知源子图标签"默认关闭"对非 FeatureFlag 的 `RouteObserver` 也偏宽松。另有若干残留旧表述/引用问题（见 §3）。 |

---

## 3. 发现的问题及准确章节位置

> 仅记录问题与建议，不在本任务中修复。按严重度排列。

### 问题 1（轻微，事实引用）：常量名引用不准确

- **位置**：§1.12 动作权限分层表，第 132 行。
- **现状**：报告写作 `PetBehaviorProposal.ts` `PET_BEHAVIORS_ACTIONS=['look']`。
- **源码证据**：`frontend/src/living-pet/behavior/PetBehaviorProposal.ts:4` 实际为 `export const PET_BEHAVIOR_ACTIONS = ['look'] as const`（单数 BEHAVIOR）。
- **建议**：改为 `PET_BEHAVIOR_ACTIONS=['look']`。不影响 sleep 分层结论。

### 问题 2（中等，门禁口径冲突）：第 9 节验收表头与 7.1/8.1/11 节风险口径不一致

- **位置**：§9 表头，第 575 行；对照 §7.1 第 443、449 行，§8.1 第 488 行，§11 第 625、628 行。
- **现状**：第 9 节表头写"核心验收标准（**必须通过才可进入下一阶段**）"，且表格列出 10.1A/10.1B/10.1C 全部标准；而 §7.1 明确"新功能开发不要求关闭全部 UNKNOWN；按功能风险判断"，§8.1 明确 10.1 工作包"不作为所有新功能开发的统一前置"，§11 说 10.3/10.5 可按 7.1 风险口径单独排期。§8.0 Mermaid 又是 10.1→10.2→…→10.6 的线性链。组合阅读会把 10.1A/B/C（含 F-01/F-05 UNKNOWN）误读为所有后续新功能的硬阻塞，与 7.1 风险口径冲突。
- **建议**：在第 9 节表头或表下加注：阶段/工作包验收标准用于各自发布/阶段验收；新功能开发前置条件以 7.1 风险口径为准，10.1A/B/C 不全量阻塞与 UIWorld/视觉无关的新功能开发；§8.0 线性图可注明为推荐排序而非硬门禁。

### 问题 3（中等，图示与源码不一致）：4.3 生命周期图的暂停/恢复触发条件

- **位置**：§4.3 Mermaid stateDiagram，第 363–364 行（`Running --> Paused: pause / 页面隐藏 / flag off`、`Paused --> Running: resume / 页面可见 / flag on`）。
- **源码证据**：
  - `frontend/src/living-pet/runtime/PetRuntime.ts:79-95` 的 `pause()`/`resume()` 只由显式调用触发；`App.vue:50-51` 中仅 DEV hook 暴露 pause/resume。
  - 页面隐藏由 `PetLayer.vue:1623` `onVisibilityChange()` 处理（取消世界移动、`aiController.suspend()`、停循环），不调用 `runtime.pause()`；FeatureFlags 变化在 `PetRuntimeHost.ts:312-320` 仅发 `runtime:feature-changed` 并 `runtime.syncCapabilities()`，不改 Runtime 状态。
- **建议**：将图中触发条件改为 `pause()` / `resume()`（显式生命周期调用）；页面隐藏/flag 变化另行标注为"能力/观察器门控（非 Runtime 状态迁移）"，或移除 `页面隐藏 / flag off`、`页面可见 / flag on` 两个标签。

### 问题 4（轻微，措辞歧义）：10.1 共同依赖中的"现有 CI 与测试基础设施"

- **位置**：§8.1 阶段共同依赖，第 492 行。
- **现状**：原文为"**共同依赖**：现有 `UIWorldObserver`/`MoveSuggestionProvider`/`PetLayer`、CI 与测试基础设施。"其中"现有"可能被读作同时修饰"CI 与测试基础设施"；而 9.2B 验收报告明确"无 CI workflow 接入"，10.1A 自身也把 CI workflow 列为待建范围。
- **建议**：拆分为"现有 A/B/C；另需接入/建设 CI 与测试基础设施（10.1A 范围内）"，避免被理解为 CI 已现成可用。

### 问题 5（轻微，措辞清晰度）：行为层"第二 rAF"简称

- **位置**：§3.1 红线第 198 行；§8.3 验收标准第 535 行（"不引入第二 rAF"）。
- **现状**：§1.3 已准确说明系统存在 PetLayer 位置 rAF 与 Pet2D 渲染 rAF 两个既有循环；§5.3 用"不新增第三个循环"。但 3.1/8.3 使用"第二 rAF"简称，单独阅读时可能与既有两个 rAF 的事实产生字面冲突。
- **建议**：统一改为"不新增行为层 rAF / 不新增第三个循环（不新增行为调度器）"。

### 问题 6（轻微，措辞精确化）：3.4 现状"缺重复抑制"与 1.8 现有缓存/冷却的边界

- **位置**：§3.4 现状第 242 行；对照 §1.8 第 106–107 行、§2 第 150 行。
- **现状**：1.8 描述 `PetAIController` 已有单飞行锁、2 分钟缓存、5 分钟显眼动作冷却、退避；3.4 概括"缺的是建议治理、重复抑制、拒绝冷却与动作意图校验"；2 矩阵写"缺建议治理与拒绝冷却"。三处并不矛盾，但"重复抑制"未限定层级，可能被读成现有缓存/冷却全部不存在。
- **建议**：3.4 改为"缺建议级治理（建议去重/重复抑制、用户拒绝后的动作冷却）与动作意图校验"，与 1.8 的请求级缓存/退避区分。

### 问题 7（轻微，范围边界备注）：10.1A 附带 F-04、10.1B 附带 F-03

- **位置**：§8.1A 范围第 498 行（F-04 DEV 诊断事件可顺带低优先级修复）；§8.1B 范围第 505 行（F-03 约束确认）。
- **现状**：10.1A 定义域为测试环境/CI/真实后端 E2E，F-04 是开发诊断字段修复；10.1B 定义域为真实浏览器/transform/pinch/人工验收，F-03 是 Host 独立替换生命周期约束。两项分别以"可顺带""约束确认"出现，验收条件未将其列为硬性项，属可选附带，但严格看略超出子阶段定义域。
- **建议**：明确标注为"可选项，不计入 A/B 硬性验收"，或把 F-04 归到 10.1C/延期项、F-03 单独列为文档决策项。

### 问题 8（轻微，建议补充）：1.9 未写明设置面板默认值

- **位置**：§1.9 设置面板，第 113–115 行。
- **现状**：报告准确区分了五个 FeatureFlags（默认 false）与设置面板，但未写 `启用桌面宠物` 默认 false、`AI 自主思考` 默认 false、`允许自由漫游` 默认 true。未造成错误陈述，但补充后可进一步防止把"默认关闭"误解到设置面板或反向误解。
- **建议**：补充设置默认值说明，与 FeatureFlags 默认值并列展示。

### 问题 9（轻微，图示/现状精度）：4.1 "感知源（事件驱动，默认关闭）"标签

- **位置**：§4.1 Mermaid 子图 S 标签，第 296 行；对照 §1.4/§1.5。
- **现状**：`RouteObserver` 由 `PetRuntime.start()` 无条件启动（`PetRuntime.ts:58-62`），不受五个 FeatureFlags 门控；只有 `ActivityObserver`/`BusinessBridge`/`UIWorldObserver` 等受 flag 门控。子图标签"默认关闭"笼统涵盖 `RouteObserver` 不够精确。
- **建议**：改为"感知源（事件驱动；变更类默认关闭，Route 随 Runtime 生命周期）"或把 `RouteObserver` 单独标注为生命周期门控。

### 问题 10（轻微，规划/现状混写）：第 6 节隐私白名单行的"匿名业务结果枚举"

- **位置**：§6 隐私白名单行，第 422 行。
- **现状**：当前 `platform/events/bus.ts:17-43` 白名单为既有事件键（路由模板、活动类型、两个 UI 信号、job.run 动作元数据、status/errorCategory 枚举等）；"匿名业务结果枚举"更接近 3.3/10.4 的未来扩展方向，且 10.4 要求逐项隐私评审。该行与"当前证据/规划动作"列并置，未明确区分已允许键与规划键。
- **建议**：在单元格中标注"（当前键 + 规划中的匿名结果枚举，需逐项评审）"，避免被读作已实现白名单。

---

## 4. 跨章节一致性检查结果

| 检查维度 | 结果 | 说明 |
|---|---|---|
| sleep 三层权限（1.12 / 2 / 3.1 / 3.4 / 6 / 8.5 / 9） | 一致 | 素材存在、本地可触发、AI 禁止；未发现将本地 sleep 写成 AI 允许动作。 |
| AI 白名单不扩大（1.12 / 3.1 / 3.4 / 8.5 / 9） | 一致 | 所有相关章节均明确 `sleep` 等禁止；10.3 只扩展本地行为，不扩大 AI 白名单。 |
| 10.5 范围（2 / 3.4 / 4.4 / 6 / 8.5 / 9 / 10.2/10.3） | 一致 | 仅建议治理+校验；Action Gateway/命令总线/确认闭环/重要业务操作均明确不在 10.5 或 10.x；外部依赖也不再把 Action Gateway 列为 10.5 依赖。 |
| 10.1A/B/C 映射（7.2 / 8.1 / 9 / 11） | 基本一致 | F-01→10.1C、F-05→10.1B、F-03→10.1B 确认+10.2 可补、F-04→10.1A 可选、E2E/CI→10.1A、长跑→10.1C、O-2→10.1C 范围决策，与第 9 节验收表及第 11 节推荐一致；问题 4/7 为措辞与附带范围层面。 |
| 三类门禁（7.1 / 8.1 / 9 / 10.1 风险 / 11） | **存在冲突（问题 2）** | 7.1/8.1/10/11 的"风险判断、不一律阻塞"结论彼此一致；第 9 节表头"必须通过才可进入下一阶段"与上述口径冲突，需加注。 |
| 调度器与 rAF（1.2 / 1.3 / 5.3 / 8.3 / 8.6 / 9 / 10.3） | 一致（附问题 5） | 明确两个既有循环（位置/物理 + 动画渲染），禁止新增第三循环/额外调度器；"第二 rAF"简称建议统一。 |
| 红线（3.4 / 3.5 / 4.1 / 4.2 / 4.4 / 6 / 7.2 / 8.6 / 10.3） | 一致 | 2D calico-cat、PetLayer 唯一权威、Pet2D 受控渲染、Overlay 仅视觉不改 DOM、AI 不读快照不控坐标、无全局 MutationObserver/轮询/第二调度器，均保持一致。 |
| 旧章节引用/过时表述 | 未发现硬性残留 | 未发现仍将 10.5 称为"确认闭环"的标题/验收；8.0 图节点已改为"AI 建议治理与校验"；未发现"重要操作必须确认"作为 10.5 交付项残留；仅发现问题 1/6/9/10 等精确度问题。 |

---

## 5. Mermaid 检查结果

### 5.1 围栏与结构

- Mermaid 围栏数：**4**；总围栏线：**8**（4 开 4 闭），全部闭合，无未闭合代码块。
- 位置：
  1. `§4.1` 第 294–334 行：`flowchart TB`
  2. `§4.2` 第 338–353 行：`flowchart LR`
  3. `§4.3` 第 359–368 行：`stateDiagram-v2`
  4. `§8.0` 第 477–484 行：`flowchart LR`
- 静态结构检查：4 个块均以受支持的 Mermaid 图类型声明开头；节点 ID、边语法、子图起止、引号标签与 `<br/>` 使用结构完整；未发现缺少 `end`、非法箭头、未闭合引号等结构性语法问题。
- **验证限制**：本机 `frontend/node_modules` 未解析到 `mermaid`，无 `mmdc` 可执行文件；因此未做渲染器解析/渲染验证，上述结论为静态人工检查结果（UNKNOWN 级渲染验证留待具备 Mermaid 工具链的环境补做）。

### 5.2 图示与正文/源码一致性

- `§4.1` 与正文 1.1/1.4/4.4 基本一致：`UIWorldSnapshot` 仅 `UW -> WMP` 单向流入，`AIC`/`BC` 不接快照；`Pet2D` 仅接收 PetLayer 输出；`GATE` 在 PetLayer 内。发现子图 S 标签对 `RouteObserver` 不够精确（问题 9）。
- `§4.2` 与 3.4 红线及 4.1 一致：三通道隔离，`UIWorldSnapshot` 仅进入几何通道；无坐标进入意图/AI。作为目标架构，`A1` 的"活动与时段"为 10.3 规划信号，与当前实现（仅 user:returned/ai-panel-opened）不矛盾。
- `§4.3` 存在与源码不一致的暂停/恢复触发条件（问题 3）。
- `§8.0` 阶段链与 8.1–8.6 顺序一致，节点标签与第 8 节标题一致（10.5 已改为"AI 建议治理与校验"）；但线性箭头配合第 9 节表头会强化"硬门禁"误读（并入问题 2）。

---

## 6. Git 工作区状态

检查时机：审查完成并新增本报告前/后核对（只执行只读命令）。

- 当前 `HEAD`：`9bb61b3`（`feat(pet): 完成阶段 9.2B 2D 桌宠与按需快照刷新验收`，2026-12-17 17:56:06 +0800）。
- `git status --porcelain=v1` 审查前结果：**仅有 1 条未跟踪文件**：
  - `?? frontend/src/pet2d/docs/STAGE10_PRODUCT_AND_ARCHITECTURE_ROADMAP.md`
- 无已跟踪文件修改（无 `M`/`A`/`D` 项）。
- 本审查仅新增 `frontend/src/pet2d/docs/STAGE10_ROADMAP_FINAL_REVIEW_REPORT.md`（未跟踪）；未修改目标路线图，未修改其他文档/源码/测试/配置/依赖。
- 未执行 `git add`、`git commit`、`git push`；未部署；未开始 10.1A 或任何后续阶段实施。

---

## 7. 最终结论

**CONDITIONAL PASS（有条件通过）**

- **通过部分**：修订版未引入新的架构矛盾；sleep 三层权限、10.5 收紧后的建议治理范围、10.1A/B/C 工作包划分与验收字段、三类门禁主体表述、调度器/rAF 边界、FeatureFlags 与 AI 设置分离、以及全部架构红线均基本自洽，未发现未实现能力被写成已实现，未发现 AI 执行 Workbench 业务操作或提前建设 Action Gateway/命令总线/新执行框架的表述。
- **条件（需修订后复核，不阻塞本轮只读结论，但建议在进入 10.1 前修正）**：
  1. 修复问题 2：第 9 节表头/8.0 线性图与 7.1/8.1/11 的门禁口径冲突（加注/改述）。
  2. 修复问题 3：4.3 生命周期图删除或改正"页面隐藏/flag off/flag on/页面可见"导致的 `Running <-> Paused` 迁移表述，使其与源码一致。
  3. 修正问题 1（常量名 `PET_BEHAVIOR_ACTIONS`）及问题 4–10 的措辞/引用精确化（低风险，建议一并处理）。
- **无 UNKNOWN 项阻塞审查结论**：唯一验证限制是 Mermaid 未做渲染器级解析（环境无 mermaid/mmdc），已以静态结构检查覆盖围栏与语法结构；如需，可在有工具链环境补一次渲染验证。

本报告到此结束。等待用户审核；未修改任何待审文档，未执行任何代码或 Git 写操作。
