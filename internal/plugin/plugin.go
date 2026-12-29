package plugin

import (
	"context"
	"encoding/json"
)

// Plugin 已注册插件行（全局作用域 (0,0)）。
type Plugin struct {
	ID              string
	OrgID, UserID   int64
	Name, Kind      string
	ManifestJSON    string
	Checksum        string
	PermissionsJSON string
	Status          string // disabled | enabled | failed
	Seq             int64
	LastError       string
	CreatedBy       int64
	CreatedAt       string
	UpdatedAt       string
}

// DomainEvent 与 domain_events 表同构（零内部依赖）。
type DomainEvent struct {
	ID, Type, SubjectType, SubjectID, PayloadJSON, Actor, CausationID, OccurredAt string
	OrgID, UserID                                                                 int64
	WorkflowID, ExecutionID                                                       string
}

type Store interface {
	Register(ctx context.Context, p Plugin, evt DomainEvent) (Plugin, error)
	SetStatus(ctx context.Context, orgID, userID int64, id, status, lastError string, evt DomainEvent) (Plugin, error)
	Get(ctx context.Context, orgID, userID int64, id string) (Plugin, error)
	List(ctx context.Context, orgID, userID int64, limit int) ([]Plugin, error)
	ListByStatus(ctx context.Context, orgID, userID int64, status string) ([]Plugin, error)
	Unload(ctx context.Context, orgID, userID int64, id string, evt DomainEvent) error
}

func (p Plugin) Manifest() (Manifest, error) {
	var m Manifest
	err := json.Unmarshal([]byte(p.ManifestJSON), &m)
	return m, err
}
