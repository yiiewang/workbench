// Package capability 定义能力接口与 Registry；默认实现由 server 装配并在启动时注册。
// 本包只依赖标准库，不引用 server/db/config/iris 类型。
package capability

import (
	"context"
	"io"
)

const (
	NameFS     = "fs"
	NameLLM    = "llm"
	NameMCP    = "mcp"
	NameNotify = "notify"
	NameStore  = "store"
	NameWeb    = "web"
)

// FSError 是 FS Provider 的领域错误；Message 保持既有工具输出文案。
type FSError struct {
	Code    string
	Message string
	Size    int64
}

func (e *FSError) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

type FSScope struct {
	OrgID, UserID int64
	RootAbs       string
}

type FSEntry struct {
	Name  string
	IsDir bool
	Size  int64
}

type FSListResult struct {
	Path    string
	Entries []FSEntry
}

type FSReadResult struct {
	Path    string
	Size    int64
	Offset  int64
	Content string
	HasMore bool
	Next    int64
}

type FSWriteResult struct {
	Path        string
	Bytes       int
	Overwritten bool
}

type FSHit struct {
	Path      string
	StartLine int
	Content   string
}

type FSSearchResult struct {
	Hits []FSHit
}

type FS interface {
	Name() string
	List(ctx context.Context, scope FSScope, path string) (FSListResult, *FSError)
	Read(ctx context.Context, scope FSScope, path string, offset int64, limit int) (FSReadResult, *FSError)
	Write(ctx context.Context, scope FSScope, path, content string, maxBytes int) (FSWriteResult, *FSError)
	Search(ctx context.Context, scope FSScope, query string, topK int) (FSSearchResult, *FSError)
}

type LLMGateway struct {
	BaseURL  string
	APIKey   string
	Model    string
	Thinking *bool
}

type LLMRequest struct {
	Gateway  LLMGateway
	Payload  map[string]any
	Thinking bool
}

type Delta struct {
	Kind string
	Text string
}

type LLMToolCall struct {
	Type      string
	ID        string
	Name      string
	Arguments string
}

type LLMUsage struct {
	PromptTokens     int64
	CompletionTokens int64
	TotalTokens      int64
}

type LLMResponse struct {
	Content      string
	Reasoning    string
	FinishReason string
	ToolCalls    []LLMToolCall
	Usage        *LLMUsage
}

// StreamRequest 原生流式上游请求；Payload 已构造完整，Provider 不改写。
type StreamRequest struct {
	Gateway LLMGateway
	Payload map[string]any
	Headers map[string]string // 仅白名单 X-QA-Id/X-Session-Id
}

// StreamResponse 上游流式建连结果；非 200 时 Body 为 nil，Snippet 为前 1024 字节。
type StreamResponse struct {
	StatusCode int
	StatusText string        // 等于 net/http resp.Status
	Body       io.ReadCloser // 仅 200 时非 nil，由调用方关闭
	Snippet    string
	ErrKind    string // 非 200 时固定 "upstream"
}

// StreamError 区分请求构造错误（build）与上游建连/传输错误（upstream）。
type StreamError struct {
	Kind string
	Err  error
}

func (e *StreamError) Error() string { return e.Err.Error() }
func (e *StreamError) Unwrap() error { return e.Err }

type LLM interface {
	Name() string
	Round(ctx context.Context, req LLMRequest, onDelta func(Delta)) (LLMResponse, error)
	OpenStream(ctx context.Context, req StreamRequest) (StreamResponse, error)
}

type MCPAnnotations struct {
	ReadOnlyHint bool
}

type MCPTool struct {
	Name        string
	Description string
	InputSchema map[string]any
	Annotations MCPAnnotations
}

type MCP interface {
	Name() string
	ListTools(ctx context.Context, server string) ([]MCPTool, error)
	Call(ctx context.Context, server, tool string, args map[string]any) (string, error)
}

type NotifyScope struct {
	OrgID, UserID int64
	UserName      string
	AllowWrite    []string
}

type NotifyRequest struct {
	Scope   NotifyScope
	Subject string
	Body    string
	To      string
	CC      []string
	Source  string
}

type NotifyResult struct {
	Recipient string
	CCSent    []string
}

type Notify interface {
	Name() string
	Send(ctx context.Context, req NotifyRequest) (NotifyResult, error)
}

type StoreWriteRequest struct {
	OrgID, UserID int64
	RootAbs       string
	Path          string
	ProducedBy    string
	ExecutionID   string
	StepID        string
}

type StoreArtifact struct {
	ID, WorkspaceID, Path, Kind, SHA256, ProducedBy, ExecutionID, StepID string
	OrgID, UserID                                                        int64
	SizeBytes                                                            int64
	Version                                                              int
	CreatedAt, UpdatedAt                                                 string
}

type Store interface {
	Name() string
	RecordWrite(ctx context.Context, req StoreWriteRequest) error
	MovePath(ctx context.Context, orgID, userID int64, oldPath, newPath string) error
	DeletePath(ctx context.Context, orgID, userID int64, path string) error
	RenameTaskRefs(ctx context.Context, orgID, userID int64, oldPath, newPath string) (int, error)
	ListByTask(ctx context.Context, orgID, userID int64, taskID string) ([]StoreArtifact, error)
}

type WebSearchRequest struct {
	Query string
	TopK  int
}

type WebResult struct {
	Title   string
	URL     string
	Snippet string
}

type WebFetchRequest struct {
	URL string
}

type WebFetchResult struct {
	URL     string
	Title   string
	Content string
}

type Web interface {
	Name() string
	Search(ctx context.Context, req WebSearchRequest) ([]WebResult, error)
	Fetch(ctx context.Context, req WebFetchRequest) (WebFetchResult, error)
}
