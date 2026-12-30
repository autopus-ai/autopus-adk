package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClaudeReviewerProfile_InheritsIndependentlyOfProviderOverrides(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"balanced", "ultra"} {
		cfg := DefaultFullConfig("p")
		cfg.Quality.Default = mode
		entry := cfg.Orchestra.Providers["claude"]
		entry.Args = []string{"--print", "--model", "claude-opus-5-5", "--effort", "max", "--output-format", "json"}
		entry.ModelPolicy = ProviderModelPolicyPinned
		cfg.Orchestra.Providers["claude"] = entry
		_, err := MigrateOrchestraConfig(cfg)
		require.NoError(t, err)
		assert.Equal(t, entry, cfg.Orchestra.Providers["claude"])
		model, effort := cfg.Quality.ClaudeReviewerProfile()
		assert.Equal(t, "inherit", model)
		assert.Empty(t, effort)
	}
}
