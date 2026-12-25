# STAGE12-1 独立设计审查报告（第 5 轮 / V7）

## 首屏摘要（面向人）

- **一句话结论**：**CONDITIONAL PASS（0 阻断）**。V7 已按第 4 轮 `DEL-082` 关闭 **N-08**：Design §3.6 `:215` 如实声明“当前仓库不存在记忆管理/删除 HTTP API 或前端页面、本阶段不新增”，`update_memory`/`forget` 错误文案改为 `pet-sourced memories are managed by the pet organizer and cannot be modified by assistant tools`（不再提及不存在的“deleted by the user”），Design §8.7 `:330` 与 Test Plan TC-17 `:117` 一致且可验证；在 Design 正文/验收、Test Plan、Manifest 摘要、Discovery 中未发现“用户可查看/删除/管理接口保留”的不实表述残留（仅 Design 变更记录中 V6 历史条目保留了旧措辞，属非阻断文档残留）。**N-06、N-01、F-01~F-07 仍关闭**，未发现新的阻断项。存在 3 组非阻断文档/治理残留（N-11~N-13）。
- **当前状态**：已只读审查 Manifest V7、Discovery V5、Design V7、Test Plan V7、`DEL-078`/`DEL-080`/`DEL-081`/`DEL-082`、`DEL-047`/`DEL-051`/`DEL-079` 与当前工作区真实源码；**未运行 Go/前端测试或构建，未修改任何源码、测试、配置、被审查文档或既有报告**，仅创建本报告文件。
- **需要设计方/用户做什么**：
  1. 用户批准设计 V7 时，应在批准记录中**显式确认接受本阶段边界**：“本阶段无用户侧记忆管理/删除入口，`source=pet` 记忆仅由桌宠整理器（AI 侧已隔离）更新/删除，用户自助删除与记忆管理 API/页面留待后续阶段”（V6 N-08 方案 B 要求的用户确认；当前决策记录目录仅有 `DEL-047`/`DEL-051`/`DEL-079`，无对应的用户确认记录）；
  2. 实作前建议顺手清理非阻断残留（N-11~N-13：Manifest 详情区/DESIGN 首屏/Test Plan 首屏版本号、测试资产归属文件名、`§1.2` 非目标未列记忆管理边界、变更记录 V6 旧措辞）；
  3. **本审查结论不等于设计批准，也不等于实施授权；实施仍需用户另行明确授权（及 `L2-TEST-EXEC` 等操作类别授权）。**
- **阻断项速览**：无。前轮 N-08 已关闭；新发现均为 `NON-BLOCKING`。

> Deliverable ID：`DEL-083`
> Stage ID：`stage12-1` / Task ID：`TASK-001`
> 日期：2026-12-24
> 类型：`DESIGN_REVIEW`（第 5 轮独立设计审查）
> 审查对象版本：V7（设计包）
> 审查结论：**CONDITIONAL PASS**
> 审查结论 ≠ 设计批准 ≠ 实施授权

## 元数据

| 字段 | 值 |
|---|---|
| Deliverable ID | `DEL-083` |
| Stage ID / Task ID | `stage12-1` / `TASK-001` |
| 日期 | 2026-12-24 |
| Artifact Type | `DESIGN_REVIEW`（第 5 轮独立设计审查） |
| Reviewer | 独立 Reviewer（未参与 `stage12-1` 设计、实施、测试设计、前序决策或文档修订，也未参与前四轮审查之后的修订） |
| 审查方式 | 只读静态审查（文档 + 当前工作区真实源码核对）；未运行测试/构建/服务 |
| 输出文件 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/review-reports/STAGE12-1_DESIGN_REVIEW_PET_INBOX_REACTION_V7.md` |
| 报告版本 | V1 |
| 当前门禁状态 | 设计未批准、实施未授权、测试未执行；本报告不改变任何批准/授权状态 |

**Reviewer 独立性声明**：本人未参与 `stage12-1` 的设计、实施、测试设计、前序决策（`DEL-047`/`DEL-051`/`DEL-079`）或任何文档修订，也未参与第 1~4 轮审查之后的修订工作。本报告仅依据仓库内只读文档与当前工作区代码完成。除创建本报告文件外，未写入或修改任何源码、测试、配置、被审查文档或既有报告（包括未更新 `MANIFEST.md` 中 `DEL-083` 状态）；未执行会改变仓库或运行状态的命令；未执行 Go/前端测试或构建。审查结论不构成对设计或实施的批准/授权。

## 审查对象版本与路径

| 对象 | Deliverable | 版本 | 路径 |
|---|---|---|---|
| Manifest | — | V7 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/MANIFEST.md` |
| 第 1 轮审查报告 | `DEL-078` | V1 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/review-reports/STAGE12-1_DESIGN_REVIEW_PET_INBOX_REACTION_V3.md` |
| 第 2 轮审查报告 | `DEL-080` | V1 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/review-reports/STAGE12-1_DESIGN_REVIEW_PET_INBOX_REACTION_V4.md` |
| 第 3 轮审查报告 | `DEL-081` | V1 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/review-reports/STAGE12-1_DESIGN_REVIEW_PET_INBOX_REACTION_V5.md` |
| 第 4 轮审查报告 | `DEL-082` | V1 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/review-reports/STAGE12-1_DESIGN_REVIEW_PET_INBOX_REACTION_V6.md` |
| 范围授权 | `DEL-079` | V1 / `DEC-20261224-024` | `.project-execution/stages/2026-12-24_pet-inbox-reaction/decisions/STAGE12-1_DECISION_RECORD_SCOPE_UPDATE_V1.md` |
| 决策记录（范围） | `DEL-047` | V1 / `DEC-20261224-013` | `.project-execution/stages/2026-12-24_pet-inbox-reaction/decisions/STAGE12-1_DECISION_RECORD_PET_INBOX_REACTION_SCOPE.md` |
| 决策记录（范围扩展） | `DEL-051` | V1 / `DEC-20261224-014` | `.project-execution/stages/2026-12-24_pet-inbox-reaction/decisions/STAGE12-1_DECISION_RECORD_PET_INBOX_REACTION_SCOPE_EXPANSION.md` |
| Discovery | `DEL-048` | V5 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/discovery/STAGE12-1_DISCOVERY_PET_INBOX_REACTION.md` |
| Design | `DEL-049` | V7 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/design/STAGE12-1_DESIGN_PET_INBOX_REACTION.md` |
| Test Plan | `DEL-050` | V7 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/test-plans/STAGE12-1_TEST_PLAN_PET_INBOX_REACTION.md` |
| 代码基线 | — | HEAD `3f6fc63` + 工作区既有未提交改动（只读核对） | `/data/workspace/workbench` |

### 只读核对的关键代码范围

- 后端记忆：`internal/server/aimemory.go`、`internal/server/aimemory_extract.go`、`internal/db/memories.go`、`internal/db/migrations/000021_memories.up.sql`
- 后端路由与工具：`internal/server/routes.go`、`internal/server/tool_registry.go`、`internal/server/ai.go`、`internal/server/aichat.go`、`internal/server/aijob_trigger.go`、`internal/server/aitools.go`
- 前端：`frontend/src/platform/events/types.ts`、`frontend/src/living-pet/runtime/PetFeatureConsent.ts`（只读核对前序 F-06 计数）
- 全包检索：对阶段目录（Manifest/Design/Test Plan/Discovery/决策记录）检索“记忆管理/手动管理/接口保留/用户可查看/用户可删除/用户手动/查看/删除/管理页面/HTTP 记忆/deleted by the user/用户所有权”等表述，核验不实残留。

## 方法与限制

### 方法

1. **N-08 逐项关闭核对**：按 `DEL-082` N-08 的四条证据（Design §3.6 `:215`、`:218`、§8.7 `:330`、错误文案 `:214`、Test Plan TC-17 `:117`）与 N-08 建议 A/B，逐项核验 V7 是否改为如实声明、是否残留不实表述、文案/验收/用例是否一致可验证；核对 `internal/server/routes.go` 全量路由与 `docs/LIVING_PET_ARCHITECTURE_V2.md` 的现状陈述（已知无 REST 记忆管理端点）。
2. **前序问题回归**：复核 `DEL-078` F-01~F-07、`DEL-080` F-05/N-01、`DEL-081` N-06 仍关闭；检查 V7 改动（Design §3.6/§8/变更记录、Test Plan TC-17/变更记录、Manifest 摘要/表行）是否引入新矛盾或遗漏。
3. **V7 增量与包内一致性**：核对 Design/Test Plan/Manifest/Discovery 的文件清单、验收、测试资产、版本号、变更记录是否同步。
4. **阻断分级**：沿用前序报告口径：`BLOCKING` 为具体失败场景/权限/隐私/等价冲突/证据不足/验收不可验证；`NON-BLOCKING` 为文档一致性、实现细节、既有非阻断残留与治理建议。

### 执行的只读命令

- `ls -la`（阶段目录/审查报告目录/决策目录）、`git status --short`、`git log --oneline -3`：确认目录结构、工作区未提交改动与 HEAD。
- `Grep` 全阶段目录检索不实记忆管理表述；`Grep`/`grep -n`/`nl -ba`/`Read` 读取 Manifest、Design V7、Test Plan V7、Discovery V5、`DEL-079`、`DEL-082` 及源码（`aimemory.go`、`aimemory_extract.go`、`memories.go`、`routes.go`、`tool_registry.go`、`ai.go`、`aichat.go`、`aijob_trigger.go`、`aitools.go`、前端键定义）。
- **未执行** `go test`、`go build`、`npm run build`、前端测试、服务启动或任何写操作（本报告文件除外）。

### 限制

- 本次为**静态审查**：不验证真实模型输出、运行时并发时序、浏览器交互或测试通过情况。
- 工作区存在既有未提交改动（`AiChat.vue`、`PetLayer.vue`、`PetBehaviorPolicy.ts`、`scales.css`、`STAGES.md`、既有前端测试，以及未跟踪的 `usePetChat.ts`、`stage11_1` 测试等）；本审查按当前文件状态核对，不评审其质量、不修改任何文件。
- V7 中的 `pet_reactor.go`、`pet_attention.go`、`pet_memory.go`、`AttentionObserver.ts`、`usePetFocus.ts` 与 `AddMemoryIfAbsent` 仍为待新增/待实现，本报告只审查其设计契约与现有代码对接可行性。
- 本轮 V7 的实质编辑范围限于 Design §3.6/§8/变更记录、Test Plan TC-17/变更记录、Manifest 摘要与表行；对未改动章节的结论沿用前轮核对并在下文标注。

## N-08 与前序问题核对

### N-08 关闭核对（结论：已关闭）

#### 1. 设计不再声称存在记忆管理 HTTP API/前端页面

- **V7 设计表述**（Design §3.6 `:215`）：明确“当前仓库**不存在**记忆管理/删除的 HTTP API 或前端页面；本阶段不新增（保持非目标），不得在设计中声称已有‘用户可查看/删除’接口”；并说明 `memories` 表仍按 org/user 隔离存放，记忆管理 API/页面与用户自助删除留待后续阶段另立设计、本阶段验收不包含该项。`:218` 重申“本设计不新增独立记忆管理页面；记忆管理/删除 API 与页面为已知非目标/后续阶段”。
- **真实仓库核对（与设计一致）**：
  - `internal/server/routes.go:25-50` 只注册 `registerUserAPIRoutes`（`:53-98`）、`registerAIAPIRoutes`（`:101-165`）、`registerAdminRoutes`（`:169-181`）与 CORS 预检；三组路由中**无任何** `/api/memories`、`/api/memory` 或管理端记忆列表/删除 handler；
  - `internal/db/memories.go:215-241` 的 `ListMemories` 注释“管理/预览用”但无 server handler 调用；`DeleteMemory`（`:262-270`）仅经 `aimemory.go:270`/`aimemory_extract.go:222` 等工具/内部路径调用；
  - 与 `DEL-082` 引用的 `docs/LIVING_PET_ARCHITECTURE_V2.md:218,1181` 结论一致。
- **结论**：设计已从“声称既有能力”改为“如实声明不存在、本阶段不新增、留待后续”，事实前提成立。

#### 2. `update_memory`/`forget` 错误文案与验收 §8.7、测试计划 TC-17 一致且可验证

- **Design §3.6 `:214`**：目标 `Source=="pet"` 时返回 `{"error":"pet-sourced memories are managed by the pet organizer and cannot be modified by assistant tools"}`，不执行 `UpdateMemory`/`DeleteMemory`；非 pet 目标行为不变（含不存在 id 的既有错误语义）。`:215` 明确“`update_memory`/`forget` 错误文案不得再提及不存在的‘deleted by the user’”。
- **Test Plan V7 TC-17 `:117`**：固定断言同一文案 `pet-sourced memories are managed by the pet organizer and cannot be modified by assistant tools`，并断言 `execRemember` 冲突 `source=pet` 报错且原行不变/无新行、`execUpdateMemory`/`execForget` 指向 pet id 报错且数据不变、非 pet 行为回归；同时明确“不断言/不依赖不存在的记忆管理 HTTP API 或前端页面（N-08 已知非目标）”。
- **验收 §8.7 `:330`**：已删除 V6 的“用户手动管理接口保留”，改为“（AI 侧双向隔离；记忆管理 HTTP API/页面本阶段不新增、不作验收声称）”，与事实一致；可实现性/可验证性由 TC-17 + 路由缺席核对支撑。
- **一致性与代码对接**：文案在 Design `:214` 与 TC-17 `:117` 逐字一致；现有实现 `aimemory.go:198-240`（`execUpdateMemory`）、`:265-278`（`execForget`）在 `:226`/`:270` 直接调用 DB，可在调用前用 `GetMemory`（`memories.go:168-173`）完成来源校验；现有“memory not found”语义（`aimemory.go:232-233`、`:274-276`）在设计中要求保持不变，与既有测试兼容。TC-17 不再出现不存在的“HTTP 记忆管理/删除（用户手动）”描述。
- **结论**：文案、验收、测试计划三处一致且可验证，N-08 的验收不可验证/文案误导问题关闭。

#### 3. 不实表述残留复核（Design 正文/验收、Test Plan、Manifest 摘要、Discovery）

- 全阶段目录检索“记忆管理/手动管理/接口保留/用户可查看/用户可删除/用户手动/查看/删除/管理页面/HTTP 记忆/deleted by the user/用户所有权”：
  - **Design V7**: 命中仅 `:6`（V7 关闭说明）、`:215`（新边界说明）、`:216`（测试要求）、`:218`（非目标）、`:330`（新验收）、`:346`（V6 历史变更记录仍写“用户手动管理接口保留”）、`:347`（V7 变更记录）。正文/验收无新的不实声明；**`:346` 历史条目为残留旧措辞（非阻断，见 N-11）**。
  - **Test Plan V7**: 命中仅 `:117`（已改为“不断言/不依赖不存在的记忆管理 HTTP API 或前端页面（N-08 已知非目标）”）与 `:168`（V7 变更记录）；无不实表述。
  - **Manifest V7**: 命中仅 `:6`“V7 移除不实记忆管理接口声明并修正文案/验收”，准确；摘要与表行无“用户可查看/删除”残留。
  - **Discovery V5**: 无命中；未声称存在用户侧记忆管理接口。
  - **既有报告 `DEL-082`/`DEL-081`**: 上述为历史审查记录，不需修改。
- **结论**：要求范围内的不实表述已清除。
- **需在批准环节补齐的治理事项（非文档缺陷，列为 N-13 非阻断条件）**：V6 N-08 方案 B 要求“若选择不提供删除能力，应由用户确认接受该隐私/数据控制边界”。V7 采用方案 B 并在 §3.6 `:215` 如实写明边界，但决策记录目录仅含 `DEL-047`、`DEL-051`、`DEL-079`，**没有记录用户对该边界的显式确认**。该边界属隐私/数据控制取舍，应由用户在批准设计 V7 时显式确认并在批准记录中留痕；这属于批准前动作，不构成设计文档阻断（现有 `memories` 表本身即无用户侧管理入口，且本阶段明确“不新增/不作验收声称”，无新的虚假声明）。

### 前序发现复核（`DEL-078` F-01~F-07、`DEL-080` F-05/N-01、`DEL-081` N-06）

| 编号 | 复审结论 | 证据 |
|---|---|---|
| N-06 | **仍关闭（设计层面）** | Design V7 `:212-216` 保留 `remember` 改用 `AddMemoryIfAbsent`（冲突 pet 报错不覆写、非 pet 保持 `AddMemory`）、`update_memory`/`forget` 先 `GetMemory` 再拒绝 pet id；真实 `aimemory.go:169-196`（`execRemember` 直接 `AddMemory`）、`:198-240`、`:265-278` 为待修改点；`memories.go:52-90` 的 `ON CONFLICT DO UPDATE` 覆写风险与 `AddMemoryIfAbsent` 约定（Design `:206-210`）对齐；Test Plan TC-17 `:117` 固定错误文案与断言；`:306`/TC-17 补 `aimemory.go` 保护。V7 仅修订文案/验收，未削弱保护。 |
| N-01 | **仍关闭** | Design `:211` 保留 auto 抽取 `update/delete` 跳过 `source=pet`、auto `add` 冲突 pet 跳过、非 pet 保持 `AddMemory`；真实 `aimemory_extract.go:176-231`（`:185` add、`:209` update、`:222` delete 当前均无来源校验）为待改点，`memories.go:52-90` 唯一约束 `000021_memories.up.sql` 对应；TC-17 `:116` 覆盖。非阻断残留：候选 `SearchMemories`（`aimemory_extract.go:108`）仍会把 pet id 带入 prompt（服务端跳过可防改写，建议候选过滤或风险说明，见前轮）。 |
| F-01 | **仍关闭（设计层面）** | Design `:187-190` 保留 `toolGrant.AllowedTools` 前置拒绝（先于 `NeedApproval`）与 `petGrant` 构造；真实 `tool_registry.go:304-312`（`toolGrant` 定义无 `AllowedTools`，待新增）、`:324-344` `authorizeTool` 当前顺序（`Access==inference` → `!NeedApproval` 直接 Allow → `AllowTools`/`AllowWrite`），可见缺口仍真实、设计扩展点准确；TC-08 `:79-84`、TC-19 `:127-130` 覆盖。V7 未改该设计。 |
| F-02 | **仍关闭（设计层面）** | Design `:189,225,229` 保留零值 grant 判定、`runToolWithApproval` 优先当前 grant、`Deny` 直返；真实 `ai.go:1189-1197` 当前固定使用 `chatGrant` 且仅判 `!= toolAuthNeedApproval` 即执行（`Deny` 未拦截，缺口真实）、`tool_registry.go:516-531` `currentToolGrantFromIris` 判定点一致、`:359-365` `cloneToolGrant`；TC-18 `:124`、TC-19 `:129` 覆盖。 |
| F-03 | **仍关闭（主方向 + N-06 补齐 AI 侧）** | Design `:206-210`（`AddMemoryIfAbsent`、非 pet 跳过、update/delete 仅 pet）与 `:212-214`（助手工具保护）；真实 `memories.go:52-90` upsert 覆写风险；TC-17 `:113`、`:117` 覆盖。 |
| F-04 | **仍关闭（设计层面）** | Design `:200,228` 保留 `req.Pet` 跳过 `asyncExtractMemories`、只调用 `asyncOrganizePetMemory` 单飞；真实 `aichat.go:248`（正常完成）与 `:633`（refine）为两处调用点；TC-18 `:123` 覆盖。非阻断残留：`:633` 未设计 `req.Pet` 防御（前轮已提示）。 |
| F-05 | **仍关闭** | `DEL-079`（`STAGE12-1_DECISION_RECORD_SCOPE_UPDATE_V1.md:29-32`）覆盖 `DEL-047` 旧约束；Design §1.2 `:39`、§7 `:318`、Discovery V5、Manifest `:6,45,57` 范围表述一致；未提交文件清单与 `git status --short`（`AiChat.vue`、`PetLayer.vue`、`usePetChat.ts` 等）吻合。 |
| F-06 | **仍关闭（设计层面）** | Design `:241-245,314` 保留四处接入（`PET_FEATURE_KEYS`/`FeatureFlags`/`PetFeatureConsent` key/state/EMPTY_STATE/normalize/provider）；真实 `frontend/src/platform/events/types.ts:123` 现 7 键、`PetFeatureConsent.ts:10` 键数组，追加 `attention` 后 8/6 计数成立；TC-20 `:132-135` 覆盖。非阻断残留：既有精确键测试清单位置未列全（前轮 N-10 已提示，建议明确 `frontend/tests/pet` 下所有精确断言文件，已知 `legacy/stage7_2`、`stage7_3`、`stage8_2`、`stage9_2`、`stage10_2`、`stage10_4`、`stage10_6`、`stage11_1`）。 |
| F-07 | **仍关闭（设计层面）** | Design `:250-253,315` 保留路由模板仅给 module、动态 id 只由 `usePetFocus` 适配器、独立敏感拒绝表含 `/admin`；TC-20 `:135` 覆盖。非阻断残留：视图名 `FileViewer`/`PipelineRunView` 与 `/settings` 路由存在性等旧命名问题仍在（前轮已提示）。 |

### V7 是否引入新矛盾/遗漏（结论：无阻断，有非阻断残留）

- **一致性核对**：V7 的 3 处实质编辑（Design §3.6/§8、Test Plan TC-17、Manifest 摘要/表行）相互一致；`DEL-079` 范围授权表述未被改动；文件清单 §7 `:292-320` 与验收 §8 `:322-331` 未因 N-08 修订出现新的缺口（未新增用户侧记忆接口，故无需新增文件/用例）。
- **遗漏/残留（均为非阻断，详见 N-11~N-13）**：
  1. Manifest 产物详情区 `DEL-049`/`DEL-050` 仍标 V5/“待第 3 轮审查”，`DEL-048` 仍写“待第 3 轮审查”，阶段门禁 `:155` 仍写“待第 3 轮 V5 复审（`DEL-081`）”，未反映第 3/4 轮 FAIL（N-06/N-08）→ V7 待第 5 轮；
  2. Design 首屏 `:7` 仍写“审阅本设计 V4 与测试计划 V4”，关键要点 `:11-13` 仍带“（V4）”标签；变更记录 `:346` V6 条目仍保留“用户手动管理接口保留”；
  3. Test Plan 首屏 `:6` 仍写“测试设计 V5 完成（按 `DEL-078`/`DEL-080` 审查修订……）”，§2 `:49` 测试资产仍把 auto 抽取保护挂在 `aimemory_test.go`（实际 auto 用例应落 `aimemory_extract_test.go`，Design §7 `:305-306` 同样重复 `aimemory_test.go` 且未列 `aimemory_extract_test.go`）；
  4. Design §1.2 非目标未显式列出“不新增记忆管理 API/页面与用户自助删除”（仅在 §3.6 `:215`/`:218` 与 §8.7 `:330`），建议移入 §1.2 以便批准者一眼看到；
  5. Discovery 首屏 `:6` 仍写“（V2：补充主动感知与记忆事实）”、`:36` 仍引用过期行号 `aitools.go:1956`（真实 `internal/server/aitools.go:1972`；`aijob_trigger.go:114,128` 正确）——前轮 N-09 遗留。

## 新发现问题

### N-11 [NON-BLOCKING] 设计包版本/阶段说明与变更记录残留

- **Manifest V7**：摘要 `:6` 与产物表 `:26-27` 已为 V7，但产物详情 `DEL-049`（`:89` 名称仍“设计方案 V5”、`:95` Version `V5`、`:98` Review Reference 仅到 `DEL-080`“待第 3 轮审查”、`:102` Blockers 仍为 V5/第 3 轮）、`DEL-050`（`:111,117,120,124` 同类残留）、`DEL-048` `:80`“待第 3 轮审查”；阶段门禁 `:155` 仍写“待第 3 轮 V5 复审（`DEL-081`）”，未记录 `DEL-081` FAIL（N-06）、`DEL-082` FAIL（N-08）与 V7 待 `DEL-083`。
- **Design V7**：首屏 `:7` 仍写“审阅本设计 V4 与测试计划 V4”；关键要点 `:11-13` 仍带“（V4）”标签；变更记录 `:346` V6 条目仍写“用户手动管理接口保留”（虽 `:347` V7 已说明移除，但历史条目措辞仍与事实不符）。
- **Test Plan V7**：首屏 `:6` 仍写“测试设计 V5 完成（按 `DEL-078`/`DEL-080` 审查修订……）”，未体现 V6/V7 与 `DEL-081`/`DEL-082`；关键要点 `:11-12` 未提 `remember`/`update_memory`/`forget` 来源保护与“无用户侧记忆管理接口”边界。
- **Discovery V5**：首屏 `:6` 仍写“V2”；`:36` 过期行号 `aitools.go:1956`（真实 `:1972`）。
- **影响**：不改变设计契约，但降低审计可读性与版本可追溯性。
- **建议**：下一版统一更新版本/轮次/门禁记录与历史条目修正说明。

### N-12 [NON-BLOCKING] 测试资产归属与非 pet 回归断言粒度

- **测试资产文件名**：Test Plan §2 `:49` 与 Design §7 `:305` 把 auto 抽取来源保护（N-01）测试挂在 `internal/server/aimemory_test.go`，而既有 auto 抽取测试位于 `internal/server/aimemory_extract_test.go`；`aimemory_test.go` 同时被 §7 `:306` 指派给 N-06 助手工具保护，导致同一文件双属且 `aimemory_extract_test.go` 未列入文件清单。建议：auto 保护用例追加到 `aimemory_extract_test.go`，N-06 用例追加到 `aimemory_test.go`，三处（Design §7、Test Plan §2/TC-17、Manifest）同步。
- **非 pet 回归断言**：TC-17 `:117` 仅写“非 pet 记忆的 remember/update_memory/forget 既有行为回归通过”；建议明确“非 pet 同内容 `remember` 仍走 `AddMemory` upsert 刷新 kind/tags/source/source_ref/pinned”，防止实现误把非 pet 冲突也走“插入即返回”。（`aimemory.go:189` 现状直接 upsert；既有测试 `aimemory_test.go` 不含重复 `remember` 用例。）
- **键契约测试位置**：TC-20 `:133` 与 Design `:245` 仍只写 `stage10_4/...`、`stage10_6/...`，建议列全 `frontend/tests/pet` 下精确断言文件（已知还有 `legacy/stage7_2`、`stage7_3`、`stage8_2`、`stage9_2`、`stage10_2`、`stage11_1`）。

### N-13 [NON-BLOCKING] 无用户侧记忆管理/删除的隐私边界需在批准记录中显式确认，且未列入 §1.2 非目标/Manifest 风险

- **现状**：Design §3.6 `:215` 已如实声明“本阶段不新增（保持非目标）……用户自助删除留待后续阶段另立设计，本阶段验收不包含该项”，但 §1.2 非目标列表（`:32-40`）与 Manifest“未决问题/风险”（`:8`）未显式列出该边界；决策记录目录仅有 `DEL-047`/`DEL-051`/`DEL-079`，无用户确认记录。
- **影响**：这是 V6 N-08 方案 B 遗留的隐私/数据控制确认动作；在用户批准设计 V7 前未留痕，可能使批准者对“本阶段 AI 写入的 `source=pet` 记忆无产品内删除入口”不知情。设计文档本身无虚假声明，故不构成设计阻断。
- **建议**：在用户批准设计 V7 时于批准/决策记录中显式写明“用户已知悉并接受本阶段无用户侧记忆管理/删除入口，留待后续阶段”；并在 §1.2 非目标与 Manifest 风险摘要补充一句，便于审批留痕。

## 结论与批准/授权建议

### 整体结论

**CONDITIONAL PASS**（`BLOCKING` 0 项；`NON-BLOCKING`：N-11、N-12、N-13 及前轮未清理的非阻断细节）。

- **N-08 已关闭**：设计不再声称存在记忆管理 HTTP API/前端页面（Design §3.6 `:215`/`:218`），`update_memory`/`forget` 错误文案固定为 `pet-sourced memories are managed by the pet organizer and cannot be modified by assistant tools` 且不再提及“deleted by the user”（Design `:214`/`:215`），与 Test Plan TC-17 `:117` 逐字一致、可由 `aimemory.go:198-240,265-278` + `memories.go:168-173` 实现并测试验证；验收 §8.7 `:330` 改为可验证的边界表述；Design 正文/验收、Test Plan、Manifest 摘要、Discovery 无不实残留。
- **前序问题均仍关闭**：N-06（`remember`/`update_memory`/`forget` 保护，Design `:212-216`）、N-01（auto 抽取双向保护，`:211`）、F-01~F-07（`AllowedTools` 前置拒绝、零值 grant、来源隔离、跳过 auto 抽取、范围授权、前端 consent 键、敏感路由与适配器）在 V7 未被削弱，真实源码中的待改点与前序报告一致。
- **新发现均为非阻断**：版本/阶段说明残留（N-11）、测试资产归属/断言粒度（N-12）、隐私边界确认留痕与 §1.2/风险摘要补充（N-13）。

### 是否可以进入用户批准与实施授权

- **可进入用户批准（CONDITIONAL）**：设计 V7 已无阻断项，可作为用户批准的对象；批准时应同时满足条件：用户批准记录显式确认“本阶段无用户侧记忆管理/删除入口”的边界（N-13），并由 Maintainer 在批准/实施前登记本审查报告（`DEL-083`）状态。若批准方将“无用户删除路径”视为不可接受，则应改走 V6 N-08 方案 A（新增最小鉴权记忆删除 API）并重新审查；否则无需再次阻断性复审，非阻断残留（N-11/N-12）建议随实施前文档整理一次性清理。
- **不得进入实施授权**：用户尚未批准设计 V7，且实施需单独明确授权（`DEL-051`/`DEL-079` 均不含实施/测试执行/提交/部署授权）。在用户批准设计并单独授权实施前，禁止任何源码/测试/配置/`CHANGELOG` 实施、测试执行、提交/推送/部署；测试执行另需 `L2-TEST-EXEC` 授权。
- **审查结论性质**：本报告仅为第 5 轮独立设计审查结论，**不等同于设计批准，也不等同于实施授权**。
- **报告自身状态**：仅创建本审查报告文件；未修改 `MANIFEST.md` 或其他治理文档（包括未将 `DEL-083` 状态从 `NOT_CREATED` 更新），如 Maintainer 需要登记本报告，应由具备相应 `L2-DOC` 授权者在后续处理。
