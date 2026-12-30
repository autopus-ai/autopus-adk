package codex

import "github.com/insajin/autopus-adk/pkg/config"

// A generated role does not set a model or effort. This remains true for
// projects with old quality presets and on accounts with a partial catalog.
func ResolveAgentProfile(_ config.QualityConf, _ []byte, _, _, _ string) (config.CodexProfileResolution, error) {
	return config.CodexProfileResolution{Reason: config.CodexResolutionSessionModel}, nil
}

// ResolveSupervisorProfile reports that ADK leaves the session unmanaged.
func ResolveSupervisorProfile(_ config.QualityConf, _ []byte) (config.CodexProfileResolution, bool) {
	return config.CodexProfileResolution{}, false
}
