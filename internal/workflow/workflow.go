// Package workflow 定义版本化工作流契约与服务；默认 Store 由 db 实现。
// 本包只依赖标准库，DTO JSON 与 pipeline.Definition/Step 严格同构。
package workflow

import (
	"context"
	"errors"
)

var (
	ErrDisabled          = errors.New("workflow: disabled")
	ErrNotFound          = errors.New("workflow: not found")
	ErrVersionNotFound   = errors.New("workflow: version not found")
	ErrVersionImmutable  = errors.New("workflow: published version is immutable")
	ErrInvalidTransition = errors.New("workflow: invalid status transition")
	ErrValidationFailed  = errors.New("workflow: definition validation failed")
	ErrChecksumMismatch  = errors.New("workflow: checksum mismatch")
	ErrUnauthorizedOwner = errors.New("workflow: owner mismatch")
)

// Definition 与 pipeline.Definition 同构。
type Definition struct {
	Name       string   `json:"name,omitempty"`
	AllowWrite []string `json:"allowWrite,omitempty"`
	Steps      []Step   `json:"steps"`
}

// Step 与 pipeline.Step 同构；Needs 不带 omitempty 以保护显式 [] 并行语义。
type Step struct {
	ID    string         `json:"id"`
	Uses  string         `json:"uses"`
	Needs []string       `json:"needs"`
	When  string         `json:"when,omitempty"`
	If    string         `json:"if,omitempty"`
	Retry int            `json:"retry,omitempty"`
	With  map[string]any `json:"with,omitempty"`
}

type Workflow struct {
	ID               string
	OrgID, UserID    int64
	Name             string
	Description      string
	CurrentVersionID string
	Status           string // draft | published
	CreatedBy        int64
	CreatedAt        string
	UpdatedAt        string
}

type Version struct {
	ID             string
	DefinitionID   string
	Version        int64
	DefinitionJSON string
	Checksum       string
	Status         string // draft | validated | published | superseded
	ValidatedAt    string
	CreatedBy      int64
	CreatedAt      string
	PublishedAt    string
}

type DomainEvent struct {
	ID          string
	OrgID       int64
	UserID      int64
	WorkflowID  string
	ExecutionID string
	Type        string
	SubjectType string
	SubjectID   string
	PayloadJSON string
	Actor       string
	CausationID string
	OccurredAt  string
}

type Simulation struct {
	Errors         []string
	Warnings       []string
	Checksum       string
	DefinitionJSON string
}

// Store 原子持久化版本与生命周期业务事件。
type Store interface {
	CreateDraft(ctx context.Context, wf Workflow, first Version, evt DomainEvent) (Workflow, Version, error)
	SaveDraft(ctx context.Context, orgID, userID int64, id, definitionJSON, checksum string, createdBy int64, evt DomainEvent) (Version, error)
	MarkValidated(ctx context.Context, orgID, userID int64, id, versionID string, evt DomainEvent) (Version, error)
	RecordSimulation(ctx context.Context, evt DomainEvent) error
	Publish(ctx context.Context, orgID, userID int64, id, versionID string, evt DomainEvent) (Workflow, Version, error)
	Rollback(ctx context.Context, orgID, userID int64, id, targetVersionID string, evt DomainEvent) (Workflow, Version, error)
	GetWorkflow(ctx context.Context, orgID, userID int64, id string) (Workflow, error)
	ListWorkflows(ctx context.Context, orgID, userID int64, limit int) ([]Workflow, error)
	GetVersion(ctx context.Context, orgID, userID int64, versionID string) (Version, error)
	ListVersions(ctx context.Context, orgID, userID int64, definitionID string) ([]Version, error)
	AppendDomainEvent(ctx context.Context, evt DomainEvent) error
	ListDomainEvents(ctx context.Context, orgID, userID int64, workflowID, typ string, limit int) ([]DomainEvent, error)
}
