# STAGE12-0 Decision Record：Push 与本地部署授权

## 首屏摘要（面向人）

- **一句话结论**：用户指令“push / 部署”，授权将 `origin/main` 推送至远端并部署当前 `stage12-0` 后端二进制至本机运行服务（`/data/workspace/workbench`，监听 `:8001`）；已完成，不包含打 tag/发布 GitHub Release/跨平台打包。
- **当前状态**：Push 与本地部署已执行；服务健康检查通过。
- **需要你做什么**：如使用外网/公网入口，请刷新页面确认；如需 Release/打包请另行授权。
- **关键要点**：
  1. Push：`origin/main` 前进至 `9932172`（含 `f78ee37`、`0d12f06`、`9932172` 三个未推送提交）；
  2. 部署：使用现有 `frontend/dist` 编译 Go 二进制（不重编前端，避免打包未提交前端改动），加载 `.env` 后重启本机 `./build/workbench`；
  3. 未执行：前端重新构建、GitHub Release、五平台打包、跨主机部署。
- **未决问题 / 风险**：本地存在未提交前端改动（未纳入本次构建）；部署后服务运行在新的后台进程，原 pts 终端进程已停止。

> 文档类型：`DECISION_RECORD`
> Deliverable ID：`DEL-076`
> Stage ID：`stage12-0` / Task ID：`TASK-001`、`TASK-002`
> Decision ID：`DEC-20261224-023`
> 日期：2026-12-24

## 决策来源

- 用户指令：“push / 部署”。

## 决策内容

| 项 | 内容 |
|---|---|
| 授权操作 | `L3` Git Push（`origin main`）；`L3` 本地部署（构建 `build/workbench` 并重启本机服务） |
| Push 范围 | `c21033c..9932172 main -> main`（包含既有未推送提交 `f78ee37`） |
| 部署范围 | `/data/workspace/workbench` 本机 `:8001` 服务；使用当前工作树 `frontend/dist` + Go 12-0b 源码 |
| 不包含 | 打 tag、GitHub Release、五平台打包、跨主机/云部署、修改 `.env`/配置、提交未提交前端改动 |
| 提交约束 | 本次操作记录提交（如执行）使用英文 commit message；不 amend |

## 授权状态

- Push：**已授权并执行**（`origin/main` = `9932172`）。
- 本地部署：**已授权并执行**（PID 3614524，端口 8001）。
- Release/打包/跨主机部署：**未授权**。
