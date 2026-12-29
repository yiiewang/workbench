package server

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yiiewang/workbench/internal/capability"
	"github.com/yiiewang/workbench/internal/config"
)

type webFakeMCP struct {
	tools    map[string][]capability.MCPTool
	listErr  map[string]error
	calls    []webFakeCall
	response string
}

type webFakeCall struct {
	server, tool string
	args         map[string]any
}

func (f *webFakeMCP) Name() string { return "fake" }
func (f *webFakeMCP) ListTools(_ context.Context, server string) ([]capability.MCPTool, error) {
	if f.listErr != nil && f.listErr[server] != nil {
		return nil, f.listErr[server]
	}
	return f.tools[server], nil
}
func (f *webFakeMCP) Call(_ context.Context, server, tool string, args map[string]any) (string, error) {
	f.calls = append(f.calls, webFakeCall{server: server, tool: tool, args: args})
	return f.response, nil
}

func TestWebMCPProviderAndConfig(t *testing.T) {
	srv, _, _, _ := newExecutionShadowTestServer(t, nil)
	assert.Nil(t, srv.capabilities().Web(), "web provider not registered by default")

	cfg := config.DefaultConfig()
	cfg.Capabilities.Web = "invalid"
	_, err := buildCapabilityRegistry(&Server{cfg: cfg})
	require.ErrorContains(t, err, "capabilities.web: unsupported provider")

	cfg.Capabilities.Web = "mcp"
	reg, err := buildCapabilityRegistry(&Server{cfg: cfg})
	require.NoError(t, err)
	assert.NotNil(t, reg.Web())
	assert.Equal(t, "mcp", reg.Web().Name())

	fake := &webFakeMCP{
		tools: map[string][]capability.MCPTool{
			"s1": {
				{Name: "web_search", Annotations: capability.MCPAnnotations{ReadOnlyHint: true}},
				{Name: "web_fetch", Annotations: capability.MCPAnnotations{ReadOnlyHint: true}},
			},
			"s2": {
				{Name: "web_search", Annotations: capability.MCPAnnotations{ReadOnlyHint: false}},
			},
		},
		listErr:  map[string]error{"s0": errors.New("down")},
		response: "search-result",
	}
	srv.cfg.AI.MCP.Servers = []config.MCPServerConfig{
		{Name: "s0", URL: "http://127.0.0.1:1"},
		{Name: "s2", URL: "http://127.0.0.1:2"},
		{Name: "s1", URL: "http://127.0.0.1:3"},
	}
	srv.caps = capability.NewRegistry()
	require.NoError(t, srv.caps.Register(capability.NameMCP, "fake", fake))
	require.NoError(t, srv.caps.Register(capability.NameWeb, "mcp", &webMCPProvider{s: srv}))

	results, err := srv.capabilities().Web().Search(context.Background(), capability.WebSearchRequest{Query: "go", TopK: 3})
	require.NoError(t, err)
	require.Len(t, results, 1)
	assert.Equal(t, "search-result", results[0].Snippet)
	require.Len(t, fake.calls, 1)
	assert.Equal(t, "s1", fake.calls[0].server)
	assert.Equal(t, "web_search", fake.calls[0].tool)
	assert.Equal(t, "go", fake.calls[0].args["query"])
	assert.Equal(t, 3, fake.calls[0].args["topK"])

	_, err = srv.capabilities().Web().Search(context.Background(), capability.WebSearchRequest{Query: "  "})
	require.ErrorContains(t, err, "query is required")

	// Fetch
	fake.response = "page-text"
	fr, err := srv.capabilities().Web().Fetch(context.Background(), capability.WebFetchRequest{URL: "https://example.com"})
	require.NoError(t, err)
	assert.Equal(t, "https://example.com", fr.URL)
	assert.Equal(t, "page-text", fr.Content)
	require.Len(t, fake.calls, 2)
	assert.Equal(t, "web_fetch", fake.calls[1].tool)
	assert.Equal(t, "https://example.com", fake.calls[1].args["url"])

	_, err = srv.capabilities().Web().Fetch(context.Background(), capability.WebFetchRequest{URL: " "})
	require.ErrorContains(t, err, "url is required")

	// no candidate / missing MCP
	fake.tools = map[string][]capability.MCPTool{}
	_, err = srv.capabilities().Web().Search(context.Background(), capability.WebSearchRequest{Query: "x"})
	assert.ErrorIs(t, err, capability.ErrWebUnavailable)
	srv.caps = capability.NewRegistry()
	_, err = (&webMCPProvider{s: srv}).Search(context.Background(), capability.WebSearchRequest{Query: "x"})
	assert.ErrorIs(t, err, capability.ErrWebUnavailable)

	// web_search alias unchanged (consumes MCP tool with web.search capability, not Web provider)
	srv.mcpTools = []aiTool{{Name: "mcp_s1_web_search", Capabilities: []string{"web.search"}}}
	assert.Equal(t, []string{"mcp_s1_web_search"}, srv.expandToolAliases([]string{"web_search"}))
}
