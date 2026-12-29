# P3-2 AI Builder 测试报告（10.1 模板）

## 文档元数据

- Deliverable ID：`DEL-274`（登记于 `2026-12-29_ai-builder/MANIFEST.md`）
- 阶段标识（目录名）：`2026-12-29_ai-builder`
- Task ID：`TASK-001`
- Version：V1
- Status：`SUBMITTED`
- Owner Role：Maintainer（验证执行）
- 关联测试计划：`DESIGN_AI_BUILDER.md` V1.1 §7（T1~T7）与 §9（N-07/N-08）
- 被执行实现版本 / 分支：`main`（工作树实现，尚未 commit；基于 `6e202e9`）
- 测试环境与工具链：Linux，`go test -tags sqlite_fts5`，testify，`-race`
- Created At / Updated At：`2026-12-29`（具体时刻 `UNAVAILABLE`）

## 1. 测试对象与执行证据

- 测试范围：`internal/builder`、`internal/server/builder_adapter.go`、`internal/server/{app,server}.go` 装配。
- 实际执行命令与结果（Maintainer）：
  1. `go build -tags sqlite_fts5 ./...` — PASS。
  2. `go vet -tags sqlite_fts5 ./internal/...` — PASS。
  3. `go test -tags sqlite_fts5 -count=1 ./internal/...` — PASS（22 个包；builder 0.006s、business 0.006s、db 6.852s、server 33.110s 等；`sqlitevec` 无测试文件）。
  4. `go test -tags sqlite_fts5 -race -count=1 ./internal/builder/ ./internal/business/` — PASS（1.025s / 1.026s）。
  5. `go test -tags sqlite_fts5 -race -count=1 -run 'Build|Builder|Business' ./internal/server/` — PASS（8.886s）。
- 独立审查员复跑（`DEL-275` §验证）：build/vet/上述测试与 `-race` 均 PASS；`TestMigrationsBaselineSchema|TestMigrationSchemaDigest` PASS（E2E schema 保持 76/38/38）。
- 未执行项：真实 LLM 网关端到端（仅 fake Provider）、HTTP/UI 入口（本切片不提供）、部署（未授权）。

## 2. 执行摘要

- 测试目标总数：7（T1~T7）
- `PASS`：7
- `FAIL`：0
- `UNKNOWN`：0
- `NOT COVERED`：3（真实 LLM 端到端、HTTP/UI、部署）
- 结论摘要：严格解码边界、修复循环、错误不泄露、LLM 前置校验、不发布、SaveDraft 不动发布指针、审计内容最小化均有真实断言与执行证据。

## 3. 测试矩阵与测试意图一致性

| 测试目标 | 测试用例 / 函数 | 追溯关系 | 实际断言与证据 | 状态 | 未证明范围 |
|---|---|---|---|---|---|
| T1 ExtractJSON | `prompt_test.go` `TestExtractJSON` | §4 | 4 种围栏/空白形态提取一致；空/非对象/`null`/前置文字/裸围栏返回 `ErrInvalidDefinition`；超长返回 `ErrInputTooLarge` | PASS | — |
| T2 Prompt | `TestSystemPromptListsClosedVocabulary`、`TestExampleDefinitionIsValid`、`TestUserAndRepairPrompt`、`TestTruncateBytesKeepsValidUTF8` | §4.2 | system 含全部类型/规则/正则/禁止键；示例定义通过 `ParseDefinition`；需求只进分隔块且不在 system；Repair 截断且 UTF-8 合法 | PASS | Rule `enum` 未单独断言（审查 N-04） |
| T3 Build 编排 | `builder_test.go` 6 个用例 | §4.1 | 首轮成功 `Attempts=[{1}]`；非法→修复成功且第 2 轮 prompt 含上次回复与错误；耗尽 `ErrNoValidDraft` 且调用 3 次；Generator 错误 `ErrGenerate`、调用 1 次、不含原始文本；ctx 取消 `context.Canceled`；空/超长需求与禁用均不调用 Generator | PASS | — |
| T4 安全回归 | `TestBuildRejectsUnsafeReplies` | §8 | `expr`/`code`/尾随数据/超大/非 JSON 均 `ErrNoValidDraft` 且 `RawJSON` 为空 | PASS | — |
| T5 Server 入口 | `builder_adapter_test.go` 4 个用例 | §5.2/§5.3 | 新建：`validated`、`CurrentVersionID==Version.ID`、发布指针为空、模拟有效、payload 无 `tools` 且 `_thinking=false`、发布事件 0、审计事件 1 条且不含需求原文、`attempts=1`；SaveDraft：v2、`PublishedVersionID==v1`、非法 sample `Valid=false` 无错误、发布事件数不变；名称空/网关缺失/跨 owner 均在 LLM 前拒绝（`calls==0`）；上游密钥不泄露；`finish=length` 失败；非法输出不落库且无审计 | PASS | SaveDraft 路径审计、Validate 失败路径、payload 其他键（审查 N-04） |
| T6 装配 | `TestBuilderWiringAndNoRoutes` | §5.1 | `newWithDeps` 后 `builderEnabled=true`；路由无 `builder`；`&Server{}`/nil Server `ErrDisabled` | PASS | business 被禁用但非 nil 的分支（审查 N-04） |
| T7 全量 | §1 命令 1~5 | §7 | 全部 PASS；E2E schema 仍 38 | PASS | — |

## 4. 已知限制与残余风险

- 只用 fake LLM，未验证真实模型的生成成功率；成功率不影响安全边界（全部经 `ParseDefinition`）。
- 审查 N-03：SaveDraft 成功但重取 `GetDefinition` 失败的极端路径不写 `builder_drafted`；草案本身仍有 P3-1 同事务的 `business.draft_saved` 事件。
