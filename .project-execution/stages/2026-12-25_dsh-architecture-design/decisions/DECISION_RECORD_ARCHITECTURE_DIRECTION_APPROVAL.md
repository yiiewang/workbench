# 决策记录：目标架构方向认可与待提交变更 commit/push 授权

## 首屏摘要（面向人）

- **一句话结论**：用户认可 `DEL-102` 目标架构路线（自建轻量 Go Core + 单二进制 + Adapter 兼容 DSH/其他 Runtime），并一并授权提交/推送待提交变更（桌宠聊天气泡定位修复 + 本阶段架构研究/设计文档）。
- **当前状态**：已记录（`DEC-20261225-002`），按授权执行 commit/push。
- **需要你做什么**：若同意进入实施，请指定先做 P0 详细设计还是直接拆分 P0 实施阶段并授权。
- **关键要点**：
  1. 认可范围：目标架构六层划分、首批 Capability Seam、P0~P3 演进顺序、Adapter 路线；**未授权任何 P0~P3 实施/迁移/依赖变更**；
  2. 本次 commit/push 范围：`frontend/src/components/pet/PetLayer.vue` 气泡定位修复、`CHANGELOG.md`、`STAGES.md` 与本阶段治理文档；
  3. 不含部署（本轮无运行时代码构建需求；本机服务已运行含气泡修复的 dirty 构建）。
- **未决问题 / 风险**：P0 范围第 2 问（是否就定为 Core + events/execution_events + workspaces/artifacts）与第 3 问（是否先补 P0 详细设计）尚未明确回答，留待后续确认。

> 文档类型：`DECISION_RECORD`
> Deliverable ID：`DEL-103`
> Stage：`2026-12-25_dsh-architecture-design` / Task ID：`TASK-001`
> Decision ID：`DEC-20261225-002`
> 日期：2026-12-25
