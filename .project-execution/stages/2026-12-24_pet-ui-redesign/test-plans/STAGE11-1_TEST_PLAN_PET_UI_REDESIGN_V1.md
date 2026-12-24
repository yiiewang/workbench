# STAGE11-1 Test Plan：桌宠 UI 重设计测试计划 V3（实施澄清）

## 首屏摘要（面向人）

- **一句话结论**：测试计划 V3（实施澄清）定义了 4 组核心验证（尺寸一致、气泡自适应、边界/翻转/箭头、视觉与可访问性）及既有交互回归范围，并补齐审查指出的夹具与边界用例。
- **当前状态**：V2 已通过 `DEL-040` 增量复核（`PASS`）；实施阶段按用户授权对 N-03/N-06/N-07 做测试步骤与阈值澄清并升级为 V3；测试已执行，结果见测试报告（待登记）。
- **需要你做什么**：查看测试报告与实施审查结果后决定验收；当前无需操作。
- **关键要点**：
  1. 在真实 Chrome/Chromium 环境验证桌宠 64px 尺寸与各处视觉/交互边界一致；
  2. 覆盖短文案、最长本地文案、超长文案换行、视口左右边缘与窄屏场景，验证气泡宽度/高度、翻转与箭头定位；
  3. 覆盖菜单/设置/入口字号层级、焦点可见、reduced-motion 与既有交互回归；
  4. 明确未覆盖项（如跨浏览器矩阵）与实际证明边界。
- **未决问题 / 风险**：测试环境可运行性当前为 `UNKNOWN`，需实施阶段确认；增量复核待执行；极小视口上下均放不下气泡的场景明确为未覆盖。

> Deliverable ID：`DEL-036`（V3）
> Stage ID：`stage11-1` / Task ID：`TASK-001`
> 日期：2026-12-24
> 类型：`TEST_PLAN`
> 状态：`IN_PROGRESS`（V3 实施澄清：按用户授权已执行测试并记录于测试报告）

## 文档元数据

- Deliverable ID：`DEL-036`
- Stage ID：`stage11-1`
- Task ID：`TASK-001`
- Version：`V3`
- Owner Role：Designer（Maintainer 兼任）
- 关联设计 Deliverable ID / 版本：`DEL-035` V2
- 被测实现版本 / 分支：`frontend/src/components/pet/PetLayer.vue`（基线 HEAD `c21033c`，实施改动待授权）
- 测试环境：按实施阶段实际环境记录（计划使用真实浏览器：Vite dev server + Chrome CDP，参考既有 `frontend/tests/pet/stage9_2_r4/` 方式；当前可运行性 `UNKNOWN`）
- Created At：2026-12-24
- Updated At：2026-12-24

## 1. 测试范围与目标

- **被测目标**：`PetLayer.vue` 的视觉尺寸、气泡自适应、定位/翻转/箭头、菜单/设置/入口样式、可访问性与既有交互回归。
- **非目标**：Pet2D 素材与渲染引擎、AI 决策、业务事件/隐私边界、后端接口、部署环境、跨浏览器兼容性矩阵（本轮仅在实施阶段可用的真实 Chrome/Chromium 环境执行；其他浏览器标 `NOT COVERED`）。
- **关联需求与不变量**（来自用户确认方向 `DEC-20261224-008` 与 `DEL-035`）：
  - `INV-001` 尺寸/比例一致：桌宠 64×64，阴影/Canvas/视觉副本/点击区/物理与拖拽边界同步，TS 与 CSS 单一尺寸源。
  - `INV-002` 气泡宽度自适应：解除固定 56px 窄条；短文案紧凑单行，长文案在最大宽度内换行，高度随文案增加。
  - `INV-003` 边界安全：气泡在视口左右至少留 12px；顶部空间不足时翻至桌宠下方；箭头指向桌宠中心且不因偏移失真。
  - `INV-004` 视觉可读性与层级：气泡在视觉副本之上；菜单/设置/入口字号层级为 13px / 12px；菜单可滚动不超出视口；桌宠焦点可见。
  - `INV-005` 交互与行为回归：点击/双击/拖拽/抛掷/右键菜单/静音/设置/视觉副本/现有测试选择器保持有效；气泡与视觉副本 `pointer-events: none`；无新增运行时错误。
  - `INV-006` 可访问性与动效：气泡具备 `role=status`/`aria-live`；`prefers-reduced-motion` 下无气泡动画。

## 2. 测试意图追溯矩阵

| 需求 / 业务不变量 | 测试目标 | 测试场景 | 测试用例 / 测试函数 | 测试目的摘要（行为 / 条件 / 预期 / 防回归） | 预期断言与证据 | 计划状态 |
|---|---|---|---|---|---|---|
| `INV-001` | 尺寸比例与单一尺寸源 | 默认启用桌宠 | `TC-001`（拟 `TestPetUiProportions` / check `proportion`） | 验证 `.pet`/主 Canvas/视觉副本为 64px、阴影按比例缩放，且 `.pet` 在 64px 边界内；防止 TS 与 CSS 尺寸漂移 | DOM `getBoundingClientRect()` 尺寸断言；计算样式；静态检查 `PetLayer.vue` 无旧 44/45.5/68 桌宠几何硬编码（允许测试/历史注释之外） | `PLANNED` |
| `INV-001` | 拖拽/窗口缩放边界与旧位置兼容 | 拖拽至四边、窗口缩小、旧 44px 坐标加载 | `TC-002`（拟 `TestPetBounds`） | 在 64px 尺寸下拖拽/抛掷/resize 后桌宠仍满足 `EDGE_PAD/TOP_SAFE` 与边界约束；旧 44px 合法坐标（如 `x=innerWidth-54`）加载后按新 64px 边界 clamp；防止边界常量遗漏与旧数据越界 | 读取 `.pet` rect 与位置；resize/旧坐标加载后 rect 满足 `left>=10`、`right<=innerWidth-10`、`minY>=84`；无未捕获异常 | `PLANNED` |
| `INV-002` | 气泡动态宽度 | 触发本地短/中/长文案 | `TC-003`（拟 `TestSpeechAdaptiveWidth`） | 短文案单行紧凑；当前最长约 11 字文案宽度明显大于 56px 且为单行；注入更长文案并触发 resize 后宽度被限制在 `min(280, vw-32)` 且高度增加；防止回归为固定窄条 | 读取 `.pet-speech` rect 的 `width/height`、`scrollWidth`、行数/高度差；断言 `width > 56`、`width <= maxWidth`、长文案高度 > 短文案高度、无水平溢出 | `PLANNED` |
| `INV-003` | 水平边界收拢 | 桌宠置于左/右边缘并触发气泡 | `TC-004`（拟 `TestSpeechHorizontalClamp`） | 气泡靠边时自动收拢，左右不越出视口 12px；箭头仍指向桌宠中心；防止宽气泡溢出/被 `overflow:hidden` 裁切 | 设置完整 `wb-pet-position`（含 `x`、`y`）为靠左/靠右坐标并刷新；断言 bubble `left >= 12`、`right <= innerWidth - 12`；箭头中心与桌宠中心水平差 ≤1px 且落在 `ARROW=20` inset 内 | `PLANNED` |
| `INV-003` | 顶部空间与翻转 | 桌宠位于顶部安全线附近，触发高度 >64px（≥3 行）气泡 | `TC-005`（拟 `TestSpeechFlipBelow`） | 上方空间不足（`bubbleH > 64px`）时气泡翻到桌宠下方并带 `.is-below`，箭头朝上；上方空间充足时仍位于上方；防止长文案被顶部裁切 | 断言 `.pet-speech.is-below` 存在、气泡 `top >= pet.bottom + 8`、气泡完整在视口内；对比正常位置无 `.is-below` | `PLANNED` |
| `INV-004` | 菜单/设置/入口样式 | 打开右键菜单、设置弹窗、检查入口按钮；矮视口 | `TC-006`（拟 `TestUiDetailsReadable`） | 菜单项 13px、padding 4×8、`.pet-menu` min-width≥172 且在矮视口下高度受限并可滚动；设置分组标题 13px、说明/备注 12px；入口按钮 13px 且保持既有位置/避让（不要求与动态 FAB 中心对齐）；防止可读性回退 | computed style 断言 `font-size`、padding、`min-width`、`max-height`、`overflow-y`；入口与 `#fab-dock` 不重叠；`.pet` z-index 高于 `.pet-visual-copy` | `PLANNED` |
| `INV-004` / `INV-006` | 焦点与状态播报 | 键盘聚焦桌宠/菜单按钮、查看常驻 live region、模拟 reduced-motion | `TC-007`（拟 `TestAccessibilityAndMotion`） | `.pet:focus-visible` 有可见 outline/offset；菜单按钮 focus-visible 有焦点样式；常驻 `.pet-live-region` 含 `role=status`/`aria-live=polite`/`aria-atomic=true` 且文本随 `showSpeech` 更新；视觉气泡 `aria-hidden=true`；`prefers-reduced-motion` 下气泡 `animation-name: none`；防止键盘不可见与动效不尊重系统设置 | `focus()`/键盘事件后 computed `outline`/`box-shadow`；live region 属性与 DOM 文本变化断言；CDP 模拟 reduced motion 或媒体查询检查 computed animation；声明属性断言不等同真实读屏播报 | `PLANNED` |
| `INV-005` | 交互与既有行为回归 | 点击/双击/拖拽/右键/静音/设置开关/视觉副本 | `TC-008`（拟 `TestPetInteractionRegression`） | 既有交互仍工作：单击触发气泡/动作、双击开心、右键菜单打开并可关闭、拖拽移动、静音不显示气泡、设置开关不报错；`.pet-speech`/`.pet-visual-copy` 仍不接收指针事件；防止 UI 改动破坏交互或层级 | 实际事件派发并断言状态/DOM（参考 `stage9_2_r4/test_stage9_2_r4_ui.py`）；`getComputedStyle(...).pointerEvents === 'none'`；无 console error/unhandled rejection | `PLANNED` |
| `INV-005` | 构建与静态规范 | 实施后运行项目检查 | `TC-009`（拟 `BuildAndTokenCheck`） | `npm run build` 通过（含 `check-ui-tokens`、`vue-tsc --noEmit`、`vite build`）；确认未改动范围外文件；防止类型/样式 token 回归 | 构建命令退出码 0、输出记录；`git status/diff --name-only` 仅包含授权文件；CHANGELOG 已更新 | `PLANNED` |

说明：
- 计划状态不是测试结果；执行后的实际结果只在测试报告中记 `PASS` / `FAIL` / `UNKNOWN` / `NOT COVERED`。
- 用例名称/函数名将在实施阶段按实际测试框架落地，不预先虚构不存在的测试文件。

## 3. 测试用例设计

### TC-001 尺寸比例与单一尺寸源

- 测试类型：`integration`（真实浏览器 DOM/样式检查）
- 追溯关系：`INV-001 -> 尺寸比例协调 -> 默认渲染`
- 测试目的：
  - 验证行为：桌宠渲染尺寸及其组件均按 64px 比例显示，视觉副本与阴影同步。
  - 条件/场景：启用桌宠并打开页面，`wb-pet-position` 处于视口内。
  - 预期系统表现：`.pet`、`.pet-canvas`、`.pet-visual-copy`（如开启）/其 Canvas 均为 64×64 CSS px；阴影宽度约 32px、高约 6px；`.pet` 的 computed `z-index` 高于 `.pet-visual-copy`。
  - 防止的错误/回归：TS 常量已改但 CSS 仍写 44px，或视觉副本/阴影未同步导致错位/裁切。
- 输入与前置条件：Vite dev server + Chrome CDP；注入测试登录与 `wb-pet-settings`（`enabled:true, roam:true, muted:true, visualPlayfulnessIntensity:"low"`，`roam:true` 为 `canPlayVisualPlayfulness()` 门控条件；reduced-motion 关闭）；视觉副本需同时开启 feature flag `visualPlayfulness`（参考 `frontend/tests/pet/stage10_6/test_stage10_6_visual_interaction_core.py:124-145`）。
- 执行步骤：加载页面；等待 `.pet` 与 Pet2D ready；读取 `.pet`/Canvas rect 与 computed style；执行 `window.__petRuntime.setFeatureFlag('visualPlayfulness', true)` 并等待约 80ms；对 `.pet` 连续派发两次 `pointerdown` + `pointerup`（`bubbles:true, cancelable:true, pointerId:1, button:0, pointerType:'mouse'`，触发 `happyJump()` → `triggerVisualPlayfulness('celebrate')`）；等待约 100–120ms 后测量 `.pet-visual-copy` 与其 Canvas 为 64×64、`pointer-events:none`、`z-index:1`；关闭/不触发时该子项标 `NOT COVERED`；静态核对 `PetLayer.vue` 中无旧 44/45.5/`innerWidth - 68` 尺寸硬编码（允许测试/历史注释）。
- 预期断言与证据：尺寸数值断言（允许 ≤0.5px 浮点误差）；computed `z-index` 数值断言；源码静态 grep 输出作为实施报告证据。
- 测试目的注释/命名计划：测试函数与子用例名称描述“默认比例尺寸与层级”；断言失败输出实际/期望尺寸。
- 真实持久化边界与 Mock 声明：无持久化；仅按既有 UI 测试方式提供登录/设置 localStorage 夹具，不 Mock 被测 UI 行为。
- 特殊测试说明：视觉副本受 feature flag/动作/节流门控，生命周期短暂；若当前测试载体无法稳定触发或测得尺寸，须记录 `UNKNOWN/NOT COVERED`，不得以 CSS 静态检查冒充运行时证据。

### TC-002 拖拽/窗口缩放边界

- 测试类型：`integration`
- 追溯关系：`INV-001 -> 64px 几何边界与旧位置兼容 -> 拖拽、resize 与旧坐标加载`
- 测试目的：
  - 验证行为：在 64px 尺寸下拖拽到四边、窗口变化后桌宠仍在安全范围内。
  - 条件/场景：pointer 拖拽到视口边缘后释放；随后将窗口尺寸缩小（CDP Emulation 或 `window.resizeTo` 等效方式，以实际浏览器能力为准）或触发 thrown 收敛；另设旧版位置夹具 `wb-pet-position = {version:1, x: innerWidth - 54, y: 320}`（旧 44px 右边界的合法坐标，`x/y` 均为有限 number）后刷新，验证按新 64px 边界 clamp。既有 `onPointerMove` 拖拽允许横向 `-20..innerWidth-PET_W+20`，慢速落地释放不重新 clamp x，因此严格边界断言在 `resize`/thrown 后执行（不把既有拖拽越界余量当回归）。
  - 预期系统表现：`.pet` 最终 rect 满足 `left >= 10`、`right <= innerWidth - 10`、`top >= 84`、`bottom <= innerHeight - 10`（抛掷/拖拽过程允许既有短暂越界逻辑，稳定后满足）；旧坐标加载后 `pos.x <= innerWidth - 74`（新 `maxX = iw - 64 - 10`），pet `right <= innerWidth - 10`；无异常。
  - 防止的错误/回归：只改画布视觉尺寸却遗漏 `PET_W/PET_H`，导致右边/底边溢出或点击区错位。
- 输入与前置条件：如 TC-001；禁用漫游或拖拽后立即观察；记录视口尺寸。
- 执行步骤：读取初始 rect；派发 pointerdown/move/up 将桌宠移至左上/右下；resize 至较小视口；读取 rect；写入旧版位置夹具 `{version:1,x:innerWidth-54,y:320}` 并刷新，读取 rect 与 `wb-pet-position`。
- 预期断言与证据：各方向 rect 断言；resize 后 localStorage 位置可选记录；异常捕获为空。
- 测试目的注释/命名计划：子用例“拖拽至左/右上/右下边界”“缩小视口后回弹”“旧 44px 坐标按 64px 边界收敛”。
- 真实持久化边界与 Mock 声明：使用真实 DOM 事件与真实 localStorage（测试夹具仅初始化设置/位置，不覆盖被测逻辑）。
- 特殊测试说明：浏览器 resize 能力依测试载体而定；若无法程序化调整视口，需记录为未覆盖或改用 CDP `Emulation.setDeviceMetricsOverride` 并如实报告。

### TC-003 气泡动态宽度

- 测试类型：`integration`
- 追溯关系：`INV-002 -> 气泡宽度自适应 -> 短/中/长文案`
- 测试目的：
  - 验证行为：气泡不再固定 56px 窄条，宽度随文案增长，超长时在最大宽度处换行并增高。
  - 条件/场景：
    1. 点击桌宠触发本地文案（如 `在的在的，我一直在这儿。`，约 11 字）；测量气泡 rect。
    2. 将气泡 `textContent` 替换为短文本（如 `喵！`）并保留显示，测量宽度应明显小于中长文案（或接近 min-width 48–80）。
    3. 将气泡 `textContent` 替换为约 40–60 字的重复中文长文案，派发 `window.dispatchEvent(new Event('resize'))` 使设计中的 resize 重测路径生效；测量 rect、`scrollWidth/scrollHeight` 与高度。
    4. 通过 CDP `Emulation.setDeviceMetricsOverride` 将视口宽度设为 `<312px`（如 280px），重复中等/长文案测量，验证 `max-width: min(280px, calc(100vw - 32px))` 走 `100vw - 32px` 分支且气泡仍距视口左右 ≥12px。
  - 预期系统表现：中等文案宽度 > 56px 且单行（高度约为一行 13px×1.6 + padding 8×2 + border 2 ≈ 38.8px，允许 1–2px 误差）；短文案宽度 < 中等文案宽度；长文案 `width <= min(280, innerWidth - 32)`（允许 1–2px 边框/舍入）、高度明显增加（≥2 行），且内容不横向溢出；气泡中心不越界。窄视口（如 280px）下 max-width 为 `innerWidth - 32`（248px），bubble 左右 ≥12px。
  - 防止的错误/回归：仍被父容器 44/64px shrink-to-fit 限制、`max-width` 未生效、换行时宽度不增长或高度不增长。
- 输入与前置条件：同 TC-001；确保气泡当前可见且非 muted；测试用直接替换 DOM 文本并触发 resize 仅用于验证 CSS/重测路径，实际触发路径另由本地文案点击覆盖。
- 执行步骤：点击/调用交互显示气泡；`nextTick`/短等待后读取矩形；修改文本并触发 resize；再次读取矩形与滚动尺寸。
- 预期断言与证据：气泡 rect `width/height`、`scrollWidth`、`scrollHeight`；断言中等本地文案 `width >= 150`（当前 10–12 个中文字符的随机文案实测约 156–182px，断言覆盖随机 `pick` 结果，不假定固定一行文案）、宽<=max、长文本 height > 中文本 height、`scrollWidth <= clientWidth + 1`（或允许换行后无横向溢出）。
- 测试目的注释/命名计划：子用例“中长本地文案不再为固定窄条”“超长文案触达最大宽度并换行”“窄视口 max-width 分支”。
- 真实持久化边界与 Mock 声明：DOM 文本注入仅作为 CSS 自适应与 resize 重测路径的测试手段，不替换组件逻辑；需在测试报告中明确该证明范围（证明 CSS/测量响应，不证明真实业务存在长文案路径）。
- 特殊测试说明：注入文本非生产路径，证明边界为 CSS 布局与 resize 重测；实施阶段若需更强证明可在测试授权内补充可控文案入口（需先评审，不在本计划默认范围）。窄视口分支依赖 CDP Emulation 能力，若不可用标 `NOT COVERED`；视口 <80px 时 `min-width:48px` 与 `max-width: vw-32` 的极端冲突不纳入本轮实际覆盖（见 §4）。

### TC-004 气泡水平边界收拢与箭头对齐

- 测试类型：`integration`
- 追溯关系：`INV-003 -> 水平收拢/箭头 -> 靠边场景`
- 测试目的：
  - 验证行为：桌宠位于视口左右边缘时，气泡被收拢在视口内且箭头仍指向桌宠。
  - 条件/场景：通过 `wb-pet-position` 预设完整位置（`{version:1, x:10, y:320}` 左边缘；`{version:1, x: innerWidth - 64 - 10, y:320}` 右边缘；`x`/`y` 均为有限 number），刷新/等待挂载后触发一条中等文案气泡。
  - 预期系统表现：气泡 rect 满足 `left >= 12` 且 `right <= innerWidth - 12`；桌宠靠近左边缘时 `shiftX > 0`、靠近右边缘时 `shiftX < 0`（可通过读取 CSS 变量或气泡相对桌宠位置）；箭头中心与桌宠中心水平距离 ≤1px（补偿 1px 边框后），且箭头中心落在气泡左右 `ARROW=20px` inset 内（覆盖 14px 圆角 + 旋转箭头半对角线约 6px）。
  - 防止的错误/回归：旧 `align-left/right` 百分比平移导致宽气泡仍溢出；箭头固定 50% 不跟随偏移。
- 输入与前置条件：同 TC-001；预设位置 localStorage 后刷新。
- 执行步骤：设置左边缘位置 → 刷新/等待 → 点击显示气泡 → 读取 rect/样式；对右边缘重复。
- 预期断言与证据：bubble rect、pet centerX、CSS 变量 `--pet-speech-shift-x`/`--pet-speech-arrow-x` 或箭头几何、视口宽；断言全部满足。
- 测试目的注释/命名计划：子用例“左边缘收拢”“右边缘收拢与箭头指向”。
- 真实持久化边界与 Mock 声明：真实 localStorage 位置读取与 clamp 路径。
- 特殊测试说明：不适用。

### TC-005 顶部空间不足翻转

- 测试类型：`integration`
- 追溯关系：`INV-003 -> 垂直翻转 -> 靠近顶部`
- 测试目的：
  - 验证行为：当气泡上方空间不足时翻到桌宠下方，且仍在视口内；上方空间足够时维持上方。
  - 条件/场景：预设完整位置 `y = 84`（`TOP_SAFE`，`x` 取视口中部），通过 TC-003 的注入+resize 重测手段制造气泡高度 > 64px（`needAbove = bubbleH + 8 + 12 = bubbleH + 20`，`pos.y=84` 时需 `bubbleH > 64px`；2 行高度约 59.6px 不触发，至少 3 行约 80px 才翻转），触发/更新气泡；对比桌宠位于中部（如 `y = 400`）。
  - 预期系统表现：靠近顶部时 `.pet-speech.is-below` 存在，气泡 `top >= pet.bottom + 8`（gap），气泡 `bottom <= innerHeight - 12`；中部场景无 `.is-below` 且气泡在桌宠上方；箭头翻转朝上（computed/类样式检查）。
  - 防止的错误/回归：长气泡顶部被 `.pet-layer overflow:hidden` 裁切；翻转后箭头方向/边框错误。
- 输入与前置条件：同 TC-001；视口高度足够容纳下方气泡。
- 执行步骤：设置 `y=84` → 显示气泡 → 注入长文本并触发 resize → 读取 class/rect/`::after` 样式；设置 `y=400` 重复对比。
- 预期断言与证据：类名、rect 上下位置、gap、视口边界；对比记录。
- 测试目的注释/命名计划：子用例“顶部空间不足翻转至下方”“中部保持上方”。
- 真实持久化边界与 Mock 声明：同 TC-003 的 DOM 文本注入限制。
- 特殊测试说明：测量/触发方式同上；若伪元素 computed style 在测试载体不可直接读取，可读取 CSS 类与关键变量并在报告中说明证明边界；极小视口上下两侧空间均不足（`spaceAbove < needAbove && spaceBelow < needAbove`）的 fallback 行为明确列为未覆盖/不适用（见 §4/§8），不得据此判 PASS。

### TC-006 菜单/设置/入口样式与层叠

- 测试类型：`integration`
- 追溯关系：`INV-004 -> 可读性/层级 -> 菜单、设置、入口`
- 测试目的：
  - 验证行为：菜单、设置说明、入口按钮达到目标字号/尺寸/滚动约束，层级不遮挡。
  - 条件/场景：右键打开菜单；打开设置弹窗；将视口高度调小（如 320px）后再次打开菜单检查高度约束；关闭桌宠使 `.pet-launcher` 出现，检查入口按钮样式与位置（与 `#fab-dock` 的关系，不要求中心对齐）。
  - 预期系统表现：
    - `.pet-menu button` computed `font-size: 13px`、padding 为 `4px 8px`（token 合规，验证 `HIGH-02`）；`.pet-menu` `min-width >= 172px`；矮视口下 `menu.rect.height <= innerHeight - 16` 且 `computed overflow-y` 为 `auto`（若内容超过）。
    - `.pet-settings-group-title` 13px；`.pet-settings-group-note`、`.pet-note` 12px。
    - `.pet-launcher` computed `font-size: 13px`；位置保持既有 `bottom: var(--sp-4)`（computed 16px）与右侧避让偏移；若 `#fab-dock` 存在，launcher rect 与 dock rect 不重叠（`launcher.right <= dock.left`）；不要求与 FAB 中心 y 对齐（FAB 实际位于 `bottom:38px` 且随 TOC 动态上移）。
    - `.pet` computed `z-index` 数值 > `.pet-visual-copy` 的数值（同层叠上下文内）。
  - 防止的错误/回归：只改气泡漏改菜单/设置；菜单在矮屏溢出不可用；焦点/层级回归。
- 输入与前置条件：如 TC-001；入口按钮需先关闭桌宠（或使用未启用状态）以渲染 `.pet-launcher`；`#fab-dock` 位于桌面布局（`DefaultLayout.vue:276`），实际左右/上下位置以运行时 rect 读取为准（桌面 `.d-shell #fab-dock` 为 `right:18px; bottom:38px`）。
- 执行步骤：读取/触发对应 UI，读取 computed style 与 rect。
- 预期断言与证据：各样式数值与几何断言。
- 测试目的注释/命名计划：子用例“菜单可读/token 合规与矮屏滚动”“设置说明字号”“入口按钮字样式与避让/层级”。
- 真实持久化边界与 Mock 声明：真实 DOM/CSS；不 Mock 样式。
- 特殊测试说明：视口高度调整能力依测试载体；不可调整时记录未覆盖并以静态 CSS 核对补充，不得判 PASS。

### TC-007 可访问性与 reduced-motion

- 测试类型：`integration`
- 追溯关系：`INV-004/INV-006 -> 可访问性与动效 -> 键盘/播报/减少动效`
- 测试目的：
  - 验证行为：键盘聚焦桌宠有可见焦点；气泡提供状态播报语义；系统减少动效时关闭气泡动画。
  - 条件/场景：焦点到 `.pet`（`focus()` 或 Tab）；右键打开菜单并聚焦一个菜单按钮检查 `:focus-visible`；检查常驻 `.pet-live-region` 属性与触发对话后的文本更新、`.pet-speech` 的 `aria-hidden`；通过 CDP `Emulation.setEmulatedMedia` 设置 `prefers-reduced-motion: reduce` 后检查气泡 computed animation。
  - 预期系统表现：`.pet:focus-visible` 生效时有可见 `outline`（非 `none`，且 outline-offset > 0）；`.pet-menu button:focus-visible` 有可见焦点样式（`box-shadow` 非 `none`）；`.pet-live-region` 常驻于 `.pet-host`，具有 `role="status"`、`aria-live="polite"`、`aria-atomic="true"`，`showSpeech` 后其文本等于当前文案、`hideSpeech`/超时后清空；`.pet-speech` 有 `aria-hidden="true"`；reduced motion 下 `animation-name: none`。
  - 防止的错误/回归：移除 outline 无替代；reduced-motion 漏掉气泡动画。
- 输入与前置条件：真实浏览器支持 `:focus-visible` 与媒体模拟。
- 执行步骤：聚焦 `.pet`/菜单按钮并读取 computed style；读取 `.pet-live-region` 与 `.pet-speech` 属性，触发一次点击对话并读取 live region 文本变化；模拟媒体后触发气泡并读取 animation。
- 预期断言与证据：computed style/attribute/DOM 文本断言；记录媒体模拟命令与结果；明确属性与 DOM 断言不能证明真实屏幕阅读器播报行为。
- 测试目的注释/命名计划：子用例“键盘焦点可见（桌宠与菜单按钮）”“常驻 live region 状态文本更新”“减少动效禁用动画”。
- 真实持久化边界与 Mock 声明：无。
- 特殊测试说明：`focus()` 是否触发 `:focus-visible` 依浏览器实现；若需键盘事件触发，使用 CDP `Input.dispatchKeyEvent` 并记录实际方式；live region 属性/文本断言不等同真实屏幕阅读器播报验证（明确证明边界）。

### TC-008 交互与既有行为回归

- 测试类型：`integration`
- 追溯关系：`INV-005 -> 交互/行为保持 -> 点击、拖拽、菜单、静音、视觉副本`
- 测试目的：
  - 验证行为：UI 改动不破坏既有桌宠交互与视觉层行为；气泡/视觉副本不拦截点击。
  - 条件/场景：点击桌宠、双击、右键打开菜单并点击“关闭宠物”/“设置”、拖拽移动、开启静音后触发交互、开启视觉副本（若测试环境允许）。
  - 预期系统表现：点击产生动作/气泡（非静音）；双击进入 happy/跳跃；右键菜单出现且菜单项可点击；拖拽改变位置并保存；静音时 `speech` 不渲染；`.pet-speech`/`.pet-visual-copy` computed `pointer-events: none`；视觉副本不覆盖气泡（层级由 TC-006 验证）；无 console error / unhandled rejection。
  - 防止的错误/回归：新气泡结构破坏事件冒泡/pointer-events；菜单/设置弹窗因样式改动不可用；既有测试依赖的选择器消失。
- 输入与前置条件：参考既有 `stage9_2_r4/test_stage9_2_r4_ui.py` 的事件派发与 localStorage 夹具。
- 执行步骤：复用/扩展既有 UI 测试事件序列，新增对气泡/视觉副本 pointer-events 与层级的断言。
- 预期断言与证据：事件后状态/DOM 断言、console errors/exceptions 收集为空；记录实际执行的既有测试子集及新增断言。
- 测试目的注释/命名计划：子用例“静音不显示气泡”“拖拽与菜单”“层级与 pointer-events 回归”。
- 真实持久化边界与 Mock 声明：沿用既有测试夹具；不使用隐藏内部状态替代 DOM 断言。
- 特殊测试说明：若阶段 9.2 既有测试在当前环境不能运行，须在测试报告标记 `UNKNOWN/NOT COVERED` 并提供已执行的最小替代回归证据，不得声称已跑全量。

### TC-009 构建、静态规范与改动范围

- 测试类型：`integration`（构建/静态检查）
- 追溯关系：`INV-001/INV-005 -> 工程健康与范围合规 -> 构建与 diff`
- 测试目的：
  - 验证行为：构建链通过且未改授权外文件。
  - 条件/场景：实施完成后执行 `cd frontend && npm run build`；检查 `git status --short` / `git diff --name-only`；核对 `CHANGELOG.md` 新增条目。
  - 预期系统表现：构建退出码 0（`check-ui-tokens`、`vue-tsc --noEmit`、`vite build` 均成功）；改动文件限于授权清单；CHANGELOG 有对应条目。
  - 防止的错误/回归：类型错误、样式 token 检查失败、越权改动。
- 输入与前置条件：实施授权后的工作树；记录 node/npm 版本。
- 执行步骤：运行构建命令并保存输出摘要；列出改动文件。
- 预期断言与证据：退出码、构建摘要、文件清单、CHANGELOG diff。
- 测试目的注释/命名计划：命令级验证，非测试代码；需在测试报告逐项记录命令与退出码。
- 真实持久化边界与 Mock 声明：无。
- 特殊测试说明：构建通过不证明视觉正确，必须结合 TC-001～TC-008 的真实浏览器结果。

## 4. 特殊测试范围与证明边界

- **并发安全性质**：不适用（无共享写入/异步状态竞争；`showSpeech` 仍是单一 `speechTimer` 覆盖，保持既有语义）。
- **故障注入位置与条件**：无业务故障注入；仅测试测量失败/元素缺失时应回退默认布局（可在代码审查核对，非必须浏览器注入）。
- **崩溃恢复模拟语义**：不适用。
- **属性 / Fuzz 不变量**：不引入；以代表性文案与几何边界用例覆盖。
- **Benchmark 测量对象与指标**：不单独做 benchmark；实施后可在测试报告记录位置更新是否新增强制回流（静态检查 + 长跑观察作为非阻塞证据）。
- **不可证明 / 本测试计划范围外**：
  - 视觉美观与比例“舒适度”的自动化证明（需人工截图验收）；
  - 真实异地/多浏览器（Firefox/Safari/移动端真机）渲染；
  - 超长动态文案从业务/AI 路径进入生产气泡的端到端场景（当前无该路径；TC-003/005 使用 DOM 注入仅证明 CSS/重测边界）；
  - 性能 FPS 基准与低端设备测试；
  - 真实屏幕阅读器播报行为（仅验证常驻 live region 属性与文本更新）；
  - 极小视口上下两侧均放不下气泡时的 fallback 实际呈现；
  - 视口 <80px 时 `min-width:48px` 与 `max-width: calc(100vw - 32px)` 的极端冲突；
  - 真实生产部署服务上的回归（部署需另行授权）。

## 5. 测试资产与既有测试

- **新增测试清单及测试目的说明计划**：
  - 拟新增桌宠 UI 测试（建议路径 `frontend/tests/pet/stage11_1/test_stage11_1_pet_ui.py`，参考 `frontend/tests/pet/stage9_2_r4/test_stage9_2_r4_ui.py` 的 Chrome CDP/websockets 方式；最终路径与可运行方式在实施阶段确认并登记 Manifest）。
  - 每个具独立验证意义的用例/子测试按 `references/testing.md` 提供目的说明或等价结构化说明，明确行为、条件、预期与防回归；断言须直接检查尺寸/边界/样式/DOM 状态，不以注释替代断言。
- **修改的既有测试及原测试意图保留说明**：优先不改既有测试；若其断言依赖旧尺寸（如 44px），须先分析并记录原意图/覆盖约束，仅在获得授权后做等价更新，保留原业务约束断言。
- **拟删除或合并的测试及所覆盖业务约束分析**：无。
- **删除 / 合并授权状态与依据**：无（未授权删除/合并；如需变更须 L3 单独授权）。
- **拟改变测试意图/语义的既有测试**：无；若实施中发现必须改变，暂停并请求 L3 单独授权。
- **既有测试缺少注释的处理计划**：不因缺注释删除或修改既有测试；本次新增/改动用例遵守目的注释要求。
- **确认事项**：不改变原有测试语义、不降低断言标准、不用 Mock 替代关键真实持久化边界（本任务主要验证浏览器真实 DOM/CSS；Mock 仅用于既有登录/设置夹具）。

## 6. 执行环境与命令

- **环境与工具链版本**：实施阶段记录（`node --version`、`npm --version`、Chrome/Chromium 版本、Python 版本；当前设计阶段 `UNKNOWN`）。
- **分支与实现版本**：基线 `main` / `c21033c`；实施改动前需记录实际 HEAD 与 diff。
- **执行命令（计划，实际以实施阶段验证并记录）**：
  - 构建/静态：`cd frontend && npm run build`
  - UI 测试：启动 Vite dev server 与带 remote-debugging 的 Chrome，按既有 `stage9_2_r4` 方式执行新增测试脚本；具体端口/命令在实施时确认并记录。
  - 静态检查：`git status --short`、`git diff --name-only`、`grep` 检查旧尺寸硬编码是否清理。
- **证据保存位置**：测试报告（后续登记 Manifest）记录实际命令、退出码、环境版本、关键输出摘要、测试结果与未覆盖项；日志可保存于 `/tmp` 并引用路径，不提交临时大文件。

## 7. 验收标准与完成条件

- 每个测试目标 `TC-001`～`TC-009` 在测试报告中给出 `PASS` / `FAIL` / `UNKNOWN` / `NOT COVERED`，并附实际命令、环境、输出摘要与证明范围。
- 测试目的注释/结构化说明与实际断言、执行行为一致；不得以注释、测试名称或计划代替证据。
- 任何 `FAIL` 必须修复或记录为未解决缺陷；`UNKNOWN` / `NOT COVERED` 不得当作通过；涉及视觉/边界的核心不变量（`INV-001`～`INV-004`）至少须由真实浏览器自动化证据覆盖；若受环境限制无法覆盖，须报告阻塞并等待用户决定，不得伪造结果。
- 实施完成后需独立实施审查与用户验收；本测试计划/报告本身不构成验收或 Commit/Push 授权。

## 8. 未覆盖场景、风险与 UNKNOWN

- **未覆盖场景**：跨浏览器/真机移动端；超长生产动态文案；低端设备性能；深色/浅色人工视觉对比（计划作为验收人工项）；CSS 伪元素在测试载体的可见性可能受限制；极小视口上下均放不下气泡的 fallback；真实屏幕阅读器播报；视口 <80px 的 min/max-width 极端冲突。
- **风险**：测试载体（Chrome CDP/Vite）当前环境可用性 `UNKNOWN`；若无法启动，需先报告并选择替代授权方式；DOM 文本注入测试证明边界有限；视口 resize/媒体模拟依赖 CDP 能力。
- **UNKNOWN**：现有 `stage9_2*` 测试在当前环境能否直接复跑；精确目标宽高/行数需实测；测试新增文件最终路径与授权；`#fab-dock` 实际 rect 依页面 TOC 状态变化（测试仅断言不重叠，不做中心对齐）。

## 9. 变更记录

- V1（2026-12-24）：初始测试计划。
- V2（2026-12-24）：按独立设计审查 `DEL-037` 修订：`HIGH-01` 移除入口与 FAB 中心对齐断言，改为位置/避让不重叠断言；`HIGH-02` 增加菜单 padding token 合规断言；`MEDIUM-01` 静态检查覆盖两处 `68`；`MEDIUM-02` 改为常驻 live region 属性与文本更新断言并声明读屏证明边界；`MEDIUM-03` 补齐旧位置 clamp 夹具（含 `y`）、视觉副本触发步骤、窄视口 `100vw-32` 分支、菜单按钮焦点、下方空间不足未覆盖说明；`LOW-01` 修正单行高度与翻转阈值（`bubbleH > 64px`、≥3 行）；`LOW-02` 箭头 inset 20 与 1px 边框补偿；`LOW-03` 浮点测量/容差与异步过期处理说明。审查状态：待增量复核。
- V3（2026-12-24）：实施阶段按用户授权顺手处理 N-03/N-06/N-07：明确 TC-002 拖拽边界断言须在 resize/thrown 后执行（既有拖拽越界余量）；TC-003 增加中等本地文案 `width >= 150` 自动化断言并说明随机文案按实际渲染文案测量；TC-001 写明视觉副本具体触发条件与两次 pointerdown/up 序列（roam=true、feature flag、低强度、约 100–120ms 后测量）。审查状态：实施阶段测试澄清，随实施变更复核。
