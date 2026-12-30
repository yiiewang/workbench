# AI Builder 工作流草案（P3-2c）基线记录（BASELINE-AI-BUILDER-WORKFLOW-V1）

## 首屏摘要（面向人）

- **一句话结论**：`BASELINE-AI-BUILDER-WORKFLOW-V1` 冻结 P3-2c 已验收交付：只读工作流生成通道、只读策略（三处执行、`with.tools` 禁别名）、草案/发布适配与两条 HTTP 路由；无迁移，E2E schema 保持 38。
- **当前状态**：`FROZEN`；已授权 commit/push（`DEC-20261230-007`）；部署未授权。
- **关键要点**：设计 V1.1 经 2 轮审查（`DEL-296` CONDITIONAL PASS）；实施审查 `DEL-300` PASS（0 阻断）；用户验收 `DEL-301`/`DEL-302`。
- **未决问题 / 风险**：见 `DEL-298` §4 五条已知限制；P3-2d 未实施。

> 文档类型：`BASELINE`
> Deliverable ID：`DEL-303`
> Stage：`2026-12-30_ai-builder-workflow` / Task ID：`TASK-001`
> 日期：2026-12-30

## 基线元数据

- Baseline ID：`BASELINE-AI-BUILDER-WORKFLOW-V1`
- Project / Stage：Workbench / `2026-12-30_ai-builder-workflow`（P3-2c）
- 冻结日期：2026-12-30
- 基线状态：`FROZEN`
- 基础提交：`24ad005`
- E2E schema：`38`（无迁移）
- 用户验收与提交授权：`DEC-20261230-007`（`DEL-301`）/ `DEL-302`

## 纳入基线的代码/测试快照

| 文件 | SHA-256 |
|---|---|
| `internal/builder/builder.go` | `5d4f791bd29bff4a6983736ac5d4411802612c55834b70aceafa3b951b2a2485` |
| `internal/builder/workflow.go` | `5912ce1e7249f74d07ecbdd33d04dd08bc44a75a7561b23c83f609bcc6d3e148` |
| `internal/builder/workflow_test.go` | `0b9053b6efbebacf8571a76691373d2daa90279c453cee25e9f234a592b98fee` |
| `internal/server/builder_workflow.go` | `5ae033a2747ca2edd618dfc88be4fdba12e27ba32e2bb7b86512bb34ccd7a1b2` |
| `internal/server/builder_workflow_test.go` | `d7cd0719df86f3bc84c39f4f36cd53454a6670324d4cc7345e9a9f787516e299` |
| `internal/server/builder_http.go` | `cf575e8af245e83aeee29cdb13822f58569b6a5dd9a43ae818c76e39c3982e8e` |
| `internal/server/builder_http_test.go` | `19bb60b18c06246a8dd565df312af4d9700170b44f8e1f7b4abe02b8c8fa12db` |
| `internal/server/routes.go` | `ce88745d3ac1dcf8fc78a5719fd805b7df301ecf35657e6e82034d05ef45b00d` |
| `internal/server/server.go` | `8c69c8fb413e5d481d832d8e562470d8013c3190852a0137dccc55fa46ae2f32` |
| `internal/server/builder_adapter_test.go` | `d736921e9fe3a6d4833013abde0fd93e1f0501af1aaea5e327a352b291e107ff` |
| `CHANGELOG.md` | `33e3db3a1b147add16d338021c776f30d5b8a54e2827fc96dc3f8bbbd5e5bb43` |

## 纳入基线的治理文档

| 文件（相对 .project-execution/stages/2026-12-30_ai-builder-workflow/） | SHA-256 |
|---|---|
| `MANIFEST.md` | `0563ecc039956108c9c934f12141aa73ccb961ee14588777a4fe5ea035105e63` |
| `acceptance/ACCEPTANCE_AI_BUILDER_WORKFLOW.md` | `14ae8a1e813f911f3c27eb1bbec9938505508536be0ab456f777eea4fa811ea0` |
| `decisions/DECISION_RECORD_BUILDER_WORKFLOW_ACCEPTANCE.md` | `4035e83de096c898cb9e6ca1507a76a1d58a00dc057bc2fab019a2e658dfe822` |
| `decisions/DECISION_RECORD_BUILDER_WORKFLOW_IMPL_AUTH.md` | `cc83a633426caa760fe5bf1668efed5b0ce158ce807f0f1ce92c99d15f75e192` |
| `decisions/DECISION_RECORD_BUILDER_WORKFLOW_SCOPE.md` | `4e61bcebf9eda0e1b5a7c33a35e44b8e6cdb8b7da1d81bec0a22ff66ec6ca8c1` |
| `design/DESIGN_AI_BUILDER_WORKFLOW.md` | `79a44a0329ef698706c2288019a6677cc0eb8b433eeb66507df15131f4063847` |
| `implementation-reports/IMPLEMENTATION_REPORT_AI_BUILDER_WORKFLOW.md` | `2c64cfb0758885ec2f73ae7e5227307304bc8d33899d07df22ca200c2ada177f` |
| `review-reports/DESIGN_REVIEW_AI_BUILDER_WORKFLOW.md` | `5519468192b3880d626e452ba48fbc452610646c75cdc85093f3942b6ce24ec2` |
| `review-reports/DESIGN_REVIEW_AI_BUILDER_WORKFLOW_ROUND2.md` | `cdc0ad931a9fe92f1f3e68e30d9d42d87cf44b093abbeedb9454f303b43ebcf1` |
| `review-reports/IMPLEMENTATION_REVIEW_AI_BUILDER_WORKFLOW.md` | `9c58a184cf553d0070b91119b3d722af3b0c54211eeb87f9962f1def48770e4e` |
| `test-reports/TEST_REPORT_AI_BUILDER_WORKFLOW.md` | `fc652f277d6b06d67cecbf601bfefba7057392e2738083349d5078639eb054cb` |

## 已知项

- 已接受：`DEL-298` §4 五条已知限制、实施审查 N-01~N-10（`DEL-300`）、测试报告 NOT COVERED 4 项（`DEL-299`）。
- 后续：P3-2d 反馈指标（可含发布后只读复检指标）、前端与读取接口。
- 冻结后不原地改写纳入产物；后续变更形成新基线。
