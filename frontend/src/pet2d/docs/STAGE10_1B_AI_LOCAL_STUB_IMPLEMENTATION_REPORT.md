# 阶段 10.1B AI Local-Stub 实施报告

> 日期：2026-12-22
> 对应设计：`STAGE10_1B_AI_LOCAL_STUB_DESIGN.md`（已批准实施）
> 范围：测试目录内的 AI Local-Stub 与 Harness 集成；未修改生产源码/配置/依赖/CI。

## 1. 实施文件

| 文件 | 内容 |
|---|---|
| `frontend/tests/pet/stage10_1a/ai_stub.py`（新增） | 仅 loopback（`127.0.0.1`）的 OpenAI 兼容 `/v1/chat/completions` stub：`stream=true` SSE（`choices[].delta`/`finish_reason`/`usage`/`data: [DONE]`）与 `stream=false` JSON；场景队列 `normal/empty-stream/empty-content/error/timeout/slow/cancel-ready`；控制面 `/__stub/healthz`、`/__stub/scenario`、`/__stub/state`（控制 token 文件保护）；请求校验与固定安全错误体；统计 `totalRequests/invalidRequests/activeRequests/maxConcurrent/canceledRequests/statusCounts/scenarioCounts/lastRequest`；日志只记录脱敏元数据 |
| `frontend/tests/pet/stage10_1a/e2e_harness.py`（修改） | 支持 `--ai-mode` / `WB_E2E_AI_MODE`（仅 `off`/`local-stub`，`real`/未知值直接失败）；临时配置按模式写出 AI 段并显式关闭 tools/thinking/memory_extract/embedding/mcp/code；`preflight_ai_config` 拒绝 `${AI_*}`/`https://`/非唯一或非 loopback gateway；`local-stub` 时复制 `<runRoot>/ai-stub.py` 并以最小 env、`WB_E2E_ROLE=ai-stub` 启动，校验 healthz/PID/UID/cmdline/cwd/environ/socket 全持有者；测试结束按 PID+starttime 清理并纳入残留扫描与 `cleanup.json`；`phase_i_initialize` 在 `local-stub` 模式执行 stub 场景断言，`off` 模式保持原 503/50301 边界 |
| `frontend/tests/pet/stage10_1a/test_ai_local_stub.py`（新增） | stdlib `unittest`：preflight 正反例（外部 URL、`${AI_*}`、端口复用拒绝）、stub 场景参数校验 |
| `CHANGELOG.md`（修改） | 补本次功能条目 |

## 2. 已覆盖场景与实测结果

构建：`go build -tags sqlite_fts5 -o /tmp/wb-e2e-bin ./cmd/workbench/`

| 模式/场景 | 结果 |
|---|---|
| Harness `--ai-mode off` | 13 项检查全部 PASS（原 phase_i/AI off 503-50301 + Chrome 登录 UI），`cleanupStatus=CLEAN`，runRoot 已清理 |
| Harness `--ai-mode local-stub` | 14 项检查全部 PASS（新增 `preflight_ai_config`、`ai_stub_start`），`phase=UI_LOGIN_AI_STUB`，`cleanupStatus=CLEAN`，stub 与后端均 `terminated`，无残留进程/端口 |
| 正常响应 | `/api/pet/think` 200 `code=0`，intent=`look/local stub/normal/1000/true`；`/api/ai/status` enabled=true、仅 `local-stub` 网关、无密钥字段 |
| 空响应 | `empty-stream` → 502/50201；`empty-content` → 502/50202 |
| 错误响应 | stub 500 → `/api/pet/think` 502/50201，响应不含 `local-stub upstream error`/占位 key/密码 |
| 请求超时 | stub delay 4500ms → 504/50401，耗时 4.005s（后端 4s 超时生效） |
| 非法请求 | 坏 JSON → 400，stub `totalRequests`/`invalidRequests` 均不增加（未到达 stub） |
| 重复 + 并发请求 | 2 个相同 `slow` 请求同时发出均 200 且 intent 一致；stub `totalRequests +2`、`maxConcurrent=2` |
| 请求取消 | 客户端关闭 pet 请求 → stub 观测到取消 `canceledRequests` 增加、`activeRequests=0` |
| 脱敏 | `/__stub/state` 的 `lastRequest` 仅含 `method/path/model/stream/messageCount/hasTools/bodyBytes`；`logs/ai-stub.log` 不含控制 token/`Bearer`/`Authorization`/占位 key/密码 |
| `--ai-mode real` | 直接拒绝，退出码 1，不启动任何子进程 |
| local-stub 失败注入（`--timeout 0.001`） | 启动超时失败，stub/后端均终止，残留为空，`cleanupStatus=CLEAN`，runRoot 保留且 `artifacts/cleanup.json` 存在 |
| 单元自检 | `python3 -m unittest test_ai_local_stub.py`：7 tests OK |

## 3. 与设计偏差 / 已知边界

1. stub 当前使用 `ThreadingHTTPServer` 守护线程，**未实现固定线程池上限**；并发由测试请求数控制，后续如需故障注入可加并发上限。
2. 控制 token 放在 `<runRoot>/ai-stub.control`（0600，runRoot 销毁时一并删除），未通过 env/命令行传递 token 值；`/__stub/healthz` 不要求 token（仅只读运行状态），`/__stub/scenario` 与 `/__stub/state` 强制校验。
3. 非流式 `stream=false` 仅返回基础 JSON（当前 Go chat/pet 路径均强制 `stream=true`；RAG judge/digest 仍由配置关闭）。
4. `/api/ai/chat` 客户端断开不取消后台 run 的源码语义未改动，取消用例聚焦 `/api/pet/think` 请求 ctx 取消路径。
5. 未修改生产 `config.yaml`/`internal`/`frontend/src`/`go.mod`/CI；`WB_E2E_AI_MODE` 默认 `off`，生产路径不变。
