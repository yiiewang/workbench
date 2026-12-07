# Workbench 文档中心

> 文档版本：`docs v2.18`｜ 更新日期：2026-12-03 ｜ 状态：现行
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
    └── platform-improvement-suggestions.md # 附：AI 工具层与 LLM 底座改进建议（非编号）
```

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
| 附 | [`platform-improvement-suggestions.md`](platform-improvement-suggestions.md) | 开发者 | AI 工具层的实际踩坑（单条查询、编排产出回传、结果超限降级）与 LLM 底座参数（`maxRounds` / `reasoning`）的改进建议与落地记录：每条含现象、根因、修法、落点；A/B 系列优先级表 | 改造 AI 工具、模型调用或排查「取不到/改不动」类问题 |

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
| 文档版本 | `docs v2.18`（2026-12-03；`list_tasks` 过滤翻页、任务「全天」开关、平板顶栏换行） |
| 代码基线 | `v1.4.2`（发版基线）+ 迁移 `000007`–`000013`（000007 会话摘要、000008 标签、000009 精确提醒、000010 站内信与审计、000011 重复规则、000012 审计分类/网段、000013 审计目标名） |
| 工作树增量 | 预览面统一（行号/JSON/XML/Markdown 共用 `pv-*` 操作区，信息进状态栏，关联任务收进状态栏悬框）；SVG MIME 修复；无扩展名文件走代码预览；配置统一 `${VAR}` 引用环境变量；`notify_user` / `send_email` 共用发信核心、邮件模板统一为信件式；AI 工具层单条查询 / 三档读取 / 产出回传 / 超限降级；LLM 底座 `maxRounds` 与 `reasoning` 自省；`list_tasks` 过滤翻页；任务「全天」开关；平板顶栏操作组换行 |
| 撰写结束后新增 | 000021 已纳入 v2.3；000022–000026 随定时任务改造纳入；000027 随 v2.4 模板移除纳入；SSE 进度流与两处修复随 v2.5 纳入；AI 提示词工具白名单与 Agent 循环随 v2.6 纳入；信件式结果邮件与 AI 排版随 v2.7 纳入；trace / 上下文分项 / 长会话压缩 / DAG 动效随 v2.8 纳入；写工具会话级放行随 v2.9 纳入；编排 llm 步流式化与步骤日志随 v2.10 纳入；站内信 / 全平台审计 / 桌面工作台随 v2.11 纳入；Todo 四类日历视图与手势、README 目标名（000013）、提醒规则统一随 v2.12 纳入；`notify_user` / `send_email` 发信路径与邮件模板统一随 v2.16 纳入；AI 工具层三档读取与编排产出回传随 v2.17 纳入；`list_tasks` 过滤翻页、全天开关与平板顶栏随 v2.18 纳入。`07` 的 3.5 Fork 会话与 3.6 历史提问全文检索仍待做 |
| 最近已发布版本 | `v1.4.2`（2026-12-02） |
| 数据库迁移基线 | `000013_audit_target_label`（13 个版本 / 26 个脚本；`000001`–`000006` 为按域合并的 baseline，`baselineVersion = 6`） |
| 内置 AI 工具 | 18 个入口（含 `run_pipeline`、`run_job`；10 个需审批） |
| SSE 自定义事件 | AI 对话流 9 类（含 `run_id`、`trace`）；另编排进度流 `progress` / `log` / `end` / `error` |
| 运行时 | Go 1.25.0、`CGO_ENABLED=1`、tag `sqlite_fts5`；Vue 3 + Vite 5；SQLite WAL |

### 3.3 基线策略

重建后采用**以眼前代码为准**：已提交的 HEAD 内容全部纳入；工作树中已调研确认、且具备迁移/测试/`CHANGELOG` 条目的未提交变更也纳入正文，并在 §3.2「工作树增量」显式标注，避免文档因排除 WIP 而反复滞后。**撰写结束后新出现的变更不追写正文**，一律登记为 §6 的待同步项，下一轮按 §5.2 统一纳入——代码并行开发期间，文档基线以批次为单位锁定，避免与进行中的特性互相追赶。若某变更被回滚，按 §5.2 同步回退并更新本表。`docs v2.2` 已按此规则把上一批登记的待同步项统一纳入正文，当前基线对应一次干净的工作树。

## 4. 文档更新记录

| 版本 | 日期 | 变更 | 对应代码基线 |
|---|---|---|---|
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
| D02 | 根 `README.md` Database | 表清单含 `visit_logs`、`version_json`，密码写 SHA-256 | 两表/列已删；密码 bcrypt（仅兼容旧 SHA-256 存量）；现行 **25 项表**见 `03-design.md` §6.2 | 待修正 |
| D03 | 根 `README.md` Directory Structure | `internal/` 只列 3 个包；Vite 多入口 `todo.html`；`scripts/` 只列 `package.sh` | 9 个包（含 `pipeline`/`rag`/`schedule`/`notify`/`mcpclient`/`sqlitevec`）；Vite 单入口；`scripts/` 另有 `ragclean.go` | 待修正 |
| D04 | 根 `README.md` AI Agent Tools | 标题写「13 个」，表格列 12 个 | 实际 **18 个**（含 `search_files`、`reindex_files`、`reindex_status`、`run_pipeline`、`send_email`、`run_job`）；10 个需审批，`create_task` 不需要 | 待修正 |
| D05 | 根 `README.md` Quick Start | "open http://localhost:80" | 代码默认 `8080`，`config.yaml` 示例 `8001` | **已修正**（v2.0 迁入 `01`） |
| D06 | 根 `README.md` Quick Start / Build Targets | `make build` 称「只改 Go 代码直接 build」 | `build: frontend`，每次重建前端；已写入 `04-build-and-release.md` §3/§4 | **已修正**（v2.0） |
| D07 | 根 `README.md` Configuration / Environment Variables | `hidden` 默认值不全；`ai` 段缺 `site_url`/`max_distance`/`judge_model`/`digest_model`；环境变量表缺 7 项 | 见 `05-operations.md` §2/§3 | 待修正 |
| D08 | 根 `README.md` Features 末尾 | `- **CORS Security**` 孤立 bullet 落在功能矩阵表之后 | 应归入 Security 章节 | 待修正 |
| D09 | `frontend/src/api/ai.ts` 注释 | 审批「60s 未确认」 | 后端 `aiApprovalTimeout = 5 * time.Minute` | 待修正 |
| D10 | `internal/config/config.go`、`config.yaml` 注释 | 「4 个内置工具」 | 18 个 | 待修正 |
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
