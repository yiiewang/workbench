DROP INDEX IF EXISTS idx_ai_runs_session;
ALTER TABLE ai_runs DROP COLUMN db_session_id;
