# 第六阶段第二步报告：独立 AI 行为层（Mock 阶段）

> 状态：**Mock AI 完整行为链路已完成，等待审核；尚未接入真实 AI 服务、未修改 Go 后端、未修改 SQLite、未提交 Git。**
> 日期：2026-12-16 ｜ 适用默认角色：`calico-cat`（三花小猫，不变）

## 1. 新增与修改文件

### 新增（`frontend/src/pet2d/ai/`，纯 TypeScript）

| 文件 | 职责 |
|---|---|
| `PetIntent.ts` | 白名单动作（9 个）、禁用动作（含 `sleep`）、严格 JSON schema 解析/校验、reason/时长/响应大小限制 |
| `PetContext.ts` | 只读宿主快照类型、精简可序列化上下文、缓存键、宿主资格判断；不含用户文件/聊天/身份/精确坐标 |
| `PetPersonality.ts` | 三花小猫性格配置（安静/好奇/亲人）与显眼主动动作集合（`paw`/`jump`）；不改变本地规则概率 |
| `PetLocalRules.ts` | 本地规则兜底，严格复刻原 `scheduleNext()` 概率：`<0.62` 走动、`<0.78` 坐下、`<0.89` 伸懒腰、否则洗脸 |
| `PetIntentExecutor.ts` | AI 意图执行器：白名单二次校验 + 通过窄端口 `PetIntentHostPort` 交给 PetLayer 校验执行，异常不抛出 |
| `PetAIProvider.ts` | Provider 抽象接口 + `UnavailablePetAIProvider`（真实接口接入前生产占位）+ 未来 `POST /api/pet/think` 接口字段约定 |
| `MockPetAIProvider.ts` | Mock 场景：合法动作、非法动作、禁用动作(sleep)、格式错误 JSON、超长内容、超时、网络失败、延迟响应、旧上下文响应（由控制器验证）、自定义响应 |
| `PetAIController.ts` | 决策编排：3–5 分钟常规定时、60s 最小请求间隔、3s 交互 debounce、4s 超时、单请求锁、相同上下文 2 分钟缓存、5 分钟显眼动作冷却、失败退避 30/60/120/300s、上下文失效/隐藏暂停/销毁清理 |

### 修改

- `frontend/src/components/pet/PetLayer.vue`：
  - 设置项新增 `aiEnabled`（默认 `false`，兼容旧 `wb-pet-settings` 数据）；
  - 设置弹窗新增“AI 自主思考”开关；
  - 接入 `PetAIController`、`PetIntentExecutor`、Mock/Unavailable Provider；
  - `scheduleNext()` 作为唯一自主行为调度入口：优先消费已就绪合法 AI 意图，否则走 `PetLocalRules`（原概率不变）；AI 请求异步、不阻塞；AI 关闭/不可用/失败/非法/冷却全部本地兜底；
  - 用户交互事件（pointerdown/拖拽/点击/双击/唤醒/菜单打开/睡眠/漫游关闭/角色切换）同步取消/失效 AI 请求与缓存；
  - 页面隐藏、路由切换、桌宠关闭、组件卸载取消请求/清空超时定时器/释放控制器；
  - 修复原循环中 `look` 在鼠标未悬停时会被立即重置的问题（增加 `!busy` 判断），保证 AI 定时 `look` 能正常保持到动作结束。
- `docs/12-pet-design.md`：补充 AI 行为层架构与控制权约束。
- `frontend/src/pet2d/docs/README.md`：补充 `ai/` 模块与 Mock 阶段说明。
- 本文件：`frontend/src/pet2d/docs/STAGE6_MOCK_REPORT.md`。

### 明确未改动

- 未修改 `Pet2D.vue`、`frontend/src/pet2d/core/*`、`behavior/*`、`interaction/*`、`assets/calico-cat/*`、`config/manifest.json`；
- 未修改 `frontend/src/api/ai.ts`、`useAIChat.ts`、`AiChat.vue` 等现有 AI 对话能力；
- 未修改 Go 后端与 SQLite；未新增外部依赖；未调用真实 AI 服务；未提交/推送 Git；
- `.local/sprite-pet-pets/` 第三方测试素材保持原样，不进入生产构建。

## 2. 模块职责与架构图

```text
PetLayer.vue（唯一位置/物理/交互/语义行为控制者，不重写）
 ├─ scheduleNext()（唯一自主行为调度器，保留原间隔/漫游/睡眠/本地概率）
 │    ├─ 优先：aiController.nextAutonomousIntent(hostSnapshot)
 │    │      └─ 就绪合法意图 → PetIntentExecutor.execute(intent)
 │    │             └─ PetIntentHostPort（PetLayer 实现）再次校验：
 │    │                  拖动/抛掷/一次性 busy/菜单打开/隐藏/关闭漫游/关闭桌宠/睡眠/非 idle → 拒绝
 │    │             └─ 受保护方法：startWalk/safeTarget、playAction(recordActivity=false) 等
 │    └─ 否则：PetLocalRules（原 62/16/11/11 概率 + 动作时长）
 ├─ 用户事件/生命周期 → aiController.notifyInteraction/invalidateContext/suspend/resume/dispose
 └─ 设置/菜单/音效/避让/状态机等既有逻辑保持不变

frontend/src/pet2d/ai/（纯 TS，无 Vue/DOM/Canvas 依赖）
 ├─ PetAIController
 │    ├─ 请求节流：3–5 min 常规、60s 最小间隔、3s 交互 debounce、单请求锁、4s 超时、2min 相同上下文缓存
 │    ├─ 失败退避 30/60/120/300s + 成功重置；失败/禁用/隐藏期间本地规则接管
 │    ├─ 显眼主动动作（paw/jump）5min 冷却；每 5 分钟最多一次
 │    ├─ 上下文版本失效（用户交互/拖动/菜单/睡眠/角色切换/漫游关闭/隐藏/路由）
 │    └─ Provider 抽象（Mock / 未来 HTTP）
 ├─ PetContext（只读快照 → 精简上下文/缓存键/资格判断）
 ├─ PetPersonality（三花小猫性格，仅影响 AI 提示与显眼动作集合）
 ├─ PetLocalRules（本地概率兜底，睡眠仍由本地超时控制）
 ├─ PetIntent（严格 schema + 白名单校验）
 ├─ PetIntentExecutor（白名单二次校验 + 窄端口执行）
 └─ PetAIProvider ← MockPetAIProvider（DEV）/ UnavailablePetAIProvider（当前生产占位）
```

### 安全边界

- AI 仅允许输出：`idle / look / walk / run / sit / groom / stretch / paw / jump`。
- 明确拒绝：`drag / thrown / touch / puff / pounce / sleep`；**睡眠只能由现有本地空闲超时逻辑触发，AI 不得直接触发**。
- AI 输出不包含坐标、移动目标点、DOM、HTML、JavaScript、工具调用、用户文件/聊天/身份信息；`walk/run` 由 PetLayer 本地 `safeTarget()` 选目标点。
- `reason` 仅用于内部诊断与统计，不展示为气泡、不执行 HTML。
- 意图字段固定 5 项 `action/reason/priority/duration/interruptible`；未知字段、缺字段、错误类型、非法优先级、越界时长、超长响应、非法 JSON、超长 reason 全部拒绝；拒绝后回退本地规则。
- `PetLayer` 是最终权限与状态校验者；即使绕过控制器直接调用 `PetIntentExecutor`，仍需通过宿主 `canExecutePetIntent`。

### 默认参数（已按批准决策实现）

| 参数 | 值 |
|---|---|
| AI 开关默认值 | `false`（旧设置无该字段自动为 false） |
| 常规思考周期 | 3–5 分钟（180–300s 随机） |
| 全局最小请求间隔 | 60s |
| 用户交互 debounce | 3s |
| 单次请求超时 | 4s |
| 并发请求 | 最多 1 个（单请求锁） |
| 相同上下文缓存 | 2 分钟（120s） |
| 显眼主动动作冷却 | 5 分钟（`paw`/`jump` 每 5 分钟最多 1 次） |
| 失败退避 | 30s / 60s / 120s / 300s |
| 睡眠控制 | 完全保留现有本地超时逻辑 |

> 说明：AI 开关从关闭切到开启时，按一次配置事件套用 3s debounce 触发首次思考；随后按 3–5 分钟常规周期与用户交互 debounce 工作。

## 3. Mock 测试结果

### 3.1 纯逻辑测试（浏览器动态导入纯 TS 模块，Mock Provider + 真实/可控时钟）

结果：**55/55 通过，0 Unhandled Promise Rejection**。

覆盖：

| 测试项 | 结果 |
|---|---|
| 默认参数（3–5min/60s/3s/4s/120s/300s/退避数组） | 通过 |
| 本地规则概率阈值（0.62 / 0.78 / 0.89、动作集合）与原实现一致 | 通过 |
| 白名单精确 9 动作 / 禁用 6 动作（含 sleep/drag/thrown/touch/puff/pounce） | 通过 |
| 合法意图字符串/对象解析；全部 9 个白名单动作通过 | 通过 |
| 非法动作、非法 JSON、超长内容、缺字段、未知字段、非法 reason/priority/duration/interruptible | 全部拒绝 |
| 上下文无 token/email/password/file/chat/coordinate 等用户敏感字段；上下文键随交互/情绪变化 | 通过 |
| 宿主资格门卫：disabled/隐藏/路由隐藏/漫游关闭/reducedMotion/菜单/拖动/busy/睡眠/walk/drag/thrown | 全部阻断 |
| 合法 Mock 意图进入执行器并执行一次、消费后不重复；相同上下文缓存期内不再请求 | 通过 |
| Mock 非法动作 / sleep / 错误 JSON / 超长响应 → 拒绝且本地兜底 | 通过 |
| Mock 超时（30ms 测试配置）→ 立即释放请求锁、走本地规则、不残留意图 | 通过 |
| Mock 网络失败 → 失败计数+退避、无异常、无未处理拒绝 | 通过 |
| Mock 延迟响应 + 交互取消 / 忽略 abort 的旧上下文迟到响应 | 取消/丢弃，不执行 |
| 单请求锁（并发多次 tick 仅 1 次请求，峰值 1） | 通过 |
| 显眼主动动作冷却（paw 首次可执行，冷却内第二次被抑制，冷却后可执行） | 通过 |
| 失败退避序列 30/60/120/300s（按序阻塞并记录 backoff）与成功重置 | 通过 |
| 关闭 AI 立即取消 in-flight（AbortSignal aborted、锁释放、缓存清空、无后续请求） | 通过 |
| dispose 清理请求/超时/缓存；后续 tick 返回 null | 通过 |
| 执行器窄端口：阻断/拒绝/异常吞掉不抛出 | 通过 |
| 漫游关闭时 controller 不发请求；交互 debounce 3s 精确生效；常规周期 3–5min | 通过 |
| 快速连续交互（8 次）取消在途请求、缓存清空、上下文版本递增、无并发 | 通过 |
| `UnavailablePetAIProvider` → 失败后本地兜底 | 通过 |

### 3.2 UI 集成测试（Vite dev + Headless Chrome + 真实 PetLayer 页面）

结果：**31/31 通过，0 Console Error / 0 JS Exception / 0 未处理 Promise 拒绝**（测试使用 Mock Provider，不调用真实 AI）。

| 场景 | 验证结果 |
|---|---|
| 1. AI 开关默认关闭 + 旧设置兼容 + 开启 Mock 正常执行 | 开关默认 `aria-checked=false`、`aiEnabled=false`；保留原角色/漫游/静音设置；AI 关闭时请求数 0 且本地规则正常动画；开启后 Mock valid `look` 被执行（`lastAction=look`、请求 1 次） |
| 2. 关闭 AI 立即取消请求与定时器 | 延迟 Mock 请求 in-flight 时在设置弹窗关闭开关：立即 `inFlight=false`、`cancelled=1`、缓存/待触发/常规定时清空、不再执行 |
| 3. 拖动期间行为保护 | in-flight 时按下并拖动：`cancelled=1`、状态保持 `drag`、AI 未执行；释放后不产生 AI 动作 |
| 4. 菜单打开 / 一次性动作保护 | 菜单打开跨过 3s debounce：请求数 0、AI 执行 0；点击触发 `paw` 一次性动作期间 AI 未抢占 |
| 5. 页面隐藏取消请求 / 恢复 | 真实切换标签页隐藏：`suspended=true`、请求取消、缓存清空；恢复标签页后 `suspended=false` |
| 6. 路由切换清理 | 请求 in-flight 时登出跳 `/login`：桌宠隐藏，AI 请求取消、缓存清空、控制器暂停 |
| 7. 网络错误不影响桌宠 | `network-error`：记录失败/进入退避、AI 未执行，Pet2D 继续运行本地行为，无异常 |
| 8. 非法动作（sleep）被拒绝 | Mock 返回 `sleep`：`invalidResponses=1`、未执行、页面未进入 sleep |
| 全局 | Console errors = 0，JS exceptions = 0，各场景页面 unhandled rejection = 0 |

### 3.3 原有 65 项回归

切换默认角色后的原有桌宠完整回归（显示/隐藏、位置恢复、漫游/睡眠、点击/双击/悬停、拖动/抛掷/重力/碰撞、菜单/设置、音效/静音、AI 面板避让、窗口缩放、页面隐藏/路由恢复、本地测试角色切换、旧设置迁移、测试页、控制台等）：

**65/65 通过，0 Console Error / 0 JS Exception**。

## 4. 构建结果

- `node scripts/check-ui-tokens.mjs`：通过
- `vue-tsc --noEmit`：通过（0 error）
- `pnpm build`：通过（`✓ built in 14.81s`）
- 生产 `dist/`：仅包含 `calico-cat` 的 11 张 WebP；不包含测试页、`pet2d-local`、`usagi/guga/trump`、3D 资源/代码、本地 AI 调试入口（`__petAI`）与 `.local` 审核预览。

## 5. 已知问题

1. 本阶段仅接入 Mock Provider（DEV）与 Unavailable Provider（生产占位），真实 AI 请求尚未接入；生产开启 AI 开关会安静回退本地规则。
2. 因 AI 请求异步且仅通过既有 `scheduleNext()` 消费就绪意图，AI 意图可能在当前本地动作结束后的下一个调度周期才执行（最长等待一个本地动作+0.8–1.8s 调度间隔）；本地动画始终连续。
3. 未引入 AI 自由生成气泡文本；`reason` 仅内部诊断；AI 不触发睡眠、不生成坐标/工具调用。
4. Mock 场景与 UI 测试脚本目前保存在 `/tmp`（CDP 浏览器脚本），未引入新测试依赖或仓库内测试框架；后续可考虑固化到 CI。
5. `window.__petAI` 仅 `import.meta.env.DEV` 注入用于测试注入 Provider/读取统计，生产构建应剥离（已检查）。
6. `.local/calico-cat-review/` 审核预览与 `.local/sprite-pet-pets/` 第三方测试素材仍仅本地保留，不参与构建。

## 6. 下一步真实 AI 接口接入方案（待审核后实施）

### 6.1 `POST /api/pet/think`

- 路由：挂在现有鉴权分组（`auth` middleware）下，仅当前登录用户可调用；不新增会话、run、审计、记忆或任何 SQLite 表/字段。
- 复用：现有 `config.AI.Chat` 网关（API Key 留在后端）与现有非流式上游封装 `aiChatCompletion` / `aiChatCompletionWith`（内部走流式读取汇总，不启用工具、不经过 `/api/ai/chat` 的 Agent 循环）。
- 请求体（上限约 4 KB）：

```json
{
  "context": {
    "version": 1,
    "character": { "id": "calico-cat", "label": "三花小猫", "personalityId": "calico-cat" },
    "state": { "behavior": "idle", "mood": "neutral", "emotion": "calm", "idleBucket": 0, "zone": "center" },
    "environment": { "timeOfDay": "morning", "pageVisible": true, "roam": true, "reducedMotion": false },
    "interaction": { "lastEvent": "click", "countBucket": 0 }
  },
  "personality": {
    "id": "calico-cat",
    "name": "三花小猫",
    "summary": "安静、好奇、亲近人的 Q 版三花小猫…",
    "traits": { "curiosity": 0.72, "energy": 0.45, "affection": 0.78, "calmness": 0.65 }
  }
}
```

- 后端固定系统提示词（客户端不能传任意 system/tools/messages，避免提示注入与工具注入）：
  - 角色：桌宠行为决策器；只输出一个 JSON 对象；
  - 只能从 `idle/look/walk/run/sit/groom/stretch/paw/jump` 选择 action；禁止 `sleep/drag/thrown/touch/puff/pounce`；
  - 字段仅 `action/reason/priority/duration/interruptible`；`priority` 仅 `low/normal/high`，`duration` 400–10000；
  - 不输出坐标、工具、代码、HTML、文件/聊天/身份信息；
  - 上游调用时指定 `max_tokens`（约 160–200）与短超时（约 5s）；禁用 tools；不读取 RAG；不读取长期记忆；关闭 thinking 或保持轻量（`_thinking:false` 可作为内部覆盖，视网关兼容性决定）；流式读取汇总后只返回最终文本。
- 响应（沿用统一信封）：

```json
{
  "code": 0,
  "msg": "ok",
  "data": {
    "intent": {
      "action": "look",
      "reason": "想安静地观察周围",
      "priority": "normal",
      "duration": 2000,
      "interruptible": true
    }
  }
}
```

- 后端对模型输出做 JSON 提取/严格校验（白名单 + 大小上限 ≤2048 字符）；前端 `HttpPetAIProvider` 仍会再用 `parseAndValidatePetIntent` 二次校验，任何异常走 `PetAIController` 失败退避 + 本地规则，不记录 Console Error/不产生未处理拒绝。
- 错误信封复用现有代码：`50301` AI 未配置/不可用、`400` 请求非法、`502` 上游失败、`504` 上游超时；不写数据库、不写审计、不写记忆、不执行工具、不影响现有 AI 对话接口与设置。
- 允许改动范围（严格最小）：`internal/server/routes.go` 增加 1 条路由；新增 `internal/server/aipet.go`（或 `ai.go` 内新增一个 handler）；现有 `auth` 与错误响应工具复用；不改 SQLite、不改 `/api/ai/chat`、不改其他业务模块。

### 6.2 前端切换步骤

1. 新增 `HttpPetAIProvider` 实现 `PetAIProvider`：`authFetch('/api/pet/think', { method:'POST', headers:{'Content-Type':'application/json'}, body: JSON.stringify({ context, personality }), signal })`，解析 `{code,data}`，返回原始 `intent` 交给 `PetAIController` 校验；不接触 API Key。
2. `PetLayer.vue` Provider 选择改为：开发模式仍允许 Mock（测试注入优先）与真实 HTTP 切换；生产模式使用 `HttpPetAIProvider`（不再使用 Mock）。
3. 使用 Mock fetch / 本地测试网关验证真实链路：正常 JSON、HTTP 503/502/超时、非法 JSON/动作拒绝、超时本地兜底、安全边界与构建隔离；复跑 65 项回归、AI 专项测试、UI Token、`vue-tsc`、`pnpm build`。
4. 若上游网关支持 `response_format: { type: 'json_object' }` 且确认兼容，可在后端请求中启用；否则保持提示词 + 严格校验方案（前端已不依赖结构化输出）。
