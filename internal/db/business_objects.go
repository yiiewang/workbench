package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"

	"github.com/yiiewang/workbench/internal/business"
	"github.com/yiiewang/workbench/internal/workflow"
)

const businessDefSelect = `SELECT id, org_id, user_id, name, description, current_version_id, published_version_id,
	status, created_by, created_at, updated_at FROM business_definitions`
const businessVerSelect = `SELECT v.id, v.definition_id, v.version, v.definition_json, v.checksum, v.status,
	v.created_by, v.created_at, v.updated_at, v.published_at`
const businessRecSelect = `SELECT id, org_id, user_id, definition_id, definition_version_id, entity_key, state,
	data_json, version, created_at, updated_at FROM business_records`

type dbBusinessStore struct{ d *DB }

func NewBusinessStore(d *DB) business.Store { return &dbBusinessStore{d: d} }

func toBusinessDomainEvent(e business.DomainEvent) workflow.DomainEvent {
	return workflow.DomainEvent{
		ID: e.ID, OrgID: e.OrgID, UserID: e.UserID, WorkflowID: e.WorkflowID,
		ExecutionID: e.ExecutionID, Type: e.Type, SubjectType: e.SubjectType,
		SubjectID: e.SubjectID, PayloadJSON: e.PayloadJSON, Actor: e.Actor,
		CausationID: e.CausationID, OccurredAt: e.OccurredAt,
	}
}

func verifyBusinessChecksum(defJSON, checksum string) error {
	if business.ChecksumOf([]byte(defJSON)) != checksum {
		return business.ErrChecksumMismatch
	}
	return nil
}

func mapBusinessErr(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return business.ErrNotFound
	}
	if err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed") {
		return business.ErrVersionConflict
	}
	return err
}

func scanBusinessDef(row interface{ Scan(...any) error }) (business.BusinessDefinition, error) {
	var d business.BusinessDefinition
	err := row.Scan(&d.ID, &d.OrgID, &d.UserID, &d.Name, &d.Description,
		&d.CurrentVersionID, &d.PublishedVersionID, &d.Status, &d.CreatedBy, &d.CreatedAt, &d.UpdatedAt)
	return d, err
}

func scanBusinessVer(row interface{ Scan(...any) error }) (business.BusinessVersion, error) {
	var v business.BusinessVersion
	err := row.Scan(&v.ID, &v.DefinitionID, &v.Version, &v.DefinitionJSON, &v.Checksum,
		&v.Status, &v.CreatedBy, &v.CreatedAt, &v.UpdatedAt, &v.PublishedAt)
	return v, err
}

func scanBusinessRec(row interface{ Scan(...any) error }) (business.Record, error) {
	var r business.Record
	err := row.Scan(&r.ID, &r.OrgID, &r.UserID, &r.DefinitionID, &r.DefinitionVersionID,
		&r.EntityKey, &r.State, &r.DataJSON, &r.Version, &r.CreatedAt, &r.UpdatedAt)
	return r, err
}

func insertBusinessRecordEvent(ctx context.Context, q workflowQuerier, e business.RecordEvent) error {
	_, err := q.ExecContext(ctx, `INSERT INTO business_events
		(id, org_id, user_id, definition_id, record_id, type, from_state, to_state, payload_json, actor, causation_id, occurred_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, datetime('now'))`,
		e.ID, e.OrgID, e.UserID, e.DefinitionID, e.RecordID, e.Type,
		e.FromState, e.ToState, e.PayloadJSON, e.Actor, e.CausationID)
	return err
}

func (s *dbBusinessStore) CreateDraft(ctx context.Context, orgID, userID int64, def business.BusinessDefinition, ver business.BusinessVersion, evt business.DomainEvent) (business.BusinessDefinition, business.BusinessVersion, error) {
	if err := verifyBusinessChecksum(ver.DefinitionJSON, ver.Checksum); err != nil {
		return business.BusinessDefinition{}, business.BusinessVersion{}, err
	}
	tx, err := s.d.conn.BeginTx(ctx, nil)
	if err != nil {
		return business.BusinessDefinition{}, business.BusinessVersion{}, err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `INSERT INTO business_definitions
		(id, org_id, user_id, name, description, current_version_id, published_version_id, status, created_by, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, '', 'draft', ?, datetime('now'), datetime('now'))`,
		def.ID, orgID, userID, def.Name, def.Description, ver.ID, def.CreatedBy)
	if err != nil {
		return business.BusinessDefinition{}, business.BusinessVersion{}, mapBusinessErr(err)
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO business_versions
		(id, definition_id, version, definition_json, checksum, status, created_by, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, 'draft', ?, datetime('now'), datetime('now'))`,
		ver.ID, def.ID, ver.Version, ver.DefinitionJSON, ver.Checksum, ver.CreatedBy)
	if err != nil {
		return business.BusinessDefinition{}, business.BusinessVersion{}, err
	}
	evt.ID, evt.SubjectID = orID(evt.ID), def.ID
	if err := insertDomainEvent(ctx, tx, toBusinessDomainEvent(evt)); err != nil {
		return business.BusinessDefinition{}, business.BusinessVersion{}, err
	}
	if err := tx.Commit(); err != nil {
		return business.BusinessDefinition{}, business.BusinessVersion{}, err
	}
	def.Status, def.CurrentVersionID, def.PublishedVersionID = "draft", ver.ID, ""
	return def, ver, nil
}

func (s *dbBusinessStore) InsertVersion(ctx context.Context, orgID, userID int64, defID string, ver business.BusinessVersion, evt business.DomainEvent) (business.BusinessVersion, error) {
	if err := verifyBusinessChecksum(ver.DefinitionJSON, ver.Checksum); err != nil {
		return business.BusinessVersion{}, err
	}
	tx, err := s.d.conn.BeginTx(ctx, nil)
	if err != nil {
		return business.BusinessVersion{}, err
	}
	defer tx.Rollback()
	def, err := scanBusinessDef(tx.QueryRowContext(ctx, businessDefSelect+` WHERE id=? AND org_id=? AND user_id=?`, defID, orgID, userID))
	if err != nil {
		return business.BusinessVersion{}, mapBusinessErr(err)
	}
	if def.Status != "draft" && def.Status != "published" {
		return business.BusinessVersion{}, business.ErrInvalidDefinition
	}
	var maxVer int64
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(version), 0) FROM business_versions WHERE definition_id=?`, defID).Scan(&maxVer); err != nil {
		return business.BusinessVersion{}, err
	}
	ver.Version, ver.DefinitionID, ver.Status = maxVer+1, defID, "draft"
	_, err = tx.ExecContext(ctx, `INSERT INTO business_versions
		(id, definition_id, version, definition_json, checksum, status, created_by, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, 'draft', ?, datetime('now'), datetime('now'))`,
		ver.ID, defID, ver.Version, ver.DefinitionJSON, ver.Checksum, ver.CreatedBy)
	if err != nil {
		return business.BusinessVersion{}, mapBusinessErr(err)
	}
	// 只更新工作指针，不动 published_version_id / status。
	if _, err := tx.ExecContext(ctx, `UPDATE business_definitions SET current_version_id=?, updated_at=datetime('now') WHERE id=?`, ver.ID, defID); err != nil {
		return business.BusinessVersion{}, err
	}
	evt.ID, evt.SubjectID = orID(evt.ID), ver.ID
	if err := insertDomainEvent(ctx, tx, toBusinessDomainEvent(evt)); err != nil {
		return business.BusinessVersion{}, err
	}
	if err := tx.Commit(); err != nil {
		return business.BusinessVersion{}, err
	}
	return ver, nil
}

func (s *dbBusinessStore) MarkValidated(ctx context.Context, orgID, userID int64, defID, versionID string, evt business.DomainEvent) (business.BusinessVersion, error) {
	tx, err := s.d.conn.BeginTx(ctx, nil)
	if err != nil {
		return business.BusinessVersion{}, err
	}
	defer tx.Rollback()
	v, err := s.getVersionTx(ctx, tx, orgID, userID, defID, versionID)
	if err != nil {
		return business.BusinessVersion{}, err
	}
	if v.Status != "draft" {
		if v.Status == "published" || v.Status == "superseded" {
			return business.BusinessVersion{}, business.ErrVersionImmutable
		}
		return business.BusinessVersion{}, business.ErrInvalidDefinition
	}
	if _, err := tx.ExecContext(ctx, `UPDATE business_versions SET status='validated', updated_at=datetime('now') WHERE id=?`, v.ID); err != nil {
		return business.BusinessVersion{}, err
	}
	evt.ID, evt.SubjectID = orID(evt.ID), v.ID
	if err := insertDomainEvent(ctx, tx, toBusinessDomainEvent(evt)); err != nil {
		return business.BusinessVersion{}, err
	}
	if err := tx.Commit(); err != nil {
		return business.BusinessVersion{}, err
	}
	v.Status = "validated"
	return v, nil
}

func (s *dbBusinessStore) Publish(ctx context.Context, orgID, userID int64, defID, versionID string, evt business.DomainEvent) (business.BusinessDefinition, business.BusinessVersion, error) {
	tx, err := s.d.conn.BeginTx(ctx, nil)
	if err != nil {
		return business.BusinessDefinition{}, business.BusinessVersion{}, err
	}
	defer tx.Rollback()
	def, err := scanBusinessDef(tx.QueryRowContext(ctx, businessDefSelect+` WHERE id=? AND org_id=? AND user_id=?`, defID, orgID, userID))
	if err != nil {
		return business.BusinessDefinition{}, business.BusinessVersion{}, mapBusinessErr(err)
	}
	v, err := s.getVersionTx(ctx, tx, orgID, userID, defID, versionID)
	if err != nil {
		return business.BusinessDefinition{}, business.BusinessVersion{}, err
	}
	if v.Status != "validated" {
		return business.BusinessDefinition{}, business.BusinessVersion{}, business.ErrInvalidTransition
	}
	if _, err := tx.ExecContext(ctx, `UPDATE business_versions SET status='superseded', updated_at=datetime('now')
		WHERE definition_id=? AND status='published'`, defID); err != nil {
		return business.BusinessDefinition{}, business.BusinessVersion{}, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE business_versions SET status='published', published_at=datetime('now'), updated_at=datetime('now') WHERE id=?`, v.ID); err != nil {
		return business.BusinessDefinition{}, business.BusinessVersion{}, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE business_definitions
		SET current_version_id=?, published_version_id=?, status='published', updated_at=datetime('now') WHERE id=?`, v.ID, v.ID, defID); err != nil {
		return business.BusinessDefinition{}, business.BusinessVersion{}, err
	}
	evt.ID, evt.SubjectID = orID(evt.ID), v.ID
	if err := insertDomainEvent(ctx, tx, toBusinessDomainEvent(evt)); err != nil {
		return business.BusinessDefinition{}, business.BusinessVersion{}, err
	}
	if err := tx.Commit(); err != nil {
		return business.BusinessDefinition{}, business.BusinessVersion{}, err
	}
	def.CurrentVersionID, def.PublishedVersionID, def.Status = v.ID, v.ID, "published"
	v.Status = "published"
	return def, v, nil
}

func (s *dbBusinessStore) getVersionTx(ctx context.Context, q workflowQuerier, orgID, userID int64, defID, versionID string) (business.BusinessVersion, error) {
	v, err := scanBusinessVer(q.QueryRowContext(ctx, businessVerSelect+`
		FROM business_versions v JOIN business_definitions d ON d.id = v.definition_id
		WHERE v.id=? AND v.definition_id=? AND d.org_id=? AND d.user_id=?`, versionID, defID, orgID, userID))
	if errors.Is(err, sql.ErrNoRows) {
		return business.BusinessVersion{}, business.ErrNotFound
	}
	return v, err
}

func (s *dbBusinessStore) GetVersion(ctx context.Context, orgID, userID int64, versionID string) (business.BusinessVersion, error) {
	v, err := scanBusinessVer(s.d.conn.QueryRowContext(ctx, businessVerSelect+`
		FROM business_versions v JOIN business_definitions d ON d.id = v.definition_id
		WHERE v.id=? AND d.org_id=? AND d.user_id=?`, versionID, orgID, userID))
	if errors.Is(err, sql.ErrNoRows) {
		return business.BusinessVersion{}, business.ErrNotFound
	}
	if err == nil {
		err = verifyBusinessChecksum(v.DefinitionJSON, v.Checksum)
	}
	return v, err
}

func (s *dbBusinessStore) ListVersions(ctx context.Context, orgID, userID int64, defID string) ([]business.BusinessVersion, error) {
	rows, err := s.d.conn.QueryContext(ctx, businessVerSelect+`
		FROM business_versions v JOIN business_definitions d ON d.id = v.definition_id
		WHERE v.definition_id=? AND d.org_id=? AND d.user_id=? ORDER BY v.version DESC`, defID, orgID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []business.BusinessVersion{}
	for rows.Next() {
		v, err := scanBusinessVer(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (s *dbBusinessStore) GetDefinition(ctx context.Context, orgID, userID int64, defID string) (business.BusinessDefinition, error) {
	d, err := scanBusinessDef(s.d.conn.QueryRowContext(ctx, businessDefSelect+` WHERE id=? AND org_id=? AND user_id=?`, defID, orgID, userID))
	return d, mapBusinessErr(err)
}

func (s *dbBusinessStore) ListDefinitions(ctx context.Context, orgID, userID int64, limit int) ([]business.BusinessDefinition, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := s.d.conn.QueryContext(ctx, businessDefSelect+` WHERE org_id=? AND user_id=? ORDER BY updated_at DESC, id DESC LIMIT ?`, orgID, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []business.BusinessDefinition{}
	for rows.Next() {
		d, err := scanBusinessDef(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (s *dbBusinessStore) GetRecord(ctx context.Context, orgID, userID int64, id string) (business.Record, error) {
	r, err := scanBusinessRec(s.d.conn.QueryRowContext(ctx, businessRecSelect+` WHERE id=? AND org_id=? AND user_id=?`, id, orgID, userID))
	return r, mapBusinessErr(err)
}

func (s *dbBusinessStore) ListRecords(ctx context.Context, orgID, userID int64, defID string, limit int) ([]business.Record, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := s.d.conn.QueryContext(ctx, businessRecSelect+` WHERE org_id=? AND user_id=? AND definition_id=? ORDER BY updated_at DESC, id DESC LIMIT ?`, orgID, userID, defID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []business.Record{}
	for rows.Next() {
		r, err := scanBusinessRec(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *dbBusinessStore) ListRecordEvents(ctx context.Context, orgID, userID int64, recordID string, limit int) ([]business.RecordEvent, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := s.d.conn.QueryContext(ctx, `SELECT id, org_id, user_id, definition_id, record_id, type,
		from_state, to_state, payload_json, actor, causation_id, occurred_at FROM business_events
		WHERE org_id=? AND user_id=? AND record_id=? ORDER BY occurred_at DESC, id DESC LIMIT ?`, orgID, userID, recordID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []business.RecordEvent{}
	for rows.Next() {
		var e business.RecordEvent
		if err := rows.Scan(&e.ID, &e.OrgID, &e.UserID, &e.DefinitionID, &e.RecordID, &e.Type,
			&e.FromState, &e.ToState, &e.PayloadJSON, &e.Actor, &e.CausationID, &e.OccurredAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *dbBusinessStore) InsertRecord(ctx context.Context, orgID, userID int64, defID, versionID, entityKey, initialState, dataJSON string, evt business.RecordEvent) (business.Record, error) {
	tx, err := s.d.conn.BeginTx(ctx, nil)
	if err != nil {
		return business.Record{}, err
	}
	defer tx.Rollback()
	def, err := scanBusinessDef(tx.QueryRowContext(ctx, businessDefSelect+` WHERE id=? AND org_id=? AND user_id=?`, defID, orgID, userID))
	if err != nil {
		return business.Record{}, mapBusinessErr(err)
	}
	if def.PublishedVersionID != versionID || def.Status != "published" {
		return business.Record{}, business.ErrInvalidDefinition
	}
	v, err := s.getVersionTx(ctx, tx, orgID, userID, defID, versionID)
	if err != nil {
		return business.Record{}, err
	}
	if v.Status != "published" {
		return business.Record{}, business.ErrInvalidDefinition
	}
	if err := verifyBusinessChecksum(v.DefinitionJSON, v.Checksum); err != nil {
		return business.Record{}, err
	}
	var d business.Definition
	if err := json.Unmarshal([]byte(v.DefinitionJSON), &d); err != nil {
		return business.Record{}, business.ErrChecksumMismatch
	}
	if initialState != d.Lifecycle.Initial {
		return business.Record{}, business.ErrInvalidTransition
	}
	data, err := business.ParseRecordData([]byte(dataJSON))
	if err != nil {
		return business.Record{}, err
	}
	if err := business.ValidateRecord(d, data); err != nil {
		return business.Record{}, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO business_records
		(id, org_id, user_id, definition_id, definition_version_id, entity_key, state, data_json, version, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, 1, datetime('now'), datetime('now'))`,
		evt.RecordID, orgID, userID, defID, versionID, entityKey, initialState, dataJSON)
	if err != nil {
		return business.Record{}, mapBusinessErr(err)
	}
	evt.ID, evt.DefinitionID = orID(evt.ID), defID
	if err := insertBusinessRecordEvent(ctx, tx, evt); err != nil {
		return business.Record{}, err
	}
	if err := tx.Commit(); err != nil {
		return business.Record{}, err
	}
	return business.Record{
		ID: evt.RecordID, OrgID: orgID, UserID: userID, DefinitionID: defID,
		DefinitionVersionID: versionID, EntityKey: entityKey, State: initialState,
		DataJSON: dataJSON, Version: 1,
	}, nil
}

func (s *dbBusinessStore) UpdateRecord(ctx context.Context, orgID, userID int64, id string, expectedVersion int64, dataJSON, expectedState string, evt business.RecordEvent) (business.Record, error) {
	tx, err := s.d.conn.BeginTx(ctx, nil)
	if err != nil {
		return business.Record{}, err
	}
	defer tx.Rollback()
	cur, err := scanBusinessRec(tx.QueryRowContext(ctx, businessRecSelect+` WHERE id=? AND org_id=? AND user_id=?`, id, orgID, userID))
	if err != nil {
		return business.Record{}, mapBusinessErr(err)
	}
	if cur.Version != expectedVersion || cur.State != expectedState {
		return business.Record{}, business.ErrVersionConflict
	}
	def, err := scanBusinessDef(tx.QueryRowContext(ctx, businessDefSelect+` WHERE id=? AND org_id=? AND user_id=?`, cur.DefinitionID, orgID, userID))
	if err != nil {
		return business.Record{}, mapBusinessErr(err)
	}
	if def.PublishedVersionID == "" || def.Status != "published" {
		return business.Record{}, business.ErrInvalidDefinition
	}
	v, err := s.getVersionTx(ctx, tx, orgID, userID, cur.DefinitionID, def.PublishedVersionID)
	if err != nil {
		return business.Record{}, err
	}
	if err := verifyBusinessChecksum(v.DefinitionJSON, v.Checksum); err != nil {
		return business.Record{}, err
	}
	if err := verifyBusinessChecksum(v.DefinitionJSON, v.Checksum); err != nil {
		return business.Record{}, err
	}
	var bd business.Definition
	if err := json.Unmarshal([]byte(v.DefinitionJSON), &bd); err != nil {
		return business.Record{}, business.ErrChecksumMismatch
	}
	data, err := business.ParseRecordData([]byte(dataJSON))
	if err != nil {
		return business.Record{}, err
	}
	if err := business.ValidateRecord(bd, data); err != nil {
		return business.Record{}, err
	}
	res, err := tx.ExecContext(ctx, `UPDATE business_records SET data_json=?, version=version+1, updated_at=datetime('now')
		WHERE id=? AND org_id=? AND user_id=? AND version=? AND state=?`,
		dataJSON, id, orgID, userID, expectedVersion, expectedState)
	if err != nil {
		return business.Record{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return business.Record{}, business.ErrVersionConflict
	}
	evt.ID, evt.DefinitionID = orID(evt.ID), cur.DefinitionID
	if err := insertBusinessRecordEvent(ctx, tx, evt); err != nil {
		return business.Record{}, err
	}
	if err := tx.Commit(); err != nil {
		return business.Record{}, err
	}
	cur.DataJSON, cur.Version = dataJSON, expectedVersion+1
	return cur, nil
}

func (s *dbBusinessStore) ApplyTransition(ctx context.Context, orgID, userID int64, id string, expectedVersion int64, action, dataJSON string, evt business.RecordEvent) (business.Record, error) {
	tx, err := s.d.conn.BeginTx(ctx, nil)
	if err != nil {
		return business.Record{}, err
	}
	defer tx.Rollback()
	cur, err := scanBusinessRec(tx.QueryRowContext(ctx, businessRecSelect+` WHERE id=? AND org_id=? AND user_id=?`, id, orgID, userID))
	if err != nil {
		return business.Record{}, mapBusinessErr(err)
	}
	if cur.Version != expectedVersion {
		return business.Record{}, business.ErrVersionConflict
	}
	def, err := scanBusinessDef(tx.QueryRowContext(ctx, businessDefSelect+` WHERE id=? AND org_id=? AND user_id=?`, cur.DefinitionID, orgID, userID))
	if err != nil {
		return business.Record{}, mapBusinessErr(err)
	}
	if def.PublishedVersionID == "" || def.Status != "published" {
		return business.Record{}, business.ErrInvalidDefinition
	}
	v, err := s.getVersionTx(ctx, tx, orgID, userID, cur.DefinitionID, def.PublishedVersionID)
	if err != nil {
		return business.Record{}, err
	}
	if err := verifyBusinessChecksum(v.DefinitionJSON, v.Checksum); err != nil {
		return business.Record{}, err
	}
	var bd business.Definition
	if err := json.Unmarshal([]byte(v.DefinitionJSON), &bd); err != nil {
		return business.Record{}, business.ErrChecksumMismatch
	}
	data, err := business.ParseRecordData([]byte(dataJSON))
	if err != nil {
		return business.Record{}, err
	}
	if err := business.ValidateRecord(bd, data); err != nil {
		return business.Record{}, err
	}
	next, err := business.ResolveTransition(bd, cur.State, action, data)
	if err != nil {
		return business.Record{}, err
	}
	res, err := tx.ExecContext(ctx, `UPDATE business_records SET state=?, data_json=?, version=version+1, updated_at=datetime('now')
		WHERE id=? AND org_id=? AND user_id=? AND version=? AND state=?`,
		next, dataJSON, id, orgID, userID, expectedVersion, cur.State)
	if err != nil {
		return business.Record{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return business.Record{}, business.ErrVersionConflict
	}
	evt.ID, evt.DefinitionID, evt.FromState, evt.ToState = orID(evt.ID), cur.DefinitionID, cur.State, next
	if err := insertBusinessRecordEvent(ctx, tx, evt); err != nil {
		return business.Record{}, err
	}
	if err := tx.Commit(); err != nil {
		return business.Record{}, err
	}
	cur.State, cur.DataJSON, cur.Version = next, dataJSON, expectedVersion+1
	return cur, nil
}

var _ business.Store = (*dbBusinessStore)(nil)
