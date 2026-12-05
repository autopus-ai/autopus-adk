package opencode

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/config"
)

// The V2 plugin's gate follows the switches that decide the Claude Code
// Stop hooks; the budget reaches `auto verify stop --budget` and the kill
// timer outlasts it.
func TestGateFor_FollowsTheStopHookSwitches(t *testing.T) {
	off := false
	cfg := config.DefaultFullConfig("demo")
	cfg.Language.AIResponses = "ko"
	assert.Equal(t, []string{"stop", "language"}, gateFor(cfg).Checks)
	cfg.Language.AIResponses = "en"
	assert.Equal(t, []string{"stop"}, gateFor(cfg).Checks)
	cfg.Hooks.VerifyStop = &off
	assert.Empty(t, gateFor(cfg).Checks)
	assert.True(t, gateFor(cfg).Notice, "the notice does not depend on the Stop switches")

	cfg = config.DefaultFullConfig("demo")
	cfg.Hooks.VerifyStopBudget = "15m"
	gate := gateFor(cfg)
	assert.Equal(t, 15*time.Minute, gate.Budget)
	assert.Equal(t, config.VerifyStopHookTimeout(15*time.Minute), gate.Timeout)
	body, err := renderHookPluginV2WithGate(nil, gate)
	require.NoError(t, err)
	assert.Contains(t, body, `const STOP_BUDGET = "15m0s"`)
	assert.Contains(t, body, `const STOP_CHECKS = ["stop"]`)
	assert.Contains(t, body, "const RULE_NOTICE = true")
	assert.NotContains(t, body, "__STOP_")
}

// The adapter's V2 plugin carries the gate; the V1 plugin does not.
func TestPreparePluginMappings_GateOnlyOnV2(t *testing.T) {
	cfg := config.DefaultFullConfig("demo")
	v2, err := NewWithRoot(t.TempDir(), WithCLIVersion("2.0.10")).preparePluginMappings(cfg)
	require.NoError(t, err)
	require.Len(t, v2, 1)
	assert.Contains(t, string(v2[0].Content), `const STOP_CHECKS = ["stop"`)
	assert.Contains(t, string(v2[0].Content), `case "session.execution.succeeded":`)

	v1, err := NewWithRoot(t.TempDir(), WithCLIVersion("1.18.7")).preparePluginMappings(cfg)
	require.NoError(t, err)
	require.Len(t, v1, 1)
	assert.NotContains(t, string(v1[0].Content), "STOP_CHECKS")

	plain, err := renderHookPluginV2(nil)
	require.NoError(t, err)
	assert.Contains(t, plain, "const STOP_CHECKS = []")
	assert.Contains(t, plain, "const RULE_NOTICE = false")
}
