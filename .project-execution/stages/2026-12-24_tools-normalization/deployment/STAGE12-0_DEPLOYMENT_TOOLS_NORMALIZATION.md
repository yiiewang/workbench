# STAGE12-0 部署记录：本地服务部署（12-0a + 12-0b）

## 首屏摘要（面向人）

- **一句话结论**：`origin/main` 已推送至 `9932172`；本机 Workbench 服务已用包含 12-0a/12-0b 的新二进制重启，监听 `:8001`，健康检查通过。
- **当前状态**：已部署；服务 PID `3614524`；未执行前端重编、Release、跨主机部署。
- **需要你做什么**：如需完整前端构建/公网发布/Release 包，请另行授权。
- **关键要点**：
  1. Push：`c21033c..9932172 main -> main`；
  2. 构建：`CGO_ENABLED=1 go build -tags sqlite_fts5 -ldflags=... -o build/workbench ./cmd/workbench/`（复用既有 `frontend/dist`）；
  3. 重启：加载 `.env` 后以 `ALLOW_SYMLINK=true ./build/workbench` 后台运行（原进程 2698268 已停止）；
  4. 验证：`/` → HTTP 200；`/api/userinfo` → HTTP 401（未带登录态，预期）；日志 `Build Revision: 9932172...`、`server started port 8001`。
- **未决问题 / 风险**：工作区未提交前端改动未编入本次二进制；`run_code` 沙箱镜像不可用（启动日志 WARN，沿用既有环境状态）；服务进程由本会话后台任务托管。

> 文档类型：`DEPLOYMENT_REPORT`
> Deliverable ID：`DEL-077`
> Stage ID：`stage12-0` / Task ID：`TASK-001`、`TASK-002`
> 日期：2026-12-24

## 操作记录

| 步骤 | 操作 | 结果 |
|---|---|---|
| 1 | `git push origin main` | 成功：`c21033c..9932172 main -> main`，本地/远端 tracking 同步 |
| 2 | 构建二进制（复用 `frontend/dist`） | 成功：`build/workbench` 29,135,952 bytes（12-25 11:51） |
| 3 | 停止旧进程 PID 2698268 | 端口释放 |
| 4 | `set -a; source .env; set +a; export ALLOW_SYMLINK=true; exec ./build/workbench`（后台任务 `NDWoav`） | 启动成功，日志 `server started url=http://localhost:8001`、Build Revision `9932172...` |
| 5 | 健康检查 | `GET /` → 200；`GET /api/userinfo` → 401；`ss` 显示 pid 3614524 监听 `:8001` |

## 范围与说明

- 未执行 `make build` 的前端重编：工作区存在未提交前端改动（`AiChat.vue`、`PetLayer.vue` 等），本次部署仅包含 12-0a/12-0b Go 变更 + 既有 `frontend/dist`。
- 未执行：打 tag、GitHub Release、`make build-all`、跨主机部署、修改配置/.env。
- 启动日志含既有环境告警：`run_code disabled`（沙箱镜像 `cloaks/workbench-sandbox:latest` 不存在），与本次代码变更无关。
