# Capability 首批 seam（P1-S4）基线记录（BASELINE-CAPABILITY-SEAMS-V1）

## 首屏摘要（面向人）

- **一句话结论**：`BASELINE-CAPABILITY-SEAMS-V1` 冻结 P1-S4 已验收交付：`internal/capability` Registry/接口、fs/llm/mcp/notify/store 默认 Provider、调用点迁移与 `capabilities.*` 配置。
- **当前状态**：`FROZEN`；已授权 commit/push（未部署、未打 tag）。
- **关键要点**：设计 V2 经 2 轮独立审查 `DEL-151` CONDITIONAL PASS；实施审查 `DEL-155` CONDITIONAL PASS（0 阻断）；用户验收 `DEL-156`/`DEL-157`。
- **未决问题 / 风险**：LLM 主 SSE 路径与 `web` 消费者未迁移（S5）；既有 email race helper 未改；线上未部署。

> 文档类型：`BASELINE`
> Deliverable ID：`DEL-159`
> Stage：`2026-12-28_capability-seams` / Task ID：`TASK-001`
> 日期：2026-12-28

## 基线元数据

- Baseline ID：`BASELINE-CAPABILITY-SEAMS-V1`
- Project / Stage：Workbench / `2026-12-28_capability-seams`（P1-S4）
- 冻结日期：2026-12-28
- 基线状态：`FROZEN`
- 用户验收：`DEC-20261228-003`（`DEL-156`）/ `DEL-157`
- 基线/提交/推送授权：`DEC-20261228-004`（`DEL-158`）；未部署

## 纳入基线的代码/配置/测试快照

| 文件 | SHA-256 |
|---|---|
| `internal/capability/capability.go` | `1f1301ede4cfe4811f32528bbfe156d9a7782126b0257b9164e570938a0ad345` |
| `internal/capability/registry.go` | `605780171367a9278a58648b422f56d7fa5902fffce882743295f3d937fac57c` |
| `internal/capability/registry_test.go` | `da4698fddb9821a849e71303a550d676d82bdf990643e6f683ea8f3aa6299376` |
| `internal/server/capability_providers.go` | `906422d5ccdb2b5e9816e43fe6b6712b6ff3ea03c90e92be33e203ab7a2de0cb` |
| `internal/server/capability_providers_test.go` | `65080c057070d198fba61967c51c158ee06f90fd7b8ebe676693c676bbb8a425` |
| `internal/server/capability_wiring.go` | `2686f8a358e02616f4521e8273ef6639d5cbf3b824fe7ebfb307ac7c2eb99b02` |
| `internal/server/aitools.go` | `2693678690ee6a63d9f0821c8060fb26df3416e89f8c5807faabf50f814e52ec` |
| `internal/server/aitools_mcp.go` | `c5fd80705f0ffca76b8184f83599fbb4a0049bac5a07a21338c3db11bd7ed34d` |
| `internal/server/aijob_agent.go` | `f2b7558d6e9c4290b48f22bbbb98fa88e036b27903b8aa6490dbd4f4fe80535a` |
| `internal/server/workspace_artifacts.go` | `4ff24a8c1176bbdc243dce1ba6853a39dcc0f2fa51e66914e9dc171f8abe1bed` |
| `internal/server/pathfs.go` | `8626b36e811d719e8e147ca8fbee274955960ca09c1b9938450a474a25c86673` |
| `internal/server/server.go` | `9555024bc3571e11ca957dd30887fe3476963b190c2ae80749158387816c2773` |
| `internal/server/app.go` | `5f0a50889f4d29ff57684b018dd91a2c98429f0c693e32baf9e5b8ae9fee5bde` |
| `internal/config/config.go` | `f4e94494de0d34077320e6923f3db4e16c31d1f684e2d4eef4f6ed18b8626de1` |
| `internal/config/config_test.go` | `7dc295f6d02c4113573452564c51e0f3f8e0b703d88c784254dc92be6c7b9134` |
| `config.yaml` | `d6371ed891d09601b7ccba229bb11d55b9d5152bb4186fb257e202648ad960bb` |
| `CHANGELOG.md` | `d62b7a4e2089173c6d43eeb4d10e79dbfd0d81e9e51d12e53c33e13249ab0d91` |

## 纳入基线的治理文档

| 文件（相对 .project-execution/stages/2026-12-28_capability-seams/） | SHA-256 |
|---|---|
| `MANIFEST.md` | `12e6990d73969da8a5bbfb5dffffa932887618ddf6eccea1514640841832fe2e` |
| `acceptance/ACCEPTANCE_CAPABILITY_SEAMS.md` | `1f2f864996f0aaa79484c50555ed7c8b126e532fe0666675efd540adebb15c27` |
| `decisions/DECISION_RECORD_CAPABILITY_SEAMS_ACCEPTANCE.md` | `aa4016d1db0475356cfcecf3950bba7b517f56ece0733d38a789cf262729dc76` |
| `decisions/DECISION_RECORD_CAPABILITY_SEAMS_BASELINE_COMMIT.md` | `1d27f303ebce2ac9b87acdbc9ee5fb06cfb5d3b7764e8293b72e4b48a786e3cc` |
| `decisions/DECISION_RECORD_CAPABILITY_SEAMS_DESIGN_SCOPE.md` | `7014bf315a47fca17e04880286730ae1d0f94116638e5c3d3063a1a0d99f00eb` |
| `decisions/DECISION_RECORD_CAPABILITY_SEAMS_IMPL_AUTH.md` | `b6bc5fec4655d686e561396a801f67acf36909a4ae25855e8e649b1bf75f4dcb` |
| `design/DESIGN_CAPABILITY_SEAMS.md` | `e2aadc01cc9beb93b48acc972cf9a6dc9545d4902ff3fc3d6f7c66228a5c71d2` |
| `implementation-reports/IMPLEMENTATION_REPORT_CAPABILITY_SEAMS.md` | `2d2d53493f1dfb756a925d3d9b7c64ddd9d3642bccc54f019f9eba6b7e6ff054` |
| `review-reports/DESIGN_REVIEW_CAPABILITY_SEAMS.md` | `2fd3cf059b5a96aff6ffb11c68ac16f5f8a4e20481dc1bc03a0b28f5cf8adc40` |
| `review-reports/DESIGN_REVIEW_CAPABILITY_SEAMS_ROUND2.md` | `cbf7a6ec222ca96d130cd531614c1453fee9cf5388b7725dccf9160784b6be86` |
| `review-reports/IMPLEMENTATION_REVIEW_CAPABILITY_SEAMS.md` | `6f3c55a83231cd47064aa2778d4b7b682451481bab16b2c8c058542863c1011a` |
| `test-reports/TEST_REPORT_CAPABILITY_SEAMS.md` | `6895ef1da38ca74f1a60f10672373413e4128f8ddf7e562de4627a1f9caff4af` |

## 已知项

- 已接受非阻断：实施审查 N 项（见 `DEL-155`）；
- 延后：LLM 主对话 SSE 路径、`web` Provider/消费者（S5）；S4 仅为 P1 Capability 子集；
- 冻结后不原地改写纳入产物；后续变更形成新基线。
