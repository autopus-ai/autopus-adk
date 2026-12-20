package experiment

import (
	"testing"

	"github.com/insajin/autopus-adk/pkg/telemetry"
	"github.com/stretchr/testify/require"
)

func modelFixture() ModelEvidence {
	e := ModelEvidence{Version: 1, Arms: []string{"baseline", "rewrite"}, Models: []string{"alpha", "beta"}, ExpectedTaskIDs: []string{"t"}, Baseline: ModelCell{"baseline", "alpha"}}
	for _, arm := range e.Arms {
		for _, model := range e.Models {
			o := harnessFixture().Observations[0]
			o.Arm, o.HarnessConfigHash, o.Identity.Model = arm, arm, model
			o.ElapsedMS = intPtr(2000)
			u := &o.Runs[0].Usage[0]
			u.Model, u.RunID = model, arm+model
			cost, score := 0.50, 60.0
			if model == "beta" {
				score = 90
			}
			u.ActualCostUSD = &cost
			e.Observations = append(e.Observations, ModelObservation{HarnessObservation: o, Quality: &score})
		}
	}
	return e
}

func TestModelComparisonIncludesRetryCostAndDelta(t *testing.T) {
	e := modelFixture()
	o := &e.Observations[3]
	retry := o.Runs[0]
	retry.Usage = append([]telemetry.UsageEnvelope(nil), retry.Usage...)
	retry.Usage[0].CallID = "second"
	o.Runs[0].Status = telemetry.StatusFail
	o.Runs = append(o.Runs, retry)
	report, err := CompareModels(e)
	require.NoError(t, err)
	require.True(t, report.Complete)
	require.Len(t, report.Rows, 4)
	row := report.Rows[3]
	require.Equal(t, "rewrite", row.Arm)
	require.Equal(t, "beta", row.Model)
	require.True(t, row.Comparable)
	require.Equal(t, 1., *row.ActualCostUSD)
	require.EqualValues(t, 24, *row.ActualTokens)
	require.Equal(t, 45., *row.PerSecond)
	require.Equal(t, 90., *row.PerUSD)
	require.Equal(t, 3750., *row.PerThousandTokens)
	require.Equal(t, 30., *row.Delta.Quality)
	require.Equal(t, 0.50, *row.Delta.ActualCostUSD)
	require.EqualValues(t, 12, *row.Delta.ActualTokens)
}

func TestModelComparisonExclusions(t *testing.T) {
	e := modelFixture()
	e.Observations = e.Observations[:3]
	e.Observations[1].Identity.TaskHash = "another-input"
	e.Observations[2].Runs[0].Status = telemetry.StatusFail
	r, err := CompareModels(e)
	require.NoError(t, err)
	require.False(t, r.Complete)
	require.True(t, r.Rows[0].Comparable)
	require.False(t, *r.Rows[1].ConditionsMatch)
	require.Equal(t, "failed", r.Rows[2].Status)
	require.Equal(t, 0.50, *r.Rows[2].ActualCostUSD)
	require.Equal(t, "missing", r.Rows[3].Status)
	for _, row := range r.Rows[1:] {
		require.False(t, row.Comparable)
		require.Nil(t, row.Delta)
		require.NotEmpty(t, row.Excluded)
	}
	e = modelFixture()
	e.Observations[0].Accepted = boolPtr(false)
	r, err = CompareModels(e)
	require.NoError(t, err)
	require.Equal(t, "failed", r.Rows[0].Status)
	require.Equal(t, "passed", r.Rows[3].Status)
	require.Nil(t, r.Rows[3].Delta)
	require.Contains(t, r.Rows[3].Excluded, "baseline_failed")
}

func TestModelComparisonDistinguishesUnknownAndFree(t *testing.T) {
	e := modelFixture()
	u := &e.Observations[1].Runs[0].Usage[0]
	u.EstimatedCostUSD, u.ActualCostUSD = u.ActualCostUSD, nil
	zero := 0.
	e.Observations[2].Runs[0].Usage[0].ActualCostUSD = &zero
	e.Observations[3].Runs = append(e.Observations[3].Runs, telemetry.AgentRun{TaskID: "t", Status: telemetry.StatusPass})
	r, err := CompareModels(e)
	require.NoError(t, err)
	require.Nil(t, r.Rows[1].ActualCostUSD)
	require.Contains(t, r.Rows[1].Excluded, "missing_cost")
	require.Nil(t, r.Rows[1].Delta)
	require.Equal(t, 0., *r.Rows[2].ActualCostUSD)
	require.Nil(t, r.Rows[2].PerUSD)
	require.NotNil(t, r.Rows[2].Delta)
	require.Nil(t, r.Rows[3].ActualTokens)
	require.Nil(t, r.Rows[3].ActualCostUSD)
	require.EqualValues(t, 12, r.Rows[3].KnownActualTokens)
}

func TestModelComparisonRejectsInconsistentReceipts(t *testing.T) {
	for _, change := range []func(*ModelEvidence){
		func(e *ModelEvidence) { e.Observations[1].Runs[0].Usage[0].Model = "alpha" },
		func(e *ModelEvidence) { e.Observations[1].Runs[0].Usage[0].RunID = "baselinealpha" },
		func(e *ModelEvidence) { e.Observations[0].Identity.OracleHash = " " },
		func(e *ModelEvidence) { *e.Observations[0].Quality = 101 },
		func(e *ModelEvidence) { e.Observations = append(e.Observations, e.Observations[0]) },
		func(e *ModelEvidence) { e.Models = []string{"alpha", "alpha"} },
	} {
		e := modelFixture()
		change(&e)
		_, err := CompareModels(e)
		require.Error(t, err)
	}
}

func TestModelComparisonAsymmetricAndMissingBaseline(t *testing.T) {
	e := modelFixture()
	e.Arms = append(e.Arms, "unrun")
	e.ExpectedTaskIDs = append(e.ExpectedTaskIDs, "pending")
	r, err := CompareModels(e)
	require.NoError(t, err)
	require.Len(t, r.Rows, 12)
	require.True(t, r.Rows[3].Comparable)
	require.Equal(t, "missing", r.Rows[4].Status)
	require.Equal(t, "unrun", r.Rows[5].Arm)
	require.Equal(t, "beta", r.Rows[5].Model)
	require.Equal(t, "pending", r.Rows[6].TaskID)
	require.Contains(t, r.Rows[6].Excluded, "missing_baseline")
	require.Nil(t, r.Rows[6].ConditionsMatch)
}
