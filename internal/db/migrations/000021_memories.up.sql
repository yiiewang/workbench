-- 000021_memories.up.sql
-- 全系统唯一的一套长期记忆：管家（定时任务）与人对话读写同一张表。
-- 不是「任务记忆 + 会话记忆」两套：job_state 只管调度控制，会话摘要只管压缩。
CREATE TABLE IF NOT EXISTS memories (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    org_id INTEGER NOT NULL,
    user_id INTEGER NOT NULL,
    kind TEXT NOT NULL DEFAULT 'fact',       -- fact | preference | decision | todo
    content TEXT NOT NULL,                    -- 一句话事实（检索单元）
    tags TEXT NOT NULL DEFAULT '[]',          -- JSON 数组
    source TEXT NOT NULL DEFAULT '',          -- chat | job | manual
    source_ref TEXT NOT NULL DEFAULT '',      -- 会话 id / 执行 id
    pinned INTEGER NOT NULL DEFAULT 0,        -- 固定注入，不参与相似度裁剪
    hits INTEGER NOT NULL DEFAULT 0,          -- 被召回次数
    content_hash TEXT NOT NULL,               -- 去重：同一条只存一次
    created_at TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at TEXT NOT NULL DEFAULT (datetime('now')),
    UNIQUE(org_id, user_id, content_hash)
);
CREATE INDEX IF NOT EXISTS idx_memories_owner ON memories(org_id, user_id, pinned, updated_at);
