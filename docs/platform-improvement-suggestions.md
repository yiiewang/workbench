# Workbench 平台改进建议

> 2026-12-03 整理。A 来自实际踩坑，B 来自统一 LLM 底座分析。
> 全文已对照代码核对一遍，修法与落点行号以核对时的分支为准。
> A4 于 2026-12-07 补记并落地（编号复用：A1 修法里提到的「原 A4」是另一项，已并入 A1）。

---

## A. 基础能力缺失——实际踩坑

### A1. 没有「按 ID 取单条」的能力 🔴 最痛

**现象**：只想要某一个任务（如「A股开盘快报」）的 prompt，但 `list_jobs` 只能拉全量，每条都带完整 `target`（含 prompt 原文，见 `internal/server/aitools.go:832`）。排在前面的几条大任务就撑满 4KB，后面的任务被截断丢弃。

**根因**：后端只有全量列表，没有单条查询——`internal/server/routes.go:116` 起只有 `GET /jobs`、`PUT/DELETE /jobs/{id}`、`/jobs/{id}/run`、`/jobs/{id}/runs`，缺 `GET /jobs/{id}`。`list_jobs` 工具与 pipeline 里的 `api/jobs` 步骤共用这份全量 JSON，瓶颈完全一致。

> **补记（2026-12-03，落地后实测）**：`jobId` 上线后发现单条也可能超限——A 股任务的完整定义按 UTF-8 计 4-7 KB，
> 其中近一半是重复字段（`jobs.prompt` 是第一个 llm 步 prompt 的历史镜像，与 `target` 内同一段文本）。
> 因此 A1 的最终形态是**三档读取**：任务摘要 → `jobId` 给步骤骨架（`with` 只给字节数）→ `jobId + stepId` 给单步完整定义；
> 同时 `update_job` 支持 `stepId + prompt` 局部改，读不全也能安全改。单步自身仍超限时降级为骨架 + 字节数 + 下一步提示。

**修法（并含原 A4）**：
- `list_jobs` 增加可选 `jobId`：传了只返回那一条完整定义；不传只返回摘要（`id / name / cron / enabled / lastRunAt / lastStatus`），**不含 `target` 全文**。
- 新增 `GET /api/jobs/{id}`（归属规则同 `/jobs/{id}/runs`：全局任务所有人可读，私有任务仅归属人）。
- 分页不单独做：摘要列表已经足够小，单条查询解决「取一条」。真正需要全量的场景（前端任务页）走 HTTP 一次性拿，不受模型侧 4KB 限制。

**落点**：`internal/server/routes.go` 加 `api.Get("/jobs/{id}", auth, s.handleAIJobGet)`；`internal/server/ai.go` 加 `handleAIJobGet`（复用 `db.GetAIJobAny` + 归属校验）；`internal/server/aitools.go` `execListAIJobs` 分支。

### A2. `run_pipeline` 不回传步骤输出——workaround 全部卡死 🔴 最痛

**现象**：拿到被截断的任务列表后，尝试了三条 workaround，都卡在同一处：
1. pipeline 里跑 `api/jobs` → LLM 提取目标任务定义；
2. pipeline 里跑 `api/pipeline/runs/{id}` 取上一次 pipeline 的输出；
3. 再套一层 pipeline 取第二个 pipeline 的运行记录。

三条的失败原因相同：`run_pipeline` 每步只回 `status / error / durationMs`（`internal/server/pipeline.go:371`），**产出的文本不回传给调用方**。返回里的 `note` 说"完整步骤输出可用 `GET /api/pipeline/runs/{id}` 查询"，但那个查询自己也要通过 `run_pipeline` 或 `api/` 步骤跑，跑完同样拿不到输出——死循环。第 3 条只是第 2 条的复读，不构成独立证据。

**修法**：
- 返回增加 `output`：默认回传最后一个成功步骤的产出；
- 增加 `returnStep` 参数指定步骤 id，用于取中间步骤；
- 其余步骤仍只回摘要，避免一次全量返回又撞 4KB；`output` 超出剩余预算时按 rune 截断并置 `outputTruncated: true`，同时给出原始字节数。

**落点**：`internal/server/pipeline.go` `execRunPipeline` 的结果组装（`brief` 循环处）与工具 schema（`pipelineTool()` 的 `properties`）。

### A3. 工具输出超限只有硬报错，缺降级 🟡 次痛

**现象**：上限是 4KB（`internal/server/aitools.go:36` `const aiToolMaxResult = 4 * 1024`，这是刻意从 32KB 降下来的，理由见 CHANGELOG：超限原文模型用不上还占上下文）。超限时返回 `{error, bytes, truncated: 前 4KB 原文}`（`aitools.go:538-543`），已经给了前缀，但**不告诉调用方丢了多少条 / 一共多少**，模型只能盲目重查。

**修法（不提高上限）**：
- 结果是「map 里一个大数组」时：超限返回该数组的前 N 条 + `truncated: true` + `total: 原条数` + `returned: N`，模型据此收窄查询或分页；
- 其余形状：保留现有的错误 + 前缀，补上 `bytes` 与 `remain`（未返回的字节数）。

**落点**：`internal/server/aitools.go` `execAITool` 的超限分支，抽成独立函数单独测试。

### A4. Todo 不支持重复/循环提醒 🟢 已落地

**现象**：非农数据每月第一个周五发布，需要「提前一周」与「提前一天」两条循环提醒。`repeat_rule`（`000011_task_repeat`）只做视图展开：日历能预览未来实例，但不生成真实任务行——未来周期没有到点提醒，也不能逐条完成/跳过/编辑，只能每月手动重建或用定时任务绕。

**根因**：数据模型只有规则列 `repeat_rule`，没有实例链（`parent_task_id`）与生成逻辑；规则本身也缺 `byDay` 序数（「第一个周五」）和 `count`。定时任务虽然支持 cron，但产出是「执行一次」，拿不到 Todo 的进度追踪、手动完成、内容编辑。

**修法（已落地）**：
- `000014_task_parent` 给 `tasks` 加 `parent_task_id`（空 = 一次性/系列首条）；`RepeatRule` 补 `byDay: [{weekday, ordinal}]` 与 `count`，`until` 即结束日期
- 完成（`status` 非 done → done）或 `POST /api/tasks/{id}/skip` 时，在 `UpdateTask` / `SkipTask` 的同一事务内生成下一条真实任务：`parent_task_id` 指向系列首条，`status=todo`，`scheduled/due` 按规则推进并保留跨度，时刻/提醒/标签/关联文件继承；`until`/`count` 到点即停
- `monthly + byDay` 支持「第 N 个 / 最后一个星期 X」，并保留实例相对锚点的日差——「非农提前一周」= 第一个周五 - 7 天，实例按 11-27 → 12-25 → 01-29 推进；`ordinal=5` 遇短月跳过该周期，按日期推进遇短月夹到月末
- 日历仍按规则展开虚拟实例做预览，前端按 `parent_task_id` 去重（同系列同日期以真实实例为准）
- 编辑弹窗补「第 N 个 + 星期 X」与「次数 / 结束日期」，操作区补「跳过本次」；AI `create_task` / `update_task` 支持 `repeat`

**落点**：`internal/db/task_repeat.go`（推算 / 生成 / `SkipTask`）、`internal/db/tasks.go`（完成跃迁触发）、`internal/db/db.go`（模型）、`internal/server/server.go` + `routes.go`（skip 接口）、`internal/server/aitools.go`（repeat 参数）、`frontend/src/lib/repeat.ts`、`frontend/src/composables/todo/calendar.ts`、`frontend/src/views/TodoView.vue`

**验证**：`TestNextRepeatDate`（含非农 -7 天、最后一个周五、短月夹取）、`TestTasks_RepeatInstanceOnComplete`（连续两代 + count 用尽）、`TestTasks_RepeatUntilStops`、`TestTasks_SkipTaskGeneratesNext`、`TestExecCreateTaskWithRepeat`；`go test -tags sqlite_fts5 ./internal/db ./internal/server`、`vue-tsc --noEmit`、`vite build` 通过。非农场景两条任务（`scheduled` 取锚点前 7 天 / 前 1 天，同一 `byDay`）各自成链，完成即自动生成下月对应日期的提醒。

---

## B. 统一 LLM 底座增强

> **核心洞察**：pipeline 的 llm 步骤与对话窗口的 chat llm 共用同一套底层引擎（`aiChatRound` / `aiChatCompletionStream` / `streamAIReader`）。增强底座能力 = pipeline 步骤和交互对话**同时受益**。v2.10 已把后台模型调用统一改流式，两边共享 `parseAIDataLine`，进一步印证了"同一底座"。

### B1. `maxRounds` 可配置 🟡 中痛

**现状**：`internal/server/ai.go:579` `const aiMaxToolRounds = 5`，被两处 Agent 循环共用——pipeline/定时任务的 `aiChatAgent`（`aijob_agent.go:147`）和对话的 `buildAIChatPayload`（`aichat.go:316`）。复杂研究任务在对话窗口里同样被 5 轮卡住。

**修法**：常量保留为默认值，新增上限与归一化函数，两条链路各自透传：
- pipeline llm 步：`with.maxRounds`；
- chat：请求体 `maxRounds` 字段（前端后续可暴露为「深度研究」开关，后端先支持）。

**落点**：`internal/server/ai.go`（默认值/归一化）、`aijob_agent.go`、`aichat.go`、`pipeline.go`（读 `args["maxRounds"]`）。

### B2. `reasoning` 自省模式 🟡 中痛

**现状**：pipeline llm 步不带 `tools` 时是单轮一问一答（`execPipelineLLM` 的 `aiChatOnce` 分支），复杂写作没有"想完再想"的机会。

**修法**：底座加 `aiChatRefine`：第 1 轮出初稿，之后每轮以上一稿为输入做「审阅并直接输出改进后的完整版本」，共 `maxRounds` 轮，返回末稿与各轮产出。pipeline 侧由 `with.reasoning: true` 启用（默认 3 轮）。

**落点**：`internal/server/ai.go`（新函数）+ `internal/server/pipeline.go` `execPipelineLLM` 的无工具分支。

> 对话侧暂不启用：草稿与修订稿连续推给前端会表现为答案被重写一遍，需要前端先支持分段展示。底座函数就位后前端就绪即可接。

### B3. 明确不做的两项

- **prompt 动态构建**：`{{ steps.<id>.output }}` + 多步组合已覆盖绝大多数场景（前一步生成 prompt，后一步使用），单独做模板表达式收益低。
- **重试换策略**：pipeline 用 `when: on_failure` 补偿、对话用「重新生成」，已能表达；底座加"重试时追加反思 prompt"属于锦上添花。

---

## C. 优先级

| # | 改进项 | 价值 | 改动量 | 优先级 | 受益面 |
|---|---|---|---|---|---|
| A1 | 单条查询：`GET /api/jobs/{id}` + `list_jobs` 摘要/`jobId` | 极高 | 小 | 🔴 P0 | 所有消费方 |
| A2 | `run_pipeline` 回传 `output` / `returnStep` | 极高 | 中 | 🔴 P0 | pipeline 调用方 |
| A3 | 工具输出超限降级（数组切片 + total） | 高 | 小 | 🟡 P1 | 所有工具 |
| A4 | 重复任务实例生成（byDay/count + 完成/跳过生成下一条） | 高 | 中 | 🟢 已完成 | Todo 用户、AI 建任务 |
| B1 | `maxRounds` 可配置（底座级） | 高 | 小 | 🟡 P1 | pipeline + chat |
| B2 | `reasoning` 自省模式（底座级） | 中 | 中 | 🟡 P2 | pipeline（chat 待前端） |

### 一句话总结

> A1 + A2 修好就打破了「想改 prompt 却拿不到 prompt」的死循环；A3 让超限从"报错"变成"可控降级"；B1/B2 在底座加参数，pipeline 与对话不必各改一遍。
