# 流水线基础原型组件设计方案

> 2026-12-12 定稿。牵引场景：字节 FORCE 大会期间 3 天推送（前两天只发本人，第三天会议结束后抄送 6 人）。
> 目标：把「判定 / 分路 / 平台能力复用 / 文件过程数据总线」沉淀为流水线内置能力，下周（12/14–12/18）解决。

---

## 1. 背景与问题

当前编排层 `when` 只有 `on_success` / `on_failure` / `always`（状态补偿语义），`needs` 只做拓扑分层同层并行（上限 4），都不读步骤输出内容 [2]（/workbench/02-functional-guide.md 第274行）；`send_email` 的 `cc` 是静态数组、每个地址要在 `allowWrite` 里 `email:` 静态预授权 [1]（/workbench/02-functional-guide.md 第219行）。因此「按日期判断 → 决定抄送名单」无法用一条 pipeline 声明式表达，只能拆成两条 job 由 cron 日期段分派，或退回 `ai` 类型让模型临场猜日期。

`definitionWarnings` 已警告「多个 `send_email` 步 subject/body 相同只有收件人不同 → 应合并为一步用 `cc`，否则 N 封独立邮件、N 条 `mail_logs`」[1]（/workbench/02-functional-guide.md 第375行），正是本场景想绕过又绕不过的反模式。

**地基其实铺了一半**：插值已支持 `{{ params.* }}` / `{{ run.* }}` / `{{ steps.*.output }}` [1]（第375行）；`{{run.date}}` 在 interface 示例中已实际使用 [3]（/workbench/06-schedule-executable-design.md 第108行）；步骤状态机已有 **`skipped`** [4]（/workbench/03-design.md 第379行）；`uses` 支持 `tool/<工具名>` / `api/<站内路径>` / `llm`，`tool/<name>` 由 `execPipelineTool` 复用内置工具 [4]（第379行）。缺的是**把判定结果接到步骤执行上的组件**，以及**文件路径的插值与过程数据规范**。

## 2. 现状能力盘点

| 已有能力 | 证据 |
|---|---|
| `uses` 复用内置工具 / 站内 api / llm 单步 | /workbench/02-functional-guide.md 第274行、/workbench/03-design.md 第379行 |
| 文件读写四件套：`list_dir`、`read_file`（offset/limit ≤12KB、`hasMore`/`nextOffset` 分段）、`write_file`（content ≤256KB、父目录逐级自动创建）、`search_files` | /workbench/02-functional-guide.md 第204行 |
| 联网查询：`llm` 步 `with.tools` 白名单 → `aiChatAgent` 非流式循环（组装 tools payload → 解析 tool_calls → `execPipelineTool` → `role:"tool"` 回灌，最多 `maxRounds` 轮默认 5） | /workbench/06-schedule-executable-design.md 第10行 |
| 插值只有 `{{ params.* }}` / `{{ run.* }}` / `{{ steps.*.output }}` 会替换；`{{日期}}` 这类不展开、原样交给模型 | /workbench/02-functional-guide.md 第375行 |
| `allowWrite` 显式列写类工具与非 GET api 步骤，否则该步失败；定时执行无人审批，创建/更新时做 Definition 级预检；拒绝 `tool/run_pipeline`、任务自修改工具、`api/ai/chat`、非 GET `api/jobs`、`api/pipeline/*`（**`write_file` 不在拒绝清单**） | /workbench/03-design.md 第393行、/workbench/prototype/index.html 第0行 |
| 写后自动索引：Indexable 24 类扩展名 · ≤2MiB · 非隐藏 → SHA-256 判重 → SplitChunks 800字+100字重叠 → Embedder → ReplaceFileIndex 事务 | /workbench/03-design.md 第270行 |
| `read_file` 直接读磁盘路径不依赖索引；索引只影响 `search_files` 混合检索能否命中 | /workbench/02-functional-guide.md 第66行 |
| 原型运行日志已有 `fetch_a`/`fetch_b` 两个 `tool/read_file` 并行 → `summary` llm 2 轮 → `tool/create_task` → `tool/notify_user` 完整链路 | /workbench/prototype/index.html 第0行 |
| 过程数据目录统一到 `/workbench/{jobs,pipelines,sessions,skills}`，RAG 与 `query_activity(files)` 跳过载荷子树、保留 `memory.md` 索引；`fsWriteUnder` 写入共用层、编排运行明细外置 `/runs/_pipeline/<runId>/steps.json` | /workbench/README.md 第124行 |
| 前端 `PipelineGraph` 已有受控 `selected` + `update:selected`，运行视图 `/runs/:id` 独立取 definition/steps，`?node=<stepId>` 可定位 | /workbench/10-inbox-design.md 第176行、/workbench/02-functional-guide.md 第310行 |

## 3. 组件总览（L0–L5）

| 层 | 组件 | 状态 |
|---|---|---|
| L0 运行上下文 | `run.date` / `run.time` / `run.weekday` / `run.id` / `run.jobId` / `run.triggeredAt` 字段字典固化 | 已有，需文档化 |
| L1 判定器 | `condition/eval`（P0 声明式谓词）、`condition/llm`（P1 结构化布尔） | 新增 |
| L2 分路器 | 步骤级 `if` → 复用既有 `skipped`；`gate/switch` 显式节点 P2 | 新增接线，`when` 保持补偿语义不变 |
| L3 能力总线 | 路径插值 + 沙箱 + per-run 命名空间 + 索引分级 + 保留策略 | 新增规范 |
| L4 结构化参数 | `transform/map`、`cc` 插值 + `email:` 白名单内子集校验 | 新增 |
| L5 原型组件 | `PipelineGraph` 菱形判定节点、true/false 连线标注、skipped 灰化虚线、文件节点显示落盘路径 | 新增前端 |

```mermaid
flowchart TD
    subgraph L0["L0 运行上下文 · 已有需固化"]
        RC["run.date / run.time / run.weekday<br/>run.id / run.jobId / run.triggeredAt"]
    end
    subgraph L1["L1 判定器 · 新增"]
        P1["condition/eval<br/>声明式谓词 · 确定性 · 无 LLM"]
        P2["condition/llm<br/>AI 布尔检验器 · {pass, reason}"]
    end
    subgraph L2["L2 分路器 · 新增接线"]
        IF["步骤级 if<br/>false → skipped（带 skipReason）"]
        GATE["gate/switch 显式节点（P2 可选）"]
    end
    subgraph L3["L3 能力总线 · 新增规范"]
        FS["tool/write_file · tool/read_file<br/>tool/search_files · llm with.tools=[exa]"]
        NS["路径插值 / 沙箱 / per-run 命名空间<br/>索引分级 / 保留策略"]
    end
    subgraph L4["L4 结构化参数"]
        MAP["transform/map · cc 插值<br/>email: 白名单内子集校验"]
    end
    RC --> P1 & P2 --> IF --> GATE
    IF --> FS --> NS --> MAP
```

## 4. 组件规范

### 4.1 `condition/eval`（P0）

纯内置求值器，不调模型、零成本、可写真值表单测。表达式支持 `eq / neq / in / gte / lte / and / or / not / contains / regex`，操作数来自 `{{ run.* }}` 与 `{{ steps.*.output }}`：

```json
{ "id": "is_final_day", "uses": "condition/eval",
  "with": { "expr": "{{ run.date }} eq '2026-12-18'" } }
```

产出固定 `{ "pass": true|false, "reason": "..." }`，落 `steps.is_final_day.pass`。**日期判断确定性**，不靠模型感知时间。

### 4.2 `condition/llm`（P1，AI 布尔检验器）

`with` 给 prompt，强制 `outputSchema: {pass: boolean, reason: string}`；模型输出经 schema 校验后才落 `steps.<id>.pass`，校验失败按步失败处理、可配 `retry`。关键：**结构化布尔落字段，不靠输出 "true"/"false" 文本再字符串匹配**。适用语义判断（如「报告里是否出现超预期发布」），不是日期。

### 4.3 步骤级 `if` + `skipped` 接线（P0）

设计决策：**`when` 保持纯补偿语义不变**，另加独立 `if` 字段，避免状态条件与数据条件在同一字段打架。

- `if: "{{ steps.is_final_day.pass }}"` → 求值 false 时该步状态迁移为 `skipped`，带 `skippedBy` / `skipReason`；**不执行但保留在 DAG 里**，SSE 推 skip 事件，运行视图可见「哪条路被关掉、为什么」[4]（/workbench/03-design.md 第379行）。
- `Layers()` 不改：拓扑分层照旧，执行层在层内对每步先求值 `if`，skipped 的不进入 running。对并发上限 4、SSE、终态归档近乎零冲击 [2]（/workbench/02-functional-guide.md 第317行）。
- `Validate` 新增 3 条：`if` 引用的步骤 id 必须在 `needs` 传递闭包内（禁止引用未来步骤）、表达式语法合法、条件引用不成环 [4]（/workbench/03-design.md 第370行）。
- `gate/switch` 显式节点（带 `branches`）更贴近「分路器」字面，但要动 Validate 与 Layers，放 P2。

### 4.4 `transform/map` 与 `cc` 白名单子集（P1 / P0 接线）

- 判定器/映射步产出结构化参数字典（`{pass, cc, subject}`），`send_email` 只管投递。
- `cc` 支持插值（如 `"{{ steps.route.cc }}"`）；**预授权仍是静态白名单，运行时只做「白名单内取子集」校验**：插值得出的任一地址不在 `email:` 集合内 → 该步失败并写明原因，不静默丢弃 [1]（第219行）。
- `definitionWarnings` 新增 3 类提示：`if` 引用未来步骤、`cc` 插值超出预授权、路径逃逸 [1]（第375行）。
- 于是**不需要两个 send_email 步**，正好消掉文档警告的反模式。

### 4.5 L3 文件过程数据总线（P0/P1）

`{{ steps.*.output }}` 是一次 run 内的**内存上下文**（单步日志 64KB 截断、编排结果限长），文件是**跨步骤、跨运行、跨任务的持久层**。补 5 条规范：

1. **路径插值 + per-run 命名空间**：`with.path` 支持 `{{ run.date }}` / `{{ run.id }}`，如 `/notes/force-2026/{{ run.date }}/collect.md`。同层并发上限 4、定时任务可能重叠触发，命名空间防互相覆盖 [2]（第317行）。
2. **路径沙箱**：复用 `api/<rel>` 已有沙箱规则（`..`、`://`、空白字符）与身份绑定，避免写逃逸 [3]（/workbench/06-schedule-executable-design.md 第108行）。
3. **索引分级（不隐藏目录）**：用户已确认**目录不需要隐藏**，过程数据一律用可见可读路径。沿用平台既有机制：过程数据目录统一到 `/workbench/{jobs,pipelines,sessions,skills}`，RAG 与 `query_activity(files)` 跳过载荷子树、保留 `memory.md` 索引 [3]（/workbench/README.md 第124行）；需要被 `search_files` 检索的成品显式落 `.md` 并配 `reindex_files` / `reindex_status` 观测 [1]（第219行）。**不引入 `indexable:false` 开关**。系统元数据（`/.agent/` 会话镜像与记忆）仍保持隐藏，由「显示隐藏文件」开关控制 [5]（/workbench/README.md 第122行）。
4. **读取上限与分片**：`read_file` 单次 ≤12KB 是硬约束，长产物要么约定分片（`hasMore`/`nextOffset` 分段续读），要么由下游 `search_files` 按语义取片段 [1]（第204行）。
5. **保留策略**：保留最近 N 次运行目录或到期清理，避免过程数据无限增长；沿用编排运行明细外置 `/runs/_pipeline/<runId>/steps.json` 的既有做法 [3]（/workbench/README.md 第124行）。

## 5. 牵引案例：FORCE 场景（一条 job，六步）

```mermaid
flowchart TD
    J["单条 job · cron 0 14 16-18 12 *<br/>每天 14:00 触发"] --> C["collect · llm with.tools=[exa]<br/>联网深度检索"]
    C --> W["persist · tool/write_file<br/>path /notes/force-2026/{{ run.date }}/collect.md<br/>content {{ steps.collect.output }}"]
    W --> CHK{"is_final_day · condition/eval<br/>{{ run.date }} eq '2026-12-18'"}
    CHK -->|"false（12/16、12/17）"| R1["route · cc = []"]
    CHK -->|"true（12/18）"| R2["route · cc = 6 位联系人"]
    R1 --> D["digest · llm with.tools=[read_file, search_files]<br/>读取三天累积落盘产物做收官总结"]
    R2 --> D
    D --> P["publish · tool/write_file<br/>写成品 .md（进索引）+ 可选 reindex_files"]
    P --> E["send_email · needs [digest, route]<br/>body {{ steps.digest.output }}<br/>cc {{ steps.route.cc }}"]
    E --> O1["📧 前两天：当日速报，只发本人"]
    E --> O2["📧 第三天：三天收官总结 + 6 人抄送"]
```

两个判断点都落在 `condition/eval` 确定性求值上；一条 job、无重复 send_email 步、无模型临场猜日期。第三天**不重新联网检索，而是读前两天落盘的中间产物做累积总结**，文件系统成为跨运行状态总线，判定/分路与能力复用两个维度合流。

**Definition 骨架**（`allowWrite` 需含 `write_file`、`send_email`、6 个 `email:<地址>`、非 GET api 步骤）：

```json
{
  "name": "FORCE 大会三日推送",
  "steps": [
    { "id": "collect", "uses": "llm", "with": { "tools": ["mcp_exa-websearch_web_search_exa"], "maxRounds": 5, "prompt": "..." } },
    { "id": "persist", "uses": "tool/write_file", "needs": ["collect"],
      "with": { "path": "/notes/force-2026/{{ run.date }}/collect.md", "content": "{{ steps.collect.output }}" } },
    { "id": "is_final_day", "uses": "condition/eval", "needs": ["persist"],
      "with": { "expr": "{{ run.date }} eq '2026-12-18'" } },
    { "id": "route", "uses": "transform/map", "needs": ["is_final_day"],
      "with": { "pass": "{{ steps.is_final_day.pass }}", "cc": ["...6 位..."] } },
    { "id": "digest", "uses": "llm", "needs": ["route"], "with": { "tools": ["read_file", "search_files"], "prompt": "..." } },
    { "id": "send", "uses": "tool/send_email", "needs": ["digest", "route"], "when": "on_success",
      "with": { "subject": "FORCE 大会追踪", "body": "{{ steps.digest.output }}", "cc": "{{ steps.route.cc }}" } }
  ]
}
```

## 6. 改动落点

| 层 | 文件 | 改动 |
|---|---|---|
| 后端 | `internal/pipeline/definition.go`（Validate）、`runner.go` / `step.go` | `if` 求值钩子、skipped 迁移带 reason、条件引用闭包校验、路径沙箱 |
| 后端 | 插值器 | 固化 `run.*` 字典（含 `run.date`），`with.path` 支持插值；现有 interface 已用 `{{run.date}}` [3]（第108行） |
| 后端 | 新增 3 个 `uses` | `condition/eval`、`condition/llm`、`transform/map`；`Layers()` 不动 |
| 后端 | `definitionWarnings` | 新增 `if` 引用未来步骤、`cc` 超预授权、路径逃逸 3 类提示 |
| 后端 | 文件总线 | per-run 命名空间、载荷子树跳过规则复用、保留策略 |
| 测试 | `runner_test.go` | 谓词真值表、skipped 分支、SSE skip 事件、条件环拒绝、路径沙箱、白名单子集 |
| 前端 | `PipelineGraph.vue` / `PipelineRunView.vue` | 菱形节点、分支标注、skipped 灰化虚线、文件节点显示落盘路径、Inspector 展示 reason；复用 `?node=<stepId>` [2]（第310行） |
| 文档 | `02-functional-guide.md` §9.1/§9.3、`03-design.md` §5.9/§6.1、`platform-improvement-suggestions.md` | 同步；改进建议文档已有 C 类优先级表与 B1「maxRounds 可配置（底座级）」先例、以及「重试换策略：pipeline 用 `when: on_failure` 补偿已能表达」印证 `when` 保持补偿语义 [5]（/workbench/platform-improvement-suggestions.md 第107行） |

## 7. 分期（12/14–12/18，恰逢 12/16–12/18 真实推送可做回归）

| 阶段 | 时间 | 交付 | 验收 |
|---|---|---|---|
| P0 | 周一~周二 | `run.*` 字典 + `if` + `condition/eval` + skipped 接线 + 路径插值/沙箱/命名空间 + Validate + 真值表单测 | FORCE 场景可用一条 job 声明式表达（确定性版） |
| P1 | 周三~周四 | `condition/llm` + `transform/map` + `cc` 白名单子集校验 + 索引分级与保留策略 | AI 判定布尔通过/拒绝、抄送按布尔变化；超白名单地址被拒 |
| P2 | 周五 | 前端原型组件 + 三份文档同步 + FORCE 场景端到端验收 | 前两天仅本人、第三天 6 人抄送；运行视图可见 skipped 分支与落盘路径 |

## 8. 待办拆分（7 条）

1. P0 `run.*` 字段固化 + 文档补全（周一，high）
2. P0 步骤级 `if` + `skipped` 状态接线（周一~周二，high）
3. P0 `condition/eval` 判定器 + Validate + 真值表单测（周二）
4. P0 文件总线规范：路径插值 / 沙箱 / per-run 命名空间 + 单测（周二，high）
5. P1 `condition/llm` + `transform/map` + `cc` 插值白名单子集校验（周三~周四）
6. P1 索引分级（载荷子树跳过，不隐藏目录）与过程数据保留策略（周四）
7. P2 PipelineGraph 菱形/branches/skipped/文件节点 + 文档同步 + FORCE 端到端验收（周五）

## 9. 已确认的决策

1. `when` 保持补偿语义，新增独立 `if` 字段。
2. 判定器顺序：先 `condition/eval`（确定性，够 FORCE 用），`condition/llm` 放 P1。
3. `cc` 插值 + `email:` 白名单内子集校验（超白名单即失败拒绝，不静默丢弃）。
4. `gate/switch` 显式分路节点放 P2 可选。
5. 索引分级沿用载荷子树跳过规则，**目录不隐藏**、不引入 `indexable:false`；业务过程数据用 `/notes/<场景>/<date>/` 可读路径，系统元数据仍隐藏。
