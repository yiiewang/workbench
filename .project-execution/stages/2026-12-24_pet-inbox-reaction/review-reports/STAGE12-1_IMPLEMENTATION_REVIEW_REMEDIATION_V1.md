# STAGE12-1 独立实施审查整改复审报告（DEL-088 / V1）

## 首屏摘要（面向人）

- **一句话结论**：**FAIL（B-01 已关闭；阻断项 1 项：B-02）**。`TodoView.vue` 的 `usePetFocus` import 已移入 `<script>` 顶部，`usePetFocus.ts` 已允许 `objectType:'none' + objectId:'' + mode:'view'` 并继续校验动态对象，前端构建产物中 `setPetFocus`/`clearPetFocus` 已是绑定导入而非未定义全局引用，B-01 关闭。但首轮 N-02 的“4 个旧前端精确键测试已同步更新为 8 键”仅更新了每份测试里的一处 `PET_FEATURE_KEYS` 精确字符串断言，**同一批测试文件中仍有多处默认/持久化 flags 断言写死 7 键，实测 4 个测试全部失败**，与实施报告整改声明不一致，构成具体失败（B-02）。此外，`AttentionObserver` 仅在敏感路由命中时清空焦点，“关闭开关时清空 current/recent/lastObjectKey”的整改声明因 `flush()` 提前 return 实际不成立（非阻断）；`max_recent` 已接入配置生效。
- **当前状态**：本报告仅对 `stage12-1` 第 1 轮 B-01 与相关整改进行独立复审；不修改源码/测试/配置/文档/既有报告，结论不代表用户验收，不改变 Manifest 或其他治理文档。
- **需要谁做什么**：Implementer 修复 B-02（补齐 4 个旧前端测试中的 7 键断言为 8 键并复跑通过，同时修正实施/测试报告措辞）；建议顺手修正 `AttentionObserver` 关闭开关清空逻辑并如实披露剩余未整改非阻断项，再提交复审/进入用户验收。
- **阻断项速览**：`B-02` 4 个旧前端精确键契约测试仍因 7 键断言失败（`legacy/stage7_2`、`legacy/stage7_3`、`legacy/stage8_2`、`stage9_2`）。

> Deliverable ID：`DEL-088`
> Stage ID：`stage12-1` / Task ID：`TASK-001`
> 日期：`2026-12-24`
> 类型：`IMPLEMENTATION_REVIEW`（整改复审）
> 审查对象：`stage12-1` B-01 及整改（Design V7、DEL-087 审查报告、实施/测试报告补充章节与工作区实际变更）
> 审查结论：**FAIL**

## 元数据

| 字段 | 值 |
|---|---|
| Deliverable ID | `DEL-088` |
| Stage ID / Task ID | `stage12-1` / `TASK-001` |
| 日期 | `2026-12-24` |
| Artifact Type | `IMPLEMENTATION_REVIEW`（整改复审） |
| Reviewer | 独立 Reviewer（未参与 `stage12-1` 的设计、实施、测试、整改及前序决策） |
| 审查对象版本 | Design V7（`DEL-049`）、第 1 轮实施审查 `DEL-087`、Implementation Report V1（`DEL-085` 含 §4 整改）、Test Report V1（`DEL-086` 含整改后复测）、当前工作区代码与构建产物 |
| 输出文件 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/review-reports/STAGE12-1_IMPLEMENTATION_REVIEW_REMEDIATION_V1.md` |
| 报告版本 | V1 |
| 报告自身状态 | 仅创建本审查报告；未修改 `MANIFEST.md`、源码、测试、配置、文档或既有报告；未 commit/push/deploy |

**Reviewer 独立性声明**：本人未参与 `stage12-1` 的设计、实施、测试、整改、前序决策或任何文档修订。本报告基于只读文档、当前工作区源码/构建产物与 `git status/diff` 完成；仅执行了构建、Go 定向测试及既有前端契约测试的只读复跑（测试结果写入 `/tmp`，未写入仓库；临时无头浏览器已停止），未修改任何源码/测试/配置/文档或既有报告（除创建本报告文件外）。本报告结论不构成用户验收、不替代 Maintainer 登记状态，也不授权 commit/push/deploy。

## 审查对象与命令记录

### 审查对象

| 对象 | 路径 |
|---|---|
| 第 1 轮实施审查（FAIL B-01） | `.project-execution/stages/2026-12-24_pet-inbox-reaction/review-reports/STAGE12-1_IMPLEMENTATION_REVIEW_V1.md`（`DEL-087`） |
| 设计 V7 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/design/STAGE12-1_DESIGN_PET_INBOX_REACTION.md` |
| 实施报告（含 §4 整改） | `.project-execution/stages/2026-12-24_pet-inbox-reaction/implementation-reports/STAGE12-1_IMPLEMENTATION_REPORT_V1.md` |
| 测试报告（含 B-01 整改后复测） | `.project-execution/stages/2026-12-24_pet-inbox-reaction/test-reports/STAGE12-1_TEST_REPORT_V1.md` |
| 重点整改文件 | `frontend/src/views/TodoView.vue`、`frontend/src/composables/usePetFocus.ts`、`frontend/src/living-pet/attention/AttentionObserver.ts`、`frontend/src/components/pet/PetLayer.vue`、`internal/server/pet_attention.go`、`internal/server/pet_reactor.go`、`internal/config/pet.go`、`CHANGELOG.md` |
| 旧前端键测试 | `frontend/tests/pet/legacy/stage7_2/pet7_2_core_test.js`、`legacy/stage7_3/pet7_3_core_test.js`、`legacy/stage8_2/pet8_2_core_test.js`、`frontend/tests/pet/stage9_2/stage9_2_core_test.js` |

基线：`git log --oneline -1` → `3f6fc63`；`git status --short` 为 48 项未提交变更/新增文件，与整改前范围一致，本次复审未新增/修改任何跟踪文件（`frontend/dist` 为构建产物且未被跟踪）。

### 实际运行的验证命令（只读）

| # | 命令 | 实测结果 |
|---|---|---|
| 1 | `cd frontend && npm run build` | **PASS**：token 门禁、`vue-tsc --noEmit`、`vite build` 均通过；生成 `frontend/dist/assets/TodoView-Dvf9Fk1P.js` 等产物 |
| 2 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/server -run 'TestPet\|TestToolGrantAllowedTools' -count=1` | **PASS**：`ok github.com/yiiewang/workbench/internal/server 6.805s` |
| 3 | `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...` | **PASS** |
| 4 | 构建产物绑定检查（node 读取 `frontend/dist/assets/TodoView-Dvf9Fk1P.js` 及 `index-C4w0SsU6.js`） | **PASS**：TodoView chunk 顶部从 index chunk 导入别名 `Kt`/`os`（`as` 映射 `aC`/`aD`），index chunk 中 `aC`/`aD` 分别导出 `I_`/`C_`，定义为 `function I_(t){...}`（`setPetFocus`）与 `function C_(...){...}`（`clearPetFocus`）；构建产物无未绑定的 `setPetFocus`/`clearPetFocus` 全局引用 |
| 5 | 既有前端核心契约测试复跑（使用已在运行的只读 Vite 开发服务 `http://127.0.0.1:4000` + 临时 headless Chrome `:9512`，`PET_TEST_RESULT_DIR=/tmp`，未写仓库） | **4 项均 FAIL**：`STAGE7_2_CORE total=83 failed=2`（`featureflags_default_off`、`featureflags_persist_versioned_format`）；`STAGE7_3_CORE total=91 failed=11`（其中 2 项为 attention 键断言：`featureflags_behaviorPolicy_default_false`、`featureflags_behaviorPolicy_persist_versioned`，其余 9 项为既有 behaviorPolicy 基线差异）；`STAGE8_2_CORE total=58 failed=4`（2 项为 attention 键断言：`ff_default_uiWorldGeometry_false`、`ff_uiWorldGeometry_persist_no_auto_enable`，另 2 项为既有几何快照差异）；`STAGE9_2_CORE total=35 failed=1`（`ff_defaults_both_world_flags_false`） |

> 说明：命令 5 中所有 attention 引发的失败均因测试仍期望 7 键，而 `PetFeatureFlags.getState()`/持久化状态已包含第 8 键 `attention:false`。临时 headless Chrome 已停止；测试结果仅落在 `/tmp`。

## B-01 与首轮非阻断项核对

### B-01 关闭核对

| 核对项 | 结果 | 证据 / 说明 |
|---|---|---|
| `TodoView.vue` 的 `setPetFocus`/`clearPetFocus` import 位于 `<script>` 内 | **通过（已关闭）** | `frontend/src/views/TodoView.vue:1-4`：`<script>` 起始后第 4 行即 `import { setPetFocus, clearPetFocus } from '../composables/usePetFocus'`；文件末尾 `</template>` 后仅剩注释（tail 无 import）；`setup()` 中 `watch(...)`/`onUnmounted` 见 `TodoView.vue:48-53`。 |
| 构建产物不再有未定义引用 | **通过（已关闭）** | 见命令记录 #4：`TodoView` chunk 通过 ESM `import{... as Kt, ... as os} from "./index-C4w0SsU6.js"` 引用，index chunk 导出 `aC: I_`、`aD: C_`，且 `I_`/`C_` 具有实际函数定义（分别赋值 `Rl` 并调用 sink / 将 `Rl=null` 并调用 sink）。 |
| `usePetFocus.ts` 允许模块级/清空焦点且仍校验动态对象 | **通过（已关闭）** | `frontend/src/composables/usePetFocus.ts:6-12`：`mode` 必须为 `view/edit`；`module` 在 8 个枚举内；`objectType === 'none'` 时仅允许 `objectId === '' && mode === 'view'`；其他类型仍校验 `objectId` 非空、长度 ≤200、无控制字符且类型在 `file/task/job/run/inbox-message/ai-session` 内；`setPetFocus` 拒绝非法对象（`:18-22`），`clearPetFocus` 清空（`:24-27`）。与 `TodoView.vue:50-51` 的清空/对象两种写法一致。 |
| 整改是否引入新问题 | **未发现新增阻断/功能问题** | 构建通过、绑定有效；`AttentionObserver` 敏感路由清空逻辑见下表；`max_recent` 接入未破坏既有测试（Go 定向测试通过）。次要演化观察：`TodoView.vue` 仍为普通 `<script>`（未改 `lang="ts"`），后续此类未定义符号仍无法被 `vue-tsc` 捕获；另 `TodoView` 注释说明页面被 `KeepAlive` 缓存（`TodoView.vue:88`），离开时 `onUnmounted` 不触发而是 watcher 因 `route.query.task` 变为空调用 `setPetFocus(none)`，可能使非适配页残留 `todo/none` 焦点，属既有实现细节、非 B-01 回归，列为非阻断观察。 |

**B-01 结论：已关闭。**

### 首轮非阻断项整改核对

| 首轮项 | 整改声明 | 复审结果 | 证据 / 说明 |
|---|---|---|---|
| N-02 旧前端键测试 | “同步更新 4 个旧前端精确键测试（legacy 7.2/7.3/8.2、stage9_2）为 8 键” | **不通过（B-02）** | 4 个文件仅更新了各自一处 `PET_FEATURE_KEYS` 精确字符串断言（`7_2:101`、`7_3:355`、`8_2:118`、`9_2:101`），但同文件默认/持久化状态断言仍写死 7 键：`7_2:154,169`、`7_3:359-361,377`、`8_2:121-125,150`、`9_2:105-109`。实测 4 个核心测试均失败，其中 attention 键相关失败为：7_2 2 项、7_3 2 项、8_2 2 项、9_2 1 项。与整改报告“已同步更新为 8 键”不一致；测试报告 `:32`“既有前端键契约测试已更新为 8/6 键并随 `npm run build` 通过”仍不准确（`npm run build` 不运行这些契约测试，且 4 项测试仍失败）。 |
| N-03 `max_recent` | “`max_recent` 从 `ai.pet_attention` 配置生效” | **部分通过** | `internal/server/pet_attention.go:264-270` 在 `handlePetAttention` 中首次将 `st.maxRecent` 设为 `s.cfg.AI.PetAttention.MaxRecent()`（定义见 `internal/config/pet.go:60-65`，默认 20），`updateWorking` 在 `:309-312,335-336` 使用该上限；同时 `:313` 已避免相同 current 重复入 recent，`:317-334` 按 `(objectType,objectId,mode)` 合并（设计 §3.4 要求）。遗留：无针对非默认 `max_recent` 的单测（`pet_attention_test.go` 未覆盖）；`st.maxRecent` 仅在首次 HTTP 写入时惰性初始化，测试直接调用 `updateWorking` 时仍回退 20；组织切换仍替换旧条目（`:305-307`）。 |
| N-03 其余细节 | 未声明整改 | **未整改且未在整改报告披露** | `internal/server/pet_memory.go:42-60` 仍只检查时间间隔、未检查“工作记忆有变化”；`:114` 仍用 `SearchMemories(...,50)`；`:149-166` 整理输入仍仅为当前 `userText/answer`，非“最近最多 6 条桌宠对话”。 |
| N-05 敏感路由清空 | “命中敏感路由时清空 current/recent/`lastObjectKey`” | **通过** | `frontend/src/living-pet/attention/AttentionObserver.ts:103-107` 的 `resetOnDenied()` 清空 `current`/`lastObjectKey`/`recent`；`:109-112` 在 `buildPayload()` 命中敏感路由或 `enabled()===false` 时调用并返回 `null`；`flush()` 在 `:130-133` 获取 payload 后不上报。 |
| N-05 关闭开关清空 | “关闭开关…时清空 current/recent/lastObjectKey” | **不成立（非阻断）** | `AttentionObserver.ts:125-126` 的 `flush()` 在 `!this.started || !this.opts.enabled()` 时直接 return，早于 `:130` 的 `buildPayload()` 调用，因此 `:110` 的 `enabled()===false` 分支实际不可达，关闭开关不会执行 `resetOnDenied()`；`PetLayer.vue` 仅在挂载/卸载时 `start()/stop()`（`:2387-2388,2443-2444`），无切换 `attention` 开关时停止/清空 observer 的 watch；`updateFocus`（`:73-87`）也未检查 `enabled()`。结果：关闭期间本地仍保留/累积焦点与停留，重新开启后可能带旧停留上报；关闭期间确实不上报（`:126` return），无泄漏到网络。整改报告该句描述不准确。 |
| N-05 其他 | 未声明整改 | **未整改** | 节流窗口内 debounce flush 被丢弃且不补发（`:125-134`）；页面隐藏仅 return `null`、不清空（`:111`）；`activityState` 仍恒为 `active`/`idleMs:0`（`:122`）；`AttentionObserver.ts` 仍无单元测试（全仓搜索无对应测试引用）。 |
| N-04 校验白名单 | 未声明整改 | **未整改且未披露** | `internal/server/pet_attention.go:172-185` 仍只限长度/控制字符，未限制自由可打印文本；`:187-210` 仍未拒绝 `objectType:"none" && mode:"edit"`；`:253-263` 仍先限流后解析/校验 body。 |
| N-01 适配器范围 | 实施报告 §2 仍披露“首批适配器仅 Run/Todo” | **未整改（已披露偏差）** | 仅 `frontend/src/views/RunView.vue:2,16-21` 与 `frontend/src/views/TodoView.vue:4,48-53` 调用 `usePetFocus`；`AiJobsView.vue`/`IndexView`/`FileViewer`/`AiChat.vue` 未接入。验收 §8.2 动态对象覆盖仍不完整，需用户明确接受降级范围或后续补齐。 |
| N-06 边界细节 | 未声明整改（usePetFocus 校验已改善） | **部分整改、其余未披露** | `usePetFocus.ts:8-11` 已校验 `objectType` 枚举；`pet_reactor.go:98-102,105-119` 队列满丢弃时 `attentionPend` 仍不复位；`pet_reactor.go:313` warn 仍记录原始 `err`；`pet_memory_test.go` 仍无桌宠 `delete` 独立成功用例。 |
| N-07 复合工具 grant 清零 | 未声明整改 | **未整改且未披露** | `internal/server/ai.go:1277-1283` 执行复合工具后仍写零值 grant；`internal/server/aichat.go:74-78` 仅在请求开始写一次 `petGrant`。当前 pet Profile 无复合只读工具，仍属条件性风险。 |
| N-08 测试覆盖缺口 | 测试报告仍披露部分缺口 | **未整改；披露仍不完整** | 无 HTTP `httptest` 级 401/400/429/审计断言；无 PetMind 完整上下文/`pet` 模式 SSE/跳过 auto 抽取计数 stub 测试；无 `AttentionObserver`/`usePetFocus` 单测；无 `max_recent` 生效测试；测试报告仍称 TC-20 键测试“已更新…随 build 通过”，未修正。 |

### 剩余未整改非阻断项对验收的影响

- N-01（文件/AI Chat/AiJobs 适配器缺失）已由实施报告 §2 如实披露为已知偏差，但设计中验收 §8.2 要求多视图动态 id；若用户以完整设计验收，需接受“首批仅 Run/Todo”范围或补齐适配器。
- N-03 剩余、N-04、N-05 残留、N-06、N-07 在整改报告中未逐项披露为“仍未整改”；不阻断本轮 B-01 关闭，但应在进入用户验收前明确列为已知非阻断项或补齐。
- N-08 的测试缺口仍在测试报告“未覆盖/限制”中披露（真实模型/浏览器/HTTP/stub 未验证），用户验收若要求 TC-01~TC-20 完整证据，仍需补测或书面接受范围。
- 结论：除 B-02 外，其余均属非阻断；不影响 B-01 关闭结论，但会影响“完整验收证据/完整设计验收”的声明口径。

## 发现清单

### BLOCKING

#### B-02 4 个旧前端精确键契约测试整改不完整，实测仍失败，与整改报告声明不一致

- **路径与代码证据**：
  - 已更新的仅有键列表字符串：`frontend/tests/pet/legacy/stage7_2/pet7_2_core_test.js:101`、`legacy/stage7_3/pet7_3_core_test.js:355`、`legacy/stage8_2/pet8_2_core_test.js:118`、`frontend/tests/pet/stage9_2/stage9_2_core_test.js:101`；
  - 仍写死 7 键的默认/持久化状态断言：
    - `legacy/stage7_2/pet7_2_core_test.js:154`（`featureflags_default_off` 比较 `getState()`）、`:169`（`featureflags_persist_versioned_format` 比较 `Object.keys(parsed.flags)`）；
    - `legacy/stage7_3/pet7_3_core_test.js:359-361`（`featureflags_behaviorPolicy_default_false` 比较 `getState().flags`）、`:377`（`featureflags_behaviorPolicy_persist_versioned` 比较 `Object.keys(raw.flags)`）；
    - `legacy/stage8_2/pet8_2_core_test.js:121-125`（`ff_default_uiWorldGeometry_false` 比较 `getState().flags`）、`:150`（`ff_uiWorldGeometry_persist_no_auto_enable` 比较 `Object.keys(raw.flags)`）；
    - `frontend/tests/pet/stage9_2/stage9_2_core_test.js:105-109`（`ff_defaults_both_world_flags_false` 比较 `getState()`）。
  - 而 `frontend/src/living-pet/runtime/FeatureFlags.ts:18-30,53-64,90-95` 已将 `attention:false` 作为第 8 键纳入默认状态与 `getState()`/持久化输出。
  - 实测（命令记录 #5）：4 个核心测试分别 `failed=2`、`failed=11`（其中 2 项为本项，另 9 项为既有行为策略差异）、`failed=4`（其中 2 项为本项，另 2 项为既有几何快照差异）、`failed=1`；失败详情均显示实际 flags 包含 `attention:false` 而测试期望对象/键列表无 `attention`。
- **影响**：设计 §4.1/§8.7 要求 `attention` 接入 `PET_FEATURE_KEYS`/`FeatureFlags`/`PetFeatureConsent` 且“既有精确键测试同步更新”。当前 4 个既有契约测试仍为具体失败，整改报告 §4“同步更新 4 个旧前端精确键测试（legacy 7.2/7.3/8.2、stage9_2）为 8 键”与事实不符，测试报告 TC-20“已更新为 8/6 键并随 `npm run build` 通过”仍会误导（`npm run build` 不执行这些测试）。虽然不影响运行时功能与构建，但属于可复现的测试失败/验收门禁未满足，按阻断处理。
- **修复建议**：在 4 个测试中所有期望 flags 默认/持久化对象/键列表的位置补上 `attention:false`（同时保留每个文件已更新的 `PET_FEATURE_KEYS` 8 键断言），复跑 4 个测试确认 attention 相关项全部通过（stage7_3 的既有 behaviorPolicy 差异、stage8_2 的既有几何差异如非本阶段引入，应在测试报告注明与 attention 无关）；同步修正实施报告 §4 与测试报告 `:32` 的措辞。

### NON-BLOCKING

#### N-05R `AttentionObserver` 关闭开关时清空焦点声明不成立；敏感路由清空已生效

- **路径与证据**：`frontend/src/living-pet/attention/AttentionObserver.ts:125-130` 的 `flush()` 先判断 `!this.started || !this.opts.enabled()` 并 return，导致 `:130` 调用的 `buildPayload()` 中 `:110` 的 `enabled()===false → resetOnDenied()` 分支不可达；`PetLayer.vue:360-364` 的 `enabled` 回调仅做布尔判断，`:2387-2388,2443-2444` 只在挂载/卸载 start/stop，没有在开关关闭时清空 observer；`updateFocus`（`:73-87`）未检查 `enabled()`，关闭期间仍记录焦点与累计停留。敏感路由清空路径 `:103-112` 实际可达并生效。
- **影响**：关闭 `attention` 开关期间不会发起上报（`flush` 直接返回），但本地 `current`/`recent`/`lastObjectKey` 不会清空，重新开启后可能上报关闭期间累积的旧焦点/停留时长；与整改报告“关闭开关或命中敏感路由时清空 current/recent/lastObjectKey”表述不一致，属隐私/精确性小偏差与披露不准确，非阻断。
- **建议**：将 `enabled` 检查移到 `buildPayload()` 或单独在 `flush/updateFocus` 处调用 `resetOnDenied()` 并取消 debounce；在 `PetLayer` 中对 `petFeatureConsent.attention`/`settings.enabled|muted|aiEnabled` 变化触发清理；补最小单测覆盖“敏感路由命中清空”“关闭开关清空且重新开启不带旧停留”“节流窗口丢弃补发”。

#### N-03R `max_recent` 已生效但缺少验证；整理器剩余细节仍未整改

- **路径与证据**：`internal/server/pet_attention.go:264-270,309-312,335-336` 已使用 `MaxRecent()`；`internal/server/pet_attention_test.go` 未覆盖非默认 `max_recent`；`internal/server/pet_memory.go:42-60,114,149-166` 三项首轮细节保持未改（无工作记忆变化校验、候选 `SearchMemories(...,50)`、整理输入无最近 6 条对话）。
- **影响**：配置已可生效但缺回归保护；整理器在无变化时仍会按间隔触发模型调用，旧 pet 记忆超过 50 条候选可能遗漏。非阻断，建议补测试与后续收敛。

#### N-04R 主动关注校验偏宽与限流顺序未改（未披露为剩余项）

- **路径与证据**：`internal/server/pet_attention.go:172-210` 未限制 `objectId` 字符集、未拒绝 `objectType:"none" && mode:"edit"`；`:253-263` 先限流后解码校验。
- **影响**：认证用户自己的客户端仍可发送自由可打印文本进入工作记忆提示词，非法请求占用配额；无跨用户权限提升，首轮已列非阻断，本次整改未声明处理，需在验收记录中明确接受或后续补齐。

#### N-07R 复合工具清零 grant 条件性风险仍在（未披露为剩余项）

- **路径与证据**：`internal/server/ai.go:1277-1283` 复合工具执行后清零 grant；`internal/server/aichat.go:74-78` 仅请求开始设置一次 `petGrant`；当前 pet Profile 无复合只读工具，无实际利用路径。
- **影响**：条件性授权回归风险，非阻断，建议后续加请求级 grant 恢复/保留并补回归测试。

#### N-08R 测试覆盖与报告披露仍不完整

- **路径与证据**：`internal/server/pet_attention_test.go`、`pet_reactor_test.go`、`pet_memory_test.go` 无 HTTP 级 401/400/429/审计排除断言、PetMind 完整上下文与 `pet` 模式完整 SSE 计数 stub、`max_recent` 生效用例；`AttentionObserver.ts`/`usePetFocus.ts` 无单测；`STAGE12-1_TEST_REPORT_V1.md:32,41-45` 的 TC-20 表述不准确且未说明 4 个旧测试实测失败；实施报告 §4 未列出剩余未整改项。
- **影响**：若用户验收要求 TC-01~TC-20 完整证据，当前证据仍不足；需补测或书面接受，并修正报告披露。

## 结论与验收建议

### 整体结论

**FAIL**（`BLOCKING`：B-02；`NON-BLOCKING`：N-05R、N-03R、N-04R、N-07R、N-08R 及首轮 N-01/N-06 剩余项）。

- **B-01 已关闭**：import 位置修正、`usePetFocus` 允许 `none/''/view` 且校验动态对象、前端构建通过、构建产物中焦点函数为绑定导入均已验证，无新增功能故障。
- **B-02 构成阻断**：4 个既有前端精确键契约测试的默认/持久化断言仍为 7 键，实测全部失败，且与整改报告“已更新为 8 键”不一致，验收 §8.7/TC-20 未满足；该失败为可复现的具体测试失败，虽不影响运行时与构建，仍按阻断处理。
- `max_recent` 配置已生效；敏感路由命中清空已生效；关闭开关清空声明不成立（非阻断）；剩余未整改非阻断项未在整改报告中逐项披露，影响完整验收口径。

### 验收建议（不代表用户验收）

1. **阻断项 B-02**：补齐 4 个旧前端精确键测试的所有 7 键默认/持久化断言为 8 键（含 `attention:false`），复跑 4 个核心测试并确认 attention 相关项通过；同步修正实施报告 §4 与测试报告 TC-20 措辞后提交复审。
2. **非阻断项**：
   - 修正 `AttentionObserver` 关闭开关清空逻辑（消除不可达分支）并补最小单测；
   - 补 `max_recent` 非默认值 Go 单测；
   - 对 N-01 适配器范围、N-03/N-04/N-05/N-06/N-07 剩余项、N-08 测试缺口，在验收记录中逐项明确“接受”或“补齐”，避免笼统宣称已完成；
   - 建议在 `TodoView.vue` 后续改为 `lang="ts"` 或增加 `/todo` 挂载 smoke，以防再次出现未定义符号；如需保留 KeepAlive，适配器应补充 `onDeactivated` 清理。
3. **是否可进入用户验收**：**当前不建议进入用户验收**（存在 B-02 具体测试失败）；B-02 为测试期望的小范围修正，修复并复跑通过后可直接复审进入用户验收（B-01 无需重做）。本报告仅创建 `DEL-088` 报告文件；未提交/推送/部署，未修改任何其他文件。
