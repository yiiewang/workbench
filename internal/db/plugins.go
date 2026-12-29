package db

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/yiiewang/workbench/internal/plugin"
	"github.com/yiiewang/workbench/internal/workflow"
)

const pluginSelectSQL = `SELECT id, org_id, user_id, name, kind, manifest_json, checksum,
	permissions_json, status, seq, last_error, created_by, created_at, updated_at FROM plugins`

func scanPlugin(row interface{ Scan(...any) error }) (plugin.Plugin, error) {
	var p plugin.Plugin
	err := row.Scan(&p.ID, &p.OrgID, &p.UserID, &p.Name, &p.Kind, &p.ManifestJSON, &p.Checksum,
		&p.PermissionsJSON, &p.Status, &p.Seq, &p.LastError, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt)
	return p, err
}

func toWorkflowPluginEvent(e plugin.DomainEvent) workflow.DomainEvent {
	return workflow.DomainEvent{
		ID: e.ID, OrgID: e.OrgID, UserID: e.UserID, WorkflowID: e.WorkflowID,
		ExecutionID: e.ExecutionID, Type: e.Type, SubjectType: e.SubjectType,
		SubjectID: e.SubjectID, PayloadJSON: e.PayloadJSON, Actor: e.Actor,
		CausationID: e.CausationID, OccurredAt: e.OccurredAt,
	}
}

func mapPluginErr(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return plugin.ErrNotFound
	}
	if err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed: plugins.org_id, plugins.user_id, plugins.name") {
		return plugin.ErrNameExists
	}
	return err
}

func (d *DB) PluginRegister(ctx context.Context, p plugin.Plugin, evt plugin.DomainEvent) (plugin.Plugin, error) {
	if err := plugin.VerifyChecksum(p); err != nil {
		return plugin.Plugin{}, err
	}
	tx, err := d.conn.BeginTx(ctx, nil)
	if err != nil {
		return plugin.Plugin{}, err
	}
	defer tx.Rollback()
	var maxSeq int64
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(seq), 0) FROM plugins WHERE org_id=? AND user_id=?`, p.OrgID, p.UserID).Scan(&maxSeq); err != nil {
		return plugin.Plugin{}, err
	}
	p.Seq = maxSeq + 1
	_, err = tx.ExecContext(ctx, `INSERT INTO plugins
		(id, org_id, user_id, name, kind, manifest_json, checksum, permissions_json, status, seq, last_error, created_by, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, datetime('now'), datetime('now'))`,
		p.ID, p.OrgID, p.UserID, p.Name, p.Kind, p.ManifestJSON, p.Checksum,
		p.PermissionsJSON, p.Status, p.Seq, p.LastError, p.CreatedBy)
	if err != nil {
		return plugin.Plugin{}, mapPluginErr(err)
	}
	evt.ID, evt.SubjectID = orID(evt.ID), p.ID
	if err := insertDomainEvent(ctx, tx, toWorkflowPluginEvent(evt)); err != nil {
		return plugin.Plugin{}, err
	}
	if err := tx.Commit(); err != nil {
		return plugin.Plugin{}, err
	}
	return p, nil
}

func (d *DB) PluginSetStatus(ctx context.Context, orgID, userID int64, id, status, lastError string, evt plugin.DomainEvent) (plugin.Plugin, error) {
	tx, err := d.conn.BeginTx(ctx, nil)
	if err != nil {
		return plugin.Plugin{}, err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `UPDATE plugins SET status=?, last_error=?, updated_at=datetime('now')
		WHERE id=? AND org_id=? AND user_id=?`, status, lastError, id, orgID, userID)
	if err != nil {
		return plugin.Plugin{}, mapPluginErr(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return plugin.Plugin{}, plugin.ErrNotFound
	}
	p, err := scanPlugin(tx.QueryRowContext(ctx, pluginSelectSQL+` WHERE id=? AND org_id=? AND user_id=?`, id, orgID, userID))
	if err != nil {
		return plugin.Plugin{}, mapPluginErr(err)
	}
	evt.ID, evt.SubjectID = orID(evt.ID), id
	if err := insertDomainEvent(ctx, tx, toWorkflowPluginEvent(evt)); err != nil {
		return plugin.Plugin{}, err
	}
	if err := tx.Commit(); err != nil {
		return plugin.Plugin{}, err
	}
	return p, nil
}

func (d *DB) PluginGet(ctx context.Context, orgID, userID int64, id string) (plugin.Plugin, error) {
	p, err := scanPlugin(d.conn.QueryRowContext(ctx, pluginSelectSQL+` WHERE id=? AND org_id=? AND user_id=?`, id, orgID, userID))
	return p, mapPluginErr(err)
}

func (d *DB) PluginList(ctx context.Context, orgID, userID int64, limit int) ([]plugin.Plugin, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	return d.queryPlugins(ctx, pluginSelectSQL+` WHERE org_id=? AND user_id=? ORDER BY seq ASC, id ASC LIMIT ?`, orgID, userID, limit)
}

func (d *DB) PluginListByStatus(ctx context.Context, orgID, userID int64, status string) ([]plugin.Plugin, error) {
	return d.queryPlugins(ctx, pluginSelectSQL+` WHERE org_id=? AND user_id=? AND status=? ORDER BY seq ASC, id ASC`, orgID, userID, status)
}

func (d *DB) queryPlugins(ctx context.Context, query string, args ...any) ([]plugin.Plugin, error) {
	rows, err := d.conn.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []plugin.Plugin{}
	for rows.Next() {
		p, err := scanPlugin(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (d *DB) PluginUnload(ctx context.Context, orgID, userID int64, id string, evt plugin.DomainEvent) error {
	tx, err := d.conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `DELETE FROM plugins WHERE id=? AND org_id=? AND user_id=?`, id, orgID, userID)
	if err != nil {
		return mapPluginErr(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return plugin.ErrNotFound
	}
	evt.ID, evt.SubjectID = orID(evt.ID), id
	if err := insertDomainEvent(ctx, tx, toWorkflowPluginEvent(evt)); err != nil {
		return err
	}
	return tx.Commit()
}

// dbPluginStore 让 *DB 无需占用通用 Get/List 方法名即可实现 plugin.Store。
type dbPluginStore struct{ d *DB }

func (s *dbPluginStore) Register(ctx context.Context, p plugin.Plugin, evt plugin.DomainEvent) (plugin.Plugin, error) {
	return s.d.PluginRegister(ctx, p, evt)
}
func (s *dbPluginStore) SetStatus(ctx context.Context, orgID, userID int64, id, status, lastError string, evt plugin.DomainEvent) (plugin.Plugin, error) {
	return s.d.PluginSetStatus(ctx, orgID, userID, id, status, lastError, evt)
}
func (s *dbPluginStore) Get(ctx context.Context, orgID, userID int64, id string) (plugin.Plugin, error) {
	return s.d.PluginGet(ctx, orgID, userID, id)
}
func (s *dbPluginStore) List(ctx context.Context, orgID, userID int64, limit int) ([]plugin.Plugin, error) {
	return s.d.PluginList(ctx, orgID, userID, limit)
}
func (s *dbPluginStore) ListByStatus(ctx context.Context, orgID, userID int64, status string) ([]plugin.Plugin, error) {
	return s.d.PluginListByStatus(ctx, orgID, userID, status)
}
func (s *dbPluginStore) Unload(ctx context.Context, orgID, userID int64, id string, evt plugin.DomainEvent) error {
	return s.d.PluginUnload(ctx, orgID, userID, id, evt)
}

func NewPluginStore(d *DB) plugin.Store { return &dbPluginStore{d: d} }

var _ plugin.Store = (*dbPluginStore)(nil)
