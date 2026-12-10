-- 000022_drop_job_state_content.up.sql
-- 内容归记忆（memories），job_state 只留调度控制。
-- goal / state / best 三个内容字段作废：跨轮进展改用 remember / recall。
ALTER TABLE job_state DROP COLUMN goal;
ALTER TABLE job_state DROP COLUMN state;
ALTER TABLE job_state DROP COLUMN best;
