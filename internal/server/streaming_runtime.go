package server

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/kataras/iris/v12"

	"github.com/yiiewang/workbench/internal/agent"
)

type sinkStreamWriter struct {
	sink agent.ChatSink
}

func (w sinkStreamWriter) Write(p []byte) (int, error) {
	if !w.sink.WriteRaw(string(p)) {
		return 0, io.ErrClosedPipe
	}
	return len(p), nil
}

func (w sinkStreamWriter) Flush() {}

// serverStreamingRuntime 承接 handleAIChat 主循环；自省路径仍留在 server。
type serverStreamingRuntime struct {
	s *Server
}

func (r *serverStreamingRuntime) Run(ctx context.Context, req agent.ChatRequest, sink agent.ChatSink) (agent.ChatRunResult, error) {
	var result agent.ChatRunResult
	result.RunStatus = "failed"
	opened := false
	maxRounds := normalizeMaxRounds(req.MaxRounds)
	trace := make([]aiTraceStep, 0)
	fillTrace := func() {
		result.Trace = make([]any, len(trace))
		for i := range trace {
			result.Trace[i] = trace[i]
		}
	}
	usageSum := aiUsage{}
	toolCallsUsed := 0

	for round := 0; ; round++ {
		forceAnswer := round >= maxRounds
		payload, ctxParts := req.PayloadForRound(round, toolCallsUsed, forceAnswer)
		stream, err := req.Stream(ctx, payload)
		if err != nil {
			kind := stream.ErrKind
			if kind == "" {
				kind = "upstream"
			}
			result.ErrKind, result.ErrStage = kind, kind
			result.ErrMsg = stream.ErrMsg
			if result.ErrMsg == "" {
				result.ErrMsg = err.Error()
			}
			result.DetailMsg = err.Error()
			result.RawErr = err
			if stream.RawErr != nil {
				result.RawErr = stream.RawErr
			}
			result.UpstreamFail = kind == "upstream"
			fillTrace()
			return result, err
		}
		if stream.StatusCode != http.StatusOK {
			result.ErrKind, result.ErrStage = "upstream", "upstream"
			result.UpstreamFail = true
			result.StatusCode = stream.StatusCode
			result.ErrMsg = "上游返回 " + stream.StatusText
			result.DetailMsg = fmt.Sprintf("upstream %s: %s", stream.StatusText, stream.Snippet)
			fillTrace()
			return result, nil
		}
		if !opened {
			if oerr := sink.Open(); oerr != nil {
				result.ErrKind, result.ErrStage, result.ErrMsg, result.DetailMsg, result.RawErr = "build", "build", "请求组装失败", oerr.Error(), oerr
				fillTrace()
				return result, oerr
			}
			opened = true
			result.Opened = true
		}
		reqStart := time.Now()
		reader := bufio.NewReaderSize(stream.Body, 16*1024)
		res, alive := forwardAIStream(sinkStreamWriter{sink: sink}, reader, func(delta string) {
			_ = sink.Delta(delta)
		})
		stream.Body.Close()
		if !alive {
			fillTrace()
			return result, nil
		}
		cb, _ := ctxParts.(aiContextBreakdown)
		model, _ := payload["model"].(string)
		step := aiTraceStep{
			Round:        round,
			Model:        model,
			TTFTMs:       res.TTFTMs,
			DurationMs:   time.Since(reqStart).Milliseconds(),
			FinishReason: res.FinishReason,
			Tools:        aiTraceToolNames(res.ToolCalls),
			Context:      &cb,
		}
		if res.Usage != nil {
			step.PromptTokens = res.Usage.PromptTokens
			step.CompletionTokens = res.Usage.CompletionTokens
			step.TotalTokens = res.Usage.TotalTokens
		}
		usageSum.PromptTokens += step.PromptTokens
		usageSum.CompletionTokens += step.CompletionTokens
		usageSum.TotalTokens += step.TotalTokens

		if req.ToolsOn && !forceAnswer && res.FinishReason == "tool_calls" && len(res.ToolCalls) > 0 {
			out, terr := req.ToolRound(ctx, sink, agent.ChatRoundInput{
				Content: res.Content, FinishReason: res.FinishReason,
				ToolCalls: aiToolCallsToAgent(res.ToolCalls), Round: round, MaxRounds: maxRounds,
			})
			if terr != nil {
				result.ErrKind, result.ErrMsg, result.DetailMsg, result.RawErr = "build", "请求组装失败", terr.Error(), terr
				fillTrace()
				return result, terr
			}
			step.ToolFailures = out.Failures
			trace = append(trace, step)
			toolCallsUsed += len(res.ToolCalls)
			continue
		}

		result.FinalContent = res.Content
		trace = append(trace, step)
		if usageSum.TotalTokens > 0 {
			_ = sink.Event("usage", usageSum)
		}
		_ = sink.SSE("trace", trace)
		if derr := sink.Done(); derr != nil {
			fillTrace()
			return result, nil
		}
		result.RunStatus = "done"
		result.Usage = agent.Usage{
			PromptTokens: usageSum.PromptTokens, CompletionTokens: usageSum.CompletionTokens, TotalTokens: usageSum.TotalTokens,
		}
		if req.Finish != nil {
			req.Finish(ctx)
		}
		fillTrace()
		return result, nil
	}
}

func aiToolCallsToAgent(calls []aiToolCall) []agent.ToolCall {
	out := make([]agent.ToolCall, 0, len(calls))
	for _, c := range calls {
		out = append(out, agent.ToolCall{ID: c.ID, Name: c.Function.Name, Arguments: c.Function.Arguments})
	}
	return out
}

func agentToolCallsToAI(calls []agent.ToolCall) []aiToolCall {
	out := make([]aiToolCall, 0, len(calls))
	for _, c := range calls {
		out = append(out, aiToolCall{ID: c.ID, Type: "function", Function: aiToolCallFunction{Name: c.Name, Arguments: c.Arguments}})
	}
	return out
}

func (s *Server) agentStreamingRuntime() agent.StreamingRuntime {
	if s != nil && s.agentStreamRT != nil {
		return s.agentStreamRT
	}
	return &serverStreamingRuntime{s: s}
}

// chatSinkAdapter 将 ChatSink 回调绑定到 iris SSE writer 与 aiRunState。
type chatSinkAdapter struct {
	s           *Server
	ctx         iris.Context
	w           aiStreamWriter
	run         *aiRunState
	prep        *aiChatPrep
	wroteHeader *bool
}

func (a *chatSinkAdapter) Open() error {
	openAIChatStream(a.ctx, a.s, a.w, a.run, a.prep)
	*a.wroteHeader = true
	return nil
}

func (a *chatSinkAdapter) WriteRaw(line string) bool {
	if _, err := io.WriteString(a.w, line); err != nil {
		return false
	}
	a.w.Flush()
	return true
}

func (a *chatSinkAdapter) Event(name string, data any) error {
	sseWriteEvent(a.w, name, data)
	a.run.addEvent(name, data)
	return nil
}

func (a *chatSinkAdapter) SSE(name string, data any) error {
	sseWriteEvent(a.w, name, data)
	return nil
}

func (a *chatSinkAdapter) Delta(text string) error {
	a.run.content.WriteString(text)
	a.run.maybeFlush(a.s)
	return nil
}

func (a *chatSinkAdapter) Done() error {
	if _, err := io.WriteString(a.w, "data: [DONE]\n\n"); err != nil {
		return err
	}
	a.w.Flush()
	return nil
}
