-- 000009_task_reminders.up.sql
-- 任务多重提醒：JSON 数组，元素为「相对计划开始时刻提前的分钟数」（0 = 准时）。
-- 例：[0, 15, 1440] = 准时、提前 15 分钟、提前 1 天各提醒一次。
-- 空串或 '[]' 表示不额外提醒（仍保留 scheduled_time / due_time 的到点提醒）。
ALTER TABLE tasks ADD COLUMN reminders TEXT NOT NULL DEFAULT '';
