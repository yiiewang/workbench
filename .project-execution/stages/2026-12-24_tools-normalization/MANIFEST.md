# Deliverable Manifest — Stage 12.0 tools 体系规范化

## 阶段概览（面向人）

- **本阶段目标**：按“基础工具 / 复合工具 / 功能形态”三层模型统一工具入口；阶段拆为两步——**TASK-001（12-0a）纯规范化**（元数据/目录/声明式别名/最小 Profile/统一授权，严格行为不变，先做）与 **TASK-002（12-0b）复合嵌套保护**（权限交集、循环/深度限制，行为收紧，后做）。
- **当前进度**：12-0a（TASK-001）已实施、测试通过、独立实施审查 PASS、用户验收通过，并已按 `DEC-20261224-019` 冻结基线 `BASELINE-STAGE12-0A-V1`、完成本阶段 Git Commit；Push/部署未授权。12-0b（TASK-002）仍 FAIL（B-01）未批准/未实施。
- **用户需要做什么**：如需 Push/部署请另行单独授权；下一步可回到 `stage12-1` 修订设计并消费 12-0a 的 `pet` Profile。
- **未决问题 / 风险**：12-0b 属行为变更，待后续修订/复审；`pet` Profile 留给 `stage12-1` 消费；既有未提交前端改动与 `stage12-1` 文档未纳入本次提交。

## Manifest 元数据

- Project：Workbench
- Stage / Sub-stage：Stage 12.0 tools 体系规范化（12-0a 纯规范化 + 12-0b 复合嵌套保护）
- Stage ID：`stage12-0`
- Manifest Version：V7
- Maintainer：AI Maintainer（单实例会话）
- Created At：2026-12-24
- Updated At：2026-12-24

## 产物摘要

| Deliverable ID | Stage ID | Task ID | Artifact Type | Artifact Name | Relative Path | Owner Role | Version | Status |
|---|---|---|---|---|---|---|---|---|
| DEL-052 | stage12-0 | TASK-001 | DECISION_RECORD | tools 体系规范化独立阶段与设计阶段授权决策记录 | `.project-execution/stages/2026-12-24_tools-normalization/decisions/STAGE12-0_DECISION_RECORD_TOOLS_NORMALIZATION_SCOPE.md` | Maintainer | V1 | BASELINED |
| DEL-053 | stage12-0 | TASK-001 | DISCOVERY | tools 体系现状调查（V3 补充无审批写工具/测试注入/并发事实） | `.project-execution/stages/2026-12-24_tools-normalization/discovery/STAGE12-0_DISCOVERY_TOOLS_NORMALIZATION.md` | Maintainer（分析执行） | V3 | BASELINED |
| DEL-054 | stage12-0 | TASK-001 / TASK-002 | DESIGN | tools 体系规范化设计方案 V5（按 DEL-056 修订 + 实施小修顺序；12-0b 部分未批准） | `.project-execution/stages/2026-12-24_tools-normalization/design/STAGE12-0_DESIGN_TOOLS_NORMALIZATION.md` | Designer（Maintainer 兼任） | V5 | BASELINED |
| DEL-055 | stage12-0 | TASK-001 / TASK-002 | TEST_PLAN | tools 体系规范化测试计划 V4（基线快照 + A/B 分组） | `.project-execution/stages/2026-12-24_tools-normalization/test-plans/STAGE12-0_TEST_PLAN_TOOLS_NORMALIZATION.md` | Designer（Maintainer 兼任） | V4 | BASELINED |
| DEL-056 | stage12-0 | TASK-001 / TASK-002 | DESIGN_REVIEW | tools 体系规范化独立设计审查报告（第 1 轮，FAIL） | `.project-execution/stages/2026-12-24_tools-normalization/review-reports/STAGE12-0_DESIGN_REVIEW_TOOLS_NORMALIZATION.md` | Reviewer（独立 Agent） | V1 | BASELINED |
| DEL-057 | stage12-0 | TASK-001 / TASK-002 | DESIGN_REVIEW | tools 体系规范化独立设计审查报告（第 2 轮：12-0a PASS / 12-0b FAIL B-01） | `.project-execution/stages/2026-12-24_tools-normalization/review-reports/STAGE12-0_DESIGN_REVIEW_TOOLS_NORMALIZATION_ROUND2.md` | Reviewer（独立 Agent） | V1 | BASELINED |
| DEL-058 | stage12-0 | TASK-001 | DECISION_RECORD | 12-0a 设计批准与实施/测试授权决策记录 | `.project-execution/stages/2026-12-24_tools-normalization/decisions/STAGE12-0_DECISION_RECORD_12_0A_APPROVAL_AUTH_V1.md` | Maintainer | V1 | BASELINED |
| DEL-059 | stage12-0 | TASK-001 | IMPLEMENTATION_REPORT | tools 体系规范化 12-0a 实施报告 | `.project-execution/stages/2026-12-24_tools-normalization/implementation-reports/STAGE12-0_IMPLEMENTATION_REPORT_TOOLS_NORMALIZATION.md` | Implementer（Maintainer 兼任） | V1 | BASELINED |
| DEL-060 | stage12-0 | TASK-001 | TEST_REPORT | tools 体系规范化 12-0a 测试报告 | `.project-execution/stages/2026-12-24_tools-normalization/test-reports/STAGE12-0_TEST_REPORT_TOOLS_NORMALIZATION.md` | Maintainer（验证执行） | V1 | BASELINED |
| DEL-061 | stage12-0 | TASK-001 | IMPLEMENTATION_REVIEW | tools 体系规范化 12-0a 独立实施审查报告（PASS，4 项非阻断） | `.project-execution/stages/2026-12-24_tools-normalization/review-reports/STAGE12-0_IMPLEMENTATION_REVIEW_TOOLS_NORMALIZATION.md` | Reviewer（独立 Agent） | V1 | BASELINED |
| DEL-062 | stage12-0 | TASK-001 | DECISION_RECORD | 12-0a 用户验收通过决策记录 | `.project-execution/stages/2026-12-24_tools-normalization/decisions/STAGE12-0_DECISION_RECORD_ACCEPTANCE_V1.md` | Maintainer | V1 | BASELINED |
| DEL-063 | stage12-0 | TASK-001 | ACCEPTANCE | Stage 12.0（12-0a）验收记录 | `.project-execution/stages/2026-12-24_tools-normalization/acceptance/STAGE12-0_ACCEPTANCE_TOOLS_NORMALIZATION.md` | Maintainer（记录）/ User（验收） | V1 | BASELINED |
| DEL-064 | stage12-0 | TASK-001 | DECISION_RECORD | 12-0a 基线冻结与提交授权决策记录 | `.project-execution/stages/2026-12-24_tools-normalization/decisions/STAGE12-0_DECISION_RECORD_BASELINE_COMMIT_V1.md` | Maintainer | V1 | ACCEPTED |
| DEL-065 | stage12-0 | TASK-001 | BASELINE | tools 体系规范化 12-0a 基线记录（BASELINE-STAGE12-0A-V1） | `.project-execution/stages/2026-12-24_tools-normalization/baseline/STAGE12-0_BASELINE_TOOLS_NORMALIZATION.md` | Maintainer | V1 | ACCEPTED |

## 产物详情

### DEL-052

- Deliverable ID：`DEL-052`
- Stage ID：`stage12-0`
- Task ID：`TASK-001`
- Agent Task ID：无（单实例会话内直接执行）
- Artifact Type：`DECISION_RECORD`
- Artifact Name：tools 体系规范化独立阶段与设计阶段授权决策记录
- Purpose：记录用户选择单独开新阶段推进 tools 规范化，授权创建本阶段治理文档（L2-DOC）；明确 STRICT/Full、实施未授权、与 `stage12-1` 的关系
- Relative Path：`.project-execution/stages/2026-12-24_tools-normalization/decisions/STAGE12-0_DECISION_RECORD_TOOLS_NORMALIZATION_SCOPE.md`
- Expected Format：Markdown 文档
- Completion Criteria：包含 Decision ID、阶段范围、授权操作类别与排除项、实施授权状态
- Owner Role：Maintainer
- Version：`V1`
- Status：`ACCEPTED`
- Depends On：无
- Review Reference：不适用（用户决策记录）
- Acceptance Reference：不适用
- Created At：2026-12-24
- Updated At：2026-12-24
- Blockers / Notes：Decision ID `DEC-20261224-015`；不含实施/测试执行/提交/部署授权。

### DEL-053

- Deliverable ID：`DEL-053`
- Stage ID：`stage12-0`
- Task ID：`TASK-001`
- Agent Task ID：无
- Artifact Type：`DISCOVERY`
- Artifact Name：tools 体系现状调查
- Purpose：记录 `aiTool` 定义、`allTools`/MCP 装配、别名硬编码、`NeedApproval` 多义、调用方权限分散等只读事实及缺口
- Relative Path：`.project-execution/stages/2026-12-24_tools-normalization/discovery/STAGE12-0_DISCOVERY_TOOLS_NORMALIZATION.md`
- Expected Format：Markdown 文档（含文件路径与行号证据）
- Completion Criteria：事实清单、缺口、约束与未知项完整；不修改仓库源码
- Owner Role：Maintainer（分析执行）
- Version：`V3`
- Status：`SUBMITTED`
- Depends On：`DEL-052`
- Review Reference：`DEL-056` V1（FAIL，要求补充事实）
- Acceptance Reference：待定
- Created At：2026-12-24
- Updated At：2026-12-24
- Blockers / Notes：V3 按 `DEL-056` 补充无审批写工具例外、测试注入 MCP、非工具 allowWrite、并发 RunContext 等事实；设计审查尚未通过。

### DEL-054

- Deliverable ID：`DEL-054`
- Stage ID：`stage12-0`
- Task ID：`TASK-001`（12-0a）/ `TASK-002`（12-0b）
- Agent Task ID：无
- Artifact Type：`DESIGN`
- Artifact Name：tools 体系规范化设计方案（12-0a 纯规范化 + 12-0b 复合嵌套保护）
- Purpose：定义三层工具模型、12-0a 元数据/统一 catalog/声明式别名/最小 Profile/统一授权（行为不变），以及 12-0b 复合嵌套权限交集/循环/深度保护（后做）；给出实施边界、验收标准与回滚
- Relative Path：`.project-execution/stages/2026-12-24_tools-normalization/design/STAGE12-0_DESIGN_TOOLS_NORMALIZATION.md`
- Expected Format：Markdown 文档（含 Mermaid 结构图与表）
- Completion Criteria：覆盖目标/非目标、分层模型、12-0a 与 12-0b 设计、行为等价、实施边界、验收标准与风险；标注设计未批准/实施未授权
- Owner Role：Designer（Maintainer 兼任）
- Version：`V5`
- Status：`SUBMITTED`
- Depends On：`DEL-053`
- Review Reference：`DEL-056` V1（FAIL）→ `DEL-057` V1（12-0a PASS / 12-0b FAIL B-01）
- Acceptance Reference：待定
- Created At：2026-12-24
- Updated At：2026-12-24
- Blockers / Notes：V5 为 12-0a 批准后的小修（§3.4 pet 内置顺序按实际 catalog 顺序：`query_activity` 在 `recall` 前，已记录于 `DEL-059`）；12-0a 已获批准并实施，12-0b 仍未批准/未实施。

### DEL-055

- Deliverable ID：`DEL-055`
- Stage ID：`stage12-0`
- Task ID：`TASK-001`（12-0a）/ `TASK-002`（12-0b）
- Agent Task ID：无
- Artifact Type：`TEST_PLAN`
- Artifact Name：tools 体系规范化测试计划（A 组 12-0a / B 组 12-0b）
- Purpose：A 组锁定 12-0a 行为等价（目录/元数据/别名/Profile/单层授权/调度/构建），B 组定义 12-0b 嵌套权限交集/循环/深度/隔离验收；含测试资产、命令与未覆盖项
- Relative Path：`.project-execution/stages/2026-12-24_tools-normalization/test-plans/STAGE12-0_TEST_PLAN_TOOLS_NORMALIZATION.md`
- Expected Format：Markdown 文档
- Completion Criteria：包含追溯表（A/B 分组，目的、断言、状态）、测试资产、场景用例、命令与未覆盖项；不声称已执行
- Owner Role：Designer（Maintainer 兼任）
- Version：`V4`
- Status：`SUBMITTED`
- Depends On：`DEL-054`
- Review Reference：`DEL-056` V1（FAIL，要求补充等价断言）→ 待 `DEL-057` 第 2 轮复审
- Acceptance Reference：待定
- Created At：2026-12-24
- Updated At：2026-12-24
- Blockers / Notes：V4 新增实施前基线快照（顺序/payload/别名/mail advice）、覆盖无审批写工具/非只读 MCP search/测试注入 MCP/UseWebSearch=false/黑名单校验入口/非工具预授权；B 组改为确定性期望与并行 `-race`；测试执行需 `L2-TEST-EXEC` 授权。

### DEL-056

- Deliverable ID：`DEL-056`
- Stage ID：`stage12-0`
- Task ID：`TASK-001` / `TASK-002`
- Artifact Type：`DESIGN_REVIEW`
- Artifact Name：tools 体系规范化独立设计审查报告
- Purpose：对 `DEL-053` V2、`DEL-054` V3、`DEL-055` V3 做独立设计审查，给出 PASS/CONDITIONAL PASS/FAIL 与阻断/非阻断问题
- Relative Path：`.project-execution/stages/2026-12-24_tools-normalization/review-reports/STAGE12-0_DESIGN_REVIEW_TOOLS_NORMALIZATION.md`
- Expected Format：Markdown 文档
- Completion Criteria：列明审查对象版本/路径、范围、结论、问题分级与证据、是否可进入用户批准
- Owner Role：Reviewer（独立 Agent）
- Version：`V1`
- Status：`VERIFIED`
- Agent Task ID：`agent-20619874-34d7-47f3-bc9c-03c0f8c08408`
- Depends On：`DEL-053`、`DEL-054`、`DEL-055`
- Review Reference：不适用（本文件为审查报告）
- Acceptance Reference：待定
- Created At：2026-12-24
- Updated At：2026-12-24
- Blockers / Notes：结论 FAIL（12-0a FAIL / 12-0b FAIL），13 项 BLOCKING（F-01~F-13）+1 项 NON-BLOCKING；已触发 V4 修订，待第 2 轮复审。

### DEL-057

- Deliverable ID：`DEL-057`
- Stage ID：`stage12-0`
- Task ID：`TASK-001` / `TASK-002`
- Artifact Type：`DESIGN_REVIEW`
- Artifact Name：tools 体系规范化独立设计审查报告（第 2 轮）
- Purpose：对 `DEL-053` V3、`DEL-054` V4、`DEL-055` V4 做第 2 轮独立设计审查，核对 F-01~F-13 是否关闭并给出最终结论
- Relative Path：`.project-execution/stages/2026-12-24_tools-normalization/review-reports/STAGE12-0_DESIGN_REVIEW_TOOLS_NORMALIZATION_ROUND2.md`
- Expected Format：Markdown 文档
- Completion Criteria：列明审查对象版本/路径、上一轮问题关闭情况、新阻断项（如有）、结论
- Owner Role：Reviewer（独立 Agent）
- Version：`V1`
- Status：`VERIFIED`
- Agent Task ID：`agent-c58b96a2-7b93-459e-ab23-c1316eb6d21d`
- Depends On：`DEL-053`、`DEL-054`、`DEL-055`、`DEL-056`
- Review Reference：不适用（本文件为审查报告）
- Acceptance Reference：待定
- Created At：2026-12-24
- Updated At：2026-12-24
- Blockers / Notes：结论 FAIL（整体）；12-0a PASS（F-01~F-09 关闭，残留 N-01~N-03 非阻断）；12-0b FAIL（B-01：chat 审批与 `/api/pipeline/run` 根授权只取 `def.AllowWrite`，未合并 `with.tools` 既有预授权，与 mergeAllowWrite 保持矛盾）；12-0b 后做、需单独修订复核。

## 阶段门禁记录

| 门禁 | 状态 | 证据 / 说明 |
|---|---|---|
| Stage A 现状 | 已完成 | `DEL-053` |
| Stage B 需求 | 已包含于设计/决策 | `DEL-052`、`DEL-054` |
| Stage C 设计 + 测试设计 | V4 已修订提交 | `DEL-054` V4、`DEL-055` V4（按 `DEL-056` 修订） |
| Stage D 设计审查 | 第 1 轮 FAIL（`DEL-056`）；第 2 轮：12-0a PASS / 12-0b FAIL(B-01)（`DEL-057`） | `DEL-056` V1、`DEL-057` V1 |
| 用户设计批准/实施授权 | 已批准 12-0a 设计并授权实施+测试（12-0b 未授权） | `DEL-058`（`DEC-20261224-017`） |
| Stage E 实施 | 已提交（12-0a 完成） | `DEL-059`、`DEL-058` |
| Stage F 测试 | 已执行（A 组全部 PASS） | `DEL-060` |
| Stage G 实施审查 | 已完成：PASS（4 项 NON-BLOCKING，无阻断） | `DEL-061` V1（独立 Agent `agent-37465b40-d5d1-4af8-88e0-ca9d886eba44`） |
| Stage H 用户验收 | 已完成：12-0a 验收通过（接受已知项） | `DEL-062`（`DEC-20261224-018`）、`DEL-063` |
| Stage I 基线 | 已完成：12-0a 基线冻结 `BASELINE-STAGE12-0A-V1`（12-0b 不在范围） | `DEL-065`、`DEL-064`（`DEC-20261224-019`） |
| Git Commit | 已授权并执行（仅本阶段相关文件；英文消息）；Push/部署未授权 | `DEC-20261224-019` |
| Stage F–I | 未开始 | — |
