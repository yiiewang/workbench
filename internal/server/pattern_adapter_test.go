package server

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yiiewang/workbench/internal/events"
	"github.com/yiiewang/workbench/internal/pattern"
	"github.com/yiiewang/workbench/internal/workflow"
)

func TestSuggestAndConfirmPattern(t *testing.T) {
	srv, d, _, _ := newExecutionShadowTestServer(t, nil)
	ctx := context.Background()
	orgID, userID := createTestOrgUser(t, d)

	for i := 1; i <= 3; i++ {
		id := fmt.Sprintf("exec-%d", i)
		require.NoError(t, d.CreateExecution(ctx, events.Execution{
			ID: id, OrgID: orgID, UserID: userID, Kind: events.ExecutionKindAgent, Source: events.SourceChat,
		}))
		_, err := d.AppendEvent(ctx, events.Event{ExecutionID: id, Kind: events.KindToolCall,
			Payload: []byte(`{"id":"c1","name":"list_tasks","arguments":"{}"}`)})
		require.NoError(t, err)
		_, err = d.AppendEvent(ctx, events.Event{ExecutionID: id, Kind: events.KindToolCall,
			Payload: []byte(`{"id":"c2","name":"write_file","arguments":"{}"}`)})
		require.NoError(t, err)
		_, err = d.AppendEvent(ctx, events.Event{ExecutionID: id, Kind: events.KindAssistantMessage,
			Payload: []byte(`{"content":"https://secret.example.com/path"}`)})
		require.NoError(t, err)
		require.NoError(t, d.FinishExecution(ctx, id, events.StatusDone, "", ""))
	}
	// workflow 路径：step.started + step.finished 只产生一个信号
	require.NoError(t, d.CreateExecution(ctx, events.Execution{
		ID: "exec-wf", OrgID: orgID, UserID: userID, Kind: events.ExecutionKindAgent, Source: events.SourceAPI,
	}))
	_, err := d.AppendEvent(ctx, events.Event{ExecutionID: "exec-wf", Kind: events.KindStepStarted,
		Payload: []byte(`{"stepId":"s1","uses":"tool/list_tasks"}`)})
	require.NoError(t, err)
	_, err = d.AppendEvent(ctx, events.Event{ExecutionID: "exec-wf", Kind: events.KindStepFinished,
		Payload: []byte(`{"stepId":"s1","uses":"tool/list_tasks","status":"ok"}`)})
	require.NoError(t, err)
	require.NoError(t, d.FinishExecution(ctx, "exec-wf", events.StatusDone, "", ""))

	suggestions, err := srv.SuggestPatterns(ctx, orgID, userID)
	require.NoError(t, err)
	require.Len(t, suggestions, 1)
	s := suggestions[0]
	assert.Equal(t, 4, s.Count)
	assert.Equal(t, []string{"tool/list_tasks"}, s.Steps)
	assert.Equal(t, 3, s.ExcludedWriteSteps)
	assert.NotEmpty(t, s.Key)

	_, err = srv.ConfirmPattern(ctx, orgID, userID, "forged-key", "weekly")
	assert.ErrorIs(t, err, pattern.ErrPatternNotFound)

	res, err := srv.ConfirmPattern(ctx, orgID, userID, s.Key, "weekly")
	require.NoError(t, err)
	assert.Equal(t, "weekly", res.Workflow.Name)
	assert.Equal(t, "draft", res.Version.Status, "confirmation creates draft only, never publishes")
	assert.Empty(t, res.Simulate.Errors)
	versions, err := srv.workflows.ListVersions(ctx, orgID, userID, res.Workflow.ID)
	require.NoError(t, err)
	require.Len(t, versions, 1)

	assert.NotContains(t, fmt.Sprint(suggestions), "secret.example.com")
	assert.NotContains(t, fmt.Sprint(suggestions), "write_file")

	srv.patternsEnabled = false
	_, err = srv.SuggestPatterns(ctx, orgID, userID)
	assert.ErrorIs(t, err, workflow.ErrDisabled)
}
