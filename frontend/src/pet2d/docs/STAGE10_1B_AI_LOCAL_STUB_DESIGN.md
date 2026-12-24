# 阶段 10.1B：AI Local-Stub 前置调查与实施设计

> 日期：2026-12-22
> 文档类型：只读调查与设计报告（本轮不实施）
> 关联设计：`STAGE10_1A_2_E2E_HARNESS_DESIGN.md`、`STAGE10_1A_2_PHASE0_SERVER_IMPLEMENTATION_REPORT.md`
> 范围：为桌宠真实后端 E2E 规划 AI Local-Stub（仅替代外部 LLM 上游），不修改生产 AI 配置、源码、测试、依赖、CI 或现有 Harness。

## 0. 证据口径与状态约定

- **源码事实**：可由当前仓库源码直接核对（附路径:行号）。
- **源码覆盖（本轮未执行）**：仓库中存在对应测试源码，但本轮只读调查未运行测试；不得据此声称执行 PASS。
- **UNKNOWN**：当前源码/环境无法证明，或尚未实现（例如 Local-Stub 本体、Harness 对 stub 的集成、E2E 验证结果）。
- **设计决策**：本报告提出的目标契约，需人工批准后才能进入实施。

本轮未读取/输出任何真实密钥值；`config.yaml` 中 AI 凭据均以 `${VAR}` 引用（`config.yaml:63-82、90-96`），程序不会自动加载 `.env`（`README.md:55-62、187-190`，`docs/05-operations.md:49-52`），`cmd/workbench/main.go:51-55` 仅按 `-config` 读取显式配置文件。**本地 `.env` 私密内容不作为本报告输入，亦不得进入 Harness/CI。**

---

## 1. 当前架构与调用链

### 1.1 配置层（后端唯一模型来源）

- `config.AIConfig` 包含 `Chat` / `Embedding` / `MCP` / `Code` 四个子段（`internal/config/config.go:196-204`）。
- `ChatGateway` 字段：`id/name/base_url/api_key/model/tools/thinking`（`internal/config/config.go:247-258`）；**`Enabled()` 要求 `api_key` 与 `base_url` 同时非空**（`internal/config/config.go:259-261`）。
- `ChatConfig.DefaultGateway()`：`default` 指定且可用优先，否则取第一个可用网关；无可用返回 false（`internal/config/config.go:294-310`）；`Gateway(id)` 按 id 查找可用网关（`internal/config/config.go:314-324`）。
- `DefaultConfig()` 内置一个占位默认网关 `https://api.openai.com/v1`（`internal/config/config.go:392-396`）；因 `api_key` 为空，默认 `Enabled()==false`。`mergeConfig` 仅在 `src.AI.Chat.Gateways != nil` 时覆盖（`internal/config/config.go:534-536`），临时配置必须显式写 `gateways`（如 `[]` 或 stub 网关），不能依赖未设置字段。
- `EmbeddingConfig.Enabled()` 需要 `base_url` 与 `model` 同时非空（`internal/config/config.go:333-365`）；`MCPServerConfig` 的 URL/Headers 同样可含 `${ENV}` 占位（`internal/config/config.go:237-245`）。
- 配置文本解析前执行 `${VAR}`/`${VAR:-默认}` 环境变量展开（`internal/config/config.go:431-455、658-683`）；展开发生在临时配置文本上，因此 Harness 生成临时配置时不得引入 `${AI_*}` 等真实环境引用。

### 1.2 HTTP 入口与共享调用链

| 入口/调用方 | 位置 | 上游调用方式 | 超时/取消 | 错误映射 |
|---|---|---|---|---|
| 桌宠行为 AI `POST /api/pet/think` | `internal/server/aipet.go:176-248` | `aiChatCompletionWith(ctx, gw, payload)`（`aipet.go:224`） | `ctx.Request().Context()` + 4s（`aipet.go:45-49、202`） | 未配置 503/50301；上游失败 502/50201；超时 504/50401；非法输出 502/50202（`aipet.go:226-245`，`codes.go:38-45`） |
| 通用 AI 对话 `POST /api/ai/chat` | `internal/server/aichat.go:36-260` | `aiClient.Do` 直连 `normalizeAIEndpoint(gw.BaseURL)`（`aichat.go:143-189`） | `runCtx` 30min（`ai.go:44-47`），每轮 `upCtx` 10min（`ai.go:41-42`，`aichat.go:110、140`）；**客户端断开不取消后台 run**（`internal/server/ai.go:1-12`、`internal/server/sse.go:41-52`） | 未配置 503/50301；请求非法 400；上游非 200/连接失败 502 + 错误信封或已开流时 SSE error 事件（`aichat.go:36-63、159-185`） |
| 会话压缩 `POST /api/ai/sessions/{id}/compact` | `internal/server/aicompact.go:71-160` | `aiChatCompletionWith`（`aicompact.go:136-140`） | 90s（`aicompact.go:31-33、136`） | 未配置 503/50301，未知网关 400（`aicompact.go:74、84`） |
| 记忆抽取（对话结束后台） | `internal/server/aimemory_extract.go:77-120` | `aiChatCompletionWith`（`aimemory_extract.go:112`） | `WithoutCancel` + 60s（`aimemory_extract.go:24-25、88-91`） | 失败仅日志，不影响对话（`aimemory_extract.go:92-99`） |
| 邮件正文排版 | `internal/server/email_format.go:31-45` | `aiChatCompletion`（`email_format.go:33`） | 继承调用方 ctx | 返回 error 由 notify 降级 |
| 邮件 AI 建议 | `internal/server/mail_advice.go:103-125` | `aiChatCompletion` 或 `aiChatAgentWith` | 继承调用方 ctx；支持工具轮（`mail_advice.go:109-125`） | 返回 error 由 notify 降级 |
| 定时任务 / 编排 `llm` 步 / Agent 循环 | `internal/server/aijob_agent.go:23-230` | `aiChatRound`（内部强制 `stream=true`） | 继承 pipeline/run ctx；轮次归一化（`ai.go:677-690`） | 未配置/空工具/上游失败返回 error，由任务记录失败 |
| RAG `/embeddings` | `internal/rag/embedding.go:26-130` | 独立 `http.Client{Timeout:60s}` POST `.../embeddings`（`embedding.go:46-48、78-117`） | 60s；ctx 可取消 | 解码/条数/维度不符返回 error |
| RAG judge/digest 非流式 chat | `internal/rag/judge.go:17-84` | 由 embedding 配置推导 `/chat/completions`，独立 `http.Client{Timeout:20s}`（`judge.go:32-49、52-84`） | 20s | 失败返回 error（judge 侧为降级语义） |
| MCP 工具 | `internal/server/aitools_mcp.go:60-100`、`internal/mcpclient/client.go:1-20、84` | 启动 `tools/list` 与调用 `tools/call`，独立 HTTP client 30s | 10s 初始化超时 + 30s 请求 | 工具结果返回 error 对象 |

**关键共享实现：**

1. `handlePetThink`：先限流（`aipet.go:178-181`，每用户 10 次/分钟，`aipet_ratelimit.go:18-20`），再做严格请求体读取/校验（4KB 上限、拒绝未知字段与尾随数据、白名单字段，`aipet.go:250-430`）；校验通过且默认网关可用后才请求上游（`aipet.go:191-225`）。
2. `aiChatCompletionWith` → `aiChatCompletionStream` → `aiChatRound`（`aijob_agent.go:23-95`）：
   - 选择 `thinking` 配置、删除内部 `_thinking` 字段、写入 `model`、**强制 `stream=true` 与 `stream_options.include_usage=true`**（`aijob_agent.go:50-69`）；
   - `normalizeAIEndpoint`：网关根自动补 `/chat/completions`，完整端点原样使用（`ai.go:1464-1473`）；
   - 请求头：`Content-Type: application/json`、`Authorization: Bearer <key>`、`Accept: text/event-stream`、`X-Model-Request-Id`（`aijob_agent.go:73-84`）；
   - 非 200：读取最多 4KB 上游 body 拼入 error（`aijob_agent.go:86-89`）；流为空且无 finish/tool_calls 返回 `unexpected upstream response`（`aijob_agent.go:90-93`）。
3. `/api/ai/chat`：`newAIUpstreamRequest` 同样强制 SSE + 透传 `X-QA-Id/X-Session-Id`（`aichat.go:449-470`），通过 `forwardAIStream`/`streamAIReader` 逐行解析并转发给浏览器；上游 `data: [DONE]` 不被中间轮转发，最终由服务端统一补发（`ai.go:1396-1414`，`aichat.go:222-243`）。
4. SSE 解析结构固定在 `internal/server/ai.go:1299-1344`：`choices[].delta.{content,reasoning_content,tool_calls}`、`finish_reason`、`usage.{prompt_tokens,completion_tokens,total_tokens}`；兼容行级 `\r\n` 与空行；`parseAIDataLine` 对非法 JSON 行静默忽略（`ai.go:1418-1460`）。
5. 桌宠输出二次严格校验：`parsePetThinkIntent` 要求单个 JSON 对象、5 字段齐全且无额外字段、动作只允许白名单、禁止 `sleep/drag/thrown/touch/puff/pounce`、duration 400–10000、reason 非空且无控制字符（`aipet.go:448-505`；白名单定义 `aipet.go:80-100`）。前端 `HttpPetAIProvider` 只解包 `{code:0,data:{intent}}`（`frontend/src/pet2d/ai/HttpPetAIProvider.ts:72-105`），最终仍由 `PetAIController` 的 `parseAndValidatePetIntent` 再校验（`PetAIProvider.ts:1-10`）。

### 1.3 前端 AI Provider / 适配

- 默认生产 Provider：`HttpPetAIProvider`（`frontend/src/components/pet/PetLayer.vue:449-451`），默认端点 `/api/pet/think`（`HttpPetAIProvider.ts:45-50`），只调用后端，不接触 API key/上游（`HttpPetAIProvider.ts:1-12`）。
- `HttpPetAIProvider` 自带 4000ms 兜底超时并透传外部 `AbortSignal`；外部取消抛 `AbortError`，自身超时抛 `TimeoutError`（`HttpPetAIProvider.ts:40-118`）。
- `PetAIController` 默认 `requestTimeoutMs=4000`、失败退避序列 `[30s,60s,120s,300s]`，超时 `AbortController.abort()` 并计入 `stats.timeouts`（`frontend/src/pet2d/ai/PetAIController.ts:40-43、458-500、593-600`）。
- `MockPetAIProvider` 场景：`valid/invalid-action/forbidden-action/malformed-json/oversized/timeout/network-error/delayed/stale/custom`（`frontend/src/pet2d/ai/MockPetAIProvider.ts:1-30、120-195`）；`UnavailablePetAIProvider` 总是 reject（`PetAIProvider.ts:30-37`）。
- 桌宠设置 `aiEnabled` 默认 false（`frontend/src/components/pet/PetLayer.vue:135-147`），独立于 `/api/ai/status` 的聊天入口。

### 1.4 可能绕过隔离的真实网络路径（调查结论）

1. **配置默认网关**：`DefaultConfig` 含 `https://api.openai.com/v1`（`config.go:392-396`），虽然默认 key 空导致 `Enabled=false`，但临时配置若不显式覆盖 `gateways`，后续任何合并/替换失误都可能让默认网关复活；preflight 必须检查有效配置且强制网关白名单。
2. **配置 `${VAR}` 展开**：`config.LoadWithRaw` 会读取进程环境展开占位符（`config.go:431-455、658-683`）。若临时配置含 `${AI_API_KEY}`/`${AI_BASE_URL}`，或 Harness 子进程继承了宿主 `AI_*` 环境变量，就会连向真实上游。当前 Harness 已使用最小 env 白名单（`e2e_harness.py:1103-1115`），不传入 `AI_*`/`.env`；设计需保持并加 preflight 断言。
3. **独立于 chat gateway 的 HTTP 客户端**：
   - `rag.Embedder` 的 `/embeddings`（`internal/rag/embedding.go:46-48`）与 `rag.chatClient` 的 judge/digest（`internal/rag/judge.go:32-49`）只受 `ai.embedding.base_url/model/judge_model/digest_model` 控制；E2E 临时配置必须保持这些为空，否则即使 chat 指向 stub，仍可能访问外部向量/摘要服务。
   - MCP 客户端连接 `ai.mcp.servers[].url`（`internal/server/aitools_mcp.go:60-90`、`internal/mcpclient/client.go:84`）；临时配置必须保持 `ai.mcp.servers: []`。
   - `ai.code.enabled=true` 涉及 Docker 沙箱（`config.go:208-227`）；临时配置保持关闭。
   - 邮件通知（SMTP）涉及 `notify.email.enabled` / `EMAIL_*`；临时配置保持关闭（当前 Harness `e2e_harness.py:166-171` 已写 `schedule/notify` 关闭）。
4. **HTTP 客户端代理/重定向语义**：
   - `aiClient` 是全局 `http.Client`，只设置自定义 `Transport`（`internal/server/ai.go:194-201`），未显式设置 `CheckRedirect`；Go 默认会跟随 3xx 重定向。设计约束：stub 永不返回 3xx，且 preflight 禁止任何非 loopback gateway；后续实现需增加“stub 响应状态为 2xx/4xx/5xx 且非 3xx”断言。
   - 所有外部 AI 请求都从 Go 后端发起；浏览器侧 `HttpPetAIProvider` 只请求同源 `/api/pet/think`（`HttpPetAIProvider.ts:1-12、72`），不直连上游；但如后续开放前端直连 URL 或浏览器可访问外网，需由 Harness 的 Chrome 启动参数/网络隔离另行约束（当前 Harness Chrome 启动参数仅含基础 headless flags，见 `e2e_harness.py:718-755`；设计建议后续补 `--disable-background-networking` 等，但本轮不修改）。
5. **`.env` 读取**：程序不自动读取 `.env`（`README.md:55-62`、`docs/05-operations.md:49-52`），`main.go:51-55` 只读 `-config`。因此“不 source `.env` + 最小 env 白名单 + 临时配置无 `${}` 占位”即可阻断密钥进入后端；不得把宿主 shell 中已有的 `AI_*` 环境复制给子进程。

---

## 2. 现有测试隔离机制

### 2.1 后端 Go 单测（全部本地 mock/httptest，无真实网络）

| 测试文件/样例 | Mock 方式 | 覆盖点（源码事实） |
|---|---|---|
| `internal/server/aipet_test.go` | `httptest.NewServer` 本地 OpenAI SSE stub（如 `aipet_test.go:261-345`、`727-747`） | 正常响应与隔离边界、鉴权、非法输入不触上游（`382-450`）、非法 AI 输出（`452-510`）、未配置/上游错误不泄漏（`565-600`）、超时（`602-634`，测试内缩短 `petThinkUpstreamTimeout`）、不写 SQLite（`649-693`）、限流与并发（`703-830`） |
| `internal/server/aichat_test.go` | `httptest.NewServer` 返回 SSE（`aichat_test.go:74-105`） | 单轮直答、工具轮、SSE 转发/usage/DONE |
| `internal/server/aiapproval_test.go` | `mockAIUpstream` 顺序返回 tool_calls/文本（`aiapproval_test.go:29-70`） | 工具调用分片累积、审批闭环 |
| `internal/server/aicompact_test.go` | `httptest.NewServer`（`aicompact_test.go:18-...`） | 压缩调用与空摘要 |
| `internal/server/aimemory_extract_test.go` | `httptest.NewServer`（`aimemory_extract_test.go:22-...`） | 对话结束自动抽取 |
| `internal/server/aijob_agent_test.go`、`mail_advice_test.go`、`email_format_test.go` | `httptest.NewServer` / 纯函数 | 定时任务 Agent、邮件建议/排版 |
| `internal/rag/*_test.go` | 单测/Mock（本轮未逐一核对所有用例） | Embedding/judge/digest 解析与降级 |

这些测试均把上游注入为 loopback `httptest`，但仍是 Go 进程内测试级 mock，**没有** 浏览器 → 真实 Go → 本地 stub 的跨进程 E2E 链路；本轮未运行这些测试，状态为「源码覆盖（未执行）」。

### 2.2 前端/桌宠测试

- `MockPetAIProvider` 直接在浏览器/JS 环境注入假 Provider，覆盖正常/非法/禁用动作/坏 JSON/超长/超时/网络错误/延迟/旧版本（`MockPetAIProvider.ts:1-30、120-195`）。
- `frontend/tests/pet/stage10_5/test_stage10_5_ai_governance_core.py:71` 通过页面注入自定义 `provider = {id:'test', think:...}`，不经过后端。
- `frontend/tests/pet/stage10_2/test_stage10_2_controls_ui.py:14-65` 与 `stage10_6/test_stage10_6_visual_interaction_core.py:14-35` 使用 `Page.addScriptToEvaluateOnNewDocument` 注入 `window.fetch` mock（含 `workbench_auth_token='test-token'`）；`stage10_3`、`stage10_4` 文件头亦注明 fetch mock。
- `stage10_1a/e2e_harness.py` 当前仅验证 `AI off` 边界：`verify_ai_off_boundary` 带真实登录 token 调 `POST /api/pet/think` 断言 503/50301（`e2e_harness.py:508-543`）；尚未实现 local-stub 模式、stub 控制/计数或 AI 非 off 场景（`UNKNOWN`）。

### 2.3 当前 E2E Harness 环境/进程隔离

- 临时配置 `render_config` 写入 `ai.chat.gateways: []`、`ai.chat.memory_extract: false`、`schedule/notify.enabled: false`（`e2e_harness.py:133-189`）；`ai.embedding`/`ai.mcp`/`ai.code` 未写入，依赖 `DefaultConfig` 零值（`config.go:324-365`），**不是显式断言**，属于设计漏洞，应在后续 Harness 升级时改为显式写出 + preflight 检查。
- 后端子进程 env 为白名单字典（`PATH/HOME/XDG_*/TMPDIR/WB_E2E_RUN_ID/WB_E2E_ROLE`，`e2e_harness.py:1103-1115`），不继承宿主 `AI_*`/`SMTP_*`/`.env`；Chrome env 同样最小化（`e2e_harness.py:729-733`）。
- 清理：按已验证 PID+starttime 终止（`cleanup_process`，`e2e_harness.py:987-1020`）、残留扫描（`find_procs_with_env`/`verify_cleanup_residual`，`e2e_harness.py:1022-1048`）、Chrome 进程树清理（`cleanup_chrome`）。
- 现有 10.1A-2 设计已约定：`WB_E2E_AI_MODE=off|local-stub`（默认 off、拒绝 `real`）、stub 路径 `<runRoot>/ai-stub.py`、env `WB_E2E_ROLE=ai-stub`、仅监听 `127.0.0.1:<stubPort>`、preflight 强校验 gateway URL（`STAGE10_1A_2_E2E_HARNESS_DESIGN.md:69-71、266-273、371、913-917、1056、1067`）。该部分当前仅有设计规格，Harness 尚未实现，状态 `UNKNOWN（IMPLEMENTATION PREREQUISITE）`。

---

## 3. AI Local-Stub 架构

### 3.1 边界与原则

- **只替代外部 LLM 上游**：真实认证、Go 路由、SQLite、前端、桌宠代码全部保持真实执行；不 mock 浏览器 `/api/pet/think`、不注入 fetch mock、不使用 `test-token`。
- **仅 loopback**：stub 只绑定 `127.0.0.1:<stubPort>`，由本次 Harness 启动并校验 socket↔PID 全持有者（与现有 Harness 的 `socket_owners` 逻辑同构）。
- **默认 off**：`WB_E2E_AI_MODE` 缺省/`off` 时完全不启动 stub，保持现有 `/api/pet/think` → 503/50301、前端回退本地规则的行为（`aipet.go:196-200`，当前 harness `e2e_harness.py:508-543` 已验证 off 路径）。
- **不进入生产**：stub 只为测试脚本与 runRoot 内副本，不进入 `internal/`、`frontend/src`、生产 `config.yaml`、`go.mod` 或构建产物。

### 3.2 组件

1. **`ai-stub.py`（runRoot 内副本，源脚本位于测试目录）**
   - Python 标准库 `http.server` + 线程池（固定/受控并发上限），监听 `127.0.0.1:<stubPort>`；读取 `WB_E2E_RUN_ID`/`WB_E2E_ROLE=ai-stub`/最小 `PATH`；`HOME/XDG_*` 指向 runRoot；cwd=runRoot。
   - 上游协议：`POST /v1/chat/completions`（兼容 Go `normalizeAIEndpoint`：网关根 `/v1` 自动补 `/chat/completions`）。
   - 控制面（仅本机 Harness 访问）：`GET /__stub/healthz`（只读就绪）、`POST /__stub/scenario`（设置下一次/队列场景）、`GET /__stub/state`（计数与最近请求元数据，脱敏）；可选控制 token 放在 runRoot 内 0600 文件或 Harness 内存/环境白名单中，控制面只接受 loopback 来源；后端配置不包含控制 token。
2. **Harness（未来修改 `e2e_harness.py`）**
   - 解析 `WB_E2E_AI_MODE`；`off` 保持现状；`local-stub` 时：分配端口（宜由 stub 绑定 `127.0.0.1:0` 并回写端口文件以消除端口释放→重绑竞态，至少需保持唯一 LISTEN inode + 全持有者检查）、复制脚本到 `<runRoot>/ai-stub.py`、启动并验证身份/端口归属/readiness、把 gateway 写入临时 config、启动 Go 后端、在测试步骤前后通过控制面设置场景与读取计数。
   - 完成测试/失败/取消时按现有逐 PID+starttime 校验清理 stub，并检查端口与残留。
3. **临时配置（local-stub 模式）**

```yaml
ai:
  chat:
    default: local-stub
    tools: false
    thinking: false
    memory_extract: false
    gateways:
      - id: local-stub
        name: "Local Stub"
        base_url: "http://127.0.0.1:<stubPort>/v1"
        api_key: "e2e-local-key"      # 固定非秘密占位串，不是真实凭据
        model: "local-stub-model"
  # embedding / mcp / code 显式关闭或为空，禁止默认值兜底
  embedding:
    base_url: ""
    model: ""
  mcp:
    servers: []
  code:
    enabled: false
```

- `api_key` 固定占位值 `e2e-local-key` 仅为满足 `ChatGateway.Enabled()`（`config.go:259-261`）；不是真实密钥，不得从环境变量读取，不得写入日志。
- 必须在临时配置中显式写 `embedding/mcp/code` 与 `tools/thinking/memory_extract` 关闭，避免依赖 `DefaultConfig`；preflight 需断言 `ai.embedding` 的 base_url/model 为空、`mcp.servers` 为空、`code.enabled=false`、`notify.email.enabled=false`、`schedule.enabled=false`。

### 3.3 数据流

```text
Harness ──(loopback HTTP 控制面: scenario/state/healthz)──> ai-stub.py (127.0.0.1:<stubPort>)
   │ 启动/身份/端口校验; 生成临时 config(gateway 只指 stub)
   ▼
Go backend (127.0.0.1:<backendPort>) ──POST /v1/chat/completions──> ai-stub.py
   ▲                                                                     │ SSE/JSON 场景响应
   │ GET /api/pet/think（真实鉴权/严格校验/解析）                         ▼
Chrome (同源 http://127.0.0.1:<backendPort>) <── 真实 API；禁止直连 stub
```

- 浏览器只能访问 Go 后端同源 API；stub 端口不对浏览器暴露（基于现有 Harness 的 Chrome 只加载 backend URL；未来 Mode A 经 Vite proxy 也仅 `/api` 转发）。
- Go 对 `/api/pet/think` 仍执行真实鉴权、请求校验、4s 超时、输出 schema 校验与限流；stub 仅控制上游响应。

---

## 4. 接口与协议契约

### 4.1 Stub 上游接口（OpenAI 兼容子集）

- `POST /v1/chat/completions`
  - 允许方法：POST；其他方法 405；非法路径 404。
  - 请求头：必须 `Content-Type: application/json`；接受任意 `Authorization: Bearer ...`（stub 不校验真实 key；记录是否携带，不记录 key 明文）；允许 `Accept: text/event-stream`。
  - 请求体：必须为合法 JSON；必须含 `model`（非空字符串）与 `messages`（非空数组，每项 role/content 基本结构）；`stream` 为 true/false 均可；忽略但允许 Go 发送的 `stream_options`、`temperature`、`max_tokens`、`reasoning_effort`、`chat_template_kwargs`、`tools`、`tool_choice`；禁止把请求体/提示词写入日志。缺字段/类型错误/非法 JSON → 400 + 固定安全 JSON 错误体（不含上游/密钥/请求片段）。
  - 响应（`stream=true`，Go 所有 chat/pet 路径强制此值：`aijob_agent.go:63-69`、`aichat.go:143-151`）：
    - HTTP 200，`Content-Type: text/event-stream`；
    - 每行 `data: <JSON>\n\n`，最后必须 `data: [DONE]\n\n`；
    - chunk JSON 结构兼容 `aiStreamChunk`（`ai.go:1299-1344`）：`choices[0].delta.content`（文本）、`delta.reasoning_content`（可选思考）、`delta.tool_calls`（可选工具分片）、`finish_reason`（`stop`/`tool_calls`/`length`）、`usage`（`prompt_tokens/completion_tokens/total_tokens`，末片可选）；`choices` 为空数组时允许仅带 `usage`；
    - 正常场景下 content 为严格 pet intent JSON 字符串（`{"action":"look","reason":"local stub","priority":"normal","duration":1000,"interruptible":true}`）或普通文本；
    - stub 永不返回 3xx/HTML/错误 Content-Type；任何场景不泄漏控制 token/真实密钥。
  - 响应（`stream=false`；非 E2E 默认路径，RAG judge 等使用）：可选返回 `{"choices":[{"message":{"content":"..."},"finish_reason":"stop"}],"usage":{...}}`；若未实现必须明确返回 400/501，不得伪造流式结构（当前 E2E 配置关闭 embedding，故 judge/digest 不触发；实现时列为可选契约）。
  - `POST /v1/embeddings`：默认返回 404/501（E2E 强制关闭 embedding），不得访问外网。

### 4.2 控制面契约（仅 Harness ↔ stub）

- `GET /__stub/healthz` → 200 `{"ok":true,"pid":<stub pid>,"role":"ai-stub"}`（只读）。
- `POST /__stub/scenario`：body `{"mode":"normal|empty|error|timeout|slow|cancel-ready|invalid|tool-call","count":1,"status":500,"delay_ms":...,"content":"..."}`；控制 token 校验（默认要求 header `X-Stub-Control`）；将场景放入 FIFO 队列（“下一次请求使用”，队列耗尽回落到默认 `normal`）；返回设置后的队列长度。场景不写入临时配置文件、不影响其他 run。
- `GET /__stub/state` → 累计计数：`totalRequests/invalidRequests/activeRequests/maxConcurrent/statusCounts/scenarioCounts/canceledRequests/lastRequest`（`lastRequest` 仅含 method/path/model/stream/消息条数/tool_calls 是否存在/请求体字节数，不含消息正文、token、Authorization、原始 prompt）。
- 控制面同样绑定 loopback；若实现使用控制 token，放入 runRoot 下 0600 文件或进程内存，不写 artifacts、不进日志/响应。

### 4.3 八类要求场景的契约与前后端效果

| 类别 | Stub 行为/场景 | Go 后端预期（源码路径） | 前端/验收断言 |
|---|---|---|---|
| 正常响应 | `normal`：SSE 一至多片 `delta.content` + `finish_reason:"stop"` + 可选 usage + `[DONE]`；content 为合法 pet intent 或普通文本 | `/api/pet/think` 200 `{code:0,data:{intent:...}}`（`aipet.go:236-247`）；`/api/ai/chat` SSE 转发正文/usage/`[DONE]`（`aichat.go:222-243`） | Chrome 真实请求 `/api/pet/think` 可拿到合法 intent；stub 计数 +1；无外网连接；前端无 console error |
| 空响应 | `empty` 两种子场景：`empty-stream`（仅 `data: [DONE]` 或空 body）与 `empty-content`（`finish_reason:"stop"`、content 为空） | pet：前者 `aiChatRound` 返回 `unexpected upstream response` → 502/50201；后者 `aipet.go:236-239` 判空 → 502/50202。`/api/ai/chat`：见 `aichat.go` 流结束分支（空内容时按对应完成/失败分支，需实现阶段复核；当前源码中空 content 但 finish=stop 的最终处理标记为 UNKNOWN） | pet 返回标准错误信封且不泄漏；前端 `HttpPetAIProvider` 抛错→控制器失败退避回退本地规则（`PetAIController.ts:593-600`）；stub 计数 +1 |
| 错误响应 | `error`：可配置 HTTP 400/429/500/503 + 固定安全 JSON/text（如 `local-stub upstream error`），无 3xx | pet：上游非 200 → `aiChatRound` err → 502/50201（`aipet.go:226-233`）；`/api/ai/chat` 未开流 → 502 信封并包含受控上游片段（`aichat.go:174-185`，故 stub 错误体必须是固定安全串）；已开流 → SSE `error` 事件 | 响应不含 stub 控制 token/真实 key/长 body；前端回退本地规则并进入退避；stub 状态码计数正确 |
| 请求超时 | `timeout`：延迟 `delay_ms`（如 5000ms，超过 pet 后端 4s 上限，`aipet.go:45-49、202`）；可选受控慢流；`slow` 可测速度但默认 4s 上限不变 | pet：`upstreamCtx` DeadlineExceeded → 504/50401（`aipet.go:226-231`），耗时应在 4s 目标附近；`/api/ai/chat` 默认 10min 不适合作为快速用例（可标记 UNKNOWN/慢测） | 前端 `HttpPetAIProvider` 4000ms 自身兜底也可能先超时（`HttpPetAIProvider.ts:11-12、59-68`）；需允许前端先超时或后端 504 两种可接受结果，但不能无限等待；stub 记录取消/断开并回收线程 |
| 请求取消 | `cancel`/`cancel-ready`：stub 发送首片后保持连接并等待；由测试主动中断浏览器 fetch/关闭 `AbortController` 或客户端 socket | pet：`upstreamCtx` 派生自 `ctx.Request().Context()`（`aipet.go:202`），客户端断开后上游请求被取消；`/api/ai/chat` 按设计客户端断开**不取消**后台 run（`ai.go:1-12`），stub 需正常收尾 | stub 在检测到对端关闭时停止写入、释放该请求线程、`canceledRequests` 增加；无卡死/无泄漏；pet 路线前端 `AbortError` 不记为普通失败；chat 路线后台仍落库（需参考 `sse.go:41-52`） |
| 非法请求 | 分两层：① Go 入口非法（坏 JSON/缺字段/超 4KB/未知字段/坏 schema）→ 应在请求 stub 之前返回 400/413，stub 计数不变；② 直接对 stub 发非法请求/非 POST/坏 JSON/缺 model/messages → stub 返回 400/405，不崩溃 | ① `aipet.go:250-430`、`aichat.go:36-63` 与 `validateAIMessages`（`ai.go:1492-1535`）已前置校验；② stub 自身校验 | 断言非法 pet 请求 `upstream` 计数不变（源码现有测试 `aipet_test.go:382-450` 覆盖同义语义，本轮未执行）；stub 返回固定错误且进程仍 healthy |
| 重复请求 | `normal` + 相同 payload 连续请求（同用户 ≤ 限流阈值 10/min，`aipet_ratelimit.go:18-20`）；`error` 后重复请求不自动重试 | Go 无幂等缓存/自动重试（`aipet.go:224` 每次独立请求；`aiChatRound` 仅单次 `aiClient.Do`）；相同请求应产生对应次数上游调用，除非触发限流 429/42901（`aipet.go:178-181`） | stub 计数精确等于成功调用次数；重复请求响应稳定；超过限流返回 429/`CodeTooManyRequests`；不得出现隐式缓存/重试掩盖 |
| 并发请求 | `normal` + `slow` 组合，多个请求同时入站（不同用户或 ≤10/min 限流）；控制面可设 `barrier` 模式让 N 个请求同时等待释放；固定线程池上限 | Go `aiClient`/`http.Server` 并发处理；pet 请求不写 SQLite（无 `d.conn` 争用）；`/api/ai/chat` 后台 run 并发需独立 session/用户 | stub `maxConcurrent` 达到预期且全部按各自场景完成、无串包/竞态；线程/连接最终归零；`/api/pet/think` 并发限流与 per-user 隔离符合 `aipet_test.go:783` 语义；无泄漏 |

### 4.4 环境变量与配置契约

| 变量/配置 | 值/约束 |
|---|---|
| `WB_E2E_AI_MODE` | `off`（默认）或 `local-stub`；`real`/未知值 preflight FAIL；禁止从外部环境覆盖已有值（如已有非空且不在白名单） |
| `WB_E2E_RUN_ID` / `WB_E2E_ROLE` | 沿用设计：所有子进程注入；stub `role=ai-stub`（`STAGE10_1A_2...:266-267、371`） |
| `WB_E2E_STARTUP_TIMEOUT` | 沿用现有设计可选值，控制 stub/后端启动等待（`STAGE10_1A_2...:270`） |
| stub 端口 | 仅 `127.0.0.1:<stubPort>`；preflight 解析有效 gateway `base_url` 必须 scheme=http、host=127.0.0.1/::1、port==stubPort、path 为 `/v1` 或 `/v1/chat/completions`；禁止 userinfo/query 携带凭据、禁止非 loopback/DNS/外网；仅允许一个 gateway 且 `ai.chat.default=local-stub` |
| gateway `api_key` | 固定非秘密占位 `e2e-local-key`；stub 不校验该值；Harness 断言子进程 env 无 `AI_API_KEY`/`AI_BASE_URL`/`OPENAI_*`/`EXA_*`/`TVLY_*`/`SMTP_*`/`EMAIL_PASS` 等；不 source `.env` |
| 控制 token | 仅 Harness↔stub；不放 gateway 配置、不传浏览器、不入日志/artifacts；非真实密钥 |
| 临时配置 | 0600、规范绝对路径、原始字节 SHA-256 同源校验（沿用现有 `ValidateExplicitE2EFile`/`VerifyExplicitE2EFileUnchanged`，`internal/config/config.go:431-485`）；显式关闭 `schedule/notify/embedding/mcp/code` 与 `memory_extract`；`tools/thinking` 关闭以保证场景确定 |

---

## 5. 生命周期和清理机制

1. **模式判定（preflight）**：Harness 读取 `WB_E2E_AI_MODE`，仅允许 `off`/`local-stub`；若 `local-stub`：检查 Python 可执行、脚本存在、loopback 端口策略、生成/校验临时配置，校验失败在任何子进程启动前 FAIL。
2. **启动顺序（建议）**：
   - 创建 runRoot / data / DB 身份（沿用现有 `create_fresh_db`）→ 启动 stub（`start_new_session=True`，cwd=runRoot，最小 env + `WB_E2E_RUN_ID`/`WB_E2E_ROLE=ai-stub`，复制脚本到 `<runRoot>/ai-stub.py`，日志 `logs/ai-stub.log`）→ 等待 `/__stub/healthz` 并验证 `127.0.0.1:<stubPort>` LISTEN inode 全持有者恰好 stub PID、进程 UID/cmdline（含 runRoot/ai-stub.py）/cwd/env/starttime → 写临时 config（含 stub gateway）→ 启动 Go 后端并按现有流程校验 socket/DB/identity。
   - 若要求“先写 config 再启动 stub”，则需确保端口已由 stub 抢占/通过端口文件回报，避免端口竞争；推荐 stub 绑定 `127.0.0.1:0` 后通过 0600 端口文件回报实际端口，再进行 gateway preflight（此为避免设计文档中 OS 分配后释放再绑定 TOCTOU 的改进项，属设计决策）。
3. **就绪与运行期守卫**：
   - stub 成为与 Go/Chrome 同级的受管进程：记录到 `pids.json`（role/pid/starttime/cmdlineHash/port/runId，不含 token/config 内容）；运行期关键阶段重新校验进程存活、PID 复用（starttime）、env runId/role、监听 inode 持有者集合；任一变化进入取消状态机（与 10.1A-2 设计一致）。
   - 测试通过控制面设置场景并读取计数；业务请求只经 Go 后端；stub 请求日志只保留脱敏计数。
4. **停止与清理**：
   - 顺序：Chrome → （Vite）→ AI stub → Go 后端（沿用 10.1A-2 清理顺序）；对 stub 逐 PID+starttime+UID+cmdline/env 验证后 `SIGTERM`→等待→重验后 `SIGKILL`→`waitpid` 回收；关闭监听端口，确认无 LISTEN inode、无 `WB_E2E_RUN_ID` 残留进程、`ai-stub.log` 不进入成功产物。
   - 成功：删除 runRoot（含 stub 脚本/日志/home-stub/control token 文件）；失败/取消：保留 runRoot 现场与脱敏 artifacts（可包含 stub 汇总日志，不含 prompt/context/Authorization/控制 token/真实 key），记录 `cleanupStatus`/`residual`；清理失败进入 `CLEANUP_FAILED` 且不报告成功（现有 harness 清理模型见 `e2e_harness.py:987-1048、1205-1265`）。
   - stub 崩溃/不可达：Go 返回对应上游错误（`502`/`50201` 等），Harness 进入失败/取消并清理；不自动重试/复用 runRoot 的既有约定与 10.1A-2 保持一致（设计语义，具体状态机实现 `UNKNOWN`）。

---

## 6. 安全边界

1. **不调用真实 AI API / 不访问外网**：
   - `off` 模式：临时配置无可用 gateway，`/api/pet/think` 503/50301（源码 `aipet.go:196-200`；当前 Harness `e2e_harness.py:508-543` 已实测该路径，见既有变更记录；本轮未重跑）。
   - `local-stub` 模式：gateway 只允许有效 loopback + 精确 stub 端口；临时配置无占位符（不展开真实 env）；env 白名单清洗；`ai.embedding/mcp/code`、邮件/调度关闭；stub 自身仅 `http.server` loopback，不实现任何出站连接；Chrome 不注入外部 URL/外部请求（后续可补 headless 断网 flags）。
   - 禁止 `WB_E2E_AI_MODE=real` 或任意其他值；配置中出现未知/第二个 gateway、非 loopback URL、URL 重定向均 preflight FAIL/fail closed。
2. **不读取/输出密钥**：
   - Harness 不 `source .env`、不读取 `.env`、不把宿主 `AI_*`/`SMTP_*`/`EXA_*`/`TVLY_*` 传给任何子进程；临时配置 `api_key` 固定占位 `e2e-local-key`；stub 只验证 header 存在性/格式，不记录值；Go 侧 `aipet.go:226-234` 不向客户端返回上游 detail；`/api/ai/chat` 仅返回受控上游片段，stub 错误体固定安全串；stub 日志/控制状态/artifacts 仅存脱敏计数，不存 prompt/context/Authorization/token。
3. **测试不进入生产运行路径**：
   - 计划新增文件只在 `frontend/tests/pet/stage10_1a/`（stub 脚本/测试/Harness 集成），不新增/修改 `internal/`、`frontend/src/`、生产 `config.yaml`、`go.mod`、`Makefile`、CI；stub 不在 Go 编译依赖中；生产构建不引用测试脚本；生产默认无 `WB_E2E_AI_MODE` 亦无 stub 进程。
   - 验证方式：源码 grep/AST 断言 `internal/`、`cmd/`、`frontend/src/` 无 `ai-stub`/`ai_stub` 引用；`go list` 依赖树不新增；默认 `config.yaml` diff 为空；运行 `AI_MODE=off` 路径确保默认仍 503/50301；CI 不注入真实 `AI_*`（设计目标，当前 CI 尚未实现，`UNKNOWN`）。
4. **信任边界**：与 10.1A-2 一致，stub/nonce/control token 不用于抵御同 UID 恶意进程或 root；本设计只防误连/误配/非恶意外部网络访问；stub 控制面不绑非 loopback，也不对浏览器/CORS 开放（仅 Python Harness 直连 loopback）。
5. **其他出站面**：`rag`/`mcpclient`/SMTP/Sandbox 不在 stub 替代范围，必须由临时配置关闭；若未来任何新 AI 功能绕过 `ai.client`/`ChatGateway` 直连 HTTP，需要在 preflight/架构边界检查中拦截（列入风险）。

---

## 7. 测试矩阵

> 状态说明：**源码覆盖（未执行）** 表示仓库已有对应 Go 单测源码；**UNKNOWN** 表示 Local-Stub 本体/Harness 集成尚未实现，不能声称 E2E PASS。本轮未运行任何测试。

| 编号 | 场景 | 层级与步骤 | Stub 场景/操作 | 期望结果与断言 | 当前状态 |
|---|---|---|---|---|---|
| T1 | 正常响应（pet） | Chrome/真实 token 或 HTTP → Go `/api/pet/think` → stub | `normal`（合法 intent JSON SSE chunk + stop + `[DONE]`） | 200 `code=0`，intent schema 合法；stub `/__stub/state` total=1；无 3xx/外部连接；无 DB 业务写（与 `aipet_test.go:261-345` 同义） | 源码覆盖（未执行）；E2E UNKNOWN |
| T2 | 正常响应（chat 流） | 登录客户端 → `/api/ai/chat` → stub | `normal`（多 chunk + usage + `[DONE]`） | HTTP 200 `text/event-stream`；响应含正文、`event: usage`、`data: [DONE]`；`/api/ai/runs` 落库状态 done（参考 `aichat_test.go:74-128` 语义） | 源码覆盖（未执行）；stub E2E UNKNOWN |
| T3 | 空响应 | Go HTTP / 浏览器 | `empty-stream`（空/仅 `[DONE]`）；`empty-content`（finish=stop content 空） | pet：分别 502/50201 或 502/50202（`aijob_agent.go:90-93`、`aipet.go:236-244`）；响应无泄漏；前端回退本地规则 | 源码覆盖（未执行）；E2E UNKNOWN |
| T4 | 错误响应 | Go HTTP / 浏览器 | `error` status 400/429/500/503，固定安全 body | pet：502/50201，不含 stub body/密钥；chat 未开流：502 信封仅受控安全文本（`aichat.go:174-185`）；不崩溃、计数正确 | 源码覆盖（未执行）；E2E UNKNOWN |
| T5 | 请求超时 | Go HTTP / 浏览器 | `timeout` delay >4s（超时用例允许 ~4s 真实等待） | pet 504/50401，耗时约 4s 而非无限；stub 记录断连/取消并释放线程；前端超时/后端超时均可接受但需有界 | 源码覆盖（未执行，`aipet_test.go:602-634` 使用短超时）；E2E UNKNOWN |
| T6 | 请求取消（pet） | Chrome 发起 `/api/pet/think` 后 abort/关闭请求，stub `cancel-ready` 慢流 | 客户端主动 Abort；stub 保持连接等待 | Go 上游请求 ctx 取消；stub 检测对端关闭、`canceledRequests` 增加、连接/线程回收；前端收到 AbortError/可回退；无挂起进程 | UNKNOWN（未实现 stub/取消验证） |
| T7 | 取消语义（chat） | 断开 `/api/ai/chat` 客户端连接 | `normal` 慢流 | Go 后台 run 按设计继续完成并落库（客户端断开不取消上游，`ai.go:1-12`）；stub 正常收尾；断言不误判为取消/不泄漏 | 源码事实（设计语义）；E2E UNKNOWN |
| T8 | 非法请求（Go 前置 + stub 自身） | ① pet/chat 坏 JSON/缺字段/超 4KB/未知字段/坏 schema；② 直接向 stub 发非法请求/错误方法/缺 model/messages | 不上传或 stub 返回 400/405 | ① Go 返回 400/413，stub total 不增加；② stub 固定安全错误、healthz 仍 OK；参考 `aipet_test.go:382-450`、`aipet.go:250-430`、`ai.go:1492-1535` | 源码覆盖（未执行）；stub 自身校验 UNKNOWN |
| T9 | 重复请求 | 同 payload 连续 2 次（同用户）；错误后重试 | `normal`/`error` 顺序 | 每次请求独立到达上游，无隐式缓存/自动重试；计数准确；超过 10/min 返回 429/`CodeTooManyRequests`（`aipet_ratelimit.go:18-20、35-57`） | 源码覆盖部分（限流/无重试图）；E2E UNKNOWN |
| T10 | 并发请求 | N 并发 pet/chat（受控线程池 + barrier） | `normal`/`slow` 组合 | 每个请求拿到匹配场景响应；stub `maxConcurrent` 符合设置、无串包/崩溃/泄漏，最终 active=0；不同用户限流独立（参考 `aipet_test.go:783-830`） | 源码覆盖部分；E2E UNKNOWN |
| T11 | AI off 默认 | 现有 Harness 流程 | 不启动 stub，`gateways: []` | `/api/pet/think` 503/50301，无 stub 进程/端口；`/api/ai/status` enabled=false；前端回退本地规则 | 源码覆盖 + 既有 Harness 实测记录；本轮未重跑 |
| T12 | 配置防绕过 preflight | Harness preflight（不启动后端子进程） | 注入非 loopback host、错误 port、第二 gateway、`WB_E2E_AI_MODE=real`、含 `${AI_*}` 占位、embedding/mcp 未关闭 | preflight FAIL，零进程启动、零未授权请求；不读取 `.env`/真实 key | UNKNOWN（待实现 preflight） |
| T13 | Stub 归属与清理 | Harness 启动/停止/失败注入 | 正常停止、SIGTERM 不响应→SIGKILL、端口占用/端口冲突、stub 崩溃 | 仅已验证 PID/starttime/role/env/cmdline 被终止；端口释放、无 `WB_E2E_RUN_ID` 残留；失败 artifacts 脱敏且 `cleanupStatus=CLEANUP_FAILED` 语义正确 | 现有 Harness 清理框架部分存在（`e2e_harness.py:987-1048`）；stub 集成 UNKNOWN |
| T14 | 日志/产物脱敏 | 全流程后扫描 `logs/ai-stub.log`、`artifacts/*`、Go 日志 | 含 sentinel key/控制 token/prompt sentinel | 不出现真实 key、控制 token 明文、prompt/context/Authorization、raw nonce；错误响应不含 stub 内部 body | UNKNOWN（待实现断言） |
| T15 | 生产路径缺失验证 | 源码/依赖/默认配置检查 | `grep/AST/go list/git diff` | `internal/`、`cmd/`、`frontend/src/`、生产 `config.yaml` 无 stub 引用；生产构建/默认启动不受影响 | UNKNOWN（实施后验证） |

---

## 8. 实施文件清单（仅规划，本轮不实施）

| 类型 | 文件（计划） | 说明 |
|---|---|---|
| 新增（测试） | `frontend/tests/pet/stage10_1a/ai_stub.py` | Stub 源脚本；运行时复制为 `<runRoot>/ai-stub.py`；仅 loopback；场景引擎/控制面/脱敏日志 |
| 修改（测试，仅在有批准后） | `frontend/tests/pet/stage10_1a/e2e_harness.py` | 读取 `WB_E2E_AI_MODE`、启动/归属/清理 stub、生成 local-stub gateway 临时配置、preflight 强校验、调用控制面与断言；`off` 分支保持现状 |
| 新增（测试） | `frontend/tests/pet/stage10_1a/test_ai_local_stub_e2e.py`（或合并入现有 Harness 用例） | T1–T14 的自动化断言与失败注入；复用现有 Chrome CDP/真实登录基建 |
| 新增（文档） | `frontend/src/pet2d/docs/STAGE10_1B_AI_LOCAL_STUB_IMPLEMENTATION_REPORT.md`（实施后） | 实施结果、运行证据与已知边界 |
| 不修改 | `internal/**`、`cmd/**`、`frontend/src/**`、`config.yaml`、`go.mod`、`package.json`、`.env`、CI 配置 | 本设计不需要为 local-stub 改生产代码；若未来必须改，应单独立项审批 |

> 现有 Harness 当前已包含 Phase 0/Phase 1/Chrome 登录等改动（工作区未提交）；本轮**只新增**本设计报告，不触碰这些文件。

---

## 9. 风险及回滚方案

| 风险 | 影响 | 控制/验证 | 回滚 |
|---|---|---|---|
| Stub 误入生产/默认流程 | 生产请求被本地 stub 代理 | 仅测试脚本与 `WB_E2E_AI_MODE=local-stub`；默认 off；不做生产代码/配置修改；T15 源码/依赖/默认配置检查 | 删除测试 stub 文件/回滚 Harness 集成即可；生产无变更 |
| 真实 AI/外网请求泄漏 | 费用、数据外发、测试不稳定 | 强制 loopback + 精确端口 + 单一 gateway；清除 `AI_*`/`SMTP_*`/`EXA_*`/`TVLY_*` env；禁用 embedding/MCP/code/email/schedule；不读 `.env`；preflight + 运行期 `/__stub/state` 计数与 socket 归属 | 关闭 `WB_E2E_AI_MODE=off`，回滚 Harness 配置生成逻辑 |
| 凭据/内容泄露到日志或 artifacts | 安全违规 | stub 不记录请求体/Authorization/控制 token；Go pet 错误路径已脱敏（`aipet.go:226-234`）；T14 扫描；控制 token 0600 文件/内存 | 清除日志/artifacts；rotate 环境凭据（仅在确认暴露时） |
| 3xx/重定向/代理绕过 | 流量逃离 loopback | stub 永不返回 3xx；preflight 仅允许 loopback http；Go `aiClient` 不设置自定义代理（`ai.go:194-201`），env 清洗；后续可在测试验证状态码集合 | 禁止相关场景/阻断启动 |
| 端口竞争/误连其他服务 | 请求打到别的服务或测试不稳定 | 唯一 LISTEN inode + 全持有者 PID 校验；建议 stub 绑定 `:0` 并回报实际端口；冲突 fail closed 不重试复用 | 重新分配新 runRoot/端口（只读阶段最多按设计重试规则） |
| 默认配置合并遗留真实网关 | 意外请求真实 LLM | 临时配置显式 `gateways`、`embedding/mcp/code` 关闭；preflight 检查有效配置；`/api/ai/status` 核对 enabled/gateways | 修复模板后重跑 preflight |
| SSE 合约偏差 | Go 解析失败/前端异常 | 严格按 `aiStreamChunk`（`ai.go:1299-1344`）和现有 mock 协议（`aipet_test.go`/`aichat_test.go`）测试；正常/空/错误/慢流分场景 | 回滚到 `off` 模式 |
| 超时/并发/取消用例不稳定 | E2E flake | 场景队列与 barrier 显式同步；超时用例单独标记并限制总等待；线程池上限/等待回收断言；限流窗口隔离（不同用户） | 降级为定向测试/延长 timeout；不影响其他场景 |
| Stub 进程/线程/端口残留 | 污染后续运行 | `start_new_session=True`、PID+starttime+env/role 校验终止、残留扫描、`CLEANUP_FAILED` 语义；控制面关闭后释放端口 | `cleanupStatus=CLEANUP_FAILED` 保留现场人工处理；销毁临时 runRoot/VM |
| `config.Load` 占位符/环境变量展开意外带入真实值 | 连真实地址/密钥 | 临时配置禁止 `${}`；env 白名单；preflight 检查；不 source `.env` | 修复 Harness 模板与 env 清洗后重跑 |

**回滚策略总则**：Local-Stub 全部位于测试目录与 Harness 开关后，默认 `off`；任何异常直接回退到 `off`（或回滚 Harness 改动）即可恢复现有 AI-off 路径；无需数据库迁移/生产回滚。实施时同步更新 `CHANGELOG.md`（项目纪律），但本轮设计阶段不修改 Changelog 以外任何文件（本任务仅新增本报告）。

---

## 10. 验收标准（实施后必须逐项提供证据）

| 编号 | 验收项 | 通过判据 | 当前状态 |
|---|---|---|---|
| AC-LS-01 | 默认 off 不回归 | 未设置/`off` 时不启动 stub；`/api/pet/think` 503/50301、无上游请求；现有 harness 检查仍 PASS | 源码/既有记录；本轮未执行 → UNKNOWN（未重验） |
| AC-LS-02 | local-stub 仅 loopback | preflight 断言有效 gateway 精确 `http://127.0.0.1:<stubPort>/v1`（或完整 `/chat/completions`）、仅一个 gateway；stub 仅监听 127.0.0.1；socket LISTEN inode 全持有者精确等于 stub PID；`real`/未知/外部 URL FAIL | 待实现 → UNKNOWN |
| AC-LS-03 | 正常响应链路 | T1 + T2 PASS；Go `/api/pet/think` 200 合法 intent；`/api/ai/chat` SSE 正文/usage/`[DONE]` 正确；stub 计数准确；前端无 console error | 待实现 → UNKNOWN |
| AC-LS-04 | 异常/边界场景 | T3–T6、T8–T10 全部按矩阵断言；空响应、错误响应、超时、取消、非法请求、重复、并发无泄漏/无串包/无未处理异常 | 待实现 → UNKNOWN（现有 Go 单测仅作基线参考） |
| AC-LS-05 | 安全与防绕过 | T12/T14/T15 PASS：无真实 key/prompt/控制 token 进入日志/响应/artifacts；子进程 env 无敏感变量；无 `.env` 读取；`ai.embedding/mcp/code/email/schedule` 关闭；源码/生产配置无 stub 引用 | 待实现 → UNKNOWN |
| AC-LS-06 | 生命周期与清理 | stub 启动/就绪/归属校验/停止/失败注入/残留扫描全部 PASS；失败保留脱敏现场；`cleanupStatus=CLEAN`（正常）或 `CLEANUP_FAILED`（故障注入）；runRoot 清理干净 | 现有 harness 清理框架部分已有；stub 集成待实现 → UNKNOWN |
| AC-LS-07 | 可重复与隔离 | 连续 2 次 local-stub run 结果一致，无端口/进程/数据残留；两次请求计数/响应稳定；不干扰现有开发服务/默认 DB | 待实现 → UNKNOWN |
| AC-LS-08 | 不引入新依赖/不改生产架构 | 仅使用 Python 标准库（Chrome CDP 沿用既有 `websockets`）；不新增浏览器框架；不改 `PetLayer/PetRuntime/Behavior/AI` 边界与默认 FeatureFlag；`go.mod` 无变化 | 设计约束；实施后审查 → UNKNOWN |

**结论**：本报告完成只读调查与 Local-Stub 设计，未实施任何代码/测试/配置修改。**等待人工批准后**再按「第 8 节实施文件清单」进入实施；在实施并获得执行证据前，所有 Local-Stub E2E 相关项均保持 `UNKNOWN（IMPLEMENTATION PREREQUISITE）`，不得宣称 PASS。

---

## 附：本轮自检

- 仅新增本文件；未修改既有 Harness/源码/测试/配置/依赖/CI；未执行 Git add/commit/push。
- 未调用真实 AI/外网；未启动/停止任何开发服务；未输出任何密钥值。
- 无法由源码确认的运行时/未实现项均已标注 `UNKNOWN` 或「源码覆盖（本轮未执行）」。
- 关键源码引用已用路径:行号标注，便于复核。
