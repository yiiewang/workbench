# Deliverable Manifest — 2026-12-25 Core 骨架（P0-S1）

## 阶段概览（面向人）

- **本阶段目标**：在单二进制 + SQLite 不变、外部行为零变化的前提下，新增轻量 `internal/core`（App、服务注册、模块生命周期、启动前配置校验挂点），并把 `cmd/workbench` 的启动装配迁到 Core。
- **当前进度**：设计 4 轮审查 `DEL-109` PASS；实施与测试完成；实施审查 `DEL-114` PASS（0 阻断）；用户验收通过（`DEL-115`/`DEL-116`）；已按 `DEC-20261225-006` 冻结 `BASELINE-CORE-FOUNDATION-V1` 并 commit/push（`DEL-117`/`DEL-118`）；未部署。
- **用户需要做什么**：如需部署或启动 P0-S2 详细设计请告知。
- **未决问题 / 风险**：影响启动/关闭路径，需保证 E2E guard 装配顺序与 `NewAssembleOnly` 行为不变；不新增对外 API、不改 DB/前端/依赖。

## Manifest 元数据

- Project：Workbench
- Stage：`2026-12-25_core-foundation`（目录名即唯一阶段标识；对应架构 Roadmap P0-S1）
- Manifest Version：V11
- Maintainer：AI Maintainer（单实例会话）
- Created At：2026-12-25 / Updated At：2026-12-25
- 上游设计：`DEL-102`（`.project-execution/stages/2026-12-25_dsh-architecture-design/design/DESIGN_WORKBENCH_TARGET_ARCHITECTURE.md`）

## 交付物清单

| Deliverable ID | Stage | Task ID | Artifact Type | Artifact Name | Relative Path | Owner Role | Version | Status |
|---|---|---|---|---|---|---|---|---|
| DEL-104 | 2026-12-25_core-foundation | TASK-001 | DESIGN | Core 骨架详细设计（P0-S1，按 DEL-106/DEL-107/DEL-108 修订） | `.project-execution/stages/2026-12-25_core-foundation/design/DESIGN_CORE_FOUNDATION.md` | Designer（Maintainer 兼任） | V4 | SUBMITTED |
| DEL-105 | 2026-12-25_core-foundation | TASK-001 | DECISION_RECORD | Core 骨架详细设计用户认可决策记录 | `.project-execution/stages/2026-12-25_core-foundation/decisions/DECISION_RECORD_CORE_FOUNDATION_APPROVAL.md` | Maintainer | V1 | ACCEPTED |
| DEL-106 | 2026-12-25_core-foundation | TASK-001 | DESIGN_REVIEW | Core 骨架详细设计独立审查报告（第 1 轮，FAIL：F-01~F-04） | `.project-execution/stages/2026-12-25_core-foundation/review-reports/DESIGN_REVIEW_CORE_FOUNDATION.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-107 | 2026-12-25_core-foundation | TASK-001 | DESIGN_REVIEW | Core 骨架详细设计独立审查报告（第 2 轮，V2 复审 FAIL：F-01/F-03 残留 + F-05/F-06） | `.project-execution/stages/2026-12-25_core-foundation/review-reports/DESIGN_REVIEW_CORE_FOUNDATION_ROUND2.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-108 | 2026-12-25_core-foundation | TASK-001 | DESIGN_REVIEW | Core 骨架详细设计独立审查报告（第 3 轮，V3 复审 FAIL：仅 F-03 残留） | `.project-execution/stages/2026-12-25_core-foundation/review-reports/DESIGN_REVIEW_CORE_FOUNDATION_ROUND3.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-109 | 2026-12-25_core-foundation | TASK-001 | DESIGN_REVIEW | Core 骨架详细设计独立审查报告（第 4 轮，V4 复审 PASS：0 阻断） | `.project-execution/stages/2026-12-25_core-foundation/review-reports/DESIGN_REVIEW_CORE_FOUNDATION_ROUND4.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-110 | 2026-12-25_core-foundation | TASK-001 | DECISION_RECORD | Core 骨架实施与测试授权决策记录 | `.project-execution/stages/2026-12-25_core-foundation/decisions/DECISION_RECORD_CORE_FOUNDATION_IMPL_AUTH.md` | Maintainer | V1 | ACCEPTED |
| DEL-111 | 2026-12-25_core-foundation | TASK-001 | IMPLEMENTATION_REPORT | Core 骨架实施报告 | `.project-execution/stages/2026-12-25_core-foundation/implementation-reports/IMPLEMENTATION_REPORT_CORE_FOUNDATION.md` | Implementer（Maintainer 兼任） | V1 | SUBMITTED |
| DEL-112 | 2026-12-25_core-foundation | TASK-001 | TEST_REPORT | Core 骨架测试报告 | `.project-execution/stages/2026-12-25_core-foundation/test-reports/TEST_REPORT_CORE_FOUNDATION.md` | Maintainer（验证执行） | V1 | SUBMITTED |
| DEL-113 | 2026-12-25_core-foundation | TASK-001 | IMPLEMENTATION_REVIEW | Core 骨架独立实施审查报告（第 1 轮，FAIL：I-01） | `.project-execution/stages/2026-12-25_core-foundation/review-reports/IMPLEMENTATION_REVIEW_CORE_FOUNDATION.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-114 | 2026-12-25_core-foundation | TASK-001 | IMPLEMENTATION_REVIEW | Core 骨架独立实施审查报告（第 2 轮，I-01 整改复审 PASS：0 阻断） | `.project-execution/stages/2026-12-25_core-foundation/review-reports/IMPLEMENTATION_REVIEW_CORE_FOUNDATION_ROUND2.md` | Reviewer（独立 Agent） | V1 | VERIFIED |
| DEL-115 | 2026-12-25_core-foundation | TASK-001 | DECISION_RECORD | Core 骨架用户验收通过决策记录 | `.project-execution/stages/2026-12-25_core-foundation/decisions/DECISION_RECORD_CORE_FOUNDATION_ACCEPTANCE.md` | Maintainer | V1 | ACCEPTED |
| DEL-116 | 2026-12-25_core-foundation | TASK-001 | ACCEPTANCE | Core 骨架验收记录 | `.project-execution/stages/2026-12-25_core-foundation/acceptance/ACCEPTANCE_CORE_FOUNDATION.md` | Maintainer（记录）/ User（验收） | V1 | ACCEPTED |
| DEL-117 | 2026-12-25_core-foundation | TASK-001 | DECISION_RECORD | Core 骨架基线冻结与 commit/push 授权决策记录 | `.project-execution/stages/2026-12-25_core-foundation/decisions/DECISION_RECORD_CORE_FOUNDATION_BASELINE_COMMIT.md` | Maintainer | V1 | ACCEPTED |
| DEL-118 | 2026-12-25_core-foundation | TASK-001 | BASELINE | Core 骨架基线记录（BASELINE-CORE-FOUNDATION-V1） | `.project-execution/stages/2026-12-25_core-foundation/baseline/BASELINE_CORE_FOUNDATION_V1.md` | Maintainer | V1 | ACCEPTED |

## 阶段门禁记录

| 门禁 | 状态 | 证据 / 说明 |
|---|---|---|
| Stage C 详细设计 | 已提交，待审 | `DEL-104` |
| Stage D 设计审查 | 第 1 轮 FAIL（`DEL-106`）→ V2 → 第 2 轮 FAIL（`DEL-107`）→ V3 → 第 3 轮 FAIL（`DEL-108` 仅 F-03 残留）→ V4 → 第 4 轮 **PASS**（`DEL-109` 0 阻断） | `DEL-106`~`DEL-109` |
| 用户批准 / 实施授权 | 设计已认可（`DEC-20261225-003`）；实施/测试已授权（`DEC-20261225-004`）并完成 | `DEL-105`、`DEL-110`~`DEL-112` |
| Stage G 实施审查 | 第 1 轮 FAIL（`DEL-113` I-01）→ 已整改 → 第 2 轮 **PASS**（`DEL-114` 0 阻断） | `DEL-113`、`DEL-114` |
| Stage H 用户验收 | 已完成：验收通过（接受 I-02~I-06 非阻断已知项） | `DEL-115`（`DEC-20261225-005`）、`DEL-116` |
