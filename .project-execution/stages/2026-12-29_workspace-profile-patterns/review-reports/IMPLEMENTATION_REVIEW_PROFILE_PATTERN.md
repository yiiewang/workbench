# Workspace Profile 与渐进式固化（P2-2）独立实施审查报告

## 首屏摘要（面向人）

- **一句话结论**：**FAIL**。主体实现与设计 V5 对齐良好：迁移 000036 与部分唯一索引、E2E 摘要（Entries 72、UpFiles 36、FinalVersion 36、Bytes 35090、SHA/Manifest/Confusable）、`internal/profile` 零依赖与唯一 active/同事务事件、`internal/pattern` 脱敏正则与 BuildDraft 顺序 `needs`、`signalsFromEvents` 真实事件映射与注册表门禁、`SuggestPatterns` 只读、`ConfirmPattern` 不 Publish、`handleAIChat` owner 提前获取与显式网关零回归、范围（无 HTTP/前端/依赖/`pipeline` 变更）均已核对；我复跑的相关包测试（13 包）、`-race` 核心用例、`build`、`vet` 均 **PASS**。但发现 **2 项 BLOCKING**：**I-01** `pattern.Cluster` 仅以 `time.RFC3339` 解析 `OccurredAt`（`internal/pattern/pattern.go:133`），而 `SuggestPatterns` 传入的 `exec.StartedAt` 来自 SQLite `executions.started_at` 默认格式 `YYYY-MM-DD HH:MM:SS`（`000032_execution_events.up.sql:18`），解析必失败导致 `maxAgeDays=30` 窗口过滤在真实路径**永久失效**（T3 用人工 RFC3339 夹具、T4 无超期执行，均未暴露）；**I-02** `pattern.Cluster` 的分组 map 只用 `signatureKey(Steps)`（`pattern.go:128-143`），不含 `orgID/userID`，同一 `Steps` 出现不同租户时后出现者被 `continue` 静默丢弃，违反设计“按 `(orgID,userID,Key)` 分组、不跨租户”（T3 未测混合租户）。另有 N-01~N-09 非阻断（`ConfirmPattern` 缺少设计要求的工具注册表二次校验、`signalsFromEvents` 把 `llm`/`api` 等非工具 `step.started` 计入 `ExcludedWriteSteps`、`BuildDraft` 校验归一化却写回原 `uses`、Profile Service ID/Active/事件 payload/SubjectID 细节、`handleAIChat` 对 `perr` 未 `slog.Warn`、重试 attempt 多次信号、测试与测试报告元数据缺口等）。当前不建议验收/提交授权，需修复 I-01/I-02 并补回归测试后复审。
- **当前状态**：`DEL-234` 独立实施审查完成（静态只读 + 只读复跑命令；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；当前**FAIL**，待修复 I-01/I-02 与补齐回归测试后第 2 轮复审。
- **用户需要做什么**：要求 Implementer 修复 I-01（统一 `OccurredAt` 时间格式：`Cluster` 兼容 SQLite `YYYY-MM-DD HH:MM:SS` 与 RFC3339，或 `ListRecentDoneExecutions`/`SuggestPatterns` 转为明确 RFC3339/Unix；补真实 SQLite 40 天前执行被窗口排除断言）、I-02（分组键加入 `orgID/userID`，补混合租户同 Steps 断言），并顺带处理 N-01~N-06；更新测试报告后提交复审。
- **关键要点**：
  1. **I-01 证据**：`pattern.Cluster` `pattern.go:133` `time.Parse(time.RFC3339, s.OccurredAt)`；`pattern_adapter.go:78` 传 `exec.StartedAt`；`db/execution_events_read.go:23` 读 `executions.started_at`；`000032_execution_events.up.sql:18` 默认 `datetime('now')`，SQLite 返回 `"2026-12-29 12:00:00"`（非 RFC3339），Parse 返回 error，条件 `if t, err := ...; err == nil && t.Before(cutoff)` 不成立 → 超过 30 天的执行仍参与聚类/Count/Key；`pattern_test.go:34,41` 用 `Format(time.RFC3339)` 人工夹具掩盖；`pattern_adapter_test.go:21-35` 只创建当前执行，无超期数据。
  2. **I-02 证据**：`pattern.go:128` `groups := map[string]*group{}`；`:136` `key := signatureKey(s.Steps)`；`:139-140` 首见者设置 `orgID/owner`；`:142-144` 后续不同 owner/org 直接 `continue`。若 `Cluster` 输入含 org1/user1 与 org1/user2 的同 Steps 签名，后者的 `Signature`/`Count`/`ExecutionIDs` 全被丢弃，且输出只含首个租户；设计 `§5.1:170` 要求按 `(orgID,userID,Key)` 分组；`pattern_test.go:30-48` 仅单 owner，未覆盖混合租户。
  3. **已通过项**：E2E 常量 72/36/36（`e2e_schema_digest.go:16-21`、`e2e_bootstrap.go:29`、`migration_baseline_test.go`）与迁移 000036（部分唯一索引 `WHERE active=1`，down `DROP TABLE`）一致且测试 PASS；`internal/profile` 零内部依赖、owner 隔离与唯一 active 事务（`workspace_profiles.go:78-178`）；`internal/pattern` 正则 `^[a-z][a-z0-9_-]{0,63}$`（`pattern.go:22,59-81`）与脱敏测试 PASS；`BuildDraft` 省略 `needs`（`pattern.go:175-190`）与 `Layers()` 逐层单步测试 PASS；`signalsFromEvents` 只取 `tool.call`/`step.started`，忽略 `step.finished`/`assistant.message`（`pattern_adapter.go:30-60`）；`SuggestPatterns` 只读（`:63-93`）；`ConfirmPattern` 不调用 Publish（`:96-143`）；`handleAIChat` owner 在 Gateway 前获取（`aichat.go:58-68`）且显式网关/无 profile 不变；无新 HTTP/前端/依赖/`internal/pipeline`/`internal/workflow` 改动。
  4. **测试复跑**：命令 1 全量相关包 13 包 PASS；命令 2 `-race` 9 个核心用例 PASS；命令 3 `go build`/`go vet` PASS；烟测（schema=36）未复跑（以测试报告记录为准，如实记录）。
  5. **非阻断要点**：`ConfirmPattern` 仅做 `pdef.Validate()`，未实现设计要求的工具注册表二次校验（`pattern_adapter.go:119-126`）；`signalsFromEvents` 对 `step.started` 的 `llm`/`api/...` 等非 `tool/` uses 经 `NormalizeToolName` 报错后 `excluded++`（`:43-49`），把非工具步骤计入 `ExcludedWriteSteps`，与设计“api/llm 直接跳过”不符；`BuildDraft` `NormalizeUses(uses)` 返回值未使用（`pattern.go:185-188`）；`profile.Service.Create` 不生成 ID/时间且 `evt.SubjectID` 在 Store 之后才赋值（DB 自行覆盖为 `p.ID`）、payload 缺 `defaultGateway/active` 等、允许直接 `Active=true`；`handleAIChat` 对 `perr != nil` 未 `slog.Warn`；重试 attempt 会多次 `step.started`（R-01）；测试报告元数据 `TEST-DEL-P2-2` 与 MANIFEST `DEL-233` 不一致。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-234` |
| Stage | `2026-12-29_workspace-profile-patterns` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-29 |
| 文档类型 | `IMPLEMENTATION_REVIEW` |
| 审查对象 | `DEL-232` 实施结果（工作树未提交变更，基线 `9b6c718`）对照 `DEL-225` V5 |
| 前序审查 | `DEL-226`~`DEL-230`（设计 5 轮，末轮 CONDITIONAL PASS 0 阻断） |
| 授权决策 | `DEL-231` / `DEC-20261229-009`（用户授权 P2-2 实施与测试；不含 commit/push/deploy） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer（非 Maintainer/Designer/Implementer），未参与 P2-2 设计与实施；仅依据只读源码/文档、`git status` 与只读复跑命令审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户验收、批准或提交授权。 |
| 本轮结论 | **FAIL**（2 项 BLOCKING：I-01、I-02；N-01~N-09 为 NON-BLOCKING） |

---

## 审查对象/证据

| 类别 | 路径 | 状态 |
|---|---|---|
| Manifest | `.project-execution/stages/2026-12-29_workspace-profile-patterns/MANIFEST.md` | V8（登记 `DEL-225` V5、`DEL-226`~`DEL-230` VERIFIED、`DEL-231`~`DEL-233` SUBMITTED、`DEL-234` NOT_CREATED） |
| 设计 V5 | `.../design/DESIGN_PROFILE_PATTERN.md` | `DEL-225` V5 |
| 实施授权 | `.../decisions/DECISION_RECORD_PROFILE_PATTERN_IMPL_AUTH.md` | `DEL-231` / `DEC-20261229-009` |
| 实施报告 | `.../implementation-reports/IMPLEMENTATION_REPORT_PROFILE_PATTERN.md` | `DEL-232`（12 行摘要） |
| 测试报告 | `.../test-reports/TEST_REPORT_PROFILE_PATTERN.md` | `DEL-233`（10.1 模板；元数据写 `TEST-DEL-P2-2`） |
| 新增源码 | `internal/db/migrations/000036_workspace_profiles.{up,down}.sql`、`internal/db/workspace_profiles.go`、`workspace_profiles_test.go`、`internal/db/execution_events_read.go`、`internal/profile/{profile.go,service.go,service_test.go}`、`internal/pattern/{pattern.go,pattern_test.go}`、`internal/server/{profile_adapter.go,profile_adapter_test.go,pattern_adapter.go,pattern_adapter_test.go}` | 未跟踪，逐文件只读核对 |
| 修改源码 | `internal/server/{aichat.go,app.go,server.go}`、`internal/db/{e2e_schema_digest.go,e2e_bootstrap.go,migration_baseline_test.go}`、`CHANGELOG.md`、治理文档 | `git diff` 核对；基线 `HEAD`=`9b6c718` |
| 只读命令 | 命令 1/2/3（见测试证据）；`git status --short --untracked-files=all`、`git diff --stat`、`grep`/`sed` | 未修改任何文件 |

---

## 设计与实现对照

| 设计 V5 要求 | 实现位置 | 结论 |
|---|---|---|
| 迁移 000036 `workspace_profiles`、部分唯一索引 `WHERE active=1`、down、无 BEGIN/COMMIT/IF NOT EXISTS | `internal/db/migrations/000036_workspace_profiles.{up,down}.sql` | 一致（`WRITE` 无额外语句，索引与设计同） |
| E2E Entries 72、UpFiles 36、FinalVersion 36、Bytes 35090 等 | `e2e_schema_digest.go:16-21,72`、`e2e_bootstrap.go:29-30,67-69`、`migration_baseline_test.go` | 一致，digest/基线测试 PASS |
| `internal/profile` 零内部依赖、`Profile`/`DomainEvent`/`Store`/`Service`、唯一 active、同事务 `domain_events`、owner 隔离、错误哨兵 | `internal/profile/{profile.go,service.go}`、`internal/db/workspace_profiles.go` | 主体一致；Service 事件/ID 细节见 N-04/N-05 |
| `internal/pattern` 严格正则、脱敏、Cluster 租户/窗口/去重、BuildDraft 省略 `needs`、Validate/Layers | `internal/pattern/pattern.go:22,59-81,111-173,175-191` | 正则/BuildDraft 一致；**Cluster 窗口 I-01、租户分组 I-02** |
| `signalsFromEvents` 只映射 `tool.call`/`step.started`、忽略 `step.finished`/`assistant.message`/其它、注册表存在性+`!NeedApproval`+黑名单 | `internal/server/pattern_adapter.go:30-60` | 核心一致；非工具 `step.started` 计数偏差见 N-02 |
| `SuggestPatterns` 只读、不写表/事件、`[Key, Steps, Count, LastSeenAt, ExecutionIDs, ExcludedWriteSteps]` | `pattern_adapter.go:63-93`、`pattern.go:111-173` | 一致（只读 DB 查询 + 纯函数） |
| `ConfirmPattern` 重新 Suggest、校验先于 CreateDraft、CreateDraft→Validate→Simulate、绝不 Publish、server DTO 真实 `workflow` 类型 | `pattern_adapter.go:15-28,96-143` | 主体一致；缺注册表二次校验见 N-01；不调用 Publish ✓ |
| `handleAIChat` owner 提前、仅 `req.Gateway==""` 且 active profile 且网关可用时生效、显式网关/无 profile 零回归 | `internal/server/aichat.go:58-68,82` | 一致；`perr` 未 warn 见 N-06；T5 覆盖不全见 N-08 |
| 范围：无新 HTTP/前端/依赖/`internal/pipeline`/`internal/workflow` 变更；CHANGELOG；10.1 测试报告 | `git diff --stat`、`CHANGELOG.md`、`TEST_REPORT_PROFILE_PATTERN.md` | 范围一致；测试报告 ID 元数据见 N-08 |

---

## 测试证据/命令记录

1. `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/profile ./internal/pattern ./internal/workflow ./internal/db ./internal/server ./internal/agent ./internal/capability ./internal/sessionverify ./internal/config/... ./internal/events/... ./internal/workspace ./internal/pipeline/... ./cmd/workbench -count=1`
   - **PASS**：profile 0.006s、pattern 0.005s、workflow 0.005s、db 6.474s、server 31.501s、agent 0.005s、capability 0.005s、sessionverify 0.005s、config 0.010s、events 0.007s、workspace 0.008s、pipeline 1.214s、cmd 0.239s。
2. `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/profile ./internal/pattern ./internal/db ./internal/server -run 'TestProfileServiceLifecycle|TestNormalizeToolNamePrivacy|TestExtractClusterAndBuildDraft|TestWorkspaceProfilesStoreSQLite|TestReadExecutionEventsOwnerFilter|TestActiveProfileDefaultGateway|TestSuggestAndConfirmPattern|TestMigrationSchemaDigest|TestMigrationsBaselineSchema' -count=1`
   - **PASS**：profile 1.020s、pattern 1.023s、db 1.353s、server 3.457s。
3. `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...`、`CGO_ENABLED=1 go vet -tags sqlite_fts5 ./...`
   - **PASS**（`BUILD_VET_OK`）。
4. 未复跑临时二进制启动烟测（报告记录 port 18089、schema=36、`workspace_profiles` 存在）；未执行 HTTP/UI 生命周期入口与部署（不在 P2-2 范围）。
5. T1~T6 兑现评估：T1 PASS（digest/基线复跑）；T2 PASS（真实 SQLite + fake，含唯一 active/重名/owner/非法 JSON/事件类型；缺目标不存在更新/多连接竞争）；T3 PASS 但**窗口测试使用 RFC3339 人工时间，未覆盖 SQLite `datetime('now')` 真实格式（I-01）**，且未测混合租户（I-02）；T4 PASS 但未造 40 天前执行（I-01）、未测注册表二次校验（N-01）、未测动态 MCP 工具分类（测试报告称由 T4 验证但 T4 仅 `list_tasks`/`write_file`）；T5 仅测 active profile 生效与显式网关，未测无 profile/网关不可用/DB 错误/`perr` warn（N-06/N-08）；T6 PASS（命令 1~3 复跑；烟测以报告为准）。

---

## 范围核对

- 新增/修改文件与设计 §6 一致：迁移 000036、`internal/db/{workspace_profiles.go,execution_events_read.go}`、`internal/profile` 3 文件、`internal/pattern` 2 文件、`internal/server/{profile_adapter.go,pattern_adapter.go}` 与测试；修改 `aichat.go`/`app.go`/`server.go`/E2E 摘要/基线测试/`CHANGELOG.md`。
- 无 `go.mod`、无 HTTP 路由、无前端、无 `internal/pipeline/**`/`internal/workflow/**`/`internal/events/**` 变更；`internal/profile` imports 仅标准库（`profile/service.go:5-8`、`profile/profile.go:3-6`）；`internal/pattern` imports 仅标准库（`pattern.go:5-14`）；`internal/db` 新增对 `events`/`profile`/`workflow` 的 import 无反向依赖/环。
- `CHANGELOG.md` 已补 P2-2 条目；测试报告采用 10.1 模板七节，含测试矩阵/证明边界/资产变更/TD-001~TD-003；元数据 Deliverable ID `TEST-DEL-P2-2` 与 MANIFEST `DEL-233` 不一致（N-08）。

---

## 发现清单

### I-01（BLOCKING，正确性/验收）：`pattern.Cluster` 以 RFC3339 解析 SQLite `started_at`，30 天窗口过滤在真实路径永不生效

- **证据**：`internal/pattern/pattern.go:111-118,133` `cutoff := now.AddDate(0,0,-maxAgeDays)`，`if t, err := time.Parse(time.RFC3339, s.OccurredAt); err == nil && t.Before(cutoff) { continue }`；`internal/server/pattern_adapter.go:78` 将 `exec.StartedAt` 作为 `occurredAt` 传入；`internal/db/execution_events_read.go:23` 读取 `executions.started_at`；`internal/db/migrations/000032_execution_events.up.sql:18` `started_at TEXT NOT NULL DEFAULT (datetime('now'))`，SQLite 默认输出 `YYYY-MM-DD HH:MM:SS`（无 `T`/时区），`time.Parse(time.RFC3339, ...)` 必返回错误，`err == nil` 为假，旧执行不会被 `continue`；`internal/pattern/pattern_test.go:34,41` 用 `Format(time.RFC3339)` 人工夹具通过；`internal/server/pattern_adapter_test.go:21-47` 只创建当前执行、无超期数据。
- **影响**：真实 `SuggestPatterns` 对任意久远（超过 `maxAgeDays=30`）的已完成执行仍参与聚类，`Count`/`Key`/`ExcludedWriteSteps` 与建议结果偏离设计；验收 T3/T4 的窗口语义实际未证明。
- **建议**：统一时间口径：`Cluster` 解析同时支持 SQLite `2006-01-02 15:04:05`（UTC）与 `RFC3339`（解析失败可选择跳过或拒绝而非静默纳入），或 `ListRecentDoneExecutions`/`SuggestPatterns` 输出 RFC3339；T3 增 SQLite 格式夹具，T4 用 SQL `datetime('now','-40 days')` 造旧执行并断言不进入建议（Count 不含；或按窗口排除）。

### I-02（BLOCKING，正确性/租户分组）：`pattern.Cluster` 分组键不含 `orgID/userID`，混合租户签名会静默丢失

- **证据**：`internal/pattern/pattern.go:128-143` `groups := map[string]*group{}`；`:136` `key := signatureKey(s.Steps)`；`:139-140` 仅首见签名写入 `orgID/owner`；`:142-144` `if g.orgID != s.OrgID || g.owner != s.UserID { continue }`。设计 `§5.1:170` 要求按 `(orgID,userID,Key)` 分组、仅同 org/user 样本、不跨租户。`pattern_test.go:30-48` 只构造同 `OrgID=1/UserID=2` 签名，未测混合租户。
- **影响**：`Cluster` 是导出的纯函数；当输入包含不同 org/user 的相同 `Steps` 时，后出现租户的 `Signature`、`ExecutionIDs`、`Count` 被全部丢弃，输出只保留首个租户（当前 `SuggestPatterns` 单 owner 查询使线上路径暂不触发，但契约/未来组合调用错误且验收未覆盖）。
- **建议**：分组键改为 `orgID+userID+Key`（如 `fmt.Sprintf("%d:%d:%s", ...)` 或嵌套 map），保留所有租户各自 group；T3 补混合 `OrgID/UserID` 同 `Steps` 夹具断言各租户独立输出、互不吞并；不改变“不跨租户”。

### N-01（NON-BLOCKING，设计偏差）：`ConfirmPattern` 缺工具注册表二次校验

- **证据**：设计 V5 `§5.2:189` 要求“先做纯 `pipeline.Definition.Validate()` 与工具注册表二次校验（校验在 `CreateDraft` 之前，失败不创建草案，杜绝孤儿 draft）”；实现 `internal/server/pattern_adapter.go:119-126` 仅做 `pdef.Validate()`，随后 `:131` 直接 `s.workflows.CreateDraft`，未再次调用 `s.aiToolByName`/`!NeedApproval`/`scheduledJobBlacklist` 校验；`:135` `s.workflows.Validate` 失败时 draft 已存在（P2-1 无删除接口）。`pattern_adapter_test.go` 未测 Tools 在 Suggest/Confirm 间变化。
- **建议**：在 `CreateDraft` 前按 `signalsFromEvents` 同口径遍历 `def.Steps` 做 `aiToolByName` 存在性、`!NeedApproval`、黑名单二次校验；补“注册表变化时不创建 draft”测试。

### N-02（NON-BLOCKING，指标语义）：`signalsFromEvents` 把 `llm`/`api/...` 等非工具 `step.started` 计入 `ExcludedWriteSteps`

- **证据**：`internal/server/pattern_adapter.go:43-49` 对 `KindStepStarted` 取 payload `uses` 后统一调用 `pattern.NormalizeToolName("step.started", raw)`；`pattern.go:61-64` 要求 `tool/` 前缀，否则返回错误；`pattern_adapter.go:48` `excluded++`。因此 workflow 中的 `step.started`（`uses:"llm"`/`"api/..."`/`condition/...`）被计入 `ExcludedWriteSteps`（设计 `§5.1:166` 要求 `api/...`、`llm` 直接跳过、不解析/不记录；`§5.1:169` 仅写/未知/黑名单计入）。
- **建议**：`KindStepStarted` 先判断 `strings.HasPrefix(uses,"tool/")` 再归一，非 `tool/` 直接 `continue`（不 `excluded++`）；补含 `llm`/`api` step 的 workflow 事件夹具断言 `ExcludedWriteSteps` 只计写/未知/黑名单。

### N-03（NON-BLOCKING，DTO/逻辑）：`BuildDraft` 校验归一化但写回原 `uses`

- **证据**：`internal/pattern/pattern.go:184-188` `if _, err := NormalizeUses(uses); err != nil { ... }` 后 `Step{ID:..., Uses: uses}` 使用原值而非归一化返回值；若调用方直接传 `Pattern{Steps: []string{"list_tasks"}}`（`NormalizeUses` 接受裸名并返回 `tool/list_tasks`），生成草案 `uses` 仍为 `list_tasks`，后续 `pipeline.Definition.Validate()` 或执行会失败；当前 `Cluster` 输出已归一，故线上 `ConfirmPattern` 不受影响。
- **建议**：使用 `norm, err := NormalizeUses(uses)` 并写入 `norm`，补裸名/已归一两种 Pattern 输入测试。

### N-04（NON-BLOCKING，Profile Service 细节）：`Create` 不生成 ID/时间、事件 payload/SubjectID/Active 与设计细节不一致

- **证据**：`internal/profile/service.go:75-93` `Create` 直接以调用方 `p.ID` 入库（空 ID 亦插入；测试均显式传 `"p1"`/`"p2"`，`service_test.go:72`、`workspace_profiles_test.go:19`），不生成 ID/时间，也不强制 `p.Active=false`（`p.Active=true` 可不经 `Activate` 直接 active 且无 `profile.activated` 事件）；`evt` 在 `s.store.Create` 调用时 `SubjectID` 为空（`:82-87`，DB `workspace_profiles.go:96` 才覆盖为 `p.ID`，fake `memStore` 收到空 SubjectID）；`profile.created` payload 仅 `name`、`profile.updated` 仅 `defaultGateway`、`profile.activated` 仅 `active`，与设计 `§4:110` “payload_json 含 name/defaultGateway/active”不完全一致；`db.Create`（`workspace_profiles.go:103`）返回输入 `p`，`CreatedAt/UpdatedAt` 为空；`db.Update` 允许把 `name` 更新为空串。
- **建议**：Service `Create` 生成 UUID（若 `p.ID==""`）、强制 `Active=false`、校验非空/trim 名称并设置 `evt.SubjectID`（若由服务生成 ID）；补齐事件 payload 字段、`Update` 校验/入参字段；测试覆盖空 ID/空白名/Active 输入/事件 SubjectID 与 payload。

### N-05（NON-BLOCKING，审计字段语义）：Profile 事件把 `profile.ID` 写入 `domain_events.workflow_id`

- **证据**：`internal/db/workspace_profiles.go:96,134,170` `evt.WorkflowID = p.ID`（Create/Update/Activate），而事件 `subject_type='workspace_profile'`、`subject_id=profile.ID`；`domain_events.workflow_id` 语义是工作流 ID，P2-1 `db.ListDomainEvents(..., workflowID, ...)` 按该列过滤；`workspace_profiles_test.go:43` 用 `d.ListDomainEvents(ctx,1,2,"p1","",50)` 查 profile 事件（依赖该写法）。
- **建议**：明确 profile 事件 `workflow_id` 应为空还是 profile ID 的约定并写入设计，或增加按 `subject_type/subject_id` 的读取接口，避免 P2-1/P2-2 审计列语义混杂。

### N-06（NON-BLOCKING，接入日志/测试）：`handleAIChat` 对 `perr != nil` 未 `slog.Warn`

- **证据**：`internal/server/aichat.go:58-66` `if p, perr := s.profiles.Active(...); perr == nil && p.DefaultGateway != "" { ... }`，仅在网关不可用时 `slog.Warn`（`:65`），对 `perr != nil`（无 active/DB 错误）无 `slog.Warn`；设计 V5 `§5.2:192` 写“无 active 或 DB 错误仅 `slog.Warn`（不阻断对话）并保留空串”；T5 `profile_adapter_test.go:18-55` 只测 active 生效与显式网关，无 profile/不可用网关/DB 错误未测（测试报告 `TD-001` 已声明 warn 分支未测）。
- **建议**：`perr != nil` 且非 `profile.ErrNotFound` 时 `slog.Warn`，并按设计明确无 active 是否记录日志；补 T5 无 profile、不可用网关、DB 错误回退断言。

### N-07（NON-BLOCKING，重试边界 R-01 延续）：重试时 `step.started` 每 attempt 发一次

- **证据**：`internal/server/execution_shadow.go:161-171` 在 `status=="running"` 且 `attempt` 变化时再次发 `KindStepStarted`；`pattern_adapter.go:34-57` 对每条 `step.started` 都追加 `StepSignal`；`pattern.StepSignal` 无 `stepId/attempt`，`ExtractSignature` 无去重；设计 V5 `§5.1:165` 仅保证正常（单 attempt）一步一信号。
- **建议**：明确重试语义（按 stepId 去重只计一次或显式按 attempt 计数），并在 `Signal`/适配层或 `ExtractSignature` 落地；补 `Retry>0`/失败重试夹具；不阻断主路径。

### N-08（NON-BLOCKING，测试/报告元数据）

- **证据**：测试报告 `TEST_REPORT_PROFILE_PATTERN.md:5` Deliverable ID 为 `TEST-DEL-P2-2`，MANIFEST 登记 `DEL-233`；T3 行 `:41` 称“动态 MCP 工具注册表分类（由 T4 验证）”，但 `pattern_adapter_test.go:16-76` 仅用 `list_tasks`/`write_file`，无 MCP/大写或动态 `NeedApproval` 夹具；T4/T3 未覆盖 I-01/I-02；`TD-001`~`TD-003` 已声明 warn/并发/Publish 缺口；`pattern_test.go:30-66` 未测 `Cluster` 混合租户与 `ExcludedWriteSteps` 非工具 uses；`internal/profile/service_test.go` 未测空 ID/空白名/Update 非法名/事件 payload/SubjectID。
- **建议**：修正报告 ID；按 I-01/I-02 与 N-01~N-07 补测试与断言；确保 T3/T4 证明范围与实际夹具一致。

### N-09（NON-BLOCKING，DB 返回/错误映射）

- **证据**：`internal/db/workspace_profiles.go:103` `Create` 返回入参 `p`（`CreatedAt/UpdatedAt` 未回读；`Active` 为入参值）；`mapProfileErr`（`:68-76`）仅映射名称唯一约束，未映射主键冲突/active 部分索引冲突；`db.Update` 空 name 可写入；`db.Create` 未校验 `OrgID/UserID > 0`。
- **建议**：Create 返回回读行（含时间戳/默认值），补充错误映射与输入校验；非阻断。

---

## 结论与验收建议

- **整体结论**：**FAIL**（2 项 BLOCKING：I-01、I-02；9 项 NON-BLOCKING：N-01~N-09）：
  1. **I-01**：`pattern.Cluster` 用 RFC3339 解析真实 SQLite `executions.started_at`（`YYYY-MM-DD HH:MM:SS`）失败，30 天窗口过滤在真实 `SuggestPatterns` 路径失效；现有 T3 人工 RFC3339 夹具与 T4 无超期执行掩盖。
  2. **I-02**：`pattern.Cluster` 分组键不含 `orgID/userID`，混合租户同 `Steps` 时后续租户被静默丢弃，违反设计 `(orgID,userID,Key)` 分组与 T3 覆盖缺口。
- **验收建议**：**暂不建议验收通过，不建议 commit/push 授权**。需 Implementer 修复 I-01（统一/兼容时间格式并补真实 SQLite 超期执行断言）、I-02（分组键加入租户字段并补混合租户测试），并处理 N-01（ConfirmPattern 注册表二次校验）、N-02（非工具 step 不计入 ExcludedWriteSteps）、N-03（BuildDraft 使用归一化 uses）、N-04~N-06（Profile Service/事件/日志测试细节）；更新实施/测试报告后提交第 2 轮独立实施复审。
- **声明**：本次仅静态审查与只读命令（`git status`/`git diff`/读文件、`go test`/`go build`/`go vet` 复跑；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件 `IMPLEMENTATION_REVIEW_PROFILE_PATTERN.md`（`DEL-234`））。审查结论不代表用户验收、批准或提交/部署授权；Manifest `DEL-234` 登记由 Maintainer 更新。
