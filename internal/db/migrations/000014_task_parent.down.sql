-- 000014_task_parent.down.sql
DROP INDEX IF EXISTS idx_tasks_parent;
ALTER TABLE tasks DROP COLUMN parent_task_id;
