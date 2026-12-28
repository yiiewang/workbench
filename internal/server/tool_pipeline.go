package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/kataras/iris/v12"

	"github.com/yiiewang/workbench/internal/agent"
	"github.com/yiiewang/workbench/internal/events"
	"github.com/yiiewang/workbench/internal/pipeline"
)

// serverToolStateKey 是 ToolRequest.Meta 中 server 私有 per-call 状态的键。
const serverToolStateKey = "serverToolState"

type toolRunState struct {
	tool         *aiTool
	needApproval bool
	grant        toolGrant
	hasGrant     bool
	args         map[string]any
}

func toolStateFrom(req *agent.ToolRequest) *toolRunState {
	st, _ := req.Meta[serverToolStateKey].(*toolRunState)
	return st
}

// approval_request / approval_resolved 事件发射器（绑定当前 SSE writer 与 execution shadow）。
func approvalEventEmitter(s *Server, w aiStreamWriter, run *aiRunState) func(name string, data map[string]any) {
	return func(name string, data map[string]any) {
		s.emitRunEvent(w, run, name, data)
		if name == "approval_request" {
			emitApprovalShadow(run, events.KindApprovalRequest, data)
		} else {
			emitApprovalShadow(run, events.KindApprovalResolved, data)
		}
	}
}

// interactiveToolPipeline 对应原 runToolWithApproval → execChatTool → execAITool 链路。
func interactiveToolPipeline(s *Server, ctx iris.Context, call aiToolCall, approver agent.Approver) (*agent.ToolPipeline, *agent.ToolRequest, *toolRunState) {
	state := &toolRunState{}
	req := &agent.ToolRequest{
		Call: agent.ToolCall{ID: call.ID, Name: call.Function.Name, Arguments: call.Function.Arguments},
		Meta: map[string]any{serverToolStateKey: state},
	}
	lookup := agent.ToolStageFunc{StageName: "lookup", Fn: func(_ context.Context, _ *agent.ToolRequest, outcome *agent.ToolOutcome, next func(context.Context) error) error {
		tool := s.aiToolByName(call.Function.Name)
		if tool == nil {
			outcome.Result = s.execAITool(ctx, call) // 未知工具保持原路径
			return nil
		}
		state.tool = tool
		return next(ctx)
	}}
	guard := agent.ToolStageFunc{StageName: "guard", Fn: func(_ context.Context, _ *agent.ToolRequest, outcome *agent.ToolOutcome, next func(context.Context) error) error {
		grant, hasGrant := currentToolGrantFromIris(ctx)
		if !hasGrant {
			grant = toolGrant{Profile: "chat", AllowApproval: true, Stack: []string{"agent:chat"}, Depth: 0}
		}
		state.grant, state.hasGrant = grant, hasGrant
		decision, reason := s.authorizeTool(*state.tool, grant)
		switch decision {
		case toolAuthAllow:
			state.needApproval = false
			return next(ctx)
		case toolAuthDeny:
			outcome.Result = map[string]any{"error": reason}
			return nil
		default:
			state.needApproval = true
			return next(ctx)
		}
	}}
	approval := agent.ToolStageFunc{StageName: "approval", Fn: func(_ context.Context, _ *agent.ToolRequest, outcome *agent.ToolOutcome, next func(context.Context) error) error {
		if !state.needApproval || approver == nil {
			return next(ctx)
		}
		run, _ := ctx.Values().Get(aiRunStateKey).(*aiRunState)
		scope := ""
		if run != nil {
			scope = aiApprovalScope(currentUserID(ctx), run.sessionID)
		}
		ap, err := approver.RequestApproval(aiToolRunCtx(ctx), agent.ApprovalRequest{
			ID: call.ID, SessionKey: scope, ToolName: call.Function.Name,
			Arguments: call.Function.Arguments, Rememberable: scope != "",
		})
		if err != nil {
			return err
		}
		if ap.Decision == agent.DecisionDecline {
			outcome.Result = map[string]any{"error": ap.Error}
			return nil
		}
		return next(ctx)
	}}
	execute := agent.ToolStageFunc{StageName: "execute", Fn: func(_ context.Context, _ *agent.ToolRequest, outcome *agent.ToolOutcome, _ func(context.Context) error) error {
		outcome.Result = s.execChatTool(ctx, call, *state.tool)
		return nil
	}}
	post := agent.ToolStageFunc{StageName: "post", Fn: func(_ context.Context, _ *agent.ToolRequest, _ *agent.ToolOutcome, _ func(context.Context) error) error {
		return nil // tool_result SSE/执行事件由 runAIChatToolRound 外层照旧发出
	}}
	return agent.NewToolPipeline(lookup, guard, approval, execute, post), req, state
}

// staticToolPipeline 对应原 execPipelineTool 顺序：lookup → guard → filepath → execute。
func staticToolPipeline(s *Server, ctx context.Context, name string, args map[string]any, def pipeline.Definition, rctx *pipeline.RunContext) (*agent.ToolPipeline, *agent.ToolRequest, *toolRunState) {
	state := &toolRunState{args: args}
	req := &agent.ToolRequest{
		Call: agent.ToolCall{Name: name},
		Meta: map[string]any{serverToolStateKey: state},
	}
	lookup := agent.ToolStageFunc{StageName: "lookup", Fn: func(_ context.Context, _ *agent.ToolRequest, outcome *agent.ToolOutcome, next func(context.Context) error) error {
		tool := s.aiToolByName(name)
		if tool == nil {
			outcome.Err = fmt.Errorf("unknown tool %q", name)
			return nil
		}
		state.tool = tool
		return next(ctx)
	}}
	guard := agent.ToolStageFunc{StageName: "guard", Fn: func(_ context.Context, _ *agent.ToolRequest, outcome *agent.ToolOutcome, next func(context.Context) error) error {
		grant, hasGrant := toolGrantFromContext(ctx)
		if !hasGrant {
			allowTools, allowEntries := s.splitAllowWrite(def.AllowWrite)
			grant = toolGrant{AllowTools: allowTools, AllowEntries: allowEntries}
		}
		state.grant, state.hasGrant = grant, hasGrant
		if decision, reason := s.authorizeTool(*state.tool, grant); decision != toolAuthAllow {
			if reason == "" {
				reason = fmt.Sprintf("write tool %q must be listed in allowWrite", state.tool.Name)
			}
			outcome.Err = fmt.Errorf("%s", reason)
			return nil
		}
		return next(ctx)
	}}
	filepath := agent.ToolStageFunc{StageName: "filepath", Fn: func(_ context.Context, _ *agent.ToolRequest, outcome *agent.ToolOutcome, next func(context.Context) error) error {
		if pipelineFileTools[name] {
			if err := validateFileStepPath(args); err != nil {
				outcome.Err = err
				return nil
			}
		}
		return next(ctx)
	}}
	execute := agent.ToolStageFunc{StageName: "execute", Fn: func(_ context.Context, _ *agent.ToolRequest, outcome *agent.ToolOutcome, _ func(context.Context) error) error {
		argsJSON, _ := json.Marshal(args)
		call := aiToolCall{
			ID:       "pipe-" + uuid.NewString(),
			Type:     "function",
			Function: aiToolCallFunction{Name: name, Arguments: string(argsJSON)},
		}
		result := s.withToolContext(ctx, rctx.OrgID, rctx.UserID, func(ictx iris.Context) any {
			if state.hasGrant {
				ictx.Values().Set("jobAllowWrite", grantAllowList(state.grant))
			} else {
				ictx.Values().Set("jobAllowWrite", def.AllowWrite)
			}
			return s.execAITool(ictx, call)
		})
		if m, ok := result.(map[string]any); ok {
			if e, ok := m["error"].(string); ok && e != "" {
				outcome.Err = errors.New(e)
				return nil
			}
		}
		outcome.Result = result
		return nil
	}}
	return agent.NewToolPipeline(lookup, guard, filepath, execute), req, state
}
