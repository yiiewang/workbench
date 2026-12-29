# AI Builder（P3-2）基线记录（BASELINE-AI-BUILDER-V1）

## 首屏摘要（面向人）

- **一句话结论**：`BASELINE-AI-BUILDER-V1` 冻结 P3-2 已验收交付：`internal/builder` 与 `internal/server/builder_adapter.go`；无迁移，E2E schema 保持 38。
- **当前状态**：`FROZEN`；已授权 commit/push；部署由用户自行执行。
- **关键要点**：设计 V1.1 经 `DEL-271` CONDITIONAL PASS；实施审查 `DEL-275` PASS（0 阻断）；用户验收 `DEL-276`/`DEL-277`。
- **未决问题 / 风险**：无 HTTP/UI 入口；仅 fake LLM 验证；范围 B（工作流草案、反馈指标）与 P3-3 未实施。

> 文档类型：`BASELINE`
> Deliverable ID：`DEL-279`
> Stage：`2026-12-29_ai-builder` / Task ID：`TASK-001`
> 日期：2026-12-29

## 基线元数据

- Baseline ID：`BASELINE-AI-BUILDER-V1`
- Project / Stage：Workbench / `2026-12-29_ai-builder`（P3-2）
- 冻结日期：2026-12-29
- 基线状态：`FROZEN`
- E2E schema：`38`（无迁移；Entries 76、UpFiles 38）
- 用户验收：`DEC-20261229-022`（`DEL-276`）/ `DEL-277`
- 基线/提交/推送授权：`DEC-20261229-023`（`DEL-278`）；部署由用户自行执行

## 纳入基线的代码/测试快照

| 文件 | SHA-256 |
|---|---|
| `internal/builder/builder.go` | `210d58af516e07d2be56405ba2842159e1971471a8db69b03ce6d6cbc2f4b2f4` |
| `internal/builder/prompt.go` | `935b9334b241653f9307e9e55869e9ab7cfb8d74ffe0d04621606009233b6980` |
| `internal/builder/builder_test.go` | `6d1aaad0e4a023b6423faab848dd34629c3e05fc653c60c7df283cebe6924f51` |
| `internal/builder/prompt_test.go` | `bd065be8cc21f05985832c16db9c756f26fc07c5dfb2bfce5422e6eb1457434c` |
| `internal/server/builder_adapter.go` | `372cafb4aa5627e61a9c132543e7fe4e4cc2bb6e39140c00083fc8c7a9fa8101` |
| `internal/server/builder_adapter_test.go` | `d4a5ef735c32dfd45dd6359e078d3b7b1a61ba7150c9f4da62e65901b02bca02` |
| `internal/server/app.go` | `7bd331b4298ef3a90a7043f90c671e8fdf08d42994e06cd0bd99257d7b3448e7` |
| `internal/server/server.go` | `05a907285a47cf46ebaa7a30445db843dc9e9685739fe9c721dc0e7e3161cefe` |
| `CHANGELOG.md` | `73939f16960b8f4ae68a275da75b37458358996c22a1a3d9d8e5de717cd50f55` |

## 纳入基线的治理文档

| 文件（相对 .project-execution/stages/2026-12-29_ai-builder/） | SHA-256 |
|---|---|
| `MANIFEST.md` | `6d0585a0562bbad844d4aba75b1d9ed110327b84e9dc6c5510697a8c75b554e3` |
| `acceptance/ACCEPTANCE_AI_BUILDER.md` | `1c90e9e32a7e99f1ce9514c70d5f019530ee623f46cb949e818fac389789776a` |
| `decisions/DECISION_RECORD_BUILDER_ACCEPTANCE.md` | `6215790c722edf194f46bbb8f0e0b5b1a541dcbe2c7bcb844bf8ebd69aa736da` |
| `decisions/DECISION_RECORD_BUILDER_BASELINE_COMMIT.md` | `4da49952c4a7e4b552a83e69642320f17900b5dc4f1efabefd10713ce1b67207` |
| `decisions/DECISION_RECORD_BUILDER_DESIGN_SCOPE.md` | `0a221bffb4e9ae28abfc492f71876e0dcaf0a6619d652fbd7bd0b762c9bc3032` |
| `decisions/DECISION_RECORD_BUILDER_IMPL_AUTH.md` | `9b8b2900688ae735ca58202516f8636c92e691c556fe5f85be2a4fffa2ed0e4b` |
| `design/DESIGN_AI_BUILDER.md` | `b51f0995847fb86f21aa99670472ae5e494cdbcf003910d34f4e931466983e76` |
| `implementation-reports/IMPLEMENTATION_REPORT_AI_BUILDER.md` | `f1968cd6829d86cae11618e2a3110e2775ee07e7e7c35f1a19edd5fe2113bd20` |
| `review-reports/DESIGN_REVIEW_AI_BUILDER.md` | `f96a597878a0fe4c0ffc72a9cc0482baed217e2e5bb3f1760ab7bc04ed8213c8` |
| `review-reports/IMPLEMENTATION_REVIEW_AI_BUILDER.md` | `e9c58e30706aba239853e91812a2f5fdf24eafd8e43ec4c5c0850e9ae2547e66` |
| `test-reports/TEST_REPORT_AI_BUILDER.md` | `352dd5dc5e176eaa82793bd1d2769bd94b5beea5555afdf036c26e4445190f5c` |

## 已知项

- 已接受非阻断：实施审查 N-03~N-06（见 `DEL-275`、`DEL-277`）；测试报告 NOT COVERED 3 项（见 `DEL-274`）。
- 后续：HTTP/UI 入口、范围 B（工作流草案 + 反馈指标）、P3-3 外部 Runtime Adapter。
- 冻结后不原地改写纳入产物；后续变更形成新基线。
