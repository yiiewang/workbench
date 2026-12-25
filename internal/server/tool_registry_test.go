package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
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

func TestToolCompositionScopeGrants(t *testing.T) {
	srv, _ := newAIJobSaveTestServer(t)
	def := pipeline.Definition{
		AllowWrite: []string{"api/tasks", "email:a@x.com"},
		Steps: []pipeline.Step{
			{ID: "call", Uses: "tool/write_file"},
			{ID: "chat", Uses: "llm", With: map[string]any{"prompt": "x", "tools": []any{"write_file", "notify_user"}}},
		},
	}

	toolG := srv.toolStepGrant(def)
	assert.Empty(t, toolG.AllowTools)
	assert.True(t, toolG.AllowEntries["api/tasks"])
	assert.True(t, toolG.AllowEntries["email:a@x.com"])
	assert.False(t, toolG.AllowTools["write_file"])

	llmG := srv.llmStepGrant(def, []string{"write_file"})
	assert.True(t, llmG.AllowTools["write_file"])
	assert.False(t, llmG.AllowTools["notify_user"])
	assert.True(t, llmG.AllowEntries["api/tasks"])

	writeFile := srv.aiToolByName("write_file")
	require.NotNil(t, writeFile)
	decision, reason := srv.authorizeTool(*writeFile, toolG)
	assert.Equal(t, toolAuthDeny, decision)
	assert.Equal(t, `write tool "write_file" must be listed in allowWrite`, reason)
	decision, _ = srv.authorizeTool(*writeFile, llmG)
	assert.Equal(t, toolAuthAllow, decision)

	// 嵌套 ceiling 与子作用域取交集：父只允许 write_file 时，子 llm 步 with.tools 的 notify_user 不可提权。
	ceiling := toolGrant{
		Profile:      "pipeline",
		AllowTools:   map[string]bool{"write_file": true},
		AllowEntries: map[string]bool{"api/tasks": true},
	}
	restricted := srv.restrictGrant(ceiling, srv.llmStepGrant(def, []string{"write_file", "notify_user"}))
	assert.True(t, restricted.AllowTools["write_file"])
	assert.False(t, restricted.AllowTools["notify_user"])
	assert.True(t, restricted.AllowEntries["api/tasks"])
	assert.False(t, restricted.AllowEntries["email:a@x.com"])

	// 根模式：tool/ 步骤不继承 llm 步 with.tools（B-02）；llm 步 agent 仅继承本步 with.tools 并压入 agent 身份。
	state := pipelineExecState{rootDef: true, profile: "pipeline", stack: []string{"job:1"}, depth: 0, agentPrefix: "job:1"}
	toolCtx, err := srv.pipelineStepContext(context.Background(), "call", "tool", map[string]any{}, def, state)
	require.NoError(t, err)
	toolGrantCtx, ok := toolGrantFromContext(toolCtx)
	require.True(t, ok)
	assert.Empty(t, toolGrantCtx.AllowTools)
	assert.Equal(t, []string{"job:1"}, toolGrantCtx.Stack)
	assert.Equal(t, 0, toolGrantCtx.Depth)

	llmCtx, err := srv.pipelineStepContext(context.Background(), "chat", "llm", def.Steps[1].With, def, state)
	require.NoError(t, err)
	llmGrantCtx, ok := toolGrantFromContext(llmCtx)
	require.True(t, ok)
	assert.True(t, llmGrantCtx.AllowTools["write_file"])
	assert.True(t, llmGrantCtx.AllowTools["notify_user"])
	assert.False(t, llmGrantCtx.AllowTools["delete_task"])
	assert.Equal(t, []string{"job:1", "agent:job:1:chat"}, llmGrantCtx.Stack)
	assert.Equal(t, 1, llmGrantCtx.Depth)
	assert.False(t, llmGrantCtx.AllowApproval)

	// 嵌套模式：子定义自身 with.tools 也受父 ceiling 约束。
	nestedState := pipelineExecState{
		rootDef:     false,
		ceiling:     &ceiling,
		profile:     "pipeline",
		stack:       []string{"agent:chat", "pipeline:parent"},
		depth:       1,
		agentPrefix: "pipeline:parent",
	}
	nestedCtx, err := srv.pipelineStepContext(context.Background(), "chat", "llm", def.Steps[1].With, def, nestedState)
	require.NoError(t, err)
	nestedGrant, ok := toolGrantFromContext(nestedCtx)
	require.True(t, ok)
	assert.True(t, nestedGrant.AllowTools["write_file"])
	assert.False(t, nestedGrant.AllowTools["notify_user"])
	assert.Equal(t, 2, nestedGrant.Depth)
}

func TestToolCompositionCycleAndDepth(t *testing.T) {
	srv, _ := newAIJobSaveTestServer(t)
	parent := toolGrant{Profile: "chat", AllowApproval: true, Stack: []string{"agent:chat"}, Depth: 0, AllowTools: map[string]bool{"write_file": true}}

	child, err := srv.enterComposite(parent, "pipeline:aaa")
	require.NoError(t, err)
	assert.Equal(t, 1, child.Depth)
	assert.Equal(t, []string{"agent:chat", "pipeline:aaa"}, child.Stack)
	assert.False(t, child.AllowApproval)
	assert.True(t, child.AllowTools["write_file"])
	// 父 grant 不可被修改。
	assert.Equal(t, 0, parent.Depth)
	assert.Equal(t, []string{"agent:chat"}, parent.Stack)

	_, err = srv.enterComposite(child, "pipeline:aaa")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "composite cycle detected")

	deep := toolGrant{Profile: "pipeline", Stack: []string{"a", "b", "c", "d"}, Depth: 3}
	allowed, err := srv.enterComposite(deep, "e")
	require.NoError(t, err)
	assert.Equal(t, 4, allowed.Depth)
	assert.Len(t, allowed.Stack, 5)
	_, err = srv.enterComposite(allowed, "f")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "composite depth limit exceeded (4)")

	// 独立快照：并行派生互不共享 Stack 底层数组。
	branchA, err := srv.enterComposite(parent, "pipeline:a")
	require.NoError(t, err)
	branchB, err := srv.enterComposite(parent, "pipeline:b")
	require.NoError(t, err)
	assert.Equal(t, []string{"agent:chat", "pipeline:a"}, branchA.Stack)
	assert.Equal(t, []string{"agent:chat", "pipeline:b"}, branchB.Stack)
}

func TestToolCompositionEntryStates(t *testing.T) {
	srv, _ := newAIJobSaveTestServer(t)
	def := pipeline.Definition{Name: "p", Steps: []pipeline.Step{{ID: "s", Uses: "tool/read_file"}}}
	fp := definitionFingerprint(def)

	root, err := srv.pipelineEntryState(nil, def)
	require.NoError(t, err)
	assert.True(t, root.rootDef)
	assert.Nil(t, root.ceiling)
	assert.Equal(t, []string{"pipeline:" + fp}, root.stack)
	assert.Equal(t, 0, root.depth)

	rec := newCaptureWriter()
	ictx := srv.app.ContextPool.Acquire(rec, httptest.NewRequest(http.MethodPost, "/", nil))
	defer srv.app.ContextPool.Release(ictx)

	chatGrant := toolGrant{Profile: "chat", AllowApproval: true, Stack: []string{"agent:chat"}, Depth: 0}
	ictx.Values().Set(irisKeyToolGrant, chatGrant)
	ictx.Values().Set(irisKeyRootComposite, true)
	chatPipeline, err := srv.pipelineEntryState(ictx, def)
	require.NoError(t, err)
	assert.True(t, chatPipeline.rootDef)
	assert.Nil(t, chatPipeline.ceiling)
	assert.Equal(t, 1, chatPipeline.depth)
	assert.Equal(t, []string{"agent:chat", "pipeline:" + fp}, chatPipeline.stack)

	ictx.Values().Set(irisKeyRootComposite, false)
	parent := toolGrant{
		Profile:    "pipeline",
		AllowTools: map[string]bool{"write_file": true},
		Stack:      []string{"agent:chat", "pipeline:parent"},
		Depth:      1,
	}
	ictx.Values().Set(irisKeyToolGrant, parent)
	nested, err := srv.pipelineEntryState(ictx, def)
	require.NoError(t, err)
	assert.False(t, nested.rootDef)
	require.NotNil(t, nested.ceiling)
	assert.True(t, nested.ceiling.AllowTools["write_file"])
	assert.Equal(t, 2, nested.depth)
	assert.Equal(t, []string{"agent:chat", "pipeline:parent", "pipeline:" + fp}, nested.stack)

	// 循环身份：嵌套调用同一 pipeline 定义。
	ictx.Values().Set(irisKeyToolGrant, toolGrant{
		Profile: "pipeline",
		Stack:   []string{"agent:chat", "pipeline:" + fp},
		Depth:   1,
	})
	_, err = srv.pipelineEntryState(ictx, def)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "composite cycle detected")

	// run_job 根/嵌套状态。
	ictx.Values().Set(irisKeyRootComposite, true)
	ictx.Values().Set(irisKeyToolGrant, chatGrant)
	chatJob, err := srv.jobEntryState(ictx, 7)
	require.NoError(t, err)
	assert.True(t, chatJob.rootDef)
	assert.Equal(t, 1, chatJob.depth)
	assert.Equal(t, []string{"agent:chat", "job:7"}, chatJob.stack)

	ictx.Values().Set(irisKeyRootComposite, false)
	ictx.Values().Set(irisKeyToolGrant, parent)
	nestedJob, err := srv.jobEntryState(ictx, 7)
	require.NoError(t, err)
	assert.False(t, nestedJob.rootDef)
	assert.Equal(t, 2, nestedJob.depth)
	assert.Equal(t, []string{"agent:chat", "pipeline:parent", "job:7"}, nestedJob.stack)

	// 同 job 嵌套循环。
	ictx.Values().Set(irisKeyToolGrant, toolGrant{Profile: "scheduled", Stack: []string{"agent:chat", "job:7"}, Depth: 1})
	_, err = srv.jobEntryState(ictx, 7)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "composite cycle detected")
}

func TestToolCompositionChatRootModeComposite(t *testing.T) {
	srv, _ := newAIJobSaveTestServer(t)
	rec := newCaptureWriter()
	ictx := srv.app.ContextPool.Acquire(rec, httptest.NewRequest(http.MethodPost, "/", nil))
	defer srv.app.ContextPool.Release(ictx)
	ictx.Values().Set("userID", int64(1))
	ictx.Values().Set("orgID", int64(1))

	runPipelineTool := srv.aiToolByName("run_pipeline")
	require.NotNil(t, runPipelineTool)
	require.Equal(t, toolKindComposite, runPipelineTool.Kind)

	runDef := func(def map[string]any) map[string]any {
		raw, err := json.Marshal(def)
		require.NoError(t, err)
		call := aiToolCall{ID: "c1", Type: "function", Function: aiToolCallFunction{Name: "run_pipeline", Arguments: string(raw)}}
		got := srv.execChatTool(ictx, call, *runPipelineTool)
		out, ok := got.(map[string]any)
		require.True(t, ok, "unexpected result type: %T", got)
		return out
	}

	// 根模式：llm 步 with.tools 不应授权同定义 tool/ 步骤（B-02）；tool 步骤先执行直接拒绝。
	out := runDef(map[string]any{
		"name": "b02",
		"steps": []any{
			map[string]any{"id": "call", "uses": "tool/write_file"},
			map[string]any{"id": "chat", "uses": "llm", "with": map[string]any{"prompt": "x", "tools": []any{"write_file"}}},
		},
	})
	assert.Equal(t, "failed", out["status"])
	assert.Contains(t, out["error"], `write tool "write_file" must be listed in allowWrite`)

	// 根模式：def.AllowWrite 显式授权 tool/ 步骤后可通过授权（缺参报参数错误而非授权错误）。
	out = runDef(map[string]any{
		"name":       "b02-allowed",
		"allowWrite": []any{"write_file"},
		"steps":      []any{map[string]any{"id": "call", "uses": "tool/write_file"}},
	})
	assert.Equal(t, "failed", out["status"])
	assert.NotContains(t, out["error"], "must be listed in allowWrite")

	// 复合执行结束后根标记/临时 grant 已清理，不影响后续普通对话。
	assert.False(t, isRootCompositeFromIris(ictx))
	g, _ := currentToolGrantFromIris(ictx)
	assert.Nil(t, g.AllowTools)
	assert.Empty(t, g.Stack)
}

func TestToolCompositionParallelStepsRace(t *testing.T) {
	srv, _ := newAIJobSaveTestServer(t)
	inner := map[string]any{
		"name":       "inner",
		"allowWrite": []any{"read_file"},
		"steps":      []any{map[string]any{"id": "r", "uses": "tool/read_file", "with": map[string]any{"path": "/no-such-file-for-race.txt"}}},
	}
	def := pipeline.Definition{
		Name:       "outer-parallel",
		AllowWrite: []string{"run_pipeline"},
		Steps: []pipeline.Step{
			{ID: "a", Uses: "tool/run_pipeline", Needs: []string{}, With: inner},
			{ID: "b", Uses: "tool/run_pipeline", Needs: []string{}, With: inner},
		},
	}
	results, runErr := srv.runPipeline(context.Background(), 1, 1, "race-run-1", def)
	require.Len(t, results, 2)
	if runErr != nil {
		assert.NotContains(t, runErr.Error(), "composite cycle")
		assert.NotContains(t, runErr.Error(), "must be listed in allowWrite")
	}
	for _, r := range results {
		assert.NotContains(t, r.Error, "composite cycle")
		assert.NotContains(t, r.Error, "must be listed in allowWrite")
	}
}

func TestToolCompositionExecPipelineToolGrant(t *testing.T) {
	srv, _ := newAIJobSaveTestServer(t)
	rctx := pipeline.NewRunContext(1, 2)

	deniedCtx := withToolGrant(context.Background(), toolGrant{AllowTools: map[string]bool{}, AllowEntries: map[string]bool{}})
	_, err := srv.execPipelineTool(deniedCtx, "write_file", map[string]any{}, pipeline.Definition{}, rctx)
	require.Error(t, err)
	assert.Equal(t, `write tool "write_file" must be listed in allowWrite`, err.Error())

	allowedCtx := withToolGrant(context.Background(), toolGrant{AllowTools: map[string]bool{"write_file": true}})
	_, err = srv.execPipelineTool(allowedCtx, "write_file", map[string]any{}, pipeline.Definition{}, rctx)
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "must be listed in allowWrite")
}

func TestToolGrantAllowedToolsAndZeroGrant(t *testing.T) {
	srv, _ := newAIJobSaveTestServer(t)
	grant := toolGrant{
		Profile:      "pet",
		AllowedTools: map[string]bool{"read_file": true},
		AllowTools:   map[string]bool{"read_file": true},
		AllowEntries: map[string]bool{},
	}

	readFile := srv.aiToolByName("read_file")
	require.NotNil(t, readFile)
	decision, _ := srv.authorizeTool(*readFile, grant)
	assert.Equal(t, toolAuthAllow, decision)

	// AllowedTools 先于 NeedApproval：无审批写工具与 Profile 外只读工具都被拒绝
	for _, name := range []string{"create_task", "remember", "update_memory", "forget", "write_file", "list_dir"} {
		tool := srv.aiToolByName(name)
		require.NotNil(t, tool, name)
		decision, reason := srv.authorizeTool(*tool, grant)
		assert.Equal(t, toolAuthDeny, decision, name)
		assert.Equal(t, `tool "`+name+`" is not allowed in current profile`, reason, name)
	}

	// AllowedTools == nil 时保持 12-0a/12-0b 旧判定
	decision, _ = srv.authorizeTool(*srv.aiToolByName("create_task"), toolGrant{})
	assert.Equal(t, toolAuthAllow, decision)
	decision, _ = srv.authorizeTool(*srv.aiToolByName("write_file"), toolGrant{AllowApproval: true})
	assert.Equal(t, toolAuthNeedApproval, decision)

	// 零值 grant 视为不存在；非零 grant 正常读取
	ctx := context.Background()
	assert.False(t, isZeroToolGrant(grant))
	assert.True(t, isZeroToolGrant(toolGrant{}))
	rec := newCaptureWriter()
	ictx := srv.app.ContextPool.Acquire(rec, httptest.NewRequest(http.MethodPost, "/", nil))
	defer srv.app.ContextPool.Release(ictx)
	ictx.Values().Set(irisKeyToolGrant, toolGrant{})
	_, ok := currentToolGrantFromIris(ictx)
	assert.False(t, ok)
	ictx.Values().Set(irisKeyToolGrant, toolGrant{Profile: "pet", AllowedTools: map[string]bool{"read_file": true}})
	g, ok := currentToolGrantFromIris(ictx)
	assert.True(t, ok)
	assert.True(t, g.AllowedTools["read_file"])
	_ = ctx
}
