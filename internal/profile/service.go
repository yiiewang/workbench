// Package profile 定义 Workspace Profile 契约与服务；默认 Store 由 db 实现。
// 本包只依赖标准库。
package profile

import (
	"context"
	"errors"
)

var (
	ErrDisabled       = errors.New("profile: disabled")
	ErrNotFound       = errors.New("profile: not found")
	ErrInvalidProfile = errors.New("profile: invalid profile")
	ErrNameExists     = errors.New("profile: name already exists")
)

// Profile 一个工作空间的模型/工具/MCP/权限偏好组合。
type Profile struct {
	ID             string
	OrgID, UserID  int64
	Name           string
	Description    string
	DefaultGateway string
	ToolNames      []string
	MCPServers     []string
	AllowWrite     []string
	Active         bool
	CreatedBy      int64
	CreatedAt      string
	UpdatedAt      string
}

// DomainEvent 与 domain_events 表同构（零内部依赖）。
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

type Store interface {
	Create(ctx context.Context, p Profile, evt DomainEvent) (Profile, error)
	Update(ctx context.Context, orgID, userID int64, id string, p Profile, evt DomainEvent) (Profile, error)
	Activate(ctx context.Context, orgID, userID int64, id string, evt DomainEvent) (Profile, error)
	Get(ctx context.Context, orgID, userID int64, id string) (Profile, error)
	Active(ctx context.Context, orgID, userID int64) (Profile, error)
	List(ctx context.Context, orgID, userID int64, limit int) ([]Profile, error)
}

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

func (s *Service) Create(ctx context.Context, p Profile) (Profile, error) {
	if err := s.requireEnabled(); err != nil {
		return Profile{}, err
	}
	if p.Name == "" {
		return Profile{}, ErrInvalidProfile
	}
	evt := DomainEvent{
		OrgID: p.OrgID, UserID: p.UserID, Type: "profile.created",
		SubjectType: "workspace_profile", PayloadJSON: `{"name":` + quote(p.Name) + `}`,
		Actor: "user",
	}
	created, err := s.store.Create(ctx, p, evt)
	if err != nil {
		return Profile{}, err
	}
	evt.SubjectID = created.ID
	return created, nil
}

func (s *Service) Update(ctx context.Context, orgID, userID int64, id string, p Profile) (Profile, error) {
	if err := s.requireEnabled(); err != nil {
		return Profile{}, err
	}
	evt := DomainEvent{
		OrgID: orgID, UserID: userID, Type: "profile.updated",
		SubjectType: "workspace_profile", SubjectID: id,
		PayloadJSON: `{"defaultGateway":` + quote(p.DefaultGateway) + `}`,
		Actor:       "user",
	}
	return s.store.Update(ctx, orgID, userID, id, p, evt)
}

func (s *Service) Activate(ctx context.Context, orgID, userID int64, id string) (Profile, error) {
	if err := s.requireEnabled(); err != nil {
		return Profile{}, err
	}
	evt := DomainEvent{
		OrgID: orgID, UserID: userID, Type: "profile.activated",
		SubjectType: "workspace_profile", SubjectID: id, PayloadJSON: `{"active":true}`, Actor: "user",
	}
	return s.store.Activate(ctx, orgID, userID, id, evt)
}

func (s *Service) Get(ctx context.Context, orgID, userID int64, id string) (Profile, error) {
	if err := s.requireEnabled(); err != nil {
		return Profile{}, err
	}
	return s.store.Get(ctx, orgID, userID, id)
}

func (s *Service) Active(ctx context.Context, orgID, userID int64) (Profile, error) {
	if err := s.requireEnabled(); err != nil {
		return Profile{}, err
	}
	return s.store.Active(ctx, orgID, userID)
}

func (s *Service) List(ctx context.Context, orgID, userID int64, limit int) ([]Profile, error) {
	if err := s.requireEnabled(); err != nil {
		return nil, err
	}
	return s.store.List(ctx, orgID, userID, limit)
}
