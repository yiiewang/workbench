# 站内信：通知与收件箱设计（消息的处理环境）

> 面向：开发者 ｜ 状态：**P1 / P2 / P3 已实现** ｜ 关联：`08-aijob-notify-audit-design.md`（投递策略与审计）、`03-design.md`（数据模型 / 路由 / SSE）
>
> 一句话：**通知负责打断，收件箱负责解释；一条消息是指向一次事件的、可寻址的入口，不承载证据。**

## 1. 结论

1. **通知与收件箱是两个面，不是一个 UI 的两种尺寸**。浮层只做一件事：告诉你来了一条新的；回顾、检索、处置归 `/inbox` 页面。当前把两者合并成同一个浮层，结果是既打扰又不可查。
2. **消息只放「指针 + 摘要」**，证据一律回到运行详情 / 日志 / 审计。消息正文不得再承载整段模型输出。
3. **证据必须可寻址**。一次运行（`pipeline_runs` 一行）本身就是自足的（`definition` 快照 + `steps` + `status` + `err_msg`），应提为独立路由 `/runs/:id`，供收件箱、审计、邮件、对话等所有环境引用，而不是锁在 `/jobs` 页的内部状态里。
4. **跨环境跳转必须带身份**。从消息进入目标环境时携带来源（`from=msg&m=<id>`），目标环境据此提供「返回」与自动定位（run + 失败节点）。
5. **已读 ≠ 删除**。消息有完整生命周期（未读 / 已读 / 已回 / 已归档），历史必须可回看；「全部已读」只是清空未读计数，不做数据丢弃。

## 2. 现状与断层

### 2.1 现状（代码事实）

| 能力 | 实现位置 | 现状结论 |
|---|---|---|
| 拉取与轮询 | `frontend/src/composables/useInboxCenter.ts` `sync()` | 只拉最新 20 条，前端再 `filter(!readAt)` 只留未读；30s 轮询 + `visibilitychange` 补拉 |
| 渲染 | `frontend/src/components/shell/NotificationCenter.vue` | 右上角常驻浮层，折叠=最新一条 + 堆叠边缘，展开=逐条处理；`max-width: 900px` 时整层 `display: none` |
| 打开 | `useInboxCenter.ts` `open()` | `expanded=false` → `markInboxRead` → `removeMsg` → `router.push(m.link)`，四步把消息上下文抹干净 |
| 回复 | `useInboxCenter.ts` `reply()` + `POST /api/inbox/{id}/reply` | 写 `replied_at`、取 `prefill`、派发 `workbench:ai-prefill` 事件，不跳转 |
| 清除 / 全部已读 | `clear()` / `readAll()` | 仅本地移除 + 标记已读，DB 行保留 |
| 数据模型 | `internal/db/inbox_audit.go` `InboxMessage` / `InsertInboxMessage` | 字段 `source / source_id / subject / body / link / read_at / replied_at / created_at`；正文上限 32KB；每用户保留最近 200 条 |
| 写入点 | `internal/server/aijob_trigger.go` `runAIJobOnce`（任务执行）、`internal/server/aijob_cc.go`（抄送副本）、`internal/server/aitools.go` `notify_user` 工具 | 全库只有这两类生产写入 |
| 跳转链接 | `aijob_trigger.go` `runAIJobOnce` | `"/jobs?id=" + job.ID`，只带任务 id，不带运行 id |
| 正文渲染 | `aijob_trigger.go` `renderAIJobNotify` | 正文 = 模型输出全文（`pipeline` 类型再拼一行站点链接），与邮件同源 |
| 运行详情 | `frontend/src/views/AiJobsView.vue` `activeRunId` | 是页面内部的 `ref` 状态，只能由本页「查看运行」按钮点亮；`watch(selected)` 仅在存在 `status === 'running'` 的运行时才自动订阅 |
| 运行接口 | `internal/server/pipeline.go` `handlePipelineRunGet` | `GET /api/pipeline/runs/{id}` 返回整行（含 `definition` / `steps`），已经足够独立渲染 |
| 首页铃铛 | `frontend/src/views/HomeView.vue`（`useInboxCenter().toggle`） | 与全局浮层同一份状态，点击即展开浮层，不是进入收件箱 |

### 2.2 四层断层

| 断层 | 表现 | 代码落点 |
|---|---|---|
| **空间** | 浮层悬浮在右上角，点击时自己先消失，人掉进另一个页面 | `useInboxCenter.ts` `open()` 先 `removeMsg` 再 `router.push` |
| **语义** | 消息讲的是「一次运行的结果」，落地页给的是「任务的配置」 | `AiJobsView.vue` 用 `form.definition` 画流程图，运行结果只是可选叠加 |
| **时间** | 消息不带运行 id，落地页只能取「最近一次」；任务再跑一次，看到的是新的那次 | `aijob_trigger.go` 的 `link` 只有 `job.ID`；`sourceId` 存了 `job_runs.id`，前端从未读取 |
| **操作** | 看完详情想说点什么，得回到消息——消息已经不存在了 | 详情页与消息面之间没有任何共享状态 |

### 2.3 根因

**证据本身是自足的、可寻址的，却被实现成了某个页面的内部状态。**

`pipeline_runs` 一行包含 `definition`（定义快照）、`steps`（每步结果与日志）、`status`、`err_msg`，`handlePipelineRunGet` 一次即可返回完整可解释对象。但前端把它锁在 `AiJobsView` 的 `activeRunId` 里，只有本页那个按钮能点亮它。因此任何外部入口（收件箱、审计、邮件链接、后续对话）都只能退化到 `/jobs?id=`，而那是「编辑」环境——拿配置环境解释运行结果，本身就解释不了。

## 3. 概念模型

```
事实层    job_runs / pipeline_runs / audit_logs        唯一事实源（已有，不改）
             ↓ 由后端统一派生，不由调用方各自拼装
投影层    inbox_messages                                用户可见投影
          source / status / summary / entity_type / entity_id / anchor / link
             ↓ 同一份投影渲染不同的「脸」
展示层    浮层(瞬时) │ /inbox(持久) │ /runs/:id(证据) │ 邮件(外发) │ /audit(全量)
             ↓
动作层    open(去看) │ reply(进对话) │ rerun(重跑) │ archive(归档)
```

四个层的职责边界：

| 层 | 回答的问题 | 不该做的事 |
|---|---|---|
| 事实层 | 到底发生了什么 | 不面向用户做裁剪与措辞 |
| 投影层 | 用户需要知道什么、去哪看 | 不存储证据副本（正文只放结论摘要） |
| 展示层 | 在什么场合用什么形态呈现 | 不各自拼链接、不各自解释字段 |
| 动作层 | 收到之后能做什么 | 不做只能在一个页面里成立的动作 |

**与审计的边界**：审计记录「发生过的所有事」，收件箱只放「需要你知道的事」。两者不是同一集合，收件箱不能当审计的备份，审计也不能替代收件箱——前者无人可读，后者才是面向人的入口。`08` 定义的是「发不发、发什么」（投递策略），本文定义的是「收到之后怎么看、怎么处置」（展示与交互），两份文档不重叠。

## 4. 交互理念

### 4.1 通知 ≠ 收件箱

| | 通知 notification | 收件箱 inbox |
|---|---|---|
| 目的 | 打断一次 | 事后回溯与处置 |
| 生命周期 | 一次性，关掉即完 | 持久，有状态 |
| 数量 | 只关乎最新 | 全量，可翻页、可筛选 |
| 失败容忍 | 丢了就丢了 | 不能丢，是账本 |
| 呈现 | 浮层 / 提示条 | 独立页面，与 `/audit` 同构 |

### 4.2 三层连续，替代一次跳转

> 一次通知的处置，应该在同一上下文里逐层深入，而不是换一个页面。

```
① 摘要（消息卡片）        不消失，只是展开
      ↓ 就地展开
② 详情（同一容器内）      结论 / 失败节点 / 关键日志片段 / 动作
      ↓ 显式「在运行中打开」
③ 证据（/runs/:id）       带锚进入，顶部有「返回这条消息」
```

### 4.3 三条原则

1. **读不付费**：看一眼详情不应该要求离开当前环境，更不应该以消息消失为代价。
2. **走要留痕**：确实需要进入另一个环境时，跳转带来源并留下返回路径，目标环境知道自己被谁唤起。
3. **证据单一事实源**：同一次运行在收件箱、审计、邮件、对话里指向同一个 URL，不产生第二份副本。

## 5. 数据契约

### 5.1 `inbox_messages` 扩展（迁移 `000028` 草案）

现有字段保留不动（历史行仍可读），新增：

| 字段 | 类型 | 语义 | 写入方 | 状态 |
|---|---|---|---|---|
| `status` | TEXT NOT NULL DEFAULT '' | `ok` / `failed` / `skipped` / ''（未知） | 投递时由执行结果派生（`inboxOutcome`：有失败步骤即 failed） | **P3**（`000029`） |
| `summary` | TEXT NOT NULL DEFAULT '' | 一句话结论，≤200 rune | 投递时由 `inboxSummary` 取「结论段」；`notify_user` 取正文首段 | **P3**（`000029`） |
| `entity_type` | TEXT NOT NULL DEFAULT '' | `pipeline_run` / `job_run` | 投递时 | **P3**（`000029`） |
| `entity_id` | TEXT NOT NULL DEFAULT '' | 实体 id（运行类存 `pipeline_runs.id`，无运行行时存 `job_runs.id`） | 投递时 | **P3**（`000029`） |
| `anchor` | TEXT NOT NULL DEFAULT '' | 落地锚点，如失败步骤 id（与 `link` 的 `?node=` 同源） | 投递时（失败才有） | **P3**（`000029`） |
| `archived_at` | TEXT NOT NULL DEFAULT '' | 显式「处理完毕」的时刻 | 用户在收件箱操作 | **P2 已实现**（`000028`） |

> P2 只落了 `archived_at`：列表筛选与「查看运行」都不依赖新增实体字段——落地页直接从 `link` 解析，筛选只按已读/已归档。P3 才补结果字段，因为此时列表要显示状态、筛「失败」、并在详情里就地拉证据。
>
> `summary` 的取法（`inboxSummary`）：失败取错误文本；否则从后往前找以「结论 / 总结 / 综上 / 建议 / 结果」开头的段落；都没有就取最后一段。整段压空白、按 200 rune 截断加省略号。历史消息 `summary` 为空，前端退回正文开头截断。

字段分工要点：

- `source_id` 保持现状语义（任务结果存 `job_runs.id`，用于与审计对齐），**不与 `entity_id` 合并**：前者是「来源行」，后者是「要去看的东西」，两者在抄送、重试、全局任务等场景下并不总是同一个。
- `link` 由**后端唯一构造函数**生成，不再由调用方手写字符串；规则见 §6.3。
- 正文（`body`）保留，但降级为「详细文本」，只用于收件箱详情页与邮件复用；卡片与摘要一律读 `summary`。

### 5.2 生命周期

```
created(read_at='')
   ├─ read        read_at!=''            已读（幂等）
   ├─ replied     replied_at!=''         人从这条消息进了对话（正交于 read，可读了不回）
   └─ archived    archived_at!=''        显式处理完毕
```

- `read` / `replied` / `archived` 三个时间戳互相独立，不互相推导。
- 「全部已读」只写 `read_at`，不写 `archived_at`，不删数据。
- 移动端与 PC 共用同一份状态。

### 5.3 保留策略

现状是每用户 200 条硬裁（`InsertInboxMessage` 插入后裁剪）。这与「历史可回看」直接冲突，需要改为分级：

| 类别 | 处理 | 常量 |
|---|---|---|
| 未归档（含未读） | 只留最近 200 条，新消息挤掉最旧的 | `inboxKeepPerUser = 200` |
| 已归档 | **不随新消息裁剪**；只有归档量超过兜底上限才裁最旧的 | `inboxKeepArchived = 2000` |

单用户总量上限约 **2200 条**（200 未归档 + 2000 归档），不会无限增长。写入时 `InsertInboxMessage` 执行两条删除：先按 `archived_at = ''` 裁未归档，再按 `archived_at <> ''` 裁归档。归档件的正文仍受 32KB/条限制，2000 条约 6MB 量级，SQLite 无压力。

> 历史沿革：P2 之前是「每用户 200 条统一裁剪」，归档件也会被新消息挤掉；P3 收尾时按 §10 A1 的选择改为分级裁剪。

## 6. 路由与接口契约

### 6.1 新路由

| 路由 | 组件 | 职责 | 关键 query | 状态 |
|---|---|---|---|---|
| `/runs/:id` | `views/RunView.vue` + `components/pipeline/PipelineRunView.vue` | 独立渲染一次运行：流程图画布 + 节点详情 + 运行日志 | `node=<stepId>` 选中节点；`from=msg&m=<id>` 来源 | **P1 已实现** |
| `/inbox` | `views/InboxView.vue`（三页签容器）+ `components/inbox/InboxPane.vue` + `components/audit/AuditPane.vue` + `components/sidebar/InboxSidebar.vue`（状态在 `composables/useInboxList.ts`） | 消息与记录：收件箱 / 审计日志 / 邮件记录三页签，共用一套筛选 + 列表 + 详情骨架 | `tab=logs\|mail`（缺省收件箱）；`m=<id>` 定位单条；`f=unread\|failed\|archived` 筛选 | **P2/P3 已实现；审计与邮件合并为页签** |
| `/audit` | 无（重定向） | 旧入口：302 到 `/inbox?tab=logs` | — | 保留兼容 |
| `/m/inbox` | `views/mobile/MInbox.vue`（底部导航第 3 项，带未读角标） | 移动端收件箱：分段筛选 + 列表 + 底部抽屉详情 | 复用 `useInboxList`；无 `?m=` 深链 | **P3 已实现** |

约束：

- `/jobs?id=<jobID>` 作为任务编辑入口保留；但它不再是运行结果的落地页。
- 旧消息里的 `link`（`/jobs?id=` 形态）必须继续可用：不做数据回填，落到任务编辑态，不报错、不空白。
- 新增前端路由必须同步 `config.yaml` 的 `routes` 注册 `__spa__`；带参数的用前缀键（`/runs/*`），后端 `matchRoute` 负责前缀匹配，`isPublicEntry` 与 `handleRouteRedirect` 共用同一处判断。
- 移动端：`PC_TO_MOBILE` 按 `/runs/` 前缀分流回 `/m`（运行页只在桌面提供）。

### 6.2 运行视图的抽离

`AiJobsView` 中与运行相关的状态（`activeRunId` / `runSteps` / `runStatus` / `runLog` / `inspectedStep` / `followRun` / `viewRun` / `logsFromSteps`）整体迁入 `components/pipeline/PipelineRunView.vue`，页面外壳在 `views/RunView.vue`，`/jobs` 侧不再保留副本。抽离后：

- `RunView` 自己 `GET /api/pipeline/runs/{id}` 取 `definition` 与 `steps`，**不依赖 `jobs` 列表与 `form.definition`**。
- 运行中同样走 SSE（`GET /api/pipeline/runs/{id}/stream`），复用现有 `streamPipelineRun`；页面被 `KeepAlive` 缓存，离开断流、回来若仍在跑则重新跟上。
- `node=<stepId>` 与图上选中态双向对应：进入时按 query 选中，点击节点时 `router.replace` 回写 query（可刷新、可分享）。为此 `PipelineGraph` 增加受控 `selected` prop 与 `update:selected` 事件，`PipelineBoard` 透出 `readonly`（运行页不接受编辑 Definition）。
- 失败运行进入时，若未指定 `node`，默认选中第一个 `status=failed` 的步骤。
- `/jobs` 侧三个入口（立即执行、执行记录「查看运行」、进页自动跟随运行中的那次）统一改为跳转；自动跟随用 `router.replace`，返回时不会在运行页与任务页之间来回跳。

### 6.3 `link` 派生规则

后端在投递时按 `entity` 生成，调用方不再拼字符串。P1 的实现落点是 `aijob_trigger.go` 的 `inboxRunLink(jobID, res)`——它直接读本次执行结果（`PipelineRunID` / `Steps`），暂不依赖 §5.1 的新增字段：

| entity 场景 | link |
|---|---|
| 编排运行（`pipeline_run`） | `/runs/<pipelineRunId>` |
| 编排运行且某步失败 | `/runs/<pipelineRunId>?node=<failedStepId>` |
| 无运行行（工具 / 提醒类） | `/jobs?id=<jobID>`（P1 过渡；P2 起改 `/inbox?m=<id>`） |
| 历史遗留 | 保持 `''` 或旧的 `/jobs?id=`，前端原样跳转 |

**来源由前端附加**：`open()` 在 `router.push` 时统一追加 `from=msg&m=<id>`，后端不需要知道消息 id。这样历史消息也能获得完整的返回能力。

### 6.4 接口

| 方法 | 路径 | 变化 | 状态 |
|---|---|---|---|
| GET | `/api/inbox?limit=&before=&f=` | 返回项增 `status` / `summary` / `entityType` / `entityId` / `anchor` / `archivedAt` 与 `counts{unread,failed,archived,total}`；`f` 支持 `unread` / `failed` / `archived`，缺省只返回未归档的 | **P2 + P3 已实现** |
| GET | `/api/inbox/{id}` | 单条详情（深链定位用；收件箱右栏直接复用列表里的正文，未新增此接口） | 未做 |
| POST | `/api/inbox/{id}/read` | 不变 | 已有 |
| POST | `/api/inbox/{id}/reply` | 不变（`prefill` 文案保留） | 已有 |
| POST | `/api/inbox/{id}/archive` · `/unarchive` | 写 / 清 `archived_at`，幂等；归档同时补已读 | **P2 已实现** |
| POST | `/api/inbox/{id}/rerun` | 就地重跑：`source_id`（`job_runs.id`）反查 job，走 `RunJobNow`（与 `POST /api/jobs/{id}/run` 同路径）；非任务类消息 400、执行记录不存在 404 | **P3 已实现** |
| POST | `/api/inbox/read-all` | 不变（只清未读，不动归档） | 已有 |

> 「失败」档按 `status` 筛选，不靠 `subject LIKE '失败%'`；历史消息没有 `status`，只能落回标题前缀判断（仅前端展示用）。

## 7. 展示面分工

| 面 | 出现时机 | 内容 | 动作 | 状态 |
|---|---|---|---|---|
| 浮层（提示条） | 轮询发现新消息 | 最新一条（标题 + 成功/失败徽标 + `summary`）；展开列最近 5 条 | 点任一条进收件箱定位；「×」标记已读不再提示；「打开收件箱」 | **P2 + P3** |
| `/inbox` 列表 | 主动打开 | 表格：状态 / 标题（未读加粗 + 圆点）/ `summary` / 来源 / 时间 | 点行即已读并开抽屉 | **P2 + P3** |
| `/inbox` 抽屉 | 选中一条 | 完整 `body`（markdown）+ 状态/来源/时间 + **运行证据片段**（每步状态与失败原因，就地拉 `GET /api/pipeline/runs/{id}`） | 回复 / 重跑 / 查看运行 / 归档 | **P3** |
| `/m/inbox` | 移动端底部导航 | 分段筛选 + 列表 + 底部抽屉详情（结论、正文、状态） | 回复 / 重跑 / 归档 | **P3** |
| `/runs/:id` | 从任一环境进入 | 流程图 + 节点详情 + 日志 | 跟随最新 / 复制日志 / 返回来源 | P1 已实现 |
| `/inbox?tab=logs` / `?tab=mail` | 排查 | 全量事实（审计 / 真实投递的邮件） | 只读 + CSV 导出 | 已有，并入 /inbox |

布局口径：收件箱与同页的「审计日志 / 邮件记录」共用同一套骨架——工具条（筛选 + 计数）+ 表格 + 右侧抽屉。原型见 `frontend/prototype/inbox.html`（静态页，勾选框可叠加间距标注），列与摘要的取值口径也在里面。

P2 落地的浮层降级情况：

- 不再渲染完整消息堆叠：折叠态只有最新一条 + 「还有 N 条」，展开态最多 5 行；
- 不再提供「全部已读 / 清除」这类批量动作，统一收进 `/inbox`；
- 首页铃铛与活动栏「收件箱」都进 `/inbox`，活动栏带未读角标（>99 显示 99+）；
- 移动端：`/m/inbox` 页已提供（底部导航第 3 项 + 未读角标），全局提示条在窄屏仍隐藏——手机靠导航角标感知，不弹浮层。
- 合并：审计日志与邮件记录不再是独立页面，而是 `/inbox` 的第二 / 第三个页签（`AuditPane.vue`）；活动栏只留「收件箱」一个入口（带未读角标），`/audit` 重定向到 `/inbox?tab=logs`。理由：三者是同一件事的三个面，骨架相同，用户找「这次任务到底怎么了」时不必在两个页面之间切换。

## 8. 分期与验收

| 期 | 范围 | 验收标准 |
|---|---|---|
| **P1 证据可寻址（已实现）** | 抽出 `PipelineRunView.vue` + `views/RunView.vue` 与 `/runs/:id`（含 `?node=`、`?from=msg&m=`）；`/jobs` 内运行视图改为跳转；`link` 改由后端 `inboxRunLink` 派生；`config.yaml` 增加前缀键 `/runs/*` | 手工输入 URL、从执行记录、从站内信（新投递）三种来源都能落到同一份可解释的运行视图；`/jobs?id=` 旧链接与旧消息仍可用（前端不改写，落到任务编辑态） |
| **P2 收件箱建档（已实现）** | 迁移 `000028`（`archived_at`）；`/inbox` 页 + 侧栏三档筛选 + 右栏详情；已读与归档分离；浮层降级为提示条；铃铛与活动栏改为入口（带未读角标） | 关掉提示后仍能找回任意一条历史消息；「全部已读」后仍在列表里、可继续回看；归档后未读数与列表一致 |
| **P3 就地处置（已实现）** | 迁移 `000029` 补 `status` / `summary` / `entity_type` / `entity_id` / `anchor`；`inboxOutcome` + `inboxSummary` 在投递时派生；列表与提示条读 `summary`、按 `status` 筛「失败」；右栏内嵌运行证据片段；`POST /api/inbox/{id}/rerun` 就地重跑；移动端 `/m/inbox` | 从收到消息到处置完毕，不离开收件箱即可完成（重跑后新结果另起一条消息）；手机能看列表与详情并重跑 |

依赖关系：P1 是地基（P2/P3 的落地页都指向它）；P2 与 P3 可并行，但 P3 的「就地展开」需要 P2 的详情数据。

## 9. 取舍与风险

- **不新增 thread / conversation 表**：沿用 `08` 的决定，会话仍由 AI 对话侧承载，「回复」只是把引用行预填进输入框。收件箱不成为第二个对话系统。
- **历史链接兼容**：库里已有的 `link` 是 `/jobs?id=` 形态，不做数据回填，靠前端回退分支兜底；只在展示层区分「有运行可跳」与「只有消息可读」。
- **裁剪与留存的冲突**：从 200 条硬裁改为分级保留会放大库体积；上线前需给出上限取值，并纳入 `audit_retention` 一类的周期清理。
- **浮层降级的体验代价**：去掉「逐条处理」后，高频任务产生的消息需要用户主动进收件箱看；需用未读角标与「还有 N 条」补足可感知性。
- **`RunView` 抽离的回归面**：`/jobs` 页现存三个进入运行视图的入口（立即执行、执行记录「查看运行」、进页自动跟随 running）都要改为路由跳转，需逐条回归。
- **移动端**：全局提示条在窄屏仍 `display: none`，手机只靠底部导航角标与 `/m/inbox` 感知；运行证据页（`/runs/:id`）只在桌面提供，手机看不到完整流程图，只能看结论与就地重跑。

## 10. 待定项

| # | 问题 | 选项 | 倾向 |
|---|---|---|---|
| A1 | 收件箱是否提供「永久保留」 | ① 统一上限 ② 归档即永久 ③ 分级 + 兜底 | **已定：③**（未归档 200 条、归档 2000 条兜底，见 §5.3） |
| A2 | `/jobs?id=&run=` 过渡参数是否保留 | ① 直接切 `/runs/:id` ② 双入口并存一个版本 | **已定：①**（P1 直接切 `/runs/:id`，旧 `/jobs?id=` 链接仍能打开任务编辑态，不做参数兼容层） |
| A3 | 归档与删除是否分开 | ① 只有归档 ② 归档 + 彻底删除 | **已定：①**（P2 只做归档 + 取消归档，删除交给 200 条裁剪与审计导出） |
| A4 | 未读消息是否允许被裁剪 | ① 永不裁 ② 超过硬上限也裁 | ① 永不裁，超出时改成「折叠旧消息」而非删除 |
