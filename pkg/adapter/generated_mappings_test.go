package adapter

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/config"
)

func TestJoinMappingsStopsAtFirstError(t *testing.T) {
	t.Parallel()
	boom := errors.New("boom")
	calls := 0
	step := func(items []FileMapping, err error) func(*config.HarnessConfig) ([]FileMapping, error) {
		return func(*config.HarnessConfig) ([]FileMapping, error) { calls++; return items, err }
	}
	files, err := JoinMappings(nil, step([]FileMapping{GeneratedMapping("a", "x")}, nil), step(nil, boom), step(nil, nil))
	assert.ErrorIs(t, err, boom)
	assert.Nil(t, files)
	assert.Equal(t, 2, calls)

	files, err = JoinMappings(nil, step([]FileMapping{GeneratedMapping("a", "x")}, nil), step([]FileMapping{GeneratedMapping("b", "y")}, nil))
	require.NoError(t, err)
	assert.Equal(t, []string{"a", "b"}, []string{files[0].TargetPath, files[1].TargetPath})
}

func TestRewriteMappingsRecomputesChecksumWithoutMutatingInput(t *testing.T) {
	t.Parallel()
	in := []FileMapping{GeneratedMapping("a", "TeamCreate")}
	out := RewriteMappings(in, func(_ FileMapping, body string) string { return UnsupportedClaudeTeamSurface(body) })
	assert.Equal(t, "unsupported_claude_team_create", string(out[0].Content))
	assert.Equal(t, Checksum("unsupported_claude_team_create"), out[0].Checksum)
	assert.Equal(t, "TeamCreate", string(in[0].Content))
}

func TestRemoveEmptyDirLevel(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	full := filepath.Join(root, "full")
	require.NoError(t, os.MkdirAll(full, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(full, "f"), nil, 0o644))
	empty := filepath.Join(root, "empty")
	require.NoError(t, os.MkdirAll(empty, 0o755))

	ascend, err := RemoveEmptyDirLevel(full)
	require.NoError(t, err)
	assert.False(t, ascend)
	assert.DirExists(t, full)

	ascend, err = RemoveEmptyDirLevel(empty)
	require.NoError(t, err)
	assert.True(t, ascend)
	assert.NoDirExists(t, empty)

	ascend, err = RemoveEmptyDirLevel(filepath.Join(root, "missing"))
	require.NoError(t, err)
	assert.True(t, ascend)
}

func TestIsWorkflowName(t *testing.T) {
	t.Parallel()
	specs := WorkflowSpecs(HelperRouterWorkflowSpec)
	assert.True(t, IsWorkflowName(specs, "auto-review"))
	assert.False(t, IsWorkflowName(specs, "agent-teams"))
}
