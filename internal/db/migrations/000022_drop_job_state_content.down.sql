-- 000022_drop_job_state_content.down.sql
ALTER TABLE job_state ADD COLUMN goal TEXT NOT NULL DEFAULT '';
ALTER TABLE job_state ADD COLUMN state TEXT NOT NULL DEFAULT '';
ALTER TABLE job_state ADD COLUMN best TEXT NOT NULL DEFAULT '';
