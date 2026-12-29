# ai_sessions 双轨校验与 web Provider（P1-S5-3）详细设计 V3 独立设计复审报告（第 3 轮）

## 首屏摘要（面向人）

- **一句话结论**：**CONDITIONAL PASS（0 项 BLOCKING）**。V3 已在规范性正文关闭第 2 轮残留 **B-04**：`RawSessionMessage` 改为扁平字段 `Fields map[string]json.RawMessage`，新增 `ParseSessionMessagesJSON` 把 `GetAISession.Messages` 的扁平 JSON 数组转为 `[]RawSessionMessage`；顶层非法/非数组 JSON 报错，行级 `toolCalls` 非法由 `NormalizeSessionRows` 忽略，T1/T2 已同步断言；B-01/B-02/B-03 保持关闭。仍未清理的仅有 N-01~N-05 文档/测试/边界细节（含 `§2:50` 仍写“VerifyRun 复用 GetAISession”旧文、空 assistant 行归一不对称、`web` 实时 ListTools 假设、源码引用/Manifest 版本），均不构成阻断。**可进入实施授权流程**，建议实施前/实施中清理 N 项。
- **当前状态**：`DEL-194` 第 3 轮独立设计复审完成（仅静态只读核对；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；`DEL-191` V3 可进入实施授权流程。
- **用户需要做什么**：确认是否接受 CONDITIONAL PASS，并按 S5-3A（双轨校验）/ S5-3B（web Provider）分别授予实施与测试权限；建议顺带处理 N-01~N-05（尤其 `§2:50` 旧文和 N-01 空 assistant/malformed 细节）；**本审查结论不代表用户批准、验收或提交授权**。
- **关键要点**：
  1. **B-04 已关闭**：V3 `§3.1:62-73` 将 `RawSessionMessage` 改为 `{ClientMsgID, Role, Content, Fields map[string]json.RawMessage}`，`ParseSessionMessagesJSON(raw json.RawMessage) ([]RawSessionMessage,error)` 按 `GetAISession.Messages` 扁平 JSON（`readSessionMessages` 将 `extras` 展开到顶层，`internal/db/ai_sessions.go:105-145,202-222`）提取 `role/content/clientMsgId`，其余字段放 `Fields`；`§3.1:98-100,111` `NormalizeSessionRows` 解析 `Fields["toolCalls"]`（兼容嵌套 extras），`Fields["toolCalls"]` 非法忽略并按无 toolCalls；`§3.1:111` 顶层非法/非数组 JSON 返回 error；T1 `§5:160`、T2 `§5:161` 同步覆盖 `ParseSessionMessagesJSON`、malformed 顶层 JSON、行级 toolCalls、`Fields.toolCalls`。
  2. **B-01/B-02/B-03 保持关闭**：`§3.2:120-126` 仍使用 `exec.RunID` 调 `GetAIRun`、校验 owner/`exec.RunID`/`ok`/`DBSessionID`/`exec.Status=="done"`；`§3.2:117,123` 仍有显式 `sessionRows` 参数、nil/空拒绝、`GetAISession` 不作为内部行为、多轮限制声明；`§3.1:98-105` 的规范化函数/先过滤 tool 再折叠 assistant/`normalizeArgs`/仅 done 仍完整。
  3. **N 项非阻断**：N-01 `NormalizeSessionRows` 未声明空 assistant 行处理（只有 `NormalizeDerived` 丢弃空 assistant），前端流式占位/异步保存仍可能产生不对称；N-02 `§2:50`、`§1.1:27` 残留“VerifyRun 复用 GetAISession/内部切片”旧文与源码引用（`aichat.go:81`、`aitool_alias.go:213-216`）过期、`MANIFEST.md:12` 仍 `Manifest Version：V2`；N-03 `§4.2:147` “MCP 表启动期静态、无缓存需要”与 `httpMCPProvider.ListTools` 实时网络调用（`capability_providers.go:272-293`）不符，T3 未覆盖 `ListTools`/`Call` 错误；N-04 T2 “malformed 顶层 JSON”实际需先经 `ParseSessionMessagesJSON`（`VerifyRun` 参数已是 `[]RawSessionMessage`），措辞需同步；N-05 `VerifyRun` 的 `sessionRows` 不携带 sessionID/窗口标识，调用方传错窗口无防护（仅只读诊断、无生产调用，非阻断）。
- **典型测试/验证关注**：实现时请以 `ParseSessionMessagesJSON` 作为 `GetAISession.Messages`→`VerifyRun` 的固定桥梁，确保真实扁平 JSON 夹具有 `toolCalls` 顶层键；T2 malformed 顶层 JSON 经 Parse 返回 error，不要误传给 `VerifyRun`；T1/T2 覆盖空 assistant/嵌套 extras 时应按 N-01 明确预期。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-194` |
| Stage | `2026-12-28_web-session-verification` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-28 |
| 文档类型 | `DESIGN_REVIEW`（第 3 轮） |
| 审查对象 | `DEL-191` ai_sessions 双轨校验与 web Provider（P1-S5-3）详细设计 V3 |
| 前序审查 | `DEL-192` 第 1 轮设计审查（FAIL：B-01~B-03 + N-01~N-05）；`DEL-193` 第 2 轮设计复审（FAIL：仅 B-04 扁平 JSON 契约） |
| 启动决策 | `DEL-190` / `DEC-20261228-013` |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer，未参与 P1-S5-3 设计或实施；仅依据只读设计/治理文档、现状源码与只读命令独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或实施授权。 |
| 本轮结论 | **CONDITIONAL PASS（0 项 BLOCKING）**；B-04 已关闭；B-01/B-02/B-03 保持关闭；N-01~N-05 为 NON-BLOCKING |

---

## 审查对象版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-28_web-session-verification/MANIFEST.md` | 内容含 `DEL-191` V3 SUBMITTED、`DEL-192`/`DEL-193` VERIFIED、`DEL-194` NOT_CREATED；`:12` 仍写 `Manifest Version：V2`（输入为 V4，N-02） |
| 详细设计（受审） | `/data/workspace/workbench/.project-execution/stages/2026-12-28_web-session-verification/design/DESIGN_WEB_SESSION_VERIFICATION.md` | `DEL-191` V3（177 行） |
| 第 1/2 轮审查 | `.../review-reports/DESIGN_REVIEW_WEB_SESSION_VERIFICATION.md`、`.../DESIGN_REVIEW_WEB_SESSION_VERIFICATION_ROUND2.md` | `DEL-192` / `DEL-193` |
| 启动决策 | `.../decisions/DECISION_RECORD_WEB_SESSION_DESIGN_SCOPE.md` | `DEL-190` / `DEC-20261228-013` |
| 基线 | `.project-execution/stages/2026-12-28_streaming-runtime/baseline/BASELINE_STREAMING_RUNTIME_V1.md` | `BASELINE-STREAMING-RUNTIME-V1`（FROZEN） |
| 源码基线 | git `HEAD` = `d1cbe01`；仅本阶段治理/设计/报告文档变更，源码未改 | 只读 |
| 重点核对源码 | `internal/db/ai_sessions.go`、`internal/events/derive.go`、`internal/server/{aichat.go,capability_wiring.go,tool_registry.go}`、`internal/capability/capability.go`、`internal/server/capability_providers.go` | 只读 |

---

## 方法与限制

1. **静态只读核对**：对照 V3 `§1~§7`、第 2 轮报告与当前源码（`readSessionMessages` 扁平 JSON 形态、`events.DeriveMessages`、`GetAIRun`/`GetAISession`、`httpMCPProvider.ListTools`、`capability_wiring`、`tool_registry`）核对 B-04 与 B-01~B-03/N-01~N-05。
2. **只读命令**：`git status --short --untracked-files=all`、`git rev-parse --short HEAD`、`ls`、`sed`、`grep`；未运行测试/构建（设计未实施，无实现可验证），未修改任何文件。
3. **限制**：设计尚未实施；结论针对 V3 文本的可实现性、裁剪边界与验收可验证性，不验证未来运行行为。

---

## B-04 关闭核对

| 检查点 | 结论 | 证据/说明 |
|---|---|---|
| `RawSessionMessage` 匹配 `GetAISession.Messages` 扁平 JSON | **已满足** | V3 `§3.1:62-69`：`RawSessionMessage{ClientMsgID,Role,Content string; Fields map[string]json.RawMessage}`，注释明确 `readSessionMessages` 将 `extras` 展开到顶层；与 `internal/db/ai_sessions.go:105-145` 实际输出（`obj[role/content/clientMsgId]` + extras 顶层字段）一致；`§3.1:71-73` 新增 `ParseSessionMessagesJSON(raw json.RawMessage) ([]RawSessionMessage,error)`；`§3.1:111` 明确解析/字段归入 `Fields`。 |
| 顶层非法/非数组 JSON 可判定 | **已满足** | `§3.1:71-73`：顶层非数组/非法 JSON 返回 error；`§3.1:111` 复述；T1 `§5:160` 测试 `ParseSessionMessagesJSON` 顶层非法 JSON 报错；T2 `§5:161` 同步覆盖 malformed 顶层 JSON（实现时经 `ParseSessionMessagesJSON` 验证，见 N-04）。 |
| 行级 malformed `toolCalls` 预期可判定 | **已满足** | `§3.1:98-100,111`：`NormalizeSessionRows` 解析 `Fields["toolCalls"]`（兼容嵌套 `extras.toolCalls`），行级 `toolCalls` 非数组/字段缺失/非法 JSON 忽略并按无 toolCalls 处理，不阻断/不产生虚假崩溃；T1 `§5:160` 明确 `malformed 忽略`；T2 `§5:161` 覆盖行级 toolCalls。 |
| `NormalizeSessionRows` 与 `Fields`/nested extras 兼容 | **已满足（规则明确）** | `§3.1:98-100` 明确从 `Fields["toolCalls"]` 解析、兼容嵌套 `extras.toolCalls`；`§3.1:108` 仍用 `normalizeArgs` 归 arguments；`§3.1:104` 仅比较 role/content/toolCalls。嵌套 extras 的精确解析路径未单独给出伪代码，但不影响调用方主路径（见 N-01）。 |
| T1/T2 同步 | **已满足** | T1 `§5:160` 列 `ParseSessionMessagesJSON`（扁平解析/顶层非法）、`NormalizeSessionRows`（Fields.toolCalls/malformed 忽略/user/assistant）、`NormalizeDerived`、`CompareSessionRun`；T2 `§5:161` 列 malformed 顶层 JSON/行级 toolCalls；与 V3 API 同步。 |

**B-04 结论：关闭。**

### B-01/B-02/B-03 与 N-01~N-05 复核

| 项 | 状态 | 说明 |
|---|---|---|
| B-01 | **保持关闭** | `§3.2:120-122` 仍 `GetExecution` → owner/`exec.RunID` 校验 → `GetAIRun(..., exec.RunID)` 检查 `ok`/`DBSessionID`/`exec.Status=="done"`；与 `ai_runs.go:48-59`、`aichat.go:92-94` 一致。 |
| B-02 | **保持关闭** | `§3.1:98-110` 规范化函数/先过滤 tool 再折叠 assistant/`normalizeArgs`/仅 `status=="done"` 保持；V3 的 `ParseSessionMessagesJSON` 补齐真实 `GetAISession` 扁平 JSON 输入契约；T1 可执行。 |
| B-03 | **保持关闭** | `§3.2:117,123,126` 仍显式 `sessionRows` 参数、nil/空拒绝、不内部 `GetAISession` 全量、多轮自动切窗留后续；T2 覆盖 window 缺省。注意 `§2:50`/`§1.1:27` 旧文见 N-02。 |
| N-01 | **仍 NON-BLOCKING** | `§3.1:110` 只写 `NormalizeDerived` 丢弃空 assistant，未说明 `NormalizeSessionRows` 是否也丢弃空 assistant；前端流式占位（`useAIChat.ts:638,670`）/异步 `persistSession`（`:381-440`）可能使窗口含空 assistant，造成 count 差异；`NormalizeSessionRows` 仍无 error 返回（行级 malformed 已规定忽略，顶层由 Parse 报错）；嵌套 `extras` 解析细节未展开。建议统一空 assistant 归一规则并补 T1/T2。 |
| N-02 | **仍 NON-BLOCKING** | V3 `§2:50` 仍写“`VerifyRun` 复用该读取（GetAISession）”，与 `§3.2:126` 的“`GetAISession` 用于调用方自行取窗口，不作为 VerifyRun 内部行为”矛盾；`§1.1:27` 仍写“按 …关联后切片”，暗示内部切片；`§2:48` 引用 `aichat.go:81`（实际 `RunID` 在 `aichat.go:92-94`）、`§2:51` 引用 `aitool_alias.go:213-216`（文件仅 83 行，实际 `expandToolAliases:22-68`）；`MANIFEST.md:12` 仍 `Manifest Version：V2`（输入 V4）。规范性 §3.2 已正确，建议 V4 清理。 |
| N-03 | **仍 NON-BLOCKING** | `§4.2:147` 称“每请求重新发现（MCP 表启动期静态、无缓存需要）”，但 `httpMCPProvider.ListTools` 实际每次调 `entry.client.ListTools(ctx)` 走网络（`capability_providers.go:272-293`），并非启动期静态；T3 `§5:162` 未覆盖 `ListTools` 全失败/`Call` 错误；`webMCPProvider` 其余规则（`MCP()==nil`/`cfg==nil`→`ErrWebUnavailable`、失败 warn 跳过、大小写敏感、`ReadOnlyHint||cfg.ReadOnly`、空 query/url、Call 透传）已明确。 |
| N-04 | **仍 NON-BLOCKING** | T2 `§5:161` 写“malformed 顶层 JSON”由 `VerifyRun` 覆盖，但 `VerifyRun` 参数是 `[]sessionverify.RawSessionMessage`，顶层 JSON 非法只能在 `ParseSessionMessagesJSON`（T1）阶段体现；建议 T2 措辞改为“经 ParseSessionMessagesJSON 拒绝 malformed 顶层 JSON”，并补 `VerifyRun` 前解析夹具。 |
| N-05 | **仍 NON-BLOCKING** | `VerifyRun` 的 `sessionRows` 仅 `[]RawSessionMessage`，不含 `sessionID`/窗口标识；调用方若传入其他会话/错误窗口，`VerifyRun` 无校验（显式窗口调用方责任，且无生产路由/调用）；T2 可补错窗口/跨 session 说明，不阻断。 |
| N-06（原文引用/决策） | **NON-BLOCKING** | 启动决策 `:6` 仍写 `DEL-190` 待审查（设计交付物为 `DEL-191`）；建议同步治理引用。 |

---

## 新发现问题（如有）

未发现新的 BLOCKING。V3 仅新增/调整了 `sessionverify` 的扁平 JSON 解析与 malformed 规则，未引入权限、表结构、路由、前端或工具表变化；`web/mcp` Provider 仍为 opt-in、无生产消费者、不改 `web_search` 别名/工具表/审批（`§1.2:37-41`、`§4.2:150`、`§5:154-156`）。下列均为上述 NON-BLOCKING：

- **N-01（边界/测试）**：`NormalizeSessionRows` 空 assistant 行处理未与 `NormalizeDerived` 对齐；前端流式占位/异步持久化可能造成会话侧空行；建议统一丢弃或明确调用方负责过滤，并在 T1/T2 增加空 assistant/嵌套 extras 夹具。
- **N-02（文档/引用）**：`§2:50`、`§1.1:27` 仍保留 V1/V2 “VerifyRun 复用 GetAISession/内部切片”旧文；`§2:48/:51` 源码行号过期；`MANIFEST.md:12` 版本号为 V2（输入 V4）。
- **N-03（web 实现假设/测试）**：`§4.2:147` “MCP 表启动期静态”与 `capability.MCP.ListTools` 实时网络调用不符；T3 需覆盖 `ListTools`/`Call` 错误与多 server 失败。
- **N-04（T2 措辞）**：malformed 顶层 JSON 属于 `ParseSessionMessagesJSON`（T1），不是 `VerifyRun` 入参；措辞应同步。
- **N-05（窗口归属）**：`VerifyRun` 不校验 `sessionRows` 所属会话/窗口，依赖调用方；仅诊断用途，非阻断。
- **N-06（治理引用）**：决策记录 `DEL-190` 待审查表述过期。

---

## 结论与是否可进入实施

- **整体结论**：**CONDITIONAL PASS（0 项 BLOCKING）**。
  - **B-04 已关闭**：`RawSessionMessage.Fields` + `ParseSessionMessagesJSON` 准确承接 `GetAISession.Messages` 扁平 JSON；顶层非法 JSON 返回 error、行级 `toolCalls` 非法忽略规则明确；T1/T2 同步。
  - **B-01/B-02/B-03 保持关闭**：`VerifyRun` 关联/owner/ok/status 校验、显式 `sessionRows` 窗口与拒绝条件、规范化函数/顺序/`normalizeArgs`、T1/T2 覆盖保持；`web/mcp` 配置/错误/只读/启发式/别名不变边界明确。
  - N-01~N-06 均为 NON-BLOCKING，不阻止实施；建议实施前/实施中清理 N-02/N-04 文档与 N-01/N-03 测试边界。
- **是否可进入实施**：**可进入实施授权流程（按 S5-3A、S5-3B 分别授权、分别验收）**。建议在实施/测试报告落实 N-01~N-06 的修正（尤其 `§2:50` 旧文、空 assistant 归一、ListTools 错误测试、malformed 顶层 JSON 测试归属）；**本审查结论不代表用户批准、验收或提交/发布授权**。
- **声明**：本次仅静态审查与只读命令（`git status`/`git rev-parse`/`ls`/`sed`/`grep`；设计未实施，无测试/构建可运行），未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件 `DESIGN_REVIEW_WEB_SESSION_VERIFICATION_ROUND3.md`（`DEL-194`）。
