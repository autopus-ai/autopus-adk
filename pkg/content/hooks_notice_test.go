package content

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/config"
)

// The rule notice rides on each platform's own prompt event, and only where
// the shared hook projection is the delivery path: Claude Code has `auto
// rules sticky`, omp and OpenCode run it from their extension and plugin.
func TestGenerateProjectHookConfigs_RuleNotice(t *testing.T) {
	cfg := &config.HarnessConfig{}
	want := map[string]struct {
		event   string
		command string
		timeout int
	}{
		"codex":           {"UserPromptSubmit", "auto rules notice --platform codex", 10},
		"antigravity-cli": {"PreInvocation", "auto rules notice --platform agy", 10},
		"gemini":          {"BeforeAgent", "auto rules notice --platform gemini", 10000},
	}
	for _, platform := range []string{"codex", "antigravity-cli", "gemini", "claude-code", "opencode"} {
		hooks, _, err := GenerateProjectHookConfigs(cfg, platform, true)
		require.NoError(t, err)
		var found []string
		for _, h := range hooks {
			if h.Command == ruleNoticeCommand+"codex" || h.Command == ruleNoticeCommand+"agy" || h.Command == ruleNoticeCommand+"gemini" {
				found = append(found, h.Event)
				w := want[platform]
				assert.Equal(t, w.event, h.Event, platform)
				assert.Equal(t, w.command, h.Command, platform)
				assert.Equal(t, w.timeout, h.Timeout, platform)
			}
		}
		if _, ok := want[platform]; ok {
			assert.Len(t, found, 1, platform)
		} else {
			assert.Empty(t, found, platform)
		}
	}
}
