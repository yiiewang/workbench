-- 000010_inbox_audit.up.sql
-- 站内信 + 审计日志：定时任务结果默认只发站内信并写审计，邮件改为显式动作
-- （Definition 含 tool/send_email，或任务 notify.email=true）。设计见 docs/08。

-- 站内信：一人一条，来源可追溯（job 执行 / AI notify_user / 系统）
CREATE TABLE inbox_messages (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    org_id INTEGER NOT NULL DEFAULT 0,
    user_id INTEGER NOT NULL,
    source TEXT NOT NULL DEFAULT 'system',   -- job_run / notify_user / system
    source_id TEXT NOT NULL DEFAULT '',      -- job_run id / pipeline_run_id，便于回跳
    subject TEXT NOT NULL,
    body TEXT NOT NULL DEFAULT '',           -- Markdown，与邮件正文同源
    link TEXT NOT NULL DEFAULT '',           -- 前端跳转路径，如 /jobs?id=9
    read_at TEXT NOT NULL DEFAULT '',
    created_at TEXT DEFAULT (datetime('now', 'localtime')),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
CREATE INDEX idx_inbox_user ON inbox_messages(user_id, id DESC);
CREATE INDEX idx_inbox_unread ON inbox_messages(user_id, read_at);

-- 审计：只追加，不更新不删除；user_id=0 表示系统动作
CREATE TABLE audit_logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    ts TEXT NOT NULL DEFAULT (datetime('now', 'localtime')),
    org_id INTEGER NOT NULL DEFAULT 0,
    user_id INTEGER NOT NULL DEFAULT 0,
    action TEXT NOT NULL,                    -- job.run.start / job.run.finish / notify.email / notify.inbox
    target_type TEXT NOT NULL DEFAULT '',    -- job / pipeline_run
    target_id TEXT NOT NULL DEFAULT '',      -- job id / pipeline_run_id
    trigger TEXT NOT NULL DEFAULT '',        -- cron / manual
    status TEXT NOT NULL DEFAULT '',         -- running / ok / error: ...
    duration_ms INTEGER NOT NULL DEFAULT 0,
    channels TEXT NOT NULL DEFAULT '',       -- inbox,email（实际投递渠道）
    detail TEXT NOT NULL DEFAULT ''          -- JSON：步骤摘要、错误、收件人（脱敏）
);
CREATE INDEX idx_audit_target ON audit_logs(target_type, target_id, id DESC);
CREATE INDEX idx_audit_user ON audit_logs(org_id, user_id, id DESC);
