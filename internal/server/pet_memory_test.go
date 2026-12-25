package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yiiewang/workbench/internal/db"
)

func TestPetMemorySourceIsolation(t *testing.T) {
	srv, d := newAIJobSaveTestServer(t)
	ctx := context.Background()
	orgID, err := d.EnsureOrg(ctx, "acme")
	require.NoError(t, err)
	userID, err := d.UpsertUser(ctx, orgID, "alice", "hash", db.RoleIDUser)
	require.NoError(t, err)

	// 既有 auto 记忆
	autoID, err := d.AddMemory(ctx, orgID, userID, db.Memory{Content: "用户偏好中文", Kind: "preference", Tags: []string{"auto"}, Source: "auto"})
	require.NoError(t, err)

	// 桌宠 add 同内容：不得覆写 auto
	applied := srv.applyPetMemoryOps(ctx, orgID, userID, "attention", map[int64]bool{}, []aiMemoryOp{{Op: "add", Content: "用户偏好中文", Kind: "fact", Tags: []string{"pet"}, Pinned: boolPtr(true)}})
	assert.Equal(t, 0, applied)
	got, err := d.GetMemory(ctx, orgID, userID, autoID)
	require.NoError(t, err)
	assert.Equal(t, "auto", got.Source)
	assert.Equal(t, []string{"auto"}, got.Tags)
	assert.Equal(t, "preference", got.Kind)
	assert.False(t, got.Pinned)

	// 桌宠新增新内容
	applied = srv.applyPetMemoryOps(ctx, orgID, userID, "attention", map[int64]bool{}, []aiMemoryOp{{Op: "add", Content: "用户正在写发布说明", Kind: "todo", Tags: []string{"file"}}})
	assert.Equal(t, 1, applied)
	petList, err := d.SearchMemories(ctx, orgID, userID, "发布说明", 5)
	require.NoError(t, err)
	require.NotEmpty(t, petList)
	petID := petList[0].ID
	assert.Equal(t, "pet", petList[0].Source)
	assert.Contains(t, petList[0].Tags, "pet")

	// auto 抽取：add 同内容 pet 不覆写；update/delete pet id 无效
	applied = srv.applyMemoryOps(ctx, orgID, userID, "sess", []aiMemoryOp{{Op: "add", Content: "用户正在写发布说明", Kind: "fact", Tags: []string{"auto"}}})
	assert.Equal(t, 0, applied)
	got, err = d.GetMemory(ctx, orgID, userID, petID)
	require.NoError(t, err)
	assert.Equal(t, "pet", got.Source)
	assert.Contains(t, got.Tags, "pet")

	applied = srv.applyMemoryOps(ctx, orgID, userID, "sess", []aiMemoryOp{
		{Op: "update", ID: petID, Content: "被改写"},
		{Op: "delete", ID: petID},
	})
	assert.Equal(t, 0, applied)
	got, err = d.GetMemory(ctx, orgID, userID, petID)
	require.NoError(t, err)
	assert.NotEqual(t, "被改写", got.Content)

	// 桌宠整理器 update/delete 仅允许 source=pet id
	applied = srv.applyPetMemoryOps(ctx, orgID, userID, "attention", map[int64]bool{petID: true}, []aiMemoryOp{
		{Op: "update", ID: autoID, Content: "不许改 auto"},
		{Op: "update", ID: petID, Content: "用户正在写发布说明与回滚步骤"},
	})
	assert.Equal(t, 1, applied)
	gotAuto, err := d.GetMemory(ctx, orgID, userID, autoID)
	require.NoError(t, err)
	assert.NotEqual(t, "不许改 auto", gotAuto.Content)
	got, err = d.GetMemory(ctx, orgID, userID, petID)
	require.NoError(t, err)
	assert.Equal(t, "用户正在写发布说明与回滚步骤", got.Content)
}

func TestPetMemoryAssistantToolsProtectPetSource(t *testing.T) {
	srv, d := newAIJobSaveTestServer(t)
	ctx := context.Background()
	orgID, err := d.EnsureOrg(ctx, "acme")
	require.NoError(t, err)
	userID, err := d.UpsertUser(ctx, orgID, "alice", "hash", db.RoleIDUser)
	require.NoError(t, err)

	petID, err := d.AddMemory(ctx, orgID, userID, db.Memory{Content: "桌宠记忆", Kind: "fact", Tags: []string{"pet"}, Source: "pet"})
	require.NoError(t, err)
	manualID, err := d.AddMemory(ctx, orgID, userID, db.Memory{Content: "普通记忆", Kind: "fact", Tags: []string{"chat"}, Source: "chat"})
	require.NoError(t, err)

	ictx := srv.app.ContextPool.Acquire(newCaptureWriter(), httptest.NewRequest(http.MethodPost, "/", nil))
	defer srv.app.ContextPool.Release(ictx)
	ictx.Values().Set("userID", userID)
	ictx.Values().Set("orgID", orgID)

	// remember 同内容 pet：报错且不覆写
	res := execRemember(srv, ictx, map[string]any{"content": "桌宠记忆", "kind": "fact"})
	m, ok := res.(map[string]any)
	require.True(t, ok)
	assert.Contains(t, m["error"], "pet-sourced")
	got, err := d.GetMemory(ctx, orgID, userID, petID)
	require.NoError(t, err)
	assert.Equal(t, "pet", got.Source)

	// update_memory / forget 指向 pet id：报错且不变
	res = execUpdateMemory(srv, ictx, map[string]any{"id": float64(petID), "content": "篡改"})
	m, ok = res.(map[string]any)
	require.True(t, ok)
	assert.Contains(t, m["error"], "pet-sourced memories are managed by the pet organizer")
	res = execForget(srv, ictx, map[string]any{"id": float64(petID)})
	m, ok = res.(map[string]any)
	require.True(t, ok)
	assert.Contains(t, m["error"], "pet-sourced memories are managed by the pet organizer")
	got, err = d.GetMemory(ctx, orgID, userID, petID)
	require.NoError(t, err)
	assert.Equal(t, "桌宠记忆", got.Content)

	// 非 pet 记忆行为保持
	res = execUpdateMemory(srv, ictx, map[string]any{"id": float64(manualID), "content": "普通记忆2"})
	m, ok = res.(map[string]any)
	require.True(t, ok)
	assert.Equal(t, true, m["ok"])
	res = execForget(srv, ictx, map[string]any{"id": float64(manualID)})
	m, ok = res.(map[string]any)
	require.True(t, ok)
	assert.Equal(t, true, m["ok"])
}
