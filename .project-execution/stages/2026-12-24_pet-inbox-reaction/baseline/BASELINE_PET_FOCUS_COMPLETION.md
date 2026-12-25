# STAGE12-1 基线记录 V2：动态焦点适配器补齐轮（BASELINE-STAGE12-1-V2）

## 首屏摘要（面向人）

- **一句话结论**：`BASELINE-STAGE12-1-V2` 冻结“补齐轮”交付：文件/AI Chat/AiJobs 动态焦点适配器、KeepAlive 焦点生命周期修复、`pet_attention_test.go` HTTP 与 stub 测试；在 `BASELINE-STAGE12-1-V1`（commit `508c2c5`）基础上追加。
- **当前状态**：`FROZEN`；尚未 commit/push/deploy（按本基线随后的授权执行）。
- **需要你做什么**：若需回滚本补齐轮，按 V1 基线恢复或 revert 对应提交。
- **关键要点**：
  1. 补齐用户验收时已接受的“文件/AI Chat/AiJobs 动态焦点适配器未接入”；
  2. 独立实施审查 2 轮：`DEL-095` FAIL（B-01/B-02/B-03）→ `DEL-096` 关闭 B-02/B-03、B-01 残余 B-04 → B-04 路由路径守卫修复由 Maintainer 自查（规则上限 2 轮评审，未做第 3 轮独立审查）；
  3. 回归：后端全量相关测试、`go build`、`npm run build` 通过；真实浏览器手工验证未执行。

> 文档类型：`BASELINE`
> Deliverable ID：`DEL-098`
> Stage ID：`stage12-1`（目录 `2026-12-24_pet-inbox-reaction`）/ Task ID：`TASK-001`
> 日期：2026-12-24

## 基线元数据

- Baseline ID：`BASELINE-STAGE12-1-V2`
- 前置基线：`BASELINE-STAGE12-1-V1`（`DEL-093`，commit `508c2c5`）
- 冻结日期：2026-12-24（平台提供日期，具体时刻 `UNKNOWN`）
- 基线状态：`FROZEN`
- 基线/提交/推送/部署授权：`DEC-20261224-028`（`DEL-097`）
- 实施/测试/审查：`DEL-085` V2、`DEL-086` V2、`DEL-095`、`DEL-096`

## 纳入基线的产物

| Deliverable ID | Version | Relative Path（相对 .project-execution/stages/2026-12-24_pet-inbox-reaction/） | SHA-256 |
|---|---|---|---|
| DEL-085 | V2 | `implementation-reports/STAGE12-1_IMPLEMENTATION_REPORT_V1.md` | `5aca8456858badcf15172d0e5a33ae0d6d1a453fa3ca5275f306de502734386f` |
| DEL-086 | V2 | `test-reports/STAGE12-1_TEST_REPORT_V1.md` | `fd3b843de7a718a0f06cabaabf6d99fce49bf947d8c456b4c48da943f1d5c6b7` |
| DEL-095 | V1 | `review-reports/IMPLEMENTATION_REVIEW_PET_FOCUS_ADAPTERS.md` | `75f083c55407b8602909c17e21ab0bd96025299a9d9529e584fd87246333cbb2` |
| DEL-096 | V1 | `review-reports/IMPLEMENTATION_REVIEW_PET_FOCUS_ADAPTERS_REMEDIATION.md` | `bd3ebdf9718322863139f8d9764be8b9a0a5644e14f5cd392aa8a9da7b98bf67` |

## 纳入基线的代码/配置/前端快照（提交前计算）

| 文件 | SHA-256 |
|---|---|
| `frontend/src/composables/usePetFocus.ts` | `95daeb96a0229b5f5fb36d89a07f2d9216805c30e0b536dba2797e5ea64647a6` |
| `frontend/src/components/pet/PetLayer.vue` | `1e0d36a98c38ffdcc36ce24d99cb827dd240881a1e3edc97615c640221e538fe` |
| `frontend/src/components/ai/AiChat.vue` | `bd5a8e4c60c2e8baa9039e3a8aabac2e8c3638986bdaa11c2aba7860f9615dfd` |
| `frontend/src/views/RunView.vue` | `29a358cbede8ec9fd90d7652a4ecb6689b689ac562b5fc090b6b8e31c5ecffa5` |
| `frontend/src/views/TodoView.vue` | `07c6779851ed015839552eb94729489e514ff1c909a1a993fa68c484c4c54598` |
| `frontend/src/views/AiJobsView.vue` | `88e1c9ffa82db2b52ae9128c744419aa511d41bcae546cd4aaa079f52940b4b9` |
| `internal/server/pet_attention_test.go` | `02ee1eb7f91d8bb955ef8e1476889c790f2fdbaeb3d3e608ddf876c2dffd0a76` |
| `CHANGELOG.md` | `9f2a5613619e0623cb48ee4f77251de8197b96582ce4f4c2771db31ecf11ce9e` |

## 已知项与残余风险

- B-04（失活 watcher 在 `onDeactivated` post-flush 前触发）已通过路由路径同步校验修复，仅由 Maintainer 自查，无独立审查记录。
- 真实浏览器手工验证（主动关注开关/焦点上报与切换/敏感页不采集/气泡建议）仍未执行。
- 仍保留的非阻断：AiChat 面板关闭后不恢复底层视图焦点（N-02）；`usePetFocus` 与后端 `objectId` 校验口径差异（N-03）；身份/组织切换未重置焦点与 `aiJobsPreviewId`（N-04）；`max_recent` 无独立单测；`pet` 模式复合工具清零 grant 边界未测。
- 冻结后不得原地改写纳入产物；重要变更形成新基线。
