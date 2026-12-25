# STAGE12-0 独立设计审查报告（12-0b 第 4 轮复审）：复合嵌套保护（DEL-067）

## 首屏摘要（面向人）

- **一句话结论**：**12-0b 结论：PASS**。Design V7 用 `toolStepGrant(def)` 与 `llmStepGrant(def, step)` 做作用域分离，已完整关闭第 3 轮阻断项 **B-02**（`llm` 步 `with.tools` 泄漏到同定义 `tool/`/`api/` 步骤），同时保持第 2 轮 **B-01** 关闭（scheduled / `/api/pipeline/run` / chat 审批 `run_pipeline`/`run_job` 的 `with.tools` 预授权保留）；前序 F-10/F-11/F-12/F-13 维持关闭；**未发现新的 BLOCKING 项**。存在若干 NON-BLOCKING 文档/测试精度与实施注意事项（见后文 N4-01~N4-09）。
- **当前状态**：静态设计审查完成；**未运行任何测试、构建或 lint**；未修改任何源码、测试、配置、被审查文档或既有报告；唯一写入为本报告。
- **需要你做什么**：可将 12-0b 设计 V7 / 测试计划 V6 提交用户决定是否批准设计并另行授权实施。批准/授权前建议顺手澄清非阻断项（尤其 N4-01 `/api/pipeline/run` 用例措辞、N4-03 `run_job` 根/嵌套模式透传、N4-05 GET api 交集口径、N4-07 `mail_advice` 非只读 MCP search 行为收紧的显式声明、N4-09 文档版本同步）。
- **关键要点**：
  1. **B-02 关闭**：`toolStepGrant(def)` 仅取 `expanded(def.AllowWrite 工具项/别名)` 与 `nonToolEntries(def.AllowWrite)`，用于该定义 `tool/`/`api/` 步骤；`llmStepGrant(def, step)` 仅用于该 `llm` 步 agent，取 `expanded(def.AllowWrite ∪ step.with.tools)` 与同一 `nonToolEntries`（Design `:286-295`）。根模式四类入口（scheduled 根、`/api/pipeline/run` 根、chat 批准 `run_pipeline`、chat 批准 `run_job`）全部按定义自身作用域取上述两个 helper（`:299-306`），嵌套子复合每一步再与父 grant 取交集（`:308-311`），`with.tools` 不再进入 `tool/` 步骤授权，也不会借嵌套提权。
  2. **B-01 仍关闭**：四类根模式入口的 `llm` 步使用 `llmStepGrant(def, step)` 保留 `mergeAllowWrite(def.AllowWrite, step.with.tools)` 语义（`:292-294`、`:302-305`）；与当前源码 `execPipelineLLM`→`aiChatAgent`→`aiChatAgentWith` `stepDef.AllowWrite = mergeAllowWrite(opt.AllowWrite, opt.ToolNames)`（`pipeline.go:193`、`aijob_agent.go:142-150`、`aijob_agent.go:164`）一致。
  3. **与源码兼容**：`toolStepGrant` 对 `tool/` 步骤的授权等价现状 `execPipelineTool` 按 `def.AllowWrite` 判定（`pipeline.go:110`）；`run_job` 根明确使用“目标任务归一化后的 `jobDef`”（`aijob_target.go:137-156`，`def.AllowWrite = job.AllowWrite`）；`/api/pipeline/run` 根与 chat 审批一次性的执行行为与现状 `handlePipelineRun`/`execRunPipeline` 一致（`pipeline_http.go:64-91`、`pipeline.go:388-421`）。多 `llm` 步各自独立 helper，步骤 ID 由 `Definition.Validate` 保证唯一（`internal/pipeline/pipeline.go:85-93`），同名定义由 `sha1(json)` 指纹区分（Design `:278`）。
  4. **12-0a 未被改动**：`git diff` 确认 V7/V6 仅改动 Design 文首版本行、§4.3、§6 12-0b 条目、变更记录，以及 Test Plan 文首版本行、TR-B01、变更记录；12-0a 实质内容（§3、A 组）未变，维持 `BASELINE-STAGE12-0A-V1` 结论。
  5. **非阻断残留**：DEL-066 的 N-01~N-07 中 N-03/N-04 已关闭，N-01/N-02/N-05/N-06/N-07 仍有轻微表述/覆盖/版本残留；另发现 `run_job` 根/嵌套透传表述、scheduled 嵌套用例可达性、GET api 交集口径、`mail_advice` 非只读 MCP search 行为收紧与“单层不变”措辞冲突、12-0b `toolGrant` 结构兼容性等非阻断事项。

---

## 元数据

- **Deliverable ID**：`DEL-067`
- **Stage ID**：`stage12-0`
- **Task ID**：`TASK-002`（12-0b）
- **日期**：2026-12-24
- **审查类型**：`DESIGN_REVIEW`（12-0b 复合嵌套保护设计第 4 轮复审）
- **审查结论**：12-0b `PASS`（无 BLOCKING；9 项 NON-BLOCKING）
- **Reviewer 独立性声明**：本报告由独立子 Agent Reviewer 创建；**未参与本阶段 Discovery/Design/Test Plan 的编写、修订、实施或测试**；仅作只读核对并写入本报告文件，未修改任何源码、测试、配置、被审查文档或既有审查报告。

## 审查对象版本与路径

- Manifest：`/data/workspace/workbench/.project-execution/stages/2026-12-24_tools-normalization/MANIFEST.md`（V9）
- Design：`/data/workspace/workbench/.project-execution/stages/2026-12-24_tools-normalization/design/STAGE12-0_DESIGN_TOOLS_NORMALIZATION.md`（`DEL-054` V7，重点 §4.3、§4.1/§4.2、§6 12-0b）
- Test Plan：`/data/workspace/workbench/.project-execution/stages/2026-12-24_tools-normalization/test-plans/STAGE12-0_TEST_PLAN_TOOLS_NORMALIZATION.md`（`DEL-055` V6，重点 B 组 / TR-B01）
- 上一轮审查（第 3 轮）：`/data/workspace/workbench/.project-execution/stages/2026-12-24_tools-normalization/review-reports/STAGE12-0_DESIGN_REVIEW_12_0B_NESTING_ROUND3.md`（`DEL-066` V1，B-01 关闭、B-02 阻断、7 项非阻断）
- 前序审查（第 2 轮）：`/data/workspace/workbench/.project-execution/stages/2026-12-24_tools-normalization/review-reports/STAGE12-0_DESIGN_REVIEW_TOOLS_NORMALIZATION_ROUND2.md`（`DEL-057` V1，12-0a PASS / 12-0b FAIL B-01）
- 第 1 轮审查：`/data/workspace/workbench/.project-execution/stages/2026-12-24_tools-normalization/review-reports/STAGE12-0_DESIGN_REVIEW_TOOLS_NORMALIZATION.md`（`DEL-056` V1，F-10~F-13 等）
- 证据源码（只读）：`/data/workspace/workbench`（HEAD `0d12f06`，12-0a 已实施基线）
  - `internal/server/pipeline.go`、`pipeline_http.go`、`aijob_agent.go`、`aijob_target.go`、`aijob_exec.go`、`aijob_trigger.go`、`ai.go`、`aitools.go`、`tool_registry.go`、`aitool_alias.go`、`mail_advice.go`、`internal/pipeline/pipeline.go`、`internal/server/tool_registry_test.go`

## 方法与限制

### 方法

1. 用 `git status` / `git diff` 核对当前工作区相对 HEAD `0d12f06` 的文档改动范围，确认 Design V7 与 Test Plan V6 仅修改 12-0b 相关章节、未改 12-0a 实质内容。
2. 逐条核对 `DEL-066` 的 B-02 原问题描述、建议方向与 V7/V6 的修订内容，验证 `toolStepGrant`/`llmStepGrant` 作用域分离是否覆盖全部入口（scheduled 根、`/api/pipeline/run` 根、chat 审批 `run_pipeline`/`run_job`、嵌套子复合、`pet`/`mail_advice`）以及多步/多 `llm` 步/同名定义场景。
3. 对照当前源码（路径+行号）验证作用域 helper、嵌套交集、根模式入口、`run_job` 目标归一化、`execRunPipeline`/`handlePipelineRun`、`mergeAllowWrite`、`resolveAPIRequest`/`emailRecipientAllowed`、`runToolWithApproval` 审批/记住路径、并行 `RunContext` 的兼容性与可实现性。
4. 复核 `DEL-057` B-01、F-10~F-13 与 `DEL-066` 的 7 项非阻断（N-01~N-07）的关闭/残留情况，并区分 `BLOCKING` 与 `NON-BLOCKING`。

### 限制

- **未运行任何测试、构建或 lint 命令**；仅做只读检索、源码阅读与 `git diff`/`git status` 核对，不伪造任何执行结果。
- 未修改被审查文档、源码、配置、测试或既有报告；唯一写入文件为本报告。
- 12-0a 已验收/基线冻结，本报告只确认 V7/V6 未改动其 12-0a 实质内容，不重开 12-0a 结论；12-0b 仍为未批准、未实施设计。
- 本审查为静态设计审查，不验证实际实现代码（12-0b 尚未实施）。

---

## B-02 / B-01 与前序问题核对

### B-02（`DEL-066`）关闭核对

| 核对点 | 结论 | 证据（V7/V6 与源码对照） |
|---|---|---|
| 作用域 helper 定义 | 已明确、与现状一致 | Design §4.3 `:286-295`：`toolStepGrant(def)` 的 `AllowTools = expanded(def.AllowWrite 工具项/别名)`、`AllowEntries = nonToolEntries(def.AllowWrite)`，**不含**任何 `llm` 步 `with.tools`；`llmStepGrant(def, step)` 的 `AllowTools = expanded(def.AllowWrite 工具项 ∪ step.with.tools 工具名)`、`AllowEntries = nonToolEntries(def.AllowWrite)`，**仅用于该 llm 步 agent**。对照源码：`execPipelineTool` 对 `tool/<name>` 步骤按 `def.AllowWrite` 授权（`pipeline.go:104-112`，`:110`）；`llm` 步 `with.tools` 仅通过 `mergeAllowWrite(opt.AllowWrite, opt.ToolNames)` 进入**该 llm 步**的 `stepDef.AllowWrite`（`aijob_agent.go:142-150`、`:164`），校验侧同样只在 `llm` 步内合并（`aijob_target.go:476-495`）；`mergeAllowWrite` 注释明确为“该步作用域”（`aijob_target.go:548-558`）。 |
| 同定义 `llm` 步 `with.tools` 不得放行 `tool/<name>` | 已覆盖并给出负向断言 | Design `:295` 明确 `allowWrite=[]`、`llm with.tools=["write_file"]` 时该 `llm` 步 agent 可调用 `write_file`，同定义 `tool/write_file` 步骤仍被拒；Test Plan TR-B01 `:115-118` 给出 `llmStepGrant` 含 `write_file` Allow、`toolStepGrant` 为空 → `tool/write_file` Deny，并断言 `def.AllowWrite=["files","api/tasks","email:a@x.com"]` 时 `toolStepGrant` 不含 `with.tools` 工具。 |
| scheduled 任务根 | 已按定义自身作用域授权 | Design `:302`：`tool/api` 步骤用 `toolStepGrant(jobDef)`，`llm` 步用 `llmStepGrant(jobDef, step)`；`jobDef` 由 `buildAIJobDefinition` 归一化并设 `def.AllowWrite = job.AllowWrite`（`aijob_target.go:137-156`，`:153-155`），与 `execAIJob` 校验/执行链路一致（`aijob_exec.go:76-90`）。 |
| `/api/pipeline/run` 根 | 已按定义自身作用域授权，修复 B-01 且不泄漏 `with.tools` | Design `:303`：根模式执行 `def`，`tool/api` 用 `toolStepGrant(def)`、`llm` 用 `llmStepGrant(def, step)`；对应源码 `handlePipelineRun` 直接 `s.runPipeline`（`pipeline_http.go:64-91`，`:82`）与 `execRunPipeline`（`pipeline.go:388-421`，`:421`）；当前 `tool` 步按 `def.AllowWrite`（`pipeline.go:110`）、`llm` 步按 `mergeAllowWrite`（`pipeline.go:193`→`aijob_agent.go:164`）与 V7 两 helper 等义。 |
| chat 审批 `run_pipeline` | 覆盖（根模式 + 嵌套 ceiling） | Design `:304`、`:313`：批准后以根模式执行 `args` 中 `def`，`tool/api` 用 `toolStepGrant(def)`、`llm` 用 `llmStepGrant(def, step)`；从定义内部再嵌套调复合工具时按当前步 grant 交集（`:308-311`）。TR-B01 `:120` 覆盖批准后 llm 步 Allow、同定义 `tool/write_file` Deny、再嵌套 `notify_user` Deny、拒绝/超时不执行。 |
| chat 审批 `run_job` | 覆盖（归一化 jobDef） | Design `:305`：根模式执行 `run_job` 目标任务归一化后的 `jobDef`，同上 helper；对照源码 `execRunJob`（`aitools.go:1600-1613`）→ `RunJobNow`（`aijob_trigger.go:54-74`）→ `runAIJobOnce`→`execAIJob`（`aijob_exec.go:35-99`），`buildAIJobDefinition` 以 `job.AllowWrite` 覆盖 Definition 自带 `allowWrite`（`aijob_target.go:153-155`）。 |
| 嵌套子复合每一步与父 grant 取交集 | 已覆盖且不可提权 | Design `:308-311`：子 `tool/api` 步骤 `AllowTools = G.AllowTools ∩ toolStepGrant(childDef).AllowTools`、`AllowEntries = G.AllowEntries ∩ ...`；子 `llm` 步 `G.AllowTools ∩ llmStepGrant(childDef, step).AllowTools`、entries 同理；子级再嵌套沿用当前步 grant。TR-B01 `:119-120` 覆盖父含/不含对应工具与 `api/`/`email:` 非工具项。 |
| `pet`/`mail_advice` | 明确无复合入口 | Design `:306`、`:314`：`pet`/`mail_advice` 自身步骤 grant 为空集、`AllowApproval=false`，Profile 不允许 execute，无法调用 `run_pipeline`/`run_job`；其内部写工具被拒（行为收紧口径见 N4-07）。 |
| 多 `llm` 步 / 同名步骤 | 无交叉泄漏/无歧义 | `llmStepGrant(def, step)` 按单个 `llm` 步派生，不合并其它 `llm` 步 `with.tools`（Design `:292-294`）；`Definition.Validate` 要求步骤 ID 唯一（`internal/pipeline/pipeline.go:85-93`），同名/内容相同定义按 `sha1(json.Marshal(def))` 指纹判循环（Design `:278`；TR-B02 `:129-130`）。 |
| **B-02 结论** | **关闭** | 原失败场景（`allowWrite=[]` + `llm with.tools=["write_file"]` + 同定义 `tool/write_file`）在四类根模式入口与嵌套路径下均按 `toolStepGrant` 拒绝，`with.tools` 只进入对应 `llm` 步 agent；与 `mergeAllowWrite` 步作用域语义及源码一致。 |

### B-01（`DEL-057`）与 F-10~F-13 复核

| 编号 | 第 3 轮状态 | 第 4 轮结论 | 证据 |
|---|---|---|---|
| B-01（`DEL-057`，`with.tools` 在 chat 审批/API 根被交集误拒） | 第 3 轮已关闭 | **仍关闭** | V7 四类根模式入口的 `llm` 步全部使用 `llmStepGrant(def, step)`（Design `:302-305`），含 `expanded(def.AllowWrite ∪ step.with.tools)`（`:292-294`），等价当前 `mergeAllowWrite` 每步预授权（`aijob_agent.go:164`、`aijob_target.go:483-495`）；TR-B01 `:119-122` 覆盖 scheduled 根、chat 审批 `run_pipeline`、chat 审批 `run_job`、`/api/pipeline/run` 根。 |
| F-10（共享 `RunContext` 并发栈） | 关闭 | **仍关闭** | V7 未改 §4.1 `:271-272`：禁止把 `Stack/Depth` 存进共享 `pipeline.RunContext`，grant 以不可变值经 `context.Context`/`ictx.Values()` 传播，并行步骤各自复制子切片；源码 `RunContext`（`internal/pipeline/pipeline.go:311-327`）与同层并行 goroutine（`:620-689`，`:636`）确实共享同一指针，规避方向正确；TR-B03 `:133-135` 保留 `-race` 与字段检查。 |
| F-11（复合身份/深度/桥接） | 关闭 | **仍关闭** | V7 未改 §4.2 `:276-282`：根 `agent:chat`/`job:<jobID>` 等、`pipeline:<sha1>`/`job:<jobID>`/`agent:<...>:<stepID>` 身份、Depth 0→4 允许/5 拒绝与错误文案、桥接清单（`:315-322`，补齐 `pipeline_http.go`、`aijob_trigger.go`/`aijob_exec.go`/`aijob_target.go`）保持完整；TR-B02 `:127-131` 覆盖真实入口/自递归/指纹/深度/黑名单。（透传细节见 N4-03。） |
| F-12（交集与 `mergeAllowWrite`/审批流冲突） | 第 3 轮原路径关闭、新开 B-02 | **关闭** | 根模式按定义自身作用域（`toolStepGrant`/`llmStepGrant`），嵌套取交集（Design `:308-311`），`llmStepGrant` 保留 `mergeAllowWrite` 语义（`:292-294`）；不再把 `with.tools` 扩散到 `tool/` 步骤（B-02），也不在 chat/API 根误拒 `with.tools` 写工具（B-01）。 |
| F-13（`api/`/`email:` 非工具条目交集） | 关闭 | **仍关闭** | Design `:291`、`:294` 定义 `AllowEntries = nonToolEntries(def.AllowWrite)`，`:308-312` 明确子步骤 `AllowEntries` 精确字符串交集并重建 `jobAllowWrite`；源码读取点：`resolveAPIRequest`（`aijob_target.go:562-574`）、`jobAllowWrite` 注入（`pipeline.go:127`）、`sendEmail` 读取 `jobAllowWrite`（`aitools.go:2049-2058`）、`emailRecipientAllowed`（`aitools.go:2158`）；TR-B01 `:123-124` 覆盖父/子 `api/tasks`、`email:a@x.com` 放行/拒绝及 `llm` 步 entries 公式。（GET api 口径见 N4-05。） |

### `DEL-066` 的 7 项非阻断处理情况

| 编号 | 第 3 轮问题 | 第 4 轮状态 | 证据 |
|---|---|---|---|
| N-01 | TR-B01 `run_job` 断言不够具体 | **部分改善，仍非阻断** | V6 `:121` 已明确“根模式执行”“`llm` 步 `with.tools` 写工具 Allow”“`tool/write_file` 未在 `jobDef.AllowWrite` 声明则 Deny”“嵌套取交集”，但仍缺具体 `job.AllowWrite`/步骤输入与期望值，无法直接落为单测断言（见 N4-02）。 |
| N-02 | `/api/pipeline/run` 用例措辞自相矛盾 | **未完全关闭，仍非阻断** | V6 `:122` 仍写“`def.AllowWrite` 外的 `tool/`/`llm` 写工具均 Deny”，与同句前面“`with.tools=["write_file"]` → 该 `llm` 步写工具 Allow”字面冲突（`with.tools` 中的工具本就不在 `def.AllowWrite`）；见 N4-01。 |
| N-03 | `llm` 步 `AllowEntries` 未公式化 | **关闭** | Design `:292-294` 明确 `llmStepGrant` 的 `AllowEntries = nonToolEntries(def.AllowWrite)`；`:310` 明确嵌套 `child llm step agent` 的 `AllowEntries = G.AllowEntries ∩ llmStepGrant(childDef, step).AllowEntries`；TR-B01 `:124` 同步断言。 |
| N-04 | 错误文案适用边界不清 | **关闭** | Design `:323` 统一工具授权拒绝沿用 12-0a 文案 `write tool %q must be listed in allowWrite`，仅在循环/深度新增固定文案；不再保留旧 `parent grant denies tool "..."`；TR-B01 `:125` 同步。 |
| N-05 | `run_job` 桥接清单不完整/路径错误 | **部分改善，仍非阻断** | Design `:320-321` 补入 `pipeline_http.go`、`aijob_trigger.go`/`aijob_exec.go`/`aijob_target.go`，并提及 `execRunPipeline`/`execRunJob` 根模式与普通 agent 读取当前 grant 作为 ceiling；但 `execRunJob` 实际位于 `aitools.go:1600` 却列在 `aijob_*` 行句，且未明确 `RunJobNow`/`execAIJob` 如何区分“根模式”与“嵌套 ceiling”（见 N4-03）。 |
| N-06 | remembered 审批路径与 `with.tools` 解析边界 | **未处理，仍非阻断** | TR-B01 `:120` 仅覆盖“用户拒绝/超时”，未覆盖本会话已记住（`ai.go:1205-1211` `s.aiApprovals.allowed` 直接 `execAITool`）同样需根模式执行；V7/V6 未提 `stepToolNames` 的 `[]any`/`[]string` 兼容（`aijob_target.go:518-546`）及 `with.tools` 中含非工具项处理（见 N4-08）。 |
| N-07 | 文档版本元数据未同步 | **部分改善，仍非阻断** | Design 文首 `:16` 已改 `DEL-054（V7）`、Test Plan `:15` 已改 `DEL-055（V6）`、Manifest 表 `:26-27` 已改 V7/V6；但 Design 首屏 `:5-6` 仍写“本 V4…待第 2 轮独立设计审查”、Test Plan 首屏 `:6` 仍写“测试设计 V4”、Manifest 详细条目 DEL-054 `:100`/`:103`/`:107` 仍 V5、DEL-055 `:122`/`:125`/`:129` 仍 V4、门禁表 `:181-182` 仍 V4/第 2 轮（见 N4-09）。 |

### V7/V6 对 12-0a 的影响

- `git diff` 显示 Design 仅改动：文首版本行 `:16`、§4.3（`:284-323`）、§6 12-0b #2（`:345`）、变更记录 `:361-362`；Test Plan 仅改动：文首版本行 `:15`、§3 TR-B01（`:113-125`）、变更记录 `:164-165`。**§3 12-0a 与 A 组实质内容未改动**，保持 `DEL-057` 的 12-0a PASS 与 `BASELINE-STAGE12-0A-V1` 结论。

---

## 新发现问题

### 总览

| 编号 | 级别 | 对象 | 一句话问题 |
|---|---|---|---|
| N4-01 | NON-BLOCKING（12-0b 测试） | Test Plan TR-B01 `:122` | `/api/pipeline/run` 末句“`def.AllowWrite` 外的 `tool/`/`llm` 写工具均 Deny”仍与同句 `with.tools` 放行冲突（DEL-066 N-02 残留） |
| N4-02 | NON-BLOCKING（12-0b 测试） | Test Plan TR-B01 `:121` | chat 审批 `run_job` 用例仍缺具体 `job.AllowWrite`/步骤/期望值（DEL-066 N-01 残留） |
| N4-03 | NON-BLOCKING（12-0b 设计） | Design §4.3 `:320-321` | `execRunJob`/`RunJobNow`/`execAIJob` 的根模式与嵌套 ceiling 透传规则表述不一致/不清（`run_job` 嵌套与非嵌套） |
| N4-04 | NON-BLOCKING（12-0b 测试） | Test Plan TR-B01 `:119`、`:121` | scheduled 根/`run_job` 的“嵌套 pipeline”场景受 `scheduledJobBlacklist` 与 `validateAIJobDefinition` 拒绝，真实入口不可达，需明确为 helper 级测试或调整场景；另缺多 `llm` 步交叉隔离用例 |
| N4-05 | NON-BLOCKING（12-0b 设计/测试） | Design §4.3 `:312`、Test Plan TR-B01 `:123` | `resolveAPIRequest` 仅对非 GET 校验 `api/<name>`（`aijob_target.go:567-573`），GET api 步骤不经过 `AllowEntries` 交集；测试未指定 method，口径需明确 |
| N4-06 | NON-BLOCKING（12-0b 设计/兼容） | Design §4.1 `:261-268`、§4.3 `:322` | 未明确 `aiChatAgentWith`/`execAgentTool` 在嵌套模式不得再用 `mergeAllowWrite` 重加 `with.tools`；另 §4.1 `toolGrant` 去掉了 12-0a `AllowWrite` 字段，与已提交 `tool_registry_test.go:276-277` 结构字面量不兼容 |
| N4-07 | NON-BLOCKING（12-0b 行为/验收） | Design §4.3 `:314`、§6 12-0b #2/#3 `:345-346`；Test Plan TR-B04 `:138` | `mail_advice` 非只读 MCP search 在当前/12-0a 中经 `mergeAllowWrite` 可执行，V7 空 grant 会拒绝（“内部任何写工具均被拒绝”），与“单层调用行为不变”/TR-B04 措辞冲突，需显式标为有意收紧并补测试/风险 |
| N4-08 | NON-BLOCKING（12-0b 设计/测试） | Design §4.3 `:317`；Test Plan TR-B01 `:120`；`ai.go:1205-1211`、`aijob_target.go:518-546` | 未覆盖 chat 审批“本会话记住”路径的根模式执行；未说明 `with.tools` 的 `[]any`/非工具项解析边界（DEL-066 N-06 残留） |
| N4-09 | NON-BLOCKING（文档元数据） | Design 首屏 `:5-6`、Test Plan 首屏 `:6`、Manifest 详细条目 `:100`/`:103`/`:122`/`:125`/`:129`、门禁 `:181-182` | 文档首屏/详细条目/门禁版本与 V7/V6/V9 未同步（DEL-066 N-07 残留） |

### N4-01 `NON-BLOCKING`：`/api/pipeline/run` 用例措辞仍自相矛盾

- **对象**：Test Plan TR-B01 `:122`。
- **证据/影响**：同句前半“直接 API 运行 `def` 且 `def.AllowWrite=[]`、`llm` 步 `with.tools=["write_file"]` → 该 `llm` 步写工具 Allow”与末尾“`def.AllowWrite` 外的 `tool/`/`llm` 写工具均 Deny”冲突：`write_file` 本就不在 `def.AllowWrite`。按 V7 规则，正确期望应为：`llm` 步仅允许其 `with.tools` 引入的写工具（`llmStepGrant`），同定义 `tool/write_file` 因不在 `def.AllowWrite` 被拒（`toolStepGrant`），其它未被 `with.tools`/`def.AllowWrite` 引入的写工具（如 `notify_user`）被拒。表述不清会导致错误断言。
- **建议**：改为“未被 `llmStepGrant`/`toolStepGrant` 引入的其它写工具（如 `notify_user`）Deny；`tool/write_file` 步骤 Deny”。

### N4-02 `NON-BLOCKING`：chat 审批 `run_job` 用例仍缺具体期望

- **对象**：Test Plan TR-B01 `:121`。
- **证据/影响**：仅写“其 `llm` 步 `with.tools` 写工具按现有行为 Allow，`tool/write_file` 步骤若未在 `jobDef.AllowWrite` 声明则 Deny；嵌套复合仍与当前步 grant 取交集”，未给出具体 `job.AllowWrite`/步骤 `with.tools`/期望工具名与错误文案，无法直接落为确定性单测；且“按现有行为”口径需绑定到 `buildAIJobDefinition` 的 `def.AllowWrite = job.AllowWrite`（`aijob_target.go:153-155`）。
- **建议**：补一组与 `:120` 同精度的用例（例如 `job.AllowWrite=[]`、`llm` 步 `with.tools=["write_file"]`、另含 `tool/write_file` → `llm` 步 Allow、`tool/write_file` Deny；`job.AllowWrite=["files"]`、含 `tool/write_file` → Allow），并注明嵌套仅以 helper/可构造入口验证（见 N4-04）。

### N4-03 `NON-BLOCKING`：`run_job` 根模式/嵌套 ceiling 透传表述不清

- **对象**：Design §4.3 桥接清单 `:320-321`；源码 `aitools.go:1600-1613`、`aijob_trigger.go:54-85`、`aijob_exec.go:35-99`。
- **证据/影响**：
  - `:320` 称“`ai.go`/`aitools.go`：chat 批准的 `execRunPipeline`/`execRunJob` 以根模式进入；`run_pipeline`/`run_job` 被普通 agent 调用时读取当前 grant 作为嵌套 ceiling”；`:321` 又称“`aijob_trigger.go`/`aijob_exec.go`/`aijob_target.go`：任务执行（`runAIJobOnce`→`runPipeline`）以根模式执行 `jobDef`；`execRunJob` 从目标任务解析 `jobDef` 以根模式执行”。实际 `execRunJob` 在 `aitools.go:1600`，且同一函数同时承担“chat 审批根模式”与“普通 agent 嵌套调用”两种场景；若按 `:321` 对 `execRunJob`/`RunJobNow`/`execAIJob` 一律“根模式”，嵌套 `run_job` 会绕过父 G 交集（与 `:308-311` 嵌套规则冲突）。
  - 同时 `runToolWithApproval` 的 chat 根 grant 按表 `:301`/`:306` 为空集；若把空 chat grant 注入 ctx 后又被 `execRunPipeline`/`execRunJob` 误判为“存在父 grant 的嵌套 ceiling”，会把 chat 审批后的定义内所有写工具交集为空而全部拒绝。设计需明确用独立根模式标记/模式字段区分“chat 根授权”与“嵌套父 grant”。
- **建议**：明确根/嵌套判定规则：`runToolWithApproval` 批准（含 remembered）后设置显式根模式入口（而非仅靠空 chat grant 或 grant 是否存在）；普通 agent 经 `execPipelineTool` 调 `run_pipeline`/`run_job` 时从 ctx 读取当前 grant 作为嵌套 ceiling；`RunJobNow`/`execAIJob` 从 ctx 读取“根模式标记或嵌套 ceiling”并原样透传到 `runPipeline`，不得在嵌套时回退 rootDefMode；修正 `execRunJob` 所属文件表述。

### N4-04 `NON-BLOCKING`：scheduled/`run_job` 嵌套用例真实入口不可达；缺多 `llm` 步交叉用例

- **对象**：Test Plan TR-B01 `:119`（scheduled 根第二段“`def.AllowWrite=["files"]`、嵌套 pipeline…”）、`:121`（`run_job`“嵌套复合仍与当前步 grant 取交集”）；源码 `aijob_target.go:56-63`、`:449-491`、`aijob_exec.go:81`。
- **证据/影响**：
  - `scheduledJobBlacklist` 包含 `tool/run_pipeline`、`tool/run_job` 等（`aijob_target.go:56-63`）；`validateAIJobDefinition` 对每个步骤检查 `tool` 黑名单（`:449-456`），对 `llm` 步 `with.tools` 展开后也检查 `scheduledJobBlacklist["tool/"+name]`（`:489-491`）。`execAIJob` 每次执行（含 cron、手动 `RunJobNow`、chat 审批 `run_job`）都先 `validateAIJobDefinition(def)`（`aijob_exec.go:81`）。因此 scheduled 根与 chat 审批 `run_job` 的 `jobDef` 不可能包含 `run_pipeline`/`run_job`（tool 步骤或 `llm` `with.tools`），这些“嵌套 pipeline”断言无法通过真实任务入口触发。
  - 若这些断言意图是测 `runPipeline`/helper 的嵌套交集逻辑，应标注为 helper/单元级；真实可嵌套入口应在 chat 审批 `run_pipeline` 或 `/api/pipeline/run` 根下验证（`execRunPipeline` 仅做 `def.Validate()`，无调度黑名单，`pipeline.go:397-399`）。
  - 另：TR-B01 未覆盖“同定义多个 `llm` 步、各自不同 `with.tools`”的交叉隔离（如 stepA `tools=["write_file"]`、stepB `tools=["notify_user"]`，断言 stepB agent 不获得 `write_file` 授权），仅覆盖单 `llm` 步。多 `llm` 步按 `llmStepGrant(def, step)` 派生在设计中成立，但建议补一条确定性断言闭环。
- **建议**：调整/标注 scheduled 与 `run_job` 嵌套用例的可达层级；增加多 `llm` 步不同 `with.tools` 的正/负向断言。

### N4-05 `NON-BLOCKING`：GET api 步骤不受 `AllowEntries` 交集约束，测试口径需明确

- **对象**：Design §4.3 `:312`；Test Plan TR-B01 `:123`；源码 `aijob_target.go:562-574`。
- **证据/影响**：当前 `resolveAPIRequest` 仅对非 GET 方法检查 `containsString(def.AllowWrite, "api/"+name)`（`aijob_target.go:567-573`），GET api 步骤无需 `allowWrite` 即放行。V7 规定 `resolveAPIRequest` 读取重建后的 `jobAllowWrite`（`:312`），但未说明是否改变 GET 语义。按现状，嵌套子定义的 GET `api/<path>` 即使不在父 `G.AllowEntries` 也会被执行，严格说与“父无 `api/...` 子有 → `resolveAPIRequest` 拒绝”（TR-B01 `:123`）的字面预期不一致（若测试用 GET 会失败/若用 POST 则与现状一致）。
- **建议**：明确 `AllowEntries` 交集只作用于非 GET api（与现状一致），TR-B01 该用例显式标明 `method=POST`/非 GET；若希望 GET 也受父 grant 限制，则应在设计中明确为行为变更并补验收。

### N4-06 `NON-BLOCKING`：嵌套 llm 步避免二次 `mergeAllowWrite`；`toolGrant` 结构与已提交测试兼容

- **对象**：Design §4.1 `:261-268`、§4.3 `:292-294`/`:322`；源码 `aijob_agent.go:164`、`:274-288`、`pipeline.go:110`；已提交测试 `internal/server/tool_registry_test.go:276-277`。
- **证据/影响**：
  - 当前 `aiChatAgentWith` 会用 `mergeAllowWrite(opt.AllowWrite, opt.ToolNames)` 重建 `stepDef.AllowWrite`（`aijob_agent.go:164`），且 `execAgentTool` 以 `stepDef` 调 `execPipelineTool`。V7 嵌套 `llm` 步有效 grant 是 `G ∩ llmStepGrant(childDef, step)`；若实现仍以 `opt.ToolNames`（子步 `with.tools`）二次合并，会把不在 `G` 中的 `with.tools` 工具重新加入授权，绕过嵌套交集。设计已在 `:322` 要求 `agentOptions` 携带当前 grant、`execPipelineTool` 读 ctx/ictx 当前步 grant，但建议显式写出“嵌套模式下不得再以 `mergeAllowWrite(opt.AllowWrite, opt.ToolNames)` 构造授权列表；`llmStepGrant` 是唯一授权来源，模型白名单与授权分离”。
  - §4.1 `toolGrant` 字段为 `Profile/AllowTools/AllowEntries/AllowApproval/Stack/Depth`，不含 12-0a §3.5 的 `AllowWrite []string`；已提交的 12-0a 测试 `tool_registry_test.go:276-277` 直接构造 `toolGrant{AllowWrite: ...}`。12-0b 若直接改结构体会导致既有 A 组测试编译失败，与 TR-B04“既有测试无回归”需衔接。
- **建议**：设计注明 `aiChatAgentWith`/`execAgentTool` 授权来源；说明 12-0b 保留 `AllowWrite` 兼容字段或明确机械适配既有测试（不改断言语义）。

### N4-07 `NON-BLOCKING`：`mail_advice` 非只读 MCP search 行为收紧与“单层不变”措辞冲突

- **对象**：Design §4.3 `:306`、`:314`、§6 12-0b #2/#3 `:345-346`；Test Plan TR-A05 `:84`、TR-B04 `:138`；源码 `mail_advice.go:84-94`、`:118-127`、`aijob_agent.go:164`、`tool_registry.go:233-237`。
- **证据/影响**：12-0a §3.4/TR-A05 明确 `mail_advice` Profile 允许 `read/write` 且包含非只读 MCP search（`Access=write, NeedApproval=true`）；当前 `generateMailAdvice` 调 `aiChatAgentWith` 时 `opt.AllowWrite` 为空，但 `stepDef.AllowWrite = mergeAllowWrite(nil, names)` 会将 `names` 中该工具预授权（`aijob_agent.go:164`、`pipeline.go:110`），因此单层邮件建议当前可执行该非只读工具。V7 表格 `:306` 给 `mail_advice` 空集、`:314` 称“其内部任何写工具均被拒绝”，会在 12-0b 收紧该既有单层路径；而 §6 12-0b #3 `:346` 与 TR-B04 `:138` 又称“单层调用…行为不变/与 12-0a 一致”，两者冲突，且 TR-B01 未覆盖该路径。
- **建议**：若收紧为有意行为变更，在 §4.3/§7 明确列为 12-0b 行为收紧（并补 TR-B01/TR-B04 断言：`mail_advice` + 非只读 MCP search 从 Allow 变 Deny）；若需保持单层不变，则为 `mail_advice` 根提供与 Profile 工具集一致的 grant（或仅限制 `run_pipeline`/`run_job` 入口）。同时修正 §6 #3/TR-B04 措辞避免矛盾。

### N4-08 `NON-BLOCKING`：remembered 审批路径与 `with.tools` 解析边界未覆盖

- **对象**：Test Plan TR-B01 `:120`；Design §4.3 `:317`；源码 `ai.go:1205-1211`、`aijob_target.go:518-546`；`DEL-066` N-06。
- **证据/影响**：`runToolWithApproval` 在 `s.aiApprovals.allowed(scope, name)` 命中时直接 `execAITool`（`ai.go:1205-1211`），与首次审批走同一调用；设计只写“chat 批准 `run_pipeline`/`run_job` 后以根模式调用”，未显式覆盖 remembered 分支，TR-B01 也未断言。另 `step.with.tools` 在 JSON 解码后可为 `[]any`（`stepToolNames` 支持 `[]string`/`[]any`，`aijob_target.go:518-546`），V7 的 `llmStepGrant` 未注明复用该解析及 `with.tools` 中非工具项/空白处理；`/api/pipeline/run` 定义未经 `validateAIJobDefinition`，可能含非标准项。
- **建议**：TR-B01 补 remembered 路径根模式断言；设计注明 `llmStepGrant` 复用 `stepToolNames` 语义、`with.tools` 仅按展开后的具体工具名并入 `AllowTools`，非工具项不进入 `AllowEntries`。

### N4-09 `NON-BLOCKING`：文档版本元数据未完全同步

- **对象**：Design 首屏 `:5-6`；Test Plan 首屏 `:6`；Manifest 详细条目 `:100`/`:103`/`:107`/`:122`/`:125`/`:129`、门禁表 `:181-182`。
- **证据/影响**：Design 文首仍称“本 V4…待第 2 轮独立设计审查”，Test Plan 仍称“测试设计 V4”；Manifest 表 `:26-27` 已更新 V7/V6，但 DEL-054 详细条目仍 `Version: V5`/`Review Reference` 未含 `DEL-066`、DEL-055 详细条目仍 `Version: V4`/`待 DEL-057`、门禁 Stage C/D 仍 V4/第 2 轮。可能造成追溯/状态判断歧义，不影响技术结论。
- **建议**：同步首屏、详细条目与门禁记录至 V7/V6/V9 与第 3/4 轮审查引用。

---

## 12-0b 结论（TASK-002：复合嵌套保护）

- **结论：PASS**。
- **关闭情况**：
  - `B-02`（`DEL-066`，`staticPreauth` 定义级并集泄漏 `with.tools` 到 `tool/` 步骤）：**关闭**。`toolStepGrant(def)` 仅 `AllowWrite` 用于 `tool/`/`api/` 步骤，`llmStepGrant(def, step)` 仅用于该 `llm` 步 agent；根模式入口与嵌套交集规则一致，TR-B01 已含确定性负向用例（Design `:286-311`、Test Plan `:115-118`）。
  - `B-01`（`DEL-057`）：**仍关闭**（根模式 `llm` 步保留 `with.tools` 预授权，Design `:292-305`）。
  - `F-10`、`F-11`、`F-12`、`F-13`：**仍关闭**。
- **阻断项**：无（0 项 BLOCKING）。
- **非阻断项**：N4-01~N4-09（测试措辞/覆盖精度、`run_job` 根/嵌套透传、scheduled 嵌套用例可达性、GET api 交集口径、嵌套授权不二次合并与 `toolGrant` 兼容、`mail_advice` 非只读 MCP search 收紧口径、remembered 路径与解析边界、文档版本同步）。

## 是否可进入用户设计批准 / 实施授权

- **12-0b：可以进入用户设计批准与实施授权流程**（审查结论为 `PASS`，无 BLOCKING）。
- **权限边界声明**：本报告仅为独立设计审查结论，**不等于用户批准设计，也不等于任何实施、测试执行或提交授权**。即使设计审查通过，仍需用户单独批准 12-0b 设计并另行授权实施/测试执行（`L2-TEST-EXEC`）；建议在批准前处理或接受上述 NON-BLOCKING 项（尤其 N4-01/N4-03/N4-05/N4-07/N4-09）。
- **12-0a**：已按 `DEL-057` 结论 PASS 并于 `BASELINE-STAGE12-0A-V1` 基线冻结；本报告只确认 V7/V6 未改动其 12-0a 实质内容，不重开 12-0a 批准/实施授权判断。

---

## 审查记录

- 2026-12-24：完成 `DEL-054` V7 / `DEL-055` V6 / `MANIFEST` V9 的 12-0b 第 4 轮静态独立设计审查；核对 `DEL-066` B-02、`DEL-057` B-01、F-10~F-13 与 `DEL-066` N-01~N-07，并对照当前源码（HEAD `0d12f06`）；创建本报告 `DEL-067`；未运行任何测试/构建/lint，未修改任何被审查文件。
