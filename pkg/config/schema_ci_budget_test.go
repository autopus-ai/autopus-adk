package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCIBudgetLoad(t *testing.T) {
	dir := writeWorkflowConfig(t, "workflow:\n  ci_budget:\n    window_days: 7\n    job_minutes: 500\n    max_attempts: 3\n")
	c, err := LoadPreview(dir)
	require.NoError(t, err)
	require.Equal(t, 500., c.Workflow.CIBudget.JobMinutes)
	require.NoError(t, Save(dir, c))
	c, err = LoadPreview(dir)
	require.NoError(t, err)
	require.Equal(t, 7, c.Workflow.CIBudget.WindowDays)
	require.Equal(t, 3, c.Workflow.CIBudget.MaxAttempts)
	for _, bad := range []string{"{job_minutes: 12}", "{window_days: 7}", "{max_attempts: -2}", "{window_days: 7, job_minutes: .nan}"} {
		_, err := LoadPreview(writeWorkflowConfig(t, "workflow:\n  ci_budget: "+bad+"\n"))
		require.Error(t, err, bad)
	}
}
