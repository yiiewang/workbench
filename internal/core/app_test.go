package core

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAppProvideGetAndTypeHelpers(t *testing.T) {
	app := NewApp()
	require.NoError(t, app.Provide("str", "hello"))
	require.NoError(t, app.Provide("num", 42))

	v, ok := app.Get("str")
	require.True(t, ok)
	assert.Equal(t, "hello", v)
	assert.True(t, app.Has("str"))
	assert.True(t, app.Has("num"))

	s, ok := GetAs[string](app, "str")
	assert.True(t, ok)
	assert.Equal(t, "hello", s)
	n, ok := GetAs[int](app, "str")
	assert.False(t, ok)
	assert.Equal(t, 0, n)
	_, ok = GetAs[int](app, "absent")
	assert.False(t, ok)

	require.EqualError(t, app.Provide("", 1), ErrInvalidService.Error())
	require.EqualError(t, app.Provide("  ", 1), ErrInvalidService.Error())
	err := app.Provide("str", "again")
	require.Error(t, err)
	require.ErrorIs(t, err, ErrDuplicateService)

	assert.NotPanics(t, func() { _ = app.MustGet("num") })
	assert.Panics(t, func() { _ = app.MustGet("missing") })
}

func TestAppStateAndProvideAfterStart(t *testing.T) {
	app := NewApp()
	assert.Equal(t, StateNew, app.State())

	require.NoError(t, app.Register(ModuleFunc{
		ModuleName:     "m",
		ModuleProvides: []string{"svc"},
		InitFn: func(_ context.Context, a *App) error {
			return a.Provide("svc", 1)
		},
	}))
	require.NoError(t, app.Start(context.Background()))
	assert.Equal(t, StateRunning, app.State())

	err := app.Provide("late", 2)
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrInvalidState)

	err = app.Start(context.Background())
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrInvalidState)

	err = app.Register(ModuleFunc{ModuleName: "late"})
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrInvalidState)

	require.NoError(t, app.Close(context.Background()))
	assert.Equal(t, StateClosed, app.State())
	// 关闭后服务只读快照仍可读取
	v, ok := app.Get("svc")
	assert.True(t, ok)
	assert.Equal(t, 1, v)
}

func TestAppCloseOrderIdempotentAndCancel(t *testing.T) {
	app := NewApp()
	var order []string
	require.NoError(t, app.Register(ModuleFunc{
		ModuleName:     "m1",
		ModuleProvides: []string{"a"},
		InitFn: func(_ context.Context, a *App) error {
			a.OnClose(func(context.Context) error {
				order = append(order, "onclose1")
				return nil
			})
			return a.Provide("a", 1)
		},
		CloseFn: func(context.Context) error {
			order = append(order, "close:m1")
			return nil
		},
	}))
	require.NoError(t, app.Register(ModuleFunc{
		ModuleName:     "m2",
		ModuleProvides: []string{"b"},
		ModuleRequires: []string{"a"},
		InitFn: func(_ context.Context, a *App) error {
			a.OnClose(func(context.Context) error {
				order = append(order, "onclose2")
				return nil
			})
			return a.Provide("b", 2)
		},
		CloseFn: func(context.Context) error {
			order = append(order, "close:m2")
			return nil
		},
	}))
	require.NoError(t, app.Start(context.Background()))

	require.NoError(t, app.Close(context.Background()))
	assert.Equal(t, []string{"close:m2", "close:m1", "onclose2", "onclose1"}, order)

	// 重复 Close 不重复执行
	require.NoError(t, app.Close(context.Background()))
	assert.Len(t, order, 4)
}

func TestAppCloseErrorsAndConcurrentSingleFlight(t *testing.T) {
	app := NewApp()
	closeErrSentinel := errors.New("boom")
	onCloseErr := errors.New("onclose-boom")
	var closeCalls atomic.Int32
	release := make(chan struct{})
	entered := make(chan struct{})

	require.NoError(t, app.Register(ModuleFunc{
		ModuleName:     "m",
		ModuleProvides: []string{"a"},
		InitFn: func(_ context.Context, a *App) error {
			a.OnClose(func(context.Context) error { return onCloseErr })
			return a.Provide("a", 1)
		},
		CloseFn: func(context.Context) error {
			closeCalls.Add(1)
			close(entered)
			<-release
			return closeErrSentinel
		},
	}))
	require.NoError(t, app.Start(context.Background()))

	results := make([]error, 3)
	var wg sync.WaitGroup
	wg.Add(3)
	for i := 0; i < 3; i++ {
		go func(i int) {
			defer wg.Done()
			results[i] = app.Close(context.Background())
		}(i)
	}
	<-entered
	time.Sleep(10 * time.Millisecond)
	close(release)
	wg.Wait()

	assert.Equal(t, int32(1), closeCalls.Load(), "module Close must run only once")
	for _, err := range results {
		require.Error(t, err)
		assert.ErrorIs(t, err, closeErrSentinel)
		assert.ErrorIs(t, err, onCloseErr)
	}
	assert.Equal(t, StateClosed, app.State())
	againErr := app.Close(context.Background())
	assert.ErrorIs(t, againErr, closeErrSentinel)
}

func TestAppCloseDuringStartingReturnsInvalidState(t *testing.T) {
	app := NewApp()
	entered := make(chan struct{})
	release := make(chan struct{})
	require.NoError(t, app.Register(ModuleFunc{
		ModuleName: "slow",
		InitFn: func(context.Context, *App) error {
			close(entered)
			<-release
			return nil
		},
	}))

	startDone := make(chan error, 1)
	go func() { startDone <- app.Start(context.Background()) }()
	<-entered

	err := app.Close(context.Background())
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrInvalidState)

	close(release)
	require.NoError(t, <-startDone)
	assert.Equal(t, StateRunning, app.State())
	require.NoError(t, app.Close(context.Background()))
}

func TestAppOnCloseCancelAndAfterCleanup(t *testing.T) {
	app := NewApp()
	calls := 0
	cancel := app.OnClose(func(context.Context) error {
		calls++
		return nil
	})
	cancel()
	require.NoError(t, app.Close(context.Background()))
	assert.Equal(t, 0, calls, "cancelled OnClose must not run")

	afterCalls := 0
	app.OnClose(func(context.Context) error {
		afterCalls++
		return nil
	})
	assert.Equal(t, 0, afterCalls, "OnClose registered after cleanup must not run")
}

func TestAppStartValidateFailureRunsOnClose(t *testing.T) {
	app := NewApp()
	onCloseed := 0
	app.OnClose(func(context.Context) error {
		onCloseed++
		return nil
	})
	require.NoError(t, app.AddValidator("fail", func() error { return errors.New("bad config") }))

	err := app.Start(context.Background())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "bad config")
	assert.Equal(t, 1, onCloseed)
	assert.Equal(t, StateFailed, app.State())

	// Start 失败清理后再次 Close 不重复 OnClose
	require.NoError(t, app.Close(context.Background()))
	assert.Equal(t, 1, onCloseed)
	assert.Equal(t, StateClosed, app.State())
}
