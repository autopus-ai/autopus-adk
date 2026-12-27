package cireport

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const diagnosticWorkflow = `name: CI
on: pull_request
jobs:
  plan:
    runs-on: ubuntu-latest
    steps: [{run: echo plan}]
  unit:
    name: unit (${{ matrix.shard }}/${{ strategy.job-total }})
    needs: plan
    strategy:
      matrix:
        shard: [1, 2]
    runs-on: ubuntu-latest
    steps: [{run: echo unit}]
  lint:
    runs-on: ubuntu-latest
    steps: [{run: echo lint}]
  verify:
    needs: [unit, lint]
    runs-on: ubuntu-latest
    steps: [{run: echo verify}]
`

func TestExecutionDiagnosticsUseLastCompletionAndKeepParallelCostSeparate(t *testing.T) {
	at := func(s int) time.Time { return time.Unix(int64(s), 0).UTC() }
	job := func(id int64, name string, start, finish int) Job {
		return Job{ID: id, Name: name, StartedAt: at(start), CompletedAt: at(finish), Conclusion: "success", RunAttempt: 1}
	}
	run := Run{ID: 1, WorkflowID: 77, Name: "CI", Path: ".github/workflows/ci.yml", Event: "pull_request", Conclusion: "success", RunAttempt: 1, RunStartedAt: at(0)}
	jobs := []Job{job(1, "plan", 0, 10), job(2, "unit (1/2)", 10, 60), job(3, "unit (2/2)", 40, 80), job(4, "lint", 0, 70), job(5, "verify", 82, 90)}
	for i := 1; i <= 2; i++ {
		jobs[i].Steps = []Step{{Name: "Install dependencies", StartedAt: jobs[i].StartedAt, CompletedAt: jobs[i].StartedAt.Add(7 * time.Second), Conclusion: "success"},
			{Name: "Test", StartedAt: jobs[i].StartedAt.Add(7 * time.Second), CompletedAt: jobs[i].CompletedAt, Conclusion: "success"}}
	}
	ds := Dataset{Sampled: []Run{run}, Jobs: map[int64][]Job{1: jobs}}
	check := func() Report {
		r := Analyze(ds)
		r.InspectWorkflows(ds, map[string][]byte{"ci.yml": []byte(diagnosticWorkflow)}, nil)
		return r
	}
	r := check()
	require.Len(t, r.CriticalPaths, 1)
	path := r.CriticalPaths[0]
	require.Equal(t, []string{"plan", "unit (2/2)", "verify"}, path.Jobs)
	require.Equal(t, 58., path.RunSec)
	require.Equal(t, 90., path.ElapsedSec)
	var verify GateTiming
	for _, g := range path.Gates {
		if g.Job == "verify" {
			verify = g
		}
	}
	require.Equal(t, "unit (2/2)", verify.Last)
	require.Equal(t, 10., *verify.LeadSec)
	require.Equal(t, "critical-gate", r.Findings[0].Kind)
	require.Len(t, r.ShardStats, 1)
	require.Equal(t, "unit (1/2)", r.ShardStats[0].Slowest)
	require.Equal(t, 10., r.ShardStats[0].SpreadSec)
	require.Equal(t, 90., r.ShardStats[0].JobSec)
	require.Len(t, r.RepeatedSetup, 1)
	require.Equal(t, 14., r.RepeatedSetup[0].Seconds)
	jobs[3].CompletedAt = at(80)
	tied := check()
	require.NotEqual(t, "critical-gate", tied.Findings[0].Kind)
	jobs[2].RunAttempt = 2
	require.Empty(t, check().CriticalPaths)
	require.Empty(t, check().ShardStats)
	require.Empty(t, check().RepeatedSetup)
	jobs[2].RunAttempt = 1
	ds.incomplete = map[int64]bool{1: true}
	require.Empty(t, check().CriticalPaths)
}

func TestDiagnosticEvidenceRequiresMatchedCacheTimings(t *testing.T) {
	ds := reuseFixture()
	require.NoError(t, ds.ReadEvidence(strings.NewReader(`[{"job_id":11,"cache_trials":[{"name":"dependencies","restore_sec":28,"rebuild_sec":7.5}],"package_seconds":{"auth":68,"other":80},"test_seconds":{"auth.TestRead":40}}]`)))
	r := Analyze(ds)
	require.Len(t, r.CacheComparisons, 1)
	require.Equal(t, 20.5, r.CacheComparisons[0].DeltaSec)
	require.Len(t, r.TaskTimings, 3)
	require.Equal(t, "other", r.TaskTimings[0].Name)
	require.Equal(t, "test", r.TaskTimings[2].Kind)
	require.Equal(t, 40., r.TaskTimings[2].Seconds)
	require.Equal(t, "cache-restore", r.Findings[0].Kind)
	for _, row := range []string{
		`{"job_id":11,"cache_trials":[{"name":"deps","restore_sec":4}]}`,
		`{"job_id":11,"test_seconds":{"t":null}}`,
		`{"job_id":11,"package_seconds":{"a":-1}}`,
		`{"job_id":22,"package_seconds":{"a":4}}`,
	} {
		require.Error(t, ds.ReadEvidence(strings.NewReader("["+row+"]")))
	}
}
