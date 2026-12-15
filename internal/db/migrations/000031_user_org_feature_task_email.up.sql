-- 000031_user_org_feature_task_email.up.sql
-- 新增功能开关 task_email（任务邮件提醒）：存量成员关系默认开启；
-- 关系状态非 active 的用户在读取侧统一判为不可用。
INSERT OR IGNORE INTO user_org_feature (user_id, org_id, feature_code, enabled)
SELECT uo.user_id, uo.org_id, 'task_email', 1
FROM user_orgs uo
JOIN users u ON u.id = uo.user_id
JOIN orgs o ON o.id = uo.org_id;
