# Workspace/Artifact 元数据（P0-S3）基线记录（BASELINE-WORKSPACE-ARTIFACT-V1）

## 首屏摘要（面向人）

- **一句话结论**：`BASELINE-WORKSPACE-ARTIFACT-V1` 冻结 P0-S3 已验收交付：迁移 `000033`、`internal/workspace`、`workspace.Store/TaskFiles` 实现、`workspace_artifacts.enabled` 配置、Server 影子索引埋点与测试。
- **当前状态**：`FROZEN`；已授权 commit/push（未部署、未打 tag）。
- **需要你做什么**：如需部署或进入 S4/P1 请告知。
- **关键要点**：设计 V4 经 3 轮独立审查 `DEL-139` CONDITIONAL PASS；实施/测试 `DEL-141`/`DEL-142`；实施审查 `DEL-143` CONDITIONAL PASS（0 阻断，N 补强完成）；用户验收 `DEL-144`/`DEL-145`。
- **未决问题 / 风险**：非阻断 N-01~N-05 已补强/接受；存量文件不回溯、`run_code` 等写路径未覆盖（S4 收口）；事件/元数据归档与完整审计能力未在 S3 实现。

> 文档类型：`BASELINE`
> Deliverable ID：`DEL-147`
> Stage：`2026-12-25_workspace-artifact` / Task ID：`TASK-001`
> 日期：2026-12-25

## 基线元数据

- Baseline ID：`BASELINE-WORKSPACE-ARTIFACT-V1`
- Project / Stage：Workbench / `2026-12-25_workspace-artifact`（P0-S3）
- 冻结日期：2026-12-25
- 基线状态：`FROZEN`
- 设计批准/实施授权：`DEC-20261225-012`（`DEL-140`）
- 用户验收：`DEC-20261225-013`（`DEL-144`）/ `DEL-145`
- 基线/提交/推送授权：`DEC-20261225-014`（`DEL-146`）；未部署

## 纳入基线的代码/测试/配置快照（提交前计算）

| 文件 | SHA-256 |
|---|---|
| `internal/db/migrations/000033_workspace_artifacts.up.sql` | `e8faced5d639d302d26ae8fba902bc979939568d1bf5dde9f304d023e74af656` |
| `internal/db/migrations/000033_workspace_artifacts.down.sql` | `435cd71c76ba262a90484503db238c8bb26cf0dbdb30333a3eea36b010ea509f` |
| `internal/db/workspace_artifacts.go` | `c012851f9305ce74c43db34b9045711679e3dfb8eed85cbbfc23ed16c523ecd2` |
| `internal/db/workspace_artifacts_test.go` | `e77af232afb1bb67702b12604ebfd4ea836e426da5bc03212963e6dae70f7c91` |
| `internal/db/e2e_schema_digest.go` | `1583d95a33a6a2e013d6abd4f20dba6a19a990f8237f7a352458cec40e7e5422` |
| `internal/db/e2e_bootstrap.go` | `eba096caa20b01efaa6a2b8804b9a27b317d53e64400503444d3829e076f50f5` |
| `internal/db/e2e_schema_digest_test.go` | `705558f5ae791dab66a5ad9c9488f3cd840b6eedfc2868e750e0ac8895960596` |
| `internal/db/migration_baseline_test.go` | `c2a012b10e715f209cd77d2178394b087eaa25ff3b4ef819bf1a8f9796497bdd` |
| `internal/workspace/workspace.go` | `eeee75be0992ae10cc2a3a55f858a75dd549ad38f2909de937901bffbd632b86` |
| `internal/workspace/service.go` | `e77d963ebdc2210745680690a4aa71647cc5474c5d59d77f4e104dc38fdaf598` |
| `internal/workspace/workspace_test.go` | `5fe3f4dab9eef61d4fe7469bc1135d11962f2215023c7e59bf91bbed175da9e7` |
| `internal/workspace/service_test.go` | `dfe1641cfb44c18b7fbef1b4d7c290258f5d2d19bf1d17011e442fe5e192dd30` |
| `internal/server/workspace_artifacts.go` | `6d019f922c05b58824902052b9273b38b2ab290f5842e9f4e72fbb6878a5b56f` |
| `internal/server/workspace_artifacts_test.go` | `8664d7cafb940a3e3f5a1a715d987455cd2587e1689392cb666e860ce5149b51` |
| `internal/server/server.go` | `011faf2d8464a44f56ba0ab2e2cf9534942903f6dc24051ed35dadd77d6980da` |
| `internal/server/app.go` | `5d2d836d37e449eee53a5e224996053a7f21ee00eb0a867e568fa218f43e943a` |
| `internal/server/execution_shadow.go` | `8df8b53f2d5cce7601c5103c4f03eceae2b34c21b8e51ffc5ac9ad004ab1961b` |
| `internal/server/pipeline.go` | `2c2d96b84b20990ee3d932a569542c8d1b4a11a6498129fed29b99ded59b0dd9` |
| `internal/server/aichat.go` | `e3ad6cb0fe53b81b038e76df3fe355185752f280d5db679c222ad53cb24535bc` |
| `internal/server/aitools.go` | `99ab196255df0421dba3928820bc94416e1f66a0bbda700737631e47aea7a004` |
| `internal/server/upload.go` | `c75952f0eb41be6821facb06a782e0d69f8758d1b55dc6d558d1d7d40b60cb2d` |
| `internal/server/fsops.go` | `d20c85b0f593fd6fd4f677d6470e27263244e285eb864697139326d58047a758` |
| `internal/config/config.go` | `02d011211fd1727f75098278ea20cc095be98e63c665cd31bf049b07269113d3` |
| `internal/config/config_test.go` | `5e056af87f5f559f4b93865a5eb51b18130b541bd7b394adc183033b05003613` |
| `config.yaml` | `a1b42cc85d589c726ac6dbbf435a5730e7f9ad35669ddebb27f6305bb2b200d3` |
| `CHANGELOG.md` | `2008aa503c4d34f1f37f3869de61788b9af94a289e727f9bef8d80568cccf505` |

## 纳入基线的治理文档

| 文件（相对 .project-execution/stages/2026-12-25_workspace-artifact/） | SHA-256 |
|---|---|
| `MANIFEST.md` | `48ddaeb4be25cf29fd473d721ede766e47ea1777242691713424b0fc86e08710` |
| `acceptance/ACCEPTANCE_WORKSPACE_ARTIFACT.md` | `d7c86314e53bff3cfc504ccf0a1a15851c17bb3b68aee715d2bd94023be4e326` |
| `decisions/DECISION_RECORD_WORKSPACE_ARTIFACT_ACCEPTANCE.md` | `ef475467424b2f9531f9105658aab5fcb5b822f3b0f06e92786d4f5b84bffffa` |
| `decisions/DECISION_RECORD_WORKSPACE_ARTIFACT_BASELINE_COMMIT.md` | `9f7daf95ca14d07f5f391c8517729afe0e4e09ad870312914d1c91dce6274104` |
| `decisions/DECISION_RECORD_WORKSPACE_ARTIFACT_DESIGN_SCOPE.md` | `507918b363beb97d0c41ca8de0fc6669562c2e8741a10957cb9813bd11613c7f` |
| `decisions/DECISION_RECORD_WORKSPACE_ARTIFACT_IMPL_AUTH.md` | `ee0a52ef427b1db28ab6feaa41c285f75bba6cd33ef5223c299282379b8bdf7a` |
| `design/DESIGN_WORKSPACE_ARTIFACT.md` | `b4443e437b2eabaa91699dee3bdec592311012f4f4a43cc725278f3ce3789440` |
| `implementation-reports/IMPLEMENTATION_REPORT_WORKSPACE_ARTIFACT.md` | `5989b311c7a8e82924c87e3bf3b55386a75afc3528def09a599153e8bc64edea` |
| `review-reports/DESIGN_REVIEW_WORKSPACE_ARTIFACT.md` | `27f1108c0671343a23cff5e844875f02a8e13058c89361dc83c5f332fa7023ac` |
| `review-reports/DESIGN_REVIEW_WORKSPACE_ARTIFACT_ROUND2.md` | `423388fe8b6ff3c438cadacca6011799671735e370d24e9771a3d04aba279ee1` |
| `review-reports/DESIGN_REVIEW_WORKSPACE_ARTIFACT_ROUND3.md` | `adc28270b9ce552149dbe181c5df33646c64c20bb15bd0da6ea546f0575edeff` |
| `review-reports/IMPLEMENTATION_REVIEW_WORKSPACE_ARTIFACT.md` | `e6fae6d95284c4d70a6fba02249856ec020f20570f3ea6e5419d6c423a76754e` |
| `test-reports/TEST_REPORT_WORKSPACE_ARTIFACT.md` | `f2e1dc0c33239c36aaee90e0c3c74dd677a4fcc0b0b41db658ea3761af5ed015` |

## 已知项

- 已接受/已补强：实施审查 N-01~N-05（级联删除、并发 EnsureDefaultWorkspace、禁用/failing Store 隔离、realpath 硬化、source 边界等）；
- 未执行：真实模型/浏览器端到端、线上部署、存量文件回填、事件/元数据归档与完整审计能力（S3 非目标）；
- 冻结后不原地改写纳入产物；后续变更形成新基线。
