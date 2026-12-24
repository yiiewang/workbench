package server

// tools 体系规范化（stage12-0 / 12-0a）：
//   - aiTool 元数据只做分类/Profile 过滤，NeedApproval 保持现状授权语义，不由 Access 推导；
//   - toolCatalog 是唯一目录：模型可见可执行工具（Ordered）与内部执行器描述（Internal）分离；
//   - 别名/Profile/授权判定集中在此，调用方只读消费，不改变既有工具行为。

import (
	"fmt"
	"strings"
)

type toolKind string

const (
	toolKindPrimitive toolKind = "primitive"
	toolKindComposite toolKind = "composite"
)

type toolAccess string

const (
	toolAccessRead      toolAccess = "read"
	toolAccessWrite     toolAccess = "write"
	toolAccessExecute   toolAccess = "execute"
	toolAccessInference toolAccess = "inference"
)

type toolSource string

const (
	toolSourceBuiltin   toolSource = "builtin"
	toolSourceSynthetic toolSource = "synthetic"
	toolSourceSandbox   toolSource = "sandbox"
	toolSourceMCP       toolSource = "mcp"
)

// toolDescriptor 内部执行器描述（llm / agent 等）：仅元数据，不是可执行工具，
// 不进入 Ordered / ByName / 模型 payload / Profile。
type toolDescriptor struct {
	Name         string
	Desc         string
	Kind         toolKind
	Access       toolAccess
	Group        string
	Capabilities []string
}

type toolMeta struct {
	Kind         toolKind
	Group        string
	Access       toolAccess
	Source       toolSource
	Capabilities []string
}

// toolMetaByName 内置/合成工具的元数据基线（与设计 §3.1 表一一对应）。
var toolMetaByName = map[string]toolMeta{
	"list_dir":       {Kind: toolKindPrimitive, Group: "files", Access: toolAccessRead, Source: toolSourceBuiltin, Capabilities: []string{"files.read"}},
	"read_file":      {Kind: toolKindPrimitive, Group: "files", Access: toolAccessRead, Source: toolSourceBuiltin, Capabilities: []string{"files.read"}},
	"search_files":   {Kind: toolKindPrimitive, Group: "files", Access: toolAccessRead, Source: toolSourceBuiltin, Capabilities: []string{"files.read", "files.search"}},
	"list_tasks":     {Kind: toolKindPrimitive, Group: "tasks", Access: toolAccessRead, Source: toolSourceBuiltin, Capabilities: []string{"tasks.read"}},
	"list_contacts":  {Kind: toolKindPrimitive, Group: "contacts", Access: toolAccessRead, Source: toolSourceBuiltin, Capabilities: []string{"contacts.read"}},
	"create_task":    {Kind: toolKindPrimitive, Group: "tasks", Access: toolAccessWrite, Source: toolSourceBuiltin, Capabilities: []string{"tasks.write"}},
	"write_file":     {Kind: toolKindPrimitive, Group: "files", Access: toolAccessWrite, Source: toolSourceBuiltin, Capabilities: []string{"files.write"}},
	"update_task":    {Kind: toolKindPrimitive, Group: "tasks", Access: toolAccessWrite, Source: toolSourceBuiltin, Capabilities: []string{"tasks.write"}},
	"delete_task":    {Kind: toolKindPrimitive, Group: "tasks", Access: toolAccessWrite, Source: toolSourceBuiltin, Capabilities: []string{"tasks.write"}},
	"list_events":    {Kind: toolKindPrimitive, Group: "events", Access: toolAccessRead, Source: toolSourceBuiltin, Capabilities: []string{"events.read"}},
	"list_jobs":      {Kind: toolKindPrimitive, Group: "jobs", Access: toolAccessRead, Source: toolSourceBuiltin, Capabilities: []string{"jobs.read"}},
	"create_job":     {Kind: toolKindPrimitive, Group: "jobs", Access: toolAccessWrite, Source: toolSourceBuiltin, Capabilities: []string{"jobs.write"}},
	"update_job":     {Kind: toolKindPrimitive, Group: "jobs", Access: toolAccessWrite, Source: toolSourceBuiltin, Capabilities: []string{"jobs.write"}},
	"delete_job":     {Kind: toolKindPrimitive, Group: "jobs", Access: toolAccessWrite, Source: toolSourceBuiltin, Capabilities: []string{"jobs.write"}},
	"notify_user":    {Kind: toolKindPrimitive, Group: "notify", Access: toolAccessWrite, Source: toolSourceBuiltin, Capabilities: []string{"notify.write"}},
	"send_email":     {Kind: toolKindPrimitive, Group: "notify", Access: toolAccessWrite, Source: toolSourceBuiltin, Capabilities: []string{"notify.write", "email.send"}},
	"reindex_files":  {Kind: toolKindPrimitive, Group: "index", Access: toolAccessWrite, Source: toolSourceBuiltin, Capabilities: []string{"index.write"}},
	"reindex_status": {Kind: toolKindPrimitive, Group: "index", Access: toolAccessRead, Source: toolSourceBuiltin, Capabilities: []string{"index.read"}},
	"query_activity": {Kind: toolKindPrimitive, Group: "activity", Access: toolAccessRead, Source: toolSourceBuiltin, Capabilities: []string{"activity.read"}},
	"remember":       {Kind: toolKindPrimitive, Group: "memory", Access: toolAccessWrite, Source: toolSourceBuiltin, Capabilities: []string{"memory.write"}},
	"update_memory":  {Kind: toolKindPrimitive, Group: "memory", Access: toolAccessWrite, Source: toolSourceBuiltin, Capabilities: []string{"memory.write"}},
	"recall":         {Kind: toolKindPrimitive, Group: "memory", Access: toolAccessRead, Source: toolSourceBuiltin, Capabilities: []string{"memory.read"}},
	"forget":         {Kind: toolKindPrimitive, Group: "memory", Access: toolAccessWrite, Source: toolSourceBuiltin, Capabilities: []string{"memory.write"}},
	"run_pipeline":   {Kind: toolKindComposite, Group: "agent", Access: toolAccessExecute, Source: toolSourceSynthetic, Capabilities: []string{"pipeline"}},
	"run_job":        {Kind: toolKindComposite, Group: "agent", Access: toolAccessExecute, Source: toolSourceSynthetic, Capabilities: []string{"job"}},
	"run_code":       {Kind: toolKindPrimitive, Group: "sandbox", Access: toolAccessExecute, Source: toolSourceSandbox, Capabilities: []string{"sandbox"}},
	"update_state":   {Kind: toolKindPrimitive, Group: "agent", Access: toolAccessWrite, Source: toolSourceSynthetic, Capabilities: []string{"agent.state"}},
}

// normalizeTool 仅补缺省元数据，不修改 NeedApproval 与既有行为字段。
func normalizeTool(tool aiTool) aiTool {
	if meta, ok := toolMetaByName[tool.Name]; ok {
		if tool.Kind == "" {
			tool.Kind = meta.Kind
		}
		if tool.Group == "" {
			tool.Group = meta.Group
		}
		if tool.Access == "" {
			tool.Access = meta.Access
		}
		if tool.Source == "" {
			tool.Source = meta.Source
		}
		if len(tool.Capabilities) == 0 {
			tool.Capabilities = append([]string(nil), meta.Capabilities...)
		}
	}

	// 兼容测试直接注入的 MCP 工具（未走 initMCPTools）：按旧规则补元数据。
	if strings.HasPrefix(tool.Name, "mcp_") {
		if tool.Source == "" {
			tool.Source = toolSourceMCP
		}
		if tool.Group == "" {
			tool.Group = "mcp"
		}
		if strings.Contains(tool.Name, "search") && !containsString(tool.Capabilities, "web.search") {
			tool.Capabilities = append(tool.Capabilities, "web.search")
		}
	}

	if tool.Kind == "" {
		tool.Kind = toolKindPrimitive
	}
	if tool.Access == "" {
		if tool.NeedApproval {
			tool.Access = toolAccessWrite
		} else {
			tool.Access = toolAccessRead
		}
	}
	if tool.Group == "" {
		tool.Group = "other"
	}
	if tool.Source == "" {
		tool.Source = toolSourceBuiltin
	}
	if len(tool.Capabilities) > 1 {
		seen := make(map[string]bool, len(tool.Capabilities))
		out := make([]string, 0, len(tool.Capabilities))
		for _, c := range tool.Capabilities {
			if c == "" || seen[c] {
				continue
			}
			seen[c] = true
			out = append(out, c)
		}
		tool.Capabilities = out
	}
	return tool
}

func internalToolDescriptors() map[string]toolDescriptor {
	return map[string]toolDescriptor{
		"llm": {
			Name:         "llm",
			Desc:         "内部推理原语：只生成文本，不自主调用工具",
			Kind:         toolKindPrimitive,
			Access:       toolAccessInference,
			Group:        "model",
			Capabilities: []string{"llm"},
		},
		"agent": {
			Name:         "agent",
			Desc:         "复合执行器：llm + 工具集循环（AIChat 核心 / 任务 llm 步 / 邮件建议共用）",
			Kind:         toolKindComposite,
			Access:       toolAccessRead,
			Group:        "agent",
			Capabilities: []string{"agent"},
		},
	}
}

type toolCatalogView struct {
	Ordered  []aiTool
	ByName   map[string]aiTool
	Internal map[string]toolDescriptor
}

// toolCatalog 每次按当前 Server 状态重建，顺序与旧 allTools() 完全一致。
func (s *Server) toolCatalog() toolCatalogView {
	raw := make([]aiTool, 0, len(aiTools)+3+len(s.mcpTools))
	raw = append(raw, aiTools...)
	raw = append(raw, pipelineTool(), runJobTool())
	if code := s.codeTool(); code != nil {
		raw = append(raw, *code)
	}
	raw = append(raw, s.mcpTools...)

	ordered := make([]aiTool, 0, len(raw))
	byName := make(map[string]aiTool, len(raw))
	for _, tool := range raw {
		nt := normalizeTool(tool)
		ordered = append(ordered, nt)
		if _, exists := byName[nt.Name]; !exists {
			byName[nt.Name] = nt
		}
	}
	return toolCatalogView{Ordered: ordered, ByName: byName, Internal: internalToolDescriptors()}
}

// toolAliasSpec 声明式别名：按能力（Capabilities）或精确名称展开。
type toolAliasSpec struct {
	Capabilities []string
	Names        []string
}

var toolAliases = map[string]toolAliasSpec{
	toolAliasWebSearch: {Capabilities: []string{"web.search"}},
	toolAliasFiles:     {Names: []string{"read_file", "write_file", "search_files", "list_dir"}},
	toolAliasSandbox:   {Names: []string{"run_code"}},
}

type toolProfile struct {
	AllowAccess  map[toolAccess]bool
	Sources      []string
	Groups       []string
	Capabilities []string
}

var toolProfiles = map[string]toolProfile{
	"chat": {
		AllowAccess: map[toolAccess]bool{
			toolAccessRead:    true,
			toolAccessWrite:   true,
			toolAccessExecute: true,
		},
	},
	"pet": {
		AllowAccess:  map[toolAccess]bool{toolAccessRead: true},
		Groups:       []string{"files", "tasks", "jobs", "memory", "activity"},
		Capabilities: []string{"web.search"},
	},
	"mail_advice": {
		AllowAccess:  map[toolAccess]bool{toolAccessRead: true, toolAccessWrite: true},
		Sources:      []string{string(toolSourceMCP)},
		Capabilities: []string{"web.search"},
	},
}

// toolsForProfile 精确语义：
// AllowAccess 与 Sources 为硬约束；Groups / Capabilities 为选择集（各自内部 OR，二者之间 OR，
// 均为空表示全选）。
func (s *Server) toolsForProfile(name string) []aiTool {
	profile, ok := toolProfiles[name]
	if !ok {
		return nil
	}
	catalog := s.toolCatalog()
	out := make([]aiTool, 0, len(catalog.Ordered))
	for _, tool := range catalog.Ordered {
		if !profile.AllowAccess[tool.Access] {
			continue
		}
		if len(profile.Sources) > 0 && !containsString(profile.Sources, string(tool.Source)) {
			continue
		}
		if len(profile.Groups) > 0 || len(profile.Capabilities) > 0 {
			selected := false
			if len(profile.Groups) > 0 && containsString(profile.Groups, tool.Group) {
				selected = true
			}
			if !selected && len(profile.Capabilities) > 0 {
				for _, c := range tool.Capabilities {
					if containsString(profile.Capabilities, c) {
						selected = true
						break
					}
				}
			}
			if !selected {
				continue
			}
		}
		out = append(out, tool)
	}
	return out
}

// toolsByNames 按输入名单顺序从目录取工具（跳过不存在），等价旧 scheduledAgentTools 过滤。
func (s *Server) toolsByNames(names []string) []aiTool {
	if len(names) == 0 {
		return nil
	}
	catalog := s.toolCatalog()
	out := make([]aiTool, 0, len(names))
	for _, name := range names {
		if tool, ok := catalog.ByName[name]; ok {
			out = append(out, tool)
		}
	}
	return out
}

type toolGrant struct {
	AllowWrite    []string
	AllowApproval bool
}

type toolAuthDecision int

const (
	toolAuthAllow toolAuthDecision = iota
	toolAuthNeedApproval
	toolAuthDeny
)

// authorizeTool 12-0a 授权判定：以 NeedApproval 为准（与现状一致），Access 不参与授权。
func (s *Server) authorizeTool(tool aiTool, grant toolGrant) (toolAuthDecision, string) {
	if tool.Access == toolAccessInference {
		return toolAuthDeny, fmt.Sprintf("tool %q is internal and cannot be invoked", tool.Name)
	}
	if !tool.NeedApproval {
		return toolAuthAllow, ""
	}
	if s.allowWriteAllows(grant.AllowWrite, tool.Name) {
		return toolAuthAllow, ""
	}
	if grant.AllowApproval {
		return toolAuthNeedApproval, ""
	}
	return toolAuthDeny, fmt.Sprintf("write tool %q must be listed in allowWrite", tool.Name)
}
