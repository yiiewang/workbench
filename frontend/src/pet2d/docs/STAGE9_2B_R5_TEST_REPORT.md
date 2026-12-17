# 阶段 9.2B-R5：高风险测试专项补齐报告

> 日期：2026-12-17  \
> 项目路径：`/data/workspace/tmp/workbench`  \
> 分支 / HEAD：`main` / `43011a0`  \
> 依据：`frontend/src/pet2d/docs/STAGE9_2B_R3_DESIGN_REPORT.md`、`frontend/src/pet2d/docs/STAGE9_2B_R4_IMPLEMENTATION_REPORT.md`  \
> 结论：**R5 测试专项完成；仅新增 R5 测试代码/runner 与本报告，生产源码零变化；单独运行与全量 `make test-pet`、`vue-tsc --noEmit` 全部通过；未提交、未推送、未部署。**

---

## 1. 执行前工作区状态

- 项目路径：`/data/workspace/tmp/workbench`
- 分支：`main`；HEAD：`43011a0`
- 执行前 `git status --short`：**42 项**既有前序遗留修改/未跟踪条目（R4 后用户要求将桌宠尺寸调整为 1/4 的 `PetLayer.vue`/`CHANGELOG.md` 变更仍在既有条目中；R4 实施报告已含最终一致性审查修订；R3/R4 既有报告未在本阶段修改）。
- 执行前测试基线：`make test-pet` **14 套件 / 575 assertions**（既有 12 套件 529 + R4 core 27 + R4 UI 19）。
- R5 开始后生产源码（`frontend/src/living-pet/`、`frontend/src/components/pet/PetLayer.vue` 等）未写入任何变更。

---

## 2. 修改文件清单

仅允许范围内文件被修改/新增：

| 文件 | 动作 | 内容 |
|---|---|---|
| `frontend/tests/pet/run_pet_tests.py` | 修改 | 追加 4 个 R5 TestCase 注册：`9.2R5:s1`（expected 14）、`9.2R5:s2`（expected 6）、`9.2R5:s4`（expected 8）、`9.2R5:s5`（expected 9）；既有 14 个 TestCase 与 expected 值未改动 |
| `frontend/tests/pet/stage9_2_r5/r5_core_common.py` | 新增 | R5 core CDP runner 公共函数（导航 `pet2d-lab.html`、执行 JS、收集 console error/exception、写 result JSON） |
| `frontend/tests/pet/stage9_2_r5/run_stage9_2_r5_s1_core_test.py` | 新增 | S1 core 入口（`sys.dont_write_bytecode=True`，避免测试生成 `__pycache__`） |
| `frontend/tests/pet/stage9_2_r5/stage9_2_r5_s1_core_test.js` | 新增 | S1 Observer 全路径 settle-once 核心测试（14 项独立检查 + UNKNOWN 记录） |
| `frontend/tests/pet/stage9_2_r5/run_stage9_2_r5_s2_core_test.py` | 新增 | S2 core 入口 |
| `frontend/tests/pet/stage9_2_r5/stage9_2_r5_s2_core_test.js` | 新增 | S2 Host/Consumer 永不 resolve Promise 与 pending 集合清空测试（6 项独立检查） |
| `frontend/tests/pet/stage9_2_r5/r5_ui_common.py` | 新增 | R5 真实 App UI 公共 mock/CDP 驱动、测试 Provider spy、completion 微任务窗口 timer/rAF 计数、设置开关/关闭重开 UI 辅助 |
| `frontend/tests/pet/stage9_2_r5/test_stage9_2_r5_s4_ui.py` | 新增 | S4 禁止递归调度真实 UI 测试（8 项独立检查） |
| `frontend/tests/pet/stage9_2_r5/test_stage9_2_r5_s5_ui.py` | 新增 | S5 关闭重开/隐藏恢复旧请求晚到隔离真实 UI 测试（9 项独立检查） |
| `frontend/src/pet2d/docs/STAGE9_2B_R5_TEST_REPORT.md` | 新增 | 本报告 |

未修改（R5 期间零变化）：`frontend/src/living-pet/**`、`frontend/src/components/pet/PetLayer.vue`、`FeatureFlags`、设置面板、配置、依赖、`frontend/tests/pet/stage9_2_r4/**`、既有测试文件/断言、`STAGE9_2B_R3_DESIGN_REPORT.md`、`STAGE9_2B_R4_IMPLEMENTATION_REPORT.md`、Go/SQLite/后端、3D 相关内容。

---

## 3. S1–S5 测试设计和实际结果

| 专项 | 测试层级/入口 | 设计要点 | 实际结果（本轮最终） |
|---|---|---|---|
| **S1 Observer settle-once 全路径** | core：`9.2R5:s1`（`pet2d-lab.html` 真实浏览器 + 独立 DOM fixture + 公共 options 注入 fake timer/clock/doc/win） | 对每个 accepted refresh 记录 accepted、completion 回调次数、outcome、outstandingWaiter、duplicateResolve、snapshotAfter；公开 API 触发成功/取消/异常/生命周期路径；无法通过公开接口独立触发的内部防御分支记录 UNKNOWN 并说明原因，不暴露/改写生产内部状态 | **14/14 PASS**；4 个 UNKNOWN 分支原因见 §5/§11 |
| **S2 永不 resolve Promise 的 Host/Consumer dispose** | core：`9.2R5:s2` | 分别对 Host Proxy 与 Consumer 构造永不 resolve 的底层 Promise；确认上层 ticket pending；不 resolve 底层即调用 dispose/destroy；验证上层 cancelled、completion 恰好 1 次、rejection 0、底层仍 pending；通过 `Set.prototype.add/delete` 只读探针直接观察 ticket-like 对象加入/删除及 `sizeAfter=0`；随后释放底层 Promise 验证 no-op；finally 释放测试资源 | **6/6 PASS** |
| **S3 loop-no-deadlock（既有基线）** | 既有 `9.2R4:ui` 中的 S3 检查（`ui_s3_*` + 静态恢复 `rafWhilePending>=1`） | R5 任务聚焦 S1/S2/S4/S5 缺口；未新增/弱化 S3 检查，保留 R4 既有断言并随全量执行 | **既有 9.2R4:ui 19/19 PASS（含 S3）** |
| **S4 禁止递归调度直接证明** | UI：`9.2R5:s4`（真实 App + 真实 PetLayer 页面 + 公共注册测试 Provider spy） | 测试 Provider 提供可控 completion（Promise / 多次 resolve thenable）；记录 requestRefreshIfStale/takeSuggestion/validateSuggestion 调用次数、completion `.then` 挂载与 resolve 次数；在 resolve 后的微任务窗口用 timer/rAF 计数 spy 与 `__petWorldMove` 状态快照验证 completion 不直接调用 scheduleNext/startWalk/Provider take/validate；覆盖 refreshed/failed/cancelled/superseded/重复 completion/延迟 completion/生命周期取消竞争 | **8/8 PASS** |
| **S5 旧请求晚到隔离** | UI：`9.2R5:s5`（真实 App、真实 PetLayer、真实设置面板开关关闭/重开与 visibilitychange 隐藏/恢复；公共注册测试 Provider 延迟 completion） | 场景 A 关闭后重开（Provider A pending → 设置开关关闭 → 注册 Provider B → 重开 → B pending → 先释放 A 再释放 B）；场景 B 页面隐藏后恢复（同一 Provider A pending → 隐藏取消 → 恢复 → B pending → 先释放 A 再释放 B）；断言旧 A 不影响 B 的 Provider 调用、pending、targetOwner、pos/target、loop、调度；B 只消费自己的 completion | **9/9 PASS** |

---

## 4. 每个测试的独立 PASS/FAIL/UNKNOWN

R5 新增 4 个 TestCase、37 项独立断言，全部 PASS；无 FAIL；S1 另有 4 项公开 API 不可达的 UNKNOWN 分支记录（非检查断言，不冒充 PASS）。

### S1（core，14 PASS / 4 UNKNOWN）

| 检查名 | 结果 |
|---|---|
| `r5_s1_flush_success` | **PASS** |
| `r5_s1_inactive_flush` | **PASS** |
| `r5_s1_document_hidden_flush` | **PASS** |
| `r5_s1_no_route_flush` | **PASS** |
| `r5_s1_mode_change_flush` | **PASS** |
| `r5_s1_no_window_flush` | **PASS** |
| `r5_s1_no_document_reject_no_accepted_flight` | **PASS** |
| `r5_s1_flush_exception_failed_cooldown` | **PASS** |
| `r5_s1_cancel_refresh_visibility_hidden` | **PASS** |
| `r5_s1_deactivate_page_event` | **PASS** |
| `r5_s1_teardown_geometry_off_sync` | **PASS** |
| `r5_s1_pause_cancels_and_stale_timer_noop` | **PASS** |
| `r5_s1_dispose_cancels_and_rejects_after` | **PASS** |
| `r5_s1_stale_timer_callback_late_noop` | **PASS** |

S1 UNKNOWN 项（详见 §5/§11）：
- `s1_no_document_flush_with_accepted_flight` — **UNKNOWN**
- `s1_timer_generation_early_exit` — **UNKNOWN**
- `s1_flush_disposed_early_return` — **UNKNOWN**
- `s1_flush_page_inactive_or_hidden_field_early_return` — **UNKNOWN**

### S2（core，6 PASS）

| 检查名 | 结果 |
|---|---|
| `r5_s2_host_ticket_settles_cancelled_without_underlying_resolution` | **PASS** |
| `r5_s2_host_pending_proxy_tickets_cleared` | **PASS** |
| `r5_s2_host_late_underlying_resolution_noop` | **PASS** |
| `r5_s2_consumer_ticket_settles_cancelled_without_underlying_resolution` | **PASS** |
| `r5_s2_consumer_pending_tickets_cleared` | **PASS** |
| `r5_s2_consumer_late_underlying_resolution_noop` | **PASS** |

> 方法说明（`unknowns` 记录项 `s2_internal_pending_set_size_accessor`）：两个 pending ticket Set 位于闭包内，生产 API 未暴露 size 访问器；R5 用标准 `Set.prototype.add/delete` 测试期探针观察 ticket-like 添加/删除后的 `sizeAfter=0`，作为集合清空的直接行为证据，未修改生产代码、未暴露内部引用。集合清空断言 **PASS**，不是 UNKNOWN。

### S4（UI，8 PASS）

| 检查名 | 结果 |
|---|---|
| `r5_s4_refreshed_outcome_no_direct_schedule` | **PASS** |
| `r5_s4_failed_outcome_no_direct_schedule` | **PASS** |
| `r5_s4_cancelled_outcome_no_direct_schedule` | **PASS** |
| `r5_s4_superseded_completion_ignored` | **PASS** |
| `r5_s4_duplicate_completion_consumed_once` | **PASS** |
| `r5_s4_delayed_completion_consumed_once` | **PASS** |
| `r5_s4_lifecycle_cancel_race_no_resurrect` | **PASS** |
| `r5_s4_no_unhandled_or_console_errors` | **PASS** |

### S5（UI，9 PASS）

| 检查名 | 结果 |
|---|---|
| `r5_s5_close_reopen_a_cancelled_on_close` | **PASS** |
| `r5_s5_close_reopen_reopen_creates_b_pending` | **PASS** |
| `r5_s5_close_reopen_late_a_does_not_affect_b` | **PASS** |
| `r5_s5_close_reopen_b_consumes_own_completion` | **PASS** |
| `r5_s5_hidden_recover_a_cancelled_on_hide` | **PASS** |
| `r5_s5_hidden_recover_resume_creates_b_pending` | **PASS** |
| `r5_s5_hidden_recover_late_a_does_not_affect_b` | **PASS** |
| `r5_s5_hidden_recover_b_consumes_own_completion` | **PASS** |
| `r5_s5_no_unhandled_or_console_errors` | **PASS** |

---

## 5. S1 Observer 出口覆盖矩阵

> 所有场景均通过公开 options/公开方法/公开 DOM 事件或 EventBus 合法 payload 触发；**未使用私有字段改写**（未使用 `docOverride` 等白盒注入）。每个已执行检查的 detail 均记录 `accepted`、`completionCount`、`rejectedCount`、`outcome`、`outstandingWaiter`、`duplicateResolve`、`snapshotAfter`。

| Observer 路径/出口 | 公开触发方式 | accepted | completion 次数 / outcome | outstanding / duplicate | teardown 后 snapshot | 结果/说明 |
|---|---|---|---|---|---|---|
| 正常 flush 成功 | sync + requestRefresh + fake timer flush | true | 1 / `refreshed`（revision+1, pageEpoch/capturedAt 与发布快照一致） | false / false | 非 null（实际发布） | **PASS** |
| inactive（flush 内 feature 关闭→teardownAll） | requestRefresh 后 `flags.setFlag('uiWorldGeometry', false)`（不 sync），运行 timer | true | 1 / `cancelled(teardown)` | false / false | null；active=false、eventSubscriptions=0 | **PASS** |
| hidden（`flushInternal` `if (!pageActive \|\| this.hidden) return` 内部防御分支） | 公开接口在置 hidden/pageActive 失效时同步 `cancelRefresh`，无法在保留 accepted flight 与 timer 时仅触发该行；不改私有字段 | — | — | — | — | **UNKNOWN**（原因见 §11） |
| document hidden（flush 内 `isDocumentHidden()` 出口） | requestRefresh 后设置 document hidden/visibilityState（不派发事件），运行 timer | true | 1 / `cancelled(hidden)` | false / false | null；hidden=true | **PASS** |
| no route（flush 内 route disabled） | requestRefresh 后 route 改为 `/login`（不发事件），运行 timer | true | 1 / `cancelled(page-change)` | false / false | null；routeMode='disabled'、eventSubscriptions=1 | **PASS** |
| mode change | requestRefresh 后 route 改为 `/file`（layout-only，不发事件），运行 timer；随后运行新 page timer | true | 1 / `cancelled(page-change)` | false / false | 旧 flush 后 null；新 page 刷新后 pageEpoch > 初始值 | **PASS** |
| no window（`!doc \|\| !win` 共享出口） | 公开 `options.win=null`；sync 后 requestRefresh（coalesced）并运行 timer | true | 1 / `cancelled(page-change)` | false / false | null | **PASS** |
| no document | 公开 `options.doc=null`；sync 后 requestRefresh | false（拒绝 `inactive`） | 0（无 Promise/无 waiter） | false / false | null | **PASS（拒绝门禁）**；accepted flight 的 `!doc` 独立 flush 分支 **UNKNOWN**（无 doc 时 activatePage 不建立 pageActive，无法 accepted） |
| flush 异常 | requestRefresh 后公开 `now()` 在 flush 捕获时刻抛错 | true | 1 / `failed(error)` | false / false | 保持旧快照且 revision 不递增；2000ms 冷却内下一请求 rejected `cooldown` | **PASS** |
| cancelRefresh | requestRefresh 后设置 document hidden 并派发 `visibilitychange` | true | 1 / `cancelled(hidden)` | false / false | null；timer inactive | **PASS** |
| deactivate | requestRefresh 后 `events.emit('page:deactivated', 合法payload)` | true | 1 / `cancelled(page-change)` | false / false | null；pageActive=false | **PASS** |
| teardown | requestRefresh 后 flags 关闭 + `observer.sync()` | true | 1 / `cancelled(teardown)` | false / false | null；eventSubscriptions=0 | **PASS** |
| pause | requestRefresh 后 `observer.pause()` + 手动调用捕获的旧 timer 回调 | true | 1 / `cancelled(teardown)` | false / false（旧 timer 回调未重复 settle） | null | **PASS** |
| dispose | requestRefresh 后 `observer.dispose()` + 旧 timer 回调晚到 + 再次 requestRefresh | true | 1 / `cancelled(disposed)` | false / false；再次请求 rejected `disposed` | null；disposed=true | **PASS** |
| timer generation 早退 | 公开接口无 detach-without-cancel 路径可在保留当前 timer handle 时递增 observationGeneration；改以旧 timer 回调晚到验证旧回调隔离 | true（stale-timer 检查） | 1 / `cancelled`；晚到旧回调 no-op、不发布快照 | false / false | null | 精确 generation 分支 **UNKNOWN**；旧 timer 回调晚到 **PASS**（`r5_s1_stale_timer_callback_late_noop`） |
| flushInternal 首行 `disposed` 早退 | 公开 `dispose()` 先 cancelRefresh 取消 timer/结算 flight，timer 回调入口也先检查 disposed/generation；该行不可达 | — | — | — | — | **UNKNOWN**；disposed 生命周期语义已由 dispose 检查 **PASS** |
| flushInternal 尾部 `disposed \|\| !active` 早退 | 公开流程中状态变更均在 flush 前经 cancel/teardown 结算；无可达独立触发路径 | — | — | — | — | 由 wrapper settle 结构与 cancel 路径覆盖；未独立触发（UNKNOWN 说明同 hidden 防御分支） |

**S1 结论**：公开可达的 14 项检查全部 PASS；每个已接受的观察路径 completion 回调次数恰好 1、`outstandingWaiter=false`、`duplicateResolve=false`，无 reject；teardown/dispose/pause/hidden/route 等取消路径后 snapshot 均为 null（异常路径保持旧快照且 revision 不递增）。4 项内部防御/不可达分支按 UNKNOWN 如实记录，未伪标 PASS。

---

## 6. S2 永不 resolve Promise 的直接证据

测试使用真实浏览器环境，Host 测试与 Consumer 测试分离为两组独立检查；测试资源在 finally 中释放（底层 Deferred 最终 resolve，无遗留未处理 Promise；Set 探针恢复）。

### Host（真实 Host/Provider/Consumer + Host Proxy）
- 通过公开 `host.world.requestRefresh` 方法测试期替换为返回 `{accepted:true, requestId:9001, completion: neverPromise}`（`neverPromise` 为测试 Deferred；销毁前 `resolveCalls=0`）。
- `consumer.requestRefreshIfStale({ now: snapshot.capturedAt + 6000 })` 经真实 Provider→Host Proxy 产生 refresh decision（requestId 9001）；在 microtasks 后 completion 回调计数为 0，确认上层 ticket 处于 pending。
- 不 resolve `neverPromise`，调用 `destroyPetRuntimeHost(host)`：随后 completion 在超时竞速内 settle 为 `cancelled`（取消原因在 `provider-replaced`/`host-disposed` 符合 R3 契约），`completionCount=1`、`rejectedCount=0`、`outstanding=0`、`rawDeferred.resolveCalls=0`、`host.runtime.state='destroyed'`、`host.world.snapshot=null`。
- 通过标准 `Set.prototype.add/delete` 探针记录 ticket-like 对象：`adds` 包含 requestId 9001 且 add 后 size=1；Host destroy 后 `deletes` 均 `existed=true,result=true,sizeAfter=0`（Host `pendingProxyTickets` 与 Consumer `pendingTickets` 均清空），包含 9001。
- 最后释放 `neverPromise` 为 `refreshed`：`rawResolveCalls=1`，completion 回调计数仍为 1、outcome 仍为同一 cancelled 对象引用，无第二次 settle/无 unhandled。**3 项检查全部 PASS。**

### Consumer（独立于 Host）
- 注册测试 Provider 返回 `{status:'refresh', requestId:4242, completion: neverPromise}`；`consumer.requestRefreshIfStale` 返回 refresh，microtasks 后回调计数 0 确认 pending。
- 不 resolve `neverPromise`，调用 `consumer.dispose()`：completion 在超时竞速内 settle 为 `cancelled(consumer-disposed)`，`completionCount=1`、`rejectedCount=0`、`rawDeferred.resolveCalls=0`；dispose 后再次请求返回 `unavailable(no-provider)`，重复 dispose 无副作用。
- Set 探针：`adds.length=1`（requestId 4242、sizeAfter=1），`deletes.length=1`（existed=true、result=true、sizeAfter=0）→ Consumer pending 集合清空。
- 最后释放 `neverPromise` 为 `refreshed`：回调计数仍为 1、outcome 仍为同一 `cancelled(consumer-disposed)`，无重复 settle/无 unhandled。**3 项检查全部 PASS。**

> 说明：Host/Consumer 的 pending 集合引用本身未通过生产 API 暴露（R5 不允许修改生产代码）；上述 Set 标准操作探针直接观测到 pending ticket 加入（size=1）与删除（sizeAfter=0），是集合清空的直接行为证据。

---

## 7. S4 调用计数及 outcome 消费证据

测试在真实 App/PetLayer 页面中通过公共 `registerUIWorldMoveSuggestionProvider` 注册测试 Provider（spy），控制 Provider completion；未修改 PetLayer/Observer/Host/Consumer 生产代码。测试期在页面包装 `setTimeout`/`requestAnimationFrame` 并在 `__r5Resolve()` 完成微任务窗口内计数（`spy.timers`、`spy.rafs`），并读取 DEV 只读 `__petWorldMove.getState()` 与 Provider 调用计数。

| S4 场景 | completion 微任务窗口证据（解析后、下一帧前） | 下一帧/后续消费证据 | 结果 |
|---|---|---|---|
| refreshed outcome | 微任务窗口 `timers=0, rafs=0`；Provider `takeCalls=0, validateCalls=0, requestCount=1`；`pendingRefreshOutcome='refreshed'`；movement（targetOwner/hasTarget/hasActiveWorldMove/state/pos/target）与 resolve 前完全一致；`resolveCalls=1`、`completionThenCalls>=1` | 2 帧后 pending=false；`takeCalls=1`、`validateCalls>=1`；targetOwner='world'、hasActiveWorldMove=true、state='walk'/'run'；`requestCount=1`（无连续新刷新） | **PASS** |
| failed outcome | 微任务窗口 `timers=0, rafs=0`；take/validate=0；`requestCount=1`；pendingOutcome='failed'；movement 不变 | 2 帧后 pending=false；targetOwner='floor'、hasActiveWorldMove=false（floor fallback）；take/validate=0；`requestCount=1` | **PASS** |
| cancelled outcome | 微任务窗口 `timers=0, rafs=0`；take/validate=0；`requestCount=1`；pendingOutcome='cancelled'；movement 不变 | 2 帧后 pending=false、pendingOutcome=null、targetOwner='none'、无 active world；take/validate=0；250ms 后 `requestCount=1` 仍无目标/新请求 | **PASS** |
| superseded（token 失效后晚到） | pointerdown 触发 `cancelWorldMove` 早退路径先清 pending（pending=false、requestId=null）；随后晚到 refreshed completion 的微任务窗口 `timers=0, rafs=0`；take/validate=0；pending 保持 false、pendingOutcome=null；movement 与失效后一致；`requestCount=1` | 250ms 后 targetOwner='none'、take=0、`requestCount=1` | **PASS** |
| duplicate completion（thenable 回调 3 次） | 测试 thenable 被调用 `upstreamResolve` 3 次（第 1 次 refreshed、第 2 次 failed、第 3 次 cancelled）；`thenAttachCalls=1`、`upstreamResolveCalls=3`；微任务窗口 take/validate=0、timers/rafs=0；pendingOutcome 仅采用首次 'refreshed'；movement 不变 | 2 帧后 pending=false；`takeCalls=1`、`validateCalls>=1`、targetOwner='world'；仅一次消费；`requestCount=1` | **PASS** |
| delayed completion（延迟 5 个 loop 帧） | 等待 5 个 rAF 帧期间：pending=true、pendingOutcome=null、targetOwner='none'、take/validate=0、`requestCount=1`；随后 resolve 微任务窗口 timers/rafs=0、take/validate=0、movement 不变、pendingOutcome='refreshed' | 2 帧后消费一次：pending=false、takeCalls=1、validateCalls>=1、targetOwner='world'、`requestCount=1` | **PASS** |
| lifecycle cancel race（hidden） | 派发 document hidden/visibilitychange 后 pending 立即清空、targetOwner='none'、`requestCount=1`；随后 resolve refreshed 微任务窗口 timers/rafs=0、take/validate=0、pending 保持 false、pendingOutcome=null、movement 与 hidden 后一致 | 180ms 后仍 pending=false、targetOwner='none'、take=0、`requestCount=1` | **PASS** |
| 健康检查 | `window.__unhandled=[]`、CDP console errors=[]、JS exceptions=[] | — | **PASS** |

**调用 spy 说明**：`scheduleNext`/`startWalk` 是 PetLayer `<script setup>` 内部闭包，未通过生产代码暴露；依据任务书“无法 spy 组件内部闭包时优先通过可观察行为或现有测试 seam 实现，不得为测试修改生产代码”，R5 使用 `setTimeout`/`requestAnimationFrame` 微任务窗口计数（`scheduleNext` 通过 `setTimeout` 创建 nextTimer，completion 若直接调用会体现为 `timers/rafs>0`）、`__petWorldMove` 状态快照（`startWalk` 会立即改变 targetOwner/pos/target/state）与公共 Provider 注册 spy（take/validate/request 计数）作直接可观察代理；`pendingOutcome` 调试字段验证 completion 只写入单槽 outcome，下一帧才消费。未使用 mock 替代 PetLayer 本身，PetLayer 为真实 App 组件。

---

## 8. S5 两类旧请求晚到隔离证据

两场景均为真实 App/PetLayer + 真实 UI 操作 + 公共注册测试 Provider 的可控延迟 Promise（请求 A 的底层 Promise 在关闭/隐藏前保持 pending，直到 B 建立后才释放）。

### 场景 A：关闭后重新打开（Provider A → close → Provider B → reopen）
1. 打开设置面板（真实 UI 右键菜单→设置）后，Provider A 收到请求 A（requestId=2001），PetLayer pending=true、requestId=2001；A 底层 Deferred 未 resolve（resolveCalls=0）。
2. 点击「启用桌面宠物」开关关闭：`closed_switch.after='false'`；pending 立即清空（`hasPendingRefresh=false`、`pendingRefreshRequestId=null`）、targetOwner='none'、hasActiveWorldMove=false、state 非 walk/run；`.pet` 元素移除、Host world.active=false；Provider A `requestCount=1, resolveCalls=0, takeCalls=0, validateCalls=0`；关闭后等待 140ms `rafCount` 无增量（loop 已停止）。
3. 注册 Provider B（新测试 Provider 实例，startId=2002），点击开关重新打开：`reopenSwitch.after='true'`；等待后 Provider B 收到请求 B（requestId=2002），PetLayer pending=true、requestId=2002；Provider B `requestIds=[2002]`、请求数=1；Provider A 仍 resolveCalls=0、take/validate=0；关闭设置弹窗后 B 仍 pending（设置弹窗关闭不误取消）。
4. 先释放 A 为 `refreshed`（A 尚未被 resolve 过）：解析微任务窗口 `spy.timers=0, spy.rafs=0`；`pendingRefreshRequestId` 仍为 B=2002、pending 仍 true、pendingOutcome 仍 null；movement 快照与释放 A 前完全一致；Provider B `requestCount=1, takeCalls=0, validateCalls=0`；Provider A `resolveCalls=1, takeCalls=0, validateCalls=0`；等待 90ms 后 `rafCount` 增加（loop 持续运行，未被 A 影响/停止）。
5. 再释放 B 为 `refreshed`：微任务窗口写入 B 的 pendingOutcome='refreshed'、movement 不变、timers/rafs=0；下一帧消费一次：pending=false、targetOwner='world'、hasActiveWorldMove=true、Provider B takeCalls=1、validateCalls>=1；Provider A takeCalls=0、resolveCalls=1。**4 项检查全部 PASS。**

### 场景 B：页面隐藏后恢复（同一 Provider：A pending → hidden → visible → B pending）
1. Provider 收到请求 A（requestId=3001），PetLayer pending=true；A 底层 Deferred 未 resolve。
2. 设置 `document.hidden/visibilityState` 并派发 `visibilitychange` 隐藏：pending 立即清空、targetOwner='none'、state 非 walk/run；Provider `requestCount=1, resolveCalls=0, takeCalls=0, validateCalls=0`；隐藏后等待 140ms `rafCount` 无增量（loop 停止）。
3. 恢复可见（删除覆盖属性并派发 `visibilitychange`，`docHidden=false`）：loop 恢复，等待后同一 Provider 收到请求 B（requestId=3002）；PetLayer pending=true、requestId=3002；Provider `requestIds=[3001,3002]`、请求数=2；A 仍 `resolveCalls=0, takeCalls=0, validateCalls=0`。
4. 先释放 A 为 `refreshed`：微任务窗口 `timers=0, rafs=0`；B 仍 pending=true、requestId=3002、pendingOutcome=null；movement 快照与释放前一致；Provider `requestCount=2, resolveCalls=1, takeCalls=0, validateCalls=0`；等待 90ms 后 `rafCount` 增加（loop 持续运行）；A 结果被旧 token 丢弃，未消费 B 的 pending。
5. 再释放 B 为 `refreshed`：下一帧 B 被消费一次：pending=false、targetOwner='world'、hasActiveWorldMove=true、Provider takeCalls=1、validateCalls>=1、`resolveCalls=2`。**4 项检查 + 健康检查全部 PASS。**

---

## 9. 全量测试结果和新增断言统计

### 单个 R5 专项实际运行（本轮最终，逐项单独 `--only` 执行）
| TestCase | 断言数 | 结果 | 日志 |
|---|---|---|---|
| `9.2R5:s1` Stage 9.2B-R5 S1 Observer settle paths | 14/14 | **PASS**（退出码 0） | `/tmp/final_9.2R5_s1.log` |
| `9.2R5:s2` Stage 9.2B-R5 S2 never-resolving promise dispose | 6/6 | **PASS**（退出码 0） | `/tmp/final_9.2R5_s2.log` |
| `9.2R5:s4` Stage 9.2B-R5 S4 no recursive schedule | 8/8 | **PASS**（退出码 0） | `/tmp/final_9.2R5_s4.log` |
| `9.2R5:s5` Stage 9.2B-R5 S5 late old request isolation | 9/9 | **PASS**（退出码 0） | `/tmp/final_9.2R5_s5.log` |

### 全量 `make test-pet`（退出码 **0**；日志 `/tmp/r5_full_test_final.log`）
```
Tests: 18 | expected assertions: 612
[PASS] 7.1:core ... 50/50
[PASS] 7.1:ui ... 14/14
[PASS] 7.2:core ... 83/83
[PASS] 7.2:ui ... 29/29
[PASS] 7.3:core ... 91/91
[PASS] 7.3:ui ... 20/20
[PASS] 8.2:core ... 58/58
[PASS] 8.2:ui ... 18/18
[PASS] 8.2R1:core ... 84/84
[PASS] 8.2R1:ui ... 23/23
[PASS] 9.2:core ... 35/35
[PASS] 9.2:ui ... 24/24
[PASS] 9.2R4:core ... 27/27
[PASS] 9.2R4:ui ... 19/19
[PASS] 9.2R5:s1 ... 14/14
[PASS] 9.2R5:s2 ... 6/6
[PASS] 9.2R5:s4 ... 8/8
[PASS] 9.2R5:s5 ... 9/9
Summary: PASS=18 FAIL=0 UNKNOWN=0 NOT_RUN=0 | assertions=612/612
```

- 基线：既有 14 套件 / 575 assertions（其中 12 套件 529 + R4 27+19）**全部原样保留且通过**；未删除/跳过/弱化既有测试，未改既有 expected 值。
- 新增：4 个 TestCase / **37 assertions**（S1 14 + S2 6 + S4 8 + S5 9）；`575 + 37 = 612 assertions` / `14 + 4 = 18 套件`。
- 单独执行日志与全量日志均为本轮最终执行结果；无 UNKNOWN 检查项被标为 PASS（S1 4 项 UNKNOWN 为明确的不可达分支说明，不在 37 项 PASS 断言内）。

### TypeScript 检查
- 命令：`cd frontend && node_modules/.bin/vue-tsc --noEmit`
- 退出码：**0**；输出 0 字节（`/tmp/r5_tsc_final.log`）；未修改任何源码。

---

## 10. 生产源码零变化证明

- R5 期间所有写入路径均限于：
  - `frontend/tests/pet/stage9_2_r5/**`（新增测试/公共驱动）
  - `frontend/tests/pet/run_pet_tests.py`（仅追加 4 个 R5 TestCase 条目）
  - `frontend/src/pet2d/docs/STAGE9_2B_R5_TEST_REPORT.md`（本报告）
- 命令证据：`find frontend/src internal -type f -newermt '2026-12-17 17:24:00' -not -path 'frontend/src/pet2d/docs/*'` 输出为空；生产文件最后修改时间仍为 R5 前（R4 完成后用户尺寸调整 17:19、R4 报告 17:23）。
- R5 开始与结束时 `git status --short` 均为 **42 项**，无新增/删除/覆盖任何生产文件或既有工作区变更；R4 完成后既有生产变更（含桌宠尺寸 1/4 调整 `PetLayer.vue`/`CHANGELOG.md`）保持原样。
- 未修改：`frontend/src/living-pet/**`、`frontend/src/components/pet/PetLayer.vue`、`FeatureFlags`、设置面板、配置、`package.json`/`pnpm-lock.yaml`、依赖、`frontend/tests/pet/stage9_2_r4/**`、既有测试预期、R3/R4 报告、Go/SQLite/后端、3D 相关内容。
- 无 `__pycache__` 残留（测试入口设置 `sys.dont_write_bytecode = True`）。

---

## 11. 未覆盖项及原因（UNKNOWN / 限制）

1. **S1 `flushInternal` 首行 `disposed` 早退分支（UNKNOWN）**：公开 `dispose()` 会先 `cancelRefresh()` 取消 timer、结算 flight；timer 回调入口也先检查当前 `refreshTimer===handle` 与 `disposed/generation` 再进入 flush。通过公开接口无法在 accepted flight 仍存在时让 `flushInternal()` 第 1080 行看到 `disposed=true`；R5 禁止改写私有字段，故不独立注入。disposed 生命周期语义已由 `r5_s1_dispose_cancels_and_rejects_after` PASS 覆盖。
2. **S1 `flushInternal` `if (!pageActive || this.hidden) return` 字段早退分支（UNKNOWN）**：公开 sync/visibilitychange/route/page 事件在置 pageActive=false 或 hidden=true 时同步调用 `cancelRefresh()` 清理 flight；无法在保留 accepted flight 时仅命中该防御行；document hidden 出口（`isDocumentHidden()` 路径）已由 `r5_s1_document_hidden_flush` PASS，page 失活由 `r5_s1_deactivate_page_event` PASS。
3. **S1 `options.doc=null` 的 accepted flush `!doc` 独立分支（UNKNOWN）**：`doc=null` 时 `activatePage` 因 `!getDoc()` 不建立 pageActive，`requestRefresh` 在公开门禁返回 rejected `inactive`，无法产生 accepted flight；`!doc || !win` 共享出口已由 public `win:null` 的 `r5_s1_no_window_flush` PASS 覆盖；no-doc 拒绝门禁由 `r5_s1_no_document_reject_no_accepted_flight` PASS 覆盖。
4. **S1 timer generation 精确早退分支（UNKNOWN）**：`scheduleRefresh()` 回调中 `generation !== observationGeneration` 分支要求保留当前 timer handle 同时递增 observationGeneration；公开 detach/deactivate/hidden/teardown/pause/dispose 均同时 cancelRefresh/清 timer，无公开入口单独 detach；R5 以旧 timer 回调晚到 no-op（`r5_s1_stale_timer_callback_late_noop`、pause/dispose 场景）验证旧回调不发布快照/不重复 settle，精确分支记为 UNKNOWN。
5. **S2 内部 pending Set 引用与 size 访问器（方法限制）**：生产未暴露内部 Set；R5 通过 `Set.prototype.add/delete` 测试期探针直接观察 ticket 添加（sizeAfter=1）与删除（sizeAfter=0），未修改生产代码或暴露内部状态；不存在未执行的 S2 断言。
6. **S4 `scheduleNext`/`startWalk` 函数对象无法直接 spy（方法说明）**：两者为 `<script setup>` 内部闭包；按任务书允许的“可观察行为或现有测试 seam”使用 timer/rAF spy 窗口、`__petWorldMove` 状态快照、公共 Provider 注册 spy、pendingOutcome 调试字段验证；未通过修改生产代码暴露内部函数。
7. **S5 Host/Observer 底层晚到与真实 Provider 接管范围**：S5 UI 聚焦 PetLayer/Consumer 关闭重开与隐藏恢复，通过公共 Provider 注册测试 seam 制造真实延迟 completion（Provider A/B 的底层 Promise 实际保持 pending 后再释放）；Host/Provider 层真实 Observer 永不 resolve/ProxyTicket dispose 已由 S2 core 覆盖，Host 替换旧请求由 R4 core `r4_11`/`r4_s2` 已覆盖。S5 场景 A 在重开时注册新 Provider B 以强化 generation 隔离；场景 B 使用同一 Provider A→B 验证同一 Provider 下 token 隔离。
8. **未在本阶段运行**：`node scripts/check-ui-tokens.mjs`、`pnpm build`（任务书验证要求为专项单跑、`make test-pet`、`vue-tsc`、git diff；且 R5 生产源码零变化）；未做人工桌面浏览器验收；未处理 O-2/F-01/F-03/F-04/F-05 或 R6；未修改生产代码。
9. S1 每个场景公开回调计数证明 completion 恰好 1 次；内部私有 `resolve` 调用次数无公开观测点，由 `settled` 守卫源码 + 回调次数 + 旧 timer 回调晚到无重复结算共同验证；不将“内部 resolve 调用次数”声称为直接观测。

---

## 12. 最终 Git 状态

- 项目路径：`/data/workspace/tmp/workbench`
- 分支：`main`；HEAD：`43011a0`
- `git status --short`：**42 项**（与执行前一致；R5 新增测试文件位于既有未跟踪 `frontend/tests/` 目录，报告位于既有未跟踪 `frontend/src/pet2d/` 目录，不增加顶层条目）
- R5 变更文件：
  - 修改：`frontend/tests/pet/run_pet_tests.py`
  - 新增：`frontend/tests/pet/stage9_2_r5/` 下 8 个测试/公共驱动文件
  - 新增：`frontend/src/pet2d/docs/STAGE9_2B_R5_TEST_REPORT.md`
- 生产源码零变化（见 §10）；无 `__pycache__` 残留；`frontend/dist` 无 R5 构建变更。

---

## 13. 声明

**本阶段仅完成 R5 高风险测试专项补齐、测试执行与报告编写；未修改任何生产业务代码、配置、依赖或既有报告；未提交 Git、未推送、未部署，未开始 R6 或其他后续阶段；等待人工审核与下一步授权。**
