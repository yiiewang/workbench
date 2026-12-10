-- 000018_global_daily_summary_email.down.sql
-- 回退到「只写站内信」：摘掉 send_email 步与两处预授权。
-- 仅回退本迁移写入的形态（2 步且第 2 步是 tool/send_email），其他定义不动。
UPDATE jobs
SET target_json = json_remove(target_json, '$.definition.allowWrite', '$.definition.steps[1]'),
    allow_write = '[]',
    updated_at  = datetime('now')
WHERE id = 6
  AND user_id IS NULL
  AND json_array_length(json_extract(target_json, '$.definition.steps')) = 2
  AND json_extract(target_json, '$.definition.steps[1].uses') = 'tool/send_email';
