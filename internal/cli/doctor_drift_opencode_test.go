package cli

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/adapter"
	"github.com/insajin/autopus-adk/pkg/adapter/opencode"
	"github.com/insajin/autopus-adk/pkg/config"
)

func TestContentDrift_OpenCodeOfflineV2(t *testing.T) {
	dir := t.TempDir()
	cfg := config.DefaultFullConfig("drift-opencode")
	cfg.Platforms = []string{"opencode"}
	_, err := opencode.NewWithRoot(dir, opencode.WithCLIVersion("2.0.10")).Generate(t.Context(), cfg)
	require.NoError(t, err)
	t.Setenv("PATH", t.TempDir())

	// A failed version probe must not reinterpret installed V2 skills as V1.
	res, ok := findContentDrift(collectContentDrift(dir, cfg), "opencode")
	require.True(t, ok)
	require.Empty(t, res.DriftPaths)

	// Keep checking the runtime-specific router even without the CLI.
	const router = ".agents/skills/auto/SKILL.md"
	require.NoError(t, adapter.WriteFileIfChanged(filepath.Join(dir, router), []byte("outdated"), 0644))
	res, ok = findContentDrift(collectContentDrift(dir, cfg), "opencode")
	require.True(t, ok)
	require.Equal(t, []string{router}, res.DriftPaths)
}
