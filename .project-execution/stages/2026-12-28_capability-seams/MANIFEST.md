# P1-S4 Capability 首批 seam（Capability Seam）阶段清单

## 首屏摘要（面向人）

- **一句话结论**：把 fs / llm / mcp / notify / store 的现有实现抽象为 `internal/capability` Registry 下的可替换 Provider，工具与 server 调用点从 Registry 取实现，行为与配置零回归。
- **当前状态**：设计/实施/测试/实施审查均完成（`DEL-155` CONDITIONAL PASS 0 阻断）；用户验收通过（`DEL-156`/`DEL-157`）；已按 `DEC-20261228-004` 冻结 `BASELINE-CAPABILITY-SEAMS-V1` 并 commit/push（`DEL-158`/`DEL-159`）；未部署。
- **关键要点**：
  1. 新的 `internal/capability` 只放接口/Registry/错误哨兵（零内部依赖），默认 Provider 适配器放在 `internal/server/capability_providers.go`，复用现有实现；
  2. 首批真实消费者：FS（list_dir/read_file/write_file/search_files）、MCP（initMCPTools/mcpToolExec）、Notify（notify_user/send_email 的投递核心）、Store（S3 workspace helpers）、LLM（aiChatRound 非主 SSE 路径）；
  3. `web` 仅定义接口与 Registry 槽位，S4 无内置 Provider、消费者迁移延后到 S5；
  4. 配置新增 `capabilities.{fs,llm,mcp,notify,store}` provider 名，缺省全内置；未知名称启动前报错；不新增 DB 迁移/路由/前端。
- **需要你做什么**：如需部署或启动 S5 请告知。
- **未决问题 / 风险**：LLM 主 SSE 流式路径（`handleAIChat` 上游请求与 `streamAIChatRefine`）S4 暂不迁移，留 S5 AgentRuntime；`web` 无内置实现。

> 文档类型：`STAGE_MANIFEST`
> Stage：`2026-12-28_capability-seams`
> 日期：2026-12-28
> Manifest Version：V1

## 阶段信息

- **Stage ID**：`2026-12-28_capability-seams`
- **阶段名称**：P1-S4 Capability 首批 seam
- **当前状态**：`DESIGNING`
- **阶段目标**：引入 `internal/capability` Registry 与首批能力接口，现有 fs/llm/mcp/notify/store 实现变为可装配 Provider；工具/调用点经 Registry 消费；行为等价。
- **依赖 / 上游基线**：S1 `BASELINE-CORE-FOUNDATION-V1`、S2 `BASELINE-EXECUTION-EVENT-LOG-V1`、S3 `BASELINE-WORKSPACE-ARTIFACT-V1`；目标架构 `DEL-102` P1-S4。
- **交付物清单**：

| Deliverable ID | Stage | Task ID | Artifact Type | Artifact Name | Relative Path | Owner Role | Version | Status |
|---|---|---|---|---|---|---|---|---|
| DEL-148 | 2026-12-28_capability-seams | TASK-001 | DECISION_RECORD | P1-S4 详细设计启动（灵活模式）决策记录 | `.project-execution/stages/2026-12-28_capability-seams/decisions/DECISION_RECORD_CAPABILITY_SEAMS_DESIGN_SCOPE.md` | Maintainer | V1 | ACCEPTED |
| DEL-149 | 2026-12-28_capability-seams | TASK-001 | DESIGN | Capability 首批 seam（P1-S4）详细设计（按 DEL-150 修订） | `.project-execution/stages/2026-12-28_capability-seams/design/DESIGN_CAPABILITY_SEAMS.md` | Designer（Maintainer 兼任） | V2 | SUBMITTED |
| DEL-150 | 2026-12-28_capability-seams | TASK-001 | DESIGN_REVIEW | P1-S4 详细设计独立审查报告（第 1 轮，FAIL：B-01~B-05） | `.project-execution/stages/2026-12-28_capability-seams/review-reports/DESIGN_REVIEW_CAPABILITY_SEAMS.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-151 | 2026-12-28_capability-seams | TASK-001 | DESIGN_REVIEW | P1-S4 详细设计独立审查报告（第 2 轮，V2 复审 CONDITIONAL PASS：0 阻断） | `.project-execution/stages/2026-12-28_capability-seams/review-reports/DESIGN_REVIEW_CAPABILITY_SEAMS_ROUND2.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-152 | 2026-12-28_capability-seams | TASK-001 | DECISION_RECORD | P1-S4 设计通过复审与实施（灵活模式）决策记录 | `.project-execution/stages/2026-12-28_capability-seams/decisions/DECISION_RECORD_CAPABILITY_SEAMS_IMPL_AUTH.md` | Maintainer | V1 | ACCEPTED |
| DEL-153 | 2026-12-28_capability-seams | TASK-001 | IMPLEMENTATION_REPORT | Capability 首批 seam 实施报告 | `.project-execution/stages/2026-12-28_capability-seams/implementation-reports/IMPLEMENTATION_REPORT_CAPABILITY_SEAMS.md` | Implementer（Maintainer 兼任） | V1 | SUBMITTED |
| DEL-154 | 2026-12-28_capability-seams | TASK-001 | TEST_REPORT | Capability 首批 seam 测试报告 | `.project-execution/stages/2026-12-28_capability-seams/test-reports/TEST_REPORT_CAPABILITY_SEAMS.md` | Maintainer（验证执行） | V1 | SUBMITTED |
| DEL-155 | 2026-12-28_capability-seams | TASK-001 | IMPLEMENTATION_REVIEW | Capability 首批 seam 独立实施审查报告（CONDITIONAL PASS：0 阻断） | `.project-execution/stages/2026-12-28_capability-seams/review-reports/IMPLEMENTATION_REVIEW_CAPABILITY_SEAMS.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-156 | 2026-12-28_capability-seams | TASK-001 | DECISION_RECORD | P1-S4 用户验收通过决策记录 | `.project-execution/stages/2026-12-28_capability-seams/decisions/DECISION_RECORD_CAPABILITY_SEAMS_ACCEPTANCE.md` | Maintainer | V1 | ACCEPTED |
| DEL-157 | 2026-12-28_capability-seams | TASK-001 | ACCEPTANCE | P1-S4 验收记录 | `.project-execution/stages/2026-12-28_capability-seams/acceptance/ACCEPTANCE_CAPABILITY_SEAMS.md` | Maintainer（记录）/ User（验收） | V1 | ACCEPTED |
| DEL-158 | 2026-12-28_capability-seams | TASK-001 | DECISION_RECORD | P1-S4 基线冻结与 commit/push 授权决策记录 | `.project-execution/stages/2026-12-28_capability-seams/decisions/DECISION_RECORD_CAPABILITY_SEAMS_BASELINE_COMMIT.md` | Maintainer | V1 | ACCEPTED |
| DEL-159 | 2026-12-28_capability-seams | TASK-001 | BASELINE | P1-S4 基线记录（BASELINE-CAPABILITY-SEAMS-V1） | `.project-execution/stages/2026-12-28_capability-seams/baseline/BASELINE_CAPABILITY_SEAMS_V1.md` | Maintainer | V1 | ACCEPTED |

## 阶段门禁

| Gate | 状态 | 证据/说明 |
|---|---|---|
| 详细设计 | 已提交，待独立设计审查 | `DEL-149` |
| 设计审查 | 第 1 轮 FAIL（`DEL-150`）→ V2 → 第 2 轮 `DEL-151` CONDITIONAL PASS（0 阻断） | `DEL-149`~`DEL-151` |
| 实施 / 测试 | 已完成（灵活模式自主推进） | `DEL-152`~`DEL-154` |
| 实施审查 | `DEL-155` CONDITIONAL PASS（0 阻断，N 项已记录） | `DEL-155` |
| 用户验收 | 已完成：验收通过（接受 N 项非阻断） | `DEL-156`（`DEC-20261228-003`）、`DEL-157` |
| 基线/发布 | 基线 `BASELINE-CAPABILITY-SEAMS-V1` 已冻结；已授权 commit/push；未部署 | `DEL-158`（`DEC-20261228-004`）、`DEL-159` |
| 设计批准 / 实施授权 | 未开始 | 灵活模式：阶段内自主推进，提交/推送另行授权 |
| 实施 / 测试 | 未开始 | — |
| 实施审查 | 未开始 | — |
| 用户验收 / 基线 | 未开始 | — |
