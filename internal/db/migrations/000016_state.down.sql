-- 000016_state.down.sql
ALTER TABLE inbox_messages DROP COLUMN replied_at;
DROP TABLE IF EXISTS job_state;
