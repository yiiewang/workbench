# STAGE12-1 BASELINE：桌宠主动感知、记忆与融合反应基线记录

## 首屏摘要（面向人）

- **一句话结论**：`BASELINE-STAGE12-1-V1` 冻结 `stage12-1` 已验收交付（设计 V7、实施/测试、3 轮实施审查 CONDITIONAL PASS、用户验收 `DEL-090`）。
- **当前状态**：`FROZEN`；未打 tag/Release/跨主机部署。
- **需要你做什么**：如需 Release/打包/跨主机部署另行授权。
- **关键要点**：纳入 `DEL-047`~`DEL-091` 当前版本与 12-1 代码/前端/配置快照；已接受剩余非阻断范围见验收记录与测试报告；N-13（无用户侧记忆管理/删除入口）已确认。

> 文档类型：`BASELINE`
> Deliverable ID：`DEL-093`
> Stage ID：`stage12-1` / Task ID：`TASK-001`
> 日期：2026-12-24

## 基线元数据

- Baseline ID：`BASELINE-STAGE12-1-V1`
- Project / Stage：Workbench / `stage12-1`
- 冻结日期：2026-12-24（平台提供日期，具体时刻 `UNKNOWN`）
- 基线状态：`FROZEN`
- 用户批准/实施授权：`DEC-20261224-025`（`DEL-084`）；范围授权：`DEC-20261224-024`（`DEL-079`）
- 用户验收：`DEC-20261224-026`（`DEL-090`）/ `DEL-091`
- 基线/提交/推送/部署授权：`DEC-20261224-027`（`DEL-092`）
- 阶段基线记录：`.project-execution/stages/2026-12-24_pet-inbox-reaction/baseline/STAGE12-1_BASELINE_V1.md`

## 纳入基线的治理交付物

| Deliverable ID | Version | Relative Path（相对 .project-execution/stages/2026-12-24_pet-inbox-reaction/） | SHA-256 |
|---|---|---|---|
| DEL-047 | V1 | `decisions/STAGE12-1_DECISION_RECORD_PET_INBOX_REACTION_SCOPE.md` | `39b3d6407844b44f01b01ad0130f1951e2914bf9e360f921b96c6e0a5db3cfb2` |
| DEL-048 | V5 | `discovery/STAGE12-1_DISCOVERY_PET_INBOX_REACTION.md` | `2eac423f88c2d01c40acf02af1567ee70c3edb771cec87ea69b523b495551ffd` |
| DEL-049 | V7 | `design/STAGE12-1_DESIGN_PET_INBOX_REACTION.md` | `4ef0926d5975dbc56c82aff3b1e7c34120e69e39dc9a699dbab8cd42d62b4dd9` |
| DEL-050 | V7 | `test-plans/STAGE12-1_TEST_PLAN_PET_INBOX_REACTION.md` | `4bfb2f01bf86bd29b3bd4ee6897a3cc4c6a99b9148548e095434d73a788ecbab` |
| DEL-051 | V1 | `decisions/STAGE12-1_DECISION_RECORD_PET_INBOX_REACTION_SCOPE_EXPANSION.md` | `b53bf16f50c15ed73772dcf97f3ce81ebb0eee9194a857abc2fb536577b2c7a1` |
| DEL-078 | V1 | `review-reports/STAGE12-1_DESIGN_REVIEW_PET_INBOX_REACTION_V3.md` | `4606ff83c1fe1730f338ce8dc73cf2b470703b7e30c062efd54e8b1d40032e2c` |
| DEL-079 | V1 | `decisions/STAGE12-1_DECISION_RECORD_SCOPE_UPDATE_V1.md` | `cdf333a47463649607a3f71524a4c7fcbe15621c71661ef74109b3f6c4f4fb63` |
| DEL-080 | V1 | `review-reports/STAGE12-1_DESIGN_REVIEW_PET_INBOX_REACTION_V4.md` | `8b49b6da2d88b2e7283abeae88e110925553d434dc6806443cfaed9971b2ed09` |
| DEL-081 | V1 | `review-reports/STAGE12-1_DESIGN_REVIEW_PET_INBOX_REACTION_V5.md` | `383bad2bf4c5ec18d786a72cf83f69a3b8c8cff3de8e46466c8a63845de38334` |
| DEL-082 | V1 | `review-reports/STAGE12-1_DESIGN_REVIEW_PET_INBOX_REACTION_V6.md` | `980b6b1db2dc62d746c3ae8c19e0342799d2412b36c3fe6125f8faaf02f8654e` |
| DEL-083 | V1 | `review-reports/STAGE12-1_DESIGN_REVIEW_PET_INBOX_REACTION_V7.md` | `b7358525d6e989b6727a99afbb55af804b95242e7ee340e78c10d920ebf89920` |
| DEL-084 | V1 | `decisions/STAGE12-1_DECISION_RECORD_APPROVAL_AUTH_V1.md` | `d3e34d0bfed3de7632c3d53afbd8897cddd1cd7eb9d1e75d669fbec5c155683f` |
| DEL-085 | V1 | `implementation-reports/STAGE12-1_IMPLEMENTATION_REPORT_V1.md` | `e003888cdeb2e792efd0292f60550d3cc8b2c4005d99adde79dfd595de5e4e85` |
| DEL-086 | V1 | `test-reports/STAGE12-1_TEST_REPORT_V1.md` | `bf7ce9be65b9b4c2c52341093304aff77947ad12d076edcdf82b45462f62d809` |
| DEL-087 | V1 | `review-reports/STAGE12-1_IMPLEMENTATION_REVIEW_V1.md` | `59ff938598954bc9cdecfcca9f907e2bb1d64d2cbc82161fe3036207a88c1075` |
| DEL-088 | V1 | `review-reports/STAGE12-1_IMPLEMENTATION_REVIEW_REMEDIATION_V1.md` | `d7d3153d6f9efad407ff41fa558bdfbaddd6b779f21359d1d7c8ae5b1cfb8e85` |
| DEL-089 | V1 | `review-reports/STAGE12-1_IMPLEMENTATION_REVIEW_REMEDIATION_V2.md` | `f9e47ec445a8d40479e8cd6d82e63129b35019c0b99be9cc60e53ec2187ae4e1` |
| DEL-090 | V1 | `decisions/STAGE12-1_DECISION_RECORD_ACCEPTANCE_V1.md` | `51d5f32d6fcef1969ea703b866985009fc44afb988d3189c0f0d8a442124fa99` |
| DEL-091 | V1 | `acceptance/STAGE12-1_ACCEPTANCE_V1.md` | `1e2126bf0fe90b2d110fd2ff2fb7f32f5f30660fae4c526158c8337f3c690127` |

## 纳入基线的代码/配置/前端快照（当前工作区内容，提交前计算）

| 文件 | SHA-256 |
|---|---|
| `internal/config/pet.go` | `dfb1efd9d7ed971934b832b7bb2ea1c1e76a5a209b4638f7aeb4d990886f0a79` |
| `internal/config/config.go` | `0dfc0e9249e4e3b0fdb526c6e2cc94d3de1941aad14fa27647980b81db2278ca` |
| `config.yaml` | `2805d90987969cc1250f204c779647b9106f86ce4c87f6ecaf2c7716bf70d8cb` |
| `internal/db/memories.go` | `ba5ee0b48d7024bc73984a4d51afc7075c2bddbb4455b07526b9a12518a92742` |
| `internal/server/server.go` | `1aca6e3bb7696ef1e441f00d2e789d8a1fa83c290b5392eacfecbe3c244cd5d1` |
| `internal/server/pet_attention.go` | `68565ff07f7fdcf8b5937107d93fcec5bfa69b9abbe550f660f38028fccc8dd7` |
| `internal/server/pet_reactor.go` | `d63d60e435c87d77f580901c8a5fea02d99dfa22ab7a5b107565f9da02874ced` |
| `internal/server/pet_memory.go` | `9cdd0e800e433dd5fef810c970661961403733b97ae4552cd61c5eeb0b567df2` |
| `internal/server/tool_registry.go` | `fe3e6aca62724329ec2a939da09a8795d664eb454ec89fd47d77ee8f4df7b83a` |
| `internal/server/ai.go` | `cb94348f0bf72625c5f6b28c01dc4f714383ada99066163849f75bbdfc96e9f7` |
| `internal/server/aichat.go` | `49b34e2c1d01b8e2e7b29ef2b7eb0bc3c0c777d9093bb9a3a30e87a0f394247c` |
| `internal/server/aimemory.go` | `b1a288136c99c2b0b951369e0f992dac4b19bcdbf9d6cf6a23f93414e16aa220` |
| `internal/server/aimemory_extract.go` | `e87522ea248b487fc98523d6295fec4986ef15c8798f63ef967d4b22582be06a` |
| `internal/server/routes.go` | `8cabfd7823b36ff8cccdd04b6620e46630f0e10d68ce2c74cf6eeeddc633b384` |
| `internal/server/audit.go` | `e91d633a0e2205241ab9d7164d68bbf46ce63b6b5d680608e9e9fc2a8ea8bc13` |
| `internal/server/aijob_trigger.go` | `60c1f99b17f6f18c4c0fca11fa9deb6141275a89f21faa8f8f1d2e1889a6b3db` |
| `internal/server/aitools.go` | `8b60dccf61032b07b14adcfcb973f12166588f76d22351b79cc4aba097c8c071` |
| `CHANGELOG.md` | `cafb4fdcd16c027107075298af4012d4f41bbd402a2fe3098fbd02bf68a7877b` |
| `frontend/src/living-pet/attention/AttentionObserver.ts` | `209c005f22999c5491c432322b2487ea08c72692c4c776b8881205d2b760b3ef` |
| `frontend/src/composables/usePetFocus.ts` | `bea4d6cbc6b7c3d39f9613fb4cdcc81698ebd4700d6cbfdaf7527e38ea84cc23` |
| `frontend/src/api/pet.ts` | `06ccefbfd496f4d37599c4f2ae18be87ad5b06ba97a3aabfc2833033f4915538` |
| `frontend/src/api/ai.ts` | `e50b09183cffe69889c0968a62f35442ead4312acb5b27e2199f7b117ba43258` |
| `frontend/src/composables/usePetChat.ts` | `9660320e706132e329c086589253c7b70cf7bcbf932a0b2d5960c14809fc9c57` |
| `frontend/src/components/pet/PetLayer.vue` | `17040f46d139800fcc32f9804b12fa68abb4ea1cf0af9343af74cdb61bc9b67a` |
| `frontend/src/living-pet/runtime/FeatureFlags.ts` | `c8e162e045f2f38e017dedae5fbbf182228749e58d654e174dc061263b86ce07` |
| `frontend/src/living-pet/runtime/PetFeatureConsent.ts` | `88d9f4b29bf311095e30bc201a7fb76c98e39fdfc780c06af6496f27a08d10ac` |
| `frontend/src/platform/events/types.ts` | `f582ba05fc8ca766a1bb9cc3643d9f52022617eebf0d2a78b61ef080db5de87b` |
| `frontend/src/views/RunView.vue` | `34e2cf7e29a20359d2667b40b47ebb18eae82293b2d8fe866d860ea760de1235` |
| `frontend/src/views/TodoView.vue` | `5dd74be93a249a71b3e49d86b48b4b027c724cf31edeb50819d3a810dccdcff4` |

## 已知项与规则

- 已接受剩余非阻断范围：文件/AI Chat/AiJobs 动态焦点适配器未接入（模块 fallback 仍上报）；HTTP/SSE stub/浏览器手工测试未全覆盖；`max_recent` 无独立单测；`pet` 模式复合工具清零 grant 边界未测；N-04/N-05/N-06 少量残留；旧前端核心测试 STAGE7_3/STAGE8_2 存在与本阶段无关的既有 behaviorPolicy/几何基线失败。
- 冻结后不得原地改写纳入产物；重要变更形成新基线。
- 本基线不构成 Release/打包/跨主机部署授权。
