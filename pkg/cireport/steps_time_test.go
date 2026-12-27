package cireport

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func stepJob(run int64, conclusion string, minutes map[string]int) Job {
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	j := Job{RunID: run, Name: "unit", Conclusion: conclusion, StartedAt: start}
	for _, name := range []string{"setup", "integration", "upload"} {
		end := start.Add(time.Duration(minutes[name]) * time.Minute)
		j.Steps = append(j.Steps, Step{Name: name, Conclusion: "success", StartedAt: start, CompletedAt: end})
		start = end
	}
	j.CompletedAt = start
	return j
}

func TestAnalyze_NamesTheStepThatDominatesALongJob(t *testing.T) {
	t.Parallel()
	until := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
	runs := []Run{{ID: 1, Name: "CI"}, {ID: 2, Name: "CI"}, {ID: 3, Name: "CI"}}
	r := Analyze(Dataset{Since: until.Add(-24 * time.Hour), Until: until, Runs: runs, Sampled: runs, Scale: 1, Jobs: map[int64][]Job{
		1: {stepJob(1, "success", map[string]int{"setup": 4, "integration": 20, "upload": 0})},
		2: {stepJob(2, "success", map[string]int{"setup": 4, "integration": 20, "upload": 0})},
		3: {stepJob(3, "failure", map[string]int{"setup": 4, "integration": 1, "upload": 0})},
	}})
	require.Len(t, r.StepStats, 2, "a step under half a minute is left out")
	top := r.StepStats[0]
	assert.Equal(t, "integration", top.Step)
	assert.Equal(t, 2, top.Count, "the failed job stopped early and is not measured")
	assert.InDelta(t, 20*60, top.MedianSec, 0.1)
	assert.InDelta(t, 40.0/48, top.JobShare, 0.001)

	var slow []string
	for _, f := range r.Findings {
		assert.NotEmpty(t, f.Proposal, f.Kind)
		if f.Kind == "slow-step" {
			slow = append(slow, f.Title)
		}
	}
	assert.Equal(t, []string{"CI / unit / integration takes most of its job"}, slow)
}

func TestProposal_EveryLintRuleHasItsOwn(t *testing.T) {
	t.Parallel()
	for _, rule := range []string{"missing-timeout", "pr-no-concurrency", "concurrency-cancels-other-events", "self-hosted-fork-pr",
		"prt-checkout-head", "shared-release-label"} {
		assert.Contains(t, proposals, "lint:"+rule)
	}
}

func TestStepTimesSeparateWorkflowIDsWithTheSameName(t *testing.T) {
	runs := []Run{{ID: 1, WorkflowID: 11, Name: "CI"}, {ID: 2, WorkflowID: 11, Name: "CI"}, {ID: 3, WorkflowID: 12, Name: "CI"}}
	report := Analyze(Dataset{Runs: runs, Sampled: runs, Jobs: map[int64][]Job{
		1: {stepJob(1, "success", map[string]int{"integration": 2})},
		2: {stepJob(2, "success", map[string]int{"integration": 3})},
		3: {stepJob(3, "success", map[string]int{"integration": 7})},
	}})
	var times [][2]float64
	for _, s := range report.StepStats {
		times = append(times, [2]float64{s.MedianSec, s.P90Sec})
	}
	require.ElementsMatch(t, [][2]float64{{120, 180}, {420, 420}}, times)
}

func TestShortSetupIsVisibleEvenWhenNotRepeated(t *testing.T) {
	run := Run{ID: 1, RunAttempt: 1, Conclusion: "success"}
	start := time.Unix(1, 0)
	job := Job{Name: "prepare", RunAttempt: 1, StartedAt: start, CompletedAt: start.Add(5 * time.Second), Conclusion: "success",
		Steps: []Step{{Name: "Install dependencies", Conclusion: "success", StartedAt: start, CompletedAt: start.Add(4 * time.Second)}}}
	ds := Dataset{Sampled: []Run{run}, Jobs: map[int64][]Job{1: {job}}}
	report := Analyze(ds)
	require.Len(t, report.StepStats, 1, "short setup must remain visible")
	require.Equal(t, 4., report.StepStats[0].MedianSec)
	require.Empty(t, report.RepeatedSetup)
	job.Name = "build"
	ds.Jobs[1] = append(ds.Jobs[1], job)
	report = Analyze(ds)
	require.Len(t, report.RepeatedSetup, 1)
	require.Equal(t, 8., report.RepeatedSetup[0].Seconds)
}
