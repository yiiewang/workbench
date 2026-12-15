-- 运行归属的数据库会话：断连/换设备后按会话找回运行中的对话与待确认审批。
-- 0 = 未知（请求未带 dbSessionId，例如旧版本前端或新对话落库失败）。
ALTER TABLE ai_runs ADD COLUMN db_session_id INTEGER NOT NULL DEFAULT 0;

-- 会话列表徽标：按 org+user+会话查最近仍在 running 的 run
CREATE INDEX IF NOT EXISTS idx_ai_runs_session
    ON ai_runs(org_id, user_id, db_session_id, status);
