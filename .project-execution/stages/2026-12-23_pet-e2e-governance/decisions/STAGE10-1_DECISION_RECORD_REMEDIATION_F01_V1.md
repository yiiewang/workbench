# STAGE10-1 Decision Record：F-01 监听地址整改授权

> 文档类型：`DECISION_RECORD`
> 日期：2026-12-23
> Stage ID：`stage10-1`
> Task ID：`TASK-002`
> Deliverable ID：`DEL-015`（V1）

## DECISION RECORD：DEC-20261223-009

- Decision ID：`DEC-20261223-009`
- Project / Stage：Workbench / `stage10-1`（F-01 监听地址整改）
- Task ID：`TASK-002`
- Decision Type：实施授权（限定范围代码整改）
- Question：本次“授权整改”的具体范围是什么？（选项：仅F-01 / F-01+F-02 / F-01～F-04 / 自定义范围；问题背景：独立实施审查 `DEL-013` 结论 `CONDITIONAL PASS`，F-01 MEDIUM 为 `E2EConfig.Validate` 接受 `server.host="::1"`，但 `cmd/workbench/main.go` 使用 `fmt.Sprintf("%s:%d", host, port)` 拼出非法监听地址 `::1:<port>`。）
- Available Options：
  1. 仅F-01（推荐）：修复 F-01（MEDIUM）——仅修改 `cmd/workbench/main.go` 的监听地址拼接为 `net.JoinHostPort`，并补 `::1` 监听/配置测试（新增/修改对应 `*_test.go`）；完成后复跑相关 Go 测试并更新 `CHANGELOG`、Manifest 与实施记录；不动其他代码。
  2. F-01+F-02：在 F-01 基础上同时修复 F-02（OPEN 状态跨公开路由审计/限流写入业务表导致 Step A latch BROKEN）。
  3. F-01～F-04：修复 F-01～F-04（含 AI stub 控制 token 测试与 Harness 依赖表述矛盾）。
  4. 自定义范围：用户说明具体发现编号与允许修改文件范围。
- Selected Option：仅F-01（推荐）
- User Decision：用户选择“仅F-01（推荐）”。
- Authorization Scope：
  - 修改 `cmd/workbench/main.go`：将监听地址拼接改为 `net.JoinHostPort`（及为可测试性抽取等价地址拼接函数）；
  - 新增/修改对应 `*_test.go`（按 `a.go → a_test.go` 规则，预期新增 `cmd/workbench/main_test.go`）：覆盖 IPv4、IPv6 `::1`、空 host 的监听地址格式，并包含 `::1` loopback 实际监听测试（环境不支持时可显式跳过并记录）；
  - 复跑相关 Go 测试（至少 `./cmd/workbench/`、`./internal/config/`，并按需要执行 `go build`/全量受影响测试）；
  - 更新 `CHANGELOG.md`（`[Unreleased]` 记录 F-01 修复，遵守项目 Keep a Changelog 中文技术细节要求）；
  - 新建实施报告 `.project-execution/stages/2026-12-23_pet-e2e-governance/implementation-reports/STAGE10-1_IMPLEMENTATION_REPORT_F01_LISTEN_V1.md` 与测试报告 `.project-execution/stages/2026-12-23_pet-e2e-governance/test-reports/STAGE10-1_TEST_REPORT_F01_LISTEN_V1.md`，并更新 `.project-execution/project-management/DELIVERABLE_MANIFEST.md`。
- Explicitly Excluded Actions：修改 F-01 之外的业务代码/测试/配置/依赖（含 F-02～F-07 及设计已披露偏差的整改）、修改或迁移遗留 `docs/` 与 `frontend/src/pet2d/docs/`、修改既有已提交治理产物原文（仅允许 Manifest 状态/关系/哈希更新）、删除/回滚/重置现有未提交实现、用户验收、基线冻结、Git Commit、Git Push、部署
- Decision Timestamp：2026-12-23（平台提供日期，具体时刻 `UNKNOWN`）
- Related Deliverables：DEL-013 V1、DEL-015 V1、DEL-016 V1、DEL-017 V1、`.project-execution/project-management/DELIVERABLE_MANIFEST.md`
- Decision Status：`AUTHORIZATION_GRANTED`

## 补充说明

- 本授权严格限定于 F-01 整改及配套测试/CHANGELOG/治理记录写入；其余审查发现（F-02～F-07）与设计已披露偏差仍待用户另行决定整改或接受。
- 整改完成并更新证据后，不自动代表用户验收、独立复审完成或允许 Commit/Push/部署；上述操作仍需分别授权。
