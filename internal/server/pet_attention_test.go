package server

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPetAttentionValidation(t *testing.T) {
	valid := &petAttentionRequest{
		Focus:         petFocusSnapshot{Module: "file", ObjectType: "file", ObjectID: "docs/a.md", Mode: "edit", DwellMs: 42000},
		Recent:        []petFocusSnapshot{{Module: "todo", ObjectType: "task", ObjectID: "12", Mode: "view", DwellMs: 5000}},
		ActivityState: "active",
	}
	assert.Empty(t, validatePetAttentionPayload(valid))

	cases := []*petAttentionRequest{
		{Focus: petFocusSnapshot{Module: "bad", ObjectType: "file", ObjectID: "a", Mode: "view"}, ActivityState: "active"},
		{Focus: petFocusSnapshot{Module: "file", ObjectType: "file", ObjectID: "a\nb", Mode: "view"}, ActivityState: "active"},
		{Focus: petFocusSnapshot{Module: "file", ObjectType: "none", ObjectID: "x", Mode: "view"}, ActivityState: "active"},
		{Focus: petFocusSnapshot{Module: "file", ObjectType: "file", ObjectID: "a", Mode: "view", DwellMs: petAttentionMaxDwellMs + 1}, ActivityState: "active"},
		{Focus: valid.Focus, Recent: make([]petFocusSnapshot, petAttentionMaxRecent+1), ActivityState: "active"},
		{Focus: valid.Focus, ActivityState: "sleeping"},
	}
	for i, c := range cases {
		assert.NotEmpty(t, validatePetAttentionPayload(c), "case %d", i)
	}
}

func TestPetWorkingMemoryTTLAndPrompt(t *testing.T) {
	srv, _ := newAIJobSaveTestServer(t)
	now := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)
	srv.petNowFunc = func() time.Time { return now }
	st := srv.petSubsystemState()
	require.NotNil(t, st)

	req := &petAttentionRequest{
		Focus:         petFocusSnapshot{Module: "file", ObjectType: "file", ObjectID: "docs/a.md", Mode: "edit", DwellMs: 42000},
		ActivityState: "active",
	}
	st.updateWorking(1, 2, req, now)
	prompt := srv.petWorkingMemoryPrompt(1, 2)
	assert.Contains(t, prompt, "docs/a.md")
	assert.Contains(t, prompt, "42s")
	// 跨组织/用户隔离
	assert.Empty(t, srv.petWorkingMemoryPrompt(9, 2))
	assert.Empty(t, srv.petWorkingMemoryPrompt(1, 3))

	// 不同用户同 object 不串
	st.updateWorking(1, 3, req, now)
	assert.Contains(t, srv.petWorkingMemoryPrompt(1, 3), "docs/a.md")

	// TTL 过期
	now = now.Add(31 * time.Minute)
	assert.Empty(t, srv.petWorkingMemoryPrompt(1, 2))
}

func TestPetAttentionRateLimit(t *testing.T) {
	srv, _ := newAIJobSaveTestServer(t)
	now := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)
	srv.petNowFunc = func() time.Time { return now }
	st := srv.petSubsystemState()
	for i := 0; i < petAttentionRatePerMinute; i++ {
		assert.True(t, st.allowAttention(now, 7), "request %d should pass", i)
	}
	assert.False(t, st.allowAttention(now, 7))
	now = now.Add(61 * time.Second)
	assert.True(t, st.allowAttention(now, 7))
}
