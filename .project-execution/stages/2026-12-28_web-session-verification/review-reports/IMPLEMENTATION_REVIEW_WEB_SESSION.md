# ai_sessions 双轨校验与 web Provider（P1-S5-3A/B）独立实施审查报告

## 首屏摘要（面向人）

- **一句话结论**：**FAIL**。主体实现按设计 V3 落地，本轮只读复跑全量测试、`-race` 子集、`go build`、`go vet` 均 PASS；`internal/sessionverify` 规范化/比较、`Server.VerifyRun` 的 `exec.RunID`/owner/`ok`/`DBSessionID`/`status`/显式窗口校验、`capabilities.web` wiring 与 `webMCPProvider` 主路径均基本正确。但发现 **1 项 BLOCKING**：**I-01** `ParseSessionMessagesJSON`（`internal/sessionverify/sessionverify.go:57-65`）对空 `raw` 返回 `(nil,nil)`、对顶层 JSON `null` 通过 `json.Unmarshal(null,&[]map)` 返回空切片且无 error，违反设计 V3 `§3.1:71-73,111` “顶层非数组/非法 JSON 返回 error”；T1 只测 `not-array` 非法 JSON（`sessionverify_test.go:63-65`），未覆盖 `null`/空串。另有多项 NON-BLOCKING：`CompareSessionRun` 用 `ID|Name|Arguments` 拼接字符串比较 toolCalls（格式边界碰撞风险）、空 assistant 行在会话侧未丢弃导致潜在误报、`VerifyRun` status/`GetAIRun` 校验顺序与设计文字相反、`ErrWebUnavailable` 实际落 `registry.go` 而设计文件边界写 `capability.go`、测试覆盖缺口等。
- **当前状态**：`DEL-198` 独立实施审查完成（静态审查 + 只读复跑；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；当前不可验收、不可 commit/push。
- **用户需要做什么**：要求 Implementer 修复 `I-01`（`ParseSessionMessagesJSON` 对空串/`null`/非数组返回 error，补 T1 `null`/空串用例）并处理 N-01~N-06 后重跑指定命令、更新测试报告，重新提交实施复审。
- **关键要点**：
  1. **I-01（BLOCKING，契约/正确性）**：设计 V3 `§3.1:71-73` 要求 `ParseSessionMessagesJSON` “顶层非数组/非法 JSON 返回 error”；实现 `sessionverify.go:58-65` 对 `len(trimmed)==0` 直接 `return nil,nil`，对 `null` 由于 `json.Unmarshal` 到 `[]map[string]json.RawMessage` 不报错而返回空数组；`T1` 只测试 `json.RawMessage("not-array")`（`sessionverify_test.go:63-65`），未覆盖空串/`null`。`VerifyRun` 若调用方误传空/`null` 会得到空 rows 并在后续返回 `sessionRows window required`，公共解析函数本身与文档契约不符；属于具体正确性/验收契约缺陷。
  2. **已通过核对**：`ParseSessionMessagesJSON` 对正常扁平数组（`GetAISession.Messages` 形态）正确提取 `role/content/clientMsgId` 并保留 `Fields`（`sessionverify.go:57-89`）；`NormalizeSessionRows` 解析 `Fields["toolCalls"]`/兼容嵌套 `extras.toolCalls`、malformed 忽略并仅保留 user/assistant（`:93-112`）；`NormalizeDerived` 先过滤 `tool` 再折叠 assistant、按 ID 去重、最后非空正文、`normalizeArgs` 非法→`"{}"`（`:114-149,233-248`）；`VerifyRun` owner/`exec.RunID`/`GetAIRun` `ok`/`DBSessionID`/`exec.Status=="done"`/`sessionRows` nil/空/events disabled/warn 均实现（`session_verify.go:14-63`）；`capabilities.web` 配置/注册/懒构建（`config.go:37-40,764-766`、`capability_wiring.go:29-86`）及 `webMCPProvider` 候选只读/大小写/失败跳过/`ErrWebUnavailable`/Search/Fetch（`web_provider.go:24-88`）基本符合设计 V3。
  3. **测试**：本轮实跑全量测试 PASS（sessionverify 0.005s、server 30.560s 等）、`-race` PASS（sessionverify 1.021s、server 10.119s）、build/vet PASS；与 `TEST_REPORT_WEB_SESSION.md:17-19` 一致；临时烟测本轮未复跑。T1 缺少 `null`/空串、嵌套 extras、toolCalls/顺序差异断言；T2 缺少 malformed 顶层 JSON 经 Parse 的断言、warn 捕获、`GetAIRun` DB error；T3 缺少 `Call` 错误/全部 `ListTools` 失败/`s.cfg==nil` 断言（N-06）。
  4. **N 项**：N-01 `CompareSessionRun` `formatToolCalls` 字符串拼接比较（`sessionverify.go:250-258`）可能在 arguments/ID/name 含 `|`/`;` 时碰撞；N-02 `NormalizeSessionRows` 不丢弃空 assistant（`:93-112`）而 `NormalizeDerived` 丢弃（`:143-145`），前端流式占位/异步保存可能造成误报；N-03 `VerifyRun` 在 `GetAIRun` 前检查 `status`（`session_verify.go:28-30` vs 设计 V3 `§3.2:122` 顺序），错误优先级不一致但测试 `TestVerifyRunGuards` 固化了当前行为；N-04 `ErrWebUnavailable` 实际落 `internal/capability/registry.go:16` 而设计 `§5:155` 写 `capability.go`，`capability.go` 未改；N-05 `web_provider.go` 每次 `ListTools` 实时调用与实现/设计“MCP 表静态”假设、t3 覆盖有关；N-06 测试覆盖/文档及 Manifest 版本（`:12` 仍 V2）。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-198` |
| Stage | `2026-12-28_web-session-verification` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-29 |
| 文档类型 | `IMPLEMENTATION_REVIEW` |
| 审查对象 | P1-S5-3A/B 实施结果（`DEL-196` 实施报告、`DEL-197` 测试报告；设计 V3 `DEL-191` / `DEL-194`） |
| 审查依据 | `design/DESIGN_WEB_SESSION_VERIFICATION.md` V3、`review-reports/DESIGN_REVIEW_WEB_SESSION_VERIFICATION_ROUND3.md`（`DEL-194`） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer，未参与 P1-S5-3 设计或实施；仅依据只读设计/治理文档、现状源码、差异与只读命令独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户验收、批准或提交/发布授权。 |
| 本轮结论 | **FAIL**（1 项 BLOCKING：I-01；N-01~N-06 为 NON-BLOCKING） |

---

## 审查对象/证据

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| 设计（基准） | `/data/workspace/workbench/.project-execution/stages/2026-12-28_web-session-verification/design/DESIGN_WEB_SESSION_VERIFICATION.md` | `DEL-191` V3（`DEL-194` CONDITIONAL PASS） |
| Manifest | `.../MANIFEST.md` | V6 内容（`DEL-191` V3 SUBMITTED、`DEL-192`~`DEL-194` VERIFIED、`DEL-195`~`DEL-197`、`DEL-198` NOT_CREATED）；`:12` 仍 `Manifest Version：V2`（N-06） |
| 授权/实施/测试 | `.../decisions/DECISION_RECORD_WEB_SESSION_IMPL_AUTH.md`（`DEL-195`）、`.../implementation-reports/IMPLEMENTATION_REPORT_WEB_SESSION.md`（`DEL-196`）、`.../test-reports/TEST_REPORT_WEB_SESSION.md`（`DEL-197`） | 只读 |
| 新增源码 | `internal/sessionverify/{sessionverify.go,sessionverify_test.go}`、`internal/server/{session_verify.go,session_verify_test.go,web_provider.go,web_provider_test.go}` | 只读 |
| 修改源码/配置 | `internal/capability/registry.go`（增 `ErrWebUnavailable`）、`internal/config/{config.go,config_test.go}`、`config.yaml`、`internal/server/capability_wiring.go`、`CHANGELOG.md`、`.project-execution/project-management/STAGES.md`、本阶段 `MANIFEST.md` | 只读 |
| 源码基线 | git `HEAD` = `d1cbe01`；工作区仅上述声明变更（`internal/capability/capability.go` 未改，`registry.go` 改） | 只读 |

---

## 设计与实现对照

| 设计要求（V3） | 实现核对 | 结论 |
|---|---|---|
| `internal/sessionverify` 零内部依赖 | `sessionverify.go:3-10` 仅 import `bytes/encoding/json/fmt/strings`（标准库） | 通过 |
| `RawSessionMessage.Fields` 匹配 `GetAISession.Messages` 扁平 JSON | `sessionverify.go:20-25` `Fields map[string]json.RawMessage`；`ParseSessionMessagesJSON:57-89` 从顶层提取 `clientMsgId/role/content`、其余字段放 `Fields`；与 `readSessionMessages`（`internal/db/ai_sessions.go:105-145`）扁平形态一致 | 通过（空/`null` 契约缺陷见 I-01） |
| `ParseSessionMessagesJSON` 顶层非数组/非法 JSON error | **未完全满足（I-01）**：`:58-61` 空/空白 `return nil,nil`；`:62-65` `json.Unmarshal(null,&items)` 不报错并返回空切片；T1 仅测 `not-array`（`sessionverify_test.go:63-65`）；与 `§3.1:71-73,111` 不符 | **不通过（I-01）** |
| `NormalizeSessionRows` `Fields["toolCalls"]`/嵌套 extras、malformed 忽略、仅 user/assistant | `sessionverify.go:91-112`：`Fields["toolCalls"]`、fallback `Fields["extras"]` 解析 `toolCalls`；`parseToolCalls` 非数组/非法 JSON 返回 nil；仅 user/assistant；`normalizeArgs`（`:233-248`）合法 compact/非法 `"{}"` | 通过（空 assistant 对称性见 N-02） |
| `NormalizeDerived` 先过滤 tool 再折叠 assistant、ID 去重、最后非空正文 | `sessionverify.go:114-149`：先过滤 `role=="tool"`；连续 assistant 合并 `ToolCalls`（`mergeToolCalls:217-231` 按首次 ID 去重）、`Content` 取最后非空；空 assistant 丢弃（`:143-145`）；`normalizeArgs` 归一 | 通过 |
| `CompareSessionRun` 差异输出 | `sessionverify.go:151-177` 输出 count/role/content/toolCalls；`TestParseNormalizeAndCompare:50-61` 验证 content/count；但 `formatToolCalls` 用 `ID|Name|Arguments` 字符串拼接（`:250-258`）有碰撞风险（N-01）；T1 未实际断言 toolCalls/order diff（N-06） | 基本通过（N-01/N-06） |
| `VerifyRun` owner / `exec.RunID` / `GetAIRun` / `ok` / `DBSessionID` / `status` / 显式窗口 / events disabled / warn | `internal/server/session_verify.go:14-63`：`s==nil`/`execEvents==nil`/disabled→`events.ErrDisabled`；`GetExecution`→`exec.OrgID/UserID`；`exec.RunID==""`；`GetAIRun(...,exec.RunID)`；`!ok`/`DBSessionID==0`/`exec.Status!=done`；`len(sessionRows)==0`；`Messages` 映射 `DerivedEvent`；`NormalizeSessionRows`/`NormalizeDerived`/`Compare`；`!OK` `slog.Warn`；无路由/无生产调用（仅测试引用） | 通过（顺序差异 N-03） |
| `VerifyRun` 不内部全量 `GetAISession`、不切读路径/无路由 | `session_verify.go` 不调用 `GetAISession`；`grep VerifyRun` 仅定义+测试；`aichat.go` 未改 | 通过 |
| `capabilities.web` 配置/默认/merge/order/lazy/error | `internal/config/config.go:37-40,764-766` 增 `Web`/override；`config.yaml:158` 注释；`capability_wiring.go:29-86` `resolveCapabilityNames` 加 Web、`supportedProvider(NameWeb)` 接受 `""`/`"mcp"`、`order` 追加 Web、空跳过、`mcp` 注册 `webMCPProvider`、非法值报错；`capabilities()` 懒构建沿用 `buildCapabilityRegistry` | 通过（文件边界差异 N-04） |
| `webMCPProvider` 候选发现/只读/大小写/失败跳过/ErrWebUnavailable | `web_provider.go:24-52`：nil cfg/`MCP()==nil`→`ErrWebUnavailable`；按 `s.cfg.AI.MCP.Servers` 顺序 `ListTools`；失败 `slog.Warn` 跳过；`strings.Contains(t.Name, keyword)` 大小写敏感；`cfg.ReadOnly || t.Annotations.ReadOnlyHint`；首个匹配；无候选 `ErrWebUnavailable`；与设计 V3 `§4.2:147` 一致（每请求实时 ListTools 假设见 N-05） | 通过 |
| `Search`/`Fetch` 参数/返回值/错误 | `web_provider.go:54-88`：空 query/url error；`args` query/topK/url；`MCP().Call`；Call 错误透传；空 Search 文本返回空切片；`WebResult{Snippet}`/`WebFetchResult{URL,Content}`；符合设计 V3 `§4.2:148-149` | 通过 |
| `web_search` 别名/工具表/审批不变 | `git diff` 未改 `aitool_alias.go`/`tool_registry.go`/`aichat.go`；`web_provider.go:150` 不修改 `mcpTools`/`toolCatalog`/`expandToolAliases`/`NeedApproval`；T3 `web_provider_test.go:110-112` 断言别名输出不变；仅 `capabilities` 新增 opt-in Provider | 通过 |
| 范围/无迁移/无路由/无前端/无依赖/旧表/schema 33 | `git status`/`git diff`：仅本阶段新增源码/测试、`registry.go`/`config`/`config.yaml`/`capability_wiring.go`/`CHANGELOG`/治理文档；无迁移/路由/前端/go.mod/旧表；`VerifyRun` 未挂路由；S5-3C 未做 | 通过（`capability.go` 未改/N-04） |
| `ErrWebUnavailable` 哨兵 | `internal/capability/registry.go:16` 定义，`web_provider.go:26,30,51` 使用；功能导出正确；设计与实际文件落点差异 N-04 | 通过（N-04） |

---

## 测试证据/命令记录

| # | 命令 | 实际结果 |
|---|---|---|
| 1 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/sessionverify ./internal/agent ./internal/capability ./internal/server ./internal/config/... ./internal/events/... ./internal/workspace ./internal/db/... ./internal/pipeline/... ./cmd/workbench -count=1` | **PASS（exit 0）**：sessionverify 0.005s、agent 0.005s、capability 0.005s、server 30.560s、config 0.013s、events 0.006s、workspace 0.020s、db 5.960s、pipeline 1.215s、cmd 0.230s |
| 2 | `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/sessionverify ./internal/capability ./internal/server -run 'TestParseNormalizeAndCompare\|TestVerifyRun\|TestWebMCPProviderAndConfig\|TestToolPipeline\|TestApprovalAdapter\|TestServerStreamingRuntime\|TestWorkspaceArtifact' -count=1` | **PASS（exit 0）**：sessionverify 1.021s、capability 1.021s（`[no tests to run]`，编译通过）、server 10.119s |
| 3 | `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...` | **PASS（BUILD_EXIT=0）** |
| 4 | `CGO_ENABLED=1 go vet -tags sqlite_fts5 ./...` | **PASS（VET_EXIT=0）** |
| 5 | 临时二进制启动烟测 | **本轮未复跑**；`TEST_REPORT_WEB_SESSION.md:20` 声称 port 18087、`/` 200、`/api/userinfo` 401、schema=33；本轮无独立烟测证据；`TEST_REPORT` 命令 1/2 耗时与本轮基本一致。 |

**T1~T4 兑现**：
- T1：`sessionverify_test.go:11-67` 覆盖扁平数组解析、`toolCalls`/steps 字段、`NormalizeDerived` 折叠、malformed args 归一、malformed `toolCalls` 忽略、content/count diff、`not-array` 顶层非法 JSON；**缺** `null`/空串顶层、嵌套 `extras`、Compare `toolCalls`/顺序 diff、空 assistant 行断言（I-01/N-06）。
- T2：`session_verify_test.go:15-98` 覆盖真实 DB/event 成功对比、content 差异、owner mismatch、缺失 execution、`events` disabled、`RunID` 缺失、非 done、run 不存在、`DBSessionID==0`；**缺** malformed 顶层 JSON 经 `ParseSessionMessagesJSON` 的显式用例、`slog.Warn` 捕获、`GetAIRun` DB 错误、错误窗口/跨 session 说明；`TestVerifyRunGuards` 非 done 用例依赖实现先判 status（见 N-03）。
- T3：`web_provider_test.go:39-113` 覆盖默认 Web nil、非法配置、`mcp` 注册、fake MCP 候选/只读/失败跳过/大小写/query/topK/fetch、空 query/url、无候选/无 MCP `ErrWebUnavailable`、`web_search` 别名；**缺** `Call` 错误、全部 ListTools 失败、`s.cfg==nil`、`s.caps` 保留等（N-06）。
- T4：全量/race/build/vet 实际 PASS；烟测未复跑；无新迁移（schema=33）。

---

## 范围核对

- `git status --short --untracked-files=all`：已跟踪修改为 `STAGES.md`、本阶段 `MANIFEST.md`、`CHANGELOG.md`、`config.yaml`、`internal/capability/registry.go`、`internal/config/{config.go,config_test.go}`、`internal/server/capability_wiring.go`；新增 `internal/sessionverify/{sessionverify.go,sessionverify_test.go}`、`internal/server/{session_verify.go,session_verify_test.go,web_provider.go,web_provider_test.go}`；无迁移/路由/前端/`go.mod`/旧表/`internal/db/**`、`events/**`、`agent/**`、`workspace/**`、`pipeline/**` 修改；S5-3 范围符合设计，S5-3C 未实施；`CHANGELOG.md` 已补；E2E schema 保持 33。
- `internal/capability/capability.go` 未在 diff（`ErrWebUnavailable` 实际落 `registry.go`），与设计 `§5:155` 文件边界声明不同（N-04）；`VerifyRun` 无 HTTP 路由、无生产调用（仅测试）；`web_search`/`tool_registry`/`aichat` 未改。
- `TEST_REPORT_WEB_SESSION.md:17-19` 记录的命令结果与本轮一致；`MANIFEST.md:12` 仍 `Manifest Version：V2`（输入为 V6；N-06）。

---

## 发现清单

### I-01（BLOCKING，正确性/契约）：`ParseSessionMessagesJSON` 对空 raw 与顶层 `null` 不返回 error

- **证据**：
  - 设计 V3 `§3.1:71-73,111`：`ParseSessionMessagesJSON` “顶层非数组/非法 JSON 返回 error；行级 toolCalls 非法不在此报错”；设计 `§5:160` T1 要求 `ParseSessionMessagesJSON` 顶层非法 JSON 报错。
  - 实现 `internal/sessionverify/sessionverify.go:57-65`：
    ```go
    trimmed := bytes.TrimSpace(raw)
    if len(trimmed) == 0 {
        return nil, nil
    }
    var items []map[string]json.RawMessage
    if err := json.Unmarshal(trimmed, &items); err != nil {
        return nil, fmt.Errorf("parse session messages: %w", err)
    }
    ```
    空串/空白直接返回 nil,nil；`raw = "null"` 时 `json.Unmarshal` 对 `null` 到切片不报错，返回空切片且无 error；两者均属“顶层非数组/非法 JSON”，按设计应返回 error。
  - 测试 `internal/sessionverify/sessionverify_test.go:63-65` 只测 `json.RawMessage("not-array")`（非法 JSON），未测空串/空白/`null`；`TEST_REPORT_WEB_SESSION.md:24` 声称覆盖顶层非法 JSON，实际覆盖不完整。
- **影响**：公共解析函数与文档契约不一致；调用方误传空/`null` 得到 `nil,nil` 而非可识别错误（后续 `VerifyRun` 只报 `sessionRows window required`，掩盖输入格式错误）；T1 无法证明“顶层非数组均报错”。
- **建议**：空/空白 raw 返回 error；拒绝 `null`（如先检查 `trimmed[0] == '['` 或 `json.Unmarshal` 后校验非 `null`/array 类型）；T1 增加空串、空白、`null`、非数组 JSON 用例。

### N-01（NON-BLOCKING，比较健壮性）：`CompareSessionRun` 用字符串拼接比较 toolCalls，存在分隔符碰撞风险

- **证据**：`sessionverify.go:250-258` `formatToolCalls` 将每个 `ToolCall` 拼成 `ID+"|"+Name+"|"+Arguments` 再用 `";"` 连接，随后在 `CompareSessionRun:171-173` 做字符串比较；arguments 为任意合法 JSON 字符串（可含 `|`/`;`），ID/Name 也未做转义/长度校验；理论上不同 toolCalls 序列可产生相同格式化字符串而漏报差异。
- **建议**：改为逐字段深比较（先比 len，再逐项 `ID/Name/Arguments`）或对 `[]ToolCall` 做 JSON 编码比较；`DiffItem.Expect/Got` 仍可保留可读 JSON；补含分隔符 arguments 的回归用例。

### N-02（NON-BLOCKING，边界）：空 assistant 行在会话侧保留、派生侧丢弃，可能产生潜在误报

- **证据**：`NormalizeSessionRows`（`sessionverify.go:93-112`）保留所有 user/assistant（包括 Content 空且 ToolCalls 空）；`NormalizeDerived`（`:143-145`）丢弃空 assistant；设计 V3 `§3.1:110` 也仅声明派生侧丢弃。前端流式初期会 push 空 assistant 占位（`useAIChat.ts:638,670`），异步 `persistSession`（`:381-440`）可能让窗口含空 assistant；若调用方传入该窗口，会话侧多一条而派生侧无，产生 count diff。
- **建议**：统一两侧空 assistant 过滤规则（建议 `NormalizeSessionRows` 也过滤，或明确调用方窗口必须过滤），T1/T2 增加空 assistant 夹具；非当前主路径阻断。

### N-03（NON-BLOCKING，错误优先级/设计文字）：`VerifyRun` 先判 `exec.Status` 再 `GetAIRun`，与设计步骤顺序不同

- **证据**：`internal/server/session_verify.go:28-31` 在 `GetAIRun` 前检查 `exec.Status != events.StatusDone`；设计 V3 `§3.2:122` 文字顺序为 `GetAIRun` → `!ok`/`DBSessionID` → `exec.Status`；`TestVerifyRunGuards`（`session_verify_test.go:82-87`）构造非 done 且无 ai_runs 行并断言 `"execution not done"`，固化了实现顺序。对合法 done/失败执行成功路径无影响，仅错误优先级/文档一致性差异。
- **建议**：同步设计 V3 步骤顺序或调整实现/测试；非阻断。

### N-04（NON-BLOCKING，文件边界/哨兵落点）：`ErrWebUnavailable` 实际落在 `registry.go`，设计写 `capability.go`

- **证据**：`internal/capability/registry.go:16` 新增 `ErrWebUnavailable`；`internal/capability/capability.go` 未修改；设计 `§5:155` 列修改 `internal/capability/capability.go`（`ErrWebUnavailable`），实际变更文件列表也包含 `registry.go`；同包导出符号功能正常，所有既有 capability 错误哨兵均在 `registry.go`，落点合理但需同步设计/报告边界。
- **建议**：更新设计/实施报告文件边界或移动字段；非阻断。

### N-05（NON-BLOCKING，实现假设/覆盖）：`web_provider.go` 每请求实时 `ListTools` 与测试覆盖

- **证据**：`web_provider.go:32-40` 每次 Search/Fetch 遍历 `s.cfg.AI.MCP.Servers` 调 `MCP().ListTools`，失败 `slog.Warn` 跳过；`web_provider_test.go:39-113` 覆盖 fake 正常/失败跳过/无候选，但未覆盖 `Call` 错误、全部 `ListTools` 失败、`s.cfg==nil`/`s==nil`/`MCP` 为 nil 独立用例；设计 V3 `§4.2:147` 沿用“每请求重新发现（MCP 表启动期静态）”说法，而真实 `httpMCPProvider.ListTools` 为实时网络调用（`capability_providers.go:272-293`），性能/故障时需明确不加缓存是否可接受。
- **建议**：明确实时发现/超时策略，补 T3 错误分支测试；非阻断。

### N-06（NON-BLOCKING，测试覆盖/治理文档）：T1~T3 断言缺口与 Manifest/文档版本

- **证据**：T1 `sessionverify_test.go:11-67` 未覆盖 `null`/空串（与 I-01 相关）、嵌套 `extras`、Compare `toolCalls`/顺序差异（只断言 content/count）、空 assistant；T2 `session_verify_test.go:15-98` 未覆盖 malformed 顶层 JSON（经 Parse 的显式用例）、`slog.Warn` 捕获、`GetAIRun` DB 错误、非 chat/错误窗口；T3 未覆盖 `Call` 错误/全部 `ListTools` 失败/`s.cfg==nil`；`TEST_REPORT_WEB_SESSION.md:24-25` 的覆盖描述超出实际断言；本阶段 `MANIFEST.md:12` 仍 `Manifest Version：V2`（输入为 V6），且 `Manifest.md` 首屏仍写 `DESIGNING` 待实施审查（状态可更新）。
- **建议**：补上述测试并修正报告/Manifest 版本；与 I-01 修复一并重跑全量、`-race`、build、vet、烟测并更新测试报告。

---

## 结论与验收建议

- **整体结论**：**FAIL**。
  - **I-01（BLOCKING）**：`ParseSessionMessagesJSON` 对空 raw 返回 `(nil,nil)`、对顶层 `null` 返回空切片无 error，违反设计 V3 “顶层非数组/非法 JSON 返回 error”；T1 未覆盖空串/`null`，公共契约与测试验收不成立。
  - 其余核心实现（规范化/先过滤 tool/`normalizeArgs`、`VerifyRun` owner/`exec.RunID`/`ok`/`DBSessionID`/`status`/显式窗口、`capabilities.web` wiring、`webMCPProvider` 发现/只读/错误/别名不变）静态核对基本符合 V3；N-01~N-06 为 NON-BLOCKING。
- **验收建议**：**暂不验收、不可 commit/push**。要求 Implementer 修复 I-01（拒绝空/空白/`null` 顶层输入并补 T1），建议同时处理 N-01（toolCalls 深比较）、N-02（空 assistant 对齐）、N-04/N-06（文件边界/测试与 Manifest 文档），重跑指定全量、`-race`、build、vet、烟测并更新 `TEST_REPORT_WEB_SESSION.md`，再提交第 2 轮独立实施复审。**本审查结论不代表用户验收、批准或提交/发布授权。**
- **声明**：本次仅静态审查与只读复跑（命令结果见上；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件 `IMPLEMENTATION_REVIEW_WEB_SESSION.md`，`DEL-198`）。
