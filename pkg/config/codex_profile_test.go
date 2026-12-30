package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestQualityConfCodexSupervisorProfile(t *testing.T) {
	for _, mode := range []string{"balanced", "ultra", "custom"} {
		q := QualityConf{Default: mode, SupervisorModelPolicy: "quality"}
		require.Equal(t, SupervisorModelPolicyInherit, q.EffectiveSupervisorModelPolicy())
		require.Empty(t, q.CodexSupervisorProfile())
	}
}

func TestQualityConfCodexOrchestraProfile(t *testing.T) {
	pinned := ProviderEntry{Binary: "codex", ModelPolicy: "pinned", Args: []string{"exec", "-m", "user-choice"}}
	resolved, _ := ResolveCodexProviderProfile(pinned, nil)
	require.Equal(t, pinned.Args, resolved.Args)
	t.Parallel()
	assert.Equal(t, CodexProfile{}, (QualityConf{Default: "balanced"}).CodexOrchestraProfile())
	assert.Equal(t, CodexProfile{}, (QualityConf{Default: "ultra"}).CodexOrchestraProfile())
}

// No legacy combination should override the user session.
func TestQualityConfCodexAgentProfile(t *testing.T) {
	for _, mode := range []string{"balanced", "ultra", "custom"} {
		q := DefaultFullConfig("profile").Quality
		q.Default = mode
		for _, tier := range []string{"fable", "opus", "sonnet", "haiku", ""} {
			for _, effort := range []string{"low", "medium", "high", "xhigh", "max", "ultra", ""} {
				got := q.CodexAgentProfile("frontend-specialist", tier, effort)
				require.Equal(t, CodexProfile{}, got)
				require.Empty(t, q.CodexAgentModel("frontend-specialist", tier))
				require.Empty(t, q.CodexAgentEffort("frontend-specialist", tier, effort))
				require.Equal(t, "inherit", q.EffectiveSupervisorModelPolicy())
			}
		}
	}
}

func TestCodexModelForTier(t *testing.T) {
	t.Parallel()

	assert.Equal(t, CodexAstraModel, CodexModelForTier("fable"))
	assert.Equal(t, CodexSolModel, CodexModelForTier("opus"))
	assert.Equal(t, CodexLunaModel, CodexModelForTier("sonnet"))
	assert.Equal(t, CodexLunaModel, CodexModelForTier("haiku"))
	assert.Equal(t, CodexLunaModel, CodexModelForTier("unknown"))
}

func TestParseCodexModelCatalog(t *testing.T) {
	t.Parallel()

	catalog, err := ParseCodexModelCatalog([]byte(`{
		"models": [
			{
				"slug": "gpt-6.1-sol",
				"default_reasoning_level": "low",
				"supported_reasoning_levels": [
					{"effort": "xhigh", "description": "deep"},
					{"effort": "max", "description": "deeper"},
					{"effort": "ultra", "description": "delegated"}
				]
			}
		]
	}`))
	require.NoError(t, err)
	require.Len(t, catalog.Models, 1)
	assert.Equal(t, CodexSolModel, catalog.Models[0].Slug)
	assert.Equal(t, CodexEffortLow, catalog.Models[0].DefaultReasoningLevel)
	assert.True(t, catalog.Supports(CodexSolModel, CodexEffortUltra))
	assert.False(t, catalog.Supports(CodexSolModel, "unsupported"))
	assert.False(t, catalog.Supports("missing", CodexEffortXHigh))
}

func TestParseCodexModelCatalogRejectsInvalidOrEmptyCatalog(t *testing.T) {
	t.Parallel()

	for _, input := range [][]byte{nil, []byte(`not-json`), []byte(`{}`), []byte(`{"models": []}`)} {
		_, err := ParseCodexModelCatalog(input)
		require.Error(t, err)
	}
}

func TestResolveCodexProfile(t *testing.T) {
	t.Parallel()

	catalog := []byte(`{
		"models": [
			{"slug":"gpt-6.1-sol","supported_reasoning_levels":[{"effort":"xhigh"},{"effort":"max"},{"effort":"ultra"}]},
			{"slug":"gpt-6-luna","supported_reasoning_levels":[{"effort":"xhigh"},{"effort":"max"}]},
			{"slug":"gpt-5.6-sol","supported_reasoning_levels":[{"effort":"xhigh"},{"effort":"max"}]},
			{"slug":"gpt-5.5","supported_reasoning_levels":[{"effort":"xhigh"}]}
		]
	}`)

	t.Run("supported profile remains unchanged", func(t *testing.T) {
		got := ResolveCodexProfile(CodexProfile{Model: CodexSolModel, Effort: CodexEffortUltra}, catalog)
		assert.Equal(t, CodexResolutionSupported, got.Reason)
		assert.False(t, got.Fallback)
		assert.Equal(t, got.Requested, got.Effective)
	})

	t.Run("unsupported effort uses highest supported effort on same model", func(t *testing.T) {
		got := ResolveCodexProfile(CodexProfile{Model: CodexLunaModel, Effort: CodexEffortUltra}, catalog)
		assert.Equal(t, CodexResolutionEffortUnavailable, got.Reason)
		assert.True(t, got.Fallback)
		assert.Equal(t, CodexProfile{Model: CodexLunaModel, Effort: CodexEffortMax}, got.Effective)
	})

	t.Run("target model with no lower effort keeps model and defers effort", func(t *testing.T) {
		onlyHigherEffort := []byte(`{"models":[{"slug":"gpt-6.1-sol","supported_reasoning_levels":[{"effort":"medium"}]}]}`)
		got := ResolveCodexProfile(CodexProfile{Model: CodexSolModel, Effort: CodexEffortLow}, onlyHigherEffort)
		assert.Equal(t, CodexResolutionRuntimeDefault, got.Reason)
		assert.True(t, got.Fallback)
		assert.Equal(t, CodexProfile{Model: CodexSolModel}, got.Effective)
	})

	t.Run("unmanaged model falls back to 5.6 Sol at the requested effort", func(t *testing.T) {
		requested := CodexProfile{Model: "gpt-5.6-terra", Effort: CodexEffortMax}
		got := ResolveCodexProfile(requested, catalog)
		assert.Equal(t, CodexResolutionModelUnavailable, got.Reason)
		assert.True(t, got.Fallback)
		assert.Equal(t, requested, got.Requested)
		assert.Equal(t, CodexProfile{Model: CodexFallbackModel, Effort: CodexEffortMax}, got.Effective)
	})

	t.Run("retiring gpt-5.5 is never a fallback target", func(t *testing.T) {
		onlyLegacy := []byte(`{"models":[{"slug":"gpt-5.5","supported_reasoning_levels":[{"effort":"xhigh"}]}]}`)
		got := ResolveCodexProfile(CodexProfile{Model: CodexSolModel, Effort: CodexEffortXHigh}, onlyLegacy)
		assert.Equal(t, CodexResolutionRuntimeDefault, got.Reason)
		assert.True(t, got.Fallback)
		assert.Equal(t, CodexProfile{}, got.Effective)
	})

	t.Run("missing target and fallback defers to runtime default", func(t *testing.T) {
		withoutFallback := []byte(`{"models":[{"slug":"gpt-6-luna","supported_reasoning_levels":[{"effort":"medium"}]}]}`)
		got := ResolveCodexProfile(CodexProfile{Model: "gpt-5.6-terra", Effort: CodexEffortMax}, withoutFallback)
		assert.Equal(t, CodexResolutionRuntimeDefault, got.Reason)
		assert.True(t, got.Fallback)
		assert.Equal(t, CodexProfile{}, got.Effective)
	})
}

func TestResolveCodexProfileCatalogUnknown(t *testing.T) {
	t.Parallel()

	requested := CodexProfile{Model: CodexSolModel, Effort: CodexEffortUltra}
	for _, catalog := range [][]byte{nil, []byte(`invalid`), []byte(`{"models":[]}`)} {
		got := ResolveCodexProfile(requested, catalog)
		assert.Equal(t, CodexResolutionCatalogUnknown, got.Reason)
		assert.True(t, got.Fallback)
		assert.Equal(t, requested, got.Requested)
		assert.Equal(t, CodexProfile{Model: CodexFallbackModel, Effort: CodexEffortUltra}, got.Effective)
		assert.Error(t, got.CatalogError)
	}
}

// The managed orchestra provider entry is mode-independent: both quality modes
// leave model selection to Codex.
func TestCodexProviderEntryForQuality(t *testing.T) {
	t.Parallel()

	wantArgs := []string{"exec", "--json", "--sandbox", "workspace-write"}

	for _, mode := range []string{"balanced", "ultra"} {
		entry := CodexProviderEntryForQuality(QualityConf{Default: mode})
		assert.Equal(t, wantArgs, entry.Args, mode)
	}
}
