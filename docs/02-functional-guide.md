# 功能说明文档

> 面向：使用者 ｜ 代码基线：`v1.3.0-36-g2ac0c57` + 工作树（迁移 `000007`–`000013`）
> 环境、构建与首次启动见 [`01-getting-started.md`](01-getting-started.md)；配置与运维见 [`05-operations.md`](05-operations.md)；构建发布见 [`04-build-and-release.md`](04-build-and-release.md)；架构与接口见 [`03-design.md`](03-design.md)；文档维护规范见 [`README.md`](README.md)。

## 1. 关于本文档

| 项 | 说明 |
|---|---|
| 覆盖范围 | 核心功能、使用场景、操作流程、输入输出、参数、限制条件、常见问题 |
| 不覆盖 | 快速开始/部署步骤、配置默认值与环境变量、构建发布、内部实现与表结构 |
| 事实优先级 | **代码 > 本文档 > 根 `README.md`**；已知偏差登记在 [`README.md`](README.md#6-已知文档偏差清单) |
| 引用约定 | 用「文件路径 + 函数/类型/常量名」定位代码，不写行号 |

## 2. 系统概览

Workbench 是个人开发工作台，交付形态为**一个 Go 二进制**：Vue3 前端产物经 `//go:embed` 内嵌，业务数据全部落在单个 SQLite 文件，用户文件放 `server.static_dir` 磁盘目录。除 AI 网关、向量模型、SMTP、外部 MCP 服务外无外部依赖。

### 2.1 功能地图

| 模块 | 入口（PC / 移动端） | 说明 |
|---|---|---|
| 文件浏览与预览 | `/file` / `/m/files`、`/m/file` | 目录树、多标签、Markdown/代码/JSON/XML/HTML/图片/音视频预览 |
| 文件管理 | 侧栏工具栏、右键菜单 / 不提供 | 上传、新建目录、重命名、移动、删除；软链接识别 |
| 分享 | 文件页 Tab「Share」 / 仅访问（旧入口 `/shares` 重定向到 `/file?tab=shares`） | 密码、有效期、访问次数上限的公开链接 `/s/{token}` |
| Todo 任务 | `/todo` / `/m/todo` | 四象限 / 看板 / 日历（日·周·月·列表）四种视图、标签与重复规则、多重提醒、任务↔文件关联、多设备同步 |
| AI 对话 | 右下浮动面板 / `/m/ai` | 流式对话、推理展示、`@` 引用、Agent 工具与审批、RAG 引用、会话历史、**断连后后台跑完并恢复** |
| 声明式编排 | `/jobs`（任务类型选「编排流程」）；AI 对话内 `run_pipeline` | 把工具/站内 API/LLM 调用编成 DAG 步骤；Definition 内联在定时任务里，由 AI 生成或手动编辑，任务详情页用流程图查看每步结果 |
| AI 定时任务与通知 | `/jobs` / 通过 `/jobs` 访问 | cron 定时执行 AI 提示词 / 工具 / 站内接口 / 编排，执行历史联动 `pipeline_runs`；结果默认投站内信 + 审计，邮件需显式开启或流程内 `send_email` |
| 站内信 | 首页顶栏铃铛 / 不提供 | 未读数、最近 20 条、点条目跳转并标已读；条目上的「回复」写 `replied_at` 并打开 AI 面板、预填引用行（不自动发送）；每用户保留最近 200 条 |
| 审计日志 | `/inbox` 的「审计日志」页签（仅桌面） / 不提供 | 只读查询全平台写操作与 AI 工具/审批记录；按分类/目标过滤、展开 detail、CSV 导出；目标列显示可读名；管理员可查全组织 |
| 用户与组织管理 | `/admin`（仅管理员） / 不提供 | 用户增删改、重置密码、角色、按用户×组织的功能开关 |
| 账号 | Account 弹窗 / `/m/profile` | 通知邮箱、组织切换、登出 |

### 2.2 角色与数据隔离

| 概念 | 取值 | 影响 |
|---|---|---|
| 平台超管 | `admin` | 跨组织管理全部用户，可授予 `admin` 角色 |
| 组织内角色 | `owner` / `admin` / `member` | 前两者对外显示 `org_admin`，可管理本组织成员 |
| 功能开关 | `file` / `share` / `todo` / `admin` / `task_email` | 按「用户 × 组织」配置；前四项控制菜单入口显隐，`task_email`（任务邮件提醒）控制定时任务结果 / 工具发信 / Todo 提醒邮件是否投递（关闭后仅站内信）；关系非 `active` 时所有功能不可用 |

| 用户文件根 | `{static_dir}/{orgName}/{userName}/` | 每账号只能访问自己目录，越界与软链接逃逸被拒 |
| 数据库分区 | `org_id + user_id` | 任务、会话、后台运行、编排运行、RAG 向量按归属隔离 |

> 用户管理入口由角色控制，不叠加 `admin` 功能开关，否则关闭后无法重新开启。
>
> 成员功能面板（Admin → Member Features）由后端元数据驱动：接口下发 `groups`（分组）与 `features`（`code/label/description/icon/group/order/enabled`），前端按分组导航渲染、只渲染当前分组；新增功能只改后端 `FeatureDefs` 注册表即可，未声明的 `group` 自动成组、未知 `icon` / 缺失 `label` 走前端兜底。

## 3. 通用约定

| 项 | 约定 |
|---|---|
| 认证 | `Authorization: Bearer <token>` + `X-Org-Id: <正整数>`；邮箱是用户唯一键（必填、大小写不敏感），登录只认邮箱 |
| 响应信封 | `{ "code": 0, "msg": "ok", "data": ... }`，`code != 0` 即失败 |
| 错误码 | `HTTP 状态码 × 100 + 序号`，如 `40901` 任务冲突、`40902` 重建进行中 |
| 路径参数 | 以 `/` 开头，相对**当前用户根目录**；`..` 与 URL 编码穿越均被拒绝 |
| 日期时间 | 任务 `YYYY-MM-DD`；精确时刻 `HH:mm`（`00:00` = 未指定）；分享时间 RFC3339 |
| CORS | `/api/*` 返回 `Access-Control-Allow-Origin: null`，配合沙箱 iframe；不使用 Cookie |

常用业务码：`40102`/`40103` 缺 token / 无效或过期、`40301` 未设置密码、`40304`/`40305` 分享需密码 / 密码错、`40306`/`41001`/`41002` 分享未生效 / 过期 / 次数用尽、`40901` 任务乐观锁冲突、`40902` 全量重建进行中、`42901` 限流、`50301` AI 未配置。完整清单见 [`03-design.md`](03-design.md#71-统一约定)。

## 4. 文件浏览与预览

**场景**：查看笔记、代码、配置、报告、音视频；Markdown 内链与标题导航；从 AI 引用跳回原文行。

**流程**：打开 `/file` → 侧栏目录树懒加载展开 → 点击文件开新 tab → 按扩展名自动选择预览组件 → 可下载、分享、AI 摘要（仅 Markdown）、查看/新建「关联任务」。

| 输入 | 输出 |
|---|---|
| `GET /api/tree?path=<目录>` | 目录树（受 `server.hidden` 过滤，软链接带 `isLink` 标识） |
| `GET /api/file?path=<文件>` | 原始字节流（需 Bearer） |
| `GET /api/media/ticket?path=<媒体>` | `{url, size}`，`url` 内含 2 小时 HMAC ticket |
| `GET /api/media?...&ticket=...` | Range 流式播放（无需 Bearer，ticket 自带凭证） |
| `GET /api/tasks/by-file?path=...` | 关联了该文件的任务 |

**预览能力**：Markdown（DOMPurify 净化、Mermaid、表格滚动、标题折叠、悬浮目录、`==高亮==`）、代码（highlight.js、行号、`#region` 折叠、超大文件降级）、JSON/XML 树、HTML（沙箱 `srcdoc` + 锚点拦截）、图片、音视频、二进制卡片。

**打印**：标签栏操作组提供 `Print`（Share / Print / Download 并排）。只打印当前预览正文：把 `.file-viewer` 克隆进隐藏 iframe 并带上页面样式，页头补「文件名 + 路径 + 打印时间」，侧栏 / 标签栏 / 按钮 / 悬浮目录不进纸面；打印样式强制浅色（深色主题下也是白底黑字），摊平屏幕上的 `height:100% + overflow:auto`，表格 / 代码块 / 图不跨页，长代码行折行。分享页不显示该按钮。

**限制**：`allow_symlink` 默认关闭，指向根外的软链接 404；`server.hidden` 默认隐藏点开头文件与压缩包，命中文件仍可上传但不显示在树中（上传响应另列 `hiddenNames`）；HTML 预览运行在无 `allow-same-origin` 的沙箱 iframe；`/api/ai/chat` 与 `/api/media` 跳过响应压缩（保证 SSE 与 Range 语义）。

## 5. 文件管理

**场景**：上传资料、整理目录、重命名/移动/删除；AI「把回复保存为文件」也走上传接口。

| 操作 | 入口 | API | 参数 |
|---|---|---|---|
| 上传 | 侧栏 Upload / 文件选择器 | `POST /api/upload`（multipart） | `path`=目标目录（默认 `/`）、`files`=多文件 |
| 新建目录 | 右键 → New folder | `POST /api/mkdir` | `{path}`=完整目标路径（单层） |
| 重命名 | 右键 → Rename | `POST /api/rename` | `{path, newName}`（同目录） |
| 移动 | 右键 Move → 目标目录 Move here | `POST /api/move` | `{path, destDir}`（保持原名） |
| 删除 | 右键 → Delete | `DELETE /api/file?path=...` | 目录递归删除，不可恢复 |

上传响应 `{uploaded:[{name,size}], skipped:[{name,reason}], hiddenNames:[...]}`；**同名跳过不覆盖**（`already exists`），非法名与写失败也进 `skipped`。

**限制**：单请求 512 MB / 100 文件；目标须是用户根内已存在的目录；禁止删除用户根；移动带环检测；对软链接条目只操作链接本身；所有写操作记录审计日志。删除会同步清理对应 RAG 索引（详见 [`05-operations.md`](05-operations.md#52-删除文件时会清理哪些-rag-数据)）。

**过程数据与索引分级**：平台自己产生的过程数据统一落在用户根下 `/workbench/{jobs,pipelines,sessions,skills}`，编排运行明细外置在 `/runs/_pipeline/<runId>/`（`steps.json` 等）。这些目录**不隐藏**（文件树里可见、可自行清理），但不进语义索引：RAG（写入钩子 + 全量重建）与 `query_activity(files)` 都跳过载荷子树，**只保留 `memory.md`** 作为「这次运行留下了什么」的入口；不引入 `indexable:false` 之类的开关。需要被 `search_files` 检索的成品请显式落 `.md`（如 `/notes/<场景>/<date>/xxx.md`），写完触发 `reindex_files`、用 `reindex_status` 观察进度。系统元数据（`.agent/` 会话镜像与记忆）仍按「点开头即隐藏」处理。

**过程数据保留**：`/workbench/pipelines/<runId>` 与 `/runs/_pipeline/<runId>` 按数量 + 时间双阈值清理——每个用户每个根保留最近 `server.process_data.keep_runs` 次（默认 50），超过 `server.process_data.max_age_days`（默认 30 天）的一律删除；启动清一次，之后每天 04:40 再清。只动这两类「跑一次产生一个」的目录，`/workbench/{jobs,sessions,skills}` 这类任务级状态不按运行次数裁；符号链接目录不跟随。

## 6. 分享

**场景**：把文件或整个目录以临时链接发给他人（对方无需账号），可加密码、访问次数与生效/过期时间。

**创建**：文件 tab 点 Share（或目录右键 Share）→ 填表单 → 创建后自动复制「链接 + 密码 + 备注」→ `/shares` 查看、复制、撤销。

| 参数 | 说明 |
|---|---|
| `resourcePath` | 用户根内路径，服务端强制 `/` 开头并拒绝 `..` |
| `resourceType` | 表单值 `file`/`dir`；**服务端按实际 `os.Stat` 覆盖** |
| `maxAccessCount` | `0` = 无限；**按「一次访问」计**——同一访客的重复请求（首屏之后的内容加载、目录下钻、刷新）不再累加，见下方「访问次数口径」 |
| `password` | 留空 = 无密码；服务端存 bcrypt 哈希，明文只缓存在创建者浏览器便于复制 |
| `remark` | 备注，随链接文本一起复制 |
| `effectiveAt` / `expiresAt` | RFC3339，留空 = 不限 |

**访问**：`/s/{token}`（移动端自动 `/m/s/{token}`）→ 前端切到分享模式 → 需要密码时弹窗重试（最多 5 次）→ 文件/目录共用 `GET|POST /api/share/{token}`（带密码用 POST）。

**限制**：密码错误 5 次/5 分钟（`42901`）；超限/过期/未生效分别 `41002`/`41001`/`40306`；分享模式隐藏上传、右键菜单、AI 面板、Share/AI 摘要；移动端只提供访问，不提供创建与管理。

**访问次数口径**：计数单位是「一次访问」，不是「一次请求」。前端打开分享时会在 `sessionStorage` 生成一个 visit id 并随请求头 `X-Share-Visit` 带上，后端用 `token + visit id` 在 12 小时内去重：同一 visit 只有首个成功请求会让 `access_count + 1`，后续请求（文件内容、目录下钻、刷新）只校验上限、不再累加。没有该请求头的老客户端按客户端 IP 兜底去重。密码校验发生在计数之前，输错密码不会消耗次数；被上限拒绝的新访问不会留下去重标记。因此 `maxAccessCount = 1` 表示「允许一个人打开一次」，而不是「只允许一个 HTTP 请求」。

## 7. Todo 任务

**场景**：日常任务管理（四象限、看板拖拽、日历与甘特）、按日期与精确时刻提醒、任务↔文件双向关联、多设备同步。

### 7.1 任务字段

| 字段 | 取值 / 说明 |
|---|---|
| `id` | UUID，客户端生成 |
| `title` / `content` | 正文为 Markdown；列表响应不含 `content`，仅当正文 > 24 rune 时给截断的 `contentPreview`（24 字 + `…`）；短正文不下发预览，全文经 `GET /api/tasks/{id}` 拉取 |
| `status` | `todo` / `progress` / `done`（待办/进行中/已完成）；进度 100 与 `done` 联动 |
| `priority` | `high` / `medium` / `low`，默认 `medium` |
| `scheduled` / `due` | `YYYY-MM-DD` |
| `scheduledTime` / `dueTime` | `HH:mm`；`00:00` 归一为空（避免凌晨提醒风暴）。**两个时刻都为空即「全天」任务**：日历进全天区，不参与精确时刻提醒，只有截止日 09:00 起的日期级提醒；编辑弹窗的「全天」开关就是清空这两个字段 |
| `progress` / `assignee` / `postponedCount` / `autoPostponed` / `sortOrder` | 进度、负责人、延期次数等 |
| `files` | 关联的用户根内路径，上限 20 条 |
| `tags` | 标签数组；弹窗单标签输入带历史候选，侧栏可按标签隐藏/显示任务 |
| `reminders` | 多重提醒：相对基准时刻提前的分钟数数组（`0` = 准时），见 §7.2「提醒」 |
| `repeatRule` | 重复规则 `{freq: daily\|weekdays\|weekly\|monthly\|yearly, interval, byDay: [{weekday:1-7, ordinal:1\|-1}], until, count, leadDays}`；`byDay` 用于「每月第 N 个星期 X」（如非农第一个周五），`until` 即结束日期、`count` 为总次数（含首条），`leadDays` 为提前天数（0 = 准时，锚点 = 提醒日 + 提前量；多档提前时存最小天档，其余档换算成 `reminders`，如「提前 7/3/1 天」= `leadDays:1` + `reminders:[0,2880,8640]`） |
| `parentTaskId` | 自动生成实例指向的系列首条任务 id（空 = 一次性任务 / 系列首条）；只读，由服务端维护 |

### 7.2 流程与接口

| 动作 | API | 输入 | 输出 |
|---|---|---|---|
| 拉列表（摘要） | `GET /api/tasks` | — | `{orgs.{orgId}.{userId}: {revision, tasks}}`（仅本人任务；`tasks` 无 `content` 全文、无旧版 `text`/`done`；外层无 `version`/`lastUpdated`） |
| 拉详情 | `GET /api/tasks/{id}` | — | `{task（含 content 全文）, revision}` |
| 轻量版本 | `GET /api/tasks/revision` | — | `{revision}`，30s 轮询对账 |
| 增 / 改 / 删 | `POST` / `PATCH` / `DELETE /api/tasks/{id}` | `{task, baseRevision}`（DELETE 走 query） | 新 `{revision}`；落后返回 `40901` + 服务端副本 |
| 跳过本次（重复任务） | `POST /api/tasks/{id}/skip?baseRevision=` | `baseRevision` | `{revision, nextTaskId}`（`nextTaskId` 为空 = 规则已结束）；生成下一条实例后删除当前实例 |
| 成员日程 | `GET /api/tasks/user/{id}` | — | 同组织 active 成员任务（只读） |
| 文件反查 / 未完成任务 | `GET /api/tasks/by-file?path=`、`GET /api/tasks/open` | — | 关联任务 / `status != done` |

**多设备同步**：所有写携带 `baseRevision`；每 30 秒及页面回前台比对 `/api/tasks/revision`，不一致自动重拉（弹窗打开/冲突待裁决/离线/查看他人时跳过）。冲突时差异字段与服务端一致则静默采用服务端，否则弹**单任务字段级对比卡**逐项选「我的/服务器」；新增/删除冲突直接重拉。编辑弹窗先拉详情成功才打开，避免列表瘦身后保存清空正文。支持 JSON 导入导出、`Ctrl/Cmd+S`、`/todo?task=<id>` 定位。

**重复任务**：完成（`status=done`）或点编辑弹窗的「跳过本次」后，服务端按下一条日期生成新的独立任务（`parentTaskId` 指向系列首条），并继承标题/正文/计划与截止时刻/提醒/标签/关联文件；日历仍按规则展开未来实例（↻）做预览，同系列同日期以已生成的真实实例为准。`until` / `count` 到点即停；`byDay` 指定「每月第 N 个星期 X」时，当前日期相对该日的提前/延后量会保留（非农提前一周 = 第一个周五 - 7 天，实例按 11-27 → 12-25 → 01-29 推进）。编辑弹窗的重复区按腾讯会议式组织：**重复**（不重复 / 自定义）→ **频率**（每 N 日/周/月/年/工作日）→ **发生于**（周：周一…周日单选；月：日期网格或「第 N 个 + 周X」）→ **结束于**（永不 / 某天 / 次数）。选定重复后不再展示「全天 / 计划开始 / 截止」，只保留**提醒时间**（默认 09:00，截止固定为 +1 小时）与**提前量**（准时 / 提前 5 / 15 / 30 分钟 / 提前 1 / 3 / 7 天，**可多选**，不提供自由输入）：天档里最小的那个决定日期差（提醒日 = 锚点 − 最小天档，锚点 = 提醒日 + 最小天档），全部档位换算成相对提醒日的分钟偏移写进 `reminders`；改提前量时锚点不动。提前量压过周期间隔时行内警告并阻断保存。首个实例在保存时按规则从今天起取第一个匹配日期（今天匹配但时刻已过则顺延一个周期），「发生于」点选按今天（编辑时取不早于现有锚点）重算，不会落到过去。短月超出的日期灰显不可选；后端仍以实例的 `scheduled` 星期/日作为锚点。

**提醒**：`schedule.enabled=true` 时两条通道分工明确，且**每个任务只由一个来源负责**：

- **没配提醒（默认）**：精确时刻扫描（每分钟）对 `scheduledTime` 发「计划开始」、对 `dueTime` 发「即将截止」；日期级扫描（默认每 5 分钟）只兜底「只有日期没有时刻」的任务，**09:00 之后**才发「今天到期」，逾期后每天 09:00 催一次「已逾期 N 天」，**最多 7 天**。
- **配了提醒（`reminders`）**：弹窗里的 chip（准时 / 提前 15 分钟 / 1 小时 / 1 天）完全接管该任务，系统默认的开始/截止/到期/逾期提醒一律不发。基准时刻 = `scheduled + scheduledTime`，没有计划日期用 `due + dueTime`，有日期无时刻按当天 09:00；offset 相对基准往前推。
- **去重**：任何提醒按「任务 + 命中分钟」只发一封（`task.due` 按「任务 + 日期」），同一分钟多条原因不会重复发信。收件人为任务归属用户的通知邮箱。
- **AI 建议**：提醒邮件在任务正文之后附一段「AI 建议 · 仅供参考」（2–4 条，行动建议为主、风险提示其次），由建议 Agent 依据邮件内容生成，可联网检索（MCP 检索工具）与多轮思考；失败或超时只丢建议，邮件照发。开关与轮次见 `05` 的 `notify.email.ai_advice`。

**限制**：`PATCH` 请求体中未出现的字段保留服务端现值（快捷勾选/拖拽不清空正文），显式空串才是主动清空；旧版 `PUT /api/tasks` 全量同步已废弃；移动端只有列表（完成度环 + 状态分段筛选 + 详情抽屉）与状态轻编辑，无三视图/冲突卡/轮询/导入导出。

### 7.3 视图与交互

三个主视图走 tab 切换：四象限、看板、日历；日历再分日 / 周 / 月 / 列表四个子视图（默认周）。

| 视图 | 规则 |
|---|---|
| 四象限 | 重要 = `priority=high`；紧急 = `due` 距今 ≤ 3 天（含已逾期）；已完成不进象限，按「重要/紧急」落到四个格子 |
| 看板 | 列内按 `createdAt` 倒序（本地新任务缺该字段时按 `sortOrder` 倒序）；卡片底栏按「逾期天数 > 附件数 > 进度」优先级只显示一项；已完成列默认只留 4 条，底部虚线卡「查看全部 N 项」展开；列尾虚线卡（新建 / 查看全部）**固定在列底**，不随卡片列表滚动；卡片只滚动不压缩 |
| 日历 · 周 | 一周七列，跨天任务按天裁剪（首 / 中 / 末日，裁剪边虚线提示延续），同一天重叠事件按泳道错开 |
| 日历 · 月 | 六周固定行高；周内跨天任务合成横向条带并按跨度降序（长任务永远在上），同周最多 3 道泳道；格内 chip 按实测高度裁剪，放不下的折叠为「+N more」，点开浮层列出当日全部任务 |
| 日历 · 日 / 列表 | 日视图是单日展开的周视图列；列表视图把今天起 7 天按日分组平铺，无任务的日子省略，已完成排在组内最后 |
| 切换 | 日 / 周 / 月支持横向拖拽切换（60px 阈值 + 圆形方向提示）与键盘 ←/→（焦点在输入框内不拦截）；日历区禁止拖动选中文字 |
| 全天 | `scheduledTime` / `dueTime` 都为空即全天：日视图落在顶部「全天」区、周/月视图进顶部全天行，不进时间轴。编辑弹窗日期行上方的「全天」开关就是清空这两个时刻（勾选后选择器降级为纯日期） |
| 任务引用 | 编辑弹窗头部有 `ID: <任务 id>` 胶囊，点开可「复制标题和链接」（`标题 <站点>/todo?task=<id>`）或「复制 ID」；链接与站内跳转同源（`/todo?task=`），贴进对话或提交信息可直接定位 |

## 8. AI 对话

**场景**：基于 OpenAI 兼容网关的流式问答；推理过程展示；引用个人文件提问；让 Agent 读写文件、管理任务与定时任务；RAG 自动检索并给出可跳转引用；**关掉面板或断网后，回答仍会在后台跑完并可恢复**。

### 8.1 启用条件

| 能力 | 开关 | 生效条件 |
|---|---|---|
| 基础对话 | `ai.chat` | `api_key` 与 `base_url` 均非空 |
| Agent 工具 | `ai.chat.tools: true` / `AI_TOOLS=true` | 上游模型支持 function calling；默认关闭（纯对话） |
| RAG 语义检索 | `ai.embedding` | `base_url` 与 `model` 非空；本地服务可留空 `api_key` |
| 相关性预判 / 摘要卡 | `judge_model` / `digest_model` | 可选，复用 embedding 网关的 `/chat/completions` |
| 外部 MCP 工具 | `ai.mcp.servers` | 仅 HTTP 型无状态服务；headers 支持 `${ENV_VAR}` |

`GET /api/ai/status` 返回 `{enabled, model, tools}`，前端据此决定是否显示入口。完整启用矩阵见 [`05-operations.md`](05-operations.md#4-功能启用矩阵)。

### 8.2 输入输出

| 项 | 说明 |
|---|---|
| 请求 | `POST /api/ai/chat`，`{messages, qaId?, sessionId?, maxTokens?, reasoningEffort?, maxRounds?, reasoning?}`；`messages` 为 OpenAI chat 格式，≤30 条，请求体 ≤512 KB；`qaId`/`sessionId` 为 ≤64 可打印标识，透传为上游 `X-QA-Id`/`X-Session-Id`；`maxRounds` 是工具轮次上限（默认 5、上限 20），`reasoning=true` 开启深度思考（无工具时生效，轮数同样取 `maxRounds`，默认 3） |
| 响应 | `text/event-stream`；默认事件为 OpenAI 兼容增量（`delta.content` / `delta.reasoning_content`），结束 `data: [DONE]` |
| 自定义事件 | `run_id`、`rag_hits`、`usage`、`trace`、`tool_call` / `tool_result`、`approval_request` / `approval_resolved`、`refine` / `refine_delta`、`error` |

**深度思考**（`reasoning=true`，仅无工具时）：后端先出初稿，再以上一稿 + 「审阅并输出完整修订稿」请求上游，共 3 轮（可调）。前几稿经 `refine_delta` 下发、前端放进过程块并按「【初稿】/【修订 1/2】」分段；只有最终稿走正文增量，因此 `run.content` 始终等于最终稿——断连后按游标恢复不会出现多稿拼接。

### 8.3 内置工具（20 个，`ai.tools=true` 时）

| 类别 | 工具 | 关键参数 | 需审批 |
|---|---|---|---|
| 文件 | `list_dir` | `path` | 否 |
| 文件 | `read_file` | `path`、`offset`（起始字节，默认 0）、`limit`（≤12 KB，默认 12 KB）；返回 `size`/`offset`/`hasMore`/`nextOffset` 分段续读 | 否 |
| 文件 | `write_file` | `path`, `content`（≤256 KB，父目录缺失时逐级自动创建） | **是** |
| 检索 | `search_files` | `query`, `topK`（1–10，默认 5） | 否 |
| 任务 | `list_tasks` | `status`（`open` 默认 / `done` / `all`）、`query`（标题包含）、`limit`（默认 50、上限 100）、`offset`；返回 `total`/`returned`/`hasMore` 供翻页。`includeDone` 保留为 `status=all` 的兼容写法 | 否 |
| 任务 | `list_contacts` | `query`（姓名/昵称/邮箱模糊过滤，省略 = 全部）；返回同组织可抄送成员的 `id`/名字/昵称/邮箱/`hasEmail`/`disabled`，给 `cc` 提供 id 来源 | 否 |
| 任务 | `create_task` | `title`（必填）、`content`、`priority`、`status`（`todo` 默认 / `progress` / `done`；`done` 同时把进度置 100，用户说「已经做完了」应一次建好，不要再补一次 `update_task`）、`scheduled`/`due`、`scheduledTime`/`dueTime`、`repeat`（`freq`/`interval`/`byDay`/`until`/`count`/`leadDays`）、`cc`（同组织 user id 数组，≤10、自动剔除本人）；`leadDays` 可给整数数组一次设多档提前提醒（最小档进 `repeatRule.leadDays`、其余档换算成 `reminders`），省略时默认 开始=当前时刻、截止=开始+1 小时 | 否 |
| 任务 | `update_task` | `taskId` + 待改字段（先读后合并）；`repeat: null` 取消重复，给了 `leadDays` 会整体覆盖提前档位；`cc` 不传保留、传 `[]` 清空 | **是** |
| 任务 | `delete_task` | `taskId` + `scope`（`one` 默认 / `after` / `series`）；与 HTTP `DELETE /api/tasks/{id}?scope=` 同一套删范围逻辑（删首条时扶正新首条）。不可恢复，仅需标记完成时用 `update_task` 改 `status=done` | **是** |
| 定时任务 | `list_jobs` | 不传只回任务摘要；`jobId` 给步骤骨架（每步 `with` 只给字节数）；`jobId` + `stepId` 给该步完整定义（含 prompt 原文） | 否 |
| 定时任务 | `create_job` / `update_job` / `delete_job` | `name`/`cronExpr` + `prompt` 或 `target`/`allowWrite`（`ai` 类型下即工具白名单）/ `jobId`；`update_job` 的 `prompt` 默认改第一个 llm 步，配 `stepId` 只改那一步 | **是** |
| 事件 | `list_events` | 无（内省事件总线 topic 与订阅者数） | 否 |
| 通知 | `notify_user` | `subject`, `body`（≤32 KB）；写站内信并发邮件到本人邮箱（未配置邮箱时只写站内信） | **是** |
| 通知 | `send_email` | `subject`、`body`（≤64 KB）必填，`to` 可选（缺省本人邮箱；他人地址须 `allowWrite` 精确列出 `email:<地址>`），`cc` 可选（地址数组或逗号分隔字符串，≤10；每个地址同样要 `email:<地址>` 预授权，任一未授权整封拒绝） | **是** |
| 索引 | `reindex_files` | 无（触发本人文件全量重建，后台异步） | **是** |
| 索引 | `reindex_status` | 无（返回进度快照副本） | 否 |
| 编排 | `run_pipeline` | `name`, `allowWrite`, `steps`（步骤含 `needs` / `when` / `retry`，见 §9）, `returnStep`（可选：回传哪一步的产出） | **是** |
| 定时任务 | `run_job` | `jobId`（立即执行一次已有任务，按任务配置投递通知；只能触发自己的任务） | **是** |

写类工具执行前，SSE 流发 `approval_request` 并暂停；用户在工具卡片点「批准 / 拒绝」，决定经 `POST /api/ai/approval {id, approved, allowSession}` 提交。**5 分钟未确认按拒绝处理**，停止生成会作废未决审批；断连后前端转轮询恢复，审批卡片随事件回放重建，仍可从任意同账号连接提交；拒绝/超时以说明性结果回传模型继续对话。外部 MCP 工具（`mcp_<server>_<tool>`）默认需审批；服务配置 `read_only: true` 或 `tools/list` 自带 `readOnlyHint=true` 时免审批。工具结果上限 16 KB（超限降级：数组字段只回前 N 条 + `total`/`returned`；单段字符串截前缀保留原字段 + `truncated`，不再返回 error 让模型重试），Agent 默认最多 5 轮工具调用（请求体 `maxRounds` 可调，上限 20），达到上限时强制用已有结果作答。

写类卡片另有「**本会话内允许**」：批准的同时把该工具记入本次对话的放行表，后续同类调用直接执行、不再弹确认（卡片标「会话内已授权」）。放行表只在内存里按「用户 + 会话」保存、12 小时无使用即失效，服务重启或新开对话即清空；`delete_job` 等需审批的写类工具都可勾选放行，免审批的只读 MCP 工具不涉及审批。

> `create_task` 是写操作但注册表未设 `NeedApproval`，与「写操作先请求确认」的系统提示表述不完全一致；其余写类工具均需审批。

`create_task` 的时间窗与前端「新建任务」一致：不传 `scheduled` 取当前时刻，不传 `due` 取「开始 + 1 小时」（跨零点时截止日顺延到次日）；只给日期不给时刻时，截止与开始同日且不设精确提醒。系统提示与工具描述都写明了这条默认值，模型不需要也不应该自行编造更远的截止日。

### 8.4 RAG 文件检索

- **索引**：上传、AI `write_file`、删除/重命名/移动自动维护索引；24 类文本扩展名、≤2 MiB；隐藏文件/隐藏目录与 `node_modules`/`__pycache__`/`vendor`/`target` 整棵跳过；整文件 SHA-256 判重，内容未变零成本跳过。
- **切块**：空行分段，800 字目标 + 100 字重叠，记录 1-based 起始行；可选文件级摘要卡（`chunk_index=-1`）。
- **检索**：向量 KNN + FTS5 trigram 关键词双路召回，RRF（`score = Σ 1/(60+rank)`）融合取 top-5；向量路受 `max_distance`（默认 0.9）过滤，关键词路不受；可选 `judge_model` 批量预判；短问题（<30 字）拼上一条 user 消息补语境。
- **展示**：命中经 `rag_hits` 推送，注入 prompt 时编号 `[1]…[n]`；回答底部「引用来源」只列正文实际引用到的编号，点击跳转文件并定位行（PC `#L12`，移动 `?line=12`）。
- **运维**：`POST /api/ai/reindex`（会按 owner 清孤儿索引，进度含 `pruned`）、`GET /api/ai/reindex/status`、`GET /api/ai/index-status`、`make ragclean`；**删除文件与全量重建对索引的处理**详见 [`05-operations.md`](05-operations.md#5-rag-索引运维)。

### 8.5 后台运行与断连恢复

一次 `/api/ai/chat` 被抽象成一个后台 run，**关闭面板、断网、刷新页面不会掐断 Agent 循环**：

| 阶段 | 行为 |
|---|---|
| 开流 | 后端创建 `ai_runs` 记录（`running`），SSE header 就绪后先推 `run_id` 事件，前端把 runId 存 `sessionStorage` |
| 后台 | 上游请求与全部工具执行绑定独立 `runCtx`（总超时 15 分钟），不再依赖 HTTP 请求 ctx；`aiRunWriter` 在首次写失败后标记断连并静默吞掉后续写入，循环照常跑完 |
| 落库 | `aiRunWriter` 每收到增量按 300ms 节流写 `ai_runs.result`（`maybeFlush`），退出时由 defer 写最终态（`done`/`failed`）；`events` 保存 `run_id`/`rag_hits`/`tool_call`/`tool_result`/`usage`/`trace`，详情接口按 `offset` 游标切出增量 `delta` |
| 审批 | 断连后写类工具无人确认，直接跳过并回传「用户已断开连接，写操作已跳过」让模型基于已有结果收尾；审批等待中断开同样作废 |
| 恢复 | 静默断流时前端保持 `streaming`，按 300ms 轮询 `GET /api/ai/runs/{id}?offset=<游标>`，用 `delta` 续着输出并推进 `offset`；工具调用、引用与 token 用量按 id 补齐，不再补「（已中断）」占位 |
| 刷新 | `maybeRestoreLastSession` 末尾触发 `resumePendingRuns()`：`sessionStorage` 中的 `PendingRun[]` 按会话归属逐个恢复（含已完成的断流遗留，30 分钟过期保护），本地丢失时用 `GET /api/ai/runs` 兜底找仍 `running` 的；浏览器刷新造成的 `ReadableStream` 中断判为可恢复，不写 `⚠` 占位；PC 与移动端共用同一逻辑 |

查询接口：`GET /api/ai/runs?limit=`（最近 20 条，不含 events）、`GET /api/ai/runs/{id}?offset=<游标>`（含事件、`delta` 与新 `offset`，按 org+user 隔离）。`stopStreaming` 会停止轮询但**服务端 run 仍会跑完**，结果仍可查。多个会话可同时生成并自由切换，恢复时按 `ChatSession` 归属分别补齐。

**限制**：运行状态不跨进程重启恢复（循环绑定当前进程）；后台总超时 15 分钟，单次上游流式 10 分钟，恢复轮询上限 15 分钟；用户主动停止与服务端业务错误（SSE `error` 事件带 `business` 标记）仍走原有收尾，不进入轮询恢复；修复前已落库的 `⚠` 占位消息不会自动纠正。

### 8.6 会话与消息操作

会话历史存 `ai_sessions`，流式期间节流保存快照（含工具调用、引用、token 用量），刷新后自动接上最近会话（同 tab 内主动「新对话」且尚未提问时除外）。列表最多 50 条、只取摘要；长会话按「轮」截断（展开后 ≤28 条），默认只渲染最近 5 条。消息支持复制、重新生成、保存为文件（`/ai/YYYY-MM-DD-主题.md`）。PC 与移动端共用 `components/ai/AiMessage.vue` 渲染单条消息（时序分段、正文 markdown、RAG 引用、token、hover 操作）；正文里的 ```mermaid 代码块在**该条消息输出结束**后由 `lib/mermaid.ts`（CDN 懒加载，与文件预览共用单例）渲染成图，流式过程中仍显示源码（半截语法必然报错），渲染容器统一用浅色底以兼容暗色主题，通过 `aiChatKey` 注入各自的 `useAIChat` 实例，避免审批/重新生成作用到错误会话；PC 面板左栏 `.ai-rail` 用 `railOpen` + `railTab` 把会话列表、索引状态、消息目录合成三个 tab（同 tab 再点或 Esc 收起，窄视口退化为覆盖式抽屉），原来的消息目录刻度条与独立索引状态抽屉已并入其中；宽度拖拽与剧场模式保留。

**窄栏排版（表格 / 代码块 / 图表）**：助手正文经 `renderMarkdown` 渲染，解析 + 消毒之后增加一步 DOM 后处理（`lib/markdownBlocks.ts`），给 `table` / `pre` 统一套一层 `.ai-md-scroll` 横向滚动容器。表格改 `width:max-content; min-width:100%`、表头与短标签列 `white-space:nowrap`、长文本列给 6em 下限后正常换行——不再用 `display:block`（那会把表头与内容拆成两张匿名表，列宽对不上）；代码块盒子画在容器上、内层 `pre` 不再自己滚（避免双层滚动条）；`overscroll-behavior-x:contain` 防滚动穿透到会话列表，Shift + 滚轮直接横向滚，真有溢出时右缘渐隐 + 「← 左右滑动 →」提示，滚到最右自动消失。流式生成时尾段按帧合并重排（rAF），`v-html` 重建前记住、重建后还原横向 `scrollLeft`——用户拖到中间看宽表不会被下一个 token 拽回 0；图片与 mermaid 图点击放大（Esc 先关放大再收面板）。窄栏仍走纵向堆叠策略，320px 浮动面板、剧场模式与移动端软键盘弹起时只换行/横向滚动，不压扁内容。

**长会话压缩**：历史装不下预算（`contextTokens × 0.75` 或 28 条）时，前端先调 `POST /api/ai/sessions/{id}/compact`，把"装不下且未被摘要覆盖"的旧轮次交给**当前所选模型**摘要，摘要与水位（最后一条被摘要的消息 clientMsgId）存入 `ai_sessions`；此后发送用「摘要 + 水位之后的原文」替代被裁掉的轮次，早期定下的约束不再静默丢失。触发条件仅限超预算，同一会话串行；后端单次最多并入 24k 字、单条约 2k 字，剩余部分下次继续，`keepRounds` 默认保留最近 4 轮（上限 10）。会话顶部「上下文摘要」可展开查看模型实际看到的内容。压缩失败不阻塞提问，退回原有的丢弃最旧轮次；重新生成（截断消息）会让摘要作废并本地同步清空。

**调用轨迹**：每条回答下方「调用轨迹 · N 轮」默认收起，展开为逐轮表格——轮次、首字延迟（开始读流 → 首个增量分片，思考增量也算）、耗时（发出请求 → 流结束，含建连与排队）、输入/输出 token、上下文（估算，悬停看构成）、本轮工具名与失败数；表下另列末轮上下文构成「系统 / 检索 / 工具 / 历史」四项。数据由 `trace` 事件一次性下发并随消息快照落库，刷新后仍在；上游未返回 usage 时 token 列显示 0。上下文四项按字符估算（ASCII 约 4 字符 / token、中日韩约 1 字符 / token），与网关返回的 `prompt_tokens` 同量级但不逐 token 相等。轨迹只记工具名，参数与结果见对应的工具卡片。

**其他限制**：`@` 引用仅文本类文件，单文件截断 20k 字；`read_file` 单次 ≤12 KB、文件本体不限（按 `offset`/`limit` 分段续读），前 512 字节含 NUL 视为二进制；检索 8 秒超时静默降级；修改 `ai.embedding.dim` 会作废全部向量，必须全量 reindex；上游不支持 `include_usage` 时不显示 token 消耗。

## 9. 声明式编排（`/jobs`）

**场景**：把多步任务串成一张流程图。Definition 是纯数据，**内联在定时任务 `jobs.target_json` 里**，由 AI 对话生成或手动编辑；不设独立模板表、模板页与版本历史。三种入口：AI 对话内由模型构造 Definition 调 `run_pipeline`；`POST /api/pipeline/run` 直接提交 Definition（供任务详情页「立即执行」使用）；定时任务按 cron 到点执行内联 Definition。`/jobs` 任务详情页用 DAG 流程图展示，并查看每次运行的逐步结果。

### 9.1 Definition 与步骤

| 项 | 说明 |
|---|---|
| Definition | `{name, allowWrite, steps}`；`allowWrite` 显式列出写类工具与非 GET 的 api 步骤 |
| 步骤 | `{id, uses, needs?, when?, if?, retry?, with?}`；`id` 为 1–64 位字母/数字/`_`/`-` 且全局唯一；`uses` ∈ `tool/<工具名>`、`api/<站内 /api/* 路径>`、`llm`、`condition/eval`、`condition/llm`、`transform/map` |
| 依赖分层 | `needs` 缺省时依赖数组中的前一步（保持顺序语义），显式 `needs: []` 表示无依赖；`Layers()` 拓扑分层、同层并行（并发上限 4），未知依赖 / 自依赖 / 环在 `Validate` 阶段拒绝 |
| 条件与重试 | `when` ∈ 空 / `on_success` / `on_failure` / `always`（默认 `on_success`）：只管状态补偿，主流程失败后跳过、补偿步骤仍可执行；`retry` ∈ 0–5，固定退避 200ms×次数 |
| 数据条件 `if` | 与 `when` 正交的**数据条件**：只接受布尔字面量（`true`/`false`/`1`/`0`）或单个 `{{ steps.<id>.<字段> }}` 引用，引用步骤必须在 `needs` 传递闭包内（禁止引用未来步骤；闭包只含祖先，条件引用不可能成环），表达式语法不合法在 `Validate` 拒绝。求值 false 时该步**保留在 DAG 里但不执行**，状态迁移为 `skipped` 并带 `skippedBy=if` + `skipReason`（形如 `{{ steps.gate.pass }} → false`）；求值失败（引用未产出 / 产出不是布尔）按步失败处理，不静默当成 false |
| 判定器 `condition/eval` | 纯内置声明式谓词，不调模型、零成本：`with.expr` 支持 `eq` / `neq` / `in` / `gte` / `lte` / `contains` / `regex` 与 `and` / `or` / `not`（优先级 `not` > `and` > `or`，可加括号），操作数取 `{{ run.* }}` / `{{ steps.<id>.<字段> }}`，`{{ params.* }}` 在任务解析期替换。`eq`/`neq`/`gte`/`lte` 两侧都是数字时按数值比、否则按字符串比（ISO 日期可直接比大小）；`in` 右侧必须是列表 `['周一','周二']`；`regex` 右侧当正则。产出固定 `{pass, reason}` 落 `steps.<id>.pass`，下游用 `{{ steps.<id>.pass }}` 取布尔，`reason` 同时进步骤日志与运行视图；引用未产出 / 裸操作数不是布尔 / 正则非法都按步失败，不静默当 false |
| 判定器 `condition/llm` | AI 布尔检验器：`with.prompt` 调**一次**模型，强制输出 `{"pass": boolean, "reason": string}`；只接受 JSON 布尔（`"pass":"true"` 这类字符串算 schema 失败），解析 / 校验失败按步失败、可由步骤 `retry` 重试，错误里带上游输出片段便于定位。适合「报告里是否出现超预期发布」这类语义判断；日期 / 数值仍用 `condition/eval`，不靠模型感知时间 |
| 结构化映射 `transform/map` | `with` 的字段求值后原样输出为参数字典（如 `{pass, cc, subject}`）：`pass` 归一成布尔（`"true"`/`"false"` → bool），`cc` 归一成地址列表（数组 / `a@x,b@x` / JSON 数组文本都收），其余字段透传。典型用法：判定步之后 `route` 产出 `cc`，`send_email` 直接 `cc: "{{ steps.route.cc }}"`；`cc` 运行时只投递 `allowWrite` 里 `email:<地址>` 的子集，超出预授权该步失败并写明地址，不静默丢弃 |
| 插值 | `with` 下任意字符串（含 `with.path`）支持 `{{ run.* }}`（运行上下文，见下表）与 `{{ steps.<id>.<字段> }}`（`output` 取整份产出，其余取产出的对象字段，如 `{{ steps.route.pass }}`；字符串直嵌、其余 JSON 序列化）；`with` 里的 `{{ params.* }}` 在任务解析期展开；未产出 / 未收录的引用原样保留 |
| 文件路径 | `tool/read_file` / `tool/write_file` / `tool/list_dir` 的 `path` 支持插值，执行前按 api 步骤同规则拒绝 `..`、`://`、空白字符，之后仍走用户根沙箱（身份绑定，不能跨用户/跨组织）。业务过程数据用 `/notes/<场景>/{{ run.date }}/` 做 per-run 命名空间，同层并发（上限 4）与重叠触发不会互相覆盖；目录**不隐藏**，成品要能被 `search_files` 命中就落 `.md` 并 `reindex_files`。`read_file` 单次 ≤12KB，长产物按 `hasMore` / `nextOffset` 分段续读 |
| 输出 | `run_pipeline` 回步骤摘要 + 指定步骤的产出（默认最后一个成功步骤，`returnStep` 取中间步骤；超预算按 rune 截断并置 `outputTruncated`）；直调返回 `runId`；完整每步输出走 `GET /api/pipeline/runs/{id}` |
| 状态查询 | `GET /api/pipeline/runs?limit=`、`GET /api/pipeline/runs/{id}`，按 org+user 隔离（运行中的详情来自内存态进度，含已产生的步骤日志）；实时进度走 SSE `GET /api/pipeline/runs/{id}/stream`（事件 `progress` 推整份快照、状态迁移即推送，`log` 推步骤日志增量并按 200ms 合批、订阅时先回放已有日志，`skip` 推被关掉的步骤（`skippedBy` / `reason`，每步一次），终态 `end` 关闭，`error` 报错） |
| 分支可视化 | 流程图把 `condition/eval`、`condition/llm` 画成菱形判定节点（同 208×76 格，左右顶点即连线锚点，节点内写 `pass → true/false`）；`if` 引用的上游若不是直接 `needs` 会补一条虚线门控边，边上标 `true` / `false`（`needs` 已直连则标在原边；运行时被 `skippedBy=if` 关掉的一侧写 `false` 并灰化虚线），`with` 里引用 `steps.<id>.pass` 的边标 `pass`；`skipped` 节点整体灰化 + 虚线边框、相连边灰化虚线；`tool/write_file` / `read_file` / `list_dir` 节点第二行直接显示路径（运行后取 `result.output.path`，未运行回退 `with.path` 模板，超长省略、悬停看全路径）；运行视图 Inspector 增「数据 if / 判定（pass + reason）/ 跳过（skippedBy + skipReason）/ 文件」四行，顶栏与总览另给「跳过 N 步」（skipped 不算完成步数），`?node=<stepId>` 深链会把选中节点滚进视口 |

**运行上下文字段（`run.*`）**：由运行开始时刻固定一组值，每个步骤在 goroutine 启动前由 `RunContext.Interpolate` 统一展开——同一次运行的各步骤取同一组值，定时任务重叠触发的两次运行互不干扰。

| 字段 | 取值 | 示例 |
|---|---|---|
| `run.date` | 运行开始日期（本地时区） | `2026-12-18` |
| `run.time` | 运行开始时刻 | `14:00` |
| `run.weekday` | 中文星期 | `周五` |
| `run.id` | 本次运行 id，与 `pipeline_runs.id`、`/runs/<id>` 同一串 | `6f1c9a2e…` |
| `run.jobId` | 所属定时任务 id；对话 / `POST /api/pipeline/run` 等非任务触发为 `0` | `15` |
| `run.triggeredAt` | 触发时刻（RFC3339，带时区） | `2026-12-18T14:00:00+08:00` |
| `run.datetime` | `run.date` + `run.time` 的兼容别名（旧任务在用，新定义优先用上面两个） | `2026-12-18 14:00` |

**可用位置**：`with` 下的任意字符串值，包括 `with.path`（如 `/notes/force-2026/{{ run.date }}/collect.md`，重叠触发不会互相覆盖）与 `with.prompt` / `with.subject` / `with.body`；`target.params` 的值里也可写，解析期只展开 `{{ params.* }}`，`run.*` 留到运行时按实际时刻展开。未收录字段（`{{ run.foo }}`）原样保留，与 `steps` 引用一致。

示例（概念：`fetch_a` / `fetch_b` 同层并行，`summary` 等两者完成）：

```json
{
  "name": "周报提炼并建任务",
  "allowWrite": ["create_task", "notify_user"],
  "steps": [
    { "id": "fetch_a", "uses": "tool/read_file", "needs": [], "with": { "path": "/notes/a.md" } },
    { "id": "fetch_b", "uses": "tool/read_file", "needs": [], "with": { "path": "/notes/b.md" } },
    { "id": "summary", "uses": "llm", "needs": ["fetch_a", "fetch_b"],
      "with": { "prompt": "提炼要点：{{ steps.fetch_a.output }} / {{ steps.fetch_b.output }}" } },
    { "id": "task", "uses": "tool/create_task", "retry": 2,
      "with": { "title": "{{ steps.summary.output }}" } },
    { "id": "notify", "uses": "tool/notify_user", "when": "on_failure", "needs": ["task"],
      "with": { "subject": "编排失败", "body": "请检查任务步骤" } }
  ]
}
```

### 9.2 编排的持久化与触发

| 能力 | 入口 / 接口 | 说明 |
|---|---|---|
| 定义存储 | `jobs.target_json` 里 `{type:"pipeline", definition}` | Definition 与任务名称 / cron / 预授权一起存在同一行，无独立模板实体；按 org+user 隔离 |
| 定时触发 | `GET|POST /api/jobs`、`PUT|DELETE /api/jobs/{id}` | 任务自带 `cronExpr` / `enabled`，后端映射为 `schedule_triggers` 中 `targetType="job"` 的规则；每分钟扫描、CAS 租约占用（同分钟不重跑、长任务跨分钟不重复），`lastRunAt` / `lastStatus` 回写 |
| 直接执行 | `POST /api/pipeline/run` | 提交 `{definition}` 后台异步执行，立即返回 `runId`；任务详情页「立即执行」用它跑当前编辑中的 Definition，不写任务执行历史。启动后前端自动建立 SSE 订阅实时刷新流程图，终态自动刷新执行记录 |
| 任务列表与侧栏 | `/jobs`（无 `id`） | 任务列表页按最新原型：AI JOBS 侧栏在 `/jobs`、`/runs` 下采用紧凑设计（沿用系统可拖拽宽度）（新建任务 / 任务·运行分段导航 / 侧栏筛选与主区搜索联动 / 紧凑任务项含状态点·公共标·频率·启停 / 底部启用进度条；保留系统折叠把手与移动端抽屉；点侧栏任务在列表页为预览选中，在详情/运行页跳详情）；主区 = crumb + hero（调度器正常 / 任务·启用统计 / 搜索 / 运行记录 / 新建任务）+ 两栏 = 列表卡（筛选 全部·已启用·已停用 / 6 列紧凑行 / 行内启用开关调 PUT 并刷新侧栏进度 / 空态）+ 338px 右栏（任务头 + 分组 Tab「最近运行 / 概览」+ 底部 编排工作台·立即执行·↗；最近运行含耗时·步骤·结果统计、步骤时间线、提示条、历史运行点一条跳 `/runs?run=`；概览含 Prompt、调度、投递与预授权、说明）；`>1180px` 页面不滚、列表/右栏内部滚动，`≤1180px` 保留侧栏、右栏下移；搜索词与预览选中由 `useAiJobsUi` 在侧栏/主区/右栏间共享 |
| 编辑与可视化 | `/jobs` | 任务详情按最新原型改为全屏工作台：顶部 hero = 标题 + 编排流程/启用/草稿徽标 + cron/下一步/静态预授权摘要 + 撤销 / 模拟运行 / 立即执行 / 停用 / 保存；主区两栏 = 画布（`PipelineBoard` 纯画布卡片：悬浮组件库点击或拖拽添加、节点/依赖边选中、拖端口/点端口连线加依赖、缩放/适应、底栏实时结构校验与问题跳转、JSON 对话框）+ 338px 右栏分组 Tab（检查器 / 任务设置 / 运行，右栏内部滚动）；任务设置 Tab 承载原全部表单项（名称、cron+预设、模板、allowWrite、失败重试、每天上限、事件订阅、抄送、静默时段、启用任务、立即执行/删除）；运行 Tab 承载 Next run、执行记录（点一条跳 `/runs?run=<pipelineRunId>` 回放）与结果投递；JSON 对话框只在解析与结构校验都通过且点「应用到草稿」时替换；模拟运行先列示例日期与副作用/预授权/将失败步骤，再本地确定性逐层跑出结果（不调用模型/API/文件/邮件），结果可转只读回放（本地模拟运行，带「模拟」标记）；保存前拦截结构错误；改 Definition 支持 800ms 合并撤销；保存/草稿状态由 hero 徽标即时反映；`≤980px` 回退整页滚动 |
| 运行记录与回放 | `/runs` | 按最新原型：顶部 crumb + hero（日期星期 运行回放 + 模拟/状态 pill + 开始/步数/耗时摘要 + 刷新/返回任务详情）；两栏 = 只读回放画布（`PipelineBoard readonly`：成功/跳过/失败/if 门控边/只读图例，头部日期/状态/成功跳过失败统计）+ 338px 右栏分组 Tab「运行记录 / 回放详情」；运行记录 Tab 列出后端运行与本地模拟运行（点一条自动切回放详情并定位失败 → 跳过 → 首步）；回放详情为上下文行（返回概览 / 切换运行）+ `PipelineReplayInspector`（状态 / 原因 / 输入参数 with / 输出 / 日志；未选中显示运行概览统计与步骤清单）；`?run=<id>&node=<stepId>` 可深链；运行中每 1.8s 轮询到终态；全屏高度右栏内部滚动，窄屏整页滚动；`/runs/:id` 完整运行页仍保留实时 SSE 日志控制台与原检查器 |
| 运行视图（证据页） | `/runs/:id` | 一次运行的独立只读页面：DAG 叠加状态 + 节点 Inspector + 运行控制台，数据全部来自 `GET /api/pipeline/runs/{id}`（Definition 快照随运行行下发），不依赖任务表单，所以收件箱、审计、邮件都能指向同一份证据。`?node=<步骤 id>` 定位节点（点节点回写 URL，刷新/分享都还原到同一步），失败运行进入时默认选中第一个失败步骤；`?from=msg&m=<消息 id>` 表示从站内信跳来，顶部给「← 返回站内信」。运行中自动建立 SSE 订阅跟随，断流自动降级为拉取最终结果；离开页面（KeepAlive 缓存）断开订阅，回来若仍在跑则重新跟上。控制台把全部步骤日志按到达顺序分块合并，可按步骤过滤、复制、折叠，运行中自动跟底（上翻暂停）；运行态区分四种视觉：运行中节点呼吸环 + 左侧色条脉冲 + 徽标旋转、未执行节点虚线弱化、已跳过整体淡出、失败节点红框，指向运行中节点的连线做流动高亮；运行中节点的 chip 显示已用时长（本地每秒走秒），配了 `retry` 的再显示「第 N/M 次」；节点 Inspector 的「输出 / 日志」两个页签，日志按 CI 风格逐行给出轮次、首字、耗时、工具调用与返回大小，可一键复制；流程图按可用空间等比放大（0.05 步进、上限 1.5×，放不下仍滚动不缩小），小流程不会只占画布中间一小块；系统开启「减少动态效果」时去掉动画、只保留颜色。节点详情右栏默认与流程图按 6:4 分配（左边缘可拖，拖过后按像素记忆在 `wb-run-insp-w2`，下限 320px）：「参数 with」折叠成一行摘要、点开才展开，字段压成两列网格；「输出」对字符串结果按 markdown 渲染（标题/列表/代码块/链接），错误、运行进度与非字符串输出仍是等宽 pre；输出与日志占满剩余高度各自滚动。原型见 `frontend/prototype/run-view.html` |

**编排定义与调度规则属于同一条任务**：cron / 启停 / 最近执行状态都在任务与 `schedule_triggers` 上，运行明细在 `pipeline_runs`。任务删除时 `DeleteCronTriggersForTarget` 级联清理指向它的规则，避免调度器每分钟报「目标不存在」。`supportedTriggerTargets` 白名单只登记 `job`，`validateTriggerTarget` 校验目标归属，创建后绑定不可变。

**运行明细落盘**：每次运行结束（`done` / `failed`）除写 `pipeline_runs` 终态外，还在用户根下落一份可读副本 `/runs/_pipeline/<runId>/steps.json`（`{runId,status,error,finishedAt,steps}`，缩进 JSON）。目录不隐藏，可直接浏览、grep 或自行删除；它属于过程数据载荷子树，RAG 与 `query_activity(files)` 都跳过，保留策略按「最近 `server.process_data.keep_runs` 次 + `max_age_days` 到期」清理（见 §5「过程数据保留」）。写失败只记 warn，不影响运行结果——`pipeline_runs` 仍是权威副本。

### 9.3 操作流程

1. 模型在对话中给出 Definition → 触发一次**整条流程的界面确认**（`run_pipeline` 是写类工具）；或在 `/jobs` 新建任务、选「编排流程」并保存内联 Definition。
2. Runner 用 `Layers()` 分层执行：缺省 `needs` 保持顺序，显式依赖形成 DAG，同层并发上限 4；每步独立 5 分钟超时、可 `retry`；主流程失败即停，补偿步骤（`on_failure` / `always`）仍可执行。层内先判 `when`（状态补偿），再对每步求值 `if`（数据条件）：`if` 为 false 的步骤落 `skipped`（`skippedBy=if` + `skipReason`）且不进入 running，其它未执行步骤落 `skipped`（`skippedBy=when` / `upstream`）。每次步骤状态迁移（进入 running / 重试 / 跳过 / 结束）只更新进程内进度并即时推给 SSE——`progress` 推整份快照，被关掉的步骤另发一次 `skip` 事件；运行结束才把终态归档一次到 `pipeline_runs`。运行中的进度用 `pending`（未执行）与 `running`（执行中，带 `attempt` / `attempts` / `startedAt`）区分，最终结果里未执行的步骤回落为 `skipped`。运行视图按这套状态渲染：判定节点是菱形并显示 `pass → true/false`，被 `if` 关掉的支路连线标 `false` 并灰化虚线，文件节点第二行显示落盘/读取路径；点节点或 `?node=<stepId>` 定位后，Inspector 展示「数据 if / 判定 pass + reason / 跳过（skippedBy + skipReason）/ 文件路径」。
3. 三类外部能力由服务端注入：`tool/<name>` 复用现有 AI 工具；`api/<path>` 仅限站内 `/api/*`（自签短期 token + `X-Org-Id`，经内部 `ServeHTTP` 调用）；`llm` 默认单轮生成（`aiChatOnce`：上游按流读取、后台汇总），步骤 `with.tools` 写了工具名白名单时改走 Agent 循环（模型最多 `with.maxRounds` 轮自主调工具，默认 5、上限 20，结果回灌后再生成文本）；不带工具时 `with.reasoning: true` 走自省模式（初稿 + 修订，默认 3 轮）。`condition/eval` 是第四类但不走注入：Runner 在步骤 goroutine 里直接内置求值（不占外部超时/重试，日志记一行「条件求值：… → true/false」），因此判定结果确定、可复现，与模型无关。两条路径都按 CI 风格写步骤日志：轮次、首字延迟、每轮耗时、`finish_reason`、正文字数、工具名与参数、工具返回大小、累计 tokens；运行中经 SSE `log` 事件推给前端，终态随结果归档。前端在节点 Inspector 的「日志」页签查看（等宽、自动跟底、可复制）。
4. 定时规则由 `cron_triggers_runner` 每分钟扫描，命中后由 `triggerJob` 读任务的 `target_json` Definition 执行；执行与请求连接解耦，断连后仍会落库。

### 9.4 限制条件

- **写操作必须预授权**：写类工具与非 GET 的 `api` 步骤必须在 `allowWrite` 显式列出，否则该步失败；这是「一次确认覆盖整条流程」的安全前提。
- 最多 50 步、每步 5 分钟、`retry` ≤5；后台直调 / 定时触发各有 15 分钟总超时。
- `api/<path>` 只能调站内 `/api/*`，不能访问外部地址；工具执行仍走各自沙箱与结果限长。
- `if` 只支持布尔字面量与单个 `{{ steps.<id>.<字段> }}` 引用（比较 / 谓词表达式留给 `condition/eval`），且只能读 `needs` 传递闭包里的步骤——同层兄弟的产出不可用；`if` 求值失败会让该步失败，不会静默跳过。
- **结果长度**：单个工具结果上限 16 KB，超限降级（`map` 里的数组字段只回前 N 条 + `total`/`returned`/`bytes`，其它形状回错误 + 前 16 KB 原文 + `remain`）；`run_pipeline` 回传的步骤产出按 `16 KB - 1 KB` 预算截断，保证整条结果不被降级替换。
- 定时任务、触发规则与运行记录均按 org+user 隔离；跨身份访问返回 `40401`（而非 403）。
- 定时触发依赖 `schedule.enabled`，为进程内每分钟扫描，无持久化队列；任务增删改下一分钟生效。
- 每步输出在运行结束时写入 `pipeline_runs.steps`，大结果会增大数据库；运行中的进度只在进程内存里，服务重启后该次运行的 `running` 记录会被标成 `failed`（`service restarted`）。
- 单步日志上限 64 KB，超出后截断并留一行「日志已达 64KB 上限」提示；日志同样只存在内存里，终态写入 `pipeline_runs.steps[].log`。SSE 的 `log` 事件按 200 ms 合批下发，中间接入或刷新页面会先收到一次 `reset` 回放补齐已有日志。

## 10. AI 定时任务与通知

**场景**：每天 18:00 让 AI 汇总当天任务并发日报邮件；每周一 09:00 生成周报；到点执行单个工具、站内接口或编排流程；任务到期/计划开始时刻收到提醒。

| 参数 | 说明 |
|---|---|
| `name` | 任务名（邮件主题前缀） |
| `cronExpr` | 标准 5 段 cron，支持 `*`、`*/n`、`a-b`、逗号列表、英文别名（`wed`/`nov`）；创建时校验，非法即失败 |
| `enabled` | 增删改下一分钟生效，无需重启 |
| `target` | 执行对象：`{type:"ai", prompt}` / `{type:"tool", tool, params?}` / `{type:"interface", method, path, query?, body?}` / `{type:"pipeline", definition}`（Definition 内联，无模板引用） |
| `prompt` | 老字段兼容：只传 `prompt` 等价于 `target={type:"ai", prompt}`；`ai` 类型必填 |
| `allowWrite` | 静态预授权清单：写类工具名（如 `notify_user`）或非 GET 的 `api/<path>`（如 `api/tasks`）。**`ai` 类型下含义不同**：这里是模型唯一可用的工具白名单，填写即视为提前审批通过，只读工具也可填（如 `list_tasks`）；留空则不调用任何工具 |
| `retry` | 失败重试次数 0-3；仅对无写操作的执行生效（按 `allowWrite` / llm 白名单里是否真含写类工具或非 GET 接口判定），避免重跑写操作 |

**四种执行对象**：`ai`（单 `llm` 步，自动附带本人任务数据与 RAG；填了 `allowWrite` 则按白名单走 Agent 工具循环）、`tool`（单 `tool/<name>` 步）、`interface`（站内 `api/<path>` 单步）、`pipeline`（内联 Definition，支持 DAG / `when` / `retry`）。执行时统一归一化为编排 Definition，由同一个 `runPipeline` 核心运行；步骤结果写入 `pipeline_runs`，任务级结果写入 `job_runs`（含 `targetType`、`pipelineRunId`、`stepsSummary`、`durationMs`）。

**AI 提示词任务的工具循环**：表单「静态预授权」框在 AI 提示词类型下就是工具白名单，模型只能看到清单里的工具，轮数由该步 `maxRounds` 控制（默认 5、上限 20）（非流式 `tool_calls` → 工具执行 → 结果回灌 → 再生成），上限轮强制输出文本；清单里的写类工具无需再单独授权，工具执行仍走各自的路径沙箱与结果限长，每次调用写审计日志。留空则保持原行为：一次 `aiChatOnce` 生成，prelude 只注入任务数据与 RAG 片段（属于上下文注入，不是工具调用）。上游需支持非流式 function calling；不依赖 `ai.chat.tools` 全局开关。

**安全**：定时执行没有界面审批，写操作必须在创建/更新时列入 `allowWrite`（`ai` 类型下即工具白名单）；未知工具名、`api/<path>` 条目与 `tool/run_pipeline`、任务自修改工具、`api/ai/chat`、非 GET `api/jobs`、`api/pipeline/*` 一律拒绝；外部 MCP 工具同样按 `allowWrite` 白名单执行。

前端预设 `0 18 * * *`、`0 9 * * *`、`0 9 * * 1`、`0 18 * * 5`、`0 * * * *`。接口：`GET|POST /api/jobs`、`GET /api/jobs/{id}`（单条详情含完整 Definition）、`PUT|DELETE /api/jobs/{id}`、`POST /api/jobs/{id}/run`（列表/详情「立即执行」）、`GET /api/jobs/{id}/runs?limit=`。

**全局公共任务**：`jobs.user_id IS NULL`（预置「每日工作总结」`0 18 * * *`）所有用户可见但只读，执行时对所有**已配置邮箱且关系 active** 的用户逐个以本人身份展开（各自任务数据、各自投递）；触发规则用 `org_id=0 / user_id=0` 标记；执行历史对全局任务所有用户可查，私有任务仅归属人可查；`job_runs.output` 只留输出前 4 KB。

**触发方式**：cron 到点、手动「立即执行」、**事件**（`context_json.subscribe` 订阅 `job.failed` 任务失败 / `task.overdue` 任务逾期，由每分钟的 `job_events` 派发，与 cron 走同一条执行路径）。

**打扰预算**：任务表单的「静默时段」「每天最多执行次数」写入 `context_json.policy`；命中时 cron 与事件触发整轮跳过（不写执行记录、不发信、不烧 token），手动执行不受限。

**空跑不投递**：模型输出首行为 `SKIP`（或 `NOOP` / `无需打扰`）时，本轮不发站内信、不发邮件，但 `job_runs` 与审计照记。

**引导**：`/jobs` 列表在「一个观察任务都没有」时会出现一条引导卡（可「暂时不用」永久忽略），点「创建观察任务」直接进入新建表单并套好观察型模板——不预置任务、不开新页面。

**任务记忆**：`/jobs` 新建表单的「模板」可选「观察型」，预填只读 Definition（仅 `query_activity`）、预算 3 次/天、静默 23:00–08:00；这类任务每轮会读长期记忆（`recall`）并把相关条目注入 prompt，值得长期保留的结论用 `remember` 写入；`update_state` 只用于改调度状态（`done/paused` 后不再推进）。

**通知链路**：`schedule.enabled` 开启后 `cron_triggers_runner` 每分钟扫描 `schedule_triggers`；命中任务执行结束后写 `job_runs` + 站内信 + 审计（见 §10.1–10.2，设计见 `docs/08`），**默认不发邮件**。仅当任务 `notify.email=true`（任务详情「开启邮件投递」）或流程里含 `tool/send_email` 步骤时才发布 `user.notify` 事件，由邮件订阅者用 SMTP 587 STARTTLS 投递；`task.due` / `task.reminder` 提醒链路不变。收件邮箱在 `/admin` 填写，或移动端「我的」页自助修改（空串 = 不再接收）；`EMAIL_PASS` 提供授权码。

**结果邮件排版**（仅走显式邮件路径时）：定时任务结果（`user.notify` 且带 `JobName`）的正文可能是 HTML 片段、工具输出、JSON 或纯文本，投递前由 `aiChatCompletion` 按排版提示词整理成语义化 HTML 片段，经 `sanitizeAIHTML` 白名单消毒后嵌入正文区。**所有 `user.notify` 邮件共用同一套信件式模板**（品牌标识 / `{{.UserName}}` 问候 / 正文 / 落款 / 页脚），邮件外观不因调用工具而不同；信件外框与样式由代码固定，模型只负责正文版式；纯文本部分由 `htmlToPlainText` 从同一份 HTML 提取。`notify_user` / `send_email` 与排版失败、未配置 AI 时的降级邮件，正文用 `mdToHTML` 渲染进同一模板（不产生额外 LLM 调用）；`task.due` / `task.reminder` 提醒邮件仍用卡片式模板。原型稿见 `frontend/prototype/notify-email.html`。

**AI 建议**：三类邮件（任务到期、时刻提醒、`user.notify`）正文后各附一个「AI 建议 · 仅供参考」区块（卡片式与信件式模板同款：灰底 + 蓝色左边框），纯文本部分同步追加，`mail_logs` 的 Body 与投递内容一致。建议由独立 Agent 生成：system 提示词要求 2–4 条、先行动建议后风险提示、只写有依据的话、不输出 URL。**信息边界是硬约束**：只依据这封邮件本身（主题/正文/结构化信息），必要时检索公开信息；不提供任何站内工具（任务/记忆/文件），生成侧也不带用户身份——邮件会抄送给他人，把用户的其他 Todo、定时任务、记忆写进建议即属泄漏。工具白名单只有 `web_search`（MCP 检索，未配置则自动缺席，且兜底只放行 `mcp_*`），轮次预算 3 轮、允许思考，硬超时 90 秒。生成失败、超时或返回空白一律静默降级（只记 `slog.Warn`），邮件照发。

**限制**：`notify.email.enabled` 必须配合 `schedule.enabled`，且 `host`/`user` 必填（缺失启动即失败）；未配置 `site_url` 时邮件不含跳转链接，AI 也不会生成站内链接；去重发生在发布事件之前，`task.due`/`task.reminder` 同一任务同一分钟/同一天只投一次且 **SMTP 失败不重投**；配了 `reminders` 的任务不再收系统默认提醒（含逾期催办）；`user.notify` 不去重；定时任务总超时 15 分钟（单步 5 分钟），prompt 最多附带 50 条任务；`target.params` / `query` / `body` 支持 `{{ params.* }}` 与 `{{ run.* }}` 展开（字段与取值见 §9.1），与 pipeline 步骤共用同一个运行期插值器。AI 排版单次超时 60 秒，失败降级为 `mdToHTML` 正文（同一信件式模板，邮件照发）；消毒层只放行语义标签、丢弃 `style`/`class`/脚本/图片/表单，链接仅允许 `site_url` 同域（外链降级为纯文字）；仅定时任务结果邮件额外消耗 1 次 LLM 调用（排版），`notify_user` / `send_email` 与默认站内信不排版。AI 建议默认开，每封邮件再多 1 + N 次调用（N ≤ `max_rounds`，含检索轮次），与排版串行：定时任务结果邮件最长「排版 60s + 建议 90s」后才投递；关掉 `notify.email.ai_advice.enabled` 即回到"每封一次排版调用"的旧行为。

**定义保存期提示**（`definitionWarnings`，只提示不阻断）：结构合法、运行也返回 ok，但形态可疑的定义会在保存时返回 `warnings` 数组——① 多个 `tool/send_email` 步骤 `subject`/`body` 相同、只有 `to` 不同（应合并为一步用 `cc`，否则是 N 封独立邮件、N 条 `mail_logs`，收件人互相看不到抄送名单）；② llm 步 `prompt` 含执行期不会展开的占位符（`{{日期}}` 这类，只有 `{{ params.* }}` / `{{ run.* }}` / `{{ steps.*.output }}` 会被替换），这些 `{{...}}` 会原样交给模型；③ 步骤 `if` 引用了未来 / 不存在 / 自身的步骤（`Validate` 会拒绝，但 AI 工具保存路径不跑预检，只能靠这条提示）；④ `send_email` 的 `cc` 有地址不在 `allowWrite` 的 `email:<地址>` 里，或 `cc` 用了插值（运行期只投递白名单子集，超出即该步失败）；⑤ 文件步骤的 `path` 含 `..` / `://` / 空白字符（占位符内部空格不算），执行期沙箱必拒。HTTP 保存响应带 `warnings` 字段，`/jobs` 页在表单顶部展示可关闭的建议块；`create_job` / `update_job` 工具结果也带 `warnings` + `hint`，模型可据此改完再保存一次。此外工具调用按 schema 校验参数名，未知字段直接报 `unknown argument(s) … only accepts …`，不再静默吞掉（`send_email` 的 `cc` 就是这样消失过）。

### 10.1 站内信

- **写入**：每次任务执行结束都写一条（成功/失败都写，`source=job_run`，`source_id=job_runs.id`，`link=/runs/<pipelineRunId>`，失败时带 `?node=<失败步骤>`；没有运行行的 target 退回 `/jobs?id=<任务 id>`）；失败主题加「失败 · 」前缀，正文与邮件同源；`notify_user` 工具也会写一条（`source=notify_user`）。
- **两个面**：全局浮层只是**提示条**（告诉你来了一条新的），历史、详情与处置都在 `/inbox` 收件箱。读与走分开：点提示条只进收件箱定位，不顺手标记已读；「×」才是「这条别再提示」。
- **消息内容**：投递时由后端派生 `status`（ok / failed）、`summary`（一句话结论：失败取错误、成功取「结论 / 总结 / 综上 / 建议 / 结果」段，取不到就取最后一段，≤200 字）与证据指向（`entity_type=pipeline_run` + `entity_id` + `anchor`）。提示条与列表只读 `summary`，不再截正文开头；历史消息没有 `summary` 时前端退回正文摘要。
- **列表**：与同页的「审计日志 / 邮件记录」同一套骨架——工具条（筛选 + 计数）+ 表格（状态 / 标题 / 摘要 / 来源 / 时间）+ 右侧抽屉。未读只在标题前加一个圆点并加粗，不额外占一列；摘要超长单行省略。原型见 `frontend/prototype/inbox.html`。
- **收件箱**（`/inbox`，桌面左栏「收件箱」入口，带未读角标）：工具条四档筛选——全部 / 未读 / 失败 / 已归档（失败按 `status` 而非标题前缀），侧栏只显示计数与说明。点行即已读并滑出右侧抽屉；「归档」表示处理完毕、从默认列表收起，可在「已归档」里回看并「放回收件箱」。
- **正文渲染**：详情里的正文按 markdown 渲染（与 AI 对话、移动端任务详情共用同一套 `.ai-md` 排版：标题、列表、代码块高亮、表格），列表摘要仍是纯文本。
- **就地处置**：抽屉里除完整正文外，运行类消息会就地带一份**证据片段**（每一步的状态与失败原因，数据取自 `GET /api/pipeline/runs/{id}`），需要全貌再点「查看运行 ↗」（跳 `/runs/<id>` 并带 `from=msg&m=`，运行页据此显示「← 返回站内信」）。动作：回复（预填进 AI 对话）、重跑（`source_id` 反查任务后按手动执行跑一次，新结果另起一条消息）、归档 / 放回收件箱。
- **移动端**：底部导航新增「收件箱」（带未读角标）→ `/m/inbox`：分段筛选 + 列表 + 底部抽屉详情，可回复 / 重跑 / 归档；完整运行证据页仍只在桌面提供。
- **读取**：`GET /api/inbox?limit=&before=&f=` → `{messages, unread, counts}`（倒序、`before` 为上一页最后一条 id；`f` 取 `unread` / `failed` / `archived`，缺省为未归档的全部）；`POST /api/inbox/{id}/read`、`/read-all`、`/archive`、`/unarchive`、`/rerun`。
- **入口**：首页顶栏铃铛（>99 显示 99+）与活动栏「收件箱」都进 `/inbox`；活动栏入口在「定时」之后（原「审计」位置），角标显示未读数，与提示条共用同一份轮询。
- **保留**：分级裁剪——未归档只看最近 200 条，超出时写入即挤掉最旧的；**归档件不随新消息裁剪**，只有归档量超过 2000 条才裁最旧的（单用户总量上限约 2200 条，见 `10` §5.3）。

### 10.2 审计日志（`/inbox` 页签）

- **覆盖范围**：全平台写操作。`POST/PUT/PATCH/DELETE` 全部留痕（含登录/改密、用户与组织、文件上传与改名、任务增删改、分享创建与修改、定时任务、模型/密钥等管理操作）；GET 只记导出类（`/api/audit/export`），列表与预览不记；审计自身查询与站内信已读不记。
- **AI 专项**：`ai.chat` 每次对话请求一条（网关、消息条数、run id，不含对话内容）；`ai.run.finish` 记录后台 run 终态（`done`/`failed`、输出字节数、错误）；`tool.<工具名>` 每次工具调用一条（参数键、结果大小、错误）；`ai.approval` 记录审批决定（`allow` / `allow-session` / `deny`）。
- **定时任务**：`job.run.start`（每次尝试）、`job.run.finish`（最终状态、attempts、渠道）、`notify.email`、`notify.inbox`。
- **字段**：时间、分类（`auth`/`user`/`file`/`task`/`share`/`ai`/`job`/`system`）、action、target、触发方式、状态（HTTP 码 / `ok` / `error: …` / `allow|deny`）、耗时、渠道、脱敏 IP、detail JSON；**用户列显示用户名**（列表查询 `LEFT JOIN users` 带出 `user_name`，无对应用户显示 `—`）。
- **目标列**：显示目标当时的可读名 + 弱化 id，如「每周五个人周报与下周规划 `#15`」「请总结这份文档的核心内容 `#62`」；名字在写审计时快照进 `target_label`（`job`→`jobs.name`、`task`→`tasks.title`、`ai`→`ai_sessions.title`、`user`→`users.name`、`pipeline_run`→`pipeline_runs.name`），之后改名/删目标不影响历史记录；`tool #read_file` 这类目标的 id 本身就是名字，`ai_run` 只有 uuid，>14 字符的 id 掐中间显示（首 8 + `…` + 尾 4，悬停看全量）；000013 之前的老记录没有快照，退回 `类型 #id`。动作列对 `job.run.*` / `notify.*` / `tool.*` / `http.*` 做中文与「方法 + 路由模板」格式化，历史记录里重复的方法前缀在展示层去重。
- **隐私边界**：不存请求体与响应体原文，`detail` 只放路由模板、方法、状态码、耗时、JSON 顶层字段名与错误文本；IP 只保留网段（IPv4 `/24`、IPv6 `/48`）。
- **查询/导出**：`GET /api/audit?category=&target=&id=&limit=`、`GET /api/audit/export?...`（CSV、UTF-8 BOM、默认最多 5000 行）；该页签仅桌面。
- **隔离与保留**：组织管理员可查全组织，普通成员仅自己的记录；保留 **180 天**（启动清理 + 每天 04:30 清理）。
- **详情**：点行展开「结构化键值（每个 detail 字段一行）+ 原始 JSON 折叠」，长值自动换行；detail 超 4KB 时保留截断提示。

### 10.2.1 邮件记录（`/inbox` 页「邮件记录」页签）

- **详情抽屉**：点行从右侧滑出，展示状态 / 来源 / 收件人 / 抄送 chips / 入队与发送时间 / 归属用户 / 关联对象 / SMTP 错误，正文按 markdown 渲染（标题、表格、代码块）。抽屉默认占视口 30%（`widthRatio`，随窗口缩放），拖左边缘后改为固定像素并记住（`localStorage`，下限 320px），ESC / 点遮罩关闭；外壳是全局 `DrawerShell`，其它侧边详情可复用。
- **数据源**：`mail_logs`（000027），每封真实投递一行，覆盖 Todo 到期/时刻提醒（含抄送）、定时任务结果与工具发信——此前只有 `notify.email` 审计（仅 subject/to/source），Todo 提醒完全没有记录。
- **字段**：入队时间、来源（`task.due`/`task.reminder`/`job.run`/`tool.send_email`/`tool.notify_user`）、收件人、抄送（解析后的邮箱）、主题、纯文本正文、状态（`queued` 投递中 / `sent` 已发送 / `failed` 失败 + SMTP 错误）、发送成功时间、关联任务或定时任务（可跳转）、归属用户。
- **展示**：列表只给 200 字正文预览；点行打开右侧抽屉看正文全文、抄送与错误；来源/状态/关键词/日期范围可筛，支持 CSV 导出（默认最多 5000 行）。
- **隔离与保留**：同审计（管理员看全组织、成员只看自己）；与审计共用 180 天清理窗口。

### 10.3 邮件投递（显式）

- **开启方式**：任务详情「结果投递」卡点「开启邮件投递」（写 `notify_json.email=true`）；或 Definition 里加 `tool/send_email` 步骤，并把 `send_email` 列入静态预授权（否则该步失败）。
- **`send_email` 参数**：`subject` / `body` 必填，`to` 可选；缺省发本人邮箱，其他地址须在 `allowWrite` 精确列出 `email:<地址>`，否则报错。`cc` 是抄送地址列表（数组或逗号分隔字符串，≤10，本人与主收件人自动剔除），每个地址同样要过 `email:<地址>` 预授权，**任一未授权即整封拒绝**（不做部分发出）。多个收件人用一封邮件的 To + Cc 一次投递，不要为每个抄送人各建一个 `tool/send_email` 步骤——那样会变成多封独立邮件、多份 `mail_logs` 与审计，且收件人之间互相看不到。
- **留痕**：`send_email` 与 `notify_user` 共用同一发信路径（`notify_user` 内部以「本人邮箱」调 `send_email` 的核心），`notify.email` 审计只在这一处产生（detail 含 subject、实际收件人、抄送、`source`＝`send_email`/`notify_user`）；`notify_user` 另写站内信与 `notify.inbox` 审计；任务 `job.run.finish` 的 channels 会标出 `inbox,email`。

## 11. 用户与组织管理（`/admin`）

| 操作 | API | 参数 |
|---|---|---|
| 用户 / 角色列表 | `GET /api/admin/users[?orgId=]`、`GET /api/admin/roles` | 超管可跨组织 |
| 创建 | `POST /api/admin/users` | `{org, name, password, roleId, mobile?, email?}` |
| 编辑 / 重置密码 | `PATCH /api/admin/users/{id}` | `{name?, mobile?, email?, password?, roleId?}`（只传要改的） |
| 删除 | `DELETE /api/admin/users/{id}` | 不能删自己或最后一个 admin |
| 看板统计 | `GET /api/admin/users/{id}/dashboard` | `{totalTasks, doneTasks, shareCount}` |
| 功能开关 | `GET /api/admin/users/{id}/features`、`PATCH .../{code}` | `GET` 返回 `{features:[{code,label,description,icon,group,order,enabled}], groups:[{key,label,order}]}`；`PATCH` 传 `{enabled}`，`code` ∈ `file/share/todo/admin/task_email` |

**限制**：仅 PC 提供；入口对 `admin` 与 `org_admin` 可见，组织管理员不能授予 `admin` 角色、不能跨组织操作，新建用户组织锁定为自身组织；给自己改开关即时刷新菜单；用户名仍全局唯一，但**身份键是邮箱**（必填、唯一、不可清空）。前端**没有「设置密码」页面**，首用户初始化见 [`01-getting-started.md`](01-getting-started.md#4-首次初始化创建第一个超管)。

## 12. 移动端与能力矩阵

视口 ≤900px 时路由守卫把多数 PC 路径重定向到 `/m/*`（登录页不参与分流），桌面打开 `/m` 回 PC；分享链接自动改写到 `/m/s/{token}`。移动端是**独立的浏览优先视图集**，与 PC 共用 api / stores / lib / 预览组件与 AI 对话核心 `useAIChat`。

| 能力 | PC | 移动端 |
|---|:---:|:---:|
| 文件浏览与全类型预览 | ✅ 树 + 多 tab | ✅ 单层目录下钻，复用预览组件 |
| 上传 / 新建 / 重命名 / 移动 / 删除 / 多 tab | ✅ | — |
| 分享创建与管理 | ✅ | — |
| 分享链接访问（含密码重试） | ✅ | ✅ 专属视图 |
| Todo 三视图（日历含日/周/月/列表）/ 拖拽 / 标签筛选 / 导入导出 / 冲突卡 / 轮询 | ✅ | — |
| Todo 查看、状态切换、详情 | ✅ | ✅ 完成度圆环 + 三状态计数、按状态分段筛选、详情抽屉（Markdown 正文 / 计划与截止 / 关联文件） |
| AI 对话（流式、`@`、审批、历史、RAG 引用、消息操作） | ✅ 浮动面板 | ✅ 全屏页，能力一致 |
| 后台运行断连恢复（`run_id` 轮询） | ✅ | ✅ 共用 `useAIChat` |
| 声明式编排（`run_pipeline` 审批与卡片） | ✅ | ✅ 同一工具链路 |
| 编排流程图 / 节点 Inspector / 运行叠加（`/jobs`） | ✅ 任务详情页 | — 窄屏回移动首页 |
| AI 面板左栏三 tab / `AiMessage` 共用消息组件 / 剧场模式 / 宽度拖拽 | ✅ | ✅ 共用 `AiMessage`，左栏形态仅 PC |
| AI 定时任务 | ✅ `/jobs` | — 窄屏回移动首页 |
| 站内信（铃铛、未读、已读跳转） | ✅ 首页顶栏 | — |
| 审计日志（查询 / CSV 导出） | ✅ `/inbox` 页签 | — |
| 通知邮箱编辑 | — | ✅「我的」页 |
| 用户管理 | ✅ | — |

> 复杂管理流程刻意留在 PC。`/jobs`、`/inbox`（含审计 / 邮件页签）仅桌面提供：窄视口下路由守卫把这些路径重定向回 `/m`（与 `PC_TO_MOBILE` 一致）；收件箱另有移动版 `/m/inbox`。

## 13. 限制条件汇总

| 类别 | 限制 |
|---|---|
| 上传 | 512 MB / 100 文件每请求；同名跳过；目标目录须已存在 |
| 认证 | token 默认 30 天（示例配置 7 天）；不能单独吊销，轮换密钥使全部失效；登录失败 5 次/分钟/IP |
| 分享 | 密码错误 5 次/5 分钟；次数/时间窗服务端校验 |
| AI 对话 | 请求体 512 KB、消息 ≤30 条、单次上游 10 分钟、**后台 run 总超时 15 分钟**、Agent 默认 ≤5 轮工具（`maxRounds` 可调 ≤20）、工具结果 16 KB（超限降级）、`write_file` 256 KB、`read_file` 单次 12 KB（`offset`/`limit` 分段，文件本体不限）、审批 5 分钟 |
| 断连恢复 | 300ms 轮询 `/api/ai/runs/{id}?offset=` 取 `delta` 增量，上限 15 分钟；本地 runId 30 分钟过期保护；运行状态不跨进程重启 |
| 会话 | 快照 JSON ≤256 KB，列表最多 50 条，回传历史展开 ≤28 条；多个会话可同时生成并自由切换 |
| 编排 | ≤50 步、每步 5 分钟、`retry` ≤5、同层并发 ≤4；写操作须 `allowWrite` 预授权；任务/规则/运行记录按 org+user 隔离；定时触发依赖 `schedule.enabled` |
| RAG | 单文件 ≤2 MiB + 24 类白名单、query ≤2000 字、检索 8 秒超时、对话 top-5、索引 5 分钟超时 |
| 定时任务 | 每分钟扫描（统一 `cron_triggers_runner`）、总超时 15 分钟（单步 5 分钟）、prompt ≤50 条任务、执行记录输出前 4 KB、写操作须 `allowWrite` |
| 通知 | 587 STARTTLS 强制；`EMAIL_PASS` 必填；投递前去重，SMTP 失败不重投；结果默认只投站内信，邮件需显式开启或在流程内 `send_email` |
| 站内信 / 审计 | 站内信每用户保留最近 200 条、单条正文 32 KB、浮层一次 20 条；审计覆盖全平台写请求与 AI 工具/审批，只追加，`detail` ≤4 KB、不存原文，IP 存网段，保留 180 天，导出默认最多 5000 行；审计 / 邮件页签仅桌面 |
| 媒体 | ticket 2 小时，绑定用户与路径；分享模式降级整文件 blob |
| MCP | 仅 stateless HTTP（JSON-RPC 2.0），不支持 stdio / 有状态会话 / 重连 |
| 存储 | 单 SQLite 文件、WAL、单连接；无进程级 SIGTERM 优雅关闭 |

## 14. 常见问题

| 现象 | 处理 |
|---|---|
| 登录报 `Password not set` | 首用户按 [`01-getting-started.md`](01-getting-started.md#4-首次初始化创建第一个超管) 调 `/api/set-password`；其余账号联系管理员 |
| 刷新 `/file`、`/admin`、`/jobs` 返回 401 | `config.yaml` 的 `routes` 未注册为 `__spa__` |
| AI 入口不显示 | `GET /api/ai/status` 的 `enabled=false`；检查 `AI_API_KEY` 与 `base_url` |
| 关闭面板/断网后回答丢了 | 服务端后台 run 仍会跑完；刷新后会自动按 runId 恢复，也可查 `GET /api/ai/runs` |
| 编排里写步骤失败 | 该工具名或非 GET 的 api 路径未写进 `allowWrite`；补上后重新执行 |
| 编排结果太长看不到完整输出 | 工具只回步骤摘要，用 `GET /api/pipeline/runs/{id}` 查每步完整输出 |
| 打开 `/jobs?id=6` 提示任务不存在 | 任务按 org+user 隔离，当前身份下不存在该 id（`40401`）。先看 `GET /api/jobs` 列表，清掉地址栏残留的 `?id=` 再打开 |
| 编排型任务到点没执行 | 依次查 `schedule.enabled`、`cronExpr` 合法性、任务 `enabled`、`lastRunAt` / `lastStatus`、任务是否已被删除或改归属；任务增删改下一分钟生效 |
| 刷新后 AI 回复停在半截或显示 `⚠ Error in input stream` | 现行实现按 runId 以 `offset` 游标增量续着输出；若是修复前已落库的占位消息，点「重新生成」或删除该条 |
| 删掉的文件仍被 AI 检索/引用 | 多为绕过接口删除留下的孤儿索引；执行一次 `POST /api/ai/reindex` 即会按 owner 清掉，详见 [`05-operations.md`](05-operations.md#53-全量重建会清理孤儿索引) |
| 上传成功但文件树看不到 | 命中 `server.hidden`，查看上传响应 `hiddenNames` |
| 多设备编辑任务提示冲突 | `baseRevision` 落后（40901），在字段级对比卡选择保留本地或服务端值 |
| 收不到提醒邮件 | 见 [`05-operations.md`](05-operations.md#9-常见运维问题) 的排查顺序 |
| 定时任务邮件排版乱 / 正文样式丢失 | AI 排版器未配置或超时：查 `ai.chat.api_key`/`base_url`、日志 `email notify: AI format failed` 与上游非流式生成；降级为 `mdToHTML` 正文，不影响投递 |
| 邮件里的外链变成纯文字 | 消毒层只放行 `site_url` 同域链接（防钓鱼/编造），属预期行为 |
| token 疑似泄漏 | 轮换 `app_secrets` 的 token 密钥并重启，全部用户重新登录 |
| 移动端找不到上传/分享管理/用户管理 | 设计如此，复杂操作在 PC 端完成 |
| 构建报 `no such module: fts5` | 见 [`04-build-and-release.md`](04-build-and-release.md#9-常见构建故障) |

## 15. 术语表

| 术语 | 含义 |
|---|---|
| 用户根 | `{static_dir}/{orgName}/{userName}/`，每个账号的私有文件目录 |
| revision | 服务端权威任务版本号，写操作 +1，客户端用 `baseRevision` 做乐观锁 |
| 分享 token | `/s/{token}` 中的随机串，公开访问凭证（配合密码/时间/次数） |
| media ticket | 音视频无法带 Bearer 时换取的 2 小时 HMAC URL |
| RAG / 混合检索 | 向量 KNN + FTS5 trigram 双路召回，RRF 融合 |
| Agent | 服务端循环调用工具并把结果回传模型的多轮对话模式 |
| HITL 审批 | 写类工具执行前需用户在独立请求中确认 |
| 后台 run / runId | 一次 `/api/ai/chat` 的后台执行实体与标识；断连后按此轮询恢复 |
| Definition / Step | 编排的纯数据定义（`name`/`allowWrite`/`steps`）与单个步骤（`id`/`uses`/`needs`/`when`/`retry`/`with`） |
| 内联 Definition | 编排流程的纯数据定义，存在 `jobs.target_json` 里，与 cron / 启停 / 预授权同属一条任务 |
| 通用触发规则（`schedule_triggers`） | `target_type + target_id + cron` 的调度对象，定时任务由装配层写入 `target_type="job"` 的规则 |
| DAG / `Layers()` | 按 `needs` 拓扑分层、同层并行的编排执行模型 |
| `needs` / `when` / `retry` | 步骤依赖、执行条件（默认 `on_success`）与失败重试次数 |
| `offset` / `delta` | 后台 run 详情接口的增量游标与本次新增正文 |
| `allowWrite` | 编排与定时执行中对写类工具、非 GET api 步骤的显式预授权清单；在 `ai` 类型的定时任务里是模型唯一可用的工具白名单（填写即预授权，留空不调工具） |
| `target` | 定时任务的执行对象：`ai` / `tool` / `interface` / `pipeline`，执行时归一化为编排 Definition |
| 全局公共任务 | `jobs.user_id IS NULL` 的只读任务，执行时对所有有邮箱用户展开；触发规则用 org/user=0 标记 |
| `__spa__` | `routes` 配置值，表示该路径返回内嵌 SPA 入口 `index.html` |
