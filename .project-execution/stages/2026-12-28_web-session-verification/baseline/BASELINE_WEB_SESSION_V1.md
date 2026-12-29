# ai_sessions 双轨校验与 web Provider（P1-S5-3A/B）基线记录（BASELINE-WEB-SESSION-V1）

## 首屏摘要（面向人）

- **一句话结论**：`BASELINE-WEB-SESSION-V1` 冻结 P1-S5-3A/B 已验收交付：`internal/sessionverify`、`Server.VerifyRun` 只读诊断与 opt-in `web/mcp` Provider。
- **当前状态**：`FROZEN`；已授权 commit/push（未部署、未打 tag）。
- **关键要点**：设计 V3 经 3 轮审查 `DEL-194` CONDITIONAL PASS；实施审查第 2 轮 `DEL-199` CONDITIONAL PASS（0 阻断）；用户验收 `DEL-200`/`DEL-201`。
- **未决问题 / 风险**：多轮自动切窗与 `web` 生产消费者不在本切片；线上未部署。

> 文档类型：`BASELINE`
> Deliverable ID：`DEL-203`
> Stage：`2026-12-28_web-session-verification` / Task ID：`TASK-001`
> 日期：2026-12-29

## 基线元数据

- Baseline ID：`BASELINE-WEB-SESSION-V1`
- Project / Stage：Workbench / `2026-12-28_web-session-verification`（P1-S5-3A/B）
- 冻结日期：2026-12-29
- 基线状态：`FROZEN`
- 用户验收：`DEC-20261229-001`（`DEL-200`）/ `DEL-201`
- 基线/提交/推送授权：`DEC-20261229-002`（`DEL-202`）；未部署

## 纳入基线的代码/测试/配置快照

| 文件 | SHA-256 |
|---|---|
| `internal/sessionverify/sessionverify.go` | `03979442129c6e9052f8b8d159e9546a95664327d46a11804210c1ee7f39f546` |
| `internal/sessionverify/sessionverify_test.go` | `14fc34c2a8e9108c3a3dec71d2a5b46f8aa1bd5a62a65bf4f6576edb8e44b014` |
| `internal/server/session_verify.go` | `7130eb65f2644d0fca454944853fc770e2cdc9b5258a4427e83d5c4d06692b2d` |
| `internal/server/session_verify_test.go` | `252bb923342285df9792f9ae56308a9cdb821a30075bb404e0b3aaed8202ca11` |
| `internal/server/web_provider.go` | `5e6eed3857da024877476f3b18407ee2adc47c19dd43412d710f100d78a4b8b6` |
| `internal/server/web_provider_test.go` | `78970227044ee7a1d3d0ba09882b8b9aa88d3d9ddb94f297436210b22e2cbb4d` |
| `internal/capability/registry.go` | `70ace1651c9589ad09c0766e4323578b9ca1ad312c6a9ea523ba159e6093d60c` |
| `internal/config/config.go` | `0e7c9c6f3ff7609a2158bc6cc917e234ec2cc45e13682437176ff95fb978bbeb` |
| `internal/config/config_test.go` | `b8941814fb974645519f79146005edd05f12cb2f248d736d668d3ba30f02f5dc` |
| `internal/server/capability_wiring.go` | `e4e84f9acbaf87cf0e9579575c156e0c950aad02558a9996cc40035bc786fadb` |
| `config.yaml` | `b00cea409b99411f0ebc8d50ff1a2ae46ceb998dc0dddc3556706410c46970a1` |
| `CHANGELOG.md` | `c9ad9cabf65690631b92b2b04d1930b7446d5b895f98882fb0d590eb4f8b6b93` |

## 纳入基线的治理文档

| 文件（相对 .project-execution/stages/2026-12-28_web-session-verification/） | SHA-256 |
|---|---|
| `MANIFEST.md` | `ca830338a95532bb57d80f9dbc07cb3327d0787446cebcfa3236f8f2979842f9` |
| `acceptance/ACCEPTANCE_WEB_SESSION.md` | `e8c5fac21108b921e8a77332c1e675571a5c99cc15ff45071529d7028568a091` |
| `decisions/DECISION_RECORD_WEB_SESSION_ACCEPTANCE.md` | `746472dcb8fce0a7bc5523ce32f7acf69fab56a9f9fb85c7f26c26e46c5d1fbc` |
| `decisions/DECISION_RECORD_WEB_SESSION_BASELINE_COMMIT.md` | `2481d17a8635ce4ea20f6d1fb04f482501848d01ce12258a67c75df069ba1306` |
| `decisions/DECISION_RECORD_WEB_SESSION_DESIGN_SCOPE.md` | `a1f4c988ae1baa40b0a910ed34762b74ed414777d099aa2860410aeb08230b0a` |
| `decisions/DECISION_RECORD_WEB_SESSION_IMPL_AUTH.md` | `912d8ab17e84678ff685334d90097eec4e3d3acde86044aba53440a8f74baa6c` |
| `design/DESIGN_WEB_SESSION_VERIFICATION.md` | `94afd90f8db6b3d1be1aebe54ffec6d775f51bc0a9dc00a8d746cd1b959bd01a` |
| `implementation-reports/IMPLEMENTATION_REPORT_WEB_SESSION.md` | `1ac9f64ad87da32a329f3a117a85151ceb1540b72d0781a81c7df0a061d910ae` |
| `review-reports/DESIGN_REVIEW_WEB_SESSION_VERIFICATION.md` | `1b4ed3fb2c8ee8607adff2d54410cb1d237104f5c211aa9fca7fbe7d169469ca` |
| `review-reports/DESIGN_REVIEW_WEB_SESSION_VERIFICATION_ROUND2.md` | `e88adf8edbdfaca4793ad3e41fb65dc2fe9d52d6cd5e72e42843206cc5ad142e` |
| `review-reports/DESIGN_REVIEW_WEB_SESSION_VERIFICATION_ROUND3.md` | `278bcb7cf61c160de4e1e782d75bc33944cfc96e991eaf543444df73db8b371a` |
| `review-reports/IMPLEMENTATION_REVIEW_WEB_SESSION.md` | `8f42a49ade89a3747123ecf0e7d526f7b3b0cb90e2a8ad5c8bdc807da606b8ff` |
| `review-reports/IMPLEMENTATION_REVIEW_WEB_SESSION_ROUND2.md` | `6ddd37c2f5d0f5b65dce50109f073b6973e4451d45844dac684a14a4d05087fb` |
| `test-reports/TEST_REPORT_WEB_SESSION.md` | `ae5ca56c091b8a44f288bd6bdc5f03f3f707b708e80c8bd8e12a03214b80dc25` |

## 已知项

- 已接受非阻断：实施审查 N-05/N-06（见 `DEL-198`/`DEL-199`）；
- 不在范围：多轮会话自动切窗、`web` 生产消费者；
- 冻结后不原地改写纳入产物；后续变更形成新基线。
