# 定时任务结果投递与审计设计（站内信优先，邮件按需）

> 面向：开发者 ｜ 状态：**P0/P1/P2 已实现，并扩展为全平台审计（P3）** ｜ 关联：`06-schedule-executable-design.md`（执行链路）、`03-design.md`（数据模型）
>
> 一句话：**编排跑完默认只发站内信并写审计日志，不发邮件；只有流程里明确定义了发邮件步骤（或任务显式开启邮件投递）才发邮件。**
>
> 实现落地：迁移 `000010_inbox_audit`、`internal/db/inbox_audit.go`、`internal/server/aijob_exec.go`（审计 start）、`internal/server/aijob_trigger.go`（站内信 + 审计 finish + 邮件显式开关）、`tool/send_email`（`internal/server/aitools.go`，收件人与每个抄送地址都走 `email:<地址>` 参数级预授权，任一未授权整封拒绝）；P1 接口 `internal/server/inbox.go`（`/api/inbox`、`/api/audit`）+ 前端 `src/api/inbox.ts`、`HomeView.vue`（铃铛未读与浮层）、`AiJobsView.vue`（结果投递策略与邮件开关）；P2 审计页 `src/views/AuditView.vue` + `AuditSidebar.vue`（路由 `/audit`、桌面左栏「审计」入口）+ `GET /api/audit/export` CSV 导出。
>
> 原型：`desktop-ui.html` / `desktop-ui-light.html` 的 02 屏（铃铛 + 站内信浮层）、14 屏（结果投递策略卡）、15a 屏（审计日志，新增）。

## 1. 结论

1. **默认渠道换血**：任务执行结束不再自动发邮件，改为「站内信 + 审计日志」。邮件从「默认动作」降级为「显式动作」。
2. **邮件的唯一触发条件**：Definition 里存在 `tool/send_email` 步骤（受静态预授权约束），或任务 `notify.email = true` 显式开启。两者都显式，不做隐式兜底。
3. **审计与投递同源**：每次执行无论手动还是 cron，都落一条 `audit_logs`（谁、何时、以什么方式、跑了什么、结果如何、投递到哪里），站内信是其面向用户的展示面。

## 2. 现状与问题

现有链路（`internal/server/aijob_trigger.go:73` `runAIJobOnce`）：

```
execAIJob → job_runs 落库
          → renderAIJobNotify（按 target 类型拼主题/正文）
          → bus.Publish(TopicUserNotify)          ← 无条件
                → notify.EmailNotifier.onUserNotify → SMTP 发信（AI 排版 + 信件式模板）
```

问题：

1. **每跑必发邮件**：成功失败都发，与用户实际意图（跑完看一眼结果即可）不匹配；高频任务会刷邮箱。
2. **有隐形成本**：`aijob_target.go:67` 的结果邮件要经 AI 排版器转 HTML，等于每次执行额外一次 LLM 调用。
3. **没有站内信**：`internal/schedule/bus.go:11` 注释里写了「未来可扩展 webhook / 站内信」，至今没有落地；前端顶栏铃铛（`HomeView.vue:232`）点击只弹「暂无新通知」。
4. **没有审计**：全仓无 audit 表，任务执行只能靠 `job_runs` 反推，缺少「谁触发、走哪个渠道、投递给谁」这类审计必需字段。
5. **`notify_json` 是死字段**：`jobs.notify_json` 自 `000006_jobs` 建表就有，API 也收（`ai.go:720`），但全仓没有任何代码读它。

## 3. 目标与非目标

**目标**

- 执行结束默认只写站内信 + 审计，不触碰 SMTP。
- 邮件投递必须显式：流程步骤或任务配置，二选一即可，且都有预授权/审批兜底。
- 站内信可查、可分页、有未读数；审计只读、按组织隔离、支持按任务/运行检索。
- 全局公共任务（`user_id IS NULL`）按用户展开时，每个用户收到自己的那条站内信与审计记录。

**非目标（本期不做）**

- 不做 webhook / 企业微信 / 钉钉等外部渠道（留扩展点）。
- 不改任务提醒（`TopicTaskReminder`）链路，那是另一条业务。
- 不做站内信回复、富文本编辑、附件。

## 4. 投递策略

| 场景 | 站内信 | 审计日志 | 邮件 |
|---|---|---|---|
| cron 触发执行（默认） | ✅ | ✅ | ❌ |
| 手动「立即执行」（默认） | ✅ | ✅ | ❌ |
| Definition 含 `tool/send_email` 步骤 | ✅ | ✅ | ✅（该步骤执行时投递） |
| 任务 `notify.email = true` | ✅ | ✅ | ✅（执行结束后投递） |
| `notify_user` 工具被调用 | ✅ | ✅ | ✅（保留：本就是显式"发通知"意图） |

规则实现位置：`runAIJobOnce` 删除对 `TopicUserNotify` 的发布；站内信与审计在 `execAIJob` 的 defer 里与 `job_runs` 同批写入；邮件只由 `send_email` 步骤或 `notify.email` 分支发布同一主题事件（复用现有 `EmailNotifier`，不改邮件实现）。

## 5. 数据模型（迁移 `000010_inbox_audit`）

```sql
-- 站内信：一人一条，来源可追溯（job 执行 / AI notify_user / 系统）
CREATE TABLE inbox_messages (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    org_id INTEGER NOT NULL,
    user_id INTEGER NOT NULL,
    source TEXT NOT NULL DEFAULT 'system',   -- job_run / notify_user / system
    source_id TEXT NOT NULL DEFAULT '',      -- job_run id / pipeline_run_id，便于回跳
    subject TEXT NOT NULL,
    body TEXT NOT NULL DEFAULT '',           -- Markdown（与邮件正文同源）
    link TEXT NOT NULL DEFAULT '',           -- 前端跳转路径，现行 /runs/<pipelineRunId>[?node=<步骤>]
    read_at TEXT NOT NULL DEFAULT '',
    created_at TEXT DEFAULT (datetime('now')),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
CREATE INDEX idx_inbox_user ON inbox_messages(user_id, id DESC);
CREATE INDEX idx_inbox_unread ON inbox_messages(user_id, read_at);

-- 审计：只追加，不更新不删除
CREATE TABLE audit_logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    ts TEXT NOT NULL DEFAULT (datetime('now')),
    org_id INTEGER NOT NULL,
    user_id INTEGER NOT NULL DEFAULT 0,      -- 0 = 系统（cron）或全局任务展开前的占位
    category TEXT NOT NULL DEFAULT '',       -- auth/user/file/task/share/ai/job/system（000012 补）
    action TEXT NOT NULL,                    -- job.run.start / tool.<name> / http.<m> <route> / ai.approval …
    target_type TEXT NOT NULL DEFAULT '',    -- job / pipeline_run / tool / approval / task / file / share / user / ai
    target_id TEXT NOT NULL DEFAULT '',      -- job id / pipeline_run_id / 工具名 / 审批 id
    target_label TEXT NOT NULL DEFAULT '',   -- 目标当时的可读名快照（000013 补）：job 名 / 任务标题 / 会话标题 / 用户名
    trigger TEXT NOT NULL DEFAULT '',        -- cron / manual / http / ai
    status TEXT NOT NULL DEFAULT '',         -- running / ok / error: ... / HTTP 状态码 / allow|allow-session|deny
    duration_ms INTEGER NOT NULL DEFAULT 0,
    channels TEXT NOT NULL DEFAULT '',       -- inbox,email（实际投递渠道）
    ip TEXT NOT NULL DEFAULT '',             -- 脱敏网段（IPv4 /24、IPv6 /48，000012 补）
    detail TEXT NOT NULL DEFAULT ''          -- JSON：路由模板 / 方法 / 状态 / 字段名 / 错误，不含请求体原文
);
CREATE INDEX idx_audit_target ON audit_logs(target_type, target_id, id DESC);
CREATE INDEX idx_audit_user ON audit_logs(org_id, user_id, id DESC);
CREATE INDEX idx_audit_category ON audit_logs(org_id, category, id DESC);
```

保留策略：审计保留 **180 天**（启动时清理一次 + 每天 04:30 定时清理，调度关闭时仅启动清理）；站内信分级裁剪——未归档留最近 200 条、归档留最近 2000 条（写入时裁剪，见 `10` §5.3）。

**邮件记录（000027 `mail_logs`）**：`audit_logs` 只记「发生了发信」（action=`notify.email`，detail 只有 subject/to/source），看不到抄送、正文与真实投递结果。邮件明细单独落 `mail_logs`，由 `notify.EmailNotifier` 在投递前写入、投递后回写状态：

```sql
CREATE TABLE mail_logs (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    ts            TEXT NOT NULL,              -- 入队时间
    org_id        INTEGER NOT NULL,
    user_id       INTEGER NOT NULL,           -- 归属人（任务所有者 / 工具调用者）
    source        TEXT NOT NULL,              -- task.due | task.reminder | job.run | tool.send_email | tool.notify_user
    to_addr       TEXT NOT NULL,
    cc_addrs      TEXT NOT NULL DEFAULT '[]', -- JSON 数组（已解析成邮箱）
    subject       TEXT NOT NULL,
    body          TEXT NOT NULL DEFAULT '',   -- 纯文本正文，上限 64KB（rune 边界截断）
    status        TEXT NOT NULL,              -- queued | sent | failed
    error         TEXT NOT NULL DEFAULT '',
    sent_at       TEXT NOT NULL DEFAULT '',
    related_type  TEXT NOT NULL DEFAULT '',   -- task | job | tool
    related_id    TEXT NOT NULL DEFAULT '',
    related_label TEXT NOT NULL DEFAULT ''    -- 写入时快照：任务标题 / 定时任务名
);
CREATE INDEX idx_mail_logs_org_ts ON mail_logs(org_id, ts);
CREATE INDEX idx_mail_logs_user_ts ON mail_logs(user_id, ts);
```

- **状态机**：投递前 `queued` → 成功后 `sent` + `sent_at`，失败 `failed` + `error`。SMTP 结果是真回写，不再是「入队即写 ok」。
- **覆盖范围**：Todo 到期/时刻提醒（含抄送）、定时任务结果、工具发信全部经 `deliver()` 埋点，不存在「发了但查不到」。
- **保留**：与审计同窗口（180 天），`audit_retention` 定时任务与启动清理一并清 `mail_logs`。
- **隔离**：同审计——组织管理员看全组织，普通成员只看自己的。

**目标名快照（000013 起）**：审计页此前的目标列只有 `target_type #target_id`（`job #15`、`task #ai-1796…`），看不出跑的是哪个任务、改的哪篇任务、聊的哪个会话。写入时由 `db.AuditTargetLabel` 查一次名字落进 `target_label`（`job`→`jobs.name`、`task`→`tasks.title`、`ai`→`ai_sessions.title`、`user`→`users.name`、`pipeline_run`→`pipeline_runs.name`，按字截断 80 字），`job.run.*` 直接用 `jobs.name` 不额外查库；只对新增记录生效，不回填历史。`tool` 这类目标的 id 本身就是名字、`ai_run` 只有 uuid，都不做快照，展示层退回 `类型 #id` 并把超长 id 截成 8 位（悬停看全量）。

**全平台采集（000012 起）**：`auditHTTPMiddleware` 挂在 `/api` 上，鉴权后记录所有 `POST/PUT/PATCH/DELETE`（GET 只记 `export` 类，审计自身查询/站内信已读/`/api/ai/chat`/`/api/ai/approval` 不重复记）；AI 侧另有 `ai.chat`（网关/消息条数/run id）、`ai.run.finish`（run 终态与输出字节数）、`tool.<name>`（每次工具调用，含参数键/结果大小/错误）、`ai.approval`（approve / allow-session / deny）。分类由路径首段映射：`login|set-password→auth`、`me/profile/org→user`、`tasks→task`、`share→share`、`ai→ai`、`jobs→job`、`admin→user`、`file|upload|media|tree→file`，其余 `system`。隐私边界：不落请求体原文、不落响应体、不落对话内容，`detail` 只有路由模板/方法/状态码/耗时/JSON 顶层字段名与错误文本；IP 只存网段。

## 6. 执行链路改动

1. `execAIJob`（`aijob_exec.go`）
   - defer 里在写完 `job_runs` 后追加：`InsertAudit(job.run.finish)` + `InsertInbox(...)`。
   - 站内信正文复用 `renderAIJobNotify` 的 body，主题去掉 `[定时任务]` 前缀（原有去前缀逻辑在 `notify/email.go`，下沉到渲染处统一一次）。
   - `link` = `inboxRunLink` 派生（`aijob_trigger.go`）：有运行行时指向 `/runs/<pipelineRunId>`，失败再带 `?node=<首个失败步骤>`；没有运行行的 target 退回 `/jobs?id=<job_id>`。正文的「详细结果」链接与 `link` 同源。
   - 落地页形态与「可寻址证据」的动机见 [`10-inbox-design.md`](10-inbox-design.md) §2.3 / §6.3。
2. `runAIJobOnce`（`aijob_trigger.go`）
   - 删除无条件 `bus.Publish(TopicUserNotify)`。
   - 保留 `notify.email === true` 的分支（显式开启）才发布邮件事件。
3. 新工具 `send_email`（`aitools.go` 注册）
   - 参数：`subject`（必填）、`body`（必填）、`to`（可选，缺省本人邮箱）。
   - 属性：`NeedApproval: true`（交互式会话需确认；定时执行需把 `send_email` 列入静态预授权，否则 `execPipelineTool` 直接拒绝）。
   - 执行：写审计 `notify.email`（detail 记 subject / to / source），发布 `TopicUserNotify`（沿用现有排版与模板）。`notify_user` 复用这段发信核心，`notify.email` 只在这里产生一次。
   - 收件人参数级预授权（P2 已实现）：`execPipelineTool` 把 `def.AllowWrite` 放进工具上下文，`execSendEmail` 用 `emailRecipientAllowed` 校验——本人邮箱直接放行，其他地址必须精确列出 `email:<地址>`（大小写不敏感），否则报错要求补授权。
4. `notify_user` 工具：额外落一条站内信（审计记 `notify.inbox`），再以「收件人＝本人」调 `send_email` 的发信核心，`notify.email` 由该核心统一记一次（detail 带 `source=notify_user`），邮件外观与 `send_email` 完全一致。
5. 全局任务：`runAIJobOnce` 已经按用户展开，站内信/审计按 `job.UserID` 写入；`audit_logs.user_id` 记录被展开的用户，`target_id` 仍是 job id，靠 `detail` 里的 `pipeline_run_id` 区分。

## 7. 接口

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/api/inbox?limit=&before=` | 当前用户站内信分页，返回 `unread` 总数 |
| POST | `/api/inbox/{id}/read` | 标记已读（幂等） |
| POST | `/api/inbox/read-all` | 全部已读 |
| GET | `/api/audit?target=job&id=&limit=` | 审计查询（按 org 隔离；本人可查自己任务，admin 可查全组织） |
| GET | `/api/audit/export?target=&id=&limit=` | 审计 CSV 导出（同隔离规则，UTF-8 BOM，默认最多 5000 行） |
| GET | `/api/mail?source=&status=&q=&from=&to=&limit=&offset=` | 邮件记录列表：不带正文，返回 `bodyPreview`/`total`/`hasMore` |
| GET | `/api/mail/{id}` | 邮件详情：正文全文 + 抄送地址；他人记录 404 |
| GET | `/api/mail/export?…` | 邮件记录 CSV（筛选与隔离同列表，默认最多 5000 行） |

响应字段与前端约定：`inbox` 项含 `id / subject / body / link / source / createdAt / read`。

## 8. 前端

- **两个面**（`10-inbox-design.md`）：全局浮层只做提示条（`NotificationCenter.vue`：最新一条 + 「还有 N 条」+「打开收件箱」），不承担回顾与处置；历史与详情在收件箱 `/inbox`（`InboxView.vue` + `InboxSidebar.vue`：三档筛选、右栏详情、归档 / 回复 / 查看运行）。首页顶栏铃铛与活动栏「收件箱」都进 `/inbox`，活动栏带未读角标；未读数由 `useInboxCenter` 单例轮询，提示条与角标共用。
- **任务详情右栏「结果投递」卡**：改为显示当前策略——`站内信 ✓ / 邮件 ✗（未在流程中定义）`，并在检测到 Definition 含 `tool/send_email` 时显示 `邮件 ✓`；提供「允许邮件投递」开关（写 `notify.email`）。
- **执行记录行**：运行完成的行若同时有站内信，展开区顶部给「查看站内信」链接（复用 `link`）。
- **审计页双页签**：`/audit` 顶部「审计日志 / 邮件记录」；邮件行点开右侧抽屉看收件人/抄送/正文/投递结果，关联可跳任务或定时任务；审计行展开改为「结构化键值 + 原始 JSON 折叠」，不再只有一段 JSON 原文。

## 9. 兼容与迁移

- 历史 `notify_json` 为空对象 → 视为 `{inbox:true, email:false}`，无需回填数据。
- 全局任务、`job_runs` 既有数据不动；站内信只从现在开始累积。
- 邮件配置（`notify.email.*`）保留；不配邮件也能正常跑。
- 回滚：把 `runAIJobOnce` 的发布恢复即可回到"每跑必发邮件"，表可保留。

## 10. 分期

| 期 | 范围 | 验收 |
|---|---|---|
| P0（已实现） | 迁移 + `execAIJob`/`runAIJobOnce` 写站内信与审计 + 停自动邮件 + `notify.email` 显式开关 + `tool/send_email` | 手动/定时执行成功：DB 有新 inbox/audit 行、默认无 SMTP 日志；`notify.email=true` 或流程含 `send_email` 才收到邮件 |
| P1（已实现） | `/api/inbox`（列表/已读/全部已读）、`/api/audit` + 铃铛未读与浮层 + 投递策略卡（含邮件开关写 `notify.email`） | 铃铛未读数正确、点开已读并跳 `link`、任务页策略与 Definition/notify 一致 |
| P2（已实现） | 审计查询页（`/audit`，左栏「审计」入口，只读表格 + 类型/目标过滤）、CSV 导出、`email:<地址>` 参数级预授权 | 流程含 send_email 时投递一次且审计有 `notify.email`；他人地址未授权时报错、授权后放行；导出文件可在 Excel 打开 |
| P3（已实现） | 审计扩到全平台：`auditHTTPMiddleware` 记写请求（GET 仅导出）、AI 专项（`ai.chat` / `ai.run.finish` / `tool.*` / `ai.approval`）、分类与脱敏网段（000012）、180 天保留；审计页加分类筛选、detail 展开与用户名列 | 任意写操作与 AI 调用都能在 `/audit` 查到；导出含分类与用户名；库不会无限增长 |
| P4（已实现） | 目标可读名：`target_label` 快照（000013）+ 列表与 CSV 导出展示、前端「名字 + 弱化 id」、`http.*` 动作名去掉重复方法前缀 | 审计页目标列是「每周五个人周报与下周规划 #15」这类可读文本；动作列不再出现 `PUT PUT /api/...` |

## 11. 风险与取舍

- **邮件步骤需要预授权**：`send_email` 是写类工具，定时执行必须在 `allowWrite` 显式列出，否则该步失败——这与现有「定时执行无人审批」原则一致，不做例外。
- **审计写放大**：全平台写请求 + 每次工具调用都留痕，高频使用下增长较快；用 `(target_type,target_id)` / `(org_id,category)` 索引 + 180 天保留窗口控制，导出走 CSV 归档。
- **站内信裁剪**：未归档 200 条、归档 2000 条两级上限，超出后早期消息会被裁掉；长期留存请走审计导出。
- **AI 排版成本下降**：默认不再排版邮件，省一次 LLM 调用；`send_email` 仍按现有模板排版。
