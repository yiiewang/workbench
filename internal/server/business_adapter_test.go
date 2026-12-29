package server

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yiiewang/workbench/internal/business"
)

func TestBusinessAdapterWiring(t *testing.T) {
	srv, _, _, _ := newExecutionShadowTestServer(t, nil)
	require.NotNil(t, srv.business)
	require.True(t, srv.business.Enabled())
	ctx := context.Background()
	def, _, err := srv.business.CreateDraft(ctx, 1, 2,
		`{"name":"expense","fields":[{"name":"amount","type":"number","required":true}],"lifecycle":{"initial":"draft","states":["draft","done"],"transitions":[{"from":"draft","action":"finish","to":"done"}]}}`,
		"expense", "")
	require.NoError(t, err)
	got, err := srv.business.GetDefinition(ctx, 1, 2, def.ID)
	require.NoError(t, err)
	assert.Equal(t, "expense", got.Name)

	var empty Server
	assert.Nil(t, empty.business)
	nilSvc := newBusinessService(&empty)
	assert.Nil(t, nilSvc)
	var nilS *business.Service
	_, _, err = nilS.CreateDraft(ctx, 1, 2, "{}", "x", "")
	assert.ErrorIs(t, err, business.ErrDisabled)
}
