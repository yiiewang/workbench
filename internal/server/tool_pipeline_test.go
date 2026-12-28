package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/kataras/iris/v12"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yiiewang/workbench/internal/agent"
	"github.com/yiiewang/workbench/internal/pipeline"
)

type fakeApprover struct {
	requests []agent.ApprovalRequest
	outcome  agent.ApprovalOutcome
	err      error
}

func (f *fakeApprover) Name() string { return "fake" }
func (f *fakeApprover) RequestApproval(_ context.Context, req agent.ApprovalRequest) (agent.ApprovalOutcome, error) {
	f.requests = append(f.requests, req)
	return f.outcome, f.err
}

// runToolWithApprovalWithApprover 保留默认审批适配器，同时给测试注入 fake Approver。
func (s *Server) runToolWithApprovalWithApprover(ctx iris.Context, w aiStreamWriter, call aiToolCall, approver agent.Approver) any {
	p, req, _ := interactiveToolPipeline(s, ctx, call, approver)
	outcome := &agent.ToolOutcome{}
	if err := p.Run(ctx, req, outcome); err != nil {
		return map[string]any{"error": err.Error()}
	}
	return outcome.Result
}

func newS5IrisCtx(t *testing.T, s *Server) iris.Context {
	t.Helper()
	app := iris.New()
	require.NoError(t, app.Build())
	rec := newCaptureWriter()
	ictx := app.ContextPool.Acquire(rec, httptest.NewRequest(http.MethodPost, "http://pipeline.internal/", nil))
	ictx.Values().Set("userID", int64(1))
	ictx.Values().Set("orgID", int64(1))
	ictx.Values().Set("userName", "alice")
	ictx.Values().Set("orgName", "acme")
	ictx.Values().Set(aiRunCtxKey, context.Background())
	ictx.Values().Set(aiRunStateKey, &aiRunState{sessionID: "s1"})
	t.Cleanup(func() { app.ContextPool.Release(ictx) })
	return ictx
}

func TestToolPipelineStaticOrderAndErrors(t *testing.T) {
	srv, d, _, _ := newExecutionShadowTestServer(t, nil)
	orgID, userID := createTestOrgUser(t, d)
	rctx := pipeline.NewRunContext(orgID, userID)
	ctx := context.Background()

	// 未授权 + 非法路径：先报授权错误（guard 在 filepath 之前）
	_, err := srv.execPipelineTool(ctx, "write_file", map[string]any{"path": "../bad.md", "content": "x"}, pipeline.Definition{}, rctx)
	require.Error(t, err)
	assert.Contains(t, err.Error(), `write tool "write_file" must be listed in allowWrite`)

	// 授权后路径非法：再报路径校验错误
	_, err = srv.execPipelineTool(ctx, "write_file", map[string]any{"path": "../bad.md", "content": "x"}, pipeline.Definition{AllowWrite: []string{"write_file"}}, rctx)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid file path")

	// 未知工具
	_, err = srv.execPipelineTool(ctx, "not_exist_tool", map[string]any{}, pipeline.Definition{}, rctx)
	require.Error(t, err)
	assert.Equal(t, `unknown tool "not_exist_tool"`, err.Error())

	// 成功写入
	res, err := srv.execPipelineTool(ctx, "write_file", map[string]any{"path": "notes/ok.md", "content": "hi"}, pipeline.Definition{AllowWrite: []string{"write_file"}}, rctx)
	require.NoError(t, err)
	assert.Equal(t, true, res.(map[string]any)["ok"])
}

func TestToolPipelineInteractiveFakeApprover(t *testing.T) {
	srv := &Server{serDirAbs: t.TempDir()}
	ctx := newS5IrisCtx(t, srv)
	call := aiToolCall{ID: "c1", Function: aiToolCallFunction{Name: "write_file", Arguments: `{"path":"/a.md","content":"x"}`}}

	// fake approver decline -> 不执行工具
	fake := &fakeApprover{outcome: agent.ApprovalOutcome{Decision: agent.DecisionDecline, Error: "user declined this operation"}}
	res := srv.runToolWithApprovalWithApprover(ctx, &flushBuffer{}, call, fake)
	m, ok := res.(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "user declined this operation", m["error"])
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "c1", fake.requests[0].ID)
	assert.True(t, fake.requests[0].Rememberable)

	// fake approver approve -> 执行 write_file（&Server{} 无 userRoot，返回 invalid path；证明已过审批进入 execute）
	fake = &fakeApprover{outcome: agent.ApprovalOutcome{Decision: agent.DecisionApprove, Outcome: "approved"}}
	res = srv.runToolWithApprovalWithApprover(ctx, &flushBuffer{}, call, fake)
	m, _ = res.(map[string]any)
	assert.NotEqual(t, "user declined this operation", m["error"])
	assert.Equal(t, 1, len(fake.requests))

	// approver error -> 管线错误转 map
	boom := errors.New("coordinator down")
	fake = &fakeApprover{err: boom}
	res = srv.runToolWithApprovalWithApprover(ctx, &flushBuffer{}, call, fake)
	m, _ = res.(map[string]any)
	assert.Equal(t, "coordinator down", m["error"])
}
