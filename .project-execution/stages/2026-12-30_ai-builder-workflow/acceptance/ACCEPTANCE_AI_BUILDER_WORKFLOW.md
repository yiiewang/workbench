# AI Builder 工作流草案（P3-2c）验收记录

## 首屏摘要（面向人）

- **一句话结论**：P3-2c 经 2 轮设计审查（`DEL-296` CONDITIONAL PASS）、实施/测试与 1 轮实施审查（`DEL-300` PASS，0 阻断）后，用户验收通过并授权提交与推送。
- **当前状态**：`ACCEPTED`；基线已冻结。
- **关键要点**：交付只读工作流生成通道（仅只读工具 + llm、`allowWrite` 为空、`with.tools` 禁别名）、生成循环内/落库前/发布前三处策略执行、草案与发布适配、两条 HTTP 路由；`Build` 行为不变；无迁移（E2E schema 保持 38）、无前端/依赖。
- **已接受已知项**：`DEL-298` §4 五条（发布后工具目录漂移导致 `llm with.tools` 免审批执行、job 级 `allowWrite` 无专门回归用例、合成工具与读取范围说明、工具描述信任边界、业务开关门控与重名后置 409）；实施审查 N-01~N-10；测试报告 NOT COVERED 4 项（真实 LLM、前端、部署、job 端到端）。

> 文档类型：`ACCEPTANCE`
> Deliverable ID：`DEL-302`
> Stage：`2026-12-30_ai-builder-workflow` / Task ID：`TASK-001`
> 日期：2026-12-30
