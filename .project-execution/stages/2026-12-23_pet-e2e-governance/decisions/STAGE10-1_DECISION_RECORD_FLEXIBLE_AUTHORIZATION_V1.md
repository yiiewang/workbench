# STAGE10-1 Decision Record：运行模式切换 FLEXIBLE、设计批准与预授权确认

> 文档类型：`DECISION_RECORD`
> 日期：2026-12-23
> Stage ID：`stage10-1`
> Task ID：`TASK-005`
> Deliverable ID：`DEL-021`（V1）

## DECISION RECORD：DEC-20261223-012（运行模式切换）

- Decision ID：`DEC-20261223-012`
- Project / Stage：Workbench / `stage10-1`（运行模式切换）
- Task ID：`TASK-005`
- Decision Type：运行模式切换
- Question：用户消息“进入智能授权模式”；技能仅定义 STRICT / FLEXIBLE 两种运行模式，问题为“智能授权模式希望如何处理？”（选项：切换FLEXIBLE预授权 / 保持STRICT / 自定义说明）。
- Available Options：
  1. 切换FLEXIBLE预授权：按 FLEXIBLE 规则切换，形成新 Decision Record + 任务授权记录（失效旧授权），明确任务/版本、允许文件/模块、操作类别与层级、排除项与有效期；确认前不改代码；设计批准、独立审查、用户验收、Commit/Push/部署仍单独授权。
  2. 保持STRICT：后续逐项授权。
  3. 自定义说明：不自动视为 FLEXIBLE。
- Selected Option：切换FLEXIBLE预授权
- User Decision：用户选择“切换FLEXIBLE预授权”。
- Runtime Mode：`FLEXIBLE`（由 `STRICT` 切换）
- Authorization Level(s) / Operations：`L1`、`L2-DOC`、`L2-PROD`、`L2-TEST`、`L2-TEST-REMEDIATE`、`L2-TEST-EXEC`（具体范围见 `TA-001` / `DEC-20261223-014`）；不含 `L3`
- Authorization Scope：自 2026-12-23 起运行模式切换为 `FLEXIBLE`；新模式下的具体任务与文件/操作授权以新建任务授权记录 `TA-001`（`DEL-022`）为准；旧任务授权/实施授权（`DEC-20261223-002`～`011`）自切换起不再用于后续修改，不得自动沿用；切换前已发生的变更保持现状，不追溯授权，也不因切换被否定。
- Explicitly Excluded Actions：L3 操作（删除/合并测试、改变既有测试意图/语义、文档迁移/重命名、删除/覆盖重要资料、范围外文件/模块修改、重大风险例外）；设计批准由用户单独作出（见 `DEC-20261223-013`）；用户最终验收；基线冻结；Git Commit、Git Push、部署
- Valid Conditions / Revocation：模式切换即时生效；`TA-001` 在其范围与有效期内生效；用户撤销/暂停或再次切换模式时立即失效，并停止在途任务的进一步文件修改；失效前的已完成产物保留历史状态
- Decision Timestamp：2026-12-23（平台提供日期，具体时刻 `UNKNOWN`）
- Related Deliverables：DEL-010 V3、DEL-013 V1、DEL-020 V1、DEL-021 V1、DEL-022 V1、`.project-execution/project-management/DELIVERABLE_MANIFEST.md`
- Decision Status：`DECISION_RECORDED`

## DECISION RECORD：DEC-20261223-013（设计批准）

- Decision ID：`DEC-20261223-013`
- Project / Stage：Workbench / `stage10-1`（整改设计基准批准）
- Task ID：`TASK-005`
- Decision Type：设计批准
- Question：是否批准 `DEL-010` V3 作为整改的设计基准？（FLEXIBLE 下生产代码修改仍须设计已获用户批准；选项：批准 DEL-010 V3 / 暂不批准 / 先修订设计）
- Available Options：
  1. 批准 DEL-010 V3：批准 `DEL-010` V3 追溯设计作为本次整改的设计基准；若后续发现需要改变已批准设计边界，仍暂停并请求新版本设计批准。
  2. 暂不批准：仅可执行不需要生产代码修改的测试/文档类整改。
  3. 先修订设计：先创建新版本设计文档并重新审查批准后再实施生产代码整改。
- Selected Option：批准 DEL-010 V3
- User Decision：用户选择“批准 DEL-010 V3”。
- Runtime Mode：`FLEXIBLE`
- Authorization Level(s) / Operations：设计批准（用户专属决策），不单独构成实施授权；实施范围见 `TA-001`
- Authorization Scope：批准 `DEL-010` V3（`.project-execution/stages/2026-12-23_pet-e2e-governance/design/STAGE10-1_DESIGN_PET_E2E_HARNESS_V3.md`，SHA-256 `3e28c2684d7cf2dc57c79d4e567d16d0de355f2215a8ae32daadf7141c28a4da`，243 行 / 40516 字节）作为 `TASK-005` 整改的设计基准；仅覆盖其现有设计边界内的整改，不包含改变设计边界的整改。
- Explicitly Excluded Actions：修改或替代 `DEL-010` V3 已批准设计边界/范围（须暂停并申请新版本设计批准）；设计已披露偏差 11 项（`DEL-010` §6）的整改；用户验收、基线冻结、Commit/Push/部署
- Valid Conditions / Revocation：适用于 `TASK-005` R1；设计基准版本变化或范围变化时失效，须重新取得设计批准
- Decision Timestamp：2026-12-23（平台提供日期，具体时刻 `UNKNOWN`）
- Related Deliverables：DEL-010 V3、DEL-021 V1、DEL-022 V1、`.project-execution/project-management/DELIVERABLE_MANIFEST.md`
- Decision Status：`DECISION_RECORDED`

## DECISION RECORD：DEC-20261223-014（FLEXIBLE 预授权范围确认）

- Decision ID：`DEC-20261223-014`
- Project / Stage：Workbench / `stage10-1`（`TASK-005` FLEXIBLE 预授权）
- Task ID：`TASK-005`
- Decision Type：FLEXIBLE 预授权
- Question：是否确认上述 FLEXIBLE 任务授权 TA-001 草案范围？（选项：确认 TA-001 草案（含 L2-PROD/L2-TEST/L2-TEST-REMEDIATE/L2-TEST-EXEC/L2-DOC，覆盖 `DEL-020` LOW-1/LOW-2/INFO-1 与 `DEL-013` F-02～F-07）/ 仅测试与文档类 / 暂不切换）
- Available Options：
  1. 确认 TA-001 草案：包含 `L2-PROD`/`L2-TEST`/`L2-TEST-REMEDIATE`/`L2-TEST-EXEC`/`L2-DOC` 全部范围，覆盖 `DEL-020` LOW-1/LOW-2/INFO-1 与 `DEL-013` F-02～F-07；确认后在范围内自主推进整改、测试与独立审查，不逐步重复询问。
  2. 仅测试与文档类：仅授权 `L2-TEST`/`L2-TEST-REMEDIATE`/`L2-TEST-EXEC`/`L2-DOC`，不含 `L2-PROD`；F-02/F-05/F-06/INFO-1 等生产代码项保持未授权。
  3. 暂不切换：不创建 TA-001，保持 STRICT。
- Selected Option：确认 TA-001 草案
- User Decision：用户选择“确认 TA-001 草案”。
- Runtime Mode：`FLEXIBLE`
- Authorization Level(s) / Operations：`L1`（只读/分析）、`L2-DOC`（授权目录内治理产物、Manifest、`CHANGELOG.md`）、`L2-PROD`（明确列出的生产文件）、`L2-TEST`（新增测试/非语义性维护）、`L2-TEST-REMEDIATE`（既有测试缺陷修复且不改变意图/语义）、`L2-TEST-EXEC`（`go test`/`go build`/`gofmt`、Python `unittest`/Harness 按需）；不含 `L3`
- Authorization Scope：与 `TA-001`（`DEL-022`）完全一致；覆盖 `DEL-020` LOW-1（测试意图注释/子测试命名）、LOW-2（IPv6 绑定测试跳过条件与地址族断言）、INFO-1（启动日志 URL）及 `DEL-013` F-02～F-07；允许在范围文件内修改、补测试、运行验证、生成实施/测试/审查/决策治理产物并更新 Manifest；允许启动独立 Reviewer 对整改做静态只读审查并仅新建审查报告（`L2-DOC`）
- Explicitly Excluded Actions：设计已披露偏差 11 项（`DEL-010` §6）；修改 `DEL-010` V3 或任何既有已 `ACCEPTED`/`VERIFIED`/`ARCHIVED` 产物原文（Manifest 登记/状态/哈希/引用更新除外）；`DEL-020` LOW-3（需改 `go.mod` 或历史报告）；INFO-2 非 E2E `server.host` 校验；`go.mod`/`go.sum` 依赖变更；遗留 `docs/` 与 `frontend/src/pet2d/docs/` 文档；未列入 `TA-001` 的文件/模块；删除/合并测试或改变既有测试意图/语义；文档迁移/重命名；用户验收、基线冻结、Git Commit、Git Push、部署
- Valid Conditions / Revocation：`TA-001` 在 `TASK-005` R1 范围内有效，至任务版本/范围变更或用户撤销；发现需触及未授权文件、设计边界变化、重大风险（持久化/恢复/并发/安全边界/业务状态）或测试语义变化时立即暂停并请示；用户撤销/模式切换即时失效
- Decision Timestamp：2026-12-23（平台提供日期，具体时刻 `UNKNOWN`）
- Related Deliverables：DEL-021 V1、DEL-022 V1、DEL-013 V1、DEL-020 V1、`.project-execution/project-management/DELIVERABLE_MANIFEST.md`
- Decision Status：`AUTHORIZATION_GRANTED`

## 补充说明

- 模式切换前已完成的产物与历史决策保持原状态与证据，不因切换失效；但旧授权（`DEC-20261223-002`～`011`）不得用于切换后的新修改。
- 独立审查仍强制，不得以 FLEXIBLE 预授权跳过；用户最终验收、Commit、Push、部署仍须分别单独授权。
