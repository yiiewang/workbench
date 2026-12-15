# 配置与运维

> 面向：部署运维、开发者 ｜ 代码基线：同一基线 + 工作树（迁移 `000007`–`000019`）
> 首次启动见 [`01-getting-started.md`](01-getting-started.md)；构建与发布见 [`04-build-and-release.md`](04-build-and-release.md)；功能参数见 [`02-functional-guide.md`](02-functional-guide.md)。

## 1. 配置加载与合并语义

顺序：**代码默认值**（`config.DefaultConfig`）→ **`config.yaml` 非零值覆盖**（`mergeConfig`）→ **环境变量覆盖**（`config.ApplyEnv`）。配置文件不存在时全部使用默认值；路径中的 `~/` 由 `ResolvePath` 展开。

| 行为 | 说明 |
|---|---|
| 非零值合并 | YAML 里的零值（`""`、`0`、`false`）**不会覆盖**非零默认值。想关闭一个默认开启的 bool 项，不能只写 `false` |
| 复合字段整体替换 | `server.hidden`、`routes`、`ai.mcp.servers` 等 slice/map 是整体替换，不是逐项追加 |
| `server.allow_symlink` | **YAML 项当前不参与 `mergeConfig`**，只能由环境变量 `ALLOW_SYMLINK=true|1` 开启；`make run` 默认带上该变量 |
| 配置注入 | 所有配置项都在 `config.yaml` 里用 `${VAR}` / `${VAR:-默认值}` 引用，程序不直接读环境变量；凭据不写进仓库 |
| 凭据 | `config.yaml` 里用 `${VAR}` 引用（`${EMAIL_PASS}` / `${AI_API_KEY}` / `${EXA_API_KEY}` 等），真实值由部署环境 export，不落仓库 |

> 仓库 `config.yaml` 是**部署示例**，不是默认值清单：端口 `8001` vs 默认 `8080`，token 有效期 `7` 天 vs 默认 `30` 天，`ai.chat.tools: true` vs 默认 `false`，`schedule.enabled: true` vs 默认 `false`。

## 2. 配置段

| 段 | 关键项 | 代码默认 | `config.yaml` 示例 |
|---|---|---|---|
| `site_url` | 邮件跳转链接的对外根地址 | `""`（不渲染链接） | `https://…` |
| `server` | `port` / `static_dir` / `allow_symlink` / `hidden` | `8080` / `./static` / `false` / `.*,*.zip,*.tar,*.gz,*.tgz,*.rar,*.7z,*.bz2,*.xz` | `8001` / `./preview` / `false` / 使用默认 |
| `database` | `path` | `./data/workbench.db` | 同 |
| `auth` | `token_expiry_days` / `admin_setup_token` | `30` / `""` | `7` / 环境变量注入 |
| `routes` | 路径 → `__spa__` / `__listdir__` / 别名 / 302 目标 | 3 个历史键 | 全部 SPA 入口（示例共 13 个 `__spa__` 键 + 1 个前缀键 `/runs/*`，定时任务与编排共用 `/jobs`；键名以 `/*` 结尾表示前缀匹配，用于带参数的 `/runs/<id>`） |
| `logging` | `dir` / `level` | `~/.local/state/workbench` / `info` | `logs` / `info` |
| `ai.chat` | `default` / `gateways[]`（`id`/`name`/`base_url`/`api_key`/`model`，可选 `tools`/`thinking` 按网关覆盖）/ `tools` / `thinking` | `""`（取第一个可用网关）/ 空 / `false` / `false` | `llm-gateway` / 两个网关（chat-model、DeepSeek-V4-Pro）/ `true` / `true` |
| `ai.embedding` | `base_url` / `api_key` / `model` / `dim` / `max_distance` / `judge_model` / `digest_model` | `""`/`""`/`""`/`1024`/`0.9`/`""`/`""` | 模型网关 / `Qwen3-Embedding-8B` / `1024` / `0.9` / `deepseek-flash` ×2 |
| `ai.mcp.servers` | `name` / `url` / `headers` / `read_only` | 无（关闭） | 两个 `exa-websearch`、`tavily` 服务，均标 `read_only: true`（免审批） |
| `schedule` | `enabled` / `timezone` / `todo_due_cron` | `false` / `Asia/Shanghai` / `*/5 * * * *` | `true` / 同 / 同 |
| `notify.email` | `enabled` / `host` / `port` / `user` / `password` / `from` / `from_name` | `false` / `smtp.qq.com` / `587` / `""` / 回退环境变量 `EMAIL_PASS` / 回退 `user` / 运行回退 `Workbench` | `true` / 同 / `587` / `${EMAIL_USER}` / `${EMAIL_PASS}` / — / `Workbench Robot` |
| `notify.email.ai_advice` | 邮件「AI 建议」：`enabled` / `web_search` / `thinking` / `max_rounds` / `timeout_seconds` | 全开 / 3 / 90（三个开关用指针，缺省 true，显式 `false` 才关） | `true` / `true` / `true` / `3` / `90` |

`server.hidden` 默认隐藏点开头文件与常见压缩包；命中的文件**仍可上传**，但不在目录树显示，上传响应会单独列出 `hiddenNames`。

## 3. 环境变量

程序**不再直接读任何环境变量**，唯一入口是 `config.yaml` 里的占位符（加载时统一展开一次，docker-compose 同款写法）：

| 写法 | 说明 |
|---|---|
| `${VAR}` | 未设置时展开为空串 |
| `${VAR:-默认值}` | 未设置（或为空）时用默认值；默认值里可以再写 `${...}`（最多 8 层） |
| 裸 `$` / `$VAR` | 原样保留，不会误伤密码、正则、价格里的美元符号 |

**本地用 `.env`**：项目根的 `.env` 只作为 source 的素材（已在 `.gitignore`，不入库），程序**不会自己读**它：

```bash
set -a; source .env; set +a   # set -a 让变量自动 export 给子进程
./workbench -config config.yaml
```

**任意配置项都可用**：字符串、路径、端口、布尔、数组元素、`routes` 的键值、MCP `url` / `headers` 都能写占位符。非字符串字段（`port` / `dim` / 布尔）的占位符**不要加引号**，否则会解析成字符串导致类型错误：

```yaml
server:
  port: ${PORT:-8001}          # 数字：不要加引号
  allow_symlink: ${ALLOW_SYMLINK:-false}   # 布尔：不要加引号
ai:
  chat:
    gateways:
      - base_url: "${AI_BASE_URL:-https://api.example.com/v1}"
        api_key: "${AI_API_KEY}"
```

常用变量（在 `config.yaml` 里引用）：`PORT`、`STATIC_DIR`、`DB_PATH`、`LOG_DIR`、`ALLOW_SYMLINK`、`ADMIN_SETUP_TOKEN`、`WORKBENCH_SITE_URL`、`AI_API_KEY`、`AI_BASE_URL`、`AI_MODEL`、`AI_EMBEDDING_*`、`SMTP_HOST`、`EMAIL_USER`、`EMAIL_PASS`、`MCP_EXA_URL`、`EXA_API_KEY`、`TVLY_API_KEY`、`EMAIL_ADVICE_ENABLED`、`EMAIL_ADVICE_WEB_SEARCH`、`EMAIL_ADVICE_THINKING`。占位符都带默认值，所以不 export 也能直接跑。

## 4. 功能启用矩阵

| 能力 | 生效条件 | 未满足时 |
|---|---|---|
| 基础 AI 对话 | `ai.chat.api_key` 与 `base_url` 均非空 | `GET /api/ai/status` 的 `enabled=false`，前端不显示入口 |
| Agent 工具 | `ai.chat.tools: true` / `AI_TOOLS=true`，且模型支持 function calling | 纯对话模式 |
| RAG 语义检索 | `ai.embedding.base_url` 与 `model` 非空 | `s.rag == nil`，写钩子与检索静默跳过；`reindex` 返回 `50301` |
| 相关性预判 / 摘要卡 | `judge_model` / `digest_model` 非空 | 关闭，不影响检索 |
| 外部 MCP 工具 | `ai.mcp.servers` 配置有效 | 无外部工具；配置缺 `name`/`url` 启动 fail fast，服务不可达仅告警跳过 |
| 定时调度 | `schedule.enabled: true` | 不启动 cron，任务提醒、定时任务与通用触发规则（job）都不执行 |
| 通用定时触发 | `schedule.enabled: true` + 任务 `enabled=true` + 合法 `cronExpr` + 目标任务存在且归属当前身份 | `cron_triggers_runner` 不扫描或跳过该规则；任务详情页「立即执行」与 `POST /api/pipeline/run` 直调不受影响 |
| 邮件通知 | `notify.email.enabled: true` **且** `schedule.enabled: true`，`host`/`user` 非空、`EMAIL_PASS` 已注入 | 事件照常发布但无订阅者；配置缺失时启动直接报错 |
| 信件式结果邮件 | 上述条件 + `ai.chat.api_key` / `base_url` 已配置（AI 排版器可用） | 排版报错或 60s 超时 → 正文降级为 `mdToHTML`，同一信件式模板照发；`notify_user` / `send_email` 的正文本来就走 `mdToHTML`（不调排版器）；到期/时刻提醒邮件始终用卡片式 |
| 邮件跳转按钮 | `site_url` 为合法 http(s) 地址 | 邮件不含任何链接（避免 `localhost` 死链）；AI 也不会生成站内链接 |
| 邮件「AI 建议」 | 上述邮件链路可用 + `ai.chat` 已配置 + `notify.email.ai_advice.enabled` 未显式关（缺省开） | 三个开关缺省全开；`web_search` 需要 MCP 检索工具，未配置时该工具自动缺席、退化为纯推理；生成失败/90s 超时只丢建议，邮件照发 |
| 建议里的联网检索 | `notify.email.ai_advice.web_search: true` + MCP 里至少一个 `*search*` 工具（如 `mcp_exa_*`），且 `allowWrite` 无需授权（只读） | 无检索工具时建议只基于邮件内容，不报错 |
| 建议会不会带出我的其他任务 | 不会：建议只拿到邮件本身，不提供 `list_tasks` / `recall` / 文件类工具，生成侧也不带用户身份 | 邮件会抄送他人，历史上给过 `list_tasks` 导致把无关任务写进建议（已修）；如再出现，检查 MCP 是否暴露了站内数据类工具 |

## 5. RAG 索引运维

### 5.1 索引链路与写钩子

```
可索引判定：24 类文本扩展名、≤2 MiB、非隐藏文件
  → HTML 剥标签 → SHA-256 判重（状态 ok 且 hash 未变则跳过）
  → 切块（800 字目标 + 100 字重叠，记录 1-based start_line）
  → [可选 digest_model 摘要卡] → /embeddings 批量向量化
  → ReplaceFileIndex 事务：删旧 vec/fts/chunks → 写新 → upsert file_index_state
```

| 文件操作 | 钩子 | 执行方式 |
|---|---|---|
| `POST /api/upload`、AI `write_file` | `HandleWrite` | 异步 goroutine，不阻塞请求 |
| `DELETE /api/file` | `HandleDelete` | **同步**（纯本地 SQL），目录按前缀删 |
| `POST /api/rename`、`POST /api/move` | `HandleRename` | 同步，只改 path，内容与向量不变 |
| `POST /api/mkdir` | 无 | 不产生文件内容 |

写钩子失败（`HandleDelete` / `HandleRename`）只记 `slog.Warn`，**不会回滚已完成的磁盘操作**。

### 5.2 删除文件时会清理哪些 RAG 数据

`DELETE /api/file` 在 `os.RemoveAll` 成功后调用 `HandleDelete`（`internal/server/fsops.go`）。`db.DeleteFileIndex` / `DeleteFileIndexPrefix` 在**一个事务**内删掉该路径（目录为 `path LIKE '前缀/%'`，`likeEscape` 转义 `%`/`_`）的全部四部分：

| 表 | 删除方式 |
|---|---|
| `file_chunk_vec` | 先查 chunk id，再按 id 点删（vec0 不支持子查询删除） |
| `file_chunk_fts` | 按 chunk id 删（必须早于 `file_chunks` 删除） |
| `file_chunks` | 按 path / 前缀删 |
| `file_index_state` | 按 path / 前缀删 |

所以**正常删除文件，索引在删除时就已清掉，不依赖后续重建**。此外：文件被替换为非文本或超 2 MiB 时 `IndexFile` 会主动 `DeleteFileIndex`；同名文件重新创建走 `ReplaceFileIndex`（先删旧再写新），不会残留旧内容。

### 5.3 全量重建会清理孤儿索引

`POST /api/ai/reindex`（`rag.ReindexTree`）在收集完待索引文件后、逐文件索引前，先执行一次孤儿清理：

1. `db.ListIndexedPaths` 取出**当前 `org:user`** 在 `file_index_state` 中的全部路径（无 limit、按 owner 隔离）；
2. `orphanPaths` 把每个路径拼回磁盘路径并 `os.Stat`，**仅当 `os.IsNotExist`** 才判为孤儿；
3. 复用 `DeleteFileIndex` 在事务内清 `file_chunk_vec` / `file_chunk_fts` / `file_chunks` / `file_index_state` 四表；清理数写入 `ReindexStats.Pruned`、进度快照 `pruned` 与 `rag: reindex done` 日志。

孤儿索引成因：绕过接口手工 `rm`、服务停机期间删除、`HandleDelete` 失败（只记 warn）、外部工具整目录搬走、索引写入与文件删除的竞态。**执行一次 reindex 即可清掉，清理失败只记 warn 不中断重建**。

**为什么用「文件是否存在」而不是「本次遍历到的文件差集」**：`collect` 遇到 `os.ReadDir` 失败只记 warn 并跳过该子树，差集会把「文件仍在但本次没扫到」的整棵子树索引误删；存在性检查天然不受遍历完整性影响。

**边界：reindex 不会清掉的无效索引**

| 类型 | 原因 |
|---|---|
| 文件仍在但变成二进制 / 超 2 MiB / 空文件 | 文件存在；`collect` 的 `Indexable` 预筛使 `IndexFile` 的清理分支不被调用（只有写钩子 `HandleWrite` 路径会清） |
| 隐藏文件 / `.venv` 等隐藏目录、`node_modules` 等依赖目录里的旧索引 | 文件存在，`collect` 整棵跳过 |
| `allow_symlink=false` 时曾通过软链接索引过的路径 | 链接条目仍存在 |
| `status='error'` 且文件仍存在 | 不是孤儿，重建会按现有逻辑重试覆盖 |
| vec0 / FTS5 惰性删除的物理残留空间 | 删除是标记式，需整表 DROP + VACUUM |

### 5.4 排查与清理

| 手段 | 作用 |
|---|---|
| `GET /api/ai/index-status` | 汇总 `files/chunks/errors` + 明细（最多 500 条），可看到路径、块数、错误状态 |
| AI 面板左栏「索引状态」tab | 同上，绿点 ok / 红点失败，可刷新；原独立抽屉已并入左栏三 tab |
| `POST /api/ai/reindex` | **按 owner 清孤儿索引** + 重建现存文件；进度 `pruned` 显示清理数量 |
| `make ragclean` | 默认按 `junkPath`（`/.`、`node_modules`、`__pycache__`、`vendor`、`target`）清隐藏/依赖目录索引；不处理孤儿（已由 reindex 负责），也不删 FTS 行 |
| `make ragclean ARGS=--reset` | **全表（所有用户）重置**：`DROP file_chunk_vec`、`DROP file_chunk_fts`、`DELETE file_chunks`、`DELETE file_index_state`、清 `rag_meta(vec_dim)`、`VACUUM` |

现在**清孤儿不需要停服或 reset**，直接触发重建即可：

```bash
curl -X POST http://localhost:8001/api/ai/reindex -H "Authorization: Bearer <token>"
# 进度：GET /api/ai/reindex/status（pruned 字段）；结果：GET /api/ai/index-status
```

只有要回收 vec0/FTS5 惰性删除的空间、或清 §5.3 边界表里的非孤儿残留时，才需要全量重置：

```bash
# 1. 停服（避免运行中的写钩子继续写入）
make ragclean ARGS=--reset
# 2. 启动服务：EnsureVecIndex / EnsureFTS 自动重建空表
make run
# 3. 全量重建当前磁盘上真实存在的文件（每个用户各自触发）
curl -X POST http://localhost:8001/api/ai/reindex -H "Authorization: Bearer <token>"
```

> vec0 v0.1.6 与 FTS5 的 `DELETE` 都是**惰性/段式删除**：逻辑上查不到，但 blob / 影子表占用不回收，`VACUUM` 也不释放。只有整表 `DROP` 重建才能真正缩小数据库，这也是 `--reset` 存在的理由。注意 `--reset` 的 SQL 没有 org/user 过滤，多用户部署下所有人索引都会作废。

### 5.5 重建与状态查询

| 接口 / 工具 | 说明 |
|---|---|
| `POST /api/ai/reindex` | 后台异步全量重建；同一 `org:user` 并发触发返回 `40902`；立即返回 `{"started":true}` |
| `GET /api/ai/reindex/status` | 进度快照 `running/total/processed/indexed/skipped/failed/pruned/currentPath/startedAt/updatedAt`；`pruned` 为本次清理的孤儿索引数，`running=false` 时是最近一次已完成记录 |
| `GET /api/ai/index-status` | 文件级索引状态与错误明细 |
| AI 工具 `reindex_files` / `reindex_status` | 与 HTTP 接口共用 `startReindex`；前者为写类需审批，后者只读 |

HTTP 与 Agent 共用同一套「RAG 可用性检查 → org:user 防重 → 后台 `ReindexTree`」逻辑，避免两套异步/防重语义漂移。

### 5.6 维度变更

修改 `ai.embedding.dim` 后，`EnsureVecIndex` 用**双信号**判定（`rag_meta.vec_dim` 一致 **且** `file_chunk_vec` 表实际存在）：不一致就 DROP 向量表并 `DELETE FROM file_index_state`，使全部向量作废。`file_chunks` / FTS 文本保留但向量暂缺，必须执行 `POST /api/ai/reindex` 重新灌入。

## 6. 数据与备份

- 业务数据全部在 `database.path` 的单个 SQLite 文件，WAL 模式、`busy_timeout=5000`、`foreign_keys=on`、`SetMaxOpenConns(1)`。
- **备份必须包含 `-wal` / `-shm`**，或使用 SQLite 在线备份 API / `VACUUM INTO`；只复制主库文件可能丢失未 checkpoint 的写入。
- `app_secrets` 存 token 签名密钥（`LoadOrCreateSecret`，兼容迁移旧 `.token_secret` 文件）。**token 无法单独吊销**：轮换该密钥或删库重建会使全部 token 失效，所有用户需重新登录。
- 用户文件在 `static_dir/{orgName}/{userName}/`，需与数据库一起备份；两者是「整数 id 存储 / 名称路径」双轨，改名需同步迁移磁盘目录。
- 分享记录、AI 会话、后台运行记录、定时任务 / 通用触发规则 / 编排运行记录、任务、索引状态均在库内，删库即全丢。

## 7. 升级与迁移

`internal/db/migrations/` 用 golang-migrate 管理，`//go:embed` 内嵌；当前共 **30 个版本 / 60 个脚本**（每个版本一对 `.up.sql` / `.down.sql`），最高版本 `000030_ai_runs_session`。`000001`–`000006` 为按域合并的 baseline（`baselineVersion = 6`）：`000001_core`（组织/用户/角色/成员/分享/限流/密钥/通知）、`000002_tasks`、`000003_files_rag`（文件索引 + FTS5；向量表由启动时 `EnsureVecIndex` 创建）、`000004_ai_sessions`、`000005_pipeline_runs`、`000006_jobs`（`jobs` / `job_runs` / `schedule_triggers`）；其后 23 个增量：

| 版本 | 主题 | 是否影响存量数据 |
|---|---|---|
| `000007`–`000014` | 会话压缩 / 任务标签 / 精确提醒 / 站内信审计 / 重复规则 / 审计范围与目标名 / 重复实例链 | 只加列加表 |
| `000015` + `000017` | 建 `research_topics` → 回填进 `job_state` 后删表（研究对象概念已回收） | 是：回填后不可逆（`.down.sql` 只重建空表） |
| `000016` | 建 `job_state`；`inbox_messages.replied_at` | 只加表加列 |
| `000018` | 预置任务 6 的定义追加 `tool/send_email` | 是：幂等改写 job 定义 |
| `000019` | `tasks.completed_at`，并按 `updated_at` 回填存量已完成任务 | 是：回填为近似值 |
| `000020`–`000027` | 运行明细外置 / 任务产物 / 会话与记忆 / 邮箱唯一键 / 抄送昵称 / 邮件记录（逐条见 `03-design.md` §6.1） | 见该表「是否影响存量数据」列 |
| `000028` | `inbox_messages.archived_at`（站内信归档，见 `10` §5） | 只加列加索引 |
| `000029` | `inbox_messages` 的 `status` / `summary` / `entity_*` / `anchor`（结果与证据指向，见 `10` §5.1） | 只加列加索引 |
| `000030` | `ai_runs.db_session_id` + `(org_id, user_id, db_session_id, status)` 索引（会话列表「待确认」徽标与换设备恢复，见 `03` §5.4） | 只加列加索引 |

squash 前的历史迁移已合并为这 6 组最终 schema。

- squash 前的历史演进不再逐版本回放；存量库（已有 `schema_migrations`）由版本记录直接视为 000006，新库从 000001 全量建，再顺序执行 000007 及之后的增量。squash 前如需回滚到中间版本，只能用备份库。
- 启动时自动 `m.Up()`；`sqlite3.Config{NoTxWrap:true}`（`PRAGMA foreign_keys` 在事务内无效）。
- 存量库无 `schema_migrations` 但有 `users` 时 `Force(baselineVersion=6)` 跳过 baseline。
- **生产不自动执行 down**；需要回滚时用 CLI 或显式调用 `m.Steps(-1)` / `m.Down()`。
- 新增迁移规范：禁止手写 `BEGIN`/`COMMIT`；仅 `000001_baseline` 允许 `IF NOT EXISTS`，后续脚本必须精确表达增量。
- 升级 `mattn/go-sqlite3` 后执行 `make sync-vec-headers`，再完整 `make check`。

## 8. 日志与可观测

| 通道 | 内容 |
|---|---|
| stdout `slog` JSON | 结构化运行日志，级别由 `logging.level` 控制（`debug`/`info`/`warn`/`error`） |
| `logging.dir/preview.log` | 每请求访问日志（时间/IP/UA/path/status）；SSE 与媒体路径跳过 `ctx.Record()` 以保持流式 |
| `rag: reindex progress` | 全量重建每 20 个文件输出一次进度 |
| 审计日志 | `audit_logs` 表：全平台写请求（`http.*`）+ AI（`ai.chat` / `ai.run.finish` / `tool.*` / `ai.approval`）+ 定时执行（`job.run.*` / `notify.*`）；`/inbox` 的「审计日志 / 邮件记录」页签只读查询与 CSV 导出。保留 180 天（启动清理一次 + 每天 04:30 `audit_retention`），不存请求体原文，IP 只存网段 |
| 告警示例 | 「首个注册者将成为超管」、MCP 服务不可达、cron/时区非法、RAG 建表失败降级、索引钩子失败、`cron trigger done/failed`（未知 `target_type`、非法 cron 与目标不存在会写 `error: ...` 状态） |

**审计留存与查询**：审计表按 180 天保留（`auditRetentionDays`，`internal/server/audit.go`）；启动时清理一次，调度开启后每天 04:30 由 `audit_retention` 任务再清一次。需要长期留存时在 `/inbox` 的「审计日志」页签导出 CSV 归档，不要依赖改大窗口。常用排查：

```sql
-- 某个任务的执行审计
SELECT ts, action, trigger, status, duration_ms, channels FROM audit_logs
 WHERE target_type = 'job' AND target_id = '9' ORDER BY id DESC LIMIT 50;
-- 最近失败的工具调用
SELECT ts, action, status, detail FROM audit_logs
 WHERE category = 'ai' AND status = 'error' ORDER BY id DESC LIMIT 20;
-- 按人看写操作
SELECT ts, category, action, status FROM audit_logs
 WHERE user_id = 2 AND trigger = 'http' ORDER BY id DESC LIMIT 50;
```

手工清理（无外键，删除安全）：`DELETE FROM audit_logs WHERE ts < '2026-01-01';`

## 9. 常见运维问题

| 现象 | 排查与处理 |
|---|---|
| **删掉的文件仍被 AI 检索/引用** | 多为绕过接口删除或 `HandleDelete` 失败留下的孤儿索引；执行 `POST /api/ai/reindex` 即会按 owner 清掉，用 `/api/ai/reindex/status` 的 `pruned` 与 `/api/ai/index-status` 核对；若属 §5.3 边界表里的非孤儿残留，才用 `make ragclean ARGS=--reset` |
| `no such module: fts5` | 直接 `go run` 缺 build tag；一律走 `make` 入口 |
| 改了 `dim` 后检索无结果 | 向量已作废，`POST /api/ai/reindex` 重建，用 `/api/ai/reindex/status` 看进度 |
| 索引重建一直 `running` | 查 `currentPath` 与日志 `rag: reindex progress`；单文件超时 5 分钟，embedding 失败记 `error` 状态行，下次钩子或重建重试 |
| 数据库很大但文件不多 | vec0/FTS5 惰性删除残留；`make ragclean ARGS=--reset` + 重启 + reindex |
| 上传成功但目录树看不到 | 命中 `server.hidden`；查看上传响应 `hiddenNames` 或调整 `hidden` |
| 刷新 `/file`、`/jobs` 等返回 401 | `config.yaml` 的 `routes` 未把该路径注册为 `__spa__` |
| 定时任务（含编排型）没执行 | 依次查 `schedule.enabled` → `cronExpr` 合法性 → 任务 / 规则 `enabled` → `lastRunAt` / `lastStatus`（未知 `target_type` / 目标不存在会写 `error: ...`）→ 目标任务归属与是否被删 → 15 分钟单次超时 → 分钟键防重 → 删任务时的级联清理；任务增删改下一分钟生效 |
| AI 提示词任务没调工具 / 工具报错 | 依次查「静态预授权」框是否填了工具名（留空即不调工具，仍是单次文本生成）→ 工具名是否存在、是否命中黑名单、是否误填了 `api/<path>` → 上游是否支持非流式 `tools` / `tool_calls`（不支持时不会发起调用）→ 写类工具是否已列入白名单（填写即预授权）→ 日志 `scheduled job agent tool` 与 `pipeline_runs` 步骤结果；轮次上限可配（llm 步 `with.maxRounds`，默认 5、上限 20），轮次用尽会强制输出文本 |
| 「立即执行」后流程图长时间不更新 | 进度按 DAG 层推送：慢步骤（如 `llm`，单步最长 5min）期间无新事件属正常；SSE 每 15s 发一条心跳注释行，超过 ~1min 无任何字节到达说明连接被中间层掐断（确认反代 `proxy_buffering off` / `proxy_read_timeout`），前端断流会自动降级拉取最终结果 |
| 收不到提醒邮件 | 依次查 `schedule.enabled`、`notify.email.enabled` + `host`/`user`、`EMAIL_PASS`、用户邮箱、任务是否 `done`、当天是否已去重（去重在发布前，SMTP 失败不重投） |
| 定时任务结果邮件正文排版乱 / 没有样式 | 查 `ai.chat.api_key`/`base_url` 是否配置、上游是否支持非流式生成、日志 `email notify: AI format failed`；60s 超时或返回空会降级为 `mdToHTML` 正文（模板不变），邮件仍会投递 |
| 邮件正文里的外链 / 图片 / 脚本不见了 | 消毒层只放行语义标签与 `site_url` 同域链接，脚本/图片/表单整棵丢弃、外链降级为纯文字；属预期行为 |
| 邮件里没有跳转按钮 | `site_url` 未配置或不是 http(s) |
| 邮件里没有「AI 建议」区块 | 依次查 `notify.email.ai_advice.enabled`（显式 false 即关）、`ai.chat` 是否配好、日志 `email notify: advice failed, send without it`；超时 90s、模型返回空白或工具循环无结果都会静默降级（属预期，邮件照发） |
| 建议里没有联网信息 | 未配置 MCP 检索工具，或 `notify.email.ai_advice.web_search: false`；`web_search` 是能力别名，只在 MCP 工具名含 `search` 时展开 |
| 保存任务时出现「建议检查」提示 | 不是错误：① 多个 `tool/send_email` 步骤只差 `to` → 合并为一步并用 `cc`；② llm 步 prompt 里有 `{{日期}}` 这类不会展开的占位符 → 改成正文或 `{{ params.* }}` / `{{ steps.*.output }}`。两类都可直接忽略保存 |
| 工具报 `unknown argument(s) … only accepts …` | 模型传了 schema 没声明的参数（此前被静默忽略）；按提示改参数名，或确属新能力时先加 schema |
| AI 入口不显示 | `GET /api/ai/status` 的 `enabled`；检查 `AI_API_KEY` 与 `base_url` |
| 公网访问 API 很慢 | 确认响应压缩生效、客户端带 `Accept-Encoding`、反代 `proxy_buffering off` |
| 疑似 token 泄漏 | 轮换 `app_secrets` 的 token 密钥并重启，全部用户重新登录 |
| 移动端缺上传/分享管理/用户管理 | 设计如此，复杂操作在 PC 端完成 |

## 10. 安全运维

- 后端只绑定回环，由 nginx 终结 TLS；`client_max_body_size 512m`、`proxy_buffering off`、`proxy_read_timeout 3600s`。
- 密钥全部环境变量注入；误入 git 历史视为泄漏，先吊销再重写历史。
- `ADMIN_SETUP_TOKEN` 只在用户表为空时校验，部署到首次注册之间应始终配置。
- token 默认 30 天（示例配置 7 天），无状态、不可单独吊销；登录失败 5 次/分钟/IP、分享密码 5 次/5 分钟由 `rate_limits` 持久化。
- HTML 预览运行在无 `allow-same-origin` 的沙箱 iframe；`/api/*` 固定 `Access-Control-Allow-Origin: null`。
- 邮件正文经 HTML 转义，`safeHref` 只允许 http(s) 且与 `site_url` 同 host；AI 排版结果另经 `sanitizeAIHTML` 标签白名单（脚本/图片/表单整棵丢弃，`style`/`class`/`on*` 全丢），模型不直接产出邮件外框。
