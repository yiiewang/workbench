-- 000012_audit_scope.up.sql
-- 审计扩展到全平台操作（docs/08）：补分类与来源网段。
-- category：auth / user / file / task / share / ai / job / system
-- ip：脱敏网段（IPv4 /24、IPv6 /48），不存完整地址
ALTER TABLE audit_logs ADD COLUMN category TEXT NOT NULL DEFAULT '';
ALTER TABLE audit_logs ADD COLUMN ip TEXT NOT NULL DEFAULT '';

-- 历史记录归类：任务执行 → job，通知投递 → system
UPDATE audit_logs SET category = 'job' WHERE action LIKE 'job.%' AND category = '';
UPDATE audit_logs SET category = 'system' WHERE action LIKE 'notify.%' AND category = '';

CREATE INDEX IF NOT EXISTS idx_audit_category ON audit_logs(org_id, category, id DESC);
