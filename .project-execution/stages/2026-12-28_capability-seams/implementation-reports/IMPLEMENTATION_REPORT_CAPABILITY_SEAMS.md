# Capability 首批 seam（P1-S4）实施报告

## 首屏摘要（面向人）

- **一句话结论**：按 `DEL-149` V2 完成 `internal/capability`（接口/Registry/哨兵）与 server 默认 Provider 适配，迁移 FS 4 工具、MCP 桥接、Notify 发送工具、`aiChatRound`、S3 workspace helpers；行为等价、无迁移/路由/前端/依赖变更。
- **当前状态**：实施与测试完成，待独立实施审查；未 commit/push。
- **关键要点**：
  1. `internal/capability`：Registry（typed-nil/重复/未知能力校验、零值安全）+ FS/LLM/MCP/Notify/Store/Web 接口与 DTO；
  2. `internal/server/capability_providers.go`：`localFSProvider`（FSError/校验顺序/Search 使用传入 ctx/500 rune 截断）、`openAICompatLLMProvider`（`_thinking` 最高优先级 + payload 浅克隆 + Type/Usage 映射）、`httpMCPProvider`（有序 clients、schema 归一）、`defaultNotifyProvider`（`sendEmailFor` 保留 UserName/AllowWrite/CC/审计/`user.notify`/bus nil 错误）、`workspaceStoreProvider`（动态读取 `s.workspaces`、nil no-op、ListByTask 转换）；
  3. `capability_wiring.go`：按 `capabilities.*` 配置构建 Registry，未知 provider 报 `init capabilities:` 前缀；`Server.capabilities()` nil-safe 懒构建；
  4. 迁移：`execListDir/Read/Write/SearchFiles`、`initMCPTools`（新增重名错误）/`mcpToolExec`、`execNotifyUser/execSendEmail`、`workspace_*` helpers、`aiChatRound`；`pathfs.go` 增加 `cfg==nil` 安全默认；
  5. 配置 `CapabilitiesConfig` + `config.yaml`；N 项补齐：`StoreArtifact` 含 OrgID/UserID、非 bool `_thinking` 删除、topK/offset/limit 由工具解析后传入 Provider、Notify 哨兵迁至 capability、零值 Registry 懒初始化。
- **未决问题 / 风险**：LLM 主对话 SSE 路径与 `web` 未迁移（S5）；既有 email 测试 helper race 未改。
