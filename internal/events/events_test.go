package events

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDeriveMessages(t *testing.T) {
	events := []Event{
		{Seq: 1, Kind: KindExecutionStarted, Payload: json.RawMessage(`{}`)},
		{Seq: 2, Kind: KindUserMessage, Payload: json.RawMessage(`{"content":"hi"}`)},
		{Seq: 3, Kind: KindAssistantMessage, Payload: json.RawMessage(`{"content":"calling","toolCalls":[{"id":"c1","name":"read_file","arguments":"{\"path\":\"a\"}"}]}`)},
		{Seq: 4, Kind: KindToolCall, Payload: json.RawMessage(`{"id":"c1","name":"read_file","arguments":"{\"path\":\"a\"}"}`)},
		{Seq: 5, Kind: KindToolResult, Payload: json.RawMessage(`{"id":"c1","name":"read_file","result":{"ok":true}}`)},
		{Seq: 6, Kind: KindApprovalRequest, Payload: json.RawMessage(`{}`)},
		{Seq: 7, Kind: KindAssistantAttempt, Payload: json.RawMessage(`{"error":"retry"}`)},
		{Seq: 8, Kind: KindAssistantMessage, Payload: json.RawMessage(`{"content":"done"}`)},
		{Seq: 9, Kind: KindExecutionDone, Payload: json.RawMessage(`{"status":"done"}`)},
	}
	msgs, err := DeriveMessages(events)
	require.NoError(t, err)
	require.Len(t, msgs, 4)
	assert.Equal(t, Message{Role: "user", Content: "hi"}, msgs[0])
	assert.Equal(t, "assistant", msgs[1].Role)
	assert.Equal(t, "calling", msgs[1].Content)
	require.Len(t, msgs[1].ToolCalls, 1)
	assert.Equal(t, ToolCall{ID: "c1", Name: "read_file", Arguments: `{"path":"a"}`}, msgs[1].ToolCalls[0])
	assert.Equal(t, Message{Role: "tool", ToolCallID: "c1", Content: `{"ok":true}`}, msgs[2])
	assert.Equal(t, Message{Role: "assistant", Content: "done"}, msgs[3])

	// 空事件
	empty, err := DeriveMessages(nil)
	require.NoError(t, err)
	assert.Empty(t, empty)

	// 多工具调用保留在同一个 assistant 消息
	multi := []Event{{Seq: 1, Kind: KindAssistantMessage, Payload: json.RawMessage(`{"content":"","toolCalls":[{"id":"a","name":"x","arguments":"{}"},{"id":"b","name":"y","arguments":"{}"}]}`)}}
	msgs, err = DeriveMessages(multi)
	require.NoError(t, err)
	require.Len(t, msgs, 1)
	assert.Len(t, msgs[0].ToolCalls, 2)
}

func TestDeriveMessagesErrors(t *testing.T) {
	// 乱序/重复 seq
	_, err := DeriveMessages([]Event{{Seq: 2, Kind: KindUserMessage, Payload: json.RawMessage(`{"content":"a"}`)}, {Seq: 2, Kind: KindUserMessage, Payload: json.RawMessage(`{"content":"b"}`)}})
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrEventOrder)

	// 未知 kind：ignorable=false 报错
	_, err = DeriveMessages([]Event{{Seq: 1, Kind: "future.event", Payload: json.RawMessage(`{}`)}})
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrUnknownEventKind)

	// 未知 kind：ignorable=true 跳过
	msgs, err := DeriveMessages([]Event{
		{Seq: 1, Kind: "future.event", Ignorable: true, Payload: json.RawMessage(`{}`)},
		{Seq: 2, Kind: KindUserMessage, Payload: json.RawMessage(`{"content":"ok"}`)},
	})
	require.NoError(t, err)
	require.Len(t, msgs, 1)
	assert.Equal(t, "ok", msgs[0].Content)

	// 非法 JSON payload
	_, err = DeriveMessages([]Event{{Seq: 1, Kind: KindUserMessage, Payload: json.RawMessage(`{bad`)}})
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrInvalidPayload)
}

// memStore 内存版 Store，供 Service/Recorder 单测使用。
type memStore struct {
	mu          sync.Mutex
	execs       map[string]Execution
	events      map[string][]Event
	finishCalls int
	appendCalls int
	createErr   error
	appendErr   func(evt Event) error
	finishErr   error
	getErr      error
}

func newMemStore() *memStore {
	return &memStore{execs: make(map[string]Execution), events: make(map[string][]Event)}
}

func (m *memStore) CreateExecution(_ context.Context, exec Execution) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.createErr != nil {
		return m.createErr
	}
	m.execs[exec.ID] = exec
	return nil
}

func (m *memStore) GetExecution(_ context.Context, id string) (Execution, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.getErr != nil {
		return Execution{}, m.getErr
	}
	exec, ok := m.execs[id]
	if !ok {
		return Execution{}, ErrExecutionNotFound
	}
	return exec, nil
}

func (m *memStore) AppendEvent(_ context.Context, evt Event) (Event, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.appendCalls++
	if m.appendErr != nil {
		if err := m.appendErr(evt); err != nil {
			return Event{}, err
		}
	}
	if _, ok := m.execs[evt.ExecutionID]; !ok {
		return Event{}, ErrExecutionNotFound
	}
	evt.Seq = int64(len(m.events[evt.ExecutionID]) + 1)
	evt.TS = "2026-12-25 00:00:00"
	m.events[evt.ExecutionID] = append(m.events[evt.ExecutionID], evt)
	return evt, nil
}

func (m *memStore) FinishExecution(_ context.Context, id, status, outputJSON, errMsg string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.finishCalls++
	if m.finishErr != nil {
		return m.finishErr
	}
	exec, ok := m.execs[id]
	if !ok {
		return ErrExecutionNotFound
	}
	exec.Status = status
	exec.OutputJSON = []byte(outputJSON)
	exec.Error = errMsg
	m.execs[id] = exec
	return nil
}

func (m *memStore) ListEvents(_ context.Context, executionID string, afterSeq int64, limit int) ([]Event, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Event, 0)
	for _, evt := range m.events[executionID] {
		if evt.Seq > afterSeq {
			out = append(out, evt)
			if limit > 0 && len(out) >= limit {
				break
			}
		}
	}
	return out, nil
}

func TestServiceDisabledAndNormalize(t *testing.T) {
	// 禁用
	svc := NewService(nil, true)
	assert.False(t, svc.Enabled())
	rec, err := svc.StartExecution(context.Background(), Execution{})
	require.NoError(t, err)
	assert.Nil(t, rec)
	_, err = svc.Messages(context.Background(), "x")
	assert.ErrorIs(t, err, ErrDisabled)
	_, err = svc.GetExecution(context.Background(), "x")
	assert.ErrorIs(t, err, ErrDisabled)

	svcOff := NewService(newMemStore(), false)
	assert.False(t, svcOff.Enabled())
	rec, err = svcOff.StartExecution(context.Background(), Execution{})
	require.NoError(t, err)
	assert.Nil(t, rec)

	// 默认值归一与校验
	store := newMemStore()
	svc = NewService(store, true)
	rec, err = svc.StartExecution(context.Background(), Execution{OrgID: 1, UserID: 2, Kind: ExecutionKindAgent, Source: SourceChat})
	require.NoError(t, err)
	require.NotNil(t, rec)
	id := rec.ExecutionID()
	require.NotEmpty(t, id)
	exec, err := store.GetExecution(context.Background(), id)
	require.NoError(t, err)
	assert.Equal(t, StatusRunning, exec.Status)
	assert.Equal(t, EventFormatV1, exec.EventFormat)
	assert.Equal(t, "{}", string(exec.InputJSON))
	events := store.events[id]
	require.Len(t, events, 1)
	assert.Equal(t, KindExecutionStarted, events[0].Kind)
	assert.Equal(t, int64(1), events[0].Seq)

	invalid := []Execution{
		{OrgID: 0, UserID: 1, Kind: ExecutionKindAgent, Source: SourceChat},
		{OrgID: 1, UserID: 1, Kind: "bad", Source: SourceChat},
		{OrgID: 1, UserID: 1, Kind: ExecutionKindAgent, Source: ""},
		{OrgID: 1, UserID: 1, Kind: ExecutionKindAgent, Source: SourceChat, InputJSON: []byte("{bad")},
	}
	for i, e := range invalid {
		_, err := svc.StartExecution(context.Background(), e)
		require.Error(t, err, "case %d", i)
		assert.ErrorIs(t, err, ErrInvalidPayload, "case %d", i)
	}
}

func TestStartExecutionStartedAppendFailure(t *testing.T) {
	store := newMemStore()
	store.appendErr = func(Event) error { return errors.New("disk full") }
	svc := NewService(store, true)
	rec, err := svc.StartExecution(context.Background(), Execution{OrgID: 1, UserID: 2, Kind: ExecutionKindAgent, Source: SourceChat})
	require.Error(t, err)
	assert.Nil(t, rec)
	assert.Equal(t, 1, store.finishCalls)
	require.Len(t, store.execs, 1)
	for _, exec := range store.execs {
		assert.Equal(t, StatusFailed, exec.Status)
	}
}

func TestRecorderDegradedAndFinish(t *testing.T) {
	store := newMemStore()
	svc := NewService(store, true)
	rec, err := svc.StartExecution(context.Background(), Execution{OrgID: 1, UserID: 2, Kind: ExecutionKindAgent, Source: SourceChat})
	require.NoError(t, err)
	require.NotNil(t, rec)

	// Emit payload 序列化失败：不写库、不置 degraded
	assert.ErrorIs(t, rec.Emit(context.Background(), KindUserMessage, "user", map[string]any{"bad": make(chan int)}, false), ErrInvalidPayload)

	// 首次 Emit 正常
	require.NoError(t, rec.Emit(context.Background(), KindUserMessage, "user", map[string]any{"content": "hi"}, false))

	// Store 出错 → degraded，后续 Emit 短路不再调用 Append
	boom := errors.New("write failed")
	store.appendErr = func(evt Event) error {
		if evt.Kind == KindAssistantMessage {
			return boom
		}
		return nil
	}
	before := store.appendCalls
	err = rec.Emit(context.Background(), KindAssistantMessage, "assistant", map[string]any{"content": "x"}, false)
	require.ErrorIs(t, err, boom)
	afterFirst := store.appendCalls
	assert.Equal(t, before+1, afterFirst)
	err = rec.Emit(context.Background(), KindToolCall, "assistant", map[string]any{"id": "1"}, false)
	require.ErrorIs(t, err, boom)
	assert.Equal(t, afterFirst, store.appendCalls, "degraded recorder must skip further appends")

	// degraded 后 Finish 仍尝试一次：写入终态与 execution.finished
	require.NoError(t, rec.Finish(context.Background(), StatusDone, map[string]any{"content": "ok"}, ""))
	assert.Equal(t, 1, store.finishCalls)
	exec, _ := store.GetExecution(context.Background(), rec.ExecutionID())
	assert.Equal(t, StatusDone, exec.Status)
	last := store.events[rec.ExecutionID()]
	assert.Equal(t, KindExecutionDone, last[len(last)-1].Kind)

	// Finish 后 Emit 返回 ErrRecorderFinished；重复 Finish 幂等
	assert.ErrorIs(t, rec.Emit(context.Background(), KindUserMessage, "user", map[string]any{"content": "late"}, false), ErrRecorderFinished)
	require.NoError(t, rec.Finish(context.Background(), StatusDone, nil, ""))
	assert.Equal(t, 1, store.finishCalls)

	// nil Recorder 安全 no-op
	var nilRec *Recorder
	assert.NoError(t, nilRec.Emit(context.Background(), KindUserMessage, "user", map[string]any{}, false))
	assert.NoError(t, nilRec.Finish(context.Background(), StatusDone, nil, ""))
	assert.Equal(t, "", nilRec.ExecutionID())
}

func TestRecorderValidationAndConcurrentEmit(t *testing.T) {
	store := newMemStore()
	svc := NewService(store, true)
	rec, err := svc.StartExecution(context.Background(), Execution{OrgID: 1, UserID: 2, Kind: ExecutionKindAgent, Source: SourceChat})
	require.NoError(t, err)
	assert.ErrorIs(t, rec.Finish(context.Background(), "running", nil, ""), ErrInvalidPayload)

	var wg sync.WaitGroup
	var errCount atomic.Int32
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if err := rec.Emit(context.Background(), KindUserMessage, "user", map[string]any{"content": "c", "i": i}, false); err != nil {
				errCount.Add(1)
			}
		}(i)
	}
	wg.Wait()
	assert.Equal(t, int32(0), errCount.Load())
	list := store.events[rec.ExecutionID()]
	// 1 started + 20 user.message
	require.Len(t, list, 21)
	for i := 1; i < len(list); i++ {
		assert.Equal(t, int64(i+1), list[i].Seq)
	}
}

func TestMessagesFormatCheck(t *testing.T) {
	store := newMemStore()
	svc := NewService(store, true)
	rec, err := svc.StartExecution(context.Background(), Execution{OrgID: 1, UserID: 2, Kind: ExecutionKindAgent, Source: SourceChat})
	require.NoError(t, err)
	require.NoError(t, rec.Emit(context.Background(), KindUserMessage, "user", map[string]any{"content": "hi"}, false))
	require.NoError(t, rec.Emit(context.Background(), KindAssistantMessage, "assistant", map[string]any{"content": "hello"}, false))
	require.NoError(t, rec.Finish(context.Background(), StatusDone, map[string]any{}, ""))

	msgs, err := svc.Messages(context.Background(), rec.ExecutionID())
	require.NoError(t, err)
	require.Len(t, msgs, 2)
	assert.Equal(t, "hi", msgs[0].Content)
	assert.Equal(t, "hello", msgs[1].Content)

	// event_format 非 1 → ErrUnsupportedEventFormat
	exec := store.execs[rec.ExecutionID()]
	exec.EventFormat = 2
	store.execs[rec.ExecutionID()] = exec
	_, err = svc.Messages(context.Background(), rec.ExecutionID())
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrUnsupportedEventFormat)
}

func TestNewServiceNilStore(t *testing.T) {
	svc := NewService(nil, true)
	assert.False(t, svc.Enabled())
	var nilSvc *Service
	assert.False(t, nilSvc.Enabled())
}
