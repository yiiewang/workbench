# P3-2b AI Builder HTTP 入口实施报告

## 首屏摘要（面向人）

- **一句话结论**：按设计 V1.2（`DEL-281`）实施两个鉴权接口（生成草案 / 显式发布）、用户级限流、90s 生成超时与固定错误映射；无迁移/前端/依赖，未提交。
- **当前状态**：`SUBMITTED`；独立实施审查 `DEL-288` PASS（0 阻断）。
- **需要你做什么**：验收；commit/push/部署另行单独授权。

> 文档类型：`IMPLEMENTATION_REPORT`
> Deliverable ID：`DEL-286`
> Stage：`2026-12-30_ai-builder-http` / Task ID：`TASK-001`
> 授权依据：`DEC-20261230-002`（`DEL-285`）
> 日期：2026-12-30

## 1. 变更清单（与授权一致）

| 文件 | 类型 | 说明 |
|---|---|---|
| `internal/server/builder_http.go` | 新增 | `handleBuilderBusinessDraft`、`handleBuilderBusinessPublish`、`readBuilderBody`、`builderRateLimiter`、DTO、`writeBuilderError`、`builderUpstreamTimeout` |
| `internal/server/builder_http_test.go` | 新增 | 9 个用例覆盖 H1~H10 |
| `internal/server/codes.go` | 修改 | 新增 `40903`/`42201`/`49901`/`50203` 与字典项；502/504 段注释去掉「桌宠行为 AI」 |
| `internal/server/routes.go` | 修改 | `registerAIAPIRoutes` 末尾注册两条路由 |
| `internal/server/server.go` | 修改 | 新增 `builderLimiter` 字段 |
| `internal/server/builder_adapter_test.go` | 修改 | `TestBuilderWiringAndNoRoutes` 改为断言恰有两条 `/api/builder/` 路由（测试名保留，授权范围仅含断言） |
| `CHANGELOG.md` | 修改 | `[Unreleased]` 增 P3-2b 条目 |

## 2. 第 3 轮设计审查 N 项落实

| 项 | 落实 |
|---|---|
| N-01 | H2 与 H1 合并为同一用例 `TestBuilderHTTPDraftThenPublish`，共用服务实例 |
| N-02 | 三个响应 DTO 全部给出 camelCase JSON tag |
| N-03 | 行号漂移仅存在于设计文档 §2，不影响实现；记为已知文档项 |
| N-04 | 使用 `upstreamCtx`，无变量遮蔽 |
| N-05 | 429 固定文案 "too many builder requests, try later" |
| N-06 | `defId`、`versionId` 均 TrimSpace 后使用 |
| N-07 | 已知限制：请求体 32KiB 上限使 `sampleJson` 实际可用空间小于 P3-1 的 64KiB |
| N-08 | H10 等待 LLM 被调用（已进入 handler）后再 cancel |
| N-09 | 审计归类为 `system`、TargetID 为空，未改 `audit.go` |
| N-10 | 各用例独立建服务实例/用户，避免额度串扰 |
| N-11 | `RawJSON` 不进入 DTO 与日志；`Attempt.Error` 只进响应 |
| N-12 | `codes.go` 实际改 2 处注释（设计写 3 处，计数口径差异） |

## 3. 与设计的偏差（均由 `DEL-288` 判为非阻断）

- 发布接口空参数文案为 "defId and versionId are required"（设计写 "versionId required"），语义覆盖更广。
- 500 日志只记 `kind`，未附路径模板（比设计更保守）。
- `builderSimulationDTO` 切片字段带 `omitempty`，空切片时省略字段。

## 4. 实施中的问题与处理

- 首版误用 `ctx.URLParam`（查询参数）读取路径参数，build 前自查改为 `ctx.Params().Get("defId")`；422 改用既有 `writeFailData` + `iris.StatusUnprocessableEntity`。
- 首次 gofmt 重排了整张错误字典，已回退并把新常量/字典项单独成组，保持最小 diff。
