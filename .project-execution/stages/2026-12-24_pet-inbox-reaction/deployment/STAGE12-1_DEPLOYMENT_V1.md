# STAGE12-1 部署记录：本地服务重新构建部署

## 首屏摘要（面向人）

- **一句话结论**：`stage12-1` 已提交（`508c2c5`）并推送 `origin/main`；已用 `make build` 重新构建前端+Go 并重启本机服务，监听 `:8001`，健康检查通过。
- **当前状态**：已部署（PID 3835091，Build Revision `508c2c5...`）；未打 tag/Release/跨主机部署。
- **关键要点**：
  1. 基线 `BASELINE-STAGE12-1-V1` 已冻结（`DEL-093`），提交 `508c2c5`，push 成功（`3f6fc63..508c2c5`）；
  2. 构建：`make build`（`pnpm build` + `go build -tags sqlite_fts5`）成功，`build/workbench`；
  3. 重启：加载 `.env`、`ALLOW_SYMLINK=true` 后台运行；旧进程 PID 3614524 已停止；
  4. 验证：`/` 200；`/api/pet/reactions` 401、`/api/pet/attention` 401（未登录预期）；日志 `server started port 8001`、`Build Revision: 508c2c5...`。

> 文档类型：`DEPLOYMENT_REPORT`
> Deliverable ID：`DEL-094`
> Stage ID：`stage12-1` / Task ID：`TASK-001`
> 日期：2026-12-24
