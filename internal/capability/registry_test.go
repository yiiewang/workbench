package capability

import (
	"context"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubFS struct{}

func (stubFS) Name() string { return "stub" }
func (stubFS) List(context.Context, FSScope, string) (FSListResult, *FSError) {
	return FSListResult{}, nil
}
func (stubFS) Read(context.Context, FSScope, string, int64, int) (FSReadResult, *FSError) {
	return FSReadResult{}, nil
}
func (stubFS) Write(context.Context, FSScope, string, string, int) (FSWriteResult, *FSError) {
	return FSWriteResult{}, nil
}
func (stubFS) Search(context.Context, FSScope, string, int) (FSSearchResult, *FSError) {
	return FSSearchResult{}, nil
}

type wrongImpl struct{}

func TestRegistryRegisterAndLookup(t *testing.T) {
	reg := NewRegistry()
	require.NoError(t, reg.Register(NameFS, "local", stubFS{}))
	assert.True(t, reg.FS() != nil)
	assert.Nil(t, reg.LLM())
	assert.Nil(t, reg.Web())

	name, ok := reg.Provider(NameFS)
	require.True(t, ok)
	assert.Equal(t, "local", name)

	infos := reg.Infos()
	require.Len(t, infos, 1)
	assert.Equal(t, NameFS, infos[0].Capability)
	assert.Equal(t, "local", infos[0].Provider)

	// duplicate
	assert.ErrorIs(t, reg.Register(NameFS, "other", stubFS{}), ErrDuplicateProvider)
	// unknown capability
	assert.ErrorIs(t, reg.Register("nope", "x", stubFS{}), ErrUnknownCapability)
	// invalid impl
	assert.ErrorIs(t, reg.Register(NameLLM, "x", wrongImpl{}), ErrInvalidProvider)
	// empty provider name
	assert.ErrorIs(t, reg.Register(NameMCP, "", wrongImpl{}), ErrInvalidProvider)
	// typed nil
	var nilFS *stubFS
	assert.ErrorIs(t, reg.Register(NameNotify, "nil", nilFS), ErrInvalidProvider)
}

func TestRegistryZeroValueAndConcurrency(t *testing.T) {
	var reg Registry
	assert.Nil(t, reg.FS())
	_, ok := reg.Provider(NameFS)
	assert.False(t, ok)
	require.NoError(t, reg.Register(NameFS, "local", stubFS{}))
	assert.NotNil(t, reg.FS())

	// concurrent readers with writer registration on separate capabilities
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = reg.FS()
			_ = reg.Infos()
		}()
	}
	wg.Wait()
}
