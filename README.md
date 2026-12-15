# Workbench

Personal dev platform — file browser, markdown viewer, todo board, and API tools for daily development workflows. Built with Go + SQLite.

## Screenshots

> 截图取自仓库内的静态原型（`frontend/prototype/desktop-ui-light.html`、`mobile-ui.html`，示例数据），用于展示版式与信息密度；运行时界面由同一套组件渲染。
>
> 原型统一存放在 `frontend/prototype/`，总览入口为 `frontend/prototype/index.html`（按主题分组列出全部独立原型）。

**Desktop**

<table>
<tr>
<td width="50%"><img src="docs/images/desktop-home.png" alt="Home"><br><sub>Home — AI hero, quick entries, recent files</sub></td>
<td width="50%"><img src="docs/images/desktop-files.png" alt="File browser"><br><sub>File browser — explorer, tabs, AI side rail</sub></td>
</tr>
<tr>
<td><img src="docs/images/desktop-markdown.png" alt="Markdown"><br><sub>Markdown preview — doc meta, TOC, linked tasks</sub></td>
<td><img src="docs/images/desktop-todo.png" alt="Todo"><br><sub>Todo — quadrants, progress, global search</sub></td>
</tr>
<tr>
<td><img src="docs/images/desktop-jobs.png" alt="Jobs"><br><sub>Scheduled jobs — list, run log, delivery policy</sub></td>
<td><img src="docs/images/desktop-ai.png" alt="AI agent"><br><sub>AI agent — tool approvals, citations, run trace</sub></td>
</tr>
<tr>
<td><img src="docs/images/desktop-audit.png" alt="Audit"><br><sub>Audit log — read-only, per-org, CSV export</sub></td>
<td></td>
</tr>
</table>

**Mobile** (`/m/*`, auto-served at ≤900px)

<table>
<tr>
<td align="center"><img src="docs/images/mobile-home.png" width="176" alt="Mobile home"><br><sub>Home</sub></td>
<td align="center"><img src="docs/images/mobile-files.png" width="176" alt="Mobile files"><br><sub>Files</sub></td>
<td align="center"><img src="docs/images/mobile-todo.png" width="176" alt="Mobile todo"><br><sub>Todo</sub></td>
<td align="center"><img src="docs/images/mobile-profile.png" width="176" alt="Mobile profile"><br><sub>Profile</sub></td>
</tr>
</table>

## Quick Start

> 环境要求、完整构建命令、首次管理员初始化与公网部署步骤见 [`docs/01-getting-started.md`](docs/01-getting-started.md)；Makefile target、构建约束、质量门禁与发布流程见 [`docs/04-build-and-release.md`](docs/04-build-and-release.md)；配置与运维见 [`docs/05-operations.md`](docs/05-operations.md)。

```bash
make all        # 构建前端 + 编译 Go 二进制（UI 经 //go:embed 内嵌）
make run        # 构建并启动（ALLOW_SYMLINK=true）
cd frontend && pnpm dev   # 前端热更新（Vite 4000 端口，不 embed）
```

服务端口由 `server.port` 决定：代码默认 `8080`，仓库 `config.yaml` 示例为 `8001`（`PORT` 环境变量可覆盖）。前端改动后必须重新编译二进制。

本地凭据放项目根的 `.env`（已加入 `.gitignore`，不会入库），**启动前手动 source**，程序不读 `.env`：

```bash
set -a; source .env; set +a
./workbench -config config.yaml
```

`.env` 与 `config.yaml` 里的 `${VAR}` 一一对应，改完重新 source 即可。

## First-time Setup (Admin Initialization)

On first launch the `users` table is empty. The **first user to set a password automatically becomes the super admin** and gains access to the User Management panel.

> **Secure the init window**: between deployment and first registration, anyone who can reach the server can claim the super admin. Set a one-time bootstrap token before first launch — the first registration must then present it:
>
> ```bash
> export ADMIN_SETUP_TOKEN=$(openssl rand -hex 16)   # remember this value
> make run
>
> # First registration (setupToken required only while no user exists; useless afterwards)
> curl -s -X POST http://localhost/api/set-password \
>   -H "Content-Type: application/json" \
>   -d '{"orgId":"acme","userId":"alice","newPassword":"your-password","setupToken":"<the-value>"}'
> ```
>
> Without `ADMIN_SETUP_TOKEN`, behavior falls back to first-come-first-admin and a warning is logged at startup. The token is only checked while the user table is empty.

> `orgId` is required at registration (it records which org the user belongs to). At **login** time, `orgId` is optional — usernames are globally unique, so you can sign in with just `userId` + `password`.

Then log in as that user in the browser — the User Management icon appears in the activity bar (admin only). Use it to create more users, reset passwords, change roles, and manage organizations.

Roles: `admin` (super admin, manages all users across orgs) and `user` (regular user).

## Configuration

All settings in `config.yaml`:

```yaml
server:
  port: 80                    # HTTP listen port
  static_dir: ./preview       # Directory to serve
  allow_symlink: false        # Strict path check (symlinks outside static_dir → 404). Env: ALLOW_SYMLINK=true to enable
  hidden:                     # Hide files from directory tree listing
    - "index.html"
    - ".*"
  process_data:               # Retention for process-data run dirs (see docs/02 §7)
    keep_runs: 50             # Keep the newest N run dirs per user per root
    max_age_days: 30          # Purge run dirs older than N days

database:
  path: ./data/workbench.db   # SQLite file path

auth:
  token_expiry_days: 7        # Token validity (keep short; leaked tokens self-expire sooner)

routes:                       # URL routing
  "/todo": "/todo.html"       # 302 redirect
  "/index": "__listdir__"     # Directory listing
  "/todo.html": "Todo Board"  # Display name

logging:
  dir: ~/.local/state/workbench  # Access log directory
  level: info                    # Operational log level: debug | info | warn | error (structured JSON to stdout)

ai:                            # AI config: chat & embedding are independent sub-sections (often different services)
  chat:                        # chat model gateways (OpenAI-compatible)
    default: openai            # default gateway id; the UI can switch per conversation
    tools: false               # enable Agent tool calling (requires function-calling capable model)
    thinking: false            # include chat_template_kwargs.thinking=true
    gateways:
      - id: openai
        name: GPT-4o mini
        base_url: https://api.openai.com/v1
        api_key: "${AI_API_KEY}"   # ${VAR} is expanded at load time — export the variable, never commit real keys
        model: gpt-4o-mini
  embedding:                   # vector model (RAG semantic search over your files), enabled when base_url + model are set
    base_url: ""               # e.g. http://localhost:8000/v1 (vLLM); OpenAI-compatible /embeddings
    api_key: "${AI_EMBEDDING_API_KEY}"  # may stay empty for local deployments
    model: Qwen3-Embedding-8B
    dim: 1024                  # Matryoshka reduced dimension (Qwen3-Embedding native 4096); changing it invalidates all vectors
  mcp:                        # external MCP tools (stateless HTTP servers only); tools exposed as mcp_<name>_<tool>
    servers: []
    # - name: demo             # every external tool call requires user approval (same as built-in write tools)
    #   url: https://mcp.example.com/mcp
    #   headers:                # values support ${ENV_VAR} expansion, so tokens stay out of the repo
    #     Authorization: "Bearer ${MCP_DEMO_TOKEN}"
  code:                       # run_code sandbox (docker); disabled → the tool is not registered at all
    enabled: false            # build the image first: make sandbox-image
    image: cloaks/workbench-sandbox:latest
    network: false            # false → --network none
    timeout_seconds: 60       # per call; hard cap 600
    memory_mb: 512            # also used as --memory-swap (no swap headroom)
    cpus: 1.0
    max_output_bytes: 8192    # stdout+stderr combined; hard cap 12288

schedule:                      # cron scheduler + in-process event bus (internal/schedule)
  enabled: false               # config-only (no env override); enables all scheduler jobs
  timezone: Asia/Shanghai      # IANA timezone for cron evaluation
  todo_due_cron: "*/5 * * * *" # due-date scan frequency

notify:                        # notification channels (subscribe to the event bus)
  email:
    enabled: false             # requires schedule.enabled; recipient = task owner's email (per-user, set in UI)
    host: smtp.qq.com          # SMTP server (587 STARTTLS; port 465 often blocked by cloud providers)
    port: 587
    user: ""                   # SMTP auth username (full address for QQ mail)
    from: ""                   # sender address, defaults to user
    from_name: "Workbench"     # display name shown in the recipient's inbox
    # auth code is injected via env: EMAIL_PASS (never commit it)
```

### Environment Variables

There is no separate env override layer: **every** config value can reference an environment variable, expanded once at load time (docker-compose style).

| Syntax in `config.yaml` | Meaning |
|---|---|
| `${VAR}` | Empty string when unset |
| `${VAR:-default}` | Default when unset/empty; defaults may nest `${...}` (up to 8 levels) |
| bare `$` / `$VAR` | Left untouched (passwords, regexes, prices stay intact) |

```yaml
server:
  port: ${PORT:-8001}                      # numbers/bools: no quotes
  static_dir: "${STATIC_DIR:-./preview}"   # strings: quotes are fine
ai:
  chat:
    gateways:
      - base_url: "${AI_BASE_URL:-https://api.example.com/v1}"
        api_key: "${AI_API_KEY}"
```

Put local values in `.env` at the project root (git-ignored) and source it before launch — the binary never reads `.env` itself:

```bash
set -a; source .env; set +a
```

Common variables used by the shipped `config.yaml`: `PORT`, `STATIC_DIR`, `DB_PATH`, `LOG_DIR`, `ALLOW_SYMLINK`, `ADMIN_SETUP_TOKEN`, `WORKBENCH_SITE_URL`, `AI_API_KEY`, `AI_BASE_URL`, `AI_MODEL`, `AI_EMBEDDING_*`, `AI_CODE_ENABLED`, `AI_CODE_IMAGE`, `AI_CODE_NETWORK`, `AI_CODE_TIMEOUT`, `SMTP_HOST`, `EMAIL_USER`, `EMAIL_PASS`, `MCP_EXA_URL`, `EXA_API_KEY`, `TVLY_API_KEY`. All placeholders carry defaults, so the repo config runs without exporting anything.

## Features

- **File Browser** — Directory tree, tabbed editor, syntax highlighting for code/markdown/JSON
- **Markdown Viewer** — Rendered markdown with Mermaid diagrams, cross-file link navigation, anchor scrolling
- **JSON Viewer** — Collapsible tree view, raw text toggle, copy raw to clipboard
- **AI Chat & Agent** — OpenAI-compatible streaming chat with 18 built-in tools (file ops / search / task management / event publishing / scheduled jobs / pipelines / indexing) plus a conditionally registered `run_code` sandbox; Human-in-the-loop approval for write operations; `@` file references; reasoning display; optional deep thinking (draft → revise rounds, drafts shown in the collapsed process block); session history persisted in SQLite
- **Code Sandbox (`run_code`)** — lets the agent run real enumeration / search / numeric verification instead of guessing: a Python or Node script runs in a one-shot docker container (`--network none`, read-only rootfs, `--cap-drop ALL`, memory/CPU/pids caps) with only the caller's file root mounted at `/work`, so artifacts land straight in the file browser. Registered only when `ai.code.enabled` is on **and** docker + the image are present (`make sandbox-image`); each run needs approval, and scheduled jobs must list it in `allowWrite`
- **Event triggers** — a job can subscribe to `job.failed` / `task.overdue` via `context_json.subscribe`; a per-minute dispatcher wakes it through the same `runAIJobOnce` path (so quiet hours and daily quota still apply), with cursors kept in `job_state.meta.cursor` (failures deduped by `job_runs.id`, overdue once per day)
- **Inbox “reply”** — each inbox message has a `回复` action: it stamps `replied_at` (and `read_at`), opens the AI panel and prefills a quote line like `关于你 12-07 10:12 的那条消息（…）：` — nothing is sent until you type. The agent can see `replied_at` through `query_activity(scope=inbox)`
- **Job templates** — the new-job form has `模板`: `空白` / `观察型`. The observation preset fills a read-only pipeline (only `query_activity`), quota 3/day, quiet 23:00–08:00; when the model has nothing to say it outputs `SKIP` and the run is recorded but **not delivered**
- **Quiet hours & daily quota per job** — `{"policy":{"quota":{"perDay":3},"quiet":["23:00","08:00"]}}` in the job's `context_json`; the runner skips the whole cron round when the budget is spent (no run row, no inbox, no tokens). Manual "run now" bypasses it. Editable in the job form (每天上限 / 静默时段)
- **Scheduled Tasks & Notifications** — Hand-written cron engine + in-process event bus; one scanner over `schedule_triggers`; a job can run an AI prompt, a tool, an in-site API call, or a pipeline at a cron time (static `allowWrite` pre-authorization; per-run history with target type and pipeline run id). For AI-prompt jobs, `allowWrite` doubles as the tool whitelist: the model can autonomously call only the listed tools (agent rounds configurable via `with.maxRounds` (default 5, max 20); listing = pre-approval), while an empty list keeps the original single text generation; scheduled-job results are re-formatted by AI into a letter-style email with a fixed Workbench shell and a sanitized HTML body (falls back to the card template when AI is unavailable); precise task-time reminders (start/due HH:mm); email delivery via SMTP 587 STARTTLS
- **Declarative Pipelines** — JSON `Definition` with DAG `needs`, `when`, `retry` and tool/api/llm steps, inlined in a scheduled job's `target` (AI can generate complex flows directly); run on cron or immediately; DAG view, node inspector and run overlay under `/jobs` with SSE live per-layer progress streaming
- **Todo ↔ File Linking** — Tasks can link files (tree picker in todo editor); the file viewer shows linked tasks with jump-to-task and link-existing-task actions
- **Download & Share** — Download any file; create time-limited, access-controlled shares for files or folders
- **Static File Serving** — HTML, Markdown, JSON, CSS, JS, images with path traversal protection; gzip/br response compression
- **Route Mapping** — Clean URLs, display name aliases, redirects, directory listings
- **Token Auth** — HMAC-SHA256 authentication; all file access requires valid Bearer token (fully private mode)
- **User Management** — Admin role with a user management UI (create / edit / reset-password / delete users across orgs, per-user notification email)
- **Share Management** — Create shares with access count limits, time ranges, optional passwords; manage all shares from sidebar panel
- **Todo Board** — User/org task management with conflict detection, optimistic-lock revision sync, multi-device support
- **SQLite Storage** — All data in a single portable `workbench.db` file (WAL mode)

### AI Agent Tools (20)

When `ai.chat.tools` is enabled, the chat agent can call these tools (write operations require in-chat approval):

| Category | Tools |
|---|---|
| Files | `list_dir` · `read_file` · `write_file` |
| Search | `search_files` |
| Memory | `update_state` (job-scoped only: writes `state` / `best` / `status`) |
| Sense | `query_activity` (read-only aggregate: files / tasks / jobs / chats / inbox / audit) |
| Sandbox | `run_code` (only when `ai.code.enabled` and docker + `cloaks/workbench-sandbox` image are present) |
| Tasks | `list_tasks` · `create_task` · `update_task` |
| Scheduled jobs | `list_jobs` (summary; pass `jobId` for the full definition) · `create_job` · `update_job` · `delete_job` · `run_job` |
| Pipelines | `run_pipeline` |
| Indexing | `reindex_files` · `reindex_status` |
| Events & notifications | `list_events` · `notify_user` · `send_email` |

### Feature Matrix (Desktop vs Mobile)

The mobile UI (`/m/*`, auto-served on viewports ≤900px) is a separate, browse-first view set that shares all business logic with the desktop UI. Complex management flows stay desktop-only by design.

| Capability | Desktop | Mobile |
|---|:---:|:---:|
| File browsing (tree / directory drill-down) | ✅ full sidebar tree + tabs | ✅ single-level drill-down list |
| File preview (markdown / code / image / audio / video) | ✅ | ✅ same viewer components |
| File upload | ✅ drag & drop / context menu | ✅ (from file picker) |
| File management (create / rename / move / delete) | ✅ | — |
| Multi-tab editor | ✅ | — |
| Markdown TOC (heading navigation) | ✅ | — |
| AI chat (streaming, `@` file references, reasoning, history) | ✅ floating panel | ✅ full-screen page |
| AI message actions (copy / regenerate / save as file) | ✅ | ✅ |
| AI document summary (one-click) | ✅ tab-bar button | — |
| Todo: view tasks | ✅ quadrant / board / calendar | ✅ status-grouped list |
| Todo: edit tasks | ✅ full editor | ✅ status toggle / check |
| Todo: create / delete tasks, quadrant & calendar views | ✅ | — |
| Todo ↔ file linking | ✅ picker + reverse-link | ✅ view links, open files |
| Share creation & management | ✅ | — |
| Share consumption (opening a shared link) | ✅ | ✅ dedicated mobile view |
| User management (admin) | ✅ | — |
| Organization switching | ✅ | ✅ profile page |
| Login / logout | ✅ | ✅ |
- **CORS Security** — Sandboxed iframe preview with null-origin CORS (no token leakage)

## API Endpoints

| Endpoint | Method | Description |
|---|---|---|
| `/__map__` | GET | Route configuration map (requires token) |
| `/__tree__` | GET | File directory tree (JSON, requires token) |
| `/api/org-members` | GET | List org members (`?orgId=xxx`, requires token) |
| `/api/login` | POST | Login (`{userId, password, orgId?}` — orgId optional, username globally unique) |
| `/api/set-password` | POST | Set/change password |
| `/api/me` | GET | Current user info (requires token) |
| `/tasks.json` | GET | Task data with version info (requires token) |
| `/tasks.json` | PUT | Update tasks + version (requires `Authorization: Bearer <token>`) |
| `/api/share` | GET | List my shares (requires token) |
| `/api/share` | POST | Create share `{resourcePath, resourceType, maxAccessCount, password, effectiveAt, expiresAt}` (requires token) |
| `/api/share/{id}` | DELETE | Revoke share (requires token) |
| `/api/profile/email` | POST | Update own notification email `{email}` (requires token) |
| `/api/tasks/{id}` | GET | Task detail (full fields incl. content; requires token) |
| `/api/ai/approval` | POST | Approve/decline an AI write-tool call `{id, approved}` (requires token) |
| `/api/jobs` | GET/POST | List / create scheduled jobs (`target`: ai / tool / interface / pipeline; requires token) |
| `/api/jobs/{id}` | PUT/DELETE | Update / delete a scheduled job (requires token) |
| `/api/jobs/{id}/runs` | GET | Execution history (target type, pipeline run id, steps summary; requires token) |
| `/api/pipeline/run` | POST | Run a pipeline Definition asynchronously (used by "Run now" in `/jobs`; requires token) |
| `/api/pipeline/runs` · `/api/pipeline/runs/{id}` | GET | List / detail of pipeline runs incl. per-step results (requires token) |
| `/api/pipeline/runs/{id}/stream` | GET | SSE live progress of a pipeline run: `progress` events with full run snapshot per DAG layer, `end` on terminal state (requires token) |
| `/api/schedule/triggers` | GET/POST | List / create cron trigger rules (requires token) |
| `/api/schedule/triggers/{id}` | GET/PUT/DELETE | Trigger detail / update / delete (requires token) |
| `/api/admin/users` | GET | List all users across orgs (admin only) |
| `/api/admin/users` | POST | Create user `{org, name, password, roleId, mobile}` (admin only) |
| `/api/admin/users/{id}` | PATCH | Update user `{name?, mobile?, password?, roleId?}` (admin only) |
| `/api/admin/users/{id}` | DELETE | Delete user (admin only, cannot delete self or last admin) |
| `/api/admin/roles` | GET | List roles (admin only) |
| `/s/{token}` | GET | Access shared resource (public, subject to share permissions) |
| `/api/*`, `/tasks.json` | OPTIONS | CORS preflight (returns 204) |

### Raw File Access

```bash
# Get raw file via curl (direct file path, no #)
curl http://host/goModule/v2.3.9.json

# Browser opens file viewer UI (with #)
http://host/#/goModule/v2.3.9.json
```

## Database

SQLite database (`data/workbench.db`, WAL mode):

| Table | Description |
|---|---|
| `visit_logs` | Per-request access records |
| `orgs` | Organizations |
| `users` | Users with SHA-256 password hashes, `version_json` for sync conflict detection |
| `tasks` | Per-user task lists |
| `shares` | Resource shares with access count, time range, password protection |
| `app_secrets` | Application secrets (token signing key, etc.) |

## Deployment (Public Server)

When exposing Workbench beyond localhost, put a reverse proxy in front and never expose the backend directly:

```
client ──HTTPS──> nginx (443, TLS) ──HTTP──> workbench (127.0.0.1:8001)
```

- **Bind the backend to loopback only** — the only public ports should be 80/443 on the proxy. Otherwise the backend serves plaintext and bypasses TLS entirely.
- **TLS**: on a server without a domain (bare IP), Let's Encrypt issues IP-address certificates via the `shortlived` profile (~6-day validity, auto-renewed):
  ```bash
  acme.sh --issue -d <server-ip> --webroot <acme-webroot> --cert-profile shortlived
  acme.sh --install-cert -d <server-ip> \
    --key-file <ssl-dir>/ip.key --fullchain-file <ssl-dir>/ip.crt \
    --reloadcmd "nginx -s reload"
  ```
  Mainland-China note: an unregistered (未备案) server typically gets TCP-through-TLS-reset on port 443 — verify your provider allows it, and make sure the security group actually opens 443.
- **Proxy settings that matter**:
  ```nginx
  client_max_body_size 512m;      # match the workbench upload limit (512MB)
  proxy_buffering off;            # required for SSE streaming (/api/ai/chat)
  proxy_read_timeout 3600s;
  ```
- **Never commit real secrets** (AI keys, bootstrap tokens) to the repository — inject them through environment variables. If a key ever lands in git history, treat it as leaked: revoke it at the provider, then rewrite history.

## Security

- **Path Traversal Protection** — `safeJoin` blocks `../` attacks (literal and URL-encoded)
- **Symlink Guard** — Default `allow_symlink: false` resolves symlinks and verifies real path stays within `static_dir`
- **CORS for Sandboxed iframe** — Preview iframe uses `sandbox` without `allow-same-origin`; API responses include `Access-Control-Allow-Origin: null` to allow script execution without token leakage
- **Code Sandbox** — `run_code` never runs on the host: scripts go into a one-shot container with no network (`ai.code.network: false` → `--network none`), a read-only root filesystem, `--cap-drop ALL`, `no-new-privileges`, memory/CPU/pids limits, and only the caller's file root bind-mounted at `/work`. The container runs as the workbench process's uid:gid, so artifacts are not orphaned as root — **run workbench as an unprivileged user** to get that benefit (as root, root-in-container maps to root on the mount). No shell is exposed: the whitelist is `python3` / `node` only, fed a script file. Timeouts kill the container, not just the CLI
- **Token Auth** — Bearer token (HMAC-SHA256), not stored in cookies; write operations require valid token
- **Short Token Lifetime** — `token_expiry_days: 7` by default; leaked tokens self-expire quickly and cannot be revoked individually (re-issue requires rotating the signing secret)
- **Admin Init Guard** — First registration requires a one-time `ADMIN_SETUP_TOKEN` when configured (constant-time compare), closing the deployment-to-registration race window

## Directory Structure

```
workbench/
├── cmd/workbench/main.go       # Entry point
├── embed.go                    # //go:embed frontend/dist — 内置 UI 资源
├── internal/
│   ├── config/                 # Config loading (YAML + env overrides, logging level)
│   ├── db/                     # SQLite layer: db/migrate/secrets/visits/users/tasks/shares/rate_limits
│   └── server/                 # HTTP handlers, auth, share, codes/response helpers, handler_test
├── frontend/                   # Vite + Vue3 + TypeScript 工程
│   ├── src/                    # 源码: TodoApp.vue / TaskItem.vue / MarkdownEditor.vue / todo-app.ts / common.ts
│   ├── dist/                   # 构建产物 (gitignored, make frontend 生成, //go:embed 嵌入)
│   ├── index.html / todo.html  # Vite 多入口
│   └── vite.config.ts          # manualChunks 拆 vendor + highlight.js 按需
├── preview/                    # Default serve directory (用户文件)
│   └── <org>/<user>/           # 用户工作区（文件浏览 + 分享）
├── scripts/package.sh          # Cross-platform packaging (used by `make package`)
├── scripts/sandbox/Dockerfile   # run_code sandbox image (python3 + node + numpy)
├── config.yaml                 # Configuration file
├── data/                       # Runtime data (gitignored)
├── Makefile                    # build / frontend / all / check
├── go.mod / go.sum
├── README.md
└── .gitignore
```

## Release Process

发布流程（版本 bump、tag、GitHub Release、跨平台打包与上传、发布检查清单）与全部构建说明统一维护在 [`docs/04-build-and-release.md`](docs/04-build-and-release.md#8-发布流程)。

## License

MIT
