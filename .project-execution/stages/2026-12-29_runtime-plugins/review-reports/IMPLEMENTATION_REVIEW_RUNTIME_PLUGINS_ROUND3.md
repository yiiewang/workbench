# 运行期插件机制（P2-3）独立实施审查报告（第 3 轮，I-01 回归证据复审）

## 首屏摘要（面向人）

- **一句话结论**：**PASS**。第 2 轮遗留的唯一阻断（I-01 回归证据不足）已关闭：`TestPluginMultiMCPServers` 的 `multiServerFakeMCP` 现对 `exa`/`int` 的**同名 `search`** 返回**相反的 `ReadOnlyHint`**（`exa`: false；`int`: true），并分别为两个 server 提供独有工具 `exa_only`（`ReadOnlyHint:true`）与 `int_only`（`ReadOnlyHint:false`），同时记录 `ListTools` 调用（`listed`）和 `Call` 参数（`calls`）（`internal/server/plugin_adapter_test.go:119-198`）；测试断言两 server 均被 `ListTools` 发现（`:150`）、4 个工具全部加载（`:149`）、四工具 `NeedApproval`/`Access` 按目标 server 独立推导（`:157-162`，含相反 `search` 的 `write/read` 断言），并调用非首服务器工具 `plugin_int_only.Exec` 断言 `Call` 路由到 `server="int"`、`tool="int_only"`（`:164-170`）。按第 1 轮旧实现推算：`byTool` 仅含 `exa` 工具，`int_search` 会取 `exa` 的 `ReadOnlyHint:false` 得 `NeedApproval=true`（期望 `false`），`int_only` 不存在导致插件 failed（工具数 3≠4），**无法通过当前断言**；I-01 代码修复（`plugin_adapter.go:63-110` 按 `specCfg.Name` 缓存 `byServer`、按目标 server 推导 `NeedApproval`/`Access`/`Exec`）与回归证据均成立。我复跑全量相关包测试、`-race` 核心用例、`build`、`vet` 均 **PASS**；无新阻断。第 1 轮 N-01~N-09 非阻断项保持原状，建议后续处理，不阻断本次验收。
- **当前状态**：`DEL-249` 第 3 轮独立实施审查完成（静态只读 + 只读复跑；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；无阻断项，建议进入用户验收与 commit/push 授权流程（授权仍由用户/治理流程决定）。
- **用户需要做什么**：可按治理流程进行 P2-3 验收与 commit/push 授权；可选择在后续小修处理 N-01~N-09（非阻断）。
- **关键要点**：
  1. **夹具相反标注**：`plugin_adapter_test.go:179-194` `multiServerFakeMCP.ListTools`：`exa` 返回 `{search: ReadOnlyHint:false, exa_only: true}`；`int` 返回 `{search: ReadOnlyHint:true, int_only: false}`；配置 `exa`/`int` 的 `MCPServerConfig.ReadOnly` 均为 false（`:121-124`），因此 `NeedApproval` 完全由目标 server 的工具 annotation 决定。
  2. **独立发现与工具数**：`:149-150` 断言 `len(srv.pluginTools)==4` 且 `fake.listed["exa"] && fake.listed["int"]`；`:157-162` 断言 `plugin_exa_search`（`NeedApproval=true`/`Access=write`）、`plugin_int_search`（`false`/`Access=read`）、`plugin_exa_only`（`false`）、`plugin_int_only`（`true`）；`:164-170` 经 `newS5IrisCtx` 执行 `plugin_int_only.Exec`，断言 `fake.calls` 记录 `server="int"`、`tool="int_only"`。
  3. **旧实现不可通过**：旧代码只对 `m.Tools[0].MCPServer`（`exa`）调 `ListTools` 并共享 `byTool`：`int_search` 查得 `exa` 的 `search`（`ReadOnlyHint:false`）+ `int.ReadOnly=false` → `NeedApproval=true`（与断言 `false` 相反）；`int_only` 不在 `byTool` → 插件 failed、`len(pluginTools)==3` 与 `4` 不符。当前测试可真实区分修复前后。
  4. **命令复跑**：命令 1 全量相关包 PASS（plugin 0.008s、profile 0.005s、pattern 0.007s、workflow 0.005s、db 6.604s、server 34.129s、agent 0.006s、capability 0.005s、sessionverify 0.006s、config 0.014s、events 0.007s、workspace 0.011s、pipeline 1.215s、cmd 0.249s）；命令 2 `-race` PASS（plugin 1.030s、db 1.358s、server 1.560s）；命令 3 build/vet PASS（`BUILD_VET_OK`）；烟测未复跑（沿用原报告记录）。
  5. **非阻断残余（N-01~N-09）**：`VerifyChecksum` 仅 Register/Load；`LoadEnabledPlugins` 重复调用/`newWithDeps` 忽略错误；`known[spec.Name]` 裸名碰撞检查过宽；状态迁移/Enable 复验/`PermissionsJSON` 一致性；内存先改后 DB 失败与无绑定 `UnloadPlugin`；`App.Close` 真实 closer/旧快照/并发测试缺口；T2 canonical 断言空洞与报告 ID `TEST-DEL-P2-3` vs `DEL-246`；`MCPTool` 名称正则过严；均非阻断。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-249` |
| Stage | `2026-12-29_runtime-plugins` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-29 |
| 文档类型 | `IMPLEMENTATION_REVIEW`（第 3 轮，I-01 回归证据复审） |
| 审查对象 | I-01 回归证据补强后的工作树实现（基线 `f241ceb`，未提交） |
| 前序审查 | `DEL-247`（第 1 轮 FAIL：I-01 代码）、`DEL-248`（第 2 轮 FAIL：I-01 回归证据不足） |
| 设计基线 | `DEL-241` V2（`DEL-243` CONDITIONAL PASS，0 阻断） |
| 授权决策 | `DEL-244` / `DEC-20261229-013` |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer（非 Maintainer/Designer/Implementer），未参与 P2-3 设计与实施/整改；仅依据只读源码/文档、`git status` 与只读复跑命令审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户验收、批准或提交授权。 |
| 本轮结论 | **PASS**（0 项 BLOCKING；I-01 代码及回归证据均已关闭；N-01~N-09 为 NON-BLOCKING 残余） |

---

## 审查对象/命令记录

- **整改文件**：`internal/server/plugin_adapter_test.go`（`TestPluginMultiMCPServers`、`multiServerFakeMCP` 改为相反 annotation/独有工具/`ListTools` 与 `Call` 记录/4 工具 `NeedApproval`+`Access` 断言/非首服务器 `Exec` 路由断言）；`TEST_REPORT_RUNTIME_PLUGINS.md` 新增“实施审查 I-01 回归证据补强后复测”章节与夹具说明；`MANIFEST.md` 登记 `DEL-247`/`DEL-248` VERIFIED、`DEL-249` NOT_CREATED。
- **只读命令与结果**：
  1. `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/plugin ./internal/profile ./internal/pattern ./internal/workflow ./internal/db ./internal/server ./internal/agent ./internal/capability ./internal/sessionverify ./internal/config/... ./internal/events/... ./internal/workspace ./internal/pipeline/... ./cmd/workbench -count=1` → **PASS**（plugin 0.008s、profile 0.005s、pattern 0.007s、workflow 0.005s、db 6.604s、server 34.129s、agent 0.006s、capability 0.005s、sessionverify 0.006s、config 0.014s、events 0.007s、workspace 0.011s、pipeline 1.215s、cmd 0.249s）。
  2. `CGO_ENABLED=1 go test -race -tags sqlite_fts5 ./internal/plugin ./internal/db ./internal/server -run 'TestValidateManifestPermissions|TestPluginServiceLifecycle|TestPluginStoreSQLite|TestPluginLoadApprovalAndUnload|TestPluginMultiMCPServers|TestMigrationSchemaDigest|TestMigrationsBaselineSchema' -count=1` → **PASS**（plugin 1.030s、db 1.358s、server 1.560s）。
  3. `CGO_ENABLED=1 go build -tags sqlite_fts5 ./...`、`CGO_ENABLED=1 go vet -tags sqlite_fts5 ./...` → **PASS**（`BUILD_VET_OK`）。
  4. `git status --short --untracked-files=all`（非 `.project-execution` 变更仍为 P2-3 既有实现文件，整改未新增其它源码文件）；未复跑临时二进制烟测（沿用报告记录）。

---

## I-01 证据关闭核对

| 核对项 | 实现/测试证据 | 结论 |
|---|---|---|
| 两 server 同名 `search` 但 `ReadOnlyHint` 相反 | `plugin_adapter_test.go:183-190`：`exa` 返回 `search{ReadOnlyHint:false}` + `exa_only{true}`；`int` 返回 `search{ReadOnlyHint:true}` + `int_only{false}`；`:121-124` 两 server `ReadOnly` 均 false（审批完全由 annotation 决定） | 通过 |
| 各 server 独有工具与独立 `ListTools` 发现 | `:135-141` 四工具 manifest；`:150` `fake.listed["exa"] && fake.listed["int"]`；`:149` `len(srv.pluginTools)==4` | 通过 |
| `ListTools`/`Call` 记录 | `multiServerFakeMCP.ListTools` `:180` `f.listed[server]=true`；`Call` `:195-198` 追加 `webFakeCall{server,tool,args}` | 通过 |
| 四工具 `NeedApproval`/`Access` 独立推导 | `:157-162`：`plugin_exa_search` NeedApproval=true/Access=write；`plugin_int_search` false/read；`plugin_exa_only` false；`plugin_int_only` true（与 `plugin_adapter.go:99-103` 真实 annotation+目标 `specCfg.ReadOnly` 推导一致） | 通过 |
| 非首服务器 `Exec` 路由到 `int/int_only` | `:164-170` 执行 `plugin_int_only.Exec(srv, ictx, ...)` 后断言 `fake.calls[0].server=="int"`、`tool=="int_only"`；对应 `plugin_adapter.go:106` `mcpToolExec(specCfg.Name, realTool.Name)` | 通过 |
| 旧实现（仅首 server 发现）无法通过 | 旧实现仅 `mcpCap.ListTools(exa)` 得 `byTool={search:false, exa_only:true}`：`int_search` 取 `exa` 的 `false` + `int.ReadOnly=false` → `NeedApproval=true`（断言期望 `false` 失败）；`int_only` 不在 `byTool` → 插件 failed、`len(pluginTools)=3≠4`；因此当前断言可真实区分修复前后 | 通过 |
| 未引入新阻断 | `plugin_adapter.go` 代码未再改动（与第 2 轮审查一致），仅测试补强；全量测试/`-race`/build/vet 复跑 PASS；无其它文件变化 | 通过 |

- **I-01 结论**：**代码修复与回归证据均已关闭**。

---

## 新发现问题

- **无新增 BLOCKING**。第 1/2 轮 N-01~N-09 非阻断残余保持原状（`VerifyChecksum` 仅 Register/Load；`LoadEnabledPlugins` 重复调用/`newWithDeps` 忽略错误；`known[spec.Name]` 裸名碰撞检查过宽；状态迁移/Enable 复验/`PermissionsJSON` 一致性；内存先改后 DB 失败与无绑定 `UnloadPlugin`；`App.Close` 真实 closer/旧快照/并发测试缺口；T2 canonical 断言空洞、测试报告 ID `TEST-DEL-P2-3` vs `DEL-246`；`MCPTool` 名称正则限制/错误路径），建议后续小修处理，不阻断本次验收。
- **测试细节备注（NON-BLOCKING）**：`TestPluginMultiMCPServers` 未显式断言 `exa_only`/`int_only` 的 `Access` 值（`NeedApproval` 已断言，`Access` 与 `NeedApproval` 的映射已在 `search` 对断言）；`webFakeCall` 字段/`newS5IrisCtx` 复用现有测试辅助；不构成阻断。

---

## 结论与验收建议

- **整体结论**：**PASS**（**0 项 BLOCKING**；I-01 代码与回归证据均已关闭；无新阻断；N-01~N-09 为 NON-BLOCKING）。
  - I-01 代码修复：`LoadEnabledPlugins` 按 `spec.MCPServer` 独立 `ListTools` 缓存 `byServer`（`plugin_adapter.go:63-89`），`NeedApproval`/`Access`/`Exec` 按目标 server 真实工具推导（`:99-106`）。
  - 回归证据：`TestPluginMultiMCPServers`（`plugin_adapter_test.go:119-198`）现覆盖同名 `search` 相反 `ReadOnlyHint`、两 server 独有工具、`ListTools`/`Call` 记录、四工具 `NeedApproval`/`Access` 及 `int/int_only` `Exec` 路由；旧实现无法通过。
  - 复跑全量相关包测试、`-race` 核心用例、`go build`、`go vet` 全部 PASS。
- **是否可验收**：**建议通过独立实施审查，可进入用户验收与 commit/push 授权流程**（验收/提交/部署授权仍由用户与治理流程决定，本报告不代表用户验收或授权）。
- **声明**：本次仅静态审查与只读命令（`git status`/读文件、`go test`/`go build`/`go vet` 复跑；未修改任何既有文件，仅创建本报告文件 `IMPLEMENTATION_REVIEW_RUNTIME_PLUGINS_ROUND3.md`（`DEL-249`））。Manifest 中 `DEL-249` 的登记与状态由 Maintainer 按治理流程更新。
