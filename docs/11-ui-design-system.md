# UI 设计系统规范（Design System）

> 面向：前端开发者、UI / 换肤改版执行者 ｜ 状态：**规范已定；M1–M5 已全部落地（含新主题 `slate` 换肤验证）** ｜ 关联：`03-design.md` §12（速查）、`02-functional-guide.md`（功能面）
>
> 一句话：**所有视觉表现只来自一层可替换的令牌；业务页面只用基础组件拼装，不允许自带皮肤。换一套 UI = 换一套令牌文件，业务代码零改动。**

## 1. 目的与范围

### 1.1 要解决的问题

- 现在换肤做不到「只改样式文件」：颜色 / 圆角 / 字号散落在 58 个组件的 `<style scoped>` 与 5 个全局 CSS 里，改一处主题要逐文件改色值。
- 同一个控件有多份皮肤：`.btn` 在 `styles/style.css` 与 `styles/desktop.css`（`.d-shell .btn`）各定义一份；页面私有样式又在重定义 `.btn` / 弹窗 / 表格。
- 令牌有三套并存：`style.css` 的旧变量（`--bg` / `--text` / `--accent` …）、`desktop.css` 的 `--dw-*`（并把旧变量重映射了一遍）、`mobile.css` 里 `.m-app, .aurora-theme` 作用域的 `--bg` / `--accent` / `--glass*`。移动端、桌面端、Teleport 弹层实际是三份配色。
- 第三方控件游离在令牌外：Element Plus 在 3 个组件里直接使用，`styles/*.css` 有 12 条 `.el-*` 覆盖规则。

### 1.2 范围

| 类别 | 内容 | 是否受本文约束 |
|---|---|---|
| 桌面端外壳与视图 | `layouts/DefaultLayout.vue`、`styles/desktop.css`、`views/*.vue`（除 `views/mobile/`） | 是 |
| 移动端 | `views/mobile/*.vue`、`styles/mobile.css` | 是（与桌面端共用同一套语义令牌） |
| 弹层 / 浮层 | `components/ui/*`（ModalShell、DrawerShell、ConfirmHost）、`components/shell/*`、Toast、`menu/*` | 是 |
| Markdown / 代码渲染域 | `.ai-md`、`.markdown-body`、`.hljs-*` | 是（按文档域令牌，见 §3.4） |
| 打印样式 | `lib/print.ts` 的 `PRINT_CSS` | 只跟随排版令牌，不参与换肤 |
| 原型稿 | `frontend/prototype/` | 否（可自由写样式） |
| 第三方内部 | `element-plus/dist/index.css` | 否（只通过包装与主题映射约束，见 §4.4） |

### 1.3 现状基线（2026-12-15 代码快照）

| 指标 | 现状 | 对换肤的阻碍 |
|---|---|---|
| Vue SFC | 72 个 `.vue`，58 个含 `<style scoped>` | 视觉规则随组件分散 |
| 硬编码色值（`.vue`） | 48 个文件、358 处 hex、332 处 `rgb()/rgba()` | 明暗与换肤逐处失效 |
| 尺寸类字面量（`.vue`） | 约 3514 处 `px`、565 处 `font-size`、371 处 `border-radius` | 无刻度，靠手调 |
| 全局样式 | 5 个文件共 5611 行：`style.css` / `todo.css` / `ai-chat.css` / `mobile.css` / `desktop.css` | 旧基础 + 两套主题层混载，覆盖靠选择器权重 |
| 令牌 | 3 套并存（`style.css` 旧变量、`desktop.css` `--dw-*`、`mobile.css` `.m-app/.aurora-theme`） | 同名不同值，三端配色分叉 |
| 层叠 / 覆盖 | 47 处裸 `z-index` 数字、16 处 `!important` | 层级不可控、无法整体调整 |
| 通用控件 | `.btn` / `.pill` / `.icon-btn` / `.form-input` 以全局类存在（两份定义）；无统一 Vue 基础组件库 | 同名控件两套皮肤 |
| 主题切换 | 只有 `prefers-color-scheme` 自动明暗，无主题名、无手动切换 | 无法多主题并存 |
| Element Plus | 3 个 `.vue` 直接用 `<el-*>`（`PromptModal`、`ShareModal`、`TodoView`）；`styles/*.css` 12 条 `.el-*` 覆盖 | 第三方控件不跟随令牌 |

> 本文所有现状数字均可按 §7.2 的检查口径复核；改造期间数字只减不增。
>
> M1–M5 完成后：令牌定义收口在 `styles/tokens/` + `styles/themes/`（`aurora` 默认 + `slate` 验证主题）；全部 `.vue` 与 5 个全局样式表的颜色字面量 / 旧变量 / 字号 / 字重 / 圆角 / padding·margin·gap / 裸 `z-index` / `!important` 已清零，`styles/legacy/aliases.css` 已删除；存量页面已迁移基础组件，Element Plus 收口在 `components/ui/` 包装；切换主题只改 `<html data-theme data-color-scheme>`（`themes/registry.ts` + `ThemeSwitcher.vue`）。

## 2. 分层模型与单一事实源

### 2.1 五层结构

| 层 | 名称 | 位置（目标） | 职责 | 谁可以消费 |
|---|---|---|---|---|
| L0 | 原始色板 | `styles/themes/<theme>/*.css` 内部 | 色阶、透明度等字面量；不对外暴露 | 仅 L1 / L2 令牌赋值 |
| L1 | 语义令牌 | `styles/tokens/contract.css`（名字清单）+ `styles/themes/<theme>/light.css` / `dark.css`（赋值） | 颜色、间距、圆角、字号、阴影、层级、动效 | 所有组件与页面 |
| L2 | 组件令牌（可选） | `styles/tokens/components.css` 或主题目录 | 组件专属尺寸 / 派生值（如 `--btn-h-md`、`--modal-w-default`） | 仅对应基础组件 |
| L3 | 基础组件 | `components/ui/*.vue` | 按钮、输入、标签、卡片、弹层、Toast 等唯一实现 | 业务组件与页面 |
| L4 | 业务组件 / 页面 | `components/{ai,inbox,pipeline,sidebar,editor,modal,menu,tab,shell,todo,audit}/`、`views/` | 业务语义、数据装配、页面级布局 | —（最上层） |

```mermaid
flowchart BT
  L0["L0 原始色板<br/>仅主题文件内可见"] --> L1["L1 语义令牌<br/>tokens/contract.css + themes/&lt;name&gt;/*.css"]
  L1 --> L2["L2 组件令牌（可选）"]
  L1 --> L3["L3 基础组件<br/>components/ui/*"]
  L2 --> L3
  L3 --> L4["L4 业务组件 / 页面<br/>views/*、components/*"]
```

**依赖方向固定为 L4 → L3 → L1（→ L2），禁止反向**：令牌不知道组件，基础组件不知道业务，页面不知道主题名。

### 2.2 目标目录结构（规划，尚未落地）

```text
frontend/src/styles/
├── tokens/
│   ├── contract.css      # L1 语义令牌清单（名称 + 语义说明；同时被主题完整性校验读取）
│   ├── scales.css        # 与色无关的刻度：间距 / 圆角 / 字号 / 行高 / 阴影 / 动效 / 层级 / 字体
│   ├── layout.css        # 骨架令牌：页面留白、右栏宽度、侧栏宽度、控件高度、图标尺寸
│   └── components.css    # L2 组件令牌：弹层 / 抽屉阴影、Toast 反色表面等（仅基础组件消费）
├── themes/
│   ├── index.css         # 唯一主题入口：import 各主题并注册 [data-theme] / 明暗选择器
│   ├── registry.ts       # 主题注册表 + localStorage 持久化 + initTheme / applyTheme（M5）
│   ├── aurora/           # 默认皮肤（Aurora Glass）
│   │   ├── light.css     # 浅色 L1 令牌 + 文档 / 语法高亮 / Todo 事件色板
│   │   ├── dark.css      # 深色覆盖（data-color-scheme=dark 显式 / auto 媒体查询）
│   │   ├── mobile.css    # 移动端色板分支（仅 :root[data-theme="aurora"] .m-app/.aurora-theme 命中）
│   │   ├── skin.css      # 皮肤装饰层（渐变、玻璃、光晕、装饰阴影）
│   │   ├── element.css   # Element Plus 主题变量映射与 .el-* 覆盖集中处（M4）
│   │   └── meta.ts       # 主题元数据（显示名、明暗、切换器色号）
│   ├── slate/            # M5 验证主题（Slate 极简纸感：暖灰底 + 墨绿强调 + 实色表面）
│   │   ├── light.css     # 浅色 L1 令牌（:root[data-theme="slate"]）
│   │   ├── dark.css      # 深色 L1 令牌（显式 dark + auto 媒体查询两份选择器）
│   │   ├── skin.css      # 实色 / 细线 / 低饱和纸感皮肤令牌（含 --skin-glass* / --ntf-*）
│   │   ├── element.css   # Element Plus 主题微调
│   │   └── meta.ts       # 主题元数据
│   └── <new-theme>/      # 一套新 UI = 一个目录，结构同上
├── base/                 # 重置（* 盒模型）、body 排版、滚动条、焦点环、@media print 基础
└── legacy/               # 迁移期兼容层（aliases.css 已在 M3 批 7b 删除）
    └── aliases.css       # 旧变量（--bg/--text/--dw-* …）→ 新语义令牌的别名
```

现行文件（`style.css` / `todo.css` / `ai-chat.css` / `mobile.css` / `desktop.css`）在 M1 中按职责拆入上述目录：

| 现行文件 | 去向 |
|---|---|
| `styles/style.css` | 重置与 body 排版 → `base/`；`--z-*` → `tokens/scales.css`；旧控件类（`.btn` / `.modal-*` / `.toast`）→ M2 基础组件（过渡期留 `legacy/`） |
| `styles/desktop.css` | `:root` / 深色令牌 → `themes/aurora/{light,dark}.css`；皮肤装饰（rail 渐变、hero、玻璃顶栏）→ `themes/aurora/skin.css`；外壳布局 → 保留为桌面外壳样式表（只消费令牌） |
| `styles/mobile.css` | `.m-app/.aurora-theme` 令牌并入 `themes/aurora/`（明暗合一）；移动端页面骨架留作移动外壳样式表 |
| `styles/todo.css` | Todo 域全局样式留在业务域，色值换令牌 |
| `styles/ai-chat.css` | AI 对话域全局样式留在业务域，色值换令牌 |

### 2.3 加载顺序

**目标**：`tokens/contract.css` → `tokens/scales.css` → `tokens/layout.css` → `tokens/components.css` → `themes/index.css` → `base/*` → 业务域样式；视觉优先级靠层、令牌与作用域保证，不再新增「最后加载的 `desktop.css` 用更高权重覆盖前面」的规则。

**现行**（`main.ts`，M3 批 7b 已删除过渡别名层）：`tokens/contract.css` → `tokens/scales.css` → `tokens/layout.css` → `tokens/components.css` → `themes/index.css`（`@import` 顺序：`aurora/light` → `aurora/dark` → `aurora/mobile` → `aurora/skin`）→ `style.css` → `todo.css` → `ai-chat.css` → `mobile.css` → `desktop.css`。

## 3. 令牌契约

### 3.1 命名规则

- 格式：`--<类别>-<语义>[-<变体>][-<状态>]`，全小写 kebab-case。
- 类别段固定：`c`（颜色）`sp`（间距）`r`（圆角）`fs`（字号）`lh`（行高）`fw`（字重）`sh`（阴影）`z`（层级）`dur`（时长）`ease`（缓动）`font`（字体族）`page`（骨架）。
- **禁止用色值或像素值命名**（`--dw-v` 这类无语义缩写不得新增）；禁止组件私有色值起公共令牌名。
- 令牌只能在一处定义（主题文件或 `scales.css`）；新增令牌须先在 `tokens/contract.css` 登记语义；删除令牌前必须全仓检索无引用。
- 主题必须覆盖 `contract.css` 声明的**全部**颜色令牌，缺一即视为非法主题（§7.2 校验）。

### 3.2 颜色语义令牌（L1 必选集）

| 类别 | 令牌 | 语义 / 用途 | 现行等价物 |
|---|---|---|---|
| 背景 | `--c-bg-page` | 最外层页面底色（窗口外缘） | `--dw-bg` |
| 背景 | `--c-bg-screen` | 工作区 / 主内容区底色 | `--dw-screen` |
| 背景 | `--c-bg-raised` | 卡片、弹窗、浮层表面（不透明优先，避免暗色叠出灰） | `--dw-card`（部分场景用 `--dw-screen`） |
| 背景 | `--c-bg-panel` | 侧栏 / 面板 | `--dw-panel` |
| 背景 | `--c-bg-sunken` | 输入槽、代码块、次级凹陷区 | `--dw-deep` |
| 背景 | `--c-bg-hover` | 悬停叠色 | `--dw-hover`、`rgba(var(--dw-w), .04)` |
| 背景 | `--c-bg-active` | 选中 / 激活底色 | `rgba(124, 92, 255, .12~.16)`、`--active` |
| 文本 | `--c-text` | 正文 / 标题 | `--dw-text` |
| 文本 | `--c-text-dim` | 次级文本、说明 | `--dw-dim` |
| 文本 | `--c-text-mute` | 弱化文本、占位、元信息 | `--dw-mute` |
| 文本 | `--c-text-on-accent` | 强调色底上的文本 | `#fff` / `#0b0c14` 用例 |
| 边框 | `--c-border` | 普通描边、分割线 | `--dw-line` |
| 边框 | `--c-border-soft` | 弱描边、卡片内分隔 | `--dw-line-soft` |
| 边框 | `--c-border-strong` | 强调 / 聚焦描边 | 现有 `rgba(124,92,255,.45)` 等内联值 |
| 强调 | `--c-accent` | 主强调色（主按钮、链接、激活态） | `--dw-v` |
| 强调 | `--c-accent-text` | 浅底 / 暗底上可读的强调文本色 | `--dw-accent-text` |
| 强调 | `--c-accent-bg` | 强调色浅底（选中、徽标） | `rgba(124,92,255,.12~.16)` |
| 强调 | `--c-accent-alt` | 第二强调色（青色，装饰 / 图表） | `--dw-c` |
| 强调 | `--c-accent-hot` | 高亮 / 通知色（粉色） | `--dw-p` |
| 强调 | `--c-accent-warm` | 暖色强调（琥珀） | `--dw-y` |
| 状态 | `--c-ok` / `--c-ok-bg` | 成功前景 / 浅底 | `--dw-ok` + 内联 rgba |
| 状态 | `--c-warn` / `--c-warn-bg` | 提醒前景 / 浅底 | `--dw-warn` + 内联 rgba |
| 状态 | `--c-err` / `--c-err-bg` | 错误前景 / 浅底 | `--dw-err` + 内联 rgba |
| 状态 | `--c-info` / `--c-info-bg` | 信息前景 / 浅底 | 现有青色文本用例 |
| 遮罩 | `--c-overlay` | 弹窗遮罩、蒙层 | `--dw-scrim` |
| 焦点 | `--c-focus-ring` | 键盘焦点环（与 `--c-border-strong` 可同值） | 新增（无障碍最低要求） |
| 代码 | `--c-code-text` / `--c-code-body` | 行内代码前景 / 代码正文 | `--dw-code` / `--dw-code-base` |

规则：

- **语义固定**：错误只用 `--c-err`，成功只用 `--c-ok`，提醒只用 `--c-warn`，主强调只用 `--c-accent`；不得把 `--c-accent-hot` 当错误色用。
- **半透明叠色不再现算**：需要的叠色由主题提供具名令牌（`--c-bg-hover` / `--c-bg-active` / `--c-border-soft` / `--c-ok-bg` …），组件不得再写 `rgba(var(--dw-w), a)` 或自造透明度；确需混色用 `color-mix(in srgb, var(--c-text) 8%, transparent)`，不写 rgb 字面量。
- 文档 / 语法高亮是独立色板，不参与换肤语义，但随主题目录交付（§3.4）。

### 3.3 非颜色刻度（L1）

| 类别 | 令牌 | 目标值 / 刻度 | 现状与归并 |
|---|---|---|---|
| 间距 | `--sp-1` … `--sp-8` + L2 `--sp-lg-1..5` | 4 / 8 / 12 / 16 / 20 / 24 / 32 / 40 px；大留白 48 / 56 / 64 / 72 / 80 px | 现有 padding / margin / gap 就近归并；4px 基准；页面 Hero / 登录页 / 目录缩进等 >40px 留白用 L2 令牌 `--sp-lg-1..5`（`tokens/components.css`） |
| 页面骨架 | `--page-x` / `--page-y` / `--page-rail` | 26px / 22px / 340px | 沿用 `--dw-page-x/y/rail` |
| 圆角 | `--r-sm` / `--r-md` / `--r-lg` / `--r-xl` / `--r-pill` | 6 / 8 / 10 / 14 / 999px | 现 8 / 10 / 11 / 12 / 15 归并；底部抽屉上圆角 26px 属 L2 组件令牌（`--modal-sheet-r`） |
| 字体 | `--font-sans` / `--font-mono` | 系统无衬线栈 / 等宽栈 | `--dw-mono` → `--font-mono` |
| 字号 | `--fs-1` … `--fs-7` | 11 / 12 / 13（正文基准）/ 14 / 16 / 18 / 22 px | 现 10.5 / 11.5 / 12.5 等碎值就近归并；代码与日志允许 `--fs-code`（10.5–11px）；超出刻度的展示型大标题（24–38px）用 L2 令牌 `--fs-display-sm/md/lg`（28 / 32 / 38px） |
| 行高 | `--lh-tight` / `--lh-base` / `--lh-relaxed` | 1.35 / 1.6 / 1.85 | Markdown 正文用 `--lh-relaxed` |
| 字重 | `--fw-regular` / `--fw-medium` / `--fw-semibold` / `--fw-bold` | 400 / 500 / 600 / 700 | 现 650 归并到 600 |
| 阴影 | `--sh-card` / `--sh-panel` / `--sh-modal` / `--sh-focus` | 卡片 / 浮层 / 弹窗 / 聚焦环 | `--dw-shadow-card/panel` 沿用；`--sh-modal` 统一现 ModalShell 内联阴影 |
| 动效 | `--dur-fast` / `--dur-base` / `--ease-standard` / `--ease-out` | 150ms / 240ms / `cubic-bezier(.22,.61,.36,1)` | 与 DrawerShell 现行动效一致；`prefers-reduced-motion` 下强制关闭 |
| 层级 | `--z-fab-dock` 898、`--z-sidebar-mask` 899、`--z-sidebar` 900、`--z-notify` 950、`--z-modal` 1000、`--z-modal-top` 1001、`--z-context-menu` 3000、`--z-toast` 9999；局部层叠 L2 `--z-local-1..1600` | 全局唯一定义，禁止裸数字 | 从 `style.css` `:root` 原样迁入 `tokens/scales.css`；组件内部相对层叠收编到 L2 `--z-local-1..1600`（`tokens/components.css`）；Element Plus 弹层从 2000 起动态递增，业务弹窗保持低于 2000 |
| 控件高度 | `--ctl-sm` / `--ctl-md` / `--ctl-lg` | 26 / 34 / 40 px（标签 21px 另列 `--tag-h`） | 沿用现状按钮 34、紧凑控件 26 |
| 图标 | 固定四档 | 16 / 18 / 20 / 24 px | 内联 SVG，`currentColor` 描边 / 填充 |
| 断点 | 唯一分界 900px | 桌面 `min-width: 901px`，移动 `max-width: 900px` | 不得新增第二套断点；窄屏适配优先容器内 `flex-wrap` 而非新断点 |

### 3.4 现状令牌与样式域去向

| 现行 | 新归属 |
|---|---|
| `--dw-v` / `--dw-c` / `--dw-p` / `--dw-y` | `--c-accent` / `--c-accent-alt` / `--c-accent-hot` / `--c-accent-warm` |
| `--dw-grad`、`--dw-rail`、`--dw-side`、`--dw-topbar`、`--dw-hero`、`--dw-hero-border`、`--dw-hero-shadow`、`--dw-prompt`、`--dw-float`、`--dw-ai-input-bg`、`--dw-ai-input-shadow`、`--dw-glass*`、`--ring` | **皮肤层（skin）**：`--skin-*`，仅在 `themes/<name>/skin.css` 定义，由外壳与基础组件消费；换肤时允许整体替换 |
| `--dw-scrim` | `--c-overlay` |
| `--dw-doc-text` / `--dw-doc-head` / `--dw-doc-code` / `--dw-doc-code-bg` / `--dw-doc-code-line` / `--dw-doc-pre-bg` | 文档域令牌 `--md-*`（Markdown 渲染域专用，随主题目录交付） |
| `--dw-hl-*` | 语法高亮色板 `--hl-*`（独立色板，随主题目录交付，不属于 L1 语义） |
| `--dw-w` 与 `rgba(var(--dw-w), a)` | 废止；改用 §3.2 具名叠色令牌或 `color-mix()` |
| `--dw-card` 暗色值为 `rgba(255,255,255,.05)` 的半透明用法 | 弹层 / 抽屉表面一律用不透明的 `--c-bg-raised`，不再用半透明卡片垫底 |
| `--td-ev-*`（Todo 月视图事件配色） | Todo 域组件令牌，保留语义（`--td-ev-*`），值改由主题提供 |
| `scales.css` 中的间距 / 圆角 / 字号 | 组件内不再直接写数值，按 §3.3 刻度取值 |
| `style.css` 旧通用令牌：`--bg` `--sidebar-bg` `--activity-bg` `--activity-active` `--text` `--text-dim` `--text-muted` `--hover` `--active` `--selected` `--accent` `--border` `--header-bg` `--statusbar-bg` `--statusbar-text` `--tab-active-bg` `--tab-inactive-bg` `--tab-border` `--preview-bg` `--code-bg` `--dir-color` `--file-color` | 已映射到 `--c-*` / `--skin-*`；过渡别名 `legacy/aliases.css` 已在 M3 批 7b 删除 |
| `desktop.css` 对旧变量的重映射块（`--bg: var(--dw-screen)` 等） | 随别名层一起迁移，最终删除；禁止新旧两套映射长期并存 |

### 3.5 禁止项（红线）

| # | 禁止 | 替代 | 例外 |
|---|---|---|---|
| R1 | 组件 / 页面样式写 `#hex`、`rgb()/rgba()/hsl()` | 语义令牌或皮肤令牌 | `.hljs-*`、文档域 `--md-*` 定义处（且只在主题目录内） |
| R2 | 颜色 / 尺寸字面量写进 TS 或模板内联 `style` | class + 令牌；动态值用 CSS 变量 | 画布 / 图表等数据驱动坐标（需带注释说明） |
| R3 | 裸 `z-index` 数字 | `--z-*` | 无 |
| R4 | 组件里写 `font-family` 字面量 | `--font-sans` / `--font-mono` | 无 |
| R5 | 新增 900px 以外的响应式断点 | `flex-wrap` / 容器自适应 | 无 |
| R6 | 页面重定义全局控件类（`.btn` / `.pill` / `.form-input` / `.page-head` / `.modal-*` / `.data-*` / `.toast`） | 用基础组件或其显式修饰类 | 无 |
| R7 | 业务组件里 `:deep(.el-*)` 或直接 `<el-*>` | 走 §4.4 包装组件 | 迁移完成前仅 `PromptModal` / `ShareModal` / `TodoView` 三处存量 |
| R8 | `!important` | 降低选择器权重 / 拆层 | 仅允许出现在 `themes/*/element.css` 与打印样式，且需注释原因 |
| R9 | 非令牌化视觉尺寸（padding / margin / gap / 圆角 / 字号 / 阴影） | 刻度令牌 | 宽高、定位坐标、1px 边框、图标四档 |
| R10 | 用主题名写业务选择器（`[data-theme="aurora"] .aj-row`） | 令牌或 skin 层 | 无 |

## 4. 基础组件规范（`components/ui/`）

### 4.1 组件清单与优先级

| 优先级 | 组件 | 现状 | 说明 / 替换对象 |
|---|---|---|---|
| P0 | `Button` | 已有（M2） | `components/ui/Button.vue`；props `variant`（default / primary / secondary / ghost / danger / danger-ghost）/ `size`（sm 26 / md 34 / lg 40）/ `disabled` / `loading` / `type`；`icon` 插槽；零 hex，全走语义令牌 + `color-mix`；原 `.btn*` 全局类保留兼容存量页面 |
| P0 | `IconButton` | 已有（M2） | `components/ui/IconButton.vue`；props `label`（必填，同时作 title / aria-label）/ `size`（sm 24 / md 32）/ `disabled` / `active` / `plain`（透明无边框形态，M3 批 13 增加，供移动端顶栏与面板工具按钮使用） |
| P0 | `Input` / `Textarea` | 已有（M2） | `components/ui/Input.vue` / `Textarea.vue`；`v-model`（`modelValue` + `update:modelValue`）、`placeholder` / `readonly` / `disabled` / `mono`（Textarea 另有 `rows`） |
| P0 | `Field` | 已有（M2） | `components/ui/Field.vue`；props `label` / `hint` / `error` / `for`，`label` 插槽；`error` 以 `role="alert"` 替代 hint |
| P0 | `Tag` / `Pill` | 已有（M2） | `components/ui/Tag.vue`；props `tone`（neutral / accent / ok / warn / err / info）/ `dot`；原 `.pill` / `.aj-tag` 存量样式待 M3 迁移 |
| P0 | `Card` | 已有（M2） | `components/ui/Card.vue`；props `title` / `as`（默认 `section`），`header` / `actions` / `footer` 插槽 |
| P0 | `Toast` + `useToast()` | 已有（M2） | `components/ui/Toast.vue` + `composables/useToast.ts`（`useToast()` / `showToast(msg, duration, kind)`）；`App.vue` 挂单例，原 `#toast` 全局元素与 `.toast` 全局样式已删除；`lib/common.ts` 的 `showToast` 保留为委托入口 |
| P1 | `Switch` | 已有（M2） | `components/ui/Switch.vue`；`v-model`、props `disabled` / `label`，`role="switch"` + `aria-checked`；视觉承接桌面弹窗 `.switch`（30×17）；其余手写开关待 M3 迁移 |
| P1 | `Select` / `Dropdown` | 已有（M2） | `components/ui/Select.vue`：原生 `<select>` 统一样式包装（不引入 Element Plus 下拉，收敛为一种实现）；props `modelValue` / `options`（`{label,value,disabled}`）/ `placeholder` / `disabled` / `size`（sm/md），`options` 缺省渲染默认插槽 `<option>`；按原始类型回传值；原 `.form-input` 下的原生 `<select>` 存量待 M3 迁移 |
| P1 | `Segmented` / `Tabs` | 已有（M2） | `components/ui/Segmented.vue`：props `modelValue` / `options`（`{label,value,disabled?,badge?}`）/ `size`（sm/md）/ `block`（通栏等分，M3 批 16 增加），`role="group"` + `aria-pressed`；视觉承接 `.td-seg`；M3 批 16 已迁移 `.td-seg` / `.mi-seg` / `.mt-seg` / `.pse-seg` / `.ajl-ftab`；下划线页内 Tabs（`.sidebar-tab` / `.rec-tab` / `.ai-rail-tab`）与底部导航 `.m-tab`、标签 chip（`.jw-chip` / `.pg-chip`）保留各页结构 |
| P1 | `Empty` | 已有（M2） | `components/ui/Empty.vue`：props `title` / `description` / `size`（sm/md），`icon` / `default` / `actions` 插槽 |
| P1 | `Spinner` | 已有（M2） | `components/ui/Spinner.vue`：props `size`（sm/md/lg）/ `label`，`role="status"`，尊重 `prefers-reduced-motion`；Button 内部 loading 指示暂独立实现 |
| P1 | `DataTable` | 已有（M2） | `components/ui/DataTable.vue`：props `columns`（`{key,label,width?,class?,align?,mono?}`）/ `rows` / `rowKey` / `activeKey` / `clickable` / `rowClass`（字符串或 `(row,index)=>string`）/ `loading` / `loadingText` / `emptyText` / `emptyHint`，`cell-<key>` 作用域插槽、`detail` 展开行插槽、`empty` 插槽、`row-click` 事件；视觉承接 `.data-card` / `.data-table` / `.data-row` / `.data-detail` / `.data-empty`，M3 批 11 已迁移收件箱 / 审计 / 邮件三张表 |
| P1 | `Tooltip` / `Popover` | 已有（M2） | `components/ui/Tooltip.vue`：props `content` / `placement`（top/bottom/left/right）/ `disabled`，纯 CSS hover + `focus-within` 触发、`role="tooltip"`；`components/ui/Popover.vue`：props `modelValue` / `placement`（bottom/top-start/end）/ `padded`，`content` 插槽 + Teleport 到 body + fixed 定位、点外部 / Esc 关闭，`z-index: --z-context-menu` |
| P2 | `ModalShell`（已有） | `components/ui/ModalShell.vue` | 保留 API（`title` / `width` / `layer` / `maskClose` / `escClose` / `sheet`）；M2 已清理内联色值 / 阴影（改 `--c-bg-screen`、`--c-bg-raised`、`--r-md`、`--sh-modal`、`--sh-sheet`）；移动端 `.aurora-theme` 补丁留待 M3 删除 |
| P2 | `DrawerShell`（已有） | `components/ui/DrawerShell.vue` | 保留 API（`width` / `widthRatio` / `storageKey`）；M2 已改语义令牌（`--c-bg-screen` / `--c-border` / `--sh-drawer` / `--c-text` / `--c-bg-hover` 等） |
| P2 | `ConfirmHost` / `PromptModal`（已有） | `components/ui/ConfirmHost.vue`、`components/modal/PromptModal.vue` | `ConfirmHost` 文案色 `--c-text` + 按钮改 `Button`（取消 secondary；确认按 `confirmState.danger` 走 danger / primary）；`PromptModal` 已去掉 `<el-*>`，改 `Input`（`defineExpose` 提供 `focus`/`select`）+ `Button`（variant secondary / primary） |
| P2 | `CcTokenInput`（已有） | `components/ui/CcTokenInput.vue` | 业务型基础组件；M2 已把颜色 / 阴影 / 圆角改语义令牌（`--c-*` / `--sh-popover` / `--r-sm`），组件内颜色字面量与旧变量清零 |
| P2 | `PageTopbar`（已有） | `components/shell/PageTopbar.vue` | 尺寸收进 `.page-head` 令牌；保留在 `shell/` 或迁入 `ui/` 二选一，不重复实现 |
| P2 | `DatePicker` | 待建 | 包装 Element Plus 日期选择 / 区间选择，供 `TodoView` 与 `ShareModal` 使用 |
| P2 | `MarkdownView` | 待建 | 统一 `.ai-md` / `.markdown-body` 渲染出口（`lib/markdownRenderer.ts` 已统一解析，样式域需收敛） |
| — | `NotificationCenter`、`FileContextMenu`、`QuickSearchModal`、`ShareModal`、`TaskPickerModal`、`FilePickerModal`、`SharePasswordModal` | 已有 | 业务复合组件；只消费基础组件与令牌，不再自带按钮 / 输入框皮肤 |

清单外的通用控件一律不新建；确需新基础组件时先在本表登记。

### 4.2 通用契约

| 项 | 约定 |
|---|---|
| 变体 | `variant`: `primary`（主操作）/ `secondary`（次操作）/ `ghost`（无底）/ `danger` / `danger-ghost`；不得用颜色名（`purple`、`blue`）做变体名 |
| 尺寸 | `size`: `sm`（26px）/ `md`（34px，默认）/ `lg`（40px） |
| 状态 | `disabled` / `loading` / `active` / `selected`；状态类后缀沿用 `on` / `active` / `done` / `is-*` |
| 样式 props | 不提供 `color` / `background` / `style` 覆盖口子；特殊场景用插槽与语义修饰类 |
| 插槽 / 事件 | 默认插槽放内容；`header` / `actions` / `icon`；`close` / `update:modelValue`；不发明同义事件名 |
| 业务边界 | 基础组件不读业务 store、不调 API、不依赖路由，仅 props / emits |
| 作用域 | 一律 `<style scoped>`（或组件内自带的 `.ui-*` 命名空间）；不写页面前缀，不重定义全局控件类 |
| 无障碍 | 按钮用 `<button type="button">`；弹层 `role="dialog"` + `aria-modal`；图标按钮必须有 `aria-label`；开关 `role="switch"` + `aria-checked`；键盘可达且焦点可见（`--c-focus-ring`） |
| 动效 | 只使用 `--dur-*` / `--ease-*`；尊重 `prefers-reduced-motion` |

### 4.3 外壳行为统一

- 弹窗一律通过 `ModalShell`（遮罩、层级、ESC 栈 `lib/modalEsc.ts`、移动端底部抽屉 `sheet`）；抽屉一律通过 `DrawerShell`（共用同一 ESC 栈、宽度记忆）；全局提示走 Toast，破坏性确认走 `ConfirmHost`，站内通知走 `NotificationCenter`。
- Teleport 到 `body` 的内容必须仍拿到当前主题令牌。**目标机制**：主题挂在 `<html data-theme="…">` 上（§5.1），Teleport 内容天然继承。**M1 现状**：`index.html` 已挂 `data-theme="aurora"`、桌面基础令牌在 `:root`；因移动端色板与桌面端取值不同，M1 以 `themes/aurora/mobile.css` 的 `.m-app, .aurora-theme` 作用域分支承接（保持视觉零变化），`ModalShell` 的 `.aurora-theme` 补丁保留到 M3 统一两端色板后删除。

### 4.4 Element Plus 规则

- 只允许在 `components/ui/` 的包装组件里出现 `<el-*>`；业务页面（`views/`、其他 `components/`）禁止直接使用。**M4 已完成收口**：新增 `components/ui/DatePicker.vue` 作为日期选择器唯一包装，`PromptModal` / `ShareModal` / `TodoView` 均已回收（`ShareModal` 移动端表单改 `Field` / `Input` / `DatePicker` / `Button`，`TodoView` 三处日期选择改 `DatePicker`）；业务代码无 `<el-*>` / `:deep(.el-*)`。
- 主题映射集中在 `styles/themes/<name>/element.css`：新增 `themes/aurora/element.css` 把 `--el-color-*` / `--el-bg-color-*` / `--el-text-color-*` / `--el-border-color-*` / `--el-border-radius-*` / `--el-font-size-base` / `--el-box-shadow-light` / `--el-mask-color` 映射到语义令牌；业务组件里禁止 `:deep(.el-*)`。
- 原 12 条 `.el-*` 覆盖规则（`style.css` 日期区间弹层宽度与内边距、`todo.css` / `desktop.css` 任务弹窗日期与输入控件尺寸）已迁入 `themes/aurora/element.css`，仅保留 `:not(.el-*)` 排除式原生控件规则。
- 门禁：`frontend/scripts/check-ui-tokens.mjs` 检查硬编码颜色 / 业务侧 `<el-*>` / legacy 控件类，已接入 `package.json` 的 `build`（`check:ui`）；M4 跑通。

## 5. 主题与换肤机制

### 5.1 主题模型

| 项 | 约定 |
|---|---|
| 主题标识 | `<html data-theme="aurora" data-color-scheme="light \| dark \| auto">`；默认 `data-color-scheme="auto"` 跟随 `prefers-color-scheme`，用户选择写入 `localStorage` |
| 主题组成 | **令牌层**（`light.css` / `dark.css`，赋值全部 L1 颜色令牌）+ **刻度层**（`scales.css`，全主题共用，主题可覆盖）+ **皮肤层**（可选 `skin.css`，装饰性差异）+ **元数据**（`meta.ts`） |
| 作用域 | 令牌挂在 `<html>`（`:root[data-theme]`），不再挂在 `.d-shell` / `.m-app`；桌面与移动端共用同一份令牌与断点规则，移动端差异只体现在布局样式与 `skin.css` 的移动分支 |
| 主题隔离 | 基础组件与业务代码不得感知主题名；主题差异只允许出现在 `themes/<name>/` 内（令牌值、`skin.css` 对基础组件 / 外壳选择器的装饰、`element.css`） |
| 明暗 | 明暗是一套主题内的两种取值（`data-color-scheme`），不是两套主题；`color-scheme` 属性由主题文件声明，原生滚动条 / 控件随之切换 |

### 5.2 换一套 UI 的步骤（验收标准）

1. 新建 `styles/themes/<name>/`：`light.css`、`dark.css`（覆盖 `contract.css` 全部颜色令牌，缺一不可）、可选 `skin.css`、`meta.ts`。
2. 在 `styles/themes/index.css` 注册该主题；切换入口只改 `<html data-theme>` 属性，业务代码零改动。
3. 按 §7.3 清单验证：桌面 1440 / 1080、移动 390、明暗两态、弹窗 / 抽屉 / Toast / 空态 / 加载态 / 表单错误态 / Markdown / 代码高亮。
4. **验收判据：切换主题的提交只包含 `styles/themes/<name>/` 与 `styles/themes/index.css`（及主题切换入口组件）；若必须改 `views/` 或业务 `components/`，说明存在令牌泄漏，先按 §3.5 修泄漏再换肤。**

> **M5 验证落地**：新增 `styles/themes/slate/`（`light.css` / `dark.css` / `skin.css` / `element.css` / `meta.ts`）并在 `themes/index.css` 注册；`themes/registry.ts` 负责 `data-theme` / `data-color-scheme` 与 `localStorage`（`wb:theme` / `wb:color-scheme`）；`components/shell/ThemeSwitcher.vue` 挂在 Account 弹窗中热切主题与明暗偏好；`main.ts` 启动时 `initTheme()`，`index.html` 默认 `data-theme="aurora" data-color-scheme="auto"`。`aurora/dark.css`、`aurora/mobile.css`、`aurora/skin.css` 同步适配 `data-color-scheme` 显式 light/dark，移动分支仅作用于 `:root[data-theme="aurora"] .m-app/.aurora-theme`，避免跨主题泄漏；`check-ui-tokens.mjs` 增加主题完整性校验（每个主题 light/dark 必须覆盖 contract 全部 `--c-*`）。无头浏览器验证：`aurora/light`、`aurora/dark`、`slate/light`、`slate/dark`、`auto` 跟随系统与 `localStorage` 刷新恢复均命中对应令牌。

### 5.3 允许变更与不允许

| 换肤 / 换 UI 可改 | 不可改（契约） |
|---|---|
| 颜色、字体、字号刻度、圆角、阴影、间距刻度、装饰渐变 / 纹理 / 光晕、图标风格、动效时长 | DOM 结构与语义标签、交互契约（开关方式、键盘 / ESC、焦点顺序）、信息层级、基础组件 API 与事件名、业务数据流 |

## 6. 命名、作用域与文件约定

- kebab-case；页面 / 业务组件样式必须带登记过的前缀；**新增前缀须先在本表登记**，不得自造与既有前缀冲突的缩写。
- **禁止 `.d-*` 前缀**：那是桌面外壳命名空间（`.d-shell .d-body` / `.d-page` 等，`styles/desktop.css`）。scoped 样式只加属性选择器、不隔离类名，同名规则会叠加（历史上收件箱正文 `.d-body` 命中外壳 `display:flex` 被排成三列）。
- 组件样式一律 `<style scoped>`；禁止在页面重定义全局控件类（历史教训：`#todo-app .btn` 以更高权重压过 `.d-shell .btn`，整页按钮被打回旧皮肤）；禁止用页面根 ID 选择器做样式作用域。
- Teleport 到 `body` 的内容使用组件自有前缀（如 `.tdlg-*`），不得依赖页面根选择器；M1 后桌面令牌在 `<html>` 上，移动端弹层在 M3 前仍依赖 `.aurora-theme` 命中 `themes/aurora/mobile.css` 分支。
- 状态类用后缀：`on` / `active` / `done` / `is-*`；不为同一状态新造变体类名。
- 每个样式文件头写一段职责与加载顺序；分组用 `/* ---- 分组 ---- */`；注释写「为什么」；删除历史样式直接删，不留「已废弃」注释。
- 业务域全局样式（`todo.css` / `ai-chat.css` 等）只放跨组件的域级规则，必须消费令牌；视觉值只允许在令牌 / 主题 / 皮肤层出现。
- 新增页面或组件的样式自查顺序：是否已有基础组件 → 是否已有令牌 → 是否需要登记页面前缀 → 是否触碰 §3.5 红线。

### 6.1 页面前缀登记表

| 前缀 | 归属 |
|---|---|
| `.aj-` | 定时任务（任务详情 / 工作台） |
| `.ajl-` | 定时任务列表页 |
| `.jw-` | 定时任务详情工作台（`views/AiJobsView.vue`） |
| `.td-` / `.tdlg-` | Todo 页面 / Todo 弹窗内容 |
| `.pg-` / `.pipe-` | 编排图 |
| `.pi-` | 运行回放检查器 |
| `.rw-` | 运行记录页（`views/PipelineRunsView.vue`） |
| `.inb-` | 收件箱（页与详情） |
| `.ntf-` | 通知中心 |
| `.fp-` / `.sd-` | 文件选择器 / 分享弹窗 |
| `.ai-` | AI 对话域 |
| `.m-` | 移动端页面（`views/mobile/*`） |
| `.data-` | 数据表格骨架（M2 收敛进 `DataTable` 后失效） |
| `.theme-` | 主题切换器（`components/shell/ThemeSwitcher.vue`，M5） |

## 7. 检查与门禁

### 7.1 红线速查

1. 组件里不写颜色字面量（hex / rgb / hsl）。
2. 不写裸 `z-index`、不写 `font-family` 字面量、不新增断点。
3. 不重定义全局控件类，不写 `!important`，不用 `.d-*` 前缀。
4. 业务页面不直接使用 `<el-*>`、不写 `:deep(.el-*)`。
5. 换肤不改业务组件；改不了就说明令牌漏了。

### 7.2 自动化检查（M4 落地，先约定口径）

- 新增检查脚本（`frontend/scripts/check-ui-tokens.mjs`，已接入 `pnpm build`）扫描 `frontend/src`：
  - 禁止项计数（vs §1.3 基线，只减不增）：hex / `rgb(` / `hsl(` 出现在 `.vue` 与业务 CSS；裸 `z-index:`；`!important`；`font-family:`（令牌定义处除外）；未登记的 `:deep(.el-` 与 `<el-` 出现在 `components/ui/` 之外；字号 / 字重 / 圆角 / `font:` 简写 / padding·margin·gap 间距硬编码 px（M3 批 14–15 起）。
  - 主题完整性：`contract.css` 声明的颜色令牌集合与每个 `themes/<name>/light.css`、`dark.css` 的赋值集合一致（已实现：`check-ui-tokens.mjs` 扫描 `styles/themes/*/light.css` 与 `dark.css`，缺令牌直接失败）。
  - 前缀登记：`.vue` 样式里出现的类前缀必须在 §6.1 表内。
- 脚本接入 `npm run build` 与 `Makefile` 质量门禁；门禁指标见 §8 各阶段完成判据。

### 7.3 新增 / 修改 UI 自检清单

- [ ] 页面 / 组件是否只使用 `components/ui/` 基础组件与语义令牌（无颜色字面量、无裸 z-index、无 `!important`）
- [ ] 新组件是否具备 `variant` / `size` / `disabled` / `loading` 与最低无障碍属性
- [ ] 弹层是否走 `ModalShell` / `DrawerShell` / Toast，而非自写遮罩
- [ ] 是否在明暗两态、桌面 1440 / 1080、移动 390 下验证；是否尊重 `prefers-reduced-motion`
- [ ] `<style scoped>` + 已登记前缀；无全局控件类重定义
- [ ] Element Plus 使用是否收在 `components/ui/` 包装内
- [ ] 若新增令牌 / 主题：`contract.css`、`themes/<name>/light|dark.css`、`meta.ts` 是否同步
- [ ] 根 `CHANGELOG.md` `[Unreleased]` 是否留条目

## 8. 迁移路线（现状 → 目标）

| 阶段 | 内容 | 完成判据 |
|---|---|---|
| **M0**（已完成） | 定稿本规范；`03-design.md` §12 精简为速查并链接本文；`docs/README.md` 收录 | 文档评审通过 |
| **M1**（已完成）令牌收口 | 新建 `styles/tokens/`（`contract.css` / `scales.css` / `layout.css`）与 `styles/themes/aurora/{light,dark,mobile,skin}.css` + `meta.ts`，承接 `--dw-*`、`style.css` 旧变量、`.m-app/.aurora-theme` 两套现值；`legacy/aliases.css` 做旧名别名并在 `main.ts` 按新顺序接入；`index.html` 挂 `<html data-theme="aurora">`；移动端色板因与桌面取值不同先以 `.m-app, .aurora-theme` 分支承接，`ModalShell` 的 `.aurora-theme` 补丁推到 M3 统一色板后删除 | 视觉零变化（无头 Chrome 对 99 个旧变量 × 5 种 DOM 作用域 × 明暗双态共 3366 个计算值比对，0 差异）；`npm run build`（`vue-tsc --noEmit` + `vite build`）通过；旧组件不改样式仍正确显示 |
| **M2**（已完成）基础组件沉淀 | P0/P1 组件逐个进 `components/ui/`（Button / IconButton / Input / Textarea / Field / Tag / Card / Toast+useToast / Switch / Select / Segmented / Empty / Spinner / DataTable / Tooltip / Popover）；`PromptModal` 去掉 `<el-*>` 改 Input + Button；`CcTokenInput` 颜色 / 阴影 / 圆角改令牌；`ModalShell` / `DrawerShell` / `ConfirmHost` 去硬编码色值；`.btn` 等全局类仍保留为兼容别名供存量页面使用 | 新页面无全局控件类新引用；基础组件内 hex / rgb / 旧变量为 0（`components/ui/` 全量 grep 通过）；同一控件全系统只有一份实现（存量页面迁移归 M3） |
| **M3**（已完成）页面与组件去硬编码 | 按域逐页迁移（外壳 / 侧栏 → AI / 收件箱 / 运行视图 / 定时任务 / Todo → 移动端）：48 文件 358 处 hex、332 处 rgba、565 处字号、371 处圆角、47 处裸 z-index、16 处 `!important` 清零；删除 `legacy/aliases.css`；移动端令牌并入 `themes/aurora/`。**进度**：批 1 外壳 / 侧栏 / 全局浮层已完成（`App.vue`、`DefaultLayout.vue`、`FileSidebar` / `InboxSidebar` / `AiJobsSidebar` / `AdminSidebar` / `AuditSidebar` / `ExplorerSidebar`、`NotificationCenter`、`TabBar`、`FileContextMenu`、`ConfirmHost`：颜色 / 阴影 / 渐变改语义令牌或 `color-mix()`，`--ntf-*` 玻璃令牌迁入 `themes/aurora/skin.css`，新增 `--skin-avatar-*` / `--skin-btn-new-*` 装饰令牌；`ConfirmHost` 按钮改 `Button`）；批 2 弹层存量已完成（`FilePickerModal` 关闭按钮改 `IconButton`、底部按钮改 `Button`、样式令牌化；`QuickSearchModal` 去硬编码、`z-index: --z-modal`、遮罩 `--c-overlay`、阴影 `--sh-panel`；`TaskPickerModal` 按钮改 `Button`、颜色令牌化；`SharePasswordModal` 改 `Input` + `Button`、删除局部样式；`ShareModal` 桌面底部取消 / 提交改 `Button`（ghost / primary）、密码开关改 `Switch`、内联色改 `--c-text-mute`，关闭按钮与移动端 `el-*` 留待 M4 统一弹窗包装）；批 3 AI / 收件箱 / 审计 / 运行视图已完成（`components/ai/*`（AiChat / AiComposer / AiRailPanel / AiSettingsPopover / RagRefTooltip / RagCitations）、`components/inbox/InboxPane.vue`、`components/audit/AuditPane.vue`、`components/pipeline/{PipelineRunView,PipelineReplayInspector}.vue`、`views/{RunView,InboxView,PipelineRunsView}.vue`：旧变量 / `--dw-*` 全量换成语义令牌并去掉冗余 fallback，硬编码色 → 令牌或 `color-mix()`，`rgba(var(--dw-w), a)` → `color-mix(--c-text)`；新增 L2 步骤类别色板 `--pipe-kind-*-fg/bg`（`tokens/components.css`）与皮肤令牌 `--skin-ai-grad`（`themes/aurora/skin.css`）；`PipelineRunView` 的错误态、状态点、跳过标记改 `--c-err` / `--c-text-mute` / `--c-ok`）；批 4 定时任务 / 管线编辑器 / Todo 已完成（`views/AiJobsView.vue`、`components/pipeline/{PipelineBoard,PipelineGraph,PipelineStepEditor,PipelineSimDialog,PipelineJsonDialog}.vue`、`components/todo/TaskConflictCard.vue`、`views/TodoView.vue`：旧变量 / `--dw-*` 换语义令牌，硬编码色 / 阴影映射为 `--c-*` / `--sh-*` / `color-mix()`；步骤类别色板 `k-*` 统一复用 L2 `--pipe-kind-*-fg/bg`，流程图节点类别色抽成 `--pipe-cat-tool/api/llm/transform/condition/muted`，新增 `--sh-thumb` / `--sh-drop`；`AiJobsView` 自定义开关、状态点、pill、callout、卡片阴影同步令牌化）；批 5 编辑器与 Markdown 已完成（`components/editor/{EditorArea,CodePreview,FileViewer,XmlNode,JsonNode,XmlViewer,JsonViewer}.vue`、`components/markdown/MarkdownToc.vue`：旧变量 / `--dw-*` 换语义令牌并去 fallback；JSON / XML 语法着色改 `--hl-*`；媒体舞台底色改皮肤令牌 `--skin-media-bg`、预览 iframe 底色 `--c-bg-panel`、SVG 白色 `--c-text-on-accent`、code 搜索高亮 `color-mix(--c-warn)`、关联任务状态 chip 用 `--c-warn-bg` / `--c-ok-bg`；卡片 / 浮层阴影改 `--sh-card` / `--sh-modal`；`lib/print.ts` 打印专用浅色覆盖不在换肤层内保留）；批 6 移动端与首页 / 登录 / 管理页已完成（`views/mobile/{MobileLayout,MHome,MFiles,MAI,MTodo,MInbox,MProfile,MShareView}.vue`、`views/{HomeView,LoginView,AdminView}.vue`：旧变量 / `--dw-*` 换语义令牌，硬编码色 / 渐变 / 阴影映射为 `--c-*` / `--skin-*` / `--sh-*` / `color-mix()`；新增 `--sh-soft` 小阴影令牌；`HomeView` 仪表盘 / 头像渐变改用 `--skin-avatar-grad` / `--skin-avatar-fg`，`LoginView` / `HomeView` 光晕改用语义混色，`AdminView` 图表色对象字符串改 `color-mix()`；至此 `.vue` 内颜色字面量与旧令牌清零，仅余 `#fab-dock` Teleport / `#todo-app` 等选择器伪匹配）；批 7a 小型全局样式表已完成（`styles/style.css`、`styles/mobile.css`、`styles/todo.css`、`styles/ai-chat.css`：旧变量 / `--dw-*` 全部改语义令牌并去 fallback；JSON / highlight.js 着色改 `--hl-*`；滚动条 / 行内高亮 / 边框 / 状态色 / 遮罩 / 遮罩模糊改 `--c-*` / `--skin-*` / `--sh-*` / `color-mix()`；遮罩与滚动阴影抽 L2 令牌 `--c-backdrop` / `--c-backdrop-soft` / `--c-backdrop-strong` / `--c-scroll-shadow`（`tokens/components.css`）；四文件 grep 颜色字面量与旧令牌均为 0）；批 7b 全局样式表收尾已完成（`styles/desktop.css`：旧变量 / `--dw-*` 全部换语义令牌并去 fallback，`--dw-hl-*` / `--dw-doc-*` → `--hl-*` / `--md-*`，头像渐变改 `--skin-avatar-grad` / `--skin-avatar-fg`，配色 / 阴影改 `--c-*` / `--sh-*` / `color-mix()`，桌面样式表颜色字面量与旧令牌清零；确认全仓无旧变量引用后删除 `styles/legacy/aliases.css` 并从 `main.ts` 移除导入，5 个全局样式表合计 hex / rgba / `--dw-` 均为 0）；批 8 存量控件迁移批 1 已完成（14 个组件 / 页面里的全局 `.btn` / `.icon-btn` / `.pill` / `.form-input` 类迁移到基础组件：`DefaultLayout` 关闭按钮 → `Button`；`ShareModal` 关闭 → `IconButton`；`FileViewer` 已分享标签 → `Tag`；`AiChat` 剧场状态标签 → `Tag`（局部 `.dot` 改 `:deep(.ui-tag-dot)`）；`IndexView` / `SharesSidebar` / `PipelineRunView` / `PipelineRunsView` 标签 → `Tag`（移除 `PipelineRunsView` 局部 `.pill` 样式）；`ExplorerSidebar` 头部工具按钮 → `IconButton size="sm"`；`PipelineBoard` 内联 JSON 文本框 → `Textarea`；`PipelineSimDialog` / `PipelineJsonDialog` / `InboxView` / `RunView` 按钮 → `Button`；`RunView` 的 `router-link.btn` 改 `Button` + `router.push`）；批 9 存量控件迁移批 2 已完成（`HomeView`：通知按钮 → `IconButton`、最近文件 / 优先级标签 → `Tag`、个人资料输入 → `Input`、取消 / 保存 → `Button`，删除局部 `.icon-btn` / `.pill` / `.profile-row .form-input`；`TodoView`：顶栏图标按钮 → `IconButton`、新建 / 弹窗操作按钮 → `Button`、已完成 / 优先级 / 标签 / 状态 pill → `Tag`，辅助函数 `priorityPill` / `statusPill` 改为 `priorityTone` / `statusTone`；`Tag.vue` 支持 `--tag-dot-color` 自定义圆点色；`AuditPane`：筛选下拉 → `Select`、文本框 / 日期 → `Input`、查询 / 分页 → `Button`，`LIMIT_OPTIONS` 数值选项走 `Select.options`；`InboxPane`：筛选 → `Select`，加载更多 / 抽屉动作 → `Button`）；批 10 存量控件迁移批 3 已完成（`PipelineStepEditor`：步骤 ID / uses / retry / if / 动态参数 / with 键值 → `Input` / `Select` / `Textarea`（retry 用 `Number($event)` 保数字类型），`pse-fld` / `pse-kv` 尺寸改 `.ui-input` / `.ui-textarea` / `:deep(.ui-select)`；`AdminView`：页头 / 用户操作 / 各弹窗按钮 → `Button`，表单输入 → `Input`，角色下拉 → `Select(roleOptions)` 保留 id 类型，功能开关自绘 `.switch/.slider` → `Switch` 并删局部样式，`.ub-actions` 响应式规则改 `.ui-btn`，`.form-row` 弹性宽改 `.ui-input` / `.ui-select-wrap`；`AiJobsView`：任务列表 / 工作台 / 弹窗 / 面板全部 `.btn` / `.router-link.btn` → `Button`（small → size="sm"、danger → variant="danger"、primary → variant="primary"），`.pill` → `Tag`（`jobStatusClass` / `jobRunStatusClass` 改为 `jobStatusTone` / `jobRunStatusTone`），scoped `.pill*` / `.btn*` 规则改 `.ui-tag` / `.ui-btn` 或删除，保留 `.ajl-page` / `.jw-page` 尺寸微调与 `.ajl-open-link` 图标按钮；**全仓 `.vue` 已无 `.btn` / `.icon-btn` / `.pill` / `.form-input` / `.switch` 全局控件类引用**）；批 11 `DataTable` 迁移与 legacy 全局样式清理已完成（`AuditPane` 审计 / 邮件两表、`InboxPane` 消息表迁移到 `DataTable`：列宽走 `columns`、单元格 / 展开行 / 空态走具名插槽，`DataTable` 新增 `rowClass` prop 供未读行加粗；`LoginView` / `FileViewer` / `TreeNode` 三处旧 `.spinner` 改 `<Spinner>`；删除 `style.css` 的 `.btn*` / `.spinner` 与 `desktop.css` 中已无引用的 `.btn*` / `.form-input` / `.icon-btn` / `.pill*` / `.switch` / `.slider` / `.data-card` / `.data-table` / `.data-row` / `.data-detail` / `.data-empty` 规则，仅保留仍在用的 `.btn-download`（FileViewer 下载链接）与 `.btn-return`（Todo readonly banner））；批 12 页面自有控件迁移批 1 已完成（`CodePreview` / `JsonViewer` / `XmlViewer` / `FileViewer` 的 13 处 `.pv-btn` 改 `Button size="sm"`（Wrap 切换用 `primary` 变体 + `aria-pressed`）；`AiChat` / `AiRailPanel` 的 5 处 `.ai-icon-btn` 改 `IconButton`（剧场模式用 `:active`）；`FileViewer` 的 `.btn-download` 链接改 `Button`；`TodoView` 只读条 `.btn-return` 改 `Button(size="sm", ghost)`；`RunView` 的 `.rv-ghost` 改 `Button(size="sm", ghost)`；`AuditPane` 抽屉的 `.mail-link` 改 `Button(size="sm", ghost)`；同步删除 `style.css` / `desktop.css` / `todo.css` 中对应自定义样式与组件 scoped 规则，`lib/print.ts` 隐藏选择器 `.btn-download` 改 `.ui-btn`）；批 13 页面自有控件迁移批 2 已完成（`PipelineRunView` `.pc-btn` ×2 → `Button(size="sm", secondary)`；`PipelineStepEditor` `.pse-iconbtn` → `IconButton(size="sm")`；`AdminSidebar` `.clear-btn` → `IconButton(size="sm", plain)` + `.search-clear` 仅保留定位、`.new-btn` → `Button(size="sm", primary)` 并移除 `--skin-btn-new-*` 皮肤令牌；`ToolCallList` `.ai-tool-btn` ×3 → `Button(size="sm")`（secondary / primary / danger-ghost）并删 `ai-chat.css` 对应规则；`IconButton` 新增 `plain` prop；移动端 `MAI` 6 处 `.mai-icon-btn`、`MFileView` / `MFiles` / `MHome` / `MTodo` / `MShareView` 的 `.m-back-btn` / `.m-icon-btn` → `IconButton(plain)`、`MShareView` `.ms-pwd-btn` → `Button(primary)`（`.ms-pwd-row` 仅保留 38px 高度微调）、`MProfile` `.m-btn-s` ×2 → `Button(size="sm")`、`.m-logout` → `Button(size="lg", danger-ghost)`，删除 `mobile.css` 的 `.m-back-btn` / `.m-icon-btn` 与各页 scoped 视觉规则；`MHome` `.m-btn` 实际为 RouterLink 内装饰 CTA，改名 `.m-cta` + `--primary/--ghost` 修饰符）；批 14 字号 / 字重 / 圆角刻度清扫 + 打印样式令牌更新已完成（全仓 `.vue` 与 5 个全局样式表共 63 个文件：`font-size` 按就近归并改 `--fs-code` / `--fs-1..7`，>22px 的展示型字号归并到新增 L2 令牌 `--fs-display-sm/md/lg`；`font-weight` 数字改 `--fw-*`（650→semibold、800→bold）；`border-radius` 每个数值按刻度改 `--r-sm/md/lg/xl/pill`，26px 抽屉上圆角归 `--modal-sheet-r`（新增 L2 令牌），50% 圆形保留；`font:` 简写同步拆换为 `--fw-*` / `--fs-*`；`lib/print.ts` 打印样式说明补齐，并把打印 iframe 的强制浅色覆盖从旧 `--dw-*` 改为完整语义令牌 `--c-*` / `--md-*` / `--hl-*` / 关键 `--skin-*`；`scripts/check-ui-tokens.mjs` 新增字号 / 字重 / 圆角 / `font:` 简写硬编码 px 检查并通过）；批 15 padding / margin / gap 间距 px 刻度归并已完成（新增 L2 大留白令牌 `--sp-lg-1..5`（48 / 56 / 64 / 72 / 80px），脚本清扫 `.vue` 与 5 个全局样式表共 71 个文件：padding / margin / gap / row-gap / column-gap / 方向简写按 4px 基准就近归并到 `--sp-1..8` 与 `--sp-lg-1..5`，负值用 `calc(var(--sp-*) * -1)`，calc/env 内嵌值同步替换；`scripts/check-ui-tokens.mjs` 新增间距硬编码 px 检查并通过）；批 16 分段控件迁移 `Segmented` 已完成（`Segmented.vue` 新增 `block` 通栏等分 prop 与 option `badge` 计数角标；`PipelineStepEditor` `.pse-seg`（needs 模式）、`TodoView` 顶栏视图切换与日历日/周/月/列表 `.td-seg` ×2、`AiJobsView` 任务筛选 `.ajl-ftab`（带计数 badge）、`MInbox` `.mi-seg`、`MTodo` `.mt-seg` 均迁移到 `Segmented`，删除 `desktop.css` `.td-seg*` / `.td-cal-seg` 与各组件局部规则；下划线页内 Tabs（`.sidebar-tab` / `.rec-tab` / `.ai-rail-tab`）、底部导航 `.m-tab`、操作/状态 chip（`.jw-chip` / `.pg-chip`）保留各页结构）；批 17 裸 `z-index` / `!important` 清零已完成（新增 L2 局部层叠令牌 `--z-local-1..1600`（`tokens/components.css`），全仓 `.vue` 与 5 个全局样式表 46 处裸 `z-index` 全部替换为 `--z-local-*` / `--z-context-menu`；清除业务侧全部 `!important`：侧栏 / AI 面板 / `DrawerShell` / `ModalShell` 改用 CSS 变量 `--sb-w` / `--ai-panel-w` / `--drawer-w` / `--modal-w` 承载动态宽度，`PipelineStepEditor` 用 `.ui-textarea.pse-karea` 提高选择器权重，`mobile.css` / `ai-chat.css` / `desktop.css` / `style.css` 直接移除；5 处 `font-family` 字面量改 `--font-sans` / `--font-mono`；门禁新增裸 `z-index` / `!important` / `font-family` 硬编码检查并通过）；M3 完成判据全部满足：§7.2 禁止项计数归零、legacy 控件类清零、`legacy/aliases.css` 删除、字号 / 字重 / 圆角 / 间距 / z-index / !important 清扫完成；剩余：M5 换皮肤验证 | §7.2 的禁止项计数归零；`desktop.css` / `mobile.css` 不再定义新令牌 |
| **M4**（已完成）Element Plus 收口与门禁 | 新增 `components/ui/DatePicker.vue` 日期选择器唯一包装（`inheritAttrs: false` + `v-bind="$attrs"` 透传原生属性，统一 v-model）；`ShareModal` 移动端表单改 `Field` / `Input` / `DatePicker` / `Button`，`TodoView` 三处 `el-date-picker` 改 `DatePicker`；新增 `styles/themes/aurora/element.css`（EP 变量映射到语义令牌）并接入 `themes/index.css`，12 条 `.el-*` 覆盖从 `style.css` / `todo.css` / `desktop.css` 迁入；新增 `frontend/scripts/check-ui-tokens.mjs` 检查硬编码颜色 / 业务侧 `<el-*>` / legacy 控件类并接入 `package.json` 的 `check:ui` 与 `build` | 业务代码 `<el-*>` / `:deep(.el-*)` 为 0；`.el-*` 覆盖只存在于 `themes/aurora/element.css`（原生控件 `:not(.el-*)` 排除式规则除外）；`pnpm build` 含门禁跑通 |
| **M5**（已完成）换皮肤验证 | 新增验证主题 `styles/themes/slate/`（`light.css` / `dark.css` / `skin.css` / `element.css` / `meta.ts`），在 `themes/index.css` 注册；`themes/registry.ts` 管理主题 / 明暗偏好与 `localStorage`；`components/shell/ThemeSwitcher.vue` 挂在 Account 弹窗中（`DefaultLayout.vue` 仅挂载该入口）；`index.html` 默认 `data-theme="aurora" data-color-scheme="auto"`，`main.ts` 启动调用 `initTheme()`；`aurora` 主题文件适配 `data-color-scheme` 显式明暗与 `data-theme` 作用域，移动分支不再泄漏到其他主题；门禁增加主题完整性校验 | 验收判据：主题切换逻辑只落在 `styles/themes/`（含 `slate/`、`registry.ts`、`index.css`）与切换入口组件（`ThemeSwitcher.vue` + Account 弹窗挂载入口），业务 `views/` 与其他 `components/` 零改动；`pnpm build` 通过（含主题完整性门禁）；无头浏览器实测 4 种主题×明暗组合、`auto` 跟随系统明暗、`localStorage` 刷新恢复均正确；`slate` 明暗两套令牌 / 皮肤覆盖完整 |

> 各阶段之间不并行改动同一批文件；每阶段完成都按 `docs/README.md` §5.2 同步根 `CHANGELOG.md`，若触发 `03` / `02` 变动同步文档。

## 9. 与现有文档的关系

- [`03-design.md`](03-design.md) §12 只保留速查与本文链接；样式约定产生冲突时以本文为准。
- [`02-functional-guide.md`](02-functional-guide.md) 描述功能与交互，不描述视觉实现。
- `frontend/prototype/` 是原型稿，不受本文约束（编写标准见 `frontend/prototype/README.md` 原型规范）；提案落地后以正式代码为准。
- 本文是规范而非实现记录：当前代码与本文的差距以 §8 阶段表跟踪，不另设偏差清单。
