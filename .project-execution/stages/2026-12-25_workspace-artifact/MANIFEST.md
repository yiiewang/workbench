# Deliverable Manifest — 2026-12-25 Workspace/Artifact 元数据（P0-S3，已登记/待设计）

## 阶段概览（面向人）

- **本阶段目标**：新增 `workspaces` / `artifacts` 元数据表及文件↔执行/任务关联；磁盘文件系统与用户目录可读性不变；删除 Workspace 不删文件。
- **当前进度**：**仅登记（PLANNED）**，详细设计未编写；依赖 S1、可与 S2 并行启动但需先完成各自详细设计与授权。
- **用户需要做什么**：当前无需操作；S1/S2 推进后再决定启动顺序。
- **未决问题 / 风险**：现有磁盘目录（org/user）与 Workspace 映射策略、同名/移动/删除一致性、Artifact 版本与 hash 计算成本。

## Manifest 元数据

- Project：Workbench
- Stage：`2026-12-25_workspace-artifact`（目录名即唯一阶段标识；对应架构 Roadmap P0-S3）
- Manifest Version：V1
- Maintainer：AI Maintainer（单实例会话）
- Created At：2026-12-25 / Updated At：2026-12-25
- 依赖：`2026-12-25_core-foundation`（S1，待验收）；与 S2 无强依赖
- 上游设计：`DEL-102` Part 4.8、Part 5 数据模型（`workspaces`/`artifacts`）

## 交付物清单

（待详细设计阶段登记；当前无产出）

## 阶段门禁记录

| 门禁 | 状态 | 证据 / 说明 |
|---|---|---|
| 登记 | 已登记 | 本 Manifest + `STAGES.md` |
| 详细设计 | 未开始 | 待授权 |
| 设计审查/批准/实施 | 未开始 / 未授权 | — |
