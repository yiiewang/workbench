# P3-2b AI Builder HTTP 入口测试报告（10.1 模板）

## 文档元数据

- Deliverable ID：`DEL-287`
- 阶段标识：`2026-12-30_ai-builder-http` / Task ID：`TASK-001`
- Version：V1 / Status：`SUBMITTED`
- Owner Role：Maintainer（验证执行）
- 关联测试计划：`DESIGN_AI_BUILDER_HTTP.md` V1.2 §5（H1~H10）
- 被执行实现版本：`main` 工作树（未 commit，基于 `f0055a7`）
- 测试环境：Linux，`go test -tags sqlite_fts5`，testify，iris httptest，`-race`
- Created At：`2026-12-30`（具体时刻 `UNAVAILABLE`）

## 1. 执行证据

Maintainer：
1. `go build -tags sqlite_fts5 ./...` — PASS
2. `go vet -tags sqlite_fts5 ./internal/...` — PASS
3. `go test -tags sqlite_fts5 -count=1 ./internal/...` — PASS（全部包；`sqlitevec` 无测试文件）
4. `go test -tags sqlite_fts5 -race -count=1 -run 'TestBuilder|TestBuildBusinessDraft' ./internal/server/` — PASS（20.883s）

独立审查员复跑（`DEL-288`）：build/vet PASS；相关 13 个用例 PASS；`-race` PASS；`-count=3` 稳定 PASS；`git diff --check` PASS。

未执行：真实 LLM 网关、前端、部署（不在范围/未授权）。

## 2. 执行摘要

- 测试目标：10（H1~H10）；`PASS` 10；`FAIL` 0；`UNKNOWN` 0
- `NOT COVERED`：真实 LLM 端到端、前端、部署

## 3. 测试矩阵

| 目标 | 用例 | 实际断言 | 状态 | 未证明范围 |
|---|---|---|---|---|
| H1 生成成功 | `TestBuilderHTTPDraftThenPublish` | 200、`version.status=validated`、`publishedVersionId` 空、`currentVersionId==version.id`、模拟 `valid=true`、`attempts=[{n:1}]`、LLM 调用 1 次、发布事件 0 | PASS | — |
| H2 发布/冲突 | 同上 | 空白 `versionId` 400；带空格 `versionId` 发布 200 且 `publishedVersionId` 正确、发布事件 1；未校验版本 409 `40903`；同名新建 409 `40903` | PASS | 400 未断言 code、缺 `versionId` 键（审查 N-05/N-01） |
| H3 鉴权/隔离 | `TestBuilderHTTPAuthAndOwnerIsolation` | 两接口未鉴权 401；用户 B 对 A 的定义生成/发布均 404、LLM 0 次、A 的发布指针未变；A 自己发布 200 | PASS | — |
| H4 参数 | `TestBuilderHTTPRequestValidation` | 空需求/缺 name/未知网关 400 `40002` 且 LLM 0 次；非法 JSON 400 `40001`；两接口超 32KiB 413 | PASS | — |
| H5 模型失败/AI 配置 | `TestBuilderHTTPModelFailuresAndAIConfig` | 3 次非法 422 `42201` 且 `attempts` 长 3；上游错误 502 `50203` 且响应不含密钥；6 次 503 后恢复配置仍可 5 次（证明 503 不计额度） | PASS | `attempts` 内容只断言长度 |
| H6 限流 | `TestBuilderHTTPRateLimit` | 5 次参数非法 400 后第 6 次 429（证明参数校验前计数）且固定文案；其他用户不受影响；窗口过期恢复 | PASS | 其他接口不受影响未实测 |
| H7 审计 | `TestBuilderHTTPAuditRecordsKeysOnly` | 审计响应不含需求哨兵值；该行 `fields` 恰为 `requirement`、`name` | PASS | — |
| H8 超时 | `TestBuilderHTTPTimeout` | 50ms 上限 + 阻塞 LLM → 504 `50401`；`defer` 恢复全局变量 | PASS | — |
| H9 回归 | 全量 + `TestBuilderWiringAndNoRoutes` | 全部包 PASS；恰有两条 `/api/builder/` 路由 | PASS | — |
| H10 取消 | `TestBuilderHTTPClientCanceled` | LLM 被调用后取消请求 → 499 `49901`，handler 及时返回 | PASS | — |

## 4. 已知限制

- `sampleJson` 实际可用空间受 32KiB 请求体上限约束。
- 新建重名在 LLM 生成后才返回 409，且已消耗一次限流额度。
