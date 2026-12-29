package server

import (
	"context"
	"errors"
	"log/slog"

	"github.com/yiiewang/workbench/internal/events"
	"github.com/yiiewang/workbench/internal/sessionverify"
)

// VerifyRun 只读对比一次成功 chat execution 的派生消息与调用方提供的会话窗口消息。
// 不切 ai_sessions 读路径、不修改数据、不接入 HTTP 路由；sessionRows 必须显式传入。
func (s *Server) VerifyRun(ctx context.Context, orgID, userID int64, executionID string, sessionRows []sessionverify.RawSessionMessage) (sessionverify.Diff, error) {
	if s == nil || s.execEvents == nil || !s.execEvents.Enabled() {
		return sessionverify.Diff{}, events.ErrDisabled
	}
	exec, err := s.execEvents.GetExecution(ctx, executionID)
	if err != nil {
		return sessionverify.Diff{}, err
	}
	if exec.OrgID != orgID || exec.UserID != userID {
		return sessionverify.Diff{}, errors.New("session verify: execution owner mismatch")
	}
	if exec.RunID == "" {
		return sessionverify.Diff{}, errors.New("session verify: execution has no run_id")
	}
	run, ok, err := s.db.GetAIRun(ctx, orgID, userID, exec.RunID)
	if err != nil {
		return sessionverify.Diff{}, err
	}
	if !ok {
		return sessionverify.Diff{}, errors.New("session verify: ai run not found")
	}
	if run.DBSessionID == 0 {
		return sessionverify.Diff{}, errors.New("session verify: run has no db_session_id")
	}
	if exec.Status != events.StatusDone {
		return sessionverify.Diff{}, errors.New("session verify: execution not done")
	}
	if len(sessionRows) == 0 {
		return sessionverify.Diff{}, errors.New("session verify: sessionRows window required")
	}
	derived, err := s.execEvents.Messages(ctx, executionID)
	if err != nil {
		return sessionverify.Diff{}, err
	}
	evts := make([]sessionverify.DerivedEvent, 0, len(derived))
	for _, m := range derived {
		calls := make([]sessionverify.ToolCall, 0, len(m.ToolCalls))
		for _, c := range m.ToolCalls {
			calls = append(calls, sessionverify.ToolCall{ID: c.ID, Name: c.Name, Arguments: c.Arguments})
		}
		evts = append(evts, sessionverify.DerivedEvent{
			Role: m.Role, Content: m.Content, ToolCallID: m.ToolCallID, ToolCalls: calls,
		})
	}
	diff := sessionverify.CompareSessionRun(sessionverify.NormalizeSessionRows(sessionRows), sessionverify.NormalizeDerived(evts))
	if !diff.OK() {
		slog.Warn("session verify mismatch", "execution", executionID, "dbSession", run.DBSessionID, "items", diff.Items)
	}
	return diff, nil
}
