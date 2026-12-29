# STAGES（项目级阶段/任务索引）

> 文档类型：项目级阶段索引（只做索引与归档指针，不承载全局产物清单）
> 更新日期：2026-12-25

| Stage ID | 主题 | 目录 | 状态 | Baseline ID | 本阶段 Manifest |
|---|---|---|---|---|---|
| `stage10-1` | 桌宠 E2E Harness 与 AI Local-Stub 追溯治理 | `.project-execution/stages/2026-12-23_pet-e2e-governance/` | `ARCHIVED`（已验收并基线冻结） | `BASELINE-STAGE10-1-V1` | `.project-execution/stages/2026-12-23_pet-e2e-governance/MANIFEST.md` |
| `stage11-1` | 桌宠 UI 重设计（PetLayer 比例重排、气泡动态自适应与界面细节优化） | `.project-execution/stages/2026-12-24_pet-ui-redesign/` | `ACCEPTED`（用户验收通过，待基线冻结/提交授权） | 无 | `.project-execution/stages/2026-12-24_pet-ui-redesign/MANIFEST.md` |
| `stage12-0` | tools 体系规范化（12-0a 纯规范化 + 12-0b 复合嵌套保护，均已验收/基线 V2/已推送/本地部署） | `.project-execution/stages/2026-12-24_tools-normalization/` | `DEPLOYED`（`BASELINE-STAGE12-0-V2`；`origin/main`=`9932172`；本机 `:8001` 部署成功；未打 tag/Release/跨主机） | `BASELINE-STAGE12-0-V2` | `.project-execution/stages/2026-12-24_tools-normalization/MANIFEST.md` |
| `stage12-1` | 桌宠主动感知、记忆与融合反应（被动 inbox + 主动关注 → 工作记忆/长期记忆 → PetMind → 气泡建议） | `.project-execution/stages/2026-12-24_pet-inbox-reaction/` | `DEPLOYED`（`BASELINE-STAGE12-1-V1` 已验收部署；补齐轮 `BASELINE-STAGE12-1-V2` 已冻结并提交/推送（`6f58ade`）/重新构建部署本机 `:8001`（PID `3924409`）；未打 tag/Release/跨主机） | `BASELINE-STAGE12-1-V1` | `.project-execution/stages/2026-12-24_pet-inbox-reaction/MANIFEST.md` |
| `2026-12-25_dsh-architecture-design` | DSH 架构借鉴与 Workbench 目标技术架构设计（只读研究 + 设计文档） | `.project-execution/stages/2026-12-25_dsh-architecture-design/` | `DESIGNED`（`DEL-101` 研究、`DEL-102` 目标架构；用户认可架构路线 `DEC-20261225-002`；未修改源码、实施未授权） | 无 | `.project-execution/stages/2026-12-25_dsh-architecture-design/MANIFEST.md` |
| `2026-12-25_core-foundation` | P0-S1 Core 骨架（internal/core 服务注册 + 模块生命周期 + 校验挂点 + main/server 接入） | `.project-execution/stages/2026-12-25_core-foundation/` | `BASELINED`（`BASELINE-CORE-FOUNDATION-V1`；设计 `DEL-109` PASS；实施审查 `DEL-114` PASS；用户验收通过；已授权 commit/push；用户已部署 `42fd120`（`make run`, `:8001`）） | 无 | `.project-execution/stages/2026-12-25_core-foundation/MANIFEST.md` |
| `2026-12-25_execution-event-log` | P0-S2 事件与执行日志底座（executions/execution_events + deriveMessages + 影子双写） | `.project-execution/stages/2026-12-25_execution-event-log/` | `BASELINED`（`BASELINE-EXECUTION-EVENT-LOG-V1`；设计 V6 获批准；实施审查 `DEL-130` PASS；用户验收通过；已授权 commit/push；用户已部署 `42fd120`（`make run`, `:8001`）） | 无 | `.project-execution/stages/2026-12-25_execution-event-log/MANIFEST.md` |
| `2026-12-25_workspace-artifact` | P0-S3 Workspace/Artifact 元数据（workspaces/artifacts 与文件↔执行/任务关联） | `.project-execution/stages/2026-12-25_workspace-artifact/` | `BASELINED`（`BASELINE-WORKSPACE-ARTIFACT-V1`；设计 V4 获批准；实施审查 `DEL-143` CONDITIONAL PASS；用户验收通过；已授权 commit/push；用户已部署 `42fd120`（`make run`, `:8001`）） | 无 | `.project-execution/stages/2026-12-25_workspace-artifact/MANIFEST.md` |
| `2026-12-28_capability-seams` | P1-S4 Capability 首批 seam（internal/capability Registry + fs/llm/mcp/notify/store 可替换 Provider） | `.project-execution/stages/2026-12-28_capability-seams/` | `BASELINED`（`BASELINE-CAPABILITY-SEAMS-V1`；设计/实施审查均 CONDITIONAL PASS 0 阻断；用户验收通过；已授权 commit/push；用户已部署 `42fd120`（`make run`, `:8001`）） | 无 | `.project-execution/stages/2026-12-28_capability-seams/MANIFEST.md` |
| `2026-12-28_agent-runtime` | P1-S5 Agent Runtime 与工具执行管线（internal/agent 契约 + 统一工具管线 + 非流式 Runtime 迁移；S5-2 后续切片） | `.project-execution/stages/2026-12-28_agent-runtime/` | `BASELINED`（`BASELINE-AGENT-RUNTIME-V1`；设计/实施审查均 CONDITIONAL PASS 0 阻断；用户验收通过；已授权 commit/push；用户已部署 `42fd120`（`make run`, `:8001`）） | 无 | `.project-execution/stages/2026-12-28_agent-runtime/MANIFEST.md` |
| `2026-12-28_streaming-runtime` | P1-S5-2 流式 Runtime 与 LLM 流式能力（LLM.OpenStream + agent.StreamingRuntime + ai_sessions 双轨/web；按切片验收） | `.project-execution/stages/2026-12-28_streaming-runtime/` | `IMPLEMENTING`（设计 V5 经 5 轮审查；S5-2A/B 实施/测试完成第 1 轮实施审查 FAIL → 已整改，待第 2 轮复审 `DEL-185`；未 commit/push） | 无 | `.project-execution/stages/2026-12-28_streaming-runtime/MANIFEST.md` |


## 规则

1. 每个阶段/子阶段一个独立目录，目录名 `YYYY-MM-DD_<topic-slug>`；Stage ID 在文档与索引中保持稳定。
2. 每个阶段只维护本阶段目录下的 `MANIFEST.md`；新任务新建阶段目录与 Manifest，禁止向已归档阶段追加内容。
3. 阶段验收通过并基线冻结后，在 `BASELINE.md` 与本索引登记 Baseline ID，阶段目录与 Manifest 只读归档（状态 `ARCHIVED`）。
4. 原全局 `.project-execution/project-management/DELIVERABLE_MANIFEST.md` 已于 2026-12-24 按阶段拆分并保留为指针；拆分依据见 `DEC-20261224-009`（`DEL-038`）。
5. 历史阶段 `stage10-1` 目录已按新规范更名为 `.project-execution/stages/2026-12-23_pet-e2e-governance/`（创建日期 + 主题），依据 `DEC-20261224-010`（`DEL-039`）；Stage ID 与 Baseline ID 保持不变。
| `2026-12-28_web-session-verification` | P1-S5-3 `ai_sessions` 双轨校验与 `web` Provider/消费者（从 S5-2 拆出） | `.project-execution/stages/2026-12-28_web-session-verification/` | `BASELINED`（`BASELINE-WEB-SESSION-V1`；设计/实施审查均 CONDITIONAL PASS 0 阻断；用户验收通过；已授权 commit/push；用户已部署 `42fd120`（`make run`, `:8001`）） | 无 | `.project-execution/stages/2026-12-28_web-session-verification/MANIFEST.md` |
| `2026-12-29_test-report-supplement` | P1 四阶段 10.1 模板测试报告增补（不改写冻结基线，新增 4 份补充报告并登记） | `.project-execution/stages/2026-12-29_test-report-supplement/` | `SUBMITTED`（`DEL-204`～`DEL-208` 已生成，未 commit/push） | 无 | `.project-execution/stages/2026-12-29_test-report-supplement/MANIFEST.md` |
| `2026-12-29_workspace-profile-patterns` | P2-2 Workspace Profile 与渐进式工作流固化（模式识别→草案→模拟→确认→发布） | `.project-execution/stages/2026-12-29_workspace-profile-patterns/` | `BASELINED`（`BASELINE-PROFILE-PATTERN-V1`；设计/实施审查均 PASS/CONDITIONAL PASS 0 阻断；用户验收通过；已授权 commit/push；本阶段未部署） | 无 | `.project-execution/stages/2026-12-29_workspace-profile-patterns/MANIFEST.md` |
| `2026-12-29_runtime-plugins` | P2-3 运行期插件机制（全局声明式 MCP 工具贡献 + 封闭权限清单 + 逆序清理） | `.project-execution/stages/2026-12-29_runtime-plugins/` | `DESIGN_APPROVED`（设计 V2 经 2 轮审查 `DEL-243` CONDITIONAL PASS 0 阻断；实施审查第 1/2 轮 FAIL → 已补强回归证据，待第 3 轮复审 `DEL-249`；未 commit/push/deploy） | 无 | `.project-execution/stages/2026-12-29_runtime-plugins/MANIFEST.md` |
