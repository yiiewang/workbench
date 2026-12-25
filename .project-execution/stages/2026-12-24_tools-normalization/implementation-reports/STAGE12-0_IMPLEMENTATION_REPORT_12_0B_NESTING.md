# STAGE12-0 实施报告：tools 体系规范化 12-0b（复合嵌套保护）

## 首屏摘要（面向人）

- **一句话结论**：已按批准的 `DEL-054` V7 实现作用域 grant（`toolStepGrant`/`llmStepGrant`）、嵌套权限交集、复合调用栈/循环/深度保护与不可变上下文传播；保留既有单层行为与定时任务黑名单，未改前端/DB/配置，未提交。
- **当前状态**：`DEL-069` V1 已提交，待独立实施审查（`DEL-071`）与用户验收。
- **需要你做什么**：等待实施审查结果后再验收；当前无需操作。
- **关键要点**：
  1. 修改 `tool_registry.go`（grant 作用域/交集/栈/上下文）、`pipeline.go`（步骤 grant、根/嵌套模式、工具/API/LLM 授权）、`pipeline_http.go`（API 根模式）、`ai.go`（chat 根 grant/复合工具根标记）、`aijob_agent.go`（agent Grant）、`aijob_exec.go`/`aitools.go`（job 根/嵌套状态）、`tool_registry_test.go`（B 组测试）、`CHANGELOG.md`；
  2. `with.tools` 只作用于对应 `llm` 步（`llmStepGrant`），不泄漏到同定义 `tool/` 步骤；嵌套子复合与父 grant 取交集；
  3. `< 12-0a 冻结文件未改>`：未修改 12-0a 已验收源码/测试/基线夹具（仅在本阶段扩展了 `tool_registry.go`/`tool_registry_test.go` 的 12-0b 能力）；需在实施审查中核对范围。
- **未决问题 / 风险**：`DEL-067` 的 9 项非阻断建议中部分未逐一实现文档补充（如 GET api、remembered 审批路径测试），待实施审查评估；未 commit/push/deploy。

> 文档类型：`IMPLEMENTATION_REPORT`
> Deliverable ID：`DEL-069`
> Stage ID：`stage12-0` / Task ID：`TASK-002`（12-0b）
> 日期：2026-12-24

## 1. 授权与范围

- 授权依据：`DEL-068`（`DEC-20261224-020`）：批准 12-0b 设计 V7，授权 12-0b 实施与测试；不含 Commit/Push/部署。
- 工作区既有未提交前端改动、`stage12-1` 文档未触碰。

## 2. 修改文件与内容

| 文件 | 变更 |
|---|---|
| `internal/server/tool_registry.go` | `toolGrant` 扩展 `Profile/AllowTools/AllowEntries/Stack/Depth`（保留 `AllowWrite` 兼容）；`authorizeTool` 支持集合/兼容两种判定；新增 `splitAllowWrite`、`toolStepGrant`、`llmStepGrant`、`restrictGrant`、`enterComposite`（循环/深度，`maxToolCompositionDepth=4`）、`definitionFingerprint`、`grantAllowList`/`grantAllowEntryList`、`pipelineExecState` 与 context/iris 传播 helper |
| `internal/server/pipeline.go` | `withToolContext` 复制 grant；`execPipelineTool` 按当前 grant 授权并以 grant 重建 `jobAllowWrite`；`execPipelineAPI` 按 grant `AllowEntries` 校验非 GET API；`execPipelineLLM` 将作用域 grant 传入 `aiChatAgentWith`；`runPipeline` 按步骤计算 `toolStepGrant`/`llmStepGrant`（根/嵌套模式）并压入 `agent:<prefix>:<stepID>`；新增 `pipelineStepContext`、`pipelineEntryState`、`jobEntryState`；`execRunPipeline` 以根/嵌套状态执行 |
| `internal/server/pipeline_http.go` | `/api/pipeline/run` 根模式状态（`pipeline:<fp>` 根，Depth 0） |
| `internal/server/ai.go` | chat 根 grant（`Stack=["agent:chat"]`、`AllowApproval=true`）；`runToolWithApproval` 使用 `authorizeTool` 与 `execChatTool`；chat 批准的复合工具以根模式执行（临时根标记/grant，执行后清理） |
| `internal/server/aijob_agent.go` | `agentOptions` 增加 `Grant *toolGrant`；`aiChatAgentWith` 使用显式 grant 或兼容 grant，并将 grant 放入工具执行上下文；`execAgentTool` 使用带 grant 的 ctx |
| `internal/server/aijob_exec.go` | `execAIJob` 无状态时默认根状态（`job:<id>` 根 Depth 0），保留上层传入的根/嵌套状态 |
| `internal/server/aitools.go` | `execRunJob` 通过 `jobEntryState` 计算根/嵌套状态并写入执行 ctx |
| `internal/server/tool_registry_test.go` | 新增 B 组测试：`TestToolCompositionScopeGrants`、`TestToolCompositionCycleAndDepth`、`TestToolCompositionEntryStates`、`TestToolCompositionChatRootModeComposite`、`TestToolCompositionParallelStepsRace`、`TestToolCompositionExecPipelineToolGrant`（既有 A 组断言未修改） |
| `CHANGELOG.md` | `[Unreleased]` 新增 12-0b 条目 |

补充说明：实现中将组合 helper 放在 `tool_registry.go`（未新增独立生产文件）；相对设计 V7 文件清单未新增文件，未改前端、DB/迁移、配置、`docs/`。

## 3. 实现与设计对应要点

- **B-01**：`/api/pipeline/run`、chat 批准 `run_pipeline`/`run_job`、scheduled 根均按定义自身作用域执行；`llm` 步 `with.tools` 在 `llmStepGrant` 中保留。
- **B-02**：`tool/`/`api/` 步骤使用 `toolStepGrant(def)`（仅 `AllowWrite`）；同定义 `tool/write_file` 不因 `llm` 步 `with.tools` 被授权（`TestToolCompositionScopeGrants` / `TestToolCompositionChatRootModeComposite` 覆盖）。
- **嵌套交集**：`restrictGrant` 对 `AllowTools` 与 `AllowEntries` 分别取交集；`run_pipeline`/`run_job` 嵌套调用传当前 grant 作为 ceiling；子 `llm` 步 `with.tools` 亦受 ceiling 约束。
- **身份/深度**：pipeline 用 SHA1(canonical JSON of Definition) 指纹、job 用 `job:<id>`、llm 步 agent 用 `agent:<prefix>:<stepID>`；根 Depth 0，进入子复合 +1，>4 拒绝；循环拒绝。
- **并发**：grant 以不可变值在 `context.Context` 传递（不放入 `pipeline.RunContext`）；`enterComposite`/`restrictGrant` 复制切片/新建 map；同层并行步骤互不共享可变状态。
- **兼容**：`authorizeTool` 在 `AllowTools == nil` 时沿用 12-0a `AllowWrite` 展开语义，既有 A 组测试与单层调用行为不变；邮件建议等独立 agent 调用走兼容 grant（`mergeAllowWrite` 等价）。

## 4. 验证结果（真实执行）

- B 组定向：`CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/server -run 'TestToolComposition' -count=1` → 全部 PASS。
- 并发检查：`CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/server -run 'TestToolComposition' -count=1` → PASS（含并行 `run_pipeline` 步骤）。
- 全量相关：`CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/server/ ./internal/config/... ./internal/pipeline/... -count=1` → server `ok 24.423s`、config `ok 0.009s`、pipeline `ok 1.215s`。
- 构建/vet：`CGO_ENABLED=1 go build -tags sqlite_fts5 ./...`、`go vet` → 通过。
- 详细证据见 `DEL-070` 测试报告。

## 5. 未完成/待办

- 独立实施审查 `DEL-071` 待进行；用户验收、基线追加、Commit/Push/部署均未执行。
- 设计审查 `DEL-067` 的 9 项非阻断建议（文档措辞/额外测试覆盖等）未逐项落实，待实施审查记录是否接受。
