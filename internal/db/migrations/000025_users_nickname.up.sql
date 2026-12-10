-- 用户昵称（显示名）：可空，空 = 回退登录名 name。
-- 登录名（name）仍是唯一键与目录层路径来源，昵称只影响展示。
ALTER TABLE users ADD COLUMN nickname TEXT NOT NULL DEFAULT '';
