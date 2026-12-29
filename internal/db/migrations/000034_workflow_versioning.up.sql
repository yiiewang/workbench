CREATE TABLE workflow_definitions (
    id                 TEXT PRIMARY KEY,
    org_id             INTEGER NOT NULL,
    user_id            INTEGER NOT NULL,
    name               TEXT NOT NULL,
    description        TEXT NOT NULL DEFAULT '',
    current_version_id TEXT NOT NULL DEFAULT '',
    status             TEXT NOT NULL DEFAULT 'draft',
    created_by         INTEGER NOT NULL DEFAULT 0,
    created_at         TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at         TEXT NOT NULL DEFAULT (datetime('now')),
    UNIQUE (org_id, user_id, name)
);

CREATE INDEX idx_workflow_defs_owner ON workflow_definitions(org_id, user_id, updated_at DESC);

CREATE TABLE workflow_versions (
    id              TEXT PRIMARY KEY,
    definition_id   TEXT NOT NULL,
    version         INTEGER NOT NULL,
    definition_json TEXT NOT NULL,
    checksum        TEXT NOT NULL,
    status          TEXT NOT NULL DEFAULT 'draft',
    validated_at    TEXT NOT NULL DEFAULT '',
    created_by      INTEGER NOT NULL DEFAULT 0,
    created_at      TEXT NOT NULL DEFAULT (datetime('now')),
    published_at    TEXT NOT NULL DEFAULT '',
    UNIQUE (definition_id, version),
    FOREIGN KEY (definition_id) REFERENCES workflow_definitions(id) ON DELETE CASCADE
);

CREATE INDEX idx_workflow_versions_def ON workflow_versions(definition_id, version DESC);
