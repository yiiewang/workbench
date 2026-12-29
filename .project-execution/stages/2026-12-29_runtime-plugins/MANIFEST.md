# P2-3 运行期插件机制（仅登记）

## 首屏摘要（面向人）

- **一句话结论**：P2 第三切片，依赖 P1 Capability Registry 与权限模型；当前仅登记，详细设计未启动、未改源码。
- **当前状态**：`PLANNED`。
- **关键要点**：`plugins` 表 + 权限清单 + 工具/Provider/订阅/步骤贡献 + 故障插件不阻塞启动 + 逆序卸载清理；插件不得直接持有 DB 连接或绕过 Capability/Runtime 权限审批。
- **需要你做什么**：按阶段顺序决定启动时机。

> 文档类型：`STAGE_MANIFEST`
> Stage：`2026-12-29_runtime-plugins`
> Manifest Version：V1
