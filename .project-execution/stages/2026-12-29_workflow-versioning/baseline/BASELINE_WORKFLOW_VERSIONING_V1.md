# P2-1 工作流版本化底座基线记录（BASELINE-WORKFLOW-VERSIONING-V1）

## 首屏摘要（面向人）

- **一句话结论**：`BASELINE-WORKFLOW-VERSIONING-V1` 冻结 P2-1 已验收交付：三表迁移、`internal/workflow`、SQLite Store、`jobs.target_json` 版本引用兼容；E2E schema 35。
- **当前状态**：`FROZEN`；已授权 commit/push（本阶段未部署）。
- **关键要点**：设计 V3 经 3 轮审查 `DEL-214` CONDITIONAL PASS；实施审查 `DEL-219` PASS（0 阻断）；用户验收 `DEL-220`/`DEL-221`。
- **未决问题 / 风险**：线上 `:8001` 运行 `42fd120`（schema 33），部署本阶段需执行迁移 34/35；HTTP/UI 与 P2-2/P2-3 未实施。

> 文档类型：`BASELINE`
> Deliverable ID：`DEL-223`
> Stage：`2026-12-29_workflow-versioning` / Task ID：`TASK-001`
> 日期：2026-12-29

## 基线元数据

- Baseline ID：`BASELINE-WORKFLOW-VERSIONING-V1`
- Project / Stage：Workbench / `2026-12-29_workflow-versioning`（P2-1）
- 冻结日期：2026-12-29
- 基线状态：`FROZEN`
- E2E schema：`35`（Entries 70、UpFiles 35、Bytes 34195）
- 用户验收：`DEC-20261229-006`（`DEL-220`）/ `DEL-221`
- 基线/提交/推送授权：`DEC-20261229-007`（`DEL-222`）；本阶段未部署

## 纳入基线的代码/测试/迁移快照

| 文件 | SHA-256 |
|---|---|
| `internal/db/migrations/000034_workflow_versioning.up.sql` | `c86755d06e6b7132b7883805e9cce70430a3ae50b33142fce59481fd967e1774` |
| `internal/db/migrations/000034_workflow_versioning.down.sql` | `a836f15bc5b061e1d9cda0fabb286931ee352dd073e5263bbdb28e20de5b2f99` |
| `internal/db/migrations/000035_domain_events.up.sql` | `0fc73c9025a4581285ae5214ab4f8c9745a842966fd468a036170d4c6b0683f5` |
| `internal/db/migrations/000035_domain_events.down.sql` | `e188f6ca4753d599f79e3b54ed283a2d0cee13050de3d71b3b2c9dcf909e7b9a` |
| `internal/workflow/workflow.go` | `e59bcf88f3516d8280f14957b9ba52e5fe1e1bf3b5809d0015a6dee6d7142f02` |
| `internal/workflow/service.go` | `f4eab46989fb929559b01c194ada300cc2ed683a0fbeef1dcc9bb8bda344a8f5` |
| `internal/workflow/service_test.go` | `458930011ac18cc790eda49db97c8415045b666f29e5a4e64fe122a04d509e04` |
| `internal/db/workflow_versioning.go` | `29176f15ac3f7495931bb848ca92a1bab06bbf961aee1f9163571aba5bdcadb9` |
| `internal/db/workflow_versioning_test.go` | `c8bdb0c6fbafe4cd5d447b9dbbad95906eaec503974904fb3a91e8412fe1659f` |
| `internal/db/e2e_schema_digest.go` | `ea523e0751ac01a457b3b20f73893516096fc81f70b37c950293eb161f5c551f` |
| `internal/db/e2e_bootstrap.go` | `39fff124de2a16dc0378b2204e7fa3028403ca351c123c87e42484f4cad8ed0c` |
| `internal/db/migration_baseline_test.go` | `e1f6dde767ca08ec14200d193c86dc4592dcdc977b3e4bed8317b2ce08b76e1b` |
| `internal/server/workflow_adapter.go` | `871b587cd268cdf361b0e03e1fcfa8f5965d845f6b23ece564e67d6972647474` |
| `internal/server/workflow_adapter_test.go` | `82be2086f2747362b68eb70590ef591d564f314f560e1bec05424228e9e97b0c` |
| `internal/server/aijob_target.go` | `5d9199a5a42e2805a713b2328b7a09217e95a1a1efbb53e8d7a3f15775b7dd98` |
| `internal/server/app.go` | `82aba624c455d9ac145ea76321462b26c701cbefd8e5dfcbc50ec0f7cd18e557` |
| `internal/server/server.go` | `136750d5e171821b0dc403efa8c77908ee1512509bbda10b595e017d2ca4b5b9` |
| `CHANGELOG.md` | `63cea403778f85cc489eba404162082454f3ffc19b877044e659337e725549ad` |

## 纳入基线的治理文档

| 文件（相对 .project-execution/stages/2026-12-29_workflow-versioning/） | SHA-256 |
|---|---|
| `MANIFEST.md` | `681010361db0dbcd2d0b262ac460139ea058d62c7cf0271164d9ed4a1f17bc5e` |
| `acceptance/ACCEPTANCE_WORKFLOW_VERSIONING.md` | `3d5877ebacd1bd1a3dc12e1eba319d6eb52d37688ab11d0725b4e2a3dea41909` |
| `decisions/DECISION_RECORD_WORKFLOW_VERSIONING_ACCEPTANCE.md` | `daaa431eb6eeb804f9eb8cc17fe4be360506999240bea2ddbf9498f61eb8fcb6` |
| `decisions/DECISION_RECORD_WORKFLOW_VERSIONING_BASELINE_COMMIT.md` | `4af97eb89ee42990ef749614e9fb9a68797bca00999b4c947f54876e42f63d17` |
| `decisions/DECISION_RECORD_WORKFLOW_VERSIONING_DESIGN_SCOPE.md` | `6fa30f71e47d04fd3d12982d2e31692a146cb30f79a3861277d9ea7d0ab39436` |
| `decisions/DECISION_RECORD_WORKFLOW_VERSIONING_IMPL_AUTH.md` | `8fff48bae597e3a59554c36497edb07ce04a969b39aae84f3587eb3677240c7e` |
| `design/DESIGN_WORKFLOW_VERSIONING.md` | `0c93e253f1c9a59b6609cf7368d391d14d15209f5e8571529dd452d609d6e19b` |
| `implementation-reports/IMPLEMENTATION_REPORT_WORKFLOW_VERSIONING.md` | `ab97036d1eb0057c1f72cca1d83928cfa6910a0483818f3607673ee78889e3ac` |
| `review-reports/DESIGN_REVIEW_WORKFLOW_VERSIONING.md` | `fd9b8679e84fbdec021c8e9e38936141ecccfb14eb831fd8272b4e2ecd4baff2` |
| `review-reports/DESIGN_REVIEW_WORKFLOW_VERSIONING_ROUND2.md` | `0168ed503b3ba4cf39482526223f9e953e60b1752031d2a41b0d009b32d33696` |
| `review-reports/DESIGN_REVIEW_WORKFLOW_VERSIONING_ROUND3.md` | `9ea58d82c4c3b03b4def7a5e31debe70ca795492d3732afe60e3d17ca4fa35b7` |
| `review-reports/IMPLEMENTATION_REVIEW_WORKFLOW_VERSIONING.md` | `98929f8b051c4c7963e496ace79834fdb1f1eb2a1ec21b21efb00a9a35ec5cf7` |
| `review-reports/IMPLEMENTATION_REVIEW_WORKFLOW_VERSIONING_ROUND2.md` | `078cc6f460d7f292cd4a90458e896d6b5552d3b77f5fa6690121ac9d657aa2ab` |
| `test-reports/TEST_REPORT_WORKFLOW_VERSIONING.md` | `50f5bb39dc76acafc306d513a2e2df4d4e42793718747f830a35a35f7ffd8b81` |

## 已知项

- 已接受非阻断：实施审查 N-01~N-10（见 `DEL-218`/`DEL-219`），测试缺陷 TD-001~TD-003（见 `DEL-217`）；
- 后续：HTTP/UI 入口、P2-2 Profile/模式识别、P2-3 插件；
- 冻结后不原地改写纳入产物；后续变更形成新基线。
