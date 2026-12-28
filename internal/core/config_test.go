package core

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateOrderCachingAndInvalidation(t *testing.T) {
	app := NewApp()
	var calls []string
	require.NoError(t, app.AddValidator("first", func() error {
		calls = append(calls, "first")
		return nil
	}))
	require.NoError(t, app.AddValidator("second", func() error {
		calls = append(calls, "second")
		return nil
	}))

	require.NoError(t, app.Validate())
	assert.Equal(t, []string{"first", "second"}, calls)

	// 成功结果被缓存，重复 Validate 不重跑
	require.NoError(t, app.Validate())
	assert.Equal(t, []string{"first", "second"}, calls)

	// 新增校验器使缓存失效并重跑全部校验
	require.NoError(t, app.AddValidator("third", func() error {
		calls = append(calls, "third")
		return nil
	}))
	require.NoError(t, app.Validate())
	assert.Equal(t, []string{"first", "second", "first", "second", "third"}, calls)
}

func TestValidateFailureAndDuplicateValidator(t *testing.T) {
	app := NewApp()
	require.ErrorIs(t, app.AddValidator("", func() error { return nil }), ErrInvalidService)
	require.ErrorIs(t, app.AddValidator("nil", nil), ErrInvalidService)
	require.NoError(t, app.AddValidator("dup", func() error { return nil }))
	err := app.AddValidator("dup", func() error { return nil })
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrDuplicateValidator)

	boom := errors.New("invalid cfg")
	require.NoError(t, app.AddValidator("fail", func() error { return boom }))
	err = app.Validate()
	require.ErrorIs(t, err, boom)
	// 失败结果缓存：再次 Validate 返回同一错误
	require.ErrorIs(t, app.Validate(), boom)

	// 运行中不可再添加校验器
	app2 := NewApp()
	require.NoError(t, app2.Register(ModuleFunc{ModuleName: "m"}))
	require.NoError(t, app2.AddValidator("ok", func() error { return nil }))
	require.NoError(t, app2.Start(context.Background()))
	err = app2.AddValidator("late", func() error { return nil })
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrInvalidState)
	require.NoError(t, app2.Close(context.Background()))
}
