# STAGE12-0 独立设计审查报告（12-0b 第 3 轮复审）：复合嵌套保护（DEL-066）

## 首屏摘要（面向人）

- **一句话结论**：**12-0b 结论：FAIL**。第 2 轮阻断项 B-01 在 V6 指定的四条入口（scheduled 根、`/api/pipeline/run` 根、chat 审批 `run_pipeline`、chat 审批 `run_job`）上已按 `staticPreauth(def)` 关闭；但 V6 把 `staticPreauth(def)` 直接做成**整个定义共用的根 grant**，使 `llm` 步 `with.tools` 中的写工具也进入 `tool/<name>` 步骤的授权集合，产生当前源码不存在的授权放宽，与设计自称的“`mergeAllowWrite` 等价”“单层调用行为不变”矛盾，列为新阻断项 **B-02**。
- **当前状态**：静态设计审查完成；**未运行任何测试、构建或 lint**；未修改任何被审查文档、源码、配置、测试或既有报告；唯一写入为本报告。
- **需要你做什么**：**暂不要批准 12-0b 设计，也不要授权 12-0b 实施**。请要求 Designer 关闭 B-02（并同步 TR-B01 增补 tool 步骤负向用例、修正少量文档表述）后提交 12-0b 单独复审。
- **关键要点**：
  1. B-01 关闭核对：`staticPreauth(def) = expanded(def.AllowWrite 工具项/别名) ∪ 所有 llm 步 with.tools 展开，加非工具条目`（Design §4.3 `:286-289`）已写入 scheduled 根、`/api/pipeline/run` 根、chat 审批 `run_pipeline`/`run_job` 一次性子 grant（`:295-299`）；TR-B01 V5 增加了对应断言（Test Plan `:115-120`）。就 B-01 原描述的三类路径而言**已关闭**。
  2. 新阻断 B-02：当前源码中 `tool/<name>` 步骤只认 `def.AllowWrite`（`internal/server/pipeline.go:110`、`aijob_target.go:504-513`），`llm` 步的 `with.tools` 仅通过 `mergeAllowWrite` 在**该 llm 步**内预授权（`aijob_agent.go:164`、`aijob_target.go:483-495`）。V6 把两集合并集后作为定义级根 grant（Design `:287`、`:296`、`:298-299`），并统一 `authorizeTool` 使用 `AllowTools`（`:302`），导致同一定义内 `tool/write_file` 未列 `allowWrite`、仅因另一个 `llm` 步 `with.tools=["write_file"]` 就被放行。
  3. 前序 12-0b 阻断 F-10（共享 `RunContext` 栈）、F-11（复合身份/深度/桥接）、F-13（`api/`/`email:` 非工具条目交集）在 V6 中仍关闭；F-12 原 B-01 具体场景已修复，但同区域新开 B-02。
  4. 12-0a 实质内容未被 V6 改动（`git diff` 仅涉及 §4.3、§6 12-0b、变更记录与文首版本号）；12-0a 仍为已基线冻结范围，本报告不重新评价其结论。
  5. 非阻断项：TR-B01 的 `run_job` 断言仍偏概括（“写工具按现有任务行为放行”缺具体输入/期望）、`/api/pipeline/run` 用例“显式 `def.AllowWrite` 外的写工具仍 Deny”字面与 `with.tools` 放行冲突、llm 步 `AllowEntries` 继承公式未显式写出、错误文案用途不清、文首/Manifest 细节版本未同步等。

---

## 元数据

- **Deliverable ID**：`DEL-066`
- **Stage ID**：`stage12-0`
- **Task ID**：`TASK-002`（12-0b）
- **日期**：2026-12-24
- **审查类型**：`DESIGN_REVIEW`（12-0b 复合嵌套保护设计修订第 3 轮复审）
- **审查结论**：12-0b `FAIL`（B-01 关闭；新阻断 B-02）
- **Reviewer 独立性声明**：本报告由独立子 Agent Reviewer 创建；**未参与本阶段 Discovery/Design/Test Plan 的编写、修订、实施或测试**；仅作只读核对并写入本报告文件，未修改任何被审查文档、源码、配置、测试或既有审查报告。

## 审查对象版本与路径

- Manifest：`/data/workspace/workbench/.project-execution/stages/2026-12-24_tools-normalization/MANIFEST.md`（V8）
- Design：`/data/workspace/workbench/.project-execution/stages/2026-12-24_tools-normalization/design/STAGE12-0_DESIGN_TOOLS_NORMALIZATION.md`（`DEL-054` V6，重点 §4 12-0b、§6 12-0b）
- Test Plan：`/data/workspace/workbench/.project-execution/stages/2026-12-24_tools-normalization/test-plans/STAGE12-0_TEST_PLAN_TOOLS_NORMALIZATION.md`（`DEL-055` V5，重点 B 组/TR-B01）
- 前序审查（第 2 轮）：`/data/workspace/workbench/.project-execution/stages/2026-12-24_tools-normalization/review-reports/STAGE12-0_DESIGN_REVIEW_TOOLS_NORMALIZATION_ROUND2.md`（`DEL-057` V1：12-0a PASS；12-0b FAIL B-01；F-10/F-11/F-13 关闭）
- 第 1 轮审查：`/data/workspace/workbench/.project-execution/stages/2026-12-24_tools-normalization/review-reports/STAGE12-0_DESIGN_REVIEW_TOOLS_NORMALIZATION.md`（`DEL-056` V1，F-10~F-13）
- 证据源码（只读）：`/data/workspace/workbench`（HEAD `0d12f06`，12-0a 已实施基线）
  - `internal/server/pipeline.go`、`pipeline_http.go`、`aijob_agent.go`、`aijob_target.go`、`aijob_exec.go`、`aijob_trigger.go`、`ai.go`、`aitools.go`、`tool_registry.go`、`aitool_alias.go`、`internal/pipeline/pipeline.go`

## 方法与限制

### 方法

1. 用 `git diff` 核对 V6/V5 相对上一版 commit 的改动范围，确认 V6 仅修订 12-0b 相关章节且未改动 12-0a 实质内容。
2. 逐项对照第 2 轮 `DEL-057` 的 B-01、F-10~F-13 与 V6/V5 文本，核对是否给出可验证规则与断言。
3. 对照当前源码（路径+行号）验证 `staticPreauth(def)` 的构成是否与既有 `mergeAllowWrite`、`validateAIJobDefinition`、`/api/pipeline/run`、chat 审批与 `run_job` 归一化行为一致、可实现、无授权放宽或误拒。
4. 区分 `BLOCKING`（具体失败场景/授权或等价矛盾/验收不可验证）与 `NON-BLOCKING`（文档表述、可选细化、覆盖建议）。

### 限制

- **未运行任何测试、构建或 lint 命令**；仅做只读检索与 `git diff` 核对，不伪造执行结果。
- 未修改被审查文档、源码、配置或测试；唯一写入文件为本报告。
- 12-0a 已验收/基线冻结，本报告只确认 V6 未改动其 12-0a 实质内容，不重开 12-0a 结论；12-0b 仍为未批准、未实施设计。

---

## B-01 与前序问题核对

### B-01（`DEL-057`）关闭核对

| 核对点 | 结论 | 证据（V6/V5 与源码对照） |
|---|---|---|
| `staticPreauth(def)` 定义（`AllowWrite` 工具展开 ∪ 所有 llm 步 `with.tools` 展开 + 非工具项） | 已有明确定义 | Design §4.3 `:286-289`：`tools` 为 `expanded(def.AllowWrite 工具项/别名)` ∪ 所有 `llm` 步 `with.tools` 展开；`entries` 为 `api/<path>`、`email:<地址>` 精确字符串。与现有 `mergeAllowWrite`（`aijob_target.go:548-558`）和 `stepDef` 合并（`aijob_target.go:483-495`、`aijob_agent.go:164`）语义方向一致。 |
| scheduled 任务根 | 覆盖 | Design `:296` 根 grant = `staticPreauth(jobDef)`；`jobDef` 由 `buildAIJobDefinition` 归一化后 `AllowWrite=job.AllowWrite`（`aijob_target.go:153-154`），与 `execAIJob` 校验/执行一致（`aijob_exec.go:76-84`）。 |
| `/api/pipeline/run` 直接运行根 | 覆盖 | Design `:298` 根 grant = `staticPreauth(def)`；对照源码 `handlePipelineRun` 直接 `runPipeline`（`pipeline_http.go:72-85`），当前 `tool` 步按 `def.AllowWrite`（`pipeline.go:110`）、`llm` 步按 `mergeAllowWrite`（`pipeline.go:193`→`aijob_agent.go:164`），缺 `with.tools` 的问题已被设计纳入。 |
| chat 审批 `run_pipeline` 一次性子 grant | 覆盖 | Design `:299`、`:303`：批准后 `AllowTools/AllowEntries = staticPreauth(childDef)`，`AllowApproval=false`；TR-B01 `:117` 覆盖批准放行、嵌套交集 Deny、拒绝/超时不执行。 |
| chat 审批 `run_job` 一次性子 grant | 覆盖（设计） | Design `:299`：`staticPreauth(job 目标归一化后的 definition)`；与 `RunJobNow→execAIJob→resolveAIJobTarget/buildAIJobDefinition`（`aijob_trigger.go:54-85`、`aijob_exec.go:76`、`aijob_target.go:137-156`）一致。TR-B01 `:118` 有覆盖但断言不够具体（见 N-01）。 |
| 嵌套子复合与父 grant 取交集、不可借自身 `staticPreauth` 越权 | 覆盖 | Design `:289`、`:302`：`effective.AllowTools = parent.AllowTools ∩ childStaticPreauth.tools`、`effective.AllowEntries = parent.AllowEntries ∩ childStaticPreauth.entries`；TR-B01 `:117`、`:120` 覆盖嵌套不越权与 `api/`/`email:` 交集。 |
| TR-B01 确定性断言 | 部分满足 | `:114-117`、`:119-120` 给出具体输入/期望；`:118`（`run_job`）与 `:119` 末句存在表述不清（见 N-01/N-02）。 |
| **一致性/等价性（关键）** | **不通过（新阻断 B-02）** | `staticPreauth(def)` 被直接作为**定义级根 grant** 供所有步骤消费（Design `:287-289`、`:296`、`:298-299`、`:302`），会把 `llm` 步 `with.tools` 的写工具授权扩散到同定义的 `tool/<name>` 步骤；当前源码 `tool` 步只按 `def.AllowWrite` 判定（`pipeline.go:110`、`aijob_target.go:504-513`）。详见 B-02。 |

- **B-01 结论**：原 `B-01` 所述“chat 审批 `run_pipeline`/`run_job` 与 `/api/pipeline/run` 根只取 `def.AllowWrite`、漏掉 `llm` 步 `with.tools` 既有预授权”的三个具体失败路径已在设计中被覆盖，**B-01 视为关闭**；但 V6 的统一实现方式引入 B-02，因此 12-0b 仍不可通过。

### 前序 12-0b 阻断项（F-10~F-13）复核

| 编号 | 第 2 轮状态 | 第 3 轮结论 | 证据 |
|---|---|---|---|
| F-10（共享 `RunContext` 并发栈） | 关闭 | **仍关闭** | V6 未改 §4.1 `:271-272`：禁止把 `Stack/Depth` 放入共享 `pipeline.RunContext`，改为不可变 grant + `context.Context`/`ictx.Values()` 传播；源码 `RunContext`（`internal/pipeline/pipeline.go:311-334`）与同层并行 goroutine（`:636`）仍共享同一指针，规避方向正确；TR-B03 `:128-130` 仍覆盖 `-race` 与 `RunContext` 检查。 |
| F-11（复合身份/深度/桥接未定义） | 关闭 | **仍关闭** | V6 未改 §4.2 `:276-282`：根/复合标识、`Depth 0→4` 允许/5 拒绝、循环文案、桥接修改点（`:305-311`）仍完整；TR-B02 `:122-126` 仍覆盖真实入口/自递归/指纹/深度/黑名单。 |
| F-12（交集与 `mergeAllowWrite`/审批流冲突） | 未完全关闭（B-01） | **B-01 指定路径关闭，但新开 B-02** | V6 新增 `staticPreauth(def)` 并接入 §4.3 表 `:286-303`；原 B-01 路径已修复；但根 grant 扩大到定义级产生 `tool/<name>` 步骤授权放宽（B-02）。 |
| F-13（`api/`/`email:` 非工具条目交集） | 关闭 | **仍关闭** | Design `:288` 将非工具项抽出为 `entries`；`:302` 明确 `AllowEntries` 精确字符串交集并重建 `jobAllowWrite`；`:303` 一次性子 grant 同时包含 entries。源码读取点：`resolveAPIRequest`（`aijob_target.go:562-574`）、`jobAllowWrite`（`pipeline.go:127`）、`emailRecipientAllowed`（`aitools.go:2046-2056`）。TR-B01 `:120` 覆盖父/子 `api/tasks`、`email:a@x.com` 放行/拒绝。 |

### V6 对 12-0a 的影响

- `git diff` 显示 V6 仅修改 Design 文首版本号、§4.3、§6 12-0b 条目与变更记录；测试计划 V5 仅修改文首版本号、TR-B01 与变更记录；**12-0a 实质内容未改动**，保持 `DEL-057` PASS 与 `BASELINE-STAGE12-0A-V1` 结论。

---

## 新发现问题

### 总览

| 编号 | 级别 | 对象 | 一句话问题 |
|---|---|---|---|
| B-02 | **BLOCKING（12-0b）** | Design §4.3 `:286-302`、§6 12-0b #3 `:335`；Test Plan TR-B01 `:116`、`:119` | `staticPreauth(def)` 被做成定义级根 grant，`llm` 步 `with.tools` 写工具会授权同定义的 `tool/<name>` 步骤，突破 `def.AllowWrite` 限制，与“`mergeAllowWrite` 等价/单层调用行为不变”矛盾 |
| N-01 | NON-BLOCKING（12-0b 测试） | Test Plan TR-B01 `:118` | chat 审批 `run_job` 用例仅写“写工具按现有任务行为放行”，缺具体定义/工具/期望值，不可直接落为确定性断言 |
| N-02 | NON-BLOCKING（12-0b 测试） | Test Plan TR-B01 `:119` | `/api/pipeline/run` 用例“显式 `def.AllowWrite` 外的写工具仍 Deny”与同句“`with.tools` 写工具 Allow”字面冲突，需明确为“未被引入的其它写工具” |
| N-03 | NON-BLOCKING（12-0b 设计） | Design §4.3 `:297` | `llm` 步行只给出 `AllowTools` 交集表达式，未显式写出 `AllowEntries` 继承/交集公式（应保留 `def.AllowWrite` 的 `api/`/`email:` 条目） |
| N-04 | NON-BLOCKING（12-0b 设计） | Design §4.3 `:312` | 新增错误文案 `parent grant denies tool "..."` 与 §3.5 `authorizeTool` 既有 `write tool %q must be listed in allowWrite` 的适用边界未区分；TR-B04 要求单层与 12-0a 一致，实现易产生分歧 |
| N-05 | NON-BLOCKING（12-0b 设计） | Design §4.3 `:305-311` | 桥接清单把 `execRunJob` 归到 `pipeline.go`（实际在 `aitools.go:1600`），且未列出 `RunJobNow`/`execAIJob`（`aijob_trigger.go:54`、`aijob_exec.go:35`）对 grant 的读取/透传；`run_job` 子 grant 需跨该链路，建议补明（context 传播可行） |
| N-06 | NON-BLOCKING（12-0b 测试/设计） | Test Plan TR-B01 `:117` | 未覆盖 chat 审批“本会话记住（allowSession/remembered）”路径同样必须生成一次性子 grant；另 `staticPreauth` 需兼容 `with.tools` 为 `[]any`/`[]string`（`stepToolNames`，`aijob_target.go:518-546`）及 `run_pipeline` 定义未经 `validateAIJobDefinition` 的 `api/` 条目分类 |
| N-07 | NON-BLOCKING（文档元数据） | Design 文首 `:5-6`、Test Plan 文首 `:6`、Manifest `:99`/`:121`/`:180` | Design 首屏仍写“V4/待第 2 轮”、Test Plan 首屏仍写“V4”，Manifest 详细条目仍为 DEL-054 V5 / DEL-055 V4、门禁表仍写 Stage C V4；与 V6/V5、V8 不一致 |

### B-02 `BLOCKING`（12-0b）：`staticPreauth(def)` 作为定义级根 grant 使 `tool/*` 步骤越出 `allowWrite` 授权

- **对象**：Design §4.3 `:286-289`（`staticPreauth` 定义与“只用于某个定义自身的根授权”）、`:296`（scheduled 根）、`:298`（`/api/pipeline/run` 根）、`:299`/`:303`（chat 审批一次性子 grant）、`:302`（`authorizeTool` 使用 `AllowTools`）；§6 12-0b #2/#3 `:334-335`；Test Plan TR-B01 `:115-116`、`:119`。
- **当前源码事实**：
  - `tool/<name>` 步骤由 `execPipelineTool` 执行，只按 `def.AllowWrite` 做授权：`internal/server/pipeline.go:104-112`（`:110` `authorizeTool(*tool, toolGrant{AllowWrite: def.AllowWrite})`）。
  - `llm` 步的 `with.tools` 仅扩大**该 llm 步**的 `stepDef.AllowWrite`：`pipeline.go:193` → `aijob_agent.go:142-150` → `aijob_agent.go:164` `stepDef := pipeline.Definition{AllowWrite: mergeAllowWrite(opt.AllowWrite, opt.ToolNames)}`；校验侧同样只在 llm 步内合并：`aijob_target.go:476-495`；`mergeAllowWrite` 注释明确为“该步作用域”：`aijob_target.go:548-558`。
  - 因此现状中，`llm` 步 `with.tools` 不与同定义其它 `tool/<name>` 步骤共享；`tool/<write>` 若未列入 `def.AllowWrite`，运行时被拒（`pipeline.go:110`、`aijob_target.go:510-512`；`validateAIJobDefinition` 的 `tool` 分支 `aijob_target.go:452-456` 也只传 `def`）。
- **V6 规则导致的差异**：
  - `staticPreauth(def).tools = expanded(def.AllowWrite 工具项/别名) ∪ 所有 llm 步 with.tools 展开`（Design `:287`）；
  - scheduled 根、`/api/pipeline/run` 根、chat 审批 `run_pipeline`/`run_job` 子 grant 的 `AllowTools` 均直接等于该并集（`:296`、`:298`、`:299`、`:303`）；
  - `authorizeTool` 使用 `AllowTools`（`:302`），设计未对 `tool/*` 步骤再与 `def.AllowWrite` 取交集，也未把 `with.tools` 限定为 llm 步作用域。
- **具体失败场景**：
  1. `/api/pipeline/run` 直接运行定义：`allowWrite=[]`，步骤 `a` 为 `llm` 且 `with.tools=["write_file"]`，步骤 `b` 为 `tool/write_file`。现状：步骤 `a` 的 `write_file` 可执行（`mergeAllowWrite`），步骤 `b` 因 `def.AllowWrite` 为空被拒 `write tool "write_file" must be listed in allowWrite`。按 V6：根 `AllowTools=staticPreauth(def).tools={write_file}`，步骤 `b` 的 `authorizeTool` 直接放行 —— **未在 `allowWrite` 声明的 `tool/write_file` 被 llm 步的 `with.tools` 顺带授权**。
  2. chat 批准 `run_pipeline`：同样 `allowWrite=[]`、含 `llm with.tools=["write_file"]` 与 `tool/write_file`，按 `:299`/`:303` 生成的子 grant 同样放行 `tool/write_file`（现状被拒）。
  3. 同类放宽也会出现在嵌套子复合的工具步骤：子定义 `staticPreauth` 并集进入子 grant 后，若父 grant 含该工具（例如父也有同名 `with.tools`），子定义的 `tool/<write>` 即使在子 `allowWrite` 缺失也会被放行，违背“子级不得凭自身 `staticPreauth` 越权”的本意边界（`with.tools` 并非子定义对 `tool` 步的声明）。
  4. scheduled 根：新任务在 `validateAIJobDefinition` 创建/执行前校验时 `tool` 步仍按 `job.AllowWrite` 拒绝（`aijob_target.go:452-456`、`504-513`），因此**创建校验与 12-0b 运行时根 grant 出现口径不一致**；若存量任务/路径绕过校验，运行时按 V6 会放宽。
- **影响**：V6 在 B-01 修复中把“llm 步级预授权”提升为“定义级预授权”，构成**具体授权放宽**；同时与 Design §4.3 `:287` “等价现有 `mergeAllowWrite` 在每个 llm 步的预授权效果”及 §6 12-0b #3 `:335` “单层调用…行为不变”直接矛盾。TR-B01 只测了 llm 步 `with.tools` 被允许的正向用例（`:115-116`、`:119`），未测同定义 `tool/<write>` 未被 `allowWrite` 授权的负向用例，无法捕获该放宽。
- **建议**：
  - 将“步骤级授权”与“复合子 grant”拆开：`tool/<name>`（及 `api/` 等非 llm 步骤）继续只以 `expanded(def.AllowWrite)`（或祖先 grant ∩ `expanded(def.AllowWrite)` 的对应项）判定；`llm` 步 grant 才允许包含该步 `with.tools`（保持 `mergeAllowWrite` 步作用域语义），并对嵌套复合入口继续与父 grant 取交集；
  - 或明确将 `staticPreauth(def)` 拆为 `rootAllowWrite`（仅 `def.AllowWrite` 工具+非工具项）与 `llmStepPreauth`（每步 `with.tools` 仅进入该 llm 步 grant），再规定两者在嵌套复合入口的交集边界；
  - TR-B01 增加确定性负向用例：`allowWrite=[]`、`llm with.tools=["write_file"]`、另含 `tool/write_file` → 该 `tool` 步仍 Deny（现有文案）；并在 scheduled 根、`/api/pipeline/run` 根、chat 审批 `run_pipeline`/`run_job` 各入口至少覆盖一处。

### N-01 `NON-BLOCKING`：TR-B01 `run_job` 断言不够具体

- **对象**：Test Plan TR-B01 `:118`。
- **证据/影响**：仅写“chat 调 `run_job` 且用户批准 → 目标任务 definition 的 `staticPreauth`（含其 `llm` 步 `with.tools`）作为一次性子 grant，写工具按现有任务行为放行；嵌套复合仍取交集”，没有给出具体 `job.AllowWrite`/步骤 `with.tools`/期望 Allow 或 Deny 与错误文案，无法作为可执行验收断言。
- **建议**：补一组与 `:117` 同等精度的用例（例如 `job.AllowWrite=["files"]`、llm 步 `with.tools=["write_file"]`、另含 `tool/notify_user` 或嵌套 pipeline `with.tools=["notify_user"]` 的期望），并明确 `run_job` 归一化后 `AllowWrite=job.AllowWrite`（`aijob_target.go:153-154`）。

### N-02 `NON-BLOCKING`：TR-B01 `/api/pipeline/run` 末句字面自相矛盾

- **对象**：Test Plan TR-B01 `:119`。
- **证据/影响**：“`def.AllowWrite=[]`、`llm` 步 `with.tools=["write_file"]` → 写工具 Allow；显式 `def.AllowWrite` 外的写工具仍 Deny”两句在同一条件下冲突（`write_file` 本就不在 `def.AllowWrite`）。
- **建议**：改为“未被 `staticPreauth(def)` 引入的其它写工具（如 `notify_user`）仍 Deny”，并在实现修正 B-02 后同步明确 `tool/write_file` 步骤的期望。

### N-03 `NON-BLOCKING`：`llm` 步 `AllowEntries` 未显式公式化

- **对象**：Design §4.3 `:297`。
- **证据/影响**：该行 `AllowTools / AllowEntries` 只写 `parent ∩ expanded(mergeAllowWrite(def.AllowWrite, stepWithTools))`，未说明非工具项（`email:`/`api/`）如何保留；当前 `execPipelineTool` 会把 `def.AllowWrite` 写入 `jobAllowWrite` 供 `send_email` 使用（`pipeline.go:127`），若实现将混合展开列表与 `parent.AllowTools` 求交可能丢掉 `email:` 条目。
- **建议**：明确 `llm` 步 `AllowEntries = parent.AllowEntries ∩ nonToolEntries(mergeAllowWrite(def.AllowWrite, stepWithTools))`（等价保留定义自身非工具条目），并补充 llm 步内 `send_email` 需 `email:` 的用例。

### N-04 `NON-BLOCKING`：错误文案适用边界不清

- **对象**：Design §3.5 `:238`、§4.3 `:312`、`tool_registry.go:308-322`、Test Plan TR-A06 `:94`、TR-B04。
- **证据/影响**：§4.3 新增 `parent grant denies tool "..."`，但未说明何时替代既有 `write tool %q must be listed in allowWrite`；TR-A06 要求精确文案，TR-B04 要求单层与 12-0a 一致。
- **建议**：明确单层仍返回旧文案；仅在嵌套子复合（或明确的新判定分支）使用新文案，并在 TR-B01/B02/TR-B04 中固定期望。

### N-05 `NON-BLOCKING`：`run_job` 桥接清单不完整/路径错误

- **对象**：Design §4.3 `:305-311`；源码 `aitools.go:1600`、`aijob_trigger.go:54`、`aijob_exec.go:35`、`aijob_target.go:137-156`。
- **证据/影响**：`execRunJob` 实际在 `aitools.go`，设计列在 `pipeline.go` 修改点；且未提及 `RunJobNow`/`execAIJob` 如何从 ctx 读取一次性子 grant 并避免再用 `staticPreauth(jobDef)` 重建（否则 chat 审批快照会被 scheduled 根覆盖）。context 传播可行，但需写清修改点。
- **建议**：补齐 `execRunJob` 实际文件与 `RunJobNow`/`execAIJob` 的 grant 进入/不回退约定。

### N-06 `NON-BLOCKING`：chat 审批记住路径与 with.tools 解析边界未覆盖

- **对象**：Test Plan TR-B01 `:117`；Design §4.3 `:287`；源码 `ai.go:1201-1208`（`s.aiApprovals.allowed` 记住分支直接 `execAITool`）、`aijob_target.go:518-546`（`stepToolNames` 支持 `[]string`/`[]any`）。
- **建议**：TR-B01 增加 allowSession/remembered 场景仍生成一次性子 grant 的断言；设计注明 `staticPreauth` 复用 `stepToolNames` 解析 `with.tools`，并说明 chat/API 定义未经 `validateAIJobDefinition` 时 `with.tools` 中 `api/...` 仅作为非工具名处理。

### N-07 `NON-BLOCKING`：文档版本元数据未同步

- **对象**：Design 文首 `:5-6`（仍称“本 V4/待第 2 轮独立设计审查”）；Test Plan 文首 `:6`（仍称“测试设计 V4”）；Manifest 详细条目 `:99`（DEL-054 Version `V5`）、`:121`（DEL-055 Version `V4`）、门禁 `:180`（Stage C 写 V4）。
- **建议**：与 V6/V5/V8 同步，避免追溯与状态判断歧义；不影响技术结论。

---

## 12-0b 结论（TASK-002：复合嵌套保护）

- **结论：FAIL**。
- **关闭情况**：
  - 前序 `B-01`：**关闭**（Design `:286-303`、Test Plan `:114-120` 已覆盖 scheduled 根、`/api/pipeline/run` 根、chat 审批 `run_pipeline`/`run_job` 的一次性 `staticPreauth` 子 grant 及嵌套交集）。
  - 前序 `F-10`、`F-11`、`F-13`：**仍关闭**；`F-12` 原具体路径关闭。
- **阻断项**：
  - **B-02**：`staticPreauth(def)` 作为定义级根 grant 消费，使同定义 `llm` 步 `with.tools` 中的写工具授权扩散到 `tool/<name>` 步骤，突破 `def.AllowWrite` 约束，与“`mergeAllowWrite` 步作用域等价”“单层调用行为不变”矛盾（Design `:286-302`、`:335`；源码 `pipeline.go:110`、`aijob_agent.go:164`、`aijob_target.go:483-495`、`:504-513`）。
- **非阻断项**：N-01~N-07（TR-B01 两处表述与用例精度、llm 步 `AllowEntries` 公式、错误文案边界、桥接清单、remembered 审批与解析边界、文档版本同步）。
- **要求**：修正 B-02 的授权作用域（区分 `tool/*` 步骤授权与 `llm` 步 `with.tools` 预授权，保持嵌套交集不可提权），补充 TR-B01 负向用例与上述断言明确化后，再提交 12-0b 单独设计复审；12-0b 不随 12-0a 实施。

## 是否可进入用户设计批准 / 实施授权

- **12-0b：否，不可进入用户设计批准，更不可进入实施授权。** 结论为 `FAIL`，存在阻断项 B-02；须关闭 B-02 并重新复审。
- **12-0a**：已按 `DEL-057` 结论 PASS 并于 `BASELINE-STAGE12-0A-V1` 基线冻结；本报告不在 12-0a 范围内重开批准/实施授权判断，仅确认 V6 未改动其 12-0a 实质内容。
- **权限边界声明**：本报告仅为独立设计审查结论，**不等于用户批准设计，也不等于任何实施、测试执行或提交授权**；即使后续 12-0b 复审通过，仍需用户单独批准设计与另行授权实施/测试执行（`L2-TEST-EXEC`），且 12-0b 应在 12-0a 验收后单独推进。

---

## 审查记录

- 2026-12-24：完成 `DEL-054` V6 / `DEL-055` V5 / `MANIFEST` V8 的 12-0b 第 3 轮静态独立设计审查；核对 B-01、F-10~F-13 与当前源码（HEAD `0d12f06`）；创建本报告 `DEL-066`；未运行任何测试/构建/lint，未修改任何被审查文件。
