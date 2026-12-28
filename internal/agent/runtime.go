package agent

import "context"

// Message Runtime 内部对话消息。
type Message struct {
	Role       string
	Content    string
	ToolCallID string
	ToolCalls  []ToolCall
}

// ToolDescriptor 模型可见工具的元数据。
type ToolDescriptor struct {
	Name   string
	Desc   string
	Params map[string]any
}

// Usage 一次运行的 token 统计。
type Usage struct {
	PromptTokens     int64 `json:"prompt_tokens"`
	CompletionTokens int64 `json:"completion_tokens"`
	TotalTokens      int64 `json:"total_tokens"`
}

// RunRequest 非流式 Agent 运行请求。
type RunRequest struct {
	Kind      string // "pipeline_llm" | "pet_reactor" | "mail_advice"（观测分类）
	StepID    string
	OrgID     int64
	UserID    int64
	System    string
	Prompt    string
	ToolNames []string
	Tools     []ToolDescriptor
	MaxRounds int
	Thinking  *bool
	// Logf 输出步骤日志（nil = 丢弃），server 绑定 rctx.Logf(stepID, ...)。
	Logf func(format string, args ...any)
	// Options 承载 server 私有适配数据；契约不解析其内容。
	Options map[string]any
}

// RunResult 运行结果；错误路径仍保留部分 Reasoning/Usage/Rounds/ToolCallsUsed，Content 为空。
type RunResult struct {
	Content       string
	Reasoning     string
	Usage         Usage
	Rounds        int
	ToolCallsUsed int
}

// EventSink 可选观测回调（S5-1 调用方传 nil）。
type EventSink interface {
	OnDelta(kind, text string)
	OnRound(round int, finish string, contentChars, reasoningChars int)
	OnToolCall(call ToolCall)
	OnToolResult(call ToolCall, resultBytes int, durationMs int64, errMsg string)
}

// ToolExecutor 执行 Runtime 产生的一次工具调用。
type ToolExecutor interface {
	ExecuteTool(ctx context.Context, call ToolCall, req *RunRequest) any
}

// ToolExecutorFunc 适配函数类型为 ToolExecutor。
type ToolExecutorFunc func(ctx context.Context, call ToolCall, req *RunRequest) any

func (f ToolExecutorFunc) ExecuteTool(ctx context.Context, call ToolCall, req *RunRequest) any {
	return f(ctx, call, req)
}

// Runtime 非流式 Agent 执行抽象。
type Runtime interface {
	Run(ctx context.Context, req RunRequest, executor ToolExecutor, sink EventSink) (RunResult, error)
}
