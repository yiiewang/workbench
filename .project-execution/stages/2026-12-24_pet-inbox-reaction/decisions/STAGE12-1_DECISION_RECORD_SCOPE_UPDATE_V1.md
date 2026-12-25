# STAGE12-1 Decision Record：既有未提交桌宠前端文件纳入本阶段范围

## 首屏摘要（面向人）

- **一句话结论**：用户通过原生问答授权将工作区既有未提交的桌宠聊天相关前端文件（`PetLayer.vue`、`usePetChat.ts`、`AiChat.vue` 等，以及扩展所需 `PetFeatureConsent.ts`/`FeatureFlags.ts`/`types.ts`）纳入 `stage12-1` 增量修改范围；覆盖 `DEL-047` 中“不修改既有未提交改动”的约束，其他无关未提交文件仍不触碰。
- **当前状态**：已记录；设计 V5/Discovery V5/Manifest 已统一范围表述；设计仍待独立审查与用户批准，实施未授权。
- **需要你做什么**：等待第 3 轮设计审查结果后再决定是否批准设计并授权实施。
- **关键要点**：
  1. 仅授权范围变更，不授予实施/提交/推送/部署/验收；
  2. 既有未提交改动保留为工作区基线，实现在其上增量修改，不丢弃已有改动；
  3. 其他未提交文件（如 `stage12-1` 之外无关文件）不纳入。
- **未决问题 / 风险**：设计 V5 待第 3 轮审查；`stage12-1` 实施仍待用户批准。

> 文档类型：`DECISION_RECORD`
> Deliverable ID：`DEL-079`
> Stage ID：`stage12-1` / Task ID：`TASK-001`
> Decision ID：`DEC-20261224-024`
> 日期：2026-12-24

## 决策来源

- 第 1/2 轮设计审查（`DEL-078` F-05、`DEL-080` F-05）指出：设计需要修改 `frontend/src/components/pet/PetLayer.vue`、`frontend/src/composables/usePetChat.ts`、`frontend/src/components/ai/AiChat.vue` 等既有未提交文件，与 `DEL-047` “不修改既有未提交改动”冲突。
- 用户通过原生问答选择：**授权纳入本阶段（推荐）**。

## 决策内容

| 项 | 内容 |
|---|---|
| 覆盖的旧约束 | `DEL-047`（`DEC-20261224-013`）与 Discovery/Manifest 中“既有未提交桌宠聊天改动不纳入本阶段/不修改”的表述 |
| 纳入范围 | `frontend/src/components/pet/PetLayer.vue`、`frontend/src/composables/usePetChat.ts`、`frontend/src/components/ai/AiChat.vue`、以及 `attention` 开关/焦点适配所需的 `PetFeatureConsent.ts`、`FeatureFlags.ts`、`platform/events/types.ts`、相关核心视图与既有精确键测试 |
| 实施基线 | 以当前工作区未提交内容为基线进行增量修改，不丢弃既有改动 |
| 明确不包含 | 其他无关未提交文件；实施/提交/推送/部署/验收授权仍按独立门禁 |
