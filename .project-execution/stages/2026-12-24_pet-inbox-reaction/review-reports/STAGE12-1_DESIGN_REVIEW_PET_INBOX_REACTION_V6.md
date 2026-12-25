# STAGE12-1 独立设计审查报告（第 4 轮 / V6）

## 首屏摘要（面向人）

- **一句话结论**：**FAIL**。V6 已针对第 3 轮 `DEL-081` 的 **N-06** 补齐 `remember` / `update_memory` / `forget` 对 `source=pet` 记忆的 AI 工具侧保护，且与现有实现、返回结构及非 pet 测试兼容，**N-06 的 AI 写入绕过路径已实质关闭**；但核对“用户手动管理/删除接口保留”时发现 **1 项新的 BLOCKING（N-08）**：设计 §3.6/§8.7 与测试计划 TC-17 声称“长期记忆管理与删除仍走系统既有 `memories` 能力（用户可查看/删除）”“用户手动管理接口保留”“HTTP 记忆管理/删除（用户手动）”，而当前仓库**不存在**任何面向用户的记忆查看/管理/删除 HTTP API 或前端页面（`internal/server/routes.go` 无 memory 路由，`docs/LIVING_PET_ARCHITECTURE_V2.md:218,1181` 亦明确说明没有 REST 端点）。因此验收 §8.7 中“用户手动管理接口保留”不可验证，且 `update_memory`/`forget` 的错误文案 “or deleted by the user” 与实际能力不符。另有多项非阻断文档/测试资产残留（N-09、N-10）。
- **当前状态**：已只读审查 Manifest V6、Discovery V5、Design V6、Test Plan V6、`DEL-078`/`DEL-080`/`DEL-081`、`DEL-047`/`DEL-051`/`DEL-079` 与当前工作区真实源码；**未运行 Go/前端测试或构建，未修改任何源码、测试、配置、被审查文档或既有报告**，仅创建本报告文件。
- **需要设计方/用户做什么**：
  1. 解决 N-08：要么先确认并补充一条最小可用的用户侧记忆查看/删除路径（至少后端鉴权 API，是否需要页面另行决定），要么明确本阶段**不提供**用户手动删除 `source=pet` 记忆的能力，删除/修正 Design §3.6 `:215`、`:218`、§8.7 `:330`、工具错误文案与 Test Plan TC-17 `:117` 的“接口保留”表述，并更新验收标准；若选择不提供删除能力，应由用户确认接受该隐私/数据控制边界；
  2. 清理非阻断残留（Manifest/Design/Test Plan/Discovery 过时版本与阶段说明、测试资产文件名、`cloneToolGrant`/`AddMemoryIfAbsent` 实现细节等）后再做下一轮独立复审；
  3. **本审查结论不等于设计批准，也不等于实施授权。**
- **阻断项速览**：N-08 设计/测试计划依赖的“用户手动管理/删除 `memories` 接口保留”在真实代码中不存在，验收 §8.7 不可验证，且 AI 工具被禁止删除 `source=pet` 后用户侧无替代删除路径。

> Deliverable ID：`DEL-082`
> Stage ID：`stage12-1` / Task ID：`TASK-001`
> 日期：2026-12-24
> 类型：`DESIGN_REVIEW`（第 4 轮）
> 审查对象版本：V6（设计包）
> 审查结论：**FAIL**
> 审查结论 ≠ 设计批准 ≠ 实施授权

## 元数据

| 字段 | 值 |
|---|---|
| Deliverable ID | `DEL-082` |
| Stage ID / Task ID | `stage12-1` / `TASK-001` |
| 日期 | 2026-12-24 |
| Artifact Type | `DESIGN_REVIEW`（第 4 轮独立设计审查） |
| Reviewer | 独立 Reviewer（未参与 `stage12-1` 设计、实施、测试设计、前序决策或文档修订） |
| 审查方式 | 只读静态审查（文档 + 当前工作区真实源码核对）；未运行测试/构建/服务 |
| 输出文件 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/review-reports/STAGE12-1_DESIGN_REVIEW_PET_INBOX_REACTION_V6.md` |
| 报告版本 | V1 |
| 当前门禁状态 | 设计未批准、实施未授权、测试未执行；本报告不改变任何批准/授权状态 |

**Reviewer 独立性声明**：本人未参与 `stage12-1` 的设计、实施、测试设计、前序决策或任何文档修订，也未参与前三轮审查之后的修订工作。本报告仅依据仓库内只读文档与当前工作区代码完成。除创建本报告文件外，未写入或修改任何源码、测试、配置、被审查文档或既有报告（包括未更新 `MANIFEST.md` 中 `DEL-082` 的状态）；未执行会改变仓库或运行状态的命令；未执行 Go/前端测试或构建。审查结论不构成对设计或实施的批准/授权。

## 审查对象版本与路径

| 对象 | Deliverable | 版本 | 路径 |
|---|---|---|---|
| Manifest | — | V6 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/MANIFEST.md` |
| 第 1 轮审查报告 | `DEL-078` | V1 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/review-reports/STAGE12-1_DESIGN_REVIEW_PET_INBOX_REACTION_V3.md` |
| 第 2 轮审查报告 | `DEL-080` | V1 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/review-reports/STAGE12-1_DESIGN_REVIEW_PET_INBOX_REACTION_V4.md` |
| 第 3 轮审查报告 | `DEL-081` | V1 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/review-reports/STAGE12-1_DESIGN_REVIEW_PET_INBOX_REACTION_V5.md` |
| 范围授权 | `DEL-079` | V1 / `DEC-20261224-024` | `.project-execution/stages/2026-12-24_pet-inbox-reaction/decisions/STAGE12-1_DECISION_RECORD_SCOPE_UPDATE_V1.md` |
| 决策记录（范围） | `DEL-047` | V1 / `DEC-20261224-013` | `.project-execution/stages/2026-12-24_pet-inbox-reaction/decisions/STAGE12-1_DECISION_RECORD_PET_INBOX_REACTION_SCOPE.md` |
| 决策记录（范围扩展） | `DEL-051` | V1 / `DEC-20261224-014` | `.project-execution/stages/2026-12-24_pet-inbox-reaction/decisions/STAGE12-1_DECISION_RECORD_PET_INBOX_REACTION_SCOPE_EXPANSION.md` |
| Discovery | `DEL-048` | V5 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/discovery/STAGE12-1_DISCOVERY_PET_INBOX_REACTION.md` |
| Design | `DEL-049` | V6 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/design/STAGE12-1_DESIGN_PET_INBOX_REACTION.md` |
| Test Plan | `DEL-050` | V6 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/test-plans/STAGE12-1_TEST_PLAN_PET_INBOX_REACTION.md` |
| 代码基线 | — | HEAD `3f6fc63` + 工作区既有未提交改动（只读核对） | `/data/workspace/workbench` |

### 只读核对的关键代码范围

- 后端记忆：`internal/server/aimemory.go`、`internal/server/aimemory_extract.go`、`internal/server/aimemory_test.go`、`internal/server/aimemory_extract_test.go`、`internal/db/memories.go`、`internal/db/memories_test.go`、`internal/db/migrations/000021_memories.up.sql`
- 后端路由与工具：`internal/server/routes.go`、`internal/server/tool_registry.go`、`internal/server/ai.go`、`internal/server/aichat.go`、`internal/server/aijob_agent.go`、`internal/server/aipet.go`、`internal/server/aistate.go`
- 治理/架构文档：`docs/LIVING_PET_ARCHITECTURE_V2.md`（只读核对记忆管理接口现状）
- 前端：`frontend/src/platform/events/types.ts`、`frontend/src/living-pet/runtime/FeatureFlags.ts`、`frontend/src/living-pet/runtime/PetFeatureConsent.ts`、`frontend/src/living-pet/awareness/RouteObserver.ts`、`frontend/src/living-pet/awareness/routeEligibility.ts`（只读核对前序 F-06/F-07）；全前端检索未发现记忆管理/删除页面或 API 调用

## 方法与限制

### 方法

1. **逐条关闭核对**：以 `DEL-081` 的 N-06 为必查项，对照 V6 Design §3.6/§7/§8、Test Plan TC-17、Manifest 与真实代码，逐项检查 `remember`、`update_memory`、`forget` 的来源保护、返回结构与测试兼容性；同时复核 `DEL-078` F-01~F-07、`DEL-080` F-05/N-01 是否仍关闭以及 V6 是否引入新矛盾。
2. **全仓写入路径排查（只读）**：
   - 全仓 Go 源码搜索 `AddMemory`/`UpdateMemory`/`DeleteMemory`/`ListMemories`/`SearchMemories` 调用方，确认除测试外仅 `internal/server/aimemory.go` 与 `internal/server/aimemory_extract.go` 写 `memories`；
   - 核对 `internal/db/memories.go` 的 `AddMemory` upsert 语义、`GetMemory`/`UpdateMemory`/`DeleteMemory` 实现与 `000021_memories.up.sql` 唯一约束；
   - 核对 `routes.go` 全部 API 路由及前端是否存在记忆管理/删除 HTTP 入口；
   - 核对 `PetMind`/`pet` 聊天的工具 grant 与 `toolsForProfile("pet")` 范围，确认不会调用记忆写工具。
3. **阻断分级**：沿用前序报告口径：`BLOCKING` 为具体失败场景/权限/隐私/等价冲突/证据不足/验收不可验证；`NON-BLOCKING` 为文档一致性、实现细节、既有非阻断残留。

### 执行的只读命令

- `ls -la`、`git status --short`、`git log --oneline -5`：确认阶段目录、报告目录、工作区未提交改动与 HEAD。
- `grep -rn`、`sed -n`、`nl -ba`、`Read`：读取文档、源码、路由、测试断言与变更记录。
- **未执行** `go test`、`go build`、`npm run build`、前端测试、服务启动或任何写操作（本报告文件除外）。

### 限制

- 本次为**静态审查**：不验证真实模型输出、运行时并发时序、浏览器交互或测试通过情况。
- 工作区存在既有未提交改动（`AiChat.vue`、`PetLayer.vue`、`PetBehaviorPolicy.ts`、`scales.css`、`STAGES.md`、若干测试，以及未跟踪的 `usePetChat.ts`、stage11_1 测试等）；本审查按当前文件状态核对，不评审其质量、不修改任何文件。
- V6 中 `pet_reactor.go`、`pet_attention.go`、`pet_memory.go`、`AttentionObserver.ts`、`usePetFocus.ts` 与 `AddMemoryIfAbsent` 仍为待新增/待实现，本报告只审查其设计契约与现有代码对接可行性。

## N-06 与前序问题核对

### N-06 AI 工具侧关闭核对

#### 1. `remember`：`AddMemoryIfAbsent` + 冲突 pet 报错、非 pet 保持既有行为

- **设计规定**（Design V6 §3.6 `:212-216`）：`execRemember` 改用 `AddMemoryIfAbsent`；若同内容已存在且 `Source == "pet"`，返回结构化错误（如 `{"error":"a pet-sourced memory with the same content already exists"}`），不调用 `AddMemory` 覆盖；若已存在非 pet 来源，保持既有 `AddMemory` 行为以兼容既有测试；新内容正常写入 `source` 沿用现有默认（chat/job）。
- **真实代码核对**：
  - 当前 `internal/server/aimemory.go:169-196` 的 `execRemember` 在 `:185-191` 直接调用 `s.db.AddMemory(... Source: "chat"/"job")`；
  - `internal/db/memories.go:52-90` 的 `AddMemory` 在 `:70-75` 的 `ON CONFLICT(org_id, user_id, content_hash) DO UPDATE SET ... source = excluded.source ...` 确实会把同内容 `source=pet` 行改成 `chat`/`job`；V5 指出的 N-06 场景真实成立；
  - 设计新增的 `AddMemoryIfAbsent`（Design `:206-210`，实现约定见 `:207`）以 `ON CONFLICT DO NOTHING` 不修改既有行；`remember` 先 `AddMemoryIfAbsent` 再按现有行 `Source` 分支：pet 报错、非 pet 回落 `AddMemory` upsert，映射到现有代码可实现；
  - 返回结构与现有 `execRemember` 的 `map[string]any` 成功/错误模式一致；现有测试 `internal/server/aimemory_test.go:35-91`（非 pet remember/forget）与 `:94-179`（非 pet update）不依赖 pet 来源，保持兼容；`internal/db/memories_test.go:26-57` 的 `TestAddMemoryDedup` 直接测 `AddMemory` 非 pet upsert，设计保持不变。
- **结论**：设计层面关闭该绕过路径。非阻断实现细节：设计未明写 `AddMemoryIfAbsent` 用 `RowsAffected()` 判定插入/复用 `memoryHash`/截断/`normalizeMemoryKind`，实现时应明确（V4/V5 已提示，仍残留）。

#### 2. `update_memory` / `forget`：对 `source=pet` id 返回错误且不修改

- **设计规定**（Design V6 `:214`）：执行前 `GetMemory(org,user,id)`；若目标 `Source == "pet"`，返回错误 `{"error":"pet-sourced memories can only be managed by the pet organizer or deleted by the user"}`，不执行 `UpdateMemory`/`DeleteMemory`；非 pet 目标行为不变（含不存在 id 的既有错误语义）。
- **真实代码核对**：
  - 当前 `execUpdateMemory`（`internal/server/aimemory.go:198-240`）在 `:226` 直接 `UpdateMemory`，`execForget`（`:265-278`）在 `:270` 直接 `DeleteMemory`，均无来源检查；`UpdateMemory`（`internal/db/memories.go:110-165`）与 `DeleteMemory`（`:262-270`）也不检查来源；
  - `GetMemory`（`internal/db/memories.go:166-173`）按 `id + org + user` 查询，可用于来源校验；
  - 现有不存在 id 语义：`execUpdateMemory` 返回 `{"error":"memory not found"}`（`aimemory.go:232-233`），`execForget` 返回 `{"error":"memory not found"}`（`:274-276`）；设计明确“不存在 id 的既有错误语义不变”，实现时需在 `GetMemory` 返回 `sql.ErrNoRows` 时保持原路径/原错误，不引入新的错误文案；
  - 现有测试 `aimemory_test.go:35-91,94-179` 覆盖非 pet 的删除/不存在/重复/跨用户；设计不变，兼容。
- **结论**：设计层面关闭该绕过路径；返回结构符合现有工具约定。

#### 3. 全仓 AI 工具/路径排查（是否还有绕过）

- **全部 `memories` 写入调用方**：全仓 Go 源码（排除测试）调用 `AddMemory`/`UpdateMemory`/`DeleteMemory` 的只有：
  - `internal/server/aimemory.go`：`execRemember`（`:189`）、`execUpdateMemory`（`:226`）、`execForget`（`:270`）；
  - `internal/server/aimemory_extract.go`：`applyMemoryOps` 的 `add`（`:185`）、`update`（`:209`）、`delete`（`:222`）。
  - 未发现其他 HTTP handler、后台任务或工具直接写 `memories`；`memoryPreamble`（`aimemory.go:25-53`）只读并调用 `TouchMemories`（`memories.go:273-285`，仅累加 `hits`，不改内容/来源），`recall`（`aimemory.go:242-263`）只读。
- **`aimemory_extract.go`（N-01）**：Design V6 `:211` 保留 auto `update/delete` 跳过 `source=pet`、auto `add` 冲突 pet 跳过、非 pet 保持 `AddMemory` 行为；与 `applyMemoryOps` 现状一致，Test Plan TC-17 `:116` 覆盖。
- **`pet_memory.go`（待新增整理器）**：Design `:204,206-210` 规定 `update/delete` 校验 id 必须属于 `source=pet`；`add` 用 `AddMemoryIfAbsent`，同内容非 pet 跳过、pet 作为 update 候选；设计上不会写坏非 pet 或绕过来源隔离。
- **`pet` 聊天/PetMind 工具集**：Design §3.5 `:185-190` 与 §3.7 `:225-226` 规定 `allowedTools` 仅 `petTools()`（`toolsForProfile("pet")`），`remember`/`update_memory`/`forget` 不在集合内且由 `AllowedTools` 前置拒绝；`petGrant` 与 `ai.go` 的 `runToolWithApproval` 路径未发现能绕过到记忆写工具的通道。
- **结论**：在 AI 工具/后台整理器路径上，V6 未发现新的 `source=pet` 覆写/删除绕过；N-06 的 AI 侧关闭成立。

#### 4. “用户手动管理/删除接口保留”核对（未成立，见 N-08）

- Design V6 `:215` 写明“用户在前端/记忆管理接口主动删除自己的 pet 记忆不受此限制（用户所有权保留）”；`:218` 写明“长期记忆管理与删除仍走系统既有 `memories` 能力（用户可查看/删除）；本设计不新增独立记忆管理页面”；§8.7 `:330` 将“用户手动管理接口保留”写入验收；Test Plan TC-17 `:117` 也写“HTTP 记忆管理/删除（用户手动）不在此限制断言中”。
- 真实代码/文档核对：
  - `internal/server/routes.go:30-180` 注册的 API 路由中**没有任何** `memories`/memory 列表、删除或管理接口；`registerAIAPIRoutes`（`:103-165`）、`registerUserAPIRoutes`（`:45-101`）、`registerAdminRoutes`（`:167-181`）均无记忆管理路由；
  - 全仓搜索 `ListMemories`/`DeleteMemory` 等仅出现在 DB 实现与测试中，无 HTTP handler；`internal/db/memories.go:215` 的 `ListMemories` 注释“管理/预览用”但未暴露到路由；
  - 前端源码检索未发现记忆管理页面或调用 `/api/...memory...` 的代码；
  - `docs/LIVING_PET_ARCHITECTURE_V2.md:218` 明确：“没有面向用户查看/删除/授权长期记忆的独立 REST 端点（当前仅 AI 工具与 DB 方法……）”；`:1181` 同样写明“没有 REST 查看/删除/关闭 API”。
- **结论**：设计及测试计划关于“用户手动管理/删除接口保留/存在”的前提与当前仓库事实不符。N-06 的 AI 工具侧保护已关闭，但 N-06 方案中“or deleted by the user”的兜底、验收 §8.7 与 TC-17 的对应断言无法成立；列为新阻断 **N-08**。

#### 5. 测试计划与文件清单同步

- **已同步**：Design §7 `:306` 列入 `internal/server/aimemory.go`、`internal/server/aimemory_test.go`（N-06 保护）；§8.7 `:330` 加入“auto 抽取与助手 `remember`/`update_memory`/`forget` 均不得 update/delete/覆写 `source=pet` 记忆”；Test Plan TC-17 `:117` 加入 N-06 用例（`execRemember` 同内容 pet 报错且原行不变/无新行；`execUpdateMemory`/`execForget` 指向 pet id 报错且数据不变；非 pet 回归）；Test Plan 变更记录 `:167` 记录 V6/N-06。
- **未同步/误导性残留**（非阻断，详 N-09/N-10）：
  - Test Plan §2 测试资产 `:49` 将 `internal/server/aimemory_test.go` 标为“TC-17（auto 抽取对 source=pet 的保护）”，但现有 auto 抽取测试实际在 `internal/server/aimemory_extract_test.go:72-162`；Design §7 `:305` 也把 auto 保护文件写成 `internal/server/aimemory_test.go`，而 `aimemory_test.go` 既用于 auto 又用于助手工具 N-06，且未列出 `aimemory_extract_test.go`；
  - Test Plan 首屏 `:6` 仍写“测试设计 V5 完成（按 DEL-078/DEL-080 审查修订……）”，未更新到 V6/DEL-081/N-06；关键要点 `:11` 也未提 `remember/update_memory/forget` 保护；
  - TC-17 `:117` 提到不存在的“HTTP 记忆管理/删除（用户手动）”；TC-17 `:117` 对非 pet 回归仅写“既有行为回归通过”，未明确断言“非 pet 同内容 `remember` 仍走 `AddMemory` upsert 刷新 kind/tags/source”，而现有测试没有重复 `remember` 的专门用例（`aimemory_test.go:35-91` 只写不同内容，`db/memories_test.go:26-57` 测的是 DB 层 `AddMemoryDedup`）；建议补明确断言。

### 前序发现复核（`DEL-078` F-01~F-07、`DEL-080` F-05/N-01）

| 编号 | 复审结论 | 证据 |
|---|---|---|
| F-01 | **仍关闭（设计层面）** | Design V6 §3.5 `:184-190` 保留 `toolGrant.AllowedTools` 前置拒绝（先于 `NeedApproval`）与 `petGrant` 构造；真实 `tool_registry.go:304-344` 授权顺序、`:226-283` `pet` Profile 支持扩展；Test Plan TC-08 `:79-84`、TC-19 `:127-130` 覆盖无审批写工具与 Profile 外工具。V6 未改动该设计，无新矛盾。 |
| F-02 | **仍关闭（设计层面）** | Design `:189,225,229` 保留零值 grant 判定与 `runToolWithApproval` 优先当前 grant/`Deny` 直返；真实 `ai.go:1264-1274` `execChatTool` 写零值、`tool_registry.go:516-531` `currentToolGrantFromIris` 判定点一致；TC-18 `:124`、TC-19 `:129` 覆盖复合工具后回归。 |
| F-03 | **仍关闭（主方向，N-06 已补其余写入路径 AI 侧）** | Design `:206-210` 桌宠 add 用 `AddMemoryIfAbsent`、非 pet 跳过、update/delete 仅 pet；真实 `memories.go:52-90` upsert 风险与 `000021_memories.up.sql:18` 唯一约束明确；TC-17 `:113` 覆盖。N-06 的 `remember`/`update_memory`/`forget` 保护补上 `aimemory.go` 路径（`Design :212-216`）。 |
| F-04 | **仍关闭（设计层面）** | Design `:200,228` 保留 `req.Pet` 跳过 `asyncExtractMemories`、只调用 `asyncOrganizePetMemory` 单飞；真实 `aichat.go:248`（正常完成）与 `:633`（refine）为两处调用点，`aichat.go:109` 的 `req.Reasoning && !prep.toolsOn` 在 `prep.toolsOn=true` 下不可达；TC-18 `:123` 覆盖。非阻断残留：`:633` 仍未设计 `req.Pet` 防御（V4/V5 已提示）。 |
| F-05 | **仍关闭** | `DEL-079`（`STAGE12-1_DECISION_RECORD_SCOPE_UPDATE_V1.md:29-32`）真实覆盖 `DEL-047` 旧约束；Design §1.2 `:39`、§7 `:318`，Discovery V5 `:13,91`，Manifest `:6,45,57` 范围表述一致；历史 `DEL-047` 保留原文但已被覆盖并列入 Manifest 说明。 |
| F-06 | **仍关闭（设计层面）** | Design `:241-245,314` 保留 `PET_FEATURE_KEYS`/`FeatureFlags`/`PetFeatureConsent`（key/state/EMPTY_STATE/normalize/provider）与 `PetLayer` 经 consent port 读写四处接入；真实 `types.ts:123`（现 7 键）、`FeatureFlags.ts:19-29,55-64`、`PetFeatureConsent.ts:6-28,61-125` 支持追加 `attention`（8/6 键计数成立）；TC-20 `:132-135` 覆盖。非阻断残留：既有精确键测试清单仍不完整（仅 `stage10_4/...`、`stage10_6/...`，实际还有 `legacy/stage7_2`、`stage7_3`、`stage8_2`、`stage9_2`、`stage10_2`、`stage11_1` 等精确断言）。 |
| F-07 | **仍关闭（设计层面）** | Design `:250-253,315` 保留路由模板仅给 module、动态 id 只由 `usePetFocus` 适配器提供、独立敏感表拒绝 `/admin` 等；真实 `RouteObserver.ts:1-6,15-21,29-64` 不读 params/query，`routeEligibility.ts:9-16` 放行 `/admin`，`router/index.ts` 有 `/admin`；TC-20 `:135` 覆盖。非阻断残留：视图名 `FileViewer`/`PipelineRunView` 与组件名/无 `/settings` 路由等旧命名问题仍在。 |
| N-01 | **仍关闭** | Design `:211` 保留 auto 抽取 `update/delete` 跳过 `source=pet`、auto `add` 冲突 pet 跳过、非 pet 保持 `AddMemory`；真实 `aimemory_extract.go:176-230` 与 `memories.go:52-90` 对齐；Test Plan TC-17 `:116` 覆盖；非阻断：自动抽取候选仍来自无来源过滤的 `SearchMemories`（`aimemory_extract.go:108`，`memories.go:177-213`），会把 pet id 带入 prompt，虽服务端会跳过，建议候选阶段排除或保留风险说明。 |

## 新发现问题

### N-08 [BLOCKING] “用户手动管理/删除 `memories` 接口保留”与真实代码不符，验收 §8.7 不可验证且用户无删除 `source=pet` 记忆路径

**证据**

1. **设计/测试计划明确声称既有接口存在**：
   - Design V6 §3.6 `:215`：“用户在前端/记忆管理接口主动删除自己的 pet 记忆不受此限制（用户所有权保留）；仅限制 AI 工具自动改写。”
   - Design V6 §3.6 `:218`：“长期记忆管理与删除仍走系统既有 `memories` 能力（用户可查看/删除）；本设计不新增独立记忆管理页面。”
   - Design V6 §8.7 `:330`（验收标准）：“……AI 侧双向隔离，用户手动管理接口保留”。
   - Design V6 §3.6 `:214` 的错误文案包含 “or deleted by the user”。
   - Test Plan V6 TC-17 `:117`：“HTTP 记忆管理/删除（用户手动）不在此限制断言中”。
2. **真实仓库没有该 HTTP API/UI**：
   - `internal/server/routes.go:30-180` 注册的全部 API 路由中没有 `/api/memories`、`/api/memory` 或管理端记忆接口；`registerUserAPIRoutes`（`:45-101`）、`registerAIAPIRoutes`（`:103-165`）、`registerAdminRoutes`（`:167-181`）均无记忆列表/删除 handler。
   - 全仓 Go 源码除 `internal/db/memories.go` 与 `internal/server/aimemory.go`/`aimemory_extract.go`/测试外，没有记忆 CRUD handler；`ListMemories`（`internal/db/memories.go:215-241`）虽注释“管理/预览用”，但未被任何 server handler 调用。
   - 前端源码检索未发现记忆管理页面或调用记忆 API 的代码。
   - 仓库架构文档 `docs/LIVING_PET_ARCHITECTURE_V2.md:218` 明确写明“没有面向用户查看/删除/授权长期记忆的独立 REST 端点（当前仅 AI 工具与 DB 方法……）”；`:1181` 同样写明“没有 REST 查看/删除/关闭 API”。
3. **与 N-06 保护叠加后的具体失败场景**：
   - 桌宠整理器或 `pet` 模式产生 `source=pet` 记忆后，普通聊天/任务的 `remember`、`update_memory`、`forget` 按 V6 设计全部拒绝修改/删除 `source=pet` 记忆，`pet` 模式工具表也不含这些工具；当前系统又没有用户可调用的记忆管理/删除 HTTP API 或前端页面（`ListMemories`/`DeleteMemory` 未暴露），因此用户实际上**无法通过产品界面或 API 查看/删除这条 pet 记忆**，只能直接访问 SQLite 数据库或修改代码/数据库；这与设计声称的“用户所有权保留”“用户可查看/删除”矛盾，也与 Living Pet 文档中“长期记忆可查看/删除/清空/关闭”的产品边界不一致。
   - `update_memory`/`forget` 的错误文案向模型/用户提示“or deleted by the user”，但当前系统没有该能力，可能误导模型建议用户执行不存在的操作。
4. **验收不可验证**：§8.7 `:330` 的验收项“用户手动管理接口保留”没有对应实现点或测试资产；Test Plan TC-17 `:117` 以“HTTP 记忆管理/删除（用户手动）”作为不测的理由，但该 HTTP 路径在仓库中不存在，无法执行/验证。

**影响**

- 属于隐私/数据控制与验收可验证性阻断：本阶段引入新的 AI 自动长期记忆写入（`source=pet`），同时在 AI 工具侧禁止所有删除，却没有用户侧查看/删除路径；用户无法纠正/删除错误或敏感记忆。
- 设计与测试计划存在的“既有能力”前提不成立，无法按当前 V6 直接批准/实施；若实施，工具文案与验收文档会与产品行为不一致。

**建议**

1. **二选一并写入设计/决策**：
   - **方案 A（推荐，补齐最小用户能力）**：新增最小的登录鉴权后端记忆 API（例如用户查看自己的记忆、按 id 删除自己的记忆；是否带前端页面可在本阶段后补，至少保证 `source=pet` 记忆可由用户删除），并在 Design §3.6/§7/§8 与 Test Plan TC-17/TC-20 增加对应路由、权限/org+user 隔离与测试；错误文案保留“可由用户删除”才有依据。
   - **方案 B（明确本阶段不提供用户删除）**：删除/收窄 Design `:215`、`:218`、§8.7 `:330` 与 Test Plan `:117` 中“接口保留/用户可查看/删除”的表述，修改 `update_memory`/`forget` 错误文案（去掉 “or deleted by the user”），在验收与非目标中明确“本阶段无用户侧记忆管理/删除入口，`source=pet` 记忆仅由桌宠整理器更新/删除、用户需后续阶段/直接运维处理”；由于这涉及用户对 AI 写入记忆的控制与隐私边界，应由用户明确确认接受。
2. 无论采用哪种方案，Test Plan TC-17 `:117` 不应保留不存在的“HTTP 记忆管理/删除”描述；若采用方案 A，补对应的 HTTP 鉴权/用户隔离/删除测试，并在 Design §7 文件清单加入对应 handler/routes 与测试文件。
3. 在 Design §8.7 与 Test Plan 验收追溯表中同步修正“用户手动管理接口保留”的可验证表述。

### N-09 [NON-BLOCKING] 设计包版本/阶段说明多处残留 V4/V5/V2

- **Manifest V6**：摘要与 `DEL-049`/`DEL-050` 表行已标 V6（`:26-27`），但产物详情 `DEL-049` `:88-101` 的 Artifact Name/Version/Completion Criteria/Review Reference/Blockers 仍为 V5、`DEL-050` `:110-123` 仍为 V5（“待第 3 轮审查”）；`DEL-048` `:79` 仍写“待第 3 轮审查”；阶段门禁 `:154` 仍写“待第 3 轮 V5 复审（DEL-081）”，未反映第 3 轮 FAIL（N-06）→ V6 待第 4 轮（`DEL-082`）。
- **Design V6**：首屏 `:7` 仍写“审阅本设计 V4 与测试计划 V4”，关键要点 `:11-13` 仍带“（V4）”标签；与文件头 `DEL-049`（V6）及变更记录 `:346` 不一致。
- **Test Plan V6**：首屏 `:6` 仍写“测试设计 V5 完成（按 DEL-078/DEL-080 审查修订……）”，未体现 V6/DEL-081/N-06；关键要点 `:11` 未提助手记忆工具保护。
- **Discovery V5**：首屏 `:6` 仍写“（V2：补充主动感知与记忆事实）”；`:36` 与 Design `:109` 仍引用过期行号 `aitools.go:1956`（实际当前插入点为 `internal/server/aitools.go:1972`，`aijob_trigger.go:114,128` 正确）；`:112` 变更记录称补充 auto 抽取来源隔离事实，但正文未新增对应事实段落（V5 报告已指出，V6 未清理）。
- 这些为文档一致性/版本残留，不改变设计契约，但建议在下一版统一清理。

### N-10 [NON-BLOCKING] 测试资产归属、回归断言与既有非阻断实现细节残留

- **测试资产文件名**：Test Plan §2 `:49` 与 Design §7 `:305` 把 auto 抽取来源保护测试挂在 `internal/server/aimemory_test.go`，但既有 auto 抽取测试实际位于 `internal/server/aimemory_extract_test.go:72-162`；Design `:306` 同时把 N-06 助手工具测试也放入 `aimemory_test.go`，导致 `aimemory_test.go` 被同时标注为 auto 与助手工具测试，且未列出 `aimemory_extract_test.go`。建议：auto 抽取保护测试追加到 `aimemory_extract_test.go`，N-06 助手工具测试追加到 `aimemory_test.go`，同步 Test Plan/Design/Manifest。
- **N-06 回归断言颗粒度**：TC-17 `:117` 仅写“非 pet 记忆的 remember/update_memory/forget 既有行为回归通过”；现有测试没有“`execRemember` 对已存在非 pet 同内容记录再次 `remember` 时保持 `AddMemory` upsert（刷新 source/source_ref/kind/tags/pinned）”的专门断言，建议在 TC-17 明确补一条，防止实现误把非 pet 冲突也走“插入即返回”而不刷新既有行为。
- **V5 报告遗留非阻断项仍存在**（可不阻塞本轮，建议后续清理）：
  - `AddMemoryIfAbsent` 未写明使用 `RowsAffected()` 判定插入、复用 `normalizeMemoryKind`/`memoryHash`/正文截断；
  - Design §7 `:301` 未点名 `cloneToolGrant`/`restrictGrant` 复制 `AllowedTools`（真实 `tool_registry.go:359-365` 目前只复制旧字段；PetMind 有 `execAgentTool` 的 `ToolNames` 兜底，不会越权，但会削弱 grant 证明）；
  - 既有精确键契约测试清单仍只写 `stage10_4/...`、`stage10_6/...`（Design `:245`、Test Plan `:50,133`），未列全 `legacy/stage7_2`、`stage7_3`、`stage8_2`、`stage9_2`、`stage10_2`、`stage11_1` 等既有精确断言位置；
  - 旧命名/细节：`takeWorkingMemoryPrompt`（Design `:168`）与 `petWorkingMemoryPrompt`（`:181,227`）不一致；`FileViewer`/`PipelineRunView`（实际视图名/组件名）与无对应路由的 `/settings`；`admin` 仍列在服务端 `module` 枚举；`ListMemories(org, user, 50, 0)`（`:198`）客户端过滤可能截断旧 pet 记忆；`streamAIChatRefine` 的 `aichat.go:633` 建议加 `req.Pet` 防御；`SearchMemories` 候选仍会把 pet 记忆 id 带入普通 auto 抽取 prompt（服务端跳过可防止改写，但可减少无效 op）。

## 结论与批准/授权建议

### 整体结论

**FAIL**（`BLOCKING` 1 项：**N-08**；`NON-BLOCKING`：N-09、N-10 及 V5 遗留非阻断残留）。

- **N-06 AI 工具侧实质关闭**：`remember` 改用 `AddMemoryIfAbsent` 且冲突 `source=pet` 报错不覆写、非 pet 保持既有 upsert；`update_memory`/`forget` 对 `source=pet` id 报错不修改；全仓写入调用方仅 `aimemory.go`/`aimemory_extract.go`（新 `pet_memory.go` 设计已隔离），`memoryPreamble`/`recall` 只读，未发现其他 AI 工具/后台路径绕过；与现有实现、返回结构、非 pet 测试兼容。Design §7/§8.7 与 Test Plan TC-17 已加入 N-06 保护文件/验收/用例。
- **前序 F-01~F-07 仍关闭，F-05/N-01 仍关闭**：V6 未回退上述设计；仅有非阻断文档/测试资产残留。
- **新增 N-08 为阻断**：设计/测试计划声称“用户手动管理/删除接口保留/用户可查看/删除记忆”，但真实仓库无任何记忆管理/删除 HTTP API 或前端页面（`routes.go:30-180`、`docs/LIVING_PET_ARCHITECTURE_V2.md:218,1181`）；与 AI 工具禁止删除 `source=pet` 叠加后，用户无产品内删除路径，§8.7 验收不可验证、错误文案误导。需先按 N-08 方案 A/B 明确并同步 Design/Test Plan/（如需）实施文件后，再做下一轮独立复审。

### 是否可以进入用户批准与实施授权

- **不可直接进入用户批准**：N-08 未关闭，设计包不应被视为可批准状态；需先解决 N-08（补齐最小用户删除路径或由用户明确接受“本阶段无用户删除入口”并修正设计/验收/错误文案/测试），清理 N-09/N-10 文档与测试资产残留后再复审。
- **不得进入实施授权**：在阻断项关闭、复审通过及用户另行明确批准设计并单独授权实施前，禁止任何源码/测试/配置/`CHANGELOG` 实施、测试执行、提交/推送/部署；`DEL-051`/`DEL-079` 均不含实施授权。
- **审查结论性质**：本报告仅为独立设计审查结论，**不等同于设计批准，也不等同于实施授权**。即使后续复审为 PASS/CONDITIONAL PASS，仍需用户分别完成设计批准与实施授权（以及如需要的 `L2-TEST-EXEC` 等操作类别授权）。
- **报告自身状态**：仅创建本审查报告文件；未修改 `MANIFEST.md` 或其他治理文档（包括未将 `DEL-082` 状态从 `NOT_CREATED` 更新），如 Maintainer 需要登记本报告，应由具备相应 `L2-DOC` 授权者在后续处理。
