-- 000018_global_daily_summary_email.up.sql
-- 预置全局任务「每日工作总结」(id=6) 原定义只有单个 llm 步，结果只写站内信；
-- 这里补一步 tool/send_email，让日报正文同时投递到收件人邮箱（docs/08 的显式邮件路径）。
-- 授权两侧都写：jobs.allow_write 列是 buildAIJobDefinition 的运行时权威，
-- definition.allowWrite 供前端展示；缺任一都会在 checkToolAllowWrite 处被拒。
-- 幂等：仅当仍是「单个 llm 步」的原始定义时改写，已有 send_email 的任务跳过。
UPDATE jobs
SET target_json = json_set(
        target_json,
        '$.definition.steps[' || json_array_length(json_extract(target_json, '$.definition.steps')) || ']',
        json('{"id":"send","uses":"tool/send_email","needs":["run"],"with":{"subject":"每日工作总结","body":"{{ steps.run.output }}"}}'),
        '$.definition.allowWrite',
        json('["send_email"]')
    ),
    allow_write = '["send_email"]',
    updated_at  = datetime('now')
WHERE id = 6
  AND user_id IS NULL
  AND json_array_length(json_extract(target_json, '$.definition.steps')) = 1
  AND json_extract(target_json, '$.definition.steps[0].uses') = 'llm';
