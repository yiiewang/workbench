# ai_sessions 双轨校验与 web Provider（P1-S5-3）详细设计 V2 独立设计复审报告（第 2 轮）

## 首屏摘要（面向人）

- **一句话结论**：**FAIL**。V2 已关闭第 1 轮的 `B-01`（`VerifyRun` 改用 `exec.RunID` 并校验 owner/`ok`/`DBSessionID`/`status`）、`B-02` 的主体（新增 `RawSessionMessage`/`NormalizeSessionRows`/`DerivedEvent`/`NormalizeDerived`/`normalizeArgs`，先过滤 `tool` 再折叠 assistant，T1 可针对规范化函数测试）和 `B-03`（新增显式 `sessionRows` 参数并拒绝 nil/空，声明多轮自动切窗不在本切片）；`web/mcp` 的错误/只读/接线细节也基本补齐。但发现 **1 项新的 BLOCKING（B-04）**：设计仍声称调用方通过 `GetAISession` 取得会话行，而 `GetAISession.Messages` 是 `readSessionMessages` 将 `extras` **扁平化**后的 JSON 数组（`internal/db/ai_sessions.go:105-145,202-222`），并不存在 `RawSessionMessage.Extras` 字段；`NormalizeSessionRows` 只解析 `Extras.toolCalls`，且 `NormalizeSessionRows` 对 malformed extras 无错误/忽略规则，导致按设计取数路径调用时丢失 `toolCalls` 或无法定义 T2 malformed extras 的预期结果。另有 N-01~N-05（空 assistant 行/时序/边界、`NormalizeSessionRows` 无 error、`web` ListTools 实时性/测试缺口、`§2:50`/`§1.1:27` 旧文、源码引用与 Manifest 版本）。当前不可进入实施授权。
- **当前状态**：`DEL-193` 第 2 轮独立设计复审完成（仅静态只读核对；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；`DEL-191` V2 待修订为 V3。
- **用户需要做什么**：要求 Designer 修订 V3 关闭 B-04（明确 `AISession.Messages` 扁平 JSON → `[]RawSessionMessage` 的解析/转换契约，或调整 `RawSessionMessage` 直接包含扁平字段/新增规范化入口；明确 malformed extras 的处理与 `NormalizeSessionRows` 错误语义），清理 N-01~N-05，随后再审。
- **关键要点**：
  1. **B-01 已关闭**：`§3.2:113-115` 步骤 1 取 `exec`；步骤 2 校验 `exec.OrgID==orgID && exec.UserID==userID`、`exec.RunID!=""`；步骤 3 `GetAIRun(ctx, orgID, userID, exec.RunID)` 检查 `ok`/`DBSessionID!=0`/`exec.Status=="done"`；与 `events.Execution` 字段（`events.go:60-69`）、`GetAIRun(ctx,orgID,userID,id string)`（`ai_runs.go:48-59`）、`aichat.go:92-94` `RunID: run.id` 对齐。
  2. **B-02 主体已关闭，B-04 残留（BLOCKING）**：`§3.1:63-99` 定义 `RawSessionMessage`（`Extras json.RawMessage`）、`Message`、`DerivedEvent`、`NormalizeSessionRows`、`NormalizeDerived`（先过滤 `tool` 再折叠连续 assistant，`normalizeArgs` 处理 `sanitizeToolCalls`/原始 arguments 差异）、`CompareSessionRun`；`§3.1:102-105` 明确顺序/差异/仅 `status=="done"`；T1 `§5:153` 已针对规范化函数可执行。但 `§2:50` 仍说“`VerifyRun` 复用该读取（GetAISession）”，`§3.2:119` 又说 `GetAISession` 仅调用方取窗口；`GetAISession.Messages` 经 `readSessionMessages` 把 `extras` 平铺到每个消息对象顶层（`ai_sessions.go:105-145`），而 `RawSessionMessage` 依赖独立的 `Extras` 字段（`§3.1:63-68`），没有任何转换函数/格式定义；T2 手工构造 `RawSessionMessage` 才能工作，真实调用方按 `GetAISession` 路径会拿到扁平对象，直接解码后 `Extras` 为空、`NormalizeSessionRows` 丢失 toolCalls。`NormalizeSessionRows` 对 malformed extras 无错误/忽略规则，T2 声称覆盖 `malformed extras JSON` 但无可判定预期。
  3. **B-03 已关闭**：`§3.2:110` 签名新增 `sessionRows []sessionverify.RawSessionMessage`；`:116` `sessionRows == nil || len==0` 返回 `session verify: sessionRows window required`，不再隐式 `GetAISession` 全量；`:119` 明确调用方自行取窗口；`§3.1:105`/`:116` 如实声明仅支持 `status=="done"`、多轮自动切窗不在 S5-3A；T2 `§5:154` 覆盖 owner/RunID/ok/DBSessionID/status/window/disabled/malformed extras（malformed 预期见 B-04/N-01）。
  4. **N-01~N-05 部分处理、仍非阻断**：`web/mcp` 已明确 `MCP()==nil`/`s.cfg==nil`→`ErrWebUnavailable`、`ListTools` 失败 warn 跳过、大小写敏感启发式、`ReadOnlyHint||cfg.ReadOnly`、`Search`/`Fetch` 错误与 `capability_wiring` 细节（`§4.1:125-127`、`§4.2:140-142`）；但 `§4.2:140` 称“MCP 表启动期静态、无缓存需要”与实际 `httpMCPProvider.ListTools` 每次实时 `ListTools`（`capability_providers.go:272-293`）不符，T3 未列 `ListTools`/Call 网络错误与显式 `config.yaml` 变化；`§2:48`/`:51` 源码引用仍过期；本阶段 Manifest 行 `:12` 仍写 `Manifest Version：V2`（用户输入为 V3）。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-193` |
| Stage | `2026-12-28_web-session-verification` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-28 |
| 文档类型 | `DESIGN_REVIEW`（第 2 轮） |
| 审查对象 | `DEL-191` ai_sessions 双轨校验与 web Provider（P1-S5-3）详细设计 V2 |
| 前序审查 | `DEL-192` 第 1 轮设计审查（FAIL：B-01~B-03 + N-01~N-05） |
| 启动决策 | `DEL-190` / `DEC-20261228-013` |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer，未参与 P1-S5-3 设计或实施；仅依据只读设计/治理文档、现状源码与只读命令独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或实施授权。 |
| 本轮结论 | **FAIL**（1 项 BLOCKING：B-04；B-01/B-03 已关闭，B-02 主体关闭；N-01~N-05 NON-BLOCKING） |

---

## 审查对象版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-28_web-session-verification/MANIFEST.md` | 内容含 `DEL-191` V2、`DEL-192` VERIFIED、`DEL-193` NOT_CREATED；`:12` 仍 `Manifest Version：V2`（输入称 V3，N-05） |
| 详细设计（受审） | `/data/workspace/workbench/.project-execution/stages/2026-12-28_web-session-verification/design/DESIGN_WEB_SESSION_VERIFICATION.md` | `DEL-191` V2（170 行） |
| 第 1 轮审查 | `.../review-reports/DESIGN_REVIEW_WEB_SESSION_VERIFICATION.md` | `DEL-192` V1 |
| 启动决策 | `.../decisions/DECISION_RECORD_WEB_SESSION_DESIGN_SCOPE.md` | `DEL-190` / `DEC-20261228-013` |
| 基线 | `.project-execution/stages/2026-12-28_streaming-runtime/baseline/BASELINE_STREAMING_RUNTIME_V1.md` | `BASELINE-STREAMING-RUNTIME-V1`（FROZEN） |
| 源码基线 | git `HEAD` = `d1cbe01`；工作区仅治理/本阶段文档变更，源码未改 | 只读 |
| 重点核对源码 | `internal/db/{ai_sessions.go,ai_runs.go}`、`internal/events/{events.go,derive.go}`、`internal/capability/capability.go`、`internal/server/{capability_wiring.go,capability_providers.go,aitool_alias.go,tool_registry.go,aichat.go,ai.go}`、`internal/config/config.go`、`config.yaml`、`frontend/src/composables/useAIChat.ts`、相关测试 | 只读 |

---

## 方法与限制

1. **静态只读核对**：对照 V2 `§1~§7`、第 1 轮报告、当前 DB/events/capability/server/前端持久化源码逐项核对 B-01~B-03 和 N-01~N-05。
2. **只读命令**：`git status --short --untracked-files=all`、`git rev-parse --short HEAD`、`ls`、`sed`、`grep`；未运行测试/构建（设计未实施，无实现可验证），未修改任何文件。
3. **限制**：设计尚未实施；结论针对 V2 文本的可实现性、行为/权限兼容与验收可验证性；不验证未来运行结果。

---

## B-01~B-03 关闭核对

### B-01 — `VerifyRun` 关联键、owner、`ok`/`RunID`/`DBSessionID`/`status` 校验：**已关闭**

| 检查点 | 结论 | 证据/说明 |
|---|---|---|
| 使用 `exec.RunID` 查询 `GetAIRun` | **已满足** | V2 `§3.2:114-115`：`exec.RunID == ""` 返回错误；`run, ok, err := s.db.GetAIRun(ctx, orgID, userID, exec.RunID)`；与 `GetAIRun(ctx,orgID,userID,id string)`（`internal/db/ai_runs.go:48-59`）及 `executions.run_id = ai_runs.id`（`internal/server/aichat.go:92-94` 设置 `RunID: run.id`；`events.Execution.RunID` `events.go:60-69`）一致。第 1 轮错误使用 `executionID` 已修正。 |
| execution owner 校验 | **已满足** | `§3.2:114` 显式 `exec.OrgID == orgID && exec.UserID == userID` 否则 `session verify: execution owner mismatch`；补齐 `GetExecution`/`Messages` 无 owner 过滤（`events/events.go:176-199`）的风险。 |
| `exec.RunID` 非空 / `GetAIRun` `ok` / `DBSessionID` / `status` | **已满足** | `§3.2:115`：`exec.RunID==""` 错误；`!ok` → `session verify: ai run not found`；`run.DBSessionID==0` → `session verify: run has no db_session_id`；`exec.Status != "done"` → `session verify: execution not done`；T2 `§5:154` 覆盖 owner/RunID/ok/DBSessionID/status。 |
| events disabled/不存在 | **已满足（基本）** | `§3.2:113` `s.execEvents == nil` 或 disabled → `events.ErrDisabled`；`GetExecution`/`Messages` 方法对 nil/disabled 返回 `ErrDisabled`（`events/events.go:176-199`）；T2 `§5:154` 覆盖 `events disabled`。 |

**B-01 结论：关闭。**

### B-02 — 规范化函数/顺序/`normalizeArgs`/比较规则/T1：**主体已关闭；输入 shape/malformed 残留见 B-04**

| 检查点 | 结论 | 证据/说明 |
|---|---|---|
| 可测试的规范化 DTO 与函数 | **已满足** | `§3.1:60-99` 定义 `RawSessionMessage`、`Message`、`DerivedEvent`、`DiffItem/Diff`、`NormalizeSessionRows`、`NormalizeDerived`（含 `normalizeArgs`）、`CompareSessionRun`；`T1 §5:153` 改为分别测试 `NormalizeSessionRows`/`NormalizeDerived`/`CompareSessionRun`，不再要求 `CompareSessionRun` 直接处理 raw extras/折叠；`internal/sessionverify` 零内部依赖（仅标准库），可执行。 |
| 先过滤 tool 再折叠 assistant | **已满足** | `§3.1:95-96,102` 明确 `NormalizeDerived` 先丢弃 `role=="tool"` 再折叠连续 assistant；对应实际事件流 `[user, assistant(toolCalls), tool, assistant(final)]`（`aichat.go:506-516,540-543,119-123`；`events/derive.go:25-66`）可折叠为 `[user, assistant]`，与前端单条 assistant 一致。 |
| `normalizeArgs` 处理 `sanitizeToolCalls` vs 原始 arguments | **已满足（规则）** | `§3.1:103`：`json.Valid(strings.TrimSpace(s))` → `json.Compact`，否则 `"{}"`；同时用于 `NormalizeSessionRows`/`NormalizeDerived`（`:102`）。与事件侧 `sanitizeToolCalls` 将非法 JSON 置 `"{}"`（`aichat.go:507-513`、`ai.go:727-735`）和前端原始 arguments 的差异对齐；合法 JSON 仅做紧凑空白归一。 |
| 比较字段/空 assistant/失败边界 | **部分满足（N-01/B-04）** | `§3.1:104` 仅比较 role/content/toolCalls，空 assistant 在 `NormalizeDerived` 丢弃、失败/非 done 返回 `session verify: execution not done`（`:105`）。但 `NormalizeSessionRows` 未明确空 assistant 是否也丢弃（前端可能在流式初期/异常时保存空 assistant，见 `useAIChat.ts:638,670` 与 `persistSession` 异步 `:381-440`）；malformed extras 无错误或忽略规则（见 B-04）。 |
| **输入 shape 与真实调用路径** | **未满足（B-04，BLOCKING）** | `§2:50` 仍写 `VerifyRun 复用该读取`（`GetAISession`），`§3.2:119` 说 `GetAISession` 用于调用方取窗口；`GetAISession.Messages` 经 `readSessionMessages`（`internal/db/ai_sessions.go:105-145,202-222`）把 `extras` **平铺到对象顶层**（`toolCalls`/`steps` 与 `role/content/clientMsgId` 同级，没有 `extras` 字段），而 `RawSessionMessage` 在 `§3.1:63-68` 依赖 `Extras json.RawMessage`，`NormalizeSessionRows` 只解析 `Extras.toolCalls`（`§3.1:93-94,102`）。设计没有定义 `AISession.Messages`（扁平 JSON）→`[]RawSessionMessage` 的转换/解析函数；调用方按 `GetAISession` 路径传入时无法正确填充 `Extras.toolCalls`，会导致 toolCalls 丢失/误报；T2 直接手工构造 `RawSessionMessage` 无法覆盖该路径。`NormalizeSessionRows` 返回 `[]Message` 无 error，malformed extras 的设计预期（忽略为无 toolCalls 还是返回错误）未定义，T2 的 `malformed extras JSON` 无法判定。 |

**B-02 结论：规范化函数/顺序/normalizeArgs 主体已关闭；`GetAISession` 扁平 JSON 与 `RawSessionMessage.Extras` 的输入契约/ malformed extras 未闭合，作为 B-04（BLOCKING）单列。**

### B-03 — `VerifyRun` 显式窗口参数、拒绝 nil/空、多轮限制声明：**已关闭**

| 检查点 | 结论 | 证据/说明 |
|---|---|---|
| 显式 `sessionRows` 参数 | **已满足** | `§3.2:110` `VerifyRun(ctx, orgID, userID, executionID, sessionRows []sessionverify.RawSessionMessage) (Diff,error)`；T2 `§5:154` 显式传入单轮 rows；不再调用 `GetAISession` 做全量比较（`§3.2:119`）。 |
| nil/空拒绝 | **已满足** | `§3.2:116` `sessionRows == nil || len(sessionRows)==0` → `session verify: sessionRows window required`；T2 `§5:154` 覆盖 `sessionRows 空/缺失`。 |
| 多轮限制如实声明 | **已满足** | `§3.1:105`/`§3.2:116` 明确 S5-3A 仅单轮/显式窗口，多轮自动切窗不在范围；`§3.2:119` 调用方自行取窗口；T2 仅单轮，与声明一致。 |
| 旧文残留 | **N-02（非阻断）** | `§1.1:27` 仍写 `VerifyRun`“按 executions.run_id → ai_runs... → ai_sessions 关联后切片”，暗示内部切片；`§2:50` 仍写 `VerifyRun 复用该读取`，与 `§3.2:119` 相反；规范性 §3.2 已正确，需清理措辞。 |

**B-03 结论：关闭。**

---

## 新发现问题（及 N 项复核）

### B-04（BLOCKING，S5-3A）：`GetAISession.Messages` 扁平 JSON 与 `RawSessionMessage.Extras` 输入契约不一致，且 `NormalizeSessionRows` 无 malformed extras 语义

- **证据**：
  - 设计 `§2:50`：“`db.GetAISession` 返回 `AISession.Messages`（`readSessionMessages` 按 `id` 顺序拼回的 JSON 数组）… `VerifyRun` 复用该读取，不新增 DB 方法”；`§3.2:119`：“`GetAISession` 用于调用方自行取窗口”。
  - 源码 `readSessionMessages`（`internal/db/ai_sessions.go:105-145`）在每个 row 上先 `json.Unmarshal(extras, &obj)`，再 `obj["role"]=...; obj["content"]=...; obj["clientMsgId"]=...`，因此 `GetAISession.Messages` 元素顶层是 `role/content/clientMsgId/toolCalls/steps/...`，**没有嵌套 `extras` 字段**；`AISessionMessage` 的 `Extras json.RawMessage`（`ai_sessions.go:33-41`）只是 DB 行结构，当前没有任何导出方法返回 `[]AISessionMessage`（`GetAISession` 只返回扁平 `Messages`）。
  - 设计 `§3.1:63-68` `RawSessionMessage{ClientMsgID,Role,Content,Extras json.RawMessage}`，`§3.1:93-94,102` `NormalizeSessionRows` 只从 `Extras` 解析 `toolCalls`；若调用方按设计“GetAISession 取窗口”后直接把消息 JSON 解为 `RawSessionMessage`，`Extras` 为空，`toolCalls` 全部丢失（或前端 toolCalls 保留在顶层未被读取），`VerifyRun` 对工具会话会产生 content/count/toolCalls 误报；设计没有定义扁平 JSON → `RawSessionMessage.Extras` 的转换函数（或要求 `RawSessionMessage` 直接含顶层 `ToolCalls` 字段）。
  - `NormalizeSessionRows(rows []RawSessionMessage) []Message` 无 error 返回；`T2 §5:154` 要求覆盖 `malformed extras JSON`，但设计未规定 malformed `Extras` 是忽略（toolCalls=nil）还是报错，也没有校验入口（`VerifyRun` 只检查 `sessionRows` 非空），该断言无可判定预期。
- **影响**：S5-3A 的真实调用路径（`GetAISession` → 窗口 → `VerifyRun`）无法按 `RawSessionMessage` 契约工作；工具调用会话校验必然失真；T2 的 malformed extras/前端实际 shape 断言不可执行，验收不成立。
- **建议**：二选一并写清：(a) 调整 `RawSessionMessage` 为直接承载 `GetAISession.Messages` 的扁平字段（如 `ToolCalls json.RawMessage`/`Extras` 映射），并在 `session_verify.go` 提供 `ParseSessionMessages(raw json.RawMessage) ([]RawSessionMessage, error)` 明确扁平 → DTO 解析；或 (b) 增加新 DB 读取/调用方必须提供 DB 行级 `[]AISessionMessage`，并说明为何不违反 `§5:149` 不改 `internal/db/**`；同时明确 malformed extras 的返回规则（建议 `NormalizeSessionRows` 返回 `([]Message,error)` 或文档定义忽略策略并在 T1/T2 断言）；补真实 `GetAISession` JSON 夹具测试。

### N-01（NON-BLOCKING，S5-3A/边界）：空 assistant 行归一不对称、前端异步/失败运行边界

- **证据**：`§3.1:104` 只写空 assistant 行在 `NormalizeDerived` 中丢弃，未说 `NormalizeSessionRows` 是否也丢弃；前端 `useAIChat.ts:638,670` 会先 push 空 assistant 占位，`persistSession/throttledPersist`（`:381-440`）异步保存；若窗口内包含空 assistant 行，会话侧保留而派生侧丢弃会产生 count 差异。`§3.1:105` 仅限制 `status=="done"`；成功 execution 但前端保存失败/中断占位（`useAIChat.ts:932-979`）的差异预期未列。`NormalizeSessionRows` 对 malformed extras 的处理见 B-04。
- **建议**：统一两侧空 assistant 行的丢弃规则（或明确会话侧也应在窗口传入前过滤），并在 T1/T2 定义前端异步/空行/malformed extras/失败运行的预期；仅作为诊断边界说明，不阻断当前方向（B-04 修复时一并处理）。

### N-02（NON-BLOCKING，文档矛盾）：V2 残留 `VerifyRun` 内部切片/复用 `GetAISession` 的旧文

- **证据**：`§1.1:27` 写 `VerifyRun` “按 executions.run_id → ai_runs... → ai_sessions 关联后切片”，`§2:50` 写“`VerifyRun` 复用该读取”，与 `§3.2:116,119` “调用方显式传入 sessionRows/调用方自行取窗口”及 `§3.2:110` 新签名矛盾；建议清理为 B-03 的新语义。

### N-03（NON-BLOCKING，S5-3B）：`web/mcp` 实时 ListTools 假设与错误/测试细节

- **证据**：`§4.2:140` 称“每请求重新发现（MCP 表启动期静态、无缓存需要）”，但 `httpMCPProvider.ListTools` 实际每次调用 `entry.client.ListTools(ctx)`（`internal/server/capability_providers.go:272-293`），并非启动期静态表；每请求遍历所有 server 并可能重复网络调用，MCP server 不可达时虽按 `:140` `slog.Warn` 跳过，但设计未明确 `ListTools` 全部失败/`Call` 错误的最终错误是否统一为 `ErrWebUnavailable` 或透传；`§4.2:141` `topK` 字段是否符合各 MCP schema 未说明；T3 `§5:155` 未列 `Call` 错误与多个 server 失败的精确断言。其余 `ErrWebUnavailable`、`ReadOnlyHint||cfg.ReadOnly`、大小写敏感 `search`/`fetch`、空 query/url、`calls` 透传已明确（`§4.2:140-142`）。
- **建议**：更正“MCP 表启动期静态”的假设或增加缓存/超时说明；明确 `ListTools` 失败全部无候选时的返回、`Call` 错误是否保留底层 error、`topK` 兼容策略，并在 T3 增补断言。

### N-04（NON-BLOCKING，S5-3B/config）：配置/装配测试已补但细节仍需实现核验

- **证据**：`§4.1:125-126` 已明确 `CapabilitiesConfig.Web`、`Resolved` 空、`mergeConfig`、`defaultCapabilityProviders` 不设默认、`resolveCapabilityNames`、`supportedProvider`、`order`、非法值、`capabilities()` 懒构建返回空 Registry；T3 `§5:155` 已列 `mergeConfig`/懒构建/fake MCP/无候选/别名回归。仍需实施时确认 `buildCapabilityRegistry` 现有 `order`/`names` 结构改造不会破坏 5 个既有能力的默认装配（`capability_wiring.go:10-75`）及 `config.yaml` 注释不改变配置解析；不阻断设计。

### N-05（NON-BLOCKING，引用/治理）：源码引用与 Manifest 版本过期

- **证据**：`§2:48` 引用 `aichat.go:81` 实际 `RunID` 在 `internal/server/aichat.go:92-94`；`§2:51` 引用 `aitool_alias.go:213-216`，该文件当前 83 行（实际 `expandToolAliases` `:22-68`）；本阶段 `MANIFEST.md:12` 仍 `Manifest Version：V2`（输入为 V3）；`§2:50` 引用 `ai_sessions.go:202-222` 已修正，但 `readSessionMessages` 实际在 `:105-145`（B-04 证据）。建议 V3 同步引用/版本号。

---

## 结论与是否可进入实施

- **整体结论**：**FAIL**。
  - **B-01 已关闭**：`VerifyRun` 使用 `exec.RunID` 查询 `GetAIRun`，校验 `exec.OrgID/UserID`、`exec.RunID`、`ok`、`DBSessionID`、`status=="done"`。
  - **B-02 主体已关闭**：规范化 DTO/函数、先过滤 `tool` 再折叠 assistant、`normalizeArgs`、T1 可执行；但 **B-04（新 BLOCKING）** 输入 shape/ malformed extras 未闭合。
  - **B-04（BLOCKING）**：`GetAISession.Messages` 扁平 JSON 与 `RawSessionMessage.Extras` 契约不一致；`NormalizeSessionRows` 只读 `Extras.toolCalls` 且无 malformed extras 错误/忽略规则，按设计调用路径会丢 toolCalls，T2 malformed extras 无预期。
  - **B-03 已关闭**：显式 `sessionRows` 参数、nil/空拒绝、单轮/多轮限制声明、T2 覆盖方向明确；N-02 旧文需清理。
  - N-01~N-05 均 NON-BLOCKING。
- **是否可进入实施**：**否（当前不可进入实施授权）**。需 Designer 修订 V3 关闭 B-04（明确 `GetAISession` 扁平 JSON → `RawSessionMessage` 转换/字段契约及 malformed extras 语义，补 T1/T2 真实夹具），清理 N-01~N-05（尤其 `§2:50`/`§1.1:27` 旧文、`web` ListTools 实时性、引用/Manifest 版本），再提交第 3 轮独立设计复审；S5-3A/B 分别授权、分别验收。**本审查结论不代表用户批准、验收或实施/提交授权**。
- **声明**：本次仅静态审查与只读命令（`git status`/`git rev-parse`/`ls`/`sed`/`grep`；设计未实施，无测试/构建可运行），未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件 `DESIGN_REVIEW_WEB_SESSION_VERIFICATION_ROUND2.md`（`DEL-193`）。
