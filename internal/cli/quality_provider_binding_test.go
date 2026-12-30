package cli

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/insajin/autopus-adk/pkg/config"
)

func TestClaudeProviderQualityFeedsRouteTeamBinding(t *testing.T) {
	t.Parallel()

	quality := config.DefaultFullConfig("claude-binding").Quality
	quality.Default = "ultra"
	quality.Providers = map[string]string{
		config.QualityProviderClaude: "balanced",
		config.QualityProviderCodex:  "ultra",
	}

	persisted := resolveTeamQualityBinding(
		quality.EffectiveMode(config.QualityProviderClaude),
		"",
	)
	assert.Equal(t, 1, persisted.Phases["review"].VerifyVotes)
	assert.Empty(t, persisted.Phases["planning"].Model)
	assert.Empty(t, persisted.Phases["implementation"].Effort)

	explicitGlobal := quality.WithGlobalOverride("ultra")
	overrideBinding := resolveTeamQualityBinding(
		explicitGlobal.EffectiveMode(config.QualityProviderClaude),
		"",
	)
	assert.Equal(t, 3, overrideBinding.Phases["review"].VerifyVotes)
	assert.Empty(t, overrideBinding.Phases["planning"].Model)
	assert.Empty(t, overrideBinding.Phases["implementation"].Effort)
}
