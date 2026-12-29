package workflow

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
)

type ValidateFunc func(def Definition) error
type WarnFunc func(def Definition) []string

// Service 编排版本生命周期；零内部依赖，校验/告警由调用方注入。
type Service struct {
	store    Store
	validate ValidateFunc
	warn     WarnFunc
	enabled  bool
}

func NewService(store Store, validate ValidateFunc, warn WarnFunc, enabled bool) *Service {
	return &Service{store: store, validate: validate, warn: warn, enabled: enabled && store != nil}
}

func (s *Service) Enabled() bool { return s != nil && s.enabled }

func (s *Service) requireEnabled() error {
	if !s.Enabled() {
		return ErrDisabled
	}
	return nil
}

// canonicalJSON 返回与 pipeline.Definition 完全同构的规范 JSON。
func canonicalJSON(def Definition) ([]byte, error) {
	return json.Marshal(def)
}

func checksumOf(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func canonicalize(raw string) (string, string, error) {
	var def Definition
	if err := json.Unmarshal([]byte(raw), &def); err != nil {
		return "", "", fmt.Errorf("workflow: invalid definition json: %w", err)
	}
	canon, err := canonicalJSON(def)
	if err != nil {
		return "", "", err
	}
	return string(canon), checksumOf(canon), nil
}

func parseCanonicalVersion(v Version) (Definition, error) {
	if checksumOf([]byte(v.DefinitionJSON)) != v.Checksum {
		return Definition{}, ErrChecksumMismatch
	}
	canon, _, err := canonicalize(v.DefinitionJSON)
	if err != nil || canon != v.DefinitionJSON {
		return Definition{}, ErrChecksumMismatch
	}
	var def Definition
	if err := json.Unmarshal([]byte(v.DefinitionJSON), &def); err != nil {
		return Definition{}, ErrChecksumMismatch
	}
	return def, nil
}

func event(orgID, userID int64, typ, subjectType, subjectID, payload string) DomainEvent {
	if payload == "" {
		payload = "{}"
	}
	return DomainEvent{
		OrgID: orgID, UserID: userID, Type: typ,
		SubjectType: subjectType, SubjectID: subjectID,
		PayloadJSON: payload, Actor: "user",
	}
}

func (s *Service) CreateDraft(ctx context.Context, orgID, userID int64, name, description, definitionJSON string) (Workflow, Version, error) {
	if err := s.requireEnabled(); err != nil {
		return Workflow{}, Version{}, err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return Workflow{}, Version{}, fmt.Errorf("workflow: name is required")
	}
	canon, checksum, err := canonicalize(definitionJSON)
	if err != nil {
		return Workflow{}, Version{}, err
	}
	id, err := newID()
	if err != nil {
		return Workflow{}, Version{}, err
	}
	versionID, err := newID()
	if err != nil {
		return Workflow{}, Version{}, err
	}
	wf := Workflow{
		ID: id, OrgID: orgID, UserID: userID, Name: name, Description: description,
		CurrentVersionID: versionID, Status: "draft", CreatedBy: userID,
	}
	ver := Version{
		ID: versionID, DefinitionID: id, Version: 1, DefinitionJSON: canon,
		Checksum: checksum, Status: "draft", CreatedBy: userID,
	}
	evt := event(orgID, userID, "workflow.created", "workflow_definition", id,
		fmt.Sprintf(`{"version":1,"name":%q}`, name))
	return s.store.CreateDraft(ctx, wf, ver, evt)
}

func (s *Service) SaveDraft(ctx context.Context, orgID, userID int64, id, definitionJSON string) (Version, error) {
	if err := s.requireEnabled(); err != nil {
		return Version{}, err
	}
	canon, checksum, err := canonicalize(definitionJSON)
	if err != nil {
		return Version{}, err
	}
	versionID, err := newID()
	if err != nil {
		return Version{}, err
	}
	evt := event(orgID, userID, "workflow.draft_saved", "workflow_version", versionID,
		fmt.Sprintf(`{"checksum":%q}`, checksum))
	return s.store.SaveDraft(ctx, orgID, userID, id, canon, checksum, userID, evt)
}

// Validate 对指定版本做阻断校验与告警；仅 draft 版本转为 validated（写事件）。
func (s *Service) Validate(ctx context.Context, orgID, userID int64, id, versionID string) ([]string, error) {
	if err := s.requireEnabled(); err != nil {
		return nil, err
	}
	v, err := s.resolveVersion(ctx, orgID, userID, id, versionID)
	if err != nil {
		return nil, err
	}
	def, err := parseCanonicalVersion(v)
	if err != nil {
		return nil, err
	}
	if s.validate != nil {
		if err := s.validate(def); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrValidationFailed, err)
		}
	}
	warnings := []string{}
	if s.warn != nil {
		warnings = s.warn(def)
	}
	if v.Status == "draft" {
		payload := fmt.Sprintf(`{"checksum":%q,"warnings":%d}`, v.Checksum, len(warnings))
		evt := event(orgID, userID, "workflow.validated", "workflow_version", v.ID, payload)
		if _, err := s.store.MarkValidated(ctx, orgID, userID, id, v.ID, evt); err != nil {
			return nil, err
		}
	}
	return warnings, nil
}

func (s *Service) Simulate(ctx context.Context, orgID, userID int64, id, versionID string) (Simulation, error) {
	if err := s.requireEnabled(); err != nil {
		return Simulation{}, err
	}
	v, err := s.resolveVersion(ctx, orgID, userID, id, versionID)
	if err != nil {
		return Simulation{}, err
	}
	def, err := parseCanonicalVersion(v)
	if err != nil {
		return Simulation{}, err
	}
	out := Simulation{Checksum: v.Checksum, DefinitionJSON: v.DefinitionJSON}
	if s.validate != nil {
		if err := s.validate(def); err != nil {
			out.Errors = append(out.Errors, err.Error())
		}
	}
	if s.warn != nil {
		out.Warnings = s.warn(def)
	}
	evt := event(orgID, userID, "workflow.simulated", "workflow_version", v.ID,
		fmt.Sprintf(`{"errors":%d,"warnings":%d}`, len(out.Errors), len(out.Warnings)))
	evt.WorkflowID = id
	if err := s.store.RecordSimulation(ctx, evt); err != nil {
		return Simulation{}, err
	}
	return out, nil
}

func (s *Service) Publish(ctx context.Context, orgID, userID int64, id, versionID string) (Workflow, Version, error) {
	if err := s.requireEnabled(); err != nil {
		return Workflow{}, Version{}, err
	}
	v, err := s.resolveVersion(ctx, orgID, userID, id, versionID)
	if err != nil {
		return Workflow{}, Version{}, err
	}
	if v.Status != "validated" {
		return Workflow{}, Version{}, fmt.Errorf("%w: version %s status %s", ErrInvalidTransition, v.ID, v.Status)
	}
	def, err := parseCanonicalVersion(v)
	if err != nil {
		return Workflow{}, Version{}, err
	}
	if s.validate != nil {
		if err := s.validate(def); err != nil {
			return Workflow{}, Version{}, fmt.Errorf("%w: %v", ErrValidationFailed, err)
		}
	}
	evt := event(orgID, userID, "workflow.published", "workflow_version", v.ID,
		fmt.Sprintf(`{"version":%d,"checksum":%q}`, v.Version, v.Checksum))
	return s.store.Publish(ctx, orgID, userID, id, v.ID, evt)
}

func (s *Service) Rollback(ctx context.Context, orgID, userID int64, id, targetVersionID string) (Workflow, Version, error) {
	if err := s.requireEnabled(); err != nil {
		return Workflow{}, Version{}, err
	}
	v, err := s.resolveVersion(ctx, orgID, userID, id, targetVersionID)
	if err != nil {
		return Workflow{}, Version{}, err
	}
	if _, err := parseCanonicalVersion(v); err != nil {
		return Workflow{}, Version{}, err
	}
	wf, err := s.store.GetWorkflow(ctx, orgID, userID, id)
	if err != nil {
		return Workflow{}, Version{}, err
	}
	evt := event(orgID, userID, "workflow.rolled_back", "workflow_version", v.ID,
		fmt.Sprintf(`{"fromVersionId":%q,"toVersionId":%q}`, wf.CurrentVersionID, v.ID))
	return s.store.Rollback(ctx, orgID, userID, id, v.ID, evt)
}

func (s *Service) resolveVersion(ctx context.Context, orgID, userID int64, id, versionID string) (Version, error) {
	wf, err := s.store.GetWorkflow(ctx, orgID, userID, id)
	if err != nil {
		return Version{}, err
	}
	if versionID == "" {
		versionID = wf.CurrentVersionID
	}
	v, err := s.store.GetVersion(ctx, orgID, userID, versionID)
	if err != nil {
		return Version{}, err
	}
	if v.DefinitionID != wf.ID {
		return Version{}, ErrUnauthorizedOwner
	}
	return v, nil
}

func (s *Service) GetWorkflow(ctx context.Context, orgID, userID int64, id string) (Workflow, error) {
	if err := s.requireEnabled(); err != nil {
		return Workflow{}, err
	}
	return s.store.GetWorkflow(ctx, orgID, userID, id)
}
func (s *Service) ListWorkflows(ctx context.Context, orgID, userID int64, limit int) ([]Workflow, error) {
	if err := s.requireEnabled(); err != nil {
		return nil, err
	}
	return s.store.ListWorkflows(ctx, orgID, userID, limit)
}
func (s *Service) GetVersion(ctx context.Context, orgID, userID int64, versionID string) (Version, error) {
	if err := s.requireEnabled(); err != nil {
		return Version{}, err
	}
	return s.store.GetVersion(ctx, orgID, userID, versionID)
}
func (s *Service) ListVersions(ctx context.Context, orgID, userID int64, definitionID string) ([]Version, error) {
	if err := s.requireEnabled(); err != nil {
		return nil, err
	}
	return s.store.ListVersions(ctx, orgID, userID, definitionID)
}
func (s *Service) ListDomainEvents(ctx context.Context, orgID, userID int64, workflowID, typ string, limit int) ([]DomainEvent, error) {
	if err := s.requireEnabled(); err != nil {
		return nil, err
	}
	return s.store.ListDomainEvents(ctx, orgID, userID, workflowID, typ, limit)
}

func newID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}
