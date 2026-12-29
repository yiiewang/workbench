CREATE TABLE workspace_profiles (
    id               TEXT PRIMARY KEY,
    org_id           INTEGER NOT NULL,
    user_id          INTEGER NOT NULL,
    name             TEXT NOT NULL,
    description      TEXT NOT NULL DEFAULT '',
    default_gateway  TEXT NOT NULL DEFAULT '',
    tool_names_json  TEXT NOT NULL DEFAULT '[]',
    mcp_servers_json TEXT NOT NULL DEFAULT '[]',
    allow_write_json TEXT NOT NULL DEFAULT '[]',
    active           INTEGER NOT NULL DEFAULT 0,
    created_by       INTEGER NOT NULL DEFAULT 0,
    created_at       TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at       TEXT NOT NULL DEFAULT (datetime('now')),
    UNIQUE (org_id, user_id, name)
);

CREATE UNIQUE INDEX idx_workspace_profiles_active ON workspace_profiles(org_id, user_id) WHERE active = 1;
CREATE INDEX idx_workspace_profiles_owner ON workspace_profiles(org_id, user_id, updated_at DESC);
