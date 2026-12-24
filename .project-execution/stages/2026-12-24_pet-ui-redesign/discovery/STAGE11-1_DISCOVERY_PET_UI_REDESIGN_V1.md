# STAGE11-1 Discovery：桌宠 UI 当前实现现状调查

## 首屏摘要（面向人）

- **一句话结论**：现状调查确认两个核心根因：气泡固定窄条来自容器尺寸限制，桌宠尺寸常量分散在多处导致比例与交互边界难以同步。
- **当前状态**：只读调查已完成（`DEL-034 桌宠 UI 现状调查`），作为设计输入。
- **需要你做什么**：无需操作。
- **关键要点**：
  1. `PetLayer.vue` 单组件承载桌宠 UI，桌宠尺寸、阴影、Canvas、点击区、拖拽/物理边界各自使用常量；
  2. 现有气泡容器限制使最长本地文案被折成每行约 3 字的竖条；
  3. 本次只调整 UI 表现与比例，不改行为逻辑、Pet2D 渲染引擎、AI 与隐私边界；
  4. 既有测试资产仅盘点未执行。
- **未决问题 / 风险**：具体设计数值与测试基线以设计/实施阶段为准。

> Deliverable ID：`DEL-034`（V2）
> Stage ID：`stage11-1` / Task ID：`TASK-001`
> 日期：2026-12-24
> 类型：`DISCOVERY`（只读现状调查）
> 范围：`frontend/src/components/pet/PetLayer.vue`、相关设计 token 与现有测试资产清单

## 1. 调查范围与基线

- 项目：`/data/workspace/workbench`
- 分支/HEAD：`main` / `c21033c`（`docs(governance): record no-remediation decision`）
- 基线工作树状态：干净（本阶段治理产物创建前）
- 只读核对文件：
  - `frontend/src/components/pet/PetLayer.vue`（2567 行，唯一桌宠 UI 组件）
  - `frontend/src/styles/tokens/scales.css`、`layout.css`、`components.css`
  - `frontend/src/styles/style.css`
  - `frontend/package.json`
  - `frontend/tests/pet/stage9_2*` 测试文件清单（仅盘点，未执行）
- 未读取 `.env`、密钥或凭据；未修改业务代码/测试/配置/遗留文档。

## 2. 当前实现事实

### 2.1 组件结构与尺寸常量

| 项 | 当前实现 | 证据 |
|---|---|---|
| 桌宠尺寸常量 | `PET_W = 44`、`PET_H = 45.5`；`EDGE_PAD = 10`、`TOP_SAFE = 84`、`GRAVITY = 2400` | `PetLayer.vue:81-85` |
| 主 Canvas | `Pet2D :size="44"` | `PetLayer.vue:2097-2111` |
| 视觉副本 Canvas | `Pet2D :size="44"` | `PetLayer.vue:2122-2132` |
| `.pet` 容器 | `width: 44px; height: 45.5px` | `PetLayer.vue:2364-2375` |
| `.pet-shadow` | `24×5px`，`bottom: var(--sp-1)`（4px） | `PetLayer.vue:2382-2393` |
| `.pet-canvas` | `44×44px` | `PetLayer.vue:2399-2405` |
| `.pet-visual-copy` / Canvas | `44×44px` | `PetLayer.vue:2406-2420` |
| 边界 clamp | `maxX = innerWidth - PET_W - EDGE_PAD`；`maxY = innerHeight - PET_H - EDGE_PAD` | `PetLayer.vue:487-490` |
| 拖拽边界 | 横向 `-20 .. innerWidth - PET_W + 20`；纵向 `12 .. innerHeight - PET_H + 10` | `PetLayer.vue:1314-1315` |
| 视觉副本位置 | `x: clamp(pos.x + PET_W + 8, 4, max(4, innerWidth - 68))`；`y` 使用 `PET_H`；初始位置与动画帧两处均硬编码 `68` | `PetLayer.vue:1605-1606`、`:1625-1626` |

### 2.2 气泡实现与问题根因

当前模板：`<div v-if="speech" class="pet-speech" :class="speech.cls">{{ speech.text }}</div>`，位于 `.pet` 容器内（`PetLayer.vue:2112`）。

当前样式（`PetLayer.vue:2423-2458`）：

| 属性 | 当前值 |
|---|---|
| 定位 | `position: absolute; left: 50%; bottom: calc(100% - 2px); transform: translateX(-50%)` |
| 尺寸 | `min-width: 56px; max-width: 230px`，无显式 `width` / `height` |
| 排版 | `font-size: var(--fs-1)`（11px）、`line-height: var(--lh-base)`（1.6）、`padding: var(--sp-1) var(--sp-2)`（4px 8px） |
| 外观 | `border: 1px solid var(--c-border)`、`border-radius: var(--r-lg)`（10px）、`background: var(--c-bg-raised)`、`box-shadow: var(--sh-card)` |
| 箭头 | `::after` 8×8px，`left: 50%; bottom: -5px`，`translateX(-50%) rotate(45deg)` |
| 对齐类 | `.align-left { transform: translateX(-14%) }`、`.align-right { transform: translateX(-86%) }`（`PetLayer.vue:2441-2446`） |

`showSpeech`（`PetLayer.vue:953-967`）：

- 仅按固定阈值计算对齐类：`pos.x < 170` → `align-left`；`pos.x > innerWidth - PET_W - 170` → `align-right`；否则空类。
- 未测量气泡实际宽高，未处理视口上下空间或顶部翻转。
- 所有气泡文案来自组件内固定本地文案（`TOUCH_LINES`、`LAND_LINES`、`WAKE_LINES`、`['喵——！']`、`['喵！好开心～', ...]`、`'我挪一下，不挡你聊天。'`）；当前最长约 11 个汉字；未发现 AI 或业务层可传入任意长文案的路径（`executePetIntent` 不传 `say`，`playAction` 的 `say` 仅由本地调用提供）。

**根因判断（基于 CSS 约束推导，需在实现阶段用真实浏览器验证）**：

1. 全局 `* { box-sizing: border-box; margin: 0; padding: 0; }`（`frontend/src/styles/style.css:1-4`）。
2. `.pet-speech` 是 `width: auto` 的绝对定位元素，包含块为宽度 44px 的 `.pet`；`left: 50%` 占去 22px，剩余可用宽度约 22px。
3. 按 CSS shrink-to-fit 规则，使用宽度先被可用宽度限制，随后 `min-width: 56px` 生效；因此气泡实际宽度被锁定在约 56px（border-box）。
4. 扣除左右 padding 16px 与边框 2px，内容宽约 38px；11px 汉字每行约 3 个字符，长文案被折成很窄的竖条；`max-width: 230px` 在正常换行路径下基本无法达到。
5. 气泡没有显式高度，本来会随行数增长，但由于宽度被压到 56px，表现为“窄而高”的固定窄条。

### 2.3 其他界面细节问题

| 问题 | 证据 |
|---|---|
| 左右对齐依赖 `170px` 固定阈值与百分比平移，不基于气泡实际宽度；气泡变宽后边缘可能溢出或被 `.pet-layer { overflow: hidden }` 裁切 | `PetLayer.vue:955`、`:2441-2446`、`:2357-2363` |
| 宠物 `minY = TOP_SAFE(84)`，气泡位于上方且高度随文案增长，靠近顶部时可能被视口裁切；无“空间不足翻到下方”逻辑 | `PetLayer.vue:84`、`:487-490`、`:2423-2427` |
| 箭头固定 `left: 50%`，应用 `align-left/right` 平移后不再指向桌宠中心 | `PetLayer.vue:2447-2458` |
| `.pet` 通过 `will-change: transform` 形成层叠上下文且未设 `z-index`；`.pet-visual-copy` 为后置兄弟节点且 `z-index: var(--z-local-1)`，视觉副本可能绘制在主桌宠（含气泡）之上 | `PetLayer.vue:2364-2375`、`:2406-2414` |
| `.pet:focus-visible { outline: none }` 移除了键盘焦点指示且无替代样式 | `PetLayer.vue:2379-2381` |
| 菜单 `min-width: 158px`、字号 `--fs-2`（12px）、按钮内边距 4px 8px；无最大高度/内部滚动 | `PetLayer.vue:2461-2497` |
| 设置弹窗说明文字（`.pet-settings-group-note`、`.pet-note`）使用 `--fs-1`（11px），分组标题 `--fs-2`（12px），低于设计系统 13px 正文基准 | `PetLayer.vue:2528-2557` |
| 入口按钮字号 `--fs-2`（12px）、高度 `--ctl-md`（34px）、`bottom: var(--sp-4)`（16px）；`PetLayer.vue:2326` 注释称 AI FAB 为“38px + 16px 边距”，但实际桌面 `#fab-dock` 为 `.fab-dock { right:20px; bottom:20px }`（基础）与 `.d-shell #fab-dock { right:18px; bottom:38px }`（桌面）；AI FAB 为 38×38，且 AI 条目（`order:10`）在目录条目（`order:20`）上方堆叠，位置随 TOC 动态变化，不能据此用固定 `bottom` 与 FAB 中心对齐 | `PetLayer.vue:2324-2345`、`:2326`；`frontend/src/layouts/DefaultLayout.vue:276,420-430`；`frontend/src/styles/desktop.css:907`；`frontend/src/components/ai/AiChat.vue:428,469-471`；`frontend/src/components/markdown/MarkdownToc.vue:145,149-150` |
| 尺寸在 TS 常量与多处 CSS 中重复硬编码（44/45.5），修改易遗漏 | `PetLayer.vue:81-82`、`:2100`、`:2124`、`:2368-2369`、`:2402-2403`、`:2408-2409`、`:2417-2418` |
| 气泡/菜单仅使用 `--sh-card`、`--sh-popover` 等现有 token；无入场动效；reduced-motion 仅覆盖 canvas/shadow/launcher | `PetLayer.vue:2437`、`:2469`、`:2559-2566` |

## 3. 相关设计 token（只读事实）

| Token | 值 | 来源 |
|---|---|---|
| `--sp-1` / `--sp-2` / `--sp-3` / `--sp-4` | 4 / 8 / 12 / 16px | `frontend/src/styles/tokens/scales.css:11-14` |
| `--r-sm` / `--r-md` / `--r-lg` / `--r-xl` | 6 / 8 / 10 / 14px | `tokens/scales.css:21-24` |
| `--fs-1` / `--fs-2` / `--fs-3` / `--fs-4` | 11 / 12 / 13 / 14px | `tokens/scales.css:32-35` |
| `--lh-base` | 1.6 | `tokens/scales.css:43` |
| `--ctl-md` | 34px | `tokens/layout.css:15` |
| `--z-pet` / `--z-context-menu` | 890 / 3000 | `tokens/scales.css:67`、`:70` |
| `--sh-card` / `--sh-popover` / `--sh-focus` | 已定义 | `tokens/components.css`（`--sh-popover` 第 10 行）及 `tokens/scales.css:54` |
| `--z-local-1` / `--z-local-3` | 1 / 3 | `tokens/components.css:70`、`:72` |

## 4. 既有测试与构建资产（仅盘点，未执行）

- `frontend/package.json` 脚本：
  - `check:ui`: `node scripts/check-ui-tokens.mjs`
  - `build`: `node scripts/check-ui-tokens.mjs && vue-tsc --noEmit && vite build`
- 桌宠 UI 测试脚本文件：
  - `frontend/tests/pet/stage9_2/test_stage9_2_ui.py`、`run_stage9_2_core_test.py`、`stage9_2_core_test.js`
  - `frontend/tests/pet/stage9_2_r4/test_stage9_2_r4_ui.py`、`run_stage9_2_r4_core_test.py`、`stage9_2_r4_core_test.js`
- 既有测试依赖选择器 `.pet`、`.pet-layer`、`.pet-launcher`、`.pet-menu`、`.pet-menu button`（如 `stage9_2/test_stage9_2_ui.py:198-205`、`stage9_2_r4/test_stage9_2_r4_ui.py:382-384`）；本设计必须保留这些结构/选择器语义。
- 现有测试是否可在当前环境直接复跑：`UNKNOWN`（本阶段只读，未执行；实施阶段需实际验证）。
- UI token 门禁：`frontend/scripts/check-ui-tokens.mjs:60-62` 禁止 `padding/margin/gap` 等间距属性出现裸 px；设计中的菜单项 `padding` 必须使用 `--sp-*` token（见 `DEL-035` V2）。

## 5. 约束与不变量（供设计遵循）

1. 保留 `.pet-layer`（`pointer-events: none`）、`.pet`（`pointer-events: auto`）、气泡/视觉副本（`pointer-events: none`）的交互边界；气泡不得拦截点击。
2. 保留现有事件处理（`pointerdown/move/up/cancel`、`dblclick`、`contextmenu`、`keydown`）、右键菜单项文案与 `data-*` 属性、`.pet-visual-copy` 无障碍隐藏属性。
3. 不修改 Pet2D 素材/渲染引擎、AI 决策、业务事件、隐私边界与路由；不引入新运行时依赖。
4. 尊重 `prefers-reduced-motion` 与现有 `reducedMotion` 逻辑。
5. 保留 `frontend/src/pet2d/docs/` 等遗留文档不改动；实现范围限定为桌宠 UI 组件及其测试/`CHANGELOG.md`。
6. 机制正确性优先：本次仅 UI 比例、气泡尺寸与定位、菜单/设置可读性；不改变动作物理参数（`GRAVITY` 等）与行为逻辑。

## 6. 未知项（UNKNOWN）

| 项 | 状态 | 说明 |
|---|---|---|
| 当前浏览器真实渲染下气泡精确宽度/高度 | `UNKNOWN` | 本阶段只读，未运行浏览器；根因为 CSS 推导，实施阶段需以真实 DOM 实测验证 |
| 现有 stage9_2 UI 测试在当前环境可否复跑 | `UNKNOWN` | 依赖浏览器/测试载体，实施阶段确认 |
| 桌面/窄屏/深色主题人工视觉验收阈值 | `UNKNOWN` | 需用户设计批准与实施后验收确认 |
| 后续是否会有超过当前本地文案长度的动态文案 | `UNKNOWN` | 当前无 AI/业务任意长文案路径；设计仍按“短句到长句”自适应考虑 |

## 7. 初步结论

当前问题可归结为三类：一是桌宠/气泡/菜单/设置的字号与尺寸比例偏小；二是气泡因位于 44px 容器内、缺少显式宽度，被 `min-width: 56px` 压成固定窄条；三是定位、层叠、焦点、间距与字号层级存在可读性/一致性缺口。方向已获用户确认（`DEC-20261224-008`），具体方案与测试设计见 `DEL-035` 与 `DEL-036`。

## 8. 变更记录

- V1（2026-12-24）：初始只读现状调查。
- V2（2026-12-24）：按独立设计审查 `DEL-037` 修订：更正入口按钮与 AI FAB 的真实布局事实（`HIGH-01`）；补充视觉副本动画帧 `PetLayer.vue:1625` 的第二处 `68` 证据（`MEDIUM-01`）；补充 UI token 门禁事实（`HIGH-02`）；其余事实与结论未变。审查状态：待增量复核。
