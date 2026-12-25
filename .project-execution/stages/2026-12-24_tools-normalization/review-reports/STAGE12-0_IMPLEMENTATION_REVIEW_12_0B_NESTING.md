# STAGE12-0 独立实施审查报告：tools 体系规范化 12-0b 复合嵌套保护（DEL-071）

## 首屏摘要（面向人）

- **一句话结论**：**PASS**。12-0b 复合嵌套保护实现与批准的 `DEL-054` V7（12-0b 部分）在核心语义上逐项一致：`toolStepGrant`/`llmStepGrant` 作用域分离（B-02）、根模式入口保留 `with.tools`（B-01）、嵌套 grant 交集与 `api/`/`email:` 精确条目交集、循环/深度保护（0→4 允许 / 5 拒绝）、`context.Context`/iris Values 不可变传播、`execRunPipeline`/`execRunJob`/`handlePipelineRun`/`execAIJob`/`runToolWithApproval`/`execChatTool` 根/嵌套语义均成立；未发现 `BLOCKING` 项。共记录 8 项 `NON-BLOCKING`（测试覆盖精度、`mail_advice` 兼容 grant 与设计字面的口径、复合身份字符串细节、零值 grant 清理、`splitAllowWrite` trim 边界、文档状态/占位符、测试报告表述、无审批写工具例外边界）。
- **当前状态**：独立实施审查完成；**未修改任何源码、测试、配置、被审查文档或既有报告**，仅创建本报告文件。本次结论**不等于用户验收**。
- **需要你做什么**：可将 12-0b 实施结果提交用户验收；建议验收时同时明确接受或跟踪下列 `NON-BLOCKING` 项（尤其 IR12-0B-01 测试覆盖缺口与 IR12-0B-02 `mail_advice` 口径）。
- **关键核对结果**：
  1. **B-02 已关闭**：`toolStepGrant(def)` 仅含 `AllowWrite` 展开工具与 `api/`/`email:` 条目（`tool_registry.go:406-409`），`tool/`/`api/` 步骤只走该 grant（`pipeline.go:412-422`）；`llmStepGrant(def, step)` 仅在对应 `llm` 步叠加本步 `with.tools`（`tool_registry.go:412-419`、`pipeline.go:413-419`）。`with.tools` 不会泄漏到同定义 `tool/` 步骤。
  2. **B-01 保持关闭**：chat 批准 `run_pipeline`/`run_job`（含 remembered 分支）与 `/api/pipeline/run`、scheduled 根均以根模式执行定义自身作用域，`llm` 步 `with.tools` 保留（`ai.go:1205-1212`、`1264-1274`、`pipeline.go:464-520`、`pipeline_http.go:79-90`、`aijob_exec.go:89-93`）。
  3. **嵌套不可提权**：`restrictGrant` 对 `AllowTools`/`AllowEntries` 逐项交集（`tool_registry.go:422-428`），子复合每一步与父 ceiling 交集（`pipeline.go:423-425`）；`execPipelineTool` 以当前 grant 授权并用 `grantAllowList` 重建 `jobAllowWrite`（`pipeline.go:112-141`），`execPipelineAPI` 用 grant 重建 `AllowWrite` 条目校验非 GET API（`pipeline.go:260-267`）。
  4. **循环/深度/并发**：`enterComposite` 循环检测 + 深度上限 4（`tool_registry.go:450-464`），父 Stack 不被修改；grant 经 context/iris Values 传播，未改 `pipeline.RunContext`；`-race` 定向测试通过。
  5. **独立复跑一致**：`TestToolComposition` 6 个用例全部 PASS；`-race` 通过；server/config/pipeline 全量回归、`go build`、`go vet` 通过（详见“测试证据核对”）。
  6. **范围合规**：Go 生产改动仅授权内 7 个文件 + `tool_registry_test.go` + `CHANGELOG.md`；前端既有改动与 `stage12-1` 文档未被触碰；未 commit/push/deploy。

---

## 元数据

- **Deliverable ID**：`DEL-071`
- **Stage ID**：`stage12-0`（`TASK-002` / 12-0b 复合嵌套保护）
- **日期**：2026-12-24
- **审查类型**：`IMPLEMENTATION_REVIEW`（独立实施审查）
- **审查结论**：`PASS`（0 项 `BLOCKING`；8 项 `NON-BLOCKING`）
- **Reviewer 独立性声明**：本报告由独立 Reviewer 子 Agent 创建；**未参与 12-0b 的 Discovery/Design/Test Plan 编写、修订、实施或测试**；仅作只读核对，并运行不修改仓库文件的 Go 测试/构建/vet 命令；未修改任何源码、测试、配置、被审查文档或既有报告；唯一写入文件为本报告。

## 审查对象与证据

### 审查输入（均已只读核对）

- Manifest：`.project-execution/stages/2026-12-24_tools-normalization/MANIFEST.md`（V10；工作区未提交）
- 设计 V7：`.project-execution/stages/2026-12-24_tools-normalization/design/STAGE12-0_DESIGN_TOOLS_NORMALIZATION.md`（`DEL-054` V7，重点 §4 12-0b、§6 12-0b）
- 测试计划 V6：`.project-execution/stages/2026-12-24_tools-normalization/test-plans/STAGE12-0_TEST_PLAN_TOOLS_NORMALIZATION.md`（`DEL-055` V6，B 组 / TR-B01~B04）
- 设计审查第 3/4 轮：`.../review-reports/STAGE12-0_DESIGN_REVIEW_12_0B_NESTING_ROUND3.md`（`DEL-066`）、`..._ROUND4.md`（`DEL-067`，PASS，9 非阻断 N4-01~N4-09）
- 授权：`.../decisions/STAGE12-0_DECISION_RECORD_12_0B_APPROVAL_AUTH_V1.md`（`DEL-068` / `DEC-20261224-020`）
- 实施报告：`.../implementation-reports/STAGE12-0_IMPLEMENTATION_REPORT_12_0B_NESTING.md`（`DEL-069`）
- 测试报告：`.../test-reports/STAGE12-0_TEST_REPORT_12_0B_NESTING.md`（`DEL-070`）

### 实际变更与证据（工作区未提交，`HEAD=0d12f06`）

- `internal/server/tool_registry.go`：`toolGrant` 扩展（保留 `AllowWrite` 兼容字段）、`authorizeTool` 集合/兼容两态、`splitAllowWrite`、`toolStepGrant`、`llmStepGrant`、`restrictGrant`、`enterComposite`、`definitionFingerprint`、`pipelineExecState`、context/iris 传播 helper。
- `internal/server/pipeline.go`：`withToolContext` 复制 grant；`execPipelineTool`/`execPipelineAPI`/`execPipelineLLM` 接入当前 grant；`runPipeline` 读取/兜底执行状态；`pipelineStepContext`、`pipelineEntryState`、`jobEntryState`；`execRunPipeline` 根/嵌套状态。
- `internal/server/pipeline_http.go`：`/api/pipeline/run` 根模式状态。
- `internal/server/ai.go`：chat 根 grant（`Stack=["agent:chat"]`、`AllowApproval=true`）、`runToolWithApproval` 使用 `authorizeTool`（read/无审批写直通、NeedApproval 走审批/remembered）、`execChatTool` 复合工具根标记与清理。
- `internal/server/aijob_agent.go`：`agentOptions.Grant`；`aiChatAgentWith` 优先使用显式 grant，nil 时生成兼容 grant；`runCtx` 携带 grant。
- `internal/server/aijob_exec.go`：无状态时建立 `job:<id>` 根状态，已有状态原样保留。
- `internal/server/aitools.go`：`execRunJob` 通过 `jobEntryState` 建立根/嵌套状态并传入 `RunJobNow`。
- `internal/server/tool_registry_test.go`：追加 6 个 `TestToolComposition*` 测试（`tool_registry_test.go:326/406/442/518/567/594`）；原 12-0a A 组断言未改。
- `CHANGELOG.md`：`[Unreleased]` 新增 12-0b 条目。
- 未修改：`internal/pipeline/*`（`pipeline.RunContext` 未动）、前端、DB/迁移、配置、`docs/`、`aijob_target.go`/`aijob_trigger.go`（12-0a 冻结源文件未重写）。

## 范围与授权核对

| 检查项 | 结果 | 证据 |
|---|---|---|
| 仅修改 `DEL-068` 授权范围 | 符合 | `git diff --stat` Go 改动仅 `internal/server/{ai.go,aijob_agent.go,aijob_exec.go,aitools.go,pipeline.go,pipeline_http.go,tool_registry.go,tool_registry_test.go}` + `CHANGELOG.md`；均在授权清单内；`aitools.go`/`pipeline.go`/`ai.go`/`aijob_*` 仅 12-0b 桥接修改 |
| 未误改 12-0a 行为 | 符合 | A 组基线测试与 `tool_registry_baseline.json` 未改；全量回归通过；`authorizeTool` 在 `AllowTools == nil` 时回退 12-0a `AllowWrite` 语义（`tool_registry.go:331-336`）；`toolGrant` 保留 `AllowWrite` 字段兼容既有 A 组字面量；`with.tools` 单层 `llm` 步语义等价 `mergeAllowWrite`（`aijob_agent.go:165-180`） |
| 未修改前端（既有未提交桌宠改动未触碰） | 符合 | frontend 文件 mtime（如 `AiChat.vue` 2026-12-24 16:42）早于本阶段 Go 修改（2026-12-25 10:07 起）；前端 diff 为桌宠生命周期事件/UI，与 tools 无关 |
| 未触碰 `stage12-1` 文档 | 符合 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/` 未出现在 `git diff`；mtime 早于本阶段实施 |
| 未触碰 DB/迁移/配置/`docs/`/`internal/pipeline` | 符合 | `git diff --name-only` 无相关路径；设计禁止改 `pipeline.RunContext`，实际无 `internal/pipeline` 改动 |
| 未 Commit/Push/部署 | 符合 | `HEAD` 仍为 `0d12f06`；改动均在工作区（含既有未提交文档）；无提交/推送痕迹 |
| 未伪造/夸大证据 | 基本符合（有表述偏乐观） | 独立复跑与 `DEL-070` 一致；覆盖率/取证表述问题见 IR12-0B-01/07，不属伪造结果 |

## 实现与设计对照（Design V7 §4 / §6 12-0b）

| 设计要求 | 实现证据 | 核对结论 |
|---|---|---|
| `toolStepGrant(def)` 仅 `AllowWrite` 工具/别名展开 + 非工具条目；不含 `llm` 步 `with.tools`（B-02） | `tool_registry.go:380-409`；`splitAllowWrite` 将 `api/`/`email:` 精确项与工具项分离并按别名展开 | 一致；B-02 关闭 |
| `llmStepGrant(def, step)` = `AllowWrite` ∪ 本步 `with.tools`，仅该 `llm` 步 agent 使用 | `tool_registry.go:412-419`；`pipeline.go:413-419`；`aiChatAgentWith` 显式 grant 优先、不二次合并 `opt.ToolNames` 到授权集合（`aijob_agent.go:165-180`） | 一致；B-01 保持关闭，嵌套不二次 `mergeAllowWrite` |
| `restrictGrant`：`AllowTools`/`AllowEntries` 交集，`AllowApproval=false`，不可提权 | `tool_registry.go:422-428`、`459-463`；`pipeline.go:423-429`；`execPipelineTool` 用当前 grant（`pipeline.go:112-122`）；`jobAllowWrite = grantAllowList(grant)`（`pipeline.go:137-141`） | 一致；嵌套子步与父 ceiling 取交集 |
| `enterComposite`：循环检测、深度 4、Stack 不可变派生；错误文案 | `tool_registry.go:300`、`450-464`：`composite cycle detected: ...`、`composite depth limit exceeded (4)`；`cloneToolGrant`/append 新切片（`359-365`） | 一致；父 Stack/map 不被修改 |
| 复合身份：pipeline `<fp>`、job `<jobID>`、llm 步 `agent:<prefix>:<stepID>` | `pipeline.go:466-480`、`494-519`；`aijob_exec.go:90-93`；`pipeline_http.go:79-90`；`definitionFingerprint` 用 `sha1(json.Marshal(def))`（`tool_registry.go:466-470`） | 行为一致；pipeline llm agent 标识字面多一层 `pipeline:` 前缀，见 IR12-0B-03 |
| 根模式入口：chat 根空预授权+AllowApproval、审批后复合根模式、`/api/pipeline/run`、scheduled 根 | `ai.go:1264-1274`（复合工具设 `agent:chat` 根、重置清理）；`pipeline.go:471-481`（chat 根进入 `pipeline:<fp>` Depth1）；`pipeline.go:482-489`（普通 agent 嵌套 ceiling）；`pipeline_http.go:79-90`（Depth0 根）；`aijob_exec.go:89-93`（job 根） | 一致；chat 审批（含 remembered，`ai.go:1205-1212`）走 `execChatTool` |
| `run_job` 根/嵌套状态透传：`RunJobNow`/`execAIJob` 不丢上层状态 | `aitools.go:1600-1616`（`jobEntryState` 写入执行 ctx）；`aijob_exec.go:89-94`（无状态时补 job 根，已有状态保留） | 一致；嵌套 `run_job` 携带 ceiling，chat 审批 `run_job` 根模式 |
| grant 经 `context.Context`/iris Values 传播，不改 `pipeline.RunContext` | `tool_registry.go:472-539`；`pipeline.go:56-58`（withToolContext 复制）；`aijob_agent.go:180,229,269`；`internal/pipeline` 无 diff | 一致；无共享可变 Stack/Depth 写入 `RunContext` |
| 既有单层行为与定时任务黑名单保持 | `toolStepGrant`/`llmStepGrant` 与旧 `allowWriteAllows`/`mergeAllowWrite` 等价（`aitool_alias.go:71-73`）；`aijob_target.go:55-63`、`449-491` 未改；`aijob_exec.go:81` 校验仍在 | 单层等价（`splitAllowWrite` trim 细节见 IR12-0B-05）；黑名单保持 |
| `pet`/`mail_advice` 无法进入复合、写工具拒绝 | `mail_advice` 走兼容 grant（`aijob_agent.go:169-179`），工具名单来自 `mail_advice` Profile（`mail_advice.go:84-94,120-127`），不含 execute 工具且不加入 `run_pipeline`/`run_job`，因此无法调用复合；但非只读写类 MCP search 仍按单层旧行为可执行 | 安全边界成立；与设计 §4.3“空集/写工具均拒绝”的字面口径有差异，见 IR12-0B-02；无审批写工具例外见 IR12-0B-08 |

## 测试证据核对

### 独立复跑记录（只读，不修改仓库）

| # | 命令 | 实际结果 |
|---|---|---|
| 1 | `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/server -run 'TestToolComposition|TestToolRegistry' -count=1` | `ok github.com/yiiewang/workbench/internal/server 2.198s`（PASS，无 data race） |
| 2 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/server -run 'TestToolComposition' -count=1 -v` | 6 个用例全部 PASS：`TestToolCompositionScopeGrants`、`TestToolCompositionCycleAndDepth`、`TestToolCompositionEntryStates`、`TestToolCompositionChatRootModeComposite`、`TestToolCompositionParallelStepsRace`、`TestToolCompositionExecPipelineToolGrant`；`ok ... 0.474s` |
| 3 | `CGO_ENABLED=1 go vet -tags sqlite_fts5 ./internal/server/ ./internal/config/... ./internal/pipeline/...` | 退出码 0，无输出 |
| 4 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/server/ ./internal/config/... ./internal/pipeline/... -count=1` | `internal/server ok 24.368s`；`internal/config ok 0.010s`；`internal/pipeline ok 1.215s`（12-0a A 组 + 既有 server/config/pipeline 全量通过） |
| 5 | `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...` | 退出码 0（通过） |

与 `DEL-070` 记录的命令一致，耗时差异（24.368s vs 24.423s 等）属环境波动；未发现结果伪造。

### B 组用例覆盖核对

| 测试计划条款 | 实际覆盖 | 结论 |
|---|---|---|
| TR-B01 B-02 负向（`tool/` 步骤不继承 `with.tools`） | `TestToolCompositionScopeGrants`（`tool_registry_test.go:326-404`）断言 `toolStepGrant.AllowTools` 空、`llmStepGrant` 含 `write_file`、`authorizeTool` Deny 文案、嵌套 `restrictGrant`；`TestToolCompositionChatRootModeComposite`（`:518-565`）真实 `execChatTool` 执行 `tool/write_file` 未在 `AllowWrite` 时拒绝 | 已覆盖（Chat 根真实负向 + helper 级） |
| TR-B01 B-01 根模式 `with.tools` 保留 | `TestToolCompositionScopeGrants` 断言 `llmStepGrant`/`pipelineStepContext` 在根/嵌套下授权结果；未执行真实 LLM 回合 | helper 级覆盖；受限于无模型/工具循环，合理但未做真实端到端 |
| TR-B01 非工具项 `api/`/`email:` 交集与 `jobAllowWrite` 传递 | 仅 `restrictGrant` map 断言（`api/tasks` 保留、`email:a@x.com` 被剔）；未通过 `execPipelineAPI`/`resolveAPIRequest`/`send_email`/`emailRecipientAllowed` 执行级断言 | **覆盖缺口**（代码核对正确，见 IR12-0B-01） |
| TR-B01 `pet`/`mail_advice` Deny、chat 审批 `run_job`、`/api/pipeline/run` 根、remembered 路径 | `jobEntryState`/`pipelineEntryState` 状态级覆盖（`:442-516`）；未覆盖 `execRunJob` 真实目标执行、`handlePipelineRun` 入口、`pet`/`mail_advice` 拒绝、remembered 审批执行 | **覆盖缺口**（见 IR12-0B-01） |
| TR-B02 循环/深度 4-5 / 根嵌套身份 | `TestToolCompositionCycleAndDepth`（`:406-440`）覆盖入栈/父不可变/循环/深度4允许5拒绝/并行独立；`TestToolCompositionEntryStates` 覆盖 root/chat/nested/cycle/job 状态；未跑真实 A→B→A 执行链、未直接测不同定义指纹区分 | 覆盖大部分；真实入口链/指纹区分未直接测（见 IR12-0B-01） |
| TR-B03 并行同层 + `-race` | `TestToolCompositionParallelStepsRace`（`:567-592`）同层两步并行执行 `tool/run_pipeline`；`-race` 通过；未显式断言内层写工具授权隔离（内层为 `read_file`，`!NeedApproval` 绕过集合判定） | 并发无竞争已证实；isolated-write 断言偏弱（见 IR12-0B-01） |
| TR-B04 单层/黑名单/既有回归 | 全量测试通过；`scheduledJobBlacklist`/`validateAIJobDefinition` 未改；A 组断言未改 | 已覆盖 |

## 发现清单

### 总览

| 编号 | 级别 | 对象 | 一句话问题 |
|---|---|---|---|
| IR12-0B-01 | NON-BLOCKING | `tool_registry_test.go:326-607`、`DEL-070:38-41` | B 组测试存在若干测试计划断言未落地（非工具条目执行级交集、`run_job`/`/api/pipeline/run` 根执行、`pet`/`mail_advice` 拒绝、真实嵌套写拒绝/循环链、remembered 路径），且并行测试内层 `read_file` 不检验写授权隔离 |
| IR12-0B-02 | NON-BLOCKING | `aijob_agent.go:165-180`、`mail_advice.go:120-127`、Design `:306/:314/:346` | `mail_advice` 采用兼容 grant 保留旧单层行为（非只读写 MCP search 仍可执行），与设计 §4.3“空集/写工具均被拒绝”字面不一致，但与 §6 #3/TR-B04“单层行为不变”一致；需明确口径 |
| IR12-0B-03 | NON-BLOCKING | `pipeline.go:431,467,480,496,509` vs Design `:279-280` | pipeline llm 步 agent 身份实际为 `agent:pipeline:<fp>:<stepID>`（多一层前缀），design 字面为 `agent:<pipelineFingerprint>:<stepID>`；job 栈直接 `job:<id>`→`agent:job:<id>:<step>`，无独立 `pipeline:<fp>` 层 |
| IR12-0B-04 | NON-BLOCKING | `ai.go:1271-1273`、`tool_registry.go:516-523`、`pipeline.go:482` | `execChatTool` 用零值 `toolGrant{}` 重置 iris Values 而非删除 key，`currentToolGrantFromIris` 会把零值判为存在；当前 chat 路径每次复合调用重设根标记故不可达，属潜在误判隐患 |
| IR12-0B-05 | NON-BLOCKING | `tool_registry.go:384-392`、`aijob_target.go:571`、`pipeline.go:259-267` | `splitAllowWrite` 对 `api/`/`email:` 条目做 `TrimSpace`，旧 `resolveAPIRequest` 对 `def.AllowWrite` 做精确 `containsString`；带空白条目在直接执行时可放行、定时校验仍拒绝，存在轻微行为漂移 |
| IR12-0B-06 | NON-BLOCKING | `DEL-069:11`、`MANIFEST.md:7,104,126,185`、Design `:5-20`、Test Plan `:5-15` | 文档状态/版本与占位符未同步：实施报告残留 `< 12-0a 冻结文件未改>`；Manifest 首屏仍写“需用户决定批准 V7”、详细条目仍 V5/V4；Design/Test Plan 首屏仍写 V4/待审查/未执行（N4-09 残留） |
| IR12-0B-07 | NON-BLOCKING | `DEL-070:38-41` | 测试报告把 TR-B01/TR-B03 标为 PASS，但部分断言仅由代码静态核对或 helper 级测试支撑；TR-B03“grant 不写入 pipeline.RunContext”无显式断言测试（由 `internal/pipeline` 无 diff 支撑） |
| IR12-0B-08 | NON-BLOCKING | `tool_registry.go:328-330`、Design `:235/:314/:345` | `authorizeTool` 对 `NeedApproval=false` 写工具（`create_task`/`remember`/`update_memory`/`forget`/`update_state`）无条件 Allow，不受 grant 交集约束；与 12-0a 规则一致且 Profile/tool 名单下不可达，但与设计“pet/mail_advice 任何写工具均被拒绝/嵌套不可提权”字面有边界歧义 |

### IR12-0B-01 `NON-BLOCKING`：B 组测试覆盖弱于测试计划/报告表述

- **证据**：
  - `tool_registry_test.go:326-607` 仅新增 6 个 `TestToolComposition*` 用例：
    - `TestToolCompositionScopeGrants`（`:326-404`）主要断言 helper（`toolStepGrant`/`llmStepGrant`/`restrictGrant`）与 `pipelineStepContext` 输出；嵌套场景用手工 `ceiling`，未走真实 `run_job`/嵌套 pipeline 执行。
    - `TestToolCompositionEntryStates`（`:442-516`）断言 `pipelineEntryState`/`jobEntryState` 状态对象与循环，但未验证 `/api/pipeline/run` handler、`execRunJob` 真实目标任务执行、chat 审批 `run_job` 完整链路。
    - `TestToolCompositionParallelStepsRace`（`:567-592`）内层步骤为 `tool/read_file`（`!NeedApproval`，`authorizeTool` 直接 Allow），无法证明内层写工具授权隔离；且未断言 `pipeline.RunContext` 字段未被写入。
    - 无 `pet`/`mail_advice` 拒绝 `run_pipeline`/`run_job` 的用例；无 `api/<path>` 非 GET / `email:<地址>` 经 `execPipelineAPI`/`send_email`/`jobAllowWrite` 的执行级交集用例；无 remembered 审批路径用例；无同定义 `llm` 步 with.tools 在 chat 根真实 LLM 回合中 Allow 的用例（因无模型，helper 级可接受）；无真实 A→B→A 自递归执行链与不同定义指纹区分用例。
  - 测试计划 TR-B01/TB-B02 `:113-131` 列出了上述确定性断言；`DEL-070:38-41` 将其整体标为 PASS，但实际依据多为 helper 状态断言 + 全量回归。
- **影响**：当前实现经代码核对满足设计语义，现有测试也验证了核心 helper/入口状态/并发无竞争；但若后续重构授权或状态传递，现有 B 组测试可能无法捕获 `AllowEntries` 执行链、`run_job` 根模式、`/api/pipeline/run` 根模式或 `pet`/`mail_advice` 拒绝路径的回归。测试报告表述略强于逐条断言，但未虚构执行结果（复跑均通过）。
- **建议**：后续（或本轮验收前）补齐低成本确定性用例：① `execPipelineAPI` 非 GET `api/` 在父子交集下的放行/拒绝与 `email:` 经 `send_email`/`jobAllowWrite` 拒绝；② `execRunJob` 在 chat 根/嵌套 grant 下的状态与 `validateAIJobDefinition`；③ `pet`/`mail_advice` 调用 `run_pipeline`/`run_job` 的 `authorizeTool` Deny；④ 并行步骤内部使用需审批写工具验证 grant 隔离；⑤ 为 `pipeline.RunContext` 无 Stack/Depth 字段加类型/静态断言或在报告中注明为源码审查结论。

### IR12-0B-02 `NON-BLOCKING`：`mail_advice` 兼容 grant 与设计 §4.3 空集口径差异

- **证据**：
  - 设计 V7 §4.3 `:306` 表格给 `pet`/`mail_advice` 自身步骤 grant 为“空集”，`:314` 称“其内部任何写工具均被拒绝”，§6 #2 `:345` 要求“`pet`/`mail_advice` 写/执行全拒”；但 §6 #3 `:346` 又要求“单层调用与定时任务黑名单行为不变”，测试计划 TR-B04 `:138` 要求“普通单层调用授权/执行与 12-0a 一致”。设计第 4 轮 N4-07 已指出该冲突。
  - 实现 `aijob_agent.go:165-180` 在 `opt.Grant == nil`（`mail_advice` 调用路径 `mail_advice.go:120-127` 未传 Grant）时用 `mergeAllowWrite(opt.AllowWrite, opt.ToolNames)` 构造兼容 grant（`Profile:"agent"`, `Stack:["agent:mail_advice"]`, `Depth:0`），保持旧单层行为：`mail_advice` Profile 允许的非只读 MCP search（`Access=write, NeedApproval=true`）仍在 `AllowTools` 中，可执行；`run_pipeline`/`run_job` 不在 Profile 工具名单（execute 且 Source=mcp 硬约束排除），`authorizeTool` 仍 Deny。
  - 实现报告 `DEL-069:47` 写明“邮件建议等独立 agent 调用走兼容 grant（mergeAllowWrite 等价）”；测试报告未覆盖该路径。
- **影响**：从安全边界看，`mail_advice` 仍无法进入复合工具，且非只读 MCP search 是单层既有能力，兼容实现避免了未获单独批准的单层收紧；但与批准的 V7 正文“空集/写工具均拒绝”字面不符，验收/后续测试口径不一致。
- **建议**：在用户验收前明确接受“保留 `mail_advice` 单层旧行为（兼容 grant）”并同步文档/测试（推荐，符合 N4-07 的选项二与 §6 #3），或若确需收紧则按独立行为变更处理并更新 §6 #3/TR-B04 及补测试。无需改动当前安全边界。

### IR12-0B-03 `NON-BLOCKING`：复合身份字符串与设计字面略有差异

- **证据**：`pipeline.go:431` 生成 `id := fmt.Sprintf("agent:%s:%s", state.agentPrefix, stepID)`；对 pipeline 根/嵌套，`state.agentPrefix` 为 `"pipeline:"+fp`（`pipeline.go:467,480,488`、`pipeline_http.go:84`），实际为 `agent:pipeline:<fp>:<stepID>`；设计 §4.2 `:280` 字面写 `agent:<pipelineFingerprint>:<stepID>`（job 路径为 `agent:job:<jobID>:<stepID>`，实现一致）。`jobEntryState`（`pipeline.go:496-518`）及 `execAIJob`（`aijob_exec.go:91-92`）的 job 栈为 `job:<id>` → `agent:job:<id>:<step>`，未额外出现 `pipeline:<fp>` 层（设计 `:279` 的“随后按目标进入 `pipeline:<fingerprint>` 或 `agent:job:<jobID>`”）。
- **影响**：身份仍由定义指纹/jobID/stepID 确定性组成，循环/深度判定正确，仅错误链文本与内部标识字面不一致；任务黑名单已禁止 scheduled job 内调 `run_pipeline`/`run_job`，job 栈差异当前不可观测。
- **建议**：统一文档描述（推荐在 §4.2 写明 `agent:pipeline:<fp>:<stepID>` 与实际 job 栈）或按字面去掉多余前缀；不影响验收。

### IR12-0B-04 `NON-BLOCKING`：零值 grant 写入 iris Values 被当作“存在”

- **证据**：`ai.go:1271-1273` 在 `execChatTool` 结束时设置 `irisKeyRootComposite=false`、`irisKeyToolGrant=toolGrant{}`；`tool_registry.go:520-523` 的 `currentToolGrantFromIris` 对非 nil 接口值直接类型断言返回 `(g, true)`，零值 `toolGrant{}` 会被认为存在；`pipeline.go:482` 与 `:511` 在非 root 标记下会把该零值当作嵌套 `ceiling`（空 AllowTools/AllowEntries），而非走“无上下文根模式”分支。
- **影响**：当前 chat 流程每次复合工具调用都由 `execChatTool` 重新设置根标记与 chat grant，重置后同一 ictx 不再直接进入 `pipelineEntryState`/`jobEntryState`，故生产路径不可达；`TestToolCompositionChatRootModeComposite:561-564` 甚至把零值当清理断言。但未来若在复合调用结束后复用同一 iris ctx 调用 `execRunPipeline`/`execRunJob`，会被误判为嵌套空 ceiling 而全拒。
- **建议**：将清理改为 `ctx.Values().Delete(irisKeyToolGrant)` / `Delete(irisKeyRootComposite)`，或在 `currentToolGrantFromIris` 中把零值（或无 `Profile/AllowTools/AllowEntries/Stack`）视为不存在；或在报告中明确这是不可达防御性分支。非阻断。

### IR12-0B-05 `NON-BLOCKING`：`splitAllowWrite` 对非工具条目 trim 与旧精确校验的细微差异

- **证据**：新 `splitAllowWrite`（`tool_registry.go:384-392`）先 `strings.TrimSpace(raw)`，再按 `api/`/`email:` 并入 entries；旧 `resolveAPIRequest`（`aijob_target.go:571`）用 `containsString(def.AllowWrite, "api/"+name)` 精确匹配原始字符串（不 trim）；`execPipelineAPI` 在 ctx 有 grant 时用 `grantAllowEntryList(g)` 重建 `AllowWrite`（`pipeline.go:260-267`）。`validateAIJobDefinition` 仍对原始 `def` 调 `resolveAPIRequest`（`aijob_target.go:468`）。
- **影响**：对规范输入无影响；仅当 `allowWrite` 含前后空白/脏字符串时，`/api/pipeline/run`/直接执行可能放行、scheduled 校验仍拒绝，产生执行路径不一致（非提权至未授权路径，仅格式宽容度差异）。`email:` 旧 `emailRecipientAllowed` 本就 trim，问题仅在非 GET `api/` 精确校验。
- **建议**：统一 trim 规则（例如 `resolveAPIRequest` 与 `validateAIJobDefinition` 同样基于 `splitAllowWrite` 或统一 trim），或在设计/注释中说明仅规范化条目；非阻断。

### IR12-0B-06 `NON-BLOCKING`：文档状态/版本与占位符未同步

- **证据**：
  - `DEL-069:11` 残留模板占位符字面 `< 12-0a 冻结文件未改>`，且同句后文“未修改 12-0a 已验收源码/测试/基线夹具（仅在本阶段扩展了 tool_registry.go/tool_registry_test.go）”表述自相矛盾（实际 12-0a 行为保留但文件确有 12-0b 扩展）。
  - `MANIFEST.md:7` 仍写“用户需要做什么：决定是否批准 12-0b 设计 V7 并授权实施/测试”，与同文件 `:6` 已实施/待审查矛盾；详细条目 `:104` DEL-054 仍 `Version: V5`、`:126` DEL-055 仍 `Version: V4`、`:185` Stage C 仍 V4。
  - Design 首屏 `:5-6`/`:20` 仍写“本 V4…待第 2 轮独立设计审查；设计未批准、实施未授权”；Test Plan 首屏 `:5-15` 仍写 V4/尚未执行（文首 `:15` 已 V6）。均为 `DEL-067` N4-09 残留。
- **影响**：追溯/状态判断歧义，不影响代码与测试结论。
- **建议**：验收前同步报告占位符、Manifest 首屏/详细条目/门禁、Design/Test Plan 首屏状态为 V7/V6/V10 与已批准/已实施现状。

### IR12-0B-07 `NON-BLOCKING`：测试报告 PASS 表述强于实际断言覆盖

- **证据**：`DEL-070:38` 将 TR-B01 全项标 PASS，但 `DEL-070` 未列出测试计划 TR-B01 中的非工具条目执行链、`pet`/`mail_advice` 拒绝、`run_job`/`/api/pipeline/run` 根执行、remembered 路径等用例；`DEL-070:40` 把“grant 不写入 `pipeline.RunContext`”列为 TR-B03 证据，但 `tool_registry_test.go` 无显式字段/类型断言，该结论来自 `internal/pipeline` 无 diff 的静态核对；`DEL-070:46` 仅承认 remembered/GET/真实 run_job 未覆盖，未承认上述其他缺口。报告 §2 命令结果与独立复跑一致。
- **影响**：不构成伪造结果；但验收读者可能高估 B 组自动化覆盖度，后续重构保障弱于“全项 PASS”印象。
- **建议**：将覆盖表拆分“自动化断言覆盖 / 代码与回归佐证”，诚实标注 helper 级与执行级差异；或在补测试（IR12-0B-01）后更新。

### IR12-0B-08 `NON-BLOCKING`：无审批写工具例外与“写工具全拒/不可提权”字面边界

- **证据**：`authorizeTool`（`tool_registry.go:328-330`）在所有 grant 下对 `!tool.NeedApproval` 直接 Allow，包括 `create_task`/`remember`/`update_memory`/`forget`/`update_state`（Access=write，NeedApproval=false，见 `tool_registry.go:70,84-87,91`）；设计 §3.5 `:235` 保留该 12-0a 规则，但 §4.3 `:314` 写 `pet`/`mail_advice` “其内部任何写工具均被拒绝”，§6 #2 `:345` 写“写/执行全拒”，§4.3 `:308-311` 嵌套交集“不可提权”。
- **影响**：通过 `pet`/`mail_advice` 的 Profile 工具名单（`tool_registry.go:234-243`）模型看不到 `create_task` 等工具，且 `execAgentTool` 有 `containsString(names, name)` 限制，实际不可达；pipeline 嵌套中若子定义包含 `tool/create_task`，`authorizeTool` 会无条件放行，未受父 grant 交集约束。这与 12-0a 既有“无审批写工具例外”一致（12-0a 也无需 allowWrite），不构成相对基线的提权，但与设计字面“任何写工具均被拒绝/嵌套不可提权”存在解释空间。
- **建议**：在设计/验收说明中明确“交集保护适用于 NeedApproval 写工具；无审批写工具例外沿用 12-0a（如未来要纳入，应作为单独行为变更评审）”；或在 B 组补一条 `tool/create_task` 在嵌套/空 grant 下预期 Allow 的确定性测试，防止后续误改 12-0a 授权语义。非阻断。

## 结论与验收建议

- **结论：PASS**（0 项 `BLOCKING`；8 项 `NON-BLOCKING`：IR12-0B-01~IR12-0B-08）。
- **核心判断**：
  1. V7 的关键安全与作用域语义（B-01/B-02 关闭、`toolStepGrant`/`llmStepGrant` 分离、嵌套 `AllowTools`/`AllowEntries` 交集、循环/深度 4、`agent:chat`/`pipeline:<fp>`/`job:<id>` 根/嵌套状态、context/iris 不可变传播、不改 `pipeline.RunContext`）均已在代码中实现，未发现可提权、可绕过嵌套交集、栈共享竞争或 12-0a/定时任务黑名单回归。
  2. 独立复跑 `TestToolComposition` 6 个用例、`-race`、全量 server/config/pipeline 回归、`go build`、`go vet` 均通过，与 `DEL-069`/`DEL-070` 记录一致。
  3. 范围合规：未修改授权外文件，未触碰既有前端与 `stage12-1` 文档，未 commit/push/deploy。
- **验收建议（不代表用户验收）**：
  - 可以进入用户验收；建议验收时明确确认两项口径：① `mail_advice` 保留单层旧行为（IR12-0B-02，兼容 grant）是否接受；② B 组测试缺口（IR12-0B-01）是否要求在验收前补齐非工具条目/`run_job`/`/api/pipeline/run`/`pet`/`mail_advice` 的确定性用例。
  - 建议顺手收敛文档占位符与版本（IR12-0B-06）及报告覆盖表述（IR12-0B-07）；IR12-0B-03/04/05/08 可记录为后续清理项，不阻断 12-0b 验收。
  - 本报告仅独立实施审查结论，**不等于用户验收**，也不构成 Commit/Push/部署授权；后续 Commit/Push/部署、基线追加仍需按决策流程另行授权。

## 审查记录

- 2026-12-24：完成 12-0b 实施工作区（`HEAD=0d12f06` 未提交改动）独立实施审查；对照 `DEL-054` V7 / `DEL-055` V6 / `DEL-067` / `DEL-068` 核对 `internal/server/{tool_registry.go,pipeline.go,pipeline_http.go,ai.go,aijob_agent.go,aijob_exec.go,aitools.go,tool_registry_test.go}` 与 `CHANGELOG.md`；独立运行只读测试/构建/vet 命令（见上表）；创建本报告 `DEL-071`；未修改任何源码、测试、配置、被审查文档或既有报告。
