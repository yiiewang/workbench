# Workspace Profile 与渐进式固化（P2-2）独立实施审查报告（第 2 轮，I-01/I-02 整改复审）

## 首屏摘要（面向人）

- **一句话结论**：**PASS**。第 1 轮实施审查两项 BLOCKING 均已关闭：**I-01** 新增 `parseOccurredAt`（`internal/pattern/pattern.go:190-196`）依次尝试 `time.RFC3339` 与 SQLite `datetime('now')` 格式 `2006-01-02 15:04:05`，`Cluster`（`:133`）改用之，真实 `SuggestPatterns` 传入的 `executions.started_at` 窗口过滤恢复生效，并补 SQLite 超期夹具断言（`pattern_test.go:60-64`）；**I-02** `Cluster` 分组键改为 `fmt.Sprintf("%d|%d|%s", s.OrgID, s.UserID, signatureKey(s.Steps))`（`pattern.go:136`），移除了原先的跨租户 `continue`，混合租户同 Steps 各自成组，并补混合租户测试（`pattern_test.go:50-58`）。整改未引入新阻断；我复跑全量相关包测试（13 包）、`-race` 核心用例、`go build`、`go vet` 均 **PASS**。仍有第 1 轮 N-01~N-09 与本次新增 N-10（`Pattern.Key` 现为 `orgID|userID|sha256` 复合串，与设计注释“sha256(JSON(Steps)) 小写 hex”不一致；内部 Confirm 匹配一致、不影响功能）等 NON-BLOCKING 项。
- **当前状态**：`DEL-235` 第 2 轮独立实施审查完成（静态只读 + 只读复跑；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；无阻断项，建议进入用户验收与 commit/push 授权流程（授权仍由用户/治理流程决定）。
- **用户需要做什么**：可按治理流程进行 P2-2 验收与 commit/push 授权；可选择在后续小修处理 N-01~N-10（非阻断，不影响本次验收）。
- **关键要点**：
  1. **I-01 关闭**：`pattern.go:133` `if t, err := parseOccurredAt(s.OccurredAt); err == nil && t.Before(cutoff) { continue }`；`:190-196` 先 `time.Parse(time.RFC3339, s)`，失败再 `time.Parse("2006-01-02 15:04:05", s)`；与 `000032_execution_events.up.sql:18` `started_at DEFAULT (datetime('now'))` 及 `internal/db/execution_events_read.go:23` 读取值一致；`pattern_test.go:60-64` 用 `now.AddDate(0,0,-40).Format("2006-01-02 15:04:05")` 断言 `Cluster` 输出空。**非阻断边界**：格式非法时 `parseOccurredAt` 返回 error、`err == nil` 为假，仍会被纳入（建议将来未知格式跳过或拒绝）；`LastSeenAt` 仍按原字符串比较（同格式下正常）。
  2. **I-02 关闭**：`pattern.go:136` 分组键含 `(OrgID, UserID, signatureKey(Steps))`；`:137-146` 不再对不同 owner 做 `continue`，各租户独立 `group`/execution/ExcludedWriteSteps；`pattern_test.go:50-58` 混入 `OrgID=9/UserID=99` 同 Steps 的 3 个签名后断言 `Cluster` 返回 2 个 Pattern。
  3. **无新阻断**：`Cluster` 去掉了 owner 过滤后逻辑更简单且无越权（group 仍按租户隔离）；`parseOccurredAt` 仅新增工具函数；实施/测试报告已补“实施审查 I-01/I-02 整改”与复测章节；工作区无其它源码文件变更；`go test`/`-race`/`go build`/`go vet` 复跑全部 PASS。
  4. **非阻断遗留**：第 1 轮 N-01~N-09 保持原状（`ConfirmPattern` 缺工具注册表二次校验、`signalsFromEvents` 把 `llm`/`api` 非工具 `step.started` 计入 `ExcludedWriteSteps`、`BuildDraft` 校验归一化却写回原 `uses`、Profile Service ID/Active/事件 payload/SubjectID、`workflow_id` 写入 profile ID、`handleAIChat` 对 `perr` 未 warn 与 T5 测试缺口、重试 attempt 多次 `step.started`、测试报告 `TEST-DEL-P2-2` 与 `DEL-233` 不一致等）；新增 N-10 见下。
- **命令摘录**：① 全量相关包 `go test` PASS（13 包）；② 核心用例 `-race` PASS（profile 1.020s、pattern 1.023s、db 1.371s、server 3.474s）；③ `go build`/`go vet` PASS（`BUILD_VET_OK`）。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-235` |
| Stage | `2026-12-29_workspace-profile-patterns` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-29 |
| 文档类型 | `IMPLEMENTATION_REVIEW`（第 2 轮，I-01/I-02 整改复审） |
| 审查对象 | I-01/I-02 整改后的工作树实现（基线 `9b6c718`，未提交） |
| 前序审查 | `DEL-234` 第 1 轮实施审查（FAIL：I-01、I-02） |
| 设计基线 | `DEL-225` V5（`DEL-230` CONDITIONAL PASS，0 阻断） |
| 授权决策 | `DEL-231` / `DEC-20261229-009` |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer（非 Maintainer/Designer/Implementer），未参与 P2-2 设计与实施/整改；仅依据只读源码/文档、`git status` 与只读复跑命令审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户验收、批准或提交授权。 |
| 本轮结论 | **PASS**（0 项 BLOCKING；I-01、I-02 已关闭；N-01~N-10 为 NON-BLOCKING） |

---

## 审查对象/命令记录

- **整改文件**：`internal/pattern/pattern.go`（新增 `parseOccurredAt`、`Cluster` 改用之、分组键加入 `orgID/userID`）、`internal/pattern/pattern_test.go`（补混合租户与 SQLite 超期窗口断言）；`IMPLEMENTATION_REPORT_PROFILE_PATTERN.md` 新增“实施审查 I-01/I-02 整改”；`TEST_REPORT_PROFILE_PATTERN.md` 新增“实施审查 I-01/I-02 整改后复测”与新增断言说明。
- **Manifest**：`MANIFEST.md` 登记 `DEL-231`~`DEL-233`、`DEL-234` VERIFIED、`DEL-235` NOT_CREATED（文件头仍 `Manifest Version：V2`，交付物已更新）。
- **只读命令与结果**：
  1. `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/profile ./internal/pattern ./internal/workflow ./internal/db ./internal/server ./internal/agent ./internal/capability ./internal/sessionverify ./internal/config/... ./internal/events/... ./internal/workspace ./internal/pipeline/... ./cmd/workbench -count=1` → **PASS**（profile 0.006s、pattern 0.006s、workflow 0.008s、db 6.239s、server 31.402s、agent 0.006s、capability 0.006s、sessionverify 0.005s、config 0.009s、events 0.007s、workspace 0.008s、pipeline 1.217s、cmd 0.224s）。
  2. `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/profile ./internal/pattern ./internal/db ./internal/server -run 'TestProfileServiceLifecycle|TestNormalizeToolNamePrivacy|TestExtractClusterAndBuildDraft|TestWorkspaceProfilesStoreSQLite|TestReadExecutionEventsOwnerFilter|TestActiveProfileDefaultGateway|TestSuggestAndConfirmPattern|TestMigrationSchemaDigest|TestMigrationsBaselineSchema' -count=1` → **PASS**（profile 1.020s、pattern 1.023s、db 1.371s、server 3.474s）。
  3. `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...`、`CGO_ENABLED=1 go vet -tags sqlite_fts5 ./...` → **PASS**（`BUILD_VET_OK`）。
  4. `git status --short --untracked-files=all`（非 `.project-execution` 变更仍为 P2-2 既有 7 个修改 + 11 个新增文件，无整改新增其它文件）；未复跑临时二进制烟测（沿用原报告记录）。

---

## I-01/I-02 关闭核对

| 要求 | 实现/测试证据 | 结论 |
|---|---|---|
| `parseOccurredAt` 兼容 RFC3339 与 SQLite `YYYY-MM-DD HH:MM:SS` | `internal/pattern/pattern.go:190-196`：先 `time.Parse(time.RFC3339, s)`，失败后 `time.Parse("2006-01-02 15:04:05", s)`；`Cluster` `:133` 使用 `parseOccurredAt` | 通过 |
| 真实路径窗口生效 | `pattern_adapter.go:78` 传 `exec.StartedAt`；`execution_events_read.go:23` 读取 `executions.started_at`；`000032_execution_events.up.sql:18` 默认 `datetime('now')` → SQLite 格式被 `parseOccurredAt` 正确解析，`cutoff := now.AddDate(0,0,-maxAgeDays)`（`pattern.go:118`）比较生效 | 通过 |
| T3 补 SQLite 超期时间断言 | `internal/pattern/pattern_test.go:60-64` 用 `now.AddDate(0,0,-40).Format("2006-01-02 15:04:05")` 构造 `Signature`，`Cluster(..., 1, 30, now)` 断言为空 | 通过 |
| `Cluster` 分组键含 `(orgID,userID,Key)` | `pattern.go:136` `key := fmt.Sprintf("%d|%d|%s", s.OrgID, s.UserID, signatureKey(s.Steps))`；`:137-146` 不再对不同 owner 丢弃 | 通过 |
| T3 补混合租户断言 | `pattern_test.go:50-58` 混入 `OrgID=9/UserID=99` 同 Steps 的 3 个签名后断言 `Cluster` 返回 2 个 Pattern（原 `OrgID=1/UserID=2` 组仍为 Count=3） | 通过 |
| 未引入新阻断 | `Cluster` 仅改分组键与时间解析；`Pattern.Steps`/`Count`/`ExecutionIDs`/`ExcludedWriteSteps`/`Key` 逻辑保持；全量测试/`-race`/构建/vet 复跑 PASS | 通过 |

- **I-01/I-02 结论**：**均已关闭**。无残留阻断。

---

## 新发现问题（均 NON-BLOCKING）

### N-10（NON-BLOCKING，Key 契约格式偏差）：`Pattern.Key` 现为 `orgID|userID|sha256` 复合串

- **证据**：`internal/pattern/pattern.go:136,157` 将分组键（含 `orgID|userID|` 前缀）直接写入 `Pattern.Key`；设计 V5 `§5.1:133` 注释为 `Key string // sha256(JSON(Steps)) 小写 hex`（且 `Cluster` 设计 `§5.1:170` 按 `(orgID,userID,Key)` 分组，未要求改变对外 Key）。`ConfirmPattern`（`pattern_adapter.go:101-115`）用 `SuggestPatterns` 返回的 `Key` 回查，内部一致，T4 测试通过；`Pattern.Key` 内含数值 `orgID/userID` 仅返回给同 owner。
- **影响**：当前路径无功能故障；但 `Key` 不再是纯 sha256 hex，若后续按设计文档/跨版本持久化或调用方期望纯 hash 格式会不一致。
- **建议**：将分组键与对外 `Pattern.Key` 分离（`groupKey := fmt.Sprintf("%d|%d|%s", org,user,hash)`，`Pattern.Key` 仍用 `hash`）；或更新设计注释/文档明确复合 Key 格式；不阻断。

### 第 1 轮 N-01~N-09（保持原状，非本次整改范围，均 NON-BLOCKING）

- **N-01**：`ConfirmPattern`（`pattern_adapter.go:119-126`）仅 `pdef.Validate()` 后即 `CreateDraft`，未按设计 V5 `§5.2:189` 做工具注册表二次校验（`aiToolByName`/`!NeedApproval`/黑名单）；当前注册表启动后静态，建议后续补检查与测试。
- **N-02**：`signalsFromEvents`（`pattern_adapter.go:43-49`）对 `step.started` 的 `llm`/`api/...` 等非 `tool/` uses 经 `NormalizeToolName` 报错后 `excluded++`，把非工具步骤计入 `ExcludedWriteSteps`；建议先判 `tool/` 前缀再归一。
- **N-03**：`BuildDraft`（`pattern.go:181-186`）调用 `NormalizeUses` 但写回原 `uses`；建议写入归一化返回值。
- **N-04/N-05/N-09**：Profile Service/Store 细节（`Create` 不生成 ID/不强制 `Active=false`/事件 `SubjectID` 在 Store 后赋值、事件 payload 子集、`db.Create` 返回入参时间戳为空、`workflow_id` 写入 profile ID、错误映射）；非阻断。
- **N-06/N-07/N-08**：`handleAIChat` 对 `perr` 未 `slog.Warn` 与 T5 无 profile/DB 错误/不可用网关断言；重试 attempt 多次 `step.started`（R-01）；测试报告元数据 `TEST-DEL-P2-2` 与 MANIFEST `DEL-233` 不一致、T3/T4 动态 MCP 声明与夹具不完全对应。均非阻断。
- **说明**：上述均为第 1 轮已列非阻断项，本次 I-01/I-02 整改未触碰，不构成本轮阻断。

---

## 结论与验收建议

- **整体结论**：**PASS**（**0 项 BLOCKING**；I-01、I-02 均已关闭；无新阻断；N-01~N-10 为 NON-BLOCKING/可选改进）。
  - I-01：`parseOccurredAt`（`pattern.go:190-196`）+ `Cluster`（`:133`）兼容 RFC3339 与 SQLite `YYYY-MM-DD HH:MM:SS`，真实 `executions.started_at` 30 天窗口生效，T3 补 SQLite 超期夹具（`pattern_test.go:60-64`）。
  - I-02：`Cluster` 分组键含 `orgID/userID`（`pattern.go:136`），混合租户同 Steps 各自保留，T3 补混合租户断言（`pattern_test.go:50-58`）。
  - 复跑全量相关包测试（13 包）、`-race` 核心用例、`go build`、`go vet` 全部 PASS。
- **是否可验收**：**建议通过独立实施审查，可进入用户验收与 commit/push 授权流程**（验收/提交/部署授权仍由用户与治理流程决定，本报告不代表用户验收或授权）。N-01~N-10 建议在后续小修或 P2-3 前处理，不阻断本次验收。
- **声明**：本次仅静态审查与只读命令（`git status`、读文件、`go test`/`go build`/`go vet` 复跑；未修改任何既有文件，仅创建本报告文件 `IMPLEMENTATION_REVIEW_PROFILE_PATTERN_ROUND2.md`（`DEL-235`））。Manifest 中 `DEL-235` 的登记与状态由 Maintainer 按治理流程更新。
