package config

import (
	"maps"
	"testing"

	"github.com/stretchr/testify/assert"
)

// sourceFallbackTiers mirrors the `model:` line of content/agents/<agent>.md,
// the fallback tier the Claude generator passes for an agent a preset omits.
var sourceFallbackTiers = map[string]string{
	"annotator": "sonnet", "architect": "opus", "debugger": "sonnet", "deep-worker": "opus",
	"devops": "sonnet", "executor": "sonnet", "explorer": "sonnet", "frontend-specialist": "sonnet",
	"perf-engineer": "sonnet", "planner": "opus", "qa-explorer": "opus", "reverse-engineer": "opus", "reviewer": "sonnet",
	"security-auditor": "opus", "spec-writer": "opus", "tester": "sonnet", "ux-validator": "sonnet",
	"validator": "sonnet",
}

// repositoryQuality is fixture R's quality: default ultra, balanced HB2, ultra HU1.
func repositoryQuality() QualityConf {
	return QualityConf{Default: "ultra", Presets: map[string]QualityPreset{
		"balanced": {Agents: maps.Clone(shippedBalancedHB2)},
		"ultra":    {Agents: maps.Clone(shippedUltraHU1)},
	}}
}

func withBalanced(agents map[string]string) QualityConf {
	q := DefaultFullConfig("effective").Quality
	q.Presets["balanced"] = QualityPreset{Agents: maps.Clone(agents)}
	return q
}

func TestEffectiveAgentTier_StandardBalancedReportsRungTier(t *testing.T) {
	q := DefaultFullConfig("effective").Quality
	want := map[string]string{
		"planner": "opus", "architect": "opus", "spec-writer": "opus", "security-auditor": "opus",
		"debugger": "opus", "deep-worker": "opus", "reviewer": "opus",
		"executor": "sonnet", "devops": "sonnet", "frontend-specialist": "sonnet", "perf-engineer": "sonnet",
		"tester": "sonnet", "validator": "sonnet", "ux-validator": "sonnet", "explorer": "sonnet", "annotator": "sonnet",
		"reverse-engineer": "opus", "qa-explorer": "opus",
	}
	for _, agent := range CanonicalAgentNames() {
		assert.Equal(t, want[agent], q.EffectiveAgentTier(agent, sourceFallbackTiers[agent]), agent)
	}
}

func TestEffectiveAgentTier_WrittenTierAndFallback(t *testing.T) {
	invalidTester := repositoryQuality()
	invalidTester.Presets["ultra"].Agents["tester"] = "gpt"
	tests := []struct {
		name  string
		q     QualityConf
		agent string
		want  string
	}{
		// HB2 is runtime standard: the generator ignores the written sonnet.
		{name: "HB2 debugger, off the matrix, keeps its written tier", q: withBalanced(shippedBalancedHB2), agent: "debugger", want: "sonnet"},
		{name: "HB2 planner takes the top rung", q: withBalanced(shippedBalancedHB2), agent: "planner", want: "opus"},
		// HB1 is classification only: a written off-rung tier keeps its tier,
		// and its written opus planner now equals the top rung tier.
		{name: "HB1 planner keeps opus", q: withBalanced(shippedBalancedHB1), agent: "planner", want: "opus"},
		{name: "HB1 validator keeps haiku", q: withBalanced(shippedBalancedHB1), agent: "validator", want: "haiku"},
		{name: "HB1 omitted deep-worker takes its rung", q: withBalanced(shippedBalancedHB1), agent: "deep-worker", want: "opus"},
		{name: "ultra written tier", q: repositoryQuality(), agent: "planner", want: "opus"},
		{name: "ultra omitted agent uses source fallback", q: repositoryQuality(), agent: "deep-worker", want: "opus"},
		{name: "ultra omitted routine agent uses source fallback", q: repositoryQuality(), agent: "annotator", want: "sonnet"},
		{name: "invalid written tier uses source fallback", q: invalidTester, agent: "tester", want: "sonnet"},
		{name: "workflow spelling resolves the agent", q: repositoryQuality(), agent: "spec_writer", want: "opus"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			agent := NormalizeAgentName(test.agent)
			assert.Equal(t, test.want, test.q.EffectiveAgentTier(test.agent, sourceFallbackTiers[agent]))
		})
	}
}

// TestEffectiveAgentTier_IgnoresProviderOverrides pins the global view: a
// provider override decides only that platform's column, never the tier the
// composition starts from. A column view passed in keeps its own mode.
func TestEffectiveAgentTier_IgnoresProviderOverrides(t *testing.T) {
	balanced := DefaultFullConfig("override").Quality
	balanced.Providers = map[string]string{QualityProviderClaude: "ultra"}
	assert.Equal(t, "sonnet", balanced.EffectiveAgentTier("tester", "sonnet"))
	assert.Equal(t, "opus", balanced.ForProvider(QualityProviderClaude).EffectiveAgentTier("tester", "sonnet"))

	ultra := DefaultFullConfig("override").Quality
	ultra.Default = "ultra"
	ultra.Providers = map[string]string{QualityProviderCodex: "balanced"}
	assert.Equal(t, "opus", ultra.EffectiveAgentTier("tester", "sonnet"))
	assert.Equal(t, "sonnet", ultra.ForProvider(QualityProviderCodex).EffectiveAgentTier("tester", "sonnet"))
}

func TestClaudeAgentProfile_InheritsDespiteLegacyPresets(t *testing.T) {
	for _, q := range []QualityConf{repositoryQuality(), withBalanced(shippedBalancedHB1), withBalanced(shippedBalancedHB2)} {
		for agent, tier := range sourceFallbackTiers {
			model, effort := q.ClaudeAgentProfile(agent, tier)
			assert.Equal(t, "inherit", model, agent)
			assert.Empty(t, effort, agent)
		}
	}
}

func TestClaudeProfilesKeepOnlyExplicitProjectOverrides(t *testing.T) {
	q := DefaultFullConfig("inherit").Quality
	q.Presets["balanced"].Agents["reviewer"] = "haiku"
	q.Presets["balanced"].Agents["frontend-specialist"] = "haiku"
	q.Presets["balanced"].Agents["qa-explorer"] = "haiku"
	q.Presets["codex-custom"] = QualityPreset{Agents: map[string]string{"frontend-specialist": "opus"}}
	q.Providers = map[string]string{QualityProviderCodex: "codex-custom"}
	for _, test := range []struct{ name, want string }{
		{"reviewer", "haiku"}, {"frontend-specialist", "inherit"}, {"qa-explorer", "inherit"}, {"ux-validator", "inherit"},
	} {
		model, effort := q.ClaudeAgentProfile(test.name, "opus")
		assert.Equal(t, test.want, model)
		assert.Empty(t, effort)
	}
	for _, agents := range []map[string]string{{"reviewer": "haiku"}, {"reviewer": "haiku", "planner": "opus"}} {
		mode := withBalanced(agents)
		model, _ := mode.ClaudeReviewerProfile()
		assert.Equal(t, "haiku", model)
		delete(mode.Presets["balanced"].Agents, "reviewer")
		model, _ = mode.ClaudeReviewerProfile()
		assert.Equal(t, "inherit", model)
	}
}

// The legacy UI materialized a whole copy of the active preset when only
// effort changed. Such copies must not turn into manual reviewer pins.
func TestClaudeReviewerIgnoresCopiedDefaults(t *testing.T) {
	for _, preset := range []string{"balanced", "ultra"} {
		q := DefaultFullConfig("inherit").Quality
		q.Providers = map[string]string{QualityProviderClaude: "claude-custom"}
		cloned := maps.Clone(q.Presets[preset].Agents)
		q.Presets["claude-custom"] = QualityPreset{Agents: cloned, Efforts: map[string]string{"frontend-specialist": "low"}}
		model, effort := q.ClaudeReviewerProfile()
		assert.Equal(t, "inherit", model, preset)
		assert.Empty(t, effort)
		cloned["reviewer"] = "haiku"
		model, _ = q.ClaudeReviewerProfile()
		assert.Equal(t, "haiku", model, preset)
	}
}
