package content

import (
	"github.com/insajin/autopus-adk/pkg/adapter"
	"github.com/insajin/autopus-adk/pkg/config"
)

// RewakeHookTimeout is the Claude Code timeout, in seconds, of the
// asyncRewake Stop hook. Claude Code kills an async hook at its timeout (600
// seconds when none is set), so the hook's own wait stays below it.
const RewakeHookTimeout = 3600

const (
	rewakeCommand       = "auto verify rewake"
	teammateIdleCommand = "auto verify teammate-idle"
)

// generateRewakeHooks registers, next to the verification gate on Claude
// Code, the two hooks that keep a session from sleeping on work nothing will
// wake it for: an asyncRewake Stop hook that wakes the session when it
// stopped with work in flight and has not stopped again since, and a
// TeammateIdle hook that keeps an agent-team teammate working when it goes
// idle on a promise with no waiter. Neither exists on another CLI.
func generateRewakeHooks(cfg config.HooksConf, platform string) []adapter.HookConfig {
	if (platform != "claude" && platform != "claude-code") || !cfg.IsVerifyStopEnabled() {
		return nil
	}
	return []adapter.HookConfig{
		{Event: "Stop", Type: "command", Command: rewakeCommand, Timeout: RewakeHookTimeout, AsyncRewake: true},
		{Event: "TeammateIdle", Type: "command", Command: teammateIdleCommand, Timeout: 10},
	}
}
