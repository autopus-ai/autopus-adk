package opencode

import (
	"github.com/insajin/autopus-adk/pkg/adapter"
)

// sanitizeUnsupportedClaudeTeamMappings fail-closes OpenCode surfaces that
// accidentally inherit Claude-only lifecycle names from shared documentation.
func sanitizeUnsupportedClaudeTeamMappings(files []adapter.FileMapping) []adapter.FileMapping {
	return adapter.RewriteMappings(files, func(file adapter.FileMapping, body string) string {
		if file.TargetPath == "AGENTS.md" {
			return markerRe.ReplaceAllStringFunc(body, sanitizeUnsupportedClaudeTeamSurface)
		}
		return sanitizeUnsupportedClaudeTeamSurface(body)
	})
}

func sanitizeUnsupportedClaudeTeamSurface(body string) string {
	return adapter.UnsupportedClaudeTeamSurface(body)
}
