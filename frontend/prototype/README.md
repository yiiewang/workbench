# Workbench 原型规范

> 适用范围：`frontend/prototype/` 下全部静态原型（含总览 `index.html`）
> 参考样板：[`jobs-list-redesign.html`](jobs-list-redesign.html)（列表页）、[`pipeline-studio-redesign.html`](pipeline-studio-redesign.html)（工作台/回放页）
> 状态：现行（2026-12-15）

## 1. 定位与边界

- 原型是**交互与视觉方案稿**：不参与构建、不被正式页面引用、不引入任何构建或运行时依赖；方案落地后以正式代码为准。
- 统一存放 `frontend/prototype/`，**不放进 `docs/` 或其他目录**；文件平铺，不建子目录。
- 文件名用 `kebab-case` 的主题语义名，**不带 `-prototype` 后缀**（如 `run-view.html`、`inbox.html`）。
- 已被新方案完全取代的原型可直接删除，但要同步清理全仓引用；有追溯价值的历史稿保留，并在 `index.html` 标注状态。
- **全站基线 vs 专题原型**：`desktop-ui*.html` 只维护基础视觉与通用页面（全站基线），12-10 后的改版（任务列表、编排工作台、运行视图、收件箱、管理侧栏等）以各自独立专题原型为准，**不要求回写基线**；专题方案落地并稳定后，可在基线下次大版本时再评估合并。

## 2. 文件结构（头部固定）

单文件自包含，头部顺序与样板一致：

```html
<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>模块 · 页面/主题原型</title>
<!--
  静态原型（不参与构建、不被页面引用）。
  目的 / 场景：一句话说明要解决什么。
  对照实现：frontend/src/...（如有）
-->
<style>
  ...
</style>
</head>
<body>
  ...
<script>
  ...
</script>
</body>
</html>
```

强制要求：

- **零外部依赖**：CSS、JS、图标（内联 `<svg>`）、示例数据（内联常量）全部写在同一文件里。禁止外链样式表 / 脚本 / 字体 / 图片，禁止 CDN、Vue/React/Tailwind 等框架，禁止 `iframe`（编辑器预览器不加载外链、会拦截 `iframe`）。
- **不连真实后端**：交互用本地 `state` 模拟，可用 `toast('原型：…')` 提示本原型范围外的跳转。
- **CSS 按区块组织**：`外壳 → 主体 → 浮层 → 响应式`，区块间用注释分隔；不需要合并页式的 `.pN` 作用域前缀（目录内每个文件相互独立）。
- 文件超过千行时保持格式稳定，不压缩成一行，便于评审 diff。

## 3. 视觉与令牌

- `:root` 开头集中声明令牌（背景 / 面板 / 文字 / 边框 / 强调 / 状态 / 字体 / 阴影），规则里只引用变量，不散落魔法色值。
- 颜色、字体、圆角、阴影、间距与**当前正式实现**对齐（参考 `frontend/src/styles/tokens/` 与主题令牌），不自造与实现冲突的视觉语言；纯探索性方案可在原型内单独声明并在 `index.html` 描述中注明。
- 字体栈统一：

  ```css
  font: 13px/1.55 -apple-system, BlinkMacSystemFont, "PingFang SC", "Microsoft YaHei", system-ui, sans-serif;
  --mono: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  ```

- 间距 / 圆角 / 字号尽量落在 2px 步进上；阴影柔和（如 `0 1px 2px rgba(16,43,39,.05), 0 4px 14px rgba(16,43,39,.05)`），不使用重投影。
- 交互元素必须有 `hover` / `focus-visible`（强调色 outline）/ `active` / `disabled` 态；禁止只给鼠标不加键盘焦点。
- 纯图标按钮必须带 `title` 或 `aria-label`；装饰性图标加 `aria-hidden="true"`。
- 全局重置最小化：`*{box-sizing:border-box}`、`html,body{margin:0}`，不要引入会污染宿主页面的全局选择器（原型也是独立页面，但保持克制）。

## 4. 结构与交互（对齐真实外壳）

- 桌面端原型按真实布局组织：**全局 Activity Bar（56px）+ 页面侧栏（如 AI JOBS 204px）+ 主区**；顶栏包含页面名、`LOCAL PROTOTYPE` 徽标、相关原型互跳链接（`.top-link`，相对路径 `./other.html`）。
- 使用语义标签：`nav` / `aside` / `header` / `main` / `section`；可点击元素用 `<button type="button">` 或 `<a>`，不用 `div onclick`。
- 无障碍与键盘：
  - 导航区加 `aria-label`；
  - Tab 组用 `role="tablist"` / `role="tab"` + `aria-selected`；
  - 开关用 `aria-pressed` 或 `aria-checked`；
  - 行 / 卡片级点击项支持 `Enter` / `Space`（样板 `jobs-list-redesign.html` 的行选择实现）。
- **数据驱动渲染**：交互状态集中放在单个 `state` 对象中，由 `renderSidebar()` / `renderList()` / `renderRight()` 等渲染函数按状态重绘；禁止在 HTML 里手写大量重复节点。
- 所有交互都要有反馈：能跳的跳转（相关原型互跳），超出范围的动作弹 `toast('原型：…')`；**不留死按钮/死链接**。
- 动态拼接 HTML 时必须转义用户可见文本（`esc()`），数值/样式值走白名单。
- 桌面全屏外壳（`height:100vh; overflow:hidden`）内部滚动，页面本身不出现双滚动条。

## 5. 响应式

- 以 **1440×900** 为基准完整呈现；至少覆盖桌面窄屏与移动端的降级断点（样板为 `1180 / 900 / 720 / 640`）。
- 窄屏下侧栏收成图标列或隐藏、固定列收窄或隐藏、右栏下移/折叠；**任何宽度都不出现横向滚动条**（移动端原型本身按移动宽度设计）。
- 不使用 `iframe` 或脚本伪造视口；在编辑器窄预览面板里打开时，关键内容仍可读、可滚动，不应白屏或严重错位。

## 6. 元信息与标注

- 每个原型至少能回答三件事：**看什么（标题/目的）、对照哪里（`对照实现` 注释）、相关原型在哪（顶栏互跳）**。
- 需要评审的布局尺寸 / 间距，用**默认关闭**的标注开关叠加展示（如 `inbox.html` 的间距勾选框），不要写死在页面文案里。
- 原型与实现的差异记录放 `parity-audit.md`，原型文件内不重复维护差异表。

## 7. 总览与目录维护

- 新增、重命名、删除原型时，**必须同步** `frontend/prototype/index.html`：分组、标题、描述、文件链接；`index.html` 是轻量导航页，只放卡片与链接，不内联其它原型的 HTML/CSS。
- 所有导航链接使用 `./<file>` 相对路径，提交前确认目标文件存在。
- 原型落地正式代码后：在 `index.html` 卡片描述中标注「已落地」；同名视觉稿若仍被文档引用则保留，彻底被新原型取代时删除并更新引用。
- 全仓路径引用（`docs/`、代码注释、README）同步更新；变更记入根 `CHANGELOG.md`，文档结构变化按 `docs/README.md` 规则登记。

## 8. 交付自检清单

- [ ] 头部齐全：`doctype`、`charset`、`viewport`、`title`、说明注释
- [ ] 单文件自包含：无外链资源、无 `iframe`、无网络请求、无构建依赖
- [ ] 浏览器直接打开无 console 报错；所有按钮 / 链接有响应
- [ ] 1440×900 与移动宽度下无横向溢出；关键交互可键盘操作
- [ ] `index.html` 已收录且描述准确；互跳链接有效
- [ ] 命名符合规范；全仓旧路径引用已清理
- [ ] `CHANGELOG.md` 已记录变更（文档类改动同步 `docs/README.md`）
