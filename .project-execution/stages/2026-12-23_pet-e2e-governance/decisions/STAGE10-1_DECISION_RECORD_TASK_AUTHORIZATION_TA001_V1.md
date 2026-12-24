# STAGE10-1 Task Authorization：TA-001（FLEXIBLE 预授权）

> 文档类型：`DECISION_RECORD`（Task Authorization 记录，按 `templates/task-authorization.md`）
> 日期：2026-12-23
> Stage ID：`stage10-1`
> Task ID：`TASK-005`
> Deliverable ID：`DEL-022`（V1）
> Authorization ID：`TA-001`

## 授权元数据

- Authorization ID：`TA-001`
- Project：Workbench
- Stage / Milestone：`stage10-1`
- Task ID：`TASK-005`
- Task Revision：`R1`
- Maintainer：AI Maintainer（单实例会话；自实施/自验证部分按各产物注明）
- Created At：2026-12-23
- Updated At：2026-12-23

## 运行模式

- Mode：`FLEXIBLE`
- Mode Decision Reference：`DEC-20261223-012`（`DEL-021`）
- 上一次模式 / 授权版本（如切换）：`STRICT`；旧任务授权/实施授权 `DEC-20261223-002`～`011` 自 2026-12-23 模式切换起不再用于后续修改（已完成产物与历史证据保留）

## 授权主体与依据

- Granted By：User
- User Authorization Quote / Reference：用户选择“切换FLEXIBLE预授权”（`DEC-20261223-012`）→ 确认 `TA-001` 草案范围（`DEC-20261223-014`）→ 批准 `DEL-010` V3 作为整改设计基准（`DEC-20261223-013`）
- Authorization Scope Summary：在 `TASK-005` R1 范围内，按明确列出的文件与 L2 操作类别自主完成已审查发现整改、测试与独立审查，不得扩展范围或跳过验收/L3 边界
- Related Design Approval Reference：`DEC-20261223-013` 批准 `DEL-010` V3（`.project-execution/stages/2026-12-23_pet-e2e-governance/design/STAGE10-1_DESIGN_PET_E2E_HARNESS_V3.md`）
- Related Task Specification：`TASK-005` R1 — 覆盖 `DEL-020` LOW-1/LOW-2/INFO-1 与 `DEL-013` F-02～F-07 的整改（本文件“授权范围”）

## 授权范围

- Allowed Modules / Files / Directories：
  - `L2-PROD`（仅限以下生产文件，且仅限对应发现的最小改动）：
    - `cmd/workbench/main.go`（`DEL-020` INFO-1 启动日志 URL，`DEL-013` F-06 日志/展示可观测性最小改动）
    - `internal/server/audit.go`（`DEL-013` F-02 OPEN 状态写入边界）
    - `internal/server/middleware.go`（`DEL-013` F-02 限流/中间件相关最小改动）
    - `internal/server/server.go`（`DEL-013` F-02 路由/守卫相关最小改动）
    - `internal/server/e2e_init_guard.go`（`DEL-013` F-02/F-06 守卫/可观测性相关最小改动）
    - `internal/db/e2e_bootstrap.go`、`internal/db/e2e_init_guard.go`（`DEL-013` F-05 白名单去重，不改变白名单语义）
  - `L2-TEST` / `L2-TEST-REMEDIATE`（新增测试、非语义性维护或已确认测试缺陷修复；不得改变既有测试意图/语义）：
    - `cmd/workbench/main_test.go`（`DEL-020` LOW-1/LOW-2）
    - `internal/db/e2e_bootstrap_test.go`、`internal/db/e2e_init_guard_test.go`（`DEL-013` F-04/F-05/F-07 相关补测/断言增强）
    - `internal/server/e2e_init_guard_test.go`、`internal/server/audit_test.go`（`DEL-013` F-02/F-06 相关补测/断言增强）
    - `frontend/tests/pet/stage10_1a/test_ai_local_stub.py`（`DEL-013` F-03）
    - `frontend/tests/pet/stage10_1a/e2e_harness.py`（仅 `DEL-013` F-04 文件头/注释与必要测试修复，不改变测试语义）
  - `L2-DOC`：
    - `.project-execution/stages/2026-12-23_pet-e2e-governance/` 下新增整改相关的实施报告、测试报告、审查报告、决策/任务授权记录
    - `.project-execution/project-management/DELIVERABLE_MANIFEST.md`（登记、状态、路径、哈希锚点与摘要更新）
    - `CHANGELOG.md`（`[Unreleased]` 记录本次整改，遵循 Keep a Changelog 中文技术细节要求）
  - `L2-TEST-EXEC`：按需执行 `go test`、`go build`、`gofmt`、`python3 -m unittest` 及相关 Harness 验证（不包含 Commit/Push/部署）
- Forbidden Modules / Files / Directories：
  - 设计已披露偏差 11 项（`DEL-010` §6）涉及的文件与范围
  - `DEL-010` V3 或任何既有已 `ACCEPTED`/`VERIFIED`/`ARCHIVED` 治理产物原文（Manifest 登记/状态/哈希/引用更新除外）
  - `DEL-020` LOW-3 整改所需的 `go.mod`/`go.sum` 或历史报告修改
  - `DEL-020` INFO-2 非 E2E `server.host` 校验涉及的 `internal/config/config.go` 及配置行为变更
  - 遗留 `docs/` 与 `frontend/src/pet2d/docs/` 文档
  - 任何未在上面列出的文件、模块或目录
- Excluded Operations：
  - 删除/合并既有测试或改变既有测试意图/语义（L3，需单独明确授权）
  - 文档迁移、重命名、删除（L3）
  - 修改已批准设计边界/范围、扩大任务范围（L3/需新设计批准）
  - 删除/覆盖重要资料或数据、改变持久化顺序/恢复语义/安全边界的例外操作（L3）
  - 用户最终验收、基线冻结、Git Commit、Git Push、部署

## 授权层级与操作类别

- Authorization Level(s)：`L1`、`L2-DOC`、`L2-PROD`、`L2-TEST`、`L2-TEST-REMEDIATE`、`L2-TEST-EXEC`
- Allowed Operations（按操作授权矩阵逐项勾选/填写）：
  - `[x] L1 READ / INVESTIGATE / ANALYZE`
  - `[x] L2-DOC`（仅授权目录内工程产物/Manifest/CHANGELOG；基线冻结须在用户验收通过后且需另行授权）
  - `[x] L2-PROD`（仅限上述允许生产文件与对应发现的最小改动）
  - `[x] L2-TEST`（新增测试或既有测试非语义性维护，仅限上述允许文件）
  - `[x] L2-TEST-REMEDIATE`（修复已确认测试缺陷/断言增强，保留原测试意图与语义，仅限上述允许文件）
  - `[x] L2-TEST-EXEC`（执行测试/构建/格式检查验证命令；不包含 Commit/Push/部署）
  - `[ ] L3`（未授予；任何 L3 操作须逐项单独明确授权）
- L3 Separate Authorizations（如适用，逐项记录）：
  - 操作 / 对象 / 范围：无（未授予任何 L3）
  - 用户授权原文或 Decision Record：不适用
  - 是否允许删除/合并测试（须满足 `references/testing.md`）：NOT_GRANTED
  - 是否允许改变既有测试意图/语义（L3 单独授权，须说明原意图、变更理由与分析）：NOT_GRANTED
  - Git Commit / Push / 部署（均默认 NOT_GRANTED；各自单独授权）：NOT_GRANTED
- Explicitly NOT Granted：`L3` 全部操作、设计已披露偏差整改、修改已批准设计边界、`go.mod`/`go.sum` 变更、非 E2E `server.host` 校验、遗留 `docs/` 与 `frontend/src/pet2d/docs/` 修改、删除/合并测试或改变测试语义、用户验收、基线冻结、Git Commit、Git Push、部署

## 有效条件与失效

- Conditions / Preconditions：
  - 设计批准已获用户作出（`DEC-20261223-013`，批准 `DEL-010` V3）；
  - 仅在 `TASK-005` R1 明确列出的文件与操作类别内执行；
  - 独立审查仍强制：整改完成后须由独立 Reviewer 按适用设计/发现进行审查；`DEL-017`/Maintainer 自验证结果不得表述为独立验证；
  - 发现需触及未授权文件、需改变设计边界、出现重大风险（持久化顺序、恢复、幂等、并发一致性、安全边界、业务状态）或需改变测试语义时立即暂停并请求用户授权。
- Valid Until / Validity：至 `TASK-005` R1 完成、任务版本/范围变更或用户撤销（无固定期限）
- Revocation / Mode Switch Handling：用户撤销、暂停或再次切换模式时立即失效；停止新的文件修改与任务派发，在途异步任务请求停止并记录真实状态（不得伪造 `CANCELLED`）；失效后仍发生的变更按未授权变更处理
- Authorization Validity：`ACTIVE`（自 2026-12-23 用户确认起）
- Revoked / Superseded At：不适用（旧授权 `DEC-20261223-002`～`011` 于 2026-12-23 模式切换起失效，仅不再用于后续修改）
- Revocation / Change Evidence：`DEC-20261223-012`、`DEC-20261223-013`、`DEC-20261223-014`

## 独立审查与验收边界

- Independent Review Required：`YES`（不得因 FLEXIBLE 预授权跳过；审查报告为 L2-DOC，可由独立 Agent Reviewer 只读审查并仅写入 `.project-execution/stages/2026-12-23_pet-e2e-governance/review-reports/` 指定报告）
- Design Approval：已由用户批准（`DEC-20261223-013`，`DEL-010` V3）
- User Acceptance：`用户最终决定（未授予/未完成）`
- Commit / Push / Deploy：`NOT_GRANTED`（各自须单独明确授权；验收通过也不得自动执行）

## 子任务与并行授权传递

- Subagent / Async Task Authorizations：
  - 独立 Reviewer：Agent Task ID 为平台实际返回 ID（于相应报告/Manifest 记录）；允许范围=静态只读审查 + 仅新建指定审查报告；继承操作类别=`L1` + `L2-DOC`（仅 review-reports 报告）；禁止=修改代码/测试/配置/遗留文档/既有治理产物、运行测试/构建/服务/数据库/部署；授权依据=`TA-001` + 对应审查授权决策记录
  - Maintainer 直接执行（单实例会话）：按授权范围实施、验证与生成治理产物；自实施/自验证产物须注明非独立审查
- 并行隔离：每个并行任务只能使用本授权中明确分配给它的子范围；不得互相转授、扩大或代签授权
- 撤销通知方式：用户明确说明或结构化交互立即生效；Maintainer 停止派发并通知在途 Subagent；平台能力限制如实记录

## 使用规则

1. 修改或执行本授权覆盖的项目状态前，必须确认操作在 `TA-001` 明确列出的文件与操作类别内；超出范围立即暂停并请求用户授权。
2. 空白字段、模糊表述（如“按需处理”“全部授权”）不构成授权；本授权仅覆盖明确列出的范围与 L2 子类别。
3. 模式切换、授权范围/版本变更或用户撤销时本授权立即失效；旧授权不得沿用。
4. FLEXIBLE 预授权不覆盖 L3、Commit、Push、部署、删除/合并测试、改变测试意图/语义、文档迁移、范围外修改。
5. 设计批准、独立审查、用户最终验收仍是独立决策，不由本授权替代。
