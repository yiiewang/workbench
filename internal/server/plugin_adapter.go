package server

import (
	"context"
	"log/slog"

	"github.com/yiiewang/workbench/internal/capability"
	"github.com/yiiewang/workbench/internal/config"
	"github.com/yiiewang/workbench/internal/core"
	"github.com/yiiewang/workbench/internal/db"
	"github.com/yiiewang/workbench/internal/mcpclient"
	"github.com/yiiewang/workbench/internal/plugin"
)

type pluginBinding struct {
	ID    string
	Name  string
	Tools []aiTool
}

func newPluginService(s *Server) *plugin.Service {
	if s == nil || s.db == nil {
		return nil
	}
	return plugin.NewService(db.NewPluginStore(s.db), true)
}

func (s *Server) registerPluginCloser(app *core.App) {
	if app == nil {
		return
	}
	app.OnClose(func(context.Context) error {
		s.UnloadAllPlugins()
		return nil
	})
}

// LoadEnabledPlugins 按全局 (0,0) 作用域加载启用插件；单插件失败隔离，不阻塞启动。
func (s *Server) LoadEnabledPlugins(ctx context.Context) error {
	if s == nil || s.plugins == nil || s.cfg == nil {
		return plugin.ErrDisabled
	}
	items, err := s.plugins.ListByStatus(ctx, "enabled")
	if err != nil {
		return err
	}
	mcpCap := s.capabilities().MCP()
	known := s.toolCatalog().ByName
	for _, p := range items {
		if err := plugin.VerifyChecksum(p); err != nil {
			s.markPluginFailed(ctx, p, err.Error())
			continue
		}
		m, err := p.Manifest()
		if err != nil || plugin.ValidateManifest(m) != nil {
			s.markPluginFailed(ctx, p, "invalid manifest")
			continue
		}
		if mcpCap == nil {
			s.markPluginFailed(ctx, p, "mcp capability unavailable")
			continue
		}
		byServer := make(map[string]map[string]capability.MCPTool)
		var bound []aiTool
		failed := ""
		for _, spec := range m.Tools {
			specCfg, ok := s.mcpServerConfig(spec.MCPServer)
			if !ok {
				failed = "mcp server unavailable: " + spec.MCPServer
				break
			}
			toolsByName, ok := byServer[specCfg.Name]
			if !ok {
				tools, err := mcpCap.ListTools(ctx, specCfg.Name)
				if err != nil {
					failed = err.Error()
					break
				}
				toolsByName = make(map[string]capability.MCPTool, len(tools))
				for _, t := range tools {
					toolsByName[t.Name] = t
				}
				byServer[specCfg.Name] = toolsByName
			}
			realTool, ok := toolsByName[spec.MCPTool]
			if !ok {
				failed = "mcp tool unavailable: " + spec.MCPTool
				break
			}
			name := "plugin_" + spec.Name
			if _, exists := known[spec.Name]; exists {
				failed = "tool name collision: " + spec.Name
				break
			}
			if _, exists := known[name]; exists {
				failed = "tool name collision: " + name
				break
			}
			needsApproval := mcpToolNeedsApproval(specCfg.ReadOnly, mcpclient.ToolAnnotations{ReadOnlyHint: realTool.Annotations.ReadOnlyHint})
			access := toolAccessRead
			if needsApproval {
				access = toolAccessWrite
			}
			bound = append(bound, aiTool{
				Name: name, Desc: "[plugin: " + p.Name + "] " + spec.Description,
				Params: spec.InputSchema, Exec: mcpToolExec(specCfg.Name, realTool.Name),
				NeedApproval: needsApproval,
				Kind:         toolKindPrimitive, Access: access, Capabilities: spec.Capabilities,
				Source: toolSourcePlugin,
			})
		}
		if failed != "" {
			s.markPluginFailed(ctx, p, failed)
			continue
		}
		s.pluginMu.Lock()
		s.pluginTools = append(s.pluginTools, bound...)
		s.pluginBindings = append(s.pluginBindings, pluginBinding{ID: p.ID, Name: p.Name, Tools: bound})
		s.pluginMu.Unlock()
		for _, t := range bound {
			known[t.Name] = t
		}
	}
	return nil
}

func (s *Server) markPluginFailed(ctx context.Context, p plugin.Plugin, reason string) {
	slog.Warn("plugin load failed", "plugin", p.Name, "err", reason)
	if _, err := s.plugins.MarkFailed(ctx, p.ID, reason); err != nil {
		slog.Warn("plugin mark failed error", "plugin", p.Name, "err", err)
	}
}

func (s *Server) mcpServerConfig(name string) (config.MCPServerConfig, bool) {
	if s.cfg == nil {
		return config.MCPServerConfig{}, false
	}
	for _, cfg := range s.cfg.AI.MCP.Servers {
		if cfg.Name == name && cfg.URL != "" {
			return cfg, true
		}
	}
	return config.MCPServerConfig{}, false
}

// UnloadPlugin 逆序移除该插件工具绑定，再删库并写 plugin.unloaded；返回是否有绑定被卸载。
func (s *Server) UnloadPlugin(ctx context.Context, id string) (bool, error) {
	s.pluginMu.Lock()
	removed := false
	var kept []aiTool
	for _, binding := range s.pluginBindings {
		if binding.ID == id {
			removed = true
			continue
		}
		kept = append(kept, binding.Tools...)
	}
	bindings := make([]pluginBinding, 0)
	for _, b := range s.pluginBindings {
		if b.ID != id {
			bindings = append(bindings, b)
		}
	}
	s.pluginTools, s.pluginBindings = kept, bindings
	s.pluginMu.Unlock()
	if s.plugins != nil && removed {
		if err := s.plugins.Unload(ctx, id); err != nil {
			return removed, err
		}
	}
	return removed, nil
}

// DisablePlugin 逆序移除内存绑定并更新状态；不删除插件定义。
func (s *Server) DisablePlugin(ctx context.Context, id string) error {
	s.pluginMu.Lock()
	var kept []aiTool
	bindings := make([]pluginBinding, 0)
	for _, b := range s.pluginBindings {
		if b.ID != id {
			kept = append(kept, b.Tools...)
			bindings = append(bindings, b)
		}
	}
	s.pluginTools, s.pluginBindings = kept, bindings
	s.pluginMu.Unlock()
	if s.plugins != nil {
		_, err := s.plugins.Disable(ctx, id)
		return err
	}
	return plugin.ErrDisabled
}

// UnloadAllPlugins 逆序清空内存绑定（供 App.Close 调用，不修改 DB）。
func (s *Server) UnloadAllPlugins() {
	s.pluginMu.Lock()
	defer s.pluginMu.Unlock()
	for i := len(s.pluginBindings) - 1; i >= 0; i-- {
		s.pluginTools = append(s.pluginTools[:0], s.pluginTools[:len(s.pluginTools)-len(s.pluginBindings[i].Tools)]...)
	}
	s.pluginBindings = nil
}
