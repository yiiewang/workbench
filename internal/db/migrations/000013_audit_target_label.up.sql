-- 000013_audit_target_label.up.sql
-- 审计目标可读名快照：审计页此前只有 target_type + target_id（job #15 / task #ai-1796…），
-- 看不出跑的是哪个任务、改的是哪篇任务、聊的哪个会话。写入时把目标当时的名字快照进来，
-- 只对新增记录生效，不做历史回填（历史行 target_label 为空，展示层退回 id）。
ALTER TABLE audit_logs ADD COLUMN target_label TEXT NOT NULL DEFAULT '';
