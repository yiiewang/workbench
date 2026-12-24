# STAGE12-0 验收记录：tools 体系规范化 12-0a

## 首屏摘要（面向人）

- **一句话结论**：12-0a（tools 纯规范化）交付经独立实施审查 PASS 后，用户验收通过并接受 4 项非阻断已知项。
- **当前状态**：12-0a `ACCEPTED`；12-0b 未实施/未验收；阶段基线未冻结。
- **需要你做什么**：如需基线冻结/提交/部署请另行授权。
- **关键要点**：
  1. 交付：工具元数据/目录/别名/Profile/统一授权重构（行为等价）+ 基线夹具 + 新测试；
  2. 证据：`DEL-059` 实施报告、`DEL-060` 测试报告、`DEL-061` 独立实施审查（PASS）；
  3. 已知项：IR-NB-01~04（非阻断，接受）；
  4. 12-0b（复合嵌套保护）仍 FAIL B-01，未批准、未实施。
- **未决问题 / 风险**：12-0b 后续需修订设计并重新评审；未 commit/push/deploy。

> 文档类型：`ACCEPTANCE`
> Deliverable ID：`DEL-063`
> Stage ID：`stage12-0` / Task ID：`TASK-001`
> 日期：2026-12-24

## 验收核对

| 检查项 | 证据 | 结果 |
|---|---|---|
| 批准设计与授权 | `DEL-058`（`DEC-20261224-017`）批准 12-0a 设计并授权实施/测试 | 符合 |
| 实施交付 | `DEL-059`；源码修改 8 文件 + 新增 `tool_registry.go`/`tool_registry_test.go`/`testdata` 基线 + `CHANGELOG.md` | 存在且完整 |
| 测试结果 | `DEL-060`；`go test`（server/config/pipeline）、`go build`、`go vet` 均通过 | PASS |
| 独立实施审查 | `DEL-061`：PASS，0 BLOCKING，4 NON-BLOCKING | PASS |
| 范围合规 | 未触碰既有前端未提交改动；未实施 12-0b；未改 DB/配置/前端；未提交/部署 | 符合 |
| 用户验收决定 | `DEL-062`（`DEC-20261224-018`）：验收通过（接受已知项） | ACCEPTED |

## 已接受已知项（来自 `DEL-061`）

1. IR-NB-01：`web.search` 规则文档措辞与实现边界（实现保持旧行为）；
2. IR-NB-02：少量测试计划断言未直接覆盖（测试报告表述强于直接断言部分）；
3. IR-NB-03：`toolsByNames` 空名单返回 nil 而旧 `scheduledAgentTools` 返回非 nil 空切片（内部不可观测）；
4. IR-NB-04：对话入口对 `Deny` 未显式处理（当前不可达的防御性分支）。

## 未完成事项

- 12-0b 设计仍 FAIL（B-01），未实施、未验收。
- 阶段基线冻结、Commit、Push、部署未授权。
