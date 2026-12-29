# Project Execution Report — P2-3 Runtime Plugins

## 1. Run identity

- Report ID：`EXEC-2026-12-29-P2-3-RUNTIME-PLUGINS`
- Task：P2-3 详细设计、实施、测试、实施审查
- Date/time (source / availability)：`2026-12-29`（会话日期；具体时刻 `UNAVAILABLE`）
- Project / repository：`/data/workspace/workbench`（`main`，未提交工作树基于 `f241ceb`）
- Skill version：`project-execution`（版本 `UNAVAILABLE`，§8）
- Host / version：`UNAVAILABLE`
- Model / provider / version：`Tencent Hunyuan Hy`（版本 `UNAVAILABLE`）
- Branch / commit before → after：`f241ceb` → 未提交（验收后另行授权 commit/push）
- Process level / mode / risk：`Full` / `FLEXIBLE`（用户「授权 P2-3 实施与测试」）；风险：全局工具目录注入、权限清单、MCP 审批推导
- Authorization reference(s)：`DEL-240`/`DEC-20261229-012`（设计启动）、`DEL-244`/`DEC-20261229-013`（实施与测试）；设计审查 `DEL-242`/`DEL-243`、实施审查 `DEL-247`~`DEL-249`

## 2. Executive summary

- Status：`COMPLETED`（已验收、基线冻结、提交推送；用户已确认部署，revision `8827abd`, `:8001`）
- Outcome：迁移 `000037`、`internal/plugin`、SQLite Store、全局 `LoadEnabledPlugins` 与逆序清理落地；实施审查 `DEL-249` PASS（0 阻断）。
- Main deliverables：封闭权限清单与声明式 MCP 工具贡献、故障隔离与 `NeedApproval` 真实 MCP 推导、10.1 模板测试报告 `DEL-246`、本执行报告。
- Important limitations / decisions needed：仅全局 `(0,0)` 插件作用域；用户已确认部署（未指定 commit/revision 与具体环境，未做线上验证）。

## 3. Scope and acceptance

| Requirement / acceptance criterion | Result | Evidence |
|---|---|---|
| 设计独立审查 | PASS | 2 轮 FAIL→V2 `DEL-243` CONDITIONAL PASS（0 阻断） |
| 迁移 000037 / E2E 摘要 37（74/37/37） | PASS | `internal/db` digest/baseline/E2E 与烟测 schema=37 |
| 封闭权限白名单/双向精确相等/checksum | PASS | `internal/plugin/manifest_test.go`、`service_test.go` |
| 故障隔离、审批不可伪造、逆序清理 | PASS | `internal/server/plugin_adapter_test.go`（含多 MCP server 回归） |
| 实施独立审查 | PASS | `DEL-249` PASS（0 阻断；I-01 代码与回归证据均已关闭） |
| 线上部署 | PASS（用户确认） | 用户终端 `make run` 输出：Build Revision `8827abdd8ff0b69694d6599e3501e6f8d3468d7f`、Build Time `2026-12-29T07:13:12Z`、监听 `:8001`；未做额外线上验证 |
| HTTP/UI 入口、用户级插件 | NOT COVERED | 不在 P2-3 范围 |

- Scope changes and approvals：无；P2 全部三个切片设计/实施完成。
- Assumptions / unknowns：线上生产库升级演练、并发注册竞争未压测。

## 4. Changes and execution

- Files created / modified (verified diff)：新增迁移 000037 对、`internal/db/plugins{,_test}.go`、`internal/plugin/{manifest,plugin,service}{,_test}.go`、`internal/server/plugin_adapter{,_test}.go`；修改 `internal/server/{tool_registry,app,server}.go`、`internal/db/{e2e_schema_digest,e2e_bootstrap,migration_baseline_test}.go`、`CHANGELOG.md`、治理文档。
- Significant actions：2 轮设计复审、3 轮实施复审、摘要重算、烟测。
- Key decisions：全局 `(0,0)` 作用域；`NeedApproval` 由真实 MCP server/工具推导；封闭 `{"mcp.call"}` 权限；`dbPluginStore` 包装避免 `*DB.Get/List` 冲突；`app.OnClose` 逆序清理。
- Failures / retries / rework：实施期修复 `Access` 反转、重名检查、annotations 类型；实施审查 I-01 多 MCP server 发现与回归证据分两轮闭环；N-01~N-09 非阻断。
- Unresolved blockers / side effects：无。

## 5. Verification

| Check / command | Actually run? | Exit status | Result | Evidence reference |
|---|---|---|---|---|
| 全量相关 `go test -tags sqlite_fts5`（14 包） | YES | 0 | PASS | `DEL-246` 与整改后复测表 |
| `-race` 核心用例（plugin/db/server） | YES | 0 | PASS | 同上 |
| `go build` / `go vet` | YES | 0 | PASS | 同上 |
| 临时二进制启动烟测（port 18090） | YES | 0 | PASS（`/` 200、`/api/userinfo` 401、schema=37、`plugins` 存在） | 实施/测试记录 |

- Diff reviewed：`YES`（`DEL-249` 独立审查）
- Revision tested：当前未提交工作树
- Untested areas / residual risk：见 §3 NOT COVERED 与 `DEL-246` §7。

## 6. Resource and host telemetry

| Metric | Value | Availability | Source / notes |
|---|---|---|---|
| Input / Output / Total tokens | — | `UNAVAILABLE` | 宿主未暴露 |
| Tool calls / Elapsed time | — | `UNAVAILABLE` | 宿主未提供计数/时间戳 |
| Retries | — | `PARTIAL` | 设计/实施审查轮次见 §4 |
| References loaded | `SKILL.md`、`templates/execution-report.md`、`templates/test-report.md` | `AVAILABLE` | 实际读取 |
| Context/reference bytes | — | `UNAVAILABLE` | 未测量 |

## 7. Quality and learning

- Quality assessment：`NOT_RATED`
- What worked：回归证据被独立审查严格把关并补强；I-01 闭环。
- What failed / was missed：多 MCP server 发现与回归夹具区分度首版不足。
- Learning candidates：LC-002（设计前置契约清单）与新增「多实例/多数据源回归夹具必须能区分实例，旧实现应失败」候选；`PENDING`。
- Persistent knowledge updated? `NO`。

## 8. Final handoff

- Deliverables and locations：阶段目录 `.project-execution/stages/2026-12-29_runtime-plugins/`；本报告 `.project-execution/reports/2026-12-29_p2-3-runtime-plugins.md`。
- User action / decision required：部署 revision 已精确记录；是否进入 P3。
- Recommended next step：验收通过后 commit/push，再决定部署或进入 P3 详细设计。
- Report limitations：仅宿主可见证据，未做 token/耗时测量，非独立质量评分。

## 变更记录

- V1（2026-12-29）：初版，记录完成、验收与提交前状态；线上部署记为 `NOT COVERED`。
- V2（2026-12-29）：用户确认已部署；将线上部署更新为 `PASS（用户确认）`，revision 记录为 `8827abdd8ff0b69694d6599e3501e6f8d3468d7f`（`8827abd`）（终端 `make run`, `:8001`），同步 `STAGES.md`/`BASELINE.md` P2-3 部署栏；未改动任何冻结阶段基线快照。
