package core

import (
	"fmt"
	"strings"
)

// AddValidator 注册启动前校验器；仅 new 状态可注册，name 唯一且非空、fn 非 nil。
func (a *App) AddValidator(name string, fn func() error) error {
	if strings.TrimSpace(name) == "" || fn == nil {
		return ErrInvalidService
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.state != StateNew {
		return fmt.Errorf("%w: add validator in state %s", ErrInvalidState, a.state)
	}
	for _, v := range a.validators {
		if v.name == name {
			return fmt.Errorf("%w: %q", ErrDuplicateValidator, name)
		}
	}
	a.validators = append(a.validators, validatorEntry{name: name, fn: fn})
	a.validGen++
	a.validDirty = true
	return nil
}

// Validate 按注册顺序执行所有校验器并缓存结果；新增校验器后重新执行。
func (a *App) Validate() error {
	for {
		a.mu.Lock()
		if a.state != StateNew && a.state != StateStarting {
			err := a.validErr
			a.mu.Unlock()
			if !a.validDirty {
				return err
			}
			return fmt.Errorf("%w: validate in state %s", ErrInvalidState, a.state)
		}
		if !a.validDirty {
			err := a.validErr
			a.mu.Unlock()
			return err
		}
		gen := a.validGen
		vals := append([]validatorEntry(nil), a.validators...)
		a.mu.Unlock()

		var err error
		for _, v := range vals {
			if v.fn == nil {
				continue
			}
			if e := v.fn(); e != nil {
				err = e
				break
			}
		}

		a.mu.Lock()
		if a.validGen != gen {
			a.mu.Unlock()
			continue
		}
		a.validErr = err
		a.validDirty = false
		a.mu.Unlock()
		return err
	}
}
