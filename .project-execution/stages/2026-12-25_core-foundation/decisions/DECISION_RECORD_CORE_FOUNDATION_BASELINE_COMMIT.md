# 决策记录：Core 骨架（P0-S1）基线冻结、Commit 与 Push 授权

## 首屏摘要（面向人）

- **一句话结论**：用户选择“授权冻结基线并 commit/push”，据此冻结 `BASELINE-CORE-FOUNDATION-V1` 并提交/推送 P0-S1 代码、测试、CHANGELOG 与治理文档至 `origin/main`。
- **当前状态**：执行中/已完成（`DEC-20261225-006`）。
- **需要你做什么**：如需部署或启动 P0-S2 请另行告知。
- **关键要点**：不含部署、打 tag、GitHub Release；Commit 英文消息；不 amend。
- **未决问题 / 风险**：线上 `:8001` 仍运行旧版本（S1 为行为等价的内部重构，无部署授权）；非阻断项 I-02~I-06 已接受记录。

> 文档类型：`DECISION_RECORD`
> Deliverable ID：`DEL-117`
> Stage：`2026-12-25_core-foundation` / Task ID：`TASK-001`
> Decision ID：`DEC-20261225-006`
> 日期：2026-12-25
