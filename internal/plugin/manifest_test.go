package plugin

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func validManifest() Manifest {
	return Manifest{
		Name: "my_plugin", Kind: "tool",
		Permissions: Permission{MCPServers: []string{"exa"}, Capabilities: []string{"mcp.call"}, Tools: []string{"web_lookup"}},
		Tools: []ToolSpec{{
			Name: "web_lookup", MCPServer: "exa", MCPTool: "search",
			Description: "lookup", InputSchema: map[string]any{"type": "object"},
			Capabilities: []string{"mcp.call"},
		}},
	}
}

func TestValidateManifestPermissions(t *testing.T) {
	require.NoError(t, ValidateManifest(validManifest()))

	m := validManifest()
	m.Permissions.Capabilities = []string{"*"}
	assert.ErrorIs(t, ValidateManifest(m), ErrPermissionDenied)

	m = validManifest()
	m.Permissions.Capabilities = []string{"admin.db"}
	assert.ErrorIs(t, ValidateManifest(m), ErrPermissionDenied)

	m = validManifest()
	m.Permissions.MCPServers = []string{"exa", "other"}
	assert.ErrorIs(t, ValidateManifest(m), ErrPermissionDenied)

	m = validManifest()
	m.Tools[0].MCPServer = "other"
	assert.ErrorIs(t, ValidateManifest(m), ErrPermissionDenied)

	m = validManifest()
	m.Permissions.Tools = []string{"undeclared"}
	assert.ErrorIs(t, ValidateManifest(m), ErrPermissionDenied)

	m = validManifest()
	m.Tools[0].Capabilities = []string{"fs.write"}
	assert.ErrorIs(t, ValidateManifest(m), ErrPermissionDenied)

	m = validManifest()
	m.Name = "Bad/Name"
	assert.ErrorIs(t, ValidateManifest(m), ErrInvalidManifest)

	m = validManifest()
	m.Kind = "provider"
	assert.ErrorIs(t, ValidateManifest(m), ErrInvalidManifest)

	raw, err := CanonicalJSON(validManifest())
	require.NoError(t, err)
	assert.Equal(t, ChecksumOf(raw), ChecksumOf(raw))
}
