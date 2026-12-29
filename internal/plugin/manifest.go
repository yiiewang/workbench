package plugin

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

var (
	ErrDisabled         = errors.New("plugin: disabled")
	ErrNotFound         = errors.New("plugin: not found")
	ErrInvalidManifest  = errors.New("plugin: invalid manifest")
	ErrPermissionDenied = errors.New("plugin: permission denied")
	ErrNameExists       = errors.New("plugin: name already exists")
	ErrChecksumMismatch = errors.New("plugin: checksum mismatch")
)

var nameRe = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,63}$`)

// allowedCapabilities 是 P2-3 唯一允许的能力白名单（封闭集合）。
var allowedCapabilities = map[string]bool{"mcp.call": true}

type Permission struct {
	MCPServers   []string `json:"mcpServers,omitempty"`
	Capabilities []string `json:"capabilities,omitempty"`
	Tools        []string `json:"tools,omitempty"`
}

type ToolSpec struct {
	Name         string         `json:"name"`
	MCPServer    string         `json:"mcpServer"`
	MCPTool      string         `json:"mcpTool"`
	Description  string         `json:"description"`
	InputSchema  map[string]any `json:"inputSchema"`
	ReadOnlyHint bool           `json:"readOnlyHint,omitempty"`
	Capabilities []string       `json:"capabilities,omitempty"`
}

type Manifest struct {
	Name        string     `json:"name"`
	Kind        string     `json:"kind"`
	Permissions Permission `json:"permissions"`
	Tools       []ToolSpec `json:"tools"`
}

// CanonicalJSON 返回与 pipeline/工具目录一致的确定性 JSON 字节。
func CanonicalJSON(m Manifest) ([]byte, error) { return json.Marshal(m) }

func ChecksumOf(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func normalizeSet(in []string) (map[string]bool, error) {
	out := make(map[string]bool, len(in))
	for _, v := range in {
		v = strings.TrimSpace(v)
		if v == "" || v == "*" || strings.Contains(v, "*") {
			return nil, fmt.Errorf("%w: wildcard or empty entry", ErrPermissionDenied)
		}
		if out[v] {
			return nil, fmt.Errorf("%w: duplicate entry %q", ErrInvalidManifest, v)
		}
		out[v] = true
	}
	return out, nil
}

func equalSets(a, b map[string]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		if !b[k] {
			return false
		}
	}
	return true
}

// ValidateManifest 校验清单结构与封闭权限；不依赖任何内部包。
func ValidateManifest(m Manifest) error {
	if !nameRe.MatchString(m.Name) {
		return fmt.Errorf("%w: invalid plugin name %q", ErrInvalidManifest, m.Name)
	}
	if m.Kind != "tool" {
		return fmt.Errorf("%w: unsupported kind %q", ErrInvalidManifest, m.Kind)
	}
	if len(m.Tools) == 0 {
		return fmt.Errorf("%w: tools required", ErrInvalidManifest)
	}
	capSet, err := normalizeSet(m.Permissions.Capabilities)
	if err != nil {
		return err
	}
	for capName := range capSet {
		if !allowedCapabilities[capName] {
			return fmt.Errorf("%w: capability %q not allowed", ErrPermissionDenied, capName)
		}
	}
	serverSet, err := normalizeSet(m.Permissions.MCPServers)
	if err != nil {
		return err
	}
	toolSet, err := normalizeSet(m.Permissions.Tools)
	if err != nil {
		return err
	}
	seenTools := map[string]bool{}
	seenServers := map[string]bool{}
	for _, t := range m.Tools {
		if !nameRe.MatchString(t.Name) || !nameRe.MatchString(t.MCPServer) || !nameRe.MatchString(t.MCPTool) {
			return fmt.Errorf("%w: invalid tool/server name in %q", ErrInvalidManifest, t.Name)
		}
		if seenTools[t.Name] {
			return fmt.Errorf("%w: duplicate tool spec %q", ErrInvalidManifest, t.Name)
		}
		seenTools[t.Name] = true
		seenServers[t.MCPServer] = true
		if !toolSet[t.Name] {
			return fmt.Errorf("%w: tool %q not declared in permissions", ErrPermissionDenied, t.Name)
		}
		if !serverSet[t.MCPServer] {
			return fmt.Errorf("%w: mcpServer %q not declared in permissions", ErrPermissionDenied, t.MCPServer)
		}
		tcaps, err := normalizeSet(t.Capabilities)
		if err != nil {
			return err
		}
		for capName := range tcaps {
			if !allowedCapabilities[capName] {
				return fmt.Errorf("%w: tool capability %q not allowed", ErrPermissionDenied, capName)
			}
		}
	}
	if !equalSets(toolSet, seenTools) || !equalSets(serverSet, seenServers) {
		return fmt.Errorf("%w: permissions must equal declared tools and mcpServers", ErrPermissionDenied)
	}
	return nil
}
