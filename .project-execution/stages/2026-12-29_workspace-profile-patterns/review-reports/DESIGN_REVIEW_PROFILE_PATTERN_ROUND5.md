# Workspace Profile 与渐进式固化（P2-2）详细设计 V5 独立设计审查报告（第 5 轮）

## 首屏摘要（面向人）

- **一句话结论**：**CONDITIONAL PASS**。第 4 轮唯一 BLOCKING **B-06 已关闭**：V5 在 server 适配层显式定义 `PatternSuggestion`/`PatternConfirmResult` 并使用 P2-1 真实类型 `workflow.Workflow`/`workflow.Version`/`workflow.Simulation`（`§5.2:175-183`，源码 `internal/workflow/workflow.go:39-84` 存在对应类型），`internal/pattern` 代码块已无这两个 DTO；`Signature` 增 `ExcludedWriteSteps` 字段（`§5.1:130`）；`§1.1:25` 签名已与 `§5.1:158-160` 完全一致；`ListExecutionEvents` 补返回签名 `([]events.Event, error)`（`§5.2:184`）；handler 接入明确把 `orgID,userID` 从 `aichat.go:75` 提前到网关解析之前（`§5.2:192`，源码 `aichat.go:58` 为 Gateway、`:75` 为 owner；设计行号误写 `:63`，见 N-17）。B-01~B-05 保持关闭（B-05 仅保留重试 attempt 边界 R-01）。**无新增 BLOCKING**；仍有 N-15~N-18 非阻断残留：`§5.2:191` 仍引用已从 `§5.1` 移除的 `pattern.Service`（`Server.patterns *pattern.Service`）且 `§5.2:185`（统一 `workflow.ErrDisabled`）与 `§5.2:191`（“对应 `ErrDisabled`”）矛盾；`§1.1:29` 仍写 `server.PatternConfirmResult` 自我限定；`§4:111` 与 `§4:110` 对 `Activate` 重复描述；`§5.2:192` 行号 `:63` 应为 `:58`；`ListExecutionEvents` 未定义不存在/跨 owner/非 done 的返回语义；`Pattern.ExcludedWriteSteps` 注释聚合口径、`pattern.Definition`“同构”措辞、OccurredAt 来源、T2/T5 测试缺口等。建议在实施中落实这些修正，无需再开设计审查轮次。
- **当前状态**：`DEL-230` 第 5 轮独立设计审查完成（仅静态只读；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；`DEL-225` V5 可进入实施授权流程（授权本身由用户/治理流程决定）。
- **用户需要做什么**：可按治理流程对 `DEL-225` V5 进行实施授权；要求 Designer/Implementer 在实施中落实 N-15~N-18（尤其删除或定义 `Server.patterns`、统一 `ErrDisabled` 口径、修正 `:63`→`:58`、补 `ListExecutionEvents` 边界语义与 T2/T5 断言）。
- **关键要点**：
  1. **B-06 关闭**：`§5.2:175-183` 明确“server 适配层 DTO（使用 P2-1 真实类型；零依赖 `internal/pattern` 不引用它们）”，`PatternConfirmResult{Workflow workflow.Workflow; Version workflow.Version; Simulate workflow.Simulation}`、`PatternSuggestion{Key, LastSeenAt, Steps, ExecutionIDs, Count, ExcludedWriteSteps}` 定义完整；`§5.1:117-161` 已不含 `Service`/这两个 DTO；`§5.1:142-145` 定义 `ErrPatternNotFound`/`ErrNoPattern`；`§5.1:130` `Signature.ExcludedWriteSteps`；`§1.1:25` 与 `§5.1:158-160` 三函数签名一致；`§5.2:184` `ListExecutionEvents(...) ([]events.Event, error)`；`§5.2:192` handler 方案与 `aichat.go:58/75` 源码语义一致（行号需修正）。
  2. **B-01~B-05 保持关闭**：真实事件映射（`§5.1:163-166`）、`BuildDraft` 省略 `needs`/DTO（`§5.1:152-160,171`）、只读门禁与 `CreateDraft` 前校验（`§5.1:167-169`、`§5.2:187-190`）、脱敏正则/注册表（`§5.1:167-169`）、仅 `step.started`（`§5.1:165`）均未回退；E2E 计数 `72/36/36` 正确（当前 70/35 + 1 对迁移）。
  3. **N 项残余（NON-BLOCKING）**：见 N-15~N-18；包括 `§5.2:191` `Server.patterns *pattern.Service`（`pattern.Service` 已从 `§5.1` 删除，类型无定义）、`§5.2:185` 与 `:191` 的 `ErrDisabled` 口径冲突、`§1.1:29` `server.PatternConfirmResult` 限定写法、`§4:111` 重复 `Activate` 描述、`§5.2:192` `:63` 行号笔误（实际 `:58`）、`ListExecutionEvents` 无记录/跨 owner/非 done 语义、`Pattern.ExcludedWriteSteps` 聚合口径、`pattern.Step` 非严格同构措辞、R-01 重试 attempt、T2/T5 测试缺口。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-230` |
| Stage | `2026-12-29_workspace-profile-patterns` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-29 |
| 文档类型 | `DESIGN_REVIEW`（第 5 轮复审） |
| 审查对象 | `DEL-225` Workspace Profile 与渐进式固化（P2-2）详细设计 V5 |
| 前序审查 | `DEL-226`（FAIL：B-01~B-04）、`DEL-227`（FAIL：仅 B-05）、`DEL-228`（FAIL：仅 B-06）、`DEL-229`（FAIL：B-06 残留） |
| 前序决策 | `DEL-224` / `DEC-20261229-008` |
| 上游基线 | `BASELINE-WORKFLOW-VERSIONING-V1`（P2-1，schema 35；当前 `e2e_schema_digest.go:16-17` 70/35、`e2e_bootstrap.go:29` 35） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer（非 Maintainer/Designer），未参与 P2-2 设计或实施；仅依据只读设计/治理文档、现状源码与只读命令独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或实施授权。 |
| 本轮结论 | **CONDITIONAL PASS**（0 项 BLOCKING；B-06 已关闭；B-01~B-05 保持关闭；N-15~N-18 为 NON-BLOCKING 实施期修正项） |

---

## 审查对象版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-29_workspace-profile-patterns/MANIFEST.md` | V6（登记 `DEL-225` V5 SUBMITTED、`DEL-226`~`DEL-229` VERIFIED、`DEL-230` NOT_CREATED；文件头仍 `Manifest Version：V2`） |
| 详细设计（受审） | `.../design/DESIGN_PROFILE_PATTERN.md` | `DEL-225` V5（225 行） |
| 第 1~4 轮审查报告 | `.../review-reports/DESIGN_REVIEW_PROFILE_PATTERN.md`、`..._ROUND2.md`、`..._ROUND3.md`、`..._ROUND4.md` | `DEL-226`~`DEL-229` |
| 启动决策 | `.../decisions/DECISION_RECORD_PROFILE_PATTERN_DESIGN_SCOPE.md` | `DEL-224` / `DEC-20261229-008` |
| 重点核对源码 | `internal/workflow/workflow.go:39-84`（`Workflow`/`Version`/`Simulation`）、`internal/server/aichat.go:52-81`（Gateway `:58`、owner `:75`）、`internal/db/execution_events.go:29-217`、`internal/server/auth.go:201-220`（`currentOrgID`/`currentUserID` 读取 ctx values，可提前调用） | 只读 |

---

## 方法与限制

1. **静态只读核对**：逐项核对 `DEL-229` 的 B-06 子项在 V5 的落点（DTO 定义、字段类型、`Signature` 字段、§1.1/§5.1 签名、`ListExecutionEvents` 返回签名、handler 插入说明、`Service` 包装移除），并读取 `internal/workflow/workflow.go`、`internal/server/aichat.go`、`internal/server/auth.go`、`internal/db/execution_events.go` 验证类型与行号/调用可行性。
2. **只读命令**：`grep`/`sed` 核对 V5 文本中 `PatternConfirmResult`/`PatternSuggestion`/`Service`/`ErrDisabled`/`:63` 等引用与 `aichat.go:52-81`、`workflow.go:39-84`；`git status`（未改任何文件，仅新增本报告）；未运行测试/构建（设计尚未实施）。
3. **限制**：结论针对 V5 文本的自洽性与可实现性，不验证尚未编写的实现行为。

---

## B-06 关闭核对

| B-06 子要求 | V5 证据 | 结论 |
|---|---|---|
| server 适配层显式定义 `PatternSuggestion`/`PatternConfirmResult` | `§5.2:175-183` 代码块定义 `PatternSuggestion{Key, LastSeenAt string; Steps, ExecutionIDs []string; Count, ExcludedWriteSteps int}`、`PatternConfirmResult{Workflow workflow.Workflow; Version workflow.Version; Simulate workflow.Simulation}`；`§5.1:117-161` 代码块不含这两个 DTO；`internal/workflow/workflow.go:39-84` 有 `Workflow`/`Version`/`Simulation` 公开类型，`server` 可 import `workflow` | 通过 |
| 真实 `workflow.Workflow`/`Version`/`Simulation` | 字段直接引用 `workflow.*`（`§5.2:179-181`）；`§5.2:190` 返回 `PatternConfirmResult{Workflow, Version, Simulate}` 与 P2-1 `CreateDraft`/`Validate`/`Simulate` 返回类型匹配（`internal/workflow/service.go`） | 通过 |
| `Signature.ExcludedWriteSteps` 承载 `excludedWrite` | `§5.1:130` `Signature` 增 `ExcludedWriteSteps int`；`§5.1:158` `ExtractSignature(..., excludedWrite int)`；`§5.1:139` `Pattern.ExcludedWriteSteps` 可经 `Signature` 聚合；`§5.2:186` `PatternSuggestion` 同名字段 | 通过（聚合口径见 N-18） |
| `§1.1` 签名与 `§5.1` 一致 | `§1.1:25` 与 `§5.1:158-160` 的 `ExtractSignature`/`Cluster`（含 `now time.Time`）/`BuildDraft` 三函数签名逐字一致 | 通过 |
| `ListExecutionEvents` 返回签名 | `§5.2:184` `db.ListExecutionEvents(ctx, orgID, userID, executionID) ([]events.Event, error)`；`db` 已 import `internal/events`（`execution_events.go:9`），依赖方向可行 | 通过（未定义不存在/跨 owner/非 done 语义，见 N-17） |
| handler 提前取 owner 等价插入点 | `§5.2:192` 将 `orgID,userID := currentOrgID(ctx), currentUserID(ctx)` 从 `aichat.go:75` 提前到网关解析之前（原 `:75` 改为复用，避免重复声明且保持无效网关不创建 `ai_runs`）；`currentOrgID/currentUserID` 读 `ctx.Values()`（`auth.go:201-220`），可在 handler 前段调用；`aichat.go:58` 为 Gateway | 通过（设计行号误写 `:63`，见 N-17） |
| 移除重复 `Service` 包装 | `§5.1:117-161` 已无 `type Service struct{}`/方法，仅保留包级函数；**但 `§5.2:191` 仍写 `Server.patterns *pattern.Service`（类型已无定义），`§1.1:28` 仍写 `Server.patterns`**；`§5.2:185` “统一返回 `workflow.ErrDisabled`”与 `§5.2:191` “对应 `ErrDisabled`”口径不一致 | 核心通过；残留 N-15（非阻断） |

- **B-06 结论**：**已关闭**。所有实质契约项（DTO 定义/真实类型、`Signature` 字段、签名一致、返回签名、handler 插入方案、`pattern` 包去 Service 包装）均已落地；`Server.patterns`/`ErrDisabled` 残留为文档/字段级 N-15，不构成新的安全/正确性阻断。

---

## 复核 B-01~B-05 与 N-01~N-14

| 项 | V5 状态 | 证据/残余 |
|---|---|---|
| B-01 | 保持关闭 | `§5.1:163-166` 映射 `tool.call`/`step.started`，`step.finished`/`step.skipped`/其它 kind 跳过；与 `events.go:26-38`、`execution_shadow.go:161-191`、`aichat.go:522-526` 一致。 |
| B-02 | 保持关闭 | `§5.1:171` 省略 `needs`（nil 顺序），`§5.1:152-160` DTO；`§5.2:189` 校验前置；T3 `§7:207` 断言 `Validate()`/`Layers()`。 |
| B-03 | 保持关闭 | `§5.1:169` 只读门禁（存在性/`Access != inference`/`!NeedApproval`/黑名单）；`§5.2:187-190` `CreateDraft` 前二次校验、不 Publish；T4 `§7:208`。 |
| B-04 | 保持关闭 | `§5.1:167-169` 严格正则+长度+注册表；T3；`§5.1:121` Kind 注释已清理。 |
| B-05 | 保持关闭 | `§5.1:165` 仅 `step.started`，忽略 `step.finished`/`step.skipped`；T3/T4 `§7:207-208` 一步一信号；**R-01 仍为非阻断**：重试时 `execution_shadow.go:161-171` 每个 attempt 会再次发 `step.started`，无 stepId/attempt 去重（建议实施时定义按 stepId 去重或注明 attempt 计数）。 |
| N-01 | 基本处理 | `ListExecutionEvents` 返回签名已补（`§5.2:184`）；`ListRecentDoneExecutions`/`ExecInfo` 已定义（`§5.2:184`）；残余：不存在/跨 owner/非 done 时返回 `nil,nil`/空切片还是错误未写（N-17）。 |
| N-02 | 基本处理 | `§1.1:25` 签名已与 `§5.1:158-160` 一致；`OccurredAt` 来源（executions.started_at/finished_at/event.ts）仍未指定（N-18）。 |
| N-03 | 已处理 | `PatternSuggestion`/`PatternConfirmResult` 已定义（`§5.2:176-183`）；`ErrPatternNotFound`/`ErrNoPattern` 已定义（`§5.1:142-145`）；`§1.1:29` `server.PatternConfirmResult` 自我限定措辞为 N-15。 |
| N-04 | 基本处理 | `Signature.ExcludedWriteSteps` 已加（`§5.1:130`）；`Pattern` 字段注释仍写“由 ExtractSignature 入参 excludedWrite 写入”而非经 Signature 聚合（N-18）；`§5.1:171` 仍称 `pattern.Definition` 与 `pipeline.Definition` 同构而 `Step` 仅 `id/uses/with`（输出子集可接受，建议改措辞，N-18）。 |
| N-05 | 已处理 | `§4:110` `profile.DomainEvent` 字段列表；审计读取入口仍可后续补充（非阻断）。 |
| N-06 | 已处理（重复） | `§4:110` `Activate` 目标存在/归属校验与 `ErrNotFound`；`§4:111` 仍保留 V3 旧 `Activate` 句重复（N-16）。 |
| N-07 | 基本处理 | `§5.2:192` 已明确 owner 提前获取与 `ctx.Request().Context()`、DB 错误 warn；残余：网关行号写成 `:63`（实际 `aichat.go:58`，`:63` 为 trace 校验注释，N-17）；MCP 大写/长名过度排除未说明（N-18）。 |
| N-08 | 部分处理 | `§5.2:185` 统一 `workflow.ErrDisabled`；但 `§5.2:191` 仍重复且写“对应 ErrDisabled”并列 `Server.patterns *pattern.Service`（与已删除的 `pattern.Service` 矛盾）；需删除 `Server.patterns` 或定义其类型并统一哨兵（N-15）。 |
| N-09 | 保持合理 | `§5.2:189` 校验前置；P2-1 `Validate` 仍在 `CreateDraft` 后（服务端规则残余失败语义）仍非阻断。 |
| N-10 | 保持关闭 | `§5.1:166` 其它 kind 跳过、不解析/不记录 payload；`§5.1:121` Kind 注释正确。 |
| N-11 | 基本处理 | T3/T4 已补一步一信号等；仍缺：重试/多 attempt（R-01）、`ExcludedWriteSteps` 聚合断言、T2 `Activate` 目标不存在/跨 owner/重复名/JSON 非法、T5 具体 handler 入口断言（N-18）。 |
| N-12 | 基本处理 | `§1.1:25` 已清理；残余 `§1.1:28` `Server.patterns` 无类型、`§1.1:29` `server.PatternConfirmResult` 写法（N-15）。 |
| N-13 | 部分 | `§4:110` DomainEvent 为内联字段描述；`§4:111` 重复；`§5.2:179` 格式已修；line ref 见 N-17。 |
| N-14 | 基本处理 | `§5.1` 已删除重复 `Service` 包装；但 `§5.2:191` 仍引用 `pattern.Service`（N-15）。 |

---

## 新发现问题（均 NON-BLOCKING）

### N-15（文档/类型残留）：`Server.patterns *pattern.Service` 引用已删除类型，`ErrDisabled` 口径矛盾

- **证据**：`§5.1:117-161` 已无 `pattern.Service`，但 `§5.2:191` 仍写“`s.profiles == nil`/`s.workflows == nil`/`s.patterns == nil` 时返回对应 `ErrDisabled`，不静默忽略；`Server.patterns *pattern.Service`（N-08）”；`§1.1:28` 仍写 `Server.patterns`；`§5.2:185` 则说三者 nil 时“统一返回 `workflow.ErrDisabled`”，与 `:191` “对应 `ErrDisabled`”不一致；`pattern` 包无 `ErrDisabled`（`§5.1:142-145` 仅 `ErrPatternNotFound`/`ErrNoPattern`）；`§1.1:29` 在 server 包描述中写 `server.PatternConfirmResult` 自我限定。
- **建议**：实施时删除 `Server.patterns` 字段与 `:191` 重复句（`SuggestPatterns`/`ConfirmPattern` 仅依赖 `s.db`/`s.workflows`，nil 时统一返回 `workflow.ErrDisabled`），或在 `pattern`/server 明确定义其类型与 `ErrDisabled`；`§1.1:29` 改为 `PatternConfirmResult`；不阻断实施。

### N-16（文档残留）：`§4:111` 与 `§4:110` 对 `Activate` 重复/不一致描述

- **证据**：`§4:110` 已写 `Activate` 先校验目标存在且属该 org/user（否则 `ErrNotFound`）再同事务切换；`§4:111` 仍保留 V3 旧句“`Activate` 事务内 `UPDATE ... SET active=0 ...` 再置目标 `active=1`”，未含存在性/归属校验且重复。
- **建议**：合并为单处完整描述（删除 `§4:111` 重复句），并补 `Update` 不改 `active/owner` 的 SQL 约束说明；不阻断。

### N-17（事实/行号与语义）：handler 行号 `:63` 应为 `:58`；`ListExecutionEvents` 边界语义未定义

- **证据**：`§5.2:192` 写“网关解析（`:63`）之前”，但源码 `internal/server/aichat.go:58` 为 `gw, ok := s.cfg.AI.Chat.Gateway(req.Gateway)`，`:63` 为 QAId/SessionId 注释（`:64` 起 `validTraceID` 校验），`:75` 为 `orgID, userID := currentOrgID(ctx), currentUserID(ctx)`；`§5.2:184` `ListExecutionEvents` 返回 `([]events.Event, error)` 但未定义不存在/跨 owner/非 done 时返回 `nil,nil`、空切片还是 `ErrNotFound`/`ErrExecutionNotFound`；`ListRecentDoneExecutions` 的 `limit` 上限/排序字段（`started_at` 或 `finished_at`）未写明。
- **建议**：修正行号为 `aichat.go:58`（并把 owner 获取上移到其前）；在 `§5.2:184` 明确 `ListExecutionEvents` 过滤 `status='done'`、跨 owner/不存在返回空 + nil（或指定错误哨兵）与 `ListRecentDoneExecutions` 排序/limit 上限；不阻断。

### N-18（措辞/测试边界，延续 N-04/N-07/N-11/R-01）

- **证据**：`§5.1:139` `Pattern.ExcludedWriteSteps` 注释写“由 ExtractSignature 入参 excludedWrite 写入”，实际应先写入 `Signature.ExcludedWriteSteps`（`:130`）再由 `Cluster` 聚合，需明确聚合口径（求和/最大/按 execution）；`§5.1:171` 仍称 `pattern.Definition` “与 `pipeline.Definition` 同构”而 `pattern.Step` 仅 `id/uses/with`（缺 `needs/when/if/retry`，作为输出子集可接受，建议称“同构子集”）；`OccurredAt` 来源未定义；`§5.1:165` 仅取 `step.started` 在重试（`execution_shadow.go:161-171` attempt 变化）时会多次出现，需定义按 stepId 去重或注明按 attempt 计数（R-01）；`§5.1:169` MCP 工具名（`aitools_mcp.go:22-28` 保留大写、长度无界）可能被 `^[a-z][a-z0-9_-]{0,63}$` 过度排除；T2 缺 `Activate` 目标不存在/跨 owner/重复名/JSON 非法，T5 缺具体 handler 入口断言。
- **建议**：实施时明确 `ExcludedWriteSteps` 聚合口径、`pattern.Definition` 子集措辞、`OccurredAt` 取值、重试信号去重/计数规则、MCP 名称兼容策略，并补 T2/T5/T3 断言；不阻断实施。

---

## 结论与是否可进入实施

- **整体结论**：**CONDITIONAL PASS**。
  - **BLOCKING：0 项**。第 4 轮 B-06 已关闭：`PatternSuggestion`/`PatternConfirmResult` 在 server 适配层显式定义并使用真实 `workflow.Workflow`/`Version`/`Simulation`（`§5.2:175-183`）；`Signature.ExcludedWriteSteps` 已加（`§5.1:130`）；`§1.1:25` 与 `§5.1:158-160` 签名一致；`ListExecutionEvents` 补返回签名（`§5.2:184`）；handler 提前取 owner 方案成立（`§5.2:192`，行号需修）；`§5.1` 已移除 `Service` 包装。B-01~B-05 保持关闭；E2E 计数 72/36/36 正确。
  - **NON-BLOCKING**：N-15~N-18（`Server.patterns`/`ErrDisabled` 残留、`§4:111` 重复、`:63`→`:58` 与 `ListExecutionEvents` 边界语义、聚合/措辞/重试/MCP/T2/T5 细节）。
- **是否可进入实施**：**可进入实施授权流程**（设计层面无阻断；条件为实施中落实 N-15~N-18，尤其删除或定义 `Server.patterns` 并统一 `ErrDisabled`、修正行号与 T2/T5 断言；无需再开设计审查轮次）。是否批准实施仍由用户/治理流程决定，**本审查结论不代表用户批准、验收或实施/提交授权**。
- **声明**：本次仅静态审查与只读命令（`grep`/`sed`/`git status`；设计未实施，无测试/构建可运行），未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件 `DESIGN_REVIEW_PROFILE_PATTERN_ROUND5.md`（`DEL-230`）。Manifest 中 `DEL-230` 的登记与版本号由 Maintainer 后续按治理流程更新。
