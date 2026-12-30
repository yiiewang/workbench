# AI Builder HTTP 入口（P3-2b）第 1 轮独立实施审查报告

## 首屏摘要（面向人）

- **一句话结论**：**PASS**（0 项 BLOCKING；N-01~N-07 为 NON-BLOCKING）。实现逐项对齐获批设计 `DEL-281` V1.2（§3.1~§3.5、§4、§5 H1~H10）及第 3 轮设计审查 `DEL-284` 的 N-01~N-12：生成与发布分离（生成无发布路径）、发布仅接受显式非空 `versionId` 且仅 `validated` 版本、用户级限流位置与不消耗额度的分支正确、超时/取消真实可达、固定错误映射与日志脱敏、审计只记键名、DTO 显式 camelCase 且不含 `RawJSON`。我复跑的 build、vet、`TestBuilder*`/`TestBuildBusinessDraft*`（含 `-race`、`-count=3`）全部 PASS。
- **当前状态**：`DEL-288` 第 1 轮独立实施审查完成（静态只读核对 + 只读复跑；未修改任何源码、测试、配置、设计、Manifest、STAGES、CHANGELOG 或既有报告，唯一写入为本报告文件）。结论不代表用户验收、批准或提交授权。
- **关键要点**：
  1. **设计对齐**：§3.1 检查顺序（404 → 503 → 读体 → 限流 → `WithTimeout` → `BuildBusinessDraft`）与实现 `internal/server/builder_http.go:176-214` 一致；§3.4 错误映射自上而下顺序与表项一致（`builder_http.go:244-275`）；§3.5 限流器与 `petThinkRateLimiter` 同构且独立（`builder_http.go:32-66`、`server.go:92-93`）。
  2. **安全**：生产代码生成路径不调用 `Publish`（`builder_adapter.go:68-128`，grep 仅 `builder_http.go:232` 发布 handler 调用）；owner 隔离依赖 `org_id AND user_id`（`business_objects.go:269-272,237-240`）；5 处 `slog` 调用均只含固定文案/`kind`/`definition_id`，不含 err 文本、需求、attempts、上游文本或模型输出；`RawJSON` 不进入任何 DTO；审计中间件只记顶层键名（`audit.go:83-108`），H7 实测通过。
  3. **正确性**：`ctx.Params().Get("defId")` 与路由 `{defId}` 匹配（`routes.go:169`）；`readBuilderBody` 与审计 body 复位兼容（`audit.go:88-95` 读取后 `bytes.NewReader(body)` 复位，>64KiB 用 `MultiReader` 拼接），32KiB 上限按 `max+1` 判定 413；超时/取消经 `llmGenerator`→`aiChatRound` 透传 ctx，`builder.go:77-81` 返回 `ctx.Err()` 可达 504/499；422 `writeFailData` 结构为 `data={"attempts":[...]}`；`codes.go` 四个新码 `50203/40903/42201/49901` 无冲突且字典项齐全。
  4. **测试**：新增 `internal/server/builder_http_test.go` 全部使用 testify，测试文件与源文件对应；H1~H10 断言真实有效（503 不消耗额度以「6 次 503 后恢复仍接受 5 次」观测；限流在参数校验前计数以「5 次非法参数后第 6 次 429」观测；H10 先等 `blockingLLM.started` 再 cancel；H8 串行并 `defer` 恢复 `builderUpstreamTimeout`）。
  5. **文件边界**：`git status` 仅授权的 6 个源码/文档修改 + 2 个新增源/测文件 + 阶段治理文档；P3-2c/P3-2d 登记目录与 `STAGES.md` 行属 `DEC-20261230-001` 的 `L2-DOC` 授权；无迁移/前端/`go.mod`/`internal/builder`/`internal/business` 改动。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-288` |
| Stage | `2026-12-30_ai-builder-http` |
| Task ID | `TASK-001` |
| 日期 | 2026-12-30 |
| 文档类型 | `IMPLEMENTATION_REVIEW`（第 1 轮独立实施审查） |
| 审查对象 | 工作树未提交变更（HEAD `f0055a7`）：新增 `internal/server/builder_http.go`、`internal/server/builder_http_test.go`；修改 `internal/server/{codes,routes,server}.go`、`internal/server/builder_adapter_test.go`、`CHANGELOG.md` 及治理文档 |
| 设计依据 | `DEL-281` V1.2（`design/DESIGN_AI_BUILDER_HTTP.md`） |
| 设计审查 | `DEL-282` FAIL → `DEL-283` FAIL（B-01 撞码）→ `DEL-284` PASS（0 阻断，N-01~N-12） |
| 实施授权 | `DEL-285` / `DEC-20261230-002`（`.project-execution/stages/2026-12-30_ai-builder-http/decisions/DECISION_RECORD_BUILDER_HTTP_IMPL_AUTH.md`） |
| 仓库基线 | `/data/workspace/workbench` @ `f0055a7`（改动均未提交、未暂存） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer（非 Designer/Maintainer/Implementer），仅依据只读源码/文档、`git status`/`git diff` 与只读复跑命令审查；未修改任何源码、测试、配置、设计、Manifest、STAGES、CHANGELOG 或既有报告，仅创建本报告文件。审查结论不代表用户验收、批准或提交授权。 |
| 本轮结论 | **PASS**（0 项 BLOCKING；N-01~N-07 为 NON-BLOCKING） |

---

## 审查范围与证据

| 类别 | 路径 | 状态 |
|---|---|---|
| 设计 V1.2（基准） | `.project-execution/stages/2026-12-30_ai-builder-http/design/DESIGN_AI_BUILDER_HTTP.md` | `DEL-281` V1.2（171 行） |
| 第 3 轮设计审查 | `.project-execution/stages/2026-12-30_ai-builder-http/review-reports/DESIGN_REVIEW_AI_BUILDER_HTTP_ROUND3.md` | `DEL-284` PASS（N-01~N-12） |
| 实施授权 | `.project-execution/stages/2026-12-30_ai-builder-http/decisions/DECISION_RECORD_BUILDER_HTTP_IMPL_AUTH.md` | `DEL-285` / `DEC-20261230-002` |
| 新增源码/测试（未跟踪） | `internal/server/builder_http.go`（276 行）、`internal/server/builder_http_test.go`（319 行） | 逐行只读核对 |
| 修改源码 | `internal/server/codes.go`、`internal/server/routes.go`、`internal/server/server.go`、`internal/server/builder_adapter_test.go` | `git diff` 核对 |
| 其他修改 | `CHANGELOG.md`、`.project-execution/project-management/STAGES.md` | `git diff` 核对 |
| 依赖基线 | `internal/server/{builder_adapter.go,auth.go,response.go,audit.go,aipet.go,aipet_ratelimit.go,aijob_agent.go,server.go,routes.go}`、`internal/builder/builder.go`、`internal/business/{service.go,definition.go}`、`internal/db/business_objects.go`、`internal/config/config.go` | 只读核对 |
| 格式参考 | `.project-execution/stages/2026-12-29_ai-builder/review-reports/IMPLEMENTATION_REVIEW_AI_BUILDER.md` | 已参考 |

---

## 设计与实现逐项对照

### §3.1 生成接口 `POST /api/builder/business/drafts`

| 设计要求（检查顺序） | 实现位置 | 结论 |
|---|---|---|
| 1. `!s.builderEnabled \|\| s.business == nil` → 404 `CodeNotFound`（不计限流） | `builder_http.go:177-180` | 一致 |
| 2. `!s.cfg.AI.Enabled()` → 503 `CodeAINotConfigured`（不计限流）；第 3 轮 N-08 建议显式判 `s.cfg == nil` | `builder_http.go:181-184`（含 `s.cfg == nil` 防御） | 一致且更稳健 |
| 3. `readBuilderBody`：≤32KiB；超限 413 `CodeInvalidParam` "request body too large"；空/非法 JSON 400 `CodeInvalidJSON`；未知字段忽略 | `builder_http.go:150-173`、`186-188`；常量 `builderMaxBodyBytes=32<<10`（`:21`）；`json.Unmarshal` 忽略未知字段（`:168`） | 一致 |
| 4. 限流不通过 → 429 `CodeTooManyRequests`；限流在参数校验之前计数（读体之后、`BuildBusinessDraft` 之前） | `builder_http.go:189-192`（位于读体之后、`BuildBusinessDraft` 之前）；文案 "too many builder requests, try later"（符合圆桌 N-05 建议） | 一致 |
| 5. `context.WithTimeout(ctx.Request().Context(), builderUpstreamTimeout)`，`defer cancel()`，包级 `var` 默认 90s | `builder_http.go:29-30,194-195`（使用 `upstreamCtx`，规避圆桌 N-04 变量遮蔽） | 一致 |
| 6. `s.BuildBusinessDraft(ctx, currentOrgID, currentUserID, req)`，字段逐一映射 | `builder_http.go:196-199`；请求体结构 `68-75` | 一致 |
| 7. 成功 200（`definition/version/simulation/attempts`）；失败走错误映射 | `builder_http.go:208-213`、`200-207` | 一致 |

### §3.2 发布接口 `POST /api/builder/business/{defId}/publish`

| 设计要求 | 实现位置 | 结论 |
|---|---|---|
| `s.business == nil \|\| !s.business.Enabled()` → 404 `CodeNotFound` | `builder_http.go:218-221` | 一致 |
| `readBuilderBody` 同 §3.1（≤32KiB/413/非法 400） | `builder_http.go:222-225` | 一致 |
| `versionId` 必填，缺失或 `TrimSpace` 后为空 → 400 `CodeInvalidParam` | `builder_http.go:227-231`（`defId` 与 `versionID` 均 TrimSpace，空 → 400） | 一致（msg 为 "defId and versionId are required"，与设计示例 "versionId required" 文案略异，见 N-01） |
| 传 trim 后的 `versionId` 给 `Publish`，避免 `currentVersion` 空串取当前版本 | `builder_http.go:226-232`；`service.go:130-132` | 一致 |
| 成功 `{definition, version}`；不经限流、不要求 AI 已配置 | `builder_http.go:232-240` | 一致 |

### §3.3 响应 DTO

| 设计要求 | 实现位置 | 结论 |
|---|---|---|
| `builderDefinitionDTO`/`builderVersionDTO`/`builderSimulationDTO`/`builderAttemptDTO` camelCase 显式映射（`attempts[].n`/`attempts[].error,omitempty`） | `builder_http.go:81-147`（全部字段含 json tag；`toBuilder*DTO` 显式赋值） | 一致（simulation 切片加了 `omitempty`，见 N-03） |
| 不回显模型原始回复；`definitionJson` 为 canonical 落库内容 | `builder_http.go:125-131` 取 `BusinessVersion.DefinitionJSON`（`service.go:37-46,75-76,107-108` canonical）；`res.RawJSON` 不出现在 DTO/响应/日志（`builder_adapter.go:95-105`） | 一致 |
| `attempts[].error` 与 simulation 错误只回请求者本人、不落库不记日志 | `builder_http.go:141-147,201-205,265`；`builder_adapter.go:131-152` 仅记录次数/runes/网关；全文件无 err 文本日志 | 一致 |
| 失败响应不附部分结果；唯一例外 422 附 `{"attempts":[...]}` | `builder_http.go:200-206,264-265`；`writeFailData` 仅 422 使用 | 一致 |

### §3.4 错误映射表与顺序

| 设计表项（自上而下） | 实现位置（`writeBuilderError`） | 结论 |
|---|---|---|
| `context.Canceled` → 499 / `CodeBuilderClientClosed` / "client closed request" | `builder_http.go:246-248`（字面量 499 `:26`，不调 `serverError`，写失败由 `writeJSON` 忽略） | 一致 |
| `context.DeadlineExceeded` → 504 / `CodeAIUpstreamTimeout` | `builder_http.go:249-251` | 一致 |
| `builder.ErrDisabled` / `business.ErrDisabled` → 404 / `CodeNotFound` | `builder_http.go:252-253` | 一致 |
| `builder.ErrInvalidInput` → 400 / `CodeInvalidParam` / "invalid requirement, name or gateway" | `builder_http.go:254-255` | 一致 |
| `business.ErrNotFound` → 404 / `CodeNotFound` | `builder_http.go:256-257` | 一致 |
| `ErrInvalidDefinition`/`ErrInvalidRecord`/`ErrInputTooLarge` → 400 / 固定 "invalid definition" | `builder_http.go:258-259` | 一致 |
| `ErrInvalidTransition`/`ErrVersionImmutable` → 409 / `CodeBuilderConflict` / "version is not publishable" | `builder_http.go:260-261` | 一致 |
| `ErrVersionConflict` → 409 / `CodeBuilderConflict` / "definition name already exists or version conflict" | `builder_http.go:262-263` | 一致 |
| `builder.ErrNoValidDraft` → 422 / `CodeBuilderInvalid` / `data={"attempts":[...]}` | `builder_http.go:264-265`（`writeFailData`，默认 msg "Model did not produce a valid definition"） | 一致 |
| `builder.ErrGenerate` → 502 / `CodeBuilderUpstreamError` | `builder_http.go:266-268` | 一致 |
| `ErrChecksumMismatch` / 其他 → 500 / `CodeInternalError`；禁用 `serverError`；`slog.Error` 只记类别与路径模板 | `builder_http.go:269-274`（仅 `kind`，未带路径模板，见 N-02）；全文件无 `serverError` | 基本一致（N-02） |
| 已知行为（N-10）：新建重名在 LLM 后由 UNIQUE 暴露 409，且已消耗额度 | `builder_http.go:262-263`；测试 `builder_http_test.go:123-125` 覆盖 | 一致 |

### §3.5 限流

| 设计要求 | 实现位置 | 结论 |
|---|---|---|
| `builderRateLimiter` 独立类型、不共享状态/常量，每用户 60s 最多 5 次，进程内、零值可用、并发安全，只存 userID 与计数，`allow(userID, now)` | `builder_http.go:20-66`；`server.go:92-93` 新增字段（零值可用，无需装配） | 一致 |
| `builderUpstreamTimeout` 包级 `var` 默认 90s | `builder_http.go:30` | 一致 |
| 404/503/读体失败不消耗额度；通过读体后（含参数非法）消耗额度 | `builder_http.go:177-192` 顺序；`H5/H6` 测试验证 | 一致 |

### §4 文件边界

- 新增：`internal/server/builder_http.go`、`internal/server/builder_http_test.go`（一致）。
- 修改：`internal/server/routes.go`（2 条路由 + 1 行注释）、`internal/server/server.go`（1 字段 + 1 行注释）、`internal/server/codes.go`（4 常量 + 4 字典项 + 2 处既有段注释，另新增分组注释）、`internal/server/builder_adapter_test.go`（仅 `TestBuilderWiringAndNoRoutes` 路由断言）、`CHANGELOG.md`、`.project-execution/project-management/STAGES.md` 与阶段目录（一致；`codes.go` 注释计数口径见 N-04）。
- 不改：`internal/builder`、`internal/business`、`internal/db`、迁移、前端、`go.mod`（`git status` 核对无改动）。
- 额外未跟踪：`.project-execution/stages/2026-12-30_ai-builder-{workflow,feedback}/MANIFEST.md` 与 `STAGES.md` 对应登记行，经核对属 `DEC-20261230-001` 的 `L2-DOC` 授权（非越界）。

### §5 测试设计 H1~H10 与第 3 轮 N-01~N-12

| ID | 设计要求与落实 | 证据 | 结论 |
|---|---|---|---|
| H1 | 生成成功：200、`version.status=validated`、`publishedVersionId` 空、`attempts` 长 1、fake LLM 调用 1 次、`business.definition_published` 计数 0 | `builder_http_test.go:89-107` | 兑现（真实断言） |
| H2 | 发布 200 `publishedVersionId==version.id`；未校验 draft 发布 409 `CodeBuilderConflict`；缺/空 `versionId` 400；重名新建 409 | `builder_http_test.go:108-126`（以独立实例内先 HTTP 生成再发布，消除圆桌 N-01 矛盾；含 `"  "`/带空白 versionId 与 `SaveDraft` 未校验版本 409） | 兑现（缺 key 场景见 N-01） |
| H3 | 未鉴权 401；用户 B 跨用户 `definitionId`/`defId` → 404 且 LLM 调用 0；发布前 `publishedVersionId` 为空 | `builder_http_test.go:128-152`（orgID/userID 经 `/api/me` 取，`:43-49`） | 兑现 |
| H4 | 空 requirement/缺 name/未知 gateway → 400 `CodeInvalidParam`；非法 JSON → 400 `CodeInvalidJSON`；超 32KiB → 413；发布超限 → 413 | `builder_http_test.go:154-180` | 兑现 |
| H5 | 三次非法 → 422 `CodeBuilderInvalid` 且 `data.attempts` 长 3；上游错误 502 且响应不含上游文本；AI 未配置 503；连续 6 次 503 后恢复仍接受 5 次 | `builder_http_test.go:182-214`（6 次 503 后 5 次 400 全通过，若 503 消耗额度则会 429，观测方式真实；恢复时 `ok.calls==0`） | 兑现 |
| H6 | 同一用户第 6 次 429；其他用户不受影响；`allow` 窗口过期恢复（注入 now） | `builder_http_test.go:216-236`（前 5 次为非法参数 400，同时证明限流在参数校验前计数） | 兑现 |
| H7 | `shouldAuditHTTP` 为 true，生成后存在 `http.*` 审计行，只含键名不含 requirement 值 | `builder_http_test.go:238-266`（查 `/api/audit`，全局不含 sentinel，`fields` 精确等于 `["requirement","name"]`） | 兑现 |
| H8 | 短超时 + fake LLM 阻塞 `<-ctx.Done()` 返回 `ctx.Err()` → 504；不并行、`defer` 恢复变量 | `builder_http_test.go:268-278,71-87`；全 package 无 `t.Parallel`（grep 确认）；`defer` 恢复 `:271` | 兑现且稳定 |
| H10 | 先进入 handler 再取消（通道同步），fake LLM 返回 `ctx.Err()` → 499 + `49901` | `builder_http_test.go:280-319`（等 `llm.started` 后 `cancel()`，`blockingLLM` 关闭 started 位于 LLM Round 内，证明已过鉴权进入 handler） | 兑现 |
| H9 | build/vet/测试/`-race`；E2E schema 仍 38；`TestBuilderWiringAndNoRoutes` 恰两条 `/api/builder/` 路由 | `builder_adapter_test.go:177-191`（`ElementsMatch` 精确两条）；下方复跑命令全部 PASS；未改迁移 | 兑现 |

**第 3 轮设计审查 N-01~N-12 落实核对**：

| 项 | 落实结论 | 证据 |
|---|---|---|
| N-01 H2 文本矛盾 | 已解决（实现合并为串行用例，独立实例内先生成后发布） | `builder_http_test.go:89-126` |
| N-02 DTO 补全 JSON tag | 已落实 | `builder_http.go:81-115` |
| N-03 §2 行号 | 文档问题（不改源码）；代码实际行为不受影响 | — |
| N-04 伪代码变量遮蔽 | 已落实（`upstreamCtx`） | `builder_http.go:194` |
| N-05 429 固定文案 | 已落实 | `builder_http.go:190` |
| N-06 `defId`/`versionId` TrimSpace 并传 trim 后值 | 已落实 | `builder_http.go:226-232` |
| N-07 sampleJson 受 32KiB 约束 | 已在 CHANGELOG/实现体现（整包上限 32KiB） | `builder_http.go:21,155-163` |
| N-08 H10 取消时机 + `s.cfg == nil` 防御 | 已落实 | `builder_http_test.go:280-319`；`builder_http.go:181` |
| N-09 审计归类/目标标识未特化 | 按设计不改 `audit.go`，仅记键名；发布行 `TargetID=""` 为已知行为 | `audit.go:143-178` |
| N-10 各 H 用例额度隔离 | 各测试独立 Server/用户；H2 仅 2 次生成、H4 3 次、H5 5 次（均 ≤5） | `builder_http_test.go` 全文 |
| N-11 `RawJSON` 不进响应/日志 | 已核实不出现 | `builder_http.go:81-147,208-213`；grep 无 `RawJSON` |
| N-12 注释计数口径 | 实际改 2 处既有注释（N-04） | `codes.go:37,46` |

---

## 安全核对

1. **鉴权与 owner 隔离**：两条路由均挂 `auth`（`routes.go:167-169`）；用户/组织 ID 来自 `auth.go:201-217` 的 `currentUserID/currentOrgID`；生成 `BuildBusinessDraft` 对既有 `definitionId` 先 `GetDefinition(org,user,def)`（`builder_adapter.go:81-85`），DB 查询带 `org_id=? AND user_id=?`（`business_objects.go:269-272`）；发布 `Publish`→`currentVersion`→`GetDefinition`/`GetVersion` 同 owner 过滤（`business_objects.go:237-240,269-272`），版本必须属于该定义（`service.go:136-139`）。未鉴权 401、跨用户 404 由 H3 验证且 LLM 调用 0。
2. **生成接口无任何发布路径**：`builder_http.go` 中唯一 `Publish` 调用在发布 handler（`:232`）；`builder_adapter.go` 全文件无 `Publish`（grep 确认）；生成成功只经 `CreateDraft`/`SaveDraft`→`Validate`→`Simulate`，`published_version_id` 不变（`business_objects.go` InsertVersion 只更新 `current_version_id`），H1 断言 `publishedVersionId==""` 且 `business.definition_published` 事件计数 0。
3. **错误响应与日志脱敏**：
   - 响应文案全部为固定字符串或 `errMsgMap` 默认文案（`builder_http.go:244-275`），不含 `err.Error()`；`writeFailData` 仅在 422 附 `attempts`（仅请求者本人可见，设计允许）。
   - 逐个检查 `slog` 调用：`builder_http.go:247`（固定文案）、`:250`（固定文案）、`:267`（固定文案）、`:270`（`kind=checksum_mismatch`）、`:273`（`kind=internal`）；`builder_adapter.go:142`（固定文案）、`:151`（`definition_id`）。均不含 err 文本、requirement 原文、attempts、上游文本或模型输出。无 `serverError` 调用（grep 确认）。
   - `RawJSON` 只在 `builder_adapter.go:87-101` 传给 `CreateDraft`/`SaveDraft`，不进入响应 DTO；`definitionJson` 为 canonical 落库文本。
4. **限流不可绕过且不影响其他接口**：独立 `builderRateLimiter` 字段（`server.go:92-93`），仅生成 handler 调用（`builder_http.go:189`），按 `currentUserID` 计数（来自已验证 token 的 userID；org 切换不改变 userID），互斥锁保护，窗口到期重置；发布与其他接口（含 `petThinkLimiter`）不共享状态。H6 验证其他用户不受影响。
5. **审计中间件只记键名**：`shouldAuditHTTP("POST","/api/builder/business/*")` 为 true（`audit.go:63-78` 只豁免固定名单），`jsonBodyKeys` 仅取 map 键并复位 body（`audit.go:83-108`），`writeHTTPAudit` detail 仅 route/method/status/ms/fields（`audit.go:127-130`）；H7 实测 `/api/audit` 响应不含 requirement 值且 `fields` 仅键名。

---

## 正确性与实现细节核对

- **路由参数匹配**：路由 `/builder/business/{defId}/publish`（`routes.go:169`）与 `ctx.Params().Get("defId")`（`builder_http.go:226`）一致；H2/H3 实测路径参数生效。
- **`readBuilderBody` 与审计 body 复位**：审计中间件在 handler 前 `jsonBodyKeys` 读取并 `ctx.Request().Body = io.NopCloser(bytes.NewReader(body))` 复位（`audit.go:95`），>64KiB 时 `MultiReader` 拼回（`:92`）；`readBuilderBody` 用 `io.LimitReader(..., max+1)` 按 `len(body)>max` 判 413（`builder_http.go:155-163`）。H4 中 32KiB+ 请求与非法 JSON 请求均通过审计中间件并得到预期 413/400，交互正确。
- **超时/取消路径真实可达**：handler 用 `ctx.Request().Context()` 派生 `WithTimeout`（`builder_http.go:194`）；`llmGenerator.Generate` → `aiChatCompletionWith` → `aiChatRound` 将同一 ctx 透传给 `llmCap.Round`（`aijob_agent.go:30-70`）；`builder.Build` 在 generator 出错时优先返回 `ctx.Err()`（`builder.go:77-81`）；`writeBuilderError` 先判 `context.Canceled` 再判 `DeadlineExceeded`（`builder_http.go:246-251`）。H8/H10 用 ctx 感知 fake LLM 验证 504/499。
- **422 结构**：`writeFailData(ctx, 422, CodeBuilderInvalid, map[string]any{"attempts": attempts})` → 信封 `{code:42201,msg:"Model did not produce a valid definition",data:{"attempts":[{"n":1,"error":"..."},...]}}`（`builder_http.go:265`、`response.go:35-37`、`builder_http.go:112-115,141-147`）；H5 断言 `code` 与 `data.attempts` 长度 3。
- **错误码**：`codes.go:41,53,56,59` 新增 `50203/40903/42201/49901`，全仓无重复；`errMsgMap:96-99` 四项齐全；既有 `50201/50202/50401/40901/40902/42901` 未改值；502/504 段注释已去掉「桌宠行为 AI」限定（`:37,46`）。注释计数口径差异见 N-04。
- **`s.cfg`/`builderEnabled`**：`newBuilderEnabled = s != nil && s.cfg != nil && s.business.Enabled()`（`builder_adapter.go:48-50`）；生成 handler 先判 `!builderEnabled || business==nil` 再判 `cfg.AI.Enabled()`，与「404 优先于 503」顺序一致；显式 `s.cfg == nil` 防御避免 nil 解引用（`builder_http.go:181`）。
- **限流器行为**：`allow` 在 `count >= max` 时返回 false 且不递增；`resetAt` 在 `!now.Before(resetAt)` 时重置；`builderRateLimitCleanup=256` 清理过期项（`builder_http.go:43-66`）。

---

## 测试核对

- **testify**：`builder_http_test.go` 使用 `assert`/`require`（无手写空断言；仅通道超时用 `t.Fatal`，属 select 常规写法）。
- **文件对应**：`builder_http.go ↔ builder_http_test.go`；既有 `builder_adapter.go ↔ builder_adapter_test.go` 仅更新路由断言。
- **断言真实性（非空/非假阳性）**：
  - H1 断言 `llm.calls==1`、`attempts` 精确 `[{"n":1}]`、发布事件计数 0 → 1；H2 重名新建确实走 LLM 后再 409。
  - H5 的「503 不消耗额度」用「6 次 503 后恢复，再 5 次非法参数请求全部 400（非 429）」观测：若 503 消耗额度，第 1 次恢复后请求即 429，断言会失败；5 次非法参数本身又反过来证明限流先于参数校验计数。`ok.calls==0` 证明未实际调用 LLM。
  - H6 前 5 次为缺 name 非法请求（400），第 6 次 429 → 直接证明计数在参数校验前；独立用户 B 仍 400 证明按用户隔离。
  - H7 断言失败路径：sentinel 全局不出现 + `detail.fields` 精确匹配；`hit` 未命中会失败。
  - H8：`blockingLLM` 阻塞至 `<-ctx.Done()` 返回 `ctx.Err()`，只有真正设置并传播超时才可能返回 504；50ms 对本地路径稳定（即使调度延迟提前过期仍映射 504）；`defer` 恢复包级变量，且 package 内无 `t.Parallel`。
  - H10：`started` 通道在 `Round` 内关闭（进入 LLM 之后）才 `cancel()`，满足「先进入 handler 再取消」；等待 `done` 后断言 499/49901，无 goroutine 泄漏或竞争（`-race` 通过）。
- **覆盖缺口**：见 N-01、N-05（读体失败/404 不消耗额度、其他接口不受影响、422 attempts 字段结构、缺 `versionId` key 场景未单独断言）；均不影响已证不变量。

---

## 实际执行的验证命令与结果

1. `go build -tags sqlite_fts5 ./...`
   - **PASS**（exit 0，`BUILD_OK`）
2. `go vet -tags sqlite_fts5 ./internal/server/`
   - **PASS**（exit 0，`VET_OK`）
3. `go test -tags sqlite_fts5 -count=1 -run 'TestBuilder|TestBuildBusinessDraft' ./internal/server/ -v`
   - **PASS**（exit 0，`ok github.com/yiiewang/workbench/internal/server 2.636s`；13 个测试全部 PASS：4 个 `TestBuildBusinessDraft*`、`TestBuilderWiringAndNoRoutes`、8 个 `TestBuilderHTTP*`）
4. `go test -race -tags sqlite_fts5 -count=1 -run 'TestBuilder|TestBuildBusinessDraft' ./internal/server/`
   - **PASS**（exit 0，`ok github.com/yiiewang/workbench/internal/server 20.869s`）
5. `go test -tags sqlite_fts5 -count=3 -run 'TestBuilder|TestBuildBusinessDraft' ./internal/server/`
   - **PASS**（exit 0，`ok github.com/yiiewang/workbench/internal/server 7.905s`，3 轮稳定）
6. `git diff --check`
   - **PASS**（无空白/冲突标记错误）

（未修改任何仓库文件；未运行会写入仓库的命令。）

---

## 发现清单

### BLOCKING

无。

### NON-BLOCKING

- **N-01（发布接口 400 文案偏差 + 缺 key 测试缺口）**：设计 §3.2 规定空/缺失 `versionId` 的 400 文案为 "versionId required"，实现为 "defId and versionId are required"（`builder_http.go:229`）；测试只覆盖 `{"versionId":"  "}` 空白串（`builder_http_test.go:109`），未覆盖 `versionId` 键完全缺失。均为文案/覆盖细节，不改变状态码与语义。
- **N-02（500 分支日志未带路径模板）**：设计 §3.4 要求 `slog.Error` 记错误类别与路径模板，实现只记 `"kind"`（`builder_http.go:270,273`）。安全方向更保守（信息更少），但排查上下文少于设计措辞；建议后续补固定路由模板字段（不记请求参数值/err）。
- **N-03（`builderSimulationDTO` 切片字段加 `omitempty`）**：实现 `builder_http.go:105-108` 对 `definitionErrors/recordErrors/reachableStates/unreachableStates` 加 `omitempty`，设计 §3.3 未声明；空结果时响应省略这些键而非返回空数组。不影响本切片测试与安全，但前端契约需知晓（或后续统一）。
- **N-04（`codes.go` 注释计数口径）**：设计 §1.1/§4 写改「3 处注释」，实际只改了 2 处既有段注释（`codes.go:37,46`），另新增分组注释；与第 3 轮设计审查 N-12 同源的表述口径差异，无行为影响。
- **N-05（测试覆盖缺口）**：(a) 读体失败（400/413）与 404（功能不可用）不消耗限流额度未直接断言，仅 503 分支有 H5 观测；(b) 「不影响其他接口」（如 `/api/pet/think` 或 `/api/ai/*` 的限流互不影响）未测试，仅由独立字段结构保证；(c) H5 的 422 仅断言 `attempts` 长度 3，未断言 `n` 序列/`error` 存在（`builder_http_test.go:189`）；(d) H2 的 400 未断言 `code=CodeInvalidParam`。均不造成假阳性，建议后续补强。
- **N-06（限流器清理在大基数活跃用户下的取舍）**：清理仅在 `len(entries)>256` 时扫描过期项（`builder_http.go:58-64`），若短时间内 >256 个不同用户均活跃，map 会继续增长且每次 `allow` 触发全表 O(n) 扫描。与 `petThinkRateLimiter` 同构且符合设计 §3.5「同构独立限流器」，属已知进程内取舍；如未来多用户高并发可考虑上限/分片。
- **N-07（仓库残留的 Revert in progress 提示）**：`git status` 显示 "Revert currently in progress."，根因为 `.git/sequencer/` 历史残留（文件时间 10-26，无 `.git/REVERT_HEAD`），与本次实施无关（与 P3-2 实施审查 N-06 同源），无暂存改动；建议 Maintainer 后续清理，以免干扰提交/流程工具。

---

## 结论

- **整体结论**：**PASS**（**0 项 BLOCKING**；7 项 NON-BLOCKING：N-01~N-07）。
  - **已确认通过**：§3.1 检查顺序与 §3.5 限流位置/不消耗分支一致；§3.2 发布显式 `versionId`（TrimSpace）与仅 `validated` 可发布一致；§3.3 DTO 显式映射且不含 `RawJSON`；§3.4 错误映射链顺序与表项一致、无 `serverError`、日志脱敏；§4 文件边界无越界；§5 H1~H10 均有真实有效断言；第 3 轮 N-01~N-12 已落实（除纯文档项与已记录的契约细节）；安全边界（鉴权/owner 隔离、生成无发布路径、限流独立不可绕过、审计只记键名）成立；build、vet、测试、`-race`、`-count=3` 全部 PASS。
  - **NON-BLOCKING 建议**：优先顺手处理 N-01（400 文案与缺 key 用例）、N-02（500 日志补固定路由模板）、N-05（补读体失败/404 不消耗额度、其他接口不受影响与 422 结构断言）；其余为契约细节/取舍/环境提示。
- **声明**：本次仅静态审查与只读命令（`git status`/`git diff`/读文件、`go build`/`go vet`/`go test` 复跑）；未修改任何源码、测试、配置、设计、Manifest、STAGES、CHANGELOG 或既有报告，仅创建本报告文件 `IMPLEMENTATION_REVIEW_AI_BUILDER_HTTP.md`（`DEL-288`）。审查结论不代表用户验收、批准或提交/部署授权；Manifest 中 `DEL-288` 的登记与版本号由 Maintainer 后续按治理流程更新。
