// Package pipeline 声明式编排执行引擎。
//
// 一份 Definition（纯数据，内联在定时任务里）交给 Runner，按序执行步骤、
// 维护步骤输出与变量插值，失败即停。具体能力（AI 工具 / 站内 API / LLM）
// 由调用方以 Executor 注入，本包不依赖 HTTP / iris / db，可独立测试。

package pipeline

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// Step 单个声明式步骤。Uses 形如 tool/<name>、api/<path> 或 llm；
// Needs 缺省时依赖数组中的前一步（顺序），显式 [] 表示无依赖可并行。
type Step struct {
	ID    string         `json:"id" yaml:"id"`
	Uses  string         `json:"uses" yaml:"uses"`
	Needs []string       `json:"needs" yaml:"needs,omitempty"`
	When  string         `json:"when,omitempty" yaml:"when,omitempty"` // 空/on_success | on_failure | always
	Retry int            `json:"retry,omitempty" yaml:"retry,omitempty"`
	With  map[string]any `json:"with,omitempty" yaml:"with,omitempty"`
}

// Definition 一次编排的定义
type Definition struct {
	Name       string   `json:"name,omitempty" yaml:"name"`
	AllowWrite []string `json:"allowWrite,omitempty" yaml:"allowWrite"`
	Steps      []Step   `json:"steps" yaml:"steps"`
}

// StepResult 单步执行结果
type StepResult struct {
	ID     string `json:"id"`
	Uses   string `json:"uses"`
	Status string `json:"status"` // pending | running | ok | failed | skipped
	Output any    `json:"output,omitempty"`
	Error  string `json:"error,omitempty"`
	// Reasoning llm 步的思考过程（非流式 Agent 一轮或多轮拼接）
	Reasoning  string `json:"reasoning,omitempty"`
	DurationMs int64  `json:"durationMs"`
	// Attempt 当前/最后是第几次尝试，Attempts 为允许的总次数（retry+1）
	Attempt  int `json:"attempt,omitempty"`
	Attempts int `json:"attempts,omitempty"`
	// StartedAt 本步开始时间（Unix 毫秒）：运行中前端据此本地走秒，
	// 长步骤期间不必等服务端推新快照也能看到"在动"
	StartedAt int64 `json:"startedAt,omitempty"`
	// Log 本步执行日志（CI 风格）：轮次、上游首字、工具调用与返回、生成进度。
	// 运行中按块推给前端，终态随结果一起归档；单步上限见 server 侧。
	Log string `json:"log,omitempty"`
}

var stepIDRe = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// Validate 校验定义：步骤非空、id 唯一合法、uses 形态正确、needs 引用存在且无环
func (d Definition) Validate() error {
	if len(d.Steps) == 0 {
		return fmt.Errorf("steps is required")
	}
	if len(d.Steps) > 50 {
		return fmt.Errorf("too many steps (max 50)")
	}
	seen := make(map[string]bool, len(d.Steps))
	for i, s := range d.Steps {
		if !stepIDRe.MatchString(s.ID) {
			return fmt.Errorf("steps[%d].id invalid (letters/digits/_/- only)", i)
		}
		if seen[s.ID] {
			return fmt.Errorf("duplicate step id %q", s.ID)
		}
		seen[s.ID] = true
		if _, _, ok := parseUses(s.Uses); !ok {
			return fmt.Errorf("steps[%d].uses invalid: %q", i, s.Uses)
		}
		switch s.When {
		case "", "on_success", "on_failure", "always":
		default:
			return fmt.Errorf("steps[%d].when invalid: %q", i, s.When)
		}
		if s.Retry < 0 || s.Retry > 5 {
			return fmt.Errorf("steps[%d].retry out of range (0-5)", i)
		}
	}
	_, err := d.layers()
	return err
}

// dependencies 返回步骤 i 的依赖：needs 缺省（nil）时依赖数组中的前一步，
// 保持「顺序执行」的默认语义；显式 needs: [] 表示无依赖，可并行。
// Needs 的 json tag 不能带 omitempty，否则空数组会在
// execRunPipeline 的 marshal→unmarshal 往返中被吞掉、退化成 nil。
func (d Definition) dependencies(i int) []string {
	if d.Steps[i].Needs != nil {
		return d.Steps[i].Needs
	}
	if i > 0 {
		return []string{d.Steps[i-1].ID}
	}
	return nil
}

// Layers 按依赖拓扑分层：同层步骤互不依赖、可并行；层内按 Definition 顺序稳定排列。
func (d Definition) Layers() ([][]int, error) {
	return d.layers()
}

func (d Definition) layers() ([][]int, error) {
	index := make(map[string]int, len(d.Steps))
	for i, s := range d.Steps {
		index[s.ID] = i
	}
	indeg := make([]int, len(d.Steps))
	children := make(map[int][]int, len(d.Steps))
	for i := range d.Steps {
		for _, dep := range d.dependencies(i) {
			j, ok := index[dep]
			if !ok {
				return nil, fmt.Errorf("step %q needs unknown step %q", d.Steps[i].ID, dep)
			}
			if j == i {
				return nil, fmt.Errorf("step %q cannot depend on itself", d.Steps[i].ID)
			}
			indeg[i]++
			children[j] = append(children[j], i)
		}
	}
	var layers [][]int
	processed := 0
	current := make([]int, 0, len(d.Steps))
	for i := range d.Steps {
		if indeg[i] == 0 {
			current = append(current, i)
		}
	}
	for len(current) > 0 {
		layers = append(layers, current)
		processed += len(current)
		var next []int
		for _, i := range current {
			for _, child := range children[i] {
				indeg[child]--
				if indeg[child] == 0 {
					next = append(next, child)
				}
			}
		}
		sort.Ints(next)
		current = next
	}
	if processed != len(d.Steps) {
		return nil, fmt.Errorf("pipeline definition contains a dependency cycle")
	}
	return layers, nil
}

// ParseUses 导出给装配层做 uses 校验 / 调度黑名单（内部执行仍用 parseUses）。
func ParseUses(uses string) (kind, name string, ok bool) { return parseUses(uses) }

// parseUses 拆出能力类别与名称；llm 这类无名称的类别 name 为空
func parseUses(uses string) (kind, name string, ok bool) {
	if uses == "" {
		return "", "", false
	}
	if i := strings.IndexByte(uses, '/'); i >= 0 {
		if i == 0 || i == len(uses)-1 {
			return "", "", false
		}
		return uses[:i], uses[i+1:], true
	}
	return uses, "", true
}

// RunContext 一次运行的上下文：身份 + 已完成步骤的输出 + llm 步思考过程
type RunContext struct {
	OrgID  int64
	UserID int64
	// JobID 当前执行所属的定时任务（0 = 非任务触发，如手动编排/对话）
	JobID   int64
	Outputs map[string]any

	mu         sync.Mutex
	reasonings map[string]string
	// logHook 步骤日志出口（由 server 注入：运行中进内存 hub + SSE，终态归档）
	logHook func(stepID, text string)
}

func NewRunContext(orgID, userID int64) *RunContext {
	return &RunContext{OrgID: orgID, UserID: userID, Outputs: map[string]any{}, reasonings: map[string]string{}}
}

// SetLogHook 注入步骤日志出口：worker goroutine 里由各步执行器调用。
func (r *RunContext) SetLogHook(fn func(stepID, text string)) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.logHook = fn
}

// Logf 追加一条带时间戳的日志行（步骤执行器调用，worker goroutine 安全）。
func (r *RunContext) Logf(stepID, format string, args ...any) {
	r.mu.Lock()
	hook := r.logHook
	r.mu.Unlock()
	if hook != nil {
		hook(stepID, "["+time.Now().Format("15:04:05")+"] "+fmt.Sprintf(format, args...)+"\n")
	}
}

// SetReasoning 记录某步 llm 的思考过程（worker goroutine 调用，需加锁）。
func (r *RunContext) SetReasoning(stepID, text string) {
	if text == "" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.reasonings[stepID] = text
}

// Reasoning 读取某步的思考过程。
func (r *RunContext) Reasoning(stepID string) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.reasonings[stepID]
}

var outputRefRe = regexp.MustCompile(`\{\{\s*steps\.([A-Za-z0-9_-]+)\.output\s*\}\}`)

// Interpolate 递归替换 with 里的 {{ steps.<id>.output }}。
// 输出为字符串直接嵌入，其余类型 JSON 序列化，便于拼进 prompt / 参数；
// 引用了尚未产出的步骤时原样保留，由执行器/模型看到未解析变量。
func (r *RunContext) Interpolate(v any) any {
	switch x := v.(type) {
	case string:
		return outputRefRe.ReplaceAllStringFunc(x, func(m string) string {
			id := outputRefRe.FindStringSubmatch(m)[1]
			out, ok := r.Outputs[id]
			if !ok {
				return m
			}
			if s, ok := out.(string); ok {
				return s
			}
			b, err := json.Marshal(out)
			if err != nil {
				return fmt.Sprint(out)
			}
			return string(b)
		})
	case map[string]any:
		cp := make(map[string]any, len(x))
		for k, vv := range x {
			cp[k] = r.Interpolate(vv)
		}
		return cp
	case []any:
		cp := make([]any, len(x))
		for i, vv := range x {
			cp[i] = r.Interpolate(vv)
		}
		return cp
	default:
		return v
	}
}

// Executor 执行一个步骤；stepID/kind/name 来自步骤定义，args 已完成变量插值。
// 由 server 装配注入（工具层/HTTP/LLM），本包不关心具体实现。
type Executor func(ctx context.Context, stepID, kind, name string, args map[string]any, rctx *RunContext) (any, error)

// maxParallelSteps 同层并发上限：LLM / embedding 调用成本高，避免一次打满上游
const maxParallelSteps = 4

// Runner DAG 执行器：按依赖分层、同层并行；任一步失败即停。
// 步骤状态每迁移一次（进入 running / 重试 / 结束）就回调一次全量快照，
// 运行中的快照因此能连续反映"跑到哪一步的第几次尝试"；未执行的步骤在快照里
// 是 pending，收尾时统一回落为 skipped。
type Runner struct {
	StepTimeout time.Duration
	// LLMStepTimeout llm 步单独超时（联网检索 + 长文生成通常更久）；0 表示沿用 StepTimeout。
	LLMStepTimeout time.Duration
	exec           Executor
	onStep         func([]StepResult)
}

func NewRunner(exec Executor, onStep func([]StepResult)) *Runner {
	return &Runner{
		StepTimeout:    5 * time.Minute,
		LLMStepTimeout: 10 * time.Minute,
		exec:           exec, onStep: onStep,
	}
}

type stepOutcome struct {
	idx int
	res StepResult
	out any
	err error
}

// Run 返回与 Definition 顺序一致的全部步骤结果（含 skipped）；遇错时返回首个错误。
func (r *Runner) Run(ctx context.Context, def Definition, rctx *RunContext) ([]StepResult, error) {
	if err := def.Validate(); err != nil {
		return nil, err
	}
	layers, err := def.Layers()
	if err != nil {
		return nil, err
	}
	results := make([]StepResult, len(def.Steps))
	for i, s := range def.Steps {
		// 初始为 pending：运行中的快照才能把"还没跑"与"已跳过"分开，
		// 前端据此只给未执行步骤弱化、给 running 步骤做动效。
		// 结束时仍为 pending 的步骤统一回落为 skipped（见函数末尾）。
		results[i] = StepResult{ID: s.ID, Uses: s.Uses, Status: "pending"}
	}
	// 状态迁移都在锁内改 results 并立刻回调整份快照：步骤在并发 goroutine 里跑，
	// 同一把锁既保护 results，也保证回调顺序与真实推进顺序一致。
	var mu sync.Mutex
	update := func(fn func()) {
		mu.Lock()
		defer mu.Unlock()
		fn()
		if r.onStep != nil {
			r.onStep(append([]StepResult(nil), results...))
		}
	}

	sem := make(chan struct{}, maxParallelSteps)
	var firstErr error
	failed := false
	for _, layer := range layers {
		// when 判定：主流程（on_success）在出现失败后跳过，补偿步骤
		// （on_failure/always）仍可执行；失败即停对主流程依旧成立。
		runnable := make([]int, 0, len(layer))
		for _, idx := range layer {
			when := def.Steps[idx].When
			if when == "" {
				when = "on_success"
			}
			if (when == "on_success" && failed) || (when == "on_failure" && !failed) {
				update(func() { results[idx].Status = "skipped" })
				continue
			}
			runnable = append(runnable, idx)
		}
		if len(runnable) > 0 {
			outCh := make(chan stepOutcome, len(runnable))
			var wg sync.WaitGroup
			for _, idx := range runnable {
				s := def.Steps[idx]
				kind, name, _ := parseUses(s.Uses)
				// 插值与 Outputs 读取都在启动 goroutine 前完成：层内并发不共享写
				args, _ := rctx.Interpolate(s.With).(map[string]any)
				wg.Add(1)
				go func(idx int, s Step, kind, name string, args map[string]any) {
					defer wg.Done()
					sem <- struct{}{}
					defer func() { <-sem }()
					onAttempt := func(attempt, total int, startedAt int64) {
						update(func() {
							results[idx] = StepResult{ID: s.ID, Uses: s.Uses, Status: "running",
								Attempt: attempt, Attempts: total, StartedAt: startedAt}
						})
					}
					out, err, dur, used := r.execWithRetry(ctx, s, kind, name, args, rctx, onAttempt)
					outCh <- stepOutcome{
						idx: idx,
						res: StepResult{ID: s.ID, Uses: s.Uses, DurationMs: dur.Milliseconds(),
							Attempt: used, Attempts: s.Retry + 1,
							Reasoning: rctx.Reasoning(s.ID)},
						out: out, err: err,
					}
				}(idx, s, kind, name, args)
			}
			wg.Wait()
			close(outCh)
			for o := range outCh {
				if o.err != nil {
					o.res.Status, o.res.Error = "failed", o.err.Error()
					failed = true
					if firstErr == nil {
						firstErr = fmt.Errorf("step %q failed: %w", o.res.ID, o.err)
					}
				} else {
					o.res.Status, o.res.Output = "ok", o.out
					rctx.Outputs[o.res.ID] = o.out
				}
				update(func() { results[o.idx] = o.res })
			}
		}
	}
	// 失败即停后，后续层的步骤不会再执行：pending 统一回落为 skipped，
	// 避免最终结果里留下永远 pending 的步骤（只有运行中的快照才该出现 pending）
	pending := false
	for i := range results {
		if results[i].Status == "pending" {
			pending = true
			break
		}
	}
	if pending {
		update(func() {
			for i := range results {
				if results[i].Status == "pending" {
					results[i].Status = "skipped"
				}
			}
		})
	}
	return results, firstErr
}

// execWithRetry 单步执行 + 固定退避重试；返回总耗时（含重试等待）与实际尝试次数。
// onAttempt 在每次尝试真正发出前回调，供调用方把 running + attempt 写进运行快照。
func (r *Runner) execWithRetry(ctx context.Context, s Step, kind, name string, args map[string]any, rctx *RunContext, onAttempt func(attempt, total int, startedAt int64)) (any, error, time.Duration, int) {
	start := time.Now()
	var out any
	var err error
	// 单步含重试的总预算：不能超过父 ctx 的剩余时间（定时任务父 ctx 是 15min
	// runCtx）。llm 步按 LLMStepTimeout 单独计算，其余步骤用 StepTimeout。
	timeout := r.StepTimeout
	if kind == "llm" && r.LLMStepTimeout > 0 {
		timeout = r.LLMStepTimeout
	}
	total := s.Retry + 1
	budgetCtx, cancelBudget := context.WithTimeout(ctx, timeout*time.Duration(total))
	defer cancelBudget()
	for attempt := 0; attempt < total; attempt++ {
		if attempt > 0 {
			select {
			case <-time.After(time.Duration(attempt) * 200 * time.Millisecond):
			case <-budgetCtx.Done():
				return nil, budgetCtx.Err(), time.Since(start), attempt
			}
		}
		if onAttempt != nil {
			onAttempt(attempt+1, total, start.UnixMilli())
		}
		stepCtx, cancel := context.WithTimeout(budgetCtx, timeout)
		out, err = r.exec(stepCtx, s.ID, kind, name, args, rctx)
		cancel()
		if err == nil {
			return out, nil, time.Since(start), attempt + 1
		}
	}
	return nil, err, time.Since(start), total
}
