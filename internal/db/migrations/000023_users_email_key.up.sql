-- 000023_users_email_key.up.sql
-- 邮箱是用户的唯一键，也是必填项。
-- 1) 规范化：小写 + 去空格（唯一键比较必须大小写不敏感）
-- 2) 存量空邮箱回填一个占位（唯一键不允许空；占位后可在「设置」里改）
-- 3) 唯一索引
UPDATE users SET email = lower(trim(email)) WHERE email IS NOT NULL;
UPDATE users SET email = lower(name) || '@workbench.local' WHERE trim(COALESCE(email,'')) = '';
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email ON users(email);
