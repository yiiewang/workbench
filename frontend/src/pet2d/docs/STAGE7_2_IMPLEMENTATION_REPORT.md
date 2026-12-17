# Living Pet 阶段 7.2 实施报告：事件桥接与活动状态

> 日期：2026-12-16  
> 状态：阶段 7.2 三个独立模块（ActivityObserver / BusinessBridge / FeatureFlags）已实现并接入现有 PetRuntimeHost / PetRuntime 生命周期；全部新增测试、7.1 回归、第六阶段全量回归与构建检查均已实际执行通过。等待 ChatGPT 审核；未自行开始阶段 7.3 或阶段 8。  
> 基线：阶段 7.1 已正式通过；设计依据：`docs/LIVING_PET_ARCHITECTURE_V2.md`、`frontend/src/pet2d/docs/STAGE7_2_DESIGN_REPORT.md`。  
> 本次未修改 `PetLayer.vue` / `Pet2D.vue` 核心行为（PetLayer 仅保留 7.1 已验收的 Adapter 钩子，本阶段未改其代码）；未修改素材、Go、SQLite、AI API、依赖清单；未引入 3D；未执行 Git commit、push、部署。

---

## 1. 修改文件清单

### 1.1 新增文件

| 文件 | 行数 | 说明 |
|---|---:|---|
| `frontend/src/living-pet/runtime/FeatureFlags.ts` | 156 | 独立功能开关：`wb-pet-feature-flags` v1，`activity/businessEvents` 默认 false，损坏/版本不兼容回退全关，订阅与持久化容错 |
| `frontend/src/living-pet/awareness/ActivityObserver.ts` | 490 | 用户活动/空闲三状态观察器：60s idle、5s 节流、离散 passive 监听、单 idle 计时器、V1 路由资格、开关/Runtime 生命周期清理与诊断计数 |
| `frontend/src/living-pet/awareness/BusinessBridge.ts` | 269 | 业务事件桥：白名单动作观察者转发、仅 2 个无 detail 安全 CustomEvent 桥接、detail 过滤、路由/开关/Runtime 生命周期清理 |
| `frontend/src/living-pet/awareness/routeEligibility.ts` | 26 | V1 安全路由资格工具：排除 `/login`、`/s`、`/m`、`/__unmatched__`，可选 Adapter `hostVisible` 约束 |
| `frontend/src/platform/events/business.ts` | 191 | 中性业务动作白名单工具：仅匹配 `POST /api/jobs/:id/run`，单观察者槽位、requestId、安全标量载荷、固定失败分类；不读正文/headers/query/错误原文 |
| `frontend/src/pet2d/docs/STAGE7_2_IMPLEMENTATION_REPORT.md` | — | 本实施报告 |

### 1.2 修改文件

| 文件 | 修改内容 |
|---|---|
| `frontend/src/platform/events/types.ts` | 保留 7.1 现有 7 事件/载荷；新增 8 个事件常量、载荷类型/枚举与 `PET_FEATURE_KEYS`；无全局事件信封 |
| `frontend/src/platform/events/bus.ts` | 扩展 `PAYLOAD_KEYS` 精确白名单与校验函数覆盖 8 个新事件（枚举、固定动作/路由模板、状态/时长、requestId、失败分类）；旧事件校验/监听器语义不变 |
| `frontend/src/living-pet/runtime/types.ts` | 新增可选 `PetRuntimeCapability` 接口（`sync/pause/dispose`）与 `capabilities` 依赖；保持既有 7.1 依赖兼容 |
| `frontend/src/living-pet/runtime/PetRuntime.ts` | 接入可选能力模块生命周期：start 后 sync、pause 时 pause、resume 后 sync、destroy 时 dispose；新增 `syncCapabilities()`；既有 7.1 状态/事件/幂等/单实例行为不变 |
| `frontend/src/living-pet/runtime/PetRuntimeHost.ts` | 统一创建并暴露 `features/activity/business`；注册 capability 到 Runtime；FeatureFlags 变更时发 `runtime:feature-changed` 并 `syncCapabilities()`；销毁时取消 FeatureFlags 订阅/模块清理/Host 释放 |
| `frontend/src/lib/common.ts` | `apiCall` 接入中性业务动作桥（仅命明白名单且观察者注册时生效），保留返回值/错误对象/401 跳转/请求 headers/body 行为不变；另将既有纯英文注释统一为中文 |
| `frontend/src/App.vue` | Runtime 启动延后至 `router.isReady()`（避免初始占位路由误判为合格页面），onUnmounted 防晚到启动；DEV 探针增加只读/测试用 `getFeatureFlags/setFeatureFlag/getActivity/getBusiness`（生产构建剥离） |

### 1.3 明确未修改（本阶段）

- 未重写/未修改现有 `PetRuntime` 公共契约、`PetEventBus` 监听器语义、`RouteObserver`、`KeepAlivePageBoundary`、`PetLayerAdapter` 及注册表（仅 `PetRuntime/PetRuntimeHost/types/events types/bus` 做上述兼容扩展）。
- 未修改 `PetLayer.vue`、`Pet2D.vue`、`PetAIController.ts`、`PetIntentExecutor.ts`、`PetLocalRules.ts`、`HttpPetAIProvider.ts`、`MockPetAIProvider.ts` 等核心/`pet2d/ai` 实现；未修改 `DefaultLayout.vue`。
- 未修改角色素材、Go 后端、SQLite schema/migrations、`/api/pet/think`、`/api/ai/chat`、`.env`、`package.json`、`pnpm-lock.yaml`。
- 未创建阶段 8+ 模块（无 DOM 几何/元素感知/物理交互/情绪/聊天/建议/恶作剧/邮件/Action Gateway/长期记忆模块）；未新增复杂设置页面；未引入 3D 或新依赖。

---

## 2. 每个模块的实现说明

### 2.1 FeatureFlags（`living-pet/runtime/FeatureFlags.ts`）

- 存储键与版本：`PET_FEATURE_STORAGE_KEY = 'wb-pet-feature-flags'`，`version = 1`；独立于 `wb-pet-settings`，本阶段未改动 `wb-pet-settings` 任何字段/读写。
- 默认值：`activity: false`、`businessEvents: false`（`DEFAULT_PET_FEATURE_FLAGS` 冻结）。
- 读取规则：
  - 缺失、JSON 解析失败、非对象、`version !== 1`、`flags` 非对象 → 全部 false；
  - 对 `activity/businessEvents` 仅接受严格布尔值 `true`，缺失/字符串/数字等一律 false；
  - 忽略未知字段，不因未知 key 影响已知开关；
  - 存储 `getItem` 异常被捕获并回退默认；`setItem` 异常不影响内存状态、不抛给调用方。
- 写入格式仅 `{"version":1,"flags":{"activity":true|false,"businessEvents":true|false}}`，无任何敏感内容。
- 独立接口：`getFlag(feature)`、`getState()`（返回副本）、`setFlag(feature, enabled)`（返回是否变化，同值不通知/不重复写）、`subscribe(listener)`（返回幂等取消订阅，同一监听器去重，监听器异常隔离）、`listenerCount()`（泄漏测试）。
- Runtime 关系：FeatureFlags 由 `PetRuntimeHost` 单例创建；变更回调先发 `runtime:feature-changed`，再调用 `PetRuntime.syncCapabilities()`；Runtime `start/resume` 同步全部能力，`pause` 暂停全部能力，`destroy` 销毁全部能力并清空事件监听；开关本身不视为业务授权，也不影响 `settings.enabled/roam/muted/aiEnabled`。

### 2.2 ActivityObserver（`living-pet/awareness/ActivityObserver.ts`）

- 三状态 `inactive / active / idle`；默认配置 `{ idleAfterMs: 60_000, activityEmitIntervalMs: 5_000 }`（支持构造注入 config/now/timer/windowTarget/documentTarget 供单测假时钟验证）。
- 监听集合（仅功能开启 + Runtime running + V1 路由合格时挂载，全部 passive，共 7 个）：
  - `window`: `pointerdown`（passive+capture）、`keydown`（passive）、`wheel`（passive）、`touchstart`（passive）、`focusin`（passive）；
  - `document`: `scroll`（passive+capture）、`visibilitychange`（passive）。
  - **不注册** `pointermove`、`mousemove`、`keyup`、`keypress` 或其他事件。
- 隐私实现：所有事件回调为 `() => handleActivity(kind)`，**不读取事件对象任何字段**（不读 key/code/keyCode/target/currentTarget/clientX/clientY/touches/scrollTop 等）；只读取 `document.visibilityState` 作为可见性输入；不查询/读取 DOM 内容、输入框、页面文本。
- 状态规则实现：
  - 合格页面（安全路由模板非 `/login`、`/s*`、`/m*`、`/__unmatched__`；Adapter 已挂载时 `hostVisible` 为 true；开关开且 Runtime running）且文档可见 → `active`，发初始 `user:activity { activityKind:'page' }`，安排单次 idle 计时器；
  - `active` 下有效输入：刷新 `lastActivityAt`；若距上次发活动事件 ≥5s 发 `user:activity { activityKind }`（节流），否则不发；不因每次输入重排计时器；计时器到期若未满 60s 按最近活动时间补一个单次计时器（不轮询/rAF），满 60s 进入 `idle` 并发 `user:idle { idleMs, timestamp }`；
  - `idle` 下有效输入：回 `active`，发 `user:returned { activityKind, idleMs, timestamp }`（idleMs 为进入 idle 后的时长），重新安排单次 idle 计时器；
  - 文档隐藏：进入 `inactive`，移除 6 个输入监听、清除 idle 计时器，仅保留 `visibilitychange` 监听等待恢复；不发虚假 `user:idle`；期间输入不产生事件；
  - 文档恢复可见且路由合格：回 `active`，重新挂输入监听/计时器；短时隐藏发 `user:activity { activityKind:'visibility' }`，隐藏前已 idle 或离开达到 idle 阈值则发 `user:returned { activityKind:'visibility', idleMs }`（按批准设计）；
  - 进入不合格路由（`/login`、`/s`、`/m`、`/__unmatched__`）或 Adapter `hostVisible=false`：`inactive`，移除全部 window/document 监听与计时器、清空上下文；在功能/Runtime 有效期间仅保留 3 个 EventBus 路由/页面订阅用于感知返回合格路由；该路由期间不挂载输入监听、无计时器、无用户事件；
  - 功能关闭或 Runtime pause/destroy：`sync()/pause()/dispose()` 移除全部监听、计时器与路由/页面订阅；`dispose` 幂等且之后不再响应。
- 生命周期/诊断：实现 `sync()`/`pause()`/`dispose()` 接入 Runtime capability；`getDiagnostics()` 返回 `{state, inputListeners, visibilityListener, routeSubscriptions, timerActive}`（仅计数）用于泄漏检查；所有监听通过保存的 target/type/listener/options 精确移除，异常隔离，恢复/重入 `sync` 幂等不重复挂载。
- 无轮询、无 rAF、无 `setInterval`、无 DOM 查询、无持久化；单实例由 Host 管理。

### 2.3 BusinessBridge（`living-pet/awareness/BusinessBridge.ts` + `platform/events/business.ts` + `common.ts` 接入）

- 业务 API 白名单（首批且仅此一项 API 动作）：
  - 仅匹配 `POST` + pathname 完全符合 `/api/jobs/:id/run`（固定静态模板 `/api/jobs/:id/run`，实际 id 不进入事件）；只接受相对 `/api/...` 路径，强制忽略 query/hash 原始 URL。
  - 禁止/未匹配所有其他接口（包括 `/api/tasks*`、`/api/inbox*`、`/api/ai/*`、`/api/file*`、`/api/tree`、`/api/admin*`、`/api/audit*`、`/api/mail*`、`/api/share*`、`/api/pipeline*`、SSE、下载/导出、原始 fetch 等）静默不产生事件；**未接入 task.create/update/skip/delete**。
- 采集入口与 API 行为保持：
  - 在 `lib/common.ts` 的 `apiCall` 处接入：先构造 `init`（保留原 `json` 处理）后调用 `beginBusinessAction(method,url)`；成功在 `return body.data` 前 `completeBusinessActionSuccess(actionHandle, resp.status)`；任何错误（网络/HTTP/业务码/401 跳转）在 `catch` 中 `completeBusinessActionFailure(actionHandle, status, err)` 后原样 `throw err`。
  - 不 monkeypatch `window.fetch`/XHR；不做全局网络监听；不消费响应 stream 二次；不读取请求 `json/body/headers`、响应正文、错误 `message/stack/data`、query/原始 URL；桥接异常全部吞掉，不影响业务返回值/错误对象/跳转/时序。
- 平台白名单工具：
  - 单观察者槽位 `registerBusinessActionObserver`（重复注册同一实例不产生重复事件；幂等注销；注销后旧请求完成不再发给新观察者）。
  - requestId 单调生成 `biz-<n>` 关联 started 与 terminal；`durationMs` 为非负取整耗时；`status` 仅取 0–599 整数（无法获取则 0）。
  - 失败分类固定四值：`network`（network/AbortError/status 0 等）、`timeout`（TimeoutError）、`server`（status≥500）、`unknown`（其余，含 4xx 校验类）；绝不输出原始 Error 对象或错误文本。
- UI 安全信号：
  - 仅订阅 `workbench:ai-open` 与 `aijobs:changed` 两个 window 事件（功能开启 + Runtime running + V1 路由合格时注册，否则 0 个 window 监听）。
  - 回调确认事件没有 detail：读取 `detail` 仅判断 `undefined/null`；非空 detail（含读取异常）一律忽略不桥接；事件 payload 固定 `{ signalKey: 'ai-panel-opened'|'ai-jobs-changed', timestamp }`，不传递/记录 detail 内容。
  - 不修改任何现有 CustomEvent 派发/监听（`HomeView/DefaultLayout/AiChat/TabBar/QuickSearchModal/AiJobsView/useInboxList` 等未改）；`workbench:ai-ask/prefill/open-session`、`aijobs:select` 不注册监听、不桥接。
- 生命周期：`sync()` 按 feature flag + Runtime running + V1 路由惰性挂载/卸载；`pause()`/`dispose()` 注销 action observer、移除 2 个 UI 监听、取消 route:changed 订阅；重复 `sync`/开关切换无重复注册；`getDiagnostics()` 返回 `{active, routeSubscriptions, actionObserverRegistered, uiListeners}`。

---

## 3. 事件定义和载荷结构

保持 7.1 已有 7 个事件及载荷不变：`runtime:started/paused/resumed/destroyed`（`{timestamp}`）、`route:changed`（`{fromRouteName,fromRoutePath,routeName,routePath,timestamp}`）、`page:activated/deactivated`（`{pageId,routeName,routePath,timestamp}`）。

新增 8 个事件（均已加入 `PET_EVENT_TYPES`、`PetEventPayloadMap`、`PAYLOAD_KEYS` 及运行时校验）：

| 事件类型 | 精确载荷字段 | 生产者 / 触发 | 校验要点 |
|---|---|---|---|
| `user:activity` | `{ activityKind: UserActivityKind, timestamp }` | ActivityObserver 进入 active 及 active 下 5s 节流 | `activityKind` 仅 `pointer/key/wheel/scroll/touch/focus/visibility/page`；无坐标/键值/target |
| `user:idle` | `{ idleMs, timestamp }` | ActivityObserver active→idle 边沿一次 | `idleMs` 非负有限数 |
| `user:returned` | `{ activityKind, idleMs, timestamp }` | ActivityObserver idle→active（或隐藏/离开恢复满足条件） | `activityKind` 枚举；`idleMs` 非负有限数 |
| `business:action-started` | `{ requestId, actionKey, method, routeTemplate, timestamp }` | apiCall 进入白名单动作 | `requestId` 匹配 `^biz-\d{1,20}$`；`actionKey` 仅 `job.run`；`method` 仅 `POST`；`routeTemplate` 必须等于 `/api/jobs/:id/run` |
| `business:action-succeeded` | `{ requestId, actionKey, status, durationMs, timestamp }` | apiCall 白名单动作成功返回前 | `status` 整数 0–599；`durationMs` 非负有限数；`actionKey` 仅 `job.run` |
| `business:action-failed` | `{ requestId, actionKey, status, errorCategory, durationMs, timestamp }` | apiCall 白名单动作异常捕获后 | `status` 0–599；`errorCategory` 仅 `network/timeout/server/unknown`；无 Error/错误文本 |
| `business:ui-signal` | `{ signalKey, timestamp }` | BusinessBridge 收到无 detail 的 `workbench:ai-open`/`aijobs:changed` | `signalKey` 仅 `ai-panel-opened/ai-jobs-changed` |
| `runtime:feature-changed` | `{ feature, enabled, timestamp }` | FeatureFlags 变更后由 RuntimeHost 发布 | `feature` 仅 `activity/businessEvents`；`enabled` 严格布尔 |

- 事件守卫拒绝一切额外字段（如 `key/body/token/error/target/x` 等）与非法类型/枚举/负数/超长字符串；字符串长度/requestId 等有上限；不重构旧事件、不引入事件信封、不持久化、无 ring buffer。
- 所有事件均为扁平安全标量元数据，由 `PetEventBus.emit` 再校验后派发；监听器异常隔离/no window 全局注册保持 7.1 实现。

---

## 4. 隐私哨兵测试结果

使用虚构哨兵字符串贯穿 query、hash、实际路径/id、请求体、请求头、认证 Token、响应正文、错误原文、detail、路由 token/密码、键盘 key 等位置；所有断言均通过（0 失败）：

| 测试场景 | 实际结果 |
|---|---|
| EventBus 载荷守卫拒绝额外/敏感字段（`key`、`body`、`error`、`target` 等）及非法枚举/方法/模板/失败分类 | 通过（`eventbus_new_payload_guard_rejects_invalid` 等） |
| ActivityObserver 对 `keydown/pointerdown/wheel/touchstart/focusin/scroll` 事件对象上定义 getter 陷阱（`key/code/keyCode/target/clientX/clientY/touches/scrollTop/value`） | 通过：getter 均未被读取，无异常；事件 JSON 无哨兵（`activity_does_not_read_sensitive_event_fields`、`activity_events_no_sensitive_payload`） |
| job.run 请求携带 URL query/文件路径哨兵、Header 哨兵、Body 哨兵、认证 Token 哨兵、响应正文哨兵 | 通过：事件 JSON 无任何哨兵/原始 URL/`999`/header 名；API 返回数据、请求 headers/body/URL 保持原样（`business_job_run_no_sensitive_leak`、`business_api_behavior_unchanged_headers_body`、`app_job_run_no_sensitive_leak_and_api_unchanged`） |
| 失败场景 Network/Timeout/Server/Unknown 原始错误文本与响应 data 哨兵 | 通过：失败载荷仅固定分类/status/耗时；原始 Error 对象原样重抛、API 错误属性保持不变；载荷无哨兵（`business_failure_*`、`app_job_run_failure_classified_no_raw_error`） |
| CustomEvent 含敏感 detail 的 `workbench:ai-open`/`aijobs:changed`；detail getter 抛错 | 通过：均不桥接、不读取/不输出 detail、不抛异常（`business_ui_detail_events_not_bridged`、`app_ui_detail_events_not_bridged`） |
| 永久排除 CustomEvent（`workbench:ai-ask/prefill/open-session`、`aijobs:select`） | 通过：BusinessBridge 不注册这些事件的监听；携带哨兵 detail 派发也不产生事件（`business_excluded_event_not_listened_*`、`business_excluded_events_no_signal_or_sentinel`） |
| `/s/TOKEN?password=...`、`/login` 路由与事件 | 通过：事件仅含安全路由模板 `/s/:token`、`/login`；无 token/密码；模块 inactive、零输入监听/零业务钩子、无 user/business 事件（`app_share_route_inactive_detached_no_sensitive_leak`、`app_login_page_excluded_and_layout_unmounted`） |
| FeatureFlags 持久化内容 | 通过：仅 `version/flags` 布尔值，无哨兵/敏感内容；`wb-pet-settings` 哨兵内容保持不变（`featureflags_persist_versioned_format`、`featureflags_does_not_touch_wb_pet_settings`） |
| 全局网络/监听副作用 | 通过：未 monkeypatch fetch/XHR；BusinessBridge 排除/未匹配路径 0 事件且 fetch 调用次数/行为不变；App 全程 0 Console Error / 0 JS Exception / 0 unhandled |

---

## 5. 状态机测试结果

核心单测使用真实 `ActivityObserver` + 假时钟/假计时器/假 window/document（共通过 83/83，其中状态机相关检查全部通过）：

| 用例 | 实际结果 |
|---|---|
| 默认配置 | `idleAfterMs=60000`、`activityEmitIntervalMs=5000`（`activity_default_config_60s_5s`） |
| 功能默认关闭 | inactive、window/document 监听 0、计时器 0、无事件（`activity_disabled_zero_listeners_timers`） |
| 合格页面进入 active | 状态 active；6 个输入监听 + 1 个 visibility 监听 + 3 个路由订阅；计时器 active；初始 `user:activity {activityKind:'page', timestamp:0}`；无 pointermove/mousemove/keyup/keypress 监听；全部监听 passive（`activity_eligible_page_active`、`activity_initial_event_contract`、`activity_forbidden_events_not_listened`、`activity_listeners_all_passive`） |
| 5 秒节流 + 单计时器 | 1s 内输入不重复发；5s 后发 `wheel`；随后多次输入不追加；计时器仅创建 1 个且未重排（`activity_throttle_*`） |
| 60 秒 idle | 10s 活动后计时器先在 60s 检查不足 60s，补单次计时器至 70s；70s 状态 idle，`user:idle {idleMs:60000, timestamp:70000}`；idle 后无轮询计时器、无重复 idle（`activity_60s_idle_transition`、`activity_idle_no_polling_timer`） |
| idle 后 returned | 90s 指针活动回 active，`user:returned {activityKind:'pointer', idleMs:20000, timestamp:90000}`，重新安排计时器（按 idleSince=70s 语义）（`activity_idle_to_active_returned`） |
| 页面隐藏/恢复 | 隐藏后 inactive、input=0、visibility=1、timer=false、无虚假 idle；隐藏期间输入不触发；恢复短隐藏发 `user:activity {activityKind:'visibility'}` 并恢复 input=6/vis=1/timer=true（`activity_hidden_*`、`activity_visible_restores_active`、`app_page_hidden_inactive_cleans_inputs_timer`、`app_page_visible_restores_active`） |
| idle 后隐藏再恢复 | 100s 恢复发 `user:returned {activityKind:'visibility', idleMs:40000, timestamp:100000}`（idleSince=60s）（`activity_hidden_after_idle_returns_with_idle_duration`） |
| 不合格路由 | `/login`、`/s/:token`、`/m`、`/m/files`、`/__unmatched__` 均进入 inactive，window/document 监听 0、timer=false；路由恢复 `/file` 发 `user:activity page` 并回 active；Adapter `hostVisible=false` 也 inactive（`activity_ineligible_routes_inactive_clean`、`activity_adapter_host_hidden_inactive`、`activity_route_back_activates`、`route_eligibility_v1_scope`） |
| 重复 sync/启动停止/关闭/暂停/销毁 | `sync()` 重复调用无重复监听/timer/事件；feature=false 清空监听/计时器/路由订阅；Runtime paused 后 pause+sync 保持 inactive，resuming+sync 恢复一次；`dispose()` 幂等彻底清理（`activity_repeated_sync_idempotent`、`activity_feature_off_cleanup`、`activity_pause_cleanup_and_no_attach_when_paused`、`activity_resume_restores_once`、`activity_dispose_idempotent_cleanup`） |
| 真实 App 状态 | 启用 activity 后 active 且初始 `user:activity page`；5s 节流在真实浏览器验证；隐藏/恢复验证；`/file↔/todo` KeepAlive 与快速切页保持 active、无重复监听；`/s/:token` 与 `/login` 下 inactive（`app_*` 共 29 项通过） |

---

## 6. 监听器与计时器泄漏检查

实际计数/泄漏测试结果：

- **ActivityObserver 诊断计数（通过 `getDiagnostics()` 与假目标计数双重验证）**：
  - 关闭/销毁/暂停/功能关闭：input=0、visibility=0、routeSubscriptions=0、timerActive=false；假 window/document 监听数 0；EventBus 仅剩测试自身 3 个收集器监听（无 Observer 残留）；dispose 幂等；
  - 激活：input=6、visibility=1、routeSubscriptions=3、timerActive=true；全部 7 个 window/document 监听 passive；
  - 隐藏：input=0、visibility=1、timerActive=false、routeSubscriptions=3；恢复后回 6/1/true；
  - 不合格路由：window/document 监听 0、timer=false、routeSubscriptions=3 保留用于检测路由返回（不产生输入监听/user 事件）；
  - 重复 `sync()`、快速开启/关闭、Runtime pause/resume 后计数不累积，单次 idle 计时器最多 1 个；无 `setInterval`/`requestAnimationFrame`；计时器 `created` 在多次输入期间保持 1（不随输入重建）。
- **BusinessBridge 诊断计数**：
  - 关闭/暂停/销毁/不合格路由：uiListeners=0、actionObserverRegistered=false、routeSubscriptions=0（不合格路由保留 1 个 route:changed 订阅以恢复；关闭/暂停/销毁为 0）；window 监听 0；
  - 激活：uiListeners=2（仅 `workbench:ai-open`、`aijobs:changed`）、actionObserverRegistered=true、routeSubscriptions=1；
  - 重复 `sync()`、重复开关、路由往返均不重复注册；平台观察者注销后 `hasBusinessActionObserver()=false`。
- **RuntimeHost 与 App 全链路计数**：
  - 真实 App UI 测试订阅 15 个观察者事件后基线 listenerCount=15；开启 activity/business 后稳定为 19（15 + 3 + 1）；
  - KeepAlive `/file→/todo→/file` 及快速 5 次路由切换后 listenerCount 保持 19，Runtime 实例 ID 不变；
  - 6 轮快速开关（每轮 activity/business 各开/关一次）产生 24 条 `runtime:feature-changed`，最终 listenerCount 保持 19、input=6/vis=1/timer=true、business ui=2/action=true/route=1，无增长；
  - App 真实 `__vue_app__.unmount()` 后：Activity `{state:inactive,input:0,visibility:0,routeSubscriptions:0,timerActive:false}`、Business `{active:false,routeSubscriptions:0,actionObserverRegistered:false,uiListeners:0}`、Host `null`、Adapter `null`、EventBus listenerCount 0、FeatureFlags 订阅数 0（Host 销毁清理）、AI `disposed=true`、`window.__petRuntime`/`window.__petAI` 删除、无 unhandled；
  - `GET /api/...`/非白名单调用不创建额外监听；未使用 rAF/轮询定时器；新模块静态扫描无 `setInterval`/`requestAnimationFrame`/`window.addEventListener` 直接调用（除 Activity/Business 自身受控生命周期监听；业务桥仅由 BusinessBridge 注册，不使用全局 fetch/XHR hook）。

---

## 7. App 集成测试

新增真实 App UI 集成测试（Vite dev + Headless Chrome CDP，真实 `App.vue`/`PetRuntimeHost`/`FeatureFlags`/`ActivityObserver`/`BusinessBridge`，仅 mock 业务 API；脚本 `/tmp/test_pet7_2_ui.py`）：

- 命令：`python3 /tmp/test_pet7_2_ui.py 9503 http://127.0.0.1:4020`
- 实际结果：`DONE ok= True total= 29 failed= []`；`ERRS [] EXCS []`；`/tmp/pet7_2_ui_result.json` 已保存。
- 覆盖与结果：
  1. 默认加载（无 flags 存储）：Runtime running 单实例，flags 全 false；Activity `inactive/0/0/0/false`、Business `false/0/false/0`；无新事件；订阅 15 个事件基线 15。
  2. 存储版本不兼容（`version:99`）重载：全部回退 false，模块无监听/无事件；随后通过 `setFeatureFlag` 写入合法 v1 数据。
  3. 开启 activity：`runtime:feature-changed` 精确载荷；Activity active + `user:activity page` + 6/1/3/timer=true；Business 仍关闭；存储 JSON 精确 `{version:1,flags:{activity:true,businessEvents:false}}`；Runtime ID 不变。
  4. 节流/输入：5s 内输入不发；约 5.15s 后 wheel 发 `user:activity wheel`（精确字段，无 key/坐标哨兵）；立即重复输入被节流；无 Console Error。
  5. 隐藏/恢复：hidden → inactive、input=0、vis=1、timer=false、无 user 事件；pointerdown 无效；visible → active、`user:activity visibility`，input=6/vis=1/timer=true。
  6. 开启 businessEvents：独立 `runtime:feature-changed`；Business active/ui=2/action=true/route=1；Activity 保持 active。
  7. 安全 CustomEvent：`workbench:ai-open`/`aijobs:changed` 正常桥接 2 条 `business:ui-signal`；带敏感 detail 的两事件均不桥接；`aijobs:select` 无桥接。
  8. `apiCall('/api/jobs/999/run?token=...&path=...', {POST, headers, json})`：返回 data 原样包含 `UI_RESPONSE_SENTINEL`/value 7；fetch 收到的 URL/Authorization/自定义 header/body 均保持原样；Business 事件 2 条（started/succeeded）精确载荷、same requestId、status 200、duration≥0、无任何哨兵/原始 URL/`999`/header 名。
  9. 非白名单 API（inbox/tasks/ai/GET jobs）4 次调用：fetch 调用 4 次，business 事件 0。
  10. job.run server 500：apiCall 抛错保留 `status=500/code=50000/msg=UI_SERVER_MSG_SENTINEL/data.secret=...`；business failed 事件 errorCategory=`server`、status=500，无原始 msg/data 哨兵。
  11. 独立启停：关 activity 时 Business 仍 active 且 UI 信号正常；关 business 时 Business 清理、Activity 保持其当前状态、Runtime 仍 running/同 ID。
  12. 重新开启两者后：Activity 6/1/3/true，Business 2/true/1，listenerCount=19。
  13. KeepAlive `/file→/todo→/file`：route:changed 3 次、7.1 page 事件正常；user/business 额外事件 0；两模块状态/listenerCount 稳定、Runtime ID 不变。
  14. 快速 5 次路由切换：routeChanges=5，无 user/business 重复事件，状态/计数稳定，Runtime ID 不变。
  15. `/s/UI_SHARE_TOKEN_SENTINEL?password=...`：routePath=`/s/:token`，Activity inactive/无输入/无 timer、Business inactive/无 UI 监听/无 action observer；派发 pointer/keyboard/ai-open 0 user/business 事件；共享 token/密码哨兵不在任何事件中；返回 `/file` 恢复 active/钩子 并重新发 `user:activity page`。
  16. 登录页排除（clearAuth → `/login`）：DefaultLayout 卸载触发 `page:deactivated`；Activity inactive input=0/vis=0/timer=false；Business inactive ui=0/action=false；输入/UI 事件 0；Runtime 仍 running/同 ID、flags 保留；恢复登录回 `/file` 恢复活动并重新触发 `user:activity page`，无重复 runtime:started。
  17. 6 轮快速开关：feature-changed=24，无监听/计时器/订阅累积，最终状态正确、Runtime 同 ID。
  18. 真实 App unmount：全模块清理（详见 §6），`page:deactivated '/file'` + `runtime:destroyed` 各 1 次，无 unhandled、无 Console Error/JS Exception。

---

## 8. 全量回归结果

| 测试 | 实际结果 |
|---|---|
| 阶段 7.2 核心独立测试（`/tmp/pet7_2_core_test.js`，通过 `/tmp/run_pet7_2_core_test.py 9502 http://127.0.0.1:4020`） | **通过：83/83**，ERRS []，EXCS []；覆盖 EventBus/FeatureFlags/路由资格/ActivityObserver/BusinessBridge/RuntimeHost |
| 阶段 7.2 真实 App UI 集成测试（`/tmp/test_pet7_2_ui.py 9503 http://127.0.0.1:4020`） | **通过：29/29**，ERRS []，EXCS [] |
| 阶段 7.1 核心测试（`/tmp/run_pet7_runtime_test.py 9504 http://127.0.0.1:4020`） | **通过：50/50**，ERRS []，EXCS []；说明：其中 `event_types_exact_minimal_set` 断言因 7.2 正式新增 8 事件从 7 项扩展更新为 15 项全集校验，其余 49 项原样未改并通过 |
| 阶段 7.1 真实 App UI 测试（`/tmp/test_pet7_runtime_ui.py 9501 http://127.0.0.1:4020`） | **通过：14/14**，ERRS []，EXCS []（原样未改） |
| Mock 纯逻辑测试 | **通过：55/55**，ERRS []，EXCS [] |
| Mock UI 测试 | **通过：31/31**，`no_console_errors []`、`no_js_exceptions []` |
| 真实 Provider 专项测试 | **通过：33/33**，ERRS []，EXCS [] |
| 真实 Provider UI 测试 | **通过：7/7**，ERRS []，EXCS [] |
| 原有 65 项桌宠回归 | **通过：65/65**，`RECORD console {"errors": [], "warnings": [], "exceptions": []}` |
| UI Token 检查（`node scripts/check-ui-tokens.mjs`） | **通过**（exit 0）：`UI 设计系统门禁通过：无硬编码颜色、无业务侧 Element Plus 直引、无 legacy 控件类` |
| `vue-tsc --noEmit` | **通过**（exit 0） |
| `pnpm build` | **通过**（exit 0）：`✓ built in 15.29s` |

说明：Go 未在本阶段修改，未重跑 Go 测试；未触碰运行中的 8001 服务。所有测试脚本沿用项目既有 Vite dev + Headless Chrome CDP 方式（`/tmp/`），未引入新测试依赖；`STAGE7_2_IMPLEMENTATION_REPORT.md` 为本阶段唯一新增文档。

---

## 9. 生产构建隔离检查

在最终代码执行 `pnpm build` 后检查 `frontend/dist`：

- `webp` 资源数量：**11**（仅 `calico-cat` 角色素材）；
- 禁止文件（`.glb` / `pet2d-lab.html` / `*usagi*` / `*trump*` / `*character-design*` / `*sprite-pet*`）数量：**0**；
- 关键词命中（`dist/assets/*.js`）：
  - `__petRuntime`: **0**
  - `__petAI`: **0**
  - `__pet72`: **0**
  - `MockPetAIProvider`: **0**
  - `mock network error`: **0**
  - `UnavailablePetAIProvider`: **0**
  - `pet2d-lab`: **0**
  - `pet2d-local`: **0**
  - `GLTFLoader`: **0**
  - `three.module`: **0**
  - 真实接口/功能存在：`/api/pet/think`: **1**、`pet AI request time`（前缀匹配 timeout 文案）: **1**、`pet AI request failed`: **1**
  - 7.2 生产功能存在：`wb-pet-feature-flags`: **1**、`business:action-started`: **1**、`user:activity`: **1**、`runtime:feature-changed`: **1**、`/api/jobs/:id/run`: **1**
- 结论：DEV 测试探针与 Mock/测试页/第三方素材/3D 均未进入生产包；FeatureFlags/ActivityObserver/BusinessBridge 白名单桥已进入生产包，符合阶段 7.1/7.2 生产隔离要求。

---

## 10. 遗留问题

1. **无用户可见设置入口**：按任务书“不增加复杂设置页面”，本阶段 FeatureFlags 仅通过 `wb-pet-feature-flags` 本地存储与 DEV 测试探针控制，未在现有设置弹窗新增开关；后续可经评审在现有 `pet-settings` 弹窗添加最多两个极简 Switch，不新建页面。
2. **不合格路由上的内部路由订阅**：ActivityObserver/BusinessBridge 在功能开启且 Runtime running 时，于 `/login`、`/s/`、`/m` 仍保留 3 个 / 1 个 EventBus 内存路由/页面订阅以感知返回合格路由；期间 window/document 监听 0、计时器 0、action observer/UI 监听 0，不产生 user/business 事件、不发请求、不读 DOM/敏感内容。若评审要求这些路由上连内部 EventBus 订阅也为 0，需要后续增加 Host 级路由门控钩子评审（当前符合 V1 不运行感知/无请求/无几何/AI 的约束）。
3. **隐藏页面的可见性监听保留**：ActivityObserver 在文档隐藏时移除全部输入监听与 idle 计时器，但保留 1 个 `visibilitychange` 监听用于页面恢复可见时及时回 active（避免引入轮询/依赖其他模块）；若评审要求隐藏时监听完全为 0，需要外部可见性事件桥替代。
4. **7.2 事件命名与既有 7.1 批量错误分类**：沿用 7.1 colon 命名 + 扁平精确载荷，未引入全局信封；失败分类按任务书固定为 `network/timeout/server/unknown`，4xx 校验/权限类归入 `unknown`（不区分 auth/validation）；如需新增类别需评审更新类型/守卫/测试。
5. **业务白名单范围**：首批仅 `job.run` + 两个无 detail UI 信号；`task.*` 按任务书明确禁止接入，未实现；后续扩展任何业务事件必须重新评审白名单、载荷字段与哨兵测试，不得开启全局 fetch/XHR 监听。
6. **单标签运行与持久化范围**：FeatureFlags 为本地 localStorage 偏好（单标签内存 + 下次加载读取），不做跨标签 `storage`/BroadcastChannel 同步（阶段 17）；`requestId` 为单标签内单调编号，不持久化、不跨标签关联。
7. **ActivityObserver 隐藏后返回语义**：按已批准设计，隐藏恢复时若离开前是 idle 或离开 ≥ idleAfterMs 发 `user:returned(activityKind:'visibility')`，否则发 `user:activity(activityKind:'visibility')`；未来阶段消费方可据此统一处理。
8. **既有测试脚本**：新增 7.2 核心/UI/7.1 回归脚本仍位于 `/tmp/`（与项目历史阶段一致），未纳入仓库/CI；后续如要求 CI 固化可评审迁移并保留无新增依赖方式。
9. **未修改 Go/SQLite/AI API/PetLayer/Pet2D/素材**：无相关遗留；未提交 Git、未推送、未部署。

---

**阶段 7.2 实施完成。已停止，等待 ChatGPT 审核；不自行开始阶段 7.3 或阶段 8。**
