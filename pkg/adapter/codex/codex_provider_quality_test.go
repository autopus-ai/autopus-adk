package codex

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/config"
)

func TestGenerateCodexSurfacesUseCodexProviderOverride(t *testing.T) {
	t.Parallel()

	tests := []struct{ name, global, codex string }{{"global ultra codex balanced", "ultra", "balanced"}, {"global balanced codex ultra", "balanced", "ultra"}}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			adapter := NewWithRoot(dir)
			cfg := config.DefaultFullConfig("provider-quality")
			cfg.Quality.Default = tt.global
			cfg.Quality.Providers = map[string]string{
				config.QualityProviderClaude: tt.global,
				config.QualityProviderCodex:  tt.codex,
			}
			cfg.Quality.SupervisorModelPolicy = config.SupervisorModelPolicyQuality

			configFiles, err := adapter.prepareConfigFile(cfg)
			require.NoError(t, err)
			root := strings.SplitN(string(configFiles[0].Content), "[agents]", 2)[0]
			require.Contains(t, root, "approval_policy")
			assert.NotContains(t, root, "\nmodel =")
			assert.NotContains(t, root, "model_reasoning_effort")
			loaded, err := config.ParseConfig([]byte(`mode: full
project_name: example
platforms: [codex]
orchestra:
  providers:
    codex:
      binary: codex
      code_review_model: user-choice
`))
			require.NoError(t, err)
			cfg.Orchestra = loaded.Orchestra
			agentFiles, err := adapter.generateAgents(cfg)
			require.NoError(t, err)
			byPath := make(map[string]string, len(agentFiles))
			for _, file := range agentFiles {
				byPath[file.TargetPath] = string(file.Content)
			}
			planner := byPath[filepath.Join(".codex", "agents", "reviewer.toml")]
			tester := byPath[filepath.Join(".codex", "agents", "ux-validator.toml")]
			assert.Contains(t, planner, `model = "user-choice"`)
			assert.NotContains(t, planner, "model_reasoning_effort")
			assert.Contains(t, tester, `name = "ux-validator"`)
			assert.NotContains(t, tester, "\nmodel =")
			assert.NotContains(t, tester, "model_reasoning_effort")
		})
	}
}
