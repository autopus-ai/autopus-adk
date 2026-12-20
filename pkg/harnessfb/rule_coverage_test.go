package harnessfb

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRuleCoverageJointRemoval(t *testing.T) {
	data := RuleEvidence{Rules: []string{"A", "B", "C"}, Cases: []RuleCase{
		{"shared", "defect", []string{"A", "B"}}, {"sole", "defect", []string{"C"}}, {"valid", "clean", []string{"A"}},
	}}
	one, err := CompareRules(data, []string{"A"})
	require.NoError(t, err)
	require.Equal(t, 2, one.After)
	require.Equal(t, []string{"valid"}, one.Rows[0].FalsePositives)
	require.Equal(t, []string{"sole"}, one.Rows[2].Unique)
	both, err := CompareRules(data, []string{"A", "B"})
	require.NoError(t, err)
	require.Equal(t, []string{"shared"}, both.Lost)
	require.Equal(t, 1, both.After)
	data.Cases[1].DetectedBy = []string{"unknown"}
	_, err = CompareRules(data, nil)
	require.Error(t, err)
}
