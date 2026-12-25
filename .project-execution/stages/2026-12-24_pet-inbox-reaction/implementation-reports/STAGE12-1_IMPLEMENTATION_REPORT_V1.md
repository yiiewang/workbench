# STAGE12-1 实施报告：桌宠主动感知、记忆与融合反应

## 首屏摘要（面向人）

- **一句话结论**：已按 `DEL-049` V7 实现主动关注/工作记忆、长期记忆整理与来源隔离、PetMind 融合消息与气泡拉取、`/api/ai/chat` pet 模式及前端 `attention` 开关/观察器/建议展示，并通过后端测试、Go 构建/vet 与前端构建。
- **当前状态**：`DEL-085` 提交，待独立实施审查与用户验收；未 commit/push/deploy。
- **关键要点**：
  1. 新增 `pet_attention.go`、`pet_reactor.go`、`pet_memory.go`；扩展 `tool_registry.go`（`AllowedTools`/零值 grant）、`ai.go`、`aichat.go`、`aimemory.go`/`aimemory_extract.go`、`internal/db/memories.go`、routes/audit/server/config；
  2. 前端新增 `AttentionObserver.ts`、`usePetFocus.ts`、`api/pet.ts`，扩展 `types.ts`/`FeatureFlags.ts`/`PetFeatureConsent.ts`、`usePetChat.ts`、`PetLayer.vue` 及 `RunView`/`TodoView` 适配器，并更新既有精确键测试；
  3. 已知范围边界：视图焦点适配器首批仅落地 Run（run id）与 Todo（task id query），文件/AI Chat/AiJobs 适配器未逐一接入（模块级 fallback 仍上报，动态 id 缺失）；记忆管理 HTTP API/页面按 N-13 不新增。
- **未决问题 / 风险**：真实模型/浏览器交互未验证；既有未提交前端改动纳入本阶段（`DEL-079`）；未提交部署。

> 文档类型：`IMPLEMENTATION_REPORT`
> Deliverable ID：`DEL-085`
> Stage ID：`stage12-1` / Task ID：`TASK-001`
> 日期：2026-12-24

## 1. 修改文件

| 文件 | 变更 |
|---|---|
| `internal/config/pet.go`（新增）、`config.go`、`config.yaml` | `PetReactionConfig`/`PetAttentionConfig`、缺省/合并、配置段 |
| `internal/server/server.go` | `petMu`/`petSubsys`/`petNowFunc` |
| `internal/server/pet_attention.go`（新增） | `POST /api/pet/attention` 校验/限流、工作记忆存储/TTL/摘要、评估门禁与入队、`petTools`/`petGrant` |
| `internal/server/pet_reactor.go`（新增） | 收件箱写入包装 `insertInboxMessage`、PetMind 队列/worker、`petReactionPrompt`/`parsePetReaction`、反应队列（org+user 隔离/TTL/上限）、`GET /api/pet/reactions` |
| `internal/server/pet_memory.go`（新增） | 桌宠记忆整理器（单飞、完成/关注触发、ops 校验、`source=pet` 写入/更新/删除） |
| `internal/server/tool_registry.go` | `AllowedTools` 授权扩展、`authorizeTool` 前置校验、`currentToolGrantFromIris` 零值视为无 |
| `internal/server/ai.go` | `aiChatRequest.Pet`；`runToolWithApproval` 优先当前 grant、`Deny` 直接返回 |
| `internal/server/aichat.go` | `pet` 模式工具表/工作记忆/petGrant、跳过 auto 抽取并触发桌宠整理器 |
| `internal/server/aimemory.go`、`aimemory_extract.go` | `source=pet` 双向来源保护（remember/update_memory/forget、auto 抽取） |
| `internal/db/memories.go` | `AddMemoryIfAbsent`（冲突不覆写既有来源） |
| `internal/server/routes.go`、`audit.go`、`aijob_trigger.go`、`aitools.go` | 路由注册、审计排除、3 处收件箱写入改用包装 |
| `internal/server/aitools.go` | `aiTools` 字面量移入 `init()` 打破新链路初始化循环（工具定义顺序/行为不变） |
| `internal/server/*_test.go`、`internal/config/pet_test.go` | 新增/追加测试（见测试报告） |
| `frontend/src/living-pet/attention/AttentionObserver.ts`、`frontend/src/composables/usePetFocus.ts`、`frontend/src/api/pet.ts`（新增） | 主动关注采集/焦点接口/建议与关注 API |
| `frontend/src/platform/events/types.ts`、`FeatureFlags.ts`、`PetFeatureConsent.ts` | `attention` 开关 key/默认/consent 状态与 provider |
| `frontend/src/api/ai.ts`、`usePetChat.ts`、`PetLayer.vue` | `chatStream` `pet` 选项、`presentSuggestion`、气泡建议轮询、关注开关、observer 生命周期 |
| `frontend/src/views/RunView.vue`、`TodoView.vue` | `usePetFocus` 适配器（run id / task id） |
| `frontend/tests/pet/stage10_4/...`、`stage10_6/...` | 更新精确键断言含 `attention` |
| `CHANGELOG.md` | `[Unreleased]` 12-1 条目 |

## 2. 与设计/评审注意点

- F-01/N-06/N-01 来源隔离与 `AllowedTools` 已实现；`remember`/`update_memory`/`forget`、auto 抽取、桌宠整理器互不覆写 `source=pet`。
- N-13 遵守：未新增记忆管理 HTTP API/页面。
- 偏差：`AttentionObserver` 以 `window.location.pathname` 做静态模块 fallback（不含动态参数），动态 id 仅来自 `usePetFocus` 适配器；首批适配器仅 Run/Todo，文件/任务计划/AI 对话动态焦点尚未接入，模块级 fallback 仍可上报。
- `git status` 中既有未提交前端桌宠聊天改动已按 `DEL-079` 纳入并在其上增量修改。

## 3. 验证结果

- 后端：`CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/server/ ./internal/config/... ./internal/db/... ./internal/pipeline/... -count=1` → 全部 `ok`（server 25.329s、config 0.008s、db 5.023s、pipeline 1.215s）。
- 构建/vet：`CGO_ENABLED=1 go build -tags sqlite_fts5 ./...`、`go vet` → 通过。
- 前端：`cd frontend && npm run build`（token 门禁 + `vue-tsc --noEmit` + `vite build`）→ 通过。
- 详见 `DEL-086`。

## 4. 实施审查 B-01 整改（2026-12-24）

- 修复 `frontend/src/views/TodoView.vue`：移除 `</template>` 后的错误 import，把 `setPetFocus`/`clearPetFocus` 导入放回 `<script>` 顶部。
- 修复 `frontend/src/composables/usePetFocus.ts`：允许 `objectType:'none' && objectId:'' && mode:'view'`（模块级/清空焦点），动态对象仍校验非空与安全字符。
- 修复 `frontend/src/living-pet/attention/AttentionObserver.ts`：关闭开关或命中敏感路由时清空 current/recent/lastObjectKey。
- 修复 `internal/server/pet_attention.go`/`pet_reactor.go`：`max_recent` 从 `ai.pet_attention` 配置生效。
- 同步更新 4 个旧前端精确键测试（legacy 7.2/7.3/8.2、stage9_2）为 8 键。
- 验证：`cd frontend && npm run build` 通过；`CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/server -run 'TestPet|TestToolGrantAllowedTools'` PASS；`go build -tags sqlite_fts5 ./...` PASS。

## 5. 实施复审 B-02 整改与剩余非阻断披露

- 修复 4 个旧前端核心测试（legacy 7.2/7.3/8.2、stage9_2）中默认/持久化 flags 断言为 8 键（含 `attention:false`，排序键含 `attention`）。
- 修复 `AttentionObserver.flush`：未开启或命中敏感路由时先 `resetOnDenied()` 清空 current/recent/lastObjectKey（修复关闭开关清空不可达）。
- 未整改非阻断项（如实披露）：文件/AI Chat/AiJobs 动态焦点适配器未接入（模块级 fallback 仍上报）；`max_recent` 无独立单测；HTTP 级/SSE stub/浏览器手工测试覆盖不足；`pet` 模式复合工具清零 grant 的边界场景未测。
- 复审复跑：`cd frontend && npm run build` 通过；定向 Go 测试与 `go build` 通过；4 个旧前端核心测试字符串断言已更新（未由 Maintainer 独立执行 Python 测试脚本，交由复审确认）。

## 6. 补齐轮：动态焦点适配器与 HTTP/stub 测试（2026-12-24，V2）

- 动态焦点适配器：`PetLayer.vue` 监听 `indexStore.activeTabPath` 上报文件指针（仅 `/file` 路由）；`AiChat.vue` 在面板打开（`panelOpen`）时上报 `ai-session` 焦点、关闭清空；`AiJobsView.vue` 以路由 `?id=`（`selected` 详情权威）上报 `job` 焦点。
- `usePetFocus.ts`：注册 sink 时补发已写入的初始焦点（避免首屏丢失）；新增 `clearPetFocusIfModule` 防止卸载/失活误清其它视图焦点。
- KeepAlive 适配：`RunView`/`TodoView`/`AiJobsView` 改用 `onActivated`/`onDeactivated` 上报/清空焦点，并在 watcher 内同步校验当前路由路径（`/runs/:id`、`/todo`、`/jobs`），避免缓存页在失活 hook 执行前响应全局路由变化导致焦点串台；保留 `onUnmounted` 清理。
- 独立实施审查 `DEL-095` FAIL（B-01 KeepAlive 失活/串台、B02 AiJobs 未用详情权威、B-03 测试断言不足）→ 整改；第 2 轮 `DEL-096` 关闭 B-02/B-03，B-01 残余 B-04（失活 watcher 在 post-flush 前触发覆盖文件焦点）→ 加入路由路径同步校验修复（Maintainer 自查，未再做第 3 轮独立审查；按 project-execution 规则每阶段最多 2 轮评审，残余风险交由用户决定）。
- 测试补齐：`pet_attention_test.go` 新增 `TestPetAttentionHTTP`（401/200/400、关闭配置返回 `ignored:true` 且不写工作记忆、反应空数组）与 `TestPetChatModePayloadAndPetMindStub`（`pet` 模式工具表严格等于 `petTools()`、注入工作记忆摘要、stub 网关下模型幻觉调用 `write_file` 被拒绝并断言第 2 轮工具结果 `tool not allowed: write_file`）。
- 验证：`CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/server/ ./internal/config/... ./internal/db/... ./internal/pipeline/... -count=1` 全部 PASS；`go build -tags sqlite_fts5 ./...` PASS；`cd frontend && npm run build` PASS。
