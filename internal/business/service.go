package business

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
)

type Service struct {
	store   Store
	enabled bool
}

func NewService(store Store, enabled bool) *Service {
	return &Service{store: store, enabled: enabled && store != nil}
}
func (s *Service) Enabled() bool { return s != nil && s.enabled }
func (s *Service) requireEnabled() error {
	if !s.Enabled() {
		return ErrDisabled
	}
	return nil
}

func newID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

func canonicalDef(d Definition) (string, string, error) {
	raw, err := json.Marshal(d)
	if err != nil {
		return "", "", err
	}
	return string(raw), ChecksumOf(raw), nil
}

func domainEvt(orgID, userID int64, typ, subjectType, subjectID, payload string) DomainEvent {
	if payload == "" {
		payload = "{}"
	}
	return DomainEvent{
		OrgID: orgID, UserID: userID, Type: typ, SubjectType: subjectType,
		SubjectID: subjectID, PayloadJSON: payload, Actor: "user",
	}
}

func recordEvt(orgID, userID int64, defID, recordID, typ, fromState, toState, payload string) RecordEvent {
	if payload == "" {
		payload = "{}"
	}
	return RecordEvent{
		OrgID: orgID, UserID: userID, DefinitionID: defID, RecordID: recordID,
		Type: typ, FromState: fromState, ToState: toState, PayloadJSON: payload, Actor: "user",
	}
}

func (s *Service) CreateDraft(ctx context.Context, orgID, userID int64, rawDefinitionJSON, name, description string) (BusinessDefinition, BusinessVersion, error) {
	if err := s.requireEnabled(); err != nil {
		return BusinessDefinition{}, BusinessVersion{}, err
	}
	d, err := ParseDefinition([]byte(rawDefinitionJSON))
	if err != nil {
		return BusinessDefinition{}, BusinessVersion{}, err
	}
	if strings.TrimSpace(name) == "" {
		return BusinessDefinition{}, BusinessVersion{}, fmt.Errorf("%w: name required", ErrInvalidDefinition)
	}
	canon, checksum, err := canonicalDef(d)
	if err != nil {
		return BusinessDefinition{}, BusinessVersion{}, err
	}
	defID, err := newID()
	if err != nil {
		return BusinessDefinition{}, BusinessVersion{}, err
	}
	verID, err := newID()
	if err != nil {
		return BusinessDefinition{}, BusinessVersion{}, err
	}
	def := BusinessDefinition{
		ID: defID, OrgID: orgID, UserID: userID, Name: strings.TrimSpace(name),
		Description: description, CurrentVersionID: verID, Status: "draft", CreatedBy: userID,
	}
	ver := BusinessVersion{
		ID: verID, DefinitionID: defID, Version: 1, DefinitionJSON: canon,
		Checksum: checksum, Status: "draft", CreatedBy: userID,
	}
	evt := domainEvt(orgID, userID, "business.definition_created", "business_definition", defID,
		fmt.Sprintf(`{"version":1,"name":%q}`, def.Name))
	return s.store.CreateDraft(ctx, orgID, userID, def, ver, evt)
}

func (s *Service) SaveDraft(ctx context.Context, orgID, userID int64, defID, rawDefinitionJSON string) (BusinessVersion, error) {
	if err := s.requireEnabled(); err != nil {
		return BusinessVersion{}, err
	}
	d, err := ParseDefinition([]byte(rawDefinitionJSON))
	if err != nil {
		return BusinessVersion{}, err
	}
	canon, checksum, err := canonicalDef(d)
	if err != nil {
		return BusinessVersion{}, err
	}
	verID, err := newID()
	if err != nil {
		return BusinessVersion{}, err
	}
	ver := BusinessVersion{
		ID: verID, DefinitionID: defID, DefinitionJSON: canon,
		Checksum: checksum, Status: "draft", CreatedBy: userID,
	}
	evt := domainEvt(orgID, userID, "business.draft_saved", "business_version", verID,
		fmt.Sprintf(`{"checksum":%q}`, checksum))
	return s.store.InsertVersion(ctx, orgID, userID, defID, ver, evt)
}

func (s *Service) currentVersion(ctx context.Context, orgID, userID int64, defID, versionID string) (BusinessDefinition, BusinessVersion, Definition, error) {
	def, err := s.store.GetDefinition(ctx, orgID, userID, defID)
	if err != nil {
		return BusinessDefinition{}, BusinessVersion{}, Definition{}, err
	}
	if versionID == "" {
		versionID = def.CurrentVersionID
	}
	ver, err := s.store.GetVersion(ctx, orgID, userID, versionID)
	if err != nil {
		return BusinessDefinition{}, BusinessVersion{}, Definition{}, err
	}
	if ver.DefinitionID != def.ID {
		return BusinessDefinition{}, BusinessVersion{}, Definition{}, ErrNotFound
	}
	if ver.Checksum != ChecksumOf([]byte(ver.DefinitionJSON)) {
		return BusinessDefinition{}, BusinessVersion{}, Definition{}, ErrChecksumMismatch
	}
	var d Definition
	if err := json.Unmarshal([]byte(ver.DefinitionJSON), &d); err != nil {
		return BusinessDefinition{}, BusinessVersion{}, Definition{}, ErrChecksumMismatch
	}
	return def, ver, d, nil
}

func (s *Service) Validate(ctx context.Context, orgID, userID int64, defID, versionID string) (BusinessVersion, error) {
	if err := s.requireEnabled(); err != nil {
		return BusinessVersion{}, err
	}
	_, ver, d, err := s.currentVersion(ctx, orgID, userID, defID, versionID)
	if err != nil {
		return BusinessVersion{}, err
	}
	if err := ValidateDefinition(d); err != nil {
		return BusinessVersion{}, err
	}
	if ver.Status == "draft" {
		evt := domainEvt(orgID, userID, "business.definition_validated", "business_version", ver.ID,
			fmt.Sprintf(`{"checksum":%q}`, ver.Checksum))
		return s.store.MarkValidated(ctx, orgID, userID, defID, ver.ID, evt)
	}
	return ver, nil
}

func (s *Service) Simulate(ctx context.Context, orgID, userID int64, defID, versionID, sampleJSON string) (SimulationResult, error) {
	if err := s.requireEnabled(); err != nil {
		return SimulationResult{}, err
	}
	_, _, d, err := s.currentVersion(ctx, orgID, userID, defID, versionID)
	if err != nil {
		return SimulationResult{}, err
	}
	return Simulate(d, sampleJSON)
}

func (s *Service) Publish(ctx context.Context, orgID, userID int64, defID, versionID string) (BusinessDefinition, BusinessVersion, error) {
	if err := s.requireEnabled(); err != nil {
		return BusinessDefinition{}, BusinessVersion{}, err
	}
	_, ver, d, err := s.currentVersion(ctx, orgID, userID, defID, versionID)
	if err != nil {
		return BusinessDefinition{}, BusinessVersion{}, err
	}
	if ver.Status != "validated" {
		return BusinessDefinition{}, BusinessVersion{}, ErrInvalidTransition
	}
	if err := ValidateDefinition(d); err != nil {
		return BusinessDefinition{}, BusinessVersion{}, err
	}
	evt := domainEvt(orgID, userID, "business.definition_published", "business_version", ver.ID,
		fmt.Sprintf(`{"version":%d,"checksum":%q}`, ver.Version, ver.Checksum))
	return s.store.Publish(ctx, orgID, userID, defID, ver.ID, evt)
}

func (s *Service) publishedDefinition(ctx context.Context, orgID, userID int64, defID string) (BusinessDefinition, BusinessVersion, Definition, error) {
	def, err := s.store.GetDefinition(ctx, orgID, userID, defID)
	if err != nil {
		return BusinessDefinition{}, BusinessVersion{}, Definition{}, err
	}
	if def.PublishedVersionID == "" {
		return BusinessDefinition{}, BusinessVersion{}, Definition{}, ErrInvalidDefinition
	}
	_, ver, d, err := s.currentVersion(ctx, orgID, userID, defID, def.PublishedVersionID)
	if err != nil {
		return BusinessDefinition{}, BusinessVersion{}, Definition{}, err
	}
	if ver.Status != "published" {
		return BusinessDefinition{}, BusinessVersion{}, Definition{}, ErrInvalidDefinition
	}
	return def, ver, d, nil
}

func (s *Service) CreateRecord(ctx context.Context, orgID, userID int64, defID, entityKey, rawDataJSON string) (Record, error) {
	if err := s.requireEnabled(); err != nil {
		return Record{}, err
	}
	_, ver, d, err := s.publishedDefinition(ctx, orgID, userID, defID)
	if err != nil {
		return Record{}, err
	}
	data, err := ParseRecordData([]byte(rawDataJSON))
	if err != nil {
		return Record{}, err
	}
	if err := ValidateRecord(d, data); err != nil {
		return Record{}, err
	}
	recID, err := newID()
	if err != nil {
		return Record{}, err
	}
	evt := recordEvt(orgID, userID, defID, recID, "record.created", "", d.Lifecycle.Initial, "{}")
	return s.store.InsertRecord(ctx, orgID, userID, defID, ver.ID, strings.TrimSpace(entityKey), d.Lifecycle.Initial, rawDataJSON, evt)
}

func (s *Service) UpdateRecord(ctx context.Context, orgID, userID int64, id string, expectedVersion int64, rawDataJSON string) (Record, error) {
	if err := s.requireEnabled(); err != nil {
		return Record{}, err
	}
	cur, err := s.store.GetRecord(ctx, orgID, userID, id)
	if err != nil {
		return Record{}, err
	}
	_, _, d, err := s.publishedDefinition(ctx, orgID, userID, cur.DefinitionID)
	if err != nil {
		return Record{}, err
	}
	data, err := ParseRecordData([]byte(rawDataJSON))
	if err != nil {
		return Record{}, err
	}
	if err := ValidateRecord(d, data); err != nil {
		return Record{}, err
	}
	evt := recordEvt(orgID, userID, cur.DefinitionID, id, "record.updated", cur.State, cur.State, "{}")
	return s.store.UpdateRecord(ctx, orgID, userID, id, expectedVersion, rawDataJSON, cur.State, evt)
}

func (s *Service) ApplyTransition(ctx context.Context, orgID, userID int64, id string, expectedVersion int64, action, rawDataJSON string) (Record, error) {
	if err := s.requireEnabled(); err != nil {
		return Record{}, err
	}
	cur, err := s.store.GetRecord(ctx, orgID, userID, id)
	if err != nil {
		return Record{}, err
	}
	_, _, d, err := s.publishedDefinition(ctx, orgID, userID, cur.DefinitionID)
	if err != nil {
		return Record{}, err
	}
	data, err := ParseRecordData([]byte(rawDataJSON))
	if err != nil {
		return Record{}, err
	}
	if err := ValidateRecord(d, data); err != nil {
		return Record{}, err
	}
	next, err := ResolveTransition(d, cur.State, action, data)
	if err != nil {
		return Record{}, err
	}
	evt := recordEvt(orgID, userID, cur.DefinitionID, id, "record.transitioned", cur.State, next,
		fmt.Sprintf(`{"action":%q}`, action))
	return s.store.ApplyTransition(ctx, orgID, userID, id, expectedVersion, action, rawDataJSON, evt)
}

func (s *Service) GetDefinition(ctx context.Context, orgID, userID int64, defID string) (BusinessDefinition, error) {
	if err := s.requireEnabled(); err != nil {
		return BusinessDefinition{}, err
	}
	return s.store.GetDefinition(ctx, orgID, userID, defID)
}
func (s *Service) ListDefinitions(ctx context.Context, orgID, userID int64, limit int) ([]BusinessDefinition, error) {
	if err := s.requireEnabled(); err != nil {
		return nil, err
	}
	return s.store.ListDefinitions(ctx, orgID, userID, limit)
}
func (s *Service) GetVersion(ctx context.Context, orgID, userID int64, versionID string) (BusinessVersion, error) {
	if err := s.requireEnabled(); err != nil {
		return BusinessVersion{}, err
	}
	return s.store.GetVersion(ctx, orgID, userID, versionID)
}
func (s *Service) ListVersions(ctx context.Context, orgID, userID int64, defID string) ([]BusinessVersion, error) {
	if err := s.requireEnabled(); err != nil {
		return nil, err
	}
	return s.store.ListVersions(ctx, orgID, userID, defID)
}
func (s *Service) GetRecord(ctx context.Context, orgID, userID int64, id string) (Record, error) {
	if err := s.requireEnabled(); err != nil {
		return Record{}, err
	}
	return s.store.GetRecord(ctx, orgID, userID, id)
}
func (s *Service) ListRecords(ctx context.Context, orgID, userID int64, defID string, limit int) ([]Record, error) {
	if err := s.requireEnabled(); err != nil {
		return nil, err
	}
	return s.store.ListRecords(ctx, orgID, userID, defID, limit)
}
func (s *Service) ListRecordEvents(ctx context.Context, orgID, userID int64, recordID string, limit int) ([]RecordEvent, error) {
	if err := s.requireEnabled(); err != nil {
		return nil, err
	}
	return s.store.ListRecordEvents(ctx, orgID, userID, recordID, limit)
}
