-- 000033_workspace_artifacts.up.sql
-- Workspace/Artifact 元数据底座：工作区元数据与文件产物索引（磁盘文件布局不变）。
CREATE TABLE workspaces (
    id         TEXT PRIMARY KEY,
    org_id     INTEGER NOT NULL,
    user_id    INTEGER NOT NULL,
    name       TEXT NOT NULL,
    root_path  TEXT NOT NULL DEFAULT '',
    is_default INTEGER NOT NULL DEFAULT 0,
    template   TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at TEXT NOT NULL DEFAULT (datetime('now')),
    UNIQUE (org_id, user_id, name),
    UNIQUE (org_id, user_id, root_path)
);

CREATE UNIQUE INDEX idx_workspaces_default ON workspaces(org_id, user_id) WHERE is_default = 1;

CREATE TABLE artifacts (
    id           TEXT PRIMARY KEY,
    org_id       INTEGER NOT NULL,
    user_id      INTEGER NOT NULL,
    workspace_id TEXT NOT NULL,
    path         TEXT NOT NULL,
    kind         TEXT NOT NULL DEFAULT 'file',
    size_bytes   INTEGER NOT NULL DEFAULT 0,
    sha256       TEXT NOT NULL DEFAULT '',
    version      INTEGER NOT NULL DEFAULT 1,
    produced_by  TEXT NOT NULL DEFAULT '',
    execution_id TEXT NOT NULL DEFAULT '',
    step_id      TEXT NOT NULL DEFAULT '',
    created_at   TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at   TEXT NOT NULL DEFAULT (datetime('now')),
    UNIQUE (workspace_id, path),
    FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE
);

CREATE INDEX idx_artifacts_owner_path ON artifacts(org_id, user_id, path);
CREATE INDEX idx_artifacts_execution ON artifacts(execution_id);
