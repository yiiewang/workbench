package server

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

// sseHeartbeatInterval SSE 心跳注释帧间隔：手机网络/中间代理常在空闲 30~60 秒
// 后断开连接，而审批等待、长工具执行期间没有任何数据帧。注释帧保持连接活跃，
// 也让写失败尽早暴露；客户端另有静默超时兜底（见 frontend/src/lib/sse.ts）。
const sseHeartbeatInterval = 15 * time.Second

// aiStreamWriter SSE 输出流：写增量 + 立即 flush（iris 的 ResponseWriter 满足此接口）
type aiStreamWriter interface {
	io.Writer
	Flush()
}

// sseStreamWriter SSE 输出流：写入即 flush，写失败后静默吞掉后续写入，
// 让 Agent 循环不被断连打断（结果继续落库，客户端可轮询恢复）。
// 心跳 goroutine 与主循环并发写，所有写路径用 mu 串行化。
type sseStreamWriter struct {
	mu    sync.Mutex
	w     io.Writer
	alive bool

	beatStartOnce sync.Once
	beatStopOnce  sync.Once
	beatStop      chan struct{}
	beatWG        sync.WaitGroup
}

func newSSEStreamWriter(w io.Writer) *sseStreamWriter {
	return &sseStreamWriter{w: w, alive: true}
}

func (w *sseStreamWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.alive {
		return len(p), nil
	}
	if _, err := w.w.Write(p); err != nil {
		w.alive = false
	}
	// 写失败不向上传播：SSE 推送方无法有意义地处理，统一以降级（吞掉写入）收场
	return len(p), nil
}

func (w *sseStreamWriter) Flush() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.flushLocked()
}

// flushLocked 调用方持锁：alive 可能被心跳 goroutine 改写
func (w *sseStreamWriter) flushLocked() {
	if !w.alive {
		return
	}
	if f, ok := w.w.(http.Flusher); ok {
		f.Flush()
	}
}

// startHeartbeat 启动心跳 goroutine（幂等）。只在响应头已发出后调用：
// 头部未写时发注释帧会把响应提前提交成默认 content-type。
func (w *sseStreamWriter) startHeartbeat() {
	w.beatStartOnce.Do(func() {
		w.beatStop = make(chan struct{})
		w.beatWG.Add(1)
		go func() {
			defer w.beatWG.Done()
			t := time.NewTicker(sseHeartbeatInterval)
			defer t.Stop()
			for {
				select {
				case <-w.beatStop:
					return
				case <-t.C:
					w.ping()
				}
			}
		}()
	})
}

// stopHeartbeat 停止并等待心跳 goroutine 退出：handler 返回后不能还有
// goroutine 持有 ResponseWriter（同一连接可能已被复用）。
func (w *sseStreamWriter) stopHeartbeat() {
	if w.beatStop == nil {
		return
	}
	w.beatStopOnce.Do(func() { close(w.beatStop) })
	w.beatWG.Wait()
}

// ping 写一个 SSE 注释帧；写入失败说明连接已死，静默降级。
func (w *sseStreamWriter) ping() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.alive {
		return
	}
	if _, err := io.WriteString(w.w, ": ping\n\n"); err != nil {
		w.alive = false
		return
	}
	w.flushLocked()
}

// discardStreamWriter 吞掉上游原始分片：自省模式的草稿轮只经 refine_delta
// 下发，不能把 OpenAI 兼容增量直接转给前端（那会被当成正文拼进回答）。
type discardStreamWriter struct{}

func (discardStreamWriter) Write(p []byte) (int, error) { return len(p), nil }
func (discardStreamWriter) Flush()                      {}

// sseWriteEvent 向 SSE 流写一个自定义事件（event + data 两行 + 空行）
func sseWriteEvent(w aiStreamWriter, event string, v any) {
	b, err := json.Marshal(v)
	if err != nil {
		return
	}
	fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, b)
	w.Flush()
}
