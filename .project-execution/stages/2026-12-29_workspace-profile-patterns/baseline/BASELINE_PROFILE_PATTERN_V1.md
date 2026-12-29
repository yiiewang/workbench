# Workspace Profile 与渐进式固化（P2-2）基线记录（BASELINE-PROFILE-PATTERN-V1）

## 首屏摘要（面向人）

- **一句话结论**：`BASELINE-PROFILE-PATTERN-V1` 冻结 P2-2 已验收交付：`workspace_profiles`、`internal/profile`、`internal/pattern`、只读模式识别与最小 chat 网关接入；E2E schema 36。
- **当前状态**：`FROZEN`；已授权 commit/push（本阶段未部署）。
- **关键要点**：设计 V5 经 5 轮审查 `DEL-230` CONDITIONAL PASS；实施审查 `DEL-235` PASS（0 阻断）；用户验收 `DEL-236`/`DEL-237`。
- **未决问题 / 风险**：线上 `:8001` 运行 `42fd120`（schema 33），部署本阶段需执行迁移 34/35/36；HTTP/UI 与 P2-3 未实施。

> 文档类型：`BASELINE`
> Deliverable ID：`DEL-239`
> Stage：`2026-12-29_workspace-profile-patterns` / Task ID：`TASK-001`
> 日期：2026-12-29

## 基线元数据

- Baseline ID：`BASELINE-PROFILE-PATTERN-V1`
- Project / Stage：Workbench / `2026-12-29_workspace-profile-patterns`（P2-2）
- 冻结日期：2026-12-29
- 基线状态：`FROZEN`
- E2E schema：`36`（Entries 72、UpFiles 36、Bytes 35090）
- 用户验收：`DEC-20261229-010`（`DEL-236`）/ `DEL-237`
- 基线/提交/推送授权：`DEC-20261229-011`（`DEL-238`）；本阶段未部署

## 纳入基线的代码/测试/迁移快照

| 文件 | SHA-256 |
|---|---|
| `internal/db/migrations/000036_workspace_profiles.up.sql` | `fdd7b3e52f43ed70f56f4bd45cf651d35d686d6807eddd9578b41fef17001b74` |
| `internal/db/migrations/000036_workspace_profiles.down.sql` | `ca1847c7c1a240df31685f170e4375e7161e7130a05f4fc5dfb6bed4662b9c45` |
| `internal/db/workspace_profiles.go` | `f2dd68f1d81438d30aef1b04b1e2bfee8e2bd851ed037325db9aaede2a19831f` |
| `internal/db/workspace_profiles_test.go` | `8627f546f981eb6b4a9ad69b862f9bd68662dc8b46abe38b2c9d484b158daa8e` |
| `internal/db/execution_events_read.go` | `5e79e46e103dfa671a232c83b46e10b8ce9a7cd69b2acd39318c1b78848e3b27` |
| `internal/db/e2e_schema_digest.go` | `30dc41295720cb06f522e7ae6ad83a0af1b5b7986e948e9a997f4d0579172ff0` |
| `internal/db/e2e_bootstrap.go` | `e53e38020ea6bf554286e7cb9a2c458d0dcf94d220322c22a920ac9babd4ceb9` |
| `internal/db/migration_baseline_test.go` | `2479999c6439770f1f6416c9ac6ee6f3fd05d5caabded41f3edd776b439d6324` |
| `internal/profile/service.go` | `e3c5aaf04e2bcbc77a891514c30f7fc2ff5003f6e77acb78123c3754d172f4e8` |
| `internal/profile/profile.go` | `f097442c5b68e07cbfc73152a697f9026ed7e83477d55be22aaf5f90cb8f2ae6` |
| `internal/profile/service_test.go` | `4437b1356de40cf38253adf1d5e868e9c392cc995d91b72ed0481d938d8edb2e` |
| `internal/pattern/pattern.go` | `eb520be08f89e91a515db24994387e15f9f081237654558032fb477a36e1c715` |
| `internal/pattern/pattern_test.go` | `0911f7ef8831f892dd39cda4b19d626fe765eff8d6ecec0502d5b9cd8678d161` |
| `internal/server/profile_adapter.go` | `fee0aabda9b698d00efae05a3c1a194da42038c4d8e7389c3314ac178208279a` |
| `internal/server/profile_adapter_test.go` | `32731a1ef0eeb23ebcb7b3ae7f7055f5ba6aa561137bf4ec789bea368a3f5949` |
| `internal/server/pattern_adapter.go` | `fa835ccfb115c29b2aa8258a1966777926849c2049d29db3472610b1f38d4560` |
| `internal/server/pattern_adapter_test.go` | `8c93665bf49d8990267b054c00926f923ed08cfaa0d0e8aeaf6d85326334f7f2` |
| `internal/server/aichat.go` | `f31aec568c9fc10b07565710c1245a8b30079e02b0906adc5b4cf0e7d96e9028` |
| `internal/server/app.go` | `e635d2fea6a4842721724280ae4eb84a8612051b3886f1dd6434a38d4ec8b7cf` |
| `internal/server/server.go` | `4b1f7084b8afee2600dc9f13f018c9a9c2ac9064903f79e762915885b20da4b2` |
| `CHANGELOG.md` | `df7e249961112699e55c391e982f85a710d20f73f20581acb1a25f0ecb6bb613` |

## 纳入基线的治理文档

| 文件（相对 .project-execution/stages/2026-12-29_workspace-profile-patterns/） | SHA-256 |
|---|---|
| `MANIFEST.md` | `2121db1e235cd806a84936412d8ea9eca622f62ac0152845e0986d1131de7c85` |
| `acceptance/ACCEPTANCE_PROFILE_PATTERN.md` | `a8d2e2533ac0141155b2098037425e5ca9680b125e9adcba218636b1fb351de1` |
| `decisions/DECISION_RECORD_PROFILE_PATTERN_ACCEPTANCE.md` | `e42389826b437b1d698e15036b881e2c757d744d3dc3fbc854f463db9a8fb16d` |
| `decisions/DECISION_RECORD_PROFILE_PATTERN_BASELINE_COMMIT.md` | `4cc2ffec5e9371b4d8a77903ff058138a75704874097d8284a4d139bec73c1a2` |
| `decisions/DECISION_RECORD_PROFILE_PATTERN_DESIGN_SCOPE.md` | `372ef2727225afe192a1c1a0df4e7fd625635f41fe5eeb977da4913e5deebf7f` |
| `decisions/DECISION_RECORD_PROFILE_PATTERN_IMPL_AUTH.md` | `793c7577cd0289c500cb473eb82624145f9640e223f436fa57cec80338b6abbe` |
| `design/DESIGN_PROFILE_PATTERN.md` | `d0067ff741f5934466f8f802ae76e92188a904f3cbf6b837d14e4b184ddfb4a4` |
| `implementation-reports/IMPLEMENTATION_REPORT_PROFILE_PATTERN.md` | `b12b7b89a058729a1c0a3dd55d297547c3f645305c6512719cb739becadb9302` |
| `review-reports/DESIGN_REVIEW_PROFILE_PATTERN.md` | `48212456da1a9242b25a2982be8addf0300dfc58e388f8b28dffd11c83cdc936` |
| `review-reports/DESIGN_REVIEW_PROFILE_PATTERN_ROUND2.md` | `497c788544fe6f2584a6fcf5f28d6a159c773b6d52141bedbc7a1dbe674f8c74` |
| `review-reports/DESIGN_REVIEW_PROFILE_PATTERN_ROUND3.md` | `f9ae0d4bbc1389c6c43ec1aae1ee40986128b63df5fe73a97604d96ea55bfa36` |
| `review-reports/DESIGN_REVIEW_PROFILE_PATTERN_ROUND4.md` | `f9e52255bfcca618f9f93fe555672ea1b5d01c58fb491e7d4e0b41ff8287a14d` |
| `review-reports/DESIGN_REVIEW_PROFILE_PATTERN_ROUND5.md` | `d5a167e2eb782355843d21e043fc43a398236f1bbbe8b7c6d3afdeb21d2b5c0f` |
| `review-reports/IMPLEMENTATION_REVIEW_PROFILE_PATTERN.md` | `e82b47b4edc0247cae42585d7c505b5fcfd91c122fa721b41567c69befb4b067` |
| `review-reports/IMPLEMENTATION_REVIEW_PROFILE_PATTERN_ROUND2.md` | `67057225baab5e3f0a067a0d8c50c31a551ed6163fd20525f2b26ca498f00672` |
| `test-reports/TEST_REPORT_PROFILE_PATTERN.md` | `993ea58a6c061bbd9844e80d360cf54d042c622348ed38a36d6793b0b3f51650` |

## 已知项

- 已接受非阻断：实施审查 N-01~N-10（见 `DEL-234`/`DEL-235`），测试缺陷 TD-001~TD-003（见 `DEL-233`）；
- 后续：HTTP/UI 生命周期入口、P2-3 运行期插件；
- 冻结后不原地改写纳入产物；后续变更形成新基线。
