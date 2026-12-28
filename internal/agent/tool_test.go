package agent

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestToolPipelineOrderAndShortCircuit(t *testing.T) {
	var calls []string
	stage := func(name string, fn func(*ToolOutcome, func(context.Context) error) error) ToolStage {
		return ToolStageFunc{StageName: name, Fn: func(_ context.Context, _ *ToolRequest, outcome *ToolOutcome, next func(context.Context) error) error {
			calls = append(calls, name)
			return fn(outcome, next)
		}}
	}
	p := NewToolPipeline(
		stage("pre", func(_ *ToolOutcome, next func(context.Context) error) error { return next(context.Background()) }),
		stage("guard", func(out *ToolOutcome, _ func(context.Context) error) error {
			out.Result = map[string]any{"error": "denied"}
			return nil // short circuit
		}),
		stage("execute", func(out *ToolOutcome, _ func(context.Context) error) error {
			out.Result = "should not run"
			return nil
		}),
	)
	outcome := &ToolOutcome{}
	require.NoError(t, p.Run(context.Background(), &ToolRequest{}, outcome))
	assert.Equal(t, []string{"pre", "guard"}, calls)
	assert.Equal(t, map[string]any{"error": "denied"}, outcome.Result)

	// stage error propagates
	boom := errors.New("boom")
	pErr := NewToolPipeline(ToolStageFunc{StageName: "err", Fn: func(context.Context, *ToolRequest, *ToolOutcome, func(context.Context) error) error {
		return boom
	}})
	assert.ErrorIs(t, pErr.Run(context.Background(), &ToolRequest{}, &ToolOutcome{}), boom)

	// nil outcome / empty pipeline
	var empty *ToolPipeline
	require.NoError(t, empty.Run(context.Background(), &ToolRequest{}, nil))
	require.NoError(t, p.Run(context.Background(), &ToolRequest{}, nil))
}

func TestToolPipelineConcurrentRun(t *testing.T) {
	var count atomic.Int64
	p := NewToolPipeline(ToolStageFunc{StageName: "inc", Fn: func(_ context.Context, req *ToolRequest, out *ToolOutcome, next func(context.Context) error) error {
		count.Add(1)
		out.Result = req.Call.Name
		return next(context.Background())
	}})
	var wg atomic.Int64
	wg.Add(20)
	errs := make(chan error, 20)
	for i := 0; i < 20; i++ {
		go func() {
			defer wg.Add(-1)
			out := &ToolOutcome{}
			errs <- p.Run(context.Background(), &ToolRequest{Call: ToolCall{Name: "echo"}}, out)
			if out.Result != "echo" {
				errs <- errors.New("unexpected outcome")
			}
		}()
	}
	for wg.Load() > 0 {
	}
	close(errs)
	for err := range errs {
		require.NoError(t, err)
	}
	assert.Equal(t, int64(20), count.Load())
}
