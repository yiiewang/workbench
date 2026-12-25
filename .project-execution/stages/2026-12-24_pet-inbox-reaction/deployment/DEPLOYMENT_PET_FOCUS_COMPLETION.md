# 12-1 补齐轮部署记录：本机重新构建部署

## 首屏摘要（面向人）

- **一句话结论**：补齐轮已提交（`6f58ade`）并推送 `origin/main`；已执行 `make build`（前端 + Go）并重启本机服务，监听 `:8001`，健康检查通过。
- **当前状态**：已部署（PID `3924409`，Build Revision `6f58ade`）；未打 tag/GitHub Release/跨主机部署。
- **需要你做什么**：在浏览器中验证文件/AI 对话/AI 任务动态焦点上报与“主动关注”开关效果。
- **关键要点**：
  1. 基线 `BASELINE-STAGE12-1-V2` 已冻结（`DEL-098`），提交 `6f58ade`，push `0570ac0..6f58ade`；
  2. 构建：`make build`（`pnpm build` + `go build -tags sqlite_fts5`）成功，`build/workbench`；
  3. 重启：加载 `.env`、`ALLOW_SYMLINK=true` 后台运行；旧进程 `3910813` 已停止；
  4. 验证：`/` 200；`/api/userinfo`、`/api/pet/reactions`、`/api/pet/attention` 均 401（未登录预期）。
- **未决问题 / 风险**：真实浏览器手工验证未执行；B-04 路由守卫修复仅 Maintainer 自查；启动日志仍有既有 `run_code disabled` 告警（沙箱镜像缺失，与本轮无关）。

> 文档类型：`DEPLOYMENT_REPORT`
> Deliverable ID：`DEL-099`
> Stage ID：`stage12-1`（目录 `2026-12-24_pet-inbox-reaction`）/ Task ID：`TASK-002`
> 日期：2026-12-24
