# AI Builder HTTP 入口（P3-2b）详细设计 V1.2

## 首屏摘要（面向人）

- **一句话结论**：新增两个鉴权路由，把 P3-2 `BuildBusinessDraft` 与 P3-1 `Publish` 暴露到 HTTP：`POST /api/builder/business/drafts`（生成草案，不发布）与 `POST /api/builder/business/{defId}/publish`（用户显式发布指定版本）；不改 `internal/builder`/`internal/business`。
- **当前状态**：详细设计 V1.2（`DEL-281` V1.2）；第 1 轮 `DEL-282` FAIL → V1.1 关闭 B-01/B-02；第 2 轮 `DEL-283` FAIL（B-01 错误码撞码 + N-01~N-11）→ V1.2 已修订；**待第 3 轮复审；未改源码**。
- **关键要点**：
  1. 生成与发布分两个请求，发布必须携带 `versionId` 且仅接受 `validated` 版本，杜绝「生成即发布」；
  2. 生成 handler 内用 `context.WithTimeout` 给整次生成设 90s 上限（覆盖最多 3 次 LLM 调用），超时返回 504；服务未配置 HTTP 读写超时，不依赖它；
  3. 生成接口按用户限流（进程内固定窗口，每用户每分钟 5 次），请求体超 32KiB 返回 413；功能不可用（404/503）时不消耗限流额度；
  4. 新增独立错误码（`40903`/`42201`/`50203`/`49901`），不复用任务语义的 `CodeTaskConflict`，不与既有码冲突；不透传上游文本；
  5. 同提交更新既有路由断言测试 `TestBuilderWiringAndNoRoutes`；
  6. 无迁移（E2E schema 保持 38）、无前端、无依赖。
- **未决问题 / 风险**：同步请求可能耗时数十秒（受 90s 上限约束）；前端页面与读取接口不在本切片；新建重名在 LLM 生成后才暴露为 409（§3.4）。

> 文档类型：`DESIGN`
> Deliverable ID：`DEL-281`（V1.2）
> 变更记录：V1（2026-12-30）初版，依据 `DEC-20261230-001`。V1.1（2026-12-30，按 `DEL-282` 修订）：**B-01** 文件边界纳入 `internal/server/builder_adapter_test.go`（`TestBuilderWiringAndNoRoutes` 改为断言恰有两条 `/api/builder/` 路由）；**B-02** 生成 handler 用 `context.WithTimeout(ctx.Request().Context(), builderUpstreamTimeout)`（`var builderUpstreamTimeout = 90 * time.Second`，可测试注入，同 `aipet.go:49` 做法），504 分支可达；N-01 新增 `CodeBuilderConflict=40903`/`CodeBuilderInvalid=42201`/`CodeBuilderUpstreamError=50202`，不改既有码；N-02 `ErrChecksumMismatch` 与未知错误统一 500，只记错误类别不记 err 文本；N-03 `context.Canceled` 时主动写 499 响应后返回；N-04 发布接口共用 `readBuilderBody`（≤32KiB、超限 413、非法 JSON 400 `CodeInvalidJSON`）；N-05 超限统一 413（对齐 `aipet.go:258`）；N-06 首屏与 §3.3 措辞改为「不回显模型原始回复；`attempts[].error` 与模拟错误可能含模型片段，只回请求者本人」；N-08 `builderEnabled`/`business` 不可用 → 404、AI 未配置 → 503，均不消耗限流额度；N-10 重名在 LLM 后由 UNIQUE 约束暴露为 409，列为已知行为并以测试覆盖；N-11 回滚措辞明确已落库数据保留。V1.2（2026-12-30，按 `DEL-283` 修订）：**B-01** `CodeBuilderUpstreamError` 由 `50202` 改为 `50203`（`50202` 已被 `CodeAIInvalidOutput` 占用），`CodeBuilderConflict=40903`/`CodeBuilderInvalid=42201` 确认未占用；N-01 明确限流在参数校验之前计数（非法请求同样消耗额度，文案不再写「不消耗」）；N-02/N-03 新增 `CodeBuilderClientClosed=49901`，`context.Canceled` 返回 HTTP 499 + `49901` 并补 H10 用例，注明审计中间件会记 status=499；N-04 H8 fake LLM 阻塞 `<-ctx.Done()` 后返回 `ctx.Err()`，测试串行并 `defer` 恢复变量；N-05 H5 以「连续 6 次 503 后恢复配置仍允许 5 次」观测不消耗额度；N-06 H2/H3 的 orgID/userID 经 `/api/me` 取；N-07 行号更正（`service.go:180-197`、`aipet.go:251-270`、`audit.go:33-60/63-78/83-108`）；N-08 DTO 给出 JSON tag（`attempts[].n`、`attempts[].error`）；N-09 发布 `versionId` `TrimSpace` 后为空 → 400，避免被 `currentVersion` 当作取当前版本；N-10 禁用 `serverError`，所有分支只记错误类别；N-11 `codes.go` 注释更新 502/504 不再限定「桌宠行为 AI」；N-12 记录不改 `audit.go`
> Stage：`2026-12-30_ai-builder-http` / Task ID：`TASK-001`
> 日期：2026-12-30
> 状态声明：**设计待第 3 轮复审；未改代码。**

---

## 1. 目标与非目标

### 1.1 目标

1. `internal/server/builder_http.go`：两个 handler + 请求/响应 DTO + 错误映射 + 用户级限流器 + 限长读体函数 `readBuilderBody`。
2. `internal/server/routes.go`：在 `registerAIAPIRoutes` 末尾注册两条 `auth` 路由。
3. `internal/server/codes.go`：新增 `CodeBuilderConflict = 40903`、`CodeBuilderInvalid = 42201`、`CodeBuilderUpstreamError = 50203`、`CodeBuilderClientClosed = 49901` 及字典文案；顺手把 50201/50202/50401 注释里的「桌宠行为 AI」限定去掉（只改注释）。
4. `internal/server/builder_adapter_test.go`：更新 `TestBuilderWiringAndNoRoutes` 的路由断言。
5. 测试、`CHANGELOG.md`、10.1 测试报告、执行报告。

### 1.2 非目标

- 不做前端页面；不新增读取接口（草案/版本读取留待前端切片，届时复用 `business.Service` getter）；
- 不改 `internal/builder`、`internal/business`、`internal/db`、迁移；
- 不做异步任务化/流式进度（同步请求，受 90s 上限约束）；
- 不提供记录 CRUD、Validate/Simulate 单独接口（生成接口已内含）。

## 2. 现状证据

| 现状 | 证据 | 处理 |
|---|---|---|
| `Server.BuildBusinessDraft` 已实现，失败路径表固定 | `internal/server/builder_adapter.go`、P3-2 设计 §5.2 | handler 直接调用，不复制逻辑 |
| `business.Service.Publish(ctx, org, user, defID, versionID)` 要求 `validated`，否则 `ErrInvalidTransition` | `internal/business/service.go:180-192` | 发布接口直接调用 |
| 路由注册入口 | `internal/server/routes.go:101` | 追加两条 |
| 既有测试断言「任何路由路径不含 builder」 | `internal/server/builder_adapter_test.go:177-182` | 改为断言两条新路由存在 |
| 身份 helper：`currentUserID(ctx)`、`currentOrgID(ctx)` | `internal/server/auth.go:201,211` | owner 隔离来源 |
| AI 未配置：`s.cfg.AI.Enabled()` false → 503 `CodeAINotConfigured` | `internal/server/aichat.go:39-42` | 生成接口同样前置 |
| 请求体限长先例：`io.LimitReader(..., max+1)`，超限 413 | `internal/server/aipet.go:252-268` | 同法，32KiB |
| 上游超时先例：`context.WithTimeout(ctx.Request().Context(), ...)`，包级变量可注入 | `internal/server/aipet.go:49,202` | 生成接口 90s 上限 |
| 服务启动未配置读写超时（`app.Run(iris.Addr(addr), ...)`） | `cmd/workbench/main.go:27` | 不能依赖 HTTP 超时，handler 内显式超时 |
| 用户级限流先例：`petThinkRateLimiter` | `internal/server/aipet_ratelimit.go` | 同构独立限流器（参数不同，不共享状态） |
| 审计中间件只记 JSON 顶层键名不记值；`/api/builder/*` 不在豁免名单 | `internal/server/audit.go:36-78,82-108` | 需求原文不进审计；H7 实测 |
| 响应辅助 `writeOK/writeFail/writeFailMsg/writeFailData` | `internal/server/response.go` | 统一使用 |
| 重名由 UNIQUE 约束返回 `ErrVersionConflict` | `000038_business_objects.up.sql:13`、`internal/db/business_objects.go:41-48` | 映射 409 `CodeBuilderConflict` |
| `currentVersion` 把 `versionID==""` 当作取当前版本 | `internal/business/service.go:130-132` | handler 先拦 `TrimSpace(versionId)==""` → 400 |
| 500 日志用 `serverError` 会记 err 文本 | `internal/server/response.go:42-46` | 本切片所有错误分支不用 `serverError`，只记错误类别 |

## 3. 接口契约

### 3.1 `POST /api/builder/business/drafts`

请求（JSON，≤32KiB，未知字段忽略）：

```json
{ "requirement": "...", "name": "leave", "description": "", "definitionId": "", "gateway": "", "sampleJson": "" }
```

处理（顺序即检查顺序）：
1. `!s.builderEnabled || s.business == nil` → 404 `CodeNotFound`（不计限流）；
2. `!s.cfg.AI.Enabled()` → 503 `CodeAINotConfigured`（不计限流）；
3. `readBuilderBody(ctx)`：≤32KiB；超限 → 413 `CodeInvalidParam` "request body too large"；空/非法 JSON → 400 `CodeInvalidJSON`；
4. 限流不通过 → 429 `CodeTooManyRequests`（限流在参数校验之前计数：空 requirement、缺 name、未知 gateway 等 400 请求同样消耗额度）；
5. `ctx, cancel := context.WithTimeout(ctx.Request().Context(), builderUpstreamTimeout)`（`var builderUpstreamTimeout = 90 * time.Second`），`defer cancel()`；
6. `s.BuildBusinessDraft(ctx, currentOrgID(ctx), currentUserID(ctx), req)`；
7. 成功 → 200（`data` 见 §3.3）；失败 → §3.4。

说明：超时覆盖「最多 3 次 LLM 调用 + 可能的 DB 写入」；`BuildBusinessDraft` 中 `llmGenerator.Generate` 失败时若 `ctx.Err()!=nil` 会返回 `ctx.Err()`（`internal/builder/builder.go:78-81`），handler 映射 504。

### 3.2 `POST /api/builder/business/{defId}/publish`

请求：`{ "versionId": "..." }`（必填；缺失或 `TrimSpace` 后为空 → 400 `CodeInvalidParam` "versionId required"）。
处理：`s.business == nil || !s.business.Enabled()` → 404 `CodeNotFound`；`readBuilderBody` 同 §3.1；`s.business.Publish(ctx, org, user, defId, versionId)`；成功返回 `{definition, version}`（§3.3 同名字段）。不经限流（无 LLM 调用），不要求 AI 已配置。

### 3.3 响应 DTO（camelCase，显式映射，不直接序列化内部结构）

```go
type builderDefinitionDTO struct {
    ID, Name, Description, CurrentVersionID, PublishedVersionID, Status, CreatedAt, UpdatedAt string
}
type builderVersionDTO struct {
    ID, DefinitionID, Status, Checksum, DefinitionJSON, PublishedAt, CreatedAt string
    Version int64
}
type builderSimulationDTO struct {
    Valid bool; DefinitionErrors, RecordErrors, ReachableStates, UnreachableStates []string; GuardBlockedTransitions int
}
type builderAttemptDTO struct {
    N     int    `json:"n"`
    Error string `json:"error,omitempty"`
}
// 生成响应：{definition, version, simulation, attempts}；发布响应：{definition, version}
```

- 不回显模型原始回复；`version.definitionJson` 是通过 `ParseDefinition` 并经 P3-1 canonical 后落库的内容；
- `attempts[].error` 为 `ParseDefinition` 错误摘要（≤512B），`simulation.definitionErrors`/`recordErrors` 同样可能包含模型输出片段；它们**只返回给请求者本人**，不落库、不记日志；
- 失败响应不附带部分结果（如 Validate 失败时已落库的 draft 不在响应中返回）；唯一例外是 `CodeBuilderInvalid(42201)` 时附带 `{"attempts":[...]}`（`writeFailData`）。

### 3.4 错误映射（`errors.Is`，自上而下首个命中）

| 错误 | HTTP | code | msg |
|---|---|---|---|
| `context.Canceled`（客户端断开） | 499（字面量；iris v12.2.11 无 `StatusClientClosedRequest`） | `CodeBuilderClientClosed` | "client closed request"；写失败忽略；不调用 `serverError`；审计中间件会把该请求记为 status=499（预期） |
| `context.DeadlineExceeded` | 504 | `CodeAIUpstreamTimeout` | 默认 |
| `builder.ErrDisabled` / `business.ErrDisabled` | 404 | `CodeNotFound` | 默认 |
| `builder.ErrInvalidInput` | 400 | `CodeInvalidParam` | "invalid requirement, name or gateway" |
| `business.ErrNotFound` | 404 | `CodeNotFound` | 默认 |
| `business.ErrInvalidDefinition` / `ErrInvalidRecord` / `ErrInputTooLarge` | 400 | `CodeInvalidParam` | 固定 "invalid definition"（不附 err 详情） |
| `business.ErrInvalidTransition` / `ErrVersionImmutable` | 409 | `CodeBuilderConflict` | "version is not publishable" |
| `business.ErrVersionConflict` | 409 | `CodeBuilderConflict` | "definition name already exists or version conflict" |
| `builder.ErrNoValidDraft` | 422 | `CodeBuilderInvalid` | 默认 "model did not produce a valid definition"；`data={"attempts":[...]}` |
| `builder.ErrGenerate` | 502 | `CodeBuilderUpstreamError` | 默认 |
| `business.ErrChecksumMismatch` / 其他 | 500 | `CodeInternalError` | 固定文案；**不使用 `serverError`**，`slog.Error` 只记错误类别（"checksum_mismatch"/"internal"）与路径模板，不记 err 文本、requirement、attempts、上游文本或模型输出 |

- 已知行为（N-10）：新建草案时定义名重名在 LLM 生成完成后由 P3-1 UNIQUE 约束暴露为 409（N-01 同：该类请求已消耗一次限流额度）。`business.Service` 无按名查询接口且本切片不改 `internal/business`，不做「先生成前查重」；以测试覆盖并写入实施报告。

### 3.5 限流

- `builderRateLimiter`：与 `petThinkRateLimiter` 同构的独立类型（不共享状态与常量）：每用户 60 秒内最多 5 次生成请求；进程内、零值可用、并发安全；只保存 userID 与计数；`allow(userID, now)` 便于测试注入时间。
- `Server` 新增字段 `builderLimiter builderRateLimiter`（零值可用，无需装配）；`builderUpstreamTimeout` 为包级 `var`（默认 90s）。
- 限流计数发生在 §3.1 步骤 1~3 之后、步骤 6 参数校验之前：功能不可用（404/503）或读体失败（400/413）不消耗额度；通过读体后的请求无论参数是否合法都消耗额度。

## 4. 文件边界

- 新增：`internal/server/builder_http.go`、`internal/server/builder_http_test.go`。
- 修改：`internal/server/routes.go`（2 行）、`internal/server/server.go`（1 字段）、`internal/server/codes.go`（4 常量 + 4 字典项 + 3 处注释）、`internal/server/builder_adapter_test.go`（更新 `TestBuilderWiringAndNoRoutes` 路由断言）、`CHANGELOG.md`、治理文档。
- 不改：`internal/builder`、`internal/business`、`internal/db`、迁移、前端、`go.mod`。

## 5. 测试设计（testify；HTTP 经 `irishttptest.New(t, srv.App())`，鉴权用既有 `createUser(t, d, secret, ...)` 取 token；`newExecutionShadowTestServer(t, mutate)` 返回 `(*Server, *db.DB, []byte, string)` 可取 db 与 secret）

| ID | 场景与断言 |
|---|---|
| H1 | 生成成功：200，`data.version.status=validated`、`data.definition.publishedVersionId` 为空、`attempts` 长度 1；fake LLM 调用 1 次；`business.definition_published` 计数 0 |
| H2 | 发布（orgID/userID 经 `GET /api/me` 取，与 token 对应用户一致；H2 与 H1 各自独立建服务实例）：用 H1 返回的 `definition.id`+`version.id` 调发布 → 200，`publishedVersionId==version.id`；用直接 `business.Service` 构造「已发布定义 + 新 SaveDraft 未校验版本」，对该 draft 版本发布 → 409 `CodeBuilderConflict`；缺 `versionId` → 400；重名新建（第二次同名生成）→ 409 `CodeBuilderConflict` |
| H3 | 未鉴权 → 401；用户 B 的 token 访问用户 A 的定义 → 404 且 LLM 调用 0 次；跨用户 `definitionId`（生成）与 `defId`（发布）→ 404，且 LLM 调用 0 次 |
| H4 | 参数：空 requirement / 新建缺 name / 未知 gateway → 400 `CodeInvalidParam`；非法 JSON → 400 `CodeInvalidJSON`；超 32KiB → 413；发布接口超限 → 413 |
| H5 | 模型三次非法 → 422 `CodeBuilderInvalid` 且 `data.attempts` 长度 3；上游错误 → 502 `CodeBuilderUpstreamError` 且响应体不含上游错误文本；AI 未配置 → 503；连续 6 次 503 后恢复 `cfg.AI.Chat.Gateways` 仍允许 5 次生成（503 不消耗额度） |
| H6 | 限流：同一用户第 6 次生成 → 429，其他用户不受影响；`builderRateLimiter.allow` 窗口过期后恢复（注入 now） |
| H7 | 审计：默认夹具 `s.db != nil` 且 `shouldAuditHTTP("POST","/api/builder/business/drafts")==true` → 生成后存在 `http.*` 审计行，字段只含键名（`requirement` 等），不含 requirement 的值 |
| H8 | 超时：临时把 `builderUpstreamTimeout` 设为极短（如 50ms），fake LLM 阻塞 `<-ctx.Done()` 后返回 `ctx.Err()`（`scriptedLLM` 无 ctx 感知，需此分支）→ 504 `CodeAIUpstreamTimeout`；测试不并行、`defer` 恢复变量 |
| H10 | 取消：客户端断开（请求 ctx 取消，fake LLM 阻塞至 `<-ctx.Done()` 返回 `ctx.Err()`）→ 响应 HTTP 499、`code=49901`（若连接已断则只断言 handler 未 panic 且无 500 日志） |
| H9 | 回归：`go test -tags sqlite_fts5 ./internal/...`、`-race`（server 相关）、build、vet；E2E schema 仍 38；`TestBuilderWiringAndNoRoutes` 通过（断言恰有两条 `/api/builder/` 路由） |

## 6. 风险与回滚

| 风险 | 影响 | 缓解 |
|---|---|---|
| 误发布 | 记录按错误定义校验 | 生成/发布分离；发布必须显式 versionId 且仅 validated |
| LLM 费用被刷 | 成本 | 每用户 5 次/分钟；需求 ≤4000 runes、体 ≤32KiB；功能不可用不计数 |
| 上游挂起占连接 | goroutine/连接耗尽 | handler 内 90s `context.WithTimeout` → 504 |
| 上游错误或模型输出泄露 | 凭据/隐私 | 固定错误文案；attempts/模拟错误只回请求者本人；不落库不记日志 |
| 既有测试被新路由打破 | 回归失败 | 同提交更新 `TestBuilderWiringAndNoRoutes` |

**回滚**：删除 `builder_http.go` 与测试，撤销 routes/codes 改动、`Server.builderLimiter` 字段并恢复 `TestBuilderWiringAndNoRoutes` 原断言；已落库的草案、domain events 与 HTTP 审计记录保留（无删除接口，不影响记录解析），撤销后不可再经 HTTP 触发生成/发布。

## 7. 待确认

无（第 3 轮设计审查先进行，实施另授权）。
