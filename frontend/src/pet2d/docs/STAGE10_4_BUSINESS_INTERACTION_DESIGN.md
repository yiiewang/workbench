# Stage 10.4：Workbench 业务互动最小切片设计

## 1. 目标与边界

本设计把 Stage 10.4 限制为“业务提醒频率治理 + 已有安全信号消费”，目标是在不读取业务内容的前提下，对已经获准进入 PetEventBus 的白名单事件给出低显露表达。

本轮明确不做：新增 CustomEvent 白名单、扩展 `BusinessActionKey`、读取 `detail`、读取标题/正文/ID/路径/aria、扩大 UIWorld 快照、新增 AI 意图、新增 Action Gateway/命令总线、新增 timer/rAF/第三套调度循环，以及重要业务操作确认。

现有事实基线：

- `BusinessBridge` 只监听 `workbench:ai-open` 与 `aijobs:changed`，并且 detail 非 `null/undefined` 一律丢弃。
- 业务动作白名单只有 `job.run`（`POST /api/jobs/:id/run`），事件载荷只含白名单 actionKey、匿名 requestId、status/duration/errorCategory 等标量枚举。
- `PET_BEHAVIOR_ACTIONS` 仍只有 `look`；行为建议只能由 `PetLayer.scheduleNext()` 拉取。
- 五个 FeatureFlag 默认全部关闭；损坏数据回退全关。

## 2. 隐私评审矩阵

| 事件 | 来源与允许字段 | 禁止字段 | 为什么需要 | 允许表达 | 频率预算 | 失败模式 |
|---|---|---|---|---|---|---|
| `business:ui-signal(ai-panel-opened)` | `workbench:ai-open` 无 detail；映射为 signalKey + timestamp | detail、会话 ID、提问文本、文件路径、路由参数 | 用户主动打开 AI 面板时可给一次轻微关注表达 | 单个 `look` 建议 | 与 user-returned 共用全局 20s、look 60s、10 分钟 3 次、pending 单槽 | 信号非法/开关关闭/路由不合格/reducedMotion/host busy 时无建议 |
| `business:ui-signal(ai-jobs-changed)` | `aijobs:changed` 无 detail；映射为 signalKey + timestamp | job ID、配置、标题、正文、错误文本 | 仅维护上下文，不直接产生可见行为 | 无直接可见表达 | 不产生 proposal | detail 非空或读取异常一律丢弃 |
| `business:action-started/succeeded/failed(job.run)` | `apiCall` 注入白名单句柄；actionKey、匿名 requestId、status/duration/errorCategory、timestamp | URL 原值、query、headers、请求/响应正文、错误对象、错误文本 | 让桌宠知道“有一个已批准动作完成”，不给业务细节 | 成功完成可映射为低频 `look` 提案；started 与 failed 只更新上下文 | 新增独立业务提醒开关；沿用全局冷却与频率预算，额外独立冷却避免连续任务刷屏 | 非白名单路由、观察者未注册、开关关闭、状态非法、终态重复均不会产生行为 |

每个新增信号都必须满足：只传固定枚举和时间戳；不复制未知字段；不读取自由文本；不写入业务状态；用户可通过“业务提醒”开关一键静音。默认关闭，关闭时 observer/listener 保持零注册或仅保留路由订阅由现有生命周期管理。

## 3. 设计决策

1. 新增第六个 FeatureFlag：`businessReminders`，默认 false，独立于既有 `businessEvents`，用于业务结果提醒的一键静音。
2. `businessEvents` 仍控制基础业务桥接与 UI 信号；`businessReminders` 只控制 `job.run` 成功终态是否生成可见建议。
3. `ai-panel-opened` 继续按 10.2/7.3 的既有来源授权走 `businessEvents`，不额外要求 `businessReminders`。
4. 业务动作三态仍进入固定上下文；只有 `business:action-succeeded` 且 actionKey 为 `job.run` 时，在 `businessReminders=true` 下生成 `look` 候选。
5. 频率治理不新增定时器，复用 `PetBehaviorPolicy` 的 pending、全局冷却、同动作冷却、look 冷却、10 分钟窗口计数，并为业务提醒增加独立冷却字段。
6. 动作词表不变：`PET_BEHAVIOR_ACTIONS = ['look']`；AI 白名单不变；所有提案仍经宿主门禁与 `PetLayer.scheduleNext()` 单一调度器消费。
7. 持久化版本保持 `1`，因为读取逻辑对缺失字段按 false 回退；测试必须覆盖旧 v1 数据缺 `businessReminders` 时保持关闭。

## 4. 数据流

```mermaid
flowchart LR
  A[ai-open / jobs-changed / job.run] --> B[BusinessBridge 白名单过滤]
  B --> C[PetEventBus 安全标量载荷]
  C --> D[PetBehaviorCoordinator 归一化 + 来源授权]
  D --> E{businessReminders?}
  E -- yes --> F[单槽 pending look]
  E -- no --> G[仅更新上下文/丢弃]
  F --> H[PetLayer.scheduleNext 宿主门禁]
  H --> I[look 动作]
```

## 5. 安全与生命周期

- 关闭任一来源开关后，对应订阅不再处理事件；pending 按来源清除，不延迟补发。
- Runtime paused/destroyed/路由不合格/reducedMotion/host busy/dragging/menu open 时不消费建议。
- 事件归一化只提取白名单字段；额外字段不会被复制进上下文、建议或诊断。
- 所有监听器注册和注销保持幂等；不新增 observer、timer、rAF 或循环。
- `businessReminders` 关闭不会改变现有业务 API 调用结果，只消除可见提醒。

## 6. 验证计划

- 核心测试：FeatureFlag 默认/旧数据/损坏数据；业务提醒开关门禁；job 成功候选；job started/failed 无候选；detail 非空事件丢弃；频率上限；AI 白名单不变；无新 timer/rAF。
- UI 测试：六个开关有 UI、默认关闭、键盘可达；业务提醒开关改变 flag；关闭后无业务提醒事件产生。
- 全量回归：pet 测试 runner、`vue-tsc --noEmit`、`check-ui-tokens.mjs`、`vite build`、`git diff --check`。

## 7. 回滚

关闭 `businessReminders` 即可停止新增表达；代码回滚时恢复五个 key 的 FeatureFlags 与 10.2/7.3 行为白名单即可。本设计不触碰数据库、服务、部署或生产配置。
