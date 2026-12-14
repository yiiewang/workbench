-- 000028_inbox_archive.down.sql
DROP INDEX IF EXISTS idx_inbox_archived;
ALTER TABLE inbox_messages DROP COLUMN archived_at;
