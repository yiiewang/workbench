-- 000017_drop_research.up.sql
-- 回收：把旧研究档案里已有的进度搬进通用 job_state，然后删表。
-- 只处理 job_id > 0 的档案（有对应任务）；孤儿档案没有承载对象，随表删除。
INSERT INTO job_state (job_id, goal, state, best, iteration, status, last_run_at)
SELECT r.job_id, r.goal, r.state, r.best, r.iteration, r.status, r.last_run_at
FROM research_topics r
WHERE r.job_id > 0
  AND EXISTS (SELECT 1 FROM jobs j WHERE j.id = r.job_id)
ON CONFLICT(job_id) DO UPDATE SET
  goal        = excluded.goal,
  state       = excluded.state,
  best        = excluded.best,
  iteration   = excluded.iteration,
  status      = excluded.status,
  last_run_at = excluded.last_run_at,
  updated_at  = datetime('now');

DROP TABLE IF EXISTS research_topics;
