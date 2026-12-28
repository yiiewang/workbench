package core

import (
	"context"
	"fmt"
	"sort"
	"strings"
)

// Module 是参与 App 生命周期的启动单元。
// Provides 声明 Init 中将注册的服务名，Requires 声明 Init 前必须已存在的服务名。
type Module interface {
	Name() string
	Provides() []string
	Requires() []string
	Init(ctx context.Context, app *App) error
	Close(ctx context.Context) error
}

// ModuleFunc 把函数适配为 Module，便于测试与小工具使用。
type ModuleFunc struct {
	ModuleName     string
	ModuleProvides []string
	ModuleRequires []string
	InitFn         func(ctx context.Context, app *App) error
	CloseFn        func(ctx context.Context) error
}

func (m ModuleFunc) Name() string       { return m.ModuleName }
func (m ModuleFunc) Provides() []string { return m.ModuleProvides }
func (m ModuleFunc) Requires() []string { return m.ModuleRequires }
func (m ModuleFunc) Init(ctx context.Context, app *App) error {
	if m.InitFn == nil {
		return nil
	}
	return m.InitFn(ctx, app)
}
func (m ModuleFunc) Close(ctx context.Context) error {
	if m.CloseFn == nil {
		return nil
	}
	return m.CloseFn(ctx)
}

// ModuleError 保留模块原始错误文本与错误链，同时让 errors.Is(err, ErrModuleFailed) 成立。
type ModuleError struct {
	Module string
	Err    error
}

func (e *ModuleError) Error() string {
	if e.Err == nil {
		return ""
	}
	return e.Err.Error()
}

func (e *ModuleError) Unwrap() error { return e.Err }

func (e *ModuleError) Is(target error) bool { return target == ErrModuleFailed }

// sortModules 按 (depth, 注册索引) 确定性地排序模块；同时校验缺依赖、环与重复提供。
func (a *App) sortModules() ([]Module, error) {
	a.mu.RLock()
	mods := append([]Module(nil), a.modules...)
	external := make(map[string]bool, len(a.services))
	for name := range a.services {
		external[name] = true
	}
	a.mu.RUnlock()

	provider := make(map[string]Module)
	for _, m := range mods {
		for _, svc := range m.Provides() {
			if external[svc] {
				return nil, fmt.Errorf("%w: service %q is already provided before start", ErrDuplicateService, svc)
			}
			if _, ok := provider[svc]; ok {
				return nil, fmt.Errorf("%w: service %q is provided by multiple modules", ErrDuplicateService, svc)
			}
			provider[svc] = m
		}
	}
	for _, m := range mods {
		for _, req := range m.Requires() {
			if external[req] {
				continue
			}
			if _, ok := provider[req]; !ok {
				return nil, fmt.Errorf("%w: module %q requires %q", ErrMissingService, m.Name(), req)
			}
		}
	}

	index := make(map[string]int, len(mods))
	for i, m := range mods {
		index[m.Name()] = i
	}
	depths := make([]int, len(mods))
	visitState := make([]int, len(mods)) // 0 unvisited, 1 visiting, 2 done

	var visit func(i int, stack []string) (int, error)
	visit = func(i int, stack []string) (int, error) {
		if visitState[i] == 2 {
			return depths[i], nil
		}
		if visitState[i] == 1 {
			cycle := append(append([]string(nil), stack...), mods[i].Name())
			return 0, fmt.Errorf("%w: %s", ErrModuleCycle, strings.Join(cycle, " -> "))
		}
		visitState[i] = 1
		nextStack := append(append([]string(nil), stack...), mods[i].Name())
		depth := 0
		for _, req := range mods[i].Requires() {
			if external[req] {
				continue
			}
			dep := provider[req]
			di, ok := index[dep.Name()]
			if !ok {
				return 0, fmt.Errorf("%w: module %q requires %q", ErrMissingService, mods[i].Name(), req)
			}
			dd, err := visit(di, nextStack)
			if err != nil {
				return 0, err
			}
			if dd+1 > depth {
				depth = dd + 1
			}
		}
		visitState[i] = 2
		depths[i] = depth
		return depth, nil
	}
	for i := range mods {
		if _, err := visit(i, nil); err != nil {
			return nil, err
		}
	}

	order := make([]int, len(mods))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(x, y int) bool {
		ix, iy := order[x], order[y]
		if depths[ix] != depths[iy] {
			return depths[ix] < depths[iy]
		}
		return ix < iy
	})
	out := make([]Module, len(mods))
	for i, idx := range order {
		out[i] = mods[idx]
	}
	return out, nil
}
