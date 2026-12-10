-- 000019_task_completed_at.up.sql
-- 任务完成时间：status 迁到 done 时写入，迁出时清空。
--
-- 为什么需要它：updated_at 在改标题、调优先级、拖排序时都会刷新，
-- 拿它当「完成时间」会把「昨天完成、今天改了标题」算成今天完成。
--
-- 日历据此收窄渲染区间：已完成的任务只画到完成当天，不再延伸到原定截止日。
ALTER TABLE tasks ADD COLUMN completed_at TEXT NOT NULL DEFAULT '';

-- 回填：存量已完成的记录用 updated_at 近似（这是当时唯一可用的信息）；
-- 没有 updated_at 的退到 created_at，宁可粗略也不要留空导致日历仍按 due 铺满。
UPDATE tasks
   SET completed_at = COALESCE(NULLIF(updated_at, ''), created_at, '')
 WHERE status = 'done' AND completed_at = '';
