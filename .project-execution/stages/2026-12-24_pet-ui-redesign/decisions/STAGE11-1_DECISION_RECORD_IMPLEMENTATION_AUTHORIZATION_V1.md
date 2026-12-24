# STAGE11-1 Decision Record：设计 V2 批准与实施授权

## 首屏摘要（面向人）

- **一句话结论**：用户批准桌宠 UI 重设计 V2 设计，并授权实施（含顺手处理非阻断观察项 N-03/N-05/N-06/N-07）。
- **当前状态**：设计 V2 已通过增量复核；实施、测试与报告已按授权推进，待独立实施审查与用户验收；未授权 Commit/Push/部署。
- **需要你做什么**：查看实施/测试报告与后续独立实施审查结果后决定验收；当前无需操作。
- **关键要点**：
  1. 允许修改 `frontend/src/components/pet/PetLayer.vue`、新增 Stage 11.1 UI 测试、更新 `CHANGELOG.md` 及本阶段治理产物；
  2. 不修改后端、配置、`package.json`/lockfile、遗留文档，不删除/合并/改变既有测试语义（未授予 L3）；
  3. 实施完成后必须经独立实施审查与用户验收；Commit/Push/部署需另行单独授权。
- **未决问题 / 风险**：极小视口上下均放不下气泡的 fallback、真实屏幕阅读器播报、跨浏览器/真机、测试环境可运行性等仍为已知边界/未覆盖项。

## 决策元数据

- Decision ID：`DEC-20261224-011`
- 日期：2026-12-24（平台未提供具体时刻，按日期记录）
- Stage ID：`stage11-1` / Task ID：`TASK-001`
- 决策角色：User（批准/授权）/ Maintainer（记录）
- Decision Type：设计批准 + 实施授权
- 状态：`ACTIVE`
- Deliverable ID：`DEL-041`（V1）

## 1. 背景

用户确认方向后，Maintainer 产出 `DEL-035` 设计方案 V2 与 `DEL-036` 测试计划 V2；独立设计审查 `DEL-037` 给出 `CONDITIONAL PASS`，Maintainer 原地修订后独立增量复核 `DEL-040` 给出 `PASS`（0 阻断 / 7 非阻断）。用户回复：

> 批准设计 V2 并授权实施（含顺手处理 N-03/05/06/07）

## 2. 授权范围

- **设计批准**：批准 `DEL-035` V2（桌宠 64px、气泡 13px 动态宽度最大 280px、边界收拢/顶部翻转/箭头对齐、菜单/设置/入口/焦点/动效优化；入口按钮保持原位置避让，不对齐动态 FAB）。
- **实施授权（L2-PROD / L2-TEST / L2-TEST-EXEC / L2-DOC）**：
  - 允许修改：`frontend/src/components/pet/PetLayer.vue`；
  - 允许新增：`frontend/tests/pet/stage11_1/test_stage11_1_pet_ui.py`（真实 Vite + 无头 Chrome 测试）及必要的同目录测试资产；
  - 允许更新：`CHANGELOG.md` `[Unreleased]` 条目；
  - 允许更新：`.project-execution/stages/2026-12-24_pet-ui-redesign/` 下 V3 测试计划澄清、实施/测试/审查报告与 Manifest 登记；
  - 允许执行构建/测试命令（`npm run build`、新增 UI 测试、既有桌宠回归测试子集）。
- **顺手处理非阻断项**：`N-03`（TC-002 拖拽边界测试澄清）、`N-05`（live region 隐藏样式/关键帧/`onPointerUp` 显式 `applyTransform`）、`N-06`（验收阈值与 TC-003 断言对齐）、`N-07`（视觉副本触发步骤具体化）。

明确排除：

- 后端代码、数据库/迁移、配置、`package.json`/lockfile、依赖安装、遗留 `docs/` 与 `frontend/src/pet2d/docs/`；
- 删除/合并既有测试或改变其测试意图/语义（L3 未授权）；
- 设计范围外功能、其他页面样式/token 改动；
- 用户验收、基线冻结、Git Commit、Git Push、部署。

## 3. 执行约束

- 按 `DEL-035` V2 / `DEL-036` V3 与 `DEL-040` 结论实施，保留既有交互/事件/隐私/AI/行为逻辑与测试选择器。
- 实施后必须经过独立实施审查与用户验收；发现范围外修改需求时暂停并请求授权。
- 本决策不自动构成 Commit/Push/部署授权。
