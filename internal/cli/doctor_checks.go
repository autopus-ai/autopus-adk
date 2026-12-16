// Package cli provides helper functions for doctor command diagnostics.
package cli

import (
	"fmt"
	"io"

	"github.com/insajin/autopus-adk/internal/cli/tui"
	"github.com/insajin/autopus-adk/pkg/config"
	"github.com/insajin/autopus-adk/pkg/detect"
)

// checkQualityGate validates quality preset, review gate providers, and methodology config.
// Returns true if all checks passed, false if any issue was found.
func checkQualityGate(out io.Writer, cfg *config.HarnessConfig) bool {
	allOK := true

	// Check quality preset
	if cfg.Quality.Default != "" {
		if _, ok := cfg.Quality.Presets[cfg.Quality.Default]; ok {
			tui.OK(out, fmt.Sprintf("quality preset: %s", cfg.Quality.Default))
		} else {
			tui.FAIL(out, fmt.Sprintf("quality preset %q not found in presets", cfg.Quality.Default))
			allOK = false
		}
	} else {
		tui.SKIP(out, "quality preset: not configured")
	}

	// Check review gate
	if cfg.Spec.ReviewGate.Enabled {
		tui.OK(out, "review gate: enabled")

		// Check each configured provider
		installedCount := 0
		for _, provName := range cfg.Spec.ReviewGate.Providers {
			if detect.IsInstalled(provName) {
				tui.OK(out, fmt.Sprintf("  provider: %s", provName))
				installedCount++
			} else {
				tui.FAIL(out, fmt.Sprintf("  provider: %s not installed", provName))
				allOK = false
			}
		}
		if installedCount < 2 {
			tui.SKIP(out, "review gate: fewer than 2 providers available")
		}
	} else {
		tui.SKIP(out, "review gate: disabled")
	}

	// 방법론: 값 표시가 아니라 auto check와 동일한 게이트 판정을 보고한다.
	methodology := evaluateMethodologyGate(cfg)
	methodology.report(out)
	if methodology.Status == methodologyGateFail {
		allOK = false
	}

	return allOK
}

// configuresClaudeCode reports whether the harness targets Claude Code.
//
// Checks that read or repair `.claude/**` must ask this first. No other
// adapter writes that tree — the omp adapter's contract forbids it outright —
// so on a project without claude-code the finding is unresolvable noise: the
// remedy it prints ("run 'auto init'") can never make it go away.
func configuresClaudeCode(cfg *config.HarnessConfig) bool {
	if cfg == nil {
		return false
	}
	for _, platform := range cfg.Platforms {
		if platform == "claude-code" {
			return true
		}
	}
	return false
}

// checkHooksPermissions parses .claude/settings.json and validates hooks and permissions config.
// Returns true if all checks passed, false if any issue was found.
func checkHooksPermissions(out io.Writer, dir string) bool {
	r := doctorJSONReport{status: jsonStatusOK}
	r.collectHookChecks(dir)
	for _, check := range r.checks {
		renderDoctorCheck(out, check)
	}
	return r.status == jsonStatusOK
}

func renderDoctorCheck(out io.Writer, check jsonCheck) {
	switch check.Status {
	case "fail":
		tui.FAIL(out, check.Detail)
	case "warn":
		tui.SKIP(out, check.Detail)
	case "pass":
		tui.OK(out, check.Detail)
	default:
		tui.Info(out, check.Detail)
	}
}
