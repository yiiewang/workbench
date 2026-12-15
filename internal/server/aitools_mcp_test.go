package server

import (
	"testing"

	"github.com/yiiewang/workbench/internal/mcpclient"
)

func TestMCPToolName(t *testing.T) {
	if got := mcpToolName("my.server", "read file"); got != "mcp_my_server_read_file" {
		t.Fatalf("name = %q", got)
	}
}

// 审批策略：整服务只读或工具自带 readOnlyHint 时免审批，其余一律要确认
func TestMCPToolNeedsApproval(t *testing.T) {
	if mcpToolNeedsApproval(true, mcpclient.ToolAnnotations{}) {
		t.Fatal("read-only server must skip approval")
	}
	if mcpToolNeedsApproval(false, mcpclient.ToolAnnotations{ReadOnlyHint: true}) {
		t.Fatal("readOnlyHint tool must skip approval")
	}
	if !mcpToolNeedsApproval(false, mcpclient.ToolAnnotations{}) {
		t.Fatal("unknown tool must require approval")
	}
}

func TestMCPToolsMerge(t *testing.T) {
	s := &Server{mcpTools: []aiTool{{
		Name:         "mcp_demo_echo",
		Desc:         "[MCP: demo] echo",
		Params:       map[string]any{"type": "object"},
		NeedApproval: true,
	}}}
	// 需审批的 MCP 工具照常并入注册表（策略见 mcpToolNeedsApproval）
	if tool := s.aiToolByName("mcp_demo_echo"); tool == nil || !tool.NeedApproval {
		t.Fatal("mcp tool missing or approval not required")
	}
	if s.aiToolByName("list_dir") == nil {
		t.Fatal("builtin tool missing")
	}
	if s.aiToolByName("missing") != nil {
		t.Fatal("unknown tool should be nil")
	}
	// +1 = 注入的 MCP demo 工具，+2 = 运行时合成的 pipelineTool() 与 runJobTool()
	if got := len(s.allTools()); got != len(aiTools)+3 {
		t.Fatalf("allTools len = %d, want %d", got, len(aiTools)+3)
	}

	found := false
	for _, p := range aiToolsPayload(s.allTools()) {
		if fn, ok := p["function"].(map[string]any); ok && fn["name"] == "mcp_demo_echo" {
			found = true
		}
	}
	if !found {
		t.Fatal("mcp tool not in tools payload")
	}
}
