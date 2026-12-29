package db

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yiiewang/workbench/internal/plugin"
)

func TestPluginStoreSQLite(t *testing.T) {
	d := newTestDB(t)
	ctx := context.Background()
	svc := plugin.NewService(NewPluginStore(d), true)
	m := plugin.Manifest{
		Name: "my_plugin", Kind: "tool",
		Permissions: plugin.Permission{MCPServers: []string{"exa"}, Capabilities: []string{"mcp.call"}, Tools: []string{"web_lookup"}},
		Tools:       []plugin.ToolSpec{{Name: "web_lookup", MCPServer: "exa", MCPTool: "search", Description: "lookup", Capabilities: []string{"mcp.call"}}},
	}
	p1, err := svc.Register(ctx, m)
	require.NoError(t, err)
	assert.Equal(t, int64(1), p1.Seq)
	m2 := m
	m2.Name = "second_plugin"
	p2, err := svc.Register(ctx, m2)
	require.NoError(t, err)
	assert.Equal(t, int64(2), p2.Seq)

	// duplicate name
	_, err = svc.Register(ctx, m)
	assert.ErrorIs(t, err, plugin.ErrNameExists)

	// checksum tamper
	_, err = d.PluginRegister(ctx, plugin.Plugin{ID: "bad", Name: "bad", ManifestJSON: `{"name":"x"}`, Checksum: "deadbeef"}, plugin.DomainEvent{})
	assert.ErrorIs(t, err, plugin.ErrChecksumMismatch)

	_, err = svc.Enable(ctx, p1.ID)
	require.NoError(t, err)
	_, err = svc.MarkFailed(ctx, p2.ID, "mcp down")
	require.NoError(t, err)
	enabled, err := svc.ListByStatus(ctx, "enabled")
	require.NoError(t, err)
	require.Len(t, enabled, 1)
	assert.Equal(t, p1.ID, enabled[0].ID)

	require.NoError(t, svc.Unload(ctx, p1.ID))
	_, err = svc.Get(ctx, p1.ID)
	assert.ErrorIs(t, err, plugin.ErrNotFound)

	events, err := d.ListDomainEvents(ctx, 0, 0, "", "", 50)
	require.NoError(t, err)
	types := map[string]bool{}
	for _, e := range events {
		types[e.Type] = true
	}
	for _, typ := range []string{"plugin.registered", "plugin.enabled", "plugin.failed", "plugin.unloaded"} {
		assert.True(t, types[typ], "missing %s", typ)
	}
}
