-- 000014_task_parent.up.sql
-- 重复任务实例链：自动生成的下一条实例指向系列首条（模板）任务 id。
-- 空串 = 一次性任务 / 系列首条本身。规则仍存 repeat_rule，本列只用于串起同系列实例，
-- 便于级联编辑/删除与「同系列已生成真实实例」的去重判断。
ALTER TABLE tasks ADD COLUMN parent_task_id TEXT NOT NULL DEFAULT '';
CREATE INDEX IF NOT EXISTS idx_tasks_parent ON tasks(parent_task_id);
