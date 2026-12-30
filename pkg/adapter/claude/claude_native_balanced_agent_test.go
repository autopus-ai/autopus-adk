package claude_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/adapter/claude"
	"github.com/insajin/autopus-adk/pkg/config"
)

// Managed roles inherit the session. An explicit model changes only its
// own agent and never reintroduces a preset reasoning level.
func TestClaudeGeneratedRolesInheritSession(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"balanced", "ultra", "custom"} {
		t.Run(mode, func(t *testing.T) {
			cfg := config.DefaultFullConfig("inherit")
			cfg.Quality.Presets["custom"] = config.QualityPreset{
				Agents:  map[string]string{"reviewer": "haiku", "frontend-specialist": "haiku", "qa-explorer": "haiku", "ux-validator": "haiku"},
				Efforts: map[string]string{"reviewer": "low", "frontend-specialist": "max"},
			}
			cfg.Quality.Providers = map[string]string{config.QualityProviderClaude: mode}
			dir := generateClaudeAgents(t, cfg)
			for _, agent := range config.CanonicalAgentNames() {
				lines := agentFrontmatterLines(t, dir, agent+".md")
				want := "inherit"
				if mode == "custom" && agent == "reviewer" {
					want = "haiku"
				}
				assert.Contains(t, lines, "model: "+want, agent)
				for _, line := range lines {
					assert.False(t, strings.HasPrefix(line, "effort:"), "%s: %s", agent, line)
				}
			}
		})
	}
}

// TestClaudeGenerateLeavesUnmanagedAgentFilesUntouched pins the ownership
// boundary: the profile rewrite only reaches agents the harness installs under
// .claude/agents/autopus, never a user's own agent beside them.
func TestClaudeGenerateLeavesUnmanagedAgentFilesUntouched(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	custom := filepath.Join(root, ".claude", "agents", "my-reviewer.md")
	require.NoError(t, os.MkdirAll(filepath.Dir(custom), 0o755))
	original := "---\nname: my-reviewer\nmodel: opus\neffort: high\n---\n\nMy own reviewer.\n"
	require.NoError(t, os.WriteFile(custom, []byte(original), 0o644))

	_, err := claude.NewWithRoot(root).Generate(context.Background(), config.DefaultFullConfig("native-balanced"))
	require.NoError(t, err)

	got, err := os.ReadFile(custom)
	require.NoError(t, err)
	assert.Equal(t, original, string(got))
}

// Only the reviewer can use a code-review pin. An explicit inheritance
// request must take precedence over a stored legacy reviewer alias.
func TestClaudeCodeReviewerPinIsScoped(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ pin, want string }{
		{"", "haiku"}, {"claude-opus-5-6", "claude-opus-5-6"}, {"inherit", "inherit"},
	} {
		cfg := config.DefaultFullConfig("code-review")
		cfg.Quality.Presets["balanced"].Agents["reviewer"] = "haiku"
		loaded, err := config.ParseConfig([]byte(fmt.Sprintf(`mode: full
project_name: example
platforms: [claude-code]
orchestra:
  providers:
    claude:
      binary: claude
      code_review_model: %q
      spec_review_model: sonnet
`, tc.pin)))
		require.NoError(t, err)
		cfg.Orchestra = loaded.Orchestra
		dir := generateClaudeAgents(t, cfg)
		for _, agent := range config.CanonicalAgentNames() {
			lines := agentFrontmatterLines(t, dir, agent+".md")
			want := "inherit"
			if agent == "reviewer" {
				want = tc.want
			}
			assert.Equal(t, want, frontmatterValue(lines, "model"), agent)
			assert.Empty(t, frontmatterValue(lines, "effort"), agent)
		}
	}
}
