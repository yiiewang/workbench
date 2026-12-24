# STAGE12-0 实施报告：tools 体系规范化 12-0a（纯规范化）

## 首屏摘要（面向人）

- **一句话结论**：已按批准的 `DEL-054` V5（12-0a 部分）完成工具元数据、统一目录、声明式别名/解析、最小 Profile 与统一授权判定；严格行为等价，未实施 12-0b 嵌套保护，未改前端/DB/配置。
- **当前状态**：`DEL-059` V1 已提交，待独立实施审查（`DEL-061`）与用户验收；**未 Commit/Push/部署**。
- **需要你做什么**：等待实施审查结果后再决定验收；当前无需操作。
- **关键要点**：
  1. 新增 `internal/server/tool_registry.go` + `tool_registry_test.go` + 基线夹具 `internal/server/testdata/tool_registry_baseline.json`；
  2. 既有 `aiTool` 扩展元数据字段；`NeedApproval` 保持原值，不随 `Access` 推导；内部 `llm/agent` 描述与可执行目录分离；
  3. 3 处授权判断（对话、流水线、任务校验）改为调用 `authorizeTool`，错误文案与行为等价；`mailAdviceToolNames` 改用 `mail_advice` Profile 且保留 `UseWebSearch()` 门控；
  4. 实施前后对比：`allTools()` 顺序/payload/别名展开/邮件建议名单与基线完全一致，既有与新增测试全部通过。
- **未决问题 / 风险**：12-0b 仍有阻断项 B-01，未实施；实施审查尚未进行。

> 文档类型：`IMPLEMENTATION_REPORT`
> Deliverable ID：`DEL-059`
> Stage ID：`stage12-0` / Task ID：`TASK-001`（12-0a）
> 日期：2026-12-24

## 1. 授权与范围核对

- 授权依据：`DEL-058`（`DEC-20261224-017`）：批准 12-0a 设计，授权 `L2-PROD` 实施与 `L2-TEST-EXEC` 测试执行；不含 12-0b、提交/推送/部署、验收。
- 实际修改范围均在 `DEL-054` V5 §5 TASK-001 列明文件内；既有未提交前端改动（`PetLayer.vue`、`usePetChat.ts` 等）未触碰。

## 2. 修改文件与内容

| 文件 | 变更 |
|---|---|
| `internal/server/tool_registry.go`（新增） | 元数据枚举（`toolKind/toolAccess/toolSource`）、内置/合成工具元数据表、`normalizeTool`（含 MCP 测试注入兜底）、`toolCatalog`（`Ordered`/`ByName`/`Internal`）、声明式 `toolAliases`、`toolProfiles`、`toolsForProfile`/`toolsByNames`、`authorizeTool` |
| `internal/server/tool_registry_test.go`（新增） | A 组 TR-A01~A07/A09 单测（testify）；覆盖基线等价、元数据表、别名、Profile、授权矩阵、调度/黑名单、内部描述 |
| `internal/server/testdata/tool_registry_baseline.json`（新增） | 实施前代码生成的基线夹具：`allTools` 顺序（默认/沙箱/MCP）、`aiToolsPayload` JSON（默认/MCP）、别名展开、邮件建议开/关结果 |
| `internal/server/aitools.go` | `aiTool` 扩展 `Kind/Group/Access/Capabilities/Source` 字段（注释说明 `NeedApproval` 语义不变）；工具定义未改 |
| `internal/server/aitools_mcp.go` | `allTools`/`aiToolByName` 委托 `toolCatalog`（`ByName` 仅含可执行 Ordered） |
| `internal/server/aitool_alias.go` | `expandToolAliases` 改为声明式别名 + 能力（保留旧 `web_search` 规则）、去重/顺序/未知保留；`allowWriteAllows`/`hasToolAlias` 不变 |
| `internal/server/ai.go` | `runToolWithApproval` 使用 `authorizeTool(AllowApproval=true)`，未知工具/读/无审批写工具仍直通 |
| `internal/server/pipeline.go` | `execPipelineTool` 使用 `authorizeTool(AllowWrite=def.AllowWrite)`，拒绝文案保持原样 |
| `internal/server/aijob_target.go` | `checkToolAllowWrite` 使用 `authorizeTool(AllowWrite=def.AllowWrite)`，错误文案不变 |
| `internal/server/aijob_agent.go` | `scheduledAgentTools` 使用 `toolsByNames`；`update_state` 仍只在任务作用域附加（返回前 `normalizeTool` 补元数据） |
| `internal/server/mail_advice.go` | `mailAdviceToolNames` 改用 `toolsForProfile("mail_advice")`，保留 `UseWebSearch()` 门控，结果与旧名单一致 |
| `CHANGELOG.md` | `[Unreleased]` 记录 12-0a 内部规范化说明 |

未修改：前端、`internal/pipeline/pipeline.go`（无 Stack/Depth）、数据库/迁移、`config.yaml`、`docs/`；未实现 12-0b。

## 3. 实现说明与与设计的一致性

1. **元数据落点**：实际采用 `tool_registry.go` 集中元数据表 + `normalizeTool` 填充（`aiTool` 字面量未逐项加字段），与设计 §3.1 表逐项一致；`NeedApproval` 保持各工具原有字面量，不推导；`create_task`/`remember`/`update_memory`/`forget`/`update_state` 仍为 `false`。
2. **内部描述**：`llm`/`agent` 仅在 `toolCatalog().Internal`，无 `Exec`；`aiToolByName("llm"|"agent"|"update_state"|未知)` 返回 `nil`，与旧行为一致。
3. **MCP 兼容**：`mcp_*` 工具（含测试直接注入、未走 `initMCPTools` 的裸 `aiTool`）由 `normalizeTool` 补 `Source=mcp`、`Group=mcp`、`Access`（按 `NeedApproval` 回退）与 `web.search` 能力（名含 `search`，不区分 Access），保持旧 `web_search` 与非只读 MCP search 行为。
4. **Profile**：按 `AllowAccess`/`Sources` 硬约束 + `Groups`/`Capabilities` 选择集实现；`pet` 结果为 `list_dir, read_file, search_files, list_tasks, list_jobs, query_activity, recall`（catalog 顺序）+ 只读 mcp search；`mail_advice` 仅 mcp search（含非只读），保留配置门控。
5. **设计小修（V5）**：实施时按实际 catalog 顺序核对，将设计 §3.4 `pet` 列出的内置顺序改为 `query_activity` 在 `recall` 前（与旧 `aiTools` 顺序一致）；其余设计未变，已记录于设计变更记录。
6. **基线证明**：改动代码前通过临时 Go 测试导出并固化为 `testdata/tool_registry_baseline.json`（临时文件已删除），测试逐项对比；未在实施后修改基线。

## 4. 验证结果（真实执行）

- 新测试：`CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/server -run 'TestToolRegistry' -count=1 -v` → `TestToolRegistryCatalogBaseline`、`TestToolRegistryMetadataTable`、`TestToolRegistryAliasesBaseline`、`TestToolRegistryProfiles`、`TestToolRegistryAuthorizeMatrix`（8 子用例）、`TestToolRegistryScheduledAndBlacklist` 全部 PASS。
- 全量相关：`CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/server/ ./internal/config/... ./internal/pipeline/... -count=1` → `internal/server ok 24.168s`、`internal/config ok 0.009s`、`internal/pipeline ok 1.216s`。
- 构建与 vet：`CGO_ENABLED=1 go build -tags sqlite_fts5 ./...` 通过；`CGO_ENABLED=1 go vet -tags sqlite_fts5 ./internal/server/ ./internal/config/... ./internal/pipeline/...` 通过。
- 详细证据见 `DEL-060` 测试报告。

## 5. 未完成/待办

- 12-0b 未实施（设计 FAIL B-01，需后续修订/复审/授权）。
- 独立实施审查 `DEL-061` 未开始；用户验收、基线冻结、Commit/Push/部署均未进行。
