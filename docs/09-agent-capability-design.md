# AI Agent 能力设计

> 面向：开发者 ｜ 状态：**现行**（v1：回收「研究/管家」功能化设计，回到能力层）
>
> 一句话：**agent 只有一种执行体、四类原语、一个出口；"持续做""主动做"是 prompt 的差别，不是功能。**

## 1. 一个执行体

```
触发（cron / 手动 / 事件）
  → 组装上下文：job 定义 + job.state + 最近动静
  → 模型带工具跑 N 轮，自己决定每步做什么
  → 产出：消息 / 文件 / 状态写回
```

所有 agent 行为都是**同一个循环**。"盯一件事""每天看看有什么可做""跑一次周报"是三种 prompt，不是三套代码、不是三种对象。

## 2. 四类原语

| 类别 | 原语 | 现状 |
|---|---|---|
| 感知 | `query_activity(scope, since, limit)`，`scope` 枚举 `files` / `tasks` / `jobs` / `chats` / `inbox` / `audit` | 有（只读、无审批、8KB 截断） |
| 计算 | `run_code`（docker 沙箱） | 有 |
| 写 | `write_file` / `notify_user` / `send_email` | 有 |
| 记忆 | `memories`：`kind` / `content` / `tags` / `pinned`，org+user 维度，全系统唯一一套 | 有：每轮注入 pinned（不参与关键词裁剪）+ 相关若干条（对话与任务同一份）；模型用 `remember` / `update_memory` / `recall` / `forget` 读写；对话结束后另有一次后台抽取 pass 自动 add/update/delete（`ai.chat.memory_extract`，默认开） |
| 调度状态 | `job_state`：`iteration` / `status` / `meta` | 有：执行前注入「第几轮 + 状态」；`update_state` 只改 status；`status=done/paused` 后 cron 与事件都不再推进（手动仍可跑） |

四类之外的东西都是功能，先说服再说。

## 3. 记忆分层：内容归文件，控制归 DB

**内容（语义记忆）放文件**，因为文件在这套系统里已经有沙箱、浏览器、RAG 索引与对话引用：

```
/memory/<job-slug>.md          主记忆：目标 / 已确认 / 已排除 / 下一步
/memory/<job-slug>/artifacts/  产物（脚本、数据）
```

- 模型用 `read_file` 读、`write_file` 追加（**只追加不重写**，超过 200 行压缩成 10 条结论）
- 人能直接打开看、直接改；改完下一轮就生效——**改文件 = 给 agent 下指令**
- RAG 自动索引，对话里能被检索与引用，跨任务可复用

**控制（调度正确性）留 DB**，`job_state` 只保留：

| 字段 | 用途 |
|---|---|
| `status` | active / paused / done，决定 cron 与事件是否推进 |
| `iteration` / `last_run_at` | 轮次与时间 |
| `meta.cursor` / `meta.quota` | 事件游标、配额计数 |

为什么不全放文件：`status`、游标、配额是**调度正确性**依赖的，交给模型写文件迟早写坏——写错一行要么永不停止，要么每轮重跑。

| 层 | 载体 | 谁写 |
|---|---|---|
| 单轮内 | 上下文窗口 | — |
| 跨轮（内容） | `/memory/*.md` | 模型 `write_file`，人也可改 |
| 跨轮（控制） | `job_state` | 模型只能改 `status`/`iteration`；`meta` 系统独占 |
| 跨会话 | RAG 检索 | 现成 |

## 4. 触发与出口

- **触发**：cron（有）、手动（有）、**事件**（有：`job.failed` / `task.overdue`，订阅写 `context_json.subscribe`，游标写 `job_state.meta.cursor`，与 cron 走同一条执行路径并同样受打扰预算约束）
- **出口**：站内信（有；**落点 = 任务的记忆文件**，点标题直接打开证据；条目上的「回复」写 `replied_at` 并打开对话面板、预填引用行，不自动发送）、对话（有）、邮件（有，显式开启）
- **不新增页面**：agent 说的话进入现有站内信与对话；状态显示在 job 详情里

## 5. 发散性从哪来

不是新功能，是三个条件同时成立：

1. **每轮由模型决定做什么**——系统只给工具与上下文，不给流程
2. **能看**——`query_activity` 让它在没人指定时也有素材
3. **能验证**——`run_code` 让结论有证据

约束写在 job 的 `context_json.policy` 里，由 **runner 强制**（已实现），不靠模型自觉：

```json
{"quota": {"perDay": 3, "quiet": ["23:00", "08:00"]},
 "actions": ["notify"],
 "observe": ["files", "tasks", "jobs", "chats"]}
```

- `quota.perDay`：今天最多跑几次；达到上限后 cron 触发整轮跳过（不写 `job_runs`、不发站内信、不烧 token）
- `quiet`：静默时段，支持跨天（`["23:00","08:00"]`）
- 手动「立即执行」不受上面两条限制——那是人当下的要求，不是打扰
- 默认只读；写操作必须在 `allow_write` 里

## 6. 三种使用姿势（全是 prompt 差异）

| 姿势 | prompt 差异 | 用 state |
|---|---|---|
| 一次性任务 | "做完这件事" | 否 |
| 持续任务 | "每轮只推进一步，结束前写回 state" | 是 |
| 观察型 | "读最近的动静，自己决定要不要说/做" | 是（记说过的、记配额） |

## 7. 设计约束（判据）

1. **工具优先**：能力 = 一个新工具；需要新表 / 新页面 / 新路由的，是功能，先证明现有入口覆盖不了
2. **入口不增**：状态进 job 详情，消息进站内信，禁止开第二个顶级入口
3. **语义不硬化**：不给 job 打 `research` / `concierge` 之类产品标签，只有"有没有 state"
4. **不代用户建任务**（决策记录 2026-12-08）：观察型任务由用户在 `/jobs` 点模板创建，列表顶部有引导卡；服务端**不在启动时预置**——「创建」这个动作本身就是授权，免掉它就等于替用户决定。曾被否决的两个替代方案：启动时幂等预置（会在未同意前消耗 token、删了会被重建）、预置但默认停用（仍属服务端越权建对象）

## 8. 现状对照

| 已有 | 说明 |
|---|---|
| 调度 + 触发分发 | `schedule_triggers` + `triggers` job，按 `target_type` 分发 |
| 执行 | `jobs`（pipeline / ai / tool / interface 归一化为 pipeline）+ `job_runs` |
| 沙箱 | `run_code`（docker，无网、只读根、cap-drop） |
| 投递 | 站内信 + 邮箱；`inbox_messages.replied_at` 支持接话 |
| 状态 | `job_state`（goal / state / best / iteration / status / meta） |
| 主动观察 | 观察型 job（模板创建）：给 agent **只一个** `query_activity` 工具，由它自己决定查什么（≤4 轮），值得说就输出正文，否则 `SKIP`（不投递）。服务端专用的 `interest_scan` 路径已删除——同一件事只保留一条实现 |
| 打扰预算 | `runAIJobOnce` 前置判定 `context_json.policy` 的 `quota.perDay` 与 `quiet`，命中即跳过；表单已提供两栏（每天上限 / 静默时段），无需新页面 |
| 空跑语义 | 输出首行为 `SKIP` / `NOOP` / `无需打扰` 时，**不投递**（不发站内信、不发邮件），但 `job_runs` 与审计照记（`noop: true`）；这样「没什么可说」不产生打扰 |
| 能力别名 | 任务定义可用 `files` / `web_search` / `sandbox` 三个别名，保存与执行时展开成具体工具：`files`→`read_file/write_file/search_files/list_dir`，`sandbox`→`run_code`（沙箱未启用则为空），`web_search`→所有 `mcp_*` 且含 `search` 的工具。换 MCP 服务或开关沙箱不必改任务 |
| 模板 | 新建任务表单的 `模板` 一排按钮：空白 / 观察型。观察型预填 `0 */2 * * *`、`tools: [recall, query_activity, remember, files, web_search, sandbox]`、记忆文件 `/memory/daily-observe.md`、预算 3 条/天、静默 23:00–08:00；除记忆文件外不写任何东西 |
| 引导 | `/jobs` 列表在「没有任何任务使用 `query_activity`」时显示一条引导卡，一键进入套好模板的新建表单（`?id=new&tpl=observe`）；可「暂时不用」永久忽略。只铺路，不预置任务 |
| 缺 | 无（`update_state` 只改状态；跨轮进展由 `remember` 承载，对话与任务共享同一套记忆） |

## 9. 已回收的「功能化」设计

| 删掉 | 原因 |
|---|---|
| `jobs.kind`（research / concierge） | 给用法贴产品标签 |
| `research_topics` 表 + 迁移 000017 回填 | 状态已并入 `job_state` |
| `/research` 页面、侧栏、活动栏图标、首页卡片、`/api/research*` | 违反"入口不增" |
| `get_research` / `update_research` / `create_research_job` | 换成通用状态，读由 runner 注入 |
| 兴趣扫描里"建研究任务"的分支 | 改为只发一条站内信，行动由人回复后决定 |
| 原型 `concierge-flows.html`（5 屏） | 五屏全部围绕已删除的对象 |

## 10. 下一步（按顺序）

1. ~~`query_activity`~~（已完成：五类 scope、`since` 支持 `24h`/`3d`，封顶 30 天；只回摘要、8KB 截断）
2. ~~打扰预算~~（已完成：`context_json.policy` + runner 门禁 + 表单两栏；手动执行不受限）
3. ~~观察型 job 的模板化创建~~（已完成：表单「模板」一排按钮 + 空跑 `SKIP` 不投递）
4. ~~事件触发~~（已完成：`job.failed` / `task.overdue` 两类，去重靠游标，逾期每天一次）
   - 后续可加的事件：文件变更（按 mtime 水位）、分享被访问、审批等待超时
5. ~~站内信「回复」落地~~（已完成：`POST /api/inbox/{id}/reply` 写 `replied_at` 并回 `prefill`；条目内「回复」按钮打开对话面板并预填，不发送）
