-- 000016_state.up.sql
-- 通用「任务状态」：任意 job 都可以带一段自己维护的文本，跨 cron 轮次冷启动。
--
-- 这里没有任何「研究 / 管家」语义——state 是原语，不是功能：
--   · 一次性任务不用它
--   · 想持续推进的任务把它当记忆（goal / state / best 都是自由文本）
--   · 想观察的任务用它记「说过的」「当天配额」（meta）
--
-- 独立成表而不是 jobs 列：写状态不该刷新定义行的 updated_at，
-- 列表查询也不该把 KB 级正文一起搬出来。
CREATE TABLE IF NOT EXISTS job_state (
    job_id      INTEGER PRIMARY KEY,
    goal        TEXT NOT NULL DEFAULT '',
    state       TEXT NOT NULL DEFAULT '',
    best        TEXT NOT NULL DEFAULT '',
    iteration   INTEGER NOT NULL DEFAULT 0,
    status      TEXT NOT NULL DEFAULT 'active',   -- active | paused | done
    meta        TEXT NOT NULL DEFAULT '{}',       -- 预约载体：{"said":[...],"quota":{"date":"..","count":N}}
    last_run_at TEXT NOT NULL DEFAULT '',
    updated_at  TEXT DEFAULT (datetime('now')),
    FOREIGN KEY (job_id) REFERENCES jobs(id) ON DELETE CASCADE
);

-- 站内信「被接话」的时刻（空 = 未接话）。回复进 AI 对话，不建 thread 表：
-- 写入方 = 前端点击「回复」，读取方 = agent 下一轮判断哪条说过、人接没接。
ALTER TABLE inbox_messages ADD COLUMN replied_at TEXT NOT NULL DEFAULT '';
