package plugin

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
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

func (s *Service) Register(ctx context.Context, m Manifest) (Plugin, error) {
	if err := s.requireEnabled(); err != nil {
		return Plugin{}, err
	}
	if err := ValidateManifest(m); err != nil {
		return Plugin{}, err
	}
	raw, err := CanonicalJSON(m)
	if err != nil {
		return Plugin{}, err
	}
	perms, err := json.Marshal(m.Permissions)
	if err != nil {
		return Plugin{}, err
	}
	id, err := newID()
	if err != nil {
		return Plugin{}, err
	}
	p := Plugin{
		ID: id, OrgID: 0, UserID: 0, Name: m.Name, Kind: m.Kind,
		ManifestJSON: string(raw), Checksum: ChecksumOf(raw),
		PermissionsJSON: string(perms), Status: "disabled",
	}
	evt := DomainEvent{
		OrgID: 0, UserID: 0, Type: "plugin.registered", SubjectType: "plugin",
		SubjectID: id, PayloadJSON: fmt.Sprintf(`{"name":%q}`, m.Name), Actor: "user",
	}
	return s.store.Register(ctx, p, evt)
}

func (s *Service) Enable(ctx context.Context, id string) (Plugin, error) {
	return s.setStatus(ctx, id, "enabled", "plugin.enabled")
}
func (s *Service) Disable(ctx context.Context, id string) (Plugin, error) {
	return s.setStatus(ctx, id, "disabled", "plugin.disabled")
}
func (s *Service) MarkFailed(ctx context.Context, id, reason string) (Plugin, error) {
	return s.setStatus(ctx, id, "failed", "plugin.failed", reason)
}

func (s *Service) setStatus(ctx context.Context, id, status, eventType string, extra ...string) (Plugin, error) {
	if err := s.requireEnabled(); err != nil {
		return Plugin{}, err
	}
	lastErr := ""
	if len(extra) > 0 {
		lastErr = extra[0]
	}
	payload := fmt.Sprintf(`{"status":%q}`, status)
	evt := DomainEvent{
		OrgID: 0, UserID: 0, Type: eventType, SubjectType: "plugin",
		SubjectID: id, PayloadJSON: payload, Actor: "system",
	}
	return s.store.SetStatus(ctx, 0, 0, id, status, lastErr, evt)
}

func (s *Service) Unload(ctx context.Context, id string) error {
	if err := s.requireEnabled(); err != nil {
		return err
	}
	evt := DomainEvent{
		OrgID: 0, UserID: 0, Type: "plugin.unloaded", SubjectType: "plugin",
		SubjectID: id, PayloadJSON: `{}`, Actor: "user",
	}
	return s.store.Unload(ctx, 0, 0, id, evt)
}

func (s *Service) Get(ctx context.Context, id string) (Plugin, error) {
	if err := s.requireEnabled(); err != nil {
		return Plugin{}, err
	}
	return s.store.Get(ctx, 0, 0, id)
}
func (s *Service) List(ctx context.Context, limit int) ([]Plugin, error) {
	if err := s.requireEnabled(); err != nil {
		return nil, err
	}
	return s.store.List(ctx, 0, 0, limit)
}
func (s *Service) ListByStatus(ctx context.Context, status string) ([]Plugin, error) {
	if err := s.requireEnabled(); err != nil {
		return nil, err
	}
	return s.store.ListByStatus(ctx, 0, 0, status)
}

// VerifyChecksum 校验已存储清单的完整性与 canonical 一致性。
func VerifyChecksum(p Plugin) error {
	sum := sha256.Sum256([]byte(p.ManifestJSON))
	if hex.EncodeToString(sum[:]) != p.Checksum {
		return ErrChecksumMismatch
	}
	m, err := p.Manifest()
	if err != nil {
		return ErrChecksumMismatch
	}
	canon, err := CanonicalJSON(m)
	if err != nil || string(canon) != p.ManifestJSON {
		return ErrChecksumMismatch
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
