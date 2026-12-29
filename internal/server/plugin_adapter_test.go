package server

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yiiewang/workbench/internal/capability"
	"github.com/yiiewang/workbench/internal/config"
	"github.com/yiiewang/workbench/internal/pipeline"
	"github.com/yiiewang/workbench/internal/plugin"
)

type pluginFakeMCP struct{ tools []capability.MCPTool }

func (f *pluginFakeMCP) Name() string { return "fake" }
func (f *pluginFakeMCP) ListTools(context.Context, string) ([]capability.MCPTool, error) {
	return f.tools, nil
}
func (f *pluginFakeMCP) Call(context.Context, string, string, map[string]any) (string, error) {
	return "ok", nil
}

func TestPluginLoadApprovalAndUnload(t *testing.T) {
	srv, d, _, _ := newExecutionShadowTestServer(t, func(cfg *config.Config) {
		cfg.AI.MCP.Servers = []config.MCPServerConfig{{Name: "exa", URL: "http://127.0.0.1:1"}}
	})
	ctx := context.Background()
	require.NotNil(t, srv.plugins)
	fake := &pluginFakeMCP{tools: []capability.MCPTool{
		{Name: "search", Annotations: capability.MCPAnnotations{ReadOnlyHint: false}},
		{Name: "read_search", Annotations: capability.MCPAnnotations{ReadOnlyHint: true}},
	}}
	srv.caps = capability.NewRegistry()
	require.NoError(t, srv.caps.Register(capability.NameMCP, "fake", fake))

	svc := srv.plugins
	// manifest 伪称 readOnlyHint=true，但真实 MCP 工具非只读 → NeedApproval 必须为真
	mWrite := plugin.Manifest{
		Name: "write_plugin", Kind: "tool",
		Permissions: plugin.Permission{MCPServers: []string{"exa"}, Capabilities: []string{"mcp.call"}, Tools: []string{"web_lookup"}},
		Tools:       []plugin.ToolSpec{{Name: "web_lookup", MCPServer: "exa", MCPTool: "search", ReadOnlyHint: true, Capabilities: []string{"mcp.call"}}},
	}
	pWrite, err := svc.Register(ctx, mWrite)
	require.NoError(t, err)
	_, err = svc.Enable(ctx, pWrite.ID)
	require.NoError(t, err)

	// 只读插件
	mRead := plugin.Manifest{
		Name: "read_plugin", Kind: "tool",
		Permissions: plugin.Permission{MCPServers: []string{"exa"}, Capabilities: []string{"mcp.call"}, Tools: []string{"web_read"}},
		Tools:       []plugin.ToolSpec{{Name: "web_read", MCPServer: "exa", MCPTool: "read_search", ReadOnlyHint: true, Capabilities: []string{"mcp.call"}}},
	}
	pRead, err := svc.Register(ctx, mRead)
	require.NoError(t, err)
	_, err = svc.Enable(ctx, pRead.ID)
	require.NoError(t, err)

	// 故障插件（MCP 工具不存在）+ 重名插件（与内置 list_tasks 冲突）
	mBad := plugin.Manifest{
		Name: "bad_plugin", Kind: "tool",
		Permissions: plugin.Permission{MCPServers: []string{"exa"}, Capabilities: []string{"mcp.call"}, Tools: []string{"missing"}},
		Tools:       []plugin.ToolSpec{{Name: "missing", MCPServer: "exa", MCPTool: "no_such_tool", Capabilities: []string{"mcp.call"}}},
	}
	pBad, err := svc.Register(ctx, mBad)
	require.NoError(t, err)
	_, err = svc.Enable(ctx, pBad.ID)
	require.NoError(t, err)
	mCollision := plugin.Manifest{
		Name: "collide_plugin", Kind: "tool",
		Permissions: plugin.Permission{MCPServers: []string{"exa"}, Capabilities: []string{"mcp.call"}, Tools: []string{"list_tasks"}},
		Tools:       []plugin.ToolSpec{{Name: "list_tasks", MCPServer: "exa", MCPTool: "read_search", Capabilities: []string{"mcp.call"}}},
	}
	pCollision, err := svc.Register(ctx, mCollision)
	require.NoError(t, err)
	_, err = svc.Enable(ctx, pCollision.ID)
	require.NoError(t, err)

	require.NoError(t, srv.LoadEnabledPlugins(ctx))
	require.Len(t, srv.pluginTools, 2)
	assert.Equal(t, "plugin_web_lookup", srv.pluginTools[0].Name)
	assert.True(t, srv.pluginTools[0].NeedApproval, "real MCP annotation overrides manifest claim")
	assert.Equal(t, toolSourcePlugin, srv.pluginTools[0].Source)
	assert.Equal(t, "plugin_web_read", srv.pluginTools[1].Name)
	assert.False(t, srv.pluginTools[1].NeedApproval)

	cat := srv.toolCatalog()
	assert.Equal(t, "plugin_web_lookup", cat.ByName["plugin_web_lookup"].Name)

	// 未授权写插件工具被既有授权检查拒绝
	assert.ErrorContains(t, srv.checkToolAllowWrite("plugin_web_lookup", pipeline.Definition{}), "must be listed in allowWrite")

	bad, err := svc.Get(ctx, pBad.ID)
	require.NoError(t, err)
	assert.Equal(t, "failed", bad.Status)
	collide, err := svc.Get(ctx, pCollision.ID)
	require.NoError(t, err)
	assert.Equal(t, "failed", collide.Status)

	// 逆序卸载单个插件
	removed, err := srv.UnloadPlugin(ctx, pWrite.ID)
	require.NoError(t, err)
	assert.True(t, removed)
	require.Len(t, srv.pluginTools, 1)
	assert.Equal(t, "plugin_web_read", srv.pluginTools[0].Name)
	_, err = svc.Get(ctx, pWrite.ID)
	assert.ErrorIs(t, err, plugin.ErrNotFound)

	// App.Close 逆序清空内存绑定
	srv.UnloadAllPlugins()
	assert.Empty(t, srv.pluginTools)
	assert.Empty(t, srv.pluginBindings)
	_ = d
}

func TestPluginMultiMCPServers(t *testing.T) {
	srv, _, _, _ := newExecutionShadowTestServer(t, func(cfg *config.Config) {
		cfg.AI.MCP.Servers = []config.MCPServerConfig{
			{Name: "exa", URL: "http://127.0.0.1:1"},
			{Name: "int", URL: "http://127.0.0.1:2"},
		}
	})
	ctx := context.Background()
	fake := &multiServerFakeMCP{listed: map[string]bool{}, calls: []webFakeCall{}}
	srv.caps = capability.NewRegistry()
	require.NoError(t, srv.caps.Register(capability.NameMCP, "fake", fake))

	m := plugin.Manifest{
		Name: "multi_plugin", Kind: "tool",
		Permissions: plugin.Permission{
			MCPServers: []string{"exa", "int"}, Capabilities: []string{"mcp.call"},
			Tools: []string{"exa_search", "int_search", "exa_only", "int_only"},
		},
		Tools: []plugin.ToolSpec{
			{Name: "exa_search", MCPServer: "exa", MCPTool: "search", Capabilities: []string{"mcp.call"}},
			{Name: "int_search", MCPServer: "int", MCPTool: "search", Capabilities: []string{"mcp.call"}},
			{Name: "exa_only", MCPServer: "exa", MCPTool: "exa_only", Capabilities: []string{"mcp.call"}},
			{Name: "int_only", MCPServer: "int", MCPTool: "int_only", Capabilities: []string{"mcp.call"}},
		},
	}
	p, err := srv.plugins.Register(ctx, m)
	require.NoError(t, err)
	_, err = srv.plugins.Enable(ctx, p.ID)
	require.NoError(t, err)
	require.NoError(t, srv.LoadEnabledPlugins(ctx))
	require.Len(t, srv.pluginTools, 4)
	assert.True(t, fake.listed["exa"] && fake.listed["int"], "both servers must be discovered")

	// 同名 "search" 在两 server 的只读标注相反；审批与 Access 必须按目标 server 独立推导。
	byName := map[string]aiTool{}
	for _, tool := range srv.pluginTools {
		byName[tool.Name] = tool
	}
	assert.True(t, byName["plugin_exa_search"].NeedApproval)
	assert.Equal(t, toolAccessWrite, byName["plugin_exa_search"].Access)
	assert.False(t, byName["plugin_int_search"].NeedApproval)
	assert.Equal(t, toolAccessRead, byName["plugin_int_search"].Access)
	assert.False(t, byName["plugin_exa_only"].NeedApproval, "exa_only ReadOnlyHint=true")
	assert.True(t, byName["plugin_int_only"].NeedApproval)

	// 非首服务器工具的 Exec 必须路由到目标 server/tool。
	ictx := newS5IrisCtx(t, srv)
	res := byName["plugin_int_only"].Exec(srv, ictx, map[string]any{"q": "x"})
	assert.Equal(t, map[string]any{"result": "ok"}, res)
	require.Len(t, fake.calls, 1)
	assert.Equal(t, "int", fake.calls[0].server)
	assert.Equal(t, "int_only", fake.calls[0].tool)
}

type multiServerFakeMCP struct {
	listed map[string]bool
	calls  []webFakeCall
}

func (f *multiServerFakeMCP) Name() string { return "fake" }
func (f *multiServerFakeMCP) ListTools(_ context.Context, server string) ([]capability.MCPTool, error) {
	f.listed[server] = true
	switch server {
	case "exa":
		return []capability.MCPTool{
			{Name: "search", Annotations: capability.MCPAnnotations{ReadOnlyHint: false}},
			{Name: "exa_only", Annotations: capability.MCPAnnotations{ReadOnlyHint: true}},
		}, nil
	case "int":
		return []capability.MCPTool{
			{Name: "search", Annotations: capability.MCPAnnotations{ReadOnlyHint: true}},
			{Name: "int_only", Annotations: capability.MCPAnnotations{ReadOnlyHint: false}},
		}, nil
	}
	return nil, nil
}
func (f *multiServerFakeMCP) Call(_ context.Context, server, tool string, args map[string]any) (string, error) {
	f.calls = append(f.calls, webFakeCall{server: server, tool: tool, args: args})
	return "ok", nil
}
