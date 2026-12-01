-- 000011_task_repeat.up.sql
-- 重复任务（视图展开语义）：JSON {"freq":"daily|weekdays|weekly|monthly|yearly","interval":1,"until":"YYYY-MM-DD"}。
-- 只存规则、不生成实例行；日历视图按规则展开虚拟实例，完成状态与数据始终记在基础任务上。
ALTER TABLE tasks ADD COLUMN repeat_rule TEXT NOT NULL DEFAULT '';
