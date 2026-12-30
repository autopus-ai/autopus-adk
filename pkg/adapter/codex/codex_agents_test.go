package codex

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/insajin/autopus-adk/pkg/adapter"
	"github.com/insajin/autopus-adk/pkg/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateAgents(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	a := NewWithRoot(dir)
	cfg := config.DefaultFullConfig("test-project")

	files, err := a.generateAgents(cfg)
	require.NoError(t, err)
	assertOneTOMLPerCanonicalAgent(t, files)

	for _, f := range files {
		fullPath := filepath.Join(dir, f.TargetPath)
		assert.FileExists(t, fullPath)
		assert.Contains(t, f.TargetPath, ".codex/agents/")
		assert.Contains(t, string(f.Content), "test-project")
	}
}

func TestGenerateAgents_TOMLContent(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	a := NewWithRoot(dir)
	cfg := config.DefaultFullConfig("test-project")

	files, err := a.generateAgents(cfg)
	require.NoError(t, err)

	for _, f := range files {
		content := string(f.Content)
		assert.Contains(t, content, "name =", "TOML %s should have name field", f.TargetPath)
		assert.Contains(t, content, "description =", "TOML %s should have description field", f.TargetPath)
		assert.NotContains(t, content, "\nmodel = ", f.TargetPath)
		assert.NotContains(t, content, "\nmodel_reasoning_effort =", f.TargetPath)
		assert.Contains(t, content, "developer_instructions =", "TOML %s should have instructions", f.TargetPath)
		assert.Contains(t, content, "developer_instructions = '''", "TOML %s should use literal multiline strings", f.TargetPath)
		assert.NotContains(t, content, "[developer_instructions]", "TOML %s should use flat instructions field", f.TargetPath)
		assert.Contains(t, content, "Supervisor Return Contract", "TOML %s should include common worker result contract", f.TargetPath)
		assert.Contains(t, content, "`owned_paths`", "TOML %s should require owned_paths", f.TargetPath)
		assert.Contains(t, content, "`changed_files`", "TOML %s should require changed_files", f.TargetPath)
		assert.Contains(t, content, "`verification`", "TOML %s should require verification", f.TargetPath)
		assert.Contains(t, content, "`blockers`", "TOML %s should require blockers", f.TargetPath)
		assert.Contains(t, content, "`next_required_step`", "TOML %s should require next_required_step", f.TargetPath)
	}
}

func TestPrepareAgentFiles_NoDiskWrite(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	a := NewWithRoot(dir)
	cfg := config.DefaultFullConfig("test-project")

	files, err := a.prepareAgentFiles(cfg)
	require.NoError(t, err)
	assertOneTOMLPerCanonicalAgent(t, files)

	agentsDir := filepath.Join(dir, ".codex", "agents")
	_, err = os.Stat(agentsDir)
	assert.True(t, os.IsNotExist(err), "prepareAgentFiles should not create files on disk")
}

// assertOneTOMLPerCanonicalAgent checks the managed agent set against the
// canonical agent registry by name, not by today's count.
func assertOneTOMLPerCanonicalAgent(t *testing.T, files []adapter.FileMapping) {
	t.Helper()
	var want, got []string
	for _, name := range config.CanonicalAgentNames() {
		want = append(want, name+".toml")
	}
	for _, f := range files {
		got = append(got, filepath.Base(f.TargetPath))
	}
	require.NotEmpty(t, want)
	assert.ElementsMatch(t, want, got)
}
