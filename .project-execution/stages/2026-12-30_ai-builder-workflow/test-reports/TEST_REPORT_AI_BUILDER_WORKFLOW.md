# P3-2c AI Builder 工作流草案测试报告（10.1 模板）

## 文档元数据

- Deliverable ID：`DEL-299`
- 阶段：`2026-12-30_ai-builder-workflow` / Task ID：`TASK-001`
- Version：V1 / Status：`SUBMITTED`
- Owner Role：Maintainer（验证执行）
- 关联测试计划：`DESIGN_AI_BUILDER_WORKFLOW.md` V1.1 §8（W1~W7）
- 被执行实现版本：`main` 工作树（未 commit，基于 `24ad005`）
- 测试环境：Linux，`go test -tags sqlite_fts5`，testify，iris httptest，`-race`
- Created At：`2026-12-30`（具体时刻 `UNAVAILABLE`）

## 1. 执行证据

Maintainer：
1. `go build -tags sqlite_fts5 ./...` — PASS
2. `go vet -tags sqlite_fts5 ./internal/...` — PASS
3. `go test -tags sqlite_fts5 -count=1 ./internal/...` — PASS（全部包；`sqlitevec` 无测试文件）
4. `go test -tags sqlite_fts5 -race -count=1 ./internal/builder/` — PASS
5. `go test -tags sqlite_fts5 -race -count=1 -run '<builder 相关>' ./internal/server/` — PASS（33.711s）

独立审查员复跑（`DEL-300`）：build/vet PASS；builder 与 server 定向测试 PASS；`-race` PASS；`-count=3` 稳定 PASS。

未执行：真实 LLM 网关、前端、部署、定时任务引用已发布工作流的端到端运行。

## 2. 执行摘要

- 测试目标 7（W1~W7）：`PASS` 7；`FAIL` 0；`UNKNOWN` 0
- `NOT COVERED`：真实 LLM、前端、部署、job 级 `allowWrite` 端到端回归

## 3. 测试矩阵

| 目标 | 用例 | 实际断言 | 状态 | 未证明范围 |
|---|---|---|---|---|
| W1 严格解码 | `TestParseWorkflowDefinition`、`TestCheckWorkflowStructure` | 合法通过；`with` 任意键可解码；顶层/步骤未知字段、尾随、空 steps、`allowWrite`、`null`、超长拒绝；缺 id、成环、缺/空/非字符串 prompt 结构拒绝 | PASS | — |
| W2 生成循环 | `TestBuildWorkflowFirstAttempt`、`...RepairsStructureAndPolicy`、`...ExhaustsAndGuards`、`TestWorkflowSystemPrompt` | 去围栏 `RawJSON`；缺 id/缺 prompt 进入修复后成功；policy 拒绝原因进入工作流修复 prompt；三轮皆败 `ErrNoValidDraft` 无 `RawJSON`；nil policy/空 Tools/禁用不调用 Generator；上游错误不泄露；prompt 排序/上限 40/截断 120/需求不进 system；`Build` 既有 12 用例通过 | PASS | 成环经 `BuildWorkflow` 修复轮未单测（审查 N-05） |
| W3 只读策略 | `TestReadOnlyToolSet`、`TestCheckReadOnlyWorkflow` | 只读集合含 `list_tasks`/`read_file`/只读 MCP，排除写、执行、需审批 MCP、别名；24 种绕过全部 `ErrWorkflowNotReadOnly` | PASS | `update_state` 未显式列举（审查 N-04） |
| W4 草案适配 | `TestBuildWorkflowDraftCreatesValidatedDraft`、`...SaveDraftKeepsPublished`、`...Rejections` | 重取后 `validated` 且 `ValidatedAt` 非空；system prompt 含只读工具不含写工具、payload 无 tools；无发布事件；审计 payload 键集合精确且不含需求；v1 仍 published、v2 validated；缺名/跨 owner 不调用 LLM；写工具输出三轮失败不落库无审计 | PASS | — |
| W5 发布复检 | `TestPublishBuilderWorkflow` | Builder 草案发布成功（ID 带空格亦可）；P2-1 Validate 放行 `llm with.tools:["write_file"]` 但 Builder 发布拒绝；`allowWrite` 非空、缺 prompt 版本拒绝；版本不属工作流 `ErrUnauthorizedOwner`；空 versionID `ErrInvalidInput` | PASS | — |
| W6 HTTP | `TestBuilderHTTPWorkflowDraftThenPublish`、`...FailuresAndSharedLimit` | 401；生成 200 结构；跨用户发布 404；空 versionId 400 专门文案；发布 200；重名 409 文案；非只读发布 400；AI 未配置生成 503 但发布 200；三轮写工具 422 带 attempts；业务定义用满 5 次后工作流 429；超时 504 | PASS | — |
| W7 回归 | 全量 + 路由断言 | 全部包 PASS；四条 `/api/builder/` 路由 | PASS | — |

## 4. 已知限制

见实施报告 `DEL-298` §4。
