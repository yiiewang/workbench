# STAGE12-1 Test Plan：桌宠主动感知、记忆与融合反应测试计划

## 首屏摘要（面向人）

- **一句话结论**：后端用 Go 单元测试覆盖收件箱反应（V1 用例）+ 主动关注校验/工作记忆/PetMind 融合/记忆整理/宠物聊天只读模式；前端以类型检查、构建与用户手工验证为准，不新增前端集成测试。
- **当前状态**：测试设计 V5 完成（按 `DEL-078`/`DEL-080` 审查修订：`AllowedTools` 授权闭环、零值 grant 回归、`AddMemoryIfAbsent` 与 auto 抽取双向来源隔离、跳过 auto 抽取、前端 consent/敏感路由断言），**尚未执行**；测试执行需单独授权 `L2-TEST-EXEC`。
- **需要你做什么**：审阅测试设计；批准设计与实施后授权测试执行（或由你自行启动前端验证）。
- **关键要点**：
  1. 断言真实覆盖目的说明；新增 Go 测试使用 testify（`require`/`assert`），文件名与被测源文件对应；
  2. 不访问真实 LLM：模型调用使用测试内 stub/假网关；不验证建议文案质量；
  3. 重点证明隐私边界（不采正文/不传自由文本）、来源隔离（记忆 update/delete 仅 `source=pet`、add 不覆写既有来源）、`AllowedTools` 拒绝 Profile 外工具（含无审批写工具）与 `Deny` 不审批不执行；
  4. 明确未覆盖：真实模型效果、浏览器视觉/交互（用户手工验证）、审计/邮件记录（后续阶段）。
- **未决问题 / 风险**：若设计评审调整接口，用例同步原地修订。

> Deliverable ID：`DEL-050`（V7）
> Stage ID：`stage12-1` / Task ID：`TASK-001`
> 日期：2026-12-24

## 1. 测试目标与追溯链

| 需求 / 不变量 | 测试目标 | 场景 | 用例 | 目的 | 关键断言 | 当前结果 |
|---|---|---|---|---|---|---|
| 配置缺省与覆盖（reaction + attention） | 配置解析正确 | 缺省；显式关闭/数值 | TC-01 / TC-02 | 保证开关与限额语义 | `IsEnabled`/`UseWebSearch`/`UseThinking`/`Rounds`/`TimeoutSecondsOr`/`EvaluateInterval` 等 | `NOT EXECUTED` |
| 反应队列按用户+组织隔离、至多消费一次 | 内存队列正确 | 入队/取出/重复取/跨组织/超限/TTL | TC-03 ~ TC-05 | 防串号、重复气泡、无限堆积 | 取出列表内容、二次为空、过滤、长度≤3、过期为空 | `NOT EXECUTED` |
| 收件箱输入只带指针与摘要 | 输入脱敏 | body 哨兵 | TC-06 | “消息不承载证据” | prompt 含 subject/summary/status/link，不含 body 哨兵 | `NOT EXECUTED` |
| 模型输出仅 ignore/suggest | 输出解析健壮 | 合法/围栏/非法/空/超长 | TC-07 | 防脏输出进入气泡 | 解析结果与截断长度 | `NOT EXECUTED` |
| 工具集合复用 pet Profile 且联网可控 | 工具集合正确 | 开/关 web_search；写/执行工具不在列；裸 MCP 注入 | TC-08 | 防越权写操作与未授权联网 | `petTools()` == `toolsForProfile("pet")`（按 web_search 过滤）；不含 `create_task`/`remember`/`run_pipeline`/`run_job`/`run_code` 等；PetMind 与聊天共用 | `NOT EXECUTED` |
| 开关/AI 未配置不产生反应 | 生成门禁正确 | `enabled=false`；无默认网关 | TC-09 | 关闭后零副作用 | `petReactionEnabled()` false / 不尝试 AI | `NOT EXECUTED` |
| 接口鉴权、按组织取出即清空 | HTTP 行为正确 | 未登录/两次取/跨组织 | TC-10 | 防越权取建议 | 401；首次 1 条、二次空数组；跨组织不可见 | `NOT EXECUTED` |
| 写入包装不改变写入语义 | 写入钩子正确 | 成功入队/失败不入队 | TC-11 | 防阻塞/副作用回归 | 返回 id 一致；失败返回错误；成功队列 +1 | `NOT EXECUTED` |
| 主动关注上报严格白名单 | 入参校验正确 | 未登录、未知字段、非法枚举、超长 objectId/超限 recent、合法请求 | TC-14 | 防自由文本/内容注入与越权 | 400/401；合法请求更新工作记忆；配置关闭时忽略 | `NOT EXECUTED` |
| 工作记忆隔离、TTL、合并与上限 | 工作记忆正确 | 同对象合并、跨用户/组织、超 `max_recent`、TTL 过期 | TC-15 | 防串号与无限增长 | 当前焦点正确；recent 长度≤上限；过期为空 | `NOT EXECUTED` |
| 被动+主动融合上下文与节流 | PetMind 正确 | 冷却内不评估、停留不足不评估、每小时上限、合并脏标记、prompt 含工作记忆+长期记忆 | TC-16 | 防频繁调用与上下文遗漏 | 评估次数受控；prompt 段齐全；无正文/无自由文本泄露 | `NOT EXECUTED` |
| 长期记忆来源隔离与整理 | 记忆整理正确 | 解析 add/update/delete；跨 source id 拒绝；超 4 条截断；写入 `source=pet` | TC-17 | 防污染共享记忆 | update/delete 仅 `source=pet`；写入 source=pet；无迁移 | `NOT EXECUTED` |
| 宠物聊天只读模式 | 聊天注入与工具限制 | `pet=true` 请求注入工作记忆；工具仅只读；无写工具 | TC-18 | 防桌宠聊天越权写操作 | 工具表等于只读白名单；prompt 含工作记忆块；长期记忆仍注入一次 | `NOT EXECUTED` |
| 前端类型与构建 | 编译正确 | `vue-tsc` + `vite build` | TC-12 | 防类型/打包回归 | 命令退出码 0 | `NOT EXECUTED` |
| 后端整体可编译 | 编译正确 | `go build ./...` | TC-13 | 防跨包编译错误 | 命令退出码 0 | `NOT EXECUTED` |

## 2. 测试资产

| 文件 | 类型 | 覆盖 |
|---|---|---|
| `internal/server/pet_reactor_test.go`（新增） | Go 单元测试（testify） | TC-03 ~ TC-11、TC-16 |
| `internal/server/pet_attention_test.go`（新增） | Go 单元测试（testify） | TC-14、TC-15 |
| `internal/server/pet_memory_test.go`（新增） | Go 单元测试（testify） | TC-17 |
| `internal/server/aichat_test.go`（追加或对应测试文件） | Go 单元测试（testify） | TC-18 |
| `internal/server/tool_registry_test.go`（追加） | Go 单元测试（testify） | TC-19（AllowedTools/零值 grant） |
| `internal/db/memories_test.go`（追加） | Go 单元测试（testify） | TC-17（AddMemoryIfAbsent 不覆写来源） |
| `internal/server/aimemory_test.go`（追加） | Go 单元测试（testify） | TC-17（auto 抽取对 source=pet 的保护） |
| `frontend/tests/pet/stage10_4/...`、`stage10_6/...`（更新精确键断言）+ 手工验证 | 既有测试更新 + 用户手工 | TC-20 |
| `internal/config/config_test.go`（追加） | Go 单元测试（testify） | TC-01、TC-02 |
| 前端手工验证清单 | 用户执行 | 关注开关、建议气泡、hover 回复、会话落库、静音/隐藏/敏感页不采集（不新增集成脚本） |

测试数据约束：上游模型使用测试内 stub/假网关返回固定 JSON/错误/超时；privacy 哨兵字符串；队列与工作记忆时间通过可注入 `now` 时钟测试，不真实等待。

## 3. 场景与用例设计

### TC-01 配置缺省
- 断言 `DefaultConfig().AI.PetReaction` 与 `PetAttention` 缺省：reaction `IsEnabled/UseWebSearch/UseThinking` 为真、`Rounds(2)==2`、`TimeoutSecondsOr(30)==30`；attention `IsEnabled` 为真、`EvaluateInterval()==180`、`MinDwell()==30`、`WorkingTTL()==30m`、`MaxRecent()==20`、`OrganizeInterval()==600s`、`MaxEvalsPerHour()==20`。

### TC-02 显式覆盖与合并
- 源配置显式关闭布尔、设置数值，与缺省配置合并后断言各方法/字段返回期望值（含 `enabled=false` 时 `IsEnabled()` 为 false）。

### TC-03 反应队列基础
- 入队 1 条，`take(user, org)` 返回 1 条且字段一致；再次 `take` 返回空切片（非 nil）。

### TC-04 反应队列组织隔离
- 同一 user 不同 org 各 1 条；`take(user, orgA)` 只返回 orgA；orgB 仍可取。

### TC-05 反应队列上限与 TTL
- 连续入队 4 条，take 返回 3 条且为最新 3 条；时钟前进超过 30 分钟，take 为空。

### TC-06 收件箱输入脱敏
- body 含哨兵；`petReactionPrompt(msg)` 包含 subject/summary/status/link，`NotContains` body 哨兵。

### TC-07 输出解析
- ignore / suggest / markdown 围栏 / 非法 JSON / 非法 decision / suggest 空文本 / 超长截断（120 rune）。

### TC-08 工具集合与 grant（V3）
- `petTools()`：`ai.pet_reaction.web_search=true` 时等于 server 的 `toolsForProfile("pet")`（含只读 `mcp_*search`）；`web_search=false` 时过滤掉 `Capabilities` 含 `web.search` 的工具（含裸注入 MCP 检索工具）；
- 断言包含 `list_dir`/`read_file`/`search_files`/`list_tasks`/`list_jobs`/`query_activity`/`recall`；逐项 `NotContains` `create_task`（无审批写工具例外）、`write_file`、`remember`、`update_memory`、`forget`、`run_pipeline`、`run_job`、`run_code`；
- `petGrant` 字段断言：`Profile="pet"`、`AllowedTools` 与 `AllowTools` 均等于 `petTools()` 名称集合、`AllowEntries` 为空 map、`AllowApproval=false`、`Stack=["agent:pet"]`、`Depth=0`；
- `authorizeTool`：以 `petGrant` 调用 `create_task`/`remember`/`update_memory`/`forget`（`NeedApproval=false`）及 `write_file`/`run_pipeline` → `Deny`，文案 `tool "..." is not allowed in current profile`；以无 `AllowedTools` 的 12-0a/12-0b grant 调用同一工具 → 保持旧行为（`Allow`/`write tool ...` 等）；
- 同时校验 PetMind 与 pet 聊天使用同一 helper/grant（不是各自手写名单）。

### TC-09 生成门禁
- `enabled=false` 或默认网关未配置时 `petReactionEnabled()` 为 false；`enqueuePetReaction` 不入队（或入队后不触发 AI，按实现断言）。

### TC-10 拉取接口
- 未带 token → 401；预置 1 条 → 首次 GET 返回 1 条、二次空数组；不同 org 不可见。

### TC-11 写入包装
- 测试 DB 插入返回 id>0 且行存在；开启/关闭配置对入队的影响；DB 关闭时返回错误且不 panic/不入队。

### TC-14 `/api/pet/attention` 校验与门禁
- 未登录 → 401；未知字段、非法 `module/objectType/mode/activityState`、`objectId` 超长/含换行、`recent` 超 10、请求体超限 → 400；合法 payload → 200 且工作记忆当前焦点更新；
- `ai.pet_attention.enabled=false` → 200 忽略，不更新工作记忆；
- 每用户高频请求超限 → 429（若使用独立限流器则用可注入时钟；至少覆盖 12 次/分钟窗口）；
- 请求不写业务审计（可断言 `shouldAuditHTTP("POST","/api/pet/attention")` 为 false）。

### TC-15 工作记忆
- 同 `(objectType,objectId,mode)` 多次上报合并、dwell 取大；不同用户/组织隔离；recent 超过 `max_recent` 丢最旧；注入时钟超 TTL 后查询为空；
- `petWorkingMemoryPrompt` 含当前模块/对象/模式/停留与 recent 摘要，不含任何额外自由文本字段（结构上无法携带）。

### TC-16 融合与节流
- 主动评估门禁：停留 < `min_dwell_seconds` 不评估；冷却内再次上报不评估；1 小时达 `max_evals_per_hour` 不再评估；worker 忙时多次上报合并为一次最新快照（可通过记录 stub 调用次数断言）；
- inbox 与 attention 触发均调用统一上下文组装：stub 网关捕获请求体，断言 system/prompt 同时包含触发段、工作记忆块、长期记忆块（预置一条 pinned memory），且不包含收件箱 `body` 哨兵；
- 工具 payload 只含 `petTools()`（即 pet Profile 工具；无 `create_task`/`write_file`/`run_pipeline` 等）；给 `aiChatAgentWith` 传入的 `Grant` 为 `petGrant`（断言 stub 或工具执行上下文中的 grant）；
- `suggest` 输出进入反应队列并带正确 `sourceKind`；`ignore`/非法 JSON 不入队。

### TC-17 记忆整理（V4）
- 解析 ops（add/update/delete）；`update/delete` 指向非 `source=pet` 记忆 id 时整条 op 被拒绝（不修改数据库）；v1 已有 `memories` 行保持不变；
- **F-03 来源隔离**：同内容已存在 `source=auto/chat/job/manual` 记忆时，桌宠 `add` 调用 `AddMemoryIfAbsent` 返回 `inserted=false` 且整理器跳过该条：既有行 `source/source_ref/tags/kind/pinned` 全部不变、`memories` 行数不增加；已有 `source=pet` 同内容时走 `update` 且仍只有一行；新内容 `add` 写入 `source="pet"`、`tags` 含 `"pet"`、kind 白名单；
- 单次 ops 超过 4 条截断；空 ops 不调用 DB；失败静默不影响主流程；
- 断言无新增表/迁移（沿用现有 schema，不执行迁移相关步骤）；
- **N-01 双向来源隔离**：`applyMemoryOps`（auto 抽取）对 `source=pet` 记忆的 `update`/`delete` 目标 id 不产生任何修改；auto `add` 同内容 pet 记忆时跳过不覆写（仍是 `source=pet`、原 tags/kind/pinned 不变）；auto 对非 pet 记忆的 add/update/delete 行为与既有测试一致（回归）。
- **N-06 助手记忆工具来源保护**：`execRemember` 同内容已存在 `source=pet` → 返回错误且原行不变、无新行；`execUpdateMemory`/`execForget` 指向 `source=pet` id → 返回错误（文案 `pet-sourced memories are managed by the pet organizer and cannot be modified by assistant tools`）且数据不变；非 pet 记忆的 remember/update_memory/forget 既有行为回归通过；不断言/不依赖不存在的记忆管理 HTTP API 或前端页面（N-08 已知非目标）。

### TC-18 桌宠聊天 `pet` 模式（V4）
- `aichat.go` 请求预处理：`pet=true` 时 `petMode=true`、`toolsOn=true`，`buildAIChatPayload` 的工具表名称序列等于 `petTools()`（不含写/执行工具）；普通 `pet=false` 仍为 `allTools()`；
- 消息上下文含 `petWorkingMemoryPrompt` 且长期记忆 `memoryPreamble` 存在（不重复注入）；
- `handleAIChat` 把 `petGrant`（含 `AllowedTools`）写入请求 ctx：`runToolWithApproval` 读取当前 grant，对 `write_file`/`create_task`/`remember`/`run_pipeline` 等幻觉调用授权为 `Deny` 时直接返回错误、不进入审批协调器（不产生 approval_request）、不执行工具；
- **F-04**：`pet=true` 完成时只调用 `asyncOrganizePetMemory(source=pet)`，不调用 `asyncExtractMemories(source=auto)`（可用 stub/计数断言）；`pet=false` 路径仍只调用 `asyncExtractMemories`；
- **F-02 回归**：普通 chat 先执行经审批的复合工具（`execChatTool` 清理零值）后，再调用 `write_file` 仍进入审批（`currentToolGrantFromIris` 对零值返回 ok=false）；
- `pet=false` 行为与既有测试一致（回归）。

### TC-19 工具授权扩展（V4）
- 构造 `grant{AllowedTools:{"read_file":true,...}}`：`authorizeTool` 对 `!NeedApproval` 但不在 AllowedTools 的 `create_task`/`recall`/其他只读工具 → `Deny` + `tool "..." is not allowed in current profile`；在 AllowedTools 内且 `!NeedApproval` → `Allow`；`AllowedTools == nil` 时保持 12-0a/12-0b 旧判定；
- 零值 `toolGrant{}` 经 `withToolGrant`/`iris` 设置后 `currentToolGrantFromIris` 返回 `ok=false`；`execChatTool` 执行复合工具后 `currentToolGrantFromIris` 不返回有效 grant；
- `go test -tags sqlite_fts5 ./internal/server/ -run 'TestToolRegistry|TestToolComposition|TestPet' -count=1` 全通过（既有 12-0 测试无回归，修改的测试仅为新增断言，不改既有期望）。

### TC-20 前端开关契约与敏感路由（V4，手工 + 既有测试更新）
- 更新既有 `frontend/tests/pet/stage10_4/...`、`stage10_6/...` 精确键契约测试：`PET_FEATURE_KEYS` 含 `attention`（8 项）、`PET_FEATURE_CONSENT_KEYS` 含 `attention`（6 项）、`PetFeatureConsentState`/`EMPTY_STATE` 含 `attention:false`；
- `PetFeatureConsent` provider/consumer 可 `getFlag/setFlag('attention')` 并回退默认 false；`FeatureFlags` 持久化版本兼容旧 7 键数据（缺失 `attention` 回退 false）；
- 手工验证：`/admin`、`/login`、`/m/*`、`/s/*` 及设置/资料页不采集；`/runs/:id` 等动态 id 仅来自视图适配器（RouteDescriptor 不含 params）；切页/隐藏/静音/关开关后停止上报并清空当前焦点。

### TC-12 前端构建
- `cd frontend && npm run build`（token 检查 + `vue-tsc --noEmit` + `vite build`），退出码 0。

### TC-13 后端构建
- `go build ./...`，退出码 0。

## 4. 执行环境与命令（授权后执行）

- 环境：Linux，仓库根 `/data/workspace/workbench`，Go 工具链与 Node/pnpm 依赖已就绪（以实际执行输出为准）。
- 后端定向测试：`CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/config/... ./internal/server/ -run 'TestPet|TestConfigPet' -count=1`
- 后端相关回归：`CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/server/ ./internal/config/...`
- 前端检查：`cd frontend && npm run build`

## 5. 未覆盖项与证明边界

| 项 | 原因 | 处理 |
|---|---|---|
| 真实模型建议质量 / 主动关注判断准确性 | 模型输出非确定 | 仅验证协议、上下文与门禁；上线观察，可配置关闭 |
| 真实浏览器主动关注采集、气泡展示与交互 | 遵循用户要求不新增/运行前端集成测试 | 由用户手工验证（关注开关、敏感页不采集、hover 回复、会话落库） |
| 审计/邮件记录接入 | 本阶段非目标 | 后续阶段设计与测试 |
| 极端突发压测 | 有界队列满丢弃、单 worker 为设计取舍 | 设计评审接受，不阻断 |
| 长期记忆语义质量 | 抽取 prompt 效果非确定 | 仅验证来源隔离/ops 校验/上限；可配置关闭整理 |

## 变更记录

- V1（2026-12-24）：初版测试计划（TC-01 ~ TC-13，仅 inbox 反应）。
- V2（2026-12-24）：按 `DEC-20261224-014` 范围扩展补充 TC-14 ~ TC-18（主动关注校验、工作记忆、融合节流、记忆整理、宠物聊天只读模式），更新测试资产、命令、未覆盖项；未执行任何测试。
- V3（2026-12-24）：按已验收 `stage12-0` 修订 TC-08/TC-16/TC-18：工具集合改断言 `toolsForProfile("pet")` 与 `petTools()` 过滤，新增 `petGrant`/`authorizeTool` 断言、聊天 `Deny` 直返与不审批校验，更新命令加 `-tags sqlite_fts5`；未执行。
- V4（2026-12-24）：按 `DEL-078` 修订：TC-08/TC-19 增加 `AllowedTools` 拒绝无审批写工具与零值 grant 回归；TC-17 增加 `AddMemoryIfAbsent` 来源不覆写断言；TC-18 增加跳过 auto 抽取与审批回归；新增 TC-20 前端 consent 键/敏感路由；更新测试资产与验收门禁 TC-01~TC-20；未执行。
- V5（2026-12-24）：按 `DEL-080` 补充 TC-17 N-01（auto 抽取不得 update/delete/覆写 `source=pet`，非 pet 行为保持）与测试资产 `aimemory_test.go`；未执行。
- V6（2026-12-24）：按 `DEL-081` 补充 TC-17 N-06（`remember`/`update_memory`/`forget` 不得覆写或修改 `source=pet` 记忆，非 pet 行为保持）；未执行。
- V7（2026-12-24）：按 `DEL-082` N-08 修正 N-06 断言：移除对“HTTP 记忆管理/用户删除接口”的依赖，固定错误文案；未执行。
