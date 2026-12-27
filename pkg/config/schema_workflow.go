package config

import (
	"fmt"
	"math"
)

// DefaultCoverageThreshold leaves coverage diagnostic unless the project
// explicitly sets a positive workflow.coverage_threshold.
const DefaultCoverageThreshold = 0

// CIBudget governs discretionary requests. Required checks are never waived.
// JobMinutes covers completed runs in the specified rolling window.
// MaxAttempts is per commit, workflow and triggering event.
type CIBudget struct {
	WindowDays  int     `yaml:"window_days,omitempty"`
	JobMinutes  float64 `yaml:"job_minutes,omitempty"`
	MaxAttempts int     `yaml:"max_attempts,omitempty"`
}

// WorkflowConf holds the workflow configuration settings.
type WorkflowConf struct {
	CIBudget          CIBudget `yaml:"ci_budget,omitempty"`
	CoverageThreshold int      `yaml:"coverage_threshold,omitempty"`
	// AutoTeam is workflow.auto_team. nil means the key is absent, and the
	// binary never writes the key itself: auto 0.50.125 and older reject any
	// file that carries it, whatever its value.
	AutoTeam *bool `yaml:"auto_team,omitempty"`
}

// AutoTeamEnabled reports whether a Claude Code /auto go run may select a
// native Agent Team for Phase 2 on its own. An absent key and true enable it;
// only false turns it off.
func (w WorkflowConf) AutoTeamEnabled() bool {
	return w.AutoTeam == nil || *w.AutoTeam
}

// Validate checks that the workflow configuration is valid.
// An out-of-range coverage threshold (outside 0..100) is rejected.
func (w WorkflowConf) Validate() error {
	b := w.CIBudget
	if b.MaxAttempts < 0 || b.WindowDays < 0 || b.WindowDays > 400 || math.IsNaN(b.JobMinutes) || math.IsInf(b.JobMinutes, 0) || b.JobMinutes < 0 || (b.WindowDays > 0) != (b.JobMinutes > 0) {
		return fmt.Errorf("workflow.ci_budget: use job_minutes with window_days (1..400), and non-negative max_attempts")
	}
	if w.CoverageThreshold < 0 || w.CoverageThreshold > 100 {
		return fmt.Errorf("workflow: coverage_threshold %d must be between 0 and 100", w.CoverageThreshold)
	}
	return nil
}
