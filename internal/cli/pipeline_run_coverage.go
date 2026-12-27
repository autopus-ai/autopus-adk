package cli

import "github.com/insajin/autopus-adk/pkg/config"

// Read the optional learning threshold without rewriting project settings.
// A missing or unreadable setting cannot establish a coverage gap.
func pipelineCoverageThreshold(projectDir string) float64 {
	cfg, err := config.LoadPreview(projectDir)
	if err != nil {
		return float64(config.DefaultCoverageThreshold)
	}
	return float64(cfg.Workflow.CoverageThreshold)
}
