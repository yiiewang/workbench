# STAGE12-1 独立实施审查报告（DEL-087 / V1）

## 首屏摘要（面向人）

- **一句话结论**：**FAIL（1 项 BLOCKING）**。后端主动关注/工作记忆、PetMind 只读 grant、来源隔离、`pet` 模式与前端 `attention` 声明整体按 V7 设计落地，报告中的 Go 测试、Go build/vet 与前端构建命令均可复现通过；但前端 `TodoView.vue` 的 `usePetFocus` 适配器把 `import` 写在 `</template>` 之后（不在 `<script>` 块内），编译产物中 `setPetFocus`/`clearPetFocus` 变成未定义的全局调用，进入 `/todo` 时会触发运行时异常且适配器不生效。另有若干非阻断偏差：文件/AI Chat/AiJobs 动态适配器未接入（报告已作为偏差披露）、`max_recent` 配置未生效、敏感路由命中未清空焦点、部分旧前端精确键契约测试仍为 7 键、HTTP/SSE/敏感页测试覆盖不足。
- **当前状态**：本报告仅审查 `stage12-1` 实施与测试结果；不修改源码/测试/配置/被审查文档/既有报告；结论不代表用户验收，不改变 Manifest 或其他治理文档。
- **需要谁做什么**：Implementer/Maintainer 修复 B-01 并重新构建/验证后提交复审；其余非阻断项建议按验收前清理，并将适配器未接入与测试缺口交由用户明确接受或补齐。
- **阻断项速览**：`B-01` `/todo` 页面运行时异常与 `TodoView` 焦点适配器失效（详见发现清单）。

> Deliverable ID：`DEL-087`
> Stage ID：`stage12-1` / Task ID：`TASK-001`
> 日期：2026-12-24
> 类型：`IMPLEMENTATION_REVIEW`
> 审查对象：`stage12-1` 实施结果（Design V7、Implementation Report V1、Test Report V1 与工作区实际变更）
> 审查结论：**FAIL**

## 元数据

| 字段 | 值 |
|---|---|
| Deliverable ID | `DEL-087` |
| Stage ID / Task ID | `stage12-1` / `TASK-001` |
| 日期 | 2026-12-24 |
| Artifact Type | `IMPLEMENTATION_REVIEW`（独立实施审查） |
| Reviewer | 独立 Reviewer（未参与 `stage12-1` 的设计、实施、测试设计、前序决策或文档修订；仅创建本报告文件） |
| 审查对象版本 | Design V7（`DEL-049`）、Manifest V8、Implementation Report V1（`DEL-085`）、Test Report V1（`DEL-086`）、实际工作区代码 |
| 输出文件 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/review-reports/STAGE12-1_IMPLEMENTATION_REVIEW_V1.md` |
| 报告版本 | V1 |
| 报告自身状态 | 仅创建本审查报告；未修改 `MANIFEST.md` 或其他治理文档/源码/测试/配置/既有报告 |

**Reviewer 独立性声明**：本人未参与 `stage12-1` 的设计、实施、测试设计、前序决策（含 `DEL-047`/`DEL-051`/`DEL-079`/`DEL-084`）或任何文档修订工作。本报告基于仓库内只读文档、当前工作区源码与 `git diff/status` 完成；仅运行了只读测试/构建命令（Go 测试、Go build/vet、前端 `npm run build`），未执行任何修改源码、测试、配置、被审查文档或既有报告的操作（除创建本报告文件外）。本报告结论不构成用户验收、不替代 Maintainer 登记状态，也不授权 commit/push/deploy。

## 审查对象与证据

### 审查文档

| 对象 | 路径 / 版本 |
|---|---|
| 设计 V7（已批准） | `.project-execution/stages/2026-12-24_pet-inbox-reaction/design/STAGE12-1_DESIGN_PET_INBOX_REACTION.md`（V7） |
| Manifest V8 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/MANIFEST.md` |
| 实施报告 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/implementation-reports/STAGE12-1_IMPLEMENTATION_REPORT_V1.md` |
| 测试报告 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/test-reports/STAGE12-1_TEST_REPORT_V1.md` |
| 批准/授权 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/decisions/STAGE12-1_DECISION_RECORD_APPROVAL_AUTH_V1.md`（`DEC-20261224-025`，含 N-13 确认） |
| 范围授权 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/decisions/STAGE12-1_DECISION_RECORD_SCOPE_UPDATE_V1.md`（`DEL-079` / `DEC-20261224-024`） |
| 前序设计审查 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/review-reports/STAGE12-1_DESIGN_REVIEW_PET_INBOX_REACTION_V7.md`（`DEL-083`，CONDITIONAL PASS） |
| 测试计划 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/test-plans/STAGE12-1_TEST_PLAN_PET_INBOX_REACTION.md` |

### 实际工作区证据

- 基线：`git log --oneline -3` → HEAD `3f6fc63`（`docs(governance): record stage12-0 push and local deployment`），工作区含大量未提交改动/新增文件（`git status --short`）。
- 本次审查重点读取/核对：
  - 后端新增：`internal/server/pet_attention.go`、`pet_reactor.go`、`pet_memory.go`、`internal/config/pet.go`、`internal/config/pet_test.go`、`internal/server/pet_*_test.go`；
  - 后端修改：`internal/config/config.go`、`config.yaml`、`internal/db/memories.go`、`internal/server/tool_registry.go`、`ai.go`、`aichat.go`、`aimemory.go`、`aimemory_extract.go`、`routes.go`、`audit.go`、`aijob_trigger.go`、`aitools.go`、`server.go`、`tool_registry_test.go`；
  - 前端新增：`frontend/src/living-pet/attention/AttentionObserver.ts`、`frontend/src/composables/usePetFocus.ts`、`frontend/src/api/pet.ts`、`frontend/src/composables/usePetChat.ts`；
  - 前端修改：`frontend/src/platform/events/types.ts`、`living-pet/runtime/FeatureFlags.ts`、`PetFeatureConsent.ts`、`api/ai.ts`、`components/pet/PetLayer.vue`、`views/RunView.vue`、`views/TodoView.vue`、前端既有测试与 `CHANGELOG.md`。

### 本次实际运行的验证命令（只读）

| # | 命令 | 实测结果 |
|---|---|---|
| 1 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/server -run 'TestPet|TestToolGrantAllowedTools|TestToolRegistry|TestToolComposition' -count=1` | `ok github.com/yiiewang/workbench/internal/server 7.616s`（PASS） |
| 2 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/server/ ./internal/config/... ./internal/db/... ./internal/pipeline/... -count=1` | PASS：server `25.221s`、config `0.014s`、db `5.265s`、pipeline `1.215s`（与测试报告数字基本一致） |
| 3 | `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...` | PASS |
| 4 | `CGO_ENABLED=1 go vet -tags sqlite_fts5 ./internal/server/ ./internal/config/... ./internal/db/... ./internal/pipeline/...` | PASS |
| 5 | `cd frontend && npm run build` | PASS（token 门禁、`vue-tsc --noEmit`、`vite build` 均退出 0；构建产物生成 `frontend/dist`，未发现 git 跟踪文件因此变更） |

> 说明：命令 5 通过并不代表前端行为全部正确：`TodoView.vue` 的 `<script>` 没有 `lang="ts"`，`vue-tsc` 未暴露其未导入符号问题；同时 `npm run build` 不运行 `frontend/tests/pet` 下的 Node/Python 契约测试。

## 设计 V7 逐项核对

| 设计要点（V7） | 核对结果 | 证据 / 说明 |
|---|---|---|
| 配置 `PetReactionConfig` / `PetAttentionConfig`、缺省、合并、`config.yaml` | 通过 | `internal/config/pet.go:5-77`、`config.go:194-206,408-424,563-600`、`config.yaml:126-141`；`config/pet_test.go:10-45` TC-01/02 覆盖；注意 `MaxRecent()` 存在但工作记忆未使用（见 N-03）。 |
| 被动推送：`insertInboxMessage` 包装与 3 处写入点 | 基本通过 | `pet_reactor.go:188-203`；`aijob_trigger.go:114,128`、`aitools.go:1976` 均改用包装；队列容量 32、关闭配置时不入队。测试只覆盖 disabled 路径，未覆盖 enabled 入队与 DB 失败路径（见 N-08）。 |
| `POST /api/pet/attention` 鉴权、严格校验、16KB、限流、审计排除、关闭配置 200 忽略 | 部分通过（N-04/N-05） | `routes.go:107`、`pet_attention.go:219-269`、`audit.go:68`；枚举/未知字段/尾随数据/16KB/限流均实现。缺口：`validPetObjectID` 只限制长度/控制字符，不限制自由可打印文本；未拒绝 `objectType=none && mode=edit`；限流先于 body 校验，非法请求也占额度；`pet_attention.go:172-210`。 |
| 工作记忆：按 user+org 隔离、TTL、合并、上限、摘要不含正文 | 部分通过（N-03） | `pet_attention.go:122-170,293-334`：TTL 清理、org 不匹配返回空、user 隔离、摘要只含字段/时长；但 `updateWorking` 在 `:304` 硬编码 `maxRecent := 20`，没有使用 `PetAttentionConfig.MaxRecent()`；`Current` 变为 `Recent` 时未按同对象合并；切换 org 会替换旧条目（不混用但非设计所述独立条目）。 |
| PetMind 队列/单 worker/冷却/每小时上限/脏标记 | 基本通过 | `pet_reactor.go:42-118,228-283`、`pet_attention.go:336-378`；`maybeEnqueueAttentionEval` 检查 enabled、网关、dwell、active、冷却、小时窗口；`attentionPend/attentionDirty` 合并。小缺口：队列满时 `enqueuePetMindJob` 丢弃但 `attentionPend[userID]` 可能保持 true，后续 `enqueueAttentionJob` 只置 dirty 不再入队（`:104-118` 与 `:97-101`）。 |
| PetMind 上下文（触发段+工作记忆+长期记忆）、System prompt、输出协议、超时 | 基本通过 | `pet_reactor.go:206-226,252-282,285-323,328-360`；`memoryPreamble` 注入与 query 组装存在；`parsePetReaction` 输出限制已实现。`runPetMind` 在 `len(tools)==0` 时直接 ignore（`:286-289`），且失败日志 `err` 可能含上游响应片段（设计要求不含内容 warn）；未用 stub 验证完整上下文（N-08）。 |
| `petTools()` 复用 `toolsForProfile("pet")`/web_search 过滤；`petGrant`/`AllowedTools`；`authorizeTool` 前置拒绝；零值 grant 清理 | 基本通过（含 1 个条件性风险） | `pet_attention.go:70-108`、`tool_registry.go:304-340,364-370,521-541`、`ai.go:1191-1210,1277-1282`；`authorizeTool` 在 `NeedApproval` 之前按 `AllowedTools` 返回 `tool "..." is not allowed in current profile`；零值 grant 视为不存在；普通 chat 回退 `chatGrant`。条件性风险：`execChatTool` 对复合工具执行后清零 `irisKeyToolGrant`（`ai.go:1277-1282`），若未来 pet Profile 出现复合工具，同一请求第二次工具调用会回退到 `chatGrant`（AllowApproval=true）；当前 pet Profile 仅允许 read 且目录中无 read 类复合工具，故当前无实际绕过路径（见 N-07）。 |
| 反应队列（org+user 隔离、最多 3、TTL 30min、取出清空）与 `GET /api/pet/reactions` | 通过（验证缺口 N-08） | `pet_reactor.go:120-186`；队列 key 为 `orgID:userID`，TTL/上限/取出删除实现；`routes.go:108` 注册 auth；`audit.go:68` 排除。单元测试覆盖队列上限/TTL/org+user/取出清空，但没有 HTTP 级 401/跨用户断言。 |
| 长期记忆整理器、`AddMemoryIfAbsent`、来源隔离（auto/remember/update_memory/forget） | 基本通过（细节偏差 N-03/N-06） | `db/memories.go:92-130`、`pet_memory.go:108-254`、`aimemory_extract.go:182-246`、`aimemory.go:186-300`；`AddMemoryIfAbsent` 冲突不覆写；auto/助手工具对 `source=pet` 的保护实现与测试均存在。细节：整理器触发未检查“工作记忆有变化”（`pet_memory.go:42-60`）；候选使用 `SearchMemories(...,"",50)`（`:114`），与 `ListMemories(50,0)` 行为等价但超过 50 条时可能遗漏旧 pet 记忆；`petMemoryOrganizeInput` 只传当前 userText/answer，不是“最近最多 6 条”（`:149-166`）；未见 pet `delete` 的独立单测。 |
| `pet` 模式聊天：工具表 `petTools()`、工作记忆注入、`petGrant` 写入、跳过 auto 抽取、完成触发整理 | 基本通过（验证缺口 N-08） | `ai.go:246-251`、`aichat.go:73-78,247-258,317-356,446-458,653-658`、`ai.go:1191-1210`、`pet_memory.go:62-106`；`req.Pet` 置 `petMode/toolsOn`，工具表切 `petTools()`，跳过 `asyncExtractMemories` 并调用 `asyncOrganizePetMemory`，普通路径保持原样。未用测试 stub 验证完整 SSE 流程、工具表序列、跳过 auto 调用计数（N-08）。 |
| 前端 `attention` 键/默认/consent/provider | 通过（测试一致性 N-02） | `platform/events/types.ts:123` 8 键；`FeatureFlags.ts:28,62`；`PetFeatureConsent.ts:6-16,29,69,91,129,153`；`FeatureFlags.readFlags` 对旧 7 键缺失值回退 false（`:143-153`）。`stage10_4:142-143`、`stage10_6:95-96` 已更新为 8/6 键；但 4 个 legacy 精确键测试仍为 7 键（N-02）。 |
| `AttentionObserver` 敏感页排除、节流、只报指针 | 部分通过（N-05） | `AttentionObserver.ts:22-29` 独立拒绝表含 `/login`/`/admin`/`/m/*`/`/s/*`/`/settings`/`/profile`；`validFocus` 校验枚举/长度/控制字符；`updateFocus` debounce 2s + `flush` 10s 最小间隔 + 60s heartbeat。缺口：命中敏感路由时 `buildPayload`（`:103-117`）仅返回 null，**不清空**当前焦点/最近段；10s 间隔内 debounce 的 flush 直接丢弃且不补发（`:119-128`）；`activityState` 恒为 active、无空闲状态采集；`/ai` 路由 fallback 映射为 `other` 而非 `ai-chat`（`:113`）；无任何单测/手工验证记录。 |
| `usePetFocus` 与视图适配器 | 失败（B-01）+ 已知偏差 | `usePetFocus.ts:6-29` 提供 sink 窄接口；`RunView.vue:2,16-21` 已接入 run id；**`TodoView.vue` 的 import 位于 `</template>` 之后（`:1572`），且 `:47-52` 使用未导入符号**，导致 `/todo` 运行时错误、适配器不生效；`usePetFocus.ts:7` 还拒绝 `objectType:"none"` 的空 `objectId`，与 `TodoView.vue:50` 的清空写法矛盾。File/AI Chat/AiJobs 适配器未接入（报告已声明偏差，见 N-01）。 |
| 气泡建议 `presentSuggestion`、`pet:true`、system prompt、`PetLayer` 轮询与开关 | 基本通过（无浏览器验证） | `usePetChat.ts:90-92,124-181,208-235`、`api/ai.ts:339-361`、`PetLayer.vue:356-390,2372-2395,2433-2446,2714-2726`；建议展示不调用模型、用户回复后才落会话，`chatStream` 传 `pet:true`；PetLayer 3s/20s 轮询与生命周期清理存在。未执行浏览器手工验证（测试报告已披露）。 |
| 记忆管理 HTTP API/页面（N-13 明确不新增） | 通过 | `routes.go` 未新增记忆管理路由；代码无对应页面；实现未违反 N-13。 |

## 测试证据核对

### 命令与结果

- 我实际复现了测试报告中的后端定向测试、后续全量回归、`go build`、`go vet` 与前端 `npm run build`，均通过（见上表）。测试报告中 server/config/db/pipeline 耗时与本次实测接近；Go 测试命令参数合理，可复现。
- 前端 `npm run build` 通过依赖 `TodoView.vue` 是普通 `<script>`（未做 TS 未定义符号检查）且不运行 `frontend/tests/pet`，因此不能作为 `/todo` 运行时正确性的证据（见 B-01）。

### 已如实披露的覆盖缺口

测试报告 `STAGE12-1_TEST_REPORT_V1.md:26-39` 已披露：

- TC-04/05/10 未做 HTTP 路由级断言，TC-06 未覆盖记录全字段组合；
- TC-14/15 未做 HTTP/401/429 httptest 断言；
- TC-16/18 未用 stub 网关验证 PetMind 完整上下文、`pet` 模式完整 SSE/跳过 auto 抽取调用计数；
- TC-20 浏览器手工验证未执行；
- 文件/AiChat/AiJobs 适配器未接入（实施报告 `:46` 与测试报告 `:39`）；
- 未执行真实模型/MCP/浏览器交互。

这些属于测试覆盖/验证缺口，报告已如实说明，不按“隐瞒未实现项”作阻断；但验收 §8.8 要求 TC-01~TC-20 通过，当前证据只能支撑部分 TC，若用户验收要求完整 TC 证据，需补齐 HTTP/stub/浏览器验证或由用户明确接受手工验证范围（见 N-08）。

### 与实际代码/声明不一致之处

1. **前端键契约测试声明不完整/夸大（N-02）**：测试报告 `:32` 称“TC-20：既有前端键契约测试已更新为 8/6 键并随 `npm run build` 通过”；实际只更新了 `stage10_4`（`:142-143`）和 `stage10_6`（`:95-96`），而 `legacy/stage7_2/pet7_2_core_test.js:101`、`legacy/stage7_3/pet7_3_core_test.js:355`、`legacy/stage8_2/pet8_2_core_test.js:118`、`stage9_2/stage9_2_core_test.js:101` 仍断言 7 键；这些旧测试未运行（报告 `:38` 仅提 Python 测试未运行）。此外 `npm run build` 不会运行这些测试。
2. **写入包装覆盖描述偏宽（N-08）**：`pet_reactor_test.go:94-118` 只测了关闭配置时 `insertInboxMessage` 成功但不投递；没有断言开启配置时队列 +1、DB 失败返回错误、或失败不入队。报告 `:27` 的“队列消费/写入包装基础路径已测”略宽于实际断言。
3. **未发现测试报告隐瞒核心实现缺失**：后端测试与构建命令可复现；来源隔离/AllowedTools/配置等报告声明的用例确实存在于测试文件中。主要不实之处为上述 TC-20 键测试“全部已更新”的表述。

## 范围/授权核对

- **授权基线**：`DEL-084`（`DEC-20261224-025`）批准设计 V7（含确认 N-13 不新增用户侧记忆管理/删除入口）并授权实施+测试；`DEL-079`（`DEC-20261224-024`）将既有未提交桌宠前端文件（`PetLayer.vue`、`usePetChat.ts`、`AiChat.vue` 及 `PetFeatureConsent.ts`/`FeatureFlags.ts`/`types.ts`/相关视图与既有精确键测试）纳入本阶段范围。
- **实现变更与设计 §7 文件清单对照**：后端新增/修改文件均在设计 §7 允许清单内；前端新增/修改文件均在清单或 `DEL-079` 授权范围内；`CHANGELOG.md` 已更新；未发现新增记忆管理 HTTP API/页面（符合 N-13）。
- **工作区其他改动**：`git status --short` 中还包括 `.project-execution/project-management/STAGES.md`、`frontend/src/living-pet/behavior/PetBehaviorPolicy.ts`、`frontend/src/styles/tokens/scales.css`、`frontend/tests/pet/legacy/stage7_3/test_pet7_3_ui.py`、`frontend/tests/pet/stage10_4/...`、`frontend/tests/pet/stage10_6/...`、`frontend/tests/pet/stage11_1/test_stage11_1_pet_chat.py`、`internal/server/mail_test.go`（仅格式差异）。其中 `PetBehaviorPolicy.ts`、`scales.css`、`STAGES.md` 与部分测试改动在 `DEL-083` 第 5 轮设计审查中已列为工作区既有未提交改动（`STAGES.md` 仍写设计 V7 待批准，未随实施更新），与 `DEL-079` 的“保留既有改动、不触碰无关改动”一致；`stage7_3`/`stage10_4` 的行为断言变化与既有 `PetBehaviorPolicy` 改动配套，属于既有基线而非本阶段新增范围外功能。`mail_test.go` 仅 gofmt 对齐，无行为变更。未发现本阶段新增/触碰授权范围外业务文件；未 commit/push/deploy。
- **说明**：`STAGES.md` 仍停留在“设计 V7 待批准/实施未授权”状态，属治理文档未同步（非源码范围问题，建议 Maintainer 在登记本报告时统一更新）。

## 发现清单

### BLOCKING

#### B-01 `TodoView.vue` 导入位置错误导致 `/todo` 运行时异常、焦点适配器失效

- **路径与代码证据**：
  - `frontend/src/views/TodoView.vue:47-52` 在 `setup()` 中调用 `setPetFocus(...)`（`immediate: true` 的 `watch`）与 `clearPetFocus()`；
  - 该文件 `<script>` 块结束于 `:829`，`<template>` 开始于 `:831`；唯一的 import 位于文件末尾 `</template>` 之后的 `:1572`：`import { setPetFocus, clearPetFocus } from '../composables/usePetFocus'`；
  - 该 `<script>` 未声明 `lang="ts"`，`vue-tsc`/`npm run build` 未暴露未定义标识符；实际构建产物 `frontend/dist/assets/TodoView-BXWRbH8O.js` 中 `setPetFocus(...)`/`clearPetFocus(...)` 以未绑定全局标识符形式存在，无对应 import/定义；
  - 同时 `frontend/src/composables/usePetFocus.ts:6-10` 的 `valid()` 要求 `focus.objectId` 非空，`TodoView.vue:50` 传入 `objectType:'none', objectId:''` 会被静默拒绝，即使修复 import，任务列表无 `?task=` 时也无法清空旧焦点。
- **影响**：进入 `/todo` 路由时 `setup()` 立即执行 `watch(...,{immediate:true})`，`setPetFocus` 未定义会抛出 `ReferenceError`，导致任务页无法正常挂载/渲染（破坏既有核心视图），`usePetFocus` 的 Todo 适配器也完全不可用；违反设计 §4.1/§8.2 与“既有视图行为不被破坏”的基本要求。
- **修复建议**：将 `usePetFocus` 的 import 移入 `<script>` 顶部（与 `vue`/`useRoute` 同处）；对无 task 的情况改用 `clearPetFocus()` 或在 `usePetFocus.valid()` 中明确允许并规范化 `{objectType:'none', objectId:''}`；在构建后增加至少一条 `/todo` 路由挂载/编译产物导入回归检查（或将脚本改为 `lang="ts"` 使 `vue-tsc` 能捕获未定义符号）。

### NON-BLOCKING

#### N-01 文件/AI Chat/AiJobs 动态焦点适配器未接入（已披露偏差，但验收 §8.2 不完整）

- **路径与证据**：设计 §4.1/§7/§8.2 要求文件（`IndexView`/`FileViewer`）、`TodoView`、`RunView`/`PipelineRunView`、`AiJobsView`、`AiChat` 经 `usePetFocus` 显式上报对象 id；实际仅 `frontend/src/views/RunView.vue:2,16-21` 与 `TodoView.vue:47-52`（且后者见 B-01）接入，`frontend/src/views/AiJobsView.vue`、`frontend/src/views/FileViewer*`/`IndexView`、`components/ai/AiChat.vue` 无 `usePetFocus` 调用；实施报告 `STAGE12-1_IMPLEMENTATION_REPORT_V1.md:46` 已明确写出“首批适配器仅 Run/Todo，文件/任务计划/AI 对话动态焦点尚未接入，模块级 fallback 仍可上报”。
- **影响**：主动关注在文件/任务计划/AI 对话视图只能上报模块级 `objectType:"none"` fallback，无法提供设计要求的文件路径、job id、ai-session id；`AttentionObserver.ts:113` 的 path fallback 还把 `/ai` 映射为 `other` 而非 `ai-chat`。由于实施报告已作为偏差披露、未虚报完成，本项定为非阻断；但用户验收前应要么补齐适配器，要么由用户明确接受“首批仅 Run/Todo”的降级范围。

#### N-02 旧前端精确键契约测试未同步更新，且测试报告“已更新”表述不准确

- **路径与证据**：`frontend/tests/pet/legacy/stage7_2/pet7_2_core_test.js:101`、`legacy/stage7_3/pet7_3_core_test.js:355`、`legacy/stage8_2/pet8_2_core_test.js:118`、`stage9_2/stage9_2_core_test.js:101` 仍写死 7 键 `activity,businessEvents,behaviorPolicy,businessReminders,uiWorldGeometry,uiWorldMove,visualPlayfulness`；仅 `stage10_4/test_stage10_4_business_reminders_core.py:142-143` 与 `stage10_6/test_stage10_6_visual_interaction_core.py:95-96` 更新为 8/6 键。`STAGE12-1_TEST_REPORT_V1.md:32` 写“既有前端键契约测试已更新为 8/6 键并随 `npm run build` 通过”，`:38` 只说明 Python 键测试未运行，未提 legacy JS 契约测试仍会失败。
- **影响**：若运行这些既有 Node 契约测试，将因键集合不匹配失败；设计 §4.1/§8.7 要求既有精确键测试同步更新，TC-20 证据不完整。构建本身不运行这些测试，暂未影响运行功能，列为非阻断；建议统一更新 legacy 测试期望键为 8/6 或明确标注 legacy 测试的适用范围，并修正测试报告措辞。

#### N-03 工作记忆 `max_recent` 配置未生效及合并/整理触发细节偏差

- **路径与证据**：`internal/server/pet_attention.go:304` 写死 `maxRecent := 20`，未调用 `s.cfg.AI.PetAttention.MaxRecent()`（配置定义/默认值见 `internal/config/pet.go:60-65`、设计 §3.1/§3.4）；`updateWorking` 在 `:305-307` 将旧 `Current` 直接 append 到 `Recent`，未按同 `(objectType,objectId,mode)` 合并；`internal/server/pet_memory.go:42-60` 的 `maybeOrganizeAfterAttention` 仅检查时间间隔，未检查设计要求的“工作记忆有变化”；`:114` 用 `SearchMemories(ctx, org, user, "", 50)` 取候选（行为等价于 `ListMemories(...,50,0)`，但超过 50 条时可能漏掉旧 pet 记忆）；`:149-166` 整理输入只包含当前一轮 `userText/answer`，未按设计“最近桌宠对话摘录最多 6 条”。
- **影响**：配置项 `max_recent` 在非默认值下不生效；同对象重复进入会产生重复 `Recent` 段；整理器在无变化时仍按间隔触发增加模型调用成本；候选截断可能影响旧 pet 记忆的 update/delete。均为行为/配置偏差，不影响来源隔离正确性，列为非阻断。建议使用配置上限、合并 current 段、记录工作记忆变更版本并在 `maybeOrganizeAfterAttention` 校验。

#### N-04 主动关注校验白名单偏宽（`objectId` 可承载自由可打印文本、`none` 可配 `edit`）

- **路径与证据**：`internal/server/pet_attention.go:172-185` 的 `validPetObjectID` 仅限制 ≤200 rune 且禁止控制字符，未限制安全路径/id 字符集（任意可打印文本均可作为 `objectId`）；`validatePetAttentionPayload`（`:187-210`）校验了 `module/objectType/mode/activityState` 枚举，但未拒绝 `objectType=="none"` 且 `mode=="edit"`（设计 §3.3 明确 `none` 对象只允许 `view`）。此外 `handlePetAttention` 在 body 校验前执行限流（`:253-263`），非法请求也消耗配额。
- **影响**：认证用户自己的客户端可把最多 200 rune 的自由文本放入 `objectId` 进入工作记忆提示词（无跨用户权限提升，属于校验/隐私设计偏差；同时 `none/edit` 与设计枚举约束不一致）。列为非阻断；建议按类型校验路径/id 字符集并补 `none` 模式约束。

#### N-05 `AttentionObserver` 敏感路由命中/开关关闭时未清空焦点，节流丢弃不补发，且无单测

- **路径与证据**：`frontend/src/living-pet/attention/AttentionObserver.ts:103-117` 在敏感路由或页面隐藏时仅返回 `null`，不清空 `current`/`recent`，也不重置 `lastObjectKey`；`:73-93` 的 `updateFocus/clearFocus` 没有敏感路由判断；`PetLayer.vue:360-361` 的 `enabled` 检查 `attention`/`enabled`/`muted`/`aiEnabled`，关闭开关时 observer 不停、不清空；`:119-128` 的 debounce `flush(false)` 若距上次上报 <10s 直接 return 且不安排延迟补发，焦点变化可能丢失直至 60s heartbeat；`:116` 恒发 `activityState:'active', idleMs:0`，未实现空闲不上报。`AttentionObserver.ts` 无对应单元测试，测试报告未单独列出敏感页单测（仅有“未新增前端集成测试/浏览器手工未执行”）。
- **影响**：敏感页期间旧焦点与停留时长会保留并在离开敏感页后继续累计上报；关闭开关/隐藏期间焦点未清空；短时间焦点切换可能丢失。未发现向敏感页发送内容或越权，列为非阻断；建议在敏感路由命中/`enabled=false`/`hidden` 时清空 current/recent 并取消 debounce，补最小单测（敏感路由表、切换清空、10s 节流补发）。

#### N-06 `make` 验证/实现细节：整理器与测试覆盖仍缺少数项

- **路径与证据**：
  - `pet_memory.go` 整理器 `add` 在冲突 `source=pet` 时直接跳过（`:219-222`），符合“不覆写”但未将同内容 pet 冲突作为 update；`pet_memory_test.go` 未覆盖桌宠 `delete` 成功路径与非 pet `remember` 回归；
  - `pet_reactor.go:104-118` 的 `attentionPend` 在队列满丢弃时不会复位，可能使该用户后续主动评估无法再次入队（`:97-101`）；
  - `internal/server/pet_reactor.go:311-313` 记录 `err` 的 warn 可能包含上游错误响应片段（设计 §5/§6 要求日志不含内容/模型输出）；
  - `frontend/src/composables/usePetFocus.ts:6-10` 的 `valid()` 未校验 `objectType` 枚举（依赖 `AttentionObserver` 二次校验；且拒绝 `none` 空 id，见 B-01）。
- **影响**：属于边界/健壮性与测试完整性缺口，不影响主要安全路径；列为非阻断，建议随手补齐。

#### N-07 条件性授权回归风险：复合工具清零 grant 后 pet 模式会回退 chatGrant

- **路径与证据**：`internal/server/ai.go:1196-1201` 在没有当前 grant 时回退 `toolGrant{Profile:"chat", AllowApproval:true,...}`；`execChatTool`（`:1277-1282`）仅在执行**复合工具**后把 `irisKeyToolGrant` 清为零值；`handleAIChat` 只在请求开始写入一次 `petGrant`（`aichat.go:76-78`）。当前 `toolsForProfile("pet")` 仅允许 `Access=read`，目录中的 `run_pipeline`/`run_job` 为 `Access=execute`（`tool_registry.go:88-89,104-107,234-238`），MCP 工具被规范为 primitive（`tool_registry.go:128-144`），因此当前不存在 pet 可调用的复合工具，不会实际触发；但若未来给 pet Profile 增加任何复合只读工具，同一请求中第一次复合工具执行后 grant 被清零，后续模型幻觉调用 `create_task`/`write_file` 等会回退 `chatGrant`（`AllowApproval=true`），可能进入审批路径。
- **影响**：当前无实际利用路径，列为非阻断；建议不要依赖“pet 无复合工具”的隐含前提，pet 模式执行后恢复原 petGrant/使用请求级只读 grant，或让 `execChatTool` 在 `ctx` 带有显式 grant 时不无条件清零，并补充 pet 模式多轮工具回归测试。

#### N-08 测试覆盖缺口（报告已披露，但不足以支撑 TC-01~TC-20 全通过声明）

- **路径与证据**：`internal/server/pet_attention_test.go:13-71` 仅测试 `validatePetAttentionPayload`、`updateWorking`/TTL 与限流函数，未通过 `httptest` 调用 `handlePetAttention`（401/400/429/审计排除未做 HTTP 断言）；`pet_reactor_test.go:94-118` 未验证开启配置时 `insertInboxMessage` 入队、DB 失败路径；`pet_reactor_test.go` 未测试 PetMind 上下文/冷却/小时上限/脏标记；无 `aichat_test.go` 对 `req.Pet` 工具表、工作记忆注入、`asyncExtractMemories` 跳过、完整 SSE/`runToolWithApproval` Deny 的 stub 测试；`AttentionObserver.ts` 无单测。测试报告 `STAGE12-1_TEST_REPORT_V1.md:26-39` 已明确披露 HTTP 路由级断言、PetMind 完整上下文、pet 模式完整 SSE/跳过 auto 计数、浏览器手工验证未执行，故按“已如实披露”不作为隐瞒型阻断；但设计验收 §8.8 要求 TC-01~TC-20 通过，当前实际证据不足以证明 TC-04/05/10/14/15/16/18/20 的完整通过。
- **影响**：若用户验收以完整 TC 证据为准，需补齐上述 http/stub/手工验证或由用户书面接受手工验证与随后补测；在此之前不应宣称质量门禁 `TC-01~TC-20` 全部完成。

## 结论与验收建议

### 整体结论

**FAIL**（`BLOCKING` 1 项：B-01；`NON-BLOCKING`：N-01 ~ N-08）。

- 后端主链路（配置、收件箱写入包装、主动关注校验/限流/审计排除、工作记忆 TTL/隔离、PetMind 只读工具与 `AllowedTools`/零值 grant、反应队列与拉取、来源隔离、`pet` 模式工具/记忆/跳过 auto 抽取）总体与 V7 设计一致，实际执行的 Go 测试、Go build/vet 与前端构建均通过且可复现。
- 但 `TodoView.vue` 的适配器 import 位于 SFC 模板之外，导致构建产物中 `setPetFocus`/`clearPetFocus` 为未定义全局引用；`/todo` 页面挂载时 `setup()` 会因 `ReferenceError` 异常，现有核心视图被破坏且 Todo 主动关注适配不生效。该问题属于行为与设计矛盾/功能故障，构成阻断。
- 其他发现均为非阻断：部分适配器/测试覆盖缺口已由报告披露但需用户接受或补齐；`max_recent` 等配置/行为细节偏差、校验偏宽、敏感页焦点清理与 grant 条件性风险建议随修复清理。

### 验收建议（不代表用户验收）

1. **修复 B-01 后再提交实施复审**：将 `TodoView.vue` 的 `usePetFocus` import 移入 `<script>` 顶部；修正无 task 时的清空路径（`clearPetFocus()` 或允许 `none/''`）；补一条能验证 `/todo` 挂载与 `setPetFocus/clearPetFocus` 不抛异常的检查（并将脚本改为 `lang="ts"` 或增加运行时 smoke），随后重新执行 `npm run build` 及相关测试。
2. **验收前处理非阻断项**：
   - 对 N-01（文件/AI Chat/AiJobs 适配器缺失）由用户明确接受“本阶段仅 Run/Todo”偏差，或补齐适配器；
   - 更新 N-02 的 legacy 精确键契约测试期望或明确其不适用于本阶段，并修正测试报告“已全部更新”的表述；
   - 修复 N-03（使用 `MaxRecent()`、合并 current 段、检查工作记忆变化）、N-04（`objectId` 字符校验/`none` 模式约束）、N-05（敏感路由/开关关闭清空焦点、节流补发与最小单测）、N-07（避免 pet 复合工具后续回退 chatGrant）；
   - 若要求完整质量门禁，按 N-08 补齐 HTTP 级、PetMind/`pet` 模式 stub 及浏览器手工验证证据，或在验收记录中明确接受当前验证边界。
3. **治理事项**：本报告仅创建 `DEL-087` 报告文件；建议 Maintainer 在修复并复审后登记状态及更新 `STAGES.md`（当前仍写设计 V7 待批准/实施未授权）。本报告结论不等同于设计批准、实施授权或用户验收；未 commit/push/deploy。
