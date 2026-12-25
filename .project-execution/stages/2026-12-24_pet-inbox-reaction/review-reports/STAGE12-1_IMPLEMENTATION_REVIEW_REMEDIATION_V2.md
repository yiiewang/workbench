# STAGE12-1 独立实施审查整改复审报告（DEL-089 / V2 / 第 3 轮）

## 首屏摘要（面向人）

- **一句话结论**：**CONDITIONAL PASS（无阻断项；B-02 已关闭）**。4 个旧前端核心测试的 `PET_FEATURE_KEYS` 精确键断言以及默认/持久化 flags 断言均已一致更新为 8 键（含 `attention:false`，排序键含 `attention`）；只读复跑确认 attention 相关失败已全部消失（`stage7_2` 83/0、`stage9_2` 35/0 全通过；`stage7_3` 91/9、`stage8_2` 58/2 的残留失败为与本阶段无关的既有 behaviorPolicy/几何基线差异，非 attention 键断言）。`AttentionObserver.flush` 已在未开启或命中敏感路由时先执行 `resetOnDenied()` 清空 `current/recent/lastObjectKey`，关闭/敏感清空要求已达到。剩余非阻断项仅**部分如实披露**、测试报告 V1 的 TC-20 措辞仍未修正，因此给有条件的通过建议，而非无保留 PASS。
- **当前状态**：本报告仅对 `stage12-1` 第 2 轮 B-02 整改及 `AttentionObserver` 修复做第 3 轮独立复审；未修改任何源码/测试/配置/文档/既有报告，未 commit/push/deploy；结论不代表用户验收。
- **需要谁做什么**：
  1. Implementer/测试报告维护者：修正 `STAGE12-1_TEST_REPORT_V1.md` 的 TC-20 表述（旧核心测试并非“随 `npm run build` 通过”，应记录 4 个测试的只读复跑结果，并注明 `stage7_3` 9 项、`stage8_2` 2 项残留失败为既有无关差异）；
  2. 用户验收记录中逐项确认剩余非阻断范围（Run/Todo 之外的动态焦点适配器未接入、`max_recent` 缺独立单测、HTTP/SSE stub/浏览器覆盖缺口、复合工具 grant 条件性风险、N-04 校验偏宽/限流顺序等）；
  3. 可进入用户验收（附带上述文档修正与已知非阻断范围声明）；B-02 无须再整改。
- **阻断项速览**：**无**。

> Deliverable ID：`DEL-089`
> Stage ID：`stage12-1` / Task ID：`TASK-001`
> 日期：`2026-12-24`
> 类型：`IMPLEMENTATION_REVIEW`（整改复审，第 3 轮）
> 审查对象：`stage12-1` B-02 整改（4 个旧前端核心测试 flags 断言 8 键、`AttentionObserver.ts`）与实施报告 §5
> 审查结论：**CONDITIONAL PASS**

## 元数据

| 字段 | 值 |
|---|---|
| Deliverable ID | `DEL-089` |
| Stage ID / Task ID | `stage12-1` / `TASK-001` |
| 日期 | `2026-12-24` |
| Artifact Type | `IMPLEMENTATION_REVIEW`（整改复审，第 3 轮） |
| Reviewer | 独立 Reviewer（未参与 `stage12-1` 的设计、实施、测试、整改及前序决策） |
| 审查对象版本 | 第 2 轮整改复审 `DEL-088`、Implementation Report V1 `DEL-085` §5、待审测试文件 4 份、`AttentionObserver.ts`、当前工作区源码/配置 |
| 输出文件 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/review-reports/STAGE12-1_IMPLEMENTATION_REVIEW_REMEDIATION_V2.md` |
| 报告版本 | V2（第 3 轮复审） |
| 报告自身状态 | 仅创建本审查报告；未修改 `MANIFEST.md`、源码、测试、配置、文档或既有报告；未 commit/push/deploy |

**Reviewer 独立性声明**：本人未参与 `stage12-1` 的设计、实施、测试、整改、前序决策或任何文档修订。本报告基于只读文档、当前工作区源码与只读复跑完成；复跑使用既有 Vite 开发服务 `http://127.0.0.1:4000` 与临时 headless Chrome（用户数据目录 `/tmp/reviewer_chrome_profile`，结果目录 `/tmp/reviewer_pet_results`），临时浏览器已停止，未向仓库写入任何文件（除创建本报告外）。本报告结论不构成用户验收、不替代 Maintainer 登记状态，也不授权 commit/push/deploy。

## 审查对象与命令记录

### 审查对象

| 对象 | 路径 |
|---|---|
| 第 2 轮整改复审（FAIL B-02） | `.project-execution/stages/2026-12-24_pet-inbox-reaction/review-reports/STAGE12-1_IMPLEMENTATION_REVIEW_REMEDIATION_V1.md`（`DEL-088`） |
| 实施报告（含 §5） | `.project-execution/stages/2026-12-24_pet-inbox-reaction/implementation-reports/STAGE12-1_IMPLEMENTATION_REPORT_V1.md` |
| 测试报告 V1 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/test-reports/STAGE12-1_TEST_REPORT_V1.md` |
| 4 个旧前端核心测试 | `frontend/tests/pet/legacy/stage7_2/pet7_2_core_test.js`、`legacy/stage7_3/pet7_3_core_test.js`、`legacy/stage8_2/pet8_2_core_test.js`、`frontend/tests/pet/stage9_2/stage9_2_core_test.js` |
| 观察器修复 | `frontend/src/living-pet/attention/AttentionObserver.ts` |
| 键契约与默认值实现 | `frontend/src/platform/events/types.ts`、`frontend/src/living-pet/runtime/FeatureFlags.ts`、`frontend/src/living-pet/runtime/PetFeatureConsent.ts` |

基线：`git log --oneline -1` → `3f6fc63`；工作区未提交变更范围与第 2 轮一致，本次复审未新增/修改任何跟踪文件（仅创建本报告）。

### 实际运行的验证命令（只读）

| # | 命令 / 方式 | 实测结果 |
|---|---|---|
| 1 | 静态核对：检索 4 个测试中全部 `PET_FEATURE_KEYS`、`getState()`、`parsed.flags`、`raw.flags`、`visualPlayfulness`/`businessReminders` 断言位置 | **通过**：4 个文件所有精确键/默认/持久化断言均为 8 键（证据见下节） |
| 2 | 只读复跑 `python3 frontend/tests/pet/legacy/stage7_2/run_pet7_2_core_test.py 9512 http://127.0.0.1:4000`（`PET_TEST_RESULT_DIR=/tmp/reviewer_pet_results`） | **PASS**：`STAGE7_2_CORE ok= True total= 83 failed= 0`，exit 0 |
| 3 | 只读复跑 `python3 frontend/tests/pet/legacy/stage7_3/run_pet7_3_core_test.py 9512 http://127.0.0.1:4000` | **PARTIAL**：`STAGE7_3_CORE ok= False total= 91 failed= 9`，exit 1；9 项均为 behaviorPolicy/`ai-panel-opened`/`job.run` 既有行为差异（见下），无 attention 键失败 |
| 4 | 只读复跑 `python3 frontend/tests/pet/legacy/stage8_2/run_pet8_2_core_test.py 9512 http://127.0.0.1:4000` | **PARTIAL**：`STAGE8_2_CORE ok= False total= 58 failed= 2`，exit 1；2 项为几何快照基线差异（`snapshot_8px_quantized_and_fields`、`intersection_partial_and_outside_clipped`），无 attention 键失败 |
| 5 | 只读复跑 `python3 frontend/tests/pet/stage9_2/run_stage9_2_core_test.py 9512 http://127.0.0.1:4000` | **PASS**：`STAGE9_2_CORE ok= True total= 35 failed= 0`，exit 0 |

> 说明：复跑仅读取 `frontend` 源码通过既有运行中的 Vite 开发服务（127.0.0.1:4000）加载到临时 headless Chrome，结果 JSON 写入 `/tmp/reviewer_pet_results`，未写入仓库；复跑结束后已停止临时浏览器。

### 残留失败的归因（与 B-02/attention 无关）

- `stage7_3` 9 项失败集中在 `behavior_candidates_only_expected_events`、`behavior_candidate_source_authorization`、`behavior_policy_*`、`coord_*`，根因是 `frontend/src/living-pet/behavior/PetBehaviorPolicy.ts:242-275` 已在 2026-12-24 16:47（早于本阶段 12-25 实施/报告时间）移除 `ai-panel-opened`/`job.run` 的 look 候选，属于既有未提交前置改动（`DEL-079` 范围），非本阶段 B-02 或 attention 改动；旧测试仍按旧行为断言。
- `stage8_2` 2 项失败为几何快照断言（实际 `contentArea` 776x440、`partialRegion.rect.width` 16，期望 800x600/40），为测试页面布局/视口基线差异，与 `FeatureFlags`/`attention` 无关。
- 这两类失败在第 2 轮报告 `DEL-088:56,111` 已记录为既有无关差异，本轮复跑数量与第 2 轮扣除 attention 项后的数量完全一致（7_3：11−2=9；8_2：4−2=2）。

## B-02 核对

| 核对项 | 结果 | 证据 / 说明 |
|---|---|---|
| `stage7_2` 默认/持久化 flags 断言 8 键 | **通过** | `pet7_2_core_test.js:101` `PET_FEATURE_KEYS` 精确字符串含 `attention`；`:154` `getState()` 期望对象含 `attention:false`；`:169` 排序键列表为 `activity,attention,behaviorPolicy,businessEvents,businessReminders,uiWorldGeometry,uiWorldMove,visualPlayfulness`（8 键）。 |
| `stage7_3` 默认/持久化 flags 断言 8 键 | **通过** | `pet7_3_core_test.js:355` 精确键含 `attention`；`:361` `getState().flags` 期望对象含 `attention:false`；`:377` `Object.keys(raw.flags).sort()` 8 键列表含 `attention`。 |
| `stage8_2` 默认/持久化 flags 断言 8 键 | **通过** | `pet8_2_core_test.js:118` 精确键含 `attention`；`:124` `getState().flags` 期望对象含 `attention:false`；`:150` 持久化键排序 8 键含 `attention`。 |
| `stage9_2` 默认 flags 断言 8 键 | **通过** | `stage9_2_core_test.js:101` 精确键含 `attention`；`:106-109` `getState()` 期望对象含 `attention:false`。 |
| 与实现一致 | **通过** | `frontend/src/platform/events/types.ts:123` `PET_FEATURE_KEYS` 已含第 8 键 `attention`；`FeatureFlags.ts:18-30` 默认对象与 `:53-64` `createDefaultFlags()` 均含 `attention:false`；`getState()`/持久化通过 `isFeatureKey`/全量 flags 输出 8 键。 |
| 实测复跑 | **attention 相关项全部通过** | 命令 #2/#5 全通过；命令 #3/#4 仅剩与 attention 无关的既有差异；第 2 轮记录的 attention 键失败（7_2 2 项、7_3 2 项、8_2 2 项、9_2 1 项）均已消失。 |
| 实施报告 §4/§5 一致性 | **基本一致（测试报告仍滞后）** | 实施报告 §4 所写“4 个旧前端精确键测试已更新为 8 键”在本次整改后已符合事实；§5 `:67` 披露已更新为 8 键（含 `attention:false`、排序键含 `attention`），`:70` 如实注明“未由 Maintainer 独立执行 Python 测试脚本，交由复审确认”。但 `STAGE12-1_TEST_REPORT_V1.md:32` 仍称 TC-20“已更新为 8/6 键并随 `npm run build` 通过”，`:41-45` 仍称旧 Python 测试“已更新但未运行”，未记录本轮复跑结果及 7_3/8_2 残留失败，属非阻断披露滞后。 |

**B-02 结论：已关闭。**

## `AttentionObserver` 关闭/敏感清空核对

| 核对项 | 结果 | 证据 / 说明 |
|---|---|---|
| 命中敏感路由时清空 | **通过** | `AttentionObserver.ts:103-107` `resetOnDenied()` 清空 `current`/`lastObjectKey`/`recent`；`:127` `flush()` 在 `isSensitiveRoute(getRoutePath())` 时先 `resetOnDenied()` 并 return；`:112` `buildPayload()` 同样处理。 |
| 关闭开关时清空（含 `flush` 中 reset） | **通过（达到本轮要求）** | `AttentionObserver.ts:127` 已改为 `flush()` 开头统一检查 `!this.opts.enabled() || isSensitiveRoute(...)` 并执行 `resetOnDenied()` 后 return，不再存在第 2 轮 `:125-126` 提前 return 导致 `buildPayload()` 中 `enabled()===false` 分支不可达的问题；`:110` 分支与 `:127` 一致。关闭期间心跳/debounce 触发的 `flush` 均会清空本地状态。 |
| 细微残留（非阻断） | **观察项** | `updateFocus()`（`:73-87`）未检查 `enabled()`，关闭后到下一次 `flush` 前仍可能记录当前焦点；`resetOnDenied()` 未取消已排期的 `debounce` 定时器；`activityState` 仍固定 `'active'`/`idleMs:0`（`:122`）；`AttentionObserver`/`usePetFocus` 仍无独立单测。均不构成阻断，建议后续补测/收敛。 |

**`AttentionObserver` 关闭/敏感清空结论：达到要求（存在非阻断细微残留）。**

## 剩余未整改项披露与阻断判定

| 项目 | §5 披露情况 | 复审核对 |
|---|---|---|
| 文件/AI Chat/AiJobs 动态焦点适配器未接入 | 已披露（§5 `:69`） | 属实，仍仅 Run/Todo 调用 `usePetFocus` |
| `max_recent` 无独立单测 | 已披露（§5 `:69`） | 属实，`pet_attention_test.go` 无覆盖 |
| HTTP 级/SSE stub/浏览器覆盖不足 | 已披露（§5 `:69`） | 属实；真实模型/浏览器手工验证仍缺 |
| `pet` 模式复合工具清零 grant 边界未测 | 已披露（§5 `:69`） | 属实（N-07 条件性风险仍在） |
| N-04 校验白名单偏宽、先限流后校验 | **未披露** | `pet_attention.go:172-210,253-263` 未改，需在验收记录明确接受或后续补齐 |
| N-05 其他残留（节流窗口丢弃不补发、页面隐藏不清空、`activityState` 固定、无单测） | **未披露** | `AttentionObserver.ts:73-87,111,122,130` 仍在；非阻断 |
| N-06 边界细节（队列满 `attentionPend` 不复位、warn 记录原始 err、缺 delete 独立用例） | **未披露** | 非阻断 |
| `stage7_3` 9 项 / `stage8_2` 2 项既有残留失败与测试报告 TC-20 表述滞后 | **未在报告修正** | 非本阶段/非 attention 引入；建议在测试报告或验收记录注明，避免误读为 B-02 未修的失败 |

### 阻断判定

- **具体失败**：无本阶段/B-02 新增具体失败；B-02 涉及的 attention 键断言已全部通过。`stage7_3`/`stage8_2` 残留失败为既有无关基线差异（见“残留失败的归因”），非阻断。
- **权限/敏感**：未发现本次整改引入权限或隐私回归；`AttentionObserver` 关闭开关与敏感路由均清空本地状态且不上报。
- **验收不可验证**：实施报告 §5 `:70` 已如实说明未由 Maintainer 运行 Python 测试脚本、由复审确认；本轮已由独立 Reviewer 只读复跑并记录结果。真实模型/浏览器手工验证仍属已知验收范围限制，需用户在验收时确认。
- **结论**：**无阻断项**。

## 结论与验收建议

### 整体结论

**CONDITIONAL PASS**（`BLOCKING`：无；`NON-BLOCKING`：测试报告 TC-20 与残留失败披露滞后、N-04/N-05 残留/N-06 未披露、N-07 条件性风险、N-08 测试缺口）。

- **B-02 已关闭**：4 个旧前端核心测试的 `PET_FEATURE_KEYS`、默认 `getState()`、持久化 flags 键列表已全部更新为 8 键（含 `attention:false`，排序键含 `attention`）；只读复跑 attention 相关项全部通过（`stage7_2` 83/0、`stage9_2` 35/0 全通过；`stage7_3` 91/9、`stage8_2` 58/2 残留均为与本阶段无关的既有基线差异）。
- **`AttentionObserver` 已达到关闭/敏感清空要求**：`flush()` 在 `:127` 统一判断 `!enabled() || isSensitiveRoute(...)` 并 `resetOnDenied()`；`buildPayload()` 同步兜底。
- **剩余非阻断项披露不完整**：§5 已披露 4 类主要未整改/缺口，但 N-04、N-05 残留、N-06 与测试报告 TC-20 滞后未逐项披露；不影响本轮无阻断结论，但影响验收口径完整性。

### 是否可进入用户验收

**可进入用户验收（附带条件，不代表用户验收已完成）**：

1. 建议在进入验收前由 Implementer/测试报告维护者修正 `STAGE12-1_TEST_REPORT_V1.md:32,41-45` 的 TC-20 表述，记录本轮只读复跑结果（7_2 83/0、7_3 91/9、8_2 58/2、9_2 35/0），并注明 7_3/8_2 残留失败为既有无关基线差异；
2. 用户验收记录应逐项明确接受剩余非阻断范围：Run/Todo 之外适配器未接入、`max_recent` 缺单测、HTTP/SSE stub/浏览器手工覆盖缺口、复合工具 grant 条件性风险、N-04 校验偏宽与限流顺序、N-05 残留细节、N-06 边界细节，或安排后续补齐；
3. 本轮不要求任何进一步代码整改即可关闭 B-02；本报告仅创建 `DEL-089` 报告文件，未提交/推送/部署，未修改任何其他文件。
