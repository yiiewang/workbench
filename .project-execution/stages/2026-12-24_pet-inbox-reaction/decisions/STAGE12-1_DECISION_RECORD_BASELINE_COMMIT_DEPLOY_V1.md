# STAGE12-1 Decision Record：基线更新、Commit、Push 与重新构建部署授权

## 首屏摘要（面向人）

- **一句话结论**：用户指令“授权更新基线、commit、push 重新构建部署”，授权为 `stage12-1` 创建基线 `BASELINE-STAGE12-1-V1`、提交当前阶段改动（含 `DEL-079` 纳入的既有桌宠前端改动）、推送 `origin/main`，并用最新前端+Go 重新构建并重启本机 `:8001` 服务。
- **当前状态**：已记录，执行中。
- **关键要点**：不含打 tag/GitHub Release/五平台打包/跨主机部署；Commit 英文消息；不 amend。
- **未决问题 / 风险**：部署后服务由新后台进程运行；验收已接受的剩余非阻断范围保持不变。

> 文档类型：`DECISION_RECORD`
> Deliverable ID：`DEL-092`
> Stage ID：`stage12-1` / Task ID：`TASK-001`
> Decision ID：`DEC-20261224-027`
> 日期：2026-12-24
