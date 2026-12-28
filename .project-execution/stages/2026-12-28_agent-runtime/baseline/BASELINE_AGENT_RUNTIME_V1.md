# Agent Runtime 与工具执行管线（P1-S5-1）基线记录（BASELINE-AGENT-RUNTIME-V1）

## 首屏摘要（面向人）

- **一句话结论**：`BASELINE-AGENT-RUNTIME-V1` 冻结 P1-S5-1 已验收交付：`internal/agent` 契约、双模式工具管线、审批适配器与非流式 Runtime 迁移。
- **当前状态**：`FROZEN`；已授权 commit/push（未部署、未打 tag）。
- **关键要点**：设计 V4 经 3 轮独立审查 `DEL-164` CONDITIONAL PASS；实施审查第 2 轮 `DEL-169` CONDITIONAL PASS（0 阻断）；用户验收 `DEL-170`/`DEL-171`。
- **未决问题 / 风险**：S5-2（chat 主 SSE/LLM 主 SSE、`ai_sessions` 双轨、web）延后；既有 `captureNotify` 测试 helper race 未改；线上未部署。

> 文档类型：`BASELINE`
> Deliverable ID：`DEL-173`
> Stage：`2026-12-28_agent-runtime` / Task ID：`TASK-001`
> 日期：2026-12-28

## 基线元数据

- Baseline ID：`BASELINE-AGENT-RUNTIME-V1`
- Project / Stage：Workbench / `2026-12-28_agent-runtime`（P1-S5-1）
- 冻结日期：2026-12-28
- 基线状态：`FROZEN`
- 用户验收：`DEC-20261228-007`（`DEL-170`）/ `DEL-171`
- 基线/提交/推送授权：`DEC-20261228-008`（`DEL-172`）；未部署

## 纳入基线的代码/测试快照

| 文件 | SHA-256 |
|---|---|
| `internal/agent/tool.go` | `1d26802797925d3ac288684657f96e0c824fea73c181ebc1cfca32e1bcf66adf` |
| `internal/agent/approval.go` | `527c70fd4b9f3062d59e3929c3f61de5d078e5e645fbb1ccf526d5a184ca8c2f` |
| `internal/agent/runtime.go` | `6bd18396843493f5a8e5b45759d7cd3c2bac57dd78877d03be9e5bd78b8772e4` |
| `internal/agent/tool_test.go` | `956dbbf1689b3912978a98b3f5a2379d09b8a5fac11c5c64b4bb9c2eb046e74d` |
| `internal/server/tool_pipeline.go` | `5c33311f20ecb1a841e7b0342b1d1d953823057bcf1d064af80eb27d20ee309f` |
| `internal/server/tool_pipeline_test.go` | `a9d5562356a6d0195034ccef478d12bc3d64f0328a4f5a989194bdbf631912bb` |
| `internal/server/approval_adapter.go` | `95e70fbadfe8b116a74d466718438466b527f865200e8563e260a605020a8689` |
| `internal/server/approval_adapter_test.go` | `d6187b18d5ad49161ea77c32eebc45a777352ffd95cc9ac7e19717cc6b50a4c7` |
| `internal/server/agent_runtime.go` | `c23a2673962f2a33aad3af4c1eddb58b9f771464ceefdb185b87172c1d9b5a58` |
| `internal/server/agent_runtime_test.go` | `b5c3b707537102119d0b24f21cb8ca05bf818be9f85a7c21d7ea616f1aa2a9bb` |
| `internal/server/ai.go` | `cd71aeeafb91f95a48020f2a938c0dcf4c64c60ab5b028ab4f974609a9fd4b14` |
| `internal/server/pipeline.go` | `4492a62c0fb6749767ea1c90a3497c058c943a5b0163cf5898915c6a2322f89d` |
| `internal/server/aijob_agent.go` | `99e9097b3ad49794fa7482da8eb6a9486faea7a703ecb181e2fa668f70a7688d` |
| `internal/server/server.go` | `d8a8befa43a8f55826a70c3f51dae5d23fbde5de7f717830f0f00ac04082794a` |
| `CHANGELOG.md` | `ccc38632036b6943eb0bad7c0125aff6852ad0a29147256d04b435aedf8f45b1` |

## 纳入基线的治理文档

| 文件（相对 .project-execution/stages/2026-12-28_agent-runtime/） | SHA-256 |
|---|---|
| `MANIFEST.md` | `3acaccae6239e8cc1c26b2e6b91ceab3cf8e0dcc3b3c48b5529bdd7f04198b55` |
| `acceptance/ACCEPTANCE_AGENT_RUNTIME.md` | `abcd7e510c8b0b9d1d201facb640dcfc527df8eb6cf501d85d8e6cf966f6f704` |
| `decisions/DECISION_RECORD_AGENT_RUNTIME_ACCEPTANCE.md` | `05e3887c62e15e5bdb16ba70377bade2c5d5c2e378306f2f1a6a2bdbae68c0ba` |
| `decisions/DECISION_RECORD_AGENT_RUNTIME_BASELINE_COMMIT.md` | `a29bf14487a247997815bdaac08564ccf1ac20a47a4fbf4617c3d8995c8f52df` |
| `decisions/DECISION_RECORD_AGENT_RUNTIME_DESIGN_SCOPE.md` | `26bb3ce9233ea203eac169d21bb0d765ba7c503bcacf3fe8f025b26518e928b0` |
| `decisions/DECISION_RECORD_AGENT_RUNTIME_IMPL_AUTH.md` | `5ec7f6f257446685a1b1128cc3e6462ad4ab129256e6f1fc310d1ffbc5471062` |
| `design/DESIGN_AGENT_RUNTIME.md` | `1a79f515dd48e1ef953f08389f639753bb5461220e84867a1375f7c4b3ba1d84` |
| `implementation-reports/IMPLEMENTATION_REPORT_AGENT_RUNTIME.md` | `08fc0d3e69efec90ea9992f2c56e39ac6af9a52f3a4edfa78bea2e2c4c34cdbe` |
| `review-reports/DESIGN_REVIEW_AGENT_RUNTIME.md` | `b34413d78bd2c231de68643453f27a3246a62643de5acf331b9393d1b4742429` |
| `review-reports/DESIGN_REVIEW_AGENT_RUNTIME_ROUND2.md` | `56e4fd24ed0d06040f7f42ac819b89cc1ada28002b385f3b799150ff3dbc05c6` |
| `review-reports/DESIGN_REVIEW_AGENT_RUNTIME_ROUND3.md` | `5fb2ea96b7170bd5e8d6599c8f9daf69a9e3f0ad17ef1b82067c532f59179b9f` |
| `review-reports/IMPLEMENTATION_REVIEW_AGENT_RUNTIME.md` | `4c2e108928469d3ef981eeb3d72d4e291c500a8445207fb41dec14ec5015a3d8` |
| `review-reports/IMPLEMENTATION_REVIEW_AGENT_RUNTIME_ROUND2.md` | `f34ece53bcfb3bcd6f6a581b8903d6e10da224f9c55a8aa03647a7cef0d5883c` |
| `test-reports/TEST_REPORT_AGENT_RUNTIME.md` | `1e855d5b5419607a355626c06b868a1255082ed9a60e09514a9597f8868442a9` |

## 已知项

- 已接受非阻断：实施审查 N-01~N-07（N-01 测试产物已清理）；
- 延后：chat 主 SSE/LLM 主 SSE、`ai_sessions` 双轨校验、web（S5-2）；S5-1 仅为 P1 Runtime 子集；
- 冻结后不原地改写纳入产物；后续变更形成新基线。
