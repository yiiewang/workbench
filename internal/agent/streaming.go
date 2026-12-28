package agent

import (
	"context"
	"io"
)

// ChatRoundInput 一轮工具调用所需的最小信息；具体消息/SSE/执行事件由 server ToolRound 完成。
type ChatRoundInput struct {
	Content      string
	FinishReason string
	ToolCalls    []ToolCall
	Round        int
	MaxRounds    int
}

// ChatRoundOutput 工具轮统计。
type ChatRoundOutput struct {
	Failures int
}

// ChatRequest 流式对话运行请求；payload/stream/tool/finish 均由 server 适配层提供。
type ChatRequest struct {
	Kind      string // "chat" | "pet_chat"
	MaxRounds int
	ToolsOn   bool
	// PayloadForRound 按 (round, toolCallsUsed, forceAnswer) 返回完整 payload 与上下文构成。
	PayloadForRound func(round, toolCallsUsed int, forceAnswer bool) (map[string]any, any)
	// Stream 调用 capability.LLM.OpenStream；error 非 nil 时 ChatStream 携带 ErrKind/ErrMsg/RawErr。
	Stream func(ctx context.Context, payload map[string]any) (ChatStream, error)
	// ToolRound 执行完整工具轮（等价 runAIChatToolRound）。
	ToolRound func(ctx context.Context, sink ChatSink, in ChatRoundInput) (ChatRoundOutput, error)
	// Finish 仅在 RunStatus=="done" 且 Done 成功后调用一次；server 适配层读 run.content.String() 触发记忆抽取。
	Finish func(ctx context.Context)
	Logf   func(format string, args ...any)
}

// ChatStream 上游流式响应；error 时 ErrKind/ErrMsg/RawErr 由 server 适配器填充。
type ChatStream struct {
	StatusCode int
	StatusText string
	Snippet    string
	Body       io.ReadCloser // 200 时非 nil
	ErrKind    string        // "" | "build" | "upstream"
	ErrMsg     string
	RawErr     error
}

// ChatSink 输出/事件回调；由 server 适配层绑定 SSE writer、aiRunState 与心跳。
type ChatSink interface {
	Open() error                       // 首次 200 后调用；默认实现恒 nil
	WriteRaw(line string) bool         // 镜像原始 SSE 行，返回 err==nil
	Event(name string, data any) error // sseWriteEvent + run.addEvent（无额外 flush）
	SSE(name string, data any) error   // 仅 sseWriteEvent
	Delta(text string) error           // run.content.WriteString + maybeFlush
	Done() error                       // data: [DONE] + Flush
}

// ChatRunResult 流式运行终态；Trace 元素为 serverStreamingRuntime 构造的 aiTraceStep 值。
type ChatRunResult struct {
	Opened       bool
	RunStatus    string // "done" | "failed"
	ErrKind      string // "" | "build" | "upstream"
	ErrStage     string // "marshal" | "build" | "upstream"
	ErrMsg       string
	DetailMsg    string
	UpstreamFail bool
	StatusCode   int
	RawErr       error `json:"-"`
	FinalContent string
	Trace        []any
	Usage        Usage
}

// StreamingRuntime 流式对话执行抽象。
type StreamingRuntime interface {
	Run(ctx context.Context, req ChatRequest, sink ChatSink) (ChatRunResult, error)
}
