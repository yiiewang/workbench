# 事件与执行日志底座（P0-S2）基线记录（BASELINE-EXECUTION-EVENT-LOG-V1）

## 首屏摘要（面向人）

- **一句话结论**：`BASELINE-EXECUTION-EVENT-LOG-V1` 冻结 P0-S2 已验收交付：迁移 `000032`、`internal/events`、`events.Store` 实现、`execution_log.enabled` 配置、Chat/Pipeline/Job 影子双写、E2E schema 摘要更新与测试。
- **当前状态**：`FROZEN`；已授权 commit/push（未部署、未打 tag）。
- **需要你做什么**：如需部署或进入 P0-S3 另行告知。
- **关键要点**：设计 V6 经 5 轮独立审查 `DEL-125` CONDITIONAL PASS；实施/测试 `DEL-127`/`DEL-128`；实施审查 2 轮 `DEL-129` FAIL → `DEL-130` PASS（0 阻断）；用户验收 `DEL-131`/`DEL-132`。
- **未决问题 / 风险**：非阻断 N-01~N-05 已接受记录；事件归档/保留策略未实现；未执行真实浏览器/前端展示；线上服务未重新构建部署。

> 文档类型：`BASELINE`
> Deliverable ID：`DEL-134`
> Stage：`2026-12-25_execution-event-log` / Task ID：`TASK-001`
> 日期：2026-12-25

## 基线元数据

- Baseline ID：`BASELINE-EXECUTION-EVENT-LOG-V1`
- Project / Stage：Workbench / `2026-12-25_execution-event-log`（P0-S2）
- 冻结日期：2026-12-25
- 基线状态：`FROZEN`
- 设计批准/实施授权：`DEC-20261225-008`（`DEL-126`）
- 用户验收：`DEC-20261225-009`（`DEL-131`）/ `DEL-132`
- 基线/提交/推送授权：`DEC-20261225-010`（`DEL-133`）；未部署

## 纳入基线的代码/测试/配置快照（提交前计算）

| 文件 | SHA-256 |
|---|---|
| `internal/db/migrations/000032_execution_events.up.sql` | `1dbeb831b71a4802f9d091bfded4d2d6f1aaa13dab1c56b738d7040b7307b269` |
| `internal/db/migrations/000032_execution_events.down.sql` | `c8deaded6c1c620641db46813ee4f2e1ba2ef665e0a95391df7faf67bcaf73f3` |
| `internal/db/execution_events.go` | `b2abf9d97c581037441f85442ee4d879771afcad520a85cf69bff771ea78857e` |
| `internal/db/execution_events_test.go` | `bf7dfb6612b933cce986aecab4d490bc0541750881086eb3357ec0ba87a09fc5` |
| `internal/db/e2e_schema_digest.go` | `71976ba46b7b8d66fa7e0d56cc6c347b50cdc88bd05e9da7e56f9ad2020bef32` |
| `internal/db/e2e_bootstrap.go` | `ff4a7a24abf39036a1c7031648238dcc8e55de0467713cfbc5b9e3b8701a6f09` |
| `internal/db/e2e_schema_digest_test.go` | `fd832362a86f88f8e7fae3154feb47c948aee3e6742e840ae2ff6ad655fd3203` |
| `internal/db/migration_baseline_test.go` | `4bbc86036b863b08bdb3cf72d0b6ba0072f8b8a194617f3221438983bf85399e` |
| `internal/events/events.go` | `c6b0f155a6968804bfb3ae23839f8aa75daad94da2d5d1eb1fc1d330e375309c` |
| `internal/events/derive.go` | `e5fb6df024dd25f6c6c64b3149f9cb7d3368708681a23aece186d1e5223f747d` |
| `internal/events/events_test.go` | `2b0a78f54e698436c850eb45d20073fda144eab861c3547e5c8ddef3ba9ca2ad` |
| `internal/server/execution_shadow.go` | `a767295305d1bac780772b746f7347eb5980c3995556740a8fffbc9e5208fd14` |
| `internal/server/execution_shadow_test.go` | `b6ff8de39ba66bba6afb4b1505c1fb1bc06419be7da4d3d61f4732385f5d34f3` |
| `internal/server/aichat.go` | `f779b6f39f981db2bfdffff81ce36bf3afe1692da263c303438e3363d910e37e` |
| `internal/server/ai.go` | `3b32b9df3ee5dc453778a84a1cd4c5a5db9e4011ca15a7d2f0e152e79287da6f` |
| `internal/server/pipeline.go` | `e69df23ba24a2fea4e8dc0294c61ef884608651b8662ae1048911128d024ca33` |
| `internal/server/pipeline_http.go` | `309bb1707dcad6c0768e7cc87ee989f59877de67369e6152555e99b3b1cd445e` |
| `internal/server/aitools.go` | `247357a0b5393adb7435be0440dda479714bbf6f70acef21f541eedd1b2de972` |
| `internal/server/aijob_exec.go` | `59d0e1759d5129dbba8936641c044b7db66e93f2f2a4ffead84019bab8b7bfd5` |
| `internal/server/server.go` | `df4f10ad2396e47f224bb935180e6796023748729f5b6daed531ec1a4802451d` |
| `internal/server/app.go` | `b93421020cfcc39a1a8888b27b260d020113d76731d5abe2f76322087da5486a` |
| `internal/config/config.go` | `766da79c2322b13835f6436a116fef9f68c9cea82fe38b6210997c1b5c98076a` |
| `internal/config/config_test.go` | `bb6909d067c4414670f53800a3e470395781bdac3c714e3e555417c7ee8ec664` |
| `config.yaml` | `6348d802175ae8f3b829ffa02e35769d32b6d4e8e986d7ab85fc70765c1efae3` |
| `CHANGELOG.md` | `962de3309de360fa1ab81162ccc7d919b85c538e314bfa295671728107454b9c` |

## 纳入基线的治理文档

| 文件（相对 .project-execution/stages/2026-12-25_execution-event-log/） | SHA-256 |
|---|---|
| `MANIFEST.md` | `82393b0b7511db06586953e7b9166aee46f451e7856bb77f4fb865e9b6f214a3` |
| `acceptance/ACCEPTANCE_EXECUTION_EVENT_LOG.md` | `cfc7fc8618bdd8b88d8e062914523ff6b55cac0c231a44b5314edcf33de4cfc2` |
| `decisions/DECISION_RECORD_EVENT_LOG_ACCEPTANCE.md` | `a43afe29f637719b4eb6cf7aef70b3cd4a1e9ebad87f880175b54921ddd4a371` |
| `decisions/DECISION_RECORD_EVENT_LOG_APPROVAL_AUTH.md` | `dcd572f689a10131a3142a7b697eb482e286ee0a7380f339708fa43bb29e0a78` |
| `decisions/DECISION_RECORD_EVENT_LOG_BASELINE_COMMIT.md` | `d33dee32f29b53272c8c93876bed653fb9961f34d8b7687e34d8528eb568e4d0` |
| `decisions/DECISION_RECORD_EVENT_LOG_DESIGN_SCOPE.md` | `a7a62cf7bd1ba85b697f7720b4755cc08d4a1fef5db7f8e53fb874a262545605` |
| `design/DESIGN_EXECUTION_EVENT_LOG.md` | `fa82a9b80791a045490d891f584a4c990c8472d5a742078e41d114b991cff4bd` |
| `implementation-reports/IMPLEMENTATION_REPORT_EXECUTION_EVENT_LOG.md` | `233a829733454315754c894c52e1e8744764930b8706350e4db40eb099eafd6a` |
| `review-reports/DESIGN_REVIEW_EXECUTION_EVENT_LOG.md` | `cb27db851377aa534e3935b9f12461b9186f86f9d98be3a7398ff7b4e50df49a` |
| `review-reports/DESIGN_REVIEW_EXECUTION_EVENT_LOG_ROUND2.md` | `0aafa5c581b89fb53d172b674a7f1a36d6d903ba52ff5458a0e36cdd308696e1` |
| `review-reports/DESIGN_REVIEW_EXECUTION_EVENT_LOG_ROUND3.md` | `c40d3b9675921b8338b4418e58417942e252b5ab5dbf5d44c448ebf4e1ee9cf9` |
| `review-reports/DESIGN_REVIEW_EXECUTION_EVENT_LOG_ROUND4.md` | `6e6e1ff03e92fb47d2210318b0254b6c302af18a51a3eda8802c9b5806a9a68d` |
| `review-reports/DESIGN_REVIEW_EXECUTION_EVENT_LOG_ROUND5.md` | `ced89e1b1262e4dd44ef977313c68baed32b17cb8524bec8b760ce0dcd9f71a6` |
| `review-reports/IMPLEMENTATION_REVIEW_EXECUTION_EVENT_LOG.md` | `9c0dbb33ed32f0ec72f11a3c3767b76afc419516186456ae728af3911425f98c` |
| `review-reports/IMPLEMENTATION_REVIEW_EXECUTION_EVENT_LOG_ROUND2.md` | `36e730df4243d1d243df714130abd310b10665a5f1b0d4445aae23a639721724` |
| `test-reports/TEST_REPORT_EXECUTION_EVENT_LOG.md` | `de14b51e4d753442493e81c2745455900ae5f0c1f37d42522e28eaa4d2061dd2` |

## 已知项

- 已接受非阻断：实施审查 N-01~N-05（`canonicalJSON` 边界语义、部分测试覆盖/报告精度、显式 ID UUID 校验、`onStep` 锁内同步写性能、derive 测试文件命名合并）；
- 未执行：真实模型/浏览器端到端、线上部署、事件归档/保留策略（S2 非目标）；
- 冻结后不原地改写纳入产物；后续变更形成新基线。
