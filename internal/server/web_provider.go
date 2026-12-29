package server

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"github.com/yiiewang/workbench/internal/capability"
)

// webMCPProvider 通过只读 MCP 检索/抓取工具实现 capability.Web（opt-in）。
type webMCPProvider struct {
	s *Server
}

func (p *webMCPProvider) Name() string { return "mcp" }

type webCandidate struct {
	server string
	tool   string
}

func (p *webMCPProvider) discover(ctx context.Context, keyword string) (webCandidate, error) {
	if p.s == nil || p.s.cfg == nil {
		return webCandidate{}, capability.ErrWebUnavailable
	}
	mcpCap := p.s.capabilities().MCP()
	if mcpCap == nil {
		return webCandidate{}, capability.ErrWebUnavailable
	}
	for _, cfg := range p.s.cfg.AI.MCP.Servers {
		if cfg.Name == "" || cfg.URL == "" {
			continue
		}
		tools, err := mcpCap.ListTools(ctx, cfg.Name)
		if err != nil {
			slog.Warn("web provider: skip unavailable mcp server", "server", cfg.Name, "err", err)
			continue
		}
		for _, t := range tools {
			if !strings.Contains(t.Name, keyword) {
				continue
			}
			if !cfg.ReadOnly && !t.Annotations.ReadOnlyHint {
				continue
			}
			return webCandidate{server: cfg.Name, tool: t.Name}, nil
		}
	}
	return webCandidate{}, capability.ErrWebUnavailable
}

func (p *webMCPProvider) Search(ctx context.Context, req capability.WebSearchRequest) ([]capability.WebResult, error) {
	if strings.TrimSpace(req.Query) == "" {
		return nil, errors.New("web search query is required")
	}
	cand, err := p.discover(ctx, "search")
	if err != nil {
		return nil, err
	}
	args := map[string]any{"query": req.Query}
	if req.TopK > 0 {
		args["topK"] = req.TopK
	}
	text, err := p.s.capabilities().MCP().Call(ctx, cand.server, cand.tool, args)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(text) == "" {
		return []capability.WebResult{}, nil
	}
	return []capability.WebResult{{Snippet: text}}, nil
}

func (p *webMCPProvider) Fetch(ctx context.Context, req capability.WebFetchRequest) (capability.WebFetchResult, error) {
	if strings.TrimSpace(req.URL) == "" {
		return capability.WebFetchResult{}, errors.New("web fetch url is required")
	}
	cand, err := p.discover(ctx, "fetch")
	if err != nil {
		return capability.WebFetchResult{}, err
	}
	text, err := p.s.capabilities().MCP().Call(ctx, cand.server, cand.tool, map[string]any{"url": req.URL})
	if err != nil {
		return capability.WebFetchResult{}, err
	}
	return capability.WebFetchResult{URL: req.URL, Content: text}, nil
}
