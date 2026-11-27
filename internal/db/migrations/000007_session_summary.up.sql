-- 000007_session_summary.up.sql
-- 长会话压缩：会话级摘要 + 覆盖水位。
-- summary_upto 记录"已被摘要纳入的最后一条消息 clientMsgId"，之后的消息仍需原样发送；
-- 空串表示从未压缩。用 clientMsgId 而非行 id，前端才能把自己手里的消息与水位对上。
ALTER TABLE ai_sessions ADD COLUMN summary TEXT NOT NULL DEFAULT '';
ALTER TABLE ai_sessions ADD COLUMN summary_upto TEXT NOT NULL DEFAULT '';
