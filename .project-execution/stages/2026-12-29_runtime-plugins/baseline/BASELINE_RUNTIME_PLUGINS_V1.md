# 运行期插件机制（P2-3）基线记录（BASELINE-RUNTIME-PLUGINS-V1）

## 首屏摘要（面向人）

- **一句话结论**：`BASELINE-RUNTIME-PLUGINS-V1` 冻结 P2-3 已验收交付：全局声明式 MCP 工具插件、封闭权限清单、故障隔离与逆序清理；E2E schema 37。
- **当前状态**：`FROZEN`；已授权 commit/push（本阶段未部署）。
- **关键要点**：设计 V2 经 2 轮审查 `DEL-243` CONDITIONAL PASS；实施审查第 3 轮 `DEL-249` PASS（0 阻断）；用户验收 `DEL-250`/`DEL-251`。
- **未决问题 / 风险**：线上 `:8001` 运行 `42fd120`（schema 33），部署需执行迁移 34/35/36/37；仅全局作用域、无 HTTP/UI。

> 文档类型：`BASELINE`
> Deliverable ID：`DEL-253`
> Stage：`2026-12-29_runtime-plugins` / Task ID：`TASK-001`
> 日期：2026-12-29

## 基线元数据

- Baseline ID：`BASELINE-RUNTIME-PLUGINS-V1`
- Project / Stage：Workbench / `2026-12-29_runtime-plugins`（P2-3）
- 冻结日期：2026-12-29
- 基线状态：`FROZEN`
- E2E schema：`37`（Entries 74、UpFiles 37、Bytes 35890）
- 用户验收：`DEC-20261229-014`（`DEL-250`）/ `DEL-251`
- 基线/提交/推送授权：`DEC-20261229-015`（`DEL-252`）；本阶段未部署

## 纳入基线的代码/测试/迁移快照

| 文件 | SHA-256 |
|---|---|
| `internal/db/migrations/000037_plugins.up.sql` | `996d08be02d58883ff7285cc988babb2c836982cf410063076cca30bde331661` |
| `internal/db/migrations/000037_plugins.down.sql` | `08d7d8139837f7bb141ddaf34c55e61b41f10e4dd63d49c390efebc22e10a343` |
| `internal/db/plugins.go` | `8439a446924d51ff1f57bb9c74a18dfdbfb3b61ace5c53e2b9d01fca695a4b24` |
| `internal/db/plugins_test.go` | `601bd9c62b95af2f7812a3646264613c4d1115c85890bb8c1b068eea8cce8072` |
| `internal/db/e2e_schema_digest.go` | `93f25dc20b9f61d6a86def71691fb72d1ee05e7022cb9191dffc9eacd1f63ea6` |
| `internal/db/e2e_bootstrap.go` | `7ad0e33fbfbc152d19f7852dff2f41c0f139e2517fada42eaae0afdc423b66a1` |
| `internal/db/migration_baseline_test.go` | `420b444eac8fea6aea6fee053315226449df801a03412a3757a0fd46263f8276` |
| `internal/plugin/manifest.go` | `d6ecd2f5e99ef17737e643794f14b617c4945cc5da7ba9c82a4575e190fb14b6` |
| `internal/plugin/plugin.go` | `b7b23cf1ce7e089b93da83e564b3f8d5f26dcb9d00830036f954e485fdc07bd3` |
| `internal/plugin/service.go` | `2d58b6c10f7a9b15bf4b843ec5bf21a789f3eeaa45a78ecd7debd1588f173b6e` |
| `internal/plugin/manifest_test.go` | `8c5eb1741f3d5ec820829bba3f921a08b85edb8d931d7c84767a091b3ded8e1b` |
| `internal/plugin/service_test.go` | `23e9355ece3bed7aaf7b142ef8379178cc0f09bc1c479c69606aa7cfc561443f` |
| `internal/server/plugin_adapter.go` | `fd2a95868d45e263162273c62bb1997d12c0c10d2245ce5f9ac5231d3d54b697` |
| `internal/server/plugin_adapter_test.go` | `d71cd33b31e696c3c679e927d0dbfa0e775327aa42ae0018da70ec26f00e7ab1` |
| `internal/server/tool_registry.go` | `e65f361f68f8df9824284f11cf1ed7b53082839f4aa12b4376cc90fafc825507` |
| `internal/server/app.go` | `dafac648c7bf42c4bef19b7c54a9b789ec8c5c08cb7b80d4ed442ede60f6b99f` |
| `internal/server/server.go` | `76e0995d2a89d408b73f0c927ed0bbcc1ba08b02481540b9fb2821883e05f2e8` |
| `CHANGELOG.md` | `1572d0b5c08cecc56f69e783712f83fd41fca5f1cf281e81ef5d608f4bd489fc` |

## 纳入基线的治理文档

| 文件（相对 .project-execution/stages/2026-12-29_runtime-plugins/） | SHA-256 |
|---|---|
| `MANIFEST.md` | `5ceff4f3107701c5d43ac436483813eb7de53f2e6119c8ea4a552c2822acfcaf` |
| `acceptance/ACCEPTANCE_RUNTIME_PLUGINS.md` | `5eda207d6c2f2fdd5836ec102edda340186bed0d0ea8ac88d65a87613c6fa7d0` |
| `decisions/DECISION_RECORD_PLUGINS_ACCEPTANCE.md` | `1aaabb0ec27ff349232434faa0cd12ef26343fc4a0fed7e119072f28d9575e0e` |
| `decisions/DECISION_RECORD_PLUGINS_BASELINE_COMMIT.md` | `760cb8431835ac3d35becd6b0f6a5581d46dcdedf0532db15968865d5c57826c` |
| `decisions/DECISION_RECORD_PLUGINS_DESIGN_SCOPE.md` | `4a350a623a2316ec53324d0f6835a29b477397f553df565ddb37cf13ccfebb20` |
| `decisions/DECISION_RECORD_PLUGINS_IMPL_AUTH.md` | `5f1e80cf83f560d3edf8f76b278defaeb81dba21f01c9a9da1cae3bbd454cbd4` |
| `design/DESIGN_RUNTIME_PLUGINS.md` | `ed05a022fec9e3e5b54ab93f09c3b5895cc65652adfa87d4143aa89313656373` |
| `implementation-reports/IMPLEMENTATION_REPORT_RUNTIME_PLUGINS.md` | `0477a64ff234d8e15920c24de4abf462505a7b03f7eabcd14f8fb313d5080d2f` |
| `review-reports/DESIGN_REVIEW_RUNTIME_PLUGINS.md` | `08231a635674ef46cdeacf1062b6e4e9f61093828c06743fba5e3713e4c41625` |
| `review-reports/DESIGN_REVIEW_RUNTIME_PLUGINS_ROUND2.md` | `bb54b41be50d6c0e65c67ffea241edad49987a12177b86eee29f29aa7ccc809f` |
| `review-reports/IMPLEMENTATION_REVIEW_RUNTIME_PLUGINS.md` | `fb22822429cafca8220c60f6a08ecc45467606a0c07f6938b529ebbcdc9a8f77` |
| `review-reports/IMPLEMENTATION_REVIEW_RUNTIME_PLUGINS_ROUND2.md` | `e1ee5968fbb90fff110be2f9eae06c3eedd99f0dacec30eb7a87d65ee14d0429` |
| `review-reports/IMPLEMENTATION_REVIEW_RUNTIME_PLUGINS_ROUND3.md` | `b7a1f9c284c83ea68b24bce09f751e57ffc57480c4931559ce9cc11c4a17e812` |
| `test-reports/TEST_REPORT_RUNTIME_PLUGINS.md` | `af6e873d0e3b6b74efd6684b67b6d73ff68ca138cade4bc040b321c6b5c1bfb5` |

## 已知项

- 已接受非阻断：实施审查 N-01~N-09（见 `DEL-247`~`DEL-249`），测试缺陷 TD-001~TD-003（见 `DEL-246`）；
- 后续：用户级插件隔离、HTTP/UI 与 Provider/订阅贡献、P3；
- 冻结后不原地改写纳入产物；后续变更形成新基线。
