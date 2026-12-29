# Project Execution Report — P1 Capability / Agent Runtime / Streaming / Session-Web Stages

## 1. Run identity

- Report ID：`EXEC-2026-12-29-P1-RUNTIME-STAGES`
- Task：Workbench 目标架构 P1 后续阶段（S4 Capability、S5-1 Runtime/工具管线、S5-2A/B 流式 Runtime、S5-3A/B 双轨校验与 web Provider）及 `/project-execution` skill §8 执行报告
- Date/time (source / availability)：`2026-12-29`（会话日期；具体时刻 `UNAVAILABLE`）
- Project / repository：`/data/workspace/workbench`（分支 `main`）
- Skill version：`project-execution`（SKILL.md 未暴露版本号，`UNAVAILABLE`；§8 Execution telemetry and completion report）
- Host / version：`UNAVAILABLE`
- Model / provider / version：`Tencent Hunyuan Hy`（版本 `UNAVAILABLE`，按 model identity）
- Branch / commit before → after：`336c56f` → `b342b34`（`main` 与 `origin/main` 同步于 `b342b34`；当前工作树另有未提交的 10.1 测试报告增补与本执行报告）
- Process level / mode / risk：`Full` / `FLEXIBLE`（用户逐阶段授权实施与测试；设计独立审查、实施独立审查、验收、基线冻结、commit/push 分门执行）；风险：跨模块重构、SSE/审批/工具权限/会话数据一致性
- Authorization reference(s)：
  - S1/S2/S3 前置基线：`BASELINE-CORE-FOUNDATION-V1`、`BASELINE-EXECUTION-EVENT-LOG-V1`、`BASELINE-WORKSPACE-ARTIFACT-V1`
  - 架构路线认可 `DEC-20261225-002`（`DEL-103`）
  - S4：`DEL-148`/`DEC-20261228-001`、`DEL-152`/`DEC-20261228-002`，验收 `DEL-156`，基线 `BASELINE-CAPABILITY-SEAMS-V1`（`DEL-159`）
  - S5-1：`DEL-160`/`DEC-20261228-005`、`DEL-165`/`DEC-20261228-006`，验收 `DEL-170`，基线 `BASELINE-AGENT-RUNTIME-V1`（`DEL-173`）
  - S5-2A/B：`DEL-174`/`DEC-20261228-009`、`DEL-181`/`DEC-20261228-010`，验收 `DEL-186`，基线 `BASELINE-STREAMING-RUNTIME-V1`（`DEL-189`）
  - S5-3A/B：`DEL-190`/`DEC-20261228-013`、`DEL-195`/`DEC-20261228-014`，验收 `DEL-200`，基线 `BASELINE-WEB-SESSION-V1`（`DEL-203`）
  - 10.1 测试报告增补：用户选择「补全 P1 四个阶段」（`DEC-20261229-003` / `DEL-204`）

## 2. Executive summary

- Status：`COMPLETED`（含一处范围澄清后的补做；已验收阶段与本执行报告/增补已提交推送，用户已自行部署 `42fd120` 至 `:8001`）
- Outcome：P1 四个阶段全部完成设计独立审查、实施、测试、实施独立审查、用户验收、基线冻结与 `origin/main` 推送；线上服务未部署（无部署授权）。
- Main deliverables：
  - 已推送 commits：`9041d19`（S1，早前）、`6df97c8`（S2）、`52080a4`（S3）、`d0efab1`（S4）、`85935cb`（S5-1）、`d1cbe01`（S5-2A/B）、`b342b34`（S5-3A/B）
  - 四份 10.1 模板测试报告增补（`.project-execution/stages/2026-12-2[89]_*/test-reports/*_SUPPLEMENT.md`，`DEL-205`~`DEL-208`）+ 增补阶段 `2026-12-29_test-report-supplement`
  - 本执行报告 `.project-execution/reports/2026-12-29_p1-runtime-and-capability-stages.md`
- Important limitations / decisions needed：需决定是否为增补报告与本执行报告授权 commit/push；如需上线，另行授权部署当前构建。

## 3. Scope and acceptance

| Requirement / acceptance criterion | Result | Evidence |
|---|---|---|
| S4 Capability Registry + fs/llm/mcp/notify/store 默认 Provider 可替换，行为等价 | PASS | `DEL-150`/`DEL-151`（第 2 轮 CONDITIONAL PASS 0 阻断）、`DEL-155`（实施审查 CONDITIONAL PASS 0 阻断）、`BASELINE-CAPABILITY-SEAMS-V1` |
| S5-1 统一工具执行管线 + `agent.Runtime`，chat/job/pipeline/pet/mail 行为等价 | PASS | `DEL-164`（第 3 轮 CONDITIONAL PASS）、`DEL-169`（第 2 轮实施审查 CONDITIONAL PASS）、`BASELINE-AGENT-RUNTIME-V1` |
| S5-2A/B `LLM.OpenStream` + `agent.StreamingRuntime` 承接 chat 主循环，SSE/审批/断连等价 | PASS | `DEL-180`（第 5 轮 CONDITIONAL PASS）、`DEL-185`（第 2 轮实施审查 CONDITIONAL PASS）、`BASELINE-STREAMING-RUNTIME-V1` |
| S5-3A/B `ai_sessions` 只读双轨校验 + opt-in `web/mcp` Provider，不切读路径 | PASS | `DEL-194`（第 3 轮 CONDITIONAL PASS）、`DEL-199`（第 2 轮实施审查 CONDITIONAL PASS）、`BASELINE-WEB-SESSION-V1` |
| 每阶段全量相关 `go test -tags sqlite_fts5`、`-race`、build、vet、启动烟测 | PASS | 各阶段 `test-reports/TEST_REPORT_*.md` 与 `_SUPPLEMENT.md` 的实际命令/结果 |
| 不引入新 DB 迁移/HTTP 路由/前端/go.mod 变更（E2E schema 保持 33） | PASS | 四阶段实施/审查报告范围核对；烟测 `schema_migrations=33` |
| 线上部署 | PASS | 用户执行 `set -a; source .env; set +a && make run`，构建 `v1.4.2-46-g42fd120`（revision `42fd1202cc80e820f9ff8063e2136506280f0b49`），`2026-12-29T10:26:18+08:00` 启动并监听 `:8001`；见终端输出 |
| `/project-execution` §8 执行报告 | PASS | 本报告文件（用户明确要求生成） |
| 10.1 标准模板测试报告补充（P1 四阶段） | PASS | `DEL-205`~`DEL-208`（按用户选择补全，文档增补自查，未独立审查；随 `42fd120` 提交推送） |
| tag / Release | NOT COVERED | 无 tag/Release 授权 |

- Scope changes and approvals：S5-2 原含 `ai_sessions` 双轨与 `web` 消费者，经第 1 轮设计审查 `DEL-176` 拆出并登记为 `2026-12-28_web-session-verification`（P1-S5-3），用户后续授权 S5-3A+B 实施；S5-3 明确多轮自动切窗与 `web` 生产消费者不在本切片。
- Assumptions / unknowns：真实外部模型/MCP/SMTP 网关与浏览器端到端链路未验证；线上部署仅记录用户提供的 `make run` 启动日志，未做额外线上验证。

## 4. Changes and execution

- Files created / modified / deleted (verified diff)：
  - `d0efab1`（32 files）：`internal/capability/*`、`internal/server/capability_{providers,wiring}.go` 与测试、配置 `capabilities.*`、治理文档。
  - `85935cb`（32 files）：`internal/agent/{tool,approval,runtime}.go`、`internal/server/{tool_pipeline,approval_adapter,agent_runtime}.go` 与测试、`CHANGELOG.md`、治理文档。
  - `d1cbe01`（30 files）：`internal/agent/streaming.go`、`internal/server/streaming_runtime.go` 与测试、`capability.LLM.OpenStream`、`aichat.go` 主循环委托、治理文档。
  - `b342b34`（29 files）：`internal/sessionverify/*`、`internal/server/{session_verify,web_provider}.go` 与测试、`capability.ErrWebUnavailable`、`config.yaml`、治理文档。
  - 未提交（当前工作树）：4 份 `*_SUPPLEMENT.md`、`2026-12-29_test-report-supplement/`、本执行报告、`STAGES.md` 增补阶段索引行。
- Significant actions and tool calls (visible evidence only)：4 轮设计→独立设计审查→实施→测试→独立实施审查→验收→基线→commit/push 循环；独立审查由 Agent 执行并生成 `review-reports/` 报告；每阶段基线哈希快照记录于 `baseline/BASELINE_*_V1.md`。
- Key decisions and rationale：
  - 自建轻量 `internal/capability`/`agent` 契约，默认实现留在 server（同 S4 模式），避免复制安全/授权/审批逻辑；
  - 工具管线按模式（interactive/static）构造有序阶段，保留既有校验顺序与错误文案；
  - Runtime 仅接管非流式循环与主 SSE 循环，保留自省 server 辅助，降低高风险回归；
  - `ai_sessions` 双轨仅只读诊断，显式窗口，不切读路径；`web/mcp` 为 opt-in Provider，不改 `web_search` 别名。
- Failures / retries / rework / recovery：
  - 设计审查收敛轮次较多：S4 2 轮、S5-1 3 轮、S5-2 5 轮、S5-3 3 轮（均 FAIL→修订→最终 CONDITIONAL PASS 0 阻断），主要围绕错误分流、owner/run/window 校验、结果/状态跨阶段传递、扁平 JSON 契约；
  - 实施审查阻断与整改：S5-1 `I-01` 缺 `Prompt`/`System`、`I-02` 测试未使用变量；S5-2 `I-01` build 错误误走 502、`I-02` 失败运行 trace 丢失；S5-3 `I-01` 空/非数组 JSON 未按契约报错；均修复并补回归测试后复审 PASS；
  - 实施期测试暴露并修复：`ToolPipeline.Run` 递归引用问题、`aiChatRound` 中 `aiToolRunCtx` 请求取消导致审批中断、非 200 时 `runStatus` 未置 `failed`、trace 回填在非命名返回下失效；
  - 用户两次显式中断（`<turn_aborted>`）后按 `/project-execution` 恢复，未回滚已授权工作；
  - 误解用户「10.1 有要求生成报告的 /project-execution」为 Stage 10.1 测试报告模板，先生成 P1 四阶段 10.1 测试报告增补；用户澄清其意为本 skill §8 执行报告后补做本报告（增补报告保留为独立交付物，未改写冻结产物）。
- Unresolved blockers / side effects：无 `BLOCKING`；已知非阻断项见各 `IMPLEMENTATION_REVIEW` 与 `TEST_REPORT_*_SUPPLEMENT.md`；既有 `captureNotify` 测试 helper 的 `-race` 竞态未修改（非本次引入）；部署日志显示 `run_code disabled`（沙箱镜像 `cloaks/workbench-sandbox:latest` 不可用，按既有设计降级）与 vite chunk >500kB 提示（非阻断构建警告）。

## 5. Verification

| Check / command | Actually run? | Exit status | Result | Evidence reference |
|---|---|---|---|---|
| S4 `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/capability ./internal/server ./internal/config/... ./internal/events/... ./internal/workspace ./internal/db/... ./internal/pipeline/... ./cmd/workbench -count=1` | YES | 0 | PASS | `2026-12-28_capability-seams/test-reports/TEST_REPORT_CAPABILITY_SEAMS{,_SUPPLEMENT}.md` |
| S4 `-race` 指定子集；`go build`/`go vet`；启动烟测 | YES | 0 | PASS（既有 `TestSendEmailCC*` `-race` 竞态为非本次引入） | 同上 |
| S5-1 全量相关 `go test -tags sqlite_fts5`；`-race`；build/vet；烟测 | YES | 0 | PASS | `2026-12-28_agent-runtime/test-reports/TEST_REPORT_AGENT_RUNTIME{,_SUPPLEMENT}.md` |
| S5-2 全量相关 `go test -tags sqlite_fts5`；`-race`；build/vet；烟测 | YES | 0 | PASS | `2026-12-28_streaming-runtime/test-reports/TEST_REPORT_STREAMING_RUNTIME{,_SUPPLEMENT}.md` |
| S5-3 全量相关 `go test -tags sqlite_fts5`；`-race`；build/vet；烟测（`capabilities.web: mcp`） | YES | 0 | PASS（schema=33） | `2026-12-28_web-session-verification/test-reports/TEST_REPORT_WEB_SESSION{,_SUPPLEMENT}.md` |

- Diff reviewed：`YES`（四阶段实施审查、独立测试报告增补路径与 `git status` 已核对；已冻结产物未改动）
- Revision tested：`b342b34` 及四阶段提交点；当前未提交增补文档为纯文档，未重新执行测试
- Untested areas / residual risk：真实外部网关与浏览器端到端、线上部署、多轮会话自动切窗、`web` 生产消费者；S5-3 已知非阻断测试断言缺口 `TD-001`~`TD-003`。

## 6. Resource and host telemetry

| Metric | Value | Availability | Source / notes |
|---|---|---|---|
| Input tokens | — | `UNAVAILABLE` | 当前宿主未暴露 |
| Output tokens | — | `UNAVAILABLE` | 当前宿主未暴露 |
| Total tokens | — | `UNAVAILABLE` | 当前宿主未暴露 |
| Tool calls | — | `UNAVAILABLE` | 宿主未提供工具调用计数/trace |
| Retries | — | `PARTIAL` | 可数的是设计/实施审查轮次与整改次数（§4），非宿主工具调用重试计数 |
| Elapsed time | — | `UNAVAILABLE` | 无会话开始/结束机器时间戳 |
| References loaded | `SKILL.md`、`templates/execution-report.md`、`references/execution-telemetry-and-task-report.md`、`templates/test-report.md` 等 | `AVAILABLE` | 本次会话实际读取；全量工具调用明细未保存 |
| Context/reference bytes (proxy only) | — | `UNAVAILABLE` | 未测量字节数；不得作为 token 代理 |

No telemetry field may be inferred from a proxy and labeled as measured.

## 7. Quality and learning

- Quality assessment：`NOT_RATED`（未应用独立评估 rubric 打分）
- What worked：逐阶段设计/实施独立审查拦截了具体契约缺陷；真实 SQLite/stub 测试与 `-race` 提供了行为等价证据；未改写冻结基线产物。
- What failed / was missed：
  - 设计多轮返工集中在错误分流、owner/window、outcome/状态传递、扁平 JSON 契约；
  - 误解用户「10.1 报告」指向，产生额外 10.1 测试报告增补后才生成 skill §8 执行报告。
- Token/context inefficiency：`UNAVAILABLE`（无实测 token 数据，不做推断）。
- Learning candidates（候选，未自动提升为全局规则）：
  1. **LC-001 报告类型歧义**：观察：用户说「10.1 有要求生成报告的 /project-execution」，先后发生 10.1 测试报告增补与 skill §8 执行报告澄清（`DEC-20261229-003` 与本事件）；Root-cause status：`CONFIRMED`；Scope：workflow/host interaction；Confidence：高；Proposed rule：用户提及 `/project-execution` + 「报告/report」时，先对照 skill §8 执行报告模板确认目标，再创建大规模文档；Validation needed：下次报告请求中验证；Owner：Maintainer；Review status：PENDING。
  2. **LC-002 设计前置契约清单**：观察：S4~S5-3 设计审查共 13 轮，阻断多集中于错误分流/归属/window/跨阶段状态/JSON 形态；Root-cause status：`PROBABLE`；Scope：Workbench 架构设计；Confidence：中；Proposed rule：首轮设计评审前自查「错误前缀与分流、owner/run/window、跨阶段状态传递、DTO 形态与校验顺序」；Validation needed：下一阶段设计审查轮次对比；Owner：Designer/Maintainer；Review status：PENDING。
- Persistent knowledge updated? `NO`（未写入项目知识库或改写 Skill 规则；无相应授权）。

## 8. Final handoff

- Deliverables and locations：
  - 本执行报告：`.project-execution/reports/2026-12-29_p1-runtime-and-capability-stages.md`
  - 10.1 测试报告增补：`DEL-205`~`DEL-208`（见 `2026-12-29_test-report-supplement/MANIFEST.md`）
  - 已验收并推送的阶段基线：S4/S5-1/S5-2/S5-3 各自 `.project-execution/stages/.../baseline/BASELINE_*_V1.md` 与 `baseline/BASELINE.md`
- User action / decision required：是否授权 commit/push 本次部署事实的记录更新；是否启动 P2 详细设计。
- Recommended next step：提交部署事实补记（英文 commit message），或进入 P2 详细设计与独立审查。
- Report limitations：仅汇总宿主可见证据与仓库实际产物；未暴露 token/耗时遥测按 `UNAVAILABLE` 记录；报告非独立质量评分。

## 变更记录

- V1（2026-12-29）：初版，按 `/project-execution` §8 汇总 P1 四阶段执行与验证证据；当时线上部署记为 `NOT COVERED`。
- V2（2026-12-29）：用户通过终端输出确认已自行执行 `make run` 部署 `42fd120` 至 `:8001`；将线上部署验收更新为 `PASS` 并记录构建版本、revision、启动时间与启动日志中的非阻断提示（`run_code disabled`、vite chunk 警告）；同步 `STAGES.md`/`BASELINE.md` 部署栏；未改动任何冻结阶段基线快照。
