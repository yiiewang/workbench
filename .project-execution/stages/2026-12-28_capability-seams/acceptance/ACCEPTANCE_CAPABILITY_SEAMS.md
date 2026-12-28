# Capability 首批 seam（P1-S4）验收记录

## 首屏摘要（面向人）

- **一句话结论**：P1-S4 经 2 轮设计审查（`DEL-151` CONDITIONAL PASS）、实施/测试与独立实施审查（`DEL-155` CONDITIONAL PASS，0 阻断）后，用户验收通过并授权提交。
- **当前状态**：`ACCEPTED`（已授权提交/基线）。
- **关键要点**：交付含 `internal/capability`、server 默认 Providers（fs/llm/mcp/notify/store）、调用点迁移、`capabilities.*` 配置与 `pathfs`/`fsx` nil guard；无新迁移/路由/前端/依赖；`CHANGELOG.md` 已更新；测试/构建/vet/烟测通过。
- **已知非阻断**：实施审查 N 项（`localFSProvider` nil Server 防御、`sendEmailFor` 检查顺序、`execSearchFiles` scope 仍调 `userRoot`、`Resolved`/文档一致性、T2~T7 断言补强）；既有 `AllTests` race helper 问题。
