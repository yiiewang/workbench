# STAGE12-1 独立设计审查报告（V3）

## 首屏摘要（面向人）

- **一句话结论**：**FAIL**。设计 V3 复用 `stage12-0` 的 `toolsForProfile("pet")`/`toolGrant` 方向正确，但存在 **7 项 BLOCKING**（权限授权绕过、普通聊天审批回归、`memories` 来源隔离被既有 upsert 破坏、宠物聊天双整理器竞争、与既有决策禁改未提交文件冲突、前端 `attention` 开关机制/文件清单不完整、路由焦点假设与隐私契约冲突），当前**不能进入用户批准，也不能授权实施**。
- **当前状态**：设计 V3、Discovery V3、测试计划 V3、Manifest V3 已读；本次仅做独立静态只读审查，未运行 Go/前端测试，未修改任何源码、测试、配置、被审查文档或既有报告。
- **需要你/设计方做什么**：
  1. 先解决 F-01~F-07 阻断项并产出修订版设计/测试计划（建议 V4），再进行独立复审；
  2. 处理 F-05 的范围冲突：既有未提交桌宠聊天文件（`PetLayer.vue`、`usePetChat.ts`、`AiChat.vue` 等）按 `DEL-047`/`DEL-048` 约定“不修改、不纳入本阶段”，但 V3 设计明确依赖并列出要修改它们；需用户重新决策/更新决策记录，或设计改为不触碰这些文件的方案；
  3. 审查结论不等于设计批准，也不等于实施授权；即使修复后，设计批准与实施授权仍需用户分别明确授予。
- **阻断项速览**：F-01 授权判定对 `NeedApproval=false` 的工具直接 Allow；F-02 `execChatTool` 清理 grant 后 `currentToolGrantFromIris` 返回零值 grant；F-03 `AddMemory` 冲突更新会改写既有记忆 `source`；F-04 宠物聊天同时触发既有 `asyncExtractMemories` 与新整理器；F-05 设计与既有未提交改动冻结记录冲突；F-06 `attention` 开关遗漏 `PetFeatureConsent.ts` 且撞既有键列表断言；F-07 `RouteObserver` 不提供动态 id 且现有资格判断放行 `/admin`。

> Deliverable ID：`DEL-078`
> Stage ID：`stage12-1` / Task ID：`TASK-001`
> 日期：2026-12-24
> 类型：`DESIGN_REVIEW`
> 审查对象版本：V3（设计包）
> 审查结论：**FAIL**
> 审查结论 ≠ 设计批准 ≠ 实施授权

## 元数据

| 字段 | 值 |
|---|---|
| Deliverable ID | `DEL-078` |
| Stage ID / Task ID | `stage12-1` / `TASK-001` |
| 日期 | 2026-12-24 |
| Artifact Type | `DESIGN_REVIEW` |
| Reviewer | 独立 Reviewer（未参与 `stage12-1` 设计、实施、前序决策或文档修订） |
| 审查方式 | 只读静态审查（文档 + 真实代码/配置核对）；未运行测试/构建 |
| 输出文件 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/review-reports/STAGE12-1_DESIGN_REVIEW_PET_INBOX_REACTION_V3.md` |
| 报告版本 | V1 |
| 当前门禁状态 | 设计未批准、实施未授权、测试未执行；本报告不改变任何批准/授权状态 |

**Reviewer 独立性声明**：本人未参与 `stage12-1` 的设计、实施、测试设计、前序决策或文档修订；本报告仅依据仓库内只读文档与当前工作区代码完成。除本报告文件（及其必需目录）外，未写入或修改任何源码、测试、配置、被审查文档或既有报告；未执行会改变仓库或运行状态的命令。审查结论不构成对设计或实施的批准/授权。

## 审查对象版本与路径

| 对象 | Deliverable | 版本 | 路径 |
|---|---|---|---|
| Manifest | — | V3 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/MANIFEST.md` |
| Discovery | `DEL-048` | V3 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/discovery/STAGE12-1_DISCOVERY_PET_INBOX_REACTION.md` |
| Design | `DEL-049` | V3 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/design/STAGE12-1_DESIGN_PET_INBOX_REACTION.md` |
| Test Plan | `DEL-050` | V3 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/test-plans/STAGE12-1_TEST_PLAN_PET_INBOX_REACTION.md` |
| 决策记录（范围） | `DEL-047` | V1 / `DEC-20261224-013` | `.project-execution/stages/2026-12-24_pet-inbox-reaction/decisions/STAGE12-1_DECISION_RECORD_PET_INBOX_REACTION_SCOPE.md` |
| 决策记录（范围扩展） | `DEL-051` | V1 / `DEC-20261224-014` | `.project-execution/stages/2026-12-24_pet-inbox-reaction/decisions/STAGE12-1_DECISION_RECORD_PET_INBOX_REACTION_SCOPE_EXPANSION.md` |
| 代码基线 | — | HEAD `3f6fc63` + 工作区既有未提交改动（只读核对） | `/data/workspace/workbench` |

### 只读核对的关键代码范围

- 后端：`internal/server/tool_registry.go`、`aijob_agent.go`、`pipeline.go`、`aichat.go`、`ai.go`、`aimemory.go`、`aimemory_extract.go`、`aipet.go`、`aipet_ratelimit.go`、`aitools.go`、`audit.go`、`routes.go`、`server.go`、`internal/db/memories.go`、`internal/db/migrations/000021_memories.up.sql`、`internal/pipeline/pipeline.go`、`internal/config/config.go`、`config.yaml`
- 前端：`frontend/src/composables/usePetChat.ts`、`frontend/src/api/ai.ts`、`frontend/src/components/pet/PetLayer.vue`、`frontend/src/components/ai/AiChat.vue`、`frontend/src/living-pet/runtime/FeatureFlags.ts`、`frontend/src/living-pet/runtime/PetFeatureConsent.ts`、`frontend/src/living-pet/runtime/PetRuntimeHost.ts`、`frontend/src/living-pet/awareness/RouteObserver.ts`、`frontend/src/living-pet/awareness/routeEligibility.ts`、`frontend/src/platform/events/types.ts`、`frontend/src/router/index.ts`、既有前端契约测试
- 治理文档：本阶段 Manifest/Discovery/Design/Test Plan/决策记录；引用历史阶段 `STAGE9_2` 约定仅作冲突对照，不修改其文件。

## 方法与限制

### 方法

1. **文档一致性核对**：逐项对照用户需求“被动系统推送 + 主动感知 + 工作记忆/长期记忆 + 融合 + 气泡反馈”，检查 Manifest、Discovery、Design、Test Plan、两份 Decision Record 之间的范围、接口、配置、验收与文件清单是否一致。
2. **真实代码冲突核对**：只读检查 `stage12-0` 已落地实现，重点核对：
   - `toolsForProfile("pet")` 的精确返回与 `pet` 过滤语义；
   - `aiChatAgentWith`/`agentOptions.Grant`/`scheduledAgentTools`/`RunContext.JobID` 的真实签名与行为；
   - `prepareAIChat`/`buildAIChatPayload`/`handleAIChat`/`runToolWithApproval`/`execChatTool` 的现状及 `Pet` 模式改动的可行性与回归风险；
   - `memories` 表/DB 方法、`aimemory_extract` 现有自动抽取、`aipet` 限流与审计排除风格；
   - 前端 `usePetChat`、`PetLayer`、`FeatureFlags`/`PetFeatureConsent`、`RouteObserver`/路由资格、API 客户端与既有契约测试；
   - 工作区 `git status --short` 显示的既有未提交改动与决策记录冻结范围。
3. **结论校验**：对每条发现记录“文件 + 行号/章节”证据，区分 BLOCKING（正确性/权限/隐私/行为冲突/证据不足/验收不可验证）与 NON-BLOCKING（文档/可选细化/风格）。

### 执行的只读命令

- `ls -la ...`、`find ... -type f`：列举阶段目录与报告目录。
- `git status --short`、`git log -1 --oneline`：确认工作区状态与 HEAD（发现既有未提交改动，未读取其完整差异内容）。
- `grep`/`sed`/`Read`：读取文档与源码片段、核对引用与行号。
- 未执行 `go test`、`go build`、`npm run build`、前端测试或服务启动；未执行任何写操作（除创建本报告目录与写入本报告文件）。

### 限制

- 本审查为**静态审查**；不验证真实模型输出质量、浏览器交互、运行时并发/时序，也不声称测试通过。
- 工作区存在既有未提交改动（`PetLayer.vue`、`AiChat.vue`、`PetBehaviorPolicy.ts`、`scales.css`、`STAGES.md`、测试文件，以及未跟踪的 `usePetChat.ts` 等）；本审查按当前文件状态核对设计与代码冲突，不评审、不修改这些改动。
- 设计 V3 中 `pet_reactor.go`、`pet_attention.go`、`pet_memory.go` 为待新增文件，审查针对其设计契约与现有代码对接，不假设尚未存在的实现。

## 已核对且基本一致的事项（正向记录）

以下为对照真实代码后确认与 V3 设计相符或基本可落地的部分，便于区分“问题”与“已满足项”：

1. **`toolsForProfile("pet")` 精确结果**：`internal/server/tool_registry.go:226-283` 定义 `pet` Profile（`AllowAccess=read`，Groups=`files/tasks/jobs/memory/activity`，Capabilities=`web.search`）；`tool_registry_test.go:226-229` 断言精确为 `list_dir`、`read_file`、`search_files`、`list_tasks`、`list_jobs`、`query_activity`、`recall` + 只读 `mcp_*search`；`tool_registry_test.go:234-242` 断言不含 `create_task`、`write_file`、`remember`、`update_memory`、`forget`、`run_pipeline`、`run_job`、`run_code` 等。V3 设计 §3.5 的枚举与排除列表与真实实现一致。
2. **PetMind 调用形态**：`internal/server/aijob_agent.go:132-141` 的 `agentOptions` 已有 `Grant *toolGrant`；`aiChatAgentWith`（`:154-180`）会克隆 `Grant` 并通过 `withToolGrant` 注入 ctx；`scheduledAgentTools`（`:279-286`）仅在 `rctx != nil && rctx.JobID > 0` 时追加 `update_state`；`internal/pipeline/pipeline.go:311-334` 的 `NewRunContext` 默认 `JobID=0`。设计 §3.5 使用 `aiChatAgentWith` + `Grant` + `NewRunContext` 的形态与真实签名一致，PetMind 自身也受 `execAgentTool` 的 `ToolNames` 名单校验保护（`aijob_agent.go:290-294`）。
3. **`pet` 工具集合可经同一 helper 消费**：`tool_registry.go:249-283` 支持按 Profile 重建目录，设计 `petTools()` 基于 `toolsForProfile("pet")` 再按 `web.search` 过滤的做法可行；`aiToolsPayload` 可直接消费结果。
4. **`/api/ai/chat` 现状**：`aichat.go:228-249` 的 `aiChatRequest` 当前无 `Pet` 字段；`prepareAIChat`（`:322-369`）当前无 `petMode`/工作记忆注入；`buildAIChatPayload`（`:379-441`）当前固定 `aiToolsPayload(s.allTools())`；`handleAIChat` 结束处（`:247-249`）当前无条件调用 `asyncExtractMemories`。设计识别到这些现状并列入修改文件，方向正确，但存在下文 F-02/F-04 的兼容性缺口。
5. **审计与限流先例**：`audit.go:63-69` 当前排除 `/api/pet/think` 等查询/对话端点，设计新增 `/api/pet/attention` 排除列表合理；`aipet_ratelimit.go:20-67` 提供按用户固定窗口内存限流先例，设计“同类实现 12 次/分钟”可实现（需新建独立 limiter/常量）。
6. **Discovery 大部分事实准确**：收件箱写入点 `aijob_trigger.go:114/128` 准确；`aitools.go` 内 `InsertInboxMessage` 实际位于 `:1972`（Discovery 与 Design 引用 `:1956` 为过期行号，见 F-11）。

## 发现清单

### 汇总表

| 编号 | 级别 | 主题 | 主要证据位置 |
|---|---|---|---|
| F-01 | BLOCKING | `petGrant`/`authorizeTool` 对 `NeedApproval=false` 写工具及 Profile 外读工具不拒绝，pet 聊天可越权执行 | `tool_registry.go:324-344`、`ai.go:1189-1197`、`aitools.go`、设计 §3.5/§3.7、测试计划 TC-08/TC-18 |
| F-02 | BLOCKING | 普通聊天执行复合工具后 iris 留下零值 `toolGrant{}`，新读取逻辑会把其当作当前 grant，导致后续审批工具被 Deny（既有聊天行为回归） | `ai.go:1264-1272`、`tool_registry.go:516-531`、`tool_registry_test.go:562-565`、设计 §3.7 |
| F-03 | BLOCKING | `AddMemory` 的 `ON CONFLICT` upsert 会改写既有记忆 `source/source_ref/tags/kind/pinned`，破坏 `source=pet` 来源隔离 | `db/memories.go:51-78`、`000021_memories.up.sql:18`、设计 §3.6、测试计划 TC-17 |
| F-04 | BLOCKING | pet 聊天同时触发既有 `asyncExtractMemories(source=auto)` 与新 `asyncOrganizePetMemory`，双模型调用/双写共享表/无跨整理器单飞 | `aichat.go:247-249`、`aimemory_extract.go:36-37,176-230`、设计 §3.6/§3.7、测试计划 TC-18 |
| F-05 | BLOCKING | 设计要修改/依赖的 `PetLayer.vue`、`usePetChat.ts`、`AiChat.vue` 正属于既有未提交改动，且 `DEL-047`/`DEL-048`/Manifest 明确“不修改、不纳入本阶段” | `DEL-047:35-37`、`MANIFEST:8`、`DEL-048:91`、设计 §4.1-4.3/§7、`git status` |
| F-06 | BLOCKING | 前端 `attention` 开关方案遗漏 `PetFeatureConsent.ts` 状态/Provider 契约及既有精确键列表测试；与 `PetLayer` 不直接依赖 `FeatureFlags` 的架构冲突 | `PetFeatureConsent.ts:6-28,61-89,107-125`、`PetLayer.vue:300-317,781-804`、`PetRuntimeHost.ts:313-318`、既有测试与设计 §4.1/§7 |
| F-07 | BLOCKING | `RouteFocusResolver` 假设可从路由取得动态 id，但 `RouteObserver` 明确剥离 params 且 `RouteDescriptor` 只有模板；现有资格判断还会放行 `/admin` | `RouteObserver.ts:4-6,15-21,29-64`、`types.ts:160-163`、`routeEligibility.ts:4-15`、`router/index.ts:116-120`、设计 §4.1/§6 |
| F-08 | NON-BLOCKING | 反应队列/工作记忆的存储键写作“按 userID”但隔离要求为“org+user”，存在跨组织容量/覆盖歧义 | 设计 §3.2:109、§3.4:165、§2:62、§5:262、TC-04/TC-15 |
| F-09 | NON-BLOCKING | `/api/pet/reactions` “取出即清空”与前端“取第一条展示”会丢弃队列中其余建议，TC-10 未覆盖多条消费 | 设计 §3.8:221、§4.3:247、测试计划 TC-10 |
| F-10 | NON-BLOCKING | `/api/pet/attention` 校验细则、配置门禁矩阵与整理器关闭开关未定义完整 | 设计 §3.1:92-104、§3.3:133-139、§3.5:172-176、§6:272、§9:309、测试计划 §5:139 |
| F-11 | NON-BLOCKING | 命名/文档一致性及实现细节缺口（prompt helper 名、`ChangedAt`、最近对话摘录留存、TC-19 不存在、旧行号、整理器候选/检索 query） | 设计多处、测试计划、Discovery |

---

### F-01 [BLOCKING] `petGrant` 无法拒绝所有 Profile 外工具：无审批写工具与越权读工具仍会 Allow 并执行

**证据**

- `internal/server/tool_registry.go:324-344` 的 `authorizeTool` 逻辑顺序是：先拒绝 inference；随后在 `:328-330` 直接执行 `if !tool.NeedApproval { return toolAuthAllow, "" }`；只有 `NeedApproval=true` 的工具才继续检查 `grant.AllowTools` / `AllowApproval` 并可能返回 `Deny`。
- `internal/server/aitools.go` 中以下工具均为 `NeedApproval=false` 但 `Access=write`（`tool_registry.go:70,84-87`；`tool_registry_test.go:157-163` 明确称为“无审批写工具例外”）：`create_task`、`remember`、`update_memory`、`forget`；`update_state` 亦为 `Access=write, NeedApproval=false`。`tool_registry_test.go:256-286` 的矩阵还断言 `{"non-approval write allowed", create_task, toolGrant{}, toolAuthAllow, ""}`。
- 现有 `runToolWithApproval`（`internal/server/ai.go:1189-1197`）在 `decision != toolAuthNeedApproval` 时直接 `execChatTool` 执行；设计 §3.7（设计文件 `:212-213`）只改成“先读取 `currentToolGrantFromIris`；判定 `Allow` 才执行，`NeedApproval` 才进审批，`Deny` 直接返回”，并断言“模型幻觉调用写/执行工具时由 `petGrant` 直接拒绝（不弹审批、不执行）”。但按当前 `authorizeTool` 顺序，幻觉调用 `create_task`/`remember`/`update_memory`/`forget` 会得到 `Allow` 并被执行；幻觉调用 Profile 外只读工具（如 `list_contacts`、`list_events`、`reindex_status`，或 `web_search=false` 时被过滤掉的 `mcp_*search`）同样会得到 `Allow`，因为 `runAIChatToolRound` 没有像 `aiChatAgentWith` 那样的 `ToolNames` 名单校验（`aichat.go:495-520` 直接调用 `runToolWithApproval`）。
- 设计 §3.5（`:183-187`）、§3.7（`:212-213`）、§8（`:302-304`）声称“工具集合与 grant 均只含 pet Profile 工具；幻觉调用写工具直接拒绝、不触发审批、不执行”；测试计划 TC-08（`:75-79`）仅断言 `authorizeTool(write_file, petGrant) → Deny`，TC-18（`:112-116`）仅覆盖 `write_file`/`run_pipeline` 等审批工具，均未覆盖无审批写工具与 Profile 外只读工具。
- 需要区分：PetMind 路径 `execAgentTool` 在 `aijob_agent.go:290-294` 先检查 `containsString(names, name)`，对 PetMind 有名单保护；但设计把授权判定表述为统一由 `execPipelineTool → authorizeTool` 完成，且 pet 聊天路径没有对应名单保护，因此 F-01 在 `pet` 模式聊天中构成真实越权面。

**影响**

- 与“第一阶段不执行写操作”“只读工具”“`petGrant` 明确拒绝”的权限/隐私不变量冲突；模型幻觉或被工具结果中的提示注入诱导调用 `create_task`/`remember`/`update_memory`/`forget` 时会直接写库/改记忆。
- 设计验收标准 3/5（写/执行工具“均不存在或被拒绝”）与测试计划 TC-08/TC-18 的“只读约束”证明不成立；属于权限与验收不可验证的阻断项。

**建议**

1. 明确修订授权规则：对 `pet` 等显式 `AllowTools` 作用域（或所有 `toolGrant.AllowTools != nil` 的受限 grant），即使 `tool.NeedApproval=false` 也必须检查 `grant.AllowTools[tool.Name]`；保留普通 chat/旧管线无 `AllowTools` 时的既有兼容行为（注意不要破坏 `tool_registry_test.go:256-286` 的既有矩阵，可新增专门测试或使用显式 Profile 判定）。
2. 在 `runToolWithApproval` 中，除 `authorizeTool` 外增加“当前工具是否属于本次请求工具表/grant 允许集合”的校验（与 `aiChatAgentWith` 的 `ToolNames` 校验一致），确保 `pet` 模式下任何 Profile 外调用在即使 `authorizeTool` 返回 Allow 时也不会进入 `execChatTool`。
3. 在 TC-08/TC-18 增加用例：`create_task`、`remember`、`update_memory`、`forget`、`list_contacts`、`list_events`、`reindex_status`、`web_search=false` 时的 MCP 检索工具，断言 `Deny`/不执行/不弹审批。

---

### F-02 [BLOCKING] 普通聊天执行复合工具后遗留零值 grant，新 `runToolWithApproval` 读取逻辑会造成既有审批行为回归

**证据**

- `internal/server/ai.go:1262-1272` 的 `execChatTool` 对复合工具执行：
  - 执行前 `ctx.Values().Set(irisKeyToolGrant, toolGrant{Profile:"chat", AllowApproval:true, ...})`；
  - 执行后 `ctx.Values().Set(irisKeyToolGrant, toolGrant{})`（不是删除 key）。
- `internal/server/tool_registry.go:516-531` 的 `currentToolGrantFromIris` 只要 `ctx.Values().Get(irisKeyToolGrant)` 非 nil 就返回 `(g, true)`；零值 `toolGrant{}` 作为接口值非 nil，因此返回 `(toolGrant{}, true)`。`tool_registry_test.go:562-565` 也明确验证复合执行后 `currentToolGrantFromIris(ictx)` 得到空 `AllowTools/Stack` 的 grant。
- 设计 §3.7（`:212`）与 §7（`:284`）要求 `runToolWithApproval` “先读取 `currentToolGrantFromIris(ctx)`：有则使用该 grant，无则回退 chat 根 grant”。在普通 `pet=false` 对话中，若先调用过 `run_pipeline` 等复合工具，随后模型请求 `write_file` 等 `NeedApproval=true` 工具，`currentToolGrantFromIris` 会返回零值 grant；`authorizeTool(write_file, 零值grant)` 因 `AllowTools=nil`、`AllowApproval=false` 返回 `Deny`（`write tool "write_file" must be listed in allowWrite`），而不是 `NeedApproval` 进入审批。正常聊天将直接拒绝写工具。
- 设计 §3.7（`:216`）声称“普通对话的 system prompt 与工具行为不变”，测试计划 TC-18（`:116`）要求“`pet=false` 行为与既有测试一致”，但未覆盖“复合工具后再调用审批工具”的序列；现有测试只断言清理后的零值状态，不覆盖新的读取语义。

**影响**

- 既有 `/api/ai/chat` 的审批链路回归，违反设计非目标与验收承诺；用户批准/运行普通聊天时可能无法触发写工具审批，属于既有行为冲突。
- 也说明“用 `ctx.Values()` 上的单一 key + 零值清理”无法区分“pet 显式 grant”和“chat 复合工具已清理的占位值”。

**建议**

- 不要以“key 值非 nil”作为 grant 存在判据：使用独立 `petGrant` key，或在 `execChatTool` 结束时删除 key/恢复进入前 grant，或在 `currentToolGrantFromIris` 中识别零值/无效 grant 并回退。注意保持 `tool_registry_test.go:562-565` 及既有 chat 审批测试语义不变。
- 在 TC-18 补充回归用例：普通 `pet=false` 对话先执行复合工具，再请求 `write_file`/`update_task`，断言仍进入审批；`pet=true` 则 Deny 且不弹审批。

---

### F-03 [BLOCKING] `AddMemory` 的 `ON CONFLICT` upsert 会改写既有非 pet 记忆的来源，`source=pet` 隔离失效

**证据**

- `internal/db/memories.go:51-78` 的 `AddMemory` 使用：
  `INSERT ... ON CONFLICT(org_id, user_id, content_hash) DO UPDATE SET kind = excluded.kind, tags = excluded.tags, source = excluded.source, source_ref = excluded.source_ref, pinned = CASE WHEN memories.pinned=1 OR excluded.pinned=1 THEN 1 ELSE 0 END, updated_at = ...`
  `internal/db/migrations/000021_memories.up.sql:18` 有 `UNIQUE(org_id, user_id, content_hash)`；`memoryHash`（`db/memories.go:36-40`）只基于规范化正文。
- 设计 §3.6（`:194`）明确“写入约定：`Source = "pet"`……利用既有 `content_hash` 去重”；`:202` 要求“服务端校验 update/delete 的 id 必须属于 `source=pet`，防止污染对话/任务记忆”；§8（`:303`）声明“只能更新/删除 `source=pet` 条目”，测试计划 TC-17（`:106-110`）断言“`update/delete` 指向非 `source=pet` 记忆 id 时整条 op 被拒绝；v1 已有 `memories` 行保持不变”。
- 实际风险发生在 **add 冲突路径**：若既有 `chat`/`job`/`auto`/`manual` 记忆内容与宠物整理器 `add` 的正文相同（`content_hash` 相同），`AddMemory` 会把该既有行的 `source` 改为 `"pet"`、`source_ref` 改为整理器提供的值，并可能改写 `kind/tags/pinned`。之后该行在整理器看来已属于 `source=pet`，可被后续 `update/delete` 修改；这与“既有行保持不变”和来源隔离直接冲突。TC-17 只覆盖 update/delete 的跨 source id 拒绝，未覆盖 add 冲突。
- 另外 `ListMemories(org, user, 50, 0)`（设计 §3.6 `:195`）只取前 50 条且按 `pinned/updated_at` 排序，可能看不到较早的 `source=pet` 记忆，进一步增加误走 `add` 冲突的概率。

**影响**

- 共享 `memories` 表中人工/对话/任务记忆的来源归属与内容字段可能被宠物整理器静默改写；来源隔离不变量和验收标准 4 不可保证。
- 与 F-04 并发自动抽取叠加时，`auto` 与 `pet` 同时写入同一内容可能发生竞争性 source 覆盖，形成数据污染。

**建议**

1. 在设计中明确 `add` 的冲突策略：`AddMemory` 前按同一规范化内容/哈希检查已有行；若已有行 `Source != "pet"`，拒绝该 add（不更新既有行），或新增只允许在既有 `source=pet` 时更新且绝不改写 source 的专用写入路径（尽量避免新增迁移；如必须新增 DB helper 请在 §7 补充文件/测试）。
2. 整理器候选查询改为按 `Source="pet"` 的服务端过滤/独立查询（不要仅依赖 `ListMemories(..., 50, 0)` 截断后客户端过滤；考虑分页或提高专用上限）。
3. TC-17 增加“add 正文与既有 auto/chat/job/manual 记忆相同 → 既有行 source/kind/tags/pinned/updated_at 不被改写，或该 op 被拒绝”的断言；同时覆盖 `ListMemories` 截断场景。

---

### F-04 [BLOCKING] 宠物聊天同时运行两套记忆抽取/整理，设计未定义互斥或跳过既有 `asyncExtractMemories`

**证据**

- `internal/server/aichat.go:247-249` 在每次 `/api/ai/chat` 正常结束后无条件调用：
  `s.asyncExtractMemories(runCtx, orgID, userID, gw, req.SessionId, lastUserContent(req.Messages), run.content.String())`；
  `streamAIChatRefine` 也在 `aichat.go:632-634` 调用 `asyncExtractMemories`。
- `internal/server/aimemory_extract.go:36-37` 定义既有自动抽取写入 `source = "auto"`；`applyMemoryOps`（`:176-230`）对 `update/delete` 没有 `source` 校验（因为它取的是 `SearchMemories` 候选，可能包含所有来源）。
- 设计 §3.7（`:215`）在 `req.Pet` 正常完成时新增 `s.asyncOrganizePetMemory(...)`（source=pet），同时 `:216` 声明“消息校验、流式 SSE、会话落库、普通 `memoryPreamble`/RAG/审计等既有逻辑不变”。设计未说明 `pet` 模式是否跳过既有 `asyncExtractMemories`，也未定义两者如何共享单飞/互斥。
- 设计 §3.6（`:198-200`）只定义 `asyncOrganizePetMemory` 按 `userID+orgID` 单飞；测试计划 TC-18（`:116`）只断言“`pet=true` 请求成功后调用 `asyncOrganizePetMemory`”，未断言 `asyncExtractMemories` 不调用或协调执行。

**影响**

- 每次 pet 聊天完成会触发两次 LLM 整理调用（成本翻倍），与“新增 LLM 调用成本可用配置控制”的风险控制不一致。
- 两个 goroutine 并发读写同一 `memories` 表：`auto` 与 `pet` 可对同一内容/候选 id 执行 add/update/delete，导致来源归属冲突（叠加 F-03 的 upsert 改写）、非确定性结果，且单飞保证被绕过。
- `MemoryExtract` 配置关闭时既有抽取跳过，但设计未说明宠物整理器受哪个配置控制（见 F-10）；测试计划未覆盖互斥。

**建议**

- 明确 `req.Pet` 路径与既有抽取的关系（推荐：`pet` 模式跳过 `asyncExtractMemories`，仅走 `asyncOrganizePetMemory`；或二者共用单一队列/单飞并按来源隔离），并在 `aichat.go` 修改点、`pet_memory.go` 状态字段、配置开关中写明。
- TC-18 增加断言：`pet=true` 只触发一次整理调用；`pet=false` 仍只走既有自动抽取；两者不会对同一用户同时运行，或明确允许时的幂等/隔离策略。

---

### F-05 [BLOCKING] 设计依赖并要修改的文件属于既有未提交改动，与 `DEL-047`/Manifest/Discovery 的冻结范围直接冲突

**证据**

- `DEL-047`（`STAGE12-1_DECISION_RECORD_PET_INBOX_REACTION_SCOPE.md:35-37`）：
  - 授权类别明确不包含源码/测试/配置修改；
  - “既有未提交改动 | 保留现状，不修改、不评审、不纳入本阶段；本阶段产物不得引用其为已完成交付”。
- `MANIFEST.md:8`：“工作区既有未提交桌宠聊天改动不纳入本阶段”。
- `DEL-048`（Discovery `:91`）：“既有未提交改动：`frontend/src/components/pet/PetLayer.vue`、`frontend/src/composables/usePetChat.ts` 等属于上一轮功能，本阶段保留、不修改。”
- 实际 `git status --short`（只读）显示：
  - `M frontend/src/components/ai/AiChat.vue`
  - `M frontend/src/components/pet/PetLayer.vue`
  - `?? frontend/src/composables/usePetChat.ts`
- 设计 V3 的 §4.1（`:227-236,248`）、§4.2（`:240-243`）、§4.3（`:247-249`）以及 §7 文件清单（`:289,291,293`）明确要修改 `PetLayer.vue`、`usePetChat.ts`、`AiChat`，而且设计的气泡建议 `presentSuggestion`、`pet:true`、工作记忆注入等都建立在修改这些既有文件之上。
- `DEL-051` 仅授权 `L2-DOC` 修订文档，不包含实施；上述冲突在实施前也无法由 Maintainer 自行假设解决。

**影响**

- 若按 V3 实施，必须修改被决策记录冻结的既有未提交文件（包括未跟踪的 `usePetChat.ts`），可能覆盖/纠缠上一轮未提交工作、破坏基线可追溯性，并使“不纳入本阶段”的治理约束失效。
- 设计对现有未提交文件能力的依赖（例如 `usePetChat` 当前存在但未入库）使交付无法在干净基线上复现；属于范围/授权与实施可行性阻断项。

**建议**

1. 先由用户更新决策记录/Manifest/Discovery（或给新的 Decision Record）：明确是允许在既有未提交改动之上继续修改这些文件并将其纳入基线，还是要求本阶段完全不触碰它们；若后者，需重新设计为独立模块/适配层。
2. 在决策解决前，不得把 `PetLayer.vue`/`usePetChat.ts`/`AiChat.vue` 列为本阶段可实施修改文件；文件清单、非目标、测试计划与回滚策略需同步修订。
3. 明确未跟踪 `usePetChat.ts` 的基线归属（提交/冻结/由用户处理），避免实施以工作区私有的未提交文件为前置。

---

### F-06 [BLOCKING] `attention` 开关的前端实现方案遗漏 `PetFeatureConsent.ts` 适配层，并与既有精确键列表测试冲突

**证据**

- 设计 §4.1（`:227`）称：“新增功能开关 key `attention` 到 `PET_FEATURE_KEYS`（`platform/events/types.ts`）与 `FeatureFlags.ts` 默认值（`false`）”；§7（`:292`）文件清单仅列 `FeatureFlags.ts`、`platform/events/types.ts`、`PetLayer.vue` 等。
- 真实 `PetLayer.vue` 在 `:300-317` 明确使用 `createPetFeatureConsentConsumer`/`PET_FEATURE_CONSENT_KEYS`（来自 `living-pet/runtime/PetFeatureConsent.ts`），并在 `:781-804` 通过 `petFeatureConsentPort` 同步/设置开关；`PetLayer.vue` 注释 `:300` 明确“PetLayer 不直接依赖 Host/UIWorldObserver/FeatureFlags”。
- `frontend/src/living-pet/runtime/PetFeatureConsent.ts:6-16` 把 `PetFeatureConsentKey` 固定为 `activity | businessEvents | behaviorPolicy | businessReminders | visualPlayfulness`，`:22-28` 固定 `PetFeatureConsentState`，`:61-67` 固定 `EMPTY_STATE`，`:79-89` `normalizeState` 固定字段，`:107-125` `createPetFeatureConsentProvider` 固定 `getState` 字段。仅改 `FeatureFlags.ts`/`types.ts` 而不改 `PetFeatureConsent.ts`，`PetLayer` 无法读取/切换 `attention`，设置面板开关不会出现或不可用。
- 既有前端契约测试精确断言键列表与 consent 键列表：
  - `frontend/tests/pet/legacy/stage7_2/pet7_2_core_test.js:101`
  - `frontend/tests/pet/legacy/stage7_3/pet7_3_core_test.js:355-361`
  - `frontend/tests/pet/stage10_4/test_stage10_4_business_reminders_core.py:141-143`
  - `frontend/tests/pet/stage10_6/test_stage10_6_visual_interaction_core.py:94-96`
  它们都精确比较 `activity,...,visualPlayfulness` 七键/五 consent 键；新增 `attention` 后这些既有测试会失败，必须最小同步（参考 `STAGE9_2` 增加 `uiWorldMove` 时的既有做法，不删除/弱化断言）。设计 §2 非目标（`:39`）与测试计划 §2/§5（`:47-48,136`）未提及这些既有测试同步。
- 此外设计称“PetLayer.vue 设置面板现有‘功能开关’区域”，真实界面分组为“感知与行为建议”（`PetLayer.vue:2631-2633`）及“视觉表现”，位置描述与当前 UI 不完全一致（文档细节）。

**影响**

- 按 V3 文件清单实施将出现 TypeScript/运行时契约不完整、`attention` 开关无法通过既有 consent 架构生效；既有前端测试失败而测试计划未覆盖，验收/回归不完整。
- 与现有“PetLayer 不直接依赖 FeatureFlags、所有细粒度开关经 Consent Port”的架构约束冲突。

**建议**

1. 将 `frontend/src/living-pet/runtime/PetFeatureConsent.ts` 加入 §7 修改清单（`PetFeatureConsentKey`、`PET_FEATURE_CONSENT_KEYS`、`PetFeatureConsentState`、`EMPTY_STATE`、`normalizeState`、provider `getState`/subscribe 映射），并说明 `PetLayer.vue` 通过 consent port 增加 `attention` 的 draft/model/UI 行；确认 `PetRuntimeHost.ts` 的通用 provider 映射无需或需要的最小改动。
2. 在测试计划中列出受影响的既有精确键契约测试的最小同步方案（保持原断言语义，不删除/弱化），或明确用户接受的回归策略；验收不能仅依赖 `npm run build` 与手工检查。
3. 统一 UI 分组/文案位置描述，并保留 `attention` 默认 `false`、旧存储缺键回退 false 的兼容断言。

---

### F-07 [BLOCKING] `RouteFocusResolver` 假设与 `RouteObserver` 隐私契约冲突，且敏感路由资格边界未按现有代码落实

**证据**

- `frontend/src/living-pet/awareness/RouteObserver.ts:4-6` 声明：“仅使用项目已有 Vue Router + KeepAlive 生命周期桥，不读取 DOM/输入框/查询参数值/路由 params 实际值”；`:15-21` 的 `RouteDescriptorSource` 注释“不接受也不读取 query/params”；`:29-64` 的 `sanitizeRouteDescriptor` 只拼接 `matched[].path` 模板，不读取动态参数；`RouteDescriptor` 类型只有 `routeName`/`routePath`（`frontend/src/platform/events/types.ts:160-163`）。
- `frontend/src/living-pet/awareness/routeEligibility.ts:4-15` 当前仅排除 `/login`、`/m`、`/m/*`、`/s`、`/s/*`、`/__unmatched__`；`/admin` 在 `frontend/src/router/index.ts:116-120` 是普通受保护路由，因此现有资格判断会把 `/admin` 视为合格感知路由。
- 设计 §4.1（`:233-235`）要求 `RouteFocusResolver`“按路由模板给出模块与默认对象（`/runs/:id` → `run` + 路由 id；...）”以及 `usePetFocus` 由视图适配器上报；§7（`:290,293`）仅列新增 `usePetFocus.ts` 和“核心视图”，未列 `RouteObserver.ts`/`routeEligibility.ts`/`platform/events/types.ts` 的隐私契约变更或详细获取 id 的替代方案。设计 §6（`:268-271`）宣称不采集敏感页面/正文，且 §4.1 敏感排除只列 `/login`、`/admin`、`/m/profile` 等。
- 现有 `RouteObserver` 无法提供 `/runs/:id` 的 `id`（它明确不读 params）；视图组件虽可直接从 `useRoute`/props 获取 id 再调用 `setFocus`，但设计文字将其归于“RouteFocusResolver 按路由模板给出默认对象 + 路由 id”，与真实代码及隐私契约不符。

**影响**

- 若按描述依赖 `RouteObserver` 取 id，无法实现；若改为视图直接读取 `useRoute` 参数，需在设计中明确隐私边界、调用点与 allowlist，否则可能绕过现有“安全路由元数据”约束。
- 仅按设计列出的文件实施会漏掉 `/admin` 排除（现有 `isEligibleLivingPetRoute` 不排除它）及可能的 `RouteObserver`/隐私测试；敏感页面不采集的验收条件（§8.2）不可验证。

**建议**

1. 在 §4.1 明确 id 来源：由各核心视图适配器通过 props/受控 `useRoute` 读取当前资源 id 后调用 `usePetFocus.setFocus`（仍需定义每类 id 校验/白名单），或显式评审修改 `RouteObserver`/`RouteDescriptor` 的隐私契约并加入 §7 文件清单与测试。
2. 在设计中明确敏感路由完整清单及判断位置（`/login`、`/admin`、`/m/*`、`/s/*` 等），必要时修改 `routeEligibility.ts` 或新增 attention 专用资格函数并加入 §7；TC-14/前端手工验证补充 `/admin` 不采集断言。
3. 避免把路由 params 直接写入持久化工作记忆；如需要 `objectId` 仅在当前用户会话内存态短暂保留，保持“只上报对象指针”的边界并在测试中检查敏感路径排除。

---

### F-08 [NON-BLOCKING] 反应队列与工作记忆的 org+user 隔离键存在文档矛盾

**证据**

- 设计 §3.2（`:109`）：“`petReactionQueue` 互斥锁保护，键 `userID`、条目带 `OrgID`，每用户最多 3 条、TTL 30 分钟，`take(userID, orgID)` 取出即删除”；而 §2 架构图（`:62`）与 §5（`:262`）要求“按 user+org”隔离。
- 设计 §3.4（`:165`）：“按 `userID` 存 `map`……不同 `orgID` 视为独立条目”；与“按 userID 存 map”表述矛盾。
- 测试计划 TC-04（`:63-64`）与 TC-15（`:96-98`）只覆盖同一 user 不同 org 各 1 条的简单隔离，未覆盖“同一用户跨 org 达到 3 条上限/替换/TTL 清理”的组合。

**影响**

- 若实现按 `userID` 作为唯一键、每用户最多 3 条并对条目按 org 过滤，则跨组织条目共享容量并可能互相驱逐/覆盖，违反 §5 的“队列按 org+user 隔离”承诺；工作记忆同理可能发生组织切换后的串号风险。

**建议**

- 统一改为 `(orgID, userID)` 复合键（或两个独立 map key），按 `(orgID,userID)` 分别限制 3 条/TTL/上限；在设计 §3.2/§3.4 明确 key 结构；补充跨组织容量/TTL/覆盖测试。

---

### F-09 [NON-BLOCKING] `/api/pet/reactions` 清空语义与前端“取第一条”不一致，可能丢失建议

**证据**

- 设计 §3.8（`:221`）：`GET /api/pet/reactions` “按当前用户+组织取出即清空”；§3.2（`:109`）队列最多 3 条；§4.3（`:247`）前端轮询“取第一条展示”。
- 测试计划 TC-10（`:84-85`）只预置 1 条断言“首次 1 条、二次空数组”，未验证队列有 2~3 条时的消费行为。

**影响**

- 若后端一次返回并清空 2~3 条、前端只展示第一条，剩余建议被静默丢弃；若后端只取一条，则与“取出即清空/返回 reactions 数组”的文字不一致，且前端行为依赖未定义契约。

**建议**

- 二选一并写入接口契约与测试：后端 `take` 每次只消费并返回 1 条（前端 20s 轮询逐条展示），或后端返回全部并由前端按顺序展示/保留；TC-10 补充多条、跨组织、TTL 与清空后重入的断言。

---

### F-10 [NON-BLOCKING] `/api/pet/attention` 校验细则、三层配置门禁与整理器关闭开关未定义完整

**证据**

- 设计 §3.3（`:133-139`）列出枚举与字段约束，但 `objectId` 仅笼统写“允许空或安全路径/id（≤200 rune，禁止换行/控制字符，不存在的类型不接受自由文本）”，未定义各 `objectType`（file/task/job/run/inbox-message/ai-session）的精确格式（路径规范化、`..`/绝对路径、数字 id、session id 字符集）；`module` 枚举包含 `admin` 且注释“`admin` 前端不上报”，但服务端校验未明确是否拒绝 `admin`。
- 通用 `readJSON`（`internal/server/server.go:945-951`）只是 `io.ReadAll` + `json.Unmarshal`，不限制 16KB、不 `DisallowUnknownFields`；设计引用 `aipet.go` 风格但 §7 未明确新增专用 body 读取/严格 decoder helper（实现需在 `pet_attention.go` 自建，避免误用 `readJSON`）。
- 配置与门禁矩阵：§3.1（`:92-104`）只有 `ai.pet_attention.enabled`、`ai.pet_reaction.enabled` 等字段；§3.5（`:172-176`）主动评估条件 1 只列 `ai.pet_attention.enabled` 与默认网关，未说明 `ai.pet_reaction.enabled=false` 时是否也阻止主动评估；§6（`:272`）却称“三层均可独立关闭”，可能被理解为 `pet_reaction.enabled` 关闭全部生成。
- 成本关闭：§9（`:309`）与测试计划 §5（`:139`）称“可配置关闭整理”，但 §3.1 配置表没有独立的整理器开关字段，仅 `organize_interval_seconds`；未定义“0/负值是否禁用整理”或独立 `enabled` 字段。

**影响**

- 校验实现可能不满足“严格拒绝未知字段/超限请求体”，或校验规则偏差导致误拒绝/接受自由文本；`admin` 若被服务端接受会与“前端不上报/敏感页不采集”的隐私声明不一致。
- 配置关闭语义不清会造成测试与运维预期不一致（关闭 `pet_reaction` 后仍可能触发 attention 模型调用；无法按要求关闭整理器成本）。

**建议**

- 在设计 §3.3/§7 写明专用严格 decoder（16KB 上限、`DisallowUnknownFields`、尾随数据拒绝）、各 `objectType` 对应 `objectId` 正则/路径规范与 `module=admin` 服务端拒绝策略，并纳入 TC-14。
- 明确 `ai.pet_reaction.enabled`、`ai.pet_attention.enabled` 对 inbox/attention/整理器三者的门禁矩阵；为整理器增加明确开关字段（或规定 `organize_interval_seconds<=0` 禁用）并补充配置测试与测试计划断言。

---

### F-11 [NON-BLOCKING] 命名、文档证据与实现细节缺口（建议修订时一并清理）

**证据与说明**

1. **helper 命名不一致**：设计 §3.4（`:167`）写作 `takeWorkingMemoryPrompt(orgID, userID)`，§3.5（`:180`）与 §3.7（`:214`）写作 `petWorkingMemoryPrompt(orgID,userID)`；测试计划 TC-15/TC-18（`:98,114`）使用 `petWorkingMemoryPrompt`。需统一导出函数名与是否只读语义（`take` 容易被实现为消费清空）。
2. **`ChangedAt`/“有意义变化”未定义**：设计 §3.4（`:161`）字段注释“最近有意义变化（用于整理节流）”，§3.6（`:199`）以“工作记忆有变化”触发整理，但未定义变化判据（焦点切换/模式切换/停留增长/activity 状态变化）与节流时间戳的读写锁行为；实现可能出现每次上报都算变化或永远不触发整理。
3. **最近桌宠对话摘录缺少载体与留存策略**：§3.6（`:201`）输入包含“最近桌宠对话摘录（若有，最多 6 条）”，但 §3.4 工作记忆结构、§7 `server.go` 字段与 §3.7 触发参数（`:215` 只传 `lastUserText, answer`）均未定义这些摘录存储位置、归属 user/org、TTL、清理时机、是否包含敏感聊天正文及用户关闭开关后的处理；与 §6 “不采集聊天正文”的表述需澄清适用范围。
4. **验收引用不存在的用例**：设计 §8（`:305`）要求“TC-01~TC-19 通过”，测试计划仅有 TC-01~TC-18（`:54-122`），无 TC-19；需统一编号或补缺失用例。
5. **过期代码行号**：设计 §3.2（`:108`）与 Discovery §2.1（`:36`）引用 `aitools.go:1956` 为 `InsertInboxMessage` 直接调用点，当前实际在 `internal/server/aitools.go:1972`（`execNotifyUser`，另两处 `aijob_trigger.go:114/128` 准确）；建议更新引用。
6. **长期记忆检索 query 与候选范围**：§3.5（`:181`）将 focus objectId/module + record subject/summary + 触发类型拼成 query 传给 `memoryPreamble`，而 `db/memories.go:193-197` 的 `SearchMemories` 对整串 query 做 `content LIKE`；`aimemory_extract.go:106-108` 已说明长句 LIKE 难命中。建议用简短关键词或保留 `recall` 主动检索并在设计说明降级预期。§3.6 的 `ListMemories(..., 50, 0)` 截断问题已并入 F-03。
7. **`pet_reaction` 配置描述**：§3.1（`:104`）称“沿用 `PetReactionConfig` 模式”，但当前树尚无该 type（属本阶段待新增）；建议明确 `PetReactionConfig` 与 `PetAttentionConfig` 的方法签名/默认值/`mergeConfig` 指针布尔合并规则，与测试计划 TC-01/TC-02 对齐。

**影响**

同一条目内均为文档/细化/一致性缺口，可能导致实现歧义、测试与验收追溯断裂或接口命名不一致；不单独构成权限/行为阻断，但在修复 BLOCKING 时应一起收敛。

**建议**

逐项统一命名、补充 `ChangedAt` 判据与摘录保存/清理/隐私边界、修正 TC 编号与行号引用、明确检索 query 策略和配置合并契约；更新 Discovery/Design/Test Plan 变更记录。

---

## 结论与批准/授权建议

### 整体结论

**FAIL**（`BLOCKING` 7 项：F-01 ~ F-07；`NON-BLOCKING` 4 项：F-08 ~ F-11）。

V3 在工具 Profile 消费、`toolsForProfile("pet")` 结果、PetMind 使用 `aiChatAgentWith` + `Grant` + `RunContext.JobID=0` 的方向上，与已验收 `stage12-0/12-0a/12-0b` 基本对齐；但以下阻断项在进入实现前必须解决：

1. **权限/安全**：`authorizeTool` 对 `NeedApproval=false` 工具无条件 Allow（F-01），且 `runToolWithApproval` 的新 grant 读取会破坏普通 chat 审批（F-02）；
2. **记忆来源隔离**：`AddMemory` 冲突 upsert 改写既有记忆 `source`（F-03），宠物聊天同时运行两套整理器（F-04）；
3. **范围/治理**：设计与既有未提交文件冻结记录冲突（F-05）；
4. **前端可实现性/隐私**：`attention` 开关遗漏 Consent 层及既有键测试（F-06），`RouteFocusResolver` 与 `RouteObserver` 隐私契约冲突且 `/admin` 资格边界未落实（F-07）。

### 是否可以进入用户批准与实施授权

- **不可进入用户批准**：设计包存在阻断性正确性/权限/来源隔离/范围冲突，需先修订为 V4（或补丁版本）并重新独立审查。当前设计 V3 不应被视为可批准状态。
- **不得进入实施授权**：在 F-01~F-07 修复、复审通过及用户另行明确授权前，禁止任何源码/测试/配置/CHANGELOG 实施、测试执行、提交/推送/部署。
- **审查结论性质**：本报告是独立设计审查结论，**不等同于设计批准，也不等同于实施授权**。即使后续复审结论为 PASS/CONDITIONAL PASS，也仍需用户分别完成设计批准与实施授权（以及如需要的 `L2-TEST-EXEC` 等操作类别授权）。
- **报告自身状态**：仅创建本审查报告文件；`MANIFEST.md` 中 `DEL-078` 状态及其余治理文档按任务约束未修改，如 Maintainer 需要登记本报告，应由具备 `L2-DOC` 授权的维护者在后续更新。
