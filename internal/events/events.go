package events

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"

	"github.com/google/uuid"
)

var (
	ErrDisabled               = errors.New("events: disabled")
	ErrExecutionNotFound      = errors.New("events: execution not found")
	ErrRecorderFinished       = errors.New("events: recorder already finished")
	ErrUnknownEventKind       = errors.New("events: unknown event kind")
	ErrEventOrder             = errors.New("events: event sequence is not strictly increasing")
	ErrUnsupportedEventFormat = errors.New("events: unsupported event format")
	ErrExecutionTerminal      = errors.New("events: execution already terminal")
	ErrInvalidPayload         = errors.New("events: invalid payload")
)

const (
	KindExecutionStarted = "execution.started"
	KindUserMessage      = "user.message"
	KindAssistantMessage = "assistant.message"
	KindAssistantAttempt = "assistant.attempt"
	KindToolCall         = "tool.call"
	KindToolResult       = "tool.result"
	KindApprovalRequest  = "approval.request"
	KindApprovalResolved = "approval.resolved"
	KindStepStarted      = "step.started"
	KindStepFinished     = "step.finished"
	KindStepSkipped      = "step.skipped"
	KindExecutionDone    = "execution.finished"

	ExecutionKindAgent    = "agent"
	ExecutionKindWorkflow = "workflow"

	SourceChat = "chat"
	SourcePet  = "pet"
	SourceAPI  = "api"
	SourceJob  = "job"
	SourceTool = "tool"
	SourceMail = "mail_advice"

	EventFormatV1 = 1

	StatusRunning     = "running"
	StatusDone        = "done"
	StatusFailed      = "failed"
	StatusCancelled   = "cancelled"
	StatusInterrupted = "interrupted"
)

// Execution 一次执行的元数据。
type Execution struct {
	ID                string
	OrgID             int64
	UserID            int64
	Kind              string
	Source            string
	Status            string
	ParentExecutionID string
	SessionID         string
	RunID             string
	Trigger           string
	InputJSON         []byte
	OutputJSON        []byte
	Error             string
	EventFormat       int
	StartedAt         string
	FinishedAt        string
	UpdatedAt         string
}

// Event 一条执行事件（execution_events 行）。
type Event struct {
	ExecutionID string
	Seq         int64
	TS          string
	Kind        string
	Actor       string
	Payload     json.RawMessage
	Ignorable   bool
}

// Store 持久化接口；S2 由 *db.DB 实现。
type Store interface {
	CreateExecution(ctx context.Context, exec Execution) error
	GetExecution(ctx context.Context, id string) (Execution, error)
	AppendEvent(ctx context.Context, evt Event) (Event, error)
	FinishExecution(ctx context.Context, id, status, outputJSON, errMsg string) error
	ListEvents(ctx context.Context, executionID string, afterSeq int64, limit int) ([]Event, error)
}

// Service 执行日志服务；enabled=false 或 store=nil 时全部操作为 no-op。
type Service struct {
	store   Store
	enabled bool
}

func NewService(store Store, enabled bool) *Service {
	return &Service{store: store, enabled: enabled && store != nil}
}

func (s *Service) Enabled() bool { return s != nil && s.enabled }

func normalizeExecution(exec Execution) (Execution, error) {
	if exec.ID == "" {
		exec.ID = uuid.NewString()
	}
	if exec.OrgID <= 0 || exec.UserID <= 0 {
		return exec, fmt.Errorf("%w: orgID/userID must be positive", ErrInvalidPayload)
	}
	if exec.Kind != ExecutionKindAgent && exec.Kind != ExecutionKindWorkflow {
		return exec, fmt.Errorf("%w: invalid execution kind %q", ErrInvalidPayload, exec.Kind)
	}
	if exec.Source == "" {
		return exec, fmt.Errorf("%w: source is required", ErrInvalidPayload)
	}
	if exec.Status == "" {
		exec.Status = StatusRunning
	}
	if exec.EventFormat <= 0 {
		exec.EventFormat = EventFormatV1
	}
	if len(exec.InputJSON) == 0 {
		exec.InputJSON = []byte("{}")
	}
	if !json.Valid(exec.InputJSON) {
		return exec, fmt.Errorf("%w: input_json is not valid JSON", ErrInvalidPayload)
	}
	if len(exec.OutputJSON) == 0 {
		exec.OutputJSON = []byte("{}")
	}
	return exec, nil
}

// StartExecution 创建 execution 并写入 execution.started 事件；禁用时返回 (nil,nil)。
func (s *Service) StartExecution(ctx context.Context, exec Execution) (*Recorder, error) {
	if !s.Enabled() {
		return nil, nil
	}
	exec, err := normalizeExecution(exec)
	if err != nil {
		return nil, err
	}
	if err := s.store.CreateExecution(ctx, exec); err != nil {
		return nil, err
	}
	payload, err := json.Marshal(map[string]any{
		"kind":      exec.Kind,
		"source":    exec.Source,
		"trigger":   exec.Trigger,
		"runId":     exec.RunID,
		"sessionId": exec.SessionID,
		"input":     json.RawMessage(exec.InputJSON),
	})
	if err == nil {
		_, err = s.store.AppendEvent(ctx, Event{
			ExecutionID: exec.ID, Kind: KindExecutionStarted, Actor: "runtime", Payload: payload,
		})
	}
	if err != nil {
		// execution.started 写入失败：best-effort 标记 failed，避免孤儿 running。
		_ = s.store.FinishExecution(ctx, exec.ID, StatusFailed, "{}", "execution.started append failed")
		return nil, err
	}
	return &Recorder{svc: s, executionID: exec.ID, log: slog.Default()}, nil
}

func (s *Service) GetExecution(ctx context.Context, id string) (Execution, error) {
	if !s.Enabled() {
		return Execution{}, ErrDisabled
	}
	return s.store.GetExecution(ctx, id)
}

// Messages 读取 execution 并重建模型消息。
func (s *Service) Messages(ctx context.Context, executionID string) ([]Message, error) {
	if !s.Enabled() {
		return nil, ErrDisabled
	}
	exec, err := s.store.GetExecution(ctx, executionID)
	if err != nil {
		return nil, err
	}
	if exec.EventFormat != EventFormatV1 {
		return nil, fmt.Errorf("%w: %d", ErrUnsupportedEventFormat, exec.EventFormat)
	}
	list, err := s.store.ListEvents(ctx, executionID, 0, 0)
	if err != nil {
		return nil, err
	}
	return DeriveMessages(list)
}

// Recorder 绑定单个 execution 的影子写入器；nil 方法安全 no-op。
type Recorder struct {
	svc         *Service
	executionID string
	log         *slog.Logger
	mu          sync.Mutex
	degraded    bool
	degradedErr error
	finished    atomic.Bool
}

func (r *Recorder) ExecutionID() string {
	if r == nil {
		return ""
	}
	return r.executionID
}

// Emit 追加一条事件；失败置 degraded 并返回错误（调用方忽略）。
func (r *Recorder) Emit(ctx context.Context, kind, actor string, payload any, ignorable bool) error {
	if r == nil || r.svc == nil || !r.svc.Enabled() {
		return nil
	}
	if r.finished.Load() {
		return ErrRecorderFinished
	}
	raw, err := marshalPayload(payload)
	if err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.degraded {
		return r.degradedErr
	}
	if r.finished.Load() {
		return ErrRecorderFinished
	}
	if _, err := r.svc.store.AppendEvent(ctx, Event{
		ExecutionID: r.executionID, Kind: kind, Actor: actor, Payload: raw, Ignorable: ignorable,
	}); err != nil {
		r.degraded = true
		r.degradedErr = err
		r.warn("append failed", err)
		return err
	}
	return nil
}

// Finish 写入终态与 execution.finished；即使已 degraded 仍尝试一次以关闭状态。
func (r *Recorder) Finish(ctx context.Context, status string, output any, errMsg string) error {
	if r == nil || r.svc == nil || !r.svc.Enabled() {
		return nil
	}
	switch status {
	case StatusDone, StatusFailed, StatusCancelled, StatusInterrupted:
	default:
		return fmt.Errorf("%w: invalid terminal status %q", ErrInvalidPayload, status)
	}
	outputRaw, err := marshalPayload(output)
	if err != nil {
		return err
	}
	if string(outputRaw) == "null" {
		outputRaw = []byte("{}")
	}
	evtPayload, err := json.Marshal(map[string]any{
		"status": status,
		"output": json.RawMessage(outputRaw),
		"error":  errMsg,
	})
	if err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.finished.Load() {
		return nil
	}
	r.finished.Store(true)
	var firstErr error
	if err := r.svc.store.FinishExecution(ctx, r.executionID, status, string(outputRaw), errMsg); err != nil {
		firstErr = err
		r.warn("finish execution failed", err)
	}
	if _, err := r.svc.store.AppendEvent(ctx, Event{
		ExecutionID: r.executionID, Kind: KindExecutionDone, Actor: "runtime", Payload: evtPayload,
	}); err != nil {
		if firstErr == nil {
			firstErr = err
		}
		r.warn("append execution.finished failed", err)
	}
	if firstErr != nil {
		r.degraded = true
		if r.degradedErr == nil {
			r.degradedErr = firstErr
		}
	}
	return firstErr
}

func (r *Recorder) warn(msg string, err error) {
	if r.log != nil {
		r.log.Warn("execution event shadow write failed", "execution", r.executionID, "msg", msg, "err", err)
	}
}

func marshalPayload(payload any) (json.RawMessage, error) {
	if payload == nil {
		return json.RawMessage("{}"), nil
	}
	if raw, ok := payload.(json.RawMessage); ok {
		if !json.Valid(raw) {
			return nil, fmt.Errorf("%w: invalid raw JSON", ErrInvalidPayload)
		}
		return raw, nil
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidPayload, err)
	}
	return raw, nil
}
