package server

import (
	"context"
	"log/slog"
	"time"

	"github.com/kataras/iris/v12"

	"github.com/yiiewang/workbench/internal/agent"
)

// aiApprovalAdapter 适配 aiApprovalHub 与审批事件发射；RequestApproval 接收 aiToolRunCtx。
type aiApprovalAdapter struct {
	s          *Server
	ctx        iris.Context
	userID     int64
	timeout    time.Duration
	run        *aiRunState
	onRequest  func(map[string]any)
	onResolved func(map[string]any)
}

func (a *aiApprovalAdapter) Name() string { return "default" }

func (a *aiApprovalAdapter) RequestApproval(runCtx context.Context, req agent.ApprovalRequest) (agent.ApprovalOutcome, error) {
	if a.s.aiApprovals.allowed(req.SessionKey, req.ToolName) {
		a.onResolved(map[string]any{"id": req.ID, "outcome": "approved", "remembered": true})
		return agent.ApprovalOutcome{
			Decision: agent.DecisionApprove, Outcome: "approved",
			Remembered: true, FromSessionAllow: true,
		}, nil
	}
	ch := a.s.aiApprovals.create(req.ID, a.userID, req.SessionKey, req.ToolName)
	a.onRequest(map[string]any{
		"id": req.ID, "name": req.ToolName, "arguments": req.Arguments, "rememberable": req.Rememberable,
	})
	timer := time.NewTimer(a.timeout)
	defer timer.Stop()

	var decision aiApprovalDecision
	var outcome agent.ApprovalOutcome
	select {
	case decision = <-ch:
		if decision == aiApprovalDecline {
			outcome = agent.ApprovalOutcome{
				Decision: agent.DecisionDecline, Outcome: "declined", Error: "user declined this operation",
			}
		} else {
			outcome = agent.ApprovalOutcome{Decision: agent.DecisionApprove, Outcome: "approved"}
			if decision == aiApprovalAllowSession && req.SessionKey != "" {
				outcome.Remembered = true
			}
		}
	case <-timer.C:
		a.s.aiApprovals.remove(req.ID)
		outcome = agent.ApprovalOutcome{
			Decision: agent.DecisionDecline, Outcome: "timeout",
			Error: "user did not confirm within 5 minutes, operation cancelled",
		}
	case <-runCtx.Done():
		a.s.aiApprovals.remove(req.ID)
		slog.Info("ai approval aborted", "tool", req.ToolName, "reason", "run ended")
		outcome = agent.ApprovalOutcome{
			Decision: agent.DecisionDecline, Outcome: "run_ended", Error: "运行已结束，写操作已跳过",
		}
	}
	eventOutcome := outcome.Outcome
	if eventOutcome == "run_ended" {
		eventOutcome = "declined"
	}
	resolved := map[string]any{"id": req.ID, "outcome": eventOutcome}
	if outcome.Remembered {
		resolved["remembered"] = true
	}
	a.onResolved(resolved)
	return outcome, nil
}
