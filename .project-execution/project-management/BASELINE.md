# BASELINE（项目级基线索引）

> 文档类型：`BASELINE`（项目级固定文档）
> 日期：2026-12-24
> Deliverable ID：`DEL-030`（V1）

## 当前正式基线

| 项 | 值 |
|---|---|
| Baseline ID | `BASELINE-STAGE10-1-V1` |
| Project / Stage | Workbench / `stage10-1` |
| 冻结时间 | 2026-12-24（平台提供日期，具体时刻 `UNKNOWN`） |
| 基线状态 | `FROZEN` |
| 阶段基线记录 | `.project-execution/stages/2026-12-23_pet-e2e-governance/baseline/STAGE10-1_BASELINE_DELIVERABLES_V1.md`（`DEL-029` V1） |
| 交付物清单 | `.project-execution/stages/2026-12-23_pet-e2e-governance/MANIFEST.md` |
| 阶段验收 Decision Record | `DEC-20261224-001`（`DEL-026`，验收通过/接受已知项） |
| 验收记录 | `DEL-027`（`.project-execution/stages/2026-12-23_pet-e2e-governance/acceptance/STAGE10-1_ACCEPTANCE_DELIVERABLES_V1.md`） |
| L2-DOC 授权依据 | `DEC-20261224-002`（`DEL-028`，授权基线冻结） |

## 纳入产物概览

- 当前基线纳入 `stage10-1` 的 23 项当前权威版本：`DEL-001`、`DEL-002`、`DEL-005`、`DEL-006`、`DEL-009`～`DEL-027`（版本与路径清单见 `DEL-029`；各产物哈希锚点见 Manifest）。
- 归档历史版本（不参与当前基线指针）：`DEL-003` V1、`DEL-004` V1、`DEL-007` V2、`DEL-008` V2。
- 已接受已知项（验收记录 `DEL-027`）：`DEL-010` V3 §6 设计已披露偏差 11 项、`DEL-020` LOW-3/INFO-2、`DEL-025` LOW-1 + 5 INFO；整改方案草案见 `DEL-031`（未实施、未授权）。

## 阶段基线：stage12-0（V2，当前，完整 12-0a + 12-0b）

| 项 | 值 |
|---|---|
| Baseline ID | `BASELINE-STAGE12-0-V2` |
| Project / Stage | Workbench / `stage12-0`（完整：12-0a + 12-0b） |
| 冻结时间 | 2026-12-24（平台提供日期，具体时刻 `UNKNOWN`） |
| 基线状态 | `FROZEN`（纳入产物 `BASELINED`） |
| 替代关系 | 替代 `BASELINE-STAGE12-0A-V1`（历史保留，仅 12-0a） |
| 阶段基线记录 | `.project-execution/stages/2026-12-24_tools-normalization/baseline/STAGE12-0_BASELINE_V2_TOOLS_NORMALIZATION.md`（`DEL-075` V1） |
| 交付物清单 | `.project-execution/stages/2026-12-24_tools-normalization/MANIFEST.md` |
| 12-0a 验收 | `DEC-20261224-018`（`DEL-062`）/ `DEL-063` |
| 12-0b 验收 | `DEC-20261224-021`（`DEL-072`）/ `DEL-073` |
| 基线更新/提交授权 | `DEC-20261224-022`（`DEL-074`，基线更新 + Git Commit；不含 Push/部署） |

- 纳入范围：`DEL-052`~`DEL-073` 当前权威版本 + 12-0a/12-0b 源码、测试、基线夹具与 CHANGELOG 快照（哈希清单见 `DEL-075`）。
- 未纳入：`stage12-1` 文档、既有未提交前端桌宠改动。

## 历史基线：stage12-0A（V1，仅 12-0a，已由 V2 替代）

| 项 | 值 |
|---|---|
| Baseline ID | `BASELINE-STAGE12-0A-V1` |
| Project / Stage | Workbench / `stage12-0`（仅 12-0a；12-0b 未实施/不在范围） |
| 冻结时间 | 2026-12-24（平台提供日期，具体时刻 `UNKNOWN`） |
| 基线状态 | `FROZEN`（纳入的 12-0a 产物 `BASELINED`） |
| 阶段基线记录 | `.project-execution/stages/2026-12-24_tools-normalization/baseline/STAGE12-0_BASELINE_TOOLS_NORMALIZATION.md`（`DEL-065` V1） |
| 交付物清单 | `.project-execution/stages/2026-12-24_tools-normalization/MANIFEST.md` |
| 验收 Decision Record | `DEC-20261224-018`（`DEL-062`，验收通过/接受已知项） |
| 验收记录 | `DEL-063`（`.project-execution/stages/2026-12-24_tools-normalization/acceptance/STAGE12-0_ACCEPTANCE_TOOLS_NORMALIZATION.md`） |
| 基线冻结/提交授权 | `DEC-20261224-019`（`DEL-064`，基线冻结 + Git Commit；不含 Push/部署） |

- 纳入范围：`DEL-052`~`DEL-063` 当前权威版本 + 12-0a 源码/测试/基线夹具/CHANGELOG（哈希清单见 `DEL-065`）。
- 未纳入：`12-0b` 复合嵌套保护（设计仍 FAIL B-01）；`stage12-1` 文档；既有未提交前端桌宠改动。

## 阶段基线：stage12-1（桌宠主动感知、记忆与融合反应）

| 项 | 值 |
|---|---|
| Baseline ID | `BASELINE-STAGE12-1-V1` |
| Project / Stage | Workbench / `stage12-1` |
| 冻结时间 | 2026-12-24（平台提供日期，具体时刻 `UNKNOWN`） |
| 基线状态 | `FROZEN` |
| 阶段基线记录 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/baseline/STAGE12-1_BASELINE_V1.md`（`DEL-093` V1） |
| 交付物清单 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/MANIFEST.md` |
| 验收 Decision Record | `DEC-20261224-026`（`DEL-090`）/ `DEL-091` |
| 实施审查 | `DEL-089` CONDITIONAL PASS（0 阻断） |
| 基线/提交/推送/部署授权 | `DEC-20261224-027`（`DEL-092`） |

- 纳入范围：`DEL-047`~`DEL-091` 当前权威版本 + 12-1 后端/前端/配置/CHANGELOG 快照（哈希见 `DEL-093`）。
- 已接受剩余非阻断范围：动态焦点适配器部分未接、HTTP/SSE/浏览器手工覆盖不足等（见验收记录/测试报告）。

## 阶段基线：stage12-1-V2（补齐轮：动态焦点适配器）

| 项 | 值 |
|---|---|
| Baseline ID | `BASELINE-STAGE12-1-V2` |
| Project / Stage | Workbench / `stage12-1`（目录 `2026-12-24_pet-inbox-reaction`） |
| 冻结时间 | 2026-12-24（平台提供日期，具体时刻 `UNKNOWN`） |
| 基线状态 | `FROZEN`（在 `BASELINE-STAGE12-1-V1` 基础上追加，不替代 V1） |
| 阶段基线记录 | `.project-execution/stages/2026-12-24_pet-inbox-reaction/baseline/BASELINE_PET_FOCUS_COMPLETION.md`（`DEL-098`） |
| 实施审查 | `DEL-095` FAIL / `DEL-096` FAIL（仅 B-04）→ B-04 由 Maintainer 自查修复 |
| 基线/提交/推送/部署授权 | `DEC-20261224-028`（`DEL-097`） |

- 纳入范围：文件/AI Chat/AiJobs 动态焦点适配器、`usePetFocus` 补发与模块级清理、KeepAlive 生命周期修复、`pet_attention_test.go` HTTP/stub 测试、`CHANGELOG.md`（哈希见 `DEL-098`）。
- 残余风险：B-04 自查无独立审查；真实浏览器手工验证未执行；N-02/N-03/N-04 等非阻断保留。

## 阶段基线：2026-12-25_core-foundation（P0-S1 Core 骨架）

| 项 | 值 |
|---|---|
| Baseline ID | `BASELINE-CORE-FOUNDATION-V1` |
| Project / Stage | Workbench / `2026-12-25_core-foundation` |
| 冻结时间 | 2026-12-25 |
| 基线状态 | `FROZEN` |
| 阶段基线记录 | `.project-execution/stages/2026-12-25_core-foundation/baseline/BASELINE_CORE_FOUNDATION_V1.md`（`DEL-118`） |
| 交付物清单 | `.project-execution/stages/2026-12-25_core-foundation/MANIFEST.md` |
| 设计审查 | `DEL-109` PASS（0 阻断） |
| 实施审查 | `DEL-114` PASS（0 阻断） |
| 用户验收 | `DEC-20261225-005`（`DEL-115`）/ `DEL-116` |
| 基线/提交/推送授权 | `DEC-20261225-006`（`DEL-117`）；用户已部署 `8827abdd8ff0b69694d6599e3501e6f8d3468d7f`（`8827abd`）（`make run`, `:8001`） |

## 阶段基线：2026-12-25_execution-event-log（P0-S2 事件与执行日志底座）

| 项 | 值 |
|---|---|
| Baseline ID | `BASELINE-EXECUTION-EVENT-LOG-V1` |
| Project / Stage | Workbench / `2026-12-25_execution-event-log` |
| 冻结时间 | 2026-12-25 |
| 基线状态 | `FROZEN` |
| 阶段基线记录 | `.project-execution/stages/2026-12-25_execution-event-log/baseline/BASELINE_EXECUTION_EVENT_LOG_V1.md`（`DEL-134`） |
| 交付物清单 | `.project-execution/stages/2026-12-25_execution-event-log/MANIFEST.md` |
| 设计审查 | `DEL-125` CONDITIONAL PASS（0 阻断） |
| 实施审查 | `DEL-130` PASS（0 阻断） |
| 用户验收 | `DEC-20261225-009`（`DEL-131`）/ `DEL-132` |
| 基线/提交/推送授权 | `DEC-20261225-010`（`DEL-133`）；用户已部署 `8827abdd8ff0b69694d6599e3501e6f8d3468d7f`（`8827abd`）（`make run`, `:8001`） |

## 阶段基线：2026-12-25_workspace-artifact（P0-S3 Workspace/Artifact 元数据）

| 项 | 值 |
|---|---|
| Baseline ID | `BASELINE-WORKSPACE-ARTIFACT-V1` |
| Project / Stage | Workbench / `2026-12-25_workspace-artifact` |
| 冻结时间 | 2026-12-25 |
| 基线状态 | `FROZEN` |
| 阶段基线记录 | `.project-execution/stages/2026-12-25_workspace-artifact/baseline/BASELINE_WORKSPACE_ARTIFACT_V1.md`（`DEL-147`） |
| 交付物清单 | `.project-execution/stages/2026-12-25_workspace-artifact/MANIFEST.md` |
| 设计审查 | `DEL-139` CONDITIONAL PASS（0 阻断） |
| 实施审查 | `DEL-143` CONDITIONAL PASS（0 阻断；N 补强完成） |
| 用户验收 | `DEC-20261225-013`（`DEL-144`）/ `DEL-145` |
| 基线/提交/推送授权 | `DEC-20261225-014`（`DEL-146`）；用户已部署 `8827abdd8ff0b69694d6599e3501e6f8d3468d7f`（`8827abd`）（`make run`, `:8001`） |

## 阶段基线：2026-12-28_capability-seams（P1-S4 Capability 首批 seam）

| 项 | 值 |
|---|---|
| Baseline ID | `BASELINE-CAPABILITY-SEAMS-V1` |
| Project / Stage | Workbench / `2026-12-28_capability-seams` |
| 冻结时间 | 2026-12-28 |
| 基线状态 | `FROZEN` |
| 阶段基线记录 | `.project-execution/stages/2026-12-28_capability-seams/baseline/BASELINE_CAPABILITY_SEAMS_V1.md`（`DEL-159`） |
| 交付物清单 | `.project-execution/stages/2026-12-28_capability-seams/MANIFEST.md` |
| 设计审查 | `DEL-151` CONDITIONAL PASS（0 阻断） |
| 实施审查 | `DEL-155` CONDITIONAL PASS（0 阻断） |
| 用户验收 | `DEC-20261228-003`（`DEL-156`）/ `DEL-157` |
| 基线/提交/推送授权 | `DEC-20261228-004`（`DEL-158`）；用户已部署 `8827abdd8ff0b69694d6599e3501e6f8d3468d7f`（`8827abd`）（`make run`, `:8001`） |

## 阶段基线：2026-12-28_agent-runtime（P1-S5-1 Agent Runtime 与工具执行管线）

| 项 | 值 |
|---|---|
| Baseline ID | `BASELINE-AGENT-RUNTIME-V1` |
| Project / Stage | Workbench / `2026-12-28_agent-runtime` |
| 冻结时间 | 2026-12-28 |
| 基线状态 | `FROZEN` |
| 阶段基线记录 | `.project-execution/stages/2026-12-28_agent-runtime/baseline/BASELINE_AGENT_RUNTIME_V1.md`（`DEL-173`） |
| 交付物清单 | `.project-execution/stages/2026-12-28_agent-runtime/MANIFEST.md` |
| 设计审查 | `DEL-164` CONDITIONAL PASS（0 阻断） |
| 实施审查 | `DEL-169` CONDITIONAL PASS（0 阻断） |
| 用户验收 | `DEC-20261228-007`（`DEL-170`）/ `DEL-171` |
| 基线/提交/推送授权 | `DEC-20261228-008`（`DEL-172`）；用户已部署 `8827abdd8ff0b69694d6599e3501e6f8d3468d7f`（`8827abd`）（`make run`, `:8001`） |

## 阶段基线：2026-12-28_streaming-runtime（P1-S5-2A/B 流式 Runtime 与 LLM 流式能力）

| 项 | 值 |
|---|---|
| Baseline ID | `BASELINE-STREAMING-RUNTIME-V1` |
| Project / Stage | Workbench / `2026-12-28_streaming-runtime` |
| 冻结时间 | 2026-12-28 |
| 基线状态 | `FROZEN` |
| 阶段基线记录 | `.project-execution/stages/2026-12-28_streaming-runtime/baseline/BASELINE_STREAMING_RUNTIME_V1.md`（`DEL-189`） |
| 交付物清单 | `.project-execution/stages/2026-12-28_streaming-runtime/MANIFEST.md` |
| 设计审查 | `DEL-180` CONDITIONAL PASS（0 阻断） |
| 实施审查 | `DEL-185` CONDITIONAL PASS（0 阻断） |
| 用户验收 | `DEC-20261228-011`（`DEL-186`）/ `DEL-187` |
| 基线/提交/推送授权 | `DEC-20261228-012`（`DEL-188`）；用户已部署 `8827abdd8ff0b69694d6599e3501e6f8d3468d7f`（`8827abd`）（`make run`, `:8001`） |

## 阶段基线：2026-12-28_web-session-verification（P1-S5-3A/B ai_sessions 双轨校验与 web Provider）

| 项 | 值 |
|---|---|
| Baseline ID | `BASELINE-WEB-SESSION-V1` |
| Project / Stage | Workbench / `2026-12-28_web-session-verification` |
| 冻结时间 | 2026-12-29 |
| 基线状态 | `FROZEN` |
| 阶段基线记录 | `.project-execution/stages/2026-12-28_web-session-verification/baseline/BASELINE_WEB_SESSION_V1.md`（`DEL-203`） |
| 交付物清单 | `.project-execution/stages/2026-12-28_web-session-verification/MANIFEST.md` |
| 设计审查 | `DEL-194` CONDITIONAL PASS（0 阻断） |
| 实施审查 | `DEL-199` CONDITIONAL PASS（0 阻断） |
| 用户验收 | `DEC-20261229-001`（`DEL-200`）/ `DEL-201` |
| 基线/提交/推送授权 | `DEC-20261229-002`（`DEL-202`）；用户已部署 `8827abdd8ff0b69694d6599e3501e6f8d3468d7f`（`8827abd`）（`make run`, `:8001`） |

## 阶段基线：2026-12-29_workflow-versioning（P2-1 工作流版本化底座）

| 项 | 值 |
|---|---|
| Baseline ID | `BASELINE-WORKFLOW-VERSIONING-V1` |
| Project / Stage | Workbench / `2026-12-29_workflow-versioning` |
| 冻结时间 | 2026-12-29 |
| 基线状态 | `FROZEN` |
| E2E schema | `35`（Entries 70、UpFiles 35） |
| 阶段基线记录 | `.project-execution/stages/2026-12-29_workflow-versioning/baseline/BASELINE_WORKFLOW_VERSIONING_V1.md`（`DEL-223`） |
| 交付物清单 | `.project-execution/stages/2026-12-29_workflow-versioning/MANIFEST.md` |
| 设计审查 | `DEL-214` CONDITIONAL PASS（0 阻断） |
| 实施审查 | `DEL-219` PASS（0 阻断） |
| 用户验收 | `DEC-20261229-006`（`DEL-220`）/ `DEL-221` |
| 基线/提交/推送授权 | `DEC-20261229-007`（`DEL-222`）；本阶段未部署 |

## 阶段基线：2026-12-29_workspace-profile-patterns（P2-2 Workspace Profile 与渐进式固化）

| 项 | 值 |
|---|---|
| Baseline ID | `BASELINE-PROFILE-PATTERN-V1` |
| Project / Stage | Workbench / `2026-12-29_workspace-profile-patterns` |
| 冻结时间 | 2026-12-29 |
| 基线状态 | `FROZEN` |
| E2E schema | `36`（Entries 72、UpFiles 36） |
| 阶段基线记录 | `.project-execution/stages/2026-12-29_workspace-profile-patterns/baseline/BASELINE_PROFILE_PATTERN_V1.md`（`DEL-239`） |
| 交付物清单 | `.project-execution/stages/2026-12-29_workspace-profile-patterns/MANIFEST.md` |
| 设计审查 | `DEL-230` CONDITIONAL PASS（0 阻断） |
| 实施审查 | `DEL-235` PASS（0 阻断） |
| 用户验收 | `DEC-20261229-010`（`DEL-236`）/ `DEL-237` |
| 基线/提交/推送授权 | `DEC-20261229-011`（`DEL-238`）；本阶段未部署 |

## 阶段基线：2026-12-29_runtime-plugins（P2-3 运行期插件机制）

| 项 | 值 |
|---|---|
| Baseline ID | `BASELINE-RUNTIME-PLUGINS-V1` |
| Project / Stage | Workbench / `2026-12-29_runtime-plugins` |
| 冻结时间 | 2026-12-29 |
| 基线状态 | `FROZEN` |
| E2E schema | `37`（Entries 74、UpFiles 37） |
| 阶段基线记录 | `.project-execution/stages/2026-12-29_runtime-plugins/baseline/BASELINE_RUNTIME_PLUGINS_V1.md`（`DEL-253`） |
| 交付物清单 | `.project-execution/stages/2026-12-29_runtime-plugins/MANIFEST.md` |
| 设计审查 | `DEL-243` CONDITIONAL PASS（0 阻断） |
| 实施审查 | `DEL-249` PASS（0 阻断） |
| 用户验收 | `DEC-20261229-014`（`DEL-250`）/ `DEL-251` |
| 基线/提交/推送授权 | `DEC-20261229-015`（`DEL-252`）；用户已部署 `8827abdd8ff0b69694d6599e3501e6f8d3468d7f`（`8827abd`）（`make run`, `:8001`） |

## 阶段基线：2026-12-29_declarative-business（P3-1 声明式业务对象引擎）

| 项 | 值 |
|---|---|
| Baseline ID | `BASELINE-DECLARATIVE-BUSINESS-V1` |
| Project / Stage | Workbench / `2026-12-29_declarative-business` |
| 冻结时间 | 2026-12-29 |
| 基线状态 | `FROZEN` |
| E2E schema | `38`（Entries 76、UpFiles 38） |
| 阶段基线记录 | `.project-execution/stages/2026-12-29_declarative-business/baseline/BASELINE_DECLARATIVE_BUSINESS_V1.md`（`DEL-268`） |
| 交付物清单 | `.project-execution/stages/2026-12-29_declarative-business/MANIFEST.md` |
| 设计审查 | `DEL-259` CONDITIONAL PASS（0 阻断） |
| 实施审查 | `DEL-264` PASS（0 阻断） |
| 用户验收 | `DEC-20261229-018`（`DEL-265`）/ `DEL-266` |
| 基线/提交/推送授权 | `DEC-20261229-019`（`DEL-267`）；本阶段未部署 |

## 阶段基线：2026-12-29_ai-builder（P3-2 AI Builder）

| 项 | 值 |
|---|---|
| Baseline ID | `BASELINE-AI-BUILDER-V1` |
| Project / Stage | Workbench / `2026-12-29_ai-builder` |
| 冻结时间 | 2026-12-29 |
| 基线状态 | `FROZEN` |
| E2E schema | `38`（无迁移，Entries 76、UpFiles 38） |
| 阶段基线记录 | `.project-execution/stages/2026-12-29_ai-builder/baseline/BASELINE_AI_BUILDER_V1.md`（`DEL-279`） |
| 交付物清单 | `.project-execution/stages/2026-12-29_ai-builder/MANIFEST.md` |
| 设计审查 | `DEL-271` CONDITIONAL PASS（0 阻断） |
| 实施审查 | `DEL-275` PASS（0 阻断） |
| 用户验收 | `DEC-20261229-022`（`DEL-276`）/ `DEL-277` |
| 基线/提交/推送授权 | `DEC-20261229-023`（`DEL-278`）；部署由用户自行执行 |

## 阶段基线：2026-12-30_ai-builder-http（P3-2b AI Builder HTTP 入口）

| 项 | 值 |
|---|---|
| Baseline ID | `BASELINE-AI-BUILDER-HTTP-V1` |
| Project / Stage | Workbench / `2026-12-30_ai-builder-http` |
| 冻结时间 | 2026-12-30 |
| 基线状态 | `FROZEN` |
| E2E schema | `38`（无迁移） |
| 阶段基线记录 | `.project-execution/stages/2026-12-30_ai-builder-http/baseline/BASELINE_AI_BUILDER_HTTP_V1.md`（`DEL-291`） |
| 交付物清单 | `.project-execution/stages/2026-12-30_ai-builder-http/MANIFEST.md` |
| 设计审查 | `DEL-282` FAIL → `DEL-283` FAIL → `DEL-284` PASS（0 阻断） |
| 实施审查 | `DEL-288` PASS（0 阻断） |
| 用户验收 | `DEC-20261230-003`（`DEL-289`）/ `DEL-290` |
| 提交/推送 | `DEC-20261230-004`（`DEL-292`）授权 commit/push；部署未授权 |

## 阶段基线：2026-12-30_ai-builder-workflow（P3-2c AI Builder 工作流草案）

| 项 | 值 |
|---|---|
| Baseline ID | `BASELINE-AI-BUILDER-WORKFLOW-V1` |
| Project / Stage | Workbench / `2026-12-30_ai-builder-workflow` |
| 冻结时间 | 2026-12-30 |
| 基线状态 | `FROZEN` |
| E2E schema | `38`（无迁移） |
| 阶段基线记录 | `.project-execution/stages/2026-12-30_ai-builder-workflow/baseline/BASELINE_AI_BUILDER_WORKFLOW_V1.md`（`DEL-303`） |
| 交付物清单 | `.project-execution/stages/2026-12-30_ai-builder-workflow/MANIFEST.md` |
| 设计审查 | `DEL-295` FAIL → `DEL-296` CONDITIONAL PASS（0 阻断） |
| 实施审查 | `DEL-300` PASS（0 阻断） |
| 用户验收 | `DEC-20261230-007`（`DEL-301`）/ `DEL-302` |
| 提交/推送 | `DEC-20261230-007` 授权 commit/push；部署未授权 |

## 基线变更规则

1. 历史基线记录不得覆盖；新增基线以新 Baseline ID 追加（如 `BASELINE-STAGE10-1-V2`）并记录替代关系。
2. 已冻结产物不得原地改写或删除；变更须创建新版本、保留版本替代关系，重新审查/验收后形成新基线。
3. 基线冻结不构成 Git Commit、Git Push 或部署授权；后续发布操作按独立授权执行。
4. 阶段目录名称迁移（保留 Stage ID `stage10-1` 与 Baseline ID 不变）记录于 `.project-execution/stages/2026-12-24_pet-ui-redesign/decisions/STAGE11-1_DECISION_RECORD_ARCHIVE_RENAME_V1.md`（`DEC-20261224-010` / `DEL-039`）；基线快照的版本与哈希以迁移后文件为准。
