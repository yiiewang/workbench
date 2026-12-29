package server

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yiiewang/workbench/internal/events"
	"github.com/yiiewang/workbench/internal/sessionverify"
)

func TestVerifyRunDirectComparison(t *testing.T) {
	srv, d, _, _ := newExecutionShadowTestServer(t, nil)
	ctx := context.Background()
	orgID, userID := createTestOrgUser(t, d)
	sessionJSON := `[{"clientMsgId":"u1","role":"user","content":"hi"},{"clientMsgId":"a1","role":"assistant","content":"done"}]`
	dbSessionID, err := d.CreateAISession(ctx, orgID, userID, "title", sessionJSON)
	require.NoError(t, err)

	runID := "run-verify-1"
	require.NoError(t, d.CreateAIRun(ctx, orgID, userID, runID, "", "", dbSessionID))
	rec, err := srv.execEvents.StartExecution(ctx, events.Execution{
		OrgID: orgID, UserID: userID, Kind: events.ExecutionKindAgent, Source: events.SourceChat,
		RunID: runID, SessionID: "sess-1",
	})
	require.NoError(t, err)
	require.NotNil(t, rec)
	require.NoError(t, rec.Emit(ctx, events.KindUserMessage, "user", map[string]any{"content": "hi"}, false))
	require.NoError(t, rec.Emit(ctx, events.KindAssistantMessage, "assistant", map[string]any{"content": "done"}, false))
	require.NoError(t, rec.Finish(ctx, events.StatusDone, map[string]any{"content": "done"}, ""))

	rows, err := sessionverify.ParseSessionMessagesJSON(json.RawMessage(sessionJSON))
	require.NoError(t, err)
	diff, err := srv.VerifyRun(ctx, orgID, userID, rec.ExecutionID(), rows)
	require.NoError(t, err)
	assert.True(t, diff.OK(), "diff=%+v", diff.Items)

	// mismatch content
	badRows, err := sessionverify.ParseSessionMessagesJSON(json.RawMessage(`[{"role":"user","content":"hi"},{"role":"assistant","content":"other"}]`))
	require.NoError(t, err)
	diff, err = srv.VerifyRun(ctx, orgID, userID, rec.ExecutionID(), badRows)
	require.NoError(t, err)
	assert.False(t, diff.OK())
	assert.Equal(t, "content", diff.Items[0].Field)

	// owner mismatch
	_, err = srv.VerifyRun(ctx, orgID, userID+999, rec.ExecutionID(), rows)
	require.ErrorContains(t, err, "owner mismatch")

	// missing sessionRows window
	_, err = srv.VerifyRun(ctx, orgID, userID, rec.ExecutionID(), nil)
	require.ErrorContains(t, err, "sessionRows window required")

	// missing execution
	_, err = srv.VerifyRun(ctx, orgID, userID, "not-an-execution", rows)
	require.Error(t, err)

	// disabled events service
	srv.execEvents = nil
	_, err = srv.VerifyRun(ctx, orgID, userID, rec.ExecutionID(), rows)
	assert.ErrorIs(t, err, events.ErrDisabled)
}

func TestVerifyRunGuards(t *testing.T) {
	srv, d, _, _ := newExecutionShadowTestServer(t, nil)
	ctx := context.Background()
	orgID, userID := createTestOrgUser(t, d)
	rows := []sessionverify.RawSessionMessage{{Role: "user", Content: "hi"}}

	// missing run_id
	rec, err := srv.execEvents.StartExecution(ctx, events.Execution{
		OrgID: orgID, UserID: userID, Kind: events.ExecutionKindAgent, Source: events.SourceChat,
	})
	require.NoError(t, err)
	_, err = srv.VerifyRun(ctx, orgID, userID, rec.ExecutionID(), rows)
	require.ErrorContains(t, err, "no run_id")

	// ai_runs row missing
	rec2, err := srv.execEvents.StartExecution(ctx, events.Execution{
		OrgID: orgID, UserID: userID, Kind: events.ExecutionKindAgent, Source: events.SourceChat, RunID: "run-x",
	})
	require.NoError(t, err)
	_, err = srv.VerifyRun(ctx, orgID, userID, rec2.ExecutionID(), rows)
	require.ErrorContains(t, err, "ai run not found")

	// non-done status (after run row and db_session_id exist)
	require.NoError(t, d.CreateAIRun(ctx, orgID, userID, "run-x", "", "", 11))
	_, err = srv.VerifyRun(ctx, orgID, userID, rec2.ExecutionID(), rows)
	require.ErrorContains(t, err, "execution not done")

	// done, but db_session_id == 0 on another run
	require.NoError(t, d.CreateAIRun(ctx, orgID, userID, "run-y", "", "", 0))
	rec3, err := srv.execEvents.StartExecution(ctx, events.Execution{
		OrgID: orgID, UserID: userID, Kind: events.ExecutionKindAgent, Source: events.SourceChat, RunID: "run-y",
	})
	require.NoError(t, err)
	require.NoError(t, rec3.Finish(ctx, events.StatusDone, map[string]any{}, ""))
	_, err = srv.VerifyRun(ctx, orgID, userID, rec3.ExecutionID(), rows)
	require.ErrorContains(t, err, "no db_session_id")
}
