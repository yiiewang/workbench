# P1-S5-3A/B 双轨校验与 web Provider 测试报告增补（10.1 模板）

## 文档元数据

- Deliverable ID：`DEL-208`
- 阶段标识：`2026-12-28_web-session-verification`（增补登记于 `2026-12-29_test-report-supplement`）
- Task ID：`TASK-001`
- Version：V1（增补）
- Status：`SUBMITTED`
- Owner Role：Maintainer（验证执行）
- 关联测试计划 / 原报告：`DESIGN_WEB_SESSION_VERIFICATION.md` §5（T1~T4）；原 `test-reports/TEST_REPORT_WEB_SESSION.md`（`DEL-197`，基线 `BASELINE-WEB-SESSION-V1`）
- 被执行实现版本：`b342b34`（含 I-01 整改）
- 测试环境与工具链：Linux，`CGO_ENABLED=1 go test -tags sqlite_fts5`，testify，`-race`
- 说明：不重跑、不改冻结报告；证据取自原报告实际执行命令。

## 1. 测试对象与执行证据

- 测试范围：`internal/sessionverify` 纯函数、`Server.VerifyRun` 只读诊断、`capabilities.web: mcp` 与 `webMCPProvider`、配置接线。
- 实际执行命令与结果：
  1. `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/sessionverify ./internal/agent ./internal/capability ./internal/server ./internal/config/... ./internal/events/... ./internal/workspace ./internal/db/... ./internal/pipeline/... ./cmd/workbench -count=1` — PASS（sessionverify 0.005s、agent 0.005s、capability 0.005s、server 30.593s、config 0.012s、events 0.006s、workspace 0.008s、db 5.985s、pipeline 1.214s、cmd 0.205s）。
  2. `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/sessionverify ./internal/capability ./internal/server -run 'TestParseNormalizeAndCompare|TestVerifyRun|TestWebMCPProviderAndConfig|TestToolPipeline|TestApprovalAdapter|TestServerStreamingRuntime|TestWorkspaceArtifact' -count=1` — PASS（sessionverify 1.020s、server 10.040s）。
  3. `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...`、`go vet -tags sqlite_fts5 ./...` — PASS。
  4. 临时二进制启动烟测（port 18087，`capabilities.web: mcp`）— `/` 200、`/api/userinfo` 401、schema=33。
- 未执行项：真实 MCP HTTP 检索/抓取服务、多轮会话自动切窗（不在本切片）。

## 2. 执行摘要

- 测试目标总数：4（T1~T4）
- `PASS`：4（T3 含已知非阻断断言缺口，见 §4）
- `FAIL`：0
- `UNKNOWN`：0
- `NOT COVERED`：2 项明确边界（多轮自动切窗、web 生产消费者）
- 结论摘要：规范化/比较纯函数、VerifyRun 守卫与真实 DB/事件对比、web/mcp 配置与候选选择均有真实断言；若干非阻断断言缺口如实记录为测试缺陷。

## 3. 测试矩阵与测试意图一致性

| 测试目标 | 测试用例 / 函数 | 追溯关系 | 测试目的摘要 | 实际断言与证据 | 状态 | 实际证明范围 | 未证明范围 |
|---|---|---|---|---|---|---|---|
| T1 规范化与比较 | `internal/sessionverify/sessionverify_test.go`（`TestParseNormalizeAndCompare`） | §3.1 → 扁平 JSON/折叠/normalizeArgs/Diff | 一致、差异、非法参数归一、非法 JSON 报错 | `require.NoError`/`diff.OK()`、空串/空白/`null`/`{}`/`not-array` 全部报错、空 assistant 丢弃、content/count 差异断言 | PASS | 纯函数与扁平 JSON 形态 | 多轮窗口切分、toolCalls 顺序差异专项 |
| T2 VerifyRun 真实 DB/事件 | `internal/server/session_verify_test.go`（`TestVerifyRunDirectComparison`、`TestVerifyRunGuards`） | §3.2 → `exec.RunID` 关联/owner/status/window | 一致与篡改检出、各类守卫错误 | `d.CreateAISession`/`CreateAIRun`/`StartExecution` 真实数据、diff OK/content 差异、owner/run_id/status/ai_run/db_session/window/disabled 错误断言 | PASS | 本地 SQLite + events.Service | 跨租户真实并发、异步前端落库时序（由调用方控制） |
| T3 web/mcp 与配置 | `internal/server/web_provider_test.go`（`TestWebMCPProviderAndConfig`）、`internal/config/config_test.go`（`TestCapabilitiesConfigWebOverride`） | §4 → opt-in 注册/只读候选/别名不变 | 默认 nil、`mcp` 注册、非法报错、fake MCP Search/Fetch | `reg.Web()`、错误前缀、候选 server/tool/args、只读过滤、ListTools 失败跳过、空 query/url、ErrWebUnavailable、`web_search` 别名不变 | PASS | fake MCP 与配置接线 | 真实 MCP 服务与 `Call` 错误分支（见 TD-001） |
| T4 全量回归/构建 | 命令 #1~#4 | §5 → 全量/`-race`/build/vet/烟测 | 零回归与 schema=33 | 全部 PASS | PASS | 服务启动与相关包 | 前端/线上部署 |

## 4. 测试目的注释与证据一致性检查

- 新增测试目的说明、辅助函数职责、特殊类型边界：`PASS`。
- **测试缺陷（NON-BLOCKING，`DEL-198`/`DEL-199` N-06）**：

| 缺陷 ID | 测试用例 | 声称目的 | 断言缺口 | 影响 | 严重程度 | 证据 | 整改建议 |
|---|---|---|---|---|---|---|---|
| TD-001 | `TestWebMCPProviderAndConfig` | web/mcp Provider 错误分支覆盖 | 未断言 `MCP.Call` 返回错误、`ListTools` 全部失败、`s.cfg==nil` | 错误透传路径仅由代码审阅支持，未由测试证明 | LOW | `DEL-198`/`DEL-199` N-06 | 后续新增错误注入子用例 |
| TD-002 | `TestVerifyRunDirectComparison` | 诊断告警与异常内容 | 未捕获 `slog.Warn` 输出；未覆盖 malformed 顶层 JSON 经 `ParseSessionMessagesJSON` 接入 VerifyRun | warn 行为与 malformed 端到端未由断言证明 | LOW | `DEL-198`/`DEL-199` N-06 | 后续注入 slog handler 与 malformed 窗口用例 |
| TD-003 | `TestParseNormalizeAndCompare` | toolCalls 全部差异形态 | 未单独断言 toolCalls 值/顺序差异与 `formatToolCalls` 碰撞防护 | 仅一致、非法参数归一与 content/count 差异已证明 | LOW | `DEL-198`/`DEL-199` N-06 | 后续补 toolCalls 差异专项用例 |

- 以上缺陷均为非阻断且已在 `DEL-198`/`DEL-199` 验收中作为已知项记录；相关用例的**实际证明范围**以 §3 为准，不将注释/测试名视为超出断言的证明。

## 5. 测试资产变更

- 新增测试：`internal/sessionverify/sessionverify_test.go`、`internal/server/{session_verify,web_provider}_test.go`；扩展 `internal/config/config_test.go` 追加 `TestCapabilitiesConfigWebOverride`。未删除/合并既有测试。
- 删除/合并、改变意图：无（L3 不适用）；断言标准变化：无（I-01 整改是收紧而非弱化：新增空/非数组 JSON 报错断言）。
- Mock/持久化边界：真实 SQLite（`CreateAISession`/`CreateAIRun`/execution events）保留；fake MCP 仅用于可替换性与参数断言；无 HTTP 路由替代真实边界。
- 确认：未因注释缺失删测试、未改语义、未降断言、未用 Mock 替代关键真实持久化边界。

## 6. 特殊测试与证明边界

- 并发：`-race` PASS（sessionverify 与 server 相关用例）。
- 故障注入：非 done 状态、owner 不匹配、run 不存在、db_session_id=0、空窗口、events disabled、ListTools 失败跳过、无候选 ErrWebUnavailable。
- 崩溃恢复 / Fuzz / Benchmark：`NOT COVERED`。
- 明确未证明内容：多轮会话自动切窗、`web` 生产消费者、真实 MCP/SMTP/浏览器。

## 7. 失败、未执行与未覆盖分析

- 首轮实施审查 `DEL-198` FAIL（仅 I-01：`ParseSessionMessagesJSON` 空/空白/`null` 未按契约报错）→ 已改为返回明确 error 并补断言；第 2 轮 `DEL-199` CONDITIONAL PASS（0 阻断，N-05/N-06 非阻断）。
- 未执行：真实 MCP HTTP 网关与前端多轮会话联调；原因：不在 S5-3A/B 范围。
