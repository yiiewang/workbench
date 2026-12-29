package db

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"

	"github.com/yiiewang/workbench/internal/workflow"
)

// workflowStore 让 *sql.DB 与 *sql.Tx 共用查询。
type workflowQuerier interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

func verifyWorkflowChecksum(definitionJSON, checksum string) error {
	if checksumOf(definitionJSON) != checksum {
		return workflow.ErrChecksumMismatch
	}
	return nil
}

func checksumOf(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func scanWorkflow(row interface{ Scan(...any) error }) (workflow.Workflow, error) {
	var w workflow.Workflow
	err := row.Scan(&w.ID, &w.OrgID, &w.UserID, &w.Name, &w.Description,
		&w.CurrentVersionID, &w.Status, &w.CreatedBy, &w.CreatedAt, &w.UpdatedAt)
	return w, err
}

func scanVersion(row interface{ Scan(...any) error }) (workflow.Version, error) {
	var v workflow.Version
	err := row.Scan(&v.ID, &v.DefinitionID, &v.Version, &v.DefinitionJSON, &v.Checksum,
		&v.Status, &v.ValidatedAt, &v.CreatedBy, &v.CreatedAt, &v.PublishedAt)
	return v, err
}

func insertDomainEvent(ctx context.Context, q workflowQuerier, e workflow.DomainEvent) error {
	_, err := q.ExecContext(ctx, `INSERT INTO domain_events
		(id, org_id, user_id, workflow_id, execution_id, type, subject_type, subject_id, payload_json, actor, causation_id, occurred_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, datetime('now'))`,
		e.ID, e.OrgID, e.UserID, e.WorkflowID, e.ExecutionID, e.Type,
		e.SubjectType, e.SubjectID, e.PayloadJSON, e.Actor, e.CausationID)
	return err
}

func (d *DB) CreateDraft(ctx context.Context, wf workflow.Workflow, first workflow.Version, evt workflow.DomainEvent) (workflow.Workflow, workflow.Version, error) {
	if err := verifyWorkflowChecksum(first.DefinitionJSON, first.Checksum); err != nil {
		return workflow.Workflow{}, workflow.Version{}, err
	}
	tx, err := d.conn.BeginTx(ctx, nil)
	if err != nil {
		return workflow.Workflow{}, workflow.Version{}, err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `INSERT INTO workflow_definitions
		(id, org_id, user_id, name, description, current_version_id, status, created_by, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, datetime('now'), datetime('now'))`,
		wf.ID, wf.OrgID, wf.UserID, wf.Name, wf.Description, first.ID, "draft", wf.CreatedBy)
	if err != nil {
		return workflow.Workflow{}, workflow.Version{}, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO workflow_versions
		(id, definition_id, version, definition_json, checksum, status, created_by, created_at)
		VALUES (?, ?, ?, ?, ?, 'draft', ?, datetime('now'))`,
		first.ID, wf.ID, first.Version, first.DefinitionJSON, first.Checksum, first.CreatedBy)
	if err != nil {
		return workflow.Workflow{}, workflow.Version{}, err
	}
	evt.WorkflowID = wf.ID
	if evt.ID == "" {
		evt.ID = mustWorkflowID()
	}
	if err := insertDomainEvent(ctx, tx, evt); err != nil {
		return workflow.Workflow{}, workflow.Version{}, err
	}
	if err := tx.Commit(); err != nil {
		return workflow.Workflow{}, workflow.Version{}, err
	}
	wf.Status, wf.CurrentVersionID = "draft", first.ID
	return wf, first, nil
}

func (d *DB) SaveDraft(ctx context.Context, orgID, userID int64, id, definitionJSON, checksum string, createdBy int64, evt workflow.DomainEvent) (workflow.Version, error) {
	if err := verifyWorkflowChecksum(definitionJSON, checksum); err != nil {
		return workflow.Version{}, err
	}
	tx, err := d.conn.BeginTx(ctx, nil)
	if err != nil {
		return workflow.Version{}, err
	}
	defer tx.Rollback()
	wf, err := scanWorkflow(tx.QueryRowContext(ctx,
		`SELECT id, org_id, user_id, name, description, current_version_id, status, created_by, created_at, updated_at
		 FROM workflow_definitions WHERE id = ? AND org_id = ? AND user_id = ?`, id, orgID, userID))
	if err == sql.ErrNoRows {
		return workflow.Version{}, workflow.ErrNotFound
	}
	if err != nil {
		return workflow.Version{}, err
	}
	if wf.Status != "draft" && wf.Status != "published" {
		return workflow.Version{}, workflow.ErrInvalidTransition
	}
	var maxVer int64
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(version), 0) FROM workflow_versions WHERE definition_id = ?`, id).Scan(&maxVer); err != nil {
		return workflow.Version{}, err
	}
	versionID := evt.SubjectID
	if versionID == "" {
		versionID = mustWorkflowID()
	}
	v := workflow.Version{
		ID: versionID, DefinitionID: id, Version: maxVer + 1,
		DefinitionJSON: definitionJSON, Checksum: checksum, Status: "draft", CreatedBy: createdBy,
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO workflow_versions
		(id, definition_id, version, definition_json, checksum, status, created_by, created_at)
		VALUES (?, ?, ?, ?, ?, 'draft', ?, datetime('now'))`,
		v.ID, id, v.Version, v.DefinitionJSON, v.Checksum, createdBy)
	if err != nil {
		return workflow.Version{}, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE workflow_definitions
		SET current_version_id = ?, status = 'draft', updated_at = datetime('now') WHERE id = ?`, v.ID, id); err != nil {
		return workflow.Version{}, err
	}
	evt.ID, evt.WorkflowID, evt.SubjectID = orID(evt.ID), id, v.ID
	if err := insertDomainEvent(ctx, tx, evt); err != nil {
		return workflow.Version{}, err
	}
	if err := tx.Commit(); err != nil {
		return workflow.Version{}, err
	}
	return v, nil
}

func (d *DB) MarkValidated(ctx context.Context, orgID, userID int64, id, versionID string, evt workflow.DomainEvent) (workflow.Version, error) {
	tx, err := d.conn.BeginTx(ctx, nil)
	if err != nil {
		return workflow.Version{}, err
	}
	defer tx.Rollback()
	v, err := scanVersion(tx.QueryRowContext(ctx, `SELECT v.id, v.definition_id, v.version, v.definition_json, v.checksum,
		v.status, v.validated_at, v.created_by, v.created_at, v.published_at
		FROM workflow_versions v JOIN workflow_definitions d ON d.id = v.definition_id
		WHERE v.id = ? AND v.definition_id = ? AND d.org_id = ? AND d.user_id = ?`, versionID, id, orgID, userID))
	if err == sql.ErrNoRows {
		return workflow.Version{}, workflow.ErrVersionNotFound
	}
	if err != nil {
		return workflow.Version{}, err
	}
	if v.Status != "draft" {
		if v.Status == "published" || v.Status == "superseded" {
			return workflow.Version{}, workflow.ErrVersionImmutable
		}
		return workflow.Version{}, workflow.ErrInvalidTransition
	}
	if _, err := tx.ExecContext(ctx, `UPDATE workflow_versions
		SET status = 'validated', validated_at = datetime('now') WHERE id = ? AND status = 'draft'`, v.ID); err != nil {
		return workflow.Version{}, err
	}
	evt.ID, evt.WorkflowID, evt.SubjectID = orID(evt.ID), id, v.ID
	if err := insertDomainEvent(ctx, tx, evt); err != nil {
		return workflow.Version{}, err
	}
	if err := tx.Commit(); err != nil {
		return workflow.Version{}, err
	}
	v.Status, v.ValidatedAt = "validated", "now"
	return v, nil
}

func (d *DB) RecordSimulation(ctx context.Context, evt workflow.DomainEvent) error {
	tx, err := d.conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if evt.WorkflowID == "" {
		return workflow.ErrNotFound
	}
	var count int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM workflow_definitions
		WHERE id = ? AND org_id = ? AND user_id = ?`, evt.WorkflowID, evt.OrgID, evt.UserID).Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		return workflow.ErrNotFound
	}
	evt.ID = orID(evt.ID)
	if err := insertDomainEvent(ctx, tx, evt); err != nil {
		return err
	}
	return tx.Commit()
}

func (d *DB) Publish(ctx context.Context, orgID, userID int64, id, versionID string, evt workflow.DomainEvent) (workflow.Workflow, workflow.Version, error) {
	tx, err := d.conn.BeginTx(ctx, nil)
	if err != nil {
		return workflow.Workflow{}, workflow.Version{}, err
	}
	defer tx.Rollback()
	wf, err := scanWorkflow(tx.QueryRowContext(ctx, `SELECT id, org_id, user_id, name, description, current_version_id, status, created_by, created_at, updated_at
		FROM workflow_definitions WHERE id = ? AND org_id = ? AND user_id = ?`, id, orgID, userID))
	if err == sql.ErrNoRows {
		return workflow.Workflow{}, workflow.Version{}, workflow.ErrNotFound
	}
	if err != nil {
		return workflow.Workflow{}, workflow.Version{}, err
	}
	v, err := scanVersion(tx.QueryRowContext(ctx, `SELECT id, definition_id, version, definition_json, checksum,
		status, validated_at, created_by, created_at, published_at
		FROM workflow_versions WHERE id = ? AND definition_id = ?`, versionID, id))
	if err == sql.ErrNoRows {
		return workflow.Workflow{}, workflow.Version{}, workflow.ErrVersionNotFound
	}
	if err != nil {
		return workflow.Workflow{}, workflow.Version{}, err
	}
	if v.Status != "validated" {
		return workflow.Workflow{}, workflow.Version{}, workflow.ErrInvalidTransition
	}
	if _, err := tx.ExecContext(ctx, `UPDATE workflow_versions SET status = 'superseded'
		WHERE definition_id = ? AND status = 'published'`, id); err != nil {
		return workflow.Workflow{}, workflow.Version{}, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE workflow_versions
		SET status = 'published', published_at = datetime('now') WHERE id = ?`, v.ID); err != nil {
		return workflow.Workflow{}, workflow.Version{}, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE workflow_definitions
		SET current_version_id = ?, status = 'published', updated_at = datetime('now') WHERE id = ?`, v.ID, id); err != nil {
		return workflow.Workflow{}, workflow.Version{}, err
	}
	evt.ID, evt.WorkflowID, evt.SubjectID = orID(evt.ID), id, v.ID
	if err := insertDomainEvent(ctx, tx, evt); err != nil {
		return workflow.Workflow{}, workflow.Version{}, err
	}
	if err := tx.Commit(); err != nil {
		return workflow.Workflow{}, workflow.Version{}, err
	}
	wf.CurrentVersionID, wf.Status, v.Status = v.ID, "published", "published"
	return wf, v, nil
}

func (d *DB) Rollback(ctx context.Context, orgID, userID int64, id, targetVersionID string, evt workflow.DomainEvent) (workflow.Workflow, workflow.Version, error) {
	tx, err := d.conn.BeginTx(ctx, nil)
	if err != nil {
		return workflow.Workflow{}, workflow.Version{}, err
	}
	defer tx.Rollback()
	wf, err := scanWorkflow(tx.QueryRowContext(ctx, `SELECT id, org_id, user_id, name, description, current_version_id, status, created_by, created_at, updated_at
		FROM workflow_definitions WHERE id = ? AND org_id = ? AND user_id = ?`, id, orgID, userID))
	if err == sql.ErrNoRows {
		return workflow.Workflow{}, workflow.Version{}, workflow.ErrNotFound
	}
	if err != nil {
		return workflow.Workflow{}, workflow.Version{}, err
	}
	v, err := scanVersion(tx.QueryRowContext(ctx, `SELECT id, definition_id, version, definition_json, checksum,
		status, validated_at, created_by, created_at, published_at
		FROM workflow_versions WHERE id = ? AND definition_id = ?`, targetVersionID, id))
	if err == sql.ErrNoRows {
		return workflow.Workflow{}, workflow.Version{}, workflow.ErrVersionNotFound
	}
	if err != nil {
		return workflow.Workflow{}, workflow.Version{}, err
	}
	if v.Status != "published" && v.Status != "superseded" {
		return workflow.Workflow{}, workflow.Version{}, workflow.ErrInvalidTransition
	}
	if err := verifyWorkflowChecksum(v.DefinitionJSON, v.Checksum); err != nil {
		return workflow.Workflow{}, workflow.Version{}, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE workflow_definitions
		SET current_version_id = ?, status = 'published', updated_at = datetime('now') WHERE id = ?`, v.ID, id); err != nil {
		return workflow.Workflow{}, workflow.Version{}, err
	}
	evt.ID, evt.WorkflowID, evt.SubjectID = orID(evt.ID), id, v.ID
	if err := insertDomainEvent(ctx, tx, evt); err != nil {
		return workflow.Workflow{}, workflow.Version{}, err
	}
	if err := tx.Commit(); err != nil {
		return workflow.Workflow{}, workflow.Version{}, err
	}
	wf.CurrentVersionID, wf.Status = v.ID, "published"
	return wf, v, nil
}

func (d *DB) GetWorkflow(ctx context.Context, orgID, userID int64, id string) (workflow.Workflow, error) {
	wf, err := scanWorkflow(d.conn.QueryRowContext(ctx, `SELECT id, org_id, user_id, name, description, current_version_id, status, created_by, created_at, updated_at
		FROM workflow_definitions WHERE id = ? AND org_id = ? AND user_id = ?`, id, orgID, userID))
	if err == sql.ErrNoRows {
		return workflow.Workflow{}, workflow.ErrNotFound
	}
	return wf, err
}

func (d *DB) ListWorkflows(ctx context.Context, orgID, userID int64, limit int) ([]workflow.Workflow, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := d.conn.QueryContext(ctx, `SELECT id, org_id, user_id, name, description, current_version_id, status, created_by, created_at, updated_at
		FROM workflow_definitions WHERE org_id = ? AND user_id = ? ORDER BY updated_at DESC, id DESC LIMIT ?`, orgID, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []workflow.Workflow{}
	for rows.Next() {
		wf, err := scanWorkflow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, wf)
	}
	return out, rows.Err()
}

func (d *DB) GetVersion(ctx context.Context, orgID, userID int64, versionID string) (workflow.Version, error) {
	v, err := scanVersion(d.conn.QueryRowContext(ctx, `SELECT v.id, v.definition_id, v.version, v.definition_json, v.checksum,
		v.status, v.validated_at, v.created_by, v.created_at, v.published_at
		FROM workflow_versions v JOIN workflow_definitions d ON d.id = v.definition_id
		WHERE v.id = ? AND d.org_id = ? AND d.user_id = ?`, versionID, orgID, userID))
	if err == sql.ErrNoRows {
		return workflow.Version{}, workflow.ErrVersionNotFound
	}
	if err != nil {
		return workflow.Version{}, err
	}
	if err := verifyWorkflowChecksum(v.DefinitionJSON, v.Checksum); err != nil {
		return workflow.Version{}, err
	}
	return v, nil
}

func (d *DB) ListVersions(ctx context.Context, orgID, userID int64, definitionID string) ([]workflow.Version, error) {
	rows, err := d.conn.QueryContext(ctx, `SELECT v.id, v.definition_id, v.version, v.definition_json, v.checksum,
		v.status, v.validated_at, v.created_by, v.created_at, v.published_at
		FROM workflow_versions v JOIN workflow_definitions d ON d.id = v.definition_id
		WHERE v.definition_id = ? AND d.org_id = ? AND d.user_id = ? ORDER BY v.version DESC`, definitionID, orgID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []workflow.Version{}
	for rows.Next() {
		v, err := scanVersion(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (d *DB) AppendDomainEvent(ctx context.Context, evt workflow.DomainEvent) error {
	tx, err := d.conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	evt.ID = orID(evt.ID)
	if err := insertDomainEvent(ctx, tx, evt); err != nil {
		return err
	}
	return tx.Commit()
}

func (d *DB) ListDomainEvents(ctx context.Context, orgID, userID int64, workflowID, typ string, limit int) ([]workflow.DomainEvent, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	q := `SELECT id, org_id, user_id, workflow_id, execution_id, type, subject_type, subject_id, payload_json, actor, causation_id, occurred_at
		FROM domain_events WHERE org_id = ? AND user_id = ?`
	args := []any{orgID, userID}
	if workflowID != "" {
		q += ` AND workflow_id = ?`
		args = append(args, workflowID)
	}
	if typ != "" {
		q += ` AND type = ?`
		args = append(args, typ)
	}
	q += ` ORDER BY occurred_at DESC, id DESC LIMIT ?`
	args = append(args, limit)
	rows, err := d.conn.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []workflow.DomainEvent{}
	for rows.Next() {
		var e workflow.DomainEvent
		if err := rows.Scan(&e.ID, &e.OrgID, &e.UserID, &e.WorkflowID, &e.ExecutionID,
			&e.Type, &e.SubjectType, &e.SubjectID, &e.PayloadJSON, &e.Actor, &e.CausationID, &e.OccurredAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func orID(id string) string {
	if id != "" {
		return id
	}
	return mustWorkflowID()
}

func mustWorkflowID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "wf-" + hex.EncodeToString(b[:])
	}
	return hex.EncodeToString(b[:])
}
