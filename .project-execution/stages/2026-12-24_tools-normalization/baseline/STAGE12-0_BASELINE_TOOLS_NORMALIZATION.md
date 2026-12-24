# STAGE12-0 BASELINE：tools 体系规范化 12-0a 基线记录

## 首屏摘要（面向人）

- **一句话结论**：`BASELINE-STAGE12-0A-V1` 冻结 12-0a（tools 纯规范化）已验收产物与代码快照；12-0b 复合嵌套保护**不在基线范围**（设计 FAIL B-01、未实施）。
- **当前状态**：`FROZEN`（对应纳入的 12-0a 产物状态 `BASELINED`）；12-0b 仍待后续。
- **需要你做什么**：如需 Push/部署请另行单独授权；当前无需操作。
- **关键要点**：
  1. 冻结范围：`DEL-052`~`DEL-063` 当前版本 + 12-0a 源码/测试/基线夹具/CHANGELOG；
  2. 证据：`DEL-058` 批准实施、`DEL-060` 测试通过、`DEL-061` 实施审查 PASS、`DEL-062`/`DEL-063` 用户验收通过；
  3. 已接受已知项：IR-NB-01~04（非阻断）；
  4. 12-0b 未纳入、后续需修订设计并复审/授权。
- **未决问题 / 风险**：12-0b 阻断项 B-01 未关闭；本次基线不改变 12-0b 状态。

> 文档类型：`BASELINE`
> Deliverable ID：`DEL-065`
> Stage ID：`stage12-0` / Task ID：`TASK-001`（12-0a）
> 日期：2026-12-24

## 基线元数据

- Baseline ID：`BASELINE-STAGE12-0A-V1`
- Project / Stage：Workbench / `stage12-0`（仅 `TASK-001` / 12-0a 部分）
- 冻结日期：2026-12-24（平台提供日期，具体时刻 `UNKNOWN`）
- 基线状态：`FROZEN`（纳入的 12-0a 产物状态 `BASELINED`）
- 用户验收 Decision Record：`DEC-20261224-018`（`DEL-062`）
- 用户验收记录：`DEL-063`（`ACCEPTANCE/STAGE12-0_ACCEPTANCE_TOOLS_NORMALIZATION.md`）
- 基线冻结/提交授权：`DEC-20261224-019`（`DEL-064`）
- 阶段基线记录位置：`.project-execution/stages/2026-12-24_tools-normalization/baseline/STAGE12-0_BASELINE_TOOLS_NORMALIZATION.md`
- 项目级基线索引：`.project-execution/project-management/BASELINE.md`
- 阶段 Manifest：`.project-execution/stages/2026-12-24_tools-normalization/MANIFEST.md`

## 纳入基线的治理交付物（当前权威版本）

| Deliverable ID | Version | Relative Path | 结果状态 | SHA-256 |
|---|---|---|---|---|
| DEL-052 | V1 | `.project-execution/stages/2026-12-24_tools-normalization/decisions/STAGE12-0_DECISION_RECORD_TOOLS_NORMALIZATION_SCOPE.md` | `BASELINED` | `699d6c31fc33e32d47424436a3aae1372599f8ad4a453578eb95eb6271fca99e` |
| DEL-053 | V3 | `.project-execution/stages/2026-12-24_tools-normalization/discovery/STAGE12-0_DISCOVERY_TOOLS_NORMALIZATION.md` | `BASELINED` | `bef13799dee2dc1a25fa027c0579369d14df5ad16297920bef88f185a0d74bf1` |
| DEL-054 | V5 | `.project-execution/stages/2026-12-24_tools-normalization/design/STAGE12-0_DESIGN_TOOLS_NORMALIZATION.md` | `BASELINED`（仅 12-0a 部分；12-0b 未批准） | `062801a22ba3f10015ac00a7b4e39ed6d83faaee3823a33708ce634fe51e1a8a` |
| DEL-055 | V4 | `.project-execution/stages/2026-12-24_tools-normalization/test-plans/STAGE12-0_TEST_PLAN_TOOLS_NORMALIZATION.md` | `BASELINED`（仅 A 组已执行） | `2b0fbf4d2a06a4cdfd49424c6f3b5cb790027dafaf180fb00118fee93c74bedb` |
| DEL-056 | V1 | `.project-execution/stages/2026-12-24_tools-normalization/review-reports/STAGE12-0_DESIGN_REVIEW_TOOLS_NORMALIZATION.md` | `BASELINED` | `b7c988bd0cabbe51bf29512d9ba005ad7b9ee6b6f2932287e02b63f4ae0c7caf` |
| DEL-057 | V1 | `.project-execution/stages/2026-12-24_tools-normalization/review-reports/STAGE12-0_DESIGN_REVIEW_TOOLS_NORMALIZATION_ROUND2.md` | `BASELINED` | `923f04c112363ccb8e04bd8ddde70b9169789c6f3e407a855529d630e9f48461` |
| DEL-058 | V1 | `.project-execution/stages/2026-12-24_tools-normalization/decisions/STAGE12-0_DECISION_RECORD_12_0A_APPROVAL_AUTH_V1.md` | `BASELINED` | `7dd4357bf4385390cdf4507ba732722ee81da40a2ac773a26cb6aece29d4972c` |
| DEL-059 | V1 | `.project-execution/stages/2026-12-24_tools-normalization/implementation-reports/STAGE12-0_IMPLEMENTATION_REPORT_TOOLS_NORMALIZATION.md` | `BASELINED` | `7ae6bf35ed3162a8f3e6357e23681edd6a97cc4b7b2c3ccbec1acbab745451a6` |
| DEL-060 | V1 | `.project-execution/stages/2026-12-24_tools-normalization/test-reports/STAGE12-0_TEST_REPORT_TOOLS_NORMALIZATION.md` | `BASELINED` | `c3e429743d2457213f36daee17d7860e1d0cf1e3c5fc7c848bbfc6caa911b870` |
| DEL-061 | V1 | `.project-execution/stages/2026-12-24_tools-normalization/review-reports/STAGE12-0_IMPLEMENTATION_REVIEW_TOOLS_NORMALIZATION.md` | `BASELINED` | `f42225422b983d1dcdc9c579e6a2574fc1059311f014996e86d28d02d6aee654` |
| DEL-062 | V1 | `.project-execution/stages/2026-12-24_tools-normalization/decisions/STAGE12-0_DECISION_RECORD_ACCEPTANCE_V1.md` | `BASELINED` | `c74a96620278c4b01e0b664dd96c1f15a11efe61ee6d56d5887fe7969a9af346` |
| DEL-063 | V1 | `.project-execution/stages/2026-12-24_tools-normalization/acceptance/STAGE12-0_ACCEPTANCE_TOOLS_NORMALIZATION.md` | `BASELINED` | `88c5984e78bb0d7fe54d7699e90de37fcd3adb5421c4d4e514a51f5570356e65` |

## 纳入基线的代码/测试/数据快照

| 文件 | SHA-256 |
|---|---|
| `internal/server/tool_registry.go` | `cd7d8c3db900386516911388687e3ab809fffedce97451ab0a97cf565f16150c` |
| `internal/server/tool_registry_test.go` | `623c6acbadf9b0a40418543f3bedb4b50196acf188d210d461d043824497017a` |
| `internal/server/testdata/tool_registry_baseline.json` | `08017c983bf9282d82b5d211609bf32f5bfd4496694fd287b60d23ccd127b1da` |
| `internal/server/aitools.go` | `21b8bffd790d3f90da6d7db3c18c298d0d948b21a061eaa016755a7e72a06068` |
| `internal/server/aitools_mcp.go` | `9b8c0e6dd0e324d8c87dab734deba9444a8419bfdbc2e184667c679b3281b1f5` |
| `internal/server/aitool_alias.go` | `9ad0518fdbc918f8ebaa2eafc7758d8d72d4d7004fa96d7b55954d4fe5260f34` |
| `internal/server/ai.go` | `be3caacfdde14e3ca06c792042d7b4bc40f6afa6bfcdfcaebd509227be7a841e` |
| `internal/server/pipeline.go` | `7f9f88fe968c1ae86f9fab79bf202794b3abfc0417b8d9db293dd3d453b96765` |
| `internal/server/aijob_target.go` | `338114f2a4580cf81ca9a757e015b64a0a0edb32152cd3799fb91445fd5dd1ff` |
| `internal/server/aijob_agent.go` | `08224a47295c8b7afa78beefeee279e8de787bb7e821bba1b0bab80df06cbfba` |
| `internal/server/mail_advice.go` | `244e30f4ac1c3792b86170c2fcf7ffbe54cdf3e8f9b3464e6622000be5004e4a` |
| `CHANGELOG.md` | `9834dcc60be027295fbea6fbd1abe8974bd4878b08e585c54b0d7f0d2cbcd5c1` |

- 代码/测试/CHANGELOG 哈希为冻结时工作区内容快照（未提交前计算）；提交后文件内容不变（仅随本次 Commit 入库）。
- 未纳入：`12-0b` 相关设计与实现、`stage12-1` 文档、既有未提交前端桌宠改动。

## 已知项与规则

- 已接受已知项：`DEL-061` 的 IR-NB-01~04（非阻断，见 `DEL-063`）。
- 冻结后 12-0a 纳入基线产物不得原地改写或删除；如需变更按增量修订并记录 `## 变更记录`，重要变更形成新基线记录。
- 本基线不构成 Push 或部署授权；`Push`/部署需另行单独授权。
- 12-0b 设计仍 FAIL（B-01），未实施、未冻结，参考 `DEL-057`。
