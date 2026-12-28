# 决策记录：P0-S3（Workspace/Artifact 元数据）详细设计启动

## 首屏摘要（面向人）

- **一句话结论**：用户指示“启动 P0-S3（Workspace/Artifact 元数据）详细设计”，据此在 `2026-12-25_workspace-artifact` 编写详细设计（`L2-DOC`），不修改源码/配置/迁移。
- **当前状态**：已记录（`DEC-20261225-011`）；详细设计已提交，待独立设计审查与用户批准；实施未授权。
- **需要你做什么**：审阅详细设计并决定是否安排独立设计审查/批准实施。
- **关键要点**：依赖 P0-S1（Core）与 P0-S2（执行日志）；范围仅新增 `workspaces`/`artifacts` 两张元数据表（迁移 `000033`）、`internal/workspace` 服务与文件写/移动/删除影子索引；磁盘文件布局/用户目录可读性不变；无新 HTTP API（S3 元数据底座）。
- **未决问题 / 风险**：新增迁移需再次同步重算 E2E schema 摘要；存量文件不回溯（no backfill）；未覆盖的写路径（`run_code` 沙箱等）留待 S4 统一 fs Capability。

> 文档类型：`DECISION_RECORD`
> Deliverable ID：`DEL-135`
> Stage：`2026-12-25_workspace-artifact` / Task ID：`TASK-001`
> Decision ID：`DEC-20261225-011`
> 日期：2026-12-25
