# STAGE12-0 Discovery：tools 体系现状调查

## 首屏摘要（面向人）

- **一句话结论**：现有工具链以 `aiTool` 注册表与 `aiChatAgentWith`/`execAITool` 为核心，能力可用；但元数据只有 `NeedApproval`，别名、权限判断、工具装配与白名单分散在多处，新增桌宠等功能需要重复手写，适合先做一次行为不变的工具规范化。
- **当前状态**：只读调查完成；**设计未批准、实施未授权**，本阶段尚无代码改动。
- **需要你做什么**：审阅现状与 Design 文档；无需其他操作。
- **关键要点**：
  1. 工具定义集中在 `aiTools` 与运行时合成工具（`pipelineTool`/`runJobTool`/`codeTool`/MCP），统一执行入口是 `execAITool`；
  2. `NeedApproval` 同时承担审批门禁、allowWrite 判定、日志级别三类语义；
  3. 工具获取有 `allTools` / `scheduledAgentTools` / `expandToolAliases` / 各功能自拼名单四条路径；
  4. 尚无“工具 Profile”概念，桌宠、邮件建议只能各自手写只读/检索白名单。
- **未决问题 / 风险**：规范化必须保持工具顺序、schema、别名展开结果与审批语义不变，避免影响现有对话/定时任务/流水线行为。

> 文档类型：`DISCOVERY`
> Deliverable ID：`DEL-053`（V3）
> Stage ID：`stage12-0` / Task ID：`TASK-001`
> 日期：2026-12-24

## 1. 调查范围

- 后端工具定义、注册、装配、别名展开、执行、审批、日志与审计、MCP 桥接。
- 调用方：AI 对话（`aichat.go`/`ai.go`）、定时任务与编排（`aijob_agent.go`/`pipeline.go`/`aijob_*.go`）、邮件 AI 建议（`mail_advice.go`）、后续桌宠感知与聊天。
- 只读；不改仓库代码与既有文档。

## 2. 事实清单（代码证据）

### 2.1 工具定义与执行

| 事实 | 证据 |
|---|---|
| `aiTool` 仅含 `Name/Desc/Params/NeedApproval/Exec` 五个字段，无分组、访问级别、能力标签、来源 | `internal/server/aitools.go:50-58` |
| 内置工具表 `aiTools` 含文件、任务、联系人、事件、任务计划、通知/邮件、索引、流水线与运行工具；`memory` 与 `activity` 工具也注册进 `aiTools` | `internal/server/aitools.go:60-540`、`:452`、`:455`；`internal/server/aimemory.go:58`、`:93`、`:131`、`:153`；`internal/server/aiactivity.go:46` |
| `NeedApproval: true` 标记在 `write_file`/`update_task`/`delete_task`/`create_job`/`update_job`/`delete_job`/`notify_user`/`send_email`/`reindex_files`/`run_pipeline`/`run_job`；`run_code` 也标记 `NeedApproval: true` | `internal/server/aitools.go:228`、`:255`、`:276`、`:340`、`:368`、`:381`、`:401`、`:430`、`:440`、`:516`、`:535`；`internal/server/aicode.go:120` |
| **无 `NeedApproval` 的写类工具例外**：`create_task`、`remember`、`update_memory`、`forget` 实际会写业务/记忆数据但均未标记 `NeedApproval`；`update_state`（任务作用域工具）也未标记且由 `scheduledAgentTools` 追加、不在 `allTools()` 中 | `internal/server/aitools.go:164-209`；`internal/server/aimemory.go:56-88`、`:91-126`、`:151-167`；`internal/server/aistate.go:104-122`；`internal/server/aijob_agent.go:274-277` |
| 统一执行 `execAITool`：查表 → 参数校验 → panic 兜底 → 执行 → 结果限长（16KB）→ 审计；日志级别按 `NeedApproval` 取 Debug/Info | `internal/server/aitools.go:638-685` |
| 工具 JSON payload 由 `aiToolsPayload(tools)` 生成；调用方直接传工具切片 | `internal/server/aitools.go:540-557` |

### 2.2 装配、别名与 MCP

| 事实 | 证据 |
|---|---|
| `allTools()` 顺序 = `aiTools` + `pipelineTool` + `runJobTool` + 条件 `codeTool` + `mcpTools` | `internal/server/aitools_mcp.go:38-47` |
| `aiToolByName` 线性查找 `allTools()` | `internal/server/aitools_mcp.go:49-58` |
| MCP 工具初始化 `initMCPTools` 将外部工具转为 `aiTool`，`NeedApproval` 由 `mcpToolNeedsApproval(readOnly, annotations)` 计算 | `internal/server/aitools_mcp.go:60-90` |
| 别名硬编码在 `aitool_alias.go`：`web_search` 靠 `mcp_` 前缀 + 名称含 `search` 子串识别；`files` 对应固定四工具；`sandbox` 对应 `run_code` | `internal/server/aitool_alias.go:15-60` |
| `expandToolAliases` 在解析定义/保存校验/运行时多处调用；`allowWriteAllows` 与 `hasToolAlias` 依赖它 | `internal/server/aitool_alias.go:25-79` |
| 定时任务工具装配 `scheduledAgentTools(names, rctx)` 按白名单从 `allTools` 过滤并追加 `updateStateTool`（任务作用域） | `internal/server/aijob_agent.go:262-278` |

### 2.3 调用方与权限语义分散

| 事实 | 证据 |
|---|---|
| AI 对话：`toolsOn` 时下发 `allTools()` 全部工具；工具调用经 `runToolWithApproval`，按 `tool.NeedApproval` 决定是否弹审批，`allowed` 会话放行后执行 | `internal/server/aichat.go:431-433`；`internal/server/ai.go:1189-1215` |
| 定时任务/流水线：`execPipelineTool` 检查 `tool.NeedApproval && !allowWriteAllows(def.AllowWrite, name)` 则报错；传入工具上下文设置 `jobAllowWrite` | `internal/server/pipeline.go:103-127` |
| 任务保存/执行前校验另行检查 `NeedApproval` 与 `allowWrite` | `internal/server/aijob_exec.go:104-120`；`internal/server/aijob_target.go:481-510` |
| 邮件 AI 建议：先受 `AIAdvice.UseWebSearch()` 配置门控，再 `expandToolAliases([web_search])` 并额外过滤 `mcp_` 前缀，禁掉站内工具 | `internal/server/mail_advice.go:83-105`；`internal/config/config.go:72-73` |
| `aiChatAgentWith` 要求白名单工具非空，否则报错；非流式工具循环与对话工具循环各有一套组装逻辑 | `internal/server/aijob_agent.go:153-160`、`:185-260` |
| 工具执行身份通过 `withToolContext(ctx, rctx.OrgID, rctx.UserID, ...)` 注入 `iris.Context`；对话走真实请求 context | `internal/server/pipeline.go:45-47`、`:104-127` |
| 对话/流水线/邮件建议/桌宠设计都是同一批工具的消费者，但白名单写法各不相同 | 上表；`DEL-049` V2 §3.5、§3.7 |

### 2.4 组合与编排现状（V2 补充）

| 事实 | 证据 |
|---|---|
| 编排步骤类型含 `tool/<name>`、`llm`（可选 `with.tools` 带工具循环）、`api/<path>`、`condition`、`transform`；`llm` 步无工具时走单次模型生成，有工具时走 `aiChatAgentWith` 工具循环 | `internal/pipeline/pipeline.go:19-40`；`internal/server/pipeline.go:138-200`、`:320-335` |
| 非流式 Agent 循环 `aiChatAgentWith` 同时服务定时任务与邮件建议；对话侧有独立流式工具循环与审批（`aichat.go`/`ai.go`），二者共享同一工具注册表与执行器 | `internal/server/aijob_agent.go:153-260`；`internal/server/aichat.go:431-433`；`internal/server/ai.go:1189-1215`；`internal/server/mail_advice.go:88-140` |
| 编排工具 `run_pipeline`、`run_job` 本身可被模型调用，存在“编排调用编排”的套娃形态 | `internal/server/aitools.go:462-540` |
| 定时任务对递归/自修改有显式黑名单：禁止 `tool/run_pipeline`、`tool/run_job`、`tool/create_job`、`tool/update_job`、`tool/delete_job`、`api/ai/chat` | `internal/server/aijob_target.go:52-60`、`:480-515` |
| 普通编排执行链未见统一的嵌套深度/循环调用保护常量 | `internal/server/pipeline.go`、`internal/server/aitools.go:462-540`（检索无 depth/cycle 守卫） |

### 2.5 其他关键事实（V3 审查后补充）

| 事实 | 证据 |
|---|---|
| `web_search` 别名匹配所有名称以 `mcp_` 开头且含 `search` 子串的工具，**不检查 Access/NeedApproval** | `internal/server/aitool_alias.go:57-63` |
| 现有测试直接向 `s.mcpTools` 注入无新元数据的 `aiTool{Name,Desc,...}`（不经 `initMCPTools`） | `internal/server/aitool_alias_test.go:14-16`、`:54`；`internal/server/mail_advice_test.go:77`、`:105-111`；`internal/server/aitools_mcp_test.go:29-34` |
| `mergeAllowWrite` 将 `llm` 步 `with.tools` 白名单并入该步静态 `allowWrite`；`allowWrite` 还包含非工具项 `api/<path>`（非 GET API 预授权）与 `email:<地址>`（跨收件人预授权），均由精确字符串匹配 | `internal/server/aijob_target.go:548-573`；`internal/server/aitools.go:2029-2100`、`:2148-2166` |
| 流水线 `Runner.Run` 对同层步骤并发启动 goroutine，共享同一个 `*pipeline.RunContext` | `internal/pipeline/pipeline.go:570`、`:623-636`、`:755` |
| `execRunPipeline` 每次调用生成新 `runID`；`pipeline.Definition.Name` 可为空；`runPipeline` 新建 `RunContext`，不继承调用方 grant/栈 | `internal/server/pipeline.go:300-311`、`:388-421`；`internal/pipeline/pipeline.go:37-41` |
| 当前 `aiToolByName` 只在 `allTools()` 中查找，未知名称返回 `nil`；`update_state` 不在 `allTools()` 中 | `internal/server/aitools_mcp.go:49-58`；`internal/server/aijob_agent.go:274-277` |

## 3. 缺口

1. **元数据不足**：无法直接查询“只读工具集合”“联网检索工具集合”“某分组工具集合”，只能硬编码名单或名称猜测。
2. **权限语义耦合**：`NeedApproval` 既是审批标记，又代表写类授权需求与日志分级来源；新增只读外部工具（MCP search）或执行类工具时易误判。
3. **装配入口分散**：`allTools`/`scheduledAgentTools`/别名展开/各功能自拼名单，没有统一的 Profile 解析器；新增功能（桌宠）必然再复制白名单逻辑。
4. **别名声明分散**：工具本身不声明能力，别名表与 MCP 命名规则耦合，难以稳定按能力选工具。
5. **缺少不变量保护**：没有测试明确保证“名字唯一、顺序稳定、只读 Profile 不含写/执行工具、写工具必须可授权”。
6. **基础/复合层次未建模（V2）**：`llm` 仅作为循环内部调用存在，未作为基础工具声明；`agent`（llm + 工具集，aichat 核心、定时任务 llm 步、邮件建议共用）与 `pipeline`（可嵌套基础工具与复合工具、同时是独立功能与 `run_pipeline` 工具）没有统一的复合工具描述、权限继承与递归保护模型。

## 4. 约束与未知项

- 约束：纯规范化/重构，**不改变**工具名称、JSON schema、执行逻辑、工具顺序、别名展开结果、审批交互与现有调用方行为；不新增工具；不改数据库；不动前端。
- 约束：不修改 `docs/` 既有文档；新产物放 `.project-execution/stages/2026-12-24_tools-normalization/`。
- 未知项：工具 Profile 的最终命名与边界（由 Design 定稿并评审）；MCP 只读搜索工具的识别是否需要配置化（本阶段可保留现有名称规则并显式标记能力）。

## 变更记录

- V2（2026-12-24）：按用户对“基础工具 / 复合工具 / pipeline 双重身份”的澄清补充 §2.4 组合与编排现状、缺口第 6 条；其余事实不变。
- V3（2026-12-24）：按独立设计审查 `DEL-056` 补充 §2.1 无审批写类工具例外、§2.3 邮件建议配置门控、§2.5 测试注入 MCP/非工具 allowWrite/并发 RunContext 等事实；更新版本为 V3。

