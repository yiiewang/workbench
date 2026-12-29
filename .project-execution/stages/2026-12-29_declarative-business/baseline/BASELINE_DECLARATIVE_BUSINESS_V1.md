# 声明式业务对象引擎（P3-1）基线记录（BASELINE-DECLARATIVE-BUSINESS-V1）

## 首屏摘要（面向人）

- **一句话结论**：`BASELINE-DECLARATIVE-BUSINESS-V1` 冻结 P3-1 已验收交付：四表迁移、`internal/business` 声明式引擎与 `dbBusinessStore`；E2E schema 38。
- **当前状态**：`FROZEN`；已授权 commit/push（本阶段未部署）。
- **关键要点**：设计 V4 经 4 轮审查 `DEL-259` CONDITIONAL PASS；实施审查 `DEL-264` PASS（0 阻断）；用户验收 `DEL-265`/`DEL-266`。
- **未决问题 / 风险**：线上 `:8001` 运行 `8827abd`（schema 37），部署需执行迁移 38；HTTP/UI、P3-2/P3-3 未实施。

> 文档类型：`BASELINE`
> Deliverable ID：`DEL-268`
> Stage：`2026-12-29_declarative-business` / Task ID：`TASK-001`
> 日期：2026-12-29

## 基线元数据

- Baseline ID：`BASELINE-DECLARATIVE-BUSINESS-V1`
- Project / Stage：Workbench / `2026-12-29_declarative-business`（P3-1）
- 冻结日期：2026-12-29
- 基线状态：`FROZEN`
- E2E schema：`38`（Entries 76、UpFiles 38、Bytes 38881）
- 用户验收：`DEC-20261229-018`（`DEL-265`）/ `DEL-266`
- 基线/提交/推送授权：`DEC-20261229-019`（`DEL-267`）；本阶段未部署

## 纳入基线的代码/测试/迁移快照

| 文件 | SHA-256 |
|---|---|
| `internal/db/migrations/000038_business_objects.up.sql` | `87a5e10033fb2f7a6fb1cf6ddae06953e4db6469807672ef69781c1f109a5a84` |
| `internal/db/migrations/000038_business_objects.down.sql` | `93717314e14b370734705c610614e08aa83f84d5d0a31a2892a552bb65e99b32` |
| `internal/db/business_objects.go` | `f507f9d203557e9ee336967cb6b7572b2fb8fd4ba47663906b13db468f848085` |
| `internal/db/business_objects_test.go` | `515b768615a9d7208e6f5f360f33be899d1c76b0778220726f9b8a89086cc4a8` |
| `internal/db/e2e_schema_digest.go` | `0b84e3414d1a77022b6074942dfd3c71ce3d952a7ac8933625b3feed3a07094b` |
| `internal/db/e2e_bootstrap.go` | `a5f5aacb7b002ee6ce5caf78ea5809d3924aef415ff3a2548a3e5db6d950d142` |
| `internal/db/migration_baseline_test.go` | `475917f5b0d33600fb036affa637d85f49e07ad2f0763020c239036b346a4b34` |
| `internal/business/definition.go` | `6b5e94c02dabd5881f4cc44156c31c9a117812471aca06a901d90f41609066e3` |
| `internal/business/store.go` | `fe1d6b21aff03592122c03cc6aa9990e83159415eea6e1b9871c1c71cda6fb19` |
| `internal/business/service.go` | `5c47a36a9e3d9ce04a700a29ddb11e30d99b57fb99ae6ee442ac0b2c446fea55` |
| `internal/business/definition_test.go` | `c705854d0835751b3b6a4b8bef04113b8ff2586be94ab39ec272343bd3635da9` |
| `internal/business/service_test.go` | `ba8937ccd6bf7cffb400b29cc6e6428e223e9d2217cf10853e833d872c66bfc4` |
| `internal/server/business_adapter.go` | `45555af6e41944d19f1bace9d971788aa9ba67e05a5ab099ee7eaefdd04a4aa3` |
| `internal/server/business_adapter_test.go` | `442d175e373725a69c95030aabba488cd6e20a5eb7bc5c3aadcfb92657e0a6f4` |
| `internal/server/app.go` | `9d2334c17fc4b410ac5afd4df0f07dc260cc404bb83cf952e867207acf181cfc` |
| `internal/server/server.go` | `3abac22581d8ab60c1fba438243d7ab81c08bc4f5314550271d5bb88fff59e2e` |
| `CHANGELOG.md` | `0fd328438f9366f049e52086bb8573c922f4b456f643d732d2464763afce3ed7` |

## 纳入基线的治理文档

| 文件（相对 .project-execution/stages/2026-12-29_declarative-business/） | SHA-256 |
|---|---|
| `MANIFEST.md` | `92bf1f310a0a82c7359acafb30bd55ed788db1b42d496823efd4437c6c023242` |
| `acceptance/ACCEPTANCE_DECLARATIVE_BUSINESS.md` | `afa6ffefb14f63fefadfeca34843b21e3950ba8700fadb21fc9cc85909338075` |
| `decisions/DECISION_RECORD_BUSINESS_ACCEPTANCE.md` | `595fadcb7ff86e301ba677fc3799c42c26490769887f0e565b14cdfe53a27061` |
| `decisions/DECISION_RECORD_BUSINESS_BASELINE_COMMIT.md` | `3f3858736ccdfa453fe6e918660999562c58ece1a5b262728e0fae934f927193` |
| `decisions/DECISION_RECORD_BUSINESS_DESIGN_SCOPE.md` | `e0a233fbf901013c85a0e7d60985fcebf7ccfa36552dd19f6e36bee7f40cd178` |
| `decisions/DECISION_RECORD_BUSINESS_IMPL_AUTH.md` | `2cd71a4b016c64f95b08960ac40b313e05c7c2d6aea20c6bf80cb56bdce7c138` |
| `design/DESIGN_DECLARATIVE_BUSINESS.md` | `6c8b76fcd2d86aee3ce10dc96a03e3c47146d56d38f6ba7fcd2bc6113736f600` |
| `implementation-reports/IMPLEMENTATION_REPORT_DECLARATIVE_BUSINESS.md` | `f8a11903da0c6ecf93b6dd882da1eb09050978051ae1d7ff60d745760223fb0f` |
| `review-reports/DESIGN_REVIEW_DECLARATIVE_BUSINESS.md` | `ef915cd7c9c0c30ee36fd8430d649dee351d283cf71028473fc97b5b8a85e169` |
| `review-reports/DESIGN_REVIEW_DECLARATIVE_BUSINESS_ROUND2.md` | `80b609ed5a6257036cb0adcf0c8799ef1ba3bf90714b4a4dbbd25241ae5128ae` |
| `review-reports/DESIGN_REVIEW_DECLARATIVE_BUSINESS_ROUND3.md` | `f24f061c1bfcdb5867c00ff0df7e8dfec2a45418dee6aad2a0f627b4ce83cb5c` |
| `review-reports/DESIGN_REVIEW_DECLARATIVE_BUSINESS_ROUND4.md` | `3b233cb1dfd1420a68ff5f8ed011f198f9b782340eb49c3555ea437c026e855a` |
| `review-reports/IMPLEMENTATION_REVIEW_DECLARATIVE_BUSINESS.md` | `9d33d97354fe3dfff7786634f94e6855840095b34c89f3bd898c9acc4d2470e2` |
| `review-reports/IMPLEMENTATION_REVIEW_DECLARATIVE_BUSINESS_ROUND2.md` | `79cc512c08d6943f0db49e168f20e6ae1020d5e34b9ffd9f3bdf8c940f440ce3` |
| `test-reports/TEST_REPORT_DECLARATIVE_BUSINESS.md` | `104bb6db028925cb02a5ec7f93611987220a43a7192fb9225f695d768d6c72b1` |

## 已知项

- 已接受非阻断：实施审查 N-01~N-07（见 `DEL-263`/`DEL-264`），测试缺陷 TD-001~TD-003（见 `DEL-262`）；
- 后续：HTTP/UI 生命周期入口、P3-2 AI Builder、P3-3 外部 Runtime Adapter；
- 冻结后不原地改写纳入产物；后续变更形成新基线。
