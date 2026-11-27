package server

// 编排运行态（内存）：运行中的进度只存在这里，终态才归档到 pipeline_runs。
//
// 为什么不逐次落库：一次运行的状态迁移是「步骤数 × 尝试次数」，每次都重写
// 整份 steps JSON（含已完成步的 output/reasoning）会随大输出放大写入量；
// 而 pipeline_runs 又被 SSE 每秒轮询当消息总线用。改为运行态驻留内存：
//
//	Runner.onStep → hub.update → 广播给订阅的 SSE（状态迁移即推送）
//	Runner.Run 返回 → 先 save() 归档终态 → finish() 摘掉内存态
//
// 崩溃语义：进程没了运行也就没了，启动时 markInterruptedRuns 把遗留的
// running 行标成 failed，前端不会一直等。与 ai_runs 的内存态模型一致。

import (
	"encoding/json"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/yiiewang/workbench/internal/db"
	"github.com/yiiewang/workbench/internal/pipeline"
)

// pipelineStepLogLimit 单步日志上限：llm 正文可能很长，日志只用于排查
// 「卡在哪一轮」，超出部分截断并留一行提示。
const pipelineStepLogLimit = 64 << 10

// pipelineStepLogTrimmed 触顶后追加的唯一提示行
const pipelineStepLogTrimmed = "\n[日志已达 64KB 上限，后续输出省略]\n"

// pipelineLogEvent 一条步骤日志增量（SSE `log` 事件）：
// Reset=true 表示订阅时的历史回放，前端按覆盖处理，避免重连后重复追加。
type pipelineLogEvent struct {
	Step  string `json:"step"`
	Text  string `json:"text"`
	Reset bool   `json:"reset,omitempty"`
}

// pipelineLiveSnapshot 一份运行中的进度
type pipelineLiveSnapshot struct {
	Status string
	Steps  []pipeline.StepResult
}

// pipelineRunSnapshot 内存态 → 与 GET /api/pipeline/runs/{id} 同构的载荷
// （前端 SSE 侧只用 id/status/steps，其余字段留空）
func pipelineRunSnapshot(runID string, s pipelineLiveSnapshot) db.PipelineRun {
	return db.PipelineRun{ID: runID, Status: s.Status, Steps: pipelineStepsJSON(s.Steps)}
}

// pipelineStepsJSON 步骤结果序列化：空进度给 []，避免前端拿到 null
func pipelineStepsJSON(steps []pipeline.StepResult) json.RawMessage {
	if len(steps) == 0 {
		return json.RawMessage("[]")
	}
	b, err := json.Marshal(steps)
	if err != nil {
		return json.RawMessage("[]")
	}
	return b
}

// pipelineLiveRun 单个运行的内存态：当前进度 + 步骤日志 + 订阅者
type pipelineLiveRun struct {
	status  string
	steps   []pipeline.StepResult
	logs    map[string]*strings.Builder
	subs    map[chan pipelineLiveSnapshot]struct{}
	logSubs map[chan pipelineLogEvent]struct{}
}

// publish 向全部订阅者推送；订阅者落后（缓冲已满）时丢掉旧值再发最新，
// 保证最新状态一定送达（步骤状态是单调推进的，旧快照没有保留价值）。
func (r *pipelineLiveRun) publish(s pipelineLiveSnapshot) {
	for ch := range r.subs {
		select {
		case ch <- s:
		default:
			<-ch
			ch <- s
		}
	}
}

// publishLog 向日志订阅者推送一条增量：缓冲区比快照大得多（逐块追加，
// 丢块就是丢日志），真落后（消费方不读）时仍丢最旧的一条，保证不阻塞执行。
func (r *pipelineLiveRun) publishLog(ev pipelineLogEvent) {
	for ch := range r.logSubs {
		select {
		case ch <- ev:
		default:
			<-ch
			ch <- ev
		}
	}
}

// appendLog 追加一段步骤日志并广播：超出单步上限后截断并补一行提示。
func (r *pipelineLiveRun) appendLog(stepID, text string) {
	if text == "" {
		return
	}
	buf := r.logs[stepID]
	if buf == nil {
		buf = &strings.Builder{}
		r.logs[stepID] = buf
	}
	room := pipelineStepLogLimit - buf.Len()
	if room <= 0 {
		return
	}
	cut := false
	if len(text) > room {
		text, cut = trimLogTail(text[:room]), true
	}
	if cut {
		text += pipelineStepLogTrimmed
	}
	buf.WriteString(text)
	r.publishLog(pipelineLogEvent{Step: stepID, Text: text})
}

// trimLogTail 按字节截断后去掉尾部不完整的 UTF-8 字符（中文 3 字节）
func trimLogTail(s string) string {
	for len(s) > 0 && !utf8.ValidString(s) {
		s = s[:len(s)-1]
	}
	return s
}

// pipelineLiveHub 运行态表：零值可用（mu 零值即解锁态，runs 惰性初始化）。
type pipelineLiveHub struct {
	mu   sync.Mutex
	runs map[string]*pipelineLiveRun
}

// start 登记一次运行的开始
func (h *pipelineLiveHub) start(id string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.runs == nil {
		h.runs = make(map[string]*pipelineLiveRun)
	}
	h.runs[id] = &pipelineLiveRun{
		status:  "running",
		logs:    make(map[string]*strings.Builder),
		subs:    make(map[chan pipelineLiveSnapshot]struct{}),
		logSubs: make(map[chan pipelineLogEvent]struct{}),
	}
}

// update 更新运行中的进度并广播
func (h *pipelineLiveHub) update(id string, steps []pipeline.StepResult) {
	h.mu.Lock()
	defer h.mu.Unlock()
	r := h.runs[id]
	if r == nil {
		return
	}
	r.steps = steps
	r.publish(pipelineLiveSnapshot{Status: r.status, Steps: steps})
}

// finish 广播终态并摘掉内存态：调用方必须先把终态归档到库里，
// 这样任何时刻读取方看到的都是「内存里 running」或「库里终态」。
func (h *pipelineLiveHub) finish(id, status string, steps []pipeline.StepResult) {
	h.mu.Lock()
	defer h.mu.Unlock()
	r := h.runs[id]
	if r == nil {
		return
	}
	r.status, r.steps = status, steps
	r.publish(pipelineLiveSnapshot{Status: status, Steps: steps})
	delete(h.runs, id)
}

// snapshot 当前进度（运行中才有）
func (h *pipelineLiveHub) snapshot(id string) (pipelineLiveSnapshot, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	r := h.runs[id]
	if r == nil {
		return pipelineLiveSnapshot{}, false
	}
	return pipelineLiveSnapshot{Status: r.status, Steps: r.steps}, true
}

// log 追加步骤日志（步骤执行器通过 RunContext 的日志钩子调用）：
// 运行中进内存并推 SSE，终态随 attachLogs 归档到 StepResult.Log。
func (h *pipelineLiveHub) log(id, stepID, text string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if r := h.runs[id]; r != nil {
		r.appendLog(stepID, text)
	}
}

// attachLogs 归档前把累积的日志写进对应步骤结果（就地修改）
func (h *pipelineLiveHub) attachLogs(id string, steps []pipeline.StepResult) {
	h.mu.Lock()
	defer h.mu.Unlock()
	r := h.runs[id]
	if r == nil {
		return
	}
	for i := range steps {
		if buf := r.logs[steps[i].ID]; buf != nil {
			steps[i].Log = buf.String()
		}
	}
}

// subscribeLogs 订阅步骤日志：返回订阅瞬间各步已产生的日志（新连接补齐历史，
// 与增量不重不漏：同一把锁内取快照并登记通道）+ 后续增量通道。
// 无运行态时 ok=false，调用方回落到库里归档的 StepResult.Log。
func (h *pipelineLiveHub) subscribeLogs(id string) (map[string]string, <-chan pipelineLogEvent, func(), bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	r := h.runs[id]
	if r == nil {
		return nil, nil, func() {}, false
	}
	replay := make(map[string]string, len(r.logs))
	for stepID, buf := range r.logs {
		replay[stepID] = buf.String()
	}
	// 缓冲 256：执行侧逐块推送，消费侧只在写 SSE 时节流，正常跟得上；
	// 只有客户端彻底不读时才会丢最旧块。
	ch := make(chan pipelineLogEvent, 256)
	r.logSubs[ch] = struct{}{}
	var once sync.Once
	cancel := func() {
		once.Do(func() {
			h.mu.Lock()
			defer h.mu.Unlock()
			if cur := h.runs[id]; cur != nil {
				delete(cur.logSubs, ch)
			}
			close(ch)
		})
	}
	return replay, ch, cancel, true
}

// snapshotWithLogs 带步骤日志的快照（查详情用）：就地补齐 Log 字段，
// SSE 侧不背这份大文本，日志走 log 事件增量。
func (h *pipelineLiveHub) snapshotWithLogs(id string) (pipelineLiveSnapshot, bool) {
	snap, ok := h.snapshot(id)
	if !ok {
		return snap, false
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	r := h.runs[id]
	if r == nil {
		return snap, true
	}
	steps := make([]pipeline.StepResult, len(snap.Steps))
	copy(steps, snap.Steps)
	for i := range steps {
		if buf := r.logs[steps[i].ID]; buf != nil {
			steps[i].Log = buf.String()
		}
	}
	snap.Steps = steps
	return snap, true
}

// subscribe 订阅后续推送，同时返回订阅瞬间的快照；无运行态时 ok=false。
// 返回的 cancel 用于注销订阅（关闭 channel），调用方必须调用。
func (h *pipelineLiveHub) subscribe(id string) (pipelineLiveSnapshot, <-chan pipelineLiveSnapshot, func(), bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	r := h.runs[id]
	if r == nil {
		return pipelineLiveSnapshot{}, nil, func() {}, false
	}
	ch := make(chan pipelineLiveSnapshot, 1)
	r.subs[ch] = struct{}{}
	var once sync.Once
	cancel := func() {
		once.Do(func() {
			h.mu.Lock()
			defer h.mu.Unlock()
			if cur := h.runs[id]; cur != nil {
				delete(cur.subs, ch)
			}
			close(ch)
		})
	}
	return pipelineLiveSnapshot{Status: r.status, Steps: r.steps}, ch, cancel, true
}
