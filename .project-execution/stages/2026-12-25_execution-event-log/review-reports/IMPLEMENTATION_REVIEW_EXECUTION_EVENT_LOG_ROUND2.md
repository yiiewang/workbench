# 事件与执行日志底座（P0-S2）实施结果独立复审报告（第 2 轮，I-01 整改）

## 首屏摘要（面向人）

- **一句话结论**：第 1 轮实施审查唯一阻断项 **I-01 已关闭**：`internal/server/execution_shadow_test.go` 新增 `assertDerivedMatchesPayload`，对 `role`/`content`/`tool_call_id`/`tool_calls(id,function.name,function.arguments)` 逐项比较上游 payload 非 system 消息与 `DeriveMessages` 输出，并新增 `CreateAIRun` 失败无 execution、自省分支、真实 `execRunPipeline` source/parent、`RunJobNow`/`execAIJob` cron source、failing Store 故障隔离测试；复跑指定全量测试与 `-race` 均 PASS。整体结论 **PASS（0 BLOCKING）**，第 1 轮 N-01~N-05 保持 NON-BLOCKING，可提请用户验收（本审查不代表用户验收/批准）。
- **当前状态**：`DEL-130` 第 2 轮实施复审完成；整改文件与实施/测试报告补充已读；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。
- **用户需要做什么**：可进入用户验收决策；如用户需要更严格覆盖，可在后续迭代处理 N-01~N-05（尤其 `canonicalJSON` 语义、`NewFromApp`/Chat 失败 Store/cron 的直接包装测试）；commit/push/deploy 仍需另行授权。
- **关键要点**：
  1. **I-01 关闭**：`execution_shadow_test.go:102-128` `assertDerivedMatchesPayload` 比较 `role`、`content`、`tool_call_id`、`tool_calls` 的 `id/name/arguments`；`:204-207` 正常工具轮、`:317-324` 畸形 call 均调用逐项断言，不再只比较 `role`/长度；`:158-159` 保留 SSE 断言；
  2. **新增场景测试**：`:472-495` `TestExecutionShadowCreateAIRunFailureNoExecution`（SQLite trigger 阻断 `ai_runs` 插入 → executions 为空）；`:497-538` `TestExecutionShadowRefineBranch`（自省最终稿 `final-refined`，所有事件 payload 不含草稿 `draft-1`）；`:540-571` `TestExecutionShadowRunPipelineToolSourceAndParent`（真实 `execRunPipeline` → source=tool/trigger=tool/parent=outer）；`:573-621` `TestExecutionShadowJobAndCronSource`（`RunJobNow` 手动 source=job/trigger=job、`execAIJob` cron trigger=cron）；`:623-658` failing Store 注入 → pipeline 成功、`pipeline_runs.status=done`、executions 为空；
  3. **复跑证据**：`CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/events ./internal/db ./internal/server/ -count=1` **PASS**（events 0.006s、db 6.030s、server 29.210s）；`CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/server -run 'TestExecutionShadow' -count=1` **PASS**（server 15.665s）；
  4. **前序 N-01~N-05**：仍保持 NON-BLOCKING——`canonicalJSON` 用 `json.Compact(raw)` 与设计 `json.Marshal(v)` 对非规范原始 payload 的边界差异（N-01）；`NewFromApp` enabled=false、Chat 失败 Store、`execRunJob` 直接工具包装、畸形 call 的 `failures`/SSE 基线对比等未直接测试（N-02）；显式非法 UUID 不校验/Store direct 契约表述（N-03）；`onStep` 在 Runner 锁内同步写 DB 延迟风险（N-04）；`derive_test.go` 合并于 `events_test.go`（N-05）；
  5. **新发现问题**：无新增 BLOCKING；测试文件/报告改动未触及生产源码/配置/迁移，无范围外文件；新增测试真实、使用本地 `httptest`/临时 DB，无外部网络依赖。
- **未决问题 / 风险**：N-01~N-05 非阻断；T10 启动烟测仍为第 1 轮报告自述（本次未独立启动二进制复核）；`TestExecutionShadowChatWithTool` 未独立逐项比较 `allMsgs` 前段（但由同一 `DeriveMessages` 逻辑与 `derivedTool` 已比较，非阻断）。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-130` |
| Stage | `2026-12-25_execution-event-log` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-25 |
| 文档类型 | `IMPLEMENTATION_REVIEW`（第 2 轮，I-01 整改复审） |
| 审查对象 | `DEL-129` I-01 整改（`DEL-127` 实施结果修订） |
| 前序审查 | `DEL-129`（第 1 轮实施审查，FAIL：I-01 + N-01~N-05） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer，未参与 P0-S2 设计、实施或整改；仅依据只读设计/治理文档、整改测试及只读复跑结果独立复审；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户验收、批准或 commit/push 授权。 |
| 本轮结论 | **PASS**（0 BLOCKING；I-01 关闭；N-01~N-05 为既有 NON-BLOCKING） |

---

## 审查对象与版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| 设计 V6（参照） | `/data/workspace/workbench/.project-execution/stages/2026-12-25_execution-event-log/design/DESIGN_EXECUTION_EVENT_LOG.md` | `DEL-120` V6 |
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-25_execution-event-log/MANIFEST.md` | V9（`DEL-130` 登记 NOT_CREATED） |
| 第 1 轮实施审查 | `.../review-reports/IMPLEMENTATION_REVIEW_EXECUTION_EVENT_LOG.md` | `DEL-129` V1 / VERIFIED |
| 整改文件 | `internal/server/execution_shadow_test.go`（658 行，新增 5 个测试与 `assertDerivedMatchesPayload`） | 当前工作区（只读） |
| 实施/测试报告补充 | `.../implementation-reports/IMPLEMENTATION_REPORT_EXECUTION_EVENT_LOG.md:42-46`、`.../test-reports/TEST_REPORT_EXECUTION_EVENT_LOG.md:35-42` | 已读 |
| 源码基线 | git `HEAD` = `1f64d19`；工作区未 commit | 只读 |
| 核对范围 | 第 1 轮已有生产实现（`internal/events`、`internal/db`、`internal/server` 等）+ 本轮整改测试文件；未发现本轮新增/修改生产源码、配置、迁移或其它文件 | 只读 |

---

## 方法、限制与命令记录

1. **静态核对**：逐项检查 `execution_shadow_test.go` 的断言 helper、正常/畸形工具轮、新增五个场景测试；对照设计 V6 `§4.3/§5/§8/§9` 与第 1 轮 `DEL-129` 的 I-01 要求。
2. **只读复跑**（2026-12-25，未修改工作区文件）：

| # | 命令 | 结果 |
|---|---|---|
| 1 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/events ./internal/db ./internal/server/ -count=1` | **PASS**（events 0.006s、db 6.030s、server 29.210s） |
| 2 | `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/server -run 'TestExecutionShadow' -count=1` | **PASS**（server 15.665s） |

3. **限制**：未独立重跑 T10 真实端口启动烟测（报告自述，上一轮报告 `:23`）；未验证真实外部模型/浏览器；未修改任何文件。

---

## I-01 关闭核对

### 1. T5 严格断言（`assertDerivedMatchesPayload`）

- `internal/server/execution_shadow_test.go:102-128`：
  - `assert.Equal(t, payloadMsg["role"], got.Role)`；
  - `content` 字符串比较（非字符串预期空）；
  - `tool_call_id` 存在时比较 `got.ToolCallID`；
  - `tool_calls` 逐项比较 `call["id"]`、`fn["name"]`、`fn["arguments"]` 与 `got.ToolCalls[i].ID/Name/Arguments`；无 `tool_calls` 时断言 `got.ToolCalls` 为空；
  - 已满足第 1 轮 I-01 要求的“role/content/toolCallID/toolCalls 逐项比较”，不再只比较 role/长度。
- 正常工具轮 `TestExecutionShadowChatWithTool`（`:130-214`）：
  - `:183-207` 截取到工具轮 `upToTool`，与第 2 次上游请求 `round2Msgs := nonSystemMessages(payloads[1])` 逐项调用 `assertDerivedMatchesPayload`；
  - `:208-213` `svc.Messages` 全事件 -> `allMsgs`，断言长度 = round2+1、最终 `assistant` 内容 `"final answer"`；
  - 事件顺序 `:174-181` 覆盖 `execution.started→user.message→assistant.message→tool.call→tool.result→assistant.message→execution.finished`；SSE 断言 `:158-159` 保留。
  - 注：未单独对 `allMsgs[0:len(round2Msgs)]` 再跑一遍 helper，但 `allMsgs` 由同一 `DeriveMessages` 全事件产生，已由 `derivedTool` 对工具轮序列逐项比较且仅追加最终 assistant；属非阻断测试精度（N-02）。
- 畸形/截断 call `TestExecutionShadowChatMalformedToolCall`（`:274-325`）：
  - `:315` 断言 `assistant.message` 含 `"arguments":"{}"`（保留调用、sanitized 参数）；`:316` 断言 `tool.call` 含原始 `"{bad"`；
  - `:317-324` 对 `DeriveMessages(list)` 与 `round2Msgs` 逐项调用 `assertDerivedMatchesPayload`（比较 content/toolCalls/toolCallID/id/name/arguments），不再仅比较 role/长度；
  - 仍属非阻断：未直接断言 `failures`/SSE 输出与改造前完全相同（代码路径保持 raw 循环，`aichat.go:547-590` 静态核对一致）。

### 2. 新增测试有效性核对

| 测试 | 位置 | 核对结果 |
|---|---|---|
| `TestExecutionShadowCreateAIRunFailureNoExecution` | `:472-495` | 通过独立连接在 `ai_runs` 上创建 `BEFORE INSERT` 触发器 `RAISE(ABORT)` 使 `CreateAIRun` 失败；POST `/api/ai/chat` 后断言 `listShadowExecutions` 为空；真实触发 `CreateAIRun` 失败分支且只读/不改生产源码；有效。 |
| `TestExecutionShadowRefineBranch` | `:497-538` | `Tools=false`、`reasoning=true`、`maxRounds=2`；stub 第 1 次 `draft-1`、第 2 次 `final-refined`；断言 execution 状态 done、`DeriveMessages` 为 `think` + `final-refined`、所有事件 payload 不含 `draft-1`；验证自省只写最终稿、不写草稿；有效。 |
| `TestExecutionShadowRunPipelineToolSourceAndParent` | `:540-571` | 实际调用 `execRunPipeline`，把 `withExecutionRecorder(ctx, outer)` 放入请求 context（`ictx`），断言生成子 execution `source=tool`、`trigger=tool`、`parent_execution_id=outer.ExecutionID()`；验证真实工具入口与 parent 传递；有效。 |
| `TestExecutionShadowJobAndCronSource` | `:573-621` | 创建真实 AIJob；`RunJobNow(withExecutionSource(ctx, SourceJob,"job"))` 断言 `source=job/trigger=job/status=done`；直接 `srv.execAIJob(ctx,*job,"cron")` 断言新增 execution `source=job/trigger=cron`；验证 job/cron source 映射；有效。 |
| `TestExecutionShadowStoreFailureDoesNotBreakPipeline` | `:623-658` | 将 `srv.execEvents` 替换为始终返回 `os.ErrClosed` 的 `failingStore`；`runPipeline` 仍返回无错误、步骤 `ok`、无 executions 表行、`pipeline_runs.status=done`；验证影子写故障隔离；有效。 |

### 3. I-01 结论

**已关闭**：原 I-01 的“仅比较 role/长度、无严格内容/工具字段比较、缺关键场景测试”问题已通过 `assertDerivedMatchesPayload`（role/content/toolCallID/toolCalls id/name/arguments）及上述 5 个新增测试实质解决；指定全量测试与 `-race` 复跑 PASS。

---

## 第 1 轮 N-01~N-05 复核

| 编号 | 第 1 轮问题 | 本轮状态 | 说明 |
|---|---|---|---|
| N-01 | `canonicalJSON` 用 `json.Compact(raw)` 非设计 `json.Marshal(v)` | **仍为 NON-BLOCKING** | 整改仅测试文件；`internal/events/derive.go:79-88` 未改；生产 Recorder payload 已由 `json.Marshal` 规范化，任意手工/非规范 payload 仍有边界差异；建议后续按 `json.Marshal` 重编码或明确契约。 |
| N-02 | 测试/报告覆盖缺口 | **部分改善，仍为 NON-BLOCKING** | 已补 CreateAIRun 失败/自省/execRunPipeline parent/job+cron/failing Store pipeline；仍缺 `NewFromApp` 直接 enabled=false 测试、Chat 失败 Store 测试、`execRunJob` 直接工具包装测试、畸形 call 的 failures/SSE 基线对比、`allMsgs` 前段再次逐项断言；不阻断本轮 I-01 关闭。 |
| N-03 | 显式 ID UUID 格式不校验、Store direct 契约表述 | **仍为 NON-BLOCKING** | `events.go:112-140` 只对空 ID 生成 UUID，显式非 UUID 字符串不拒绝；`execution_events_test.go` 已覆盖 direct 空 ID 拒绝；不影响 S2 主路径。 |
| N-04 | `onStep` 在 Runner `mu` 内同步写 DB 的性能风险 | **仍为 NON-BLOCKING** | 设计接受；`execution_shadow.go:124-179` 同步 `Recorder.Emit`；不改变语义。 |
| N-05 | `derive_test.go` 未单建（合并 `events_test.go`） | **仍为 NON-BLOCKING** | 实施报告 `:40` 已说明；测试均存在且覆盖 Derive；仅文件命名/报告一致性问题。 |

---

## 新发现问题

**无新增 BLOCKING。** 另有两项 NON-BLOCKING 记录（归入 N-02/报告精度）：

- 本轮整改仅改动 `internal/server/execution_shadow_test.go` 与实施/测试报告补充章节，未触及生产源码/配置/迁移/其它测试；工作区无授权外新增文件；不引入行为/兼容/迁移风险。
- `TEST_REPORT_EXECUTION_EVENT_LOG.md:30` 覆盖说明仍沿用第 1 轮文字（未列出新增 5 个测试名）；`:35-42` 已补充整改复测与覆盖说明；建议后续更新覆盖清单（NON-BLOCKING 文档精度）。

---

## 结论与验收建议

- **整体结论**：**PASS**（0 BLOCKING）。
  - **I-01 已关闭**：严格断言与关键场景测试均已落地并复跑通过（全量 events/db/server PASS，`-race TestExecutionShadow` PASS）；整改未引入生产源码/配置/迁移变更或新阻断。
  - **N-01~N-05**：保持 NON-BLOCKING，已在第 1 轮记录并在本轮复核；不阻止用户验收，但建议后续处理 N-01（`canonicalJSON` 精确等价）和 N-02（补 `NewFromApp`/Chat 失败 Store/`execRunJob` 直接路径/SSE 基线断言）。
- **验收建议**：**可提请用户验收**；T10 真实启动烟测仍建议在用户验收前补充可复现命令/日志记录。**本报告为独立实施复审结论，不代表用户验收、批准或 commit/push 授权**；commit/push/deploy 需用户另行授权。
- **声明**：本次仅静态审查 + 只读复跑用户指定命令，未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。`MANIFEST.md` V9 中 `DEL-130` 状态仍为 `NOT_CREATED`，由 Maintainer 后续按治理流程更新（本次不修改）。
