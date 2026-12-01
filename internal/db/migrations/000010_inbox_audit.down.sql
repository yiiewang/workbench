-- 000010_inbox_audit.down.sql
DROP INDEX IF EXISTS idx_audit_user;
DROP INDEX IF EXISTS idx_audit_target;
DROP TABLE IF EXISTS audit_logs;
DROP INDEX IF EXISTS idx_inbox_unread;
DROP INDEX IF EXISTS idx_inbox_user;
DROP TABLE IF EXISTS inbox_messages;
