package config

import "maps"

// EffectiveAgentTier returns the relative tier the native generators project
// for one agent under the global quality view (provider overrides cleared, the
// same view as ForProvider("")): the balanced rung tier wherever the standard
// balanced placement applies, otherwise AgentTier with the fallback tier the
// agent's embedded source declares. A column view the caller already resolved
// with ForProvider keeps its own mode, because that view carries no overrides.
func (q QualityConf) EffectiveAgentTier(agent, fallbackTier string) string {
	view := q.ForProvider("")
	// Without overrides both native providers share one mode, so the Claude
	// probe answers for the rung decision alone; the family is irrelevant here.
	if _, standard := view.NativeBalancedAgentCandidate(QualityProviderClaude, agent); standard {
		return balancedTierForRung(balancedRungByAgent[NormalizeAgentName(agent)])
	}
	return view.AgentTier("", agent, fallbackTier)
}

// ClaudeAgentProfile inherits the session's model and effort unless the
// reviewer has an explicit project override. Neither an embedded source
// tier nor a Codex-only override can supply a Claude model.
func (q QualityConf) ClaudeAgentProfile(agent, _ string) (model, effort string) {
	name := NormalizeAgentName(agent)
	if name != AgentReviewer {
		return "inherit", ""
	}
	// Keep explicit reviewer aliases in old projects until removed.
	mode := q.EffectiveMode(QualityProviderClaude)
	tier, ok := NormalizeQualityTier(q.Presets[mode].Agents[name])
	if !ok {
		return "inherit", ""
	}
	agents := q.Presets[mode].Agents
	// An effort-only edit can copy either shipped layout to a custom
	// preset. Compare the assignments independently of its name.
	for _, preset := range []string{"balanced", "ultra"} {
		defaults, _ := currentBuiltinQualityAgents(preset)
		if maps.Equal(agents, defaults) || (mode == preset && defaults[name] == tier) {
			return "inherit", ""
		}
	}
	for _, old := range historicalQualityPresets {
		if maps.Equal(agents, old.agents) {
			return "inherit", ""
		}
	}
	return tier, ""
}
