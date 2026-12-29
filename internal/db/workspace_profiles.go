package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"

	"github.com/yiiewang/workbench/internal/profile"
	"github.com/yiiewang/workbench/internal/workflow"
)

func toWorkflowEvent(e profile.DomainEvent) workflow.DomainEvent {
	return workflow.DomainEvent{
		ID: e.ID, OrgID: e.OrgID, UserID: e.UserID,
		WorkflowID: e.WorkflowID, ExecutionID: e.ExecutionID,
		Type: e.Type, SubjectType: e.SubjectType, SubjectID: e.SubjectID,
		PayloadJSON: e.PayloadJSON, Actor: e.Actor, CausationID: e.CausationID, OccurredAt: e.OccurredAt,
	}
}

func scanProfile(row interface{ Scan(...any) error }) (profile.Profile, error) {
	var p profile.Profile
	var tools, mcps, allow string
	var activeInt int
	err := row.Scan(&p.ID, &p.OrgID, &p.UserID, &p.Name, &p.Description,
		&p.DefaultGateway, &tools, &mcps, &allow, &activeInt, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return profile.Profile{}, err
	}
	if err := json.Unmarshal([]byte(tools), &p.ToolNames); err != nil {
		return profile.Profile{}, profile.ErrInvalidProfile
	}
	if err := json.Unmarshal([]byte(mcps), &p.MCPServers); err != nil {
		return profile.Profile{}, profile.ErrInvalidProfile
	}
	if err := json.Unmarshal([]byte(allow), &p.AllowWrite); err != nil {
		return profile.Profile{}, profile.ErrInvalidProfile
	}
	p.Active = activeInt == 1
	return p, nil
}

func profileValues(p profile.Profile) (string, string, string, error) {
	tools, err := json.Marshal(nonNilStrings(p.ToolNames))
	if err != nil {
		return "", "", "", err
	}
	mcps, err := json.Marshal(nonNilStrings(p.MCPServers))
	if err != nil {
		return "", "", "", err
	}
	allow, err := json.Marshal(nonNilStrings(p.AllowWrite))
	if err != nil {
		return "", "", "", err
	}
	return string(tools), string(mcps), string(allow), nil
}

func nonNilStrings(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}

func mapProfileErr(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return profile.ErrNotFound
	}
	if err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed: workspace_profiles.org_id, workspace_profiles.user_id, workspace_profiles.name") {
		return profile.ErrNameExists
	}
	return err
}

func (d *DB) Create(ctx context.Context, p profile.Profile, evt profile.DomainEvent) (profile.Profile, error) {
	tools, mcps, allow, err := profileValues(p)
	if err != nil {
		return profile.Profile{}, err
	}
	tx, err := d.conn.BeginTx(ctx, nil)
	if err != nil {
		return profile.Profile{}, err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `INSERT INTO workspace_profiles
		(id, org_id, user_id, name, description, default_gateway, tool_names_json, mcp_servers_json, allow_write_json, active, created_by, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, datetime('now'), datetime('now'))`,
		p.ID, p.OrgID, p.UserID, p.Name, p.Description, p.DefaultGateway,
		tools, mcps, allow, boolInt(p.Active), p.CreatedBy)
	if err != nil {
		return profile.Profile{}, mapProfileErr(err)
	}
	evt.ID, evt.SubjectID, evt.WorkflowID = orID(evt.ID), p.ID, p.ID
	if err := insertDomainEvent(ctx, tx, toWorkflowEvent(evt)); err != nil {
		return profile.Profile{}, err
	}
	if err := tx.Commit(); err != nil {
		return profile.Profile{}, err
	}
	return p, nil
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func (d *DB) Update(ctx context.Context, orgID, userID int64, id string, p profile.Profile, evt profile.DomainEvent) (profile.Profile, error) {
	tools, mcps, allow, err := profileValues(p)
	if err != nil {
		return profile.Profile{}, err
	}
	tx, err := d.conn.BeginTx(ctx, nil)
	if err != nil {
		return profile.Profile{}, err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `UPDATE workspace_profiles SET
		name=?, description=?, default_gateway=?, tool_names_json=?, mcp_servers_json=?, allow_write_json=?, updated_at=datetime('now')
		WHERE id=? AND org_id=? AND user_id=?`,
		p.Name, p.Description, p.DefaultGateway, tools, mcps, allow, id, orgID, userID)
	if err != nil {
		return profile.Profile{}, mapProfileErr(err)
	}
	out, err := scanProfile(tx.QueryRowContext(ctx, profileSelectSQL+` WHERE id=? AND org_id=? AND user_id=?`, id, orgID, userID))
	if err != nil {
		return profile.Profile{}, mapProfileErr(err)
	}
	evt.ID, evt.SubjectID, evt.WorkflowID = orID(evt.ID), id, id
	if err := insertDomainEvent(ctx, tx, toWorkflowEvent(evt)); err != nil {
		return profile.Profile{}, err
	}
	if err := tx.Commit(); err != nil {
		return profile.Profile{}, err
	}
	return out, nil
}

const profileSelectSQL = `SELECT id, org_id, user_id, name, description, default_gateway,
	tool_names_json, mcp_servers_json, allow_write_json, active, created_by, created_at, updated_at
	FROM workspace_profiles`

func (d *DB) Activate(ctx context.Context, orgID, userID int64, id string, evt profile.DomainEvent) (profile.Profile, error) {
	tx, err := d.conn.BeginTx(ctx, nil)
	if err != nil {
		return profile.Profile{}, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `UPDATE workspace_profiles SET active=0, updated_at=datetime('now')
		WHERE org_id=? AND user_id=? AND active=1`, orgID, userID); err != nil {
		return profile.Profile{}, err
	}
	res, err := tx.ExecContext(ctx, `UPDATE workspace_profiles SET active=1, updated_at=datetime('now')
		WHERE id=? AND org_id=? AND user_id=?`, id, orgID, userID)
	if err != nil {
		return profile.Profile{}, mapProfileErr(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return profile.Profile{}, profile.ErrNotFound
	}
	out, err := scanProfile(tx.QueryRowContext(ctx, profileSelectSQL+` WHERE id=? AND org_id=? AND user_id=?`, id, orgID, userID))
	if err != nil {
		return profile.Profile{}, mapProfileErr(err)
	}
	evt.ID, evt.SubjectID, evt.WorkflowID = orID(evt.ID), id, id
	if err := insertDomainEvent(ctx, tx, toWorkflowEvent(evt)); err != nil {
		return profile.Profile{}, err
	}
	if err := tx.Commit(); err != nil {
		return profile.Profile{}, err
	}
	return out, nil
}

func (d *DB) Get(ctx context.Context, orgID, userID int64, id string) (profile.Profile, error) {
	p, err := scanProfile(d.conn.QueryRowContext(ctx, profileSelectSQL+` WHERE id=? AND org_id=? AND user_id=?`, id, orgID, userID))
	return p, mapProfileErr(err)
}

func (d *DB) Active(ctx context.Context, orgID, userID int64) (profile.Profile, error) {
	p, err := scanProfile(d.conn.QueryRowContext(ctx, profileSelectSQL+` WHERE org_id=? AND user_id=? AND active=1`, orgID, userID))
	return p, mapProfileErr(err)
}

func (d *DB) List(ctx context.Context, orgID, userID int64, limit int) ([]profile.Profile, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := d.conn.QueryContext(ctx, profileSelectSQL+` WHERE org_id=? AND user_id=? ORDER BY updated_at DESC, id DESC LIMIT ?`, orgID, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []profile.Profile{}
	for rows.Next() {
		p, err := scanProfile(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

var _ profile.Store = (*DB)(nil)
