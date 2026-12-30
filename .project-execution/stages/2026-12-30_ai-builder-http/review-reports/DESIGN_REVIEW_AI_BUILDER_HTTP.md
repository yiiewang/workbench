# AI Builder HTTP 入口（P3-2b）详细设计 V1 第 1 轮独立设计审查报告

## 首屏摘要（面向人）

- **一句话结论**：**FAIL**（2 项 BLOCKING：B-01 既有测试将被新增路由直接打破且文件边界未纳入修改；B-02 同步生成请求无任何超时边界，“依赖既有 HTTP 超时”与仓库现状不符且 504 分支实际不可达）。
- **当前状态**：`DEL-282` 第 1 轮独立设计审查完成（仅静态只读；未修改任何源码、测试、配置、设计文档、Manifest 或 STAGES.md，仅创建本报告文件）；`DEL-281` V1 需修订并复审后再进入实施授权。
- **用户需要做什么**：退回 Designer 修订 V1（至少 B-01/B-02），修订后可发起第 2 轮独立设计审查；本结论不代表用户批准、验收或实施授权。
- **关键要点**：
  1. **事实核对基本通过**：`writeFailData` 存在（`response.go:35`）；`CodeTooManyRequests=42901`、`CodeAIUpstreamError=50201`、`CodeAIUpstreamTimeout=50401`、`CodeTaskConflict=40901`（`codes.go:32,38,45,48`）；`currentUserID:201`/`currentOrgID:211`；`aichat.go:39-42` AI 未配置 503；`aipet.go:256` `io.LimitReader(..., max+1)`；`audit.go:83-108` 只取顶层键名；`irishttptest` 与 `createUser(t,d,secret,...)` 先例存在。
  2. **错误映射包装链成立**：`BuildBusinessDraft` 返回的哨兵均为直接返回（`builder.go:78-81,97`、`service.go`、`business_objects.go:41-48`），`errors.Is` 可命中；重名由 `000038_business_objects.up.sql:13` `UNIQUE(org_id,user_id,name)` + `mapBusinessErr`（`business_objects.go:41-48`）确实映射为 `business.ErrVersionConflict`；`Publish` 对非 `validated` 版本返回 `ErrInvalidTransition`（`service.go:188-190`、`business_objects.go:201-203`）。
  3. **安全边界基本成立**：owner 隔离复用 P3-1 `GetDefinition`/`Publish` 的 `org_id AND user_id` 查询；生成不调用 `Publish`、发布必须显式 `versionId`；审计中间件只记录字段键名（不记录 requirement 值）；`llmGenerator` 已丢弃上游原始错误（`builder_adapter.go:41-44`），不会经 `ErrGenerate`/500 透传；`ErrNoValidDraft` 的 `attempts[].error` 仅回请求者本人且设计声明不落库/不记日志。
  4. **关键缺口**：B-01、B-02（见下）；另有 N-01~N-11 为语义/表述/测试细节类 NON-BLOCKING。

> 文档类型：`DESIGN_REVIEW`
> Deliverable ID：`DEL-282`
> Stage：`2026-12-30_ai-builder-http` / Task ID：`TASK-001`
> 日期：2026-12-30
> 审查对象：`DEL-281` V1（`DESIGN_AI_BUILDER_HTTP.md`，150 行）
> 本轮结论：**FAIL**（2 项 BLOCKING；11 项 NON-BLOCKING）

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-282` |
| Stage | `2026-12-30_ai-builder-http` |
| Task ID | `TASK-001` |
| 日期 | 2026-12-30 |
| 文档类型 | `DESIGN_REVIEW`（第 1 轮独立设计审查） |
| 审查对象 | `DEL-281` AI Builder HTTP 入口详细设计 V1（`DESIGN_AI_BUILDER_HTTP.md`，150 行） |
| 范围决策 | `DEL-280` / `DEC-20261230-001`（HTTP 开放「生成草案 + 显式发布」） |
| 上游依赖 | P3-2 `DEL-270/271`（`internal/server/builder_adapter.go`、`internal/builder`）；P3-1 `business.Service`（`internal/business/*.go`） |
| 仓库基线 | `/data/workspace/workbench` @ `f0055a7`（工作树仅本阶段治理文档未提交） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer（非 Designer/Implementer），仅依据只读设计/决策/源码独立审查；未修改任何源码、测试、配置、既有文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或实施授权。 |

---

## 方法与限制

1. **静态只读核对**：逐节对照设计 §1~§7 与 `DEC-20261230-001`，核对 `builder_adapter.go`、`internal/builder/*.go`、`internal/business/{service,definition,store}.go`、`internal/db/business_objects.go`、`000038_business_objects.up.sql`、`internal/server/{routes,auth,response,codes,aichat,aipet,aipet_ratelimit,audit,middleware,server,ai}.go`、`cmd/workbench/main.go`、测试夹具（`handler_test.go`、`execution_shadow_test.go`、`builder_adapter_test.go`、`audit_test.go`、`aipet_test.go`）。
2. **只读命令**：`git log`/`git status`、`grep`/`sed` 读取源码、`wc -l`；未运行测试/构建（未授权写操作），未修改任何源码或文档（仅创建本报告）。
3. **限制**：不验证尚未编写的实现行为；不评价 UI、Prompt 质量。结论基于 V1 文本的可实现性、安全边界、语义一致性与测试可执行性。

---

## 审查对象版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest | `.project-execution/stages/2026-12-30_ai-builder-http/MANIFEST.md` | V1（`DEL-280` ACCEPTED、`DEL-281` V1 SUBMITTED；`DEL-282` 未登记） |
| 详细设计（受审） | `.project-execution/stages/2026-12-30_ai-builder-http/design/DESIGN_AI_BUILDER_HTTP.md` | `DEL-281` V1（150 行） |
| 范围决策 | `.project-execution/stages/2026-12-30_ai-builder-http/decisions/DECISION_RECORD_BUILDER_HTTP_SCOPE.md` | `DEL-280` / `DEC-20261230-001` |
| 依赖实现 | `internal/server/builder_adapter.go`、`internal/builder/*.go`、`internal/business/*.go` | `f0055a7`（P3-2 已提交） |
| 格式参考 | `.project-execution/stages/2026-12-29_ai-builder/review-reports/DESIGN_REVIEW_AI_BUILDER.md` | `DEL-271` |

---

## 发现清单

### BLOCKING

#### B-01 既有测试 `TestBuilderWiringAndNoRoutes` 明确断言路由表不含 `builder`，新增两条路由会使其必失败，但设计 §4 文件边界未纳入该测试修改

- **证据**：
  - `internal/server/builder_adapter_test.go:177-182`：
    ```go
    func TestBuilderWiringAndNoRoutes(t *testing.T) {
        srv, _, _, _ := newExecutionShadowTestServer(t, nil)
        assert.True(t, srv.builderEnabled)
        for _, r := range srv.App().GetRoutesReadOnly() {
            assert.NotContains(t, strings.ToLower(r.Path()), "builder")
        }
    ```
  - 设计 §1.1:28 要求在 `routes.go` 注册 `/api/builder/business/drafts` 与 `/api/builder/business/{defId}/publish`；路由路径均含 `builder`，该循环断言将直接失败。
  - 设计 §4:120-122 仅列明修改 `routes.go`、`server.go`、`codes.go`、`CHANGELOG.md` 与治理文档，新增 `builder_http.go`/`builder_http_test.go`，**未列**修改 `internal/server/builder_adapter_test.go`；H8:135 又要求 `go test -tags sqlite_fts5 ./internal/...` 全部通过。按设计文件边界实施必然出现可复现的测试失败，且该旧断言与新契约（P3-2 的“无 HTTP 路由”已被 P3-2b 范围决策取代）直接冲突。
- **影响**：实施完成后 `internal/server` 包回归失败；实施者若自行改测试则超出设计声明的文件边界，若不改则违反 H8 验收。
- **建议**：在 §4 文件边界与 §5 明确把更新 `builder_adapter_test.go` 纳入本阶段（例如删除/改名 `TestBuilderWiringAndNoRoutes` 中的“无 builder 路由”断言，改为断言两条新路由已注册且仅存在于 `registerAIAPIRoutes`，保留 `builderEnabled`/`newBuilderEnabled`/nil-safe `BuildBusinessDraft` 断言），并说明这是对 P3-2 临时“无路由”约束的合法变更。

#### B-02 同步生成请求没有超时边界；“依赖既有 HTTP 超时”与仓库现状不符，`context.DeadlineExceeded`/504 分支实际不可达，存在长连接/goroutine 占用风险

- **证据**：
  - 设计首屏:12 与 §6:144 以“同步请求可能耗时数十秒（最多 3 次 LLM 调用），依赖既有 HTTP 超时与客户端等待”作为风险缓解；§3.4:107 映射 `context.DeadlineExceeded → 504 CodeAIUpstreamTimeout`。
  - 现状：`cmd/workbench/main.go:27` 使用 `app.Run(iris.Addr(addr), iris.WithoutServerError(iris.ErrServerClosed))`，未配置任何 `ReadTimeout`/`WriteTimeout`/`IdleTimeout`（全仓 `grep` 无结果）；`internal/server/ai.go:198-205` 明确注释 `aiClient` “不设整体超时（流式长连接），仅设拨号/TLS/头超时”；仓库内没有会让 `ctx.Request().Context()` 以 `DeadlineExceeded` 结束的中间件。
  - 对照先例：`aipet.go:202` 为上游调用显式套 `context.WithTimeout(ctx.Request().Context(), petThinkUpstreamTimeout)`；`aichat.go:81,153` 使用 `aiRunTimeout`/`aiStreamTimeout`。本设计 §3.1:67 直接写 `s.BuildBusinessDraft(ctx.Request().Context(), ...)`，未创建任何 deadline。
  - `builder.Build` 仅在 `ctx.Err()!=nil` 时原样返回 `ctx.Err()`（`builder.go:76-81`）；无 deadline 时上游卡住不会触发 `DeadlineExceeded`，只会长期阻塞 handler。
- **影响**：已认证用户可在限流允许的请求数内打开不返回的同步请求并长期占用连接/goroutine（限流只限制频率、不限制并发与持续时间）；“504 上游超时”分支在生产中基本不可达，对应错误契约名存实亡；与设计自述的缓解措施矛盾。
- **建议**：在 handler 内为生成请求创建明确上限的子 context（如 `ctx, cancel := context.WithTimeout(ctx.Request().Context(), builderRequestTimeout)`，常量按最多 3 次 LLM 调用预算定义，例如 120s，并在文档写明取值与调整方式），把该 ctx 传给 `BuildBusinessDraft`（同时覆盖 LLM 与 DB 调用），使 `DeadlineExceeded → 504` 真正可达；补充对应的超时/取消分支测试（或说明用可注入 timeout 的测试方式）；修正 §6 风险表“依赖既有 HTTP 超时”的表述。

---

### NON-BLOCKING

#### N-01 发布接口复用 `CodeTaskConflict(40901)` 语义不匹配，`CodeAIUpstreamError`/`CodeAIUpstreamTimeout` 注释仍限定桌宠

- **证据**：`codes.go:48` `CodeTaskConflict = 40901 // 任务乐观锁冲突（baseRevision 落后于服务端 revision）`，`codes.go:83` 默认文案 `Task conflict: outdated baseRevision, server copy returned`；既有任务冲突响应通过 `writeFailData` 返回服务端副本（`server.go:638`），`handler_test.go:336` 也与任务冲突绑定。设计 §3.4:103-104 将发布不可发布/重名/版本冲突全部映射到 `CodeTaskConflict`，仅用 `writeFailMsg` 覆盖文案，码表语义仍指向任务乐观锁。另 `codes.go:38,45` 注释把 50201/50401 标为“桌宠行为 AI”。
- **建议**：`codes.go` 本就要改（新增 42201），建议同时新增独立 `CodeBuilderConflict = 40903`（或 `CodeBusinessConflict`）并在字典登记，避免客户端按 40901 做任务刷新/副本处理；若坚持复用，至少在码表注释与设计 §3.4 记录该例外。顺手更新 50201/50401 的注释去掉“桌宠行为 AI”限定。

#### N-02 `business.ErrChecksumMismatch` 未在 §3.4 映射，将落入“其他 → 500”并写入 `serverError` 日志

- **证据**：`definition.go:25` 定义 `ErrChecksumMismatch`；`service.go:140-146` 在 `currentVersion`（`Publish`/`Validate`/`Simulate` 都会走）会对校验和/JSON 解析失败返回该错误；`business_objects.go:34-39` 也会返回。设计 §3.4 无该行，按“其他 → 500 + serverError”处理。错误文本 `business: checksum mismatch` 本身不敏感，但属于可预期的一致性错误而非未知内部错误。
- **建议**：显式映射（例如 409 固定文案“stored definition is corrupted/checksum mismatch”或 500 固定文案并记录），并在设计表中补充；同步考虑 `mapBusinessErr` 之外的其他 DB 原始错误在 `serverError` 中的日志字段不要附带用户输入。

#### N-03 `context.Canceled` “不写响应”在 iris 下会留下默认 200 状态与审计记录，且缺少测试

- **证据**：`audit.go:57-58` 在 `ctx.Next()` 之后调用 `writeHTTPAudit`，`audit.go:126` 读取 `ctx.GetStatusCode()`；iris 在 handler 未写响应时默认状态为 200。设计 §3.4:108 仅写“不写响应，仅 debug 日志”，未定义 debug 日志字段，也没有任何 H 用例覆盖取消/超时分支。
- **建议**：明确取消分支仅记录无序的安全字段（method/path/userID，禁止记录 requirement/attempts/上游文本）或不记录；可显式设置状态（如 499）或接受默认状态但同步说明审计 status 的语义；补一条 handler 级取消/超时映射测试（可结合 B-02 的子 ctx）。

#### N-04 发布接口的请求体读取方式、限长与错误码未定义

- **证据**：§3.2:72 只写请求 `{ "versionId": "..." }`（必填）与处理流程，未说明如何解码、非法 JSON/超长体返回什么；`readJSON` 是无上限 `io.ReadAll`（`server.go:962-968`），若实现者直接复用会带来与生成接口不一致的无界读。H4:131 仅要求“发布缺 versionId → 400”，未写 code。
- **建议**：明确发布接口也使用有界读取（例如 ≤4KiB/≤32KiB）并复用统一解码；明确非法 JSON → 400 `CodeInvalidJSON`、缺 `versionId` → 400 `CodeInvalidParam` 及固定文案；明确 `defId`/`versionId` trim 与空值处理。

#### N-05 超长请求体返回 400 与既有 `aipet` 先例的 413 不一致；须明确不复用 `readJSON`

- **证据**：设计 §3.1:65 选择“读体超限 → 400 `CodeInvalidParam`（request body too large）”，H4:131 断言 400；而先例 `aipet.go:256-263` 对超限返回 `413 StatusRequestEntityTooLarge`。另 `server.go:962-968` 的 `readJSON` 无长度上限，设计 §2:48 仅引用 `io.LimitReader` 先例但未明确禁止在生成 handler 中调用 `readJSON`；审计中间件会先探测最多 64KiB 并复位请求体（`audit.go:27,88-95`），实现时仍须在 handler 用 `LimitReader(max+1)` 判定原始字节长度后再 `json.Unmarshal`。
- **建议**：说明选择 400 而非 413 的理由（或对齐 413 并同步改 H4）；在 §3.1 明确“读取原始字节并用 `io.LimitReader(body, 32KiB+1)` 判定超限，不使用 `readJSON`”，并注明审计探测对请求体已复位、不影响该限长。

#### N-06 首屏“响应不回显 RawJSON 以外的模型输出”与 `attempts[].error` 语义冲突；`SimulationResult` 错误字段也可能包含模型/样本文本

- **证据**：设计首屏:10 称“响应不回显 `RawJSON` 以外的模型输出”，但 §3.3:92 已承认 `attempts[].error` 可能包含模型输出片段；`builder.go:94-95` 的 `Attempt.Error` 来自 `ParseDefinition` 错误摘要，`definition.go:146,151,178-179` 等错误文案通过 `%q` 引用模型给出的名称/枚举值；`BuildBusinessDraft` 在成功路径也会回填全部尝试（`builder_adapter.go:88,113`），因此“首败后成功”的 200 响应也会带失败尝试的 `error` 片段。另 `SimulateResult.DefinitionErrors/RecordErrors` 在 `definition.go:431-440` 会包含定义校验/样本校验错误文本。
- **建议**：修正首屏表述为“不回显模型原始回复全文；`version.definitionJson` 为 canonical 校验后定义；`attempts[].error` 与 `simulation.*Errors` 可能含截断的模型输出/用户样本片段，仅返回请求者本人且不落库不记日志”。实现时确保这些字段不进入 `slog`/审计/domain_events（与现有 `appendBuilderDrafted` 一致，`builder_adapter.go:131-152`）。

#### N-07 若干被引用行号/符号对应存在轻微漂移，不影响语义

- **证据**：§2:46 写 `auth.go:201,211` 对应 `currentOrgID/currentUserID`，实际 `auth.go:201` 是 `currentUserID`、`:211` 是 `currentOrgID`（符号对调）；§2:47 写 `aichat.go:38-41`，实际 `handleAIChat` 起于 38、AI 检查在 39-42；§2:50 写 `audit.go:82-97`，实际 `jsonBodyKeys` 为 83-108（键名收集在 100-107，值不记录结论正确）；§2:44 写 `service.go:180-192`，`Publish` 实际 180-197（store 发布调用在 196）。其他引用（`routes.go:101`、`aipet.go:256`、`response.go`、`aichat.go:39`）准确。
- **建议**：V1.1 顺带修正行号/符号顺序，避免实施/复审误读。

#### N-08 生成/发布在 `business` 禁用与 AI 禁用下的行为组合未完全对齐

- **证据**：设计 §3.2:72 选择 `business` 禁用时发布返回 404 `CodeNotFound`（理由是与“功能不存在”一致），而 AI 未配置在既有路由返回 503 `CodeAINotConfigured`（`aichat.go:39-42`）；§3.1 只先检查 AI，若 AI 启用但 `business` 禁用，生成会先解析请求体并消耗一次限流额度，再由 `BuildBusinessDraft` 返回 `builder.ErrDisabled`（`builder_adapter.go:71-73`）映射 404。该差异可接受但未在设计与测试中说明。
- **建议**：保留 404 选择但补充理由与“生成接口在 `business` 禁用时同样映射 404”的说明；将 `s.business.Enabled()`（或 `s.builderEnabled`）前置检查放在限流计数之前，并补测试（publish 在 AI 未配置时仍可用；business 禁用时两接口 404）。

#### N-09 测试夹具与 H1~H7 可执行性存在未写明的构造细节

- **证据**：
  - `newBuilderTestServer`（`builder_adapter_test.go:45-56`）只返回 `(*Server, orgID, userID)`，不返回 `db/secret/token`；`createUser`（`handler_test.go:66-84`）只返回 token，不返回 userID/orgID。HTTP 测试需改用 `newExecutionShadowTestServer`（返回 `srv,d,secret,dbPath`，`execution_shadow_test.go:24-47`）配置网关、替换 `srv.caps`（`newCapsTestRegistry`），再用 `createUser` 取 token。
  - H3 跨用户场景需在 DB 中构造另一用户的定义/获取另一用户 token；仅靠 `createUser` 的 token 无法直接得到 userID/orgID 来调用 `srv.business.CreateDraft`，需额外查询/构造（或先以 B 身份经 HTTP 生成后再清零 `llm.calls`）。
  - H7：默认测试夹具 `newExecutionShadowTestServer`/`setupTestServer` 中 `s.db != nil` 且 e2e guard 未启用、`shouldAuditHTTP` 对 POST `/api/builder/...` 返回 true（`audit.go:35-77`），审计实际开启，不应以“N/A”跳过；应像 `audit_test.go:30-64` 查询审计行并断言 `detail.fields` 含 `requirement` 键名而不含需求值。
  - H6 的 `builderRateLimiter.allow(now)` 可直接单测注入时间（同 `aipet_test.go:704-720`），但 HTTP 级窗口过期需 Server 上可注入时钟（设计未设 `builderNowFunc`），应按单测口径写清。
- **建议**：在 §5 补明 fixture/helper、第二用户构造方式、H7 必测审计实际开启、H6 时间注入范围；并补缺失映射测试：重名生成 → 409 `ErrVersionConflict`、`ErrDisabled` → 404、publish 在 AI 未配置下成功、`ErrInvalidTransition` 两种触发（发布 draft / 重复发布 published）。

#### N-10 重名错误在 LLM 调用之后才被发现，浪费配额与模型成本

- **证据**：`BuildBusinessDraft` 先调用 `builder.Build`（`builder_adapter.go:87-91`），再 `CreateDraft`（`:95`）；重名由 `business_definitions` 唯一约束在写入时暴露并映射为 `ErrVersionConflict`（`000038_business_objects.up.sql:13`、`business_objects.go:41-48,97-99`）。新建路径无法在 LLM 前判定重名，用户可能花掉一次生成配额与最多 3 次模型调用后得到 409。
- **建议**：接受为当前限制并在 §6 记录（或后续在 `business.Service` 增加按名称查询时前置校验）；H5/H2 补一条重名 409 用例验证映射。

#### N-11 回滚描述“无数据影响”不精确

- **证据**：设计 §6:146 写“删除 `builder_http.go` 与测试，撤销 routes/server/codes 改动；无数据影响”。实际删除路由后，已生成的 business_definitions/business_versions、`business.builder_drafted` 事件与 HTTP 审计记录仍然存在（无迁移需要回滚是真的）。
- **建议**：改为“无 schema/迁移变更，无需数据回滚；已落库草案与既有人工发布数据保留”，避免运维误解。

---

## 结论与是否可进入实施

- **整体结论**：**FAIL**（**2 项 BLOCKING**：B-01、B-02；11 项 NON-BLOCKING：N-01~N-11）。
  - **通过的核心方面**：范围与 `DEC-20261230-001` 一致；设计引用的关键符号/行号/语义基本与源码一致（`writeFailData` 存在、四个错误码语义、`irishttptest`/`createUser` 先例、AI 503 与 `LimitReader` 先例）；`errors.Is` 包装链与重名 `ErrVersionConflict` 映射经源码核实成立；生成/发布分离、owner 隔离、审计只记键名、上游错误固定文案、`ErrNoValidDraft` attempts 隐私边界成立；H1~H8 在补齐 fixture 细节后可执行；无迁移/无依赖/无前端边界合理。
  - **阻断项**：B-01 必须把既有测试更新纳入文件边界与验收；B-02 必须在 handler 建立可宣告的请求超时（并让 504 分支可达、修正 §6 不实假设）。
- **是否可进入实施**：**暂不可**；请 Designer 按 B-01、B-02 修订设计（可一并处理 N 项），再发起新一轮独立设计审查。**本审查结论不代表用户批准、验收或实施/提交授权。**
- **声明**：本次仅静态审查与只读命令，未修改任何源码、测试、配置、设计文档、Manifest、STAGES.md 或既有报告，仅创建本报告文件 `DESIGN_REVIEW_AI_BUILDER_HTTP.md`（`DEL-282`）。Manifest 中 `DEL-282` 的登记与版本号由 Maintainer 后续按治理流程更新。
