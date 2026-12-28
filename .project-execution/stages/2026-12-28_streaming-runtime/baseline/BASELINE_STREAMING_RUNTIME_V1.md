# 流式 Runtime 与 LLM 流式能力（P1-S5-2A/B）基线记录（BASELINE-STREAMING-RUNTIME-V1）

## 首屏摘要（面向人）

- **一句话结论**：`BASELINE-STREAMING-RUNTIME-V1` 冻结 P1-S5-2A/B 已验收交付：`LLM.OpenStream`、流式 Runtime 契约与实现、chat 主循环迁移与测试。
- **当前状态**：`FROZEN`；已授权 commit/push（未部署、未打 tag）。
- **关键要点**：设计 V5 经 5 轮审查 `DEL-180` CONDITIONAL PASS；实施审查 `DEL-185` CONDITIONAL PASS（0 阻断）；用户验收 `DEL-186`/`DEL-187`。
- **未决问题 / 风险**：S5-3（`ai_sessions` 双轨、`web` Provider）拆出；线上未部署。

> 文档类型：`BASELINE`
> Deliverable ID：`DEL-189`
> Stage：`2026-12-28_streaming-runtime` / Task ID：`TASK-001`
> 日期：2026-12-28

## 基线元数据

- Baseline ID：`BASELINE-STREAMING-RUNTIME-V1`
- Project / Stage：Workbench / `2026-12-28_streaming-runtime`（P1-S5-2A/B）
- 冻结日期：2026-12-28
- 基线状态：`FROZEN`
- 用户验收：`DEC-20261228-011`（`DEL-186`）/ `DEL-187`
- 基线/提交/推送授权：`DEC-20261228-012`（`DEL-188`）；未部署

## 纳入基线的代码/测试快照

| 文件 | SHA-256 |
|---|---|
| `internal/capability/capability.go` | `1da5e3c3e68fec81315091b57b6575c111bd9507776e970fcb4759beab6ae31c` |
| `internal/agent/runtime.go` | `36e045e9780e7269b3d2eb9485eac77279fbad7af059544637534a98948be797` |
| `internal/agent/streaming.go` | `e17c636fdeb27c3679c8b8f0626fca189aaabbbeebbbe0cbfe682d3ac39118a7` |
| `internal/server/capability_providers.go` | `39d4761bb97eb9125b958be205e703147858a545f53712bb89c802ad9ae66970` |
| `internal/server/capability_providers_test.go` | `ccccefb31783693fbaedaf006b5ef17a2aca66258f25afc2edb88dc4820e9b17` |
| `internal/server/aichat.go` | `74ddfa786971fc26250cf9df61cd19ff099098f402a6f7f340abc502531c9449` |
| `internal/server/server.go` | `0dd52da3cec841e70181bc641bfd36915155edcd4b8ec96a0324c39d53f0f17b` |
| `internal/server/streaming_runtime.go` | `b4957e674ce990fc8ab8304b605842cd9cebb581c54e2c0925b62e7931789cef` |
| `internal/server/streaming_runtime_test.go` | `e012b652d2d0da144ac1a791a2b110b7cc6efe46c0595776b500916a0734ad4f` |
| `CHANGELOG.md` | `a440b323077f02bd7fff2f6e57fabbbe1521a4d0ab79878ed5166c7cf63f6d6c` |

## 纳入基线的治理文档

| 文件（相对 .project-execution/stages/2026-12-28_streaming-runtime/） | SHA-256 |
|---|---|
| `MANIFEST.md` | `e4b35575141d4804727b221f4dc8e00073b233ed99b356fb52717c37c3729737` |
| `acceptance/ACCEPTANCE_STREAMING_RUNTIME.md` | `b6dff0e438a75d3c21a3cb79c7500ef296241836a5e30510dbca59df3864e7ae` |
| `decisions/DECISION_RECORD_STREAMING_RUNTIME_ACCEPTANCE.md` | `0593353d18dc3a21920ae9c8feced46154bc787ce8f54c297c3f6991e9cf4805` |
| `decisions/DECISION_RECORD_STREAMING_RUNTIME_BASELINE_COMMIT.md` | `781cf577d9a19d4f8cb92869db3840005c51dd36e2dce529bae0006d406c8af4` |
| `decisions/DECISION_RECORD_STREAMING_RUNTIME_DESIGN_SCOPE.md` | `b287b195d9b0bfa542c82523fcb1375c8986ee0d981e91a783468d6695579753` |
| `decisions/DECISION_RECORD_STREAMING_RUNTIME_IMPL_AUTH.md` | `8fd8db974765df71fbf0f2c4a3ad599bd774ab89091890b525523370631c0b72` |
| `design/DESIGN_STREAMING_RUNTIME.md` | `995a883d5c4f7bce58e551fbc324d3d4c23b74dc944c0a7458d0106d04a93f67` |
| `implementation-reports/IMPLEMENTATION_REPORT_STREAMING_RUNTIME.md` | `bb2a0d583e766184a6fe7e0f740e7f281d80595fe627f8f6f4198b22e9378e2a` |
| `review-reports/DESIGN_REVIEW_STREAMING_RUNTIME.md` | `55ca93266a76d0175bf2fbea604faaa8d53cbc22ae52d49a32323bbba90345d3` |
| `review-reports/DESIGN_REVIEW_STREAMING_RUNTIME_ROUND2.md` | `72f712cd8333c3b628c629cd1cf0ee06bbed8aa977db54bef85ae757f01b23ab` |
| `review-reports/DESIGN_REVIEW_STREAMING_RUNTIME_ROUND3.md` | `473fbeecf80428d3dc546d61db25ff9ebe1e1b1aeb41f5ec90c0b031be63c4f8` |
| `review-reports/DESIGN_REVIEW_STREAMING_RUNTIME_ROUND4.md` | `b2e235519d6e8cf1fce965a42f14482a0745cc8620c9c08f5ea8f009b10b6d7f` |
| `review-reports/DESIGN_REVIEW_STREAMING_RUNTIME_ROUND5.md` | `f918ee8eef2ff80d1837407e1698b9fffeba1a1dbab20507ee194ee98e2291b3` |
| `review-reports/IMPLEMENTATION_REVIEW_STREAMING_RUNTIME.md` | `7f09a196095260870acc040b5d9fd6d90a19995771da5aba49ab6d879b7381ec` |
| `review-reports/IMPLEMENTATION_REVIEW_STREAMING_RUNTIME_ROUND2.md` | `10af35e3bd41eba2ef9e2d7313bab27378501d42e724c5a1fe4c552448079bb0` |
| `test-reports/TEST_REPORT_STREAMING_RUNTIME.md` | `4d5b51c0b87eb23430ef1d3e3367b64f21bfa03a2714f6fbc181954379fc5839` |

## 已知项

- 已接受非阻断：实施审查 N-01~N-05（见 `DEL-185`）；
- 延后：S5-3（`ai_sessions` 双轨、`web` Provider）；
- 冻结后不原地改写纳入产物；后续变更形成新基线。
