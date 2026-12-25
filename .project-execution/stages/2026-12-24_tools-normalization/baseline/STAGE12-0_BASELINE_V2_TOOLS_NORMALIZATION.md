# STAGE12-0 BASELINE（V2）：tools 体系规范化完整阶段基线

## 首屏摘要（面向人）

- **一句话结论**：`BASELINE-STAGE12-0-V2` 冻结 `stage12-0` 完整交付（12-0a 纯规范化 + 12-0b 复合嵌套保护）；替代历史 `BASELINE-STAGE12-0A-V1`（仅 12-0a）。
- **当前状态**：`FROZEN`（纳入产物状态 `BASELINED`）；12-0a/12-0b 均已验收；未 Push/部署。
- **需要你做什么**：如需 Push/部署请另行单独授权。
- **关键要点**：
  1. 覆盖 `DEL-052`~`DEL-073` 当前版本 + 12-0a/12-0b 代码/测试/基线夹具/CHANGELOG 快照；
  2. 12-0b 设计 V7 经 `DEL-066`/`DEL-067` 复审 PASS，实施经 `DEL-071` 审查 PASS（8 非阻断接受），用户验收 `DEL-072`；
  3. Commit 授权：`DEC-20261224-022`（`DEL-074`）。
- **未决问题 / 风险**：IR12-0B-01~08 为已接受非阻断已知项；`BASELINE-STAGE12-0A-V1` 作为历史保留。

> 文档类型：`BASELINE`
> Deliverable ID：`DEL-075`
> Stage ID：`stage12-0` / Task ID：`TASK-001`、`TASK-002`
> 日期：2026-12-24

## 基线元数据

- Baseline ID：`BASELINE-STAGE12-0-V2`
- Project / Stage：Workbench / `stage12-0`（完整：12-0a + 12-0b）
- 冻结日期：2026-12-24（平台提供日期，具体时刻 `UNKNOWN`）
- 基线状态：`FROZEN`（纳入产物状态 `BASELINED`）
- 替代/历史关系：替代 `BASELINE-STAGE12-0A-V1`（仅 12-0a，历史保留不覆盖）；当前阶段基线为 V2
- 12-0a 验收：`DEC-20261224-018`（`DEL-062`）/ `DEL-063`
- 12-0b 验收：`DEC-20261224-021`（`DEL-072`）/ `DEL-073`
- 基线与提交授权：`DEC-20261224-022`（`DEL-074`）
- 阶段基线记录：`.project-execution/stages/2026-12-24_tools-normalization/baseline/STAGE12-0_BASELINE_V2_TOOLS_NORMALIZATION.md`
- 历史基线记录（保留）：`.project-execution/stages/2026-12-24_tools-normalization/baseline/STAGE12-0_BASELINE_TOOLS_NORMALIZATION.md`（`DEL-065` V1）
- 项目级基线索引：`.project-execution/project-management/BASELINE.md`

## 纳入基线的治理交付物（当前权威版本）

| Deliverable ID | Version | Relative Path（相对 `.project-execution/stages/2026-12-24_tools-normalization/`） | SHA-256 |
|---|---|---|---|
| DEL-052 | V1 | `decisions/STAGE12-0_DECISION_RECORD_TOOLS_NORMALIZATION_SCOPE.md` | `699d6c31fc33e32d47424436a3aae1372599f8ad4a453578eb95eb6271fca99e` |
| DEL-053 | V3 | `discovery/STAGE12-0_DISCOVERY_TOOLS_NORMALIZATION.md` | `bef13799dee2dc1a25fa027c0579369d14df5ad16297920bef88f185a0d74bf1` |
| DEL-054 | V7 | `design/STAGE12-0_DESIGN_TOOLS_NORMALIZATION.md` | `22b0bd46ef4721e25f2b978252ccbe05d8bac557e6cd1c4138ee0bef93cac0be` |
| DEL-055 | V6 | `test-plans/STAGE12-0_TEST_PLAN_TOOLS_NORMALIZATION.md` | `22caab571bc7b026625242aa07305f5b7e5d768b6efd969a1407b67433aa6f6d` |
| DEL-056 | V1 | `review-reports/STAGE12-0_DESIGN_REVIEW_TOOLS_NORMALIZATION.md` | `b7c988bd0cabbe51bf29512d9ba005ad7b9ee6b6f2932287e02b63f4ae0c7caf` |
| DEL-057 | V1 | `review-reports/STAGE12-0_DESIGN_REVIEW_TOOLS_NORMALIZATION_ROUND2.md` | `923f04c112363ccb8e04bd8ddde70b9169789c6f3e407a855529d630e9f48461` |
| DEL-058 | V1 | `decisions/STAGE12-0_DECISION_RECORD_12_0A_APPROVAL_AUTH_V1.md` | `7dd4357bf4385390cdf4507ba732722ee81da40a2ac773a26cb6aece29d4972c` |
| DEL-059 | V1 | `implementation-reports/STAGE12-0_IMPLEMENTATION_REPORT_TOOLS_NORMALIZATION.md` | `7ae6bf35ed3162a8f3e6357e23681edd6a97cc4b7b2c3ccbec1acbab745451a6` |
| DEL-060 | V1 | `test-reports/STAGE12-0_TEST_REPORT_TOOLS_NORMALIZATION.md` | `c3e429743d2457213f36daee17d7860e1d0cf1e3c5fc7c848bbfc6caa911b870` |
| DEL-061 | V1 | `review-reports/STAGE12-0_IMPLEMENTATION_REVIEW_TOOLS_NORMALIZATION.md` | `f42225422b983d1dcdc9c579e6a2574fc1059311f014996e86d28d02d6aee654` |
| DEL-062 | V1 | `decisions/STAGE12-0_DECISION_RECORD_ACCEPTANCE_V1.md` | `c74a96620278c4b01e0b664dd96c1f15a11efe61ee6d56d5887fe7969a9af346` |
| DEL-063 | V1 | `acceptance/STAGE12-0_ACCEPTANCE_TOOLS_NORMALIZATION.md` | `88c5984e78bb0d7fe54d7699e90de37fcd3adb5421c4d4e514a51f5570356e65` |
| DEL-064 | V1 | `decisions/STAGE12-0_DECISION_RECORD_BASELINE_COMMIT_V1.md` | `5d3a82ce3eb7b12e753b605f6a81d0129e80d686a0f8d712a82911ae2dca9a0a` |
| DEL-065 | V1 | `baseline/STAGE12-0_BASELINE_TOOLS_NORMALIZATION.md` | `45c4f700346610243b34dc600b2fd47d059725b4ebba1094802473a971acf3c5` |
| DEL-066 | V1 | `review-reports/STAGE12-0_DESIGN_REVIEW_12_0B_NESTING_ROUND3.md` | `433826665a9aa518ac68d9257a13ed9302284fd1ec500654d31ce97fa63d2bcf` |
| DEL-067 | V1 | `review-reports/STAGE12-0_DESIGN_REVIEW_12_0B_NESTING_ROUND4.md` | `cb40281f07d342e9a0e82dea840a0b70d1647a825e687d9cdc4a32d63a046f13` |
| DEL-068 | V1 | `decisions/STAGE12-0_DECISION_RECORD_12_0B_APPROVAL_AUTH_V1.md` | `ca37b0fc06b17df9e24fdc137fca4268b9a1c36f266004129f913a001ff8c384` |
| DEL-069 | V1 | `implementation-reports/STAGE12-0_IMPLEMENTATION_REPORT_12_0B_NESTING.md` | `832df2a74da87a36069108e1a948a6ae9604e46fb1d070a1070977492b30ca9b` |
| DEL-070 | V1 | `test-reports/STAGE12-0_TEST_REPORT_12_0B_NESTING.md` | `30ae807e2910519739470e5bab429ae3cc8a9c135ccc61a78f79920855a11067` |
| DEL-071 | V1 | `review-reports/STAGE12-0_IMPLEMENTATION_REVIEW_12_0B_NESTING.md` | `3964cb25ffd62aa7213f463059f1178188b53ecb3e8499ef2b453ba162fdbb35` |
| DEL-072 | V1 | `decisions/STAGE12-0_DECISION_RECORD_12_0B_ACCEPTANCE_V1.md` | `1765c551b3a005cce8e051970288aeb09a5dd47c93877152ed0b1ba7a7cf5534` |
| DEL-073 | V1 | `acceptance/STAGE12-0_ACCEPTANCE_12_0B_NESTING.md` | `d6187b58e8f4d8e4903741fe593bf8e4d2637fbad22f49e5af857d3d0d9e1466` |

## 纳入基线的代码/测试/数据/CHANGELOG 快照（当前工作区完整内容）

| 文件 | SHA-256 |
|---|---|
| `internal/server/tool_registry.go` | `f86ea3793fdb2a9c7bba05b7cbe39def59625f0ab565e8a711049d193f6b4d0d` |
| `internal/server/tool_registry_test.go` | `9bac56f9f23c7a3d13874f8b9b23a5d531f0ddb1c9bc64c4fde7cc7b47b75384` |
| `internal/server/testdata/tool_registry_baseline.json` | `08017c983bf9282d82b5d211609bf32f5bfd4496694fd287b60d23ccd127b1da` |
| `internal/server/aitools.go` | `1fa0f5ae204fb1237ebd627bbddc51426a8709cfb60ee46d8cbb6462c8f56eb8` |
| `internal/server/aitools_mcp.go` | `9b8c0e6dd0e324d8c87dab734deba9444a8419bfdbc2e184667c679b3281b1f5` |
| `internal/server/aitool_alias.go` | `9ad0518fdbc918f8ebaa2eafc7758d8d72d4d7004fa96d7b55954d4fe5260f34` |
| `internal/server/ai.go` | `b9e8b98bbd6ae0f57585e8c5cbb34a73f14c903e39a3cf32791f61bf7cb01fe2` |
| `internal/server/pipeline.go` | `fc16fd0cf92543ca9ece89d63081fa479bf38ac358965c3d0808e4eb84926011` |
| `internal/server/pipeline_http.go` | `5b81ab469869b8aeca142e877ddab7c6b66ac05030a57265f3c704a49ec648ef` |
| `internal/server/aijob_target.go` | `338114f2a4580cf81ca9a757e015b64a0a0edb32152cd3799fb91445fd5dd1ff` |
| `internal/server/aijob_agent.go` | `c8d385d7bc1226291d7e5650d27e8e7657ab2f1ae9925947f76c005bcc321d2c` |
| `internal/server/aijob_exec.go` | `92dd72fbaeda4e67a50a10f5cbfd63e31929f65e4417f4f7e5e1ba9e5ca33449` |
| `internal/server/mail_advice.go` | `244e30f4ac1c3792b86170c2fcf7ffbe54cdf3e8f9b3464e6622000be5004e4a` |
| `CHANGELOG.md` | `b7cb65415092be7312b9ebb69d1e0a3a08872b4ecf3b7dc1a23054b00dd72bf8` |

- 未纳入：既有未提交前端桌宠改动、`stage12-1` 文档。

## 已知项与规则

- 已接受已知项：12-0a IR-NB-01~04（`DEL-061`/`DEL-063`）；12-0b IR12-0B-01~08（`DEL-071`/`DEL-073`）。
- 冻结后纳入产物不得原地改写或删除；后续变更按增量修订并记录，重要变更形成新基线（`BASELINE-STAGE12-0-V3`）。
- 本基线不构成 Push 或部署授权；`Push`/部署需另行单独授权。
