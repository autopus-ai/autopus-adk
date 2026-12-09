package content_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/adapter"
	"github.com/insajin/autopus-adk/pkg/config"
	"github.com/insajin/autopus-adk/pkg/content"
)

func hookByCommand(hooks []adapter.HookConfig, command string) *adapter.HookConfig {
	for i := range hooks {
		if hooks[i].Command == command {
			return &hooks[i]
		}
	}
	return nil
}

// The rewake and TeammateIdle hooks exist on Claude Code only: Codex and
// Antigravity have neither asyncRewake nor TeammateIdle.
func TestGenerateProjectHookConfigs_RewakeOnClaudeCodeOnly(t *testing.T) {
	t.Parallel()
	cfg := config.DefaultFullConfig("demo")
	for _, platform := range []string{"claude-code", "claude", "codex", "antigravity-cli", "opencode"} {
		hooks, _, err := content.GenerateProjectHookConfigs(cfg, platform, true)
		require.NoError(t, err)
		rewake := hookByCommand(hooks, "auto verify rewake")
		idle := hookByCommand(hooks, "auto verify teammate-idle")
		claude := platform == "claude-code" || platform == "claude"
		assert.Equal(t, claude, rewake != nil, platform)
		assert.Equal(t, claude, idle != nil, platform)
		if claude {
			assert.Equal(t, "Stop", rewake.Event)
			assert.True(t, rewake.AsyncRewake)
			assert.Equal(t, content.RewakeHookTimeout, rewake.Timeout)
			assert.Equal(t, "TeammateIdle", idle.Event)
			assert.False(t, idle.AsyncRewake)
			sync := hookByCommand(hooks, "auto verify stop")
			require.NotNil(t, sync)
			assert.False(t, sync.AsyncRewake, "the gate stays synchronous")
		}
	}
}
