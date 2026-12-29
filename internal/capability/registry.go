package capability

import (
	"errors"
	"fmt"
	"reflect"
	"sort"
	"sync"
)

var (
	ErrUnknownCapability = errors.New("capability: unknown capability")
	ErrDuplicateProvider = errors.New("capability: provider already registered")
	ErrInvalidProvider   = errors.New("capability: invalid provider implementation")
	ErrNotRegistered     = errors.New("capability: not registered")
	ErrWebUnavailable    = errors.New("capability: web provider unavailable")

	ErrNotifyEmailDisabled = errors.New("任务邮件提醒未开启")
	ErrNotifyNoUserEmail   = errors.New("当前用户未配置邮箱，无法发送邮件")
)

// Info 描述一个已注册的能力提供者。
type Info struct {
	Capability string `json:"capability"`
	Provider   string `json:"provider"`
}

type registered struct {
	name string
	impl any
}

// Registry 保存每种能力对应的唯一 Provider；零值可用。
type Registry struct {
	mu        sync.RWMutex
	providers map[string]registered
}

func NewRegistry() *Registry {
	return &Registry{providers: make(map[string]registered)}
}

func isKnownCapability(name string) bool {
	switch name {
	case NameFS, NameLLM, NameMCP, NameNotify, NameStore, NameWeb:
		return true
	default:
		return false
	}
}

func isTypedNil(v any) bool {
	if v == nil {
		return true
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Ptr, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		return rv.IsNil()
	default:
		return false
	}
}

func validateImpl(capName string, impl any) error {
	if isTypedNil(impl) {
		return ErrInvalidProvider
	}
	var ok bool
	switch capName {
	case NameFS:
		_, ok = impl.(FS)
	case NameLLM:
		_, ok = impl.(LLM)
	case NameMCP:
		_, ok = impl.(MCP)
	case NameNotify:
		_, ok = impl.(Notify)
	case NameStore:
		_, ok = impl.(Store)
	case NameWeb:
		_, ok = impl.(Web)
	}
	if !ok {
		return ErrInvalidProvider
	}
	return nil
}

// Register 注册一种能力的 Provider；同一种能力只能注册一次。
func (r *Registry) Register(capName, providerName string, impl any) error {
	if r == nil {
		return ErrInvalidProvider
	}
	if !isKnownCapability(capName) {
		return fmt.Errorf("%w: %s", ErrUnknownCapability, capName)
	}
	if providerName == "" {
		return fmt.Errorf("%w: empty provider name", ErrInvalidProvider)
	}
	if err := validateImpl(capName, impl); err != nil {
		return fmt.Errorf("%w: %s", err, capName)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.providers == nil {
		r.providers = make(map[string]registered)
	}
	if _, exists := r.providers[capName]; exists {
		return fmt.Errorf("%w: %s", ErrDuplicateProvider, capName)
	}
	r.providers[capName] = registered{name: providerName, impl: impl}
	return nil
}

func (r *Registry) get(capName string) any {
	if r == nil {
		return nil
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.providers == nil {
		return nil
	}
	return r.providers[capName].impl
}

func (r *Registry) Provider(capName string) (string, bool) {
	if r == nil {
		return "", false
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.providers == nil {
		return "", false
	}
	entry, ok := r.providers[capName]
	if !ok {
		return "", false
	}
	return entry.name, true
}

func (r *Registry) Infos() []Info {
	if r == nil {
		return nil
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Info, 0, len(r.providers))
	for capName, entry := range r.providers {
		out = append(out, Info{Capability: capName, Provider: entry.name})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Capability < out[j].Capability })
	return out
}

func (r *Registry) FS() FS {
	v, _ := r.get(NameFS).(FS)
	return v
}

func (r *Registry) LLM() LLM {
	v, _ := r.get(NameLLM).(LLM)
	return v
}

func (r *Registry) MCP() MCP {
	v, _ := r.get(NameMCP).(MCP)
	return v
}

func (r *Registry) Notify() Notify {
	v, _ := r.get(NameNotify).(Notify)
	return v
}

func (r *Registry) Store() Store {
	v, _ := r.get(NameStore).(Store)
	return v
}

func (r *Registry) Web() Web {
	v, _ := r.get(NameWeb).(Web)
	return v
}
