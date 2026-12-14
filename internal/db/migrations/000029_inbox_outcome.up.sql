-- 000029_inbox_outcome.up.sql
-- 站内信「结果字段」：让一条消息自己能说清这是什么结果、去哪看证据（docs/10 §5.1）。
--
-- 此前消息只有 subject/body/link：列表里看不出成败，筛选不了失败，
-- 详情页也无法知道该去哪一步找证据，只能靠 body 里那段模型输出的开头。
--
--   status      投递时由执行结果派生：ok / failed / skipped（空 = 未知，历史行）
--   summary     一句话结论（后端从输出里取结论段，≤200 字），列表与提示条只读它
--   entity_type 证据类型（pipeline_run / job ...），P3 只写 pipeline_run
--   entity_id   证据 id（pipeline_runs.id），与 link 同源但可用于程序化取数
--   anchor      落地锚点（失败步骤 id），与 link 的 ?node= 一致
ALTER TABLE inbox_messages ADD COLUMN status TEXT NOT NULL DEFAULT '';
ALTER TABLE inbox_messages ADD COLUMN summary TEXT NOT NULL DEFAULT '';
ALTER TABLE inbox_messages ADD COLUMN entity_type TEXT NOT NULL DEFAULT '';
ALTER TABLE inbox_messages ADD COLUMN entity_id TEXT NOT NULL DEFAULT '';
ALTER TABLE inbox_messages ADD COLUMN anchor TEXT NOT NULL DEFAULT '';

-- 收件箱「失败」档按 status 过滤，不再靠 subject LIKE '失败%'
CREATE INDEX IF NOT EXISTS idx_inbox_status ON inbox_messages(user_id, status, id DESC);
