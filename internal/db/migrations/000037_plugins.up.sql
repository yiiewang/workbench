CREATE TABLE plugins (
    id               TEXT PRIMARY KEY,
    org_id           INTEGER NOT NULL DEFAULT 0,
    user_id          INTEGER NOT NULL DEFAULT 0,
    name             TEXT NOT NULL,
    kind             TEXT NOT NULL DEFAULT 'tool',
    manifest_json    TEXT NOT NULL,
    checksum         TEXT NOT NULL,
    permissions_json TEXT NOT NULL DEFAULT '{}',
    status           TEXT NOT NULL DEFAULT 'disabled',
    seq              INTEGER NOT NULL DEFAULT 0,
    last_error       TEXT NOT NULL DEFAULT '',
    created_by       INTEGER NOT NULL DEFAULT 0,
    created_at       TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at       TEXT NOT NULL DEFAULT (datetime('now')),
    UNIQUE (org_id, user_id, name)
);

CREATE INDEX idx_plugins_owner ON plugins(org_id, user_id, seq, id);
