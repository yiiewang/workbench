# P1-S4 Capability 首批 seam 测试报告增补（10.1 模板）

## 文档元数据

- Deliverable ID：`DEL-205`
- 阶段标识：`2026-12-28_capability-seams`（增补登记于 `2026-12-29_test-report-supplement`）
- Task ID：`TASK-001`
- Version：V1（增补）
- Status：`SUBMITTED`
- Owner Role：Maintainer（验证执行）
- 关联测试计划 / 原测试报告：`DESIGN_CAPABILITY_SEAMS.md` §7（T1~T8）；原报告 `.project-execution/stages/2026-12-28_capability-seams/test-reports/TEST_REPORT_CAPABILITY_SEAMS.md`（`DEL-154`，基线 `BASELINE-CAPABILITY-SEAMS-V1`）
- 被执行实现版本：`d0efab1`（`BASELINE-CAPABILITY-SEAMS-V1` 冻结内容，含实施审查 I-01/I-02 整改）
- 测试环境与工具链：Linux，`CGO_ENABLED=1 go test -tags sqlite_fts5`，Go testify
- 说明：**不重跑、不改冻结报告**；以下证据均来自原报告已实际执行的命令与结果。

## 1. 测试对象与执行证据

- 测试范围：`internal/capability` Registry/接口、`internal/server/capability_providers.go` 与 `capability_wiring.go`、FS/LLM/MCP/Notify/Store 默认 Provider 与 fake 替换、`capabilities.*` 配置。
- 实际执行命令与结果（原 `DEL-154`）：
  1. `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/capability ./internal/server ./internal/config/... ./internal/events/... ./internal/workspace ./internal/db/... ./internal/pipeline/... ./cmd/workbench -count=1` — PASS（capability 0.005s、server 33.325s、config 0.030s、events 0.021s、workspace 0.029s、db 7.610s、pipeline 1.219s、cmd/workbench 0.344s）。
  2. `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/capability ./internal/server -run 'TestRegistry|TestFS|TestLocalFS|TestMCP|TestNotify|TestLLM|TestStore|TestCapabilityWiring|TestNewWithDeps|TestWorkspaceArtifact' -count=1` — PASS（capability 1.021s、server 12.321s）。
  3. `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...`、`CGO_ENABLED=1 go vet -tags sqlite_fts5 ./...` — PASS。
  4. 临时二进制启动烟测（port 18084，临时 DB，`capabilities` 配置）— `/` 200、`/api/userinfo` 401、schema_migrations=33。
- 未执行项：真实外部 LLM/MCP/SMTP 网关、浏览器端到端；仅 stub/fake 与本地 SQLite。

## 2. 执行摘要

- 测试目标总数：8（T1~T8）
- `PASS`：7（T1~T6、T8）
- `FAIL`：0
- `UNKNOWN`：0
- `NOT COVERED`：1（T7 中真实外部 Provider 实现替换；仅 fake 注入）
- 结论摘要：设计 V4 范围内的 Registry 契约、默认 Provider 行为等价与 fake 可替换性均有真实断言与执行证据；外部 Provider 与真实网关不在 S4 范围。

## 3. 测试矩阵与测试意图一致性

| 测试目标 | 测试用例 / 函数 | 追溯关系 | 测试目的摘要 | 实际断言与证据 | 状态 | 实际证明范围 | 未证明范围 |
|---|---|---|---|---|---|---|---|
| T1 Registry 基础 | `internal/capability/registry_test.go`（`TestRegistryRegisterAndLookup`、`TestRegistryZeroValueAndConcurrency`） | §4.2 → 唯一 Provider/typed-nil/并发 | 注册/读取/错误哨兵/零值/并发 | `require.NoError`、`assert.ErrorIs`、`Infos` 排序、`-race` PASS | PASS | 单进程内存 Registry 并发读写 | 跨进程注册 |
| T2 FS Provider | `internal/server/capability_providers_test.go`（`TestFSCapabilityDefaultBehaviorAndReplace`、`TestLocalFSProviderZeroServerDoesNotPanic`） | §4.3 FS → 路径安全/错误文案/可替换 | 默认语义与 fake 注入不写真实盘 | list/read/write/search 输出与错误断言、`fakeFSProvider` 调用计数、os.Stat 不存在断言、`&Server{}` cfg nil 不 panic | PASS | 本地文件系统与 fake FS | 符号链接逃逸全矩阵、超大文件 sha256 性能 |
| T3 MCP Provider | `TestMCPCapabilityReplaceAndValidation` | §4.3 MCP → 命名/审批/fake | 配置校验、工具生成、fake 调用 | `fakeMCPProvider` ListTools/Call 计数、缺 name/url 与重名错误、readOnlyHint 审批断言 | PASS | 静态 MCP 工具桥接 | 真实 MCP HTTP 握手与断连恢复 |
| T4 Notify Provider | `TestNotifyCapabilityReplaceAndDefaultUserName` | §4.3 Notify → UserName/AllowWrite | 默认事件 UserName、fake 注入 | `captureNotify` 事件断言、`fakeNotifyProvider.Scope` 字段断言 | PASS | SQLite + 事件总线（同进程） | 真实 SMTP 投递 |
| T5 LLM Provider | `TestLLMCapabilityReplace`、`TestLLMProviderThinkingPrecedence`、`TestLLMProviderErrorText` | §4.3 LLM → `_thinking`/错误链 | `_thinking` 优先级、payload 克隆、fake 不访问上游 | stub 网关请求体断言、上游调用计数=0、非 200 文案 | PASS | OpenAI 兼容协议 stub | 真实上游模型行为 |
| T6 Store Provider | `TestStoreCapabilityReplaceAndDisabled` | §4.3 Store → 动态 `s.workspaces`/fake | disabled no-op 与 fake 注入 | `fakeStoreProvider` 调用计数、`workspaceListByTask` 字段/版本断言 | PASS | 本地 SQLite 与 fake Store | 多工作区并发冲突压力 |
| T7 配置/装配 | `TestCapabilityWiringDefaultsAndErrors`、`TestNewWithDepsRejectsUnknownProvider`、`internal/config` `TestCapabilitiesConfigDefaultAndOverride` | §5.1/§5.2 → 默认与非法配置 | 5 默认 Provider、web nil、非法名报错前缀 | `reg.Provider`、`assert.Contains("init capabilities:")`、`Resolved()`/`mergeConfig` | PASS（外部 Provider 替换 NOT COVERED） | 代码 Registry + 配置选择 | 外部独立 Provider 包 |
| T8 回归/构建 | 命令 #1~#4 | §7 → 零回归 | 全量相关包/`-race`/build/vet/烟测 | 命令 #1~#4 全部 PASS | PASS | 服务启动与相关包回归 | 前端 E2E/线上部署 |

## 4. 测试目的注释与证据一致性检查

- 新增测试是否说明行为、条件、预期与防止回归：`PASS`（测试名与注释均指向 Provider 等价/替换目标）。
- Table-driven 场景名称与子测试说明：`PASS`（错误分支以独立断言区分）。
- 测试辅助函数职责：`PASS`（fake Provider 仅记录调用与返回预设值）。
- 特殊测试类型说明与证明边界：`PASS`（`-race` 仅覆盖并发 Registry 读写）。
- 测试缺陷：无 `BLOCKING`；独立审查 `DEL-155` 记录的非阻断项 N-01~N-05（typed-nil/额外边界断言）不构成测试目的超出断言。

## 5. 测试资产变更

- 新增测试：`internal/capability/registry_test.go`、`internal/server/capability_providers_test.go`；均未删除/合并既有测试。
- 修改的既有测试：`internal/config/config_test.go` 追加 `TestCapabilitiesConfigDefaultAndOverride`，原测试意图保留。
- 删除/合并既有测试：无；改变既有测试意图/语义：无（L3 不适用）。
- 断言标准变化：无；Mock/真实持久化边界：保留真实 SQLite 与 stub HTTP，fake 仅用于可替换性验证。
- 确认：未因注释缺失删测试、未为补注释改语义、未降低断言标准、未用 Mock 替代关键真实持久化边界。

## 6. 特殊测试与证明边界

- 并发：`-race` PASS（Registry 并发 Register/读取；server 相关指定用例）。
- 故障注入：`TestLLMProviderErrorText` 非 200、`TestStoreCapabilityReplaceAndDisabled` failing/fake Store、DB 关闭的 warn 隔离。
- 崩溃恢复 / Fuzz / Benchmark：`NOT COVERED`（S4 不涉及）。
- 明确未证明内容：真实外部 LLM/MCP/SMTP 网关、跨进程 Provider、前端展示。

## 7. 失败、未执行与未覆盖分析

- 已知既有失败（非 S4 引入）：对既有 `TestSendEmailCC*` 执行 `-race` 时，`internal/server/aitools_email_test.go` 的 `captureNotify` 存在数据竞争；S4 规定的 `-race` 子集不含该测试并通过。该问题保留为历史非阻断风险，未修改既有测试意图。
- 未执行：真实外部网关与前端 E2E harness；原因：S4 范围为本地行为等价。
