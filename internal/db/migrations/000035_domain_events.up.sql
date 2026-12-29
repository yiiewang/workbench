CREATE TABLE domain_events (
    id            TEXT PRIMARY KEY,
    org_id        INTEGER NOT NULL,
    user_id       INTEGER NOT NULL,
    workflow_id   TEXT NOT NULL DEFAULT '',
    execution_id  TEXT NOT NULL DEFAULT '',
    type          TEXT NOT NULL,
    subject_type  TEXT NOT NULL,
    subject_id    TEXT NOT NULL,
    payload_json  TEXT NOT NULL DEFAULT '{}',
    actor         TEXT NOT NULL DEFAULT '',
    causation_id  TEXT NOT NULL DEFAULT '',
    occurred_at   TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE INDEX idx_domain_events_owner_type ON domain_events(org_id, user_id, type, occurred_at DESC);
CREATE INDEX idx_domain_events_workflow ON domain_events(workflow_id, occurred_at DESC);
CREATE INDEX idx_domain_events_subject ON domain_events(subject_type, subject_id);
