CREATE TABLE business_definitions (
    id                   TEXT PRIMARY KEY,
    org_id               INTEGER NOT NULL,
    user_id              INTEGER NOT NULL,
    name                 TEXT NOT NULL,
    description          TEXT NOT NULL DEFAULT '',
    current_version_id   TEXT NOT NULL DEFAULT '',
    published_version_id TEXT NOT NULL DEFAULT '',
    status               TEXT NOT NULL DEFAULT 'draft',
    created_by           INTEGER NOT NULL DEFAULT 0,
    created_at           TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at           TEXT NOT NULL DEFAULT (datetime('now')),
    UNIQUE (org_id, user_id, name)
);

CREATE INDEX idx_business_defs_owner ON business_definitions(org_id, user_id, updated_at DESC);

CREATE TABLE business_versions (
    id              TEXT PRIMARY KEY,
    definition_id   TEXT NOT NULL,
    version         INTEGER NOT NULL,
    definition_json TEXT NOT NULL,
    checksum        TEXT NOT NULL,
    status          TEXT NOT NULL DEFAULT 'draft',
    created_by      INTEGER NOT NULL DEFAULT 0,
    created_at      TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at      TEXT NOT NULL DEFAULT (datetime('now')),
    published_at    TEXT NOT NULL DEFAULT '',
    UNIQUE (definition_id, version),
    FOREIGN KEY (definition_id) REFERENCES business_definitions(id) ON DELETE CASCADE
);

CREATE INDEX idx_business_versions_def ON business_versions(definition_id, version DESC);

CREATE TABLE business_records (
    id                    TEXT PRIMARY KEY,
    org_id                INTEGER NOT NULL,
    user_id               INTEGER NOT NULL,
    definition_id         TEXT NOT NULL,
    definition_version_id TEXT NOT NULL DEFAULT '',
    entity_key            TEXT NOT NULL,
    state                 TEXT NOT NULL,
    data_json             TEXT NOT NULL,
    version               INTEGER NOT NULL DEFAULT 1,
    created_at            TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at            TEXT NOT NULL DEFAULT (datetime('now')),
    UNIQUE (org_id, user_id, definition_id, entity_key),
    FOREIGN KEY (definition_id) REFERENCES business_definitions(id) ON DELETE CASCADE
);

CREATE INDEX idx_business_records_owner ON business_records(org_id, user_id, definition_id, updated_at DESC);

CREATE TABLE business_events (
    id            TEXT PRIMARY KEY,
    org_id        INTEGER NOT NULL,
    user_id       INTEGER NOT NULL,
    definition_id TEXT NOT NULL,
    record_id     TEXT NOT NULL DEFAULT '',
    type          TEXT NOT NULL,
    from_state    TEXT NOT NULL DEFAULT '',
    to_state      TEXT NOT NULL DEFAULT '',
    payload_json  TEXT NOT NULL DEFAULT '{}',
    actor         TEXT NOT NULL DEFAULT '',
    causation_id  TEXT NOT NULL DEFAULT '',
    occurred_at   TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE INDEX idx_business_events_owner ON business_events(org_id, user_id, definition_id, occurred_at DESC);
CREATE INDEX idx_business_events_record ON business_events(record_id, occurred_at DESC);
