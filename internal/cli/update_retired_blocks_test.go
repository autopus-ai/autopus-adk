package cli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// `auto update` on a workspace whose autopus.yaml predates 2026-08 cuts the
// retired router and telemetry blocks, keeps the rest of the settings, and
// names what it removed; before, the strict loader refused the file and
// the update could not run.
func TestUpdate_RemovesRetiredRouterAndTelemetryBlocks(t *testing.T) {
	isolateUpdateEnv(t)
	legacy := "project_name: legacy\nmode: full\nplatforms:\n  - claude-code\n" +
		"# model tiers from 2026-07\nrouter:\n  strategy: category\n  tiers:\n    fast: claude-haiku-4-6\n" +
		"telemetry:\n  enabled: true\n  retention_days: 30\n"
	dir := legacyPaneDir(t, []byte(legacy))
	path := filepath.Join(dir, "autopus.yaml")

	out := runRetiredKeyUpdate(t, dir)

	assert.Contains(t, out, "  - removed retired keys from autopus.yaml: router, telemetry\n")
	after, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.NotContains(t, string(after), "router:")
	assert.NotContains(t, string(after), "telemetry:")
	assert.Contains(t, string(after), "project_name: legacy")
}
