-- 000028_inbox_archive.up.sql
-- 站内信「归档」：把「已读」和「处理完毕」拆开（docs/10 §5.2）。
--
-- 此前只有 read_at：点开即已读，浮层把它从本地数组里删掉，人再也找不回来。
-- 归档是显式的「这条我处理完了」，与已读正交：
--   · 已读未归档 = 看过但还没处理，仍留在收件箱
--   · 归档       = 从默认列表收起，仍可按「已归档」筛出来回看
-- 保留策略暂不改（仍是每用户 200 条），分级裁剪随 P3 一起定。
ALTER TABLE inbox_messages ADD COLUMN archived_at TEXT NOT NULL DEFAULT '';

-- 收件箱默认按「未归档」过滤，翻页按 id 倒序
CREATE INDEX IF NOT EXISTS idx_inbox_archived ON inbox_messages(user_id, archived_at, id DESC);
