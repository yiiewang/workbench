package pattern

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yiiewang/workbench/internal/pipeline"
)

func TestNormalizeToolNamePrivacy(t *testing.T) {
	for _, raw := range []string{
		"https://example.com/a", "/etc/passwd", "C:/secret", "a@b.com",
		"UPPER", "list tasks", "tool/list_tasks", "tool/tool/list_tasks", "a.b",
	} {
		_, err := NormalizeToolName("tool.call", raw)
		require.Error(t, err, "raw=%q", raw)
	}
	got, err := NormalizeToolName("tool.call", "list_tasks")
	require.NoError(t, err)
	assert.Equal(t, "tool/list_tasks", got)
	got, err = NormalizeToolName("step.started", "tool/list_tasks")
	require.NoError(t, err)
	assert.Equal(t, "tool/list_tasks", got)
}

func TestExtractClusterAndBuildDraft(t *testing.T) {
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	sigs := make([]Signature, 0, 3)
	for i := 1; i <= 3; i++ {
		sig, err := ExtractSignature("exec"+string(rune('0'+i)), 1, 2, now.AddDate(0, 0, -i).Format(time.RFC3339),
			[]StepSignal{{Kind: "tool.call", Name: "list_tasks"}, {Kind: "step.started", Name: "tool/summarize"}}, 1)
		require.NoError(t, err)
		assert.Equal(t, 1, sig.ExcludedWriteSteps)
		sigs = append(sigs, sig)
	}
	// too old ignored
	old, err := ExtractSignature("old", 1, 2, now.AddDate(0, 0, -40).Format(time.RFC3339),
		[]StepSignal{{Kind: "tool.call", Name: "list_tasks"}}, 0)
	require.NoError(t, err)
	patterns := Cluster(append(sigs, old), 3, 30, now)
	require.Len(t, patterns, 1)
	assert.Equal(t, 3, patterns[0].Count)
	assert.Equal(t, 3, patterns[0].ExcludedWriteSteps)
	assert.Equal(t, []string{"tool/list_tasks", "tool/summarize"}, patterns[0].Steps)

	// 混合租户不互相覆盖
	mixed := append([]Signature{}, sigs...)
	for i := 1; i <= 3; i++ {
		sig, err := ExtractSignature("other"+string(rune('0'+i)), 9, 99, now.AddDate(0, 0, -i).Format(time.RFC3339),
			[]StepSignal{{Kind: "tool.call", Name: "list_tasks"}, {Kind: "step.started", Name: "tool/summarize"}}, 0)
		require.NoError(t, err)
		mixed = append(mixed, sig)
	}
	assert.Len(t, Cluster(mixed, 3, 30, now), 2)

	// SQLite datetime('now') 超期窗口生效
	expired, err := ExtractSignature("old-sqlite", 1, 2, now.AddDate(0, 0, -40).Format("2006-01-02 15:04:05"),
		[]StepSignal{{Kind: "tool.call", Name: "list_tasks"}}, 0)
	require.NoError(t, err)
	assert.Empty(t, Cluster([]Signature{expired}, 1, 30, now))

	// strict privacy: signature JSON contains no path/url/email
	b, err := json.Marshal(patterns[0])
	require.NoError(t, err)
	assert.NotContains(t, string(b), "example.com")
	assert.NotContains(t, string(b), "/etc/passwd")

	def, err := BuildDraft(patterns[0], "weekly")
	require.NoError(t, err)
	assert.Empty(t, def.AllowWrite)
	require.Len(t, def.Steps, 2)
	assert.Equal(t, "s1", def.Steps[0].ID)
	assert.Equal(t, "tool/list_tasks", def.Steps[0].Uses)
	pdef := pipeline.Definition{Name: def.Name, Steps: []pipeline.Step{{ID: "s1", Uses: def.Steps[0].Uses}, {ID: "s2", Uses: def.Steps[1].Uses}}}
	require.NoError(t, pdef.Validate())
	layers, _ := pdef.Layers()
	require.Len(t, layers, 2, "omitted needs (nil) must be sequential, not parallel []")
}
