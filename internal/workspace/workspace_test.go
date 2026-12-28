package workspace

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNormalizeFilePath(t *testing.T) {
	good := []struct{ in, want string }{
		{"/notes/a.md", "notes/a.md"},
		{"notes/a.md", "notes/a.md"},
		{"notes//a.md", "notes/a.md"},
		{`notes\a.md`, "notes/a.md"},
		{"/notes/dir/", "notes/dir"},
	}
	for _, tc := range good {
		got, err := NormalizeFilePath(tc.in)
		require.NoError(t, err, "input %q", tc.in)
		assert.Equal(t, tc.want, got, "input %q", tc.in)
	}
	bad := []string{"", "/", ".", "..", "a/../b", "a/./b", "../a", "a/..", "bad\x01", "C:/x", `\..\x`}
	for _, in := range bad {
		_, err := NormalizeFilePath(in)
		require.Error(t, err, "input %q", in)
		assert.ErrorIs(t, err, ErrInvalidPath, "input %q", in)
	}
}

func TestNormalizeWorkspaceRoot(t *testing.T) {
	for _, in := range []string{"", "/", `\`} {
		got, err := NormalizeWorkspaceRoot(in)
		require.NoError(t, err)
		assert.Equal(t, "", got, "input %q", in)
	}
	got, err := NormalizeWorkspaceRoot("/projects/demo/")
	require.NoError(t, err)
	assert.Equal(t, "projects/demo", got)

	bad := []string{"..", "a/../b", "workbench/pipelines/x", "/workbench/jobs", "/runs/_pipeline/abc", ".agent", "projects/.hidden"}
	for _, in := range bad {
		_, err := NormalizeWorkspaceRoot(in)
		require.Error(t, err, "input %q", in)
		assert.ErrorIs(t, err, ErrInvalidPath, "input %q", in)
	}
}

func TestExcludedArtifactPath(t *testing.T) {
	excluded := []string{"workbench/jobs/a.json", "workbench/pipelines/r1/steps.json", "workbench/sessions/x", "runs/_pipeline/r1/steps.json", ".agent/memory.md", "notes/.hidden/a.md"}
	for _, p := range excluded {
		assert.True(t, isExcludedArtifactPath(p), "path %q", p)
	}
	notExcluded := []string{"notes/a.md", "projects/demo/a.md", "workbench/other.txt", "workbench/memory.md"}
	for _, p := range notExcluded {
		assert.False(t, isExcludedArtifactPath(p), "path %q", p)
	}
}

func TestMatchWorkspaceRoot(t *testing.T) {
	assert.True(t, matchWorkspaceRoot("projects/demo/a.md", "projects/demo"))
	assert.True(t, matchWorkspaceRoot("projects/demo", "projects/demo"))
	assert.False(t, matchWorkspaceRoot("projects/demo2/a.md", "projects/demo"))
	assert.False(t, matchWorkspaceRoot("notes/a.md", "projects/demo"))
	assert.True(t, matchWorkspaceRoot("anything", ""))
}
