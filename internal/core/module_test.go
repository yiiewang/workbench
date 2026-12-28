package core

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSortLayersDeterministicOrder(t *testing.T) {
	app := NewApp()
	var order []string
	add := func(name string, provides, requires []string) {
		require.NoError(t, app.Register(ModuleFunc{
			ModuleName:     name,
			ModuleProvides: provides,
			ModuleRequires: requires,
			InitFn: func(_ context.Context, a *App) error {
				order = append(order, name)
				for _, svc := range provides {
					if err := a.Provide(svc, name); err != nil {
						return err
					}
				}
				return nil
			},
		}))
	}
	// 注册顺序 A, C, D(Requires C), B(Requires A)
	add("A", []string{"svc-a"}, nil)
	add("C", []string{"svc-c"}, nil)
	add("D", []string{"svc-d"}, []string{"svc-c"})
	add("B", []string{"svc-b"}, []string{"svc-a"})

	require.NoError(t, app.Start(context.Background()))
	assert.Equal(t, []string{"A", "C", "D", "B"}, order)
	require.NoError(t, app.Close(context.Background()))
}

func TestSortModulesErrors(t *testing.T) {
	t.Run("missing dependency", func(t *testing.T) {
		app := NewApp()
		require.NoError(t, app.Register(ModuleFunc{ModuleName: "m", ModuleProvides: []string{"a"}, ModuleRequires: []string{"nope"}}))
		err := app.Start(context.Background())
		require.Error(t, err)
		assert.ErrorIs(t, err, ErrMissingService)
		assert.Equal(t, StateFailed, app.State())
	})
	t.Run("cycle", func(t *testing.T) {
		app := NewApp()
		require.NoError(t, app.Register(ModuleFunc{ModuleName: "A", ModuleProvides: []string{"a"}, ModuleRequires: []string{"b"}}))
		require.NoError(t, app.Register(ModuleFunc{ModuleName: "B", ModuleProvides: []string{"b"}, ModuleRequires: []string{"a"}}))
		err := app.Start(context.Background())
		require.Error(t, err)
		assert.ErrorIs(t, err, ErrModuleCycle)
	})
	t.Run("duplicate provides across modules", func(t *testing.T) {
		app := NewApp()
		require.NoError(t, app.Register(ModuleFunc{ModuleName: "A", ModuleProvides: []string{"x"}}))
		require.NoError(t, app.Register(ModuleFunc{ModuleName: "B", ModuleProvides: []string{"x"}}))
		err := app.Start(context.Background())
		require.Error(t, err)
		assert.ErrorIs(t, err, ErrDuplicateService)
	})
	t.Run("provides conflicts with external service", func(t *testing.T) {
		app := NewApp()
		require.NoError(t, app.Provide("x", 1))
		require.NoError(t, app.Register(ModuleFunc{ModuleName: "A", ModuleProvides: []string{"x"}}))
		err := app.Start(context.Background())
		require.Error(t, err)
		assert.ErrorIs(t, err, ErrDuplicateService)
	})
}

func TestRegisterModuleValidation(t *testing.T) {
	app := NewApp()
	require.ErrorIs(t, app.Register(nil), ErrInvalidService)
	require.ErrorIs(t, app.Register(ModuleFunc{ModuleName: " "}), ErrInvalidService)
	require.ErrorIs(t, app.Register(ModuleFunc{ModuleName: "A", ModuleProvides: []string{""}}), ErrInvalidService)
	require.ErrorIs(t, app.Register(ModuleFunc{ModuleName: "A", ModuleProvides: []string{"x", "x"}}), ErrDuplicateService)
	require.ErrorIs(t, app.Register(ModuleFunc{ModuleName: "A", ModuleRequires: []string{" "}}), ErrInvalidService)
	require.NoError(t, app.Register(ModuleFunc{ModuleName: "A"}))
	err := app.Register(ModuleFunc{ModuleName: "A"})
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrDuplicateModule)
}

func TestModuleInitFailureCleanupAndIdempotentClose(t *testing.T) {
	app := NewApp()
	boom := errors.New("boom")
	var m1Close, m2Close, onCloseCount int
	require.NoError(t, app.Register(ModuleFunc{
		ModuleName:     "m1",
		ModuleProvides: []string{"a"},
		InitFn: func(_ context.Context, a *App) error {
			a.OnClose(func(context.Context) error { onCloseCount++; return nil })
			return a.Provide("a", 1)
		},
		CloseFn: func(context.Context) error { m1Close++; return nil },
	}))
	require.NoError(t, app.Register(ModuleFunc{
		ModuleName:     "m2",
		ModuleProvides: []string{"b"},
		ModuleRequires: []string{"a"},
		InitFn: func(context.Context, *App) error {
			return boom
		},
		CloseFn: func(context.Context) error { m2Close++; return nil },
	}))

	err := app.Start(context.Background())
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrModuleFailed)
	assert.ErrorIs(t, err, boom)
	assert.Equal(t, boom.Error(), err.Error(), "ModuleError must preserve the original error text")
	assert.Equal(t, 1, m1Close)
	assert.Equal(t, 0, m2Close, "failed module Init must not be closed")
	assert.Equal(t, 1, onCloseCount)
	assert.Equal(t, StateFailed, app.State())

	// Start 已清理，后续 Close 不重复执行任何 Close/OnClose，且不会因 closeDone 未关闭而阻塞
	done := make(chan error, 2)
	go func() { done <- app.Close(context.Background()) }()
	go func() { done <- app.Close(context.Background()) }()
	for i := 0; i < 2; i++ {
		select {
		case closeErr := <-done:
			assert.NoError(t, closeErr)
		case <-time.After(2 * time.Second):
			t.Fatal("Close after failed Start blocked")
		}
	}
	assert.Equal(t, 1, m1Close)
	assert.Equal(t, 1, onCloseCount)
	assert.Equal(t, StateClosed, app.State())

	// 已关闭后再调用 Close 立即返回同一结果
	require.NoError(t, app.Close(context.Background()))
}

func TestProvidesMismatchAndUndeclaredProvide(t *testing.T) {
	t.Run("declared provides missing", func(t *testing.T) {
		app := NewApp()
		closed := 0
		require.NoError(t, app.Register(ModuleFunc{
			ModuleName:     "m",
			ModuleProvides: []string{"x"},
			InitFn:         func(context.Context, *App) error { return nil },
			CloseFn:        func(context.Context) error { closed++; return nil },
		}))
		err := app.Start(context.Background())
		require.Error(t, err)
		assert.ErrorIs(t, err, ErrProvideMismatch)
		assert.ErrorIs(t, err, ErrModuleFailed)
		assert.Equal(t, 1, closed, "module with provides mismatch must be cleaned up")
		assert.Equal(t, StateFailed, app.State())
	})

	t.Run("undeclared provide inside init", func(t *testing.T) {
		app := NewApp()
		var got error
		require.NoError(t, app.Register(ModuleFunc{
			ModuleName: "m",
			InitFn: func(_ context.Context, a *App) error {
				got = a.Provide("secret", 1)
				return nil
			},
		}))
		require.NoError(t, app.Start(context.Background()))
		require.Error(t, got)
		assert.ErrorIs(t, got, ErrUndeclaredProvide)
		assert.False(t, app.Has("secret"))
		require.NoError(t, app.Close(context.Background()))
	})
}

func TestExternalServiceSatisfiesRequires(t *testing.T) {
	app := NewApp()
	require.NoError(t, app.Provide("cfg", "ok"))
	require.NoError(t, app.Register(ModuleFunc{
		ModuleName:     "m",
		ModuleProvides: []string{"out"},
		ModuleRequires: []string{"cfg"},
		InitFn: func(_ context.Context, a *App) error {
			v, ok := a.Get("cfg")
			require.True(t, ok)
			assert.Equal(t, "ok", v)
			return a.Provide("out", 1)
		},
	}))
	require.NoError(t, app.Start(context.Background()))
	require.NoError(t, app.Close(context.Background()))
}
