# STAGE12-1 独立设计审查报告（第 2 轮 / V4）

## 首屏摘要（面向人）

- **一句话结论**：**FAIL**。V4 已实质修复 `DEL-078` 的 F-01、F-02、F-03（主方向）、F-04（主方向）、F-06、F-07，工具授权闭环、零值 grant、来源不覆写与前端 consent 方案基本可落地；但仍存在 **2 项阻断**：
  1. **F-05 未完全关闭（治理/文档等价冲突）**：Design V4 §7 / Manifest 摘要 / Discovery §4 已把 `PetLayer.vue`、`usePetChat.ts`、`AiChat.vue` 纳入本阶段，但 Design §1.2、Discovery 首屏、Manifest 产物详情仍写“不触碰既有未提交改动”“保留不动”“V2”，且 `DEL-047` 仍明确“不修改、不评审、不纳入本阶段”，尚无用户决策记录覆盖该冻结约束；
  2. **新增 N-01（来源隔离反向缺口，BLOCKING）**：V4 只保护了“桌宠整理器不覆写非 pet 记忆”，但既有普通对话自动抽取 `aimemory_extract.go` 仍会把 `source=pet` 纳入候选并对其执行 `update/delete`，且其 `add` 仍走 `AddMemory` 的 `ON CONFLICT DO UPDATE`，可在同内容冲突时把 `source=pet` 改写为 `source=auto`。
- **当前状态**：已只读审查 Manifest V4、Discovery V4、Design V4、Test Plan V4、`DEL-047`/`DEL-051` 与相关真实源码；**未运行 Go/前端测试或构建，未修改任何源码、测试、配置、被审查文档或既有报告**，仅创建本报告文件。
- **需要设计方/用户做什么**：
  1. 清理 F-05 的文档自相矛盾并保证 Manifest/Discovery/DEL-047/Design §1.2 与 §7 一致；在实施授权前由用户以新的 Decision Record（或更新 `DEL-047`）明确批准上述既有未提交文件的纳入基线；
  2. 解决 N-01（普通对话自动抽取对 `source=pet` 的读写隔离），或在设计中明确接受并更新验收标准/测试；
  3. 修正后再进入第 3 轮独立审查或由用户明确决策。**本审查结论不等于设计批准，也不等于实施授权。**
- **阻断项速览**：F-05 残留文档/决策一致性冲突；N-01 既有 auto 抽取可修改/删除/改源 `source=pet` 记忆。

> Deliverable ID：`DEL-080`
> Stage ID：`stage12-1` / Task ID：`TASK-001`
> 日期：2026-12-24
> 类型：`DESIGN_REVIEW`（第 2 轮）
> 审查对象版本：V4（设计包）
> 审查结论：**FAIL**
> 审查结论 ≠ 设计批准 ≠ 实施授权

## 元数据

| 字段 | 值 |
|---|---|
| Deliverable ID | `DEL-080` |
| Stage ID / Task ID | `stage12-1` / `TASK-001` |
| 日期 | 2026-12-24 |
| Artifact Type | `DESIGN_REVIEW`（第 2 轮独立设计审查） |
| Reviewer | 独立 Reviewer（未参与 `stage12-1` 设计、实施、测试设计、前序决策或文档修订） |
| 审查方式 | 只读静态审查（文档 + 当前工作区真实源码核对）；未运行测试/构建/服务 |
| 输出文件 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/review-reports/STAGE12-1_DESIGN_REVIEW_PET_INBOX_REACTION_V4.md` |
| 报告版本 | V1 |
| 当前门禁状态 | 设计未批准、实施未授权、测试未执行；本报告不改变任何批准/授权状态 |

**Reviewer 独立性声明**：本人未参与 `stage12-1` 的设计、实施、测试设计、前序决策或文档修订，也未参与第 1 轮审查之后的任何修订工作。本报告仅依据仓库内只读文档与当前工作区代码完成。除创建本报告文件外，未写入或修改任何源码、测试、配置、被审查文档或既有报告；未执行会改变仓库或运行状态的命令；未执行 Go/前端测试或构建。审查结论不构成对设计或实施的批准/授权。

## 审查对象版本与路径

| 对象 | Deliverable | 版本 | 路径 |
|---|---|---|---|
| Manifest | — | V4 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/MANIFEST.md` |
| 第 1 轮审查报告 | `DEL-078` | V1 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/review-reports/STAGE12-1_DESIGN_REVIEW_PET_INBOX_REACTION_V3.md` |
| Discovery | `DEL-048` | V4 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/discovery/STAGE12-1_DISCOVERY_PET_INBOX_REACTION.md` |
| Design | `DEL-049` | V4 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/design/STAGE12-1_DESIGN_PET_INBOX_REACTION.md` |
| Test Plan | `DEL-050` | V4 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/test-plans/STAGE12-1_TEST_PLAN_PET_INBOX_REACTION.md` |
| 决策记录（范围） | `DEL-047` | V1 / `DEC-20261224-013` | `.project-execution/stages/2026-12-24_pet-inbox-reaction/decisions/STAGE12-1_DECISION_RECORD_PET_INBOX_REACTION_SCOPE.md` |
| 决策记录（范围扩展） | `DEL-051` | V1 / `DEC-20261224-014` | `.project-execution/stages/2026-12-24_pet-inbox-reaction/decisions/STAGE12-1_DECISION_RECORD_PET_INBOX_REACTION_SCOPE_EXPANSION.md` |
| 代码基线 | — | HEAD `3f6fc63` + 工作区既有未提交改动（只读核对） | `/data/workspace/workbench` |

### 只读核对的关键代码范围

- 后端：`internal/server/tool_registry.go`、`internal/server/tool_registry_test.go`、`internal/server/ai.go`、`internal/server/aichat.go`、`internal/server/aijob_agent.go`、`internal/server/aimemory.go`、`internal/server/aimemory_extract.go`、`internal/server/pipeline.go`、`internal/server/aijob_target.go`、`internal/server/aipet.go`、`internal/db/memories.go`、`internal/db/memories_test.go`、`internal/db/migrations/000021_memories.up.sql`
- 前端：`frontend/src/composables/usePetChat.ts`、`frontend/src/components/pet/PetLayer.vue`、`frontend/src/components/ai/AiChat.vue`、`frontend/src/living-pet/runtime/FeatureFlags.ts`、`frontend/src/living-pet/runtime/PetFeatureConsent.ts`、`frontend/src/living-pet/runtime/PetRuntimeHost.ts`、`frontend/src/living-pet/awareness/RouteObserver.ts`、`frontend/src/living-pet/awareness/routeEligibility.ts`、`frontend/src/platform/events/types.ts`、`frontend/src/api/ai.ts`、`frontend/src/router/index.ts`、`frontend/src/views/` 目录
- 既有前端测试（只读核对断言位置）：`frontend/tests/pet/legacy/stage7_2/`、`stage7_3/`、`stage8_2/`、`stage9_2/`、`stage10_2/`、`stage10_4/`、`stage10_6/`、`stage11_1/`

## 方法与限制

### 方法

1. **逐条关闭核对**：以 `DEL-078` 的 F-01~F-07 为清单，对照 V4 Design/Test Plan/Discovery/Manifest 的章节、接口、验收与测试断言，并核对真实源码的签名、当前行为与限制。
2. **真实代码冲突核对（只读）**：
   - `toolGrant` 结构、`authorizeTool`、`currentToolGrantFromIris`、`cloneToolGrant`、`execChatTool`、`runToolWithApproval`；
   - `aiChatAgentWith` 的 `Grant` 克隆、`execAgentTool` 名单校验、`execPipelineTool` 授权路径；
   - `aichat.go` 的 `prepareAIChat`/`buildAIChatPayload`/`handleAIChat`/`runAIChatToolRound`/`streamAIChatRefine` 与两处 `asyncExtractMemories`；
   - `memories` 表唯一约束、`AddMemory`/`UpdateMemory`/`DeleteMemory`/`ListMemories`/`SearchMemories` 与 `aimemory_extract.go` 的候选/落库语义；
   - 前端 `FeatureFlags`/`PetFeatureConsent`/`PetRuntimeHost`/`PetLayer`/`usePetChat`/`RouteObserver`/`routeEligibility`/路由表与现有契约测试断言；
   - 工作区 `git status --short` 与 `DEL-047`/`DEL-051` 的约束。
3. **阻断分级**：`BLOCKING` 采用“具体失败场景/权限/隐私/等价冲突/证据不足/验收不可验证”口径；`NON-BLOCKING` 为文档一致性、实现细节建议、既有非阻断残留。

### 执行的只读命令

- `ls -la ...`、`wc -l ...`：列举阶段目录、产物与源码规模。
- `git status --short`、`git log --oneline -5`：确认当前工作区未提交改动与 HEAD。
- `grep -rn`、`sed -n`、`Read`：读取文档、源码片段与测试断言位置。
- **未执行** `go test`、`go build`、`npm run build`、前端测试、服务启动或任何写操作（本报告文件除外）。

### 限制

- 本次为**静态审查**：不验证真实模型输出、运行时并发时序、浏览器交互或测试通过情况。
- 工作区存在既有未提交改动（`PetLayer.vue`、`AiChat.vue`、`PetBehaviorPolicy.ts`、`scales.css`、`STAGES.md`、若干测试，以及未跟踪的 `usePetChat.ts`、stage11_1 测试等）；本审查按当前文件状态核对，不评审其质量、不修改任何文件。
- V4 中 `pet_reactor.go`、`pet_attention.go`、`pet_memory.go`、`AttentionObserver.ts`、`usePetFocus.ts` 为待新增文件，本报告只审查其设计契约与现有代码对接可行性。

## 已核对且基本一致的事项（正向记录）

1. **`toolsForProfile("pet")` 与 12-0a/12-0b 结构**：`internal/server/tool_registry.go:226-244` 定义 `pet` Profile（`AllowAccess=read`、Groups=`files/tasks/jobs/memory/activity`、`Capabilities=web.search`）；`:249-283` 的过滤逻辑与 V4 §3.5 描述一致；现有 `toolGrant`（`:304-312`）全部使用字段名构造，新增 `AllowedTools` 字段不会破坏现有编译与测试。
2. **新增独立字段 `AllowedTools` 的兼容性**：`authorizeTool` 现有逻辑在 `tool_registry.go:324-344`，对 `NeedApproval=false` 直接 Allow；V4 设计的是**新增** `AllowedTools`（与既有 `AllowTools` 区分，`AllowedTools==nil` 保持旧行为），不是改变 `AllowTools` 对非审批工具的语义，因此不会让现有 pipeline/agent 作用域 grant（`AllowTools` 非 nil 但未含读工具）被新规则误拒；`tool_registry_test.go:264-296` 的既有授权矩阵在 `AllowedTools==nil` 下保持通过。
3. **零值 grant 判定位置正确**：`currentToolGrantFromIris` 位于 `tool_registry.go:516-531`；`execChatTool` 在 `ai.go:1264-1274` 结束时确实写入 `toolGrant{}`（`:1272`）；V4 把零值 grant 视为不存在可避免 `runToolWithApproval` 在普通 chat 复合工具后误用零值 grant。现有测试 `tool_registry_test.go:560-565` 仅断言 `AllowTools` 为 nil 与 `Stack` 为空，不依赖 `ok`，兼容。
4. **DB 约束与 `AddMemoryIfAbsent` 可实现性**：`internal/db/migrations/000021_memories.up.sql:18` 确有 `UNIQUE(org_id, user_id, content_hash)`；`AddMemory` upsert 在 `internal/db/memories.go:67-78`；`AddMemoryIfAbsent` 使用 `ON CONFLICT(...) DO NOTHING` 在 SQLite 上可行，设计目标（不修改既有行）与表结构一致。
5. **`req.Pet` 跳过 auto 抽取的修改点可定位**：`internal/server/aichat.go:247-249`（正常完成）与 `:632-634`（自省修订）是两处 `asyncExtractMemories` 调用；V4 在 `req.Pet` 下跳过并在完成处触发 `asyncOrganizePetMemory` 的方案可落到 `:247-249` 分支。由于设计同时令 pet 模式 `prep.toolsOn=true`，`handleAIChat` 的 `req.Reasoning && !prep.toolsOn` 分支（`aichat.go:109`）不会进入，故自省路径的 `:632-634` 在 pet 模式下不可达。
6. **前端 consent 架构与 `PetLayer` 现状**：`PetFeatureConsent.ts:6-28,61-89,107-125` 的固定键/状态/Provider 契约、`FeatureFlags.ts:19-29,55-64` 的默认 flags、`PetRuntimeHost.ts:313-318` 的通用透传、`PetLayer.vue:303-350,778-800` 的 consent reactive/模型以及 `:2631-2690` 的设置面板分组，均支持按 V4 §4.1 增加 `attention`；`PetRuntimeHost.ts` 无需额外硬编码键。
7. **路由隐私契约**：`RouteObserver.ts:1-6,15-21,29-64` 与 `platform/events/types.ts:160-163` 确实只提供 `routeName/routePath` 模板、不读 params；`routeEligibility.ts:4-15` 确实未排除 `/admin`；`router/index.ts:116-120` 的 `/admin` 为受保护路由。V4 改为“路由模板只给 module、动态 id 仅由适配器提供 + 独立敏感表拒绝 `/admin` 等”与现有代码方向一致。

## `DEL-078` F-01 ~ F-07 关闭核对表

| 编号 | V4 处理要点 | 真实代码复核与证据 | 复审结论 |
|---|---|---|---|
| F-01 | 新增 `toolGrant.AllowedTools`，`authorizeTool` 在 `NeedApproval` 之前检查 `AllowedTools`，未列出即 `Deny`（固定文案）；PetMind 与 pet 聊天均用 `petTools()` + `petGrant` | `tool_registry.go:324-344` 现有顺序、`:304-312` grant；设计 §3.5 `:184-190`、§3.7 `:217-219`；测试 TC-08 `:78-83`、TC-19 `:124-127` 覆盖 `create_task/remember/update_memory/forget` 与 Profile 外只读工具；`ai.go:1189-1260` 改造点可定位；`aijob_agent.go:288-304` 另有 ToolNames 校验。注意 `cloneToolGrant`（`tool_registry.go:359-365`）需复制新字段（非阻断 N-03） | **已关闭（设计层面）** |
| F-02 | `currentToolGrantFromIris` 识别零值 `toolGrant{}` 返回 `ok=false`；`runToolWithApproval` 无有效当前 grant 时回退 chat 根 grant；`execChatTool` 清理保留 | `ai.go:1268-1272` 确实写入 chat grant 后写零值；`tool_registry.go:516-531` 当前会把零值当有效；V4 §3.5 `:189`、§3.7 `:218,222`、TC-18 `:121`、TC-19 `:126` 明确回归断言；既有测试 `tool_registry_test.go:560-565` 不依赖 `ok` 字段，兼容 | **已关闭（设计层面）** |
| F-03 | 桌宠 `add` 改用新增 `AddMemoryIfAbsent`（`ON CONFLICT DO NOTHING`，不覆写既有行）；同内容非 pet 跳过；`update/delete` 仅允许 `source=pet` | `db/memories.go:67-78` 的 upsert 确会改写 source/tags/kind/pinned；`000021_memories.up.sql:18` 唯一约束支持 `AddMemoryIfAbsent`；V4 §3.6 `:206-210`、§7 `:297`、TC-17 `:110-114` 覆盖主方向。但普通对话 `aimemory_extract.go:108,142,176-230` 仍无 source 过滤且 `AddMemory` 仍可改写 `source=pet`（见 N-01）；`ListMemories(50,0)` 截断未改（非阻断） | **未完全关闭（主方向已修，受 N-01 反向缺口阻断）** |
| F-04 | `req.Pet` 跳过 `asyncExtractMemories`，只调用 `asyncOrganizePetMemory`；整理器按 `(org,user)` 单飞、处理中再触发只标记待整理；增加 attention 间隔触发 | 修改点 `aichat.go:247-249` 存在；`streamAIChatRefine` 的 `:632-634` 在 pet 模式 `prep.toolsOn=true` 下不可达（`aichat.go:109`）；V4 §3.6 `:199-203`、§3.7 `:221`、TC-18 `:120` 覆盖；`aimemory_extract.go:75-101` 无单飞，普通对话与 pet 对话并发时仍可并存（与 N-01 关联）。建议顺带给 `:632-634` 加 `req.Pet` 防御（非阻断 N-05） | **已关闭（req.Pet 双整理器主路径；附 N-01 并发/反向风险）** |
| F-05 | Manifest 摘要、Discovery §4（`:91`）、Design §7（`:309`）声明 `PetLayer.vue`/`usePetChat.ts`/`AiChat.vue` 纳入本阶段，随设计提交用户批准 | 但 Design §1.2 `:39` 仍写“不触碰工作区既有未提交改动”；Discovery 首屏 `:13` 仍写“本阶段保留不动”；Manifest 产物详情 `:69,76,91,98,113,120` 版本/备注仍为 V2；`DEL-047:11,37` 仍明确“不修改、不评审、不纳入本阶段”，`DEL-051` 未覆盖；无新 Decision Record；且设计要求的“随设计批准”尚未发生 | **未关闭（BLOCKING：文档自相矛盾 + 既有决策记录未更新/未获用户范围决定）** |
| F-06 | 同时扩展 `PET_FEATURE_KEYS`（8 键）、`FeatureFlags` 默认值、`PetFeatureConsent` key/state/EMPTY_STATE/normalize/provider，`PetLayer` 经 consent port 读写；同步精确键测试 | `types.ts:123-125` 现有 7 键；`FeatureFlags.ts:19-29,55-64` 需增默认；`PetFeatureConsent.ts:6-28,61-89,107-125` 需增 key/state/provider 字段；`PetRuntimeHost.ts:313-318` 通用透传；`PetLayer.vue:303-350,778-800,2631-2690` 支持新增 row；V4 §4.1 `:234-238`、TC-20 `:129-132` 与现状对齐。非阻断 N-04：Test Plan 仅点名 stage10_4/10_6，未枚举其他既有精确断言测试 | **已关闭（设计层面；附 N-04 非阻断测试清单缺口）** |
| F-07 | 明确 `RouteFocusResolver` 不解析 params，仅由 `usePetFocus` 视图适配器提供动态 id；`AttentionObserver`/`usePetFocus` 独立敏感表拒绝 `/login`、`/admin`、`/m/*`、`/s/*`、`/settings`、`/m/profile`；不依赖 `routeEligibility` | `RouteObserver.ts:1-6,15-21,29-64` 与 `types.ts:160-163` 确证；`routeEligibility.ts:4-15` 放行 `/admin`；`router/index.ts:116-120` 确认 `/admin`；V4 §4.1 `:243-246`、TC-20 `:132` 覆盖；`PetLayer` 生命周期 `:2353,2399` 可接 observer。非阻断：`FileViewer`/`PipelineRunView` 实际命名与路由不存在、`/settings` 无对应路由（N-05） | **已关闭（设计层面）** |

## 新发现问题

### N-01 [BLOCKING] 既有普通对话自动抽取仍可修改/删除/改源 `source=pet` 记忆，来源隔离只做了单向

**证据**

- `internal/server/aimemory_extract.go:104-131` 的 `extractMemories` 通过 `s.db.SearchMemories(ctx, orgID, userID, "", aiMemoryExtractRecallLimit)` 取候选；`internal/db/memories.go:177-213` 的 `SearchMemories` 没有 `source` 过滤，返回 `pinned + 最近` 的所有来源记忆，包括 `source=pet`。
- `aimemory_extract.go:134-156` 的 `aiMemoryExtractInput` 把候选的 `id/kind/content/tags`（含 `source=pet` 行）交给模型，模型可据 id 输出 `update`/`delete`。
- `aimemory_extract.go:176-230` 的 `applyMemoryOps` 对 `update` 直接调用 `s.db.UpdateMemory(...)`（`:200-219`），对 `delete` 直接调用 `s.db.DeleteMemory(...)`（`:213-226`），**没有任何 `source` 校验**；`internal/db/memories.go:110-165` 的 `UpdateMemory` 不检查来源，`:262-270` 的 `DeleteMemory` 也不检查来源。
- `aimemory_extract.go:186-196` 的 auto `add` 仍使用 `s.db.AddMemory`（`source="auto"`）；`internal/db/memories.go:67-78` 的 `ON CONFLICT(org_id,user_id,content_hash) DO UPDATE` 会执行 `source = excluded.source`。因此若用户普通对话的自动抽取产生与既有 `source=pet` 相同正文，`source=pet` 会被静默改写为 `source=auto`（同时覆盖 `source_ref/kind/tags`）。
- V4 Design §3.6 `:199-210` 只修改桌宠整理器写入路径为 `AddMemoryIfAbsent`，§3.7 `:221` 只保证 `req.Pet` 跳过 auto 抽取；但普通对话（`!req.Pet`）仍按既有路径运行，不能阻止上述反向覆盖。V4 测试计划 TC-17 `:110-114` 只断言桌宠整理器的 `update/delete` 拒绝非 pet id、桌宠 `add` 不覆写非 pet，不覆盖普通对话 auto 抽取对 pet 行的操作。

**失败场景（具体）**

1. 桌宠整理器写入一条 `source=pet` 记忆并被置顶/更新；随后用户进行普通 AI 对话，`extractMemories` 将其列入候选，模型按 prompt 输出 `{"op":"delete","id":<pet id>}` 或 `update`，`applyMemoryOps` 直接删除/改写该 pet 记忆。
2. 普通 AI 对话自动抽取输出与某条 `source=pet` 同内容的 `add`，`AddMemory` 的冲突更新把该行 `source` 从 `pet` 改为 `auto`，桌宠整理器此后再也看不到/不能按 pet 来源维护它。

**影响**

- 破坏“桌宠来源独立整理”“来源隔离”和 §8.4/§8.7 的验收承诺；现有 TC-17 无法证明来源隔离是双向的。
- 与 F-04 的“整理器不并发双写”叠加：普通对话与桌宠对话属于不同请求，单飞只覆盖桌宠整理器，不能避免并发/先后的跨来源改写。

**建议**

1. 修改既有自动抽取（不新增迁移）：在 `extractMemories` 候选中排除 `source=pet`（或在 `applyMemoryOps` 对 `update`/`delete` 前读取目标 `GetMemory` 并拒绝 `source=pet`）；对 auto `add` 改用 `AddMemoryIfAbsent` 或冲突时不覆盖既有 `source=pet`（若已有非 `auto` 行则跳过/不更新既有行）。
2. 明确双向来源规则并写入 Design §3.6/§3.7、Test Plan TC-17/TC-18：普通对话 auto 抽取不得 update/delete/reclassify `source=pet`；补充对应测试。
3. 若产品上确实希望普通抽取可修改 pet 记忆，则需在设计中明确放宽“来源隔离”定义并同步修改验收标准/测试，而不是保留当前单向表述。

---

### N-02 [NON-BLOCKING] `AddMemoryIfAbsent` 的实现细节与 `ListMemories` 截断尚未完全写死

- 设计 §3.6 `:206-210` 声称“若未插入则查询已有 id 并返回 inserted=false”，但未明确用 `RowsAffected()` 判定插入（若照搬现有 `AddMemory` 的 `LastInsertId()`，SQLite 在 `DO NOTHING` 路径可能返回陈旧 rowid，导致误判 `inserted`）；应在实现说明/测试中明确复用 `normalizeMemoryKind`、`memoryHash`、正文截断与 `RowsAffected` 判定。
- §3.6 `:198` 仍使用 `ListMemories(org, user, 50, 0)` 客户端过滤 `Source=="pet"`，未采纳 V3 F-03 建议的按来源过滤/分页查询；旧 pet 记忆可能被截断，进而被整理器忽略（非权限/越权问题，但影响整理完整性与测试）。
- 同内容已有 `source=pet` 时“视为 update 候选”的字段更新语义（是否改 `tags/kind/pinned`、失败如何处理）仍略模糊，建议明确并纳入 TC-17。

### N-03 [NON-BLOCKING] `cloneToolGrant`/`restrictGrant` 需复制/传播 `AllowedTools`，设计 §7 未点名

- `aijob_agent.go:166-180` 在 `aiChatAgentWith` 中通过 `cloneToolGrant` 生成 PetMind 的 effective grant；`tool_registry.go:359-365` 的 `cloneToolGrant` 目前只复制 `AllowWrite/AllowTools/AllowEntries/Stack`。V4 §7 `:294` 仅提到新增字段与 `authorizeTool`/`currentToolGrantFromIris`，未要求 `cloneToolGrant` 复制 `AllowedTools`（`restrictGrant` 同理）。
- 即便漏复制，PetMind 仍有 `execAgentTool` 的 ToolNames 校验（`aijob_agent.go:290-294`）兜底，不会造成越权执行；但会削弱“PetMind 由显式 petGrant 经 `authorizeTool` 校验”的验收和 TC-16 断言。建议在 §7 文字中明确并增加断言。

### N-04 [NON-BLOCKING] 前端精确键契约测试的受影响清单仍不完整

- 除 V4 点名的 `stage10_4/...:141-143` 与 `stage10_6/...:94-96` 外，仓库中还有多处精确比较 `PET_FEATURE_KEYS` 或默认 flags 对象的既有断言：`frontend/tests/pet/legacy/stage7_2/pet7_2_core_test.js:101,154`、`stage7_2/test_pet7_2_ui.py:168`、`stage7_3/pet7_3_core_test.js:355-361`、`stage7_3/test_pet7_3_ui.py:213`、`stage8_2/pet8_2_core_test.js:118-124`、`stage8_2/test_pet8_2_ui.py:163,303`、`stage9_2/stage9_2_core_test.js:100-108`、`stage10_2/test_stage10_2_controls_ui.py:22,75`、`stage11_1/test_stage11_1_pet_ui.py:44,70` 等。设计使用“stage10_4/...、stage10_6/... 等”及“既有精确键测试同步”，但 Test Plan TC-20 `:129-132` 与 §2 测试资产 `:49` 未列出这些文件。建议在 TC-20 列全受影响文件并保持“仅最小同步、不删除/弱化既有断言”的约束。

### N-05 [NON-BLOCKING] V3 非阻断残留与少量文档口径未一并清理

- F-08 残留：§3.2 `:110` 仍写“键 `userID`、条目带 `OrgID`、每用户最多 3 条”，§3.4 `:166` 写“按 `userID` 存 `map`…不同 `orgID` 视为独立条目”，与 §5 `:273`“按 org+user 隔离”表述不一致；TC-04/05 未覆盖跨组织共享容量/TTL。
- F-09 残留：§3.8 `:228`“取出即清空”与 §4.3 `:258`“取第一条展示”仍不一致，TC-10 仅覆盖 1 条。
- F-10 残留：§3.3 `:135,139` 仍将 `admin` 列为服务端 `module` 枚举且未写明服务端拒绝，未定义各 `objectType` 的 `objectId` 正则/`module=admin` 拒绝/专用严格 decoder 位置；§3.1 仍无独立整理器关闭字段（§9/测试计划“可配置关闭整理”无对应配置）；§6 `:283`“三层独立关闭”与触发门禁矩阵仍不完整。
- F-11 残留：§3.4 `:168` `takeWorkingMemoryPrompt` 与 §3.5 `:181`/§3.7 `:220`/TC-15 `petWorkingMemoryPrompt` 命名仍不统一；§3.2 `:109`/Discovery `:36` 仍引用过期行号 `aitools.go:1956`（实际当前 `InsertInboxMessage` 调用点在 `internal/server/aitools.go:1972`）；“最近桌宠对话摘录（最多 6 条）”的存储载体/TTL/清理/与 §6 “不采集聊天正文”的边界仍欠定义；视图名 `FileViewer`、`PipelineRunView`（实际路由组件为 `PipelineRunsView.vue`）与 `/settings`（无对应路由）需校正；`streamAIChatRefine` 的 `aichat.go:632-634` 建议加 `req.Pet` 防御。
- Manifest 元数据：摘要表 `:25-27` 标 V4，但产物详情 `:69,76,91,98,113,120` 仍为 V2/旧备注；Discovery 首屏 `:6` 仍写“V2”。属文档一致性，非功能阻断，但与 F-05 一并修正更清晰。

## 结论与批准/授权建议

### 整体结论

**FAIL**（`BLOCKING` 2 项：**F-05 未关闭残留**、**N-01**；`NON-BLOCKING`：N-02 ~ N-05）。

- **F-01 已关闭**：`toolGrant.AllowedTools` 作为独立字段的前置拒绝规则可同时覆盖 `NeedApproval=false` 写工具与 Profile 外工具，且 `AllowedTools==nil` 保持 12-0a/12-0b（含现有 pipeline/agent grant、既有授权矩阵）行为不变；Test Plan TC-08/TC-19 覆盖到位。
- **F-02 已关闭**：零值 grant 判空可消除 `execChatTool` 清理后污染普通 chat 审批的问题，现有测试兼容，修复点明确。
- **F-03 / F-04 主方向已关闭**：`AddMemoryIfAbsent` + pet 整理器来源校验可防止桌宠写入覆写非 pet 记忆；`req.Pet` 跳过 auto 抽取的改造点在 `aichat.go:247-249` 可定位，单飞与触发条件有定义；**但普通对话 auto 抽取仍可修改/删除/改源 `source=pet`（N-01），使来源隔离闭环不成立**。
- **F-06 / F-07 已关闭（设计层面）**：`attention` 已贯穿 `PET_FEATURE_KEYS`/`FeatureFlags`/`PetFeatureConsent`/`PetRuntimeHost`/`PetLayer`，路由动态 id 与 `/admin` 敏感边界已按真实代码修正；余下为受影响测试清单与命名细节（非阻断）。
- **F-05 未关闭（阻断）**：范围调整仅写入 Design §7、Discovery §4 与 Manifest 摘要，文档内其他位置与 `DEL-047` 仍保留“不修改/不纳入既有未提交改动”的相反约束，且尚无用户新决策覆盖 `DEL-047`；这属于实施边界与治理约束的等价冲突。

### 是否可以进入用户批准与实施授权

- **不可直接进入用户批准**：当前 V4 仍存在 F-05 文档/治理冲突及 N-01 来源隔离阻断，设计包不应被视为可批准状态；需先修订（清理 F-05 矛盾并通过用户 Decision Record 明确范围变更；修复 N-01 或明确改变验收定义并经用户确认）后再复审。
- **不得进入实施授权**：在阻断项关闭、复审通过及用户另行明确批准设计并单独授权实施前，禁止任何源码/测试/配置/`CHANGELOG` 实施、测试执行、提交/推送/部署；本阶段原有 `DEL-051` 也明确不包含实施授权。
- **审查结论性质**：本报告仅为独立设计审查结论，**不等同于设计批准，也不等同于实施授权**。即使后续复审结论为 PASS/CONDITIONAL PASS，仍需用户分别完成设计批准、范围变更决策与实施授权（以及如需要的 `L2-TEST-EXEC` 等操作类别授权）。
- **报告自身状态**：仅创建本审查报告文件；未修改 `MANIFEST.md` 或其他治理文档（包括未将 `DEL-080` 状态从 `NOT_CREATED` 更新），如 Maintainer 需要登记本报告，应由具备相应 `L2-DOC` 授权者在后续处理。
