# 运行期插件机制（P2-3）独立实施审查报告（第 2 轮，I-01 整改复审）

## 首屏摘要（面向人）

- **一句话结论**：**FAIL**。I-01 的**代码修复已通过**：`LoadEnabledPlugins` 现按每个 `ToolSpec.MCPServer` 独立调用 `mcpCap.ListTools` 并缓存 `byServer`（`internal/server/plugin_adapter.go:63-89`），`realTool` 取自目标服务器工具表，`NeedApproval` 由 `mcpToolNeedsApproval(specCfg.ReadOnly, mcpclient.ToolAnnotations{ReadOnlyHint: realTool.Annotations.ReadOnlyHint})` 推导、`Access` 按 `NeedApproval` 映射、`Exec` 用 `mcpToolExec(specCfg.Name, realTool.Name)`（`:99-106`），多服务器工具发现/审批推导实现正确；我复跑全量相关包测试、`-race` 核心用例、`build`、`vet` 均 **PASS**。但 **I-01 回归验收未完全关闭（BLOCKING：证据不足/验收不可验证）**：新增 `TestPluginMultiMCPServers` 的 `multiServerFakeMCP.ListTools` 对 `exa` 与 `int` **均返回 `ReadOnlyHint:false`**（`plugin_adapter_test.go:152-157`），且两 server 都返回同名 `search`；测试注释/实施报告声称“两 server 同名工具只读标注相反”与代码不符。实测推算第 1 轮未修复实现也能通过该测试的全部断言（旧实现取首 server `exa` 的 `byTool` 注解 false，`exa.ReadOnly=true`→false、`int.ReadOnly=false`+false→true，与断言 `false/true` 完全一致），因此该测试既未验证“同名工具 annotation 相反”的审批推导，也未验证第二 server 独有工具发现与 `Exec` 的 server/tool 路由（测试未断言 `Access`/`Exec`）。另有第 1 轮 N-01~N-08 非阻断残余保持原状。当前不建议验收/提交，需修正 `TestPluginMultiMCPServers` 夹具并重跑后复审。
- **当前状态**：`DEL-248` 第 2 轮独立实施审查完成（静态只读 + 只读复跑；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；当前 **FAIL**，待补强 I-01 回归测试后复审。
- **用户需要做什么**：要求 Implementer 修正 `TestPluginMultiMCPServers`：让两 server 的同名工具 `Annotations.ReadOnlyHint` 真正相反（如 `exa` 的 `search` 为 `ReadOnlyHint:true`、`int` 的 `search` 为 `false`，或反向，并相应设置 `ReadOnly` 配置），断言各自 `NeedApproval`/`Access`；至少让第二个 server 存在仅它有的工具名以证明按 `spec.MCPServer` 独立 `ListTools`；用记录 `Call(server,tool,args)` 的 fake 断言 `Exec` 路由到目标 server/tool；更新实施/测试报告后提交第 3 轮复审。N-01~N-08 可一并处理。
- **关键要点**：
  1. **I-01 代码修复通过**：`plugin_adapter.go:63` `byServer := map[string]map[string]capability.MCPTool{}`；`:66-84` 逐 `ToolSpec` 查 `specCfg`，仅在该 server 未缓存时 `mcpCap.ListTools(ctx, specCfg.Name)` 并建 `toolsByName`；`:85-89` `realTool := toolsByName[spec.MCPTool]`；`:99-103` `mcpToolNeedsApproval(specCfg.ReadOnly, mcpclient.ToolAnnotations{ReadOnlyHint: realTool.Annotations.ReadOnlyHint})` 并据此映射 `Access`；`:104-110` `Exec: mcpToolExec(specCfg.Name, realTool.Name)`；`:59-62` `mcpCap == nil` 单独标记失败。原第 1 轮缺陷（只取 `m.Tools[0].MCPServer`、`byTool` 共享、首服务器注解混用）已消除。
  2. **I-01 测试证据不成立**：`plugin_adapter_test.go:119-147` `TestPluginMultiMCPServers` 配置 `exa ReadOnly:true`、`int` ReadOnly 默认 false；`:149-157` `multiServerFakeMCP.ListTools` 对 `exa` 与 `int` 都返回 `MCPTool{Name:"search", Annotations:{ReadOnlyHint:false}}`（两分支代码完全相同），不存在“同名工具只读标注相反”；两 server 都返回 `search`，未覆盖“第二 server 独有工具需单独 ListTools”的发现路径；测试仅断言 `NeedApproval=false/true`（`:145-146`），未断言 `Access`/`Exec` server、tool。按第 1 轮实现逻辑（`cfg:=mcpServerConfig(m.Tools[0].MCPServer)`=exa；`ListTools(exa)` 得 `search:false`；spec1 exa.ReadOnly true+false→false；spec2 int.ReadOnly false+首服务器 false→true）同样得到 `false/true` 且 2 个工具，故当前测试无法区分修复前后，属验收证据不足。实施报告“两 server 同名工具只读标注相反”与测试代码 `ReadOnlyHint:false` 两处相同相矛盾（测试报告补充章节只写“按各自 server 的只读配置”，但测试注释 `:127` 仍称“只读标注相反”）。
  3. **命令复跑**：命令 1 全部相关包 PASS（plugin 0.006s、profile 0.006s、pattern 0.007s、workflow 0.005s、db 6.480s、server 31.887s、agent 0.006s、capability 0.006s、sessionverify 0.006s、config 0.009s、events 0.006s、workspace 0.009s、pipeline 1.216s、cmd 0.238s）；命令 2 `-race` PASS（plugin 1.021s、db 1.257s、server 1.418s）；命令 3 build/vet PASS（`BUILD_VET_OK`）；烟测未复跑。
  4. **第 1 轮非阻断残余保持**：N-01 `VerifyChecksum` 仅 Register/Load（Get/List 不校验）；N-02 `LoadEnabledPlugins` 重复调用会把已加载插件判撞名 `MarkFailed`、`newWithDeps` 忽略加载错误；N-03 `known[spec.Name]` 裸名碰撞检查过宽（与最终 `plugin_<name>` 语义不一）；N-04 状态机/Enable 复验/`PermissionsJSON` 一致性；N-05 `UnloadPlugin`/`DisablePlugin` 先改内存后 DB 失败不一致、无绑定 `UnloadPlugin` 不删 DB；N-06 `App.Close` 真实 closer 与旧 `aiTool` 快照/并发/旧测试缺口；N-07 T2 canonical 断言空洞、报告 ID `TEST-DEL-P2-3` vs `DEL-246`；N-08 `MCPTool` 名称正则限制与 nil/不可达错误路径。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-248` |
| Stage | `2026-12-29_runtime-plugins` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-29 |
| 文档类型 | `IMPLEMENTATION_REVIEW`（第 2 轮，I-01 整改复审） |
| 审查对象 | I-01 整改后的工作树实现（基线 `f241ceb`，未提交） |
| 前序审查 | `DEL-247` 第 1 轮实施审查（FAIL：仅 I-01 多 MCP server 工具发现与审批推导） |
| 设计基线 | `DEL-241` V2（`DEL-243` CONDITIONAL PASS，0 阻断） |
| 授权决策 | `DEL-244` / `DEC-20261229-013` |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer（非 Maintainer/Designer/Implementer），未参与 P2-3 设计与实施/整改；仅依据只读源码/文档、`git status` 与只读复跑命令审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户验收、批准或提交授权。 |
| 本轮结论 | **FAIL**（1 项 BLOCKING：I-01 回归测试证据不足/未完全关闭；N-01~N-08 为 NON-BLOCKING） |

---

## 审查对象/命令记录

- **整改文件**：`internal/server/plugin_adapter.go`（`LoadEnabledPlugins` 改为 `byServer` 按 `spec.MCPServer` 缓存工具表；`NeedApproval`/`Access`/`Exec` 按目标 server 推导）、`internal/server/plugin_adapter_test.go`（新增 `TestPluginMultiMCPServers` 与 `multiServerFakeMCP`）；`IMPLEMENTATION_REPORT_RUNTIME_PLUGINS.md` 新增“实施审查 I-01 整改”；`TEST_REPORT_RUNTIME_PLUGINS.md` 新增“实施审查 I-01 整改后复测”与新增断言。
- **Manifest**：`MANIFEST.md` 登记 `DEL-244`~`DEL-247`、`DEL-248` NOT_CREATED（文件头仍 `Manifest Version：V2`）。
- **只读命令与结果**：
  1. `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/plugin ./internal/profile ./internal/pattern ./internal/workflow ./internal/db ./internal/server ./internal/agent ./internal/capability ./internal/sessionverify ./internal/config/... ./internal/events/... ./internal/workspace ./internal/pipeline/... ./cmd/workbench -count=1` → **PASS**（plugin 0.006s、profile 0.006s、pattern 0.007s、workflow 0.005s、db 6.480s、server 31.887s、agent 0.006s、capability 0.006s、sessionverify 0.006s、config 0.009s、events 0.006s、workspace 0.009s、pipeline 1.216s、cmd 0.238s）。
  2. `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/plugin ./internal/db ./internal/server -run 'TestValidateManifestPermissions|TestPluginServiceLifecycle|TestPluginStoreSQLite|TestPluginLoadApprovalAndUnload|TestPluginMultiMCPServers|TestMigrationSchemaDigest|TestMigrationsBaselineSchema' -count=1` → **PASS**（plugin 1.021s、db 1.257s、server 1.418s）。
  3. `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...`、`CGO_ENABLED=1 go vet -tags sqlite_fts5 ./...` → **PASS**（`BUILD_VET_OK`）。
  4. `git status --short --untracked-files=all`（非 `.project-execution` 变更仍为 P2-3 既有 7 个修改 + 11 个新增文件，整改未新增其它文件）；未复跑临时二进制烟测（沿用报告记录）。

---

## I-01 关闭核对

| 要求 | 实现/测试证据 | 结论 |
|---|---|---|
| 按每个 `ToolSpec.MCPServer` 独立发现工具并缓存 `byServer` | `plugin_adapter.go:63` `byServer := make(map[string]map[string]capability.MCPTool)`；`:66-84` 逐 spec 取 `specCfg`，未缓存时 `mcpCap.ListTools(ctx, specCfg.Name)` 并建 `toolsByName`；`:85-89` `realTool, ok := toolsByName[spec.MCPTool]` | **通过（代码）** |
| `NeedApproval`/`Access`/`Exec` 按目标 server 真实工具推导 | `:99` `needsApproval := mcpToolNeedsApproval(specCfg.ReadOnly, mcpclient.ToolAnnotations{ReadOnlyHint: realTool.Annotations.ReadOnlyHint})`；`:100-103` `Access` 由 `needsApproval` 映射 read/write；`:106` `Exec: mcpToolExec(specCfg.Name, realTool.Name)`；`:59-62` `mcpCap == nil` 失败隔离 | **通过（代码）** |
| `TestPluginMultiMCPServers` 覆盖两 server 同名工具只读标注相反场景 | `plugin_adapter_test.go:119-147` 配置 `exa ReadOnly:true`/`int` 默认 false；`:149-157` `multiServerFakeMCP.ListTools` 对两个 server 都返回 `search` 且 `ReadOnlyHint:false`（两分支完全相同）——**没有“只读标注相反”**；两 server 都含 `search`，未覆盖仅第二 server 有的工具发现路径；只断言 `NeedApproval=false/true`，未断言 `Access`/`Exec` server/tool；按第 1 轮旧实现推算同样通过该测试 | **不通过（BLOCKING 证据不足）** |
| 未引入新代码阻断 | `plugin_adapter.go` 仅多 server 缓存逻辑；全量测试/`-race`/build/vet 复跑 PASS；其它文件未变 | 通过 |

- **I-01 结论**：**代码实现已修复，但回归验收未关闭**（`TestPluginMultiMCPServers` 未构造相反 annotation、未证明按 server 独立发现与 `Exec` 路由，无法区分修复前后实现；实施报告对夹具描述与代码不符）。

---

## 新发现问题（均为 NON-BLOCKING）

### N-09（测试报告/实施报告与夹具不一致）

- **证据**：`IMPLEMENTATION_REPORT_RUNTIME_PLUGINS.md` 称“`TestPluginMultiMCPServers` 覆盖两 server 同名工具但只读标注相反的场景”，`plugin_adapter_test.go:127` 注释称“只读标注相反”，但 `:152-157` `multiServerFakeMCP.ListTools` 对 `exa` 与 `int` 均返回 `ReadOnlyHint:false`；测试报告补充章节称“按各自 server 的只读配置独立推导”，仅覆盖 `MCPServerConfig.ReadOnly`（exa=true/int=false），未覆盖 MCP 工具 `Annotations.ReadOnlyHint` 相反。
- **建议**：同步修正测试夹具与两份报告描述；夹具应至少包含 (a) 两 server 同名工具 `Annotations.ReadOnlyHint` 真正相反且断言 `NeedApproval`/`Access`，(b) 仅存在于第二 server 的工具（证明 `byServer` 独立 `ListTools`），(c) 记录 `Call` 参数的 fake 断言 `Exec` 调用目标 server/tool。

### N-01~N-08（第 1 轮非阻断项保持原状）

- **证据/残余**：`VerifyChecksum` 仅 Register/Load（`plugin/service.go:115-130`，`Service.Get/List/ListByStatus` 与 DB 读取不复验）；`LoadEnabledPlugins` 重复调用时 `known` 已含 `pluginTools` 判撞名并 `MarkFailed`、`newWithDeps` `_ = srv.LoadEnabledPlugins` 忽略错误（`plugin_adapter.go:48,91-97`、`app.go:104`）；`known[spec.Name]` 裸名碰撞检查过宽（`plugin_adapter.go:91-94`，T4 测试行为与设计语义待统一）；`Service.setStatus` 无状态迁移校验/Enable 不复验 manifest、`PermissionsJSON` 派生一致性未校验（`plugin/service.go:59-83`、`db/plugins.go:59`）；`UnloadPlugin`/`DisablePlugin` 先改内存后 DB（失败不一致）、无绑定 `UnloadPlugin` 不删 DB（`plugin_adapter.go:146-192`）；`TestPluginLoadApprovalAndUnload` 未走真实 `App.Close` closer（TD-001）、未测旧 `aiTool` 快照/并发；T2 canonical 断言 `assert.Equal(ChecksumOf(raw), ChecksumOf(raw))` 自反、测试报告 ID `TEST-DEL-P2-3` vs `DEL-246`；`ValidateManifest` 对 `MCPTool` 应用小写工具名正则（`manifest.go:116`）可能过严；均非本轮阻断。
- **建议**：在后续小修或本次整改一并处理；不阻断测试证据补强后的复审。

---

## 结论与验收建议

- **整体结论**：**FAIL**（1 项 BLOCKING：I-01 回归验收/测试证据不足，未完全关闭；N-01~N-09 为 NON-BLOCKING）。
  - I-01 代码修复通过：`LoadEnabledPlugins` 按 `spec.MCPServer` 独立 `ListTools` 缓存 `byServer`，`NeedApproval`/`Access`/`Exec` 按目标 server 真实工具推导（`plugin_adapter.go:63-110`）。
  - 但 `TestPluginMultiMCPServers`（`plugin_adapter_test.go:119-160`）`multiServerFakeMCP` 对两 server 均返回 `search` + `ReadOnlyHint:false`，未覆盖“同名工具只读标注相反”，两 server 同工具名也未证明非首服务器发现，且只断言 `NeedApproval` 未断言 `Access`/`Exec`；按第 1 轮旧实现计算也会通过全部断言，不能作为 I-01 关闭的有效回归证据。
- **验收建议**：**暂不建议验收通过，不建议 commit/push 授权**。需 Implementer 修正 `TestPluginMultiMCPServers` 夹具（相反 `Annotations.ReadOnlyHint`、第二 server 独有工具、`Call` server/tool 记录断言 `Access`/`Exec`），更新实施/测试报告后提交第 3 轮实施复审；N-01~N-09 可选一并修正。是否批准实施/验收仍由用户与治理流程决定。
- **声明**：本次仅静态审查与只读命令（`git status`/读文件、`go test`/`go build`/`go vet` 复跑；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件 `IMPLEMENTATION_REVIEW_RUNTIME_PLUGINS_ROUND2.md`（`DEL-248`））。审查结论不代表用户验收、批准或提交/部署授权；Manifest 中 `DEL-248` 的登记与状态由 Maintainer 按治理流程更新。
