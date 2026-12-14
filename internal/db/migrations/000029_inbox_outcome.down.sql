-- 000029_inbox_outcome.down.sql
DROP INDEX IF EXISTS idx_inbox_status;
ALTER TABLE inbox_messages DROP COLUMN anchor;
ALTER TABLE inbox_messages DROP COLUMN entity_id;
ALTER TABLE inbox_messages DROP COLUMN entity_type;
ALTER TABLE inbox_messages DROP COLUMN summary;
ALTER TABLE inbox_messages DROP COLUMN status;
