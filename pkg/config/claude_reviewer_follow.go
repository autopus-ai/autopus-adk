package config

// ClaudeReviewerProfile resolves a compatibility preset for the reviewer.
// Orchestra has its own explicit CLI overrides and never copies a preset.
func (q QualityConf) ClaudeReviewerProfile() (model, effort string) {
	return q.ClaudeAgentProfile(AgentReviewer, "")
}

// ClaudeReviewerProfile is the single reviewer projection consumed by
// generation and doctor. The explicit "inherit" reset wins over legacy aliases.
func (cfg *HarnessConfig) ClaudeReviewerProfile() (model, effort string) {
	if model, effort := cfg.CodeReviewProfile(QualityProviderClaude); model != "" {
		return model, effort
	}
	return cfg.Quality.ClaudeReviewerProfile()
}
