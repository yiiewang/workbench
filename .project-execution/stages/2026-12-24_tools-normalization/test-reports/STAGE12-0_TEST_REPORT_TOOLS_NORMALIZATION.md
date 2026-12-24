# STAGE12-0 测试报告：tools 体系规范化 12-0a

## 首屏摘要（面向人）

- **一句话结论**：12-0a 的 A 组测试全部通过（新增基线/元数据/别名/Profile/授权/调度测试 + 既有 server/config/pipeline 回归 + 构建/vet）；未执行 12-0b 的 B 组测试。
- **当前状态**：`DEL-060` V1 已提交，待独立实施审查与用户验收。
- **需要你做什么**：审阅测试结果；等待实施审查后再验收。
- **关键要点**：
  1. 实施前基线夹具（`internal/server/testdata/tool_registry_baseline.json`）与实施后输出逐项一致；
  2. `go test -tags sqlite_fts5 ./internal/server/ ./internal/config/... ./internal/pipeline/...` 全部通过；
  3. `go build`、`go vet` 通过；前端无改动未运行前端测试；
  4. 12-0b（嵌套保护）未实施、B 组未执行。
- **未决问题 / 风险**：真实模型/MCP 外部服务与前端未覆盖（设计已声明）。

> 文档类型：`TEST_REPORT`
> Deliverable ID：`DEL-060`
> Stage ID：`stage12-0` / Task ID：`TASK-001`
> 日期：2026-12-24

## 1. 环境与授权

- 仓库：`/data/workspace/workbench`；Go 构建需 `CGO_ENABLED=1` 与 `-tags sqlite_fts5`（Makefile 约定）。
- 授权：`DEL-058`（`DEC-20261224-017`）授权 12-0a 实施与测试执行；不含 commit/push/部署。

## 2. 执行记录

| # | 命令 | 结果 |
|---|---|---|
| 1 | 基线采集（实施前临时 Go 测试 `TestTmpBaselineDump`，导出为 `internal/server/testdata/tool_registry_baseline.json` 后删除临时测试） | 成功；基线文件已固化（`order_default/payload_default/order_code_ready/sandbox_alias/order_with_mcp/payload_with_mcp/alias_mixed/alias_web_search/alias_files/allow_write_files/has_alias_files/mail_advice_on/mail_advice_off`） |
| 2 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/server -run 'TestToolRegistry' -count=1 -v` | PASS：`TestToolRegistryCatalogBaseline`、`TestToolRegistryMetadataTable`、`TestToolRegistryAliasesBaseline`、`TestToolRegistryProfiles`、`TestToolRegistryAuthorizeMatrix`（8 子用例）、`TestToolRegistryScheduledAndBlacklist` |
| 3 | `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/server/ ./internal/config/... ./internal/pipeline/... -count=1` | PASS：server `ok 24.168s`；config `ok 0.009s`；pipeline `ok 1.216s` |
| 4 | `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...` | PASS（退出码 0） |
| 5 | `CGO_ENABLED=1 go vet -tags sqlite_fts5 ./internal/server/ ./internal/config/... ./internal/pipeline/...` | PASS（退出码 0） |

## 3. 用例结果追溯（A 组）

| 用例 | 状态 | 证据 |
|---|---|---|
| TR-A01 目录/顺序/查找 | PASS | `TestToolRegistryCatalogBaseline`：名称序列/代码沙箱/MCP 场景与基线一致；`aiToolByName` 对未知/`llm`/`agent`/`update_state` 为 nil |
| TR-A02 payload 全量等价 | PASS | `TestToolRegistryCatalogBaseline`：默认与 MCP 场景 `aiToolsPayload` 与基线 JSON 逐字段相等 |
| TR-A03 元数据表 | PASS | `TestToolRegistryMetadataTable`：设计表全部工具 `(Group,Access,NeedApproval,Capabilities,Source,Kind)` 一致；无审批写工具例外保持 false；测试注入 MCP 经 normalize 兜底 |
| TR-A04 别名等价 | PASS | `TestToolRegistryAliasesBaseline`：`files`/`web_search`/`sandbox`/混合/空白/重复/未知、非只读 MCP search、大小写边界与基线一致 |
| TR-A05 Profile | PASS | `TestToolRegistryProfiles`：`chat` 等价 `allTools`；`pet` 精确有序只读列表且无 write/execute；`mail_advice` 开/关配置与基线一致；`toolsByNames` 行为一致 |
| TR-A06 授权矩阵 | PASS | `TestToolRegistryAuthorizeMatrix`（8 子用例，含无审批写工具、allowWrite 别名、审批、拒绝文案、inference 拒绝）；既有审批/流水线测试回归通过 |
| TR-A07 调度装配/黑名单 | PASS | `TestToolRegistryScheduledAndBlacklist`：名单顺序/跳过/`update_state` 元数据；`validateAIJobDefinition` 拒绝 6 项黑名单；既有 `TestDefHasWrite` 等回归通过 |
| TR-A08 参数级预授权回归 | PASS | 既有 `TestEmailRecipientAllowed`、`TestEmailCCArgs` 等 + 全量 server 测试通过；日志 `defHasWrite` 语义未变 |
| TR-A09 复合描述元数据 | PASS | `TestToolRegistryCatalogBaseline`：`Internal` 含 `llm`/`agent`，不在 Ordered/ByName/payload/Profile；`run_pipeline`/`run_job` 为 composite/execute |
| TR-A10 回归/构建 | PASS | 上表 #3、#4、#5 |

## 4. 未覆盖与限制

- 12-0b B 组（嵌套权限交集/循环/深度/并发 `-race`）未实施、未执行。
- 真实 MCP 服务与真实模型行为未调用（设计声明由注入/既有测试覆盖）。
- 前端无改动，未运行前端构建/测试。
- 既有未提交前端改动未触碰、未纳入本次测试范围。
