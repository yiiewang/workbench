# Core 骨架（P0-S1）基线记录（BASELINE-CORE-FOUNDATION-V1）

## 首屏摘要（面向人）

- **一句话结论**：`BASELINE-CORE-FOUNDATION-V1` 冻结 P0-S1 Core 骨架已验收交付：`internal/core`、server `NewFromApp` 适配、`cmd/workbench`（`main.go`/`run.go`）重构、测试与治理文档。
- **当前状态**：`FROZEN`；已授权 commit/push（未部署、未打 tag）。
- **需要你做什么**：如需部署或进入 P0-S2 另行告知。
- **关键要点**：设计经 4 轮独立审查 `DEL-109` PASS；实施/测试 `DEL-111`/`DEL-112`；实施审查 2 轮 `DEL-113` FAIL → `DEL-114` PASS（0 阻断）；用户验收 `DEL-115`/`DEL-116`。
- **未决问题 / 风险**：非阻断项 I-02~I-06 已记录接受；未执行外部 E2E harness 全链路/浏览器验证；线上服务未重新构建部署。

> 文档类型：`BASELINE`
> Deliverable ID：`DEL-118`
> Stage：`2026-12-25_core-foundation` / Task ID：`TASK-001`
> 日期：2026-12-25

## 基线元数据

- Baseline ID：`BASELINE-CORE-FOUNDATION-V1`
- Project / Stage：Workbench / `2026-12-25_core-foundation`（P0-S1）
- 冻结日期：2026-12-25
- 基线状态：`FROZEN`
- 设计批准/实施授权：`DEC-20261225-003`（`DEL-105`）、`DEC-20261225-004`（`DEL-110`）
- 用户验收：`DEC-20261225-005`（`DEL-115`）/ `DEL-116`
- 基线/提交/推送授权：`DEC-20261225-006`（`DEL-117`）；未部署

## 纳入基线的代码/测试/配置快照（提交前计算）

| 文件 | SHA-256 |
|---|---|
| `internal/core/app.go` | `b23a58d15e89c5da7814bf03f98578cabddbc2bc6c33d490a8d74fad55db4fce` |
| `internal/core/module.go` | `26c1e3d066470964e9ac6c752552b2c60d6bbe41a7e52a25d40c458e1b36d36e` |
| `internal/core/config.go` | `d66201c23673021b8adb4755f9d49caa8193169c764da7d51cbf5871ed0b377a` |
| `internal/core/app_test.go` | `bf4dcbfbd4531cb37b48fcdf94eddce5b91bd6ce9c54c9a7d758c59b6c028214` |
| `internal/core/module_test.go` | `79a3a914769133fe15afe3abe23d1002047f45822a55c8468f5aa48d7e2a7676` |
| `internal/core/config_test.go` | `bed2040a3fd0cba4ebe589cdb4e993135af4208a21acf161a66b940c347d5ae8` |
| `internal/server/app.go` | `a69f534ddd09a8c515198a10a1f91b0fe25b91514a07701de91ab933e2b31a4f` |
| `internal/server/app_test.go` | `9b49e11d52a8ad773eb470b47a620e211a7f86a77e804e11f79ba068226e12e1` |
| `internal/server/server.go` | `c2e041f9c8ec4372052c89bc8e416a445f4a51967f0f2bca91bd2265b15ba463` |
| `cmd/workbench/main.go` | `c3851dbabd6f7c33762580a16e9b645f6dfd70583aba651fdb62b4c260cc26ed` |
| `cmd/workbench/run.go` | `8b85f9daa7c36adc2275939b3a7709cb7d7819a9fe695e831de9049f07f68d47` |
| `cmd/workbench/run_test.go` | `601fee0fd02a6af1c808a9dd0c92eebc859ecb611fe731c2bf3abccf7213ea66` |
| `CHANGELOG.md` | `5427948b2a6230c2494a3134b60b0e2e038627a65478c00be573d68c29ad2492` |

## 纳入基线的治理文档

| 文件（相对 .project-execution/stages/2026-12-25_core-foundation/） | SHA-256 |
|---|---|
| `MANIFEST.md` | `5d3bff4fe3fc0ce01325dc91c175537cd1999e21f688ad17b473f9b8e02c60d8` |
| `acceptance/ACCEPTANCE_CORE_FOUNDATION.md` | `9f31b6801e10ebc3704708ec7145af84a51fa7708fdfa9d74b9ea07c6ee0719e` |
| `decisions/DECISION_RECORD_CORE_FOUNDATION_ACCEPTANCE.md` | `571d92a0ae11079da6ae565b3f1c6f8a3e90799301a503d9a73e13e0b47498d2` |
| `decisions/DECISION_RECORD_CORE_FOUNDATION_APPROVAL.md` | `ac5c24f7fed8cd0b12ce1af3a48e121657b0c675e2bd0c053895a9283aaa2403` |
| `decisions/DECISION_RECORD_CORE_FOUNDATION_BASELINE_COMMIT.md` | `2fac4e5d6b6b7fe7b67c59a60f6a0f1b1c9aa805ac3270c18e72240583988eb5` |
| `decisions/DECISION_RECORD_CORE_FOUNDATION_IMPL_AUTH.md` | `c1b0504cb2a62d1fa1948c4ec096aa4e7f3b8a2d8f11e8ad174a45f27887aa7d` |
| `design/DESIGN_CORE_FOUNDATION.md` | `f9ea379a139c730b59976950285cac5499f63804ca563cba9404b998143b91da` |
| `implementation-reports/IMPLEMENTATION_REPORT_CORE_FOUNDATION.md` | `1a5471eb1513da59f07d1a4f41c584536b3c552ea6a8c1c034a8b04499bf3d25` |
| `review-reports/DESIGN_REVIEW_CORE_FOUNDATION.md` | `74544abe14a2b02f9d6b874bccf87c80a4b3b09524c434ca2594c7f43d63b97a` |
| `review-reports/DESIGN_REVIEW_CORE_FOUNDATION_ROUND2.md` | `633ee349ed7dbd57bb13ccd3e7d870cf3edd9e12b0747fc7ffff45108b39329b` |
| `review-reports/DESIGN_REVIEW_CORE_FOUNDATION_ROUND3.md` | `9aaf2191eecd9eebea9bff62ec8c82161795a0c78cc91334de3db8b32b66b1af` |
| `review-reports/DESIGN_REVIEW_CORE_FOUNDATION_ROUND4.md` | `070d87817cc9371c56bfc97f38b4efa95c49d4a6f9c638f9512150495faa8a05` |
| `review-reports/IMPLEMENTATION_REVIEW_CORE_FOUNDATION.md` | `110c9f4817bfafa532d7c4c8e1cc9778200455f20a5b7421d0720a7ce7503a87` |
| `review-reports/IMPLEMENTATION_REVIEW_CORE_FOUNDATION_ROUND2.md` | `8767b05b2e537e8dfe9b2156dc93e8d6c4e7afcf335c673b3c51e3e585f7dd45` |
| `test-reports/TEST_REPORT_CORE_FOUNDATION.md` | `e1576ca643a85e205ade6aac6a6652648823f96032e7ee59df95e6239b617d18` |

## 已知项

- 已接受非阻断：实施审查 I-02~I-06（见 `DEL-113`/`DEL-114`）；
- 未执行：真实外部 E2E harness 全链路、浏览器验证、线上部署；
- 冻结后不原地改写纳入产物；后续变更形成新基线。
