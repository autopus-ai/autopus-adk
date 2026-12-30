package cli_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/config"
)

func TestInit_ClaudeReviewInheritsAcrossPresets(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"balanced", "ultra"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			cmd := newTestRootCmd()
			cmd.SetArgs([]string{"init", "--dir", dir, "--project", "inherit", "--platforms", "claude-code", "--quality", mode, "--yes"})
			require.NoError(t, cmd.Execute())
			cfg, err := config.Load(dir)
			require.NoError(t, err)
			assert.Equal(t, []string{"--print", "--output-format", "json"}, cfg.Orchestra.Providers["claude"].Args)
			assert.Empty(t, cfg.Orchestra.Commands["review"].Providers, "review takes the review gate's list")
		})
	}
}
