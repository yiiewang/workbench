# STAGE12-1 测试报告：桌宠主动感知、记忆与融合反应

## 首屏摘要（面向人）

- **一句话结论**：新增/执行的 Go 测试与全量相关回归、构建/vet 及前端构建均通过；未执行真实模型端到端与浏览器手工验证。
- **当前状态**：`DEL-086` 提交，待独立实施审查与用户验收。
- **关键要点**：新增测试覆盖主动关注校验/工作记忆/限流、petTools/petGrant/AllowedTools、提示脱敏/输出解析/反应队列、来源隔离（AddMemoryIfAbsent/auto/助手工具）、配置缺省；前端只做了构建与既有键断言更新。

> 文档类型：`TEST_REPORT`
> Deliverable ID：`DEL-086`
> Stage ID：`stage12-1` / Task ID：`TASK-001`
> 日期：2026-12-24

## 执行记录

| # | 命令 | 结果 |
|---|---|---|
| 1 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/server -run 'TestPet|TestToolGrantAllowedTools' -count=1` | PASS（`pet_attention_test.go`、`pet_reactor_test.go`、`pet_memory_test.go`、`tool_registry_test.go` 新用例） |
| 2 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/server/ ./internal/config/... ./internal/db/... ./internal/pipeline/... -count=1` | PASS：server 25.329s、config 0.008s、db 5.023s、pipeline 1.215s |
| 3 | `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...` | PASS |
| 4 | `CGO_ENABLED=1 go vet -tags sqlite_fts5 ./internal/server/ ./internal/config/... ./internal/db/... ./internal/pipeline/...` | PASS |
| 5 | `cd frontend && npm run build` | PASS（UI tokens 门禁 + `vue-tsc --noEmit` + `vite build`） |

## 用例覆盖（相对 `DEL-050` V7）

- TC-01/02：`internal/config/pet_test.go`（缺省/覆盖合并）PASS。
- TC-03~11：`pet_reactor_test.go` 覆盖工具集合/grant、提示脱敏与输出解析、反应队列（org+user、上限3、TTL、取出清空）、关闭配置时收件箱写入仍成功不投递；队列消费/写入包装基础路径已测；**未逐条实现** TC-04/05/10 的 HTTP 路由级断言与 TC-06 记录全字段组合，由代码路径与既有模式覆盖。
- TC-14/15：`pet_attention_test.go` 覆盖 payload 校验、工作记忆 org/user 隔离、TTL、限流；**HTTP 路由/401/限流 429 响应未做 httptest 级断言**。
- TC-16/18：`petTools`/`petGrant`/`AllowedTools`/提示脱敏/解析已测；**未用 stub 网关验证 PetMind 完整上下文 prompt 与 `pet` 模式完整 SSE 流程/跳过 auto 抽取调用计数**（代码已实现，缺少端到端单测）。
- TC-17：`pet_memory_test.go` 覆盖 pet add 不覆写 auto、auto add/update/delete 不碰 pet、桌宠 update/delete 仅 pet id、remember/update_memory/forget 保护；**未直接测 HTTP 层不存在的记忆管理（按 N-13 不测）**。
- TC-19：`tool_registry_test.go` 新增 `ToolGrantAllowedToolsAndZeroGrant` PASS（AllowedTools 拒绝无审批写工具/Profile 外工具、nil 兼容、零值 grant 视为无）。
- TC-20：4 个旧前端核心测试的 key/default/persisted flags 断言已更新为 8 键；第 3 轮实施复审复跑：`STAGE7_2_CORE` 83/0 PASS、`STAGE9_2_CORE` 35/0 PASS；`STAGE7_3_CORE` 91 项中 9 项失败、`STAGE8_2_CORE` 58 项中 2 项失败均为与本阶段无关的既有 behaviorPolicy/几何基线差异（attention 相关失败已清零）；**浏览器手工验证未执行**。
- TC-12/13：前端构建与 Go 构建 PASS。

## 第 3 轮实施复审（DEL-089）结论：CONDITIONAL PASS（无阻断）

- B-02 已关闭（旧前端 flags 断言 8 键）；`AttentionObserver.flush` 已在关闭/敏感时清空焦点。
- 仍需在验收确认的剩余非阻断范围：文件/AI Chat/AiJobs 动态焦点适配器未接入（模块级 fallback 仍上报）；`max_recent` 无独立单测；HTTP/SSE stub/浏览器手工覆盖不足；`pet` 模式复合工具清零 grant 边界未测；N-04/N-05/N-06 少量非阻断残留。

## 未覆盖/限制

- 真实 LLM 网关、MCP 服务与浏览器交互（Observe/PetLayer 气泡/开关）未执行，需用户手工验证。
- 未新增前端集成测试（遵循既有要求）；既有 Python 键契约测试文件已更新但未运行（仅前端构建）。
- 文件/AiChat/AiJobs 动态焦点适配器未接入（见实施报告）。

## B-01 整改后复测

- `cd frontend && npm run build`：PASS（TodoView import 修复后 `vue-tsc` + `vite build` 通过）。
- `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/server -run 'TestPet|TestToolGrantAllowedTools' -count=1`：PASS。
- `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...`：PASS。

## 补齐轮（动态焦点适配器 + HTTP/stub 测试）执行记录

| # | 命令 | 结果 |
|---|---|---|
| 1 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/server -run 'TestPetAttentionHTTP|TestPetChatModePayloadAndPetMindStub' -count=1 -v` | PASS（2/2） |
| 2 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/server/ ./internal/config/... ./internal/db/... ./internal/pipeline/... -count=1` | PASS（server 25.480s、config 0.013s、db 5.167s、pipeline 1.216s） |
| 3 | `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...` | PASS |
| 4 | `cd frontend && npm run build` | PASS（`vue-tsc` + `vite build`，14.54s，路由守卫修复后复跑 14.14s） |

- 新增/覆盖：`TestPetAttentionHTTP`（未登录 401、合法上报 200、未知字段 400、关闭配置 `ignored:true` 且不写工作记忆、`/api/pet/reactions` 空数组）；`TestPetChatModePayloadAndPetMindStub`（`pet` 模式工具表严格等于 `petTools()`、工作记忆摘要注入 `prep.msgs`、stub 网关两轮交互验证幻觉写工具被拒绝且输出解析为 `suggest`）。
- 前端动态焦点适配器与 KeepAlive 生命周期修复仅通过 `npm run build` 类型/构建校验，**未在真实浏览器手工验证**（焦点上报/切换/失焦清空）。
- 实施审查：第 1 轮 `DEL-095` FAIL（B-01/B-02/B-03），第 2 轮 `DEL-096` 关闭 B-02/B-03、B-01 残余 B-04；B-04 修复后由 Maintainer 自查（未做第 3 轮独立审查）。
