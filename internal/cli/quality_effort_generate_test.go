package cli

// Legacy effort data survives a quality edit and stays out of native roles.

import (
	"maps"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/config"
)

// applyEffortFixture saves cfg into a temp project and runs the real
// `auto quality balanced --apply` over it.
func applyEffortFixture(t *testing.T, cfg *config.HarnessConfig) string {
	t.Helper()
	newComposeUpdateRun(t, false, "")
	dir := t.TempDir()
	require.NoError(t, config.Save(dir, cfg))

	out, err := runQualityCompose(t, dir, nil, "balanced", "--apply")

	require.NoError(t, err, out)
	require.Contains(t, out, "quality.applied_platforms = 2", out)
	return dir
}

// A saved effort alone does not select a review model.
func TestQualityEffortApply_B1ReviewerAtHigh(t *testing.T) {
	cfg := composeFixtureConfig("claude-code", "codex")
	balanced := cfg.Quality.Presets["balanced"]
	balanced.Efforts = map[string]string{"reviewer": "high"}
	cfg.Quality.Presets["balanced"] = balanced

	dir := applyEffortFixture(t, cfg)

	assert.Equal(t, composeTableClaudeCell{model: "inherit"}, readComposeTableClaudeProfile(t, dir, "reviewer"))
	assert.Equal(t, config.CodexProfile{}, readComposeCodexProfile(t, dir, "reviewer"))
	assert.Equal(t, composeTableClaudeCell{model: "inherit"}, readComposeTableClaudeProfile(t, dir, "ux-validator"))
	assert.Equal(t, config.CodexProfile{}, readComposeCodexProfile(t, dir, "ux-validator"))
}

// Both non-review roles inherit even with explicit legacy effort metadata.
func TestQualityEffortApply_B2PreservesStoredEffortOnly(t *testing.T) {
	cfg := composeFixtureConfig("claude-code", "codex")
	agents := maps.Clone(cfg.Quality.Presets["balanced"].Agents)
	agents["frontend-specialist"], agents["ux-validator"] = "opus", "haiku"
	cfg.Quality.Presets["claude-custom"] = config.QualityPreset{
		Description: "Claude Code custom agent tiers",
		Agents:      agents,
		Efforts:     map[string]string{"frontend-specialist": "xhigh", "ux-validator": "high"},
	}
	cfg.Quality.Providers = map[string]string{config.QualityProviderClaude: "claude-custom"}

	dir := applyEffortFixture(t, cfg)

	assert.Equal(t, composeTableClaudeCell{model: "inherit"}, readComposeTableClaudeProfile(t, dir, "frontend-specialist"))
	assert.Equal(t, composeTableClaudeCell{model: "inherit"}, readComposeTableClaudeProfile(t, dir, "ux-validator"))
	data, err := os.ReadFile(filepath.Join(dir, ".claude", "agents", "autopus", "ux-validator.md"))
	require.NoError(t, err)
	assert.Contains(t, string(data), "\nmodel: inherit\n")
	assert.NotContains(t, string(data), "\neffort:")
	assert.Equal(t, "high", composeBindLoad(t, dir).Quality.Presets["claude-custom"].Efforts["ux-validator"])
}
