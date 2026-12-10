-- 000015_research.up.sql
-- 研究任务档案：跨 cron 轮次推进的长时任务状态。
-- 每次触发只推进一小步，进度写回本表，下一次触发接着做——
-- 单次 llm 步的 maxRounds 上限被「轮次 × 次数」绕过，档案本身也不占模型上下文。
-- state 是自由正文（已确认事实 / 已排除方案 / 当前假设 / 下一步），由模型写回，
-- 不做结构化拆列：研究进展的形状无法预先约定，硬拆只会逼模型填无意义的字段。
CREATE TABLE IF NOT EXISTS research_topics (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    org_id INTEGER NOT NULL,
    user_id INTEGER NOT NULL,
    title TEXT NOT NULL,
    goal TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'active',   -- active | paused | done
    iteration INTEGER NOT NULL DEFAULT 0,    -- 已推进轮次（执行前置自增）
    state TEXT NOT NULL DEFAULT '',
    best TEXT NOT NULL DEFAULT '',
    job_id INTEGER NOT NULL DEFAULT 0,       -- 关联的定时任务（0 = 尚未建任务）
    last_run_at TEXT NOT NULL DEFAULT '',
    created_at TEXT DEFAULT (datetime('now')),
    updated_at TEXT DEFAULT (datetime('now'))
);

CREATE INDEX IF NOT EXISTS idx_research_owner ON research_topics(org_id, user_id, id DESC);
CREATE INDEX IF NOT EXISTS idx_research_job ON research_topics(job_id);
