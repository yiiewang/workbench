package sessionverify

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseNormalizeAndCompare(t *testing.T) {
	sessionJSON := json.RawMessage(`[
		{"clientMsgId":"u1","role":"user","content":"hi","steps":[],"usage":{"total_tokens":1}},
		{"clientMsgId":"a1","role":"assistant","content":"done","toolCalls":[{"id":"c1","name":"list_tasks","arguments":"{\"a\":1}"}],"steps":[{"kind":"tool"}],"trace":[]}
	]`)
	rows, err := ParseSessionMessagesJSON(sessionJSON)
	require.NoError(t, err)
	require.Len(t, rows, 2)
	assert.Equal(t, "u1", rows[0].ClientMsgID)
	assert.Contains(t, rows[1].Fields, "toolCalls")

	// derived: user -> assistant(toolCalls) -> tool -> assistant(final)
	derived := []DerivedEvent{
		{Role: "user", Content: "hi"},
		{Role: "assistant", ToolCalls: []ToolCall{{ID: "c1", Name: "list_tasks", Arguments: `{"a": 1}`}}},
		{Role: "tool", ToolCallID: "c1", Content: `{"ok":true}`},
		{Role: "assistant", Content: "done"},
	}
	sess := NormalizeSessionRows(rows)
	norm := NormalizeDerived(derived)
	require.Len(t, norm, 2, "tool rows filtered and consecutive assistants folded")
	assert.Equal(t, "done", norm[1].Content)
	require.Len(t, norm[1].ToolCalls, 1)
	assert.Equal(t, `{"a":1}`, norm[1].ToolCalls[0].Arguments)
	assert.True(t, CompareSessionRun(sess, norm).OK())

	// malformed arguments on both sides normalize to "{}"
	badSession := []RawSessionMessage{{
		Role: "assistant", Content: "done",
		Fields: map[string]json.RawMessage{"toolCalls": json.RawMessage(`[{"id":"c1","name":"n","arguments":"{bad"}]`)},
	}}
	badDerived := []DerivedEvent{{Role: "assistant", Content: "done", ToolCalls: []ToolCall{{ID: "c1", Name: "n", Arguments: "{}"}}}}
	assert.True(t, CompareSessionRun(NormalizeSessionRows(badSession), NormalizeDerived(badDerived)).OK())

	// malformed toolCalls JSON ignored
	ignored := NormalizeSessionRows([]RawSessionMessage{{Role: "assistant", Content: "x", Fields: map[string]json.RawMessage{"toolCalls": json.RawMessage(`not-json`)}}})
	require.Len(t, ignored, 1)
	assert.Empty(t, ignored[0].ToolCalls)

	// detect content / toolCalls / count / order diffs
	diff := CompareSessionRun(
		[]Message{{Role: "user", Content: "bye"}, {Role: "assistant", Content: "wrong"}},
		[]Message{{Role: "user", Content: "hi"}, {Role: "assistant", Content: "done"}},
	)
	assert.False(t, diff.OK())
	assert.Equal(t, "content", diff.Items[0].Field)
	assert.Equal(t, "content", diff.Items[1].Field)

	countDiff := CompareSessionRun([]Message{{Role: "user", Content: "hi"}}, nil)
	require.Len(t, countDiff.Items, 1)
	assert.Equal(t, "count", countDiff.Items[0].Field)

	// top-level malformed / empty / whitespace / null JSON returns error
	for _, raw := range []string{`not-array`, ``, `   `, `null`, `{}`} {
		_, err := ParseSessionMessagesJSON(json.RawMessage(raw))
		require.Error(t, err, "raw=%q", raw)
	}
	// empty assistant row dropped on both sides
	assert.Empty(t, NormalizeSessionRows([]RawSessionMessage{{Role: "assistant", Content: ""}}))
	assert.Empty(t, NormalizeDerived(nil))
}
