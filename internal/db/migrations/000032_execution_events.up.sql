-- 000032_execution_events.up.sql
-- 执行日志底座：一次执行（agent/workflow）的元数据与 append-only 执行事件。
CREATE TABLE executions (
    id                  TEXT PRIMARY KEY,
    org_id              INTEGER NOT NULL,
    user_id             INTEGER NOT NULL,
    kind                TEXT NOT NULL,
    source              TEXT NOT NULL,
    status              TEXT NOT NULL,
    parent_execution_id TEXT NOT NULL DEFAULT '',
    session_id          TEXT NOT NULL DEFAULT '',
    run_id              TEXT NOT NULL DEFAULT '',
    trigger             TEXT NOT NULL DEFAULT '',
    input_json          TEXT NOT NULL DEFAULT '{}',
    output_json         TEXT NOT NULL DEFAULT '{}',
    error               TEXT NOT NULL DEFAULT '',
    event_format        INTEGER NOT NULL DEFAULT 1,
    started_at          TEXT NOT NULL DEFAULT (datetime('now')),
    finished_at         TEXT NOT NULL DEFAULT '',
    updated_at          TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE INDEX idx_executions_owner ON executions(org_id, user_id, started_at DESC);
CREATE INDEX idx_executions_status ON executions(status);
CREATE INDEX idx_executions_run ON executions(run_id);
CREATE INDEX idx_executions_parent ON executions(parent_execution_id);

CREATE TABLE execution_events (
    execution_id TEXT NOT NULL,
    seq          INTEGER NOT NULL,
    ts           TEXT NOT NULL DEFAULT (datetime('now')),
    kind         TEXT NOT NULL,
    actor        TEXT NOT NULL DEFAULT '',
    payload_json TEXT NOT NULL DEFAULT '{}',
    ignorable    INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (execution_id, seq),
    FOREIGN KEY (execution_id) REFERENCES executions(id) ON DELETE CASCADE
);

CREATE INDEX idx_execution_events_kind ON execution_events(execution_id, kind);
