# ai_sessions 双轨校验与 web Provider（P1-S5-3A/B）独立实施复审报告（第 2 轮）

## 首屏摘要（面向人）

- **一句话结论**：**CONDITIONAL PASS（0 项 BLOCKING）**。第 1 轮 `DEL-198` 的唯一阻断 **I-01** 已关闭：`ParseSessionMessagesJSON` 现在以 `trimmed[0] != '['` 拒绝空串/空白/`null`/`{}` 等非数组输入并返回 error（`internal/sessionverify/sessionverify.go:57-65`）；T1 已真实覆盖空串/空白/`null`/`{}`（`sessionverify_test.go:63-67`）。同时 N-01~N-04 整改已落地：`formatToolCalls` 改 JSON 编码（`sessionverify.go:253-262`）、空 assistant 行两侧统一丢弃（`sessionverify.go:109-111,146-148`）、`VerifyRun` 校验顺序改为 run→db_session_id→status（`session_verify.go:28-40`）、设计文件边界改为 `capability/registry.go`（设计 `§5:155`）。本轮实跑全量测试、`-race` 子集、`go build`、`go vet` 均 PASS。仍余 N-05（`web_provider` 每请求实时 `ListTools` 与“MCP 表启动期静态”措辞/测试覆盖）、N-06（T1/T2/T3 局部断言缺口、设计旧文与 Manifest `:12` 仍 V2）非阻断项；当前可进入用户验收/提交授权流程（建议先清理剩余 N 项）。
- **当前状态**：`DEL-199` 第 2 轮独立实施复审完成（静态审查 + 只读复跑；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；未 commit/push。
- **用户需要做什么**：确认是否接受 CONDITIONAL PASS；建议在 commit/验收前处理 N-05/N-06（`web_provider` 错误/实时 ListTools 测试、T1/T2 局部断言、Manifest/设计旧文）；**本审查结论不代表用户验收或提交授权**。
- **关键要点**：
  1. **I-01 已关闭**：`sessionverify.go:58-65` 对空/空白 `len(trimmed)==0 || trimmed[0] != '['` 返回 `"parse session messages: expected JSON array"`；`null`/`{}`/非数组首字符均被拒绝；`[]`/正常扁平数组仍解析；`sessionverify_test.go:63-67` 循环断言 `not-array`/空串/空白/`null`/`{}` 均 error；T2 `session_verify_test.go` 通过 `ParseSessionMessagesJSON` 正常解析夹具。
  2. **N-01/N-02/N-03/N-04 已处理**：`formatToolCalls` 用 `json.Marshal(calls)`（`sessionverify.go:253-262`），消除 `|`/`;` 分隔符碰撞；`NormalizeSessionRows` 丢弃空 assistant（`:109-111`），与 `NormalizeDerived:146-148` 对齐；`VerifyRun` 先 `GetAIRun`/`!ok`/`DBSessionID` 再 `exec.Status`（`session_verify.go:28-40`），`TestVerifyRunGuards:81-92` 相应更新；设计 `§5:155` 已将 `ErrWebUnavailable` 落点改为 `internal/capability/registry.go`，与实现一致。
  3. **N-05/N-06 残留（NON-BLOCKING）**：`web_provider.go:32-40` 每请求实时 `ListTools`（`httpMCPProvider.ListTools` 实为网络调用，`capability_providers.go:272-293`），设计 `§4.2:147` 仍称“MCP 表启动期静态、无缓存需要”，T3 未覆盖 `Call` 错误/全部 `ListTools` 失败，建议后续补；`sessionverify_test.go` 仍未断言 `CompareSessionRun` 的 toolCalls/顺序差异与嵌套 extras；`design` `§2:48`/`§2:51` 仍引用 `aichat.go:81`/`aitool_alias.go:213-216` 过期行号，`§2:50` 仍写“VerifyRun 复用该读取”；`MANIFEST.md:12` 仍 `Manifest Version：V2`（输入 V7）。
  4. **测试结果**：命令 1 全量 PASS（server 30.607s）、命令 2 `-race` PASS（sessionverify 1.019s、server 10.030s）、命令 3 build/vet PASS；与 `TEST_REPORT_WEB_SESSION.md:26-28` 一致；临时烟测本轮未复跑（`:20` 记录保留）。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-199` |
| Stage | `2026-12-28_web-session-verification` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-29 |
| 文档类型 | `IMPLEMENTATION_REVIEW`（第 2 轮） |
| 审查对象 | P1-S5-3A/B 实施结果 I-01 整改（`DEL-196`/`DEL-197` 补充章节；设计 V3 `DEL-191` / `DEL-194`） |
| 前序审查 | `DEL-198` 第 1 轮实施审查（FAIL：仅 I-01 `ParseSessionMessagesJSON` 空/空白/`null` 未按契约报错） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer，未参与 P1-S5-3 设计或实施；仅依据只读设计/治理文档、现状源码、差异与只读命令独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户验收、批准或提交/发布授权。 |
| 本轮结论 | **CONDITIONAL PASS（0 项 BLOCKING）**；I-01 已关闭；N-01~N-04 整改已落地；N-05/N-06 为 NON-BLOCKING |

---

## 审查对象/命令记录

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| 设计（基准） | `/data/workspace/workbench/.project-execution/stages/2026-12-28_web-session-verification/design/DESIGN_WEB_SESSION_VERIFICATION.md` | `DEL-191` V3（文件边界 `:155` 已勘误为 `registry.go`） |
| Manifest | `.../MANIFEST.md` | V7 内容（`DEL-198` VERIFIED、`DEL-199` NOT_CREATED）；`:12` 仍 `Manifest Version：V2`（N-06） |
| 实施/测试报告 | `.../implementation-reports/IMPLEMENTATION_REPORT_WEB_SESSION.md`（`:13-16` 整改）、`.../test-reports/TEST_REPORT_WEB_SESSION.md`（`:22-30` 复测） | 只读 |
| 整改源码/测试 | `internal/sessionverify/{sessionverify.go,sessionverify_test.go}`、`internal/server/{session_verify.go,session_verify_test.go}`、`.../design/DESIGN_WEB_SESSION_VERIFICATION.md` | 只读核对 + 复跑 |
| 其他实现 | `internal/server/{web_provider.go,web_provider_test.go,capability_wiring.go}`、`internal/capability/registry.go`、`internal/config/{config.go,config_test.go}`、`config.yaml`、`CHANGELOG.md` | 只读（与第 1 轮一致，无新增变更） |
| 源码基线 | git `HEAD` = `d1cbe01`；工作区仅既有声明变更，无新增未跟踪产物 | 只读 |

### 命令记录（实际复跑）

| # | 命令 | 实际结果 |
|---|---|---|
| 1 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/sessionverify ./internal/agent ./internal/capability ./internal/server ./internal/config/... ./internal/events/... ./internal/workspace ./internal/db/... ./internal/pipeline/... ./cmd/workbench -count=1` | **PASS（exit 0）**：sessionverify 0.004s、agent 0.005s、capability 0.005s、server 30.607s、config 0.011s、events 0.007s、workspace 0.008s、db 6.084s、pipeline 1.215s、cmd 0.227s |
| 2 | `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/sessionverify ./internal/capability ./internal/server -run 'TestParseNormalizeAndCompare\|TestVerifyRun\|TestWebMCPProviderAndConfig\|TestToolPipeline\|TestApprovalAdapter\|TestServerStreamingRuntime\|TestWorkspaceArtifact' -count=1` | **PASS（exit 0）**：sessionverify 1.019s、capability 1.019s（`[no tests to run]`，编译通过）、server 10.030s |
| 3 | `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...` | **PASS（BUILD_EXIT=0）** |
| 4 | `CGO_ENABLED=1 go vet -tags sqlite_fts5 ./...` | **PASS（VET_EXIT=0）** |
| 5 | 临时二进制启动烟测 | **本轮未复跑**；保留 `TEST_REPORT_WEB_SESSION.md:20` 记录，无独立烟测证据。 |

---

## I-01 关闭核对

**I-01：`ParseSessionMessagesJSON` 对空串/空白/`null` 顶层输入未按设计返回 error —— 已关闭。**

| 检查点 | 结论 | 证据 |
|---|---|---|
| 空串/空白/`null`/`{}` 明确 error | **已满足** | `internal/sessionverify/sessionverify.go:57-65`：`trimmed := bytes.TrimSpace(raw)`；`if len(trimmed) == 0 || trimmed[0] != '[' { return nil, fmt.Errorf("parse session messages: expected JSON array") }`；随后 `json.Unmarshal` 解析 `[]map`。空串/空白因长度/首字符拒绝，`null`/`{}` 首字符非 `[` 拒绝，非数组均返回 error；`[]`/扁平数组正常解析。 |
| 正常扁平数组/字段解析不回归 | **已满足** | `sessionverify.go:66-88` 保持 `clientMsgId/role/content` 提取、其余字段进 `Fields`；`sessionverify_test.go:11-20` 正常数组/`Fields["toolCalls"]` 断言通过。 |
| T1 真实覆盖 | **已满足** | `sessionverify_test.go:63-67`：循环 `[]string{`not-array`, ``, `   `, `null`, `{}`}` 调 `ParseSessionMessagesJSON` 并 `require.Error`；覆盖本次 I-01 全部输入；T2 `session_verify_test.go:35-38` 正常 Parse 夹具。 |
| 行级 malformed toolCalls 容错不回归 | **已满足** | `sessionverify.go:91-114,182-205` 保持 `Fields["toolCalls"]`/嵌套 `extras` 解析、`parseToolCalls` 非法忽略；`sessionverify_test.go:45-48` 仍断言 malformed `toolCalls` 忽略。 |
| 引入回归 | **未发现** | `ParseSessionMessagesJSON` 仅新增首字符/长度检查；`json.Unmarshal` 仍对非法数组内容报错；原有 `[]`/正常数组行为不变；全量/`-race` 测试 PASS。 |

**I-01 结论：关闭。**

---

## N-01~N-06 复核

| 项 | 状态 | 证据/说明 |
|---|---|---|
| N-01 `formatToolCalls` 分隔符碰撞 | **已解决** | `sessionverify.go:253-262` 改用 `json.Marshal(calls)`，`ToolCall` 带 JSON tag（`:12-16`），不再用 `ID|Name|Arguments` 拼接；`CompareSessionRun:174-177` 比较 JSON 字符串；T1 `:34` 断言 `{"a":1}` 规范化。 |
| N-02 空 assistant 两侧不一致 | **已解决** | `NormalizeSessionRows` 在 `sessionverify.go:109-111` 对 `Role=="assistant" && Content=="" && len(calls)==0` 丢弃；`NormalizeDerived` `:146-148` 同样丢弃；T1 `sessionverify_test.go:68-70` 断言两侧空。 |
| N-03 `VerifyRun` 顺序 | **已解决** | `internal/server/session_verify.go:28-40` 改为 `GetAIRun` → `!ok` → `DBSessionID` → `exec.Status`，与设计 `§3.2:122` 顺序一致；`session_verify_test.go:81-92` 先验证 `GetAIRun` 不存在再建 run 验证非 done。 |
| N-04 `ErrWebUnavailable` 文件边界 | **已解决** | 设计 `§5:155` 已改为修改 `internal/capability/registry.go`（`ErrWebUnavailable`）；实际 `internal/capability/registry.go:16` 定义、`capability/registry.go` diff 一致；`capability.go` 未改与设计一致。 |
| N-05 `web_provider` 实时 ListTools/测试 | **仍 NON-BLOCKING** | `web_provider.go:32-40` 每请求遍历 `s.cfg.AI.MCP.Servers` 调 `MCP().ListTools`（失败 `slog.Warn` 跳过），`httpMCPProvider.ListTools` 为实时网络调用（`capability_providers.go:272-293`）；设计 `§4.2:147` 仍写“MCP 表启动期静态、无缓存需要”，T3 `web_provider_test.go:39-113` 未覆盖 `Call` 错误/全部 `ListTools` 失败/`s.cfg==nil` 断言。不影响当前只读 opt-in 主路径，建议后续补。 |
| N-06 测试/文档残留 | **仍 NON-BLOCKING** | T1 仍未断言 `CompareSessionRun` 的 toolCalls 差异/顺序差异与嵌套 `extras`；T2 未覆盖 malformed 顶层 JSON 经 Parse 的显式用例、`slog.Warn` 捕获、`GetAIRun` DB 错误；T3 缺错误分支；设计 `§2:48` 仍 `aichat.go:81`、`§2:51` 仍 `aitool_alias.go:213-216`（文件仅 83 行），`§2:50` 仍写 `VerifyRun 复用该读取`；本阶段 `MANIFEST.md:12` 仍 `Manifest Version：V2`（输入 V7）。建议清理，不阻断。 |

---

## 新发现问题（如有）

未发现整改引入的新 BLOCKING；未发现权限/安全/兼容性新增回归。`ParseSessionMessagesJSON` 新增的 `trimmed[0] != '['` 检查对合法 JSON 数组（含前导空白）正常，对空/空白/`null`/`{}` 统一返回 error；所有包测试、`-race`、build、vet 通过。仅有上述 N-05（`web_provider` 实时发现假设/测试缺口）与 N-06（T1/T2 局部断言、设计旧文、Manifest 版本）非阻断项。

---

## 结论与验收建议

- **整体结论**：**CONDITIONAL PASS（0 项 BLOCKING）**。
  - **I-01 已关闭**：`sessionverify.go:58-65` 首字符/空长度检查拒绝空串/空白/`null`/`{}`；T1 `sessionverify_test.go:63-67` 真实覆盖；正常扁平数组与 malformed toolCalls 容错保持。
  - **N-01~N-04 已处理**：`formatToolCalls` JSON 编码、空 assistant 两侧丢弃、`VerifyRun` 校验顺序、`ErrWebUnavailable` 文件边界均落地并与测试/设计一致。
  - **N-05/N-06** 仍为 NON-BLOCKING（`web_provider` 实时 ListTools 假设/错误测试、T1/T2 局部断言缺口、设计旧文引用、Manifest 版本）。
  - **命令验证**：本轮全量/`-race`/build/vet 均 PASS；临时烟测未复跑。
- **验收建议**：**可进入用户验收/提交授权流程**；建议在 commit 前清理 N-05/N-06（补 `web_provider` Call/全 ListTools 失败测试、T1 toolCalls/顺序/嵌套 extras 断言、修正设计旧文与 Manifest 版本），不要求再次实施复审。**本审查结论不代表用户验收、批准或提交/发布授权**。
- **声明**：本次仅静态审查与只读复跑（未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件 `IMPLEMENTATION_REVIEW_WEB_SESSION_ROUND2.md`，`DEL-199`）。
