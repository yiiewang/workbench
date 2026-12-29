# 工作流版本化底座（P2-1）实施报告

## 首屏摘要（面向人）

- **一句话结论**：按 `DEL-211` V3 完成三表迁移、`internal/workflow` 契约/服务、SQLite Store、server 适配与 `jobs.target_json` 版本引用兼容；E2E schema 摘要重算至 35。
- **当前状态**：实施与测试完成，待独立实施审查；未 commit/push/deploy。
- **关键要点**：
  1. 迁移 `000034_workflow_versioning`（`workflow_definitions`/`workflow_versions`）与 `000035_domain_events`；
  2. `internal/workflow`：同构 DTO（含 `needs` 无 omitempty）、canonical JSON + sha256、状态机与错误哨兵、生命周期事件矩阵；
  3. `internal/db/workflow_versioning.go`：版本+事件原子事务、发布不可变、回滚只切 `current_version_id`、owner 隔离；
  4. `internal/server/workflow_adapter.go` 与 `aijob_target.go`：Service 装配、可选 `workflowVersionId` 引用已发布版本、旧内联定义零回归；
  5. E2E 摘要常量/清单/基线测试同步至 35（Entries 70、UpFiles 35）；`CHANGELOG.md` 已补。

## 实施审查 I-01 整改

- `Service.Simulate` 为 `workflow.simulated` 事件补 `WorkflowID = id`；`DB.RecordSimulation` 强制要求非空 `WorkflowID` 并校验 owner/存在性；`memStore` 同步；SQLite 测试补 `Simulate` 事件矩阵与跨 owner 拒绝断言。
- 复测：全量相关 `go test -tags sqlite_fts5`、`-race`、build、vet 全部 PASS。
