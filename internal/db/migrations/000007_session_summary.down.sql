-- 000007_session_summary.down.sql
ALTER TABLE ai_sessions DROP COLUMN summary_upto;
ALTER TABLE ai_sessions DROP COLUMN summary;
