# AI Builder HTTP 入口（P3-2b）验收记录

## 首屏摘要（面向人）

- **一句话结论**：P3-2b 经 3 轮设计审查（`DEL-284` PASS）、实施/测试与 1 轮实施审查（`DEL-288` PASS，0 阻断）后，用户验收通过。
- **当前状态**：`ACCEPTED`；基线已冻结；commit/push 未授权。
- **关键要点**：交付两条鉴权路由（生成草案 / 显式发布）、用户级限流、90s 生成超时、固定错误映射与 4 个新错误码；无迁移（E2E schema 保持 38）、无前端/依赖。
- **已接受已知项**：实施审查 N-01~N-07（文案差异、500 日志不附路径、模拟切片 `omitempty`、注释计数口径、部分分支测试缺口、限流 map 增长与 `petThinkRateLimiter` 同构、`.git/sequencer` 残留）；`sampleJson` 受 32KiB 请求体上限约束；新建重名在 LLM 后才 409 且消耗额度；测试报告 NOT COVERED 3 项（真实 LLM、前端、部署）。

> 文档类型：`ACCEPTANCE`
> Deliverable ID：`DEL-290`
> Stage：`2026-12-30_ai-builder-http` / Task ID：`TASK-001`
> 日期：2026-12-30
