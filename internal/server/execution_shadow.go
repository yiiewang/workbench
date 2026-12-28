package server

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/yiiewang/workbench/internal/events"
	"github.com/yiiewang/workbench/internal/pipeline"
)

type executionRecorderCtxKey struct{}
type executionSourceCtxKey struct{}
type executionStepCtxKey struct{}

type executionSource struct {
	source  string
	trigger string
}

func withExecutionRecorder(ctx context.Context, rec *events.Recorder) context.Context {
	if rec == nil {
		return ctx
	}
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, executionRecorderCtxKey{}, rec)
}

func executionRecorderFromContext(ctx context.Context) *events.Recorder {
	if ctx == nil {
		return nil
	}
	rec, _ := ctx.Value(executionRecorderCtxKey{}).(*events.Recorder)
	return rec
}

func executionIDFromContext(ctx context.Context) string {
	rec := executionRecorderFromContext(ctx)
	if rec == nil {
		return ""
	}
	return rec.ExecutionID()
}

func withExecutionStep(ctx context.Context, stepID string) context.Context {
	if stepID == "" {
		return ctx
	}
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, executionStepCtxKey{}, stepID)
}

func executionStepIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	v, _ := ctx.Value(executionStepCtxKey{}).(string)
	return v
}

func withExecutionSource(ctx context.Context, source, trigger string) context.Context {
	if source == "" {
		source = events.SourceAPI
	}
	if trigger == "" {
		trigger = source
	}
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, executionSourceCtxKey{}, executionSource{source: source, trigger: trigger})
}

func executionSourceFromContext(ctx context.Context) (string, string) {
	if source, trigger, ok := executionSourceValueFromContext(ctx); ok {
		return source, trigger
	}
	return events.SourceAPI, events.SourceAPI
}

func executionSourceValueFromContext(ctx context.Context) (string, string, bool) {
	if ctx != nil {
		if src, ok := ctx.Value(executionSourceCtxKey{}).(executionSource); ok && src.source != "" {
			return src.source, src.trigger, true
		}
	}
	return "", "", false
}

// startExecution 创建影子 execution 并返回 Recorder；禁用/未装配/失败返回 nil（不影响主流程）。
func (s *Server) startExecution(ctx context.Context, exec events.Execution) *events.Recorder {
	if s == nil || s.execEvents == nil {
		return nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	rec, err := s.execEvents.StartExecution(ctx, exec)
	if err != nil {
		slog.Warn("execution shadow start failed", "kind", exec.Kind, "source", exec.Source, "err", err)
		return nil
	}
	return rec
}

// eventToolCalls 把 aiToolCall 转为事件 payload 的 toolCalls（arguments 保持 JSON 字符串）。
func eventToolCalls(calls []aiToolCall) []events.ToolCall {
	out := make([]events.ToolCall, 0, len(calls))
	for _, call := range calls {
		out = append(out, events.ToolCall{
			ID:        call.ID,
			Name:      call.Function.Name,
			Arguments: call.Function.Arguments,
		})
	}
	return out
}

type stepTrackState struct {
	status   string
	attempt  int
	attempts int
}

// executionStepTracker 通过 Runner.onStep 快照差分 + 最终结果对账生成步骤事件（不改 pipeline 包）。
type executionStepTracker struct {
	mu   sync.Mutex
	rec  *events.Recorder
	seen map[string]stepTrackState
}

func newExecutionStepTracker(rec *events.Recorder) *executionStepTracker {
	return &executionStepTracker{rec: rec, seen: make(map[string]stepTrackState)}
}

func (t *executionStepTracker) observe(results []pipeline.StepResult) {
	t.apply(results)
}

func (t *executionStepTracker) reconcile(results []pipeline.StepResult) {
	t.apply(results)
}

func (t *executionStepTracker) apply(results []pipeline.StepResult) {
	if t == nil || t.rec == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	for _, r := range results {
		prev, ok := t.seen[r.ID]
		switch r.Status {
		case "running":
			if ok && prev.status == "running" && prev.attempt == r.Attempt {
				continue
			}
			_ = t.rec.Emit(ctx, events.KindStepStarted, "runtime", map[string]any{
				"stepId":   r.ID,
				"uses":     r.Uses,
				"attempt":  r.Attempt,
				"attempts": r.Attempts,
			}, false)
			t.seen[r.ID] = stepTrackState{status: r.Status, attempt: r.Attempt, attempts: r.Attempts}
		case "ok", "failed":
			if ok && (prev.status == "ok" || prev.status == "failed") && prev.status == r.Status && prev.attempt == r.Attempt {
				continue
			}
			payload := map[string]any{
				"stepId":     r.ID,
				"uses":       r.Uses,
				"status":     r.Status,
				"attempt":    r.Attempt,
				"attempts":   r.Attempts,
				"durationMs": r.DurationMs,
			}
			if r.Error != "" {
				payload["error"] = r.Error
			}
			if r.Output != nil {
				payload["output"] = r.Output
			}
			_ = t.rec.Emit(ctx, events.KindStepFinished, "runtime", payload, false)
			t.seen[r.ID] = stepTrackState{status: r.Status, attempt: r.Attempt, attempts: r.Attempts}
		case "skipped":
			if ok && (prev.status == "skipped" || prev.status == "ok" || prev.status == "failed") {
				continue
			}
			_ = t.rec.Emit(ctx, events.KindStepSkipped, "runtime", map[string]any{
				"stepId":     r.ID,
				"uses":       r.Uses,
				"skippedBy":  r.SkippedBy,
				"skipReason": r.SkipReason,
			}, false)
			t.seen[r.ID] = stepTrackState{status: r.Status, attempt: r.Attempt, attempts: r.Attempts}
		}
	}
}

// emitApprovalShadow 把审批事件影子写入当前 run 的 execution（不影响主流程）。
func emitApprovalShadow(run *aiRunState, kind string, payload any) {
	if run == nil || run.execRecorder == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = run.execRecorder.Emit(ctx, kind, "runtime", payload, false)
}

// finishExecution 使用独立超时 context 收尾 execution（不依赖可能已取消的请求 ctx）。
func finishExecution(rec *events.Recorder, status string, output any, errMsg string) {
	if rec == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := rec.Finish(ctx, status, output, errMsg); err != nil && !errors.Is(err, events.ErrRecorderFinished) {
		slog.Warn("execution shadow finish failed", "execution", rec.ExecutionID(), "err", err)
	}
}

// summarizePipelineResults 提取步骤摘要用于 execution.finished output（不含大输出体）。
func summarizePipelineResults(results []pipeline.StepResult) []map[string]any {
	out := make([]map[string]any, 0, len(results))
	for _, r := range results {
		item := map[string]any{
			"stepId": r.ID,
			"uses":   r.Uses,
			"status": r.Status,
		}
		if r.Error != "" {
			item["error"] = r.Error
		}
		out = append(out, item)
	}
	return out
}
