# 阶段 9.2B 总体验收与归档报告

> 日期：2026-12-17  \
> 项目路径：`/data/workspace/tmp/workbench`  \
> 分支 / HEAD：`main` / `43011a0`  \
> 报告性质：只读审查 + 仅新增本归档报告；未修改生产代码、测试代码、配置、依赖、既有 R3/R4/R5 报告或 R2/审计/浏览器验收报告；未运行测试/构建；未提交、未推送、未部署；未启动 R6。  \
> 最终结论：**CONDITIONAL PASS（有条件验收通过 / 可有条件技术归档）**。R3→R4→R5 的实现契约与自动化验证在已执行范围内通过，但 F-01、O-2、F-03、F-05、人工桌面/pinch/CSS transform、真实后端 E2E/CI/长时性能等仍为 UNKNOWN/DEFERRED；不建议在未记录人工接受前宣称为“无条件生产验收通过”。

---

## 1. 阶段目标与最终结论

### 1.1 阶段目标

阶段 9.2B 的目标是在既有 Living Pet T2 UI World 自主移动基础上，完成以下归档闭环：

1. 解决真实浏览器验收发现的 O-1（静态无事件页面快照老化后 World 移动停滞/无法恢复）；
2. 不引入第二调度器、第二套 rAF、全局 MutationObserver、周期轮询、3D、扩大快照采集范围或 AI/Behavior 直接消费几何数据；
3. 按 R3 设计实现 Observer 按需刷新、Host Proxy/Consumer/PetLayer 取消与代际隔离、settle-once、P-LOOP 不变量、单槽 pending outcome 单次消费、生命周期取消与 floor fallback；
4. 保持既有双 FeatureFlag（`uiWorldGeometry` / `uiWorldMove`）独立、默认关闭、v1 存储语义与 PetLayer 唯一调度权；
5. 用可重复自动化测试覆盖 R4 实施与 R5 高风险专项，并形成可追溯验收归档。

### 1.2 最终结论

- **实现与自动化测试范围：PASS**。R3 契约已在 R4 落地；R4 全量 14 套件 / 575 assertions 与 R5 全量 18 套件 / 612 assertions 均通过；`vue-tsc --noEmit` 退出码 0（R4 的 UI Token、`pnpm build` 日志退出码亦为 0）。
- **总体验收：CONDITIONAL PASS（有条件通过）**，不是无条件生产发布验收。阻塞“无条件验收/生产发布”的主要保留项为：F-01 真实参数标定、O-2/长内容滚动真实验证与产品接受、人工桌面浏览器/pinch/CSS transform 验收、真实后端 B-lite E2E/CI/长时性能基线；F-03/F-04/F-05 与 S1/S4 测试边界为低到中风险残余。
- **当前已实现代码范围内无 FAIL**：历史 F-02（卸载竞态）已由 9.2B-R1 修复并复审 PASS；历史真实浏览器 O-1 观察已由 R4 B-lite 按需刷新修复并由自动化静态等待测试覆盖，但**尚无 R4 之后的新一轮人工真实浏览器验收报告**；因此不把历史 9.2B-AC 报告扩大解释为 B-lite 的人工验收通过。
- **归档建议**：允许作为“阶段 9.2B 技术归档（条件验收通过）”归档，前提是人工明确接受本文 §5 的残余风险与 §8 条件；若组织口径要求所有 UNKNOWN 关闭后才允许归档，则当前应保持“待人工确认/待补测”，不宣称无条件归档。

### 1.3 实际审查材料路径核对

> 按要求先确认真实文件路径；以下为用户列名与仓库实际文件不一致之处。

| 要求审查材料 | 实际路径 / 标题 | 核对说明 |
|---|---|---|
| `STAGE9_2B_R3_DESIGN_REPORT.md` | `frontend/src/pet2d/docs/STAGE9_2B_R3_DESIGN_REPORT.md`《阶段 9.2B-R3：B-lite 按需快照刷新设计报告》 | 存在；16:34 生成；最终设计依据 |
| `STAGE9_2B_R4_IMPLEMENTATION_REPORT.md` | `frontend/src/pet2d/docs/STAGE9_2B_R4_IMPLEMENTATION_REPORT.md`《阶段 9.2B-R4：B-lite 按需快照刷新实施报告》 | 存在；17:23 生成（含 R4 后续一致性审查修订，26→27 口径与 UNKNOWN 边界） |
| `STAGE9_2B_R5_TEST_REPORT.md` | `frontend/src/pet2d/docs/STAGE9_2B_R5_TEST_REPORT.md`《阶段 9.2B-R5：高风险测试专项补齐报告》 | 存在；17:40 生成；37 新增断言 |
| `STAGE9_2B_FINAL_AUDIT_REPORT.md` | **不存在**；实际为 `frontend/src/pet2d/docs/STAGE9_2_FINAL_AUDIT_REPORT.md`《阶段 9.2B 最终独立代码审计报告》 | 文件名缺少 `B`；文内为 9.2B 最终独立审计，并包含 §9 9.2B-R1 修复复审更新（F-02 FIXED/PASS） |
| `STAGE9_2B_R2_INVESTIGATION_REPORT.md` | `frontend/src/pet2d/docs/STAGE9_2B_R2_INVESTIGATION_REPORT.md`《阶段 9.2B-R2 静态快照老化与滚动感知专项调查报告》 | 存在；15:17 生成；证明 O-1/O-2 根因与方案建议 |
| 9.2B 真实浏览器验收报告 | `frontend/src/pet2d/docs/STAGE9_2_BROWSER_ACCEPTANCE_REPORT.md`《阶段 9.2B-AC 真实浏览器验收报告》 | 文件名实际无 `B`；标题为 9.2B-AC；14:38 生成，早于 R2/R3/R4/R5，因此**不覆盖 R4 B-lite 之后的真实浏览器人工验收** |
| 浏览器验收记录/证据 | `/tmp/pet-acceptance/shots/`（24 张 PNG）、`/tmp/pet-acceptance/logs/{backend,vite,preview}.log` | 本报告审查时仍存在；位于 `/tmp` 临时目录，不在仓库版本控制内 |
| 当前源码/测试/Git | `frontend/src/living-pet/**`、`frontend/src/components/pet/PetLayer.vue`、`frontend/tests/pet/**`、`frontend/src/pet2d/**` | 按当前源码只读核对；HEAD `43011a0`，`git status --short` 42 项 |

补充：本轮另外参考了 `STAGE9_2_IMPLEMENTATION_REPORT.md`（9.2B T2 初始实施）、`STAGE9_2_IMPLEMENTATION_ADMISSION_CHECKLIST.md`、`STAGE8_3_ARCHITECTURE_DECISION.md`（3D 暂缓/边界）与当前 R4/R5 执行日志（`/tmp/r4_full_test_final.log`、`/tmp/r5_full_test_final.log`、`/tmp/r5_tsc_final.log`、`/tmp/r4_tokens_final.log`、`/tmp/r4_build_final.log`）。本轮未执行测试/构建，测试统计均来自既有报告与日志，不把未执行项重新标为 PASS。

---

## 2. R3/R4/R5 演进关系

```mermaid
flowchart LR
  A["9.2B T2 基线 + 9.2B-AC 真实浏览器验收"] --> B["9.2B-R1：F-02 卸载竞态修复"]
  B --> C["9.2B-R2：O-1 静态快照老化 / O-2 滚动调查"]
  C --> D["9.2B-R3：B-lite 按需快照刷新设计"]
  D --> E["9.2B-R4：Observer / Host / Consumer / PetLayer 实施<br/>14 套件 / 575 assertions"]
  E --> F["R4 报告一致性审查<br/>修正 26→27 口径与 UNKNOWN 边界"]
  F --> G["9.2B-R5：S1/S2/S4/S5 高风险测试补齐<br/>18 套件 / 612 assertions"]
  G --> H["9.2B 最终验收与归档<br/>CONDITIONAL PASS"]
```

| 阶段 | 目标与产出 | 对后续的影响 |
|---|---|---|
| 9.2B T2 基线 + R1 | T2 UI World 自主移动；R1 修复 F-02（PetLayer 异步续体卸载竞态）；真实浏览器验收 9.2B-AC 核心交互通过，但暴露 O-1（静态快照老化导致 World 停发）与 O-2（页面滚动未覆盖），并保留 F-01/F-03/F-04/F-05 UNKNOWN | 形成 12 套件 / 529 assertions 基线；决定 O-1 需要单独设计，不做 3D/第二调度器/扩大采集 |
| 9.2B-R2 | 只读调查 O-1/O-2 根因；确认 Observer 纯事件驱动、无周期 timer/rAF/轮询/MutationObserver；推荐 B-lite 按需单次刷新（复用 PetLayer 调度与 Observer 100ms 合并）；O-2 维持现状或另立设计 | 确立“只做 O-1 B-lite、不做 O-2、不改字段/监听/常量”的设计边界 |
| 9.2B-R3 | 冻结 B-lite 契约：Observer `requestRefresh`、Host Proxy、Provider optional/Consumer wrapper、PetLayer 单槽 pending token + 现有 `loop()` 单次消费、P-LOOP、settle-once、取消/代际隔离、floor 回退语义、测试矩阵 #1–#15 + S1–S6 | 作为 R4 唯一实施依据；明确 O-2/F-01/F-03/F-04/F-05 不在本设计关闭范围 |
| 9.2B-R4 | 实施 4 个生产文件（Observer/Host/Consumer/PetLayer）并新增 R4 core 27 + UI 19 测试；全量 14 套件 / 575 assertions；tsc/UI Token/build 通过；未新增快照字段/调度器/rAF/3D/依赖 | 解决 O-1；R4 报告经一致性审查补充 26→27 原因与 S1/S2/S4/S5 严格覆盖缺口（UNKNOWN） |
| 9.2B-R5 | 仅新增测试/runner/报告：S1 14、S2 6、S4 8、S5 9，共 37 assertions；保留 575 基线；全量 18 套件 / 612 assertions；`vue-tsc` 退出码 0 | 补齐 R4 审查发现的 S1/S2/S4/S5 测试缺口；S1 仍有 4 个公开 API 不可达内部防御分支 UNKNOWN；S4 存在闭包直接 spy 限制；生产源码零变化 |
| 最终验收（本报告） | 只读汇总 R2/R3/R4/R5/审计/浏览器验收与当前源码/Git，仅新增本报告 | 给出 CONDITIONAL PASS 与归档条件/后续优先级；不启动 R6 |

---

## 3. 设计与实现一致性

### 3.1 架构关系

```mermaid
flowchart TB
  subgraph PetGroup["PetLayer.vue（唯一调度 / 位置 / 交互控制者）"]
    S["既有 scheduleNext() timer"]
    L["既有 loop() 唯一 rAF"]
    Pending["单槽 pendingWorldRefresh + token"]
    Move["World 目标 / Floor Fallback"]
  end
  subgraph WorldGroup["World 刷新链路（只读快照，不写 pos）"]
    Consumer["Consumer：pendingTickets + provider generation"]
    Provider["Provider：fresh / stale 判定"]
    Host["Host Refresh Proxy：pendingProxyTickets + hostGeneration"]
    Observer["UIWorldObserver：requestRefresh 单飞<br/>复用唯一 100ms timer"]
    Snapshot["UIWorldSnapshot（8 字段只读）"]
  end
  S -->|"仅本地 walk 且 eligible"| Pending
  Pending --> Consumer
  Consumer --> Provider
  Provider -->|"stale / missing"| Host
  Host --> Observer
  Observer --> Snapshot
  Snapshot --> Provider
  Provider -->|"fresh / refreshed 后"| Consumer
  Consumer -->|"completion 仅写 outcome"| Pending
  L -->|"下一帧单次消费"| Move
  Snapshot -.->|"禁止直接消费"| AI["AI / Behavior / Pet2D"]
  Observer -.->|"保持禁止"| Out["第二调度器 / 第二 rAF / 全局 MutationObserver / 周期轮询 / 3D / O-2 扩展"]
```

### 3.2 R3 契约逐项核对

| R3 要求 | R4/R5 实现与证据 | 结论 |
|---|---|---|
| Observer 按需刷新 | `UIWorldObserver.requestRefresh()` 公开窄入口；复用既有唯一 100ms `refreshTimer`/`scheduleRefresh`；单飞合并、已有事件飞合并、最小启动间隔 1000ms、失败冷却 2000ms、失败不提前递增 revision；成功返回实际 `revision/pageEpoch/capturedAt`；fresh 由 Provider 判定不触发刷新 | **PASS** |
| Host Proxy / Consumer / PetLayer 取消与代际隔离 | Host 自建 `pendingProxyTickets` Deferred、`hostGenerationSequence`、cleanup 中 `worldRefreshProxy.dispose()` 同步结算旧票据；Consumer 自建 `pendingTickets`、`provider` 身份 + `moveProviderGeneration` 校验、`dispose()` 立即结算；PetLayer 单槽 `pendingWorldRefresh` + `worldRefreshToken`、`cancelWorldMove` 首行失效 pending；R5 S2 6/6、S5 9/9 与 R4 core 覆盖 | **PASS**（F-03 更广义 Host 独立替换 UI 迁移边界另列 UNKNOWN） |
| settle-once | Observer 使用 `settled` 守卫、`flush` wrapper + `settleFlightAfterFlush`、各 `cancelRefresh(reason)` 早退出口；Host/Consumer `settle*Ticket` 幂等守卫；completion 永不 reject；R5 S1 公开可达 14/14、S2 永不 resolve Promise 6/6 证明 | **PASS**（S1 4 个内部防御分支 UNKNOWN） |
| P-LOOP 不变量 | `shouldLoop()` 保持 `petLayerMounted && !document.hidden && hostVisible.value && settings.enabled` 未放宽；`beginWorldRefreshPending` 先检查 `shouldLoop()` 且单槽；pending 消费只调用既有 `syncLoop()`；`loop()` pending 分支不提前 return、底部仍由唯一 `requestAnimationFrame(loop)` 续约；四类安全门禁同步清 pending/停 loop（R4 `ui_s3_*`） | **PASS** |
| pending outcome 单次消费 | completion 回调只写入 `pendingWorldRefresh.outcome`；`loop()` 消费前先清空 pending，再校验 token/eligibility；`cancelled/superseded` 不调用 Provider/startWalk/scheduleNext，跳同帧 idle 调度；R5 S4 8/8 覆盖 refreshed/failed/cancelled/superseded/重复/延迟/隐藏竞争 | **PASS**（闭包直接 spy 限制另列） |
| 生命周期取消 | `cancelWorldMove` 在 `hadWorld` 早退前调用 `invalidateWorldRefreshPending()`；`stopLoop`/`onUnmounted`/`touch`/`playAction`/`goSleep`/hover look 等失效路径同步清理；路由/关闭/隐藏/卸载/双开关/focused 等路径由 R4/R5 UI 与 core 覆盖 | **PASS** |
| floor fallback | `startLocalWalkDecision` 在开关/eligibility 失败、refresh unavailable、fresh 但建议失败时调用 `fallbackFloorWalk()`；accepted refresh 时等待单次 flight，`failed` 与 `refreshed` 后建议失败均回退 floor；既有 floor 物理/概率/TTL/arrive 规则未改；R5 S4 failed 场景验证 floor 回退 | **PASS** |
| 双 FeatureFlag 独立 | `uiWorldGeometry` / `uiWorldMove` 独立存储、默认均 `false`、`version=1`；Provider `isSourceEnabled` 要求两者同时为真才进入 World 建议；几何关闭触发 Observer teardown，移动关闭使 Provider 在读取几何前短路；设置面板独立开关与依赖提示保留；未改默认值/v1 | **PASS**（AC 浏览器 A/E 证据为 R4 前基线；R4/R5 回归通过） |
| 原有 PetLayer 调度器与 rAF 保持唯一 | `PetLayer.vue` 仅有既有 `scheduleNext()` timer 链与 `startLoop/loop` 的 rAF（代码仅在 1441、1610 两处既有入口调用 `requestAnimationFrame`）；Provider/Consumer/Host 内无任何定时器/rAF；Observer 仅复用既有 100ms 单次 timer；未新增第二调度器/第二套 rAF | **PASS** |
| 未扩大快照采集/隐私边界 | `UIWorldSnapshot` 仍为 8 字段（schemaVersion/revision/pageEpoch/capturedAt/viewport/contentArea/contentScrollMoved/regions），v1；Observer 仍仅绑定 `.main`/授权区域祖先链 passive scroll，未绑定 document/window scroll；无新增字段/文本/aria/业务数据/DOM 标记；Host 代理向 PetLayer 只暴露最小 outcome（无几何元数据） | **PASS**（O-2 未处理见 §5） |

### 3.3 设计一致性结论

R3 设计中的 B-lite 主契约、取消代际、settle-once、P-LOOP、单次消费、生命周期清理、floor fallback、双开关与单一调度器边界在 R4 源码中均已实现；R5 未修改生产代码，只补充验证。对照 R3 明确列出的范围排除项（O-2、F-01、F-03、F-04、F-05、3D、AI/Behavior、扩大采集、第二调度器/周期轮询），未发现实现越界；但这些未关闭项必须在验收结论中保留为 UNKNOWN/DEFERRED，不能因主路径 PASS 而视为已解决。

---

## 4. 测试统计与覆盖矩阵

### 4.1 断言与套件统计

| 层级/阶段 | 套件数 | assertions | 结果与证据 |
|---|---|---|---|
| 既有 12 套件基线（7.1/7.2/7.3/8.2/8.2R1/9.2） | 12 | 529 | 既有断言保留；R4/R5 全量通过 |
| R4 新增 core | 1 | 27 | 27/27 PASS（初始 26，S1 复核补 route-disabled 早退检查后 27） |
| R4 新增 UI | 1 | 19 | 19/19 PASS（含 `ui_r4_01` 静态真实等待 >5s、S3 四门禁、S6 等） |
| **R4 全量基线** | **14** | **575** | `/tmp/r4_full_test_final.log`：PASS=14 FAIL=0 UNKNOWN=0 NOT_RUN=0，575/575 |
| R5 S1 core | 1（`9.2R5:s1`） | 14 | 14/14 PASS；另记录 4 个公开 API 不可达内部防御分支 UNKNOWN |
| R5 S2 core | 1（`9.2R5:s2`） | 6 | 6/6 PASS；Host/Consumer 永不 resolve 底层 Promise、pending 集合清空、晚到 no-op |
| R5 S4 UI | 1（`9.2R5:s4`） | 8 | 8/8 PASS；7 个 outcome/生命周期场景 + 健康检查 |
| R5 S5 UI | 1（`9.2R5:s5`） | 9 | 9/9 PASS；关闭重开 4 项 + 隐藏恢复 4 项 + 健康检查 |
| **R5 新增小计** | **4** | **37** | 14+6+8+9=37；单独运行均退出码 0 |
| **最终全量** | **18** | **612** | `/tmp/r5_full_test_final.log`：PASS=18 FAIL=0 UNKNOWN=0 NOT_RUN=0，612/612（575+37） |

其他既有日志：R4 `vue-tsc --noEmit`、`node scripts/check-ui-tokens.mjs`、`pnpm build` 退出码均 0（`/tmp/r4_tsc_final.log`、`/tmp/r4_tokens_final.log`、`/tmp/r4_build_final.log`）；R5 `vue-tsc --noEmit` 退出码 0（`/tmp/r5_tsc_final.log`，空输出）；R5 未重跑 UI Token/build（R5 生产源码零变化，任务书未要求）。本最终验收阶段只读，**未重跑任何测试/构建**。

各套件断言计数（全量日志汇总）：7.1 core 50 / UI 14；7.2 core 83 / UI 29；7.3 core 91 / UI 20；8.2 core 58 / UI 18；8.2R1 core 84 / UI 23；9.2 core 35 / UI 24；9.2R4 core 27 / UI 19；9.2R5 s1 14 / s2 6 / s4 8 / s5 9。合计 18 套件 / 612。

### 4.2 R3 原测试矩阵 #1–#15 覆盖状态

> 映射来自 R4 实施报告 §7/R5 报告；全部为已执行检查的 PASS，不把未执行的手工/真实后端项目混入本表。

| # | 场景 | 实际检查项（摘要） | 结果 |
|---|---|---|---|
| 1 | 静态页面快照 >5s 后下次 World 建议恢复 | R4 core `r4_01_*` + UI `ui_r4_01_static_stale_refresh_recovers_world`（真实等待 stale age≥5000ms、refreshed、revision/capturedAt 更新、world 启动、refreshCalls 1–3 且 550ms 无增长） | **PASS**（自动化无头 Chromium） |
| 2 | 快照有效时不触发刷新 | R4 core `r4_02_provider_fresh_no_refresh_stale_requests` + UI `ui_r4_02_fresh_snapshot_no_refresh` | **PASS** |
| 3 | 并发请求只触发一次刷新 | R4 core `r4_03_concurrent_requests_single_flight`、`r4_03_request_coalesces_existing_event_refresh` | **PASS** |
| 4 | 刷新失败后冷却生效 | R4 core `r4_04_failure_cooldown_effective`（failed(error)、cooldown、2000ms 后可重试、无额外 timer） | **PASS** |
| 5 | 刷新成功后只恢复一次调度 | R4 UI `ui_r4_05_single_resume_no_refresh_storm`（`rafWhilePending>=1`、单次消费、无刷新风暴） | **PASS** |
| 6 | 页面隐藏期间不刷新 | R4 core `r4_s1_*visibility*` + UI `ui_r4_06_hidden_gate_*`、`ui_s3_hidden_gate_*` | **PASS** |
| 7 | 桌宠关闭后不刷新 | R4 core `r4_t07_pet_disabled_teardown_rejects_refresh` + UI `ui_r4_07_pet_close_gate_*`、`ui_s3_pet_close_gate_*` | **PASS** |
| 8 | 路由切换旧请求不复活 | R4 core `r4_10_route_change_cancels_old_request_and_new_epoch` + UI `ui_r4_10_route_switch_old_request_no_revive` | **PASS** |
| 9 | 双开关/权限关闭清理 | R4 core + UI `ui_r4_09_*` 等几何/移动关闭场景 | **PASS** |
| 10 | Host 替换/立即销毁旧请求 | R4 core `r4_s2_host_dispose_immediately_settles_pending_proxy_tickets`、`r4_11_host_replace_old_request_cannot_wake_new_instance`；R5 S2/S5 加强 | **PASS** |
| 11 | Provider/Consumer 替换隔离 | R4 core `r4_s5_consumer_provider_replaced_old_completion_cancelled`、`r4_11_*`；R5 S5 Provider A→B | **PASS** |
| 12 | 拖动/菜单/交互取消 | R4 UI `ui_r4_13_drag_clears_pending_no_refresh`、`ui_s6_*`、菜单/交互取消检查 | **PASS** |
| 13 | 移动验证失败/取消与 floor 回退 | R4 core/UI + R5 S4 `r5_s4_failed_outcome_no_direct_schedule`、`r5_s4_superseded_completion_ignored` | **PASS** |
| 14 | 静态恢复无风暴/无旧目标复活 | R4 UI `ui_r4_05_*`、`ui_r4_14_*`；R5 S4 delayed/duplicate/lifecycle race | **PASS** |
| 15 | 既有全量回归（floor/动作/拖拽/睡眠/路由等） | 既有 12 套件 529 assertions + R4/R5 全量 612 | **PASS** |

### 4.3 S1–S6 专项覆盖矩阵

| 专项 | 独立测试与结果 | 覆盖说明与未直接覆盖项 |
|---|---|---|
| **S1** | R5 `9.2R5:s1` 14/14 PASS（`r5_s1_flush_success`、`inactive_flush`、`document_hidden_flush`、`no_route_flush`、`mode_change_flush`、`no_window_flush`、`no_document_reject...`、`flush_exception...`、`cancel_refresh_visibility_hidden`、`deactivate_page_event`、`teardown...`、`pause...`、`dispose...`、`stale_timer...`）+ R4 core S1 解 | **PASS（公开可达 14/14）/ UNKNOWN（4 个内部防御/不可达分支）**：`flushInternal` 首行 disposed、字段 `!pageActive \|\| this.hidden` 早退、`options.doc=null` 的 accepted `!doc` 分支、timer generation 精确早退；公开 API 无法在不改私有状态前提下独立触发，已用文档记录原因，不冒充 PASS |
| **S2** | R5 `9.2R5:s2` 6/6 PASS：Host 永不 resolve 底层 Promise dispose 3 项 + Consumer 3 项 | **PASS**。Host/Consumer 分别在底层 Promise 未 resolve 时 dispose 后上层 ticket settle cancelled、completion 恰好 1 次、rejection 0；Set 探针观测 ticket 加入/删除且 `sizeAfter=0`；晚到释放底层 Promise no-op。内部 Set 无公开 size 访问器，用测试期标准 `Set.prototype.add/delete` 探针直接观测，未改生产代码 |
| **S3** | R4 `9.2R4:ui`：`ui_r4_05` + `ui_s3_hidden_gate...`、`ui_s3_pet_close_gate...`、`ui_s3_host_visible_false...`、`ui_s3_unmount...`（全量 19/19 PASS） | **PASS**。主场景断言 `rafWhilePending>=1`（至少一帧，非“多帧次数”直接统计）；四类安全门禁同步清 pending/无目标恢复/no 新 timer/rAF/不绕过 shouldLoop；hostVisible 场景在途 Observer 几何刷新可完成但 PetLayer token 已清空不消费；详细边界见 R4 §8 |
| **S4** | R5 `9.2R5:s4` 8/8 PASS：refreshed/failed/cancelled/superseded/duplicate/delayed/lifecycle-cancel + health | **PASS / UNKNOWN（闭包直接观察限制）**。completion 微任务窗口 timer/rAF=0、Provider take/validate=0、movement 不变；下一帧单次消费且 `requestCount=1`。`scheduleNext`/`startWalk` 为 `<script setup>` 闭包，未直接改写函数对象，采用 timer/rAF spy 窗口、状态快照、Provider spy、pendingOutcome 调试字段作可观察代理；不宣称已直接 spy 函数调用栈 |
| **S5** | R5 `9.2R5:s5` 9/9 PASS：关闭重开 4 项 + 隐藏恢复 4 项 + health；R4 core `r4_10`/`r4_11`/`r4_s2`/`r4_s5` | **PASS**。真实 App/PetLayer + 设置面板开关关闭/重开（Provider A→新 Provider B）与 visibilitychange 隐藏/恢复（同一 Provider A→B），延迟 Promise 实际保持 pending 后按 A 先 B 后释放；A 不影响 B 的 Provider 调用/pending/targetOwner/pos/loop，B 只消费自身 completion。测试通过公共 Provider 注册 seam 制造可控延迟；Host/Observer 真实永不 resolve 与 Host 替换由 S2/R4 core 覆盖 |
| **S6** | R4 `9.2R4:ui` `ui_s6_cancel_world_move_invalidates_pending_before_early_return`（PASS） | **PASS**。`hadWorld=false` 时 pointerdown 触发 `cancelWorldMove('user-drag')`，早退前清 pending/token；源码 `cancelWorldMove` 首行 invalidate 与四类门禁/R5 S1/S5 路径一致 |

### 4.4 UNKNOWN 逐项原因（不得标为 PASS）

1. **S1 `flushInternal` 首行 disposed 早退**：公开 `dispose()` 先 `cancelRefresh()` 取消 timer/结算 flight，timer 回调入口也先检查 disposed/generation；无法在 accepted flight 存在时通过公开接口让首行看到 disposed；dispose 生命周期语义已由 `r5_s1_dispose_cancels_and_rejects_after` 验证。
2. **S1 字段 `!pageActive || this.hidden` 早退**：公开隐藏/释放路径同步 `cancelRefresh`，无法保留 accepted flight 仅触发该防御行；document hidden 出口由 `r5_s1_document_hidden_flush` 覆盖，page 失活由 `r5_s1_deactivate_page_event` 覆盖。
3. **S1 `options.doc=null` 的 accepted flush `!doc` 独立分支**：`doc=null` 时 `activatePage` 因 `!getDoc()` 不建立 pageActive，`requestRefresh` 返回 rejected `inactive`，无法产生 accepted flight；共享 `!doc || !win` 出口由 `win:null` 的 `r5_s1_no_window_flush` 覆盖，no-doc 拒绝门禁由 `r5_s1_no_document_reject_no_accepted_flight` 覆盖。
4. **S1 timer generation 精确早退**：要求保留当前 timer handle 同时递增 observationGeneration；公开 detach/deactivate/hidden/teardown/pause/dispose 均同时 cancelRefresh/清 timer，无公开入口仅 detach；改以旧 timer 回调晚到 no-op 验证旧回调隔离，精确分支 UNKNOWN。
5. **S4 闭包直接 spy 限制**：无法在不改生产代码的前提下直接获得 `scheduleNext`/`startWalk` 函数引用或调用栈；已用任务书允许的可观察行为/测试 seam 代理，函数调用级直接断言未覆盖，详见 §5。
6. **S2 pending Set 访问器限制**：两个 Set 位于闭包，生产无公开 size 访问器；通过标准 `Set.prototype.add/delete` 测试期探针直接观测 `sizeAfter=0`，不将“内部引用访问”冒充公开证据。
7. **S5 测试 seam 限制**：关闭重开/隐藏恢复场景使用公共注册测试 Provider 的可控延迟 Promise 制造真实 pending 晚到；不是完整真实 Observer 在 PetLayer UI 中永不 resolve 的端到端；真实 Host/Observer 永不 resolve 由 S2 core 覆盖，正常 Host 替换由 R4 core 覆盖。

---

## 5. 所有遗留问题与风险

> 状态集合：PASS / FAIL / UNKNOWN / DEFERRED。当前已实现范围内 **无 FAIL**；历史 F-02 已 FIXED/PASS，历史 O-1 已由 R4 修复但缺 R4 后人工浏览器复验。以下按用户指定遗留项逐项列出；**不阻塞当前阶段“有条件归档”不等于可忽略；阻塞“无条件/生产发布”**。

| 遗留项 | 状态 | 风险、证据与影响范围 | 是否阻塞当前阶段归档 |
|---|---|---|---|
| **O-2 页面滚动监听** | **DEFERRED** | R2 已证实 Observer 仅绑定 `layoutRoot`（`.main`）与授权区域祖先链，无 document/window/nested scroll 监听；R3 明确不做；`contentScrollMoved` 仍仅表示 `.main.scrollTop/Left > 0`；真实长内容 `.main` 滚动 C1 未验证（UNKNOWN）；影响滚动导致 `contentArea` 变化时快照不刷新，T2 可能使用旧几何直到其他事件/TTL 过期 | **不阻塞有条件归档**（需人工接受为已知限制）；若要求覆盖 document/window/嵌套滚动或真实长内容 C1，则阻塞该能力验收/无条件归档 |
| **F-01 参数真实标定（5000/4000，及新增 1000/2000 初值）** | **UNKNOWN** | 无真实浏览器/动态布局/性能/内存长跑标定；R4 修复 O-1 后静态页面可恢复，但 `maxSnapshotAge=5000ms`、`suggestionTtl=4000ms`、`1000ms min interval`、`2000ms failure cooldown` 的安全/体验/性能上界仍无实测数据；测试为逻辑/行为边界，不替代标定；风险中，影响 TTL 取消率、到达预算、fallback 频率、长时资源 | **不阻塞有条件归档**（但阻塞无条件验收；需实测或人工明确接受当前阈值决策） |
| **F-03 Host 独立替换边界** | **UNKNOWN** | R4 已增加 Host Proxy 旧票据同步结算/generation 隔离（`r4_11`/`r4_s2`/R5 S2/S5），但 Host 独立销毁/替换而 PetLayer 保持挂载时 Consent UI 订阅/`worldGeometryEnabled`/`worldMoveEnabled` 显示状态迁移仍未解决/未测试；正常 App 卸载顺序安全；低风险边界，影响异常/独立替换生命周期的 UI 状态与旧订阅释放 | **不阻塞有条件归档**（若产品不支持 Host 独立替换，应以文档约束并接受；若需支持则该能力阻塞） |
| **F-04 DEV 诊断事件覆盖** | **DEFERRED** | 当前 `PetLayer.vue:1535-1536` 先写 `lastWorldMoveEvent={type:'invalid',...}`，紧接 `cancelWorldMove` 覆盖为 `{type:'cancel',...}`；仅影响 DEV 诊断事件 `type` 字段，`reason` 保留，取消/移动/floor 功能不受影响；低风险、纯调试信息 | **不阻塞归档**（功能 PASS；建议低优先级修） |
| **F-05 DOM transform 直接断言** | **UNKNOWN** | 既有 UI 测试多数断言 `__petWorldMove` 状态/目标/`.pet[data-state]`，未直接断言 `.pet` DOM transform/像素到达；历史 9.2B-AC 有真实浏览器 DOM 矩形位移证据（无头 Chromium + 隔离真实后端，但为 R4 前基线）；R4/R5 B-lite 自动化 UI 使用 mock `/api/*` 且未做 transform 像素级断言；影响视觉/像素级回归信心，中低风险 | **不阻塞有条件归档**；阻塞“真实像素/视觉验收”及无条件生产验收 |
| **S1 内部防御分支** | **UNKNOWN** | 4 个公开 API 不可达分支见 §4.4；公开可达 14/14 PASS，源码 wrapper/`settled` 守卫确保防御路径不会遗留 waiter；低风险（正常生命周期无法触发/已由取消路径等价覆盖） | **不阻塞有条件归档** |
| **S4 闭包调用直接观察限制** | **UNKNOWN** | R5 S4 通过 timer/rAF spy、状态快照、公共 Provider spy、pendingOutcome 验证 8/8 PASS；`scheduleNext`/`startWalk` 直接调用计数/调用栈未直接观察；低风险（可观察行为覆盖关键不变量） | **不阻塞有条件归档** |
| **人工桌面浏览器、pinch zoom、CSS transform 验收** | **DEFERRED** | 9.2B-AC 为无头 Chromium（真实后端+隔离 DB，R4 前基线），不是人工桌面目视；R4/R5 B-lite 未做人工桌面验收、pinch zoom/visualViewport、CSS transform、高帧率逐帧闪烁检查；中风险，影响真实桌面缩放/变换/视觉稳定性与最终人工签字 | **不阻塞“有条件技术归档”**；**阻塞无条件生产发布/人工验收签字**（需人工明确接受或补验收） |
| **真实后端 E2E、CI、长时间性能测试** | **DEFERRED** | 9.2B-AC 曾使用隔离真实 Go/SQLite 后端做 R4 前基线验收，但 R4/R5 B-lite UI 测试使用 `/api/*` mock，无 B-lite 真实后端 E2E；无 CI workflow 接入；无独立长时性能/内存/刷新频率/电耗基准；中风险，影响生产级发布与持续回归保障 | **不阻塞有条件归档**（需人工接受）；**阻塞生产级发布/CI 门禁**，建议后续补 E2E/长跑/CI |

补充：历史 **F-02** 为 FAIL → 9.2B-R1 修复后 FIXED/PASS；历史 9.2B-AC 真实浏览器 **O-1** 为可复现 FAIL 观察，R4 B-lite 自动化验证通过后主路径修复，但缺 R4 后人工/真实后端复验。本文不把历史 O-1 自动等同为 R4 后人工验收 PASS。

---

## 6. 项目边界核查

| 边界项 | 核对证据（当前源码/报告/测试） | 结论 |
|---|---|---|
| 未重新引入 3D 桌宠 | 无 3D 目录/文件；`frontend/package.json` 与 lock 无 three/babylon/pixi 依赖；旧 `frontend/src/assets/pet/pet.glb` 与 `frontend/src/lib/petEngine.ts` 处于删除状态；`SpriteLoader.ts` 注释明确纯 2D；R4/R5 未触碰 3D 内容 | **PASS** |
| 未引入第二调度器 | Provider/Consumer/Host/Observer 无 `setInterval`/`setTimeout`/rAF 调度器；仅 Observer 复用原有 `scheduleRefresh()` 单一 100ms `refreshTimer`；PetLayer 只有既有 `scheduleNext()` timer 链与既有 `loop()`；R4/R5 测试验证单飞/无额外 timer/无刷新风暴 | **PASS** |
| 未引入第二套 rAF | `PetLayer.vue` `requestAnimationFrame` 仅出现在既有 `startLoop()` 与 `loop()` 底部续约；Observer/Provider/Consumer/Host 无 rAF；全量 S3 门禁测试断言 `rafAfterGate=0`、`rafWhilePending>=1` | **PASS** |
| 未引入全局 MutationObserver | `frontend/src/living-pet`、`frontend/src/components/pet`、`frontend/src/pet2d` 生产代码无 `MutationObserver` 实现；仅既有文档/清单文字提及；既有 8.2 core 测试断言无全局 MutationObserver | **PASS** |
| 未引入周期轮询 | 生产 `living-pet`/PetLayer/Observer/Host/Consumer 无 `setInterval`/周期轮询；Observer 为事件驱动单次 100ms 合并；**边界说明**：`frontend/src/pet2d/lab/LabApp.vue`（`pet2d-lab.html` 独立开发测试页，`vite.config.ts` 仅 `apply:'serve'`，不加入生产路由/构建入口）存在既有 `setInterval(refreshSnapshot,120)`（12/16 创建，早于 9.2B-R4/R5），非 9.2B 新增、未进入生产 App | **PASS（生产路径）；DEV lab 既有轮询仅测试页，非生产/本阶段新增** |
| 未扩大 UI 快照采集范围 | `UIWorldSnapshot` 仍 8 字段、schema v1；Observer 仍只绑定 `.main` 与授权区域祖先链 passive scroll，无 document/window scroll；无新增文本/aria/业务数据/DOM 标记/visualViewport；R4 未改常量 5000/4000；R5 未改生产代码 | **PASS** |
| 未让 AI/Behavior 直接消费几何快照 | 当前 `frontend/src/pet2d/ai`、`frontend/src/living-pet/behavior` 无 `UIWorldSnapshot`/`UIWorldObserver`/`UIWorldGeometryReadPort`/`getSnapshot` 导入或引用；Host 代理只向 PetLayer 输出最小 outcome（无几何/快照元数据）；快照未进入 AI/Behavior/EventBus/日志/持久化/网络 | **PASS** |
| 未经确认的重要操作 | 本轮仅新增本报告；R5 仅改测试/runner/新增报告，生产源码零变化；Git 仍 42 项既有前序条目；未新增依赖；未提交/推送/部署；未启动 R6；未修改 R3/R4/R5 既有报告 | **PASS** |

---

## 7. Git 工作区状态

- 项目路径：`/data/workspace/tmp/workbench`
- 分支 / HEAD：`main` / `43011a0`
- `git status --short`：**42 项**既有前序遗留修改/未跟踪条目（与 R4/R5 审查时一致；本轮新增报告位于未跟踪目录 `frontend/src/pet2d/docs/`，不增加顶层条目）：
  - 既有已跟踪修改（前序阶段，含 9.2B T2/后续尺寸调整等）：`frontend/src/components/pet/PetLayer.vue`、`CHANGELOG.md`、`frontend/src/App.vue`、`frontend/package.json`、`frontend/pnpm-lock.yaml`、`frontend/vite.config.ts`、`internal/server/*`、`docs/*` 等；
  - 既有未跟踪目录/文件：`frontend/src/living-pet/`、`frontend/src/pet2d/`、`frontend/src/platform/`、`frontend/tests/`、`frontend/pet2d-lab.html` 等；
  - R4/R5 新增报告与测试均位于上述未跟踪目录内；本报告 `STAGE9_2B_FINAL_ACCEPTANCE_REPORT.md` 为本次唯一新增文件。
- 未提交、未推送、未部署；无 `__pycache__` 残留（R5 入口设置 `sys.dont_write_bytecode=True` 并已清理）；`frontend/dist` 为 R4 构建产物且被 `.gitignore` 忽略，本阶段未构建未改动生产。
- 生产源码在 R5 与本次最终验收阶段均零变化（R5 报告 §10 已证明；本次只读并仅新增本报告）。

---

## 8. 最终归档建议

1. **建议归档结论：CONDITIONAL PASS / 有条件验收通过（技术归档）**。R3→R4→R5 的实现契约、自动化测试（18 套件 / 612 assertions）、类型检查与 R4 构建门禁支持 9.2B B-lite 主目标完成；可在归档记录中明确列出本报告 §5 的 UNKNOWN/DEFERRED 与人工接受结论后归档。
2. **不作为无条件生产验收通过**：以下项目未关闭前，不建议对外/发布口径宣称“9.2B 无条件验收通过”：
   - F-01 参数真实标定（5000/4000、1000/2000 初值）及真实浏览器性能/体验测量；
   - O-2/长内容页面滚动真实验证及产品是否接受已知限制；
   - 人工桌面浏览器验收、pinch zoom/CSS transform/visualViewport、F-05 像素/视觉断言；
   - R4/R5 之后真实后端 B-lite E2E、CI 接入、长时性能/内存基准。
3. **归档证据保存建议**：当前测试日志与 9.2B-AC 证据位于 `/tmp`（`/tmp/r4_*`、`/tmp/r5_*`、`/tmp/final_9.2R5_*`、`/tmp/pet-acceptance/shots` 等临时路径），长期归档前建议将关键日志/截图清单固定到版本库或受控归档介质，避免临时目录清理导致证据丢失。
4. **归档前人工确认点**：人工签收 §5 残余风险接受清单；确认是否要求 F-01/O-2/人工浏览器/真实后端 E2E 作为归档前置条件；本报告不擅自关闭 UNKNOWN 或进入 R6。

---

## 9. 后续阶段建议（仅建议，不实施）

### 9.1 必须解决的问题（若目标是“无条件生产验收/发布”）

1. **F-01 参数真实标定**：在真实浏览器/动态布局场景测量 5000/4000ms、1000ms 最小启动间隔、2000ms 失败冷却对目标成功率、TTL 取消率、fallback 频率、刷新次数、帧率/长任务/内存的影响；给出阈值决策并记录，必要时调整常量。
2. **O-2 / C1 真实滚动验证与范围决策**：用真实长内容/嵌套滚动容器验证 `.main` 与 document/window 滚动；由产品明确是否只接受 `.main` 现有范围（维持 O-2 为已知限制）或另立设计扩展监听。
3. **R4/R5 后人工桌面浏览器验收**：覆盖 B-lite 静态恢复、真实用户交互、pinch zoom/visualViewport/CSS transform、高帧率视觉检查，并留存证据。
4. **生产级 E2E/CI/性能门禁（若需发布）**：B-lite 真实 Go/SQLite 后端 E2E、接入 CI workflow、独立长时性能/内存测试。

### 9.2 建议解决的问题

1. **F-03**：明确“Host 必须在 PetLayer 卸载后销毁”的约束，或增加 Host 独立替换通知/Consent 重订阅并补测试；在约束未明确前避免支持 Host 独立替换。
2. **F-04**：低优先级修复 DEV `lastWorldMoveEvent` 的 `invalid` 被 `cancel` 覆盖问题，或保留现状并在文档标注仅调试字段；补一条 DEV 诊断字段断言。
3. **S4 直接观察与 S1 内部防御分支**：若后续希望进一步降低测试边界风险，评估在不暴露生产内部可变状态前提下增加可关闭/仅测试的观测点或保持源码结构+可观察代理；不得为测试污染生产 API。
4. **证据归档与回归复跑**：将 `/tmp` 关键日志/验收证据归档；对 R4/R5 之外后续改动重新执行全量测试/tsc/UI Token/build。

### 9.3 可以延期的问题

1. O-2 扩展监听（若人工接受 `.main` 范围限制）。
2. 细微视觉闪烁 O-3 的高帧率逐帧分析、像素级覆盖增强。
3. 更丰富 DEV 诊断事件/调试面板（不影响功能）。
4. 非阻塞的测试工具整理与长时监控看板。

### 9.4 暂不应该做的架构扩展

1. 不恢复 3D 桌宠（无 three/WebGL/GLB，无 3D 目录；继续 2D）。
2. 不引入第二调度器、第二套 rAF、周期 timer/轮询、全局 MutationObserver。
3. 不扩大 UI 快照采集字段/文本/aria/业务数据/visualViewport/DOM 标记；不让 AI/Behavior/Pet2D 直接消费几何快照。
4. 不将 Provider/Consumer/Host 变成位置控制者；不引入通用命令总线/多消费者位置控制框架；保持 PetLayer 唯一调度/位置/交互权。
5. 不未经实测调整 5000/4000/1000/2000 参数；不未经人工批准开启 R6/后续阶段或修改既有 R3/R4/R5 报告。

---

**验收审查完成；仅新增本报告，未修改其他文件；停止并等待人工审核与归档决策。**
