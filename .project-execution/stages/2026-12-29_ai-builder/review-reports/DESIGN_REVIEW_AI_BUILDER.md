# AI Builder（P3-2）详细设计 V1 第 1 轮独立设计审查报告

## 首屏摘要（面向人）

- **一句话结论**：**CONDITIONAL PASS**（0 项 BLOCKING；N-01~N-09 为 NON-BLOCKING 修订/实施期澄清项）。方向与边界成立：`internal/builder` 仅经 `business.ParseDefinition` 接收 LLM 输出，server 适配只调用 `CreateDraft`/`SaveDraft`/`Validate`/`Simulate`（绝不 `Publish`），无新表/迁移/HTTP/UI/`go.mod` 依赖；设计引用的全部符号、签名、行号与现状源码一致，关键安全/状态不变量可落地，T1~T7 基本可执行（T5 有既有 fake LLM 注册先例，T6 需自行固定路由快照基线）。不需再开设计审查轮次。
- **当前状态**：`DEL-271` 第 1 轮独立设计审查完成（仅静态只读；未修改任何源码、测试、配置、设计文档、Manifest 或 STAGES.md，仅创建本报告文件）；`DEL-270` V1 建议按 N-01~N-06 做一次轻量 V1.1 文字修订或在实施授权中一并落实后进入实施。
- **用户需要做什么**：可进入实施授权流程；建议授权时要求 Designer/Implementer 一并修订 N-01（`§1.1` 与 `§5.1` 的 Server 装配矛盾）、N-02（“零依赖”表述）、N-05/N-06（返回 DTO 字段来源与审计 `attempts` 语义）等文字澄清，并在实施/测试中落实 N-03、N-04、N-07、N-08、N-09。
- **关键要点**：
  1. **事实核对全部通过**：`business.ParseDefinition`（`internal/business/definition.go:88`，注释 87，`DisallowUnknownFields`+尾随拒绝+`ValidateDefinition`，限长 `MaxJSONBytes=64KiB` `:32`）、`ErrInputTooLarge`（`:29`）、`Service.CreateDraft` 返回 `(BusinessDefinition,BusinessVersion,error)`（`service.go:64`）、`SaveDraft` 返回 `(BusinessVersion,error)`（`:100`）、`Validate` 返回 `(BusinessVersion,error)`（`:150`）、`Simulate` 返回 `(SimulationResult,error)`（`:169`）、`GetDefinition` 返回 `(BusinessDefinition,error)`（`:291`）、`Publish`（`:180`）；`Server.aiChatCompletionWith(ctx, gw config.ChatGateway, payload map[string]any) (aiMessage,string,error)`（`aijob_agent.go:30-32`→`aiChatRound` `:47-85`→`capability.LLM.Round`）；`ChatConfig.Gateway(id) (ChatGateway,bool)`（`config.go:366-376`，空 id 走 `DefaultGateway`）；`(*db.DB).AppendDomainEvent(ctx, workflow.DomainEvent) error`（`workflow_versioning.go:367-378`，独立事务+`orID` 补 ID，`insertDomainEvent` `:46-53` 允许空 `workflow_id`/`execution_id`，`domain_events` DDL 无外键）；`app.go:104` `srv.business = newBusinessService(srv)`、`business_adapter.go:8-13`；`server.go:63` 已有 `business *business.Service`；`aipet.go:211-222` payload 先例（`max_tokens`/`temperature`/`_thinking:false`/`reasoning_effort:"none"`，且 `capability_providers.go:180-185` 证明 `_thinking:false` 优先于全局/网关 `Thinking`）；E2E 常量 76/38（`e2e_schema_digest.go:16-21`、`e2e_bootstrap.go:29` 38）。
  2. **安全边界成立**：LLM 回复只经 `ExtractJSON`→`ParseDefinition`；持久化只把已通过严格解码的 `RawJSON` 交给 `CreateDraft`/`SaveDraft`，二者再次调用 `ParseDefinition`（`service.go:68,104`），同一字符串确定性解析，`RawJSON` 与 `Result.Definition` 无不一致路径；prompt 不承担安全职责；payload 不带 `tools` 且 provider 不注入工具；`llmGenerator` 固定错误文案不泄露上游片段（`capability_providers.go:209-212` 确实会带上游片段，该要求必要）；审计 payload 明确不含需求原文与模型输出。
  3. **状态/一致性成立**：适配器只调用前四个方法与 `GetDefinition`，无 `Publish` 调用；`SaveDraft` 走 `InsertVersion`，`business_objects.go:143` 明确“只更新工作指针，不动 published_version_id / status”，T5 断言成立；草稿/validated 版本不影响记录解析（`publishedDefinition` 只按 `published_version_id`，`service.go:199-215`）；`GetDefinition` 在 LLM 调用前做 owner 隔离可行（`business_objects.go:269-272` 按 `id AND org_id AND user_id`，不存在/跨 owner 均为 `ErrNotFound`）；`Validate`/`Simulate` 失败后无补偿删除合理（P3-1 无删除接口）；审计非同事务已明示并给出理由。
  4. **非阻断残余（N-01~N-09）**：`§1.1:28` 的 `Server.builder *builder.Builder` 由 `newWithDeps` 装配与 `§5.1:132-135` 的仅 `builderEnabled bool`、不缓存 Builder、按请求网关构造直接矛盾（N-01）；“零依赖”与依赖 `internal/business` 表述不一致（N-02）；`ErrInvalidInput` 声称覆盖“名称非法”但无校验点（N-03）；ctx 取消传播与固定错误文案的衔接未写（N-04）；`BusinessDraftResult` 字段来源/失败路径语义未定义（N-05）；审计 `attempts` 字段歧义及写入时机（N-06）；T5/T6 可执行性细节（N-07）；`SaveDraft` 路径不向 LLM 注入既有定义上下文/提示词细项（N-08）；`Service.Simulate` 对非法 sample 返回 `Valid=false` 且 `err==nil`，与“失败返回错误”措辞不一致（N-09）。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-271` |
| Stage | `2026-12-29_ai-builder` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-29 |
| 文档类型 | `DESIGN_REVIEW`（第 1 轮独立设计审查） |
| 审查对象 | `DEL-270` AI Builder（P3-2）详细设计 V1（`DESIGN_AI_BUILDER.md`，206 行） |
| 前序决策 | `DEL-269` / `DEC-20261229-020`（范围 A：仅自然语言→声明式业务定义草案） |
| 上游基线 | `BASELINE-DECLARATIVE-BUSINESS-V1`（P3-1；E2E schema 38，Entries 76、UpFiles 38；38 up/38 down） |
| 依赖对照源码 | `internal/business/{definition.go,service.go,store.go,definition_test.go}`、`internal/db/{business_objects.go,workflow_versioning.go,e2e_schema_digest.go,e2e_bootstrap.go,migrations/000035_domain_events.up.sql}`、`internal/server/{app.go,server.go,business_adapter.go,business_adapter_test.go,aijob_agent.go,aipet.go,capability_providers.go,capability_providers_test.go,capability_wiring.go,e2e_probe.go,execution_shadow_test.go}`、`internal/config/config.go`、`internal/capability/{capability.go,registry.go}`、`.project-execution/stages/2026-12-29_declarative-business/design/DESIGN_DECLARATIVE_BUSINESS.md`（§4.2 事件矩阵、§5） |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer（非 Maintainer/Designer），未参与 P3-2 设计或实施；仅依据只读设计/治理文档与现状源码独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或实施授权。 |
| 本轮结论 | **CONDITIONAL PASS**（0 项 BLOCKING；N-01~N-09 为 NON-BLOCKING） |

---

## 审查对象版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-29_ai-builder/MANIFEST.md` | V2（`DEL-269` ACCEPTED、`DEL-270` V1 SUBMITTED；`DEL-271` 未登记） |
| 详细设计（受审） | `.../design/DESIGN_AI_BUILDER.md` | `DEL-270` V1（206 行） |
| 启动决策 | `.../decisions/DECISION_RECORD_BUILDER_DESIGN_SCOPE.md` | `DEL-269` / `DEC-20261229-020`（范围 A） |
| 依赖基线设计 | `.../stages/2026-12-29_declarative-business/design/DESIGN_DECLARATIVE_BUSINESS.md` | `DEL-255` V4（`DEL-259` CONDITIONAL PASS） |
| 格式参考 | `.../stages/2026-12-29_declarative-business/review-reports/DESIGN_REVIEW_DECLARATIVE_BUSINESS.md` | `DEL-256` |
| 仓库状态 | `/data/workspace/workbench` @ `6e202e9`（`git status` 仅治理文档未提交改动） | 只读 |

---

## 方法与限制

1. **静态只读核对**：逐节对照设计 `§1~§9` 与 P3-2 范围决策，核对现状源码的符号/签名/行号、`business.Service` 行为（`CreateDraft`/`SaveDraft`/`Validate`/`Simulate`/`GetDefinition`/`Publish`）、`dbBusinessStore`（`InsertVersion`/`GetDefinition`/事件写入）、`AppendDomainEvent`/`domain_events` DDL、`aiChatCompletionWith`/`aiChatRound`/provider payload 处理、`ChatConfig.Gateway`、capability Registry 单次注册语义、E2E schema 常量、既有测试夹具（`newExecutionShadowTestServer`/`newCapsTestRegistry`/`fakeLLMProvider`/`e2eRoutes`）。
2. **只读命令**：`git log/show --stat`、`git status`、`grep`/`sed` 读源码、`go doc`（`business.ParseDefinition`、`config.ChatConfig.Gateway`、`db.DB.AppendDomainEvent`）、`ls internal/db/migrations/*.up.sql|wc -l`（38）、`*.down.sql`（38）；未运行测试/构建，未修改任何文件（仅创建本报告）。
3. **限制**：结论针对 V1 文本的可实现性、安全边界、状态一致性、测试可执行性与文件边界，不验证尚未编写的实现行为；不评价 UX/提示词效果（LLM 输出质量由修复轮次与 `ParseDefinition` 兜底）。

---

## 发现清单

### BLOCKING

无。

### N-01（NON-BLOCKING，设计内部矛盾：Server 装配字段与是否缓存 Builder）

- **证据**：`DESIGN_AI_BUILDER.md:28`（§1.1 第 2 条）写“`Server.builder *builder.Builder` 由 `newWithDeps` 装配（nil-safe）”；`§5.1:132-135` 写“`Server` 新增字段 `builderEnabled bool` … Builder 实例按请求网关在调用时构造（网关可变），故不缓存 `*builder.Builder`”，且 T6（`:189`）按 `builderEnabled=false` 断言；`§6:175` 只写“`server.go`（新增字段）”，未指明字段名/类型。
- **影响**：按 §1.1 实现会成为启动期缓存单一网关的 Builder，与 `§5.2:144` 的可选 `Gateway` 按请求选择及 §5.1 明确结论冲突；两种实现都能自称符合设计，文件边界也不确定。
- **建议**：以 §5.1 为准，把 §1.1 第 2 条改为“`Server` 新增 `builderEnabled bool`（`newWithDeps` 装配 `newBuilderEnabled`），每次 `BuildBusinessDraft` 按解析后的网关构造 `builder.Builder`”，并在 §6 明确字段名。

### N-02（NON-BLOCKING，依赖表述：“零依赖”与依赖 `internal/business` 不一致）

- **证据**：首屏 `:5` 与 `DECISION_RECORD_BUILDER_DESIGN_SCOPE.md:7` 写“新增零依赖 `internal/builder`”，而 `§1.1:27` 写“仅依赖标准库与 `internal/business`”；设计实际需要 `business.Definition`、`business.MaxJSONBytes`、`business.ParseDefinition`、`business.ErrInputTooLarge`（`definition.go:66-71,29,32,88`），必依赖 `internal/business`；仓库亦无“internal 包只准依赖标准库”的检查（其它包注释只是自述，`internal/business` 本身也只依赖标准库）。
- **影响**：治理口径若字面理解“零依赖”会与本设计（以及“LLM 输出必须经 P3-1 `ParseDefinition`”的要求）冲突；不影响实现可行性。
- **建议**：统一表述为“无新增第三方/`go.mod` 依赖，仅依赖标准库与 `internal/business`”，并同步决策记录措辞。

### N-03（NON-BLOCKING，`ErrInvalidInput` 的“名称非法”无校验点）

- **证据**：`§4:61` 注释 `ErrInvalidInput // 空/超长需求、名称非法`；但 `builder.Request`（`:77-79`）只有 `Requirement`，`§4.1:106` 只校验需求；`§5.2:158-163` 流程未校验 `req.Name`（`:142` 注释“必填，trim 后非空；与 P3-1 CreateDraft 一致”）；`business.Service.CreateDraft`（`service.go:72-74`）在 **LLM 调用之后** 才以 `business.ErrInvalidDefinition` 拒绝空名称。
- **影响**：空 `Name` 会白调用一次（最多 3 次修复）LLM，且返回的哨兵与设计注释不一致；无数据破坏（CreateDraft 在写库前失败）。
- **建议**：在 `BuildBusinessDraft` 步骤 1 增加 `strings.TrimSpace(req.Name)==""`（新建路径）→ `builder.ErrInvalidInput`，或删除“名称非法”注释并说明透传 `business.ErrInvalidDefinition`；补对应测试。

### N-04（NON-BLOCKING，ctx 取消传播与 llmGenerator 固定错误文案的衔接未定义）

- **证据**：`§4.1:109` 要求“`gen.Generate` 错误 → 包装 `ErrGenerate` 立即返回……`ctx` 取消原样传播 `ctx.Err()`”；`§5.1:130` 要求 `llmGenerator` “错误只返回固定文案（不透传上游片段）”；`aiChatCompletionWith`/provider 会返回含上游片段的错误（`capability_providers.go:209-212`）。
- **影响**：若 `llmGenerator` 把 `context.Canceled/DeadlineExceeded` 也替换为固定文案，而 `Build` 仅 `errors.Is(err, context.X)` 判断，则 T3“ctx 取消传播”会失败；实现上可解但设计未写机制。
- **建议**：明确 `Build` 在包装 `ErrGenerate` 前检查 `ctx.Err()!=nil` 则直接返回 `ctx.Err()`（或 `llmGenerator` 对 `context.Canceled/DeadlineExceeded` 保留 `%w` 包装但绝不附加上游片段），确保“不泄露上游原文”与 T3 同时成立。

### N-05（NON-BLOCKING，`BusinessDraftResult` 字段来源与失败路径语义）

- **证据**：`§5.2:148-153` `BusinessDraftResult{Definition business.BusinessDefinition; Version business.BusinessVersion // status=validated; ...}`；`§5.2:159-164` 流程：步骤 2 `GetDefinition` 在 SaveDraft 之前取得旧元数据（`CurrentVersionID` 指向旧版本），步骤 4 `SaveDraft` 只返回 `(BusinessVersion,error)`（`service.go:100`），流程未说明是否在 `SaveDraft` 后重新 `GetDefinition`；`Validate` 失败时返回的 `Version` 只能是步骤 4 的 `draft` 版本，与注释 `status=validated` 不符；`Build` 返回 `ErrNoValidDraft` 携带 `Result{Attempts}` 时，入口是否把 `Attempts` 放进返回的 `BusinessDraftResult` 未写。
- **影响**：SaveDraft 路径可能返回过期的 `CurrentVersionID`；调用方无法从文档确定错误路径的 `Attempts`/`Version` 语义；无安全/数据影响。
- **建议**：明确 SaveDraft 后重新 `GetDefinition`（或说明返回旧元数据）；说明失败路径返回的 `Version` 状态与是否附带 `Attempts`；更新注释。

### N-06（NON-BLOCKING，审计事件 payload `attempts` 歧义、写入时机与 P3-1 事件边界）

- **证据**：`§5.3:168` payload `{definitionId, attempts, requirementRunes, gateway}` 声明“不含需求原文与模型输出”；`§8:199` 又说“审计 payload 只存长度/次数/网关”；若 `attempts` 实现为 `[]builder.Attempt`，其 `Error` 来自 `ParseDefinition` 错误摘要（`definition.go:146`/`:184`/`:192` 等含 `%q` 的具体值，可能是模型输出甚至模型回显的用户需求），会进入 `domain_events` 并违反“不含模型输出”。另 `§5.2:163` 步骤 6 在 Validate/Simulate 之后，若步骤 5 失败是否仍写 `builder_drafted` 未定；P3-1 设计事件矩阵（`DESIGN_DECLARATIVE_BUSINESS.md:264-279`）要求 `business.*` 事件“与状态变更同事务；不重复写”，本设计新增 `business.builder_drafted` 在 server 层独立事务写入（`:169-170` 已说明理由但未更新/豁免 P3-1 事件词汇与同事务约定）。
- **影响**：实现者可能把 `Attempts` 切片直接序列化进审计 payload 造成需求/输出片段落库；事件命名空间与同事务约定存在文档张力（不造成功能错误）。
- **建议**：明确 `attempts` 为整数次数（与 §8 一致）；明确 Validate/Simulate 失败时是否写审计；在 P3-1 事件矩阵或本设计 §5.3 记录该事件的例外（或改用 `builder.drafted` 命名空间避免扩展 `business.*` 契约）。

### N-07（NON-BLOCKING，T5/T6 可执行性细节）

- **证据**：
  - T5（`:188`）“真实 SQLite `business.Service` + fake LLM 注册到 capability Registry”可行且有先例：`capability_providers_test.go:48` `newCapsTestRegistry`、`:286-303` `fakeLLMProvider`、`:304-340` `TestLLMCapabilityReplace`（替换 `srv.caps`，因为 `capability.Registry.Register` 对同一能力只允许一次，重复返回 `ErrDuplicateProvider`，`registry.go:109-110`）；还需要在 `cfg.AI.Chat.Gateways` 配一个 `Enabled()` 网关（`APIKey`+`BaseURL`，`config.go:305,366`），否则步骤 1 直接 `ErrInvalidInput`。
  - T5“断言全程未产生 `business.definition_published` 事件”与“既有 `published_version_id` 不变”冲突：后者测试夹具需先 `Publish(v1)`（产生一条 `business.definition_published`），应改为断言 `BuildBusinessDraft` 调用前后该事件计数增量为 0（`db.ListDomainEvents` 可按 `orgID/userID/""/type` 查询，`workflow_versioning.go:380`）。
  - T6（`:189`）“路由表快照不变”：仓库当前无固定路由黄金基线（`e2e_probe.go:206-240` 只计算 `routeSetHash`，`e2e_probe_test.go` 仅断言非空）；可通过 `srv.App()` + `GetRoutesReadOnly()`/`e2eRoutes` 自行在测试内嵌快照或断言无 `builder/business` 新路由，但设计未指定基线来源。另 T5/T6 需注意 `builderEnabled` 仅在 `newWithDeps` 设置（`§5.1:135`），用 `&Server{}` 字面量测试时需显式设置或走 `newExecutionShadowTestServer`（`execution_shadow_test.go:24-47`）。
- **建议**：在 T5/T6 写明上述夹具细节（替换 `srv.caps`、配置网关、事件计数增量、路由快照基线来源/helper）。

### N-08（NON-BLOCKING，`DefinitionID` 路径缺乏既有定义上下文；Prompt 细项；`finish_reason`）

- **证据**：`§5.2:144,159-161` `DefinitionID` 路径仅 `GetDefinition` 校验元数据，未读取既有 `DefinitionJSON` 或传入 Prompt；`builder.Request`（`§4:77-79`）只有 `Requirement`，`UserPrompt(requirement)` 亦然。`§4.2:116-119` Prompt 约束未列字段选项约束（`min/max` 仅 number、`enum` 仅 enum、`maxLength` 仅 string、`guardValue` 类型须与 `guardField` 类型相容，见 `definition.go:156-185,262-289`）与 Rule↔Field 精确映射（P3-1 设计 `:255-258`）。`§5.1:129-130` 只取 `msg.Content`，未像 `aipet.go:236` 检查 `finish=="length"`/`ToolCalls`。
- **影响**：对既有定义“自然语言修改”时 v2 可能丢失原有字段（用户需口述全部内容）；Prompt 枚举不全降低一次成功率但仍由 `ParseDefinition` 兜底；截断回复会多耗一次修复。均为可用性/成功率问题。
- **建议**：如范围允许，在 `DefinitionID` 路径把当前版本 `DefinitionJSON`（截断）作为上下文传入 Prompt；补齐 Prompt 的字段选项/Rule 映射说明；`llmGenerator` 或 `Build` 把 `finish=="length"` 视为无效回复直接进入修复（不泄露上游）。

### N-09（NON-BLOCKING，`Simulate` 语义与“Simulate 返回错误”措辞不一致）

- **证据**：`§5.2:162,164` 写“步骤 4 之后的失败（Validate/Simulate 返回错误）”；但 `business.Simulate`（`definition.go:429-481`）与 `Service.Simulate`（`service.go:169-178`）对非法/不合规 `SampleJSON` **返回 `SimulationResult{Valid:false, RecordErrors:[...]}, nil`**，仅禁用/不存在/校验和错误才返回 error。
- **影响**：`SampleJSON` 非法时 `BuildBusinessDraft` 按设计会返回成功（`err=nil`）而 `Simulation.Valid=false`，调用方若只看 `err` 会误以为模拟通过；不影响草案已 `validated` 的事实。
- **建议**：在 §5.2 明确“`Simulation.Valid==false` 仍为成功返回，由调用方检查 `Simulation`”，或选择将其映射为错误/固定错误哨兵；T5 增加非法 `SampleJSON` 断言。

---

## 结论与是否可进入实施

- **整体结论**：**CONDITIONAL PASS**（**0 项 BLOCKING**；9 项 NON-BLOCKING：N-01~N-09）。
  - **通过的核心依据**：范围 A 与 `DEC-20261229-020` 一致；全部被引用的现状符号/签名/行号核实为真且语义一致；唯一严格入口 `ParseDefinition` 未被绕过（`RawJSON` 重解析确定性、无工具调用、固定上游错误、审计不含原文）；`SaveDraft` 不改 `published_version_id`（`business_objects.go:143`）、无 `Publish` 调用、草稿窗口不影响记录解析（`service.go:199-215`）、owner 隔离与 LLM 前校验可行；T1~T7 可执行（T5 可复用 `newCapsTestRegistry`/`fakeLLMProvider`，T6 需固定路由基线）；文件边界与实现需要一致（无遗漏文件：`app.go` 一行、`server.go` 一字段、新 `internal/builder` 与 `builder_adapter.go`/测试、`CHANGELOG.md` 及治理文档；`go.mod` 已有 testify 无需修改；E2E schema 保持 76/38/38）。
  - **非阻断修订建议**：优先修正 N-01（`§1.1` 与 `§5.1` Server 字段/缓存矛盾）、N-02（“零依赖”措辞）、N-05/N-06（DTO 来源与审计 `attempts`/写入时机）、N-09（`Simulate` 语义）；其余（N-03、N-04、N-07、N-08）在实施/测试中明确即可。
- **是否可进入实施**：**可按治理流程进入用户设计批准/实施授权**；无需再开设计审查轮次（上述 N 项建议随 V1.1 文字修订或实施记录落实）。**本审查结论不代表用户批准、验收或实施/提交授权。**
- **声明**：本次仅静态审查与只读命令，未修改任何源码、测试、配置、设计文档、Manifest、STAGES.md 或既有报告，仅创建本报告文件 `DESIGN_REVIEW_AI_BUILDER.md`（`DEL-271`）。Manifest 中 `DEL-271` 的登记与版本号由 Maintainer 后续按治理流程更新。
