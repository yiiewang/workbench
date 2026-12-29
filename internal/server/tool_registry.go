package server

// tools 体系规范化（stage12-0 / 12-0a）：
//   - aiTool 元数据只做分类/Profile 过滤，NeedApproval 保持现状授权语义，不由 Access 推导；
//   - toolCatalog 是唯一目录：模型可见可执行工具（Ordered）与内部执行器描述（Internal）分离；
//   - 别名/Profile/授权判定集中在此，调用方只读消费，不改变既有工具行为。

import (
	"context"
	"crypto/sha1"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/kataras/iris/v12"
	"github.com/yiiewang/workbench/internal/pipeline"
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
	toolSourcePlugin    toolSource = "plugin"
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
	s.pluginMu.Lock()
	pluginTools := append([]aiTool{}, s.pluginTools...)
	s.pluginMu.Unlock()
	raw := make([]aiTool, 0, len(aiTools)+3+len(s.mcpTools)+len(pluginTools))
	raw = append(raw, aiTools...)
	raw = append(raw, pipelineTool(), runJobTool())
	if code := s.codeTool(); code != nil {
		raw = append(raw, *code)
	}
	raw = append(raw, s.mcpTools...)
	raw = append(raw, pluginTools...)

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

const maxToolCompositionDepth = 4

// toolGrant 12-0b：不可变快照（maps/slices 只读派生，不原地修改）。
// AllowWrite 仅用于 12-0a 兼容调用方；AllowTools/AllowEntries 非 nil 时以集合为准。
type toolGrant struct {
	Profile       string
	AllowWrite    []string
	AllowTools    map[string]bool // 写/执行静态预授权集合（12-0b）
	AllowEntries  map[string]bool // api/、email: 精确字符串集合（12-0b）
	AllowedTools  map[string]bool // 模型可调用全集（nil = 不限制，兼容 12-0a/12-0b；非 nil 时未列入一律 Deny）
	AllowApproval bool
	Stack         []string
	Depth         int
}

type toolAuthDecision int

const (
	toolAuthAllow toolAuthDecision = iota
	toolAuthNeedApproval
	toolAuthDeny
)

// authorizeTool 授权判定：以 NeedApproval 为准（与现状一致），Access 不参与授权。
// 12-0b：AllowTools 非 nil 时按集合精确判定（嵌套/作用域 grant），否则回退 12-0a 的 AllowWrite 展开。
func (s *Server) authorizeTool(tool aiTool, grant toolGrant) (toolAuthDecision, string) {
	if tool.Access == toolAccessInference {
		return toolAuthDeny, fmt.Sprintf("tool %q is internal and cannot be invoked", tool.Name)
	}
	if grant.AllowedTools != nil && !grant.AllowedTools[tool.Name] {
		return toolAuthDeny, fmt.Sprintf("tool %q is not allowed in current profile", tool.Name)
	}
	if !tool.NeedApproval {
		return toolAuthAllow, ""
	}
	allowed := false
	if grant.AllowTools != nil {
		allowed = grant.AllowTools[tool.Name]
	} else {
		allowed = s.allowWriteAllows(grant.AllowWrite, tool.Name)
	}
	if allowed {
		return toolAuthAllow, ""
	}
	if grant.AllowApproval {
		return toolAuthNeedApproval, ""
	}
	return toolAuthDeny, fmt.Sprintf("write tool %q must be listed in allowWrite", tool.Name)
}

func cloneBoolMap(in map[string]bool) map[string]bool {
	if in == nil {
		return nil
	}
	out := make(map[string]bool, len(in))
	for k, v := range in {
		if v {
			out[k] = true
		}
	}
	return out
}

func cloneToolGrant(g toolGrant) toolGrant {
	g.AllowWrite = append([]string(nil), g.AllowWrite...)
	g.AllowTools = cloneBoolMap(g.AllowTools)
	g.AllowEntries = cloneBoolMap(g.AllowEntries)
	g.AllowedTools = cloneBoolMap(g.AllowedTools)
	g.Stack = append([]string(nil), g.Stack...)
	return g
}

func intersectBoolMaps(a, b map[string]bool) map[string]bool {
	out := map[string]bool{}
	for k := range a {
		if b[k] {
			out[k] = true
		}
	}
	return out
}

// splitAllowWrite 把原始 allowWrite 列表拆成：
//   - tools：工具名/别名经 expandToolAliases 展开后的具体工具集合；
//   - entries：非工具项 api/<path>、email:<地址> 的精确字符串集合。
func (s *Server) splitAllowWrite(allow []string) (map[string]bool, map[string]bool) {
	tools := map[string]bool{}
	entries := map[string]bool{}
	var toolTokens []string
	for _, raw := range allow {
		t := strings.TrimSpace(raw)
		if t == "" {
			continue
		}
		if strings.HasPrefix(t, "api/") || strings.HasPrefix(t, "email:") {
			entries[t] = true
			continue
		}
		toolTokens = append(toolTokens, t)
	}
	for _, name := range s.expandToolAliases(toolTokens) {
		if strings.HasPrefix(name, "api/") || strings.HasPrefix(name, "email:") {
			entries[name] = true
			continue
		}
		tools[name] = true
	}
	return tools, entries
}

// toolStepGrant 供定义自身的 tool/<name> 与 api/<path> 步骤：只含 def.AllowWrite（不含 llm 步 with.tools）。
func (s *Server) toolStepGrant(def pipeline.Definition) toolGrant {
	tools, entries := s.splitAllowWrite(def.AllowWrite)
	return toolGrant{Profile: "pipeline", AllowTools: tools, AllowEntries: entries}
}

// llmStepGrant 仅供定义自身的某一个 llm 步 agent：def.AllowWrite 工具项 ∪ 该步 with.tools。
func (s *Server) llmStepGrant(def pipeline.Definition, stepTools []string) toolGrant {
	tools, entries := s.splitAllowWrite(def.AllowWrite)
	stepAllowTools, _ := s.splitAllowWrite(stepTools)
	for name := range stepAllowTools {
		tools[name] = true
	}
	return toolGrant{Profile: "pipeline", AllowTools: tools, AllowEntries: entries}
}

// restrictGrant 嵌套模式：子定义的作用域 grant 与父 grant 取交集（不可提权）。
func (s *Server) restrictGrant(ceiling toolGrant, scope toolGrant) toolGrant {
	return toolGrant{
		Profile:      ceiling.Profile,
		AllowTools:   intersectBoolMaps(ceiling.AllowTools, scope.AllowTools),
		AllowEntries: intersectBoolMaps(ceiling.AllowEntries, scope.AllowEntries),
	}
}

func grantAllowList(g toolGrant) []string {
	out := make([]string, 0, len(g.AllowTools)+len(g.AllowEntries))
	for name := range g.AllowTools {
		out = append(out, name)
	}
	for entry := range g.AllowEntries {
		out = append(out, entry)
	}
	return out
}

func grantAllowEntryList(g toolGrant) []string {
	out := make([]string, 0, len(g.AllowEntries))
	for entry := range g.AllowEntries {
		out = append(out, entry)
	}
	return out
}

// enterComposite 进入子复合工具前检查循环与深度，返回压栈后的新 grant（不改父 grant）。
func (s *Server) enterComposite(parent toolGrant, id string) (toolGrant, error) {
	if containsString(parent.Stack, id) {
		chain := append(append([]string(nil), parent.Stack...), id)
		return toolGrant{}, fmt.Errorf("composite cycle detected: %s", strings.Join(chain, " -> "))
	}
	nextDepth := parent.Depth + 1
	if nextDepth > maxToolCompositionDepth {
		return toolGrant{}, fmt.Errorf("composite depth limit exceeded (%d)", maxToolCompositionDepth)
	}
	child := cloneToolGrant(parent)
	child.Stack = append(append([]string(nil), parent.Stack...), id)
	child.Depth = nextDepth
	child.AllowApproval = false
	return child, nil
}

func definitionFingerprint(def pipeline.Definition) string {
	raw, _ := json.Marshal(def)
	sum := sha1.Sum(raw)
	return fmt.Sprintf("%x", sum[:])
}

// ---- 执行上下文（不可变值传递，不放入共享 pipeline.RunContext） ----

type toolGrantCtxKey struct{}

func withToolGrant(ctx context.Context, g toolGrant) context.Context {
	return context.WithValue(ctx, toolGrantCtxKey{}, g)
}

func toolGrantFromContext(ctx context.Context) (toolGrant, bool) {
	if ctx == nil {
		return toolGrant{}, false
	}
	g, ok := ctx.Value(toolGrantCtxKey{}).(toolGrant)
	return g, ok
}

type pipelineExecState struct {
	rootDef     bool
	ceiling     *toolGrant // 嵌套模式：父 grant（与定义作用域取交集）；rootDef 时为 nil
	stack       []string
	depth       int
	profile     string
	agentPrefix string // llm 步 agent 标识前缀：pipeline:<fp> 或 job:<id>
}

type pipelineExecCtxKey struct{}

func withPipelineExecState(ctx context.Context, st pipelineExecState) context.Context {
	return context.WithValue(ctx, pipelineExecCtxKey{}, st)
}

func pipelineExecStateFromContext(ctx context.Context) (pipelineExecState, bool) {
	if ctx == nil {
		return pipelineExecState{}, false
	}
	st, ok := ctx.Value(pipelineExecCtxKey{}).(pipelineExecState)
	return st, ok
}

const (
	irisKeyToolGrant     = "toolGrant"
	irisKeyRootComposite = "toolRootComposite"
)

func currentToolGrantFromIris(ctx iris.Context) (toolGrant, bool) {
	if ctx == nil {
		return toolGrant{}, false
	}
	if v := ctx.Values().Get(irisKeyToolGrant); v != nil {
		if g, ok := v.(toolGrant); ok {
			if isZeroToolGrant(g) {
				return toolGrant{}, false
			}
			return g, true
		}
	}
	if ctx.Request() != nil {
		if g, ok := toolGrantFromContext(ctx.Request().Context()); ok && !isZeroToolGrant(g) {
			return g, true
		}
	}
	return toolGrant{}, false
}

// isZeroToolGrant 零值/清理后的 grant 视为不存在：execChatTool 清理后普通 chat 回退根 grant。
func isZeroToolGrant(g toolGrant) bool {
	return g.Profile == "" && g.AllowWrite == nil && g.AllowTools == nil && g.AllowEntries == nil &&
		g.AllowedTools == nil && !g.AllowApproval && len(g.Stack) == 0 && g.Depth == 0
}

func isRootCompositeFromIris(ctx iris.Context) bool {
	if ctx == nil {
		return false
	}
	v, _ := ctx.Values().Get(irisKeyRootComposite).(bool)
	return v
}
