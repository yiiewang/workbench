package server

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yiiewang/workbench/internal/db"
)

func TestPetToolsAndGrant(t *testing.T) {
	srv, _ := newAIJobSaveTestServer(t)
	srv.mcpTools = append(srv.mcpTools,
		aiTool{Name: "mcp_exa_web_search", Desc: "search"},
		aiTool{Name: "mcp_exa_write_search", Desc: "write-search", NeedApproval: true},
	)
	names := toolNamesOf(srv.petTools())
	for _, want := range []string{"list_dir", "read_file", "search_files", "list_tasks", "list_jobs", "query_activity", "recall", "mcp_exa_web_search"} {
		assert.Contains(t, names, want)
	}
	for _, bad := range []string{"create_task", "write_file", "remember", "update_memory", "forget", "run_pipeline", "run_job", "run_code", "mcp_exa_write_search"} {
		assert.NotContains(t, names, bad)
	}

	off := false
	srv.cfg.AI.PetReaction.WebSearch = &off
	assert.NotContains(t, toolNamesOf(srv.petTools()), "mcp_exa_web_search")
	on := true
	srv.cfg.AI.PetReaction.WebSearch = &on

	grant := srv.petGrant()
	assert.Equal(t, "pet", grant.Profile)
	assert.True(t, grant.AllowedTools["read_file"])
	assert.False(t, grant.AllowApproval)
	assert.Equal(t, []string{"agent:pet"}, grant.Stack)
	assert.Equal(t, 0, grant.Depth)

	for _, name := range []string{"create_task", "remember", "update_memory", "forget", "write_file", "run_pipeline"} {
		tool := srv.aiToolByName(name)
		require.NotNil(t, tool, name)
		decision, reason := srv.authorizeTool(*tool, grant)
		assert.Equal(t, toolAuthDeny, decision, name)
		assert.Equal(t, `tool "`+name+`" is not allowed in current profile`, reason)
	}
	readTool := srv.aiToolByName("read_file")
	require.NotNil(t, readTool)
	decision, _ := srv.authorizeTool(*readTool, grant)
	assert.Equal(t, toolAuthAllow, decision)
}

func TestPetReactionPromptAndParse(t *testing.T) {
	msg := db.InboxMessage{Source: "job_run", Status: "warning", Subject: "日报", Summary: "任务完成", Link: "/runs/1", Body: "SECRET_BODY_SENTINEL"}
	p := petReactionPrompt(msg)
	assert.Contains(t, p, "日报")
	assert.Contains(t, p, "任务完成")
	assert.Contains(t, p, "job_run")
	assert.Contains(t, p, "/runs/1")
	assert.NotContains(t, p, "SECRET_BODY_SENTINEL")

	cases := []struct {
		raw, wantText, wantDecision string
	}{
		{`{"decision":"ignore","text":""}`, "", "ignore"},
		{`{"decision":"suggest","text":"你在写发布说明，需要我核对变更吗？"}`, "你在写发布说明，需要我核对变更吗？", "suggest"},
		{"```json\n{\"decision\":\"suggest\",\"text\":\"hi\"}\n```", "hi", "suggest"},
		{`not json`, "", "ignore"},
		{`{"decision":"unknown","text":"x"}`, "", "ignore"},
		{`{"decision":"suggest","text":""}`, "", "ignore"},
	}
	for _, tc := range cases {
		gotText, gotDecision := parsePetReaction(tc.raw)
		assert.Equal(t, tc.wantDecision, gotDecision, tc.raw)
		assert.Equal(t, tc.wantText, gotText, tc.raw)
	}
	long := `{"decision":"suggest","text":"` + string(make([]rune, 0)) + "1234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890" + `"}`
	got, dec := parsePetReaction(long)
	assert.Equal(t, "suggest", dec)
	assert.LessOrEqual(t, len([]rune(got)), petReactionMaxRunes)
}

func TestPetReactionQueueAndInboxHook(t *testing.T) {
	srv, d := newAIJobSaveTestServer(t)
	now := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)
	srv.petNowFunc = func() time.Time { return now }
	for i := 0; i < 4; i++ {
		srv.enqueueReaction(1, 2, "msg"+string(rune('0'+i)), "inbox", string(rune('0'+i)))
	}
	got := srv.takeReactions(1, 2)
	require.Len(t, got, petReactionQueueLimit)
	assert.Equal(t, "msg1", got[0].Text)
	assert.Empty(t, srv.takeReactions(1, 2))
	assert.NotNil(t, srv.takeReactions(1, 2))

	srv.enqueueReaction(1, 3, "other-org", "inbox", "x")
	assert.Empty(t, srv.takeReactions(2, 3))
	assert.Len(t, srv.takeReactions(1, 3), 1)

	// TTL
	srv.enqueueReaction(1, 4, "old", "inbox", "x")
	now = now.Add(31 * time.Minute)
	assert.Empty(t, srv.takeReactions(1, 4))

	// 关闭反应配置时：写入收件箱仍然成功且不投递
	off := false
	srv.cfg.AI.PetReaction.Enabled = &off
	ctx := context.Background()
	orgID, err := d.EnsureOrg(ctx, "acme")
	require.NoError(t, err)
	userID, err := d.UpsertUser(ctx, orgID, "alice", "hash", db.RoleIDUser)
	require.NoError(t, err)
	id, err := srv.insertInboxMessage(ctx, db.InboxMessage{OrgID: orgID, UserID: userID, Source: "job_run", Subject: "s", Body: "b"})
	require.NoError(t, err)
	assert.Greater(t, id, int64(0))
	assert.Empty(t, srv.takeReactions(orgID, userID))
}
