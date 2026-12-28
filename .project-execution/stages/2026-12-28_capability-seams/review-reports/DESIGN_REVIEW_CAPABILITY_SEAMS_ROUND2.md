# Capability 首批 seam（P1-S4）详细设计 V2 独立复审报告（第 2 轮）

## 首屏摘要（面向人）

- **一句话结论**：V2 已实质关闭第 1 轮 5 项 BLOCKING：B-01 Notify 增加 `UserName`/capability 哨兵/去 `IsJob`/`s.bus` nil；B-02 将 `pathfs.go`/`fsx.go` 的 `cfg==nil` 安全默认纳入修改边界并明确 Registry/Provider 的 nil 守卫；B-03 Store 改为调用时动态读取 `s.workspaces`、helpers 改判 Provider、明确 `ListByTask` 转换；B-04 LLM 明确 `_thinking` 最高优先级、浅克隆 payload、`Type` 映射与错误/空响应顺序；B-05 FS 引入 `FSError` 并补齐 List/Read/Write/Search 校验顺序、`aiToolRunCtx`、path/字段/错误契约与 fake 隔离。复核后 **无 BLOCKING**；但仍有 **NON-BLOCKING 契约澄清/测试条件**（`FS.Search` 的 `topK int` 与“工具移除 topK 处理”表述、Read offset/limit 参数解析归属、`invalid root` 错误未列、`StoreArtifact` 缺 OrgID/UserID、`Registry` 零值表述、`sendEmail` 伪代码笔误/ctx 说明、Scope 与上游 P1 关系、若干测试补强）。**整体结论 CONDITIONAL PASS**，建议落实 N-01~N-07 条件后进入实施；审查结论不代表用户验收/提交授权。
- **当前状态**：`DEL-151` 第 2 轮独立设计复审完成（仅静态只读核对；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；`DEL-149` V2 待修订/待用户批准；未改代码。
- **用户需要做什么**：决定是否接受 V2/要求先按 N-01~N-07 补齐显式契约与测试断言；阻断项已全部关闭，可在完成非阻断条件后授权实施。
- **关键要点**：
  1. **B-01 已关闭（Notify）**：V2 `§4.3:309-313` `NotifyScope` 增加 `UserName` 并删除 `IsJob`；`:329-332` `sendEmailFor` 使用 `scope.OrgID/UserID/UserName/AllowWrite`，`:331` 增加 `s.bus == nil` 返回 `"event bus not available"`；`:334-341` 工具构造 scope 并传入 `currentUserName(ctx)`/`jobAllowWriteFromCtx(ctx)`；`:85-88,105` 将 `ErrNotifyEmailDisabled`/`ErrNotifyNoUserEmail` 放入 capability 并保留 server 变量别名。源码核对：`aitools.go:2086` 原用 `currentUserName(ctx)`，`schedule/jobs.go:39` 与 `notify/email_letter.go:48` 确认 `UserName` 为邮件问候语；`auth.go:221-227` 可取到；Iris `Context` 的 `Deadline/Done/Err` 在 v12.2.11 中直接委托 `Request().Context()`（只读核对 module 源码），`GetUserEmail`/`UserHasFeature` 只用 `QueryRowContext`，`ctx.Request().Context()` 的取消语义与旧 iris ctx 等价（`Value` 的字符串键差异不影响 DB 查询）。
  2. **B-02 已关闭（FS cfg nil）**：V2 `§4.3:195-211`、`§5.1:405-411` 明确 `pathfs.go`/`fsx.go` 进入修改边界并对 `isHidden`/`resolvePathUnder`/`ensureDirUnder`/`fsWriteUnder` 增 `s.cfg==nil` 安全默认（`AllowSymlink=false`、无 hidden），非 nil 逐行不变；`§5.3:450,455` 已列这两个文件；build registry 与所有默认 Provider 构造器 guard `s==nil`/`s.cfg==nil`/`s.workspaces==nil`。对应源码 `pathfs.go:50-59,159-179,194-245`、`fsx.go:36-80` 的 cfg 解引用点已覆盖。
  3. **B-03 已关闭（Store）**：V2 `§4.3:371-379` 改为默认 workspace Provider 绑定 `*Server`、每次调用动态读取 `s.workspaces`；nil Service 写操作 no-op、`ListByTask` 吞 `ErrDisabled` 返回 `(nil,nil)`；helpers 入口改 `if s==nil return` + `store := s.capabilities().Store()`，`workspaceListByTask` 转回 `[]workspace.Artifact`；T6 明确保留 `srvOn.workspaces = failing...` 后置替换与 fake Store 注入 `s.caps` 两路径。对应 `workspace_artifacts.go:16-106`、`workspace_artifacts_test.go:306-334`、`workspace/service.go:275`。
  4. **B-04 已关闭（LLM）**：V2 `§4.3:232-269` 明确 `Payload` 允许 `_thinking`、server 浅克隆、顺序 `req.Thinking` → `Gateway.Thinking` 覆盖 → `payload["_thinking"]` 最高优先级覆盖并删除、仅 true 写 `chat_template_kwargs`、随后 model/stream/stream_options、headers、非 200 4KB/错误文案、`streamAIReader`、空响应判定；`LLMToolCall` 增加 `Type`；server 侧转换 `aiMessage/ToolCalls/Usage`；与 `aijob_agent.go:50-95` 及 `aicompact.go:138-148`/`aimemory_extract.go:112-122`/`pet_memory.go:128-136`/`aipet.go:214-225` 的 `_thinking:false` 调用一致。
  5. **B-05 已关闭（FS 主契约）**：V2 `§4.3:142-216` 引入 `FSError{Code,Message,Size}`，明确 `FSScope.RootAbs` 空→invalid path、`List` 输出原入参 path/目录无 size、`Read` 的 `path_required`→`invalid path`→`file not found`/is_dir→offset_beyond→limit→`read file failed`/binary→`readFileWindow`、`Write` 的 `fsWriteUnder` 错误映射（含 `content too large`/`prepare user root failed`/`write file failed`）、`Search` 校验顺序 `s.rag==nil`→`query`→`topK` 并使用工具传入的 `aiToolRunCtx(ctx)`；`execSearchFiles` 移除预检查、`FSError` 直接映射、空 hits 保留 hint、500 rune 截断归 Provider；fake FS 用 `rag==nil`/`workspaces==nil` 隔离。仍有两个非阻断澄清见 N-01。
- **未决问题 / 风险**：B-05 的 `FS.Search` 接口签名 `topK int` 与工具“移除 topK 处理”的表述需要统一参数解析归属；`FS.Write` 的 `"invalid root"` 文案未列；`StoreArtifact` 缺 `OrgID/UserID` 与“字段一一对应”不完全一致；`Registry` 零值写法在 V2 `:132-135` 有“返回错误/懒初始化”两种说法；`sendEmail` 薄包装 `:333` 有伪代码笔误及 ctx 待考证措辞；T2/T4/T5/T6 仍有非阻断补强项。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-151` |
| Stage | `2026-12-28_capability-seams` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-28 |
| 文档类型 | `DESIGN_REVIEW`（第 2 轮） |
| 审查对象 | `DEL-149` Capability 首批 seam（P1-S4）详细设计 V2 |
| 前序审查 | `DEL-150` 第 1 轮（V1，FAIL：B-01~B-05 + N-01~N-07） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer，未参与 P1-S4 设计、实施或决策；仅依据只读设计/治理文档、上游目标架构、S1/S2/S3 基线、现状源码与只读命令独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或提交/实施授权。 |
| 本轮结论 | **CONDITIONAL PASS**（0 个 BLOCKING；B-01~B-05 核心契约均已关闭；N-01~N-07 为非阻断条件） |

---

## 审查对象与版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-28_capability-seams/MANIFEST.md` | V2（`DEL-149` V2 SUBMITTED；`DEL-150` VERIFIED；`DEL-151` NOT_CREATED；注：Manifest 顶部元数据行仍写 `Manifest Version：V1`，见 N-07） |
| 详细设计（受审） | `/data/workspace/workbench/.project-execution/stages/2026-12-28_capability-seams/design/DESIGN_CAPABILITY_SEAMS.md` | `DEL-149` V2 / SUBMITTED |
| 第 1 轮审查报告 | `/data/workspace/workbench/.project-execution/stages/2026-12-28_capability-seams/review-reports/DESIGN_REVIEW_CAPABILITY_SEAMS.md` | `DEL-150` V1 / VERIFIED |
| 决策记录 | `/data/workspace/workbench/.project-execution/stages/2026-12-28_capability-seams/decisions/DECISION_RECORD_CAPABILITY_SEAMS_DESIGN_SCOPE.md` | `DEL-148` / `DEC-20261228-001` |
| 上游目标架构 | `/data/workspace/workbench/.project-execution/stages/2026-12-25_dsh-architecture-design/design/DESIGN_WORKBENCH_TARGET_ARCHITECTURE.md` | `DEL-102` Part 4.5/6.4、Roadmap P1 |
| 源码基线 | git `HEAD` = `52080a4`；工作区有既有 `.project-execution` 治理改动/本阶段未跟踪目录，无本 Reviewer 修改 | 只读 |
| 重点核对源码 | `internal/server/{aitools.go,aitools_mcp.go,tool_registry.go,aijob_agent.go,aicompact.go,aimemory_extract.go,pet_memory.go,aipet.go,ai.go,aichat.go,pipeline.go,workspace_artifacts.go,pathfs.go,fsx.go,server.go,app.go,auth.go,upload.go,fsops.go}`、`internal/workspace/{workspace.go,service.go}`、`internal/config/{config.go,config_test.go}`、`config.yaml`、`internal/notify/{email.go,email_letter.go}`、`internal/schedule/jobs.go`、`internal/mcpclient/client.go`、测试 `aitools_test.go`/`aitools_mcp_test.go`/`aitools_email_test.go`/`aitools_notify_test.go`/`workspace_artifacts_test.go`/`aichat_test.go` | 只读 |

---

## 方法与限制

1. **静态对照**：逐项复核 V2 对第 1 轮 B-01~B-05 与 N-01~N-07 的修订，核对设计行号与现状源码行号；另只读查看 Iris v12.2.11 `context.go` 的 `Deadline/Done/Err/Value` 实现以核对 Notify ctx 等价性。
2. **只读命令**：仅使用 `git status --short`、`git rev-parse --short HEAD`、`ls`、`grep`、`sed`/`head`；未运行 Go 测试/构建（设计未实施），未修改任何文件。无伪造执行结果。
3. **限制**：设计尚未实施；结论针对 V2 设计文本的正确性、可实现性、行为等价、安全与测试可验证性；未验证未来实现运行时行为。

---

## B-01~B-05 与前序项关闭核对

### B-01 — Notify 上下文/UserName/IsJob/bus/哨兵：**已关闭（细节 N-03）**

| 检查点 | 结论 | 证据/说明 |
|---|---|---|
| `NotifyScope` 是否有 `UserName` 且传递到 `UserNotifyEvent.UserName` | **已满足** | V2 `§4.3:309-313` `NotifyScope{OrgID,UserID,UserName,AllowWrite}`；`:330` 用 `scope.UserName` 填 `schedule.UserNotifyEvent.UserName`；`:334-341` 工具构造 scope 传 `currentUserName(ctx)`；源码 `aitools.go:2086`、`schedule/jobs.go:39`、`notify/email_letter.go:48` 核对一致。`sendEmail` 原 `currentUserName(ctx)` 从 iris Values 取（`auth.go:221-227`），工具处已有该 ctx。 |
| `IsJob` 是否删除 | **已删除** | V2 `NotifyScope` 无 `IsJob`；`sendEmail` 现状只读 `jobAllowWrite` 与 `source`（`aitools.go:2062-2065,2086`），无 IsJob，V2 已纠正第 1 轮事实错误。 |
| `sendEmailFor` ctx 语义（`ctx.Request().Context()` vs iris ctx） | **已满足（保留说明措辞可收紧）** | V2 `:333` 用 `ctx.Request().Context()` 调 `sendEmailFor`，并注明可按实现核对调整；核对 Iris `context.go:6562-6625`：`Deadline/Done/Err` 均直接委托 `ctx.request.Context()`，`Value` 仅字符串键额外读 iris Values；`GetUserEmail`（`users.go:596-602`）与 `UserHasFeature`（`user_org_feature.go:181-193`）仅走 `QueryRowContext`（database/sql 使用 Done/Deadline/Err），故请求取消语义等价；建议将 `:333` 的“若不一致再直接传 iris ctx”改为已核对的确定说明（N-03）。 |
| `s.bus` nil 边界 | **已满足** | V2 `:331` `sendEmailFor` 入口 `if s.bus == nil { return "", nil, errors.New("event bus not available") }`；`:334-341` 工具保留 `s.bus == nil` 前置返回，fake Notify 测试需设置 bus，语义与 `aitools.go:1963-1965,2010-2012` 一致；不再出现直接 Provider 调用 panic。 |
| capability 哨兵与 server 别名兼容现有测试 | **已满足** | V2 `:85-88,105` 定义 `ErrNotifyEmailDisabled`/`ErrNotifyNoUserEmail`，server 原 `errTaskEmailDisabled`/`errNoUserEmail` 改为别名；`aitools.go:1994-2002,2024-2026` 的 `errors.Is` 分支仍可匹配默认 Provider 返回的 capability 哨兵，错误文本保持 `"任务邮件提醒未开启"`/`"当前用户未配置邮箱，无法发送邮件"`（`aitools.go:2038-2041`）。 |
| 工具校验/站内信/审计/返回 note | **已满足** | V2 `:334-341` 明确保留 `execNotifyUser` 写站内信/`notify.inbox`/返回 note、`execSendEmail` 参数校验/返回 map；源码 `aitools.go:1962-2035` 核对一致；T4 `:474` 补充 UserName/bus/fake 断言。 |

**B-01 结论**：关闭。仅存在 `:333` 伪代码写法 `currentOrgID(currentUserID(currentUserName(ctx)))`（应为三个独立取值）与 ctx 说明可确定为非阻断文档修整（N-03）。

### B-02 — FS `&Server{}`/`cfg==nil` 与文件边界：**已关闭**

| 检查点 | 结论 | 证据/说明 |
|---|---|---|
| `pathfs.go`/`fsx.go` 是否纳入修改边界并定义 cfg nil 安全默认 | **已满足** | V2 `§5.3:450,455` 明确将 `pathfs.go`、`fsx.go` 纳入修改清单；`§4.3:195` 明确 `isHidden`/`resolvePathUnder`/`ensureDirUnder`/`fsWriteUnder` 在 `s.cfg==nil` 时按 `AllowSymlink=false`、无 hidden 处理，非 nil 逐行不变；对应源码 `pathfs.go:50-59`（Hidden）、`:164`（AllowSymlink）、`:199,214,227`（ensureDirUnder）、`fsx.go:36-80`（经 ensureDirUnder）。设计不再要求仅靠 localFS 外层守卫而绕过这些解引用点。 |
| `buildCapabilityRegistry`/默认 Provider 对 `s`/`cfg`/`workspaces` nil guard | **已满足** | V2 `§5.1:404-411`：`s==nil || s.cfg==nil` 用默认名；各默认 Provider 构造器 guard `s==nil`/`s.cfg==nil`/`s.workspaces==nil`；`cfg==nil` 时 hidden 空、AllowSymlink=false、MCP 空、workspace nil、Notify 返回未配置/无 bus 错误、FS 按 scope.RootAbs 安全；`&Server{}` `capabilities()` 不写 `s.caps` 避免 data race。对应 T2 `:472`/T7 `:477` 增加 `&Server{}` FS/Registry 用例。 |
| `AllowSymlink=true`/hidden 非 nil 行为保持 | **已满足** | V2 `:195,211,460` 仅新增 `cfg==nil` 分支；`pathfs.go`/`fsx.go` 现有 `AllowSymlink` 与 hidden 逻辑不变。 |

**B-02 结论**：关闭。实现边界与 nil 层次已明确；T2/T7 需覆盖 `&Server{}` FS Write 及 `fsScope.RootAbs` 空值（见 N-02）。

### B-03 — Store 动态读取/helpers/ListByTask/fake：**已关闭（字段细节 N-04）**

| 检查点 | 结论 | 证据/说明 |
|---|---|---|
| Provider 是否动态读取 `s.workspaces` 兼容后置替换 | **已满足** | V2 `§4.3:371` 明确默认 Provider 绑定 `*Server` 每次调用动态读取 `s.workspaces`；`:378` 明确直接伪造 `srv.workspaces = ...` 仍生效；对应现有 `workspace_artifacts_test.go:306-334` 的 `:308` 后置 `srvOn.workspaces = workspace.NewService(failingWorkspaceStore{}, ...)` 仍能驱动 failing 行为。 |
| helpers 判定是否改为 Provider，nil Service no-op/`ErrDisabled` 归一 | **已满足** | V2 `:375-377`：helpers 入口改 `if s == nil return` + `store := s.capabilities().Store(); if store == nil return`；Provider 内部 Service nil 时写操作返回 nil、`ListByTask` 返回 `(nil,nil)`（吞 `workspace.ErrDisabled`，对应 `workspace/service.go:275` 起）；`workspace_artifacts.go:16-106` 现有 helper 逻辑可对应迁移。 |
| `workspaceListByTask` 返回类型/转换 | **基本满足** | V2 `:377` 明确保持 `[]workspace.Artifact`，Provider 将 `StoreArtifact` 转回；`StoreArtifact` 已补 `Kind/CreatedAt/UpdatedAt`（`:363-368`），但**仍缺 `OrgID/UserID`**（`workspace.go:38-53` `Artifact` 有这两个字段），转换“字段一一对应”不完整；现有 S3 测试 `workspace_artifacts_test.go:173,191,234` 只访问 `.Path`，暂不失败，列入 N-04。 |
| fake Store 注入（禁用了 `s.workspaces` 也能到 fake） | **已满足** | V2 `:376,379` 明确 helpers 仅按 `store==nil` 短路，fake `srv.caps` 即使 `s.workspaces==nil` 也会走 fake；T6 `:476` 覆盖。 |

**B-03 结论**：关闭；`StoreArtifact` 字段补齐/转换断言为非阻断 N-04。

### B-04 — LLM `_thinking`/payload/Type/错误：**已关闭（细节 N-05）**

| 检查点 | 结论 | 证据/说明 |
|---|---|---|
| `_thinking` 优先级与删除 | **已满足** | V2 `§4.3:232-236,258-266` 明确顺序：`req.Thinking`（全局 `cfg.AI.Chat.Thinking`）→ `Gateway.Thinking` 覆盖 → `payload["_thinking"]` bool **最终覆盖并删除**（永不转发）；`:261` 仅 true 写 `chat_template_kwargs`；与真实 `aijob_agent.go:50-65` 完全一致；`aicompact.go:145`、`aimemory_extract.go:119`、`pet_memory.go:134`、`aipet.go:218` 的 `_thinking:false` 场景得到保护。 |
| payload 浅克隆规则 | **已满足** | V2 `:259` server 侧 `aiChatRound` 先浅克隆顶层 map 再交给 Provider，调用方 map 不被修改；`:260` 删除仅作用于克隆；`:463` 说明 wire 等价；T5 `:475` 断言调用方 map 未变。 |
| `Type` 字段映射 | **已满足** | V2 `:238-243` `LLMToolCall` 带 `Type`；`:266` 保留 Type/ID/Name/Arguments；`:268` 转为 `aiToolCall{Type,ID,Function{Name,Arguments}}`；与 `streamAIReader`/`aiChatRound` 的 `aiToolCall` 结构匹配。 |
| headers/错误/空响应/Usage | **已满足** | V2 `:263-266` 的 headers（Content-Type/Authorization/Accept/X-Model-Request-Id）、`normalizeAIEndpoint`、非 200 读 4KB + `upstream %s: %s`/truncate 200、`aiClient.Do` 原样错误、`streamAIReader`、空 `FinishReason/Content/ToolCalls` → `unexpected upstream response`、Usage 字段映射，均与 `aijob_agent.go:69-94`、`ai.go:1385-1432` 一致；`:267-269` server 转换完整。 |
| 调用方覆盖/主 SSE 边界 | **已满足** | 逐一核对：`aiChatCompletion*`（`aijob_agent.go:24-47`）、`aiChatAgentWith`（`:154-275`）、`execPipelineLLM`（`pipeline.go:153-223`）、`aiChatOnce`/`aiChatRefine`（`ai.go:832-891`）、`aimemory_extract.go:112-122`、`mail_advice.go:100-128`、`email_format.go:32-40`、`aicompact.go:138-148`、`aipet.go:214-225`、`pet_memory.go:128-136`、`pet_reactor.go:311` 均经 `aiChatRound`；主 SSE `aichat.go:194`/`streamAIChatRefine` `:613-639` 直连 `aiClient`，V2 `:270` 未迁移声明准确。 |

**B-04 结论**：关闭。`_thinking` 非 bool 键是否仍删除、false 时已有 `chat_template_kwargs` 的处理、`aiChatRound` 对 `s.cfg==nil` 的边界见 N-05（均为非阻断细化）。

### B-05 — FS `FSError`/顺序/上下文/输出/错误：**主契约已关闭（N-01 澄清）**

| 检查点 | 结论 | 证据/说明 |
|---|---|---|
| `FSError`/校验顺序 | **已满足（主要）** | V2 `§4.3:155-160` `FSError{Code,Message,Size}`；`:196-209` 明确 `List` invalid_path/read_dir_failed、`Read` 的 path_required→invalid_path→file not found/is_dir→offset_beyond(带 size)→limit→read file failed/binary→readFileWindow、`Write` 的 fsWriteUnder 文案（path is required/content too large/invalid file name/invalid path/prepare user root failed/write file failed）、`Search` 的 rag_disabled→query_required→topK→search_failed，顺序与 `aitools.go:841-998` 基本逐项一致；`:875,905,964,976` 等源码文案核对相符。 |
| 上下文 `aiToolRunCtx` | **已满足** | V2 `:209,216` 明确 Search 使用工具传入的 `aiToolRunCtx(ctx)`；`execSearchFiles` 移除 `s.rag==nil`/query/topK 预检查，全部交 Provider；对应 `aitools.go:962-975` 的后台/断连语义。 |
| 输出 path/目录 size | **已满足** | V2 `:168,172,180,196` 明确 `List` path 空→`/` 否则入参原值、`Read`/`Write` path 为 cleanRel 带前导 `/`、`FSEntry` 目录不输出 size；`:213,216` 工具格式化；对应 `aitools.go:841-845,859-867,917-923` 与 `fsx.go` 结果。 |
| fake FS 隔离/空 hits hint | **已满足** | V2 `:215-216` 明确钩子留在工具、fake FS 可用 `rag==nil`/`workspaces==nil` 隔离、Provider 返回截断后的 Content、工具保留空 hits hint（当前 `aitools.go:979-998` 的 hint 文案）；`:472` T2 增加 fake/逐字段断言。 |
| `Search` topK 参数与“移除 topK 处理” | **NON-BLOCKING（N-01）** | V2 `FS.Search` 签名（`:147`）接收 `topK int`，但 `:216` 写工具“移除 query/topK 处理，全部交 Provider”，同时 `:208` 让 Provider 归一出界 topK；工具仍需从 `args["topK"]`（float64）解析出 int 才能传参（`0`/非法→Provider 默认 5，1..10 透传）。需明确工具保留“类型解析”还是改接口传原始 args，否则实现者可能丢 topK。 |
| `Write` 错误 `"invalid root"`/`Read` offset/limit 解析 | **NON-BLOCKING（N-01）** | `fsx.go` 的 `fsWriteUnder` 在 `root==""` 返回 `"invalid root"`（`fsx.go` 中 `if root == ""`），V2 `:204` 未列出；`Read` 签名 `offset int64, limit int` 需要工具从 `args` 解析（现有 `aitools.go:889-902`），V2 `:214` 未明确解析归属；建议补齐文案/参数解析职责和 T2 断言。 |

**B-05 结论**：关闭；仅需澄清 topK/offset/limit 解析与 `invalid root` 文案（N-01），不构成重新设计阻断。

---

## 新发现问题 / 前序 N 项处理

### N-01 — FS 参数解析归属与 `invalid root` 错误文案需明确（NON-BLOCKING，验收前建议修复）

- **证据**：`§4.3:147,205-209,216` 的 `FS.Search(... topK int)` 与“移除 topK 处理”矛盾；`§4.3:145,202,214` 的 `Read(... offset int64, limit int)` 未说明 `offset/limit` 从 `args` 解析位置；`internal/server/fsx.go` `fsWriteUnder` 在 `root==""` 返回 `"invalid root"`，V2 `:204` 的错误表未列；`§4.3:196` 的 `os.ReadDir` 错误码写 `invalid_path`/`read_dir_failed` 需统一为实际 `read_dir_failed` 语义（消息仍 `"read dir failed: "+err`）。
- **建议**：明确工具只负责 `args` 类型解析（offset/limit/topK）还是修改 `FS` 接口传原始值；统一 `FSError.Code` 与 Message；补 `"invalid root"` 映射；T2 增加 topK 合法/缺省/越界、offset/limit 边界与空 root 用例。

### N-02 — T2/T7 的 `&Server{}` FS 测试需涵盖 Write/Read 空 RootAbs 与 FSError 映射（NON-BLOCKING）

- **证据**：V2 `:210` 承诺 `&Server{}`/cfg nil 下 List/Read/Write/Search 不 panic；`:472` T2 只列 List/Read/Search 的 `&Server{}` 断言，未列 Write；`:477` T7 只测 `capabilities()`/FS List；`:472` 未显式断言 fake FS 返回 `*FSError` 时工具映射为 `map{"error": Message}`。
- **建议**：T2 补 `&Server{}` Write（`scope.RootAbs` 空→`invalid path` 或 `fsWriteUnder` 安全行为，按设计选择）、fake FS 返回各类 `FSError` 的 map 断言；T7 补 `&Server{}` 默认 Registry 5 Provider 清点与无 panic。

### N-03 — Notify 薄包装 `:333` 伪代码笔误与 ctx 说明已可确定（NON-BLOCKING）

- **证据**：V2 `:333` 写 `currentOrgID(currentUserID(currentUserName(ctx)))`（括号嵌套笔误，应为分别取三个值）；同句又留“如实现中考证 iris ctx 的 Done/Value 与 Request().Context() 不一致则直接传 iris ctx”。核对 Iris v12.2.11 `context.go:6562-6625`：`Deadline/Done/Err` 直接委托 `request.Context()`，`GetUserEmail`/`UserHasFeature` 用 `QueryRowContext`，因此 `ctx.Request().Context()` 的取消/超时语义等价；仅 `Value` 字符串键不同，但 DB 调用不依赖 `Value`。
- **建议**：修正伪代码为 `orgID, userID, userName := currentOrgID(ctx), currentUserID(ctx), currentUserName(ctx)`；将 ctx 说明改为已核对结论（或直接传 iris ctx 并注明理由），避免实施者保留不确定分支。

### N-04 — `StoreArtifact` 缺 `OrgID/UserID`，`workspaceListByTask` “字段一一对应”不完整（NON-BLOCKING）

- **证据**：V2 `§4.3:363-368` `StoreArtifact` 字段无 `OrgID/UserID`；真实 `workspace.Artifact`（`internal/workspace/workspace.go:38-53`）有 `OrgID/UserID`；V2 `:377` 称转换“字段一一对应”并保持 `[]workspace.Artifact`，转换后这两个字段会归零。现有 S3 helper 测试 `workspace_artifacts_test.go:173,191,234` 只访问 `.Path`，故当前不失败，但 T6 `:476` 声称“字段完整”。
- **建议**：在 `StoreArtifact` 补 `OrgID/UserID`（并在 Provider 映射 `workspace.Artifact` 全字段），或明确 helpers 只保证子集字段并在测试中按实际访问断言；T6 增加 `.Version/.Path` 之外字段检查。

### N-05 — LLM 细节边界（NON-BLOCKING）

- **证据**：V2 `:260` 写“`_thinking` 存在且为 bool 则覆盖并删除”，而真实 `aiChatRound`（`aijob_agent.go:57-62`）对非 bool 值也会删除该键（只是不覆盖 thinking）；`:261` 仅说 false 不写 `chat_template_kwargs`，未说明调用方若已带该键时是否保持（当前代码不删除旧键）。`LLMGateway` 去掉 `Stream`（实际 `aiChatRound` 恒 true，可接受）；`aiChatRound` 服务器侧仍读取 `s.cfg.AI.Chat.Thinking`（`:51`），`&Server{}`/cfg nil 调 `aiChatRound` 仍需 guard 或明确仅 T7 不调用 LLM 路径（V2 `:411` 只保证 `capabilities()`/默认 Provider 构造 guard，未保证 `aiChatRound`）。
- **建议**：明确非 bool `_thinking` 也删除、false 时既有 `chat_template_kwargs` 处理；若要求 `&Server{}` 安全则给 `aiChatRound`/`aiChatCompletion` 的 cfg 读取加 guard 或明确调用前置条件；T5 补非 bool `_thinking`/已有 `chat_template_kwargs` 用例。

### N-06 — Registry 零值/未注册语义与部分消费者 nil Provider 边界（NON-BLOCKING）

- **证据**：V2 `:132-135` 对零值 `Registry{}` 同时写“`Register` 返回错误/或方法要求 NewRegistry”与“实现时 `Register` 懒初始化 map”；需二选一；T1 `:471` 要求“零值安全”。`:134` 说 `ErrNotRegistered` 用于 `Provider(name)` 等需显式报错场景，但 `Provider` 签名仍返回 `(string,bool)`；需明确是否另加 `Resolve`。若 `Server.caps` 被测试替换为仅含某能力的 Registry，`s.capabilities().FS/LLM/MCP/Notify` 可能为 nil，设计仅对 Store helper 写了 `store==nil` 短路；FS/Notify/LLM/MCP 工具直接 `.List/.Send/.Round` 前是否需 nil 检查未明确（T2/T4/T5/T6 的 fake Registry 若省略其他能力可能触发 nil 调用）。
- **建议**：确定零值 `Registry` 行为（建议懒初始化 map + 并发安全，或统一要求 NewRegistry 且 Register 返回 Err）；明确 `Provider`/`ErrNotRegistered` API；为各消费者默认 nil Provider 定义安全错误/降级并在测试覆盖。

### N-07 — 文档/治理与上游范围（NON-BLOCKING）

- **证据**：V2 `§1.2:45` 已明确 S4 是 P1 Capability 子集、不等同 P1 全量验收，`§8:486` 也写明；上游 `DEL-102` Roadmap P1（`:475-489`）含 `runtime` capability/`internal/agent`/`internal/runtime` 与“所有 AI 入口经 AgentRuntime/capability”的完整验收，S4 未包含这些（明确延后）；主 SSE `handleAIChat`/`streamAIChatRefine` 未迁移（V2 `:270` 已声明），应继续在报告/验收中保留。
- **证据（治理）**：`MANIFEST.md` V2 顶部元数据仍写 `Manifest Version：V1`（`MANIFEST.md:18` 与首屏/阶段信息不一致），且 `DEL-151` 仍 `NOT_CREATED`；`DESIGN_CAPABILITY_SEAMS.md` 当前为 V2，`DEL-149` 状态需 Maintainer 更新；不影响设计结论。
- **建议**：Manifest 元数据版本/交付物状态由 Maintainer 同步；验收文档明确 S4 子集与 S5 遗留清单（runtime/AgentRuntime/web/main SSE）。

---

## 核对通过项汇总

1. **B-01**：`NotifyScope.UserName`（V2 `:309-313`）→ `sendEmailFor`（`:329-332`）→ `UserNotifyEvent.UserName`（`:330`）链路完整；`IsJob` 已删；`s.bus` nil 入口保护（`:331`）；`ErrNotify*` 哨兵与 server 别名（`:85-88,105`）兼容 `aitools.go:1994-2002,2024-2026`。Iris ctx 取消语义已核对（v12.2.11 `context.go:6562-6625`），DB 调用 `users.go:596-602`/`user_org_feature.go:181-193` 只用 `QueryRowContext`。
2. **B-02**：`pathfs.go`/`fsx.go` 已在 V2 `:450,455` 修改边界，cfg nil 默认 `AllowSymlink=false`/无 hidden（`:195,211,460`）；`buildCapabilityRegistry`/`capabilities()` 的 `s==nil`/`cfg==nil`/`workspaces==nil` guard（`:404-411`）明确；与 `pathfs.go:50-59,159-179,194-245`、`fsx.go:36-80` 对齐。
3. **B-03**：动态读取 `s.workspaces`（`:371,378`）、helpers 改判 Provider（`:375-377`）、nil Service no-op/`ErrDisabled` 归一（`:372`）、`workspaceListByTask` 转回 `[]workspace.Artifact`（`:377`）覆盖现有 `workspace_artifacts_test.go:306-334` 和 `workspace/service.go:275`；fake `srv.caps` 路径 T6 `:476` 明确。
4. **B-04**：V2 `:258-269` 的 `_thinking` 优先级、克隆、`chat_template_kwargs`、model/stream/stream_options、headers、非 200、空响应、ToolCalls Type/Usage 映射与 `aijob_agent.go:50-95` 一致；调用方清单覆盖 `aicompact`/`aimemory_extract`/`pet_memory`/`aipet`/`mail_advice`/`email_format` 及 pipeline/agent/refine；主 SSE 未迁移声明准确。
5. **B-05**：V2 `:142-216` 的 `FSError`/校验顺序/上下文/path/目录 size/hits 截断/空 hits hint/fake 隔离与 `aitools.go:841-998` 对齐；`execSearchFiles` 移除 rag 预检查、查询/错误映射由 Provider 承担（`:205-209,216`）成立，仅 N-01 参数解析/`invalid root` 需补齐。
6. **配置/装配/范围**：V2 `§5.1-5.2:399-439` 的 `buildCapabilityRegistry` 错误前缀 `init capabilities:`、`newWithDeps` 顺序、`CapabilitiesConfig`/`ResolvedCapabilities`/`config.yaml` 与现有 `ExecutionLog`/`WorkspaceArtifacts` 模式一致；`§5.3:455-456` 无新迁移/路由/前端/`go.mod`/`internal/pipeline`/`internal/events` 变更，E2E schema 保持 33 正确；`§1.2:45`/`§8:486` 如实声明 S4 是 P1 子集。

---

## 结论与是否可进入实施

- **整体结论**：**CONDITIONAL PASS**（**0 个 BLOCKING**；B-01~B-05 均已关闭；N-01~N-07 为非阻断条件）。
  - B-01~B-05 核心缺陷已按第 1 轮意见修订，设计文本与现状源码的关键行为/安全/兼容边界基本一致；无新的阻断性正确性/安全/验收缺陷。
  - 剩余 N-01~N-07 主要是契约细节/测试补充/文档治理：`FS.Search` topK 与 `Read` offset/limit 的解析归属及 `invalid root` 文案、`&Server{}` FS Write 测试、Notify 伪代码/ctx 说明、`StoreArtifact` 字段完整性、LLM 非 bool `_thinking`/cfg nil、Registry 零值/nil Provider、Manifest 版本与 S4 子集说明。
- **是否可进入实施**：**可以进入实施（CONDITIONAL PASS，附非阻断条件）**。建议在实施前/实施中完成 N-01~N-07（尤其 N-01 参数解析/错误文案、N-04 字段、N-06 nil Provider/零值），并按 T1~T8 补齐对应断言；若治理要求所有条件先落设计 V2.1，则先更新设计再进入实施。**本审查结论不代表用户批准、验收或提交/实施授权**。
- **声明**：本次仅静态审查与只读命令（`git status`/`git rev-parse`/`ls`/`grep`/`sed`/`head` 及 module cache 只读查看），未运行 Go 测试/构建（设计未实施），未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件 `DESIGN_REVIEW_CAPABILITY_SEAMS_ROUND2.md`。`MANIFEST` 中 `DEL-151` 仍为 `NOT_CREATED`、顶部版本文字待 Maintainer 更新（本次未修改）。
