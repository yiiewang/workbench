# Workspace Profile 与渐进式固化（P2-2）详细设计 V4 独立设计审查报告（第 4 轮）

## 首屏摘要（面向人）

- **一句话结论**：**FAIL**。V4 解决了 V3 B-06 的一部分（`PatternConfirmResult`/`PatternSuggestion` 已从零依赖 `internal/pattern` 代码块移出；`pattern.ErrPatternNotFound`/`ErrNoPattern`、`Service` 方法完整签名已补；`§5.1:121` Kind 注释已清理；`profile.DomainEvent` 字段与 `Activate` 目标存在性/归属校验已补），但 **B-06 仍未关闭**：`PatternConfirmResult` 与 `PatternSuggestion` **在 server 适配层也没有定义**（全文只有引用：`§1.1:29` `server.PatternConfirmResult`、`§5.2:180-184` `PatternSuggestion`/`PatternConfirmResult{Workflow, Version, Simulate}`，无字段类型/Go 声明，真实 `workflow.Workflow`/`workflow.Version`/`workflow.Simulation` 仅出现在 §1.1:29 的括注里）；`Pattern.ExcludedWriteSteps` 仍**无承载字段**——`§5.1:138` 注释称“由 ExtractSignature 入参 excludedWrite 写入”，但 `Signature`（`§5.1:125-130`）无该字段、`Cluster([]Signature,...)` 无从聚合；`§1.1:25` 旧签名**未清理**（仍为 `ExtractSignature(events []StepSignal)` / `Cluster(sigs []Signature, minCount int, maxAgeDays int)`，与 `§5.1:162-164` 不一致，且与变更记录 `§doc:12` “清理 §1.1 旧签名”矛盾）；此外 `ListExecutionEvents` 仍无返回签名（`§5.2:179`）、`§5.2:186` handler 接入行号/顺序与源码不符（实为 `aichat.go:58` Gateway、`:75` orgID/userID，V4 写 `:63` 且“`:75` 之后、`:63` 之前”不可能）、`s.patterns==nil` 的 `ErrDisabled` 未在 pattern 包定义。故仍有 **1 项 BLOCKING（B-06 未关闭）**，不可进入实施授权；其余 N 项为 NON-BLOCKING。
- **当前状态**：`DEL-229` 第 4 轮独立设计审查完成（仅静态只读；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；`DEL-225` V4 待修订 V5。
- **用户需要做什么**：要求 Designer 修订 V5 完成：① 在 `§5.2`/server 适配层显式定义 `PatternSuggestion` 与 `PatternConfirmResult`（后者字段直接写为 `Workflow workflow.Workflow`、`Version workflow.Version`、`Simulate workflow.Simulation`，或给出完整 DTO+转换函数，删除 `server.PatternConfirmResult` 这种从 server 包内自我限定写法）；② 给 `Signature` 增加 `ExcludedWriteSteps int`（并在 `§1.1`/`§5.1` 同步 `ExtractSignature` 签名），让 `Cluster`→`Pattern.ExcludedWriteSteps` 可落地；③ 清理 `§1.1:25` 旧签名、补 `ListExecutionEvents` 返回签名、修正 handler 行号/插入顺序；④ 明确 `pattern.ErrDisabled`/`Server.patterns`；再提交第 5 轮复审。
- **关键要点**：
  1. **B-06 未关闭证据**：全文 grep `PatternConfirmResult`/`PatternSuggestion` 仅见 `§doc:12`、`§1.1:28,29`、`§5.2:180,181,184` 的引用，无结构体/字段定义；`§5.1` 已无这两个类型（移出正确）但未落到 `internal/server`（应定义在 `pattern_adapter.go` 或设计 §5.2 代码块）；`§1.1:29` 的 `(server.PatternConfirmResult, error)` 使用从 server 包内不可理解的包名限定，且未列字段类型。
  2. **`ExcludedWriteSteps` 仍不可实现**：`§5.1:138` `Pattern.ExcludedWriteSteps` 注释“由 ExtractSignature 入参 excludedWrite 写入”，但 `§5.1:125-130` `Signature` 无字段；`§5.1:162` `ExtractSignature(..., excludedWrite int) (Signature, error)` 返回值无法携带；`§5.1:163` `Cluster(sigs []Signature, minCount, maxAgeDays, now) []Pattern` 无法在 `Cluster` 内得到 excludedWrite。按 V4 实现仍需额外臆造字段/签名。
  3. **`§1.1:25` 未清理**：仍写 `ExtractSignature(events []StepSignal) (Signature, error)`、`Cluster(sigs []Signature, minCount int, maxAgeDays int) []Pattern`、`BuildDraft(pattern Pattern, name string) (Definition, error)`；与 `§5.1:162-164`（6 参数含 `excludedWrite`、`Cluster` 含 `now`）不一致；`§doc:12` 变更记录声称“清理 §1.1 旧签名”与正文不符。
  4. **已确认修复项**：`§5.1:121` Kind 注释改为 `仅 "tool.call" | "step.started"（step.finished/step.skipped 与 assistant.message 忽略）`；`§5.1:141-144` 定义 `ErrPatternNotFound`/`ErrNoPattern`；`§5.1:146-149` `Service` 方法完整签名；`§4:110` 定义 `profile.DomainEvent` 字段（`{ID, OrgID, UserID, WorkflowID, ExecutionID, Type, SubjectType, SubjectID, PayloadJSON, Actor, CausationID, OccurredAt}`）并补 `Activate` 先校验目标存在/同 org-user 才清旧 active；`§5.2:179` 补 `ExecInfo{ID, Status, StartedAt, FinishedAt}`。B-01~B-05 保持关闭（B-05 仅保留 R-01 重试 attempt 边界非阻断）。
  5. **其他非阻断**：`§5.2:179` `ListExecutionEvents` 无返回签名/不存在语义；`§5.2:186` handler 行号错误（`aichat.go:58` 实际 Gateway、`:63` 是 trace 校验注释、`:75` 为 orgID/userID；且“`:75` 之后、`:63` 之前”顺序不可能，需明确上移 owner 获取或将 profile 解析放在 owner 之后重取 gateway）；`§5.2:185` `s.patterns==nil` 的 `ErrDisabled` 在 `pattern` 包无定义（`§5.1` 仅 `ErrPatternNotFound`/`ErrNoPattern`）；`§4:110-111` 对 `Activate` 描述重复（`§4:111` 仍为 V3 旧句）；`§5.1:146-149` `Service` 方法与 `§5.1:162-164` 包级函数重复；`§5.2:179` 行首多一个反引号（格式）；T2/T5 仍缺 `Activate` 目标不存在/跨 owner/重复名/JSON 非法与 handler 入口断言。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-229` |
| Stage | `2026-12-29_workspace-profile-patterns` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-29 |
| 文档类型 | `DESIGN_REVIEW`（第 4 轮复审） |
| 审查对象 | `DEL-225` Workspace Profile 与渐进式固化（P2-2）详细设计 V4 |
| 前序审查 | `DEL-226`（第 1 轮 FAIL：B-01~B-04）、`DEL-227`（第 2 轮 FAIL：仅 B-05）、`DEL-228`（第 3 轮 FAIL：仅 B-06） |
| 前序决策 | `DEL-224` / `DEC-20261229-008` |
| 上游基线 | `BASELINE-WORKFLOW-VERSIONING-V1`（P2-1，schema 35；当前 `e2e_schema_digest.go:16-17` 70/35、`e2e_bootstrap.go:29` 35） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer（非 Maintainer/Designer），未参与 P2-2 设计或实施；仅依据只读设计/治理文档、现状源码与只读命令独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或实施授权。 |
| 本轮结论 | **FAIL**（1 项未关闭 BLOCKING：B-06；B-01~B-05 保持关闭；N-01~N-14 为 NON-BLOCKING） |

---

## 审查对象版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-29_workspace-profile-patterns/MANIFEST.md` | V5（登记 `DEL-225` V4 SUBMITTED、`DEL-226`~`DEL-228` VERIFIED、`DEL-229` NOT_CREATED；文件头仍 `Manifest Version：V2`） |
| 详细设计（受审） | `.../design/DESIGN_PROFILE_PATTERN.md` | `DEL-225` V4（219 行） |
| 第 1~3 轮审查报告 | `.../review-reports/DESIGN_REVIEW_PROFILE_PATTERN.md`、`..._ROUND2.md`、`..._ROUND3.md` | `DEL-226`、`DEL-227`、`DEL-228` |
| 启动决策 | `.../decisions/DECISION_RECORD_PROFILE_PATTERN_DESIGN_SCOPE.md` | `DEL-224` / `DEC-20261229-008` |
| 重点核对源码 | `internal/workflow/workflow.go:39-84`（`Workflow`/`Version`/`Simulation`）、`internal/server/aichat.go:52-80`（Gateway `:58`、orgID/userID `:75`）、`internal/db/execution_events.go:29-217`、`internal/server/execution_shadow.go:161-191`、`internal/pipeline/pipeline.go:22-26,225-270,382-387`、`internal/events/events.go:26-38` | 只读 |

---

## 方法与限制

1. **静态只读核对**：逐条比对 `DEL-228` 的 B-06 与 V4 修订文本，核对 `PatternConfirmResult`/`PatternSuggestion` 是否在 `internal/pattern` 与 `internal/server` 代码块有完整定义、`ExcludedWriteSteps` 数据通路、`§1.1`/`§5.1`/`§5.2` 签名一致性；重新读取 `internal/workflow/workflow.go:39-84`、`internal/server/aichat.go:52-80`、`internal/db/execution_events.go` 验证引用。
2. **只读命令**：`grep -n "PatternConfirmResult\|PatternSuggestion\|Gateway(req.Gateway)\|orgID, userID := currentOrgID"`、`git status --short --untracked-files=all`、`sed`；确认 V4 全文仅引用、无这两个 DTO 的 Go 声明；未运行测试/构建（设计尚未实施），未修改任何文件。
3. **限制**：结论针对 V4 文本的可实现性与自洽性，不验证尚未编写的实现行为。

---

## B-06 关闭核对

| B-06 子要求 | V4 证据 | 结论 |
|---|---|---|
| `PatternConfirmResult`/`PatternSuggestion` 移出零依赖 `internal/pattern` | `§5.1:118-165` 代码块已无 `PatternConfirmResult`/`PatternSuggestion`（仅引用型类型 `Definition`/`Step`/`Pattern`/`Signature`/`StepSignal`） | 通过（移出） |
| 在 server 适配层使用真实 `workflow.Workflow`/`Version`/`Simulation` | 全文 grep 这两个 DTO 仅见 `§doc:12`、`§1.1:28,29`、`§5.2:180,181,184` 的引用，**无任何 Go 类型/字段定义**；`§1.1:29` 仅括注“含 P2-1 `workflow.Workflow`/`Version`/`Simulation`”，`§5.2:181,184` 只写 `PatternConfirmResult{Workflow, Version, Simulate}`，未写字段类型；`§1.1:29` 写成 `server.PatternConfirmResult`（从 server 包内引用自身包的怪异限定） | **未通过（BLOCKING 残留）** |
| `internal/pattern` `Service` 完整签名 | `§5.1:146-149` 方法签名已完整并与 `§5.1:162-164` 包级函数一致（两套重复，见 N-14） | 通过（有重复） |
| `ErrPatternNotFound`/`ErrNoPattern` | `§5.1:141-144` 已定义 | 通过 |
| `ExcludedWriteSteps` 承载 | `§5.1:138` `Pattern.ExcludedWriteSteps` 注释称“由 ExtractSignature 入参 excludedWrite 写入”；但 `Signature`（`§5.1:125-130`）无该字段，`ExtractSignature(..., excludedWrite int) (Signature, error)`（`:162`）返回值无法携带，`Cluster(sigs []Signature,...)`（`:163`）无从聚合；`PatternSuggestion` 也引用该字段 | **未通过（BLOCKING 残留）** |
| `§1.1` 旧签名清理 | `§1.1:25` 仍为 `ExtractSignature(events []StepSignal) (Signature, error)`、`Cluster(sigs []Signature, minCount int, maxAgeDays int) []Pattern`、`BuildDraft(pattern Pattern, name string) (Definition, error)`，与 `§5.1:162-164` 不一致；与 `§doc:12` “清理 §1.1 旧签名”矛盾 | **未通过（BLOCKING 残留/变更记录不符）** |
| `§5.1` Kind 注释清理 | `§5.1:121` 已改为 `仅 "tool.call" | "step.started"（step.finished/step.skipped 与 assistant.message 忽略）` | 通过 |
| `profile.DomainEvent` | `§4:110` 定义字段列表 `{ID, OrgID, UserID, WorkflowID, ExecutionID, Type, SubjectType, SubjectID, PayloadJSON, Actor, CausationID, OccurredAt}` | 通过（内联字段描述，非代码块，见 N-13） |
| `Activate` 边界 | `§4:110` 补“先校验目标存在且属于该 org/user（否则 `ErrNotFound`），同事务清旧 active 再置新 active”；但 `§4:111` 仍保留 V3 旧句重复（见 N-13） | 通过（重复） |
| `ListExecutionEvents` 签名 | `§5.2:179` 仍只有 `db.ListExecutionEvents(ctx, orgID, userID, executionID)`，无返回类型/“不存在/跨 owner/非 done”语义；`ListRecentDoneExecutions` 已定义 `ExecInfo` | 未通过（N-01 残余，非阻断） |
| handler 插入时机 | `§5.2:186` 写“在 `aichat.go:75` 之后、`gw, ok := s.cfg.AI.Chat.Gateway(req.Gateway)`（`:63`）之前”；源码实际 `Gateway` 在 `aichat.go:58`、`orgID/userID` 在 `:75`、`:63` 是 trace 校验注释；行号错误且“`:75` 之后、`:63` 之前”顺序不可能，需明确上移 owner 获取或把 profile 解析置于 owner 之后重取 gateway | 未通过（N-07 残余，非阻断） |

- **B-06 结论**：**未关闭（部分修订）**。移出 `internal/pattern` 已完成，但两个结果 DTO 没有在任何包/章节给出定义与字段类型，`ExcludedWriteSteps` 数据通路仍不可实现，`§1.1:25` 旧签名与变更记录声明不符；需 V5 关闭。

---

## 复核 B-01~B-05 与 N 项

| 项 | V4 状态 | 证据/残余 |
|---|---|---|
| B-01 | 保持关闭 | `§5.1:167-170` 映射 `tool.call`/`step.started`，忽略 `step.finished`/`step.skipped`/其它 kind，与 `execution_shadow.go:161-191`、`aichat.go:522-526`、`events.go:26-38` 一致。 |
| B-02 | 保持关闭 | `§5.1:175` 省略 `needs`（nil 顺序），`§5.1:151-160` DTO；`§5.2:183` 前置校验；T3 `§7:201` 断言。 |
| B-03 | 保持关闭 | `§5.1:173` 只读门禁 + `§5.2:181-184` 二次校验在 `CreateDraft` 前、不 Publish；T4 `§7:202`。 |
| B-04 | 保持关闭 | `§5.1:171-173` 正则 `^[a-z][a-z0-9_-]{0,63}$` + 长度/注册表校验；T3。 |
| B-05 | 保持关闭 | `§5.1:169` 仅 `step.started`，忽略 `step.finished`/`step.skipped`；T3/T4 `§7:201-202`；仅 R-01（重试 attempt 多次 `step.started`，`execution_shadow.go:161-171`）为非阻断边界。 |
| N-01 | 残留 | `ListExecutionEvents` 仍无返回签名/未找到语义（`§5.2:179`）；`ExecInfo` 已补。 |
| N-02 | 未清理 | `§1.1:25` 旧签名仍在（见 B-06）；`OccurredAt` 来源未定义。 |
| N-03 | 部分 | `PatternSuggestion` 定义缺失（见 B-06）；`PatternConfirmResult` 定义缺失（见 B-06）；`§1.1:29` 已改 `key` 但返回类型仍为 `server.PatternConfirmResult`；`ErrPatternNotFound`/`ErrNoPattern` 已补（`§5.1:141-144`）。 |
| N-04 | 部分/仍缺口 | `ExcludedWriteSteps` 仍不可承载（见 B-06）；`pattern.Step` 仅 `id/uses/with` 而 `§5.1:175` 仍称“与 `pipeline.Definition` 同构”（作为输出子集可接受，建议改措辞）。 |
| N-05 | 已处理 | `§4:110` 补 `profile.DomainEvent` 字段；审计读取路径仍可后续补充（非阻断）。 |
| N-06 | 已处理（重复） | `§4:110` 补 `Activate` 目标存在性/归属与 `ErrNotFound`；`§4:111` 仍重复旧 `Activate` 描述；`Update` 禁止改 `active/owner` 仍仅文字（未给 SQL 约束/测试细节，非阻断）。 |
| N-07 | 残留/新错误 | `§5.2:186` 引用的 `:63` 实际为 `aichat.go:58`（`:63` 是 trace 校验注释），且“`:75` 之后、`:63` 之前”不可能；需明确将 `orgID,userID` 获取上移到 `Gateway` 之前（或 profile 解析后重取）；MCP 大写/长名过度排除未说明。 |
| N-08 | 部分 | `§5.1:141-144` 已补两个错误；`§5.2:185` `s.patterns==nil` 的 `ErrDisabled` 在 `pattern` 包未定义；`Server.patterns *pattern.Service` 与 `§1.1:28` 仍无 `pattern.Service` 的方法语义/装配说明；`§5.1:146-149` 方法与包级函数重复。 |
| N-09 | 部分 | `§5.2:183` 校验前置；P2-1 `Validate` 仍在 `CreateDraft` 后（服务端规则残余失败可留 draft），未说明残余失败语义。 |
| N-10 | 已处理 | `§5.1:170` 其它 kind 跳过不解析/不记录；`§5.1:121` Kind 注释已清理。 |
| N-11 | 部分 | T3/T4 已补一步一信号；仍缺：重试/多 attempt（R-01）、`ExcludedWriteSteps` 聚合断言、T2 `Activate` 目标不存在/跨 owner/重名/JSON 非法、T5 具体 handler 入口断言；T4 disabled 需涵盖 `s.patterns==nil` 未定义哨兵。 |
| N-12 | 残余 | `§doc:12` 称“清理 §1.1 旧签名”未落；`§1.1:28` `Server.patterns` 仍无字段定义（`§5.2:185` 只写 `*pattern.Service` 但无装配）；`§5.2:180` 返回 `PatternSuggestion` 未定义。 |
| N-13 | 部分 | `§4:110` `profile.DomainEvent` 为内联字段列表非 Go struct（可接受）；`§4:111` 与 `§4:110` 对 `Activate` 重复描述；`§5.2:179` 行首多余反引号（Markdown 格式）；`§5.2:181` `ConfirmPattern` 返回 `PatternConfirmResult` 未限定包名而 `§1.1:29` 用 `server.PatternConfirmResult`。 |
| N-14（新） | NON-BLOCKING | `§5.1:146-149` `Service` 方法签名与 `§5.1:162-164` 包级函数完全重复（两套 API 并存，易产生调用不一致）；建议二选一或注明方法委托函数；`§5.2:185` `s.patterns==nil` 返回 `ErrDisabled` 所需的 pattern 错误哨兵补全或删除该分支。 |

---

## 结论与是否可进入实施

- **整体结论**：**FAIL**。B-01~B-05 保持关闭；**B-06 未关闭**（部分修订）：
  1. `PatternConfirmResult`/`PatternSuggestion` 已从 `internal/pattern` 移出，但 **server 适配层也未定义**（全文仅引用、无字段类型/Go 声明；`§1.1:29` `server.PatternConfirmResult` 与 `§5.2:180-184` 未给出 `workflow.Workflow`/`Version`/`Simulation` 字段）；
  2. `Pattern.ExcludedWriteSteps` 无承载字段：`Signature`（`§5.1:125-130`）未增加 `ExcludedWriteSteps`，`ExtractSignature` 返回 `Signature` 无法携带 `excludedWrite`，`Cluster([]Signature,...)` 无从聚合；
  3. `§1.1:25` 旧签名仍未清理（与 `§5.1:162-164` 不一致，且与 `§doc:12` 变更记录“清理 §1.1 旧签名”矛盾）。
  其他残留为 NON-BLOCKING（`ListExecutionEvents` 无返回签名、handler 行号/顺序错误 `§5.2:186`、`s.patterns==nil` `ErrDisabled` 未定义、`§4:111` 重复、`Service`/函数重复、T2/T5 测试缺口等）。
- **是否可进入实施**：**否（当前不可进入实施授权）**。需 Designer 修订 V5 关闭 B-06（在 §5.2 给出 server 侧 DTO 完整定义/字段类型；为 `Signature` 增 `ExcludedWriteSteps` 并同步 `§1.1`/`§5.1`；清理 `§1.1:25` 旧签名）并处理 N 项残余后，提交第 5 轮独立设计复审。**本审查结论不代表用户批准、验收或实施/提交授权。**
- **声明**：本次仅静态审查与只读命令（`grep`/`sed`/`git status`；设计未实施，无测试/构建可运行），未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件 `DESIGN_REVIEW_PROFILE_PATTERN_ROUND4.md`（`DEL-229`）。Manifest 中 `DEL-229` 的登记与版本号由 Maintainer 后续按治理流程更新。
