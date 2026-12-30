# P3-2c AI Builder 工作流草案实施报告

## 首屏摘要（面向人）

- **一句话结论**：按设计 V1.1（`DEL-294`）实施工作流生成通道、只读策略（三处执行，`with.tools` 禁别名）、草案/发布适配与两个 HTTP 接口；`Build` 行为不变；无迁移/前端/依赖，未提交。
- **当前状态**：`SUBMITTED`；独立实施审查 `DEL-300` PASS（0 阻断）。
- **需要你做什么**：验收；commit/push/部署另行单独授权。

> 文档类型：`IMPLEMENTATION_REPORT`
> Deliverable ID：`DEL-298`
> Stage：`2026-12-30_ai-builder-workflow` / Task ID：`TASK-001`
> 授权依据：`DEC-20261230-006`（`DEL-297`）
> 日期：2026-12-30

## 1. 变更清单（与授权一致）

| 文件 | 类型 | 说明 |
|---|---|---|
| `internal/builder/builder.go` | 修改 | 抽出通用修复循环 `run`（Generate → `ExtractJSON` → parse，成功返回去围栏 JSON）与 `normalizeRequirement`；`Request` 增 `Tools`；`Build` 行为与签名不变 |
| `internal/builder/workflow.go` | 新增 | `ToolBrief`、`WorkflowPolicy`、`WorkflowResult`、`ParseWorkflowDefinition`、`CheckWorkflowStructure`、`BuildWorkflow`、工作流 system/user/repair prompt |
| `internal/builder/workflow_test.go` | 新增 | W1/W2 与 prompt 用例（6 个） |
| `internal/server/builder_workflow.go` | 新增 | `ErrWorkflowNotReadOnly`、`readOnlyToolSet`、`checkReadOnlyWorkflow`、`BuildWorkflowDraft`、`PublishBuilderWorkflow`、审计事件、`isWorkflowNameConflict` |
| `internal/server/builder_workflow_test.go` | 新增 | W3/W4/W5（6 个） |
| `internal/server/builder_http.go` | 修改 | 两个 handler、工作流 DTO、workflow 错误映射分支 |
| `internal/server/builder_http_test.go` | 修改 | W6 用例（2 个） |
| `internal/server/routes.go` | 修改 | 两条路由 |
| `internal/server/server.go` | 修改 | 限流字段注释改为两个生成接口共享 |
| `internal/server/builder_adapter_test.go` | 修改 | 路由断言扩为四条 |
| `CHANGELOG.md` | 修改 | `[Unreleased]` 增 P3-2c 条目 |

## 2. 第 2 轮设计审查 N 项落实

| 项 | 落实 |
|---|---|
| N-01 | 审计事件带 `OrgID`/`UserID`/`WorkflowID`，W4 断言 |
| N-02 | `ExtractJSON` 在 `run` 内执行，`RawJSON` 无围栏；`Build` 既有断言通过 |
| N-03 | 发布路径复用 `ParseWorkflowDefinition` + `CheckWorkflowStructure` + 只读策略；缺 prompt 版本发布被拒（W5） |
| N-04/N-05/N-06/N-08 | 写入 §4 已知限制 |
| N-07 | 使用包级 `scheduledJobBlacklist`；`readOnlyToolSet` 以 `ByName` 首见优先 |
| N-09 | `server.go` 限流注释已更新 |
| N-10 | 发布空 ID 返回专门文案 "wfId and versionId are required" |
| N-11 | 使用 `business.MaxJSONBytes`；`with.tools:[]` 视为无 tools（与运行期 `stepToolNames` 一致） |
| N-12 | 工作流生成仍受 `builderEnabled`（依赖 business 开关）门控，记为已知行为 |
| N-13 | W5 补 `allowWrite` 非空拒绝；W6 重名用例通过 |
| N-14 | 行号漂移仅限设计文档，不影响实现 |

## 3. 与设计的偏差（`DEL-300` 判为非阻断）

- 工具清单排序、上限 40、描述截断 120 rune 在 `builder.WorkflowSystemPrompt` 内完成（设计写由 server 完成），效果等价。
- `BuildWorkflowDraft` 直调路径未单独判 `s.cfg == nil`（生产装配保证非 nil；HTTP handler 已判）。
- `builder.go` 包注释仍只描述业务定义通道。

## 4. 已知限制（随验收接受）

1. **发布后工具目录漂移**：只读判定基于生成/发布时刻的工具目录快照。若发布后管理员把某个 MCP/插件工具改为需审批，已发布工作流中 `llm` 步 `with.tools` 列出的该工具在**所有运行路径**上仍会经 `llmStepGrant` 预授权而免审批执行；`tool/*` 步则会被拒绝。属既有运行期授权链路，本切片不改。
2. **job 级 `allowWrite`**：定时任务引用已发布工作流时会以任务级 `allowWrite` 覆盖定义授权（`aijob_target.go:175-176`）；当前不突破只读，因为模型可用工具只来自步骤 `with.tools`，且 `execAgentTool` 再按名字白名单校验（`aijob_agent.go`）。未新增专门回归用例。
3. **合成工具**：`update_state` 不在 `toolCatalog()` 中，天然不进只读集合；只读工具的读取范围沿用 FS Provider 的用户根限定。
4. **工具描述信任边界**：system prompt 拼接注册表中（含 MCP 服务返回）的工具描述，属服务端配置信任边界。
5. 工作流生成受 `builderEnabled`（依赖 business 服务）门控；新建重名在 LLM 生成后才返回 409 且已消耗限流额度。
