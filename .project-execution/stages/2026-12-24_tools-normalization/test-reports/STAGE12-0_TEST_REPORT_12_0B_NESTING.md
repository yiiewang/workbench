# STAGE12-0 测试报告：tools 体系规范化 12-0b（复合嵌套保护）

## 首屏摘要（面向人）

- **一句话结论**：12-0b B 组测试与 `-race` 并发检查、全量 server/config/pipeline 回归、构建/vet 全部通过；未执行前端（无改动）。
- **当前状态**：`DEL-070` V1 已提交，待独立实施审查与用户验收。
- **需要你做什么**：审阅结果；等待实施审查后再验收。
- **关键要点**：
  1. 新增 6 个 `TestToolComposition*` 用例，覆盖作用域 grant、B-02 负向（tool 步骤不继承 with.tools）、根/嵌套状态、循环/深度、chat 根模式、并行 `-race`、工具授权；
  2. `go test -race ... -run TestToolComposition` 通过；
  3. 全量相关测试、`go build`、`go vet` 通过；A 组既有测试无修改通过。
- **未决问题 / 风险**：未对 `DEL-067` 全部非阻断建议逐条新增测试（如 remembered 审批二次路径、GET api）；真实模型/MCP 未调用。

> 文档类型：`TEST_REPORT`
> Deliverable ID：`DEL-070`
> Stage ID：`stage12-0` / Task ID：`TASK-002`
> 日期：2026-12-24

## 1. 环境与授权

- 仓库 `/data/workspace/workbench`；`CGO_ENABLED=1` + `-tags sqlite_fts5`。
- 授权：`DEL-068`（`DEC-20261224-020`）12-0b 实施与测试；不含 commit/push/部署。

## 2. 执行记录

| # | 命令 | 结果 |
|---|---|---|
| 1 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/server -run 'TestToolComposition' -count=1 -v` | PASS：`TestToolCompositionScopeGrants`、`TestToolCompositionCycleAndDepth`、`TestToolCompositionEntryStates`、`TestToolCompositionChatRootModeComposite`、`TestToolCompositionParallelStepsRace`、`TestToolCompositionExecPipelineToolGrant` |
| 2 | `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/server -run 'TestToolComposition' -count=1` | PASS（无 data race） |
| 3 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/server/ ./internal/config/... ./internal/pipeline/... -count=1` | PASS：server `ok 24.423s`、config `ok 0.009s`、pipeline `ok 1.215s` |
| 4 | `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...` | PASS |
| 5 | `CGO_ENABLED=1 go vet -tags sqlite_fts5 ./internal/server/ ./internal/config/... ./internal/pipeline/...` | PASS |

## 3. 用例结果追溯（B 组）

| 用例 | 状态 | 证据 |
|---|---|---|
| TR-B01 作用域/交集（B-01/B-02） | PASS | `TestToolCompositionScopeGrants`：`toolStepGrant` 不含 `with.tools`、`llmStepGrant` 仅含本步 with.tools；嵌套 ceiling 交集；根/嵌套 `pipelineStepContext`；`TestToolCompositionExecPipelineToolGrant` 拒绝/放行；`TestToolCompositionChatRootModeComposite` 真实 chat 根模式执行 `tool/write_file` 拒绝（未在 AllowWrite）与 AllowWrite 时通过授权 |
| TR-B02 身份/循环/深度 | PASS | `TestToolCompositionCycleAndDepth`（入栈/循环/深度 4-5/并行独立派生）；`TestToolCompositionEntryStates`（`pipelineEntryState`/`jobEntryState` 根/chat/嵌套/循环） |
| TR-B03 并发隔离 | PASS | `TestToolCompositionParallelStepsRace` + 上表 #2 `-race` 通过；grant 不写入 `pipeline.RunContext` |
| TR-B04 既有保持 | PASS | 上表 #3 全量既有测试通过（12-0a A 组 + 其他 server/config/pipeline） |
| 构建/vet | PASS | 上表 #4/#5 |

## 4. 未覆盖与限制

- 未新增 `DEL-067` 全部非阻断建议对应测试（如 remembered 审批再走 `execChatTool` 路径、GET api 不受 `AllowEntries` 影响、真实 `run_job` 目标执行）；其中 `pipelineEntryState`/`jobEntryState` 已覆盖状态规则。
- 未访问真实模型/MCP 服务；未运行前端测试（本阶段无前端改动）。
- 工作区既有未提交前端改动未纳入测试范围。
