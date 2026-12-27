package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const workflowTestBase = `
mode: full
project_name: test
platforms:
  - claude-code
`

func writeWorkflowConfig(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(
		filepath.Join(dir, "autopus.yaml"),
		[]byte(workflowTestBase+body),
		0o644,
	))
	return dir
}

func TestWorkflowCoverageIsOptIn(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, body string
		want       int
	}{
		{"absent", "", 0},
		{"sibling", "workflow:\n  auto_team: false\n", 0},
		{"disabled", "workflow:\n  coverage_threshold: 0\n", 0},
		{"existing", "workflow:\n  coverage_threshold: 85\n", 85},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := writeWorkflowConfig(t, tc.body)
			cfg, err := Load(dir)
			require.NoError(t, err)
			require.NoError(t, Save(dir, cfg))
			reloaded, err := LoadPreview(dir)
			require.NoError(t, err)
			assert.Equal(t, tc.want, reloaded.Workflow.CoverageThreshold, "unexpected threshold after save")
		})
	}
}

func TestLoad_ExplicitThresholdOverridesCoverageFloor(t *testing.T) {
	t.Parallel()

	cfg, err := Load(writeWorkflowConfig(t, "workflow:\n  coverage_threshold: 70\n"))

	require.NoError(t, err)
	assert.Equal(t, 70, cfg.Workflow.CoverageThreshold)
}

// A missing config file resolves through DefaultFullConfig rather than the
// unmarshal path, so it needs its own row.
func TestLoad_MissingConfigFileHasNoCoverageFloor(t *testing.T) {
	t.Parallel()

	cfg, err := Load(t.TempDir())

	require.NoError(t, err)
	assert.Equal(t, 0, cfg.Workflow.CoverageThreshold)
}
