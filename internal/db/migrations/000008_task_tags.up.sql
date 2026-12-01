-- 000008_task_tags.up.sql
-- 任务标签（对应 iOS 日历的「日历分类」，如 pipeline / 移动端）。
-- JSON 数组字符串；空串或 '[]' 表示未打标签（读出归一为 nil，omitempty 不下发）。
ALTER TABLE tasks ADD COLUMN tags TEXT NOT NULL DEFAULT '';
