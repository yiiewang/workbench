# 第六阶段第三步报告：真实 AI 接入（POST /api/pet/think + HttpPetAIProvider）

> 日期：2026-12-16
> 状态：代码、自动化测试与构建检查已完成，等待 ChatGPT 审核；未提交 Git、未推送、未部署、未进入阶段 7。
>
> **验收结论摘要**：代码实现、安全校验、超时统一、服务端限流、审计/数据库/记忆隔离、真实外部模型在线冒烟与全部自动化检查均达到本阶段验收标准（详见 §10；最终验收补充结果详见 §11）。最终验收阶段已使用 `.env` 中已配置的真实 AI 网关完成一次隔离全栈在线冒烟并通过；未输出/记录任何 API Key，未使用生产数据库或生产用户数据。

## 1. 修改文件清单

### 新增

| 文件 | 说明 |
|---|---|
| `internal/server/aipet.go` | `POST /api/pet/think` handler：严格输入校验（≤4KB、未知字段拒绝、字段类型/枚举/范围）、复用 `config.AI.Chat` 网关与 `aiChatCompletionWith`、固定系统提示词、严格输出 JSON schema 校验、白名单/禁用动作校验、4s 上游超时、明确错误码、错误不泄露上游内容/密钥/上下文；最终验收补充增加用户级内存限流与 `reasoning_effort:none`（推理模型兼容，详见 §11）。 |
| `internal/server/aipet_test.go` | 后端 Go 测试（正常、认证、非法输入、超大请求体、非法 AI 输出、全部禁止动作、超时、网关未配置/上游错误不泄漏、严格 JSON schema、HTTP 审计排除、SQLite 写入隔离）。 |
| `frontend/src/pet2d/ai/HttpPetAIProvider.ts` | 前端真实 HTTP Provider：使用 `authFetch` 调用 `/api/pet/think`，解包 `{code,data:{intent}}` 并返回原始 `intent` 给 `PetAIController` 二次严格校验；不接触 API Key；失败/未登录/超时抛错交给控制器回退本地规则。 |
| `frontend/src/pet2d/docs/STAGE6_REAL_AI_REPORT.md` | 本报告。 |

### 修改

| 文件 | 修改内容 |
|---|---|
| `internal/server/routes.go` | 在现有 `registerAIAPIRoutes` 中新增 1 条鉴权路由：`api.Post("/pet/think", auth, s.handlePetThink)`；使用现有 `auth` 中间件。未改动任何现有路由。 |
| `internal/server/audit.go` | `shouldAuditHTTP` 的跳过列表增加 `/api/pet/think`（V2.1 ADR-02）；避免 HTTP 中间件写入 `audit_logs`。其他路由审计策略完全不变。 |
| `internal/server/codes.go` | 新增桌宠接口专用错误码：`CodeAIUpstreamError = 50201`、`CodeAIInvalidOutput = 50202`、`CodeAIUpstreamTimeout = 50401` 及对应错误消息；复用现有 `CodeInvalidJSON=40001`、`CodeInvalidParam=40002`、`CodeAINotConfigured=50301`。 |
| `frontend/src/components/pet/PetLayer.vue` | 仅替换 Provider 导入与默认 Provider：从 DEV Mock/生产 Unavailable 改为 `new HttpPetAIProvider()`；保留 DEV `window.__petAI` 测试注入能力与所有既有布局/物理/状态/白名单/执行门卫逻辑。未重写 PetLayer。 |
| `frontend/src/pet2d/ai/PetAIProvider.ts` | 更新文件头注释为已实现 `/api/pet/think` 与各 Provider 角色说明；保留 `PetAIProvider` 接口与 `UnavailablePetAIProvider` 实现。 |

### 确认未修改

- `Pet2D.vue`、`pet2d/core/*`、`frontend/src/pet2d/assets/calico-cat/*`、角色配置 `manifest.json`、`PetLocalRules.ts`、`PetIntent.ts`、`PetIntentExecutor.ts`、`MockPetAIProvider.ts`、`PetAIController.ts` 均未修改。
- 未新增外部依赖（`package.json` / `pnpm-lock.yaml` 未改）；未引入 3D/Three.js/GLB；未修改 SQLite schema/migrations；未修改现有 `/api/ai/chat`、`AiChat.vue`、`useAIChat.ts`、`aiTools`、`ai_runs`/`memories`/`email` 等业务模块；未创建阶段 7+ 模块；未提交 Git/推送/部署。

## 2. 后端接口设计和认证方式

### 接口

- 路由：`POST /api/pet/think`
- 注册位置：`internal/server/routes.go` `registerAIAPIRoutes`，挂载现有 `auth := AuthMiddleware(s.tokenSecret, s.db.ResolveUserOrgIdentity)`。
- 认证：复用现有 Bearer token + `X-Org-Id` 组织上下文；未登录/无效 token 返回 HTTP 401（`CodeMissingToken=40102` / `CodeInvalidToken=40103`）。
- 请求体硬上限：`petThinkMaxBodyBytes = 4 << 10`（4096 字节）；使用 `io.LimitReader(body, 4097)`，超过返回 HTTP 413（`code=40002`，`request body too large`）；不写入/不解析超限内容。
- 严格解码：`json.Decoder.DisallowUnknownFields()`；要求顶层仅 `context` / `personality`；拒绝尾随额外数据、缺失字段、`null`、非法类型、未知嵌套字段。
- 独立输入字段校验（`validatePetThinkRequest`）：
  - `context.version === 1`；`character/state/environment/interaction` 必须齐全；
  - `character.id/label/personalityId`、`personality.id/name/summary` 非空、长度上限、禁止控制字符；
  - `state.behavior` 限于现有 `PetState` 集合；`state.mood` 限于 5 种现有 mood；`state.emotion` 限于 6 种情绪；`zone`、`timeOfDay` 枚举；
  - `idleBucket` 0–99，`countBucket` 0–20；布尔环境字段必须显式存在；
  - `personality.traits` 四项必须存在且为有限数 0–1。
- 不接收客户端自由文本 system prompt / messages / tools / 坐标 / HTML / 脚本；服务端只使用固定 `petThinkSystemPrompt` + 由已校验字段重新序列化的只读上下文/性格 JSON。
- 响应信封沿用 `internal/server/response.go`：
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
- 错误码：

| 场景 | HTTP | code | msg |
|---|---|---|---|
| 请求体/JSON 非法 | 400 | 40001 | invalid request JSON |
| 请求字段非法 | 400 | 40002 | invalid pet think request |
| 请求体超 4KB | 413 | 40002 | request body too large |
| 网关未配置 | 503 | 50301 | AI service not configured |
| 上游失败/连接失败 | 502 | 50201 | AI upstream error |
| 上游输出非法 JSON/schema/禁止动作/截断 | 502 | 50202 | AI invalid response |
| 上游超时（默认 4s，前后端统一） | 504 | 50401 | AI upstream timeout |

- 异常响应/日志安全：不把上游错误原文（可能含响应片段或密钥）、API Key、请求上下文、模型输出、`reason` 写入响应或日志；`slog.Warn` 仅记录固定阶段标签（`stage=upstream/output`）；不写入任何指标存储，不落数据库。
- 超时：`petThinkDefaultUpstreamTimeout = 4 * time.Second`，`petThinkUpstreamTimeout = petThinkDefaultUpstreamTimeout`（包级变量仅允许测试用短超时覆盖；生产 4s；前端 `PetAIController.requestTimeoutMs=4000` 与 `HttpPetAIProvider` 自身兜底超时同为 4s，详见 §11.1）。

## 3. AI 网关复用情况

- 复用现有 `config.AI.Chat.DefaultGateway()`（读取 `config.yaml` / 环境变量注入的后端网关配置，API Key 仅存在后端，不下发前端）。
- 复用现有非流式汇总调用封装 `aiChatCompletionWith` → `aiChatCompletionStream` → `aiChatRound`（`internal/server/aijob_agent.go`，内部以 OpenAI 兼容 SSE 请求上游并汇总文本）。
- 未调用 `/api/ai/chat`、`handleAIChat`、`prepareAIChat`、`openAIChatStream`、任何 Agent 工具循环或现有会话/run 逻辑。
- 上游请求仅包含：
  - `messages`: 两条固定消息（`system` 固定行为决策器提示词、`user` 校验后的只读桌宠上下文/性格 JSON）；
  - `max_tokens: 200`、`temperature: 0.4`、`_thinking: false`（由 helper 消费并删除，不转发给上游）、`reasoning_effort: "none"`（复用项目已有字段显式关闭推理模型思考，确保真实模型在 4 秒内返回最终 JSON；详见 §11.3）；
  - helper 自动补充 `model`、`stream: true`、`stream_options`。
- **未启用**：`tools` / `tool_choice` / `response_format` / RAG / 长期记忆 / 记忆抽取 / `ai_runs` / `ai_sessions` / `ai_session_messages` / `audit_logs` / `memories` / `mail_logs` / `notify_log` / `inbox_messages`。
- 后端测试断言：即使 `config.AI.Chat.Tools = true`，上游 payload 也没有 `tools`、`tool_choice`、`response_format`、`chat_template_kwargs`、`_thinking`、`memory`、`rag`；测试通过真实 `httptest` 本地 OpenAI 兼容 SSE 上游验证（未调用外部付费模型）。

## 4. 前端 Provider 接入方式

- 新增 `frontend/src/pet2d/ai/HttpPetAIProvider.ts`：
  - `implements PetAIProvider`，`id = 'http'`，`think(request)` 使用项目 `authFetch` 向 `/api/pet/think` 发送 `POST`：
    - body：`JSON.stringify({ context: request.context, personality: request.personality })`；
    - headers：`Content-Type: application/json`，由 `authFetch` 自动合并 `Authorization: Bearer <token>` 与 `X-Org-Id`；
    - 透传 `request.signal`（支持控制器超时/取消/隐藏页面立即中止）。
  - 解包统一信封 `{code:0,msg:'ok',data:{intent}}`，返回原始 `data.intent`，由现有 `PetAIController.handleProviderResult` + `parseAndValidatePetIntent` 做二次严格校验（白名单/字段/长度/时长/优先级/可中断性）。
  - 网络失败、HTTP 非 2xx、`code != 0`、无效 JSON/信封时抛出 Error（错误消息只含 HTTP 状态/业务码，不含响应体/上下文/密钥）；控制器捕获后记录失败/退避并继续本地规则，不产生未处理 Promise、不触发登录页硬跳转（未使用会 401 重定向的 `apiCall`）。
  - 不接触 API Key、不直接访问上游模型、不操作 DOM/坐标/物理状态。
- `frontend/src/components/pet/PetLayer.vue`：默认 Provider 改为 `new HttpPetAIProvider()`（开发与生产均走独立后端接口；DEV 仍保留 `window.__petAI.setProvider` 供 Mock 测试注入）。`aiEnabled` 默认仍为 `false`，设置/旧数据兼容逻辑完全不变。
- 保留：
  - `MockPetAIProvider.ts` 未删除、未修改；
  - `UnavailablePetAIProvider`（`PetAIProvider.ts`）保留导出与实现；
  - `PetLocalRules.ts` 本地规则与 `PetLayer.scheduleNext()` 唯一调度/本地兜底不变；
  - `PetAIController` 的 3–5 分钟常规周期、60s 最小间隔、3s debounce、4s 超时、单请求锁、2min 缓存、5min 显眼冷却、30/60/120/300s 退避、上下文失效/清理/暂停/销毁机制全部不变；
  - `PetIntentExecutor` + PetLayer 最终权限/状态门卫不变（拖动/一次性/菜单/隐藏/关闭漫游/reducedMotion/睡眠/非 idle 一律拒绝）。

## 5. 安全校验和动作白名单

- 前端白名单（未修改 `PetIntent.ts`）：`idle / look / walk / run / sit / groom / stretch / paw / jump`。
- 后端白名单（独立硬编码 `petThinkAllowedActions`）：同上 9 项。
- 后端明确禁止（`petThinkForbiddenActions`）：`sleep / drag / thrown / touch / puff / pounce`；未知动作同样拒绝。
- 后端严格输出 JSON schema（`parsePetThinkIntent`）：
  - 模型正文必须为单个 JSON 对象，拒绝 Markdown 代码围栏、前后说明文字/尾随数据；
  - 必需且仅允许 5 个字段：`action`、`reason`、`priority`、`duration`、`interruptible`；缺失、`null`、未知字段拒绝；
  - `reason` 去空白后非空、≤120 字符、禁止控制字符（仅后端诊断用，不写日志/指标，不由后端渲染 HTML）；
  - `priority` 仅 `low/normal/high`；
  - `duration` 必须为 400–10000 之间的整数（拒绝字符串/小数/越界）；
  - `interruptible` 必须为布尔值；
  - `finish_reason === "length"`、上游返回 `tool_calls`、空正文、正文超过 2048 字符均判定非法输出（HTTP 502，`CodeAIInvalidOutput=50202`）。
- 前端二次校验不变：`PetAIController` 对 Provider 返回对象再次执行 `parseAndValidatePetIntent`；即使后端被 mock/bypass 返回 `sleep` 等禁止动作，前端仍拒绝且不进入执行器（专项测试已覆盖）。
- 最终执行安全：AI 永不直接修改 DOM、坐标、物理或触发动作；仍由 `PetAIExecutor`/`PetLayer.canExecutePetIntent/executePetIntent` 做最终门卫。睡眠仍只能由本地无操作超时触发。
- 请求/响应隔离：客户端不能传入 system/messages/tools/坐标；API Key 仅后端持有；错误响应不含上游原文/密钥/上下文；成功响应仅返回校验后的 intent。

## 6. 审计、数据库和记忆隔离验证

### 实现层面

- `internal/server/audit.go` `shouldAuditHTTP` 将 `/api/pet/think` 加入排除列表（与 `/api/ai/chat` 等一致），`auditHTTPMiddleware` 不读取该请求体、不调用 `writeHTTPAudit`、不写 `audit_logs`；其他路径审计行为不变。
- `handlePetThink` 只访问：请求体、`s.cfg.AI.Chat.DefaultGateway()`、`aiChatCompletionWith`；没有调用任何 DB 写入/`CreateAIRun`/`AuditLog`/记忆/聊天/邮件/通知 API。
- 现有全局 `loggingMiddleware` 仍按全站既有行为写本地访问日志文件（仅时间/IP/User-Agent 截断/路径/状态码；无请求体/响应体/上下文/API Key），不写 SQLite、不写 `audit_logs`；未为该接口新增任何指标落库。
- 未新增 SQLite 表/迁移/字段；`pet_memories` 表不存在（测试断言 `sqlite_master` 中不存在 `pet_memories` 表）。
- 现有 AI 对话 `/api/ai/chat` 的工具/审批/RAG/记忆/run/审计逻辑未改动。

### 后端测试验证（`internal/server/aipet_test.go`）

- 每个接口测试在请求前后直接只读打开 SQLite 统计行数：`audit_logs`、`ai_runs`、`ai_sessions`、`ai_session_messages`、`memories`、`mail_logs`、`notify_log`、`inbox_messages` 行数完全不变。
- 显式断言 `ListAuditLogs`、`ListAIRuns`、`ListAISessions`、`CountMemories` 均为 0。
- 覆盖成功、未认证、非法请求、超大请求体、非法 AI 输出、网关未配置、上游 500、超时等所有路径，均断言 DB 行数无变化；错误响应不包含 API Key / 上游响应原文 / 模型原文。

## 7. 测试命令及实际结果

> 所有结果均为本次实际执行输出；未执行的测试不标记为通过。

### 7.1 后端 Go 测试（实际通过）

命令（项目 Makefile 要求 `sqlite_fts5` 构建标签）：

```bash
cd /data/workspace/tmp/workbench
go test -tags sqlite_fts5 ./internal/server \
  -run 'TestPetThink|TestParsePetThink|TestShouldAuditHTTPExcludesPetThink' -count=1 -v
```

实际结果：

- `GO_TEST_EXIT=0`
- `PASS`
- `ok github.com/yiiewang/workbench/internal/server 6.364s`
- 共 13 个顶层测试函数、64 条 `--- PASS`（含子测试），覆盖：
  - `TestPetThinkSuccessAndIsolation`：正常请求、统一信封、intent 字段、上游 payload 无 tools/RAG/记忆/思考注入、固定 system/user、`max_tokens=200`、API Key 不泄漏、DB/审计/会话/记忆全隔离、无 `pet_memories` 表。
  - `TestPetThinkUnauthenticated`：无 token / 无效 token 均 401、未调用上游、无 DB 写入。
  - `TestPetThinkInvalidInputRequests`：16 个子用例（非法 JSON、空 body、缺 context/personality、未知顶级/嵌套字段、坏 version、空 character id、非法 emotion/zone/behavior、idleBucket 越界、缺 roam、trait 越界、缺 traits、大于 4KB 请求体 413）。
  - `TestPetThinkInvalidAIOutput`：17 个子用例（非法 JSON、非对象、`sleep/drag/thrown/touch/puff/pounce` 全部禁止动作、未知动作、缺字段、未知字段、duration 越界/小数/字符串、非法 priority、空 reason、`finish=length` 截断）。
  - `TestParsePetThinkIntentStrictSchema`：9 个白名单动作全部接受；6 个禁止动作拒绝；空输出/代码围栏/尾随文本/缺字段/null/额外字段/时长边界(399,10001,2000.5)/非法 priority/空或超长 reason/非布尔 interruptible/超 2048 字符/超长全部拒绝；合法边界 400、10000 接受。
  - `TestPetThinkGatewayNotConfiguredAndUpstreamError`：未配置网关 503/50301；上游 500 返回 502/50201，响应不泄漏上游响应原文与 API Key；DB 不变。
  - `TestPetThinkTimeout`：120ms 测试超时覆盖，上游挂起，返回 504/50401，耗时符合预期，DB 不变。
  - `TestShouldAuditHTTPExcludesPetThink`：`POST /api/pet/think` 不审计，`/api/ai/chat` 保持不审计，`POST /api/tasks/1` 仍审计。
  - `TestPetThinkNoSQLiteWriteTransaction`：成功路径后 DB 行数不变且审计/ai_runs/会话/记忆查询为空。
  - 最终验收补充新增：`TestPetThinkDefaultTimeoutIsFourSeconds`、`TestPetThinkRateLimiterUnit`、`TestPetThinkRateLimitNormalRequests`、`TestPetThinkRateLimitHighFrequencyConcurrentAndPerUser`（详见 §11）。
- 额外回归：现有 `/api/ai/chat` 基础测试 `TestHandleAIChat_SingleRound` 在最终代码上单独运行：
  `go test -tags sqlite_fts5 ./internal/server -run 'TestHandleAIChat_SingleRound' -count=1`
  结果：`ok github.com/yiiewang/workbench/internal/server 0.193s`。

### 7.2 前端真实 Provider 专项测试（实际通过）

方式：Vite dev (`127.0.0.1:4020`) + Headless Chrome CDP 浏览器环境，动态导入真实 `HttpPetAIProvider` + `PetAIController` + `PetIntentExecutor` + `PetLocalRules`，使用 mock `window.fetch` 模拟 `/api/pet/think` 响应/错误/延迟/中断。

命令：

```bash
python3 /tmp/run_http_provider_test.py 9499 http://127.0.0.1:4020
```

实际结果：

- `HTTP_PROVIDER ok= True total= 33 failed= 0`（最终代码重跑；最终验收补充新增 4 项：统一 4s 断言、Provider 自身超时兜底、超时释放锁/退避阻止重试、Provider 先超时记录失败退避）
- `ERRS [] EXCS []`（无 console error、无 JS exception）
- 覆盖：
  - 保留 `MockPetAIProvider`、`UnavailablePetAIProvider`；`HttpPetAIProvider` 构造/id/think 接口；
  - 真实 Provider 正常返回并通过 `PetAIController` + `PetIntentExecutor` 执行：请求 URL `/api/pet/think`、POST、`Authorization: Bearer ...`、`X-Org-Id: 1`、`Content-Type: application/json`；body 仅为 `{context, personality}` 且无 token/文件/聊天/工具/signal 等敏感/额外字段；intent 被消费且只执行一次；
  - 网络错误：计数、退避、无 intent、本地规则仍可用；退避期间阻止提前 HTTP 请求；退避后重试成功并清零失败；
  - 超时：控制器 `requestTimeoutMs` 触发 AbortSignal，Provider 中断、`timeouts >= 1`、失败退避、无 intent；
  - HTTP 503、非 JSON、缺少 intent 信封、业务 code 非 0、401 未登录：全部自动回退本地规则，无未处理异常、不重定向；
  - 后端/Provider 返回禁止动作 `sleep`：前端 `invalidResponses >= 1`、不执行；返回缺字段非法对象同样拒绝；
  - 真实 Provider 下：单请求锁（3 次并发 tick 仅 1 次请求、inFlightPeak=1）、同上下文 2 分钟缓存跳过请求、交互 debounce、最小请求间隔节流阻止过早请求、窗口过后成功发起、失败退避；
  - 缺 token 请求不带 Authorization，401 自动回退且页面不跳转；
  - 最终验收补充：`DEFAULT_PET_AI_CONFIG.requestTimeoutMs === 4000` 且 `DEFAULT_HTTP_PET_AI_TIMEOUT_MS === 4000`；控制器超时后 `inFlight=false`、退避阻止立即重试、无重复请求；`HttpPetAIProvider` 独立调用在自身超时（测试短超时注入 40ms）下抛 `TimeoutError`、外部 signal 未被错误标记取消；Provider 先于控制器超时时控制器记录 networkErrors/failures/backoff 并释放锁，继续本地规则。

### 7.3 前端默认真实 Provider UI 集成测试（实际通过）

方式：Vite dev + Headless Chrome（`/tmp/test_pet2d_s6_real_ui.py`），页面加载真实 `PetLayer`，不注入 Mock Provider，mock 网络层 `/api/pet/think`。

命令：

```bash
python3 /tmp/test_pet2d_s6_real_ui.py
```

实际结果：

- `DONE ok= True total= 7 failed= []`
- `ERRS [] EXCS []`
- 覆盖：
  - 默认 Provider 确实调用 `/api/pet/think`（证明 `PetLayer` 已切换为 `HttpPetAIProvider`）；
  - 请求头包含 `Authorization`/`X-Org-Id`/Content-Type，body 仅 513 字节且只有 `context`/`personality`，无敏感字段/凭据；
  - 真实 HTTP intent `look` 通过 `PetLayer` 安全门卫执行成功（观察到 `stretch → look`，`executed=1`，`networkErrors=0`）；
  - 网络失败时 `networkErrors=1`、`executed=0`，桌宠继续本地 `stretch/idle` 行为，无未处理 rejection/异常/Console Error。

### 7.4 既有 Mock 测试重跑（未删除、未修改，实际通过）

- Mock 纯逻辑测试 `/tmp/pet_ai_pure_test.js`（Vite 浏览器动态导入）：
  - `MOCK_PURE ok= True total= 55 failed= []`
  - `ERRS [] EXCS []`
- 既有 Mock AI UI 集成测试 `/tmp/test_pet2d_s6_ai_ui.py`（Vite + Chrome，通过 `window.__petAI.setProvider(new MockPetAIProvider(...))` 注入）：
  - `DONE ok= True checks= 31 failed= []`
  - 含 `no_console_errors []`、`no_js_exceptions []`
  - 覆盖既有 Mock 场景（默认关闭、Mock 执行、关闭取消 in-flight、拖动/菜单/一次性点击保护、页面隐藏、路由切换清理、网络错误本地兜底、禁止 sleep 拒绝）。

### 7.5 原有 65 项桌宠回归（实际通过）

方式：Vite dev + Chrome 运行 `/tmp/test_pet2d_s6_formal.py`（当前代码上重跑，AI 开关默认关闭）。

实际结果：

- `DONE ok= True checks= 65 failed= []`
- `RECORD console {"errors": [], "warnings": [], "exceptions": []}`
- `no_console_errors []`、`no_js_exceptions []`
- 旧设置迁移输出包含 `aiEnabled: false`，启用/漫游/静音/角色及所有既有物理/交互/设置/菜单测试无退化。

## 8. 构建结果

实际执行（`frontend/` 目录）：

| 检查 | 命令 | 结果 |
|---|---|---|
| UI Token 门禁 | `node scripts/check-ui-tokens.mjs` | 通过（exit 0）：`UI 设计系统门禁通过：无硬编码颜色、无业务侧 Element Plus 直引、无 legacy 控件类` |
| TypeScript 类型检查 | `./node_modules/.bin/vue-tsc --noEmit` | 通过（exit 0，无输出错误） |
| 生产构建 | `pnpm build` | 通过（exit 0）；`✓ built in 14.40s` |
| 生产 dist 资源检查 | `find dist -iname '*.webp' ...` | 仅 11 张 `calico-cat` WebP（idle/look/walk/run/sit/sleep/stretch/groom/jump/paw/drag） |
| 禁止文件检查 | 查找 `.glb` / `pet2d-lab.html` / `usagi` / `trump` / `character-design` / `sprite-pet` | 0 个 |
| 生产隔离检索 | `grep -l` dist/assets/*.js | `__petAI`:0，`MockPetAIProvider`:0，`mock network error`:0，`UnavailablePetAIProvider`:0，`pet2d-lab`:0，`pet2d-local`:0，`GLTFLoader`:0，`three.module`:0；`/api/pet/think`:1，`pet AI request timeout`:1，`pet AI request failed`:1，`calico-cat`:1（确认真实 Provider 已进入生产包，Mock/DEV hook 已剥离；类名被压缩故 `HttpPetAIProvider` 字符串为 0 属预期） |

## 9. 未解决问题与最终验收更新

> 最终验收补充（§11）已解决在线冒烟与服务端限流缺口；以下为更新后状态：

1. **真实外部模型在线冒烟（已解决，见 §11.3）**：`.env` 中 `AI_API_KEY`、`AI_BASE_URL`、`AI_MODEL` 已配置；最终验收已通过隔离临时后端 + 真实前端完成真实模型 `/api/pet/think` 冒烟并通过（HTTP 200，约 1058ms，返回合法 `look` intent 并被前端执行）。过程中发现环境模型为推理模型，默认会先输出 reasoning_content 并耗尽 `max_tokens`；已在桌宠专用 payload 增加项目已有 `reasoning_effort: "none"` 关闭思考，未修改 `.env`/正式配置。API Key 全程未输出/未写入报告或日志。
2. **模型严格 JSON 依赖提示词**：后端仍执行严格 JSON Schema 校验，拒绝 Markdown 代码围栏/额外文本；若模型偶尔输出围栏或思考文本，会返回 502/50202，前端自动回退本地规则（不崩溃）。最终验收真实冒烟使用 `reasoning_effort: "none"` 返回严格 JSON；其他网关若不支持该参数需评审。
3. **服务端限流（已解决，见 §11.2）**：已新增仅限 `/api/pet/think` 的用户级内存限流（10 次/60 秒/用户，无 SQLite、无敏感内容），通过单元/正常/并发高频/跨用户隔离测试；不影响其他 AI 接口。限制为单进程内存计数，多实例部署不共享计数（本项目当前为单实例）。
4. **既有全局访问日志**：`loggingMiddleware` 仍按全站现有机制向本地访问日志文件写路径/状态码/截断 UA/IP，不含请求/响应正文；SQLite/`audit_logs` 写入已排除；最终冒烟临时库前后审计/ai_runs/会话/记忆行数无变化，`pet_memories` 表不存在。
5. **前端自动化脚本位置**：浏览器测试脚本位于 `/tmp/`（CDP + Vite，未引入新测试依赖/未提交到仓库）；Go 测试 `internal/server/aipet_test.go` 已随代码新增。后续如评审要求可固化到 CI。
6. **8001 运行服务（已由用户重建并重启，路由与认证冒烟已验证）**：用户已于 2026-12-16 16:16 重建并重启 8001 后端（`build/workbench` 时间 16:16）；只读探测确认二进制包含 `/api/pet/think`、用户级限流与 `reasoning_effort` 修复标记。未认证 `POST /api/pet/think` 返回 HTTP 401 / `code=40102`（不再是旧二进制的 404）；使用用户提供的测试 token 完成一次真实认证冒烟：HTTP 200、约 1139ms、`code=0`、返回合法 `look` intent（Schema/白名单校验通过），响应未包含 token，且仅使用静态桌宠上下文、未使用生产业务数据。临时冒烟脚本与 token 未保存到仓库或报告。

## 10. 是否达到真实 AI 接入验收标准

- **已达到（代码/自动化/安全/超时统一/服务端限流/在线冒烟/构建层面）**：
  - 后端独立 `POST /api/pet/think` 使用现有鉴权和网关，4KB 限制、严格输入/输出 schema、白名单/禁用动作、**4s 统一超时**、明确错误码、API Key 不暴露、无工具/RAG/记忆/聊天/`ai_runs`/`audit_logs`/SQLite 写入均实现并通过测试；
  - 前端 `HttpPetAIProvider` 使用 `authFetch` 接入真实接口，并具备自身 4s 超时兜底；`PetAIController` 默认 4s 超时；保留 Mock/Unavailable/本地规则，AI 默认关闭；真实 Provider 正常返回、网络失败、超时（控制器与 Provider 双重路径）、非法响应、禁止动作、本地回退、单请求锁、节流、缓存、退避全部通过专项测试；默认 Provider UI 路径验证通过；
  - 服务端用户级内存限流已实现并通过并发/高频/正常/跨用户隔离测试；
  - 真实外部模型在线冒烟通过（§11.3，HTTP 200，约 1058ms，Schema/白名单/前端执行全部验证通过；未使用生产用户数据、未输出凭据）；
  - 既有 Mock 纯逻辑 55、Mock UI 31、原有 65 项回归、桌宠真实 Provider 专项 33、真实 Provider UI 7 全部通过；UI Token、`vue-tsc`、`pnpm build` 与生产隔离检查通过；
  - 审计/数据库/记忆隔离在测试与在线冒烟中通过 SQLite 前后行数断言确认。
- **仍需注意（非阻塞）**：单进程内存限流不跨实例共享；`.env` 中真实推理模型需依赖 `reasoning_effort:"none"` 关闭思考，其他网关兼容性需评审；8001 已由用户重建并重启，未认证 `/api/pet/think` 返回 401/40102，且使用用户提供的测试 token 的认证冒烟返回 HTTP 200/`look` intent（约 1139ms，Schema/白名单通过）。


---

## 11. 最终验收补充（超时统一 / 服务端限流 / 真实外部模型在线冒烟）

> 日期：2026-12-16（本补充在第六阶段第三步基础上完成；未重写 PetLayer/Pet2D、未修改 SQLite schema、未修改 `/api/ai/chat`、未进入阶段 7、未提交 Git/推送/部署、未修改 `.env` 或提交密钥。）

### 11.1 超时统一结果（目标：4 秒）

| 层 | 实现/位置 | 默认超时 | 超时行为与锁释放 |
|---|---|---|---|
| 前端控制器 | `frontend/src/pet2d/ai/PetAIController.ts`：`DEFAULT_PET_AI_CONFIG.requestTimeoutMs = 4_000` | **4000ms**（原有已为 4s，本次检查确认未改动该默认值） | 定时器触发后先 `settleRequest(request)` 释放 `inFlight` 锁，再 `abort.abort()` 取消请求并 `recordFailure('timeout')` 设置退避；不执行结果、缓存置空，下一次自主行为由本地规则接管；同一时刻仍只有单请求。 |
| 前端 HTTP Provider | `frontend/src/pet2d/ai/HttpPetAIProvider.ts`：`DEFAULT_HTTP_PET_AI_TIMEOUT_MS = 4_000`；构造参数 `timeoutMs` 默认取该常量（仅测试可注入短超时） | **4000ms** | Provider 自身创建内部 `AbortController` + `setTimeout` 兜底，同时监听/透传外部 `request.signal`；外部取消（控制器/页面隐藏/交互/卸载）抛 `AbortError`，Provider 自身超时抛 `TimeoutError`（非 `AbortError`，避免控制器误按普通取消跳过失败退避）；`finally` 清理定时器与外部 signal 监听器；任何路径都不会无限等待。 |
| Go 后端 | `internal/server/aipet.go`：`petThinkDefaultUpstreamTimeout = 4 * time.Second`；`petThinkUpstreamTimeout` 默认等于该常量；handler 用 `context.WithTimeout(ctx.Request().Context(), petThinkUpstreamTimeout)` 调上游 | **4000ms** | 上游超时返回 HTTP 504 / `CodeAIUpstreamTimeout=50401`，不返回伪造成功；不写 DB/审计/指标存储；不产生重试/并发请求；前端收到 504 后由 Provider 抛错 → 控制器退避 + 本地规则。 |

统一与验证要点：

- 前端控制器原默认 `4_000ms` 已满足目标，保留不变；本次为 `HttpPetAIProvider` 补齐独立 4s 兜底（此前只依赖控制器 signal，单独调用可能无限等待），并将 Go 后端默认从 5s 改为 4s。
- 超时释放与防重测试：
  - 后端 `TestPetThinkDefaultTimeoutIsFourSeconds` 断言默认正好 4s；`TestPetThinkTimeout` 用 120ms 测试覆盖验证上游挂起时返回 504/50401 且 DB 不变；
  - 前端专项新增/断言：`DEFAULT_PET_AI_CONFIG.requestTimeoutMs === 4000`、`DEFAULT_HTTP_PET_AI_TIMEOUT_MS === 4000`；控制器超时后 `inFlight=false`、立即再调用被退避阻止且无重复 HTTP 请求；Provider 独立调用在测试短超时（40ms）下于约 40ms 抛 `TimeoutError`、外部信号未被误取消；Provider 自身超时先于控制器时控制器记录 `networkErrors/failures/backoff` 并释放锁、返回 null 走本地规则。
- 并发安全：前端继续由 `PetAIController` 单请求锁/最小间隔/缓存约束，Provider 不创建额外请求/重试；后端每次请求独立 `context.WithTimeout` 并在返回/取消时 `defer cancel()`。

### 11.2 服务端限流检查和实现情况

**检查现有设施：**

- 仓库已有唯一限流设施是 `internal/db/rate_limits.go` 的 `RateLimitCheck/RateLimitRecord/RateLimitClear`，底层依赖 SQLite `rate_limits` 表；当前仅被 `internal/server/middleware.go` 的 `loginFailureCount/recordLoginFailure` 用于登录失败计数（`server.go` `handleLogin` 第 265–284 行附近）。
- 它不适用于本任务：① 要求“限流不得依赖 SQLite 持久化”；② 语义为登录失败计数而非正常请求配额。项目未发现其他通用内存限流器。
- 因此按“如果没有适用机制，增加最小范围的用户级限流”实现**仅针对 `/api/pet/think` 的最小内存限流**，未引入复杂基础设施/新依赖/新表/新 SQLite 访问。

**实现：**

- 新增 `internal/server/aipet_ratelimit.go`：
  - 用户级固定窗口：**每个已认证用户每 60 秒最多 10 次** `/api/pet/think` 请求（`petThinkRateLimitMax=10`、`petThinkRateLimitWindow=time.Minute`）；
  - 零值可用 `petThinkRateLimiter`（`sync.Mutex` + `map[int64]petThinkRateWindow`）；只保存 userID、count、resetAt；`allow(userID, now)` 并发安全；窗口过期重置；map 超过 256 项时清理过期条目；
  - 不写 SQLite、不写 `audit_logs`、不写日志、不保存任何上下文/响应/`reason`/API Key 等敏感内容。
- `internal/server/server.go`：`Server` 增加一个字段 `petThinkLimiter petThinkRateLimiter`（零值可用，构造无需额外初始化；每个 Server（含测试实例）独立计数）。
- `internal/server/aipet.go` `handlePetThink` 在鉴权后最先执行限流检查（在读取请求体/网关校验/调用上游之前），被拒绝返回 HTTP 429 / `CodeTooManyRequests=42901` / `too many pet AI requests, try later`；不调用上游、不泄露敏感内容。
- 不影响其他 AI 接口：仅 `/api/pet/think` 调用该 limiter；未修改 `/api/ai/chat` 或其他业务路由。
- 现有测试适配：`TestPetThinkInvalidInputRequests` / `TestPetThinkInvalidAIOutput` 的多子用例使用独立测试用户，避免 10 次限流干扰非法输入/输出断言；独立新增限流专项测试。

**新增测试与实际结果（均通过）：**

- `TestPetThinkRateLimiterUnit`：零值 limiter 前 10 次允许、第 11 次拒绝；不同 userID 独立配额；窗口到期前仍拒绝、窗口到期后允许。
- `TestPetThinkRateLimitNormalRequests`：同一用户连续 3 次正常请求均 200/code 0、上游调用 3 次、DB 行数不变。
- `TestPetThinkRateLimitHighFrequencyConcurrentAndPerUser`：
  - 同一用户 16 个并发请求（并发屏障同时发起）：恰好 10 个 HTTP 200（code 0）、6 个 HTTP 429（code 42901）；上游只被调用 10 次（被限流请求在调用上游前被拦截）；429 响应不包含敏感内容；DB 行数不变；
  - 另一用户 `bob` 在 alice 限流期间发起正常请求仍返回 200，上游累计 11 次；DB 行数不变。

### 11.3 真实外部模型在线冒烟结果

**环境检查：**

- 项目根 `.env` 存在；其中 `AI_API_KEY`、`AI_BASE_URL`、`AI_MODEL` 均已配置非空值（按安全要求仅检查存在性/格式，不输出/不记录值，未修改 `.env`）。
- 冒烟执行时 8001 服务仍是较早构建的旧二进制（探测 `POST /api/pet/think` 返回 404；之后用户已重建并重启 8001，详见 §9/§11.6），且生产数据不应被冒烟使用；本次冒烟未使用/修改 8001 生产数据，而是使用同一 `.env` 安全配置启动**隔离临时后端**：
  - 二进制由最终代码构建：`CGO_ENABLED=1 go build -tags sqlite_fts5 -o /tmp/workbench-s6final ./cmd/workbench`；
  - 启动时仅覆盖 `PORT=8010`、`DB_PATH=/tmp/pet_smoke/smoke.db`、`STATIC_DIR=/tmp/pet_smoke/static`、`LOG_DIR=/tmp/pet_smoke/logs`、`SCHEDULE_ENABLED=false`、`EMAIL_ENABLED=false`、`TOKEN_EXPIRY_DAYS=1`；AI 网关凭据全部来自 `.env`；
  - 使用 `.env` 中 `ADMIN_SETUP_TOKEN` 通过 `/api/set-password` 在临时库创建随机测试管理员（临时邮箱/密码），未使用任何生产用户或生产 DB；临时 token 只写权限 600 的临时文件且全程不输出；冒烟完成后已删除 `/tmp/pet_smoke` 临时目录、token、Chrome profile 与临时进程。
- `GET /api/ai/status`（带临时测试 token）返回 `code=0, enabled=true, gatewayCount=2`，确认复用现有 AI 网关配置。

**首次真实请求诊断（如实记录）：**

- 首次使用 `max_tokens=200 + _thinking:false` 发起真实 `/api/pet/think`：上游模型实际为推理模型，默认先生成 `reasoning_content`，消耗 200 个 completion tokens 后 `finish_reason=length`、最终 `content` 为空；后端按严格 schema 正确返回 HTTP 502 / `CodeAIInvalidOutput=50202`（前端安全回退本地规则，无异常，无 DB 写入）。
- 诊断确认当前网关支持项目已有的 `reasoning_effort` 参数：加入 `"reasoning_effort": "none"` 可关闭思考（约 1s 返回合法 JSON）；该参数只加在 `/api/pet/think` 的上游 payload，不修改 `.env`/全局配置/其他 AI 接口。

**最终真实在线冒烟（单次真实 `/api/pet/think` 请求，全栈）：**

- 方式：真实前端 `PetLayer`（默认 `HttpPetAIProvider`）→ Vite dev（端口 4021，代理到临时后端 8010）→ 真实后端 `POST /api/pet/think` → `.env` 配置的真实外部模型；前端 UI 自动化仅 mock 其他业务 API，未 mock `/api/pet/think`；未使用生产数据；未打印/记录 API Key。
- 认证检查：无 token 调用 `/api/pet/think` 返回 HTTP 401，未触发模型调用。
- 真实请求/响应结果：
  - 请求：`POST /api/pet/think`，带真实临时测试 token 与组织头；请求体仅 `context`/`personality`（513 字节，无敏感字段/API Key）；Vite 代理成功到达临时后端；
  - 响应：HTTP **200**，约 **1058ms**，统一信封 `code=0, msg="ok"`；`data.intent` 字段严格 5 项并通过白名单/schema 校验：`action="look"`、`priority="normal"`、`duration=2400`、`interruptible=true`、`reason` 长度 20（非空 ≤120）；
  - 前端执行：`PetAIController` 统计 `requests=1, validResponses=1, invalidResponses=0, timeouts=0, networkErrors=0, executed=1, failures=0, inFlightPeak=1`，`lastAction="look"`；`PetLayer` 观察到状态序列 `idle → stretch → look`，确认真实模型返回的合法意图经现有安全门卫执行；无 Console Error / JS Exception / unhandled rejection；
  - DB/审计/记忆隔离：临时 SQLite 调用前后行数完全一致（`audit_logs=1` 为本地测试用户初始化所留，`ai_runs=0`、`ai_sessions=0`、`ai_session_messages=0`、`memories=0`、`mail_logs=0`、`notify_log=0`、`inbox_messages=0`，`pet_memories` 表不存在）；本次 `/api/pet/think` 未新增任何业务审计/运行/会话/记忆记录；
  - 凭据安全：API Key 未出现在请求响应/报告/测试结果/输出中；临时 token/目录已清理。
- 冒烟自动化结果：`LIVE_SMOKE ok= True total= 6 failed= []`（`live_call_performed_once`、`live_request_authenticated_and_contract`、`live_model_response_schema_and_whitelist`、`frontend_validated_and_executed_live_intent`、`live_ui_no_js_errors_or_console_errors`、`live_db_audit_memory_unchanged`）。
- **重启后的 8001 后端补充认证冒烟（2026-12-16 用户提供测试 token 后执行）**：仅发送静态桌宠 `context/personality`（651 字节，无生产业务数据）到 `POST http://127.0.0.1:8001/api/pet/think`；结果 HTTP **200**、约 **1139ms**、信封 `code=0, msg="ok"`；`intent.schema` 严格 5 字段通过、白名单动作 `action="look"`（`priority="normal"`、`duration=2400`、`interruptible=true`、`reason` 长度 22）；响应体不包含 token；临时脚本执行后已删除，token 未写入报告或仓库。

**需要配置的环境变量名称（如换环境部署）：**

- 必需：`AI_API_KEY`、`AI_BASE_URL`、`AI_MODEL`（当前环境均已配置；若缺失，本接口会明确返回 503/50301，前端回退本地规则，不会编造成功结果）。
- 隔离首次初始化可选：`ADMIN_SETUP_TOKEN`（本次仅用于临时库创建测试用户；不写入报告/不提交）。
- 未修改 `.env`，未提交任何密钥；当前环境已完成真实在线冒烟，无缺失环境阻塞项。

### 11.4 新增或修改文件清单（最终验收补充）

| 文件 | 类型 | 修改内容 |
|---|---|---|
| `internal/server/aipet.go` | 修改 | 上游默认超时 5s → **4s**（`petThinkDefaultUpstreamTimeout`）；新增 `reasoning_effort: "none"` 解决真实推理模型耗尽 max_tokens/超过 4s；handler 入口接入用户级内存限流；保留原有严格输入/输出校验、无 DB/审计/工具/RAG/记忆与错误脱敏。 |
| `internal/server/aipet_ratelimit.go` | **新增** | 最小用户级内存固定窗口限流器（10 次/60 秒/用户；零值可用、并发安全、无 SQLite/日志/敏感内容）。 |
| `internal/server/server.go` | 修改 | `Server` 增加 `petThinkLimiter petThinkRateLimiter` 字段（零值可用）。 |
| `internal/server/aipet_test.go` | 修改 | 新增 4 秒默认超时断言、`reasoning_effort="none"` 断言；非法输入/输出多子用例使用独立测试用户以隔离限流；新增限流单元测试、正常请求限流测试、16 并发高频+限流/上游隔离+跨用户配额测试。 |
| `frontend/src/pet2d/ai/HttpPetAIProvider.ts` | 修改 | 新增 `DEFAULT_HTTP_PET_AI_TIMEOUT_MS=4000` 与 Provider 自身 4s 兜底超时（内部 AbortController + 定时器 + 外部 signal 转发/清理）；区分外部取消 `AbortError` 与自身超时 `TimeoutError`；默认 4s 与控制器/后端统一。 |
| `frontend/src/pet2d/docs/STAGE6_REAL_AI_REPORT.md` | 修改 | 更新旧超时/测试数据/在线冒烟状态，新增本 §11 最终验收补充。 |
| `PetAIController.ts`、`PetLayer.vue`、`Pet2D.vue`、`PetIntent.ts`、`PetIntentExecutor.ts`、`PetLocalRules.ts` | 未修改 | `PetAIController` 默认超时原已为 4s；本次未重写 PetLayer/Pet2D、未改动前端执行门卫/本地规则/角色素材。 |
| SQLite schema/migrations、`/api/ai/chat`、`.env`、`frontend/package*.json` | 未修改 | 未改数据库结构、现有 AI 对话接口、正式环境配置或依赖。 |

### 11.5 全量回归结果（最终代码实际执行）

| 检查项 | 实际结果 |
|---|---|
| Go 后端桌宠接口/限流/超时测试（`go test -tags sqlite_fts5 ./internal/server -run 'TestPetThink\|TestParsePetThink\|TestShouldAuditHTTPExcludesPetThink' -count=1 -v`） | **通过**：exit 0；13 个顶层测试函数、64 条 `--- PASS`（含子测试）；`ok github.com/yiiewang/workbench/internal/server 6.364s` |
| Go 现有 AI 对话回归（`TestHandleAIChat_SingleRound`） | **通过**：`ok 0.193s` |
| 前端真实 Provider 专项测试（Vite + Chrome CDP，更新脚本 33 项） | **通过**：`HTTP_PROVIDER ok= True total= 33 failed= 0`；`ERRS [] EXCS []` |
| 前端默认真实 Provider UI 集成测试 | **通过**：`DONE ok= True total= 7 failed= []`；`ERRS [] EXCS []` |
| Mock 纯逻辑测试 55 项 | **通过**：`MOCK_PURE ok= True total= 55 failed= []`；`ERRS [] EXCS []` |
| Mock UI 测试 31 项 | **通过**：`DONE ok= True checks= 31 failed= []`；含 `no_console_errors []`、`no_js_exceptions []` |
| 原有桌宠回归 65 项 | **通过**：`DONE ok= True checks= 65 failed= []`；`RECORD console {"errors": [], "warnings": [], "exceptions": []}` |
| 真实外部模型在线冒烟 | **通过**：`LIVE_SMOKE ok= True total= 6 failed= []`；HTTP 200，约 1058ms，动作 `look`，前端执行成功，DB/审计/记忆不变 |
| UI Token 检查（`node scripts/check-ui-tokens.mjs`） | **通过**：exit 0；`UI 设计系统门禁通过：无硬编码颜色、无业务侧 Element Plus 直引、无 legacy 控件类` |
| `vue-tsc --noEmit` | **通过**：exit 0 |
| `pnpm build` | **通过**：exit 0；`✓ built in 14.40s` |
| 生产构建隔离检查 | **通过**：dist 仅 11 张 `calico-cat` WebP；禁止/第三方/3D/测试页/`.local` 命中 0；`__petAI`:0、`MockPetAIProvider`:0、`mock network error`:0、`UnavailablePetAIProvider`:0、`pet2d-lab`:0、`pet2d-local`:0、`GLTFLoader`:0、`three.module`:0；`/api/pet/think`:1、`pet AI request timeout`:1、`pet AI request failed`:1 |

### 11.6 尚未解决的问题（最终）

1. **8001 运行服务已由用户重启（路由与认证冒烟已验证）**：用户于 2026-12-16 16:16 重新构建并重启 8001 后端；只读检查确认 `build/workbench` 包含最终桌宠接口/限流/`reasoning_effort` 修复标记，未认证 `POST /api/pet/think` 返回 HTTP 401 / `code=40102`（新路由已生效）。用户提供测试 token 后，对 8001 执行了一次静态桌宠上下文的真实认证 `/api/pet/think` 冒烟：HTTP 200、约 1139ms、返回合法白名单 `look` intent（Schema/白名单通过），响应不含 token；未使用生产业务数据，token 未保存到仓库或报告。
2. **推理模型依赖 `reasoning_effort: "none"`**：当前 `.env` 配置的模型为推理模型，若省略该参数会先思考并占满 `max_tokens`/超过 4s；当前网关已验证支持 `none` 并在约 1.06s 返回合法 JSON。若未来更换的网关不支持该字段或忽略它，可能返回 502/504 并回退本地规则，需要重新评审网关兼容性。严格 JSON 校验仍拒绝 Markdown 围栏/额外文本。
3. **内存限流为单进程计数**：10 次/60 秒/用户为本次选取的最小默认值；不跨进程/多实例共享，重启清零；当前单实例部署满足要求，若未来多实例部署需网关/共享存储限流（不依赖 SQLite 的约束下另行评审）。
4. **前端浏览器测试脚本仍位于 `/tmp`**：沿用上一阶段 CDP 脚本，不新增测试依赖；Go 测试已在仓库 `internal/server/aipet_test.go`。后续可固化到 CI。
5. **现有全局访问日志**：仅写路径/状态码/截断 UA/IP 的本地访问日志仍由全站既有 `loggingMiddleware` 生成（不含请求/响应正文/上下文/API Key）；`audit_logs`/SQLite 隔离已验证为零新增。
6. **无其他阻塞项**：前端 AI 开关继续默认关闭；未引入 3D/外部新依赖/阶段 7 模块；未修改 SQLite schema、`/api/ai/chat`、`.env`；未提交 Git/推送/部署。

---

**已停止，等待 ChatGPT 审核；未进入阶段 7，未提交 Git、未推送、未部署。**
