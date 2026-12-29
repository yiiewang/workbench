# P3-2 AI Builder 实施报告

## 首屏摘要（面向人）

- **一句话结论**：按设计 V1.1（`DEL-270`）分两步实施完成：`internal/builder` 与 `internal/server/builder_adapter.go`；无迁移/HTTP/依赖，未提交。
- **当前状态**：`SUBMITTED`；独立实施审查 `DEL-275` PASS（0 阻断）。
- **需要你做什么**：验收；commit/push/部署需另行单独授权。

> 文档类型：`IMPLEMENTATION_REPORT`
> Deliverable ID：`DEL-273`
> Stage：`2026-12-29_ai-builder` / Task ID：`TASK-001`
> 授权依据：`DEC-20261229-021`（`DEL-272`）
> 日期：2026-12-29

## 1. 变更清单（与授权一致）

| 文件 | 类型 | 说明 |
|---|---|---|
| `internal/builder/builder.go` | 新增 | 错误哨兵、常量、`Generator`/`Request`/`Attempt`/`Result`/`Builder`、`Build` 修复循环 |
| `internal/builder/prompt.go` | 新增 | 封闭词汇 system prompt、`UserPrompt`/`RepairPrompt`、`ExtractJSON`、UTF-8 安全截断 |
| `internal/builder/{builder,prompt}_test.go` | 新增 | T1~T4 |
| `internal/server/builder_adapter.go` | 新增 | `llmGenerator`、`newBuilderEnabled`、`BuildBusinessDraft`、`appendBuilderDrafted` |
| `internal/server/builder_adapter_test.go` | 新增 | T5/T6 |
| `internal/server/server.go` | 修改 | 新增 `builderEnabled bool` 字段 |
| `internal/server/app.go` | 修改 | `srv.builderEnabled = newBuilderEnabled(srv)` |
| `CHANGELOG.md` | 修改 | `[Unreleased]` 增 P3-2 条目 |

## 2. 与设计的偏差（均已由 `DEL-275` 判为非阻断，N-05）

- `Build` 生成器出错直接返回 `ErrGenerate` 哨兵（设计写 `fmt.Errorf("%w", ErrGenerate)`），语义等价。
- `llmGenerator` 除 `finish=="length"` 外，出现 `ToolCalls` 也视为失败（payload 本就不带 tools，作为额外保险）。
- `requirementRunes` 按去首尾空白后的长度计算，与 `Build` 的校验口径一致。

## 3. 实施中的问题与处理

- 无编译/测试失败返工；fake LLM 采用新建 Registry 整体替换 `srv.caps`（§9 N-07），未触发 `ErrDuplicateProvider`。
