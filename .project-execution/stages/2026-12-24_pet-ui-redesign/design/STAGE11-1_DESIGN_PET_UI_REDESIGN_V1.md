# STAGE11-1 Design：桌宠 UI 重设计方案 V2（修订）

## 首屏摘要（面向人）

- **一句话结论**：桌宠 UI 重设计方案 V2（修订）：桌宠视觉增至 64px，气泡改为自适应宽高并支持边界收拢与翻转，统一字号层级并优化菜单、设置、入口、焦点与动效。
- **当前状态**：已按独立设计审查 `DEL-037` 修订为 V2，待增量复核；**设计未批准、实施未授权**。
- **需要你做什么**：待增量复核结果后，决定是否批准本设计并授权实施；当前无需操作。
- **关键要点**：
  1. 以 64px 为统一尺寸源，同步阴影、Canvas、视觉副本、点击区、拖拽与物理边界；
  2. 气泡字号固定 13px，宽度随文案伸缩（最大 280px，窄屏为视口宽度减 32px），高度随行数增长；左右自动收拢、顶部空间不足翻到下方、箭头指向桌宠中心；
  3. 菜单 13px、设置说明 12px、入口按钮字号 13px（保持既有位置与避让，不强行对齐动态 FAB），焦点可见并尊重 `prefers-reduced-motion`；
  4. 不改变 Pet2D 渲染、AI 决策、业务事件、隐私白名单与后端接口。
- **未决问题 / 风险**：待增量复核确认修正项；极小视口上下均放不下气泡时按空间较大一侧显示（当前短句不触发）；实现与测试执行需另行授权。

> Deliverable ID：`DEL-035`（V2）
> Stage ID：`stage11-1` / Task ID：`TASK-001`
> 日期：2026-12-24
> 类型：`DESIGN`（事前设计）
> 状态声明：**设计尚未获用户批准，实施尚未授权。** 本文仅为设计方案；独立设计审查 `DEL-037` V1 结论为 `CONDITIONAL PASS`，本 V2 已按审查意见修订，待增量复核；审查通过不自动等于批准或授权。

## 1. 目标与预期效果

根据用户确认的方向（`DEC-20261224-008`），本次重设计 `frontend/src/components/pet/PetLayer.vue` 的 UI 表现，不改变桌宠行为逻辑：

1. **整体比例协调**：将桌宠主视觉从 44px 提升到 64px，并以统一尺寸 token 同步阴影、Canvas、视觉副本、点击区、拖拽/物理边界；气泡、菜单、设置、入口按钮形成 13px 正文 / 12px 辅助说明的一致字号层级。
2. **气泡动态自适应**：解除 44px 容器 shrink-to-fit 造成的 56px 固定窄条，使气泡宽度随文案长度自然伸缩（短句单行紧凑、长句扩展到最大宽度后换行），高度随行数自动增长；字号固定 13px（不随文案缩放，避免阅读跳动）。
3. **定位与边界健壮**：气泡在视口左右自动收拢、顶部空间不足时翻到桌宠下方、箭头始终指向桌宠中心；保留不拦截点击。
4. **界面细节优化**：菜单字号/行高/最大高度与滚动、设置说明可读性、入口按钮字号可读性（保持既有位置/避让逻辑，不强行对齐动态 FAB）、焦点可见性、气泡层叠与轻微动效（尊重 reduced-motion）。

预期效果：

- 当前最长本地文案（`我挪一下，不挡你聊天。`，约 11 字）从 56px 窄条变为约 170px 单行气泡，不再折成 3 字一行的竖条。
- 短文案（如 `喵——！`）为紧凑单行气泡；更长文案在 `280px`（窄屏 `viewport - 32px`）处换行，高度自适应。
- 桌宠存在感提升约 45%，但所有交互与行为、AI、业务事件、隐私边界、Pet2D 素材保持不变。

## 2. 非目标与不做事项

- 不修改 Pet2D 素材/渲染/动画引擎（`frontend/src/pet2d/`）。
- 不修改 AI 决策、行为策略、业务互动、UIWorld 采集、隐私白名单、路由与后端接口。
- 不修改桌宠动作时长、`GRAVITY`、拖拽/抛掷速度等物理参数。
- 不新增运行时依赖、不引入第三方 UI 库、不改 `package.json`/lockfile。
- 不做文案截断/滚动阅读、不做多气泡队列；若未来出现超长动态文案，另行设计。
- 不改 `frontend/src/pet2d/docs/` 等遗留文档，不迁移任何既有文档。
- 不执行 Git Commit/Push/部署（均需另行单独授权）。

## 3. 现状与根因（引用 `DEL-034`）

- `PetLayer.vue` 中桌宠 44×44（高 45.5）、阴影 24×5、视觉副本 44；气泡 11px、`min-width: 56px; max-width: 230px`、无显式宽度，绝对定位在 44px 的 `.pet` 内且 `left: 50%`；按 shrink-to-fit 会被压到 22px 可用宽、再由 `min-width: 56px` 锁定为 56px，内容宽约 38px（`PetLayer.vue:81-85, 2364-2458`）。
- 当前气泡左右定位依赖 `pos.x < 170` 固定阈值切换 `align-left/align-right`（`:955, 2441-2446`），且箭头固定居中；顶部无翻转逻辑，`.pet-layer { overflow: hidden }`（`:2357-2363`）会裁切越界气泡。
- `.pet` 未设 `z-index` 而 `.pet-visual-copy` 为 `z-index: var(--z-local-1)`（`:2364-2375, 2406-2414`）；`.pet:focus-visible` 无可见样式（`:2379-2381`）。
- 菜单 12px/最小宽 158px/无滚动（`:2461-2497`）；设置分组标题 12px、说明/备注 11px（`:2528-2557`）；入口按钮 12px、34px 高（`:2324-2345`）。

## 4. 设计原则

1. **单一尺寸源**：尺寸由 TS 常量 `PET_SIZE` 驱动并注入 CSS 变量 `--pet-size`，避免 TS 与 CSS 多处硬编码漂移。
2. **token 优先**：字号、间距、圆角、阴影、动效、层级优先使用 `frontend/src/styles/tokens/*` 现有 token；仅引入必要的桌宠局部 CSS 变量（尺寸/偏移）。
3. **布局与行为解耦**：气泡自适应与边界收敛只影响 UI 几何；不进入拖拽、物理、AI、行为状态机，不改变既有事件处理与持久化 key。
4. **纯计算、无额外观察器**：气泡尺寸仅在文案变化/窗口缩放时测量，位置偏移在现有位置更新路径中做纯算术计算，不新增 rAF/timer/ResizeObserver 循环。
5. **降级与可访问性**：`prefers-reduced-motion` 下关闭气泡动效；保留键盘操作并补焦点可见样式。

## 5. 详细设计

### 5.1 比例系统与单一尺寸源

**TS 常量（`PetLayer.vue` 顶部）**：

- 新增 `const PET_SIZE = 64`；`const PET_W = PET_SIZE`、`const PET_H = PET_SIZE`（替代 `44`/`45.5`）。
- `EDGE_PAD = 10`、`TOP_SAFE = 84`、`GRAVITY = 2400` 保持不变。
- 视觉副本尺寸复用 `PET_SIZE`。
- 气泡/边界常量：`SPEECH_VIEW_MARGIN = 12`、`SPEECH_GAP = 8`（与 CSS `--sp-2` 一致）、`SPEECH_ARROW_INSET = 20`（圆角 14px + 旋转后 8×8 箭头半对角线约 6px，确保箭头几何不进入圆角区）。
- 视觉副本定位：初始位置与动画帧两处（`PetLayer.vue:1605-1606` 与 `:1625-1626`）统一将 `68` 改为 `PET_SIZE + 24`（建议提取 `visualCopyMaxX()` 公共函数或常量）：`x: clamp(pos.x + PET_W + 8, 4, Math.max(4, window.innerWidth - PET_SIZE - 24))`，动画帧使用同一上界；`y` 继续使用 `PET_H`。保持右侧安全留白 24px 语义，避免 64px 副本右缘退化为 4px。

**CSS 变量与尺寸**：

- 在 `.pet-host` 根元素绑定内联变量：`:style="{ '--pet-size': PET_SIZE + 'px' }"`（`PetLayer.vue:2060`）。
- `.pet`：`width: var(--pet-size); height: var(--pet-size); z-index: var(--z-local-2);`（置于视觉副本之上；不改变 `--z-pet` 890 层级，仍低于 FAB dock 898）。
- `.pet-shadow`：`width: calc(var(--pet-size) * 0.5)`（32px）；`height: 6px`；`bottom: var(--sp-1)`；拖拽/抛掷时的 `.85` 缩放与透明度保持。
- `.pet-canvas` / `.pet-visual-copy` / `.pet-visual-copy-canvas`：`width/height: var(--pet-size)`；`Pet2D` 两处 `:size="PET_SIZE"`（`:2100, 2124`）。
- JS 边界与交互自动基于 `PET_W/PET_H` 生效：`bounds()`（`:485-492`）、拖拽 clamp（`:1314-1315`）、障碍物/安全目标计算（`:606-633, 861-918`）、视觉副本位置（`:1605-1606`、`:1625-1626`）。
- 已保存位置（`wb-pet-position`）无需迁移或改 key：`restorePosition()` 内联按 `bounds()` 执行 `clamp(saved.x/y)`（`PetLayer.vue:563-581`），首次加载即按新尺寸收敛；`onWindowResize` 复用既有 `clampPosition()`（`:1780-1787`）。
- 不做响应式桌宠缩放（保持 64px 常量，避免 CSS/JS 尺寸不一致）；窄屏由气泡 `max-width` 约束保证不溢出。

**预期尺寸表**：

| 元素 | 当前 | 调整后 | 依据 |
|---|---|---|---|
| 桌宠 | 44×44（高 45.5） | 64×64 | 13px 正文基准下更协调，约 1.45× |
| 阴影 | 24×5 | 32×6 | 0.5× 桌宠宽，保持原有比例感 |
| 气泡文案 | 11px / lh 1.6 | 13px / lh 1.6 | `--fs-3`、`--lh-base` |
| 气泡盒 | min 56 / max 230（实际约 56） | `width: max-content`；min 48；max `min(280px, calc(100vw - 32px))`；padding 8×12；radius 14 | 动画/边界见 5.2 |
| 菜单 | 12px / min 158 / 项 padding 4×8 | 13px / min 172 / 项 padding 4×8（`var(--sp-1) var(--sp-2)`，符合 UI token 门禁）、min-height 30、max-height `calc(100vh - 16px)` + 纵向滚动 | 见 5.3 |
| 设置说明 | 分组标题 12 / 说明与备注 11 | 标题 13 / 说明与备注 12 | `--fs-3` / `--fs-2` |
| 入口按钮 | 34 高 / 12px | 34 高 / 13px，位置保持 `bottom: var(--sp-4)` 与既有 right 偏移；不对齐动态 FAB | FAB 实际位于 `.d-shell #fab-dock`（`right:18px; bottom:38px`）且随 TOC 叠放变化，无法用固定像素对齐 |

### 5.2 气泡动态自适应

#### 5.2.1 样式契约

`.pet-speech` 目标样式（保留 `pointer-events: none`、`z-index: var(--z-local-3)`）：

- 定位：`position: absolute; left: 50%; bottom: calc(100% + var(--sp-2));`（gap 8px，与 `SPEECH_GAP` 一致）；`transform: translateX(calc(-50% + var(--pet-speech-shift-x, 0px)))`。
- 尺寸：`width: max-content; min-width: 48px; max-width: min(280px, calc(100vw - 32px)); height: auto;`（显式 `width: max-content` 解除 shrink-to-fit 对 44px 包含块的依赖；超过 max-width 后浏览器正常换行）。
- 排版：`padding: var(--sp-2) var(--sp-3)`（8px 12px）；`font-size: var(--fs-3)`（13px）；`line-height: var(--lh-base)`（1.6）；`white-space: normal; overflow-wrap: anywhere; word-break: normal; line-break: strict; text-align: left;`（不缩字号、不 `break-all`；仅长连续 token 在必要时断开）。
- 外观：`border: 1px solid var(--c-border); border-radius: var(--r-xl)`（14px）；`background: var(--c-bg-raised); color: var(--c-text); box-shadow: var(--sh-card);`。
- 箭头 `::after`：8×8px，`left: var(--pet-speech-arrow-x, 50%); bottom: -5px; transform: translateX(-50%) rotate(45deg); border-right: 1px solid var(--c-border); border-bottom: 1px solid var(--c-border); background: var(--c-bg-raised);`。
- 翻转态 `.pet-speech.is-below`：`bottom: auto; top: calc(100% + var(--sp-2));`；其 `::after` 改为 `top: -5px; bottom: auto; border-right: none; border-bottom: none; border-left: 1px solid var(--c-border); border-top: 1px solid var(--c-border);`。
- 移除 `.pet-speech.align-left` / `.align-right` 以及 `showSpeech` 中 `cls` 字段；`speech` 状态简化为 `{ text: string } | null`（不改变 `showSpeech/hideSpeech` 签名与计时行为 `ms` 默认 3200）。
- 入场动效：`animation: pet-speech-fade var(--dur-fast) var(--ease-out)`（仅对 `opacity: 0 → 1`；不改 transform，避免与定位偏移冲突）；`prefers-reduced-motion: reduce` 下 `animation: none`。

**尺寸预期（按 13px 字号、1.6 行高、8/12 padding 估算；实际以浏览器实测为准）**：

| 文案长度 | 预期气泡内容宽（CSS 估算） | 预期行数 |
|---|---|---|
| 1–2 字（如 `喵——！`） | 约 13–26px + padding/border = 39–52px，受 min 48 托底 | 1 行 |
| 4–8 字 | 约 52–104 + 26 = 78–130px | 1 行 |
| 当前最长约 11 字 | 约 143 + 26 ≈ 169px | 1 行 |
| 约 20 字 | 达到 max 280px（内容 254px）后折行 | 2 行 |
| 更长文案 | 宽 280px（窄屏按 `100vw - 32px`） | 2–3+ 行，高度自动增长 |

#### 5.2.2 定位与翻转算法

新增响应式状态与函数（命名示意，实现可等价）：

```ts
const speechLayout = ref({ shiftX: 0, arrowX: 0, below: false })
const speechMetrics = { width: 0, height: 0 }
```

- **测量**：`showSpeech` 更新 `speech` 后 `await nextTick()`，读取气泡元素 `getBoundingClientRect()` 的浮点 `width/height`（或测量后 `Math.ceil`）缓存到 `speechMetrics`，调用 `updateSpeechLayout()`；异步回调内校验当前 `speech.value` 仍为对应文案（避免被 `hideSpeech`/新文案覆盖的过期回调）；每次 `showSpeech` 前先重置 `speechLayout`；窗口 `resize` 时先执行现有 `clampPosition()` 再清空/重测并重算。
- **计算**（输入：`pos.x/pos.y`、`PET_W/PET_H`、缓存的 `bubbleW/bubbleH`、`window.innerWidth/innerHeight`，常量 `M=SPEECH_VIEW_MARGIN=12`、`G=SPEECH_GAP=8`、`ARROW=SPEECH_ARROW_INSET=20`）：
  1. `centerX = pos.x + PET_W / 2`；`petTop = pos.y`；`petBottom = pos.y + PET_H`。
  2. 水平：`idealLeft = centerX - bubbleW / 2`；`clampedLeft = clamp(idealLeft, M, Math.max(M, innerWidth - M - bubbleW))`；`shiftX = clampedLeft - idealLeft`；`arrowX = clamp(centerX - clampedLeft - 1, ARROW, Math.max(ARROW, bubbleW - 2 - ARROW))`（`-1` 补偿 1px 边框/padding-box 偏移，`-2` 为左右边框；箭头中心与桌宠中心误差 ≤1px）。
  3. 垂直：`needAbove = bubbleH + G + M`；`spaceAbove = pos.y`；`spaceBelow = innerHeight - petBottom`；优先 `below = false`；若 `spaceAbove < needAbove` 则：当 `spaceBelow >= needAbove` 或 `spaceBelow > spaceAbove` 时 `below = true`；其余保持 `above`。
  4. 将 `shiftX` / `arrowX` 写入气泡元素 style（或模板绑定 CSS 变量 `--pet-speech-shift-x` / `--pet-speech-arrow-x`）并切换 `.is-below`。
- **更新时机**：
  - 文案变化（`showSpeech`）→ 重测 + 重算；
  - 窗口 `resize` → 重测 + 重算；
  - 桌宠位置变化（漫游、拖拽 `pointermove`、抛掷动画、世界移动）→ 统一在 `applyTransform()` 内用缓存尺寸做纯算术重算（`applyTransform` 作为所有位置写入的唯一后置点；核对 `onPointerUp` `:1348` 直接赋 `pos.y` 的分支，需补调用 `applyTransform()` 或由既有 loop 随后若已走 `applyTransform` 则保持同步），不每帧 `getBoundingClientRect`，避免强制回流；
  - 气泡消失/卸载后无副作用（无需清理额外监听，复用既有 `resize` 监听与清理）。
- **边界语义**：气泡左上/右上与视口至少保留 12px；翻到下方时箭头朝上指向桌宠；箭头中心 inset 20px（覆盖圆角 14px + 旋转 45° 的 8×8 箭头半对角线约 6px），箭头几何不进入圆角区。若视口极小且两侧都放不下完整气泡：选择空间较大一侧；不做文本截断/滚动（当前所有文案均为短句，属于已知边界，见 §9）。
- **层叠**：`.pet { z-index: var(--z-local-2) }` 高于 `.pet-visual-copy`（`--z-local-1`），确保气泡不被视觉副本遮挡；`.pet-layer`（`z-pet: 890`）与 `.pet-menu`（`z-context-menu: 3000`）层级不变。

#### 5.2.3 可访问性与交互

- 视觉气泡保持纯展示（`.pet-speech` 增加 `aria-hidden="true"`、`pointer-events: none`）；在 `.pet-host` 中常驻一个视觉隐藏的 live region（`.pet-live-region`，`role="status" aria-live="polite" aria-atomic="true"`，样式视觉隐藏不占布局），`showSpeech` 更新其文本、`hideSpeech`/超时清空；避免 `v-if` 动态新建节点导致播报不可靠。布局与点击/拖拽/双击/右键命中不变。
- `.pet:focus-visible` 增加可见焦点：`outline: 2px solid var(--c-focus-ring); outline-offset: 4px; border-radius: var(--r-xl);`（替代原 `outline: none` 无替代样式；`--c-focus-ring` 契约见 `tokens/contract.css:37`，具体值定义于主题文件（如 `themes/slate/light.css:40`））。
- `prefers-reduced-motion` 块补充 `.pet-speech { animation: none; }`。

### 5.3 菜单、设置、入口及其他细节

- **右键菜单**（`.pet-menu` / `.pet-menu button`，`:2461-2497`）：
  - `.pet-menu`：`min-width: 172px; max-height: calc(100vh - 16px); overflow-y: auto; overscroll-behavior: contain;` 其余边框/圆角/背景/阴影/`z-index` 不变。
  - `.pet-menu button`：`font-size: var(--fs-3)`（13px）；`padding: var(--sp-1) var(--sp-2)`（4px 8px，符合 `check-ui-tokens` 间距门禁，禁止裸 px）；`min-height: 30px; line-height: 1.4;`；保持 hover 背景与 `.is-danger` 颜色。
  - 增加 `.pet-menu button:focus-visible { outline: none; box-shadow: var(--sh-focus); }`，键盘导航可见。
  - `openMenu` 现有 `nextTick` 基于实测 rect 的 8px 视口 clamp（`:1381-1395`）保留；`max-height` 防止超长菜单超出视口。
- **设置弹窗**（`.pet-settings*`，`:2500-2557`）：
  - `.pet-settings-group-title`：`font-size: var(--fs-3)`（13px）。
  - `.pet-settings-group-note`、`.pet-note`：`font-size: var(--fs-2)`（12px），`line-height` 保持 `--lh-base`。
  - 保留 420px 弹窗宽度、现有行/分组结构与控件；不改变任何开关/选项/文案语义。
- **入口按钮**（`.pet-launcher`，`:2324-2345`）：
  - `font-size: var(--fs-3)`（13px）；`height: var(--ctl-md)`（34px）不变；位置保持 `bottom: var(--sp-4)`（16px）与既有右侧避让偏移 `calc(var(--sp-4) + var(--sp-7) + var(--sp-3))` 不变；现有 hover/focus 样式保留。
  - 不再设计“与 AI FAB 垂直居中对齐”：桌面 `.d-shell #fab-dock` 为 `right:18px; bottom:38px`（基础 `.fab-dock` 为 `right:20px; bottom:20px`），且 AI 条目（`order:10`）在 TOC 条目（`order:20`）上方堆叠，FAB 位置随页面内容动态变化；现有 `.pet-launcher` 水平偏移已避开 dock，保持即可。实施时同步修正 `PetLayer.vue:2326` 过时注释。
- **z-index/层级**：仅增加 `.pet` 的 `z-index: var(--z-local-2)`；不改 `--z-pet` 与 `--z-context-menu` 全局层级表。

### 5.4 错误处理、并发、一致性、持久化与恢复

- 本方案不涉及网络、数据库、异步共享状态或并发写入；仅前端本地 UI 计算与 CSS。
- **一致性**：`PET_SIZE` 单一来源驱动 TS 几何与 CSS 变量；删除 44/45.5 与两处 `68`（`PetLayer.vue:1605`、`:1625`）等重复硬编码；视觉副本、阴影、拖拽边界与碰撞避让随 `PET_W/PET_H` 自动一致。
- **持久化兼容**：不改 `wb-pet-settings` / `wb-pet-position` key 与格式（version 1）；既有保存坐标在 `restorePosition()` 内按新 `bounds()` clamp，无需数据迁移。
- **异常/边界**：测量失败（元素不存在/尺寸 0）时使用安全默认值（`shiftX=0, arrowX=bubbleW/2, below=false`），不抛错；窗口缩放、隐藏页面、路由切换沿用既有生命周期与清理，不新增监听泄漏。
- **恢复**：纯样式/几何改动；回滚即恢复原 `PetLayer.vue` 实现（见 §8）。

## 6. 测试设计摘要（详版 `DEL-036`）

| 需求/不变量 | 测试目标 | 场景与预期 | 证据要求 |
|---|---|---|---|
| 比例协调、单一尺寸源 | 桌宠几何与边界随 64px 一致 | 渲染后 `.pet`/canvas/visual-copy 均为 64；窗口 resize/拖拽/抛掷后仍在 bounds 内且无重叠错位 | 真实浏览器实测 rect 与断言；源码静态核对无 44px 残留 |
| 气泡解除固定窄条 | 短/中/长文案宽度自适应 | 短文案单行紧凑；约 11 字单行（宽约 160–180px，>56px 且 <280）；长文案（测试注入≥40 字）宽度=280（或视口 clamp）且高度增加、不出现窄竖条 | 同一页面对比多个文案的 `getBoundingClientRect()` 宽高；断言 `width > 56`、`<= maxWidth`、行数/高度增长 |
| 气泡不越界 | 左右边界收拢与顶部翻转 | 桌宠位于视口左/右边缘时气泡 rect 均在 `[12, innerWidth-12]`；桌宠靠近顶部时 `.is-below` 生效且气泡在下方、箭头朝上；箭头 x 与桌宠中心对齐（误差≤1px 或符合圆角约束） | 浏览器设置/读取 `wb-pet-position` 或拖拽至边界后读取 rect 与 computed style/类名 |
| 可读性与界面细节 | 菜单/设置/入口字号与滚动 | 菜单项 computed `font-size: 13px`、`min-width >= 172px`、padding 4×8；矮视口下菜单高度不超过 `100vh-16px` 且可滚动；设置说明 12px、标题 13px；入口 13px 且保持原 bottom/right 避让（不与 `#fab-dock` 重叠，不要求中心对齐） | DOM/computed style 断言 |
| 可访问性与 reduced-motion | 焦点可见、状态播报、动效禁用 | 键盘 Tab 聚焦 `.pet` 时 `outline-style !== none`/offset 存在；常驻 `.pet-live-region` 含 `role=status`/`aria-live=polite` 且文本随 `showSpeech` 更新；`.pet-speech` 为 `aria-hidden`；`prefers-reduced-motion` 下气泡 `animation-name: none` | 浏览器 computed style/属性/DOM 文本断言（属性断言不等同实际读屏播报） |
| 交互与回归保护 | 不破坏点击/拖拽/菜单/静音/AI/行为 | `.pet` 点击、双击、拖拽、右键菜单、滚动/视觉副本/设置开关行为与既有测试一致；`.pet-speech`、`.pet-visual-copy` 仍 `pointer-events: none`；既有 stage9_2 系列 UI 测试选择器仍存在 | 既有测试脚本 + 新增气泡几何断言；记录实际命令/结果/未覆盖项 |

- **测试资产约束**：以新增/扩展前端 UI 测试为主，保留既有 `frontend/tests/pet/stage9_2*` 资产与选择器；不删除、不合并、不弱化既有测试；如现有测试仅能在特定浏览器载体运行，需在实施阶段先验证可运行方式并在测试报告如实记录 `UNKNOWN/NOT COVERED`，不得编造结果。
- **验证命令（实施授权后）**：`cd frontend && npm run build`（含 `check-ui-tokens`、`vue-tsc --noEmit`、`vite build`）；实际 UI 测试命令以实施阶段环境核实为准；更新 `CHANGELOG.md` `[Unreleased]` 条目。
- **证明边界**：自动化断言可证明尺寸、边界、类名、computed style 与交互回归；视觉美观/比例舒适度仍需人工截图验收；上述估算宽高需以实测为准；常驻 live region 的 DOM/属性断言不等同于真实屏幕阅读器播报。

**验收标准（用户验收条件）**：

- 代码改动限定在授权文件范围，`npm run build`（含 token 门禁与类型检查）通过；
- `DEL-036` 中 `TC-001`～`TC-009` 均有真实执行证据与状态，核心不变量 `INV-001`～`INV-004` 通过真实浏览器验证；
- 视口 1280×800 左右下：短文案单行紧凑、当前最长本地文案单行不窄于约 160px、长文案在最大宽度内换行且不溢出；左右边缘收拢、顶部翻转与箭头指向正常；
- 视觉验收确认 64px 桌宠、气泡、菜单、设置比例协调且未遮挡关键操作；人工确认后由用户记录验收决定。

## 7. 实施边界与建议步骤（待批准后）

- 允许修改范围（建议）：
  - `frontend/src/components/pet/PetLayer.vue`
  - 对应桌宠 UI 测试资产（优先在既有桌宠 UI 测试目录新增或扩展用例；不删除/弱化既有测试；若新增独立测试文件需符合项目测试命名与治理约定）
  - `CHANGELOG.md`（`[Unreleased]` 条目）
  - `.project-execution/stages/2026-12-24_pet-ui-redesign/` 下实施/测试/审查/验收/基线产物及 Manifest
- 建议实施步骤：
  1. 建立新任务授权（`TA-002` 或等价记录），明确上述文件与 `L2-PROD`/`L2-TEST`/`L2-TEST-EXEC`/`L2-DOC` 范围；确认未授权范围。
  2. 修改 `PetLayer.vue`（§5.1→§5.3），同步删除旧对齐类/硬编码尺寸。
  3. 补充 UI 测试与运行验证（§6），记录真实命令/输出/环境。
  4. 更新 `CHANGELOG.md`，写实施报告与测试报告。
  5. 独立实施审查 → 用户验收；Commit/Push/部署另行授权。
- 不在实施范围：`frontend/src/pet2d/**`、后端代码、`package.json`、配置、遗留文档、其他页面样式与 token 文件（除非独立审查/用户批准变更范围）。

## 8. 风险与回滚方案

| 风险 | 影响 | 缓解 |
|---|---|---|
| CSS `width: max-content` 在极端长无空格字符串下换行行为 | 气泡可能超出/折行不美观 | `max-width` + `overflow-wrap: anywhere` + 测试注入长文案验证；实测校准 |
| 每帧位置更新更新气泡 CSS 变量导致性能下降 | 动画卡顿 | 仅缓存尺寸纯算术，不读布局；位置变化频繁时可用既有 rAF 节流；实测检查 |
| 64px 桌宠在窄屏/遮挡 FAB/其他页面 | 局部遮挡或视觉突兀 | 保持 `EDGE_PAD/TOP_SAFE`、保留障碍物避让（`refreshObstacles`）与 `z-pet` 层级；需要时单 token 调整并可回滚 |
| 既有 UI 测试依赖旧尺寸/文案位置 | 测试失败或回归 | 不删除/弱化测试；先运行既有测试记录基线；必要时在授权内更新断言并说明意图 |
| 气泡测量时机与 Vue 更新不同步 | 首帧位置闪动/箭头错位 | `nextTick` 后测量并立即布局；测量失败回退默认值；隐藏时清理状态 |
| 用户不接受 64px 视觉大小 | 需调整比例 | 单一 `PET_SIZE`/`--pet-size` 可快速改为 56px 并重跑测试（属设计变更，需重新确认） |

**回滚**：本次仅涉及 `PetLayer.vue` 与配套测试/文档；保留旧实现 diff 记录，若验收不通过可 `git checkout -- frontend/src/components/pet/PetLayer.vue`（需用户明确授权回退操作；未授权前不执行）并同步回退新增测试/CHANGELOG 条目，恢复 `BASELINE-STAGE10-1-V1` 行为不变。

## 9. 未决问题与 UNKNOWN

1. 设计尚未获用户批准；实施尚未授权；后续需要新任务授权记录覆盖允许文件与操作层级。
2. 精确渲染宽度/行高/圆角视觉舒适度需实施阶段以真实浏览器实测校准；设计数值为基于现有 token 与字号的可验证目标。
3. 气泡在极小视口且上下都放不下时的最终表现（当前选择空间较大一侧，不截断）是否可接受，待设计审查/用户确认；当前文案均为短句，正常视口不触发。
4. 测试载体在当前环境的可运行性 `UNKNOWN`，实施阶段先验证。
5. 是否需要在实施后补充深色/浅色主题截图对比：建议需要，由用户验收时确认。

## 10. 需要 Reviewer 重点审查的风险

- 依据 `DEL-034` 对 `PetLayer.vue` 行号/几何/样式的引用是否与源码一致；根因结论是否被现有代码证据支持。
- 5.2 的水平/垂直定位公式（`shiftX`、`arrowX`、翻转条件与圆角约束）是否在左右边缘/顶部/窄屏都成立，是否有坐标符号错误。
- 是否遗漏需要同步的硬编码尺寸、视觉副本定位、拖拽/障碍物/持久化恢复逻辑或层叠关系。
- 测试计划是否覆盖关键不变量与边界，断言是否可执行、是否避免“注释超出断言”虚假证明；是否明确未覆盖项与证明边界。
- 范围是否限定在 `PetLayer.vue` 与配套测试/文档，是否可能回归既有交互/测试资产；是否满足设计模板的完整性字段。

## 11. 变更记录

- V1（2026-12-24）：初始设计，基于用户确认方向（`DEC-20261224-008`）与 `DEL-034` 现状调查。
- V2（2026-12-24）：按独立设计审查 `DEL-037` 修订：`HIGH-01` 删除与动态 FAB 对齐的既有错误前提，保持入口按钮原位置/避让并修正相关事实；`HIGH-02` 菜单项 padding 改为 `var(--sp-1) var(--sp-2)` 以符合 UI token 门禁；`MEDIUM-01` 纳入视觉副本第二处 `68`；`MEDIUM-02` 改为常驻 live region + 视觉气泡 `aria-hidden`；`LOW-02` 箭头 inset 调整为 20 并补偿 1px 边框偏移；`LOW-03` 改用 `getBoundingClientRect` 浮点测量并处理异步过期回调/resize 顺序；`LOW-04` 明确 `applyTransform()` 单一位置后置点、修正 `restorePosition` 与 token 引用；补充验收标准。审查状态：待增量复核。
