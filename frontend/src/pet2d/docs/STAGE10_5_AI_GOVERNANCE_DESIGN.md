# Stage 10.5：AI 建议治理与动作意图校验设计

## 1. 目标和边界

本阶段在不改变单一调度器、不扩大 AI 白名单、不读取 UIWorldSnapshot、不引入 Action Gateway/命令总线/新执行框架的前提下，补齐 AI 建议级治理：重复抑制、拒绝冷却、越权/禁止动作拒绝、超时/失败/代际隔离可观测性。

不做：重要业务操作确认；坐标字段进入 PetIntent/PetContext；AI 控制位置、物理或 DOM；新增 timer/rAF/第三套循环；扩大 `PET_AI_ALLOWED_ACTIONS`；把本地自然行为动作直接提升为 AI 意图。

## 2. 当前事实

- `PetAIController` 已有 60s 最小请求间隔、3s 交互防抖、4s 超时、单飞锁、contextVersion 代际隔离、失败退避、2 分钟缓存与 5 分钟显眼动作冷却。
- `parseAndValidatePetIntent()` 已拒绝未知字段、坐标、越权动作、禁止动作与非法 schema。
- `PetIntentExecutor` 已做二次白名单校验，再由 `PetLayer` 的 host gate 决定能否执行。
- 缺口在建议级“重复抑制”和“用户/宿主拒绝后的针对性冷却”，以及这些行为的可观测性与专门测试。

## 3. 设计决策

1. 保留 `PET_AI_ALLOWED_ACTIONS` 9 个动作和 `PET_AI_FORBIDDEN_ACTIONS`；`sleep/drag/thrown/touch` 继续禁止自动占用。
2. 在 `PetIntentExecutor` 增加纯函数 `rejectPetIntent(intent, reason)` 与 `getPetIntentRejectionCooldownMs(reason)`，只表达策略，不执行动作、不持久化。
3. 在 `PetAIController` 增加 `rejectionCooldowns: Map<action, until>`：当同一动作被 `blocked_by_host` 或 `host_rejected` 拒绝时，记录较短的针对性冷却，期间不再消费该动作的 AI 缓存建议，也不把同动作作为重复建议发起请求。
4. 拒绝冷却只作用于 AI 建议；本地行为仍按既有 `behaviorPolicy`、单一调度器与预算处理，避免 AI 拒绝错误阻断用户主动动作。
5. 重复抑制使用既有 `lastAction`、缓存 key、cacheTtl 和显眼动作预算，不新增队列。无效或禁止响应仍计入 `invalidResponses` 与失败退避。
6. DEV 诊断只暴露计数和枚举动作，不暴露 reason 文本、坐标、DOM、业务数据或网络正文。
7. `notifyIntentExecuted()` 保留执行成功路径；新增 `notifyIntentRejected()` 作为 PetLayer 拒绝后的显式反馈，避免执行器猜测拒绝原因。

## 4. 数据流

```mermaid
flowchart LR
  A[scheduleNext] --> B[PetAIController]
  B --> C{cache/reject cooldown?}
  C -- allowed --> D[PetIntentExecutor]
  D --> E{host gate}
  E -- executed --> F[notifyIntentExecuted]
  E -- rejected --> G[notifyIntentRejected]
  G --> H[action cooldown + DEV counters]
```

## 5. 安全与生命周期

- 所有 Provider 返回仍先经过 schema 校验，再经 Executor 二次白名单校验，最终仍由 PetLayer host gate 执行。
- 请求取消、交互、路由变化、隐藏页面、角色切换、禁用和 dispose 都继续增加 contextVersion 并丢弃旧请求/缓存。
- 拒绝冷却不会创建定时器，只在调度窗口按时间戳惰性判断；dispose 清空 Map。
- `sleep` 等禁止动作在 parse 阶段拒绝，不进入执行器，不形成拒绝冷却。

## 6. 验证计划

新增 `10.5:core`：白名单与禁止动作、坐标/未知字段拒绝、单飞与超时、代际隔离、重复抑制、拒绝冷却、dispose 清理。更新 runner 预期。

全量回归：pet 测试 runner、`vue-tsc --noEmit`、`check-ui-tokens.mjs`、`vite build`、`git diff --check`。

## 7. 回滚

关闭 `aiEnabled` 即只保留本地规则；代码回滚时移除拒绝冷却字段和诊断，不改变既有 PetIntent/Provider 边界。
