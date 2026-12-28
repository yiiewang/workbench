package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kataras/iris/v12"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yiiewang/workbench/internal/capability"
	"github.com/yiiewang/workbench/internal/config"
	"github.com/yiiewang/workbench/internal/schedule"
)

type fakeFSProvider struct {
	listCalls   int
	readCalls   int
	writeCalls  int
	searchCalls int
}

func (f *fakeFSProvider) Name() string { return "fake" }
func (f *fakeFSProvider) List(_ context.Context, _ capability.FSScope, path string) (capability.FSListResult, *capability.FSError) {
	f.listCalls++
	return capability.FSListResult{Path: path, Entries: []capability.FSEntry{{Name: "fake.txt", IsDir: false, Size: 4}}}, nil
}
func (f *fakeFSProvider) Read(_ context.Context, _ capability.FSScope, path string, offset int64, limit int) (capability.FSReadResult, *capability.FSError) {
	f.readCalls++
	return capability.FSReadResult{Path: "/" + path, Size: 4, Offset: offset, Content: "fake", HasMore: false, Next: 4}, nil
}
func (f *fakeFSProvider) Write(_ context.Context, _ capability.FSScope, path, content string, _ int) (capability.FSWriteResult, *capability.FSError) {
	f.writeCalls++
	return capability.FSWriteResult{Path: "/" + path, Bytes: len(content)}, nil
}
func (f *fakeFSProvider) Search(_ context.Context, _ capability.FSScope, query string, _ int) (capability.FSSearchResult, *capability.FSError) {
	f.searchCalls++
	return capability.FSSearchResult{Hits: []capability.FSHit{{Path: "fake.md", StartLine: 1, Content: query}}}, nil
}

func newCapsTestRegistry(t *testing.T, fill func(reg *capability.Registry) error) *capability.Registry {
	t.Helper()
	reg := capability.NewRegistry()
	require.NoError(t, fill(reg))
	return reg
}

func TestFSCapabilityDefaultBehaviorAndReplace(t *testing.T) {
	srv, d, _, _ := newExecutionShadowTestServer(t, nil)
	orgID, userID := createTestOrgUser(t, d)
	root := srv.userRootByOwner(context.Background(), orgID, userID)
	require.NoError(t, os.MkdirAll(filepath.Join(root, "notes"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(root, "notes", "a.md"), []byte("hello world"), 0o644))

	run := func(fn func(iris.Context) any) any {
		var out any
		srv.withToolContext(context.Background(), orgID, userID, func(ictx iris.Context) any {
			out = fn(ictx)
			return nil
		})
		return out
	}

	// default local FS: list_dir
	out := run(func(ictx iris.Context) any { return execListDir(srv, ictx, map[string]any{"path": "/notes"}) })
	m, ok := out.(map[string]any)
	require.True(t, ok, "out=%#v", out)
	assert.Equal(t, "/notes", m["path"])
	entries, _ := m["entries"].([]map[string]any)
	require.Len(t, entries, 1)
	assert.Equal(t, "a.md", entries[0]["name"])
	assert.Equal(t, int64(11), entries[0]["size"])

	// read_file
	out = run(func(ictx iris.Context) any {
		return execReadFile(srv, ictx, map[string]any{"path": "notes/a.md", "offset": float64(2), "limit": float64(3)})
	})
	m, ok = out.(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "/notes/a.md", m["path"])
	assert.Equal(t, "llo", m["content"])
	assert.Equal(t, true, m["hasMore"])
	assert.Equal(t, int64(5), m["nextOffset"])

	// read_file errors
	out = run(func(ictx iris.Context) any { return execReadFile(srv, ictx, map[string]any{}) })
	m, _ = out.(map[string]any)
	assert.Equal(t, "path is required", m["error"])
	out = run(func(ictx iris.Context) any {
		return execReadFile(srv, ictx, map[string]any{"path": "notes/a.md", "offset": float64(100)})
	})
	m, _ = out.(map[string]any)
	assert.Equal(t, "offset beyond file size", m["error"])
	assert.Equal(t, int64(11), m["size"])

	// write_file
	out = run(func(ictx iris.Context) any {
		return execWriteFile(srv, ictx, map[string]any{"path": "notes/b.md", "content": "xyz"})
	})
	m, _ = out.(map[string]any)
	assert.Equal(t, true, m["ok"])
	data, err := os.ReadFile(filepath.Join(root, "notes", "b.md"))
	require.NoError(t, err)
	assert.Equal(t, "xyz", string(data))

	// search_files without RAG keeps legacy message
	out = run(func(ictx iris.Context) any { return execSearchFiles(srv, ictx, map[string]any{"query": "x"}) })
	m, _ = out.(map[string]any)
	assert.Equal(t, "RAG not enabled (ai.embedding not configured)", m["error"])

	// replace FS provider: tools route to fake, disk untouched
	fake := &fakeFSProvider{}
	srv.caps = newCapsTestRegistry(t, func(reg *capability.Registry) error {
		return reg.Register(capability.NameFS, "fake", fake)
	})
	out = run(func(ictx iris.Context) any { return execListDir(srv, ictx, map[string]any{"path": "/x"}) })
	m, _ = out.(map[string]any)
	assert.Equal(t, "/x", m["path"])
	assert.Equal(t, 1, fake.listCalls)
	out = run(func(ictx iris.Context) any {
		return execWriteFile(srv, ictx, map[string]any{"path": "fake.txt", "content": "abcd"})
	})
	m, _ = out.(map[string]any)
	assert.Equal(t, true, m["ok"])
	assert.Equal(t, 1, fake.writeCalls)
	_, err = os.Stat(filepath.Join(root, "fake.txt"))
	assert.True(t, os.IsNotExist(err), "fake FS must not write real disk")
	out = run(func(ictx iris.Context) any { return execReadFile(srv, ictx, map[string]any{"path": "fake.md"}) })
	m, _ = out.(map[string]any)
	assert.Equal(t, "fake", m["content"])
	assert.Equal(t, 1, fake.readCalls)
	out = run(func(ictx iris.Context) any { return execSearchFiles(srv, ictx, map[string]any{"query": "q"}) })
	m, _ = out.(map[string]any)
	assert.Equal(t, true, m["ok"])
	assert.Equal(t, 1, fake.searchCalls)
}

func TestLocalFSProviderZeroServerDoesNotPanic(t *testing.T) {
	p := &localFSProvider{s: &Server{}}
	ctx := context.Background()
	_, ferr := p.List(ctx, capability.FSScope{}, "/")
	require.NotNil(t, ferr)
	assert.Equal(t, "invalid path", ferr.Message)
	_, ferr = p.Read(ctx, capability.FSScope{}, "a.md", 0, 0)
	require.NotNil(t, ferr)
	assert.Equal(t, "invalid path", ferr.Message)
	_, ferr = p.Search(ctx, capability.FSScope{}, "q", 5)
	require.NotNil(t, ferr)
	assert.Equal(t, "RAG not enabled (ai.embedding not configured)", ferr.Message)

	root := t.TempDir()
	_, ferr = p.Write(ctx, capability.FSScope{RootAbs: root}, "a.md", "hi", 1024)
	require.Nil(t, ferr)
	data, err := os.ReadFile(filepath.Join(root, "a.md"))
	require.NoError(t, err)
	assert.Equal(t, "hi", string(data))
	res, ferr := p.List(ctx, capability.FSScope{RootAbs: root}, "/")
	require.Nil(t, ferr)
	require.Len(t, res.Entries, 1)
}

type fakeMCPProvider struct {
	listed  string
	called  string
	callArg map[string]any
}

func (f *fakeMCPProvider) Name() string { return "fake" }
func (f *fakeMCPProvider) ListTools(_ context.Context, server string) ([]capability.MCPTool, error) {
	f.listed = server
	return []capability.MCPTool{{
		Name: "echo", Description: "echo tool",
		Annotations: capability.MCPAnnotations{ReadOnlyHint: true},
	}}, nil
}
func (f *fakeMCPProvider) Call(_ context.Context, server, tool string, args map[string]any) (string, error) {
	f.called = server + "/" + tool
	f.callArg = args
	return "ok", nil
}

func TestMCPCapabilityReplaceAndValidation(t *testing.T) {
	srv, d, _, _ := newExecutionShadowTestServer(t, nil)
	_ = d
	orgID, userID := createTestOrgUser(t, d)

	fake := &fakeMCPProvider{}
	srv.caps = newCapsTestRegistry(t, func(reg *capability.Registry) error {
		return reg.Register(capability.NameMCP, "fake", fake)
	})

	// initMCPTools via provider
	srv.cfg.AI.MCP.Servers = []config.MCPServerConfig{{Name: "s1", URL: "http://127.0.0.1:1"}}
	srv.mcpTools = nil
	require.NoError(t, srv.initMCPTools())
	require.Len(t, srv.mcpTools, 1)
	assert.Equal(t, "mcp_s1_echo", srv.mcpTools[0].Name)
	assert.Equal(t, "[MCP: s1] echo tool", srv.mcpTools[0].Desc)
	assert.False(t, srv.mcpTools[0].NeedApproval, "readOnlyHint true must skip approval")
	assert.Equal(t, "s1", fake.listed)

	var out any
	srv.withToolContext(context.Background(), orgID, userID, func(ictx iris.Context) any {
		out = srv.mcpTools[0].Exec(srv, ictx, map[string]any{"x": "y"})
		return nil
	})
	m, ok := out.(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "ok", m["result"])
	assert.Equal(t, "s1/echo", fake.called)

	// missing name/url
	srv.cfg.AI.MCP.Servers = []config.MCPServerConfig{{Name: "s1"}}
	require.ErrorContains(t, srv.initMCPTools(), "name and url are required")
	// duplicate name
	srv.cfg.AI.MCP.Servers = []config.MCPServerConfig{
		{Name: "s1", URL: "http://127.0.0.1:1"},
		{Name: "s1", URL: "http://127.0.0.1:2"},
	}
	require.ErrorContains(t, srv.initMCPTools(), "duplicate name")
}

type fakeNotifyProvider struct {
	got capability.NotifyRequest
}

func (f *fakeNotifyProvider) Name() string { return "fake" }
func (f *fakeNotifyProvider) Send(_ context.Context, req capability.NotifyRequest) (capability.NotifyResult, error) {
	f.got = req
	return capability.NotifyResult{Recipient: "bob@x.test", CCSent: []string{"cc@x.test"}}, nil
}

func TestNotifyCapabilityReplaceAndDefaultUserName(t *testing.T) {
	srv, d, _, _ := newExecutionShadowTestServer(t, nil)
	orgID, uid := emailTestUser(t, d)

	// default provider keeps UserNotifyEvent.UserName (used by letter email greeting)
	notifyCh := make(chan schedule.UserNotifyEvent, 1)
	srv.bus.Subscribe(schedule.TopicUserNotify, func(_ context.Context, evt schedule.Event) {
		if e, ok := evt.Payload.(schedule.UserNotifyEvent); ok {
			notifyCh <- e
		}
	})
	out := srv.withToolContext(context.Background(), orgID, uid, func(ictx iris.Context) any {
		ictx.Values().Set("jobAllowWrite", []string{"send_email", "email:bob@x.test"})
		return execSendEmail(srv, ictx, map[string]any{"subject": "s", "body": "b", "cc": "bob@x.test"})
	})
	m, ok := out.(map[string]any)
	require.True(t, ok)
	assert.Nil(t, m["error"], "out=%#v", out)
	select {
	case ev := <-notifyCh:
		assert.NotEmpty(t, ev.UserName, "user.notify UserName must be preserved")
		assert.Equal(t, "alice@wb.test", ev.To)
	case <-time.After(2 * time.Second):
		t.Fatal("user.notify event not published")
	}

	// replace notify provider
	fake := &fakeNotifyProvider{}
	srv.caps = newCapsTestRegistry(t, func(reg *capability.Registry) error {
		return reg.Register(capability.NameNotify, "fake", fake)
	})
	out = srv.withToolContext(context.Background(), orgID, uid, func(ictx iris.Context) any {
		ictx.Values().Set("jobAllowWrite", []string{"email:bob@x.test"})
		return execSendEmail(srv, ictx, map[string]any{"subject": "s2", "body": "b2", "to": "alice@wb.test", "cc": []any{"cc@x.test"}})
	})
	m, ok = out.(map[string]any)
	require.True(t, ok)
	assert.Nil(t, m["error"], "out=%#v", out)
	assert.NotEmpty(t, fake.got.Scope.UserName)
	assert.Equal(t, "send_email", fake.got.Source)
	assert.Equal(t, []string{"email:bob@x.test"}, fake.got.Scope.AllowWrite)
	assert.Equal(t, "alice@wb.test", fake.got.To)
	assert.Equal(t, []string{"cc@x.test"}, fake.got.CC)
	assert.Equal(t, "bob@x.test", m["to"])
}

type fakeLLMProvider struct {
	calls int
	last  capability.LLMRequest
}

func (f *fakeLLMProvider) Name() string { return "fake" }
func (f *fakeLLMProvider) OpenStream(context.Context, capability.StreamRequest) (capability.StreamResponse, error) {
	return capability.StreamResponse{}, errors.New("fake llm has no stream")
}
func (f *fakeLLMProvider) Round(_ context.Context, req capability.LLMRequest, onDelta func(capability.Delta)) (capability.LLMResponse, error) {
	f.calls++
	f.last = req
	if onDelta != nil {
		onDelta(capability.Delta{Kind: "content", Text: "hi"})
	}
	return capability.LLMResponse{Content: "fake-answer", FinishReason: "stop"}, nil
}

func TestLLMCapabilityReplace(t *testing.T) {
	var hits int
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		writeChatReplySSE(w, chatReply("real"))
	}))
	defer upstream.Close()
	srv, _, _, _ := newExecutionShadowTestServer(t, func(cfg *config.Config) {
		cfg.AI.Chat.Gateways = []config.ChatGateway{{ID: "g1", BaseURL: upstream.URL, APIKey: "k", Model: "m1"}}
		cfg.AI.Chat.Default = "g1"
	})
	gw := srv.cfg.AI.Chat.Gateways[0]

	fake := &fakeLLMProvider{}
	srv.caps = newCapsTestRegistry(t, func(reg *capability.Registry) error {
		return reg.Register(capability.NameLLM, "fake", fake)
	})
	var deltas []string
	msg, finish, usage, err := srv.aiChatRound(context.Background(), gw, map[string]any{
		"_thinking": false,
		"messages":  []any{map[string]any{"role": "user", "content": "q"}},
	}, func(kind, text string) { deltas = append(deltas, kind+":"+text) })
	require.NoError(t, err)
	assert.Equal(t, "fake-answer", msg.Content)
	assert.Equal(t, "stop", finish)
	assert.Nil(t, usage)
	assert.Equal(t, []string{"content:hi"}, deltas)
	assert.Equal(t, 1, fake.calls)
	assert.Equal(t, 0, hits, "fake LLM must not call upstream")
	assert.False(t, fake.last.Thinking)
	_, hasThinking := fake.last.Payload["_thinking"]
	assert.True(t, hasThinking, "payload passed to provider still contains internal key; provider consumes it")
}

func TestLLMProviderThinkingPrecedence(t *testing.T) {
	var bodies []map[string]any
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p map[string]any
		_ = json.NewDecoder(r.Body).Decode(&p)
		bodies = append(bodies, p)
		writeChatReplySSE(w, chatReply("ok"))
	}))
	defer upstream.Close()
	srv, _, _, _ := newExecutionShadowTestServer(t, func(cfg *config.Config) {
		cfg.AI.Chat.Thinking = true
		cfg.AI.Chat.Gateways = []config.ChatGateway{{ID: "g1", BaseURL: upstream.URL, APIKey: "k", Model: "m1"}}
		cfg.AI.Chat.Default = "g1"
	})
	gw := srv.cfg.AI.Chat.Gateways[0]

	// _thinking:false overrides global true and is not forwarded
	payload := map[string]any{"_thinking": false, "messages": []any{map[string]any{"role": "user", "content": "q"}}}
	_, _, _, err := srv.aiChatRound(context.Background(), gw, payload, nil)
	require.NoError(t, err)
	require.Len(t, bodies, 1)
	_, hasTTK := bodies[0]["chat_template_kwargs"]
	assert.False(t, hasTTK, "thinking must be force-disabled")
	_, hasInternal := bodies[0]["_thinking"]
	assert.False(t, hasInternal, "_thinking must never be forwarded")
	_, mutated := payload["_thinking"]
	assert.True(t, mutated, "caller payload map must not be mutated")

	// _thinking:true overrides global false
	srv.cfg.AI.Chat.Thinking = false
	payload2 := map[string]any{"_thinking": true, "messages": []any{map[string]any{"role": "user", "content": "q"}}}
	_, _, _, err = srv.aiChatRound(context.Background(), gw, payload2, nil)
	require.NoError(t, err)
	require.Len(t, bodies, 2)
	ttk, ok := bodies[1]["chat_template_kwargs"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, true, ttk["thinking"])

	// non-bool _thinking is also stripped without changing thinking
	payload3 := map[string]any{"_thinking": "yes", "messages": []any{map[string]any{"role": "user", "content": "q"}}}
	_, _, _, err = srv.aiChatRound(context.Background(), gw, payload3, nil)
	require.NoError(t, err)
	require.Len(t, bodies, 3)
	_, hasInternal = bodies[2]["_thinking"]
	assert.False(t, hasInternal)
}

func TestLLMProviderErrorText(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusBadGateway)
	}))
	defer upstream.Close()
	srv, _, _, _ := newExecutionShadowTestServer(t, nil)
	gw := config.ChatGateway{ID: "g1", BaseURL: upstream.URL, APIKey: "k", Model: "m1"}
	_, _, _, err := srv.aiChatRound(context.Background(), gw, map[string]any{"messages": []any{}}, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "upstream ")
}

type fakeStoreProvider struct {
	recorded int
	moved    int
	listed   int
}

func (f *fakeStoreProvider) Name() string { return "fake" }
func (f *fakeStoreProvider) RecordWrite(context.Context, capability.StoreWriteRequest) error {
	f.recorded++
	return nil
}
func (f *fakeStoreProvider) MovePath(context.Context, int64, int64, string, string) error {
	f.moved++
	return nil
}
func (f *fakeStoreProvider) DeletePath(context.Context, int64, int64, string) error { return nil }
func (f *fakeStoreProvider) RenameTaskRefs(context.Context, int64, int64, string, string) (int, error) {
	return 0, nil
}
func (f *fakeStoreProvider) ListByTask(_ context.Context, orgID, userID int64, _ string) ([]capability.StoreArtifact, error) {
	f.listed++
	return []capability.StoreArtifact{{ID: "a1", OrgID: orgID, UserID: userID, Path: "notes/a.md", Version: 2}}, nil
}

func TestStoreCapabilityReplaceAndDisabled(t *testing.T) {
	srv, d, _, _ := newExecutionShadowTestServer(t, nil)
	orgID, userID := createTestOrgUser(t, d)

	// disabled service: helpers are no-op
	srv.workspaces = nil
	srv.workspaceRecordWrite(orgID, userID, srv.serDirAbs, "x.md", "upload", "", "")
	assert.Nil(t, srv.workspaceListByTask(orgID, userID, "t1"))

	// fake store injection works even when workspace service is nil
	fake := &fakeStoreProvider{}
	srv.caps = newCapsTestRegistry(t, func(reg *capability.Registry) error {
		return reg.Register(capability.NameStore, "fake", fake)
	})
	srv.workspaceRecordWrite(orgID, userID, srv.serDirAbs, "x.md", "upload", "", "")
	srv.workspaceMovePath(orgID, userID, "x.md", "y.md")
	assert.Equal(t, 1, fake.recorded)
	assert.Equal(t, 1, fake.moved)
	arts := srv.workspaceListByTask(orgID, userID, "t1")
	require.Len(t, arts, 1)
	assert.Equal(t, "a1", arts[0].ID)
	assert.Equal(t, "notes/a.md", arts[0].Path)
	assert.Equal(t, 2, arts[0].Version)
	assert.Equal(t, orgID, arts[0].OrgID)
	assert.Equal(t, userID, arts[0].UserID)
	assert.Equal(t, 1, fake.listed)
}

func TestCapabilityWiringDefaultsAndErrors(t *testing.T) {
	srv, _, _, _ := newExecutionShadowTestServer(t, nil)
	reg := srv.caps
	require.NotNil(t, reg)
	for _, name := range []string{capability.NameFS, capability.NameLLM, capability.NameMCP, capability.NameNotify, capability.NameStore} {
		_, ok := reg.Provider(name)
		assert.True(t, ok, "missing provider %s", name)
	}
	assert.Nil(t, reg.Web())

	// &Server{} lazy registry is safe and complete
	empty := &Server{}
	lazy := empty.capabilities()
	require.NotNil(t, lazy)
	_, ok := lazy.Provider(capability.NameNotify)
	assert.True(t, ok)

	// invalid provider name rejected before listen with prefix
	cfg := config.DefaultConfig()
	cfg.Capabilities.FS = "nope"
	_, err := buildCapabilityRegistry(&Server{cfg: cfg})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "capabilities.fs: unsupported provider")
}

func TestNewWithDepsRejectsUnknownProvider(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Server.StaticDir = t.TempDir()
	cfg.Capabilities.LLM = "unknown-llm"
	_, err := newWithDeps(appDeps{Cfg: cfg, TokenSecret: []byte("secret")})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "init capabilities:")
	assert.Contains(t, err.Error(), "capabilities.llm: unsupported provider")
}
