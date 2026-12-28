package server

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yiiewang/workbench/internal/agent"
)

func TestApprovalAdapterBranches(t *testing.T) {
	s := &Server{}
	var reqs, ress []map[string]any
	adapter := &aiApprovalAdapter{
		s: s, userID: 1, timeout: 40 * time.Millisecond, run: nil,
		onRequest:  func(d map[string]any) { reqs = append(reqs, d) },
		onResolved: func(d map[string]any) { ress = append(ress, d) },
	}
	runCtx := context.Background()

	// session allowed -> only resolved
	s.aiApprovals.rememberLocked(aiApprovalScope(1, "s1"), "write_file")
	ap, err := adapter.RequestApproval(runCtx, agent.ApprovalRequest{ID: "a1", SessionKey: aiApprovalScope(1, "s1"), ToolName: "write_file", Rememberable: true})
	require.NoError(t, err)
	assert.True(t, ap.FromSessionAllow)
	assert.True(t, ap.Remembered)
	assert.Empty(t, reqs)
	require.Len(t, ress, 1)
	assert.Equal(t, map[string]any{"id": "a1", "outcome": "approved", "remembered": true}, ress[0])

	// decline
	go func() { time.Sleep(5 * time.Millisecond); s.aiApprovals.resolve("a2", 1, aiApprovalDecline) }()
	ap, err = adapter.RequestApproval(runCtx, agent.ApprovalRequest{ID: "a2", SessionKey: aiApprovalScope(1, "s1"), ToolName: "update_task", Rememberable: true})
	require.NoError(t, err)
	assert.Equal(t, agent.DecisionDecline, ap.Decision)
	assert.Equal(t, "declined", ap.Outcome)
	assert.Equal(t, "user declined this operation", ap.Error)
	require.Len(t, reqs, 1)
	assert.Equal(t, "a2", reqs[0]["id"])
	assert.Equal(t, "declined", ress[1]["outcome"])

	// allowSession remembered
	go func() { time.Sleep(5 * time.Millisecond); s.aiApprovals.resolve("a3", 1, aiApprovalAllowSession) }()
	ap, err = adapter.RequestApproval(runCtx, agent.ApprovalRequest{ID: "a3", SessionKey: aiApprovalScope(1, "s1"), ToolName: "write_file", Rememberable: true})
	require.NoError(t, err)
	assert.Equal(t, agent.DecisionApprove, ap.Decision)
	assert.True(t, ap.Remembered)
	assert.Equal(t, true, ress[2]["remembered"])

	// timeout
	ap, err = adapter.RequestApproval(runCtx, agent.ApprovalRequest{ID: "a4", SessionKey: aiApprovalScope(1, "s1"), ToolName: "update_task", Rememberable: true})
	require.NoError(t, err)
	assert.Equal(t, "timeout", ap.Outcome)
	assert.Equal(t, "user did not confirm within 5 minutes, operation cancelled", ap.Error)
	_, ok := s.aiApprovals.resolve("a4", 1, aiApprovalApprove)
	assert.False(t, ok, "pending must be removed on timeout")
	assert.Equal(t, "timeout", ress[3]["outcome"])

	// runCtx done -> event outcome "declined"
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	ap, err = adapter.RequestApproval(cancelled, agent.ApprovalRequest{ID: "a5", SessionKey: aiApprovalScope(1, "s1"), ToolName: "update_task", Rememberable: true})
	require.NoError(t, err)
	assert.Equal(t, "run_ended", ap.Outcome)
	assert.Equal(t, "运行已结束，写操作已跳过", ap.Error)
	assert.Equal(t, "declined", ress[4]["outcome"])
	_, ok = s.aiApprovals.resolve("a5", 1, aiApprovalApprove)
	assert.False(t, ok)
}
