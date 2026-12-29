package server

import (
	"fmt"

	"github.com/yiiewang/workbench/internal/capability"
	"github.com/yiiewang/workbench/internal/config"
)

// defaultCapabilityProviders 返回各能力的内置 Provider 名称（web 无默认，S4 仅预留接口）。
func defaultCapabilityProviders() map[string]string {
	return map[string]string{
		capability.NameFS:     "local",
		capability.NameLLM:    "openai_compat",
		capability.NameMCP:    "http",
		capability.NameNotify: "default",
		capability.NameStore:  "workspace",
	}
}

func resolveCapabilityNames(cfg *config.Config) map[string]string {
	names := defaultCapabilityProviders()
	if cfg == nil {
		return names
	}
	resolved := cfg.Capabilities.Resolved()
	names[capability.NameFS] = resolved.FS
	names[capability.NameLLM] = resolved.LLM
	names[capability.NameMCP] = resolved.MCP
	names[capability.NameNotify] = resolved.Notify
	names[capability.NameStore] = resolved.Store
	names[capability.NameWeb] = resolved.Web
	return names
}

func supportedProvider(capName, provider string) bool {
	switch capName {
	case capability.NameFS:
		return provider == "local"
	case capability.NameLLM:
		return provider == "openai_compat"
	case capability.NameMCP:
		return provider == "http"
	case capability.NameNotify:
		return provider == "default"
	case capability.NameStore:
		return provider == "workspace"
	case capability.NameWeb:
		return provider == "" || provider == "mcp"
	default:
		return false
	}
}

// buildCapabilityRegistry 按配置注册内置 Provider；未知 Provider 名返回错误。
func buildCapabilityRegistry(s *Server) (*capability.Registry, error) {
	cfg := (*config.Config)(nil)
	if s != nil {
		cfg = s.cfg
	}
	names := resolveCapabilityNames(cfg)
	reg := capability.NewRegistry()
	order := []string{capability.NameFS, capability.NameLLM, capability.NameMCP, capability.NameNotify, capability.NameStore, capability.NameWeb}
	for _, capName := range order {
		provider := names[capName]
		if !supportedProvider(capName, provider) {
			return nil, fmt.Errorf("capabilities.%s: unsupported provider %q", capName, provider)
		}
		if capName == capability.NameWeb && provider == "" {
			continue // web 默认不注册
		}
		var impl any
		switch capName {
		case capability.NameFS:
			impl = &localFSProvider{s: s}
		case capability.NameLLM:
			impl = &openAICompatLLMProvider{s: s}
		case capability.NameMCP:
			impl = newHTTPMCPProvider(s)
		case capability.NameNotify:
			impl = &defaultNotifyProvider{s: s}
		case capability.NameStore:
			impl = &workspaceStoreProvider{s: s}
		case capability.NameWeb:
			impl = &webMCPProvider{s: s}
		}
		if err := reg.Register(capName, provider, impl); err != nil {
			return nil, err
		}
	}
	return reg, nil
}

// capabilities 返回 Server 的能力注册表；未装配（&Server{} 测试字面量）时按默认名构造临时 Registry。
func (s *Server) capabilities() *capability.Registry {
	if s != nil && s.caps != nil {
		return s.caps
	}
	reg, err := buildCapabilityRegistry(s)
	if err != nil || reg == nil {
		return capability.NewRegistry()
	}
	return reg
}
