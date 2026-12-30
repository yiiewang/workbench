# AI Builder HTTP 入口（P3-2b）基线记录（BASELINE-AI-BUILDER-HTTP-V1）

## 首屏摘要（面向人）

- **一句话结论**：`BASELINE-AI-BUILDER-HTTP-V1` 冻结 P3-2b 已验收交付：两条鉴权路由、限流、超时、错误映射与 4 个新错误码；无迁移，E2E schema 保持 38。
- **当前状态**：`FROZEN`；commit/push 未授权（基线冻结不构成提交授权）。
- **关键要点**：设计 V1.2 经 3 轮审查（`DEL-284` PASS）；实施审查 `DEL-288` PASS（0 阻断）；用户验收 `DEL-289`/`DEL-290`。
- **未决问题 / 风险**：无前端/读取接口；仅 fake LLM 验证；P3-2c/P3-2d 仅登记。

> 文档类型：`BASELINE`
> Deliverable ID：`DEL-291`
> Stage：`2026-12-30_ai-builder-http` / Task ID：`TASK-001`
> 日期：2026-12-30

## 基线元数据

- Baseline ID：`BASELINE-AI-BUILDER-HTTP-V1`
- Project / Stage：Workbench / `2026-12-30_ai-builder-http`（P3-2b）
- 冻结日期：2026-12-30
- 基线状态：`FROZEN`
- 基础提交：`f0055a7`（以下快照为其上的未提交工作树）
- E2E schema：`38`（无迁移）
- 用户验收：`DEC-20261230-003`（`DEL-289`）/ `DEL-290`
- 提交/推送：未授权

## 纳入基线的代码/测试快照

| 文件 | SHA-256 |
|---|---|
| `internal/server/builder_http.go` | `d50f6ca71283da13a422868dba32b955c61b6d68a57ad8868596e4e8e41faa93` |
| `internal/server/builder_http_test.go` | `b8818b5d7007586fec21c36955ace85bdd68c7311870b8dfc568221af8f85c8f` |
| `internal/server/codes.go` | `afd76f7ea0a858b51e86e48b4991c1860b501212608a52c3ffcdbd207685aae3` |
| `internal/server/routes.go` | `cd86f304ee46c0eb43d7a84f569d4c137b9aefea336a9fdc113b3cc2fe5e6855` |
| `internal/server/server.go` | `8be9c04bf702b1d5cc98961d808eceeb8d3fc50aa1972da77ded229f9a6e4a39` |
| `internal/server/builder_adapter_test.go` | `10cbe88063411b3035c557dee92ae5c08f1b54078c9b397ccb19e2620479a5a8` |
| `CHANGELOG.md` | `fe3ed321ac0d7c6b348bc0be8f4bd4ccd2c5ffad3a91aa6bf39ff50970a8ae2d` |

## 纳入基线的治理文档

| 文件（相对 .project-execution/stages/2026-12-30_ai-builder-http/） | SHA-256 |
|---|---|
| `MANIFEST.md` | `f467b936faa9373b5298dd424d26d32937dad6c21a01a21fac53fa3fe8c6ad98` |
| `acceptance/ACCEPTANCE_AI_BUILDER_HTTP.md` | `bb485da32d764704f881153d6a3010b395d96008e9b2c1b414fefc1238335599` |
| `decisions/DECISION_RECORD_BUILDER_HTTP_ACCEPTANCE.md` | `ad7a739a70e115ae34d5b64e8d29b6c9d54c7192da090db74db98610f692ce48` |
| `decisions/DECISION_RECORD_BUILDER_HTTP_IMPL_AUTH.md` | `fe0be62cca342ff5670c6134850d1105b05e5137e8ef196a0a737eeab6efa6d3` |
| `decisions/DECISION_RECORD_BUILDER_HTTP_SCOPE.md` | `f539310023056be276b7e81f27fd74d2a209811baeb8aad03fe2216c08008d67` |
| `design/DESIGN_AI_BUILDER_HTTP.md` | `addb360b79efefaf635e6718204accb4429ce6307e0cd5b36a9268cd4b4278f9` |
| `implementation-reports/IMPLEMENTATION_REPORT_AI_BUILDER_HTTP.md` | `959da057073f80f703651e5157b3841373ec5c7e0dd7570581b0e79c8251ab6a` |
| `review-reports/DESIGN_REVIEW_AI_BUILDER_HTTP.md` | `0882d3a7e5f5e5cd7abbda4b4155fadf60d59a99a8fdb59e962f9d633969551f` |
| `review-reports/DESIGN_REVIEW_AI_BUILDER_HTTP_ROUND2.md` | `21536909ff35f9709871465d9a11359e8859afd7361f7749cf5f7b4dc61b9b61` |
| `review-reports/DESIGN_REVIEW_AI_BUILDER_HTTP_ROUND3.md` | `c13473d3ec4fe5dfcc87a94650c6b8e52812fcf467e7d4bd2d63c359ef445d09` |
| `review-reports/IMPLEMENTATION_REVIEW_AI_BUILDER_HTTP.md` | `7b2c2b2cbd5de63a7baf2ee4ec93707af1870e5fa3aadd30a0491ff99294331a` |
| `test-reports/TEST_REPORT_AI_BUILDER_HTTP.md` | `71516113541b955619837489a5ed153d23aa9dc873beb06c525597ff586a89d1` |

## 已知项

- 已接受非阻断：实施审查 N-01~N-07（`DEL-288`、`DEL-290`）；测试报告 NOT COVERED 3 项（`DEL-287`）。
- 后续：前端与读取接口、P3-2c 工作流草案、P3-2d 反馈指标。
- 冻结后不原地改写纳入产物；后续变更形成新基线。
