package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/insajin/autopus-adk/pkg/config"
)

// Read the literal file to avoid printing an expanded environment value.
// Only a harness-free composition uses the in-memory configuration alone.
func claudeReviewModelLine(dir string, cfg *config.HarnessConfig, text composeText) string {
	if cfg == nil || !cfg.Orchestra.Enabled {
		return ""
	}
	entry, ok := cfg.Orchestra.Providers["claude"]
	if !ok || entry.Backend != "" || entry.Binary != "claude" {
		return ""
	}
	if dir != "" {
		raw, viewed := readReviewRaw(dir).Providers["claude"]
		if !viewed {
			return ""
		}
		entry.Args = raw.Args
	}
	model, ok := config.ClaudeProviderModel(entry)
	if !ok {
		return text.ClaudeInherit
	}
	if strings.Contains(model, "${") {
		return ""
	}
	return fmt.Sprintf(text.ClaudeReview, terminalSafe(model))
}

// writeClaudeReviewModelLine prints claudeReviewModelLine when it has one.
func writeClaudeReviewModelLine(out io.Writer, dir string, cfg *config.HarnessConfig, text composeText) {
	if line := claudeReviewModelLine(dir, cfg, text); line != "" {
		fmt.Fprintln(out, line)
	}
}
