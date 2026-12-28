package core

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

// State 描述 App 的生命周期阶段。
type State string

const (
	StateNew      State = "new"
	StateStarting State = "starting"
	StateRunning  State = "running"
	StateClosing  State = "closing"
	StateClosed   State = "closed"
	StateFailed   State = "failed"
)

// closeStepTimeout 单个模块 Close / OnClose 回调的兜底超时，避免启动失败清理卡死。
const closeStepTimeout = 5 * time.Second

var (
	ErrDuplicateService   = errors.New("core: duplicate service")
	ErrInvalidService     = errors.New("core: invalid service name")
	ErrDuplicateModule    = errors.New("core: duplicate module name")
	ErrMissingService     = errors.New("core: missing required service")
	ErrModuleCycle        = errors.New("core: module dependency cycle")
	ErrInvalidState       = errors.New("core: invalid state transition")
	ErrModuleFailed       = errors.New("core: module init failed")
	ErrProvideMismatch    = errors.New("core: module provides mismatch")
	ErrDuplicateValidator = errors.New("core: duplicate validator")
	ErrUndeclaredProvide  = errors.New("core: service not declared by module")
)

// Registry 是服务注册与关闭回调的对外接口；*App 是其在 S1 的唯一实现。
type Registry interface {
	Provide(name string, svc any) error
	Get(name string) (any, bool)
	MustGet(name string) any
	Has(name string) bool
	OnClose(fn func(context.Context) error) func()
}

// ServiceGetter 供泛型 GetAs 使用，*App 与更窄的只读服务容器均可满足。
type ServiceGetter interface {
	Get(name string) (any, bool)
}

// GetAs 按名称取服务并做类型断言；服务不存在或类型不符返回零值,false。
func GetAs[T any](g ServiceGetter, name string) (T, bool) {
	var zero T
	if g == nil {
		return zero, false
	}
	v, ok := g.Get(name)
	if !ok {
		return zero, false
	}
	t, ok := v.(T)
	return t, ok
}

type validatorEntry struct {
	name string
	fn   func() error
}

type closerEntry struct {
	id     uint64
	fn     func(context.Context) error
	active bool
}

// App 提供服务注册表、模块生命周期与启动前校验挂点。
// 生命周期方法（Start/Close/Register/AddValidator）按设计契约在状态机内串行调用；
// 服务读写由 mu 保护，模块 Init/清理回调执行时不持有 mu。
type App struct {
	mu         sync.RWMutex
	state      State
	services   map[string]any
	modules    []Module
	started    []Module
	validators []validatorEntry
	validDirty bool
	validGen   uint64
	validErr   error
	closers    []closerEntry
	nextCloser uint64
	cleaned    bool
	closeErr   error
	closeDone  chan struct{}
	curModule  Module
}

// NewApp 创建处于 new 状态的 App。
func NewApp() *App {
	return &App{
		state:      StateNew,
		services:   make(map[string]any),
		validDirty: true,
		closeDone:  make(chan struct{}),
	}
}

func (a *App) State() State {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.state
}

// Provide 注册服务。仅允许 new 状态预注册，或 starting 状态由当前 Init 中的模块
// 注册其 Provides() 声明的服务（未声明返回 ErrUndeclaredProvide）。
func (a *App) Provide(name string, svc any) error {
	if strings.TrimSpace(name) == "" {
		return ErrInvalidService
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	switch a.state {
	case StateNew:
	case StateStarting:
		if a.curModule == nil {
			return fmt.Errorf("%w: provide in state %s", ErrInvalidState, a.state)
		}
		if !containsString(a.curModule.Provides(), name) {
			return fmt.Errorf("%w: module %q cannot provide %q", ErrUndeclaredProvide, a.curModule.Name(), name)
		}
	default:
		return fmt.Errorf("%w: provide in state %s", ErrInvalidState, a.state)
	}
	if _, exists := a.services[name]; exists {
		return fmt.Errorf("%w: %q", ErrDuplicateService, name)
	}
	a.services[name] = svc
	return nil
}

func (a *App) Get(name string) (any, bool) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	v, ok := a.services[name]
	return v, ok
}

func (a *App) Has(name string) bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	_, ok := a.services[name]
	return ok
}

// MustGet 缺失时 panic（启动期编程错误，fail loud）。
func (a *App) MustGet(name string) any {
	v, ok := a.Get(name)
	if !ok {
		panic(fmt.Sprintf("core: missing service %q", name))
	}
	return v
}

// OnClose 注册关闭回调，返回注销函数；清理完成后注册不执行（返回 no-op）。
func (a *App) OnClose(fn func(context.Context) error) func() {
	if fn == nil {
		return func() {}
	}
	a.mu.Lock()
	if a.cleaned {
		a.mu.Unlock()
		return func() {}
	}
	a.nextCloser++
	id := a.nextCloser
	a.closers = append(a.closers, closerEntry{id: id, fn: fn, active: true})
	a.mu.Unlock()
	return func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		for i := range a.closers {
			if a.closers[i].id == id {
				a.closers[i].active = false
				return
			}
		}
	}
}

// Register 注册模块（仅 new 状态；名称唯一；Provides/Requires 条目非空、模块内 Provides 不重复）。
func (a *App) Register(m Module) error {
	if m == nil {
		return fmt.Errorf("%w: nil module", ErrInvalidService)
	}
	name := strings.TrimSpace(m.Name())
	if name == "" {
		return fmt.Errorf("%w: module name is empty", ErrInvalidService)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.state != StateNew {
		return fmt.Errorf("%w: register in state %s", ErrInvalidState, a.state)
	}
	for _, existing := range a.modules {
		if existing.Name() == name {
			return fmt.Errorf("%w: %q", ErrDuplicateModule, name)
		}
	}
	seen := make(map[string]bool)
	for _, svc := range m.Provides() {
		if strings.TrimSpace(svc) == "" {
			return fmt.Errorf("%w: module %q provides empty service name", ErrInvalidService, name)
		}
		if seen[svc] {
			return fmt.Errorf("%w: module %q provides %q twice", ErrDuplicateService, name, svc)
		}
		seen[svc] = true
	}
	for _, svc := range m.Requires() {
		if strings.TrimSpace(svc) == "" {
			return fmt.Errorf("%w: module %q requires empty service name", ErrInvalidService, name)
		}
	}
	a.modules = append(a.modules, m)
	return nil
}

// Start 依次校验配置、按依赖分层排序并初始化模块。
// 任一阶段失败都会执行统一 cleanup（逆序关闭已 Init 模块与 OnClose 回调），状态置 failed。
func (a *App) Start(ctx context.Context) error {
	a.mu.Lock()
	if a.state != StateNew {
		state := a.state
		a.mu.Unlock()
		return fmt.Errorf("%w: start in state %s", ErrInvalidState, state)
	}
	a.state = StateStarting
	a.mu.Unlock()

	fail := func(err error) error {
		closeErr := a.cleanup(ctx)
		a.mu.Lock()
		a.state = StateFailed
		a.mu.Unlock()
		if closeErr != nil {
			return errors.Join(err, closeErr)
		}
		return err
	}

	if err := a.Validate(); err != nil {
		return fail(err)
	}
	order, err := a.sortModules()
	if err != nil {
		return fail(err)
	}
	for _, m := range order {
		mod := m
		a.mu.Lock()
		a.curModule = mod
		a.mu.Unlock()
		initErr := mod.Init(ctx, a)
		a.mu.Lock()
		a.curModule = nil
		a.mu.Unlock()
		if initErr != nil {
			return fail(&ModuleError{Module: mod.Name(), Err: initErr})
		}
		a.mu.Lock()
		a.started = append(a.started, mod)
		a.mu.Unlock()
		for _, svc := range mod.Provides() {
			if !a.Has(svc) {
				return fail(&ModuleError{
					Module: mod.Name(),
					Err:    fmt.Errorf("%w: module %q declared %q but did not provide it", ErrProvideMismatch, mod.Name(), svc),
				})
			}
		}
	}
	a.mu.Lock()
	a.state = StateRunning
	a.mu.Unlock()
	return nil
}

// Close 关闭 App：逆序关闭已 Init 模块、再逆序执行 OnClose 回调；幂等，并发调用单飞等待。
func (a *App) Close(ctx context.Context) error {
	a.mu.Lock()
	switch a.state {
	case StateStarting:
		a.mu.Unlock()
		return fmt.Errorf("%w: close during starting", ErrInvalidState)
	case StateClosing, StateClosed:
		done := a.closeDone
		a.mu.Unlock()
		<-done
		a.mu.RLock()
		defer a.mu.RUnlock()
		return a.closeErr
	case StateFailed:
		a.state = StateClosed
		err := a.closeErr
		close(a.closeDone)
		a.mu.Unlock()
		return err
	case StateNew, StateRunning:
		a.state = StateClosing
		a.mu.Unlock()
		err := a.cleanup(ctx)
		a.mu.Lock()
		a.state = StateClosed
		a.mu.Unlock()
		close(a.closeDone)
		return err
	default:
		state := a.state
		a.mu.Unlock()
		return fmt.Errorf("%w: close in state %s", ErrInvalidState, state)
	}
}

// cleanup 是唯一的清理实现（Start 失败与 Close 共用），只执行一次。
func (a *App) cleanup(ctx context.Context) error {
	a.mu.Lock()
	if a.cleaned {
		err := a.closeErr
		a.mu.Unlock()
		return err
	}
	started := append([]Module(nil), a.started...)
	closers := append([]closerEntry(nil), a.closers...)
	a.cleaned = true
	a.started = nil
	a.closers = nil
	a.curModule = nil
	a.mu.Unlock()

	if ctx == nil || ctx.Err() != nil {
		ctx = context.Background()
	}
	var errs []error
	for i := len(started) - 1; i >= 0; i-- {
		m := started[i]
		stepCtx, cancel := context.WithTimeout(ctx, closeStepTimeout)
		if err := m.Close(stepCtx); err != nil {
			errs = append(errs, fmt.Errorf("close module %s: %w", m.Name(), err))
		}
		cancel()
	}
	for i := len(closers) - 1; i >= 0; i-- {
		c := closers[i]
		if !c.active {
			continue
		}
		stepCtx, cancel := context.WithTimeout(ctx, closeStepTimeout)
		if err := c.fn(stepCtx); err != nil {
			errs = append(errs, fmt.Errorf("on close #%d: %w", c.id, err))
		}
		cancel()
	}
	err := errors.Join(errs...)
	a.mu.Lock()
	a.closeErr = err
	a.mu.Unlock()
	return err
}

func containsString(list []string, target string) bool {
	for _, item := range list {
		if item == target {
			return true
		}
	}
	return false
}
