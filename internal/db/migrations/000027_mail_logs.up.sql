-- 邮件记录：所有实际投递的邮件（Todo 提醒 / 定时任务结果 / 工具发信）各落一行。
-- 与 audit_logs 分开：这里要存正文、收件人/抄送与真实投递结果（queued → sent/failed），
-- 审计仍只记「发生了发信」与字段名，不落原文。
CREATE TABLE mail_logs (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    ts            TEXT NOT NULL,
    org_id        INTEGER NOT NULL,
    user_id       INTEGER NOT NULL,
    source        TEXT NOT NULL,
    to_addr       TEXT NOT NULL,
    cc_addrs      TEXT NOT NULL DEFAULT '[]',
    subject       TEXT NOT NULL,
    body          TEXT NOT NULL DEFAULT '',
    status        TEXT NOT NULL,
    error         TEXT NOT NULL DEFAULT '',
    sent_at       TEXT NOT NULL DEFAULT '',
    related_type  TEXT NOT NULL DEFAULT '',
    related_id    TEXT NOT NULL DEFAULT '',
    related_label TEXT NOT NULL DEFAULT ''
);

CREATE INDEX idx_mail_logs_org_ts ON mail_logs(org_id, ts);
CREATE INDEX idx_mail_logs_user_ts ON mail_logs(user_id, ts);
