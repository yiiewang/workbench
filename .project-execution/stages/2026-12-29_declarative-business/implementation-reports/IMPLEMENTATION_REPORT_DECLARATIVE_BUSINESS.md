# 声明式业务对象引擎（P3-1）实施报告

## 首屏摘要（面向人）

- **一句话结论**：按 `DEL-255` V4 完成迁移 000038、四表 SQLite Store（`dbBusinessStore` 包装）、`internal/business` 声明式校验/状态机/服务与 server 装配；无任意代码执行、无新 HTTP/前端/依赖。
- **当前状态**：实施与测试完成，待独立实施审查；未 commit/push/deploy。
- **关键要点**：
  1. `business_definitions`（`current_version_id`/`published_version_id` 双指针）+ `business_versions` + `business_records` + `business_events`；
  2. `ParseDefinition`/`ParseRecordData` 严格解码、封闭字段/规则/动作/守卫词汇表、canonical JSON/checksum、`SimulationResult` BFS 与 GuardBlocked 计数；
  3. `Service` + `dbBusinessStore`：draft→validated→published、SaveDraft 草稿窗口不动发布指针、发布不可变、仅数据 `UpdateRecord`、原子 `ApplyTransition` 与乐观并发；
  4. E2E schema 38 与 `CHANGELOG.md` 已更新。

## 实施审查 I-01/I-02 整改

- `dbBusinessStore.InsertRecord`/`UpdateRecord`/`ApplyTransition` 在事务内按当前 `published_version_id` 严格解析数据并调用 `ParseRecordData`/`ValidateRecord`、`UpdateRecord` 加载并校验当前发布版本定义、`ApplyTransition` 复验 checksum，杜绝直接 Store 绕过校验与发布竞态；补 bypass 回归断言。
- `ParseRecordData` 补 `MaxJSONBytes` 限长与 `ErrInputTooLarge`、尾随数据返回 `ErrInvalidRecord`；补超长/尾随断言。
- 复测：全量相关 `go test -tags sqlite_fts5`、`-race`、build、vet 全部 PASS。
