# ai_sessions 双轨校验与 web Provider（P1-S5-3）详细设计 V1 独立设计审查报告

## 首屏摘要（面向人）

- **一句话结论**：**FAIL**。设计 V1 的总体切片（S5-3A 只读诊断、S5-3B opt-in `web/mcp` Provider）方向可理解，且 `web/mcp` 主要契约基本落在现有 `capability.MCP`/`Web`/config 能力之内；但发现 **3 项 BLOCKING**：**B-01** `VerifyRun` 用 `executionID` 调用 `GetAIRun`（该函数第三参是 `ai_runs.id`，必须使用 `exec.RunID`），且未检查 `GetAIRun` 的 `ok`、未校验 `exec.OrgID/UserID` 归属（`GetExecution`/`Messages` 不按 owner 过滤）；**B-02** `CompareSessionRun(session, derived []SessionMessage)` 只接收已规范化 DTO，但 T1 要求其测试“展示态 extras 忽略/连续 assistant 折叠”，且设计未定义任何可测试的规范化函数/调用顺序；实际派生序列中 `assistant(toolCalls)` 与最终 `assistant` 之间夹着 `tool` 行、事件 toolCalls 使用 `sanitizeToolCalls` 而前端 SSE/会话保存原始 arguments，规范化与比较规则会导致不可判定/误报；**B-03** `VerifyRun` 没有 `sessionRows`/窗口参数却声称“取窗口数据/显式窗口诊断”，默认用 `GetAISession` 全量消息与单 execution 派生消息比较，在多轮会话必然误报，T2 只覆盖单轮。另有 N-01~N-05（`web` provider 错误/可用性/启发式细节、config wiring、诊断时序/失败运行、测试覆盖、源码引用与 Manifest 文案）。当前不可进入实施授权。
- **当前状态**：`DEL-192` 独立设计审查完成（仅静态只读核对；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；`DEL-191` V1 待修订。
- **需要你做什么**：要求 Designer 修订 V2：修正 `VerifyRun` 的 `exec.RunID`/`ok`/owner 校验；定义并测试可执行的规范化函数（或将 raw 规范化纳入 `CompareSessionRun` 契约），明确 tool 行过滤/assistant 折叠顺序、arguments 规范化边界与前端会话 shape；明确多轮窗口（增加 `sessionRows`/window 参数或明确拒绝/告警多轮并同步 T2）；补齐 `web` provider 错误/发现契约与测试，再提交复审。
- **关键要点**：
  1. **B-01（BLOCKING，S5-3A）**：设计 `§3.2:96-99` 步骤 1 取 `exec := s.execEvents.GetExecution(ctx, executionID)`，步骤 2 却写 `s.db.GetAIRun(ctx, orgID, userID, executionID)`；源码 `GetAIRun(ctx, orgID, userID, id string)`（`internal/db/ai_runs.go:48-59`）按 `ai_runs.id` 查询，`executions.run_id` 才是 `run.id`（`internal/server/aichat.go:92-94` 设置 `RunID: run.id`；`events.Execution.RunID` 在 `events.go:60-69`），字面实现永远找不到真实 run；且未检查 `GetAIRun` 的 `ok`、未校验 `exec.RunID != ""`/`exec.OrgID==orgID && exec.UserID==userID`；`GetExecution`/`Messages` 本身不按 owner 过滤（`events/events.go:176-199`）。
  2. **B-02（BLOCKING，S5-3A）**：`§3.1:81` `CompareSessionRun(session, derived []SessionMessage) Diff` 只比较已规范化 DTO（`§3.1:84` 明说“规范化规则（server 适配层完成，Compare 只比较规范化结果）”），但 `§5:138` T1 要求 `CompareSessionRun` 断言“展示态 extras 忽略、连续 assistant 折叠”，`SessionMessage` 没有 raw extras/JSON 字段，设计也没有给出规范化入口函数/签名，T1 不可执行。另按实际事件：`handleAIChat` 成功时 defer 发最终 `assistant.message`（`aichat.go:119-123`），工具轮发中间 `assistant.message`（`aichat.go:506-516`）与 `tool.result`（`:540-543`），`DeriveMessages` 输出 `[user, assistant(toolCalls), tool, assistant(final)]`（`events/derive.go:25-66`）；若“连续 assistant 合并”在丢弃 `tool` 前判断则不会合并（每一条工具会话必误报）；并且事件侧 `assistant.message.toolCalls` 用 `sanitizeToolCalls` 将非法 arguments 替换为 `{}`（`aichat.go:507-513`、`ai.go:727-735`），而前端 `tool_call` SSE 用原始 `res.ToolCalls`（`aichat.go:518-519`）并由 `useAIChat` 保存原始 arguments（`frontend/src/composables/useAIChat.ts:886-895,381-440`），精确比较 `arguments` 会对模型截断/非法 JSON 的参数产生误报；前端失败/中断消息还有 `error`/`（生成失败）` 占位（`useAIChat.ts:932-979`），与后端失败仅发 `assistant.attempt`（`aichat.go:125`）未定义预期差异。
  3. **B-03（BLOCKING，S5-3A）**：`§1.1:26` 宣称 `VerifyRun` “取窗口数据”，`§3.1:88` 说“调用方提供 `sessionRows`（或由诊断器取 GetAISession 的全部行并在测试中传入窗口）”，`§3.2:104` 说“提供纯函数与单轮/显式窗口诊断”；但 `§3.2:93` 签名只有 `(ctx, orgID, userID, executionID)`，步骤 3（`:98`）直接调用 `GetAISession` 全量消息，没有任何 `sessionRows`/窗口参数或窗口切分逻辑。结果：`VerifyRun` 对多轮会话一定把整段历史与当前 execution 的派生消息对比产生误报；多轮限制虽在 `:104` 如实声明，但“显式窗口诊断”在 API 上并不存在，T2 只测单轮（`:139`），无法验收多轮行为。需要增加 `sessionRows`/窗口参数或明确检测多轮并返回可预期错误/跳过，同时把“取窗口数据”改为真实可调用契约。
  4. **N-01（NON-BLOCKING，S5-3B）**：`§4.2:126` 仍有未决文字“`query` 空白返回 `ErrInvalidPayload`? 使用 `errors.New("web search query is required")`”，而 `capability` 当前没有 `ErrInvalidPayload` 哨兵；`§4.2:125` 未定义 `s.capabilities().MCP()==nil`、某个 server `ListTools` 出错时是跳过继续还是直接失败（`httpMCPProvider.ListTools` 对未知/不可达 server 返回 error，`capability_providers.go:263-301`）；候选启发式用小写 `strings.Contains(strings.ToLower(t.Name),"search")`，与现有 `normalizeTool` 的大小写敏感 `strings.Contains(tool.Name,"search")`（`tool_registry.go:122-124`）不完全相同；每请求重新 `ListTools` 且无缓存。建议明确错误类型/并发/错误跳过与启发式一致性。
  5. **N-02（NON-BLOCKING，S5-3B/config）**：`§4.1:110-111` 新增 `CapabilitiesConfig.Web`/`buildCapabilityRegistry` 注册并声称 `capabilities()` 懒构建遵守，但未说明 `defaultCapabilityProviders`/`resolveCapabilityNames`/`supportedProvider`（当前均无 `Web`，`capability_wiring.go:10-50`）如何调整、`buildCapabilityRegistry` 的 order/校验顺序、`s.cfg==nil` 与 invalid Web 在 `capabilities()` 里的错误吞并行为；T3 未列 `mergeConfig`、懒构建、无 `MCP` provider 等断言。现有 `capability.Web` 接口与 `WebResult`/`WebFetchResult`、`MCPServerConfig.ReadOnly`、`MCPTool.Annotations.ReadOnlyHint` 均存在（`capability.go:220-245`、`config.go:286-295`），Provider 主体可实现，但需明确上述细节。
  6. **N-03（NON-BLOCKING，S5-3A/测试）**：`§2:46` 对前端形态的描述基本正确（`ChatMessage` 只有 system/user/assistant，工具结果为 `extras.toolCalls`，不落 `role=tool`），但 `CompareSessionRun` 规范化、前端异步 `persistSession`/节流保存时序（`useAIChat.ts:381-440`）与 `VerifyRun` 的调用时机未定义；失败/aborted 运行、空 assistant、regenerate/truncate（`ai_sessions.go:225-238`）下的预期 Diff 未定义；T2 只成功单轮、无 owner/跨租户、无多轮、无失败/时序断言。
  7. **N-04（NON-BLOCKING，文档引用）**：设计 `§2:47` 引用 `aichat.go:81` 实际执行 RunID 写入在 `aichat.go:92-94`；`§2:49` 引用 `ai_sessions.go:102-145` 实际 `GetAISession` 在 `:202-222`；`§2:50` 引用 `aitool_alias.go:213-216`，该文件仅 83 行（实际别名展开 `:22-68`）；`MANIFEST.md:5` 仍称“当前仅登记，未设计”，与 `:6` 已提交 `DEL-191` 矛盾；决策记录 `:6` 说 `DEL-190` 待审查（设计交付物为 `DEL-191`）。建议同步文档引用与治理文案（不阻断技术实现）。
  8. **N-05（NON-BLOCKING，`web` 消费边界）**：S5-3B 明确 Provider 仅通过 `s.capabilities().Web()` 供后续消费者使用，不改 `expandToolAliases`/`toolCatalog`/`NeedApproval`，与 `web_search` 别名无变化（`aitool_alias.go:22-68`、`tool_registry.go:115-124`）；这是合理的切片边界，但需在验收文档中明确“无生产消费者、仅 Provider/测试”，避免被误认为 `web_search` 已切到 `Web`。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-192` |
| Stage | `2026-12-28_web-session-verification` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-28 |
| 文档类型 | `DESIGN_REVIEW` |
| 审查对象 | `DEL-191` ai_sessions 双轨校验与 web Provider（P1-S5-3）详细设计 V1 |
| 前序决策 | `DEL-190` / `DEC-20261228-013` |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer，未参与 P1-S5-3 设计或实施；仅依据只读设计/治理文档、现状源码与只读命令独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或实施授权。 |
| 本轮结论 | **FAIL**（3 项 BLOCKING：B-01、B-02、B-03；N-01~N-05 为 NON-BLOCKING） |

---

## 审查对象版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-28_web-session-verification/MANIFEST.md` | V2（`DEL-190` ACCEPTED；`DEL-191` V1 SUBMITTED；`DEL-192` 未登记；`:5` 仍称仅登记/未设计，N-04） |
| 详细设计（受审） | `/data/workspace/workbench/.project-execution/stages/2026-12-28_web-session-verification/design/DESIGN_WEB_SESSION_VERIFICATION.md` | `DEL-191` V1（155 行） |
| 启动决策 | `.../decisions/DECISION_RECORD_WEB_SESSION_DESIGN_SCOPE.md` | `DEL-190` / `DEC-20261228-013` |
| 基线 | `.project-execution/stages/2026-12-28_streaming-runtime/baseline/BASELINE_STREAMING_RUNTIME_V1.md` | `BASELINE-STREAMING-RUNTIME-V1`（FROZEN） |
| 源码基线 | git `HEAD` = `d1cbe01`；仅本阶段治理文档未跟踪/修改，源码未改 | 只读 |
| 重点核对源码 | `internal/db/{ai_sessions.go,ai_runs.go}`、`internal/events/{events.go,derive.go}`、`internal/capability/capability.go`、`internal/server/{capability_wiring.go,capability_providers.go,aitool_alias.go,tool_registry.go,aichat.go,ai.go}`、`internal/config/config.go`、`config.yaml`、`frontend/src/api/ai.ts`、`frontend/src/composables/useAIChat.ts`、相关测试 | 只读 |

---

## 方法与限制

1. **静态只读核对**：逐项核对设计 `§1~§7` 与当前源码/前端消息 shape/DB API/事件派生；重点检查关联键、owner 隔离、规范化可判定性、`VerifyRun` 窗口与 `web/mcp` 契约。
2. **只读命令**：`git status --short --untracked-files=all`、`git rev-parse --short HEAD`、`ls`、`sed`、`grep`；未运行测试/构建（设计未实施，无实现可验证），未修改任何文件。
3. **限制**：设计尚未实施；结论针对 V1 文本的可实现性、行为/权限兼容与验收可验证性，不验证未来运行结果；前端行为依据 `useAIChat.ts` 当前持久化实现静态核对。

---

## 发现清单

### B-01（BLOCKING，S5-3A）：`VerifyRun` 用 `executionID` 查询 `GetAIRun`，并缺少 `ok`/owner 校验

- **证据**：
  - 设计 `§3.2:96-99`：
    ```
    1. exec, err := s.execEvents.GetExecution(ctx, executionID)
    2. run, ok, err := s.db.GetAIRun(ctx, orgID, userID, executionID)
    ...
    3. session, ok, err := s.db.GetAISession(ctx, orgID, userID, run.DBSessionID)
    ```
  - 现 `GetAIRun(ctx context.Context, orgID, userID int64, id string)` 按 `ai_runs.id = ?` 查询（`internal/db/ai_runs.go:48-59`）；`executions.run_id` 才是 `run.id`（`internal/server/aichat.go:92-94` 设置 `RunID: run.id`；`events.Execution.RunID` 见 `internal/events/events.go:60-69`），`executionID` 是 `executions.id`，不是 run id；设计 `§2:47` 也承认关联路径是 `executions.run_id → ai_runs.id`。按字面实现 `GetAIRun(..., executionID)` 对真实 chat execution 必然查不到 run（`ok=false`、`DBSessionID=0`），`VerifyRun` 恒失败。
  - 设计未检查 `GetAIRun` 的 `ok`（`:97` 只检查 `run.DBSessionID==0`，缺 run 时返回“run has no db_session_id”而非明确未找到）；未检查 `exec.RunID == ""`；未校验 `exec.OrgID == orgID && exec.UserID == userID`。
  - `GetExecution`/`Messages` 只接受 `executionID`，没有 org/user 过滤（`internal/events/events.go:176-199`）；`GetAIRun`/`GetAISession` 才有 `org_id/user_id` 条件（`ai_runs.go:49-56`、`ai_sessions.go:202-208`）。`VerifyRun` 是 `Server` 导出方法，若未来被内部调用，缺少 `exec` 归属校验会先读取/派生其他 execution 的事件。
  - T2（`§5:139`）只列 `DBSessionID==0`/execution 不存在；“真实 chat run + 会话行 + execution_events”若按正确 `RunID` 测试可暴露 B-01，但设计本身仍错误。
- **影响**：核心诊断入口 `VerifyRun` 无法关联真实 execution/run，功能不可实现或恒报错误；owner 校验缺口带来跨 tenant 诊断读取风险。
- **建议**：步骤 2 改为使用 `exec.RunID`（并先校验 `exec.OrgID == orgID && exec.UserID == userID`、`exec.RunID != ""`、`exec.Source == events.SourceChat`/`exec.Kind == events.ExecutionKindAgent` 或明确支持范围）；检查 `if !ok` 返回明确 `session verify: ai run not found`；补 T2 正/反例（真实 run id、run 不存在、execution 不属于 org/user、DBSessionID=0）。

### B-02（BLOCKING，S5-3A）：规范化职责与 `CompareSessionRun`/T1 契约不一致，实际事件/前端 shape 下比较不可判定且会误报

- **证据**：
  - `§3.1:81` 定义 `CompareSessionRun(session []SessionMessage, derived []SessionMessage) Diff`；`:84-87` 规定规范化（extras 解析、仅 user/assistant、丢弃 `tool`、连续 assistant 折叠、正文取最后非空、toolCalls 去重）在 **server 适配层**完成，Compare 只比较规范化结果。但 `§5:138` T1 要求“`CompareSessionRun` 纯函数：一致序列、正文差异、toolCalls 差异、顺序差异、长度差异、空序列、**展示态 extras 忽略、连续 assistant 折叠**”——`SessionMessage` 只有 `Role/Content/ToolCalls`，无法表达/测试 raw `extras` 或折叠连续 assistant；设计没有命名/定义任何规范化函数（如 `NormalizeSessionMessages`/`NormalizeDerived`）及其测试，T1 按当前 API 不可执行，规范化逻辑没有可验收落点。
  - 实际事件序列与“连续 assistant 合并”：成功 chat 的 `events.DeriveMessages` 输出依次为 `user` → 工具轮 `assistant`（`aichat.go:506-516` 发 `assistant.message`，带 `toolCalls`）→ `tool.result`（`:540-543`）→ 最终 `assistant`（`handleAIChat` defer `:119-123`），见 `events/derive.go:25-66` 的派生规则。设计 `:86` 写“连续 assistant 合并”但未明确是否**先过滤 `role=tool` 再合并**；若按原序列判断连续性，`assistant` 与最终 `assistant` 被 `tool` 隔开，不会合并，导致每个工具调用会话必然与前端单条 assistant（`ChatMessage` 只有一条 assistant，`useAIChat.ts`）产生 count/role diff。
  - `arguments` 来源不一致：事件 `assistant.message.toolCalls` 使用 `calls := sanitizeToolCalls(res.ToolCalls)`（`aichat.go:506-513`；`sanitizeToolCalls` 将非法/截断 JSON arguments 改为 `"{}"`，`ai.go:727-735`）；SSE `tool_call` 事件与前端 `onToolCall`/持久化使用原始 `res.ToolCalls`（`aichat.go:518-519`、`useAIChat.ts:886-895,381-440`）；设计 `:85-87` 要求会话/派生 `toolCalls` 的 id/name/arguments **精确相等**，未定义对非法参数/截断参数的归一化，会产生误报（前端 `ChatMessage` 确实无 `role=tool` 行，`api/ai.ts:115-151`）。
  - 前端 `useAIChat.ts` 还会在失败/中断时把占位文案（`（已停止）`/`（生成失败）` 等，`:932-979`）写入 assistant content；后端失败仅发 `assistant.attempt`（`aichat.go:125`）不发 `assistant.message`，设计未定义失败/中断/空 assistant 的预期 diff；`persistSession`/`throttledPersist`（`:381-440`）异步保存，与 execution 事件完成存在时序，设计未说明 `VerifyRun` 调用时机/等待。
- **影响**：T1 无法按设计 API 执行核心规范化断言；即使另写适配器，未定义过滤/折叠顺序与参数归一化会使工具会话/截断参数/失败会话大量误报，`CompareSessionRun` 的“OK/差异”结论不可判定。
- **建议**：在 `internal/sessionverify` 或 server 明确导出/命名 `NormalizeSessionMessages(raw json.RawMessage)`、`NormalizeDerivedMessages([]events.Message)`（或让 `CompareSessionRun` 接受 raw + 明确归一化逻辑），把 T1 的 extras/折叠断言移到对应规范化函数测试；明确“先过滤 `role=tool`/空 assistant，再将相邻 assistant 合并”的 pipeline 顺序；定义 arguments 归一化（如两端统一 `sanitizeToolCalls` 或忽略参数格式差异但比较 id/name/parse 后参数）与失败/中断 session 的预期处理；前端形态/时序规则写入设计。

### B-03（BLOCKING，S5-3A）：`VerifyRun` 没有窗口参数，多轮会话与“取窗口数据/显式窗口诊断”契约矛盾

- **证据**：
  - `§1.1:26` 称 `VerifyRun` “经 `executions.run_id → ai_runs.db_session_id → ai_sessions.messages` 取窗口数据”；`§3.1:88` 称“`VerifyRun` 只对比单次 execution 对应的增量窗口——调用方提供 `sessionRows`（或由诊断器取 `GetAISession` 的全部行并在测试中传入窗口）”；`§3.2:104` 称“S5-3A 提供纯函数与单轮/**显式窗口**诊断，多轮自动切窗留后续”。
  - 但 `§3.2:93` 的实际签名是 `VerifyRun(ctx, orgID, userID, executionID) (sessionverify.Diff, error)`，没有 `sessionRows`/窗口/消息切片参数；步骤 3（`:98`）直接 `s.db.GetAISession(..., run.DBSessionID)` 取整个会话的 `Messages`，步骤 5（`:100`）直接与该 execution 的派生消息比较；没有按 `ai_runs` 顺序切窗、没有拒绝多轮会话的逻辑。
  - `GetAISession` 返回 `ai_session_messages` 全量行（`ai_sessions.go:202-222`），同一 `db_session_id` 多轮 chat 共享会话行；`events.Service.Messages` 只返回当前 execution 的事件（`events.go:184-199`），因此多轮时两端长度/内容必然不同，`VerifyRun` 产生系统性误报。`§5:139` T2 仅建单轮 chat run + 会话行，不覆盖多轮/窗口。
- **影响**：`VerifyRun` 对真实多轮会话不可用且会输出虚假差异；设计虽在 `§3.2:104` 如实声明“多轮自动切窗留后续”，但 `§1.1:26`/`§3.1:88`/`§3.2:104` 的“取窗口数据/显式窗口诊断”没有对应 API 或实现步骤，验收/调用方无法使用显式窗口。
- **建议**：二选一并写清：(a) 为 `VerifyRun` 增加显式 `sessionRows`/窗口（如按 run 起点/消息 ID/消息区间）参数并在 server 实现切窗/调用方提供窗口；(b) 明确限定 S5-3A 的 `VerifyRun` 仅支持单轮会话，检测到多轮（如会话存在多个 user 回合/多个 run）时返回明确错误/跳过，不把“显式窗口诊断”写入目标；同时 T2 增加多轮/显式窗口/拒绝用例，修正 `§3.1:88` 与 `§3.2:93-104` 的一致性。

### N-01（NON-BLOCKING，S5-3B）：`webMCPProvider` 错误契约、可用性与候选启发式细节未闭合

- **证据**：
  - `§4.2:126` 原文含未决选择：“`query` 空白返回 `ErrInvalidPayload`? 使用 `errors.New("web search query is required")`”；当前 `capability` 没有 `ErrInvalidPayload` 哨兵（仅 `ErrWebUnavailable` 由本设计新增），需明确返回具体 error/是否新增 sentinel。`Fetch` 空 `url` 也只说“返回错误”，未定义类型/文案。
  - `§4.2:125` 未定义 `s.capabilities().MCP() == nil`、`MCP().ListTools` 返回错误（如某个配置 server 不可达，`capability_providers.go:263-301` `httpMCPProvider.ListTools` 会返回 error）或 `Call` 网络失败时的行为（跳过该 server 继续、返回 `ErrWebUnavailable` 还是原 error）；`s.cfg == nil` 只写空候选；每次 `Search`/`Fetch` 都重新 `ListTools`，未定义超时/缓存。
  - 候选启发式 `strings.Contains(strings.ToLower(t.Name), "search")`（`:125`）与现有 `normalizeTool` 的大小写敏感 `strings.Contains(tool.Name, "search")`（`tool_registry.go:122-124`）不完全一致；设计 `§2:50` 称“相同启发式”，实际行为可能不同（例如 `Search` 大写工具会被 `web` Provider 选中但 `web_search` 别名不展开）；`Fetch` 名称启发式也无对应现有规则。
- **影响**：错误分支/返回值与 `ErrWebUnavailable` 边界不稳定，测试无法给出精确定义；多 server 故障时 Search 可能整体失败；候选选择与 `web_search` 规则轻微分叉（opt-in 不改变现有别名，但后续消费者行为不一致）。
- **建议**：删除 `ErrInvalidPayload?` 问号并明确 invalid query/url 的错误类型/文案；定义 nil MCP、`ListTools` 单 server 失败是否继续、全部无候选统一 `ErrWebUnavailable`、`Call` 错误透传；明确候选大小写规则是否与 `tool_registry.normalizeTool` 对齐，并在 T3 增加多 server 失败/只读标志组合/空输入/Fetch 用例。

### N-02（NON-BLOCKING，S5-3B/config）：`capabilities.web` 接线与懒构建细节、无生产消费者边界

- **证据**：`§4.1:110-111` 增 `CapabilitiesConfig.Web`/`Resolved` 保空/`buildCapabilityRegistry` 注册并声明 `capabilities()` 懒构建路径遵守；但当前 `defaultCapabilityProviders`/`resolveCapabilityNames` 只处理 FS/LLM/MCP/Notify/Store（`capability_wiring.go:10-33`），`supportedProvider` 无 `Web`（`:35-50`），`buildCapabilityRegistry` 的 `order` 也不含 Web（`:60-75`）；设计未明确这些函数如何改动、Web 在 order 中的位置、`s.cfg==nil`/`s.caps` 已有（测试注入）时是否仍注册 web、非法 `capabilities.web` 在 `capabilities()` 中是否仍按现有 `capability.NewRegistry()` 空表返回。`§4.2:128` 明确 Provider 仅经 `s.capabilities().Web()` 供后续消费者使用，无生产消费者；T3（`§5:140`）未列 `mergeConfig`/懒构建/已有 `caps` 保留/`S5-3B` 无路由的断言。
- **影响**：配置/装配细节若不明确，可能出现 `capabilities()` 路径与 `buildCapabilityRegistry` 不一致，或测试注入 `s.caps` 时 `web` 被忽略；不影响 `web_search` 现有别名（设计不改 `expandToolAliases`/`toolCatalog`）。
- **建议**：明确 `capability_wiring.go` 的全部修改点（default/resolve/supported/order/register）、`buildCapabilityRegistry` 对 `s.cfg.Capabilities.Web` 的直接读取与校验、`capabilities()` 懒构建/已有 registry 的行为；文档/验收明确 S5-3B 仅 Provider+配置、无生产消费者、不改 `web_search` 别名；补 T3 配置/懒构建测试。

### N-03（NON-BLOCKING，S5-3A/测试）：`VerifyRun` 时序/失败运行/测试覆盖

- **证据**：T2（`§5:139`）仅覆盖单轮成功 + 篡改正文/toolCalls + `DBSessionID==0`/execution 不存在；未覆盖 `GetAIRun` 找不到 run、`exec.OrgID/UserID` 跨 owner、`events.Service` disabled/nil（`§3.2:96` 声称 `ErrDisabled`）、多轮/显式窗口、前端异步 `persistSession` 时序、失败/aborted 会话、malformed `session.Messages`/`extras` JSON；`CompareSessionRun` T1 的 extras/折叠断言如 B-02 不可执行。`VerifyRun` 的 `slog.Warn` 仅在 `!diff.OK()` 时写，但测试如何捕获/验证 warn 未说明。
- **影响**：设计无法证明只读诊断在异常/多轮/跨 owner 场景的正确性与无副作用；与 B-01~B-03 修复配合补齐测试；当前不单独阻断技术方向，但验收证据不足。
- **建议**：补 T2 上述错误/owner/disabled/失败/多轮/时序用例，明确 `slog.Warn` 断言方式；同步 T1 与规范化函数测试。

### N-04（NON-BLOCKING，文档/引用）：设计源码行号与 Manifest/决策文案过期

- **证据**：`§2:47` 引用 `aichat.go:81` 实际 `startExecution`/`RunID` 在 `internal/server/aichat.go:92-94`；`§2:49` 引用 `ai_sessions.go:102-145` 实际 `GetAISession` 在 `internal/db/ai_sessions.go:202-222`；`§2:50` 引用 `aitool_alias.go:213-216` 而该文件仅 83 行（实际 `expandToolAliases:22-68`）；本阶段 `MANIFEST.md:5` 仍称“当前仅登记，未设计”，与 `:6` 已提交 `DEL-191` 矛盾；启动决策 `:6` 写 `DEL-190` 待审查（设计为 `DEL-191`）。
- **建议**：修订 V2 时同步源码引用、Manifest/决策文案；不阻断设计核心。

---

## 结论与是否可进入实施

- **整体结论**：**FAIL**（3 项 BLOCKING：B-01、B-02、B-03；N-01~N-05 为 NON-BLOCKING）。
  - **B-01**：`VerifyRun` 用 `executionID` 调用 `GetAIRun`，与 `executions.run_id → ai_runs.id` 映射不符且恒查不到真实 run；缺 `ok`/`exec.RunID`/`exec.OrgID/UserID` 校验。
  - **B-02**：`CompareSessionRun` 只接收规范化 DTO，但 T1 期望其处理展示态 extras/连续 assistant 折叠且设计无可测试规范化函数；实际事件序列中 `tool` 行夹在 assistant 之间、事件 toolCalls 经 `sanitizeToolCalls` 而前端保存原始 arguments，精确对比会误报；失败/空/时序未定义。
  - **B-03**：`VerifyRun` 无窗口/sessionRows 参数却声称“取窗口数据/显式窗口诊断”；默认全量会话与单 execution 派生比较在多轮会话必然误报，T2 仅覆盖单轮。
- **是否可进入实施**：**否（当前不可进入实施授权）**。需 Designer 修订 V2 修复 B-01~B-03，明确规范化函数与多轮/失败/时序/owner 语义、补 `web` provider 错误/配置细节与测试，再提交第 2 轮独立设计复审；S5-3A/B 仍按切片单独授权、单独验收。**本审查结论不代表用户批准、验收或实施/提交授权**。
- **声明**：本次仅静态审查与只读命令（`git status`/`git rev-parse`/`ls`/`sed`/`grep`；设计未实施，无测试/构建可运行），未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件 `DESIGN_REVIEW_WEB_SESSION_VERIFICATION.md`（`DEL-192`）。
