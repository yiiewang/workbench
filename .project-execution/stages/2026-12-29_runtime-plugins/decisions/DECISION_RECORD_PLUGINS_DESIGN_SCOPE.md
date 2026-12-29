# 决策记录：P2-3 运行期插件机制详细设计启动

## 首屏摘要（面向人）

- **一句话结论**：用户「启动 P2-3」，据此在 `2026-12-29_runtime-plugins` 编写详细设计（`L2-DOC`），不改源码/配置/迁移。
- **当前状态**：已记录（`DEC-20261229-012`）；详细设计 `DEL-240` 待独立设计审查。
- **关键要点**：依赖 `BASELINE-PROFILE-PATTERN-V1`（E2E schema 36）；新增迁移 `000037_plugins` 与 `internal/plugin` 契约/服务；仅声明式 MCP 工具贡献与精确权限清单，故障插件不阻塞启动，逆序卸载清理；不加载任意 Go 代码、不新增 HTTP/前端/依赖。
- **未决问题 / 风险**：Provider/订阅贡献与动态热重载延后；插件工具全部走既有审批/授权管线。

> 文档类型：`DECISION_RECORD`
> Deliverable ID：`DEL-240`
> Stage：`2026-12-29_runtime-plugins` / Task ID：`TASK-001`
> Decision ID：`DEC-20261229-012`
> 日期：2026-12-29
