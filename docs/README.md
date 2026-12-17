# Workbench 文档中心

> 文档版本：`docs v3.06`｜ 更新日期：2026-12-15 ｜ 状态：现行
> 本文件是 `docs/` 的 **00 号入口**：统一组织全部文档，定义编号规则、目录结构、版本说明、更新记录与维护规范。

## 1. 文档编号规则

| 规则 | 说明 |
|---|---|
| 主文档 | 文件名 `NN-name.md`，`NN` 为两位序号，按**阅读顺序**排列；序号即文档清单中的编号 |
| 入口 | `README.md` 固定为 **00**（GitHub 自动展示入口，故不加数字前缀） |
| 章节 | 文内用 `## N.` / `### N.M` 编号；跨文档引用写作「`NN-name.md` §N.M」 |
| 新增文档 | 优先**追加末尾序号**（插入中间会导致全量链接改写）；新增后同步本文件 §2/§3/§4 与根 `CHANGELOG.md` |

## 2. 目录结构与导航

```
workbench/
├── README.md                       # 快速上手、配置速查、功能概览、部署安全
├── CHANGELOG.md                    # 变更记录（Keep a Changelog）
└── docs/
    ├── README.md                   # 00 文档中心（本文件）
    ├── 01-getting-started.md       # 01 快速开始
    ├── 02-functional-guide.md      # 02 功能说明
    ├── 03-design.md                # 03 软件设计
    ├── 04-build-and-release.md     # 04 构建与发布
    ├── 05-operations.md            # 05 配置与运维
    ├── 06-schedule-executable-design.md  # 06 定时任务可执行对象设计
    ├── 07-ai-capability-benchmark.md # 07 AI 助手能力对标与演进路线
    ├── 08-aijob-notify-audit-design.md # 08 定时任务结果投递与审计设计
    ├── 09-agent-capability-design.md  # 09 AI Agent 能力设计
    ├── 10-inbox-design.md          # 10 站内信：通知与收件箱设计
    ├── 11-ui-design-system.md      # 11 UI 设计系统规范
    └── 12-pet-design.md            # 12 桌面宠物设计
```

> 静态原型统一存放在根目录 `frontend/prototype/`（含总览 `index.html`、各独立原型与编写规范 `README.md`），不再放入 `docs/`。

| 序号 | 文档 | 读者 | 内容 | 何时读 |
|:---:|---|---|---|---|
| 00 | [`README.md`](README.md) | 全体 + 维护者 | 导航、编号规则、版本、更新记录、维护规范、偏差清单 | 找文档、更新文档、发布前核对 |
| 01 | [`01-getting-started.md`](01-getting-started.md) | 使用者、部署者 | 环境、构建启动、首次超管初始化、登录、SPA 路由注册、公网部署 | 第一次部署 |
| 02 | [`02-functional-guide.md`](02-functional-guide.md) | 使用者 | 功能地图、场景/流程/输入输出/参数/限制、能力矩阵、FAQ、术语表 | 用功能、查参数、排查现象 |
| 03 | [`03-design.md`](03-design.md) | 开发者 | 架构、模块划分、关键流程、数据模型、接口/SSE、安全模型、扩展点、设计取舍 | 改代码、做方案评审 |
| 04 | [`04-build-and-release.md`](04-build-and-release.md) | 开发者、发布者 | 工具链、Makefile target、构建约束、质量门禁、xgo 打包、发布流程、构建故障 | 构建、发版、排查编译问题 |
| 05 | [`05-operations.md`](05-operations.md) | 运维、开发者 | 配置与合并语义、启用矩阵、**RAG 索引运维**、备份、迁移、日志、故障排查 | 配置、升级、索引清理、线上排查 |
| 06 | [`06-schedule-executable-design.md`](06-schedule-executable-design.md) | 开发者 | 设计决策记录：定时任务四种执行对象、target 归一化、调度收敛、静态预授权、迁移 000022–000027；顶部标注现行状态 | 评审调度方案、追溯 P0/P1/P2 决策 |
| 07 | [`07-ai-capability-benchmark.md`](07-ai-capability-benchmark.md) | 开发者 | 对标 CodeBuddy 5.0：六项演进候选（会话轨迹、用量分项、长会话压缩、对话级权限档、Fork、全文检索）、现状核对、优先级、不采纳清单、待确认项 | 规划 AI 助手演进、评估是否引入某项能力 |
| 08 | [`08-aijob-notify-audit-design.md`](08-aijob-notify-audit-design.md) | 开发者 | 定时任务结果投递：默认站内信 + 审计日志、邮件仅在流程定义 `tool/send_email` 或任务显式开启时发送；数据模型、执行链路改动、接口、前端入口、分期与验收 | 评审通知/审计方案、实现 P0–P2 |
| 09 | [`09-agent-capability-design.md`](09-agent-capability-design.md) | 开发者 | AI Agent 能力设计：一个执行体、四类原语（感知/计算/写/记忆）、三种使用姿势、发散性的来源与约束、设计判据（能力 vs 功能）、现状对照与已回收的功能化设计 | 评审 agent 能力、决定要不要新增工具 |
| 10 | [`10-inbox-design.md`](10-inbox-design.md) | 开发者 | 站内信的通知面与收件箱面拆分：通知 vs 收件箱的定义、四层断层与根因（证据不可寻址）、三层连续交互、字段与 `link` 契约、`/runs/:id` 与 `/inbox` 路由、接口扩展、分期验收 | 评审站内信体验、改造收件箱或运行落地页 |
| 11 | [`11-ui-design-system.md`](11-ui-design-system.md) | 开发者 | UI 设计系统规范：五层结构与单一事实源、令牌契约与现状映射、基础组件清单与契约、主题/换肤机制、命名与作用域、禁止项与门禁、M0–M5 迁移路线 | 写页面样式、抽取基础组件、换皮换 UI、评审前端改动 |
| 12 | [`12-pet-design.md`](12-pet-design.md) | 开发者 | 桌面宠物（2D）：`PetLayer` 与 `Pet2D` 职责边界、位置/行为控制权、漫游/菜单/音效/避让/可见性交互规则、当前默认角色三花小猫（依据用户参考图制作）的设计方案/素材规范与验收、文档目录结构与第三方素材隔离要求 | 评审或实现桌面宠物 |

| 状态 | 含义 | 处理 |
|---|---|---|
| 现行 | 与当前代码一致，随功能变更同步更新 | 按 §5 触发规则维护 |

**事实优先级**：代码 → `02` / `03` / `04` / `05` → 本文件偏差清单 → 根 `README.md`。冲突时以代码为准并登记到 §6。

## 3. 版本说明

### 3.1 版本规则

- 文档版本独立编号 `docs vMAJOR.MINOR`，与代码 SemVer 解耦，但**必须记录对应代码基线**。
- `MAJOR`：文档结构重组（拆分/合并/重命名/编号变更）；`MINOR`：内容增补、事实修正、偏差清理。
- 根 `CHANGELOG.md` 的 `[Unreleased]` 是每个**代码变更**的唯一记录入口；本文件 §4 只记录**文档自身的变更**。

### 3.2 当前基线

| 项 | 值 |
|---|---|
| 文档版本 | `docs v3.06`（2026-12-15；M5 换皮肤验证完成，新增 slate 主题与 ThemeSwitcher） |
| 代码基线 | `v1.4.2`（发版基线）+ 迁移 `000007`–`000013`（000007 会话摘要、000008 标签、000009 精确提醒、000010 站内信与审计、000011 重复规则、000012 审计分类/网段、000013 审计目标名） |
| 工作树增量 | 预览面统一（行号/JSON/XML/Markdown 共用 `pv-*` 操作区，信息进状态栏，关联任务收进状态栏悬框）；SVG MIME 修复；无扩展名文件走代码预览；配置统一 `${VAR}` 引用环境变量；`notify_user` / `send_email` 共用发信核心、邮件模板统一为信件式；AI 工具层单条查询 / 三档读取 / 产出回传 / 超限降级；LLM 底座 `maxRounds` 与 `reasoning` 自省；`list_tasks` 过滤翻页；任务「全天」开关；平板顶栏操作组换行 |
| 撰写结束后新增 | 000021 已纳入 v2.3；000022–000026 随定时任务改造纳入；000027 随 v2.4 模板移除纳入；SSE 进度流与两处修复随 v2.5 纳入；AI 提示词工具白名单与 Agent 循环随 v2.6 纳入；信件式结果邮件与 AI 排版随 v2.7 纳入；trace / 上下文分项 / 长会话压缩 / DAG 动效随 v2.8 纳入；写工具会话级放行随 v2.9 纳入；编排 llm 步流式化与步骤日志随 v2.10 纳入；站内信 / 全平台审计 / 桌面工作台随 v2.11 纳入；Todo 四类日历视图与手势、README 目标名（000013）、提醒规则统一随 v2.12 纳入；`notify_user` / `send_email` 发信路径与邮件模板统一随 v2.16 纳入；AI 工具层三档读取与编排产出回传随 v2.17 纳入；`list_tasks` 过滤翻页、全天开关与平板顶栏随 v2.18 纳入。`07` 的 3.5 Fork 会话与 3.6 历史提问全文检索仍待做 |
| 最近已发布版本 | `v1.4.2`（2026-12-02） |
| 数据库迁移基线 | `000029_inbox_outcome`（29 个版本 / 58 个脚本；`000001`–`000006` 为按域合并的 baseline，`baselineVersion = 6`） |
| 内置 AI 工具 | 20 个入口（含 `run_pipeline`、`run_job`；11 个需审批） |
| SSE 自定义事件 | AI 对话流 9 类（含 `run_id`、`trace`）；另编排进度流 `progress` / `log` / `end` / `error` |
| 运行时 | Go 1.25.0、`CGO_ENABLED=1`、tag `sqlite_fts5`；Vue 3 + Vite 5；SQLite WAL |

### 3.3 基线策略

重建后采用**以眼前代码为准**：已提交的 HEAD 内容全部纳入；工作树中已调研确认、且具备迁移/测试/`CHANGELOG` 条目的未提交变更也纳入正文，并在 §3.2「工作树增量」显式标注，避免文档因排除 WIP 而反复滞后。**撰写结束后新出现的变更不追写正文**，一律登记为 §6 的待同步项，下一轮按 §5.2 统一纳入——代码并行开发期间，文档基线以批次为单位锁定，避免与进行中的特性互相追赶。若某变更被回滚，按 §5.2 同步回退并更新本表。`docs v2.2` 已按此规则把上一批登记的待同步项统一纳入正文，当前基线对应一次干净的工作树。

## 4. 文档更新记录

| 版本 | 日期 | 变更 | 对应代码基线 |
|---|---|---|---|
| `docs v3.06` | 2026-12-15 | **M5 落地后同步 `11-ui-design-system.md`**：头部状态改为 M1–M5 全部完成；§1 现状更新；§2.2 主题树补 `registry.ts` 与 `slate/`；§5.2 补 M5 验证落地与无头浏览器实测结果；§6.1 登记 `.theme-` 前缀；§7.2 主题完整性校验已实现；§8 M5 标为已完成。仅文档，代码改动见根 `CHANGELOG.md` | 同一代码基线 + 工作树 |
| `docs v3.05` | 2026-12-15 | **M3 批 17 落地后同步 `11-ui-design-system.md`**：头部状态去掉 M3 剩余项；§1 现状说明补 M3/M4 完成、只剩 M5；§3.3 层级行补 L2 `--z-local-1..1600`；§8 M3 标为已完成并追加批 17（46 处裸 z-index 令牌化、业务侧 !important 清零、门禁扩展）。仅文档，代码改动见根 `CHANGELOG.md` | 同一代码基线 + 工作树 |
| `docs v3.04` | 2026-12-15 | **M3 批 16 落地后同步 `11-ui-design-system.md`**：§4.1 `Segmented` 补 `block` / `badge` API 与已迁移 / 保留清单；§8 M3 进度追加批 16（Todo / AiJobsView / PipelineStepEditor / MInbox / MTodo 分段控件迁移），剩余裸 z-index / `!important` 清零与 M5。仅文档，代码改动见根 `CHANGELOG.md` | 同一代码基线 + 工作树 |
| `docs v3.03` | 2026-12-15 | **新增 `12-pet-design.md`（桌面宠物设计稿，未实现）**：Web 内嵌 3D（Three.js + GLB）、全视口漫游与点击/拖拽/双击/右键交互、本地行为状态机、AI 自主思考（事件驱动 + 45–90 秒周期自省、5 分钟冷却与打扰预算、`POST /api/pet/think`、白名单 JSON 动作协议、隐私只传统计摘要）、前后端模块拆分、M0–M3 分期验收与待确认项；§2 目录树与编号表收录本文 | 同一代码基线 + 工作树 |；M1 已落地（`PetLayer.vue` + Three.js 动态加载 + 占位 GLB 机器人 + 设置持久化，默认关闭，无 WebGL 降级 SVG）；新增水豚吉他手占位 GLB `pet-capybara.glb` 与角色切换（机器人 / 水豚），并记录忍者猫 / 水豚 / 机器人角色候选；AI 对话头部新增桌面宠物设置按钮，宠物避让 AI 面板/右下角 FAB（`--z-pet: 890`）；宠物升级写实 CC0 小猫/水豚 GLB 与 PBR 写实渲染（默认小猫）；写实模型接入顶点着色器程序化四足步态/头尾/呼吸形变；补齐写实猫骨骼动画/物理碰撞/剧幕/AI 行为剧本完整设计（M1.5–M5）；M1.5 已落地（`rig-cat-glb.py` 程序化绑骨 22 骨 + 11 动画 + AnimationMixer + 360° 朝向 + 检视/跳/扑/炸毛）；宠物 P0 行为交互已对齐规格（鼠标视线追踪/猫叫/双击跳/随机活动/16 段动画），灰白虎斑正式 GLB 待替换
| `docs v3.02` | 2026-12-15 | **M3 批 15 落地后同步 `11-ui-design-system.md`**：§3.3 间距行补 L2 大留白令牌 `--sp-lg-1..5`；§7.2 门禁口径补 padding / margin / gap 检查；§8 M3 进度追加批 15（71 个文件间距 px 归并到 `--sp-*`，负值 calc 化）与剩余 Tabs/Segmented/Chip。仅文档，代码改动见根 `CHANGELOG.md` | 同一代码基线 + 工作树 |
| `docs v3.01` | 2026-12-15 | **M3 批 14 落地后同步 `11-ui-design-system.md`**：§3.3 字号行补 L2 展示型字号 `--fs-display-sm/md/lg`；§7.2 门禁口径补字号 / 字重 / 圆角 / `font:` 简写检查；§8 M3 进度追加批 14（63 个文件字号 / 字重 / 圆角令牌化、`--modal-sheet-r`、`print.ts` 打印样式令牌化与说明）与剩余 Tabs/Chip、padding/margin/gap 间距归并。仅文档，代码改动见根 `CHANGELOG.md` | 同一代码基线 + 工作树 |
| `docs v3.00` | 2026-12-15 | **M3 批 13 落地后同步 `11-ui-design-system.md`**：§4.1 `IconButton` 增补 `plain` prop；§8 M3 进度追加批 13（流水线 / ToolCallList / AdminSidebar / 移动端 8 个页面按钮迁 `Button` / `IconButton`，移除 `mobile.css` 与 `ai-chat.css` 对应规则，`MHome` `.m-btn` 改名 `.m-cta`）与剩余 Tabs/Segmented/Chip、px 刻度清单。仅文档，代码改动见根 `CHANGELOG.md` | 同一代码基线 + 工作树 |
| `docs v2.99` | 2026-12-15 | **M3 批 12 落地后同步 `11-ui-design-system.md`**：§8 M3 进度追加批 12（`.pv-btn` / `.ai-icon-btn` / `.btn-download` / `.btn-return` / `.rv-ghost` / `.mail-link` 迁移到 `Button` / `IconButton`；删除对应全局与 scoped 样式；`print.ts` 隐藏选择器改 `.ui-btn`）与剩余页面自有按钮清单。仅文档，代码改动见根 `CHANGELOG.md` | 同一代码基线 + 工作树 |
| `docs v2.98` | 2026-12-15 | **M4 收口落地后同步 `11-ui-design-system.md`**：头部状态补 M4；§2.2 主题树补 `aurora/element.css`；§4.3 更新 `<el-*>` 仅限 `components/ui/`（新增 `DatePicker`）、EP 变量映射与 `.el-*` 覆盖迁入 `element.css`、门禁脚本 `check-ui-tokens.mjs` 接入构建；§8 M3 剩余去掉 M4、M4 标为已完成并写入判据。仅文档，代码改动见根 `CHANGELOG.md` | 同一代码基线 + 工作树 |
| `docs v2.97` | 2026-12-15 | **M3 批 11 落地后同步 `11-ui-design-system.md`**：§4.1 `DataTable` 补 `rowClass` prop 与收件箱 / 审计 / 邮件三表已迁移；§8 M3 进度追加批 11（三表迁 `DataTable`、三处旧 `.spinner` 迁 `Spinner`、删除 `style.css` / `desktop.css` 中已无引用的 legacy 控件与表格样式）。仅文档，代码改动见根 `CHANGELOG.md` | 同一代码基线 + 工作树 |
| `docs v2.96` | 2026-12-15 | **M3 批 10 落地后同步 `11-ui-design-system.md`**：§8 M3 进度追加批 10（`PipelineStepEditor` / `AdminView` / `AiJobsView` 迁移到基础组件；全仓 `.vue` 已无 `.btn` / `.icon-btn` / `.pill` / `.form-input` / `.switch` 全局类引用；剩余 `.data-card` / `.data-table` 迁 `DataTable`、全局 legacy 样式清理、px 刻度、M4）。仅文档，代码改动见根 `CHANGELOG.md` | 同一代码基线 + 工作树 |
| `docs v2.95` | 2026-12-15 | **M3 批 9 落地后同步 `11-ui-design-system.md`**：§8 M3 进度追加批 9（HomeView / TodoView / AuditPane / InboxPane 迁移到 `Button` / `IconButton` / `Tag` / `Input` / `Select`；`Tag` 新增 `--tag-dot-color`；剩余 `AdminView` / `AiJobsView` / `PipelineStepEditor` 与 `DataTable` 迁移）。仅文档，代码改动见根 `CHANGELOG.md` | 同一代码基线 + 工作树 |
| `docs v2.94` | 2026-12-15 | **M3 批 8 落地后同步 `11-ui-design-system.md`**：§8 M3 进度追加批 8（14 个文件的全局 `.btn` / `.icon-btn` / `.pill` / `.form-input` 迁移到 `Button` / `IconButton` / `Tag` / `Textarea`，移除 `PipelineRunsView` 局部 `.pill`），剩余 7 个文件清单与页面自有按钮类。仅文档，代码改动见根 `CHANGELOG.md` | 同一代码基线 + 工作树 |
| `docs v2.93` | 2026-12-15 | **M3 批 7b 落地后同步 `11-ui-design-system.md`**：更新头部状态（M3 令牌迁移与去硬编码已落地）、§1 现状说明、§2.2 目标树（`legacy/aliases.css` 已删）、§2.3 现行加载顺序（去掉别名层）、§3.2 旧令牌映射表说明、§8 M3 进度追加批 7b（`desktop.css` 去硬编码 + 删除 `legacy/aliases.css`）。仅文档，代码改动见根 `CHANGELOG.md` | 同一代码基线 + 工作树 |
| `docs v2.92` | 2026-12-15 | **M3 批 7a 落地后同步 `11-ui-design-system.md`**：§8 M3 进度追加批 7a（`style.css` / `mobile.css` / `todo.css` / `ai-chat.css` 去硬编码与旧令牌；新增 `--c-backdrop*` / `--c-scroll-shadow` L2 令牌）。仅文档，代码改动见根 `CHANGELOG.md` | 同一代码基线 + 工作树 |
| `docs v2.91` | 2026-12-15 | **M3 批 6 落地后同步 `11-ui-design-system.md`**：§8 M3 进度追加批 6（移动端 8 个视图 + HomeView / LoginView / AdminView 迁移；新增 `--sh-soft`；`.vue` 内颜色字面量与旧令牌清零）。仅文档，代码改动见根 `CHANGELOG.md` | 同一代码基线 + 工作树 |
| `docs v2.90` | 2026-12-15 | **M3 批 5 落地后同步 `11-ui-design-system.md`**：§8 M3 进度追加批 5（编辑器 7 个组件 + MarkdownToc 迁移；语法高亮改 `--hl-*`；新增皮肤令牌 `--skin-media-bg`；打印样式不纳入换肤层）。仅文档，代码改动见根 `CHANGELOG.md` | 同一代码基线 + 工作树 |
| `docs v2.89` | 2026-12-15 | **M3 批 4 落地后同步 `11-ui-design-system.md`**：§8 M3 进度追加批 4（定时任务 / 管线编辑器 / Todo 8 个文件迁移；新增 L2 流程图类别色 `--pipe-cat-*` 与阴影 `--sh-thumb` / `--sh-drop`，步骤类别色板三处统一复用 `--pipe-kind-*`）。仅文档，代码改动见根 `CHANGELOG.md` | 同一代码基线 + 工作树 |
| `docs v2.88` | 2026-12-15 | **M3 批 3 落地后同步 `11-ui-design-system.md`**：§8 M3 进度追加批 3（AI 域 / 收件箱 / 审计 / 运行视图 13 个文件迁移；L2 步骤类别色板 `--pipe-kind-*` 与皮肤令牌 `--skin-ai-grad` 新增）。仅文档，代码改动见根 `CHANGELOG.md` | 同一代码基线 + 工作树 |
| `docs v2.87` | 2026-12-15 | **M3 批 2 落地后同步 `11-ui-design-system.md`**：§8 M3 进度追加批 2（`components/modal/` 五个组件去硬编码并迁移到 Button / IconButton / Input / Switch；`ShareModal` 移动端 `el-*` 留待 M4）。仅文档，代码改动见根 `CHANGELOG.md` | 同一代码基线 + 工作树 |
| `docs v2.86` | 2026-12-15 | **M3 批 1 落地后同步 `11-ui-design-system.md`**：§4.1 `ConfirmHost` 行更新为文案色 `--c-text` + 按钮已改 `Button`（secondary / danger / primary）；§8 M3 标为进行中并记录批 1 完成范围（App / DefaultLayout / 6 个侧栏组件 / NotificationCenter / TabBar / FileContextMenu / ConfirmHost，`--ntf-*` 与头像 / 新建按钮装饰令牌迁入 `themes/aurora/skin.css`）与剩余域。仅文档，代码改动见根 `CHANGELOG.md` | 同一代码基线 + 工作树 |
| `docs v2.85` | 2026-12-15 | **原型与已完成文档清理**：7 个原型从 `docs/` 迁至 `frontend/prototype/`（inbox / run-view / notify-email / admin-sidebar / member-features / jobs-list-redesign / pipeline-studio-redesign），删除已被取代的 `pipeline-editor-prototype.html`；删除已全部落地的 `pipeline-primitive-components-design.md` 与 `platform-improvement-suggestions.md`；同步更新 `02` / `03` / `10` / `11` 及两处代码注释中的原型路径 | 同一代码基线 + 工作树 |；同批统一原型命名（去掉 `-prototype` 后缀）、把 `frontend/prototype/index.html` 重写为分组导航页并同步根 `README.md` 原型说明；同批按 `frontend/prototype/README.md` 原型规范统一存量 18 个原型的头部注释 / viewport / 返回总览入口，并在总览页标注「现行 / 已落地」状态；移动端旧稿删除并把 `mobile-ui-v2.html` 重命名为 `mobile-ui.html`
| `docs v2.84` | 2026-12-15 | **M2 完成，同步 `11-ui-design-system.md`**：头部状态更新为 M1 / M2 已落地；§4.1 补 P1 组件（Select / Segmented / Empty / Spinner / DataTable / Tooltip / Popover）实际 props 与实现方式，更新 `PromptModal`（已去 `<el-*>`）与 `CcTokenInput`（颜色 / 阴影 / 圆角已令牌化）；§8 M2 标为已完成并写入判据（`components/ui/` 内 hex / rgb / 旧变量为 0）。仅文档，代码改动见根 `CHANGELOG.md` | 同一代码基线 + 工作树 |
| `docs v2.83` | 2026-12-15 | **M2 批 1 落地后同步 `11-ui-design-system.md`**：§2.2 目标树补 `tokens/components.css`；§2.3 现行加载顺序补 L2 组件令牌文件；§4.1 组件清单把 P0 全部组件（Button / IconButton / Input / Textarea / Field / Tag / Card / Toast+useToast / Switch）及 `ModalShell` / `DrawerShell` / `ConfirmHost` 色值清理标为已有并写明实际 props；§8 M2 标为进行中（P0 完成、P1 Select / Segmented / Empty / Spinner / DataTable / Tooltip 待做）。仅文档，代码改动见根 `CHANGELOG.md` | 同一代码基线 + 工作树 |
| `docs v2.82` | 2026-12-15 | **M1 令牌收口落地后同步 `11-ui-design-system.md`**：状态更新为「M1 已落地」；§2.2 目标树补 `aurora/mobile.css`（移动端色板分支）；§2.3 现行加载顺序改为 `main.ts` 新顺序；§4.3 / §6 说明移动端色板以 `.m-app, .aurora-theme` 作用域分支承接、`ModalShell` 的 `.aurora-theme` 补丁推迟到 M3 删除；§8 M1 标为已完成并写入验收（无头 Chrome 3366 个令牌计算值 0 差异 + `npm run build` 通过）。仅文档，代码改动见根 `CHANGELOG.md` | 同一代码基线 + 工作树 |
| `docs v2.81` | 2026-12-15 | **新增 `11-ui-design-system.md`（UI 设计系统规范）**：五层结构与单一事实源（L0 原始色板 → L1 语义令牌 → L2 组件令牌 → L3 基础组件 → L4 业务组件/页面）、现状基线（72 个 `.vue` / 58 个 scoped / 48 文件 358 处 hex / 332 处 rgba / 3514 处 px / 3 套令牌并存 / 3 个 `.vue` 直接用 Element Plus）、L1 令牌契约与 `--dw-*`/旧变量去向映射、基础组件清单与通用契约（variant/size/状态/无障碍/Element Plus 规则）、主题模型（`<html data-theme>` + `styles/themes/<name>/`）与换肤验收判据、10 条禁止项、检查脚本口径与自检清单、M0–M5 迁移路线。`03` §12 精简为速查表并链接本文；本文件 §2/§3.2/§5.2/§4 同步；仅文档，不改代码 | 同一代码基线 + 工作树 |
| `docs v2.80` | 2026-12-10 | **`DrawerShell` 默认宽度改为视口 30%**：新增 `widthRatio`（默认 0.3），未拖拽时随窗口缩放，拖过左边缘后转成固定像素并记忆（`storage-key`，下限 320px、上限 960 且不超视口 -80px）；邮件与收件箱两处不再写死 560。同批修暗色透明度：抽屉底色 `--dw-card`（暗色下是 `rgba(255,255,255,.05)`）→ 不透明的 `--dw-screen`。`02` §10.2.1、`03` §12.4 同步 | 同一代码基线 + 工作树 |
| `docs v2.79` | 2026-12-10 | **运行视图节点详情落地原型**：右栏与流程图按 6:4 分配且左边缘可拖（拖后转像素、记忆 `wb-run-insp-w2`，下限 320px、上界 60% 宽且给画布留 420px）；`参数 with` 折叠成一行摘要、点开才展开；字段改两列网格（能力｜状态 / 条件｜重试 / 依赖跨列）；输出按 `outputMode` 分流（字符串走 `renderMarkdown` + `.ai-md`，错误/进度/非字符串仍等宽 pre）；输出与日志改 `flex:1` 各自滚动；`.run-scroll` 补 12px 上内边距。`02` §9 运行视图行同步为已实现 | 同一代码基线 + 工作树 |
| `docs v2.78` | 2026-12-10 | **新增原型 `docs/run-view-prototype.html`（未实现）**：针对节点详情栏过窄、输出不渲染 markdown、参数 with 吃高度三处问题给出排布——右栏 280 → 380px 且可拖（320–560，记忆 `wb-run-insp-w`）、`with` 折叠为一行、输出走 `renderMarkdown` + `.ai-md`、kv 改两列网格；含标注开关与折叠演示。`02` §9 运行视图行指到该原型并标注「尚未实现」 | 同一代码基线 + 工作树 |
| `docs v2.77` | 2026-12-10 | **收件箱列表与审计 / 邮件记录同构**：工具条（筛选 + 计数）→ `.inb-card` 表格（状态 / 标题 / 摘要 / 来源 / 时间，摘要单行省略、未读圆点 + 加粗）→ 点行 `DrawerShell` 抽屉（正文 markdown + 运行证据 + 回复/重跑/查看运行/归档）；侧栏从筛选器改为计数与说明。原型 `docs/inbox-prototype.html` 同步改为表格 + 抽屉并保留间距标注；`02` §10.1、`10` §7 更新 | 同一代码基线 + 工作树 |
| `docs v2.76` | 2026-12-10 | **新增原型 `docs/inbox-prototype.html`**：并排对比「现状 / 方案 A 调数值 / 方案 B 信息前置」三种收件箱消息行排布，可切换间距标注（页签→列表 14px、标题→摘要 5px、摘要→标签 7px、详情顶部 16px、证据块 14/16px、正文→动作 20px），并给出「摘要由后端按结果类型派生」的规则表。同批修线上间距：`.inbox-body` 上内边距 0 → 12px，行内 12/11px、摘要 11.5px；`02` §10.1、`10` §7 指到原型，§2 目录树收录 `inbox-prototype.html` 与 `notify-email-prototype.html` | 同一代码基线 + 工作树 |
| `docs v2.75` | 2026-12-10 | **收件箱详情类名冲突**：正文用了 `.d-body`，与 `desktop.css` 里外壳的 `.d-shell .d-body { display:flex }` 撞名，导致 h2 / 列表 / 段落被排成三列。收件箱详情内部类统一改为 `inb-` 前缀（`.inb-body` / `.inb-head` / `.inb-scroll` / `.inb-evi*` / `.inb-steps` / `.inb-tag`）；`03` §12.4 补「不要用 `.d-*` 前缀」的约定 | 同一代码基线 + 工作树 |
| `docs v2.74` | 2026-12-10 | **新增全局抽屉 `components/ui/DrawerShell.vue`**：贴右滑出、ESC/遮罩关闭（与 `ModalShell` 共用 `escStack`）、左边缘拖拽改宽并由 `storage-key` 记忆（默认 560px、360–960px 且不超视口 -80px），窄屏铺满。邮件详情改用它并让正文走 `renderMarkdown` + `.ai-md`（标题/表格/代码块正常显示），删除 AuditPane 自带的 `.mail-drawer*` 与 640px 媒体查询。`02` §10.2.1、`03` §12.4 同步 | 同一代码基线 + 工作树 |
| `docs v2.73` | 2026-12-10 | **任务详情支持复制引用**：编辑弹窗头部新增 `ID: <id>` 胶囊，点开可「复制标题和链接」（`标题 <站点>/todo?task=<id>`）或「复制 ID」；只对已有任务显示，点菜单外收起。`02` §7.3 补「任务引用」一行 | 同一代码基线 + 工作树 |
| `docs v2.72` | 2026-12-10 | **收件箱与审计合并为「消息与记录」一页三页签**：`/inbox` 承载 收件箱 / 审计日志 / 邮件记录，`views/AuditView.vue` 降级为 `components/audit/AuditPane.vue`（去掉自带头部与页签，`defineExpose` 供外层刷新/导出，按 `pane` 懒加载），`InboxSidebar` 按页签切换筛选与说明，活动栏去掉「审计」入口、`/audit` 改为重定向 `/inbox?tab=logs`。同批修布局：收件箱右栏改为「头部固定 + 内容与动作同滚动」，详情宽度固定 520px、选中态加强、失败计数 0 不标红；运行页右栏空态显示运行摘要并默认选中失败/末步，日志区高度可拖拽并记忆，流程图按可用空间等比放大（0.05 步进、上限 1.5×，放不下仍滚动不缩小）。二轮再调收件箱详情边距与 markdown 排版（左内边距 22px、标题 15px、正文 12.5/1.85、长链接换行、证据片段三列栅格），并把活动栏「收件箱」入口挪回「定时」之后（原审计位置）。同步 `01`、`02` §2.1/§10.1/§10.2/§10.2.1/§12/§13、`03` §5.10、`05` §8/§9、`10` §6.1/§7 | 同一代码基线 + 工作树 |
| `docs v2.71` | 2026-12-10 | **收件箱详情渲染 markdown**：正文与邮件同源是 markdown，此前按纯文本 `pre-wrap` 渲染（`## 执行步骤` 原样显示）。收件箱右栏与移动端抽屉改走 `renderMarkdown` + 全局 `.ai-md` 排版，列表摘要仍是纯文本；`02` §10.1 补「正文渲染」一条 | 同一代码基线 + 工作树 |
| `docs v2.70` | 2026-12-10 | **站内信保留策略分级**：`InsertInboxMessage` 由「统一 200 条」改为两条删除——未归档按 `inboxKeepPerUser = 200` 裁、归档按 `inboxKeepArchived = 2000` 兜底裁（归档不再被新消息挤掉，单用户总量约 2200 条有界）；`10` §5.3 保留策略表重写、§10 A1 定为「③ 分级 + 兜底」，`02` §10.1、`03` §6.2、`08` §5/§11 同步；前端收件箱与审计侧栏文案跟着改 | 同一代码基线 + 工作树 |
| `docs v2.69` | 2026-12-10 | **站内信 P3 落地：就地处置**。迁移 `000029` 给 `inbox_messages` 补 `status` / `summary` / `entity_type` / `entity_id` / `anchor` + `(user_id,status,id DESC)` 索引；投递侧新增 `inboxOutcome`（有失败步骤即 failed、证据指向与锚点）与 `inboxSummary`（失败取错误，成功从后往前找结论段，200 rune 截断），`notify_user` 也写摘要；`ListInboxMessages` 增 `f=failed` 与 `CountInboxStats.failed`，新增 `GetInboxMessage` / `GetAIJobRunJobID` 与 `POST /api/inbox/{id}/rerun`（按 `job_runs.id` 反查任务走 `RunJobNow`）。前端：提示条与列表读 `summary` + 状态徽标，收件箱侧栏加「失败」档，右栏内嵌运行证据片段并支持就地重跑，新增移动端 `/m/inbox`（底部导航第 3 项 + 未读角标）与 `PC_TO_MOBILE`/`MOBILE_TO_PC` 映射。同步 `01`/`02` §10.1/`03` §6.1、§6.2、§7.2/`05` §7/`10` 状态与 §5–§8；迁移基线 28/56 → 29/58 | 同一代码基线 + 工作树 |
| `docs v2.68` | 2026-12-10 | **站内信 P2 落地：通知与收件箱分面**。迁移 `000028` 给 `inbox_messages` 加 `archived_at`（与 `read_at` 正交）+ `(user_id,archived_at,id DESC)` 索引；`ListInboxMessages` 增加 `f` 口径（缺省只返回未归档、`unread` / `archived` 单档），新增 `CountInboxStats`（三档计数）、`ArchiveInboxMessage` / `UnarchiveInboxMessage`（归档同时补已读）；接口增 `POST /api/inbox/{id}/archive`、`/unarchive` 与 `f` 参数。前端新增 `/inbox` 收件箱页（`InboxView.vue` + `InboxSidebar.vue` + `useInboxList`）与活动栏入口（带未读角标），全局浮层降级为提示条（仅最新一条 + 最近 5 行 + 「打开收件箱」，批量动作全部收回收件箱），首页铃铛改为入口；`useInboxCenter` 只保留通知面职责。同步 `01`/`02` §10.1/`03` §5.10、§6.1、§6.2、§7.2/`05` §2、§7/`08` §8/`10` 状态、§5、§6、§7、§8、§10；迁移基线 27/54 → 28/56 | 同一代码基线 + 工作树 |
| `docs v2.67` | 2026-12-10 | **站内信 P1 落地：证据可寻址**。运行视图从 `AiJobsView` 的页面内部状态抽成独立证据页 `/runs/:id`（`views/RunView.vue` + `components/pipeline/PipelineRunView.vue`，自己读 `GET /api/pipeline/runs/{id}`，不依赖任务表单）：`?node=` 定位节点（点节点回写 URL），失败运行默认选中首个失败步骤，`?from=msg&m=` 显示「返回站内信」；`PipelineGraph` 增加受控 `selected`、`PipelineBoard` 增加 `readonly`；`/jobs` 三个入口改为跳转（自动跟随用 `router.replace`）。站内信 `link` 由 `aijob_trigger.go` 的 `inboxRunLink` 派生为 `/runs/<pipelineRunId>[?node=<失败步骤>]`，失败邮件正文同样带链接；前端 `open()` 追加来源参数。后端 `static.go` 新增 `matchRoute`，`routes` 支持 `/*` 前缀键（`/runs/*`），`isPublicEntry` 与 `handleRouteRedirect` 共用。同步 `01` §SPA 路由、`02` §9、`03` §5.10、`05` §2、`08` §5/§6、`10` 状态与 §6 | 同一代码基线 + 工作树 |
| `docs v2.66` | 2026-12-10 | **新增 `10-inbox-design.md`（设计稿未实现）**：把站内信拆成「通知面」与「收件箱面」，定性通知负责打断、收件箱负责解释；记录四层断层（空间/语义/时间/操作）与根因——`pipeline_runs` 本已自足却被锁在 `AiJobsView` 的 `activeRunId` 内部状态里，导致任何外部入口只能退化到 `/jobs?id=` 的编辑环境；给出概念模型（事实/投影/展示/动作四层）、三层连续交互、`inbox_messages` 扩展字段（`status`/`summary`/`entity_type`/`entity_id`/`anchor`/`archived_at`，迁移 `000028` 草案）、`link` 由后端派生规则、`/runs/:id` 与 `/inbox` 路由与接口扩展、P1–P3 分期验收与待定项。本文不改代码 | 同一代码基线 + 工作树 |
| `docs v2.65` | 2026-12-09 | **记忆自动抽取**：对话结束后后台跑一次整理 pass（`aimemory_extract.go`）：输入 = 本轮 user 提问 + 最终回答 + pinned/最近 10 条候选记忆，输出 `{"ops":[...]}`（add / update / delete，最多 4 条），落库复用 `AddMemory` / `UpdateMemory` / `DeleteMemory`，`source=auto`、`source_ref=会话 id`；`context.WithoutCancel` 剥掉请求取消信号 + 60s 超时，失败只记日志；开关 `ai.chat.memory_extract`（缺省开，`AI_MEMORY_EXTRACT=false` 关）。09 现状表、03 §6.2 同步 | 同一代码基线 + 工作树 |
| `docs v2.64` | 2026-12-09 | **记忆可改写 + pinned 恒注入**：新增 `update_memory` 工具与 `db.UpdateMemory`（局部更新 `content`/`kind`/`tags`/`pinned`，改正文重算 `content_hash`，撞到另一条同一句话报 `ErrMemoryDuplicate` 不静默合并）；`SearchMemories` 的 `pinned = 1 OR 关键词` 让 pinned 真正每轮注入（此前 query 非空时会被关键词裁掉，与设计描述不符）；记忆四工具补注册断言。09 现状表同步 | 同一代码基线 + 工作树 |
| `docs v2.63` | 2026-12-09 | **邮箱成为用户唯一键且必填**：迁移 `000023` 规范化 + 空值回填 + 唯一索引；登录/改密/初始化只认邮箱（不再需要 orgId）；创建与改邮箱强制校验与查重、不可清空；`UpsertUser` 退化为种子用、新增 `UpsertUserWithEmail`。前端登录表单改邮箱。01/02/03/05 同步 | 同一代码基线 + 工作树 |
| `docs v2.62` | 2026-12-09 | **任务邮件抄送**：`jobs.notify_json.cc` 直接存 `users.id`（同组织、非本人、≤10），不新增关系表；投递时解析邮箱写 `Cc` 头并逐个 RCPT TO，抄送对象另收一条站内信副本；新增 `GET /api/users/directory` 与 `/jobs` 表单抄送选择器。03 §6.2 补投递行 | 同一代码基线 + 工作树 |
| `docs v2.61` | 2026-12-09 | **任务工具能力别名**：`files` / `web_search` / `sandbox` 在保存与执行时展开成具体工具（换 MCP 服务、开关沙箱不必改任务）；展开点覆盖校验、工具表注入、allowWrite 与写副作用判定；观察型模板接入检索/沙箱/文件读写（`maxRounds` 8）。09 现状表、03 约束同步 | 同一代码基线 + 工作树 |
| `docs v2.60` | 2026-12-09 | **`job_state` 去内容**：迁移 `000022` 删 `goal`/`state`/`best`，只留 `iteration`/`status`/`meta`/`last_run_at`；`update_state` 只改 status，跨轮进展改用 `remember`/`recall`；观察型模板改为 `recall` + `query_activity` + `remember`。至此全系统只有一套记忆（`memories`）。03 §6.2/§6.3、02 §10 同步 | 同一代码基线 + 工作树 |
| `docs v2.59` | 2026-12-09 | **长期记忆 `memories`**：迁移 `000021` 建表（org/user 维度、`content_hash` 去重、pinned/hits）；`remember` / `recall` / `forget` 三工具，对话与定时任务共用；对话在系统提示后、任务在 `jobContextPreamble` 里注入同一份记忆。03 §6.2、05 §7 同步 | 同一代码基线 + 工作树 |
| `docs v2.58` | 2026-12-08 | **回退过程数据文件化**：对话正文回到 `ai_session_messages`（迁移 `000020`，导入 158 条）、任务执行正文回到 `job_runs.output`（64 条）、编排明细回到 `pipeline_runs.steps`、记忆回到 `job_state`；删除 `.agent` 目录（4.3 MB / 141 文件）与全部文件读写模块；站内信落点回到任务详情，RAG 恢复隐藏目录跳过。03 §6.1/§6.2 与 05 §7 同步（23 个版本） | 同一代码基线 + 工作树 |
| `docs v2.57` | 2026-12-08 | **清理废弃代码**：删 `db.MarkAIJobRun`、`jobs.kind` + `AIJobSpec.Kind`（迁移 `000026`，重建表删列，补回 `idx_jobs_owner`）、三个一次性迁移脚本与 11 处前端零引用导出（含 `api/scheduleTriggers.ts` 整文件）。03 §6.1 与 05 §7 版本数同步 | 同一代码基线 + 工作树 |
| `docs v2.56` | 2026-12-08 | **`run.json` 结构化修复**：`steps` 由转义字符串改为 `[]slimStep`（id/uses/status/耗时），`output/reasoning/log` 只留在同目录 `steps.json`；存量 65 个文件用 `scripts/normalize-run-json.py` 规范化（57 转换 / 0 失败），旧骨架 `output` 提升为真实正文。新增 2 个结构回归测试 | 同一代码基线 + 工作树 |
| `docs v2.55` | 2026-12-08 | **`.agent` 目录重构 + 统一 12 位 file_id**：按对象组织（`jobs/<jobFileID>/{job.json,memory.md,runs/<runFileID>/{run.json,steps.json}}`、`pipelines/<fileID>.json`、`sessions/<fileID>.json`），一次执行的结果与明细同目录；迁移 `000025` 给 jobs/job_runs/pipeline_runs 加 `file_id`（部分唯一索引）并把会话 16 位统一成 12 位；公共任务落 `<org>/.agent`、取消 `_global`、孤儿执行落 `_orphan`；新增 `job.json` 与 `.agent/README.md`。03 §6.1/§6.3、05 §7、根 README 同步；本地数据搬迁完成 | 同一代码基线 + 工作树 |
| `docs v2.54` | 2026-12-08 | **删除存储兼容层**：迁移 `000024` 删 `job_runs.output`，库层彻底不读写正文；删除 `-sync-job-runs` 及全部旧格式迁移/清理代码、会话旧 `.md` 清理、md 回退读取分支；读取只剩 `artifact_path → runs/<runId>.json → data.run.output` 一条路径。03 §6.1/§6.2、05 §7 同步 | 同一代码基线 + 工作树 |
| `docs v2.53` | 2026-12-08 | **任务产物改 id 命名 + JSON**：目录 `/.agent/jobs/<jobID>/`（去掉标题 slug），产物 `runs/<runId>.json`（`schema: workbench.jobrun`，含 status/durationMs/stepsSummary/pipelineRunId）；读侧兼容旧 `output.md`；回填命令新增旧格式迁移与旧目录清理，本地已迁移 64 个文件、无 md 残留。03 §6.3、05 §7 同步 | 同一代码基线 + 工作树 |
| `docs v2.52` | 2026-12-08 | **任务执行输出外置**：迁移 `000023` 加 `job_runs.artifact_path`，输出写 `/.agent/jobs/<id>-<slug>/runs/<runId>/output.md` 后清空库中 `output`；列表按路径回读（前端不变）；新增 `-sync-job-runs` 回填开关（幂等），无属主执行落 `static_dir/_global`。本地已执行：66 行中 64 行外置、**带正文 0 行**。03 §6.1/§6.2、05 §7 同步 | 同一代码基线 + 工作树 |
| `docs v2.51` | 2026-12-08 | **会话正文不再入库**：迁移 `000022` 删 `ai_session_messages`，文件成唯一事实来源；读写迁到 `aisession_store.go`（增量/截断语义保留，锚点缺失仍 404）；列表与摘要留库；活动查询改为读文件。修 `userRootByOwner` 属主缺失时退化成组织目录的越权写风险（改为跳过）。已在本地库执行回填（9 写 2 跳）并清理误写文件。03 §6.2/§6.3 与 05 §7 升级顺序同步 | 同一代码基线 + 工作树 |
| `docs v2.50` | 2026-12-08 | **存量会话回填**：新增维护开关 `./workbench -sync-sessions`（只回填、不启服务、打印计数）与 `server.BackfillSessionFiles`（复用 `syncSessionFile`，幂等）；新增 `db.ListAISessionRefs`。已在本地库执行，11 个会话写入 `/.agent/sessions/<fileId>.json`。05 §7 补运维用法；新增 `TestBackfillSessionFiles` | 同一代码基线 + 工作树 |
| `docs v2.49` | 2026-12-08 | **会话文件改用短 ID 命名**：新增 `ai_sessions.file_id`（迁移 `000021`，存量 `randomblob(8)` 回填 + 唯一索引），新会话由 `newSessionFileID()` 生成 12 位 base32（去 `l/o/0/1`）；文件名 `/.agent/sessions/<fileId>.json`，标题只留在 JSON 的 `name` 与库列里；`fileId` 下发接口与文件；旧标题命名的镜像自动清理。03 §6.3 同步 | 同一代码基线 + 工作树 |
| `docs v2.48` | 2026-12-08 | **补「显示隐藏文件」的可感知性**：按钮加激活态（`.icon-btn.active`）与 `aria-pressed`、title 带当前状态；切换后 toast 反馈，`/.agent` 尚未生成时明确提示「还没有内容」而不是静默。另补 `TestListTreeItemsShowHidden` 断言后端开关确实返回点号条目（此前只有手工验证） | 同一代码基线 + 工作树 |
| `docs v2.47` | 2026-12-08 | **对话镜像改为 JSON 结构**：`/.agent/sessions/<id>-<slug>.json`，`{schema:"workbench.conversation", schemaVersion:1, exportedAt, data.conversation{messages[]}}`，消息保留 `role`/`content`/`clientMsgId`/`createdAt`/`extras`（工具调用、引用文件），比 Markdown 保真且可再消费；`ai_session_messages` 读取补 `createdAt`；旧 `.md` 镜像下次写入时清理。记忆仍用 Markdown（只追加的散文）。03 §6.3 与根 README 同步 | 同一代码基线 + 工作树 |
| `docs v2.46` | 2026-12-08 | **过程数据根改为 `/.agent/`（隐藏）+ 对话落盘**：原名 `/workbench/` 与产品重名；改点号前缀后默认隐藏，`/api/tree` 加 `showHidden=1`、侧栏加「显示隐藏文件」开关（`localStorage` 持久化、切换后整树重载）。新增会话镜像 `/.agent/sessions/<id>-<slug>.md`：消息保存后覆盖写、压缩后更新、删除会话时删文件；`memory.md` 与会话进 RAG，载荷（`pipelines/**`、`**/runs/**`）跳过，`query_activity(files)` 额外跳过会话。03 §6.3 目录规范重写；新增 3 个会话文件测试 | 同一代码基线 + 工作树 |
| `docs v2.45` | 2026-12-08 | **过程数据目录规范**：统一到 `/workbench/{jobs,pipelines,sessions,skills}`；记忆路径由系统生成并注入 prompt（模板不再写死）；RAG 与 `query_activity(files)` 跳过载荷子树、保留 `memory.md` 索引；03 新增 §6.3 目录规范（原 §6.3 顺延为 §6.4）；新增 3 个测试 | 同一代码基线 + 工作树 |
| `docs v2.44` | 2026-12-08 | **编排运行明细外置**：迁移 `000020` 加 `payload_path`；`pipeline_runs.steps` 改存摘要，明细写 `/runs/_pipeline/<runId>/steps.json`（8MB），读详情/SSE 首帧时合并，文件缺失退回摘要。03 §6.2 的 `pipeline_runs` 行同步；新增 2 个测试 | 同一代码基线 + 工作树 |
| `docs v2.43` | 2026-12-08 | **写入能力共用层**：新增 `fsWriteUnder`（`fsx.go`），`write_file` 与任务产物落盘共用路径规则；`pathfs.go` 抽出 `resolvePathUnder` / `ensureDirUnder`（iris 版薄壳）；任务输出写 `/runs/<jobID>-<slug>/<runId>/output.md`（512KB、空跑不写、失败不影响任务），路径进审计 `artifact` 字段。03 §6.4 补一条约束；新增 3 个测试 | 同一代码基线 + 工作树 |
| `docs v2.42` | 2026-12-08 | **记忆闭环第 3 步**：`/api/inbox/{id}/reply` 反解并返回 `memoryPath`；前端回复时把记忆文件并入对话 `pendingCtxFiles`；对话侧写回沿用 `write_file`（审批），任务下一轮读到改后内容。新增 `TestMemoryPathFromLink`；09 §5 补「回复时把记忆挂进对话」 | 同一代码基线 + 工作树 |
| `docs v2.41` | 2026-12-08 | **站内信落点指向记忆文件**：新增 `context_json.memory`；有值时 `link` 直接打开 `/file#/<编码路径>`、正文补一行记忆路径；无记忆仍回任务详情；hash 编码去掉前导斜杠以匹配 `getHashPath()` 的 `decodeURIComponent`。观察型模板预填该路径。新增 `TestJobMemoryPath` / `TestJobInboxLink` | 同一代码基线 + 工作树 |
| `docs v2.40` | 2026-12-08 | **任务记忆改为文件承载**：09 §3 重写为「内容归文件（`/memory/*.md`，人可读可改、RAG 可检索），控制归 DB（`status`/`iteration`/`meta`）」；观察型模板改为每 2 小时、`read_file`+`query_activity`+`write_file`、记忆文件路径写进 prompt；引导卡与模板说明同步；新增 `TestObserveTemplateDefinition` | 同一代码基线 + 工作树 |
| `docs v2.39` | 2026-12-08 | **修复 `query_activity` 未注册**：`aiTools` 插入锚点失配导致静默失败，保存观察型任务报 `unknown tool`；补注册并加 `TestQueryActivityRegistered` 回归（工具在表内 + 模板 Definition 可过校验）。无文档结构变化，仅记入 CHANGELOG | 同一代码基线 + 工作树 |
| `docs v2.38` | 2026-12-08 | **决策记录：观察型任务不预置**：由用户在 `/jobs` 点模板创建（列表有引导卡），服务端不在启动时建任务——创建即授权；否决「启动幂等预置」与「预置但默认停用」。写入 `09` §7 判据第 4 条。无代码改动 | 同一代码基线 + 工作树 |
| `docs v2.37` | 2026-12-08 | **`/jobs` 观察任务引导**：列表顶部在「无任务使用 `query_activity`」时显示引导卡（可永久忽略），一键跳到套好观察型模板的新建表单（`?id=new&tpl=observe`）；模板 prompt 改为管家口吻。只铺路、不预置任务、不开新页面。02 §10 与 09 现状表同步 | 同一代码基线 + 工作树 |
| `docs v2.36` | 2026-12-08 | **数据模型章节与本轮变更对齐**：`03` §6.1 迁移清单补到 `000019`（含 `000015`+`000017` 建表→删表的成对说明）、§6.2 新增 `job_state` 行并更新 `tasks.completed_at` / `inbox_messages.replied_at` / 已删表 `research_topics`、§6.3 ER 增加 `JOBS ||--o| JOB_STATE` 与完成时间语义；§5.8 补事件派发、打扰预算、空跑不投递；`02` 站内信「回复」与 §10 触发方式/预算/模板/状态记忆；`05` §7 迁移数量与影响面表格（13 版 → 19 版，标注哪些动存量数据）；`06` 补「事件触发」现行状态说明（每分钟任务 4 → 5、触发源 cron + 事件）；§6 偏差清单 D02 更新为已修正 | 同一代码基线 + 工作树 |
| `docs v2.35` | 2026-12-08 | **任务完成时间 + 日历按完成日收窄**：新增 `tasks.completed_at`（迁移 `000019`，done 时写、迁出清空、重复保存不刷新，存量按 `updated_at` 回填）；`TaskItem.CompletedAt` 随接口下发；前端新增 `taskSpanEnd()` 统一计算日历结束日（已完成取 `min(due, 完成日)`，无 `due` 收到完成日，完成晚于截止仍按 `due`），周甘特/轨道打包/条宽/日期覆盖/时间轴 5 处改走该函数 | 同一代码基线 + 工作树 |
| `docs v2.34` | 2026-12-08 | **原型合并页**：`frontend/prototype/index.html` 把 10 份独立原型合成一页（顶部导航跳转）。实现方式是给每份原型的样式加作用域前缀 `.p1`…`.p10`（`:root`/`body`/`*` 一并收敛），并把 `position:fixed` 改 `absolute`、`min-height:100vh` 归零、`id` 加 `pN-` 前缀并同步引用；原文件保留可单独打开 | 同一代码基线 + 工作树 |
| `docs v2.33` | 2026-12-08 | **任务记忆闭环**：执行前 `statePreamble` 注入 `job_state`（目标/轮次/最好/进展 + 写回提示）；新增 `update_state`（仅任务作用域注册，`RunContext.JobID` 经 `withJobScope` 传递）；`status=done/paused` 后 cron 与事件不再推进（手动仍可跑），替代已删的 `researchSkip` 门禁。09 的记忆行与「缺」行同步；README 工具表加 Memory 行 | 同一代码基线 + 工作树 |
| `docs v2.32` | 2026-12-08 | **事件触发落地**：新增 `job_events` 每分钟派发器，任务用 `context_json.subscribe` 订阅 `job.failed` / `task.overdue`，游标写 `job_state.meta.cursor`（失败按 `job_runs.id`、逾期按日），命中走 `runAIJobOnce(trigger="event")` 并受打扰预算约束；新增 `db.RecentFailedRuns` / `CountOverdueTasks`；表单加「事件订阅」两枚 chip（清空写 `[]`）；09 的触发与下一步同步 | 同一代码基线 + 工作树 |
| `docs v2.31` | 2026-12-08 | **站内信「回复」闭环**：`POST /api/inbox/{id}/reply` 写 `replied_at`（首次不覆盖）并补齐 `read_at`，返回 `prefill`；条目加「回复」按钮（`<button>` 改 `div[role=button]` 避免嵌套），点击派发 `workbench:ai-prefill` 打开对话面板并预填引用行，不自动发送；新增 `db.MarkInboxReplied`；09 的出口说明与下一步同步 | 同一代码基线 + 工作树 |
| `docs v2.30` | 2026-12-07 | **删除服务端专用的 `interest_scan` 路径**（与观察型 job 重复，保留 job）：删除 `server/aiinterest.go`、`db/interest.go` 及其测试、`server.go` 的 cron 装配、`config.schedule.interest_scan_cron`、`.env` 的 `AI_INTEREST_CRON`、`config.yaml` 注释、README 配置样例与特性条目；09 的现状表改为「观察型 job（模板创建）」并移除收口决议项。同一行为只剩一条实现：`/jobs` 新建时选「观察型」 | 同一代码基线 + 工作树 |
| `docs v2.29` | 2026-12-07 | **任务模板 + 空跑不投递**：新建表单加 `模板` 一排按钮（空白 / 观察型），观察型预填只读 Definition（仅 `query_activity`）、预算 3 条/天、静默 23:00–08:00、`allowWrite` 留空；新增 `isNoOpOutput`——输出首行为 `SKIP`/`NOOP`/`无需打扰` 时跳过站内信与邮件，`job_runs` 与审计照记（`noop: true`）。09 现状表补「空跑语义」「模板」两行，下一步新增「`interest_scan` 与观察型 job 重叠，应择一保留」决议项 | 同一代码基线 + 工作树 |
| `docs v2.28` | 2026-12-07 | **打扰预算落地**：任务 `context_json.policy` 的 `quota.perDay` 与 `quiet`（支持跨天）由 `runAIJobOnce` 入口强制，命中整轮跳过（不写 `job_runs` / 不发信 / 不烧 token），手动执行不受限；新增 `db.CountJobRunsSince`；表单加「每天最多执行次数」「静默时段」两栏，编辑保留 `context_json` 其余键、清空时写 `policy:null`。同步根 `README.md` 与 09 的现状/下一步 | 同一代码基线 + 工作树 |
| `docs v2.27` | 2026-12-07 | **感知补 `audit` + 观察改为 agent 自查询**：`query_activity` 新增 `audit` scope（读 `audit_logs`，只给 action / 目标名 / 状态 / detail 摘要 `error`·`args`·`path`，不搬全文），新增 `db.RecentAuditOf`；`interest_scan` 不再预取提问塞 prompt，改为只给 `query_activity` 一个工具跑 agent 循环（≤4 轮），自己决定查什么，值得说输出 ≤4 行、不值得输出 `SKIP`，站内信由 runner 的 `postObservation` 写入；同步根 `README.md` 工具表描述与 09 的现状表 | 同一代码基线 + 工作树 |
| `docs v2.26` | 2026-12-07 | **`query_activity` 落地**（09 的第一个待做项）：一个聚合只读工具，`scope` 为 files/tasks/jobs/chats/inbox，`since` 支持 24h/3d/7d（默认 7d、封顶 30d），`limit` 默认 20/上限 50，整体 8KB 截断；`files` 不跟符号链接、跳过隐藏与依赖/构建目录、按 mtime 倒序、扫描上限 2 万；只查本人数据、永不写库；新增 `db.RecentTasks` / `RecentUserMessagesOf` / `RecentInboxOf` 三个只读查询，不新增表；同步根 `README.md` 工具表（19 → 20）与 09 的现状/下一步 | 同一代码基线 + 工作树 |
| `docs v2.25` | 2026-12-07 | **回收「研究 / 管家」功能化设计，09 改写为《AI Agent 能力设计》**：原设计把一种 agent 用法做成了产品模块（独立表 `research_topics`、`jobs.kind`、`/research` 页面与活动栏入口、三个专用工具、五屏原型）。新文档回到能力层——一个执行体（触发→上下文→工具循环→产出）、四类原语（感知 `query_activity` / 计算 `run_code` / 写 / 记忆 `job_state`）、一个出口（站内信可接话→对话），"持续做/主动做"只是 prompt 差异；并写下判据（需要新表/页面/路由 = 功能，只有新工具或新字段 = 能力）与已删清单 | 同一代码基线 + 工作树 |
| `docs v2.24` | 2026-12-07 | **原型重做（按 `frontend/prototype/desktop-ui-light.html` 的既有做法）**：v2.21–v2.23 走了三条弯路——外链应用 CSS（预览器不加载）、依赖 `@media` 断点（按视口求值，窄面板退化成移动端）、用 iframe 造视口（预览器拦 iframe，表现为白框）。现改为单文件自包含：令牌与全部类写在同一个 `<style>`，零外部依赖、零 iframe、零 media query；画框固定 1380×760，窄了横向滚动。视觉参数（色值/圆角/字号/行距/阴影）与类名（rail / side / page-head / card / row / pill / btn / dialog / inbox / msg）取自应用。同批修 2 处：列表行 CJK 名称被 flex 压成一字（名字包可收缩 span）、1380 以下首列挤到 98px（加宽画框并收敛固定列）。已 1280 / 760 两档逐屏渲染核对 | 同一代码基线 + 工作树 |
| `docs v2.23` | 2026-12-07 | **原型改为 iframe 独立视口**（修复"在编辑器预览里布局全乱"）：应用样式表的桌面规则都在 `@media (min-width:901px)`，媒体查询按视口求值，原型直接内嵌在 600–900px 的预览面板会退化成移动端布局。拆为 `concierge-flows.html`（画布，5 个 1440×820 iframe，按容器等比缩放 `--s` 0.38–1）+ `concierge-screen.html?n=1..5`（单屏原生尺寸）。同批修 3 处：屏文件 body 同样需复位 `display:block`（否则 `.screen` 被 flex 压窄）、弹层遮罩改 `position:fixed`（等价 Teleport 到 body）、保留此前修过的 CJK 挤压 / `.job-side` 包裹 / 表单 scoped 规则 | 同一代码基线 + 工作树 |
| `docs v2.22` | 2026-12-07 | **原型按现有组件逐屏重做**（v2.21 只是引了样式表，结构与组件仍是自造）：详情页从「列表的 `.jobs-layout`」改为真实详情布局 `.aijobs-scroll` + `.aijobs-card.detail-form` + `.job-side`（`.next-card` + `.runs-card` + `.aijob-run`）；站内信从自造浮层改为首页铃铛的 `.inbox-*`（样式复制自 `HomeView.vue` scoped）；对话从自造气泡改为 `.ai-msg/.ai-md/.ai-bubble` + 真实 `.ai-input` 容器（规则复制自 `AiChat.vue`）；向导从自造弹层改为 `ModalShell` 的 `.modal-*` + 任务表单 `.aijob-form/.form-row/.form-input/.td-seg/.preset-btn`（表单规则复制自 `AiJobsView.vue` scoped）；列表徽标改用 `.aj-tag`。修 4 处断裂：body flex 压窄画布、列表行 CJK 被压成一字、右栏漏 `.job-side` 包裹、弹窗表单缺 scoped 规则塌陷。仅保留三处新增：档案只读块、回复链接、对话引用卡 | 同一代码基线 + 工作树 |
| `docs v2.21` | 2026-12-07 | **原型改为引用真实样式表**：`prototype/concierge-flows.html` 不再自带设计令牌，直接 `<link>` `style.css` / `todo.css` / `ai-chat.css` / `desktop.css`，并使用与 Vue 组件相同的类名（`.d-shell` / `.activity-bar` / `.sidebar` / `.page-head` / `.aijobs-page` / `.aj-list-card` / `.aj-row` / `.aj-main` / `.aj-tag` / `.pill` / `.btn` / `.aijobs-card` / `.rp-*`），外壳与列表即线上同一份 CSS；仅站内信浮层、对话引用卡、向导弹层三块为新增（按现有令牌手写，文件内标注）。修正两处：列表行 CJK 文本被 flex 压成一字一行（改用应用自带 `.aj-tag` 并缩短示例名）、向导弹层底部被 820px 帧截断（该帧加高至 940px）。根因记录：应用 `style.css` 把 `body` 设为 `display:flex; height:100vh`，原型画布需复位为普通文档流。已用 headless Chrome 逐屏渲染核对 | 同一代码基线 + 工作树 |
| `docs v2.20` | 2026-12-07 | **09 设计稿补全 + 可点击原型**：修掉三处自相矛盾（`said_hashes` 无列 → `job_state.meta`；`inbox.reply_of` 无写入方也无读取方 → `replied_at`「用户从该消息进入对话的时刻」；§11 表格被段落切断）；补 §4.4 字段语义（谁写谁读 + meta 结构）、§4.5 约束（带状态的任务必须是个人任务，全局任务 `user_id IS NULL` 与 1:1 状态冲突）、§5.4 函数级落点（8 个改动点精确到现有函数）、§5.5 并发与失败退避（租约 / 连续 3 次失败自动 paused / 手动执行消耗一轮）、§7.5 创建向导字段（默认值与校验）、§7.6 回复完整语义（预填文案、"不点即忽略"）、§8.5/§8.6 空态异常与移动端策略、§12 决策记录（4 项中 3 项已定）；新增原型 `prototype/concierge-flows.html`（5 屏：列表 kind 标记 / 详情状态 tab / 站内信回复 / 对话预填 / 创建向导），已用 headless Chrome 逐屏渲染核对 | 同一代码基线 + 工作树（A1 数据层未提交） |
| `docs v2.19` | 2026-12-07 | **新增 `09-proactive-agent-design.md`（主动代理 / AI 管家，状态：评审中未实现）**：三条设计决策（① `jobs.kind` + `job_state` 归一化，研究任务从 `research_topics` 独立表降级为 `kind='research'`，`/research` 并入 `/jobs` 详情 tab；② 感知做成 `query_activity` / `query_system` 两个只读聚合工具，不新建 activity 表——事实已在 `tasks` / `job_runs` / `ai_session_messages` / `shares` / 文件 mtime 中；③ 主动消息加 `inbox_messages.reply_of` 并「回复→跳转对话」，不自建 thread 表）；含数据模型与迁移、分层架构与管家循环时序、工具契约、交互（三条通道 / 打扰预算 / 消息三段式）、屏幕级原型、API 契约、成本与自治边界、M1–M4 分期验收、4 个待拍板项；本文件 §2 目录树与编号表已收录 | 同一代码基线 + 工作树（未提交，仅设计稿） |
| `docs v2.18` | 2026-12-03 | **任务列表过滤翻页 + 全天开关 + 平板顶栏**：`list_tasks` 增 `status`（open 默认/done/all）、`query`（标题包含）、`limit`（默认 50、上限 100）、`offset`，返回 `total`/`returned`/`hasMore`（修「79 条只回 28 条」的截断；`includeDone` 降为 `status=all` 兼容写法，删除满 100 条静默截断）；任务编辑弹窗新增「全天」开关（`scheduledTime`/`dueTime` 同时为空即全天，勾选后两个选择器降级为纯日期、取消补 09:00/18:00），独立成 26×15 滑动开关行（不再挤在「计划开始」标签行里被压成一字一行）；`PageTopbar` 操作区收进 `.acts` 组、`.td-seg` 加 `flex:none`，平板/窄内容区整组换行、中文标签不再竖排；同步 `02` §7.1（全天口径与提醒差异）/§7.3（全天视图规则）/§8.3（`list_tasks` 参数）、`03` 外壳行（`.page-head` + `.acts`）、`04` §6（新增 `TestExecListTasksFilterAndPage`）、本文件 §2 目录树与编号表收录 `platform-improvement-suggestions.md`、根 `CHANGELOG.md`；`03` 十一处 ASCII 图改为 Mermaid（§2.1 架构、§3.3 依赖、§5.1 认证、§5.2 沙箱、§5.3 对话循环、§5.4 断连恢复、§5.5 RAG、§5.6 任务版本、§5.8 调度与投递、§5.9 编排执行、§6.3 数据模型 ER）与 `06` 执行链路，全部用 mermaid@11 实际渲染校验；图内省略的口径细节以列表补回正文 | 同一代码基线 + 工作树（未提交） |
| `docs v2.17` | 2026-12-03 | **AI 工具层基础能力 + LLM 底座可配**：`GET /api/jobs/{id}` 单条查询（列表改摘要，`list_jobs` 三档：摘要 → `jobId` 步骤骨架 → `jobId+stepId` 单步完整定义，`update_job` 增 `stepId` 局部改 prompt）、`run_pipeline` 回传 `output`/`returnStep`（rune 边界按 3KB 预算截断）、工具结果超限降级（4KB 上限不变，数组字段只回前 N 条 + `total`/`returned`/`remain`）、底座 `maxRounds` 可配（默认 5 / 上限 20；pipeline `with.maxRounds`、chat 请求 `maxRounds`、设置面板）、`reasoning` 自省模式（pipeline `with.reasoning` 与对话 `reasoning=true`；对话侧草稿与修订经 `refine`/`refine_delta` 进过程块，正文与 `run.content` 只留最终稿；PC 与移动端共用「深度思考」开关）；新增 `docs/platform-improvement-suggestions.md`；同步 `02` §8.2/§8.3/§9.2/§9.3/§9.4/§10、`03` 接口表与轮次说明、`04` §6 单测覆盖、`05` 排查表、根 `README.md`（工具清单 16 → 18、深度思考）与 `CHANGELOG.md` | 同一代码基线 + 工作树（未提交） |
| `docs v2.16` | 2026-12-03 | **`notify_user` / `send_email` 共用发信路径 + 邮件模板统一**：`aitools.go` 抽出 `(*Server).sendEmail`（收件人预授权 → 发布 `user.notify` → 记 `notify.email`，detail 增 `source`），`notify_user` 保留站内信与 `notify.inbox` 后以本人邮箱委派；`UserNotifyEvent` 增 `To`（修 send_email 覆盖收件人不生效）与 `UserName`；`notifyUserBody` 统一用信件式模板，`JobName` 只决定是否 AI 排版，其余走 `mdToHTML`（不增 LLM 调用），模板增 `Footer` / `ActionLabel`；`task.due` / `task.reminder` 仍为卡片式；同步 `02` §8.3/§10、`03` §5.8 事件分发图、`05` §4 依赖表与 §9 排查表、`08` §6、原型 `docs/notify-email-prototype.html`（改为已实现表述）、根 `CHANGELOG.md`；删除旧原型 `docs/notify-email-prototype.svg` 与 `docs/email-template-preview.html` | 当前代码 + 工作树 |
| `docs v2.15` | 2026-12-02 | **配置改用 `${VAR}` 引用环境变量**：`config.Load` 解析前统一展开 `${VAR}`（未设置展开为空、裸 `$` 保留），`ApplyEnv` 只保留 `PORT`/`STATIC_DIR`/`DB_PATH`/`LOG_DIR`/`ALLOW_SYMLINK`/`ADMIN_SETUP_TOKEN`；`notify.email` 新增 `password`（`${EMAIL_PASS}`，缺省回退同名环境变量）；同步 `05` §1/§2/§3 环境变量与配置表、`01` §凭据说明、根 `README.md` 配置示例与环境变量表 | 当前代码 |
| `docs v2.14` | 2026-12-02 | **v1.4.2 发版归档**：`CHANGELOG.md` 的 `[Unreleased]` 归档为 `[1.4.2] - 2026-12-02`（AI 会话消息瘦身、64KB 请求体被审计中间件截断的修复、Windows 交叉编译 target 修正、仓库全量脱敏并重写历史）；本文件 §3.2 基线更新为代码 `v1.4.2`、工作树增量清零 | `v1.4.2`（2026-12-02） |
| `docs v2.13` | 2026-12-02 | **README 截图 + 发版准备**：根 `README.md` 新增 Screenshots（桌面 7 张、移动 4 张，取自 `frontend/prototype/*-light.html` 静态原型并注明示例数据）、快速开始示例账号与 SMTP 账号脱敏（`acme`/`alice`、`workbench@example.com`）、`config.yaml` 的 `site_url` 与 SMTP user 改占位值；新增 `EMAIL_USER`/`EMAIL_FROM` 环境变量覆盖（部署侧注入真实账号）；`CHANGELOG.md` 的 `[Unreleased]` 归档为 `[1.4.0] - 2026-12-02`；同步 `docs/05` §1 环境变量表与配置段说明 | `v1.4.0`（待打 tag） |
| `docs v2.12` | 2026-12-02 | **Todo 视图口径 + 审计目标名 + 提醒规则统一**：`02` 新增 §7.3 视图与交互（四象限判定、看板列规则、日历日/周/月/列表、月视图 6 周固定条带与「+N more」、拖拽 60px 与 ←/→ 切换）、§7.1 补 `tags`/`reminders`/`repeatRule`、§7.2 提醒改「显式优先 + 09:00 + 逾期 7 天 + 基准回退」、§8.3 工具 16 → 18（补 `send_email`/`run_job`）、§10 接口补 `POST /api/jobs/{id}/run`、§10.2 目标名快照与短 id 规则、§12 移动端 Todo 能力；`03` §4.1 迁移数 20 → 26、§4.2 恢复 `triggerJob`/`runJobTool` 与 MCP 审批、§6.1 补 `000013`、§6.2 `tasks` 补三列、§7.2 补站内信/审计接口并拆分 `index-status`、§9 工具数；`05` §2 配置表补 `ai.chat.default`/`gateways[]`/`thinking` 与示例项、§7 迁移基线改 `000013`；`06` §9 补提醒口径变更说明；`07` §2 现状表把已实施四项改为「已实施」；本文件头/§3.2/§4/§6 同步；根 `CHANGELOG.md` 记 MCP 审批恢复与提醒规则 | `2ac0c57` + 工作树 |

| `docs v2.11` | 2026-12-01 | **站内信 + 全平台审计 + 桌面工作台**：桌面壳（Activity Bar / 侧栏 / 卡片列表）与深浅两版原型 `desktop-ui*.html`、`parity-audit.md`；Todo 标签（000008）、精确提醒（000009）、重复规则（000011）；定时任务详情按原型 14 屏（左表单整列 + 右栏三卡、Definition 内联编辑、投递策略卡）与运行视图按 15 屏重排，列表最近状态改以 `job_runs` 为准；站内信 `inbox_messages`（000010）+ `/api/inbox` + 首页铃铛未读浮层，任务结果默认投站内信、邮件改为显式（`notify.email` 或流程 `tool/send_email`，收件人 `email:<地址>` 参数级预授权）；审计 `audit_logs` + `/api/audit` + `/audit` 页面（分类筛选 / detail 展开 / CSV 导出 / 用户列显示用户名），`000012` 扩到全平台写请求与 AI（`ai.chat` / `ai.run.finish` / `tool.*` / `ai.approval`），只记字段名不落原文、IP 存网段、保留 180 天（`schedule.NewAuditRetentionJob`）；新增 `08-aijob-notify-audit-design.md`；同步 `01` §SPA 路由、`02` §2.1/§10、`03` §5.8/§5.10/§6.1/§6.2/§6.3、`05` §8/§9、`06` 现行状态、本文件 §2/§3.2/§4 与根 `CHANGELOG.md` | `d038311` + 工作树 |
| `docs v2.10` | 2026-11-27 | **编排 llm 步流式化 + CI 风格步骤日志**：后台模型调用统一改流式（`aiChatRound` 返回本轮 `usage`、`streamAIReader` 承接逐行解析与 `onDelta` 增量回调、`parseAIDataLine` 返回正文/思考增量），一步 llm 跑几分钟期间也能看到轮次与首字；`pipeline.RunContext` 增 `SetLogHook` 与 `Logf`，`StepResult` 增 `log`（单步 64KB 截断），执行包装层与 `execPipelineLLM` / `aiChatAgent` 记录轮次、首字、耗时、`finish_reason`、工具名与参数、返回字节、tokens；SSE 新增 `log` 事件（200ms 合批、订阅回放），`GET /api/pipeline/runs/{id}` 运行中也带日志；Inspector 拆「输出 / 日志」页签（自动跟底、复制），`formatDuration`（147548ms → 2m28s）替换执行记录与流程图 chip 的毫秒显示；前端运行视图重设计（`AiJobsView` 把「叠加」升级为运行视图：DAG 只管状态、运行控制台按到达顺序合并全部步骤日志并支持按步骤过滤 / 复制 / 折叠 / 自动跟底，立即执行、执行记录「查看运行日志」、进页面自动跟随最近的 running 执行三种入口统一，`onLog` 的 `reset` 回放改为覆盖，`useJobRuns` 删去 3s 轮询与 `runLiveSteps`）；同步 `02` §9.3/§9.4、`03` §5.9/§7.3、根 `CHANGELOG.md` | `v1.3.0` + 工作树（未提交） |
| `docs v2.9` | 2026-11-27 | **写工具审批新增「本会话内允许该工具」（对话级权限档，对标文档 P2-1）**：`aiApprovalHub` 增 `allow` 放行表（键 `userID + 前端 sessionId`，12 小时未使用失效、条目达 256 时清理过期会话），`aiApproval` 记 `sessionKey`/`toolName`/`rememberable`，`resolve` 改收 `aiApprovalDecision`（declined / approve / allowSession）；命中放行时跳过 `approval_request`、直接 `approval_resolved{remembered:true}` 后执行；`aiTool` 新增 `AlwaysConfirm` 标记 `delete_job` 与 MCP 工具始终逐次确认；`POST /api/ai/approval` 收 `allowSession` 并回 `{status,remembered}`；前端 `ToolCallList` 增「本会话内允许」按钮与「会话内已授权」徽标，`useAIChat.approveToolCall` 增第三参数；同批纳入编排运行进度重构（`Runner` 单一状态源、运行态进内存 `pipelineLive` 并直推 SSE、终态归档一次 `pipeline_runs`、`StepResult` 增 `attempt`/`attempts`/`startedAt`、前端「第 N/M 次」与本地走秒、Inspector 按 id 实时取结果、`/api/pipeline/runs/` 跳过压缩与 `ctx.Record()`、启动回收遗留 `running` 行）；同步 `02` §8.3/§9.2/§9.3、`03` §5.3/§5.9/§7.3、`07` §3.4 与状态行、根 `CHANGELOG.md` | `v1.3.0` + 工作树（未提交） |
| `docs v2.8` | 2026-11-27 | **新增 `07-ai-capability-benchmark.md`**：对标 CodeBuddy 5.0.0 发布说明，核对工作台现状（前端 `buildPayloadHistory` 静默丢最旧轮次、`usage` 只有整轮聚合、`aiApprovalHub` 无会话级放行、`sqlite_fts5` 仅 RAG 在用），列出六项演进候选与 P0/P1/P2 优先级、不采纳清单、三条待确认项；同批纳入 P0 首项落地——AI 对话 **`trace` 事件与会话轨迹**（`aiTraceStep` / `aiTraceToolNames`、`forwardAIStream` 记录 TTFT、`runAIChatToolRound` 返回失败数、`ai_runs.events` 落 `trace`、前端 `TraceStep` + `AiMessage` 轨迹表格）、**上下文用量分项**（`aiContextBreakdown` 随 trace 下发，`buildAIChatPayload` 在组装时按系统提示词 / 检索片段 / 工具定义 / 历史分别累计 `aiEstimateTokens`）、**长会话压缩**（迁移 `000007`、`POST /api/ai/sessions/{id}/compact`、`aiCompact*` 摘要逻辑、前端「摘要 + 水位之后原文」组装与 `AiSummary.vue`）、**编排 DAG 运行态动效**（`StepResult` 初始 `pending`、`PipelineGraph` 运行中呼吸环与流动连线、`overlayRun` 实时跟随），同步 `02` §8.2/§8.6/§9.2/§9.3、`03` §5.3/§5.9/§6.1/§6.2/§7.2/§7.3、本文件 §2/§3.2/§4 与根 `CHANGELOG.md` | `v1.3.0` + 工作树（AI 提示词协议优化与 trace 未提交） |
| `docs v2.7` | 2026-11-26 | **信件式结果邮件与 AI 排版**：定时任务结果邮件改为固定信件外框（品牌 / 用户名问候 / AI 正文 / 落款 / 页脚）+ 模型整理正文版式；新增 `notify/email_letter.go`（`renderLetterEmailHTML` / `sanitizeAIHTML` / `htmlToPlainText`）与 `server/email_format.go`（`notifyFormatPrompt` / `formatNotifyBody`），`EmailNotifier` 注入 `BodyFormatter`（60s 超时，失败降级卡片式模板）；`UserNotifyEvent` 改带 `JobName` / `UserName`；原型稿 `docs/email-template-preview.html`；同步 `02` §10/§14、`03` §1/§2/§5.8/§9、`04` 单测清单、`05` §3/§9/§10、根 `README.md` Features 与本文件 §3.2/§4 | 同一代码基线 + 工作树（未提交） |
| `docs v2.6` | 2026-11-26 | **AI 提示词定时任务按白名单自主调工具**：`ai` target 的 `allowWrite` 既是模型唯一可见工具白名单、也是该步静态预授权，归一化写进 `llm` 步 `with.tools`；新增非流式 Agent 循环（`aijob_agent.go`，最多 5 轮、轮满强制出文本、越权工具以 error 回灌）、创建时白名单校验、`Retryable` 按写类工具判定；同步 `02` §9.3/§10、`03` §5.8/§6/§9/§10、`04` 单测清单、`05` §7/§9、`06` 顶部现行状态、根 `README.md` Features 与本文件 §3.2/§4；同批纳入 `GET /api/tasks` 列表摘要化（`contentPreview` 80 → 24 rune、短正文不下发、删 `TaskItem.text`/`done` 与响应外层 `version`/`lastUpdated`），同步 `02` §7.1/§7.2、`03` §5.6/§10、根 `CHANGELOG.md` | 同一代码基线 + 工作树（未提交） |
| `docs v2.5` | 2026-11-25 | **编排运行实时进度链路**：新增 SSE 端点 `GET /api/pipeline/runs/{id}/stream`（推送源为 pipeline_runs 表 1s 轮询，`progress` 推整份快照、终态 `end` 关闭、15s 心跳防代理掐断、连接寿命上限 = 执行总超时 + 1min），前端 `streamPipelineRun` + `AiJobsView`「立即执行」后实时叠加流程图（「运行中…」指示、断流降级拉取最终结果、终态刷新执行记录）；两处缺陷修复同步成文：`withToolContext` 经 `db.GetUserNames` 反查补齐 `userName`/`orgName`（修定时任务里 `reindex_files` 拿空用户根目录、扫 0 文件"成功"）、`notify_user` 发布事件改用 `context.Background()`（修异步订阅者 `context canceled`）；同步 `02` §9.1/§9.2、`03` §5.8/§10、`05` §9、根 `README.md` | `v1.3.0-26-gc0577c4` + 工作树（未提交） |
| `docs v2.4` | 2026-11-25 | **编排模板概念整体移除**（迁移 000027 删两张模板表与模板 API）：编排 Definition 内联进 `jobs.target_json`、流程图 / 节点 Inspector / 运行叠加 / 立即执行并入 `/jobs`、`supportedTriggerTargets` 只留 `job`；同步 `01`/`02`/`03`/`04`/`05`/`06`/根 `README.md`；`06` 转为设计决策记录并标注现行状态；迁移基线 26/52 → 27/54、表 24 → 22 项 | `v1.3.0-26-gc0577c4` + 工作树 000027 |
| `docs v2.3` | 2026-11-25 | 定时任务执行对象多态化与调度收敛：`jobs` target 五列（000022）、`jobs` 去调度列 + `schedule_triggers.lease_until` + job 规则回填（000023）、`job_runs` 详情列（000024）、`jobs.retry` 重试（000025）、模板版本历史（000026）；`02` §2.1/§8.3/§10/§13/§14、`03` §2.1/§5.8/§5.9/§6/§7.2/§8/§10、本文件 §2/§3.2/§6 同步；新增 `06` 设计文档；迁移基线 20/40 → 26/52，关闭 D20 | `v1.3.0-26-gc0577c4` + 工作树 000021–000024 |
| `docs v2.2` | 2026-11-25 | 追平 `c0577c4`：编排模板 CRUD/手动触发、通用定时触发规则（000018–000020）、DAG `needs`/`when`/`retry` 与同层并行、`/pipelines` 流程图与模板页、AI 对话 300ms 游标恢复/多会话/`AiMessage`/PC 左栏三 tab；同步 `01`/`02`/`03`/`04`/`05` 的文件头与正文，迁移基线 17/34 → 20/40、表 21 → 23 项，关闭 D16/D18；**移除 `archive/` 归档目录与 A1–A3 编号、删除 §5.6 归档规则**，关闭 D14、D19 收敛为代码注释旧路径 | `v1.3.0-26-gc0577c4` |
| `docs v2.1` | 2026-11-24 | 全量重建新增孤儿索引清理（严格「文件已不存在」判定、按 owner 隔离、`pruned` 计数）；同步 `05` §5.3–§5.5/§9、`02` §8.4/§14、`03` §5.5/§10 | 同一代码基线 + 本次未提交改动 |
| `docs v2.0` | 2026-11-24 | **重建**：主文档加两位序号并重命名；新增 `01` 快速开始、`04` 构建与发布、`05` 配置与运维；`02`/`03` 全量重写并追平后台 run / 1b 恢复 / 声明式编排；根 `README.md` 的 Quick Start 与 Release Process 迁入 `01`/`04` 并改为链接；历史设计稿与模板预览归拢 `archive/`；建立编号规则；偏差清单复核 | `v1.3.0-25-g517f88c` + 工作树 000017 |
| `docs v1.0` | 2026-11-24 | 初建三套文档（功能说明 / 软件设计 / 文档中心）+ 维护规范与偏差清单 | `v1.3.0-23-g8f70235` / 迁移 000015 |
| （历史）v1 | 2026-08-21 | `rbac-design.md`、`migration-strategy.md` 设计稿 | 当时的存量库与自愈式迁移 |
| （历史）— | 未记录 | 邮件模板预览 | 随邮件模板功能引入 |

> 本表只记文档变更；功能与缺陷变更见根 `CHANGELOG.md`。历史行中的 `archive/` 与旧设计稿 / 模板预览文件名仅为追溯记录，当前 `docs/` 已不含这些文件。

## 5. 文档维护规范

### 5.1 单一事实源

| 信息类别 | 唯一权威文档 | 代码事实来源 |
|---|---|---|
| 环境、首次启动、初始化、部署 | `01-getting-started.md` | `Makefile` / `config.yaml` / `handleSetPassword` |
| 功能、操作流程、参数、限制、FAQ | `02-functional-guide.md` | handler / 前端组件 |
| 架构、流程时序、表结构、接口、取舍 | `03-design.md` | `internal/*`、`frontend/src/*` |
| 构建、质量门禁、打包、发布 | `04-build-and-release.md` | `Makefile` / `vite.config.ts` / `scripts/package.sh` |
| 运行期配置、索引运维、备份、故障排查 | `05-operations.md` | `config.go` / `rag` / `scripts/ragclean.go` |
| 文档导航、编号、版本、更新记录、规范、偏差 | `docs/README.md` | `git describe` / `CHANGELOG.md` |
| 每次代码变更的记录 | 根 `CHANGELOG.md` `[Unreleased]` | 提交内容 |

同一事实只在一处展开，其他文档用相对链接引用，避免副本各自漂移。

### 5.2 变更触发规则

| 代码变更 | 必须同步 |
|---|---|
| 新增/修改 REST 接口、SSE 事件或请求响应字段 | `03` §7 → `02` 对应模块 → 根 `CHANGELOG.md` |
| 新增配置项 / 环境变量 | `config.yaml` → `05` §2/§3 → `03` §3/§9 → 根 `CHANGELOG.md` |
| 新增数据库迁移 | `03` §6 → 本文件 §3.2 迁移基线 → 根 `CHANGELOG.md` |
| 新增/调整内置工具或审批策略 | `02` §8.3 → `03` §5.3/§9/§10 → 本文件 §3.2 工具数 → 根 `CHANGELOG.md` |
| 新增前端页面或路由 | `router/index.ts` + **`config.yaml` 的 `routes`** → `02` §12 → `03` §9 → 根 `CHANGELOG.md` |
| 新增/修改基础组件、令牌、主题或页面样式 | [`11-ui-design-system.md`](11-ui-design-system.md) 对应章节（§3/§4/§5/§6）→ 根 `CHANGELOG.md` |
| 新增事件 topic / 通知渠道 / 定时 job | `03` §5.8 → `02` §10 → 根 `CHANGELOG.md` |
| 新增编排能力类别 | `internal/pipeline` + `server/pipeline.go` → `02` §9 → `03` §5.9/§9 → 根 `CHANGELOG.md` |
| 构建链、Makefile target、打包或发布流程变化 | `04` → `01` §3 → 根 `CHANGELOG.md` |
| 限制条件、默认值、行为边界变化 | `02` §13/§14 → `05` → `03` §10 → 根 `CHANGELOG.md` |
| 架构决策变化 | `03` §2/§10；必要时 `docs` 版本 MINOR+1 |
| 文档编号/结构/基线变化 | 本文件 §1/§2/§3/§4，并在根 `CHANGELOG.md` 记一条 |
| 发现既有文档与代码不符 | 本文件 §6 登记；修正后更新该行状态 |

**每次功能变更都要更新根 `CHANGELOG.md` 的 `[Unreleased]` 段**（Keep a Changelog、中文、条目带技术细节），文档同步与代码变更放在同一次交付中。

### 5.3 写作约定

- 中文撰写；表格优先，避免长段叙述；章节编号稳定，跨文档引用用「文件名 + 章节号 + 相对链接」。
- 引用代码使用「文件路径 + 函数/类型/常量名」，**不写行号**（行号随提交漂移）。
- 配置说明必须区分**代码默认值**、**`config.yaml` 示例值**与**运行回退值**。
- 不把未证实的意图写成事实；无法确认的行为标注「不确定」或列入 §6。
- 描述实现现状保持中性（记录事实，不在文档中作缺陷判断）。
- 主文档用 `NN-name.md` 命名；新增时优先追加末尾序号，避免全量改链接。
- 相对链接必须在提交前验证可达（§5.4）。

### 5.4 提交前检查清单

- [ ] 代码变更已在根 `CHANGELOG.md` 的 `[Unreleased]` 留条目
- [ ] §5.2 触发规则中命中的文档章节均已更新
- [ ] `03` §7.2 路由清单与 `Server.App()` 一致
- [ ] `05` §2/§3 配置与环境变量和 `DefaultConfig`、`ApplyEnv`、`config.yaml` 一致
- [ ] §3.2 的迁移基线、内置工具数、SSE 事件数与代码一致
- [ ] 新增前端路由已在 `config.yaml` 的 `routes` 注册 `__spa__`
- [ ] §4 更新记录、§3.2 代码基线已刷新（如涉及）
- [ ] §6 偏差清单已复核，新增偏差已登记或已消除
- [ ] **全部文档相对链接可达**（重命名/移动文件后尤其要检查）
- [ ] 文档编号连续，本文件 §2 表格与实际文件名一致

### 5.5 一致性核对方法

| 核对项 | 代码位置 | 文档位置 |
|---|---|---|
| 路由与中间件 | `internal/server/server.go` 的 `App()` 及三个全局中间件 | `03` §2.2 / §7.2 |
| 配置与环境变量 | `internal/config/config.go` 的 `DefaultConfig` / `mergeConfig` / `ApplyEnv`、`config.yaml` | `05` §1–§4 |
| 表与迁移 | `internal/db/migrations/*.sql`、`EnsureVecIndex` / `EnsureFTS` | `03` §6、`05` §7 |
| 内置工具 | `internal/server/aitools.go` 的 `aiTools`（`Name`/`NeedApproval`）与 `pipelineTool()` | `02` §8.3、`03` §9 |
| SSE 事件 | `internal/server/ai.go` 的 `sseWriteEvent`、`frontend/src/api/ai.ts`（含 `getAIRun(offset)` 的 `delta`） | `03` §7.3、`02` §8.2 |
| 编排定义 | `internal/pipeline/pipeline.go` 的 `Definition`/`Step.Needs`/`When`/`Retry`/`Layers()`/`Runner`、`server/pipeline.go` 的 `runPipeline` | `02` §9、`03` §5.9 |
| 定时任务与通用触发 | `server/aijob_target.go` / `aijob_exec.go` / `aijob_trigger.go`、`internal/db/cron_triggers.go`、`internal/schedule/triggers.go` 的 `NewTriggersJob`/`TriggerHandler`、`server/pipeline_http.go`、`server/schedule_triggers.go` | `02` §9/§10、`03` §5.8/§5.9/§6/§7.2 |
| 事件 topic | `internal/schedule/jobs.go` 的 `KnownTopics`、`notify/email.go` | `03` §5.8 |
| 业务码 | `internal/server/codes.go` | `02` §3 |
| 前端路由与分流 | `frontend/src/router/index.ts`（定时任务与编排共用 `/jobs`）、`config.yaml` 的 `routes` | `02` §12、`03` §5.10 |
| 构建与发布 | `Makefile`、`frontend/package.json`、`vite.config.ts`、`scripts/package.sh` | `04` |
| 版本基线 | `git describe --tags --always --dirty`、迁移目录最大编号 | 本文件 §3.2 |

建议节奏：**每次功能变更随提交核对**；**发版前**全量复核 §6。

## 6. 已知文档偏差清单

> 约定：根 `README.md` 中与构建/发布相关的章节已迁入 `01`/`04`；其余过时描述**仅登记、暂不修改**。

| # | 位置 | 过时/不准确描述 | 当前事实 | 状态 |
|---|---|---|---|---|
| D01 | 根 `README.md` API Endpoints | `/__map__`、`/__tree__`、`/tasks.json` GET/PUT | 实际 `/api/map`、`/api/tree`、`/api/tasks*`；`PUT /api/tasks` 自 1.3.0 废弃，改为带 `baseRevision` 的 `PATCH/POST/DELETE /api/tasks/{id}` | 待修正 |
| D02 | 根 `README.md` Database | 表清单含 `visit_logs`、`version_json`，密码写 SHA-256 | 两表/列已删；密码 bcrypt（仅兼容旧 SHA-256 存量）；现行表清单（含新增 `job_state`、`tasks.completed_at`、`inbox_messages.replied_at`）见 `03-design.md` §6.2 | 已修正 |
| D03 | 根 `README.md` Directory Structure | `internal/` 只列 3 个包；Vite 多入口 `todo.html`；`scripts/` 只列 `package.sh` | 9 个包（含 `pipeline`/`rag`/`schedule`/`notify`/`mcpclient`/`sqlitevec`）；Vite 单入口；`scripts/` 另有 `ragclean.go` | 待修正 |
| D04 | 根 `README.md` AI Agent Tools | 标题写「13 个」，表格列 12 个 | 实际 **20 个**（含 `search_files`、`reindex_files`、`reindex_status`、`run_pipeline`、`send_email`、`run_job`、`delete_task`、`list_contacts`）；11 个需审批，`create_task` / `list_tasks` / `list_contacts` 不需要 | 待修正 |
| D05 | 根 `README.md` Quick Start | "open http://localhost:80" | 代码默认 `8080`，`config.yaml` 示例 `8001` | **已修正**（v2.0 迁入 `01`） |
| D06 | 根 `README.md` Quick Start / Build Targets | `make build` 称「只改 Go 代码直接 build」 | `build: frontend`，每次重建前端；已写入 `04-build-and-release.md` §3/§4 | **已修正**（v2.0） |
| D07 | 根 `README.md` Configuration / Environment Variables | `hidden` 默认值不全；`ai` 段缺 `site_url`/`max_distance`/`judge_model`/`digest_model`；环境变量表缺 7 项 | 见 `05-operations.md` §2/§3 | 待修正 |
| D08 | 根 `README.md` Features 末尾 | `- **CORS Security**` 孤立 bullet 落在功能矩阵表之后 | 应归入 Security 章节 | 待修正 |
| D09 | `frontend/src/api/ai.ts` 注释 | 审批「60s 未确认」 | 后端 `aiApprovalTimeout = 5 * time.Minute` | 待修正 |
| D10 | `internal/config/config.go`、`config.yaml` 注释 | 「4 个内置工具」 | 20 个 | 待修正 |
| D11 | `embed.go` 注释、`isUIAsset` 白名单、`config.yaml` 的 `/todo.html` 别名 | 存在 `todo.html` 多入口 | `frontend/dist` 无该文件，属历史遗留 | 待修正 |
| D12 | `internal/notify/email.go` 头注释 | 提到 `EMAIL_USER` 环境变量 | 实际只有 `EMAIL_PASS`；`user` 来自 `config.yaml` | 待修正 |
| D13 | `internal/server/upload.go` 注释 | 「编辑器保存也走本接口」 | 前端仅侧栏上传、文件选择器上传、AI「回复保存为文件」调用 `uploadFiles` | 待修正 |
| D14 | 原 `archive/rbac-design.md`、`archive/migration-strategy.md` | 状态「设计中 / 未实施」，含 `CGO_ENABLED=0` + modernc、`org_features`、自愈式迁移 | 结论早已被取代：mattn + cgo + sqlite-vec、`user_org_feature`、golang-migrate 版本化迁移（基线 000020）；`docs v2.2` 已移除归档目录与这两份设计稿 | **已移除（docs v2.2）** |
| D15 | 提交 `5d28238`（000016 `ai_runs` 等） | 初版文档未包含 | v2.0 已纳入 `02` §8.5、`03` §5.3/§5.4/§6 | **已同步** |
| D16 | 提交 `c0577c4`（000017 编排引擎） | v2.0 撰写时属未提交的工作树增量 | `02` §9、`03` §3/§5.9/§6/§10 已纳入；000017 已随 `c0577c4` 提交 | **已提交并复核（docs v2.2）** |
| D17 | 根 `README.md` Features / API Endpoints | 未覆盖后台运行、编排模板/定时触发、断点恢复等新能力 | `docs v2.3` 已补 Features（编排、定时任务四类执行对象）、AI 工具 16 个、编排 / 模板版本 / 通用触发 API；断点恢复见 `02` §8.5 | **已补充（docs v2.3）** |
| D18 | 提交 `c0577c4`（000018–000020 编排模板与通用定时触发） | v2.0 正文未包含（`pipeline_templates` 表、HTTP 直调入口、cron 触发模板、共享 `runPipeline` 核心） | 模板只存 Definition，cron/启停/状态已迁至 `schedule_triggers`（000019/000020）；`docs v2.2` 已写入 `02` §9、`03` §5.9/§6/§7.2、`05` §4/§7 | **已同步（docs v2.2）** |
| D19 | `internal/notify/email_template.go` 注释、根 `CHANGELOG.md` 历史条目 | 仍写 `docs/email-template-preview.html` 及旧 `design.md` / 迁移基线 000015 路径 | 邮件模板预览与两份历史设计稿已删除；`CHANGELOG.md` 历史条目按「不删历史行」保留 | **已修正（docs v2.16，`email_template.go` 头注释改指 `notify-email-prototype.html` 并说明卡片式只服务提醒邮件）** |
| D20 | 本文件 §3.2 / `03` §6.1 / `05` §7 迁移基线 | `docs v2.2` 写 `000020_pipeline_templates_pure`（20 个版本 / 40 个脚本）；`docs v2.11` 写 `000012`（12 个版本 / 24 个脚本）、`03` §4.1 写「20 个内嵌迁移」 | squash 后现行 **13 个版本 / 26 个脚本**，最高 `000013_audit_target_label`；§3.2、`03` §4.1/§6.1、`05` §7 已同步 | **已修正（docs v2.12）** |

| D21 | `02`/`03`/`05`/`06`/根 `README.md` 的编排模板描述 | `docs v2.2`/`v2.3` 把编排模板写成独立功能（`/pipelines` 页、模板表/版本表、模板 CRUD API、`pipeline_template` 触发目标） | 000027 已整体移除模板概念：编排 Definition 内联进 `jobs.target_json`，流程图能力并入 `/jobs`；`06` 转为设计决策记录并加顶部现行状态说明，`02`/`03`/`05`/根 `README.md` 同批同步；结果为邮件跳转死链 `/pipelines?run=` 改 `/jobs?id=` | **已同步（docs v2.4）** |

新增偏差时追加一行并写清「位置 / 描述 / 当前事实 / 状态」；修正后把状态改为「已修正（版本）」，不删除历史行，便于追溯。
