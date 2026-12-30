# AI Builder HTTP 入口（P3-2b）详细设计 V1.1 第 2 轮独立设计审查报告

## 首屏摘要（面向人）

- **一句话结论**：**FAIL**（1 项 BLOCKING：B-01 新增错误码 `CodeBuilderUpstreamError = 50202` 与既有 `CodeAIInvalidOutput = 50202` 撞码，按设计向 `errMsgMap` 注册两项会产生 Go 编译级重复键错误，且线上 50202 语义冲突）。
- **当前状态**：`DEL-283` 第 2 轮独立设计审查完成（仅静态只读核对与只读命令；未修改任何源码、测试、配置、设计文档、Manifest 或 STAGES.md，仅创建本报告文件）；`DEL-281` V1.1 的 B-01/B-02 均已实质关闭，但新引入的错误码冲突使设计暂不可进入实施授权。
- **关键要点**：
  1. **第 1 轮 B-01 已关闭**：`builder_adapter_test.go` 已纳入 §1.1/§4 文件边界，§5 H9 要求 `TestBuilderWiringAndNoRoutes` 改为断言恰有两条 `/api/builder/` 路由；全仓核查无其他测试依赖“无 builder 路由”（仅该文件 `builder_adapter_test.go:180-182` 一处）。
  2. **第 1 轮 B-02 已关闭**：§3.1 步骤 5 在 handler 内 `context.WithTimeout(..., builderUpstreamTimeout)`（包级 `var`，默认 90s，同 `aipet.go:49` 注入法）；`builder.go:78-81` 在上游失败且 `ctx.Err()!=nil` 时原样返回 `ctx.Err()`，`context.DeadlineExceeded → 504` 分支可达；`cmd/workbench/main.go:27` 确无读写超时配置，§6 已不再依赖 HTTP 超时。
  3. **N-01~N-11 处理总体合理**：N-02/N-04/N-05/N-06/N-08/N-10/N-11 已按建议落到 V1.1 文本；N-03 只补了 499 行为但未补取消分支测试；N-07 仍有轻微行号漂移；N-09 第二用户/ID 构造细节仍偏简；此外发现 1 处新的内部不一致（§3.5“请求非法不消耗额度”与 §3.1 限流位置矛盾）列为 N。
  4. **安全边界成立**：生成不发布、发布要求 `validated` 版本（`service.go:188-190`）、owner 隔离复用 `org_id AND user_id` 查询、上游/模型输出不回显且不进审计/日志（`audit.go:83-108` 只取键名）；限流计数位置与读体/审计复位交互经源码核对可用（`audit.go:88-95`）。
  5. **关键阻断**：`codes.go:39` 已有 `CodeAIInvalidOutput = 50202`，设计 §1.1/§3.4/§4/首屏要求的 `CodeBuilderUpstreamError = 50202` 与 `errMsgMap` 字典项会触发编译失败并破坏既有桌宠 50202 契约。

> 文档类型：`DESIGN_REVIEW`
> Deliverable ID：`DEL-283`
> Stage：`2026-12-30_ai-builder-http` / Task ID：`TASK-001`
> 日期：2026-12-30
> 审查对象：`DEL-281` V1.1（`DESIGN_AI_BUILDER_HTTP.md`，165 行）
> 本轮结论：**FAIL**（1 项 BLOCKING；12 项 NON-BLOCKING）

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-283` |
| Stage | `2026-12-30_ai-builder-http` |
| Task ID | `TASK-001` |
| 日期 | 2026-12-30 |
| 文档类型 | `DESIGN_REVIEW`（第 2 轮独立设计审查） |
| 审查对象 | `DEL-281` AI Builder HTTP 入口详细设计 V1.1（`DESIGN_AI_BUILDER_HTTP.md`，165 行） |
| 上轮结论 | `DEL-282` 第 1 轮审查 FAIL（B-01、B-02 + N-01~N-11） |
| 范围决策 | `DEL-280` / `DEC-20261230-001`（HTTP 开放「生成草案 + 显式发布」） |
| 仓库基线 | `/data/workspace/workbench` @ `f0055a7`（工作树仅本阶段治理文档未提交） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer（非 Designer/Implementer），仅依据只读设计/决策/源码独立审查；未修改任何源码、测试、配置、既有文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或实施授权。 |

---

## 方法与限制

1. **静态只读核对**：对照 V1.1 §1~§7、`DEC-20261230-001` 与源码：`internal/server/{builder_adapter.go,builder_adapter_test.go,routes.go,auth.go,response.go,codes.go,aichat.go,aipet.go,aipet_ratelimit.go,audit.go,server.go,aijob_agent.go,middleware.go}`、`internal/builder/{builder.go,prompt.go}`、`internal/business/{definition.go,service.go,store.go}`、`internal/db/{business_objects.go,migrations/000038_business_objects.up.sql}`、`internal/config/config.go`、`cmd/workbench/main.go` 及测试夹具（`handler_test.go`、`execution_shadow_test.go`、`audit_test.go`、`aipet_test.go`）。
2. **只读命令**：`git log`/`git status`、`grep`、`go doc github.com/kataras/iris/v12.StatusClientClosedRequest`、在 Go module cache 只读检索 iris v12.2.11 状态码常量；未运行测试/构建，未修改任何源码或文档（仅创建本报告）。
3. **限制**：不验证尚未编写的实现行为；不评价 UI、Prompt 质量。结论基于 V1.1 文本的可实现性、可编译性、安全边界、语义一致性与测试可执行性。

---

## 审查对象版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest | `.project-execution/stages/2026-12-30_ai-builder-http/MANIFEST.md` | V2（`DEL-281` V1.1 SUBMITTED；`DEL-282` VERIFIED） |
| 详细设计（受审） | `.project-execution/stages/2026-12-30_ai-builder-http/design/DESIGN_AI_BUILDER_HTTP.md` | `DEL-281` V1.1（165 行） |
| 第 1 轮审查 | `.project-execution/stages/2026-12-30_ai-builder-http/review-reports/DESIGN_REVIEW_AI_BUILDER_HTTP.md` | `DEL-282` |
| 范围决策 | `.project-execution/stages/2026-12-30_ai-builder-http/decisions/DECISION_RECORD_BUILDER_HTTP_SCOPE.md` | `DEL-280` / `DEC-20261230-001` |
| 依赖实现 | `internal/server/builder_adapter.go`、`internal/builder/*.go`、`internal/business/*.go` | `f0055a7` |

---

## 第 1 轮问题关闭核对

| 编号 | 结论 | 核对证据 |
|---|---|---|
| B-01（旧） | **已关闭** | §1.1:32、§4:134 纳入 `internal/server/builder_adapter_test.go`（更新 `TestBuilderWiringAndNoRoutes` 路由断言）；H9:149 要求该测试断言恰有两条 `/api/builder/` 路由。源码仅 `builder_adapter_test.go:177-182` 存在“无 builder 路由”断言，其余测试无此约束；路由 `/api/builder/business/drafts` 与 `/api/builder/business/{defId}/publish` 注册后该断言必然需要更新，设计已覆盖。 |
| B-02（旧） | **已关闭** | §3.1:75 用 `context.WithTimeout(ctx.Request().Context(), builderUpstreamTimeout)`，§3.5:128 包级 `var` 默认 90s 可注入；`internal/builder/builder.go:78-81` 在 `ctx.Err()!=nil` 时原样返回 `ctx.Err()`，故 `DeadlineExceeded → 504`（§3.4:114）可达；`cmd/workbench/main.go:27` 确无 `ReadTimeout/WriteTimeout`，§6 已改为 handler 内 90s 上限；H8:148 覆盖超时路径。 |
| N-01 | **部分关闭（引出新 B-01）** | 独立 `CodeBuilderConflict=40903`、`CodeBuilderInvalid=42201` 与既有码不冲突（`codes.go:48-49` 仅 40901/40902；无 422xx）；但 `CodeBuilderUpstreamError=50202` 与 `codes.go:39` `CodeAIInvalidOutput=50202` 撞码（见 B-01）。顶层 `codes.go:37,44` 注释仍带“桌宠行为 AI”，V1.1 未处理。 |
| N-02 | 已关闭 | §3.4:121 `ErrChecksumMismatch`/其他统一 500 固定文案，日志只记类别不记 err 文本（注意 `serverError` 会记 err，见 N-10 本轮）。 |
| N-03 | 部分关闭 | §3.4:111 明确 `context.Canceled` 主动写 499 且不调用 `serverError`；但 H1~H9 无取消分支用例（本轮 N-03）。 |
| N-04 | 已关闭（细节见本轮 N-09） | §3.2:84 发布复用 `readBuilderBody`（≤32KiB、超限 413、非法 JSON 400 `CodeInvalidJSON`），缺 `versionId` → 400 `CodeInvalidParam`。 |
| N-05 | 已关闭 | §3.1:73 超限 413 对齐 `aipet.go:261-264`；`readBuilderBody` 独立实现，不经过无上限的 `readJSON`（`server.go:962-968`）；审计探测复位逻辑（`audit.go:88-95`）经核对不影响 handler 的 `LimitReader(max+1)` 判长。 |
| N-06 | 已关闭 | 首屏:10 与 §3.3:103-105 已改为“不回显模型原始回复”；`attempts[].error`（≤512B，`builder/prompt.go:13` `maxAttemptErrBytes=512`）与 simulation 错误只回请求者本人、不落库不记日志；`appendBuilderDrafted`（`builder_adapter.go:131-152`）不含需求原文与模型输出。 |
| N-07 | 部分关闭 | §2:50 `auth.go:201,211` 符号顺序已修正（201 `currentUserID`、211 `currentOrgID`）；仍有轻微行号漂移（本轮 N-07）。 |
| N-08 | 已关闭 | §3.1:71 步骤 1 先检查 `!s.builderEnabled || s.business == nil` → 404，步骤 2 AI 未配置 → 503，两者均在限流计数前；§3.2:84 发布 `s.business == nil || !s.business.Enabled()` → 404 且不要求 AI；与 `newBuilderEnabled`（`builder_adapter.go:48-50`，nil-safe）一致。 |
| N-09 | 大部分关闭（残余细节见本轮 N-06） | §5:137 明确 `irishttptest.New(t, srv.App())`、`createUser` 取 token、`newExecutionShadowTestServer` 取 db/secret；H7 明确默认夹具审计开启并像 `audit_test.go:30-64` 查询；H6 明确 `allow` 注入 now；H3 第二用户构造方式未写明。 |
| N-10 | 已关闭 | §3.4:123 列为已知行为；H2:142 补“重名新建（第二次同名生成）→ 409 `CodeBuilderConflict`”，经 `000038_business_objects.up.sql:13` `UNIQUE(org_id,user_id,name)` + `business_objects.go:41-49,81-96` 核实可构造。 |
| N-11 | 已关闭 | §6:161 回滚措辞明确已落库草案、domain events、HTTP 审计记录保留。 |

---

## 发现清单

### BLOCKING

#### B-01 `CodeBuilderUpstreamError = 50202` 与既有 `CodeAIInvalidOutput = 50202` 撞码，按设计注册字典项会产生编译错误并破坏线上错误契约

- **证据**：
  - `internal/server/codes.go:37-39`：
    ```go
    // 502 上游/模型响应错误（桌宠行为 AI）
    CodeAIUpstreamError = 50201 // 上游 AI 网关请求失败
    CodeAIInvalidOutput = 50202 // 上游 AI 返回不符合约定 JSON schema
    ```
  - 设计首屏:11、§1.1:31、变更记录:18、§3.4:120、§4:134 均要求新增 `CodeBuilderUpstreamError = 50202`，且 §4:134 要求 `codes.go`（3 常量 + 3 字典项）——即在 `errMsgMap`（`codes.go:53-85`）中同时保留 `CodeAIInvalidOutput: "AI invalid response"` 与 `CodeBuilderUpstreamError: "..."`。两者作为未类型化整型常量取值相同，Go 的 map 字面量重复常量键是**编译错误**（`duplicate key CodeAIInvalidOutput in map literal`）。
  - 即便绕过字典（如仅写常量不写字典项，违反 §4），也会出现同一 `code=50202` 同时表示桌宠“AI 输出非法”与 Builder“上游生成失败”的线上语义冲突，既有 `aipet_test.go:472-488` 对 `CodeAIInvalidOutput` 的断言与客户端按码分流都会被破坏；`codes.go` 注释本身就要求编码规则为 `HTTP 状态码 * 100 + 序号`，502 段已占用 `50201`/`50202`。
- **影响**：按 V1.1 §4 实施后 `internal/server` 包无法编译；设计无法进入实施。
- **建议**：改为未占用的 `502` 序号（如 `CodeBuilderUpstreamError = 50203`），同步更新首屏:11、变更记录、§1.1:31、§3.4:120、§4:134 与 H5:145；实施前可用 `grep` 确认 50203/42201/40903 全仓无占用（当前 42201、40903 均未占用）。

---

### NON-BLOCKING

#### N-01 §3.5“请求非法不消耗限流额度”与 §3.1 的限流位置矛盾

- **证据**：§3.1:70-77 步骤顺序为 1(404) → 2(503) → 3(`readBuilderBody`) → 4(限流) → 5(WithTimeout) → 6(`BuildBusinessDraft`)，而参数校验（空 requirement / 新建缺 name / 未知 gateway → `builder.ErrInvalidInput`）发生在 `BuildBusinessDraft`（`builder_adapter.go:74-80`、`builder.go:65-68`）即步骤 6，已晚于步骤 4 计数；§3.5:129 却写“功能不可用或请求非法不消耗额度”。
- **后果**：400 参数错误（如手误 gateway）会消耗每分钟 5 次的配额；413/非法 JSON 不消耗（步骤 3 早于限流）确实成立。
- **建议**：二选一并同步文本与 H 用例：① 修正 §3.5 表述为“404/503/413/非法 JSON 不消耗；参数校验失败（400 `CodeInvalidParam`）发生在计数后”；② 或在 handler 内前置与 `BuildBusinessDraft` 等价的轻量静态校验（gateway 存在、name/requirement 非空且 ≤4000 runes）再计数，并补测试。若选 ①，注意首屏:10 的“功能不可用（404/503）不消耗”仍准确。

#### N-02 `context.Canceled` 行把实现说明写在 `msg` 列，且 499 与业务码编码规则不一致

- **证据**：§3.4:111 表格 `msg` 列写“客户端可能已断开，写失败忽略；不调用 `serverError`”，未定义实际响应 `msg`（`writeFail`/`writeFailMsg` 需要文案）；HTTP 499 配 `CodeInvalidParam=40002` 违反 `codes.go:5` 的“HTTP 状态码 * 100 + 序号”约定。另核对 iris v12.2.11：`StatusClientClosedRequest` 不存在，但 `iris.StatusTokenRequired = 499` 存在（`aliases.go:730`，名称语义不符），设计选择字面量 499 可行（`writeJSON` 仅 `ctx.StatusCode(status)`，`server.go:957-960`）。
- **建议**：明确 499 的固定 `msg`（如 "client closed request"）或说明空响应体的具体写法；确认是否使用字面量 499（推荐）并在报告中注明它与 `StatusTokenRequired` 同值但语义不同。

#### N-03 缺少 `context.Canceled → 499` 的测试用例（第 1 轮 N-03 遗留）

- **证据**：§3.4 新增 499 行为，但 §5 H1~H9 无取消分支用例；H8 仅覆盖超时 504。
- **建议**：加一条 handler 级用例：用 `httptest.NewRequest(http.MethodPost, ...)` + `WithContext(canceledCtx)`（或让 fake LLM 阻塞到 ctx 取消后由测试取消 client ctx）经 `srv.App().ServeHTTP` 断言状态 499、响应体为固定文案、无 `serverError` 日志，并说明审计中间件会记下 `status=499`（`audit.go:126-137` 读取 `ctx.GetStatusCode()`）属于预期。

#### N-04 H8 的 fake LLM 写法若按“返回 ctx.Err()”直译会得到非 504，存在测试不稳定

- **证据**：`scriptedLLM.Round`（`builder_adapter_test.go:32-43`）不读取 ctx；若 fake 在调用瞬间直接返回 `ctx.Err()`，此时 `ctx.Err()==nil`，会返回空内容/nil 错误，经 3 次尝试得到 422 `ErrNoValidDraft`（或返回非 nil 得到 502），不是 504。只有 `<-ctx.Done(); return "", ctx.Err()` 才能稳定走到 `builder.go:78-81` 的 `DeadlineExceeded`。此外 `builderUpstreamTimeout` 是包级变量，H8 临时改写要求该测试不得 `t.Parallel()` 且 `defer` 恢复。
- **建议**：H8 明确写“fake LLM 阻塞 `<-ctx.Done()` 后返回 `ctx.Err()`”，并注明测试串行、`defer` 恢复 `builderUpstreamTimeout`。

#### N-05 H5“AI 未配置 → 503 且不消耗限流额度”的断言方式未写明

- **证据**：H5:145 只写期望结果，未说明如何观测“未消耗额度”。`newExecutionShadowTestServer`（`execution_shadow_test.go:24-47`）在 `New` 时固定配置；要验证“503 不计数后仍可正常生成”，需测试内改写 `srv.cfg.AI.Chat.Gateways` 或读取 `srv.builderLimiter` 内部状态（同包测试可行）。
- **建议**：写明步骤，例如先以未配置 AI 的夹具连发 6 次（均 503），随后在测试内恢复 `srv.cfg.AI.Chat.Gateways` 并断言 5 次生成成功、第 6 次 429；或直接断言 `srv.builderLimiter.entries` 为空。

#### N-06 H2/H3 直接调用 `business.Service` 所需的 orgID/userID 获取方式未写明

- **证据**：`createUser`（`handler_test.go:66-84`）只返回 token，不返回 userID/orgID；`createTestOrgUser`（`aichat_test.go:56-70`）只返回整数 id，不返回 token。H2:142 的“直接 `business.Service` 构造已发布定义 + 新 SaveDraft”与 H3:143 的“跨用户 definitionId/defId”都需要与 HTTP token 匹配的 orgID/userID，或构造另一用户的定义。
- **建议**：写明获取方式（如调用 `/api/me` 或 `/api/login` 响应中的 `userId/orgId`，或新增本地 helper 同时返回 id 与 token），并说明 H2 是复用 H1 的服务器/定义还是独立重建（“用 H1 返回的 `definition.id`”暗示连续流程，需防跨用例状态耦合）。

#### N-07 剩余行号漂移（轻微）

- **证据**：
  - §2:47 写 `service.go:180-192`，`Publish` 实际为 180-197（`status != validated` 判定在 188-190，发布调用在 196）。
  - §2:52 写 `aipet.go:252-268`，`readPetThinkBody` 整体为 251-270（核心判长 256-264）。
  - §2:56 写 `audit.go:36-78,82-108`，实际 `auditHTTPMiddleware` 为 33-60、`shouldAuditHTTP` 为 63-78、`jsonBodyKeys` 为 83-108。
- **建议**：实施/后续文档顺手修正；不影响语义与实现。

#### N-08 响应 DTO 缺少 JSON tag 约定，`attempts[].N` 字段名未定义

- **证据**：§3.3:99 `type builderAttemptDTO struct { N int; Error string }` 未写 JSON tag；§3.3 标题称“camelCase，显式映射”，§3.3:105 与 H5:145 只约定 `attempts[].error` 字段，未约定 `N` 的对外字段名（`n` / `attempt` / 省略）。
- **建议**：在 §3.3 写明各 DTO 的完整 `json` tag（例如 `N` → `"n"`、`Error` → `"error"`，definition 的 `currentVersionId` 等），并让 H1/H5 按该契约断言。

#### N-09 发布接口 `versionId` 仅做了“缺失”判断，未定义空白串与 trim

- **证据**：§3.2:83-84 写 `versionId` 必填、缺 → 400 `CodeInvalidParam`，但未说明 `""` 与 `"   "` 的处理；`Publish`→`currentVersion`（`service.go:130-132`）把 `versionID == ""` 当成“取 `CurrentVersionID`”，这是危险的默认行为：若 handler 未拦截空 `versionId` 或仅做非空检查，空串发布将静默发布当前版本（通常被其他用例覆盖，但契约应显式禁止）。
- **建议**：明确 handler 对 `strings.TrimSpace(req.VersionID) == ""` 返回 400 `CodeInvalidParam`（固定文案），并在 H2/H4 覆盖空白串；`defId` 也做 TrimSpace。

#### N-10 500 分支“只记类别”与现有 `serverError` 语义冲突，需明确禁止复用；其他错误分支日志规范缺失

- **证据**：`response.go:42-46` 的 `serverError` 会把 `err` 自动作为 `"err"` 字段写入 `slog.Error`；§3.4:121 要求 500 分支“`slog.Error` 只记错误类别，不记 err 文本”，§3.4:111 也仅对 499 说“不调用 `serverError`”。若实现者沿用 `serverError`，会记录 err 文本（如校验和错误、DB 错误细节）。
- **建议**：§3.4 明确“所有错误分支均不使用 `serverError`”；500 分支用 `slog.Error("builder http failed", "category", ...)` 且不附 err/请求字段；502/504/422 可记录无内容字段的 `slog.Warn`（stage/category），禁止记录 requirement、sampleJson、attempts、上游文本、模型输出。

#### N-11 `codes.go` 既有 50201/50401 注释“桌宠行为 AI”未随 N-01 更新

- **证据**：`codes.go:37,44` 注释仍限定桌宠；V1.1 变更记录:18 与 §4:134 只写新增 3 常量 + 3 字典项，未提注释更新（第 1 轮 N-01 建议可选项）。
- **建议**：若 `codes.go` 已在修改范围内，顺手更新注释为“上游/模型 AI 调用”避免后续误解；或明确不改。

#### N-12 审计与日志的额外暴露面复核结论（非缺陷，记录供实施对照）

- **证据**：`audit.go:83-108` 只记录 JSON 顶层键名（≤20 个），不存值；H7 断言成立。`loggingMiddleware`（`middleware.go:53-77`）只写 path/status，不写 body。`readBuilderBody` 与 `audit.go:88-95` 的 body 复位交互正确：≤64KiB 复位为完整副本；>64KiB 用 `MultiReader(前缀, 剩余流)` 还原，handler 的 `LimitReader(body, 32KiB+1)` 仍能判定超限并返回 413。无需改 `audit.go`。
- **建议**：保持即可；H7 建议额外断言 `fields` 只含键名且 `detail` 不含 requirement 值（与 `audit_test.go:52-62` 同法）。

---

## 结论与是否可进入实施

- **整体结论**：**FAIL**（**1 项 BLOCKING**：B-01；12 项 NON-BLOCKING：N-01~N-12）。
  - **已确认通过**：第 1 轮 B-01、B-02 均已实质关闭；N-02/N-04/N-05/N-06/N-08/N-10/N-11 已闭合；生成/发布分离、owner 隔离（`org_id AND user_id`）、`validated` 发布约束、上游/模型输出泄露边界（固定文案 + attempts 仅回请求者 + 审计只记键名）、限流计数与读体/审计交互、`builderUpstreamTimeout` 注入与 504 可达性、H1~H9 在补齐 N-04/N-05/N-06 细节后可执行；文件边界未漏必改文件（`builder_http.go`、`builder_http_test.go`、`routes.go`、`server.go`、`codes.go`、`builder_adapter_test.go`、`CHANGELOG.md`、治理文档）。
  - **阻断项**：B-01 错误码 `50202` 与 `CodeAIInvalidOutput` 撞码（编译失败 + 契约冲突）。
- **是否可进入实施**：**暂不可**；请 Designer 修订 V1.1 → V1.2 至少修正 B-01（建议 `CodeBuilderUpstreamError = 50203` 并同步首屏/§1.1/§3.4/§4/H5），建议一并处理 N-01、N-03、N-04、N-09 等低成本 N 项，再发起新一轮独立设计审查。**本审查结论不代表用户批准、验收或实施/提交授权。**
- **声明**：本次仅静态审查与只读命令，未修改任何源码、测试、配置、设计文档、Manifest、STAGES.md 或既有报告，仅创建本报告文件 `DESIGN_REVIEW_AI_BUILDER_HTTP_ROUND2.md`（`DEL-283`）。Manifest 中 `DEL-283` 的登记与版本号由 Maintainer 后续按治理流程更新。
