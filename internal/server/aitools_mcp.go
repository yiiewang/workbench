package server

// MCP 外部工具桥接：启动时把各服务的 tools/list 转成与内置 aiTools 同构的
// 静态表，调用时经同一 execAITool 链路执行；审批策略见 mcpToolNeedsApproval。
// 不维护会话状态（每次 tools/call 独立 POST）。

import (
	"context"
	"fmt"
	"log/slog"
	"regexp"
	"time"

	"github.com/kataras/iris/v12"
	"github.com/yiiewang/workbench/internal/mcpclient"
)

// mcpInitTimeout 单个 MCP 服务握手 + 拉取工具列表的超时
const mcpInitTimeout = 10 * time.Second

// mcpInvalidName 函数名合法字符之外的字符统一替换为下划线
var mcpInvalidName = regexp.MustCompile(`[^a-zA-Z0-9_-]`)

// mcpToolName 外部工具命名空间：mcp_<server>_<tool>，避免与内置工具冲突
func mcpToolName(server, tool string) string {
	clean := func(s string) string { return mcpInvalidName.ReplaceAllString(s, "_") }
	return "mcp_" + clean(server) + "_" + clean(tool)
}

// mcpToolNeedsApproval 外部工具审批策略：配置声明整服务只读，或工具在
// tools/list 里自带 readOnlyHint=true 时免逐次确认；其余一律先问用户
// （MCP 服务可能有副作用，不能凭工具名猜）。
func mcpToolNeedsApproval(readOnly bool, ann mcpclient.ToolAnnotations) bool {
	return !readOnly && !ann.ReadOnlyHint
}

// allTools 返回模型可执行工具序列（由 toolCatalog 统一产出，顺序与旧实现一致）
func (s *Server) allTools() []aiTool {
	return s.toolCatalog().Ordered
}

// aiToolByName 按名称查找可执行工具（仅 Ordered，不含内部描述；语义同旧实现先到先得）
func (s *Server) aiToolByName(name string) *aiTool {
	tool, ok := s.toolCatalog().ByName[name]
	if !ok {
		return nil
	}
	return &tool
}

// initMCPTools 启动时逐个服务握手 + tools/list（经 MCP Provider），转成静态工具表。
// 配置缺 name/url 或重名直接报错；服务不可达只记日志并跳过，不影响 AI 主流程。
func (s *Server) initMCPTools() error {
	mcpCap := s.capabilities().MCP()
	if mcpCap == nil {
		return fmt.Errorf("mcp capability not available")
	}
	seenNames := make(map[string]bool, len(s.cfg.AI.MCP.Servers))
	for _, cfg := range s.cfg.AI.MCP.Servers {
		if cfg.Name == "" || cfg.URL == "" {
			return fmt.Errorf("ai.mcp.servers: name and url are required")
		}
		if seenNames[cfg.Name] {
			return fmt.Errorf("ai.mcp.servers: duplicate name %q", cfg.Name)
		}
		seenNames[cfg.Name] = true
		ctx, cancel := context.WithTimeout(context.Background(), mcpInitTimeout)
		tools, err := mcpCap.ListTools(ctx, cfg.Name)
		cancel()
		if err != nil {
			slog.Warn("mcp server unavailable, skip", "name", cfg.Name, "err", err)
			continue
		}
		for _, t := range tools {
			params := t.InputSchema
			if params == nil {
				params = map[string]any{"type": "object", "properties": map[string]any{}}
			}
			s.mcpTools = append(s.mcpTools, aiTool{
				Name:         mcpToolName(cfg.Name, t.Name),
				Desc:         "[MCP: " + cfg.Name + "] " + t.Description,
				Params:       params,
				Exec:         mcpToolExec(cfg.Name, t.Name),
				NeedApproval: mcpToolNeedsApproval(cfg.ReadOnly, mcpclient.ToolAnnotations{ReadOnlyHint: t.Annotations.ReadOnlyHint}),
			})
		}
		slog.Info("mcp server tools loaded", "name", cfg.Name, "tools", len(tools))
	}
	return nil
}

// mcpToolExec 把 tools/call 包装成内置工具执行器；结果以 {"result": text}
// 回传模型，沿用现有 32KB 结果限长。
func mcpToolExec(serverName, tool string) func(*Server, iris.Context, map[string]any) any {
	return func(s *Server, ctx iris.Context, args map[string]any) any {
		mcpCap := s.capabilities().MCP()
		if mcpCap == nil {
			return map[string]any{"error": "mcp capability not available"}
		}
		text, err := mcpCap.Call(ctx.Request().Context(), serverName, tool, args)
		if err != nil {
			return map[string]any{"error": err.Error()}
		}
		return map[string]any{"result": text}
	}
}
