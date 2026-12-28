# Agent Runtime 与工具执行管线（P1-S5-1）独立实施复审报告（第 2 轮）

## 首屏摘要（面向人）

- **一句话结论**：第 1 轮 `DEL-168` 的两项阻断整改已完成并复核关闭：**I-01** 已在 `internal/server/aijob_agent.go:176-191` 补齐 `RunRequest.System`/`Prompt`（`:179-180`），Runtime 的内置 system 回退/工具预算/prompt 使用链路与设计 V4 及原 `aiChatAgentWith` 一致；**I-02** 已删除 `internal/server/tool_pipeline_test.go` 中未使用的 `run`，测试包恢复编译。本轮按指定命令只读复跑：全量测试、`-race` 子集、`go build`、`go vet` 全部 PASS；未引入新阻断。仍存在 N-01~N-07（其中 N-01 测试产物/弱断言、N-02 allowSession 分支测试绕过、N-03 集成消息断言不足等仍为非阻断）。**整体结论 CONDITIONAL PASS（0 项 BLOCKING）**，建议在清理 N-01 工作区测试产物后进入用户验收/提交授权流程。
- **当前状态**：`DEL-169` 第 2 轮独立实施复审完成（静态审查 + 只读复跑；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；整改后测试真实通过，未 commit/push。
- **用户需要做什么**：确认是否接受本轮 CONDITIONAL PASS 并推进用户验收；提交前请清理未跟踪的 `internal/server/acme/alice/a.md`（N-01），其余 N 项可作为后续测试质量优化，不要求再次实施审查。
- **关键要点**：
  1. **I-01 关闭**：`aijob_agent.go:179-180` 现已 `System: opt.System, Prompt: opt.Prompt`；`agent_runtime.go:37-44` 继续执行 `System` 空则 `defaultAgentSystem`、`messages=[system, user(req.Prompt)]`，`:55-61` 工具预算提示未变；`TestAgentRuntimeDelegationAndKind`（`agent_runtime_test.go:40,48-49`）新增 `fr.req.System=="custom system"`、`fr.req.Prompt=="p"` 断言。全量测试中 `aijob_agent`/`pet_attention`/`mail_advice`/pipeline 等既有测试 PASS。
  2. **I-02 关闭**：`tool_pipeline_test.go:31-38` 已移除未使用 `run`（现为 `p, req, _ := ...`）；`go test` 全量、`-race` 子集、`go vet` 均真实通过；`TEST_REPORT_AGENT_RUNTIME.md:23-31` 的整改后复测记录与本轮结果一致（server 耗时略有差异属正常波动）。
  3. **残留非阻断项**：N-01 `TestToolPipelineInteractiveFakeApprover` 仍写入仓库相对路径 `internal/server/acme/alice/a.md`（本轮复跑后 mtime 更新，仍为未跟踪文件，注释/断言仍不准确）；N-02 `approval_adapter_test.go:25,45-51` 的 `allowSession` 用例被 `allowed` 短路绕过；N-03 新增断言覆盖 fake Runtime 字段，但仍缺真实上游 `messages` 集成断言；N-04~N-07（`DecisionAllowSession` 契约偏差、interactive `post` 不可达/`approver==nil` 绕过、static Run error 优先级、Manifest 版本/门禁元数据）保持第 1 轮记录；均不阻断行为等价与本次验收结论。
  4. **命令记录**：全量 `go test ... -count=1` PASS（server 30.028s）；`-race` 子集 PASS（server 10.294s）；`go build` exit 0；`go vet` exit 0。临时二进制烟测本轮未复跑（测试报告宣称已通过，见“审查对象/命令记录”）。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-169` |
| Stage | `2026-12-28_agent-runtime` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-28 |
| 文档类型 | `IMPLEMENTATION_REVIEW`（第 2 轮） |
| 审查对象 | `DEL-166` 实施整改结果 / `DEL-167` 测试报告整改后复测（对应 `DEL-161` V4 设计；第 1 轮 `DEL-168` I-01/I-02 整改） |
| 前序审查 | `DEL-168` 第 1 轮实施审查（FAIL：I-01 `aiChatAgentWith` 遗漏 `Prompt`/`System`、I-02 测试未使用变量 `run` 导致 `internal/server` 测试包编译失败） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer，未参与 P1-S5 设计或实施；仅依据只读设计/治理文档、现状源码、差异、只读命令与复跑结果独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户验收、批准或提交/发布授权。 |
| 本轮结论 | **CONDITIONAL PASS**（**0 项 BLOCKING**；I-01/I-02 已关闭；N-01~N-07 仍为 NON-BLOCKING） |

---

## 审查对象与命令记录

### 审查对象/证据

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| 详细设计（基准） | `/data/workspace/workbench/.project-execution/stages/2026-12-28_agent-runtime/design/DESIGN_AGENT_RUNTIME.md` | `DEL-161` V4 |
| 第 1 轮实施审查 | `.../review-reports/IMPLEMENTATION_REVIEW_AGENT_RUNTIME.md` | `DEL-168`（FAIL：I-01/I-02；N-01~N-07） |
| Manifest | `.../MANIFEST.md` | 内容含 `DEL-161` V4、`DEL-166`/`DEL-167`/`DEL-168`、`DEL-169` NOT_CREATED；`:19` 仍写 Manifest Version V1（N-07） |
| 实施报告（含整改章节） | `.../implementation-reports/IMPLEMENTATION_REPORT_AGENT_RUNTIME.md` | `DEL-166`；`:15-19` 记录 I-01/I-02 整改及复测 |
| 测试报告（含整改复测章节） | `.../test-reports/TEST_REPORT_AGENT_RUNTIME.md` | `DEL-167`；`:23-31` 记录整改后命令结果 |
| 整改源码/测试 | `internal/server/aijob_agent.go`、`internal/server/tool_pipeline_test.go`、`internal/server/agent_runtime_test.go` | 只读核对 + 复跑 |
| 关联实现（未改动词） | `internal/agent/{tool.go,approval.go,runtime.go}`、`internal/server/{tool_pipeline.go,approval_adapter.go,agent_runtime.go,ai.go,pipeline.go,server.go}`、`internal/server/{approval_adapter_test.go,tool_pipeline_test.go,agent_runtime_test.go}` | 只读核对 |
| 源码基线 | git `HEAD` = `d0efab1`；修改/新增范围见下方“命令记录”与范围核对 | 只读 |

### 方法与只读复跑命令记录

本轮仅静态核对与运行只读复跑命令；不得伪造结果，实际执行结果如下：

| # | 命令 | 实际结果 |
|---|---|---|
| 1 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/agent ./internal/server ./internal/capability ./internal/config/... ./internal/events/... ./internal/workspace ./internal/db/... ./internal/pipeline/... ./cmd/workbench -count=1` | **PASS（exit 0）**：agent 0.005s、server 30.028s、capability 0.007s、config 0.017s、events 0.007s、workspace 0.009s、db 5.900s、pipeline 1.216s、cmd 0.230s |
| 2 | `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/agent ./internal/server -run 'TestToolPipeline\|TestApprovalAdapter\|TestAgentRuntime\|TestServerAgentRuntime\|TestRunToolWithApproval\|TestAIWriteToolApproval\|TestWorkspaceArtifact' -count=1` | **PASS（exit 0）**：agent 1.019s、server 10.294s |
| 3 | `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...` | **PASS（BUILD_EXIT=0）** |
| 4 | `CGO_ENABLED=1 go vet -tags sqlite_fts5 ./...` | **PASS（VET_EXIT=0）** |
| 5 | `git status --short --untracked-files=all`、`git diff`、`stat` | 修改文件仍限定于既有实现范围；`internal/server/acme/alice/a.md` 仍为未跟踪文件。复跑全量测试后该文件 mtime 更新为 18:11:08（测试自身写入，非审查者手动修改；N-01 保留）。 |
| 6 | 临时二进制烟测 | **本轮未复跑**；`TEST_REPORT_AGENT_RUNTIME.md:21` 宣称 `/` 200、`/api/userinfo` 401、schema=33，本轮无独立复跑证据；不影响 I-01/I-02 关闭判断，但验收汇总时应保留原始烟测记录。 |

**限制**：仅验证当前工作区快照；未验证未来运行环境；烟测未复跑；测试产物写入问题仍存在（N-01）。

---

## I-01 / I-02 关闭核对

### I-01 — `aiChatAgentWith` 遗漏 `Prompt`/`System`：**已关闭**

| 检查点 | 结论 | 证据/说明 |
|---|---|---|
| `RunRequest` 真实透传 `System`/`Prompt` | **已满足** | `internal/server/aijob_agent.go:176-191` 的 `agent.RunRequest` 现包含 `System: opt.System`（`:179`）、`Prompt: opt.Prompt`（`:180`）；字段定义见 `internal/agent/runtime.go:32-34`；与设计 V4 `§5.2:296` 一致。 |
| Runtime 使用与回退逻辑保持 | **已满足** | `internal/server/agent_runtime.go:37-44`：`system := req.System`，仅 `strings.TrimSpace(system)==""` 时回退 `defaultAgentSystem`；初始 `msgs` 使用 `system` 与 `req.Prompt`；`:55-61` 工具预算 system 提示未变。与整改前旧 `aiChatAgentWith` 的 system/prompt 行为等价且字段已真实传入。 |
| 生产调用方路径恢复 | **已满足** | `internal/server/pet_reactor.go:298-311`（`Prompt: payload`、`System: petMindSystemPrompt`）、`internal/server/mail_advice.go:120-127`（`Prompt: prompt`、`System: mailAdviceSystem()`）、`internal/server/pipeline.go:178-185`（带工具 llm 步 `Prompt: prompt`）现都能把原提示/系统消息送入 Runtime；全量测试中相关包 PASS。 |
| 新增断言是否真实覆盖 | **已满足（局部覆盖）** | `internal/server/agent_runtime_test.go:40` 使用 `System: "custom system", Prompt: "p"` 调用 `aiChatAgentWith`，`:48-49` 断言 `fr.req.System=="custom system"`、`fr.req.Prompt=="p"`；测试通过。仍建议补默认运行时上游 `messages` 集成断言（N-03，非阻断）。 |
| 重复/回退/工具预算无回归 | **已满足** | `agent_runtime.go:55-61` 的 `forceAnswer`/工具预算提示未改；`aijob_agent.go:151-202` 的 grant/runCtx/stepDef/Logf/Tools/Options/executor 逻辑保持；全量现有 `aijob_agent`/`pet_attention`/`mail_advice`/pipeline 测试 PASS。 |

**I-01 结论：关闭。**

### I-02 — 测试未使用变量 `run` 导致 `internal/server` 测试包编译失败：**已关闭**

| 检查点 | 结论 | 证据/说明 |
|---|---|---|
| 未使用变量已清理 | **已满足** | `internal/server/tool_pipeline_test.go:30-38` 的辅助函数现为 `p, req, _ := interactiveToolPipeline(s, ctx, call, approver)`（`:32`），不再声明未使用的 `run`。 |
| 测试包可编译 | **已满足** | 本轮全量测试（命令 1）与 `-race` 子集（命令 2）均 exit 0，`internal/server` 不再出现 `declared and not used` 编译错误；`go vet`（命令 4）exit 0。 |
| 所有既有与新增测试通过 | **已满足** | 命令 1 全量包 PASS（agent/server/capability/config/events/workspace/db/pipeline/cmd）；命令 2 `-race` 子集 PASS（agent 1.019s、server 10.294s）；与 `TEST_REPORT_AGENT_RUNTIME.md:27-29` 的整改复测 PASS 记录一致（耗时轻微波动正常）。 |
| 报告补充记录 | **已满足** | `IMPLEMENTATION_REPORT_AGENT_RUNTIME.md:15-19` 已补 I-01/I-02 整改说明；`TEST_REPORT_AGENT_RUNTIME.md:23-31` 已补整改后命令与断言记录。 |

**I-02 结论：关闭。**

---

## 第 1 轮 N-01~N-07 复核（均仍为非阻断）

| 项 | 第 2 轮状态 | 证据/说明 |
|---|---|---|
| N-01 测试写入仓库/弱断言 | **仍存在（NON-BLOCKING）** | `internal/server/tool_pipeline_test.go:83-103` 的 `TestToolPipelineInteractiveFakeApprover` 仍用 `&Server{}` + `newS5IrisCtx`（`orgName=acme`、`userName=alice`），审批通过后 `write_file` 通过 `pathfs.go:68-76` 的相对 `userRoot` 写入 `internal/server/acme/alice/a.md`；本轮复跑后该未跟踪文件仍存在且 mtime 更新为 18:11:08（测试副作用，非审查者修改）。注释 `:98` 仍称「无 userRoot，返回 invalid path」与实际相反，断言 `:102` 仅 `NotEqual(decline)`，未验证实际写入结果。提交前应清理该产物并修正测试隔离/断言。 |
| N-02 allowSession 测试分支绕过/并发测试健壮性 | **仍存在（NON-BLOCKING）** | `internal/server/approval_adapter_test.go:25` 先 `rememberLocked(scope,"write_file")`，`:45-51` 的 `a3` 仍用同 scope 的 `write_file`，会走 `approval_adapter.go:27-33` allowed 短路而非 `<-ch` 的 `aiApprovalAllowSession` 分支；测试通过但未真正覆盖 allowSession。`internal/agent/tool_test.go` 并发测试仍为忙等+固定错误缓冲（第 1 轮已记录）。 |
| N-03 Runtime 测试断言/集成覆盖 | **部分改善（仍 NON-BLOCKING）** | `agent_runtime_test.go:40,48-49` 已补 `System`/`Prompt` 对 fake Runtime 的断言（直接覆盖 I-01 回归）；但 `TestServerAgentRuntimeWithExecutorInjection`（`:82-119`）仍直接构造 `RunRequest` 绕过 `aiChatAgentWith`，尚无真实默认 Runtime 到 mock 上游 `messages`（system/user）的集成断言；`TestAgentRuntimeDelegationAndKind` 仍未覆盖完整日志文本/真实 Runtime partial reasoning 等 T5 细项。 |
| N-04 `DecisionAllowSession` 契约偏差/未使用字段 | **仍存在（NON-BLOCKING）** | `internal/server/approval_adapter.go:49-53` 仍将 allowSession 返回为 `DecisionApprove`（仅 `Remembered:true`），与设计 V4 `§4.2:152` 的 `Decision=Approve/AllowSession` 有文本差异；`tool_pipeline.go:96-99` 只判断 `DecisionDecline`，当前无行为回归；`approval_adapter.go:16,19` 的 `ctx`/`run` 字段仍未使用。 |
| N-05 interactive `post` 不可达 / `approver==nil` 绕过 | **仍存在（NON-BLOCKING）** | `internal/server/tool_pipeline.go:102-108` 的 execute 仍直接 `return nil` 不调用 `next`，`post` 为 no-op 且不可达；`tool_pipeline.go:81` 在 `approver==nil` 时仍直接放行 `needApproval` 分支；生产 `runToolWithApproval` 始终传非 nil adapter，当前无生产行为差异。 |
| N-06 static `Run` error 与 `outcome.Err` 优先级 | **仍存在（NON-BLOCKING）** | `internal/server/pipeline.go:109-115` 仍在 `Run` 返回 error 时无条件 `return nil, err`，与设计 V4 `§5.1:253` 的「仅 `outcome.Err==nil` 时返回 Run error，否则返回 outcome」在两者同时非 nil 的当前不可达分支有文字偏差；static stage 实际均短路写 `outcome.Err` 并返回 nil，不影响现有行为。 |
| N-07 Manifest/治理元数据与文档一致性 | **仍存在（NON-BLOCKING）** | `MANIFEST.md:19` 仍为 `Manifest Version：V1`（内容已包含 `DEL-169` 行 `:34` 与阶段门禁整改记录）；`DEL-169` 当前 `NOT_CREATED` 应由 Maintainer 在本报告创建后登记；`MANIFEST.md:40-42` 仍有重复“设计审查”门禁行。测试报告整改章节 `:23-31` 已补，且与本轮复跑结果一致。 |

---

## 新发现问题

**未发现新的 BLOCKING 问题；未发现整改引入的正确性/权限安全/兼容/证据不足阻断。**

静态与复跑补充观察（均归入既有 NON-BLOCKING 项，不单独升级）：

- I-01 修复仅新增 `System`/`Prompt` 两字段，未改动 `RunRequest` 其它字段、Runtime 循环、tool 管线或审批适配器；全量及 `-race` 测试通过，未观察到回归。
- 本轮全量测试真实触发 `TestToolPipelineInteractiveFakeApprover` 写入/重写 `internal/server/acme/alice/a.md`，说明 N-01 的副作用在测试修复后实际存在；建议提交前清理（`git status` 不应含 §6 之外的未跟踪产物）。
- 测试报告 `TEST_REPORT_AGENT_RUNTIME.md:21` 的临时二进制烟测本轮未复跑；先前报告记录保留，但本轮验收证据以命令 1~4 及静态核对为主。

---

## 结论与验收建议

- **整体结论**：**CONDITIONAL PASS（0 项 BLOCKING）**。
  - **I-01 已关闭**：`aijob_agent.go:179-180` 补齐 `System`/`Prompt`，`agent_runtime_test.go:40,48-49` 新增断言，Runtime 默认 system/工具预算/prompt 使用与设计 V4 及原 `aiChatAgentWith` 一致；全量回归通过。
  - **I-02 已关闭**：`tool_pipeline_test.go:32` 编译问题已修复；本轮全量测试、`-race` 子集、`go build`、`go vet` 全部 PASS，测试报告整改复测记录一致。
  - **N-01~N-07** 仍均记录为 NON-BLOCKING；整改未引入新阻断。
- **验收建议**：可在**先清理 N-01 测试产物**（`internal/server/acme/alice/a.md`，并建议同步修正 `TestToolPipelineInteractiveFakeApprover` 的临时目录/断言）的前提下，进入用户验收与提交授权流程；N-02~N-07 可作为后续测试质量/文档治理优化，不要求重新实施审查。建议 Maintainer 登记 `DEL-169` 并更新 `MANIFEST.md` 版本/门禁（N-07）。**本审查结论不代表用户验收、批准或提交/发布授权**。
- **声明**：本轮仅静态审查与只读复跑（命令见上；未运行/修改源码、测试、配置、文档或既有报告；全量测试自身重写了既有未跟踪产物 `internal/server/acme/alice/a.md`，非审查者手动修改），仅创建本报告文件 `IMPLEMENTATION_REVIEW_AGENT_RUNTIME_ROUND2.md`。
