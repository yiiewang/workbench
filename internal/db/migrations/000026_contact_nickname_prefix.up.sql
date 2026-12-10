-- 邮箱联系人默认昵称改为「@ 前内容」：把历史占位（昵称 = 完整邮箱）统一归一。
-- 覆盖存量邮箱联系人与存量用户；真实昵称（不等于邮箱）一律不动。
UPDATE users SET nickname = substr(email, 1, instr(email, '@') - 1)
WHERE COALESCE(email, '') <> ''
  AND nickname = email;
