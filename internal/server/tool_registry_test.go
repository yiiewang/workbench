package server

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yiiewang/workbench/internal/pipeline"
)

type toolRegistryBaseline struct {
	OrderDefault    []string        `json:"order_default"`
	PayloadDefault  json.RawMessage `json:"payload_default"`
	OrderCodeReady  []string        `json:"order_code_ready"`
	SandboxAlias    []string        `json:"sandbox_alias"`
	OrderWithMCP    []string        `json:"order_with_mcp"`
	PayloadWithMCP  json.RawMessage `json:"payload_with_mcp"`
	AliasMixed      []string        `json:"alias_mixed"`
	AliasWebSearch  []string        `json:"alias_web_search"`
	AliasFiles      []string        `json:"alias_files"`
	AllowWriteFiles bool            `json:"allow_write_files"`
	HasAliasFiles   bool            `json:"has_alias_files"`
	MailAdviceOn    []string        `json:"mail_advice_on"`
	MailAdviceOff   []string        `json:"mail_advice_off"`
}

func loadToolRegistryBaseline(t *testing.T) toolRegistryBaseline {
	t.Helper()
	raw, err := os.ReadFile("testdata/tool_registry_baseline.json")
	require.NoError(t, err)
	var out toolRegistryBaseline
	require.NoError(t, json.Unmarshal(raw, &out))
	return out
}

func toolNames(tools []aiTool) []string {
	out := make([]string, 0, len(tools))
	for _, tool := range tools {
		out = append(out, tool.Name)
	}
	return out
}

func addBaselineMCPTools(srv *Server) {
	srv.mcpTools = append(srv.mcpTools,
		aiTool{Name: "mcp_exa_web_search", Desc: "search-read"},
		aiTool{Name: "mcp_exa_write_search", Desc: "search-write", NeedApproval: true},
		aiTool{Name: "mcp_other_fetch_page", Desc: "fetch"},
		aiTool{Name: "mcp_upper_SEARCH", Desc: "upper"},
	)
}

func TestToolRegistryCatalogBaseline(t *testing.T) {
	base := loadToolRegistryBaseline(t)
	srv, _ := newAIJobSaveTestServer(t)

	require.Equal(t, base.OrderDefault, toolNames(srv.allTools()))
	actualDefault, err := json.Marshal(aiToolsPayload(srv.allTools()))
	require.NoError(t, err)
	require.JSONEq(t, string(base.PayloadDefault), string(actualDefault))

	srv.codeSandbox.ready = true
	require.Equal(t, base.OrderCodeReady, toolNames(srv.allTools()))
	require.Equal(t, base.SandboxAlias, srv.expandToolAliases([]string{"sandbox"}))
	srv.codeSandbox.ready = false

	addBaselineMCPTools(srv)
	require.Equal(t, base.OrderWithMCP, toolNames(srv.allTools()))
	actualMCP, err := json.Marshal(aiToolsPayload(srv.allTools()))
	require.NoError(t, err)
	require.JSONEq(t, string(base.PayloadWithMCP), string(actualMCP))

	catalog := srv.toolCatalog()
	assert.Contains(t, catalog.Internal, "llm")
	assert.Contains(t, catalog.Internal, "agent")
	for _, hidden := range []string{"llm", "agent", "update_state", "missing"} {
		assert.Nil(t, srv.aiToolByName(hidden), "hidden/unknown %q must not be resolvable", hidden)
		assert.NotContains(t, catalog.ByName, hidden)
		assert.NotContains(t, toolNames(catalog.Ordered), hidden)
	}
	runPipeline := catalog.ByName["run_pipeline"]
	assert.Equal(t, toolKindComposite, runPipeline.Kind)
	assert.Equal(t, toolAccessExecute, runPipeline.Access)
	assert.Equal(t, toolSourceSynthetic, runPipeline.Source)
	assert.Equal(t, []string{"pipeline"}, runPipeline.Capabilities)
	assert.Contains(t, toolNames(srv.toolsForProfile("chat")), "run_pipeline")
}

func TestToolRegistryMetadataTable(t *testing.T) {
	type metaWant struct {
		group     string
		access    toolAccess
		approval  bool
		source    toolSource
		caps      []string
		composite bool
	}
	want := map[string]metaWant{
		"list_dir":       {"files", toolAccessRead, false, toolSourceBuiltin, []string{"files.read"}, false},
		"read_file":      {"files", toolAccessRead, false, toolSourceBuiltin, []string{"files.read"}, false},
		"search_files":   {"files", toolAccessRead, false, toolSourceBuiltin, []string{"files.read", "files.search"}, false},
		"list_tasks":     {"tasks", toolAccessRead, false, toolSourceBuiltin, []string{"tasks.read"}, false},
		"list_contacts":  {"contacts", toolAccessRead, false, toolSourceBuiltin, []string{"contacts.read"}, false},
		"create_task":    {"tasks", toolAccessWrite, false, toolSourceBuiltin, []string{"tasks.write"}, false},
		"write_file":     {"files", toolAccessWrite, true, toolSourceBuiltin, []string{"files.write"}, false},
		"update_task":    {"tasks", toolAccessWrite, true, toolSourceBuiltin, []string{"tasks.write"}, false},
		"delete_task":    {"tasks", toolAccessWrite, true, toolSourceBuiltin, []string{"tasks.write"}, false},
		"list_events":    {"events", toolAccessRead, false, toolSourceBuiltin, []string{"events.read"}, false},
		"list_jobs":      {"jobs", toolAccessRead, false, toolSourceBuiltin, []string{"jobs.read"}, false},
		"create_job":     {"jobs", toolAccessWrite, true, toolSourceBuiltin, []string{"jobs.write"}, false},
		"update_job":     {"jobs", toolAccessWrite, true, toolSourceBuiltin, []string{"jobs.write"}, false},
		"delete_job":     {"jobs", toolAccessWrite, true, toolSourceBuiltin, []string{"jobs.write"}, false},
		"notify_user":    {"notify", toolAccessWrite, true, toolSourceBuiltin, []string{"notify.write"}, false},
		"send_email":     {"notify", toolAccessWrite, true, toolSourceBuiltin, []string{"notify.write", "email.send"}, false},
		"reindex_files":  {"index", toolAccessWrite, true, toolSourceBuiltin, []string{"index.write"}, false},
		"reindex_status": {"index", toolAccessRead, false, toolSourceBuiltin, []string{"index.read"}, false},
		"query_activity": {"activity", toolAccessRead, false, toolSourceBuiltin, []string{"activity.read"}, false},
		"remember":       {"memory", toolAccessWrite, false, toolSourceBuiltin, []string{"memory.write"}, false},
		"update_memory":  {"memory", toolAccessWrite, false, toolSourceBuiltin, []string{"memory.write"}, false},
		"recall":         {"memory", toolAccessRead, false, toolSourceBuiltin, []string{"memory.read"}, false},
		"forget":         {"memory", toolAccessWrite, false, toolSourceBuiltin, []string{"memory.write"}, false},
		"run_pipeline":   {"agent", toolAccessExecute, true, toolSourceSynthetic, []string{"pipeline"}, true},
		"run_job":        {"agent", toolAccessExecute, true, toolSourceSynthetic, []string{"job"}, true},
		"run_code":       {"sandbox", toolAccessExecute, true, toolSourceSandbox, []string{"sandbox"}, false},
	}

	srv, _ := newAIJobSaveTestServer(t)
	srv.codeSandbox.ready = true
	seen := map[string]bool{}
	for _, tool := range srv.allTools() {
		w, ok := want[tool.Name]
		if !ok {
			continue
		}
		seen[tool.Name] = true
		assert.Equal(t, w.group, tool.Group, tool.Name)
		assert.Equal(t, w.access, tool.Access, tool.Name)
		assert.Equal(t, w.approval, tool.NeedApproval, tool.Name)
		assert.Equal(t, w.source, tool.Source, tool.Name)
		assert.Equal(t, w.caps, tool.Capabilities, tool.Name)
		if w.composite {
			assert.Equal(t, toolKindComposite, tool.Kind, tool.Name)
		} else {
			assert.Equal(t, toolKindPrimitive, tool.Kind, tool.Name)
		}
	}
	for name := range want {
		assert.True(t, seen[name], "metadata table tool %q missing from Ordered", name)
	}

	// 无审批写工具例外：NeedApproval 保持 false，不被 Access 推导改写。
	for _, name := range []string{"create_task", "remember", "update_memory", "forget"} {
		tool := srv.aiToolByName(name)
		require.NotNil(t, tool, name)
		assert.Equal(t, toolAccessWrite, tool.Access, name)
		assert.False(t, tool.NeedApproval, name)
	}

	updateState := normalizeTool(updateStateTool())
	assert.Equal(t, "agent", updateState.Group)
	assert.Equal(t, toolAccessWrite, updateState.Access)
	assert.False(t, updateState.NeedApproval)
	assert.Equal(t, toolSourceSynthetic, updateState.Source)
	assert.Equal(t, []string{"agent.state"}, updateState.Capabilities)

	// 测试注入的裸 MCP 工具经 normalize 兜底。
	srv.mcpTools = append(srv.mcpTools,
		aiTool{Name: "mcp_exa_web_search", Desc: "read"},
		aiTool{Name: "mcp_exa_write_search", Desc: "write", NeedApproval: true},
		aiTool{Name: "mcp_upper_SEARCH", Desc: "upper"},
		aiTool{Name: "mcp_other_fetch_page", Desc: "fetch"},
	)
	readSearch := srv.aiToolByName("mcp_exa_web_search")
	require.NotNil(t, readSearch)
	assert.Equal(t, toolSourceMCP, readSearch.Source)
	assert.Equal(t, "mcp", readSearch.Group)
	assert.Equal(t, toolAccessRead, readSearch.Access)
	assert.False(t, readSearch.NeedApproval)
	assert.Equal(t, []string{"web.search"}, readSearch.Capabilities)

	writeSearch := srv.aiToolByName("mcp_exa_write_search")
	require.NotNil(t, writeSearch)
	assert.Equal(t, toolAccessWrite, writeSearch.Access)
	assert.True(t, writeSearch.NeedApproval)
	assert.Equal(t, []string{"web.search"}, writeSearch.Capabilities)

	upper := srv.aiToolByName("mcp_upper_SEARCH")
	require.NotNil(t, upper)
	assert.NotContains(t, upper.Capabilities, "web.search")
	fetch := srv.aiToolByName("mcp_other_fetch_page")
	require.NotNil(t, fetch)
	assert.NotContains(t, fetch.Capabilities, "web.search")
}

func TestToolRegistryAliasesBaseline(t *testing.T) {
	base := loadToolRegistryBaseline(t)
	srv, _ := newAIJobSaveTestServer(t)
	addBaselineMCPTools(srv)

	assert.Equal(t, base.AliasFiles, srv.expandToolAliases([]string{"files"}))
	assert.Equal(t, base.AliasWebSearch, srv.expandToolAliases([]string{"web_search"}))
	assert.Equal(t, base.AliasMixed, srv.expandToolAliases([]string{" files ", "read_file", "web_search", "sandbox", "recall", "recall", "no_such_tool", ""}))
	assert.Nil(t, srv.expandToolAliases(nil))
	assert.Equal(t, base.AllowWriteFiles, srv.allowWriteAllows([]string{"files"}, "write_file"))
	assert.Equal(t, base.HasAliasFiles, hasToolAlias([]string{"files"}, "files"))

	// 非只读 MCP search 仍被旧 web_search 规则命中（不区分 Access）。
	assert.ElementsMatch(t, []string{"mcp_exa_web_search", "mcp_exa_write_search"}, srv.expandToolAliases([]string{"web_search"}))
	// 旧规则：mcp_ 前缀 + 区分大小写含 "search" 子串。
	assert.NotContains(t, srv.expandToolAliases([]string{"web_search"}), "mcp_upper_SEARCH")
	assert.NotContains(t, srv.expandToolAliases([]string{"web_search"}), "mcp_other_fetch_page")
}

func TestToolRegistryProfiles(t *testing.T) {
	base := loadToolRegistryBaseline(t)
	srv, _ := newAIJobSaveTestServer(t)
	addBaselineMCPTools(srv)

	require.Equal(t, toolNames(srv.allTools()), toolNames(srv.toolsForProfile("chat")))
	require.Equal(t, []string{
		"list_dir", "read_file", "search_files", "list_tasks", "list_jobs",
		"query_activity", "recall", "mcp_exa_web_search",
	}, toolNames(srv.toolsForProfile("pet")))

	pet := srv.toolsForProfile("pet")
	for _, tool := range pet {
		assert.Equal(t, toolAccessRead, tool.Access, "pet profile must be read-only: %s", tool.Name)
	}
	petNames := toolNames(pet)
	for _, forbidden := range []string{
		"write_file", "create_task", "update_task", "delete_task", "notify_user", "send_email",
		"run_pipeline", "run_job", "run_code", "remember", "update_memory", "forget",
		"mcp_exa_write_search", "update_state",
	} {
		assert.NotContains(t, petNames, forbidden)
	}

	require.Equal(t, base.MailAdviceOn, srv.mailAdviceToolNames())
	off := false
	srv.cfg.Notify.Email.AIAdvice.WebSearch = &off
	assert.Empty(t, srv.mailAdviceToolNames())
	on := true
	srv.cfg.Notify.Email.AIAdvice.WebSearch = &on
	require.Equal(t, base.MailAdviceOn, srv.mailAdviceToolNames())
	require.Equal(t, []string{"mcp_exa_web_search", "mcp_exa_write_search"}, toolNames(srv.toolsForProfile("mail_advice")))

	require.Equal(t, []string{"read_file", "mcp_other_fetch_page"}, toolNames(srv.toolsByNames([]string{"read_file", "mcp_other_fetch_page", "missing"})))
}

func TestToolRegistryAuthorizeMatrix(t *testing.T) {
	srv, _ := newAIJobSaveTestServer(t)
	listDir := srv.aiToolByName("list_dir")
	createTask := srv.aiToolByName("create_task")
	writeFile := srv.aiToolByName("write_file")
	runPipeline := srv.aiToolByName("run_pipeline")
	require.NotNil(t, listDir)
	require.NotNil(t, createTask)
	require.NotNil(t, writeFile)
	require.NotNil(t, runPipeline)

	cases := []struct {
		name      string
		tool      aiTool
		grant     toolGrant
		decision  toolAuthDecision
		wantError string
	}{
		{"read always allowed", *listDir, toolGrant{}, toolAuthAllow, ""},
		{"non-approval write allowed", *createTask, toolGrant{}, toolAuthAllow, ""},
		{"approval tool static allowWrite alias", *writeFile, toolGrant{AllowWrite: []string{"files"}}, toolAuthAllow, ""},
		{"approval tool chat approval", *writeFile, toolGrant{AllowApproval: true}, toolAuthNeedApproval, ""},
		{"approval tool denied", *writeFile, toolGrant{}, toolAuthDeny, `write tool "write_file" must be listed in allowWrite`},
		{"composite execute with allowWrite", *runPipeline, toolGrant{AllowWrite: []string{"run_pipeline"}}, toolAuthAllow, ""},
		{"composite execute denied", *runPipeline, toolGrant{}, toolAuthDeny, `write tool "run_pipeline" must be listed in allowWrite`},
		{"inference internal denied", aiTool{Name: "llm", Access: toolAccessInference}, toolGrant{AllowApproval: true}, toolAuthDeny, `tool "llm" is internal and cannot be invoked`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			decision, reason := srv.authorizeTool(tc.tool, tc.grant)
			assert.Equal(t, tc.decision, decision)
			if tc.wantError == "" {
				assert.Empty(t, reason)
			} else {
				assert.Equal(t, tc.wantError, reason)
			}
		})
	}
}

func TestToolRegistryScheduledAndBlacklist(t *testing.T) {
	srv, _ := newAIJobSaveTestServer(t)

	chatTools := srv.scheduledAgentTools([]string{"query_activity", "missing", "read_file"}, pipeline.NewRunContext(1, 2))
	require.Equal(t, []string{"query_activity", "read_file"}, toolNames(chatTools))

	rctx := pipeline.NewRunContext(1, 2)
	rctx.JobID = 42
	jobTools := srv.scheduledAgentTools([]string{"query_activity"}, rctx)
	require.Equal(t, []string{"query_activity", "update_state"}, toolNames(jobTools))
	updateState := jobTools[len(jobTools)-1]
	assert.Equal(t, "agent", updateState.Group)
	assert.Equal(t, toolAccessWrite, updateState.Access)
	assert.False(t, updateState.NeedApproval)
	assert.Equal(t, toolSourceSynthetic, updateState.Source)
	assert.Equal(t, []string{"agent.state"}, updateState.Capabilities)

	// 定时任务黑名单：经由 validateAIJobDefinition 仍拒绝 6 项。
	for _, tool := range []string{"run_pipeline", "run_job", "create_job", "update_job", "delete_job"} {
		def := pipeline.Definition{Steps: []pipeline.Step{llmStep([]string{tool})}}
		err := srv.validateAIJobDefinition(def)
		require.Error(t, err, tool)
		assert.Contains(t, err.Error(), "not allowed", tool)
	}
	apiDef := pipeline.Definition{Steps: []pipeline.Step{{ID: "a", Uses: "api/ai/chat"}}}
	err := srv.validateAIJobDefinition(apiDef)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not allowed")
}
