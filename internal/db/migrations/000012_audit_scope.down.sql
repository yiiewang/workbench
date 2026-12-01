-- 000012_audit_scope.down.sql
DROP INDEX IF EXISTS idx_audit_category;
ALTER TABLE audit_logs DROP COLUMN ip;
ALTER TABLE audit_logs DROP COLUMN category;
