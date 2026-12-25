# Deliverable Manifest — 2026-12-25 DSH 架构借鉴与 Workbench 目标架构设计

## 阶段概览（面向人）

- **本阶段目标**：基于 Workbench 实际源码（commit `336c56f`）与 DeepSeek Harness（DSH，commit `e018ed8`）源码/官方文档，完成架构研究（现状审计 + DSH 架构研究 + 对比 + 目标架构 + 数据模型 + Go 接口设计 + 演进 Roadmap + 最终架构决策）。
- **当前进度**：调研与设计文档已提交（`DEL-100`~`DEL-102`）；用户已认可目标架构路线并授权 commit/push（`DEL-103` / `DEC-20261225-002`）；属**只读研究与设计**阶段，**未修改任何源码、配置、数据结构**，实施未授权。
- **用户需要做什么**：P0 已拆分为三个登记阶段（`2026-12-25_core-foundation`、`2026-12-25_execution-event-log`、`2026-12-25_workspace-artifact`）；S1 详细设计已提交，待审阅批准。
- **未决问题 / 风险**：DSH 为 TypeScript/Node + Cordis 全插件架构，不能直接照搬；Go 侧需自建轻量 Core/Registry/Event（见设计 §九）；部分 DSH 文档与源码细节仅按公开仓库静态阅读，未运行 DSH 测试；Workbench 现状部分数字（路由数、包/表）按当前工作区统计。

## Manifest 元数据

- Project：Workbench
- Stage：`2026-12-25_dsh-architecture-design`（目录名即唯一阶段标识）
- Manifest Version：V3
- Maintainer：AI Maintainer（单实例会话）
- Created At：2026-12-25 / Updated At：2026-12-25
- 参考仓库：Workbench `github.com/yiiewang/workbench` @ `336c56f`；DSH `github.com/deepseek-ai/deepseek-harness` @ `e018ed8`（0.4.0-alpha.1 附近）
- 模式：STRICT / Full（架构研究与设计；只读研究 + L2-DOC 文档产出）

## 交付物清单

| Deliverable ID | Stage | Task ID | Artifact Type | Artifact Name | Relative Path | Owner Role | Version | Status |
|---|---|---|---|---|---|---|---|---|
| DEL-100 | 2026-12-25_dsh-architecture-design | TASK-001 | DECISION_RECORD | 架构研究范围与只读约束决策记录 | `.project-execution/stages/2026-12-25_dsh-architecture-design/decisions/DECISION_RECORD_ARCHITECTURE_RESEARCH_SCOPE.md` | Maintainer | V1 | ACCEPTED |
| DEL-101 | 2026-12-25_dsh-architecture-design | TASK-001 | DISCOVERY | Workbench 现状审计与 DSH 架构研究报告 | `.project-execution/stages/2026-12-25_dsh-architecture-design/discovery/DISCOVERY_WORKBENCH_AND_DSH.md` | Maintainer（分析执行） | V1 | SUBMITTED |
| DEL-102 | 2026-12-25_dsh-architecture-design | TASK-001 | DESIGN | Workbench 目标技术架构与演进设计 | `.project-execution/stages/2026-12-25_dsh-architecture-design/design/DESIGN_WORKBENCH_TARGET_ARCHITECTURE.md` | Designer（Maintainer 兼任） | V1 | SUBMITTED |
| DEL-103 | 2026-12-25_dsh-architecture-design | TASK-001 | DECISION_RECORD | 目标架构方向认可与待提交变更 commit/push 授权决策记录 | `.project-execution/stages/2026-12-25_dsh-architecture-design/decisions/DECISION_RECORD_ARCHITECTURE_DIRECTION_APPROVAL.md` | Maintainer | V1 | ACCEPTED |

## 阶段门禁记录

| 门禁 | 状态 | 证据 / 说明 |
|---|---|---|
| Stage A 调研（Workbench 源码 + DSH 源码/文档） | 已完成 | `DEL-101` |
| Stage B 设计（目标架构/Roadmap/决策） | 已提交，待用户审阅 | `DEL-102` |
| 设计审查 / 批准 | 用户认可目标架构路线（`DEC-20261225-002`）；P0/P1 实施前仍需单独设计与授权 | `DEL-103` |
| 实施 | 未授权 | 用户确认架构方案前不修改源码/配置/数据结构 |

## 后续阶段拆分（P0）

| Roadmap | 阶段目录 | 状态 |
|---|---|---|
| P0-S1 Core 骨架 | `.project-execution/stages/2026-12-25_core-foundation/` | DESIGNING（详细设计 `DEL-104`） |
| P0-S2 事件与执行日志底座 | `.project-execution/stages/2026-12-25_execution-event-log/` | PLANNED（仅登记） |
| P0-S3 Workspace/Artifact 元数据 | `.project-execution/stages/2026-12-25_workspace-artifact/` | PLANNED（仅登记） |
