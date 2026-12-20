package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/insajin/autopus-adk/pkg/experiment"
	"github.com/stretchr/testify/require"
)

func TestExperimentCompareStrictCases(t *testing.T) {
	file := filepath.Join(t.TempDir(), "cases.json")
	decode := func(data string) error {
		require.NoError(t, os.WriteFile(file, []byte(data), 0600))
		return loadTrialCases(file, &experiment.Comparison{})
	}
	require.NoError(t, decode(`[{"id":"a","kind":"benchmark","input":"x","expected":"a"}]`))
	require.Error(t, decode(`[{"id":"a","kind":"benchmark","input":"x","expected":"a","Expected":"b"}]`))
	require.Error(t, decode(`[{"id":"a","kind":"benchmark","input":"x"}]`))
}

func TestHarnessRuleComparisonCLI(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	file := filepath.Join(dir, "rules.json")
	require.NoError(t, os.WriteFile(file, []byte(`{"rules":["A","B"],"cases":[{"id":"regression","kind":"defect","detected_by":["A","B"]}]}`), 0600))
	output, err := runAuto(t, "harness", "report", "--rule-evidence", file, "--without", "A,B", "--json")
	require.NoError(t, err)
	var report struct {
		Lost          []string
		Before, After int
	}
	require.NoError(t, json.Unmarshal([]byte(output), &report))
	require.Equal(t, 1, report.Before)
	require.Zero(t, report.After)
	require.Equal(t, []string{"regression"}, report.Lost)
}
