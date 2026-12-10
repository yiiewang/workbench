-- 任务邮件抄送：同组织用户 id 数组（JSON），任务到期/提醒邮件带上。
-- 与 job 的 notify_json.cc 同一套语义：保存时去重、排除本人、最多 10 人、必须同组织。
ALTER TABLE tasks ADD COLUMN cc TEXT NOT NULL DEFAULT '[]';
