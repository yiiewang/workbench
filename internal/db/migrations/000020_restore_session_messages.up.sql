-- 000020_restore_session_messages.up.sql
-- 对话正文回到数据库（曾有一段「过程数据文件化」的实验，已回退）。
-- 新库到这一步就是空表；存量库由一次性导入脚本从旧文件回填。
CREATE TABLE IF NOT EXISTS ai_session_messages (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    session_id INTEGER NOT NULL,
    client_msg_id TEXT NOT NULL,
    org_id INTEGER NOT NULL,
    user_id INTEGER NOT NULL,
    role TEXT NOT NULL,
    content TEXT NOT NULL DEFAULT '',
    extras TEXT NOT NULL DEFAULT '',
    created_at TEXT DEFAULT (datetime('now')),
    updated_at TEXT DEFAULT (datetime('now')),
    UNIQUE(session_id, client_msg_id)
);
CREATE INDEX IF NOT EXISTS idx_ai_session_messages_session ON ai_session_messages(session_id, id);
