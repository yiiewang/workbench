# 原型 vs 实现 一致性排查清单

> 2026-12-01 全量对照：桌面 17 屏（`desktop-ui.html`）+ 移动 10 屏（`mobile-ui.html`）。
> 维度：视觉样式 / 信息结构与文案 / 交互行为。严重度：高=功能或结构缺失，中=明显偏差，低=细节微差。
> 有意差异 = 之前明确决定不做或数据源不存在的项，列出仅供备案，不建议修复。
>
> **2026-12-01 增量（站内信 / 投递策略 / 审计，桌面 21 屏）**：新增或改写的 02 屏（铃铛 + 站内信浮层）、14 屏（结果投递策略卡与邮件开关）、15a 屏（审计日志 `/audit`）在设计阶段就与实现同步产出，已逐项核对无差异，不再列入下表；本轮未重跑 01–13/16 屏的既有对照结论。
>
> **2026-12-01 二次增量（页面头部统一）**：实现侧新增 `components/shell/PageTopbar.vue`，Todo / 定时任务列表 / 任务详情 / 用户管理 / 审计五屏头部统一走原型 `.topbar` 的尺寸与字号（60px、26px 内边距、标题 15.5px、说明 11px、底部分隔线）。下表里这几屏关于头部高度/字号/分隔线/内边距的样式差异项作废；首页工作台头与文件页标签栏按原型保持独立，不在统一范围内。

## 桌面端

### 01 登录（`LoginView.vue`）— 还原度高
| 维度 | 差异 | 原型 | 实现 | 严重度 |
|---|---|---|---|---|
| 文案 | login-foot：原型含版本号与公司名「© 2026 Workbench · v0.4.2 · 蓝鲸科技私有部署」；实现仅「Workbench · 私有部署」 | desktop-ui.html:1165-1171 | LoginView.vue:93-97 | 低 |
| 文案 | login-hint：原型「演示身份 demo / demo123」；实现「需要账号请联系 contact@example.com」 | desktop-ui.html:1207-1210 | LoginView.vue:168-171 | 低·有意（不放演示凭据） |
| 交互 | User ID 输入框常驻 `focus` 高亮样式，原型 focus 表聚焦态 | desktop-ui.html:1181 | LoginView.vue:109 | 低 |
| 交互 | 实现多出：错误横幅、loading spinner、密码可见切换（原型为静态眼图标） | — | LoginView.vue:150-164 | 低·增强 |

### 02 功能首页（`HomeView.vue`）— 结构还原度高
| 维度 | 差异 | 原型 | 实现 | 严重度 |
|---|---|---|---|---|
| 交互 | 全局 ⌘K 搜索未实现：原型搜索框为全局搜索入口；实现点击只是跳 `/file` | desktop-ui.html:1254-1258 | HomeView.vue:214-218 | 中 |
| 文案 | 功能卡 foot：原型带统计（如「128 个文件 · 2 个分享」「下次执行 15:10」）；实现为通用文案（「N 个条目」「按 cron 自动执行」） | desktop-ui.html:1291-1309 | HomeView.vue:151/162/172/182 | 低·有意（部分统计无数据源） |
| 文案 | Hero 副标题：原型为动态任务摘要句；实现为静态介绍句 | desktop-ui.html:1271 | HomeView.vue:231-234 | 低 |
| 文案 | Hero tag：原型「Good evening · AI 助手 gpt-4o 在线」；实现「AI 工作台 · 组织协同」（问候语在 h2） | desktop-ui.html:1269 | HomeView.vue:229-230 | 低 |
| 视觉 | 通知铃铛粉点：原型有红点；实现无 | desktop-ui.html:1259-1262 | HomeView.vue:219-221 | 低 |
| 文案 | 最近文件行 sub：原型「2 分钟前 · 12.4 KB」相对时间；实现「根目录 · 大小」 | desktop-ui.html:1322 | HomeView.vue:288 | 低 |
| 视觉 | 任务优先级 pill「低」：实现加 `ok` 绿色样式，原型为中性灰 | desktop-ui.html:1378 | HomeView.vue:97 | 低 |

### 03 账号弹窗（`DefaultLayout.vue`）— 还原度高
| 维度 | 差异 | 原型 | 实现 | 严重度 |
|---|---|---|---|---|
| 信息 | kv 列表无「通知邮箱」行（原型有 4 行：User ID/Org ID/Role/通知邮箱） | desktop-ui.html:1467-1472 | DefaultLayout.vue:305-310 | 低 |
| 交互 | 组织列表仅 `orgs.length > 1` 时显示；原型静态展示两个组织 | desktop-ui.html:1452-1463 | DefaultLayout.vue:287 | 低·合理 |

### 04 文件浏览器（`IndexView` + `ExplorerSidebar` + `TabBar` + `AiChat`）
| 维度 | 差异 | 原型 | 实现 | 严重度 |
|---|---|---|---|---|
| 结构 | **收藏功能缺失**：原型 Explorer 树有「收藏」分区（★ 星标文件 + 管理） | desktop-ui.html:1602-1612 | ExplorerSidebar.vue 无 | 高 |
| 结构 | Explorer 树内无「分享」快捷分区（原型在树底列出有效分享）；实现分享独立为 My Shares tab | desktop-ui.html:1614-1619 | FileSidebar.vue:26-42 | 低·有意（信息架构已定） |
| 文案 | 侧栏头操作：原型「新建文件/新建文件夹/刷新」；实现「上传/刷新」（新建走右键菜单） | desktop-ui.html:1526-1528 | ExplorerSidebar.vue:127-141 | 低 |
| 交互 | tab 无 dirty 圆点；状态 pill 是「只读」而非「已保存」——原型暗示可编辑保存，实现定位为只读浏览器 | desktop-ui.html:1631/1646 | TabBar.vue:113/119 | 中·产品定位差异 |
| 文案 | tab 动作：原型纯图标（分享/下载/**更多**）；实现为图标+文字 Share/Download、无「更多」，多出「AI 摘要」按钮 | desktop-ui.html:1646-1650 | TabBar.vue:118-150 | 低 |
| 文案 | statusbar：原型 ⎇ master / 语言 / UTF-8 / AI 已连接 / Ln,Col / Spaces；实现为 预览来源 / UTF-8 / 体积 | desktop-ui.html:1696-1704 | EditorArea.vue:209-213 | 中 |
| 交互 | AI 常驻栏形态：原型右栏直接是对话流 + 上下文 chips + composer；实现为「会话/索引/消息目录」三 tab 侧栏 + 可开关浮动面板（剧场模式） | desktop-ui.html:1707-1756 | AiChat.vue / AiRailPanel.vue | 中·实现更完整 |
| 信息 | 上下文引用：原型独立 ctx-card 列 chips；实现融进消息 @ 引用与 composer chips | desktop-ui.html:1730-1736 | AiComposer.vue | 低 |

### 05 Markdown 预览（`MarkdownPreview` + `MarkdownToc`）— 核心能力齐全（mermaid/表格/标题折叠/==高亮==/TOC 跟随）
| 维度 | 差异 | 原型 | 实现 | 严重度 |
|---|---|---|---|---|
| 结构 | doc-meta 徽标行（已分享 / 关联任务 2 / AI 摘要已生成 / 大小）未实现 | desktop-ui.html:1825-1830 | — | 中 |
| 结构 | TOC 底部 toc-stat（关联任务 / 引用来源）未实现 | desktop-ui.html:1868-1871 | MarkdownToc.vue | 中 |
| 信息 | lead 元信息行（更新于 / 作者 / 版本）无对应样式 | desktop-ui.html:1832 | — | 低 |
| 文案 | statusbar 无字数统计与行号（原型「1,284 字 / Ln 42」） | desktop-ui.html:1875-1880 | EditorArea.vue:209 | 低 |

### 06 我的分享（`SharesSidebar` + `ShareModal`）— 完全对齐
| 维度 | 差异 | 原型 | 实现 | 严重度 |
|---|---|---|---|---|
| 视觉 | 侧栏底无限流提示 note（「密码错误 5 次/5 分钟限流 · 撤销立即失效」） | desktop-ui.html:1934-1936 | SharesSidebar.vue | 低 |
| 信息 | 创建弹窗逐字段对齐（path/max access/密码/备注/生效/过期/密码 switch）✓ | desktop-ui.html:1976-2028 | ShareModal.vue:119-234 | — |

### 07 分享访问（`IndexView` 分享模式）— hero/banner/SHARED 标题均在
| 维度 | 差异 | 原型 | 实现 | 严重度 |
|---|---|---|---|---|
| 信息 | 侧栏「链接信息」note（分享者/创建时间/剩余/次数）未见对应实现 | desktop-ui.html:2046-2052 | ExplorerSidebar.vue | 低·待确认 |

### 08–11 Todo（`TodoView` + `TodoSidebar`）
| 维度 | 差异 | 原型 | 实现 | 严重度 |
|---|---|---|---|---|
| 结构 | **标签体系缺失**：原型 09 有侧栏「标签」筛选区（pipeline/移动端/内容）+ 卡片标签 pill（`移动端`、`#keyboard`） | desktop-ui.html:2304-2309/2361-2362 | TodoView.vue:256-266 无标签 | 高 |
| 交互 | 顶栏多出 导入 JSON/清空/导出 三按钮；原型只有 搜索 + ＋新建（搜索 icon 未实现） | desktop-ui.html:2181-2182 | TodoView.vue:156-177 | 低 |
| 信息 | 侧栏「提醒」第二项：原型「精确时刻提醒」；实现「逾期」 | desktop-ui.html:2169 | TodoSidebar.vue:110 | 低 |
| 信息 | 实现多出「状态」分区（待办/进行中/已完成计数）；原型无 | — | TodoSidebar.vue:114-119 | 低·增强 |
| 信息 | 成员行：原型每人显示任务数；实现非本人显示「只读」（任务数只有本人准确） | desktop-ui.html:2162-2164 | TodoSidebar.vue:99 | 低·有意 |
| 信息 | 日历视图计数：侧栏「日历 N」原型为范围内任务数（9）；实现用任务总数 | desktop-ui.html:2158 | TodoSidebar.vue:83 | 低 |
| 视觉 | 日历 cal-head 右侧 4 个状态统计 pill（待办/进行中/已完成/逾期）；实现并入副标题文字 | desktop-ui.html:2507-2510 | TodoView.vue:330 | 低 |
| 信息 | 11 编辑弹窗 sub：原型「最后保存 2 分钟前 · 关联 N 个文件 · Base revision」；实现「自动保存草稿 · 关联 N 个文件」 | desktop-ui.html:2608 | TodoView.vue:108-113 | 低 |
| 交互 | 实现多出延期信息卡（postponed-info）与冲突解决卡（TaskConflictCard） | — | TodoView.vue:476-479/509 | 低·增强 |
| 结构 | 08/09/10/11 主体（象限/看板拖拽/周甘特拖拽/编辑弹窗字段）逐项对齐 ✓ | — | TodoView.vue:146-503 | — |

### 12 AI 对话（`AiChat` + `AiRailPanel` + `AiMessage` + `ToolCallList`）— 完全对齐
剧场模式/流式 pill/审批三键（批准/拒绝/本会话内允许）/思考折叠/调用轨迹（轮次/首字/tokens）/RAG 引用/会话·索引·消息目录三 tab/今天·更早分组 全部在实现中。无差异。

### 13 定时任务列表（`AiJobsView` + `AiJobsSidebar`）
| 维度 | 差异 | 原型 | 实现 | 严重度 |
|---|---|---|---|---|
| 结构 | 顶栏缺失：原型有 topbar（标题/crumbs/搜索任务框/新建）；实现页面直接是 jobs-layout，无搜索 | desktop-ui.html:2862-2871 | AiJobsView.vue:524-541 | 中 |
| 信息 | 「下次执行」列：原型显示下次执行时间（今天 15:10）；实现显示 `lastRunAt` + 已启用/已停用 | desktop-ui.html:2895 | AiJobsView.vue:552 | 中·数据语义不同 |
| 文案 | 任务行 sub：原型为人类描述（「拉取行情 → 生成叙事 → 邮件投递」）；实现为 prompt 截断 50 字 | desktop-ui.html:2891 | AiJobsView.vue:548 | 低 |
| 信息 | 侧栏运行概览：原型「今日执行 18 / 成功率 94%」；实现用已有字段（后端无此统计） | desktop-ui.html:2848-2854 | AiJobsSidebar.vue:13/71 | 低·有意 |
| 交互 | 运行中状态胶囊可点跳详情（↗）、Run log 悬浮概览、内联 console ✓ | desktop-ui.html:2777 | AiJobsView.vue:553-554/561-571 | — |

### 14 定时任务详情（`AiJobsView`）— 逐项对齐
任务名称/cron presets/Definition JSON/静态预授权/失败重试/启用 switch/Next run/执行记录/结果投递 chips 全部在实现中（AiJobsView.vue:655-870）。topbar 按钮组（立即执行/停用/删除/保存）在 AiJobsView.vue:644-652。无差异。

### 15 编排运行（`PipelineGraph.vue`）— 完全对齐
DAG 节点（id/uses/状态+时长）、渐变连线、运行中动效、Inspector、步骤日志、窄屏纵向列表均在；近期已按原型修过窄屏。无差异。

### 16 用户管理（`AdminView.vue` + `AdminSidebar.vue`）
| 维度 | 差异 | 原型 | 实现 | 严重度 |
|---|---|---|---|---|
| 结构 | 右栏缺三张卡：「最近活动」（u-activity）、「账号状态」（状态/通知邮箱/待处理邀请）、「权限提示」 | desktop-ui.html:3463-3483 | AdminView.vue 无 | 中 |
| 交互 | topbar「批量导入」按钮未实现 | desktop-ui.html:3398 | — | 低 |
| 信息 | 主区无「Members / Admins / Invites / Inactive」组织概览统计（原型屏 17 主区） | desktop-ui.html:3527-3532 | AdminView.vue:222 | 低 |
| 信息 | udetail 四行（User ID/Org ID/Mobile/Created）✓；ustats 四卡 ✓；Member Features 开关 ✓ | — | AdminView.vue:261-296 | — |

### 17 新建用户（`AdminView.vue` 弹窗）
| 维度 | 差异 | 原型 | 实现 | 严重度 |
|---|---|---|---|---|
| 视觉 | 角色选择：原型为三张带说明的 role-opt 卡片（user/org_admin/admin + 描述）；实现为下拉 select | desktop-ui.html:3557-3563 | AdminView.vue:406 区 select | 低 |
| 交互 | 「继承组织功能配置」switch 未实现（实现由后端默认继承） | desktop-ui.html:3568-3574 | — | 低·待确认 |
| 信息 | 字段 组织/姓名/初始密码/手机号/通知邮箱 ✓ | — | AdminView.vue:321-343 | — |

## 移动端

### 01 首页（`MHome.vue`）— 对齐
| 维度 | 差异 | 原型 | 实现 | 严重度 |
|---|---|---|---|---|
| 结构 | 快捷入口无「AI 定时任务」wide 卡；hero 副标题由「定时任务」改「历史会话」 | mobile-ui.html:320/328 | MHome.vue:113 | 低·有意（手机端不做 jobs） |

### 02 文件（`MFiles.vue`）— 对齐
| 维度 | 差异 | 原型 | 实现 | 严重度 |
|---|---|---|---|---|
| 信息 | 目录行 sub：原型显示「12 个文件」数量；实现仅目录名 | mobile-ui.html:367-368 | MFiles.vue:110-113 | 低 |
| 信息 | 文件行 sub（大小 · 时间）：实现待逐行确认是否带元信息 | mobile-ui.html:372-375 | MFiles.vue:118-124 | 低·待确认 |

### 03 文件预览（`MFileView.vue` + `FileViewer`）— 对齐（markdown/代码/表格渲染复用全局组件）
### 04/05 AI（`MAI.vue`）— 对齐
历史会话抽屉（左滑入 + 遮罩 + 当前/生成中标记）、上下文摘要 sticky 条、工具调用卡、composer @ 引用均在。无差异。

### 06/07 待办（`MTodo.vue`）— 对齐
| 维度 | 差异 | 原型 | 实现 | 严重度 |
|---|---|---|---|---|
| 信息 | 任务行「📎 2」附件/文件数徽标未实现 | mobile-ui.html:550 | MTodo.vue 任务行 | 低 |
| 结构 | ring/三段筛选/状态三态切换 sheet/正文/kv/关联文件跳预览 ✓ | mobile-ui.html:532-617 | MTodo.vue:151-300 | — |

### 08 我的（`MProfile.vue`）— 完全对齐（用户卡+三统计/账户三行+邮箱行内编辑/组织切换/退出登录）
| 维度 | 差异 | 原型 | 实现 | 严重度 |
|---|---|---|---|---|
| 结构 | 「只读入口」分组（站内信 / 我的分享 / 成员）为新增设计，尚未实现 | mobile-ui.html 08 屏 | MProfile.vue | 待实现 |

### 09 分享访问（`MShareView.vue`）— 对齐（只读提示/页内密码卡/目录下钻/预览）
### 10 登录（`LoginView.vue` ≤900px 单列）— 对齐
### 11–13 只读入口（新增设计，未实现）
站内信 / 我的分享 / 成员三屏为本轮新增原型，实现侧尚无对应页面（`/m/inbox`、`/m/shares`、`/m/members` 均未注册），不作为差异项统计。


## 汇总

**高（功能缺失，2 项）**
1. Todo 标签体系：侧栏标签筛选 + 卡片标签 pill（原型 09）
2. 文件收藏：Explorer 侧栏收藏分区（原型 04/05）

**中（明显偏差，7 项）**
1. 全局搜索未实现（原型 02 ⌘K、04 状态栏 AI 已连接/Ln、08 Todo 搜索 icon 同源）
2. 文件 tab「已保存/dirty」状态：原型为可编辑定位，实现为只读（产品定位差异，需拍板）
3. 05 doc-meta 徽标行 + TOC toc-stat
6. 13 jobs 列表顶栏（含搜索）缺失；「下次执行」列显示的是最近运行而非下次执行
4. 04 statusbar 简化（无 git/语言/行列）
5. 16 用户管理右栏三卡缺失
7. AI 栏形态差异（原型常驻对话列 vs 实现三 tab 侧栏+浮动面板）——实现更完整，建议保持

**低**：其余 30+ 条文案/样式微差与有意差异，见各屏表格。
