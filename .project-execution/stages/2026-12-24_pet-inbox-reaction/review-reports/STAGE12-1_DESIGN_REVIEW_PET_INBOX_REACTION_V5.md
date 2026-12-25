# STAGE12-1 独立设计审查报告（第 3 轮 / V5）

## 首屏摘要（面向人）

- **一句话结论**：**FAIL**。V5 已真实关闭第 2 轮的两项阻断——**F-05**（用户范围授权 `DEL-079` 覆盖 `DEL-047` 旧约束，Design/Discovery/Manifest 主体表述已统一）与 **N-01**（`aimemory_extract.go` 对 `source=pet` 的 auto add/update/delete 双向来源保护已写清、可实现且 TC-17 覆盖）；F-01/F-02/F-03/F-04/F-06/F-07 仍保持关闭。但复核“其他写入路径”时发现 **1 项新的 BLOCKING（N-06）**：既有 `remember` / `update_memory` / `forget` 三个工具（普通 chat/job 可用、`NeedApproval=false`）仍能无来源校验地覆写/改写/删除 `source=pet` 记忆——其中 `remember` 走 `AddMemory` 的 `ON CONFLICT DO UPDATE` 会把同内容 pet 记忆的 `source` 静默改成 `chat/job`，与 Design V5 §3.6“pet 与 auto/chat/job/manual 双向来源隔离”的表述直接冲突；`update_memory`/`forget` 又可经 `recall` 返回的 pet id 修改/删除 pet 记忆，设计未定义策略。另有多项非阻断文档/实现细节残留。
- **当前状态**：已只读审查 Manifest V5、Discovery V5、Design V5、Test Plan V5、`DEL-047`/`DEL-051`/`DEL-079` 与当前工作区真实源码；**未运行 Go/前端测试或构建，未修改任何源码、测试、配置、被审查文档或既有报告**，仅创建本报告文件。
- **需要设计方/用户做什么**：
  1. 解决 N-06：将“来源隔离”闭环扩展到其余非 pet 写入路径（至少 `execRemember` 的 `AddMemory` 冲突路径不得改写 `source=pet`；对 `update_memory`/`forget` 明确禁止或允许策略并写入设计/验收/测试）；若产品上确实允许普通 AI 工具管理 pet 记忆，则必须收窄“双向来源隔离”表述并在用户确认后同步修改验收与 TC-17；
  2. 清理非阻断残留（V4/V2 过时版本文字、Discovery V5 变更记录与正文不一致、测试资产文件名、`cloneToolGrant` 未列等）后再做下一次复审；
  3. **本审查结论不等于设计批准，也不等于实施授权。**
- **阻断项速览**：N-06 其他写入路径（`remember`/`update_memory`/`forget`）仍可覆写/修改/删除 `source=pet` 记忆，来源隔离未真正双向闭合。

> Deliverable ID：`DEL-081`
> Stage ID：`stage12-1` / Task ID：`TASK-001`
> 日期：2026-12-24
> 类型：`DESIGN_REVIEW`（第 3 轮）
> 审查对象版本：V5（设计包）
> 审查结论：**FAIL**
> 审查结论 ≠ 设计批准 ≠ 实施授权

## 元数据

| 字段 | 值 |
|---|---|
| Deliverable ID | `DEL-081` |
| Stage ID / Task ID | `stage12-1` / `TASK-001` |
| 日期 | 2026-12-24 |
| Artifact Type | `DESIGN_REVIEW`（第 3 轮独立设计审查） |
| Reviewer | 独立 Reviewer（未参与 `stage12-1` 设计、实施、测试设计、前序决策或文档修订） |
| 审查方式 | 只读静态审查（文档 + 当前工作区真实源码核对）；未运行测试/构建/服务 |
| 输出文件 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/review-reports/STAGE12-1_DESIGN_REVIEW_PET_INBOX_REACTION_V5.md` |
| 报告版本 | V1 |
| 当前门禁状态 | 设计未批准、实施未授权、测试未执行；本报告不改变任何批准/授权状态 |

**Reviewer 独立性声明**：本人未参与 `stage12-1` 的设计、实施、测试设计、前序决策或任何文档修订，也未参与第 1/2 轮审查之后的修订工作。本报告仅依据仓库内只读文档与当前工作区代码完成。除创建本报告文件外，未写入或修改任何源码、测试、配置、被审查文档或既有报告（包括未更新 `MANIFEST.md` 的 `DEL-081` 状态）；未执行会改变仓库或运行状态的命令；未执行 Go/前端测试或构建。审查结论不构成对设计或实施的批准/授权。

## 审查对象版本与路径

| 对象 | Deliverable | 版本 | 路径 |
|---|---|---|---|
| Manifest | — | V5 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/MANIFEST.md` |
| 第 1 轮审查报告 | `DEL-078` | V1 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/review-reports/STAGE12-1_DESIGN_REVIEW_PET_INBOX_REACTION_V3.md` |
| 第 2 轮审查报告 | `DEL-080` | V1 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/review-reports/STAGE12-1_DESIGN_REVIEW_PET_INBOX_REACTION_V4.md` |
| 范围授权 | `DEL-079` | V1 / `DEC-20261224-024` | `.project-execution/stages/2026-12-24_pet-inbox-reaction/decisions/STAGE12-1_DECISION_RECORD_SCOPE_UPDATE_V1.md` |
| 决策记录（范围） | `DEL-047` | V1 / `DEC-20261224-013` | `.project-execution/stages/2026-12-24_pet-inbox-reaction/decisions/STAGE12-1_DECISION_RECORD_PET_INBOX_REACTION_SCOPE.md` |
| 决策记录（范围扩展） | `DEL-051` | V1 / `DEC-20261224-014` | `.project-execution/stages/2026-12-24_pet-inbox-reaction/decisions/STAGE12-1_DECISION_RECORD_PET_INBOX_REACTION_SCOPE_EXPANSION.md` |
| Discovery | `DEL-048` | V5 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/discovery/STAGE12-1_DISCOVERY_PET_INBOX_REACTION.md` |
| Design | `DEL-049` | V5 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/design/STAGE12-1_DESIGN_PET_INBOX_REACTION.md` |
| Test Plan | `DEL-050` | V5 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/test-plans/STAGE12-1_TEST_PLAN_PET_INBOX_REACTION.md` |
| 代码基线 | — | HEAD `3f6fc63` + 工作区既有未提交改动（只读核对） | `/data/workspace/workbench` |

### 只读核对的关键代码范围

- 后端记忆：`internal/server/aimemory.go`、`internal/server/aimemory_extract.go`、`internal/server/aimemory_extract_test.go`、`internal/db/memories.go`、`internal/db/memories_test.go`、`internal/db/migrations/000021_memories.up.sql`
- 后端工具与对话：`internal/server/tool_registry.go`、`internal/server/tool_registry_test.go`（既有断言位置）、`internal/server/ai.go`、`internal/server/aichat.go`、`internal/server/aijob_agent.go`、`internal/server/aitools.go`、`internal/server/aijob_trigger.go`
- 前端：`frontend/src/platform/events/types.ts`、`frontend/src/living-pet/runtime/FeatureFlags.ts`、`frontend/src/living-pet/runtime/PetFeatureConsent.ts`、`frontend/src/components/pet/PetLayer.vue`（consent 段）、`frontend/src/living-pet/awareness/RouteObserver.ts`、`frontend/src/living-pet/awareness/routeEligibility.ts`、`frontend/src/router/index.ts`、`frontend/src/views/` 目录、既有前端精确键测试位置

## 方法与限制

### 方法

1. **逐条关闭核对**：以 `DEL-080` 的 F-05、N-01 为必查项，对照 V5 Design/Discovery/Manifest/Test Plan/`DEL-079`/`DEL-047`，并复核 F-01/F-02/F-03/F-04/F-06/F-07 仍关闭与是否引入新矛盾。
2. **真实代码冲突核对（只读）**：
   - `AddMemory` 的 `ON CONFLICT DO UPDATE` 语义与 `memories` 唯一约束；`GetMemory`/`UpdateMemory`/`DeleteMemory`/`SearchMemories`/`ListMemories`；
   - `applyMemoryOps` 现有 add/update/delete 路径与 `AddMemoryIfAbsent` 设计一致性；
   - 全部 `AddMemory`/`UpdateMemory`/`DeleteMemory` 调用方（`aimemory.go`、`aimemory_extract.go`）以排查绕过路径；
   - `remember`/`update_memory`/`forget` 工具注册、`NeedApproval`/`Access`、授权判定（`tool_registry.go`）、`recall` 返回字段；
   - `toolGrant`/`authorizeTool`/`cloneToolGrant`/`currentToolGrantFromIris` 与 `aiChatAgentWith`/`execAgentTool`/`runToolWithApproval`/`execChatTool`；
   - `aichat.go` 两处 `asyncExtractMemories` 调用点；
   - 前端 `PET_FEATURE_KEYS`/`PET_FEATURE_CONSENT_KEYS`、`RouteObserver`/`routeEligibility`、视图/路由命名。
3. **阻断分级**：`BLOCKING` 采用“具体失败场景/权限/隐私/等价冲突/证据不足/验收不可验证”口径；`NON-BLOCKING` 为文档一致性、实现细节、既有非阻断残留。

### 执行的只读命令

- `git status --short`、`git log -1 --oneline`、`ls`：确认工作区未提交改动、HEAD 与报告目录。
- `grep -rn`、`sed -n`、`Read`：读取文档、源码与既有测试片段。
- **未执行** `go test`、`go build`、`npm run build`、前端测试、服务启动或任何写操作（本报告文件除外）。

### 限制

- 本次为**静态审查**：不验证真实模型输出、运行时并发时序、浏览器交互或测试通过情况。
- 工作区存在既有未提交改动（`AiChat.vue`、`PetLayer.vue`、`PetBehaviorPolicy.ts`、`scales.css`、`STAGES.md`、若干测试，以及未跟踪的 `usePetChat.ts`、stage11_1 测试等）；本审查按当前文件状态核对，不评审其质量、不修改任何文件。
- V5 中 `pet_reactor.go`、`pet_attention.go`、`pet_memory.go`、`AttentionObserver.ts`、`usePetFocus.ts` 与 `AddMemoryIfAbsent` 为待新增/待实现，本报告只审查其设计契约与现有代码对接可行性。

## F-05 与 N-01 关闭核对

### F-05 [已关闭] 范围授权已真实覆盖旧约束，主体表述统一

- **用户授权真实存在且明确覆盖旧约束**：`DEL-079`（`STAGE12-1_DECISION_RECORD_SCOPE_UPDATE_V1.md:5,29-32`）写明“覆盖的旧约束：`DEL-047`（`DEC-20261224-013`）与 Discovery/Manifest 中‘既有未提交桌宠聊天改动不纳入本阶段/不修改’的表述”，纳入范围列明 `PetLayer.vue`、`usePetChat.ts`、`AiChat.vue` 以及扩展所需 `PetFeatureConsent.ts`、`FeatureFlags.ts`、`platform/events/types.ts`、相关核心视图与既有精确键测试；实施基线为当前工作区未提交内容增量修改；明确排除无关未提交文件与实施/提交/推送/部署授权。属于第 2 轮要求的“新 Decision Record 覆盖 `DEL-047`”。
- **Design V5**：§1.2（`STAGE12-1_DESIGN_PET_INBOX_REACTION.md:39`）已改为“除本阶段列明的桌宠聊天相关既有未提交文件（`PetLayer.vue`/`usePetChat.ts`/`AiChat.vue` 等，用户授权 `DEC-20261224-024` / `DEL-079` 纳入）外，不触碰其他未提交改动”；§7 范围更新（`:311`）与 `:313` 与之一致；§7 文件清单（`:303-308`）列出 `AiChat.vue`、`usePetChat.ts`、`PetLayer.vue`、`FeatureFlags.ts`/`types.ts`/`PetFeatureConsent.ts` 与核心视图。
- **Discovery V5**：首屏（`:13`）已改为“经用户授权（`DEC-20261224-024` / `DEL-079`）将下列桌宠聊天相关文件纳入本阶段增量修改范围，其他无关未提交改动不触碰”；§4（`:91`）同步为“V5 范围定稿”，不再保留“不修改”相反结论。`:26` 的“不评审工作区既有未提交改动”属于调查范围声明，不构成修改范围冲突。
- **Manifest V5**：首屏（`:8`）写明范围已按 `DEC-20261224-024`（`DEL-079`）纳入；`DEL-047` 详情 Purpose（`:44`）与 Blockers/Notes（`:56`）明确旧约束已被覆盖；`DEL-048`/`DEL-049`/`DEL-050` 详情（`:69,78,91,100,113,122`）版本/备注均更新为 V5。
- **历史文件 `DEL-047` 本体**：`:11,37` 仍保留原始“不修改、不纳入本阶段”文字，但作为历史决策记录由 `DEL-079:29` 明确列为“被覆盖的旧约束”，且 Manifest 的 `DEL-047` 详情已加覆盖说明，**不再构成未解决的范围冲突**。建议（非阻断）在 `DEL-047` 顶部或相关段落加一行“已被 `DEC-20261224-024` / `DEL-079` 覆盖”的指针，避免后续读者误读。

### N-01 [已关闭] `aimemory_extract.go` 双向来源保护完整、可实现且被 TC-17 覆盖

- **设计与真实代码一致**：`internal/server/aimemory_extract.go:176-230` 的 `applyMemoryOps` 当前对 `update` 直接 `UpdateMemory`（`:209`）、对 `delete` 直接 `DeleteMemory`（`:222`）、对 `add` 直接 `AddMemory`（`:185`）且无 `source` 校验；`internal/db/memories.go:67-78` 的 `ON CONFLICT(...) DO UPDATE SET source = excluded.source` 确实可把 `source=pet` 改写为 `auto`；`UpdateMemory`（`:110-165`）/`DeleteMemory`（`:262-270`）无来源检查；`SearchMemories`（`:177-213`）无来源过滤。V4 报告 N-01 的事实成立。
- **V5 设计补齐三个方向**（`STAGE12-1_DESIGN_PET_INBOX_REACTION.md:211`）：
  1. `update`/`delete` 执行前 `GetMemory(org,user,id)` 校验，`Source == "pet"` 一律跳过 → 与 `GetMemory` 现有签名（`db/memories.go:168-173`）一致、可实现；不存在时自然跳过，不影响非 pet 行为；
  2. `add` 改用 `AddMemoryIfAbsent`（`ON CONFLICT DO NOTHING`），若已存在且 `Source=="pet"` 跳过，不覆写 `source/tags/kind/pinned` → 与新增方法签名 `(id, inserted, err)` 和 `UNIQUE(org_id,user_id,content_hash)`（`000021_memories.up.sql:18`）一致；
  3. 若已存在为非 pet 来源，保持既有 `AddMemory` upsert 行为不变 → 即实现上在 `inserted=false` 时 `GetMemory` 检查来源：pet 跳过、非 pet 再走既有 `AddMemory`，可实现且与既有测试（`aimemory_extract_test.go:72-162` 的 add/update/delete 行为、非 pet 回归）兼容。
- **测试计划覆盖**：TC-17（`STAGE12-1_TEST_PLAN_PET_INBOX_REACTION.md:116`）明确断言 auto `update/delete` 对 pet id 无修改、auto `add` 同内容 pet 跳过不覆写、auto 对非 pet 行为回归；§2 测试资产（`:49`）与 Design §7（`:299`）同步列入自动抽取保护文件；验收 §8.7（`:323`）与 Design §7（`:299`）同步更新。
- **非阻断残留**：
  - Discovery V5 变更记录（`STAGE12-1_DISCOVERY_PET_INBOX_REACTION.md:112`）声称“补充 auto 抽取来源隔离相关事实”，但正文并无新增段落说明该现状（仅 `:81` 提到 `aimemory_extract.go` 存在；N-01 事实只在变更记录里出现），建议补一条 §6/§2.4 事实或修改变更记录措辞。
  - 测试资产写 `internal/server/aimemory_test.go`（Test Plan `:49`、Design `:299`、Manifest `:122`），但现有自动抽取测试实际在 `aimemory_extract_test.go`；虽同包可追加，建议对齐到 `aimemory_extract_test.go` 避免歧义。
  - `AddMemoryIfAbsent` 用 `RowsAffected()` 判定 `inserted`（避免 `LastInsertId()` 在 `DO NOTHING` 路径返回陈旧 rowid）这一 V4 N-02 建议未被 V5 明文采纳，建议在实现时明确并补断言。
  - 候选取自 `SearchMemories` 仍会把 `source=pet` 记忆（含 id）带入普通对话抽取 prompt；服务端跳过已保证不被改写，但可考虑在候选阶段排除 pet（非阻断优化，减少无效 op 与 prompt 噪声）。

## 前序问题与 F-01/F-02/F-03/F-04/F-06/F-07 复核

| 编号 | 复审结论 | 证据 |
|---|---|---|
| F-01 | **仍关闭（设计层面）** | Design §3.5 `:184-190` 保留 `toolGrant.AllowedTools` 前置拒绝规则（先于 `NeedApproval`）；`tool_registry.go:304-365` 现有 `toolGrant`/`cloneToolGrant` 与 `:324-344` 授权顺序支持该扩展；TC-08 `:79-84`、TC-19 `:126-129` 覆盖 `create_task/remember/update_memory/forget` 等无审批写工具与 Profile 外工具。V5 未改动该设计，无新矛盾。 |
| F-02 | **仍关闭（设计层面）** | Design `:189,219,223` 保留零值 grant 视为不存在与 `runToolWithApproval` 优先当前 grant/`Deny` 直返；`ai.go:1264-1272`（`execChatTool` 执行后写 `toolGrant{}`）与 `tool_registry.go:516-531`（`currentToolGrantFromIris` 零值判定点）一致；TC-18 `:123` 覆盖复合工具后再审批回归。 |
| F-03 | **仍关闭（主方向）** | Design `:206-210` 桌宠 add 用 `AddMemoryIfAbsent`、同内容非 pet 跳过、update/delete 仅 pet；`db/memories.go:67-78` 的 upsert 风险与 `000021_memories.up.sql:18` 唯一约束明确；TC-17 `:111-115` 覆盖。**但其他非 pet 写入路径仍有绕过（见 N-06）**。 |
| F-04 | **仍关闭（主方向）** | Design `:199-203,222` 保留 `req.Pet` 跳过 `asyncExtractMemories`、只走 `asyncOrganizePetMemory` 单飞；`aichat.go:248`（正常完成）与 `:633`（refine 路径）是两处调用点，`aichat.go:109` 的 `req.Reasoning && !prep.toolsOn` 在 `prep.toolsOn=true` 下不可达；TC-18 `:122` 断言。非阻断残留：`:633` 建议加 `req.Pet` 防御（V4 N-05 未改）。 |
| F-05 | **已关闭** | 见上节（`DEL-079` + Design `:39,311` + Discovery `:13,91` + Manifest `:8,44,56`）。仅余过时版本文字（非阻断，见 N-07）。 |
| F-06 | **仍关闭（设计层面）** | Design `:235-239,307` 保留 `PET_FEATURE_KEYS`/`FeatureFlags`/`PetFeatureConsent`（key/state/EMPTY_STATE/normalize/provider）与 `PetLayer` 经 consent port 读写四处接入；真实代码 `types.ts:123`（现 7 键）、`FeatureFlags.ts:19-29,55-64`、`PetFeatureConsent.ts:6-28,61-125`、`PetLayer.vue:300-350` 一致；TC-20 `:131-134` 覆盖。非阻断残留：既有精确键测试清单仍不完整（N-07/旧 N-04）。 |
| F-07 | **仍关闭（设计层面）** | Design `:244-248,308` 保留路由模板仅给 module、动态 id 只由 `usePetFocus` 适配器提供、独立敏感表拒绝 `/admin` 等；真实代码 `RouteObserver.ts:1-3,18-23,31-60` 明确不读 query/params，`routeEligibility.ts:9-16` 现放行 `/admin`，`router/index.ts:155` 有 `/admin` 重定向，`types.ts`/路由一致。非阻断残留：视图名 `FileViewer`/`PipelineRunView` 实际为组件名、`/settings` 无对应路由（旧 N-05 未清）。 |

## 新发现问题

### N-06 [BLOCKING] 其他非 pet 写入路径仍可覆写/修改/删除 `source=pet` 记忆，来源隔离未真正双向闭合

**证据**

1. **`remember` 工具会静默改写 `source=pet`**：`internal/server/aimemory.go:169-196` 的 `execRemember` 在 `:185-191` 调用 `s.db.AddMemory(... Source: "chat" 或 "job")`；`internal/db/memories.go:67-78` 的 `AddMemory` 使用 `ON CONFLICT(org_id,user_id,content_hash) DO UPDATE SET kind=excluded.kind, tags=excluded.tags, source=excluded.source, source_ref=excluded.source_ref, pinned=..., updated_at=...`。因此当普通对话（或任务）的 `remember` 写入与某条 `source=pet` 记忆规范化后正文相同的内容时，该 pet 行的 `source` 会被改为 `chat`/`job`、`source_ref` 清空、`kind/tags/pinned` 被覆盖。`remember` 在 `toolMetaByName` 中为 `Group="memory", Access=write`（`tool_registry.go:84`），且未设置 `NeedApproval`，在普通 chat 下按 `authorizeTool` 的 `!tool.NeedApproval → Allow`（`tool_registry.go:328-330`）可直接执行。
2. **`update_memory` / `forget` 可按 id 修改/删除 pet 记忆**：`execUpdateMemory`（`aimemory.go:198-240`）在 `:226` 直接 `UpdateMemory`，`execForget`（`:265-278`）在 `:270` 直接 `DeleteMemory`，二者均无 `source` 校验；`db/memories.go:110-165` 的 `UpdateMemory` 与 `:262-270` 的 `DeleteMemory` 也不检查来源。`recall`（`aimemory.go:242-263`）通过 `SearchMemories`（`db/memories.go:177-213`，无来源过滤）返回全部记忆的 `id`（且不返回 `source` 供模型区分），普通 chat 模型可取得 pet 记忆 id 后发起 `update_memory`/`forget`；这两工具同样 `NeedApproval=false`，在普通 chat 可直接执行。
3. **全部写入调用方核对**：全仓 `AddMemory` 调用方仅 `aimemory.go:189`（remember）、`aimemory_extract.go:185`（auto 抽取）及测试；`UpdateMemory`/`DeleteMemory` 调用方仅 `aimemory.go:226,270`（update_memory/forget）、`aimemory_extract.go:209,222`（auto 抽取）及测试。V5 只对 `aimemory_extract.go` 做了来源保护（Design `:211`、§7 `:299`、TC-17 `:116`），**未涉及 `aimemory.go`**。
4. **设计表述与验收冲突**：Design §3.6 `:211` 结论为“从而 `pet` 与 `auto/chat/job/manual` 双向来源隔离”，§8.7 `:323` 为“来源隔离……双向隔离”；但 `remember`（`chat`/`job`）与 `update_memory`/`forget`（`chat`/`job`）仍能改写/删除 pet 来源，表述不成立。Design §3.6 `:212` 仅声明“长期记忆管理与删除仍走系统既有 `memories` 能力（用户可查看/删除）”，并未说明 AI 工具 `remember`/`update_memory`/`forget` 作用于 pet 记忆的策略。
5. **测试计划未覆盖**：Test Plan TC-17（`:116`）只覆盖 `applyMemoryOps`（auto 抽取）对 pet 的保护，无 `remember`/`update_memory`/`forget` 对 pet 记忆的断言。

**失败场景（具体）**

1. 桌宠整理器写入 `source=pet` 记忆“用户周报周四发”。随后用户在普通 AI 对话中让助手记住“用户周报周四发”（或模型判断值得记而调用 `remember`）；`AddMemory` 命中同一 `content_hash`，把该行 `source` 从 `pet` 改为 `chat`、清空 `source_ref` 并覆盖 `kind/tags/pinned`。桌宠整理器以 `Source == "pet"` 过滤候选，此后不再看到该条目，来源隔离被破坏（与 N-01 场景 2 同类）。
2. 普通 AI 对话先 `recall` 得到包含 pet 记忆的 id 列表（无 `source` 字段），模型按“记忆过时/合并”调用 `update_memory` 改正文或 `forget` 删除，pet 记忆被非 pet 路径改写/删除。

**影响**

- 与 Design V5 自身“双向来源隔离”、验收 §8.7 及“桌宠来源独立整理”的核心承诺冲突；属于与 F-03/N-01 同类的静默来源覆盖/数据归属破坏。
- TC-17 无法证明来源隔离在系统全部写入路径上成立；若后续实现只改 `aimemory_extract.go`，普通 chat 仍是 pet 来源的旁路写入口。
- 现有设计已把 `remember`、`update_memory`、`forget` 列入普通 chat 工具（`allTools`/Profile）且为无审批工具，问题在真实用户路径上可达。

**建议**

1. **必须先在设计中明确统一规则**（二选一）：
   - **方案 A（推荐，保持双向隔离）**：`execRemember` 改用“存在同内容且 `source=pet` 时不改写其 `source/tags/kind/pinned`（跳过或仅更新非来源字段）”的路径（可复用 `AddMemoryIfAbsent` + `GetMemory` 判定，或新增保留来源的 upsert helper；保留非 pet 记忆既有 upsert 行为以兼容 `TestAddMemoryDedup`）；`execUpdateMemory`/`execForget` 在处理 `id` 前用 `GetMemory` 校验，对 `source=pet` 返回明确错误或与用户确认策略（若产品允许显式删除，需单独定义且不静默、不放开自动改写）。
   - **方案 B（收窄定义）**：若产品确实认为“普通 AI 工具与用户一样可管理全部来源记忆”，则删除/收窄 Design §3.6“pet 与 auto/chat/job/manual 双向来源隔离”及 §8.7 表述，明确只有 auto 抽取与桌宠整理器互相隔离、显式 `remember/update_memory/forget` 可管理 pet 记忆，并经用户确认后同步修改验收与测试。
2. 在 §7 实施文件清单加入 `internal/server/aimemory.go`（及对应测试），在 TC-17 增加 `remember` 同内容 pet 不覆写来源、`update_memory`/`forget` 对 pet id 按既定策略处理的断言；若选方案 B，则增加明确允许/记录该行为的用例。
3. 建议同时确认 `tool_registry_test.go`/`aimemory_test.go` 既有断言不因方案 A 破坏（`TestAddMemoryDedup` 对非 pet 的 upsert 语义保持）。

### N-07 [NON-BLOCKING] 文档版本/一致性残留与测试资产细节

- **过时版本文字**：Design V5 首屏 `:7` 仍写“审阅本设计 V4 与测试计划 V4”，`:11-13` 标签仍写“（V4）”；Discovery V5 首屏 `:6` 仍写“（V2：补充主动感知与记忆事实）”（第 2 轮 N-05 已指出）。属文档一致性，建议统一为 V5/更新当前状态。
- **Discovery V5 变更记录与正文不一致**：`STAGE12-1_DISCOVERY_PET_INBOX_REACTION.md:112` 声称补充 auto 抽取来源隔离事实，但正文无对应新增事实段落（见 N-01 非阻断残留）。
- **测试资产文件名**：Test Plan `:49` 与 Design `:299` 写 `internal/server/aimemory_test.go` 覆盖 auto 抽取保护，现有自动抽取测试实际在 `aimemory_extract_test.go`；建议对齐。
- **旧 N-02/N-03/N-04/N-05 残留（均未在 V5 清理，非阻断）**：
  - `AddMemoryIfAbsent` 未写明用 `RowsAffected()` 判定插入与复用 `normalizeMemoryKind`/`memoryHash`/正文截断；
  - Design §7 `:295` 未点名 `cloneToolGrant`/`restrictGrant` 复制 `AllowedTools`（`tool_registry.go:359-365` 目前只复制旧字段）；PetMind 有 `execAgentTool` 的 ToolNames 校验兜底（`aijob_agent.go:290-294`），不致越权但会削弱 §8.3/TC-16 对“grant 经 authorizeTool 校验”的证明；
  - 前端既有精确键测试清单仍只写 `stage10_4/...`、`stage10_6/...` 等（Design `:239`、Test Plan `:50,132`），实际还有 `frontend/tests/pet/legacy/stage7_2/...:101`、`stage7_3/...:355`、`stage8_2/...:118`、`stage9_2/...:101`、`stage10_2/...`、`stage11_1/...` 等精确断言位置，建议列全；
  - F-08/F-09/F-10/F-11 残留：§3.2 `:110` / §3.4 `:166` 仍写按 `userID` 存（与 §5 `:274` org+user 隔离不一致）；§3.8 `:229`“取出即清空”与 §4.3 `:259`“取第一条展示”仍不一致；§3.3 `:135-139` 仍将 `admin` 列为服务端枚举且未写明服务端拒绝及 `objectId` 精确格式，§3.1 无独立整理器关闭字段，§6 `:284`“三层独立关闭”与门禁矩阵仍不完整；§3.4 `:168` `takeWorkingMemoryPrompt` 与 §3.5 `:181`/§3.7 `:221` `petWorkingMemoryPrompt` 命名不统一；`ChangedAt` 判据、最近桌宠对话摘录载体/TTL 未定义；Design `:109`/Discovery `:36` 仍引用过期行号 `aitools.go:1956`（实际 `InsertInboxMessage` 在 `internal/server/aitools.go:1972`、`aijob_trigger.go:114,128`）；视图名 `FileViewer`/`PipelineRunView`（实际视图为 `IndexView.vue`/`PipelineRunsView.vue`，`FileViewer`/`PipelineRunView` 为组件）与无对应路由的 `/settings` 建议校正。

## 结论与批准/授权建议

### 整体结论

**FAIL**（`BLOCKING` 1 项：**N-06**；`NON-BLOCKING`：N-07 及 V4 遗留 N-02~N-05 残留）。

- **F-05 已关闭**：`DEL-079` 真实覆盖 `DEL-047` 的旧约束，Design §1.2/§7、Discovery 首屏/§4、Manifest 首屏与 `DEL-047` 详情已统一；`DEL-047` 本体保留原文但已被 `DEL-079` 明确列为被覆盖约束且 Manifest 已注明，不构成未解决冲突。
- **N-01 已关闭**：`aimemory_extract.go` 的 auto add/update/delete 对 `source=pet` 的保护完整、与现有 `applyMemoryOps`/`AddMemoryIfAbsent`/`GetMemory` 契约一致，TC-17 覆盖到位。
- **F-01/F-02/F-03/F-04/F-06/F-07 仍关闭（设计层面）**，V5 未在这些条目上引入新矛盾。
- **N-06 为阻断**：来源隔离只覆盖了 auto 抽取与桌宠整理器两端；普通 chat 的 `remember`（`AddMemory` upsert）仍能静默把 `source=pet` 改写为 `chat/job`，`update_memory`/`forget` 仍能按 id 修改/删除 pet 记忆且设计未定义策略，与 §3.6“pet 与 auto/chat/job/manual 双向来源隔离”及 §8.7 承诺冲突，TC-17 未覆盖。

### 是否可以进入用户批准与实施授权

- **不可直接进入用户批准**：N-06 未关闭，设计包不应被视为可批准状态；需先按上述方案 A/B 明确并落地其余写入路径的来源隔离策略（同步更新 Design §3.6/§7/§8、Test Plan TC-17/资产），清理非阻断残留后再进行下一轮独立复审。
- **不得进入实施授权**：在阻断项关闭、复审通过及用户另行明确批准设计并单独授权实施前，禁止任何源码/测试/配置/`CHANGELOG` 实施、测试执行、提交/推送/部署；`DEL-051`/`DEL-079` 均不含实施授权。
- **审查结论性质**：本报告仅为独立设计审查结论，**不等同于设计批准，也不等同于实施授权**。即使后续复审为 PASS/CONDITIONAL PASS，仍需用户分别完成设计批准与实施授权（以及如需要的 `L2-TEST-EXEC` 等操作类别授权）。
- **报告自身状态**：仅创建本审查报告文件；未修改 `MANIFEST.md` 或其他治理文档（包括未将 `DEL-081` 状态从 `NOT_CREATED` 更新），如 Maintainer 需要登记本报告，应由具备相应 `L2-DOC` 授权者在后续处理。
